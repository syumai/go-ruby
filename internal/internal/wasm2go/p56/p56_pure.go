package p56

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p46"
	"math"
	"unsafe"
)

func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, lN, lO, lP, lQ, lR, S, lS, lT, lU, lV, lW, lX, lY, lZ, l3 int32
	var l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, c, aR, e int32
	var jf, jg, jh, c6, e6, c7, e7, c8, c9, da, db, dc, dd, e8, e9, fa int32
	var fb, fc, fd, mh, mi, mj, mk, ml, mm, mn, f, mo, mp, ji, jj, de int32
	var df, d, mq, cf, mr, cg, fe, ms, ff, ch, mt, fg, ci, mu, fh, cj int32
	var mv, fi, ck, mw, fj, cl, mx, fk, bu, jk, my, jl, dg, fl, mz, bv int32
	var dh, aS, ae, X, U, J, K, L, Y, R, W, N, O, P, E, F int32
	var Q, G, H, I, jm, mA, mB, jn, jo, mC, mD, mE, mF, mG, fm, mH int32
	var mI, af, jp, mJ, mK, mL, mM, mN, mO, mP, bw, mQ, fn, mR, mS, jq int32
	var jr, fo, mT, js, mU, mV, jt, mW, mX, bx, mY, mZ, ju, m0, m1, m2 int32
	var m3, m4, m5, m6, m7, m8, jv, m9, na, jw, nb, cm, cn, nc, nd, ne int32
	var nf, ng, nh, fp, ni, nj, nk, nl, nm, jx, jy, jz, jA, fq, fr, nn int32
	var co, no, np, nq, nr, ns, cp, nt, nu, nv, nw, nx, cq, by, jB, jC int32
	var fs, ny, nz, nA, nB, nC, nD, nE, di, nF, nG, jD, nH, nI, ft, bb int32
	var nJ, dj, nK, jE, nL, nM, dk, nN, nO, dl, nP, nQ, jF, nR, fu, nS int32
	var nT, nU, fv, fw, fx, nV, jG, nW, nX, nY, fy, fz, fA, fB, fC, nZ int32
	var n0, n1, n2, n3, n4, cr, n5, n6, n7, jH, n8, n9, dm, oa, dn, ob int32
	var oc, od, do, oe, of, cs, og, oh, oi, oj, ok, ct, ol, om, on, oo int32
	var op, cu, bz, jI, jJ, fD, oq, or, os, ot, ou, ov, ow, dp, ox, oy int32
	var jK, oz, oA, fE, bc, oB, dq, oC, jL, oD, oE, dr, oF, oG, ds, oH int32
	var oI, jM, oJ, fF, oK, oL, oM, fG, fH, fI, oN, jN, oO, oP, oQ, fJ int32
	var fK, fL, fM, fN, oR, oS, oT, oU, oV, oW, cv, oX, oY, oZ, o0, jO int32
	var o1, o2, dt, o3, o4, o5, du, o6, o7, dv, o8, o9, pa, bA, jP, pb int32
	var dw, pc, pd, pe, pf, jQ, bj, pg, jR, aO, fO, ph, pi, jS, jT, jU int32
	var jV, bB, jW, jX, jY, jZ, j0, pj, dx, bC, pk, j1, pl, pm, dy, pn int32
	var j2, cw, bD, po, fP, j3, ar, cx, bd, am, pp, pq, dz, pr, ps, pt int32
	var dA, pu, pv, dB, pw, px, py, bE, j4, pz, dC, pA, pB, pC, pD, j5 int32
	var bk, pE, j6, Z, fQ, pF, pG, j7, j8, j9, ka, bF, kb, kc, kd, ke int32
	var kf, pH, dD, bG, pI, kg, pJ, pK, dE, pL, kh, bH, bI, pM, ki, kj int32
	var kk, as, cy, be, a1, ag, ah, pN, pO, dF, pP, pQ, pR, dG, pS, pT int32
	var dH, pU, pV, pW, bJ, kl, pX, dI, pY, pZ, p0, p1, km, bf, p2, kn int32
	var aa, fR, p3, p4, ko, kp, kq, kr, bK, ks, kt, ku, kv, kw, p5, dJ int32
	var cz, p6, kx, p7, p8, dK, p9, ky, bL, bM, qa, kz, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, qb int32
	var qc, qd, kA, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, qe, qf, d4, d5, qg, qh, qi, kB, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var qj, qk, d6, ql, qm, qn, kC, kD, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, qo, qp, d7, d8, qq, qr int32
	var qs, kE, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, qt, qu, d9, qv, qw, qx, kF, kG, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, qy int32
	var qz, ea, eb, qA, qB, qC, kH, hn, ho, hp, hq, hr, hs, ht, hu, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, qD, qE, ec, qF, qG, qH int32
	var ai, at, bN, a9, aT, au, a2, av, aw, ab, ax, ay, az, aA, aB, aC int32
	var aj, aD, aE, aF, qI, qJ, ed, qK, qL, qM, hG, qN, ee, qO, ef, qP int32
	var qQ, qR, bO, kI, qS, eg, qT, qU, qV, qW, kJ, bg, qX, kK, ac, hH int32
	var qY, qZ, kL, kM, kN, kO, bP, kP, kQ, kR, kS, kT, q0, eh, cA, q1 int32
	var kU, q2, q3, ei, q4, kV, bQ, bR, q5, kW, hI, hJ, hK, hL, q6, q7 int32
	var ej, ek, q8, q9, ra, kX, hM, hN, hO, hP, hQ, rb, rc, el, rd, re int32
	var rf, em, en, eo, ep, eq, er, rg, kY, hR, bl, bS, bT, bU, a3, bm int32
	var bV, bW, bX, bn, bY, bZ, b0, b1, b2, b3, b4, b5, b6, rh, ri, es int32
	var rj, rk, rl, et, rm, rn, eu, ro, rp, rq, rr, kZ, k0, rs, k1, k2 int32
	var k3, ev, k4, ew, ex, cB, k5, k6, b7, ey, ez, eA, cC, k7, k8, eB int32
	var eC, eD, eE, eF, eG, rt, ru, eH, cD, eI, eJ, eK, rv, rw, rx, eL int32
	var ry, k9, la, lb, aU, ba, aG, lc, eM, a4, ld, a5, le, lf, lg, a6 int32
	var a7, aH, aI, aJ, aK, aL, aM, rz, eN, a8, b8, an, ao, ap, rA, rB int32
	var rC, eO, rD, rE, bh, rF, b9, rG, lh, cE, rH, eP, eQ, eR, aV, aW int32
	var rI, li, eS, hS, rJ, lj, rK, rL, lk, ll, ad, bi, rM, lm, hT, rN int32
	var rO, hU, aP, bo, eT, bp, bq, rP, hV, rQ, rR, rS, rT, rU, cF, rV int32
	var rW, rX, rY, rZ, hW, hX, eU, ln, lo, r0, r1, r2, r3, r4, r5, r6 int32
	var lp, r7, r8, hY, lq, r9, sa, sb, hZ, h0, sc, lr, sd, se, ls, sf int32
	var sg, sh, si, sj, sk, sl, cG, sm, sn, so, lt, sp, aQ, sq, lu, sr int32
	var ss, h1, lv, st, su, sv, br, aX, ca, bs, cb, sw, sx, sy, sz, h2 int32
	var h3, sA, sB, lw, lx, ly, lz, lA, lB, lC, sC, eV, sD, lD, sE, sF int32
	var eW, sG, lE, cH, sH, sI, sJ, lF, eX, cI, sK, lG, lH, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var sL, sM, eY, eZ, sN, sO, sP, lI, lJ, io, ip, iq, ir, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, sQ, sR, e0, e1 int32
	var sS, sT, sU, lK, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, sV, sW, e2, sX, sY, sZ, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, s0, s1, i1, s2, s3, s4, g, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, C, s5 int32
	var s6, s7, s8, s9, ta, T, tb, tc, td int32
	var te, e3, aY, tf, bt, tg, th, i2, i3, ti, i4, i5, lL, tj, c4, cc float64
	var aZ, lM, cd, a0, tk, aq, ak, e4, i6, i7, i8, i9, ja, jb, aN, ce float64
	var e5, al, jc, jd, je, c5, D float64
	_, _ = nW, oO
	V = 0
	lN = m.G1
	if lN == 2 {
		goto H
	}
	c = l0
	aR = l1
	e = l2
	jf = V
	jg = V
	jh = V
	c6 = V
	e6 = V
	c7 = V
	e7 = V
	c8 = V
	c9 = V
	da = V
	db = V
	dc = V
	dd = V
	e8 = V
	e9 = V
	fa = V
	fb = V
	fc = V
	fd = V
	e3 = float64(0)
I:
	mh = m.G1
	if mh == 2 {
		goto J
	}
	f = V
K:
	mo = m.G1
	if mo == 0 {
		goto L
	}
	de = jf
	df = jg
	d = jh
M:
	mq = m.G1
	if mq == 0 {
		goto N
	}
	aS = aR
	ae = de
	X = df
	U = c6
	J = e6
	K = c7
	L = e7
	Y = c8
	R = c9
	W = da
	N = db
	O = dc
	P = dd
	E = e8
	F = e9
	Q = fa
	G = fb
	H = fc
	I = fd
	jm = V
	aY = e3
O:
	mA = m.G1
	if mA == 0 {
		goto P
	}
Q:
	mB = m.G1
	jn = 0
	if base.B2i32(mB == jn)|base.B2i32(f == jn) != 0 {
		goto R
	}
	aZ = aY
S:
	nm = m.G1
	if nm == 0 {
		goto T
	}
	fr = aS
U:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
W:
	n9 = m.G1
	if n9 != 0 {
		goto X
	}
	lM = float64(2.299161e+06)
Y:
	dm = fr
	cd = lM
k:
	oa = m.G1
	if oa != 0 {
		goto Z
	}
	dn = d + 216
aa:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
	do = dn
ac:
	oe = m.G1
	if oe == 0 {
		goto ad
	}
ae:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(f == 3) != 0 {
		goto af
	}
t:
	jO = do
	a0 = cd
ag:
	o1 = m.G1
	if o1 == 0 {
		goto ah
	}
	dt = jO
ai:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(f == 4) != 0 {
		goto aj
	}
	du = dt
ak:
	o6 = m.G1
	if o6 == 0 {
		goto al
	}
	dv = du
am:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(f == 5) != 0 {
		goto an
	}
	bA = dv
ao:
	jP = 1
	pb = m.G1
	if pb != 0 {
		goto ap
	}
	dw = base.B2i32(bA&jP == 0)
aq:
	pc = m.G1
	if dw|pc == 0 {
		bj = bA >> (uint(jP) % 32)
		goto ar
	}
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(f == 6) != 0 {
		goto as
	}
	jQ = Y
at:
	bj = jQ
ar:
	pg = m.G1
	if pg == 0 {
		goto au
	}
	aO = bA
	fO = dw
av:
	ph = m.G1
	if ph == 0 {
		goto aw
	}
	dx = fO
	bC = X
ax:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(f == 7) != 0 {
		goto ay
	}
	dy = dx
az:
	pn = m.G1
	if pn == 0 {
		goto aA
	}
	cw = dy
	bD = bC
e:
	po = m.G1
	if po == 0 {
		goto aB
	}
	j3 = cw
aC:
	ar = aO
	cx = j3
	bd = bD
	am = bj
	aq = a0
f:
	pp = m.G1
	if pp == 0 {
		goto aD
	}
	dz = cx
aE:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(f == 8) != 0 {
		goto aF
	}
	dA = dz
aG:
	pu = m.G1
	if pu == 0 {
		goto aH
	}
	dB = dA
aI:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(f == 9) != 0 {
		goto aJ
	}
	bE = dB
aK:
	j4 = 1
	pz = m.G1
	if pz != 0 {
		goto aL
	}
	dC = base.B2i32(bE&j4 == 0)
aM:
	pA = m.G1
	if dC|pA == 0 {
		bk = bE >> (uint(j4) % 32)
		goto aN
	}
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(f == 10) != 0 {
		goto aO
	}
	j5 = W
aP:
	bk = j5
aN:
	pE = m.G1
	if pE == 0 {
		goto aQ
	}
	Z = bE
	fQ = dC
aR:
	pF = m.G1
	if pF == 0 {
		goto aS
	}
	dD = fQ
	bG = U
aT:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(f == 11) != 0 {
		goto aU
	}
	dE = dD
aV:
	pL = m.G1
	if pL == 0 {
		goto aW
	}
	bH = dE
	bI = bG
g:
	pM = m.G1
	if pM == 0 {
		goto aX
	}
	kj = ar
	kk = Z
aY:
	as = kj
	cy = kk
	be = bH
	a1 = bI
	ag = am
	ah = bk
	ak = aq
h:
	pN = m.G1
	if pN == 0 {
		goto aZ
	}
	dF = cy
a0:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(f == 12) != 0 {
		goto a1
	}
	dG = dF
a2:
	pS = m.G1
	if pS == 0 {
		goto a3
	}
	dH = dG
a4:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(f == 13) != 0 {
		goto a5
	}
	bJ = dH
a6:
	kl = 1
	pX = m.G1
	if pX != 0 {
		goto a7
	}
	dI = base.B2i32(bJ&kl == 0)
a8:
	pY = m.G1
	if dI|pY == 0 {
		bf = bJ >> (uint(kl) % 32)
		goto a9
	}
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(f == 14) != 0 {
		goto ba
	}
	km = R
bb:
	bf = km
a9:
	p2 = m.G1
	if p2 == 0 {
		goto bc
	}
	aa = bJ
	fR = dI
bd:
	p3 = m.G1
	if p3 == 0 {
		goto be
	}
	dJ = fR
	cz = a1
bf:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(f == 15) != 0 {
		goto bg
	}
	dK = dJ
bh:
	p9 = m.G1
	if dK != 0 {
		goto bi
	}
	ky = 1
bj:
	if ky == 0 {
		ai = c
		at = as
		bN = aa
		a9 = dK
		aT = cz
		au = J
		a2 = K
		av = L
		aw = ag
		ab = bf
		ax = ah
		ay = N
		az = O
		aA = P
		aB = E
		aC = F
		aj = Q
		aD = G
		aE = H
		aF = I
		aN = ak
		goto c
	}
	bL = dK
	bM = cz
l:
	qa = m.G1
	if qa == 0 {
		goto bk
	}
	dL = as
	dM = aa
	dN = bL
	dO = bM
	dP = J
	dQ = K
	dR = L
	dS = ag
	dT = bf
	dU = ah
	dV = N
	dW = O
	dX = P
	dY = E
	dZ = F
	d0 = Q
	d1 = G
	d2 = H
	d3 = I
	e4 = ak
u:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(f == 16) != 0 {
		goto bl
	}
bm:
	qd = m.G1
	if qd == 0 {
		goto bn
	}
	kA = dL
	fS = dM
	fT = dN
	fU = dO
	fV = dP
	fW = dQ
	fX = dR
	fY = dS
	fZ = dT
	f0 = dU
	f1 = dV
	f2 = dW
	f3 = dX
	f4 = dY
	f5 = dZ
	f6 = d0
	f7 = d1
	f8 = d2
	f9 = d3
	i6 = e4
bo:
	qe = m.G1
	if qe == 0 {
		goto bp
	}
	d4 = c
	d5 = kA
bq:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(f == 17) != 0 {
		goto br
	}
bs:
	qi = m.G1
	if qi == 0 {
		goto bt
	}
	kB = d4
	ga = d5
	gb = fS
	gc = fT
	gd = fU
	ge = fV
	gf = fW
	gg = fX
	gh = fY
	gi = fZ
	gj = f0
	gk = f1
	gl = f2
	gm = f3
	gn = f4
	gp = f5
	gq = f6
	gr = f7
	gs = f8
	gt = f9
	i7 = i6
bu:
	qj = m.G1
	if qj == 0 {
		goto bv
	}
	d6 = kB
bw:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(f == 18) != 0 {
		goto bx
	}
by:
	qn = m.G1
	if qn == 0 {
		goto bz
	}
	kC = d6
	kD = ga
	gu = gb
	gv = gc
	gw = gd
	gx = ge
	gy = gf
	gz = gg
	gA = gh
	gB = gi
	gC = gj
	gD = gk
	gE = gl
	gF = gm
	gG = gn
	gH = gp
	gI = gq
	gJ = gr
	gK = gs
	gL = gt
	i8 = i7
bA:
	qo = m.G1
	if qo == 0 {
		goto bB
	}
	d7 = kC
	d8 = kD
bC:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(f == 19) != 0 {
		goto bD
	}
bE:
	qs = m.G1
	if qs == 0 {
		goto bF
	}
	kE = d7
	gM = d8
	gN = gu
	gO = gv
	gP = gw
	gQ = gx
	gR = gy
	gS = gz
	gT = gA
	gU = gB
	gV = gC
	gW = gD
	gX = gE
	gY = gF
	gZ = gG
	g0 = gH
	g1 = gI
	g2 = gJ
	g3 = gK
	g4 = gL
	i9 = i8
bG:
	qt = m.G1
	if qt == 0 {
		goto bH
	}
	d9 = kE
bI:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(f == 20) != 0 {
		goto bJ
	}
bK:
	qx = m.G1
	if qx == 0 {
		goto bL
	}
	kF = d9
	kG = gM
	g5 = gN
	g6 = gO
	g7 = gP
	g8 = gQ
	g9 = gR
	ha = gS
	hb = gT
	hc = gU
	hd = gV
	he = gW
	hf = gX
	hg = gY
	hh = gZ
	hi = g0
	hj = g1
	hk = g2
	hl = g3
	hm = g4
	ja = i9
bM:
	qy = m.G1
	if qy == 0 {
		goto bN
	}
	ea = kF
	eb = kG
bO:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(f == 21) != 0 {
		goto bP
	}
bQ:
	qC = m.G1
	if qC == 0 {
		goto bR
	}
	kH = ea
	hn = eb
	ho = g5
	hp = g6
	hq = g7
	hr = g8
	hs = g9
	ht = ha
	hu = hb
	hv = hc
	hw = hd
	hx = he
	hy = hf
	hz = hg
	hA = hh
	hB = hi
	hC = hj
	hD = hk
	hE = hl
	hF = hm
	jb = ja
bS:
	qD = m.G1
	if qD == 0 {
		goto bT
	}
	ec = kH
bU:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(f == 22) != 0 {
		goto bV
	}
bW:
	qH = m.G1
	if qH == 0 {
		goto bX
	}
	ai = ec
	at = hn
	bN = ho
	a9 = hp
	aT = hq
	au = hr
	a2 = hs
	av = ht
	aw = hu
	ab = hv
	ax = hw
	ay = hx
	az = hy
	aA = hz
	aB = hA
	aC = hB
	aj = hC
	aD = hD
	aE = hE
	aF = hF
	aN = jb
c:
	qI = m.G1
	if qI == 0 {
		goto bY
	}
	ed = bN
bZ:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(f == 23) != 0 {
		goto b0
	}
	hG = ed
b1:
	qN = m.G1
	if qN != 0 {
		goto b2
	}
	ee = base.B2i32(hG&-3 == 0)
b3:
	qO = m.G1
	if qO == 0 {
		goto b4
	}
	ef = ee
b5:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(f == 24) != 0 {
		goto b6
	}
	bO = ef
b7:
	kI = 1
	qS = m.G1
	if qS != 0 {
		goto b8
	}
	eg = base.B2i32(bO&kI == 0)
b9:
	qT = m.G1
	if eg|qT == 0 {
		bg = bO >> (uint(kI) % 32)
		goto ca
	}
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(f == 25) != 0 {
		goto cb
	}
	kJ = a2
cc:
	bg = kJ
ca:
	qX = m.G1
	if qX == 0 {
		goto cd
	}
	ac = bO
	hH = eg
ce:
	qY = m.G1
	if qY == 0 {
		goto cf
	}
	eh = hH
	cA = aT
cg:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(f == 26) != 0 {
		goto ch
	}
	ei = eh
ci:
	q4 = m.G1
	if ei != 0 {
		goto cj
	}
	kV = 1
ck:
	if kV == 0 {
		em = ai
		en = at
		eo = ac
		ep = ei
		eq = cA
		er = bg
		goto m
	}
	bQ = ei
	bR = cA
n:
	q5 = m.G1
	if q5 == 0 {
		goto cl
	}
	hI = ac
	hJ = bQ
	hK = bR
	hL = bg
cm:
	q6 = m.G1
	if q6 == 0 {
		goto cn
	}
	ej = ai
	ek = at
co:
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(f == 27) != 0 {
		goto cp
	}
cq:
	ra = m.G1
	if ra == 0 {
		goto cr
	}
	kX = ej
	hM = ek
	hN = hI
	hO = hJ
	hP = hK
	hQ = hL
cs:
	rb = m.G1
	if rb == 0 {
		goto ct
	}
	el = kX
cu:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(f == 28) != 0 {
		goto cv
	}
cw:
	rf = m.G1
	if rf == 0 {
		goto cx
	}
	em = el
	en = hM
	eo = hN
	ep = hO
	eq = hP
	er = hQ
m:
	rg = m.G1
	if rg != 0 {
		goto cy
	}
	kY = ab
cz:
	hR = em
	bl = en
	bS = kY
	bT = ep
	bU = eq
	a3 = au
	bm = er
	bV = av
	bW = aw
	bX = ab
	bn = ax
	bY = ay
	bZ = az
	b0 = aA
	b1 = aB
	b2 = aC
	b3 = aj
	b4 = aD
	b5 = aE
	b6 = aF
	ce = aN
v:
	rh = m.G1
	if rh == 0 {
		goto cA
	}
	es = hR
cB:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(f == 29) != 0 {
		goto cC
	}
	et = es
cD:
	rm = m.G1
	if rm == 0 {
		goto cE
	}
	eu = et
cF:
	ro = m.G1
	if ro|eu != 0 {
		goto cG
	}
	k0 = a3 >> 1
cH:
	rs = m.G1
	if rs == 0 {
		goto cI
	}
	k1 = eu
	k2 = bT
	k3 = bU
cJ:
	ev = k1
	k4 = bl
	ew = bS
	ex = k2
	cB = k3
	k5 = a3
	k6 = bm
	b7 = bV
	ey = bW
	ez = bX
	eA = bn
	cC = k0
	k7 = bZ
	k8 = b0
	eB = b1
	eC = b2
	eD = b3
	eE = b4
	eF = b5
	eG = b6
	e5 = ce
cK:
	rt = m.G1
	if rt == 0 {
		goto cL
	}
	eH = k4
	cD = k5
	eI = k6
	eJ = k7
	eK = k8
cM:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(f == 31) != 0 {
		goto cN
	}
	eL = ev
cO:
	ry = m.G1
	if ry == 0 {
		goto cP
	}
	la = eL
cQ:
	lb = la
	aU = eH
	ba = ew
	aG = ex
	lc = cB
	eM = cD
	a4 = eI
	ld = b7
	a5 = ey
	le = ez
	lf = eA
	lg = cC
	a6 = eJ
	a7 = eK
	aH = eB
	aI = eC
	aJ = eD
	aK = eE
	aL = eF
	aM = eG
	al = e5
cR:
	rz = m.G1
	if rz == 0 {
		goto cS
	}
	eN = lb
	a8 = lc
	b8 = ld
	an = le
	ao = lf
	ap = lg
cT:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(f == 32) != 0 {
		goto cU
	}
	eO = eN
cV:
	rD = m.G1
	if rD == 0 {
		goto cW
	}
	eP = eO
	eQ = ba
	eR = eM
	aV = b8
	aW = a5
cX:
	rI = m.G1
	if rI == 0 {
		goto cY
	}
	eS = eP
	hS = eR
cZ:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(f == 33) != 0 {
		goto c0
	}
	lk = aU
c1:
	ll = eS
	ad = lk
	bi = hS
c2:
	rM = m.G1
	if rM == 0 {
		goto c3
	}
	hU = ll
	aP = eQ
	bo = a8
	eT = a4
	bp = a6
	bq = a7
c4:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(f == 34) != 0 {
		goto c5
	}
	aQ = aG
c6:
	sq = m.G1
	if sq == 0 {
		goto c7
	}
	aX = hU
	ca = e
	bs = aP
	cb = eT
c8:
	sw = m.G1
	if sw == 0 {
		goto c9
	}
da:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(f == 35) != 0 {
		goto db
	}
o:
	sz = m.G1
	if sz == 0 {
		goto dc
	}
	h3 = aX
dd:
	sA = m.G1
	if sA == 0 {
		goto de
	}
	eV = h3
df:
	sD = m.G1
	if base.B2i32(sD == 0)|base.B2i32(f == 36) != 0 {
		goto dg
	}
	eW = eV
dh:
	sG = m.G1
	if eW != 0 {
		goto di
	}
	lE = 1
dj:
	if lE == 0 {
		eX = eW
		cI = aQ
		goto p
	}
	cH = eW
q:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(f == 37) != 0 {
		goto dk
	}
	lF = aQ
dl:
	eX = cH
	cI = lF
p:
	sK = m.G1
	if sK == 0 {
		goto dm
	}
	lG = eX
	lH = ad
	h4 = ca
	h5 = bs
	h6 = cI
	h7 = bo
	h8 = bi
	h9 = cb
	ia = aV
	ib = aW
	ic = an
	id = ao
	ie = ap
	ig = bp
	ih = bq
	ii = aH
	ij = aI
	ik = aJ
	il = aK
	im = aL
	in = aM
	jc = al
dn:
	sL = m.G1
	if sL == 0 {
		goto do
	}
	eY = lG
	eZ = lH
dp:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(f == 38) != 0 {
		goto dq
	}
dr:
	sP = m.G1
	if sP == 0 {
		goto ds
	}
	lI = eY
	lJ = eZ
	io = h4
	ip = h5
	iq = h6
	ir = h7
	is = h8
	it = h9
	iu = ia
	iv = ib
	iw = ic
	ix = id
	iy = ie
	iz = ig
	iA = ih
	iB = ii
	iC = ij
	iD = ik
	iE = il
	iF = im
	iG = in
	jd = jc
dt:
	sQ = m.G1
	if sQ == 0 {
		goto du
	}
	e0 = lI
	e1 = lJ
dv:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(f == 39) != 0 {
		goto dw
	}
dx:
	sU = m.G1
	if sU == 0 {
		goto dy
	}
	lK = e0
	iH = e1
	iI = io
	iJ = ip
	iK = iq
	iL = ir
	iM = is
	iN = it
	iO = iu
	iP = iv
	iQ = iw
	iR = ix
	iS = iy
	iT = iz
	iU = iA
	iV = iB
	iW = iC
	iX = iD
	iY = iE
	iZ = iF
	i0 = iG
	je = jd
dz:
	sV = m.G1
	if sV == 0 {
		goto dA
	}
	e2 = lK
dB:
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(f == 40) != 0 {
		goto dC
	}
dD:
	sZ = m.G1
	if sZ == 0 {
		goto dE
	}
	cJ = e2
	cK = iH
	cL = iI
	cM = iJ
	cN = iK
	cO = iL
	cP = iM
	cQ = iN
	cR = iO
	cS = iP
	cT = iQ
	cU = iR
	cV = iS
	cW = iT
	cX = iU
	cY = iV
	cZ = iW
	c0 = iX
	c1 = iY
	c2 = iZ
	c3 = i0
	c5 = je
i:
	s0 = m.G1
	if s0 == 0 {
		goto dF
	}
	i1 = cJ
dG:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(f == 41) != 0 {
		goto dH
	}
dI:
	s4 = m.G1
	if s4 == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 96
	lR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(S)))
	lT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	lW = *(*int32)(unsafe.Add(a, uint32(S)+20))
	lX = *(*int32)(unsafe.Add(a, uint32(S)+24))
	lY = *(*int32)(unsafe.Add(a, uint32(S)+28))
	lZ = *(*int32)(unsafe.Add(a, uint32(S)+32))
	te = *(*float64)(unsafe.Add(a, uint32(S)+36))
	l3 = *(*int32)(unsafe.Add(a, uint32(S)+44))
	l4 = *(*int32)(unsafe.Add(a, uint32(S)+48))
	l5 = *(*int32)(unsafe.Add(a, uint32(S)+52))
	l6 = *(*int32)(unsafe.Add(a, uint32(S)+56))
	l7 = *(*int32)(unsafe.Add(a, uint32(S)+60))
	l8 = *(*int32)(unsafe.Add(a, uint32(S)+64))
	l9 = *(*int32)(unsafe.Add(a, uint32(S)+68))
	ma = *(*int32)(unsafe.Add(a, uint32(S)+72))
	mb = *(*int32)(unsafe.Add(a, uint32(S)+76))
	mc = *(*int32)(unsafe.Add(a, uint32(S)+80))
	md = *(*int32)(unsafe.Add(a, uint32(S)+84))
	me = *(*int32)(unsafe.Add(a, uint32(S)+88))
	mf = *(*int32)(unsafe.Add(a, uint32(S)+92))
	mg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c = lS
	aR = mg
	e = lT
	jf = lU
	jg = lV
	jh = lW
	c6 = lX
	e6 = lY
	c7 = lZ
	e7 = l3
	c8 = l4
	c9 = l5
	da = l6
	db = l7
	dc = l8
	dd = l9
	e8 = ma
	e9 = mb
	fa = mc
	fb = md
	fc = me
	fd = mf
	e3 = te
	goto I
a:
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = C
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 4
	ta = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(T))) = g
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(T)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(T)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(T)+92)) = B
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + 96
	m.StepsLeft = b
	return 0
J:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 4
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	f = mn
	goto K
L:
	mp = m.G0
	ji = mp - 224
	m.G0 = ji
	jj = 0
	de = jj
	df = base.B2i32(c < jj)
	d = ji
	goto M
N:
	if df != 0 {
		dL = aR
		dM = de
		dN = df
		dO = c6
		dP = e6
		dQ = c7
		dR = e7
		dS = c8
		dT = c9
		dU = da
		dV = db
		dW = dc
		dX = dd
		dY = e8
		dZ = e9
		d0 = fa
		d1 = fb
		d2 = fc
		d3 = fd
		e4 = e3
		goto u
	}
	cf = 2
	if c != 0 {
		goto dK
	}
	cg = de
	fe = cf
dL:
	if uint32(c) <= uint32(cg) {
		ff = cf
		ch = cg
		goto dM
	}
	ms = *(*int32)(unsafe.Add(a, uint32(cg<<2+aR)))
	ff = ms
	ch = cg + 1
dM:
	if uint32(c) <= uint32(ch) {
		goto dN
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ch<<2+aR)))
	fg = mt
	ci = ch + 1
dO:
	if uint32(c) <= uint32(ci) {
		goto dP
	}
	mu = *(*int32)(unsafe.Add(a, uint32(ci<<2+aR)))
	fh = mu
	cj = ci + 1
dQ:
	if uint32(c) <= uint32(cj) {
		goto dR
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cj<<2+aR)))
	fi = mv
	ck = cj + 1
dS:
	if uint32(c) <= uint32(ck) {
		goto dT
	}
	mw = *(*int32)(unsafe.Add(a, uint32(ck<<2+aR)))
	fj = mw
	cl = ck + 1
dU:
	if uint32(c) <= uint32(cl) {
		goto dV
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cl<<2+aR)))
	fk = mx
	bu = cl + 1
dW:
	if uint32(c) <= uint32(bu) {
		goto dX
	}
	jk = bu << 2
	my = *(*int32)(unsafe.Add(a, uint32(jk+aR)))
	jl = jk
	dg = bu + 1
	fl = my
dY:
	mz = base.B2i32(c != dg)
	if c != dg {
		dL = mz
		dM = jl
		dN = dg
		dO = c6
		dP = ff
		dQ = c7
		dR = fe
		dS = c8
		dT = c9
		dU = da
		dV = db
		dW = dc
		dX = dd
		dY = fh
		dZ = fj
		d0 = fg
		d1 = fi
		d2 = fl
		d3 = fk
		e4 = e3
		goto u
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = bv
	dh = 1
	aS = dh
	ae = bv
	X = bv
	U = c
	J = ff
	K = dh
	L = fe
	Y = bv
	R = bv
	W = bv
	N = c
	O = -9423
	P = dh
	E = fh
	F = fj
	Q = fg
	G = fi
	H = fl
	I = fk
	jm = c - dh
	aY = float64(2.299161e+06)
	goto O
dK:
	mr = *(*int32)(unsafe.Add(a, uint32(aR)))
	cg = 1
	fe = mr
	goto dL
dN:
	fg = 2
	ci = ch
	goto dO
dP:
	fh = cf
	cj = ci
	goto dQ
dR:
	fi = 2
	ck = cj
	goto dS
dT:
	fj = cf
	cl = ck
	goto dU
dV:
	fk = 2
	bu = cl
	goto dW
dX:
	jl = bu
	dg = bu
	fl = cf
	goto dY
P:
	switch jm {
	case 0:
		ev = c
		k4 = aS
		ew = ae
		ex = X
		cB = U
		k5 = J
		k6 = K
		b7 = L
		ey = Y
		ez = R
		eA = W
		cC = N
		k7 = O
		k8 = P
		eB = E
		eC = F
		eD = Q
		eE = G
		eF = H
		eG = I
		e5 = aY
		goto cK
	case 1:
		hR = c
		bl = aS
		bS = ae
		bT = X
		bU = U
		a3 = J
		bm = K
		bV = L
		bW = Y
		bX = R
		bn = W
		bY = N
		bZ = O
		b0 = P
		b1 = E
		b2 = F
		b3 = Q
		b4 = G
		b5 = H
		b6 = I
		ce = aY
		goto v
	case 2:
		ai = c
		at = aS
		bN = ae
		a9 = X
		aT = U
		au = J
		a2 = K
		av = L
		aw = Y
		ab = R
		ax = W
		ay = N
		az = O
		aA = P
		aB = E
		aC = F
		aj = Q
		aD = G
		aE = H
		aF = I
		aN = aY
		goto c
	case 3:
		as = aS
		cy = ae
		be = X
		a1 = U
		ag = Y
		ah = W
		ak = aY
		goto h
	case 4:
		ar = aS
		cx = ae
		bd = X
		am = Y
		aq = aY
		goto f
	case 5:
		jO = aS
		a0 = aY
		goto ag
	case 6:
		dm = aS
		cd = aY
		goto k
	case 7:
	default:
		lb = c
		aU = aS
		ba = ae
		aG = X
		lc = U
		eM = J
		a4 = K
		ld = L
		a5 = Y
		le = R
		lf = W
		lg = N
		a6 = O
		a7 = P
		aH = E
		aI = F
		aJ = Q
		aK = G
		aL = H
		aM = I
		al = aY
		goto cR
	}
	goto Q
R:
	jo = 0
	mC = m.G1
	if mC == 2 {
		goto dZ
	}
	af = H
	jp = jo
	bt = float64(0)
d0:
	mJ = m.G1
	if mJ == 2 {
		goto d1
	}
	bw = jo
d2:
	mQ = m.G1
	if mQ != 0 {
		goto d3
	}
	fn = base.B2i32(af == 0)
d4:
	mR = m.G1
	if mR == 0 {
		goto d5
	}
	fo = fn
d6:
	mT = m.G1
	js = 0
	if base.B2i32(mT == js)|base.B2i32(bw == js) != 0 {
		goto d7
	}
d8:
	mV = m.G1
	if mV == 0 {
		goto d9
	}
	jt = fo
ea:
	mW = m.G1
	if mW == 0 {
		goto eb
	}
	bx = jt
ec:
	mY = m.G1
	if mY == 0 {
		goto ed
	}
ee:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(bw == 1) != 0 {
		goto ef
	}
	i2 = bt
eg:
	m1 = m.G1
	if m1 == 0 {
		goto eh
	}
	i3 = i2
ei:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(bw == 2) != 0 {
		goto ej
	}
	i4 = i3
ek:
	m4 = m.G1
	if m4 == 0 {
		goto el
	}
	i5 = i4
em:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(bw == 3) != 0 {
		goto en
	}
eo:
	m7 = m.G1
	if m7 == 0 {
		goto ep
	}
	lL = i5
eq:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(bw == 4) != 0 {
		goto er
	}
	jw = af
es:
	nb = m.G1
	if nb == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	nl = m.G1
	if nl == 1 {
		g = c
		h = aS
		i = e
		j = ae
		k = X
		l = U
		n = J
		o = K
		p = L
		q = Y
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = aY
		C = 0
		goto a
	}
	aZ = cc
	goto S
dZ:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 16
	mG = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(fm)))
	mI = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	tf = *(*float64)(unsafe.Add(a, uint32(fm)+8))
	af = mH
	jp = mI
	bt = tf
	goto d0
d:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = cn
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = af
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = cm
	*(*float64)(unsafe.Add(a, uint32(fp)+8)) = c4
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 16
	cc = float64(0)
	goto b
d1:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	bw = mP
	goto d2
d3:
	fn = jp
	goto d4
d5:
	if fn == 0 {
		goto eu
	}
ev:
	jq = 0
	jr = base.B2i32(af&1 == jq)
	if jr == jq {
		goto ew
	}
	fo = jr
	goto d6
eu:
	mS = base.B2i32(af&3 == 0)
	if af&3 == 0 {
		jt = mS
		goto ea
	}
	goto ev
ew:
	cc = base.F64_convert_i32_s(af >> 1)
	goto b
d7:
	m.StepsLeft = b - 1
	Fn3930(m, af, 16798671)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		cm = fo
		c4 = bt
		cn = 0
		goto d
	}
	goto d8
d9:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	mX = *(*int32)(unsafe.Add(a, uint32(af)))
	bx = mX&31 - 4
	goto ec
ed:
	switch bx {
	case 0:
		goto ex
	case 1:
		i5 = bt
		goto em
	default:
		lL = bt
		goto eq
	case 6:
	case 11:
		i3 = bt
		goto ei
	}
	goto ee
ex:
	tg = *(*float64)(unsafe.Add(a, uint32(af+12)))
	cc = tg
	goto b
ef:
	m.StepsLeft = b - 1
	th = Fn3195(m, af)
	a = m.M
	b = m.StepsLeft
	ju = 1
	m0 = m.G1
	if m0 == ju {
		cm = bx
		c4 = bt
		cn = ju
		goto d
	}
	i2 = th
	goto eg
eh:
	cc = i2
	goto b
ej:
	m.StepsLeft = b - 1
	ti = Fn6006(m, af)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		cm = bx
		c4 = i3
		cn = 2
		goto d
	}
	i4 = ti
	goto ek
el:
	cc = i4
	goto b
en:
	m.StepsLeft = b - 1
	Fn3930(m, af, 16798671)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		cm = bx
		c4 = i5
		cn = 3
		goto d
	}
	goto eo
ep:
	base.Wasm_trap_unreachable()
	for {
	}
er:
	jv = 4
	m.StepsLeft = b - 1
	m9 = Fn5985(m, af, jv, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		cm = bx
		c4 = lL
		cn = jv
		goto d
	}
	jw = m9
	goto es
et:
	tj = *(*float64)(unsafe.Add(a, uint32(jw+12)))
	cc = tj
	goto b
T:
	jx = base.F64_ne(aZ, aZ)
	if jx != 0 {
		fq = jx
		goto w
	}
	jy = base.F64_eq(base.F64_abs(aZ), math.Float64frombits(uint64(0x7ff0000000000000)))
	if jy != 0 {
		dm = jy
		cd = aZ
		goto k
	}
	jz = base.F64_lt(aZ, float64(2.298874e+06))
	if jz != 0 {
		fq = jz
		goto w
	}
	jA = base.B2i32(base.F64_gt(aZ, float64(2.426355e+06)) == 0)
	if base.F64_gt(aZ, float64(2.426355e+06)) == 0 {
		dm = jA
		cd = aZ
		goto k
	}
	fq = jA
w:
	fr = fq
	goto U
V:
	co = 0
	no = m.G1
	if no == 2 {
		goto ey
	}
	cq = 16897266
	by = co
	jB = co
	jC = co
	fs = co
ez:
	ny = m.G1
	if ny == 2 {
		goto eA
	}
	di = co
eB:
	nF = m.G1
	if nF == 0 {
		goto eC
	}
	ft = jB
	bb = jC
eD:
	nJ = m.G1
	if nJ == 0 {
		goto eE
	}
	dj = ft
eF:
	nK = m.G1
	jE = 0
	if base.B2i32(nK == jE)|base.B2i32(di == jE) != 0 {
		goto eG
	}
	dk = dj
eH:
	nN = m.G1
	if nN == 0 {
		goto eI
	}
	dl = fs
eJ:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(di == 1) != 0 {
		goto eK
	}
	fu = by
eL:
	nS = m.G1
	if nS == 0 {
		goto eM
	}
	fv = cq
	fw = fu
	fx = dk
eN:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(di == 2) != 0 {
		goto eO
	}
x:
	nY = m.G1
	if nY == 0 {
		goto eP
	}
y:
	jH = 1
	n8 = m.G1
	if n8 == jH {
		g = c
		h = fr
		i = e
		j = ae
		k = X
		l = U
		n = J
		o = K
		p = L
		q = Y
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = aZ
		C = jH
		goto a
	}
	goto W
ey:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 20
	ns = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(ns)))
	nt = *(*int32)(unsafe.Add(a, uint32(cp)))
	nu = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	nw = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	nx = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = nt
	by = nx
	jB = nu
	jC = nv
	fs = nw
	goto ez
r:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = fC
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = fy
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = fz
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(cr)+16)) = fB
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 20
	goto y
eA:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 4
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	di = nE
	goto eB
eC:
	nG = m.G0
	jD = nG - 16
	m.G0 = jD
	m.StepsLeft = b - 1
	nH = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	ft = base.B2i32(nI&-3 == 0)
	bb = jD
	goto eD
eE:
	if ft != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = by
	dj = bb + 8
	goto eF
eG:
	m.StepsLeft = b - 1
	nL = Fn8720(m, dj)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		fy = cq
		fz = by
		fA = dj
		fB = fs
		fC = 0
		goto r
	}
	dk = nL
	goto eH
eI:
	nO = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	dl = nO
	goto eJ
eK:
	m.StepsLeft = b - 1
	nQ = Fn3894(m, 0, dk, dl, cq, by)
	a = m.M
	b = m.StepsLeft
	jF = 1
	nR = m.G1
	if nR == jF {
		fy = cq
		fz = by
		fA = dk
		fB = dl
		fC = jF
		goto r
	}
	fu = nQ
	goto eL
eM:
	nT = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = fu
	nU = *(*int32)(unsafe.Add(a, _consts[2]))
	fv = nT
	fw = nU
	fx = bb + 12
	goto eN
eO:
	jG = 1
	m.StepsLeft = b - 1
	nW = Fn8603(m, fv, fw, jG, fx)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == jG {
		fy = fv
		fz = fw
		fA = fx
		fB = dl
		fC = 2
		goto r
	}
	goto x
eP:
	m.G0 = bb + 16
	goto y
X:
	lM = aZ
	goto Y
Z:
	dn = dm
	goto aa
ab:
	m.StepsLeft = b - 1
	oc = Fn375(m, I, dn)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		g = c
		h = dn
		i = e
		j = ae
		k = X
		l = U
		n = J
		o = K
		p = L
		q = Y
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = cd
		C = 2
		goto a
	}
	do = oc
	goto ac
ad:
	if do != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 0
	goto ae
af:
	cs = 0
	og = m.G1
	if og == 2 {
		goto eQ
	}
	cu = 16897321
	bz = cs
	jI = cs
	jJ = cs
	fD = cs
eR:
	oq = m.G1
	if oq == 2 {
		goto eS
	}
	dp = cs
eT:
	ox = m.G1
	if ox == 0 {
		goto eU
	}
	fE = jI
	bc = jJ
eV:
	oB = m.G1
	if oB == 0 {
		goto eW
	}
	dq = fE
eX:
	oC = m.G1
	jL = 0
	if base.B2i32(oC == jL)|base.B2i32(dp == jL) != 0 {
		goto eY
	}
	dr = dq
eZ:
	oF = m.G1
	if oF == 0 {
		goto e0
	}
	ds = fD
e1:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(dp == 1) != 0 {
		goto e2
	}
	fF = bz
e3:
	oK = m.G1
	if oK == 0 {
		goto e4
	}
	fG = cu
	fH = fF
	fI = dr
e5:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(dp == 2) != 0 {
		goto e6
	}
z:
	oQ = m.G1
	if oQ == 0 {
		goto e7
	}
A:
	o0 = m.G1
	if o0 == 1 {
		g = c
		h = do
		i = e
		j = ae
		k = X
		l = U
		n = J
		o = K
		p = L
		q = Y
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = cd
		C = 3
		goto a
	}
	goto t
eQ:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 20
	ok = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(ct)))
	om = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	on = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	op = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = ol
	bz = op
	jI = om
	jJ = on
	fD = oo
	goto eR
s:
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = fN
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 4
	oW = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = fJ
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = fK
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = fM
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + 20
	goto A
eS:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 4
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	dp = ow
	goto eT
eU:
	oy = m.G0
	jK = oy - 16
	m.G0 = jK
	m.StepsLeft = b - 1
	oz = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	fE = base.B2i32(oA&-3 == 0)
	bc = jK
	goto eV
eW:
	if fE != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = bz
	dq = bc + 8
	goto eX
eY:
	m.StepsLeft = b - 1
	oD = Fn8720(m, dq)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		fJ = cu
		fK = bz
		fL = dq
		fM = fD
		fN = 0
		goto s
	}
	dr = oD
	goto eZ
e0:
	oG = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ds = oG
	goto e1
e2:
	m.StepsLeft = b - 1
	oI = Fn3894(m, 0, dr, ds, cu, bz)
	a = m.M
	b = m.StepsLeft
	jM = 1
	oJ = m.G1
	if oJ == jM {
		fJ = cu
		fK = bz
		fL = dr
		fM = ds
		fN = jM
		goto s
	}
	fF = oI
	goto e3
e4:
	oL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = fF
	oM = *(*int32)(unsafe.Add(a, _consts[2]))
	fG = oL
	fH = oM
	fI = bc + 12
	goto e5
e6:
	jN = 1
	m.StepsLeft = b - 1
	oO = Fn8603(m, fG, fH, jN, fI)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == jN {
		fJ = fG
		fK = fH
		fL = fI
		fM = ds
		fN = 2
		goto s
	}
	goto z
e7:
	m.G0 = bc + 16
	goto A
ah:
	o2 = *(*int32)(unsafe.Add(a, _consts[3]))
	dt = o2
	goto ai
aj:
	m.StepsLeft = b - 1
	o4 = Fn5966(m, F, dt)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		g = c
		h = dt
		i = e
		j = ae
		k = X
		l = U
		n = J
		o = K
		p = L
		q = Y
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = a0
		C = 4
		goto a
	}
	du = o4
	goto ak
al:
	o7 = base.B2i32(du&-3 == 0)
	if du&-3 == 0 {
		kA = o7
		fS = ae
		fT = X
		fU = U
		fV = J
		fW = K
		fX = L
		fY = Y
		fZ = R
		f0 = W
		f1 = N
		f2 = O
		f3 = P
		f4 = E
		f5 = F
		f6 = Q
		f7 = G
		f8 = H
		f9 = I
		i6 = a0
		goto bo
	}
	dv = d + 220
	goto am
an:
	m.StepsLeft = b - 1
	o9 = Fn376(m, F, dv)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		g = c
		h = dv
		i = e
		j = ae
		k = X
		l = U
		n = J
		o = K
		p = L
		q = Y
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = a0
		C = 5
		goto a
	}
	bA = o9
	goto ao
ap:
	dw = ae
	goto aq
as:
	m.StepsLeft = b - 1
	pe = Fn5792(m, bA)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		g = c
		h = bA
		i = e
		j = dw
		k = X
		l = U
		n = J
		o = K
		p = L
		q = Y
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = a0
		C = 6
		goto a
	}
	jQ = pe
	goto at
au:
	jR = *(*int32)(unsafe.Add(a, uint32(d)+220))
	aO = jR
	fO = base.B2i32(jR == 0)
	goto av
aw:
	if fO != 0 {
		goto B
	}
	if aO&3 != 0 {
		goto B
	}
	pi = *(*int32)(unsafe.Add(a, uint32(aO)))
	bB = X
	jW = pi & 31
e8:
	jX = jW - 10
	switch jX {
	case 0:
		cw = jX
		bD = bB
		goto e
	default:
	case 5:
		goto e9
	case 11:
		goto fa
	}
fb:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 1
	pj = *(*int32)(unsafe.Add(a, _consts[4]))
	dx = pj
	bC = d + 176
	goto ax
e9:
	jZ = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	j0 = base.B2i32(jZ != 1)
	if jZ != 1 {
		cw = j0
		bD = bB
		goto e
	}
	ar = 1
	cx = j0
	bd = bB
	am = bj
	aq = a0
	goto f
fa:
	jY = base.B2i32(2 <= uint32(aO))
	if 2 <= uint32(aO) {
		cw = jY
		bD = bB
		goto e
	}
	ar = 1
	cx = jY
	bd = bB
	am = bj
	aq = a0
	goto f
B:
	jS = base.I32_rotl(aO, int32(31))
	jT = base.B2i32(5 < uint32(jS))
	jU = 1
	if jU<<(uint(jS)%32)&43 != 0 {
		goto fc
	}
	jV = jU
fd:
	if jV == 0 {
		goto fb
	}
	bB = jT
	jW = aO&1 | 20
	goto e8
fc:
	jV = jT
	goto fd
ay:
	j1 = 1
	m.StepsLeft = b - 1
	pl = Fn8516(m, aO, dx, j1, bC)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == j1 {
		g = c
		h = aO
		i = e
		j = dx
		k = bC
		l = U
		n = J
		o = K
		p = L
		q = bj
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = a0
		C = 7
		goto a
	}
	dy = pl
	goto az
aA:
	j2 = base.B2i32(dy == 0)
	if dy == 0 {
		cw = j2
		bD = bC
		goto e
	}
	ar = 1
	cx = j2
	bd = bC
	am = bj
	aq = a0
	goto f
aB:
	tk = *(*float64)(unsafe.Add(a, _consts[5]))
	fP = base.F64_lt(tk, base.F64_convert_i32_u(c))
	if fP != 0 {
		kB = c
		ga = aO
		gb = fP
		gc = bD
		gd = U
		ge = J
		gf = K
		gg = L
		gh = bj
		gi = R
		gj = W
		gk = N
		gl = O
		gm = P
		gn = E
		gp = F
		gq = Q
		gr = G
		gs = H
		gt = I
		i7 = a0
		goto bu
	}
	j3 = fP
	goto aC
aD:
	pq = *(*int32)(unsafe.Add(a, _consts[3]))
	dz = pq
	goto aE
aF:
	m.StepsLeft = b - 1
	ps = Fn5966(m, G, dz)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		g = c
		h = ar
		i = e
		j = dz
		k = bd
		l = U
		n = J
		o = K
		p = L
		q = am
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = aq
		C = 8
		goto a
	}
	dA = ps
	goto aG
aH:
	pv = base.B2i32(dA&-3 == 0)
	if dA&-3 == 0 {
		kC = c
		kD = ar
		gu = pv
		gv = bd
		gw = U
		gx = J
		gy = K
		gz = L
		gA = am
		gB = R
		gC = W
		gD = N
		gE = O
		gF = P
		gG = E
		gH = F
		gI = Q
		gJ = G
		gK = H
		gL = I
		i8 = aq
		goto bA
	}
	dB = d + 220
	goto aI
aJ:
	m.StepsLeft = b - 1
	px = Fn377(m, G, dB)
	a = m.M
	b = m.StepsLeft
	py = m.G1
	if py == 1 {
		g = c
		h = ar
		i = e
		j = dB
		k = bd
		l = U
		n = J
		o = K
		p = L
		q = am
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = aq
		C = 9
		goto a
	}
	bE = px
	goto aK
aL:
	dC = bd
	goto aM
aO:
	m.StepsLeft = b - 1
	pC = Fn5792(m, bE)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		g = c
		h = ar
		i = e
		j = bE
		k = dC
		l = U
		n = J
		o = K
		p = L
		q = am
		r = R
		s = W
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = aq
		C = 10
		goto a
	}
	j5 = pC
	goto aP
aQ:
	j6 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	Z = j6
	fQ = base.B2i32(j6 == 0)
	goto aR
aS:
	if fQ != 0 {
		goto C
	}
	if Z&3 != 0 {
		goto C
	}
	pG = *(*int32)(unsafe.Add(a, uint32(Z)))
	bF = U
	kb = pG & 31
fe:
	kc = kb - 10
	switch kc {
	case 0:
		bH = kc
		bI = bF
		goto g
	default:
	case 5:
		goto ff
	case 11:
		goto fg
	}
fh:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 1
	pH = *(*int32)(unsafe.Add(a, _consts[4]))
	dD = pH
	bG = d + 160
	goto aT
ff:
	ke = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	kf = base.B2i32(ke != 1)
	if ke != 1 {
		bH = kf
		bI = bF
		goto g
	}
	as = ar
	cy = Z
	be = kf
	a1 = bF
	ag = am
	ah = bk
	ak = aq
	goto h
fg:
	kd = base.B2i32(2 <= uint32(Z))
	if 2 <= uint32(Z) {
		bH = kd
		bI = bF
		goto g
	}
	as = ar
	cy = Z
	be = kd
	a1 = bF
	ag = am
	ah = bk
	ak = aq
	goto h
C:
	j7 = base.I32_rotl(Z, int32(31))
	j8 = base.B2i32(5 < uint32(j7))
	j9 = 1
	if j9<<(uint(j7)%32)&43 != 0 {
		goto fi
	}
	ka = j9
fj:
	if ka == 0 {
		goto fh
	}
	bF = j8
	kb = Z&1 | 20
	goto fe
fi:
	ka = j8
	goto fj
aU:
	kg = 1
	m.StepsLeft = b - 1
	pJ = Fn8516(m, Z, dD, kg, bG)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == kg {
		g = c
		h = ar
		i = e
		j = Z
		k = dD
		l = bG
		n = J
		o = K
		p = L
		q = am
		r = R
		s = bk
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = aq
		C = 11
		goto a
	}
	dE = pJ
	goto aV
aW:
	kh = base.B2i32(dE == 0)
	if dE == 0 {
		bH = kh
		bI = bG
		goto g
	}
	as = ar
	cy = Z
	be = kh
	a1 = bG
	ag = am
	ah = bk
	ak = aq
	goto h
aX:
	ki = base.B2i32(6 <= uint32(c))
	if 6 <= uint32(c) {
		kE = c
		gM = Z
		gN = ki
		gO = bH
		gP = bI
		gQ = J
		gR = K
		gS = L
		gT = am
		gU = R
		gV = bk
		gW = N
		gX = O
		gY = P
		gZ = E
		g0 = F
		g1 = Q
		g2 = G
		g3 = H
		g4 = I
		i9 = aq
		goto bG
	}
	kj = Z
	kk = ki
	goto aY
aZ:
	pO = *(*int32)(unsafe.Add(a, _consts[3]))
	dF = pO
	goto a0
a1:
	m.StepsLeft = b - 1
	pQ = Fn5966(m, E, dF)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		g = c
		h = as
		i = e
		j = dF
		k = be
		l = a1
		n = J
		o = K
		p = L
		q = ag
		r = R
		s = ah
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = ak
		C = 12
		goto a
	}
	dG = pQ
	goto a2
a3:
	pT = base.B2i32(dG&-3 == 0)
	if dG&-3 == 0 {
		kF = c
		kG = as
		g5 = pT
		g6 = be
		g7 = a1
		g8 = J
		g9 = K
		ha = L
		hb = ag
		hc = R
		hd = ah
		he = N
		hf = O
		hg = P
		hh = E
		hi = F
		hj = Q
		hk = G
		hl = H
		hm = I
		ja = ak
		goto bM
	}
	dH = d + 220
	goto a4
a5:
	m.StepsLeft = b - 1
	pV = Fn378(m, E, dH)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		g = c
		h = as
		i = e
		j = dH
		k = be
		l = a1
		n = J
		o = K
		p = L
		q = ag
		r = R
		s = ah
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = ak
		C = 13
		goto a
	}
	bJ = pV
	goto a6
a7:
	dI = be
	goto a8
ba:
	m.StepsLeft = b - 1
	p0 = Fn5792(m, bJ)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		g = c
		h = as
		i = e
		j = bJ
		k = dI
		l = a1
		n = J
		o = K
		p = L
		q = ag
		r = R
		s = ah
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = ak
		C = 14
		goto a
	}
	km = p0
	goto bb
bc:
	kn = *(*int32)(unsafe.Add(a, uint32(d)+220))
	aa = kn
	fR = base.B2i32(kn == 0)
	goto bd
be:
	if fR != 0 {
		goto D
	}
	if aa&3 != 0 {
		goto D
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	bK = a1
	ks = p4 & 31
fk:
	kt = ks - 10
	switch kt {
	case 0:
		bL = kt
		bM = bK
		goto l
	default:
	case 5:
		goto fl
	case 11:
		goto fm
	}
fn:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 1
	p5 = *(*int32)(unsafe.Add(a, _consts[4]))
	dJ = p5
	cz = d + 144
	goto bf
fl:
	kv = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	kw = base.B2i32(kv != 1)
	if kv != 1 {
		bL = kw
		bM = bK
		goto l
	}
	ai = c
	at = as
	bN = aa
	a9 = kw
	aT = bK
	au = J
	a2 = K
	av = L
	aw = ag
	ab = bf
	ax = ah
	ay = N
	az = O
	aA = P
	aB = E
	aC = F
	aj = Q
	aD = G
	aE = H
	aF = I
	aN = ak
	goto c
fm:
	ku = base.B2i32(uint32(aa) < 2)
	if uint32(aa) < 2 {
		ai = c
		at = as
		bN = aa
		a9 = ku
		aT = bK
		au = J
		a2 = K
		av = L
		aw = ag
		ab = bf
		ax = ah
		ay = N
		az = O
		aA = P
		aB = E
		aC = F
		aj = Q
		aD = G
		aE = H
		aF = I
		aN = ak
		goto c
	}
	bL = ku
	bM = bK
	goto l
D:
	ko = base.I32_rotl(aa, int32(31))
	kp = base.B2i32(5 < uint32(ko))
	kq = 1
	if kq<<(uint(ko)%32)&43 != 0 {
		goto fo
	}
	kr = kq
fp:
	if kr == 0 {
		goto fn
	}
	bK = kp
	ks = aa&1 | 20
	goto fk
fo:
	kr = kp
	goto fp
bg:
	kx = 1
	m.StepsLeft = b - 1
	p7 = Fn8516(m, aa, dJ, kx, cz)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == kx {
		g = c
		h = as
		i = e
		j = aa
		k = dJ
		l = cz
		n = J
		o = K
		p = L
		q = ag
		r = bf
		s = ah
		t = N
		u = O
		v = P
		w = E
		x = F
		y = Q
		z = G
		A = H
		B = I
		D = ak
		C = 15
		goto a
	}
	dK = p7
	goto bh
bi:
	ky = p9
	goto bj
bk:
	kz = base.B2i32(5 <= uint32(c))
	if 5 <= uint32(c) {
		kH = c
		hn = aa
		ho = kz
		hp = bL
		hq = bM
		hr = J
		hs = K
		ht = L
		hu = ag
		hv = bf
		hw = ah
		hx = N
		hy = O
		hz = P
		hA = E
		hB = F
		hC = Q
		hD = G
		hE = H
		hF = I
		jb = ak
		goto bS
	}
	ai = c
	at = aa
	bN = kz
	a9 = bL
	aT = bM
	au = J
	a2 = K
	av = L
	aw = ag
	ab = bf
	ax = ah
	ay = N
	az = O
	aA = P
	aB = E
	aC = F
	aj = Q
	aD = G
	aE = H
	aF = I
	aN = ak
	goto c
bl:
	m.StepsLeft = b - 1
	Fn8492(m, c, 0, 8)
	a = m.M
	b = m.StepsLeft
	qc = m.G1
	if qc == 1 {
		g = c
		h = dL
		i = e
		j = dM
		k = dN
		l = dO
		n = dP
		o = dQ
		p = dR
		q = dS
		r = dT
		s = dU
		t = dV
		u = dW
		v = dX
		w = dY
		x = dZ
		y = d0
		z = d1
		A = d2
		B = d3
		D = e4
		C = 16
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16890793
	qf = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = qf
	d5 = d + 32
	goto bq
br:
	m.StepsLeft = b - 1
	Fn3887(m, d4, 16967051, d5)
	a = m.M
	b = m.StepsLeft
	qh = m.G1
	if qh == 1 {
		g = d4
		h = d5
		i = e
		j = fS
		k = fT
		l = fU
		n = fV
		o = fW
		p = fX
		q = fY
		r = fZ
		s = f0
		t = f1
		u = f2
		v = f3
		w = f4
		x = f5
		y = f6
		z = f7
		A = f8
		B = f9
		D = i6
		C = 17
		goto a
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	qk = *(*int32)(unsafe.Add(a, _consts[6]))
	d6 = qk
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn3887(m, d6, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		g = d6
		h = ga
		i = e
		j = gb
		k = gc
		l = gd
		n = ge
		o = gf
		p = gg
		q = gh
		r = gi
		s = gj
		t = gk
		u = gl
		v = gm
		w = gn
		x = gp
		y = gq
		z = gr
		A = gs
		B = gt
		D = i7
		C = 18
		goto a
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 16866808
	qp = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = qp
	d8 = d + 48
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn3887(m, d7, 16967051, d8)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		g = d7
		h = d8
		i = e
		j = gu
		k = gv
		l = gw
		n = gx
		o = gy
		p = gz
		q = gA
		r = gB
		s = gC
		t = gD
		u = gE
		v = gF
		w = gG
		x = gH
		y = gI
		z = gJ
		A = gK
		B = gL
		D = i8
		C = 19
		goto a
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	qu = *(*int32)(unsafe.Add(a, _consts[6]))
	d9 = qu
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn3887(m, d9, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		g = d9
		h = gM
		i = e
		j = gN
		k = gO
		l = gP
		n = gQ
		o = gR
		p = gS
		q = gT
		r = gU
		s = gV
		t = gW
		u = gX
		v = gY
		w = gZ
		x = g0
		y = g1
		z = g2
		A = g3
		B = g4
		D = i9
		C = 20
		goto a
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 16819813
	qz = *(*int32)(unsafe.Add(a, _consts[0]))
	ea = qz
	eb = d - -64
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn3887(m, ea, 16967051, eb)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		g = ea
		h = eb
		i = e
		j = g5
		k = g6
		l = g7
		n = g8
		o = g9
		p = ha
		q = hb
		r = hc
		s = hd
		t = he
		u = hf
		v = hg
		w = hh
		x = hi
		y = hj
		z = hk
		A = hl
		B = hm
		D = ja
		C = 21
		goto a
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	qE = *(*int32)(unsafe.Add(a, _consts[6]))
	ec = qE
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3887(m, ec, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		g = ec
		h = hn
		i = e
		j = ho
		k = hp
		l = hq
		n = hr
		o = hs
		p = ht
		q = hu
		r = hv
		s = hw
		t = hx
		u = hy
		v = hz
		w = hA
		x = hB
		y = hC
		z = hD
		A = hE
		B = hF
		D = jb
		C = 22
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	qJ = *(*int32)(unsafe.Add(a, _consts[3]))
	ed = qJ
	goto bZ
b0:
	m.StepsLeft = b - 1
	qL = Fn5966(m, aj, ed)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		g = ai
		h = at
		i = e
		j = ed
		k = a9
		l = aT
		n = au
		o = a2
		p = av
		q = aw
		r = ab
		s = ax
		t = ay
		u = az
		v = aA
		w = aB
		x = aC
		y = aj
		z = aD
		A = aE
		B = aF
		D = aN
		C = 23
		goto a
	}
	hG = qL
	goto b1
b2:
	ee = hG
	goto b3
b4:
	if ee != 0 {
		hI = ee
		hJ = a9
		hK = aT
		hL = a2
		goto cm
	}
	ef = d + 220
	goto b5
b6:
	m.StepsLeft = b - 1
	qQ = Fn347(m, aj, ef)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		g = ai
		h = at
		i = e
		j = ef
		k = a9
		l = aT
		n = au
		o = a2
		p = av
		q = aw
		r = ab
		s = ax
		t = ay
		u = az
		v = aA
		w = aB
		x = aC
		y = aj
		z = aD
		A = aE
		B = aF
		D = aN
		C = 24
		goto a
	}
	bO = qQ
	goto b7
b8:
	eg = a9
	goto b9
cb:
	m.StepsLeft = b - 1
	qV = Fn5792(m, bO)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		g = ai
		h = at
		i = e
		j = bO
		k = eg
		l = aT
		n = au
		o = a2
		p = av
		q = aw
		r = ab
		s = ax
		t = ay
		u = az
		v = aA
		w = aB
		x = aC
		y = aj
		z = aD
		A = aE
		B = aF
		D = aN
		C = 25
		goto a
	}
	kJ = qV
	goto cc
cd:
	kK = *(*int32)(unsafe.Add(a, uint32(d)+220))
	ac = kK
	hH = base.B2i32(kK == 0)
	goto ce
cf:
	if hH != 0 {
		goto E
	}
	if ac&3 != 0 {
		goto E
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	bP = aT
	kP = qZ & 31
fq:
	kQ = kP - 10
	switch kQ {
	case 0:
		bQ = kQ
		bR = bP
		goto n
	default:
	case 5:
		goto fr
	case 11:
		goto fs
	}
ft:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 1
	q0 = *(*int32)(unsafe.Add(a, _consts[4]))
	eh = q0
	cA = d + 128
	goto cg
fr:
	kS = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	kT = base.B2i32(kS != 1)
	if kS != 1 {
		bQ = kT
		bR = bP
		goto n
	}
	em = ai
	en = at
	eo = ac
	ep = kT
	eq = bP
	er = bg
	goto m
fs:
	kR = base.B2i32(uint32(ac) < 2)
	if uint32(ac) < 2 {
		em = ai
		en = at
		eo = ac
		ep = kR
		eq = bP
		er = bg
		goto m
	}
	bQ = kR
	bR = bP
	goto n
E:
	kL = base.I32_rotl(ac, int32(31))
	kM = base.B2i32(5 < uint32(kL))
	kN = 1
	if kN<<(uint(kL)%32)&43 != 0 {
		goto fu
	}
	kO = kN
fv:
	if kO == 0 {
		goto ft
	}
	bP = kM
	kP = ac&1 | 20
	goto fq
fu:
	kO = kM
	goto fv
ch:
	kU = 1
	m.StepsLeft = b - 1
	q2 = Fn8516(m, ac, eh, kU, cA)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == kU {
		g = ai
		h = at
		i = e
		j = ac
		k = eh
		l = cA
		n = au
		o = bg
		p = av
		q = aw
		r = ab
		s = ax
		t = ay
		u = az
		v = aA
		w = aB
		x = aC
		y = aj
		z = aD
		A = aE
		B = aF
		D = aN
		C = 26
		goto a
	}
	ei = q2
	goto ci
cj:
	kV = q4
	goto ck
cl:
	kW = base.B2i32(4 <= uint32(ai))
	if 4 <= uint32(ai) {
		kX = kW
		hM = ac
		hN = ab
		hO = bQ
		hP = bR
		hQ = bg
		goto cs
	}
	hR = kW
	bl = ac
	bS = ab
	bT = bQ
	bU = bR
	a3 = au
	bm = bg
	bV = av
	bW = aw
	bX = ab
	bn = ax
	bY = ay
	bZ = az
	b0 = aA
	b1 = aB
	b2 = aC
	b3 = aj
	b4 = aD
	b5 = aE
	b6 = aF
	ce = aN
	goto v
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 16781380
	q7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = q7
	ek = d + 80
	goto co
cp:
	m.StepsLeft = b - 1
	Fn3887(m, ej, 16967051, ek)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		g = ej
		h = ek
		i = e
		j = hI
		k = hJ
		l = hK
		n = au
		o = hL
		p = av
		q = aw
		r = ab
		s = ax
		t = ay
		u = az
		v = aA
		w = aB
		x = aC
		y = aj
		z = aD
		A = aE
		B = aF
		D = aN
		C = 27
		goto a
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	rc = *(*int32)(unsafe.Add(a, _consts[6]))
	el = rc
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn3887(m, el, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		g = el
		h = hM
		i = e
		j = hN
		k = hO
		l = hP
		n = au
		o = hQ
		p = av
		q = aw
		r = ab
		s = ax
		t = ay
		u = az
		v = aA
		w = aB
		x = aC
		y = aj
		z = aD
		A = aE
		B = aF
		D = aN
		C = 28
		goto a
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	kY = eo
	goto cz
cA:
	ri = *(*int32)(unsafe.Add(a, _consts[3]))
	es = ri
	goto cB
cC:
	m.StepsLeft = b - 1
	rk = Fn5966(m, a3, es)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		g = es
		h = bl
		i = e
		j = bS
		k = bT
		l = bU
		n = a3
		o = bm
		p = bV
		q = bW
		r = bX
		s = bn
		t = bY
		u = bZ
		v = b0
		w = b1
		x = b2
		y = b3
		z = b4
		A = b5
		B = b6
		D = ce
		C = 29
		goto a
	}
	et = rk
	goto cD
cE:
	rn = base.B2i32(et&-3 == 0)
	if et&-3 == 0 {
		lG = rn
		lH = bl
		h4 = e
		h5 = bS
		h6 = bT
		h7 = bU
		h8 = a3
		h9 = bm
		ia = bV
		ib = bW
		ic = bX
		id = bn
		ie = bY
		ig = bZ
		ih = b0
		ii = b1
		ij = b2
		ik = b3
		il = b4
		im = b5
		in = b6
		jc = ce
		goto dn
	}
	eu = base.B2i32(a3&1 == 0)
	goto cF
cG:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(f == 30) != 0 {
		goto fw
	}
	kZ = bY
fx:
	k0 = kZ
	goto cH
fw:
	m.StepsLeft = b - 1
	rq = Fn5792(m, a3)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		g = eu
		h = bl
		i = e
		j = bS
		k = bT
		l = bU
		n = a3
		o = bm
		p = bV
		q = bW
		r = bX
		s = bn
		t = bY
		u = bZ
		v = b0
		w = b1
		x = b2
		y = b3
		z = b4
		A = b5
		B = b6
		D = ce
		C = 30
		goto a
	}
	kZ = rq
	goto fx
cI:
	k1 = bl
	k2 = bn
	k3 = bm
	goto cJ
cL:
	ru = *(*int32)(unsafe.Add(a, _consts[3]))
	eH = ev
	cD = ru
	eI = cC
	eJ = b7
	eK = cB
	goto cM
cN:
	m.StepsLeft = b - 1
	rw = Fn5966(m, b7, cD)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		g = ev
		h = eH
		i = e
		j = ew
		k = ex
		l = cB
		n = cD
		o = eI
		p = b7
		q = ey
		r = ez
		s = eA
		t = cC
		u = eJ
		v = eK
		w = eB
		x = eC
		y = eD
		z = eE
		A = eF
		B = eG
		D = e5
		C = 31
		goto a
	}
	eL = rw
	goto cO
cP:
	k9 = base.B2i32(eL&-3 == 0)
	if eL&-3 == 0 {
		lI = k9
		lJ = eH
		io = e
		ip = ew
		iq = ex
		ir = cB
		is = cD
		it = eI
		iu = b7
		iv = ey
		iw = ez
		ix = eA
		iy = cC
		iz = eJ
		iA = eK
		iB = eB
		iC = eC
		iD = eD
		iE = eE
		iF = eF
		iG = eG
		jd = e5
		goto dt
	}
	la = k9
	goto cQ
cS:
	eN = d + 212
	a8 = d + 204
	b8 = d + 192
	an = d + 200
	ao = d + 208
	ap = d + 196
	goto cT
cU:
	m.StepsLeft = b - 1
	rB = Fn346(m, a6, a4, a7, al, eN, ao, a8, an, ap, b8)
	a = m.M
	b = m.StepsLeft
	rC = m.G1
	if rC == 1 {
		g = eN
		h = aU
		i = e
		j = ba
		k = aG
		l = a8
		n = eM
		o = a4
		p = b8
		q = a5
		r = an
		s = ao
		t = ap
		u = a6
		v = a7
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		D = al
		C = 32
		goto a
	}
	eO = rB
	goto cV
cW:
	rE = base.B2i32(eO == 0)
	if eO == 0 {
		lK = rE
		iH = aU
		iI = e
		iJ = ba
		iK = aG
		iL = a8
		iM = eM
		iN = a4
		iO = b8
		iP = a5
		iQ = an
		iR = ao
		iS = ap
		iT = a6
		iU = a7
		iV = aH
		iW = aI
		iX = aJ
		iY = aK
		iZ = aL
		i0 = aM
		je = al
		goto dz
	}
	if ba < 0 {
		goto fy
	}
	bh = ba
fz:
	rF = base.B2i32(24 < uint32(bh))
	if 24 < uint32(bh) {
		cJ = rF
		cK = aU
		cL = e
		cM = ba
		cN = aG
		cO = a8
		cP = bh
		cQ = a4
		cR = b8
		cS = a5
		cT = an
		cU = ao
		cV = ap
		cW = a6
		cX = a7
		cY = aH
		cZ = aI
		c0 = aJ
		c1 = aK
		c2 = aL
		c3 = aM
		c5 = al
		goto i
	}
	if aG < 0 {
		goto fA
	}
	b9 = aG
fB:
	rG = base.B2i32(59 < uint32(b9))
	if 59 < uint32(b9) {
		cJ = rG
		cK = aU
		cL = e
		cM = ba
		cN = aG
		cO = a8
		cP = bh
		cQ = a4
		cR = b9
		cS = a5
		cT = an
		cU = ao
		cV = ap
		cW = a6
		cX = a7
		cY = aH
		cZ = aI
		c0 = aJ
		c1 = aK
		c2 = aL
		c3 = aM
		c5 = al
		goto i
	}
	lh = base.B2i32(a5 < 0)
	if a5 < 0 {
		goto fC
	}
	cE = a5
fD:
	rH = base.B2i32(59 < uint32(cE))
	if 59 < uint32(cE) {
		cJ = rH
		cK = aU
		cL = e
		cM = lh
		cN = aG
		cO = a8
		cP = bh
		cQ = a4
		cR = b9
		cS = cE
		cT = an
		cU = ao
		cV = ap
		cW = a6
		cX = a7
		cY = aH
		cZ = aI
		c0 = aJ
		c1 = aK
		c2 = aL
		c3 = aM
		c5 = al
		goto i
	}
	eP = base.B2i32(bh != 24)
	eQ = lh
	eR = bh
	aV = b9
	aW = cE
	goto cX
fy:
	bh = ba + 24
	goto fz
fA:
	b9 = aG + 60
	goto fB
fC:
	cE = a5 + 60
	goto fD
cY:
	if eP != 0 {
		ll = eP
		ad = aU
		bi = eR
		goto c2
	}
	li = aV | aW
	if li != 0 {
		cJ = li
		cK = aU
		cL = e
		cM = eQ
		cN = aG
		cO = a8
		cP = eR
		cQ = a4
		cR = aV
		cS = aW
		cT = an
		cU = ao
		cV = ap
		cW = a6
		cX = a7
		cY = aH
		cZ = aI
		c0 = aJ
		c1 = aK
		c2 = aL
		c3 = aM
		c5 = al
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	eS = d + 16
	hS = 0
	goto cZ
c0:
	lj = 1
	m.StepsLeft = b - 1
	rK = Fn8516(m, aU, 43, lj, eS)
	a = m.M
	b = m.StepsLeft
	rL = m.G1
	if rL == lj {
		g = eS
		h = aU
		i = e
		j = eQ
		k = aG
		l = a8
		n = hS
		o = a4
		p = aV
		q = aW
		r = an
		s = ao
		t = ap
		u = a6
		v = a7
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		D = al
		C = 33
		goto a
	}
	lk = rK
	goto c1
c3:
	lm = *(*int32)(unsafe.Add(a, uint32(d)+216))
	hT = aW + aV*60 + bi*3600 - lm
	rN = *(*int32)(unsafe.Add(a, uint32(d)+196))
	rO = *(*int32)(unsafe.Add(a, uint32(d)+212))
	hU = hT
	aP = rO
	bo = rN
	eT = base.B2i32(0 <= hT)
	bp = lm
	bq = base.B2i32(86399 < uint32(hT))
	goto c4
c5:
	hV = 0
	rQ = m.G1
	if rQ == 2 {
		goto fE
	}
	hW = e
	hX = 36
	eU = 17197188
	ln = hV
	lo = hV
fF:
	r0 = m.G1
	if r0 == 2 {
		goto fG
	}
	lp = hV
fH:
	r7 = m.G1
	if r7 == 0 {
		goto fI
	}
	hZ = ln
	h0 = lo
fJ:
	sc = m.G1
	lr = 0
	if base.B2i32(sc == lr)|base.B2i32(lp == lr) != 0 {
		goto fK
	}
	ls = eU
fL:
	sf = m.G1
	if sf == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	sp = m.G1
	if sp == 1 {
		g = hU
		h = ad
		i = e
		j = aP
		k = aG
		l = bo
		n = bi
		o = eT
		p = aV
		q = aW
		r = an
		s = ao
		t = ap
		u = bp
		v = bq
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		D = al
		C = 34
		goto a
	}
	aQ = lt
	goto c6
fE:
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT - 20
	rU = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(rU)))
	rV = *(*int32)(unsafe.Add(a, uint32(cF)))
	rW = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	rX = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	rY = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	rZ = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	hW = rV
	hX = rW
	eU = rX
	ln = rZ
	lo = rY
	goto fF
fN:
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = 0
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 4
	sl = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = hW
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = hX
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = h0
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = hZ
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so + 20
	lt = 0
	goto F
fG:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 4
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	lp = r6
	goto fH
fI:
	r8 = m.G0
	hY = r8 - 16
	m.G0 = hY
	lq = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(hY)+12)) = lq
	r9 = *(*int32)(unsafe.Add(a, uint32(lq+28)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9+12)))
	sb = *(*int32)(unsafe.Add(a, uint32(sa+328)))
	hZ = sb
	h0 = hY
	goto fJ
fK:
	m.StepsLeft = b - 1
	sd = Fn4368(m, hZ, hW, hX, eU)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		goto fN
	}
	ls = sd
	goto fL
fM:
	m.G0 = h0 + 16
	lt = ls
	goto F
c7:
	lu = aQ + 20
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if sr&1 == 0 {
		goto fO
	}
	h1 = lu
fP:
	if eT != 0 {
		goto fQ
	}
	lv = -1
fR:
	if aP == 0 {
		br = aP
		goto j
	}
	if aP&3 != 0 {
		br = aP
		goto j
	}
	st = *(*int32)(unsafe.Add(a, uint32(aP)))
	if st&31 != 15 {
		br = aP
		goto j
	}
	su = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	if su != 3 {
		br = aP
		goto j
	}
	sv = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	br = sv
j:
	*(*int32)(unsafe.Add(a, uint32(h1)+8)) = br
	aX = h1
	ca = base.B2i32(br == 0)
	bs = br
	cb = bo + lv
	goto c8
fO:
	ss = *(*int32)(unsafe.Add(a, uint32(lu)))
	h1 = ss
	goto fP
fQ:
	lv = bq
	goto fR
c9:
	if ca != 0 {
		goto o
	}
	if bs&3 != 0 {
		goto o
	}
	goto da
db:
	m.StepsLeft = b - 1
	Fn4361(m, aQ, bs)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		g = aX
		h = ad
		i = ca
		j = bs
		k = aQ
		l = bo
		n = bi
		o = cb
		p = aV
		q = aW
		r = an
		s = ao
		t = ap
		u = bp
		v = bq
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		D = al
		C = 35
		goto a
	}
	goto o
dc:
	*(*int32)(unsafe.Add(a, uint32(aX)+32)) = 1
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = h2
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = h2
	*(*int32)(unsafe.Add(a, uint32(aX))) = 137
	*(*float32)(unsafe.Add(a, uint32(aX)+12)) = base.F32_demote_f64(al)
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = aW | (bi<<12 | aV<<6)
	h3 = base.B2i32(ad == h2)
	goto dd
de:
	if h3 != 0 {
		goto G
	}
	if ad&3 != 0 {
		goto G
	}
	sB = *(*int32)(unsafe.Add(a, uint32(ad)))
	ly = sB & 31
fS:
	lz = ly - 10
	switch lz {
	case 0:
		cH = lz
		goto q
	default:
	case 5:
		goto fT
	case 11:
		goto fU
	}
fV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	sC = *(*int32)(unsafe.Add(a, _consts[4]))
	eV = sC
	goto df
fT:
	lB = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	lC = base.B2i32(lB != 1)
	if lB != 1 {
		cH = lC
		goto q
	}
	eX = lC
	cI = aQ
	goto p
fU:
	lA = base.B2i32(2 <= uint32(ad))
	if 2 <= uint32(ad) {
		cH = lA
		goto q
	}
	eX = lA
	cI = aQ
	goto p
G:
	lw = base.I32_rotl(ad, int32(31))
	if int32(1)<<(uint(lw)%32)&43 != 0 {
		goto fW
	}
	lx = 0
fX:
	if lx != 0 {
		goto fV
	}
	ly = ad&1 | 20
	goto fS
fW:
	lx = base.B2i32(uint32(lw) <= 5)
	goto fX
dg:
	lD = 1
	m.StepsLeft = b - 1
	sE = Fn8516(m, ad, eV, lD, d)
	a = m.M
	b = m.StepsLeft
	sF = m.G1
	if sF == lD {
		g = eV
		h = ad
		i = ca
		j = bs
		k = aQ
		l = bo
		n = bi
		o = cb
		p = aV
		q = aW
		r = an
		s = ao
		t = ap
		u = bp
		v = bq
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		D = al
		C = 36
		goto a
	}
	eW = sE
	goto dh
di:
	lE = sG
	goto dj
dk:
	m.StepsLeft = b - 1
	sI = Fn279(m, aQ, ad)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		g = cH
		h = ad
		i = ca
		j = bs
		k = aQ
		l = bo
		n = bi
		o = cb
		p = aV
		q = aW
		r = an
		s = ao
		t = ap
		u = bp
		v = bq
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		D = al
		C = 37
		goto a
	}
	lF = sI
	goto dl
dm:
	m.G0 = d + 224
	m.StepsLeft = b
	return cI
do:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 16851769
	sM = *(*int32)(unsafe.Add(a, _consts[0]))
	eY = sM
	eZ = d + 96
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn3887(m, eY, 16967051, eZ)
	a = m.M
	b = m.StepsLeft
	sO = m.G1
	if sO == 1 {
		g = eY
		h = eZ
		i = h4
		j = h5
		k = h6
		l = h7
		n = h8
		o = h9
		p = ia
		q = ib
		r = ic
		s = id
		t = ie
		u = ig
		v = ih
		w = ii
		x = ij
		y = ik
		z = il
		A = im
		B = in
		D = jc
		C = 38
		goto a
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
du:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 16831398
	sR = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = sR
	e1 = d + 112
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn3887(m, e0, 16967051, e1)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		g = e0
		h = e1
		i = io
		j = ip
		k = iq
		l = ir
		n = is
		o = it
		p = iu
		q = iv
		r = iw
		s = ix
		t = iy
		u = iz
		v = iA
		w = iB
		x = iC
		y = iD
		z = iE
		A = iF
		B = iG
		D = jd
		C = 39
		goto a
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	sW = *(*int32)(unsafe.Add(a, _consts[6]))
	e2 = sW
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn3887(m, e2, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == 1 {
		g = e2
		h = iH
		i = iI
		j = iJ
		k = iK
		l = iL
		n = iM
		o = iN
		p = iO
		q = iP
		r = iQ
		s = iR
		t = iS
		u = iT
		v = iU
		w = iV
		x = iW
		y = iX
		z = iY
		A = iZ
		B = i0
		D = je
		C = 40
		goto a
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	s1 = *(*int32)(unsafe.Add(a, _consts[6]))
	i1 = s1
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn3887(m, i1, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		g = i1
		h = cK
		i = cL
		j = cM
		k = cN
		l = cO
		n = cP
		o = cQ
		p = cR
		q = cS
		r = cT
		s = cU
		t = cV
		u = cW
		v = cX
		w = cY
		x = cZ
		y = c0
		z = c1
		A = c2
		B = c3
		D = c5
		C = 41
		goto a
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, eR, eS, eT, eU, eV, O, eW, eX, eY, eZ, e0, e1, e2, n, aa int32
	var k, cN, cO, q, H, e3, e4, e5, e6, e7, e8, e9, s, fa, fb, cP int32
	var o, bD, fc, fd, bE, fe, cQ, bF, bG, ff, cR, cS, fg, fh, cT, bH int32
	var fi, cU, bI, fj, aE, fk, bJ, fl, fm, fn, fo, fp, cV, fq, fr, aF int32
	var cW, fs, ft, fu, fv, fw, fx, fy, cX, fz, cY, P, cZ, fA, fB, fC int32
	var c0, fD, fE, bK, fF, c1, fG, fH, fI, fJ, fK, fL, fM, c2, fN, fO int32
	var fP, c3, c4, fQ, c5, fR, c6, aG, aH, fS, bL, fT, fU, fV, fW, fX int32
	var c7, fY, fZ, aI, c8, f0, f1, f2, f3, f4, f5, f6, c9, f7, da, Q int32
	var db, f8, f9, ga, dc, gb, gc, bM, gd, dd, ge, gf, gg, gh, gi, gj int32
	var gk, de, gl, gm, gn, df, gp, dg, gq, gr, aJ, gs, dh, gt, gu, gv int32
	var gw, gx, di, gy, gz, aK, dj, gA, bN, gB, gC, gD, gE, gF, gG, gH int32
	var gI, dk, gJ, gK, bO, gL, dl, gM, gN, bP, gO, gP, gQ, gR, gS, gT int32
	var dm, gU, gV, gW, dn, gX, S, gY, gZ, ab, g0, g1, aL, do, g2, g3 int32
	var dp, g4, aM, ac, B, C, g5, g6, aN, g7, aO, g8, dq, aP, g9, bQ int32
	var T, dr, ds, dt, du, bR, dv, dw, dx, bS, dy, dz, ha, ad, dA, aQ int32
	var hb, dB, hc, hd, he, hf, hg, dC, hh, hi, aR, dD, hj, bT, hk, hl int32
	var hm, hn, ho, hp, hq, hr, dE, hs, ht, bU, hu, dF, hv, hw, bV, hx int32
	var hy, hz, hA, hB, hC, dG, hD, hE, hF, dH, hG, bW, hH, dI, ae, hI int32
	var hJ, aS, hK, dJ, hL, hM, hN, hO, hP, dK, hQ, hR, aT, dL, hS, bX int32
	var hT, hU, hV, hW, hX, hY, hZ, h0, dM, h1, h2, bY, h3, dN, h4, h5 int32
	var bZ, h6, h7, h8, h9, ia, ib, dO, ic, id, ie, dP, ig, af, ih, ii int32
	var ij, dQ, ik, il, aU, aV, im, in, io, dR, ip, b0, dS, iq, dT, dU int32
	var ir, dV, is, dW, dX, dY, ag, ah, ai, b1, it, dZ, iu, iv, iw, ix int32
	var iy, iz, iA, d0, iB, iC, iD, iE, iF, iG, iH, d1, iI, iJ, aW, iK int32
	var d2, iL, iM, b2, iN, iO, iP, iQ, iR, iS, d3, iT, iU, iV, iW, iX int32
	var d4, iY, aX, iZ, i0, i1, i2, i3, i4, I, i5, i6, i7, i8, i9, ja int32
	var jb, jc, J, aj, aY, E, d5, r, b3, aZ, jd, je, jf, jg, jh, ji int32
	var jj, d, jk, jl, d6, p, jm, d7, jn, jo, c, jp, jq, ak, jr, d8 int32
	var js, jt, d9, ju, b4, jv, b5, jw, jx, U, a0, jy, jz, jA, b6, jB int32
	var b7, jC, t, jD, al, a1, jE, ea, jF, jG, jH, jI, jJ, a2, jK, jL int32
	var jM, jN, a3, b8, b9, eb, jO, jP, jQ, jR, jS, jT, jU, ec, jV, jW int32
	var ca, jX, ed, jY, jZ, ee, j0, j1, j2, j3, j4, j5, j6, a4, j7, j8 int32
	var j9, ef, ka, am, kb, kc, an, kd, eg, ke, kf, kg, cb, kh, a5, ki int32
	var kj, a6, kk, kl, km, eh, cc, ao, ei, kn, ko, ap, kp, ej, kq, kr int32
	var ks, cd, kt, a7, ku, kv, a8, kw, ce, kx, ky, kz, kA, kB, a9, kC int32
	var kD, kE, kF, cf, cg, ek, el, kG, kH, kI, kJ, kK, kL, kM, em, kN int32
	var kO, aq, ba, bb, ch, kP, en, kQ, kR, eo, kS, kT, ci, ep, kU, kV int32
	var kW, kX, kY, kZ, bc, k0, k1, k2, eq, k3, l, k4, ar, k5, k6, as int32
	var k7, er, k8, k9, la, cj, lb, bd, lc, ld, be, le, lf, lg, K, lh int32
	var at, li, lj, au, lk, es, ll, lm, ln, ck, lo, cl, lp, lq, bf, V int32
	var lr, et, ls, lt, cm, lu, bg, lv, eu, lw, lx, bh, ly, lz, lA, ev int32
	var cn, av, lB, lC, aw, lD, ew, lE, lF, lG, co, lH, bi, lI, lJ, bj int32
	var lK, lL, lM, D, lN, ex, lO, cp, ax, lP, ey, lQ, lR, lS, cq, lT int32
	var cr, lU, lV, bk, W, lW, ez, lX, lY, cs, lZ, bl, l3, eA, l4, l5 int32
	var bm, l6, l7, l8, eB, bn, X, L, l9, ma, ay, mb, eC, mc, md, me int32
	var ct, mf, bo, mg, mh, bp, mi, cu, mj, mk, ml, mm, mn, bq, mo, mp int32
	var mq, mr, cv, cw, eD, eE, ms, mt, mu, mv, mw, mx, my, eF, mz, mA int32
	var az, br, bs, cx, mB, eG, mC, mD, eH, mE, mF, cy, eI, mG, mH, mI int32
	var mJ, mK, mL, bt, mM, mN, mO, eJ, mP, F, mQ, bu, mR, mS, aA, mT int32
	var eK, mU, mV, mW, cz, mX, bv, mY, mZ, bw, m0, m1, m2, Y, m3, Z int32
	var m4, eL, m5, m6, aB, m7, m8, aC, m9, eM, na, nb, nc, cA, nd, cB int32
	var ne, nf, aD, ng, eN, nh, ni, cC, nj, nk, nl, cD, nm, eO, eP, nn int32
	var e, f, g, h, i, j, no, np, nq, nr, ns, nt, N, nu, nv, nw int32
	var eQ, nx, cE, ny, cF, bx, by, bz, bA, bB, nz, nA, bC, nB, nC, nD int32
	var cG, cH, cI, cJ, cK, cL, nE, nF, cM, nG, nH, nI, u, v, w, x int32
	var y, z, A, nJ, nK, nL, nM, nN, nO, R, nP, nQ, nR int32
	_ = nk
	G = 0
	eR = m.G1
	if eR == 2 {
		goto x
	}
	n = l0
	aa = l1
	k = l2
	cN = G
	cO = G
	q = G
	H = G
y:
	e3 = m.G1
	if e3 == 2 {
		goto z
	}
	s = G
A:
	fa = m.G1
	if fa == 0 {
		goto B
	}
	o = cN
	bD = cO
C:
	fc = m.G1
	if fc|bD == 0 {
		goto D
	}
	bF = aa
	bG = bD
E:
	ff = m.G1
	cR = 0
	if base.B2i32(ff == cR)|base.B2i32(s == cR) != 0 {
		goto F
	}
G:
	fh = m.G1
	if fh == 0 {
		goto H
	}
	cT = bF
	bH = bG
I:
	fi = m.G1
	if fi == 0 {
		goto J
	}
	cU = cT
	bI = bH
K:
	fj = m.G1
	if fj != 0 {
		goto L
	}
	aE = o + 12
M:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(s == 1) != 0 {
		goto N
	}
	c5 = aE
O:
	fR = m.G1
	if fR != 0 {
		goto P
	}
	c6 = o + 8
Q:
	aG = bI
	aH = c6
R:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(s == 2) != 0 {
		goto S
	}
	dg = aH
T:
	gq = m.G1
	if gq == 0 {
		goto U
	}
	aJ = dg
V:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(s == 3) != 0 {
		goto W
	}
	S = aJ
X:
	gY = m.G1
	if gY == 0 {
		goto Y
	}
	ab = aG
Z:
	g0 = m.G1
	if g0 == 0 {
		goto aa
	}
	aM = n
	ac = S
	B = ab
	C = H
ab:
	g5 = m.G1
	if g5 == 0 {
		goto ac
	}
	aQ = aM
ad:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(s == 4) != 0 {
		goto ae
	}
	bW = ac
af:
	hH = m.G1
	if hH == 0 {
		ag = aQ
		ah = bW
		ai = k
		b1 = q
		goto ag
	}
	dI = aQ
	ae = bW
ah:
	hI = m.G1
	if hI == 0 {
		goto ai
	}
	aS = dI
aj:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(s == 5) != 0 {
		goto ak
	}
	af = aS
al:
	ih = m.G1
	if ih == 0 {
		goto am
	}
	aU = af
	aV = ae
an:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(s == 6) != 0 {
		goto ao
	}
	dR = aV
ap:
	ip = m.G1
	if ip == 0 {
		goto aq
	}
	dW = aU
	dX = k
	dY = q
ar:
	ag = dW
	ah = dR
	ai = dX
	b1 = dY
ag:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(s == 7) != 0 {
		goto as
	}
	aX = b1
at:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(s == 8) != 0 {
		goto au
	}
	cE = ag
av:
	ny = m.G1
	if ny == 0 {
		goto aw
	}
	cF = cE
	bx = ah
	by = ai
	bz = B
	bA = aX
	bB = C
e:
	nz = m.G1
	if nz == 0 {
		goto ax
	}
	bC = cF
ay:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(s == 9) != 0 {
		goto az
	}
aA:
	nD = m.G1
	if nD == 0 {
		goto aB
	}
	cG = bC
	cH = bx
	cI = by
	cJ = bz
	cK = bA
	cL = bB
f:
	nE = m.G1
	if nE == 0 {
		goto aC
	}
	cM = cG
aD:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(s == 10) != 0 {
		goto aE
	}
aF:
	nI = m.G1
	if nI == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 28
	eV = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(O)))
	eX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(O)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(O)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	n = eW
	aa = e2
	k = eX
	cN = eY
	cO = eZ
	q = e0
	H = e1
	goto y
b:
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = A
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 4
	nO = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(R))) = u
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = z
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 28
	m.StepsLeft = b
	return 0
z:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	s = e9
	goto A
B:
	fb = m.G0
	cP = fb - 16
	m.G0 = cP
	o = cP
	bD = base.B2i32(n <= 0)
	goto C
D:
	fd = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = fd
	bE = base.B2i32(n == 1)
	if n == 1 {
		cT = aa
		bH = bE
		goto I
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fe
	cQ = base.B2i32(n == 2)
	if n == 2 {
		cU = cQ
		bI = bE
		goto K
	}
	bF = cQ
	bG = bE
	goto E
F:
	cS = 1
	m.StepsLeft = b - 1
	Fn8492(m, n, cS, 2)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == cS {
		u = n
		v = bF
		w = k
		x = bG
		y = q
		z = H
		A = 0
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	aG = bH
	aH = o + 12
	goto R
L:
	aE = cU
	goto M
N:
	bJ = 0
	fl = m.G1
	if fl == 2 {
		goto aH
	}
	aF = aE
	cW = bJ
aI:
	fs = m.G1
	if fs == 2 {
		goto aJ
	}
	cX = bJ
aK:
	fz = m.G1
	if fz == 0 {
		goto aL
	}
	P = cW
	cZ = bJ
aM:
	fA = m.G1
	if fA == 0 {
		goto aN
	}
aO:
	fC = m.G1
	c0 = 0
	if base.B2i32(fC == c0)|base.B2i32(cX == c0) != 0 {
		goto aP
	}
	bK = P
aQ:
	fF = m.G1
	if fF == 0 {
		goto aR
	}
aS:
	c1 = bK
aT:
	fG = m.G1
	if fG == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c4 = 1
	fQ = m.G1
	if fQ == c4 {
		u = n
		v = aE
		w = k
		x = bI
		y = q
		z = H
		A = c4
		goto b
	}
	c5 = c3
	goto O
aH:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(cV)))
	fr = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	aF = fq
	cW = fr
	goto aI
aV:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aF
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = P
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 8
	c3 = 0
	goto g
aJ:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	cX = fy
	goto aK
aL:
	cY = *(*int32)(unsafe.Add(a, uint32(aF)))
	P = cY
	cZ = base.B2i32(cY == 0)
	goto aM
aN:
	if cZ != 0 {
		goto h
	}
	if P&3 != 0 {
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(P)))
	if fB&31 == 5 {
		c1 = P
		goto aT
	}
h:
	goto aO
aP:
	m.StepsLeft = b - 1
	fD = Fn5985(m, P, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto aV
	}
	bK = fD
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bK
	goto aS
aU:
	c3 = c1
	goto g
P:
	c6 = c5
	goto Q
S:
	bL = 0
	fT = m.G1
	if fT == 2 {
		goto aW
	}
	aI = aH
	c8 = bL
aX:
	f0 = m.G1
	if f0 == 2 {
		goto aY
	}
	c9 = bL
aZ:
	f7 = m.G1
	if f7 == 0 {
		goto a0
	}
	Q = c8
	db = bL
a1:
	f8 = m.G1
	if f8 == 0 {
		goto a2
	}
a3:
	ga = m.G1
	dc = 0
	if base.B2i32(ga == dc)|base.B2i32(c9 == dc) != 0 {
		goto a4
	}
	bM = Q
a5:
	gd = m.G1
	if gd == 0 {
		goto a6
	}
a7:
	dd = bM
a8:
	ge = m.G1
	if ge == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gp = m.G1
	if gp == 1 {
		u = n
		v = aH
		w = k
		x = aG
		y = q
		z = H
		A = 2
		goto b
	}
	dg = df
	goto T
aW:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 8
	fX = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(c7)))
	fZ = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	aI = fY
	c8 = fZ
	goto aX
ba:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aI
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = Q
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 8
	df = 0
	goto i
aY:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	c9 = f6
	goto aZ
a0:
	da = *(*int32)(unsafe.Add(a, uint32(aI)))
	Q = da
	db = base.B2i32(da == 0)
	goto a1
a2:
	if db != 0 {
		goto j
	}
	if Q&3 != 0 {
		goto j
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if f9&31 == 5 {
		dd = Q
		goto a8
	}
j:
	goto a3
a4:
	m.StepsLeft = b - 1
	gb = Fn5985(m, Q, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto ba
	}
	bM = gb
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bM
	goto a7
a9:
	df = dd
	goto i
U:
	gr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = gr
	goto V
W:
	dh = 0
	gt = m.G1
	if gt == 2 {
		goto bb
	}
	aK = aJ
	dj = dh
bc:
	gA = m.G1
	if gA != 0 {
		goto bd
	}
	bN = 0
be:
	gB = m.G1
	gC = m.G1
	if gC == 2 {
		goto bf
	}
	dk = dh
bg:
	if base.B2i32(gB == 0)|base.B2i32(dk == 0) != 0 {
		goto bh
	}
	bO = aK
bi:
	gL = m.G1
	if gL == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gX = m.G1
	if gX == 1 {
		u = n
		v = aJ
		w = k
		x = aG
		y = q
		z = H
		A = 3
		goto b
	}
	S = dn
	goto X
bk:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = 0
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aK
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bN
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 8
	dn = 0
	goto k
bb:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 8
	gx = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(di)))
	gz = *(*int32)(unsafe.Add(a, uint32(di)+4))
	aK = gy
	dj = gz
	goto bc
bd:
	bN = dj
	goto be
bf:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	dk = gI
	goto bg
bh:
	m.StepsLeft = b - 1
	gJ = Fn3462(m, aK)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto bk
	}
	bO = gJ
	goto bi
bj:
	if bO < 0 {
		bP = bN
		goto l
	}
	dl = bO & 16777215
	gM = *(*int32)(unsafe.Add(a, _consts[8]))
	if gM <= dl {
		bP = 0
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(dl<<4)+uint32(_consts[9])))
	bP = gN
l:
	dn = bP
	goto k
Y:
	gZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ab = base.B2i32(gZ != 1)
	goto Z
aa:
	if ab != 0 {
		cF = n
		bx = S
		by = k
		bz = ab
		bA = q
		bB = H
		goto e
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	if g1&1 != 0 {
		cF = n
		bx = S
		by = k
		bz = ab
		bA = q
		bB = H
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	do = aL + 16
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if g2&32 != 0 {
		goto bl
	}
	dp = do
bm:
	g4 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = base.B2i32(n != 1)
	ac = aL
	B = dp
	C = g4
	goto ab
bl:
	g3 = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = g3
	goto bm
ac:
	if aM != 0 {
		dI = aM
		ae = ac
		goto ah
	}
	if k&3 == 0 {
		T = k
		goto c
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g6 == 0 {
		goto bn
	}
	aN = k + 1
	if aN&3 == 0 {
		T = aN
		goto c
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if g7 == 0 {
		ad = aN
		goto d
	}
	aO = k + 2
	if aO&3 == 0 {
		T = aO
		goto c
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if g8 == 0 {
		ad = aO
		goto d
	}
	dq = 3
	aP = k + dq
	if aP&dq == 0 {
		T = aP
		goto c
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if g9 == 0 {
		ad = aP
		goto d
	}
	bQ = k + 4
	if bQ&3 != 0 {
		ad = bQ
		goto d
	}
	T = bQ
c:
	dr = T - 5
	ds = T - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 4
	du = dr + dt
	bR = ds + dt
	dv = *(*int32)(unsafe.Add(a, uint32(bR)))
	dw = -2139062144
	if (16843008-dv|dv)&dw == dw {
		dr = du
		ds = bR
		goto bo
	}
	dx = du
	bS = bR
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 1
	dz = dx + dy
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if ha != 0 {
		dx = dz
		bS = bS + dy
		goto bp
	}
	ad = dz
d:
	dA = ad - k
bq:
	aQ = dA
	goto ad
bn:
	dA = 0
	goto bq
ae:
	dB = 0
	hc = m.G1
	if hc == 2 {
		goto br
	}
	aR = ac
	dD = dB
bs:
	hj = m.G1
	if hj != 0 {
		goto bt
	}
	bT = 0
bu:
	hk = m.G1
	hl = m.G1
	if hl == 2 {
		goto bv
	}
	dE = dB
bw:
	if base.B2i32(hk == 0)|base.B2i32(dE == 0) != 0 {
		goto bx
	}
	bU = aR
by:
	hu = m.G1
	if hu == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hG = m.G1
	if hG == 1 {
		u = aQ
		v = ac
		w = k
		x = B
		y = q
		z = C
		A = 4
		goto b
	}
	bW = dH
	goto af
bA:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aR
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = bT
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 8
	dH = 0
	goto m
br:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 8
	hg = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(dC)))
	hi = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	aR = hh
	dD = hi
	goto bs
bt:
	bT = dD
	goto bu
bv:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	dE = hr
	goto bw
bx:
	m.StepsLeft = b - 1
	hs = Fn3462(m, aR)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto bA
	}
	bU = hs
	goto by
bz:
	if bU < 0 {
		bV = bT
		goto n
	}
	dF = bU & 16777215
	hv = *(*int32)(unsafe.Add(a, _consts[8]))
	if hv <= dF {
		bV = 0
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(dF<<4)+uint32(_consts[9])))
	bV = hw
n:
	dH = bV
	goto m
ai:
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = hJ
	goto aj
ak:
	dJ = 0
	hL = m.G1
	if hL == 2 {
		goto bB
	}
	aT = aS
	dL = dJ
bC:
	hS = m.G1
	if hS != 0 {
		goto bD
	}
	bX = 0
bE:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto bF
	}
	dM = dJ
bG:
	if base.B2i32(hT == 0)|base.B2i32(dM == 0) != 0 {
		goto bH
	}
	bY = aT
bI:
	h3 = m.G1
	if h3 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ig = m.G1
	if ig == 1 {
		u = aS
		v = ae
		w = k
		x = B
		y = q
		z = C
		A = 5
		goto b
	}
	af = dP
	goto al
bK:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aT
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = bX
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 8
	dP = 0
	goto o
bB:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 8
	hP = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(dK)))
	hR = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	aT = hQ
	dL = hR
	goto bC
bD:
	bX = dL
	goto bE
bF:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dM = h0
	goto bG
bH:
	m.StepsLeft = b - 1
	h1 = Fn3462(m, aT)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto bK
	}
	bY = h1
	goto bI
bJ:
	if bY < 0 {
		bZ = bX
		goto p
	}
	dN = bY & 16777215
	h4 = *(*int32)(unsafe.Add(a, _consts[8]))
	if h4 <= dN {
		bZ = 0
		goto p
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(dN<<4)+uint32(_consts[9])))
	bZ = h5
p:
	dP = bZ
	goto o
am:
	ii = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ii != 1 {
		cG = af
		cH = ae
		cI = k
		cJ = B
		cK = q
		cL = C
		goto f
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(af+71))))
	dQ = ij & 1
	if dQ != 0 {
		cG = dQ
		cH = ae
		cI = k
		cJ = B
		cK = q
		cL = C
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(o)+8))
	il = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = il
	aV = ik
	goto an
ao:
	m.StepsLeft = b - 1
	in = Fn3496(m, aU, aV)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		u = aU
		v = aV
		w = k
		x = B
		y = q
		z = C
		A = 6
		goto b
	}
	dR = in
	goto ap
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dS = b0 + 16
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+1)))
	dT = 0
	dU = base.B2i32(iq&32 == dT)
	if dU == dT {
		goto bL
	}
	dV = dS
bM:
	is = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	dW = is
	dX = dV
	dY = dU
	goto ar
bL:
	ir = *(*int32)(unsafe.Add(a, uint32(dS)))
	dV = ir
	goto bM
as:
	dZ = 0
	iu = m.G1
	if iu == 2 {
		goto bN
	}
	d0 = dZ
bO:
	iB = m.G1
	if iB == 2 {
		goto bP
	}
	d1 = dZ
bQ:
	iI = m.G1
	if iI == 0 {
		goto bR
	}
	aW = d0
bS:
	iK = m.G1
	d2 = 0
	if base.B2i32(iK == d2)|base.B2i32(d1 == d2) != 0 {
		goto bT
	}
	b2 = aW
bU:
	iN = m.G1
	if iN == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iY = m.G1
	if iY == 1 {
		u = ag
		v = ah
		w = ai
		x = B
		y = b1
		z = C
		A = 7
		goto b
	}
	aX = d4
	goto at
bN:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	d0 = iA
	goto bO
bW:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = 0
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	d3 = 4
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + d3
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = aW
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + d3
	d4 = 0
	goto q
bP:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	d1 = iH
	goto bQ
bR:
	iJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = iJ
	goto bS
bT:
	m.StepsLeft = b - 1
	iL = Fn4357(m, aW, 8, 40)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		goto bW
	}
	b2 = iL
	goto bU
bV:
	*(*int64)(unsafe.Add(a, uint32(b2+12))) = 2
	d4 = b2
	goto q
au:
	i0 = m.G1
	if i0 == 2 {
		goto bX
	}
	J = B
	aj = ag
	aY = ai
	E = C
	d5 = G
	r = aX
	b3 = G
	aZ = ah
bY:
	jd = m.G1
	if jd == 2 {
		goto bZ
	}
	d = G
b0:
	jk = m.G1
	if jk == 0 {
		goto b1
	}
	p = d5
b2:
	jm = m.G1
	d7 = 0
	if base.B2i32(jm == d7)|base.B2i32(d == d7) != 0 {
		goto b3
	}
	c = b3
b4:
	jp = m.G1
	if jp == 0 {
		goto b5
	}
	ak = aY
b6:
	jr = m.G1
	if ak != 0 {
		goto b7
	}
	d8 = 1
b8:
	if d8 != 0 {
		goto b9
	}
	b5 = ak
ca:
	jw = m.G1
	if jw == 0 {
		goto cb
	}
	U = aj
	a0 = b5
cc:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(d == 2) != 0 {
		goto cd
	}
	b6 = a0
ce:
	jB = m.G1
	if jB != 0 {
		goto cf
	}
	b7 = base.B2i32(b6 != 2)
cg:
	jC = m.G1
	if jC == 0 {
		goto ch
	}
	t = b7
ci:
	jD = m.G1
	if jD == 0 {
		goto cj
	}
	al = J
	a1 = E
ck:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(d == 3) != 0 {
		goto cl
	}
	am = U
cm:
	kb = m.G1
	if kb == 0 {
		goto cn
	}
	an = a1
co:
	kd = m.G1
	if an != 0 {
		goto cp
	}
	eg = 1
cq:
	if eg != 0 {
		goto cr
	}
	a5 = an
cs:
	ki = m.G1
	if ki == 0 {
		goto ct
	}
	a6 = al
cu:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 5) != 0 {
		goto cv
	}
	eh = a6
cw:
	cc = eh
	ao = am
	ei = a5
cx:
	kn = m.G1
	if kn == 0 {
		goto cy
	}
	ap = ei
cz:
	kp = m.G1
	if ap != 0 {
		goto cA
	}
	ej = 1
cB:
	if ej != 0 {
		goto cC
	}
	a7 = ap
cD:
	ku = m.G1
	if ku == 0 {
		goto cE
	}
	a8 = cc
cF:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(d == 7) != 0 {
		goto cG
	}
	l = a7
cH:
	k4 = m.G1
	if k4 != 0 {
		goto cI
	}
	ar = base.B2i32(l == 2)
cJ:
	k5 = m.G1
	if k5 == 0 {
		goto cK
	}
	as = ao
cL:
	k7 = m.G1
	if as != 0 {
		goto cM
	}
	er = 1
cN:
	if er != 0 {
		goto cO
	}
	bd = as
cP:
	lc = m.G1
	if lc == 0 {
		goto cQ
	}
	be = ar
cR:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(d == 9) != 0 {
		goto cS
	}
	K = bd
cT:
	lh = m.G1
	if lh != 0 {
		goto cU
	}
	at = base.B2i32(K == 2)
cV:
	li = m.G1
	if li == 0 {
		goto cW
	}
	au = t
cX:
	lk = m.G1
	if au != 0 {
		goto cY
	}
	es = 1
cZ:
	if es != 0 {
		goto c0
	}
	cl = au
c1:
	lp = m.G1
	if lp == 0 {
		goto c2
	}
	bf = at
	V = cl
c3:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(d == 11) != 0 {
		goto c4
	}
	cm = bf
c5:
	lu = m.G1
	if lu == 0 {
		goto c6
	}
	bg = cm
c7:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(d == 12) != 0 {
		goto c8
	}
	bh = bg
c9:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(d == 13) != 0 {
		goto da
	}
	ev = bh
db:
	cn = ev
	av = V
dc:
	lB = m.G1
	if lB == 0 {
		goto dd
	}
	aw = K
de:
	lD = m.G1
	if aw != 0 {
		goto df
	}
	ew = 1
dg:
	if ew != 0 {
		goto dh
	}
	bi = aw
di:
	lI = m.G1
	if lI == 0 {
		goto dj
	}
	bj = cn
dk:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(d == 15) != 0 {
		goto dl
	}
	D = bi
dm:
	lN = m.G1
	if lN == 0 {
		goto dn
	}
	cp = bj
	ax = av
do:
	lP = m.G1
	if ax != 0 {
		goto dp
	}
	ey = 1
dq:
	if ey != 0 {
		goto dr
	}
	cr = ax
ds:
	lU = m.G1
	if lU == 0 {
		goto dt
	}
	bk = cp
	W = cr
du:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(d == 17) != 0 {
		goto dv
	}
	cs = bk
dw:
	lZ = m.G1
	if lZ == 0 {
		goto dx
	}
	bl = cs
dy:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(d == 18) != 0 {
		goto dz
	}
	bm = bl
dA:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(d == 19) != 0 {
		goto dB
	}
	eB = bm
dC:
	bn = eB
	X = D
	L = W
r:
	l9 = m.G1
	if l9 == 0 {
		goto dD
	}
	ay = l
dE:
	mb = m.G1
	if ay != 0 {
		goto dF
	}
	eC = 1
dG:
	if eC != 0 {
		goto dH
	}
	bo = ay
dI:
	mg = m.G1
	if mg == 0 {
		goto dJ
	}
	bp = bn
dK:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(d == 21) != 0 {
		goto dL
	}
	F = bo
dM:
	mQ = m.G1
	if mQ != 0 {
		goto dN
	}
	bu = base.B2i32(F == 2)
dO:
	mR = m.G1
	if mR == 0 {
		goto dP
	}
	aA = X
dQ:
	mT = m.G1
	if aA != 0 {
		goto dR
	}
	eK = 1
dS:
	if eK != 0 {
		goto dT
	}
	bv = aA
dU:
	mY = m.G1
	if mY == 0 {
		goto dV
	}
	bw = bu
dW:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(d == 23) != 0 {
		goto dX
	}
	Y = bv
dY:
	m3 = m.G1
	if m3 == 0 {
		goto dZ
	}
	Z = bw
d0:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(d == 24) != 0 {
		goto d1
	}
	aB = L
d2:
	m7 = m.G1
	if m7 == 0 {
		goto d3
	}
	aC = Y
d4:
	m9 = m.G1
	if aC != 0 {
		goto d5
	}
	eM = 1
d6:
	if eM != 0 {
		goto d7
	}
	cB = aC
d8:
	ne = m.G1
	if ne == 0 {
		goto d9
	}
	aD = cB
ea:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(d == 26) != 0 {
		goto eb
	}
	cC = Z
ec:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(d == 27) != 0 {
		goto ed
	}
ee:
	cD = aD
s:
	nm = m.G1
	if nm != 0 {
		goto ef
	}
	eO = r
eg:
	eP = eO
eh:
	nn = m.G1
	if nn == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	nx = m.G1
	if nx == 1 {
		u = ag
		v = ah
		w = ai
		x = B
		y = aX
		z = C
		A = 8
		goto b
	}
	cE = eQ
	goto av
bX:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 32
	i4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(I)))
	i6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	i9 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	ja = *(*int32)(unsafe.Add(a, uint32(I)+28))
	jb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = i5
	aj = jc
	aY = i6
	E = jb
	d5 = i9
	r = i7
	b3 = ja
	aZ = i8
	goto bY
a:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = j
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = i
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 32
	eQ = 0
	goto t
bZ:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	d = jj
	goto b0
b1:
	jl = m.G0
	d6 = jl - 96
	m.G0 = d6
	p = d6
	goto b2
b3:
	m.StepsLeft = b - 1
	jn = Fn445(m, J, E, aY, aj, r, aZ)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		e = J
		f = aj
		g = aY
		h = E
		i = b3
		j = 0
		goto a
	}
	c = jn
	goto b4
b5:
	jq = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = jq
	goto b6
b7:
	d8 = jr
	goto b8
b9:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(d == 1) != 0 {
		goto ej
	}
	b4 = ak
ek:
	jv = m.G1
	if jv == 0 {
		goto el
	}
em:
	b5 = b4
	goto ca
ej:
	m.StepsLeft = b - 1
	jt = Fn7829(m, 16849312, 5)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	ju = m.G1
	if ju == d9 {
		e = J
		f = aj
		g = ak
		h = E
		i = c
		j = d9
		goto a
	}
	b4 = jt
	goto ek
el:
	*(*int32)(unsafe.Add(a, _consts[11])) = b4
	goto em
cb:
	m.StepsLeft = b - 1
	jx = Fn7835(m, b5)
	a = m.M
	b = m.StepsLeft
	U = 2
	a0 = jx
	goto cc
cd:
	m.StepsLeft = b - 1
	jz = Fn4652(m, r, a0)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		e = J
		f = U
		g = a0
		h = E
		i = c
		j = 2
		goto a
	}
	b6 = jz
	goto ce
cf:
	b7 = b6
	goto cg
ch:
	if b7 != 0 {
		eP = U
		goto eh
	}
	t = base.B2i32(uint32(E) <= uint32(c))
	goto ci
cj:
	if t != 0 {
		cc = J
		ao = U
		ei = E
		goto cx
	}
	al = J + c
	a1 = E - c
	goto ck
cl:
	ea = 0
	jF = m.G1
	if jF == 2 {
		goto en
	}
	a3 = al
	b8 = a1
	b9 = aZ
	eb = ea
eo:
	jO = m.G1
	if jO == 2 {
		goto ep
	}
	ec = ea
eq:
	jV = m.G1
	if jV == 0 {
		goto er
	}
	ca = eb
es:
	jX = m.G1
	ed = 0
	if base.B2i32(jX == ed)|base.B2i32(ec == ed) != 0 {
		goto et
	}
	ee = a3
eu:
	j0 = m.G1
	if j0 == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ka = m.G1
	if ka == 1 {
		e = al
		f = U
		g = t
		h = a1
		i = c
		j = 3
		goto a
	}
	am = ef
	goto cm
en:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 16
	jJ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(a2)))
	jL = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = jK
	b8 = jL
	b9 = jM
	eb = jN
	goto eo
ew:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = 0
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ca
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 16
	ef = 0
	goto u
ep:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	ec = jU
	goto eq
er:
	jW = *(*int32)(unsafe.Add(a, _consts[12]))
	ca = jW
	goto es
et:
	m.StepsLeft = b - 1
	jY = Fn7417(m, ca, a3, b8, b9)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		goto ew
	}
	ee = jY
	goto eu
ev:
	ef = ee
	goto u
cn:
	kc = *(*int32)(unsafe.Add(a, _consts[13]))
	an = kc
	goto co
cp:
	eg = kd
	goto cq
cr:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(d == 4) != 0 {
		goto ex
	}
	cb = an
ey:
	kh = m.G1
	if kh == 0 {
		goto ez
	}
eA:
	a5 = cb
	goto cs
ex:
	m.StepsLeft = b - 1
	kf = Fn7829(m, 16825357, 8)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		e = al
		f = am
		g = t
		h = an
		i = c
		j = 4
		goto a
	}
	cb = kf
	goto ey
ez:
	*(*int32)(unsafe.Add(a, _consts[13])) = cb
	goto eA
ct:
	m.StepsLeft = b - 1
	kj = Fn7835(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = kj
	goto cu
cv:
	m.StepsLeft = b - 1
	kl = Fn4667(m, r, a6, am)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		e = a6
		f = am
		g = t
		h = a5
		i = c
		j = 5
		goto a
	}
	eh = kl
	goto cw
cy:
	ko = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = ko
	goto cz
cA:
	ej = kp
	goto cB
cC:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(d == 6) != 0 {
		goto eB
	}
	cd = ap
eC:
	kt = m.G1
	if kt == 0 {
		goto eD
	}
eE:
	a7 = cd
	goto cD
eB:
	m.StepsLeft = b - 1
	kr = Fn7829(m, 16793207, 5)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		e = cc
		f = ao
		g = t
		h = ap
		i = c
		j = 6
		goto a
	}
	cd = kr
	goto eC
eD:
	*(*int32)(unsafe.Add(a, _consts[14])) = cd
	goto eE
cE:
	m.StepsLeft = b - 1
	kv = Fn7835(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = kv
	goto cF
cG:
	ce = 0
	kx = m.G1
	if kx == 2 {
		goto eF
	}
	cf = r
	cg = a8
	ek = ce
	el = ce
eG:
	kG = m.G1
	if kG == 2 {
		goto eH
	}
	em = ce
eI:
	kN = m.G1
	if kN == 0 {
		goto eJ
	}
	ba = cg
	bb = ek
	ch = el
eK:
	kP = m.G1
	en = 0
	if base.B2i32(kP == en)|base.B2i32(em == en) != 0 {
		goto eL
	}
	eo = ba
eM:
	kS = m.G1
	if kS == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k3 = m.G1
	if k3 == 1 {
		e = a8
		f = ao
		g = t
		h = a7
		i = c
		j = 7
		goto a
	}
	l = eq
	goto cH
eF:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 16
	kB = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = *(*int32)(unsafe.Add(a, uint32(a9)))
	kD = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	cf = kC
	cg = kD
	ek = kE
	el = kF
	goto eG
eO:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cf
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ch
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 16
	eq = 0
	goto v
eH:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	em = kM
	goto eI
eJ:
	kO = m.G0
	aq = kO - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cg
	ba = aq + 12
	bb = aq
	ch = aq + 8
	goto eK
eL:
	m.StepsLeft = b - 1
	kQ = Fn4659(m, cf, ba, ch)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		goto eO
	}
	eo = kQ
	goto eM
eN:
	kT = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	m.G0 = bb + 16
	if eo != 0 {
		goto eP
	}
	ci = 10
eQ:
	if ci == 10 {
		goto eR
	}
	ep = ci
eS:
	eq = ep
	goto v
eP:
	ci = kT
	goto eQ
eR:
	ep = 2
	goto eS
cI:
	ar = a8
	goto cJ
cK:
	if ar != 0 {
		bn = ar
		X = ao
		L = t
		goto r
	}
	k6 = *(*int32)(unsafe.Add(a, _consts[15]))
	as = k6
	goto cL
cM:
	er = k7
	goto cN
cO:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(d == 8) != 0 {
		goto eT
	}
	cj = as
eU:
	lb = m.G1
	if lb == 0 {
		goto eV
	}
eW:
	bd = cj
	goto cP
eT:
	m.StepsLeft = b - 1
	k9 = Fn7829(m, 16831376, 6)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		e = ar
		f = as
		g = t
		h = l
		i = c
		j = 8
		goto a
	}
	cj = k9
	goto eU
eV:
	*(*int32)(unsafe.Add(a, _consts[15])) = cj
	goto eW
cQ:
	m.StepsLeft = b - 1
	ld = Fn7835(m, bd)
	a = m.M
	b = m.StepsLeft
	be = ld
	goto cR
cS:
	m.StepsLeft = b - 1
	lf = Fn4652(m, r, be)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		e = be
		f = bd
		g = t
		h = l
		i = c
		j = 9
		goto a
	}
	K = lf
	goto cT
cU:
	at = be
	goto cV
cW:
	if at != 0 {
		cn = at
		av = t
		goto dc
	}
	lj = *(*int32)(unsafe.Add(a, _consts[16]))
	au = lj
	goto cX
cY:
	es = lk
	goto cZ
c0:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(d == 10) != 0 {
		goto eX
	}
	ck = au
eY:
	lo = m.G1
	if lo == 0 {
		goto eZ
	}
e0:
	cl = ck
	goto c1
eX:
	m.StepsLeft = b - 1
	lm = Fn7829(m, 16831376, 6)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		e = at
		f = K
		g = au
		h = l
		i = c
		j = 10
		goto a
	}
	ck = lm
	goto eY
eZ:
	*(*int32)(unsafe.Add(a, _consts[16])) = ck
	goto e0
c2:
	m.StepsLeft = b - 1
	lq = Fn7835(m, cl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = 201
	bf = p + 80
	V = lq
	goto c3
c4:
	et = 1
	m.StepsLeft = b - 1
	ls = Fn8516(m, l, 42, et, bf)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == et {
		e = bf
		f = K
		g = V
		h = l
		i = c
		j = 11
		goto a
	}
	cm = ls
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = cm
	bg = p - -64
	goto c7
c8:
	eu = 1
	m.StepsLeft = b - 1
	lw = Fn8516(m, K, 43, eu, bg)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == eu {
		e = bg
		f = K
		g = V
		h = l
		i = c
		j = 12
		goto a
	}
	bh = lw
	goto c9
da:
	m.StepsLeft = b - 1
	lz = Fn4667(m, r, V, bh)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		e = bh
		f = K
		g = V
		h = l
		i = c
		j = 13
		goto a
	}
	ev = lz
	goto db
dd:
	lC = *(*int32)(unsafe.Add(a, _consts[17]))
	aw = lC
	goto de
df:
	ew = lD
	goto dg
dh:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(d == 14) != 0 {
		goto e1
	}
	co = aw
e2:
	lH = m.G1
	if lH == 0 {
		goto e3
	}
e4:
	bi = co
	goto di
e1:
	m.StepsLeft = b - 1
	lF = Fn7829(m, 16831398, 4)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		e = cn
		f = aw
		g = av
		h = l
		i = c
		j = 14
		goto a
	}
	co = lF
	goto e2
e3:
	*(*int32)(unsafe.Add(a, _consts[17])) = co
	goto e4
dj:
	m.StepsLeft = b - 1
	lJ = Fn7835(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = lJ
	goto dk
dl:
	m.StepsLeft = b - 1
	lL = Fn4652(m, r, bj)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		e = bj
		f = bi
		g = av
		h = l
		i = c
		j = 15
		goto a
	}
	D = lL
	goto dm
dn:
	ex = base.B2i32(D == 2)
	if D == 2 {
		bn = ex
		X = D
		L = av
		goto r
	}
	lO = *(*int32)(unsafe.Add(a, _consts[18]))
	cp = ex
	ax = lO
	goto do
dp:
	ey = lP
	goto dq
dr:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(d == 16) != 0 {
		goto e5
	}
	cq = ax
e6:
	lT = m.G1
	if lT == 0 {
		goto e7
	}
e8:
	cr = cq
	goto ds
e5:
	m.StepsLeft = b - 1
	lR = Fn7829(m, 16831398, 4)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		e = cp
		f = D
		g = ax
		h = l
		i = c
		j = 16
		goto a
	}
	cq = lR
	goto e6
e7:
	*(*int32)(unsafe.Add(a, _consts[18])) = cq
	goto e8
dt:
	m.StepsLeft = b - 1
	lV = Fn7835(m, cr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 201
	bk = p + 48
	W = lV
	goto du
dv:
	ez = 1
	m.StepsLeft = b - 1
	lX = Fn8516(m, l, 42, ez, bk)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == ez {
		e = bk
		f = D
		g = W
		h = l
		i = c
		j = 17
		goto a
	}
	cs = lX
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = cs
	bl = p + 32
	goto dy
dz:
	eA = 1
	m.StepsLeft = b - 1
	l4 = Fn8516(m, D, 43, eA, bl)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == eA {
		e = bl
		f = D
		g = W
		h = l
		i = c
		j = 18
		goto a
	}
	bm = l4
	goto dA
dB:
	m.StepsLeft = b - 1
	l7 = Fn4667(m, r, W, bm)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		e = bm
		f = D
		g = W
		h = l
		i = c
		j = 19
		goto a
	}
	eB = l7
	goto dC
dD:
	ma = *(*int32)(unsafe.Add(a, _consts[19]))
	ay = ma
	goto dE
dF:
	eC = mb
	goto dG
dH:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(d == 20) != 0 {
		goto e9
	}
	ct = ay
fa:
	mf = m.G1
	if mf == 0 {
		goto fb
	}
fc:
	bo = ct
	goto dI
e9:
	m.StepsLeft = b - 1
	md = Fn7829(m, 16893251, 6)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		e = bn
		f = X
		g = L
		h = ay
		i = c
		j = 20
		goto a
	}
	ct = md
	goto fa
fb:
	*(*int32)(unsafe.Add(a, _consts[19])) = ct
	goto fc
dJ:
	m.StepsLeft = b - 1
	mh = Fn7835(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = mh
	goto dK
dL:
	cu = 0
	mj = m.G1
	if mj == 2 {
		goto fd
	}
	cv = r
	cw = bp
	eD = cu
	eE = cu
fe:
	ms = m.G1
	if ms == 2 {
		goto ff
	}
	eF = cu
fg:
	mz = m.G1
	if mz == 0 {
		goto fh
	}
	br = cw
	bs = eD
	cx = eE
fi:
	mB = m.G1
	eG = 0
	if base.B2i32(mB == eG)|base.B2i32(eF == eG) != 0 {
		goto fj
	}
	eH = br
fk:
	mE = m.G1
	if mE == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mP = m.G1
	if mP == 1 {
		e = bp
		f = X
		g = L
		h = bo
		i = c
		j = 21
		goto a
	}
	F = eJ
	goto dM
fd:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 16
	mn = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(bq)))
	mp = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	mq = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	cv = mo
	cw = mp
	eD = mq
	eE = mr
	goto fe
fm:
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = 0
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 4
	mL = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cv
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cx
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 16
	eJ = 0
	goto w
ff:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 4
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	eF = my
	goto fg
fh:
	mA = m.G0
	az = mA - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cw
	br = az + 12
	bs = az
	cx = az + 8
	goto fi
fj:
	m.StepsLeft = b - 1
	mC = Fn4659(m, cv, br, cx)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		goto fm
	}
	eH = mC
	goto fk
fl:
	mF = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	m.G0 = bs + 16
	if eH != 0 {
		goto fn
	}
	cy = 10
fo:
	if cy == 10 {
		goto fp
	}
	eI = cy
fq:
	eJ = eI
	goto w
fn:
	cy = mF
	goto fo
fp:
	eI = 2
	goto fq
dN:
	bu = bp
	goto dO
dP:
	if bu != 0 {
		cD = X
		goto s
	}
	mS = *(*int32)(unsafe.Add(a, _consts[20]))
	aA = mS
	goto dQ
dR:
	eK = mT
	goto dS
dT:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(d == 22) != 0 {
		goto fr
	}
	cz = aA
fs:
	mX = m.G1
	if mX == 0 {
		goto ft
	}
fu:
	bv = cz
	goto dU
fr:
	m.StepsLeft = b - 1
	mV = Fn7829(m, 16819813, 4)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		e = bu
		f = aA
		g = L
		h = F
		i = c
		j = 22
		goto a
	}
	cz = mV
	goto fs
ft:
	*(*int32)(unsafe.Add(a, _consts[20])) = cz
	goto fu
dV:
	m.StepsLeft = b - 1
	mZ = Fn7835(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = mZ
	goto dW
dX:
	m.StepsLeft = b - 1
	m1 = Fn4652(m, r, bw)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		e = bw
		f = bv
		g = L
		h = F
		i = c
		j = 23
		goto a
	}
	Y = m1
	goto dY
dZ:
	if Y == 2 {
		cD = Y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 25
	Z = p + 16
	goto d0
d1:
	eL = 1
	m.StepsLeft = b - 1
	m5 = Fn8516(m, Y, 37, eL, Z)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == eL {
		e = Z
		f = Y
		g = L
		h = F
		i = c
		j = 24
		goto a
	}
	aB = m5
	goto d2
d3:
	m8 = *(*int32)(unsafe.Add(a, _consts[21]))
	aC = m8
	goto d4
d5:
	eM = m9
	goto d6
d7:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(d == 25) != 0 {
		goto fv
	}
	cA = aC
fw:
	nd = m.G1
	if nd == 0 {
		goto fx
	}
fy:
	cB = cA
	goto d8
fv:
	m.StepsLeft = b - 1
	nb = Fn7829(m, 16819813, 4)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		e = Z
		f = aC
		g = aB
		h = F
		i = c
		j = 25
		goto a
	}
	cA = nb
	goto fw
fx:
	*(*int32)(unsafe.Add(a, _consts[21])) = cA
	goto fy
d9:
	m.StepsLeft = b - 1
	nf = Fn7835(m, cB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	aD = nf
	goto ea
eb:
	eN = 1
	m.StepsLeft = b - 1
	nh = Fn8516(m, aB, 43, eN, p)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == eN {
		e = Z
		f = aD
		g = aB
		h = F
		i = c
		j = 26
		goto a
	}
	cC = nh
	goto ec
ed:
	m.StepsLeft = b - 1
	nk = Fn4667(m, r, aD, cC)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		e = cC
		f = aD
		g = aB
		h = F
		i = c
		j = 27
		goto a
	}
	goto ee
ef:
	eO = cD
	goto eg
ei:
	m.G0 = p + 96
	eQ = eP
	goto t
aw:
	m.G0 = o + 16
	m.StepsLeft = b
	return cE
ax:
	nA = *(*int32)(unsafe.Add(a, _consts[22]))
	bC = nA
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3887(m, bC, 16860972, 0)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		u = bC
		v = bx
		w = by
		x = bz
		y = bA
		z = bB
		A = 9
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	nF = *(*int32)(unsafe.Add(a, _consts[22]))
	cM = nF
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3887(m, cM, 16860922, 0)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		u = cM
		v = cH
		w = cI
		x = cJ
		y = cK
		z = cL
		A = 10
		goto b
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, lv, lw, lx, ly, lz, k, lA, lB, lC, lD, lE, lF, lG, lH, lI int32
	var lJ, lK, d, l, j, e6, ct, cu, e7, z, A, cv, B, lL, lM, lN int32
	var lO, lP, lQ, lR, C, lS, e8, e9, cw, D, lT, fa, lU, lV, cx, lW int32
	var cy, lX, cz, fb, cA, cB, lY, lZ, l3, fc, bl, ad, bm, t, l4, fd int32
	var l5, fe, ff, fg, bn, cC, l6, fh, l7, l8, x, bo, l9, fi, bp, G int32
	var ma, fj, mb, fk, fl, fm, bq, cD, mc, md, me, H, br, mf, mg, bs int32
	var mh, mi, fn, bt, mj, fo, mk, bu, u, cE, v, cF, ml, mm, mn, cG int32
	var mo, fp, mp, ae, bv, I, mq, cH, af, ag, ah, mr, ms, mt, mu, mv int32
	var mw, n, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, cI, fq, cJ int32
	var fr, cK, bw, cL, cM, cN, J, cO, mI, mJ, mK, mL, mM, mN, mO, cP int32
	var mP, cQ, cR, bx, cS, K, cT, cU, cV, fs, by, cW, bz, ft, ai, aj int32
	var cX, mQ, fu, fv, bA, c, ak, mR, fw, mS, mT, i, mU, fx, h, cY int32
	var fy, L, al, fz, am, an, cZ, c0, fA, fB, fC, c1, N, ao, ap, c2 int32
	var c3, c4, fD, fE, fF, g, e, c5, fG, fH, fI, bB, fJ, fK, fL, fM int32
	var bC, fN, bD, fO, bE, fP, fQ, fR, fS, aq, ar, c6, c7, fT, fU, fV int32
	var fW, as, at, c8, c9, da, fX, fY, db, dc, fZ, f0, f1, bF, f2, f3 int32
	var f4, f5, bG, f6, bH, f7, bI, f8, f9, ga, gb, au, av, dd, de, gc int32
	var gd, ge, gf, aw, ax, df, dg, dh, gg, gh, gi, di, dj, gj, gk, gl int32
	var bJ, gm, gn, gp, gq, bK, gr, bL, gs, bM, gt, gu, gv, dk, gw, gx int32
	var gy, gz, E, ay, az, aA, w, dl, dm, bN, gA, dn, do, gB, gC, aB int32
	var aC, dp, dq, gD, gE, gF, gG, aD, aE, dr, ds, dt, gH, gI, du, gJ int32
	var gK, gL, bO, gM, gN, gO, gP, bP, gQ, bQ, gR, bR, gS, gT, gU, aF int32
	var gV, dv, gW, gX, gY, gZ, g0, aG, aH, dw, dx, g1, g2, g3, dy, aI int32
	var aJ, dz, dA, g4, g5, g6, dB, g7, g8, aK, aL, dC, dD, g9, ha, hb int32
	var dE, dF, aM, dG, aN, aO, hc, hd, he, hf, hg, hh, aP, aQ, dH, dI int32
	var hi, hj, hk, hl, aR, aS, dJ, dK, dL, hm, hn, dM, ho, hp, hq, bS int32
	var hr, hs, ht, hu, bT, hv, bU, hw, bV, hx, hy, hz, aT, hA, bW, hB int32
	var hC, hD, hE, hF, hG, aU, aV, dN, dO, hH, hI, hJ, dP, aW, aX, dQ int32
	var dR, hK, hL, hM, dS, hN, hO, aY, aZ, dT, dU, hP, hQ, hR, dV, dW int32
	var a0, dX, a1, a2, hS, hT, hU, hV, hW, hX, a3, a4, dY, dZ, hY, hZ int32
	var h0, h1, a5, a6, d0, d1, d2, h2, h3, d3, h4, h5, h6, bX, h7, h8 int32
	var h9, ia, bY, ib, bZ, ic, b0, id, ie, ig, a7, ih, b1, ii, ij, ik int32
	var il, im, in, a8, a9, d4, d5, io, ip, iq, d6, ba, bb, d7, d8, ir int32
	var is, it, d9, iu, iv, bc, bd, ea, eb, iw, ix, iy, ec, ed, be, ee int32
	var bf, bg, iz, iA, iB, iC, iD, O, ef, eg, eh, iE, iF, iG, iH, mV int32
	var iI, iJ, mW, iK, mX, b2, iL, iM, iN, iO, ei, iP, mY, mZ, ej, m0 int32
	var iQ, m1, m2, P, Q, m3, ek, b3, bh, iR, iS, iT, iU, m4, iV, b4 int32
	var iW, m5, iX, el, iY, iZ, i0, i1, i2, i3, m6, m7, m8, em, m9, i4 int32
	var en, eo, i5, na, bi, nb, nc, b5, nd, i6, i7, i8, i9, ja, jb, ne int32
	var nf, ng, nh, ni, nj, o, nk, nl, nm, nn, no, jc, jd, je, jf, jg int32
	var np, ep, jh, ji, nq, b6, jj, jk, b7, nr, jl, eq, jm, er, jn, jo int32
	var F, es, b8, R, et, eu, S, jp, jq, jr, js, ev, b9, jt, ca, bj int32
	var ju, jv, jw, jx, ew, ex, jy, jz, jA, jB, jC, ey, cb, jD, ez, jE int32
	var ns, jF, jG, jH, nt, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, eA, jX, jY, nu, jZ, eB, bk, nv, eC, cc, nw, cd int32
	var ce, nx, j0, j1, cf, eD, ny, cg, ch, j2, nz, nA, nB, j3, nC, nD int32
	var j4, j5, nE, j6, j7, nF, nG, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, nH, nI, nJ, nK, nL, nM, p, nN, nO, nP int32
	var j8, nQ, eE, nR, j9, nS, eF, nT, ka, nU, kb, ci, kc, kd, ke, kf int64
	var kg, nV, nW, nX, nY, kh, nZ, eG, n0, ki, n1, eH, n2, kj, n3, kk int64
	var cj, kl, km, kn, ko, kp, n4, n5, n6, n7, kq, n8, eI, n9, kr, oa int64
	var eJ, ob, ks, oc, kt, ck, ku, kv, kw, kx, ky, od, oe, of, og, kz int64
	var oh, eK, oi, kA, oj, eL, ok, kB, ol, kC, cl, kD, kE, kF, kG, kH int64
	var om, on, oo, op, oq, or, kI, os, ot, ou, ov, q, kJ, ow, eM, ox int64
	var kK, oy, eN, oz, kL, oA, eO, oB, kM, cm, oC, oD, oE, oF, oG, oH int64
	var eP, oI, kN, oJ, eQ, oK, kO, oL, eR, oM, kP, oN, kQ, cn, kR, kS int64
	var kT, kU, kV, oO, oP, oQ, oR, oS, oT, kW, oU, oV, oW, oX, r, kX int64
	var oY, eS, oZ, kY, o0, eT, o1, kZ, o2, eU, o3, k0, co, o4, o5, o6 int64
	var o7, o8, o9, eV, pa, k1, pb, eW, pc, k2, pd, eX, pe, k3, pf, k4 int64
	var cp, k5, k6, k7, k8, k9, pg, ph, pi, pj, pk, pl, la, pm, pn, po int64
	var pp, s, lb, pq, eY, pr, lc, ps, eZ, pt, ld, pu, e0, pv, le, cq int64
	var pw, px, py, pz, pA, pB, e1, pC, lf, cr, pD, e2, pE, pF, pG, lg int64
	var cs, lh, pH, li, y, lj, e3, lk, ll, lm, ln, lo, lp, lq, lr, e4 int64
	var pI, pJ, pK, pL, pM, pN, ls, pO, pP, lt, lu, e5, pQ int64
	f = 0
	lv = m.G1
	if lv == 2 {
		goto p
	}
	d = l0
	l = l1
	j = l2
	e6 = f
	ct = f
	cu = f
	e7 = f
	z = f
	A = f
	cv = f
	B = f
q:
	lL = m.G1
	if lL == 2 {
		goto r
	}
	C = f
s:
	lS = m.G1
	if lS == 0 {
		goto t
	}
	cw = e6
	D = e7
u:
	lT = m.G1
	fa = 0
	if base.B2i32(lT == fa)|base.B2i32(C == fa) != 0 {
		goto v
	}
	cx = cw
w:
	lW = m.G1
	if lW != 0 {
		goto x
	}
	cy = base.B2i32(cx == 0)
y:
	lX = m.G1
	if lX == 0 {
		goto z
	}
	bl = cy
	ad = ct
	bm = cu
	t = cv
A:
	l4 = m.G1
	if l4 == 0 {
		goto B
	}
	bn = l
	cC = bl
C:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(C == 1) != 0 {
		goto D
	}
E:
	l8 = m.G1
	if l8 == 0 {
		goto a
	}
	x = bn
	bo = cC
d:
	l9 = m.G1
	if l9 == 0 {
		goto F
	}
	bp = bo
	G = bm
G:
	ma = m.G1
	if ma == 0 {
		goto H
	}
	bq = j
	cD = bp
I:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(C == 2) != 0 {
		goto J
	}
K:
	me = m.G1
	if me == 0 {
		goto a
	}
	H = bq
	br = cD
e:
	mf = m.G1
	if mf == 0 {
		goto L
	}
	bu = x
	u = H
	cE = br
	v = ad
	cF = G
M:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(C == 3) != 0 {
		goto N
	}
	cG = bu
O:
	mo = m.G1
	if mo == 0 {
		goto P
	}
	ae = cG
	bv = cE
	I = cF
Q:
	mq = m.G1
	if mq == 0 {
		goto R
	}
	af = bv
	ag = z
	ah = B
S:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(C == 4) != 0 {
		goto T
	}
U:
	no = m.G1
	if no == 0 {
		goto V
	}
	je = af
	jf = ag
	jg = ah
W:
	np = m.G1
	if np == 0 {
		goto X
	}
	jI = ae
	jJ = u
	jK = je
	jL = v
	jM = I
	jN = jf
	jO = A
	jP = t
	jQ = jg
Y:
	jR = jI
	jS = jJ
	jT = jK
	jU = jL
	jV = jM
	jW = jN
	eA = jO
	jX = jP
	jY = jQ
Z:
	nu = m.G1
	if nu == 0 {
		goto aa
	}
	eB = jR
	bk = jS
ab:
	nv = m.G1
	if nv == 0 {
		goto ac
	}
	eC = eB
	cc = jU
ad:
	nw = m.G1
	if nw == 0 {
		goto ae
	}
	cg = eC
	ch = bk
	j2 = eA
af:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(C == 5) != 0 {
		goto ag
	}
	j3 = ch
ah:
	nC = m.G1
	if nC == 0 {
		goto ai
	}
	j5 = cg
aj:
	nE = m.G1
	if nE == 0 {
		goto ak
	}
h:
	nF = m.G1
	if nF == 0 {
		goto al
	}
a:
	nG = m.G1
	if nG == 0 {
		goto am
	}
an:
	m.StepsLeft = a
	return
p:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(b, uint32(lx)))
	*(*int32)(unsafe.Add(b, uint32(lw))) = ly - 44
	lz = m.G2
	k = *(*int32)(unsafe.Add(b, uint32(lz)))
	lA = *(*int32)(unsafe.Add(b, uint32(k)))
	lB = *(*int32)(unsafe.Add(b, uint32(k)+8))
	lC = *(*int32)(unsafe.Add(b, uint32(k)+12))
	lD = *(*int32)(unsafe.Add(b, uint32(k)+16))
	lE = *(*int32)(unsafe.Add(b, uint32(k)+20))
	lF = *(*int32)(unsafe.Add(b, uint32(k)+24))
	lG = *(*int32)(unsafe.Add(b, uint32(k)+28))
	lH = *(*int32)(unsafe.Add(b, uint32(k)+32))
	lI = *(*int32)(unsafe.Add(b, uint32(k)+36))
	lJ = *(*int32)(unsafe.Add(b, uint32(k)+40))
	lK = *(*int32)(unsafe.Add(b, uint32(k)+4))
	d = lA
	l = lK
	j = lB
	e6 = lC
	ct = lD
	cu = lE
	e7 = lF
	z = lG
	A = lH
	cv = lI
	B = lJ
	goto q
b:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(b, uint32(nH)))
	*(*int32)(unsafe.Add(b, uint32(nI))) = ac
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(b, uint32(nK)))
	*(*int32)(unsafe.Add(b, uint32(nJ))) = nL + 4
	nM = m.G2
	p = *(*int32)(unsafe.Add(b, uint32(nM)))
	*(*int32)(unsafe.Add(b, uint32(p))) = d
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = T
	*(*int32)(unsafe.Add(b, uint32(p)+8)) = U
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = V
	*(*int32)(unsafe.Add(b, uint32(p)+16)) = W
	*(*int32)(unsafe.Add(b, uint32(p)+20)) = X
	*(*int32)(unsafe.Add(b, uint32(p)+24)) = D
	*(*int32)(unsafe.Add(b, uint32(p)+28)) = Y
	*(*int32)(unsafe.Add(b, uint32(p)+32)) = Z
	*(*int32)(unsafe.Add(b, uint32(p)+36)) = aa
	*(*int32)(unsafe.Add(b, uint32(p)+40)) = ab
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(b, uint32(nO)))
	*(*int32)(unsafe.Add(b, uint32(nN))) = nP + 44
	m.StepsLeft = a
	return
r:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(b, uint32(lN)))
	*(*int32)(unsafe.Add(b, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(b, uint32(lP)))
	lR = *(*int32)(unsafe.Add(b, uint32(lQ)))
	C = lR
	goto s
t:
	e8 = m.G0
	e9 = e8 - 256
	m.G0 = e9
	cw = e8
	D = e9
	goto u
v:
	m.StepsLeft = a - 1
	lU = Fn535(m, d, l, j, 3)
	b = m.M
	a = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		T = l
		U = j
		V = cw
		W = ct
		X = cu
		Y = z
		Z = A
		aa = cv
		ab = B
		ac = 0
		goto b
	}
	cx = lU
	goto w
x:
	cy = cx
	goto y
z:
	if cy != 0 {
		goto a
	}
	cz = int32(*(*uint16)(unsafe.Add(b, uint32(l)+12)))
	fb = base.I32_extend16_s(cz)
	if cz == 1 {
		goto f
	}
	if cz == 65535 {
		goto f
	}
	cA = int32(*(*uint16)(unsafe.Add(b, uint32(j)+12)))
	if cA == 65535 {
		goto f
	}
	if cA != 1 {
		goto ao
	}
f:
	cB = 0
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = cB
	*(*int64)(unsafe.Add(b, uint32(d)+4)) = 1
	lY = int32(*(*int16)(unsafe.Add(b, uint32(j)+12)))
	if base.B2i32(fb <= cB) != base.B2i32(cB < lY) {
		goto ap
	}
	l3 = 65535
	*(*uint16)(unsafe.Add(b, uint32(d)+12)) = uint16(l3)
	goto a
ao:
	fc = *(*int32)(unsafe.Add(b, uint32(l)+4))
	bl = base.B2i32(fc != 1)
	ad = cA
	bm = fb
	t = fc
	goto A
ap:
	lZ = 1
	*(*uint16)(unsafe.Add(b, uint32(d)+12)) = uint16(lZ)
	goto a
B:
	if bl != 0 {
		x = l
		bo = bl
		goto d
	}
	fd = *(*int32)(unsafe.Add(b, uint32(l)+16))
	l5 = base.B2i32(fd != 1)
	if fd != 1 {
		x = l
		bo = l5
		goto d
	}
	fe = *(*int32)(unsafe.Add(b, uint32(l)+8))
	ff = base.B2i32(fe != 1)
	if fe != 1 {
		x = l
		bo = ff
		goto d
	}
	if 0 < bm {
		goto aq
	}
	fg = -10
ar:
	bn = fg
	cC = ff
	goto C
aq:
	fg = 10
	goto ar
D:
	m.StepsLeft = a - 1
	Fn537(m, d, j, bn)
	b = m.M
	a = m.StepsLeft
	fh = 1
	l7 = m.G1
	if l7 == fh {
		T = bn
		U = j
		V = cC
		W = ad
		X = bm
		Y = z
		Z = A
		aa = t
		ab = B
		ac = fh
		goto b
	}
	goto E
F:
	fi = *(*int32)(unsafe.Add(b, uint32(j)+4))
	bp = base.B2i32(fi != 1)
	G = fi
	goto G
H:
	if bp != 0 {
		H = j
		br = bp
		goto e
	}
	fj = *(*int32)(unsafe.Add(b, uint32(j)+16))
	mb = base.B2i32(fj != 1)
	if fj != 1 {
		H = j
		br = mb
		goto e
	}
	fk = *(*int32)(unsafe.Add(b, uint32(j)+8))
	fl = base.B2i32(fk != 1)
	if fk != 1 {
		H = j
		br = fl
		goto e
	}
	if 0 < base.I32_extend16_s(ad) {
		goto as
	}
	fm = -10
at:
	bq = fm
	cD = fl
	goto I
as:
	fm = 10
	goto at
J:
	m.StepsLeft = a - 1
	Fn537(m, d, x, bq)
	b = m.M
	a = m.StepsLeft
	md = m.G1
	if md == 1 {
		T = x
		U = bq
		V = cD
		W = ad
		X = G
		Y = z
		Z = A
		aa = t
		ab = B
		ac = 2
		goto b
	}
	goto K
L:
	mg = base.B2i32(uint32(t) < uint32(G))
	if uint32(t) < uint32(G) {
		goto au
	}
	bs = x
av:
	mh = *(*int32)(unsafe.Add(b, uint32(bs)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = mh
	mi = int32(*(*int16)(unsafe.Add(b, uint32(bs)+12)))
	fn = base.B2i32(mi <= 0)
	if uint32(t) < uint32(G) {
		goto aw
	}
	bt = H
ax:
	mj = int32(*(*int16)(unsafe.Add(b, uint32(bt)+12)))
	if fn^base.B2i32(0 < mj) != 0 {
		goto ay
	}
	fo = -2
az:
	*(*uint16)(unsafe.Add(b, uint32(d)+12)) = uint16(fo)
	mk = *(*int32)(unsafe.Add(b, uint32(bt)+8))
	bu = mk
	u = bt
	cE = fn
	v = bs
	cF = mg
	goto M
au:
	bs = H
	goto av
aw:
	bt = x
	goto ax
ay:
	fo = 2
	goto az
N:
	m.StepsLeft = a - 1
	mm = Fn525(m, d, bu)
	b = m.M
	a = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		T = bu
		U = u
		V = cE
		W = v
		X = cF
		Y = z
		Z = A
		aa = t
		ab = B
		ac = 3
		goto b
	}
	cG = mm
	goto O
P:
	if cG == 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(b, uint32(u)+4))
	mp = *(*int32)(unsafe.Add(b, uint32(v)+4))
	ae = mp
	bv = base.B2i32(uint32(fp) < 450)
	I = fp
	goto Q
R:
	if bv != 0 {
		je = bv
		jf = z
		jg = B
		goto W
	}
	cH = 16
	af = d + cH
	ag = u + cH
	ah = v + cH
	goto S
T:
	ms = m.G1
	if ms == 2 {
		goto aA
	}
	cI = ah
	fq = 0
	cJ = ae
	fr = f
	cK = f
	bw = f
	cL = I
	cM = f
	cN = ag
	J = af
	cO = f
aB:
	mI = m.G1
	if mI == 2 {
		goto aC
	}
	cP = f
aD:
	mP = m.G1
	if mP == 0 {
		goto aE
	}
	by = cI
	cW = fq
	bz = cJ
	ft = f
	ai = fr
	aj = cL
	cX = cN
aF:
	mQ = m.G1
	if mQ == 0 {
		goto aG
	}
	bA = by
	c = cK
	ak = cM
aH:
	mR = m.G1
	fw = 0
	if base.B2i32(mR == fw)|base.B2i32(cP == fw) != 0 {
		goto aI
	}
	i = bw
aJ:
	mU = m.G1
	if mU == 0 {
		goto aK
	}
	iN = bA
	iO = c
	ei = i
	iP = ak
aL:
	mY = m.G1
	if mY == 0 {
		goto aM
	}
	ej = bz
aN:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(cP == 1) != 0 {
		goto aO
	}
aP:
	m2 = m.G1
	if m2 == 0 {
		goto aQ
	}
	P = ei
	Q = cO
i:
	m3 = m.G1
	if m3 == 0 {
		goto aR
	}
j:
	nn = m.G1
	if nn == 1 {
		T = ae
		U = u
		V = af
		W = v
		X = I
		Y = ag
		Z = A
		aa = t
		ab = ah
		ac = 4
		goto b
	}
	goto U
aA:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(b, uint32(mu)))
	*(*int32)(unsafe.Add(b, uint32(mt))) = mv - 44
	mw = m.G2
	n = *(*int32)(unsafe.Add(b, uint32(mw)))
	mx = *(*int32)(unsafe.Add(b, uint32(n)))
	my = *(*int32)(unsafe.Add(b, uint32(n)+8))
	mz = *(*int32)(unsafe.Add(b, uint32(n)+12))
	mA = *(*int32)(unsafe.Add(b, uint32(n)+16))
	mB = *(*int32)(unsafe.Add(b, uint32(n)+24))
	mC = *(*int32)(unsafe.Add(b, uint32(n)+28))
	mD = *(*int32)(unsafe.Add(b, uint32(n)+32))
	mE = *(*int32)(unsafe.Add(b, uint32(n)+36))
	mF = *(*int32)(unsafe.Add(b, uint32(n)+40))
	mG = *(*int32)(unsafe.Add(b, uint32(n)+4))
	mH = *(*int32)(unsafe.Add(b, uint32(n)+20))
	cI = my
	fq = mH
	cJ = mx
	fr = mC
	cK = mB
	bw = mD
	cL = mG
	cM = mE
	cN = mz
	J = mA
	cO = mF
	goto aB
k:
	ne = m.G2
	nf = *(*int32)(unsafe.Add(b, uint32(ne)))
	*(*int32)(unsafe.Add(b, uint32(nf))) = jb
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(b, uint32(nh)))
	*(*int32)(unsafe.Add(b, uint32(ng))) = ni + 4
	nj = m.G2
	o = *(*int32)(unsafe.Add(b, uint32(nj)))
	*(*int32)(unsafe.Add(b, uint32(o))) = i7
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = aj
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = i6
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = cX
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = J
	*(*int32)(unsafe.Add(b, uint32(o)+20)) = cW
	*(*int32)(unsafe.Add(b, uint32(o)+24)) = i8
	*(*int32)(unsafe.Add(b, uint32(o)+28)) = ai
	*(*int32)(unsafe.Add(b, uint32(o)+32)) = i9
	*(*int32)(unsafe.Add(b, uint32(o)+36)) = ja
	*(*int32)(unsafe.Add(b, uint32(o)+40)) = cO
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(b, uint32(nl)))
	*(*int32)(unsafe.Add(b, uint32(nk))) = nm + 44
	goto j
aC:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(b, uint32(mK)))
	*(*int32)(unsafe.Add(b, uint32(mJ))) = mL - 4
	mM = m.G2
	mN = *(*int32)(unsafe.Add(b, uint32(mM)))
	mO = *(*int32)(unsafe.Add(b, uint32(mN)))
	cP = mO
	goto aD
aE:
	cR = cI
	cS = cJ
	cT = cL
	cV = cN
	cQ = cR
	bx = cS
	K = cT
	cU = cV
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bx) < uint32(K) {
		cR = cU
		cS = K
		cT = bx
		cV = cQ
		cQ = cR
		bx = cS
		K = cT
		cU = cV
		goto aS
	}
	fs = K - 1
	by = fs
	cW = cU
	bz = K
	ft = base.B2i32(67108864 <= uint32(fs))
	ai = K
	aj = bx
	cX = cQ
	goto aF
aG:
	if ft != 0 {
		iN = by
		iO = cK
		ei = bw
		iP = cM
		goto aL
	}
	fu = base.I32_clz(by)
	fv = 33 - fu
	bA = int32(9) << (uint(fv) % 32)
	c = fv
	ak = fu
	goto aH
aI:
	m.StepsLeft = a - 1
	mS = Fn4369(m, bA, 4)
	b = m.M
	a = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		i6 = bA
		i7 = bz
		i8 = c
		i9 = bw
		ja = ak
		jb = 0
		goto k
	}
	i = mS
	goto aJ
aK:
	fx = 2
	h = i + int32(3)<<(uint(c)%32)<<(uint(fx)%32)
	cY = bz << (uint(fx) % 32)
	if cY != 0 {
		goto aT
	}
aU:
	fy = 1
	L = fy << (uint(c) % 32)
	al = L - ai
	fz = al << 2
	if fz != 0 {
		goto aV
	}
aW:
	am = 1
	an = 24
	cZ = fy
	c0 = 17
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am&an == 0 {
		goto aY
	}
	j8 = base.I64_extend_i32_u(c0)
	nQ = base.I64_rem_u_s(j8*base.I64_extend_i32_u(cZ), int64(3221225473))
	fA = base.I32_wrap_i64(nQ)
	if am == an {
		goto aZ
	}
	fB = am ^ an
	fC = fA
	eE = j8
a0:
	nR = base.I64_rem_u_s(eE*eE, int64(3221225473))
	am = am << 1
	an = fB
	cZ = fC
	c0 = base.I32_wrap_i64(nR)
	goto aX
aT:
	base.MemoryCopy(m, h, cW, cY)
	goto aU
aV:
	base.MemoryFill(m, cY+h, int32(0), fz)
	goto aW
aZ:
	c1 = 1
	N = c1 << (uint(ak-6) % 32)
	ao = c1
	ap = N
	c2 = fA
	c3 = c1
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ao&ap == 0 {
		goto a2
	}
	j9 = base.I64_extend_i32_u(c2)
	nS = base.I64_rem_u_s(j9*base.I64_extend_i32_u(c3), int64(3221225473))
	c4 = base.I32_wrap_i64(nS)
	if ao == ap {
		goto a3
	}
	fD = ao ^ ap
	fE = c4
	eF = j9
a4:
	nT = base.I64_rem_u_s(eF*eF, int64(3221225473))
	ao = ao << 1
	ap = fD
	c2 = base.I32_wrap_i64(nT)
	c3 = fE
	goto a1
aY:
	fB = an
	fC = cZ
	eE = base.I64_extend_i32_u(c0)
	goto a0
a3:
	fF = int32(4) << (uint(c) % 32)
	g = i + fF<<2
	e = 32 - ak
	c5 = -1073741823
	if e <= 0 {
		goto a5
	}
	ka = base.I64_extend_i32_u(c4)
	nU = base.I64_rem_u_s(ka*ka, base.I64_extend_i32_u(c5))
	m.StepsLeft = a - 1
	Fn541(m, c, h, g, i, e-1, base.I32_wrap_i64(nU), c5)
	b = m.M
	a = m.StepsLeft
	fG = g
a6:
	fH = 1
	fI = fH << (uint(c-fH) % 32)
	bB = c + (e ^ -1)
	fJ = int32(uint32(fI) >> (uint(bB) % 32))
	if fJ != 0 {
		goto a7
	}
a8:
	fS = 1
	aq = fS
	ar = 26
	c6 = fS
	c7 = 17
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aq&ar == 0 {
		goto ba
	}
	kh = base.I64_extend_i32_u(c7)
	nZ = base.I64_rem_u_s(kh*base.I64_extend_i32_u(c6), int64(3489660929))
	fT = base.I32_wrap_i64(nZ)
	if aq == ar {
		goto bb
	}
	fU = aq ^ ar
	fV = fT
	eG = kh
bc:
	n0 = base.I64_rem_u_s(eG*eG, int64(3489660929))
	aq = aq << 1
	ar = fU
	c6 = fV
	c7 = base.I32_wrap_i64(n0)
	goto a9
a2:
	fD = ap
	fE = c3
	eF = base.I64_extend_i32_u(c2)
	goto a4
a5:
	fG = h
	goto a6
a7:
	fK = int32(1) << (uint(bB) % 32)
	fL = 2
	kb = base.I64_extend_i32_u(c4)
	ci = base.I64_extend_i32_u(c5)
	fM = -1073741824
	bC = 0
	kc = 1
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kd = kc & 4294967295
	fN = 2
	ke = base.I64_extend_i32_u(fM)
	bD = fG + bC<<1<<(uint(bB)%32)<<(uint(fN)%32)
	fO = fK
	bE = i + bC<<(uint(bB)%32)<<(uint(fN)%32)
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kf = int64(*(*uint32)(unsafe.Add(b, uint32(bD))))
	kg = int64(*(*uint32)(unsafe.Add(b, uint32(bD+fK<<(uint(fL)%32)))))
	nV = base.I64_rem_u_s(kf+kg*ke, ci)
	*(*uint32)(unsafe.Add(b, uint32(bE+fI<<(uint(fL)%32)))) = uint32(nV)
	nW = base.I64_rem_u_s(kf+kg*kd, ci)
	*(*uint32)(unsafe.Add(b, uint32(bE))) = uint32(nW)
	fP = 4
	fQ = fO - 1
	if fQ != 0 {
		bD = bD + fP
		fO = fQ
		bE = bE + fP
		goto be
	}
	nX = base.I64_rem_u_s(kb*kd, ci)
	nY = base.I64_rem_u_s(kb*ke, ci)
	fR = bC + 1
	if fR != fJ {
		fM = base.I32_wrap_i64(nY)
		bC = fR
		kc = nX
		goto bd
	}
	goto a8
bb:
	fW = 1
	as = fW
	at = N
	c8 = fT
	c9 = fW
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if as&at == 0 {
		goto bg
	}
	ki = base.I64_extend_i32_u(c8)
	n1 = base.I64_rem_u_s(ki*base.I64_extend_i32_u(c9), int64(3489660929))
	da = base.I32_wrap_i64(n1)
	if as == at {
		goto bh
	}
	fX = as ^ at
	fY = da
	eH = ki
bi:
	n2 = base.I64_rem_u_s(eH*eH, int64(3489660929))
	as = as << 1
	at = fX
	c8 = base.I32_wrap_i64(n2)
	c9 = fY
	goto bf
ba:
	fU = ar
	fV = c6
	eG = base.I64_extend_i32_u(c7)
	goto bc
bh:
	db = i + L<<2
	dc = -805306367
	if e <= 0 {
		goto bj
	}
	kj = base.I64_extend_i32_u(da)
	n3 = base.I64_rem_u_s(kj*kj, base.I64_extend_i32_u(dc))
	m.StepsLeft = a - 1
	Fn541(m, c, h, g, db, e-1, base.I32_wrap_i64(n3), dc)
	b = m.M
	a = m.StepsLeft
	fZ = g
bk:
	f0 = 1
	f1 = f0 << (uint(c-f0) % 32)
	bF = c + (e ^ -1)
	f2 = int32(uint32(f1) >> (uint(bF) % 32))
	if f2 != 0 {
		goto bl
	}
bm:
	gb = 1
	au = gb
	av = 29
	dd = gb
	de = 17
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au&av == 0 {
		goto bo
	}
	kq = base.I64_extend_i32_u(de)
	n8 = base.I64_rem_u_s(kq*base.I64_extend_i32_u(dd), int64(3892314113))
	gc = base.I32_wrap_i64(n8)
	if au == av {
		goto bp
	}
	gd = au ^ av
	ge = gc
	eI = kq
bq:
	n9 = base.I64_rem_u_s(eI*eI, int64(3892314113))
	au = au << 1
	av = gd
	dd = ge
	de = base.I32_wrap_i64(n9)
	goto bn
bg:
	fX = at
	fY = c9
	eH = base.I64_extend_i32_u(c8)
	goto bi
bj:
	fZ = h
	goto bk
bl:
	f3 = int32(1) << (uint(bF) % 32)
	f4 = 2
	kk = base.I64_extend_i32_u(da)
	cj = base.I64_extend_i32_u(dc)
	f5 = -805306368
	bG = 0
	kl = 1
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	km = kl & 4294967295
	f6 = 2
	kn = base.I64_extend_i32_u(f5)
	bH = fZ + bG<<1<<(uint(bF)%32)<<(uint(f6)%32)
	f7 = f3
	bI = db + bG<<(uint(bF)%32)<<(uint(f6)%32)
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ko = int64(*(*uint32)(unsafe.Add(b, uint32(bH))))
	kp = int64(*(*uint32)(unsafe.Add(b, uint32(bH+f3<<(uint(f4)%32)))))
	n4 = base.I64_rem_u_s(ko+kp*kn, cj)
	*(*uint32)(unsafe.Add(b, uint32(bI+f1<<(uint(f4)%32)))) = uint32(n4)
	n5 = base.I64_rem_u_s(ko+kp*km, cj)
	*(*uint32)(unsafe.Add(b, uint32(bI))) = uint32(n5)
	f8 = 4
	f9 = f7 - 1
	if f9 != 0 {
		bH = bH + f8
		f7 = f9
		bI = bI + f8
		goto bs
	}
	n6 = base.I64_rem_u_s(kk*km, cj)
	n7 = base.I64_rem_u_s(kk*kn, cj)
	ga = bG + 1
	if ga != f2 {
		f5 = base.I32_wrap_i64(n7)
		bG = ga
		kl = n6
		goto br
	}
	goto bm
bp:
	gf = 1
	aw = gf
	ax = N
	df = gc
	dg = gf
bt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aw&ax == 0 {
		goto bu
	}
	kr = base.I64_extend_i32_u(df)
	oa = base.I64_rem_u_s(kr*base.I64_extend_i32_u(dg), int64(3892314113))
	dh = base.I32_wrap_i64(oa)
	if aw == ax {
		goto bv
	}
	gg = aw ^ ax
	gh = dh
	eJ = kr
bw:
	ob = base.I64_rem_u_s(eJ*eJ, int64(3892314113))
	aw = aw << 1
	ax = gg
	df = base.I32_wrap_i64(ob)
	dg = gh
	goto bt
bo:
	gd = av
	ge = dd
	eI = base.I64_extend_i32_u(de)
	goto bq
bv:
	gi = 2
	di = i + gi<<(uint(c)%32)<<(uint(gi)%32)
	dj = -402653183
	if e <= 0 {
		goto bx
	}
	ks = base.I64_extend_i32_u(dh)
	oc = base.I64_rem_u_s(ks*ks, base.I64_extend_i32_u(dj))
	m.StepsLeft = a - 1
	Fn541(m, c, h, g, di, e-1, base.I32_wrap_i64(oc), dj)
	b = m.M
	a = m.StepsLeft
	gj = g
by:
	gk = 1
	gl = gk << (uint(c-gk) % 32)
	bJ = c + (e ^ -1)
	gm = int32(uint32(gl) >> (uint(bJ) % 32))
	if gm != 0 {
		goto bz
	}
bA:
	dk = ai + aj
	gw = dk << 2
	if gw != 0 {
		goto bB
	}
bC:
	gx = aj - 1
	gy = al + gx
	gz = base.I32_div_u_s(gy, al)
	if uint32(gy) < uint32(gx) {
		P = i
		Q = dk
		goto i
	}
	E = 2
	ay = i + int32(8)<<(uint(c)%32)<<(uint(E)%32)
	az = i + int32(7)<<(uint(c)%32)<<(uint(E)%32)
	aA = i + int32(6)<<(uint(c)%32)<<(uint(E)%32)
	w = i + int32(5)<<(uint(c)%32)<<(uint(E)%32)
	dl = L & 2147483646
	dm = J + 4
	bN = f
bD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gA = bN * al
	if bN == gz-1 {
		goto bE
	}
	dn = al
bF:
	do = dn << 2
	if do != 0 {
		goto bG
	}
bH:
	gB = (L - dn) << 2
	if gB != 0 {
		goto bI
	}
bJ:
	gC = 1
	aB = gC
	aC = 24
	dp = gC
	dq = 17
bK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB&aC == 0 {
		goto bL
	}
	kz = base.I64_extend_i32_u(dq)
	oh = base.I64_rem_u_s(kz*base.I64_extend_i32_u(dp), int64(3221225473))
	gD = base.I32_wrap_i64(oh)
	if aB == aC {
		goto bM
	}
	gE = aB ^ aC
	gF = gD
	eK = kz
bN:
	oi = base.I64_rem_u_s(eK*eK, int64(3221225473))
	aB = aB << 1
	aC = gE
	dp = gF
	dq = base.I32_wrap_i64(oi)
	goto bK
bu:
	gg = ax
	gh = dg
	eJ = base.I64_extend_i32_u(df)
	goto bw
bx:
	gj = h
	goto by
bz:
	gn = int32(1) << (uint(bJ) % 32)
	gp = 2
	kt = base.I64_extend_i32_u(dh)
	ck = base.I64_extend_i32_u(dj)
	gq = -402653184
	bK = 0
	ku = 1
bO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kv = ku & 4294967295
	gr = 2
	kw = base.I64_extend_i32_u(gq)
	bL = gj + bK<<1<<(uint(bJ)%32)<<(uint(gr)%32)
	gs = gn
	bM = di + bK<<(uint(bJ)%32)<<(uint(gr)%32)
bP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kx = int64(*(*uint32)(unsafe.Add(b, uint32(bL))))
	ky = int64(*(*uint32)(unsafe.Add(b, uint32(bL+gn<<(uint(gp)%32)))))
	od = base.I64_rem_u_s(kx+ky*kw, ck)
	*(*uint32)(unsafe.Add(b, uint32(bM+gl<<(uint(gp)%32)))) = uint32(od)
	oe = base.I64_rem_u_s(kx+ky*kv, ck)
	*(*uint32)(unsafe.Add(b, uint32(bM))) = uint32(oe)
	gt = 4
	gu = gs - 1
	if gu != 0 {
		bL = bL + gt
		gs = gu
		bM = bM + gt
		goto bP
	}
	of = base.I64_rem_u_s(kt*kv, ck)
	og = base.I64_rem_u_s(kt*kw, ck)
	gv = bK + 1
	if gv != gm {
		gq = base.I32_wrap_i64(og)
		bK = gv
		ku = of
		goto bO
	}
	goto bA
bB:
	base.MemoryFill(m, J, int32(0), gw)
	goto bC
bQ:
	P = i
	Q = dk
	goto i
bE:
	dn = aj - gA
	goto bF
bG:
	base.MemoryCopy(m, h, gA<<2+cX, do)
	goto bH
bI:
	base.MemoryFill(m, do+h, int32(0), gB)
	goto bJ
bM:
	gG = 1
	aD = gG
	aE = N
	dr = gD
	ds = gG
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aD&aE == 0 {
		goto bS
	}
	kA = base.I64_extend_i32_u(dr)
	oj = base.I64_rem_u_s(kA*base.I64_extend_i32_u(ds), int64(3221225473))
	dt = base.I32_wrap_i64(oj)
	if aD == aE {
		goto bT
	}
	gH = aD ^ aE
	gI = dt
	eL = kA
bU:
	ok = base.I64_rem_u_s(eL*eL, int64(3221225473))
	aD = aD << 1
	aE = gH
	dr = base.I32_wrap_i64(ok)
	ds = gI
	goto bR
bL:
	gE = aC
	gF = dp
	eK = base.I64_extend_i32_u(dq)
	goto bN
bT:
	du = -1073741823
	if e <= 0 {
		goto bV
	}
	kB = base.I64_extend_i32_u(dt)
	ol = base.I64_rem_u_s(kB*kB, base.I64_extend_i32_u(du))
	m.StepsLeft = a - 1
	Fn541(m, c, h, w, g, e-1, base.I32_wrap_i64(ol), du)
	b = m.M
	a = m.StepsLeft
	gJ = w
bW:
	gK = 1
	gL = gK << (uint(c-gK) % 32)
	bO = c + (e ^ -1)
	gM = int32(uint32(gL) >> (uint(bO) % 32))
	if gM != 0 {
		goto bX
	}
bY:
	aF = i
	gV = dl
bZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oq = int64(*(*uint32)(unsafe.Add(b, uint32(aF))))
	dv = aF + fF<<(uint(E)%32)
	or = int64(*(*uint32)(unsafe.Add(b, uint32(dv))))
	kI = 3221225473
	os = base.I64_rem_u_s(oq*or, kI)
	*(*uint32)(unsafe.Add(b, uint32(dv))) = uint32(os)
	gW = 4
	ot = int64(*(*uint32)(unsafe.Add(b, uint32(aF+gW))))
	gX = dv + gW
	ou = int64(*(*uint32)(unsafe.Add(b, uint32(gX))))
	ov = base.I64_rem_u_s(ot*ou, kI)
	*(*uint32)(unsafe.Add(b, uint32(gX))) = uint32(ov)
	gY = gV - 2
	if gY != 0 {
		aF = aF + 8
		gV = gY
		goto bZ
	}
	gZ = 1
	g0 = -1073741823
	q = base.I64_extend_i32_u(g0)
	aG = 24
	aH = gZ
	dw = 17
	dx = gZ
b0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aG&aH == 0 {
		goto b1
	}
	kJ = base.I64_extend_i32_u(dw)
	ow = base.I64_rem_u_s(kJ*base.I64_extend_i32_u(dx), q)
	g1 = base.I32_wrap_i64(ow)
	if aG == aH {
		goto b2
	}
	g2 = aG ^ aH
	g3 = g1
	eM = kJ
b3:
	ox = base.I64_rem_u_s(eM*eM, q)
	aG = g2
	aH = aH << 1
	dw = base.I32_wrap_i64(ox)
	dx = g3
	goto b0
bS:
	gH = aE
	gI = ds
	eL = base.I64_extend_i32_u(dr)
	goto bU
bV:
	gJ = h
	goto bW
bX:
	gN = int32(1) << (uint(bO) % 32)
	gO = 2
	kC = base.I64_extend_i32_u(dt)
	cl = base.I64_extend_i32_u(du)
	gP = -1073741824
	bP = 0
	kD = 1
b4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kE = kD & 4294967295
	gQ = 2
	kF = base.I64_extend_i32_u(gP)
	bQ = gJ + bP<<1<<(uint(bO)%32)<<(uint(gQ)%32)
	gR = gN
	bR = g + bP<<(uint(bO)%32)<<(uint(gQ)%32)
b5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kG = int64(*(*uint32)(unsafe.Add(b, uint32(bQ))))
	kH = int64(*(*uint32)(unsafe.Add(b, uint32(bQ+gN<<(uint(gO)%32)))))
	om = base.I64_rem_u_s(kG+kH*kF, cl)
	*(*uint32)(unsafe.Add(b, uint32(bR+gL<<(uint(gO)%32)))) = uint32(om)
	on = base.I64_rem_u_s(kG+kH*kE, cl)
	*(*uint32)(unsafe.Add(b, uint32(bR))) = uint32(on)
	gS = 4
	gT = gR - 1
	if gT != 0 {
		bQ = bQ + gS
		gR = gT
		bR = bR + gS
		goto b5
	}
	oo = base.I64_rem_u_s(kC*kE, cl)
	op = base.I64_rem_u_s(kC*kF, cl)
	gU = bP + 1
	if gU != gM {
		gP = base.I32_wrap_i64(op)
		bP = gU
		kD = oo
		goto b4
	}
	goto bY
b6:
	hh = 1
	aP = hh
	aQ = 26
	dH = hh
	dI = 17
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aP&aQ == 0 {
		goto b8
	}
	kN = base.I64_extend_i32_u(dI)
	oJ = base.I64_rem_u_s(kN*base.I64_extend_i32_u(dH), int64(3489660929))
	hi = base.I32_wrap_i64(oJ)
	if aP == aQ {
		goto b9
	}
	hj = aP ^ aQ
	hk = hi
	eQ = kN
ca:
	oK = base.I64_rem_u_s(eQ*eQ, int64(3489660929))
	aP = aP << 1
	aQ = hj
	dH = hk
	dI = base.I32_wrap_i64(oK)
	goto b7
b2:
	dy = 1
	aI = dy << (uint(27-c) % 32)
	aJ = dy
	dz = dy
	dA = g1
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aI&aJ == 0 {
		goto cc
	}
	kK = base.I64_extend_i32_u(dA)
	oy = base.I64_rem_u_s(kK*base.I64_extend_i32_u(dz), q)
	g4 = base.I32_wrap_i64(oy)
	if aI == aJ {
		goto cd
	}
	g5 = aI ^ aJ
	g6 = g4
	eN = kK
ce:
	oz = base.I64_rem_u_s(eN*eN, q)
	aI = g5
	aJ = aJ << 1
	dz = g6
	dA = base.I32_wrap_i64(oz)
	goto cb
b1:
	g2 = aG
	g3 = dx
	eM = base.I64_extend_i32_u(dw)
	goto b3
cd:
	dB = 1
	g7 = dB << (uint(c) % 32)
	g8 = -1073741825
	aK = g8
	aL = dB
	dC = g4
	dD = dB
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aK&aL == 0 {
		goto cg
	}
	kL = base.I64_extend_i32_u(dC)
	oA = base.I64_rem_u_s(kL*base.I64_extend_i32_u(dD), q)
	g9 = base.I32_wrap_i64(oA)
	if aK == aL {
		goto ch
	}
	ha = aK ^ aL
	hb = g9
	eO = kL
ci:
	oB = base.I64_rem_u_s(eO*eO, q)
	aK = ha
	aL = aL << 1
	dC = base.I32_wrap_i64(oB)
	dD = hb
	goto cf
cc:
	g5 = aI
	g6 = dz
	eN = base.I64_extend_i32_u(dA)
	goto ce
ch:
	dE = 1
	m.StepsLeft = a - 1
	Fn541(m, c, g, aA, w, c-dE, g9, g0)
	b = m.M
	a = m.StepsLeft
	dF = g7
	aM = dE
	dG = dE
	aN = g8
cj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aM&aN == 0 {
		goto ck
	}
	kM = base.I64_extend_i32_u(dF)
	cm = base.I64_rem_u_s(kM*base.I64_extend_i32_u(dG), q)
	if aM != aN {
		goto cl
	}
	if c != 0 {
		goto cm
	}
	oG = int64(*(*uint32)(unsafe.Add(b, uint32(aA))))
	oH = base.I64_rem_u_s(cm*oG, q)
	*(*uint32)(unsafe.Add(b, uint32(aA))) = uint32(oH)
cn:
	goto b6
cg:
	ha = aK
	hb = dD
	eO = base.I64_extend_i32_u(dC)
	goto ci
l:
	oI = base.I64_rem_u_s(eP*eP, q)
	dF = base.I32_wrap_i64(oI)
	aM = aM << 1
	dG = hf
	aN = hg
	goto cj
ck:
	hf = dG
	hg = aN
	eP = base.I64_extend_i32_u(dF)
	goto l
cl:
	hf = base.I32_wrap_i64(cm)
	hg = aM ^ aN
	eP = kM
	goto l
cm:
	aO = aA
	hc = g7 & 2147483646
co:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oC = int64(*(*uint32)(unsafe.Add(b, uint32(aO))))
	oD = base.I64_rem_u_s(cm*oC, q)
	*(*uint32)(unsafe.Add(b, uint32(aO))) = uint32(oD)
	hd = aO + 4
	oE = int64(*(*uint32)(unsafe.Add(b, uint32(hd))))
	oF = base.I64_rem_u_s(cm*oE, q)
	*(*uint32)(unsafe.Add(b, uint32(hd))) = uint32(oF)
	he = hc - 2
	if he != 0 {
		aO = aO + 8
		hc = he
		goto co
	}
	goto cn
b9:
	hl = 1
	aR = hl
	aS = N
	dJ = hi
	dK = hl
cp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aR&aS == 0 {
		goto cq
	}
	kO = base.I64_extend_i32_u(dJ)
	oL = base.I64_rem_u_s(kO*base.I64_extend_i32_u(dK), int64(3489660929))
	dL = base.I32_wrap_i64(oL)
	if aR == aS {
		goto cr
	}
	hm = aR ^ aS
	hn = dL
	eR = kO
cs:
	oM = base.I64_rem_u_s(eR*eR, int64(3489660929))
	aR = aR << 1
	aS = hm
	dJ = base.I32_wrap_i64(oM)
	dK = hn
	goto cp
b8:
	hj = aQ
	hk = dH
	eQ = base.I64_extend_i32_u(dI)
	goto ca
cr:
	dM = -805306367
	if e <= 0 {
		goto ct
	}
	kP = base.I64_extend_i32_u(dL)
	oN = base.I64_rem_u_s(kP*kP, base.I64_extend_i32_u(dM))
	m.StepsLeft = a - 1
	Fn541(m, c, h, w, g, e-1, base.I32_wrap_i64(oN), dM)
	b = m.M
	a = m.StepsLeft
	ho = w
cu:
	hp = 1
	hq = hp << (uint(c-hp) % 32)
	bS = c + (e ^ -1)
	hr = int32(uint32(hq) >> (uint(bS) % 32))
	if hr != 0 {
		goto cv
	}
cw:
	aT = g
	hA = dl
	bW = db
cx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	oS = int64(*(*uint32)(unsafe.Add(b, uint32(bW))))
	oT = int64(*(*uint32)(unsafe.Add(b, uint32(aT))))
	kW = 3489660929
	oU = base.I64_rem_u_s(oS*oT, kW)
	*(*uint32)(unsafe.Add(b, uint32(aT))) = uint32(oU)
	hB = 4
	oV = int64(*(*uint32)(unsafe.Add(b, uint32(bW+hB))))
	hC = aT + hB
	oW = int64(*(*uint32)(unsafe.Add(b, uint32(hC))))
	oX = base.I64_rem_u_s(oV*oW, kW)
	*(*uint32)(unsafe.Add(b, uint32(hC))) = uint32(oX)
	hD = 8
	hE = hA - 2
	if hE != 0 {
		aT = aT + hD
		hA = hE
		bW = bW + hD
		goto cx
	}
	hF = 1
	hG = -805306367
	r = base.I64_extend_i32_u(hG)
	aU = 26
	aV = hF
	dN = 17
	dO = hF
cy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aU&aV == 0 {
		goto cz
	}
	kX = base.I64_extend_i32_u(dN)
	oY = base.I64_rem_u_s(kX*base.I64_extend_i32_u(dO), r)
	hH = base.I32_wrap_i64(oY)
	if aU == aV {
		goto cA
	}
	hI = aU ^ aV
	hJ = hH
	eS = kX
cB:
	oZ = base.I64_rem_u_s(eS*eS, r)
	aU = hI
	aV = aV << 1
	dN = base.I32_wrap_i64(oZ)
	dO = hJ
	goto cy
cq:
	hm = aS
	hn = dK
	eR = base.I64_extend_i32_u(dJ)
	goto cs
ct:
	ho = h
	goto cu
cv:
	hs = int32(1) << (uint(bS) % 32)
	ht = 2
	kQ = base.I64_extend_i32_u(dL)
	cn = base.I64_extend_i32_u(dM)
	hu = -805306368
	bT = 0
	kR = 1
cC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kS = kR & 4294967295
	hv = 2
	kT = base.I64_extend_i32_u(hu)
	bU = ho + bT<<1<<(uint(bS)%32)<<(uint(hv)%32)
	hw = hs
	bV = g + bT<<(uint(bS)%32)<<(uint(hv)%32)
cD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kU = int64(*(*uint32)(unsafe.Add(b, uint32(bU))))
	kV = int64(*(*uint32)(unsafe.Add(b, uint32(bU+hs<<(uint(ht)%32)))))
	oO = base.I64_rem_u_s(kU+kV*kT, cn)
	*(*uint32)(unsafe.Add(b, uint32(bV+hq<<(uint(ht)%32)))) = uint32(oO)
	oP = base.I64_rem_u_s(kU+kV*kS, cn)
	*(*uint32)(unsafe.Add(b, uint32(bV))) = uint32(oP)
	hx = 4
	hy = hw - 1
	if hy != 0 {
		bU = bU + hx
		hw = hy
		bV = bV + hx
		goto cD
	}
	oQ = base.I64_rem_u_s(kQ*kS, cn)
	oR = base.I64_rem_u_s(kQ*kT, cn)
	hz = bT + 1
	if hz != hr {
		hu = base.I32_wrap_i64(oR)
		bT = hz
		kR = oQ
		goto cC
	}
	goto cw
cE:
	hX = 1
	a3 = hX
	a4 = 29
	dY = hX
	dZ = 17
cF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a3&a4 == 0 {
		goto cG
	}
	k1 = base.I64_extend_i32_u(dZ)
	pb = base.I64_rem_u_s(k1*base.I64_extend_i32_u(dY), int64(3892314113))
	hY = base.I32_wrap_i64(pb)
	if a3 == a4 {
		goto cH
	}
	hZ = a3 ^ a4
	h0 = hY
	eW = k1
cI:
	pc = base.I64_rem_u_s(eW*eW, int64(3892314113))
	a3 = a3 << 1
	a4 = hZ
	dY = h0
	dZ = base.I32_wrap_i64(pc)
	goto cF
cA:
	dP = 1
	aW = dP << (uint(27-c) % 32)
	aX = dP
	dQ = dP
	dR = hH
cJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aW&aX == 0 {
		goto cK
	}
	kY = base.I64_extend_i32_u(dR)
	o0 = base.I64_rem_u_s(kY*base.I64_extend_i32_u(dQ), r)
	hK = base.I32_wrap_i64(o0)
	if aW == aX {
		goto cL
	}
	hL = aW ^ aX
	hM = hK
	eT = kY
cM:
	o1 = base.I64_rem_u_s(eT*eT, r)
	aW = hL
	aX = aX << 1
	dQ = hM
	dR = base.I32_wrap_i64(o1)
	goto cJ
cz:
	hI = aU
	hJ = dO
	eS = base.I64_extend_i32_u(dN)
	goto cB
cL:
	dS = 1
	hN = dS << (uint(c) % 32)
	hO = -805306369
	aY = hO
	aZ = dS
	dT = hK
	dU = dS
cN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aY&aZ == 0 {
		goto cO
	}
	kZ = base.I64_extend_i32_u(dT)
	o2 = base.I64_rem_u_s(kZ*base.I64_extend_i32_u(dU), r)
	hP = base.I32_wrap_i64(o2)
	if aY == aZ {
		goto cP
	}
	hQ = aY ^ aZ
	hR = hP
	eU = kZ
cQ:
	o3 = base.I64_rem_u_s(eU*eU, r)
	aY = hQ
	aZ = aZ << 1
	dT = base.I32_wrap_i64(o3)
	dU = hR
	goto cN
cK:
	hL = aW
	hM = dQ
	eT = base.I64_extend_i32_u(dR)
	goto cM
cP:
	dV = 1
	m.StepsLeft = a - 1
	Fn541(m, c, g, az, w, c-dV, hP, hG)
	b = m.M
	a = m.StepsLeft
	dW = hN
	a0 = dV
	dX = dV
	a1 = hO
cR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a0&a1 == 0 {
		goto cS
	}
	k0 = base.I64_extend_i32_u(dW)
	co = base.I64_rem_u_s(k0*base.I64_extend_i32_u(dX), r)
	if a0 != a1 {
		goto cT
	}
	if c != 0 {
		goto cU
	}
	o8 = int64(*(*uint32)(unsafe.Add(b, uint32(az))))
	o9 = base.I64_rem_u_s(co*o8, r)
	*(*uint32)(unsafe.Add(b, uint32(az))) = uint32(o9)
cV:
	goto cE
cO:
	hQ = aY
	hR = dU
	eU = base.I64_extend_i32_u(dT)
	goto cQ
m:
	pa = base.I64_rem_u_s(eV*eV, r)
	dW = base.I32_wrap_i64(pa)
	a0 = a0 << 1
	dX = hV
	a1 = hW
	goto cR
cS:
	hV = dX
	hW = a1
	eV = base.I64_extend_i32_u(dW)
	goto m
cT:
	hV = base.I32_wrap_i64(co)
	hW = a0 ^ a1
	eV = k0
	goto m
cU:
	a2 = az
	hS = hN & 2147483646
cW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o4 = int64(*(*uint32)(unsafe.Add(b, uint32(a2))))
	o5 = base.I64_rem_u_s(co*o4, r)
	*(*uint32)(unsafe.Add(b, uint32(a2))) = uint32(o5)
	hT = a2 + 4
	o6 = int64(*(*uint32)(unsafe.Add(b, uint32(hT))))
	o7 = base.I64_rem_u_s(co*o6, r)
	*(*uint32)(unsafe.Add(b, uint32(hT))) = uint32(o7)
	hU = hS - 2
	if hU != 0 {
		a2 = a2 + 8
		hS = hU
		goto cW
	}
	goto cV
cH:
	h1 = 1
	a5 = h1
	a6 = N
	d0 = hY
	d1 = h1
cX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a5&a6 == 0 {
		goto cY
	}
	k2 = base.I64_extend_i32_u(d0)
	pd = base.I64_rem_u_s(k2*base.I64_extend_i32_u(d1), int64(3892314113))
	d2 = base.I32_wrap_i64(pd)
	if a5 == a6 {
		goto cZ
	}
	h2 = a5 ^ a6
	h3 = d2
	eX = k2
c0:
	pe = base.I64_rem_u_s(eX*eX, int64(3892314113))
	a5 = a5 << 1
	a6 = h2
	d0 = base.I32_wrap_i64(pe)
	d1 = h3
	goto cX
cG:
	hZ = a4
	h0 = dY
	eW = base.I64_extend_i32_u(dZ)
	goto cI
cZ:
	d3 = -402653183
	if e <= 0 {
		goto c1
	}
	k3 = base.I64_extend_i32_u(d2)
	pf = base.I64_rem_u_s(k3*k3, base.I64_extend_i32_u(d3))
	m.StepsLeft = a - 1
	Fn541(m, c, h, w, g, e-1, base.I32_wrap_i64(pf), d3)
	b = m.M
	a = m.StepsLeft
	h4 = w
c2:
	h5 = 1
	h6 = h5 << (uint(c-h5) % 32)
	bX = c + (e ^ -1)
	h7 = int32(uint32(h6) >> (uint(bX) % 32))
	if h7 != 0 {
		goto c3
	}
c4:
	a7 = g
	ih = dl
	b1 = di
c5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pk = int64(*(*uint32)(unsafe.Add(b, uint32(b1))))
	pl = int64(*(*uint32)(unsafe.Add(b, uint32(a7))))
	la = 3892314113
	pm = base.I64_rem_u_s(pk*pl, la)
	*(*uint32)(unsafe.Add(b, uint32(a7))) = uint32(pm)
	ii = 4
	pn = int64(*(*uint32)(unsafe.Add(b, uint32(b1+ii))))
	ij = a7 + ii
	po = int64(*(*uint32)(unsafe.Add(b, uint32(ij))))
	pp = base.I64_rem_u_s(pn*po, la)
	*(*uint32)(unsafe.Add(b, uint32(ij))) = uint32(pp)
	ik = 8
	il = ih - 2
	if il != 0 {
		a7 = a7 + ik
		ih = il
		b1 = b1 + ik
		goto c5
	}
	im = 1
	in = -402653183
	s = base.I64_extend_i32_u(in)
	a8 = 29
	a9 = im
	d4 = 17
	d5 = im
c6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a8&a9 == 0 {
		goto c7
	}
	lb = base.I64_extend_i32_u(d4)
	pq = base.I64_rem_u_s(lb*base.I64_extend_i32_u(d5), s)
	io = base.I32_wrap_i64(pq)
	if a8 == a9 {
		goto c8
	}
	ip = a8 ^ a9
	iq = io
	eY = lb
c9:
	pr = base.I64_rem_u_s(eY*eY, s)
	a8 = ip
	a9 = a9 << 1
	d4 = base.I32_wrap_i64(pr)
	d5 = iq
	goto c6
cY:
	h2 = a6
	h3 = d1
	eX = base.I64_extend_i32_u(d0)
	goto c0
c1:
	h4 = h
	goto c2
c3:
	h8 = int32(1) << (uint(bX) % 32)
	h9 = 2
	k4 = base.I64_extend_i32_u(d2)
	cp = base.I64_extend_i32_u(d3)
	ia = -402653184
	bY = 0
	k5 = 1
da:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k6 = k5 & 4294967295
	ib = 2
	k7 = base.I64_extend_i32_u(ia)
	bZ = h4 + bY<<1<<(uint(bX)%32)<<(uint(ib)%32)
	ic = h8
	b0 = g + bY<<(uint(bX)%32)<<(uint(ib)%32)
db:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k8 = int64(*(*uint32)(unsafe.Add(b, uint32(bZ))))
	k9 = int64(*(*uint32)(unsafe.Add(b, uint32(bZ+h8<<(uint(h9)%32)))))
	pg = base.I64_rem_u_s(k8+k9*k7, cp)
	*(*uint32)(unsafe.Add(b, uint32(b0+h6<<(uint(h9)%32)))) = uint32(pg)
	ph = base.I64_rem_u_s(k8+k9*k6, cp)
	*(*uint32)(unsafe.Add(b, uint32(b0))) = uint32(ph)
	id = 4
	ie = ic - 1
	if ie != 0 {
		bZ = bZ + id
		ic = ie
		b0 = b0 + id
		goto db
	}
	pi = base.I64_rem_u_s(k4*k6, cp)
	pj = base.I64_rem_u_s(k4*k7, cp)
	ig = bY + 1
	if ig != h7 {
		ia = base.I32_wrap_i64(pj)
		bY = ig
		k5 = pi
		goto da
	}
	goto c4
dc:
	O = dm
	ef = az
	eg = aA
	eh = ay
	iE = L
dd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lf = int64(*(*uint32)(unsafe.Add(b, uint32(ef))))
	cr = 3892314113
	pD = base.I64_rem_u_s(lf*1297437912, cr)
	e2 = int64(*(*uint32)(unsafe.Add(b, uint32(eg))))
	pE = base.I64_rem_u_s(e2*3113851359, cr)
	pF = int64(*(*uint32)(unsafe.Add(b, uint32(eh))))
	pG = base.I64_rem_u_s(pF*3373338954, cr)
	lg = lf*13 + e2*3489660916
	cs = 3489660929
	lh = base.I64_div_u_s(lg, cs)
	pH = base.I64_rem_u_s(pD+pE+pG+lh, cr)
	iF = base.I32_wrap_i64(pH)
	iG = 1000000000
	iH = base.I32_div_u_s(iF, iG)
	li = lg - lh*cs + base.I64_extend_i32_u(iF-iH*iG)*cs
	y = 1000000000
	lj = base.I64_div_u_s(li, y)
	e3 = 3221225473
	lk = (li-lj*y)*e3 + e2
	ll = base.I64_div_u_s(lk, y)
	lm = base.I64_extend_i32_u(iH)*cs + lj
	ln = base.I64_div_u_s(lm, y)
	lo = ll + (lm-ln*y)*e3
	lp = base.I64_div_u_s(lo, y)
	lq = lo - lp*y
	lr = lk - ll*y
	if lr != 0 {
		goto de
	}
df:
	iI = base.I32_wrap_i64(lp + ln*e3)
	if lq != 0 {
		goto dg
	}
dh:
	if iI != 0 {
		goto di
	}
dj:
	b2 = 4
	iL = iE - 1
	if iL != 0 {
		O = O + b2
		ef = ef + b2
		eg = eg + b2
		eh = eh + b2
		iE = iL
		goto dd
	}
	iM = bN + 1
	if uint32(iM) < uint32(gz) {
		dm = dm + (L<<(uint(E)%32) - ai<<(uint(E)%32))
		bN = iM
		goto bD
	}
	goto bQ
c8:
	d6 = 1
	ba = d6 << (uint(27-c) % 32)
	bb = d6
	d7 = d6
	d8 = io
dk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ba&bb == 0 {
		goto dl
	}
	lc = base.I64_extend_i32_u(d8)
	ps = base.I64_rem_u_s(lc*base.I64_extend_i32_u(d7), s)
	ir = base.I32_wrap_i64(ps)
	if ba == bb {
		goto dm
	}
	is = ba ^ bb
	it = ir
	eZ = lc
dn:
	pt = base.I64_rem_u_s(eZ*eZ, s)
	ba = is
	bb = bb << 1
	d7 = it
	d8 = base.I32_wrap_i64(pt)
	goto dk
c7:
	ip = a8
	iq = d5
	eY = base.I64_extend_i32_u(d4)
	goto c9
dm:
	d9 = 1
	iu = d9 << (uint(c) % 32)
	iv = -402653185
	bc = iv
	bd = d9
	ea = ir
	eb = d9
do:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bc&bd == 0 {
		goto dp
	}
	ld = base.I64_extend_i32_u(ea)
	pu = base.I64_rem_u_s(ld*base.I64_extend_i32_u(eb), s)
	iw = base.I32_wrap_i64(pu)
	if bc == bd {
		goto dq
	}
	ix = bc ^ bd
	iy = iw
	e0 = ld
dr:
	pv = base.I64_rem_u_s(e0*e0, s)
	bc = ix
	bd = bd << 1
	ea = base.I32_wrap_i64(pv)
	eb = iy
	goto do
dl:
	is = ba
	it = d7
	eZ = base.I64_extend_i32_u(d8)
	goto dn
dq:
	ec = 1
	m.StepsLeft = a - 1
	Fn541(m, c, g, ay, w, c-ec, iw, in)
	b = m.M
	a = m.StepsLeft
	ed = iu
	be = ec
	ee = ec
	bf = iv
ds:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if be&bf == 0 {
		goto dt
	}
	le = base.I64_extend_i32_u(ed)
	cq = base.I64_rem_u_s(le*base.I64_extend_i32_u(ee), s)
	if be != bf {
		goto du
	}
	if c != 0 {
		goto dv
	}
	pA = int64(*(*uint32)(unsafe.Add(b, uint32(ay))))
	pB = base.I64_rem_u_s(cq*pA, s)
	*(*uint32)(unsafe.Add(b, uint32(ay))) = uint32(pB)
dw:
	goto dc
dp:
	ix = bc
	iy = eb
	e0 = base.I64_extend_i32_u(ea)
	goto dr
n:
	pC = base.I64_rem_u_s(e1*e1, s)
	ed = base.I32_wrap_i64(pC)
	be = be << 1
	ee = iC
	bf = iD
	goto ds
dt:
	iC = ee
	iD = bf
	e1 = base.I64_extend_i32_u(ed)
	goto n
du:
	iC = base.I32_wrap_i64(cq)
	iD = be ^ bf
	e1 = le
	goto n
dv:
	bg = ay
	iz = iu & 2147483646
dx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pw = int64(*(*uint32)(unsafe.Add(b, uint32(bg))))
	px = base.I64_rem_u_s(cq*pw, s)
	*(*uint32)(unsafe.Add(b, uint32(bg))) = uint32(px)
	iA = bg + 4
	py = int64(*(*uint32)(unsafe.Add(b, uint32(iA))))
	pz = base.I64_rem_u_s(cq*py, s)
	*(*uint32)(unsafe.Add(b, uint32(iA))) = uint32(pz)
	iB = iz - 2
	if iB != 0 {
		bg = bg + 8
		iz = iB
		goto dx
	}
	goto dw
de:
	mV = *(*int32)(unsafe.Add(b, uint32(O)))
	*(*int32)(unsafe.Add(b, uint32(O))) = mV + base.I32_wrap_i64(lr)
	goto df
dg:
	iJ = O - 4
	mW = *(*int32)(unsafe.Add(b, uint32(iJ)))
	*(*int32)(unsafe.Add(b, uint32(iJ))) = mW + base.I32_wrap_i64(lq)
	goto dh
di:
	iK = O - 8
	mX = *(*int32)(unsafe.Add(b, uint32(iK)))
	*(*int32)(unsafe.Add(b, uint32(iK))) = mX + iI
	goto dj
aM:
	mZ = *(*int32)(unsafe.Add(b, _consts[22]))
	ej = mZ
	goto aN
aO:
	m.StepsLeft = a - 1
	Fn3887(m, ej, 16881793, 0)
	b = m.M
	a = m.StepsLeft
	iQ = 1
	m1 = m.G1
	if m1 == iQ {
		i6 = iN
		i7 = ej
		i8 = iO
		i9 = ei
		ja = iP
		jb = iQ
		goto k
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	ek = 0
	b3 = Q - 1
	if b3 < ek {
		goto o
	}
	if b3 != 0 {
		goto dy
	}
	i1 = ek
	i2 = b3
dz:
	i3 = J + i2<<2
	m6 = *(*int32)(unsafe.Add(b, uint32(i3)))
	m7 = base.I32_rem_u_s(i1+m6, int32(1000000000))
	*(*int32)(unsafe.Add(b, uint32(i3))) = m7
o:
	m8 = m.G0
	em = m8 - 16
	m.G0 = em
	if P == 0 {
		goto g
	}
	m9 = *(*int32)(unsafe.Add(b, _consts[23]))
	if m9 != 0 {
		goto dA
	}
	m.StepsLeft = a - 1
	Fn9752(m, P)
	b = m.M
	a = m.StepsLeft
g:
	m.G0 = em + 16
	goto j
dy:
	bh = J + Q<<2 - 8
	iR = ek
	iS = b3
	iT = Q & -2
dB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iU = bh + 4
	m4 = *(*int32)(unsafe.Add(b, uint32(iU)))
	iV = iR + m4
	b4 = 1000000000
	iW = base.I32_div_u_s(iV, b4)
	*(*int32)(unsafe.Add(b, uint32(iU))) = iV - iW*b4
	m5 = *(*int32)(unsafe.Add(b, uint32(bh)))
	iX = iW + m5
	el = base.I32_div_u_s(iX, b4)
	*(*int32)(unsafe.Add(b, uint32(bh))) = iX - el*b4
	iY = 2
	iZ = iS - iY
	i0 = iT - iY
	if i0 != 0 {
		bh = bh - 8
		iR = el
		iS = iZ
		iT = i0
		goto dB
	}
	if Q&1 == 0 {
		goto o
	}
	i1 = el
	i2 = iZ
	goto dz
dA:
	i4 = *(*int32)(unsafe.Add(b, _consts[24]))
	if i4 == 0 {
		goto dC
	}
	bi = i4
dD:
	if bi == 0 {
		b5 = bi
		goto c
	}
	nb = *(*int32)(unsafe.Add(b, _consts[25]))
	if nb != 0 {
		b5 = bi
		goto c
	}
	nc = *(*int32)(unsafe.Add(b, uint32(bi+328)))
	m.StepsLeft = a - 1
	Fn4431(m, nc, P)
	b = m.M
	a = m.StepsLeft
	goto g
c:
	m.StepsLeft = a - 1
	nd = Fn4342(m, b5)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4431(m, nd, P)
	b = m.M
	a = m.StepsLeft
	goto g
dC:
	en = *(*int32)(unsafe.Add(b, _consts[7]))
	*(*int32)(unsafe.Add(b, uint32(em)+12)) = en
	eo = 0
	if en == eo {
		b5 = eo
		goto c
	}
	i5 = *(*int32)(unsafe.Add(b, uint32(en+28)))
	if i5 == 0 {
		b5 = eo
		goto c
	}
	na = *(*int32)(unsafe.Add(b, uint32(i5+12)))
	bi = na
	goto dD
V:
	jc = *(*int32)(unsafe.Add(b, uint32(v)+4))
	jd = *(*int32)(unsafe.Add(b, uint32(u)+4))
	jR = jc
	jS = jd
	jT = af
	jU = v
	jV = I
	jW = ag
	eA = jc + jd
	jX = t
	jY = ah
	goto Z
X:
	ep = ae + I
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = ep
	jh = d + 16
	ji = ep << 2
	if ji != 0 {
		goto dE
	}
dF:
	nq = *(*int32)(unsafe.Add(b, uint32(u)+4))
	b6 = 1
	jj = nq - b6
	jk = 4
	b7 = int32(uint32(jj) >> (uint(jk) % 32))
	nr = *(*int32)(unsafe.Add(b, uint32(v)+4))
	jl = nr - b6
	eq = int32(uint32(jl) >> (uint(jk) % 32))
	jm = 6
	er = 16
	jn = 15
	jo = u + b7<<(uint(jm)%32)
	F = eq
	es = (b7+eq)<<(uint(jm)%32) + d + 12
dG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F != eq {
		goto dH
	}
	b8 = jl&jn + b6
dI:
	R = b7
	et = es
	eu = jo
dJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R != b7 {
		goto dK
	}
	S = jj&jn + b6
dL:
	jp = b8 + S
	jq = jp << 3
	jr = jq - 8
	if jr != 0 {
		goto dM
	}
dN:
	js = S & 30
	ev = D
	b9 = 0
dO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e4 = int64(*(*uint32)(unsafe.Add(b, uint32(v+er+F<<6+b9<<2))))
	jt = 0
	if S != 1 {
		goto dP
	}
	ex = jt
dQ:
	jy = 3
	jz = D + b9<<(uint(jy)%32) + ex<<(uint(jy)%32)
	pM = *(*int64)(unsafe.Add(b, uint32(jz)))
	pN = int64(*(*uint32)(unsafe.Add(b, uint32(u+er+R<<6+ex<<2))))
	*(*int64)(unsafe.Add(b, uint32(jz))) = pM + e4*pN
dR:
	jA = ev + 8
	jB = b9 + 1
	if b8 != jB {
		ev = jA
		b9 = jB
		goto dO
	}
	jC = (R + F) << 6
	ey = D - er + jq
	cb = et + jp<<2
	jD = S + (b8 - 1)
	ls = 0
dS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pO = *(*int64)(unsafe.Add(b, uint32(ey)))
	pP = int64(*(*uint32)(unsafe.Add(b, uint32(cb))))
	lt = pO + (ls + pP)
	lu = 1000000000
	e5 = base.I64_div_u_s(lt, lu)
	pQ = lt - e5*lu
	*(*uint32)(unsafe.Add(b, uint32(cb))) = uint32(pQ)
	ez = jD - 1
	if 0 < ez {
		ey = ey - 8
		cb = cb - 4
		jD = ez
		ls = e5
		goto dS
	}
	jE = jh + jC
	ns = *(*int32)(unsafe.Add(b, uint32(jE)))
	jF = ns + base.I32_wrap_i64(e5)
	*(*int32)(unsafe.Add(b, uint32(jE))) = jF
	jG = -64
	jH = eu + jG
	if 0 < R {
		R = R - 1
		et = et + jG
		eu = jH
		goto dJ
	}
	nt = base.B2i32(0 < F)
	if 0 < F {
		F = F - 1
		es = es + -64
		goto dG
	}
	jI = jF
	jJ = nt
	jK = jA
	jL = ez
	jM = jC
	jN = jH
	jO = ep
	jP = js
	jQ = jo
	goto Y
dE:
	base.MemoryFill(m, jh, int32(0), ji)
	goto dF
dH:
	b8 = 16
	goto dI
dK:
	S = 16
	goto dL
dM:
	base.MemoryFill(m, D, int32(0), jr)
	goto dN
dP:
	ca = eu
	bj = ev
	ju = jt
dT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	pI = *(*int64)(unsafe.Add(b, uint32(bj)))
	jv = 16
	pJ = int64(*(*uint32)(unsafe.Add(b, uint32(ca+jv))))
	*(*int64)(unsafe.Add(b, uint32(bj))) = pI + e4*pJ
	jw = 8
	jx = bj + jw
	pK = *(*int64)(unsafe.Add(b, uint32(jx)))
	pL = int64(*(*uint32)(unsafe.Add(b, uint32(ca+20))))
	*(*int64)(unsafe.Add(b, uint32(jx))) = pK + e4*pL
	ew = ju + 2
	if js != ew {
		ca = ca + jw
		bj = bj + jv
		ju = ew
		goto dT
	}
	if S&1 == 0 {
		goto dR
	}
	ex = ew
	goto dQ
aa:
	jZ = int32(*(*uint16)(unsafe.Add(b, uint32(d)+12)))
	eB = base.B2i32(3 < uint32(jZ))
	bk = jZ
	goto ab
ac:
	if base.B2i32(eB == 0)&base.B2i32(bk != 2) != 0 {
		goto h
	}
	switch bk - 65533 {
	case 0, 2:
		goto h
	default:
	}
	eC = base.I32_extend16_s(bk)
	cc = d + 16
	goto ad
ae:
	cd = eA
dU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cd == 0 {
		j5 = eC
		goto aj
	}
	ce = cd - 1
	nx = *(*int32)(unsafe.Add(b, uint32(cc+ce<<2)))
	if nx == 0 {
		cd = ce
		goto dU
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = cd
	j0 = d + 12
	j1 = 1
dV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cf = j1 - 1
	eD = j0 + 4
	ny = *(*int32)(unsafe.Add(b, uint32(eD)))
	if ny == 0 {
		j0 = eD
		j1 = cf
		goto dV
	}
	if cf == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = cf + ce + 1
	cg = eD
	ch = cf
	j2 = ce
	goto af
ag:
	m.StepsLeft = a - 1
	nA = Fn525(m, d, ch)
	b = m.M
	a = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		T = cg
		U = ch
		V = jT
		W = cc
		X = jV
		Y = jW
		Z = j2
		aa = jX
		ab = jY
		ac = 5
		goto b
	}
	j3 = nA
	goto ah
ai:
	if j3 == 0 {
		goto a
	}
	nD = *(*int32)(unsafe.Add(b, uint32(d)+4))
	j4 = nD << 2
	if j4 == 0 {
		goto a
	}
	base.MemoryCopy(m, cc, cg, j4)
	goto a
ak:
	*(*int64)(unsafe.Add(b, uint32(d)+4)) = 1
	j6 = 0
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = j6
	if j5 <= j6 {
		goto dW
	}
	j7 = 1
dX:
	*(*uint16)(unsafe.Add(b, uint32(d)+12)) = uint16(j7)
	goto a
dW:
	j7 = -1
	goto dX
al:
	*(*int64)(unsafe.Add(b, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 0
	goto a
am:
	m.G0 = D + 256
	goto an
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, j7, j8, j9, ka, kb, ab, kc, kd, ke, kf, kg, kh, ki, kj, f int32
	var S, r, fK, O, fL, P, v, kk, kl, km, kn, ko, kp, kq, g, kr int32
	var ks, dm, Q, c, kt, ku, bP, kv, fM, kw, kx, y, ky, fN, fO, kz int32
	var kA, fP, dn, kB, kC, bQ, kD, kE, fQ, kF, G, kG, fR, kH, kI, fS int32
	var do, kJ, kK, bR, kL, kM, kN, H, kO, fT, kP, kQ, fU, dp, kR, kS int32
	var bS, kT, kU, kV, I, kW, fV, kX, kY, fW, fX, kZ, fY, bT, bU, k0 int32
	var fZ, k1, bV, k2, k3, k4, k5, k6, dq, k7, k8, k9, bW, dr, f0, la int32
	var lb, lc, ld, le, lf, lg, f1, lh, li, ds, lj, f2, f3, lk, ll, f4 int32
	var lm, ln, lo, lp, lq, lr, ls, dt, lt, lu, lv, f5, lw, f6, aU, lx int32
	var ly, bX, lz, lA, lB, x, lC, f7, lD, f8, lE, f9, du, dv, lF, lG int32
	var lH, dw, lI, au, ga, av, dx, dy, lJ, lK, bY, lL, lM, lN, J, lO int32
	var gb, lP, lQ, af, gc, aw, dz, dA, lR, lS, bZ, lT, lU, lV, z, lW int32
	var gd, lX, lY, lZ, d, e, s, ge, gf, l3, gg, l4, gh, A, ac, ag int32
	var l5, l6, gi, b0, ah, l7, gj, l8, dB, dC, dD, l9, ma, aV, b1, aW int32
	var gk, mb, dE, gl, mc, gm, gn, md, b2, gp, me, gq, dF, dG, mf, dH int32
	var mg, gr, gs, dI, gt, gu, dJ, b3, mh, gv, gw, mi, gx, dK, mj, gy int32
	var mk, dL, dM, ml, aX, b4, mm, ai, mn, mo, ax, mp, ay, mq, mr, ms int32
	var mt, mu, dN, mv, mw, mx, aY, gz, gA, my, mz, mA, mB, mC, mD, mE int32
	var gB, mF, mG, gC, gD, gE, gF, gG, aj, b5, dO, gH, gI, mH, dP, mI int32
	var dQ, mJ, gJ, dR, mK, gK, mL, mM, gL, gM, mN, mO, mP, mQ, mR, mS int32
	var mT, dS, mU, mV, mW, gN, mX, b6, mY, gO, mZ, dT, m0, m1, m2, m3 int32
	var m4, gP, m5, m6, az, gQ, m7, m8, m9, na, nb, nc, nd, gR, ne, nf int32
	var gS, ng, nh, aA, dU, ni, gT, nj, nk, nl, gU, nm, nn, gV, gW, no int32
	var np, nq, nr, ns, nt, nu, gX, nv, nw, nx, gY, ny, dV, nz, gZ, b7 int32
	var b8, nA, b9, g0, g1, nB, g2, g3, dW, dX, nC, g4, nD, nE, nF, nG int32
	var nH, ca, nI, nJ, nK, nL, aZ, dY, a0, g5, nM, nN, nO, nP, nQ, nR int32
	var nS, g6, nT, nU, cb, nV, g7, nW, nX, U, nY, g8, nZ, n0, n1, n2 int32
	var n3, n4, n5, n6, cc, n7, n8, n9, g9, oa, dZ, ob, a1, cd, oc, ha int32
	var d0, d1, hb, hc, hd, d2, ce, d3, cf, he, od, d4, oe, of, a2, cg int32
	var a3, hf, og, d5, hg, oh, hh, hi, hj, oi, ch, hk, oj, hl, d6, ok int32
	var a4, ci, cj, ol, ck, hm, hn, om, ho, hp, d7, d8, on, hq, oo, op int32
	var oq, or, os, cl, ot, ou, ov, ow, a5, d9, a6, hr, ox, oy, oz, oA int32
	var oB, oC, oD, hs, oE, oF, cm, oG, ht, oH, oI, V, oJ, hu, oK, oL int32
	var oM, oN, oO, oP, oQ, oR, cn, oS, oT, oU, hv, oV, ea, oW, ak, hw int32
	var oX, hx, hy, T, W, K, oY, oZ, eb, co, o0, o1, o2, o3, o4, o5 int32
	var al, o6, o7, o8, o9, pa, pb, pc, am, hz, hA, X, hB, hC, ec, pd int32
	var pe, pf, pg, ph, pi, pj, ed, pk, hD, ee, aB, pl, pm, ef, pn, hE int32
	var cp, cq, Y, po, hF, pp, hG, cr, pq, pr, ps, pt, pu, a7, pv, pw int32
	var px, py, pz, a8, cs, a9, hH, eg, pA, pB, pC, pD, pE, pF, pG, ct int32
	var pH, pI, eh, ba, pJ, hI, pK, pL, cu, pM, pN, pO, bb, cv, pP, hJ int32
	var pQ, pR, hK, pS, ei, pT, ej, pU, pV, hL, pW, pX, pY, pZ, p0, ek int32
	var el, em, en, p1, p2, p3, p4, p5, p6, bc, p7, p8, p9, qa, hM, qb int32
	var qc, hN, eo, qd, qe, hO, hP, hQ, hR, an, bd, hS, ep, hT, qf, qg int32
	var eq, cw, qh, hU, cx, qi, qj, hV, qk, er, ql, qm, hW, es, et, qn int32
	var eu, cy, qo, hX, be, qp, hY, hZ, h0, h1, h2, h3, qq, qr, qs, qt int32
	var qu, qv, ao, qw, qx, qy, ev, qz, cz, qA, h4, qB, h5, h6, aC, L int32
	var w, qC, qD, qE, h7, qF, cA, ew, h8, qG, bf, bg, qH, ex, qI, qJ int32
	var qK, qL, qM, h9, qN, qO, aD, ia, qP, qQ, qR, qS, qT, qU, qV, ib int32
	var qW, qX, ic, qY, qZ, aE, ey, q0, id, q1, q2, q3, ie, ez, q4, q5 int32
	var q6, q7, q8, bh, q9, ra, rb, rc, rd, bi, cB, bj, ig, eA, re, rf int32
	var rg, rh, ri, rj, rk, cC, rl, rm, eB, bk, rn, ih, ro, rp, cD, rq int32
	var rr, rs, bl, cE, rt, ii, ru, rv, ij, rw, eC, rx, eD, ry, rz, ik int32
	var rA, rB, rC, rD, rE, eE, eF, eG, eH, rF, rG, rH, rI, rJ, rK, bm int32
	var rL, rM, rN, rO, rP, il, im, rQ, rR, rS, rT, rU, rV, rW, in, rX int32
	var rY, rZ, io, r0, eI, r1, ip, iq, eJ, cF, r2, cG, r3, r4, r5, r6 int32
	var r7, bn, r8, r9, sa, sb, sc, bo, cH, bp, ir, eK, sd, se, sf, sg int32
	var sh, si, sj, cI, sk, sl, eL, bq, sm, is, sn, so, cJ, sp, sq, sr int32
	var br, cK, ss, it, st, su, iu, sv, eM, sw, eN, sx, sy, iv, sz, sA int32
	var sB, sC, sD, eO, eP, eQ, eR, sE, sF, sG, sH, sI, sJ, bs, sK, sL int32
	var sM, sN, sO, aF, iw, eS, bt, sP, ap, sQ, aG, sR, sS, sT, sU, sV int32
	var eT, sW, sX, sY, bu, ix, iy, sZ, s0, s1, s2, s3, s4, s5, iz, s6 int32
	var s7, iA, iB, iC, iD, iE, aq, cL, eU, iF, iG, s8, eV, s9, eW, ta int32
	var iH, eX, tb, iI, tc, td, iJ, iK, te, tf, tg, th, ti, tj, tk, eY int32
	var tl, tm, tn, iL, to, cM, tp, iM, tq, eZ, tr, ts, tt, tu, tv, iN int32
	var tw, tx, aH, iO, ty, tz, tA, tB, tC, tD, tE, iP, tF, tG, iQ, tH int32
	var tI, aI, e0, tJ, iR, tK, tL, tM, iS, tN, tO, iT, iU, tP, tQ, tR int32
	var tS, tT, tU, tV, iV, tW, tX, tY, iW, tZ, cN, t0, iX, t1, iY, t2 int32
	var t3, t4, t5, t6, cO, t7, t8, t9, ua, bv, e1, bw, iZ, ub, uc, ud int32
	var ue, uf, ug, uh, i0, ui, uj, cP, uk, i1, ul, um, Z, un, i2, uo int32
	var up, uq, ur, us, ut, uu, uv, cQ, uw, ux, uy, i3, uz, bx, uA, i4 int32
	var uB, e2, i5, cR, cS, uC, uD, by, uE, uF, uG, cT, uH, cU, uI, uJ int32
	var uK, uL, uM, aJ, uN, uO, uP, uQ, uR, uS, R, cV, e3, i6, i7, e4 int32
	var uT, uU, uV, uW, uX, uY, uZ, e5, u0, u1, i8, cW, bz, u2, u3, i9 int32
	var u4, u5, u6, ja, u7, u8, aK, e6, bA, u9, jb, e7, va, vb, jc, vc int32
	var e8, vd, ve, jd, e9, je, vf, vg, jf, jg, jh, ji, vh, vi, vj, vk int32
	var vl, vm, aL, vn, vo, vp, vq, vr, vs, jj, fa, cX, vt, jk, vu, vv int32
	var vw, vx, vy, cY, vz, vA, vB, vC, bB, fb, bC, jl, vD, vE, vF, vG int32
	var vH, vI, vJ, jm, vK, vL, cZ, vM, jn, vN, vO, aa, vP, jo, vQ, vR int32
	var vS, vT, vU, vV, vW, vX, c0, vY, vZ, v0, jp, v1, bD, v2, jq, v3 int32
	var ad, ar, as, at, v4, jr, v5, v6, v7, v8, v9, c1, wa, wb, wc, wd int32
	var js, bE, bF, fc, we, wf, wg, wh, wi, wj, wk, jt, wl, wm, c2, wn int32
	var ju, wo, wp, N, wq, jv, wr, ws, wt, wu, wv, ww, wx, wy, c3, wz int32
	var wA, wB, jw, wC, fd, wD, aM, c4, aN, jx, fe, ff, c5, fg, fh, wE int32
	var wF, c6, wG, wH, wI, B, wJ, jy, wK, wL, aO, c7, aP, jz, fi, fj int32
	var c8, fk, fl, wM, wN, c9, wO, wP, wQ, C, wR, jA, wS, wT, aQ, da int32
	var aR, jB, fm, fn, db, fo, fp, wU, wV, dc, wW, wX, wY, D, wZ, jC int32
	var w0, w1, aS, dd, aT, jD, fq, fr, de, fs, ft, w2, w3, df, w4, w5 int32
	var w6, E, w7, jE, w8, w9, fu, bG, jF, fv, jG, jH, bH, jI, jJ, xa int32
	var dg, xb, fw, bI, xc, fx, jK, xd, xe, fy, jL, xf, xg, fz, jM, xh int32
	var xi, jN, dh, xj, fA, jO, xk, fB, xl, xm, xn, xo, xp, bJ, xq, xr int32
	var xs, xt, xu, bK, di, bL, jP, fC, xv, xw, xx, xy, xz, xA, xB, dj int32
	var xC, xD, fD, bM, xE, jQ, xF, xG, dk, xH, xI, xJ, bN, dl, xK, jR int32
	var xL, xM, jS, xN, fE, xO, fF, xP, xQ, jT, xR, xS, xT, xU, xV, fG int32
	var fH, fI, fJ, xW, xX, xY, xZ, x0, x1, bO, x2, x3, x4, x5, x6, jU int32
	var t, u, x7, h, i, j, k, l, n, o, p, q, x8, x9, ya, yb int32
	var yc, yd, ae, ye, yf, yg int32
	var jV, yh, yi, jW, yj, yk, jX, yl, ym, jY, yn, yo, jZ, yp, yq, j0 int64
	var yr, ys, j1, yt, yu, yv, yw, yx, yy, yz, yA, yB, yC, j2, yD, yE int64
	var j3, yF, yG, j4, yH, yI, j5, yJ, yK, j6, yL, yM int64
	_, _, _, _ = pW, rA, sz, xR
	F = 0
	j7 = m.G1
	if j7 == 2 {
		goto S
	}
	f = l0
	S = l1
	r = l2
	fK = F
	O = F
	fL = F
	P = F
	v = F
T:
	kk = m.G1
	if kk == 2 {
		goto U
	}
	g = F
V:
	kr = m.G1
	if kr == 0 {
		goto W
	}
	Q = fK
	c = fL
X:
	kt = m.G1
	if kt == 0 {
		goto Y
	}
	bP = S
Z:
	kv = m.G1
	fM = 0
	if base.B2i32(kv == fM)|base.B2i32(g == fM) != 0 {
		goto aa
	}
	y = Q
ab:
	ky = m.G1
	if ky == 0 {
		goto ac
	}
	fP = bP
	dn = y
ad:
	kB = m.G1
	if kB == 0 {
		goto ae
	}
	bQ = fP
af:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(g == 1) != 0 {
		goto ag
	}
	G = dn
ah:
	kG = m.G1
	if kG == 0 {
		goto ai
	}
	fS = bQ
	do = G
aj:
	kJ = m.G1
	if kJ == 0 {
		goto ak
	}
	bR = fS
al:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(g == 2) != 0 {
		goto am
	}
	H = do
an:
	kO = m.G1
	if kO == 0 {
		goto ao
	}
	fU = bR
	dp = H
ap:
	kR = m.G1
	if kR == 0 {
		goto aq
	}
	bS = fU
ar:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(g == 3) != 0 {
		goto as
	}
	I = dp
at:
	kW = m.G1
	if kW == 0 {
		goto au
	}
	fW = bS
	fX = I
av:
	kZ = m.G1
	if kZ == 0 {
		goto aw
	}
	bT = fW
	bU = fX
ax:
	k0 = m.G1
	if bU != 0 {
		goto ay
	}
	fZ = 1
az:
	if fZ != 0 {
		goto aA
	}
	aU = bT
aB:
	lx = m.G1
	if lx == 0 {
		goto aC
	}
	bX = bU
aD:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(g == 5) != 0 {
		goto aE
	}
	x = bX
aF:
	lC = m.G1
	if lC == 0 {
		goto aG
	}
	du = r
	dv = O
aH:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(g == 6) != 0 {
		goto aI
	}
	dw = f
aJ:
	lI = m.G1
	if lI == 0 {
		goto aK
	}
	au = dw
	ga = aU
	av = du
	dx = x
	dy = dv
aL:
	lJ = m.G1
	if lJ == 0 {
		goto aM
	}
	bY = ga
aN:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(g == 7) != 0 {
		goto aO
	}
	J = dx
aP:
	lO = m.G1
	if lO == 0 {
		goto aQ
	}
	af = au
	gc = bY
	aw = av
	dz = J
	dA = dy
aR:
	lR = m.G1
	if lR == 0 {
		goto aS
	}
	bZ = gc
aT:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(g == 8) != 0 {
		goto aU
	}
	z = dz
aV:
	lW = m.G1
	if lW == 0 {
		goto aW
	}
	d = af
	e = bZ
	s = aw
	ge = z
	gf = dA
aX:
	l3 = m.G1
	if l3 == 0 {
		goto aY
	}
	A = ge
	ac = gf
	ag = P
aZ:
	l5 = m.G1
	if l5 == 0 {
		goto a0
	}
	b0 = ac
	ah = ag
a1:
	l7 = m.G1
	if l7 == 0 {
		goto a2
	}
	ai = b0
a3:
	mn = m.G1
	if mn == 0 {
		goto a4
	}
	ax = A
a5:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(g == 9) != 0 {
		goto a6
	}
	b6 = ai
a7:
	mY = m.G1
	if b6 != 0 {
		goto a8
	}
	gO = 1
a9:
	if gO == 0 {
		t = ax
		u = c
		goto b
	}
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(g == 10) != 0 {
		goto ba
	}
	dV = b6
bb:
	nz = m.G1
	if dV != 0 {
		goto bc
	}
	gZ = 1
bd:
	if gZ == 0 {
		t = ax
		u = c
		goto b
	}
	b7 = ax
	b8 = dV
h:
	nA = m.G1
	if nA == 0 {
		goto be
	}
	dW = b7
	dX = b8
bf:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(g == 11) != 0 {
		goto bg
	}
	dZ = dW
bh:
	ob = m.G1
	if ob == 0 {
		t = dZ
		u = c
		goto b
	}
	a1 = dZ
	cd = dX
i:
	oc = m.G1
	if oc == 0 {
		goto bi
	}
	cj = cd
bj:
	ol = m.G1
	if ol == 0 {
		goto bk
	}
	d7 = a1
	d8 = cj
bl:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(g == 12) != 0 {
		goto bm
	}
	ea = d7
bn:
	oW = m.G1
	if oW == 0 {
		t = ea
		u = c
		goto b
	}
	ak = ea
	hw = d8
bo:
	oX = m.G1
	if oX == 0 {
		goto bp
	}
	T = hw
	W = ah
	K = v
bq:
	oY = m.G1
	if oY == 0 {
		goto br
	}
	co = ak
bs:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(g == 13) != 0 {
		goto bt
	}
	cz = co
bu:
	qA = m.G1
	if qA == 0 {
		goto bv
	}
	h5 = T
	h6 = W
bw:
	aC = cz
	L = h5
	w = h6
c:
	qC = m.G1
	if qC == 0 {
		goto bx
	}
	bf = aC
	bg = L
by:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(g == 14) != 0 {
		goto bz
	}
	eI = e
bA:
	r1 = m.G1
	if r1 == 0 {
		goto bB
	}
	eJ = eI
	cF = bf
bC:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(g == 15) != 0 {
		goto bD
	}
bE:
	sO = m.G1
	if sO == 0 {
		t = cF
		u = c
		goto b
	}
	aF = eJ
	iw = cF
	eS = bg
	bt = w
bF:
	sP = m.G1
	if sP != 0 {
		goto bG
	}
	ap = 0
bH:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(g == 16) != 0 {
		goto bI
	}
	cM = eS
bJ:
	tp = m.G1
	if cM != 0 {
		goto bK
	}
	iM = 1
bL:
	if iM == 0 {
		t = ap
		u = c
		goto b
	}
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(g == 17) != 0 {
		goto bM
	}
	cN = cM
bN:
	t0 = m.G1
	if cN != 0 {
		goto bO
	}
	iX = 1
bP:
	if iX == 0 {
		t = ap
		u = c
		goto b
	}
	t1 = m.G1
	if base.B2i32(t1 == 0)|base.B2i32(g == 18) != 0 {
		goto bQ
	}
	bx = ap
bR:
	uA = m.G1
	if uA == 0 {
		goto bS
	}
	e2 = aF
	i5 = bx
	cR = cN
	cS = bt
bT:
	uC = m.G1
	if uC == 0 {
		goto bU
	}
	by = i5
bV:
	uE = m.G1
	if uE == 0 {
		goto bW
	}
	cT = e2
bX:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(g == 19) != 0 {
		goto bY
	}
bZ:
	vr = m.G1
	if vr == 0 {
		goto b0
	}
	jj = by
b1:
	fa = cT
	cX = jj
b2:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(g == 20) != 0 {
		goto b3
	}
	bD = cX
b4:
	v2 = m.G1
	if v2 == 0 {
		goto b5
	}
	ad = fa
	ar = bD
	as = cR
	at = cS
d:
	v4 = m.G1
	if base.B2i32(v4 == 0)|base.B2i32(g == 21) != 0 {
		goto b6
	}
	fd = ar
b7:
	wD = m.G1
	if wD == 0 {
		t = fd
		u = c
		goto b
	}
	aM = d
	c4 = ad
	aN = s
	jx = fd
	fe = as
	ff = g
	c5 = c
	fg = at
	fh = K
b8:
	wE = m.G1
	if wE == 0 {
		goto b9
	}
	c6 = jx
ca:
	wG = m.G1
	if base.B2i32(wG == 0)|base.B2i32(ff == 22) != 0 {
		goto cb
	}
	B = c6
cc:
	wJ = m.G1
	if wJ == 0 {
		goto cd
	}
	aO = aM
	c7 = c4
	aP = aN
	jz = B
	fi = fe
	fj = ff
	c8 = c5
	fk = fg
	fl = fh
ce:
	wM = m.G1
	if wM == 0 {
		goto cf
	}
	c9 = jz
cg:
	wO = m.G1
	if base.B2i32(wO == 0)|base.B2i32(fj == 23) != 0 {
		goto ch
	}
	C = c9
ci:
	wR = m.G1
	if wR == 0 {
		goto cj
	}
	aQ = aO
	da = c7
	aR = aP
	jB = C
	fm = fi
	fn = fj
	db = c8
	fo = fk
	fp = fl
ck:
	wU = m.G1
	if wU == 0 {
		goto cl
	}
	dc = jB
cm:
	wW = m.G1
	if base.B2i32(wW == 0)|base.B2i32(fn == 24) != 0 {
		goto cn
	}
	D = dc
co:
	wZ = m.G1
	if wZ == 0 {
		goto cp
	}
	aS = aQ
	dd = da
	aT = aR
	jD = D
	fq = fm
	fr = fn
	de = db
	fs = fo
	ft = fp
cq:
	w2 = m.G1
	if w2 == 0 {
		goto cr
	}
	df = jD
cs:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(fr == 25) != 0 {
		goto ct
	}
	E = df
cu:
	w7 = m.G1
	if w7 == 0 {
		goto cv
	}
	fu = aS
	bG = dd
	jF = aT
	fv = E
	jG = fq
	jH = fr
	bH = de
	jI = fs
	jJ = ft
cw:
	xa = m.G1
	if xa == 0 {
		goto cx
	}
cy:
	xk = m.G1
	if base.B2i32(xk == 0)|base.B2i32(jH == 26) != 0 {
		goto cz
	}
cA:
	x6 = m.G1
	if x6 != 0 {
		goto cB
	}
	jU = 0
cC:
	t = jU
	u = bH
b:
	x7 = m.G1
	if x7 == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 32
	kb = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(ab)))
	kd = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	kg = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	ki = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	kj = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	f = kc
	S = kj
	r = kd
	fK = ke
	O = kf
	fL = kg
	P = kh
	v = ki
	goto T
a:
	x8 = m.G2
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = q
	ya = m.G2
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = yc + 4
	yd = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = h
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = p
	ye = m.G2
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(ye))) = yg + 32
	m.StepsLeft = b
	return 0
U:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	g = kq
	goto V
W:
	ks = m.G0
	dm = ks - 16
	m.G0 = dm
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = 0
	Q = S - 288
	c = dm
	goto X
Y:
	switch Q {
	case 0:
	case 1:
		fP = S
		dn = Q
		goto ad
	case 2:
		fS = S
		do = Q
		goto aj
	case 3:
		fU = S
		dp = Q
		goto ap
	default:
		d = f
		e = S
		s = r
		ge = Q
		gf = O
		goto aX
	case 16:
		au = f
		ga = S
		av = r
		dx = Q
		dy = O
		goto aL
	case 17:
		fW = S
		fX = Q
		goto av
	case 18:
		af = f
		gc = S
		aw = r
		dz = Q
		dA = O
		goto aR
	}
	ku = *(*int32)(unsafe.Add(a, uint32(f)+204))
	bP = ku
	goto Z
aa:
	m.StepsLeft = b - 1
	kw = Fn5759(m, bP, 94, 28)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		h = f
		i = bP
		j = r
		k = Q
		l = O
		n = c
		o = P
		p = v
		q = 0
		goto a
	}
	y = kw
	goto ab
ac:
	jV = 0
	*(*int64)(unsafe.Add(a, uint32(y+4))) = jV
	*(*int64)(unsafe.Add(a, uint32(y+12))) = jV
	*(*int32)(unsafe.Add(a, uint32(y+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(y))) = 24064
	yh = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = yi
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = fO
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = fO + fN
	kz = *(*int32)(unsafe.Add(a, uint32(y)))
	kA = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(y))) = kz&32767 | kA<<15
	t = y
	u = c
	goto b
ae:
	kC = *(*int32)(unsafe.Add(a, uint32(f)+204))
	bQ = kC
	goto af
ag:
	m.StepsLeft = b - 1
	kE = Fn5759(m, bQ, 95, 24)
	a = m.M
	b = m.StepsLeft
	fQ = 1
	kF = m.G1
	if kF == fQ {
		h = f
		i = bQ
		j = r
		k = dn
		l = O
		n = c
		o = P
		p = v
		q = fQ
		goto a
	}
	G = kE
	goto ah
ai:
	jW = 0
	*(*int64)(unsafe.Add(a, uint32(G+4))) = jW
	*(*int64)(unsafe.Add(a, uint32(G+12))) = jW
	*(*int32)(unsafe.Add(a, uint32(G+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(G))) = 24320
	yj = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = yk
	fR = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = fR
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = fR + 1
	kH = *(*int32)(unsafe.Add(a, uint32(G)))
	kI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(G))) = kH&32767 | kI<<15
	t = G
	u = c
	goto b
ak:
	kK = *(*int32)(unsafe.Add(a, uint32(f)+204))
	bR = kK
	goto al
am:
	m.StepsLeft = b - 1
	kM = Fn5759(m, bR, 96, 24)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		h = f
		i = bR
		j = r
		k = do
		l = O
		n = c
		o = P
		p = v
		q = 2
		goto a
	}
	H = kM
	goto an
ao:
	jX = 0
	*(*int64)(unsafe.Add(a, uint32(H+4))) = jX
	*(*int64)(unsafe.Add(a, uint32(H+12))) = jX
	*(*int32)(unsafe.Add(a, uint32(H+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(H))) = 24576
	yl = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = ym
	fT = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = fT
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = fT + 1
	kP = *(*int32)(unsafe.Add(a, uint32(H)))
	kQ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(H))) = kP&32767 | kQ<<15
	t = H
	u = c
	goto b
aq:
	kS = *(*int32)(unsafe.Add(a, uint32(f)+204))
	bS = kS
	goto ar
as:
	m.StepsLeft = b - 1
	kU = Fn5759(m, bS, 97, 24)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		h = f
		i = bS
		j = r
		k = dp
		l = O
		n = c
		o = P
		p = v
		q = 3
		goto a
	}
	I = kU
	goto at
au:
	jY = 0
	*(*int64)(unsafe.Add(a, uint32(I+4))) = jY
	*(*int64)(unsafe.Add(a, uint32(I+12))) = jY
	*(*int32)(unsafe.Add(a, uint32(I+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(I))) = 24832
	yn = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = yo
	fV = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = fV
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = fV + 1
	kX = *(*int32)(unsafe.Add(a, uint32(I)))
	kY = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(I))) = kX&32767 | kY<<15
	t = I
	u = c
	goto b
aw:
	fY = *(*int32)(unsafe.Add(a, uint32(f)+152))
	bT = fY
	bU = base.B2i32(fY != 2)
	goto ax
ay:
	fZ = k0
	goto az
aA:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(g == 4) != 0 {
		goto cE
	}
	f6 = bT
cF:
	aU = f6
	goto aB
cE:
	bV = 0
	k2 = m.G1
	if k2 == 2 {
		goto cG
	}
	bW = bV
	dr = bV
	f0 = bV
cH:
	la = m.G1
	if la == 2 {
		goto cI
	}
	f1 = bV
cJ:
	lh = m.G1
	if lh == 0 {
		goto cK
	}
	ds = f0
cL:
	lj = m.G1
	f2 = 0
	if base.B2i32(lj == f2)|base.B2i32(f1 == f2) != 0 {
		goto cM
	}
	f4 = bW
cN:
	lm = m.G1
	if lm == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lw = m.G1
	if lw == 1 {
		h = f
		i = bT
		j = r
		k = bU
		l = O
		n = c
		o = P
		p = v
		q = 4
		goto a
	}
	f6 = f5
	goto cF
cG:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 12
	k6 = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = *(*int32)(unsafe.Add(a, uint32(dq)))
	k8 = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	bW = k7
	dr = k8
	f0 = k9
	goto cH
cP:
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = f3
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 4
	ls = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bW
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = ds
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 12
	f5 = 0
	goto q
cI:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	f1 = lg
	goto cJ
cK:
	li = *(*int32)(unsafe.Add(a, _consts[12]))
	ds = li
	goto cL
cM:
	f3 = 0
	m.StepsLeft = b - 1
	lk = Fn7442(m, ds, bW, dr, f3)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		goto cP
	}
	f4 = lk
	goto cN
cO:
	f5 = f4
	goto q
aC:
	ly = *(*int32)(unsafe.Add(a, uint32(f)+204))
	bX = ly
	goto aD
aE:
	m.StepsLeft = b - 1
	lA = Fn5759(m, bX, 110, 28)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		h = f
		i = aU
		j = r
		k = bX
		l = O
		n = c
		o = P
		p = v
		q = 5
		goto a
	}
	x = lA
	goto aF
aG:
	jZ = 0
	*(*int64)(unsafe.Add(a, uint32(x+4))) = jZ
	*(*int64)(unsafe.Add(a, uint32(x+12))) = jZ
	*(*int32)(unsafe.Add(a, uint32(x+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = 28160
	yp = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = yq
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = f7
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = f7 + 1
	lD = *(*int32)(unsafe.Add(a, uint32(x)))
	f8 = lD & 32767
	lE = *(*int32)(unsafe.Add(a, uint32(r)))
	f9 = f8 | lE<<15
	*(*int32)(unsafe.Add(a, uint32(x))) = f9
	du = f9
	dv = f8
	goto aH
aI:
	m.StepsLeft = b - 1
	lG = Fn6093(m, f, aU)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		h = f
		i = aU
		j = du
		k = x
		l = dv
		n = c
		o = P
		p = v
		q = 6
		goto a
	}
	dw = lG
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = dw
	t = x
	u = c
	goto b
aM:
	lK = *(*int32)(unsafe.Add(a, uint32(au)+204))
	bY = lK
	goto aN
aO:
	m.StepsLeft = b - 1
	lM = Fn5759(m, bY, 109, 24)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		h = au
		i = bY
		j = av
		k = dx
		l = dy
		n = c
		o = P
		p = v
		q = 7
		goto a
	}
	J = lM
	goto aP
aQ:
	j0 = 0
	*(*int64)(unsafe.Add(a, uint32(J+4))) = j0
	*(*int64)(unsafe.Add(a, uint32(J+12))) = j0
	*(*int32)(unsafe.Add(a, uint32(J+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(J))) = 27904
	yr = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = ys
	gb = *(*int32)(unsafe.Add(a, uint32(au)+208))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = gb
	*(*int32)(unsafe.Add(a, uint32(au)+208)) = gb + 1
	lP = *(*int32)(unsafe.Add(a, uint32(J)))
	lQ = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(J))) = lP&32767 | lQ<<15
	t = J
	u = c
	goto b
aS:
	lS = *(*int32)(unsafe.Add(a, uint32(af)+204))
	bZ = lS
	goto aT
aU:
	m.StepsLeft = b - 1
	lU = Fn5759(m, bZ, 111, 28)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		h = af
		i = bZ
		j = aw
		k = dz
		l = dA
		n = c
		o = P
		p = v
		q = 8
		goto a
	}
	z = lU
	goto aV
aW:
	j1 = 0
	*(*int64)(unsafe.Add(a, uint32(z+4))) = j1
	*(*int64)(unsafe.Add(a, uint32(z+12))) = j1
	*(*int32)(unsafe.Add(a, uint32(z+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(z))) = 28416
	yt = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = yu
	gd = *(*int32)(unsafe.Add(a, uint32(af)+208))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = gd
	lX = *(*int32)(unsafe.Add(a, uint32(af)+156))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = lX
	*(*int32)(unsafe.Add(a, uint32(af)+208)) = gd + 1
	lY = *(*int32)(unsafe.Add(a, uint32(z)))
	lZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(z))) = lY&32767 | lZ<<15
	t = z
	u = c
	goto b
aY:
	gg = e & 14
	l4 = base.B2i32(174 < uint32(e))
	if 174 < uint32(e) {
		goto cQ
	}
	gh = -1
cR:
	A = gg
	ac = gh
	ag = l4
	goto aZ
cQ:
	gh = int32(uint32(gg) >> 1)
	goto cR
a0:
	switch ac {
	case 0:
	case 1:
		aO = d
		c7 = e
		aP = s
		jz = A
		fi = ac
		fj = g
		c8 = c
		fk = ag
		fl = v
		goto ce
	default:
		fu = d
		bG = e
		jF = s
		fv = A
		jG = ac
		jH = g
		bH = c
		jI = ag
		jJ = v
		goto cw
	case 3:
		aM = d
		c4 = e
		aN = s
		jx = A
		fe = ac
		ff = g
		c5 = c
		fg = ag
		fh = v
		goto b8
	case 5:
		aQ = d
		da = e
		aR = s
		jB = A
		fm = ac
		fn = g
		db = c
		fo = ag
		fp = v
		goto ck
	case 6:
		aS = d
		dd = e
		aT = s
		jD = A
		fq = ac
		fr = g
		de = c
		fs = ag
		ft = v
		goto cq
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	gi = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	b0 = gi
	ah = base.B2i32(uint32(gi) < 2)
	goto a1
a2:
	if ah != 0 {
		a1 = A
		cd = b0
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	l8 = base.B2i32(gj == 0)
	if gj == 0 {
		a1 = A
		cd = l8
		goto i
	}
	dB = c + 12
	dC = *(*int32)(unsafe.Add(a, uint32(d+128)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+4)))
	if 2 <= uint32(dD) {
		goto cS
	}
	gr = dD
cT:
	gs = 0
	if gr != 1 {
		aX = gs
		goto e
	}
	if uint32(e) < 3904 {
		goto r
	}
	if e&14 != 0 {
		goto r
	}
	if 4294967285 < uint32(int32(uint32(e)>>4)-253) {
		aX = gs
		goto e
	}
r:
	dI = 0
	gt = *(*int32)(unsafe.Add(a, uint32(d+236)))
	if gt == dI {
		dL = dI
		goto s
	}
	gu = gt
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(gu+dJ)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(b3+84))))
	gv = mh & 31
	if base.B2i32(uint32(dJ) <= uint32(gv-dJ))&base.B2i32(gv != 2) != 0 {
		dL = dI
		goto s
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	if gw == 0 {
		goto t
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b3+24)))
	gx = gw
	dK = mi
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if e != mj {
		goto cW
	}
	dL = 1
s:
	b4 = dL
u:
	mm = base.B2i32(b4 == 0)
	if b4 == 0 {
		a1 = A
		cd = mm
		goto i
	}
	ai = base.B2i32(uint32(e) < 3904)
	goto a3
e:
	b4 = aX
	goto u
cX:
	dM = 1
	if dB == 0 {
		aX = dM
		goto e
	}
	if aV == 0 {
		aX = dM
		goto e
	}
	ml = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = ml + b2
	aX = dM
	goto e
cS:
	l9 = *(*int32)(unsafe.Add(a, uint32(dC+8)))
	ma = *(*int32)(unsafe.Add(a, uint32(dC)))
	aV = l9
	b1 = dD
	aW = ma
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aW) < 2 {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	if gk <= 0 {
		goto v
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aW)))
	dE = mb
	gl = gk
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = *(*int32)(unsafe.Add(a, uint32(dE)))
	if e == mc {
		goto c0
	}
	gm = gl - 1
	if gm != 0 {
		dE = dE + 4
		gl = gm
		goto cZ
	}
v:
	gn = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	if 0 < gn {
		goto c1
	}
c2:
	dF = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	dG = 0
	if dB == dG {
		dH = dG
		goto w
	}
	if aV == 0 {
		dH = dG
		goto w
	}
	mf = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	dH = mf
w:
	mg = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	if 1 < uint32(dF) {
		aV = dH
		b1 = dF
		aW = mg
		goto cY
	}
	gr = dF
	goto cT
c0:
	b4 = 1
	goto u
c1:
	md = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = 0
	gp = gn
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = *(*int32)(unsafe.Add(a, uint32(b2+md)))
	if me == e {
		goto cX
	}
	gq = gp - 1
	if gq != 0 {
		b2 = b2 + 4
		gp = gq
		goto c3
	}
	goto c2
t:
	mk = *(*int32)(unsafe.Add(a, uint32(b3+104)))
	gu = mk
	goto cU
cW:
	gy = gx - 1
	if gy != 0 {
		gx = gy
		dK = dK + 4
		goto cV
	}
	goto t
a4:
	if ai != 0 {
		b7 = A
		b8 = ai
		goto h
	}
	if A != 0 {
		b7 = A
		b8 = ai
		goto h
	}
	mo = base.B2i32(uint32(int32(uint32(e)>>4)-253) < 4294967286)
	if uint32(int32(uint32(e)>>4)-253) < 4294967286 {
		b7 = mo
		b8 = ai
		goto h
	}
	ax = 0
	goto a5
a6:
	ay = 0
	mq = m.G1
	if mq == 2 {
		goto c4
	}
	aY = d
	gz = ay
	gA = ay
c5:
	my = m.G1
	if my == 2 {
		goto c6
	}
	gB = ay
c7:
	mF = m.G1
	if mF == 0 {
		goto c8
	}
	aj = gz
	b5 = ay
	dO = gA
	gH = ay
	gI = ay
c9:
	mH = m.G1
	if mH == 0 {
		goto da
	}
	dR = dO
db:
	mK = m.G1
	gK = 0
	if base.B2i32(mK == gK)|base.B2i32(gB == gK) != 0 {
		goto dc
	}
dd:
	mM = m.G1
	if mM != 0 {
		goto de
	}
	gL = 1
df:
	gM = gL
dg:
	mN = m.G1
	if mN == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mX = m.G1
	if mX == 1 {
		h = d
		i = e
		j = s
		k = ax
		l = ai
		n = c
		o = ah
		p = v
		q = 9
		goto a
	}
	b6 = gN
	goto a7
c4:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 12
	mu = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(mu)))
	mv = *(*int32)(unsafe.Add(a, uint32(dN)))
	mw = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	aY = mv
	gz = mx
	gA = mw
	goto c5
di:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = 0
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aY
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(dS)+8)) = aj
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 12
	gN = 0
	goto x
c6:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	gB = mE
	goto c7
c8:
	mG = m.G0
	gC = mG - 16
	m.G0 = gC
	gD = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(gD)+20))
	gG = 0
	aj = gC
	b5 = gE
	dO = gG
	gH = gF
	gI = base.B2i32(gE|gF == gG)
	goto c9
da:
	if gI != 0 {
		gM = dO
		goto dg
	}
	if b5 != 0 {
		goto dj
	}
	dP = 16827979
dk:
	mI = *(*int32)(unsafe.Add(a, uint32(aY)+148))
	if b5 != 0 {
		goto dl
	}
	dQ = gH
dm:
	if dQ != 0 {
		goto dn
	}
	gJ = -1
do:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = gJ
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = mI
	*(*int32)(unsafe.Add(a, uint32(aj))) = dP
	dR = dP
	goto db
dj:
	dP = 16825571
	goto dk
dl:
	dQ = b5
	goto dm
dn:
	mJ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	gJ = mJ >> 15
	goto do
dc:
	m.StepsLeft = b - 1
	Fn865(m, aY, 16873175, aj)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		goto di
	}
	goto dd
de:
	gL = dR
	goto df
dh:
	m.G0 = aj + 16
	gN = gM
	goto x
a8:
	gO = mY
	goto a9
ba:
	dT = 0
	m0 = m.G1
	if m0 == 2 {
		goto dp
	}
	az = d
	gQ = dT
dq:
	m7 = m.G1
	if m7 == 2 {
		goto dr
	}
	gR = dT
ds:
	ne = m.G1
	if ne == 0 {
		goto dt
	}
	aA = gQ
	dU = dT
du:
	ni = m.G1
	if ni == 0 {
		goto dv
	}
dw:
	nl = m.G1
	gU = 0
	if base.B2i32(nl == gU)|base.B2i32(gR == gU) != 0 {
		goto dx
	}
dy:
	nn = m.G1
	if nn != 0 {
		goto dz
	}
	gV = 1
dA:
	gW = gV
dB:
	no = m.G1
	if no == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ny = m.G1
	if ny == 1 {
		h = d
		i = e
		j = s
		k = ax
		l = b6
		n = c
		o = ah
		p = v
		q = 10
		goto a
	}
	dV = gY
	goto bb
dp:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 8
	m4 = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(m4)))
	m5 = *(*int32)(unsafe.Add(a, uint32(gP)))
	m6 = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	az = m5
	gQ = m6
	goto dq
dD:
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = 0
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 4
	nu = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = az
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = aA
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 8
	gY = 0
	goto y
dr:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	gR = nd
	goto ds
dt:
	nf = m.G0
	gS = nf - 16
	m.G0 = gS
	ng = *(*int32)(unsafe.Add(a, uint32(az)+128))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+28))
	aA = gS
	dU = nh
	goto du
dv:
	gT = 0
	if dU == gT {
		gW = gT
		goto dB
	}
	nj = *(*int32)(unsafe.Add(a, uint32(dU)))
	nk = *(*int32)(unsafe.Add(a, uint32(az)+148))
	*(*int32)(unsafe.Add(a, uint32(aA))) = nk
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = nj >> 15
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn865(m, az, 16873378, aA)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		goto dD
	}
	goto dy
dz:
	gV = az
	goto dA
dC:
	m.G0 = aA + 16
	gY = gW
	goto y
bc:
	gZ = nz
	goto bd
be:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g0 = 0
	g1 = base.B2i32(b9 == g0)
	if g1 == g0 {
		goto dE
	}
	g3 = g1
dF:
	dW = b9
	dX = g3
	goto bf
dE:
	nB = *(*int32)(unsafe.Add(a, uint32(b9)))
	g2 = nB | -2147483648
	*(*int32)(unsafe.Add(a, uint32(b9))) = g2
	g3 = g2
	goto dF
bg:
	g4 = 0
	nD = m.G1
	if nD == 2 {
		goto dG
	}
	aZ = d
	dY = e
	a0 = s
	g5 = g4
dH:
	nM = m.G1
	if nM == 2 {
		goto dI
	}
	g6 = g4
dJ:
	nT = m.G1
	if nT == 0 {
		goto dK
	}
	cb = g5
dL:
	nV = m.G1
	g7 = 0
	if base.B2i32(nV == g7)|base.B2i32(g6 == g7) != 0 {
		goto dM
	}
	U = cb
dN:
	nY = m.G1
	if nY == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	oa = m.G1
	if oa == 1 {
		h = d
		i = e
		j = s
		k = dW
		l = dX
		n = c
		o = ah
		p = v
		q = 11
		goto a
	}
	dZ = g9
	goto bh
dG:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 16
	nH = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(ca)))
	nJ = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aZ = nI
	dY = nJ
	a0 = nK
	g5 = nL
	goto dH
dP:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = 0
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aZ
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = cb
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 16
	g9 = 0
	goto z
dI:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	g6 = nS
	goto dJ
dK:
	nU = *(*int32)(unsafe.Add(a, uint32(aZ)+204))
	cb = nU
	goto dL
dM:
	m.StepsLeft = b - 1
	nW = Fn5759(m, cb, 49, 28)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		goto dP
	}
	U = nW
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn5757(m, U, 49)
	a = m.M
	b = m.StepsLeft
	yv = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+12)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = yw
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = dY
	g8 = *(*int32)(unsafe.Add(a, uint32(aZ)+208))
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = g8
	*(*int32)(unsafe.Add(a, uint32(aZ)+208)) = g8 + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(U)))
	n0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(U))) = nZ&32767 | n0<<15
	g9 = U
	goto z
bi:
	ha = c + 12
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	hb = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(d1)))
	hd = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	if hd == d0 {
		a2 = hc
		cg = hb
		a3 = d0
		goto j
	}
	d2 = hc
	ce = hb
	d3 = hd
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if 2 <= uint32(cf) {
		goto dR
	}
	if cf != 1 {
		a2 = d2
		cg = ce
		a3 = d3
		goto j
	}
	oe = *(*int32)(unsafe.Add(a, uint32(d)+236))
	m.StepsLeft = b - 1
	of = Fn5322(m, e, oe)
	a = m.M
	b = m.StepsLeft
	ci = of
k:
	cj = base.B2i32(ci == 0)
	goto bj
j:
	if uint32(a2) < 2 {
		goto A
	}
	hf = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if hf <= 0 {
		goto A
	}
	og = *(*int32)(unsafe.Add(a, uint32(a2)))
	d5 = og
	hg = hf
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = *(*int32)(unsafe.Add(a, uint32(d5)))
	if e == oh {
		goto dT
	}
	hh = hg - 1
	if hh != 0 {
		d5 = d5 + 4
		hg = hh
		goto dS
	}
A:
	hi = 0
	if uint32(a3) < 2 {
		a4 = hi
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if hj <= 0 {
		a4 = hi
		goto f
	}
	oi = *(*int32)(unsafe.Add(a, uint32(a3)))
	ch = 0
	hk = hj
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = *(*int32)(unsafe.Add(a, uint32(ch+oi)))
	if oj == e {
		goto dV
	}
	hl = hk - 1
	if hl != 0 {
		ch = ch + 4
		hk = hl
		goto dU
	}
	ci = 0
	goto k
dR:
	he = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if ce != 0 {
		goto dW
	}
	d4 = 0
dX:
	if cf != 0 {
		d2 = he
		ce = d4
		d3 = cf
		goto dQ
	}
	a2 = he
	cg = d4
	a3 = d0
	goto j
dW:
	od = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	d4 = od
	goto dX
dT:
	ci = 1
	goto k
f:
	ci = a4
	goto k
dV:
	d6 = 1
	if ha == 0 {
		a4 = d6
		goto f
	}
	if cg == 0 {
		a4 = d6
		goto f
	}
	ok = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = ok + ch
	a4 = d6
	goto f
bk:
	if cj != 0 {
		ak = a1
		hw = cj
		goto bo
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hm = 0
	hn = base.B2i32(ck == hm)
	if hn == hm {
		goto dY
	}
	hp = hn
dZ:
	d7 = ck
	d8 = hp
	goto bl
dY:
	om = *(*int32)(unsafe.Add(a, uint32(ck)))
	ho = om | -2147483648
	*(*int32)(unsafe.Add(a, uint32(ck))) = ho
	hp = ho
	goto dZ
bm:
	hq = 0
	oo = m.G1
	if oo == 2 {
		goto d0
	}
	a5 = d
	d9 = e
	a6 = s
	hr = hq
d1:
	ox = m.G1
	if ox == 2 {
		goto d2
	}
	hs = hq
d3:
	oE = m.G1
	if oE == 0 {
		goto d4
	}
	cm = hr
d5:
	oG = m.G1
	ht = 0
	if base.B2i32(oG == ht)|base.B2i32(hs == ht) != 0 {
		goto d6
	}
	V = cm
d7:
	oJ = m.G1
	if oJ == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oV = m.G1
	if oV == 1 {
		h = d
		i = e
		j = s
		k = d7
		l = d8
		n = c
		o = ah
		p = v
		q = 12
		goto a
	}
	ea = hv
	goto bn
d0:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 16
	os = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(cl)))
	ou = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a5 = ot
	d9 = ou
	a6 = ov
	hr = ow
	goto d1
d9:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = 0
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = a5
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = cm
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 16
	hv = 0
	goto B
d2:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 4
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	hs = oD
	goto d3
d4:
	oF = *(*int32)(unsafe.Add(a, uint32(a5)+204))
	cm = oF
	goto d5
d6:
	m.StepsLeft = b - 1
	oH = Fn5759(m, cm, 48, 28)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		goto d9
	}
	V = oH
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn5757(m, V, 48)
	a = m.M
	b = m.StepsLeft
	yx = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+12)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = yy
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = d9
	hu = *(*int32)(unsafe.Add(a, uint32(a5)+208))
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = hu
	*(*int32)(unsafe.Add(a, uint32(a5)+208)) = hu + 1
	oK = *(*int32)(unsafe.Add(a, uint32(V)))
	oL = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(V))) = oK&32767 | oL<<15
	hv = V
	goto B
bp:
	hx = *(*int32)(unsafe.Add(a, uint32(d)+128))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	T = hy
	W = hx
	K = base.B2i32(uint32(hy) < 2)
	goto bq
br:
	if K != 0 {
		aC = ak
		L = T
		w = W
		goto c
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if oZ == 0 {
		aC = ak
		L = T
		w = W
		goto c
	}
	if uint32(e) < 3904 {
		aC = ak
		L = T
		w = W
		goto c
	}
	if ak != 0 {
		aC = ak
		L = T
		w = W
		goto c
	}
	eb = int32(uint32(e)>>4) - 243
	if 9 < uint32(eb) {
		aC = eb
		L = T
		w = W
		goto c
	}
	co = eb
	goto bs
bt:
	o1 = m.G1
	if o1 == 2 {
		goto ea
	}
	am = d
	hz = F
	hA = F
	X = co
	hB = F
	hC = F
	ec = F
eb:
	pd = m.G1
	if pd == 2 {
		goto ec
	}
	ed = F
ed:
	pk = m.G1
	if pk == 0 {
		goto ee
	}
	ee = hA
	aB = hC
ef:
	pl = m.G1
	if pl == 0 {
		goto eg
	}
	cp = hz
	cq = ee
	Y = hB
eh:
	po = m.G1
	if cp != 0 {
		goto ei
	}
	hF = 1
ej:
	if hF != 0 {
		goto ek
	}
el:
	qc = m.G1
	if qc == 0 {
		goto em
	}
	hO = am
	hP = cp
	hQ = cq
	hR = aB
en:
	an = hO
	bd = hP
	hS = hQ
	ep = hR
	hT = ec
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qf = m.G1
	if qf == 0 {
		goto ep
	}
	eq = hS
	cw = hT
eq:
	qh = m.G1
	if qh == 0 {
		goto er
	}
	cx = eq
es:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(ed == 1) != 0 {
		goto et
	}
	er = bd
eu:
	ql = m.G1
	if ql != 0 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	qm = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hW = qm
ew:
	es = er
	et = hW
ex:
	qn = m.G1
	if qn == 0 {
		goto ey
	}
	hX = ep
ez:
	be = hX
g:
	qp = m.G1
	if qp == 0 {
		ev = be
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	qz = m.G1
	if qz == 1 {
		h = d
		i = e
		j = s
		k = co
		l = T
		n = c
		o = W
		p = K
		q = 13
		goto a
	}
	cz = ev
	goto bu
ea:
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 - 28
	o5 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(o5)))
	o6 = *(*int32)(unsafe.Add(a, uint32(al)))
	o7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	o9 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	pa = *(*int32)(unsafe.Add(a, uint32(al)+24))
	pb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	pc = *(*int32)(unsafe.Add(a, uint32(al)+16))
	am = o6
	hz = pc
	hA = o7
	X = pb
	hB = o8
	hC = o9
	ec = pa
	goto eb
C:
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = h3
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu + 4
	qv = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = hY
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = h0
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = hZ
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = h1
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = h2
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 28
	ev = 0
	goto l
ec:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 4
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	ed = pj
	goto ed
ee:
	hD = 0
	ee = base.B2i32(X < hD)
	aB = hD
	goto ef
eg:
	if ee != 0 {
		be = aB
		goto g
	}
	pm = *(*int32)(unsafe.Add(a, uint32(am)+128))
	ef = *(*int32)(unsafe.Add(a, uint32(pm)))
	if uint32(ef) < 2 {
		be = aB
		goto g
	}
	pn = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	if uint32(pn) < 2 {
		be = aB
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(am)+216))
	cp = base.B2i32(hE != -1)
	cq = hE
	Y = ef
	goto eh
ei:
	hF = po
	goto ej
ek:
	pp = m.G1
	hG = 0
	if base.B2i32(pp == hG)|base.B2i32(ed == hG) != 0 {
		goto eA
	}
eB:
	hM = 0
	qb = m.G1
	if qb == hM {
		ev = hM
		goto l
	}
	goto el
eA:
	cr = 0
	pq = m.G1
	if pq == 2 {
		goto eC
	}
	a8 = am
	cs = 16898941
	a9 = cr
	hH = cr
	eg = cr
eD:
	pA = m.G1
	if pA == 2 {
		goto eE
	}
	ct = cr
eF:
	pH = m.G1
	if pH == 0 {
		goto eG
	}
	ba = hH
eH:
	pJ = m.G1
	hI = 0
	if base.B2i32(pJ == hI)|base.B2i32(ct == hI) != 0 {
		goto eI
	}
	cu = cs
eJ:
	pM = m.G1
	if pM == 0 {
		goto eK
	}
	bb = a9
	cv = eg
eL:
	pP = m.G1
	if bb != 0 {
		goto eM
	}
	hJ = 1
eN:
	if hJ != 0 {
		goto eO
	}
	ej = bb
eP:
	pU = m.G1
	if pU == 0 {
		goto eQ
	}
eR:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(ct == 2) != 0 {
		goto eS
	}
eT:
	pY = m.G1
	if pY == 0 {
		goto eU
	}
D:
	qa = m.G1
	if qa == 1 {
		hY = am
		hZ = cp
		h0 = cq
		h1 = aB
		h2 = ec
		h3 = 0
		goto C
	}
	goto eB
eC:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 20
	pu = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(pu)))
	pv = *(*int32)(unsafe.Add(a, uint32(a7)))
	pw = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	px = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	py = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	pz = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = pv
	cs = pz
	a9 = pw
	hH = px
	eg = py
	goto eD
m:
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = en
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 4
	p6 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = em
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 20
	goto D
eE:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	ct = pG
	goto eF
eG:
	pI = m.G0
	eh = pI - 16
	m.G0 = eh
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = a9
	ba = eh
	goto eH
eI:
	m.StepsLeft = b - 1
	pK = Fn7338(m, cs, a9)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		ek = cs
		el = a9
		em = eg
		en = 0
		goto m
	}
	cu = pK
	goto eJ
eK:
	pN = *(*int32)(unsafe.Add(a, uint32(a8)+256))
	pO = *(*int32)(unsafe.Add(a, _consts[26]))
	bb = pO
	cv = pN
	goto eL
eM:
	hJ = pP
	goto eN
eO:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(ct == 1) != 0 {
		goto eV
	}
	ei = bb
eW:
	pT = m.G1
	if pT == 0 {
		goto eX
	}
eY:
	ej = ei
	goto eP
eV:
	m.StepsLeft = b - 1
	pR = Fn7829(m, 16823604, 13)
	a = m.M
	b = m.StepsLeft
	hK = 1
	pS = m.G1
	if pS == hK {
		ek = cu
		el = bb
		em = cv
		en = hK
		goto m
	}
	ei = pR
	goto eW
eX:
	*(*int32)(unsafe.Add(a, _consts[26])) = ei
	goto eY
eQ:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cu
	goto eR
eS:
	hL = 1
	m.StepsLeft = b - 1
	pW = Fn8516(m, cv, ej, hL, ba)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == hL {
		ek = cu
		el = ej
		em = cv
		en = 2
		goto m
	}
	goto eT
eU:
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+240)))
	p0 = pZ | 4096
	*(*uint16)(unsafe.Add(a, uint32(a8)+240)) = uint16(p0)
	m.G0 = ba + 16
	goto D
em:
	if cq < X {
		goto eZ
	}
e0:
	hN = 1
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	qd = base.B2i32(X <= eo)
	if X <= eo {
		be = hN
		goto g
	}
	qe = *(*int32)(unsafe.Add(a, uint32(Y)))
	hO = eo
	hP = qe
	hQ = qd
	hR = hN
	goto en
eZ:
	*(*int32)(unsafe.Add(a, uint32(am)+216)) = X
	goto e0
ep:
	qg = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eq = base.B2i32(qg == an)
	cw = an<<4 + 3905
	goto eq
er:
	if eq == 0 {
		es = bd
		et = an
		goto ex
	}
	hU = an << 1
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = hU
	cx = hU
	goto es
et:
	m.StepsLeft = b - 1
	qj = Fn4504(m, bd, cx, 4, an)
	a = m.M
	b = m.StepsLeft
	hV = 1
	qk = m.G1
	if qk == hV {
		hY = an
		hZ = bd
		h0 = cx
		h1 = ep
		h2 = cw
		h3 = hV
		goto C
	}
	er = qj
	goto eu
ev:
	hW = cx
	goto ew
ey:
	eu = 1
	cy = et + eu
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(es+et<<2))) = cw
	qo = base.B2i32(cy < X)
	if cy < X {
		an = cy
		bd = es
		hS = qo
		ep = eu
		hT = cw
		goto eo
	}
	hX = eu
	goto ez
bv:
	if cz != 0 {
		aF = e
		iw = cz
		eS = T
		bt = W
		goto bF
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	qB = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	h5 = qB
	h6 = h4
	goto bw
bx:
	qD = base.B2i32(uint32(L) < 2)
	if uint32(L) < 2 {
		ad = e
		ar = qD
		as = L
		at = w
		goto d
	}
	qE = base.B2i32(e != 4049)
	if e != 4049 {
		ad = e
		ar = qE
		as = L
		at = w
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	qF = base.B2i32(h7 == 0)
	if h7 == 0 {
		ad = e
		ar = qF
		as = L
		at = w
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	ew = base.B2i32(uint32(cA) < 2)
	if uint32(cA) < 2 {
		ad = e
		ar = cA
		as = ew
		at = w
		goto d
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	qG = base.B2i32(uint32(h8) < 2)
	if uint32(h8) < 2 {
		ad = e
		ar = qG
		as = ew
		at = w
		goto d
	}
	bf = 0
	bg = ew
	goto by
bz:
	ex = 0
	qI = m.G1
	if qI == 2 {
		goto e1
	}
	aD = d
	ia = ex
e2:
	qP = m.G1
	if qP == 2 {
		goto e3
	}
	ib = ex
e4:
	qW = m.G1
	if qW == 0 {
		goto e5
	}
	aE = ia
	ey = ex
e6:
	q0 = m.G1
	if q0 == 0 {
		goto e7
	}
e8:
	q3 = m.G1
	ie = 0
	if base.B2i32(q3 == ie)|base.B2i32(ib == ie) != 0 {
		goto e9
	}
fa:
	rP = m.G1
	if rP != 0 {
		goto fb
	}
	il = 1
fc:
	im = il
fd:
	rQ = m.G1
	if rQ == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	r0 = m.G1
	if r0 == 1 {
		h = d
		i = e
		j = s
		k = bf
		l = bg
		n = c
		o = w
		p = K
		q = 14
		goto a
	}
	eI = io
	goto bA
e1:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 8
	qM = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, uint32(h9)))
	qO = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	aD = qN
	ia = qO
	goto e2
ff:
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = 0
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV + 4
	rW = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(in))) = aD
	*(*int32)(unsafe.Add(a, uint32(in)+4)) = aE
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 8
	io = 0
	goto E
e3:
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS - 4
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	ib = qV
	goto e4
e5:
	qX = m.G0
	ic = qX - 16
	m.G0 = ic
	qY = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+24))
	aE = ic
	ey = qZ
	goto e6
e7:
	id = 0
	if ey == id {
		im = id
		goto fd
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(ey)))
	q2 = *(*int32)(unsafe.Add(a, uint32(aD)+148))
	*(*int32)(unsafe.Add(a, uint32(aE))) = q2
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = q1 >> 15
	goto e8
e9:
	ez = 0
	q4 = m.G1
	if q4 == 2 {
		goto fg
	}
	bi = aD
	cB = 16873269
	bj = aE
	ig = ez
	eA = ez
fh:
	re = m.G1
	if re == 2 {
		goto fi
	}
	cC = ez
fj:
	rl = m.G1
	if rl == 0 {
		goto fk
	}
	bk = ig
fl:
	rn = m.G1
	ih = 0
	if base.B2i32(rn == ih)|base.B2i32(cC == ih) != 0 {
		goto fm
	}
	cD = cB
fn:
	rq = m.G1
	if rq == 0 {
		goto fo
	}
	bl = bj
	cE = eA
fp:
	rt = m.G1
	if bl != 0 {
		goto fq
	}
	ii = 1
fr:
	if ii != 0 {
		goto fs
	}
	eD = bl
ft:
	ry = m.G1
	if ry == 0 {
		goto fu
	}
fv:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(cC == 2) != 0 {
		goto fw
	}
fx:
	rC = m.G1
	if rC == 0 {
		goto fy
	}
F:
	rO = m.G1
	if rO == 1 {
		goto ff
	}
	goto fa
fg:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 20
	q8 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	ra = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	rb = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	rc = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	rd = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = q9
	cB = rd
	bj = ra
	ig = rb
	eA = rc
	goto fh
n:
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = eH
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 4
	rK = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bi
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = eG
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN + 20
	goto F
fi:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 4
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	cC = rk
	goto fj
fk:
	rm = m.G0
	eB = rm - 16
	m.G0 = eB
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = bj
	bk = eB
	goto fl
fm:
	m.StepsLeft = b - 1
	ro = Fn7338(m, cB, bj)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == 1 {
		eE = cB
		eF = bj
		eG = eA
		eH = 0
		goto n
	}
	cD = ro
	goto fn
fo:
	rr = *(*int32)(unsafe.Add(a, uint32(bi)+256))
	rs = *(*int32)(unsafe.Add(a, _consts[26]))
	bl = rs
	cE = rr
	goto fp
fq:
	ii = rt
	goto fr
fs:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(cC == 1) != 0 {
		goto fz
	}
	eC = bl
fA:
	rx = m.G1
	if rx == 0 {
		goto fB
	}
fC:
	eD = eC
	goto ft
fz:
	m.StepsLeft = b - 1
	rv = Fn7829(m, 16823604, 13)
	a = m.M
	b = m.StepsLeft
	ij = 1
	rw = m.G1
	if rw == ij {
		eE = cD
		eF = bl
		eG = cE
		eH = ij
		goto n
	}
	eC = rv
	goto fA
fB:
	*(*int32)(unsafe.Add(a, _consts[26])) = eC
	goto fC
fu:
	*(*int32)(unsafe.Add(a, uint32(bk))) = cD
	goto fv
fw:
	ik = 1
	m.StepsLeft = b - 1
	rA = Fn8516(m, cE, eD, ik, bk)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == ik {
		eE = cD
		eF = eD
		eG = cE
		eH = 2
		goto n
	}
	goto fx
fy:
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+240)))
	rE = rD | 4096
	*(*uint16)(unsafe.Add(a, uint32(bi)+240)) = uint16(rE)
	m.G0 = bk + 16
	goto F
fb:
	il = aD
	goto fc
fe:
	m.G0 = aE + 16
	io = im
	goto E
bB:
	if eI != 0 {
		t = bf
		u = c
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+216))
	iq = base.B2i32(ip != -1)
	if ip != -1 {
		e2 = iq
		i5 = bf
		cR = bg
		cS = w
		goto bT
	}
	eJ = iq
	cF = 0
	goto bC
bD:
	cG = 0
	r3 = m.G1
	if r3 == 2 {
		goto fD
	}
	bo = d
	cH = 16898941
	bp = cG
	ir = cG
	eK = cG
fE:
	sd = m.G1
	if sd == 2 {
		goto fF
	}
	cI = cG
fG:
	sk = m.G1
	if sk == 0 {
		goto fH
	}
	bq = ir
fI:
	sm = m.G1
	is = 0
	if base.B2i32(sm == is)|base.B2i32(cI == is) != 0 {
		goto fJ
	}
	cJ = cH
fK:
	sp = m.G1
	if sp == 0 {
		goto fL
	}
	br = bp
	cK = eK
fM:
	ss = m.G1
	if br != 0 {
		goto fN
	}
	it = 1
fO:
	if it != 0 {
		goto fP
	}
	eN = br
fQ:
	sx = m.G1
	if sx == 0 {
		goto fR
	}
fS:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(cI == 2) != 0 {
		goto fT
	}
fU:
	sB = m.G1
	if sB == 0 {
		goto fV
	}
G:
	sN = m.G1
	if sN == 1 {
		h = d
		i = eJ
		j = s
		k = cF
		l = bg
		n = c
		o = w
		p = K
		q = 15
		goto a
	}
	goto bE
fD:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 20
	r7 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(r7)))
	r8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	r9 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	sa = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	sb = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	sc = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = r8
	cH = sc
	bp = r9
	ir = sa
	eK = sb
	goto fE
o:
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = eR
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI + 4
	sJ = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = eQ
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM + 20
	goto G
fF:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 4
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	cI = sj
	goto fG
fH:
	sl = m.G0
	eL = sl - 16
	m.G0 = eL
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = bp
	bq = eL
	goto fI
fJ:
	m.StepsLeft = b - 1
	sn = Fn7338(m, cH, bp)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == 1 {
		eO = cH
		eP = bp
		eQ = eK
		eR = 0
		goto o
	}
	cJ = sn
	goto fK
fL:
	sq = *(*int32)(unsafe.Add(a, uint32(bo)+256))
	sr = *(*int32)(unsafe.Add(a, _consts[26]))
	br = sr
	cK = sq
	goto fM
fN:
	it = ss
	goto fO
fP:
	st = m.G1
	if base.B2i32(st == 0)|base.B2i32(cI == 1) != 0 {
		goto fW
	}
	eM = br
fX:
	sw = m.G1
	if sw == 0 {
		goto fY
	}
fZ:
	eN = eM
	goto fQ
fW:
	m.StepsLeft = b - 1
	su = Fn7829(m, 16823604, 13)
	a = m.M
	b = m.StepsLeft
	iu = 1
	sv = m.G1
	if sv == iu {
		eO = cJ
		eP = br
		eQ = cK
		eR = iu
		goto o
	}
	eM = su
	goto fX
fY:
	*(*int32)(unsafe.Add(a, _consts[26])) = eM
	goto fZ
fR:
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ
	goto fS
fT:
	iv = 1
	m.StepsLeft = b - 1
	sz = Fn8516(m, cK, eN, iv, bq)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == iv {
		eO = cJ
		eP = eN
		eQ = cK
		eR = 2
		goto o
	}
	goto fU
fV:
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+240)))
	sD = sC | 4096
	*(*uint16)(unsafe.Add(a, uint32(bo)+240)) = uint16(sD)
	m.G0 = bq + 16
	goto G
bG:
	ap = iw
	goto bH
bI:
	aG = 0
	sR = m.G1
	if sR == 2 {
		goto f0
	}
	bu = d
	ix = aG
	iy = aG
f1:
	sZ = m.G1
	if sZ == 2 {
		goto f2
	}
	iz = aG
f3:
	s6 = m.G1
	if s6 == 0 {
		goto f4
	}
	aq = ix
	cL = aG
	eU = iy
	iF = aG
	iG = aG
f5:
	s8 = m.G1
	if s8 == 0 {
		goto f6
	}
	eX = eU
f7:
	tb = m.G1
	iI = 0
	if base.B2i32(tb == iI)|base.B2i32(iz == iI) != 0 {
		goto f8
	}
f9:
	td = m.G1
	if td != 0 {
		goto ga
	}
	iJ = 1
gb:
	iK = iJ
gc:
	te = m.G1
	if te == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	to = m.G1
	if to == 1 {
		h = d
		i = aF
		j = s
		k = ap
		l = eS
		n = c
		o = bt
		p = K
		q = 16
		goto a
	}
	cM = iL
	goto bJ
f0:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 12
	sV = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(sV)))
	sW = *(*int32)(unsafe.Add(a, uint32(eT)))
	sX = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	sY = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	bu = sW
	ix = sY
	iy = sX
	goto f1
ge:
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = 0
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + 4
	tk = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bu
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(eY)+8)) = aq
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + 12
	iL = 0
	goto H
f2:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 4
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	iz = s5
	goto f3
f4:
	s7 = m.G0
	iA = s7 - 16
	m.G0 = iA
	iB = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+16))
	iD = *(*int32)(unsafe.Add(a, uint32(iB)+20))
	iE = 0
	aq = iA
	cL = iC
	eU = iE
	iF = iD
	iG = base.B2i32(iC|iD == iE)
	goto f5
f6:
	if iG != 0 {
		iK = eU
		goto gc
	}
	if cL != 0 {
		goto gf
	}
	eV = 16827979
gg:
	s9 = *(*int32)(unsafe.Add(a, uint32(bu)+148))
	if cL != 0 {
		goto gh
	}
	eW = iF
gi:
	if eW != 0 {
		goto gj
	}
	iH = -1
gk:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = iH
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = s9
	*(*int32)(unsafe.Add(a, uint32(aq))) = eV
	eX = eV
	goto f7
gf:
	eV = 16825571
	goto gg
gh:
	eW = cL
	goto gi
gj:
	ta = *(*int32)(unsafe.Add(a, uint32(eW)))
	iH = ta >> 15
	goto gk
f8:
	m.StepsLeft = b - 1
	Fn865(m, bu, 16873175, aq)
	a = m.M
	b = m.StepsLeft
	tc = m.G1
	if tc == 1 {
		goto ge
	}
	goto f9
ga:
	iJ = eX
	goto gb
gd:
	m.G0 = aq + 16
	iL = iK
	goto H
bK:
	iM = tp
	goto bL
bM:
	eZ = 0
	tr = m.G1
	if tr == 2 {
		goto gl
	}
	aH = d
	iO = eZ
gm:
	ty = m.G1
	if ty == 2 {
		goto gn
	}
	iP = eZ
gp:
	tF = m.G1
	if tF == 0 {
		goto gq
	}
	aI = iO
	e0 = eZ
gr:
	tJ = m.G1
	if tJ == 0 {
		goto gs
	}
gt:
	tM = m.G1
	iS = 0
	if base.B2i32(tM == iS)|base.B2i32(iP == iS) != 0 {
		goto gu
	}
gv:
	tO = m.G1
	if tO != 0 {
		goto gw
	}
	iT = 1
gx:
	iU = iT
gy:
	tP = m.G1
	if tP == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tZ = m.G1
	if tZ == 1 {
		h = d
		i = aF
		j = s
		k = ap
		l = cM
		n = c
		o = bt
		p = K
		q = 17
		goto a
	}
	cN = iW
	goto bN
gl:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 8
	tv = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(tv)))
	tw = *(*int32)(unsafe.Add(a, uint32(iN)))
	tx = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	aH = tw
	iO = tx
	goto gm
gA:
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = 0
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU + 4
	tV = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = aH
	*(*int32)(unsafe.Add(a, uint32(iV)+4)) = aI
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY + 8
	iW = 0
	goto I
gn:
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB - 4
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	iP = tE
	goto gp
gq:
	tG = m.G0
	iQ = tG - 16
	m.G0 = iQ
	tH = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+28))
	aI = iQ
	e0 = tI
	goto gr
gs:
	iR = 0
	if e0 == iR {
		iU = iR
		goto gy
	}
	tK = *(*int32)(unsafe.Add(a, uint32(e0)))
	tL = *(*int32)(unsafe.Add(a, uint32(aH)+148))
	*(*int32)(unsafe.Add(a, uint32(aI))) = tL
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = tK >> 15
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn865(m, aH, 16873378, aI)
	a = m.M
	b = m.StepsLeft
	tN = m.G1
	if tN == 1 {
		goto gA
	}
	goto gv
gw:
	iT = aH
	goto gx
gz:
	m.G0 = aI + 16
	iW = iU
	goto I
bO:
	iX = t0
	goto bP
bQ:
	iY = 0
	t2 = m.G1
	if t2 == 2 {
		goto gB
	}
	bv = d
	e1 = aF
	bw = s
	iZ = iY
gC:
	ub = m.G1
	if ub == 2 {
		goto gD
	}
	i0 = iY
gE:
	ui = m.G1
	if ui == 0 {
		goto gF
	}
	cP = iZ
gG:
	uk = m.G1
	i1 = 0
	if base.B2i32(uk == i1)|base.B2i32(i0 == i1) != 0 {
		goto gH
	}
	Z = cP
gI:
	un = m.G1
	if un == 0 {
		goto gJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	uz = m.G1
	if uz == 1 {
		h = d
		i = aF
		j = s
		k = ap
		l = cN
		n = c
		o = bt
		p = K
		q = 18
		goto a
	}
	bx = i3
	goto bR
gB:
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 - 16
	t6 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(t6)))
	t7 = *(*int32)(unsafe.Add(a, uint32(cO)))
	t8 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	t9 = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	ua = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	bv = t7
	e1 = t8
	bw = t9
	iZ = ua
	goto gC
gK:
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = 0
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu + 4
	uv = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bv
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = cP
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy + 16
	i3 = 0
	goto J
gD:
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue - 4
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	i0 = uh
	goto gE
gF:
	uj = *(*int32)(unsafe.Add(a, uint32(bv)+204))
	cP = uj
	goto gG
gH:
	m.StepsLeft = b - 1
	ul = Fn5759(m, cP, 49, 28)
	a = m.M
	b = m.StepsLeft
	um = m.G1
	if um == 1 {
		goto gK
	}
	Z = ul
	goto gI
gJ:
	m.StepsLeft = b - 1
	Fn5757(m, Z, 49)
	a = m.M
	b = m.StepsLeft
	yz = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+12)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = yA
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = e1
	i2 = *(*int32)(unsafe.Add(a, uint32(bv)+208))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = i2
	*(*int32)(unsafe.Add(a, uint32(bv)+208)) = i2 + 1
	uo = *(*int32)(unsafe.Add(a, uint32(Z)))
	up = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = uo&32767 | up<<15
	i3 = Z
	goto J
bS:
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	uB = *(*int32)(unsafe.Add(a, uint32(i4)+24))
	if uB != 0 {
		t = bx
		u = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i4)+24)) = bx
	t = bx
	u = c
	goto b
bU:
	uD = *(*int32)(unsafe.Add(a, uint32(d)+220))
	by = uD
	goto bV
bW:
	if by != 0 {
		fa = e2
		cX = by
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 153
	uF = *(*int32)(unsafe.Add(a, uint32(d)+128))
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	cT = uG
	goto bX
bY:
	cU = 0
	uI = m.G1
	if uI == 2 {
		goto gL
	}
	R = cT
	cV = d
	e3 = cU
	i6 = cU
	i7 = cU
	e4 = 153
gM:
	uT = m.G1
	if uT == 2 {
		goto gN
	}
	e5 = cU
gO:
	u0 = m.G1
	if u0 == 0 {
		goto gP
	}
	cW = i6
	bz = i7
gQ:
	u2 = m.G1
	if u2 == 0 {
		goto gR
	}
gS:
	u3 = m.G1
	i9 = 0
	if base.B2i32(u3 == i9)|base.B2i32(e5 == i9) != 0 {
		goto gT
	}
gU:
	u5 = m.G1
	if u5 == 0 {
		goto K
	}
gV:
	u6 = m.G1
	if u6 == 0 {
		goto gW
	}
	aK = cV
	e6 = e3
	bA = cW
gX:
	u9 = m.G1
	if u9 == 0 {
		goto gY
	}
	e7 = e6
gZ:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(e5 == 1) != 0 {
		goto g0
	}
	e8 = bA
g1:
	vd = m.G1
	if vd == 0 {
		goto g2
	}
	jd = aK
g3:
	e9 = jd
	je = e8
g4:
	vf = m.G1
	if vf == 0 {
		goto g5
	}
K:
	vg = m.G1
	if vg == 0 {
		goto g6
	}
L:
	vq = m.G1
	if vq == 1 {
		h = d
		i = cT
		j = s
		k = by
		l = cR
		n = c
		o = cS
		p = K
		q = 19
		goto a
	}
	goto bZ
gL:
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL - 24
	uM = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(uM)))
	uN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	uO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	uP = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	uQ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	uR = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	uS = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	R = uO
	cV = uN
	e3 = uS
	i6 = uQ
	i7 = uR
	e4 = uP
	goto gM
M:
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = ji
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + 4
	vm = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = jf
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = jh
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = jg
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + 24
	goto L
gN:
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW - 4
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	e5 = uZ
	goto gO
gP:
	u1 = m.G0
	i8 = u1 - 16
	m.G0 = i8
	cW = base.B2i32(1 < uint32(R))
	bz = i8
	goto gQ
gR:
	if cW != 0 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = R
	goto gS
gT:
	m.StepsLeft = b - 1
	Fn6234(m, cV, 16961101, bz)
	a = m.M
	b = m.StepsLeft
	u4 = m.G1
	if u4 == 1 {
		jf = cV
		jg = e3
		jh = cW
		ji = 0
		goto M
	}
	goto gU
gW:
	ja = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	u8 = *(*int32)(unsafe.Add(a, uint32(R)))
	aK = ja
	e6 = base.B2i32(ja != u7)
	bA = u8
	goto gX
gY:
	if e6 != 0 {
		e9 = aK
		je = bA
		goto g4
	}
	jb = aK << 1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = jb
	e7 = jb
	goto gZ
g0:
	m.StepsLeft = b - 1
	vb = Fn4504(m, bA, e7, 4, aK)
	a = m.M
	b = m.StepsLeft
	jc = 1
	vc = m.G1
	if vc == jc {
		jf = aK
		jg = e7
		jh = bA
		ji = jc
		goto M
	}
	e8 = vb
	goto g1
g2:
	*(*int32)(unsafe.Add(a, uint32(R))) = e8
	ve = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jd = ve
	goto g3
g5:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(je+e9<<2))) = e4
	goto K
g6:
	m.G0 = bz + 16
	goto L
b0:
	vs = *(*int32)(unsafe.Add(a, uint32(d)+220))
	jj = vs
	goto b1
b3:
	jk = 0
	vu = m.G1
	if vu == 2 {
		goto g7
	}
	bB = d
	fb = cX
	bC = s
	jl = jk
g8:
	vD = m.G1
	if vD == 2 {
		goto g9
	}
	jm = jk
ha:
	vK = m.G1
	if vK == 0 {
		goto hb
	}
	cZ = jl
hc:
	vM = m.G1
	jn = 0
	if base.B2i32(vM == jn)|base.B2i32(jm == jn) != 0 {
		goto hd
	}
	aa = cZ
he:
	vP = m.G1
	if vP == 0 {
		goto hf
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	v1 = m.G1
	if v1 == 1 {
		h = d
		i = fa
		j = s
		k = cX
		l = cR
		n = c
		o = cS
		p = K
		q = 20
		goto a
	}
	bD = jp
	goto b4
g7:
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx - 16
	vy = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(vy)))
	vz = *(*int32)(unsafe.Add(a, uint32(cY)))
	vA = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	vC = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bB = vz
	fb = vA
	bC = vB
	jl = vC
	goto g8
hg:
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = 0
	vU = m.G2
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = vW + 4
	vX = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bB
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = fb
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = cZ
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 + 16
	jp = 0
	goto N
g9:
	vE = m.G2
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vG - 4
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	jm = vJ
	goto ha
hb:
	vL = *(*int32)(unsafe.Add(a, uint32(bB)+204))
	cZ = vL
	goto hc
hd:
	m.StepsLeft = b - 1
	vN = Fn5759(m, cZ, 49, 28)
	a = m.M
	b = m.StepsLeft
	vO = m.G1
	if vO == 1 {
		goto hg
	}
	aa = vN
	goto he
hf:
	m.StepsLeft = b - 1
	Fn5757(m, aa, 49)
	a = m.M
	b = m.StepsLeft
	yB = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = yC
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = fb
	jo = *(*int32)(unsafe.Add(a, uint32(bB)+208))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = jo
	*(*int32)(unsafe.Add(a, uint32(bB)+208)) = jo + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	vR = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = vQ&32767 | vR<<15
	jp = aa
	goto N
b5:
	jq = *(*int32)(unsafe.Add(a, uint32(d)+128))
	v3 = *(*int32)(unsafe.Add(a, uint32(jq)+28))
	if v3 != 0 {
		t = bD
		u = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(jq)+28)) = bD
	t = bD
	u = c
	goto b
b6:
	jr = 0
	v5 = m.G1
	if v5 == 2 {
		goto hh
	}
	js = jr
	bE = d
	bF = s
	fc = ad
hi:
	we = m.G1
	if we == 2 {
		goto hj
	}
	jt = jr
hk:
	wl = m.G1
	if wl == 0 {
		goto hl
	}
	c2 = js
hm:
	wn = m.G1
	ju = 0
	if base.B2i32(wn == ju)|base.B2i32(jt == ju) != 0 {
		goto hn
	}
	N = c2
ho:
	wq = m.G1
	if wq == 0 {
		goto hp
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wC = m.G1
	if wC == 1 {
		h = d
		i = ad
		j = s
		k = ar
		l = as
		n = c
		o = at
		p = K
		q = 21
		goto a
	}
	fd = jw
	goto b7
hh:
	v6 = m.G2
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = v8 - 16
	v9 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(v9)))
	wa = *(*int32)(unsafe.Add(a, uint32(c1)))
	wb = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	wd = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	js = wd
	bE = wa
	bF = wc
	fc = wb
	goto hi
hq:
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = 0
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx + 4
	wy = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bE
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = fc
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = c2
	wz = m.G2
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	*(*int32)(unsafe.Add(a, uint32(wz))) = wB + 16
	jw = 0
	goto O
hj:
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh - 4
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	jt = wk
	goto hk
hl:
	wm = *(*int32)(unsafe.Add(a, uint32(bE)+204))
	c2 = wm
	goto hm
hn:
	m.StepsLeft = b - 1
	wo = Fn5759(m, c2, 39, 28)
	a = m.M
	b = m.StepsLeft
	wp = m.G1
	if wp == 1 {
		goto hq
	}
	N = wo
	goto ho
hp:
	j2 = 0
	*(*int64)(unsafe.Add(a, uint32(N+4))) = j2
	*(*int64)(unsafe.Add(a, uint32(N+12))) = j2
	*(*int32)(unsafe.Add(a, uint32(N+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(N))) = 9984
	yD = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = yE
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = fc
	jv = *(*int32)(unsafe.Add(a, uint32(bE)+208))
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = jv
	*(*int32)(unsafe.Add(a, uint32(bE)+208)) = jv + 1
	wr = *(*int32)(unsafe.Add(a, uint32(N)))
	ws = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(N))) = wr&32767 | ws<<15
	jw = N
	goto O
b9:
	wF = *(*int32)(unsafe.Add(a, uint32(aM)+204))
	c6 = wF
	goto ca
cb:
	m.StepsLeft = b - 1
	wH = Fn5759(m, c6, 50, 28)
	a = m.M
	b = m.StepsLeft
	wI = m.G1
	if wI == 1 {
		h = aM
		i = c4
		j = aN
		k = c6
		l = fe
		n = c5
		o = fg
		p = fh
		q = 22
		goto a
	}
	B = wH
	goto cc
cd:
	j3 = 0
	*(*int64)(unsafe.Add(a, uint32(B+4))) = j3
	*(*int64)(unsafe.Add(a, uint32(B+12))) = j3
	*(*int32)(unsafe.Add(a, uint32(B+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = 12800
	yF = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = yG
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = c4
	jy = *(*int32)(unsafe.Add(a, uint32(aM)+208))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = jy
	*(*int32)(unsafe.Add(a, uint32(aM)+208)) = jy + 1
	wK = *(*int32)(unsafe.Add(a, uint32(B)))
	wL = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(B))) = wK&32767 | wL<<15
	t = B
	u = c5
	goto b
cf:
	wN = *(*int32)(unsafe.Add(a, uint32(aO)+204))
	c9 = wN
	goto cg
ch:
	m.StepsLeft = b - 1
	wP = Fn5759(m, c9, 51, 28)
	a = m.M
	b = m.StepsLeft
	wQ = m.G1
	if wQ == 1 {
		h = aO
		i = c7
		j = aP
		k = c9
		l = fi
		n = c8
		o = fk
		p = fl
		q = 23
		goto a
	}
	C = wP
	goto ci
cj:
	j4 = 0
	*(*int64)(unsafe.Add(a, uint32(C+4))) = j4
	*(*int64)(unsafe.Add(a, uint32(C+12))) = j4
	*(*int32)(unsafe.Add(a, uint32(C+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = 13056
	yH = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = yI
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = c7
	jA = *(*int32)(unsafe.Add(a, uint32(aO)+208))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = jA
	*(*int32)(unsafe.Add(a, uint32(aO)+208)) = jA + 1
	wS = *(*int32)(unsafe.Add(a, uint32(C)))
	wT = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(C))) = wS&32767 | wT<<15
	t = C
	u = c8
	goto b
cl:
	wV = *(*int32)(unsafe.Add(a, uint32(aQ)+204))
	dc = wV
	goto cm
cn:
	m.StepsLeft = b - 1
	wX = Fn5759(m, dc, 52, 28)
	a = m.M
	b = m.StepsLeft
	wY = m.G1
	if wY == 1 {
		h = aQ
		i = da
		j = aR
		k = dc
		l = fm
		n = db
		o = fo
		p = fp
		q = 24
		goto a
	}
	D = wX
	goto co
cp:
	j5 = 0
	*(*int64)(unsafe.Add(a, uint32(D+4))) = j5
	*(*int64)(unsafe.Add(a, uint32(D+12))) = j5
	*(*int32)(unsafe.Add(a, uint32(D+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(D))) = 13312
	yJ = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = yK
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = da
	jC = *(*int32)(unsafe.Add(a, uint32(aQ)+208))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = jC
	*(*int32)(unsafe.Add(a, uint32(aQ)+208)) = jC + 1
	w0 = *(*int32)(unsafe.Add(a, uint32(D)))
	w1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(D))) = w0&32767 | w1<<15
	t = D
	u = db
	goto b
cr:
	w3 = *(*int32)(unsafe.Add(a, uint32(aS)+204))
	df = w3
	goto cs
ct:
	m.StepsLeft = b - 1
	w5 = Fn5759(m, df, 53, 28)
	a = m.M
	b = m.StepsLeft
	w6 = m.G1
	if w6 == 1 {
		h = aS
		i = dd
		j = aT
		k = df
		l = fq
		n = de
		o = fs
		p = ft
		q = 25
		goto a
	}
	E = w5
	goto cu
cv:
	j6 = 0
	*(*int64)(unsafe.Add(a, uint32(E+4))) = j6
	*(*int64)(unsafe.Add(a, uint32(E+12))) = j6
	*(*int32)(unsafe.Add(a, uint32(E+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(E))) = 13568
	yL = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = yM
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = dd
	jE = *(*int32)(unsafe.Add(a, uint32(aS)+208))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = jE
	*(*int32)(unsafe.Add(a, uint32(aS)+208)) = jE + 1
	w8 = *(*int32)(unsafe.Add(a, uint32(E)))
	w9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(E))) = w8&32767 | w9<<15
	t = E
	u = de
	goto b
cx:
	dg = 0
	xb = m.G0
	fw = xb - 16
	if 174 < uint32(bG) {
		goto hr
	}
	bI = bG
hs:
	if bI == 0 {
		fA = dg
		goto P
	}
	xc = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(xc) <= uint32(bI) {
		fA = dg
		goto P
	}
	fx = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = fx
	jK = fx + 20
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(fx+16))))
	if xd&1 == 0 {
		goto ht
	}
	fy = jK
hu:
	jL = int32(uint32(bI) >> 9)
	xf = *(*int32)(unsafe.Add(a, uint32(fy)))
	if uint32(xf) <= uint32(jL) {
		dh = dg
		goto Q
	}
	xg = *(*int32)(unsafe.Add(a, uint32(fy+4)))
	fz = *(*int32)(unsafe.Add(a, uint32(xg+jL<<2)))
	if fz == 0 {
		dh = dg
		goto Q
	}
	jM = fz + 20
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(fz+16))))
	if xh&1 != 0 {
		goto hv
	}
	xi = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = xi
hw:
	dh = jN + bI&511<<3 + 8
Q:
	*(*int32)(unsafe.Add(a, uint32(fw)+8)) = fw + 12
	if dh == 0 {
		goto hx
	}
	xj = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	fA = xj
P:
	jO = fA
hy:
	*(*int32)(unsafe.Add(a, uint32(bH))) = jO
	goto cy
hr:
	bI = int32(uint32(bG) >> 4)
	goto hs
ht:
	xe = *(*int32)(unsafe.Add(a, uint32(jK)))
	fy = xe
	goto hu
hv:
	jN = jM
	goto hw
hx:
	jO = 0
	goto hy
cz:
	fB = 0
	xl = m.G1
	if xl == 2 {
		goto hz
	}
	bK = fu
	di = 16796680
	bL = bH
	jP = fB
	fC = fB
hA:
	xv = m.G1
	if xv == 2 {
		goto hB
	}
	dj = fB
hC:
	xC = m.G1
	if xC == 0 {
		goto hD
	}
	bM = jP
hE:
	xE = m.G1
	jQ = 0
	if base.B2i32(xE == jQ)|base.B2i32(dj == jQ) != 0 {
		goto hF
	}
	dk = di
hG:
	xH = m.G1
	if xH == 0 {
		goto hH
	}
	bN = bL
	dl = fC
hI:
	xK = m.G1
	if bN != 0 {
		goto hJ
	}
	jR = 1
hK:
	if jR != 0 {
		goto hL
	}
	fF = bN
hM:
	xP = m.G1
	if xP == 0 {
		goto hN
	}
hO:
	xQ = m.G1
	if base.B2i32(xQ == 0)|base.B2i32(dj == 2) != 0 {
		goto hP
	}
hQ:
	xT = m.G1
	if xT == 0 {
		goto hR
	}
R:
	x5 = m.G1
	if x5 == 1 {
		h = fu
		i = bG
		j = jF
		k = fv
		l = jG
		n = bH
		o = jI
		p = jJ
		q = 26
		goto a
	}
	goto cA
hz:
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo - 20
	xp = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(xp)))
	xq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	xr = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	xs = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	xt = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	xu = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bK = xq
	di = xu
	bL = xr
	jP = xs
	fC = xt
	goto hA
p:
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xX))) = fJ
	xY = m.G2
	xZ = m.G2
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	*(*int32)(unsafe.Add(a, uint32(xY))) = x0 + 4
	x1 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bK
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = fI
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 + 20
	goto R
hB:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 4
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	dj = xB
	goto hC
hD:
	xD = m.G0
	fD = xD - 16
	m.G0 = fD
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = bL
	bM = fD
	goto hE
hF:
	m.StepsLeft = b - 1
	xF = Fn7338(m, di, bL)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == 1 {
		fG = di
		fH = bL
		fI = fC
		fJ = 0
		goto p
	}
	dk = xF
	goto hG
hH:
	xI = *(*int32)(unsafe.Add(a, uint32(bK)+256))
	xJ = *(*int32)(unsafe.Add(a, _consts[26]))
	bN = xJ
	dl = xI
	goto hI
hJ:
	jR = xK
	goto hK
hL:
	xL = m.G1
	if base.B2i32(xL == 0)|base.B2i32(dj == 1) != 0 {
		goto hS
	}
	fE = bN
hT:
	xO = m.G1
	if xO == 0 {
		goto hU
	}
hV:
	fF = fE
	goto hM
hS:
	m.StepsLeft = b - 1
	xM = Fn7829(m, 16823604, 13)
	a = m.M
	b = m.StepsLeft
	jS = 1
	xN = m.G1
	if xN == jS {
		fG = dk
		fH = bN
		fI = dl
		fJ = jS
		goto p
	}
	fE = xM
	goto hT
hU:
	*(*int32)(unsafe.Add(a, _consts[26])) = fE
	goto hV
hN:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dk
	goto hO
hP:
	jT = 1
	m.StepsLeft = b - 1
	xR = Fn8516(m, dl, fF, jT, bM)
	a = m.M
	b = m.StepsLeft
	xS = m.G1
	if xS == jT {
		fG = dk
		fH = fF
		fI = dl
		fJ = 2
		goto p
	}
	goto hQ
hR:
	xU = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+240)))
	xV = xU | 4096
	*(*uint16)(unsafe.Add(a, uint32(bK)+240)) = uint16(xV)
	m.G0 = bM + 16
	goto R
cB:
	jU = fv
	goto cC
cD:
	m.G0 = u + 16
	m.StepsLeft = b
	return t
}
func Fn2334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, k1, k2, k3, k4, k5, h, k6, k7, k8, k9, la, lb, lc, ld, le int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, c7, c8, eK, g0, g1, g2, g3, eL, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ly int32
	var lz, lA, lB, lC, lD, lE, ho, lF, lG, hp, hq, lH, eM, eN, c9, lI int32
	var lJ, hr, eO, eP, eQ, hs, ht, lK, hu, hv, eR, eS, hw, hx, lL, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, eT, da, eU, eV, eW int32
	var eX, hK, eY, eZ, hL, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, lM, hM, db, fk, lN, hN, d int32
	var j, k, l, n, p, hO, fl, ce, c, bP, e, a3, bh, f, a4, a5 int32
	var v, bJ, bQ, g, as, w, q, o, r, a6, a7, s, t, lO, hP, lP int32
	var dc, lQ, cf, hQ, fm, dd, fn, cg, de, hR, fo, lR, hS, hT, fp, fq int32
	var bX, bY, df, lS, hU, fr, bZ, hV, lT, hW, lU, hX, fs, hY, hZ, ch int32
	var ci, cj, ck, lV, lW, dg, bi, dh, ft, bK, bL, lX, lY, lZ, h0, h1 int32
	var l6, l7, h2, be, l8, di, l9, dj, cl, ma, mb, h3, mc, dk, md, h4 int32
	var h5, h6, dl, me, fu, mf, fv, cm, mg, h7, mh, h8, h9, fw, mi, mj int32
	var mk, ia, ib, an, ml, ic, mm, dm, dn, do, mn, id, ie, ig, cn, dp int32
	var ih, ii, ij, co, cp, cq, fx, ik, cr, mo, dq, b0, b1, mp, fy, il int32
	var dr, ds, im, in, b2, io, mq, dt, du, dv, mr, ms, mt, fz, dw, ip int32
	var fA, iq, fB, ir, mu, is, it, iu, fC, dx, dy, dz, dA, mv, mw, dB int32
	var dC, dD, cs, dE, iv, mx, ct, b3, cu, dF, dG, dH, dI, dJ, my, iw int32
	var mz, mA, mB, fD, mC, fE, mD, ix, iy, b4, iz, iA, iB, iC, iD, fF int32
	var fG, fH, mE, dK, iE, iF, iG, iH, mF, mG, iI, iJ, bR, iK, cv, cw int32
	var cx, cy, cz, cA, cB, cC, mH, iL, iM, iN, dL, dM, mI, mJ, mK, fI int32
	var mL, iO, fJ, iP, A, iQ, fK, iR, fL, fM, fN, aq, ar, mM, fO, mN int32
	var iS, mO, dN, aj, u, mP, mQ, fP, iT, iU, iV, cD, dO, iW, cE, b5 int32
	var fQ, iX, dP, mR, mS, mT, mU, dQ, mV, mW, mX, mY, iY, mZ, m0, dR int32
	var dS, m1, m2, m3, fR, m4, iZ, fS, i0, m5, i1, i2, dT, i3, i4, i5 int32
	var i6, i7, i8, i9, cF, ao, at, au, dU, av, m6, dV, m7, m8, m9, na int32
	var ja, nb, nc, nd, dW, dX, ne, nf, fT, aw, ng, nh, dY, ni, nj, dZ int32
	var nk, nl, jb, nm, d0, nn, b6, no, jc, np, nq, jd, nr, ns, d1, fU int32
	var nt, je, nu, d2, a8, nv, nw, nx, ny, jf, nz, jg, nA, cG, nB, jh int32
	var nC, nD, nE, nF, nG, d3, nH, nI, d4, nJ, nK, nL, fV, nM, nN, nO int32
	var nP, nQ, ji, jj, jk, d5, nR, nS, cH, nT, nU, nV, jl, jm, jn, jo int32
	var jp, jq, fW, d6, jr, js, jt, ju, jv, d7, jw, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, nW, jM, jN, cI, jO, jP int32
	var jQ, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, nX int32
	var fX, jR, fY, cJ, fZ, f0, d8, f1, f2, jS, f3, f4, f5, f6, f7, f8 int32
	var d9, f9, ga, gb, gc, gd, ge, ea, cK, gf, gg, jT, gh, gi, gj, gk int32
	var nY, jU, jV, jW, jX, jY, nZ, eb, gl, jZ, gm, j0, j1, j2, j3, gn int32
	var j4, n0, n1, j5, j6, j7, j8, j9, ka, ec, n2, n3, gp, gq, gr, kb int32
	var n4, n5, n6, kc, kd, n7, ed, n8, ke, kf, kg, ai, ap, a9, ba, bb int32
	var bf, kh, cL, gs, B, cM, z, cN, cO, C, ee, bc, bj, ef, cP, bk int32
	var bl, bg, bm, bn, bo, bp, bq, br, n9, gt, gu, oa, bM, ob, cQ, gv int32
	var gw, ki, kj, cR, gx, cS, gy, cT, bS, cU, oc, od, oe, eg, of, gz int32
	var cV, eh, ei, kk, kl, og, km, oh, cW, cX, cY, gA, gB, gC, gD, gE int32
	var gF, ej, oi, ek, gG, el, em, en, eo, ep, eq, oj, ok, ol, kn, om int32
	var er, cZ, bT, b7, b8, al, am, bN, b9, on, oo, op, gH, oq, ko, or int32
	var os, es, ot, ou, ov, ak, ow, et, ox, kp, gI, gJ, gK, eu, oy, kq int32
	var oz, kr, ev, gL, bU, ca, cb, oA, oB, oC, ew, ex, oD, oE, ks, gM int32
	var oF, ey, oG, oH, oI, oJ, bV, ez, bW, oK, kt, oL, oM, ku, c0, oN int32
	var kv, gN, oO, kw, oP, oQ, oR, oS, oT, eA, oU, oV, oW, oX, eB, cc int32
	var gO, kx, oY, oZ, o0, o1, o2, o3, o4, ky, o5, o6, kz, kA, kB, o7 int32
	var gP, gQ, gR, o8, gS, o9, pa, kC, pb, kD, pc, gT, pd, kE, gU, pe int32
	var pf, kF, pg, kG, eC, ph, pi, pj, pk, pl, pm, pn, eD, po, pp, pq int32
	var kH, pr, eE, ps, kI, kJ, gV, pt, kK, eF, pu, kL, kM, kN, c1, c2 int32
	var c3, pv, pw, px, kO, bs, bt, bu, bv, bw, py, ax, pz, pA, pB, kP int32
	var pC, kQ, pD, c4, bx, pE, kR, pF, pG, pH, pI, pJ, eG, pK, pL, eH int32
	var pM, pN, pO, gW, pP, pQ, kS, pR, pS, kT, kU, kV, kW, gX, pT, pU int32
	var eI, pV, pW, by, bz, bA, bB, bC, bD, bE, bF, bG, pX, kX, bO, pY int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, pZ, p0, p1 int32
	var p2, p3, p4, i, p5, p6, p7 int32
	var p8, kY, gY, x, kZ, a2, gZ, bd, cd, p9, c5, k0, eJ, c6, bH, bI int64
	var ah int64
	_, _, _, _ = nN, nP, pQ, pR
	y = 0
	k1 = m.G1
	if k1 == 2 {
		goto t
	}
	c7 = l0
	c8 = l1
	eK = l2
	g0 = l3
	g1 = l4
	g2 = l5
	g3 = y
	eL = y
	g4 = y
	g5 = y
	g6 = y
	g7 = y
	g8 = y
	g9 = y
	ha = y
	hb = y
	hc = y
	hd = y
	he = y
	hf = y
	hg = y
	hh = y
	hi = y
	hj = y
	hk = y
	hl = y
	hm = y
	hn = y
	kY = 0
u:
	ly = m.G1
	if ly == 2 {
		goto v
	}
	ho = y
w:
	lF = m.G1
	if lF == 0 {
		goto x
	}
	eM = g3
	eN = g7
	c9 = ha
y:
	lI = m.G1
	if lI == 0 {
		goto z
	}
	hy = eM
	hz = eL
	hA = g6
	hB = g8
	hC = he
	hD = hf
	hE = hg
	hF = hh
	hG = hi
	hH = hj
	hI = hm
	hJ = hn
A:
	eT = c7
	da = c8
	eU = eK
	eV = g0
	eW = g1
	eX = g2
	hK = hy
	eY = hz
	eZ = g4
	hL = g5
	e0 = hA
	e1 = eN
	e2 = hB
	e3 = g9
	e4 = c9
	e5 = hb
	e6 = hc
	e7 = ho
	e8 = hd
	e9 = hC
	fa = hD
	fb = y
	fc = hE
	fd = hF
	fe = hG
	ff = hH
	fg = hk
	fh = hl
	fi = hI
	fj = hJ
	gY = kY
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = m.G1
	if lM == 0 {
		goto C
	}
	db = hK
	fk = hL
D:
	lN = m.G1
	if db != 0 {
		goto E
	}
	hN = 1
F:
	if hN != 0 {
		goto G
	}
	fY = eT
	cJ = da
	fZ = eU
	f0 = eV
	d8 = eW
	f1 = eX
	f2 = db
	jS = eY
	f3 = eZ
	f4 = fk
	f5 = e0
	f6 = e1
	f7 = e2
	f8 = e3
	d9 = e4
	f9 = e5
	ga = e6
	gb = e7
	gc = e8
	gd = e9
	ge = fa
	ea = fb
	cK = fc
	gf = fd
	gg = fe
	jT = ff
	gh = fg
	gi = fh
	gj = fi
	gk = fj
	gZ = gY
H:
	nY = m.G1
	if nY == 0 {
		goto I
	}
	jW = jS
	jX = cK
	jY = jT
J:
	nZ = m.G1
	if nZ == 0 {
		goto K
	}
	ke = f2
	kf = f4
	kg = ga
L:
	ai = fY
	ap = cJ
	a9 = fZ
	ba = f0
	bb = d8
	bf = f1
	kh = ke
	cL = jW
	gs = f3
	B = kf
	cM = f5
	z = f6
	cN = f7
	cO = f8
	C = d9
	ee = f9
	bc = kg
	bj = gb
	ef = gc
	cP = gd
	bk = ge
	bl = jX
	bg = gf
	bm = gg
	bn = jY
	bo = gh
	bp = gi
	bq = gj
	br = gk
	bd = gZ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = m.G1
	if n9 == 0 {
		goto N
	}
	gu = kh
O:
	oa = m.G1
	if oa == 0 {
		goto P
	}
	er = gu
	cZ = cL
	bT = gs
	b7 = cM
	b8 = cN
	al = cO
	am = ee
	bN = ef
	b9 = cP
Q:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(bj == 12) != 0 {
		goto R
	}
	gH = er
S:
	oq = m.G1
	if oq == 0 {
		goto T
	}
	es = gH
U:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(bj == 13) != 0 {
		goto V
	}
	ak = cZ
W:
	ow = m.G1
	if ow != 0 {
		goto X
	}
	et = base.B2i32(ak == 0)
Y:
	ox = m.G1
	if ox == 0 {
		goto Z
	}
	ev = et
	gL = bT
	bU = b7
	ca = b8
	cb = b9
aa:
	oA = m.G1
	if oA == 0 {
		goto ab
	}
	ew = ev
	ex = gL
ac:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(bj == 14) != 0 {
		goto ad
	}
ae:
	ks = ew
	gM = ex
af:
	oF = m.G1
	if oF != 0 {
		goto ag
	}
	ey = base.B2i32(a9 == 0)
ah:
	oG = m.G1
	if oG == 0 {
		goto ai
	}
	bV = ey
	ez = gM
	bW = bN
	c5 = bd
aj:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(bj == 15) != 0 {
		goto ak
	}
al:
	oM = m.G1
	if oM == 0 {
		goto am
	}
	c0 = ez
	eJ = c5
an:
	oN = m.G1
	if oN == 0 {
		goto ao
	}
	gN = bV
ap:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(bj == 16) != 0 {
		goto aq
	}
	eE = gN
ar:
	ps = m.G1
	if ps == 0 {
		goto as
	}
	kJ = eE
at:
	gV = kJ
n:
	pt = m.G1
	if pt == 0 {
		goto au
	}
	kM = gV
	kN = c0
av:
	c1 = kM
	c2 = kN
	c3 = bW
	c6 = eJ
f:
	pv = m.G1
	if pv == 0 {
		goto aw
	}
ax:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(bj == 17) != 0 {
		goto ay
	}
az:
	kO = c1
	bs = c2
	bt = bU
	bu = ca
	bv = c3
	bw = cb
	bH = c6
aA:
	py = m.G1
	if py == 0 {
		goto aB
	}
	c4 = kO
	bx = ak
aC:
	pE = m.G1
	if c4 != 0 {
		goto aD
	}
	kR = 1
aE:
	if kR != 0 {
		goto aF
	}
aG:
	pI = m.G1
	if pI == 0 {
		goto aH
	}
	eG = c4
aI:
	pK = m.G1
	if pK == 0 {
		goto aJ
	}
	eH = eG
aK:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(bj == 19) != 0 {
		goto aL
	}
	gW = eH
aM:
	pP = m.G1
	if pP == 0 {
		goto aN
	}
	kU = gW
	kV = bs
aO:
	kW = kU
	gX = kV
aP:
	pT = m.G1
	if pT == 0 {
		goto aQ
	}
	eI = kW
aR:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(bj == 20) != 0 {
		goto aS
	}
aT:
	by = eI
	bz = bx
	bA = gX
	bB = bt
	bC = bu
	bD = al
	bE = am
	bF = bv
	bG = bw
	bI = bH
c:
	pX = m.G1
	if pX == 0 {
		goto aU
	}
aV:
	bO = C
d:
	pY = m.G1
	if pY == 0 {
		goto aW
	}
aX:
	m.StepsLeft = b
	return
t:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 120
	k5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(h)))
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	la = *(*int32)(unsafe.Add(a, uint32(h)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	lc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ld = *(*int32)(unsafe.Add(a, uint32(h)+32))
	le = *(*int32)(unsafe.Add(a, uint32(h)+36))
	lf = *(*int32)(unsafe.Add(a, uint32(h)+40))
	lg = *(*int32)(unsafe.Add(a, uint32(h)+44))
	lh = *(*int32)(unsafe.Add(a, uint32(h)+48))
	li = *(*int32)(unsafe.Add(a, uint32(h)+52))
	lj = *(*int32)(unsafe.Add(a, uint32(h)+56))
	lk = *(*int32)(unsafe.Add(a, uint32(h)+60))
	ll = *(*int32)(unsafe.Add(a, uint32(h)+64))
	lm = *(*int32)(unsafe.Add(a, uint32(h)+68))
	ln = *(*int32)(unsafe.Add(a, uint32(h)+72))
	lo = *(*int32)(unsafe.Add(a, uint32(h)+76))
	lp = *(*int32)(unsafe.Add(a, uint32(h)+80))
	lq = *(*int32)(unsafe.Add(a, uint32(h)+84))
	lr = *(*int32)(unsafe.Add(a, uint32(h)+88))
	ls = *(*int32)(unsafe.Add(a, uint32(h)+92))
	lt = *(*int32)(unsafe.Add(a, uint32(h)+96))
	lu = *(*int32)(unsafe.Add(a, uint32(h)+100))
	p8 = *(*int64)(unsafe.Add(a, uint32(h)+104))
	lv = *(*int32)(unsafe.Add(a, uint32(h)+112))
	lw = *(*int32)(unsafe.Add(a, uint32(h)+116))
	lx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c7 = k6
	c8 = lx
	eK = k7
	g0 = k8
	g1 = k9
	g2 = la
	g3 = lb
	eL = lc
	g4 = ld
	g5 = le
	g6 = lf
	g7 = lg
	g8 = lh
	g9 = lk
	ha = lj
	hb = ll
	hc = ln
	hd = li
	he = lm
	hf = lo
	hg = lp
	hh = lq
	hi = lr
	hj = ls
	hk = lt
	hl = lu
	hm = lv
	hn = lw
	kY = p8
	goto u
a:
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = ag
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 4
	p4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+116)) = af
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 120
	m.StepsLeft = b
	return
v:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	ho = lE
	goto w
x:
	lG = m.G0
	hp = lG - 16
	m.G0 = hp
	hq = *(*int32)(unsafe.Add(a, uint32(c7)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+33)))
	eM = base.B2i32(lH&64 == 0)
	eN = hq
	c9 = hp
	goto y
z:
	if eM != 0 {
		bO = c9
		goto d
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+43)))
	if lJ != 0 {
		bO = c9
		goto d
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(c7)+27)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(c8)+60))
	if eP == 0 {
		goto aY
	}
	eQ = eO + 12
	hs = -1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = hs + 1
	lK = *(*int32)(unsafe.Add(a, uint32(eQ)))
	hu = eQ + 16
	if lK != eP {
		eQ = hu
		hs = ht
		goto aZ
	}
	hv = hu
	eR = ht
a0:
	eS = 1
	hw = eR << 4
	hx = hw + eO
	lL = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = hx
	hz = hv
	hA = eP
	hB = hr
	hC = eO
	hD = eR
	hE = eS
	hF = hr & eS
	hG = lL
	hH = 0
	hI = eK + eS
	hJ = hw
	goto A
aY:
	hv = eL
	eR = -32768
	goto a0
C:
	hM = *(*int32)(unsafe.Add(a, uint32(da)+48))
	db = base.B2i32(hM == 0)
	fk = hM
	goto D
E:
	hN = lN
	goto F
G:
	d = eT
	j = da
	k = eU
	l = eV
	n = eW
	p = eX
	hO = db
	fl = eY
	ce = eZ
	c = fk
	bP = e0
	e = e1
	a3 = e2
	bh = e3
	f = e4
	a4 = e5
	a5 = e6
	v = e7
	bJ = e8
	bQ = e9
	g = fa
	as = fb
	w = fc
	q = fd
	o = fe
	r = ff
	a6 = fg
	a7 = fh
	s = fi
	t = fj
	x = gY
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = m.G1
	if lO == 0 {
		goto a2
	}
	dc = hO
a3:
	lQ = m.G1
	if lQ == 0 {
		goto a4
	}
	dg = dc
	bi = fl
	dh = ce
	ft = bP
	bK = bJ
	bL = bQ
a5:
	lX = m.G1
	if lX|dg == 0 {
		goto a6
	}
	lZ = m.G1
	h0 = 0
	if base.B2i32(lZ == h0)|base.B2i32(v == h0) != 0 {
		goto a7
	}
	h2 = ft
a8:
	be = h2
a9:
	l8 = m.G1
	if l8 != 0 {
		goto ba
	}
	di = base.B2i32(be == 0)
bb:
	l9 = m.G1
	if l9 == 0 {
		goto bc
	}
	dj = di
	cl = dh
bd:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(v == 1) != 0 {
		goto be
	}
	dk = dj
bf:
	md = m.G1
	if md == 0 {
		goto bg
	}
	h5 = dk
bh:
	h6 = h5
	dl = cl
bi:
	me = m.G1
	if me == 0 {
		goto bj
	}
	fv = h6
	cm = bh
bk:
	mg = m.G1
	if mg == 0 {
		goto bl
	}
	fw = fv
bm:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(v == 2) != 0 {
		goto bn
	}
	ia = cm
bo:
	ib = fw
	an = ia
bp:
	ml = m.G1
	if ml == 0 {
		goto bq
	}
	dm = ib
	dn = bi
	do = dl
br:
	mn = m.G1
	if mn == 0 {
		goto bs
	}
	ie = dm
	ig = a4
	cn = a6
	dp = a7
bt:
	ih = ie
	ii = dn
	ij = do
	co = be
	cp = a3
	cq = ig
	fx = a5
	ik = bK
	cr = bL
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = m.G1
	if mo == 0 {
		goto bv
	}
	ct = ih
	b3 = ii
	cu = ij
	dF = co
	dG = cp
	dH = fx
	dI = ik
	dJ = cr
bw:
	my = m.G1
	if cu != 0 {
		goto bx
	}
	iw = 1
by:
	if iw != 0 {
		goto bz
	}
	fE = ct
bA:
	mD = m.G1
	if mD == 0 {
		goto bB
	}
	iA = b3
	iB = cu
	iC = dI
bC:
	iD = fE
	fF = iA
	fG = iB
	fH = iC
bD:
	mE = m.G1
	if mE == 0 {
		goto bE
	}
	iG = iD
	iH = cq
bF:
	mF = m.G1
	if mF == 0 {
		goto bG
	}
	iI = fF
bH:
	iJ = iG
	bR = iI
	iK = fG
	cv = dF
	cw = dG
	cx = iH
	cy = dH
	cz = fH
	cA = dJ
	cB = cn
	cC = dp
bI:
	mH = m.G1
	if mH == 0 {
		goto bJ
	}
	dL = iJ
	dM = iK
bK:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(v == 4) != 0 {
		goto bL
	}
	fI = dL
bM:
	mL = m.G1
	if mL == 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = fI
		aF = bR
		aG = dM
		aH = c
		aI = cv
		aJ = e
		aK = cw
		aL = an
		aM = f
		aN = cx
		aO = cy
		aP = v
		aQ = cz
		aR = cA
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = cB
		aZ = cC
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	iO = fI
	fJ = bR
	iP = dM
	A = cv
	iQ = cw
	fK = an
	iR = cx
	fL = cy
	fM = cz
	fN = cA
	aq = cB
	ar = cC
bN:
	mM = m.G1
	if mM == 0 {
		goto bO
	}
	dN = iO
	aj = iP
	u = iR
bP:
	mP = m.G1
	if mP == 0 {
		goto bQ
	}
	iT = dN
	iU = fJ
	iV = iQ
	cD = fK
	dO = fM
	iW = fN
bR:
	cE = iT
	b5 = iU
	fQ = iV
	iX = fL
	dP = iW
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = m.G1
	if mR == 0 {
		goto bT
	}
	dQ = iX
bU:
	mV = m.G1
	if mV == 0 {
		goto bV
	}
	dR = fQ
	dS = dQ
bW:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(v == 5) != 0 {
		goto bX
	}
	fR = dR
bY:
	m4 = m.G1
	if m4 != 0 {
		goto bZ
	}
	iZ = base.B2i32(fR == 2)
b0:
	fS = iZ
	i0 = dS
b1:
	m5 = m.G1
	if m5 == 0 {
		goto b2
	}
	i5 = cE
	i6 = b5
	i7 = i0
	i8 = dP
b3:
	i9 = i5
	cF = i6
	ao = fS
	at = cD
	au = i7
	dU = dO
	av = i8
b4:
	m6 = m.G1
	if m6 != 0 {
		goto b5
	}
	dV = base.B2i32(g == 1)
b6:
	m7 = m.G1
	if m7 == 0 {
		goto b7
	}
	dW = dV
	dX = dU
b8:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(v == 6) != 0 {
		goto b9
	}
ca:
	fT = dW
	aw = dX
o:
	ng = m.G1
	if ng == 0 {
		goto cb
	}
	dY = fT
cc:
	ni = m.G1
	if ni == 0 {
		goto cd
	}
	dZ = dY
ce:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(v == 7) != 0 {
		goto cf
	}
cg:
	jb = dZ
ch:
	nm = m.G1
	if nm != 0 {
		goto ci
	}
	d0 = base.B2i32(l == 0)
cj:
	nn = m.G1
	if nn == 0 {
		goto ck
	}
	d1 = d0
	fU = cF
cl:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(v == 8) != 0 {
		goto cm
	}
cn:
	d2 = d1
	a8 = fU
g:
	nv = m.G1
	if nv == 0 {
		goto co
	}
	cG = d2
cp:
	nB = m.G1
	if cG != 0 {
		goto cq
	}
	jh = 1
cr:
	if jh != 0 {
		goto cs
	}
ct:
	nF = m.G1
	if nF == 0 {
		goto cu
	}
	d3 = cG
cv:
	nH = m.G1
	if nH == 0 {
		goto cw
	}
	d4 = d3
cx:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(v == 10) != 0 {
		goto cy
	}
	fV = a8
cz:
	nM = m.G1
	if nM == 0 {
		goto cA
	}
	jj = d4
cB:
	jk = jj
	d5 = fV
cC:
	nR = m.G1
	if nR == 0 {
		goto cD
	}
	cH = jk
cE:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(v == 11) != 0 {
		goto cF
	}
cG:
	nV = m.G1
	if nV == 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = cH
		aF = d5
		aG = aj
		aH = c
		aI = A
		aJ = e
		aK = ao
		aL = at
		aM = f
		aN = u
		aO = au
		aP = v
		aQ = aw
		aR = av
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = aq
		aZ = ar
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	jl = d
	jm = j
	jn = k
	jo = l
	jp = n
	jq = p
	fW = cH
	d6 = d5
	jr = aj
	js = c
	jt = A
	ju = e
	jv = ao
	d7 = at
	jw = f
	jx = u
	jy = au
	jz = v
	jA = aw
	jB = av
	jC = g
	jD = as
	jE = w
	jF = q
	jG = o
	jH = r
	jI = aq
	jJ = ar
	jK = s
	jL = t
	kZ = x
cH:
	nW = m.G1
	if nW == 0 {
		goto cI
	}
	jO = d6
	jP = jr
	jQ = jA
cJ:
	ay = jl
	az = jm
	aA = jn
	aB = jo
	aC = jp
	aD = jq
	aE = fW
	aF = jO
	aG = jP
	aH = js
	aI = jt
	aJ = ju
	aK = jv
	aL = d7
	aM = jw
	aN = jx
	aO = jy
	aP = jz
	aQ = jQ
	aR = jB
	aS = jC
	aT = jD
	aU = jE
	aV = jF
	aW = jG
	aX = jH
	aY = jI
	aZ = jJ
	a0 = jK
	a1 = jL
	a2 = kZ
b:
	nX = m.G1
	if nX == 0 {
		goto cK
	}
	jR = aH
cL:
	fY = ay
	cJ = az
	fZ = aA
	f0 = aB
	d8 = aC
	f1 = aD
	f2 = aE
	jS = aF
	f3 = aG
	f4 = jR
	f5 = aI
	f6 = aJ
	f7 = aK
	f8 = aL
	d9 = aM
	f9 = aN
	ga = aO
	gb = aP
	gc = aQ
	gd = aR
	ge = aS
	ea = aT
	cK = aU
	gf = aV
	gg = aW
	jT = aX
	gh = aY
	gi = aZ
	gj = a0
	gk = a1
	gZ = a2
	goto H
a2:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hP
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	dc = base.B2i32(r != lP)
	goto a3
a4:
	if dc != 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = dc
		aF = fl
		aG = ce
		aH = c
		aI = bP
		aJ = e
		aK = a3
		aL = bh
		aM = f
		aN = a4
		aO = a5
		aP = v
		aQ = bJ
		aR = bQ
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = a6
		aZ = a7
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	if n == 0 {
		ch = ce
		ci = bP
		cj = bJ
		ck = bQ
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if hQ == 0 {
		goto cM
	}
	if cf == 0 {
		fp = cf
		fq = bP
		bX = bJ
		bY = bQ
		goto h
	}
	fm = hQ
	dd = cf
	fn = bJ
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	hR = base.B2i32(cg != de)
	if hR == 0 {
		goto cO
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[29]))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[29]))))
	if fo != lR {
		fp = dd
		fq = cg
		bX = fo
		bY = de
		goto h
	}
	hS = fo
cP:
	hT = 1
	fm = fm + hT
	dd = dd + hT
	fn = hS
	goto cN
e:
	lV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	dg = base.B2i32(lW&1 == 0)
	bi = lV
	dh = ch
	ft = ci
	bK = cj
	bL = ck
	goto a5
h:
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lS = base.B2i32(df <= 0)
	if df <= 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = df
		aF = fp
		aG = lS
		aH = c
		aI = fq
		aJ = e
		aK = a3
		aL = bh
		aM = f
		aN = a4
		aO = a5
		aP = v
		aQ = bX
		aR = bY
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = a6
		aZ = a7
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	hU = df
	fr = c + 36
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(fr)))
	hV = *(*int32)(unsafe.Add(a, uint32(bZ<<2+n)))
	lT = base.B2i32(0 <= hV)
	if 0 <= hV {
		ch = lT
		ci = bZ
		cj = bX
		ck = bY
		goto e
	}
	if p != 0 {
		goto cR
	}
cS:
	hX = fr + 8
	fs = hU - 1
	hY = 0
	hZ = base.B2i32(fs == hY)
	if hZ == hY {
		hU = fs
		fr = hX
		goto cQ
	}
	ay = d
	az = j
	aA = k
	aB = l
	aC = n
	aD = p
	aE = fs
	aF = hX
	aG = hZ
	aH = c
	aI = bZ
	aJ = e
	aK = a3
	aL = bh
	aM = f
	aN = a4
	aO = a5
	aP = v
	aQ = bX
	aR = bY
	aS = g
	aT = as
	aU = w
	aV = q
	aW = o
	aX = r
	aY = a6
	aZ = a7
	a0 = s
	a1 = t
	a2 = x
	goto b
cM:
	if cf == 0 {
		ch = ce
		ci = bP
		cj = bJ
		ck = bQ
		goto e
	}
	fp = cf
	fq = bP
	bX = bJ
	bY = bQ
	goto h
cO:
	if cg != 0 {
		hS = fn
		goto cP
	}
	ch = hR
	ci = cg
	cj = fn
	ck = de
	goto e
cR:
	hW = int32(*(*int16)(unsafe.Add(a, uint32(j)+32)))
	lU = base.B2i32(bZ == hW)
	if bZ == hW {
		ch = lU
		ci = bZ
		cj = bX
		ck = bY
		goto e
	}
	goto cS
a6:
	m.StepsLeft = b - 1
	lY = Fn1771(m, e, bi, o)
	a = m.M
	b = m.StepsLeft
	be = lY
	goto a9
a7:
	h1 = 0
	m.StepsLeft = b - 1
	l6 = Fn1759(m, d, h1, bi, o)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = dg
		K = bi
		L = dh
		N = c
		O = ft
		P = e
		Q = a3
		R = bh
		S = f
		T = a4
		U = a5
		V = bK
		W = bL
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = a6
		ad = a7
		ae = s
		af = t
		ah = x
		ag = h1
		goto a
	}
	h2 = l6
	goto a8
ba:
	di = dg
	goto bb
bc:
	if di != 0 {
		h6 = di
		dl = dh
		goto bi
	}
	dj = f + 12
	cl = f + 8
	goto bd
be:
	m.StepsLeft = b - 1
	mb = Fn2359(m, d, be, c, dj, cl)
	a = m.M
	b = m.StepsLeft
	h3 = 1
	mc = m.G1
	if mc == h3 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = dj
		K = bi
		L = cl
		N = c
		O = be
		P = e
		Q = a3
		R = bh
		S = f
		T = a4
		U = a5
		V = bK
		W = bL
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = a6
		ad = a7
		ae = s
		af = t
		ah = x
		ag = h3
		goto a
	}
	dk = mb
	goto bf
bg:
	h4 = base.B2i32(dk == 0)
	if dk == 0 {
		iO = h4
		fJ = bi
		iP = cl
		A = be
		iQ = a3
		fK = bh
		iR = a4
		fL = a5
		fM = bK
		fN = bL
		aq = a6
		ar = a7
		goto bN
	}
	h5 = h4
	goto bh
bj:
	if q == 0 {
		bO = f
		goto d
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if fu != 0 {
		bO = f
		goto d
	}
	if be != 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = fu
		aF = bi
		aG = dl
		aH = c
		aI = be
		aJ = e
		aK = a3
		aL = bh
		aM = f
		aN = a4
		aO = a5
		aP = v
		aQ = bK
		aR = bL
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = a6
		aZ = a7
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fv = fu
	cm = mf
	goto bk
bl:
	if cm != 0 {
		ib = fv
		an = cm
		goto bp
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if h7 == 0 {
		goto cT
	}
	h9 = h7
cU:
	fw = h9
	goto bm
cT:
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	h8 = mh | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(h8)
	h9 = h8
	goto cU
bn:
	m.StepsLeft = b - 1
	mj = Fn1764(m, d)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = fw
		K = bi
		L = dl
		N = c
		O = be
		P = e
		Q = a3
		R = cm
		S = f
		T = a4
		U = a5
		V = bK
		W = bL
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = a6
		ad = a7
		ae = s
		af = t
		ah = x
		ag = 2
		goto a
	}
	ia = mj
	goto bo
bq:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(an)+108))
	dm = ic
	dn = mm
	do = base.B2i32(ic <= 0)
	goto br
bs:
	if do != 0 {
		iJ = dm
		bR = dn
		iK = do
		cv = be
		cw = a3
		cx = a4
		cy = a5
		cz = bK
		cA = bL
		cB = a6
		cC = a7
		goto bI
	}
	id = dm + dn
	ie = id
	ig = 0
	cn = id + 1
	dp = c + 36
	goto bt
bv:
	dq = *(*int32)(unsafe.Add(a, uint32(dp+cq<<3)))
	b0 = base.I32_extend16_s(dq)
	if b0 < 0 {
		dB = co
		dC = cp
		dD = fx
		cs = b0
		dE = cr
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	mp = *(*int32)(unsafe.Add(a, uint32(b1)+28))
	if mp&32 == 0 {
		dB = co
		dC = cp
		dD = b1
		cs = b0
		dE = cr
		goto i
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if dq&65535 == 0 {
		goto cV
	}
	il = 3
	dr = dq & il
	ds = 0
	if uint32(il) <= uint32(b0-1) {
		goto cW
	}
	ip = ds
	fA = ds
cX:
	iq = ip
	fB = fy + fA*12 + 10
	ir = dr
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(fB))))
	is = 1
	it = int32(uint32(mu^-1)>>5) & is
	iu = it + iq
	fC = ir - is
	if fC != 0 {
		iq = iu
		fB = fB + 12
		ir = fC
		goto cY
	}
	dx = iu
	dy = fC
	dz = it
	dA = fA
p:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(fy+b0*12)+10)))
	if mv&32 == 0 {
		goto cZ
	}
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+36)))
	dB = dy
	dC = dz
	dD = b1
	cs = mw + (dq - dx)
	dE = dA
i:
	iv = *(*int32)(unsafe.Add(a, uint32(an)+108))
	mx = *(*int32)(unsafe.Add(a, uint32(an)+112))
	ct = s + base.I32_extend16_s(cs)
	b3 = iv
	cu = base.B2i32(iv < mx)
	dF = dB
	dG = dC
	dH = dD
	dI = cs
	dJ = dE
	goto bw
cV:
	dx = 0
	dy = co
	dz = cp
	dA = cr
	goto p
cW:
	im = b0 - dr
	in = ds
	b2 = fy + 46
	io = ds
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = int32(*(*uint16)(unsafe.Add(a, uint32(b2-36))))
	dt = -1
	du = 5
	dv = 1
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(b2-24))))
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(b2-12))))
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	fz = int32(uint32(mq^dt)>>(uint(du)%32))&dv + in + int32(uint32(mr^dt)>>(uint(du)%32))&dv + int32(uint32(ms^dt)>>(uint(du)%32))&dv + int32(uint32(mt^dt)>>(uint(du)%32))&dv
	dw = io + 4
	if dw != im {
		in = fz
		b2 = b2 + 48
		io = dw
		goto c0
	}
	if dr == 0 {
		dx = fz
		dy = dr
		dz = im
		dA = dw
		goto p
	}
	ip = fz
	fA = dw
	goto cX
cZ:
	dB = dy
	dC = dz
	dD = b1
	cs = dx
	dE = dA
	goto i
bx:
	iw = my
	goto by
bz:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(v == 3) != 0 {
		goto c1
	}
	fD = ct
c2:
	mC = m.G1
	if mC == 0 {
		iD = fD
		fF = b3
		fG = cu
		fH = dI
		goto bD
	}
	fE = fD
	goto bA
c1:
	m.StepsLeft = b - 1
	mA = Fn1777(m, an, 51, ct, cn, 0)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = ct
		K = b3
		L = cu
		N = c
		O = dF
		P = e
		Q = dG
		R = an
		S = f
		T = cq
		U = dH
		V = dI
		W = dJ
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = cn
		ad = dp
		ae = s
		af = t
		ah = x
		ag = 3
		goto a
	}
	fD = mA
	goto c2
bB:
	*(*int32)(unsafe.Add(a, uint32(an)+108)) = b3 + 1
	ix = *(*int32)(unsafe.Add(a, uint32(an)+104))
	iy = b3 * 20
	b4 = ix + iy
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = iz
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = iz
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = fE
	*(*int32)(unsafe.Add(a, uint32(b4))) = 51
	iA = b4
	iB = ix
	iC = iy
	goto bC
bE:
	dK = cq + 1
	iE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iF = base.B2i32(dK < iE)
	if dK < iE {
		ih = iF
		ii = fF
		ij = fG
		co = dF
		cp = dG
		cq = dK
		fx = dH
		ik = fH
		cr = dJ
		goto bu
	}
	iG = iF
	iH = dK
	goto bF
bG:
	mG = *(*int32)(unsafe.Add(a, uint32(an)+108))
	iI = mG
	goto bH
bJ:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	iM = *(*int32)(unsafe.Add(a, uint32(an)+112))
	iN = base.B2i32(bR < iM)
	if bR < iM {
		jl = d
		jm = j
		jn = k
		jo = l
		jp = n
		jq = p
		fW = iL
		d6 = bR
		jr = iN
		js = c
		jt = cv
		ju = e
		jv = cw
		d7 = an
		jw = f
		jx = cx
		jy = cy
		jz = v
		jA = cz
		jB = cA
		jC = g
		jD = as
		jE = w
		jF = q
		jG = o
		jH = r
		jI = cB
		jJ = cC
		jK = s
		jL = t
		kZ = x
		goto cH
	}
	dL = iL
	dM = iN
	goto bK
bL:
	m.StepsLeft = b - 1
	mJ = Fn1777(m, an, 162, dL, -1, 0)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = dL
		K = bR
		L = dM
		N = c
		O = cv
		P = e
		Q = cw
		R = an
		S = f
		T = cx
		U = cy
		V = cz
		W = cA
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = cB
		ad = cC
		ae = s
		af = t
		ah = x
		ag = 4
		goto a
	}
	fI = mJ
	goto bM
bO:
	fO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fO == 0 {
		goto c3
	}
	iS = fO
c4:
	mO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dN = base.B2i32(0 < mO)
	aj = iS
	u = fO
	goto bP
c3:
	mN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = mN
	iS = f + 4
	goto c4
bQ:
	if dN != 0 {
		mQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
		fP = 0
		iT = fP
		iU = aj
		iV = fP
		cD = mQ
		dO = A + 32
		iW = fP
		goto bR
	}
	i9 = dN
	cF = fJ
	ao = 0
	at = fK
	au = fL
	dU = fM
	av = fN
	goto b4
bT:
	mS = *(*int32)(unsafe.Add(a, uint32(b5)))
	mT = int32(*(*int16)(unsafe.Add(a, uint32(j)+32)))
	if mS == mT {
		goto c5
	}
c6:
	mU = *(*int32)(unsafe.Add(a, uint32(e)+388))
	dQ = base.B2i32(mU == 0)
	goto bU
c5:
	*(*int32)(unsafe.Add(a, uint32(b5))) = -1
	goto c6
bV:
	if dQ != 0 {
		fS = fQ
		i0 = dQ
		goto b1
	}
	mW = *(*int32)(unsafe.Add(a, uint32(A)))
	mX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cD != 0 {
		goto c7
	}
	iY = dO
c8:
	mZ = int32(*(*int16)(unsafe.Add(a, uint32(iY))))
	m0 = *(*int32)(unsafe.Add(a, uint32(mX+mZ*12)))
	dR = m0
	dS = mW
	goto bW
c7:
	mY = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	iY = mY + cE
	goto c8
bX:
	m.StepsLeft = b - 1
	m2 = Fn2422(m, d, dS, dR, g)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = cE
		K = b5
		L = aj
		N = c
		O = A
		P = e
		Q = dR
		R = cD
		S = f
		T = u
		U = dS
		V = dO
		W = dP
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 5
		goto a
	}
	fR = m2
	goto bY
bZ:
	iZ = fR
	goto b0
b2:
	i1 = b5 + 4
	i2 = cE + 2
	dT = dP + 1
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i4 = base.B2i32(dT < i3)
	if dT < i3 {
		cE = i2
		b5 = i1
		fQ = fS
		iX = i4
		dP = dT
		goto bS
	}
	i5 = i2
	i6 = i1
	i7 = i4
	i8 = dT
	goto b3
b5:
	dV = i9
	goto b6
b7:
	if dV != 0 {
		fT = dV
		aw = dU
		goto o
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(d)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+16))
	na = *(*int32)(unsafe.Add(a, uint32(t+m9)+4))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(na)+9)))
	nb = base.B2i32(ja == 0)
	if ja == 0 {
		fT = nb
		aw = dU
		goto o
	}
	nc = *(*int32)(unsafe.Add(a, uint32(A)))
	nd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dW = nd
	dX = nc
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2377(m, d, g, dW, 0, dX)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = dW
		K = cF
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = dX
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 6
		goto a
	}
	goto ca
cb:
	nh = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nh + 1
	dY = base.B2i32(k == 0)
	goto cc
cd:
	if dY != 0 {
		jb = dY
		goto ch
	}
	nj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dZ = nj
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2512(m, d, g, A, dZ, c, aj, k, -1, ao)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = dZ
		K = cF
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = aw
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 7
		goto a
	}
	goto cg
ci:
	d0 = jb
	goto cj
ck:
	if d0 != 0 {
		d2 = d0
		a8 = cF
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if b6 == 0 {
		goto q
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if no == b6 {
		goto c9
	}
da:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b6 != nq {
		goto q
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	nr = base.B2i32(jd == 8)
	if jd == 8 {
		d2 = nr
		a8 = b6
		goto g
	}
q:
	ns = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d1 = ns
	fU = b6
	goto cl
c9:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	np = base.B2i32(jc == 8)
	if jc == 8 {
		d2 = np
		a8 = b6
		goto g
	}
	goto da
cm:
	je = 1
	m.StepsLeft = b - 1
	Fn2512(m, d, g, A, d1, c, aj, l, je, ao)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == je {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = d1
		K = fU
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = aw
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 8
		goto a
	}
	goto cn
co:
	nw = base.B2i32(u == 0)
	if u == 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = nw
		aF = a8
		aG = aj
		aH = c
		aI = A
		aJ = e
		aK = ao
		aL = at
		aM = f
		aN = u
		aO = au
		aP = v
		aQ = aw
		aR = av
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = aq
		aZ = ar
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	nx = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(nx) <= uint32(u) {
		goto db
	}
	ny = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(ny) <= uint32(u) {
		goto dc
	}
	nz = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(u) < uint32(nz)) {
		jg = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(u))) = jg
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = u
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = jg
		aF = a8
		aG = aj
		aH = c
		aI = A
		aJ = e
		aK = ao
		aL = at
		aM = f
		aN = u
		aO = au
		aP = v
		aQ = aw
		aR = av
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = aq
		aZ = ar
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
db:
	nA = *(*int32)(unsafe.Add(a, uint32(e)+552))
	cG = base.B2i32(nA == 0)
	goto cp
dc:
	jf = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(u))) = jf
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = u
	ay = d
	az = j
	aA = k
	aB = l
	aC = n
	aD = p
	aE = jf
	aF = a8
	aG = aj
	aH = c
	aI = A
	aJ = e
	aK = ao
	aL = at
	aM = f
	aN = u
	aO = au
	aP = v
	aQ = aw
	aR = av
	aS = g
	aT = as
	aU = w
	aV = q
	aW = o
	aX = r
	aY = aq
	aZ = ar
	a0 = s
	a1 = t
	a2 = x
	goto b
cq:
	jh = nB
	goto cr
cs:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(v == 9) != 0 {
		goto dd
	}
de:
	nE = m.G1
	if nE == 0 {
		ay = d
		az = j
		aA = k
		aB = l
		aC = n
		aD = p
		aE = cG
		aF = a8
		aG = aj
		aH = c
		aI = A
		aJ = e
		aK = ao
		aL = at
		aM = f
		aN = u
		aO = au
		aP = v
		aQ = aw
		aR = av
		aS = g
		aT = as
		aU = w
		aV = q
		aW = o
		aX = r
		aY = aq
		aZ = ar
		a0 = s
		a1 = t
		a2 = x
		goto b
	}
	goto ct
dd:
	m.StepsLeft = b - 1
	Fn1582(m, e, u)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = cG
		K = a8
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = aw
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 9
		goto a
	}
	goto de
cu:
	nG = *(*int32)(unsafe.Add(a, _consts[30]))
	d3 = base.B2i32(nG == 0)
	goto cv
cw:
	if d3 != 0 {
		jk = d3
		d5 = a8
		goto cC
	}
	nI = *(*int32)(unsafe.Add(a, _consts[31]))
	d4 = nI
	goto cx
cy:
	m.StepsLeft = b - 1
	nK = m.T0[d4].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = d4
		K = a8
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = aw
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 10
		goto a
	}
	fV = nK
	goto cz
cA:
	nN = 18703064
	nO = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = nO - fV
	nP = 18703100
	nQ = *(*int32)(unsafe.Add(a, _consts[33]))
	ji = nQ - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = ji
	jj = ji
	goto cB
cD:
	nS = *(*int32)(unsafe.Add(a, _consts[34]))
	cH = nS
	goto cE
cF:
	m.StepsLeft = b - 1
	m.T0[cH].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		D = d
		E = j
		F = k
		G = l
		H = n
		I = p
		J = cH
		K = d5
		L = aj
		N = c
		O = A
		P = e
		Q = ao
		R = at
		S = f
		T = u
		U = au
		V = aw
		W = av
		X = g
		Y = w
		Z = q
		aa = o
		ab = r
		ac = aq
		ad = ar
		ae = s
		af = t
		ah = x
		ag = 11
		goto a
	}
	goto cG
cI:
	*(*int32)(unsafe.Add(a, uint32(d7)+108)) = d6 + 1
	jM = *(*int32)(unsafe.Add(a, uint32(d7)+104))
	jN = d6 * 20
	cI = jM + jN
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(cI))) = 162
	jO = cI
	jP = jM
	jQ = jN
	goto cJ
cK:
	fX = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if fX != 0 {
		d = ay
		j = az
		k = aA
		l = aB
		n = aC
		p = aD
		hO = aE
		fl = aF
		ce = aG
		c = fX
		bP = aI
		e = aJ
		a3 = aK
		bh = aL
		f = aM
		a4 = aN
		a5 = aO
		v = aP
		bJ = aQ
		bQ = aR
		g = aS
		as = aT
		w = aU
		q = aV
		o = aW
		r = aX
		a6 = aY
		a7 = aZ
		s = a0
		t = a1
		x = a2
		goto a1
	}
	jR = fX
	goto cL
I:
	jU = 1
	jV = 0
	if cK != 0 {
		eT = fY
		da = cJ
		eU = fZ
		eV = f0
		eW = d8
		eX = f1
		hK = f2
		eY = cK
		eZ = f3
		hL = f4
		e0 = f5
		e1 = f6
		e2 = f7
		e3 = f8
		e4 = d9
		e5 = f9
		e6 = ga
		e7 = gb
		e8 = gc
		e9 = gd
		fa = ge
		fb = ea
		fc = jV
		fd = gf
		fe = gg
		ff = jU
		fg = gh
		fh = gi
		fi = gj
		fj = gk
		gY = gZ
		goto B
	}
	jW = cK
	jX = jV
	jY = jU
	goto J
K:
	eb = *(*int32)(unsafe.Add(a, uint32(cJ)+60))
	gl = *(*int32)(unsafe.Add(a, uint32(cJ)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	if jZ != 0 {
		goto df
	}
	gn = ea
dg:
	j4 = *(*int32)(unsafe.Add(a, uint32(eb)+68))
	if j4 != 0 {
		goto dh
	}
	j6 = eb + 60
	j7 = eb - -64
di:
	j8 = *(*int32)(unsafe.Add(a, uint32(j6)))
	if j8 != 0 {
		goto dj
	}
dk:
	n7 = *(*int32)(unsafe.Add(a, _consts[35]))
	ed = n7
dl:
	n8 = base.B2i32(ed == 0)
	if ed == 0 {
		bO = d9
		goto d
	}
	ke = n8
	kf = ed
	kg = base.B2i32(d8 != 0)
	goto L
df:
	gm = gl + 1
	j0 = jZ
	j1 = ea
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = (j1 + j0&223) * -1640531535
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	if j3 != 0 {
		gm = gm + 1
		j0 = j3
		j1 = j2
		goto dm
	}
	gn = j2
	goto dg
dh:
	n0 = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	n1 = base.I32_rem_u_s(gn, n0)
	j5 = j4 + n1<<3
	j6 = j5
	j7 = j5 + 4
	goto di
dj:
	j9 = j8
	ka = j7
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ka)))
	n2 = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	if gn != n2 {
		goto r
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	gp = gl
	gq = n3
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if gr == kb {
		goto dp
	}
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+uint32(_consts[29]))))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+uint32(_consts[29]))))
	if n5 != n6 {
		goto r
	}
dq:
	kc = 1
	gp = gp + kc
	gq = gq + kc
	goto do
r:
	kd = j9 - 1
	if kd != 0 {
		j9 = kd
		ka = ec
		goto dn
	}
	goto dk
dp:
	if gr != 0 {
		goto dq
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	ed = n4
	goto dl
N:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = gt
	gu = base.B2i32(bb == gt)
	goto O
P:
	if gu != 0 {
		ek = cL
		gG = gs
		el = cM
		em = cN
		en = cO
		eo = ee
		ep = ef
		eq = cP
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ob = base.B2i32(bM <= 0)
	if bM <= 0 {
		by = ob
		bz = cL
		bA = bM
		bB = cM
		bC = cN
		bD = cO
		bE = ee
		bF = ef
		bG = cP
		bI = bd
		goto c
	}
	cQ = int32(*(*int16)(unsafe.Add(a, uint32(ap)+34)))
	gv = cL
	gw = cM
	ki = cN
	kj = cO
	cR = 0
	gx = cP
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < cQ {
		goto ds
	}
	gB = gv
	gC = gw
	gD = ki
	gE = kj
	gF = gx
dt:
	ej = cR + 1
	oi = base.B2i32(ej != bM)
	if ej != bM {
		gv = gB
		gw = gC
		ki = gD
		kj = gE
		cR = ej
		gx = gF
		goto dr
	}
	by = oi
	bz = gB
	bA = bM
	bB = gC
	bC = gD
	bD = gE
	bE = ej
	bF = cQ
	bG = gF
	bI = bd
	goto c
j:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	if oj != 0 {
		goto k
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(z)+34)))
	if ok&8 != 0 {
		goto k
	}
	ol = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	if ol != 0 {
		goto k
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+20)))
	om = base.B2i32(kn == 0)
	if kn == 0 {
		by = om
		bz = ek
		bA = gG
		bB = el
		bC = em
		bD = en
		bE = eo
		bF = ep
		bG = eq
		bI = bd
		goto c
	}
k:
	er = C + 12
	cZ = ek
	bT = C + 8
	b7 = el
	b8 = em
	al = en
	am = eo
	bN = ep
	b9 = eq
	goto Q
ds:
	cS = *(*int32)(unsafe.Add(a, uint32(B+cR<<3)+40))
	gy = gv
	cT = gw
	bS = 0
	cU = gx
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bS<<2+bb)))
	if oc < 0 {
		goto dv
	}
dw:
	oe = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eg = oe + bS*12
	if cS != 0 {
		goto dx
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+10)))
	if oh&1 != 0 {
		ek = eg
		gG = bM
		el = cT
		em = bS
		en = cS
		eo = cR
		ep = cQ
		eq = cU
		goto j
	}
	cW = eg
	cX = cT
	cY = cU
l:
	gA = bS + 1
	if cQ != gA {
		gy = cW
		cT = cX
		bS = gA
		cU = cY
		goto du
	}
	gB = cW
	gC = cX
	gD = gA
	gE = cS
	gF = cY
	goto dt
dv:
	if bf == 0 {
		cW = gy
		cX = cT
		cY = cU
		goto l
	}
	od = int32(*(*int16)(unsafe.Add(a, uint32(ap)+32)))
	if bS != od {
		cW = gy
		cX = cT
		cY = cU
		goto l
	}
	goto dw
dx:
	of = *(*int32)(unsafe.Add(a, uint32(eg)))
	gz = cS
	cV = of
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if eh == ei {
		goto dz
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[29]))))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+uint32(_consts[29]))))
	og = base.B2i32(kk != kl)
	if kk != kl {
		cW = cV
		cX = og
		cY = ei
		goto l
	}
dA:
	km = 1
	gz = gz + km
	cV = cV + km
	goto dy
dz:
	if eh != 0 {
		goto dA
	}
	ek = cV
	gG = bM
	el = eh
	em = bS
	en = cS
	eo = cR
	ep = cQ
	eq = ei
	goto j
R:
	m.StepsLeft = b - 1
	oo = Fn2359(m, ai, ap, B, er, bT)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = er
		K = cZ
		L = bT
		N = B
		O = b7
		P = z
		Q = b8
		R = al
		S = C
		T = am
		U = bc
		V = bN
		W = b9
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bd
		ag = 12
		goto a
	}
	gH = oo
	goto S
T:
	if gH == 0 {
		os = *(*int32)(unsafe.Add(a, uint32(ai)))
		es = os
		goto U
	}
	if bg == 0 {
		bO = C
		goto d
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(z)+83)))
	or = base.B2i32(ko == 0)
	if ko == 0 {
		by = or
		bz = cZ
		bA = bT
		bB = b7
		bC = b8
		bD = al
		bE = am
		bF = bN
		bG = b9
		bI = bd
		goto c
	}
	bO = C
	goto d
V:
	m.StepsLeft = b - 1
	ou = Fn1603(m, es, 56)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = es
		K = cZ
		L = bT
		N = B
		O = b7
		P = z
		Q = b8
		R = al
		S = C
		T = am
		U = bc
		V = bN
		W = b9
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bd
		ag = 13
		goto a
	}
	ak = ou
	goto W
X:
	et = es
	goto Y
Z:
	if et != 0 {
		kO = et
		bs = bT
		bt = b7
		bu = b8
		bv = bN
		bw = b9
		bH = bd
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(ak))) = 4294967297
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(ak+32))) = cd
	*(*int64)(unsafe.Add(a, uint32(ak+40))) = cd
	*(*int64)(unsafe.Add(a, uint32(ak+48))) = cd
	kp = ak + 24
	*(*int64)(unsafe.Add(a, uint32(kp))) = cd
	gI = ak + 16
	*(*int64)(unsafe.Add(a, uint32(gI))) = cd
	gJ = ak + 8
	*(*int64)(unsafe.Add(a, uint32(gJ))) = cd
	gK = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	*(*int32)(unsafe.Add(a, uint32(kp))) = gK
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = eu
	oy = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = oy
	kq = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+44)) = gK + kq
	oz = *(*int32)(unsafe.Add(a, uint32(eu)+24))
	kr = oz + kq
	*(*int32)(unsafe.Add(a, uint32(eu)+24)) = kr
	ev = base.B2i32(ba == 0)
	gL = kr
	bU = gJ
	ca = gK
	cb = gI
	goto aa
ab:
	if ev != 0 {
		ks = ev
		gM = gL
		goto af
	}
	oB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ew = oC
	ex = oB
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2513(m, ai, ak, ap, ew, B, ex, ba, -1)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = ew
		K = ak
		L = ex
		N = B
		O = bU
		P = z
		Q = ca
		R = al
		S = C
		T = am
		U = bc
		V = bN
		W = cb
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bd
		ag = 14
		goto a
	}
	goto ae
ag:
	ey = ks
	goto ah
ai:
	if ey != 0 {
		c1 = ey
		c2 = gM
		c3 = bN
		c6 = bd
		goto f
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(z)+32))
	oH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	oI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(B+bc)+25)))
	bV = oJ
	ez = oH
	bW = oI
	c5 = p9
	goto aj
ak:
	kt = 1
	m.StepsLeft = b - 1
	Fn2513(m, ai, ak, ap, ez, B, bW, a9, kt)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == kt {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = bV
		K = ak
		L = ez
		N = B
		O = bU
		P = z
		Q = ca
		R = al
		S = C
		T = am
		U = bc
		V = bW
		W = cb
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = c5
		ag = 15
		goto a
	}
	goto al
am:
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	if ku != 0 {
		c1 = bV
		c2 = ku
		c3 = bW
		c6 = c5
		goto f
	}
	k0 = c5 & 34359738368
	c0 = base.B2i32(k0 != 0)
	eJ = k0
	goto an
ao:
	if c0 != 0 {
		gV = bV
		goto n
	}
	kv = base.B2i32(bV&253 != 8)
	if bV&253 != 8 {
		gV = kv
		goto n
	}
	gN = kv
	goto ap
aq:
	kw = 0
	oP = m.G1
	if oP == 2 {
		goto dB
	}
	eB = B
	cc = ai
	gO = bc
	kx = kw
dC:
	oY = m.G1
	if oY == 2 {
		goto dD
	}
	ky = kw
dE:
	o5 = m.G1
	if o5 == 0 {
		goto dF
	}
	gP = eB
	gQ = gO
	gR = kx
dG:
	o8 = m.G1
	if o8 == 0 {
		goto dH
	}
	gT = gP
dI:
	pd = m.G1
	kE = 0
	if base.B2i32(pd == kE)|base.B2i32(ky == kE) != 0 {
		goto dJ
	}
	kF = cc
dK:
	pg = m.G1
	if pg != 0 {
		goto dL
	}
	kG = base.B2i32(kF != 0)
dM:
	eC = kG
m:
	ph = m.G1
	if ph == 0 {
		kH = eC
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	pr = m.G1
	if pr == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = gN
		K = ak
		L = c0
		N = B
		O = bU
		P = z
		Q = ca
		R = al
		S = C
		T = am
		U = bc
		V = bW
		W = cb
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = eJ
		ag = 16
		goto a
	}
	eE = kH
	goto ar
dB:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 16
	oT = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(oT)))
	oU = *(*int32)(unsafe.Add(a, uint32(eA)))
	oV = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	oX = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	eB = oX
	cc = oU
	gO = oV
	kx = oW
	goto dC
dN:
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = gU
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm + 4
	pn = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = cc
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(eD)+12)) = gR
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 16
	kH = 0
	goto s
dD:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 4
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	ky = o4
	goto dE
dF:
	if gO == 0 {
		goto dO
	}
	kA = 130
dP:
	kB = *(*int32)(unsafe.Add(a, uint32(eB)))
	o7 = *(*int32)(unsafe.Add(a, uint32(kB)+56))
	gP = o7
	gQ = kB
	gR = kA
	goto dG
dO:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+25)))
	if o6 == 10 {
		goto dQ
	}
	kz = 130
dR:
	kA = kz
	goto dP
dQ:
	kz = 129
	goto dR
dH:
	if gP == 0 {
		goto dS
	}
dT:
	kD = 0
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+27)))
	if pc&1 != 0 {
		eC = kD
		goto m
	}
	gT = kD
	goto dI
dS:
	gS = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(pa)+28))
	if kC == gS {
		eC = gS
		goto m
	}
	pb = *(*int32)(unsafe.Add(a, uint32(kC)+48))
	if pb == 0 {
		eC = gS
		goto m
	}
	goto dT
dJ:
	gU = 0
	m.StepsLeft = b - 1
	pe = Fn2313(m, cc, gQ, gR, gU, gU)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		goto dN
	}
	kF = pe
	goto dK
dL:
	kG = gT
	goto dM
as:
	kI = base.B2i32(eE == 0)
	if eE == 0 {
		c1 = kI
		c2 = c0
		c3 = bW
		c6 = eJ
		goto f
	}
	kJ = kI
	goto at
au:
	kK = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	if kK != 0 {
		goto dU
	}
	eF = ai
dV:
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+27)))
	kL = pu | 2
	*(*uint16)(unsafe.Add(a, uint32(eF)+27)) = uint16(kL)
	kM = eF
	kN = kL
	goto av
dU:
	eF = kK
	goto dV
aw:
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2038(m, z, ak)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = c1
		K = ak
		L = c2
		N = B
		O = bU
		P = z
		Q = ca
		R = al
		S = C
		T = am
		U = bc
		V = c3
		W = cb
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = c6
		ag = 17
		goto a
	}
	goto az
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+8))
	pz = base.B2i32(ax == 0)
	if ax == 0 {
		by = pz
		bz = ax
		bA = bs
		bB = bt
		bC = bu
		bD = al
		bE = am
		bF = bv
		bG = bw
		bI = bH
		goto c
	}
	pA = *(*int32)(unsafe.Add(a, uint32(z)+380))
	if uint32(pA) <= uint32(ax) {
		goto dW
	}
	pB = *(*int32)(unsafe.Add(a, uint32(z)+372))
	if uint32(pB) <= uint32(ax) {
		goto dX
	}
	pC = *(*int32)(unsafe.Add(a, uint32(z)+376))
	if !(uint32(ax) < uint32(pC)) {
		kQ = *(*int32)(unsafe.Add(a, uint32(z)+360))
		*(*int32)(unsafe.Add(a, uint32(ax))) = kQ
		*(*int32)(unsafe.Add(a, uint32(z)+360)) = ax
		by = kQ
		bz = ax
		bA = bs
		bB = bt
		bC = bu
		bD = al
		bE = am
		bF = bv
		bG = bw
		bI = bH
		goto c
	}
dW:
	pD = *(*int32)(unsafe.Add(a, uint32(z)+552))
	c4 = base.B2i32(pD == 0)
	bx = ax
	goto aC
dX:
	kP = *(*int32)(unsafe.Add(a, uint32(z)+368))
	*(*int32)(unsafe.Add(a, uint32(ax))) = kP
	*(*int32)(unsafe.Add(a, uint32(z)+368)) = ax
	by = kP
	bz = ax
	bA = bs
	bB = bt
	bC = bu
	bD = al
	bE = am
	bF = bv
	bG = bw
	bI = bH
	goto c
aD:
	kR = pE
	goto aE
aF:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(bj == 18) != 0 {
		goto dY
	}
dZ:
	pH = m.G1
	if pH == 0 {
		by = c4
		bz = bx
		bA = bs
		bB = bt
		bC = bu
		bD = al
		bE = am
		bF = bv
		bG = bw
		bI = bH
		goto c
	}
	goto aG
dY:
	m.StepsLeft = b - 1
	Fn1582(m, z, bx)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = c4
		K = bx
		L = bs
		N = B
		O = bt
		P = z
		Q = bu
		R = al
		S = C
		T = am
		U = bc
		V = bv
		W = bw
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bH
		ag = 18
		goto a
	}
	goto dZ
aH:
	pJ = *(*int32)(unsafe.Add(a, _consts[30]))
	eG = base.B2i32(pJ == 0)
	goto aI
aJ:
	if eG != 0 {
		kW = eG
		gX = bs
		goto aP
	}
	pL = *(*int32)(unsafe.Add(a, _consts[31]))
	eH = pL
	goto aK
aL:
	m.StepsLeft = b - 1
	pN = m.T0[eH].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = eH
		K = bx
		L = bs
		N = B
		O = bt
		P = z
		Q = bu
		R = al
		S = C
		T = am
		U = bc
		V = bv
		W = bw
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bH
		ag = 19
		goto a
	}
	gW = pN
	goto aM
aN:
	pQ = 18703064
	kS = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = kS - gW
	pR = 18703100
	pS = *(*int32)(unsafe.Add(a, _consts[33]))
	kT = pS - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = kT
	kU = kT
	kV = kS
	goto aO
aQ:
	pU = *(*int32)(unsafe.Add(a, _consts[34]))
	eI = pU
	goto aR
aS:
	m.StepsLeft = b - 1
	m.T0[eI].(func(*base.Module, int32))(m, bx)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		D = ai
		E = ap
		F = a9
		G = ba
		H = bb
		I = bf
		J = eI
		K = bx
		L = gX
		N = B
		O = bt
		P = z
		Q = bu
		R = al
		S = C
		T = am
		U = bc
		V = bv
		W = bw
		X = bk
		Y = bl
		Z = bg
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ah = bH
		ag = 20
		goto a
	}
	goto aT
aU:
	kX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if kX != 0 {
		kh = by
		cL = bz
		gs = bA
		B = kX
		cM = bB
		cN = bC
		cO = bD
		ee = bE
		ef = bF
		cP = bG
		bd = bI
		goto M
	}
	goto aV
aW:
	m.G0 = bO + 16
	goto aX
}
func Fn2493(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, g8, g9, ha, hb, hc, f, hd, he, hf, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, B, cE, c, cF int32
	var a1, bv, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, N, d8 int32
	var d9, hy, hz, hA, hB, hC, hD, hE, g, hF, hG, ea, eb, bw, ec, cG int32
	var hH, ed, ee, ef, eg, cH, eh, hI, ei, a2, cI, hJ, bx, by, ej, hK int32
	var ek, a3, hL, hM, hN, hO, el, em, en, cJ, a4, hP, eo, ep, bz, eq int32
	var hQ, hR, er, hS, hT, bA, bB, ab, cK, D, d, cL, au, y, F, z int32
	var S, ac, a5, a6, hU, es, hV, hW, u, hX, cM, hY, et, v, bC, hZ int32
	var eu, ev, h0, h1, cN, h2, bD, ew, av, cO, h3, ex, h4, h5, ey, bE int32
	var h6, a7, h7, ez, cP, aw, a8, h8, eA, h9, eB, ad, ia, cQ, ib, ae int32
	var af, ag, bF, cR, cS, ic, id, ah, T, U, ie, ig, ih, bG, ii, ij int32
	var a9, ik, eC, bH, cT, eD, eE, ax, ai, bI, e, il, ba, im, eF, cU int32
	var in, io, ip, eG, eH, iq, ir, eI, aj, eJ, bJ, ay, bK, eK, eL, bL int32
	var eM, eN, bb, eO, eP, cV, cW, eQ, is, bc, eR, cX, cY, cZ, c0, eS int32
	var eT, eU, eV, eW, eX, eY, bd, az, aA, aB, V, O, it, eZ, iu, e0 int32
	var ak, c1, e1, bM, iv, c2, c3, iw, al, be, bN, bO, ix, e2, c4, iy int32
	var iz, iA, e3, iB, iC, e4, e5, bf, iD, c5, e6, iE, e7, aC, e8, e9 int32
	var aD, bP, fa, c6, bQ, bR, c7, bS, bg, fb, fc, c8, c9, da, fd, iF int32
	var bT, fe, ff, fg, fh, fi, bU, fj, fk, fl, fm, fn, fo, fp, fq, db int32
	var fr, fs, ft, fu, fv, fw, fx, fy, aE, W, aF, G, H, I, J, iG int32
	var fz, am, bV, iH, iI, bW, iJ, iK, bX, iL, iM, iN, dc, iO, iP, iQ int32
	var iR, iS, fA, fB, dd, fC, iT, iU, bY, iV, iW, aG, bZ, iX, iY, iZ int32
	var fD, b0, aH, i0, i1, b1, i2, i3, b2, i4, i5, i6, de, i7, i8, i9 int32
	var ja, jb, fE, fF, fG, df, jc, jd, b3, je, jf, fH, fI, jg, dg, fJ int32
	var dh, jh, fK, fL, fM, fN, fO, b4, di, ji, jj, jk, fP, fQ, fR, b5 int32
	var fS, b6, P, fT, aI, X, w, aJ, fU, jl, fV, fW, b7, Q, A, jm int32
	var b8, jn, bh, jo, jp, aK, b9, an, ca, fX, dj, bi, jq, cb, jr, js int32
	var ao, ap, aq, ar, jt, fY, dk, dl, aL, dm, bj, ju, jv, jw, fZ, jx int32
	var f0, cc, aM, bk, jy, jz, cd, jA, jB, ce, jC, jD, jE, dn, jF, jG int32
	var jH, jI, jJ, f1, f2, f3, do, jK, jL, cf, jM, jN, f4, f5, jO, bl int32
	var dp, dq, Z, E, jP, bm, jQ, jR, jS, jT, jU, jV, f6, jW, f7, jX int32
	var f8, f9, jY, jZ, ga, cg, bn, gb, j0, gc, j1, ch, dr, gd, j2, ge int32
	var ds, gf, gg, gh, gi, gj, j3, ci, dt, aN, cj, ck, j4, gk, cl, aO int32
	var j5, j6, cm, j7, j8, cn, j9, ka, kb, du, kc, kd, ke, kf, kg, gl int32
	var gm, gn, dv, kh, ki, co, kj, kk, gp, gq, kl, gr, gs, gt, km, aa int32
	var bo, aP, K, Y, C, L, kn, gu, cp, gv, dw, as, at, ko, dx, kp int32
	var cq, dy, kq, gw, dz, kr, ks, cr, dA, aQ, kt, ku, kv, gx, kw, gy int32
	var cs, aR, bp, kx, ky, ct, kz, kA, cu, kB, kC, kD, dB, kE, kF, kG int32
	var kH, kI, gz, gA, gB, dC, kJ, kK, cv, kL, kM, gC, gD, kN, aS, cw int32
	var cx, aT, aU, bq, aV, aW, aX, aY, kO, kP, kQ, kR, kS, cy, kT, kU int32
	var kV, gE, kW, kX, kY, kZ, gF, gG, gH, dD, gI, gJ, gK, gL, dE, k0 int32
	var br, gM, gN, gO, dF, gP, gQ, gR, gS, dG, k1, dH, k2, k3, dI, dJ int32
	var k4, k5, k6, bs, k7, gT, gU, dK, bt, bu, k8, k9, cz, la, lb, cA int32
	var lc, ld, le, dL, lf, lg, lh, li, lj, gV, gW, gX, dM, lk, ll, dN int32
	var lm, ln, lo, lp, gY, gZ, lq, lr, R, ls, i, j, k, l, n, o int32
	var p, q, r, s, t, lt, lu, lv, lw, lx, ly, h, lz, lA, lB int32
	var g0, g1, lC, lD, aZ, dO, g2, cB, dP, g3, dQ, g4, dR, a0, dS, g5 int64
	var cC, dT, g6, dU, g7, dV int64
	var cD float64
	_, _, _, _, _, _, _, _, _, _, _, _ = iP, iR, i8, ja, jG, jI, kd, kf, kF, kH, lg, li
	x = 0
	g8 = m.G1
	if g8 == 2 {
		goto t
	}
	B = l0
	cE = l3
	c = l4
	cF = l5
	a1 = l6
	bv = l7
	dW = x
	dX = x
	dY = x
	dZ = x
	d0 = x
	d1 = x
	d2 = x
	d3 = x
	d4 = x
	d5 = x
	d6 = x
	d7 = x
	N = x
	d8 = x
	d9 = x
u:
	hy = m.G1
	if hy == 2 {
		goto v
	}
	g = x
w:
	hF = m.G1
	if hF == 0 {
		goto x
	}
	bA = cE
	bB = dW
	ab = dX
	cK = dY
	D = dZ
	d = d0
	cL = d1
	au = d2
	y = d3
	F = d4
	z = d5
	S = d6
	ac = d7
	a5 = d8
	a6 = d9
y:
	hU = m.G1
	es = 0
	if base.B2i32(hU == es)|base.B2i32(g == es) != 0 {
		goto z
	}
	u = cL
A:
	hX = m.G1
	if hX == 0 {
		goto B
	}
	v = bB
	bC = cK
C:
	hZ = m.G1
	if hZ == 0 {
		goto D
	}
	av = ab
	cO = bC
E:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
G:
	h5 = m.G1
	if h5 == 0 {
		goto H
	}
	aw = av
	a8 = cO
I:
	h8 = m.G1
	if h8 == 0 {
		goto J
	}
	bF = v
	cR = aw
	cS = a8
K:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
M:
	ah = bF
	T = cR
	U = cS
c:
	ie = m.G1
	if ie == 0 {
		goto N
	}
	bG = ah
O:
	ii = m.G1
	if ii == 0 {
		goto P
	}
	ax = bG
	ai = T
	bI = U
	e = au
Q:
	il = m.G1
	if il == 0 {
		goto R
	}
	ba = bI
S:
	im = m.G1
	if im == 0 {
		goto T
	}
	cU = ax
U:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
	eG = cU
W:
	eH = eG
X:
	iq = m.G1
	if iq == 0 {
		goto Y
	}
	eT = eH
	eU = ai
	eV = ba
	eW = D
	eX = F
	eY = N
Z:
	bd = eT
	az = eU
	aA = eV
	aB = eW
	V = eX
	O = eY
g:
	it = m.G1
	if it == 0 {
		goto aa
	}
	al = bd
	be = az
	bN = aA
	bO = aB
ab:
	ix = m.G1
	if ix == 0 {
		goto ac
	}
	c4 = bN
ad:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(g == 4) != 0 {
		goto ae
	}
	e3 = c4
af:
	iB = m.G1
	if iB == 0 {
		goto ag
	}
	e4 = bO
ah:
	e5 = e3
	bf = e4
ai:
	iD = m.G1
	if iD == 0 {
		goto aj
	}
	fs = al
	ft = be
	fu = e5
	fv = bf
	fw = e
	fx = V
	fy = O
ak:
	aE = fs
	W = ft
	aF = fu
	G = fv
	H = fw
	I = fx
	J = fy
f:
	iG = m.G1
	if iG == 0 {
		goto al
	}
	am = aE
	bV = aF
am:
	iH = m.G1
	if iH == 0 {
		goto an
	}
	bW = bV
ao:
	iJ = m.G1
	if iJ == 0 {
		goto ap
	}
	bX = bW
aq:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(g == 5) != 0 {
		goto ar
	}
	dc = W
as:
	iO = m.G1
	if iO == 0 {
		goto at
	}
	fB = bX
au:
	dd = dc
	fC = fB
av:
	iT = m.G1
	if iT == 0 {
		goto aw
	}
	bY = fC
ax:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(g == 6) != 0 {
		goto ay
	}
az:
	aG = dd
	bZ = bY
aA:
	iX = m.G1
	if iX == 0 {
		goto aB
	}
aC:
	iY = m.G1
	if iY == 0 {
		goto aD
	}
	b0 = B
	aH = am
aE:
	i0 = m.G1
	if i0 == 0 {
		goto aF
	}
	b1 = b0
aG:
	i2 = m.G1
	if i2 == 0 {
		goto aH
	}
	b2 = b1
aI:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(g == 7) != 0 {
		goto aJ
	}
	de = aG
aK:
	i7 = m.G1
	if i7 == 0 {
		goto aL
	}
	fF = b2
aM:
	fG = fF
	df = de
aN:
	jc = m.G1
	if jc == 0 {
		goto aO
	}
	b3 = fG
aP:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(g == 8) != 0 {
		goto aQ
	}
aR:
	fH = b3
	fI = df
aS:
	jg = m.G1
	if jg == 0 {
		goto aT
	}
	dg = fH
	fJ = aH
	dh = fI
aU:
	jh = m.G1
	if jh == 0 {
		goto aV
	}
	b4 = fJ
	di = bZ
aW:
	ji = m.G1
	if ji == 0 {
		goto aX
	}
	fP = di
	fQ = H
	fR = y
aY:
	b5 = dg
	fS = b4
	b6 = dh
	P = fP
	fT = G
	aI = u
	X = fQ
	w = fR
	aJ = I
	fU = J
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = m.G1
	if jl == 0 {
		goto a0
	}
	b7 = fS
	Q = fT
	A = fU
a1:
	jm = m.G1
	if jm == 0 {
		goto a2
	}
	b8 = b7
a3:
	jn = m.G1
	if jn == 0 {
		goto a4
	}
	dk = b5
	dl = b8
	aL = b6
	dm = aI
	bj = aJ
a5:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(g == 9) != 0 {
		goto a6
	}
a7:
	jw = m.G1
	if jw == 0 {
		goto a8
	}
	cc = dk
	aM = dl
	bk = dm
a9:
	jy = m.G1
	if jy == 0 {
		goto ba
	}
	cd = cc
bb:
	jA = m.G1
	if jA == 0 {
		goto bc
	}
	ce = cd
bd:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(g == 10) != 0 {
		goto be
	}
	dn = aL
bf:
	jF = m.G1
	if jF == 0 {
		goto bg
	}
	f2 = ce
bh:
	f3 = f2
	do = dn
bi:
	jK = m.G1
	if jK == 0 {
		goto bj
	}
	cf = f3
bk:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(g == 11) != 0 {
		goto bl
	}
bm:
	f4 = cf
	f5 = do
bn:
	jO = m.G1
	if jO == 0 {
		goto bo
	}
	bl = f4
	dp = aM
	dq = f5
	Z = bk
	E = bj
bp:
	jP = m.G1
	if jP == 0 {
		goto bq
	}
	ci = bl
	dt = dp
	aN = dq
	cj = Q
	ck = X
br:
	j4 = m.G1
	if j4 == 0 {
		goto bs
	}
	cl = ci
	aO = dt
bt:
	j5 = m.G1
	if j5 == 0 {
		goto bu
	}
	cm = cl
bv:
	j7 = m.G1
	if j7 == 0 {
		goto bw
	}
	cn = cm
bx:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(g == 12) != 0 {
		goto by
	}
	du = aN
bz:
	kc = m.G1
	if kc == 0 {
		goto bA
	}
	gm = cn
bB:
	gn = gm
	dv = du
bC:
	kh = m.G1
	if kh == 0 {
		goto bD
	}
	co = gn
bE:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(g == 13) != 0 {
		goto bF
	}
bG:
	gp = co
	gq = dv
bH:
	kl = m.G1
	if kl == 0 {
		goto bI
	}
bJ:
	gr = gp
	gs = aO
	gt = gq
bK:
	km = m.G1
	if km == 0 {
		goto bL
	}
	aa = gr
	bo = gs
	aP = gt
	K = cj
	Y = Z
	C = ck
	L = E
h:
	kn = m.G1
	if kn == 0 {
		goto bM
	}
	dw = bo
	as = P
	at = w
bN:
	ko = m.G1
	if ko == 0 {
		goto bO
	}
	cr = aa
	dA = dw
	aQ = aP
bP:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(g == 14) != 0 {
		goto bQ
	}
bR:
	kv = m.G1
	if kv == 0 {
		goto bS
	}
	cs = cr
	aR = dA
	bp = Y
bT:
	kx = m.G1
	if kx == 0 {
		goto bU
	}
	ct = cs
bV:
	kz = m.G1
	if kz == 0 {
		goto bW
	}
	cu = ct
bX:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(g == 15) != 0 {
		goto bY
	}
	dB = aQ
bZ:
	kE = m.G1
	if kE == 0 {
		goto b0
	}
	gA = cu
b1:
	gB = gA
	dC = dB
b2:
	kJ = m.G1
	if kJ == 0 {
		goto b3
	}
	cv = gB
b4:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(g == 16) != 0 {
		goto b5
	}
b6:
	gC = cv
	gD = dC
b7:
	kN = m.G1
	if kN == 0 {
		goto b8
	}
	aS = gC
	cw = aR
	cx = gD
	aT = as
	aU = K
	bq = bp
	aV = C
	aW = at
	aX = L
	aY = A
i:
	kO = m.G1
	if kO == 0 {
		goto b9
	}
	dI = cw
	dJ = cx
ca:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(g == 17) != 0 {
		goto cb
	}
	bs = bq
cc:
	k7 = m.G1
	if k7 == 0 {
		goto cd
	}
	dK = aS
	bt = dI
	bu = dJ
ce:
	k8 = m.G1
	if k8 == 0 {
		goto cf
	}
	cz = dK
cg:
	la = m.G1
	if la == 0 {
		goto ch
	}
	cA = cz
ci:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(g == 18) != 0 {
		goto cj
	}
	dL = bt
ck:
	lf = m.G1
	if lf == 0 {
		goto cl
	}
	gW = cA
cm:
	gX = gW
	dM = dL
cn:
	lk = m.G1
	if lk == 0 {
		goto co
	}
	dN = gX
cp:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(g == 19) != 0 {
		goto cq
	}
cr:
	lo = m.G1
	if lo == 0 {
		goto cs
	}
	gY = dM
ct:
	gZ = gY
cu:
	lq = m.G1
	if lq == 0 {
		goto cv
	}
cw:
	R = bs
b:
	ls = m.G1
	if ls == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 84
	hc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(f)))
	he = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	hj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	hk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hl = *(*int32)(unsafe.Add(a, uint32(f)+36))
	hm = *(*int32)(unsafe.Add(a, uint32(f)+40))
	hn = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ho = *(*int32)(unsafe.Add(a, uint32(f)+48))
	hp = *(*int32)(unsafe.Add(a, uint32(f)+52))
	hq = *(*int32)(unsafe.Add(a, uint32(f)+56))
	hr = *(*int32)(unsafe.Add(a, uint32(f)+60))
	hs = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ht = *(*int32)(unsafe.Add(a, uint32(f)+68))
	hu = *(*int32)(unsafe.Add(a, uint32(f)+72))
	hv = *(*int32)(unsafe.Add(a, uint32(f)+76))
	hw = *(*int32)(unsafe.Add(a, uint32(f)+80))
	hx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = hd
	cE = hx
	c = he
	cF = hf
	a1 = hg
	bv = hh
	dW = hi
	dX = hj
	dY = hk
	dZ = hl
	d0 = hm
	d1 = hn
	d2 = ho
	d3 = hp
	d4 = hq
	d5 = hr
	d6 = hs
	d7 = ht
	N = hu
	d8 = hv
	d9 = hw
	goto u
a:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = t
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = a6
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 84
	m.StepsLeft = b
	return 0
v:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	g = hE
	goto w
x:
	hG = m.G0
	ea = 48
	eb = hG - ea
	m.G0 = eb
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(a1))) = ec
	cG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(cG))) = l1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+16)))
	ed = hH * ea
	ee = *(*int32)(unsafe.Add(a, uint32(B)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ee)))
	if ec < bw {
		goto cy
	}
cz:
	em = ef + ed
	en = bw << 3
	if en != 0 {
		goto cA
	}
cB:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cJ
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 25
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 6083591989465947950
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cJ
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(eh)))
	hP = *(*int32)(unsafe.Add(a, uint32(em)+16))
	eo = hP + 52
	ep = eo
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(bz)))
	hQ = base.B2i32(a4 != eq)
	if a4 != eq {
		ep = bz + 24
		goto cC
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	*(*int32)(unsafe.Add(a, uint32(a4)+56)) = hR + 1
	er = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(er)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	bA = em
	bB = hT
	ab = bz
	cK = hQ
	D = eo
	d = cG
	cL = a4
	au = ef
	y = er
	F = ed
	z = eh
	S = eb
	ac = bw
	a5 = cH
	a6 = eg
	goto y
cy:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = 0
	a2 = hI
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 0
	if cH == cI {
		a3 = cI
		goto m
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	bx = hJ
	by = cH
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if bx < ej {
		goto cF
	}
	ek = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if ek != 0 {
		bx = bx - ej
		by = ek
		goto cE
	}
	a3 = cI
m:
	hL = 0
	*(*uint8)(unsafe.Add(a, uint32(a2)+5)) = uint8(hL)
	g0 = *(*int64)(unsafe.Add(a, uint32(a3)+32))
	if g0 != g0&l2 {
		goto j
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+12)))
	if hM&cE != 0 {
		goto j
	}
	if bv == 0 {
		goto cG
	}
cH:
	hO = 1
	*(*uint8)(unsafe.Add(a, uint32(a2)+5)) = uint8(hO)
j:
	el = ei + 1
	if bw != el {
		ei = el
		a2 = a2 + 12
		goto cD
	}
	goto cz
cF:
	hK = *(*int32)(unsafe.Add(a, uint32(by)+24))
	a3 = hK + bx*48
	goto m
cG:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+15)))
	if 253 < uint32((hN-75)&255) {
		goto j
	}
	goto cH
cA:
	base.MemoryFill(m, eg, int32(0), en)
	goto cB
z:
	m.StepsLeft = b - 1
	hV = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, y, c)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		i = B
		j = bB
		k = ab
		l = cK
		n = D
		o = cL
		p = au
		q = y
		r = F
		s = N
		t = 0
		goto a
	}
	u = hV
	goto A
B:
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	hY = *(*int32)(unsafe.Add(a, uint32(cM)+56))
	et = hY - 1
	*(*int32)(unsafe.Add(a, uint32(cM)+56)) = et
	v = cM
	bC = et
	goto C
D:
	switch u {
	case 0, 19:
		ah = v
		T = ab
		U = bC
		goto c
	default:
		aw = ab
		a8 = bC
		goto I
	case 7:
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+83)))
	if eu != 0 {
		ah = v
		T = ab
		U = eu
		goto c
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(v)+84)))
	if ev != 0 {
		ah = v
		T = ab
		U = ev
		goto c
	}
	h0 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+83)) = uint8(h0)
	h1 = *(*int32)(unsafe.Add(a, uint32(v)+220))
	if 0 < h1 {
		goto cI
	}
cJ:
	cN = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+332)) = uint16(cN)
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+328))
	*(*int32)(unsafe.Add(a, uint32(v)+328)) = h2 + 1
	bD = *(*int32)(unsafe.Add(a, uint32(v)+288))
	ew = base.B2i32(bD == cN)
	if bD == cN {
		ah = v
		T = bD
		U = ew
		goto c
	}
	av = bD
	cO = ew
	goto E
cI:
	*(*int32)(unsafe.Add(a, uint32(v)+320)) = 1
	goto cJ
F:
	m.StepsLeft = b - 1
	Fn1644(m, av, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	ex = 1
	h4 = m.G1
	if h4 == ex {
		i = B
		j = v
		k = av
		l = cO
		n = D
		o = u
		p = au
		q = y
		r = F
		s = N
		t = ex
		goto a
	}
	goto G
H:
	ey = *(*int32)(unsafe.Add(a, uint32(v)+288))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = 7
	bE = *(*int32)(unsafe.Add(a, uint32(ey)+164))
	h6 = base.B2i32(bE == 0)
	if bE == 0 {
		ah = bE
		T = av
		U = h6
		goto c
	}
	a7 = bE
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = 7
	h7 = *(*int32)(unsafe.Add(a, uint32(a7)+40))
	ez = h7 + 1
	*(*int32)(unsafe.Add(a, uint32(a7)+40)) = ez
	cP = *(*int32)(unsafe.Add(a, uint32(a7)+164))
	if cP != 0 {
		a7 = cP
		goto cK
	}
	ah = cP
	T = av
	U = ez
	goto c
J:
	eA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if eA != 0 {
		ae = eA
		af = aw
		ag = a8
		goto d
	}
	switch u - 100 {
	case 0:
		goto cL
	case 1:
		goto cM
	default:
	}
	h9 = base.B2i32(u == 516)
	if u == 516 {
		ae = 16924375
		af = aw
		ag = h9
		goto d
	}
	eB = 16823752
	ad = u & 255
	ia = base.B2i32(28 < uint32(ad))
	if 28 < uint32(ad) {
		ae = eB
		af = ad
		ag = ia
		goto d
	}
	cQ = int32(1) << (uint(ad) % 32) & 21037060
	if cQ != 0 {
		ae = eB
		af = ad
		ag = cQ
		goto d
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[36])))
	ae = ib
	af = ad
	ag = cQ
d:
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = ae
	bF = S + 32
	cR = af
	cS = ag
	goto K
cM:
	ae = 16879979
	af = aw
	ag = a8
	goto d
cL:
	ae = 16879957
	af = aw
	ag = a8
	goto d
L:
	m.StepsLeft = b - 1
	Fn1644(m, z, 16819180, bF)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		i = B
		j = bF
		k = cR
		l = cS
		n = D
		o = u
		p = au
		q = y
		r = F
		s = N
		t = 2
		goto a
	}
	goto M
N:
	ig = *(*int32)(unsafe.Add(a, uint32(D)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+17)))
	bG = base.B2i32(ih == 0)
	goto O
P:
	if bG != 0 {
		aE = bG
		W = T
		aF = U
		G = D
		H = au
		I = F
		J = N
		goto f
	}
	ij = *(*int32)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	ik = base.B2i32(a9 <= 0)
	if a9 <= 0 {
		aE = ik
		W = T
		aF = U
		G = D
		H = a9
		I = F
		J = N
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if eC != 0 {
		goto cN
	}
	bH = z
cO:
	cT = *(*int32)(unsafe.Add(a, uint32(bH)+92))
	if cT&1 == 0 {
		goto cP
	}
	eE = cT
cQ:
	ax = eE
	ai = bH
	bI = base.B2i32(a9 == 1)
	e = a9
	goto Q
cN:
	bH = eC
	goto cO
cP:
	eD = cT | 1
	*(*int32)(unsafe.Add(a, uint32(bH)+92)) = eD
	eE = eD
	goto cQ
R:
	if bI != 0 {
		bd = ax
		az = ai
		aA = bI
		aB = D
		V = F
		O = N
		goto g
	}
	ba = ax & 2
	goto S
T:
	if ba != 0 {
		eH = ax
		goto X
	}
	eF = ax | 2
	*(*int32)(unsafe.Add(a, uint32(ai)+92)) = eF
	cU = eF
	goto U
V:
	m.StepsLeft = b - 1
	io = Fn1661(m, ai)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		i = B
		j = cU
		k = ai
		l = ba
		n = D
		o = u
		p = e
		q = y
		r = F
		s = N
		t = 3
		goto a
	}
	eG = io
	goto W
Y:
	ir = base.B2i32(e == 2)
	if e == 2 {
		bd = ir
		az = ai
		aA = ba
		aB = D
		V = F
		O = N
		goto g
	}
	eI = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if eI != 0 {
		goto cR
	}
	aj = z
cS:
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	if e != 3 {
		goto cT
	}
	bc = eJ
	eR = 2
	cX = D
	cY = F
cU:
	cZ = int32(1) << (uint(eR) % 32)
	c0 = bc & cZ
	if c0 != 0 {
		bd = cZ
		az = bc
		aA = c0
		aB = cX
		V = cY
		O = aj
		goto g
	}
	eS = int32(int64(cZ) | int64(bc))
	*(*int32)(unsafe.Add(a, uint32(aj)+92)) = eS
	eT = eS
	eU = bc
	eV = c0
	eW = cX
	eX = cY
	eY = aj
	goto Z
cR:
	aj = eI
	goto cS
cT:
	bJ = e&2147483646 - 4
	ay = 2
	bK = eJ
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(1) << (uint(ay) % 32)
	eL = bK & eK
	if eL != 0 {
		goto cW
	}
	bL = int32(int64(eK) | int64(bK))
cX:
	eM = int32(2) << (uint(ay) % 32)
	eN = bL & eM
	if eN != 0 {
		goto cY
	}
	bb = int32(int64(bL) | int64(eM))
cZ:
	eO = 0
	if eN != 0 {
		goto c0
	}
	eP = eO
c1:
	if eP == 0 {
		goto c2
	}
c3:
	cV = 2
	cW = ay + cV
	eQ = base.B2i32(ay-cV != bJ)
	if ay-cV != bJ {
		ay = cW
		bK = bb
		goto cV
	}
	is = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		bd = is
		az = bb
		aA = cW
		aB = eQ
		V = bJ
		O = aj
		goto g
	}
	bc = bb
	eR = cW
	cX = eQ
	cY = bJ
	goto cU
cW:
	bL = bK
	goto cX
cY:
	bb = bL
	goto cZ
c0:
	eP = base.B2i32(eL != eO)
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(aj)+92)) = bb
	goto c3
aa:
	eZ = *(*int32)(unsafe.Add(a, uint32(z)+88))
	iu = base.B2i32(eZ == 0)
	if eZ == 0 {
		aE = iu
		W = az
		aF = aA
		G = aB
		H = e
		I = V
		J = O
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if e0 != 0 {
		goto c4
	}
	ak = z
c5:
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	if c1&1 == 0 {
		goto c6
	}
	bM = c1
c7:
	iv = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	c2 = 1
	c3 = iv | c2
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = c3
	iw = base.B2i32(e == c2)
	if e == c2 {
		aE = ak
		W = bM
		aF = iw
		G = c3
		H = e
		I = V
		J = O
		goto f
	}
	al = ak
	be = bM
	bN = bM & 2
	bO = c3
	goto ab
c4:
	ak = e0
	goto c5
c6:
	e1 = c1 | 1
	*(*int32)(unsafe.Add(a, uint32(ak)+92)) = e1
	bM = e1
	goto c7
ac:
	if bN != 0 {
		e5 = bN
		bf = bO
		goto ai
	}
	e2 = be | 2
	*(*int32)(unsafe.Add(a, uint32(al)+92)) = e2
	c4 = e2
	goto ad
ae:
	m.StepsLeft = b - 1
	iz = Fn1661(m, al)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		i = B
		j = al
		k = be
		l = c4
		n = bO
		o = u
		p = e
		q = y
		r = V
		s = O
		t = 4
		goto a
	}
	e3 = iz
	goto af
ag:
	iC = *(*int32)(unsafe.Add(a, uint32(al)+88))
	e4 = iC
	goto ah
aj:
	c5 = 2
	e6 = bf | c5
	*(*int32)(unsafe.Add(a, uint32(al)+88)) = e6
	iE = base.B2i32(e == c5)
	if e == c5 {
		aE = iE
		W = be
		aF = e6
		G = bf
		H = e
		I = V
		J = O
		goto f
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if e7 != 0 {
		goto c8
	}
	aC = z
c9:
	e8 = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	e9 = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	if e != 3 {
		goto da
	}
	bT = e9
	fe = 2
	ff = bf
	fg = e
	fh = e8
	fi = O
db:
	bU = int32(1) << (uint(fe) % 32)
	fj = bT & bU
	if fj == 0 {
		goto dc
	}
	fl = fj
dd:
	fm = bU
	fn = bT
	fo = fl
	fp = ff
	fq = fg
	db = int32(int64(bU) | int64(fh))
	fr = fi
de:
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = db
	fs = fm
	ft = fn
	fu = fo
	fv = fp
	fw = fq
	fx = db
	fy = fr
	goto ak
c8:
	aC = e7
	goto c9
da:
	aD = 2
	bP = e9
	fa = e8
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(1) << (uint(aD) % 32)
	bQ = bP & c6
	if bQ != 0 {
		goto dg
	}
	bR = int32(int64(c6) | int64(bP))
dh:
	c7 = int32(2) << (uint(aD) % 32)
	bS = bR & c7
	if bS != 0 {
		goto di
	}
	bg = int32(int64(bR) | int64(c7))
dj:
	fb = 0
	if bS != 0 {
		goto dk
	}
	fc = fb
dl:
	if fc == 0 {
		goto dm
	}
dn:
	c8 = int32(int64(c7) | int64(int32(int64(c6)|int64(fa))))
	c9 = 2
	da = aD + c9
	fd = base.B2i32(aD-c9 != e&2147483646-4)
	if aD-c9 != e&2147483646-4 {
		aD = da
		bP = bg
		fa = c8
		goto df
	}
	iF = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		fm = iF
		fn = bg
		fo = da
		fp = fd
		fq = bQ
		db = c8
		fr = bS
		goto de
	}
	bT = bg
	fe = da
	ff = fd
	fg = bQ
	fh = c8
	fi = bS
	goto db
dg:
	bR = bP
	goto dh
di:
	bg = bR
	goto dj
dk:
	fc = base.B2i32(bQ != fb)
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(aC)+92)) = bg
	goto dn
dc:
	fk = int32(int64(bU) | int64(bT))
	*(*int32)(unsafe.Add(a, uint32(aC)+92)) = fk
	fl = fk
	goto dd
al:
	fz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	am = fz
	bV = base.B2i32(fz == 0)
	goto am
an:
	if bV != 0 {
		aG = W
		bZ = bV
		goto aA
	}
	iI = *(*int32)(unsafe.Add(a, _consts[30]))
	bW = base.B2i32(iI == 0)
	goto ao
ap:
	if bW != 0 {
		dd = W
		fC = bW
		goto av
	}
	iK = *(*int32)(unsafe.Add(a, _consts[31]))
	bX = iK
	goto aq
ar:
	m.StepsLeft = b - 1
	iM = m.T0[bX].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		i = B
		j = am
		k = W
		l = bX
		n = G
		o = u
		p = H
		q = y
		r = I
		s = J
		t = 5
		goto a
	}
	dc = iM
	goto as
at:
	iP = 18703064
	iQ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = iQ - dc
	iR = 18703100
	iS = *(*int32)(unsafe.Add(a, _consts[33]))
	fA = iS - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = fA
	fB = fA
	goto au
aw:
	iU = *(*int32)(unsafe.Add(a, _consts[34]))
	bY = iU
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32))(m, am)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		i = B
		j = am
		k = dd
		l = bY
		n = G
		o = u
		p = H
		q = y
		r = I
		s = J
		t = 6
		goto a
	}
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	goto aC
aD:
	switch u {
	case 0:
		dg = B
		fJ = am
		dh = aG
		goto aU
	default:
		R = u
		goto b
	case 19:
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if iZ != 0 {
		fD = *(*int32)(unsafe.Add(a, uint32(c)+24))
		b0 = base.B2i32(fD == 0)
		aH = fD
		goto aE
	}
	R = 0
	goto b
aF:
	if b0 != 0 {
		fH = b0
		fI = aG
		goto aS
	}
	i1 = *(*int32)(unsafe.Add(a, _consts[30]))
	b1 = base.B2i32(i1 == 0)
	goto aG
aH:
	if b1 != 0 {
		fG = b1
		df = aG
		goto aN
	}
	i3 = *(*int32)(unsafe.Add(a, _consts[31]))
	b2 = i3
	goto aI
aJ:
	m.StepsLeft = b - 1
	i5 = m.T0[b2].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		i = b2
		j = aH
		k = aG
		l = bZ
		n = G
		o = u
		p = H
		q = y
		r = I
		s = J
		t = 7
		goto a
	}
	de = i5
	goto aK
aL:
	i8 = 18703064
	i9 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = i9 - de
	ja = 18703100
	jb = *(*int32)(unsafe.Add(a, _consts[33]))
	fE = jb - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = fE
	fF = fE
	goto aM
aO:
	jd = *(*int32)(unsafe.Add(a, _consts[34]))
	b3 = jd
	goto aP
aQ:
	m.StepsLeft = b - 1
	m.T0[b3].(func(*base.Module, int32))(m, aH)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		i = b3
		j = aH
		k = df
		l = bZ
		n = G
		o = u
		p = H
		q = y
		r = I
		s = J
		t = 8
		goto a
	}
	goto aR
aT:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	R = 0
	goto b
aV:
	fK = ac << 2
	fL = 0
	fM = base.B2i32(fK == fL)
	if fM == fL {
		goto do
	}
	fO = fM
dp:
	g1 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g1
	b4 = base.B2i32(0 < ac)
	di = fO
	goto aW
do:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryFill(m, fN, int32(0), fK)
	fO = fN
	goto dp
aX:
	if b4 != 0 {
		jk = *(*int32)(unsafe.Add(a, uint32(c)+4))
		fP = jk
		fQ = -1
		fR = 0
		goto aY
	}
	jj = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(jj)
	aS = dg
	cw = b4
	cx = dh
	aT = di
	aU = G
	bq = u
	aV = H
	aW = y
	aX = I
	aY = J
	goto i
a0:
	fV = a6 + w<<3
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	b7 = base.B2i32(fW <= 0)
	Q = fW
	A = fV
	goto a1
a2:
	if b7 != 0 {
		aa = b5
		bo = b7
		aP = b6
		K = Q
		Y = aI
		C = X
		L = aJ
		goto h
	}
	b8 = base.B2i32(ac < Q)
	goto a3
a4:
	if b8 != 0 {
		ao = b8
		ap = b6
		aq = aI
		ar = aJ
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	jo = base.B2i32(bh < 0)
	if bh < 0 {
		ao = jo
		ap = bh
		aq = aI
		ar = aJ
		goto e
	}
	jp = base.B2i32(a5 == 0)
	if a5 == 0 {
		ao = jp
		ap = bh
		aq = aI
		ar = aJ
		goto e
	}
	aK = Q - 1
	b9 = a5
	an = bh
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	if an < ca {
		goto dr
	}
	fX = an - ca
	dj = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dj != 0 {
		b9 = dj
		an = fX
		goto dq
	}
	ao = dj
	ap = fX
	aq = ca
	ar = aK
e:
	jt = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(S))) = fY
	dk = fY
	dl = ao
	aL = ap
	dm = aq
	bj = ar
	goto a5
dr:
	bi = *(*int32)(unsafe.Add(a, uint32(b9)+24))
	if bi == 0 {
		ao = bi
		ap = an
		aq = ca
		ar = aK
		goto e
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cb = jq + aK<<2
	jr = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jr != 0 {
		ao = bi
		ap = an
		aq = cb
		ar = aK
		goto e
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(P)+5)))
	if js != 0 {
		bl = b5
		dp = bi
		dq = an
		Z = cb
		E = aK
		goto bp
	}
	ao = bi
	ap = an
	aq = cb
	ar = aK
	goto e
a6:
	m.StepsLeft = b - 1
	Fn1644(m, z, 16839455, S)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		i = dk
		j = dl
		k = aL
		l = P
		n = Q
		o = dm
		p = X
		q = w
		r = bj
		s = A
		t = 9
		goto a
	}
	goto a7
a8:
	fZ = 1
	jx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if jx == 0 {
		R = fZ
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = base.B2i32(f0 == 0)
	aM = f0
	bk = fZ
	goto a9
ba:
	if cc != 0 {
		f4 = cc
		f5 = aL
		goto bn
	}
	jz = *(*int32)(unsafe.Add(a, _consts[30]))
	cd = base.B2i32(jz == 0)
	goto bb
bc:
	if cd != 0 {
		f3 = cd
		do = aL
		goto bi
	}
	jB = *(*int32)(unsafe.Add(a, _consts[31]))
	ce = jB
	goto bd
be:
	m.StepsLeft = b - 1
	jD = m.T0[ce].(func(*base.Module, int32) int32)(m, aM)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		i = ce
		j = aM
		k = aL
		l = P
		n = Q
		o = bk
		p = X
		q = w
		r = bj
		s = A
		t = 10
		goto a
	}
	dn = jD
	goto bf
bg:
	jG = 18703064
	jH = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = jH - dn
	jI = 18703100
	jJ = *(*int32)(unsafe.Add(a, _consts[33]))
	f1 = jJ - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = f1
	f2 = f1
	goto bh
bj:
	jL = *(*int32)(unsafe.Add(a, _consts[34]))
	cf = jL
	goto bk
bl:
	m.StepsLeft = b - 1
	m.T0[cf].(func(*base.Module, int32))(m, aM)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		i = cf
		j = aM
		k = do
		l = P
		n = Q
		o = bk
		p = X
		q = w
		r = bj
		s = A
		t = 11
		goto a
	}
	goto bm
bo:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	R = bk
	goto b
bq:
	bm = dq*48 + dp
	*(*int32)(unsafe.Add(a, uint32(Z))) = bm
	lC = *(*int64)(unsafe.Add(a, uint32(bm)+32))
	lD = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = lC | lD
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if jQ == 0 {
		goto n
	}
	if 15 < uint32(w) {
		goto k
	}
	if 16 < Q {
		goto k
	}
	if int32(uint32(cF)>>(uint(w)%32))&1 != 0 {
		goto k
	}
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	jS = int32(int64(jR) | int64(int32(1)<<(uint(E)%32)))
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(jS)
k:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+15)))
	if jT != 74 {
		goto n
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	jV = jU | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(jV)
n:
	f6 = base.B2i32(X < E)
	if 32 < Q {
		goto o
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(w) < 32 {
		goto ds
	}
	f7 = 0
dt:
	if jW&f7 == 0 {
		goto o
	}
	jX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	f8 = int32(int64(jX) | int64(int32(1)<<(uint(E)%32)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f8
	cg = f8
p:
	if X < E {
		goto du
	}
	bn = X
dv:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+15)))
	j0 = base.B2i32(uint32((gb-75)&255) < 254)
	if uint32((gb-75)&255) < 254 {
		aa = bl
		bo = j0
		aP = f6
		K = cg
		Y = Z
		C = bn
		L = E
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if gc != 0 {
		gh = gc
		gi = f6
		gj = cg
		goto q
	}
	j1 = base.B2i32(w == 0)
	if w == 0 {
		aa = bl
		bo = a6
		aP = w
		K = j1
		Y = Z
		C = bn
		L = E
		goto h
	}
	ch = a6
	dr = w
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ch)))
	j2 = base.B2i32(gd <= 0)
	if gd <= 0 {
		gh = ch
		gi = dr
		gj = j2
		goto q
	}
	ge = ch + 8
	ds = dr - 1
	gf = 0
	gg = base.B2i32(ds == gf)
	if gg == gf {
		ch = ge
		dr = ds
		goto dw
	}
	aa = bl
	bo = ge
	aP = ds
	K = gg
	Y = Z
	C = bn
	L = E
	goto h
o:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+12)))
	jY = base.B2i32(f9&1 == 0)
	if f9&1 == 0 {
		cg = jY
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ga = jZ & -2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ga
	*(*int32)(unsafe.Add(a, uint32(a1))) = 1
	cg = ga
	goto p
ds:
	f7 = int32(1) << (uint(w) % 32)
	goto dt
du:
	bn = E
	goto dv
q:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ci = base.B2i32(j3 == 0)
	dt = gh
	aN = gi
	cj = gj
	ck = bn
	goto br
bs:
	if ci != 0 {
		gr = ci
		gs = dt
		gt = aN
		goto bK
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cl = base.B2i32(gk == 0)
	aO = gk
	goto bt
bu:
	if cl != 0 {
		gp = cl
		gq = aN
		goto bH
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[30]))
	cm = base.B2i32(j6 == 0)
	goto bv
bw:
	if cm != 0 {
		gn = cm
		dv = aN
		goto bC
	}
	j8 = *(*int32)(unsafe.Add(a, _consts[31]))
	cn = j8
	goto bx
by:
	m.StepsLeft = b - 1
	ka = m.T0[cn].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		i = cn
		j = aO
		k = aN
		l = P
		n = cj
		o = Z
		p = ck
		q = w
		r = E
		s = A
		t = 12
		goto a
	}
	du = ka
	goto bz
bA:
	kd = 18703064
	ke = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = ke - du
	kf = 18703100
	kg = *(*int32)(unsafe.Add(a, _consts[33]))
	gl = kg - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = gl
	gm = gl
	goto bB
bD:
	ki = *(*int32)(unsafe.Add(a, _consts[34]))
	co = ki
	goto bE
bF:
	m.StepsLeft = b - 1
	m.T0[co].(func(*base.Module, int32))(m, aO)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		i = co
		j = aO
		k = dv
		l = P
		n = cj
		o = Z
		p = ck
		q = w
		r = E
		s = A
		t = 13
		goto a
	}
	goto bG
bI:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	goto bJ
bL:
	*(*int32)(unsafe.Add(a, uint32(bv))) = 1
	R = 0
	goto b
bM:
	gu = P + 12
	cp = w + 1
	gv = base.B2i32(ac != cp)
	if ac != cp {
		b5 = aa
		fS = gv
		b6 = aP
		P = gu
		fT = K
		aI = Y
		X = C
		w = cp
		aJ = L
		fU = A
		goto aZ
	}
	dw = gv
	as = gu
	at = cp
	goto bN
bO:
	dx = C + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(dx)
	if C < 0 {
		aS = aa
		cw = dw
		cx = dx
		aT = as
		aU = K
		bq = Y
		aV = C
		aW = at
		aX = L
		aY = A
		goto i
	}
	kp = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cq = kp
	dy = dx
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if kq == 0 {
		kr = *(*int32)(unsafe.Add(a, uint32(bA)+16))
		ks = *(*int32)(unsafe.Add(a, uint32(kr)))
		*(*int32)(unsafe.Add(a, uint32(S)+16)) = ks
		cr = S + 16
		dA = cq
		aQ = dy
		goto bP
	}
	gw = cq + 4
	dz = dy - 1
	if dz != 0 {
		cq = gw
		dy = dz
		goto dx
	}
	aS = aa
	cw = gw
	cx = dz
	aT = as
	aU = K
	bq = Y
	aV = C
	aW = at
	aX = L
	aY = A
	goto i
bQ:
	m.StepsLeft = b - 1
	Fn1644(m, z, 16839455, cr)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		i = cr
		j = dA
		k = aQ
		l = as
		n = K
		o = Y
		p = C
		q = at
		r = L
		s = A
		t = 14
		goto a
	}
	goto bR
bS:
	gx = 1
	kw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if kw == 0 {
		R = gx
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cs = base.B2i32(gy == 0)
	aR = gy
	bp = gx
	goto bT
bU:
	if cs != 0 {
		gC = cs
		gD = aQ
		goto b7
	}
	ky = *(*int32)(unsafe.Add(a, _consts[30]))
	ct = base.B2i32(ky == 0)
	goto bV
bW:
	if ct != 0 {
		gB = ct
		dC = aQ
		goto b2
	}
	kA = *(*int32)(unsafe.Add(a, _consts[31]))
	cu = kA
	goto bX
bY:
	m.StepsLeft = b - 1
	kC = m.T0[cu].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		i = cu
		j = aR
		k = aQ
		l = as
		n = K
		o = bp
		p = C
		q = at
		r = L
		s = A
		t = 15
		goto a
	}
	dB = kC
	goto bZ
b0:
	kF = 18703064
	kG = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = kG - dB
	kH = 18703100
	kI = *(*int32)(unsafe.Add(a, _consts[33]))
	gz = kI - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = gz
	gA = gz
	goto b1
b3:
	kK = *(*int32)(unsafe.Add(a, _consts[34]))
	cv = kK
	goto b4
b5:
	m.StepsLeft = b - 1
	m.T0[cv].(func(*base.Module, int32))(m, aR)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		i = cv
		j = aR
		k = dC
		l = as
		n = K
		o = bp
		p = C
		q = at
		r = L
		s = A
		t = 16
		goto a
	}
	goto b6
b8:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	R = bp
	goto b
b9:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kP
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	kS = kQ&1 | kR&254
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(kS)
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cy
	kT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if kU != 0 {
		goto dy
	}
	gE = cy
dz:
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(gE)
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	kY = kW&251 | kX<<1&4
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(kY)
	kZ = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(kZ)
	cD = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.F64_le(cD, float64(1)) != 0 {
		br = cy
		goto l
	}
	if base.F64_le(cD, float64(2e+09)) != 0 {
		goto dA
	}
	br = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(cD))>>52))*10 - 10220
l:
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(br)
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if 8 <= uint64(a0) {
		goto dB
	}
	if uint64(a0) < 2 {
		dH = 0
		goto dC
	}
	dU = a0
	gR = 40
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = dU << 1
	gS = gR - 10
	if uint64(dU) < 4 {
		dU = g7
		gR = gS
		goto dD
	}
	dV = g7
	dG = gS
r:
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(dV)&7<<1)+uint32(_consts[37]))))
	dH = dG + k1 - 10
dC:
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(dH)
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k2<<12&4096 | k3&-4097
	dI = dH
	dJ = br
	goto ca
dy:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gE = kV
	goto dz
dA:
	aZ = base.I64_trunc_sat_f64_u(cD)
	if 8 <= uint64(aZ) {
		goto dE
	}
	if uint64(aZ) < 2 {
		br = cy
		goto l
	}
	dQ = aZ
	gK = 40
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = dQ << 1
	gL = gK - 10
	if uint64(dQ) < 4 {
		dQ = g4
		gK = gL
		goto dF
	}
	dR = g4
	dE = gL
s:
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(dR)&7<<1)+uint32(_consts[37]))))
	br = dE + k0 - 10
	goto l
dE:
	gF = 40
	if 256 <= uint64(aZ) {
		goto dG
	}
	cB = aZ
	dD = gF
dH:
	if uint64(cB) < 16 {
		dR = cB
		dE = dD
		goto s
	}
	dP = cB
	gI = dD
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int64(uint64(dP) >> 1)
	gJ = gI + 10
	if 31 < uint64(dP) {
		dP = g3
		gI = gJ
		goto dI
	}
	dR = g3
	dE = gJ
	goto s
dG:
	dO = aZ
	gG = gF
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = int64(uint64(dO) >> 4)
	gH = gG + 40
	if 4095 < uint64(dO) {
		dO = g2
		gG = gH
		goto dJ
	}
	cB = g2
	dD = gH
	goto dH
dB:
	gM = 40
	if 256 <= uint64(a0) {
		goto dK
	}
	cC = a0
	dF = gM
dL:
	if uint64(cC) < 16 {
		dV = cC
		dG = dF
		goto r
	}
	dT = cC
	gP = dF
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int64(uint64(dT) >> 1)
	gQ = gP + 10
	if 31 < uint64(dT) {
		dT = g6
		gP = gQ
		goto dM
	}
	dV = g6
	dG = gQ
	goto r
dK:
	dS = a0
	gN = gM
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int64(uint64(dS) >> 4)
	gO = gN + 40
	if 4095 < uint64(dS) {
		dS = g5
		gN = gO
		goto dN
	}
	cC = g5
	dF = gO
	goto dL
cb:
	m.StepsLeft = b - 1
	k5 = Fn2494(m, aS, d)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		i = aS
		j = dI
		k = dJ
		l = aT
		n = aU
		o = bq
		p = aV
		q = aW
		r = aX
		s = aY
		t = 17
		goto a
	}
	bs = k5
	goto cc
cd:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if gT&1 == 0 {
		R = bs
		goto b
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dK = base.B2i32(gU == 0)
	bt = gT
	bu = gU
	goto ce
cf:
	if dK != 0 {
		gZ = bt
		goto cu
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[30]))
	cz = base.B2i32(k9 == 0)
	goto cg
ch:
	if cz != 0 {
		gX = cz
		dM = bt
		goto cn
	}
	lb = *(*int32)(unsafe.Add(a, _consts[31]))
	cA = lb
	goto ci
cj:
	m.StepsLeft = b - 1
	ld = m.T0[cA].(func(*base.Module, int32) int32)(m, bu)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		i = cA
		j = bt
		k = bu
		l = aT
		n = aU
		o = bs
		p = aV
		q = aW
		r = aX
		s = aY
		t = 18
		goto a
	}
	dL = ld
	goto ck
cl:
	lg = 18703064
	lh = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = lh - dL
	li = 18703100
	lj = *(*int32)(unsafe.Add(a, _consts[33]))
	gV = lj - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = gV
	gW = gV
	goto cm
co:
	ll = *(*int32)(unsafe.Add(a, _consts[34]))
	dN = ll
	goto cp
cq:
	m.StepsLeft = b - 1
	m.T0[dN].(func(*base.Module, int32))(m, bu)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		i = dN
		j = dM
		k = bu
		l = aT
		n = aU
		o = bs
		p = aV
		q = aW
		r = aX
		s = aY
		t = 19
		goto a
	}
	goto cr
cs:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	gY = lp
	goto ct
cv:
	lr = gZ & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(lr)
	goto cw
cx:
	m.G0 = S + 48
	m.StepsLeft = b
	return R
}
func Fn2505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, iX, iY, iZ, i0, i1, h, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var bv, at, au, aC, ac, dl, dm, eH, dn, eI, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, jr, js, jt, ju, jv, jw, jx int32
	var l, jy, eJ, jz, bw, f, jA, eK, jB, eL, eM, dD, jC, eN, jD, jE int32
	var eO, eP, b, jF, dE, jG, eQ, dF, eR, eS, eT, g, j, k, n, o int32
	var eU, bx, dG, by, d, bz, bA, eV, P, eW, Q, bB, R, T, jH, jI int32
	var jJ, cj, e, dH, jK, dI, jL, ck, dJ, cl, jM, eX, eY, a2, aD, eZ int32
	var e0, dK, a3, dL, jN, dM, jO, jP, e1, e2, jQ, dN, jR, jS, a4, bC int32
	var aK, aL, jT, e3, jU, jV, e4, jW, dO, jX, e5, jY, e6, e7, a5, aM int32
	var e8, e9, fa, jZ, j0, j1, j2, bD, a6, a7, j3, fb, j4, j5, j6, dP int32
	var j7, fc, j8, fd, fe, a8, ff, fg, fh, bE, cm, bF, bG, bH, j9, cn int32
	var fi, fj, fk, co, bI, bJ, bK, aN, Z, S, ka, kb, cp, kc, fl, kd int32
	var fm, fn, ke, fo, kf, fp, kg, aa, a9, bL, aE, kh, fq, ki, kj, kk int32
	var dQ, kl, fr, km, fs, ft, ba, fu, fv, fw, cq, fx, cr, kn, fy, ko int32
	var bM, cs, kp, fz, kq, fA, kr, ks, dR, kt, ct, ku, fB, fC, bN, fD int32
	var fE, fF, dS, fG, cu, cv, kv, kw, bb, kx, ky, fH, fI, fJ, cw, av int32
	var aO, aw, ax, p, kz, kA, cx, kB, fK, kC, fL, kD, fM, kE, cy, bO int32
	var kF, fN, kG, fO, kH, kI, dT, kJ, cz, kK, fP, fQ, bP, fR, fS, fT int32
	var ay, dU, dV, bQ, kL, kM, fU, kN, bR, bS, bc, kO, fV, kP, fW, kQ int32
	var kR, dW, kS, fX, kT, fY, fZ, bT, f0, f1, f2, f3, f4, cA, kU, kV int32
	var f5, kW, bd, bU, bV, kX, f6, kY, kZ, k0, dX, k1, f7, k2, f8, f9 int32
	var be, ga, gb, gc, gd, ge, gf, cB, k3, gg, gh, k4, bf, bW, bX, bY int32
	var k5, gi, k6, k7, k8, dY, k9, gj, la, gk, gl, bg, gm, gn, gp, gq int32
	var gr, cC, lb, lc, ld, gs, le, bh, bZ, aP, aQ, lf, gt, lg, lh, li int32
	var dZ, lj, gu, lk, gv, gw, bi, gx, gy, gz, gA, cD, cE, ll, lm, gB int32
	var ln, bj, b0, b1, lo, gC, lp, cF, lq, lr, ls, lt, lu, aR, lv, lw int32
	var lx, ly, lz, lA, lB, az, cG, cH, cI, cJ, d0, gD, lC, lD, lE, lF int32
	var lG, lH, lI, gE, lJ, lK, gF, lL, cK, gG, gH, lM, gI, lN, lO, d1 int32
	var lP, cL, lQ, lR, aS, d2, d3, lS, lT, lU, lV, gJ, lW, lX, lY, lZ int32
	var l5, l6, l7, aT, l8, l9, ma, gK, mb, d4, mc, gL, md, gM, gN, gO int32
	var bk, gP, gQ, gR, gS, gT, cM, me, mf, gU, mg, b2, b3, bl, mh, gV int32
	var mi, gW, mj, mk, d5, ml, gX, mm, gY, gZ, b4, g0, g1, g2, g3, g4 int32
	var d6, mn, d7, mo, g5, g6, g7, g8, d8, g9, ha, hb, hc, hd, d9, ea int32
	var eb, cN, cO, mp, he, mq, hf, hg, ec, hh, cP, b5, cQ, af, aU, ag int32
	var mr, hi, cR, cS, ms, hj, mt, b6, bm, b7, mu, hk, mv, hl, mw, mx int32
	var hm, my, ed, mz, hn, ho, b8, hp, cT, cU, mA, mB, mC, cV, ee, mD int32
	var hq, hr, mE, aV, hs, mF, ht, hu, mG, hv, hw, hx, b9, cW, cX, mH int32
	var mI, hy, hz, ad, hA, aW, ae, bn, aF, hB, bo, bp, hC, cY, ef, mJ int32
	var mK, aA, cZ, mL, mM, mN, aG, mO, c0, mP, hD, mQ, ca, bq, mR, hE int32
	var mS, mT, mU, eg, mV, eh, mW, hF, mX, br, hG, hH, hI, ei, cb, bs int32
	var mY, hJ, c1, hK, hL, hM, c2, mZ, aH, m0, hN, ej, m1, c3, hO, hP int32
	var hQ, hR, cc, hS, m2, ek, m3, el, c4, hT, em, m4, c5, hU, hV, en int32
	var m5, c6, m6, eo, m7, ep, m8, cd, hW, m9, c7, hX, hY, eq, c8, hZ int32
	var er, h0, h1, h2, h3, h4, h5, h6, ce, aX, aY, ah, q, U, ai, O int32
	var V, W, X, na, nb, c9, nc, nd, ne, nf, da, ng, nh, ni, es, nj int32
	var nk, nl, db, nm, et, nn, no, h7, h8, np, h9, eu, nq, ia, nr, bt int32
	var ev, ns, ib, nt, dc, cf, nu, ic, nv, id, nw, nx, ew, ny, dd, nz int32
	var ie, ig, cg, ih, ii, ij, Y, ex, ey, aI, nA, nB, ik, nC, de, ch int32
	var aB, nD, il, nE, nF, nG, ez, nH, df, nI, im, aJ, eA, in, io, ip int32
	var iq, nJ, ir, nK, ab, dg, nL, is, nM, nN, nO, it, nP, iu, nQ, aZ int32
	var nR, iv, nS, nT, nU, nV, nW, dh, nX, nY, di, nZ, n0, n1, eB, n2 int32
	var n3, iw, n4, n5, ix, iy, iz, iA, dj, n6, n7, eC, n8, n9, oa, iB int32
	var ob, oc, od, iC, iD, oe, iE, bu, of, eD, iF, eE, iG, iH, og, iI int32
	var iJ, iK, iL, eF, iM, ci, a0, a1, oh, dk, oi, iN, oj, iO, iP, iQ int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, ok, iR, iS, ol, om, on int32
	var eG, iT, iU, iV, iW, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, oo, op, oq, or, os, ot int32
	var i, ou, ov, ow int32
	_, _ = n3, n4
	N = 0
	iX = m.G1
	if iX == 2 {
		goto r
	}
	bv = l0
	at = l1
	au = l2
	aC = l3
	ac = l4
	dl = N
	dm = N
	eH = N
	dn = N
	eI = N
	do = N
	dp = N
	dq = N
	dr = N
	ds = N
	dt = N
	du = N
	dv = N
	dw = N
	dx = N
	dy = N
	dz = N
	dA = N
	dB = N
	dC = N
s:
	jr = m.G1
	if jr == 2 {
		goto t
	}
	l = N
u:
	jy = m.G1
	if jy == 0 {
		goto v
	}
	bw = eH
	f = eI
w:
	jA = m.G1
	if jA == 0 {
		goto x
	}
	dD = dm
y:
	jC = m.G1
	eN = 0
	if base.B2i32(jC == eN)|base.B2i32(l == eN) != 0 {
		goto z
	}
	eO = bw
A:
	eP = dD
	b = eO
B:
	jF = m.G1
	if jF != 0 {
		goto C
	}
	dE = base.B2i32(at == 0)
D:
	jG = m.G1
	if jG == 0 {
		goto E
	}
	eS = dE
	eT = do
	g = dx
	j = dy
	k = dz
	n = dA
	o = dB
F:
	eU = bv
	bx = dl
	dG = eS
	by = dn
	d = eT
	bz = dp
	bA = dq
	eV = dr
	P = ds
	eW = dt
	Q = du
	bB = dv
	R = dw
	T = dC
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jH = m.G1
	if jH == 0 {
		goto H
	}
	cj = eU
	e = eV
	dH = eW
I:
	jK = m.G1
	if jK == 0 {
		goto J
	}
	eX = cj
	eY = dG
	a2 = dH
K:
	aD = eX
	eZ = bx
	e0 = eY
	dK = by
	a3 = bz
	dL = bA
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jN = m.G1
	if jN != 0 {
		goto M
	}
	dM = base.B2i32(aD == 1)
N:
	jO = m.G1
	if jO == 0 {
		goto O
	}
	a4 = eZ
	bC = dM
	aK = dK
	aL = dL
P:
	jT = m.G1
	if bC != 0 {
		goto Q
	}
	e3 = 1
R:
	if e3 != 0 {
		goto S
	}
	e5 = bC
T:
	jY = m.G1
	if jY == 0 {
		goto U
	}
	aM = a4
	e8 = e5
	e9 = aK
	fa = aL
V:
	jZ = m.G1
	if jZ == 0 {
		goto W
	}
	bD = e8
	a6 = e9
	a7 = fa
X:
	j3 = m.G1
	if bD != 0 {
		goto Y
	}
	fb = 1
Z:
	if fb != 0 {
		goto aa
	}
	fc = bD
ab:
	j8 = m.G1
	if j8 == 0 {
		goto ac
	}
	ff = aM
	fg = fc
	fh = a3
ad:
	bE = ff
	cm = fg
	bF = a6
	bG = fh
	bH = a7
e:
	j9 = m.G1
	if j9 == 0 {
		goto ae
	}
	fj = aD
	fk = cm
af:
	co = fj
	bI = bE
	bJ = fk
	bK = bF
	aN = bG
	Z = bH
	S = a2
f:
	ka = m.G1
	if ka == 0 {
		goto ag
	}
	cp = co
ah:
	kc = m.G1
	if kc == 0 {
		goto ai
	}
	aa = cp
	a9 = bI
	bL = bJ
	aE = bK
aj:
	kh = m.G1
	if bL != 0 {
		goto ak
	}
	fq = 1
al:
	if fq != 0 {
		goto am
	}
	fr = bL
an:
	km = m.G1
	if km == 0 {
		goto ao
	}
	fu = a9
	fv = fr
	fw = aN
ap:
	cq = fu
	fx = fv
	cr = fw
aq:
	kn = m.G1
	if kn == 0 {
		goto ar
	}
	bM = fx
	cs = bB
as:
	kp = m.G1
	if bM != 0 {
		goto at
	}
	fz = 1
au:
	if fz != 0 {
		goto av
	}
	ct = cs
aw:
	ku = m.G1
	if ku == 0 {
		goto ax
	}
	fD = cq
	fE = bM
	fF = cr
ay:
	dS = fD
	fG = fE
	cu = fF
	cv = ct
az:
	kv = m.G1
	if kv == 0 {
		goto aA
	}
	fI = dS
	fJ = fG
aB:
	cw = aa
	av = fI
	aO = fJ
	aw = aE
	ax = cu
	p = cv
g:
	kz = m.G1
	if kz == 0 {
		goto aC
	}
	cx = cw
aD:
	kB = m.G1
	if kB == 0 {
		goto aE
	}
	cy = cx
	bO = aO
aF:
	kF = m.G1
	if bO != 0 {
		goto aG
	}
	fN = 1
aH:
	if fN != 0 {
		goto aI
	}
	cz = cy
aJ:
	kK = m.G1
	if kK == 0 {
		goto aK
	}
	fR = av
	fS = bO
	fT = ax
aL:
	ay = cz
	dU = fR
	dV = fS
	bQ = fT
aM:
	kL = m.G1
	if kL == 0 {
		goto aN
	}
	bR = dU
	bS = dV
	bc = aw
aO:
	kO = m.G1
	if bS != 0 {
		goto aP
	}
	fV = 1
aQ:
	if fV != 0 {
		goto aR
	}
	fX = bS
aS:
	kT = m.G1
	if kT == 0 {
		goto aT
	}
	f0 = fX
	f1 = bc
	f2 = bQ
aU:
	f3 = f0
	f4 = f1
	cA = f2
aV:
	kU = m.G1
	if kU == 0 {
		goto aW
	}
	bd = bR
	bU = f3
	bV = f4
aX:
	kX = m.G1
	if bU != 0 {
		goto aY
	}
	f6 = 1
aZ:
	if f6 != 0 {
		goto a0
	}
	f7 = bU
a1:
	k2 = m.G1
	if k2 == 0 {
		goto a2
	}
	gb = bd
	gc = f7
	gd = cA
a3:
	ge = gb
	gf = gc
	cB = gd
a4:
	k3 = m.G1
	if k3 == 0 {
		goto a5
	}
	bf = ge
	bW = gf
	bX = bV
	bY = Z
a6:
	k5 = m.G1
	if bW != 0 {
		goto a7
	}
	gi = 1
a8:
	if gi != 0 {
		goto a9
	}
	gj = bW
ba:
	la = m.G1
	if la == 0 {
		goto bb
	}
	gm = bf
	gn = gj
	gp = cB
bc:
	gq = gm
	gr = gn
	cC = gp
bd:
	lb = m.G1
	if lb == 0 {
		goto be
	}
	bh = gq
	bZ = gr
	aP = bX
	aQ = bY
bf:
	lf = m.G1
	if bZ != 0 {
		goto bg
	}
	gt = 1
bh:
	if gt != 0 {
		goto bi
	}
	gu = bZ
bj:
	lk = m.G1
	if lk == 0 {
		goto bk
	}
	gy = bh
	gz = gu
	gA = aP
	cD = cC
	cE = aQ
bl:
	ll = m.G1
	if ll == 0 {
		goto bm
	}
	bj = gy
	b0 = gz
	b1 = gA
bn:
	lo = m.G1
	if b0 != 0 {
		goto bo
	}
	gC = 1
bp:
	if gC != 0 {
		goto bq
	}
	gL = b0
br:
	md = m.G1
	if md == 0 {
		goto bs
	}
	gP = bj
	gQ = gL
	gR = cD
bt:
	gS = gP
	gT = gQ
	cM = gR
bu:
	me = m.G1
	if me == 0 {
		goto bv
	}
	b2 = gS
	b3 = gT
	bl = b1
bw:
	mh = m.G1
	if b3 != 0 {
		goto bx
	}
	gV = 1
by:
	if gV != 0 {
		goto bz
	}
	gX = b3
bA:
	mm = m.G1
	if mm == 0 {
		goto bB
	}
	g0 = gX
	g1 = bl
	g2 = cM
bC:
	g3 = g0
	g4 = g1
	d6 = g2
bD:
	mn = m.G1
	if mn == 0 {
		goto bE
	}
	ha = b2
	hb = g3
	hc = g4
	hd = d6
bF:
	d9 = ha
	ea = hb
	eb = hc
	cN = hd
	cO = cE
j:
	mp = m.G1
	if mp == 0 {
		goto bG
	}
	cP = ay
	b5 = d9
	cQ = ea
	af = eb
	aU = cN
	ag = cO
h:
	mr = m.G1
	if mr == 0 {
		goto bH
	}
	cR = cP
	cS = cQ
bI:
	ms = m.G1
	if ms == 0 {
		goto bJ
	}
	b6 = cR
	bm = b5
	b7 = cS
bK:
	mu = m.G1
	if b7 != 0 {
		goto bL
	}
	hk = 1
bM:
	if hk != 0 {
		goto bN
	}
	ed = b6
bO:
	mz = m.G1
	if mz == 0 {
		goto bP
	}
	hp = ed
	cT = bm
	cU = b7
bQ:
	mA = m.G1
	if mA == 0 {
		goto bR
	}
	cV = hp
	ee = aU
bS:
	mD = m.G1
	if mD == 0 {
		goto bT
	}
	hy = cV
	hz = cT
	ad = cU
	hA = af
	aW = ee
	ae = ag
	bn = S
	aF = T
bU:
	hB = hy
	bo = hz
	bp = hA
	hC = P
	cY = Q
	ef = R
bV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mJ = m.G1
	if mJ == 0 {
		goto bW
	}
	aA = hB
	cZ = hC
bX:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(l == 13) != 0 {
		goto bY
	}
	aG = ef
bZ:
	mO = m.G1
	if mO != 0 {
		goto b0
	}
	c0 = base.B2i32(aA == aG)
b1:
	mP = m.G1
	if mP == 0 {
		goto b2
	}
	ca = c0
	bq = cY
b3:
	mR = m.G1
	if ca != 0 {
		goto b4
	}
	hE = 1
b5:
	if hE != 0 {
		goto b6
	}
	eh = aA
b7:
	mW = m.G1
	if mW == 0 {
		goto b8
	}
	hH = ca
	hI = bq
b9:
	ei = eh
	cb = hH
	bs = hI
k:
	mY = m.G1
	if mY == 0 {
		goto ca
	}
	hL = ei
	hM = bo
	c2 = bp
cb:
	mZ = m.G1
	if mZ == 0 {
		goto cc
	}
	h0 = hL
	h1 = hM
	h2 = ad
	h3 = c2
	h4 = ae
	h5 = cb
	h6 = aG
cd:
	ce = h0
	aX = h1
	aY = h2
	ah = h3
	q = aW
	U = h4
	ai = h5
	O = bn
	V = bs
	W = h6
	X = aF
d:
	na = m.G1
	if na == 0 {
		goto ce
	}
	c9 = ce
cf:
	nc = m.G1
	if nc == 0 {
		goto cg
	}
	da = c9
ch:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(l == 15) != 0 {
		goto ci
	}
	es = da
cj:
	nj = m.G1
	if nj|es == 0 {
		goto ck
	}
	db = es
cl:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(l == 16) != 0 {
		goto cm
	}
	h7 = db
cn:
	h8 = h7
co:
	np = m.G1
	if np == 0 {
		goto cp
	}
	bt = h8
	ev = aY
cq:
	ns = m.G1
	if ns == 0 {
		goto cr
	}
	dc = aX
	cf = ev
cs:
	nu = m.G1
	if cf != 0 {
		goto ct
	}
	ic = 1
cu:
	if ic != 0 {
		goto cv
	}
	dd = dc
cw:
	nz = m.G1
	if nz == 0 {
		goto cx
	}
	ih = cf
	ii = ah
	ij = ai
cy:
	Y = dd
	ex = ih
	ey = ii
	aI = ij
l:
	nA = m.G1
	if nA == 0 {
		goto cz
	}
	de = bt
	ch = ex
	aB = ey
cA:
	nD = m.G1
	if ch != 0 {
		goto cB
	}
	il = 1
cC:
	if il != 0 {
		goto cD
	}
	df = de
cE:
	nI = m.G1
	if nI == 0 {
		goto cF
	}
	in = df
	io = ch
cG:
	ip = in
	iq = io
cH:
	nJ = m.G1
	if nJ == 0 {
		goto cI
	}
	ab = ip
	dg = iq
cJ:
	nL = m.G1
	if nL == 0 {
		goto cK
	}
	aZ = dg
cL:
	nR = m.G1
	if aZ != 0 {
		goto cM
	}
	iv = 1
cN:
	if iv != 0 {
		goto cO
	}
cP:
	nV = m.G1
	if nV == 0 {
		goto cQ
	}
	dh = ab
cR:
	nX = m.G1
	if nX == 0 {
		goto cS
	}
	di = dh
cT:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(l == 20) != 0 {
		goto cU
	}
	eB = di
cV:
	n2 = m.G1
	if n2 == 0 {
		goto cW
	}
	iy = eB
	iz = aZ
cX:
	iA = iy
	dj = iz
cY:
	n6 = m.G1
	if n6 == 0 {
		goto cZ
	}
	eC = iA
c0:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(l == 21) != 0 {
		goto c1
	}
c2:
	oa = m.G1
	if oa == 0 {
		bu = dj
		goto c
	}
	iB = dj
c3:
	ob = m.G1
	if ob == 0 {
		goto c4
	}
	iE = iB
c5:
	bu = iE
c:
	of = m.G1
	if of == 0 {
		goto c6
	}
	iO = bu
	iP = aB
	iQ = aI
c7:
	aj = Y
	ak = iO
	al = iP
	am = q
	an = U
	ao = iQ
	ap = O
	aq = V
	ar = W
	as = X
b:
	ok = m.G1
	if ok == 0 {
		goto c8
	}
m:
	m.StepsLeft = c
	return
r:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 100
	i1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(h)))
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	i8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	i9 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ja = *(*int32)(unsafe.Add(a, uint32(h)+36))
	jb = *(*int32)(unsafe.Add(a, uint32(h)+40))
	jc = *(*int32)(unsafe.Add(a, uint32(h)+44))
	jd = *(*int32)(unsafe.Add(a, uint32(h)+48))
	je = *(*int32)(unsafe.Add(a, uint32(h)+52))
	jf = *(*int32)(unsafe.Add(a, uint32(h)+56))
	jg = *(*int32)(unsafe.Add(a, uint32(h)+60))
	jh = *(*int32)(unsafe.Add(a, uint32(h)+64))
	ji = *(*int32)(unsafe.Add(a, uint32(h)+68))
	jj = *(*int32)(unsafe.Add(a, uint32(h)+72))
	jk = *(*int32)(unsafe.Add(a, uint32(h)+76))
	jl = *(*int32)(unsafe.Add(a, uint32(h)+80))
	jm = *(*int32)(unsafe.Add(a, uint32(h)+84))
	jn = *(*int32)(unsafe.Add(a, uint32(h)+88))
	jo = *(*int32)(unsafe.Add(a, uint32(h)+92))
	jp = *(*int32)(unsafe.Add(a, uint32(h)+96))
	jq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = i2
	at = jq
	au = i3
	aC = i4
	ac = i5
	dl = i6
	dm = i7
	eH = i8
	dn = i9
	eI = ja
	do = jb
	dp = jc
	dq = jd
	dr = je
	ds = jf
	dt = jg
	du = jh
	dv = ji
	dw = jj
	dx = jk
	dy = jl
	dz = jm
	dA = jn
	dB = jo
	dC = jp
	goto s
a:
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(op))) = L
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 4
	ot = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = K
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + 100
	m.StepsLeft = c
	return
t:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 4
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	l = jx
	goto u
v:
	eJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	jz = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	bw = jz
	f = eJ
	goto w
x:
	if bw != 0 {
		eP = dm
		b = bw
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if eK == 0 {
		goto c9
	}
	eM = eK
da:
	dD = eM
	goto y
c9:
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	eL = jB | 128
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(eL)
	eM = eL
	goto da
z:
	m.StepsLeft = c - 1
	jD = Fn1764(m, f)
	a = m.M
	c = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		r = bv
		s = dl
		t = dD
		u = bw
		v = dn
		w = do
		x = dp
		y = dq
		z = dr
		A = ds
		B = dt
		C = du
		D = dv
		E = dw
		F = dx
		G = dy
		H = dz
		I = dA
		J = dB
		K = dC
		L = 0
		goto a
	}
	eO = jD
	goto A
C:
	dE = eP
	goto D
E:
	if dE != 0 {
		goto m
	}
	if aC != 0 {
		goto db
	}
	eQ = 166
dc:
	if aC != 0 {
		goto dd
	}
	dF = 32
de:
	eR = 1
	eS = dF
	eT = at
	g = f + 132
	j = eQ
	k = ac + eR
	n = dF + bv
	o = aC ^ eR
	goto F
db:
	eQ = 165
	goto dc
dd:
	dF = 36
	goto de
H:
	jI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	cj = jJ
	e = jI
	dH = 0
	goto I
J:
	if cj != 0 {
		co = cj
		bI = bx
		bJ = dG
		bK = by
		aN = bz
		Z = bA
		S = dH
		goto f
	}
	dI = 0
	jL = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ck = *(*int32)(unsafe.Add(a, uint32(jL)+20))
	dJ = base.B2i32(ck == dI)
	if ck == dI {
		co = ck
		bI = bx
		bJ = dJ
		bK = by
		aN = bz
		Z = bA
		S = dI
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	jM = base.B2i32(cl <= 0)
	if cl <= 0 {
		co = jM
		bI = bx
		bJ = dJ
		bK = by
		aN = bz
		Z = bA
		S = cl
		goto f
	}
	eX = 0
	eY = dJ
	a2 = cl
	goto K
M:
	dM = e0
	goto N
O:
	if dM == 0 {
		goto df
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	jQ = base.B2i32(e2 == 17943712)
	if e2 == 17943712 {
		aM = e1
		e8 = jQ
		e9 = dK
		fa = dL
		goto V
	}
	dN = e1
dg:
	jR = *(*int32)(unsafe.Add(a, uint32(d)+80))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a4 = dN
	bC = base.B2i32(dN < jS)
	aK = aD + ac
	aL = jR + aD
	goto P
df:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dN = jP
	goto dg
Q:
	e3 = jT
	goto R
S:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(l == 1) != 0 {
		goto dh
	}
	dO = bC
di:
	jX = m.G1
	if jX == 0 {
		bE = a4
		cm = dO
		bF = aK
		bG = a3
		bH = aL
		goto e
	}
	e5 = dO
	goto T
dh:
	m.StepsLeft = c - 1
	jV = Fn1777(m, b, 95, au, aL, aK)
	a = m.M
	c = m.StepsLeft
	e4 = 1
	jW = m.G1
	if jW == e4 {
		r = aD
		s = a4
		t = bC
		u = b
		v = aK
		w = d
		x = a3
		y = aL
		z = e
		A = P
		B = a2
		C = Q
		D = bB
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = e4
		goto a
	}
	dO = jV
	goto di
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4 + 1
	e6 = a4 * 20
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a5 = e6 + e7
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(a5))) = 95
	bE = a5
	cm = e6
	bF = aK
	bG = e7
	bH = aL
	goto e
W:
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	j1 = *(*int32)(unsafe.Add(a, uint32(at)+48))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = base.B2i32(aM < j2)
	a6 = j0 + 1
	a7 = j1
	goto X
Y:
	fb = j3
	goto Z
aa:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(l == 2) != 0 {
		goto dj
	}
	dP = bD
dk:
	j7 = m.G1
	if j7 == 0 {
		bE = aM
		cm = dP
		bF = a6
		bG = a3
		bH = a7
		goto e
	}
	fc = dP
	goto ab
dj:
	m.StepsLeft = c - 1
	j5 = Fn1777(m, b, 95, a7, a6, k)
	a = m.M
	c = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		r = aD
		s = aM
		t = bD
		u = b
		v = a6
		w = d
		x = a3
		y = a7
		z = e
		A = P
		B = a2
		C = Q
		D = bB
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 2
		goto a
	}
	dP = j5
	goto dk
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM + 1
	fd = aM * 20
	fe = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a8 = fd + fe
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = 95
	ff = a8
	fg = fd
	fh = fe
	goto ad
ae:
	cn = aD + 1
	fi = base.B2i32(a2 != cn)
	if a2 != cn {
		aD = cn
		eZ = bE
		e0 = fi
		dK = bF
		a3 = bG
		dL = bH
		goto L
	}
	fj = cn
	fk = fi
	goto af
ag:
	kb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cp = kb
	goto ah
ai:
	if cp == 0 {
		goto dl
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if fl == 0 {
		goto dm
	}
	fn = fl - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(fn)
	ke = *(*int32)(unsafe.Add(a, uint32(g+fn&255<<2)))
	fo = ke
dn:
	kf = *(*int32)(unsafe.Add(a, uint32(d)+80))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aa = fo
	a9 = fp
	bL = base.B2i32(fp < kg)
	aE = S + kf
	goto aj
dl:
	cw = cp
	av = bI
	aO = bJ
	aw = bK
	ax = aN
	p = 0
	goto g
dm:
	kd = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fm = kd + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = fm
	fo = fm
	goto dn
ak:
	fq = kh
	goto al
am:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(l == 3) != 0 {
		goto do
	}
	dQ = bL
dp:
	kl = m.G1
	if kl == 0 {
		cq = a9
		fx = dQ
		cr = aN
		goto aq
	}
	fr = dQ
	goto an
do:
	m.StepsLeft = c - 1
	kj = Fn1777(m, b, 95, au, aE, aa)
	a = m.M
	c = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		r = aa
		s = a9
		t = bL
		u = b
		v = aE
		w = d
		x = aN
		y = Z
		z = e
		A = P
		B = S
		C = Q
		D = bB
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 3
		goto a
	}
	dQ = kj
	goto dp
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 1
	fs = a9 * 20
	ft = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ba = fs + ft
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(ba))) = 95
	fu = ba
	fv = fs
	fw = ft
	goto ap
ar:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bM = base.B2i32(fy < ko)
	cs = fy
	goto as
at:
	fz = kp
	goto au
av:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(l == 4) != 0 {
		goto dq
	}
	dR = cs
dr:
	kt = m.G1
	if kt == 0 {
		dS = cq
		fG = bM
		cu = cr
		cv = dR
		goto az
	}
	ct = dR
	goto aw
dq:
	fA = 1
	m.StepsLeft = c - 1
	kr = Fn1777(m, b, 17, aa, 0, fA)
	a = m.M
	c = m.StepsLeft
	ks = m.G1
	if ks == fA {
		r = aa
		s = cq
		t = bM
		u = b
		v = aE
		w = d
		x = cr
		y = Z
		z = e
		A = P
		B = S
		C = Q
		D = cs
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 4
		goto a
	}
	dR = kr
	goto dr
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct + 1
	fB = ct * 20
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bN = fB + fC
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(bN))) = 17
	fD = bN
	fE = fB
	fF = fC
	goto ay
aA:
	kw = base.B2i32(aa == 0)
	if aa == 0 {
		cw = aa
		av = dS
		aO = kw
		aw = aE
		ax = cu
		p = cv
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	kx = base.B2i32(7 < uint32(bb))
	if 7 < uint32(bb) {
		cw = aa
		av = bb
		aO = kx
		aw = aE
		ax = cu
		p = cv
		goto g
	}
	ky = bb + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ky)
	fH = g + bb<<2
	*(*int32)(unsafe.Add(a, uint32(fH))) = aa
	fI = bb
	fJ = fH
	goto aB
aC:
	kA = *(*int32)(unsafe.Add(a, uint32(at)+88))
	cx = kA
	goto aD
aE:
	if cx != 0 {
		cP = cx
		b5 = av
		cQ = aO
		af = aw
		aU = ax
		ag = Z
		goto h
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	kC = base.B2i32(fK&16 == 0)
	if fK&16 == 0 {
		cP = kC
		b5 = av
		cQ = aO
		af = aw
		aU = ax
		ag = Z
		goto h
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	kD = base.B2i32(fL == 91)
	if fL == 91 {
		cP = kD
		b5 = av
		cQ = aO
		af = aw
		aU = ax
		ag = Z
		goto h
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cy = fM
	bO = base.B2i32(fM < kE)
	goto aF
aG:
	fN = kF
	goto aH
aI:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(l == 5) != 0 {
		goto ds
	}
	dT = cy
dt:
	kJ = m.G1
	if kJ == 0 {
		ay = dT
		dU = av
		dV = bO
		bQ = ax
		goto aM
	}
	cz = dT
	goto aJ
ds:
	fO = 0
	m.StepsLeft = c - 1
	kH = Fn1777(m, b, 51, ac, fO, fO)
	a = m.M
	c = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		r = cy
		s = av
		t = bO
		u = b
		v = aw
		w = d
		x = ax
		y = Z
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 5
		goto a
	}
	dT = kH
	goto dt
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cz + 1
	fP = cz * 20
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bP = fP + fQ
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(bP))) = 51
	fR = bP
	fS = fP
	fT = fQ
	goto aL
aN:
	if aC != 0 {
		gy = dU
		gz = dV
		gA = aw
		cD = bQ
		cE = Z
		goto bl
	}
	kM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bR = kM + 1
	bS = base.B2i32(fU < kN)
	bc = fU
	goto aO
aP:
	fV = kO
	goto aQ
aR:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(l == 6) != 0 {
		goto du
	}
	dW = bS
dv:
	kS = m.G1
	if kS == 0 {
		f3 = dW
		f4 = bc
		cA = bQ
		goto aV
	}
	fX = dW
	goto aS
du:
	fW = 1
	m.StepsLeft = c - 1
	kQ = Fn1777(m, b, 87, bR, fW, 0)
	a = m.M
	c = m.StepsLeft
	kR = m.G1
	if kR == fW {
		r = ay
		s = bR
		t = bS
		u = b
		v = bc
		w = d
		x = bQ
		y = Z
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 6
		goto a
	}
	dW = kQ
	goto dv
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc + 1
	fY = bc * 20
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = fY + fZ
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT))) = 87
	f0 = fY
	f1 = bT
	f2 = fZ
	goto aU
aW:
	kV = *(*int32)(unsafe.Add(a, uint32(d)+64))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bd = f5
	bU = base.B2i32(f5 < kW)
	bV = kV
	goto aX
aY:
	f6 = kX
	goto aZ
a0:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(l == 7) != 0 {
		goto dw
	}
	dX = bU
dx:
	k1 = m.G1
	if k1 == 0 {
		ge = bd
		gf = dX
		cB = cA
		goto a4
	}
	f7 = dX
	goto a1
dw:
	m.StepsLeft = c - 1
	kZ = Fn1777(m, b, 82, ac, bV, 0)
	a = m.M
	c = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		r = ay
		s = bd
		t = bU
		u = b
		v = bV
		w = d
		x = cA
		y = Z
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 7
		goto a
	}
	dX = kZ
	goto dx
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd + 1
	f8 = bd * 20
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = f8 + f9
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = ga
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ga
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(be))) = 82
	gb = be
	gc = f8
	gd = f9
	goto a3
a5:
	gg = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bf = gh
	bW = base.B2i32(gh < k4)
	bX = gg
	bY = gg + 2
	goto a6
a7:
	gi = k5
	goto a8
a9:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(l == 8) != 0 {
		goto dy
	}
	dY = bW
dz:
	k9 = m.G1
	if k9 == 0 {
		gq = bf
		gr = dY
		cC = cB
		goto bd
	}
	gj = dY
	goto ba
dy:
	m.StepsLeft = c - 1
	k7 = Fn1777(m, b, 98, bX, 2, bY)
	a = m.M
	c = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		r = ay
		s = bf
		t = bW
		u = b
		v = bX
		w = d
		x = cB
		y = bY
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 8
		goto a
	}
	dY = k7
	goto dz
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf + 1
	gk = bf * 20
	gl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bg = gk + gl
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bg))) = 98
	gm = bg
	gn = gk
	gp = gl
	goto bc
be:
	lc = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ld = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	le = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bh = gs
	bZ = base.B2i32(gs < le)
	aP = lc + 2
	aQ = ld
	goto bf
bg:
	gt = lf
	goto bh
bi:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(l == 9) != 0 {
		goto dA
	}
	dZ = bZ
dB:
	lj = m.G1
	if lj == 0 {
		d9 = bh
		ea = dZ
		eb = aP
		cN = cC
		cO = aQ
		goto j
	}
	gu = dZ
	goto bj
dA:
	m.StepsLeft = c - 1
	lh = Fn1777(m, b, 140, aQ, aP, 0)
	a = m.M
	c = m.StepsLeft
	li = m.G1
	if li == 1 {
		r = ay
		s = bh
		t = bZ
		u = b
		v = aP
		w = d
		x = cC
		y = aQ
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 9
		goto a
	}
	dZ = lh
	goto dB
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh + 1
	gv = bh * 20
	gw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bi = gv + gw
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = gx
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(bi))) = 140
	d9 = bi
	ea = gv
	eb = aP
	cN = gw
	cO = aQ
	goto j
bm:
	lm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bj = gB
	b0 = base.B2i32(gB < ln)
	b1 = lm
	goto bn
bo:
	gC = lo
	goto bp
bq:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(l == 10) != 0 {
		goto dC
	}
	d4 = b0
dD:
	mc = m.G1
	if mc == 0 {
		gS = bj
		gT = d4
		cM = cD
		goto bu
	}
	gL = d4
	goto br
dC:
	cF = 0
	lq = m.G1
	if lq == 2 {
		goto dE
	}
	az = b
	cG = 23
	cH = b1
	cI = cF
	cJ = ac
	d0 = 1
	gD = cF
dF:
	lC = m.G1
	if lC == 2 {
		goto dG
	}
	gE = cF
dH:
	lJ = m.G1
	lK = m.G1
	if lK != 0 {
		goto dI
	}
	gF = *(*int32)(unsafe.Add(a, uint32(az)+108))
	lL = *(*int32)(unsafe.Add(a, uint32(az)+112))
	cK = gF
	gG = base.B2i32(gF < lL)
dJ:
	if gG != 0 {
		goto dK
	}
	gH = 1
dL:
	if gH != 0 {
		goto dM
	}
	cL = cK
dN:
	lQ = m.G1
	if lQ == 0 {
		goto dO
	}
dP:
	d3 = cL
dQ:
	lS = m.G1
	if lS == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mb = m.G1
	if mb == 1 {
		r = ay
		s = bj
		t = b0
		u = b
		v = b1
		w = d
		x = cD
		y = cE
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 10
		goto a
	}
	d4 = gK
	goto dD
dE:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 28
	lu = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(aR)))
	lw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	lB = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	az = lv
	cG = lw
	cH = lx
	cI = ly
	cJ = lz
	d0 = lA
	gD = lB
	goto dF
dS:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = 0
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 + 4
	l7 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = az
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = d0
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = cK
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 28
	gK = 0
	goto n
dG:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	gE = lI
	goto dH
dI:
	cK = gD
	gG = cF
	goto dJ
dK:
	gH = lJ
	goto dL
dM:
	lM = m.G1
	gI = 0
	if base.B2i32(lM == gI)|base.B2i32(gE == gI) != 0 {
		goto dT
	}
	d1 = cK
dU:
	lP = m.G1
	if lP == 0 {
		d3 = d1
		goto dQ
	}
	cL = d1
	goto dN
dT:
	m.StepsLeft = c - 1
	lN = Fn1777(m, az, cG, cH, cI, cJ)
	a = m.M
	c = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto dS
	}
	d1 = lN
	goto dU
dO:
	*(*int32)(unsafe.Add(a, uint32(az)+108)) = cL + 1
	lR = *(*int32)(unsafe.Add(a, uint32(az)+104))
	aS = lR + cL*20
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = d2
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cH
	*(*uint16)(unsafe.Add(a, uint32(aS)+2)) = uint16(d2)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(aS)+1)) = uint8(d2)
	goto dP
dR:
	lT = *(*int32)(unsafe.Add(a, uint32(az)))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(lT)+83)))
	if lU == 0 {
		goto dV
	}
dW:
	gK = d3
	goto n
dV:
	lV = *(*int32)(unsafe.Add(a, uint32(az)+104))
	gJ = lV + d3*20
	*(*int32)(unsafe.Add(a, uint32(gJ)+16)) = d0
	lW = 253
	*(*uint8)(unsafe.Add(a, uint32(gJ)+1)) = uint8(lW)
	goto dW
bs:
	gM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj + gM
	gN = bj * 20
	gO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bk = gN + gO
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = gM
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(bk))) = 64791
	gP = bk
	gQ = gN
	gR = gO
	goto bt
bv:
	mf = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b2 = mf
	b3 = base.B2i32(gU < mg)
	bl = gU
	goto bw
bx:
	gV = mh
	goto by
bz:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(l == 11) != 0 {
		goto dX
	}
	d5 = b3
dY:
	ml = m.G1
	if ml == 0 {
		g3 = d5
		g4 = bl
		d6 = cM
		goto bD
	}
	gX = d5
	goto bA
dX:
	gW = 0
	m.StepsLeft = c - 1
	mj = Fn1777(m, b, 131, b2, gW, gW)
	a = m.M
	c = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		r = ay
		s = b2
		t = b3
		u = b
		v = bl
		w = d
		x = cM
		y = cE
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 11
		goto a
	}
	d5 = mj
	goto dY
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl + 1
	gY = bl * 20
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = gY + gZ
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b4))) = 131
	g0 = gY
	g1 = b4
	g2 = gZ
	goto bC
bE:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mo = *(*int32)(unsafe.Add(a, uint32(b)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+83)))
	if g5 == 0 {
		goto dZ
	}
	g8 = g5
	d8 = 18703480
	g9 = d6
d0:
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = d7
	ha = d7
	hb = g8
	hc = d8
	hd = g9
	goto bF
dZ:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g7 = g6 + d7*20
	g8 = g7
	d8 = g7 - 40
	g9 = g6
	goto d0
bG:
	he = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mq = *(*int32)(unsafe.Add(a, uint32(b)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+83)))
	if hf == 0 {
		goto d1
	}
	ec = 18703480
	hh = hf
d2:
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = he
	aj = ec
	ak = hh
	al = he
	am = cN
	an = cO
	ao = P
	ap = S
	aq = Q
	ar = R
	as = T
	goto b
d1:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ec = hg + ay*20
	hh = hg
	goto d2
bH:
	hi = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cR = hi
	cS = base.B2i32(hi == 0)
	goto bI
bJ:
	if cS != 0 {
		hp = cR
		cT = b5
		cU = cS
		goto bQ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b6 = cR + o
	bm = hj
	b7 = base.B2i32(hj < mt)
	goto bK
bL:
	hk = mu
	goto bM
bN:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(l == 12) != 0 {
		goto d3
	}
	hm = b6
d4:
	my = m.G1
	if my == 0 {
		aj = bm
		ak = b7
		al = af
		am = aU
		an = ag
		ao = P
		ap = S
		aq = Q
		ar = R
		as = T
		goto b
	}
	ed = hm
	goto bO
d3:
	hl = 1
	m.StepsLeft = c - 1
	mw = Fn1777(m, b, 87, b6, hl, 0)
	a = m.M
	c = m.StepsLeft
	mx = m.G1
	if mx == hl {
		r = b6
		s = bm
		t = b7
		u = b
		v = af
		w = d
		x = aU
		y = ag
		z = e
		A = P
		B = S
		C = Q
		D = p
		E = R
		F = g
		G = j
		H = k
		I = n
		J = o
		K = T
		L = 12
		goto a
	}
	hm = mw
	goto d4
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm + 1
	hn = bm * 20
	ho = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b8 = hn + ho
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(b8))) = 87
	aj = b8
	ak = hn
	al = af
	am = ho
	an = ag
	ao = P
	ap = S
	aq = Q
	ar = R
	as = T
	goto b
bR:
	mB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if mB == 1175 {
		aj = cT
		ak = cU
		al = af
		am = aU
		an = ag
		ao = P
		ap = S
		aq = Q
		ar = R
		as = T
		goto b
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	cV = base.B2i32(mC == 0)
	ee = ac
	goto bS
bT:
	if cV != 0 {
		ce = cV
		aX = cT
		aY = cU
		ah = af
		q = ee
		U = ag
		ai = P
		O = S
		V = Q
		W = R
		X = T
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+72))
	mE = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(mE)))
	if aV == 1 {
		goto d5
	}
	hv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aV <= hv {
		goto d6
	}
	hx = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aV + hx
	b9 = hx + 1
i:
	cW = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	mH = base.B2i32(cX <= 0)
	if cX <= 0 {
		ce = cW
		aX = mH
		aY = hq
		ah = af
		q = b9
		U = ag
		ai = P
		O = aV
		V = Q
		W = R
		X = cX
		goto d
	}
	mI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hy = cW
	hz = cW + 8
	ad = hq
	hA = 0
	aW = b9
	ae = mI
	bn = aV
	aF = cX
	goto bU
d5:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if hs != 0 {
		hu = hs - 1
		*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(hu)
		mG = *(*int32)(unsafe.Add(a, uint32(g+hu&255<<2)))
		b9 = mG
		goto i
	}
	mF = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ht = mF + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ht
	b9 = ht
	goto i
d6:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = hv - aV
	hw = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aV + hw
	b9 = hw
	goto i
bW:
	mK = *(*int32)(unsafe.Add(a, uint32(bo)))
	aA = bp + aW
	cZ = mK
	goto bX
bY:
	m.StepsLeft = c - 1
	mM = Fn2341(m, f, cZ, aA)
	a = m.M
	c = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		r = aA
		s = bo
		t = ad
		u = b
		v = bp
		w = d
		x = aW
		y = ae
		z = e
		A = cZ
		B = bn
		C = cY
		D = p
		E = ef
		F = g
		G = j
		H = k
		I = n
		J = o
		K = aF
		L = 13
		goto a
	}
	aG = mM
	goto bZ
b0:
	c0 = cZ
	goto b1
b2:
	if c0 != 0 {
		ei = aA
		cb = c0
		bs = cY
		goto k
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ae)+108))
	mQ = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	ca = base.B2i32(hD < mQ)
	bq = hD
	goto b3
b4:
	hE = mR
	goto b5
b6:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(l == 14) != 0 {
		goto d7
	}
	eg = aA
d8:
	mV = m.G1
	if mV == 0 {
		ei = eg
		cb = ca
		bs = bq
		goto k
	}
	eh = eg
	goto b7
d7:
	m.StepsLeft = c - 1
	mT = Fn1777(m, ae, 82, aG, aA, 0)
	a = m.M
	c = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		r = aA
		s = bo
		t = ad
		u = b
		v = bp
		w = d
		x = aW
		y = ae
		z = e
		A = ca
		B = bn
		C = bq
		D = p
		E = aG
		F = g
		G = j
		H = k
		I = n
		J = o
		K = aF
		L = 14
		goto a
	}
	eg = mT
	goto d8
b8:
	*(*int32)(unsafe.Add(a, uint32(ae)+108)) = bq + 1
	hF = bq * 20
	mX = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	br = hF + mX
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = hG
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = hG
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(br))) = 82
	hH = hF
	hI = br
	goto b9
ca:
	hJ = bo + 16
	c1 = bp + 1
	hK = base.B2i32(aF != c1)
	if aF != c1 {
		hB = hK
		bo = hJ
		bp = c1
		hC = cb
		cY = bs
		ef = aG
		goto bV
	}
	hL = hK
	hM = hJ
	c2 = c1
	goto cb
cc:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m0 = base.B2i32(aH <= ad)
	if aH <= ad {
		ce = aH
		aX = m0
		aY = ad
		ah = c2
		q = aW
		U = ae
		ai = cb
		O = bn
		V = bs
		W = aG
		X = aF
		goto d
	}
	hN = 1
	ej = ad + hN
	m1 = *(*int32)(unsafe.Add(a, uint32(b)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(m1)+83)))
	hO = 0
	hP = base.B2i32((aH-ad)&hN == hO)
	if hP == hO {
		goto d9
	}
	c4 = ad
	hT = c2
	em = hP
ea:
	m4 = base.B2i32(aH == ej)
	if aH == ej {
		ce = aH
		aX = m4
		aY = c4
		ah = hT
		q = aW
		U = ae
		ai = em
		O = bn
		V = bs
		W = c3
		X = aF
		goto d
	}
	c5 = c4 * 20
	hU = aH - c4
	hV = em
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	en = c3 & 255
	if en == 0 {
		goto ec
	}
	c6 = 18703480
ed:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if m6 != 95 {
		ep = hV
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if eo != m7 {
		ep = eo
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = au
	ep = eo
o:
	if en == 0 {
		goto ee
	}
	cd = 18703480
ef:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	m9 = base.B2i32(hW != 95)
	if hW != 95 {
		eq = m9
		c8 = ep
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(at)+48))
	hY = base.B2i32(c7 != hX)
	if c7 != hX {
		eq = hY
		c8 = c7
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = au
	eq = hY
	c8 = c7
p:
	hZ = c5 + 40
	er = hU - 2
	if er != 0 {
		c5 = hZ
		hU = er
		hV = c8
		goto eb
	}
	h0 = cd
	h1 = hZ
	h2 = eq
	h3 = er
	h4 = en
	h5 = c8
	h6 = c3
	goto cd
d9:
	hQ = c3 & 255
	if hQ == 0 {
		goto eg
	}
	cc = 18703480
	hS = hQ
eh:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if m2 != 95 {
		el = hS
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if ek != m3 {
		el = ek
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = au
	el = ek
q:
	c4 = ej
	hT = cc
	em = el
	goto ea
eg:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cc = hR + ad*20
	hS = hR
	goto eh
ec:
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c6 = c5 + m5
	goto ed
ee:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cd = c5 + m8 + 20
	goto ef
ce:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	c9 = base.B2i32(nb&32 == 0)
	goto cf
cg:
	if c9 != 0 {
		h8 = c9
		goto co
	}
	nd = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+20))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+8))
	da = nf
	goto ch
ci:
	m.StepsLeft = c - 1
	nh = Fn1801(m, f, da)
	a = m.M
	c = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		r = da
		s = aX
		t = aY
		u = b
		v = ah
		w = d
		x = q
		y = U
		z = e
		A = ai
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 15
		goto a
	}
	es = nh
	goto cj
ck:
	nk = *(*int32)(unsafe.Add(a, uint32(f)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+8))
	db = nl
	goto cl
cm:
	et = 0
	m.StepsLeft = c - 1
	nn = Fn2208(m, b, 86, et, et, et, db, -2)
	a = m.M
	c = m.StepsLeft
	no = m.G1
	if no == 1 {
		r = db
		s = aX
		t = aY
		u = b
		v = ah
		w = d
		x = q
		y = U
		z = e
		A = ai
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 16
		goto a
	}
	h7 = nn
	goto cn
cp:
	h9 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if h9 != 0 {
		goto ei
	}
	eu = f
ej:
	nq = int32(*(*uint16)(unsafe.Add(a, uint32(eu)+27)))
	ia = nq | 2
	*(*uint16)(unsafe.Add(a, uint32(eu)+27)) = uint16(ia)
	nr = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = nr
	ev = ia
	goto cq
ei:
	eu = h9
	goto ej
cr:
	if bt != 0 {
		ib = *(*int32)(unsafe.Add(a, uint32(b)+108))
		nt = *(*int32)(unsafe.Add(a, uint32(b)+112))
		dc = ib
		cf = base.B2i32(ib < nt)
		goto cs
	}
	Y = 0
	ex = ev
	ey = ah
	aI = ai
	goto l
ct:
	ic = nu
	goto cu
cv:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(l == 17) != 0 {
		goto ek
	}
	ew = dc
el:
	ny = m.G1
	if ny == 0 {
		Y = ew
		ex = cf
		ey = ah
		aI = ai
		goto l
	}
	dd = ew
	goto cw
ek:
	id = 1
	m.StepsLeft = c - 1
	nw = Fn1777(m, b, 60, bt, 0, id)
	a = m.M
	c = m.StepsLeft
	nx = m.G1
	if nx == id {
		r = bt
		s = dc
		t = cf
		u = b
		v = ah
		w = d
		x = q
		y = U
		z = e
		A = ai
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 17
		goto a
	}
	ew = nw
	goto el
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd + 1
	ie = dd * 20
	ig = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cg = ie + ig
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(cg))) = 60
	ih = ie
	ii = cg
	ij = ig
	goto cy
cz:
	nB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	de = ik
	ch = base.B2i32(ik < nC)
	aB = nB
	goto cA
cB:
	il = nD
	goto cC
cD:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(l == 18) != 0 {
		goto em
	}
	ez = de
en:
	nH = m.G1
	if nH == 0 {
		ip = ez
		iq = ch
		goto cH
	}
	df = ez
	goto cE
em:
	m.StepsLeft = c - 1
	nF = Fn1777(m, b, j, aC, q, aB)
	a = m.M
	c = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		r = de
		s = Y
		t = ch
		u = b
		v = aB
		w = d
		x = q
		y = U
		z = e
		A = aI
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 18
		goto a
	}
	ez = nF
	goto en
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df + 1
	im = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aJ = im + df*20
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aC
	*(*uint16)(unsafe.Add(a, uint32(aJ)+2)) = uint16(eA)
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(eA)
	in = aJ
	io = im
	goto cG
cI:
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+83)))
	ab = ir
	dg = base.B2i32(nK == 0)
	goto cJ
cK:
	if dg != 0 {
		iB = dg
		goto c3
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	nM = base.B2i32(is&16 == 0)
	if is&16 == 0 {
		bu = nM
		goto c
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ab)+380))
	if uint32(nN) <= uint32(e) {
		goto eo
	}
	nO = *(*int32)(unsafe.Add(a, uint32(ab)+372))
	if uint32(nO) <= uint32(e) {
		goto ep
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ab)+376))
	if !(uint32(e) < uint32(nP)) {
		iu = *(*int32)(unsafe.Add(a, uint32(ab)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = iu
		*(*int32)(unsafe.Add(a, uint32(ab)+360)) = e
		bu = iu
		goto c
	}
eo:
	nQ = *(*int32)(unsafe.Add(a, uint32(ab)+552))
	aZ = base.B2i32(nQ == 0)
	goto cL
ep:
	it = *(*int32)(unsafe.Add(a, uint32(ab)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = it
	*(*int32)(unsafe.Add(a, uint32(ab)+368)) = e
	bu = it
	goto c
cM:
	iv = nR
	goto cN
cO:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(l == 19) != 0 {
		goto eq
	}
er:
	nU = m.G1
	if nU == 0 {
		bu = aZ
		goto c
	}
	goto cP
eq:
	m.StepsLeft = c - 1
	Fn1582(m, ab, e)
	a = m.M
	c = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		r = ab
		s = Y
		t = aZ
		u = b
		v = aB
		w = d
		x = q
		y = U
		z = e
		A = aI
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 19
		goto a
	}
	goto er
cQ:
	nW = *(*int32)(unsafe.Add(a, _consts[30]))
	dh = base.B2i32(nW == 0)
	goto cR
cS:
	if dh != 0 {
		iA = dh
		dj = aZ
		goto cY
	}
	nY = *(*int32)(unsafe.Add(a, _consts[31]))
	di = nY
	goto cT
cU:
	m.StepsLeft = c - 1
	n0 = m.T0[di].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		r = di
		s = Y
		t = aZ
		u = b
		v = aB
		w = d
		x = q
		y = U
		z = e
		A = aI
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 20
		goto a
	}
	eB = n0
	goto cV
cW:
	n3 = 18703064
	iw = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = iw - eB
	n4 = 18703100
	n5 = *(*int32)(unsafe.Add(a, _consts[33]))
	ix = n5 - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = ix
	iy = ix
	iz = iw
	goto cX
cZ:
	n7 = *(*int32)(unsafe.Add(a, _consts[34]))
	eC = n7
	goto c0
c1:
	m.StepsLeft = c - 1
	m.T0[eC].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		r = eC
		s = Y
		t = dj
		u = b
		v = aB
		w = d
		x = q
		y = U
		z = e
		A = aI
		B = O
		C = V
		D = p
		E = W
		F = g
		G = j
		H = k
		I = n
		J = o
		K = X
		L = 21
		goto a
	}
	goto c2
c4:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	od = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iC = oc + od*20
	iD = iC - 4
	*(*int32)(unsafe.Add(a, uint32(iD))) = e
	oe = 248
	*(*uint8)(unsafe.Add(a, uint32(iC-19))) = uint8(oe)
	iE = iD
	goto c5
c6:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < eD {
		goto es
	}
	eE = aI
et:
	iG = 0
	iH = base.B2i32(Y == iG)
	if iH == iG {
		goto eu
	}
	ci = iH
	a0 = aB
	a1 = eE
ev:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if oh == 0 {
		aj = Y
		ak = ci
		al = a0
		am = q
		an = U
		ao = a1
		ap = O
		aq = V
		ar = W
		as = X
		goto b
	}
	if O == 1 {
		goto ew
	}
	oj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if O <= oj {
		aj = Y
		ak = ci
		al = a0
		am = q
		an = U
		ao = a1
		ap = O
		aq = V
		ar = W
		as = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	iO = ci
	iP = a0
	iQ = a1
	goto c7
es:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(iF+eD*20-18))) = uint16(O)
	eE = iF
	goto et
eu:
	og = *(*int32)(unsafe.Add(a, uint32(b)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(og)+83)))
	if iI == 0 {
		goto ex
	}
	iL = iI
	eF = 18703480
	iM = eE
ey:
	*(*int32)(unsafe.Add(a, uint32(eF)+8)) = eD
	ci = iL
	a0 = eF
	a1 = iM
	goto ev
ex:
	iJ = Y * 20
	iK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iL = iJ
	eF = iJ + iK
	iM = iK
	goto ey
ew:
	if q == 0 {
		aj = Y
		ak = ci
		al = a0
		am = q
		an = U
		ao = a1
		ap = O
		aq = V
		ar = W
		as = X
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	oi = base.B2i32(7 < uint32(dk))
	if 7 < uint32(dk) {
		aj = Y
		ak = oi
		al = a0
		am = q
		an = U
		ao = a1
		ap = O
		aq = V
		ar = W
		as = X
		goto b
	}
	iN = dk + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(iN)
	*(*int32)(unsafe.Add(a, uint32(g+dk<<2))) = q
	aj = Y
	ak = iN
	al = a0
	am = q
	an = U
	ao = a1
	ap = O
	aq = V
	ar = W
	as = X
	goto b
c8:
	iR = 0
	iS = base.B2i32(p == iR)
	if iS == iR {
		goto ez
	}
	iU = iS
	iV = ak
eA:
	iW = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if iW != 0 {
		eU = iU
		bx = aj
		dG = iV
		by = al
		d = iW
		bz = am
		bA = an
		eV = e
		P = ao
		eW = ap
		Q = aq
		bB = p
		R = ar
		T = as
		goto G
	}
	goto m
ez:
	ol = *(*int32)(unsafe.Add(a, uint32(b)))
	om = int32(*(*uint8)(unsafe.Add(a, uint32(ol)+83)))
	if om == 0 {
		goto eB
	}
	eG = 18703480
eC:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = iT
	iU = eG
	iV = iT
	goto eA
eB:
	on = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eG = on + p*20
	goto eC
}
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, no, np, nq, nr, ns, F, nt, nu, nv, nw, nx, ny, nz, nA, nB int32
	var nC, nD, nE, nF, nG, bj, dl, ch, fS, iO, iP, ae, iQ, iR, af, ag int32
	var iS, iT, w, nH, nI, nJ, nK, nL, nM, nN, v, nO, nP, iU, iV, iW int32
	var nQ, iX, aS, dm, c, N, aT, ah, nR, iY, nS, iZ, nT, bk, dn, fT int32
	var ci, nU, i0, nV, i1, i2, nW, nX, nY, nZ, n0, i3, n1, bl, n2, n3 int32
	var n4, n5, n6, n7, n8, i4, n9, oa, ob, i5, i6, fU, oc, i7, od, oe int32
	var of, og, oh, oi, oj, ok, ol, i8, om, on, oo, op, oq, or, os, do int32
	var dp, bm, dq, ot, dr, ou, i9, ov, bn, ds, ow, ja, ox, jb, oy, oz int32
	var oA, oB, oC, jc, oD, bo, oE, oF, oG, oH, oI, oJ, oK, jd, oL, oM int32
	var oN, je, jf, fV, oO, jg, oP, oQ, oR, oS, oT, oU, oV, oW, oX, jh int32
	var oY, oZ, o0, ji, o1, o2, o3, o4, d, x, o5, cj, o6, dt, du, o7 int32
	var dv, dw, o8, au, dx, ck, fW, o9, jj, jk, jl, jm, jn, av, jo, bp int32
	var aU, jp, jq, jr, aw, js, jt, ju, pa, jv, pb, jw, jx, pc, jy, fX int32
	var fY, dy, aV, ax, ai, pd, cl, pe, pf, jz, pg, jA, dz, fZ, dA, ph int32
	var jB, dB, cm, cn, co, pi, pj, pk, f0, pl, pm, jC, jD, jE, f1, pn int32
	var jF, po, jG, jH, jI, aW, bq, cp, aj, ak, pp, cq, aX, pq, pr, ps int32
	var dC, jJ, jK, jL, f2, f3, f4, f5, pt, f6, f7, aY, f8, dD, al, C int32
	var D, jM, z, pu, f9, jN, pv, jO, dE, br, A, G, pw, dF, cr, px int32
	var py, pz, Y, pA, pB, pC, dG, O, pD, jP, pE, pF, ay, pG, pH, dH int32
	var pI, pJ, dI, pK, pL, pM, ga, pN, pO, pP, pQ, pR, jQ, jR, jS, am int32
	var pS, pT, bs, pU, pV, pW, pX, y, pY, pZ, p0, gb, p1, dJ, p2, p3 int32
	var gc, p4, aZ, cs, p5, jT, p6, p7, p8, dK, p9, jU, jV, qa, jW, dL int32
	var qb, qc, qd, dM, qe, jX, dN, gd, qf, bt, dO, qg, jY, jZ, ge, dP int32
	var ct, qh, qi, dQ, qj, gf, j0, j1, j2, j3, a0, j4, bu, gg, dR, bv int32
	var dS, qk, dT, dU, ql, dV, qm, j5, j6, j7, j8, gh, dW, qn, qo, az int32
	var gi, gj, qp, gk, qq, dX, gl, qr, qs, qt, cu, cv, qu, dY, j9, ka int32
	var gm, gn, qv, gp, qw, qx, qy, qz, qA, kb, qB, qC, P, dZ, qD, qE int32
	var qF, qG, qH, qI, qJ, kc, qK, qL, d0, kd, qM, qN, ke, d1, qO, kf int32
	var qP, gq, gr, gs, qQ, kg, qR, qS, kh, qT, qU, qV, qW, qX, qY, qZ int32
	var q0, ki, q1, q2, q3, gt, q4, kj, kk, gu, q5, kl, gv, gw, gx, q6 int32
	var q7, km, kn, d2, ko, kp, kq, kr, ks, kt, ku, gy, gz, gA, gB, gC int32
	var gD, gE, q8, gF, gG, gH, gI, gJ, gK, gL, gM, q9, ra, rb, kv, bw int32
	var a1, bx, by, bz, bA, bB, bC, bD, rc, kw, kx, gN, d3, d4, d5, d6 int32
	var d7, ky, d8, rd, re, gO, kz, kA, d9, ea, eb, cw, aA, kB, rf, cx int32
	var cy, gP, cz, kC, gQ, kD, rg, kE, kF, kG, kH, kI, kJ, gR, gS, ec int32
	var ed, ee, gT, kK, kL, kM, kN, kO, kP, gU, gV, gW, gX, gY, gZ, rh int32
	var ri, rj, g0, rk, kQ, kR, kS, g1, kT, kU, kV, kW, kX, kY, kZ, rl int32
	var Z, Q, k0, E, k1, ef, aB, aC, aD, aE, an, aF, rm, g2, rn, ro int32
	var k2, rp, k3, g3, eg, rq, k4, rr, rs, cA, rt, ru, eh, aG, rv, rw int32
	var rx, ry, rz, rA, cB, rB, rC, rD, rE, rF, ac, bE, g4, k5, k6, rG int32
	var rH, rI, rJ, rK, rL, rM, g5, rN, ei, ej, rO, cC, rP, k7, k8, k9 int32
	var la, lb, ek, g6, g7, rQ, lc, rR, g8, g9, ha, bF, rS, ld, le, lf int32
	var rT, hb, lg, rU, rV, rW, el, em, rX, hc, rY, hd, rZ, he, r0, r1 int32
	var r2, r3, r4, lh, r5, r6, R, en, r7, r8, r9, sa, sb, sc, sd, li int32
	var se, sf, eo, lj, sg, sh, lk, ep, si, ll, sj, hf, hg, hh, sk, lm int32
	var sl, sm, ln, sn, so, sp, sq, sr, ss, st, su, lo, sv, sw, sx, hi int32
	var lp, sy, lq, lr, sz, sA, ls, lt, lu, lv, lw, sB, sC, sD, sE, sF int32
	var sG, cD, sH, sI, sJ, lx, sK, aH, sL, sM, eq, sN, ly, lz, hj, sO int32
	var cE, sP, sQ, sR, sS, sT, bG, sU, sV, sW, sX, sY, sZ, hk, ad, lA int32
	var lB, hl, hm, s0, s1, s2, s3, s4, s5, s6, hn, s7, er, bH, s8, lC int32
	var s9, lD, ta, tb, es, tc, lE, ho, cF, td, te, tf, lF, tg, lG, hp int32
	var th, hq, ti, tj, lH, et, tk, lI, lJ, eu, tl, lK, lL, lM, lN, tm int32
	var tn, to, tp, tq, tr, bI, ts, tt, tu, lO, tv, ev, tw, tx, lP, ty int32
	var cG, bJ, bK, tz, tA, tB, cH, tC, tD, tE, ew, ex, tF, lQ, tG, hr int32
	var hs, tH, cI, cJ, bL, cK, cL, tI, tJ, tK, lR, ht, hu, ey, hv, hw int32
	var tL, ao, cM, hx, ez, hy, hz, eA, eB, eC, eD, bM, eE, eF, tM, tN int32
	var tO, tP, eG, eH, eI, tQ, tR, tS, lS, hA, hB, hC, hD, hE, hF, hG int32
	var eJ, hH, hI, hJ, hK, hL, hM, hN, tT, tU, lT, ap, aI, hO, cN, eK int32
	var eL, S, eM, aJ, eN, eO, V, eP, eQ, eR, tV, tW, tX, tY, lU, lV int32
	var lW, aq, lX, lY, W, lZ, l3, I, bN, ar, bO, tZ, l4, t0, l5, l6 int32
	var t1, as, eS, bP, a2, t2, t3, t4, l7, t5, l8, eT, eU, t6, l9, ma int32
	var mb, eV, cO, eW, eX, cP, cQ, t7, t8, t9, hP, ua, hQ, mc, md, me int32
	var mf, mg, ub, mh, mi, mj, mk, bQ, ml, eY, hR, hS, a3, uc, cR, ud int32
	var ue, mm, aK, hT, at, a4, uf, mn, ug, cS, uh, mo, ui, uj, uk, eZ int32
	var ul, mp, hU, um, un, uo, cT, up, uq, mq, cU, e0, ur, us, mr, e1 int32
	var e2, ut, hV, cV, e3, uu, e4, e5, e6, e7, e8, e9, fa, fb, uv, ms int32
	var bR, fc, cW, cX, cY, cZ, c0, c1, c2, uw, fd, mt, mu, mv, fe, ff int32
	var fg, fh, fi, fj, fk, fl, c3, fm, ux, aL, bS, mw, mx, hW, my, fn int32
	var T, hX, bT, fo, fp, X, hY, bU, uy, mz, fq, hZ, h0, uz, mA, mB int32
	var fr, c4, mC, mD, mE, mF, uA, h1, uB, h2, mG, uC, uD, c5, c6, fs int32
	var ft, uE, uF, uG, mH, h3, mI, mJ, uH, uI, uJ, mK, mL, mM, h4, h5 int32
	var h6, h7, h8, uK, uL, uM, uN, mN, mO, mP, bV, a5, mQ, aa, U, mR int32
	var ab, mS, mT, uO, mU, uP, mV, mW, uQ, bW, c7, bX, a6, uR, uS, fu int32
	var uT, mX, aM, aN, fv, a7, uU, mY, uV, c8, uW, mZ, uX, uY, uZ, fw int32
	var u0, m0, fx, u1, u2, u3, c9, u4, m1, m2, h9, m3, m4, u5, m5, m6 int32
	var m7, m8, a8, bY, a9, ba, bb, aO, bc, bd, u6, fy, m9, na, nb, u7 int32
	var bZ, b0, b1, be, b2, b3, b4, bf, b5, b6, b7, b8, b9, ca, cb, u8 int32
	var u9, nc, ia, fz, fA, nd, ib, fB, ic, fC, id, ie, ig, ih, ii, ij int32
	var ik, va, fD, vb, vc, vd, ne, il, im, da, in, cc, io, db, ip, iq int32
	var ir, is, it, iu, iv, ve, vf, fE, vg, vh, fF, vi, vj, vk, iw, vl int32
	var vm, vn, vo, vp, nf, ng, nh, vq, vr, ix, vs, vt, J, K, vu, e int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, vv, vw int32
	var vx, vy, vz, vA, H, vB, vC, vD int32
	var vE, iy, vF, dc, vG, iz, iA, vH, dd, vI, iB, bg, iC, de, ni, df int64
	var dg, bh, L, dh, fG, iD, cd, iE, ce, fH, nj, aP, vJ, vK, vL, vM int64
	var vN, fI, iF, fJ, iG, di, nk, cf, fK, aQ, fL, fM, fN, fO, dj, fP int64
	var iH, nl, nm, vO, vP, vQ, iI, dk, iJ, iK, fQ, vR, iL, fR, aR, nn int64
	var bi, cg, iM, iN, u int64
	_, _, _, _ = pO, pQ, vm, vo
	B = 0
	no = m.G1
	if no == 2 {
		goto L
	}
	bj = l0
	dl = l1
	ch = l2
	fS = B
	iO = B
	iP = B
	ae = B
	iQ = B
	iR = B
	af = B
	ag = B
	iS = B
	iT = B
	w = B
	iy = 0
M:
	nH = m.G1
	if nH == 2 {
		goto N
	}
	v = B
O:
	nO = m.G1
	if nO == 0 {
		goto P
	}
	aS = iO
	dm = iP
	c = iQ
	N = iR
	aT = iS
	ah = iT
Q:
	nR = m.G1
	if nR == 0 {
		goto R
	}
	bk = bj
	dn = dl
	fT = ch
	ci = fS
	dc = iy
S:
	nU = m.G1
	if dn != 0 {
		goto T
	}
	i0 = 1
U:
	if i0 != 0 {
		goto V
	}
W:
	or = m.G1
	if or == 0 {
		goto X
	}
	do = bk
	dp = dn
	bm = fT
	dq = ci
	iA = dc
Y:
	ot = m.G1
	if ot != 0 {
		goto Z
	}
	dr = base.B2i32(bm != N)
aa:
	ou = m.G1
	if ou == 0 {
		goto ab
	}
	bn = do
	ds = dp
	dd = iA
ac:
	ow = m.G1
	if ds != 0 {
		goto ad
	}
	ja = 1
ae:
	if ja != 0 {
		goto af
	}
ag:
	o3 = m.G1
	if o3 == 0 {
		goto ah
	}
	d = bn
	x = ds
	bg = dd
ai:
	o5 = m.G1
	if o5 != 0 {
		goto aj
	}
	cj = base.B2i32(N+1 != bm)
ak:
	o6 = m.G1
	if o6 == 0 {
		goto al
	}
	dt = bm
	du = dq
am:
	o7 = m.G1
	if o7 == 0 {
		goto an
	}
	jk = dt
	jl = du
	jm = aS
	jn = cj
	av = ae
	jo = N
	bp = aT
ao:
	aU = jk
	jp = jl
	jq = jm
	jr = jn
	aw = jo
	js = af
	jt = ag
	ju = ah
	iC = bg
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pa = m.G1
	if pa == 0 {
		goto aq
	}
	fX = jp
	fY = jq
	dy = jr
	aV = js
	ax = jt
	ai = ju
ar:
	pd = m.G1
	if pd == 0 {
		goto as
	}
	dz = fX
	fZ = fY
	dA = dy
	df = iC
at:
	ph = m.G1
	if ph == 0 {
		goto au
	}
	dB = fZ
	cm = dA
	cn = aV
	co = ai
av:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(v == 2) != 0 {
		goto aw
	}
	f0 = dB
ax:
	pl = m.G1
	if pl == 0 {
		goto ay
	}
	jC = f0
	jD = cm
	jE = cn
	f1 = co
az:
	pn = m.G1
	if pn == 0 {
		goto aA
	}
	jG = dz
	jH = jC
	jI = jD
aB:
	aW = jG
	bq = jH
	cp = jI
	aj = jE
	ak = f1
	dg = df
d:
	pp = m.G1
	if pp == 0 {
		goto aC
	}
	cq = bq
	aX = cp
	bh = dg
aD:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(v == 3) != 0 {
		goto aE
	}
aF:
	ps = m.G1
	if ps == 0 {
		goto aG
	}
	f2 = aU
	f3 = aW
	f4 = cq
	f5 = aw
aH:
	pt = m.G1
	if pt == 0 {
		hA = d
		hB = x
		hC = f2
		hD = f3
		hE = f4
		hF = aX
		hG = av
		eJ = c
		hH = f5
		hI = v
		hJ = aj
		hK = ax
		hL = bp
		hM = ak
		hN = w
		iF = bh
		goto n
	}
	f6 = f2
	f7 = f3
	aY = f4
	f8 = aX
	dD = av
	al = f5
	C = aj
	D = ax
	jM = bp
	z = ak
	L = bh
aI:
	pu = m.G1
	if pu == 0 {
		goto aJ
	}
	dE = f6
	br = f7
	A = f8
	G = jM
aK:
	pw = m.G1
	if pw == 0 {
		goto aL
	}
	dF = dE
	cr = dD
aM:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(v == 4) != 0 {
		goto aN
	}
	Y = dF
aO:
	pA = m.G1
	if pA == 0 {
		goto aP
	}
	dG = aY
	O = cr
aQ:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(v == 5) != 0 {
		goto aR
	}
	ay = br
aS:
	pG = m.G1
	if pG == 0 {
		goto aT
	}
	dH = dG
aU:
	pI = m.G1
	if pI == 0 {
		goto aV
	}
	dI = dH
aW:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(v == 6) != 0 {
		goto aX
	}
	ga = al
aY:
	pN = m.G1
	if pN == 0 {
		goto aZ
	}
	jR = dI
a0:
	jS = jR
	am = ga
a1:
	pS = m.G1
	if pS == 0 {
		goto a2
	}
	bs = jS
a3:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(v == 7) != 0 {
		goto a4
	}
a5:
	pW = m.G1
	if pW == 0 {
		goto a6
	}
	y = Y
a7:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(v == 8) != 0 {
		goto a8
	}
	gb = bs
a9:
	p1 = m.G1
	if p1 != 0 {
		goto ba
	}
	dJ = base.B2i32(gb != 100)
bb:
	p2 = m.G1
	if p2 == 0 {
		goto bc
	}
	aZ = ay
	cs = dJ
bd:
	p5 = m.G1
	if cs != 0 {
		goto be
	}
	jT = 1
bf:
	if jT != 0 {
		goto bg
	}
	jV = cs
bh:
	qa = m.G1
	if qa == 0 {
		goto bi
	}
	dL = jV
	dh = L
bj:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(v == 10) != 0 {
		goto bk
	}
	dM = am
bl:
	qe = m.G1
	if dM != 0 {
		goto bm
	}
	jX = 1
bn:
	if jX == 0 {
		bt = dL
		dO = dM
		iD = dh
		goto bo
	}
	dN = dL
	gd = dM
	fG = dh
bp:
	qf = m.G1
	if qf == 0 {
		goto bq
	}
	bt = dN
	dO = gd
	iD = fG
bo:
	qg = m.G1
	if qg == 0 {
		goto br
	}
	jZ = O
bs:
	ge = bt
	dP = jZ
	ct = dO
	cd = iD
o:
	qh = m.G1
	if qh == 0 {
		goto bt
	}
	dQ = ge
bu:
	qj = m.G1
	if qj == 0 {
		goto bv
	}
	j0 = dQ
	j1 = ct
	j2 = G
bw:
	j3 = aZ
	a0 = j0
	j4 = dP
	bu = j1
	gg = C
	dR = D
	bv = j2
	dS = w
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = m.G1
	if qk == 0 {
		goto by
	}
	dT = j3
	dU = j4
bz:
	ql = m.G1
	if ql == 0 {
		goto bA
	}
	gh = dU
	dW = gg
bB:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(v == 11) != 0 {
		goto bC
	}
bD:
	az = dT
	gi = gh
	gj = dW
p:
	qp = m.G1
	if qp == 0 {
		goto bE
	}
	dX = gi
	gl = gj
bF:
	qr = m.G1
	if qr == 0 {
		goto bG
	}
	cu = dX
	cv = dR
bH:
	qu = m.G1
	if qu|cv == 0 {
		goto bI
	}
	gm = gl
	gn = dS
bJ:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(v == 12) != 0 {
		goto bK
	}
	kj = gm
bL:
	kk = gn
	gu = kj
bM:
	q5 = m.G1
	if q5 == 0 {
		goto bN
	}
bO:
	kl = cu
	gv = gu
	gw = cv
	gx = kk
bP:
	q6 = m.G1
	if q6 == 0 {
		goto bQ
	}
	kq = a0
	kr = kl
	ks = bu
	kt = bv
bR:
	ku = az
	gy = kq
	gz = kr
	gA = ks
	gB = gv
	gC = gw
	gD = kt
	gE = gx
bS:
	q8 = m.G1
	if q8 == 0 {
		goto bT
	}
	gF = ku
	gG = gy
	gH = gz
	gI = gA
	gJ = gB
	gK = gC
	gL = gD
	gM = gE
	iE = cd
bU:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(v == 13) != 0 {
		goto bV
	}
	kv = gF
bW:
	bw = y
	a1 = kv
	bx = gG
	by = gH
	bz = gI
	bA = gJ
	bB = gK
	bC = gL
	bD = gM
	ce = iE
e:
	rc = m.G1
	if a1 != 0 {
		goto bX
	}
	kw = 1
bY:
	if kw == 0 {
		kR = x
		kS = bw
		g1 = a1
		kT = bx
		kU = by
		kV = bz
		kW = bA
		kX = bB
		kY = bC
		kZ = bD
		nj = ce
		goto bZ
	}
	kx = bw
	gN = a1
	d3 = bx
	d4 = by
	d5 = bz
	d6 = bA
	d7 = bB
	ky = bC
	d8 = bD
	fH = ce
b0:
	rd = m.G1
	if rd == 0 {
		goto b1
	}
	gU = kx
	gV = gN
	gW = d3
	gX = d4
	gY = d5
	gZ = ky
b2:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(v == 14) != 0 {
		goto b3
	}
	g0 = x
b4:
	rk = m.G1
	if rk == 0 {
		goto b5
	}
	kQ = gV
b6:
	kR = g0
	kS = gU
	g1 = kQ
	kT = gW
	kU = gX
	kV = gY
	kW = d6
	kX = d7
	kY = gZ
	kZ = d8
	nj = fH
bZ:
	rl = m.G1
	if rl == 0 {
		goto b7
	}
	Z = kR
	Q = kS
	k0 = g1
	E = kT
	k1 = A
	ef = kU
	aB = kV
	aC = kW
	aD = kX
	aE = kY
	an = z
	aF = kZ
	aP = nj
b8:
	rm = m.G1
	if rm == 0 {
		goto b9
	}
	g3 = k0
	eg = k1
ca:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(v == 15) != 0 {
		goto cb
	}
	cA = g3
cc:
	rt = m.G1
	if rt == 0 {
		goto cd
	}
	eh = eg
	aG = ef
ce:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(v == 16) != 0 {
		goto cf
	}
	aH = cA
cg:
	sL = m.G1
	if sL == 0 {
		goto ch
	}
	eq = eh
ci:
	sN = m.G1
	if sN == 0 {
		goto cj
	}
	hj = eq
ck:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(v == 17) != 0 {
		goto cl
	}
	ev = hj
cm:
	tw = m.G1
	if tw == 0 {
		goto cn
	}
	cG = d
	bJ = ev
	bK = aG
co:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(v == 18) != 0 {
		goto cp
	}
	cH = aH
cq:
	tC = m.G1
	if tC == 0 {
		goto cr
	}
	ew = cG
	ex = Q
cs:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(v == 19) != 0 {
		goto ct
	}
cu:
	hr = ew
	hs = ex
cv:
	tH = m.G1
	if tH == 0 {
		goto cw
	}
	cI = hr
	cJ = hs
	bL = cH
	cK = bJ
	cL = bK
g:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(v == 20) != 0 {
		goto cx
	}
cy:
	tK = m.G1
	if tK != 0 {
		goto cz
	}
	lR = 0
cA:
	ht = cI
	hu = cJ
	ey = lR
	hv = cK
	hw = cL
q:
	tL = m.G1
	if tL == 0 {
		goto cB
	}
	ao = ht
	cM = Z
	hx = hu
	ez = ey
	hy = E
	hz = hv
	eA = hw
	eB = aB
	eC = aC
	eD = aD
	bM = aE
	eE = an
	eF = aF
	fI = aP
r:
	tM = m.G1
	if tM == 0 {
		goto cC
	}
	eG = hx
	eH = hy
	eI = hz
cD:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(v == 21) != 0 {
		goto cE
	}
cF:
	tS = m.G1
	if tS == 0 {
		goto cG
	}
	hA = ao
	hB = cM
	hC = eG
	hD = ez
	hE = eH
	hF = eI
	hG = eA
	eJ = c
	hH = eB
	hI = v
	hJ = eC
	hK = eD
	hL = bM
	hM = eE
	hN = eF
	iF = fI
n:
	tT = m.G1
	if tT != 0 {
		goto cH
	}
	tU = *(*int32)(unsafe.Add(a, uint32(eJ)+32))
	lT = tU
cI:
	ap = hA
	aI = hB
	hO = hC
	cN = hD
	eK = hE
	eL = hG
	S = eJ
	eM = hH
	aJ = hI
	eN = hJ
	eO = hK
	V = hL
	eP = hM
	eQ = hN
	fJ = iF
	eR = lT
cJ:
	tV = m.G1
	if tV == 0 {
		goto cK
	}
	lU = hO
	lV = eN
	lW = eP
cL:
	aq = lU
	lX = cN
	lY = eK
	W = eR
	lZ = eL
	l3 = eM
	I = lV
	bN = eO
	ar = lW
	bO = eQ
	iG = fJ
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tZ = m.G1
	if tZ == 0 {
		goto cN
	}
	as = lX
	eS = lY
	bP = lZ
	a2 = l3
cO:
	t2 = m.G1
	if t2 == 0 {
		goto cP
	}
	eT = eS
	eU = bP
	cf = iG
cQ:
	t6 = m.G1
	if t6 == 0 {
		goto cR
	}
	eV = as
	cO = eT
	eW = eU
	eX = a2
	cP = bN
	cQ = bO
cS:
	t7 = m.G1
	if base.B2i32(t7 == 0)|base.B2i32(aJ == 22) != 0 {
		goto cT
	}
	hP = eV
cU:
	ua = m.G1
	if ua == 0 {
		bQ = hP
		ml = cO
		eY = eW
		hR = eX
		hS = cP
		a3 = cQ
		goto cV
	}
	hQ = hP
	mc = cO
	md = eW
	me = eX
	mf = cP
	mg = cQ
cW:
	ub = m.G1
	if ub == 0 {
		goto cX
	}
	mi = hQ
	mj = md
	mk = me
cY:
	bQ = mi
	ml = mc
	eY = mj
	hR = mk
	hS = mf
	a3 = mg
cV:
	uc = m.G1
	if uc == 0 {
		goto cZ
	}
	aK = ml
	hT = eY
	at = hR
	a4 = hS
c0:
	uf = m.G1
	if uf == 0 {
		goto c1
	}
	cS = hT
	aQ = cf
c2:
	uh = m.G1
	if cS != 0 {
		goto c3
	}
	mo = 1
c4:
	if mo != 0 {
		goto c5
	}
	hU = cS
c6:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(aJ == 24) != 0 {
		goto c7
	}
	cT = hU
c8:
	up = m.G1
	if up == 0 {
		goto c9
	}
	mq = I
da:
	cU = cT
	e0 = mq
	fL = aQ
db:
	ur = m.G1
	if ur == 0 {
		goto dc
	}
	e1 = cU
	e2 = e0
	fM = fL
s:
	ut = m.G1
	if ut == 0 {
		goto dd
	}
	hV = W
	cV = e1
	e3 = e2
	fN = fM
t:
	uu = m.G1
	if uu == 0 {
		goto de
	}
	e4 = bQ
	e5 = aK
	e6 = hV
	e7 = cV
	e8 = at
	e9 = e3
	fa = a4
	fb = a3
	fO = fN
h:
	uv = m.G1
	if uv != 0 {
		goto df
	}
	ms = 0
dg:
	bR = ms
	fc = e5
	cW = e6
	cX = e7
	cY = e8
	cZ = e9
	c0 = fa
	c1 = ar
	c2 = fb
	dj = fO
u:
	uw = m.G1
	if uw == 0 {
		goto dh
	}
	mu = aq
	mv = fc
di:
	fe = mu
	ff = bR
	fg = mv
	fh = cW
	fi = cX
	fj = cY
	fk = cZ
	fl = c0
	c3 = c1
	fm = c2
	fP = dj
v:
	ux = m.G1
	if ux == 0 {
		goto dj
	}
	aL = ap
	bS = aI
	mw = fe
	mx = ff
	hW = fg
	my = fh
	fn = fi
	T = S
	hX = fj
	bT = aJ
	fo = fk
	fp = fl
	X = V
	hY = c3
	bU = fm
	iH = fP
dk:
	uy = m.G1
	if uy == 0 {
		goto dl
	}
	fq = mw
	hZ = mx
	h0 = my
dm:
	uz = m.G1
	if uz == 0 {
		goto dn
	}
	mA = fq
	mB = hZ
do:
	fr = mA
	c4 = mB
	mC = hW
	mD = h0
	mE = hX
	mF = hY
	nl = iH
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uA = m.G1
	if uA == 0 {
		goto dq
	}
	c5 = mC
	c6 = mD
	fs = mE
	ft = mF
	dk = nl
dr:
	uE = m.G1
	if base.B2i32(uE == 0)|base.B2i32(bT == 25) != 0 {
		goto ds
	}
dt:
	uG = m.G1
	if uG == 0 {
		goto du
	}
	mI = fr
	mJ = c4
dv:
	uH = m.G1
	if uH == 0 {
		goto dw
	}
	mK = mJ
	mL = c6
dx:
	mM = mI
	h4 = mK
	h5 = c5
	h6 = mL
	h7 = fs
	h8 = ft
	iJ = dk
dy:
	uK = m.G1
	if uK == 0 {
		goto dz
	}
	mN = mM
	mO = fn
	mP = fo
dA:
	bV = mN
	a5 = h4
	mQ = h5
	aa = h6
	U = mO
	mR = h7
	ab = mP
	mS = fp
	mT = h8
	iK = iJ
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uO = m.G1
	if uO == 0 {
		goto dC
	}
	bW = mQ
	c7 = mR
	bX = mS
	a6 = mT
dD:
	uR = m.G1
	if uR == 0 {
		goto dE
	}
	aM = bW
	aN = c7
	fv = bX
	a7 = a6
	iL = iK
dF:
	uU = m.G1
	if uU == 0 {
		goto dG
	}
	c8 = fv
	aR = iL
dH:
	uW = m.G1
	if c8 != 0 {
		goto dI
	}
	mZ = 1
dJ:
	if mZ == 0 {
		fx = c8
		goto w
	}
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(bT == 26) != 0 {
		goto dK
	}
	fw = c8
dL:
	u0 = m.G1
	if u0 == 0 {
		goto dM
	}
	fx = fw
w:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(bT == 27) != 0 {
		goto dN
	}
	c9 = fx
dO:
	u4 = m.G1
	if u4 == 0 {
		goto dP
	}
	m1 = aa
	m2 = U
dQ:
	h9 = m1
	m3 = m2
	m4 = c9
	nn = aR
dR:
	u5 = m.G1
	if u5 == 0 {
		goto dS
	}
	m7 = ab
	m8 = m4
dT:
	a8 = a5
	bY = aM
	a9 = h9
	ba = m3
	bb = aN
	aO = m7
	bc = m8
	bd = a7
	bi = nn
c:
	u6 = m.G1
	if u6 == 0 {
		goto dU
	}
	na = bV
	nb = bY
dV:
	u7 = m.G1
	if u7 == 0 {
		goto dW
	}
dX:
	bZ = aL
	b0 = bS
	b1 = na
	be = a8
	b2 = nb
	b3 = a9
	b4 = ba
	bf = T
	b5 = bb
	b6 = bT
	b7 = aO
	b8 = bc
	b9 = X
	ca = bd
	cb = bU
	cg = bi
f:
	u8 = m.G1
	if u8 == 0 {
		goto dY
	}
	nc = b1
dZ:
	ia = bZ
	fz = b0
	fA = nc
	nd = be
	ib = b2
	fB = b3
	ic = b4
	fC = bf
	id = b5
	ie = b6
	ig = b7
	ih = b8
	ii = b9
	ij = ca
	ik = cb
	iM = cg
d0:
	va = m.G1
	if va != 0 {
		goto d1
	}
	fD = 0
d2:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(ie == 28) != 0 {
		goto d3
	}
d4:
	vd = m.G1
	if vd == 0 {
		J = fD
		K = fC
		goto b
	}
	ne = ia
	il = fz
	im = fA
	da = fD
	in = ib
	cc = fB
	io = ic
	db = fC
	ip = id
	iq = ie
	ir = ig
	is = ih
	it = ii
	iu = ij
	iv = ik
	iN = iM
d5:
	ve = m.G1
	if ve == 0 {
		goto d6
	}
	fE = ne
d7:
	vg = m.G1
	if vg == 0 {
		goto d8
	}
	fF = fE
d9:
	vi = m.G1
	if base.B2i32(vi == 0)|base.B2i32(iq == 29) != 0 {
		goto ea
	}
	iw = fF
eb:
	vl = m.G1
	if vl == 0 {
		goto ec
	}
	ng = iw
ed:
	nh = ng
ee:
	vq = m.G1
	if vq == 0 {
		goto ef
	}
	ix = nh
eg:
	vs = m.G1
	if base.B2i32(vs == 0)|base.B2i32(iq == 30) != 0 {
		goto eh
	}
ei:
	J = da
	K = db
b:
	vu = m.G1
	if vu == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + -64
	ns = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ns)))
	nt = *(*int32)(unsafe.Add(a, uint32(F)))
	nu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	nw = *(*int32)(unsafe.Add(a, uint32(F)+16))
	nx = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ny = *(*int32)(unsafe.Add(a, uint32(F)+24))
	nz = *(*int32)(unsafe.Add(a, uint32(F)+28))
	nA = *(*int32)(unsafe.Add(a, uint32(F)+32))
	vE = *(*int64)(unsafe.Add(a, uint32(F)+36))
	nB = *(*int32)(unsafe.Add(a, uint32(F)+44))
	nC = *(*int32)(unsafe.Add(a, uint32(F)+48))
	nD = *(*int32)(unsafe.Add(a, uint32(F)+52))
	nE = *(*int32)(unsafe.Add(a, uint32(F)+56))
	nF = *(*int32)(unsafe.Add(a, uint32(F)+60))
	nG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bj = nt
	dl = nG
	ch = nu
	fS = nw
	iO = nv
	iP = nx
	ae = ny
	iQ = nz
	iR = nA
	af = nB
	ag = nE
	iS = nC
	iT = nD
	w = nF
	iy = vE
	goto M
a:
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = t
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz + 4
	vA = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(H)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = s
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD - -64
	m.StepsLeft = b
	return 0
N:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 4
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	v = nN
	goto O
P:
	nP = m.G0
	iU = nP - 48
	m.G0 = iU
	iV = *(*int32)(unsafe.Add(a, uint32(bj)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	nQ = *(*int32)(unsafe.Add(a, uint32(iW)+16))
	iX = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	aS = iW
	dm = base.B2i32(iX != 3)
	c = iU
	N = nQ
	aT = iX
	ah = iV
	goto Q
R:
	if dm != 0 {
		do = bj
		dp = dl
		bm = ch
		dq = fS
		iA = iy
		goto Y
	}
	iY = 0
	nS = base.B2i32(ch != N)
	if ch != N {
		J = iY
		K = c
		goto b
	}
	vF = *(*int64)(unsafe.Add(a, uint32(bj)+64))
	iZ = *(*int32)(unsafe.Add(a, uint32(dl)))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+17)))
	bk = iZ
	dn = base.B2i32(nT&144 == 0)
	fT = nS
	ci = iY
	dc = vF
	goto S
T:
	i0 = nU
	goto U
V:
	nV = m.G1
	i1 = 0
	if base.B2i32(nV == i1)|base.B2i32(v == i1) != 0 {
		goto ek
	}
el:
	oq = m.G1
	if oq == 0 {
		J = ci
		K = c
		goto b
	}
	goto W
ek:
	i2 = 0
	nW = m.G1
	if nW == 2 {
		goto em
	}
	bl = bk
	iz = dc
en:
	n2 = m.G1
	if n2 == 2 {
		goto eo
	}
	i4 = i2
ep:
	n9 = m.G1
	oa = m.G1
	if oa != 0 {
		goto eq
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+17)))
	i5 = base.B2i32(ob&144 == 0)
er:
	if i5 != 0 {
		goto es
	}
	i6 = 1
et:
	fU = 0
	oc = m.G1
	if base.B2i32(oc == fU)|base.B2i32(i4 == fU) != 0 {
		goto eu
	}
	i7 = fU
ev:
	if i7 != 0 {
		goto ew
	}
ex:
	oe = m.G1
	if oe == 0 {
		goto ey
	}
x:
	op = m.G1
	if op == 1 {
		e = bk
		f = dn
		g = fT
		h = ci
		i = aS
		j = dm
		k = ae
		l = c
		n = N
		o = af
		p = ag
		q = aT
		r = ah
		s = w
		u = dc
		t = 0
		goto a
	}
	goto el
em:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 12
	n0 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n1 = *(*int32)(unsafe.Add(a, uint32(i3)))
	vG = *(*int64)(unsafe.Add(a, uint32(i3)+4))
	bl = n1
	iz = vG
	goto en
ez:
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = 0
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 4
	ol = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = bl
	*(*int64)(unsafe.Add(a, uint32(i8)+4)) = iz
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 12
	goto x
eo:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	i4 = n8
	goto ep
eq:
	i5 = i2
	goto er
es:
	i6 = n9
	goto et
eu:
	i7 = i6
	goto ev
ew:
	m.StepsLeft = b - 1
	Fn1649(m, bl)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		goto ez
	}
	goto ex
ey:
	of = 4
	*(*uint16)(unsafe.Add(a, uint32(bl)+16)) = uint16(of)
	*(*int64)(unsafe.Add(a, uint32(bl))) = iz
	goto x
X:
	os = 4
	*(*uint16)(unsafe.Add(a, uint32(bk)+16)) = uint16(os)
	*(*int64)(unsafe.Add(a, uint32(bk))) = dc
	J = ci
	K = c
	goto b
Z:
	dr = dm
	goto aa
ab:
	if dr != 0 {
		d = do
		x = dp
		bg = iA
		goto ai
	}
	vH = *(*int64)(unsafe.Add(a, uint32(do)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+17)))
	bn = i9
	ds = base.B2i32(ov&144 == 0)
	dd = vH
	goto ac
ad:
	ja = ow
	goto ae
af:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(v == 1) != 0 {
		goto eA
	}
eB:
	o2 = m.G1
	if o2 == 0 {
		goto eC
	}
	goto ag
eA:
	jb = 0
	oy = m.G1
	if oy == 2 {
		goto eD
	}
	bo = bn
	iB = dd
eE:
	oE = m.G1
	if oE == 2 {
		goto eF
	}
	jd = jb
eG:
	oL = m.G1
	oM = m.G1
	if oM != 0 {
		goto eH
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+17)))
	je = base.B2i32(oN&144 == 0)
eI:
	if je != 0 {
		goto eJ
	}
	jf = 1
eK:
	fV = 0
	oO = m.G1
	if base.B2i32(oO == fV)|base.B2i32(jd == fV) != 0 {
		goto eL
	}
	jg = fV
eM:
	if jg != 0 {
		goto eN
	}
eO:
	oQ = m.G1
	if oQ == 0 {
		goto eP
	}
y:
	ji = 1
	o1 = m.G1
	if o1 == ji {
		e = bn
		f = ds
		g = bm
		h = dq
		i = aS
		j = dr
		k = ae
		l = c
		n = N
		o = af
		p = ag
		q = aT
		r = ah
		s = w
		u = dd
		t = ji
		goto a
	}
	goto eB
eD:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 12
	oC = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(jc)))
	vI = *(*int64)(unsafe.Add(a, uint32(jc)+4))
	bo = oD
	iB = vI
	goto eE
eQ:
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = 0
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 4
	oX = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = bo
	*(*int64)(unsafe.Add(a, uint32(jh)+4)) = iB
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 12
	goto y
eF:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	jd = oK
	goto eG
eH:
	je = jb
	goto eI
eJ:
	jf = oL
	goto eK
eL:
	jg = jf
	goto eM
eN:
	m.StepsLeft = b - 1
	Fn1649(m, bo)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		goto eQ
	}
	goto eO
eP:
	oR = 4
	*(*uint16)(unsafe.Add(a, uint32(bo)+16)) = uint16(oR)
	*(*int64)(unsafe.Add(a, uint32(bo))) = iB
	goto y
eC:
	J = 0
	K = c
	goto b
ah:
	o4 = 4
	*(*uint16)(unsafe.Add(a, uint32(bn)+16)) = uint16(o4)
	*(*int64)(unsafe.Add(a, uint32(bn))) = dd
	J = 0
	K = c
	goto b
aj:
	cj = dr
	goto ak
al:
	if cj != 0 {
		Z = x
		Q = bm
		k0 = dq
		E = aS
		k1 = cj
		ef = ae
		aB = N
		aC = af
		aD = ag
		aE = aT
		an = ah
		aF = w
		aP = bg
		goto b8
	}
	dt = aT - 1
	du = 0
	goto am
an:
	switch dt {
	case 0, 3:
		f6 = dt
		f7 = du
		aY = aS
		f8 = cj
		dD = ae
		al = N
		C = af
		D = ag
		jM = aT
		z = ah
		L = bg
		goto aI
	case 1:
	default:
		J = du
		K = c
		goto b
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dw != 0 {
		goto eR
	}
	au = dv
eS:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	switch ck {
	case 0:
		aL = d
		bS = x
		mw = dv
		mx = dw
		hW = ck
		my = dx
		fn = ae
		T = c
		hX = N
		bT = v
		fo = af
		fp = ag
		X = au
		hY = ah
		bU = w
		iH = bg
		goto dk
	default:
		ia = d
		fz = x
		fA = dv
		nd = dw
		ib = ck
		fB = dx
		ic = ae
		fC = c
		id = N
		ie = v
		ig = af
		ih = ag
		ii = au
		ij = ah
		ik = w
		iM = bg
		goto d0
	case 2:
		goto eT
	}
eR:
	o8 = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	au = o8
	goto eS
eT:
	fW = 0
	o9 = base.B2i32(au < 2)
	if au < 2 {
		ap = d
		aI = x
		hO = o9
		cN = fW
		eK = ck
		eL = ae
		S = c
		eM = N
		aJ = v
		eN = af
		eO = ag
		V = au
		eP = ah
		eQ = w
		fJ = bg
		eR = fW
		goto cJ
	}
	jj = 1
	jk = 0
	jl = fW
	jm = ck
	jn = dx
	av = au - jj
	jo = jj
	bp = au
	goto ao
aq:
	jv = *(*int32)(unsafe.Add(a, uint32(d)+52))
	pb = *(*int32)(unsafe.Add(a, uint32(jv)+20))
	jw = *(*int32)(unsafe.Add(a, uint32(pb+aU)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	pc = *(*int32)(unsafe.Add(a, uint32(jx)+4))
	jy = 0
	fX = jy
	fY = jy
	dy = jv
	aV = jx
	ax = pc
	ai = jw
	goto ar
as:
	if ax != 0 {
		aW = fX
		bq = fY
		cp = dy
		aj = aV
		ak = ai
		dg = iC
		goto d
	}
	cl = 0
	de = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	pe = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	ni = *(*int64)(unsafe.Add(a, uint32(pe)+24))
	pf = base.B2i32(de != ni)
	if de != ni {
		aW = cl
		bq = cl
		cp = pf
		aj = aV
		ak = ai
		dg = de
		goto d
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	pg = base.B2i32(jz <= 0)
	if jz <= 0 {
		aW = cl
		bq = cl
		cp = pg
		aj = aV
		ak = ai
		dg = de
		goto d
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	dz = jA
	fZ = cl
	dA = base.B2i32(jA == 0)
	df = de
	goto at
au:
	if dA != 0 {
		jC = fZ
		jD = dA
		jE = aV
		f1 = ai
		goto az
	}
	jB = 24
	dB = dz + jB
	cm = ai + 20
	cn = c + jB
	co = c + 28
	goto av
aw:
	m.StepsLeft = b - 1
	pj = Fn2740(m, cm, df, dB, co, cn)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		e = d
		f = x
		g = aU
		h = dz
		i = dB
		j = cm
		k = av
		l = c
		n = aw
		o = cn
		p = ax
		q = bp
		r = co
		s = w
		u = df
		t = 2
		goto a
	}
	f0 = pj
	goto ax
ay:
	pm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = pm
	bq = f0
	cp = cm
	aj = cn
	ak = co
	dg = df
	goto d
aA:
	jF = *(*int32)(unsafe.Add(a, uint32(f1)+36))
	po = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	jG = po
	jH = 0
	jI = jF
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bq
	cq = c + 32
	aX = c + 44
	bh = base.I64_extend_i32_s(aW)
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2741(m, aX, cq, bh)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		e = d
		f = x
		g = aU
		h = aW
		i = cq
		j = aX
		k = av
		l = c
		n = aw
		o = aj
		p = ax
		q = bp
		r = ak
		s = w
		u = bh
		t = 3
		goto a
	}
	goto aF
aG:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if dC != 0 {
		hA = d
		hB = x
		hC = aU
		hD = dC
		hE = cq
		hF = aX
		hG = av
		eJ = c
		hH = aw
		hI = v
		hJ = aj
		hK = ax
		hL = bp
		hM = ak
		hN = w
		iF = bh
		goto n
	}
	jJ = aU + 4
	jK = base.B2i32(aw < av)
	jL = aw + 1
	if aw < av {
		aU = jJ
		jp = dC
		jq = jK
		jr = aX
		aw = jL
		js = aj
		jt = ax
		ju = ak
		iC = bh
		goto ap
	}
	f2 = jJ
	f3 = dC
	f4 = jK
	f5 = jL
	goto aH
aJ:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if f9 != 0 {
		ao = d
		cM = x
		hx = f6
		ez = f7
		hy = aY
		hz = f8
		eA = dD
		eB = al
		eC = C
		eD = D
		bM = f9
		eE = z
		eF = w
		fI = L
		goto r
	}
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jN
	pv = *(*int32)(unsafe.Add(a, uint32(d)+72))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dE = base.B2i32(jO == jN)
	br = jO
	A = pv
	G = f9
	goto aK
aL:
	if dE != 0 {
		kx = dE
		gN = br
		d3 = aY
		d4 = dD
		d5 = al
		d6 = C
		d7 = D
		ky = G
		d8 = w
		fH = L
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	dF = c + 32
	cr = c + 16
	goto aM
aN:
	m.StepsLeft = b - 1
	py = Fn2727(m, dF, 16814508, cr)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		e = d
		f = x
		g = dF
		h = br
		i = aY
		j = A
		k = cr
		l = c
		n = al
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 4
		goto a
	}
	Y = py
	goto aO
aP:
	if Y != 0 {
		pC = *(*int32)(unsafe.Add(a, uint32(aY)))
		dG = pC
		O = c + 44
		goto aQ
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bw = Y
	a1 = pB
	bx = aY
	by = cr
	bz = al
	bA = C
	bB = D
	bC = G
	bD = w
	ce = L
	goto e
aR:
	jP = 0
	m.StepsLeft = b - 1
	pE = Fn1632(m, dG, Y, -1, 161, jP, O, jP)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		e = d
		f = x
		g = Y
		h = br
		i = dG
		j = A
		k = O
		l = c
		n = al
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 5
		goto a
	}
	ay = pE
	goto aS
aT:
	pH = *(*int32)(unsafe.Add(a, _consts[30]))
	dH = base.B2i32(pH == 0)
	goto aU
aV:
	if dH != 0 {
		jS = dH
		am = al
		goto a1
	}
	pJ = *(*int32)(unsafe.Add(a, _consts[31]))
	dI = pJ
	goto aW
aX:
	m.StepsLeft = b - 1
	pL = m.T0[dI].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		e = d
		f = x
		g = Y
		h = ay
		i = dI
		j = A
		k = O
		l = c
		n = al
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 6
		goto a
	}
	ga = pL
	goto aY
aZ:
	pO = 18703064
	pP = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = pP - ga
	pQ = 18703100
	pR = *(*int32)(unsafe.Add(a, _consts[33]))
	jQ = pR - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = jQ
	jR = jQ
	goto a0
a2:
	pT = *(*int32)(unsafe.Add(a, _consts[34]))
	bs = pT
	goto a3
a4:
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		e = d
		f = x
		g = Y
		h = ay
		i = bs
		j = A
		k = O
		l = c
		n = am
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 7
		goto a
	}
	goto a5
a6:
	if ay != 0 {
		bw = Y
		a1 = ay
		bx = bs
		by = O
		bz = am
		bA = C
		bB = D
		bC = G
		bD = w
		ce = L
		goto e
	}
	pX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = pX
	goto a7
a8:
	m.StepsLeft = b - 1
	pZ = Fn1633(m, y)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		e = d
		f = x
		g = y
		h = ay
		i = bs
		j = A
		k = O
		l = c
		n = am
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 8
		goto a
	}
	gb = pZ
	goto a9
ba:
	dJ = gb
	goto bb
bc:
	if dJ != 0 {
		gF = ay
		gG = dJ
		gH = O
		gI = am
		gJ = C
		gK = D
		gL = G
		gM = w
		iE = L
		goto bU
	}
	if y != 0 {
		goto eU
	}
	gc = 0
eV:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = gc
	p4 = *(*int32)(unsafe.Add(a, _consts[38]))
	aZ = gc
	cs = p4
	goto bd
eU:
	p3 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+144)))
	gc = p3
	goto eV
be:
	jT = p5
	goto bf
bg:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(v == 9) != 0 {
		goto eW
	}
	dK = cs
eX:
	p9 = m.G1
	if dK != 0 {
		goto eY
	}
	jU = 1
eZ:
	if jU == 0 {
		dN = dK
		gd = am
		fG = L
		goto bp
	}
	jV = dK
	goto bh
eW:
	m.StepsLeft = b - 1
	p7 = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		e = d
		f = x
		g = y
		h = aZ
		i = cs
		j = A
		k = O
		l = c
		n = am
		o = C
		p = D
		q = G
		r = z
		s = w
		u = L
		t = 9
		goto a
	}
	dK = p7
	goto eX
eY:
	jU = p9
	goto eZ
bi:
	jW = aZ << 2
	dL = jW
	dh = base.I64_extend_i32_u(jW)
	goto bj
bk:
	m.StepsLeft = b - 1
	qc = Fn1588(m, dh)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		e = d
		f = x
		g = y
		h = aZ
		i = dL
		j = A
		k = O
		l = c
		n = am
		o = C
		p = D
		q = G
		r = z
		s = w
		u = dh
		t = 10
		goto a
	}
	dM = qc
	goto bl
bm:
	jX = qe
	goto bn
bq:
	if aZ != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+92)) = y
		bw = y
		a1 = 7
		bx = dN
		by = O
		bz = gd
		bA = C
		bB = D
		bC = G
		bD = w
		ce = fG
		goto e
	}
	ge = dN
	dP = O
	ct = 0
	cd = fG
	goto o
br:
	jY = base.B2i32(bt == 0)
	if bt == 0 {
		ge = bt
		dP = jY
		ct = dO
		cd = iD
		goto o
	}
	base.MemoryFill(m, dO, int32(0), bt)
	jZ = jY
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ct
	qi = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dQ = base.B2i32(qi <= 0)
	goto bu
bv:
	if dQ != 0 {
		ku = aZ
		gy = dQ
		gz = dP
		gA = ct
		gB = C
		gC = D
		gD = G
		gE = w
		goto bS
	}
	gf = 0
	j0 = gf
	j1 = gf
	j2 = gf
	goto bw
by:
	dT = 17926056
	dU = base.B2i32(y == 0)
	goto bz
bA:
	if dU != 0 {
		az = dT
		gi = dU
		gj = gg
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(y)+120))
	qm = base.B2i32(dV == 0)
	if dV == 0 {
		j7 = qm
		goto z
	}
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+144)))
	j6 = base.B2i32(uint32(j5) <= uint32(a0))
	if uint32(j5) <= uint32(a0) {
		j7 = j6
		goto z
	}
	az = dV + bv
	gi = j6
	gj = dV
	goto p
z:
	j8 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(j8)+64)) = 25
	gh = j7
	dW = j8
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn1651(m, dW, 25)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		e = d
		f = x
		g = y
		h = dT
		i = a0
		j = A
		k = gh
		l = c
		n = bu
		o = dW
		p = dR
		q = bv
		r = z
		s = dS
		u = cd
		t = 11
		goto a
	}
	goto bD
bE:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(az)+16)))
	if gk&8192 != 0 {
		goto e0
	}
e1:
	dX = base.B2i32(y == 0)
	gl = gk
	goto bF
e0:
	qq = gk&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(qq)
	goto e1
bG:
	if dX != 0 {
		kl = dX
		gv = gl
		gw = dR
		gx = dS
		goto bP
	}
	qs = *(*int32)(unsafe.Add(a, uint32(y)+36))
	qt = *(*int32)(unsafe.Add(a, uint32(y)))
	cu = qt
	cv = qs
	goto bH
bI:
	dY = 0
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+83)))
	ka = base.B2i32(j9 == dY)
	if j9 == dY {
		kk = ka
		gu = dY
		goto bM
	}
	gm = dY
	gn = ka
	goto bJ
bK:
	gp = 0
	qw = m.G1
	if qw == 2 {
		goto e2
	}
	P = cu
	dZ = cv
e3:
	qD = m.G1
	if qD == 2 {
		goto e4
	}
	kc = gp
e5:
	qK = m.G1
	if qK == 0 {
		goto e6
	}
	d0 = gp
	kd = gp
e7:
	qM = m.G1
	if qM == 0 {
		goto e8
	}
	gs = dZ
e9:
	qQ = m.G1
	kg = 0
	if base.B2i32(qQ == kg)|base.B2i32(kc == kg) != 0 {
		goto fa
	}
fb:
	qS = m.G1
	if qS == 0 {
		goto fc
	}
	kh = gs
fd:
	qT = m.G1
	if qT == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q4 = m.G1
	if q4 == 1 {
		e = d
		f = x
		g = y
		h = az
		i = a0
		j = A
		k = cu
		l = c
		n = bu
		o = gm
		p = cv
		q = bv
		r = z
		s = gn
		u = cd
		t = 12
		goto a
	}
	kj = gt
	goto bL
e2:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 8
	qA = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(qA)))
	qB = *(*int32)(unsafe.Add(a, uint32(kb)))
	qC = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	P = qB
	dZ = qC
	goto e3
ff:
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = 0
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ + 4
	q0 = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = P
	*(*int32)(unsafe.Add(a, uint32(ki)+4)) = gs
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 + 8
	gt = 0
	goto i
e4:
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG - 4
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	kc = qJ
	goto e5
e6:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(P)+83)))
	d0 = qL
	kd = base.B2i32(dZ == 3082)
	goto e7
e8:
	if kd|d0&255 == 0 {
		kh = dZ
		goto fd
	}
	qN = base.B2i32(d0&255 == 0)
	if d0&255 == 0 {
		gr = qN
		goto A
	}
	ke = *(*int32)(unsafe.Add(a, uint32(P)+220))
	if ke != 0 {
		gr = ke
		goto A
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(P)+320)) = d1
	*(*uint8)(unsafe.Add(a, uint32(P)+83)) = uint8(d1)
	qO = *(*int32)(unsafe.Add(a, uint32(P)+328))
	kf = qO - 1
	*(*int32)(unsafe.Add(a, uint32(P)+328)) = kf
	if kf == d1 {
		goto fg
	}
	gq = d1
fh:
	*(*uint16)(unsafe.Add(a, uint32(P)+332)) = uint16(gq)
	gr = gq
A:
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = 7
	gs = gr
	goto e9
fg:
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(P)+334)))
	gq = qP
	goto fh
fa:
	m.StepsLeft = b - 1
	Fn1651(m, P, 7)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		goto ff
	}
	goto fb
fc:
	gt = 7
	goto i
fe:
	qU = *(*int32)(unsafe.Add(a, uint32(P)+72))
	gt = kh & qU
	goto i
bN:
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = gu
	goto bO
bQ:
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(bu+q7))) = az
	km = bu + 4
	kn = bv + 40
	d2 = a0 + 1
	ko = *(*int32)(unsafe.Add(a, uint32(d)+84))
	kp = base.B2i32(d2 < ko)
	if d2 < ko {
		j3 = az
		a0 = d2
		j4 = kp
		bu = km
		gg = gv
		dR = gw
		bv = kn
		dS = gx
		goto bx
	}
	kq = d2
	kr = kp
	ks = km
	kt = kn
	goto bR
bT:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = y
	bw = y
	a1 = 0
	bx = gy
	by = gz
	bz = gA
	bA = gB
	bB = gC
	bC = gD
	bD = gE
	ce = cd
	goto e
bV:
	m.StepsLeft = b - 1
	ra = Fn1639(m, y)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		e = d
		f = x
		g = y
		h = gF
		i = gG
		j = A
		k = gH
		l = c
		n = gI
		o = gJ
		p = gK
		q = gL
		r = z
		s = gM
		u = iE
		t = 13
		goto a
	}
	kv = ra
	goto bW
bX:
	kw = rc
	goto bY
b1:
	re = *(*int32)(unsafe.Add(a, uint32(z)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(re)+40))
	kz = 0
	kA = base.B2i32(gO == kz)
	if kA == kz {
		goto fi
	}
	kK = kA
	kL = gN
	kM = d3
	kN = d4
	kO = d5
	kP = gO
fj:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	gU = kK
	gV = kL
	gW = kM
	gX = kN
	gY = kO
	gZ = kP
	goto b2
fi:
	d9 = d3
	ea = d4
	eb = d5
	cw = gO
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if A == 0 {
		goto fl
	}
	rf = base.B2i32(aA == 0)
	if aA == 0 {
		gR = rf
		gS = aA
		ec = d9
		ed = ea
		ee = eb
		goto j
	}
	cx = A
	cy = aA
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	kC = base.B2i32(gP != cz)
	if kC == 0 {
		goto fn
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[29]))))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+uint32(_consts[29]))))
	rg = base.B2i32(gQ != kD)
	if gQ != kD {
		gR = cx
		gS = cy
		ec = rg
		ed = gQ
		ee = cz
		goto j
	}
fo:
	kE = 1
	cx = cx + kE
	cy = cy + kE
	goto fm
fp:
	kK = gR
	kL = gS
	kM = ec
	kN = ed
	kO = ee
	kP = gT
	goto fj
j:
	gT = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	if gT != 0 {
		d9 = ec
		ea = ed
		eb = ee
		cw = gT
		goto fk
	}
	goto fp
B:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cw
	ao = d
	cM = x
	hx = kF
	ez = kG
	hy = kH
	hz = A
	eA = kI
	eB = kJ
	eC = d6
	eD = d7
	bM = cw
	eE = z
	eF = d8
	fI = fH
	goto r
fl:
	kB = base.B2i32(aA == 0)
	if aA == 0 {
		kF = kB
		kG = aA
		kH = d9
		kI = ea
		kJ = eb
		goto B
	}
	gR = kB
	gS = aA
	ec = d9
	ed = ea
	ee = eb
	goto j
fn:
	if cz != 0 {
		goto fo
	}
	kF = cx
	kG = cy
	kH = gP
	kI = kC
	kJ = cz
	goto B
b3:
	m.StepsLeft = b - 1
	ri = Fn1608(m, 16815801, c)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		e = d
		f = x
		g = gU
		h = gV
		i = gW
		j = A
		k = gX
		l = c
		n = gY
		o = d6
		p = d7
		q = gZ
		r = z
		s = d8
		u = fH
		t = 14
		goto a
	}
	g0 = ri
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g0
	kQ = 1
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	J = g1
	K = c
	goto b
b9:
	g2 = 0
	rn = *(*int32)(unsafe.Add(a, uint32(Z)))
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(rn)+16)))
	k2 = 1025
	if ro&k2 == k2 {
		J = g2
		K = c
		goto b
	}
	rp = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if rp == 1 {
		J = g2
		K = c
		goto b
	}
	k3 = an + 8
	*(*int32)(unsafe.Add(a, uint32(E)+164)) = k3
	g3 = g2
	eg = k3
	goto ca
cb:
	k4 = 1
	m.StepsLeft = b - 1
	rr = Fn2742(m, d, k4)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == k4 {
		e = d
		f = Z
		g = Q
		h = g3
		i = E
		j = eg
		k = ef
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 15
		goto a
	}
	cA = rr
	goto cc
cd:
	if cA != 0 {
		ht = d
		hu = Q
		ey = cA
		hv = eg
		hw = ef
		goto q
	}
	ru = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eh = ru
	aG = Q + 1
	goto ce
cf:
	rw = m.G1
	if rw == 2 {
		goto fq
	}
	ac = eh
	bE = aG
	g4 = B
	k5 = B
	k6 = B
fr:
	rG = m.G1
	if rG == 2 {
		goto fs
	}
	g5 = B
ft:
	rN = m.G1
	if rN == 0 {
		goto fu
	}
	ei = k5
	ej = k6
fv:
	rO = m.G1
	if rO == 0 {
		goto fw
	}
	ek = bE
	g6 = g4
	g7 = ei
fx:
	rQ = m.G1
	lc = 0
	if base.B2i32(rQ == lc)|base.B2i32(g5 == lc) != 0 {
		goto fy
	}
fz:
	g8 = ek
	g9 = g6
	ha = g7
	bF = ej
C:
	rS = m.G1
	if rS == 0 {
		goto fA
	}
	hb = g8
	lg = ha
fB:
	rU = m.G1
	if rU == 0 {
		goto fC
	}
	el = hb
	em = g9
fD:
	rX = m.G1
	if rX|em == 0 {
		goto fE
	}
	hd = lg
fF:
	rZ = m.G1
	if base.B2i32(rZ == 0)|base.B2i32(g5 == 1) != 0 {
		goto fG
	}
	lq = hd
fH:
	lr = lq
fI:
	sz = m.G1
	if sz == 0 {
		goto fJ
	}
D:
	sA = m.G1
	if sA == 0 {
		lx = bF
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	sK = m.G1
	if sK == 1 {
		e = d
		f = Z
		g = Q
		h = cA
		i = E
		j = eh
		k = aG
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 16
		goto a
	}
	aH = lx
	goto cg
fq:
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz - 20
	rA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(rA)))
	rB = *(*int32)(unsafe.Add(a, uint32(cB)))
	rC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	rD = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	rE = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	rF = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	ac = rB
	bE = rC
	g4 = rF
	k5 = rD
	k6 = rE
	goto fr
F:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = lw
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ac
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = ls
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = lu
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = lv
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = lt
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 20
	lx = 0
	goto E
fs:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 4
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	g5 = rM
	goto ft
fu:
	ei = base.B2i32(ac == 0)
	ej = 17926056
	goto fv
fw:
	if ei != 0 {
		g8 = bE
		g9 = g4
		ha = ei
		bF = ej
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)+120))
	rP = base.B2i32(cC == 0)
	if cC == 0 {
		la = rP
		goto G
	}
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+144)))
	k8 = base.B2i32(uint32(k7) <= uint32(bE))
	if uint32(k7) <= uint32(bE) {
		la = k8
		goto G
	}
	k9 = bE * 40
	g8 = k9
	g9 = k8
	ha = cC
	bF = cC + k9
	goto C
G:
	lb = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(lb)+64)) = 25
	ek = lb
	g6 = la
	g7 = cC
	goto fx
fy:
	m.StepsLeft = b - 1
	Fn1651(m, ek, 25)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == 1 {
		ls = ek
		lt = g6
		lu = g7
		lv = ej
		lw = 0
		goto F
	}
	goto fz
fA:
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+16)))
	le = 0
	lf = base.B2i32(ld&8192 == le)
	if lf == le {
		goto fK
	}
fL:
	hb = base.B2i32(ac == 0)
	lg = lf
	goto fB
fK:
	rT = ld&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(bF)+16)) = uint16(rT)
	goto fL
fC:
	if hb != 0 {
		goto D
	}
	rV = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	rW = *(*int32)(unsafe.Add(a, uint32(ac)))
	el = rW
	em = rV
	goto fD
fE:
	hc = 0
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(el)+83)))
	if rY == hc {
		lr = hc
		goto fI
	}
	hd = hc
	goto fF
fG:
	he = 0
	r0 = m.G1
	if r0 == 2 {
		goto fM
	}
	R = el
	en = em
fN:
	r7 = m.G1
	if r7 == 2 {
		goto fO
	}
	li = he
fP:
	se = m.G1
	if se == 0 {
		goto fQ
	}
	eo = he
	lj = he
fR:
	sg = m.G1
	if sg == 0 {
		goto fS
	}
	hh = en
fT:
	sk = m.G1
	lm = 0
	if base.B2i32(sk == lm)|base.B2i32(li == lm) != 0 {
		goto fU
	}
fV:
	sm = m.G1
	if sm == 0 {
		goto fW
	}
	ln = hh
fX:
	sn = m.G1
	if sn == 0 {
		goto fY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	lp = 1
	sy = m.G1
	if sy == lp {
		ls = el
		lt = em
		lu = hd
		lv = bF
		lw = lp
		goto F
	}
	lq = hi
	goto fH
fM:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 8
	r4 = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(r4)))
	r5 = *(*int32)(unsafe.Add(a, uint32(lh)))
	r6 = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	R = r5
	en = r6
	goto fN
fZ:
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = 0
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 4
	su = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = R
	*(*int32)(unsafe.Add(a, uint32(lo)+4)) = hh
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 8
	hi = 0
	goto k
fO:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	li = sd
	goto fP
fQ:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+83)))
	eo = sf
	lj = base.B2i32(en == 3082)
	goto fR
fS:
	if lj|eo&255 == 0 {
		ln = en
		goto fX
	}
	sh = base.B2i32(eo&255 == 0)
	if eo&255 == 0 {
		hg = sh
		goto H
	}
	lk = *(*int32)(unsafe.Add(a, uint32(R)+220))
	if lk != 0 {
		hg = lk
		goto H
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(R)+320)) = ep
	*(*uint8)(unsafe.Add(a, uint32(R)+83)) = uint8(ep)
	si = *(*int32)(unsafe.Add(a, uint32(R)+328))
	ll = si - 1
	*(*int32)(unsafe.Add(a, uint32(R)+328)) = ll
	if ll == ep {
		goto f0
	}
	hf = ep
f1:
	*(*uint16)(unsafe.Add(a, uint32(R)+332)) = uint16(hf)
	hg = hf
H:
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = 7
	hh = hg
	goto fT
f0:
	sj = int32(*(*uint16)(unsafe.Add(a, uint32(R)+334)))
	hf = sj
	goto f1
fU:
	m.StepsLeft = b - 1
	Fn1651(m, R, 7)
	a = m.M
	b = m.StepsLeft
	sl = m.G1
	if sl == 1 {
		goto fZ
	}
	goto fV
fW:
	hi = 7
	goto k
fY:
	so = *(*int32)(unsafe.Add(a, uint32(R)+72))
	hi = ln & so
	goto k
fJ:
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = lr
	goto D
ch:
	sM = *(*int32)(unsafe.Add(a, uint32(E)+64))
	eq = base.B2i32(sM == 0)
	goto ci
cj:
	if eq != 0 {
		cI = d
		cJ = Q
		bL = aH
		cK = eq
		cL = aG
		goto g
	}
	ly = *(*int32)(unsafe.Add(a, uint32(E)+36))
	lz = base.B2i32(ly != 2)
	if ly != 2 {
		cI = d
		cJ = Q
		bL = aH
		cK = lz
		cL = aG
		goto g
	}
	hj = lz
	goto ck
cl:
	cE = 0
	sP = m.G1
	if sP == 2 {
		goto f2
	}
	hk = E
	ad = aH
	lA = cE
	lB = cE
	hl = cE
	hm = cE
f3:
	s0 = m.G1
	if s0 == 2 {
		goto f4
	}
	hn = cE
f5:
	s7 = m.G1
	if s7 == 0 {
		goto f6
	}
	er = lA
	bH = lB
f7:
	s8 = m.G1
	if er != 0 {
		goto f8
	}
	lC = 1
f9:
	if lC == 0 {
		eu = bH
		goto l
	}
	s9 = m.G1
	lD = 0
	if base.B2i32(s9 == lD)|base.B2i32(hn == lD) != 0 {
		goto ga
	}
	es = hm
gb:
	tc = m.G1
	if tc == 0 {
		goto gc
	}
	ho = er
	cF = hl
gd:
	td = m.G1
	if td == 0 {
		goto ge
	}
	hp = ho
gf:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(hn == 1) != 0 {
		goto gg
	}
	lH = hp
gh:
	et = lH
m:
	tk = m.G1
	if tk == 0 {
		goto gi
	}
	lJ = bH
gj:
	eu = lJ
l:
	tl = m.G1
	if tl == 0 {
		goto gk
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tv = m.G1
	if tv == 1 {
		e = d
		f = Z
		g = Q
		h = aH
		i = E
		j = hj
		k = aG
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 17
		goto a
	}
	ev = lO
	goto cm
f2:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 24
	sT = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(sT)))
	sU = *(*int32)(unsafe.Add(a, uint32(bG)))
	sV = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	sW = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	sX = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	sY = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	sZ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	hk = sU
	ad = sZ
	lA = sV
	lB = sW
	hl = sX
	hm = sY
	goto f3
J:
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = lN
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq + 4
	tr = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = hk
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = lK
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = lL
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = lM
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu + 24
	lO = 0
	goto I
f4:
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 - 4
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	hn = s6
	goto f5
f6:
	vJ = int64(*(*uint16)(unsafe.Add(a, uint32(ad)+16)))
	er = base.B2i32(int64(1)<<(uint(vJ)%64)&281474976776193 == 0)
	bH = 0
	goto f7
f8:
	lC = s8
	goto f9
ga:
	m.StepsLeft = b - 1
	ta = Fn1709(m, ad)
	a = m.M
	b = m.StepsLeft
	tb = m.G1
	if tb == 1 {
		lK = er
		lL = hl
		lM = hm
		lN = 0
		goto J
	}
	es = ta
	goto gb
gc:
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+16)))
	ho = base.B2i32(lE&2 == 0)
	cF = lE
	goto gd
ge:
	if ho != 0 {
		goto gl
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	if te == 1 {
		tf = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		et = tf
		goto m
	}
gl:
	if cF&16 != 0 {
		goto gm
	}
	lG = cF & 1
	if lG != 0 {
		eu = bH
		goto l
	}
	hp = lG
	goto gf
gm:
	lF = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if cF&1024 == 0 {
		et = lF
		goto m
	}
	tg = *(*int32)(unsafe.Add(a, uint32(ad)))
	et = lF + tg
	goto m
gg:
	hq = 1
	m.StepsLeft = b - 1
	ti = Fn1713(m, ad, hq)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == hq {
		lK = hp
		lL = cF
		lM = es
		lN = hq
		goto J
	}
	lH = ti
	goto gh
gi:
	if et < 17 {
		eu = bH
		goto l
	}
	vK = *(*int64)(unsafe.Add(a, uint32(es)))
	lI = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	vL = *(*int64)(unsafe.Add(a, uint32(lI)+56))
	vM = *(*int64)(unsafe.Add(a, uint32(es+8)))
	vN = *(*int64)(unsafe.Add(a, uint32(lI - -64)))
	lJ = base.B2i32(vK^vL|(vM^vN) == 0)
	goto gj
gk:
	lO = eu
	goto I
cn:
	tx = base.B2i32(ev == 0)
	if ev == 0 {
		cI = d
		cJ = Q
		bL = aH
		cK = tx
		cL = aG
		goto g
	}
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lP
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lP
	ty = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cG = ty
	bJ = c + 32
	bK = c + 44
	goto co
cp:
	m.StepsLeft = b - 1
	tA = Fn2743(m, E, cG, Q, bJ, bK)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		e = cG
		f = Z
		g = Q
		h = aH
		i = E
		j = bJ
		k = bK
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 18
		goto a
	}
	cH = tA
	goto cq
cr:
	if cH != 0 {
		hr = cG
		hs = Q
		goto cv
	}
	tD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ew = tE
	ex = tD
	goto cs
ct:
	lQ = 1
	m.StepsLeft = b - 1
	Fn1719(m, Z, ew, ex, lQ, -1)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == lQ {
		e = ew
		f = Z
		g = ex
		h = cH
		i = E
		j = bJ
		k = bK
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 19
		goto a
	}
	goto cu
cw:
	*(*int64)(unsafe.Add(a, uint32(E)+100)) = 0
	ht = hr
	hu = hs
	ey = cH
	hv = bJ
	hw = bK
	goto q
cx:
	m.StepsLeft = b - 1
	Fn1727(m, Z, bL)
	a = m.M
	b = m.StepsLeft
	tJ = m.G1
	if tJ == 1 {
		e = cI
		f = Z
		g = cJ
		h = bL
		i = E
		j = cK
		k = cL
		l = c
		n = aB
		o = aC
		p = aD
		q = aE
		r = an
		s = aF
		u = aP
		t = 20
		goto a
	}
	goto cy
cz:
	lR = bL
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(E)+164)) = 0
	J = ey
	K = c
	goto b
cC:
	*(*int32)(unsafe.Add(a, uint32(ao)+96)) = bM
	tN = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	tO = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	tP = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	eG = tP
	eH = tO
	eI = tN
	goto cD
cE:
	m.StepsLeft = b - 1
	m.T0[eH].(func(*base.Module, int32, int32, int32, int32, int32))(m, 17946612, ao, cM, eG, eI)
	a = m.M
	b = m.StepsLeft
	tR = m.G1
	if tR == 1 {
		e = ao
		f = cM
		g = eG
		h = ez
		i = eH
		j = eI
		k = eA
		l = c
		n = eB
		o = eC
		p = eD
		q = bM
		r = eE
		s = eF
		u = fI
		t = 21
		goto a
	}
	goto cF
cG:
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+96)) = lS
	J = lS
	K = c
	goto b
cH:
	lT = hF
	goto cI
cK:
	if cN != 0 {
		bZ = ap
		b0 = aI
		b1 = hO
		be = cN
		b2 = eK
		b3 = eR
		b4 = eL
		bf = S
		b5 = eM
		b6 = aJ
		b7 = eN
		b8 = eO
		b9 = V
		ca = eP
		cb = eQ
		cg = fJ
		goto f
	}
	tW = base.B2i32(V <= 0)
	if V <= 0 {
		bZ = ap
		b0 = aI
		b1 = tW
		be = cN
		b2 = eK
		b3 = eR
		b4 = eL
		bf = S
		b5 = eM
		b6 = aJ
		b7 = eN
		b8 = eO
		b9 = V
		ca = eP
		cb = eQ
		cg = fJ
		goto f
	}
	tX = *(*int32)(unsafe.Add(a, uint32(S)+40))
	tY = *(*int32)(unsafe.Add(a, uint32(S)+36))
	lU = 0
	lV = tX
	lW = tY
	goto cL
cN:
	l4 = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	t0 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	l5 = *(*int32)(unsafe.Add(a, uint32(t0+aq<<2)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	t1 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	as = l5
	eS = l6
	bP = t1
	a2 = l4
	goto cO
cP:
	if bP != 0 {
		e4 = as
		e5 = eS
		e6 = W
		e7 = bP
		e8 = a2
		e9 = I
		fa = bN
		fb = bO
		fO = iG
		goto h
	}
	di = *(*int64)(unsafe.Add(a, uint32(eS)+24))
	t3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	nk = *(*int64)(unsafe.Add(a, uint32(t3)+24))
	t4 = base.B2i32(di != nk)
	if di != nk {
		e4 = as
		e5 = t4
		e6 = W
		e7 = bP
		e8 = a2
		e9 = I
		fa = bN
		fb = bO
		fO = di
		goto h
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	t5 = base.B2i32(l7 <= 0)
	if l7 <= 0 {
		e4 = as
		e5 = t5
		e6 = W
		e7 = bP
		e8 = a2
		e9 = I
		fa = bN
		fb = bO
		fO = di
		goto h
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(as)+40))
	eT = l8
	eU = base.B2i32(l8 == 0)
	cf = di
	goto cQ
cR:
	if eU != 0 {
		hQ = as
		mc = eT
		md = eU
		me = a2
		mf = bN
		mg = bO
		goto cW
	}
	l9 = 24
	ma = S + l9
	mb = S + 28
	eV = mb
	cO = eT + l9
	eW = mb
	eX = ma
	cP = as + 20
	cQ = ma
	goto cS
cT:
	m.StepsLeft = b - 1
	t8 = Fn2740(m, cP, cf, cO, eV, cQ)
	a = m.M
	b = m.StepsLeft
	t9 = m.G1
	if t9 == 1 {
		e = ap
		f = aI
		g = aq
		h = eV
		i = cO
		j = W
		k = eW
		l = S
		n = eX
		o = I
		p = cP
		q = V
		r = ar
		s = cQ
		u = cf
		t = 22
		goto a
	}
	hP = t8
	goto cU
cX:
	mh = *(*int32)(unsafe.Add(a, uint32(hQ)+36))
	mi = 0
	mj = mh + 8
	mk = mh + 12
	goto cY
cZ:
	cR = *(*int32)(unsafe.Add(a, uint32(hR)))
	ud = base.B2i32(cR == 0)
	if cR == 0 {
		bR = bQ
		fc = ud
		cW = W
		cX = eY
		cY = cR
		cZ = I
		c0 = hS
		c1 = ar
		c2 = a3
		dj = cf
		goto u
	}
	ue = *(*int32)(unsafe.Add(a, uint32(eY)))
	mm = cR + ar
	aK = mm
	hT = base.B2i32(uint32(I) < uint32(mm))
	at = cR
	a4 = ue
	goto c0
c1:
	if hT == 0 {
		goto gn
	}
	if I != 0 {
		goto gp
	}
	mn = 64
gq:
	fK = base.I64_extend_i32_s(mn)
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(fK) < uint64(base.I64_extend_i32_u(aK)) {
		fK = fK << 1
		goto gr
	}
	ug = *(*int32)(unsafe.Add(a, _consts[38]))
	cS = ug
	aQ = fK
	goto c2
gn:
	cU = W
	e0 = I
	fL = cf
	goto db
gp:
	mn = I
	goto gq
c3:
	mo = uh
	goto c4
c5:
	ui = m.G1
	if base.B2i32(ui == 0)|base.B2i32(aJ == 23) != 0 {
		goto gs
	}
	eZ = cS
gt:
	ul = m.G1
	if eZ != 0 {
		goto gu
	}
	mp = 1
gv:
	if mp == 0 {
		e1 = eZ
		e2 = I
		fM = aQ
		goto s
	}
	hU = eZ
	goto c6
gs:
	m.StepsLeft = b - 1
	uj = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	uk = m.G1
	if uk == 1 {
		e = ap
		f = aI
		g = aq
		h = bQ
		i = aK
		j = W
		k = cS
		l = S
		n = at
		o = I
		p = a4
		q = V
		r = ar
		s = a3
		u = aQ
		t = 23
		goto a
	}
	eZ = uj
	goto gt
gu:
	mp = ul
	goto gv
c7:
	m.StepsLeft = b - 1
	un = Fn1591(m, W, aQ)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == 1 {
		e = ap
		f = aI
		g = aq
		h = bQ
		i = aK
		j = W
		k = hU
		l = S
		n = at
		o = I
		p = a4
		q = V
		r = ar
		s = a3
		u = aQ
		t = 24
		goto a
	}
	cT = un
	goto c8
c9:
	uq = base.B2i32(cT == 0)
	if cT == 0 {
		e1 = cT
		e2 = uq
		fM = aQ
		goto s
	}
	mq = base.I32_wrap_i64(aQ)
	goto da
dc:
	us = base.B2i32(at == 0)
	if at == 0 {
		hV = us
		cV = cU
		e3 = e0
		fN = fL
		goto t
	}
	mr = cU + ar
	base.MemoryCopy(m, mr, a4, at)
	hV = mr
	cV = cU
	e3 = e0
	fN = fL
	goto t
dd:
	fe = aq
	ff = 7
	fg = aK
	fh = W
	fi = e1
	fj = at
	fk = e2
	fl = a4
	c3 = ar
	fm = a3
	fP = fM
	goto v
de:
	bR = bQ
	fc = aK
	cW = cV
	cX = cV
	cY = at
	cZ = e3
	c0 = a4
	c1 = aK
	c2 = a3
	dj = fN
	goto u
df:
	ms = e4
	goto dg
dh:
	if bR != 0 {
		fe = aq
		ff = bR
		fg = fc
		fh = cW
		fi = cX
		fj = cY
		fk = cZ
		fl = c0
		c3 = c1
		fm = c2
		fP = dj
		goto v
	}
	fd = aq + 1
	mt = base.B2i32(fd < V)
	if fd < V {
		aq = fd
		lX = bR
		lY = mt
		W = cW
		lZ = cX
		l3 = cY
		I = cZ
		bN = c0
		ar = c1
		bO = c2
		iG = dj
		goto cM
	}
	mu = fd
	mv = mt
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = c3
	bZ = ap
	b0 = aI
	b1 = fe
	be = ff
	b2 = fg
	b3 = fh
	b4 = fi
	bf = S
	b5 = fj
	b6 = aJ
	b7 = fk
	b8 = fl
	b9 = V
	ca = c3
	cb = fm
	cg = fP
	goto f
dl:
	mz = 0
	fq = base.B2i32(X < 2)
	hZ = mz
	h0 = mz
	goto dm
dn:
	if fq != 0 {
		mM = fq
		h4 = hZ
		h5 = hW
		h6 = h0
		h7 = hX
		h8 = hY
		iJ = iH
		goto dy
	}
	mA = X - 1
	mB = 0
	goto do
dq:
	nm = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	uB = *(*int32)(unsafe.Add(a, uint32(h1)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(c4+uB)))
	mG = *(*int32)(unsafe.Add(a, uint32(h2)))
	uC = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	if uC != 0 {
		iI = nm
		goto K
	}
	vO = *(*int64)(unsafe.Add(a, uint32(mG)+24))
	uD = *(*int32)(unsafe.Add(a, uint32(h1)+8))
	vP = *(*int64)(unsafe.Add(a, uint32(uD)+24))
	if vO != vP {
		iI = nm
		goto K
	}
	vQ = int64(*(*int32)(unsafe.Add(a, uint32(h2)+8)))
	iI = vQ
K:
	c5 = T + 32
	c6 = T + 44
	fs = h1
	ft = h2
	dk = iI
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn2741(m, c6, c5, dk)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		e = aL
		f = bS
		g = fr
		h = c4
		i = c5
		j = c6
		k = fn
		l = T
		n = fs
		o = fo
		p = fp
		q = X
		r = ft
		s = bU
		u = dk
		t = 25
		goto a
	}
	goto dt
du:
	mH = c4 + 4
	h3 = fr - 1
	if h3 != 0 {
		fr = h3
		c4 = mH
		mC = c5
		mD = c6
		mE = fs
		mF = ft
		nl = dk
		goto dp
	}
	mI = h3
	mJ = mH
	goto dv
dw:
	uI = *(*int32)(unsafe.Add(a, uint32(T)+44))
	uJ = *(*int32)(unsafe.Add(a, uint32(T)+32))
	mK = uI
	mL = uJ
	goto dx
dz:
	uL = base.B2i32(X <= 0)
	if X <= 0 {
		bZ = aL
		b0 = bS
		b1 = uL
		be = h4
		b2 = h5
		b3 = h6
		b4 = fn
		bf = T
		b5 = h7
		b6 = bT
		b7 = fo
		b8 = fp
		b9 = X
		ca = h8
		cb = bU
		cg = iJ
		goto f
	}
	uM = *(*int32)(unsafe.Add(a, uint32(T)+40))
	uN = *(*int32)(unsafe.Add(a, uint32(T)+36))
	mN = 0
	mO = uM
	mP = uN
	goto dA
dC:
	mU = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	uP = *(*int32)(unsafe.Add(a, uint32(mU)+20))
	mV = *(*int32)(unsafe.Add(a, uint32(uP+bV<<2)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	uQ = *(*int32)(unsafe.Add(a, uint32(mW)+4))
	bW = mW
	c7 = mU
	bX = uQ
	a6 = mV
	goto dD
dE:
	if bX != 0 {
		a8 = a5
		bY = bW
		a9 = aa
		ba = U
		bb = c7
		aO = ab
		bc = bX
		bd = a6
		bi = iK
		goto c
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(bW)+24))
	uS = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	vR = *(*int64)(unsafe.Add(a, uint32(uS)+24))
	if fQ != vR {
		a8 = a5
		bY = bW
		a9 = aa
		ba = U
		bb = c7
		aO = ab
		bc = bX
		bd = a6
		bi = fQ
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if fu == 0 {
		a8 = a5
		bY = bW
		a9 = aa
		ba = U
		bb = fu
		aO = ab
		bc = bX
		bd = a6
		bi = fQ
		goto c
	}
	uT = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	mX = fu + ab
	aM = mX
	aN = fu
	fv = base.B2i32(uint32(mX) <= uint32(U))
	a7 = uT
	iL = fQ
	goto dF
dG:
	if fv != 0 {
		h9 = aa
		m3 = U
		m4 = fv
		nn = iL
		goto dR
	}
	if U != 0 {
		goto gw
	}
	mY = 64
gx:
	fR = base.I64_extend_i32_s(mY)
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(fR) < uint64(base.I64_extend_i32_u(aM)) {
		fR = fR << 1
		goto gy
	}
	uV = *(*int32)(unsafe.Add(a, _consts[38]))
	c8 = uV
	aR = fR
	goto dH
gw:
	mY = U
	goto gx
dI:
	mZ = uW
	goto dJ
dK:
	m.StepsLeft = b - 1
	uY = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	uZ = m.G1
	if uZ == 1 {
		e = aL
		f = bS
		g = bV
		h = a5
		i = aM
		j = aa
		k = U
		l = T
		n = aN
		o = ab
		p = c8
		q = X
		r = a7
		s = bU
		u = aR
		t = 26
		goto a
	}
	fw = uY
	goto dL
dM:
	m0 = base.B2i32(fw == 0)
	if fw == 0 {
		fx = m0
		goto w
	}
	a8 = 7
	bY = aM
	a9 = aa
	ba = U
	bb = aN
	aO = ab
	bc = m0
	bd = a7
	bi = aR
	goto c
dN:
	m.StepsLeft = b - 1
	u2 = Fn1591(m, aa, aR)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		e = aL
		f = bS
		g = bV
		h = a5
		i = aM
		j = aa
		k = U
		l = T
		n = aN
		o = ab
		p = fx
		q = X
		r = a7
		s = bU
		u = aR
		t = 27
		goto a
	}
	c9 = u2
	goto dO
dP:
	if c9 != 0 {
		m1 = c9
		m2 = base.I32_wrap_i64(aR)
		goto dQ
	}
	a8 = 7
	bY = aM
	a9 = aa
	ba = U
	bb = aN
	aO = ab
	bc = c9
	bd = a7
	bi = aR
	goto c
dS:
	m5 = 0
	m6 = base.B2i32(aN == m5)
	if m6 == m5 {
		goto gz
	}
gA:
	m7 = aM
	m8 = m6
	goto dT
gz:
	base.MemoryCopy(m, h9+ab, a7, aN)
	goto gA
dU:
	fy = bV + 1
	m9 = base.B2i32(X != fy)
	if X != fy {
		bV = fy
		a5 = a8
		mQ = m9
		aa = a9
		U = ba
		mR = bb
		ab = aO
		mS = bc
		mT = bd
		iK = bi
		goto dB
	}
	na = fy
	nb = m9
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = aO
	goto dX
dY:
	if be != 0 {
		ne = bZ
		il = b0
		im = b1
		da = be
		in = b2
		cc = b3
		io = b4
		db = bf
		ip = b5
		iq = b6
		ir = b7
		is = b8
		it = b9
		iu = ca
		iv = cb
		iN = cg
		goto d5
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	nc = u9
	goto dZ
d1:
	fD = nd
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn1719(m, fz, fB, fA, 0, 1078)
	a = m.M
	b = m.StepsLeft
	vc = m.G1
	if vc == 1 {
		e = ia
		f = fz
		g = fA
		h = fD
		i = ib
		j = fB
		k = ic
		l = fC
		n = id
		o = ig
		p = ih
		q = ii
		r = ij
		s = ik
		u = iM
		t = 28
		goto a
	}
	goto d4
d6:
	if cc == 0 {
		J = da
		K = db
		goto b
	}
	vf = *(*int32)(unsafe.Add(a, _consts[30]))
	fE = base.B2i32(vf == 0)
	goto d7
d8:
	if fE != 0 {
		nh = fE
		goto ee
	}
	vh = *(*int32)(unsafe.Add(a, _consts[31]))
	fF = vh
	goto d9
ea:
	m.StepsLeft = b - 1
	vj = m.T0[fF].(func(*base.Module, int32) int32)(m, cc)
	a = m.M
	b = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		e = fF
		f = il
		g = im
		h = da
		i = in
		j = cc
		k = io
		l = db
		n = ip
		o = ir
		p = is
		q = it
		r = iu
		s = iv
		u = iN
		t = 29
		goto a
	}
	iw = vj
	goto eb
ec:
	vm = 18703064
	vn = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = vn - iw
	vo = 18703100
	vp = *(*int32)(unsafe.Add(a, _consts[33]))
	nf = vp - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = nf
	ng = nf
	goto ed
ef:
	vr = *(*int32)(unsafe.Add(a, _consts[34]))
	ix = vr
	goto eg
eh:
	m.StepsLeft = b - 1
	m.T0[ix].(func(*base.Module, int32))(m, cc)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == 1 {
		e = ix
		f = il
		g = im
		h = da
		i = in
		j = cc
		k = io
		l = db
		n = ip
		o = ir
		p = is
		q = it
		r = iu
		s = iv
		u = iN
		t = 30
		goto a
	}
	goto ei
ej:
	m.G0 = K + 48
	m.StepsLeft = b
	return J
}
func Fn4460(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ib, ic, id, ie, ig, i, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, it, iu, iv, Z, f, ei, ej, aa, ab, ay, ac, az, aA int32
	var ek, aB, aC, aD, aE, iw, ix, iy, iz, iA, iB, iC, k, iD, iE, iF int32
	var iG, el, em, iH, iI, en, bk, bl, aF, iJ, eo, iK, iL, iM, bm, ep int32
	var iN, bn, eq, er, bo, aG, es, et, iO, iP, iQ, bp, bq, eu, ev, ew int32
	var iR, ex, iS, iT, ey, ez, eA, br, bs, U, bt, ad, bu, bv, eB, bw int32
	var iU, bx, l, by, iV, bz, eC, bA, eD, eE, iW, eF, eG, eH, iX, eI int32
	var aH, eJ, iY, eK, eL, eM, iZ, ae, bB, aI, eN, eO, i0, af, V, eP int32
	var eQ, bC, eR, i1, bD, bE, bF, bG, bH, ag, eS, eT, i2, i3, eU, eV int32
	var eW, eX, eY, eZ, e0, bI, i4, e1, h, c, bJ, bK, bL, bM, bN, bO int32
	var ah, ai, n, bP, bQ, aJ, aj, i5, e2, i6, i7, e3, bR, bS, bT, ak int32
	var e4, bU, e5, bV, e6, bW, bX, bY, al, e7, bZ, e8, b0, e9, b1, b2 int32
	var b3, am, fa, b4, fb, b5, fc, b6, b7, b8, an, fd, b9, fe, ca, ff int32
	var cb, cc, cd, ao, fg, ce, fh, cf, fi, cg, fj, fk, ch, fl, ci, fm int32
	var fn, cj, fo, ck, fp, fq, cl, fr, cm, fs, ft, cn, fu, co, fv, fw int32
	var cp, fx, cq, fy, fz, cr, aK, fA, fB, aL, cs, ct, i8, i9, fC, ja int32
	var cu, fD, cv, fE, fF, fG, p, aM, fH, fI, fJ, jb, aN, fK, fL, fM int32
	var jc, jd, fN, je, jf, fO, fP, fQ, fR, jg, cw, fS, o, q, v, fT int32
	var aO, fU, fV, fW, fX, fY, cx, fZ, cy, f0, cz, f1, f2, f3, jh, ji int32
	var f4, f5, jj, jk, f6, f7, jl, jm, f8, f9, jn, jo, ga, gb, jp, jq int32
	var gc, gd, jr, js, cA, ge, gf, gg, cB, W, X, aP, ap, aq, r, s int32
	var jt, aQ, gh, gi, gj, cC, t, u, w, x, ju, aR, y, aS, gk, gl int32
	var jv, Y, jw, gm, gn, cD, cE, cF, cG, gp, cH, jx, cI, jy, aT, cJ int32
	var cK, gq, gr, jz, jA, gs, gt, jB, jC, ar, cL, cM, z, aU, gu, cN int32
	var cO, cP, jD, cQ, jE, aV, cR, as, at, aW, cS, aX, jF, au, av, aY int32
	var A, cT, gv, B, jG, gw, gx, aZ, cU, gy, a0, gz, aw, gA, gB, a1 int32
	var gC, gD, a2, cV, jH, gE, jI, jJ, cW, a3, a4, a5, cX, gF, cY, cZ int32
	var c0, c1, c2, a6, jK, gG, jL, jM, jN, jO, jP, gH, jQ, jR, c3, gI int32
	var jS, jT, jU, jV, jW, jX, jY, gJ, jZ, j0, a7, j1, c4, c5, j2, gK int32
	var j3, j4, j5, j6, j7, j8, j9, ka, gL, kb, kc, kd, ke, kf, c6, a8 int32
	var c7, c8, c9, da, kg, gM, kh, ki, kj, kk, kl, gN, km, kn, db, gO int32
	var ko, kp, kq, kr, ks, kt, ku, gP, kv, kw, a9, kx, dc, dd, ky, gQ int32
	var kz, kA, kB, kC, kD, kE, kF, kG, gR, kH, kI, kJ, kK, kL, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, kM, kN int32
	var kO, du, dv, dw, dx, dy, dz, ba, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, kP, gS, kQ, kR, kS, kT, kU, gT, kV, kW, dJ, gU, kX, kY, kZ int32
	var k0, k1, k2, k3, gV, k4, k5, bb, k6, dK, dL, k7, gW, k8, k9, la int32
	var lb, lc, ld, le, lf, gX, lg, lh, li, lj, lk, gY, dM, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, ll, lm, hd, e, d int32
	var bc, dN, dO, dP, dQ, dR, dS, dT, dU, bd, be, bf, dV, dW, ln, he int32
	var hf, lo, lp, hg, hh, lq, lr, hi, dX, hj, hk, C, dY, hl, ls, lt int32
	var lu, hm, lv, lw, lx, ly, lz, bg, lA, lB, lC, lD, dZ, d0, d1, hn int32
	var lE, lF, lG, lH, lI, lJ, lK, ho, lL, lM, ax, d2, d3, lN, hp, d4 int32
	var lO, lP, lQ, lR, lS, lT, lU, lV, lW, bh, lX, lY, lZ, l2, l3, l4 int32
	var l5, l6, hq, d5, d6, hr, d7, d8, d9, hs, l7, l8, ea, l9, ma, ht int32
	var eb, mb, hu, mc, md, hv, hw, hx, hy, me, hz, ec, mf, bi, mg, hA int32
	var bj, hB, mh, hC, mi, mj, mk, ml, ed, hD, mm, hE, hF, hG, hH, hI int32
	var mn, mo, ee, mp, mq, hJ, ef, mr, hK, ms, mt, hL, hM, hN, hO, mu int32
	var hP, hQ, mv, mw, hR, hS, mx, my, hT, hU, mz, mA, hV, hW, mB, mC int32
	var hX, mD, hY, hZ, mE, h0, mF, mG, mH, mI, mJ, mK, mL, h1, eg, h2 int32
	var h3, eh, h4, mM, h5, mN, mO, mP, mQ, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, mR, mS, mT, mU, mV, mW, j int32
	var mX, mY, mZ int32
	var m0, h6, h7, h8, h9, ia, m1, m2, m3, m4, m5, m6, m7, m8, m9, na int64
	_, _, _, _, _, _, _, _, _, _, _, _ = iE, iH, jy, jz, lO, l9, mp, mG, mH, mI, mJ, mK
	g = 0
	ib = m.G1
	if ib == 2 {
		goto o
	}
	Z = l0
	f = l1
	ei = g
	ej = g
	aa = g
	ab = g
	ay = g
	ac = g
	az = g
	aA = g
	ek = g
	aB = g
	aC = g
	aD = g
	aE = g
p:
	iw = m.G1
	if iw == 2 {
		goto q
	}
	k = g
r:
	iD = m.G1
	if iD == 0 {
		goto s
	}
	bk = ei
	bl = ej
	aF = ek
t:
	iJ = m.G1
	eo = 0
	if base.B2i32(iJ == eo)|base.B2i32(k == eo) != 0 {
		goto u
	}
v:
	iL = m.G1
	if iL == 0 {
		goto w
	}
	h = Z
	c = f
	bJ = bk
	bK = bl
	bL = aa
	bM = ab
	bN = ay
	bO = ac
	ah = az
	ai = aA
	n = aF
	bP = aB
	bQ = aC
	aJ = aD
	aj = aE
x:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
z:
	i7 = m.G1
	if i7 == 0 {
		goto A
	}
	cB = bJ
	W = bK
	X = bL
	aP = bM
	ap = bN
	aq = bO
	r = bP
	s = bQ
B:
	jt = m.G1
	if jt == 0 {
		goto C
	}
	gi = cB
	gj = W
	cC = aP
	t = ah
	u = ai
	w = aJ
	x = aj
D:
	ju = m.G1
	if ju == 0 {
		goto E
	}
	cY = gi
	cZ = gj
	c0 = X
	c1 = cC
	c2 = ap
	a6 = aq
F:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
H:
	kf = m.G1
	if kf == 0 {
		goto I
	}
	c6 = cY
	a8 = cZ
	c7 = c0
	c8 = c1
	c9 = c2
	da = a6
J:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
L:
	kL = m.G1
	if kL == 0 {
		goto M
	}
	de = h
	df = c
	dg = c6
	dh = a8
	di = c7
	dj = c8
	dk = c9
	dl = da
	dm = k
	dn = t
	do = u
	dp = n
	dq = r
	dr = s
	ds = w
	dt = x
N:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(dm == 4) != 0 {
		goto O
	}
P:
	kO = m.G1
	if kO == 0 {
		goto Q
	}
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = di
	dz = dj
	ba = dk
	dA = dl
	dB = dm
	dC = dn
	dD = do
	dE = dp
	dF = dq
	dG = dr
	dH = ds
	dI = dt
R:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(dB == 5) != 0 {
		goto S
	}
T:
	lk = m.G1
	if lk == 0 {
		goto U
	}
	gY = du
	dM = dv
	gZ = dw
	g0 = dx
	g1 = dy
	g2 = dz
	g3 = ba
	g4 = dA
	g5 = dB
	g6 = dC
	g7 = dD
	g8 = dE
	g9 = dF
	ha = dG
	hb = dH
	hc = dI
V:
	ll = m.G1
	if ll == 0 {
		goto W
	}
	hd = gZ
X:
	e = gY
	d = dM
	bc = hd
	dN = g0
	dO = g1
	dP = g2
	dQ = g3
	dR = g4
	dS = g5
	dT = g6
	dU = g7
	bd = g8
	be = g9
	bf = ha
	dV = hb
	dW = hc
i:
	ln = m.G1
	if ln == 0 {
		goto Y
	}
	C = bc
	dY = dN
	hl = dO
Z:
	ls = m.G1
	if ls == 0 {
		goto aa
	}
ab:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(dS == 6) != 0 {
		goto ac
	}
ad:
	l3 = m.G1
	if l3 == 0 {
		goto ae
	}
c:
	l6 = m.G1
	if l6 == 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
o:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 60
	ig = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(i)))
	ii = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(i)+16))
	il = *(*int32)(unsafe.Add(a, uint32(i)+20))
	im = *(*int32)(unsafe.Add(a, uint32(i)+24))
	in = *(*int32)(unsafe.Add(a, uint32(i)+28))
	io = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ip = *(*int32)(unsafe.Add(a, uint32(i)+36))
	iq = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ir = *(*int32)(unsafe.Add(a, uint32(i)+44))
	is = *(*int32)(unsafe.Add(a, uint32(i)+48))
	it = *(*int32)(unsafe.Add(a, uint32(i)+52))
	iu = *(*int32)(unsafe.Add(a, uint32(i)+56))
	iv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = ih
	f = iv
	ei = ii
	ej = ij
	aa = ik
	ab = il
	ay = im
	ac = in
	az = io
	aA = ip
	ek = iq
	aB = ir
	aC = is
	aD = it
	aE = iu
	goto p
a:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = T
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = S
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 60
	m.StepsLeft = b
	return
q:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	k = iC
	goto r
s:
	iE = 18724248
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	iG = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(iG)
	el = f + 472
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	iH = 18724240
	iI = *(*int32)(unsafe.Add(a, _consts[40]))
	en = iI - em
	*(*int32)(unsafe.Add(a, _consts[40])) = en
	bk = en
	bl = em
	aF = iF
	goto t
u:
	m.StepsLeft = b - 1
	Fn4390(m, Z)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		D = Z
		E = f
		F = bk
		G = bl
		H = aa
		I = ab
		J = ay
		K = ac
		L = az
		N = aA
		O = aF
		P = aB
		Q = aC
		R = aD
		S = aE
		T = 0
		goto a
	}
	goto v
w:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(f+1400))))
	if iM == 1 {
		goto ah
	}
	eX = aa
	eY = ab
	eZ = ay
	e0 = ac
ai:
	bI = f + 16
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	e1 = i4 | 8192
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(e1)
	h = Z
	c = f
	bJ = bI
	bK = e1
	bL = eX
	bM = eY
	bN = eZ
	bO = e0
	ah = az
	ai = aA
	n = aF
	bP = aB
	bQ = aC
	aJ = aD
	aj = aE
	goto x
ah:
	bm = f + 480
	ep = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ep != 0 {
		goto aj
	}
	eu = aa
	ev = ab
ak:
	ew = *(*int32)(unsafe.Add(a, uint32(f+1328)))
	if ew != 0 {
		goto al
	}
am:
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(f+1400))) = uint8(iR)
	ex = f + 16
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(ex))))
	iT = iS & 65532
	*(*uint16)(unsafe.Add(a, uint32(ex))) = uint16(iT)
	ey = eu
	ez = ev
	eA = bm
	br = ac
	bs = g
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = bs*88 + f + 80
	bt = *(*int32)(unsafe.Add(a, uint32(U)))
	if bt != U {
		goto ao
	}
	bD = ey
	bE = bt
	bF = ez
	bG = eA
	bH = br
ap:
	if bE != U {
		goto aq
	}
ar:
	eV = bs + 1
	if eV != 5 {
		ey = bD
		ez = bF
		eA = bG
		br = bH
		bs = eV
		goto an
	}
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(f+792))) = eW
	*(*int64)(unsafe.Add(a, uint32(f+800))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+504))) = eW
	eX = bD
	eY = bF
	eZ = bG
	e0 = bH
	goto ai
aj:
	iN = *(*int32)(unsafe.Add(a, uint32(f+488)))
	bn = f + 484
	eq = f + 496
	er = f + 492
	bo = iN
	aG = ep
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == 1 {
		goto at
	}
	bp = aG
	bq = bo - 1
au:
	if bp != 0 {
		bo = bq
		aG = bp
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f+488))) = bq
	eu = bn
	ev = er
	goto ak
at:
	es = aG + 2000
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	iO = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(es))) = iO
	*(*int32)(unsafe.Add(a, uint32(bn))) = aG
	*(*int32)(unsafe.Add(a, uint32(bm))) = et
	iP = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = iP + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(er)))
	bp = et
	bq = iQ
	goto au
al:
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	goto am
ao:
	ad = bt
	bu = br
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ad-48)))
	eB = ad - 36
	bw = int32(*(*int16)(unsafe.Add(a, uint32(eB))))
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(ad-34))))
	bx = bv + bw*iU
	if uint32(bv) < uint32(bx) {
		goto aw
	}
	eQ = eB
	bC = bu
ax:
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if U != eR {
		ad = eR
		bu = bC
		goto av
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(U)))
	bD = eQ
	bE = i1
	bF = bx
	bG = bw
	bH = bC
	goto ap
aw:
	l = bv
	by = bu
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l)))
	bz = iV & 31
	eC = base.B2i32(bz == 0)
	if bz == 0 {
		af = eC
		V = by
		goto b
	}
	if bz == 29 {
		af = eC
		V = by
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	eD = bA + 2108
	m0 = *(*int64)(unsafe.Add(a, uint32(bA+8)))
	eE = 4
	iW = *(*int32)(unsafe.Add(a, uint32(bA+eE)))
	eF = base.I32_wrap_i64(int64(uint64(m0*base.I64_extend_i32_u(l-iW)) >> 48))
	eG = int32(uint32(eF) >> 2)
	eH = eD + eG&16376
	iX = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = base.I32_rotl(int32(-2), eF)
	aH = iX & eI
	*(*int32)(unsafe.Add(a, uint32(eH))) = aH
	eJ = eD + (eG|eE)&16380
	iY = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = iY & eI
	eK = *(*int32)(unsafe.Add(a, uint32(l)))
	eL = 0
	eM = base.B2i32(eK&256 == eL)
	if eM == eL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eK & -289
	af = eM
	V = aH
b:
	eP = l + bw
	if uint32(eP) < uint32(bx) {
		l = eP
		by = V
		goto ay
	}
	eQ = af
	bC = V
	goto ax
az:
	iZ = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = iZ
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = ae & -33
	if bB == ae {
		af = bB
		V = aH
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	eN = base.B2i32(aI == ae)
	if aI == ae {
		goto aB
	}
	eO = aI
aC:
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	i0 = base.B2i32(eN == 0)
	if eN == 0 {
		ae = aI
		goto aA
	}
	af = i0
	V = aH
	goto b
aB:
	eO = bB
	goto aC
aq:
	ag = bE
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 0
	base.MemoryFill(m, ag+1800, eS, int32(256))
	base.MemoryFill(m, ag+264, eS, int32(1024))
	eT = ag - 24
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	i3 = i2 & 249
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(i3)
	eU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if U != eU {
		ag = eU
		goto aD
	}
	goto ar
y:
	m.StepsLeft = b - 1
	Fn4390(m, c)
	a = m.M
	b = m.StepsLeft
	e2 = 1
	i6 = m.G1
	if i6 == e2 {
		D = h
		E = c
		F = bJ
		G = bK
		H = bL
		I = bM
		J = bN
		K = bO
		L = ah
		N = ai
		O = n
		P = bP
		Q = bQ
		R = aJ
		S = aj
		T = e2
		goto a
	}
	goto z
A:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(c+508))) = e3
	bR = c + 60
	bS = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if bS == e3 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+68)))
	ak = *(*int32)(unsafe.Add(a, uint32(bR)))
	e4 = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if uint32(ak) < uint32(e4) {
		goto aE
	}
	if bT == 0 {
		goto d
	}
	bU = bT
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if e5 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU
d:
	h6 = 0
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = h6
	*(*int64)(unsafe.Add(a, uint32(bR))) = h6
	bW = c + 148
	bX = *(*int32)(unsafe.Add(a, uint32(c+160)))
	if bX == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+156)))
	al = *(*int32)(unsafe.Add(a, uint32(bW)))
	e7 = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if uint32(e7) <= uint32(al) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	*(*int32)(unsafe.Add(a, uint32(al+8))) = bY
	*(*int32)(unsafe.Add(a, uint32(al+4))) = e7
	bZ = al
aI:
	e8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if e8 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ
e:
	h7 = 0
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = h7
	*(*int64)(unsafe.Add(a, uint32(bW))) = h7
	b1 = c + 236
	b2 = *(*int32)(unsafe.Add(a, uint32(c+248)))
	if b2 == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+244)))
	am = *(*int32)(unsafe.Add(a, uint32(b1)))
	fa = *(*int32)(unsafe.Add(a, uint32(c+240)))
	if uint32(fa) <= uint32(am) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	*(*int32)(unsafe.Add(a, uint32(am+8))) = b3
	*(*int32)(unsafe.Add(a, uint32(am+4))) = fa
	b4 = am
aL:
	fb = *(*int32)(unsafe.Add(a, uint32(b2)))
	if fb != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4
f:
	h8 = 0
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = h8
	*(*int64)(unsafe.Add(a, uint32(b1))) = h8
	b6 = c + 324
	b7 = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if b7 == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+332)))
	an = *(*int32)(unsafe.Add(a, uint32(b6)))
	fd = *(*int32)(unsafe.Add(a, uint32(c+328)))
	if uint32(fd) <= uint32(an) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(an+8))) = b8
	*(*int32)(unsafe.Add(a, uint32(an+4))) = fd
	b9 = an
aO:
	fe = *(*int32)(unsafe.Add(a, uint32(b7)))
	if fe != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9
g:
	h9 = 0
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = h9
	*(*int64)(unsafe.Add(a, uint32(b6))) = h9
	cb = c + 412
	cc = *(*int32)(unsafe.Add(a, uint32(c+424)))
	if cc == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+420)))
	ao = *(*int32)(unsafe.Add(a, uint32(cb)))
	fg = *(*int32)(unsafe.Add(a, uint32(c+416)))
	if uint32(fg) <= uint32(ao) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = cd
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = fg
	ce = ao
aR:
	fh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if fh != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce
h:
	ia = 0
	*(*int64)(unsafe.Add(a, uint32(cb)+8)) = ia
	*(*int64)(unsafe.Add(a, uint32(cb))) = ia
	cg = *(*int32)(unsafe.Add(a, uint32(c+100)))
	if cg != 0 {
		goto aT
	}
aU:
	ci = *(*int32)(unsafe.Add(a, uint32(c+188)))
	if ci != 0 {
		goto aV
	}
aW:
	ck = *(*int32)(unsafe.Add(a, uint32(c+276)))
	if ck != 0 {
		goto aX
	}
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(c+364)))
	if cm != 0 {
		goto aZ
	}
a0:
	co = *(*int32)(unsafe.Add(a, uint32(c+452)))
	if co != 0 {
		goto a1
	}
a2:
	cq = c + 24
	fy = c + 468
	fz = c + 464
	cr = g
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = cq + cr*88
	fA = aK + 52
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	if fB != 0 {
		goto a4
	}
a5:
	cv = aK + 56
	fE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fE != cv {
		goto a6
	}
a7:
	fO = cr + 1
	if fO != 5 {
		cr = fO
		goto a3
	}
	fP = h + 16
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	fR = fQ & 8
	if fR == 0 {
		goto a8
	}
a9:
	cw = 0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = cw * 88
	o = h + 24 + fS
	q = fS + cq
	v = q + 56
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if fT != v {
		goto bb
	}
bc:
	fV = 60
	fW = q + fV
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = o + 56
	fY = o + fV
	cx = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = v
	*(*int32)(unsafe.Add(a, uint32(fY))) = fX
	fZ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(fZ+4))) = cx
	*(*int32)(unsafe.Add(a, uint32(cx))) = fZ
	*(*int32)(unsafe.Add(a, uint32(fW))) = v
	*(*int32)(unsafe.Add(a, uint32(v))) = v
	cy = q + 52
	f0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if f0 != 0 {
		goto bd
	}
be:
	f2 = 80
	f3 = o + f2
	jh = *(*int32)(unsafe.Add(a, uint32(f3)))
	ji = *(*int32)(unsafe.Add(a, uint32(q+f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = jh + ji
	f4 = 84
	f5 = o + f4
	jj = *(*int32)(unsafe.Add(a, uint32(f5)))
	jk = *(*int32)(unsafe.Add(a, uint32(q+f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = jj + jk
	f6 = 4
	f7 = o + f6
	jl = *(*int32)(unsafe.Add(a, uint32(f7)))
	jm = *(*int32)(unsafe.Add(a, uint32(q+f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = jl + jm
	f8 = 16
	f9 = o + f8
	jn = *(*int32)(unsafe.Add(a, uint32(f9)))
	jo = *(*int32)(unsafe.Add(a, uint32(q+f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = jn + jo
	ga = 20
	gb = o + ga
	jp = *(*int32)(unsafe.Add(a, uint32(gb)))
	jq = *(*int32)(unsafe.Add(a, uint32(q+ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = jp + jq
	gc = 24
	gd = o + gc
	jr = *(*int32)(unsafe.Add(a, uint32(gd)))
	js = *(*int32)(unsafe.Add(a, uint32(q+gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = jr + js
	cA = cw + 1
	if cA != 5 {
		cw = cA
		goto ba
	}
	ge = c + 524
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = 0
	cB = gg
	W = gf
	X = base.B2i32(gf == gg)
	aP = cy
	ap = cA
	aq = cq
	r = fR
	s = ge
	goto B
aE:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = bT
	*(*int32)(unsafe.Add(a, uint32(ak+4))) = e4
	bU = ak
	goto aF
aG:
	bV = e5
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	if e6 != 0 {
		bV = e6
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = bU
	goto d
aH:
	if bY != 0 {
		bZ = bY
		goto aI
	}
	goto e
aJ:
	b0 = e8
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	if e9 != 0 {
		b0 = e9
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b0+8))) = bZ
	goto e
aK:
	if b3 != 0 {
		b4 = b3
		goto aL
	}
	goto f
aM:
	b5 = fb
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b5+8)))
	if fc != 0 {
		b5 = fc
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b5+8))) = b4
	goto f
aN:
	if b8 != 0 {
		b9 = b8
		goto aO
	}
	goto g
aP:
	ca = fe
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	if ff != 0 {
		ca = ff
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = b9
	goto g
aQ:
	if cd != 0 {
		ce = cd
		goto aR
	}
	goto h
aS:
	cf = fh
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	if fi != 0 {
		cf = fi
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cf+8))) = ce
	goto h
aT:
	fj = c + 76
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if fk != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = cg
bl:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	goto aU
bk:
	ch = fk
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ch+40)))
	if fl != 0 {
		ch = fl
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ch+40))) = cg
	goto bl
aV:
	fm = c + 164
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fn != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = ci
bo:
	*(*int32)(unsafe.Add(a, uint32(c+188))) = 0
	goto aW
bn:
	cj = fn
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cj+40)))
	if fo != 0 {
		cj = fo
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cj+40))) = ci
	goto bo
aX:
	fp = c + 252
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if fq != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = ck
br:
	*(*int32)(unsafe.Add(a, uint32(c+276))) = 0
	goto aY
bq:
	cl = fq
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cl+40)))
	if fr != 0 {
		cl = fr
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cl+40))) = ck
	goto br
aZ:
	fs = c + 340
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = cm
bu:
	*(*int32)(unsafe.Add(a, uint32(c+364))) = 0
	goto a0
bt:
	cn = ft
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cn+40)))
	if fu != 0 {
		cn = fu
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cn+40))) = cm
	goto bu
a1:
	fv = c + 428
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if fw != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = co
bx:
	*(*int32)(unsafe.Add(a, uint32(c+452))) = 0
	goto a2
bw:
	cp = fw
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cp+40)))
	if fx != 0 {
		cp = fx
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cp+40))) = co
	goto bx
a4:
	aL = fB
	cs = fA
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = aL + 40
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(aL+18))))
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(aL+20))))
	if i8 == i9 {
		goto bA
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = ja
	fD = ct
bB:
	if cu != 0 {
		aL = cu
		cs = fD
		goto bz
	}
	goto a5
bA:
	fC = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fC
	cu = fC
	fD = cs
	goto bB
a6:
	fF = aK + 80
	fG = aK + 84
	p = fE
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	fH = p - 32
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(fH))))
	fJ = p - 34
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(fJ))))
	if fI == jb {
		goto bD
	}
bE:
	if cv != aM {
		p = aM
		goto bC
	}
	goto a7
bD:
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(fJ))) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(fH))) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(p-20))) = aN
	*(*uint16)(unsafe.Add(a, uint32(p-36))) = uint16(aN)
	fK = p - 52
	*(*int64)(unsafe.Add(a, uint32(fK))) = 0
	fL = 4
	fM = *(*int32)(unsafe.Add(a, uint32(p+fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = aM
	*(*int32)(unsafe.Add(a, uint32(aM+fL))) = fM
	jc = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fK
	*(*int32)(unsafe.Add(a, uint32(p-12))) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(fF)))
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(fF))) = jd - fN
	je = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = je - fI
	jf = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = jf + fN
	goto bE
a8:
	jg = fQ | 8
	*(*uint16)(unsafe.Add(a, uint32(fP))) = uint16(jg)
	goto a9
bb:
	aO = fT
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO-20))) = o
	*(*int32)(unsafe.Add(a, uint32(aO-16))) = h
	fU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if v != fU {
		aO = fU
		goto bF
	}
	goto bc
bd:
	cz = o + 52
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if f1 != 0 {
		cz = f1 + 40
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = f0
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	goto be
C:
	if X != 0 {
		e = h
		d = c
		bc = cB
		dN = W
		dO = X
		dP = aP
		dQ = ap
		dR = aq
		dS = k
		dT = ah
		dU = ai
		bd = n
		be = r
		bf = s
		dV = aJ
		dW = aj
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	gh = base.B2i32(aQ == 0)
	if aQ == 0 {
		e = h
		d = c
		bc = W
		dN = gh
		dO = X
		dP = aP
		dQ = ap
		dR = aq
		dS = k
		dT = ah
		dU = ai
		bd = n
		be = r
		bf = s
		dV = aQ
		dW = aj
		goto i
	}
	gi = W
	gj = gh
	cC = 0
	t = h + 536
	u = h + 540
	w = aQ
	x = c + 524
	goto D
E:
	aR = X
	y = cC
	aS = ap
	gk = aq
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = y << 2
	jv = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = *(*int32)(unsafe.Add(a, uint32(gl+jv+8)))
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(Y+18))))
	if jw == 0 {
		goto bI
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Y+44)))
	cL = 1
	cM = h + 524
	z = *(*int32)(unsafe.Add(a, uint32(cM)))
	if z == 0 {
		goto bJ
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if aU == 0 {
		goto bK
	}
	gu = z + 8
	cN = aU
	cO = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(uint32(cN+cO) >> 1)
	jD = *(*int32)(unsafe.Add(a, uint32(gu+cP<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(jD+44)))
	jE = base.B2i32(uint32(cQ) < uint32(ar))
	if uint32(cQ) < uint32(ar) {
		goto bM
	}
	aV = cP
bN:
	if uint32(cQ) < uint32(ar) {
		goto bO
	}
	cR = cO
bP:
	if uint32(cR) < uint32(aV) {
		cN = aV
		cO = cR
		goto bL
	}
	as = aV
	at = jE
	aW = gu
bQ:
	cS = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if uint32(aU) < uint32(cS) {
		goto bR
	}
	if cS == 0 {
		au = as
		av = at
		aY = aW
		A = cL
		goto j
	}
	aX = cS << 1
	jF = base.B2i32(1073741824 <= uint32(aX))
	if 1073741824 <= uint32(aX) {
		goto bS
	}
	au = as
	av = at
	aY = aW
	A = aX
j:
	cT = A << 2
	gv = cT + 8
	if uint32(gv) < uint32(cT) {
		c6 = au
		a8 = cT
		c7 = av
		c8 = y
		c9 = aY
		da = A
		goto J
	}
	m.StepsLeft = b - 1
	B = Fn9754(m, z, gv)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		de = h
		df = c
		dg = au
		dh = B
		di = av
		dj = y
		dk = aY
		dl = A
		dm = k
		dn = t
		do = u
		dp = n
		dq = r
		dr = s
		ds = w
		dt = x
		goto N
	}
	if z != 0 {
		goto bT
	}
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = gw
	gx = gw
bU:
	*(*int32)(unsafe.Add(a, uint32(cM))) = B
	*(*int32)(unsafe.Add(a, uint32(B+4))) = A
	aZ = au
	cU = B
	gy = av
	a0 = A
	gz = gx
bV:
	aw = gz - aZ
	if 1073741824 <= uint32(aw) {
		du = h
		dv = c
		dw = aZ
		dx = cU
		dy = gy
		dz = y
		ba = aw
		dA = a0
		dB = k
		dC = t
		dD = u
		dE = n
		dF = r
		dG = s
		dH = w
		dI = x
		goto R
	}
	gA = ar + 4
	gB = 2
	a1 = aZ << (uint(gB) % 32)
	gC = aw << (uint(gB) % 32)
	if gC != 0 {
		goto bW
	}
bX:
	a2 = ar + 65536
	cV = *(*int32)(unsafe.Add(a, uint32(cM)))
	jH = *(*int32)(unsafe.Add(a, uint32(cV)))
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = jH + gE
	*(*int32)(unsafe.Add(a, uint32(cV+a1+8))) = Y
	jI = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(gA) <= uint32(jI-gE) {
		goto bY
	}
bZ:
	jJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a2) <= uint32(jJ) {
		cW = a2
		a3 = a1
		a4 = aw
		a5 = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	cW = a2
	a3 = a1
	a4 = aw
	a5 = a0
k:
	cX = y + 1
	gF = base.B2i32(w == cX)
	if gF == 0 {
		aR = a3
		y = cX
		aS = a4
		gk = a5
		goto bH
	}
	gY = h
	dM = c
	gZ = gF
	g0 = cW
	g1 = a3
	g2 = cX
	g3 = a4
	g4 = a5
	g5 = k
	g6 = t
	g7 = u
	g8 = n
	g9 = r
	ha = s
	hb = w
	hc = x
	goto V
bS:
	cY = as
	cZ = jF
	c0 = at
	c1 = y
	c2 = aW
	a6 = aX
	goto F
bI:
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[41]))
	cD = *(*int32)(unsafe.Add(a, _consts[42]))
	if cD != 0 {
		goto b0
	}
	cK = gm
b1:
	gq = (cD + (cK ^ -1)) << 2
	if gq != 0 {
		goto b2
	}
b3:
	jz = 18724288
	jA = *(*int32)(unsafe.Add(a, _consts[42]))
	gs = 1
	*(*int32)(unsafe.Add(a, _consts[42])) = jA - gs
	gt = c + 532
	jB = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = jB + gs
	jC = *(*int32)(unsafe.Add(a, uint32(Y+44)))
	m.StepsLeft = b - 1
	Fn9752(m, jC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, Y)
	a = m.M
	b = m.StepsLeft
	cW = gl
	a3 = aR
	a4 = aS
	a5 = gk
	goto k
b0:
	cE = *(*int32)(unsafe.Add(a, uint32(Y+44)))
	cF = gm
	cG = cD
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = 1
	cH = int32(uint32(cF+cG) >> (uint(gp) % 32))
	jx = *(*int32)(unsafe.Add(a, uint32(gn+cH<<2)))
	cI = *(*int32)(unsafe.Add(a, uint32(jx+44)))
	jy = base.B2i32(uint32(cI) < uint32(cE))
	if uint32(cI) < uint32(cE) {
		goto b5
	}
	aT = cF
b6:
	if uint32(cI) < uint32(cE) {
		goto b7
	}
	cJ = cH
b8:
	if uint32(aT) < uint32(cJ) {
		cF = aT
		cG = cJ
		goto b4
	}
	cK = aT
	goto b1
b5:
	aT = cH + gp
	goto b6
b7:
	cJ = cG
	goto b8
b2:
	gr = gn + cK<<2
	base.MemoryCopy(m, gr, gr+4, gq)
	goto b3
bJ:
	au = 0
	av = aR
	aY = aS
	A = cL
	goto j
bK:
	as = 0
	at = aR
	aW = aS
	goto bQ
bM:
	aV = cN
	goto bN
bO:
	cR = cP + 1
	goto bP
bR:
	aZ = as
	cU = z
	gy = at
	a0 = cL
	gz = aU
	goto bV
bT:
	jG = *(*int32)(unsafe.Add(a, uint32(B)))
	gx = jG
	goto bU
bW:
	gD = cU + a1
	base.MemoryCopy(m, gD+12, gD+8, gC)
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(t))) = gA
	goto bZ
G:
	gG = 0
	jL = m.G1
	if jL == 2 {
		goto b9
	}
	c3 = a6
	gI = gG
ca:
	jS = m.G1
	if jS == 2 {
		goto cb
	}
	gJ = gG
cc:
	jZ = m.G1
	if jZ == 0 {
		goto cd
	}
	c4 = c3
	c5 = gI
ce:
	j2 = m.G1
	gK = 0
	if base.B2i32(j2 == gK)|base.B2i32(gJ == gK) != 0 {
		goto cf
	}
cg:
	j4 = m.G1
	if j4 == 0 {
		goto ch
	}
ci:
	ke = m.G1
	if ke == 1 {
		D = h
		E = c
		F = cY
		G = cZ
		H = c0
		I = c1
		J = c2
		K = a6
		L = t
		N = u
		O = n
		P = r
		Q = s
		R = w
		S = x
		T = 2
		goto a
	}
	goto H
b9:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 8
	jP = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(gH)))
	jR = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	c3 = jQ
	gI = jR
	goto ca
cj:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = c4
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = c5
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 8
	goto ci
cb:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	gJ = jY
	goto cc
cd:
	j0 = m.G0
	a7 = j0 - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7))) = c3
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 4
	j1 = *(*int32)(unsafe.Add(a, _consts[22]))
	c4 = j1
	c5 = a7
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3887(m, c4, 16956367, c5)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		goto cj
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gM = 0
	kh = m.G1
	if kh == 2 {
		goto ck
	}
	db = a8
	gO = gM
cl:
	ko = m.G1
	if ko == 2 {
		goto cm
	}
	gP = gM
cn:
	kv = m.G1
	if kv == 0 {
		goto co
	}
	dc = db
	dd = gO
cp:
	ky = m.G1
	gQ = 0
	if base.B2i32(ky == gQ)|base.B2i32(gP == gQ) != 0 {
		goto cq
	}
cr:
	kA = m.G1
	if kA == 0 {
		goto cs
	}
ct:
	kK = m.G1
	if kK == 1 {
		D = h
		E = c
		F = c6
		G = a8
		H = c7
		I = c8
		J = c9
		K = da
		L = t
		N = u
		O = n
		P = r
		Q = s
		R = w
		S = x
		T = 3
		goto a
	}
	goto L
ck:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 8
	kl = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = *(*int32)(unsafe.Add(a, uint32(gN)))
	kn = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	db = km
	gO = kn
	goto cl
cu:
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = 0
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 4
	kG = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = dc
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = dd
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 8
	goto ct
cm:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	gP = ku
	goto cn
co:
	kw = m.G0
	a9 = kw - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = db
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 8
	kx = *(*int32)(unsafe.Add(a, _consts[22]))
	dc = kx
	dd = a9
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn3887(m, dc, 16956323, dd)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		goto cu
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn3907(m, 16899415, 0)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		D = de
		E = df
		F = dg
		G = dh
		H = di
		I = dj
		J = dk
		K = dl
		L = dn
		N = do
		O = dp
		P = dq
		Q = dr
		R = ds
		S = dt
		T = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	gS = 0
	kQ = m.G1
	if kQ == 2 {
		goto cv
	}
	dJ = 4
	gU = gS
cw:
	kX = m.G1
	if kX == 2 {
		goto cx
	}
	gV = gS
cy:
	k4 = m.G1
	if k4 == 0 {
		goto cz
	}
	dK = dJ
	dL = gU
cA:
	k7 = m.G1
	gW = 0
	if base.B2i32(k7 == gW)|base.B2i32(gV == gW) != 0 {
		goto cB
	}
cC:
	k9 = m.G1
	if k9 == 0 {
		goto cD
	}
cE:
	lj = m.G1
	if lj == 1 {
		D = du
		E = dv
		F = dw
		G = dx
		H = dy
		I = dz
		J = ba
		K = dA
		L = dC
		N = dD
		O = dE
		P = dF
		Q = dG
		R = dH
		S = dI
		T = 5
		goto a
	}
	goto T
cv:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 8
	kU = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(gT)))
	kW = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	dJ = kV
	gU = kW
	goto cw
cF:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = 0
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = dK
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = dL
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 8
	goto cE
cx:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	gV = k3
	goto cy
cz:
	k5 = m.G0
	bb = k5 - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb))) = dJ
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ba
	k6 = *(*int32)(unsafe.Add(a, _consts[22]))
	dK = k6
	dL = bb
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn3887(m, dK, 16956367, dL)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		goto cF
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	lm = *(*int32)(unsafe.Add(a, uint32(dM+524)))
	hd = lm
	goto X
Y:
	he = 528
	hf = e + he
	lo = *(*int32)(unsafe.Add(a, uint32(hf)))
	lp = *(*int32)(unsafe.Add(a, uint32(d+he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = lo + lp
	hg = 532
	hh = e + hg
	lq = *(*int32)(unsafe.Add(a, uint32(hh)))
	lr = *(*int32)(unsafe.Add(a, uint32(d+hg)))
	hi = lq + lr
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	m.StepsLeft = b - 1
	Fn9752(m, bc)
	a = m.M
	b = m.StepsLeft
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = dX
	*(*int64)(unsafe.Add(a, uint32(d+464))) = 0
	hj = d + 556
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = dX
	C = hk
	dY = base.B2i32(hk == dX)
	hl = hi
	goto Z
aa:
	if dY != 0 {
		goto c
	}
	lt = *(*int32)(unsafe.Add(a, uint32(e+556)))
	if lt != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e+556))) = C
	goto c
ac:
	hm = 0
	lv = m.G1
	if lv == 2 {
		goto cG
	}
	dZ = C
	d0 = 2458
	d1 = e
	hn = hm
cH:
	lE = m.G1
	if lE == 2 {
		goto cI
	}
	ho = hm
cJ:
	lL = m.G1
	if lL == 0 {
		goto cK
	}
	d2 = d0
	d3 = hn
cL:
	lN = m.G1
	hp = 0
	if base.B2i32(lN == hp)|base.B2i32(ho == hp) != 0 {
		goto cM
	}
cN:
	lQ = m.G1
	if lQ == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l2 = m.G1
	if l2 == 1 {
		D = e
		E = d
		F = C
		G = dY
		H = hl
		I = dP
		J = dQ
		K = dR
		L = dT
		N = dU
		O = bd
		P = be
		Q = bf
		R = dV
		S = dW
		T = 6
		goto a
	}
	goto ad
cG:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 16
	lz = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(bg)))
	lB = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	dZ = lA
	d0 = lB
	d1 = lC
	hn = lD
	goto cH
cP:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = d4
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dZ
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = d3
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 16
	goto l
cI:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	ho = lK
	goto cJ
cK:
	lM = m.G0
	ax = lM - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = d1
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = d0
	d2 = ax + 8
	d3 = ax
	goto cL
cM:
	d4 = 0
	m.StepsLeft = b - 1
	lO = Fn7369(m, dZ, 4075, d4, d2, d4)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		goto cP
	}
	goto cN
cO:
	m.G0 = d3 + 16
	goto l
ae:
	l4 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if !(5 <= uint32(l5)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, C)
	a = m.M
	b = m.StepsLeft
	goto c
af:
	hq = d + 552
	d5 = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	if d5 != 0 {
		goto cQ
	}
cR:
	hz = d + 1336
	ec = *(*int32)(unsafe.Add(a, uint32(hz)))
	if ec != 0 {
		goto cS
	}
cT:
	mh = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(mh) < 32768 {
		goto m
	}
	hC = *(*int32)(unsafe.Add(a, _consts[44]))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if mi&16 != 0 {
		goto cU
	}
	mo = m.G0
	ee = mo - 16
	m.G0 = ee
	mp = 18736964
	mq = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = int32(int64(mq) | int64(int32(1)<<(uint(hC)%32)))
	hJ = *(*int32)(unsafe.Add(a, _consts[23]))
	ef = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = ef
	if ef != 0 {
		goto cV
	}
	mr = *(*int32)(unsafe.Add(a, uint32(hJ+32)))
	hK = *(*int32)(unsafe.Add(a, uint32(mr+228)))
	if hK != 0 {
		goto cW
	}
	ms = *(*int32)(unsafe.Add(a, uint32(hJ+36)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms+24)))
	hL = mt
cX:
	hM = hL
cY:
	hN = 16
	hO = hM + hN
	mu = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = mu | 4
	m.G0 = ee + hN
m:
	hP = 804
	hQ = e + hP
	mv = *(*int32)(unsafe.Add(a, uint32(hQ)))
	mw = *(*int32)(unsafe.Add(a, uint32(d+hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = mv + mw
	hR = 792
	hS = e + hR
	mx = *(*int32)(unsafe.Add(a, uint32(hS)))
	my = *(*int32)(unsafe.Add(a, uint32(d+hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = mx + my
	hT = 800
	hU = e + hT
	mz = *(*int32)(unsafe.Add(a, uint32(hU)))
	mA = *(*int32)(unsafe.Add(a, uint32(d+hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = mz + mA
	hV = 512
	hW = e + hV
	mB = *(*int32)(unsafe.Add(a, uint32(hW)))
	mC = *(*int32)(unsafe.Add(a, uint32(d+hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = mB + mC
	hX = e + 784
	mD = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = mD | 8
	hY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if hZ != 0 {
		goto cZ
	}
c0:
	if hY != 0 {
		goto c1
	}
c2:
	mG = 18724328
	m1 = *(*int64)(unsafe.Add(a, _consts[46]))
	m2 = int64(*(*uint32)(unsafe.Add(a, uint32(d+616))))
	*(*int64)(unsafe.Add(a, _consts[46])) = m1 + m2
	mH = 18724336
	m3 = *(*int64)(unsafe.Add(a, _consts[47]))
	m4 = int64(*(*uint32)(unsafe.Add(a, uint32(d+620))))
	*(*int64)(unsafe.Add(a, _consts[47])) = m3 + m4
	mI = 18724344
	m5 = *(*int64)(unsafe.Add(a, _consts[48]))
	m6 = int64(*(*uint32)(unsafe.Add(a, uint32(d+628))))
	*(*int64)(unsafe.Add(a, _consts[48])) = m5 + m6
	mJ = 18724352
	m7 = *(*int64)(unsafe.Add(a, _consts[49]))
	m8 = *(*int64)(unsafe.Add(a, uint32(d+720)))
	*(*int64)(unsafe.Add(a, _consts[49])) = m7 + m8
	mK = 18724360
	m9 = *(*int64)(unsafe.Add(a, _consts[50]))
	na = *(*int64)(unsafe.Add(a, uint32(d+744)))
	*(*int64)(unsafe.Add(a, _consts[50])) = m9 + na
	mL = *(*int32)(unsafe.Add(a, uint32(d+568)))
	m.StepsLeft = b - 1
	Fn9752(m, mL)
	a = m.M
	b = m.StepsLeft
	h1 = *(*int32)(unsafe.Add(a, uint32(d+480)))
	if h1 != 0 {
		goto c3
	}
c4:
	h3 = *(*int32)(unsafe.Add(a, uint32(d+484)))
	if h3 != 0 {
		goto c5
	}
c6:
	*(*int64)(unsafe.Add(a, uint32(d+496))) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(d+1328)))
	m.StepsLeft = b - 1
	Fn9752(m, mM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, d)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto c7
	}
c8:
	mP = *(*int32)(unsafe.Add(a, uint32(e+464)))
	*(*int32)(unsafe.Add(a, uint32(e+544))) = mP
	m.StepsLeft = b - 1
	Fn4452(m, e)
	a = m.M
	b = m.StepsLeft
	mQ = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(mQ)
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(bd)
	goto ag
cQ:
	d6 = d5
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d6+4)))
	if hr != 0 {
		d6 = hr
		goto c9
	}
	d7 = e + 552
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6+4))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if d9 == d8 {
		goto db
	}
	hs = d9
dc:
	*(*int32)(unsafe.Add(a, uint32(d7))) = hs
	if d8 != d9 {
		goto da
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(e+1332)))
	l8 = m.G0
	ea = l8 - 16
	m.G0 = ea
	l9 = 18736964
	ma = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = int32(int64(ma) | int64(int32(1)<<(uint(l7)%32)))
	ht = *(*int32)(unsafe.Add(a, _consts[23]))
	eb = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = eb
	if eb != 0 {
		goto dd
	}
	mb = *(*int32)(unsafe.Add(a, uint32(ht+32)))
	hu = *(*int32)(unsafe.Add(a, uint32(mb+228)))
	if hu != 0 {
		goto de
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ht+36)))
	md = *(*int32)(unsafe.Add(a, uint32(mc+24)))
	hv = md
df:
	hw = hv
dg:
	hx = 16
	hy = hw + hx
	me = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = me | 4
	m.G0 = ea + hx
	goto cR
db:
	hs = d5
	goto dc
dd:
	hw = eb
	goto dg
de:
	hv = hu
	goto df
cS:
	*(*int32)(unsafe.Add(a, uint32(hz))) = 0
	mf = *(*int32)(unsafe.Add(a, _consts[52]))
	bi = mf
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = bi
	mg = *(*int32)(unsafe.Add(a, _consts[53]))
	hA = mg + 120
	bj = *(*int32)(unsafe.Add(a, uint32(hA)))
	if bj == bi {
		goto di
	}
	hB = bj
dj:
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	if bi != bj {
		bi = bj
		goto dh
	}
	goto cT
di:
	hB = ec
	goto dj
cU:
	mj = *(*int32)(unsafe.Add(a, _consts[23]))
	mk = *(*int32)(unsafe.Add(a, uint32(mj+32)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	ed = *(*int32)(unsafe.Add(a, uint32(ml+20)))
	hD = ed + 244
	mm = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = int32(int64(mm) | int64(int32(1)<<(uint(hC)%32)))
	hE = *(*int32)(unsafe.Add(a, uint32(ed+228)))
	if hE == 0 {
		goto dk
	}
	hH = hE
dl:
	hI = hH + 16
	mn = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = mn | 4
n:
	goto m
dk:
	hF = *(*int32)(unsafe.Add(a, uint32(ed+232)))
	if hF == 0 {
		goto n
	}
	hG = *(*int32)(unsafe.Add(a, uint32(hF+24)))
	if hG == 0 {
		goto n
	}
	hH = hG
	goto dl
cV:
	hM = ef
	goto cY
cW:
	hL = hK
	goto cX
cZ:
	mE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = mE + hZ
	goto c0
c1:
	h0 = e + 4
	mF = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = mF + hY
	goto c2
c3:
	eg = h1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(eg+2000)))
	m.StepsLeft = b - 1
	Fn9752(m, eg)
	a = m.M
	b = m.StepsLeft
	if h2 != 0 {
		eg = h2
		goto dm
	}
	goto c4
c5:
	eh = h3
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(eh+2000)))
	m.StepsLeft = b - 1
	Fn9752(m, eh)
	a = m.M
	b = m.StepsLeft
	if h4 != 0 {
		eh = h4
		goto dn
	}
	goto c6
c7:
	h5 = e + 16
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(h5))))
	mO = mN & 65527
	*(*uint16)(unsafe.Add(a, uint32(h5))) = uint16(mO)
	goto c8
}
func Fn5953(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ka, kb, kc, kd, ke, dQ, kf, kg, kh, u, C, fy, ki, kj, kk int32
	var kl, km, kn, ko, F, kp, kq, fz, dR, au, kr, fA, fB, fC, ks, fD int32
	var kt, ku, fE, fF, kv, kw, kx, ky, kz, kA, kB, kC, H, kD, kE, kF int32
	var kG, kH, kI, kJ, kK, fG, fH, c, w, fI, z, s, fJ, kL, kM, kN int32
	var kO, kP, kQ, kR, h, kS, kT, fK, fL, fM, fN, fO, aP, v, e, kU int32
	var kV, fP, kW, fQ, kX, fR, dS, kY, fS, kZ, k0, fT, k1, bU, k2, fU int32
	var k3, dT, dU, fV, fW, fX, k4, fY, fZ, dV, k5, k6, bV, k7, f0, k8 int32
	var k9, dW, f1, la, lb, bW, lc, ld, le, dX, f2, dY, lf, lg, dZ, f3 int32
	var f4, lh, li, f5, f6, f7, av, d0, d, lj, f8, d1, lk, ll, d2, d3 int32
	var f9, ga, lm, ln, lo, lp, d4, gb, gc, lq, lr, gd, ge, bg, ls, lt int32
	var bh, d5, lu, bX, lv, lw, lx, I, ly, bY, lz, d6, d7, lA, lB, lC int32
	var lD, gf, J, d8, lE, gg, lF, d9, ea, lG, lH, bZ, b0, lI, gh, aQ int32
	var b1, lJ, gi, aR, gj, gk, lK, gl, lL, gm, aw, lM, eb, b2, ec, ed int32
	var lN, lO, aS, ac, K, lP, lQ, lR, lS, ee, lT, gn, ef, lU, eg, lV int32
	var lW, lX, lY, lZ, gp, l2, l3, gq, gr, l4, l5, l6, l7, l8, l9, ma int32
	var gs, mb, mc, gt, md, b3, b4, me, mf, gu, b5, mg, gv, mh, mi, gw int32
	var eh, mj, mk, ml, mm, mn, mo, mp, gx, mq, mr, ms, gy, mt, L, mu int32
	var mv, mw, mx, gz, aT, b6, my, b7, mz, mA, b8, bi, bj, mB, mC, mD int32
	var b9, mE, gA, mF, gB, gC, aU, ca, cb, cc, mG, gD, gE, gF, gG, bk int32
	var ad, N, cd, mH, mI, ce, mJ, cf, mK, cg, mL, mM, mN, mO, mP, ei int32
	var mQ, mR, mS, ax, ej, ek, mT, mU, mV, mW, mX, mY, mZ, el, m0, gH int32
	var m1, m2, ay, m3, em, m4, en, gI, gJ, gK, gL, gM, gN, gO, gP, ch int32
	var gQ, m5, eo, m6, m7, gR, m8, m9, gS, gT, gU, gV, na, nb, nc, nd int32
	var ne, nf, ep, ng, nh, ni, gW, nj, bl, nk, nl, eq, nm, gX, er, nn int32
	var es, no, np, nq, nr, ns, gY, nt, nu, gZ, g0, nv, nw, nx, ny, nz int32
	var nA, nB, g1, nC, nD, g2, nE, ci, cj, nF, nG, g3, ck, nH, g4, nI int32
	var nJ, g5, et, nK, nL, nM, nN, nO, nP, nQ, g6, nR, nS, nT, g7, nU int32
	var O, nV, nW, nX, nY, g8, aV, cl, nZ, cm, n0, n1, cn, bm, bn, n2 int32
	var n3, n4, co, n5, g9, n6, ha, hb, aW, cp, cq, cr, n7, hc, hd, he int32
	var hf, eu, cs, ct, cu, n8, n9, cv, cw, oa, ob, hg, cx, bo, aX, oc int32
	var od, ev, oe, hh, ew, of, ex, og, oh, oi, oj, ok, hi, ol, om, hj int32
	var hk, on, oo, op, oq, or, os, ot, hl, ou, ov, hm, ow, cy, cz, ox int32
	var oy, hn, cA, oz, ho, oA, oB, hp, ey, oC, oD, oE, oF, oG, oH, oI int32
	var hq, oJ, oK, oL, hr, oM, P, oN, oO, oP, oQ, hs, aY, cB, oR, cC int32
	var oS, oT, cD, bp, bq, oU, oV, oW, cE, oX, ht, oY, hu, hv, aZ, cF int32
	var cG, cH, oZ, hw, hx, hy, hz, a0, az, Q, cI, o0, o1, cJ, o2, o3 int32
	var cK, o4, ez, hA, eA, o5, eB, o6, o7, o8, o9, pa, hB, pb, pc, hC int32
	var hD, pd, pe, pf, pg, ph, pi, pj, hE, pk, pl, hF, pm, cL, cM, pn int32
	var po, hG, cN, pp, hH, pq, pr, hI, eC, ps, pt, pu, pv, pw, px, py int32
	var hJ, pz, pA, pB, hK, pC, R, pD, pE, hL, pF, hM, a1, cO, pG, eD int32
	var pH, cP, br, bs, pI, pJ, pK, cQ, pL, hN, pM, hO, hP, a2, cR, cS int32
	var cT, hQ, pN, hR, bt, bu, bv, bw, cU, pO, pP, cV, pQ, pR, pS, eE int32
	var pT, eF, eG, cW, eH, eI, pU, pV, eJ, S, eK, T, E, pW, cX, hS int32
	var bx, eL, pX, hT, eM, pY, eN, pZ, p0, p1, p2, p3, hU, p4, p5, hV int32
	var hW, p6, p7, p8, p9, qa, qb, qc, hX, qd, qe, hY, qf, cY, cZ, qg int32
	var qh, hZ, c0, qi, h0, qj, qk, h1, eO, ql, qm, qn, qo, qp, qq, qr int32
	var h2, qs, qt, qu, h3, qv, ae, qw, qx, qy, h4, qz, c1, a3, qA, eP int32
	var qB, c2, by, bz, qC, qD, qE, c3, qF, qG, h5, c4, c5, a4, c6, h6 int32
	var qH, h7, af, ag, ah, ai, c7, qI, bA, h8, qJ, h9, qK, ia, qL, qM int32
	var bB, c8, qN, qO, aj, ak, al, am, an, ao, ap, qP, eQ, eR, c9, ib int32
	var eS, eT, eU, qQ, qR, da, qS, qT, qU, bC, bD, bE, bF, bG, bH, bI int32
	var qV, qW, eV, qX, qY, qZ, i, j, k, l, n, o, p, q, q0, q1 int32
	var q2, q3, q4, q5, U, q6, q7, q8, ic, q9, ra, rb, rc, rd, re, rf int32
	var rg, db, rh, ri, rj, rk, rl, dc, rm, rn, ro, rp, id, bJ, t, ie int32
	var rq, rr, rs, rt, ru, rv, rw, ig, rx, ry, eW, eX, ih, eY, ii, rz int32
	var dd, rA, de, rB, rC, ij, rD, rE, rF, rG, ik, rH, il, rI, eZ, e0 int32
	var rJ, im, rK, df, V, in, dg, a5, dh, rL, rM, rN, io, ip, iq, ir int32
	var rO, e1, is, it, iu, rP, iv, rQ, iw, rR, bK, ix, di, rS, iy, e2 int32
	var iz, iA, iB, iC, iD, iE, rT, iF, rU, iG, rV, bL, iH, dj, rW, iI int32
	var iJ, aA, iK, iL, iM, iN, rX, rY, iO, rZ, iP, e3, iQ, iR, iS, iT int32
	var r0, iU, r1, iV, r2, e4, r3, iW, iX, r4, iY, r5, iZ, r6, bM, r7 int32
	var i0, i1, r8, e5, e6, r9, i2, sa, sb, sc, sd, se, aB, sf, sg, sh int32
	var si, sj, sk, sl, A, i3, i4, aq, x, aC, a6, sm, sn, so, sp, sq int32
	var sr, ss, ar, st, su, i5, aD, y, sv, sw, sx, sy, i6, sz, dk, dl int32
	var sA, dm, sB, i7, bN, sC, sD, sE, sF, sG, dn, sH, sI, sJ, sK, do int32
	var i8, i9, ja, sL, sM, sN, sO, sP, sQ, sR, jb, sS, sT, e7, jc, jd int32
	var je, jf, jg, sU, dp, sV, jh, dq, ji, dr, sW, jj, sX, jk, jl, jm int32
	var jn, jo, sY, e8, e9, sZ, jp, s0, s1, s2, s3, s4, s5, s6, s7, ds int32
	var s8, s9, ta, tb, tc, td, jq, jr, G, te, tf, dt, aE, tg, th, js int32
	var ti, du, tj, jt, tk, dv, dw, tl, fa, tm, tn, to, tp, tq, fb, tr int32
	var ts, tt, as, ju, jv, tu, tv, tw, tx, ty, tz, tA, fc, tB, jw, tC int32
	var jx, tD, dx, a7, tE, jy, tF, tG, W, tH, tI, tJ, jz, fd, tK, jA int32
	var tL, tM, jB, jC, jD, jE, tN, tO, tP, tQ, tR, tS, fe, tT, tU, tV int32
	var ff, tW, D, tX, tY, tZ, X, t0, t1, t2, jF, a8, t3, t4, t5, t6 int32
	var t7, bO, t8, t9, ua, ub, uc, ud, dy, ue, uf, fg, ug, jG, uh, a9 int32
	var ba, bb, bc, bd, ui, Y, jH, jI, jJ, jK, uj, uk, fh, jL, ul, jM int32
	var jN, um, jO, g, un, uo, up, aF, aG, aH, aI, aJ, aK, uq, ur, us int32
	var ut, uu, uv, aL, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, dz int32
	var uH, uI, uJ, uK, uL, uM, uN, bP, uO, dA, uP, uQ, uR, uS, uT, dB int32
	var uU, uV, uW, uX, aM, jP, jQ, jR, uY, uZ, u0, u1, u2, u3, u4, jS int32
	var u5, u6, fi, jT, bQ, u7, u8, fj, dC, fk, fl, u9, jU, va, vb, dD int32
	var vc, jV, vd, ve, fm, vf, vg, vh, vi, vj, vk, dE, vl, vm, vn, jW int32
	var vo, fn, vp, dF, vq, vr, vs, jX, dG, vt, vu, dH, vv, dI, vw, vx int32
	var vy, vz, vA, dJ, vB, vC, vD, vE, aN, jY, jZ, j0, vF, vG, vH, vI int32
	var vJ, vK, vL, j1, vM, vN, fo, j2, bR, vO, vP, fp, dK, fq, fr, vQ int32
	var j3, vR, vS, dL, vT, j4, vU, vV, fs, vW, vX, vY, vZ, v0, v1, dM int32
	var v2, v3, v4, j5, v5, ft, v6, v7, v8, v9, Z, aa, ab, wa, wb, wc int32
	var wd, we, wf, fu, wg, wh, wi int32
	var wj, be, bf, bS, j6, dN, aO, wk, dO, f, j7, at, fv, bT, r, wl int64
	var fw, j8, wm, fx, j9, dP int64
	_ = t9
	B = 0
	ka = m.G1
	if ka == 2 {
		goto as
	}
	u = l0
	C = l1
	fy = B
at:
	ki = m.G1
	if ki == 2 {
		goto au
	}
	F = B
av:
	kp = m.G1
	if kp == 0 {
		goto aw
	}
	dR = B
	au = fy
ax:
	kr = m.G1
	if kr == 0 {
		goto ay
	}
	fD = dR
az:
	kt = m.G1
	if kt == 0 {
		goto aA
	}
aB:
	ku = m.G1
	fE = 0
	if base.B2i32(ku == fE)|base.B2i32(F == fE) != 0 {
		goto aC
	}
aD:
	kw = m.G1
	if kw == 0 {
		goto aE
	}
aF:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(F == 1) != 0 {
		goto aG
	}
aH:
	ra = m.G1
	if ra == 0 {
		goto l
	}
aI:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(F == 2) != 0 {
		goto aJ
	}
aK:
	rd = m.G1
	if rd == 0 {
		goto l
	}
aL:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(F == 3) != 0 {
		goto aM
	}
l:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(F == 4) != 0 {
		goto aN
	}
aO:
	uL = m.G1
	if uL == 0 {
		goto aP
	}
m:
	uM = m.G1
	if uM == 0 {
		goto aQ
	}
	bP = C
aR:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(F == 5) != 0 {
		goto aS
	}
	fn = u
aT:
	vp = m.G1
	if vp == 0 {
		goto aU
	}
	dF = fn
aV:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(F == 6) != 0 {
		goto aW
	}
aX:
	vs = m.G1
	if vs == 0 {
		goto aY
	}
	jX = dF
	dG = bP
aZ:
	vt = m.G1
	if vt == 0 {
		goto a0
	}
	dH = jX
a1:
	vv = m.G1
	if base.B2i32(vv == 0)|base.B2i32(F == 7) != 0 {
		goto a2
	}
	ft = dG
a3:
	v6 = m.G1
	if v6 == 0 {
		goto a4
	}
a5:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(F == 8) != 0 {
		goto a6
	}
a7:
	v9 = m.G1
	if v9 == 0 {
		goto a8
	}
	m.StepsLeft = b
	return
as:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 12
	ke = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = *(*int32)(unsafe.Add(a, uint32(dQ)))
	kg = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	u = kf
	C = kg
	fy = kh
	goto at
c:
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = ab
	wc = m.G2
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = we + 4
	wf = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = Z
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = au
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi + 12
	m.StepsLeft = b
	return
au:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	F = ko
	goto av
aw:
	kq = m.G0
	fz = kq - 32
	m.G0 = fz
	dR = base.B2i32(u == 0)
	au = fz
	goto ax
ay:
	if dR != 0 {
		goto m
	}
	if u&3 != 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	if fA&2048 != 0 {
		goto m
	}
	fB = 31
	fC = fA & fB
	ks = *(*int32)(unsafe.Add(a, uint32(C)))
	if fC != ks&fB {
		jX = u
		dG = C
		goto aZ
	}
	fD = fC - 1
	goto az
aA:
	switch fD {
	case 0:
		goto aI
	case 1, 2:
		goto aF
	default:
		goto aL
	case 25:
	}
	goto aB
aC:
	fF = 0
	m.StepsLeft = b - 1
	Fn3907(m, 16881168, fF)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		Z = u
		aa = C
		ab = fF
		goto c
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ky = m.G1
	if ky == 2 {
		goto a9
	}
	fG = B
	fH = B
	c = C
	w = u
	fI = B
	z = B
	s = B
	fJ = B
	be = 0
ba:
	kL = m.G1
	if kL == 2 {
		goto bb
	}
	h = B
bc:
	kS = m.G1
	if kS == 0 {
		goto bd
	}
	fO = fG
	aP = fH
	v = fI
	e = fJ
be:
	kU = m.G1
	if kU == 0 {
		goto bf
	}
	dS = fO
bg:
	kY = m.G1
	fS = 0
	if base.B2i32(kY == fS)|base.B2i32(h == fS) != 0 {
		goto bh
	}
	fT = dS
bi:
	k1 = m.G1
	if k1 == 0 {
		goto bj
	}
	dV = fT
bk:
	k5 = m.G1
	if k5 == 0 {
		goto bl
	}
	bV = w
bm:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(h == 1) != 0 {
		goto bn
	}
bo:
	k9 = m.G1
	if k9 == 0 {
		goto bp
	}
	dW = dV
	f1 = bV
bq:
	la = m.G1
	if la == 0 {
		goto br
	}
	bW = f1
bs:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(h == 2) != 0 {
		goto bt
	}
bu:
	le = m.G1
	if le == 0 {
		goto bv
	}
	dX = dW
	f2 = aP
	dY = bW
	bS = be
bw:
	lf = m.G1
	if lf == 0 {
		goto bx
	}
	f7 = f2
by:
	av = dX
	d0 = f7
	d = dY
	dN = bS
x:
	lj = m.G1
	if lj == 0 {
		goto bz
	}
	bh = av
	d5 = d0
	f = dN
bA:
	lu = m.G1
	if lu == 0 {
		goto bB
	}
	bX = d5
bC:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(h == 3) != 0 {
		goto bD
	}
	I = bh
bE:
	ly = m.G1
	if ly == 0 {
		goto bF
	}
	bY = bX
bG:
	lz = m.G1
	if lz == 0 {
		goto bH
	}
	d7 = bY
bI:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(h == 4) != 0 {
		goto bJ
	}
bK:
	lC = m.G1
	if lC == 0 {
		goto bL
	}
	gf = I
bM:
	J = gf
	d8 = d7
y:
	lE = m.G1
	if lE == 0 {
		goto bN
	}
	ea = d8
bO:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(h == 5) != 0 {
		goto bP
	}
bQ:
	bZ = J
	b0 = ea
n:
	lI = m.G1
	if lI == 0 {
		goto bR
	}
	aQ = bZ
	b1 = b0
bS:
	lJ = m.G1
	if lJ == 0 {
		goto bT
	}
	b2 = aQ
	ec = b1
	ed = z
bU:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(h == 6) != 0 {
		goto bV
	}
bW:
	aS = b2
	ac = ec
	K = ed
g:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(h == 7) != 0 {
		goto bX
	}
bY:
	lR = m.G1
	if lR == 0 {
		goto bZ
	}
	ee = aS
b0:
	lT = m.G1
	if lT == 0 {
		goto b1
	}
	ef = ee
b2:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(h == 8) != 0 {
		goto b3
	}
	L = ac
b4:
	mu = m.G1
	if mu == 0 {
		goto b5
	}
	aT = ef
	b6 = K
b6:
	my = m.G1
	if my == 0 {
		goto b7
	}
	b8 = L
	bi = b6
	bj = s
b8:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(h == 9) != 0 {
		goto b9
	}
	b9 = b8
ca:
	mE = m.G1
	if mE == 0 {
		goto cb
	}
	gB = aT
	gC = b9
cc:
	aU = gB
	ca = gC
	cb = bi
	cc = bj
o:
	mG = m.G1
	if mG != 0 {
		goto cd
	}
	gD = c + 16
	if aU != 0 {
		goto ce
	}
	gE = gD
cf:
	gF = gD
	gG = gE
cg:
	bk = gF
	ad = cb
	N = cc
	cd = gG
z:
	mH = m.G1
	if mH == 0 {
		goto ch
	}
	ce = cd
ci:
	mJ = m.G1
	if mJ == 0 {
		goto cj
	}
	cf = ce
ck:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(h == 10) != 0 {
		goto cl
	}
	bl = bk
cm:
	nk = m.G1
	if nk == 0 {
		goto cn
	}
	eq = cf
co:
	nm = m.G1
	if nm == 0 {
		goto cp
	}
	er = eq
cq:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(h == 11) != 0 {
		goto cr
	}
	O = bl
cs:
	nV = m.G1
	if nV == 0 {
		goto ct
	}
	aV = er
	cl = ad
cu:
	nZ = m.G1
	if nZ == 0 {
		goto cv
	}
	cn = O
	bm = cl
	bn = N
cw:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(h == 12) != 0 {
		goto cx
	}
	co = cn
cy:
	n5 = m.G1
	if n5 == 0 {
		goto cz
	}
	ha = aV
	hb = co
cA:
	aW = ha
	cp = hb
	cq = bm
	cr = bn
p:
	n7 = m.G1
	if n7 != 0 {
		goto cB
	}
	hc = c + 16
	if aW != 0 {
		goto cC
	}
	hd = hc
cD:
	he = hc
	hf = hd
cE:
	eu = he
	cs = cq
	ct = cr
	cu = hf
A:
	n8 = m.G1
	if n8 == 0 {
		goto cF
	}
	cv = cu
	cw = eu
cG:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(h == 13) != 0 {
		goto cH
	}
cI:
	hg = cv
	cx = cw
	bo = cs
	aX = ct
cJ:
	oc = m.G1
	if oc == 0 {
		goto cK
	}
	ev = hg
cL:
	oe = m.G1
	if oe == 0 {
		goto cM
	}
	ew = ev
cN:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(h == 14) != 0 {
		goto cO
	}
	P = cx
cP:
	oN = m.G1
	if oN == 0 {
		goto cQ
	}
	aY = ew
	cB = bo
cR:
	oR = m.G1
	if oR == 0 {
		goto cS
	}
	cD = P
	bp = cB
	bq = aX
cT:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(h == 15) != 0 {
		goto cU
	}
	cE = cD
cV:
	oX = m.G1
	if oX == 0 {
		goto cW
	}
	hu = aY
	hv = cE
cX:
	aZ = hu
	cF = hv
	cG = bp
	cH = bq
q:
	oZ = m.G1
	if oZ != 0 {
		goto cY
	}
	hw = c + 16
	if aZ != 0 {
		goto cZ
	}
	hx = hw
c0:
	hy = hw
	hz = hx
c1:
	a0 = hy
	az = cG
	Q = cH
	cI = hz
B:
	o0 = m.G1
	if o0 == 0 {
		goto c2
	}
	cJ = cI
c3:
	o2 = m.G1
	if o2 == 0 {
		goto c4
	}
	cK = cJ
c5:
	o4 = m.G1
	if o4 == 0 {
		goto c6
	}
	eA = cK
c7:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(h == 16) != 0 {
		goto c8
	}
	R = a0
c9:
	pD = m.G1
	if pD == 0 {
		goto da
	}
	a1 = eA
	cO = az
db:
	pG = m.G1
	if pG == 0 {
		goto dc
	}
	cP = R
	br = cO
	bs = Q
dd:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(h == 17) != 0 {
		goto de
	}
	cQ = cP
df:
	pL = m.G1
	if pL == 0 {
		goto dg
	}
	hO = a1
	hP = cQ
dh:
	a2 = hO
	cR = hP
	cS = br
	cT = bs
r:
	if a2 != 0 {
		goto di
	}
	hQ = c + 16
dj:
	pN = m.G1
	if pN != 0 {
		goto dk
	}
	hR = hQ
dl:
	bt = a2
	bu = cR
	bv = cS
	bw = cT
	cU = hR
C:
	pO = m.G1
	if pO == 0 {
		goto dm
	}
	cV = cU
dn:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(h == 18) != 0 {
		goto do
	}
	eE = cV
dp:
	pT = m.G1
	if pT == 0 {
		eJ = bt
		S = bu
		eK = eE
		T = bv
		E = bw
		goto dq
	}
	eF = bt
	eG = bu
	cW = eE
	eH = bv
	eI = bw
dr:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(h == 19) != 0 {
		goto ds
	}
dt:
	eJ = eF
	S = eG
	eK = cW
	T = eH
	E = eI
dq:
	pW = m.G1
	if pW == 0 {
		goto du
	}
	bx = eJ
	eL = eK
dv:
	pX = m.G1
	if pX == 0 {
		goto dw
	}
	eM = eL
dx:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(h == 20) != 0 {
		goto dy
	}
	ae = e
dz:
	qw = m.G1
	if qw == 0 {
		goto dA
	}
	c1 = bx
	a3 = eM
dB:
	qA = m.G1
	if qA == 0 {
		goto dC
	}
	c2 = c1
	by = S
	bz = T
dD:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(h == 21) != 0 {
		goto dE
	}
	c3 = c2
dF:
	qF = m.G1
	if qF == 0 {
		goto dG
	}
	h5 = a3
dH:
	c4 = c3
	c5 = by
	a4 = h5
	c6 = bz
s:
	if a4 != 0 {
		goto dI
	}
	h6 = d + 16
dJ:
	qH = m.G1
	if qH != 0 {
		goto dK
	}
	h7 = h6
dL:
	af = c4
	ag = c5
	ah = c6
	ai = ae
	c7 = h7
D:
	qI = m.G1
	if qI == 0 {
		goto dM
	}
	c8 = c7
dN:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(h == 22) != 0 {
		goto dO
	}
dP:
	aj = af
	ak = ag
	al = c8
	am = d
	an = ah
	ao = E
	ap = ai
	at = f
d:
	qP = m.G1
	if qP == 0 {
		goto dQ
	}
	eQ = aj
	eR = ak
	c9 = al
	ib = am
	eS = an
	eT = ao
	eU = ap
	fv = at
dR:
	qQ = m.G1
	if qQ == 0 {
		goto dS
	}
	da = ib
dT:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(h == 23) != 0 {
		goto dU
	}
dV:
	qU = m.G1
	if qU == 0 {
		goto dW
	}
	bC = eQ
	bD = eR
	bE = c9
	bF = da
	bG = eS
	bH = eT
	bI = eU
	bT = fv
h:
	qV = m.G1
	if qV == 0 {
		goto dX
	}
	eV = bF
dY:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(h == 24) != 0 {
		goto dZ
	}
d0:
	qZ = m.G1
	if qZ == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 40
	kC = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(H)))
	kE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(H)+16))
	kG = *(*int32)(unsafe.Add(a, uint32(H)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(H)+24))
	kI = *(*int32)(unsafe.Add(a, uint32(H)+28))
	wj = *(*int64)(unsafe.Add(a, uint32(H)+32))
	kJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fG = kE
	fH = kK
	c = kJ
	w = kD
	fI = kG
	z = kF
	s = kI
	fJ = kH
	be = wj
	goto ba
E:
	ic = 1
	q9 = m.G1
	if q9 == ic {
		Z = u
		aa = C
		ab = ic
		goto c
	}
	goto aH
b:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = r
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 40
	goto E
bb:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	h = kR
	goto bc
bd:
	kT = m.G0
	fK = kT - 16
	m.G0 = fK
	fL = 0
	fM = base.B2i32(w == fL)
	fN = base.B2i32(w&3 != fL)
	fO = fM
	aP = fN
	v = fK
	e = fM | fN
	goto be
bf:
	if e != 0 {
		goto F
	}
	kV = *(*int32)(unsafe.Add(a, uint32(w)))
	if kV&31 != 2 {
		goto F
	}
	fP = *(*int32)(unsafe.Add(a, _consts[54]))
	kW = base.B2i32(fP == c)
	if fP == c {
		dV = kW
		goto bk
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	kX = base.B2i32(fQ&8223 == 8194)
	if fQ&8223 == 8194 {
		dW = kX
		f1 = w
		goto bq
	}
F:
	fR = base.B2i32(c == w)
	if c == w {
		aj = fR
		ak = aP
		al = c
		am = w
		an = z
		ao = s
		ap = e
		at = be
		goto d
	}
	dS = fR
	goto bg
bh:
	m.StepsLeft = b - 1
	kZ = Fn5961(m, w, c)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		i = dS
		j = aP
		k = c
		l = w
		n = z
		o = s
		p = e
		r = be
		q = 0
		goto b
	}
	fT = kZ
	goto bi
bj:
	bU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bf = *(*int64)(unsafe.Add(a, uint32(c+80)))
	k2 = base.B2i32(bf != 0)
	if bf != 0 {
		dX = bU
		f2 = k2
		dY = w
		bS = bf
		goto bw
	}
	fU = *(*int32)(unsafe.Add(a, _consts[24]))
	if fU != 0 {
		av = bU
		d0 = fU
		d = w
		dN = bf
		goto x
	}
	k3 = m.G0
	dT = 16
	dU = k3 - dT
	m.G0 = dU
	fV = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(fV+28)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW+12)))
	k4 = *(*int32)(unsafe.Add(a, uint32(fW+dT)))
	fY = *(*int32)(unsafe.Add(a, uint32(k4+32)))
	m.G0 = dU + dT
	fZ = base.B2i32(base.B2i32(fY == fX) == 0)
	if base.B2i32(fY == fX) == 0 {
		bC = bU
		bD = fZ
		bE = c
		bF = w
		bG = z
		bH = s
		bI = e
		bT = bf
		goto h
	}
	av = bU
	d0 = fZ
	d = w
	dN = bf
	goto x
bl:
	k6 = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = k6
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3887(m, bV, 16802977, 0)
	a = m.M
	b = m.StepsLeft
	f0 = 1
	k8 = m.G1
	if k8 == f0 {
		i = dV
		j = aP
		k = c
		l = bV
		n = z
		o = s
		p = e
		r = be
		q = f0
		goto b
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	lb = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = lb
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3887(m, bW, 16803201, 0)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		i = dW
		j = aP
		k = c
		l = bW
		n = z
		o = s
		p = e
		r = be
		q = 2
		goto b
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	lg = m.G0
	dZ = lg - 16
	m.G0 = dZ
	f3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if f3 != 0 {
		goto d2
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = f4
	lh = *(*int32)(unsafe.Add(a, uint32(f4+28)))
	li = *(*int32)(unsafe.Add(a, uint32(lh+12)))
	f5 = li
d3:
	j6 = *(*int64)(unsafe.Add(a, uint32(f5+8)))
	m.G0 = dZ + 16
	f6 = base.B2i32(base.B2i32(bS == j6) == 0)
	if base.B2i32(bS == j6) == 0 {
		bC = dX
		bD = f6
		bE = c
		bF = dY
		bG = z
		bH = s
		bI = e
		bT = bS
		goto h
	}
	f7 = f6
	goto by
d2:
	f5 = f3
	goto d3
bz:
	f8 = *(*int32)(unsafe.Add(a, uint32(av)))
	d1 = base.B2i32(f8&8223 != 8194)
	if f8&8223 != 8194 {
		dO = dN
		goto t
	}
	aO = *(*int64)(unsafe.Add(a, uint32(av+80)))
	if aO == 0 {
		goto d4
	}
	lp = m.G0
	d4 = lp - 16
	m.G0 = d4
	gb = *(*int32)(unsafe.Add(a, _consts[24]))
	if gb != 0 {
		goto d5
	}
	gc = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = gc
	lq = *(*int32)(unsafe.Add(a, uint32(gc+28)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq+12)))
	gd = lr
d6:
	wk = *(*int64)(unsafe.Add(a, uint32(gd+8)))
	m.G0 = d4 + 16
	if base.B2i32(aO == wk) == 0 {
		bC = av
		bD = d1
		bE = c
		bF = d
		bG = z
		bH = s
		bI = e
		bT = aO
		goto h
	}
	dO = aO
t:
	if e == 0 {
		goto d7
	}
	switch d {
	case 0:
		bg = 18728596
		goto i
	default:
	case 2:
		goto d8
	case 6:
		goto d9
	}
	if d&1 != 0 {
		goto ea
	}
	ge = 18730076
eb:
	bg = ge
i:
	ls = *(*int32)(unsafe.Add(a, uint32(bg)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	bh = base.B2i32(lt&8223 == 8194)
	d5 = d1
	f = dO
	goto bA
d4:
	lk = *(*int32)(unsafe.Add(a, _consts[24]))
	if lk != 0 {
		dO = aO
		goto t
	}
	ll = m.G0
	d2 = 16
	d3 = ll - d2
	m.G0 = d3
	f9 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(f9+28)))
	lm = *(*int32)(unsafe.Add(a, uint32(ga+12)))
	ln = *(*int32)(unsafe.Add(a, uint32(ga+d2)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln+32)))
	m.G0 = d3 + d2
	if lo == lm {
		dO = aO
		goto t
	}
	bC = av
	bD = d1
	bE = c
	bF = d
	bG = z
	bH = s
	bI = e
	bT = aO
	goto h
d5:
	gd = gb
	goto d6
d7:
	bg = d + 4
	goto i
d9:
	bg = 18728592
	goto i
d8:
	bg = 18728588
	goto i
ea:
	ge = 18728524
	goto eb
bB:
	if bh != 0 {
		bZ = bh
		b0 = d5
		goto n
	}
	bX = d + 4
	goto bC
bD:
	m.StepsLeft = b - 1
	lw = Fn3304(m, c, 10)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		i = bh
		j = bX
		k = c
		l = d
		n = z
		o = s
		p = e
		r = f
		q = 3
		goto b
	}
	I = lw
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(bX))) = I
	bY = base.B2i32(I == 0)
	goto bG
bH:
	if bY != 0 {
		J = I
		d8 = bY
		goto y
	}
	d6 = I & 3
	if d6 != 0 {
		J = I
		d8 = d6
		goto y
	}
	d7 = d6
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4361(m, d, I)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		i = I
		j = d7
		k = c
		l = d
		n = z
		o = s
		p = e
		r = f
		q = 4
		goto b
	}
	goto bK
bL:
	lD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gf = lD
	goto bM
bN:
	gg = *(*int32)(unsafe.Add(a, uint32(J)))
	lF = base.B2i32(gg&8223 != 8194)
	if gg&8223 != 8194 {
		bZ = J
		b0 = lF
		goto n
	}
	d9 = J + 68
	*(*int32)(unsafe.Add(a, uint32(d9))) = d
	if e != 0 {
		bZ = J
		b0 = d9
		goto n
	}
	ea = d9
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn4361(m, J, d)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		i = J
		j = ea
		k = c
		l = d
		n = z
		o = s
		p = e
		r = f
		q = 5
		goto b
	}
	goto bQ
bR:
	gh = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = gh
	b1 = base.B2i32(gh&31 != 2)
	goto bS
bT:
	if b1 != 0 {
		aS = aQ
		ac = b1
		K = z
		goto g
	}
	gi = 68
	aR = *(*int32)(unsafe.Add(a, uint32(c+gi)))
	*(*int32)(unsafe.Add(a, uint32(d+gi))) = aR
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	gk = base.B2i32(gj&32 == 0)
	if gj&32 == 0 {
		aS = aQ
		ac = gk
		K = aR
		goto g
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if lK&32 == 0 {
		eQ = aQ
		eR = gk
		c9 = c
		ib = d
		eS = aR
		eT = s
		eU = e
		fv = f
		goto dR
	}
	if aQ&65536 != 0 {
		goto ec
	}
	gl = 96
ed:
	lL = *(*int32)(unsafe.Add(a, uint32(c)))
	if lL&65536 != 0 {
		goto ee
	}
	gm = 96
ef:
	aw = *(*int32)(unsafe.Add(a, uint32(gm+c)))
	*(*int32)(unsafe.Add(a, uint32(gl+d))) = aw
	lM = base.B2i32(aw == 0)
	if aw == 0 {
		aS = aw
		ac = lM
		K = aR
		goto g
	}
	eb = aw & 3
	if eb != 0 {
		aS = aw
		ac = eb
		K = aR
		goto g
	}
	b2 = aw
	ec = eb
	ed = aR
	goto bU
ec:
	gl = 104
	goto ed
ee:
	gm = 104
	goto ef
bV:
	m.StepsLeft = b - 1
	Fn4361(m, d, b2)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		i = b2
		j = ec
		k = c
		l = d
		n = ed
		o = s
		p = e
		r = f
		q = 6
		goto b
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn3305(m, d, c)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		i = aS
		j = ac
		k = c
		l = d
		n = K
		o = s
		p = e
		r = f
		q = 7
		goto b
	}
	goto bY
bZ:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ee = base.B2i32(lS&1 == 0)
	goto b0
b1:
	if ee == 0 {
		goto eg
	}
eh:
	bk = ac
	ad = K
	N = s
	cd = c + 16
	goto z
ei:
	ef = gn
	goto b2
eg:
	gn = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if gn != 0 {
		goto ei
	}
	goto eh
b3:
	eg = 0
	lV = m.G1
	if lV == 2 {
		goto ej
	}
	gq = eg
	gr = eg
ek:
	l4 = m.G1
	if l4 == 2 {
		goto el
	}
	gs = eg
em:
	mb = m.G1
	if mb == 0 {
		goto en
	}
	b3 = gq
	b4 = gr
eo:
	me = m.G1
	if me == 0 {
		goto ep
	}
	b5 = b3
eq:
	mg = m.G1
	gv = 0
	if base.B2i32(mg == gv)|base.B2i32(gs == gv) != 0 {
		goto er
	}
	gw = b5
es:
	eh = gw
G:
	mj = m.G1
	if mj == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mt = m.G1
	if mt == 1 {
		i = ef
		j = ac
		k = c
		l = d
		n = K
		o = s
		p = e
		r = f
		q = 8
		goto b
	}
	L = gy
	goto b4
ej:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 8
	lZ = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l2 = *(*int32)(unsafe.Add(a, uint32(gp)))
	l3 = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	gq = l2
	gr = l3
	goto ek
eu:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = 0
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = b5
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = b4
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 8
	gy = 0
	goto H
el:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 4
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	gs = ma
	goto em
en:
	mc = m.G0
	gt = mc - 16
	m.G0 = gt
	md = *(*int32)(unsafe.Add(a, _consts[55]))
	b3 = md
	b4 = gt
	goto eo
ep:
	if b3 == 0 {
		goto ev
	}
	mf = *(*int32)(unsafe.Add(a, _consts[56]))
	if mf == 0 {
		eh = b3
		goto G
	}
	gu = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = gu
	b5 = gu
	goto eq
ev:
	eh = 18712896
	goto G
er:
	m.StepsLeft = b - 1
	mh = Fn8755(m, b5)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		goto eu
	}
	gw = mh
	goto es
et:
	m.G0 = b4 + 16
	gy = eh
	goto H
b5:
	if L == 0 {
		goto I
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(L+72))))
	if mv != 0 {
		goto I
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(L+73))))
	if mw == 0 {
		bk = L
		ad = K
		N = s
		cd = c + 16
		goto z
	}
I:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	gz = 0
	aT = gz
	b6 = base.B2i32(mx&1 == gz)
	goto b6
b7:
	if b6 != 0 {
		aU = aT
		ca = L
		cb = b6
		cc = s
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	mz = base.B2i32(b7 == 0)
	if b7 == 0 {
		aU = aT
		ca = L
		cb = b7
		cc = mz
		goto o
	}
	mA = *(*int32)(unsafe.Add(a, uint32(L)))
	b8 = mA
	bi = b7
	bj = v + 12
	goto b8
b9:
	m.StepsLeft = b - 1
	mC = Fn7354(m, bi, b8, bj)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		i = aT
		j = b8
		k = c
		l = d
		n = bi
		o = bj
		p = e
		r = f
		q = 9
		goto b
	}
	b9 = mC
	goto ca
cb:
	gA = base.B2i32(b9 == 0)
	if b9 == 0 {
		aU = aT
		ca = gA
		cb = bi
		cc = bj
		goto o
	}
	mF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gB = mF
	gC = gA
	goto cc
cd:
	gF = ca
	gG = aU
	goto cg
ce:
	gE = aU
	goto cf
ch:
	mI = *(*int32)(unsafe.Add(a, uint32(cd+16)))
	ce = base.B2i32(mI == 0)
	goto ci
cj:
	if ce != 0 {
		hg = ce
		cx = bk
		bo = ad
		aX = N
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	cf = d + 32
	goto ck
cl:
	cg = 0
	mL = m.G1
	if mL == 2 {
		goto ew
	}
	ax = cg
	ej = cg
	ek = cg
ex:
	mT = m.G1
	if mT == 2 {
		goto ey
	}
	el = cg
ez:
	m0 = m.G1
	gH = 0
	if base.B2i32(m0 == gH)|base.B2i32(el == gH) != 0 {
		goto eA
	}
	ay = ek
eB:
	m3 = m.G1
	if m3 == 0 {
		goto eC
	}
	em = ej
eD:
	m4 = m.G1
	if m4 == 0 {
		goto eE
	}
	ch = ax
	gQ = em
eF:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(el == 1) != 0 {
		goto eG
	}
	gR = ch
eH:
	m8 = m.G1
	if m8 == 0 {
		goto eI
	}
J:
	m9 = m.G1
	if m9 == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	nj = m.G1
	if nj == 1 {
		i = cf
		j = bk
		k = c
		l = d
		n = ad
		o = N
		p = e
		r = f
		q = 10
		goto b
	}
	bl = gW
	goto cm
ew:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 12
	mP = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(ei)))
	mR = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	ax = mQ
	ej = mR
	ek = mS
	goto ex
L:
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = gV
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 4
	nf = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = gS
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = gU
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 12
	gW = 0
	goto K
ey:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	el = mZ
	goto ez
eA:
	m.StepsLeft = b - 1
	m1 = Fn4485(m, 16)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		gS = ax
		gT = ej
		gU = ek
		gV = 0
		goto L
	}
	ay = m1
	goto eB
eC:
	j7 = 0
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = j7
	*(*int64)(unsafe.Add(a, uint32(ay))) = j7
	em = base.B2i32(ax <= 0)
	goto eD
eE:
	if em != 0 {
		goto J
	}
	en = 2
	gI = 3
	gJ = int32(uint32(ax) >> (uint(gI) % 32))
	gK = gJ | int32(uint32(int32(uint32(ax)>>(uint(en)%32))|ax|gJ)>>(uint(en)%32))
	gL = 4
	gM = gK | int32(uint32(gK)>>(uint(gL)%32))
	gN = gM | int32(uint32(gM)>>8)
	gO = int32(uint32(gN) >> 16)
	gP = (gN|gO)<<(uint(en)%32) + gL
	*(*int32)(unsafe.Add(a, uint32(ay))) = gP
	ch = gP << (uint(gI) % 32)
	gQ = gO
	goto eF
eG:
	eo = 1
	m.StepsLeft = b - 1
	m6 = Fn4369(m, eo, ch)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == eo {
		gS = ch
		gT = gQ
		gU = ay
		gV = eo
		goto L
	}
	gR = m6
	goto eH
eI:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = gR
	goto J
eJ:
	gW = ay
	goto K
cn:
	*(*int32)(unsafe.Add(a, uint32(cf))) = bl
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eq = base.B2i32(nl&1 == 0)
	goto co
cp:
	if eq == 0 {
		goto eK
	}
eL:
	eu = bl
	cs = ad
	ct = N
	cu = c + 16
	goto A
eM:
	er = gX
	goto cq
eK:
	gX = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if gX != 0 {
		goto eM
	}
	goto eL
cr:
	es = 0
	no = m.G1
	if no == 2 {
		goto eN
	}
	gZ = es
	g0 = es
eO:
	nv = m.G1
	if nv == 2 {
		goto eP
	}
	g1 = es
eQ:
	nC = m.G1
	if nC == 0 {
		goto eR
	}
	ci = gZ
	cj = g0
eS:
	nF = m.G1
	if nF == 0 {
		goto eT
	}
	ck = ci
eU:
	nH = m.G1
	g4 = 0
	if base.B2i32(nH == g4)|base.B2i32(g1 == g4) != 0 {
		goto eV
	}
	g5 = ck
eW:
	et = g5
M:
	nK = m.G1
	if nK == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	nU = m.G1
	if nU == 1 {
		i = er
		j = bl
		k = c
		l = d
		n = ad
		o = N
		p = e
		r = f
		q = 11
		goto b
	}
	O = g7
	goto cs
eN:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 8
	ns = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(ns)))
	nt = *(*int32)(unsafe.Add(a, uint32(gY)))
	nu = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	gZ = nt
	g0 = nu
	goto eO
eY:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = 0
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = ck
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = cj
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 8
	g7 = 0
	goto N
eP:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 4
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	g1 = nB
	goto eQ
eR:
	nD = m.G0
	g2 = nD - 16
	m.G0 = g2
	nE = *(*int32)(unsafe.Add(a, _consts[55]))
	ci = nE
	cj = g2
	goto eS
eT:
	if ci == 0 {
		goto eZ
	}
	nG = *(*int32)(unsafe.Add(a, _consts[56]))
	if nG == 0 {
		et = ci
		goto M
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = g3
	ck = g3
	goto eU
eZ:
	et = 18712896
	goto M
eV:
	m.StepsLeft = b - 1
	nI = Fn8755(m, ck)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto eY
	}
	g5 = nI
	goto eW
eX:
	m.G0 = cj + 16
	g7 = et
	goto N
ct:
	if O == 0 {
		goto O
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(O+72))))
	if nW != 0 {
		goto O
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(O+73))))
	if nX == 0 {
		eu = O
		cs = ad
		ct = N
		cu = c + 16
		goto A
	}
O:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	g8 = 0
	aV = g8
	cl = base.B2i32(nY&1 == g8)
	goto cu
cv:
	if cl != 0 {
		aW = aV
		cp = O
		cq = cl
		cr = N
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+96)))
	n0 = base.B2i32(cm == 0)
	if cm == 0 {
		aW = aV
		cp = O
		cq = cm
		cr = n0
		goto p
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(O)))
	cn = n1
	bm = cm
	bn = v + 12
	goto cw
cx:
	m.StepsLeft = b - 1
	n3 = Fn7354(m, bm, cn, bn)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		i = aV
		j = cn
		k = c
		l = d
		n = bm
		o = bn
		p = e
		r = f
		q = 12
		goto b
	}
	co = n3
	goto cy
cz:
	g9 = base.B2i32(co == 0)
	if co == 0 {
		aW = aV
		cp = g9
		cq = bm
		cr = bn
		goto p
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ha = n6
	hb = g9
	goto cA
cB:
	he = cp
	hf = aW
	goto cE
cC:
	hd = aW
	goto cD
cF:
	n9 = *(*int32)(unsafe.Add(a, uint32(cu+16)))
	cv = n9
	cw = v + 8
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn7868(m, cv, 1736, cw)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		i = cv
		j = cw
		k = c
		l = d
		n = cs
		o = ct
		p = e
		r = f
		q = 13
		goto b
	}
	goto cI
cK:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ev = base.B2i32(od&1 == 0)
	goto cL
cM:
	if ev == 0 {
		goto e0
	}
e1:
	a0 = cx
	az = bo
	Q = aX
	cI = c + 16
	goto B
e2:
	ew = hh
	goto cN
e0:
	hh = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if hh != 0 {
		goto e2
	}
	goto e1
cO:
	ex = 0
	og = m.G1
	if og == 2 {
		goto e3
	}
	hj = ex
	hk = ex
e4:
	on = m.G1
	if on == 2 {
		goto e5
	}
	hl = ex
e6:
	ou = m.G1
	if ou == 0 {
		goto e7
	}
	cy = hj
	cz = hk
e8:
	ox = m.G1
	if ox == 0 {
		goto e9
	}
	cA = cy
fa:
	oz = m.G1
	ho = 0
	if base.B2i32(oz == ho)|base.B2i32(hl == ho) != 0 {
		goto fb
	}
	hp = cA
fc:
	ey = hp
P:
	oC = m.G1
	if oC == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	oM = m.G1
	if oM == 1 {
		i = ew
		j = cx
		k = c
		l = d
		n = bo
		o = aX
		p = e
		r = f
		q = 14
		goto b
	}
	P = hr
	goto cP
e3:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 8
	ok = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(hi)))
	om = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	hj = ol
	hk = om
	goto e4
fe:
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = 0
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 4
	oI = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = cA
	*(*int32)(unsafe.Add(a, uint32(hq)+4)) = cz
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 8
	hr = 0
	goto Q
e5:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	hl = ot
	goto e6
e7:
	ov = m.G0
	hm = ov - 16
	m.G0 = hm
	ow = *(*int32)(unsafe.Add(a, _consts[55]))
	cy = ow
	cz = hm
	goto e8
e9:
	if cy == 0 {
		goto ff
	}
	oy = *(*int32)(unsafe.Add(a, _consts[56]))
	if oy == 0 {
		ey = cy
		goto P
	}
	hn = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = hn
	cA = hn
	goto fa
ff:
	ey = 18712896
	goto P
fb:
	m.StepsLeft = b - 1
	oA = Fn8755(m, cA)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		goto fe
	}
	hp = oA
	goto fc
fd:
	m.G0 = cz + 16
	hr = ey
	goto Q
cQ:
	if P == 0 {
		goto R
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(P+72))))
	if oO != 0 {
		goto R
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(P+73))))
	if oP == 0 {
		a0 = P
		az = bo
		Q = aX
		cI = c + 16
		goto B
	}
R:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hs = 0
	aY = hs
	cB = base.B2i32(oQ&1 == hs)
	goto cR
cS:
	if cB != 0 {
		aZ = aY
		cF = P
		cG = cB
		cH = aX
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+96)))
	oS = base.B2i32(cC == 0)
	if cC == 0 {
		aZ = aY
		cF = P
		cG = cC
		cH = oS
		goto q
	}
	oT = *(*int32)(unsafe.Add(a, uint32(P)))
	cD = oT
	bp = cC
	bq = v + 12
	goto cT
cU:
	m.StepsLeft = b - 1
	oV = Fn7354(m, bp, cD, bq)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		i = aY
		j = cD
		k = c
		l = d
		n = bp
		o = bq
		p = e
		r = f
		q = 15
		goto b
	}
	cE = oV
	goto cV
cW:
	ht = base.B2i32(cE == 0)
	if cE == 0 {
		aZ = aY
		cF = ht
		cG = bp
		cH = bq
		goto q
	}
	oY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hu = oY
	hv = ht
	goto cX
cY:
	hy = cF
	hz = aZ
	goto c1
cZ:
	hx = aZ
	goto c0
c2:
	o1 = *(*int32)(unsafe.Add(a, uint32(cI+44)))
	cJ = base.B2i32(o1 != c)
	goto c3
c4:
	if cJ != 0 {
		eF = cJ
		eG = a0
		cW = c
		eH = az
		eI = Q
		goto dr
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cK = base.B2i32(o3&1 == 0)
	goto c5
c6:
	if cK == 0 {
		goto fg
	}
	hA = cK
fh:
	bt = hA
	bu = a0
	bv = az
	bw = Q
	cU = c + 16
	goto C
fi:
	eA = ez
	goto c7
fg:
	ez = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ez != 0 {
		goto fi
	}
	hA = ez
	goto fh
c8:
	eB = 0
	o6 = m.G1
	if o6 == 2 {
		goto fj
	}
	hC = eB
	hD = eB
fk:
	pd = m.G1
	if pd == 2 {
		goto fl
	}
	hE = eB
fm:
	pk = m.G1
	if pk == 0 {
		goto fn
	}
	cL = hC
	cM = hD
fo:
	pn = m.G1
	if pn == 0 {
		goto fp
	}
	cN = cL
fq:
	pp = m.G1
	hH = 0
	if base.B2i32(pp == hH)|base.B2i32(hE == hH) != 0 {
		goto fr
	}
	hI = cN
fs:
	eC = hI
S:
	ps = m.G1
	if ps == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	pC = m.G1
	if pC == 1 {
		i = eA
		j = a0
		k = c
		l = d
		n = az
		o = Q
		p = e
		r = f
		q = 16
		goto b
	}
	R = hK
	goto c9
fj:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 8
	pa = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = *(*int32)(unsafe.Add(a, uint32(hB)))
	pc = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	hC = pb
	hD = pc
	goto fk
fu:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = 0
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = cN
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = cM
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 8
	hK = 0
	goto T
fl:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 4
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	hE = pj
	goto fm
fn:
	pl = m.G0
	hF = pl - 16
	m.G0 = hF
	pm = *(*int32)(unsafe.Add(a, _consts[55]))
	cL = pm
	cM = hF
	goto fo
fp:
	if cL == 0 {
		goto fv
	}
	po = *(*int32)(unsafe.Add(a, _consts[56]))
	if po == 0 {
		eC = cL
		goto S
	}
	hG = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = hG
	cN = hG
	goto fq
fv:
	eC = 18712896
	goto S
fr:
	m.StepsLeft = b - 1
	pq = Fn8755(m, cN)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		goto fu
	}
	hI = pq
	goto fs
ft:
	m.G0 = cM + 16
	hK = eC
	goto T
da:
	if R == 0 {
		goto U
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(R+72))))
	if pE != 0 {
		goto U
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(R+73))))
	if hL == 0 {
		bt = hL
		bu = R
		bv = az
		bw = Q
		cU = c + 16
		goto C
	}
U:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	hM = 0
	a1 = hM
	cO = base.B2i32(pF&1 == hM)
	goto db
dc:
	if cO != 0 {
		a2 = a1
		cR = R
		cS = cO
		cT = Q
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if eD == 0 {
		a2 = a1
		cR = R
		cS = eD
		cT = Q
		goto r
	}
	pH = *(*int32)(unsafe.Add(a, uint32(R)))
	cP = pH
	br = eD
	bs = v + 12
	goto dd
de:
	m.StepsLeft = b - 1
	pJ = Fn7354(m, br, cP, bs)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		i = a1
		j = cP
		k = c
		l = d
		n = br
		o = bs
		p = e
		r = f
		q = 17
		goto b
	}
	cQ = pJ
	goto df
dg:
	hN = base.B2i32(cQ == 0)
	if cQ == 0 {
		a2 = a1
		cR = hN
		cS = br
		cT = bs
		goto r
	}
	pM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hO = pM
	hP = hN
	goto dh
di:
	hQ = a2
	goto dj
dk:
	hR = c
	goto dl
dm:
	pP = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	cV = pP
	goto dn
do:
	m.StepsLeft = b - 1
	pR = Fn3297(m, d, cV, 0)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		i = bt
		j = bu
		k = cV
		l = d
		n = bv
		o = bw
		p = e
		r = f
		q = 18
		goto b
	}
	eE = pR
	goto dp
ds:
	m.StepsLeft = b - 1
	Fn3307(m, d, cW)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		i = eF
		j = eG
		k = cW
		l = d
		n = eH
		o = eI
		p = e
		r = f
		q = 19
		goto b
	}
	goto dt
du:
	if e != 0 {
		aj = eJ
		ak = S
		al = eK
		am = d
		an = T
		ao = E
		ap = e
		at = f
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	hS = base.B2i32(cX&31 != 2)
	if cX&31 != 2 {
		aj = hS
		ak = S
		al = cX
		am = d
		an = T
		ao = E
		ap = e
		at = f
		goto d
	}
	bx = hS
	eL = base.B2i32(cX&65536 == 0)
	goto dv
dw:
	if eL == 0 {
		goto fw
	}
fx:
	af = bx
	ag = S
	ah = T
	ai = e
	c7 = d + 16
	goto D
fy:
	eM = hT
	goto dx
fw:
	hT = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if hT != 0 {
		goto fy
	}
	goto fx
dy:
	eN = 0
	pZ = m.G1
	if pZ == 2 {
		goto fz
	}
	hV = eN
	hW = eN
fA:
	p6 = m.G1
	if p6 == 2 {
		goto fB
	}
	hX = eN
fC:
	qd = m.G1
	if qd == 0 {
		goto fD
	}
	cY = hV
	cZ = hW
fE:
	qg = m.G1
	if qg == 0 {
		goto fF
	}
	c0 = cY
fG:
	qi = m.G1
	h0 = 0
	if base.B2i32(qi == h0)|base.B2i32(hX == h0) != 0 {
		goto fH
	}
	h1 = c0
fI:
	eO = h1
V:
	ql = m.G1
	if ql == 0 {
		goto fJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	qv = m.G1
	if qv == 1 {
		i = bx
		j = S
		k = eM
		l = d
		n = T
		o = E
		p = e
		r = f
		q = 20
		goto b
	}
	ae = h3
	goto dz
fz:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 8
	p3 = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(p3)))
	p4 = *(*int32)(unsafe.Add(a, uint32(hU)))
	p5 = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	hV = p4
	hW = p5
	goto fA
fK:
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = 0
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq + 4
	qr = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = c0
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = cZ
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu + 8
	h3 = 0
	goto W
fB:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 4
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	hX = qc
	goto fC
fD:
	qe = m.G0
	hY = qe - 16
	m.G0 = hY
	qf = *(*int32)(unsafe.Add(a, _consts[55]))
	cY = qf
	cZ = hY
	goto fE
fF:
	if cY == 0 {
		goto fL
	}
	qh = *(*int32)(unsafe.Add(a, _consts[56]))
	if qh == 0 {
		eO = cY
		goto V
	}
	hZ = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = hZ
	c0 = hZ
	goto fG
fL:
	eO = 18712896
	goto V
fH:
	m.StepsLeft = b - 1
	qj = Fn8755(m, c0)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		goto fK
	}
	h1 = qj
	goto fI
fJ:
	m.G0 = cZ + 16
	h3 = eO
	goto W
dA:
	if ae == 0 {
		goto X
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(ae+72))))
	if qx != 0 {
		goto X
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(ae+73))))
	if qy == 0 {
		af = bx
		ag = S
		ah = T
		ai = ae
		c7 = d + 16
		goto D
	}
X:
	h4 = 0
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	c1 = base.B2i32(qz&1 == h4)
	a3 = h4
	goto dB
dC:
	if c1 != 0 {
		c4 = c1
		c5 = S
		a4 = a3
		c6 = T
		goto s
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if eP == 0 {
		c4 = eP
		c5 = S
		a4 = a3
		c6 = T
		goto s
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ae)))
	c2 = eP
	by = qB
	bz = v + 12
	goto dD
dE:
	m.StepsLeft = b - 1
	qD = Fn7354(m, c2, by, bz)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		i = c2
		j = by
		k = a3
		l = d
		n = bz
		o = E
		p = ae
		r = f
		q = 21
		goto b
	}
	c3 = qD
	goto dF
dG:
	if c3 == 0 {
		c4 = c3
		c5 = by
		a4 = a3
		c6 = bz
		goto s
	}
	qG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h5 = qG
	goto dH
dI:
	h6 = a4
	goto dJ
dK:
	h7 = a4
	goto dL
dM:
	bA = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	if bA == 0 {
		aj = af
		ak = ag
		al = bA
		am = d
		an = ah
		ao = E
		ap = ai
		at = f
		goto d
	}
	if bA&3 != 0 {
		aj = af
		ak = ag
		al = bA
		am = d
		an = ah
		ao = E
		ap = ai
		at = f
		goto d
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	qJ = base.B2i32(h8&31 != 28)
	if h8&31 != 28 {
		aj = af
		ak = ag
		al = qJ
		am = d
		an = ah
		ao = E
		ap = ai
		at = f
		goto d
	}
	h9 = 2
	qK = *(*int32)(unsafe.Add(a, _consts[54]))
	if d == qK {
		bB = h9
		goto Y
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	if ia == 0 {
		bB = h9
		goto Y
	}
	qL = *(*int32)(unsafe.Add(a, uint32(d+52)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL+ia<<2-4)))
	bB = qM
Y:
	switch bB {
	case 0, 10:
		aj = af
		ak = ag
		al = bB
		am = d
		an = ah
		ao = E
		ap = ai
		at = f
		goto d
	default:
	}
	c8 = bB
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn3292(m, c8, d)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		i = af
		j = ag
		k = c8
		l = d
		n = ah
		o = E
		p = ai
		r = f
		q = 22
		goto b
	}
	goto dP
dQ:
	m.G0 = v + 16
	goto E
dS:
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	qR = *(*int32)(unsafe.Add(a, _consts[0]))
	da = qR
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn3887(m, da, 16803513, v)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		i = eQ
		j = eR
		k = c9
		l = da
		n = eS
		o = eT
		p = eU
		r = fv
		q = 23
		goto b
	}
	goto dV
dW:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	qW = *(*int32)(unsafe.Add(a, _consts[57]))
	eV = qW
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn3887(m, eV, 16820674, 0)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		i = bC
		j = bD
		k = bE
		l = eV
		n = bG
		o = bH
		p = bI
		r = bT
		q = 24
		goto b
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn5949(m, u, C)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		Z = u
		aa = C
		ab = 2
		goto c
	}
	goto aK
aM:
	m.StepsLeft = b - 1
	Fn8400(m, u, C)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		Z = u
		aa = C
		ab = 3
		goto c
	}
	goto l
aN:
	db = 0
	rh = m.G1
	if rh == 2 {
		goto fM
	}
	id = db
	bJ = C
	t = u
	ie = B
fN:
	rq = m.G1
	if rq == 2 {
		goto fO
	}
	ig = db
fP:
	rx = m.G1
	if rx == 0 {
		goto fQ
	}
	e5 = id
	e6 = ie
fR:
	r9 = m.G1
	i2 = 0
	if base.B2i32(r9 == i2)|base.B2i32(ig == i2) != 0 {
		goto fS
	}
fT:
	uA = m.G1
	if uA == 0 {
		goto fU
	}
Z:
	uK = m.G1
	if uK == 1 {
		Z = u
		aa = C
		ab = 4
		goto c
	}
	goto aO
fM:
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk - 16
	rl = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(rl)))
	rm = *(*int32)(unsafe.Add(a, uint32(dc)))
	rn = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	ro = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	id = rp
	bJ = ro
	t = rm
	ie = rn
	goto fN
fV:
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = 0
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF + 4
	uG = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = t
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = e6
	uH = m.G2
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uJ + 16
	goto Z
fO:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 4
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	ig = rw
	goto fP
fQ:
	ry = m.G0
	eW = ry - 16
	m.G0 = eW
	eX = 0
	ih = *(*int32)(unsafe.Add(a, _consts[24]))
	if ih == eX {
		goto fW
	}
	dd = ih
fX:
	if dd != 0 {
		goto fY
	}
fZ:
	de = dd
aa:
	rB = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if rB == 1 {
		goto f0
	}
f1:
	if de == 0 {
		goto f2
	}
	ik = de + 328
f3:
	rH = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = rH
f4:
	eZ = il
f5:
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ&-65536)))
	wl = *(*int64)(unsafe.Add(a, uint32(e0+8)))
	rJ = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	im = base.I32_wrap_i64(int64(uint64(wl*base.I64_extend_i32_u(bJ-rJ)) >> 48))
	rK = *(*int32)(unsafe.Add(a, uint32(e0+int32(uint32(im)>>3)&8188+60)))
	if int32(uint32(rK)>>(uint(im)%32))&1 != 0 {
		goto f6
	}
f7:
	e5 = eZ
	e6 = eW
	goto fR
f8:
	rI = *(*int32)(unsafe.Add(a, uint32(dd+328)))
	eZ = rI
	goto f5
fW:
	eY = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(eW)+12)) = eY
	if eY == 0 {
		de = eX
		goto aa
	}
	ii = *(*int32)(unsafe.Add(a, uint32(eY+28)))
	if ii == 0 {
		de = eX
		goto aa
	}
	rz = *(*int32)(unsafe.Add(a, uint32(ii+12)))
	dd = rz
	goto fX
fY:
	rA = *(*int32)(unsafe.Add(a, _consts[25]))
	if rA == 0 {
		goto f8
	}
	goto fZ
f0:
	rC = *(*int32)(unsafe.Add(a, _consts[23]))
	ij = rC + 616
	rD = *(*int32)(unsafe.Add(a, uint32(ij)))
	if rD != 0 {
		ik = ij
		goto f3
	}
	goto f1
f2:
	rE = *(*int32)(unsafe.Add(a, _consts[23]))
	rF = *(*int32)(unsafe.Add(a, uint32(rE+32)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF+328)))
	il = rG
	goto f4
f6:
	df = t & -65536
	V = *(*int32)(unsafe.Add(a, uint32(df)))
	fw = *(*int64)(unsafe.Add(a, uint32(V+8)))
	in = *(*int32)(unsafe.Add(a, uint32(V+4)))
	dg = base.I32_wrap_i64(int64(uint64(fw*base.I64_extend_i32_u(t-in)) >> 48))
	a5 = int32(1) << (uint(dg) % 32)
	dh = int32(uint32(dg) >> 5)
	rL = *(*int32)(unsafe.Add(a, uint32(V+dh<<2+60)))
	if a5&rL == 0 {
		goto f9
	}
ga:
	goto f7
f9:
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if rM&32 != 0 {
		goto gb
	}
	iB = V + 2108
	iC = int32(uint32(dg) >> 2)
	iD = iB + iC&16376
	iE = int32(int64(a5) ^ int64(int32(-1)))
	rT = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iE & rT
	iF = iB + (iC|4)&16380
	rU = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = rU & iE
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if iG&256 == 0 {
		goto gc
	}
	rV = *(*int32)(unsafe.Add(a, uint32(t)))
	bL = rV
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = bL & -33
	if bL != iH {
		goto ge
	}
gf:
	iJ = *(*int32)(unsafe.Add(a, uint32(df)))
	wm = *(*int64)(unsafe.Add(a, uint32(iJ+8)))
	bM = iJ
	dP = wm
u:
	r7 = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	i0 = base.I32_wrap_i64(int64(uint64(dP*base.I64_extend_i32_u(t-r7)) >> 48))
	i1 = bM + int32(uint32(i0)>>3)&8188 + 60
	r8 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = int32(int64(r8) | int64(int32(1)<<(uint(i0)%32)))
	goto ga
ab:
	iN = aA + 316
	rX = *(*int32)(unsafe.Add(a, uint32(iN+iL<<2)))
	if rX&iK != 0 {
		goto gg
	}
gh:
	iP = base.I32_wrap_i64(int64(uint64(fx*base.I64_extend_i32_u(t-iM)) >> 48))
	e3 = int32(1) << (uint(iP) % 32)
	iQ = int32(uint32(iP) >> 5)
	iR = iN + iQ<<2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if e3&iS == 0 {
		goto gi
	}
gj:
	iT = aA + 572
	r0 = *(*int32)(unsafe.Add(a, uint32(iT+iQ<<2)))
	if e3&r0 != 0 {
		goto gk
	}
	iU = aA + 28
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	iV = 4
	r2 = r1 | iV
	*(*uint8)(unsafe.Add(a, uint32(iU))) = uint8(r2)
	e4 = *(*int32)(unsafe.Add(a, uint32(df)))
	j9 = *(*int64)(unsafe.Add(a, uint32(e4+8)))
	r3 = *(*int32)(unsafe.Add(a, uint32(e4+iV)))
	iW = base.I32_wrap_i64(int64(uint64(j9*base.I64_extend_i32_u(t-r3)) >> 48))
	iX = iT + int32(uint32(iW)>>3)&8188
	r4 = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = 1
	*(*int32)(unsafe.Add(a, uint32(iX))) = int32(int64(r4) | int64(iY<<(uint(iW)%32)))
	r5 = *(*int32)(unsafe.Add(a, uint32(aA+36)))
	iZ = r5 + 792
	r6 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = r6 + iY
	bM = e4
	dP = j9
	goto u
gc:
	*(*int32)(unsafe.Add(a, uint32(t))) = iG & -289
	bM = V
	dP = fw
	goto u
gl:
	*(*int32)(unsafe.Add(a, uint32(t))) = iw & -289
	aA = V
	iK = a5
	iL = dh
	iM = in
	fx = fw
	goto ab
gb:
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+1400))))
	if rN != 0 {
		goto ac
	}
	io = V + dh<<2 + 1084
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	if ip&a5 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = ip & int32(int64(a5)^int64(int32(-1)))
ac:
	iq = 2
	ir = V + dh<<(uint(iq)%32) + 572
	rO = *(*int32)(unsafe.Add(a, uint32(ir)))
	e1 = int32(int64(a5) ^ int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = rO & e1
	is = V + 2108
	it = int32(uint32(dg) >> (uint(iq) % 32))
	iu = is + it&16376
	rP = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = rP & e1
	iv = is + (it|4)&16380
	rQ = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = rQ & e1
	iw = *(*int32)(unsafe.Add(a, uint32(t)))
	if iw&256 == 0 {
		goto gl
	}
	rR = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = rR
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = bK & -33
	if bK != ix {
		goto gn
	}
gp:
	e2 = *(*int32)(unsafe.Add(a, uint32(df)))
	j8 = *(*int64)(unsafe.Add(a, uint32(e2+8)))
	iz = *(*int32)(unsafe.Add(a, uint32(e2+4)))
	iA = base.I32_wrap_i64(int64(uint64(j8*base.I64_extend_i32_u(t-iz)) >> 48))
	aA = e2
	iK = int32(1) << (uint(iA) % 32)
	iL = int32(uint32(iA) >> 5)
	iM = iz
	fx = j8
	goto ab
gn:
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	rS = base.B2i32(di == bK)
	if di == bK {
		goto gq
	}
	iy = di
gr:
	*(*int32)(unsafe.Add(a, uint32(t))) = iy
	if rS == 0 {
		bK = di
		goto gm
	}
	goto gp
gq:
	iy = ix
	goto gr
ge:
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	rW = base.B2i32(dj == bL)
	if dj == bL {
		goto gs
	}
	iI = dj
gt:
	*(*int32)(unsafe.Add(a, uint32(t))) = iI
	if rW == 0 {
		bL = dj
		goto gd
	}
	goto gf
gs:
	iI = iH
	goto gt
gg:
	rY = *(*int32)(unsafe.Add(a, uint32(aA+36)))
	iO = rY + 804
	rZ = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = rZ - 1
	goto gh
gi:
	*(*int32)(unsafe.Add(a, uint32(iR))) = int32(int64(e3) | int64(iS))
	goto gj
gk:
	bM = aA
	dP = fx
	goto u
fS:
	sa = m.G1
	if sa == 2 {
		goto gu
	}
	A = bJ
	i3 = 0
	i4 = db
	aq = t
	x = e5
	aC = B
	a6 = B
gv:
	sm = m.G1
	if sm == 2 {
		goto gw
	}
	ar = db
gx:
	st = m.G1
	if st == 0 {
		goto gy
	}
	aD = i3
	y = i4
gz:
	sv = m.G1
	if sv == 0 {
		goto gA
	}
	dk = aD
	dl = a6
gB:
	sA = m.G1
	if sA == 0 {
		goto gC
	}
	dm = dk
gD:
	sB = m.G1
	i7 = 0
	if base.B2i32(sB == i7)|base.B2i32(ar == i7) != 0 {
		goto gE
	}
gF:
	tc = m.G1
	if tc == 0 {
		goto gG
	}
	jq = dl
gH:
	jr = dm
	G = jq
gI:
	te = m.G1
	if te == 0 {
		goto gJ
	}
	dt = jr
	aE = aC
gK:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(ar == 1) != 0 {
		goto gL
	}
	du = dt
gM:
	tj = m.G1
	if tj == 0 {
		goto gN
	}
	dv = A
	dw = du
gO:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(ar == 2) != 0 {
		goto gP
	}
	D = dv
gQ:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(ar == 3) != 0 {
		goto gR
	}
	X = dw
gS:
	t0 = m.G1
	if t0 == 0 {
		goto gT
	}
	a8 = aE
gU:
	t3 = m.G1
	if t3 == 0 {
		goto gV
	}
gW:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(ar == 4) != 0 {
		goto gX
	}
v:
	t6 = m.G1
	if t6 == 0 {
		goto gY
	}
	bO = x
gZ:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(ar == 5) != 0 {
		goto g0
	}
g1:
	ub = m.G1
	if ub == 0 {
		goto g2
	}
g3:
	a9 = D
	ba = X
	bb = bO
	bc = a8
	bd = G
f:
	ui = m.G1
	if ui == 0 {
		goto g4
	}
	Y = a9
	jH = ba
	jI = bb
	jJ = bc
	jK = bd
g5:
	uj = m.G1
	if uj == 0 {
		goto g6
	}
g7:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(ar == 6) != 0 {
		goto g8
	}
g9:
	up = m.G1
	if up == 0 {
		goto ha
	}
ad:
	uz = m.G1
	if uz == 1 {
		goto fV
	}
	goto fT
gu:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 28
	se = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(se)))
	sf = *(*int32)(unsafe.Add(a, uint32(aB)))
	sg = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	sh = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	si = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	sj = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	sk = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	A = sg
	i3 = sl
	i4 = sh
	aq = sk
	x = sf
	aC = si
	a6 = sj
	goto gv
e:
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = aK
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu + 4
	uv = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = aJ
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy + 28
	goto ad
gw:
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp - 4
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	ar = ss
	goto gx
gy:
	su = m.G0
	i5 = su - 16
	m.G0 = i5
	aD = base.B2i32(A == 0)
	y = i5
	goto gz
gA:
	if aD != 0 {
		a9 = A
		ba = aD
		bb = x
		bc = aC
		bd = a6
		goto f
	}
	if A&3 != 0 {
		a9 = A
		ba = aD
		bb = x
		bc = aC
		bd = a6
		goto f
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if sw&128 == 0 {
		a9 = A
		ba = aD
		bb = x
		bc = aC
		bd = a6
		goto f
	}
	sx = *(*int32)(unsafe.Add(a, uint32(A&-65536)))
	sy = *(*int32)(unsafe.Add(a, uint32(sx+36)))
	if sy != x {
		a9 = A
		ba = aD
		bb = x
		bc = aC
		bd = a6
		goto f
	}
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i6
	sz = *(*int32)(unsafe.Add(a, _consts[24]))
	dk = sz
	dl = i6
	goto gB
gC:
	if dk != 0 {
		jr = dk
		G = dl
		goto gI
	}
	dm = y + 12
	goto gD
gE:
	bN = 0
	sC = m.G1
	if sC == 2 {
		goto hb
	}
	do = dm
	i8 = bN
	i9 = bN
	ja = bN
hc:
	sL = m.G1
	if sL == 2 {
		goto hd
	}
	jb = bN
he:
	sS = m.G1
	if sS == 0 {
		goto hf
	}
	jh = bN
	dq = i8
	ji = i9
	dr = ja
hg:
	sW = m.G1
	if sW == 0 {
		goto hh
	}
	e9 = ji
hi:
	sZ = m.G1
	jp = 0
	if base.B2i32(sZ == jp)|base.B2i32(jb == jp) != 0 {
		goto hj
	}
ae:
	s1 = m.G1
	if s1 == 0 {
		goto hk
	}
af:
	tb = m.G1
	if tb == 1 {
		aF = A
		aG = dm
		aH = x
		aI = aC
		aJ = dl
		aK = 0
		goto e
	}
	goto gF
hb:
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF - 16
	sG = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(sG)))
	sH = *(*int32)(unsafe.Add(a, uint32(dn)))
	sI = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	sK = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	do = sH
	i8 = sK
	i9 = sI
	ja = sJ
	goto hc
hl:
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = 0
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 4
	s7 = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = do
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = dq
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 16
	goto af
hd:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 4
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	jb = sR
	goto he
hf:
	sT = m.G0
	e7 = sT - 16
	m.G0 = e7
	jc = *(*int32)(unsafe.Add(a, _consts[23]))
	jd = *(*int32)(unsafe.Add(a, _consts[24]))
	if jd != 0 {
		dp = jd
		goto ag
	}
	je = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e7)+8)) = je
	jf = 0
	jg = *(*int32)(unsafe.Add(a, uint32(je+28)))
	if jg == jf {
		dp = jf
		goto ag
	}
	sU = *(*int32)(unsafe.Add(a, uint32(jg+12)))
	dp = sU
ag:
	sV = *(*int32)(unsafe.Add(a, uint32(jc+44)))
	jh = base.B2i32(dp != sV)
	dq = e7
	ji = dp
	dr = jc
	goto hg
hh:
	if jh == 0 {
		goto hm
	}
	jl = *(*int32)(unsafe.Add(a, _consts[24]))
	if jl != 0 {
		e8 = jl
		goto ah
	}
	jm = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = jm
	jn = 0
	jo = *(*int32)(unsafe.Add(a, uint32(jm+28)))
	if jo == jn {
		e8 = jn
		goto ah
	}
	sY = *(*int32)(unsafe.Add(a, uint32(jo+12)))
	e8 = sY
ah:
	e9 = e8
	goto hi
hm:
	jj = dr + 48
	sX = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = sX + 1
	*(*int32)(unsafe.Add(a, uint32(jj))) = jk
	*(*int32)(unsafe.Add(a, uint32(do))) = jk
	goto ae
hj:
	m.StepsLeft = b - 1
	Fn8976(m, e9, dr, do)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		goto hl
	}
	goto ae
hk:
	m.G0 = dq + 16
	goto af
gG:
	td = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jq = td
	goto gH
gJ:
	tf = *(*int32)(unsafe.Add(a, uint32(x+556)))
	dt = tf
	aE = y + 4
	goto gK
gL:
	m.StepsLeft = b - 1
	th = Fn7354(m, dt, A, aE)
	a = m.M
	b = m.StepsLeft
	js = 1
	ti = m.G1
	if ti == js {
		aF = A
		aG = dt
		aH = x
		aI = aE
		aJ = G
		aK = js
		goto e
	}
	du = th
	goto gM
gN:
	jt = base.B2i32(du == 0)
	if du == 0 {
		Y = A
		jH = jt
		jI = x
		jJ = aE
		jK = G
		goto g5
	}
	tk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dv = tk
	dw = jt
	goto gO
gP:
	fa = 0
	tm = m.G1
	if tm == 2 {
		goto hn
	}
	as = dv
	ju = fa
	jv = fa
ho:
	tu = m.G1
	if tu == 2 {
		goto hp
	}
	fc = fa
hq:
	tB = m.G1
	if tB == 0 {
		goto hr
	}
	dx = ju
	a7 = jv
hs:
	tE = m.G1
	jy = 0
	if base.B2i32(tE == jy)|base.B2i32(fc == jy) != 0 {
		goto ht
	}
	W = dx
hu:
	tH = m.G1
	if tH == 0 {
		goto hv
	}
	fd = as
hw:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(fc == 1) != 0 {
		goto hx
	}
hy:
	tM = m.G1
	if tM == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	tW = m.G1
	if tW == 1 {
		aF = dv
		aG = dw
		aH = x
		aI = aE
		aJ = G
		aK = 2
		goto e
	}
	D = ff
	goto gQ
hn:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 12
	tq = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(tq)))
	tr = *(*int32)(unsafe.Add(a, uint32(fb)))
	ts = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	tt = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	as = tr
	ju = tt
	jv = ts
	goto ho
ai:
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = jE
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR + 4
	tS = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = jC
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = a7
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 12
	ff = 0
	goto w
hp:
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx - 4
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	fc = tA
	goto hq
hr:
	jw = *(*int32)(unsafe.Add(a, uint32(as)))
	if jw&8192 != 0 {
		goto hA
	}
	tC = *(*int32)(unsafe.Add(a, uint32(as+12)))
	jx = tC
hB:
	tD = *(*int32)(unsafe.Add(a, _consts[59]))
	dx = tD
	a7 = jx
	goto hs
hA:
	jx = int32(uint32(jw)>>15) & 127
	goto hB
ht:
	m.StepsLeft = b - 1
	tF = Fn2958(m, dx, a7)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		jC = as
		jD = dx
		jE = 0
		goto ai
	}
	W = tF
	goto hu
hv:
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if tI&32 != 0 {
		goto hC
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(as+20)))
	jz = tJ
hD:
	fd = jz
	goto hw
hC:
	jz = as + 12
	goto hD
hx:
	m.StepsLeft = b - 1
	Fn2962(m, W, 0, a7, fd, W)
	a = m.M
	b = m.StepsLeft
	jA = 1
	tL = m.G1
	if tL == jA {
		jC = fd
		jD = W
		jE = jA
		goto ai
	}
	goto hy
hz:
	jB = *(*int32)(unsafe.Add(a, uint32(W)))
	if jB&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(W+12))) = a7
		ff = W
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = jB&-4161537 | a7<<15
	ff = W
	goto w
gR:
	m.StepsLeft = b - 1
	tY = Fn4374(m, aq)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == 1 {
		aF = D
		aG = dw
		aH = x
		aI = aE
		aJ = G
		aK = 3
		goto e
	}
	X = tY
	goto gS
gT:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = D
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if t1&32 != 0 {
		goto hE
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(D+20)))
	jF = t2
hF:
	*(*int32)(unsafe.Add(a, uint32(jF))) = X
	a8 = base.B2i32(X == 0)
	goto gU
hE:
	jF = D + 12
	goto hF
gV:
	if a8 != 0 {
		goto v
	}
	if X&3 != 0 {
		goto v
	}
	goto gW
gX:
	m.StepsLeft = b - 1
	Fn4361(m, D, X)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		aF = D
		aG = X
		aH = x
		aI = a8
		aJ = G
		aK = 4
		goto e
	}
	goto v
gY:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = y + 12
	t7 = *(*int32)(unsafe.Add(a, uint32(x+556)))
	bO = t7
	goto gZ
g0:
	m.StepsLeft = b - 1
	t9 = Fn7357(m, bO, aq, D)
	a = m.M
	b = m.StepsLeft
	ua = m.G1
	if ua == 1 {
		aF = D
		aG = X
		aH = bO
		aI = a8
		aJ = G
		aK = 5
		goto e
	}
	goto g1
g2:
	if aq == 0 {
		goto aj
	}
	if aq&3 != 0 {
		goto aj
	}
	uc = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = uc | 128
aj:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = G
	ud = *(*int32)(unsafe.Add(a, _consts[24]))
	if ud != 0 {
		a9 = D
		ba = X
		bb = bO
		bc = a8
		bd = G
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, _consts[23]))
	ue = *(*int32)(unsafe.Add(a, uint32(dy+184)))
	uf = *(*int32)(unsafe.Add(a, uint32(dy+44)))
	if ue == uf {
	}
	fg = dy + 48
	ug = *(*int32)(unsafe.Add(a, uint32(fg)))
	jG = ug - 1
	*(*int32)(unsafe.Add(a, uint32(fg))) = jG
	*(*int32)(unsafe.Add(a, uint32(y+12))) = jG
	uh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if uh == 0 {
		goto hG
	}
hH:
	goto g3
hG:
	*(*int32)(unsafe.Add(a, uint32(dy+44))) = 0
	goto hH
g4:
	m.G0 = y + 16
	goto ad
g6:
	if Y == 0 {
		goto ak
	}
	if Y&3 != 0 {
		goto ak
	}
	uk = *(*int32)(unsafe.Add(a, uint32(Y)))
	jL = uk & 31
hI:
	switch jL {
	case 0:
		jO = 16927199
		goto al
	case 1:
		goto hJ
	case 2:
		goto hK
	case 3:
		goto hL
	case 4:
		goto hM
	case 5:
		goto hN
	case 6:
		goto hO
	case 7:
		goto hP
	case 8:
		goto hQ
	case 9:
		goto hR
	case 10:
		goto hS
	case 11:
		goto hT
	case 12:
		goto hU
	case 13:
		goto hV
	case 14:
		goto hW
	case 15:
		goto hX
	default:
	case 17:
		goto hY
	case 18:
		goto hZ
	case 19:
		goto h0
	case 20:
		goto h1
	case 21:
		goto h2
	case 22:
		goto h3
	case 26:
		goto h4
	case 28:
		goto h5
	case 29:
		goto h6
	case 30:
		goto h7
	}
	g = 16836356
a:
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	goto g7
al:
	g = jO
	goto a
h8:
	um = *(*int32)(unsafe.Add(a, uint32(fh<<2)+uint32(_consts[60])))
	jO = um
	goto al
ak:
	fh = base.I32_rotl(Y, int32(31))
	if base.B2i32(uint32(fh) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fh)%32))&1) != 0 {
		goto h8
	}
	jL = Y&1 | 20
	goto hI
hU:
	if Y == 0 {
		goto h9
	}
	ul = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	jM = *(*int32)(unsafe.Add(a, uint32(ul&-2)))
	if jM != 0 {
		goto ia
	}
	jN = 16935039
ib:
	g = jN
	goto a
h6:
	g = 16928045
	goto a
h7:
	g = 16933662
	goto a
h5:
	g = 16916179
	goto a
h4:
	g = 16920548
	goto a
h3:
	g = 16925913
	goto a
h2:
	g = 16922740
	goto a
h1:
	g = 16922933
	goto a
h0:
	g = 16926803
	goto a
hZ:
	g = 16926434
	goto a
hY:
	g = 16923297
	goto a
hX:
	g = 16924005
	goto a
hW:
	g = 16912491
	goto a
hV:
	g = 16924765
	goto a
hT:
	g = 16927753
	goto a
hS:
	g = 16922749
	goto a
hR:
	g = 16915159
	goto a
hQ:
	g = 16924733
	goto a
hP:
	g = 16912205
	goto a
hO:
	g = 16920231
	goto a
hN:
	g = 16925145
	goto a
hM:
	g = 16915299
	goto a
hL:
	g = 16927676
	goto a
hK:
	g = 16916123
	goto a
hJ:
	g = 16915283
	goto a
h9:
	g = 16935039
	goto a
ia:
	jN = jM
	goto ib
g8:
	m.StepsLeft = b - 1
	Fn3907(m, 16817170, y)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == 1 {
		aF = Y
		aG = jH
		aH = jI
		aI = jJ
		aJ = jK
		aK = 6
		goto e
	}
	goto g9
ha:
	base.Wasm_trap_unreachable()
	for {
	}
fU:
	m.G0 = e6 + 16
	goto Z
aP:
	m.G0 = au + 32
	m.StepsLeft = b
	return
aQ:
	uN = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = uN
	goto aR
aS:
	dA = 0
	uP = m.G1
	if uP == 2 {
		goto ic
	}
	aM = u
	jP = dA
	jQ = dA
	jR = dA
id:
	uY = m.G1
	if uY == 2 {
		goto ie
	}
	jS = dA
ig:
	u5 = m.G1
	if u5 == 0 {
		goto ih
	}
	fj = aM
	dC = jP
	fk = jQ
	fl = jR
ii:
	u9 = m.G1
	jU = 0
	if base.B2i32(u9 == jU)|base.B2i32(jS == jU) != 0 {
		goto ij
	}
	dD = dC
ik:
	vc = m.G1
	if vc == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	vo = m.G1
	if vo == 1 {
		Z = u
		aa = bP
		ab = 5
		goto c
	}
	fn = jW
	goto aT
ic:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 16
	uT = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(uT)))
	uU = *(*int32)(unsafe.Add(a, uint32(dB)))
	uV = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	uW = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	uX = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	aM = uU
	jP = uV
	jQ = uX
	jR = uW
	goto id
im:
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = 0
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + 4
	vk = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = fj
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = fk
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn + 16
	jW = 0
	goto am
ie:
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 - 4
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	jS = u4
	goto ig
ih:
	u6 = m.G0
	fi = u6 - 16
	m.G0 = fi
	if aM == 0 {
		goto an
	}
	if aM&3 != 0 {
		goto an
	}
	bQ = aM + 4
j:
	u7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.StepsLeft = b - 1
	u8 = Fn5947(m, u7)
	a = m.M
	b = m.StepsLeft
	fj = 0
	dC = u8
	fk = fi + 15
	fl = fi
	goto ii
an:
	switch aM {
	case 0:
		bQ = 18728596
		goto j
	default:
	case 2:
		goto in
	case 6:
		goto io
	}
	if aM&1 != 0 {
		goto ip
	}
	jT = 18730076
iq:
	bQ = jT
	goto j
io:
	bQ = 18728592
	goto j
in:
	bQ = 18728588
	goto j
ip:
	jT = 18728524
	goto iq
ij:
	m.StepsLeft = b - 1
	va = Fn8321(m, dC, fk, 4561)
	a = m.M
	b = m.StepsLeft
	vb = m.G1
	if vb == 1 {
		goto im
	}
	dD = va
	goto ik
il:
	if dD == 2 {
		fm = fj
		goto ao
	}
	jV = dD + 16
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+1)))
	if vd&32 == 0 {
		fm = jV
		goto ao
	}
	ve = *(*int32)(unsafe.Add(a, uint32(jV)))
	fm = ve
ao:
	m.G0 = fl + 16
	jW = fm
	goto am
aU:
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = fn
	dF = au + 16
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3887(m, bP, 16896555, dF)
	a = m.M
	b = m.StepsLeft
	vr = m.G1
	if vr == 1 {
		Z = dF
		aa = bP
		ab = 6
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	vu = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = vu
	goto a1
a2:
	dI = 0
	vw = m.G1
	if vw == 2 {
		goto ir
	}
	aN = dG
	jY = dI
	jZ = dI
	j0 = dI
is:
	vF = m.G1
	if vF == 2 {
		goto it
	}
	j1 = dI
iu:
	vM = m.G1
	if vM == 0 {
		goto iv
	}
	fp = aN
	dK = jY
	fq = jZ
	fr = j0
iw:
	vQ = m.G1
	j3 = 0
	if base.B2i32(vQ == j3)|base.B2i32(j1 == j3) != 0 {
		goto ix
	}
	dL = dK
iy:
	vT = m.G1
	if vT == 0 {
		goto iz
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	v5 = m.G1
	if v5 == 1 {
		Z = dH
		aa = dG
		ab = 7
		goto c
	}
	ft = j5
	goto a3
ir:
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz - 16
	vA = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(vA)))
	vB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	vC = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	vD = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	vE = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	aN = vB
	jY = vC
	jZ = vE
	j0 = vD
	goto is
iA:
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = 0
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 + 4
	v1 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = fp
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = fq
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 + 16
	j5 = 0
	goto ap
it:
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI - 4
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	j1 = vL
	goto iu
iv:
	vN = m.G0
	fo = vN - 16
	m.G0 = fo
	if aN == 0 {
		goto aq
	}
	if aN&3 != 0 {
		goto aq
	}
	bR = aN + 4
k:
	vO = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.StepsLeft = b - 1
	vP = Fn5947(m, vO)
	a = m.M
	b = m.StepsLeft
	fp = 0
	dK = vP
	fq = fo + 15
	fr = fo
	goto iw
aq:
	switch aN {
	case 0:
		bR = 18728596
		goto k
	default:
	case 2:
		goto iB
	case 6:
		goto iC
	}
	if aN&1 != 0 {
		goto iD
	}
	j2 = 18730076
iE:
	bR = j2
	goto k
iC:
	bR = 18728592
	goto k
iB:
	bR = 18728588
	goto k
iD:
	j2 = 18728524
	goto iE
ix:
	m.StepsLeft = b - 1
	vR = Fn8321(m, dK, fq, 4561)
	a = m.M
	b = m.StepsLeft
	vS = m.G1
	if vS == 1 {
		goto iA
	}
	dL = vR
	goto iy
iz:
	if dL == 2 {
		fs = fp
		goto ar
	}
	j4 = dL + 16
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+1)))
	if vU&32 == 0 {
		fs = j4
		goto ar
	}
	vV = *(*int32)(unsafe.Add(a, uint32(j4)))
	fs = vV
ar:
	m.G0 = fr + 16
	j5 = fs
	goto ap
a4:
	*(*int32)(unsafe.Add(a, uint32(au))) = ft
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3887(m, dH, 16811890, au)
	a = m.M
	b = m.StepsLeft
	v8 = m.G1
	if v8 == 1 {
		Z = dH
		aa = ft
		ab = 8
		goto c
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, md, me, mf, mg, mh, W, mi, mj, mk, ml, mm, mn, mo, mp, mq int32
	var L, I, A, hD, a3, hE, a4, a5, t, mr, ms, mt, mu, mv, mw, mx int32
	var u, my, mz, a6, b4, o, mA, hF, hG, mB, hH, hI, b5, e0, b6, mC int32
	var a7, hJ, e1, e2, e3, mD, hK, mE, mF, hL, v, mG, hM, mH, e4, mI int32
	var hN, b7, e5, e6, p, b8, e7, a8, w, mJ, mK, hO, mL, a9, mM, mN int32
	var b9, mO, e8, e9, hP, hQ, ca, cb, cc, mP, hR, mQ, fa, mR, mS, mT int32
	var mU, mV, cd, mW, mX, mY, mZ, aA, ce, hS, hT, m0, m1, m2, m3, m4 int32
	var m5, m6, fb, m7, m8, hU, ba, am, m9, na, hV, nb, nc, hW, cf, nd int32
	var hX, ne, nf, fc, fd, ng, hY, nh, ni, hZ, h0, h1, h2, nj, nk, nl int32
	var nm, nn, no, cg, np, nq, nr, h3, ns, fe, nt, nu, h4, h5, ff, ch int32
	var nv, nw, ci, h6, ab, nx, ny, cj, nz, fg, nA, fh, aB, fi, nB, fj int32
	var nC, nD, nE, nF, nG, fk, nH, nI, nJ, S, h7, h8, nK, nL, nM, nN int32
	var nO, nP, nQ, bb, nR, nS, h9, ck, aC, nT, nU, nV, bc, nW, ia, nX int32
	var ib, nY, nZ, fl, n0, bd, n1, ic, n2, id, n3, fm, n4, cl, n5, n6 int32
	var n7, ie, n8, n9, ig, cm, ih, oa, ob, oc, ii, od, cn, co, cp, oe int32
	var of, og, oh, oi, oj, fn, ok, ol, om, ij, on, fo, oo, ik, il, op int32
	var im, cq, fp, oq, cr, or, os, ot, ou, ov, cs, ow, ox, oy, oz, be int32
	var in, io, ct, oA, oB, oC, oD, oE, oF, oG, aD, oH, oI, cu, cv, aE int32
	var oJ, ip, oK, oL, iq, oM, oN, ir, oO, is, it, cw, aF, iu, iv, oP int32
	var oQ, iw, oR, ix, fq, oS, oT, oU, cx, oV, oW, cy, oX, oY, oZ, iy int32
	var o0, iz, cz, cA, o1, iA, o2, o3, o4, iB, fr, o5, iC, fs, o6, o7 int32
	var o8, bf, bg, bh, o9, pa, pb, pc, pd, pe, cB, pf, pg, ph, iD, pi int32
	var cC, pj, cD, x, iE, pk, pl, cE, pm, cF, pn, po, pp, pq, pr, ps int32
	var pt, pu, pv, cG, pw, px, py, pz, pA, pB, pC, pD, iF, iG, pE, pF int32
	var iH, pG, pH, pI, pJ, pK, pL, iI, pM, pN, pO, pP, pQ, iJ, pR, iK int32
	var cH, pS, ft, cI, iL, pT, cJ, pU, pV, cK, pW, iM, fu, fv, iN, iO int32
	var cL, cM, cN, pX, iP, pY, fw, pZ, p0, p1, p2, p3, cO, p4, p5, p6 int32
	var p7, aG, cP, iQ, iR, p8, p9, qa, qb, qc, qd, qe, fx, qf, qg, iS int32
	var bi, an, qh, qi, iT, qj, qk, iU, cQ, ql, iV, qm, qn, fy, fz, qo int32
	var iW, qp, qq, iX, iY, iZ, i0, qr, qs, qt, qu, qv, qw, cR, qx, qy int32
	var qz, i1, qA, fA, qB, qC, i2, i3, fB, cS, qD, qE, N, i4, ao, qF int32
	var qG, i5, qH, i6, qI, i7, i8, qJ, i9, qK, fC, fD, ja, jb, cT, cU int32
	var cV, qL, jc, qM, fE, qN, qO, qP, qQ, qR, cW, qS, qT, qU, qV, aH int32
	var cX, jd, je, qW, qX, qY, qZ, q0, q1, q2, fF, q3, q4, jf, bj, ap int32
	var q5, q6, jg, q7, q8, jh, cY, q9, ji, ra, rb, fG, fH, rc, jj, rd int32
	var re, jk, jl, jm, jn, rf, rg, rh, ri, rj, rk, cZ, rl, rm, rn, jo int32
	var ro, fI, rp, rq, jp, jq, fJ, c0, rr, rs, aI, bk, bl, bm, bn, bo int32
	var bp, rt, ru, rv, jr, fK, fL, fM, fN, fO, fP, rw, rx, c1, ry, rz int32
	var rA, js, fQ, fR, fS, fT, fU, fV, rB, rC, c2, rD, rE, rF, jt, fW int32
	var fX, fY, fZ, f0, f1, rG, rH, c3, rI, rJ, rK, ju, f2, f3, f4, f5 int32
	var f6, f7, rL, rM, c4, rN, rO, rP, jv, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, rQ, rR, c5, rS, rT, rU, jw, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, rV, rW, c6, rX, rY, rZ, jx, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, r0, r1, c7, r2, r3, r4, c8, bq, c9, da, db, br, dc, dd int32
	var de, df, r5, P, O, G, jy, jz, c, s, J, q, r, r6, gA, r7 int32
	var r8, gB, jA, gC, X, C, r9, dg, sa, sb, sc, dh, sd, se, di, sf int32
	var jB, sg, dj, dk, sh, si, sj, gD, sk, dl, bs, dm, sl, sm, dn, sn int32
	var jC, so, do, dp, sp, jD, sq, sr, gE, ss, dq, bt, dr, st, su, ds int32
	var sv, jE, sw, dt, du, sx, sy, sz, gF, sA, dv, bu, gG, sB, jF, dw int32
	var dx, sC, jG, sD, dy, dz, sE, sF, sG, gH, sH, jH, gI, gJ, sI, sJ int32
	var sK, dA, sL, sM, sN, ac, T, B, jI, sO, jJ, sP, sQ, jK, gK, jL int32
	var sR, dB, jM, sS, gL, dC, H, aJ, sT, sU, jN, jO, sV, gM, sW, bv int32
	var jP, jQ, sX, sY, jR, gN, jS, sZ, gO, aK, dD, gP, dE, s0, s1, s2 int32
	var dF, s3, s4, dG, s5, s6, s7, gQ, s8, E, D, y, aq, ar, s9, gR int32
	var ta, tb, tc, td, te, gS, tf, tg, th, U, jT, jU, ti, tj, tk, tl int32
	var tm, tn, to, bw, tp, tq, jV, dH, aL, tr, ts, tt, bx, tu, jW, tv int32
	var jX, tw, tx, gT, ty, by, tz, jY, tA, jZ, tB, gU, tC, dI, tD, tE int32
	var tF, j0, tG, tH, j1, dJ, j2, tI, tJ, tK, j3, tL, dK, dL, dM, tM int32
	var tN, tO, tP, tQ, tR, gV, tS, tT, tU, j4, tV, gW, tW, j5, j6, tX int32
	var tY, j7, gX, j8, tZ, bz, dN, Q, Y, t0, dO, t1, j9, ka, t2, dP int32
	var t3, dQ, t4, t5, t6, t7, t8, gY, t9, ua, ub, bA, kb, kc, uc, ud int32
	var ue, uf, ug, uh, ui, bB, uj, uk, kd, ke, as, kf, bC, ul, um, un int32
	var kg, uo, up, gZ, uq, dR, ur, bD, us, ut, kh, uu, dS, uv, ki, uw int32
	var dT, ux, uy, uz, g0, uA, g1, uB, uC, uD, dU, dV, dW, uE, uF, uG int32
	var uH, uI, uJ, g2, uK, uL, uM, kj, uN, dX, uO, uP, uQ, uR, uS, uT int32
	var uU, uV, dY, uW, uX, uY, uZ, u0, u1, u2, u3, kk, u4, u5, bE, u6 int32
	var kl, u7, u8, u9, va, vb, vc, km, vd, ve, vf, vg, vh, kn, vi, ad int32
	var vj, ko, kp, kq, kr, dZ, vk, g3, vl, vm, vn, vo, vp, g4, vq, vr int32
	var vs, bF, ks, kt, vt, vu, vv, vw, vx, vy, vz, ku, vA, kv, vB, d0 int32
	var d1, vC, kw, g5, vD, vE, at, vF, g6, kx, vG, ky, kz, vH, vI, vJ int32
	var vK, vL, vM, g7, vN, vO, vP, kA, vQ, g8, vR, bG, aM, bH, vS, vT int32
	var vU, kB, d2, d3, Z, vV, kC, vW, vX, kD, g9, kE, vY, d4, d5, bI int32
	var d6, vZ, kF, v0, v1, v2, kG, au, v3, v4, d7, v5, d8, v6, v7, v8 int32
	var v9, wa, d9, wb, wc, wd, we, bJ, kH, kI, ea, wf, wg, wh, wi, wj int32
	var wk, wl, aN, wm, wn, eb, ec, aO, wo, kJ, wp, wq, kK, wr, ws, kL int32
	var wt, kM, kN, ed, aP, kO, kP, wu, wv, kQ, ww, kR, ha, wx, wy, wz int32
	var ee, wA, wB, ef, wC, wD, wE, kS, wF, kT, eg, eh, wG, kU, wH, wI int32
	var wJ, kV, hb, wK, kW, hc, wL, wM, wN, bK, bL, bM, wO, wP, wQ, wR int32
	var wS, wT, ei, wU, wV, wW, kX, wX, ej, wY, kY, wZ, ek, hd, w0, w1 int32
	var w2, bN, w3, kZ, w4, el, em, w5, w6, w7, he, w8, ae, R, bO, hf int32
	var af, av, w9, xa, hg, xb, xc, xd, xe, xf, hh, xg, xh, xi, V, k0 int32
	var k1, xj, xk, xl, xm, xn, xo, xp, bP, xq, xr, k2, en, aQ, xs, xt int32
	var xu, bQ, xv, k3, xw, k4, xx, xy, hi, xz, bR, xA, k5, xB, k6, xC int32
	var hj, xD, eo, xE, xF, xG, k7, xH, xI, k8, ep, k9, xJ, xK, xL, la int32
	var xM, eq, er, es, xN, xO, xP, xQ, xR, xS, hk, xT, xU, xV, lb, xW int32
	var hl, xX, hm, et, hn, xY, lc, ld, le, ho, xZ, x0, x1, lf, z, eu int32
	var x2, hp, x3, ev, x4, hq, x5, lg, ew, lh, li, lj, lk, ll, lm, aw int32
	var ex, ag, ln, bS, ax, x6, lo, x7, x8, lp, x9, ey, ya, yb, yc, ez int32
	var yd, lq, aR, lr, eA, aS, ye, ls, lt, lu, yf, lv, hr, lw, lx, ly int32
	var lz, ay, bT, aT, ah, ai, aj, yg, yh, eB, yi, eC, yj, yk, yl, ym int32
	var yn, eD, yo, yp, yq, yr, bU, lA, lB, eE, ys, yt, yu, yv, yw, yx int32
	var yy, aU, yz, yA, eF, eG, aV, yB, lC, yC, yD, lD, yE, yF, lE, yG int32
	var lF, lG, eH, aW, lH, lI, yH, yI, lJ, yJ, lK, hs, yK, yL, yM, eI int32
	var yN, yO, eJ, yP, yQ, yR, lL, yS, lM, eK, eL, yT, lN, yU, yV, yW int32
	var lO, ht, yX, lP, hu, yY, yZ, y0, bV, bW, bX, y1, y2, y3, y4, y5 int32
	var y6, eM, y7, y8, y9, lQ, za, az, zb, lR, eN, hv, zc, zd, ze, bY int32
	var zf, lS, zg, eO, eP, zh, zi, zj, hw, zk, bZ, aX, b0, eQ, aY, aZ int32
	var a0, a1, zl, lT, zm, zn, zo, zp, zq, zr, zs, ak, zt, zu, zv, zw int32
	var zx, zy, zz, lU, zA, lV, zB, zC, zD, lW, zE, zF, lX, lY, zG, zH int32
	var zI, zJ, zK, zL, lZ, zM, zN, zO, zP, zQ, l3, zR, a2, zS, l4, zT int32
	var eR, hx, zU, zV, zW, eS, eT, b1, eU, eV, eW, eX, eY, zX, zY, zZ int32
	var l5, hy, eZ, hz, l6, hA, l7, l8, l9, z0, ma, z1, hB, hC, z2, z3 int32
	var z4, mb, z5, K, F, z6, mc, b2, b3, z7, d, e, f, g, h, i int32
	var j, k, l, n, z8, z9, Aa, Ab, Ac, Ad, aa, Ae, Af, Ag int32
	al = 0
	md = m.G1
	if md == 2 {
		goto Z
	}
	L = l0
	I = l1
	A = l2
	hD = al
	a3 = al
	hE = al
	a4 = al
	a5 = al
	t = al
aa:
	mr = m.G1
	if mr == 2 {
		goto ab
	}
	u = al
ac:
	my = m.G1
	if my == 0 {
		goto ad
	}
	b4 = hD
	o = hE
ae:
	mA = m.G1
	if mA == 0 {
		goto af
	}
	b5 = b4
	e0 = a3
	b6 = a4
ag:
	mC = m.G1
	if mC == 0 {
		goto ah
	}
	e2 = e0
	e3 = a5
ai:
	mD = m.G1
	hK = 0
	if base.B2i32(mD == hK)|base.B2i32(u == hK) != 0 {
		goto aj
	}
ak:
	mF = m.G1
	if mF == 0 {
		goto al
	}
	hL = e2
	v = e3
am:
	mG = m.G1
	if mG == 0 {
		goto an
	}
	p = L
	b8 = I
	e7 = b5
	a8 = hL
	w = b6
ao:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(u == 1) != 0 {
		goto ap
	}
	a9 = b8
aq:
	mM = m.G1
	if mM == 0 {
		goto ar
	}
	b9 = e7
as:
	mO = m.G1
	if mO == 0 {
		goto at
	}
	ca = a9
	cb = b9
	cc = a8
au:
	mP = m.G1
	if cb != 0 {
		goto av
	}
	hR = 1
aw:
	if hR != 0 {
		goto ax
	}
	ff = ca
	ch = cc
ay:
	nv = m.G1
	if nv == 0 {
		goto az
	}
	ci = ff
	h6 = cb
	ab = ch
aA:
	nx = m.G1
	if nx == 0 {
		goto aB
	}
	cj = h6
aC:
	nz = m.G1
	if nz == 0 {
		goto aD
	}
	aB = ci
	fi = cj
aE:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(u == 3) != 0 {
		goto aF
	}
	fo = A
aG:
	oo = m.G1
	if oo == 0 {
		goto aH
	}
	cq = fo
	fp = fi
aI:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(u == 4) != 0 {
		goto aJ
	}
	cC = aB
aK:
	pj = m.G1
	if pj == 0 {
		goto aL
	}
	cD = cC
	x = cq
	iE = fp
aM:
	pk = m.G1
	if pk == 0 {
		goto aN
	}
	cE = iE
aO:
	pm = m.G1
	if pm == 0 {
		goto aP
	}
	cF = cD
aQ:
	pn = m.G1
	if pn|cF != 0 {
		goto aR
	}
	cH = x >> 1
aS:
	pS = m.G1
	if pS == 0 {
		goto aT
	}
	cJ = cH
aU:
	pU = m.G1
	if pU == 0 {
		goto aV
	}
	cK = cE
aW:
	pW = m.G1
	if pW == 0 {
		goto aX
	}
	cL = cJ
	cM = cK
	cN = ab
aY:
	pX = m.G1
	if cM != 0 {
		goto aZ
	}
	iP = 1
a0:
	if iP != 0 {
		goto a1
	}
	fB = cL
	cS = cN
a2:
	qD = m.G1
	if qD == 0 {
		goto a3
	}
	N = fB
	i4 = cM
	ao = cS
a4:
	qF = m.G1
	if qF == 0 {
		goto a5
	}
	cT = N
	cU = i4
	cV = ao
a6:
	qL = m.G1
	if cU != 0 {
		goto a7
	}
	jc = 1
a8:
	if jc != 0 {
		goto a9
	}
	fJ = cT
	c0 = cV
ba:
	rr = m.G1
	if rr == 0 {
		goto bb
	}
	aI = p
	bk = fJ
	bl = x
	bm = cU
	bn = c0
	bo = w
	bp = v
m:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(u == 8) != 0 {
		goto bc
	}
bd:
	rv = m.G1
	if rv == 0 {
		goto be
	}
	jr = aI
	fK = bk
	fL = bl
	fM = bm
	fN = bn
	fO = bo
	fP = bp
bf:
	rw = m.G1
	if rw == 0 {
		goto bg
	}
	c1 = jr
bh:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(u == 9) != 0 {
		goto bi
	}
bj:
	rA = m.G1
	if rA == 0 {
		goto bk
	}
	js = c1
	fQ = fK
	fR = fL
	fS = fM
	fT = fN
	fU = fO
	fV = fP
bl:
	rB = m.G1
	if rB == 0 {
		goto bm
	}
	c2 = js
bn:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(u == 10) != 0 {
		goto bo
	}
bp:
	rF = m.G1
	if rF == 0 {
		goto bq
	}
	jt = c2
	fW = fQ
	fX = fR
	fY = fS
	fZ = fT
	f0 = fU
	f1 = fV
br:
	rG = m.G1
	if rG == 0 {
		goto bs
	}
	c3 = jt
bt:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(u == 11) != 0 {
		goto bu
	}
bv:
	rK = m.G1
	if rK == 0 {
		goto bw
	}
	ju = c3
	f2 = fW
	f3 = fX
	f4 = fY
	f5 = fZ
	f6 = f0
	f7 = f1
bx:
	rL = m.G1
	if rL == 0 {
		goto by
	}
	c4 = ju
bz:
	rN = m.G1
	if base.B2i32(rN == 0)|base.B2i32(u == 12) != 0 {
		goto bA
	}
bB:
	rP = m.G1
	if rP == 0 {
		goto bC
	}
	jv = c4
	f8 = f2
	f9 = f3
	ga = f4
	gb = f5
	gc = o
	gd = u
	ge = f6
	gf = f7
	gg = t
bD:
	rQ = m.G1
	if rQ == 0 {
		goto bE
	}
	c5 = jv
bF:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(gd == 13) != 0 {
		goto bG
	}
bH:
	rU = m.G1
	if rU == 0 {
		goto bI
	}
	jw = c5
	gh = f8
	gi = f9
	gj = ga
	gk = gb
	gl = gc
	gm = gd
	gn = ge
	gp = gf
	gq = gg
bJ:
	rV = m.G1
	if rV == 0 {
		goto bK
	}
	c6 = jw
bL:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(gm == 14) != 0 {
		goto bM
	}
bN:
	rZ = m.G1
	if rZ == 0 {
		goto bO
	}
	jx = c6
	gr = gh
	gs = gi
	gt = gj
	gu = gk
	gv = gl
	gw = gm
	gx = gn
	gy = gp
	gz = gq
bP:
	r0 = m.G1
	if r0 == 0 {
		goto bQ
	}
	c7 = jx
bR:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(gw == 15) != 0 {
		goto bS
	}
bT:
	r4 = m.G1
	if r4 == 0 {
		goto bU
	}
	c8 = c7
	bq = gr
	c9 = gs
	da = gt
	db = gu
	br = gv
	dc = gw
	dd = gx
	de = gy
	df = gz
n:
	r5 = m.G1
	if r5 == 0 {
		goto bV
	}
bW:
	P = c8
	O = bq
	G = c9
	jy = da
	jz = db
	c = br
	s = dc
	J = dd
	q = de
	r = df
bX:
	r6 = m.G1
	if r6 == 0 {
		goto bY
	}
	gA = jy
bZ:
	r7 = m.G1
	if r7 == 0 {
		goto b0
	}
	X = gA
	C = jz
b1:
	r9 = m.G1
	if r9 == 0 {
		goto b2
	}
	dg = G
b3:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(s == 16) != 0 {
		goto b4
	}
	dh = dg
b5:
	sd = m.G1
	if sd == 0 {
		goto b6
	}
	di = X
b7:
	sf = m.G1
	if sf == 0 {
		goto b8
	}
	dj = P
	dk = dh
b9:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(s == 17) != 0 {
		goto ca
	}
	gD = O
cb:
	sk = m.G1
	if sk == 0 {
		goto cc
	}
	dl = dj
	bs = gD
	dm = dk
cd:
	sl = m.G1
	if sl == 0 {
		goto ce
	}
	dn = di
cf:
	sn = m.G1
	if sn == 0 {
		goto cg
	}
	do = dl
	dp = dm
ch:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(s == 18) != 0 {
		goto ci
	}
	gE = bs
cj:
	ss = m.G1
	if ss == 0 {
		goto ck
	}
	dq = do
	bt = gE
	dr = dp
cl:
	st = m.G1
	if st == 0 {
		goto cm
	}
	ds = dn
cn:
	sv = m.G1
	if sv == 0 {
		goto co
	}
	dt = dq
	du = dr
cp:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(s == 19) != 0 {
		goto cq
	}
	gF = bt
cr:
	sA = m.G1
	if sA == 0 {
		goto cs
	}
	dv = dt
	bu = gF
	gG = du
ct:
	sB = m.G1
	if sB == 0 {
		goto cu
	}
	dw = gG
	dx = ds
cv:
	sC = m.G1
	if sC == 0 {
		goto cw
	}
	dy = dv
	dz = dw
cx:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(s == 20) != 0 {
		goto cy
	}
	gH = bu
cz:
	sH = m.G1
	if sH == 0 {
		goto cA
	}
	jH = dy
	gI = gH
	gJ = dz
cB:
	sI = m.G1
	if sI == 0 {
		goto cC
	}
	dA = jH
cD:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(s == 21) != 0 {
		goto cE
	}
cF:
	sN = m.G1
	if sN == 0 {
		goto cG
	}
	ac = dA
	T = gI
	B = gJ
	jI = dx
cH:
	sO = m.G1
	if sO == 0 {
		goto cI
	}
	dC = jI
	H = C
	aJ = J
cJ:
	sT = m.G1
	if sT == 0 {
		goto cK
	}
	aK = ac
	dD = B
	gP = dC
	dE = aJ
cL:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(s == 22) != 0 {
		goto cM
	}
	dF = dD
cN:
	s3 = m.G1
	if s3 == 0 {
		goto cO
	}
	dG = gP
cP:
	s5 = m.G1
	if base.B2i32(s5 == 0)|base.B2i32(s == 23) != 0 {
		goto cQ
	}
	gQ = T
cR:
	s8 = m.G1
	if s8 == 0 {
		goto cS
	}
	E = aK
	D = gQ
	y = dF
	aq = dG
	ar = dE
c:
	s9 = m.G1
	if base.B2i32(s9 == 0)|base.B2i32(s == 24) != 0 {
		goto cT
	}
	gW = H
cU:
	tW = m.G1
	if tW == 0 {
		goto cV
	}
	dN = aq
	Q = gW
	Y = ar
cW:
	t0 = m.G1
	if t0 == 0 {
		goto cX
	}
	dO = dN
cY:
	t1 = m.G1
	if t1 == 0 {
		goto cZ
	}
	dP = dO
c0:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(s == 25) != 0 {
		goto c1
	}
	dX = dP
c2:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(s == 26) != 0 {
		goto c3
	}
	ad = Q
c4:
	vj = m.G1
	if vj == 0 {
		goto c5
	}
	dZ = dX
c6:
	vk = m.G1
	if base.B2i32(vk == 0)|base.B2i32(s == 27) != 0 {
		goto c7
	}
	g8 = Y
c8:
	vR = m.G1
	if vR == 0 {
		d2 = dZ
		d3 = ad
		Z = g8
		goto o
	}
	bG = dZ
	aM = ad
	bH = g8
p:
	vS = m.G1
	if base.B2i32(vS == 0)|base.B2i32(s == 28) != 0 {
		goto c9
	}
	kB = bH
da:
	d2 = bG
	d3 = aM
	Z = kB
o:
	vV = m.G1
	if vV == 0 {
		goto db
	}
	d5 = y
	bI = d2
	d6 = d3
dc:
	vZ = m.G1
	if bI != 0 {
		goto dd
	}
	kF = 1
de:
	if kF != 0 {
		goto df
	}
	au = d6
dg:
	v3 = m.G1
	if v3 == 0 {
		goto dh
	}
	d7 = d5
di:
	v5 = m.G1
	if base.B2i32(v5 == 0)|base.B2i32(s == 30) != 0 {
		goto dj
	}
	ej = d7
dk:
	wY = m.G1
	if wY == 0 {
		goto dl
	}
	ek = ej
	hd = bI
dm:
	w0 = m.G1
	if base.B2i32(w0 == 0)|base.B2i32(s == 31) != 0 {
		goto dn
	}
	bN = ek
do:
	w3 = m.G1
	if w3 == 0 {
		goto dp
	}
	el = E
	em = hd
dq:
	w5 = m.G1
	if base.B2i32(w5 == 0)|base.B2i32(s == 32) != 0 {
		goto dr
	}
	he = D
ds:
	w8 = m.G1
	if w8 == 0 {
		goto dt
	}
	ae = el
	R = he
	bO = bN
	hf = em
	af = au
	av = Z
du:
	w9 = m.G1
	if w9 == 0 {
		goto dv
	}
dw:
	xa = m.G1
	if base.B2i32(xa == 0)|base.B2i32(s == 33) != 0 {
		goto dx
	}
	hl = bO
dy:
	xX = m.G1
	if xX == 0 {
		goto dz
	}
	et = hl
	hn = hf
dA:
	xY = m.G1
	if xY == 0 {
		goto dB
	}
	ho = et
dC:
	xZ = m.G1
	if base.B2i32(xZ == 0)|base.B2i32(s == 34) != 0 {
		goto dD
	}
	lf = R
dE:
	z = lf
	eu = ho
q:
	x2 = m.G1
	if x2 != 0 {
		goto dF
	}
	hp = base.B2i32(z&1 == 0)
dG:
	x3 = m.G1
	if x3 == 0 {
		goto dH
	}
	lj = hp
	lk = hn
	ll = af
	lm = av
	aw = q
	ex = r
dI:
	ag = lj
	ln = lk
	bS = ll
	ax = lm
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x6 = m.G1
	if x6 == 0 {
		goto dK
	}
	ey = ln
dL:
	ya = m.G1
	if base.B2i32(ya == 0)|base.B2i32(s == 35) != 0 {
		goto dM
	}
	ez = ey
dN:
	yd = m.G1
	if yd == 0 {
		goto dO
	}
	eA = ez
	aS = ax
r:
	ye = m.G1
	if ye == 0 {
		goto dP
	}
	lx = ag
	ly = eA
	lz = bS
dQ:
	ay = lx
	bT = ly
	aT = lz
	ah = aS
	ai = aw
	aj = ex
g:
	yg = m.G1
	if yg == 0 {
		goto dR
	}
	eB = bT
dS:
	yi = m.G1
	if base.B2i32(yi == 0)|base.B2i32(s == 36) != 0 {
		goto dT
	}
	az = aT
dU:
	zb = m.G1
	if zb == 0 {
		goto dV
	}
	eN = ay
	hv = eB
dW:
	zc = m.G1
	if base.B2i32(zc == 0)|base.B2i32(s == 37) != 0 {
		goto dX
	}
	bY = eN
dY:
	zf = m.G1
	if zf == 0 {
		goto dZ
	}
	eO = ae
	eP = hv
d0:
	zh = m.G1
	if base.B2i32(zh == 0)|base.B2i32(s == 38) != 0 {
		goto d1
	}
	hw = z
d2:
	zk = m.G1
	if zk == 0 {
		goto d3
	}
	bZ = eO
	aX = hw
	b0 = bY
	eQ = eP
	aY = az
	aZ = ah
	a0 = ai
	a1 = aj
s:
	zl = m.G1
	if base.B2i32(zl == 0)|base.B2i32(s == 39) != 0 {
		goto d4
	}
	a2 = b0
d5:
	zS = m.G1
	if zS == 0 {
		goto d6
	}
	eR = bZ
	hx = eQ
d7:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(s == 40) != 0 {
		goto d8
	}
d9:
	zW = m.G1
	if zW == 0 {
		goto ea
	}
	eS = eR
	eT = aX
	b1 = a2
	eU = hx
	eV = aY
	eW = aZ
	eX = a0
	eY = a1
t:
	zX = m.G1
	if base.B2i32(zX == 0)|base.B2i32(s == 41) != 0 {
		goto eb
	}
	l5 = b1
ec:
	hy = eS
	eZ = eT
	hz = l5
	l6 = eU
	hA = eV
	l7 = eW
	l8 = eX
	l9 = eY
ed:
	z0 = m.G1
	if z0 == 0 {
		goto ee
	}
	hB = hy
	hC = l6
ef:
	z2 = m.G1
	if base.B2i32(z2 == 0)|base.B2i32(s == 42) != 0 {
		goto eg
	}
	mb = eZ
eh:
	z5 = m.G1
	if z5 == 0 {
		goto ei
	}
ej:
	K = hA
	F = c
b:
	z6 = m.G1
	if z6 == 0 {
		goto ek
	}
	mc = K
el:
	b2 = mc
	b3 = F
h:
	z7 = m.G1
	if z7 == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 36
	mh = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(W)))
	mj = *(*int32)(unsafe.Add(a, uint32(W)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ml = *(*int32)(unsafe.Add(a, uint32(W)+16))
	mm = *(*int32)(unsafe.Add(a, uint32(W)+20))
	mn = *(*int32)(unsafe.Add(a, uint32(W)+24))
	mo = *(*int32)(unsafe.Add(a, uint32(W)+28))
	mp = *(*int32)(unsafe.Add(a, uint32(W)+32))
	mq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	L = mi
	I = mq
	A = mj
	hD = mk
	a3 = ml
	hE = mm
	a4 = mn
	a5 = mo
	t = mp
	goto aa
a:
	z8 = m.G2
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	*(*int32)(unsafe.Add(a, uint32(z9))) = n
	Aa = m.G2
	Ab = m.G2
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = Ac + 4
	Ad = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = l
	Ae = m.G2
	Af = m.G2
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Ag + 36
	m.StepsLeft = b
	return 0
ab:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 4
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	u = mx
	goto ac
ad:
	mz = m.G0
	a6 = mz - 80
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(a6)+56)) = A
	b4 = base.B2i32(L == 0)
	o = a6
	goto ae
af:
	if b4 != 0 {
		aI = L
		bk = I
		bl = A
		bm = b4
		bn = a3
		bo = a4
		bp = a5
		goto m
	}
	hF = L & 3
	if hF != 0 {
		aI = L
		bk = I
		bl = A
		bm = hF
		bn = a3
		bo = a4
		bp = a5
		goto m
	}
	hG = *(*int32)(unsafe.Add(a, uint32(L)))
	mB = base.B2i32(hG&31 != 12)
	if hG&31 != 12 {
		aI = L
		bk = I
		bl = A
		bm = mB
		bn = a3
		bo = a4
		bp = a5
		goto m
	}
	hH = *(*int32)(unsafe.Add(a, uint32(L+16)))
	hI = hH & -2
	b5 = hI
	e0 = hI
	b6 = hH
	goto ag
ah:
	a7 = e0
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = base.B2i32(a7 == 18066108)
	if a7 == 18066108 {
		hL = a7
		v = hJ
		goto am
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a7+52)))
	if e1 != 0 {
		a7 = e1
		goto en
	}
	e2 = e1
	e3 = hJ
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3913(m, b5, 18066108)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		d = L
		e = I
		f = A
		g = b5
		h = e2
		i = o
		j = b6
		k = e3
		l = t
		n = 0
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	hM = L + 20
	if b6&1 == 0 {
		goto eo
	}
	e4 = hM
ep:
	if I == 0 {
		goto u
	}
	if I&3 != 0 {
		goto u
	}
	mI = *(*int32)(unsafe.Add(a, uint32(I)))
	b7 = mI & 31
eq:
	e5 = 1
	e6 = b7 - 7
	switch e6 {
	case 0, 4, 14:
		P = e4
		O = I
		G = A
		jy = e6
		jz = e5
		c = o
		s = u
		J = b7
		q = v
		r = t
		goto bX
	default:
		b2 = e5
		b3 = o
		goto h
	case 13:
		goto er
	}
eo:
	mH = *(*int32)(unsafe.Add(a, uint32(hM)))
	e4 = mH
	goto ep
u:
	hN = base.I32_rotl(I, int32(31))
	if 5 < uint32(hN) {
		goto es
	}
	if int32(base.Ui32(int32(43))>>(uint(hN)%32))&1 != 0 {
		b2 = 1
		b3 = o
		goto h
	}
es:
	b7 = I&1 | 20
	goto eq
er:
	p = e4
	b8 = o + 60
	e7 = e6
	a8 = e5
	w = b7
	goto ao
ap:
	m.StepsLeft = b - 1
	mK = Fn7847(m, b8)
	a = m.M
	b = m.StepsLeft
	hO = 1
	mL = m.G1
	if mL == hO {
		d = p
		e = b8
		f = A
		g = e7
		h = a8
		i = o
		j = w
		k = v
		l = t
		n = hO
		goto a
	}
	a9 = mK
	goto aq
ar:
	if a9 == 0 {
		b2 = a8
		b3 = o
		goto h
	}
	mN = *(*int32)(unsafe.Add(a, _consts[61]))
	b9 = base.B2i32(mN != a9)
	goto as
at:
	if b9 != 0 {
		ci = a9
		h6 = b9
		ab = a8
		goto aA
	}
	e8 = p + 32
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	hP = e9 & 8
	if hP != 0 {
		jr = p
		fK = e9
		fL = A
		fM = hP
		fN = e8
		fO = w
		fP = v
		goto bf
	}
	hQ = e9 | 8
	*(*uint16)(unsafe.Add(a, uint32(e8))) = uint16(hQ)
	ca = hQ
	cb = base.B2i32(A == 2)
	cc = 0
	goto au
av:
	hR = mP
	goto aw
ax:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(u == 2) != 0 {
		goto et
	}
	fe = ca
eu:
	nt = m.G1
	if nt != 0 {
		goto ev
	}
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(p+32))))
	h4 = fe << 4 & 16
	h5 = nu
ew:
	ff = h5
	ch = h4
	goto ay
et:
	fa = 0
	mR = m.G1
	if mR == 2 {
		goto ex
	}
	aA = A
	ce = 16804447
	hS = fa
	hT = fa
ey:
	m0 = m.G1
	if m0 == 2 {
		goto ez
	}
	fb = fa
eA:
	m7 = m.G1
	if m7 == 0 {
		goto eB
	}
	ba = hS
	am = hT
eC:
	m9 = m.G1
	if m9 == 0 {
		goto eD
	}
	na = m.G1
	hV = 0
	if base.B2i32(na == hV)|base.B2i32(fb == hV) != 0 {
		goto eE
	}
eF:
	nc = m.G1
	if nc != 0 {
		goto eG
	}
	hW = base.B2i32(aA != 2)
eH:
	cf = hW
v:
	nd = m.G1
	if nd == 0 {
		goto eI
	}
	hX = cf
eJ:
	ne = m.G1
	if ne == 0 {
		goto eK
	}
	fc = aA
	fd = ce
eL:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(fb == 1) != 0 {
		goto eM
	}
eN:
	ni = m.G1
	if ni == 0 {
		goto eO
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ns = m.G1
	if ns == 1 {
		d = p
		e = ca
		f = A
		g = cb
		h = cc
		i = o
		j = w
		k = v
		l = t
		n = 2
		goto a
	}
	fe = h3
	goto eu
ex:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 16
	mV = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(cd)))
	mX = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aA = mW
	ce = mX
	hS = mZ
	hT = mY
	goto ey
x:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = h2
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = hZ
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = h1
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 16
	h3 = 0
	goto w
ez:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	fb = m6
	goto eA
eB:
	m8 = m.G0
	hU = m8 - 32
	m.G0 = hU
	ba = 1
	am = hU
	goto eC
eD:
	switch aA {
	case 0:
		goto eP
	default:
	case 6:
		cf = ba
		goto v
	}
	hX = ba
	goto eJ
eP:
	cf = 0
	goto v
eE:
	m.StepsLeft = b - 1
	Fn3900(m, 17968656, am)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		hZ = aA
		h0 = ce
		h1 = ba
		h2 = 0
		goto x
	}
	goto eF
eG:
	hW = ba
	goto eH
eI:
	m.G0 = am + 32
	h3 = cf
	goto w
eK:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = aA
	nf = *(*int32)(unsafe.Add(a, _consts[22]))
	fc = nf
	fd = am + 16
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn3887(m, fc, 17968656, fd)
	a = m.M
	b = m.StepsLeft
	hY = 1
	nh = m.G1
	if nh == hY {
		hZ = fc
		h0 = fd
		h1 = hX
		h2 = hY
		goto x
	}
	goto eN
eO:
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	h4 = cc
	h5 = fe
	goto ew
az:
	nw = ch | ff&65519
	*(*uint16)(unsafe.Add(a, uint32(p+32))) = uint16(nw)
	K = ch
	F = o
	goto b
aB:
	ny = *(*int32)(unsafe.Add(a, _consts[62]))
	cj = base.B2i32(ny != ci)
	goto aC
aD:
	if cj != 0 {
		cD = ci
		x = A
		iE = cj
		goto aM
	}
	fg = p + 32
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	fh = nA & 128
	if fh != 0 {
		js = p
		fQ = fg
		fR = A
		fS = fh
		fT = ab
		fU = w
		fV = v
		goto bl
	}
	aB = fg
	fi = fh
	goto aE
aF:
	fj = 0
	nC = m.G1
	if nC == 2 {
		goto eQ
	}
	S = A
	h7 = fj
	h8 = fj
eR:
	nK = m.G1
	if nK == 2 {
		goto eS
	}
	bb = fj
eT:
	nR = m.G1
	if nR == 0 {
		goto eU
	}
	ck = h7
	aC = h8
eV:
	nT = m.G1
	if nT == 0 {
		goto eW
	}
	bc = ck
eX:
	nW = m.G1
	if bc != 0 {
		goto eY
	}
	ia = 1
eZ:
	if ia != 0 {
		goto e0
	}
	bd = bc
e1:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(bb == 1) != 0 {
		goto e2
	}
	fm = S
e3:
	n4 = m.G1
	if n4 == 0 {
		goto e4
	}
	cl = fm
e5:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(bb == 2) != 0 {
		goto e6
	}
	ie = cl
e7:
	n8 = m.G1
	if n8 == 0 {
		goto e8
	}
	ig = ie
e9:
	cm = ig
	ih = bd
fa:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(bb == 3) != 0 {
		goto fb
	}
	ii = cm
fc:
	od = m.G1
	if od == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	on = m.G1
	if on == 1 {
		d = p
		e = aB
		f = A
		g = fi
		h = ab
		i = o
		j = w
		k = v
		l = t
		n = 3
		goto a
	}
	fo = ij
	goto aG
eQ:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 12
	nG = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(fk)))
	nI = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	S = nH
	h7 = nJ
	h8 = nI
	goto eR
i:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = cp
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = cn
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(fn)+8)) = aC
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 12
	ij = 0
	goto y
eS:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 4
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	bb = nQ
	goto eT
eU:
	nS = m.G0
	h9 = nS - 16
	m.G0 = h9
	ck = base.B2i32(S == 0)
	aC = h9
	goto eV
eW:
	if ck != 0 {
		goto z
	}
	if S&3 != 0 {
		goto z
	}
	nU = *(*int32)(unsafe.Add(a, uint32(S)))
	if nU&31 == 5 {
		cm = S
		ih = ck
		goto fa
	}
z:
	nV = *(*int32)(unsafe.Add(a, _consts[63]))
	bc = nV
	goto eX
eY:
	ia = nW
	goto eZ
e0:
	nX = m.G1
	ib = 0
	if base.B2i32(nX == ib)|base.B2i32(bb == ib) != 0 {
		goto fe
	}
	fl = bc
ff:
	n0 = m.G1
	if n0 == 0 {
		goto fg
	}
fh:
	bd = fl
	goto e1
fe:
	m.StepsLeft = b - 1
	nY = Fn7829(m, 16855526, 7)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		cn = S
		co = bc
		cp = 0
		goto i
	}
	fl = nY
	goto ff
fg:
	*(*int32)(unsafe.Add(a, _consts[63])) = fl
	goto fh
e2:
	ic = 0
	m.StepsLeft = b - 1
	n2 = Fn8654(m, S, bd, ic, ic, S)
	a = m.M
	b = m.StepsLeft
	id = 1
	n3 = m.G1
	if n3 == id {
		cn = S
		co = bd
		cp = id
		goto i
	}
	fm = n2
	goto e3
e4:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = fm
	cl = aC + 12
	goto e5
e6:
	m.StepsLeft = b - 1
	n6 = Fn7496(m, cl)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		cn = cl
		co = bd
		cp = 2
		goto i
	}
	ie = n6
	goto e7
e8:
	n9 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	ig = n9
	goto e9
fb:
	m.StepsLeft = b - 1
	ob = Fn4177(m, cm)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		cn = cm
		co = ih
		cp = 3
		goto i
	}
	ii = ob
	goto fc
fd:
	m.G0 = aC + 16
	ij = ii
	goto y
aH:
	ik = o + 56
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = ik
	*(*int32)(unsafe.Add(a, uint32(ik))) = fo
	il = *(*int32)(unsafe.Add(a, uint32(o)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = il
	op = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	im = op | 128
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(im)
	cq = il
	fp = im
	goto aI
aJ:
	cr = 0
	or = m.G1
	if or == 2 {
		goto fi
	}
	be = cq
	in = cr
	io = cr
	ct = cr
fj:
	oA = m.G1
	if oA == 2 {
		goto fk
	}
	aD = cr
fl:
	oH = m.G1
	if oH == 0 {
		goto fm
	}
	cv = in
	aE = io
fn:
	oJ = m.G1
	ip = 0
	if base.B2i32(oJ == ip)|base.B2i32(aD == ip) != 0 {
		goto fo
	}
	iq = cv
fp:
	oM = m.G1
	oN = m.G1
	if oN != 0 {
		goto fq
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	oO = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = 127
	it = int32(uint32(oO)>>22) & is
	cw = it
	aF = ir
	iu = base.B2i32(it != is)
fr:
	if iu != 0 {
		goto fs
	}
	iv = 1
ft:
	if iv != 0 {
		goto fu
	}
	fq = cw
fv:
	oS = m.G1
	if oS == 0 {
		goto fw
	}
	cx = fq
fx:
	oV = m.G1
	if oV == 0 {
		goto fy
	}
	cy = cx
fz:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(aD == 2) != 0 {
		goto fA
	}
	iy = cy
fB:
	o0 = m.G1
	if o0 == 0 {
		goto fC
	}
	cz = iy
	cA = aF
fD:
	o1 = m.G1
	if cA != 0 {
		goto fE
	}
	iA = 1
fF:
	if iA != 0 {
		goto fG
	}
	fr = cz
fH:
	o5 = m.G1
	if o5 == 0 {
		goto fI
	}
	iC = fr
	fs = cA
fJ:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(aD == 4) != 0 {
		goto fK
	}
fL:
	o8 = m.G1
	if o8 == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	pi = m.G1
	if pi == 1 {
		d = p
		e = aB
		f = cq
		g = fp
		h = ab
		i = o
		j = w
		k = v
		l = t
		n = 4
		goto a
	}
	cC = iD
	goto aK
fi:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 16
	ov = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(cs)))
	ox = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	oz = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	be = ow
	in = oz
	io = ox
	ct = oy
	goto fj
d:
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = bh
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 4
	pe = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = be
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = bg
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 16
	iD = 0
	goto A
fk:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 4
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	aD = oG
	goto fl
fm:
	oI = m.G0
	cu = oI - 16
	m.G0 = cu
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = be
	cv = cu + 12
	aE = cu
	goto fn
fo:
	m.StepsLeft = b - 1
	oK = Fn7496(m, cv)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		bf = cv
		bg = ct
		bh = 0
		goto d
	}
	iq = oK
	goto fp
fq:
	cw = iq
	aF = ct
	iu = ct
	goto fr
fs:
	iv = oM
	goto ft
fu:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(aD == 1) != 0 {
		goto fN
	}
	ix = cw
fO:
	fq = ix
	goto fv
fN:
	m.StepsLeft = b - 1
	oQ = Fn3462(m, aF)
	a = m.M
	b = m.StepsLeft
	iw = 1
	oR = m.G1
	if oR == iw {
		bf = cw
		bg = aF
		bh = iw
		goto d
	}
	ix = oQ
	goto fO
fw:
	m.StepsLeft = b - 1
	oT = Fn3469(m, fq)
	a = m.M
	b = m.StepsLeft
	oU = *(*int32)(unsafe.Add(a, uint32(oT+12)))
	cx = base.B2i32(2 <= oU)
	goto fx
fy:
	if cx != 0 {
		iC = cx
		fs = aF
		goto fJ
	}
	oW = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	cy = oW
	goto fz
fA:
	m.StepsLeft = b - 1
	oY = Fn7503(m, cy)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		bf = cy
		bg = aF
		bh = 2
		goto d
	}
	iy = oY
	goto fB
fC:
	iz = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	cz = iz
	cA = base.B2i32(iz != be)
	goto fD
fE:
	iA = o1
	goto fF
fG:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(aD == 3) != 0 {
		goto fP
	}
	iB = cz
fQ:
	fr = iB
	goto fH
fP:
	m.StepsLeft = b - 1
	o3 = Fn7450(m, be)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		bf = cz
		bg = cA
		bh = 3
		goto d
	}
	iB = o3
	goto fQ
fI:
	m.G0 = aE + 16
	iD = fr
	goto A
fK:
	m.StepsLeft = b - 1
	Fn7415(m, fs)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		bf = iC
		bg = fs
		bh = 4
		goto d
	}
	goto fL
fM:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+92))) = cC
	K = ab
	F = o
	goto b
aN:
	pl = *(*int32)(unsafe.Add(a, _consts[64]))
	cE = base.B2i32(pl != cD)
	goto aO
aP:
	if cE != 0 {
		cJ = cD
		goto aU
	}
	cF = base.B2i32(x&1 == 0)
	goto aQ
aR:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(u == 5) != 0 {
		goto fR
	}
	iK = cF
fS:
	cH = iK
	goto aS
fR:
	pp = m.G1
	if pp == 2 {
		goto fT
	}
	cG = x
fU:
	pw = m.G1
	px = m.G1
	if px == 2 {
		goto fV
	}
	iF = 0
fW:
	if base.B2i32(pw == 0)|base.B2i32(iF == 0) != 0 {
		goto fX
	}
	iH = cG
fY:
	pG = m.G1
	if pG == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	pR = m.G1
	if pR == 1 {
		d = p
		e = cF
		f = x
		g = cE
		h = ab
		i = o
		j = w
		k = v
		l = t
		n = 5
		goto a
	}
	iK = iJ
	goto fS
fT:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 4
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	cG = pv
	goto fU
f0:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = iG
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	iI = 4
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + iI
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = cG
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + iI
	iJ = 0
	goto B
fV:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 4
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	iF = pD
	goto fW
fX:
	iG = 0
	m.StepsLeft = b - 1
	pE = Fn5817(m, cG, iG)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		goto f0
	}
	iH = pE
	goto fY
fZ:
	iJ = iH
	goto B
aT:
	ft = p + 32
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(ft))))
	iL = cI & 4
	if iL != 0 {
		jt = p
		fW = cH
		fX = ft
		fY = iL
		fZ = cI
		f0 = w
		f1 = v
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(p+52))) = cH
	pT = cI | 4
	*(*uint16)(unsafe.Add(a, uint32(ft))) = uint16(pT)
	K = cI
	F = o
	goto b
aV:
	pV = *(*int32)(unsafe.Add(a, _consts[65]))
	cK = base.B2i32(pV != cJ)
	goto aW
aX:
	if cK != 0 {
		N = cJ
		i4 = cK
		ao = ab
		goto a4
	}
	iM = 32
	fu = p + iM
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(fu))))
	iN = fv & iM
	if iN != 0 {
		ju = p
		f2 = fv
		f3 = x
		f4 = iN
		f5 = fu
		f6 = w
		f7 = v
		goto bx
	}
	iO = fv | 32
	*(*uint16)(unsafe.Add(a, uint32(fu))) = uint16(iO)
	cL = iO
	cM = base.B2i32(x == 2)
	cN = 0
	goto aY
aZ:
	iP = pX
	goto a0
a1:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(u == 6) != 0 {
		goto f1
	}
	fA = cL
f2:
	qB = m.G1
	if qB != 0 {
		goto f3
	}
	qC = int32(*(*uint16)(unsafe.Add(a, uint32(p+32))))
	i2 = fA << 6 & 64
	i3 = qC
f4:
	fB = i3
	cS = i2
	goto a2
f1:
	fw = 0
	pZ = m.G1
	if pZ == 2 {
		goto f5
	}
	aG = x
	cP = 16804463
	iQ = fw
	iR = fw
f6:
	p8 = m.G1
	if p8 == 2 {
		goto f7
	}
	fx = fw
f8:
	qf = m.G1
	if qf == 0 {
		goto f9
	}
	bi = iQ
	an = iR
ga:
	qh = m.G1
	if qh == 0 {
		goto gb
	}
	qi = m.G1
	iT = 0
	if base.B2i32(qi == iT)|base.B2i32(fx == iT) != 0 {
		goto gc
	}
gd:
	qk = m.G1
	if qk != 0 {
		goto ge
	}
	iU = base.B2i32(aG != 2)
gf:
	cQ = iU
C:
	ql = m.G1
	if ql == 0 {
		goto gg
	}
	iV = cQ
gh:
	qm = m.G1
	if qm == 0 {
		goto gi
	}
	fy = aG
	fz = cP
gj:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(fx == 1) != 0 {
		goto gk
	}
gl:
	qq = m.G1
	if qq == 0 {
		goto gm
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qA = m.G1
	if qA == 1 {
		d = p
		e = cL
		f = x
		g = cM
		h = cN
		i = o
		j = w
		k = v
		l = t
		n = 6
		goto a
	}
	fA = i1
	goto f2
f5:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 16
	p3 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(p3)))
	p4 = *(*int32)(unsafe.Add(a, uint32(cO)))
	p5 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	p6 = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	p7 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aG = p4
	cP = p5
	iQ = p7
	iR = p6
	goto f6
E:
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = i0
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + 4
	qw = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = iX
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = iY
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = iZ
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + 16
	i1 = 0
	goto D
f7:
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb - 4
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	fx = qe
	goto f8
f9:
	qg = m.G0
	iS = qg - 32
	m.G0 = iS
	bi = 1
	an = iS
	goto ga
gb:
	switch aG {
	case 0:
		goto gn
	default:
	case 6:
		cQ = bi
		goto C
	}
	iV = bi
	goto gh
gn:
	cQ = 0
	goto C
gc:
	m.StepsLeft = b - 1
	Fn3900(m, 17968656, an)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		iX = aG
		iY = cP
		iZ = bi
		i0 = 0
		goto E
	}
	goto gd
ge:
	iU = bi
	goto gf
gg:
	m.G0 = an + 32
	i1 = cQ
	goto D
gi:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = aG
	qn = *(*int32)(unsafe.Add(a, _consts[22]))
	fy = qn
	fz = an + 16
	goto gj
gk:
	m.StepsLeft = b - 1
	Fn3887(m, fy, 17968656, fz)
	a = m.M
	b = m.StepsLeft
	iW = 1
	qp = m.G1
	if qp == iW {
		iX = fy
		iY = fz
		iZ = iV
		i0 = iW
		goto E
	}
	goto gl
gm:
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	i2 = cN
	i3 = fA
	goto f4
a3:
	qE = cS | fB&65471
	*(*uint16)(unsafe.Add(a, uint32(p+32))) = uint16(qE)
	K = cS
	F = o
	goto b
a5:
	qG = *(*int32)(unsafe.Add(a, _consts[66]))
	i5 = base.B2i32(qG != N)
	if i5 == 0 {
		goto gp
	}
	qH = *(*int32)(unsafe.Add(a, _consts[67]))
	i6 = base.B2i32(qH != N)
	if i6 == 0 {
		goto gq
	}
	qI = *(*int32)(unsafe.Add(a, _consts[68]))
	i7 = base.B2i32(qI != N)
	if i7 == 0 {
		goto gr
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[69]))
	qJ = base.B2i32(i8 == N)
	if i8 == N {
		jv = p
		f8 = N
		f9 = x
		ga = qJ
		gb = ao
		gc = o
		gd = u
		ge = w
		gf = v
		gg = t
		goto bD
	}
	i9 = *(*int32)(unsafe.Add(a, _consts[70]))
	qK = base.B2i32(i9 == N)
	if i9 == N {
		jw = p
		gh = N
		gi = x
		gj = qK
		gk = ao
		gl = o
		gm = u
		gn = w
		gp = v
		gq = t
		goto bJ
	}
	if N != 3617 {
		goto gs
	}
	fC = p + 32
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(fC))))
	ja = fD & 8192
	if ja != 0 {
		jx = p
		gr = fD
		gs = x
		gt = ja
		gu = fC
		gv = o
		gw = u
		gx = w
		gy = v
		gz = t
		goto bP
	}
	jb = fD | 8192
	*(*uint16)(unsafe.Add(a, uint32(fC))) = uint16(jb)
	cT = jb
	cU = base.B2i32(x == 2)
	cV = 0
	goto a6
gp:
	c8 = p
	bq = 1
	c9 = x
	da = i5
	db = ao
	br = o
	dc = u
	dd = w
	de = v
	df = t
	goto n
gq:
	c8 = p
	bq = 3
	c9 = x
	da = i6
	db = ao
	br = o
	dc = u
	dd = w
	de = v
	df = t
	goto n
gr:
	c8 = p
	bq = 5
	c9 = x
	da = i7
	db = ao
	br = o
	dc = u
	dd = w
	de = v
	df = t
	goto n
gs:
	b2 = 1
	b3 = o
	goto h
a7:
	jc = qL
	goto a8
a9:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(u == 7) != 0 {
		goto gt
	}
	fI = cT
gu:
	rp = m.G1
	if rp != 0 {
		goto gv
	}
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(p+32))))
	jp = fI << 12 & 4096
	jq = rq
gw:
	fJ = jq
	c0 = jp
	goto ba
gt:
	fE = 0
	qN = m.G1
	if qN == 2 {
		goto gx
	}
	aH = x
	cX = 16837765
	jd = fE
	je = fE
gy:
	qW = m.G1
	if qW == 2 {
		goto gz
	}
	fF = fE
gA:
	q3 = m.G1
	if q3 == 0 {
		goto gB
	}
	bj = jd
	ap = je
gC:
	q5 = m.G1
	if q5 == 0 {
		goto gD
	}
	q6 = m.G1
	jg = 0
	if base.B2i32(q6 == jg)|base.B2i32(fF == jg) != 0 {
		goto gE
	}
gF:
	q8 = m.G1
	if q8 != 0 {
		goto gG
	}
	jh = base.B2i32(aH != 2)
gH:
	cY = jh
F:
	q9 = m.G1
	if q9 == 0 {
		goto gI
	}
	ji = cY
gJ:
	ra = m.G1
	if ra == 0 {
		goto gK
	}
	fG = aH
	fH = cX
gL:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(fF == 1) != 0 {
		goto gM
	}
gN:
	re = m.G1
	if re == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ro = m.G1
	if ro == 1 {
		d = p
		e = cT
		f = x
		g = cU
		h = cV
		i = o
		j = w
		k = v
		l = t
		n = 7
		goto a
	}
	fI = jo
	goto gu
gx:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 16
	qR = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(qR)))
	qS = *(*int32)(unsafe.Add(a, uint32(cW)))
	qT = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	aH = qS
	cX = qT
	jd = qV
	je = qU
	goto gy
H:
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = jn
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 4
	rk = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jk
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = jm
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn + 16
	jo = 0
	goto G
gz:
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 4
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	fF = q2
	goto gA
gB:
	q4 = m.G0
	jf = q4 - 32
	m.G0 = jf
	bj = 1
	ap = jf
	goto gC
gD:
	switch aH {
	case 0:
		goto gP
	default:
	case 6:
		cY = bj
		goto F
	}
	ji = bj
	goto gJ
gP:
	cY = 0
	goto F
gE:
	m.StepsLeft = b - 1
	Fn3900(m, 17968656, ap)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		jk = aH
		jl = cX
		jm = bj
		jn = 0
		goto H
	}
	goto gF
gG:
	jh = bj
	goto gH
gI:
	m.G0 = ap + 32
	jo = cY
	goto G
gK:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = aH
	rb = *(*int32)(unsafe.Add(a, _consts[22]))
	fG = rb
	fH = ap + 16
	goto gL
gM:
	m.StepsLeft = b - 1
	Fn3887(m, fG, 17968656, fH)
	a = m.M
	b = m.StepsLeft
	jj = 1
	rd = m.G1
	if rd == jj {
		jk = fG
		jl = fH
		jm = ji
		jn = jj
		goto H
	}
	goto gN
gO:
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	jp = cV
	jq = fI
	goto gw
bb:
	rs = c0 | fJ&61439
	*(*uint16)(unsafe.Add(a, uint32(p+32))) = uint16(rs)
	K = c0
	F = o
	goto b
bc:
	m.StepsLeft = b - 1
	Fn3914(m, aI, 16857599)
	a = m.M
	b = m.StepsLeft
	ru = m.G1
	if ru == 1 {
		d = aI
		e = bk
		f = bl
		g = bm
		h = bn
		i = o
		j = bo
		k = bp
		l = t
		n = 8
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	rx = *(*int32)(unsafe.Add(a, _consts[22]))
	c1 = rx
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3887(m, c1, 16888591, 0)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		d = c1
		e = fK
		f = fL
		g = fM
		h = fN
		i = o
		j = fO
		k = fP
		l = t
		n = 9
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	rC = *(*int32)(unsafe.Add(a, _consts[22]))
	c2 = rC
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn3887(m, c2, 16888666, 0)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		d = c2
		e = fQ
		f = fR
		g = fS
		h = fT
		i = o
		j = fU
		k = fV
		l = t
		n = 10
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	rH = *(*int32)(unsafe.Add(a, _consts[22]))
	c3 = rH
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3887(m, c3, 16888728, 0)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		d = c3
		e = fW
		f = fX
		g = fY
		h = fZ
		i = o
		j = f0
		k = f1
		l = t
		n = 11
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	rM = *(*int32)(unsafe.Add(a, _consts[22]))
	c4 = rM
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn3887(m, c4, 16888630, 0)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		d = c4
		e = f2
		f = f3
		g = f4
		h = f5
		i = o
		j = f6
		k = f7
		l = t
		n = 12
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	rR = *(*int32)(unsafe.Add(a, _consts[71]))
	c5 = rR
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn3887(m, c5, 16875248, 0)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		d = c5
		e = f8
		f = f9
		g = ga
		h = gb
		i = gc
		j = ge
		k = gf
		l = gg
		n = 13
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	rW = *(*int32)(unsafe.Add(a, _consts[71]))
	c6 = rW
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn3887(m, c6, 16875292, 0)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		d = c6
		e = gh
		f = gi
		g = gj
		h = gk
		i = gl
		j = gn
		k = gp
		l = gq
		n = 14
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	r1 = *(*int32)(unsafe.Add(a, _consts[22]))
	c7 = r1
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn3887(m, c7, 16888695, 0)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		d = c7
		e = gr
		f = gs
		g = gt
		h = gu
		i = gv
		j = gx
		k = gy
		l = gz
		n = 15
		goto a
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(br)+60)) = bq
	goto bW
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = G
	gA = base.B2i32(G == 0)
	goto bZ
b0:
	if gA != 0 {
		goto I
	}
	if G&3 != 0 {
		goto I
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(G)))
	gC = r8 & 31
gQ:
	X = gC - 5
	C = gC
	goto b1
I:
	gB = base.I32_rotl(G, int32(31))
	if uint32(gB) <= 5 {
		goto gR
	}
gS:
	gC = G&1 | 20
	goto gQ
gR:
	jA = int32(1) << (uint(gB) % 32) & 43
	if jA != 0 {
		bZ = P
		aX = O
		b0 = G
		eQ = jA
		aY = gB
		aZ = J
		a0 = q
		a1 = r
		goto s
	}
	goto gS
b2:
	switch X {
	case 0:
		ae = P
		R = O
		bO = G
		hf = X
		af = C
		av = J
		goto du
	default:
		bZ = P
		aX = O
		b0 = G
		eQ = X
		aY = C
		aZ = J
		a0 = q
		a1 = r
		goto s
	case 2:
		ac = P
		T = O
		B = G
		jI = X
		goto cH
	case 6:
		eS = P
		eT = O
		b1 = G
		eU = X
		eV = C
		eW = J
		eX = q
		eY = r
		goto t
	case 15:
	case 16:
		hy = P
		eZ = O
		hz = G
		l6 = X
		hA = C
		l7 = J
		l8 = q
		l9 = r
		goto ed
	}
	dg = c + 76
	goto b3
b4:
	m.StepsLeft = b - 1
	sb = Fn7847(m, dg)
	a = m.M
	b = m.StepsLeft
	sc = m.G1
	if sc == 1 {
		d = P
		e = O
		f = dg
		g = X
		h = C
		i = c
		j = J
		k = q
		l = r
		n = 16
		goto a
	}
	dh = sb
	goto b5
b6:
	se = *(*int32)(unsafe.Add(a, _consts[72]))
	di = base.B2i32(se != dh)
	goto b7
b8:
	if di != 0 {
		dl = P
		bs = O
		dm = dh
		goto cd
	}
	jB = P + 72
	sg = *(*int32)(unsafe.Add(a, uint32(jB)))
	dj = jB
	dk = sg
	goto b9
ca:
	m.StepsLeft = b - 1
	si = Fn6432(m, dk, O, 2)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		d = dj
		e = O
		f = dk
		g = di
		h = C
		i = c
		j = J
		k = q
		l = r
		n = 17
		goto a
	}
	gD = si
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(dj))) = gD
	K = C
	F = c
	goto b
ce:
	sm = *(*int32)(unsafe.Add(a, _consts[66]))
	dn = base.B2i32(sm != dm)
	goto cf
cg:
	if dn != 0 {
		dq = dl
		bt = bs
		dr = dm
		goto cl
	}
	jC = dl + 68
	so = *(*int32)(unsafe.Add(a, uint32(jC)))
	do = jC
	dp = so
	goto ch
ci:
	jD = 1
	m.StepsLeft = b - 1
	sq = Fn6432(m, dp, bs, jD)
	a = m.M
	b = m.StepsLeft
	sr = m.G1
	if sr == jD {
		d = do
		e = bs
		f = dp
		g = dn
		h = C
		i = c
		j = J
		k = q
		l = r
		n = 18
		goto a
	}
	gE = sq
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(do))) = gE
	K = C
	F = c
	goto b
cm:
	su = *(*int32)(unsafe.Add(a, _consts[67]))
	ds = base.B2i32(su != dr)
	goto cn
co:
	if ds != 0 {
		dv = dq
		bu = bt
		gG = dr
		goto ct
	}
	jE = dq + 68
	sw = *(*int32)(unsafe.Add(a, uint32(jE)))
	dt = jE
	du = sw
	goto cp
cq:
	m.StepsLeft = b - 1
	sy = Fn6432(m, du, bt, 3)
	a = m.M
	b = m.StepsLeft
	sz = m.G1
	if sz == 1 {
		d = dt
		e = bt
		f = du
		g = ds
		h = C
		i = c
		j = J
		k = q
		l = r
		n = 19
		goto a
	}
	gF = sy
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(dt))) = gF
	K = C
	F = c
	goto b
cu:
	jF = *(*int32)(unsafe.Add(a, _consts[68]))
	dw = base.B2i32(jF != gG)
	dx = jF
	goto cv
cw:
	if dw != 0 {
		jH = dv
		gI = bu
		gJ = dw
		goto cB
	}
	jG = dv + 68
	sD = *(*int32)(unsafe.Add(a, uint32(jG)))
	dy = jG
	dz = sD
	goto cx
cy:
	m.StepsLeft = b - 1
	sF = Fn6432(m, dz, bu, 5)
	a = m.M
	b = m.StepsLeft
	sG = m.G1
	if sG == 1 {
		d = dy
		e = bu
		f = dz
		g = dx
		h = C
		i = c
		j = J
		k = q
		l = r
		n = 20
		goto a
	}
	gH = sF
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(dy))) = gH
	K = C
	F = c
	goto b
cC:
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = sJ
	sK = *(*int32)(unsafe.Add(a, _consts[22]))
	dA = sK
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn3887(m, dA, 16993144, c)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		d = dA
		e = gI
		f = gJ
		g = dx
		h = C
		i = c
		j = J
		k = q
		l = r
		n = 21
		goto a
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	jJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if jJ&8192 != 0 {
		goto gT
	}
	sP = *(*int32)(unsafe.Add(a, uint32(B+20)))
	sQ = *(*int32)(unsafe.Add(a, uint32(B+12)))
	jK = sP
	gK = sQ
gU:
	jL = 2
	if gK == 0 {
		dB = jL
		goto J
	}
	if gK <= 0 {
		dB = jL
		goto J
	}
	sR = *(*int32)(unsafe.Add(a, uint32(jK+0)))
	dB = sR
J:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dB
	jM = *(*int32)(unsafe.Add(a, uint32(B)))
	if jM&8192 != 0 {
		goto gV
	}
	sS = *(*int32)(unsafe.Add(a, uint32(B+12)))
	gL = sS
gW:
	dC = base.B2i32(gL != 2)
	H = dB
	aJ = gL
	goto cJ
gT:
	jK = B + 12
	gK = int32(uint32(jJ)>>15) & 127
	goto gU
gV:
	gL = int32(uint32(jM)>>15) & 127
	goto gW
cK:
	if dC != 0 {
		E = ac
		D = T
		y = B
		aq = dC
		ar = aJ
		goto c
	}
	if H&255 != 14 {
		goto gX
	}
gY:
	gM = *(*int32)(unsafe.Add(a, _consts[73]))
	if gM&1 != 0 {
		goto gZ
	}
	m.StepsLeft = b - 1
	sW = Fn7835(m, gM)
	a = m.M
	b = m.StepsLeft
	bv = sW
g0:
	jP = base.B2i32(bv != H)
	if bv != H {
		E = ac
		D = T
		y = B
		aq = jP
		ar = bv
		goto c
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if jQ&8192 != 0 {
		goto g1
	}
	sX = *(*int32)(unsafe.Add(a, uint32(B+20)))
	sY = *(*int32)(unsafe.Add(a, uint32(B+12)))
	jR = sX
	gN = sY
g2:
	jS = 2
	if gN == 0 {
		gO = jS
		goto K
	}
	if gN <= 1 {
		gO = jS
		goto K
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(jR+4)))
	gO = sZ
K:
	aK = ac + 80
	dD = gO
	gP = jP
	dE = bv
	goto cL
gX:
	sU = base.B2i32(H == 0)
	if H == 0 {
		E = ac
		D = T
		y = B
		aq = sU
		ar = aJ
		goto c
	}
	jN = H & 3
	if jN != 0 {
		E = ac
		D = T
		y = B
		aq = jN
		ar = aJ
		goto c
	}
	jO = *(*int32)(unsafe.Add(a, uint32(H)))
	sV = base.B2i32(jO&31 != 20)
	if jO&31 != 20 {
		E = ac
		D = T
		y = B
		aq = sV
		ar = aJ
		goto c
	}
	goto gY
gZ:
	bv = gM<<8 | 14
	goto g0
g1:
	jR = B + 12
	gN = int32(uint32(jQ)>>15) & 127
	goto g2
cM:
	m.StepsLeft = b - 1
	s1 = Fn6433(m, dD)
	a = m.M
	b = m.StepsLeft
	s2 = m.G1
	if s2 == 1 {
		d = aK
		e = T
		f = dD
		g = gP
		h = H
		i = c
		j = dE
		k = q
		l = r
		n = 22
		goto a
	}
	dF = s1
	goto cN
cO:
	s4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	dG = s4
	goto cP
cQ:
	m.StepsLeft = b - 1
	s6 = Fn6432(m, dG, T, dF)
	a = m.M
	b = m.StepsLeft
	s7 = m.G1
	if s7 == 1 {
		d = aK
		e = T
		f = dF
		g = dG
		h = H
		i = c
		j = dE
		k = q
		l = r
		n = 23
		goto a
	}
	gQ = s6
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(aK))) = gQ
	K = H
	F = c
	goto b
cT:
	gR = 0
	ta = m.G1
	if ta == 2 {
		goto g3
	}
	U = H
	jT = gR
	jU = gR
g4:
	ti = m.G1
	if ti == 2 {
		goto g5
	}
	bw = gR
g6:
	tp = m.G1
	if tp == 0 {
		goto g7
	}
	dH = jT
	aL = jU
g8:
	tr = m.G1
	if tr == 0 {
		goto g9
	}
	bx = dH
ha:
	tu = m.G1
	if bx != 0 {
		goto hb
	}
	jW = 1
hc:
	if jW != 0 {
		goto hd
	}
	by = bx
he:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(bw == 1) != 0 {
		goto hf
	}
	gU = U
hg:
	tC = m.G1
	if tC == 0 {
		goto hh
	}
	dI = gU
hi:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(bw == 2) != 0 {
		goto hj
	}
	j0 = dI
hk:
	tG = m.G1
	if tG == 0 {
		goto hl
	}
	j1 = j0
hm:
	dJ = j1
	j2 = by
hn:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(bw == 3) != 0 {
		goto ho
	}
	j3 = dJ
hp:
	tL = m.G1
	if tL == 0 {
		goto hq
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	tV = m.G1
	if tV == 1 {
		d = E
		e = D
		f = y
		g = aq
		h = H
		i = c
		j = ar
		k = q
		l = r
		n = 24
		goto a
	}
	gW = j4
	goto cU
g3:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 12
	te = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(te)))
	tf = *(*int32)(unsafe.Add(a, uint32(gS)))
	tg = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	th = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	U = tf
	jT = th
	jU = tg
	goto g4
j:
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = dM
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + 4
	tR = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = dK
	*(*int32)(unsafe.Add(a, uint32(gV)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(gV)+8)) = aL
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU + 12
	j4 = 0
	goto L
g5:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 4
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	bw = to
	goto g6
g7:
	tq = m.G0
	jV = tq - 16
	m.G0 = jV
	dH = base.B2i32(U == 0)
	aL = jV
	goto g8
g9:
	if dH != 0 {
		goto M
	}
	if U&3 != 0 {
		goto M
	}
	ts = *(*int32)(unsafe.Add(a, uint32(U)))
	if ts&31 == 5 {
		dJ = U
		j2 = dH
		goto hn
	}
M:
	tt = *(*int32)(unsafe.Add(a, _consts[63]))
	bx = tt
	goto ha
hb:
	jW = tu
	goto hc
hd:
	tv = m.G1
	jX = 0
	if base.B2i32(tv == jX)|base.B2i32(bw == jX) != 0 {
		goto hr
	}
	gT = bx
hs:
	ty = m.G1
	if ty == 0 {
		goto ht
	}
hu:
	by = gT
	goto he
hr:
	m.StepsLeft = b - 1
	tw = Fn7829(m, 16855526, 7)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		dK = U
		dL = bx
		dM = 0
		goto j
	}
	gT = tw
	goto hs
ht:
	*(*int32)(unsafe.Add(a, _consts[63])) = gT
	goto hu
hf:
	jY = 0
	m.StepsLeft = b - 1
	tA = Fn8654(m, U, by, jY, jY, U)
	a = m.M
	b = m.StepsLeft
	jZ = 1
	tB = m.G1
	if tB == jZ {
		dK = U
		dL = by
		dM = jZ
		goto j
	}
	gU = tA
	goto hg
hh:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = gU
	dI = aL + 12
	goto hi
hj:
	m.StepsLeft = b - 1
	tE = Fn7496(m, dI)
	a = m.M
	b = m.StepsLeft
	tF = m.G1
	if tF == 1 {
		dK = dI
		dL = by
		dM = 2
		goto j
	}
	j0 = tE
	goto hk
hl:
	tH = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	j1 = tH
	goto hm
ho:
	m.StepsLeft = b - 1
	tJ = Fn4177(m, dJ)
	a = m.M
	b = m.StepsLeft
	tK = m.G1
	if tK == 1 {
		dK = dJ
		dL = j2
		dM = 3
		goto j
	}
	j3 = tJ
	goto hp
hq:
	m.G0 = aL + 16
	j4 = j3
	goto L
cV:
	j5 = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j5
	*(*int32)(unsafe.Add(a, uint32(j5))) = gW
	j6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if j6&8192 != 0 {
		goto hv
	}
	tX = *(*int32)(unsafe.Add(a, uint32(y+20)))
	tY = *(*int32)(unsafe.Add(a, uint32(y+12)))
	j7 = tX
	gX = tY
hw:
	j8 = 2
	if gX == 0 {
		bz = j8
		goto N
	}
	if gX <= 1 {
		bz = j8
		goto N
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(j7+4)))
	bz = tZ
N:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bz
	dN = base.B2i32(bz == 2)
	Q = bz
	Y = 134217729
	goto cW
hv:
	j7 = y + 12
	gX = int32(uint32(j6)>>15) & 127
	goto hw
cX:
	if dN != 0 {
		d2 = dN
		d3 = Q
		Z = Y
		goto o
	}
	dO = base.B2i32(Q == 0)
	goto cY
cZ:
	if dO != 0 {
		bG = dO
		aM = Q
		bH = Y
		goto p
	}
	j9 = Q & 3
	if j9 != 0 {
		bG = j9
		aM = Q
		bH = Y
		goto p
	}
	ka = *(*int32)(unsafe.Add(a, uint32(Q)))
	t2 = base.B2i32(ka&31 != 5)
	if ka&31 != 5 {
		bG = t2
		aM = Q
		bH = Y
		goto p
	}
	dP = c + 68
	goto c0
c1:
	dQ = 0
	t4 = m.G1
	if t4 == 2 {
		goto hx
	}
	bA = dP
	kb = dQ
	kc = dQ
hy:
	uc = m.G1
	if uc == 2 {
		goto hz
	}
	bB = dQ
hA:
	uj = m.G1
	if uj == 0 {
		goto hB
	}
	as = kb
	kf = dQ
	bC = kc
hC:
	ul = m.G1
	if ul == 0 {
		goto hD
	}
hE:
	un = m.G1
	kg = 0
	if base.B2i32(un == kg)|base.B2i32(bB == kg) != 0 {
		goto hF
	}
	gZ = as
hG:
	uq = m.G1
	if uq == 0 {
		goto hH
	}
hI:
	dR = gZ
hJ:
	ur = m.G1
	if ur != 0 {
		goto hK
	}
	bD = bC + 12
hL:
	us = m.G1
	if base.B2i32(us == 0)|base.B2i32(bB == 1) != 0 {
		goto hM
	}
	dS = dR
hN:
	uv = m.G1
	if uv == 0 {
		goto hO
	}
	dT = dS
hP:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(bB == 2) != 0 {
		goto hQ
	}
hR:
	uz = m.G1
	if uz == 0 {
		goto hS
	}
	g0 = dT
hT:
	uA = m.G1
	if uA == 0 {
		goto hU
	}
	g1 = g0
hV:
	uB = m.G1
	if base.B2i32(uB == 0)|base.B2i32(bB == 3) != 0 {
		goto hW
	}
hX:
	uD = m.G1
	if uD == 0 {
		goto hY
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	uN = m.G1
	if uN == 1 {
		d = E
		e = D
		f = y
		g = dP
		h = Q
		i = c
		j = Y
		k = q
		l = r
		n = 25
		goto a
	}
	dX = kj
	goto c2
hx:
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 - 12
	t8 = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(t8)))
	t9 = *(*int32)(unsafe.Add(a, uint32(gY)))
	ua = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	ub = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	bA = t9
	kb = ua
	kc = ub
	goto hy
k:
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = dW
	uG = m.G2
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = uI + 4
	uJ = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = dU
	*(*int32)(unsafe.Add(a, uint32(g2)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(g2)+8)) = bC
	uK = m.G2
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = uM + 12
	kj = 0
	goto O
hz:
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf - 4
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	bB = ui
	goto hA
hB:
	uk = m.G0
	kd = uk - 16
	m.G0 = kd
	ke = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = ke
	kf = base.B2i32(ke == 0)
	bC = kd
	goto hC
hD:
	if kf != 0 {
		goto P
	}
	if as&3 != 0 {
		goto P
	}
	um = *(*int32)(unsafe.Add(a, uint32(as)))
	if um&31 == 5 {
		dR = as
		goto hJ
	}
P:
	goto hE
hF:
	m.StepsLeft = b - 1
	uo = Fn5985(m, as, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		dU = bA
		dV = as
		dW = 0
		goto k
	}
	gZ = uo
	goto hG
hH:
	*(*int32)(unsafe.Add(a, uint32(bA))) = gZ
	goto hI
hK:
	bD = bA
	goto hL
hM:
	m.StepsLeft = b - 1
	ut = Fn7504(m, dR, bD)
	a = m.M
	b = m.StepsLeft
	kh = 1
	uu = m.G1
	if uu == kh {
		dU = bD
		dV = dR
		dW = kh
		goto k
	}
	dS = ut
	goto hN
hO:
	if dS != 0 {
		g0 = dS
		goto hT
	}
	ki = *(*int32)(unsafe.Add(a, _consts[22]))
	uw = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if uw != 0 {
		g1 = ki
		goto hV
	}
	dT = ki
	goto hP
hQ:
	m.StepsLeft = b - 1
	Fn3887(m, dT, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	uy = m.G1
	if uy == 1 {
		dU = bD
		dV = dT
		dW = 2
		goto k
	}
	goto hR
hS:
	base.Wasm_trap_unreachable()
	for {
	}
hU:
	m.G0 = bC + 16
	kj = g0
	goto O
hW:
	m.StepsLeft = b - 1
	Fn3887(m, g1, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.G1
	if uC == 1 {
		dU = bD
		dV = g1
		dW = 3
		goto k
	}
	goto hX
hY:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	uP = m.G1
	if uP == 2 {
		goto hZ
	}
	dY = dX
h0:
	uW = m.G1
	uX = m.G1
	if uX == 2 {
		goto h1
	}
	kk = 0
h2:
	if base.B2i32(uW == 0)|base.B2i32(kk == 0) != 0 {
		goto h3
	}
	bE = dY
h4:
	u6 = m.G1
	if u6 == 0 {
		goto h5
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	vi = m.G1
	if vi == 1 {
		d = E
		e = D
		f = y
		g = dX
		h = Q
		i = c
		j = Y
		k = q
		l = r
		n = 26
		goto a
	}
	ad = kn
	goto c4
hZ:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 4
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	dY = uV
	goto h0
h6:
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = 0
	va = m.G2
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	km = 4
	*(*int32)(unsafe.Add(a, uint32(va))) = vc + km
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = dY
	vf = m.G2
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = vh + km
	kn = 0
	goto Q
h1:
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 - 4
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	kk = u3
	goto h2
h3:
	m.StepsLeft = b - 1
	u4 = Fn4955(m, dY)
	a = m.M
	b = m.StepsLeft
	u5 = m.G1
	if u5 == 1 {
		goto h6
	}
	bE = u4
	goto h4
h5:
	kl = bE << 4
	u7 = *(*int32)(unsafe.Add(a, uint32(bE&3<<2)+uint32(_consts[74])))
	kn = u7 | (kl&16384 | (int32(uint32(bE)>>6)&1 | kl&32768 | bE<<5&4096))
	goto Q
c5:
	ko = 0
	kp = base.B2i32(ad+1073741824 < ko)
	if kp != ko {
		dZ = kp
		goto c6
	}
	kq = 1
	kr = ad << (uint(kq) % 32)
	d2 = kr
	d3 = ad
	Z = kr | kq
	goto o
c7:
	g3 = 0
	vl = m.G1
	if vl == 2 {
		goto h7
	}
	bF = ad
	ks = g3
	kt = g3
h8:
	vt = m.G1
	if vt == 2 {
		goto h9
	}
	ku = g3
ia:
	vA = m.G1
	if vA == 0 {
		goto ib
	}
	d0 = ks
	d1 = kt
ic:
	vC = m.G1
	kw = 0
	if base.B2i32(vC == kw)|base.B2i32(ku == kw) != 0 {
		goto id
	}
	at = d0
ie:
	vF = m.G1
	if vF == 0 {
		goto ig
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	vQ = m.G1
	if vQ == 1 {
		d = E
		e = D
		f = y
		g = dZ
		h = ad
		i = c
		j = Y
		k = q
		l = r
		n = 27
		goto a
	}
	g8 = kA
	goto c8
h7:
	vm = m.G2
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vo - 12
	vp = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(vp)))
	vq = *(*int32)(unsafe.Add(a, uint32(g4)))
	vr = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	bF = vq
	ks = vr
	kt = vs
	goto h8
ih:
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = 0
	vJ = m.G2
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vL + 4
	vM = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bF
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(g7)+8)) = d1
	vN = m.G2
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = vP + 12
	kA = 0
	goto R
h9:
	vu = m.G2
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = vw - 4
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	ku = vz
	goto ia
ib:
	kv = bF >> 31
	vB = *(*int32)(unsafe.Add(a, _consts[75]))
	d0 = vB
	d1 = kv ^ bF - kv
	goto ic
id:
	g5 = 1
	m.StepsLeft = b - 1
	vD = Fn3147(m, d0, g5, g5)
	a = m.M
	b = m.StepsLeft
	vE = m.G1
	if vE == g5 {
		goto ih
	}
	at = vD
	goto ie
ig:
	g6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if g6&16384 != 0 {
		goto ii
	}
	vG = *(*int32)(unsafe.Add(a, uint32(at+16)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = d1
	ky = g6
	kz = 1
ij:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = kz
	if bF < 0 {
		goto ik
	}
il:
	kA = at
	goto R
ii:
	kx = g6&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(at))) = kx
	ky = kx
	kz = d1
	goto ij
ik:
	*(*int32)(unsafe.Add(a, uint32(at))) = ky & -8193
	goto il
c9:
	m.StepsLeft = b - 1
	vT = Fn5989(m, aM)
	a = m.M
	b = m.StepsLeft
	vU = m.G1
	if vU == 1 {
		d = E
		e = D
		f = y
		g = bG
		h = aM
		i = c
		j = bH
		k = q
		l = r
		n = 28
		goto a
	}
	kB = vT
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Z
	kC = *(*int32)(unsafe.Add(a, uint32(y)))
	if kC&8192 != 0 {
		goto im
	}
	vW = *(*int32)(unsafe.Add(a, uint32(y+20)))
	vX = *(*int32)(unsafe.Add(a, uint32(y+12)))
	kD = vW
	g9 = vX
in:
	kE = 2
	if g9 == 0 {
		d4 = kE
		goto S
	}
	if g9 <= 2 {
		d4 = kE
		goto S
	}
	vY = *(*int32)(unsafe.Add(a, uint32(kD+8)))
	d4 = vY
S:
	d5 = d4
	bI = base.B2i32(d4 == 2)
	d6 = 841
	goto dc
im:
	kD = y + 12
	g9 = int32(uint32(kC)>>15) & 127
	goto in
dd:
	kF = vZ
	goto de
df:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(s == 29) != 0 {
		goto io
	}
	kG = d6
ip:
	au = kG
	goto dg
io:
	m.StepsLeft = b - 1
	v1 = Fn5989(m, d5)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == 1 {
		d = E
		e = D
		f = d5
		g = bI
		h = d6
		i = c
		j = Z
		k = q
		l = r
		n = 29
		goto a
	}
	kG = v1
	goto ip
dh:
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d7 = v4
	goto di
dj:
	d8 = 0
	v6 = m.G1
	if v6 == 2 {
		goto iq
	}
	bJ = d7
	kH = d8
	kI = d8
	ea = d8
ir:
	wf = m.G1
	if wf == 2 {
		goto is
	}
	aN = d8
it:
	wm = m.G1
	if wm == 0 {
		goto iu
	}
	ec = kH
	aO = kI
iv:
	wo = m.G1
	kJ = 0
	if base.B2i32(wo == kJ)|base.B2i32(aN == kJ) != 0 {
		goto iw
	}
	kK = ec
ix:
	wr = m.G1
	ws = m.G1
	if ws != 0 {
		goto iy
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	wt = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = 127
	kN = int32(uint32(wt)>>22) & kM
	ed = kN
	aP = kL
	kO = base.B2i32(kN != kM)
iz:
	if kO != 0 {
		goto iA
	}
	kP = 1
iB:
	if kP != 0 {
		goto iC
	}
	ha = ed
iD:
	wx = m.G1
	if wx == 0 {
		goto iE
	}
	ee = ha
iF:
	wA = m.G1
	if wA == 0 {
		goto iG
	}
	ef = ee
iH:
	wC = m.G1
	if base.B2i32(wC == 0)|base.B2i32(aN == 2) != 0 {
		goto iI
	}
	kS = ef
iJ:
	wF = m.G1
	if wF == 0 {
		goto iK
	}
	eg = kS
	eh = aP
iL:
	wG = m.G1
	if eh != 0 {
		goto iM
	}
	kU = 1
iN:
	if kU != 0 {
		goto iO
	}
	hb = eg
iP:
	wK = m.G1
	if wK == 0 {
		goto iQ
	}
	kW = hb
	hc = eh
iR:
	wL = m.G1
	if base.B2i32(wL == 0)|base.B2i32(aN == 4) != 0 {
		goto iS
	}
iT:
	wN = m.G1
	if wN == 0 {
		goto iU
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	wX = m.G1
	if wX == 1 {
		d = E
		e = D
		f = d7
		g = bI
		h = au
		i = c
		j = Z
		k = q
		l = r
		n = 30
		goto a
	}
	ej = kX
	goto dk
iq:
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 - 16
	wa = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(wa)))
	wb = *(*int32)(unsafe.Add(a, uint32(d9)))
	wc = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	wd = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	we = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	bJ = wb
	kH = we
	kI = wc
	ea = wd
	goto ir
e:
	wO = m.G2
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = bM
	wQ = m.G2
	wR = m.G2
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = wS + 4
	wT = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = bL
	wU = m.G2
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = wW + 16
	kX = 0
	goto T
is:
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi - 4
	wj = m.G2
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	aN = wl
	goto it
iu:
	wn = m.G0
	eb = wn - 16
	m.G0 = eb
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = bJ
	ec = eb + 12
	aO = eb
	goto iv
iw:
	m.StepsLeft = b - 1
	wp = Fn7496(m, ec)
	a = m.M
	b = m.StepsLeft
	wq = m.G1
	if wq == 1 {
		bK = ec
		bL = ea
		bM = 0
		goto e
	}
	kK = wp
	goto ix
iy:
	ed = kK
	aP = ea
	kO = ea
	goto iz
iA:
	kP = wr
	goto iB
iC:
	wu = m.G1
	if base.B2i32(wu == 0)|base.B2i32(aN == 1) != 0 {
		goto iV
	}
	kR = ed
iW:
	ha = kR
	goto iD
iV:
	m.StepsLeft = b - 1
	wv = Fn3462(m, aP)
	a = m.M
	b = m.StepsLeft
	kQ = 1
	ww = m.G1
	if ww == kQ {
		bK = ed
		bL = aP
		bM = kQ
		goto e
	}
	kR = wv
	goto iW
iE:
	m.StepsLeft = b - 1
	wy = Fn3469(m, ha)
	a = m.M
	b = m.StepsLeft
	wz = *(*int32)(unsafe.Add(a, uint32(wy+12)))
	ee = base.B2i32(2 <= wz)
	goto iF
iG:
	if ee != 0 {
		kW = ee
		hc = aP
		goto iR
	}
	wB = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ef = wB
	goto iH
iI:
	m.StepsLeft = b - 1
	wD = Fn7503(m, ef)
	a = m.M
	b = m.StepsLeft
	wE = m.G1
	if wE == 1 {
		bK = ef
		bL = aP
		bM = 2
		goto e
	}
	kS = wD
	goto iJ
iK:
	kT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	eg = kT
	eh = base.B2i32(kT != bJ)
	goto iL
iM:
	kU = wG
	goto iN
iO:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(aN == 3) != 0 {
		goto iX
	}
	kV = eg
iY:
	hb = kV
	goto iP
iX:
	m.StepsLeft = b - 1
	wI = Fn7450(m, bJ)
	a = m.M
	b = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		bK = eg
		bL = eh
		bM = 3
		goto e
	}
	kV = wI
	goto iY
iQ:
	m.G0 = aO + 16
	kX = hb
	goto T
iS:
	m.StepsLeft = b - 1
	Fn7415(m, hc)
	a = m.M
	b = m.StepsLeft
	wM = m.G1
	if wM == 1 {
		bK = kW
		bL = hc
		bM = 4
		goto e
	}
	goto iT
iU:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	kY = ej + 4
	*(*int32)(unsafe.Add(a, uint32(kY))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	wZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = wZ
	ek = c + 16
	hd = kY
	goto dm
dn:
	m.StepsLeft = b - 1
	w1 = Fn2960(m, 4, ek)
	a = m.M
	b = m.StepsLeft
	w2 = m.G1
	if w2 == 1 {
		d = E
		e = D
		f = ek
		g = hd
		h = au
		i = c
		j = Z
		k = q
		l = r
		n = 31
		goto a
	}
	bN = w1
	goto do
dp:
	*(*int32)(unsafe.Add(a, uint32(bN+4))) = 0
	kZ = E + 76
	w4 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	el = kZ
	em = w4
	goto dq
dr:
	m.StepsLeft = b - 1
	w6 = Fn6432(m, em, D, bN)
	a = m.M
	b = m.StepsLeft
	w7 = m.G1
	if w7 == 1 {
		d = el
		e = D
		f = bN
		g = em
		h = au
		i = c
		j = Z
		k = q
		l = r
		n = 32
		goto a
	}
	he = w6
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(el))) = he
	K = au
	F = c
	goto b
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bO
	goto dw
dx:
	hg = 0
	xb = m.G1
	if xb == 2 {
		goto iZ
	}
	V = bO
	k0 = hg
	k1 = hg
i0:
	xj = m.G1
	if xj == 2 {
		goto i1
	}
	bP = hg
i2:
	xq = m.G1
	if xq == 0 {
		goto i3
	}
	en = k0
	aQ = k1
i4:
	xs = m.G1
	if xs == 0 {
		goto i5
	}
	bQ = en
i6:
	xv = m.G1
	if bQ != 0 {
		goto i7
	}
	k3 = 1
i8:
	if k3 != 0 {
		goto i9
	}
	bR = bQ
ja:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(bP == 1) != 0 {
		goto jb
	}
	hj = V
jc:
	xD = m.G1
	if xD == 0 {
		goto jd
	}
	eo = hj
je:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(bP == 2) != 0 {
		goto jf
	}
	k7 = eo
jg:
	xH = m.G1
	if xH == 0 {
		goto jh
	}
	k8 = k7
ji:
	ep = k8
	k9 = bR
jj:
	xJ = m.G1
	if base.B2i32(xJ == 0)|base.B2i32(bP == 3) != 0 {
		goto jk
	}
	la = ep
jl:
	xM = m.G1
	if xM == 0 {
		goto jm
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	xW = m.G1
	if xW == 1 {
		d = ae
		e = R
		f = bO
		g = hf
		h = af
		i = c
		j = av
		k = q
		l = r
		n = 33
		goto a
	}
	hl = lb
	goto dy
iZ:
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe - 12
	xf = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(xf)))
	xg = *(*int32)(unsafe.Add(a, uint32(hh)))
	xh = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	xi = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	V = xg
	k0 = xi
	k1 = xh
	goto i0
l:
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = es
	xP = m.G2
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = xR + 4
	xS = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = eq
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(hk)+8)) = aQ
	xT = m.G2
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = xV + 12
	lb = 0
	goto U
i1:
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm - 4
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	bP = xp
	goto i2
i3:
	xr = m.G0
	k2 = xr - 16
	m.G0 = k2
	en = base.B2i32(V == 0)
	aQ = k2
	goto i4
i5:
	if en != 0 {
		goto V
	}
	if V&3 != 0 {
		goto V
	}
	xt = *(*int32)(unsafe.Add(a, uint32(V)))
	if xt&31 == 5 {
		ep = V
		k9 = en
		goto jj
	}
V:
	xu = *(*int32)(unsafe.Add(a, _consts[63]))
	bQ = xu
	goto i6
i7:
	k3 = xv
	goto i8
i9:
	xw = m.G1
	k4 = 0
	if base.B2i32(xw == k4)|base.B2i32(bP == k4) != 0 {
		goto jn
	}
	hi = bQ
jo:
	xz = m.G1
	if xz == 0 {
		goto jp
	}
jq:
	bR = hi
	goto ja
jn:
	m.StepsLeft = b - 1
	xx = Fn7829(m, 16855526, 7)
	a = m.M
	b = m.StepsLeft
	xy = m.G1
	if xy == 1 {
		eq = V
		er = bQ
		es = 0
		goto l
	}
	hi = xx
	goto jo
jp:
	*(*int32)(unsafe.Add(a, _consts[63])) = hi
	goto jq
jb:
	k5 = 0
	m.StepsLeft = b - 1
	xB = Fn8654(m, V, bR, k5, k5, V)
	a = m.M
	b = m.StepsLeft
	k6 = 1
	xC = m.G1
	if xC == k6 {
		eq = V
		er = bR
		es = k6
		goto l
	}
	hj = xB
	goto jc
jd:
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = hj
	eo = aQ + 12
	goto je
jf:
	m.StepsLeft = b - 1
	xF = Fn7496(m, eo)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == 1 {
		eq = eo
		er = bR
		es = 2
		goto l
	}
	k7 = xF
	goto jg
jh:
	xI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	k8 = xI
	goto ji
jk:
	m.StepsLeft = b - 1
	xK = Fn4177(m, ep)
	a = m.M
	b = m.StepsLeft
	xL = m.G1
	if xL == 1 {
		eq = ep
		er = k9
		es = 3
		goto l
	}
	la = xK
	goto jl
jm:
	m.G0 = aQ + 16
	lb = la
	goto U
dz:
	hm = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hm
	*(*int32)(unsafe.Add(a, uint32(hm))) = hl
	et = base.B2i32(R == 0)
	hn = hm
	goto dA
dB:
	if et != 0 {
		z = R
		eu = et
		goto q
	}
	lc = R & 3
	if lc != 0 {
		z = R
		eu = lc
		goto q
	}
	ld = *(*int32)(unsafe.Add(a, uint32(R)))
	le = base.B2i32(ld&31 != 11)
	if ld&31 != 11 {
		z = R
		eu = le
		goto q
	}
	ho = le
	goto dC
dD:
	m.StepsLeft = b - 1
	x0 = Fn6433(m, R)
	a = m.M
	b = m.StepsLeft
	x1 = m.G1
	if x1 == 1 {
		d = ae
		e = R
		f = ho
		g = hn
		h = af
		i = c
		j = av
		k = q
		l = r
		n = 34
		goto a
	}
	lf = x0
	goto dE
dF:
	hp = eu
	goto dG
dH:
	if hp == 0 {
		goto jr
	}
js:
	hq = 134217729
	x5 = base.B2i32(z == 0)
	if z == 0 {
		ay = hq
		bT = x5
		aT = af
		ah = av
		ai = q
		aj = r
		goto g
	}
	lg = z & 3
	if lg != 0 {
		ay = hq
		bT = lg
		aT = af
		ah = av
		ai = q
		aj = r
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(z)))
	lh = base.B2i32(ew&31 != 7)
	if ew&31 != 7 {
		ay = hq
		bT = lh
		aT = af
		ah = ew
		ai = q
		aj = r
		goto g
	}
	li = 0
	lj = li
	lk = lh
	ll = li
	lm = ew
	aw = z + 12
	ex = z + 20
	goto dI
jr:
	ev = 1
	x4 = base.B2i32(uint32(z>>(uint(ev)%32)-ev) < 2)
	if uint32(z>>(uint(ev)%32)-ev) < 2 {
		ay = 536944641
		bT = x4
		aT = af
		ah = av
		ai = q
		aj = r
		goto g
	}
	goto js
dK:
	if ax&8192 == 0 {
		goto jt
	}
	if uint32(int32(uint32(ax)>>15)&127) <= uint32(ag) {
		eA = aw
		aS = ax
		goto r
	}
	lp = aw
ju:
	x9 = *(*int32)(unsafe.Add(a, uint32(lp+bS)))
	ey = x9
	goto dL
jt:
	lo = *(*int32)(unsafe.Add(a, uint32(aw)))
	x7 = base.B2i32(lo <= ag)
	if lo <= ag {
		eA = x7
		aS = ax
		goto r
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(ex)))
	lp = x8
	goto ju
dM:
	m.StepsLeft = b - 1
	yb = Fn6433(m, ey)
	a = m.M
	b = m.StepsLeft
	yc = m.G1
	if yc == 1 {
		d = ae
		e = z
		f = ag
		g = ey
		h = bS
		i = c
		j = ax
		k = aw
		l = ex
		n = 35
		goto a
	}
	ez = yb
	goto dN
dO:
	lq = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = 1
	lr = base.B2i32(uint32(aR) < uint32(ez>>(uint(aR)%32)-aR))
	if uint32(aR) < uint32(ez>>(uint(aR)%32)-aR) {
		eA = lr
		aS = lq
		goto r
	}
	ag = ag + 1
	ln = lr
	bS = bS + 4
	ax = lq
	goto dJ
dP:
	ls = 0
	lt = base.B2i32(aS&8192 == ls)
	if lt == ls {
		goto jv
	}
	yf = *(*int32)(unsafe.Add(a, uint32(aw)))
	lv = lt
	hr = yf
jw:
	if hr == ag {
		goto jx
	}
	lw = 134217729
jy:
	lx = lw
	ly = lv
	lz = hr
	goto dQ
jv:
	lu = int32(uint32(aS) >> 15)
	lv = lu
	hr = lu & 127
	goto jw
jx:
	lw = 536944641
	goto jy
dR:
	yh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	eB = yh
	goto dS
dT:
	eC = 0
	yj = m.G1
	if yj == 2 {
		goto jz
	}
	bU = eB
	lA = eC
	lB = eC
	eE = eC
jA:
	ys = m.G1
	if ys == 2 {
		goto jB
	}
	aU = eC
jC:
	yz = m.G1
	if yz == 0 {
		goto jD
	}
	eG = lA
	aV = lB
jE:
	yB = m.G1
	lC = 0
	if base.B2i32(yB == lC)|base.B2i32(aU == lC) != 0 {
		goto jF
	}
	lD = eG
jG:
	yE = m.G1
	yF = m.G1
	if yF != 0 {
		goto jH
	}
	lE = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	yG = *(*int32)(unsafe.Add(a, uint32(lE)))
	lF = 127
	lG = int32(uint32(yG)>>22) & lF
	eH = lG
	aW = lE
	lH = base.B2i32(lG != lF)
jI:
	if lH != 0 {
		goto jJ
	}
	lI = 1
jK:
	if lI != 0 {
		goto jL
	}
	hs = eH
jM:
	yK = m.G1
	if yK == 0 {
		goto jN
	}
	eI = hs
jO:
	yN = m.G1
	if yN == 0 {
		goto jP
	}
	eJ = eI
jQ:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(aU == 2) != 0 {
		goto jR
	}
	lL = eJ
jS:
	yS = m.G1
	if yS == 0 {
		goto jT
	}
	eK = lL
	eL = aW
jU:
	yT = m.G1
	if eL != 0 {
		goto jV
	}
	lN = 1
jW:
	if lN != 0 {
		goto jX
	}
	ht = eK
jY:
	yX = m.G1
	if yX == 0 {
		goto jZ
	}
	lP = ht
	hu = eL
j0:
	yY = m.G1
	if base.B2i32(yY == 0)|base.B2i32(aU == 4) != 0 {
		goto j1
	}
j2:
	y0 = m.G1
	if y0 == 0 {
		goto j3
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	za = m.G1
	if za == 1 {
		d = ae
		e = z
		f = ay
		g = eB
		h = aT
		i = c
		j = ah
		k = ai
		l = aj
		n = 36
		goto a
	}
	az = lQ
	goto dU
jz:
	yk = m.G2
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = ym - 16
	yn = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(yn)))
	yo = *(*int32)(unsafe.Add(a, uint32(eD)))
	yp = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	yq = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	yr = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	bU = yo
	lA = yr
	lB = yp
	eE = yq
	goto jA
f:
	y1 = m.G2
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = bX
	y3 = m.G2
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	*(*int32)(unsafe.Add(a, uint32(y3))) = y5 + 4
	y6 = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bU
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = bW
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 + 16
	lQ = 0
	goto W
jB:
	yt = m.G2
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = yv - 4
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	aU = yy
	goto jC
jD:
	yA = m.G0
	eF = yA - 16
	m.G0 = eF
	*(*int32)(unsafe.Add(a, uint32(eF)+12)) = bU
	eG = eF + 12
	aV = eF
	goto jE
jF:
	m.StepsLeft = b - 1
	yC = Fn7496(m, eG)
	a = m.M
	b = m.StepsLeft
	yD = m.G1
	if yD == 1 {
		bV = eG
		bW = eE
		bX = 0
		goto f
	}
	lD = yC
	goto jG
jH:
	eH = lD
	aW = eE
	lH = eE
	goto jI
jJ:
	lI = yE
	goto jK
jL:
	yH = m.G1
	if base.B2i32(yH == 0)|base.B2i32(aU == 1) != 0 {
		goto j4
	}
	lK = eH
j5:
	hs = lK
	goto jM
j4:
	m.StepsLeft = b - 1
	yI = Fn3462(m, aW)
	a = m.M
	b = m.StepsLeft
	lJ = 1
	yJ = m.G1
	if yJ == lJ {
		bV = eH
		bW = aW
		bX = lJ
		goto f
	}
	lK = yI
	goto j5
jN:
	m.StepsLeft = b - 1
	yL = Fn3469(m, hs)
	a = m.M
	b = m.StepsLeft
	yM = *(*int32)(unsafe.Add(a, uint32(yL+12)))
	eI = base.B2i32(2 <= yM)
	goto jO
jP:
	if eI != 0 {
		lP = eI
		hu = aW
		goto j0
	}
	yO = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	eJ = yO
	goto jQ
jR:
	m.StepsLeft = b - 1
	yQ = Fn7503(m, eJ)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		bV = eJ
		bW = aW
		bX = 2
		goto f
	}
	lL = yQ
	goto jS
jT:
	lM = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	eK = lM
	eL = base.B2i32(lM != bU)
	goto jU
jV:
	lN = yT
	goto jW
jX:
	yU = m.G1
	if base.B2i32(yU == 0)|base.B2i32(aU == 3) != 0 {
		goto j6
	}
	lO = eK
j7:
	ht = lO
	goto jY
j6:
	m.StepsLeft = b - 1
	yV = Fn7450(m, bU)
	a = m.M
	b = m.StepsLeft
	yW = m.G1
	if yW == 1 {
		bV = eK
		bW = eL
		bX = 3
		goto f
	}
	lO = yV
	goto j7
jZ:
	m.G0 = aV + 16
	lQ = ht
	goto W
j1:
	m.StepsLeft = b - 1
	Fn7415(m, hu)
	a = m.M
	b = m.StepsLeft
	yZ = m.G1
	if yZ == 1 {
		bV = lP
		bW = hu
		bX = 4
		goto f
	}
	goto j2
j3:
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	lR = az + 4
	*(*int32)(unsafe.Add(a, uint32(lR))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 8589935433
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = az
	eN = c + 32
	hv = lR
	goto dW
dX:
	m.StepsLeft = b - 1
	zd = Fn2960(m, 4, eN)
	a = m.M
	b = m.StepsLeft
	ze = m.G1
	if ze == 1 {
		d = ae
		e = z
		f = eN
		g = hv
		h = az
		i = c
		j = ah
		k = ai
		l = aj
		n = 37
		goto a
	}
	bY = zd
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = 0
	lS = ae + 76
	zg = *(*int32)(unsafe.Add(a, uint32(lS)))
	eO = lS
	eP = zg
	goto d0
d1:
	m.StepsLeft = b - 1
	zi = Fn6432(m, eP, z, bY)
	a = m.M
	b = m.StepsLeft
	zj = m.G1
	if zj == 1 {
		d = eO
		e = z
		f = bY
		g = eP
		h = az
		i = c
		j = ah
		k = ai
		l = aj
		n = 38
		goto a
	}
	hw = zi
	goto d2
d3:
	*(*int32)(unsafe.Add(a, uint32(eO))) = hw
	K = az
	F = c
	goto b
d4:
	lT = 0
	zm = m.G1
	if zm == 2 {
		goto j8
	}
	ak = b0
j9:
	zt = m.G1
	if zt == 2 {
		goto ka
	}
	lU = lT
kb:
	zA = m.G1
	if zA != 0 {
		goto kc
	}
	lV = base.B2i32(ak == 0)
kd:
	zB = m.G1
	if zB == 0 {
		goto ke
	}
kf:
	zD = m.G1
	lW = 0
	if base.B2i32(zD == lW)|base.B2i32(lU == lW) != 0 {
		goto kg
	}
	lX = ak
kh:
	lY = lX
ki:
	zG = m.G1
	if zG == 0 {
		goto kj
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	zR = m.G1
	if zR == 1 {
		d = bZ
		e = aX
		f = b0
		g = eQ
		h = aY
		i = c
		j = aZ
		k = a0
		l = a1
		n = 39
		goto a
	}
	a2 = l3
	goto d5
j8:
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp - 4
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	ak = zs
	goto j9
kk:
	zH = m.G2
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = 0
	zJ = m.G2
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	lZ = 4
	*(*int32)(unsafe.Add(a, uint32(zJ))) = zL + lZ
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	*(*int32)(unsafe.Add(a, uint32(zN))) = ak
	zO = m.G2
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(zO))) = zQ + lZ
	l3 = 0
	goto X
ka:
	zu = m.G2
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zu))) = zw - 4
	zx = m.G2
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	lU = zz
	goto kb
kc:
	lV = lT
	goto kd
ke:
	if lV != 0 {
		goto Y
	}
	if ak&3 != 0 {
		goto Y
	}
	zC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if zC&31 == 11 {
		lY = ak
		goto ki
	}
Y:
	goto kf
kg:
	m.StepsLeft = b - 1
	zE = Fn5987(m, ak, 11, 16921057, 3441)
	a = m.M
	b = m.StepsLeft
	zF = m.G1
	if zF == 1 {
		goto kk
	}
	lX = zE
	goto kh
kj:
	l3 = lY
	goto X
d6:
	l4 = base.B2i32(a2 != 2)
	if a2 != 2 {
		eS = bZ
		eT = aX
		b1 = a2
		eU = l4
		eV = aY
		eW = aZ
		eX = a0
		eY = a1
		goto t
	}
	zT = *(*int32)(unsafe.Add(a, _consts[22]))
	eR = zT
	hx = l4
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn3887(m, eR, 16840210, 0)
	a = m.M
	b = m.StepsLeft
	zV = m.G1
	if zV == 1 {
		d = eR
		e = aX
		f = a2
		g = hx
		h = aY
		i = c
		j = aZ
		k = a0
		l = a1
		n = 40
		goto a
	}
	goto d9
ea:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	m.StepsLeft = b - 1
	zY = Fn6433(m, b1)
	a = m.M
	b = m.StepsLeft
	zZ = m.G1
	if zZ == 1 {
		d = eS
		e = eT
		f = b1
		g = eU
		h = eV
		i = c
		j = eW
		k = eX
		l = eY
		n = 41
		goto a
	}
	l5 = zY
	goto ec
ee:
	ma = hy + 68
	z1 = *(*int32)(unsafe.Add(a, uint32(ma)))
	hB = ma
	hC = z1
	goto ef
eg:
	m.StepsLeft = b - 1
	z3 = Fn6432(m, hC, eZ, hz)
	a = m.M
	b = m.StepsLeft
	z4 = m.G1
	if z4 == 1 {
		d = hB
		e = eZ
		f = hz
		g = hC
		h = hA
		i = c
		j = l7
		k = l8
		l = l9
		n = 42
		goto a
	}
	mb = z3
	goto eh
ei:
	*(*int32)(unsafe.Add(a, uint32(hB))) = mb
	goto ej
ek:
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = F - -64
	mc = 0
	goto el
em:
	m.G0 = b3 + 80
	m.StepsLeft = b
	return b2
}
func Fn6955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, iD, iE, iF, iG, iH, v, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var iR, d, aN, ar, f, cO, cP, bk, eW, eX, o, iS, iT, iU, iV, iW int32
	var iX, iY, p, iZ, i0, as, cQ, eY, eZ, e0, i1, cR, c, ah, i2, e1 int32
	var cS, cT, e2, bl, e3, w, x, L, i3, e4, i4, i5, i6, i7, i8, V int32
	var i9, ja, jb, jc, jd, je, jf, jg, e, aO, e5, aP, N, e6, at, e7 int32
	var jh, ji, jj, jk, jl, jm, jn, bm, jo, jp, e8, e9, bn, W, bo, jq int32
	var fa, cU, jr, fb, cV, js, jt, ju, jv, jw, bp, jx, jy, jz, jA, cW int32
	var cX, bq, fc, jB, jC, jD, jE, jF, jG, jH, fd, jI, jJ, aQ, cY, cZ int32
	var jK, fe, c0, jL, jM, ff, jN, jO, jP, jQ, jR, jS, jT, br, jU, jV int32
	var jW, fg, jX, fh, jY, fi, fj, fk, jZ, fl, j0, fm, j1, j2, bs, bt int32
	var bu, j3, j4, fn, j5, bv, j6, c1, j7, bw, c2, j8, j9, ka, bx, kb int32
	var kc, kd, q, c3, ke, kf, g, fo, kg, c4, kh, fp, c5, ki, kj, kk int32
	var kl, km, fq, fr, fs, au, kn, ko, c6, c7, c8, c9, kp, kq, kr, ks int32
	var kt, ku, X, kv, kw, kx, ft, ky, by, kz, fu, bz, av, kA, kB, fv int32
	var kC, kD, fw, fx, ai, bA, kE, y, fy, fz, fA, fB, aR, bB, l, fC int32
	var da, fD, db, kF, dc, kG, kH, kI, kJ, fE, fF, kK, kL, kM, fG, kN int32
	var fH, kO, fI, dd, j, bC, kP, de, kQ, fJ, fK, fL, fM, kR, fN, fO int32
	var kS, df, kT, kU, fP, fQ, dg, bD, dh, fR, fS, fT, di, fU, fV, fW int32
	var dj, aw, dk, bE, O, kV, fX, fY, ax, dl, fZ, f0, dm, f1, dn, bF int32
	var bG, do, bH, kW, kX, bI, kY, kZ, dp, f2, f3, f4, dq, dr, k0, f5 int32
	var k1, bJ, ds, dt, bK, bL, f6, du, f7, aj, bM, f8, f9, ga, dv, gb int32
	var dw, dx, gc, dy, dz, dA, dB, dC, dD, dE, k2, k3, k4, k5, k6, k7 int32
	var gd, k8, k9, dF, dG, la, lb, lc, ld, le, lf, lg, ge, lh, li, gf int32
	var dH, gg, gh, dI, lj, gi, gj, lk, ll, lm, ln, lo, bN, lp, lq, lr int32
	var ls, dJ, dK, dL, gk, lt, lu, lv, lw, lx, ly, lz, gl, lA, lB, aS int32
	var dM, dN, lC, gm, dO, lD, lE, lF, lG, lH, lI, lJ, lK, lL, bO, lM int32
	var lN, lO, lP, gn, lQ, lR, lS, lT, lU, lV, lW, gp, lX, lY, lZ, gq int32
	var gr, l7, gs, dP, dQ, dR, dS, dT, dU, l8, gt, gu, gv, gw, gx, gy int32
	var gz, l9, gA, gB, ak, ma, dV, mb, gC, gD, gE, mc, md, gF, gG, dW int32
	var dX, gH, gI, dY, aT, dZ, d0, d1, d2, d3, me, gJ, bP, bQ, bR, al int32
	var am, n, r, mf, gK, gL, d4, aU, ay, mg, gM, mh, bS, bT, mi, mj int32
	var mk, bU, ml, mm, bV, k, gN, d5, gO, gP, mn, d6, d7, gQ, mo, d8 int32
	var mp, gR, gS, mq, bW, gT, mr, ms, gU, gV, gW, mt, mu, mv, Y, d9 int32
	var mw, bX, bY, mx, my, mz, bZ, mA, mB, gX, ea, gY, mC, mD, b0, b1 int32
	var mE, mF, mG, b2, mH, eb, mI, gZ, mJ, g0, mK, g1, g2, g3, mL, mM int32
	var mN, mO, mP, b3, b4, b5, ec, aV, mQ, mR, mS, b6, mT, ed, g4, ee int32
	var g5, mU, ef, eg, b7, eh, mV, mW, az, P, Q, aW, aX, g6, g7, g8 int32
	var mX, mY, b8, g9, ha, mZ, m0, b9, hb, hc, ei, ej, m1, hd, ek, m2 int32
	var he, el, hf, hg, m3, hh, m4, ca, hi, m5, hj, m6, cb, m7, m8, cc int32
	var aY, aA, m9, em, cd, na, nb, en, aZ, nc, hk, hl, nd, hm, ne, z int32
	var eo, nf, hn, ep, ng, an, aB, ho, nh, ce, hp, hq, cf, cg, ch, ci int32
	var eq, ao, cj, A, ck, Z, aa, ni, aC, hr, nj, cl, cm, ap, nk, nl int32
	var nm, B, nn, no, np, cn, aD, nq, hs, nr, ns, ht, nt, hu, nu, co int32
	var aE, cp, aF, aG, aH, nv, hv, nw, nx, aI, ny, nz, hw, hx, a0, cq int32
	var a1, a2, a3, nA, hy, nB, nC, nD, nE, cr, cs, ct, nF, nG, nH, hz int32
	var hA, nI, hB, ab, aq, ac, ad, ae, af, nJ, a4, nK, hC, hD, nL, nM int32
	var cu, cv, a5, nN, hE, hF, er, hG, hH, hI, hJ, hK, hL, cw, aJ, cx int32
	var a6, aK, a7, a8, nO, es, nP, nQ, hM, nR, et, eu, ev, ew, ex, ey int32
	var ez, nS, nT, cy, cz, a9, ba, bb, bc, bd, nU, cA, nV, hN, hO, eA int32
	var nW, nX, nY, hP, cB, eB, eC, eD, hQ, eE, eF, nZ, be, n0, cC, n1 int32
	var hR, hS, hT, hU, cD, cE, cF, cG, bf, cH, cI, n2, eG, n3, eH, bg int32
	var n4, n5, n6, cJ, n7, n8, aL, eI, n9, hV, hW, hX, cK, oa, eJ, ob int32
	var hY, hZ, h0, oc, bh, od, h1, oe, eK, of, h2, h3, og, h4, h5, bi int32
	var oh, h6, eL, oi, h7, h8, h9, cL, oj, ia, eM, eN, ib, ic, ok, id int32
	var ol, eO, cM, om, cN, on, oo, op, oq, or, bj, ie, h, ig, os, eP int32
	var ot, ih, eQ, ou, ov, ow, ox, oy, ii, ij, ik, il, im, in, io, ip int32
	var iq, eR, oz, ag, ir, eS, oA, is, it, oB, oC, iu, oD, iv, iw, R int32
	var S, s, oE, oF, oG, aM, T, t, oH, ix, oI, oJ, iy, i, iz, oK int32
	var eT, oL, iA, eU, oM, oN, oO, oP, oQ, oR, iB, iC, oS, C, D, E int32
	var F, G, H, I, J, oT, oU, oV, oW, oX, oY, K, oZ, o0, o1 int32
	var u, eV, o2, o3, o4, o5, o6, o7, o8, o9 int64
	_ = lD
	U = 0
	iD = m.G1
	if iD == 2 {
		goto ac
	}
	d = l0
	aN = l1
	ar = l2
	f = l3
	cO = l4
	cP = l5
	bk = l6
	eW = U
	eX = U
	o = U
ad:
	iS = m.G1
	if iS == 2 {
		goto ae
	}
	p = U
af:
	iZ = m.G1
	if iZ == 0 {
		goto ag
	}
	cR = cO
	c = eW
	ah = eX
ah:
	i2 = m.G1
	if i2 == 0 {
		goto ai
	}
	w = cR
	x = cP
	L = bk
aj:
	i3 = m.G1
	e4 = 0
	if base.B2i32(i3 == e4)|base.B2i32(p == e4) != 0 {
		goto ak
	}
	by = ar
al:
	kz = m.G1
	if kz == 0 {
		goto am
	}
	bz = aN
	av = by
an:
	kA = m.G1
	if kA == 0 {
		goto ao
	}
	ai = bz
	bA = av
ap:
	kE = m.G1
	if kE == 0 {
		goto aq
	}
	dk = ai
	bE = bA
	O = ah
ar:
	kV = m.G1
	if kV == 0 {
		goto as
	}
	dz = dk
	dA = bE
	dB = w
	dC = x
	dD = L
	dE = o
at:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(p == 1) != 0 {
		goto au
	}
	gs = dA
av:
	dP = dz
	dQ = gs
	dR = dB
	dS = dC
	dT = dD
	dU = dE
aw:
	l8 = m.G1
	if l8 == 0 {
		goto ax
	}
	gt = dP
	gu = dQ
	gv = dR
	gw = dS
	gx = dT
	gy = O
	gz = dU
ay:
	l9 = m.G1
	if l9 == 0 {
		goto az
	}
	gH = gt
	gI = gu
aA:
	dY = gH
	aT = gI
	dZ = gv
	d0 = gw
	d1 = gx
	d2 = gy
	d3 = gz
y:
	me = m.G1
	if aT != 0 {
		goto aB
	}
	gJ = 1
aC:
	if gJ == 0 {
		aM = aT
		T = f
		t = c
		goto h
	}
	bP = dY
	bQ = aT
	bR = dZ
	al = d0
	am = d1
	n = d2
	r = d3
n:
	mf = m.G1
	if mf == 0 {
		goto aD
	}
	d4 = bP
	aU = bQ
	ay = bR
aE:
	mg = m.G1
	if mg == 0 {
		goto aF
	}
	bS = d4
	bT = aU
aG:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(p == 2) != 0 {
		goto aH
	}
	bU = bT
aI:
	ml = m.G1
	if ml == 0 {
		goto aJ
	}
	bX = bS
	bY = bU
aK:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(p == 3) != 0 {
		goto aL
	}
	bZ = bY
aM:
	mA = m.G1
	if mA == 0 {
		goto aN
	}
	gX = bX
aO:
	ea = gX
	gY = bZ
aP:
	mC = m.G1
	if mC == 0 {
		goto aQ
	}
	b0 = ea
	b1 = gY
aR:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(p == 4) != 0 {
		goto aS
	}
	b2 = b1
aT:
	mH = m.G1
	if mH == 0 {
		goto aU
	}
	b3 = b0
	b4 = b2
	b5 = ay
	ec = al
	aV = am
aV:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(p == 5) != 0 {
		goto aW
	}
	b6 = b4
aX:
	mT = m.G1
	if mT == 0 {
		goto aY
	}
	ef = b3
	eg = b6
	b7 = b5
	eh = ec
aZ:
	mV = m.G1
	if mV == 0 {
		goto a0
	}
	eq = ef
	ao = eg
	cj = b7
	A = eh
	ck = aV
	Z = n
	aa = r
a1:
	ni = m.G1
	if ni == 0 {
		goto a2
	}
	cl = eq
	cm = ao
	ap = cj
a3:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(p == 6) != 0 {
		goto a4
	}
	B = ck
a5:
	nn = m.G1
	if nn == 0 {
		goto a6
	}
	cn = cl
	aD = cm
a7:
	nq = m.G1
	if nq == 0 {
		goto a8
	}
	co = cn
	aE = aD
	cp = ap
	aF = A
	aG = Z
	aH = aa
a9:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(p == 7) != 0 {
		goto ba
	}
	aI = cp
bb:
	ny = m.G1
	if ny == 0 {
		goto bc
	}
	hx = co
	a0 = aE
	cq = aI
	a1 = aF
	a2 = aG
	a3 = aH
bd:
	nA = m.G1
	if nA == 0 {
		goto be
	}
	cr = hx
	cs = a0
	ct = cq
bf:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(p == 8) != 0 {
		goto bg
	}
	hz = cr
bh:
	if B != 0 {
		goto bi
	}
	hA = 3
bj:
	nI = m.G1
	if nI != 0 {
		goto bk
	}
	hB = hA
bl:
	ab = hB
	aq = cs
	ac = ct
	ad = a1
	ae = a2
	af = a3
g:
	nJ = m.G1
	if nJ == 0 {
		goto bm
	}
	hG = ab
	hH = aq
	hI = ac
	hJ = ad
	hK = B
	hL = af
bn:
	cw = hG
	aJ = hH
	cx = hI
	a6 = hJ
	aK = hK
	a7 = ae
	a8 = hL
o:
	nO = m.G1
	if nO == 0 {
		goto bo
	}
	et = cw
	eu = aJ
	ev = cx
	ew = a6
	ex = aK
	ey = a7
	ez = a8
bp:
	nS = m.G1
	if nS == 0 {
		goto bq
	}
br:
	cy = et
	cz = eu
	a9 = ev
	ba = ew
	bb = ex
	bc = ey
	bd = ez
p:
	nU = m.G1
	if nU == 0 {
		goto bs
	}
	cB = cy
	eB = cz
	eC = a9
	eD = ba
	hQ = bb
	eE = bc
	eF = bd
bt:
	nZ = m.G1
	if nZ == 0 {
		goto bu
	}
	hS = cB
	hT = eB
	hU = hQ
bv:
	cD = hS
	cE = hT
	cF = eC
	cG = eD
	bf = hU
	cH = eE
	cI = eF
q:
	n2 = m.G1
	if n2 == 0 {
		goto bw
	}
	eH = cD
	bg = cE
bx:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(p == 9) != 0 {
		goto by
	}
	cJ = bf
bz:
	n7 = m.G1
	if n7 == 0 {
		goto bA
	}
	ii = d
	ij = bg
	ik = f
	il = cJ
	im = c
bB:
	in = ii
	io = ij
	ip = ik
	iq = il
	eR = im
bC:
	oz = m.G1
	if oz == 0 {
		goto bD
	}
	R = io
	S = ip
	s = eR
f:
	oE = m.G1
	if oE == 0 {
		goto bE
	}
bF:
	aM = R
	T = S
	t = s
h:
	oH = m.G1
	if oH == 0 {
		goto bG
	}
bH:
	iB = aM
	iC = t
bI:
	oS = m.G1
	if oS == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 40
	iH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(v)))
	iJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(v)+20))
	iN = *(*int32)(unsafe.Add(a, uint32(v)+24))
	iO = *(*int32)(unsafe.Add(a, uint32(v)+28))
	iP = *(*int32)(unsafe.Add(a, uint32(v)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(v)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = iI
	aN = iR
	ar = iJ
	f = iK
	cO = iL
	cP = iM
	bk = iN
	eW = iO
	eX = iP
	o = iQ
	goto ad
d:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = J
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = I
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 40
	m.StepsLeft = b
	return 0
ae:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	p = iY
	goto af
ag:
	i0 = m.G0
	as = i0 - 640
	m.G0 = as
	cQ = 0
	base.MemoryFill(m, as+12, cQ, int32(120))
	eY = base.B2i32(f == cQ)
	if eY == cQ {
		goto bK
	}
	e0 = eY
bL:
	*(*int32)(unsafe.Add(a, uint32(as)+140)) = bk
	*(*int32)(unsafe.Add(a, uint32(as)+136)) = cP
	*(*int32)(unsafe.Add(a, uint32(as)+132)) = cO
	i1 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cR = i1
	c = as
	ah = e0
	goto ah
bK:
	*(*int64)(unsafe.Add(a, uint32(f+4))) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(d+60)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eZ
	e0 = eZ
	goto bL
ai:
	if cR == 0 {
		goto bM
	}
	e2 = bk
bN:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(d+56))) = bl
	*(*int32)(unsafe.Add(a, uint32(d+48))) = bl
	*(*int32)(unsafe.Add(a, uint32(d+20))) = bl
	e3 = 12
	*(*int64)(unsafe.Add(a, uint32(d+e3))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bl
	w = c + 144
	x = c + e3
	L = e2
	goto aj
bM:
	e1 = (ar - aN) << 1
	if e1 != 0 {
		goto bO
	}
	cS = 20
bP:
	m.StepsLeft = b - 1
	cT = Fn9751(m, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cS
	e2 = cT
	goto bN
bO:
	cS = e1
	goto bP
bQ:
	in = d
	io = ar
	ip = f
	iq = -5
	eR = c
	goto bC
ak:
	i4 = m.G1
	if i4 == 2 {
		goto bR
	}
	e = x
	aO = aN
	e5 = U
	aP = ar
	N = d
	e6 = U
	at = w
	e7 = U
bS:
	jh = m.G1
	if jh == 2 {
		goto bT
	}
	bm = U
bU:
	jo = m.G1
	if jo == 0 {
		goto bV
	}
	bn = e5
	W = e6
	bo = e7
bW:
	jq = m.G1
	if bo != 0 {
		goto bX
	}
	fa = 1
bY:
	cU = 0
	jr = m.G1
	if base.B2i32(jr == cU)|base.B2i32(bm == cU) != 0 {
		goto bZ
	}
	fb = cU
b0:
	if fb != 0 {
		goto b1
	}
	fh = bn
b2:
	jY = m.G1
	if jY == 0 {
		goto b3
	}
	bs = aO
	bt = fh
	bu = bo
b4:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(bm == 1) != 0 {
		goto b5
	}
	bv = bs
b6:
	j6 = m.G1
	if j6 != 0 {
		goto b7
	}
	c1 = base.B2i32(bv < 0)
b8:
	j7 = m.G1
	if j7 == 0 {
		goto b9
	}
	bw = bv
	c2 = c1
ca:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(bm == 2) != 0 {
		goto cb
	}
	bx = bw
cc:
	kb = m.G1
	if kb == 0 {
		goto cd
	}
	fs = bx
ce:
	au = fs
i:
	kn = m.G1
	if kn == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ky = m.G1
	if ky == 1 {
		C = aN
		D = ar
		E = w
		F = x
		G = L
		H = ah
		I = o
		J = 0
		goto d
	}
	by = ft
	goto al
bR:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 32
	i8 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(V)))
	ja = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(V)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(V)+20))
	je = *(*int32)(unsafe.Add(a, uint32(V)+24))
	jf = *(*int32)(unsafe.Add(a, uint32(V)+28))
	jg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e = jc
	aO = jg
	e5 = jd
	aP = ja
	N = jb
	e6 = je
	at = i9
	e7 = jf
	goto bS
r:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = c9
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = c7
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = c8
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 32
	ft = 0
	goto z
bT:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	bm = jn
	goto bU
bV:
	jp = m.G0
	e8 = jp - 48
	m.G0 = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(N+68)))
	bn = e9
	W = e8
	bo = base.B2i32(e9 == 0)
	goto bW
bX:
	fa = jq
	goto bY
bZ:
	fb = fa
	goto b0
b1:
	cV = 0
	js = m.G1
	if js == 2 {
		goto cg
	}
	cW = bn
	cX = 3912
	bq = cV
	fc = cV
ch:
	jB = m.G1
	if jB == 2 {
		goto ci
	}
	fd = cV
cj:
	jI = m.G1
	if jI == 0 {
		goto ck
	}
	cY = cX
	cZ = fc
cl:
	jK = m.G1
	fe = 0
	if base.B2i32(jK == fe)|base.B2i32(fd == fe) != 0 {
		goto cm
	}
	ff = bq
cn:
	jN = m.G1
	if jN == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jX = m.G1
	if jX == 1 {
		c6 = aO
		c7 = bn
		c8 = bo
		c9 = 0
		goto r
	}
	fh = fg
	goto b2
cg:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 16
	jw = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = *(*int32)(unsafe.Add(a, uint32(bp)))
	jy = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	cW = jx
	cX = jy
	bq = jz
	fc = jA
	goto ch
cp:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = c0
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(br))) = cW
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cZ
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 16
	fg = 0
	goto A
ci:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	fd = jH
	goto cj
ck:
	jJ = m.G0
	aQ = jJ - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cX
	cY = aQ + 8
	cZ = aQ
	goto cl
cm:
	c0 = 0
	m.StepsLeft = b - 1
	jL = Fn7369(m, cW, 4075, c0, cY, c0)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		goto cp
	}
	ff = jL
	goto cn
co:
	m.G0 = cZ + 16
	fg = ff
	goto A
b3:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e+16))) = u
	*(*int64)(unsafe.Add(a, uint32(e+24))) = u
	fi = e + 56
	*(*int64)(unsafe.Add(a, uint32(fi))) = u
	fj = -64
	*(*int64)(unsafe.Add(a, uint32(e-fj))) = u
	fk = 72
	*(*int64)(unsafe.Add(a, uint32(e+fk))) = u
	*(*int64)(unsafe.Add(a, uint32(e+80))) = u
	*(*int64)(unsafe.Add(a, uint32(e+88))) = u
	*(*int64)(unsafe.Add(a, uint32(e+96))) = u
	*(*int64)(unsafe.Add(a, uint32(e+104))) = u
	*(*int64)(unsafe.Add(a, uint32(e+112))) = u
	*(*int64)(unsafe.Add(a, uint32(e+40))) = u
	jZ = *(*int32)(unsafe.Add(a, uint32(N+52)))
	*(*int32)(unsafe.Add(a, uint32(e))) = jZ
	fl = 4
	j0 = *(*int32)(unsafe.Add(a, uint32(N+fk)))
	*(*int32)(unsafe.Add(a, uint32(e+fl))) = j0
	fm = 8
	j1 = *(*int32)(unsafe.Add(a, uint32(N+60)))
	*(*int32)(unsafe.Add(a, uint32(e+fm))) = j1
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(N-fj)))
	*(*int32)(unsafe.Add(a, uint32(e+48))) = N
	*(*int32)(unsafe.Add(a, uint32(e+36))) = aP
	*(*int32)(unsafe.Add(a, uint32(e+32))) = aO
	*(*int32)(unsafe.Add(a, uint32(e+12))) = j2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aO
	bs = W + fm
	bt = W + fl
	bu = fi
	goto b4
b5:
	m.StepsLeft = b - 1
	j4 = Fn7059(m, bs, bt, aP, e)
	a = m.M
	b = m.StepsLeft
	fn = 1
	j5 = m.G1
	if j5 == fn {
		c6 = bs
		c7 = bt
		c8 = bu
		c9 = fn
		goto r
	}
	bv = j4
	goto b6
b7:
	c1 = bt
	goto b8
b9:
	if c1 != 0 {
		au = bv
		goto i
	}
	bw = W + 8
	c2 = W + 4
	goto ca
cb:
	m.StepsLeft = b - 1
	j9 = Fn7060(m, at, bw, 0, c2, aP, e)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		c6 = bw
		c7 = c2
		c8 = bu
		c9 = 2
		goto r
	}
	bx = j9
	goto cc
cd:
	if bx < 0 {
		au = bx
		goto i
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if kc <= 0 {
		goto cq
	}
	kd = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	q = Fn9751(m, 44)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 6
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(q+40))) = c3
	*(*int32)(unsafe.Add(a, uint32(q+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+16))) = kd
	*(*int64)(unsafe.Add(a, uint32(q+8))) = 1
	ke = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(q+24))) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if kf < c3 {
		goto cs
	}
	fq = *(*int32)(unsafe.Add(a, uint32(e+104)))
	if fq != 0 {
		goto ct
	}
	fr = e + 72
cu:
	*(*int32)(unsafe.Add(a, uint32(fr))) = q
	*(*int32)(unsafe.Add(a, uint32(at))) = q
	fs = c3
	goto ce
cq:
	au = 0
	goto i
cr:
	au = -5
	goto i
cs:
	if q == 0 {
		goto B
	}
	g = q
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(fo-8) {
		goto cw
	}
	kh = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.StepsLeft = b - 1
	Fn7049(m, kh)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn9752(m, g)
	a = m.M
	b = m.StepsLeft
	if fp != 0 {
		g = fp
		goto cv
	}
B:
	au = -11
	goto i
a:
	m.StepsLeft = b - 1
	Fn9752(m, g)
	a = m.M
	b = m.StepsLeft
	goto B
cx:
	km = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn7049(m, km)
	a = m.M
	b = m.StepsLeft
	goto a
cy:
	kl = *(*int32)(unsafe.Add(a, uint32(g+36)))
	m.StepsLeft = b - 1
	Fn9752(m, kl)
	a = m.M
	b = m.StepsLeft
	goto a
cz:
	kk = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn7049(m, kk)
	a = m.M
	b = m.StepsLeft
	goto a
cA:
	kj = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn7049(m, kj)
	a = m.M
	b = m.StepsLeft
	goto a
cB:
	c5 = *(*int32)(unsafe.Add(a, uint32(g+40)))
	if c5 == 0 {
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.StepsLeft = b - 1
	Fn9752(m, ki)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, c5)
	a = m.M
	b = m.StepsLeft
	goto a
cw:
	switch fo {
	case 0:
	case 1:
		goto cB
	default:
		goto a
	case 4:
		goto cy
	case 5:
		goto cA
	case 6:
		goto cz
	case 7:
		goto cx
	}
	kg = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if kg == 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if c4 == 0 {
		goto a
	}
	if c4 == g+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9752(m, c4)
	a = m.M
	b = m.StepsLeft
	goto a
ct:
	fr = fq
	goto cu
cf:
	ko = *(*int32)(unsafe.Add(a, uint32(e+60)))
	*(*int32)(unsafe.Add(a, uint32(N+12))) = ko
	m.G0 = W + 48
	ft = au
	goto z
am:
	if by != 0 {
		aM = by
		T = f
		t = c
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bz = base.B2i32(fu <= 0)
	av = fu
	goto an
ao:
	if bz != 0 {
		bP = bz
		bQ = av
		bR = w
		al = x
		am = L
		n = ah
		r = o
		goto n
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(kB+8))))
	kC = base.B2i32(fv&128 == 0)
	if fv&128 == 0 {
		bP = kC
		bQ = av
		bR = w
		al = x
		am = L
		n = ah
		r = o
		goto n
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(d+53))))
	fw = kD & 1
	if fw != 0 {
		bP = fw
		bQ = av
		bR = w
		al = x
		am = L
		n = ah
		r = o
		goto n
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ai = fx
	bA = base.B2i32(av == fx)
	goto ap
aq:
	if bA != 0 {
		gt = ai
		gu = bA
		gv = w
		gw = x
		gx = L
		gy = ah
		gz = o
		goto ay
	}
	m.StepsLeft = b - 1
	y = Fn9751(m, ai<<2+4)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto cC
	}
	if ai <= 0 {
		goto C
	}
	fy = ai + 1
	fz = 2
	if fz < fy {
		goto cD
	}
	fA = fz
cE:
	fB = fA<<2 - 4
	if fB == 0 {
		goto C
	}
	base.MemoryFill(m, y+4, int32(0), fB)
C:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	aR = c + 172
	bB = c + 144
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(bB)))
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	if fC != 6 {
		goto cF
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if kH != 1 {
		goto t
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	if kI&4 != 0 {
		goto cG
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if kM == 0 {
		goto t
	}
	fG = l + 24
	kN = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = kN
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	m.StepsLeft = b - 1
	Fn7049(m, l)
	a = m.M
	b = m.StepsLeft
	goto s
cC:
	dY = ai
	aT = -5
	dZ = w
	d0 = x
	d1 = L
	d2 = y
	d3 = o
	goto y
cD:
	fA = fy
	goto cE
D:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	j = fI
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 0
	kP = *(*int32)(unsafe.Add(a, uint32(j)))
	switch kP - 4 {
	case 0:
		goto cH
	case 1:
		df = 8
		goto u
	case 2:
		goto cI
	case 3:
		goto cJ
	case 4, 5:
		goto cK
	default:
		dj = bC
	}
F:
	aw = dj
j:
	dk = fI
	bE = aw
	O = y
	goto ar
t:
	bB = l + 24
	goto s
k:
	goto D
cL:
	fH = l + 8
	kO = *(*int32)(unsafe.Add(a, uint32(fH)))
	if kO != 0 {
		bB = fH
		goto s
	}
	goto k
cF:
	switch fC - 5 {
	case 0:
	default:
		goto k
	case 2:
		goto cL
	case 3, 4:
		goto cM
	}
	db = l + 8
	kF = *(*int32)(unsafe.Add(a, uint32(db)))
	m.StepsLeft = b - 1
	Fn6956(m, db, y, aR)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if kF == dc {
		goto k
	}
	kG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if kG != 5 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7058(m, l, dc)
	a = m.M
	b = m.StepsLeft
	goto D
cM:
	da = l
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn6956(m, da+4, y, aR)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(da+8)))
	if fD != 0 {
		da = fD
		goto cN
	}
	goto k
cG:
	kJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	fE = kJ + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fE
	fF = l + 12
	kK = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(y+kK<<2))) = fE
	kL = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = kL
	goto t
cJ:
	fW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if fW != 0 {
		j = fW
		goto E
	}
	dj = bC
	goto F
cH:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	if kU&8 == 0 {
		goto cO
	}
	fP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 0 < fP {
		goto cP
	}
	fV = bC
cQ:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = fV
	aw = 0
	goto j
u:
	kT = *(*int32)(unsafe.Add(a, uint32(j+df)))
	j = kT
	goto E
cI:
	fL = 24
	fM = 8
	kR = *(*int32)(unsafe.Add(a, uint32(j+fM)))
	if kR != fM {
		df = fL
		goto u
	}
	fN = j + 12
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if dd < fO {
		goto cR
	}
	kS = *(*int32)(unsafe.Add(a, uint32(y+fO<<2)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = kS
	df = fL
	goto u
cK:
	de = j
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(de+4)))
	m.StepsLeft = b - 1
	fJ = Fn6957(m, kQ, y, dd)
	a = m.M
	b = m.StepsLeft
	if fJ != 0 {
		dj = fJ
		goto F
	}
	fK = *(*int32)(unsafe.Add(a, uint32(de+8)))
	if fK != 0 {
		de = fK
		goto cS
	}
	aw = 0
	goto j
cR:
	aw = -208
	goto j
cO:
	aw = -209
	goto j
cP:
	fQ = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if fQ != 0 {
		goto cT
	}
	dg = j + 12
cU:
	bD = bC
	dh = dg
	fR = fP
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(dh)))
	if dd < fS {
		goto cW
	}
	fT = *(*int32)(unsafe.Add(a, uint32(y+fS<<2)))
	if 0 < fT {
		goto cX
	}
	di = bD
cY:
	fU = fR - 1
	if fU != 0 {
		bD = di
		dh = dh + 4
		fR = fU
		goto cV
	}
	fV = di
	goto cQ
cT:
	dg = fQ
	goto cU
cW:
	aw = -208
	goto j
cX:
	*(*int32)(unsafe.Add(a, uint32(dg+bD<<2))) = fT
	di = bD + 1
	goto cY
as:
	if bE != 0 {
		dP = dk
		dQ = bE
		dR = w
		dS = x
		dT = L
		dU = o
		goto aw
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if fX <= 0 {
		bJ = o
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if fY != 0 {
		goto cZ
	}
	ax = c + 84
c0:
	dl = fX + 1
	if dl < 3 {
		goto c1
	}
	fZ = 2
	if dl <= fZ {
		goto c2
	}
	f0 = dl
c3:
	dm = 1
	f1 = f0 - dm
	dn = f1 & -2
	bF = dm
	bG = O + 8
	do = 0
	bH = ax + 4
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bG-4)))
	if 0 < kW {
		goto c5
	}
	bI = bF
c6:
	kY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 0 < kY {
		goto c7
	}
	dp = bI
c8:
	f2 = 8
	f3 = do + 2
	if dn != f3 {
		bF = dp
		bG = bG + f2
		do = f3
		bH = bH + f2
		goto c4
	}
	if f1&dm == 0 {
		bJ = dn
		goto v
	}
	f4 = dp
	dq = dn
	dr = do + 3
c9:
	k0 = *(*int32)(unsafe.Add(a, uint32(O+dr<<2)))
	if k0 <= 0 {
		bJ = dq
		goto v
	}
	f5 = 2
	k1 = *(*int32)(unsafe.Add(a, uint32(ax+dr<<(uint(f5)%32))))
	*(*int32)(unsafe.Add(a, uint32(ax+f4<<(uint(f5)%32)))) = k1
	bJ = dq
v:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dt = 1
	bK = O + 8
	bL = 0
	f6 = bJ
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if int32(uint32(ds)>>(uint(dt)%32))&1 == 0 {
		aj = bL
		bM = f6
		goto G
	}
	du = *(*int32)(unsafe.Add(a, uint32(bK-4)))
	f7 = base.B2i32(31 < du)
	if 31 < du {
		aj = bL
		bM = f7
		goto G
	}
	aj = int32(int64(bL) | int64(int32(1)<<(uint(du)%32)))
	bM = f7
G:
	f8 = dt + 1
	f9 = base.B2i32(f8 == 32)
	if f9 == 0 {
		goto db
	}
	gc = d + 12
	dy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(gc))) = dy
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dy
	dz = gc
	dA = dy
	dB = f9
	dC = aj
	dD = ds
	dE = bM
	goto at
cZ:
	ax = fY
	goto c0
c1:
	f4 = 1
	dq = o
	dr = 1
	goto c9
c2:
	f0 = fZ
	goto c3
c5:
	kX = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bF<<2+ax))) = kX
	bI = bF + 1
	goto c6
c7:
	kZ = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	*(*int32)(unsafe.Add(a, uint32(bI<<2+ax))) = kZ
	dp = bI + 1
	goto c8
db:
	ga = f8 - 1
	if int32(uint32(ds)>>(uint(ga)%32))&2 == 0 {
		dw = aj
		dx = bM
		goto H
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bK)))
	gb = base.B2i32(31 < dv)
	if 31 < dv {
		dw = aj
		dx = gb
		goto H
	}
	dw = int32(int64(aj) | int64(int32(1)<<(uint(dv)%32)))
	dx = gb
H:
	dt = ga + 2
	bK = bK + 8
	bL = dw
	f6 = dx
	goto da
au:
	k3 = m.G1
	if k3 == 2 {
		goto dc
	}
	dF = d
	dG = O
dd:
	la = m.G1
	if la == 2 {
		goto de
	}
	ge = 0
df:
	lh = m.G1
	li = m.G1
	if li != 0 {
		goto dg
	}
	gf = *(*int32)(unsafe.Add(a, uint32(dF+68)))
	dH = gf
	gg = gf
dh:
	if gg != 0 {
		goto di
	}
	gh = lh
dj:
	dI = 0
	lj = m.G1
	if base.B2i32(lj == dI)|base.B2i32(ge == dI) != 0 {
		goto dk
	}
	gi = dI
dl:
	if gi != 0 {
		goto dm
	}
dn:
	gn = 0
	lQ = m.G1
	if lQ == gn {
		gq = gn
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	gr = 1
	l7 = m.G1
	if l7 == gr {
		C = dz
		D = dA
		E = dB
		F = dC
		G = dD
		H = O
		I = dE
		J = gr
		goto d
	}
	gs = gq
	goto av
dc:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 8
	k7 = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(gd)))
	k9 = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	dF = k8
	dG = k9
	goto dd
do:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = 0
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = dH
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = dG
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 8
	gq = 0
	goto I
de:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	ge = lg
	goto df
dg:
	dH = dF
	gg = 1
	goto dh
di:
	gh = 1
	goto dj
dk:
	gi = gh
	goto dl
dm:
	gj = 0
	lk = m.G1
	if lk == 2 {
		goto dp
	}
	dJ = dH
	dK = 3915
	dL = dG
	gk = gj
dq:
	lt = m.G1
	if lt == 2 {
		goto dr
	}
	gl = gj
ds:
	lA = m.G1
	if lA == 0 {
		goto dt
	}
	dM = dK
	dN = gk
du:
	lC = m.G1
	gm = 0
	if base.B2i32(lC == gm)|base.B2i32(gl == gm) != 0 {
		goto dv
	}
dw:
	lF = m.G1
	if lF == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	lP = m.G1
	if lP == 1 {
		goto do
	}
	goto dn
dp:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 16
	lo = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = *(*int32)(unsafe.Add(a, uint32(bN)))
	lq = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	dJ = lp
	dK = lq
	dL = lr
	gk = ls
	goto dq
dy:
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = dO
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 4
	lL = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dJ
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dN
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 16
	goto J
dr:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	gl = lz
	goto ds
dt:
	lB = m.G0
	aS = lB - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dK
	dM = aS + 8
	dN = aS
	goto du
dv:
	dO = 0
	m.StepsLeft = b - 1
	lD = Fn7369(m, dJ, 4075, dO, dM, dO)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		goto dy
	}
	goto dw
dx:
	m.G0 = dN + 16
	goto J
ax:
	m.StepsLeft = b - 1
	Fn9752(m, O)
	a = m.M
	b = m.StepsLeft
	dY = dP
	aT = dQ
	dZ = dR
	d0 = dS
	d1 = dT
	d2 = O
	d3 = dU
	goto y
az:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+144))
	gB = 0
	ak = gA
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = *(*int32)(unsafe.Add(a, uint32(ak)))
	switch ma - 4 {
	case 0:
		goto dz
	case 1:
		goto dA
	case 2:
		gE = 24
		goto L
	case 3:
		goto dB
	case 4, 5:
		goto dC
	default:
		dW = gB
	}
M:
	dX = dW
N:
	gH = gA
	gI = dX
	goto aA
dB:
	gG = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if gG != 0 {
		ak = gG
		goto K
	}
	dW = gB
	goto M
dz:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ak+5))))
	if md&8 != 0 {
		goto dD
	}
	gF = -209
dE:
	dX = gF
	goto N
L:
	mc = *(*int32)(unsafe.Add(a, uint32(ak+gE)))
	ak = mc
	goto K
dA:
	gE = 8
	goto L
dC:
	dV = ak
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dV+4)))
	m.StepsLeft = b - 1
	gC = Fn6958(m, mb)
	a = m.M
	b = m.StepsLeft
	if gC != 0 {
		dW = gC
		goto M
	}
	gD = *(*int32)(unsafe.Add(a, uint32(dV+8)))
	if gD != 0 {
		dV = gD
		goto dF
	}
	dX = 0
	goto N
dD:
	gF = 0
	goto dE
aB:
	gJ = me
	goto aC
aD:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gL = 0
	d4 = gL
	aU = gK
	ay = base.B2i32(gK <= gL)
	goto aE
aF:
	if ay != 0 {
		ea = d4
		gY = aU
		goto aP
	}
	m.StepsLeft = b - 1
	gM = Fn9751(m, aU<<3)
	a = m.M
	b = m.StepsLeft
	if gM != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = gM
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = c
		mh = *(*int32)(unsafe.Add(a, uint32(c)+144))
		bS = mh
		bT = c + 12
		goto aG
	}
	aM = -5
	T = f
	t = c
	goto h
aH:
	m.StepsLeft = b - 1
	mj = Fn6959(m, bS, bT)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		C = bS
		D = bT
		E = ay
		F = al
		G = am
		H = n
		I = r
		J = 2
		goto d
	}
	bU = mj
	goto aI
aJ:
	if bU != 0 {
		R = bU
		S = f
		s = c
		goto f
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bV = 0
	k = mm
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int32)(unsafe.Add(a, uint32(k)))
	if gN != 7 {
		goto dH
	}
	gS = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if base.I32_popcnt(gS) != 1 {
		Y = bV
		goto e
	}
	if 3 < uint32(base.I32_ctz(gS)-10) {
		Y = bV
		goto e
	}
	mq = *(*int32)(unsafe.Add(a, uint32(k+8)))
	k = mq
	goto dG
O:
	if d9 < 0 {
		R = d9
		S = f
		s = c
		goto f
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bX = mw
	bY = c + 12
	goto aK
e:
	d9 = Y
	goto O
dI:
	bW = k + 4
	gT = *(*int32)(unsafe.Add(a, uint32(bW)))
	if gT&384 == 256 {
		goto dJ
	}
dK:
	mt = *(*int32)(unsafe.Add(a, uint32(k+24)))
	m.StepsLeft = b - 1
	mu = Fn6960(m, mt)
	a = m.M
	b = m.StepsLeft
	mv = *(*int32)(unsafe.Add(a, uint32(bW)))
	Y = mu | int32(uint32(mv)>>8)&1
	goto e
dH:
	switch gN - 5 {
	case 0:
	case 1:
		goto dI
	default:
		Y = bV
		goto e
	case 3, 4:
		goto dL
	}
	mo = *(*int32)(unsafe.Add(a, uint32(k+8)))
	m.StepsLeft = b - 1
	d8 = Fn6960(m, mo)
	a = m.M
	b = m.StepsLeft
	mp = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if mp != 0 {
		Y = d8
		goto e
	}
	if d8 != 1 {
		Y = d8
		goto e
	}
	gR = 1
	*(*int32)(unsafe.Add(a, uint32(k+36))) = gR
	d9 = gR
	goto O
dL:
	d5 = k
	gO = bV
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = 1
	mn = *(*int32)(unsafe.Add(a, uint32(d5+4)))
	m.StepsLeft = b - 1
	d6 = Fn6960(m, mn)
	a = m.M
	b = m.StepsLeft
	if d6 != gP {
		goto dN
	}
	d7 = gP
dO:
	gQ = *(*int32)(unsafe.Add(a, uint32(d5+8)))
	if gQ != 0 {
		d5 = gQ
		gO = d7
		goto dM
	}
	Y = d7
	goto e
dN:
	if d6 < 0 {
		Y = d6
		goto e
	}
	d7 = gO
	goto dO
dJ:
	*(*int32)(unsafe.Add(a, uint32(bW))) = gT | 8
	mr = *(*int32)(unsafe.Add(a, uint32(k+24)))
	m.StepsLeft = b - 1
	ms = Fn6968(m, mr)
	a = m.M
	b = m.StepsLeft
	gU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ms != 0 {
		goto dP
	}
	gW = gU
dQ:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = gW & -9
	goto dK
dP:
	gV = gU | 128
	*(*int32)(unsafe.Add(a, uint32(k+4))) = gV
	gW = gV
	goto dQ
aL:
	m.StepsLeft = b - 1
	my = Fn6961(m, bX, bY)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		C = bX
		D = bY
		E = ay
		F = al
		G = am
		H = n
		I = r
		J = 3
		goto d
	}
	bZ = my
	goto aM
aN:
	if bZ != 0 {
		R = bZ
		S = f
		s = c
		goto f
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gX = mB
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = ea
	mD = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b0 = mD
	b1 = c + 12
	goto aR
aS:
	m.StepsLeft = b - 1
	mF = Fn6962(m, b0, d, 0, b1)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		C = b0
		D = b1
		E = ay
		F = al
		G = am
		H = n
		I = r
		J = 4
		goto d
	}
	b2 = mF
	goto aT
aU:
	if b2 != 0 {
		R = b2
		S = f
		s = c
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = eb
	mI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = mI | eb
	*(*int32)(unsafe.Add(a, uint32(d+104))) = 0
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(d+76))) = eV
	gZ = d + 84
	*(*int64)(unsafe.Add(a, uint32(gZ))) = eV
	*(*int64)(unsafe.Add(a, uint32(d+92))) = eV
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g0 = d + 52
	mK = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = mK & 48
	if g1 != 0 {
		goto dR
	}
	g2 = mJ | eb
dS:
	*(*int32)(unsafe.Add(a, uint32(d+40))) = g2
	g3 = d + 100
	mL = *(*int32)(unsafe.Add(a, uint32(g3)))
	m.StepsLeft = b - 1
	Fn9752(m, mL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 0
	mN = *(*int32)(unsafe.Add(a, uint32(d+60)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(d+72)))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = mP
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = c + 12
	b3 = mM
	b4 = c + 172
	b5 = c + 148
	ec = g1
	aV = gZ
	goto aV
dR:
	g2 = -1
	goto dS
aW:
	m.StepsLeft = b - 1
	mR = Fn6963(m, b3, b4, b5)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		C = b3
		D = b4
		E = b5
		F = ec
		G = aV
		H = n
		I = r
		J = 5
		goto d
	}
	b6 = mR
	goto aX
aY:
	if b6 != 0 {
		R = b6
		S = f
		s = c
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+184))
	g4 = ed & 2072
	ee = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if ee&6144 != 0 {
		goto dT
	}
	g5 = 53253
dU:
	*(*int32)(unsafe.Add(a, uint32(aV))) = g4 | g5&ee
	if ed&24 != 0 {
		goto dV
	}
dW:
	mU = *(*int32)(unsafe.Add(a, uint32(c)+220))
	ef = ed
	eg = ee
	b7 = base.B2i32(0 < mU)
	eh = g4
	goto aZ
dT:
	g5 = 20485
	goto dU
dV:
	o2 = *(*int64)(unsafe.Add(a, uint32(c)+172))
	*(*int64)(unsafe.Add(a, uint32(d+88))) = o2
	goto dW
a0:
	if b7 == 0 {
		goto dX
	}
dY:
	az = *(*int32)(unsafe.Add(a, uint32(d+60)))
	P = c + 192
	Q = c + 248
	aW = *(*int32)(unsafe.Add(a, uint32(c+276)))
	if aW == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+220)))
	if aX == 0 {
		goto w
	}
	if 2 < aX {
		ei = aX
		ej = aW
		goto P
	}
	if 2 < aW {
		ei = aX
		ej = aW
		goto P
	}
	g6 = 4
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+224))))
	g8 = base.I32_extend8_s(g7)
	if g8 < 0 {
		b8 = g6
		goto Q
	}
	if g8 == 0 {
		goto dZ
	}
d0:
	mY = int32(*(*int16)(unsafe.Add(a, uint32(g7<<1)+uint32(_consts[76]))))
	b8 = mY
Q:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+280))))
	ha = base.I32_extend8_s(g9)
	if ha < 0 {
		b9 = g6
		goto R
	}
	if ha == 0 {
		goto d1
	}
d2:
	m0 = int32(*(*int16)(unsafe.Add(a, uint32(g9<<1)+uint32(_consts[76]))))
	b9 = m0
R:
	if 1 < aW {
		goto d3
	}
	hb = b8
d4:
	if 1 < aX {
		goto d5
	}
	hc = b9
d6:
	ei = hc
	ej = hb
P:
	m1 = *(*int32)(unsafe.Add(a, uint32(c+272)))
	hd = 0
	ek = ej << (uint(base.B2i32(m1 <= hd)) % 32)
	if ek <= hd {
		goto l
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c+216)))
	he = 0
	el = ei << (uint(base.B2i32(m2 <= he)) % 32)
	if el <= he {
		goto w
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, uint32(c+196)))
	if hg == -1 {
		ca = hf
		goto S
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(P)))
	hh = hg - m3
	if 99 < uint32(hh) {
		ca = el
		goto S
	}
	m4 = int32(*(*int16)(unsafe.Add(a, uint32(hh<<1)+uint32(_consts[77]))))
	ca = el * m4
S:
	hi = *(*int32)(unsafe.Add(a, uint32(c+252)))
	if hi == -1 {
		cb = hf
		goto T
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	hj = hi - m5
	if 99 < uint32(hj) {
		goto d7
	}
	m6 = int32(*(*int16)(unsafe.Add(a, uint32(hj<<1)+uint32(_consts[77]))))
	cb = ek * m6
T:
	if ca < cb {
		goto w
	}
	if cb < ca {
		goto l
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	m8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(m8) <= uint32(m7) {
		goto l
	}
w:
	o3 = *(*int64)(unsafe.Add(a, uint32(Q)+48))
	*(*int64)(unsafe.Add(a, uint32(P)+48)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(Q)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(P))) = o9
l:
	cc = 1
	aY = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+380))
	m9 = base.B2i32(aA <= 0)
	if aA <= 0 {
		cf = aA
		cg = m9
		ch = n
		ci = r
		goto x
	}
	em = 200
	cd = base.I32_div_u_s(em, aA)
	na = base.B2i32(uint32(em) < uint32(aA))
	if uint32(em) < uint32(aA) {
		cf = na
		cg = cd
		ch = n
		ci = r
		goto x
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c)+216))
	en = 0
	aZ = aY * 20 << (uint(base.B2i32(nb <= en)) % 32)
	nc = base.B2i32(aZ <= en)
	if aZ <= en {
		cy = nc
		cz = aY
		a9 = cd
		ba = az
		bb = cc
		bc = n
		bd = aZ
		goto p
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if hl == -1 {
		z = hk
		goto U
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+192))
	hm = hl - nd
	if 99 < uint32(hm) {
		z = aZ
		goto U
	}
	ne = int32(*(*int16)(unsafe.Add(a, uint32(hm<<1)+uint32(_consts[77]))))
	z = aZ * ne
U:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if eo == -1 {
		an = hk
		aB = eo
		goto V
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+360))
	hn = eo - nf
	ep = base.B2i32(uint32(hn) <= 99)
	if ep == 0 {
		goto d8
	}
	ng = int32(*(*int16)(unsafe.Add(a, uint32(hn<<1)+uint32(_consts[77]))))
	an = cd * ng
	aB = ep
V:
	ho = base.B2i32(z < an)
	if z < an {
		cy = an
		cz = aY
		a9 = ho
		ba = az
		bb = cc
		bc = z
		bd = aB
		goto p
	}
	nh = base.B2i32(an < z)
	if an < z {
		cf = nh
		cg = ho
		ch = z
		ci = aB
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+192))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+360))
	hq = base.B2i32(uint32(hp) < uint32(ce))
	if uint32(hp) < uint32(ce) {
		cy = hq
		cz = aY
		a9 = ce
		ba = az
		bb = cc
		bc = z
		bd = aB
		goto p
	}
	cf = hq
	cg = ce
	ch = z
	ci = aB
x:
	eq = cf
	ao = aY
	cj = cg
	A = az
	ck = cc
	Z = ch
	aa = ci
	goto a1
dX:
	mW = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if mW <= 0 {
		et = ef
		eu = eg
		ev = b7
		ew = eh
		ex = aV
		ey = n
		ez = r
		goto bp
	}
	goto dY
dZ:
	mX = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if 1 < mX {
		b8 = 20
		goto Q
	}
	goto d0
d1:
	mZ = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if 1 < mZ {
		b9 = 20
		goto R
	}
	goto d2
d3:
	hb = b8 + 5
	goto d4
d5:
	hc = b9 + 5
	goto d6
d7:
	cb = ek
	goto T
d8:
	an = cd
	aB = ep
	goto V
a2:
	if ao == 0 {
		goto d9
	}
	m.StepsLeft = b - 1
	aC = Fn9751(m, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d+100))) = aC
	if aC == 0 {
		goto ea
	}
	if ao != 0 {
		goto eb
	}
ec:
	hr = aC + ao
	*(*int32)(unsafe.Add(a, uint32(d+104))) = hr
	nj = *(*int32)(unsafe.Add(a, uint32(A+60)))
	cl = aC
	cm = hr
	ap = nj
	goto a3
d9:
	cw = eq
	aJ = 0
	cx = cj
	a6 = A
	aK = ck
	a7 = Z
	a8 = aa
	goto o
ea:
	cw = aC
	aJ = -5
	cx = cj
	a6 = A
	aK = 0
	a7 = Z
	a8 = aa
	goto o
eb:
	base.MemoryCopy(m, aC, c+224, ao)
	goto ec
a4:
	m.StepsLeft = b - 1
	nl = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, cl, cm, A)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		C = cl
		D = cm
		E = ap
		F = A
		G = ck
		H = Z
		I = aa
		J = 6
		goto d
	}
	B = nl
	goto a5
a6:
	no = *(*int32)(unsafe.Add(a, uint32(c)+220))
	np = *(*int32)(unsafe.Add(a, uint32(c)+216))
	cn = base.B2i32(np <= 0)
	aD = no
	goto a7
a8:
	if cn != 0 {
		hx = cn
		a0 = aD
		cq = ap
		a1 = A
		a2 = Z
		a3 = aa
		goto bd
	}
	if aD <= 2 {
		goto ed
	}
ee:
	ht = d + 100
	nt = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = d + 104
	nu = *(*int32)(unsafe.Add(a, uint32(hu)))
	co = 4
	aE = ht
	cp = nt
	aF = hu
	aG = nu
	aH = d + 108
	goto a9
ed:
	hs = 4
	nr = base.B2i32(aD != 2)
	if aD != 2 {
		ab = hs
		aq = nr
		ac = ap
		ad = A
		ae = Z
		af = aa
		goto g
	}
	ns = base.B2i32(B == 0)
	if B == 0 {
		ab = hs
		aq = ns
		ac = ap
		ad = A
		ae = Z
		af = aa
		goto g
	}
	goto ee
ba:
	hv = 1
	m.StepsLeft = b - 1
	nw = Fn6965(m, cp, aG, d, aH, hv)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == hv {
		C = co
		D = aE
		E = cp
		F = aF
		G = B
		H = aG
		I = aH
		J = 7
		goto d
	}
	aI = nw
	goto bb
bc:
	if aI < 3 {
		ab = co
		aq = aE
		ac = aI
		ad = aF
		ae = aG
		af = aH
		goto g
	}
	nz = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aI + nz
	if B != 0 {
		goto ef
	}
	hw = 7
eg:
	ab = hw
	aq = aE
	ac = aI
	ad = aF
	ae = aG
	af = aH
	goto g
ef:
	hw = 6
	goto eg
be:
	if a0 <= 2 {
		goto eh
	}
ei:
	nD = *(*int32)(unsafe.Add(a, uint32(d+104)))
	nE = *(*int32)(unsafe.Add(a, uint32(d+100)))
	cr = nE
	cs = nD
	ct = d + 108
	goto bf
eh:
	hy = 1
	nB = base.B2i32(a0 != 2)
	if a0 != 2 {
		ab = hy
		aq = nB
		ac = cq
		ad = a1
		ae = a2
		af = a3
		goto g
	}
	nC = base.B2i32(B == 0)
	if B == 0 {
		ab = hy
		aq = nC
		ac = cq
		ad = a1
		ae = a2
		af = a3
		goto g
	}
	goto ei
bg:
	m.StepsLeft = b - 1
	nG = Fn6965(m, cr, cs, d, ct, 0)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		C = cr
		D = cs
		E = ct
		F = a1
		G = B
		H = a2
		I = a3
		J = 8
		goto d
	}
	hz = nG
	goto bh
bi:
	hA = 2
	goto bj
bk:
	hB = hz
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(d+76))) = ab
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(d+372))) = a4
	nK = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(d+376))) = nK
	hC = 0
	hD = 1
	if a4 == -1 {
		cw = a4
		aJ = hC
		cx = ac
		a6 = ad
		aK = hD
		a7 = ae
		a8 = af
		goto o
	}
	nL = *(*int32)(unsafe.Add(a, uint32(d+104)))
	nM = *(*int32)(unsafe.Add(a, uint32(d+100)))
	cu = nL - nM
	cv = cu + a4
	a5 = 2147483647
	nN = base.B2i32(uint32(cv) < uint32(a5))
	if uint32(cv) < uint32(a5) {
		goto ej
	}
	hE = a5
ek:
	if cu == -1 {
		goto el
	}
	hF = hE
em:
	if uint32(cu^-1) < uint32(a4) {
		goto en
	}
	er = hF
eo:
	*(*int32)(unsafe.Add(a, uint32(d+80))) = er
	hG = er
	hH = hC
	hI = cv
	hJ = cu
	hK = hD
	hL = nN
	goto bn
ej:
	hE = cv
	goto ek
el:
	hF = a5
	goto em
en:
	er = a5
	goto eo
bo:
	es = d + 96
	nP = *(*int32)(unsafe.Add(a, uint32(es)))
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	hM = nP | nQ&2
	nR = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(es))) = nR&32 | hM
	if aK != 0 {
		cD = es
		cE = aJ
		cF = hM
		cG = a6
		bf = aK
		cH = a7
		cI = a8
		goto q
	}
	R = aJ
	S = f
	s = c
	goto f
bq:
	nT = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if nT <= 0 {
		cB = et
		eB = eu
		eC = ev
		eD = ew
		hQ = ex
		eE = ey
		eF = ez
		goto bt
	}
	goto br
bs:
	base.MemoryCopy(m, d+108, c+384, int32(256))
	*(*int32)(unsafe.Add(a, uint32(d+76))) = 5
	cA = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(d+372))) = cA
	nV = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(d+376))) = nV
	if cA != -1 {
		goto ep
	}
eq:
	eA = d + 96
	nW = *(*int32)(unsafe.Add(a, uint32(eA)))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+368))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+372))
	hP = nY&32 | (nW | nX&2)
	*(*int32)(unsafe.Add(a, uint32(eA))) = hP
	cD = hP
	cE = eA
	cF = a9
	cG = ba
	bf = bb
	cH = bc
	cI = bd
	goto q
ep:
	hN = 2147483646
	if uint32(hN) <= uint32(cA) {
		goto er
	}
	hO = cA
es:
	*(*int32)(unsafe.Add(a, uint32(d+80))) = hO + 1
	goto eq
er:
	hO = hN
	goto es
bu:
	be = d + 96
	n0 = *(*int32)(unsafe.Add(a, uint32(be)))
	cC = n0 | eB&2
	*(*int32)(unsafe.Add(a, uint32(be))) = cC
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if n1 != 0 {
		cD = cB
		cE = cC
		cF = eC
		cG = eD
		bf = be
		cH = eE
		cI = eF
		goto q
	}
	hR = cC | cB&32
	*(*int32)(unsafe.Add(a, uint32(be))) = hR
	hS = hR
	hT = cC
	hU = be
	goto bv
bw:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if eG != 0 {
		goto et
	}
eu:
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eH = n3
	bg = eG
	goto bx
et:
	m.StepsLeft = b - 1
	Fn9752(m, eG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	goto eu
by:
	m.StepsLeft = b - 1
	n5 = Fn6966(m, eH, d)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		C = eH
		D = bg
		E = cF
		F = cG
		G = bf
		H = cH
		I = cI
		J = 9
		goto d
	}
	cJ = n5
	goto bz
bA:
	if cJ == 0 {
		goto ev
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if oq <= 0 {
		bj = bg
		goto m
	}
	or = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9752(m, or)
	a = m.M
	b = m.StepsLeft
	bj = bg
m:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ie == 0 {
		goto W
	}
	h = ie
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(ig-8) {
		goto ex
	}
	ot = *(*int32)(unsafe.Add(a, uint32(h+4)))
	m.StepsLeft = b - 1
	Fn7049(m, ot)
	a = m.M
	b = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn9752(m, h)
	a = m.M
	b = m.StepsLeft
	if ih != 0 {
		h = ih
		goto ew
	}
W:
	ii = d
	ij = bj
	ik = f
	il = cJ
	im = c
	goto bB
ev:
	n8 = 1
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if 536870910 < uint32(aL) {
		goto ey
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if uint32(aL) < uint32(eI) {
		goto ez
	}
	hV = 1
	if uint32(eI) <= uint32(hV) {
		goto eA
	}
	hW = eI
eB:
	hX = hW
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = hX << 1
	if uint32(cK) <= uint32(aL) {
		hX = cK
		goto eC
	}
	oa = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	eJ = Fn9754(m, oa, cK)
	a = m.M
	b = m.StepsLeft
	if eJ == 0 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cK
	ob = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hY = eJ
	hZ = ob
eE:
	*(*uint8)(unsafe.Add(a, uint32(hZ+hY))) = uint8(n8)
	h0 = d + 4
	oc = *(*int32)(unsafe.Add(a, uint32(h0)))
	if uint32(oc) <= uint32(aL) {
		goto eF
	}
eG:
	bh = 0
X:
	if bh != 0 {
		R = bh
		S = f
		s = c
		goto f
	}
	od = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 0 < od {
		goto eH
	}
	cN = bh
eI:
	on = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if on == 0 {
		goto eJ
	}
eK:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 2
	bj = cN
	goto m
ey:
	bh = -226
	goto X
ez:
	n9 = *(*int32)(unsafe.Add(a, uint32(d)))
	hY = n9
	hZ = aL
	goto eE
eA:
	hW = hV
	goto eB
eD:
	bh = -5
	goto X
eF:
	*(*int32)(unsafe.Add(a, uint32(h0))) = aL + 1
	goto eG
eH:
	h1 = 0
	oe = *(*int32)(unsafe.Add(a, uint32(c)))
	if h1 < oe {
		goto eL
	}
eM:
	eO = 0
Y:
	cM = eO
eN:
	om = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9752(m, om)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		aM = cM
		T = f
		t = c
		goto h
	}
	cN = cM
	goto eI
eL:
	eK = h1
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	of = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h2 = of + eK<<3
	h3 = *(*int32)(unsafe.Add(a, uint32(h2+4)))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(h3+5))))
	if og&2 == 0 {
		cM = -11
		goto eN
	}
	h4 = -5
	h5 = *(*int32)(unsafe.Add(a, uint32(h2)))
	bi = h5 + 4
	if bi < 0 {
		eO = h4
		goto Y
	}
	oh = *(*int32)(unsafe.Add(a, uint32(h3+20)))
	h6 = d + 8
	eL = *(*int32)(unsafe.Add(a, uint32(h6)))
	if uint32(bi) <= uint32(eL) {
		goto eP
	}
	h7 = 1
	if uint32(eL) <= uint32(h7) {
		goto eQ
	}
	h8 = eL
eR:
	h9 = h8
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = h9 << 1
	if uint32(cL) < uint32(bi) {
		h9 = cL
		goto eS
	}
	oj = *(*int32)(unsafe.Add(a, uint32(d)))
	ia = 2147483647
	if uint32(ia) <= uint32(cL) {
		goto eT
	}
	eM = cL
eU:
	m.StepsLeft = b - 1
	eN = Fn9754(m, oj, eM)
	a = m.M
	b = m.StepsLeft
	if eN == 0 {
		eO = h4
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	*(*int32)(unsafe.Add(a, uint32(h6))) = eM
	ib = eN
eV:
	*(*int32)(unsafe.Add(a, uint32(ib+h5))) = oh
	ic = d + 4
	ok = *(*int32)(unsafe.Add(a, uint32(ic)))
	if uint32(ok) < uint32(bi) {
		goto eW
	}
eX:
	id = eK + 1
	ol = *(*int32)(unsafe.Add(a, uint32(c)))
	if id < ol {
		eK = id
		goto eO
	}
	goto eM
eP:
	oi = *(*int32)(unsafe.Add(a, uint32(d)))
	ib = oi
	goto eV
eQ:
	h8 = h7
	goto eR
eT:
	eM = ia
	goto eU
eW:
	*(*int32)(unsafe.Add(a, uint32(ic))) = bi
	goto eX
eY:
	op = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if op != 0 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	bj = cN
	goto m
eJ:
	oo = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if oo == 0 {
		goto eY
	}
	goto eK
eZ:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 1
	bj = cN
	goto m
b:
	m.StepsLeft = b - 1
	Fn9752(m, h)
	a = m.M
	b = m.StepsLeft
	goto W
e0:
	oy = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn7049(m, oy)
	a = m.M
	b = m.StepsLeft
	goto b
e1:
	ox = *(*int32)(unsafe.Add(a, uint32(h+36)))
	m.StepsLeft = b - 1
	Fn9752(m, ox)
	a = m.M
	b = m.StepsLeft
	goto b
e2:
	ow = *(*int32)(unsafe.Add(a, uint32(h+24)))
	m.StepsLeft = b - 1
	Fn7049(m, ow)
	a = m.M
	b = m.StepsLeft
	goto b
e3:
	ov = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn7049(m, ov)
	a = m.M
	b = m.StepsLeft
	goto b
e4:
	eQ = *(*int32)(unsafe.Add(a, uint32(h+40)))
	if eQ == 0 {
		goto b
	}
	ou = *(*int32)(unsafe.Add(a, uint32(eQ)))
	m.StepsLeft = b - 1
	Fn9752(m, ou)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, eQ)
	a = m.M
	b = m.StepsLeft
	goto b
ex:
	switch ig {
	case 0:
	case 1:
		goto e4
	default:
		goto b
	case 4:
		goto e1
	case 5:
		goto e3
	case 6:
		goto e2
	case 7:
		goto e0
	}
	os = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if os == 0 {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if eP == 0 {
		goto b
	}
	if eP == h+20 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9752(m, eP)
	a = m.M
	b = m.StepsLeft
	goto b
bD:
	ag = in
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = ag + 4
	eS = *(*int32)(unsafe.Add(a, uint32(ir)))
	if eS == 0 {
		goto e6
	}
	it = ag + 8
	oB = *(*int32)(unsafe.Add(a, uint32(it)))
	if uint32(oB) <= uint32(eS) {
		goto Z
	}
	oC = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	iu = Fn9754(m, oC, eS)
	a = m.M
	b = m.StepsLeft
	if iu == 0 {
		goto Z
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(it))) = oD
	iv = iu
e7:
	*(*int32)(unsafe.Add(a, uint32(ag))) = iv
Z:
	iw = *(*int32)(unsafe.Add(a, uint32(ag+392)))
	if iw != 0 {
		ag = iw
		goto e5
	}
	iB = iq
	iC = eR
	goto bI
e6:
	oA = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn9752(m, oA)
	a = m.M
	b = m.StepsLeft
	is = 0
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = is
	iv = is
	goto e7
bE:
	oF = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if oF <= 0 {
		aM = R
		T = S
		t = s
		goto h
	}
	oG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	Fn9752(m, oG)
	a = m.M
	b = m.StepsLeft
	goto bF
bG:
	if T == 0 {
		goto aa
	}
	ix = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if ix == 0 {
		goto aa
	}
	oI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(T))) = oI
	*(*int32)(unsafe.Add(a, uint32(T+4))) = ix
	oJ = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = oJ
aa:
	iy = *(*int32)(unsafe.Add(a, uint32(t)+144))
	if iy == 0 {
		goto ab
	}
	i = iy
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(iz-8) {
		goto e9
	}
	oL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	Fn7049(m, oL)
	a = m.M
	b = m.StepsLeft
	iA = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn9752(m, i)
	a = m.M
	b = m.StepsLeft
	if iA != 0 {
		i = iA
		goto e8
	}
ab:
	oR = *(*int32)(unsafe.Add(a, uint32(t)+116))
	m.StepsLeft = b - 1
	Fn9752(m, oR)
	a = m.M
	b = m.StepsLeft
	goto bH
c:
	m.StepsLeft = b - 1
	Fn9752(m, i)
	a = m.M
	b = m.StepsLeft
	goto ab
fa:
	oQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn7049(m, oQ)
	a = m.M
	b = m.StepsLeft
	goto c
fb:
	oP = *(*int32)(unsafe.Add(a, uint32(i+36)))
	m.StepsLeft = b - 1
	Fn9752(m, oP)
	a = m.M
	b = m.StepsLeft
	goto c
fc:
	oO = *(*int32)(unsafe.Add(a, uint32(i+24)))
	m.StepsLeft = b - 1
	Fn7049(m, oO)
	a = m.M
	b = m.StepsLeft
	goto c
fd:
	oN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn7049(m, oN)
	a = m.M
	b = m.StepsLeft
	goto c
fe:
	eU = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if eU == 0 {
		goto c
	}
	oM = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.StepsLeft = b - 1
	Fn9752(m, oM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, eU)
	a = m.M
	b = m.StepsLeft
	goto c
e9:
	switch iz {
	case 0:
	case 1:
		goto fe
	default:
		goto c
	case 4:
		goto fb
	case 5:
		goto fd
	case 6:
		goto fc
	case 7:
		goto fa
	}
	oK = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if oK == 0 {
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if eT == 0 {
		goto c
	}
	if eT == i+20 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9752(m, eT)
	a = m.M
	b = m.StepsLeft
	goto c
bJ:
	m.G0 = iC + 640
	m.StepsLeft = b
	return iB
}
func Fn7559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, mB, mC, mD, mE, mF, ac, mG, mH, mI, mJ, mK, mL, mM, mN, mO int32
	var mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, c, H, aC int32
	var ca, h0, ds, a2, h1, a3, a4, fg, bI, a5, a6, h2, bJ, bK, a7, bL int32
	var a8, a9, ba, m2, m3, m4, m5, m6, m7, m8, h, m9, na, fh, fi, nb int32
	var fj, h3, nc, nd, h4, dt, aV, e, ne, h5, du, fk, cb, nf, fl, cc int32
	var dv, dw, ng, h6, nh, h7, ni, nj, fm, nk, aW, nl, nm, nn, h8, h9 int32
	var ia, fn, ib, ic, no, np, fo, bM, g, dx, d, fp, dy, f, aa, nq int32
	var id, ie, ig, nr, ih, ns, nt, ii, ij, fq, fr, fs, ik, nu, ft, bb int32
	var il, nv, im, nw, in, nx, dz, io, cd, ny, ip, fu, fv, iq, ir, is int32
	var nz, it, iu, nA, iv, iw, ix, iy, aL, aD, iz, iA, iB, iC, iD, iE int32
	var iF, I, G, K, L, P, Q, R, T, fw, V, aj, aq, aE, ce, aF int32
	var nB, iG, fx, nC, nD, iH, nE, bc, nF, nG, bd, nH, aM, nI, fy, be int32
	var iI, nJ, iJ, nK, iK, nL, dA, cf, nM, iL, fz, fA, iM, iN, iO, nN int32
	var iP, nO, iQ, iR, aN, aG, iS, nP, bf, dB, nQ, nR, dC, nS, cg, nT int32
	var nU, nV, nW, nX, ch, nY, nZ, n0, n1, n2, dD, iT, iU, iV, iW, n3 int32
	var n4, n5, n6, n7, n8, n9, dE, oa, ob, iX, iY, iZ, fB, oc, od, ci int32
	var cj, ck, dF, oe, i0, dG, of, i1, og, oh, cl, oi, i2, bN, i3, oj int32
	var i4, dH, ok, ol, i5, om, bO, on, fC, oo, i6, op, oq, fD, or, os int32
	var i7, ot, fE, fF, fG, fH, ou, ov, ow, ox, oy, oz, cm, oA, oB, oC int32
	var i8, oD, i9, ak, oE, dI, oF, dJ, oG, oH, oI, ja, jb, jc, oJ, fI int32
	var oK, fJ, dK, dL, fK, bg, oL, jd, aO, je, fL, oM, dM, oN, oO, oP int32
	var fM, oQ, jf, cn, jg, jh, ji, jj, jk, fN, bh, ar, oR, oS, co, jl int32
	var oT, oU, oV, jm, oW, jn, oX, oY, dN, oZ, o0, o1, dO, o2, o3, o4 int32
	var bP, o5, jo, fO, o6, jp, jq, jr, fP, fQ, o7, o8, o9, aX, pa, js int32
	var pb, pc, pd, jt, dP, dQ, pe, pf, pg, ju, ph, pi, jv, jw, cp, fR int32
	var pj, cq, aw, jx, pk, fS, jy, jz, bi, jA, jB, pl, jC, jD, pm, jE int32
	var jF, jG, dR, jH, cr, pn, jI, jJ, fT, fU, fV, bj, jK, jL, po, jM int32
	var pp, jN, jO, aP, aH, aQ, jP, jQ, jR, jS, jT, dS, dT, dU, dV, dW int32
	var dX, dY, pq, jU, cs, aY, ag, ad, aI, ah, ai, pr, dZ, ps, ct, pt int32
	var cu, pu, jV, pv, pw, px, py, pz, jW, pA, pB, d0, fW, pC, pD, pE int32
	var pF, pG, pH, pI, jX, pJ, pK, pL, jY, jZ, fX, j0, j1, fY, pM, j2 int32
	var pN, pO, j3, pP, pQ, pR, pS, pT, pU, pV, pW, j4, pX, pY, pZ, j5 int32
	var p0, bQ, p1, j6, j7, fZ, p2, p3, d1, p4, cv, p5, p6, p7, p8, p9 int32
	var cw, qa, qb, qc, qd, qe, d2, j8, j9, ka, kb, qf, qg, qh, qi, qj int32
	var qk, ql, d3, qm, qn, kc, kd, ke, f0, qo, qp, cx, cy, cz, d4, qq int32
	var kf, d5, qr, kg, qs, qt, cA, qu, kh, bR, ki, qv, kj, d6, qw, qx int32
	var kk, qy, bS, qz, f1, qA, kl, qB, qC, f2, qD, qE, km, qF, f3, f4 int32
	var f5, f6, qG, qH, qI, qJ, qK, qL, cB, qM, qN, qO, kn, qP, ko, kp int32
	var al, an, qQ, d7, qR, d8, qS, qT, qU, kq, f7, qV, cC, qW, kr, qX int32
	var qY, qZ, f8, q0, ks, bk, q1, q2, d9, aR, q3, q4, q5, ea, q6, q7 int32
	var q8, cD, q9, ra, rb, rc, rd, re, rf, rg, cE, rh, ri, rj, rk, rl int32
	var rm, rn, kt, ro, ku, rp, rq, kv, kw, rr, rs, rt, f9, ru, kx, ky int32
	var rv, rw, rx, ry, rz, rA, rB, kz, rC, rD, rE, rF, rG, rH, rI, rJ int32
	var rK, aS, rL, kA, rM, rN, kB, rO, eb, cF, rP, rQ, rR, ga, rS, kC int32
	var rT, kD, W, gb, N, kE, bT, gc, ec, kF, gd, J, kG, ge, gf, gg int32
	var S, X, Y, Z, rU, kH, kI, rV, rW, kJ, rX, kK, kL, kM, rY, rZ int32
	var ed, ee, ef, eg, gh, U, O, r0, kN, ao, kO, am, ap, ab, gi, aJ int32
	var aZ, eh, bl, r1, r2, r3, bm, r4, ei, r5, r6, ej, bn, r7, r8, ek int32
	var r9, cG, sa, sb, sc, sd, se, cH, sf, sg, sh, si, sj, el, kP, kQ int32
	var kR, kS, sk, sl, sm, sn, so, sp, sq, em, sr, ss, kT, kU, kV, gj int32
	var st, su, cI, cJ, cK, en, sv, kW, eo, sw, kX, sx, sy, cL, sz, kY int32
	var bU, kZ, sA, k0, ep, sB, sC, k1, sD, bV, sE, gk, sF, k2, sG, sH int32
	var gl, sI, sJ, k3, sK, gm, gn, gp, gq, sL, sM, sN, sO, sP, sQ, cM int32
	var sR, sS, sT, k4, sU, k5, k6, as, sV, eq, sW, er, sX, sY, sZ, k7 int32
	var k8, s0, gr, s1, gs, es, et, a0, aK, s2, eu, k9, la, lb, bW, lc int32
	var s3, ev, s4, s5, s6, ew, s7, s8, ex, ld, le, lf, au, ey, s9, ta int32
	var cN, lg, tb, tc, td, gt, te, lh, tf, tg, ez, th, ti, tj, eA, tk int32
	var tl, tm, bX, tn, to, tp, li, lj, lk, gu, tq, tr, ts, bY, tt, ll int32
	var tu, tv, lm, tw, eB, eC, tx, ty, tz, ln, lo, lp, tA, lq, lr, ls int32
	var lt, gv, gw, gx, gy, cO, tB, lu, lv, gz, lw, gA, cP, gB, gC, tC int32
	var lx, ly, cQ, lz, cR, bZ, cS, b0, b1, b2, b3, tD, eD, tE, cT, tF int32
	var lA, tG, tH, tI, tJ, tK, lB, tL, tM, eE, gD, tN, tO, tP, tQ, tR int32
	var tS, tT, lC, tU, tV, tW, lD, lE, gE, lF, lG, gF, tX, lH, tY, tZ int32
	var lI, t0, t1, t2, t3, t4, t5, t6, t7, lJ, t8, t9, ua, lK, ub, b4 int32
	var uc, lL, gG, lM, ud, ue, eF, uf, cU, ug, uh, ui, uj, uk, cV, ul int32
	var um, un, uo, up, eG, lN, lO, lP, lQ, uq, ur, us, ut, uu, uv, uw int32
	var eH, ux, uy, lR, lS, lT, gH, uz, uA, cW, cX, cY, eI, uB, lU, eJ int32
	var uC, lV, uD, uE, cZ, uF, lW, b5, lX, uG, lY, eK, uH, uI, lZ, uJ int32
	var b6, uK, gI, uL, l4, uM, uN, gJ, uO, uP, l5, uQ, gK, gL, gM, gN int32
	var uR, uS, uT, uU, uV, uW, c0, uX, uY, uZ, l6, u0, l7, av, l8, b7 int32
	var ax, at, ay, az, aA, aB, u1, eL, u2, eM, u3, u4, u5, l9, ma, u6 int32
	var mb, u7, c1, aT, u8, mc, u9, va, vb, gO, vc, bo, vd, ve, bp, a1 int32
	var vf, vg, vh, eN, vi, vj, vk, c2, vl, vm, vn, vo, vp, vq, vr, vs int32
	var c3, vt, vu, vv, vw, vx, vy, vz, md, vA, me, vB, vC, mf, mg, vD int32
	var vE, vF, gP, vG, mh, mi, vH, vI, vJ, vK, vL, vM, vN, mj, vO, vP int32
	var vQ, vR, vS, vT, vU, vV, vW, bq, vX, mk, vY, vZ, ml, v0, eO, eP int32
	var v1, v2, v3, br, bs, bt, bu, bv, bw, aU, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, v4, v5, v6, v7, v8, v9, wa, mm, wb, wc, c4 int32
	var c5, wd, we, wf, wg, wh, wi, wj, gQ, wk, mn, wl, mo, mp, wm, wn int32
	var gR, wo, eQ, wp, wq, gS, wr, ws, mq, wt, mr, wu, ms, mt, mu, wv int32
	var ww, wx, wy, wz, wA, mv, wB, wC, wD, gT, wE, mw, wF, mx, gU, gV int32
	var gW, gX, gY, eR, gZ, g0, c6, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, he, wG, wH, my, mz, c7, c8, c9, da, b8, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, b9, dl, dm, dn, do, dp, dq, dr int32
	var wI, mA, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, wJ, wK, eS, wL, wM, wN, hB, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, wO, wP, ff, wQ, wR, wS, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, wT, wU, hZ, wV, wW, wX, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, wY int32
	var wZ, w0, w1, w2, w3, ae, w4, w5, w6 int32
	_ = v2
	af = 0
	mB = m.G1
	if mB == 2 {
		goto P
	}
	c = l0
	H = l1
	aC = l2
	ca = l3
	h0 = af
	ds = af
	a2 = af
	h1 = af
	a3 = af
	a4 = af
	fg = af
	bI = af
	a5 = af
	a6 = af
	h2 = af
	bJ = af
	bK = af
	a7 = af
	bL = af
	a8 = af
	a9 = af
	ba = af
Q:
	m2 = m.G1
	if m2 == 2 {
		goto R
	}
	h = af
S:
	m9 = m.G1
	if m9 == 0 {
		goto T
	}
	dt = h0
	aV = h1
	e = h2
U:
	ne = m.G1
	if ne == 0 {
		goto V
	}
	du = ca
	fk = dt
	cb = fg
W:
	nf = m.G1
	if nf == 0 {
		goto X
	}
	cc = du
	dv = fk
	dw = ds
Y:
	ng = m.G1
	if cc != 0 {
		goto Z
	}
	h6 = 1
aa:
	if h6 != 0 {
		goto ab
	}
	aW = dw
ac:
	nl = m.G1
	if nl == 0 {
		goto ad
	}
	bM = aC
	g = cc
	dx = dv
	d = cb
	fp = bI
	dy = bJ
	f = bK
	aa = bL
ae:
	nq = m.G1
	if nq == 0 {
		goto af
	}
	iB = bM
	iC = dx
	iD = aW
	iE = a2
	iF = aV
	I = a4
	G = fp
	K = a5
	L = a6
	P = dy
	Q = a8
	R = a9
	T = ba
ag:
	fw = iB
	V = iC
	aj = iD
	aq = iE
	aE = iF
	ce = a3
	aF = a7
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = m.G1
	if nB == 0 {
		goto ah
	}
	fx = fw
ai:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(h == 1) != 0 {
		goto aj
	}
	bc = fx
ak:
	nF = m.G1
	if nF == 0 {
		goto al
	}
	bd = ce
am:
	nH = m.G1
	if nH == 0 {
		goto an
	}
	bf = bc
	dB = bd
ao:
	nQ = m.G1
	if nQ == 0 {
		goto ap
	}
	dC = aE
aq:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(h == 2) != 0 {
		goto ar
	}
	i9 = dC
as:
	ak = i9
at:
	oE = m.G1
	if oE != 0 {
		goto au
	}
	dI = base.B2i32(uint32(V) <= uint32(aq))
av:
	oF = m.G1
	if oF == 0 {
		goto aw
	}
	dJ = dI
ax:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(h == 3) != 0 {
		goto ay
	}
	ja = aq
az:
	jb = ja
	jc = dJ
aA:
	oJ = m.G1
	if oJ == 0 {
		goto aB
	}
	dK = bf
	dL = jb
	fK = jc
	bg = aF
aC:
	oL = m.G1
	if oL == 0 {
		goto aD
	}
	jd = dK
aE:
	aO = jd
	je = dL
	fL = fK
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = m.G1
	if oM != 0 {
		goto aG
	}
	dM = aO + V
aH:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(h == 4) != 0 {
		goto aI
	}
	fM = dM
aJ:
	oQ = m.G1
	if oQ == 0 {
		goto aK
	}
	ji = aO
	jj = fM
	jk = fL
aL:
	fN = ji
	bh = jj
	ar = jk
q:
	oR = m.G1
	oS = m.G1
	if oS != 0 {
		goto aM
	}
	co = base.B2i32(L == 0)
aN:
	if co != 0 {
		goto aO
	}
	jl = 1
aP:
	if jl != 0 {
		goto aQ
	}
	jn = co
aR:
	oX = m.G1
	if oX == 0 {
		goto aS
	}
	dN = jn
aT:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(h == 6) != 0 {
		goto aU
	}
	dO = dN
aV:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(h == 7) != 0 {
		goto aW
	}
	bP = bh
aX:
	o5 = m.G1
	if o5 == 0 {
		goto aY
	}
	fP = dO
	fQ = bg
aZ:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(h == 8) != 0 {
		goto a0
	}
	aX = fP
a1:
	pa = m.G1
	if pa == 0 {
		goto a2
	}
	dP = bP
	dQ = fQ
a3:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(h == 9) != 0 {
		goto a4
	}
	ju = dP
a5:
	ph = m.G1
	if ph != 0 {
		goto a6
	}
	pi = *(*int32)(unsafe.Add(a, uint32(aX)))
	jv = base.B2i32(pi&3145728 == 2097152)
a7:
	jw = ju
	cp = dQ
	fR = jv
a8:
	pj = m.G1
	if pj == 0 {
		goto a9
	}
	jP = fR
	jQ = V
	jR = aj
	jS = jw
	jT = ar
ba:
	dS = jP
	dT = jQ
	dU = jR
	dV = jS
	dW = ak
	dX = jT
	dY = cp
h:
	pq = m.G1
	if pq != 0 {
		goto bb
	}
	jU = g
bc:
	cs = dS
	aY = jU
	ag = dU
	ad = dV
	aI = dW
	ah = dX
	ai = dY
f:
	pr = m.G1
	if pr != 0 {
		goto bd
	}
	dZ = base.B2i32(aI != 2)
be:
	ps = m.G1
	if ps == 0 {
		goto bf
	}
	ct = dZ
bg:
	pt = m.G1
	if pt == 0 {
		goto bh
	}
	cu = aY
bi:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(h == 10) != 0 {
		goto bj
	}
	bQ = ct
bk:
	p1 = m.G1
	if p1 == 0 {
		goto bl
	}
	j7 = bQ
	fZ = cu
bm:
	p2 = m.G1
	if p2 == 0 {
		goto bn
	}
	d1 = j7
bo:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(h == 11) != 0 {
		goto bp
	}
	ko = aI
bq:
	kp = d1
	al = fZ
	an = ko
br:
	qQ = m.G1
	if qQ != 0 {
		goto bs
	}
	d7 = base.B2i32(uint32(al) <= uint32(ad))
bt:
	qR = m.G1
	if qR == 0 {
		goto bu
	}
	d8 = d7
bv:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(h == 12) != 0 {
		goto bw
	}
	kq = d8
bx:
	f7 = kq
by:
	qV = m.G1
	if qV == 0 {
		goto bz
	}
	cC = f7
bA:
	qW = m.G1
	if cC != 0 {
		goto bB
	}
	kr = 1
bC:
	if kr != 0 {
		goto bD
	}
	bk = H
bE:
	q1 = m.G1
	if q1 == 0 {
		goto bF
	}
	d9 = cC
	aR = aa
bG:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(h == 14) != 0 {
		goto bH
	}
	ea = d9
bI:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(h == 15) != 0 {
		goto bJ
	}
	cD = ea
bK:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(h == 16) != 0 {
		goto bL
	}
bM:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(h == 17) != 0 {
		goto bN
	}
	aS = cD
bO:
	rL = m.G1
	if rL == 0 {
		goto bP
	}
	eb = bk
	cF = g
bQ:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(h == 18) != 0 {
		goto bR
	}
	ga = eb
bS:
	rS = m.G1
	if rS == 0 {
		goto bT
	}
	W = ga
	gb = aS
	N = cF
	kE = al
	bT = ag
	gc = ad
	ec = an
	kF = ah
	gd = I
	J = G
	kG = K
	ge = L
	gf = P
	gg = ai
	S = aR
	X = Q
	Y = R
	Z = T
bU:
	rU = m.G1
	if rU == 0 {
		goto bV
	}
	ef = gb
	eg = kE
	gh = bT
	U = kF
	O = kG
bW:
	r0 = m.G1
	if r0 == 0 {
		goto bX
	}
	kN = gh
	ao = gc
	kO = ec
	am = ge
	ap = gf
bY:
	ab = ef
	gi = eg
	aJ = kN
	aZ = kO
	eh = gd
	bl = gg
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(h == 19) != 0 {
		goto b0
	}
	bm = gi
b1:
	r4 = m.G1
	if r4 == 0 {
		goto b2
	}
	ei = eh
b3:
	r5 = m.G1
	if r5 == 0 {
		goto b4
	}
	ej = bm
	bn = ei
b5:
	r7 = m.G1
	if r7 == 0 {
		goto b6
	}
	ek = ej
b7:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(h == 20) != 0 {
		goto b8
	}
	k5 = aZ
b9:
	k6 = ek
	as = k5
ca:
	sV = m.G1
	if sV != 0 {
		goto cb
	}
	eq = base.B2i32(uint32(ab) <= uint32(aJ))
cc:
	sW = m.G1
	if sW == 0 {
		goto cd
	}
	er = eq
ce:
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(h == 21) != 0 {
		goto cf
	}
	k7 = er
cg:
	k8 = k7
ch:
	s0 = m.G1
	if s0 == 0 {
		goto ci
	}
	es = k8
	et = aJ
	a0 = bn
	aK = bl
cj:
	s2 = m.G1
	if s2 == 0 {
		goto ck
	}
	la = es
	lb = et
cl:
	bW = la
	lc = lb
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s3 = m.G1
	if s3 != 0 {
		goto cn
	}
	ev = ab + bW
co:
	s4 = m.G1
	if base.B2i32(s4 == 0)|base.B2i32(h == 22) != 0 {
		goto cp
	}
	ew = ev
cq:
	s7 = m.G1
	if s7 == 0 {
		goto cr
	}
	le = bW
	lf = ew
cs:
	au = le
	ey = lf
i:
	s9 = m.G1
	ta = m.G1
	if ta != 0 {
		goto ct
	}
	cN = base.B2i32(O == 0)
cu:
	if cN != 0 {
		goto cv
	}
	lg = 1
cw:
	if lg != 0 {
		goto cx
	}
	lh = cN
cy:
	tf = m.G1
	if tf == 0 {
		goto cz
	}
	ez = lh
cA:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(h == 24) != 0 {
		goto cB
	}
	eA = ez
cC:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(h == 25) != 0 {
		goto cD
	}
	bX = a0
cE:
	tn = m.G1
	if tn == 0 {
		goto cF
	}
	gu = eA
cG:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(h == 26) != 0 {
		goto cH
	}
	bY = gu
cI:
	tt = m.G1
	if tt == 0 {
		goto cJ
	}
	eB = bY
	eC = bX
cK:
	tx = m.G1
	if base.B2i32(tx == 0)|base.B2i32(h == 27) != 0 {
		goto cL
	}
	ln = eB
cM:
	lo = ln
	lp = eC
cN:
	tA = m.G1
	if tA != 0 {
		goto cO
	}
	lq = ab + au
	lr = lq
	ls = lq
cP:
	lt = au
	gv = lr
	gw = as
	gx = lp
	gy = aK
	cO = ls
cQ:
	tB = m.G1
	if tB == 0 {
		goto cR
	}
	lv = lt
cS:
	gz = cO
	lw = lv
	gA = gv
	cP = gw
	gB = gx
	gC = gy
cT:
	tC = m.G1
	if tC == 0 {
		goto cU
	}
	ly = lw
cV:
	cQ = gz
	lz = ly
	cR = gA
	bZ = ao
	cS = cP
	b0 = gB
	b1 = am
	b2 = ap
	b3 = gC
cW:
	tD = m.G1
	if tD != 0 {
		goto cX
	}
	eD = base.B2i32(cQ != N)
cY:
	tE = m.G1
	if tE == 0 {
		goto cZ
	}
	cT = eD
c0:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(h == 28) != 0 {
		goto c1
	}
	b4 = cQ
c2:
	uc = m.G1
	if uc == 0 {
		goto c3
	}
	gG = b4
	lM = cT
c4:
	ud = m.G1
	if ud == 0 {
		goto c5
	}
	eF = lM
c6:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(h == 29) != 0 {
		goto c7
	}
	l7 = cS
c8:
	av = gG
	l8 = eF
	b7 = cR
	ax = bZ
	at = l7
	ay = b0
	az = b1
	aA = b2
	aB = b3
c9:
	u1 = m.G1
	if u1 != 0 {
		goto da
	}
	eL = base.B2i32(uint32(av) <= uint32(b7))
db:
	u2 = m.G1
	if u2 == 0 {
		goto dc
	}
	eM = eL
dd:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(h == 30) != 0 {
		goto de
	}
	l9 = eM
df:
	ma = l9
dg:
	u6 = m.G1
	if u6 == 0 {
		goto dh
	}
	c1 = ma
	aT = b7
di:
	u8 = m.G1
	if c1 != 0 {
		goto dj
	}
	mc = 1
dk:
	if mc != 0 {
		goto dl
	}
	bo = W
dm:
	vd = m.G1
	if vd == 0 {
		goto dn
	}
	bp = N
	a1 = c1
do:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(h == 32) != 0 {
		goto dp
	}
	eN = av
dq:
	vi = m.G1
	if base.B2i32(vi == 0)|base.B2i32(h == 33) != 0 {
		goto dr
	}
	c2 = eN
ds:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(h == 34) != 0 {
		goto dt
	}
du:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(h == 35) != 0 {
		goto dv
	}
	bq = c2
dw:
	vX = m.G1
	if vX == 0 {
		goto dx
	}
	eO = bo
	eP = bp
dy:
	v1 = m.G1
	if base.B2i32(v1 == 0)|base.B2i32(h == 36) != 0 {
		goto dz
	}
dA:
	br = eO
	bs = bq
	bt = eP
	bu = a1
	bv = aT
	bw = ax
	aU = at
	bx = U
	by = ay
	bz = J
	bA = O
	bB = az
	bC = aA
	bD = aB
	bE = S
	bF = X
	bG = Y
	bH = Z
e:
	v4 = m.G1
	if v4 == 0 {
		goto dB
	}
dC:
	v5 = m.G1
	if base.B2i32(v5 == 0)|base.B2i32(h == 37) != 0 {
		goto dD
	}
	mw = c
dE:
	wF = m.G1
	if wF != 0 {
		goto dF
	}
	mx = aU
dG:
	gU = mw
	gV = br
	gW = bs
	gX = bt
	gY = mx
	eR = bv
	gZ = h
	g0 = bw
	c6 = aU
	g1 = bx
	g2 = by
	g3 = d
	g4 = bz
	g5 = bA
	g6 = bB
	g7 = e
	g8 = bC
	g9 = f
	ha = bD
	hb = bE
	hc = bF
	hd = bG
	he = bH
r:
	wG = m.G1
	if wG == 0 {
		goto dH
	}
	mz = gU
dI:
	c7 = mz
	c8 = gV
	c9 = gW
	da = gX
	b8 = gY
	db = eR
	dc = gZ
	dd = g0
	de = c6
	df = g1
	dg = g2
	dh = g3
	di = g4
	dj = g5
	dk = g6
	b9 = g7
	dl = g8
	dm = g9
	dn = ha
	do = hb
	dp = hc
	dq = hd
	dr = he
g:
	wI = m.G1
	if wI == 0 {
		goto dJ
	}
	mA = c7
	hf = c8
	hg = c9
	hh = da
	hi = b8
	hj = db
	hk = dc
	hl = dd
	hm = de
	hn = df
	ho = dg
	hp = dh
	hq = di
	hr = dj
	hs = dk
	ht = b9
	hu = dl
	hv = dm
	hw = dn
	hx = do
	hy = dp
	hz = dq
	hA = dr
dK:
	wJ = m.G1
	if wJ == 0 {
		goto dL
	}
	eS = mA
dM:
	wL = m.G1
	if base.B2i32(wL == 0)|base.B2i32(hk == 38) != 0 {
		goto dN
	}
dO:
	wN = m.G1
	if wN == 0 {
		goto dP
	}
	hB = eS
	eT = hf
	eU = hg
	eV = hh
	eW = hi
	eX = hj
	eY = hk
	eZ = hl
	e0 = hm
	e1 = hn
	e2 = ho
	e3 = hp
	e4 = hq
	e5 = hr
	e6 = hs
	e7 = ht
	e8 = hu
	e9 = hv
	fa = hw
	fb = hx
	fc = hy
	fd = hz
	fe = hA
s:
	wO = m.G1
	if wO == 0 {
		goto dQ
	}
	ff = hB
dR:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(eY == 39) != 0 {
		goto dS
	}
dT:
	wS = m.G1
	if wS == 0 {
		goto dU
	}
	hC = ff
	hD = eT
	hE = eU
	hF = eV
	hG = eW
	hH = eX
	hI = eY
	hJ = eZ
	hK = e0
	hL = e1
	hM = e2
	hN = e3
	hO = e4
	hP = e5
	hQ = e6
	hR = e7
	hS = e8
	hT = e9
	hU = fa
	hV = fb
	hW = fc
	hX = fd
	hY = fe
t:
	wT = m.G1
	if wT == 0 {
		goto dV
	}
	hZ = hC
dW:
	wV = m.G1
	if base.B2i32(wV == 0)|base.B2i32(hI == 40) != 0 {
		goto dX
	}
dY:
	wX = m.G1
	if wX == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 88
	mF = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(ac)))
	mH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	mK = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	mL = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	mM = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	mN = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	mO = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	mP = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	mQ = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	mS = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	mT = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	mU = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	mV = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	mW = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	mX = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	mY = *(*int32)(unsafe.Add(a, uint32(ac)+76))
	mZ = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	m0 = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	m1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = mG
	H = m1
	aC = mH
	ca = mI
	h0 = mJ
	ds = mK
	a2 = mL
	h1 = mM
	a3 = mN
	a4 = mO
	fg = mP
	bI = mQ
	a5 = mR
	a6 = mS
	h2 = mT
	bJ = mU
	bK = mV
	a7 = mW
	bL = mX
	a8 = mY
	a9 = mZ
	ba = m0
	goto Q
a:
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = F
	w0 = m.G2
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w2 + 4
	w3 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = i
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+84)) = E
	w4 = m.G2
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = w6 + 88
	m.StepsLeft = b
	return 0
R:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	h = m8
	goto S
T:
	na = m.G0
	fh = 16
	fi = na - fh
	m.G0 = fi
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = aC
	nb = m.G0
	fj = nb - fh
	m.G0 = fj
	h3 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = h3
	nc = *(*int32)(unsafe.Add(a, uint32(h3+8)))
	m.StepsLeft = b - 1
	nd = Fn8479(m, nc)
	a = m.M
	b = m.StepsLeft
	m.G0 = fj + fh
	h4 = base.B2i32(nd != 0)
	dt = base.B2i32(h4 == 0)
	aV = h4
	e = fi
	goto U
V:
	if base.B2i32(dt == 0)&base.B2i32(aC != 2) != 0 {
		mA = c
		hf = H
		hg = aC
		hh = ca
		hi = dt
		hj = ds
		hk = h
		hl = a2
		hm = aV
		hn = a3
		ho = a4
		hp = fg
		hq = bI
		hr = a5
		hs = a6
		ht = e
		hu = bJ
		hv = bK
		hw = a7
		hx = bL
		hy = a8
		hz = a9
		hA = ba
		goto dK
	}
	h5 = int32(uint32(ca) >> 1)
	du = (h5 ^ ca) & 1048576
	fk = 2
	cb = h5
	goto W
X:
	if du != 0 {
		c7 = c
		c8 = H
		c9 = aC
		da = du
		b8 = fk
		db = ds
		dc = h
		dd = a2
		de = aV
		df = a3
		dg = a4
		dh = cb
		di = bI
		dj = a5
		dk = a6
		b9 = e
		dl = bJ
		dm = bK
		dn = a7
		do = bL
		dp = a8
		dq = a9
		dr = ba
		goto g
	}
	fl = 2
	cc = base.B2i32(aC == fl)
	dv = fl
	dw = fl
	goto Y
Z:
	h6 = ng
	goto aa
ab:
	nh = m.G1
	h7 = 0
	if base.B2i32(nh == h7)|base.B2i32(h == h7) != 0 {
		goto d0
	}
	fm = dw
d1:
	nk = m.G1
	if nk == 0 {
		goto d2
	}
d3:
	aW = fm
	goto ac
d0:
	m.StepsLeft = b - 1
	ni = Fn7560(m, aC, c)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		i = c
		j = H
		k = aC
		l = cc
		n = dv
		o = dw
		p = a2
		q = aV
		r = a3
		s = a4
		t = cb
		u = bI
		v = a5
		w = a6
		x = e
		y = bJ
		z = bK
		A = a7
		B = bL
		C = a8
		D = a9
		E = ba
		F = 0
		goto a
	}
	fm = ni
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fm
	goto d3
ad:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	if nm&1 != 0 {
		c7 = c
		c8 = H
		c9 = aC
		da = cc
		b8 = dv
		db = aW
		dc = h
		dd = a2
		de = aV
		df = a3
		dg = a4
		dh = cb
		di = bI
		dj = a5
		dk = a6
		b9 = e
		dl = bJ
		dm = bK
		dn = a7
		do = bL
		dp = a8
		dq = a9
		dr = ba
		goto g
	}
	if c == 0 {
		goto d4
	}
	nn = *(*int32)(unsafe.Add(a, uint32(c+68)))
	h8 = nn & 16777215
d5:
	h9 = 12
	ia = *(*int32)(unsafe.Add(a, uint32(H+h9)))
	fn = H + 16
	ib = 1
	ic = *(*int32)(unsafe.Add(a, uint32(c+h9)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if no&32 != 0 {
		goto d6
	}
	fo = fn
d7:
	bM = h8
	g = fo + ia
	dx = base.B2i32(ic != ib)
	d = fo
	fp = ic
	dy = ib
	f = ia
	aa = fn
	goto ae
d4:
	h8 = 0
	goto d5
d6:
	np = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = np
	goto d7
af:
	if dx != 0 {
		W = H
		gb = bM
		N = g
		kE = dx
		bT = aW
		gc = a2
		ec = aV
		kF = a3
		gd = a4
		J = fp
		kG = a5
		ge = a6
		gf = dy
		gg = a7
		S = aa
		X = a8
		Y = a9
		Z = ba
		goto bU
	}
	id = 0
	if aV != 0 {
		fq = id
		fr = dy
		fs = id
		goto u
	}
	if aW != 2 {
		goto d8
	}
	nt = base.B2i32(bM == 1)
	if bM == 1 {
		goto d9
	}
	ii = 18074915
ea:
	if bM == 1 {
		goto eb
	}
	ij = 1
ec:
	fq = ii
	fr = nt
	fs = ij
u:
	if uint32(g) <= uint32(d) {
		goto v
	}
	ik = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	nu = base.B2i32(0 <= ik)
	if 0 <= ik {
		goto v
	}
	aL = nu
	aD = d
b:
	iz = 2
	if aD != 0 {
		goto ed
	}
	iA = g
ee:
	iB = aL
	iC = iA
	iD = 1048576
	iE = d
	iF = iz
	I = g - 1
	G = g - 3
	K = g - iz
	L = fq
	P = fr
	Q = fs
	R = H + 12
	T = c + 8
	goto ag
d8:
	ie = aW + 16
	ig = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ig&8192 != 0 {
		goto ef
	}
	ih = ie
eg:
	ns = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	fq = ih
	fr = base.B2i32(ig&3145728 != 1048576)
	fs = ns
	goto u
ef:
	nr = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = nr
	goto eg
d9:
	ii = 18074912
	goto ea
eb:
	ij = 3
	goto ec
v:
	if f < 4 {
		fv = d
		goto w
	}
	ft = d & 3
	if ft != 0 {
		goto eh
	}
	dz = d
ei:
	io = g - 3
	if uint32(io) <= uint32(dz) {
		fv = dz
		goto w
	}
	cd = dz
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = *(*int32)(unsafe.Add(a, uint32(cd)))
	ip = ny & -2139062144
	if ip != 0 {
		goto ek
	}
	fu = cd + 4
	if uint32(fu) < uint32(io) {
		cd = fu
		goto ej
	}
	fv = fu
w:
	iq = g - fv
	switch iq - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto el
	default:
		iy = iq
	}
em:
	aL = iy
	aD = 0
	goto b
eh:
	bb = d - ft + 4
	switch ft - 2 {
	case 0:
		goto en
	case 1:
		goto eo
	default:
	}
	il = bb - 3
	nv = int32(*(*int8)(unsafe.Add(a, uint32(il))))
	if nv < 0 {
		aL = bb
		aD = il
		goto b
	}
en:
	im = bb - 2
	nw = int32(*(*int8)(unsafe.Add(a, uint32(im))))
	if nw < 0 {
		aL = bb
		aD = im
		goto b
	}
eo:
	in = bb - 1
	nx = int32(*(*int8)(unsafe.Add(a, uint32(in))))
	if nx < 0 {
		aL = bb
		aD = in
		goto b
	}
	dz = bb
	goto ei
ek:
	aL = cd
	aD = int32(uint32(base.I32_ctz(ip))>>3) + cd
	goto b
x:
	iv = g - 1
	iw = int32(*(*int8)(unsafe.Add(a, uint32(iv))))
	ix = base.B2i32(iw < 0)
	if iw < 0 {
		aL = ix
		aD = iv
		goto b
	}
	iy = ix
	goto em
y:
	it = g - 2
	iu = int32(*(*int8)(unsafe.Add(a, uint32(it))))
	nA = base.B2i32(iu < 0)
	if iu < 0 {
		aL = nA
		aD = it
		goto b
	}
	goto x
el:
	ir = g - 3
	is = int32(*(*int8)(unsafe.Add(a, uint32(ir))))
	nz = base.B2i32(is < 0)
	if is < 0 {
		aL = nz
		aD = ir
		goto b
	}
	goto y
ed:
	iA = aD
	goto ee
ah:
	iG = base.B2i32(uint32(g) <= uint32(V))
	if uint32(g) <= uint32(V) {
		cs = iG
		aY = V
		ag = aj
		ad = aq
		aI = aE
		ah = ce
		ai = aF
		goto f
	}
	fx = iG
	goto ai
aj:
	m.StepsLeft = b - 1
	nD = Fn3503(m, V, g, c)
	a = m.M
	b = m.StepsLeft
	iH = 1
	nE = m.G1
	if nE == iH {
		i = c
		j = H
		k = fx
		l = g
		n = V
		o = aj
		p = aq
		q = aE
		r = ce
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = aF
		B = aa
		C = Q
		D = R
		E = T
		F = iH
		goto a
	}
	bc = nD
	goto ak
al:
	nG = base.B2i32(bc < -1)
	if bc < -1 {
		cs = bc
		aY = V
		ag = aj
		ad = aq
		aI = aE
		ah = nG
		ai = aF
		goto f
	}
	bd = base.B2i32(bc <= 0)
	goto am
an:
	if bd != 0 {
		nP = *(*int32)(unsafe.Add(a, uint32(T)))
		bf = nP
		dB = base.B2i32(aE != 2)
		goto ao
	}
	aM = bc + V
	if uint32(g) <= uint32(aM) {
		goto z
	}
	nI = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if 0 <= nI {
		goto z
	}
	aN = aM
	aG = aM
d:
	iS = 2097152
	if aG != 0 {
		fw = aN
		V = aG
		aj = iS
		ce = bd
		goto p
	}
	dS = aN
	dT = aG
	dU = iS
	dV = aq
	dW = aE
	dX = bd
	dY = aF
	goto h
z:
	if g-aM < 4 {
		fA = aM
		goto A
	}
	fy = aM & 3
	if fy != 0 {
		goto ep
	}
	dA = aM
eq:
	if uint32(G) <= uint32(dA) {
		fA = dA
		goto A
	}
	cf = dA
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = *(*int32)(unsafe.Add(a, uint32(cf)))
	iL = nM & -2139062144
	if iL != 0 {
		goto es
	}
	fz = cf + 4
	if uint32(fz) < uint32(G) {
		cf = fz
		goto er
	}
	fA = fz
A:
	iM = 2097152
	iN = g - fA
	switch iN - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto et
	default:
		cs = iN
		aY = g
		ag = iM
		ad = aq
		aI = aE
		ah = bd
		ai = aF
		goto f
	}
ep:
	be = aM - fy + 4
	switch fy - 2 {
	case 0:
		goto eu
	case 1:
		goto ev
	default:
	}
	iI = be - 3
	nJ = int32(*(*int8)(unsafe.Add(a, uint32(iI))))
	if nJ < 0 {
		aN = be
		aG = iI
		goto d
	}
eu:
	iJ = be - 2
	nK = int32(*(*int8)(unsafe.Add(a, uint32(iJ))))
	if nK < 0 {
		aN = be
		aG = iJ
		goto d
	}
ev:
	iK = be - 1
	nL = int32(*(*int8)(unsafe.Add(a, uint32(iK))))
	if nL < 0 {
		aN = be
		aG = iK
		goto d
	}
	dA = be
	goto eq
es:
	aN = cf
	aG = int32(uint32(base.I32_ctz(iL))>>3) + cf
	goto d
B:
	iQ = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	iR = base.B2i32(0 <= iQ)
	if 0 <= iQ {
		dS = iR
		dT = I
		dU = iM
		dV = aq
		dW = aE
		dX = bd
		dY = aF
		goto h
	}
	aN = iR
	aG = I
	goto d
C:
	iP = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	nO = base.B2i32(iP < 0)
	if iP < 0 {
		aN = nO
		aG = K
		goto d
	}
	goto B
et:
	iO = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	nN = base.B2i32(iO < 0)
	if iO < 0 {
		aN = nN
		aG = G
		goto d
	}
	goto C
ap:
	if dB != 0 {
		ak = aE
		goto at
	}
	nR = *(*int32)(unsafe.Add(a, uint32(R)))
	dC = nR
	goto aq
ar:
	cg = 0
	nT = m.G1
	if nT == 2 {
		goto ew
	}
	dD = dC
	iT = cg
	iU = cg
	iV = cg
	iW = cg
ex:
	n3 = m.G1
	if n3 == 2 {
		goto ey
	}
	dE = cg
ez:
	oa = m.G1
	if oa == 0 {
		goto eA
	}
	ci = iT
	cj = iU
	ck = iV
	dF = iW
eB:
	oe = m.G1
	if oe == 0 {
		goto eC
	}
	dG = dD
eD:
	of = m.G1
	i1 = 0
	if base.B2i32(of == i1)|base.B2i32(dE == i1) != 0 {
		goto eE
	}
	cl = ci
eF:
	oi = m.G1
	if oi == 0 {
		goto eG
	}
	bN = dG
	i3 = cl
eH:
	oj = m.G1
	if oj == 0 {
		goto eI
	}
	dH = i3
eJ:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(dE == 1) != 0 {
		goto eK
	}
	bO = dH
eL:
	on = m.G1
	if on == 0 {
		goto eM
	}
	fC = cj
eN:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(dE == 2) != 0 {
		goto eO
	}
	fD = bN
eP:
	or = m.G1
	if or == 0 {
		goto eQ
	}
eR:
	i7 = bO
eS:
	ot = m.G1
	if ot == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	oD = m.G1
	if oD == 1 {
		i = c
		j = H
		k = bf
		l = g
		n = V
		o = aj
		p = aq
		q = dC
		r = dB
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = aF
		B = aa
		C = Q
		D = R
		E = T
		F = 2
		goto a
	}
	i9 = i8
	goto as
ew:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 20
	nX = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, uint32(ch)))
	nZ = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	n1 = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	n2 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	dD = nY
	iT = n2
	iU = nZ
	iV = n0
	iW = n1
	goto ex
j:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = fH
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = fE
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = fF
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = fG
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = dF
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 20
	i8 = 0
	goto D
ey:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 4
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	dE = n9
	goto ez
eA:
	ob = m.G0
	iX = ob - 16
	m.G0 = iX
	iY = dD + 17
	iZ = 24
	if uint32(iZ) < uint32(iY) {
		goto eU
	}
	fB = iZ
eV:
	m.StepsLeft = b - 1
	oc = Fn4472(m, fB)
	a = m.M
	b = m.StepsLeft
	od = *(*int32)(unsafe.Add(a, _consts[12]))
	ci = base.B2i32(oc == 0)
	cj = fB
	ck = iX
	dF = od
	goto eB
eU:
	fB = iY
	goto eV
eC:
	if ci != 0 {
		bN = dD
		i3 = ci
		goto eH
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = i0
	dG = i0
	goto eD
eE:
	m.StepsLeft = b - 1
	og = Fn4356(m, dG, dF, 5, cj)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		fE = dG
		fF = ci
		fG = cj
		fH = 0
		goto j
	}
	cl = og
	goto eF
eG:
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint32(cl+16))) = uint8(i2)
	*(*int32)(unsafe.Add(a, uint32(cl+12))) = i2
	i7 = cl
	goto eS
eI:
	i4 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = i4
	dH = i4
	goto eJ
eK:
	m.StepsLeft = b - 1
	ol = Fn4356(m, dH, dF, 8197, 24)
	a = m.M
	b = m.StepsLeft
	i5 = 1
	om = m.G1
	if om == i5 {
		fE = bN
		fF = dH
		fG = cj
		fH = i5
		goto j
	}
	bO = ol
	goto eL
eM:
	*(*int32)(unsafe.Add(a, uint32(bO+20))) = bN
	*(*int64)(unsafe.Add(a, uint32(bO+12))) = 0
	fC = bO + 16
	goto eN
eO:
	i6 = 1
	m.StepsLeft = b - 1
	op = Fn4508(m, bN, i6)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == i6 {
		fE = bN
		fF = bO
		fG = fC
		fH = 2
		goto j
	}
	fD = op
	goto eP
eQ:
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	os = 0
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(os)
	goto eR
eT:
	m.G0 = ck + 16
	i8 = i7
	goto D
au:
	dI = dB
	goto av
aw:
	if dI != 0 {
		jb = aq
		jc = dI
		goto aA
	}
	dJ = V - aq
	goto ax
ay:
	m.StepsLeft = b - 1
	oH = Fn7455(m, ak, aq, dJ)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		i = c
		j = H
		k = bf
		l = g
		n = V
		o = aj
		p = aq
		q = ak
		r = dJ
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = aF
		B = aa
		C = Q
		D = R
		E = T
		F = 3
		goto a
	}
	ja = oH
	goto az
aB:
	fI = g - V
	oK = base.B2i32(fI < bf)
	if fI < bf {
		goto eW
	}
	fJ = bf
eX:
	dK = fJ
	dL = base.B2i32(fJ < 3)
	fK = 1
	bg = oK
	goto aC
eW:
	fJ = fI
	goto eX
aD:
	if dL != 0 {
		fN = dK
		bh = dL
		ar = fK
		goto q
	}
	jd = dK - 1
	goto aE
aG:
	dM = je
	goto aH
aI:
	m.StepsLeft = b - 1
	oO = Fn3503(m, V, dM, c)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		i = c
		j = H
		k = aO
		l = g
		n = V
		o = aj
		p = dM
		q = ak
		r = fL
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = bg
		B = aa
		C = Q
		D = R
		E = T
		F = 4
		goto a
	}
	fM = oO
	goto aJ
aK:
	jf = base.B2i32(-1 <= fM)
	if jf == 0 {
		goto eY
	}
	cn = 1
	jg = aO - cn
	jh = base.B2i32(3 < uint32(aO+cn))
	if 3 < uint32(aO+cn) {
		aO = jg
		je = jh
		fL = cn
		goto aF
	}
	ji = jg
	jj = jh
	jk = cn
	goto aL
eY:
	fN = aO
	bh = jf
	ar = aO
	goto q
aM:
	co = fN
	goto aN
aO:
	jl = oR
	goto aP
aQ:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(h == 5) != 0 {
		goto eZ
	}
	jm = co
e0:
	oW = m.G1
	if oW == 0 {
		jw = bh
		cp = bg
		fR = P
		goto a8
	}
	jn = jm
	goto aR
eZ:
	m.StepsLeft = b - 1
	oU = Fn7455(m, ak, L, Q)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		i = c
		j = H
		k = co
		l = g
		n = V
		o = aj
		p = bh
		q = ak
		r = ar
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = bg
		B = aa
		C = Q
		D = R
		E = T
		F = 5
		goto a
	}
	jm = oU
	goto e0
aS:
	oY = *(*int32)(unsafe.Add(a, _consts[12]))
	dN = oY
	goto aT
aU:
	m.StepsLeft = b - 1
	o0 = Fn7417(m, dN, V, ar, c)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		i = c
		j = H
		k = dN
		l = g
		n = V
		o = aj
		p = bh
		q = ak
		r = ar
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = bg
		B = aa
		C = Q
		D = R
		E = T
		F = 6
		goto a
	}
	dO = o0
	goto aV
aW:
	m.StepsLeft = b - 1
	o3 = Fn8668(m, dO)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		i = c
		j = H
		k = dO
		l = g
		n = V
		o = aj
		p = bh
		q = ak
		r = ar
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = bg
		B = aa
		C = Q
		D = R
		E = T
		F = 7
		goto a
	}
	bP = o3
	goto aX
aY:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	fO = base.B2i32(jo&32 == 0)
	if jo&32 == 0 {
		goto e1
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	jp = o6
e2:
	if jp != d {
		hB = c
		eT = H
		eU = aa
		eV = g
		eW = V
		eX = aj
		eY = h
		eZ = bP
		e0 = ak
		e1 = ar
		e2 = I
		e3 = d
		e4 = G
		e5 = K
		e6 = L
		e7 = e
		e8 = P
		e9 = f
		fa = fO
		fb = aa
		fc = Q
		fd = R
		fe = T
		goto s
	}
	jq = *(*int32)(unsafe.Add(a, uint32(R)))
	jr = base.B2i32(f != jq)
	if f != jq {
		hB = c
		eT = H
		eU = jr
		eV = g
		eW = V
		eX = aj
		eY = h
		eZ = bP
		e0 = ak
		e1 = ar
		e2 = I
		e3 = d
		e4 = G
		e5 = K
		e6 = L
		e7 = e
		e8 = P
		e9 = f
		fa = fO
		fb = aa
		fc = Q
		fd = R
		fe = T
		goto s
	}
	fP = jr
	fQ = fO
	goto aZ
e1:
	jp = aa
	goto e2
a0:
	m.StepsLeft = b - 1
	o8 = Fn7560(m, bP, c)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		i = c
		j = H
		k = fP
		l = g
		n = V
		o = aj
		p = bP
		q = ak
		r = ar
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = fQ
		B = aa
		C = Q
		D = R
		E = T
		F = 8
		goto a
	}
	aX = o8
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aX
	js = aX + 16
	pb = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if pc&32 != 0 {
		goto e3
	}
	jt = js
e4:
	dP = jt
	dQ = pb
	goto a3
e3:
	pd = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = pd
	goto e4
a4:
	m.StepsLeft = b - 1
	pf = Fn7455(m, ak, dP, dQ)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		i = c
		j = H
		k = aX
		l = g
		n = V
		o = aj
		p = dP
		q = ak
		r = ar
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = dQ
		B = aa
		C = Q
		D = R
		E = T
		F = 9
		goto a
	}
	ju = pf
	goto a5
a6:
	jv = aX
	goto a7
a9:
	if fR != 0 {
		goto e5
	}
	cq = aj
e6:
	aw = V + ar
	if uint32(aw) < uint32(g) {
		goto e7
	}
e8:
	if g-aw < 4 {
		fV = aw
		bj = ar
		goto E
	}
	fS = aw & 3
	jy = 0
	jz = base.B2i32(fS == jy)
	if jz == jy {
		goto e9
	}
	dR = aw
	jH = jz
fa:
	if uint32(G) <= uint32(dR) {
		fV = dR
		bj = jH
		goto E
	}
	cr = dR
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = *(*int32)(unsafe.Add(a, uint32(cr)))
	jI = pn & -2139062144
	jJ = 0
	fT = base.B2i32(jI == jJ)
	if fT == jJ {
		goto fc
	}
	fU = cr + 4
	if uint32(fU) < uint32(G) {
		cr = fU
		goto fb
	}
	fV = fU
	bj = fT
E:
	jK = g - fV
	switch jK - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto fd
	default:
		cs = jK
		aY = g
		ag = cq
		ad = aw
		aI = ak
		ah = bj
		ai = cp
		goto f
	}
e5:
	cq = 2097152
	goto e6
c:
	if aH != 0 {
		fw = aP
		V = aH
		aj = cq
		aq = aw
		aE = ak
		ce = aQ
		aF = cp
		goto p
	}
	jP = aP
	jQ = aH
	jR = cq
	jS = aw
	jT = aQ
	goto ba
e7:
	jx = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	pk = base.B2i32(jx < 0)
	if jx < 0 {
		aP = pk
		aH = aw
		aQ = ar
		goto c
	}
	goto e8
e9:
	bi = aw - fS + 4
	switch fS - 2 {
	case 0:
		goto fe
	case 1:
		goto ff
	default:
	}
	jA = bi - 3
	jB = int32(*(*int8)(unsafe.Add(a, uint32(jA))))
	pl = base.B2i32(jB < 0)
	if jB < 0 {
		aP = bi
		aH = jA
		aQ = pl
		goto c
	}
fe:
	jC = bi - 2
	jD = int32(*(*int8)(unsafe.Add(a, uint32(jC))))
	pm = base.B2i32(jD < 0)
	if jD < 0 {
		aP = bi
		aH = jC
		aQ = pm
		goto c
	}
ff:
	jE = bi - 1
	jF = int32(*(*int8)(unsafe.Add(a, uint32(jE))))
	jG = base.B2i32(jF < 0)
	if jF < 0 {
		aP = bi
		aH = jE
		aQ = jG
		goto c
	}
	dR = bi
	jH = jG
	goto fa
fc:
	aP = cr
	aH = int32(uint32(base.I32_ctz(jI))>>3) + cr
	aQ = fT
	goto c
F:
	jN = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	jO = base.B2i32(0 <= jN)
	if 0 <= jN {
		dS = jO
		dT = I
		dU = cq
		dV = aw
		dW = ak
		dX = bj
		dY = cp
		goto h
	}
	aP = jO
	aH = I
	aQ = bj
	goto c
G:
	jM = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	pp = base.B2i32(jM < 0)
	if jM < 0 {
		aP = pp
		aH = K
		aQ = bj
		goto c
	}
	goto F
fd:
	jL = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	po = base.B2i32(jL < 0)
	if jL < 0 {
		aP = po
		aH = G
		aQ = bj
		goto c
	}
	goto G
bb:
	jU = dT
	goto bc
bd:
	dZ = cs
	goto be
bf:
	if dZ != 0 {
		kp = dZ
		al = aY
		an = aI
		goto br
	}
	ct = base.B2i32(g != aY)
	goto bg
bh:
	if ct != 0 {
		j7 = ct
		fZ = aY
		goto bm
	}
	cu = 2
	goto bi
bj:
	jV = 0
	pv = m.G1
	if pv == 2 {
		goto fg
	}
	d0 = H
	fW = jV
fh:
	pC = m.G1
	if pC == 2 {
		goto fi
	}
	jX = jV
fj:
	pJ = m.G1
	pK = m.G1
	if pK != 0 {
		goto fk
	}
	pL = *(*int32)(unsafe.Add(a, uint32(d0)))
	jY = 127
	jZ = int32(uint32(pL)>>22) & jY
	fX = jZ
	j0 = base.B2i32(jZ != jY)
fl:
	if j0 != 0 {
		goto fm
	}
	j1 = 1
fn:
	fY = 0
	pM = m.G1
	if base.B2i32(pM == fY)|base.B2i32(jX == fY) != 0 {
		goto fo
	}
	j2 = fY
fp:
	if j2 != 0 {
		goto fq
	}
	j3 = fX
fr:
	pP = m.G1
	if pP == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	p0 = m.G1
	if p0 == 1 {
		i = c
		j = H
		k = ct
		l = g
		n = cu
		o = ag
		p = ad
		q = aI
		r = ah
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = ai
		B = aa
		C = Q
		D = R
		E = T
		F = 10
		goto a
	}
	bQ = j5
	goto bk
fg:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 8
	pz = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(pz)))
	pA = *(*int32)(unsafe.Add(a, uint32(jW)))
	pB = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	d0 = pA
	fW = pB
	goto fh
ft:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = 0
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 4
	pW = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = d0
	*(*int32)(unsafe.Add(a, uint32(j4)+4)) = fX
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 8
	j5 = 0
	goto H
fi:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	jX = pI
	goto fj
fk:
	fX = fW
	j0 = fW
	goto fl
fm:
	j1 = pJ
	goto fn
fo:
	j2 = j1
	goto fp
fq:
	m.StepsLeft = b - 1
	pN = Fn3462(m, d0)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		goto ft
	}
	j3 = pN
	goto fr
fs:
	m.StepsLeft = b - 1
	pQ = Fn3469(m, j3)
	a = m.M
	b = m.StepsLeft
	j5 = pQ
	goto H
bl:
	j6 = base.B2i32(c != bQ)
	if c != bQ {
		c7 = j6
		c8 = H
		c9 = bQ
		da = g
		b8 = cu
		db = ag
		dc = h
		dd = ad
		de = aI
		df = ah
		dg = I
		dh = d
		di = G
		dj = K
		dk = L
		b9 = e
		dl = P
		dm = f
		dn = ai
		do = aa
		dp = Q
		dq = R
		dr = T
		goto g
	}
	gU = j6
	gV = H
	gW = bQ
	gX = g
	gY = cu
	eR = ag
	gZ = h
	g0 = ad
	c6 = H
	g1 = ah
	g2 = I
	g3 = d
	g4 = G
	g5 = K
	g6 = L
	g7 = e
	g8 = P
	g9 = f
	ha = ai
	hb = aa
	hc = Q
	hd = R
	he = T
	goto r
bn:
	p3 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	d1 = p3
	goto bo
bp:
	cv = 0
	p5 = m.G1
	if p5 == 2 {
		goto fu
	}
	d2 = d1
	j8 = cv
	j9 = cv
	ka = cv
	kb = cv
fv:
	qf = m.G1
	if qf == 2 {
		goto fw
	}
	d3 = cv
fx:
	qm = m.G1
	if qm == 0 {
		goto fy
	}
	cx = j8
	cy = j9
	cz = ka
	d4 = kb
fz:
	qq = m.G1
	if qq == 0 {
		goto fA
	}
	d5 = d2
fB:
	qr = m.G1
	kg = 0
	if base.B2i32(qr == kg)|base.B2i32(d3 == kg) != 0 {
		goto fC
	}
	cA = cx
fD:
	qu = m.G1
	if qu == 0 {
		goto fE
	}
	bR = d5
	ki = cA
fF:
	qv = m.G1
	if qv == 0 {
		goto fG
	}
	d6 = ki
fH:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(d3 == 1) != 0 {
		goto fI
	}
	bS = d6
fJ:
	qz = m.G1
	if qz == 0 {
		goto fK
	}
	f1 = cy
fL:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(d3 == 2) != 0 {
		goto fM
	}
	f2 = bR
fN:
	qD = m.G1
	if qD == 0 {
		goto fO
	}
fP:
	km = bS
fQ:
	qF = m.G1
	if qF == 0 {
		goto fR
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qP = m.G1
	if qP == 1 {
		i = c
		j = H
		k = d1
		l = g
		n = fZ
		o = ag
		p = ad
		q = aI
		r = ah
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = ai
		B = aa
		C = Q
		D = R
		E = T
		F = 11
		goto a
	}
	ko = kn
	goto bq
fu:
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 - 20
	p9 = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(p9)))
	qa = *(*int32)(unsafe.Add(a, uint32(cw)))
	qb = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	qc = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	qd = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	qe = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	d2 = qa
	j8 = qe
	j9 = qb
	ka = qc
	kb = qd
	goto fv
k:
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = f6
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 4
	qL = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = f3
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = d4
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 20
	kn = 0
	goto I
fw:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 4
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	d3 = ql
	goto fx
fy:
	qn = m.G0
	kc = qn - 16
	m.G0 = kc
	kd = d2 + 17
	ke = 24
	if uint32(ke) < uint32(kd) {
		goto fS
	}
	f0 = ke
fT:
	m.StepsLeft = b - 1
	qo = Fn4472(m, f0)
	a = m.M
	b = m.StepsLeft
	qp = *(*int32)(unsafe.Add(a, _consts[12]))
	cx = base.B2i32(qo == 0)
	cy = f0
	cz = kc
	d4 = qp
	goto fz
fS:
	f0 = kd
	goto fT
fA:
	if cx != 0 {
		bR = d2
		ki = cx
		goto fF
	}
	kf = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = kf
	d5 = kf
	goto fB
fC:
	m.StepsLeft = b - 1
	qs = Fn4356(m, d5, d4, 5, cy)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		f3 = d5
		f4 = cx
		f5 = cy
		f6 = 0
		goto k
	}
	cA = qs
	goto fD
fE:
	kh = 0
	*(*uint8)(unsafe.Add(a, uint32(cA+16))) = uint8(kh)
	*(*int32)(unsafe.Add(a, uint32(cA+12))) = kh
	km = cA
	goto fQ
fG:
	kj = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = kj
	d6 = kj
	goto fH
fI:
	m.StepsLeft = b - 1
	qx = Fn4356(m, d6, d4, 8197, 24)
	a = m.M
	b = m.StepsLeft
	kk = 1
	qy = m.G1
	if qy == kk {
		f3 = bR
		f4 = d6
		f5 = cy
		f6 = kk
		goto k
	}
	bS = qx
	goto fJ
fK:
	*(*int32)(unsafe.Add(a, uint32(bS+20))) = bR
	*(*int64)(unsafe.Add(a, uint32(bS+12))) = 0
	f1 = bS + 16
	goto fL
fM:
	kl = 1
	m.StepsLeft = b - 1
	qB = Fn4508(m, bR, kl)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == kl {
		f3 = bR
		f4 = bS
		f5 = f1
		f6 = 2
		goto k
	}
	f2 = qB
	goto fN
fO:
	*(*int32)(unsafe.Add(a, uint32(f1))) = f2
	qE = 0
	*(*uint8)(unsafe.Add(a, uint32(f2))) = uint8(qE)
	goto fP
fR:
	m.G0 = cz + 16
	kn = km
	goto I
bs:
	d7 = kp
	goto bt
bu:
	if d7 != 0 {
		f7 = d7
		goto by
	}
	d8 = al - ad
	goto bv
bw:
	m.StepsLeft = b - 1
	qT = Fn7455(m, an, ad, d8)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		i = c
		j = H
		k = d8
		l = g
		n = al
		o = ag
		p = ad
		q = an
		r = ah
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = ai
		B = aa
		C = Q
		D = R
		E = T
		F = 12
		goto a
	}
	kq = qT
	goto bx
bz:
	if uint32(g) <= uint32(al) {
		br = H
		bs = f7
		bt = g
		bu = al
		bv = ag
		bw = ad
		aU = an
		bx = ah
		by = I
		bz = G
		bA = K
		bB = L
		bC = P
		bD = ai
		bE = aa
		bF = Q
		bG = R
		bH = T
		goto e
	}
	cC = base.B2i32(L == 0)
	goto bA
bB:
	kr = qW
	goto bC
bD:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(h == 13) != 0 {
		goto fU
	}
	f8 = H
fV:
	q0 = m.G1
	if q0 == 0 {
		goto fW
	}
	bk = f8
	goto bE
fU:
	m.StepsLeft = b - 1
	qY = Fn7455(m, an, L, Q)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		i = c
		j = H
		k = cC
		l = g
		n = al
		o = ag
		p = ad
		q = an
		r = ah
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = ai
		B = aa
		C = Q
		D = R
		E = T
		F = 13
		goto a
	}
	f8 = qY
	goto fV
fW:
	if P != 0 {
		goto fX
	}
	ks = ag
fY:
	br = f8
	bs = cC
	bt = g
	bu = al
	bv = ks
	bw = ad
	aU = an
	bx = ah
	by = I
	bz = G
	bA = K
	bB = L
	bC = P
	bD = ai
	bE = aa
	bF = Q
	bG = R
	bH = T
	goto e
fX:
	ks = 2097152
	goto fY
bF:
	q2 = *(*int32)(unsafe.Add(a, _consts[12]))
	d9 = g - al
	aR = q2
	goto bG
bH:
	m.StepsLeft = b - 1
	q4 = Fn7417(m, aR, al, d9, c)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		i = c
		j = bk
		k = d9
		l = g
		n = al
		o = ag
		p = ad
		q = an
		r = ah
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = ai
		B = aR
		C = Q
		D = R
		E = T
		F = 14
		goto a
	}
	ea = q4
	goto bI
bJ:
	m.StepsLeft = b - 1
	q7 = Fn8668(m, ea)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == 1 {
		i = c
		j = bk
		k = ea
		l = g
		n = al
		o = ag
		p = ad
		q = an
		r = ah
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = ai
		B = aR
		C = Q
		D = R
		E = T
		F = 15
		goto a
	}
	cD = q7
	goto bK
bL:
	ra = m.G1
	if ra == 2 {
		goto fZ
	}
	cE = bk
f0:
	rh = m.G1
	if rh == 2 {
		goto f1
	}
	kt = 0
f2:
	ro = m.G1
	if ro == 0 {
		goto f3
	}
	kw = d
f4:
	rr = m.G1
	if rr == 0 {
		goto f5
	}
	f9 = cE
f6:
	ru = m.G1
	kx = 0
	if base.B2i32(ru == kx)|base.B2i32(kt == kx) != 0 {
		goto f7
	}
f8:
	rw = m.G1
	if rw == 0 {
		goto f9
	}
J:
	rH = m.G1
	if rH == 1 {
		i = c
		j = bk
		k = cD
		l = g
		n = al
		o = ag
		p = ad
		q = an
		r = ah
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = ai
		B = aR
		C = Q
		D = R
		E = T
		F = 16
		goto a
	}
	goto bM
fZ:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 4
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	cE = rg
	goto f0
ga:
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = ky
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	kz = 4
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + kz
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = f9
	rE = m.G2
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = rG + kz
	goto J
f1:
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk - 4
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	kt = rn
	goto f2
f3:
	ku = cE + 16
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+1)))
	if rp&32 != 0 {
		goto gb
	}
	kv = ku
gc:
	kw = base.B2i32(kv != d)
	goto f4
gb:
	rq = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = rq
	goto gc
f5:
	if kw == 0 {
		goto gd
	}
ge:
	rt = *(*int32)(unsafe.Add(a, _consts[78]))
	f9 = rt
	goto f6
gd:
	rs = *(*int32)(unsafe.Add(a, uint32(cE+12)))
	if f == rs {
		goto J
	}
	goto ge
f7:
	ky = 0
	m.StepsLeft = b - 1
	Fn3887(m, f9, 16899821, ky)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == 1 {
		goto ga
	}
	goto f8
f9:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	rJ = Fn7560(m, cD, c)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		i = c
		j = bk
		k = cD
		l = g
		n = al
		o = ag
		p = ad
		q = an
		r = ah
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = ai
		B = aR
		C = Q
		D = R
		E = T
		F = 17
		goto a
	}
	aS = rJ
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aS
	kA = aS + 16
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if rM&32 != 0 {
		goto gf
	}
	kB = kA
gg:
	rO = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	eb = rO
	cF = kB
	goto bQ
gf:
	rN = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = rN
	goto gg
bR:
	m.StepsLeft = b - 1
	rQ = Fn7455(m, an, cF, eb)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == 1 {
		i = c
		j = eb
		k = aS
		l = cF
		n = al
		o = ag
		p = ad
		q = an
		r = ah
		s = I
		t = d
		u = G
		v = K
		w = L
		x = e
		y = P
		z = f
		A = ai
		B = aR
		C = Q
		D = R
		E = T
		F = 18
		goto a
	}
	ga = rQ
	goto bS
bT:
	kC = 2097152
	rT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if rT&3145728 == kC {
		goto gh
	}
	kD = ag
gi:
	br = ga
	bs = aS
	bt = cF
	bu = al
	bv = kD
	bw = ad
	aU = an
	bx = ah
	by = I
	bz = G
	bA = K
	bB = L
	bC = P
	bD = ai
	bE = aR
	bF = Q
	bG = R
	bH = T
	goto e
gh:
	kD = kC
	goto gi
bV:
	kH = 0
	if ec != 0 {
		ed = kH
		ee = kH
		goto l
	}
	if bT != 2 {
		goto gj
	}
	kK = 3
	kL = gb - kK
	if uint32(kK) < uint32(kL) {
		goto gk
	}
	kM = kL << 2
	rY = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[79])))
	rZ = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[80])))
	ed = rY
	ee = rZ
l:
	ef = d
	eg = base.B2i32(uint32(N) <= uint32(d))
	gh = d
	U = ee
	O = ed
	goto bW
gj:
	kI = bT + 16
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+1)))
	if rV&32 != 0 {
		goto gl
	}
	kJ = kI
gm:
	rX = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	ed = kJ
	ee = rX
	goto l
gl:
	rW = *(*int32)(unsafe.Add(a, uint32(kI)))
	kJ = rW
	goto gm
gk:
	ed = 18074928
	ee = 1
	goto l
bX:
	if eg != 0 {
		cQ = ef
		lz = eg
		cR = gh
		bZ = gc
		cS = ec
		b0 = gd
		b1 = ge
		b2 = gf
		b3 = gg
		goto cW
	}
	kN = ef
	ao = J << 1
	kO = 2
	am = W + 12
	ap = c + 8
	goto bY
b0:
	m.StepsLeft = b - 1
	r2 = Fn3503(m, ab, N, c)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		i = c
		j = W
		k = ab
		l = N
		n = gi
		o = aJ
		p = ao
		q = aZ
		r = U
		s = eh
		t = d
		u = J
		v = O
		w = am
		x = e
		y = ap
		z = f
		A = bl
		B = S
		C = X
		D = Y
		E = Z
		F = 19
		goto a
	}
	bm = r2
	goto b1
b2:
	if bm < -1 {
		gz = ab
		lw = bm
		gA = aJ
		cP = aZ
		gB = eh
		gC = bl
		goto cT
	}
	ei = base.B2i32(bm <= 0)
	goto b3
b4:
	if ei == 0 {
		lt = bm
		gv = aJ
		gw = aZ
		gx = ei
		gy = bl
		cO = ab + bm
		goto cQ
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	ej = base.B2i32(aZ != 2)
	bn = r6
	goto b5
b6:
	if ej != 0 {
		k6 = ej
		as = aZ
		goto ca
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(am)))
	ek = r8
	goto b7
b8:
	cG = 0
	sa = m.G1
	if sa == 2 {
		goto gn
	}
	el = ek
	kP = cG
	kQ = cG
	kR = cG
	kS = cG
gp:
	sk = m.G1
	if sk == 2 {
		goto gq
	}
	em = cG
gr:
	sr = m.G1
	if sr == 0 {
		goto gs
	}
	cI = kP
	cJ = kQ
	cK = kR
	en = kS
gt:
	sv = m.G1
	if sv == 0 {
		goto gu
	}
	eo = el
gv:
	sw = m.G1
	kX = 0
	if base.B2i32(sw == kX)|base.B2i32(em == kX) != 0 {
		goto gw
	}
	cL = cI
gx:
	sz = m.G1
	if sz == 0 {
		goto gy
	}
	bU = eo
	kZ = cL
gz:
	sA = m.G1
	if sA == 0 {
		goto gA
	}
	ep = kZ
gB:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(em == 1) != 0 {
		goto gC
	}
	bV = ep
gD:
	sE = m.G1
	if sE == 0 {
		goto gE
	}
	gk = cJ
gF:
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(em == 2) != 0 {
		goto gG
	}
	gl = bU
gH:
	sI = m.G1
	if sI == 0 {
		goto gI
	}
gJ:
	k3 = bV
gK:
	sK = m.G1
	if sK == 0 {
		goto gL
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	sU = m.G1
	if sU == 1 {
		i = c
		j = W
		k = ab
		l = N
		n = ek
		o = aJ
		p = ao
		q = aZ
		r = U
		s = bn
		t = d
		u = J
		v = O
		w = am
		x = e
		y = ap
		z = f
		A = bl
		B = S
		C = X
		D = Y
		E = Z
		F = 20
		goto a
	}
	k5 = k4
	goto b9
gn:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 20
	se = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(se)))
	sf = *(*int32)(unsafe.Add(a, uint32(cH)))
	sg = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	sh = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	si = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	sj = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	el = sf
	kP = sj
	kQ = sg
	kR = sh
	kS = si
	goto gp
m:
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = gq
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + 4
	sQ = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = gm
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = gn
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = gp
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = en
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 20
	k4 = 0
	goto K
gq:
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn - 4
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	em = sq
	goto gr
gs:
	ss = m.G0
	kT = ss - 16
	m.G0 = kT
	kU = el + 17
	kV = 24
	if uint32(kV) < uint32(kU) {
		goto gM
	}
	gj = kV
gN:
	m.StepsLeft = b - 1
	st = Fn4472(m, gj)
	a = m.M
	b = m.StepsLeft
	su = *(*int32)(unsafe.Add(a, _consts[12]))
	cI = base.B2i32(st == 0)
	cJ = gj
	cK = kT
	en = su
	goto gt
gM:
	gj = kU
	goto gN
gu:
	if cI != 0 {
		bU = el
		kZ = cI
		goto gz
	}
	kW = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = kW
	eo = kW
	goto gv
gw:
	m.StepsLeft = b - 1
	sx = Fn4356(m, eo, en, 5, cJ)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		gm = eo
		gn = cI
		gp = cJ
		gq = 0
		goto m
	}
	cL = sx
	goto gx
gy:
	kY = 0
	*(*uint8)(unsafe.Add(a, uint32(cL+16))) = uint8(kY)
	*(*int32)(unsafe.Add(a, uint32(cL+12))) = kY
	k3 = cL
	goto gK
gA:
	k0 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = k0
	ep = k0
	goto gB
gC:
	m.StepsLeft = b - 1
	sC = Fn4356(m, ep, en, 8197, 24)
	a = m.M
	b = m.StepsLeft
	k1 = 1
	sD = m.G1
	if sD == k1 {
		gm = bU
		gn = ep
		gp = cJ
		gq = k1
		goto m
	}
	bV = sC
	goto gD
gE:
	*(*int32)(unsafe.Add(a, uint32(bV+20))) = bU
	*(*int64)(unsafe.Add(a, uint32(bV+12))) = 0
	gk = bV + 16
	goto gF
gG:
	k2 = 1
	m.StepsLeft = b - 1
	sG = Fn4508(m, bU, k2)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == k2 {
		gm = bU
		gn = bV
		gp = gk
		gq = 2
		goto m
	}
	gl = sG
	goto gH
gI:
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	sJ = 0
	*(*uint8)(unsafe.Add(a, uint32(gl))) = uint8(sJ)
	goto gJ
gL:
	m.G0 = cK + 16
	k4 = k3
	goto K
cb:
	eq = k6
	goto cc
cd:
	if eq != 0 {
		k8 = eq
		goto ch
	}
	er = ab - aJ
	goto ce
cf:
	m.StepsLeft = b - 1
	sY = Fn7455(m, as, aJ, er)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
		i = c
		j = W
		k = ab
		l = N
		n = er
		o = aJ
		p = ao
		q = as
		r = U
		s = bn
		t = d
		u = J
		v = O
		w = am
		x = e
		y = ap
		z = f
		A = bl
		B = S
		C = X
		D = Y
		E = Z
		F = 21
		goto a
	}
	k7 = sY
	goto cg
ci:
	gr = N - ab
	s1 = base.B2i32(gr < bn)
	if gr < bn {
		goto gO
	}
	gs = bn
gP:
	es = J
	et = gs
	a0 = base.B2i32(gs <= ao)
	aK = s1
	goto cj
gO:
	gs = gr
	goto gP
ck:
	if a0 != 0 {
		au = es
		ey = et
		goto i
	}
	eu = et - es
	k9 = base.B2i32(eu <= J)
	if eu <= J {
		au = eu
		ey = k9
		goto i
	}
	la = eu
	lb = k9
	goto cl
cn:
	ev = lc
	goto co
cp:
	m.StepsLeft = b - 1
	s5 = Fn3503(m, ab, ev, c)
	a = m.M
	b = m.StepsLeft
	s6 = m.G1
	if s6 == 1 {
		i = c
		j = W
		k = ab
		l = N
		n = bW
		o = ev
		p = ao
		q = as
		r = U
		s = a0
		t = d
		u = J
		v = O
		w = am
		x = e
		y = ap
		z = f
		A = aK
		B = S
		C = X
		D = Y
		E = Z
		F = 22
		goto a
	}
	ew = s5
	goto cq
cr:
	s8 = base.B2i32(ew < -1)
	if ew < -1 {
		au = bW
		ey = s8
		goto i
	}
	ex = bW - J
	ld = base.B2i32(J < ex)
	if J < ex {
		bW = ex
		lc = ld
		goto cm
	}
	le = ex
	lf = ld
	goto cs
ct:
	cN = ey
	goto cu
cv:
	lg = s9
	goto cw
cx:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(h == 23) != 0 {
		goto gQ
	}
	gt = cN
gR:
	te = m.G1
	if te == 0 {
		lo = gt
		lp = a0
		goto cN
	}
	lh = gt
	goto cy
gQ:
	m.StepsLeft = b - 1
	tc = Fn7455(m, as, O, U)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		i = c
		j = W
		k = ab
		l = N
		n = au
		o = cN
		p = ao
		q = as
		r = U
		s = a0
		t = d
		u = J
		v = O
		w = am
		x = e
		y = ap
		z = f
		A = aK
		B = S
		C = X
		D = Y
		E = Z
		F = 23
		goto a
	}
	gt = tc
	goto gR
cz:
	tg = *(*int32)(unsafe.Add(a, _consts[12]))
	ez = tg
	goto cA
cB:
	m.StepsLeft = b - 1
	ti = Fn7417(m, ez, ab, au, c)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		i = c
		j = W
		k = ab
		l = N
		n = au
		o = ez
		p = ao
		q = as
		r = U
		s = a0
		t = d
		u = J
		v = O
		w = am
		x = e
		y = ap
		z = f
		A = aK
		B = S
		C = X
		D = Y
		E = Z
		F = 24
		goto a
	}
	eA = ti
	goto cC
cD:
	m.StepsLeft = b - 1
	tl = Fn8668(m, eA)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		i = c
		j = W
		k = ab
		l = N
		n = au
		o = eA
		p = ao
		q = as
		r = U
		s = a0
		t = d
		u = J
		v = O
		w = am
		x = e
		y = ap
		z = f
		A = aK
		B = S
		C = X
		D = Y
		E = Z
		F = 25
		goto a
	}
	bX = tl
	goto cE
cF:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if to&32 != 0 {
		goto gS
	}
	li = S
gT:
	if li != d {
		hC = c
		hD = W
		hE = ab
		hF = N
		hG = au
		hH = S
		hI = h
		hJ = ao
		hK = as
		hL = U
		hM = bX
		hN = d
		hO = J
		hP = O
		hQ = am
		hR = e
		hS = ap
		hT = f
		hU = aK
		hV = S
		hW = X
		hX = Y
		hY = Z
		goto t
	}
	lj = *(*int32)(unsafe.Add(a, uint32(am)))
	lk = base.B2i32(f != lj)
	if f != lj {
		hC = c
		hD = W
		hE = ab
		hF = N
		hG = au
		hH = lk
		hI = h
		hJ = ao
		hK = as
		hL = U
		hM = bX
		hN = d
		hO = J
		hP = O
		hQ = am
		hR = e
		hS = ap
		hT = f
		hU = aK
		hV = S
		hW = X
		hX = Y
		hY = Z
		goto t
	}
	gu = lk
	goto cG
gS:
	tp = *(*int32)(unsafe.Add(a, uint32(S)))
	li = tp
	goto gT
cH:
	m.StepsLeft = b - 1
	tr = Fn7560(m, bX, c)
	a = m.M
	b = m.StepsLeft
	ts = m.G1
	if ts == 1 {
		i = c
		j = W
		k = ab
		l = N
		n = au
		o = gu
		p = ao
		q = as
		r = U
		s = bX
		t = d
		u = J
		v = O
		w = am
		x = e
		y = ap
		z = f
		A = aK
		B = S
		C = X
		D = Y
		E = Z
		F = 26
		goto a
	}
	bY = tr
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bY
	ll = bY + 16
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+1)))
	if tu&32 != 0 {
		goto gU
	}
	lm = ll
gV:
	tw = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	eB = tw
	eC = lm
	goto cK
gU:
	tv = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = tv
	goto gV
cL:
	m.StepsLeft = b - 1
	ty = Fn7455(m, as, eC, eB)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		i = c
		j = W
		k = ab
		l = N
		n = au
		o = eB
		p = ao
		q = as
		r = U
		s = eC
		t = d
		u = J
		v = O
		w = am
		x = e
		y = ap
		z = f
		A = aK
		B = S
		C = X
		D = Y
		E = Z
		F = 27
		goto a
	}
	ln = ty
	goto cM
cO:
	lr = lo
	ls = ab
	goto cP
cR:
	lu = base.B2i32(uint32(cO) < uint32(N))
	if uint32(cO) < uint32(N) {
		ab = cO
		gi = lu
		aJ = gv
		aZ = gw
		eh = gx
		bl = gy
		goto bZ
	}
	lv = lu
	goto cS
cU:
	lx = base.B2i32(cP != 2)
	if cP != 2 {
		av = gz
		l8 = lx
		b7 = gA
		ax = ao
		at = cP
		ay = gB
		az = am
		aA = ap
		aB = gC
		goto c9
	}
	ly = lx
	goto cV
cX:
	eD = lz
	goto cY
cZ:
	if eD != 0 {
		gG = cQ
		lM = eD
		goto c4
	}
	cT = 2
	goto c0
c1:
	lA = 0
	tG = m.G1
	if tG == 2 {
		goto gW
	}
	eE = W
	gD = lA
gX:
	tN = m.G1
	if tN == 2 {
		goto gY
	}
	lC = lA
gZ:
	tU = m.G1
	tV = m.G1
	if tV != 0 {
		goto g0
	}
	tW = *(*int32)(unsafe.Add(a, uint32(eE)))
	lD = 127
	lE = int32(uint32(tW)>>22) & lD
	gE = lE
	lF = base.B2i32(lE != lD)
g1:
	if lF != 0 {
		goto g2
	}
	lG = 1
g3:
	gF = 0
	tX = m.G1
	if base.B2i32(tX == gF)|base.B2i32(lC == gF) != 0 {
		goto g4
	}
	lH = gF
g5:
	if lH != 0 {
		goto g6
	}
	lI = gE
g7:
	t0 = m.G1
	if t0 == 0 {
		goto g8
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ub = m.G1
	if ub == 1 {
		i = c
		j = W
		k = cQ
		l = N
		n = cT
		o = cR
		p = bZ
		q = cS
		r = U
		s = b0
		t = d
		u = J
		v = O
		w = b1
		x = e
		y = b2
		z = f
		A = b3
		B = S
		C = X
		D = Y
		E = Z
		F = 28
		goto a
	}
	b4 = lK
	goto c2
gW:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 8
	tK = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(tK)))
	tL = *(*int32)(unsafe.Add(a, uint32(lB)))
	tM = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	eE = tL
	gD = tM
	goto gX
g9:
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = 0
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 + 4
	t7 = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = eE
	*(*int32)(unsafe.Add(a, uint32(lJ)+4)) = gE
	t8 = m.G2
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = ua + 8
	lK = 0
	goto L
gY:
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ - 4
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	lC = tT
	goto gZ
g0:
	gE = gD
	lF = gD
	goto g1
g2:
	lG = tU
	goto g3
g4:
	lH = lG
	goto g5
g6:
	m.StepsLeft = b - 1
	tY = Fn3462(m, eE)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == 1 {
		goto g9
	}
	lI = tY
	goto g7
g8:
	m.StepsLeft = b - 1
	t1 = Fn3469(m, lI)
	a = m.M
	b = m.StepsLeft
	lK = t1
	goto L
c3:
	lL = base.B2i32(c != b4)
	if c != b4 {
		c7 = lL
		c8 = W
		c9 = b4
		da = N
		b8 = cT
		db = cR
		dc = h
		dd = bZ
		de = cS
		df = U
		dg = b0
		dh = d
		di = J
		dj = O
		dk = b1
		b9 = e
		dl = b2
		dm = f
		dn = b3
		do = S
		dp = X
		dq = Y
		dr = Z
		goto g
	}
	gU = lL
	gV = W
	gW = b4
	gX = N
	gY = cT
	eR = 2097152
	gZ = h
	g0 = bZ
	c6 = W
	g1 = U
	g2 = b0
	g3 = d
	g4 = J
	g5 = O
	g6 = b1
	g7 = e
	g8 = b2
	g9 = f
	ha = b3
	hb = S
	hc = X
	hd = Y
	he = Z
	goto r
c5:
	ue = *(*int32)(unsafe.Add(a, uint32(W+12)))
	eF = ue
	goto c6
c7:
	cU = 0
	ug = m.G1
	if ug == 2 {
		goto ha
	}
	eG = eF
	lN = cU
	lO = cU
	lP = cU
	lQ = cU
hb:
	uq = m.G1
	if uq == 2 {
		goto hc
	}
	eH = cU
hd:
	ux = m.G1
	if ux == 0 {
		goto he
	}
	cW = lN
	cX = lO
	cY = lP
	eI = lQ
hf:
	uB = m.G1
	if uB == 0 {
		goto hg
	}
	eJ = eG
hh:
	uC = m.G1
	lV = 0
	if base.B2i32(uC == lV)|base.B2i32(eH == lV) != 0 {
		goto hi
	}
	cZ = cW
hj:
	uF = m.G1
	if uF == 0 {
		goto hk
	}
	b5 = eJ
	lX = cZ
hl:
	uG = m.G1
	if uG == 0 {
		goto hm
	}
	eK = lX
hn:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(eH == 1) != 0 {
		goto ho
	}
	b6 = eK
hp:
	uK = m.G1
	if uK == 0 {
		goto hq
	}
	gI = cX
hr:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(eH == 2) != 0 {
		goto hs
	}
	gJ = b5
ht:
	uO = m.G1
	if uO == 0 {
		goto hu
	}
hv:
	l5 = b6
hw:
	uQ = m.G1
	if uQ == 0 {
		goto hx
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	u0 = m.G1
	if u0 == 1 {
		i = c
		j = W
		k = gG
		l = N
		n = eF
		o = cR
		p = bZ
		q = cS
		r = U
		s = b0
		t = d
		u = J
		v = O
		w = b1
		x = e
		y = b2
		z = f
		A = b3
		B = S
		C = X
		D = Y
		E = Z
		F = 29
		goto a
	}
	l7 = l6
	goto c8
ha:
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj - 20
	uk = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = *(*int32)(unsafe.Add(a, uint32(cV)))
	um = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	un = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	uo = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	up = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	eG = ul
	lN = up
	lO = um
	lP = un
	lQ = uo
	goto hb
n:
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = gN
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV + 4
	uW = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = gK
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = eI
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 20
	l6 = 0
	goto M
hc:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 4
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	eH = uw
	goto hd
he:
	uy = m.G0
	lR = uy - 16
	m.G0 = lR
	lS = eG + 17
	lT = 24
	if uint32(lT) < uint32(lS) {
		goto hy
	}
	gH = lT
hz:
	m.StepsLeft = b - 1
	uz = Fn4472(m, gH)
	a = m.M
	b = m.StepsLeft
	uA = *(*int32)(unsafe.Add(a, _consts[12]))
	cW = base.B2i32(uz == 0)
	cX = gH
	cY = lR
	eI = uA
	goto hf
hy:
	gH = lS
	goto hz
hg:
	if cW != 0 {
		b5 = eG
		lX = cW
		goto hl
	}
	lU = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = lU
	eJ = lU
	goto hh
hi:
	m.StepsLeft = b - 1
	uD = Fn4356(m, eJ, eI, 5, cX)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		gK = eJ
		gL = cW
		gM = cX
		gN = 0
		goto n
	}
	cZ = uD
	goto hj
hk:
	lW = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ+16))) = uint8(lW)
	*(*int32)(unsafe.Add(a, uint32(cZ+12))) = lW
	l5 = cZ
	goto hw
hm:
	lY = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = lY
	eK = lY
	goto hn
ho:
	m.StepsLeft = b - 1
	uI = Fn4356(m, eK, eI, 8197, 24)
	a = m.M
	b = m.StepsLeft
	lZ = 1
	uJ = m.G1
	if uJ == lZ {
		gK = b5
		gL = eK
		gM = cX
		gN = lZ
		goto n
	}
	b6 = uI
	goto hp
hq:
	*(*int32)(unsafe.Add(a, uint32(b6+20))) = b5
	*(*int64)(unsafe.Add(a, uint32(b6+12))) = 0
	gI = b6 + 16
	goto hr
hs:
	l4 = 1
	m.StepsLeft = b - 1
	uM = Fn4508(m, b5, l4)
	a = m.M
	b = m.StepsLeft
	uN = m.G1
	if uN == l4 {
		gK = b5
		gL = b6
		gM = gI
		gN = 2
		goto n
	}
	gJ = uM
	goto ht
hu:
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	uP = 0
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(uP)
	goto hv
hx:
	m.G0 = cY + 16
	l6 = l5
	goto M
da:
	eL = l8
	goto db
dc:
	if eL != 0 {
		ma = eL
		goto dg
	}
	eM = av - b7
	goto dd
de:
	m.StepsLeft = b - 1
	u4 = Fn7455(m, at, b7, eM)
	a = m.M
	b = m.StepsLeft
	u5 = m.G1
	if u5 == 1 {
		i = c
		j = W
		k = av
		l = N
		n = eM
		o = b7
		p = ax
		q = at
		r = U
		s = ay
		t = d
		u = J
		v = O
		w = az
		x = e
		y = aA
		z = f
		A = aB
		B = S
		C = X
		D = Y
		E = Z
		F = 30
		goto a
	}
	l9 = u4
	goto df
dh:
	mb = 2097152
	u7 = base.B2i32(uint32(N) <= uint32(av))
	if uint32(N) <= uint32(av) {
		br = W
		bs = av
		bt = N
		bu = u7
		bv = mb
		bw = ax
		aU = at
		bx = U
		by = ay
		bz = J
		bA = O
		bB = az
		bC = aA
		bD = aB
		bE = S
		bF = X
		bG = Y
		bH = Z
		goto e
	}
	c1 = base.B2i32(O == 0)
	aT = mb
	goto di
dj:
	mc = u8
	goto dk
dl:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(h == 31) != 0 {
		goto hA
	}
	gO = W
hB:
	vc = m.G1
	if vc == 0 {
		br = gO
		bs = av
		bt = N
		bu = c1
		bv = aT
		bw = ax
		aU = at
		bx = U
		by = ay
		bz = J
		bA = O
		bB = az
		bC = aA
		bD = aB
		bE = S
		bF = X
		bG = Y
		bH = Z
		goto e
	}
	bo = gO
	goto dm
hA:
	m.StepsLeft = b - 1
	va = Fn7455(m, at, O, U)
	a = m.M
	b = m.StepsLeft
	vb = m.G1
	if vb == 1 {
		i = c
		j = W
		k = av
		l = N
		n = c1
		o = aT
		p = ax
		q = at
		r = U
		s = ay
		t = d
		u = J
		v = O
		w = az
		x = e
		y = aA
		z = f
		A = aB
		B = S
		C = X
		D = Y
		E = Z
		F = 31
		goto a
	}
	gO = va
	goto hB
dn:
	ve = *(*int32)(unsafe.Add(a, _consts[12]))
	bp = N - av
	a1 = ve
	goto do
dp:
	m.StepsLeft = b - 1
	vg = Fn7417(m, a1, av, bp, c)
	a = m.M
	b = m.StepsLeft
	vh = m.G1
	if vh == 1 {
		i = c
		j = bo
		k = av
		l = bp
		n = a1
		o = aT
		p = ax
		q = at
		r = U
		s = ay
		t = d
		u = J
		v = O
		w = az
		x = e
		y = aA
		z = f
		A = aB
		B = S
		C = X
		D = Y
		E = Z
		F = 32
		goto a
	}
	eN = vg
	goto dq
dr:
	m.StepsLeft = b - 1
	vj = Fn8668(m, eN)
	a = m.M
	b = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		i = c
		j = bo
		k = eN
		l = bp
		n = a1
		o = aT
		p = ax
		q = at
		r = U
		s = ay
		t = d
		u = J
		v = O
		w = az
		x = e
		y = aA
		z = f
		A = aB
		B = S
		C = X
		D = Y
		E = Z
		F = 33
		goto a
	}
	c2 = vj
	goto ds
dt:
	vm = m.G1
	if vm == 2 {
		goto hC
	}
	c3 = bo
hD:
	vt = m.G1
	if vt == 2 {
		goto hE
	}
	md = 0
hF:
	vA = m.G1
	if vA == 0 {
		goto hG
	}
	mg = d
hH:
	vD = m.G1
	if vD == 0 {
		goto hI
	}
	gP = c3
hJ:
	vG = m.G1
	mh = 0
	if base.B2i32(vG == mh)|base.B2i32(md == mh) != 0 {
		goto hK
	}
hL:
	vI = m.G1
	if vI == 0 {
		goto hM
	}
N:
	vT = m.G1
	if vT == 1 {
		i = c
		j = bo
		k = c2
		l = bp
		n = a1
		o = aT
		p = ax
		q = at
		r = U
		s = ay
		t = d
		u = J
		v = O
		w = az
		x = e
		y = aA
		z = f
		A = aB
		B = S
		C = X
		D = Y
		E = Z
		F = 34
		goto a
	}
	goto du
hC:
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp - 4
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	c3 = vs
	goto hD
hN:
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = mi
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	mj = 4
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN + mj
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = gP
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS + mj
	goto N
hE:
	vu = m.G2
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = vw - 4
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	md = vz
	goto hF
hG:
	me = c3 + 16
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+1)))
	if vB&32 != 0 {
		goto hO
	}
	mf = me
hP:
	mg = base.B2i32(mf != d)
	goto hH
hO:
	vC = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = vC
	goto hP
hI:
	if mg == 0 {
		goto hQ
	}
hR:
	vF = *(*int32)(unsafe.Add(a, _consts[78]))
	gP = vF
	goto hJ
hQ:
	vE = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	if f == vE {
		goto N
	}
	goto hR
hK:
	mi = 0
	m.StepsLeft = b - 1
	Fn3887(m, gP, 16899821, mi)
	a = m.M
	b = m.StepsLeft
	vH = m.G1
	if vH == 1 {
		goto hN
	}
	goto hL
hM:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	m.StepsLeft = b - 1
	vV = Fn7560(m, c2, c)
	a = m.M
	b = m.StepsLeft
	vW = m.G1
	if vW == 1 {
		i = c
		j = bo
		k = c2
		l = bp
		n = a1
		o = aT
		p = ax
		q = at
		r = U
		s = ay
		t = d
		u = J
		v = O
		w = az
		x = e
		y = aA
		z = f
		A = aB
		B = S
		C = X
		D = Y
		E = Z
		F = 35
		goto a
	}
	bq = vV
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bq
	mk = bq + 16
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	if vY&32 != 0 {
		goto hS
	}
	ml = mk
hT:
	v0 = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	eO = v0
	eP = ml
	goto dy
hS:
	vZ = *(*int32)(unsafe.Add(a, uint32(mk)))
	ml = vZ
	goto hT
dz:
	m.StepsLeft = b - 1
	v2 = Fn7455(m, at, eP, eO)
	a = m.M
	b = m.StepsLeft
	v3 = m.G1
	if v3 == 1 {
		i = c
		j = eO
		k = bq
		l = eP
		n = a1
		o = aT
		p = ax
		q = at
		r = U
		s = ay
		t = d
		u = J
		v = O
		w = az
		x = e
		y = aA
		z = f
		A = aB
		B = S
		C = X
		D = Y
		E = Z
		F = 36
		goto a
	}
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	goto dC
dD:
	v6 = m.G1
	if v6 == 2 {
		goto hU
	}
	c4 = aU
	c5 = c
hV:
	wd = m.G1
	if wd == 2 {
		goto hW
	}
	gQ = 0
hX:
	wk = m.G1
	if c5 != 0 {
		goto hY
	}
	mn = 1
hZ:
	if mn != 0 {
		goto h0
	}
	eQ = c4
h1:
	wp = m.G1
	if wp == 0 {
		goto h2
	}
	gS = c5
h3:
	wr = m.G1
	if base.B2i32(wr == 0)|base.B2i32(gQ == 1) != 0 {
		goto h4
	}
	mr = eQ
h5:
	wu = m.G1
	if wu == 0 {
		goto h6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	wE = m.G1
	if wE == 1 {
		i = c
		j = br
		k = bs
		l = bt
		n = bu
		o = bv
		p = bw
		q = aU
		r = bx
		s = by
		t = d
		u = bz
		v = bA
		w = bB
		x = e
		y = bC
		z = f
		A = bD
		B = bE
		C = bF
		D = bG
		E = bH
		F = 37
		goto a
	}
	mw = gT
	goto dE
hU:
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 - 8
	wa = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(wa)))
	wb = *(*int32)(unsafe.Add(a, uint32(mm)))
	wc = *(*int32)(unsafe.Add(a, uint32(mm)+4))
	c4 = wb
	c5 = wc
	goto hV
O:
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = mu
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz + 4
	wA = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(wA)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = ms
	*(*int32)(unsafe.Add(a, uint32(mv)+4)) = mt
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD + 8
	gT = 0
	goto o
hW:
	we = m.G2
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(we))) = wg - 4
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	gQ = wj
	goto hX
hY:
	mn = wk
	goto hZ
h0:
	wl = m.G1
	mo = 0
	if base.B2i32(wl == mo)|base.B2i32(gQ == mo) != 0 {
		goto h7
	}
	gR = c4
h8:
	wo = m.G1
	if wo == 0 {
		goto h9
	}
	eQ = gR
	goto h1
h7:
	mp = 0
	m.StepsLeft = b - 1
	wm = Fn3491(m, c4, mp)
	a = m.M
	b = m.StepsLeft
	wn = m.G1
	if wn == 1 {
		ms = c4
		mt = c5
		mu = mp
		goto O
	}
	gR = wm
	goto h8
h9:
	gT = gR
	goto o
h2:
	wq = *(*int32)(unsafe.Add(a, uint32(c5+68)))
	gS = wq & 16777215
	goto h3
h4:
	m.StepsLeft = b - 1
	ws = Fn3491(m, eQ, gS)
	a = m.M
	b = m.StepsLeft
	mq = 1
	wt = m.G1
	if wt == mq {
		ms = eQ
		mt = gS
		mu = mq
		goto O
	}
	mr = ws
	goto h5
h6:
	gT = mr
	goto o
dF:
	mx = bu
	goto dG
dH:
	wH = *(*int32)(unsafe.Add(a, uint32(c6)))
	my = eR | wH&-3145729
	*(*int32)(unsafe.Add(a, uint32(c6))) = my
	mz = my
	goto dI
dJ:
	m.G0 = b9 + 16
	m.StepsLeft = b
	return b8
dL:
	wK = *(*int32)(unsafe.Add(a, _consts[22]))
	eS = wK
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn3887(m, eS, 16844438, 0)
	a = m.M
	b = m.StepsLeft
	wM = m.G1
	if wM == 1 {
		i = eS
		j = hf
		k = hg
		l = hh
		n = hi
		o = hj
		p = hl
		q = hm
		r = hn
		s = ho
		t = hp
		u = hq
		v = hr
		w = hs
		x = ht
		y = hu
		z = hv
		A = hw
		B = hx
		C = hy
		D = hz
		E = hA
		F = 38
		goto a
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	wP = *(*int32)(unsafe.Add(a, _consts[78]))
	ff = wP
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn3887(m, ff, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	wR = m.G1
	if wR == 1 {
		i = ff
		j = eT
		k = eU
		l = eV
		n = eW
		o = eX
		p = eZ
		q = e0
		r = e1
		s = e2
		t = e3
		u = e4
		v = e5
		w = e6
		x = e7
		y = e8
		z = e9
		A = fa
		B = fb
		C = fc
		D = fd
		E = fe
		F = 39
		goto a
	}
	goto dT
dU:
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	wU = *(*int32)(unsafe.Add(a, _consts[78]))
	hZ = wU
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn3887(m, hZ, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	wW = m.G1
	if wW == 1 {
		i = hZ
		j = hD
		k = hE
		l = hF
		n = hG
		o = hH
		p = hJ
		q = hK
		r = hL
		s = hM
		t = hN
		u = hO
		v = hP
		w = hQ
		x = hR
		y = hS
		z = hT
		A = hU
		B = hV
		C = hW
		D = hX
		E = hY
		F = 40
		goto a
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, e8, b, e9, fa, fb, P, aI, aJ, aK, H, aL, aM, aN, Q, aO int32
	var aP, aQ, aR, aS, aT, aU, l, fc, fd, fe, n, ff, fg, R, aV, aW int32
	var aX, aY, S, fh, aZ, fi, fj, a0, fk, fl, a1, a2, fm, fn, a3, a4 int32
	var a5, a6, fo, fp, T, a7, fq, o, a8, y, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, fr, fs, U, bq, ft int32
	var p, br, z, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, A, fu, fv, bJ, V, bK, fw, q, bL, i, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, fx int32
	var fy, b3, W, b4, fz, r, b5, j, b6, X, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, fA, fB, fC, s, fD int32
	var fE, Y, co, cp, cq, cr, Z, fF, cs, fG, fH, ct, fI, fJ, cu, cv int32
	var fK, fL, cw, cx, cy, cz, cA, fM, fN, fO, t, fP, fQ, aa, cB, cC int32
	var cD, cE, ab, fR, cF, fS, fT, cG, fU, fV, cH, cI, fW, fX, cJ, cK int32
	var cL, cM, cN, ac, ad, cO, fY, fZ, cP, ae, cQ, f0, u, cR, e, cS int32
	var af, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var k, f1, f2, f3, f4, ag, c8, c9, da, db, ah, dc, f5, B, dd, f6 int32
	var f7, de, df, dg, f8, f9, dh, di, dj, ai, dk, dl, ga, gb, gc, gd int32
	var dm, ge, gf, dn, do, dp, gg, gh, dq, gi, gj, dr, ds, gk, gl, aj int32
	var dt, gm, f, du, dv, dw, gn, dx, gp, gq, gr, gs, ak, al, dy, I int32
	var dz, am, an, ao, ap, dA, gt, gu, gv, gw, aq, dB, gx, g, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, C, gy, gz, ar, d0, gA, h, d1, d2, d3 int32
	var gB, d4, gC, gD, gE, gF, as, at, d5, J, d6, au, av, aw, ax, d7 int32
	var gG, gH, ay, d8, gI, v, gJ, gK, d9, gL, w, ea, x, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, D, d int32
	var gM, gN, gO, ez, gP, gQ, F, eA, gR, gS, gT, gU, gV, gW, gX, gY int64
	var gZ, g0, g1, az, g2, aA, g3, eB, eC, K, eD, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, eE, hg, hh, hi, hj, hk, hl, hm, hn int64
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, eF, hx, hy, hz, hA, hB, hC int64
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, aB, eG, eH, G int64
	var E, eI, eJ, eK, L, eL, hP, hQ, aC, aD, eM, hR, hS, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, eN, h2, h3, h4, h5, h6, h7, h8, eO, h9 int64
	var ia, ib, ic, id, ie, ig, N, aE, eP, eQ, eR, eS, ih, ii, ij, ik int64
	var il, im, in, io, eT, ip, iq, aF, eU, eV, ir, eW, is, it, iu, iv int64
	var iw, ix, iy, iz, aG, iA, iB, eX, eY, eZ, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, e0, iK, iL, aH, e1, e2, iM, e3, iN, iO, iP, iQ, iR, iS int64
	var iT, iU, iV, iW, iX, e4, e5, e6, e7, iY int64
	O = 0
	e8 = m.G0
	b = e8 - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 9223372036854775807
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	fa = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if fa == O {
		goto E
	}
F:
	gM = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gO
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ez
	gP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gQ
	P = base.I32_wrap_i64(ez)
	if P < 0 {
		goto G
	}
	if 12 <= uint32(P) {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aI <= 0 {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aK = aJ + 1900
	if aK < 0 {
		goto J
	}
	H = aK
K:
	if H&3 == 0 {
		goto L
	}
M:
	Q = 18078740
r:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(P+Q))))
	if aO < aI {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aP < 0 {
		goto O
	}
	if 24 <= uint32(aP) {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aQ < 0 {
		goto Q
	}
	aS = 60
	if uint32(aS) <= uint32(aQ) {
		goto R
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aU < aT {
		l = aT
		goto c
	}
	if uint32(aU) < 61 {
		goto S
	}
	l = 60
c:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
S:
	fc = *(*int32)(unsafe.Add(a, uint32(b+164)))
	fd = *(*int32)(unsafe.Add(a, uint32(b+160)))
	fe = *(*int32)(unsafe.Add(a, uint32(b+156)))
	n = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if n < 0 {
		goto T
	}
	fg = base.I32_rem_u_s(n, int32(400))
	R = fg
U:
	if R&3 != 0 {
		S = 18078704
		goto s
	}
	aV = R + 1900
	aW = 100
	aX = base.I32_div_u_s(aV, aW)
	if aV != aX*aW {
		S = 18078672
		goto s
	}
	if aX&3 != 0 {
		goto V
	}
	aY = 18078672
W:
	S = aY
s:
	fh = *(*int32)(unsafe.Add(a, uint32(b+168)))
	aZ = 1
	fi = int32(*(*int16)(unsafe.Add(a, uint32(S+fh<<(uint(aZ)%32)))))
	fj = *(*int32)(unsafe.Add(a, uint32(b+152)))
	a0 = n - aZ
	if a0 < 0 {
		goto X
	}
	fl = base.I32_div_u_s(a0, int32(100))
	a1 = fl
Y:
	a2 = n + 299
	if a2 < 0 {
		goto Z
	}
	fn = base.I32_div_u_s(a2, int32(400))
	a3 = fn
aa:
	a4 = 2
	a5 = n - 69
	if a5 < 0 {
		goto ab
	}
	a6 = int32(uint32(a5) >> (uint(a4) % 32))
ac:
	F = base.I64_extend_i32_s(fe*60+fj+fd*3600) + base.I64_extend_i32_s(a3+(n*365+fc+a6+fi-a1)-25550)*86400
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	if l1 == 0 {
		goto ad
	}
	m.StepsLeft = c - 1
	a8 = Fn8208(m, b+216, b+8)
	a = m.M
	c = m.StepsLeft
	if a8 == 0 {
		goto p
	}
	y = a8
ae:
	a9 = 20
	ba = *(*int32)(unsafe.Add(a, uint32(l0+a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(y+a9)))
	if ba != bb {
		goto af
	}
	bc = 16
	bd = *(*int32)(unsafe.Add(a, uint32(l0+bc)))
	be = *(*int32)(unsafe.Add(a, uint32(y+bc)))
	if bd != be {
		goto ag
	}
	bf = 12
	bg = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(y+bf)))
	if bg != bh {
		goto ah
	}
	bi = 8
	bj = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(y+bi)))
	if bj != bk {
		goto ai
	}
	bl = 4
	bm = *(*int32)(unsafe.Add(a, uint32(l0+bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(y+bl)))
	if bm != bn {
		goto aj
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	if bo == bp {
		goto n
	}
	if bp <= bo {
		goto d
	}
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	eB = g2
	eC = az
	K = az - 86400
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	if K <= eB {
		goto t
	}
	if eC <= K {
		goto t
	}
	if l1 == 0 {
		goto al
	}
	m.StepsLeft = c - 1
	br = Fn8208(m, b+216, b+8)
	a = m.M
	c = m.StepsLeft
	if br == 0 {
		goto p
	}
	z = br
am:
	bs = 20
	bt = *(*int32)(unsafe.Add(a, uint32(l0+bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(z+bs)))
	if bt != bu {
		goto an
	}
	bv = 16
	bw = *(*int32)(unsafe.Add(a, uint32(l0+bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(z+bv)))
	if bw != bx {
		goto ao
	}
	by = 12
	bz = *(*int32)(unsafe.Add(a, uint32(l0+by)))
	bA = *(*int32)(unsafe.Add(a, uint32(z+by)))
	if bz != bA {
		goto ap
	}
	bB = 8
	bC = *(*int32)(unsafe.Add(a, uint32(l0+bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(z+bB)))
	if bC != bD {
		goto aq
	}
	bE = 4
	bF = *(*int32)(unsafe.Add(a, uint32(l0+bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(z+bE)))
	if bF != bG {
		goto ar
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if bH == bI {
		goto n
	}
	if bI <= bH {
		goto e
	}
	A = b + 200
f:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(A))) = hf
t:
	if l1 != 0 {
		goto p
	}
o:
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if fu == 0 {
		goto as
	}
at:
	bJ = 16823857
	V = b + 8
	eE = *(*int64)(unsafe.Add(a, uint32(b+208)))
	if 18310926899920143615 <= uint64(eE-67908586878892801) {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, _consts[82])) = 61
	q = 0
aw:
	if q == 0 {
		d = bJ
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hm
	m.StepsLeft = c - 1
	hn = Fn9649(m, b+224)
	a = m.M
	c = m.StepsLeft
	ho = *(*int64)(unsafe.Add(a, uint32(b)+208))
	hp = int64(*(*int32)(unsafe.Add(a, uint32(q+36))))
	hq = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if ho+hp != hn+hq {
		d = bJ
		goto a
	}
	i = q
ax:
	bM = 20
	bN = *(*int32)(unsafe.Add(a, uint32(l0+bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(i+bM)))
	if bN != bO {
		goto ay
	}
	bP = 16
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(i+bP)))
	if bQ != bR {
		goto az
	}
	bS = 12
	bT = *(*int32)(unsafe.Add(a, uint32(l0+bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(i+bS)))
	if bT != bU {
		goto aA
	}
	bV = 8
	bW = *(*int32)(unsafe.Add(a, uint32(l0+bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(i+bV)))
	if bW != bX {
		goto aB
	}
	bY = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(i+bY)))
	if bZ != b0 {
		goto aC
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1 == b2 {
		cm = b + 208
		goto u
	}
	if b2 <= b1 {
		goto g
	}
	d = 16882650
a:
	m.G0 = b + 272
	m.StepsLeft = c
	return d
E:
	fb = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(fb)
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	l = O
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 47244640287
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 98784247867
	l = 60
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	l = O
	goto c
J:
	H = -1900 - aJ
	goto K
L:
	aL = 18078728
	aM = 100
	aN = base.I32_div_u_s(H, aM)
	if H != aN*aM {
		Q = aL
		goto r
	}
	if aN&3 == 0 {
		Q = aL
		goto r
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 98784247867
	l = 60
	goto c
O:
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	l = 0
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 98784247867
	l = 60
	goto c
Q:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	l = aR
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 59
	l = aS
	goto c
T:
	ff = base.I32_rem_u_s(n^-1, int32(400))
	R = 399 - ff
	goto U
V:
	aY = 18078704
	goto W
X:
	fk = base.I32_div_u_s(0-n, int32(100))
	a1 = fk ^ -1
	goto Y
Z:
	fm = base.I32_div_u_s(-300-n, int32(400))
	a3 = fm ^ -1
	goto aa
ab:
	a6 = int32(uint32(68-n)>>(uint(a4)%32)) ^ -1
	goto ac
q:
	d = 0
	goto a
n:
	if l1 != 0 {
		goto b
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 0 < e9 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = eR + 7200
	gy = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if gy == 0 {
		goto aE
	}
aF:
	ar = b + 8
	eZ = *(*int64)(unsafe.Add(a, uint32(b)))
	if 18310926899920143615 <= uint64(eZ-67908586878892801) {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[82])) = 61
	h = 0
aI:
	if h == 0 {
		goto b
	}
	iD = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iI
	m.StepsLeft = c - 1
	iJ = Fn9649(m, b+224)
	a = m.M
	c = m.StepsLeft
	e0 = *(*int64)(unsafe.Add(a, uint32(b)))
	iK = int64(*(*int32)(unsafe.Add(a, uint32(h+36))))
	iL = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if e0+iK != iJ+iL {
		goto b
	}
	d1 = 8
	d2 = *(*int32)(unsafe.Add(a, uint32(h+d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+d1)))
	gB = base.I32_rem_s(d3+2, int32(24))
	if d2 != gB {
		goto aJ
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	d5 = 4
	J = *(*int32)(unsafe.Add(a, uint32(l0+d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(h+d5)))
	if J != d6 {
		au = J
		av = d6
		aw = as
		ax = at
		goto v
	}
	if as == at {
		goto b
	}
	au = J
	av = J
	aw = as
	ax = at
v:
	aH = e0 - base.I64_extend_i32_s(ax+(d2-d3)*3600+(av-au)*60-aw)
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	d7 = 12
	gG = *(*int32)(unsafe.Add(a, uint32(l0+d7)))
	gH = *(*int32)(unsafe.Add(a, uint32(h+d7)))
	if gG != gH {
		goto aK
	}
	e2 = aH
aL:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if iM == e2 {
		goto b
	}
	ay = b + 8
	d8 = 0
	gI = m.G0
	v = gI - 48
	m.G0 = v
	gJ = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if gJ == d8 {
		goto aM
	}
aN:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)))
	if 18310926899920143615 <= uint64(e3-67908586878892801) {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, _consts[82])) = 61
	w = 0
aQ:
	if w != 0 {
		goto aR
	}
	x = d8
aS:
	m.G0 = v + 48
	if x == 0 {
		goto b
	}
	eb = 20
	ec = *(*int32)(unsafe.Add(a, uint32(l0+eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(x+eb)))
	if ec != ed {
		goto aT
	}
	ef = 16
	eg = *(*int32)(unsafe.Add(a, uint32(l0+ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(x+ef)))
	if eg != eh {
		goto aU
	}
	ej = 12
	ek = *(*int32)(unsafe.Add(a, uint32(l0+ej)))
	el = *(*int32)(unsafe.Add(a, uint32(x+ej)))
	if ek != el {
		goto aV
	}
	en = 8
	eo = *(*int32)(unsafe.Add(a, uint32(l0+en)))
	ep = *(*int32)(unsafe.Add(a, uint32(x+en)))
	if eo != ep {
		goto aW
	}
	er = 4
	es = *(*int32)(unsafe.Add(a, uint32(l0+er)))
	et = *(*int32)(unsafe.Add(a, uint32(x+er)))
	if es != et {
		goto aX
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = *(*int32)(unsafe.Add(a, uint32(x)))
	if ev != ew {
		goto aY
	}
	ey = 0
aZ:
	D = ey
k:
	if D != 0 {
		goto b
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)))
	if e5 < e4 {
		goto a0
	}
	e6 = e5
a1:
	e7 = e6
a2:
	*(*int64)(unsafe.Add(a, uint32(l2))) = e7
	goto q
p:
	m.StepsLeft = c - 1
	bL = Fn8208(m, b+208, b+8)
	a = m.M
	c = m.StepsLeft
	if bL != 0 {
		i = bL
		goto ax
	}
	d = 16823857
	goto a
ad:
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if fo == 0 {
		goto a3
	}
a4:
	T = b + 8
	eA = *(*int64)(unsafe.Add(a, uint32(b+216)))
	if 18310926899920143615 <= uint64(eA-67908586878892801) {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, _consts[82])) = 61
	o = 0
a7:
	if o == 0 {
		goto o
	}
	gS = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gX
	m.StepsLeft = c - 1
	gY = Fn9649(m, b+224)
	a = m.M
	c = m.StepsLeft
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	g0 = int64(*(*int32)(unsafe.Add(a, uint32(o+36))))
	g1 = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if gZ+g0 == gY+g1 {
		y = o
		goto ae
	}
	goto o
a3:
	fp = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(fp)
	goto a4
a5:
	a7 = 0
	m.StepsLeft = c - 1
	Fn9647(m, b+40, b+44, a7, b+48)
	a = m.M
	c = m.StepsLeft
	gR = int64(*(*int32)(unsafe.Add(a, uint32(T)+36)))
	m.StepsLeft = c - 1
	fq = Fn9646(m, eA+gR, T)
	a = m.M
	c = m.StepsLeft
	if a7 <= fq {
		o = T
		goto a7
	}
	goto a6
d:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	eB = aA
	eC = g3
	K = aA + 86400
	goto ak
af:
	if ba < bb {
		goto j
	}
	goto d
ag:
	if be <= bd {
		goto d
	}
	goto j
ah:
	if bh <= bg {
		goto d
	}
	goto j
ai:
	if bk <= bj {
		goto d
	}
	goto j
aj:
	if bn <= bm {
		goto d
	}
	goto j
al:
	fr = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if fr == 0 {
		goto a8
	}
a9:
	U = b + 8
	eD = *(*int64)(unsafe.Add(a, uint32(b+216)))
	if 18310926899920143615 <= uint64(eD-67908586878892801) {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, _consts[82])) = 61
	p = 0
bc:
	if p == 0 {
		goto o
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ha
	m.StepsLeft = c - 1
	hb = Fn9649(m, b+224)
	a = m.M
	c = m.StepsLeft
	hc = *(*int64)(unsafe.Add(a, uint32(b)+216))
	hd = int64(*(*int32)(unsafe.Add(a, uint32(p+36))))
	he = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if hc+hd == hb+he {
		z = p
		goto am
	}
	goto o
a8:
	fs = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(fs)
	goto a9
ba:
	bq = 0
	m.StepsLeft = c - 1
	Fn9647(m, b+40, b+44, bq, b+48)
	a = m.M
	c = m.StepsLeft
	g4 = int64(*(*int32)(unsafe.Add(a, uint32(U)+36)))
	m.StepsLeft = c - 1
	ft = Fn9646(m, eD+g4, U)
	a = m.M
	c = m.StepsLeft
	if bq <= ft {
		p = U
		goto bc
	}
	goto bb
e:
	A = b + 208
	goto f
an:
	if bu <= bt {
		goto e
	}
	A = b + 200
	goto f
ao:
	if bx <= bw {
		goto e
	}
	A = b + 200
	goto f
ap:
	if bA <= bz {
		goto e
	}
	A = b + 200
	goto f
aq:
	if bD <= bC {
		goto e
	}
	A = b + 200
	goto f
ar:
	if bG <= bF {
		goto e
	}
	A = b + 200
	goto f
as:
	fv = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(fv)
	goto at
au:
	bK = 0
	m.StepsLeft = c - 1
	Fn9647(m, b+40, b+44, bK, b+48)
	a = m.M
	c = m.StepsLeft
	hg = int64(*(*int32)(unsafe.Add(a, uint32(V)+36)))
	m.StepsLeft = c - 1
	fw = Fn9646(m, eE+hg, V)
	a = m.M
	c = m.StepsLeft
	if bK <= fw {
		q = V
		goto aw
	}
	goto av
h:
	hJ = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hO
	aB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	eG = aB + 1
	eH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if eG < eH {
		goto bd
	}
	k = X
	eQ = aB
be:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k < 0 {
		goto bf
	}
	f4 = base.I32_rem_u_s(k, int32(400))
	ag = f4
bg:
	if ag&3 != 0 {
		ah = 18078704
		goto w
	}
	c8 = ag + 1900
	c9 = 100
	da = base.I32_div_u_s(c8, c9)
	if c8 != da*c9 {
		ah = 18078672
		goto w
	}
	if da&3 != 0 {
		goto bh
	}
	db = 18078672
bi:
	ah = db
w:
	dc = 1
	f5 = int32(*(*int16)(unsafe.Add(a, uint32(ah+f1<<(uint(dc)%32)))))
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dd = k - dc
	if dd < 0 {
		goto bj
	}
	f7 = base.I32_div_u_s(dd, int32(100))
	de = f7
bk:
	df = k - 69
	dg = k + 299
	if dg < 0 {
		goto bl
	}
	f9 = base.I32_div_u_s(dg, int32(400))
	dh = f9
bm:
	di = B - 69
	dj = 0
	ai = 2
	dk = -1
	if df < dj {
		goto bn
	}
	dl = int32(uint32(df) >> (uint(ai) % 32))
bo:
	ga = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dm = B - 1
	if dm < 0 {
		goto bp
	}
	gf = base.I32_div_u_s(dm, int32(100))
	dn = gf
bq:
	if di < dj {
		goto br
	}
	do = int32(uint32(di) >> (uint(ai) % 32))
bs:
	dp = B + 299
	if dp < 0 {
		goto bt
	}
	gh = base.I32_div_u_s(dp, int32(400))
	dq = gh
bu:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dr == 60 {
		goto bv
	}
	ds = dr
bw:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s((ga-gb)*60) + (base.I64_extend_i32_s((gc-gd)*3600) + (eQ + base.I64_extend_i32_s((dn+(dl+(f2+f5)+(k-B)*365-(de+do)+dh)-(dq+gi))*86400))) + base.I64_extend_i32_s(gj-ds)
	goto q
bx:
	if ck < cl {
		goto h
	}
	d = 16882650
	goto a
u:
	hI = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hI
	goto n
g:
	hr = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hw
	if l1 == 0 {
		goto by
	}
	m.StepsLeft = c - 1
	b5 = Fn8208(m, b+200, b+8)
	a = m.M
	c = m.StepsLeft
	if b5 != 0 {
		j = b5
		goto x
	}
	d = 16823857
	goto a
ay:
	if bO <= bN {
		goto g
	}
	d = 16882650
	goto a
az:
	if bR <= bQ {
		goto g
	}
	d = 16882650
	goto a
aA:
	if bU <= bT {
		goto g
	}
	d = 16882650
	goto a
aB:
	if bX <= bW {
		goto g
	}
	d = 16882650
	goto a
aC:
	if b0 <= bZ {
		goto g
	}
	d = 16882650
	goto a
x:
	b6 = 20
	X = *(*int32)(unsafe.Add(a, uint32(l0+b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(j+b6)))
	if X != b7 {
		goto bz
	}
	b8 = 16
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(j+b8)))
	if b9 != ca {
		goto bA
	}
	cb = 12
	cc = *(*int32)(unsafe.Add(a, uint32(l0+cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(j+cb)))
	if cc != cd {
		goto bB
	}
	ce = 8
	cf = *(*int32)(unsafe.Add(a, uint32(l0+ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(j+ce)))
	if cf != cg {
		goto bC
	}
	ch = 4
	ci = *(*int32)(unsafe.Add(a, uint32(l0+ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(j+ch)))
	if ci != cj {
		goto bD
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if ck != cl {
		goto bx
	}
	cm = b + 200
	goto u
by:
	fx = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if fx == 0 {
		goto bE
	}
bF:
	b3 = 16823857
	W = b + 8
	eF = *(*int64)(unsafe.Add(a, uint32(b+200)))
	if 18310926899920143615 <= uint64(eF-67908586878892801) {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, _consts[82])) = 61
	r = 0
bI:
	if r == 0 {
		d = b3
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hD
	m.StepsLeft = c - 1
	hE = Fn9649(m, b+224)
	a = m.M
	c = m.StepsLeft
	hF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	hG = int64(*(*int32)(unsafe.Add(a, uint32(r+36))))
	hH = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if hF+hG != hE+hH {
		d = b3
		goto a
	}
	j = r
	goto x
bE:
	fy = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(fy)
	goto bF
bG:
	b4 = 0
	m.StepsLeft = c - 1
	Fn9647(m, b+40, b+44, b4, b+48)
	a = m.M
	c = m.StepsLeft
	hx = int64(*(*int32)(unsafe.Add(a, uint32(W)+36)))
	m.StepsLeft = c - 1
	fz = Fn9646(m, eF+hx, W)
	a = m.M
	c = m.StepsLeft
	if b4 <= fz {
		r = W
		goto bI
	}
	goto bH
bz:
	if X < b7 {
		goto h
	}
	d = 16882650
	goto a
bA:
	if b9 < ca {
		goto h
	}
	d = 16882650
	goto a
bB:
	if cc < cd {
		goto h
	}
	d = 16882650
	goto a
bC:
	if cf < cg {
		goto h
	}
	d = 16882650
	goto a
bD:
	if ci < cj {
		goto h
	}
	d = 16882650
	goto a
bd:
	cn = 1
	G = aB
	E = eH
	eI = eG
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch cn {
	case 0:
		goto y
	case 1:
		goto bK
	default:
	}
	cA = 0
	fM = *(*int32)(unsafe.Add(a, uint32(b+116)))
	fN = *(*int32)(unsafe.Add(a, uint32(b+112)))
	fO = *(*int32)(unsafe.Add(a, uint32(b+108)))
	t = *(*int32)(unsafe.Add(a, uint32(b+124)))
	if t < cA {
		goto bL
	}
	fQ = base.I32_rem_u_s(t, int32(400))
	aa = fQ
bM:
	if aa&3 != 0 {
		ab = 18078704
		goto z
	}
	cB = aa + 1900
	cC = 100
	cD = base.I32_div_u_s(cB, cC)
	if cB != cD*cC {
		ab = 18078672
		goto z
	}
	if cD&3 != 0 {
		goto bN
	}
	cE = 18078672
bO:
	ab = cE
z:
	fR = *(*int32)(unsafe.Add(a, uint32(b+120)))
	cF = 1
	fS = int32(*(*int16)(unsafe.Add(a, uint32(ab+fR<<(uint(cF)%32)))))
	fT = *(*int32)(unsafe.Add(a, uint32(b+104)))
	cG = t - cF
	if cG < 0 {
		goto bP
	}
	fV = base.I32_div_u_s(cG, int32(100))
	cH = fV
bQ:
	cI = t + 299
	if cI < 0 {
		goto bR
	}
	fX = base.I32_div_u_s(cI, int32(400))
	cJ = fX
bS:
	cK = 2
	cL = t - 69
	if cL < 0 {
		goto bT
	}
	cM = int32(uint32(cL) >> (uint(cK) % 32))
bU:
	eK = base.I64_extend_i32_s(fO*60+fT+fN*3600) + base.I64_extend_i32_s(cJ+(t*365+fM+cM+fS-cH)-25550)*86400
	cN = cA
	L = G + F - eK + base.I64_extend_i32_u(base.B2i32(eK == F))
bV:
	if L <= G {
		goto y
	}
	if L < E {
		ad = cN
		aD = L
		goto A
	}
y:
	eL = 2
	hP = base.I64_div_s(E, eL)
	hQ = base.I64_div_s(G, eL)
	aC = hP + hQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	ac = 1
	if aC <= G {
		ad = ac
		aD = eI
		goto A
	}
	if aC < E {
		cO = ac
		goto bW
	}
	ad = ac
	aD = E - 1
A:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	cO = ad
bW:
	if l1 == 0 {
		goto bX
	}
	m.StepsLeft = c - 1
	cR = Fn8208(m, b+216, b+8)
	a = m.M
	c = m.StepsLeft
	if cR != 0 {
		e = cR
		goto B
	}
	d = 16823857
	goto a
bY:
	k = af
	eQ = N
	goto be
bK:
	fA = *(*int32)(unsafe.Add(a, uint32(b+68)))
	fB = *(*int32)(unsafe.Add(a, uint32(b+64)))
	fC = *(*int32)(unsafe.Add(a, uint32(b+60)))
	s = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if s < 0 {
		goto bZ
	}
	fE = base.I32_rem_u_s(s, int32(400))
	Y = fE
b0:
	if Y&3 != 0 {
		Z = 18078704
		goto C
	}
	co = Y + 1900
	cp = 100
	cq = base.I32_div_u_s(co, cp)
	if co != cq*cp {
		Z = 18078672
		goto C
	}
	if cq&3 != 0 {
		goto b1
	}
	cr = 18078672
b2:
	Z = cr
C:
	fF = *(*int32)(unsafe.Add(a, uint32(b+72)))
	cs = 1
	fG = int32(*(*int16)(unsafe.Add(a, uint32(Z+fF<<(uint(cs)%32)))))
	fH = *(*int32)(unsafe.Add(a, uint32(b+56)))
	ct = s - cs
	if ct < 0 {
		goto b3
	}
	fJ = base.I32_div_u_s(ct, int32(100))
	cu = fJ
b4:
	cv = s + 299
	if cv < 0 {
		goto b5
	}
	fL = base.I32_div_u_s(cv, int32(400))
	cw = fL
b6:
	cx = 2
	cy = s - 69
	if cy < 0 {
		goto b7
	}
	cz = int32(uint32(cy) >> (uint(cx) % 32))
b8:
	eJ = base.I64_extend_i32_s(fC*60+fH+fB*3600) + base.I64_extend_i32_s(cw+(s*365+fA+cz+fG-cu)-25550)*86400
	cN = 2
	L = E + F - eJ - base.I64_extend_i32_u(base.B2i32(eJ == F))
	goto bV
bZ:
	fD = base.I32_rem_u_s(s^-1, int32(400))
	Y = 399 - fD
	goto b0
b1:
	cr = 18078704
	goto b2
b3:
	fI = base.I32_div_u_s(0-s, int32(100))
	cu = fI ^ -1
	goto b4
b5:
	fK = base.I32_div_u_s(-300-s, int32(400))
	cw = fK ^ -1
	goto b6
b7:
	cz = int32(uint32(68-s)>>(uint(cx)%32)) ^ -1
	goto b8
bL:
	fP = base.I32_rem_u_s(t^-1, int32(400))
	aa = 399 - fP
	goto bM
bN:
	cE = 18078704
	goto bO
bP:
	fU = base.I32_div_u_s(0-t, int32(100))
	cH = fU ^ -1
	goto bQ
bR:
	fW = base.I32_div_u_s(-300-t, int32(400))
	cJ = fW ^ -1
	goto bS
bT:
	cM = int32(uint32(68-t)>>(uint(cK)%32)) ^ -1
	goto bU
B:
	cS = 20
	af = *(*int32)(unsafe.Add(a, uint32(l0+cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(e+cS)))
	if af != cT {
		goto b9
	}
	cU = 16
	cV = *(*int32)(unsafe.Add(a, uint32(l0+cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(e+cU)))
	if cV != cW {
		goto ca
	}
	cX = 12
	cY = *(*int32)(unsafe.Add(a, uint32(l0+cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e+cX)))
	if cY != cZ {
		goto cb
	}
	c0 = 8
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(e+c0)))
	if c1 != c2 {
		goto cc
	}
	c3 = 4
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(e+c3)))
	if c4 != c5 {
		goto cd
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c6 == c7 {
		goto n
	}
	if c7 <= c6 {
		goto i
	}
l:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eN
	h2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	N = h8
	aE = eN
ce:
	eP = N + 1
	if eP < aE {
		cn = cO
		G = N
		E = aE
		eI = eP
		goto bJ
	}
	goto bY
bX:
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if fY == 0 {
		goto cf
	}
cg:
	cP = 16823857
	ae = b + 8
	eM = *(*int64)(unsafe.Add(a, uint32(b+216)))
	if 18310926899920143615 <= uint64(eM-67908586878892801) {
		goto ch
	}
ci:
	*(*int32)(unsafe.Add(a, _consts[82])) = 61
	u = 0
cj:
	if u == 0 {
		d = cP
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hX
	m.StepsLeft = c - 1
	hY = Fn9649(m, b+224)
	a = m.M
	c = m.StepsLeft
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	h0 = int64(*(*int32)(unsafe.Add(a, uint32(u+36))))
	h1 = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if hZ+h0 != hY+h1 {
		d = cP
		goto a
	}
	e = u
	goto B
cf:
	fZ = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(fZ)
	goto cg
ch:
	cQ = 0
	m.StepsLeft = c - 1
	Fn9647(m, b+40, b+44, cQ, b+48)
	a = m.M
	c = m.StepsLeft
	hR = int64(*(*int32)(unsafe.Add(a, uint32(ae)+36)))
	m.StepsLeft = c - 1
	f0 = Fn9646(m, eM+hR, ae)
	a = m.M
	c = m.StepsLeft
	if cQ <= f0 {
		u = ae
		goto cj
	}
	goto ci
i:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eO
	h9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+200))
	N = eO
	aE = ig
	goto ce
b9:
	if af < cT {
		goto l
	}
	goto i
ca:
	if cW <= cV {
		goto i
	}
	goto l
cb:
	if cZ <= cY {
		goto i
	}
	goto l
cc:
	if c2 <= c1 {
		goto i
	}
	goto l
cd:
	if c5 <= c4 {
		goto i
	}
	goto l
bf:
	f3 = base.I32_rem_u_s(k^-1, int32(400))
	ag = 399 - f3
	goto bg
bh:
	db = 18078704
	goto bi
bj:
	f6 = base.I32_div_u_s(0-k, int32(100))
	de = f6 ^ -1
	goto bk
bl:
	f8 = base.I32_div_u_s(-300-k, int32(400))
	dh = f8 ^ -1
	goto bm
bn:
	dl = int32(uint32(68-k)>>2) ^ dk
	goto bo
bp:
	ge = base.I32_div_u_s(0-B, int32(100))
	dn = ge ^ -1
	goto bq
br:
	do = int32(uint32(68-B)>>(uint(ai)%32)) ^ dk
	goto bs
bt:
	gg = base.I32_div_u_s(-300-B, int32(400))
	dq = gg ^ -1
	goto bu
bv:
	ds = 59
	goto bw
b:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iY
	goto q
aD:
	*(*int64)(unsafe.Add(a, uint32(b))) = eR - 7200
	gk = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if gk == 0 {
		goto ck
	}
cl:
	aj = b + 8
	eS = *(*int64)(unsafe.Add(a, uint32(b)))
	if 18310926899920143615 <= uint64(eS-67908586878892801) {
		goto cm
	}
cn:
	*(*int32)(unsafe.Add(a, _consts[82])) = 61
	f = 0
co:
	if f == 0 {
		goto b
	}
	ii = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = il
	im = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = im
	in = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = in
	m.StepsLeft = c - 1
	io = Fn9649(m, b+224)
	a = m.M
	c = m.StepsLeft
	eT = *(*int64)(unsafe.Add(a, uint32(b)))
	ip = int64(*(*int32)(unsafe.Add(a, uint32(f+36))))
	iq = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if eT+ip != io+iq {
		goto b
	}
	du = 8
	dv = *(*int32)(unsafe.Add(a, uint32(l0+du)))
	dw = *(*int32)(unsafe.Add(a, uint32(f+du)))
	gn = base.I32_rem_s(dw+2, int32(24))
	if dv != gn {
		goto cp
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	dy = 4
	I = *(*int32)(unsafe.Add(a, uint32(l0+dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(f+dy)))
	if I != dz {
		am = I
		an = dz
		ao = ak
		ap = al
		goto D
	}
	if ak == al {
		goto b
	}
	am = I
	an = I
	ao = ak
	ap = al
D:
	aF = eT - base.I64_extend_i32_s(ap+(dw-dv)*3600+(an-am)*60-ao)
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	dA = 12
	gt = *(*int32)(unsafe.Add(a, uint32(l0+dA)))
	gu = *(*int32)(unsafe.Add(a, uint32(f+dA)))
	if gt != gu {
		goto cq
	}
	eV = aF
cr:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if ir == eV {
		goto b
	}
	gv = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if gv == 0 {
		goto cs
	}
ct:
	aq = b + 8
	eW = *(*int64)(unsafe.Add(a, uint32(b)))
	if 18310926899920143615 <= uint64(eW-67908586878892801) {
		goto cu
	}
cv:
	*(*int32)(unsafe.Add(a, _consts[82])) = 61
	g = 0
cw:
	if g == 0 {
		goto b
	}
	it = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iy
	m.StepsLeft = c - 1
	iz = Fn9649(m, b+224)
	a = m.M
	c = m.StepsLeft
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	iA = int64(*(*int32)(unsafe.Add(a, uint32(g+36))))
	iB = int64(*(*int32)(unsafe.Add(a, uint32(b)+260)))
	if aG+iA != iz+iB {
		goto b
	}
	dC = 20
	dD = *(*int32)(unsafe.Add(a, uint32(l0+dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(g+dC)))
	if dD != dE {
		goto cx
	}
	dG = 16
	dH = *(*int32)(unsafe.Add(a, uint32(l0+dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(g+dG)))
	if dH != dI {
		goto cy
	}
	dK = 12
	dL = *(*int32)(unsafe.Add(a, uint32(l0+dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(g+dK)))
	if dL != dM {
		goto cz
	}
	dO = 8
	dP = *(*int32)(unsafe.Add(a, uint32(l0+dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(g+dO)))
	if dP != dQ {
		goto cA
	}
	dS = 4
	dT = *(*int32)(unsafe.Add(a, uint32(l0+dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(g+dS)))
	if dT != dU {
		goto cB
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if dW != dX {
		goto cC
	}
	dZ = 0
cD:
	C = dZ
m:
	if C != 0 {
		goto b
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if eX < aG {
		goto cE
	}
	eY = aG
cF:
	e7 = eY
	goto a2
ck:
	gl = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(gl)
	goto cl
cm:
	dt = 0
	m.StepsLeft = c - 1
	Fn9647(m, b+40, b+44, dt, b+48)
	a = m.M
	c = m.StepsLeft
	ih = int64(*(*int32)(unsafe.Add(a, uint32(aj)+36)))
	m.StepsLeft = c - 1
	gm = Fn9646(m, eS+ih, aj)
	a = m.M
	c = m.StepsLeft
	if dt <= gm {
		f = aj
		goto co
	}
	goto cn
cp:
	dx = 4
	gp = *(*int32)(unsafe.Add(a, uint32(l0+dx)))
	gq = *(*int32)(unsafe.Add(a, uint32(f+dx)))
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	gs = *(*int32)(unsafe.Add(a, uint32(f)))
	am = gp
	an = gq
	ao = gr
	ap = gs
	goto D
cq:
	eU = aF + 86400
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	eV = eU
	goto cr
cs:
	gw = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(gw)
	goto ct
cu:
	dB = 0
	m.StepsLeft = c - 1
	Fn9647(m, b+40, b+44, dB, b+48)
	a = m.M
	c = m.StepsLeft
	is = int64(*(*int32)(unsafe.Add(a, uint32(aq)+36)))
	m.StepsLeft = c - 1
	gx = Fn9646(m, eW+is, aq)
	a = m.M
	c = m.StepsLeft
	if dB <= gx {
		g = aq
		goto cw
	}
	goto cv
cx:
	if dD < dE {
		goto cG
	}
	dF = 1
cH:
	C = dF
	goto m
cG:
	dF = -1
	goto cH
cy:
	if dH < dI {
		goto cI
	}
	dJ = 1
cJ:
	C = dJ
	goto m
cI:
	dJ = -1
	goto cJ
cz:
	if dL < dM {
		goto cK
	}
	dN = 1
cL:
	C = dN
	goto m
cK:
	dN = -1
	goto cL
cA:
	if dP < dQ {
		goto cM
	}
	dR = 1
cN:
	C = dR
	goto m
cM:
	dR = -1
	goto cN
cB:
	if dT < dU {
		goto cO
	}
	dV = 1
cP:
	C = dV
	goto m
cO:
	dV = -1
	goto cP
cC:
	if dW < dX {
		goto cQ
	}
	dY = 1
cR:
	dZ = dY
	goto cD
cQ:
	dY = -1
	goto cR
cE:
	eY = eX
	goto cF
aE:
	gz = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(gz)
	goto aF
aG:
	d0 = 0
	m.StepsLeft = c - 1
	Fn9647(m, b+40, b+44, d0, b+48)
	a = m.M
	c = m.StepsLeft
	iC = int64(*(*int32)(unsafe.Add(a, uint32(ar)+36)))
	m.StepsLeft = c - 1
	gA = Fn9646(m, eZ+iC, ar)
	a = m.M
	c = m.StepsLeft
	if d0 <= gA {
		h = ar
		goto aI
	}
	goto aH
aJ:
	d4 = 4
	gC = *(*int32)(unsafe.Add(a, uint32(l0+d4)))
	gD = *(*int32)(unsafe.Add(a, uint32(h+d4)))
	gE = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(h)))
	au = gC
	av = gD
	aw = gE
	ax = gF
	goto v
aK:
	e1 = aH - 86400
	*(*int64)(unsafe.Add(a, uint32(b))) = e1
	e2 = e1
	goto aL
aM:
	gK = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(gK)
	goto aN
aO:
	d9 = 0
	m.StepsLeft = c - 1
	Fn9647(m, b+40, b+44, d9, b+48)
	a = m.M
	c = m.StepsLeft
	iN = int64(*(*int32)(unsafe.Add(a, uint32(ay)+36)))
	m.StepsLeft = c - 1
	gL = Fn9646(m, e3+iN, ay)
	a = m.M
	c = m.StepsLeft
	if d9 <= gL {
		w = ay
		goto aQ
	}
	goto aP
aR:
	iO = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = iT
	m.StepsLeft = c - 1
	iU = Fn9649(m, v)
	a = m.M
	c = m.StepsLeft
	iV = *(*int64)(unsafe.Add(a, uint32(b)))
	iW = int64(*(*int32)(unsafe.Add(a, uint32(w+36))))
	iX = int64(*(*int32)(unsafe.Add(a, uint32(v)+36)))
	if iV+iW == iU+iX {
		goto cS
	}
	ea = 0
cT:
	x = ea
	goto aS
cS:
	ea = w
	goto cT
aT:
	if ec < ed {
		goto cU
	}
	ee = 1
cV:
	D = ee
	goto k
cU:
	ee = -1
	goto cV
aU:
	if eg < eh {
		goto cW
	}
	ei = 1
cX:
	D = ei
	goto k
cW:
	ei = -1
	goto cX
aV:
	if ek < el {
		goto cY
	}
	em = 1
cZ:
	D = em
	goto k
cY:
	em = -1
	goto cZ
aW:
	if eo < ep {
		goto c0
	}
	eq = 1
c1:
	D = eq
	goto k
c0:
	eq = -1
	goto c1
aX:
	if es < et {
		goto c2
	}
	eu = 1
c3:
	D = eu
	goto k
c2:
	eu = -1
	goto c3
aY:
	if ev < ew {
		goto c4
	}
	ex = 1
c5:
	ey = ex
	goto aZ
c4:
	ex = -1
	goto c5
a0:
	e6 = e4
	goto a1
}
