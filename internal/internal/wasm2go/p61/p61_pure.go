package p61

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p51"
	"math"
	"unsafe"
)

func Fn280(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, iW, iX, iY, iZ, i0, R, i1, i2, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, G, w, fw, aC, fx, aD, x, aE, A, B, C, jc, jd, je int32
	var jf, jg, jh, ji, r, jj, jk, fy, jl, b2, c, jm, fz, jn, jo, dq int32
	var jp, b3, jq, jr, fA, fB, js, fC, fD, b4, dr, aF, jt, aZ, fE, ds int32
	var dt, du, ju, fF, jv, jw, a0, a1, jx, fG, jy, a2, jz, fH, fI, jA int32
	var fJ, fK, s, b5, dv, ap, jB, a3, fL, dw, dx, dy, jC, jD, jE, dz int32
	var a4, jF, fM, jG, jH, fN, u, b6, jI, fO, jJ, b7, jK, jL, jM, jN int32
	var jO, b8, jP, jQ, jR, D, fP, fQ, jS, jT, jU, jV, jW, jX, jY, fR int32
	var jZ, j0, fS, fT, b9, fU, aq, j1, j2, j3, dA, fV, fW, a5, fX, fY int32
	var dB, fZ, f0, j4, f1, f2, dC, j5, f3, j6, j7, f4, j8, j9, ka, kb int32
	var kc, kd, ke, kf, kg, kh, ki, kj, ca, kk, kl, km, kn, ko, kp, kq int32
	var cb, a6, kr, f5, ks, cc, kt, ku, kv, kw, kx, cd, ky, kz, kA, E int32
	var f6, f7, kB, kC, kD, kE, kF, kG, kH, f8, kI, kJ, f9, ga, ce, gb int32
	var ar, kK, kL, kM, dD, gc, gd, a7, ge, gf, dE, gg, gh, kN, gi, gj int32
	var dF, kO, gk, kP, kQ, gl, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0 int32
	var k1, k2, cf, k3, k4, k5, k6, k7, k8, cg, k9, gm, la, lb, ah, lc int32
	var gn, ch, a8, ld, gp, le, gq, gr, gs, dG, dH, aG, S, aL, lf, lg int32
	var lh, dI, gt, li, ai, gu, lj, gv, gw, gx, gy, lk, ll, dJ, dK, lm int32
	var gz, gA, gB, gC, ln, lo, dL, gD, gE, gF, gG, gH, lp, lq, gI, dM int32
	var dN, dO, dP, dQ, lr, ls, dR, dS, a9, ba, bb, lt, lu, gJ, ci, bc int32
	var bd, lv, gK, lw, gL, gM, gN, dT, dU, aH, T, aM, lx, ly, lz, dV int32
	var gO, lA, aj, gP, lB, gQ, gR, gS, gT, lC, lD, dW, dX, lE, gU, gV int32
	var gW, gX, lF, lG, dY, gY, gZ, g0, g1, g2, lH, lI, g3, dZ, d0, d1 int32
	var d2, d3, lJ, lK, d4, d5, d6, d7, d8, lL, g4, g5, be, lM, g6, d9 int32
	var g7, lN, bf, g8, g9, ea, eb, cj, bg, lO, ha, ec, hb, lP, bh, hc int32
	var hd, ed, lQ, ee, ck, cl, he, lR, hf, lS, ef, cm, cn, as, co, cp int32
	var au, av, U, V, lT, hg, lU, lV, y, lW, cq, lX, lY, hh, eg, cr int32
	var cs, eh, ei, lZ, hi, l2, l3, hj, hk, ak, aN, aw, bi, l4, ej, ek int32
	var el, al, am, l5, hl, ct, l6, hm, l7, l8, cu, l9, ma, bj, cv, aO int32
	var mb, hn, mc, md, cw, me, ho, hp, cx, cy, mf, mg, at, W, hq, hr int32
	var X, Y, Z, aa, ab, ac, mh, em, mi, mj, en, hs, eo, an, bk, mk int32
	var ht, cz, aI, ml, hu, cA, mm, mn, mo, ep, mp, bl, eq, mq, er, mr int32
	var ms, mt, mu, mv, es, mw, mx, my, bm, hv, hw, mz, mA, mB, mC, mD int32
	var mE, mF, hx, mG, hy, mH, cB, cC, mI, hz, et, mJ, mK, aJ, mL, eu int32
	var hA, mM, hB, hC, mN, mO, mP, mQ, mR, mS, ev, mT, mU, mV, hD, mW int32
	var cD, mX, mY, mZ, ew, m0, bn, cE, cF, m1, m2, cG, m3, m4, m5, m6 int32
	var m7, cH, m8, m9, na, hE, hF, hG, nb, nc, nd, ne, nf, ng, nh, ex int32
	var ni, nj, ey, hH, nk, cI, cJ, ez, nl, hI, nm, nn, ax, no, eA, np int32
	var nq, nr, hJ, ns, nt, hK, hL, hM, nu, nv, nw, nx, ny, nz, cK, nA int32
	var nB, nC, hN, nD, cL, nE, nF, nG, eB, nH, bo, aP, eC, bp, nI, nJ int32
	var cM, nK, nL, nM, cN, nN, hO, hP, aQ, bq, br, hQ, nO, nP, bs, nQ int32
	var hR, nR, nS, nT, eD, nU, bt, nV, hS, nW, nX, cO, nY, nZ, n0, eE int32
	var n1, aR, bu, bv, bw, bx, by, bz, bA, bB, bC, n2, n3, n4, bD, aS int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, n5, n6, n7, hT, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, n8, n9, cP, oa, ob, oc, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, od, hU, hV, cQ, bM, cR, cS, cT, aT, cU, bN int32
	var cV, cW, cX, cY, oe, cZ, eY, of, hW, og, oh, hX, eZ, v, H, ae int32
	var I, t, ay, J, F, az, K, L, oi, e0, oj, ok, hY, hZ, h0, h1 int32
	var h2, h3, ol, h4, om, c0, c1, bO, on, h5, oo, op, c2, oq, h6, c3 int32
	var bP, bQ, or, c4, os, h7, ot, ou, h8, aA, O, P, ov, c5, ow, h9 int32
	var c6, ox, ia, oy, oz, oA, oB, oC, e1, oD, oE, oF, c7, e2, ib, oG int32
	var oH, oI, oJ, oK, oL, oM, ic, oN, oO, e3, oP, id, oQ, oR, ie, oS int32
	var oT, oU, oV, oW, oX, oY, e4, oZ, o0, o1, ig, o2, e5, o3, c8, o4 int32
	var ih, o5, o6, ii, aU, ij, o7, c9, o8, ik, da, o9, il, pa, pb, pc int32
	var pd, pe, e6, pf, pg, ph, db, e7, im, pi, pj, pk, pl, pm, pn, po int32
	var in, pp, pq, e8, pr, io, ps, pt, ip, pu, pv, pw, px, py, pz, pA int32
	var e9, pB, pC, pD, iq, pE, fa, pF, dc, pG, ir, pH, pI, is, af, it int32
	var pJ, fb, pK, pL, iu, iv, aK, iw, ix, iy, iz, pM, dd, bR, pN, iA int32
	var pO, pP, de, pQ, iB, df, aV, pR, dg, pS, pT, bS, pU, iC, pV, pW int32
	var pX, pY, pZ, fc, p0, p1, p2, dh, fd, iD, p3, p4, p5, p6, p7, p8 int32
	var p9, iE, qa, qb, fe, qc, iF, qd, qe, iG, qf, qg, qh, qi, qj, qk int32
	var ql, ff, qm, qn, qo, iH, qp, fg, qq, bT, fh, qr, qs, bU, qt, iI int32
	var qu, qv, qw, fi, qx, di, qy, qz, dj, qA, iJ, qB, qC, iK, dk, fj int32
	var fk, qD, qE, iL, qF, qG, iM, ao, dl, dm, dn, qH, qI, qJ, iN, qK int32
	var qL, qM, qN, qO, fl, qP, qQ, qR, do, fm, iO, qS, qT, qU, qV, qW int32
	var qX, qY, iP, qZ, q0, fn, q1, iQ, q2, q3, iR, q4, q5, q6, q7, q8 int32
	var q9, ra, fo, rb, rc, rd, iS, re, iT, aW, aX, rf, d, e, f, g int32
	var h, i, j, k, l, n, o, p, rg, rh, ri, rj, rk, rl, ad, rm int32
	var rn, ro int32
	var rp, z, rq, fp, rr, iU, rs, fq, rt, iV, ru, bV, fr, aY, rv, bW float64
	var fs, Q, aB, rw, bX, rx, ft, bY, bZ, b0, b1, fu, fv, dp, N, q float64
	ag = 0
	iW = m.G1
	if iW == 2 {
		goto H
	}
	G = l0
	w = l1
	fw = ag
	aC = ag
	fx = ag
	aD = ag
	x = ag
	aE = ag
	A = ag
	B = ag
	C = ag
	z = float64(0)
I:
	jc = m.G1
	if jc == 2 {
		goto J
	}
	r = ag
K:
	jj = m.G1
	if jj == 0 {
		goto L
	}
	b2 = fw
	c = fx
M:
	jm = m.G1
	fz = 0
	if base.B2i32(jm == fz)|base.B2i32(r == fz) != 0 {
		goto N
	}
	dq = b2
O:
	jp = m.G1
	if jp != 0 {
		goto P
	}
	b3 = base.B2i32(dq == 0)
Q:
	jq = m.G1
	if jq == 0 {
		goto R
	}
	b4 = b3
	dr = aC
	aF = aE
S:
	jt = m.G1
	if jt == 0 {
		goto T
	}
	dt = dr
	du = aD
U:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(r == 1) != 0 {
		goto V
	}
W:
	jw = m.G1
	if jw == 0 {
		goto X
	}
	a0 = dt
	a1 = du
Y:
	jx = m.G1
	if jx == 0 {
		goto Z
	}
	s = G
	b5 = b4
	dv = a0
	ap = aF
aa:
	jB = m.G1
	if jB == 0 {
		goto ab
	}
	dx = dv
	dy = a1
ac:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(r == 2) != 0 {
		goto ad
	}
ae:
	jE = m.G1
	if jE == 0 {
		goto af
	}
	dz = dx
	a4 = dy
ag:
	jF = m.G1
	if jF == 0 {
		goto ah
	}
	u = w
	b6 = b5
ai:
	jI = m.G1
	if b6 != 0 {
		goto aj
	}
	fO = 1
ak:
	if fO != 0 {
		goto al
	}
am:
	ko = m.G1
	if ko == 0 {
		goto an
	}
	cb = b6
	a6 = dz
ao:
	kr = m.G1
	if cb != 0 {
		goto ap
	}
	f5 = 1
aq:
	if f5 != 0 {
		goto ar
	}
as:
	k7 = m.G1
	if k7 == 0 {
		goto at
	}
	cg = cb
au:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(r == 5) != 0 {
		goto av
	}
	ah = cg
aw:
	lc = m.G1
	if lc == 0 {
		goto ax
	}
	ch = a6
	a8 = a4
ay:
	ld = m.G1
	if ld == 0 {
		goto az
	}
	dG = ch
	dH = a8
	aG = A
	S = B
	aL = C
aA:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(r == 6) != 0 {
		goto aB
	}
	bV = z
aC:
	lh = m.G1
	if lh == 0 {
		goto aD
	}
	dM = dG
	dN = dH
	dO = aG
	dP = S
	dQ = aL
	fr = bV
aE:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(r == 7) != 0 {
		goto aF
	}
aG:
	dR = dM
	dS = dN
	a9 = dO
	ba = dP
	bb = dQ
	aY = fr
j:
	lt = m.G1
	if lt == 0 {
		goto aH
	}
	ci = dR
	bc = dS
	bd = ap
aI:
	lv = m.G1
	if lv == 0 {
		goto aJ
	}
	dT = ci
	dU = bc
	aH = a9
	T = ba
	aM = bb
aK:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(r == 8) != 0 {
		goto aL
	}
	bW = aY
aM:
	lz = m.G1
	if lz == 0 {
		goto aN
	}
	dZ = dT
	d0 = dU
	d1 = aH
	d2 = T
	d3 = aM
	fs = bW
aO:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(r == 9) != 0 {
		goto aP
	}
aQ:
	d4 = dZ
	d5 = d0
	d6 = d1
	d7 = d2
	d8 = d3
	Q = fs
k:
	lL = m.G1
	if lL == 0 {
		goto aR
	}
	cm = s
	cn = u
	as = d4
	co = d5
	cp = x
	au = bd
	av = d6
	U = d7
	V = d8
aS:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(r == 10) != 0 {
		goto aT
	}
	y = cn
aU:
	lW = m.G1
	if lW != 0 {
		goto aV
	}
	cq = base.B2i32(0 <= au)
aW:
	lX = m.G1
	if lX == 0 {
		goto aX
	}
	cr = cm
	cs = cq
	eh = cp
	ei = au
aY:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(r == 11) != 0 {
		goto aZ
	}
	hj = ah
a0:
	hk = cr
	ak = hj
	aN = cs
	aw = eh
	bi = ei
a1:
	l4 = m.G1
	if l4 == 0 {
		goto a2
	}
	el = hk
	al = as
	am = bi
a3:
	l5 = m.G1
	if l5 == 0 {
		goto a4
	}
	ct = el
a5:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(r == 12) != 0 {
		goto a6
	}
	cu = ct
a7:
	l9 = m.G1
	if l9 == 0 {
		goto a8
	}
	bj = cu
	cv = aN
	aO = av
a9:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(r == 13) != 0 {
		goto ba
	}
	cw = cv
bb:
	me = m.G1
	if me == 0 {
		goto bc
	}
	hp = bj
	cx = cw
	cy = aO
bd:
	mf = m.G1
	if mf == 0 {
		goto be
	}
	at = hp
	W = y
	hq = ak
	hr = al
	X = cx
	Y = aw
	Z = am
	aa = cy
	ab = U
	ac = V
	aB = Q
bf:
	mh = m.G1
	if mh != 0 {
		goto bg
	}
	em = base.B2i32(W == 0)
bh:
	mi = m.G1
	if mi == 0 {
		goto bi
	}
	an = em
	bk = hr
bj:
	mk = m.G1
	if mk == 0 {
		goto bk
	}
	cz = W
	aI = bk
bl:
	ml = m.G1
	if ml == 0 {
		goto bm
	}
	cA = cz
bn:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(r == 14) != 0 {
		goto bo
	}
	ep = at
bp:
	mp = m.G1
	if mp == 0 {
		aW = ep
		aX = c
		goto b
	}
	bl = ep
	eq = cA
bq:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(r == 15) != 0 {
		goto br
	}
	cD = eq
bs:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(r == 16) != 0 {
		goto bt
	}
	ew = bl
bu:
	m0 = m.G1
	if m0 == 0 {
		aW = ew
		aX = c
		goto b
	}
	bn = ew
	cE = cD
	cF = aI
bv:
	m1 = m.G1
	if m1 == 0 {
		goto bw
	}
	bX = aB
bx:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(r == 17) != 0 {
		goto by
	}
	cL = cE
bz:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(r == 18) != 0 {
		goto bA
	}
	eB = bn
bB:
	nH = m.G1
	if nH == 0 {
		aW = eB
		aX = c
		goto b
	}
	bo = eB
	aP = cL
	eC = an
	bp = cF
	bY = bX
l:
	nI = m.G1
	if nI == 0 {
		goto bC
	}
	cM = eC
bD:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(r == 19) != 0 {
		goto bE
	}
	cN = cM
bF:
	nN = m.G1
	if nN == 0 {
		goto bG
	}
	hP = cN
bH:
	aQ = bo
	bq = aP
	br = hP
	hQ = bp
	bZ = bY
bI:
	nO = m.G1
	if nO == 0 {
		goto bJ
	}
	bs = hQ
bK:
	nQ = m.G1
	if bs != 0 {
		goto bL
	}
	hR = 1
bM:
	if hR != 0 {
		goto bN
	}
	bt = bs
bO:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(r == 21) != 0 {
		goto bP
	}
	cO = bq
bQ:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(r == 22) != 0 {
		goto bR
	}
	eE = aQ
bS:
	n1 = m.G1
	if n1 == 0 {
		aW = eE
		aX = c
		goto b
	}
	aR = eE
	bu = cO
	bv = br
	bw = bt
	bx = X
	by = Y
	bz = Z
	bA = aa
	bB = ab
	bC = ac
	b0 = bZ
d:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(r == 23) != 0 {
		goto bT
	}
bU:
	n4 = m.G1
	if n4 == 0 {
		goto bV
	}
	bD = aR
	aS = bu
	bE = bv
	bF = bw
	bG = bx
	bH = by
	bI = bz
	bJ = bA
	bK = bB
	bL = bC
	b1 = b0
e:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(r == 24) != 0 {
		goto bW
	}
bX:
	n7 = m.G1
	if n7 == 0 {
		goto bY
	}
	hT = bD
	eF = aS
	eG = bE
	eH = bF
	eI = bG
	eJ = bH
	eK = bI
	eL = bJ
	eM = bK
	eN = bL
	fu = b1
bZ:
	n8 = m.G1
	if n8 == 0 {
		goto b0
	}
	cP = hT
b1:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(r == 25) != 0 {
		goto b2
	}
b3:
	oc = m.G1
	if oc == 0 {
		goto b4
	}
	eO = cP
	eP = eF
	eQ = eG
	eR = eH
	eS = eI
	eT = eJ
	eU = eK
	eV = eL
	eW = eM
	eX = eN
	fv = fu
m:
	od = m.G1
	if od == 0 {
		goto b5
	}
	hU = eO
	hV = eT
b6:
	cQ = hU
	bM = eP
	cR = eQ
	cS = eR
	cT = r
	aT = c
	cU = eS
	bN = hV
	cV = eU
	cW = eV
	cX = eW
	cY = eX
	dp = fv
n:
	oe = m.G1
	if oe == 0 {
		goto b7
	}
	cZ = cQ
	eY = cS
b8:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(cT == 26) != 0 {
		goto b9
	}
	hX = bM
ca:
	eZ = cZ
	v = hX
	H = cR
	ae = eY
	I = cT
	t = aT
	ay = cU
	J = bN
	F = cV
	az = cW
	K = cX
	L = cY
	N = dp
o:
	oi = m.G1
	if oi != 0 {
		goto cb
	}
	e0 = base.B2i32(H == 0)
cc:
	oj = m.G1
	if oj == 0 {
		goto cd
	}
	c0 = e0
	c1 = ay
	bO = az
ce:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(I == 27) != 0 {
		goto cf
	}
	c2 = c1
cg:
	oq = m.G1
	if c2 != 0 {
		goto ch
	}
	h6 = 1
ci:
	if h6 == 0 {
		aA = c0
		O = c2
		P = bO
		goto f
	}
	c3 = c0
	bP = c2
	bQ = bO
g:
	or = m.G1
	if or == 0 {
		goto cj
	}
	c4 = c3
ck:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(I == 28) != 0 {
		goto cl
	}
	h8 = c4
cm:
	aA = h8
	O = bP
	P = bQ
f:
	ov = m.G1
	if ov != 0 {
		goto cn
	}
	c5 = base.B2i32(F == 0)
co:
	ow = m.G1
	if ow == 0 {
		goto cp
	}
	c6 = c5
cq:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(I == 29) != 0 {
		goto cr
	}
	e5 = c6
cs:
	o3 = m.G1
	if o3 == 0 {
		goto ct
	}
	c8 = e5
cu:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(I == 30) != 0 {
		goto cv
	}
	ii = aA
cw:
	aU = ii
	ij = c8
cx:
	o7 = m.G1
	if o7 != 0 {
		goto cy
	}
	c9 = base.B2i32(ae == 0)
cz:
	o8 = m.G1
	if o8 == 0 {
		goto cA
	}
	da = c9
cB:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(I == 31) != 0 {
		goto cC
	}
	fa = da
cD:
	pF = m.G1
	if pF == 0 {
		goto cE
	}
	dc = fa
cF:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(I == 32) != 0 {
		goto cG
	}
	is = aU
cH:
	af = is
	it = dc
cI:
	pJ = m.G1
	if pJ != 0 {
		goto cJ
	}
	fb = base.B2i32(v == 0)
cK:
	pK = m.G1
	if pK == 0 {
		goto cL
	}
	dd = fb
	bR = ae
cM:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(I == 33) != 0 {
		goto cN
	}
	de = dd
cO:
	pQ = m.G1
	if de != 0 {
		goto cP
	}
	iB = 1
cQ:
	if iB == 0 {
		ao = af
		dl = v
		dm = de
		dn = bR
		goto h
	}
	df = de
	aV = bR
i:
	pR = m.G1
	if pR != 0 {
		goto cR
	}
	dg = base.B2i32(v&1 == 0)
cS:
	pS = m.G1
	if pS == 0 {
		goto cT
	}
	bS = dg
cU:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(I == 34) != 0 {
		goto cV
	}
	fg = v
cW:
	qq = m.G1
	if qq == 0 {
		dk = fg
		fj = bS
		fk = aV
		goto cX
	}
	bT = fg
	fh = bS
cY:
	qr = m.G1
	if qr == 0 {
		goto cZ
	}
	bU = aV
c0:
	qt = m.G1
	if bU != 0 {
		goto c1
	}
	iI = 1
c2:
	if iI != 0 {
		goto c3
	}
	di = bU
c4:
	qy = m.G1
	if qy == 0 {
		goto c5
	}
	dj = fh
c6:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(I == 36) != 0 {
		goto c7
	}
	iK = bT
c8:
	dk = iK
	fj = dj
	fk = di
cX:
	qD = m.G1
	if qD == 0 {
		goto c9
	}
da:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(I == 37) != 0 {
		goto db
	}
	iM = af
dc:
	ao = iM
	dl = dk
	dm = fj
	dn = fk
h:
	qH = m.G1
	if qH == 0 {
		goto dd
	}
de:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(I == 38) != 0 {
		goto df
	}
	iT = ao
dg:
	aW = iT
	aX = t
b:
	rf = m.G1
	if rf == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 52
	i0 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(R)))
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	i5 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	i6 = *(*int32)(unsafe.Add(a, uint32(R)+24))
	i7 = *(*int32)(unsafe.Add(a, uint32(R)+28))
	i8 = *(*int32)(unsafe.Add(a, uint32(R)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(R)+36))
	rp = *(*float64)(unsafe.Add(a, uint32(R)+40))
	ja = *(*int32)(unsafe.Add(a, uint32(R)+48))
	jb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	G = i1
	w = jb
	fw = i2
	aC = i3
	fx = i4
	aD = i5
	x = i6
	aE = i7
	A = i8
	B = i9
	C = ja
	z = rp
	goto I
a:
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = p
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 4
	rl = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(ad)+36)) = n
	*(*float64)(unsafe.Add(a, uint32(ad)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(ad)+48)) = o
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 52
	m.StepsLeft = b
	return 0
J:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	r = ji
	goto K
L:
	jk = m.G0
	fy = jk - 208
	m.G0 = fy
	jl = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = jl
	c = fy
	goto M
N:
	m.StepsLeft = b - 1
	jn = Fn5966(m, w, b2)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		d = G
		e = w
		f = b2
		g = aC
		h = c
		i = aD
		j = x
		k = aE
		l = A
		n = B
		o = C
		q = z
		p = 0
		goto a
	}
	dq = jn
	goto O
P:
	b3 = dq
	goto Q
R:
	if b3 != 0 {
		at = G
		W = w
		hq = b3
		hr = aC
		X = aD
		Y = x
		Z = aE
		aa = A
		ab = B
		ac = C
		aB = z
		goto bf
	}
	jr = base.B2i32(G == 0)
	if G == 0 {
		aR = G
		bu = w
		bv = jr
		bw = aC
		bx = aD
		by = x
		bz = aE
		bA = A
		bB = B
		bC = C
		b0 = z
		goto d
	}
	fA = G & 3
	if fA != 0 {
		aR = G
		bu = w
		bv = fA
		bw = aC
		bx = aD
		by = x
		bz = aE
		bA = A
		bB = B
		bC = C
		b0 = z
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(G)))
	js = base.B2i32(fB&31 != 12)
	if fB&31 != 12 {
		aR = G
		bu = w
		bv = js
		bw = aC
		bx = aD
		by = x
		bz = aE
		bA = A
		bB = B
		bC = C
		b0 = z
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fD = fC & -2
	b4 = fD
	dr = fD
	aF = fC
	goto S
T:
	aZ = dr
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = base.B2i32(aZ == 17197188)
	if aZ == 17197188 {
		a0 = aZ
		a1 = fE
		goto Y
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	if ds != 0 {
		aZ = ds
		goto di
	}
	dt = ds
	du = fE
	goto U
V:
	m.StepsLeft = b - 1
	Fn3913(m, b4, 17197188)
	a = m.M
	b = m.StepsLeft
	fF = 1
	jv = m.G1
	if jv == fF {
		d = G
		e = w
		f = b4
		g = dt
		h = c
		i = du
		j = x
		k = aF
		l = A
		n = B
		o = C
		q = z
		p = fF
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	fG = G + 20
	if aF&1 == 0 {
		goto dj
	}
	a2 = fG
dk:
	jz = base.B2i32(w == 0)
	if w == 0 {
		bD = a2
		aS = w
		bE = jz
		bF = a0
		bG = a1
		bH = x
		bI = aF
		bJ = A
		bK = B
		bL = C
		b1 = z
		goto e
	}
	fH = w & 3
	if fH != 0 {
		bD = a2
		aS = w
		bE = fH
		bF = a0
		bG = a1
		bH = x
		bI = aF
		bJ = A
		bK = B
		bL = C
		b1 = z
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(w)))
	jA = base.B2i32(fI&31 != 12)
	if fI&31 != 12 {
		bD = a2
		aS = w
		bE = jA
		bF = a0
		bG = a1
		bH = x
		bI = aF
		bJ = A
		bK = B
		bL = C
		b1 = z
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fK = fJ & -2
	s = a2
	b5 = fK
	dv = fK
	ap = fJ
	goto aa
dj:
	jy = *(*int32)(unsafe.Add(a, uint32(fG)))
	a2 = jy
	goto dk
ab:
	a3 = dv
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = base.B2i32(a3 == 17197188)
	if a3 == 17197188 {
		dz = a3
		a4 = fL
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a3)+52))
	if dw != 0 {
		a3 = dw
		goto dl
	}
	dx = dw
	dy = fL
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3913(m, b5, 17197188)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		d = s
		e = w
		f = b5
		g = dx
		h = c
		i = dy
		j = x
		k = ap
		l = A
		n = B
		o = C
		q = z
		p = 2
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	fM = w + 20
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ap&1 != 0 {
		goto dm
	}
	jH = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = jH
dn:
	u = fN
	b6 = base.B2i32(jG&128 == 0)
	goto ai
dm:
	fN = fM
	goto dn
aj:
	fO = jI
	goto ak
al:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(r == 3) != 0 {
		goto do
	}
dp:
	goto am
do:
	b7 = 0
	jK = m.G1
	if jK == 2 {
		goto dq
	}
	D = s
	fP = b7
	fQ = b7
	fp = float64(0)
dr:
	jS = m.G1
	if jS == 2 {
		goto ds
	}
	fR = b7
dt:
	jZ = m.G1
	if jZ == 0 {
		goto du
	}
	b9 = fP
	fU = b7
	aq = fQ
dv:
	j1 = m.G1
	if j1 == 0 {
		goto dw
	}
	dC = b9
dx:
	j5 = m.G1
	f3 = 0
	if base.B2i32(j5 == f3)|base.B2i32(fR == f3) != 0 {
		goto dy
	}
	iU = fp
dz:
	j7 = m.G1
	if j7 == 0 {
		goto dA
	}
p:
	kd = m.G1
	if kd == 0 {
		goto dB
	}
q:
	kn = m.G1
	if kn == 1 {
		d = s
		e = u
		f = b6
		g = dz
		h = c
		i = a4
		j = x
		k = ap
		l = A
		n = B
		o = C
		q = z
		p = 3
		goto a
	}
	goto dp
dq:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 20
	jO = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(b8)))
	jQ = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	rq = *(*float64)(unsafe.Add(a, uint32(b8)+12))
	D = jP
	fP = jQ
	fQ = jR
	fp = rq
	goto dr
dC:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = D
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(ca)+12)) = fp
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 20
	goto q
ds:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	fR = jY
	goto dt
du:
	j0 = m.G0
	fS = j0 - 16
	m.G0 = fS
	fT = *(*int32)(unsafe.Add(a, uint32(D)))
	b9 = fT
	fU = fT & 4
	aq = fS
	goto dv
dw:
	if fU != 0 {
		goto p
	}
	if b9&2 != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b9 | 2
	dA = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fV = 63
	fW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	a5 = dA&fV - fW + int32(uint32(dA)>>12)&31*3600 + int32(uint32(dA)>>6)&fV*60
	fX = 86400
	if 86399 < uint32(a5) {
		goto dE
	}
	fY = a5
dF:
	if a5 < 0 {
		goto dG
	}
	dB = fY
dH:
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = dB
	fZ = dB
	f0 = fW
dI:
	j4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f1 = fZ + f0
	if f1 < 0 {
		goto dJ
	}
	f2 = base.B2i32(86399 < uint32(f1))
dK:
	dC = j4 + f2
	goto dx
dD:
	j2 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	j3 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	fZ = j3
	f0 = j2
	goto dI
dE:
	fY = a5 - fX
	goto dF
dG:
	dB = a5 + fX
	goto dH
dJ:
	f2 = -1
	goto dK
dy:
	m.StepsLeft = b - 1
	rr = Fn360(m, D)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto dC
	}
	iU = rr
	goto dz
dA:
	f4 = 4
	m.StepsLeft = b - 1
	Fn361(m, dC, iU, aq+12, aq+8, aq+f4)
	a = m.M
	b = m.StepsLeft
	j8 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j9 | f4
	ka = *(*int32)(unsafe.Add(a, uint32(D)+20))
	kb = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ka&131071 | kb<<22 | kc<<17
	goto p
dB:
	m.G0 = aq + 16
	goto q
an:
	kp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cb = base.B2i32(kq&128 == 0)
	a6 = kp
	goto ao
ap:
	f5 = kr
	goto aq
ar:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(r == 4) != 0 {
		goto dL
	}
dM:
	goto as
dL:
	cc = 0
	kt = m.G1
	if kt == 2 {
		goto dN
	}
	E = u
	f6 = cc
	f7 = cc
	fq = float64(0)
dO:
	kB = m.G1
	if kB == 2 {
		goto dP
	}
	f8 = cc
dQ:
	kI = m.G1
	if kI == 0 {
		goto dR
	}
	ce = f6
	gb = cc
	ar = f7
dS:
	kK = m.G1
	if kK == 0 {
		goto dT
	}
	dF = ce
dU:
	kO = m.G1
	gk = 0
	if base.B2i32(kO == gk)|base.B2i32(f8 == gk) != 0 {
		goto dV
	}
	iV = fq
dW:
	kQ = m.G1
	if kQ == 0 {
		goto dX
	}
r:
	kW = m.G1
	if kW == 0 {
		goto dY
	}
s:
	k6 = m.G1
	if k6 == 1 {
		d = s
		e = u
		f = cb
		g = a6
		h = c
		i = a4
		j = x
		k = ap
		l = A
		n = B
		o = C
		q = z
		p = 4
		goto a
	}
	goto dM
dN:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 20
	kx = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(cd)))
	kz = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	rs = *(*float64)(unsafe.Add(a, uint32(cd)+12))
	E = ky
	f6 = kz
	f7 = kA
	fq = rs
	goto dO
dZ:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = 0
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = E
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = ar
	*(*float64)(unsafe.Add(a, uint32(cf)+12)) = fq
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 20
	goto s
dP:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	f8 = kH
	goto dQ
dR:
	kJ = m.G0
	f9 = kJ - 16
	m.G0 = f9
	ga = *(*int32)(unsafe.Add(a, uint32(E)))
	ce = ga
	gb = ga & 4
	ar = f9
	goto dS
dT:
	if gb != 0 {
		goto r
	}
	if ce&2 != 0 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ce | 2
	dD = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gc = 63
	gd = *(*int32)(unsafe.Add(a, uint32(E)+28))
	a7 = dD&gc - gd + int32(uint32(dD)>>12)&31*3600 + int32(uint32(dD)>>6)&gc*60
	ge = 86400
	if 86399 < uint32(a7) {
		goto d1
	}
	gf = a7
d2:
	if a7 < 0 {
		goto d3
	}
	dE = gf
d4:
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = dE
	gg = dE
	gh = gd
d5:
	kN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gi = gg + gh
	if gi < 0 {
		goto d6
	}
	gj = base.B2i32(86399 < uint32(gi))
d7:
	dF = kN + gj
	goto dU
d0:
	kL = *(*int32)(unsafe.Add(a, uint32(E)+28))
	kM = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gg = kM
	gh = kL
	goto d5
d1:
	gf = a7 - ge
	goto d2
d3:
	dE = a7 + ge
	goto d4
d6:
	gj = -1
	goto d7
dV:
	m.StepsLeft = b - 1
	rt = Fn360(m, E)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		goto dZ
	}
	iV = rt
	goto dW
dX:
	gl = 4
	m.StepsLeft = b - 1
	Fn361(m, dF, iV, ar+12, ar+8, ar+gl)
	a = m.M
	b = m.StepsLeft
	kR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = kS | gl
	kT = *(*int32)(unsafe.Add(a, uint32(E)+20))
	kU = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = kT&131071 | kU<<22 | kV<<17
	goto r
dY:
	m.G0 = ar + 16
	goto s
at:
	k8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = k8
	cg = c + 192
	goto au
av:
	gm = 1
	m.StepsLeft = b - 1
	la = Fn8516(m, a6, 45, gm, cg)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == gm {
		d = s
		e = u
		f = cg
		g = a6
		h = c
		i = a4
		j = x
		k = ap
		l = A
		n = B
		o = C
		q = z
		p = 5
		goto a
	}
	ah = la
	goto aw
ax:
	gn = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = gn
	a8 = gn & 128
	goto ay
az:
	if a8 != 0 {
		dM = ch
		dN = a8
		dO = A
		dP = B
		dQ = C
		fr = z
		goto aE
	}
	gp = ch & 1
	if gp != 0 {
		dR = gp
		dS = a8
		a9 = A
		ba = B
		bb = C
		aY = z
		goto j
	}
	le = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	gr = int32(uint32(gq) >> 22)
	gs = int32(uint32(gq) >> 17)
	dG = gs
	dH = gr
	aG = gs & 31
	S = gr & 15
	aL = le
	goto aA
aB:
	m.StepsLeft = b - 1
	ru = Fn360(m, s)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		d = s
		e = u
		f = ah
		g = dG
		h = c
		i = dH
		j = x
		k = ap
		l = aG
		n = S
		o = aL
		q = z
		p = 6
		goto a
	}
	bV = ru
	goto aC
aD:
	dI = c + 204
	gt = c + 200
	li = base.B2i32(S < 3)
	ai = aL - li
	if base.F64_eq(bV, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d8
	}
	if S < 3 {
		goto d9
	}
	dK = S
ea:
	lm = base.I32_div_s(dK*979-2919, int32(32))
	gz = ai * 1461
	gA = 2
	if ai < 0 {
		goto eb
	}
	gB = int32(uint32(gz) >> (uint(gA) % 32))
ec:
	if ai < 0 {
		goto ed
	}
	lo = base.I32_div_u_s(ai, int32(100))
	dL = lo
ee:
	gD = aG + lm + gB - dL + dL>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(gD), bV) != 0 {
		goto ef
	}
	gG = gD
	gH = 1
eg:
	*(*int32)(unsafe.Add(a, uint32(gt))) = gH
	*(*int32)(unsafe.Add(a, uint32(dI))) = gG
eh:
	lp = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(s)))
	gI = lq | 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gI
	dR = gI
	dS = dI
	a9 = aG
	ba = S
	bb = aL
	aY = bV
	goto j
d8:
	if S < 3 {
		goto ei
	}
	gu = S
ej:
	lj = base.I32_div_s(gu*979-2919, int32(32))
	gv = ai * 1461
	gw = 2
	if ai < 0 {
		goto ek
	}
	gx = int32(uint32(gv) >> (uint(gw) % 32))
el:
	if ai < 0 {
		goto em
	}
	ll = base.I32_div_u_s(ai, int32(100))
	dJ = ll
en:
	*(*int32)(unsafe.Add(a, uint32(dI))) = aG + lj + gx - dJ + dJ>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(gt))) = 1
	goto eh
ei:
	gu = S + 12
	goto ej
ek:
	gx = gv >> (uint(gw) % 32)
	goto el
em:
	gy = -1
	lk = base.I32_div_u_s(ai^gy, int32(100))
	dJ = lk ^ gy
	goto en
d9:
	dK = S + 12
	goto ea
eb:
	gB = gz >> (uint(gA) % 32)
	goto ec
ed:
	gC = -1
	ln = base.I32_div_u_s(ai^gC, int32(100))
	dL = ln ^ gC
	goto ee
ef:
	gE = 0
	if S < 3 {
		goto eo
	}
	gF = gE
ep:
	gG = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aL+gF+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(dK+1), float64(30.6001)))), base.F64_convert_i32_s(aG)), float64(-1524)))
	gH = gE
	goto eg
eo:
	gF = -1
	goto ep
aF:
	m.StepsLeft = b - 1
	Fn365(m, s)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		d = s
		e = u
		f = ah
		g = dM
		h = c
		i = dN
		j = x
		k = ap
		l = dO
		n = dP
		o = dQ
		q = fr
		p = 7
		goto a
	}
	goto aG
aH:
	lu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(u)))
	ci = gJ
	bc = gJ & 128
	bd = lu
	goto aI
aJ:
	if bc != 0 {
		dZ = ci
		d0 = bc
		d1 = a9
		d2 = ba
		d3 = bb
		fs = aY
		goto aO
	}
	gK = ci & 1
	if gK != 0 {
		d4 = gK
		d5 = bc
		d6 = a9
		d7 = ba
		d8 = bb
		Q = aY
		goto k
	}
	lw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(u)+20))
	gM = int32(uint32(gL) >> 22)
	gN = int32(uint32(gL) >> 17)
	dT = gN
	dU = gM
	aH = gN & 31
	T = gM & 15
	aM = lw
	goto aK
aL:
	m.StepsLeft = b - 1
	rv = Fn360(m, u)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		d = s
		e = u
		f = ah
		g = dT
		h = c
		i = dU
		j = x
		k = bd
		l = aH
		n = T
		o = aM
		q = aY
		p = 8
		goto a
	}
	bW = rv
	goto aM
aN:
	dV = c + 204
	gO = c + 200
	lA = base.B2i32(T < 3)
	aj = aM - lA
	if base.F64_eq(bW, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto eq
	}
	if T < 3 {
		goto er
	}
	dX = T
es:
	lE = base.I32_div_s(dX*979-2919, int32(32))
	gU = aj * 1461
	gV = 2
	if aj < 0 {
		goto et
	}
	gW = int32(uint32(gU) >> (uint(gV) % 32))
eu:
	if aj < 0 {
		goto ev
	}
	lG = base.I32_div_u_s(aj, int32(100))
	dY = lG
ew:
	gY = aH + lE + gW - dY + dY>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(gY), bW) != 0 {
		goto ex
	}
	g1 = gY
	g2 = 1
ey:
	*(*int32)(unsafe.Add(a, uint32(gO))) = g2
	*(*int32)(unsafe.Add(a, uint32(dV))) = g1
ez:
	lH = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(u)))
	g3 = lI | 1
	*(*int32)(unsafe.Add(a, uint32(u))) = g3
	d4 = g3
	d5 = dV
	d6 = aH
	d7 = T
	d8 = aM
	Q = bW
	goto k
eq:
	if T < 3 {
		goto eA
	}
	gP = T
eB:
	lB = base.I32_div_s(gP*979-2919, int32(32))
	gQ = aj * 1461
	gR = 2
	if aj < 0 {
		goto eC
	}
	gS = int32(uint32(gQ) >> (uint(gR) % 32))
eD:
	if aj < 0 {
		goto eE
	}
	lD = base.I32_div_u_s(aj, int32(100))
	dW = lD
eF:
	*(*int32)(unsafe.Add(a, uint32(dV))) = aH + lB + gS - dW + dW>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(gO))) = 1
	goto ez
eA:
	gP = T + 12
	goto eB
eC:
	gS = gQ >> (uint(gR) % 32)
	goto eD
eE:
	gT = -1
	lC = base.I32_div_u_s(aj^gT, int32(100))
	dW = lC ^ gT
	goto eF
er:
	dX = T + 12
	goto es
et:
	gW = gU >> (uint(gV) % 32)
	goto eu
ev:
	gX = -1
	lF = base.I32_div_u_s(aj^gX, int32(100))
	dY = lF ^ gX
	goto ew
ex:
	gZ = 0
	if T < 3 {
		goto eG
	}
	g0 = gZ
eH:
	g1 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aM+g0+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(dX+1), float64(30.6001)))), base.F64_convert_i32_s(aH)), float64(-1524)))
	g2 = gZ
	goto ey
eG:
	g0 = -1
	goto eH
aP:
	m.StepsLeft = b - 1
	Fn365(m, u)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		d = s
		e = u
		f = ah
		g = dZ
		h = c
		i = d0
		j = x
		k = bd
		l = d1
		n = d2
		o = d3
		q = fs
		p = 9
		goto a
	}
	goto aQ
aR:
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g5 = 0
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if be&128 == g5 {
		goto eI
	}
	if be&2 != 0 {
		goto eJ
	}
	g6 = be | 2
	*(*int32)(unsafe.Add(a, uint32(s))) = g6
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	g7 = 63
	lN = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bf = d9&g7 - lN + int32(uint32(d9)>>12)&31*3600 + int32(uint32(d9)>>6)&g7*60
	g8 = 86400
	if 86399 < uint32(bf) {
		goto eK
	}
	g9 = bf
eL:
	if bf < 0 {
		goto eM
	}
	ea = g9
eN:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ea
	eb = ea
	cj = g6
t:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg&128 == 0 {
		ee = cj
		ck = bg
		cl = g5
		goto u
	}
	if bg&2 != 0 {
		goto eO
	}
	ha = bg | 2
	*(*int32)(unsafe.Add(a, uint32(u))) = ha
	ec = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hb = 63
	lP = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bh = ec&hb - lP + int32(uint32(ec)>>12)&31*3600 + int32(uint32(ec)>>6)&hb*60
	hc = 86400
	if 86399 < uint32(bh) {
		goto eP
	}
	hd = bh
eQ:
	if bh < 0 {
		goto eR
	}
	ed = hd
eS:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ed
	lQ = *(*int32)(unsafe.Add(a, uint32(s)))
	ee = lQ
	ck = ha
	cl = ed
u:
	he = 1
	if ee&128 != 0 {
		goto eT
	}
	hf = he
eU:
	if ck&128 != 0 {
		goto eV
	}
	ef = he
eW:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ef
	cm = 45
	cn = c + 176
	as = eb - cl
	co = hf
	cp = ck
	au = bd - g4
	av = ef
	U = cl
	V = g4
	goto aS
eI:
	eb = 0
	cj = be
	goto t
eJ:
	lM = *(*int32)(unsafe.Add(a, uint32(s)+24))
	eb = lM
	cj = be
	goto t
eK:
	g9 = bf - g8
	goto eL
eM:
	ea = bf + g8
	goto eN
eO:
	lO = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ee = cj
	ck = bg
	cl = lO
	goto u
eP:
	hd = bh - hc
	goto eQ
eR:
	ed = bh + hc
	goto eS
eT:
	lR = *(*int32)(unsafe.Add(a, uint32(s)+32))
	hf = lR
	goto eU
eV:
	lS = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ef = lS
	goto eW
aT:
	hg = 1
	m.StepsLeft = b - 1
	lU = Fn8516(m, co, 45, hg, cn)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == hg {
		d = cm
		e = cn
		f = ah
		g = as
		h = c
		i = co
		j = cp
		k = au
		l = av
		n = U
		o = V
		q = Q
		p = 10
		goto a
	}
	y = lU
	goto aU
aV:
	cq = co
	goto aW
aX:
	if cq != 0 {
		goto eX
	}
	hh = cm
	eg = 213447717
eY:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 3
	cr = hh
	cs = c + 160
	eh = eg
	ei = eg + au
	goto aY
eX:
	lY = base.B2i32(uint32(au) < 213447717)
	if uint32(au) < 213447717 {
		hk = lY
		ak = ah
		aN = cq
		aw = cp
		bi = au
		goto a1
	}
	hh = 43
	eg = -213447717
	goto eY
aZ:
	hi = 1
	m.StepsLeft = b - 1
	l2 = Fn8516(m, ah, cr, hi, cs)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == hi {
		d = cr
		e = y
		f = ah
		g = as
		h = c
		i = cs
		j = eh
		k = ei
		l = av
		n = U
		o = V
		q = Q
		p = 11
		goto a
	}
	hj = l2
	goto a0
a2:
	if as < 0 {
		goto eZ
	}
	if uint32(as) < 86400 {
		ej = as
		ek = bi
		goto v
	}
	ej = as - 86400
	ek = bi + 1
v:
	el = base.B2i32(y&1 == 0)
	al = ej
	am = ek
	goto a3
eZ:
	ej = as + 86400
	ek = bi - 1
	goto v
a4:
	if el != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = 1
		ct = c + 144
		goto a5
	}
	hl = base.B2i32(0 <= y)
	if 0 <= y {
		hp = hl
		cx = aN
		cy = av
		goto bd
	}
	eO = hl
	eP = y
	eQ = ak
	eR = al
	eS = aN
	eT = aw
	eU = am
	eV = av
	eW = U
	eX = V
	fv = Q
	goto m
a6:
	hm = 1
	m.StepsLeft = b - 1
	l7 = Fn8516(m, y, 60, hm, ct)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == hm {
		d = ct
		e = y
		f = ak
		g = al
		h = c
		i = aN
		j = aw
		k = am
		l = av
		n = U
		o = V
		q = Q
		p = 12
		goto a
	}
	cu = l7
	goto a7
a8:
	if cu != 0 {
		eO = cu
		eP = y
		eQ = ak
		eR = al
		eS = aN
		eT = aw
		eU = am
		eV = av
		eW = U
		eX = V
		fv = Q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 2000000001
	ma = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = 1
	cv = c + 128
	aO = ma
	goto a9
ba:
	hn = 1
	m.StepsLeft = b - 1
	mc = Fn8516(m, y, aO, hn, cv)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == hn {
		d = bj
		e = y
		f = ak
		g = al
		h = c
		i = cv
		j = aw
		k = am
		l = aO
		n = U
		o = V
		q = Q
		p = 13
		goto a
	}
	cw = mc
	goto bb
bc:
	ho = base.B2i32(cw == 0)
	if cw == 0 {
		eZ = bj
		v = y
		H = ak
		ae = al
		I = r
		t = c
		ay = ho
		J = aw
		F = am
		az = aO
		K = U
		L = V
		N = Q
		goto o
	}
	cQ = bj
	bM = y
	cR = ak
	cS = al
	cT = r
	aT = c
	cU = ho
	bN = 45
	cV = am
	cW = aO
	cX = U
	cY = V
	dp = Q
	goto n
be:
	mg = base.B2i32(uint32(y) < 2000000000)
	if uint32(y) < 2000000000 {
		eZ = mg
		v = y
		H = ak
		ae = al
		I = r
		t = c
		ay = cx
		J = aw
		F = am
		az = cy
		K = U
		L = V
		N = Q
		goto o
	}
	cQ = 1
	bM = y
	cR = ak
	cS = al
	cT = r
	aT = c
	cU = cx
	bN = 45
	cV = am
	cW = cy
	cX = U
	cY = V
	dp = Q
	goto n
bg:
	em = hq
	goto bh
bi:
	if em != 0 {
		goto w
	}
	if W&3 != 0 {
		goto w
	}
	mj = *(*int32)(unsafe.Add(a, uint32(W)))
	eo = mj & 31
e0:
	an = eo - 4
	bk = eo
	goto bj
w:
	en = base.I32_rotl(W, int32(31))
	if uint32(en) <= 5 {
		goto e1
	}
e2:
	eo = W&1 | 20
	goto e0
e1:
	hs = int32(1) << (uint(en) % 32) & 43
	if hs != 0 {
		bo = at
		aP = W
		eC = hs
		bp = en
		bY = aB
		goto l
	}
	goto e2
bk:
	switch an {
	case 0:
		bn = at
		cE = W
		cF = bk
		goto bv
	default:
		bo = at
		aP = W
		eC = an
		bp = bk
		bY = aB
		goto l
	case 6, 11:
		aQ = at
		bq = W
		br = an
		hQ = bk
		bZ = aB
		goto bI
	case 17:
	}
	ht = W >> 1
	cz = base.B2i32(ht == -1073741824)
	aI = 0 - ht
	goto bl
bm:
	if cz != 0 {
		bl = at
		eq = cz
		goto bq
	}
	hu = 1
	cA = aI<<(uint(hu)%32) | hu
	goto bn
bo:
	m.StepsLeft = b - 1
	mn = Fn279(m, at, cA)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		d = at
		e = cA
		f = an
		g = aI
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = aB
		p = 14
		goto a
	}
	ep = mn
	goto bp
br:
	er = 0
	mr = m.G1
	if mr == 2 {
		goto e3
	}
	bm = aI
	hv = er
	hw = er
e4:
	mz = m.G1
	if mz == 2 {
		goto e5
	}
	hx = er
e6:
	mG = m.G1
	if mG == 0 {
		goto e7
	}
	cB = hv
	cC = hw
e8:
	mI = m.G1
	hz = 0
	if base.B2i32(mI == hz)|base.B2i32(hx == hz) != 0 {
		goto e9
	}
	aJ = cB
fa:
	mL = m.G1
	if mL == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mW = m.G1
	if mW == 1 {
		d = bl
		e = eq
		f = an
		g = aI
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = aB
		p = 15
		goto a
	}
	cD = hD
	goto bs
e3:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 12
	mv = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(mv)))
	mw = *(*int32)(unsafe.Add(a, uint32(es)))
	mx = *(*int32)(unsafe.Add(a, uint32(es)+4))
	my = *(*int32)(unsafe.Add(a, uint32(es)+8))
	bm = mw
	hv = mx
	hw = my
	goto e4
fc:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = 0
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bm
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = cC
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 12
	hD = 0
	goto x
e5:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	hx = mF
	goto e6
e7:
	hy = bm >> 31
	mH = *(*int32)(unsafe.Add(a, _consts[2]))
	cB = mH
	cC = hy ^ bm - hy
	goto e8
e9:
	et = 1
	m.StepsLeft = b - 1
	mJ = Fn3147(m, cB, et, et)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == et {
		goto fc
	}
	aJ = mJ
	goto fa
fb:
	eu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eu&16384 != 0 {
		goto fd
	}
	mM = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = cC
	hB = eu
	hC = 1
fe:
	*(*int32)(unsafe.Add(a, uint32(aJ+12))) = hC
	if bm < 0 {
		goto ff
	}
fg:
	hD = aJ
	goto x
fd:
	hA = eu&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	hB = hA
	hC = cC
	goto fe
ff:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hB & -8193
	goto fg
bt:
	m.StepsLeft = b - 1
	mY = Fn279(m, bl, cD)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		d = bl
		e = cD
		f = an
		g = aI
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = aB
		p = 16
		goto a
	}
	ew = mY
	goto bu
bw:
	rw = *(*float64)(unsafe.Add(a, uint32(cE+12)))
	bX = base.F64_neg(rw)
	goto bx
by:
	cG = 0
	m3 = m.G1
	if m3 == 2 {
		goto fh
	}
	ft = bX
	hE = cG
	hF = cG
	hG = cG
fi:
	nb = m.G1
	if nb == 2 {
		goto fj
	}
	ex = cG
fk:
	ni = m.G1
	if ni == 0 {
		goto fl
	}
	cI = hE
	cJ = hF
	ez = hG
fm:
	nl = m.G1
	hI = 0
	if base.B2i32(nl == hI)|base.B2i32(ex == hI) != 0 {
		goto fn
	}
	ax = cI
fo:
	no = m.G1
	if no == 0 {
		goto fp
	}
	eA = cJ
fq:
	np = m.G1
	if np == 0 {
		goto fr
	}
fs:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(ex == 1) != 0 {
		goto ft
	}
c:
	nt = m.G1
	if nt == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	nD = m.G1
	if nD == 1 {
		d = bn
		e = cE
		f = an
		g = cF
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bX
		p = 17
		goto a
	}
	cL = hN
	goto bz
fh:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 20
	m7 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(m7)))
	rx = *(*float64)(unsafe.Add(a, uint32(cH)))
	m8 = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	m9 = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	na = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	ft = rx
	hE = na
	hF = m8
	hG = m9
	goto fi
z:
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = hM
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 4
	nz = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*float64)(unsafe.Add(a, uint32(cK))) = ft
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = hK
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = hL
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = ez
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 20
	hN = 0
	goto y
fj:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ex = nh
	goto fk
fl:
	nj = m.G0
	ey = nj - 16
	m.G0 = ey
	hH = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = hH
	nk = *(*int32)(unsafe.Add(a, _consts[4]))
	cI = hH
	cJ = nk
	ez = ey
	goto fm
fn:
	m.StepsLeft = b - 1
	nm = Fn4356(m, cI, cJ, 4, 20)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		hK = cI
		hL = cJ
		hM = 0
		goto z
	}
	ax = nm
	goto fo
fp:
	*(*float64)(unsafe.Add(a, uint32(ax+12))) = ft
	eA = base.B2i32(ax == 0)
	goto fq
fr:
	if eA != 0 {
		goto c
	}
	if ax&3 != 0 {
		goto c
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if nq&8 != 0 {
		goto c
	}
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn8322(m, ax)
	a = m.M
	b = m.StepsLeft
	hJ = 1
	ns = m.G1
	if ns == hJ {
		hK = ax
		hL = eA
		hM = hJ
		goto z
	}
	goto c
fu:
	m.G0 = ez + 16
	hN = ax
	goto y
bA:
	m.StepsLeft = b - 1
	nF = Fn279(m, bn, cL)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		d = bn
		e = cL
		f = an
		g = cF
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bX
		p = 18
		goto a
	}
	eB = nF
	goto bB
bC:
	nJ = *(*int32)(unsafe.Add(a, _consts[5]))
	cM = nJ
	goto bD
bE:
	m.StepsLeft = b - 1
	nL = Fn5966(m, aP, cM)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		d = bo
		e = aP
		f = cM
		g = bp
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bY
		p = 19
		goto a
	}
	cN = nL
	goto bF
bG:
	hO = base.B2i32(cN == 0)
	if cN == 0 {
		hT = bo
		eF = aP
		eG = hO
		eH = bp
		eI = X
		eJ = Y
		eK = Z
		eL = aa
		eM = ab
		eN = ac
		fu = bY
		goto bZ
	}
	hP = hO
	goto bH
bJ:
	nP = *(*int32)(unsafe.Add(a, _consts[6]))
	bs = nP
	goto bK
bL:
	hR = nQ
	goto bM
bN:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(r == 20) != 0 {
		goto fv
	}
	eD = bs
fw:
	nU = m.G1
	if nU == 0 {
		goto fx
	}
fy:
	bt = eD
	goto bO
fv:
	m.StepsLeft = b - 1
	nS = Fn7829(m, 16935230, 2)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		d = aQ
		e = bq
		f = br
		g = bs
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bZ
		p = 20
		goto a
	}
	eD = nS
	goto fw
fx:
	*(*int32)(unsafe.Add(a, _consts[6])) = eD
	goto fy
bP:
	hS = 0
	m.StepsLeft = b - 1
	nW = Fn8516(m, bq, bt, hS, hS)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		d = aQ
		e = bq
		f = br
		g = bt
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bZ
		p = 21
		goto a
	}
	cO = nW
	goto bQ
bR:
	m.StepsLeft = b - 1
	nZ = Fn279(m, aQ, cO)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		d = aQ
		e = cO
		f = br
		g = bt
		h = c
		i = X
		j = Y
		k = Z
		l = aa
		n = ab
		o = ac
		q = bZ
		p = 22
		goto a
	}
	eE = nZ
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn3914(m, aR, 16870111)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		d = aR
		e = bu
		f = bv
		g = bw
		h = c
		i = bx
		j = by
		k = bz
		l = bA
		n = bB
		o = bC
		q = b0
		p = 23
		goto a
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	m.StepsLeft = b - 1
	Fn3914(m, aS, 16870111)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		d = bD
		e = aS
		f = bE
		g = bF
		h = c
		i = bG
		j = bH
		k = bI
		l = bJ
		n = bK
		o = bL
		q = b1
		p = 24
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	n9 = *(*int32)(unsafe.Add(a, _consts[7]))
	cP = n9
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn3887(m, cP, 16906263, 0)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		d = cP
		e = eF
		f = eG
		g = eH
		h = c
		i = eI
		j = eJ
		k = eK
		l = eL
		n = eM
		o = eN
		q = fu
		p = 25
		goto a
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	hU = -1
	hV = 43
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(aT)+112)) = 2000000001
	cZ = aT + 112
	eY = cQ + cS
	goto b8
b9:
	hW = 1
	m.StepsLeft = b - 1
	og = Fn8516(m, bM, bN, hW, cZ)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == hW {
		d = cZ
		e = bM
		f = cR
		g = eY
		h = aT
		i = cU
		j = bN
		k = cV
		l = cW
		n = cX
		o = cY
		q = dp
		p = 26
		goto a
	}
	hX = og
	goto ca
cb:
	e0 = eZ
	goto cc
cd:
	if e0 != 0 {
		goto A
	}
	if H&3 != 0 {
		goto A
	}
	ok = *(*int32)(unsafe.Add(a, uint32(H)))
	h0 = ok & 31
fz:
	h1 = h0 - 10
	switch h1 {
	case 0:
		c3 = h1
		bP = ay
		bQ = az
		goto g
	default:
	case 5:
		goto fA
	case 11:
		goto fB
	}
fC:
	h4 = 1
	*(*int32)(unsafe.Add(a, uint32(t)+96)) = h4
	om = *(*int32)(unsafe.Add(a, _consts[8]))
	c0 = h4
	c1 = t + 96
	bO = om
	goto ce
fA:
	h3 = 1
	ol = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if ol != 1 {
		c3 = h3
		bP = ay
		bQ = az
		goto g
	}
	aA = h3
	O = ay
	P = az
	goto f
fB:
	h2 = 1
	if 2 <= uint32(H) {
		c3 = h2
		bP = ay
		bQ = az
		goto g
	}
	aA = h2
	O = ay
	P = az
	goto f
A:
	hY = base.I32_rotl(H, int32(31))
	if int32(1)<<(uint(hY)%32)&43 != 0 {
		goto fD
	}
	hZ = 0
fE:
	if hZ != 0 {
		goto fC
	}
	h0 = H&1 | 20
	goto fz
fD:
	hZ = base.B2i32(uint32(hY) <= 5)
	goto fE
cf:
	h5 = 1
	m.StepsLeft = b - 1
	oo = Fn8516(m, H, bO, h5, c1)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == h5 {
		d = c0
		e = v
		f = H
		g = ae
		h = t
		i = c1
		j = J
		k = F
		l = bO
		n = K
		o = L
		q = N
		p = 27
		goto a
	}
	c2 = oo
	goto cg
ch:
	h6 = oq
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = 426895435
	c4 = t + 80
	goto ck
cl:
	h7 = 1
	m.StepsLeft = b - 1
	ot = Fn8516(m, H, 42, h7, c4)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == h7 {
		d = c4
		e = v
		f = H
		g = ae
		h = t
		i = bP
		j = J
		k = F
		l = bQ
		n = K
		o = L
		q = N
		p = 28
		goto a
	}
	h8 = ot
	goto cm
cn:
	c5 = H
	goto co
cp:
	if c5 != 0 {
		aU = aA
		ij = c5
		goto cx
	}
	h9 = 1
	c6 = F<<(uint(h9)%32) | h9
	goto cq
cr:
	ia = 0
	oy = m.G1
	if oy == 2 {
		goto fF
	}
	c7 = c6
	e2 = 3
	ib = ia
fG:
	oG = m.G1
	if oG == 2 {
		goto fH
	}
	ic = ia
fI:
	oN = m.G1
	if oN == 0 {
		goto fJ
	}
	e3 = ib
fK:
	oP = m.G1
	id = 0
	if base.B2i32(oP == id)|base.B2i32(ic == id) != 0 {
		goto fL
	}
	ie = c7
fM:
	oS = m.G1
	if oS == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o2 = m.G1
	if o2 == 1 {
		d = aA
		e = v
		f = c6
		g = ae
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 29
		goto a
	}
	e5 = ig
	goto cs
fF:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 12
	oC = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(e1)))
	oE = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	c7 = oD
	e2 = oE
	ib = oF
	goto fG
fO:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = 0
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = c7
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = e3
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 12
	ig = 0
	goto B
fH:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 4
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	ic = oM
	goto fI
fJ:
	oO = *(*int32)(unsafe.Add(a, _consts[9]))
	e3 = oO
	goto fK
fL:
	m.StepsLeft = b - 1
	oQ = Fn6761(m, e3, c7, e2)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		goto fO
	}
	ie = oQ
	goto fM
fN:
	ig = ie
	goto B
ct:
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = e5
	c8 = t - -64
	goto cu
cv:
	ih = 1
	m.StepsLeft = b - 1
	o5 = Fn8516(m, aA, 43, ih, c8)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == ih {
		d = aA
		e = v
		f = c8
		g = ae
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 30
		goto a
	}
	ii = o5
	goto cw
cy:
	c9 = ij
	goto cz
cA:
	if c9 != 0 {
		af = aU
		it = c9
		goto cI
	}
	ik = 1
	da = ae<<(uint(ik)%32) | ik
	goto cB
cC:
	il = 0
	pa = m.G1
	if pa == 2 {
		goto fP
	}
	db = da
	e7 = 172801
	im = il
fQ:
	pi = m.G1
	if pi == 2 {
		goto fR
	}
	in = il
fS:
	pp = m.G1
	if pp == 0 {
		goto fT
	}
	e8 = im
fU:
	pr = m.G1
	io = 0
	if base.B2i32(pr == io)|base.B2i32(in == io) != 0 {
		goto fV
	}
	ip = db
fW:
	pu = m.G1
	if pu == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	pE = m.G1
	if pE == 1 {
		d = aU
		e = v
		f = da
		g = ae
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 31
		goto a
	}
	fa = iq
	goto cD
fP:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 12
	pe = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(pe)))
	pf = *(*int32)(unsafe.Add(a, uint32(e6)))
	pg = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	db = pf
	e7 = pg
	im = ph
	goto fQ
fY:
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = 0
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 4
	pA = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = db
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = e8
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 12
	iq = 0
	goto C
fR:
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl - 4
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	in = po
	goto fS
fT:
	pq = *(*int32)(unsafe.Add(a, _consts[9]))
	e8 = pq
	goto fU
fV:
	m.StepsLeft = b - 1
	ps = Fn6761(m, e8, db, e7)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		goto fY
	}
	ip = ps
	goto fW
fX:
	iq = ip
	goto C
cE:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = fa
	dc = t + 48
	goto cF
cG:
	ir = 1
	m.StepsLeft = b - 1
	pH = Fn8516(m, aU, 43, ir, dc)
	a = m.M
	b = m.StepsLeft
	pI = m.G1
	if pI == ir {
		d = aU
		e = v
		f = dc
		g = ae
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 32
		goto a
	}
	is = pH
	goto cH
cJ:
	fb = it
	goto cK
cL:
	if fb != 0 {
		goto D
	}
	if v&3 != 0 {
		goto D
	}
	pL = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = pL & 31
fZ:
	iw = aK - 10
	switch iw {
	case 0:
		df = iw
		aV = aK
		goto i
	default:
	case 5:
		goto f0
	case 11:
		goto f1
	}
f2:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 1
	pM = *(*int32)(unsafe.Add(a, _consts[8]))
	dd = t + 32
	bR = pM
	goto cM
f0:
	iy = *(*int32)(unsafe.Add(a, uint32(v+12)))
	iz = base.B2i32(iy != 1)
	if iy != 1 {
		df = iz
		aV = aK
		goto i
	}
	ao = af
	dl = v
	dm = iz
	dn = aK
	goto h
f1:
	ix = base.B2i32(2 <= uint32(v))
	if 2 <= uint32(v) {
		df = ix
		aV = aK
		goto i
	}
	ao = af
	dl = v
	dm = ix
	dn = aK
	goto h
D:
	iu = base.I32_rotl(v, int32(31))
	if int32(1)<<(uint(iu)%32)&43 != 0 {
		goto f3
	}
	iv = 0
f4:
	if iv != 0 {
		goto f2
	}
	aK = v&1 | 20
	goto fZ
f3:
	iv = base.B2i32(uint32(iu) <= 5)
	goto f4
cN:
	iA = 1
	m.StepsLeft = b - 1
	pO = Fn8516(m, v, bR, iA, dd)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == iA {
		d = af
		e = v
		f = dd
		g = bR
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 33
		goto a
	}
	de = pO
	goto cO
cP:
	iB = pQ
	goto cQ
cR:
	dg = df
	goto cS
cT:
	if dg != 0 {
		bT = v
		fh = dg
		goto cY
	}
	pT = *(*int32)(unsafe.Add(a, _consts[10]))
	bS = pT
	goto cU
cV:
	iC = 0
	pV = m.G1
	if pV == 2 {
		goto f5
	}
	dh = v
	fd = bS
	iD = iC
f6:
	p3 = m.G1
	if p3 == 2 {
		goto f7
	}
	iE = iC
f8:
	qa = m.G1
	if qa == 0 {
		goto f9
	}
	fe = iD
ga:
	qc = m.G1
	iF = 0
	if base.B2i32(qc == iF)|base.B2i32(iE == iF) != 0 {
		goto gb
	}
	iG = dh
gc:
	qf = m.G1
	if qf == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	qp = m.G1
	if qp == 1 {
		d = af
		e = v
		f = bS
		g = aV
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 34
		goto a
	}
	fg = iH
	goto cW
f5:
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY - 12
	pZ = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p0 = *(*int32)(unsafe.Add(a, uint32(fc)))
	p1 = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	dh = p0
	fd = p1
	iD = p2
	goto f6
ge:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = 0
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 4
	ql = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = dh
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(ff)+8)) = fe
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 12
	iH = 0
	goto E
f7:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 4
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	iE = p9
	goto f8
f9:
	qb = *(*int32)(unsafe.Add(a, _consts[9]))
	fe = qb
	goto ga
gb:
	m.StepsLeft = b - 1
	qd = Fn6761(m, fe, dh, fd)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		goto ge
	}
	iG = qd
	goto gc
gd:
	iH = iG
	goto E
cZ:
	qs = *(*int32)(unsafe.Add(a, _consts[11]))
	bU = qs
	goto c0
c1:
	iI = qt
	goto c2
c3:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(I == 35) != 0 {
		goto gf
	}
	fi = bU
gg:
	qx = m.G1
	if qx == 0 {
		goto gh
	}
gi:
	di = fi
	goto c4
gf:
	m.StepsLeft = b - 1
	qv = Fn7829(m, 16834651, 3)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		d = af
		e = bT
		f = fh
		g = bU
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 35
		goto a
	}
	fi = qv
	goto gg
gh:
	*(*int32)(unsafe.Add(a, _consts[11])) = fi
	goto gi
c5:
	qz = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = qz
	dj = t + 16
	goto c6
c7:
	iJ = 1
	m.StepsLeft = b - 1
	qB = Fn8516(m, bT, di, iJ, dj)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == iJ {
		d = af
		e = bT
		f = dj
		g = di
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 36
		goto a
	}
	iK = qB
	goto c8
c9:
	*(*int32)(unsafe.Add(a, uint32(t))) = dk
	goto da
db:
	iL = 1
	m.StepsLeft = b - 1
	qF = Fn8516(m, af, 43, iL, t)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == iL {
		d = af
		e = dk
		f = fj
		g = fk
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 37
		goto a
	}
	iM = qF
	goto dc
dd:
	if ao == 0 {
		goto F
	}
	if ao&3 != 0 {
		goto F
	}
	qI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if qI&31 == 15 {
		aW = ao
		aX = t
		goto b
	}
F:
	goto de
df:
	iN = 0
	qK = m.G1
	if qK == 2 {
		goto gj
	}
	do = ao
	fm = 3
	iO = iN
gk:
	qS = m.G1
	if qS == 2 {
		goto gl
	}
	iP = iN
gm:
	qZ = m.G1
	if qZ == 0 {
		goto gn
	}
	fn = iO
gp:
	q1 = m.G1
	iQ = 0
	if base.B2i32(q1 == iQ)|base.B2i32(iP == iQ) != 0 {
		goto gq
	}
	iR = do
gr:
	q4 = m.G1
	if q4 == 0 {
		goto gs
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	re = m.G1
	if re == 1 {
		d = ao
		e = dl
		f = dm
		g = dn
		h = t
		i = O
		j = J
		k = F
		l = P
		n = K
		o = L
		q = N
		p = 38
		goto a
	}
	iT = iS
	goto dg
gj:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 12
	qO = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = *(*int32)(unsafe.Add(a, uint32(fl)))
	qQ = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	do = qP
	fm = qQ
	iO = qR
	goto gk
gt:
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = 0
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 4
	ra = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = do
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(fo)+8)) = fn
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd + 12
	iS = 0
	goto G
gl:
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV - 4
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	iP = qY
	goto gm
gn:
	q0 = *(*int32)(unsafe.Add(a, _consts[9]))
	fn = q0
	goto gp
gq:
	m.StepsLeft = b - 1
	q2 = Fn6761(m, fn, do, fm)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		goto gt
	}
	iR = q2
	goto gr
gs:
	iS = iR
	goto G
dh:
	m.G0 = aX + 208
	m.StepsLeft = b
	return aW
}
func Fn1858(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, hK, hL, hM, hN, hO, S, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, f, ac, fq, fr, fs, ft, aB int32
	var bm, aC, bn, fu, bo, fv, fw, aD, aE, aF, aG, h7, h8, h9, ia, ib int32
	var ic, id, aH, ie, fx, bQ, ig, cB, fy, ih, ii, cC, b3, aX, I, b4 int32
	var bb, bR, ij, fz, ik, il, cD, im, in, io, cE, b5, ip, iq, fA, ir int32
	var b6, is, it, af, iu, iv, iw, cF, cG, ix, iy, iz, fB, b7, cH, iA int32
	var ea, fC, fD, fE, ak, fF, fG, cI, cJ, bp, bc, bd, be, aY, iB, cK int32
	var cL, iC, iD, iE, bq, iF, fH, eb, fI, fJ, cM, fK, fL, fM, ec, b8 int32
	var b9, ad, iG, iH, aP, iI, iJ, iK, cN, iL, fN, fO, fP, ed, cO, iM int32
	var fQ, fR, fS, aZ, fT, ee, bf, bg, bh, iN, cP, iO, iP, fU, fV, fW int32
	var ef, fX, iQ, cQ, eg, iR, iS, eh, ei, iT, fY, fZ, iU, iV, aQ, iW int32
	var f0, ej, iX, f1, cR, f2, cS, f3, ek, el, em, en, f4, iY, eo, ep int32
	var f5, eq, er, iZ, bS, es, cT, cU, cV, cW, cX, cY, i0, f6, f7, ca int32
	var cZ, cb, cc, cd, ce, c0, cf, cg, i1, f8, d, h, c1, ch, br, c int32
	var i, J, al, K, U, e, ci, R, j, O, Q, L, N, i2, c2, i3 int32
	var i4, i5, c3, i6, et, f9, i7, c4, eu, H, i8, ga, gb, cj, c5, bs int32
	var i9, ja, bT, jb, jc, jd, ck, je, ev, c6, jf, gc, c7, jg, gd, jh int32
	var ji, c8, cl, cm, jj, jk, jl, c9, jm, ge, da, cn, aR, jn, db, jo int32
	var jp, jq, bU, jr, gf, gg, ew, ex, aS, js, gh, aT, gi, jt, ju, jv int32
	var jw, jx, gj, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, gk int32
	var jK, jL, aK, ey, dc, G, jM, jN, jO, g, jP, gl, gm, gn, jQ, dd int32
	var de, jR, jS, jT, df, jU, jV, jW, jX, dg, bt, aU, jY, jZ, j0, co int32
	var j1, j2, j3, j4, V, j5, j6, j7, j8, dh, bV, W, j9, ka, kb, di int32
	var kc, kd, gp, gq, ke, dj, ez, kf, gr, gs, aa, gt, aI, gu, a0, P int32
	var a1, am, kg, gv, eA, dk, gw, eB, eC, eD, dl, gx, dm, dn, eE, do int32
	var kh, ki, dp, cp, kj, kk, kl, aL, km, kn, dq, ko, kp, dr, kq, kr int32
	var ks, ds, kt, dt, ku, kv, kw, cq, kx, gy, du, bW, ky, kz, dv, kA int32
	var kB, kC, gz, kD, eF, kE, bX, kF, eG, dw, gA, eH, eI, eJ, dx, gB int32
	var dy, dz, kG, bY, dA, bu, kH, kI, dB, kJ, kK, kL, eK, kM, kN, kO int32
	var kP, kQ, gC, gD, gE, dC, kR, kS, cr, kT, kU, kV, gF, gG, eL, eM int32
	var eN, eO, kW, gH, bZ, gI, eP, eQ, eR, kX, kY, dD, kZ, dE, k0, gJ int32
	var dF, k1, eS, b0, gK, gL, gM, gN, eT, gO, gP, gQ, eU, gR, gS, k2 int32
	var cs, gT, eV, gU, gV, gW, gX, k3, gY, gZ, g0, bv, bw, dG, bi, bx int32
	var by, k4, g1, dH, ct, k5, k6, dI, k7, k8, k9, g2, la, g3, lb, eW int32
	var dJ, g4, eX, dK, cu, lc, ld, le, eY, lf, eZ, e0, dL, e1, e2, e3 int32
	var e4, e5, lg, g5, a2, bz, a3, a4, a5, a6, a7, a8, lh, li, dM, lj int32
	var lk, dN, ll, lm, ln, e6, lo, lp, lq, lr, ls, g6, g7, g8, e7, lt int32
	var lu, dO, lv, lw, bA, dP, bB, dQ, bC, bD, bE, bF, bG, bH, bI, lx int32
	var g9, dR, b1, ly, lz, dS, lA, lB, lC, ha, lD, hb, lE, lF, dT, lG int32
	var lH, dU, lI, lJ, lK, e8, lL, lM, lN, lO, lP, hc, hd, he, e9, lQ int32
	var lR, dV, lS, lT, X, aN, ag, an, aM, Y, ao, ap, aq, ar, as, ae int32
	var ah, at, ab, au, av, aw, ax, lU, dW, lV, lW, hf, fa, lX, lY, fb int32
	var lZ, dX, l2, l3, dY, b2, l4, l5, dZ, l6, l7, l8, fc, l9, ma, hg int32
	var mb, mc, hh, hi, hj, hk, fd, md, me, d0, mf, mg, hl, hm, hn, mh int32
	var mi, fe, cv, mj, ho, mk, ml, d1, d2, mm, mn, mo, ff, mp, hp, hq int32
	var mq, hr, fg, fh, fi, mr, ms, mt, cw, mu, hs, ht, hu, hv, d3, mv int32
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, mw, mx, my, mz, mA, mB, T, mC, mD, mE int32
	var hw, mF, mG, hx, bJ, hy, d4, mH, cx, hz, d5, bK, mI, bL, mJ, mK int64
	var hA, hB, d6, fj, mL, hC, mM, mN, hD, fk, fl, aV, aO, hE, d7, d8 int64
	var cy, cz, ai, aj, hF, bj, ay, mO, bk, hG, fm, bl, aJ, mP, aW, fn int64
	var mQ, hH, hI, cA, d9, hJ, bM, bN, fo, fp, a9, ba, bO, bP, az, aA int64
	var E, F int64
	_, _, _, _, _, _, _, _ = kN, kP, lp, lr, lM, lO, ma, mb
	Z = 0
	hw = 0
	hK = m.G1
	if hK == 2 {
		goto w
	}
	f = l0
	ac = l1
	fq = Z
	fr = Z
	fs = Z
	ft = Z
	aB = Z
	bm = Z
	aC = Z
	bn = Z
	fu = Z
	bo = Z
	fv = Z
	fw = Z
	aD = Z
	aE = Z
	aF = Z
	aG = Z
	hx = hw
	bJ = hw
x:
	h7 = m.G1
	if h7 == 2 {
		goto y
	}
	aH = Z
z:
	ie = m.G1
	if ie == 0 {
		goto A
	}
	cC = fq
	b3 = fr
	aX = fs
	I = ft
	b4 = fu
	bb = fv
	bR = fw
	d4 = hx
B:
	ij = m.G1
	fz = 0
	if base.B2i32(ij == fz)|base.B2i32(aH == fz) != 0 {
		goto C
	}
	cD = cC
D:
	im = m.G1
	if im == 0 {
		goto E
	}
	cE = cD
	b5 = b3
	cx = d4
F:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aH == 1) != 0 {
		goto G
	}
	b6 = cE
H:
	is = m.G1
	if is == 0 {
		goto I
	}
	af = b4
J:
	iu = m.G1
	if iu == 0 {
		goto K
	}
	cF = b6
	cG = b5
L:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(aH == 2) != 0 {
		goto M
	}
	fB = cF
N:
	b7 = fB
	cH = cG
o:
	iA = m.G1
	if iA == 0 {
		goto O
	}
	fE = cH
	ak = bm
	fF = bn
	fG = bR
P:
	cI = b7
	cJ = fE
	bp = aX
	bc = fF
	bd = bo
	be = bb
	aY = fG
	d5 = cx
	bK = bJ
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = m.G1
	if iB == 0 {
		goto Q
	}
	cK = cI
	cL = cJ
	bL = d5
R:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(aH == 3) != 0 {
		goto S
	}
	bq = cK
T:
	iF = m.G1
	if iF == 0 {
		goto U
	}
	b8 = bq
	b9 = cL
	ad = bp
	aV = bL
	aO = bK
V:
	iG = m.G1
	if iG == 0 {
		goto W
	}
	aP = bd
X:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(aH == 4) != 0 {
		goto Y
	}
	cN = b8
Z:
	iL = m.G1
	if iL == 0 {
		goto aa
	}
	fP = cN
ab:
	ed = fP
	cO = aP
p:
	iM = m.G1
	if iM == 0 {
		goto ac
	}
	fR = ed
	fS = cO
	aZ = be
ad:
	fT = fR
	ee = b9
	bf = bc
	bg = fS
	bh = aY
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = m.G1
	if iN != 0 {
		goto af
	}
	cP = bf & 1
ag:
	iO = m.G1
	if iO == 0 {
		goto ah
	}
	cQ = cP
	eg = ee
ai:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(aH == 5) != 0 {
		goto aj
	}
ak:
	eh = cQ
	ei = eg
al:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(aH == 6) != 0 {
		goto am
	}
	aQ = eh
an:
	iW = m.G1
	if iW == 0 {
		goto ao
	}
	ek = aQ
	el = ei
	em = bf
	en = bg
	f4 = bh
ap:
	iY = m.G1
	if iY == 0 {
		goto aq
	}
	eo = ek
	ep = el
	f5 = em
	eq = en
	er = f4
ar:
	iZ = m.G1
	if iZ == 0 {
		goto as
	}
	bS = eo
	es = ep
	cT = ad
	cU = ak
	cV = f5
	cW = eq
	cX = aZ
	cY = er
	d7 = aV
	d8 = aO
q:
	i0 = m.G1
	if i0 == 0 {
		goto at
	}
	f7 = es
au:
	ca = bS
	cZ = f7
	cb = cT
	cc = cU
	cd = cV
	ce = af
	c0 = cW
	cf = cX
	cg = cY
	cy = d7
	cz = d8
h:
	i1 = m.G1
	if i1 == 0 {
		goto av
	}
	d = f
	h = ac
	c1 = ca
	ch = cZ
	br = cb
	c = I
	i = aH
	J = aB
	al = cc
	K = aC
	U = cd
	e = ce
	ci = c0
	R = cf
	j = cg
	O = aD
	Q = aE
	L = aF
	N = aG
	ai = cy
	aj = cz
i:
	i2 = m.G1
	if i2 != 0 {
		goto aw
	}
	c2 = c + 20
ax:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(i == 7) != 0 {
		goto ay
	}
	c3 = c2
az:
	i6 = m.G1
	if i6 == 0 {
		goto aA
	}
	c4 = c3
	eu = ch
	H = ci
aB:
	i8 = m.G1
	if i8 == 0 {
		goto aC
	}
	cj = c4
	c5 = eu
	bs = br
aD:
	i9 = m.G1
	if i9 == 0 {
		goto aE
	}
	bT = c5
aF:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(i == 8) != 0 {
		goto aG
	}
	ck = cj
aH:
	je = m.G1
	if je == 0 {
		goto aI
	}
	ev = ck
	c6 = bT
r:
	jf = m.G1
	if jf == 0 {
		goto aJ
	}
	c8 = ev
	cl = c6
	cm = bs
aK:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(i == 9) != 0 {
		goto aL
	}
	c9 = c8
aM:
	jm = m.G1
	if c9 != 0 {
		goto aN
	}
	ge = 1
aO:
	if ge == 0 {
		X = d
		aN = h
		ag = c9
		an = cl
		aM = cm
		Y = c
		ao = i
		ap = J
		aq = al
		ar = K
		as = U
		ae = e
		ah = H
		at = R
		ab = j
		au = O
		av = Q
		aw = L
		ax = N
		az = ai
		aA = aj
		goto c
	}
	da = c9
	cn = cl
	aR = cm
j:
	jn = m.G1
	if jn != 0 {
		goto aP
	}
	db = base.B2i32(e != 0)
aQ:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(i == 10) != 0 {
		goto aR
	}
	bU = db
aS:
	jr = m.G1
	if jr == 0 {
		goto aT
	}
	ey = bU
	dc = cn
	G = al
	bj = ai
	ay = aj
aU:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(i == 11) != 0 {
		goto aV
	}
	g = aR
aW:
	jP = m.G1
	if jP == 0 {
		goto aX
	}
	dd = ey
	de = dc
aY:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(i == 12) != 0 {
		goto aZ
	}
	df = dd
a0:
	jU = m.G1
	if jU == 0 {
		goto a1
	}
	dg = df
	bt = de
	aU = U
a2:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(i == 13) != 0 {
		goto a3
	}
	co = dg
a4:
	j1 = m.G1
	if j1 == 0 {
		goto a5
	}
	bk = bj
a6:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(i == 14) != 0 {
		goto a7
	}
	V = R
a8:
	j5 = m.G1
	if j5 == 0 {
		goto a9
	}
	dh = co
	bV = bt
	W = Q
ba:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(i == 15) != 0 {
		goto bb
	}
	di = dh
bc:
	kc = m.G1
	if kc == 0 {
		goto bd
	}
	dj = di
	ez = O
	fm = ay
be:
	kf = m.G1
	if kf == 0 {
		goto bf
	}
	gr = bV
	gs = aU
	aa = ez
bg:
	gt = dj
	aI = gr
	gu = J
	a0 = K
	P = gs
	a1 = L
	am = N
	bl = bk
	aJ = fm
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = m.G1
	if kg == 0 {
		goto bi
	}
	eE = gt
	do = gu
bj:
	kh = m.G1
	if kh == 0 {
		goto bk
	}
	dp = eE
	cp = do
bl:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(i == 16) != 0 {
		goto bm
	}
	aL = dp
bn:
	km = m.G1
	if km == 0 {
		goto bo
	}
	dq = cp
bp:
	ko = m.G1
	if ko == 0 {
		goto bq
	}
	dr = dq
br:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(i == 17) != 0 {
		goto bs
	}
	ds = dr
bt:
	kt = m.G1
	if kt == 0 {
		goto bu
	}
	dt = ds
	aW = bl
bv:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(i == 18) != 0 {
		goto bw
	}
	cq = dt
bx:
	kx = m.G1
	if kx == 0 {
		goto by
	}
	du = a0
	bW = a1
bz:
	ky = m.G1
	if ky == 0 {
		goto bA
	}
	dv = du
bB:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(i == 19) != 0 {
		goto bC
	}
	gz = dv
bD:
	kD = m.G1
	if kD == 0 {
		goto bE
	}
bF:
	eF = gz
bG:
	kE = m.G1
	if kE == 0 {
		goto bH
	}
	bY = cq
	dA = eF
	bu = bW
bI:
	kH = m.G1
	if kH == 0 {
		goto bJ
	}
	dB = dA
bK:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(i == 20) != 0 {
		goto bL
	}
	eK = am
bM:
	kM = m.G1
	if kM == 0 {
		goto bN
	}
	gD = dB
bO:
	gE = gD
	dC = eK
bP:
	kR = m.G1
	if kR == 0 {
		goto bQ
	}
	cr = gE
bR:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(i == 21) != 0 {
		goto bS
	}
bT:
	kV = m.G1
	if kV == 0 {
		goto bU
	}
	gG = bY
bV:
	eL = gG
	eM = cr
	eN = bu
	eO = dC
	fn = aW
s:
	kW = m.G1
	if kW == 0 {
		goto bW
	}
	gH = aL
	hH = aJ
bX:
	bZ = gH
	gI = eL
	eP = eM
	eQ = eN
	eR = eO
	hI = fn
	cA = hH
bY:
	kX = m.G1
	if kX == 0 {
		goto bZ
	}
	gV = aI
	gW = gI
	gX = P
	hJ = hI
b0:
	k3 = m.G1
	if k3 != 0 {
		goto b1
	}
	gY = base.B2i32(bZ == 0)
b2:
	gZ = bZ
	g0 = gV
	bv = gW
	bw = eP
	dG = gX
	bi = gY
	bx = eQ
	by = eR
	bM = hJ
	bN = cA
b3:
	k4 = m.G1
	if k4 == 0 {
		goto b4
	}
	dH = gZ
	ct = g0
b5:
	k5 = m.G1
	if k5 == 0 {
		goto b6
	}
	dI = dH
b7:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(i == 22) != 0 {
		goto b8
	}
	g2 = dI
b9:
	la = m.G1
	if la == 0 {
		goto ca
	}
cb:
	g3 = g2
cc:
	lb = m.G1
	if lb == 0 {
		goto cd
	}
	eX = g3
	dK = ct
	cu = dG
ce:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(i == 23) != 0 {
		goto cf
	}
	eY = eX
cg:
	lf = m.G1
	if lf == 0 {
		a2 = eY
		bz = dK
		a3 = bv
		a4 = bw
		a5 = cu
		a6 = bi
		a7 = bx
		a8 = by
		a9 = bM
		ba = bN
		goto d
	}
	eZ = eY
	e0 = dK
	dL = bv
	e1 = bw
	e2 = cu
	e3 = bi
	e4 = bx
	e5 = by
	fo = bM
	fp = bN
t:
	lg = m.G1
	if lg != 0 {
		goto ch
	}
	g5 = dL
ci:
	a2 = g5
	bz = e0
	a3 = dL
	a4 = e1
	a5 = e2
	a6 = e3
	a7 = e4
	a8 = e5
	a9 = fo
	ba = fp
d:
	lh = m.G1
	if lh == 0 {
		goto cj
	}
	dM = bz
ck:
	lj = m.G1
	if lj == 0 {
		goto cl
	}
	dN = dM
cm:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(i == 24) != 0 {
		goto cn
	}
	e6 = G
co:
	lo = m.G1
	if lo == 0 {
		goto cp
	}
	g7 = dN
cq:
	g8 = g7
	e7 = e6
cr:
	lt = m.G1
	if lt == 0 {
		goto cs
	}
	dO = g8
ct:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(i == 25) != 0 {
		goto cu
	}
cv:
	bA = a2
	dP = dO
	bB = a3
	dQ = e7
	bC = a4
	bD = a5
	bE = V
	bF = a6
	bG = W
	bH = a7
	bI = a8
	bO = a9
	bP = ba
k:
	lx = m.G1
	if lx == 0 {
		goto cw
	}
	dR = dP
	b1 = dQ
cx:
	ly = m.G1
	if ly == 0 {
		goto cy
	}
	dS = dR
cz:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(i == 26) != 0 {
		goto cA
	}
	ha = dS
cB:
	lD = m.G1
	if lD == 0 {
		goto cC
	}
cD:
	hb = ha
cE:
	lE = m.G1
	if lE == 0 {
		goto cF
	}
	dT = hb
cG:
	lG = m.G1
	if lG == 0 {
		goto cH
	}
	dU = dT
cI:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(i == 27) != 0 {
		goto cJ
	}
	e8 = b1
cK:
	lL = m.G1
	if lL == 0 {
		goto cL
	}
	hd = dU
cM:
	he = hd
	e9 = e8
cN:
	lQ = m.G1
	if lQ == 0 {
		goto cO
	}
	dV = he
cP:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(i == 28) != 0 {
		goto cQ
	}
cR:
	X = d
	aN = h
	ag = bA
	an = dV
	aM = g
	Y = c
	ao = i
	ap = bB
	aq = e9
	ar = bC
	as = bD
	ae = e
	ah = H
	at = bE
	ab = j
	au = bF
	av = bG
	aw = bH
	ax = bI
	az = bO
	aA = bP
c:
	lU = m.G1
	if lU != 0 {
		goto cS
	}
	dW = base.B2i32(aN == 0)
cT:
	lV = m.G1
	if lV == 0 {
		goto cU
	}
	fa = dW
cV:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(ao == 29) != 0 {
		goto cW
	}
cX:
	fb = fa
u:
	lZ = m.G1
	if lZ != 0 {
		goto cY
	}
	dX = base.B2i32(ae == 0)
cZ:
	l2 = m.G1
	if l2 == 0 {
		goto c0
	}
	dY = dX
	b2 = aM
c1:
	l4 = m.G1
	if l4 == 0 {
		goto c2
	}
	dZ = dY
c3:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(ao == 30) != 0 {
		goto c4
	}
	fc = dZ
c5:
	l9 = m.G1
	if l9 == 0 {
		goto c6
	}
	hi = fc
	hj = an
c7:
	hk = hi
	fd = hj
c8:
	md = m.G1
	if md == 0 {
		goto c9
	}
	d0 = hk
da:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(ao == 31) != 0 {
		goto db
	}
dc:
	hl = d0
	hm = fd
	hn = b2
dd:
	mh = m.G1
	if mh == 0 {
		goto de
	}
	fe = hl
	cv = hn
df:
	mj = m.G1
	if mj == 0 {
		goto dg
	}
	d1 = fe
	d2 = hm
dh:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(ao == 32) != 0 {
		goto di
	}
	ff = d1
dj:
	mp = m.G1
	if mp == 0 {
		goto dk
	}
	fg = ff
	fh = cv
	fi = ab
dl:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(ao == 33) != 0 {
		goto dm
	}
	cw = fh
dn:
	mu = m.G1
	if mu == 0 {
		goto do
	}
	hv = cw
dp:
	d3 = hv
l:
	mv = m.G1
	if mv == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 88
	hO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(S)))
	hQ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(S)+16))
	hT = *(*int32)(unsafe.Add(a, uint32(S)+20))
	hU = *(*int32)(unsafe.Add(a, uint32(S)+24))
	hV = *(*int32)(unsafe.Add(a, uint32(S)+28))
	hW = *(*int32)(unsafe.Add(a, uint32(S)+32))
	mF = *(*int64)(unsafe.Add(a, uint32(S)+36))
	hX = *(*int32)(unsafe.Add(a, uint32(S)+44))
	hY = *(*int32)(unsafe.Add(a, uint32(S)+48))
	hZ = *(*int32)(unsafe.Add(a, uint32(S)+52))
	h0 = *(*int32)(unsafe.Add(a, uint32(S)+56))
	h1 = *(*int32)(unsafe.Add(a, uint32(S)+60))
	mG = *(*int64)(unsafe.Add(a, uint32(S)+64))
	h2 = *(*int32)(unsafe.Add(a, uint32(S)+72))
	h3 = *(*int32)(unsafe.Add(a, uint32(S)+76))
	h4 = *(*int32)(unsafe.Add(a, uint32(S)+80))
	h5 = *(*int32)(unsafe.Add(a, uint32(S)+84))
	h6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f = hP
	ac = h6
	fq = hQ
	fr = hR
	fs = hS
	ft = hT
	aB = hU
	bm = hV
	aC = hW
	bn = hX
	fu = hY
	bo = h0
	fv = h1
	fw = hZ
	aD = h2
	aE = h3
	aF = h4
	aG = h5
	hx = mF
	bJ = mG
	goto x
a:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = D
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(T)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(T)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = x
	*(*int64)(unsafe.Add(a, uint32(T)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(T)+84)) = C
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 88
	m.StepsLeft = b
	return 0
y:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aH = id
	goto z
A:
	fx = m.G0
	bQ = fx + -64
	m.G0 = bQ
	ig = *(*int32)(unsafe.Add(a, uint32(f)))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(bQ)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(bQ)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(bQ)+24)) = cB
	hy = *(*int64)(unsafe.Add(a, uint32(f)+168))
	*(*uint32)(unsafe.Add(a, uint32(bQ)+20)) = uint32(hy)
	fy = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ih = *(*int32)(unsafe.Add(a, uint32(fy)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+24))
	cC = fy
	b3 = ii
	aX = ig
	I = bQ
	b4 = cB
	bb = fx + -24
	bR = cB
	d4 = hy
	goto B
C:
	m.StepsLeft = b - 1
	ik = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, cC, bb)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		k = f
		l = ac
		n = cC
		o = b3
		p = aX
		q = I
		r = aB
		s = bm
		t = aC
		u = bn
		v = b4
		w = bo
		x = bb
		y = bR
		z = aD
		A = aE
		B = aF
		C = aG
		E = d4
		F = bJ
		D = 0
		goto a
	}
	cD = ik
	goto D
E:
	if cD != 0 {
		ca = cD
		cZ = b3
		cb = aX
		cc = bm
		cd = bn
		ce = b4
		c0 = bo
		cf = bb
		cg = bR
		cy = d4
		cz = bJ
		goto h
	}
	in = *(*int32)(unsafe.Add(a, uint32(f)+68))
	io = *(*int32)(unsafe.Add(a, uint32(f)))
	mH = int64(*(*int32)(unsafe.Add(a, uint32(io)+8)))
	cE = I + 24
	b5 = in
	cx = mH + 1
	goto F
G:
	m.StepsLeft = b - 1
	iq = Fn1892(m, b5, cx, cE)
	a = m.M
	b = m.StepsLeft
	fA = 1
	ir = m.G1
	if ir == fA {
		k = f
		l = ac
		n = cE
		o = b5
		p = aX
		q = I
		r = aB
		s = bm
		t = aC
		u = bn
		v = b4
		w = bo
		x = bb
		y = bR
		z = aD
		A = aE
		B = aF
		C = aG
		E = cx
		F = bJ
		D = fA
		goto a
	}
	b6 = iq
	goto H
I:
	it = *(*int32)(unsafe.Add(a, uint32(I)+24))
	af = it
	goto J
K:
	if b6 != 0 {
		b7 = b6
		cH = b5
		goto o
	}
	iv = base.B2i32(af == 0)
	if af == 0 {
		b7 = b6
		cH = iv
		goto o
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	cF = iw
	cG = I + 28
	goto L
M:
	m.StepsLeft = b - 1
	iy = m.T0[cF].(func(*base.Module, int32, int32, int32, int32) int32)(m, aX, af, 0, cG)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		k = f
		l = ac
		n = cF
		o = cG
		p = aX
		q = I
		r = aB
		s = bm
		t = aC
		u = bn
		v = af
		w = bo
		x = bb
		y = bR
		z = aD
		A = aE
		B = aF
		C = aG
		E = cx
		F = bJ
		D = 2
		goto a
	}
	fB = iy
	goto N
O:
	if b7 == 0 {
		goto dr
	}
	fC = cH
ds:
	hz = *(*int64)(unsafe.Add(a, uint32(I)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = hz
	bS = b7
	es = fC
	cT = aX
	cU = bm
	cV = bn
	cW = bo
	cX = bb
	cY = 0
	d7 = hz
	d8 = bJ
	goto q
dt:
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = 0
	fD = 0
	fE = ea
	ak = f + 80
	fF = base.B2i32(ac == fD)
	fG = fD
	goto P
dr:
	ea = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if ea != 0 {
		goto dt
	}
	fC = ea
	goto ds
Q:
	mI = *(*int64)(unsafe.Add(a, uint32(I)+40))
	cK = I + 32
	cL = I + 36
	bL = mI
	goto R
S:
	m.StepsLeft = b - 1
	iD = Fn1893(m, f, ac, bL, cL, cK)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		k = f
		l = ac
		n = cK
		o = cL
		p = bp
		q = I
		r = aB
		s = ak
		t = aC
		u = bc
		v = af
		w = bd
		x = be
		y = aY
		z = aD
		A = aE
		B = aF
		C = aG
		E = bL
		F = bK
		D = 3
		goto a
	}
	bq = iD
	goto T
U:
	if bq != 0 {
		goto du
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+156))
	fI = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if fI == -1 {
		goto dv
	}
	cM = fI
	hB = bL
dw:
	d6 = *(*int64)(unsafe.Add(a, uint32(ak)))
	fK = 0
	fL = base.B2i32(ac|cM == fK)
	if fL == fK {
		goto dx
	}
	fj = base.I64_extend_i32_u(eb)
	mL = *(*int64)(unsafe.Add(a, uint32(f)+88))
	hC = fj + mL
	if d6 != hC {
		ec = cM
		fk = hC
		fl = fj
		goto v
	}
	mM = *(*int64)(unsafe.Add(a, uint32(I)+40))
	mN = *(*int64)(unsafe.Add(a, uint32(f)+168))
	hD = base.I64_div_s(mM-d6, mN+8)
	fM = base.I32_wrap_i64(hD)
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = fM
	ec = fM
	fk = hD
	fl = fj
v:
	b8 = base.B2i32(d6 != fl)
	b9 = fL
	ad = ec
	aV = fk
	aO = d6
	goto V
du:
	fH = base.B2i32(bq == 101)
	if bq == 101 {
		d = f
		h = ac
		c1 = bq
		ch = fH
		br = bp
		c = I
		i = aH
		J = aB
		al = ak
		K = aC
		U = bc
		e = af
		ci = bd
		R = be
		j = aY
		O = aD
		Q = aE
		L = aF
		N = aG
		ai = bL
		aj = bK
		goto i
	}
	ca = bq
	cZ = fH
	cb = bp
	cc = ak
	cd = bc
	ce = af
	c0 = bd
	cf = be
	cg = aY
	cy = bL
	cz = bK
	goto h
dv:
	mJ = *(*int64)(unsafe.Add(a, uint32(I)+40))
	mK = *(*int64)(unsafe.Add(a, uint32(f)+168))
	hA = base.I64_div_s(mJ-base.I64_extend_i32_u(eb), mK+8)
	fJ = base.I32_wrap_i64(hA)
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = fJ
	cM = fJ
	hB = hA
	goto dw
dx:
	ec = cM
	fk = hB
	fl = base.I64_extend_i32_u(eb)
	goto v
W:
	if b8 != 0 {
		ed = b8
		cO = bd
		goto p
	}
	iH = *(*int32)(unsafe.Add(a, uint32(I)+32))
	aP = iH
	goto X
Y:
	m.StepsLeft = b - 1
	iJ = Fn1688(m, f, aP)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		k = f
		l = ac
		n = b8
		o = b9
		p = ad
		q = I
		r = aB
		s = ak
		t = aC
		u = bc
		v = af
		w = aP
		x = be
		y = aY
		z = aD
		A = aE
		B = aF
		C = aG
		E = aV
		F = aO
		D = 4
		goto a
	}
	cN = iJ
	goto Z
aa:
	if cN != 0 {
		ca = cN
		cZ = b9
		cb = ad
		cc = ak
		cd = bc
		ce = af
		c0 = aP
		cf = be
		cg = aY
		cy = aV
		cz = aO
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aP
	fN = *(*int32)(unsafe.Add(a, uint32(f)+160))
	fO = base.B2i32(uint32(aP) <= uint32(fN))
	if uint32(aP) <= uint32(fN) {
		ed = fO
		cO = aP
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = aP
	fP = fO
	goto ab
ac:
	fQ = base.B2i32(ad == 0)
	if ad == 0 {
		cI = fQ
		cJ = b9
		bp = ad
		bd = cO
		d5 = aV
		bK = aO
		goto g
	}
	fR = fQ
	fS = 0
	aZ = ad + aY
	goto ad
af:
	cP = fT
	goto ag
ah:
	if cP != 0 {
		eh = cP
		ei = ee
		goto al
	}
	iP = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = iP + 1
	fU = *(*int32)(unsafe.Add(a, uint32(f)+96))
	fV = 0
	fW = base.B2i32(fU == fV)
	if fW == fV {
		goto dy
	}
dz:
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+228))
	cQ = iQ
	eg = fW
	goto ai
dy:
	ef = fU
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ef)+20)) = 1
	fX = *(*int32)(unsafe.Add(a, uint32(ef)+48))
	if fX != 0 {
		ef = fX
		goto dA
	}
	goto dz
aj:
	m.StepsLeft = b - 1
	Fn1835(m, cQ, 0)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		k = f
		l = ac
		n = cQ
		o = eg
		p = ad
		q = I
		r = aB
		s = ak
		t = aC
		u = bf
		v = af
		w = bg
		x = aZ
		y = bh
		z = aD
		A = aE
		B = aF
		C = aG
		E = aV
		F = aO
		D = 5
		goto a
	}
	goto ak
am:
	fY = 0
	fZ = 1
	m.StepsLeft = b - 1
	iU = Fn1894(m, f, ak, fY, fZ, fY)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == fZ {
		k = f
		l = ac
		n = eh
		o = ei
		p = ad
		q = I
		r = aB
		s = ak
		t = aC
		u = bf
		v = af
		w = bg
		x = aZ
		y = bh
		z = aD
		A = aE
		B = aF
		C = aG
		E = aV
		F = aO
		D = 6
		goto a
	}
	aQ = iU
	goto an
ao:
	f0 = 0
	ej = base.B2i32(aQ == f0)
	if ej == f0 {
		goto dB
	}
	cR = 1
	f2 = bh + cR
	cS = bg + cR
	f3 = base.B2i32(cS != ad)
	if cS != ad {
		fT = f3
		ee = ej
		bf = cR
		bg = cS
		bh = f2
		goto ae
	}
	ek = f3
	el = ej
	em = cR
	en = cS
	f4 = f2
	goto ap
dB:
	iX = base.B2i32(aQ == 101)
	if aQ == 101 {
		eo = aQ
		ep = iX
		f5 = bf
		eq = bg
		er = bh
		goto ar
	}
	f1 = base.B2i32(aQ != 522)
	if aQ != 522 {
		bS = aQ
		es = f1
		cT = ad
		cU = ak
		cV = bf
		cW = bg
		cX = aZ
		cY = bh
		d7 = aV
		d8 = aO
		goto q
	}
	d = f
	h = ac
	c1 = aQ
	ch = f1
	br = ad
	c = I
	i = aH
	J = aB
	al = ak
	K = aC
	U = bf
	e = af
	ci = bg
	R = aZ
	j = bh
	O = aD
	Q = aE
	L = aF
	N = aG
	ai = aV
	aj = aO
	goto i
aq:
	cI = ek
	cJ = el
	bp = ad
	bc = em
	bd = en
	be = aZ
	aY = aZ
	d5 = aV
	bK = aO
	goto g
as:
	hE = *(*int64)(unsafe.Add(a, uint32(I)+40))
	*(*int64)(unsafe.Add(a, uint32(ak))) = hE
	cI = eo
	cJ = ep
	bp = ad
	bc = 1
	bd = eq
	be = aZ
	aY = er
	d5 = hE
	bK = aO
	goto g
at:
	f6 = base.B2i32(bS == 0)
	if bS == 0 {
		d = f
		h = ac
		c1 = bS
		ch = f6
		br = cT
		c = I
		i = aH
		J = aB
		al = cU
		K = aC
		U = cV
		e = af
		ci = cW
		R = cX
		j = cY
		O = aD
		Q = aE
		L = aF
		N = aG
		ai = d7
		aj = d8
		goto i
	}
	f7 = f6
	goto au
av:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(f8)
	X = f
	aN = ac
	ag = ca
	an = f8
	aM = cb
	Y = I
	ao = aH
	ap = aB
	aq = cc
	ar = aC
	as = cd
	ae = ce
	ah = f + 12
	at = cf
	ab = cg
	au = aD
	av = aE
	aw = aF
	ax = aG
	az = cy
	aA = cz
	goto c
aw:
	c2 = c1
	goto ax
ay:
	m.StepsLeft = b - 1
	i4 = Fn1834(m, d, c2, -1)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		k = d
		l = h
		n = c2
		o = ch
		p = br
		q = c
		r = J
		s = al
		t = K
		u = U
		v = e
		w = ci
		x = R
		y = j
		z = O
		A = Q
		B = L
		C = N
		E = ai
		F = aj
		D = 7
		goto a
	}
	c3 = i4
	goto az
aA:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(et)
	f9 = d + 12
	if c3 != 0 {
		X = d
		aN = h
		ag = c3
		an = et
		aM = br
		Y = c
		ao = i
		ap = J
		aq = al
		ar = K
		as = U
		ae = e
		ah = f9
		at = R
		ab = j
		au = O
		av = Q
		aw = L
		ax = N
		az = ai
		aA = aj
		goto c
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	c4 = base.B2i32(252 < uint32((i7-4)&255))
	eu = et
	H = f9
	goto aB
aC:
	if c4 != 0 {
		da = c4
		cn = eu
		aR = br
		goto j
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cj = ga
	c5 = base.B2i32(gb == 0)
	bs = gb
	goto aD
aE:
	if c5 != 0 {
		ev = cj
		c6 = c5
		goto r
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bs)+40))
	bT = ja
	goto aF
aG:
	m.StepsLeft = b - 1
	jc = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, cj, 21, 0)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		k = d
		l = h
		n = cj
		o = bT
		p = bs
		q = c
		r = J
		s = al
		t = K
		u = U
		v = e
		w = H
		x = R
		y = j
		z = O
		A = Q
		B = L
		C = N
		E = ai
		F = aj
		D = 8
		goto a
	}
	ck = jc
	goto aH
aI:
	switch ck {
	case 0, 12:
		ev = ck
		c6 = bT
		goto r
	default:
		X = d
		aN = h
		ag = ck
		an = bT
		aM = bs
		Y = c
		ao = i
		ap = J
		aq = al
		ar = K
		as = U
		ae = e
		ah = H
		at = R
		ab = j
		au = O
		av = Q
		aw = L
		ax = N
		az = ai
		aA = aj
		goto c
	}
aJ:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if gc != 0 {
		da = gc
		cn = c6
		aR = bs
		goto j
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	jg = base.B2i32(c7 == 0)
	if c7 == 0 {
		da = c7
		cn = jg
		aR = bs
		goto j
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	jh = *(*int32)(unsafe.Add(a, uint32(gd)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+20))
	c8 = c7
	cl = ji
	cm = gd
	goto aK
aL:
	m.StepsLeft = b - 1
	jk = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, cm, c8)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		k = d
		l = h
		n = c8
		o = cl
		p = cm
		q = c
		r = J
		s = al
		t = K
		u = U
		v = e
		w = H
		x = R
		y = j
		z = O
		A = Q
		B = L
		C = N
		E = ai
		F = aj
		D = 9
		goto a
	}
	c9 = jk
	goto aM
aN:
	ge = jm
	goto aO
aP:
	db = da
	goto aQ
aR:
	m.StepsLeft = b - 1
	jp = Fn1689(m, d, db, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		k = d
		l = h
		n = db
		o = cn
		p = aR
		q = c
		r = J
		s = al
		t = K
		u = U
		v = e
		w = H
		x = R
		y = j
		z = O
		A = Q
		B = L
		C = N
		E = ai
		F = aj
		D = 10
		goto a
	}
	bU = jp
	goto aS
aT:
	gf = base.B2i32(e == 0)
	if e == 0 {
		X = d
		aN = h
		ag = bU
		an = gf
		aM = aR
		Y = c
		ao = i
		ap = J
		aq = al
		ar = K
		as = U
		ae = e
		ah = H
		at = R
		ab = j
		au = O
		av = Q
		aw = L
		ax = N
		az = ai
		aA = aj
		goto c
	}
	if bU != 0 {
		X = d
		aN = h
		ag = bU
		an = gf
		aM = aR
		Y = c
		ao = i
		ap = J
		aq = al
		ar = K
		as = U
		ae = e
		ah = H
		at = R
		ab = j
		au = O
		av = Q
		aw = L
		ax = N
		az = ai
		aA = aj
		goto c
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ew = base.B2i32(gg == 0)
	if gg == 0 {
		X = d
		aN = h
		ag = bU
		an = ew
		aM = aR
		Y = c
		ao = i
		ap = J
		aq = al
		ar = K
		as = U
		ae = e
		ah = H
		at = R
		ab = j
		au = O
		av = Q
		aw = L
		ax = N
		az = ai
		aA = aj
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = 0
	m.StepsLeft = b - 1
	js = Fn9743(m, e)
	a = m.M
	b = m.StepsLeft
	gh = js & 1073741823
	if uint32(gh) < 12 {
		aK = aS
		goto b
	}
	aT = e + gh
	gi = aT - 12
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(gi))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(gi+2))))
	if jt^27949|(ju^106) != 0 {
		aK = aS
		goto b
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(aT-3))))
	if jv != 57 {
		aK = aS
		goto b
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(aT-9))))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+uint32(_consts[12]))))
	if jx&8 == 0 {
		aK = aS
		goto b
	}
	gj = 8
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(aT-gj))))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+uint32(_consts[12]))))
	if jz&gj == 0 {
		aK = aS
		goto b
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(aT-7))))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[12]))))
	if jB&8 == 0 {
		aK = aS
		goto b
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(aT-6))))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+uint32(_consts[12]))))
	if jD&8 == 0 {
		aK = aS
		goto b
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(aT-5))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+uint32(_consts[12]))))
	if jF&8 == 0 {
		aK = aS
		goto b
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(aT-4))))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(jG)+uint32(_consts[12]))))
	if jH&8 == 0 {
		aK = aS
		goto b
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(aT-2))))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+uint32(_consts[12]))))
	if jJ&8 == 0 {
		aK = aS
		goto b
	}
	gk = 1
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(aT-gk))))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+uint32(_consts[12]))))
	aK = int32(uint32(jL)>>3) & gk
b:
	if aK != 0 {
		hF = int64(*(*int32)(unsafe.Add(a, uint32(ex)+4)))
		ey = aK
		dc = ew
		G = ex
		bj = hF
		ay = hF << 1
		goto aU
	}
	X = d
	aN = h
	ag = 0
	an = ew
	aM = aR
	Y = c
	ao = i
	ap = J
	aq = ex
	ar = K
	as = U
	ae = e
	ah = H
	at = R
	ab = j
	au = O
	av = Q
	aw = L
	ax = N
	az = ai
	aA = aj
	goto c
aV:
	m.StepsLeft = b - 1
	jN = Fn1588(m, ay)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		k = d
		l = h
		n = ey
		o = dc
		p = aR
		q = c
		r = J
		s = G
		t = K
		u = U
		v = e
		w = H
		x = R
		y = j
		z = O
		A = Q
		B = L
		C = N
		E = bj
		F = ay
		D = 11
		goto a
	}
	g = jN
	goto aW
aX:
	if g == 0 {
		goto dC
	}
	gl = base.I32_wrap_i64(ay)
	gm = 0
	gn = base.B2i32(gl == gm)
	if gn == gm {
		goto dD
	}
dE:
	jQ = *(*int32)(unsafe.Add(a, uint32(G)+24))
	dd = jQ
	de = gn
	goto aY
dC:
	X = d
	aN = h
	ag = 7
	an = dc
	aM = g
	Y = c
	ao = i
	ap = J
	aq = G
	ar = K
	as = U
	ae = e
	ah = H
	at = R
	ab = j
	au = O
	av = Q
	aw = L
	ax = N
	az = bj
	aA = ay
	goto c
dD:
	base.MemoryFill(m, g, int32(0), gl)
	goto dE
aZ:
	m.StepsLeft = b - 1
	jS = m.T0[dd].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, G, e, g, 16385, 0)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		k = d
		l = h
		n = dd
		o = de
		p = g
		q = c
		r = J
		s = G
		t = K
		u = U
		v = e
		w = H
		x = R
		y = j
		z = O
		A = Q
		B = L
		C = N
		E = bj
		F = ay
		D = 12
		goto a
	}
	df = jS
	goto a0
a1:
	if df != 0 {
		bA = df
		dP = de
		bB = J
		dQ = G
		bC = K
		bD = U
		bE = R
		bF = O
		bG = Q
		bH = L
		bI = N
		bO = bj
		bP = ay
		goto k
	}
	jV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(g)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+24))
	dg = jX
	bt = c + 56
	aU = jV
	goto a2
a3:
	m.StepsLeft = b - 1
	jZ = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		k = d
		l = h
		n = dg
		o = bt
		p = g
		q = c
		r = J
		s = G
		t = K
		u = aU
		v = e
		w = H
		x = R
		y = j
		z = O
		A = Q
		B = L
		C = N
		E = bj
		F = ay
		D = 13
		goto a
	}
	co = jZ
	goto a4
a5:
	if co != 0 {
		bA = co
		dP = bt
		bB = J
		dQ = G
		bC = K
		bD = aU
		bE = R
		bF = O
		bG = Q
		bH = L
		bI = N
		bO = bj
		bP = ay
		goto k
	}
	mO = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bk = mO + 6
	goto a6
a7:
	m.StepsLeft = b - 1
	j3 = Fn1588(m, bk)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		k = d
		l = h
		n = co
		o = bt
		p = g
		q = c
		r = J
		s = G
		t = K
		u = aU
		v = e
		w = H
		x = R
		y = j
		z = O
		A = Q
		B = L
		C = N
		E = bk
		F = ay
		D = 14
		goto a
	}
	V = j3
	goto a8
a9:
	if V != 0 {
		*(*int32)(unsafe.Add(a, uint32(V))) = 0
		j6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
		j7 = *(*int32)(unsafe.Add(a, uint32(g)))
		j8 = *(*int32)(unsafe.Add(a, uint32(j7)+8))
		dh = j8
		bV = j6
		W = V + 4
		goto ba
	}
	bA = 7
	dP = bt
	bB = J
	dQ = G
	bC = K
	bD = aU
	bE = V
	bF = O
	bG = Q
	bH = L
	bI = N
	bO = bk
	bP = ay
	goto k
bb:
	m.StepsLeft = b - 1
	ka = m.T0[dh].(func(*base.Module, int32, int32, int32, int64) int32)(m, g, W, bV, 0)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		k = d
		l = h
		n = dh
		o = bV
		p = g
		q = c
		r = J
		s = G
		t = K
		u = aU
		v = e
		w = H
		x = V
		y = j
		z = O
		A = W
		B = L
		C = N
		E = bk
		F = ay
		D = 15
		goto a
	}
	di = ka
	goto bc
bd:
	if di != 0 {
		a2 = di
		bz = bV
		a3 = J
		a4 = K
		a5 = aU
		a6 = O
		a7 = L
		a8 = N
		a9 = bk
		ba = ay
		goto d
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(W+kd))) = uint8(gp)
	gq = 1
	ke = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(W+ke+gq))) = uint8(gp)
	hG = *(*int64)(unsafe.Add(a, uint32(c)+56))
	dj = base.B2i32(hG <= 0)
	ez = gq
	fm = hG
	goto be
bf:
	if dj != 0 {
		gZ = dj
		g0 = bV
		bv = J
		bw = K
		dG = aU
		bi = ez
		bx = L
		by = N
		bM = bk
		bN = fm
		goto b3
	}
	gr = 0
	gs = W
	aa = g + aU
	goto bg
bi:
	gv = *(*int32)(unsafe.Add(a, uint32(d)+188))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dk == 0 {
		dm = eA
		dn = dk
		goto m
	}
	if eA != dk {
		dm = eA
		dn = dk
		goto m
	}
	gw = 1
	eB = P + gw
	eC = gv + gw
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if dl == 0 {
		dm = eD
		dn = dl
		goto m
	}
	gx = 1
	if eD == dl {
		eB = eB + gx
		eC = eC + gx
		goto dF
	}
	dm = eD
	dn = dl
m:
	eE = 1
	do = base.B2i32(dn-dm == 0)
	goto bj
bk:
	if do != 0 {
		bZ = eE
		gI = do
		eP = a0
		eQ = a1
		eR = am
		hI = bl
		cA = aJ
		goto bY
	}
	ki = *(*int32)(unsafe.Add(a, uint32(G)+32))
	dp = ki
	cp = c + 52
	goto bl
bm:
	m.StepsLeft = b - 1
	kk = m.T0[dp].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, P, 0, cp)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		k = d
		l = h
		n = dp
		o = aI
		p = g
		q = c
		r = cp
		s = G
		t = a0
		u = P
		v = e
		w = H
		x = V
		y = j
		z = aa
		A = W
		B = a1
		C = am
		E = bl
		F = aJ
		D = 16
		goto a
	}
	aL = kk
	goto bn
bo:
	if aL != 0 {
		a2 = aL
		bz = aI
		a3 = cp
		a4 = a0
		a5 = P
		a6 = aa
		a7 = a1
		a8 = am
		a9 = bl
		ba = aJ
		goto d
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dq = base.B2i32(kn == 0)
	goto bp
bq:
	if dq != 0 {
		eL = dq
		eM = a0
		eN = a1
		eO = am
		fn = bl
		goto s
	}
	kp = *(*int32)(unsafe.Add(a, uint32(G)+24))
	dr = kp
	goto br
bs:
	m.StepsLeft = b - 1
	kr = m.T0[dr].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, G, P, aa, 16385, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		k = d
		l = h
		n = aL
		o = aI
		p = g
		q = c
		r = dr
		s = G
		t = a0
		u = P
		v = e
		w = H
		x = V
		y = j
		z = aa
		A = W
		B = a1
		C = am
		E = bl
		F = aJ
		D = 17
		goto a
	}
	ds = kr
	goto bt
bu:
	if ds != 0 {
		eZ = aL
		e0 = aI
		dL = ds
		e1 = a0
		e2 = P
		e3 = aa
		e4 = a1
		e5 = am
		fo = bl
		fp = aJ
		goto t
	}
	mP = int64(*(*int32)(unsafe.Add(a, uint32(G)+8)))
	dt = c + 48
	aW = mP + 1
	goto bv
bw:
	m.StepsLeft = b - 1
	kv = Fn1892(m, aa, aW, dt)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		k = d
		l = h
		n = aL
		o = aI
		p = g
		q = c
		r = dt
		s = G
		t = a0
		u = P
		v = e
		w = H
		x = V
		y = j
		z = aa
		A = W
		B = a1
		C = am
		E = aW
		F = aJ
		D = 18
		goto a
	}
	cq = kv
	goto bx
by:
	gy = *(*int32)(unsafe.Add(a, uint32(aa)))
	du = base.B2i32(gy == 0)
	bW = gy
	goto bz
bA:
	if du != 0 {
		eF = du
		goto bG
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	dv = kz
	goto bB
bC:
	m.StepsLeft = b - 1
	kB = m.T0[dv].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		k = d
		l = h
		n = aL
		o = aI
		p = g
		q = c
		r = cq
		s = G
		t = dv
		u = P
		v = e
		w = H
		x = V
		y = j
		z = aa
		A = W
		B = bW
		C = am
		E = aW
		F = aJ
		D = 19
		goto a
	}
	gz = kB
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto bF
bH:
	if cq != 0 {
		eZ = aL
		e0 = aI
		dL = cq
		e1 = eF
		e2 = P
		e3 = aa
		e4 = bW
		e5 = am
		fo = aW
		fp = aJ
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kF = base.B2i32(bX == 0)
	if bX == 0 {
		eL = bX
		eM = kF
		eN = bW
		eO = am
		fn = aW
		goto s
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if dw == 0 {
		dy = eG
		dz = dw
		goto n
	}
	if eG != dw {
		dy = eG
		dz = dw
		goto n
	}
	gA = 1
	eH = bX + gA
	eI = e + gA
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if dx == 0 {
		dy = eJ
		dz = dx
		goto n
	}
	gB = 1
	if eJ == dx {
		eH = eH + gB
		eI = eI + gB
		goto dG
	}
	dy = eJ
	dz = dx
n:
	kG = *(*int32)(unsafe.Add(a, _consts[13]))
	bY = dz - dy
	dA = base.B2i32(kG == 0)
	bu = bX - 4
	goto bI
bJ:
	if dA != 0 {
		gE = dA
		dC = am
		goto bP
	}
	kI = *(*int32)(unsafe.Add(a, _consts[14]))
	dB = kI
	goto bK
bL:
	m.StepsLeft = b - 1
	kK = m.T0[dB].(func(*base.Module, int32) int32)(m, bu)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		k = d
		l = h
		n = aL
		o = aI
		p = g
		q = c
		r = bY
		s = G
		t = dB
		u = P
		v = e
		w = H
		x = V
		y = j
		z = aa
		A = W
		B = bu
		C = am
		E = aW
		F = aJ
		D = 20
		goto a
	}
	eK = kK
	goto bM
bN:
	kN = 18703064
	kO = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = kO - eK
	kP = 18703100
	kQ = *(*int32)(unsafe.Add(a, _consts[16]))
	gC = kQ - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = gC
	gD = gC
	goto bO
bQ:
	kS = *(*int32)(unsafe.Add(a, _consts[17]))
	cr = kS
	goto bR
bS:
	m.StepsLeft = b - 1
	m.T0[cr].(func(*base.Module, int32))(m, bu)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		k = d
		l = h
		n = aL
		o = aI
		p = g
		q = c
		r = bY
		s = G
		t = cr
		u = P
		v = e
		w = H
		x = V
		y = j
		z = aa
		A = W
		B = bu
		C = dC
		E = aW
		F = aJ
		D = 21
		goto a
	}
	goto bT
bU:
	gF = base.B2i32(bY == 0)
	if bY == 0 {
		a2 = aL
		bz = aI
		a3 = gF
		a4 = cr
		a5 = P
		a6 = aa
		a7 = bu
		a8 = dC
		a9 = aW
		ba = aJ
		goto d
	}
	gG = gF
	goto bV
bW:
	mQ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	gH = aI
	hH = mQ
	goto bX
bZ:
	if P&3 == 0 {
		b0 = P
		goto e
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if kY == 0 {
		goto dH
	}
	dD = P + 1
	if dD&3 == 0 {
		b0 = dD
		goto e
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if kZ == 0 {
		cs = dD
		goto f
	}
	dE = P + 2
	if dE&3 == 0 {
		b0 = dE
		goto e
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if k0 == 0 {
		cs = dE
		goto f
	}
	gJ = 3
	dF = P + gJ
	if dF&gJ == 0 {
		b0 = dF
		goto e
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if k1 == 0 {
		cs = dF
		goto f
	}
	eS = P + 4
	if eS&3 != 0 {
		cs = eS
		goto f
	}
	b0 = eS
e:
	gK = b0 - 5
	gL = b0 - 4
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = 4
	gN = gK + gM
	eT = gL + gM
	gO = *(*int32)(unsafe.Add(a, uint32(eT)))
	gP = -2139062144
	if (16843008-gO|gO)&gP == gP {
		gK = gN
		gL = eT
		goto dI
	}
	gQ = gN
	eU = eT
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = 1
	gS = gQ + gR
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if k2 != 0 {
		gQ = gS
		eU = eU + gR
		goto dJ
	}
	cs = gS
f:
	gT = cs - P
dK:
	eV = P + gT&1073741823 + 1
	d9 = base.I64_extend_i32_s(eV - W)
	gU = base.B2i32(d9 < cA)
	if d9 < cA {
		gt = bZ
		aI = bZ
		gu = gU
		a0 = eP
		P = eV
		a1 = eQ
		am = eR
		bl = d9
		aJ = cA
		goto bh
	}
	gV = bZ
	gW = gU
	gX = eV
	hJ = d9
	goto b0
dH:
	gT = 0
	goto dK
b1:
	gY = aa
	goto b2
b4:
	g1 = *(*int32)(unsafe.Add(a, uint32(g)))
	dH = g1
	ct = base.B2i32(g1 == 0)
	goto b5
b6:
	if ct != 0 {
		g3 = dH
		goto cc
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	dI = k6
	goto b7
b8:
	m.StepsLeft = b - 1
	k8 = m.T0[dI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		k = d
		l = h
		n = dI
		o = ct
		p = g
		q = c
		r = bv
		s = G
		t = bw
		u = dG
		v = e
		w = H
		x = V
		y = j
		z = bi
		A = W
		B = bx
		C = by
		E = bM
		F = bN
		D = 22
		goto a
	}
	g2 = k8
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto cb
cd:
	eW = 0
	if bi != 0 {
		a2 = eW
		bz = ct
		a3 = bv
		a4 = bw
		a5 = dG
		a6 = bi
		a7 = bx
		a8 = by
		a9 = bM
		ba = bN
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+28))
	g4 = base.B2i32(dJ == 0)
	if dJ == 0 {
		a2 = eW
		bz = g4
		a3 = bv
		a4 = bw
		a5 = dJ
		a6 = bi
		a7 = bx
		a8 = by
		a9 = bM
		ba = bN
		goto d
	}
	eX = eW
	dK = g4
	cu = dJ
	goto ce
cf:
	m.StepsLeft = b - 1
	ld = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, G, e, 0)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		k = d
		l = h
		n = eX
		o = dK
		p = g
		q = c
		r = bv
		s = G
		t = bw
		u = cu
		v = e
		w = H
		x = V
		y = j
		z = bi
		A = W
		B = bx
		C = by
		E = bM
		F = bN
		D = 23
		goto a
	}
	eY = ld
	goto cg
ch:
	g5 = eZ
	goto ci
cj:
	li = *(*int32)(unsafe.Add(a, _consts[13]))
	dM = base.B2i32(li == 0)
	goto ck
cl:
	if dM != 0 {
		g8 = dM
		e7 = G
		goto cr
	}
	lk = *(*int32)(unsafe.Add(a, _consts[14]))
	dN = lk
	goto cm
cn:
	m.StepsLeft = b - 1
	lm = m.T0[dN].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		k = d
		l = h
		n = a2
		o = dN
		p = g
		q = c
		r = a3
		s = G
		t = a4
		u = a5
		v = e
		w = H
		x = V
		y = j
		z = a6
		A = W
		B = a7
		C = a8
		E = a9
		F = ba
		D = 24
		goto a
	}
	e6 = lm
	goto co
cp:
	lp = 18703064
	lq = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = lq - e6
	lr = 18703100
	ls = *(*int32)(unsafe.Add(a, _consts[16]))
	g6 = ls - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = g6
	g7 = g6
	goto cq
cs:
	lu = *(*int32)(unsafe.Add(a, _consts[17]))
	dO = lu
	goto ct
cu:
	m.StepsLeft = b - 1
	m.T0[dO].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		k = d
		l = h
		n = a2
		o = dO
		p = g
		q = c
		r = a3
		s = e7
		t = a4
		u = a5
		v = e
		w = H
		x = V
		y = j
		z = a6
		A = W
		B = a7
		C = a8
		E = a9
		F = ba
		D = 25
		goto a
	}
	goto cv
cw:
	g9 = *(*int32)(unsafe.Add(a, uint32(g)))
	dR = base.B2i32(g9 == 0)
	b1 = g9
	goto cx
cy:
	if dR != 0 {
		hb = dR
		goto cE
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	dS = lz
	goto cz
cA:
	m.StepsLeft = b - 1
	lB = m.T0[dS].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		k = d
		l = h
		n = bA
		o = dS
		p = g
		q = c
		r = bB
		s = b1
		t = bC
		u = bD
		v = e
		w = H
		x = bE
		y = j
		z = bF
		A = bG
		B = bH
		C = bI
		E = bO
		F = bP
		D = 26
		goto a
	}
	ha = lB
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto cD
cF:
	lF = *(*int32)(unsafe.Add(a, _consts[13]))
	dT = base.B2i32(lF == 0)
	goto cG
cH:
	if dT != 0 {
		he = dT
		e9 = b1
		goto cN
	}
	lH = *(*int32)(unsafe.Add(a, _consts[14]))
	dU = lH
	goto cI
cJ:
	m.StepsLeft = b - 1
	lJ = m.T0[dU].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		k = d
		l = h
		n = bA
		o = dU
		p = g
		q = c
		r = bB
		s = b1
		t = bC
		u = bD
		v = e
		w = H
		x = bE
		y = j
		z = bF
		A = bG
		B = bH
		C = bI
		E = bO
		F = bP
		D = 27
		goto a
	}
	e8 = lJ
	goto cK
cL:
	lM = 18703064
	lN = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = lN - e8
	lO = 18703100
	lP = *(*int32)(unsafe.Add(a, _consts[16]))
	hc = lP - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = hc
	hd = hc
	goto cM
cO:
	lR = *(*int32)(unsafe.Add(a, _consts[17]))
	dV = lR
	goto cP
cQ:
	m.StepsLeft = b - 1
	m.T0[dV].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		k = d
		l = h
		n = bA
		o = dV
		p = g
		q = c
		r = bB
		s = e9
		t = bC
		u = bD
		v = e
		w = H
		x = bE
		y = j
		z = bF
		A = bG
		B = bH
		C = bI
		E = bO
		F = bP
		D = 28
		goto a
	}
	goto cR
cS:
	dW = aN
	goto cT
cU:
	if dW != 0 {
		fb = dW
		goto u
	}
	lW = base.B2i32(ab == 0)
	if ab == 0 {
		fb = lW
		goto u
	}
	hf = *(*int32)(unsafe.Add(a, uint32(X)+188))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = hf
	*(*int32)(unsafe.Add(a, uint32(Y))) = ab
	fa = hf
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn1577(m, 539, 16813497, Y)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		k = X
		l = fa
		n = ag
		o = an
		p = aM
		q = Y
		r = ap
		s = aq
		t = ar
		u = as
		v = ae
		w = ah
		x = at
		y = ab
		z = au
		A = av
		B = aw
		C = ax
		E = az
		F = aA
		D = 29
		goto a
	}
	goto cX
cY:
	dX = fb
	goto cZ
c0:
	if dX != 0 {
		hl = dX
		hm = an
		hn = aM
		goto dd
	}
	l3 = *(*int32)(unsafe.Add(a, _consts[13]))
	dY = base.B2i32(l3 == 0)
	b2 = ae - 4
	goto c1
c2:
	if dY != 0 {
		hk = dY
		fd = an
		goto c8
	}
	l5 = *(*int32)(unsafe.Add(a, _consts[14]))
	dZ = l5
	goto c3
c4:
	m.StepsLeft = b - 1
	l7 = m.T0[dZ].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		k = X
		l = dZ
		n = ag
		o = an
		p = b2
		q = Y
		r = ap
		s = aq
		t = ar
		u = as
		v = ae
		w = ah
		x = at
		y = ab
		z = au
		A = av
		B = aw
		C = ax
		E = az
		F = aA
		D = 30
		goto a
	}
	fc = l7
	goto c5
c6:
	ma = 18703064
	hg = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = hg - fc
	mb = 18703100
	mc = *(*int32)(unsafe.Add(a, _consts[16]))
	hh = mc - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = hh
	hi = hh
	hj = hg
	goto c7
c9:
	me = *(*int32)(unsafe.Add(a, _consts[17]))
	d0 = me
	goto da
db:
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int32))(m, b2)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		k = X
		l = d0
		n = ag
		o = fd
		p = b2
		q = Y
		r = ap
		s = aq
		t = ar
		u = as
		v = ae
		w = ah
		x = at
		y = ab
		z = au
		A = av
		B = aw
		C = ax
		E = az
		F = aA
		D = 31
		goto a
	}
	goto dc
de:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	fe = mi
	cv = 512
	goto df
dg:
	if fe != 0 {
		d3 = cv
		goto l
	}
	ho = *(*int32)(unsafe.Add(a, uint32(X)+64))
	mk = *(*int32)(unsafe.Add(a, uint32(ho)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+48))
	d1 = ho
	d2 = ml
	goto dh
di:
	m.StepsLeft = b - 1
	mn = m.T0[d2].(func(*base.Module, int32) int32)(m, d1)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		k = X
		l = d1
		n = ag
		o = d2
		p = cv
		q = Y
		r = ap
		s = aq
		t = ar
		u = as
		v = ae
		w = ah
		x = at
		y = ab
		z = au
		A = av
		B = aw
		C = ax
		E = az
		F = aA
		D = 32
		goto a
	}
	ff = mn
	goto dj
dk:
	if ff&4096 != 0 {
		d3 = cv
		goto l
	}
	hp = 4096
	hq = *(*int32)(unsafe.Add(a, uint32(X)+64))
	mq = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(mq)+44))
	if hr == 0 {
		d3 = hp
		goto l
	}
	fg = hq
	fh = hp
	fi = hr
	goto dl
dm:
	m.StepsLeft = b - 1
	ms = m.T0[fi].(func(*base.Module, int32) int32)(m, fg)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		k = X
		l = fg
		n = ag
		o = d2
		p = fh
		q = Y
		r = ap
		s = aq
		t = ar
		u = as
		v = ae
		w = ah
		x = at
		y = fi
		z = au
		A = av
		B = aw
		C = ax
		E = az
		F = aA
		D = 33
		goto a
	}
	cw = ms
	goto dn
do:
	hs = 65536
	if uint32(hs) <= uint32(cw) {
		goto dL
	}
	ht = cw
dM:
	if cw < 32 {
		goto dN
	}
	hu = ht
dO:
	hv = hu
	goto dp
dL:
	ht = hs
	goto dM
dN:
	hu = 512
	goto dO
dq:
	*(*int32)(unsafe.Add(a, uint32(X)+156)) = d3
	m.G0 = Y - -64
	m.StepsLeft = b
	return ag
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, fb, fc, fd, fe, ff, i, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, e, g, aa, O, U, cL, cM, cN, bG, cO, bH int32
	var bI, cP, aN, fu, fv, fw, fx, fy, fz, fA, t, fB, fC, cQ, cR, bJ int32
	var f, P, fD, cS, cT, fE, fF, bK, aO, aP, fG, cU, ao, cV, cW, fH int32
	var cX, fI, bL, cY, aQ, aR, ab, cZ, c0, c1, aS, c2, c3, c4, c5, bM int32
	var bN, ap, c6, fJ, c7, fK, aT, V, fL, c8, c9, aq, da, aU, fM, fN int32
	var aV, fO, db, fP, fQ, aW, fR, fS, dc, aX, dd, de, df, dg, dh, aY int32
	var aZ, a0, fT, bO, bP, fU, bQ, di, dj, dk, dl, dm, fV, dn, do, dp int32
	var fW, dq, dr, bR, W, ac, ad, u, v, fX, fY, fZ, a1, bS, f0, ds int32
	var ar, dt, a2, f1, f2, a3, f3, f4, du, f5, bT, f6, dv, bU, dw, dx int32
	var dy, dz, dA, o, a4, k, f7, f8, f9, ga, gb, gc, a5, gd, ge, gf int32
	var gg, as, ae, dB, dC, gh, gi, gj, gk, gl, gm, gn, dD, gp, gq, dE int32
	var dF, dG, w, Q, dH, dI, dJ, gr, dK, dL, dM, dN, gs, gt, gu, gv int32
	var a6, dO, gw, dP, gx, gy, gz, bV, gA, dQ, gB, gC, gD, gE, dR, af int32
	var gF, gG, gH, gI, gJ, gK, gL, a7, gM, gN, gO, dS, gP, bW, gQ, at int32
	var gR, dT, gS, ag, gT, gU, gV, gW, gX, r, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, dU, bX, l, X, bY, dV, a8, dW, bZ, b0, dX int32
	var g9, ha, hb, hc, hd, he, hf, ah, hg, hh, dY, hi, dZ, hj, a9, x int32
	var ai, ba, hk, d0, d1, d2, b1, aj, bb, R, ak, hl, d3, hm, hn, c int32
	var ho, hp, hq, d4, bc, hr, hs, bd, ht, d5, hu, hv, hw, hx, hy, b2 int32
	var hz, hA, hB, be, au, b3, hC, hD, hE, hF, hG, hH, hI, b4, hJ, d6 int32
	var hK, hL, y, hM, hN, d7, hO, hP, hQ, hR, d8, d9, hS, hT, hU, hV int32
	var hW, hX, b5, hY, hZ, h0, b6, ea, h1, b7, h2, Y, h3, eb, h4, b8 int32
	var av, h5, h6, aw, h7, b9, h8, h9, ia, ib, ic, ax, id, ie, ig, ih int32
	var z, n, ay, ec, ii, ij, ik, il, im, in, io, bf, ip, ed, iq, S int32
	var ee, ir, is, it, iu, iv, ef, iw, ix, al, iy, eg, iz, eh, iA, iB int32
	var iC, bg, ei, iD, iE, iF, ca, cb, iG, ej, az, iH, ek, cc, cd, ce int32
	var cf, iI, iJ, iK, iL, iM, iN, aA, iO, iP, iQ, cg, iR, ch, iS, bh int32
	var bi, iT, ci, el, em, en, eo, bj, bk, bl, iU, bm, ep, eq, er, es int32
	var cj, aB, bn, bo, bp, iV, et, eu, ev, ck, ew, cl, cm, cn, iW, co int32
	var ex, iX, cp, am, cq, bq, br, bs, iY, iZ, cr, bt, i0, ey, cs, ct int32
	var bu, i1, i2, i3, i4, i5, ez, bv, cu, i6, cv, cw, eA, eB, eC, eD int32
	var eE, i7, i8, bw, i9, aC, aD, aE, aF, aG, aH, aI, aJ, ja, jb, jc int32
	var jd, je, jf, s, jg, jh, ji, eF, jj, bx, jk, jl, eG, eH, jm, jn int32
	var eI, eJ, Z, h, eK, cx, cy, cz, jo, jp, by, jq, eL, jr, js, A int32
	var jt, eM, eN, T, ju, jv, cA, jw, cB, eO, eP, jx, eQ, eR, jy, jz int32
	var eS, eT, jA, bz, cC, jB, bA, bB, cD, jC, jD, jE, p, jF, jG, bC int32
	var jH, jI, jJ, eU, jK, eV, eW, jL, aK, jM, jN, jO, bD, aL, jP, jQ int32
	var jR, eX, jS, eY, eZ, e0, cE, jT, cF, e1, cG, cH, jU, jV, e2, jW int32
	var bE, aM, jX, jY, jZ, bF, j0, cI, e3, j1, e4, e5, e6, j2, e7, e8 int32
	var e9, j3, j4, cJ, j5, j6, q, j7, B, C, D, E, F, G, H, I int32
	var J, K, L, N, j8, j9, ka, kb, kc, kd, j, ke, kf, kg int32
	var an, kh, fa, cK int64
	_, _ = gB, i2
	d = 0
	fb = m.G1
	if fb == 2 {
		goto w
	}
	e = l0
	g = l1
	aa = l2
	O = l3
	U = l4
	cL = d
	cM = d
	cN = d
	bG = d
	cO = d
	bH = d
	bI = d
	cP = d
	aN = d
x:
	fu = m.G1
	if fu == 2 {
		goto y
	}
	t = d
z:
	fB = m.G1
	if fB == 0 {
		goto A
	}
	bJ = cL
	f = cN
	P = cO
B:
	fD = m.G1
	if fD == 0 {
		goto C
	}
	bK = bJ
	aO = cM
	aP = cP
D:
	fG = m.G1
	if fG == 0 {
		goto E
	}
	c1 = bK
	aS = aO
	c2 = bG
	c3 = bH
	c4 = bI
F:
	c5 = c1
	bM = c2
	bN = c3
	ap = c4
	c6 = aN
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = m.G1
	if fJ == 0 {
		goto H
	}
	aT = c5
	V = c6
I:
	fL = m.G1
	if fL == 0 {
		goto J
	}
	c8 = aT
	c9 = bN
K:
	aq = c8
	da = bM
	aU = c9
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = m.G1
	if fM == 0 {
		goto M
	}
	aV = da
N:
	fO = m.G1
	db = 0
	if base.B2i32(fO == db)|base.B2i32(t == db) != 0 {
		goto O
	}
	aW = aV
P:
	fR = m.G1
	if fR == 0 {
		goto Q
	}
	df = aq
	dg = aW
	dh = aU
R:
	aY = df
	aZ = dg
	a0 = dh
S:
	fT = m.G1
	if fT == 0 {
		goto T
	}
	bP = ap
U:
	fU = m.G1
	if fU == 0 {
		bR = aY
		W = aS
		ac = aZ
		ad = a0
		u = bP
		v = V
		goto l
	}
	bQ = aY
	di = aS
	dj = aZ
	dk = a0
	dl = bP
	dm = V
V:
	fV = m.G1
	if fV == 0 {
		goto W
	}
	dq = di
	dr = dj
X:
	bR = bQ
	W = dq
	ac = dr
	ad = dk
	u = dl
	v = dm
l:
	fX = m.G1
	if fX == 0 {
		goto Y
	}
	a1 = bR
	bS = P
Z:
	f0 = m.G1
	if f0 == 0 {
		goto aa
	}
	ds = bS
ab:
	ar = aa
	dt = a1
	a2 = ds
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = m.G1
	if f1 == 0 {
		goto ad
	}
	a3 = dt
ae:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(t == 1) != 0 {
		goto af
	}
	bT = a3
ag:
	f6 = m.G1
	if f6 == 0 {
		goto ah
	}
	dy = ar
	dz = bT
	dA = a2
ai:
	o = dy
	a4 = dz
	k = dA
aj:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(t == 2) != 0 {
		goto ak
	}
	bW = O
al:
	gQ = m.G1
	if gQ == 0 {
		goto am
	}
	at = bW
an:
	gR = m.G1
	if at != 0 {
		goto ao
	}
	dT = 1
ap:
	if dT != 0 {
		goto aq
	}
	eH = at
ar:
	jm = m.G1
	if jm == 0 {
		goto as
	}
	eJ = eH
	Z = ac
at:
	h = g
	eK = eJ
	cx = a4
	cy = W
	cz = ad
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = m.G1
	if jo == 0 {
		goto av
	}
	by = eK
aw:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(t == 4) != 0 {
		goto ax
	}
	A = cz
ay:
	jt = m.G1
	if jt == 0 {
		goto az
	}
	bA = by
	bB = cx
	cD = cy
aA:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(t == 5) != 0 {
		goto aB
	}
	p = cD
aC:
	jF = m.G1
	if jF == 0 {
		goto aD
	}
	bC = bA
aE:
	jH = m.G1
	if jH == 0 {
		goto aF
	}
	bD = bC
	aL = bB
aG:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(t == 6) != 0 {
		goto aH
	}
	eX = bD
aI:
	jS = m.G1
	if jS == 0 {
		goto aJ
	}
	e0 = eX
	cE = aL
aK:
	jT = m.G1
	if jT == 0 {
		goto aL
	}
	e1 = e0
aM:
	cG = e1
	cH = cE
m:
	jU = m.G1
	if jU == 0 {
		goto aN
	}
	bE = cG
	aM = cH
aO:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(t == 7) != 0 {
		goto aP
	}
	bF = bE
aQ:
	j0 = m.G1
	if j0 == 0 {
		goto aR
	}
	e3 = h
aS:
	j1 = m.G1
	if j1 == 0 {
		goto aT
	}
	e4 = e3
	e5 = bF
	e6 = aM
aU:
	j2 = m.G1
	if j2|p == 0 {
		q = k
		goto a
	}
	e7 = e4
	e8 = e5
	e9 = e6
aV:
	j3 = m.G1
	if j3 == 0 {
		goto aW
	}
	cJ = e
aX:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(t == 8) != 0 {
		goto aY
	}
aZ:
	q = k
a:
	j7 = m.G1
	if j7 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 56
	ff = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(i)))
	fh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(i)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fn = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fo = *(*int32)(unsafe.Add(a, uint32(i)+36))
	fp = *(*int32)(unsafe.Add(a, uint32(i)+40))
	fq = *(*int32)(unsafe.Add(a, uint32(i)+44))
	fr = *(*int32)(unsafe.Add(a, uint32(i)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(i)+52))
	ft = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = fg
	g = ft
	aa = fh
	O = fi
	U = fj
	cL = fk
	cM = fl
	cN = fm
	bG = fn
	cO = fo
	bH = fp
	bI = fq
	cP = fr
	aN = fs
	goto x
b:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = N
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = L
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 56
	m.StepsLeft = b
	return 0
y:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	t = fA
	goto z
A:
	fC = m.G0
	cQ = fC + -64
	m.G0 = cQ
	cR = 0
	bJ = base.B2i32(aa == cR)
	f = cQ
	P = cR
	goto B
C:
	if bJ != 0 {
		q = P
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cS&33562624 != 0 {
		q = P
		goto a
	}
	cT = U*48 + O + 8
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+12)))
	if fE&80 != 0 {
		q = P
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bK = cS
	aO = base.B2i32(fF == 0)
	aP = cT
	goto D
E:
	if aO != 0 {
		bQ = bK
		di = aO
		dj = bG
		dk = bH
		dl = bI
		dm = aN
		goto V
	}
	cU = 0
	ao = g
	cV = cU
	cW = cU
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if fH != 0 {
		goto a2
	}
	cX = 1
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if fI&cX != 0 {
		goto a3
	}
	bL = cV
a4:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aQ = base.B2i32(cY != 136) & base.B2i32(cY != 139)
	if aQ != 0 {
		goto a5
	}
	aR = bL
a6:
	if aQ != 0 {
		goto a7
	}
	ab = cW
a8:
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)+44))
	if cZ != 0 {
		ao = cZ
		cV = aR
		cW = ab
		goto a1
	}
	c0 = base.B2i32(ab == 0)
	if ab == 0 {
		bR = c0
		W = aR
		ac = aQ
		ad = ab
		u = bL
		v = aN
		goto l
	}
	c1 = c0
	aS = aR
	c2 = aQ
	c3 = ab
	c4 = g
	goto F
a2:
	q = 0
	goto a
a3:
	bL = cX
	goto a4
a5:
	aR = 1
	goto a6
a7:
	ab = 1
	goto a8
H:
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	fK = *(*int32)(unsafe.Add(a, uint32(c7)))
	aT = base.B2i32(fK <= 0)
	V = c7
	goto I
J:
	if aT != 0 {
		aY = aT
		aZ = bM
		a0 = bN
		goto S
	}
	c8 = V + 8
	c9 = 0
	goto K
M:
	fN = *(*int32)(unsafe.Add(a, uint32(aq)))
	aV = fN
	goto N
O:
	m.StepsLeft = b - 1
	fP = Fn1801(m, e, aV)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		B = e
		C = g
		D = aa
		E = O
		F = aq
		G = aS
		H = aV
		I = P
		J = aU
		K = ap
		L = V
		N = 0
		goto b
	}
	aW = fP
	goto P
Q:
	if aW == 0 {
		goto a9
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if fS != 1095 {
		q = 0
		goto a
	}
a9:
	dc = aq + 16
	aX = aU + 1
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	de = base.B2i32(aX < dd)
	if aX < dd {
		aq = dc
		da = de
		aU = aX
		goto L
	}
	df = dc
	dg = de
	dh = aX
	goto R
T:
	bO = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	if bO != 0 {
		c5 = aY
		bM = aZ
		bN = a0
		ap = bO
		c6 = V
		goto G
	}
	bP = bO
	goto U
W:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+60))
	do = 0
	dp = base.B2i32(dn == do)
	if dp == do {
		goto ba
	}
bb:
	dq = bQ & 1
	dr = dp
	goto X
ba:
	fW = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if fW == 0 {
		q = P
		goto a
	}
	goto bb
Y:
	fY = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if fY != 0 {
		q = P
		goto a
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a1 = base.B2i32(fZ != 44)
	bS = 0
	goto Z
aa:
	if a1 != 0 {
		o = aa
		a4 = a1
		k = bS
		goto aj
	}
	ds = 0
	goto ab
ad:
	f2 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	a3 = f2
	goto ae
af:
	m.StepsLeft = b - 1
	f4 = Fn2273(m, e, g, a3, O, U)
	a = m.M
	b = m.StepsLeft
	du = 1
	f5 = m.G1
	if f5 == du {
		B = e
		C = g
		D = ar
		E = O
		F = a3
		G = W
		H = ac
		I = a2
		J = ad
		K = u
		L = v
		N = du
		goto b
	}
	bT = f4
	goto ag
ah:
	dv = bT + a2
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	dx = base.B2i32(dw == 44)
	if dw == 44 {
		ar = bU
		dt = dx
		a2 = dv
		goto ac
	}
	dy = bU
	dz = dx
	dA = dv
	goto ai
ak:
	f8 = m.G1
	if f8 == 2 {
		goto bc
	}
	as = O
	ae = o
	dB = d
	dC = d
bd:
	gh = m.G1
	if gh == 2 {
		goto be
	}
	dD = d
bf:
	gp = m.G1
	if gp == 0 {
		goto bg
	}
	w = dB
	Q = dC
	dH = d
	dI = d
	dJ = d
bh:
	gr = m.G1
	if gr == 0 {
		goto bi
	}
	bV = as
bj:
	gA = m.G1
	dQ = 0
	if base.B2i32(gA == dQ)|base.B2i32(dD == dQ) != 0 {
		goto bk
	}
bl:
	gD = m.G1
	if gD == 0 {
		goto bm
	}
	dR = Q
bn:
	af = dR
c:
	gF = m.G1
	if gF == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gP = m.G1
	if gP == 1 {
		B = e
		C = g
		D = o
		E = O
		F = a4
		G = W
		H = ac
		I = k
		J = ad
		K = u
		L = v
		N = 2
		goto b
	}
	bW = dS
	goto al
bc:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 16
	gc = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(a5)))
	ge = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	as = ge
	ae = gd
	dB = gf
	dC = gg
	goto bd
bp:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ae
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = Q
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	dS = 0
	goto n
be:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	dD = gn
	goto bf
bg:
	gq = m.G0
	dE = gq - 32
	m.G0 = dE
	dF = U*48 + as
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+20))))
	w = dE
	Q = 0
	dH = dG & 64
	dI = dF
	dJ = dG
	goto bh
bi:
	if dH != 0 {
		af = Q
		goto c
	}
	dK = 8
	dL = dI + dK
	dM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dN = dM & 1
	if dJ&dK != 0 {
		goto bq
	}
	if dN != 0 {
		af = Q
		goto c
	}
br:
	if dM&3 == 0 {
		goto e
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(as)+20)))
	if gu&64 == 0 {
		goto e
	}
	if U <= 0 {
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	a6 = as + 20
	dO = U
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if gv != gw {
		goto bt
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gx&64 != 0 {
		af = Q
		goto c
	}
e:
	gy = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = gy
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1170
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1093
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	gz = 3
	*(*uint16)(unsafe.Add(a, uint32(w)+24)) = uint16(gz)
	bV = w + 4
	goto bj
bq:
	if dN == 0 {
		af = Q
		goto c
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	gt = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	if gs == gt {
		goto br
	}
	af = Q
	goto c
bt:
	dP = dO - 1
	if dP != 0 {
		a6 = a6 + 48
		dO = dP
		goto bs
	}
	goto e
bk:
	m.StepsLeft = b - 1
	gB = Fn1763(m, bV, ae)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		goto bp
	}
	goto bl
bm:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(w)+24)))
	dR = gE
	goto bn
bo:
	m.G0 = w + 32
	dS = af
	goto n
am:
	if bW == 0 {
		q = k
		goto a
	}
	at = base.B2i32(W == 0)
	goto an
ao:
	dT = gR
	goto ap
aq:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(t == 3) != 0 {
		goto bu
	}
	bx = at
bv:
	jk = m.G1
	if jk == 0 {
		goto bw
	}
	eG = bx
bx:
	eH = eG
	goto ar
bu:
	ag = 0
	gT = m.G1
	if gT == 2 {
		goto by
	}
	dU = ag
	bX = ag
	l = e
	X = aP
	bY = ag
	dV = ag
	a8 = o
	dW = ag
	bZ = d
	b0 = d
	dX = d
bz:
	g9 = m.G1
	if g9 == 2 {
		goto bA
	}
	ah = ag
bB:
	hg = m.G1
	if hg == 0 {
		goto bC
	}
	a9 = dU
	x = dV
	ai = dW
	ba = dX
bD:
	hk = m.G1
	if hk == 0 {
		goto bE
	}
	d1 = bX
	d2 = bZ
bF:
	b1 = a9
	aj = d1
	bb = bY
	R = d2
	ak = b0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = m.G1
	d3 = 0
	if base.B2i32(hl == d3)|base.B2i32(ah == d3) != 0 {
		goto bH
	}
	c = b1
bI:
	ho = m.G1
	if ho == 0 {
		goto bJ
	}
	bc = bb
bK:
	hr = m.G1
	if hr == 0 {
		goto bL
	}
	bd = aj
bM:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(ah == 1) != 0 {
		goto bN
	}
	b7 = bd
bO:
	h2 = m.G1
	if h2 == 0 {
		bj = b7
		bk = bc
		bl = ak
		goto o
	}
	Y = b7
bP:
	h3 = m.G1
	if h3 == 0 {
		goto bQ
	}
	b8 = bc
	av = ak
bR:
	h5 = m.G1
	if h5 == 0 {
		goto bS
	}
	aw = b8
bT:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(ah == 2) != 0 {
		goto bU
	}
	ch = Y
bV:
	iS = m.G1
	if iS == 0 {
		bj = ch
		bk = aw
		bl = av
		goto o
	}
	bh = ch
	bi = aw
bW:
	iT = m.G1
	if iT == 0 {
		goto bX
	}
	en = bi
	eo = av
bY:
	bj = bh
	bk = en
	bl = eo
o:
	iU = m.G1
	if iU == 0 {
		goto bZ
	}
	er = c
	es = R
b0:
	cj = er
	aB = bj
	bn = bk
	bo = es
	bp = bl
b1:
	iV = m.G1
	if iV == 0 {
		goto b2
	}
	ck = cj
	ew = aB
	cl = bn
	cm = bo
	cn = bp
b3:
	iW = m.G1
	if iW == 0 {
		goto b4
	}
	cp = ck
	am = ew
	cq = X
	bq = cl
	br = cm
	bs = cn
p:
	iY = m.G1
	if iY == 0 {
		goto b5
	}
	cr = cp
	bt = cq
b6:
	i0 = m.G1
	if i0 == 0 {
		goto b7
	}
	ct = cr
	bu = l
b8:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(ah == 3) != 0 {
		goto b9
	}
ca:
	i4 = m.G1
	if i4 == 0 {
		goto cb
	}
	ez = ct
cc:
	bv = ez
	cu = bu
q:
	i6 = m.G1
	if i6|am == 0 {
		bw = bv
		goto f
	}
	cv = bv
	cw = am
	eA = cu
	eB = bt
	eC = bq
	eD = br
	eE = bs
cd:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(ah == 4) != 0 {
		goto ce
	}
cf:
	bw = cv
f:
	i9 = m.G1
	if i9 == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jj = m.G1
	if jj == 1 {
		B = e
		C = g
		D = o
		E = at
		F = a4
		G = W
		H = ac
		I = k
		J = ad
		K = u
		L = v
		N = 3
		goto b
	}
	bx = eF
	goto bv
by:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 44
	gX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(r)))
	gZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	g3 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	g4 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	g5 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	g6 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	g7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dU = g0
	bX = g8
	l = gY
	X = gZ
	bY = g1
	dV = g2
	a8 = g7
	dW = g3
	bZ = g4
	b0 = g5
	dX = g6
	goto bz
d:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = aJ
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = aH
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = ba
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 44
	eF = 0
	goto r
bA:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	ah = hf
	goto bB
bC:
	hh = m.G0
	dY = hh - 32
	m.G0 = dY
	hi = *(*int32)(unsafe.Add(a, uint32(l)))
	dZ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hj = int32(*(*int16)(unsafe.Add(a, uint32(dZ)+34)))
	a9 = base.B2i32(hj <= 0)
	x = dY
	ai = hi
	ba = dZ
	goto bD
bE:
	if a9 != 0 {
		ck = a9
		ew = bX
		cl = bY
		cm = bZ
		cn = b0
		goto b3
	}
	d0 = 0
	d1 = d0
	d2 = d0
	goto bF
bH:
	m.StepsLeft = b - 1
	hm = Fn1603(m, ai, 52)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		aC = b1
		aD = aj
		aE = l
		aF = X
		aG = bb
		aH = R
		aI = ak
		aJ = 0
		goto d
	}
	c = hm
	goto bI
bJ:
	if c == 0 {
		cj = c
		aB = aj
		bn = bb
		bo = R
		bp = ak
		goto b1
	}
	an = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	hp = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(hp)
	hq = 168
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hq)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(R)
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d4
	bc = d4
	goto bK
bL:
	if aj != 0 {
		Y = aj
		goto bP
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = hs
	goto bM
bN:
	d5 = 0
	hu = m.G1
	if hu == 2 {
		goto ch
	}
	be = bd
	au = c
	b3 = d5
ci:
	hC = m.G1
	if hC == 2 {
		goto cj
	}
	b4 = d5
ck:
	hJ = m.G1
	d6 = 0
	if base.B2i32(hJ == d6)|base.B2i32(b4 == d6) != 0 {
		goto cl
	}
	y = b3
cm:
	hM = m.G1
	if hM == 0 {
		goto cn
	}
co:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(b4 == 1) != 0 {
		goto cp
	}
cq:
	hP = m.G1
	if hP == 0 {
		goto cr
	}
cs:
	hQ = m.G1
	if hQ == 0 {
		goto ct
	}
s:
	hR = m.G1
	if hR == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ea = 1
	h1 = m.G1
	if h1 == ea {
		aC = c
		aD = bd
		aE = l
		aF = X
		aG = bc
		aH = R
		aI = ak
		aJ = ea
		goto d
	}
	b7 = b6
	goto bO
ch:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 12
	hy = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(b2)))
	hA = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	be = hz
	au = hB
	b3 = hA
	goto ci
t:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = d9
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = be
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = d8
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 12
	b6 = 0
	goto g
cj:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	b4 = hI
	goto ck
cl:
	m.StepsLeft = b - 1
	hK = Fn1603(m, be, 72)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		d8 = b3
		d9 = 0
		goto t
	}
	y = hK
	goto cm
cn:
	if y != 0 {
		goto cs
	}
	if au == 0 {
		goto s
	}
	goto co
cp:
	m.StepsLeft = b - 1
	Fn1583(m, be, au)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	hO = m.G1
	if hO == d7 {
		d8 = y
		d9 = d7
		goto t
	}
	goto cq
cr:
	b6 = y
	goto g
ct:
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = au
	goto s
cu:
	b6 = y
	goto g
bQ:
	eb = *(*int32)(unsafe.Add(a, uint32(Y)))
	h4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b8 = eb
	av = base.B2i32(eb < h4)
	goto bR
bS:
	if av != 0 {
		bh = Y
		bi = b8
		goto bW
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = h6
	goto bT
bU:
	b9 = 0
	h8 = m.G1
	if h8 == 2 {
		goto cv
	}
	z = aw
	n = Y
	ay = c
	ec = b9
	fa = 0
cw:
	ii = m.G1
	if ii == 2 {
		goto cx
	}
	bf = b9
cy:
	ip = m.G1
	if ip == 0 {
		goto cz
	}
	S = ec
	ee = b9
cA:
	ir = m.G1
	if ir == 0 {
		goto cB
	}
	cK = fa
cC:
	iv = m.G1
	ef = 0
	if base.B2i32(iv == ef)|base.B2i32(bf == ef) != 0 {
		goto cD
	}
	al = S
cE:
	iy = m.G1
	if al != 0 {
		goto cF
	}
	eg = 1
cG:
	if eg == 0 {
		az = al
		goto cH
	}
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(bf == 1) != 0 {
		goto cI
	}
cJ:
	iB = m.G1
	iC = m.G1
	if iC != 0 {
		goto cK
	}
	bg = base.B2i32(ay == 0)
cL:
	if bg != 0 {
		goto cM
	}
	ei = 1
cN:
	if ei != 0 {
		goto cO
	}
cP:
	iF = m.G1
	if iF == 0 {
		goto cQ
	}
	ca = bg
	cb = al
u:
	iG = m.G1
	if iG != 0 {
		goto cR
	}
	ej = ca
cS:
	az = ej
cH:
	iH = m.G1
	if iH == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	iR = m.G1
	if iR == 1 {
		aC = c
		aD = Y
		aE = l
		aF = X
		aG = aw
		aH = R
		aI = av
		aJ = 2
		goto d
	}
	ch = cg
	goto bV
cv:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 24
	ic = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(ax)))
	ie = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	kh = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	z = id
	n = ih
	ay = ie
	ec = ig
	fa = kh
	goto cw
i:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = cf
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = z
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ce
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = cK
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 24
	cg = 0
	goto h
cx:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	bf = io
	goto cy
cz:
	ed = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ed << 1
	iq = *(*int32)(unsafe.Add(a, uint32(z)+380))
	S = ed<<5 | 8
	ee = base.B2i32(uint32(iq) <= uint32(n))
	goto cA
cB:
	if ee != 0 {
		goto j
	}
	is = *(*int32)(unsafe.Add(a, uint32(z)+372))
	if uint32(is) <= uint32(n) {
		goto cU
	}
	it = *(*int32)(unsafe.Add(a, uint32(z)+376))
	if uint32(n) < uint32(it) {
		goto j
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(z)+334)))
	if uint32(S) <= uint32(iu) {
		ca = n
		cb = S
		goto u
	}
j:
	cK = base.I64_extend_i32_u(S)
	goto cC
cU:
	if 129 <= uint32(S) {
		goto j
	}
	ca = n
	cb = S
	goto u
cD:
	m.StepsLeft = b - 1
	iw = Fn1604(m, z, n, cK)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		cd = n
		ce = S
		cf = 0
		goto i
	}
	al = iw
	goto cE
cF:
	eg = iy
	goto cG
cI:
	m.StepsLeft = b - 1
	Fn1783(m, z, n)
	a = m.M
	b = m.StepsLeft
	eh = 1
	iA = m.G1
	if iA == eh {
		cd = n
		ce = al
		cf = eh
		goto i
	}
	goto cJ
cK:
	bg = n
	goto cL
cM:
	ei = iB
	goto cN
cO:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(bf == 2) != 0 {
		goto cV
	}
cW:
	goto cP
cV:
	m.StepsLeft = b - 1
	Fn1583(m, z, ay)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		cd = bg
		ce = al
		cf = 2
		goto i
	}
	goto cW
cQ:
	cg = 0
	goto h
cR:
	ej = cb
	goto cS
cT:
	ek = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ek + 1
	cc = az + ek<<4
	*(*int32)(unsafe.Add(a, uint32(cc+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(cc+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(cc+8))) = ay
	cg = az
	goto h
bX:
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi + 1
	ci = bh + bi<<4
	*(*int32)(unsafe.Add(a, uint32(ci+20))) = 0
	el = ci + 12
	*(*int64)(unsafe.Add(a, uint32(el))) = 0
	em = ci + 8
	*(*int32)(unsafe.Add(a, uint32(em))) = c
	en = em
	eo = el
	goto bY
bZ:
	bm = R + 1
	ep = int32(*(*int16)(unsafe.Add(a, uint32(ba)+34)))
	eq = base.B2i32(bm < ep)
	if bm < ep {
		b1 = eq
		aj = bj
		bb = bk
		R = bm
		ak = bl
		goto bG
	}
	er = eq
	es = bm
	goto b0
b2:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+83)))
	eu = base.B2i32(et == 0)
	if et == 0 {
		cp = cj
		am = aB
		cq = eu
		bq = bn
		br = bo
		bs = bp
		goto p
	}
	ev = 0
	if aB != 0 {
		cv = ev
		cw = aB
		eA = l
		eB = eu
		eC = bn
		eD = bo
		eE = bp
		goto cd
	}
	bw = ev
	goto f
b4:
	co = 0
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+83)))
	iX = base.B2i32(ex == co)
	if ex == co {
		cp = ck
		am = co
		cq = iX
		bq = cl
		br = cm
		bs = cn
		goto p
	}
	bw = 0
	goto f
b5:
	iZ = *(*int32)(unsafe.Add(a, uint32(l)+40))
	cr = 0
	bt = iZ
	goto b6
b7:
	if bt != 0 {
		bv = cr
		cu = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = am
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1154
	cs = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+24)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	if a8 == ey {
		bv = cs
		cu = l
		goto q
	}
	ct = cs
	bu = x + 4
	goto b8
b9:
	m.StepsLeft = b - 1
	i2 = Fn1763(m, bu, a8)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		aC = ct
		aD = am
		aE = bu
		aF = bt
		aG = bq
		aH = br
		aI = bs
		aJ = 3
		goto d
	}
	goto ca
cb:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+24)))
	ez = i5
	goto cc
ce:
	m.StepsLeft = b - 1
	Fn1783(m, ai, cw)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		aC = cv
		aD = cw
		aE = eA
		aF = eB
		aG = eC
		aH = eD
		aI = eE
		aJ = 4
		goto d
	}
	goto cf
cg:
	m.G0 = x + 32
	eF = bw
	goto r
bw:
	jl = base.B2i32(bx == 0)
	if bx == 0 {
		q = k
		goto a
	}
	eG = jl
	goto bx
as:
	jn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eI = jn | 16777216
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eI
	eJ = eI
	Z = k + 1
	goto at
av:
	jp = *(*int32)(unsafe.Add(a, uint32(e)))
	by = jp
	goto aw
ax:
	eL = 0
	m.StepsLeft = b - 1
	jr = Fn2230(m, by, o, eL, eL)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		B = e
		C = h
		D = o
		E = by
		F = cx
		G = cy
		H = Z
		I = k
		J = cz
		K = u
		L = v
		N = 4
		goto b
	}
	A = jr
	goto ay
az:
	eM = -1
	eN = 1
	if A != 0 {
		goto cX
	}
cY:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eT
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eT
	jA = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = jA
	bz = h
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	if cC != 0 {
		bz = cC
		goto cZ
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = jB
	bA = f + 8
	bB = cC
	cD = bz
	goto aA
cX:
	T = A
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ju & -4
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	switch jv - 168 {
	case 0:
	default:
	case 4:
		goto c1
	}
k:
	jz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	Fn2268(m, jz, eM, eN)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if eS != 0 {
		T = eS
		goto c0
	}
	goto cY
c1:
	cA = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cA == 0 {
		goto k
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cA)))
	if jw <= 0 {
		goto k
	}
	cB = 8
	eO = cA
	eP = 0
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cB+eO)))
	m.StepsLeft = b - 1
	Fn2268(m, jx, eM, eN)
	a = m.M
	b = m.StepsLeft
	eQ = eP + 1
	eR = *(*int32)(unsafe.Add(a, uint32(T)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eQ < jy {
		cB = cB + 16
		eO = eR
		eP = eQ
		goto c2
	}
	goto k
aB:
	m.StepsLeft = b - 1
	jD = Fn2439(m, bA, A)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		B = e
		C = h
		D = o
		E = bA
		F = bB
		G = cD
		H = Z
		I = k
		J = A
		K = u
		L = v
		N = 5
		goto b
	}
	p = jD
	goto aC
aD:
	jG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bC = jG
	goto aE
aF:
	if bC != 0 {
		e0 = bC
		cE = bB
		goto aK
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if jI != 50 {
		goto v
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if jJ&16 == 0 {
		goto v
	}
	eU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	eV = 32
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = jK | eV
	eW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	jL = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = jL | eV
v:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+60))
	jM = base.B2i32(aK == 0)
	if aK == 0 {
		cG = jM
		cH = aK
		goto m
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = jN
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 1154
	jO = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(jO)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = e
	bD = f + 36
	aL = aK
	goto aG
aH:
	m.StepsLeft = b - 1
	jQ = Fn1763(m, bD, p)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		B = e
		C = h
		D = o
		E = bD
		F = aL
		G = p
		H = Z
		I = k
		J = A
		K = u
		L = v
		N = 6
		goto b
	}
	eX = jQ
	goto aI
aJ:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+56)))
	eZ = base.B2i32(eY == 0)
	if eY == 0 {
		e7 = h
		e8 = eZ
		e9 = aL
		goto aV
	}
	cG = eZ
	cH = aL
	goto m
aL:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if cF != 0 {
		e4 = h
		e5 = cF
		e6 = cE
		goto aU
	}
	e1 = cF
	goto aM
aN:
	jV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e2 = jV&8 + h
	jW = *(*int32)(unsafe.Add(a, uint32(e2)+28))
	bE = jW
	aM = e2
	goto aO
aP:
	m.StepsLeft = b - 1
	jY = Fn2187(m, e, bE, p)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		B = e
		C = h
		D = o
		E = bE
		F = aM
		G = p
		H = Z
		I = k
		J = A
		K = u
		L = v
		N = 7
		goto b
	}
	bF = jY
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = bF
	cI = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if cI != 0 {
		h = cI
		eK = bF
		cx = aM
		cy = p
		cz = A
		goto au
	}
	e3 = cI
	goto aS
aT:
	q = Z
	goto a
aW:
	j4 = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = j4
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1583(m, cJ, p)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		B = cJ
		C = e7
		D = o
		E = e8
		F = e9
		G = p
		H = Z
		I = k
		J = A
		K = u
		L = v
		N = 8
		goto b
	}
	goto aZ
a0:
	m.G0 = f - -64
	m.StepsLeft = b
	return q
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var L, fC, fD, fE, fF, fG, E, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, c, l, J, B, cR, cb, cS, Q, cT int32
	var cU, cV, cW, N, cX, an, cY, fX, fY, fZ, f0, f1, f2, f3, k, f4 int32
	var cc, cZ, c0, c1, f5, f6, cd, b, f, e, h, g, ce, f7, c2, f8 int32
	var c3, c4, bv, ay, cf, f9, ga, bw, O, gb, bx, gc, gd, by, ge, gf int32
	var gg, aV, aW, gh, c5, gi, gj, c6, c7, gk, gl, gm, aX, aY, gn, c8 int32
	var gp, gq, c9, da, gr, gs, gt, aZ, a0, gu, gv, gw, db, bz, gx, gy int32
	var a1, gz, dc, gA, dd, gB, gC, cg, gD, de, gE, df, dg, az, dh, di int32
	var dj, dk, bA, ao, ap, gF, gG, ch, ci, gH, gI, aA, ac, j, gJ, gK int32
	var bB, i, gL, bC, dl, gM, dm, gN, cj, gO, dn, do, bD, dp, dq, gP int32
	var dr, ds, dt, du, dv, dw, gQ, dx, dy, dz, F, D, bE, ck, gR, gS int32
	var gT, a2, a3, gU, dA, gV, gW, gX, cl, gY, dB, gZ, dC, g0, aB, dD int32
	var dE, dF, dG, dH, g1, dI, g2, g3, bF, a4, a5, g4, dJ, g5, g6, g7 int32
	var cm, g8, bG, g9, dK, aC, dL, dM, dN, dO, a6, ha, dP, hb, bH, a7 int32
	var hc, dQ, hd, he, hf, cn, hg, bI, hh, dR, aD, dS, co, a8, hi, dT int32
	var hj, hk, hl, a9, ba, hm, dU, hn, ho, hp, cp, hq, dV, hr, dW, hs int32
	var aE, dX, dY, dZ, d0, d1, ht, d2, hu, hv, bJ, aF, bb, hw, d3, hx int32
	var hy, hz, cq, hA, bK, hB, d4, aG, d5, d6, bc, aH, aq, hC, hD, bd int32
	var hE, d7, d8, cr, be, hF, bf, hG, d9, ea, eb, ec, ed, aI, T, ad int32
	var U, R, hH, bg, hI, hJ, hK, bL, bM, hL, hM, hN, ee, ef, hO, hP int32
	var eg, hQ, ae, aJ, ar, bN, hR, eh, hS, aK, aL, hT, ei, hU, ej, hV int32
	var hW, cs, hX, bO, hY, hZ, bh, ek, bP, bQ, h0, h1, bi, h2, el, h3 int32
	var h4, em, en, eo, ct, cu, h5, h6, h7, h8, as, bR, aM, h9, ep, ia int32
	var ib, bj, aN, aO, ic, eq, id, er, ie, ig, cv, ih, bS, ii, ij, bk int32
	var es, cw, cx, ik, il, bT, im, in, C, at, G, au, I, io, ip, et int32
	var bU, af, bl, iq, ir, bm, is, eu, it, ev, iu, iv, cy, iw, ew, ix int32
	var ex, iy, bn, ey, ez, eA, eB, iz, bo, iA, eC, iB, eD, iC, eE, eF int32
	var eG, cz, V, av, iD, bV, iE, iF, bp, ag, iG, eH, iH, iI, iJ, cA int32
	var iK, eI, iL, eJ, iM, aP, eK, eL, eM, eN, bq, iN, bW, eO, eP, bX int32
	var cB, iO, cC, iP, iQ, cD, iR, eQ, eR, aw, W, iS, iT, eS, bY, aQ int32
	var ah, iU, eT, iV, iW, iX, cE, iY, cF, iZ, eU, i0, aR, eV, eW, eX int32
	var eY, eZ, i1, e0, i2, e1, i3, bZ, aS, cG, i4, b0, i5, e2, i6, i7 int32
	var cH, i8, b1, e3, i9, cI, ja, br, e4, e5, b2, e6, e7, jb, jc, bs int32
	var jd, e8, e9, cJ, cK, cL, cM, je, fa, fb, cN, X, Y, Z, aa, jf int32
	var fc, fd, ab, fe, ff, jg, fg, fh, fi, jh, fj, fk, fl, aT, aU, K int32
	var P, ji, jj, jk, jl, b3, jm, jn, jo, jp, b4, jq, fm, fn, fo, fp int32
	var ax, ai, aj, S, ak, al, am, jr, b5, js, fq, jt, b6, bt, ju, fr int32
	var jv, fs, jw, jx, cO, jy, b7, jz, ft, bu, fu, fv, fw, cP, b8, jA int32
	var jB, fx, cQ, jC, jD, b9, ca, fy, fz, jE, jF, jG, jH, jI, jJ, fA int32
	var jK, n, o, p, q, r, s, t, u, v, w, x, y, z, A, jL int32
	var jM, jN, jO, jP, jQ, H, jR, jS, jT int32
	var fB int64
	L = 0
	fC = m.G1
	if fC == 2 {
		goto m
	}
	c = l0
	l = l1
	J = l2
	B = l3
	cR = L
	cb = L
	cS = L
	Q = L
	cT = L
	cU = L
	cV = L
	cW = L
	N = L
	cX = L
	an = L
	cY = L
n:
	fX = m.G1
	if fX == 2 {
		goto o
	}
	k = L
p:
	f4 = m.G1
	if f4 == 0 {
		goto q
	}
	cd = cR
	b = cS
	f = cT
	e = cU
	h = cV
	g = cW
	ce = cY
r:
	f7 = m.G1
	if f7 == 0 {
		goto s
	}
	bv = cd
	ay = cb
	cf = cX
t:
	f9 = m.G1
	if f9 == 0 {
		goto u
	}
	bw = bv
	O = cf
v:
	gb = m.G1
	if gb == 0 {
		goto w
	}
	bx = bw
x:
	gc = m.G1
	if gc == 0 {
		goto y
	}
	by = bx
z:
	ge = m.G1
	if ge == 0 {
		goto A
	}
	aV = by
	aW = ay
B:
	gh = m.G1
	c5 = 0
	if base.B2i32(gh == c5)|base.B2i32(k == c5) != 0 {
		goto C
	}
D:
	gj = m.G1
	if gj == 0 {
		aA = aV
		ac = aW
		j = O
		goto f
	}
	c6 = aV
	c7 = aW
E:
	gk = m.G1
	if gk == 0 {
		goto F
	}
	aX = c6
	aY = c7
G:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(k == 1) != 0 {
		goto H
	}
I:
	gq = m.G1
	if gq == 0 {
		aA = aX
		ac = aY
		j = O
		goto f
	}
	c9 = aX
	da = aY
J:
	gr = m.G1
	if gr == 0 {
		goto K
	}
	aZ = c9
	a0 = da
L:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(k == 2) != 0 {
		goto M
	}
N:
	gw = m.G1
	if gw == 0 {
		bA = aZ
		ao = a0
		ap = O
		goto h
	}
	db = aZ
	bz = a0
O:
	gx = m.G1
	if gx == 0 {
		goto P
	}
	a1 = db
Q:
	gz = m.G1
	if a1 != 0 {
		goto R
	}
	dc = 1
S:
	if dc != 0 {
		goto T
	}
	de = a1
U:
	gE = m.G1
	if gE == 0 {
		goto V
	}
	di = de
	dj = bz
	dk = O
W:
	bA = di
	ao = dj
	ap = dk
h:
	gF = m.G1
	if gF == 0 {
		goto X
	}
	ci = bA
Y:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(k == 4) != 0 {
		goto Z
	}
aa:
	aA = ci
	ac = ao
	j = ap
f:
	gJ = m.G1
	if gJ == 0 {
		goto ab
	}
	bB = J
	i = an
ac:
	gL = m.G1
	if gL == 0 {
		goto ad
	}
	F = bB
	D = aA
	bE = ac
	ck = Q
ae:
	gR = m.G1
	if gR == 0 {
		goto af
	}
	a2 = bE
	a3 = ck
ag:
	gU = m.G1
	if a2 != 0 {
		goto ah
	}
	dA = 1
ai:
	if dA != 0 {
		goto aj
	}
	dB = a2
ak:
	gZ = m.G1
	if gZ == 0 {
		goto al
	}
	dE = dB
	dF = N
am:
	dG = dE
	dH = dF
an:
	g1 = m.G1
	if g1 == 0 {
		goto ao
	}
	bF = dG
	a4 = a3
	a5 = dH
ap:
	g4 = m.G1
	if a5 != 0 {
		goto aq
	}
	dJ = 1
ar:
	if dJ != 0 {
		goto as
	}
	bG = bF
at:
	g9 = m.G1
	if g9 == 0 {
		goto au
	}
	dM = bG
	dN = a5
av:
	dO = dM
	a6 = dN
aw:
	ha = m.G1
	if ha == 0 {
		goto ax
	}
	bH = dO
	a7 = a4
ay:
	hc = m.G1
	if a7 != 0 {
		goto az
	}
	dQ = 1
aA:
	if dQ != 0 {
		goto aB
	}
	bI = bH
aC:
	hh = m.G1
	if hh == 0 {
		goto aD
	}
	dS = bI
	co = a7
	a8 = a6
aE:
	hi = m.G1
	if hi == 0 {
		goto aF
	}
	a9 = dS
	ba = co
aG:
	hm = m.G1
	if a9 != 0 {
		goto aH
	}
	dU = 1
aI:
	if dU != 0 {
		goto aJ
	}
	dV = a9
aK:
	hr = m.G1
	if hr == 0 {
		goto aL
	}
	dY = dV
	dZ = a8
aM:
	d0 = dY
	d1 = dZ
aN:
	ht = m.G1
	if ht == 0 {
		goto aO
	}
	bJ = d0
	aF = ba
	bb = d1
aP:
	hw = m.G1
	if bb != 0 {
		goto aQ
	}
	d3 = 1
aR:
	if d3 != 0 {
		goto aS
	}
	bK = bJ
aT:
	hB = m.G1
	if hB == 0 {
		goto aU
	}
	d5 = bK
	d6 = bb
aV:
	bc = d5
	aH = aF
	aq = d6
g:
	hC = m.G1
	if hC == 0 {
		goto aW
	}
	eb = D
	ec = bc
	ed = aH
aX:
	aI = F
	T = eb
	ad = ec
	U = ed
	R = aq
d:
	hH = m.G1
	if hH != 0 {
		goto aY
	}
	bg = l - 1
aZ:
	hI = m.G1
	if hI == 0 {
		goto a0
	}
	bL = bg
	bM = ad
a1:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(k == 10) != 0 {
		goto a2
	}
a3:
	hN = m.G1
	if hN == 0 {
		C = bL
		at = T
		G = bM
		au = U
		I = R
		goto b
	}
	ee = bL
	ef = bM
a4:
	hO = m.G1
	if hO == 0 {
		goto a5
	}
	ae = ee
	aJ = T
	ar = ef
	bN = U
a6:
	hR = m.G1
	if hR == 0 {
		goto a7
	}
	aK = bN
	aL = R
a8:
	hT = m.G1
	if aL != 0 {
		goto a9
	}
	ei = 1
ba:
	if ei != 0 {
		goto bb
	}
	bO = aJ
bc:
	hY = m.G1
	if hY == 0 {
		goto bd
	}
	ek = bO
	bP = aK
	bQ = aL
be:
	h0 = m.G1
	if h0 == 0 {
		goto bf
	}
	bi = ek
bg:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(k == 12) != 0 {
		goto bh
	}
bi:
	h4 = m.G1
	if h4 == 0 {
		C = ae
		at = bi
		G = ar
		au = bP
		I = bQ
		goto b
	}
	em = ae
	en = bi
	eo = ar
	ct = bP
	cu = bQ
bj:
	h5 = m.G1
	if h5 == 0 {
		goto bk
	}
	as = em
	bR = en
	aM = eo
bl:
	h9 = m.G1
	if h9 == 0 {
		goto bm
	}
	bj = bR
	aN = ct
	aO = cu
bn:
	ic = m.G1
	if aO != 0 {
		goto bo
	}
	eq = 1
bp:
	if eq != 0 {
		goto bq
	}
	bS = bj
br:
	ii = m.G1
	if ii == 0 {
		goto bs
	}
	es = bS
	cw = aN
	cx = aO
bt:
	ik = m.G1
	if ik == 0 {
		goto bu
	}
	bT = es
bv:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(k == 14) != 0 {
		goto bw
	}
bx:
	C = as
	at = bT
	G = aM
	au = cw
	I = cx
b:
	io = m.G1
	if io == 0 {
		goto by
	}
	bU = l
	af = at
	bl = au
bz:
	iq = m.G1
	if iq == 0 {
		goto bA
	}
	bm = bU
bB:
	is = m.G1
	if bm != 0 {
		goto bC
	}
	eu = 1
bD:
	if eu != 0 {
		goto bE
	}
	ew = bm
bF:
	ix = m.G1
	if ix == 0 {
		goto bG
	}
	ey = ew
	ez = af
bH:
	eA = ey
	eB = ez
bI:
	iz = m.G1
	if iz == 0 {
		goto bJ
	}
	eE = eA
	eF = eB
	eG = bl
bK:
	cz = eE
	V = eF
	av = eG
i:
	iD = m.G1
	if iD != 0 {
		goto bL
	}
	bV = base.B2i32(B == 0)
bM:
	iE = m.G1
	if iE == 0 {
		goto bN
	}
	bp = bV
	ag = h
bO:
	iG = m.G1
	if bp != 0 {
		goto bP
	}
	eH = 1
bQ:
	if eH != 0 {
		goto bR
	}
	eI = bp
bS:
	iL = m.G1
	if iL == 0 {
		goto bT
	}
	eL = eI
	eM = B
bU:
	eN = eL
	bq = eM
bV:
	iN = m.G1
	if iN == 0 {
		goto bW
	}
	bX = eN
	cB = V
bX:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(k == 17) != 0 {
		goto bY
	}
	cD = cB
bZ:
	iR = m.G1
	if iR == 0 {
		e9 = bX
		cJ = bq
		cK = cD
		cL = av
		cM = ag
		goto b0
	}
	eQ = bX
	eR = bq
	aw = cD
	W = ag
b1:
	iS = m.G1
	if iS == 0 {
		goto b2
	}
	bY = eQ
	aQ = eR
	ah = av
b3:
	iU = m.G1
	if ah != 0 {
		goto b4
	}
	eT = 1
b5:
	if eT != 0 {
		goto b6
	}
	cF = bY
b7:
	iZ = m.G1
	if iZ == 0 {
		goto b8
	}
	eW = cF
	eX = aw
b9:
	eY = eW
	eZ = eX
ca:
	i1 = m.G1
	if i1 == 0 {
		goto cb
	}
	bZ = eY
	aS = aQ
	cG = eZ
cc:
	i4 = m.G1
	if i4 == 0 {
		goto cd
	}
	b0 = cG
ce:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(k == 19) != 0 {
		goto cf
	}
	cH = bZ
cg:
	i8 = m.G1
	if i8 == 0 {
		cN = cH
		X = aS
		Y = b0
		Z = ah
		aa = W
		goto j
	}
	b1 = cH
	e3 = b0
ch:
	i9 = m.G1
	if i9 == 0 {
		goto ci
	}
	e4 = b1
	e5 = aS
	b2 = e3
	e6 = ah
	e7 = W
cj:
	jb = m.G1
	if jb == 0 {
		goto ck
	}
	e8 = e4
cl:
	e9 = e8
	cJ = e5
	cK = b2
	cL = e6
	cM = e7
b0:
	je = m.G1
	if je == 0 {
		goto cm
	}
	fb = e9
cn:
	cN = fb
	X = cJ
	Y = cK
	Z = cL
	aa = cM
j:
	jf = m.G1
	if jf == 0 {
		goto co
	}
	K = cN
	P = g
cp:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(k == 20) != 0 {
		goto cq
	}
cr:
	jk = m.G1
	if jk == 0 {
		goto cs
	}
	b3 = c
ct:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(k == 21) != 0 {
		goto cu
	}
cv:
	jo = m.G1
	if jo == 0 {
		goto cw
	}
	fp = b3
cx:
	ax = fp
	ai = K
	aj = X
	S = Y
	ak = Z
	al = aa
	am = P
c:
	jr = m.G1
	if jr != 0 {
		goto cy
	}
	b5 = base.B2i32(j == 0)
cz:
	js = m.G1
	if js == 0 {
		goto cA
	}
	b6 = b5
	bt = ai
cB:
	ju = m.G1
	if bt != 0 {
		goto cC
	}
	fr = 1
cD:
	if fr != 0 {
		goto cE
	}
	b7 = b6
cF:
	jz = m.G1
	if jz == 0 {
		goto cG
	}
	fv = b7
	fw = bt
cH:
	cP = fv
	b8 = fw
k:
	jA = m.G1
	jB = m.G1
	if jB != 0 {
		goto cI
	}
	fx = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	jD = *(*int32)(unsafe.Add(a, uint32(cQ)+68))
	b9 = cQ
	ca = fx - ce
	fy = base.B2i32(fx <= jC+jD)
cJ:
	if fy != 0 {
		goto cK
	}
	fz = 1
cL:
	if fz != 0 {
		goto cM
	}
cN:
	jH = m.G1
	if jH == 0 {
		goto cO
	}
cP:
	fA = S
cQ:
	jK = m.G1
	if jK == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + -64
	fG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	fI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fN = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fO = *(*int32)(unsafe.Add(a, uint32(E)+32))
	fP = *(*int32)(unsafe.Add(a, uint32(E)+36))
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(E)+44))
	fS = *(*int32)(unsafe.Add(a, uint32(E)+48))
	fT = *(*int32)(unsafe.Add(a, uint32(E)+52))
	fU = *(*int32)(unsafe.Add(a, uint32(E)+56))
	fV = *(*int32)(unsafe.Add(a, uint32(E)+60))
	fW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = fH
	l = fW
	J = fI
	B = fJ
	cR = fK
	cb = fM
	cS = fL
	Q = fN
	cT = fO
	cU = fP
	cV = fQ
	cW = fR
	N = fS
	cX = fT
	an = fU
	cY = fV
	goto n
a:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = A
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = ce
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - -64
	m.StepsLeft = d
	return 0
o:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	k = f3
	goto p
q:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cc)+64))
	c0 = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(cc)+64)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+16)))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cd = base.B2i32(l != 2)
	b = f6
	f = cc
	e = c1
	h = c0
	g = f5
	ce = cZ
	goto r
s:
	if cd == 0 {
		goto cS
	}
	c3 = cb
cT:
	c4 = 0
	bv = base.B2i32(J <= c4)
	ay = c3
	cf = c4
	goto t
cS:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	f8 = base.B2i32(c2 == 91)
	if c2 == 91 {
		fA = 0
		goto cQ
	}
	c3 = f8
	goto cT
u:
	if bv != 0 {
		bA = bv
		ao = ay
		ap = cf
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = base.B2i32(g != 90)
	O = ga
	goto v
w:
	if bw != 0 {
		db = bw
		bz = ay
		goto O
	}
	bx = base.B2i32(l != 2)
	goto x
y:
	if bx != 0 {
		c9 = bx
		da = ay
		goto J
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	by = base.B2i32(gd != 87)
	goto z
A:
	if by != 0 {
		c6 = by
		c7 = ay
		goto E
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aV = gf
	aW = gg
	goto B
C:
	m.StepsLeft = d - 1
	Fn2460(m, c, 56, aV, J, aW, h)
	a = m.M
	d = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		n = c
		o = l
		p = J
		q = B
		r = aV
		s = aW
		t = Q
		u = e
		v = h
		w = g
		x = N
		y = O
		z = an
		A = 0
		goto a
	}
	goto D
F:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aX = gl
	aY = gm
	goto G
H:
	m.StepsLeft = d - 1
	Fn2460(m, c, 58, aX, J, aY, h)
	a = m.M
	d = m.StepsLeft
	c8 = 1
	gp = m.G1
	if gp == c8 {
		n = c
		o = l
		p = J
		q = B
		r = aX
		s = aY
		t = Q
		u = e
		v = h
		w = g
		x = N
		y = O
		z = an
		A = c8
		goto a
	}
	goto I
K:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aZ = gs
	a0 = gt
	goto L
M:
	m.StepsLeft = d - 1
	Fn2460(m, c, 55, aZ, J, a0, h)
	a = m.M
	d = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		n = c
		o = l
		p = J
		q = B
		r = aZ
		s = a0
		t = Q
		u = e
		v = h
		w = g
		x = N
		y = O
		z = an
		A = 2
		goto a
	}
	goto N
P:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = base.B2i32(O < gy)
	goto Q
R:
	dc = gz
	goto S
T:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(k == 3) != 0 {
		goto cU
	}
	cg = a1
cV:
	gD = m.G1
	if gD == 0 {
		goto cW
	}
	de = cg
	goto U
cU:
	dd = 1
	m.StepsLeft = d - 1
	gB = Fn1777(m, b, 60, J, h, dd)
	a = m.M
	d = m.StepsLeft
	gC = m.G1
	if gC == dd {
		n = c
		o = l
		p = J
		q = B
		r = a1
		s = bz
		t = Q
		u = e
		v = h
		w = g
		x = N
		y = O
		z = an
		A = 3
		goto a
	}
	cg = gB
	goto cV
cW:
	bA = cg
	ao = bz
	ap = 0
	goto h
V:
	df = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O + df
	dg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	az = dg + O*20
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(az))) = 60
	di = az
	dj = dg
	dk = dh
	goto W
X:
	gG = base.B2i32(l != 1)
	if l != 1 {
		aA = gG
		ac = ao
		j = ap
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if ch != 0 {
		aA = ch
		ac = ao
		j = ap
		goto f
	}
	ci = ch
	goto Y
Z:
	m.StepsLeft = d - 1
	Fn2456(m, c, 0)
	a = m.M
	d = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		n = c
		o = l
		p = J
		q = B
		r = ci
		s = ao
		t = Q
		u = e
		v = h
		w = g
		x = N
		y = ap
		z = an
		A = 4
		goto a
	}
	goto aa
ab:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bB = base.B2i32(J == 0)
	i = gK
	goto ac
ad:
	if bB != 0 {
		aI = bB
		T = aA
		ad = ac
		U = Q
		R = N
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	gM = base.B2i32(bC != dl)
	if bC != dl {
		aI = gM
		T = bC
		ad = ac
		U = Q
		R = N
		goto d
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gN = base.B2i32(dm != 90)
	if dm != 90 {
		aI = gN
		T = bC
		ad = ac
		U = Q
		R = N
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if cj == 0 {
		goto cX
	}
	do = cj - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(do)
	bD = f + 132
	dp = do & 255
	dq = *(*int32)(unsafe.Add(a, uint32(bD+dp<<2)))
	if dp != 0 {
		goto cY
	}
	gP = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dr = gP
	ds = dq
	dt = bD
cZ:
	du = dr + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = du
	dx = du
	dy = ds
	dz = dt
c0:
	F = dx
	D = dy
	bE = base.B2i32(l != 2)
	ck = dz
	goto ae
cY:
	dv = 2
	dw = cj - dv
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(dw)
	gQ = *(*int32)(unsafe.Add(a, uint32(bD+dw&255<<(uint(dv)%32))))
	dx = gQ
	dy = dq
	dz = bD
	goto c0
cX:
	gO = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dn = gO + 1
	dr = dn
	ds = dn
	dt = Q
	goto cZ
af:
	if bE != 0 {
		dS = bE
		co = ck
		a8 = N
		goto aE
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a2 = base.B2i32(i < gT)
	a3 = gS
	goto ag
ah:
	dA = gU
	goto ai
aj:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(k == 5) != 0 {
		goto c1
	}
	cl = a2
c2:
	gY = m.G1
	if gY == 0 {
		dG = cl
		dH = N
		goto an
	}
	dB = cl
	goto ak
c1:
	m.StepsLeft = d - 1
	gW = Fn1777(m, b, 136, a3, D, 0)
	a = m.M
	d = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		n = c
		o = l
		p = F
		q = B
		r = D
		s = a2
		t = a3
		u = e
		v = h
		w = g
		x = N
		y = j
		z = i
		A = 5
		goto a
	}
	cl = gW
	goto c2
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	dC = i * 20
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aB = dC + g0
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aB))) = 136
	dE = aB
	dF = dC
	goto am
ao:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bF = dI
	a4 = g3
	a5 = base.B2i32(dI < g2)
	goto ap
aq:
	dJ = g4
	goto ar
as:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(k == 6) != 0 {
		goto c3
	}
	cm = bF
c4:
	g8 = m.G1
	if g8 == 0 {
		dO = cm
		a6 = a5
		goto aw
	}
	bG = cm
	goto at
c3:
	m.StepsLeft = d - 1
	g6 = Fn1777(m, b, 136, a4, F, 0)
	a = m.M
	d = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		n = c
		o = l
		p = F
		q = B
		r = D
		s = bF
		t = a4
		u = e
		v = h
		w = g
		x = a5
		y = j
		z = i
		A = 6
		goto a
	}
	cm = g6
	goto c4
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG + 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aC = dK + bG*20
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = dL
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aC))) = 136
	dM = aC
	dN = dK
	goto av
ax:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bH = dP
	a7 = base.B2i32(dP < hb)
	goto ay
az:
	dQ = hc
	goto aA
aB:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(k == 7) != 0 {
		goto c5
	}
	cn = bH
c6:
	hg = m.G1
	if hg == 0 {
		bc = cn
		aH = a7
		aq = a6
		goto g
	}
	bI = cn
	goto aC
c5:
	m.StepsLeft = d - 1
	he = Fn1777(m, b, 58, F, h, D)
	a = m.M
	d = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		n = c
		o = l
		p = F
		q = B
		r = D
		s = bH
		t = a7
		u = e
		v = h
		w = g
		x = a6
		y = j
		z = i
		A = 7
		goto a
	}
	cn = he
	goto c6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI + 1
	dR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aD = dR + bI*20
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aD))) = 58
	bc = aD
	aH = dR
	aq = a6
	goto g
aF:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hj = base.B2i32(dT == 0)
	if dT == 0 {
		bc = hj
		aH = co
		aq = a8
		goto g
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a9 = base.B2i32(i < hl)
	ba = hk
	goto aG
aH:
	dU = hm
	goto aI
aJ:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(k == 8) != 0 {
		goto c7
	}
	cp = a9
c8:
	hq = m.G1
	if hq == 0 {
		d0 = cp
		d1 = a8
		goto aN
	}
	dV = cp
	goto aK
c7:
	m.StepsLeft = d - 1
	ho = Fn1777(m, b, 136, ba, D, 0)
	a = m.M
	d = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		n = c
		o = l
		p = F
		q = B
		r = D
		s = a9
		t = ba
		u = e
		v = h
		w = g
		x = a8
		y = j
		z = i
		A = 8
		goto a
	}
	cp = ho
	goto c8
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	dW = i * 20
	hs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aE = dW + hs
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(aE))) = 136
	dY = aE
	dZ = dW
	goto aM
aO:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = d2
	aF = hv
	bb = base.B2i32(d2 < hu)
	goto aP
aQ:
	d3 = hw
	goto aR
aS:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(k == 9) != 0 {
		goto c9
	}
	cq = bJ
da:
	hA = m.G1
	if hA == 0 {
		bc = cq
		aH = aF
		aq = bb
		goto g
	}
	bK = cq
	goto aT
c9:
	m.StepsLeft = d - 1
	hy = Fn1777(m, b, 58, aF, h, D)
	a = m.M
	d = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		n = c
		o = l
		p = F
		q = B
		r = D
		s = bJ
		t = aF
		u = e
		v = h
		w = g
		x = bb
		y = j
		z = i
		A = 9
		goto a
	}
	cq = hy
	goto da
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aG = d4 + bK*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = 58
	d5 = aG
	d6 = d4
	goto aV
aW:
	hD = base.B2i32(D == 0)
	if D == 0 {
		cr = hD
		be = aH
		goto l
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	hE = base.B2i32(7 < uint32(bd))
	if 7 < uint32(bd) {
		cr = bd
		be = hE
		goto l
	}
	d7 = bd + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(d7)
	d8 = f + bd<<2
	*(*int32)(unsafe.Add(a, uint32(d8)+132)) = D
	cr = d8
	be = d7
l:
	hF = base.B2i32(F == 0)
	if F == 0 {
		aI = F
		T = hF
		ad = cr
		U = be
		R = aq
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	hG = base.B2i32(7 < uint32(bf))
	if 7 < uint32(bf) {
		aI = F
		T = bf
		ad = hG
		U = be
		R = aq
		goto d
	}
	d9 = bf + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(d9)
	ea = f + bf<<2
	*(*int32)(unsafe.Add(a, uint32(ea)+132)) = F
	eb = ea
	ec = d9
	ed = be
	goto aX
aY:
	bg = aI
	goto aZ
a0:
	switch bg {
	case 0:
	case 1:
		ee = bg
		ef = ad
		goto a4
	default:
		em = bg
		en = T
		eo = ad
		ct = U
		cu = R
		goto bj
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bL = hK
	bM = hJ
	goto a1
a2:
	m.StepsLeft = d - 1
	Fn2457(m, c)
	a = m.M
	d = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		n = c
		o = l
		p = bL
		q = B
		r = T
		s = bM
		t = U
		u = e
		v = h
		w = g
		x = R
		y = j
		z = i
		A = 10
		goto a
	}
	goto a3
a5:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+88))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ae = hQ
	aJ = eg
	ar = hP
	bN = base.B2i32(eg == 0)
	goto a6
a7:
	if bN != 0 {
		ek = aJ
		bP = bN
		bQ = R
		goto be
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aK = eh
	aL = base.B2i32(eh < hS)
	goto a8
a9:
	ei = hT
	goto ba
bb:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(k == 11) != 0 {
		goto db
	}
	cs = aJ
dc:
	hX = m.G1
	if hX == 0 {
		C = ae
		at = cs
		G = ar
		au = aK
		I = aL
		goto b
	}
	bO = cs
	goto bc
db:
	ej = 1
	m.StepsLeft = d - 1
	hV = Fn1777(m, b, 87, aJ, ej, 0)
	a = m.M
	d = m.StepsLeft
	hW = m.G1
	if hW == ej {
		n = c
		o = l
		p = ae
		q = B
		r = aJ
		s = ar
		t = aK
		u = e
		v = h
		w = g
		x = aL
		y = j
		z = i
		A = 11
		goto a
	}
	cs = hV
	goto dc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK + 1
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bh = hZ + aK*20
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bh))) = 87
	C = ae
	at = bO
	G = ar
	au = bh
	I = aL
	goto b
bf:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = h1
	goto bg
bh:
	el = 1
	m.StepsLeft = d - 1
	Fn2505(m, c, e, ae, el, bi)
	a = m.M
	d = m.StepsLeft
	h3 = m.G1
	if h3 == el {
		n = c
		o = l
		p = ae
		q = B
		r = bi
		s = ar
		t = bP
		u = e
		v = h
		w = g
		x = bQ
		y = j
		z = i
		A = 12
		goto a
	}
	goto bi
bk:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	as = h8
	bR = base.B2i32(h7 == 0)
	aM = h6
	goto bl
bm:
	if bR != 0 {
		es = bR
		cw = ct
		cx = cu
		goto bt
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+92))
	bj = ib
	aN = ep
	aO = base.B2i32(ep < ia)
	goto bn
bo:
	eq = ic
	goto bp
bq:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(k == 13) != 0 {
		goto dd
	}
	cv = bj
de:
	ih = m.G1
	if ih == 0 {
		C = as
		at = cv
		G = aM
		au = aN
		I = aO
		goto b
	}
	bS = cv
	goto br
dd:
	er = 1
	m.StepsLeft = d - 1
	ie = Fn1777(m, b, 87, bj, er, 0)
	a = m.M
	d = m.StepsLeft
	ig = m.G1
	if ig == er {
		n = c
		o = l
		p = as
		q = B
		r = bj
		s = aM
		t = aN
		u = e
		v = h
		w = g
		x = aO
		y = j
		z = i
		A = 13
		goto a
	}
	cv = ie
	goto de
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN + 1
	ij = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bk = ij + aN*20
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bk))) = 87
	C = as
	at = bS
	G = aM
	au = bk
	I = aO
	goto b
bu:
	il = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = il
	goto bv
bw:
	m.StepsLeft = d - 1
	Fn2505(m, c, e, as, 0, bT)
	a = m.M
	d = m.StepsLeft
	in = m.G1
	if in == 1 {
		n = c
		o = l
		p = as
		q = B
		r = bT
		s = aM
		t = cw
		u = e
		v = h
		w = g
		x = cx
		y = j
		z = i
		A = 14
		goto a
	}
	goto bx
by:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+108))
	et = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bU = base.B2i32(et != l)
	af = ip
	bl = et
	goto bz
bA:
	if bU != 0 {
		cz = bU
		V = af
		av = bl
		goto i
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bm = base.B2i32(af < ir)
	goto bB
bC:
	eu = is
	goto bD
bE:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(k == 15) != 0 {
		goto df
	}
	cy = bm
dg:
	iw = m.G1
	if iw == 0 {
		eA = cy
		eB = af
		goto bI
	}
	ew = cy
	goto bF
df:
	ev = 0
	m.StepsLeft = d - 1
	iu = Fn1777(m, b, 131, C, ev, ev)
	a = m.M
	d = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		n = c
		o = bm
		p = C
		q = B
		r = af
		s = G
		t = bl
		u = e
		v = h
		w = g
		x = I
		y = j
		z = i
		A = 15
		goto a
	}
	cy = iu
	goto dg
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + 1
	ex = af * 20
	iy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = ex + iy
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(bn))) = 131
	ey = bn
	ez = ex
	goto bH
bJ:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iA = base.B2i32(bo <= 0)
	if bo <= 0 {
		cz = iA
		V = bo
		av = bl
		goto i
	}
	eC = bo * 20
	iB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eD = eC + iB - 18
	iC = 2
	*(*uint16)(unsafe.Add(a, uint32(eD))) = uint16(iC)
	eE = eD
	eF = bo
	eG = eC
	goto bK
bL:
	bV = cz
	goto bM
bN:
	if bV != 0 {
		eQ = bV
		eR = B
		aw = V
		W = h
		goto b1
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bp = base.B2i32(V < iF)
	ag = V + 2
	goto bO
bP:
	eH = iG
	goto bQ
bR:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(k == 16) != 0 {
		goto dh
	}
	cA = bp
di:
	iK = m.G1
	if iK == 0 {
		eN = cA
		bq = B
		goto bV
	}
	eI = cA
	goto bS
dh:
	m.StepsLeft = d - 1
	iI = Fn1777(m, b, 39, C, ag, 0)
	a = m.M
	d = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		n = c
		o = bp
		p = C
		q = B
		r = V
		s = G
		t = av
		u = e
		v = ag
		w = g
		x = I
		y = j
		z = i
		A = 16
		goto a
	}
	cA = iI
	goto di
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V + 1
	eJ = V * 20
	iM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aP = eJ + iM
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = eK
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aP))) = 39
	eL = aP
	eM = eJ
	goto bU
bW:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eP = base.B2i32(bW < eO)
	if bW < eO {
		e4 = eP
		e5 = bq
		b2 = bW
		e6 = av
		e7 = ag
		goto cj
	}
	bX = eP
	cB = bW
	goto bX
bY:
	cC = 0
	m.StepsLeft = d - 1
	iP = Fn1777(m, b, 9, cC, cC, cC)
	a = m.M
	d = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		n = c
		o = bX
		p = C
		q = bq
		r = cB
		s = G
		t = av
		u = e
		v = ag
		w = g
		x = I
		y = j
		z = i
		A = 17
		goto a
	}
	cD = iP
	goto bZ
b2:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eS = aw + 1
	bY = eS
	aQ = eS + base.B2i32(g != 77)
	ah = base.B2i32(aw < iT)
	goto b3
b4:
	eT = iU
	goto b5
b6:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(k == 18) != 0 {
		goto dj
	}
	cE = bY
dk:
	iY = m.G1
	if iY == 0 {
		eY = cE
		eZ = aw
		goto ca
	}
	cF = cE
	goto b7
dj:
	m.StepsLeft = d - 1
	iW = Fn1777(m, b, 39, C, aQ, 0)
	a = m.M
	d = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		n = c
		o = bY
		p = C
		q = aQ
		r = aw
		s = G
		t = ah
		u = e
		v = W
		w = g
		x = I
		y = j
		z = i
		A = 18
		goto a
	}
	cE = iW
	goto dk
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cF
	eU = aw * 20
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = eU + i0
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = eV
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = eV
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aR))) = 39
	eW = aR
	eX = eU
	goto b9
cb:
	e0 = 0
	i2 = base.B2i32(g == 77)
	if g == 77 {
		ax = c
		ai = i2
		aj = aQ
		S = e0
		ak = ah
		al = W
		am = g
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bZ = e1
	aS = base.B2i32(e1 < i3)
	cG = e0
	goto cc
cd:
	if aS != 0 {
		b1 = bZ
		e3 = cG
		goto ch
	}
	b0 = 0
	goto ce
cf:
	e2 = 0
	m.StepsLeft = d - 1
	i6 = Fn1777(m, b, 9, e2, W, e2)
	a = m.M
	d = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		n = c
		o = bZ
		p = C
		q = aS
		r = b0
		s = G
		t = ah
		u = e
		v = W
		w = g
		x = I
		y = j
		z = i
		A = 19
		goto a
	}
	cH = i6
	goto cg
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1 + 1
	cI = 0
	ja = *(*int32)(unsafe.Add(a, uint32(b)+104))
	br = ja + b1*20
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(br))) = 9
	cN = br
	X = aS
	Y = cI
	Z = ah
	aa = W
	goto j
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2 + 1
	jc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bs = jc + b2*20
	fB = 0
	*(*int64)(unsafe.Add(a, uint32(bs)+1)) = fB
	jd = 9
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(jd)
	*(*int64)(unsafe.Add(a, uint32(bs)+9)) = fB
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = 0
	e8 = bs
	goto cl
cm:
	fa = base.B2i32(g == 77)
	if g == 77 {
		ax = c
		ai = fa
		aj = cJ
		S = cK
		ak = cL
		al = cM
		am = g
		goto c
	}
	fb = fa
	goto cn
co:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fc == 0 {
		goto dl
	}
	ab = *(*int32)(unsafe.Add(a, uint32(fc)))
	switch ab {
	case 0:
		aT = ab
		aU = ab
		goto e
	case 1:
		goto dm
	default:
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if ab <= fj {
		goto dn
	}
	fl = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ab + fl
	aT = fl + 1
	aU = ab
e:
	K = aT
	P = aU
	goto cp
dl:
	fd = 0
	aT = fd
	aU = fd
	goto e
dm:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if fe != 0 {
		fh = 1
		fi = fe - fh
		*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(fi)
		jh = *(*int32)(unsafe.Add(a, uint32(f+fi&255<<2)+132))
		aT = jh
		aU = fh
		goto e
	}
	ff = 1
	jg = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fg = jg + ff
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = fg
	aT = fg
	aU = ff
	goto e
dn:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = fj - ab
	fk = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ab + fk
	aT = fk
	aU = ab
	goto e
cq:
	m.StepsLeft = d - 1
	Fn2504(m, c, C, K)
	a = m.M
	d = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		n = c
		o = K
		p = C
		q = X
		r = Y
		s = G
		t = Z
		u = e
		v = aa
		w = P
		x = I
		y = j
		z = i
		A = 20
		goto a
	}
	goto cr
cs:
	jl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b3 = jl
	goto ct
cu:
	m.StepsLeft = d - 1
	Fn2458(m, f, b3, K, G, i)
	a = m.M
	d = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		n = b3
		o = K
		p = C
		q = X
		r = Y
		s = G
		t = Z
		u = e
		v = aa
		w = P
		x = I
		y = j
		z = i
		A = 21
		goto a
	}
	goto cv
cw:
	if P == 1 {
		goto do
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fo = base.B2i32(P <= fn)
	if P <= fn {
		ax = fo
		ai = K
		aj = X
		S = Y
		ak = Z
		al = aa
		am = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = P
	fp = fo
	goto cx
do:
	jp = base.B2i32(K == 0)
	if K == 0 {
		ax = jp
		ai = K
		aj = X
		S = Y
		ak = Z
		al = aa
		am = P
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if 7 < uint32(b4) {
		ax = b4
		ai = K
		aj = X
		S = Y
		ak = Z
		al = aa
		am = P
		goto c
	}
	jq = b4 + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(jq)
	fm = f + b4<<2
	*(*int32)(unsafe.Add(a, uint32(fm)+132)) = K
	ax = fm
	ai = K
	aj = X
	S = Y
	ak = Z
	al = aa
	am = P
	goto c
cy:
	b5 = ax
	goto cz
cA:
	if b5 != 0 {
		cP = b5
		b8 = ai
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b6 = fq
	bt = base.B2i32(fq < jt)
	goto cB
cC:
	fr = ju
	goto cD
cE:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(k == 22) != 0 {
		goto dp
	}
	cO = b6
dq:
	jy = m.G1
	if jy == 0 {
		cP = cO
		b8 = bt
		goto k
	}
	b7 = cO
	goto cF
dp:
	fs = 0
	m.StepsLeft = d - 1
	jw = Fn1777(m, b, 9, fs, j, fs)
	a = m.M
	d = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		n = b6
		o = bt
		p = C
		q = aj
		r = S
		s = G
		t = ak
		u = e
		v = al
		w = am
		x = I
		y = j
		z = i
		A = 22
		goto a
	}
	cO = jw
	goto dq
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7 + 1
	ft = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bu = ft + b7*20
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(bu))) = 9
	fv = bu
	fw = ft
	goto cH
cI:
	b9 = cP
	ca = e
	fy = b8
	goto cJ
cK:
	fz = jA
	goto cL
cM:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(k == 23) != 0 {
		goto dr
	}
ds:
	jG = m.G1
	if jG == 0 {
		goto dt
	}
	goto cN
dr:
	m.StepsLeft = d - 1
	Fn2356(m, b9, b, ca)
	a = m.M
	d = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		n = b9
		o = b8
		p = C
		q = aj
		r = S
		s = G
		t = ak
		u = ca
		v = al
		w = am
		x = I
		y = j
		z = i
		A = 23
		goto a
	}
	goto ds
dt:
	m.StepsLeft = d
	return S
cO:
	jI = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(jI+ca<<2))) = jJ
	goto cP
cR:
	m.StepsLeft = d
	return fA
}
func Fn3135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, k5, k6, k7, k8, k9, E, la, lb, lc, ld, le, lf, lg, lh, li int32
	var lj, lk, ll, lm, f5, d, af, aH, ce, f6, au, cf, cg, ac, x, h int32
	var f, ln, lo, lp, lq, lr, ls, lt, g, lu, lv, d3, ch, c, lw, lx int32
	var f7, ly, lz, f8, aI, lA, ci, lB, d4, f9, lC, cj, d5, d6, ck, aJ int32
	var U, e, lD, lE, bo, av, lF, ga, lG, cl, lH, lI, lJ, lK, lL, aK int32
	var lM, lN, lO, lP, lQ, lR, aL, cm, cn, gb, gc, gd, lS, lT, lU, lV int32
	var lW, lX, lY, d7, lZ, l4, co, ge, gf, l5, l6, l7, cp, bp, d8, l8 int32
	var gg, gh, l9, ma, aj, mb, mc, gi, aM, d9, cq, ea, md, gj, gk, gl int32
	var gm, me, gn, gp, gq, gr, gs, mf, gt, mg, mh, gu, gv, gw, gx, gy int32
	var mi, mj, mk, ml, mm, mn, aN, mo, mp, mq, gz, gA, mr, eb, ms, ec int32
	var mt, gB, aO, mu, ed, mv, mw, mx, my, mz, aP, mA, mB, mC, mD, mE int32
	var mF, ee, cr, cs, ct, gC, gD, mG, mH, mI, mJ, mK, mL, mM, ef, mN int32
	var mO, eg, gE, mP, mQ, mR, cu, cv, eh, mS, gF, gG, mT, mU, ak, mV int32
	var mW, gH, cw, cx, ei, mX, gI, gJ, gK, mY, gL, gM, gN, gO, mZ, gP int32
	var m0, m1, gQ, gR, gS, gT, m2, m3, m4, m5, m6, m7, aQ, m8, m9, na int32
	var gU, nb, aR, nc, gV, gW, bq, br, nd, ne, nf, cy, ng, ej, bs, gX int32
	var ek, al, nh, cz, ni, gY, bt, gZ, g0, el, bu, g1, nj, g2, aS, cA int32
	var nk, nl, nm, em, nn, g3, g4, en, g5, no, eo, g6, np, ep, cB, cC int32
	var eq, w, nq, er, es, cD, nr, g7, g8, g9, ha, et, hb, hc, ns, bv int32
	var aT, aw, bw, ax, nt, hd, nu, cE, nv, nw, nx, ny, nz, aU, nA, nB int32
	var nC, nD, nE, nF, aV, cF, cG, he, hf, hg, nG, nH, nI, nJ, nK, nL int32
	var nM, eu, nN, nO, cH, hh, hi, nP, nQ, nR, cI, bx, ev, nS, hj, hk int32
	var nT, nU, am, nV, nW, hl, aW, ew, cJ, ex, nX, hm, hn, ho, hp, nY int32
	var hq, hr, hs, ht, hu, nZ, hv, n0, n1, hw, hx, hy, hz, hA, n2, n3 int32
	var n4, n5, n6, n7, aX, n8, n9, oa, hB, ob, ey, oc, ez, od, hC, aY int32
	var oe, eA, of, og, oh, oi, oj, aZ, ok, ol, om, on, oo, op, eB, cK int32
	var cL, cM, hD, hE, oq, or, os, ot, ou, ov, ow, eC, ox, oy, eD, hF int32
	var oz, oA, oB, cN, cO, eE, oC, hG, hH, oD, oE, an, oF, oG, hI, cP int32
	var cQ, eF, oH, hJ, hK, hL, oI, hM, hN, hO, hP, oJ, hQ, oK, oL, hR int32
	var hS, hT, hU, oM, oN, oO, oP, oQ, oR, a0, oS, oT, oU, hV, oV, a1 int32
	var oW, hW, hX, by, bz, oX, oY, oZ, cR, o0, ay, eG, az, ad, ag, V int32
	var o1, o2, hY, ae, F, o3, o4, bA, aA, o5, hZ, o6, cS, o7, o8, o9 int32
	var pa, pb, a2, pc, pd, pe, pf, pg, ph, a3, cT, cU, h0, h1, h2, pi int32
	var pj, pk, pl, pm, pn, po, eH, pp, pq, cV, h3, h4, pr, ps, pt, cW int32
	var bB, eI, pu, h5, h6, pv, pw, ao, px, py, h7, a4, eJ, cX, eK, pz int32
	var h8, h9, ia, ib, pA, ic, id, ie, ig, ih, pB, ii, pC, pD, ij, ik int32
	var il, im, in, pE, pF, pG, pH, pI, pJ, a5, pK, pL, pM, io, pN, eL int32
	var pO, eM, pP, ip, a6, pQ, eN, pR, pS, pT, pU, pV, a7, pW, pX, pY int32
	var pZ, p0, p1, eO, cY, cZ, c0, iq, ir, p2, p3, p4, p5, p6, p7, p8 int32
	var eP, p9, qa, eQ, is, qb, qc, qd, c1, c2, eR, qe, it, iu, qf, qg int32
	var ap, qh, qi, iv, c3, c4, eS, qj, iw, ix, iy, qk, iz, iA, iB, iC int32
	var ql, iD, qm, qn, iE, iF, iG, iH, qo, qp, qq, qr, qs, qt, a8, qu int32
	var qv, qw, iI, qx, a9, qy, iJ, iK, bC, bD, qz, qA, qB, c5, qC, eT int32
	var c6, iL, iM, eU, qD, qE, eV, iN, iO, c7, c8, c9, qF, iP, qG, qH int32
	var eW, qI, eX, iQ, iR, iS, eY, qJ, iT, eZ, iU, qK, da, e0, iV, iW int32
	var qL, bE, db, dc, dd, de, df, qM, qN, qO, e1, qP, e2, ba, iX, iY int32
	var iZ, e3, i0, qQ, aB, i1, aC, qR, e4, dg, e5, i2, i3, e6, i4, e7 int32
	var qS, bF, e8, i5, i6, qT, bG, dh, di, dj, dk, dl, dm, dn, do, qU int32
	var qV, qW, e9, qX, i7, X, fa, i8, fb, fc, fd, fe, bb, G, ff, qY int32
	var fg, aD, fh, i9, ja, dp, fi, fj, jb, qZ, jc, fk, dq, jd, dr, fl int32
	var fm, je, jf, jg, jh, ji, jj, jk, q0, ds, bH, fn, bI, dt, bJ, bK int32
	var fo, q1, q2, q3, Y, q4, q5, q6, bL, bM, jl, jm, fp, fq, du, dv int32
	var dw, jn, q7, q8, jo, q9, ra, jp, fr, rb, rc, jq, jr, rd, js, fs int32
	var dx, jt, ju, ft, jv, jw, jx, jy, re, rf, rg, jz, rh, dy, dz, dA int32
	var dB, dC, dD, dE, jA, jB, dF, z, Z, jC, bc, bd, C, y, be, bf int32
	var bN, dG, ri, rj, dH, rk, aE, rl, jD, rm, bg, rn, ro, rp, rq, rr int32
	var bO, rs, rt, ru, rv, rw, fu, fv, bP, jE, jF, rx, ry, rz, rA, rB int32
	var rC, rD, fw, rE, rF, fx, jG, rG, fy, jH, dI, rH, rI, dJ, rJ, jI int32
	var jJ, rK, rL, fz, rM, rN, rO, rP, fA, rQ, rR, jK, rS, jL, rT, jM int32
	var jN, jO, rU, rV, rW, rX, rY, rZ, bQ, r0, r1, r2, jP, r3, W, r4 int32
	var dK, r5, r6, r7, r8, r9, sa, sb, sc, dL, sd, se, sf, sg, sh, si int32
	var sj, sk, jQ, sl, sm, jR, sn, so, sp, sq, sr, ss, jS, st, su, sv int32
	var sw, sx, jT, sy, A, sz, sA, dM, sB, sC, sD, aa, sE, jU, sF, sG int32
	var fB, jV, jW, jX, jY, bh, bR, bS, bT, bU, fC, sH, sI, sJ, fD, sK int32
	var fE, fF, jZ, j0, j1, dN, j2, j3, aq, j4, bV, bW, sL, j5, fG, fH int32
	var sM, bi, sN, bX, j6, j7, sO, j8, fI, bY, fJ, j9, ka, bj, kb, kc int32
	var aF, kd, fK, ar, ke, fL, dO, as, sP, sQ, dP, ah, sR, sS, sT, dQ int32
	var sU, sV, dR, bk, sW, sX, sY, dS, sZ, s0, kf, dT, bZ, s1, s2, s3 int32
	var fM, s4, kg, s5, kh, dU, ki, kj, kk, kl, dV, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, s6, km, s7, s8, kn, s9, fN, ai, bl, ko, dW, fO, b8 int32
	var bm, dX, b9, ca, cb, ta, tb, kp, tc, dY, at, td, te, tf, B, tg int32
	var kq, th, kr, ti, ks, kt, fP, dZ, tj, tk, tl, ku, fQ, kv, tm, kw int32
	var tn, kx, ky, kz, kA, kB, kC, fR, aG, cc, d0, fS, to, tp, tq, fT int32
	var tr, d1, fU, ts, kD, kE, kF, fV, kG, kH, kI, kJ, kK, tt, kL, tu int32
	var kM, kN, fW, fX, kO, fY, bn, fZ, cd, f0, f1, f2, f3, tv, d2, kP int32
	var kQ, kR, kS, H, I, J, K, L, D, N, O, P, Q, R, S, tw int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, tx, ty, f4, tz int32
	var tA, tB, i, j, k, l, n, o, p, q, r, s, t, u, v, tC int32
	var tD, tE, tF, tG, tH, T, tI, tJ, tK int32
	_ = qR
	ab = 0
	k5 = m.G1
	if k5 == 2 {
		goto C
	}
	f5 = l0
	d = l1
	af = l2
	aH = l3
	ce = ab
	f6 = ab
	au = ab
	cf = ab
	cg = ab
	ac = ab
	x = ab
	h = ab
	f = ab
D:
	ln = m.G1
	if ln == 2 {
		goto E
	}
	g = ab
F:
	lu = m.G1
	if lu == 0 {
		goto G
	}
	ch = f5
	c = f6
H:
	lw = m.G1
	if lw|ch != 0 {
		goto I
	}
	aI = aH >> 1
J:
	lA = m.G1
	if lA != 0 {
		goto K
	}
	ci = base.B2i32(aI < 0)
L:
	lB = m.G1
	if lB == 0 {
		goto M
	}
	d6 = ci
	ck = aI
	aJ = ce
	U = cf
	e = cg
N:
	lD = m.G1
	if lD == 0 {
		goto O
	}
	bo = d6
	av = ck
P:
	lF = m.G1
	if bo != 0 {
		goto Q
	}
	ga = 1
R:
	if ga != 0 {
		goto S
	}
	ec = au
T:
	mt = m.G1
	if mt == 0 {
		goto U
	}
	aO = bo
V:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
	aR = ec
X:
	nc = m.G1
	if nc == 0 {
		goto Y
	}
	bq = av
	br = aJ
Z:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(g == 3) != 0 {
		goto aa
	}
	cy = af
ab:
	ng = m.G1
	if ng == 0 {
		goto ac
	}
	ej = aO
	bs = cy
	gX = bq
	ek = br
	al = aR
ad:
	nh = m.G1
	if nh != 0 {
		goto ae
	}
	cz = base.B2i32(10 < uint32(e))
af:
	ni = m.G1
	if ni == 0 {
		goto ag
	}
	bt = ej
	gZ = cz
	g0 = ek
ah:
	el = gZ
	bu = g0
	g1 = ac
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = m.G1
	if nj == 0 {
		goto aj
	}
	aS = el
	cA = g1
ak:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(g == 4) != 0 {
		goto al
	}
	em = cA
am:
	nn = m.G1
	if nn == 0 {
		goto an
	}
	en = bu
	g5 = em
ao:
	no = m.G1
	if no == 0 {
		goto ap
	}
	cB = bt
	cC = bs
	eq = aS
	w = g5
aq:
	nq = m.G1
	if nq == 0 {
		goto ar
	}
	bv = cB
	aT = cC
	aw = eq
	bw = en
	ax = U
as:
	nt = m.G1
	if bv != 0 {
		goto at
	}
	hd = 1
au:
	if hd != 0 {
		goto av
	}
	ez = al
aw:
	od = m.G1
	if od == 0 {
		goto ax
	}
	aY = bv
ay:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(g == 6) != 0 {
		goto az
	}
	a1 = ez
aA:
	oW = m.G1
	if oW == 0 {
		goto aB
	}
	by = aw
	bz = bw
aC:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(g == 7) != 0 {
		goto aD
	}
	cR = aT
aE:
	o0 = m.G1
	if o0 == 0 {
		goto aF
	}
	ay = aY
	eG = cR
	az = by
	ad = bz
	ag = a1
	V = ax
k:
	o1 = m.G1
	if o1 == 0 {
		goto aG
	}
	ae = eG
	F = x
aH:
	o3 = m.G1
	if o3 == 0 {
		goto aI
	}
	bA = ay
	aA = az
aJ:
	o5 = m.G1
	if bA != 0 {
		goto aK
	}
	hZ = 1
aL:
	if hZ != 0 {
		goto aM
	}
	eM = ag
aN:
	pP = m.G1
	if pP == 0 {
		goto aO
	}
	a6 = bA
aP:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(g == 9) != 0 {
		goto aQ
	}
	a9 = eM
aR:
	qy = m.G1
	if qy == 0 {
		goto aS
	}
	bC = aA
	bD = ad
aT:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(g == 10) != 0 {
		goto aU
	}
	c5 = ae
aV:
	qC = m.G1
	if qC == 0 {
		goto aW
	}
	eT = a6
	c6 = c5
	iL = bC
	iM = bD
	eU = a9
aX:
	qD = m.G1
	if qD == 0 {
		goto aY
	}
	c7 = eT
	c8 = iL
	c9 = iM
aZ:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(g == 11) != 0 {
		goto a0
	}
	eW = eU
a1:
	qI = m.G1
	if qI == 0 {
		H = c7
		I = d
		J = c6
		K = c8
		L = c9
		D = eW
		N = V
		O = e
		P = w
		Q = F
		R = h
		S = f
		goto b
	}
	eX = c7
	iQ = c6
	iR = c8
	iS = c9
	eY = eW
a2:
	qJ = m.G1
	if qJ == 0 {
		goto a3
	}
	bE = eX
	db = d
	dc = iQ
	dd = iR
	de = iS
	df = V
a4:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(g == 12) != 0 {
		goto a5
	}
	e1 = eY
a6:
	qP = m.G1
	if qP == 0 {
		H = bE
		I = db
		J = dc
		K = dd
		L = de
		D = e1
		N = df
		O = e
		P = w
		Q = F
		R = h
		S = f
		goto b
	}
	e2 = bE
	ba = db
	iX = dc
	iY = dd
	iZ = de
	e3 = e1
	i0 = df
a7:
	qQ = m.G1
	if qQ == 0 {
		goto a8
	}
	bG = e2
	dh = iX
	di = iY
	dj = iZ
	dk = i0
	dl = e
	dm = w
	dn = F
	do = h
a9:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(g == 13) != 0 {
		goto ba
	}
	e9 = e3
bb:
	qX = m.G1
	if qX == 0 {
		H = bG
		I = ba
		J = dh
		K = di
		L = dj
		D = e9
		N = dk
		O = dl
		P = dm
		Q = dn
		R = do
		S = f
		goto b
	}
	i7 = bG
	X = ba
	fa = dh
	i8 = di
	fb = dj
	fc = e9
	fd = dk
	fe = dl
	bb = dm
	G = dn
	ff = do
bc:
	qY = m.G1
	if qY == 0 {
		goto bd
	}
	ds = i7
	bH = fa
	fn = i8
	bI = fb
	dt = fd
	bJ = fe
	bK = ff
	fo = f
be:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(g == 14) != 0 {
		goto bf
	}
	Y = fc
bg:
	q4 = m.G1
	if q4 == 0 {
		goto bh
	}
	dF = ds
	z = X
	Z = bH
	jC = fn
	bc = bI
	bd = Y
	C = dt
	y = bJ
	be = bb
	bf = G
	bN = bK
	dG = fo
bi:
	ri = m.G1
	if ri == 0 {
		goto bj
	}
	aE = jC
bk:
	rl = m.G1
	if aE != 0 {
		goto bl
	}
	jD = 1
bm:
	if jD != 0 {
		goto bn
	}
	fN = dF
	ai = z
	bl = Z
	ko = aE
	dW = bc
	fO = bd
	b8 = C
	bm = y
	dX = be
	b9 = bf
	ca = bN
	cb = dG
bo:
	ta = m.G1
	if ta == 0 {
		goto bp
	}
	dY = fN
	at = ko
bq:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(g == 22) != 0 {
		goto br
	}
	B = fO
bs:
	tg = m.G1
	if tg == 0 {
		goto bt
	}
	fP = dY
	dZ = dW
bu:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(g == 23) != 0 {
		goto bv
	}
bw:
	tl = m.G1
	if tl == 0 {
		goto bx
	}
	kz = fP
	kA = at
	kB = dZ
	kC = b8
by:
	fR = kz
	aG = kA
	cc = kB
	d0 = kC
	fS = dX
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(g == 24) != 0 {
		goto bA
	}
	fT = fR
bB:
	tr = m.G1
	if tr == 0 {
		goto bC
	}
	kG = fT
	kH = aG
	kI = cc
	kJ = d0
	kK = fS
bD:
	tt = m.G1
	if tt == 0 {
		goto bE
	}
	kM = kG
bF:
	kN = kM
	fW = ai
	fX = bl
	kO = kH
	fY = kI
	bn = B
	fZ = kJ
	cd = bm
	f0 = kK
	f1 = b9
	f2 = ca
	f3 = cb
bG:
	tv = m.G1
	if tv == 0 {
		goto bH
	}
	kR = kN
	kS = kO
bI:
	H = kR
	I = fW
	J = fX
	K = kS
	L = fY
	D = bn
	N = fZ
	O = cd
	P = f0
	Q = f1
	R = f2
	S = f3
b:
	tw = m.G1
	if tw == 0 {
		goto bJ
	}
	kT = H
	kU = I
	kV = J
	kW = K
	kX = L
	kY = D
	kZ = N
	k0 = O
	k1 = P
	k2 = Q
	k3 = R
	k4 = S
bK:
	tx = m.G1
	if tx == 0 {
		goto bL
	}
	f4 = kT
bM:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(g == 25) != 0 {
		goto bN
	}
bO:
	tB = m.G1
	if tB == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 52
	k9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(E)))
	lb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(E)+16))
	le = *(*int32)(unsafe.Add(a, uint32(E)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(E)+24))
	lg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	lh = *(*int32)(unsafe.Add(a, uint32(E)+32))
	li = *(*int32)(unsafe.Add(a, uint32(E)+36))
	lj = *(*int32)(unsafe.Add(a, uint32(E)+40))
	lk = *(*int32)(unsafe.Add(a, uint32(E)+44))
	ll = *(*int32)(unsafe.Add(a, uint32(E)+48))
	lm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f5 = la
	d = lm
	af = lb
	aH = lc
	ce = ld
	f6 = le
	au = lf
	cf = lg
	cg = lh
	ac = li
	x = lj
	h = lk
	f = ll
	goto D
a:
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = v
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG + 4
	tH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = u
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK + 52
	m.StepsLeft = b
	return 0
E:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	g = lt
	goto F
G:
	lv = m.G0
	d3 = lv - 208
	m.G0 = d3
	*(*int32)(unsafe.Add(a, uint32(d3)+204)) = d
	ch = base.B2i32(aH&1 == 0)
	c = d3
	goto H
I:
	lx = m.G1
	f7 = 0
	if base.B2i32(lx == f7)|base.B2i32(g == f7) != 0 {
		goto bQ
	}
	f8 = aH
bR:
	aI = f8
	goto J
bQ:
	m.StepsLeft = b - 1
	ly = Fn5792(m, aH)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		i = ch
		j = d
		k = af
		l = aH
		n = ce
		o = au
		p = cf
		q = cg
		r = ac
		s = x
		t = h
		u = f
		v = 0
		goto a
	}
	f8 = ly
	goto bR
K:
	ci = ch
	goto L
M:
	if ci != 0 {
		kT = ci
		kU = d
		kV = af
		kW = aI
		kX = ce
		kY = au
		kZ = cf
		k0 = cg
		k1 = ac
		k2 = x
		k3 = h
		k4 = f
		goto bK
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	f9 = d4 & 8192
	if f9 != 0 {
		goto bS
	}
	lC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cj = lC
bT:
	if aI < cj {
		goto bU
	}
	d5 = cj
bV:
	d6 = f9
	ck = base.B2i32(0 < d5)
	aJ = d4
	U = cj
	e = d5
	goto N
bS:
	cj = int32(uint32(d4)>>15) & 127
	goto bT
bU:
	d5 = aI
	goto bV
O:
	if ck != 0 {
		ej = d6
		bs = af
		gX = ck
		ek = aJ
		al = au
		goto ad
	}
	lE = *(*int32)(unsafe.Add(a, _consts[18]))
	bo = 0
	av = lE
	goto P
Q:
	ga = lF
	goto R
S:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(g == 1) != 0 {
		goto bW
	}
	eb = au
bX:
	ms = m.G1
	if ms == 0 {
		H = bo
		I = d
		J = af
		K = av
		L = aJ
		D = eb
		N = U
		O = e
		P = ac
		Q = x
		R = h
		S = f
		goto b
	}
	ec = eb
	goto T
bW:
	cl = 0
	lH = m.G1
	if lH == 2 {
		goto bY
	}
	aL = av
	cm = 8199
	cn = 24
	gb = cl
	gc = cl
	gd = cl
bZ:
	lS = m.G1
	if lS == 2 {
		goto b0
	}
	d7 = cl
b1:
	lZ = m.G1
	if lZ == 0 {
		goto b2
	}
	cp = gb
	bp = gc
	d8 = gd
b3:
	l8 = m.G1
	gg = 0
	if base.B2i32(l8 == gg)|base.B2i32(d7 == gg) != 0 {
		goto b4
	}
	aj = cn
b5:
	mb = m.G1
	mc = m.G1
	if mc != 0 {
		goto b6
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if aj&3 != 0 {
		d9 = aL
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aM&31 != 26 {
		d9 = aM
		goto c
	}
	if aM&127002 == 53274 {
		d9 = aM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM & -131078
	gk = aM
	gl = gi
	gm = bp
b7:
	me = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	gn = gk
	gp = gl
	gq = gm
	gr = base.B2i32(me&64 == 0)
b8:
	if gr != 0 {
		goto b9
	}
	gs = 1
ca:
	if gs != 0 {
		goto cb
	}
cc:
	mh = m.G1
	if mh == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gA = 1
	mr = m.G1
	if mr == gA {
		i = bo
		j = d
		k = af
		l = av
		n = aJ
		o = au
		p = U
		q = e
		r = ac
		s = x
		t = h
		u = f
		v = gA
		goto a
	}
	eb = gz
	goto bX
bY:
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK - 24
	lL = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(lL)))
	lM = *(*int32)(unsafe.Add(a, uint32(aK)))
	lN = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	lQ = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	lR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = lM
	cm = lR
	cn = lN
	gb = lO
	gc = lP
	gd = lQ
	goto bZ
m:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = gy
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = gu
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = gx
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = d8
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 24
	gz = 0
	goto l
b0:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	d7 = lY
	goto b1
b2:
	l4 = m.G0
	co = l4 - 16
	m.G0 = co
	ge = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = ge
	gf = 12
	l5 = *(*int32)(unsafe.Add(a, uint32(ge+28)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5+gf)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6+328)))
	cp = co
	bp = l7
	d8 = co + gf
	goto b3
b4:
	gh = 1
	m.StepsLeft = b - 1
	l9 = Fn4354(m, bp, aL, cm, gh, cn, d8)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == gh {
		gu = aL
		gv = cm
		gw = cn
		gx = bp
		gy = 0
		goto m
	}
	aj = l9
	goto b5
b6:
	gn = aL
	gp = cm
	gq = bp
	gr = aL
	goto b8
c:
	cq = int32(uint32(gi-12) >> 2)
	ea = 127
	md = base.B2i32(uint32(cq) < uint32(ea))
	if uint32(cq) < uint32(ea) {
		goto ce
	}
	gj = ea
cf:
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = gj<<19 | 1610612736
	gk = d9
	gl = cq
	gm = md
	goto b7
ce:
	gj = cq
	goto cf
b9:
	gs = mb
	goto ca
cb:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(d7 == 1) != 0 {
		goto cg
	}
ch:
	goto cc
cg:
	m.StepsLeft = b - 1
	Fn4355(m, aj)
	a = m.M
	b = m.StepsLeft
	gt = 1
	mg = m.G1
	if mg == gt {
		gu = gn
		gv = gp
		gw = aj
		gx = gq
		gy = gt
		goto m
	}
	goto ch
cd:
	m.G0 = cp + 16
	gz = aj
	goto l
U:
	gB = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = gB
	aO = gB
	goto V
W:
	ed = 0
	mv = m.G1
	if mv == 2 {
		goto ci
	}
	ee = aO
	cr = av
	cs = 7
	ct = 24
	gC = ed
	gD = ed
cj:
	mG = m.G1
	if mG == 2 {
		goto ck
	}
	ef = ed
cl:
	mN = m.G1
	if mN == 0 {
		goto cm
	}
	cu = ee
	cv = gC
	eh = gD
cn:
	mS = m.G1
	gF = 0
	if base.B2i32(mS == gF)|base.B2i32(ef == gF) != 0 {
		goto co
	}
	ak = cu
cp:
	mV = m.G1
	mW = m.G1
	if mW != 0 {
		goto cq
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if ak&3 != 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cw&31 != 26 {
		goto d
	}
	if cw&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cw & -131078
	gJ = cw
	gK = gH
cr:
	mY = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	gL = gJ
	gM = gK
	gN = base.B2i32(mY&64 == 0)
cs:
	if gN != 0 {
		goto ct
	}
	gO = 1
cu:
	if gO != 0 {
		goto cv
	}
cw:
	m1 = m.G1
	if m1 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	nb = m.G1
	if nb == 1 {
		i = aO
		j = d
		k = af
		l = av
		n = aJ
		o = ec
		p = U
		q = e
		r = ac
		s = x
		t = h
		u = f
		v = 2
		goto a
	}
	aR = gU
	goto X
ci:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 24
	mz = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(mz)))
	mA = *(*int32)(unsafe.Add(a, uint32(aP)))
	mB = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	mF = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ee = mA
	cr = mF
	cs = mB
	ct = mC
	gC = mD
	gD = mE
	goto cj
o:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = gT
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 4
	m7 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = gS
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = eh
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 24
	gU = 0
	goto n
ck:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	ef = mM
	goto cl
cm:
	mO = m.G0
	eg = mO - 16
	m.G0 = eg
	gE = 12
	mP = *(*int32)(unsafe.Add(a, uint32(ee+28)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP+gE)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ+328)))
	cu = mR
	cv = eg
	eh = eg + gE
	goto cn
co:
	gG = 1
	m.StepsLeft = b - 1
	mT = Fn4354(m, cu, cr, cs, gG, ct, eh)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == gG {
		gQ = cu
		gR = cs
		gS = ct
		gT = 0
		goto o
	}
	ak = mT
	goto cp
cq:
	gL = cs
	gM = ct
	gN = cr
	goto cs
d:
	cx = int32(uint32(gH-12) >> 2)
	ei = 127
	mX = base.B2i32(uint32(cx) < uint32(ei))
	if uint32(cx) < uint32(ei) {
		goto cy
	}
	gI = ei
cz:
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = gI<<19 | 1610612736
	gJ = mX
	gK = cx
	goto cr
cy:
	gI = cx
	goto cz
ct:
	gO = mV
	goto cu
cv:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(ef == 1) != 0 {
		goto cA
	}
cB:
	goto cw
cA:
	m.StepsLeft = b - 1
	Fn4355(m, ak)
	a = m.M
	b = m.StepsLeft
	gP = 1
	m0 = m.G1
	if m0 == gP {
		gQ = ak
		gR = gL
		gS = gM
		gT = gP
		goto o
	}
	goto cB
cx:
	m.G0 = cv + 16
	gU = ak
	goto n
Y:
	gV = aR + 20
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = aR + 12
	*(*int64)(unsafe.Add(a, uint32(gW))) = 0
	bq = gV
	br = gW
	goto Z
aa:
	m.StepsLeft = b - 1
	ne = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		i = aO
		j = d
		k = af
		l = bq
		n = br
		o = aR
		p = U
		q = e
		r = ac
		s = x
		t = h
		u = f
		v = 3
		goto a
	}
	cy = ne
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = cy
	H = aO
	I = d
	J = cy
	K = bq
	L = br
	D = aR
	N = U
	O = e
	P = ac
	Q = x
	R = h
	S = f
	goto b
ae:
	cz = gX
	goto af
ag:
	if cz != 0 {
		dF = ej
		z = d
		Z = bs
		jC = cz
		bc = ek
		bd = al
		C = U
		y = e
		be = ac
		bf = x
		bN = h
		dG = f
		goto bi
	}
	gY = 0
	bt = gY - e
	gZ = gY
	g0 = c + 112
	goto ah
aj:
	g2 = el - 1
	aS = g2
	cA = U + g2
	goto ak
al:
	m.StepsLeft = b - 1
	nl = Fn6670(m, bs, cA)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		i = bt
		j = d
		k = bs
		l = aS
		n = bu
		o = al
		p = U
		q = e
		r = cA
		s = x
		t = h
		u = f
		v = 4
		goto a
	}
	em = nl
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(bu))) = em
	g3 = bu + 4
	g4 = base.B2i32(bt != aS)
	if bt != aS {
		el = aS
		bu = g3
		g1 = g4
		goto ai
	}
	en = g3
	g5 = g4
	goto ao
ap:
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	g6 = eo & 8192
	if g6 != 0 {
		goto cC
	}
	np = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ep = np
cD:
	cB = g6
	cC = base.B2i32(U <= ep)
	eq = eo
	w = ep
	goto aq
cC:
	ep = int32(uint32(eo)>>15) & 127
	goto cD
ar:
	if cC != 0 {
		ay = cB
		eG = cC
		az = eq
		ad = en
		ag = al
		V = U
		goto k
	}
	er = e
	es = c + 112
	cD = w
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = *(*int32)(unsafe.Add(a, uint32(es)))
	g7 = base.B2i32(cD <= nr)
	if g7 != 0 {
		ns = *(*int32)(unsafe.Add(a, _consts[18]))
		bv = 0
		aT = er
		aw = ns
		bw = cD
		ax = g7
		goto as
	}
	g8 = es + 4
	g9 = 1
	ha = cD - g9
	et = er - g9
	hb = 0
	hc = base.B2i32(et == hb)
	if hc == hb {
		er = et
		es = g8
		cD = ha
		goto cE
	}
	ay = cB
	eG = et
	az = g8
	ad = ha
	ag = al
	V = hc
	goto k
at:
	hd = nt
	goto au
av:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(g == 5) != 0 {
		goto cF
	}
	ey = al
cG:
	oc = m.G1
	if oc == 0 {
		H = bv
		I = d
		J = aT
		K = aw
		L = bw
		D = ey
		N = ax
		O = e
		P = w
		Q = x
		R = h
		S = f
		goto b
	}
	ez = ey
	goto aw
cF:
	cE = 0
	nv = m.G1
	if nv == 2 {
		goto cH
	}
	aV = aw
	cF = 8199
	cG = 24
	he = cE
	hf = cE
	hg = cE
cI:
	nG = m.G1
	if nG == 2 {
		goto cJ
	}
	eu = cE
cK:
	nN = m.G1
	if nN == 0 {
		goto cL
	}
	cI = he
	bx = hf
	ev = hg
cM:
	nS = m.G1
	hj = 0
	if base.B2i32(nS == hj)|base.B2i32(eu == hj) != 0 {
		goto cN
	}
	am = cG
cO:
	nV = m.G1
	nW = m.G1
	if nW != 0 {
		goto cP
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if am&3 != 0 {
		ew = aV
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if aW&31 != 26 {
		ew = aW
		goto e
	}
	if aW&127002 == 53274 {
		ew = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW & -131078
	hn = aW
	ho = hl
	hp = bx
cQ:
	nY = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	hq = hn
	hr = ho
	hs = hp
	ht = base.B2i32(nY&64 == 0)
cR:
	if ht != 0 {
		goto cS
	}
	hu = 1
cT:
	if hu != 0 {
		goto cU
	}
cV:
	n1 = m.G1
	if n1 == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ob = m.G1
	if ob == 1 {
		i = bv
		j = d
		k = aT
		l = aw
		n = bw
		o = al
		p = ax
		q = e
		r = w
		s = x
		t = h
		u = f
		v = 5
		goto a
	}
	ey = hB
	goto cG
cH:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 24
	nz = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, uint32(aU)))
	nB = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	nD = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	nE = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	nF = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = nA
	cF = nF
	cG = nB
	he = nC
	hf = nD
	hg = nE
	goto cI
q:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = hA
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = hw
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = hy
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = hz
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = ev
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 24
	hB = 0
	goto p
cJ:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	eu = nM
	goto cK
cL:
	nO = m.G0
	cH = nO - 16
	m.G0 = cH
	hh = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = hh
	hi = 12
	nP = *(*int32)(unsafe.Add(a, uint32(hh+28)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP+hi)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ+328)))
	cI = cH
	bx = nR
	ev = cH + hi
	goto cM
cN:
	hk = 1
	m.StepsLeft = b - 1
	nT = Fn4354(m, bx, aV, cF, hk, cG, ev)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == hk {
		hw = aV
		hx = cF
		hy = cG
		hz = bx
		hA = 0
		goto q
	}
	am = nT
	goto cO
cP:
	hq = aV
	hr = cF
	hs = bx
	ht = aV
	goto cR
e:
	cJ = int32(uint32(hl-12) >> 2)
	ex = 127
	nX = base.B2i32(uint32(cJ) < uint32(ex))
	if uint32(cJ) < uint32(ex) {
		goto cX
	}
	hm = ex
cY:
	*(*int32)(unsafe.Add(a, uint32(am+8))) = hm<<19 | 1610612736
	hn = ew
	ho = cJ
	hp = nX
	goto cQ
cX:
	hm = cJ
	goto cY
cS:
	hu = nV
	goto cT
cU:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(eu == 1) != 0 {
		goto cZ
	}
c0:
	goto cV
cZ:
	m.StepsLeft = b - 1
	Fn4355(m, am)
	a = m.M
	b = m.StepsLeft
	hv = 1
	n0 = m.G1
	if n0 == hv {
		hw = hq
		hx = hr
		hy = am
		hz = hs
		hA = hv
		goto q
	}
	goto c0
cW:
	m.G0 = cI + 16
	hB = am
	goto p
ax:
	hC = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = hC
	aY = hC
	goto ay
az:
	eA = 0
	of = m.G1
	if of == 2 {
		goto c1
	}
	eB = aY
	cK = aw
	cL = 7
	cM = 24
	hD = eA
	hE = eA
c2:
	oq = m.G1
	if oq == 2 {
		goto c3
	}
	eC = eA
c4:
	ox = m.G1
	if ox == 0 {
		goto c5
	}
	cN = eB
	cO = hD
	eE = hE
c6:
	oC = m.G1
	hG = 0
	if base.B2i32(oC == hG)|base.B2i32(eC == hG) != 0 {
		goto c7
	}
	an = cN
c8:
	oF = m.G1
	oG = m.G1
	if oG != 0 {
		goto c9
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if an&3 != 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if cP&31 != 26 {
		goto f
	}
	if cP&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cP & -131078
	hK = cP
	hL = hI
da:
	oI = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	hM = hK
	hN = hL
	hO = base.B2i32(oI&64 == 0)
db:
	if hO != 0 {
		goto dc
	}
	hP = 1
dd:
	if hP != 0 {
		goto de
	}
df:
	oL = m.G1
	if oL == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	oV = m.G1
	if oV == 1 {
		i = aY
		j = d
		k = aT
		l = aw
		n = bw
		o = ez
		p = ax
		q = e
		r = w
		s = x
		t = h
		u = f
		v = 6
		goto a
	}
	a1 = hV
	goto aA
c1:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 24
	oj = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(oj)))
	ok = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ol = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	om = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	on = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	oo = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	op = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eB = ok
	cK = op
	cL = ol
	cM = om
	hD = on
	hE = oo
	goto c2
s:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = hU
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = hR
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = hS
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = hT
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = cO
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = eE
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 24
	hV = 0
	goto r
c3:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 4
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	eC = ow
	goto c4
c5:
	oy = m.G0
	eD = oy - 16
	m.G0 = eD
	hF = 12
	oz = *(*int32)(unsafe.Add(a, uint32(eB+28)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz+hF)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA+328)))
	cN = oB
	cO = eD
	eE = eD + hF
	goto c6
c7:
	hH = 1
	m.StepsLeft = b - 1
	oD = Fn4354(m, cN, cK, cL, hH, cM, eE)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == hH {
		hR = cN
		hS = cL
		hT = cM
		hU = 0
		goto s
	}
	an = oD
	goto c8
c9:
	hM = cL
	hN = cM
	hO = cK
	goto db
f:
	cQ = int32(uint32(hI-12) >> 2)
	eF = 127
	oH = base.B2i32(uint32(cQ) < uint32(eF))
	if uint32(cQ) < uint32(eF) {
		goto dh
	}
	hJ = eF
di:
	*(*int32)(unsafe.Add(a, uint32(an+8))) = hJ<<19 | 1610612736
	hK = oH
	hL = cQ
	goto da
dh:
	hJ = cQ
	goto di
dc:
	hP = oF
	goto dd
de:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(eC == 1) != 0 {
		goto dj
	}
dk:
	goto df
dj:
	m.StepsLeft = b - 1
	Fn4355(m, an)
	a = m.M
	b = m.StepsLeft
	hQ = 1
	oK = m.G1
	if oK == hQ {
		hR = an
		hS = hM
		hT = hN
		hU = hQ
		goto s
	}
	goto dk
dg:
	m.G0 = cO + 16
	hV = an
	goto r
aB:
	hW = a1 + 20
	*(*int32)(unsafe.Add(a, uint32(hW))) = 0
	hX = a1 + 12
	*(*int64)(unsafe.Add(a, uint32(hX))) = 0
	by = hW
	bz = hX
	goto aC
aD:
	m.StepsLeft = b - 1
	oY = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		i = aY
		j = d
		k = aT
		l = by
		n = bz
		o = a1
		p = ax
		q = e
		r = w
		s = x
		t = h
		u = f
		v = 7
		goto a
	}
	cR = oY
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = cR
	H = aY
	I = d
	J = cR
	K = by
	L = bz
	D = a1
	N = ax
	O = e
	P = w
	Q = x
	R = h
	S = f
	goto b
aG:
	o2 = base.B2i32(e < w)
	if e < w {
		goto dl
	}
	hY = w
dm:
	ae = o2
	F = hY
	goto aH
dl:
	hY = e
	goto dm
aI:
	switch F {
	case 0:
	case 1:
		eT = ay
		c6 = ae
		iL = az
		iM = ad
		eU = ag
		goto aX
	case 2:
		eX = ay
		iQ = ae
		iR = az
		iS = ad
		eY = ag
		goto a2
	case 3:
		e2 = ay
		ba = d
		iX = ae
		iY = az
		iZ = ad
		e3 = ag
		i0 = V
		goto a7
	default:
		i7 = ay
		X = d
		fa = ae
		i8 = az
		fb = ad
		fc = ag
		fd = V
		fe = e
		bb = w
		G = F
		ff = h
		goto bc
	}
	o4 = *(*int32)(unsafe.Add(a, _consts[18]))
	bA = 0
	aA = o4
	goto aJ
aK:
	hZ = o5
	goto aL
aM:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(g == 8) != 0 {
		goto dn
	}
	eL = ag
do:
	pO = m.G1
	if pO == 0 {
		H = bA
		I = d
		J = ae
		K = aA
		L = ad
		D = eL
		N = V
		O = e
		P = w
		Q = F
		R = h
		S = f
		goto b
	}
	eM = eL
	goto aN
dn:
	cS = 0
	o7 = m.G1
	if o7 == 2 {
		goto dp
	}
	a3 = aA
	cT = 8199
	cU = 24
	h0 = cS
	h1 = cS
	h2 = cS
dq:
	pi = m.G1
	if pi == 2 {
		goto dr
	}
	eH = cS
ds:
	pp = m.G1
	if pp == 0 {
		goto dt
	}
	cW = h0
	bB = h1
	eI = h2
du:
	pu = m.G1
	h5 = 0
	if base.B2i32(pu == h5)|base.B2i32(eH == h5) != 0 {
		goto dv
	}
	ao = cU
dw:
	px = m.G1
	py = m.G1
	if py != 0 {
		goto dx
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	if ao&3 != 0 {
		eJ = a3
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a4&31 != 26 {
		eJ = a4
		goto g
	}
	if a4&127002 == 53274 {
		eJ = a4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a4 & -131078
	h9 = a4
	ia = h7
	ib = bB
dy:
	pA = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	ic = h9
	id = ia
	ie = ib
	ig = base.B2i32(pA&64 == 0)
dz:
	if ig != 0 {
		goto dA
	}
	ih = 1
dB:
	if ih != 0 {
		goto dC
	}
dD:
	pD = m.G1
	if pD == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pN = m.G1
	if pN == 1 {
		i = bA
		j = d
		k = ae
		l = aA
		n = ad
		o = ag
		p = V
		q = e
		r = w
		s = F
		t = h
		u = f
		v = 8
		goto a
	}
	eL = io
	goto do
dp:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 24
	pb = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(a2)))
	pd = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	pf = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	pg = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	ph = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = pc
	cT = ph
	cU = pd
	h0 = pe
	h1 = pf
	h2 = pg
	goto dq
u:
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = in
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 4
	pJ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ij
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ik
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = il
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = im
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = eI
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 24
	io = 0
	goto t
dr:
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl - 4
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	eH = po
	goto ds
dt:
	pq = m.G0
	cV = pq - 16
	m.G0 = cV
	h3 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = h3
	h4 = 12
	pr = *(*int32)(unsafe.Add(a, uint32(h3+28)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr+h4)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps+328)))
	cW = cV
	bB = pt
	eI = cV + h4
	goto du
dv:
	h6 = 1
	m.StepsLeft = b - 1
	pv = Fn4354(m, bB, a3, cT, h6, cU, eI)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == h6 {
		ij = a3
		ik = cT
		il = cU
		im = bB
		in = 0
		goto u
	}
	ao = pv
	goto dw
dx:
	ic = a3
	id = cT
	ie = bB
	ig = a3
	goto dz
g:
	cX = int32(uint32(h7-12) >> 2)
	eK = 127
	pz = base.B2i32(uint32(cX) < uint32(eK))
	if uint32(cX) < uint32(eK) {
		goto dF
	}
	h8 = eK
dG:
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = h8<<19 | 1610612736
	h9 = eJ
	ia = cX
	ib = pz
	goto dy
dF:
	h8 = cX
	goto dG
dA:
	ih = px
	goto dB
dC:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(eH == 1) != 0 {
		goto dH
	}
dI:
	goto dD
dH:
	m.StepsLeft = b - 1
	Fn4355(m, ao)
	a = m.M
	b = m.StepsLeft
	ii = 1
	pC = m.G1
	if pC == ii {
		ij = ic
		ik = id
		il = ao
		im = ie
		in = ii
		goto u
	}
	goto dI
dE:
	m.G0 = cW + 16
	io = ao
	goto t
aO:
	ip = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ip
	a6 = ip
	goto aP
aQ:
	eN = 0
	pR = m.G1
	if pR == 2 {
		goto dJ
	}
	eO = a6
	cY = aA
	cZ = 7
	c0 = 24
	iq = eN
	ir = eN
dK:
	p2 = m.G1
	if p2 == 2 {
		goto dL
	}
	eP = eN
dM:
	p9 = m.G1
	if p9 == 0 {
		goto dN
	}
	c1 = eO
	c2 = iq
	eR = ir
dO:
	qe = m.G1
	it = 0
	if base.B2i32(qe == it)|base.B2i32(eP == it) != 0 {
		goto dP
	}
	ap = c1
dQ:
	qh = m.G1
	qi = m.G1
	if qi != 0 {
		goto dR
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if ap&3 != 0 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c3&31 != 26 {
		goto h
	}
	if c3&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c3 & -131078
	ix = c3
	iy = iv
dS:
	qk = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	iz = ix
	iA = iy
	iB = base.B2i32(qk&64 == 0)
dT:
	if iB != 0 {
		goto dU
	}
	iC = 1
dV:
	if iC != 0 {
		goto dW
	}
dX:
	qn = m.G1
	if qn == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	qx = m.G1
	if qx == 1 {
		i = a6
		j = d
		k = ae
		l = aA
		n = ad
		o = eM
		p = V
		q = e
		r = w
		s = F
		t = h
		u = f
		v = 9
		goto a
	}
	a9 = iI
	goto aR
dJ:
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU - 24
	pV = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(pV)))
	pW = *(*int32)(unsafe.Add(a, uint32(a7)))
	pX = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	pZ = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	p0 = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	p1 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eO = pW
	cY = p1
	cZ = pX
	c0 = pY
	iq = pZ
	ir = p0
	goto dK
w:
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = iH
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 4
	qt = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = iE
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = iF
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = iG
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = eR
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 24
	iI = 0
	goto v
dL:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 4
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	eP = p8
	goto dM
dN:
	qa = m.G0
	eQ = qa - 16
	m.G0 = eQ
	is = 12
	qb = *(*int32)(unsafe.Add(a, uint32(eO+28)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb+is)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc+328)))
	c1 = qd
	c2 = eQ
	eR = eQ + is
	goto dO
dP:
	iu = 1
	m.StepsLeft = b - 1
	qf = Fn4354(m, c1, cY, cZ, iu, c0, eR)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == iu {
		iE = c1
		iF = cZ
		iG = c0
		iH = 0
		goto w
	}
	ap = qf
	goto dQ
dR:
	iz = cZ
	iA = c0
	iB = cY
	goto dT
h:
	c4 = int32(uint32(iv-12) >> 2)
	eS = 127
	qj = base.B2i32(uint32(c4) < uint32(eS))
	if uint32(c4) < uint32(eS) {
		goto dZ
	}
	iw = eS
d0:
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = iw<<19 | 1610612736
	ix = qj
	iy = c4
	goto dS
dZ:
	iw = c4
	goto d0
dU:
	iC = qh
	goto dV
dW:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(eP == 1) != 0 {
		goto d1
	}
d2:
	goto dX
d1:
	m.StepsLeft = b - 1
	Fn4355(m, ap)
	a = m.M
	b = m.StepsLeft
	iD = 1
	qm = m.G1
	if qm == iD {
		iE = ap
		iF = iz
		iG = iA
		iH = iD
		goto w
	}
	goto d2
dY:
	m.G0 = c2 + 16
	iI = ap
	goto v
aS:
	iJ = a9 + 20
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = a9 + 12
	*(*int64)(unsafe.Add(a, uint32(iK))) = 0
	bC = iJ
	bD = iK
	goto aT
aU:
	m.StepsLeft = b - 1
	qA = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		i = a6
		j = d
		k = ae
		l = bC
		n = bD
		o = a9
		p = V
		q = e
		r = w
		s = F
		t = h
		u = f
		v = 10
		goto a
	}
	c5 = qA
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	*(*int32)(unsafe.Add(a, uint32(bC))) = c5
	H = a6
	I = d
	J = c5
	K = bC
	L = bD
	D = a9
	N = V
	O = e
	P = w
	Q = F
	R = h
	S = f
	goto b
aY:
	if eT != 0 {
		goto d3
	}
	qE = *(*int32)(unsafe.Add(a, uint32(d+20)))
	eV = qE
d4:
	iN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	iO = *(*int32)(unsafe.Add(a, uint32(eV+iN<<2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = iO
	c7 = iO
	c8 = iN
	c9 = eV
	goto aZ
d3:
	eV = d + 12
	goto d4
a0:
	iP = 1
	m.StepsLeft = b - 1
	qG = Fn2960(m, iP, c)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == iP {
		i = c7
		j = d
		k = c6
		l = c8
		n = c9
		o = eU
		p = V
		q = e
		r = w
		s = F
		t = h
		u = f
		v = 11
		goto a
	}
	eW = qG
	goto a1
a3:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	iU = base.B2i32(iT <= eZ)
	if eX != 0 {
		goto d5
	}
	qK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	da = qK
d6:
	e0 = 2
	iV = *(*int32)(unsafe.Add(a, uint32(da+iT<<(uint(e0)%32))))
	iW = iU << (uint(e0) % 32)
	qL = *(*int32)(unsafe.Add(a, uint32(iW+(da+eZ<<(uint(e0)%32)))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = qL
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iV
	bE = c + 16
	db = iW
	dc = iV
	dd = da
	de = eZ
	df = iU
	goto a4
d5:
	da = d + 12
	goto d6
a5:
	m.StepsLeft = b - 1
	qN = Fn2960(m, 2, bE)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		i = bE
		j = db
		k = dc
		l = dd
		n = de
		o = eY
		p = df
		q = e
		r = w
		s = F
		t = h
		u = f
		v = 12
		goto a
	}
	e1 = qN
	goto a6
a8:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	i1 = aB + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	qR = base.B2i32(aB < aC)
	if aB < aC {
		goto d7
	}
	e4 = i1
d8:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+120))
	e5 = dg + 1
	i2 = dg + 2
	if aB < aC {
		goto d9
	}
	i3 = i1
ea:
	if e5 < i3 {
		goto eb
	}
	e6 = i2
ec:
	if aB < aC {
		goto ed
	}
	i4 = aC
ee:
	if dg < i4 {
		goto ef
	}
	e7 = e6
eg:
	if e2 != 0 {
		goto eh
	}
	qS = *(*int32)(unsafe.Add(a, uint32(ba+20)))
	bF = qS
ei:
	e8 = 2
	i5 = *(*int32)(unsafe.Add(a, uint32(bF+aC<<(uint(e8)%32))))
	i6 = *(*int32)(unsafe.Add(a, uint32(bF+e4<<(uint(e8)%32))))
	qT = *(*int32)(unsafe.Add(a, uint32(bF+e7<<(uint(e8)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = qT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i5
	bG = c + 32
	dh = e7
	di = bF
	dj = i5
	dk = i6
	dl = e4
	dm = e6
	dn = e5
	do = i2
	goto a9
d7:
	e4 = aB
	goto d8
d9:
	i3 = aC
	goto ea
eb:
	e6 = e5
	goto ec
ed:
	i4 = aB
	goto ee
ef:
	e7 = dg
	goto eg
eh:
	bF = ba + 12
	goto ei
ba:
	m.StepsLeft = b - 1
	qV = Fn2960(m, 3, bG)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		i = bG
		j = ba
		k = dh
		l = di
		n = dj
		o = e3
		p = dk
		q = dl
		r = dm
		s = dn
		t = do
		u = f
		v = 13
		goto a
	}
	e9 = qV
	goto bb
bd:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fg
	if 2 <= G {
		goto ej
	}
	je = fa
	jf = fg
	jg = fb
	jh = fd
	ji = fe
	jj = ff
	jk = f
ek:
	q0 = *(*int32)(unsafe.Add(a, _consts[18]))
	ds = q0
	bH = je
	fn = jf
	bI = jg
	dt = jh
	bJ = ji
	bK = jj
	fo = jk
	goto be
ej:
	aD = 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = aD << 2
	i9 = *(*int32)(unsafe.Add(a, uint32(fh+(c+112))))
	ja = aD + i9
	dp = 0
	fi = c - -64
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = i9 + dp
	jb = *(*int32)(unsafe.Add(a, uint32(fi)))
	qZ = base.B2i32(fj < jb)
	if fj < jb {
		fk = dp
		dq = fj
		goto en
	}
	jc = dp + 1
	if jc != aD {
		dp = jc
		fi = fi + 4
		goto em
	}
	fk = aD
	dq = ja
en:
	jd = 2
	dr = c - -64 + fk<<(uint(jd)%32)
	fl = (aD - fk) << (uint(jd) % 32)
	if fl != 0 {
		goto eo
	}
ep:
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq
	*(*int32)(unsafe.Add(a, uint32(fh+(c+160)))) = dq
	fm = aD + 1
	if G != fm {
		aD = fm
		goto el
	}
	je = fm
	jf = fl
	jg = dr
	jh = dq
	ji = fh
	jj = ja
	jk = qZ
	goto ek
eo:
	base.MemoryCopy(m, dr+4, dr, fl)
	goto ep
bf:
	m.StepsLeft = b - 1
	q2 = Fn2958(m, ds, G)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		i = ds
		j = X
		k = bH
		l = fn
		n = bI
		o = fc
		p = dt
		q = bJ
		r = bb
		s = G
		t = bK
		u = fo
		v = 14
		goto a
	}
	Y = q2
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if q5&32 != 0 {
		goto eq
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	bL = q6
er:
	if bb <= 0 {
		dy = bH
		dz = bI
		dA = dt
		dB = bJ
		dC = bb
		dD = bK
		goto x
	}
	bM = X + 12
	jl = 0
	if 2 <= G {
		goto es
	}
	jt = bH
	ju = bI
	ft = jl
	jv = bJ
	jw = bb
	jx = bK
et:
	jy = ft << 2
	re = *(*int32)(unsafe.Add(a, uint32(c+160+jy)))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if rf&32 != 0 {
		goto eu
	}
	rg = *(*int32)(unsafe.Add(a, uint32(X+20)))
	jz = rg
ev:
	rh = *(*int32)(unsafe.Add(a, uint32(jz+re<<2)))
	*(*int32)(unsafe.Add(a, uint32(bL+jy))) = rh
	dy = jt
	dz = ju
	dA = ft
	dB = jv
	dC = jw
	dD = jx
x:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 60
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dE&8192 != 0 {
		goto ew
	}
	jB = Y + 12
	*(*int32)(unsafe.Add(a, uint32(jB))) = G
	H = jB
	I = X
	J = dy
	K = dE
	L = dz
	D = Y
	N = dA
	O = dB
	P = dC
	Q = G
	R = dD
	S = bL
	goto b
eq:
	bL = Y + 12
	goto er
es:
	jm = 1
	if G <= jm {
		goto ex
	}
	fp = G
ey:
	fq = fp & 14
	du = X + 20
	dv = c + 160
	dw = bL
	jn = jl
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if q7&32 != 0 {
		goto eA
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(du)))
	jo = q8
eB:
	q9 = *(*int32)(unsafe.Add(a, uint32(dv)))
	ra = *(*int32)(unsafe.Add(a, uint32(jo+q9<<2)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ra
	jp = 4
	fr = *(*int32)(unsafe.Add(a, uint32(dv+jp)))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if rb&32 != 0 {
		goto eC
	}
	rc = *(*int32)(unsafe.Add(a, uint32(du)))
	jq = rc
eD:
	jr = 2
	rd = *(*int32)(unsafe.Add(a, uint32(jq+fr<<(uint(jr)%32))))
	*(*int32)(unsafe.Add(a, uint32(dw+jp))) = rd
	js = 8
	fs = dw + js
	dx = jn + jr
	if fq != dx {
		dv = dv + js
		dw = fs
		jn = dx
		goto ez
	}
	if fp&1 == 0 {
		dy = bM
		dz = fs
		dA = dx
		dB = du
		dC = fr
		dD = fq
		goto x
	}
	jt = bM
	ju = fs
	ft = dx
	jv = du
	jw = fr
	jx = fq
	goto et
ex:
	fp = jm
	goto ey
eA:
	jo = bM
	goto eB
eC:
	jq = bM
	goto eD
eu:
	jz = bM
	goto ev
ew:
	jA = dE&-4161537 | G<<15
	*(*int32)(unsafe.Add(a, uint32(Y))) = jA
	H = jA
	I = X
	J = dy
	K = dE
	L = dz
	D = Y
	N = dA
	O = dB
	P = dC
	Q = G
	R = dD
	S = bL
	goto b
bj:
	rj = base.I32_div_s(C, int32(128))
	if C <= 2559 {
		dH = rj
		goto i
	}
	if uint32(C) <= 5119 {
		dH = int32(uint32(C) >> 6)
		goto i
	}
	if uint32(C) <= 10239 {
		dH = int32(uint32(C) >> 5)
		goto i
	}
	dH = int32(uint32(C) >> 4)
i:
	rk = base.I32_div_s(dH, int32(2))
	aE = base.B2i32(rk < y)
	goto bk
bl:
	jD = rl
	goto bm
bn:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(g == 15) != 0 {
		goto eE
	}
	W = dG
eF:
	r4 = m.G1
	if r4 == 0 {
		goto eG
	}
	dK = dF
eH:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(g == 16) != 0 {
		goto eI
	}
	A = bN
eJ:
	sz = m.G1
	if sz == 0 {
		goto eK
	}
	dM = dK
eL:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(g == 17) != 0 {
		goto eM
	}
	aa = bd
eN:
	sE = m.G1
	if sE == 0 {
		goto eO
	}
	jV = dM
	jW = aE
	jX = bc
	jY = C
	bh = bf
eP:
	bR = jV
	bS = jW
	bT = jX
	bU = jY
	fC = be
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(g == 18) != 0 {
		goto eR
	}
	fD = fC
eS:
	sK = m.G1
	if sK == 0 {
		goto eT
	}
	j3 = bR
	aq = bS
	j4 = bT
	bV = bU
	bW = fD
eU:
	sL = m.G1
	if sL == 0 {
		goto eV
	}
	fG = j3
	fH = j4
eW:
	sM = m.G1
	if sM == 0 {
		goto eX
	}
	ka = fG
	bj = z
	kb = aq
	kc = fH
	aF = y
eY:
	kd = ka
	fK = Z
	ar = kb
	ke = kc
	fL = bV
	dO = bW
	as = bh
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sP = m.G1
	if sP == 0 {
		goto e0
	}
	dP = kd
	ah = ke
e1:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(g == 19) != 0 {
		goto e2
	}
	dQ = fK
e3:
	sU = m.G1
	if sU == 0 {
		goto e4
	}
	dR = dP
	bk = fL
e5:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(g == 20) != 0 {
		goto e6
	}
	dS = dR
e7:
	sZ = m.G1
	if sZ == 0 {
		goto e8
	}
	dT = dQ
	bZ = dO
e9:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(g == 21) != 0 {
		goto fa
	}
	fM = dT
fb:
	s4 = m.G1
	if s4 == 0 {
		goto fc
	}
	kj = dS
	kk = ar
	kl = as
fd:
	dV = kj
	b0 = bj
	b1 = fM
	b2 = kk
	b3 = ah
	b4 = bk
	b5 = aF
	b6 = bZ
	b7 = kl
j:
	s6 = m.G1
	if s6 == 0 {
		goto fe
	}
	fN = dV
	ai = b0
	bl = b1
	ko = b2
	dW = b3
	fO = aa
	b8 = b4
	bm = b5
	dX = b6
	b9 = b7
	ca = A
	cb = W
	goto bo
eE:
	bg = 0
	rn = m.G1
	if rn == 2 {
		goto ff
	}
	fu = bg
	fv = bg
	bP = 17956048
	jE = bg
	jF = bg
fg:
	rx = m.G1
	if rx == 2 {
		goto fh
	}
	fw = bg
fi:
	rE = m.G1
	if rE == 0 {
		goto fj
	}
	fy = jE
	jH = bg
	dI = jF
fk:
	rH = m.G1
	if rH == 0 {
		goto fl
	}
	dJ = fu
fm:
	rJ = m.G1
	jI = 0
	if base.B2i32(rJ == jI)|base.B2i32(fw == jI) != 0 {
		goto fn
	}
fo:
	rL = m.G1
	if rL == 0 {
		goto fp
	}
	fz = dJ
fq:
	rM = m.G1
	if rM == 0 {
		goto fr
	}
	fA = dI
fs:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(fw == 1) != 0 {
		goto ft
	}
	jL = bP
fu:
	rT = m.G1
	if rT == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	r3 = m.G1
	if r3 == 1 {
		i = dF
		j = z
		k = Z
		l = aE
		n = bc
		o = bd
		p = C
		q = y
		r = be
		s = bf
		t = bN
		u = dG
		v = 15
		goto a
	}
	W = jP
	goto eF
ff:
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq - 20
	rr = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(rr)))
	rs = *(*int32)(unsafe.Add(a, uint32(bO)))
	rt = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ru = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	rv = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	rw = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	fu = rs
	fv = rt
	bP = ru
	jE = rw
	jF = rv
	goto fg
z:
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = jO
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY + 4
	rZ = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jM
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = jN
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = fy
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 + 20
	jP = 0
	goto y
fh:
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 4
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	fw = rD
	goto fi
fj:
	rF = m.G0
	fx = rF - 16
	m.G0 = fx
	jG = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = jG
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(bP+60))))
	fy = fx
	jH = base.B2i32(rG&2 == 0)
	dI = jG
	goto fk
fl:
	if jH != 0 {
		fz = fu
		goto fq
	}
	rI = *(*int32)(unsafe.Add(a, _consts[7]))
	dJ = rI
	goto fm
fn:
	jJ = 0
	m.StepsLeft = b - 1
	Fn3887(m, dJ, 16908128, jJ)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		jM = dJ
		jN = dI
		jO = jJ
		goto z
	}
	goto fo
fp:
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	rN = *(*int32)(unsafe.Add(a, uint32(dI+28)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN+12)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO+328)))
	fA = rP
	goto fs
ft:
	m.StepsLeft = b - 1
	rR = Fn4365(m, fA, fz, 0, fv, bP, 24)
	a = m.M
	b = m.StepsLeft
	jK = 1
	rS = m.G1
	if rS == jK {
		jM = fz
		jN = fA
		jO = jK
		goto z
	}
	jL = rR
	goto fu
fv:
	m.G0 = fy + 16
	jP = jL
	goto y
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = W
	dK = W + 20
	goto eH
eI:
	r6 = m.G1
	if r6 == 2 {
		goto fw
	}
	dL = y
fx:
	sd = m.G1
	se = m.G1
	if se == 2 {
		goto fy
	}
	jQ = 0
fz:
	if base.B2i32(sd == 0)|base.B2i32(jQ == 0) != 0 {
		goto fA
	}
	jR = dL
fB:
	sn = m.G1
	if sn == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	sy = m.G1
	if sy == 1 {
		i = dK
		j = z
		k = Z
		l = aE
		n = bc
		o = bd
		p = C
		q = y
		r = be
		s = bf
		t = bN
		u = W
		v = 16
		goto a
	}
	A = jT
	goto eJ
fw:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 4
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	dL = sc
	goto fx
fD:
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = 0
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	jS = 4
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss + jS
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(su))) = dL
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + jS
	jT = 0
	goto A
fy:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 4
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	jQ = sk
	goto fz
fA:
	m.StepsLeft = b - 1
	sl = Fn7342(m, 18073952, dL)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		goto fD
	}
	jR = sl
	goto fB
fC:
	jT = jR
	goto A
eK:
	*(*int32)(unsafe.Add(a, uint32(dK))) = A
	sA = *(*int32)(unsafe.Add(a, _consts[18]))
	dM = sA
	goto eL
eM:
	m.StepsLeft = b - 1
	sC = Fn2958(m, dM, y)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		i = dM
		j = z
		k = Z
		l = aE
		n = bc
		o = bd
		p = C
		q = y
		r = be
		s = bf
		t = A
		u = W
		v = 17
		goto a
	}
	aa = sC
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aa
	jU = 0
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if sF&32 != 0 {
		goto fE
	}
	sG = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	fB = sG
fF:
	jV = fB
	jW = jU
	jX = C - 1
	jY = jU
	bh = fB
	goto eP
fE:
	fB = aa + 12
	goto fF
eR:
	m.StepsLeft = b - 1
	sI = Fn6670(m, Z, bT)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		i = bR
		j = z
		k = Z
		l = bS
		n = bT
		o = aa
		p = bU
		q = y
		r = fC
		s = bh
		t = A
		u = W
		v = 18
		goto a
	}
	fD = sI
	goto eS
eT:
	fE = bU + fD
	*(*int32)(unsafe.Add(a, uint32(bR))) = fE
	if bS < fE {
		goto fG
	}
	fF = bS
fH:
	jZ = 1
	j0 = bT - jZ
	j1 = bR + 4
	dN = bU + jZ
	j2 = base.B2i32(y != dN)
	if y != dN {
		bR = j1
		bS = fF
		bT = j0
		bU = dN
		fC = j2
		goto eQ
	}
	j3 = j1
	aq = fF
	j4 = j0
	bV = dN
	bW = j2
	goto eU
fG:
	fF = fE
	goto fH
eV:
	j5 = *(*int32)(unsafe.Add(a, uint32(z)))
	fG = base.B2i32(j5&8192 == 0)
	fH = j5
	goto eW
eX:
	if fG == 0 {
		goto fI
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	j6 = base.B2i32(bX <= aq)
	if j6 == 0 {
		goto fJ
	}
	dV = j6
	b0 = z
	b1 = Z
	b2 = aq
	b3 = bX
	b4 = bV
	b5 = 0
	b6 = bW
	b7 = bh
	goto j
B:
	j9 = base.B2i32(bY <= 0)
	if bY <= 0 {
		dV = j9
		b0 = fJ
		b1 = Z
		b2 = aq
		b3 = fI
		b4 = bV
		b5 = bY
		b6 = bW
		b7 = bh
		goto j
	}
	ka = j9
	bj = fJ
	kb = 0
	kc = fI
	aF = bY
	goto eY
fK:
	if uint32(y) < uint32(bi) {
		goto fL
	}
	j8 = bi
fM:
	fI = bi
	bY = j8
	fJ = z + 12
	goto B
fI:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	bi = int32(uint32(fH)>>15) & 127
	sN = base.B2i32(aq < bi)
	if aq < bi {
		goto fK
	}
	dV = sN
	b0 = z
	b1 = Z
	b2 = aq
	b3 = bi
	b4 = bV
	b5 = 0
	b6 = bW
	b7 = bh
	goto j
fJ:
	if y < bX {
		goto fN
	}
	j7 = bX
fO:
	sO = *(*int32)(unsafe.Add(a, uint32(z+20)))
	fI = bX
	bY = j7
	fJ = sO
	goto B
fN:
	j7 = y
	goto fO
fL:
	j8 = y
	goto fM
e0:
	sQ = *(*int32)(unsafe.Add(a, uint32(as)))
	dP = c + 60
	ah = sQ
	goto e1
e2:
	m.StepsLeft = b - 1
	sS = Fn7354(m, A, ar, dP)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		i = dP
		j = bj
		k = fK
		l = ar
		n = ah
		o = aa
		p = fL
		q = aF
		r = dO
		s = as
		t = A
		u = W
		v = 19
		goto a
	}
	dQ = sS
	goto e3
e4:
	sV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dR = c + 60
	bk = sV
	goto e5
e6:
	m.StepsLeft = b - 1
	sX = Fn7354(m, A, ah, dR)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == 1 {
		i = dR
		j = bj
		k = dQ
		l = ar
		n = ah
		o = aa
		p = bk
		q = aF
		r = dO
		s = as
		t = A
		u = W
		v = 20
		goto a
	}
	dS = sX
	goto e7
e8:
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if dQ != 0 {
		goto fP
	}
	kf = ar
fQ:
	dT = kf
	bZ = s0
	goto e9
fP:
	kf = bk
	goto fQ
fa:
	m.StepsLeft = b - 1
	s2 = Fn7357(m, A, ah, dT)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		i = dS
		j = bj
		k = dT
		l = ar
		n = ah
		o = aa
		p = bk
		q = aF
		r = bZ
		s = as
		t = A
		u = W
		v = 21
		goto a
	}
	fM = s2
	goto fb
fc:
	if dS != 0 {
		goto fR
	}
	kg = ah
fS:
	s5 = *(*int32)(unsafe.Add(a, uint32(bj+kg<<2)))
	*(*int32)(unsafe.Add(a, uint32(as))) = s5
	kh = as + 4
	dU = ar + 1
	ki = base.B2i32(aF != dU)
	if aF != dU {
		kd = ki
		fK = fM
		ar = dU
		ke = ah
		fL = bk
		dO = bZ
		as = kh
		goto eZ
	}
	kj = ki
	kk = dU
	kl = kh
	goto fd
fR:
	kg = bZ
	goto fS
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 112
	km = 20
	*(*int32)(unsafe.Add(a, uint32(W+km))) = 0
	s7 = *(*int32)(unsafe.Add(a, uint32(A+km)))
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if !(5 <= uint32(s8)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, s7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, A)
	a = m.M
	b = m.StepsLeft
	kn = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = kn
	s9 = *(*int32)(unsafe.Add(a, uint32(kn)))
	kN = s9
	fW = b0
	fX = b1
	kO = b2
	fY = b3
	bn = aa
	fZ = b4
	cd = b5
	f0 = b6
	f1 = b7
	f2 = A
	f3 = W
	goto bG
bp:
	if fN != 0 {
		goto fT
	}
	tb = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	kp = tb
fU:
	tc = *(*int32)(unsafe.Add(a, _consts[18]))
	dY = tc
	at = kp
	goto bq
fT:
	kp = int32(uint32(dW)>>15) & 127
	goto fU
br:
	m.StepsLeft = b - 1
	te = Fn2958(m, dY, at)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		i = dY
		j = ai
		k = bl
		l = at
		n = dW
		o = fO
		p = b8
		q = bm
		r = dX
		s = b9
		t = ca
		u = cb
		v = 22
		goto a
	}
	B = te
	goto bs
bt:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	th = base.B2i32(kq&32 == 0)
	if kq&32 == 0 {
		goto fV
	}
	ks = th
	kt = ai + 12
fW:
	fP = ks
	dZ = kt
	goto bu
fV:
	kr = ai + 20
	ti = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = kr
	kt = ti
	goto fW
bv:
	m.StepsLeft = b - 1
	Fn2962(m, B, 0, at, dZ, B)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		i = fP
		j = ai
		k = bl
		l = at
		n = dZ
		o = B
		p = b8
		q = bm
		r = dX
		s = b9
		t = ca
		u = cb
		v = 23
		goto a
	}
	goto bw
bx:
	ku = *(*int32)(unsafe.Add(a, uint32(B)))
	if ku&8192 != 0 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(B+12))) = at
fY:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(B+4))) = fQ
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c + 204
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = B
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	tm = base.B2i32(kv&32 == fQ)
	if kv&32 == fQ {
		goto fZ
	}
	kx = tm
	ky = B + 12
f0:
	kz = kx
	kA = ky
	kB = b8 - 1
	kC = bm
	goto by
fX:
	*(*int32)(unsafe.Add(a, uint32(B))) = ku&-4161537 | at<<15
	goto fY
fZ:
	kw = B + 20
	tn = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = kw
	ky = tn
	goto f0
bA:
	m.StepsLeft = b - 1
	tp = Fn6670(m, bl, cc)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == 1 {
		i = fR
		j = ai
		k = bl
		l = aG
		n = cc
		o = B
		p = d0
		q = bm
		r = fS
		s = b9
		t = ca
		u = cb
		v = 24
		goto a
	}
	fT = tp
	goto bB
bC:
	d1 = aG + fT<<2
	fU = *(*int32)(unsafe.Add(a, uint32(d1)))
	ts = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ts
	*(*int32)(unsafe.Add(a, uint32(aG))) = fU
	kD = 1
	kE = cc - kD
	kF = aG + 4
	fV = d0 - kD
	if fV != 0 {
		fR = d1
		aG = kF
		cc = kE
		d0 = fV
		fS = fU
		goto bz
	}
	kG = d1
	kH = kF
	kI = kE
	kJ = fV
	kK = fU
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 160
	kL = B + 4
	tu = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(kL))) = tu
	kM = kL
	goto bF
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if d2&8192 == 0 {
		kQ = bn + 12
		*(*int32)(unsafe.Add(a, uint32(kQ))) = cd
		kR = kQ
		kS = d2
		goto bI
	}
	kP = d2&-4161537 | cd<<15
	*(*int32)(unsafe.Add(a, uint32(bn))) = kP
	H = kP
	I = fW
	J = fX
	K = d2
	L = fY
	D = bn
	N = fZ
	O = cd
	P = f0
	Q = f1
	R = f2
	S = f3
	goto b
bJ:
	m.G0 = c + 208
	m.StepsLeft = b
	return D
bL:
	ty = *(*int32)(unsafe.Add(a, _consts[20]))
	f4 = ty
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3887(m, f4, 16830227, 0)
	a = m.M
	b = m.StepsLeft
	tA = m.G1
	if tA == 1 {
		i = f4
		j = kU
		k = kV
		l = kW
		n = kX
		o = kY
		p = kZ
		q = k0
		r = k1
		s = k2
		t = k3
		u = k4
		v = 25
		goto a
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3187(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, jR, jS, jT, jU, jV, ap, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var f, p, f6, bD, bf, bE, bF, f7, bG, j5, j6, j7, j8, j9, ka, kb int32
	var e, kc, kd, f8, bg, d, ke, f9, kf, ga, kg, kh, cT, ki, gb, kj int32
	var cU, gc, kk, kl, gd, cV, bH, bI, bh, aO, l, km, cW, at, ge, kn int32
	var cX, ko, bi, gf, cY, cZ, bJ, c0, kp, gg, kq, kr, ks, gh, c1, c2 int32
	var au, c3, q, kt, ku, kv, gi, c4, c5, c6, bK, kw, bL, c7, c8, gj int32
	var c9, bM, bN, da, kx, gk, ky, kz, kA, kB, kC, db, kD, kE, kF, bO int32
	var dc, gl, kG, kH, kI, kJ, kK, kL, kM, gm, kN, kO, dd, kP, gn, kQ int32
	var kR, gp, kS, kT, kU, kV, kW, kX, kY, de, kZ, k0, k1, gq, k2, df int32
	var k3, bP, am, an, k4, bj, k5, ao, k6, k7, k8, g, k9, la, bk, lb int32
	var bQ, lc, bR, ld, le, lf, lg, lh, bS, li, lj, lk, ll, bT, dg, gr int32
	var gs, lm, ln, lo, lp, lq, lr, ls, gt, lt, lu, lv, dh, di, lw, gu int32
	var lx, ly, gv, lz, lA, lB, lC, lD, lE, lF, bU, lG, lH, lI, gw, lJ int32
	var bl, lK, gx, lL, lM, dj, lN, dk, gy, bV, lO, gz, dl, lP, bW, lQ int32
	var lR, lS, lT, lU, bX, lV, lW, lX, lY, bY, dm, gA, gB, lZ, l2, l3 int32
	var l4, l5, l6, l7, gC, l8, l9, ma, dn, do, mb, gD, mc, md, gE, me int32
	var mf, mg, mh, mi, mj, mk, bZ, ml, mm, mn, gF, mo, bm, mp, gG, gH int32
	var gI, mq, gJ, gK, b0, av, aq, mr, ms, mt, mu, dp, mv, gL, gM, aC int32
	var gN, gO, dq, dr, ds, mw, mx, dt, du, dv, dw, b1, bn, bo, aD, aP int32
	var my, gP, mz, mA, gQ, mB, mC, dx, b2, gR, mD, mE, gS, gT, dy, dz int32
	var dA, gU, mF, gV, aE, mG, mH, gW, mI, mJ, gX, mK, mL, dB, mM, gY int32
	var gZ, g0, dC, n, o, r, s, t, u, v, w, mN, mO, mP, mQ, mR int32
	var mS, K, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, aF, g1 int32
	var g2, g3, g4, j, aQ, b3, aw, g5, bp, ax, m5, m6, m7, m8, m9, na int32
	var nb, y, nc, nd, dD, g6, g7, ne, g8, nf, g9, ha, dE, dF, b4, c int32
	var hb, k, ng, dG, b5, dH, hc, hd, dI, b6, nh, dJ, b7, b8, b9, ni int32
	var he, hf, nj, nk, nl, nm, nn, dK, no, np, nq, ca, dL, hg, nr, ns int32
	var nt, nu, nv, nw, nx, hh, ny, nz, dM, nA, hi, nB, nC, hj, nD, nE int32
	var nF, nG, nH, nI, nJ, dN, nK, nL, nM, hk, nN, dO, nO, ay, L, aR int32
	var cb, nP, bq, dP, hl, nQ, cc, aS, x, z, nR, nS, cd, nT, dQ, nU int32
	var nV, h, nW, nX, nY, nZ, hm, br, ce, dR, dS, n0, n1, n2, n3, n4 int32
	var n5, n6, n7, hn, n8, n9, aT, ho, oa, bs, hp, cf, hq, hr, hs, ob int32
	var oc, az, cg, od, oe, ht, of, dT, dU, og, dV, hu, oh, hv, hw, oi int32
	var oj, ok, ol, om, on, oo, op, oq, hx, dW, dX, dY, or, hy, bt, ch int32
	var aU, hz, hA, os, ci, ot, dZ, hB, aG, d0, cj, ou, ov, ow, ck, ox int32
	var hC, hD, oy, oz, hE, hF, d1, aV, hG, al, oA, hH, oB, hI, oC, oD int32
	var oE, hJ, aW, aH, ar, oF, hK, oG, aX, hL, d2, oH, oI, hM, d3, oJ int32
	var d4, hN, hO, oK, oL, hP, d5, hQ, cl, d6, cm, cn, d7, aA, bu, co int32
	var oM, cp, oN, oO, oP, oQ, oR, cq, oS, oT, oU, oV, cr, d8, hR, hS int32
	var oW, oX, oY, oZ, o0, o1, o2, hT, o3, o4, o5, d9, ea, o6, hU, o7 int32
	var o8, hV, o9, pa, pb, pc, pd, pe, pf, cs, pg, ph, pi, hW, pj, bv int32
	var pk, hX, pl, pm, aY, eb, hY, pn, ct, hZ, h0, po, h1, h2, h3, aZ int32
	var ec, aB, ed, h4, a0, pp, h5, pq, h6, h7, h8, a1, aI, cu, pr, h9 int32
	var ia, cv, cw, ps, bw, pt, pu, pv, pw, px, aJ, py, pz, pA, pB, pC int32
	var pD, pE, ee, bx, ef, ib, ic, cx, cy, pF, pG, pH, pI, pJ, pK, pL int32
	var cz, pM, pN, id, cA, cB, pO, pP, cC, pQ, ie, ig, pR, pS, by, pT int32
	var ih, cD, pU, ii, pV, ij, pW, a2, pX, ik, pY, il, eg, eh, pZ, p0 int32
	var p1, ei, p2, ej, ek, el, em, en, p3, p4, p5, p6, p7, p8, aK, p9 int32
	var qa, qb, im, qc, in, a3, io, qd, ip, iq, cE, cF, qe, qf, qg, ir int32
	var qh, cG, qi, is, it, iu, qj, iv, bz, bA, a4, a5, bB, a6, qk, ql int32
	var eo, ep, iw, qm, ix, qn, qo, iy, cH, cI, eq, qp, qq, qr, iz, qs int32
	var qt, iA, er, iB, iC, iD, iE, iF, iG, iH, iI, iJ, qu, es, et, eu int32
	var ev, cJ, ew, ex, ey, ez, eA, qv, iK, qw, qx, qy, qz, qA, iL, qB int32
	var qC, eB, iM, qD, qE, qF, qG, qH, qI, qJ, iN, qK, qL, eC, qM, eD int32
	var eE, qN, iO, qO, qP, qQ, qR, qS, qT, qU, qV, iP, qW, qX, qY, qZ int32
	var q0, eF, eG, iQ, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, q1, q2, cK, q3, q4, q5, e1, e2 int32
	var iR, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, q6, q7, cL, q8, q9, ra, iS, iT, iU, fn, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, rb, je, rc, rd, re, rf, rg, jf, rh, ri, fo, jg, rj, rk int32
	var rl, rm, rn, ro, rp, jh, rq, rr, cM, rs, fp, fq, rt, ji, ru, rv int32
	var rw, rx, ry, rz, rA, rB, jj, rC, rD, rE, rF, rG, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, rH, rI, rJ, rK, rL, rM, ak, rN, rO, rP, fr, fs, ft int32
	var fu, fv, jk, jl, fw, fx, fy, jm, rQ, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, a7, a8, a9, ba, bb, aL, bc, bd, aM, be, rR, fz, cN int32
	var fA, fB, fC, fD, fE, fF, fG, fH, rS, jx, rT, rU, rV, rW, rX, jy int32
	var rY, rZ, fI, jz, r0, r1, r2, r3, r4, r5, r6, jA, r7, r8, fJ, r9 int32
	var fK, fL, sa, jB, sb, sc, sd, se, sf, sg, sh, si, jC, sj, sk, sl int32
	var sm, sn, jD, fM, fN, fO, fP, fQ, fR, fS, fT, fU, so, sp, cO, sq int32
	var sr, ss, jE, fV, fW, fX, fY, fZ, f0, f1, f2, f3, st, su, cP, sv int32
	var sw, sx, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, sy, sz, f4, sA int32
	var sB, sC, A, B, C, D, E, F, G, H, I, J, sD, sE, sF, sG int32
	var sH, sI, as, sJ, sK, sL int32
	var sM, sN, sO, sP, aN, cQ, bC, jP, cR, jQ, f5, cS int64
	i = 0
	jR = m.G1
	if jR == 2 {
		goto w
	}
	f = l0
	p = l1
	f6 = i
	bD = i
	bf = i
	bE = i
	bF = i
	f7 = i
	bG = i
x:
	j5 = m.G1
	if j5 == 2 {
		goto y
	}
	e = i
z:
	kc = m.G1
	if kc == 0 {
		goto A
	}
	bg = f6
	d = f7
B:
	ke = m.G1
	if bg != 0 {
		goto C
	}
	f9 = 1
D:
	if f9 != 0 {
		goto E
	}
	gb = bE
F:
	kj = m.G1
	if kj == 0 {
		goto G
	}
	bH = bg
	bI = bD
	bh = gb
	aO = bF
	l = bG
H:
	km = m.G1
	if km == 0 {
		goto I
	}
	cY = bH
	cZ = bI
	bJ = bf
	c0 = bh
J:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(e == 1) != 0 {
		goto K
	}
L:
	kr = m.G1
	if kr == 0 {
		goto M
	}
	gh = aO
N:
	c1 = cY
	c2 = cZ
	au = bJ
	c3 = c0
	q = gh
g:
	kt = m.G1
	if kt == 0 {
		goto O
	}
	c5 = c1
	c6 = c2
	bK = c3
P:
	kw = m.G1
	if kw|c5 == 0 {
		goto Q
	}
	bM = c5
	bN = c6
	da = bK
R:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	df = da
T:
	k3 = m.G1
	if k3 == 0 {
		a7 = f
		a8 = p
		a9 = bM
		ba = bN
		bb = au
		aL = df
		bc = e
		bd = q
		aM = d
		be = l
		goto c
	}
	bP = bM
	am = bN
	an = df
U:
	k4 = m.G1
	if k4 == 0 {
		goto V
	}
	bj = bP
W:
	k5 = m.G1
	if k5 == 0 {
		goto X
	}
	ao = au
Y:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	g = p
aa:
	k9 = m.G1
	if k9 == 0 {
		goto ab
	}
	bk = bj
ac:
	lb = m.G1
	if lb == 0 {
		goto ad
	}
	bQ = bk
ae:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
	bl = an
ag:
	lK = m.G1
	if lK == 0 {
		goto ah
	}
	gy = bQ
	bV = bl
ai:
	lO = m.G1
	if lO == 0 {
		goto aj
	}
	dl = gy
ak:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
	bm = bV
am:
	mp = m.G1
	if mp != 0 {
		goto an
	}
	gG = bm + 16
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	gI = base.B2i32(gH&32 == 0)
	if gH&32 == 0 {
		b0 = gI
		av = bm
		aq = gG
		goto h
	}
	mq = *(*int32)(unsafe.Add(a, uint32(gG)))
	gJ = gI
	gK = mq
ao:
	b0 = gJ
	av = bm
	aq = gK
h:
	mr = m.G1
	if mr == 0 {
		goto ap
	}
aq:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(e == 6) != 0 {
		goto ar
	}
	dp = b0
as:
	mv = m.G1
	if mv == 0 {
		goto at
	}
	b1 = f
	bn = dp
	bo = ao
	aD = q
	aP = l
au:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(e == 7) != 0 {
		goto av
	}
	gQ = b1
aw:
	mB = m.G1
	if mB == 0 {
		goto ax
	}
	n = gQ
	o = g
	r = bn
	s = aq
	t = bo
	u = av
	v = aD
	w = aP
ay:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(e == 8) != 0 {
		goto az
	}
	jn = n
	jo = o
	jp = r
	jq = s
	jr = t
	js = u
	jt = e
	ju = v
	jv = d
	jw = w
aA:
	a7 = jn
	a8 = jo
	a9 = jp
	ba = jq
	bb = jr
	aL = js
	bc = jt
	bd = ju
	aM = jv
	be = jw
c:
	rR = m.G1
	if rR == 0 {
		goto aB
	}
	fz = a7
	cN = a8
	fA = a9
	fB = ba
	fC = bb
	fD = aL
	fE = bc
	fF = bd
	fG = aM
	fH = be
aC:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(fE == 9) != 0 {
		goto aD
	}
aE:
	sn = m.G1
	if sn == 0 {
		goto aF
	}
	jD = fz
	fM = cN
	fN = fA
	fO = fB
	fP = fC
	fQ = fD
	fR = fE
	fS = fF
	fT = fG
	fU = fH
aG:
	so = m.G1
	if so == 0 {
		goto aH
	}
	cO = jD
aI:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(fR == 10) != 0 {
		goto aJ
	}
aK:
	ss = m.G1
	if ss == 0 {
		goto aL
	}
	jE = cO
	fV = fM
	fW = fN
	fX = fO
	fY = fP
	fZ = fQ
	f0 = fR
	f1 = fS
	f2 = fT
	f3 = fU
aM:
	st = m.G1
	if st == 0 {
		goto aN
	}
	cP = jE
aO:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(f0 == 11) != 0 {
		goto aP
	}
aQ:
	sx = m.G1
	if sx == 0 {
		goto aR
	}
	jF = cP
	jG = fV
	jH = fW
	jI = fX
	jJ = fY
	jK = fZ
	jL = f0
	jM = f1
	jN = f2
	jO = f3
aS:
	sy = m.G1
	if sy == 0 {
		goto aT
	}
	f4 = jF
aU:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(jL == 12) != 0 {
		goto aV
	}
aW:
	sC = m.G1
	if sC == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 36
	jV = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(ap)))
	jX = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	j0 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	j1 = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	j2 = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	j3 = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	j4 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f = jW
	p = j4
	f6 = jX
	bD = jY
	bf = jZ
	bE = j0
	bF = j1
	f7 = j2
	bG = j3
	goto x
a:
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = J
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 4
	sI = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(as))) = A
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(as)+32)) = I
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 36
	m.StepsLeft = b
	return 0
y:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	e = kb
	goto z
A:
	kd = m.G0
	f8 = kd - 16
	m.G0 = f8
	bg = base.B2i32(f&1 == 0)
	d = f8
	goto B
C:
	f9 = ke
	goto D
E:
	kf = m.G1
	ga = 0
	if base.B2i32(kf == ga)|base.B2i32(e == ga) != 0 {
		goto aY
	}
	cT = bE
aZ:
	ki = m.G1
	if ki == 0 {
		a7 = f
		a8 = p
		a9 = bg
		ba = bD
		bb = bf
		aL = cT
		bc = e
		bd = bF
		aM = d
		be = bG
		goto c
	}
	gb = cT
	goto F
aY:
	m.StepsLeft = b - 1
	kg = Fn5829(m, f, p)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		A = f
		B = p
		C = bg
		D = bD
		E = bf
		F = bE
		G = bF
		H = d
		I = bG
		J = 0
		goto a
	}
	cT = kg
	goto aZ
G:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	gc = cU & 16384
	if gc != 0 {
		goto a0
	}
	kk = *(*int32)(unsafe.Add(a, uint32(f+16)))
	kl = *(*int32)(unsafe.Add(a, uint32(f+12)))
	gd = kk
	cV = kl
a1:
	bH = base.B2i32(cV == 0)
	bI = gd
	bh = cV
	aO = cU
	l = gc
	goto H
a0:
	gd = f + 12
	cV = int32(uint32(cU)>>15) & 511
	goto a1
I:
	if bH != 0 {
		c1 = bH
		c2 = bI
		au = bf
		c3 = bh
		q = aO
		goto g
	}
	cW = bI + bh<<2 - 4
	at = bh
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at != 1 {
		goto a3
	}
	cX = at
a4:
	if l == 0 {
		goto a5
	}
	bi = int32(uint32(aO)>>15) & 511
a6:
	gf = base.B2i32(uint32(bi) <= uint32(at))
	if uint32(bi) <= uint32(at) {
		c1 = gf
		c2 = bi
		au = at
		c3 = cX
		q = aO
		goto g
	}
	cY = gf
	cZ = bi
	bJ = at
	c0 = cX
	goto J
a3:
	ge = at - 1
	kn = *(*int32)(unsafe.Add(a, uint32(cW)))
	if kn == 0 {
		cW = cW - 4
		at = ge
		goto a2
	}
	cX = ge
	goto a4
a5:
	ko = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bi = ko
	goto a6
K:
	m.StepsLeft = b - 1
	Fn3155(m, f, bJ)
	a = m.M
	b = m.StepsLeft
	gg = 1
	kq = m.G1
	if kq == gg {
		A = f
		B = p
		C = cY
		D = cZ
		E = bJ
		F = c0
		G = aO
		H = d
		I = l
		J = gg
		goto a
	}
	goto L
M:
	ks = *(*int32)(unsafe.Add(a, uint32(f)))
	gh = ks
	goto N
O:
	if q&16384 == 0 {
		goto a7
	}
	gi = f + 12
	c4 = int32(uint32(q)>>15) & 511
a8:
	c5 = base.B2i32(c4 == 0)
	c6 = gi
	bK = c4
	goto P
a7:
	ku = *(*int32)(unsafe.Add(a, uint32(f+16)))
	kv = *(*int32)(unsafe.Add(a, uint32(f+12)))
	gi = ku
	c4 = kv
	goto a8
Q:
	bL = c6 + bK<<2 - 4
	c7 = bK
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if c8 != 0 {
		bP = c8
		am = bL
		an = c7
		goto U
	}
	gj = bL - 4
	c9 = c7 - 1
	if c9 != 0 {
		bL = gj
		c7 = c9
		goto a9
	}
	bM = c8
	bN = gj
	da = c9
	goto R
S:
	gk = 0
	ky = m.G1
	if ky == 2 {
		goto ba
	}
	bO = 16949341
	dc = 1
	gl = gk
bb:
	kG = m.G1
	if kG == 2 {
		goto bc
	}
	gm = gk
bd:
	kN = m.G1
	if kN == 0 {
		goto be
	}
	dd = gl
bf:
	kP = m.G1
	gn = 0
	if base.B2i32(kP == gn)|base.B2i32(gm == gn) != 0 {
		goto bg
	}
	gp = bO
bh:
	kS = m.G1
	if kS == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k2 = m.G1
	if k2 == 1 {
		A = f
		B = p
		C = bM
		D = bN
		E = au
		F = da
		G = q
		H = d
		I = l
		J = 2
		goto a
	}
	df = gq
	goto T
ba:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 12
	kC = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(db)))
	kE = *(*int32)(unsafe.Add(a, uint32(db)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(db)+8))
	bO = kD
	dc = kE
	gl = kF
	goto bb
bj:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = 0
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bO
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = dd
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 12
	gq = 0
	goto i
bc:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	gm = kM
	goto bd
be:
	kO = *(*int32)(unsafe.Add(a, _consts[21]))
	dd = kO
	goto bf
bg:
	m.StepsLeft = b - 1
	kQ = Fn7442(m, dd, bO, dc, 2)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		goto bj
	}
	gp = kQ
	goto bh
bi:
	gq = gp
	goto i
V:
	if uint32(p-37) <= 4294967260 {
		fz = f
		cN = p
		fA = bP
		fB = am
		fC = au
		fD = an
		fE = e
		fF = q
		fG = d
		fH = l
		goto aC
	}
	if 67108863 <= uint32(an) {
		jD = f
		fM = p
		fN = bP
		fO = am
		fP = au
		fQ = an
		fR = e
		fS = q
		fT = d
		fU = l
		goto aG
	}
	bj = (p - 1) & p
	goto W
X:
	if bj != 0 {
		n = f
		o = p
		r = bj
		s = am
		t = au
		u = an
		v = q
		w = l
		goto ay
	}
	ao = base.I32_ctz(p)
	goto Y
Z:
	m.StepsLeft = b - 1
	k7 = Fn3173(m, f, ao, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		A = f
		B = p
		C = bj
		D = am
		E = ao
		F = an
		G = q
		H = d
		I = l
		J = 3
		goto a
	}
	g = k7
	goto aa
ab:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bk = la & 32
	goto ac
ad:
	if bk != 0 {
		gy = bk
		bV = an
		goto ai
	}
	if 2147483647 <= uint32(g) {
		jE = f
		fV = g
		fW = bk
		fX = am
		fY = ao
		fZ = an
		f0 = e
		f1 = q
		f2 = d
		f3 = l
		goto aM
	}
	bQ = g + 1
	goto ae
af:
	bR = 0
	ld = m.G1
	if ld == 2 {
		goto bk
	}
	bT = bR
	dg = bQ
	gr = bR
	gs = bR
bl:
	lm = m.G1
	if lm == 2 {
		goto bm
	}
	gt = bR
bn:
	lt = m.G1
	if lt == 0 {
		goto bo
	}
	dh = gr
	di = gs
bp:
	lw = m.G1
	gu = 0
	if base.B2i32(lw == gu)|base.B2i32(gt == gu) != 0 {
		goto bq
	}
	gv = bT
br:
	lz = m.G1
	if lz == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	lJ = m.G1
	if lJ == 1 {
		A = f
		B = g
		C = bQ
		D = am
		E = ao
		F = an
		G = q
		H = d
		I = l
		J = 4
		goto a
	}
	bl = gw
	goto ag
bk:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 16
	lh = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(bS)))
	lj = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = li
	dg = lj
	gr = ll
	gs = lk
	goto bl
bt:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = 0
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dh
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 16
	gw = 0
	goto j
bm:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	gt = ls
	goto bn
bo:
	lu = *(*int32)(unsafe.Add(a, _consts[22]))
	lv = *(*int32)(unsafe.Add(a, _consts[21]))
	dh = lv
	di = lu
	goto bp
bq:
	m.StepsLeft = b - 1
	lx = Fn7417(m, dh, bT, dg, di)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		goto bt
	}
	gv = lx
	goto br
bs:
	gw = gv
	goto j
ah:
	gx = bl + 16
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	if lL&32 != 0 {
		goto bu
	}
	dj = gx
bv:
	lN = *(*int32)(unsafe.Add(a, uint32(f)))
	if lN&8192 != 0 {
		goto bw
	}
	dk = 45
bx:
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(dk)
	b0 = dk
	av = bl
	aq = dj + 1
	goto h
bu:
	lM = *(*int32)(unsafe.Add(a, uint32(gx)))
	dj = lM
	goto bv
bw:
	dk = 43
	goto bx
aj:
	gz = base.B2i32(g < 0)
	if g < 0 {
		jF = f
		jG = g
		jH = gz
		jI = am
		jJ = ao
		jK = bV
		jL = e
		jM = q
		jN = d
		jO = l
		goto aS
	}
	dl = gz
	goto ak
al:
	bW = 0
	lQ = m.G1
	if lQ == 2 {
		goto by
	}
	bY = bW
	dm = g
	gA = bW
	gB = bW
bz:
	lZ = m.G1
	if lZ == 2 {
		goto bA
	}
	gC = bW
bB:
	l8 = m.G1
	if l8 == 0 {
		goto bC
	}
	dn = gA
	do = gB
bD:
	mb = m.G1
	gD = 0
	if base.B2i32(mb == gD)|base.B2i32(gC == gD) != 0 {
		goto bE
	}
	gE = bY
bF:
	me = m.G1
	if me == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	mo = m.G1
	if mo == 1 {
		A = f
		B = g
		C = dl
		D = am
		E = ao
		F = bV
		G = q
		H = d
		I = l
		J = 5
		goto a
	}
	bm = gF
	goto am
by:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 16
	lU = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(bX)))
	lW = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = lV
	dm = lW
	gA = lY
	gB = lX
	goto bz
bH:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = 0
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = dn
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 16
	gF = 0
	goto k
bA:
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 - 4
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	gC = l7
	goto bB
bC:
	l9 = *(*int32)(unsafe.Add(a, _consts[22]))
	ma = *(*int32)(unsafe.Add(a, _consts[21]))
	dn = ma
	do = l9
	goto bD
bE:
	m.StepsLeft = b - 1
	mc = Fn7417(m, dn, bY, dm, do)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		goto bH
	}
	gE = mc
	goto bF
bG:
	gF = gE
	goto k
an:
	gJ = dl
	gK = am
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	goto aq
ar:
	m.StepsLeft = b - 1
	mt = Fn5989(m, f)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		A = f
		B = g
		C = b0
		D = aq
		E = ao
		F = av
		G = q
		H = d
		I = l
		J = 6
		goto a
	}
	dp = mt
	goto as
at:
	gL = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(gL))) = dp
	gM = 1
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC&gM != 0 {
		goto bI
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dr&8192 != 0 {
		goto bJ
	}
	ds = -1
bK:
	if dr&16384 == 0 {
		goto bL
	}
	dt = int32(uint32(dr)>>15) & 511
	du = ds
	dv = l
	dw = aC + 12
l:
	b1 = 8 - ao
	bn = dt
	bo = dw
	aD = du
	aP = dv
	goto au
bI:
	gN = 1
	gO = aC >> (uint(gN) % 32)
	dq = aC >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gO ^ dq - dq
	dt = gM
	du = dq | gN
	dv = gO
	dw = d + 8
	goto l
bJ:
	ds = 1
	goto bK
bL:
	mw = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	mx = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	dt = mw
	du = ds
	dv = l
	dw = mx
	goto l
av:
	gP = 1
	m.StepsLeft = b - 1
	mz = Fn3167(m, aD, bo, bn, aq, g, gP, b1, 17)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == gP {
		A = b1
		B = g
		C = bn
		D = aq
		E = bo
		F = av
		G = aD
		H = d
		I = aP
		J = 7
		goto a
	}
	gQ = mz
	goto aw
ax:
	mC = base.B2i32(g == 0)
	if g == 0 {
		a7 = mC
		a8 = g
		a9 = bn
		ba = aq
		bb = bo
		aL = av
		bc = e
		bd = aD
		aM = d
		be = aP
		goto c
	}
	dx = g & 3
	if dx == 0 {
		goto bM
	}
	b2 = aq
	gR = dx
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(mD)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(mE)
	gS = 1
	gT = b2 + gS
	dy = gR - gS
	if dy != 0 {
		b2 = gT
		gR = dy
		goto bN
	}
	dz = g & -4
	dA = gT
	gU = dy
bO:
	mF = base.B2i32(uint32(g) < 4)
	if uint32(g) < 4 {
		a7 = mF
		a8 = g
		a9 = dz
		ba = dA
		bb = gU
		aL = av
		bc = e
		bd = aD
		aM = d
		be = aP
		goto c
	}
	gV = dz
	aE = dA
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mG)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(mH)
	gW = aE + 1
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(mI)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(mJ)
	gX = aE + 2
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(mK)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(mL)
	dB = aE + 3
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(gY)
	gZ = 4
	g0 = aE + gZ
	dC = gV - gZ
	if dC != 0 {
		gV = dC
		aE = g0
		goto bP
	}
	a7 = gY
	a8 = g
	a9 = dC
	ba = g0
	bb = dB
	aL = av
	bc = e
	bd = aD
	aM = d
	be = aP
	goto c
bM:
	dz = g
	dA = aq
	gU = dx
	goto bO
az:
	mO = m.G1
	if mO == 2 {
		goto bQ
	}
	aF = n
	g1 = i
	g2 = i
	g3 = i
	g4 = i
	j = o
	aQ = i
	b3 = i
	aw = i
	g5 = i
	bp = i
	ax = i
bR:
	m5 = m.G1
	if m5 == 2 {
		goto bS
	}
	y = i
bT:
	nc = m.G1
	if nc == 0 {
		goto bU
	}
	dF = aF
	b4 = g1
	c = g3
	hb = g4
	k = g5
bV:
	ng = m.G1
	if ng|dF == 0 {
		goto bW
	}
	dJ = dF
	b7 = b4
	b8 = g2
	b9 = hb
bX:
	ni = m.G1
	he = 0
	if base.B2i32(ni == he)|base.B2i32(y == he) != 0 {
		goto bY
	}
	dO = dJ
bZ:
	nO = m.G1
	if nO == 0 {
		er = dO
		iB = b7
		iC = b8
		iD = b9
		iE = j
		iF = aQ
		iG = b3
		iH = aw
		iI = bp
		iJ = ax
		goto b0
	}
	ay = dO
	L = b7
	aR = b8
	cb = b9
b1:
	nP = m.G1
	if nP == 0 {
		goto b2
	}
	cc = cb
	aS = aQ
	x = b3
	z = bp
b3:
	nR = m.G1
	if nR == 0 {
		goto b4
	}
	cd = cc
b5:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(y == 1) != 0 {
		goto b6
	}
	h = aR
b7:
	nW = m.G1
	if nW == 0 {
		goto b8
	}
	dR = cd
	dS = aw
b9:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(y == 2) != 0 {
		goto ca
	}
cb:
	oq = m.G1
	if oq != 0 {
		goto cc
	}
	hx = h
cd:
	dW = h
	dX = hx
	dY = dS
m:
	or = m.G1
	if or == 0 {
		goto ce
	}
	hy = dW
	bt = ax
cf:
	ch = hy
	aU = dX
	hz = aS
	hA = dY
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = m.G1
	if os == 0 {
		goto ch
	}
	aG = ch
	d0 = hz
	cj = hA
ci:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(y == 3) != 0 {
		goto cj
	}
	ck = aU
ck:
	ox = m.G1
	if ox == 0 {
		goto cl
	}
	hD = d0
cm:
	oy = m.G1
	if oy == 0 {
		goto cn
	}
	hE = aG
	hF = cj
co:
	d1 = hE
	aV = ck
	hG = hD
	al = hF
cp:
	oA = m.G1
	if oA == 0 {
		goto cq
	}
	aW = d1
	aH = hG
	ar = bt
cr:
	oF = m.G1
	if oF == 0 {
		goto cs
	}
	cn = ay
	d7 = L
	aA = aW
	bu = aV
	co = j
ct:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(y == 4) != 0 {
		goto cu
	}
	bv = aH
cv:
	pk = m.G1
	if pk == 0 {
		goto cw
	}
	aZ = cn
	ec = d7
	aB = aA
	ed = bu
	h4 = co
	a0 = bv
cx:
	pp = m.G1
	if pp == 0 {
		goto cy
	}
	a1 = ec
	aI = ed
	cu = h4
cz:
	pr = m.G1
	if pr == 0 {
		goto cA
	}
	cv = a1
	cw = cu
cB:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(y == 5) != 0 {
		goto cC
	}
	in = cv
cD:
	a3 = in
	io = cw
cE:
	qd = m.G1
	if qd == 0 {
		goto cF
	}
	cE = aZ
	cF = io
cG:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(y == 6) != 0 {
		goto cH
	}
cI:
	qg = m.G1
	if qg == 0 {
		goto cJ
	}
	iv = cE
cK:
	bz = iv
	bA = a3
	a4 = aB
	a5 = aI
	bB = cF
	a6 = a0
d:
	qk = m.G1
	if qk == 0 {
		goto cL
	}
	cH = bz
	cI = bA
	eq = bB
cM:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(y == 7) != 0 {
		goto cN
	}
	iz = cH
cO:
	qs = m.G1
	if qs == 0 {
		goto cP
	}
	iA = iz
cQ:
	er = iA
	iB = cI
	iC = a4
	iD = a5
	iE = eq
	iF = a6
	iG = x
	iH = al
	iI = z
	iJ = ar
b0:
	qu = m.G1
	if qu == 0 {
		goto cR
	}
	es = er
	et = iB
	eu = iC
	ev = iD
	cJ = iE
	ew = iF
	ex = iG
	ey = iH
	ez = iI
	eA = iJ
cS:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(y == 8) != 0 {
		goto cT
	}
cU:
	q0 = m.G1
	if q0 == 0 {
		goto cV
	}
	eF = n
	eG = o
	iQ = es
	eH = et
	eI = r
	eJ = s
	eK = eu
	eL = c
	eM = ev
	eN = t
	eO = u
	eP = cJ
	eQ = ew
	eR = e
	eS = y
	eT = v
	eU = d
	eV = ex
	eW = ey
	eX = k
	eY = ez
	eZ = eA
	e0 = w
cW:
	q1 = m.G1
	if q1 == 0 {
		goto cX
	}
	cK = iQ
cY:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(eS == 9) != 0 {
		goto cZ
	}
c0:
	q5 = m.G1
	if q5 == 0 {
		goto c1
	}
	e1 = eF
	e2 = eG
	iR = cK
	e3 = eH
	e4 = eI
	e5 = eJ
	e6 = eK
	e7 = eL
	e8 = eM
	e9 = eN
	fa = eO
	fb = eP
	fc = eQ
	fd = eR
	fe = eS
	ff = eT
	fg = eU
	fh = eV
	fi = eW
	fj = eX
	fk = eY
	fl = eZ
	fm = e0
c2:
	q6 = m.G1
	if q6 == 0 {
		goto c3
	}
	cL = iR
c4:
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(fe == 10) != 0 {
		goto c5
	}
c6:
	ra = m.G1
	if ra == 0 {
		goto c7
	}
	iS = e1
	iT = e2
	iU = cL
	fn = e3
	iV = e4
	iW = e5
	iX = e6
	iY = e7
	iZ = e8
	i0 = e9
	i1 = fa
	i2 = fb
	i3 = fc
	i4 = fd
	i5 = fe
	i6 = ff
	i7 = fg
	i8 = fh
	i9 = fi
	ja = fj
	jb = fk
	jc = fl
	jd = fm
c8:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(i5 == 11) != 0 {
		goto c9
	}
da:
	rG = m.G1
	if rG == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	rQ = m.G1
	if rQ == 1 {
		A = fr
		B = fs
		C = ft
		D = fu
		E = fv
		F = jk
		G = fw
		H = fx
		I = fy
		J = 8
		goto a
	}
	jn = fr
	jo = fs
	jp = ft
	jq = fu
	jr = fv
	js = jm
	jt = jl
	ju = fw
	jv = fx
	jw = fy
	goto aA
bQ:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 48
	mS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(mS)))
	mT = *(*int32)(unsafe.Add(a, uint32(K)))
	mU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	mW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	mX = *(*int32)(unsafe.Add(a, uint32(K)+24))
	mY = *(*int32)(unsafe.Add(a, uint32(K)+28))
	mZ = *(*int32)(unsafe.Add(a, uint32(K)+32))
	m0 = *(*int32)(unsafe.Add(a, uint32(K)+36))
	m1 = *(*int32)(unsafe.Add(a, uint32(K)+40))
	m2 = *(*int32)(unsafe.Add(a, uint32(K)+44))
	m3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	aF = mT
	g1 = mU
	g2 = mV
	g3 = mW
	g4 = m4
	j = m3
	aQ = mX
	b3 = mY
	aw = mZ
	g5 = m0
	bp = m1
	ax = m2
	goto bR
b:
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = aj
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 4
	rM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = P
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(ak)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+44)) = ah
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 48
	fr = N
	fs = O
	ft = R
	fu = S
	fv = W
	jk = X
	jl = aa
	fw = ab
	fx = ac
	fy = ai
	jm = 0
	goto n
bS:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 4
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	y = nb
	goto bT
bU:
	nd = m.G0
	dD = nd - 112
	m.G0 = dD
	*(*int32)(unsafe.Add(a, uint32(dD)+44)) = aF
	g6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	g7 = g6 & 16384
	if g7 == 0 {
		goto dc
	}
	g9 = g7
	ha = aF + 12
	dE = int32(uint32(g6)>>15) & 511
dd:
	dF = base.B2i32(dE == 0)
	b4 = dE
	c = dD
	hb = g9
	k = ha
	goto bV
dc:
	ne = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	g8 = aF + 12
	nf = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = g8
	ha = ne
	dE = nf
	goto dd
bW:
	dG = k - 4
	b5 = b4 << 2
	dH = b4 + 1
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b5+dG)))
	if hc != 0 {
		ay = b5
		L = dH
		aR = dG
		cb = hc
		goto b1
	}
	hd = b5 - 4
	dI = 1
	b6 = dH - dI
	nh = base.B2i32(b6 != dI)
	if b6 != dI {
		b5 = hd
		dH = b6
		goto de
	}
	dJ = hd
	b7 = b6
	b8 = dG
	b9 = nh
	goto bX
bY:
	hf = 0
	nj = m.G1
	if nj == 2 {
		goto df
	}
	ca = 16949341
	dL = 1
	hg = hf
dg:
	nr = m.G1
	if nr == 2 {
		goto dh
	}
	hh = hf
di:
	ny = m.G1
	if ny == 0 {
		goto dj
	}
	dM = hg
dk:
	nA = m.G1
	hi = 0
	if base.B2i32(nA == hi)|base.B2i32(hh == hi) != 0 {
		goto dl
	}
	hj = ca
dm:
	nD = m.G1
	if nD == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	nN = m.G1
	if nN == 1 {
		N = n
		O = o
		P = dJ
		Q = b7
		R = r
		S = s
		T = b8
		U = c
		V = b9
		W = t
		X = u
		Y = j
		Z = aQ
		aa = e
		ab = v
		ac = d
		ad = b3
		ae = aw
		af = k
		ag = bp
		ah = ax
		ai = w
		aj = 0
		goto b
	}
	dO = hk
	goto bZ
df:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 12
	nn = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(dK)))
	np = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	ca = no
	dL = np
	hg = nq
	goto dg
do:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = 0
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ca
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = dM
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 12
	hk = 0
	goto o
dh:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 4
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	hh = nx
	goto di
dj:
	nz = *(*int32)(unsafe.Add(a, _consts[21]))
	dM = nz
	goto dk
dl:
	m.StepsLeft = b - 1
	nB = Fn7442(m, dM, ca, dL, 2)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		goto do
	}
	hj = nB
	goto dm
dn:
	hk = hj
	goto o
b2:
	bq = j - 2
	if 35 <= uint32(bq) {
		es = ay
		et = L
		eu = aR
		ev = cb
		cJ = j
		ew = aQ
		ex = bq
		ey = aw
		ez = bp
		eA = ax
		goto cS
	}
	dP = L - 1
	if 67108863 <= uint32(dP) {
		eF = n
		eG = o
		iQ = ay
		eH = L
		eI = r
		eJ = s
		eK = aR
		eL = c
		eM = cb
		eN = t
		eO = u
		eP = j
		eQ = aQ
		eR = e
		eS = y
		eT = v
		eU = d
		eV = bq
		eW = aw
		eX = k
		eY = dP
		eZ = ax
		e0 = w
		goto cW
	}
	hl = bq * 132
	nQ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[24])))
	cc = nQ
	aS = hl + 18703632
	x = bq
	z = dP
	goto b3
b4:
	if cc != 0 {
		dW = aR
		dX = cc
		dY = aw
		goto m
	}
	nS = *(*int32)(unsafe.Add(a, _consts[2]))
	cd = nS
	goto b5
b6:
	dQ = 1
	m.StepsLeft = b - 1
	nU = Fn3147(m, cd, 2, dQ)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == dQ {
		N = n
		O = o
		P = ay
		Q = L
		R = r
		S = s
		T = aR
		U = c
		V = cd
		W = t
		X = u
		Y = j
		Z = aS
		aa = e
		ab = v
		ac = d
		ad = x
		ae = aw
		af = k
		ag = z
		ah = ax
		ai = w
		aj = dQ
		goto b
	}
	h = nU
	goto b7
b8:
	nX = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[25])))
	sM = *(*int64)(unsafe.Add(a, uint32(x<<3)+uint32(_consts[26])))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if nY&64 != 0 {
		goto dp
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	hm = nZ
dq:
	*(*int64)(unsafe.Add(a, uint32(hm))) = sM
	if h == 0 {
		goto p
	}
	if h&3 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
p:
	*(*int32)(unsafe.Add(a, uint32(x*132)+uint32(_consts[27]))) = nX
	br = *(*int32)(unsafe.Add(a, uint32(aS)))
	if br != 0 {
		goto dr
	}
	ce = h
ds:
	*(*int32)(unsafe.Add(a, uint32(aS))) = ce
	if br != 0 {
		dW = h
		dX = br
		dY = ce
		goto m
	}
	dR = br
	dS = ce
	goto b9
dp:
	hm = h + 12
	goto dq
dr:
	ce = br
	goto ds
ca:
	n1 = m.G1
	if n1 == 2 {
		goto dt
	}
	hn = 0
du:
	n8 = m.G1
	if n8 == 0 {
		goto dv
	}
dw:
	oh = m.G1
	hv = 0
	if base.B2i32(oh == hv)|base.B2i32(hn == hv) != 0 {
		goto dx
	}
dy:
	oj = m.G1
	if oj == 0 {
		goto dz
	}
q:
	op = m.G1
	if op == 1 {
		N = n
		O = o
		P = ay
		Q = L
		R = r
		S = s
		T = h
		U = c
		V = dR
		W = t
		X = u
		Y = j
		Z = aS
		aa = e
		ab = v
		ac = d
		ad = x
		ae = dS
		af = k
		ag = z
		ah = ax
		ai = w
		aj = 2
		goto b
	}
	goto cb
dA:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = hw
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	goto q
dt:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	hn = n7
	goto du
dv:
	n9 = m.G0
	aT = n9 - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = h
	if h == 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(h)))
	if ho&30 != 2 {
		goto r
	}
	if ho&4096 != 0 {
		goto e
	}
	oa = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = oa
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = bs | 4096
	if hp == bs {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if bs == cf {
		goto dC
	}
	hq = cf
dD:
	*(*int32)(unsafe.Add(a, uint32(h))) = hq
	if bs != cf {
		bs = cf
		goto dB
	}
r:
	hr = *(*int32)(unsafe.Add(a, _consts[28]))
	if hr == 0 {
		goto dE
	}
	az = hr
dF:
	cg = *(*int32)(unsafe.Add(a, uint32(az+132)))
	od = *(*int32)(unsafe.Add(a, uint32(az+136)))
	if cg != od {
		goto dG
	}
	ht = az + 128
	of = *(*int32)(unsafe.Add(a, uint32(ht)))
	if cg != 0 {
		goto dH
	}
	dT = 64
dI:
	m.StepsLeft = b - 1
	dU = Fn9754(m, of, dT<<2)
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(az+136))) = dT
	*(*int32)(unsafe.Add(a, uint32(ht))) = dU
	og = *(*int32)(unsafe.Add(a, uint32(az+132)))
	dV = og
	hu = dU
dJ:
	*(*int32)(unsafe.Add(a, uint32(az+132))) = dV + 1
	*(*int32)(unsafe.Add(a, uint32(hu+dV<<2))) = h
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aT + 8
e:
	m.G0 = aT + 16
	goto q
dC:
	hq = hp
	goto dD
dE:
	hs = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = hs
	ob = *(*int32)(unsafe.Add(a, uint32(hs+28)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob+12)))
	az = oc
	goto dF
dG:
	oe = *(*int32)(unsafe.Add(a, uint32(az+128)))
	dV = cg
	hu = oe
	goto dJ
dH:
	dT = cg << 1
	goto dI
dx:
	hw = 0
	m.StepsLeft = b - 1
	Fn3907(m, 16778761, hw)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		goto dA
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	hx = dR
	goto cd
ce:
	hy = 0
	bt = int32(uint32(L) >> 1)
	goto cf
ch:
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ci&16384 == 0 {
		goto dK
	}
	dZ = int32(uint32(ci)>>15) & 511
dL:
	hB = base.B2i32(uint32(bt) < uint32(dZ))
	if uint32(bt) < uint32(dZ) {
		d1 = ch
		aV = aU
		hG = hB
		al = ci
		goto cp
	}
	aG = ch + 1
	d0 = hB
	cj = ci
	goto ci
dK:
	ot = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	dZ = ot
	goto dL
cj:
	m.StepsLeft = b - 1
	ov = Fn3179(m, j, aG, 0)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		N = n
		O = o
		P = ay
		Q = L
		R = r
		S = s
		T = aG
		U = c
		V = aU
		W = t
		X = u
		Y = j
		Z = d0
		aa = e
		ab = v
		ac = d
		ad = x
		ae = cj
		af = k
		ag = z
		ah = bt
		ai = w
		aj = 3
		goto b
	}
	ck = ov
	goto ck
cl:
	hC = base.B2i32(aG != 33)
	if aG != 33 {
		ch = aG
		aU = ck
		hz = hC
		hA = cj
		goto cg
	}
	hD = hC
	goto cm
cn:
	oz = *(*int32)(unsafe.Add(a, uint32(ck)))
	hE = 33
	hF = oz
	goto co
cq:
	hH = al & 16384
	if hH == 0 {
		goto dM
	}
	hI = int32(uint32(al)>>15) & 511
dN:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 2
	oC = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = oC
	sN = *(*int64)(unsafe.Add(a, uint32(x<<3)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = sN
	oD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32(oE^-1)>>13) & 1
	hJ = base.B2i32(uint32(hI) <= uint32(z))
	aW = hJ + d1
	aH = hJ
	ar = hH
	goto cr
dM:
	oB = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	hI = oB
	goto dN
cs:
	if aW != 0 {
		aZ = ay
		ec = L
		aB = aW
		ed = aV
		h4 = j
		a0 = aH
		goto cx
	}
	hK = z - 1
	switch hK {
	case 0:
		goto dO
	case 1:
		goto dP
	default:
		bz = hK
		bA = L
		a4 = aW
		a5 = aV
		bB = j
		a6 = aH
		goto d
	}
s:
	oG = base.B2i32(aN == 0)
	if aN == 0 {
		bz = oG
		bA = L
		a4 = aW
		a5 = aV
		bB = j
		a6 = aH
		goto d
	}
	aX = c + 112
	if j != 10 {
		goto dQ
	}
	if uint64(aN) < 100 {
		goto dR
	}
	hM = aX
	cR = aN
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = hM - 2
	jQ = 100
	f5 = base.I64_div_u_s(cR, jQ)
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cR-f5*jQ)<<1)+uint32(_consts[29]))))
	*(*uint16)(unsafe.Add(a, uint32(d3))) = uint16(oJ)
	if 9999 < uint64(cR) {
		hM = d3
		cR = f5
		goto dS
	}
	d4 = d3
	cS = f5
dT:
	if 10 <= uint64(cS) {
		goto dU
	}
	hP = -1
	d5 = base.I32_wrap_i64(cS) | 48
dV:
	hQ = d4 + hP
	*(*uint8)(unsafe.Add(a, uint32(hQ))) = uint8(d5)
	cl = hQ
	d6 = d5
dW:
	cm = aX - cl
	if 2147483647 <= uint32(cm) {
		e1 = n
		e2 = o
		iR = cl
		e3 = d6
		e4 = r
		e5 = s
		e6 = cm
		e7 = c
		e8 = aX
		e9 = t
		fa = u
		fb = j
		fc = aH
		fd = e
		fe = y
		ff = v
		fg = d
		fh = x
		fi = al
		fj = k
		fk = z
		fl = ar
		fm = w
		goto c2
	}
	cn = cl
	d7 = d6
	aA = cm
	bu = aX
	co = cm + 1
	goto ct
dP:
	sP = *(*int64)(unsafe.Add(a, uint32(k)))
	aN = sP
	goto s
dO:
	sO = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	aN = sO
	goto s
dQ:
	cQ = base.I64_extend_i32_u(j)
	hL = aX
	bC = aN
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = hL - 1
	jP = base.I64_div_u_s(bC, cQ)
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bC-jP*cQ))+uint32(_consts[23]))))
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(oH)
	oI = base.B2i32(uint64(cQ) <= uint64(bC))
	if uint64(cQ) <= uint64(bC) {
		hL = d2
		bC = jP
		goto dX
	}
	cl = d2
	d6 = oI
	goto dW
dR:
	d4 = aX
	cS = aN
	goto dT
dU:
	hN = 1
	hO = base.I32_wrap_i64(cS) << (uint(hN) % 32)
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(d4-hN))) = uint8(oK)
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+uint32(_consts[29]))))
	hP = -2
	d5 = oL
	goto dV
cu:
	cp = 0
	oN = m.G1
	if oN == 2 {
		goto dY
	}
	cr = cp
	d8 = co
	hR = cp
	hS = cp
dZ:
	oW = m.G1
	if oW == 2 {
		goto d0
	}
	hT = cp
d1:
	o3 = m.G1
	if o3 == 0 {
		goto d2
	}
	d9 = hR
	ea = hS
d3:
	o6 = m.G1
	hU = 0
	if base.B2i32(o6 == hU)|base.B2i32(hT == hU) != 0 {
		goto d4
	}
	hV = cr
d5:
	o9 = m.G1
	if o9 == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pj = m.G1
	if pj == 1 {
		N = n
		O = o
		P = cn
		Q = d7
		R = r
		S = s
		T = aA
		U = c
		V = bu
		W = t
		X = u
		Y = co
		Z = aH
		aa = e
		ab = v
		ac = d
		ad = x
		ae = al
		af = k
		ag = z
		ah = ar
		ai = w
		aj = 4
		goto b
	}
	bv = hW
	goto cv
dY:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 16
	oR = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(cq)))
	oT = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cr = oS
	d8 = oT
	hR = oV
	hS = oU
	goto dZ
d7:
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = 0
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 4
	pf = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = d9
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi + 16
	hW = 0
	goto t
d0:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 4
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	hT = o2
	goto d1
d2:
	o4 = *(*int32)(unsafe.Add(a, _consts[22]))
	o5 = *(*int32)(unsafe.Add(a, _consts[21]))
	d9 = o5
	ea = o4
	goto d3
d4:
	m.StepsLeft = b - 1
	o7 = Fn7417(m, d9, cr, d8, ea)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		goto d7
	}
	hV = o7
	goto d5
d6:
	hW = hV
	goto t
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bv
	hX = bv + 16
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	if pl&32 != 0 {
		goto d8
	}
	aY = hX
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	eb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eb == 0 {
		goto ea
	}
	hY = aY + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hY
	pn = 45
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(pn)
	ct = hY
eb:
	if cn != bu {
		goto ec
	}
	h1 = eb
	h2 = ct
ed:
	h3 = h2 + aA
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h3
	bz = h3
	bA = aY
	a4 = aA
	a5 = bu
	bB = h1
	a6 = ct
	goto d
d8:
	pm = *(*int32)(unsafe.Add(a, uint32(hX)))
	aY = pm
	goto d9
ea:
	ct = aY
	goto eb
ec:
	if aA != 0 {
		goto ee
	}
	h0 = eb
ef:
	po = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h1 = h0
	h2 = po
	goto ed
ee:
	hZ = 64 - aA
	base.MemoryCopy(m, ct, hZ+(c+48), aA)
	h0 = hZ
	goto ef
cy:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h5
	if ar == h5 {
		goto eg
	}
	h6 = int32(uint32(al)>>15) & 511
eh:
	h7 = h6 + aB
	h8 = ec + h7 - 1
	a1 = h8
	aI = h7
	cu = base.B2i32(255 < uint32(h8))
	goto cz
eg:
	pq = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	h6 = pq
	goto eh
cA:
	if cu == 0 {
		goto ei
	}
	if 1073741824 <= uint32(a1) {
		iS = n
		iT = o
		iU = aZ
		fn = a1
		iV = r
		iW = s
		iX = aB
		iY = c
		iZ = aI
		i0 = t
		i1 = u
		i2 = cu
		i3 = a0
		i4 = e
		i5 = y
		i6 = v
		i7 = d
		i8 = x
		i9 = al
		ja = k
		jb = z
		jc = ar
		jd = w
		goto c8
	}
	cv = a1 << 2
	cw = c + 48
	goto cB
ei:
	h9 = (a1<<2 + 15) & -16
	ia = c - h9
	m.G0 = ia
	a3 = ia
	io = h9
	goto cE
cC:
	bw = 0
	pt = m.G1
	if pt == 2 {
		goto ej
	}
	ee = cw
	bx = cv
	ef = 1
	ib = bw
	ic = bw
	cx = bw
	cy = bw
ek:
	pF = m.G1
	if pF == 2 {
		goto el
	}
	cz = bw
em:
	pM = m.G1
	if pM == 0 {
		goto en
	}
	cA = ib
	cB = ic
eo:
	pO = m.G1
	if pO == 0 {
		goto ep
	}
	cC = ee
eq:
	pQ = m.G1
	ie = 0
	if base.B2i32(pQ == ie)|base.B2i32(cz == ie) != 0 {
		goto er
	}
es:
	pS = m.G1
	if pS == 0 {
		goto et
	}
	by = cC
eu:
	pT = m.G1
	if pT == 0 {
		goto ev
	}
	cD = cA
ew:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(cz == 1) != 0 {
		goto ex
	}
	a2 = cD
ey:
	pX = m.G1
	if pX == 0 {
		goto ez
	}
	eg = cx
	eh = cy
eA:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(cz == 2) != 0 {
		goto eB
	}
	ei = by
eC:
	p2 = m.G1
	if p2 == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	qc = m.G1
	if qc == 1 {
		N = n
		O = o
		P = aZ
		Q = cv
		R = r
		S = s
		T = aB
		U = c
		V = aI
		W = t
		X = u
		Y = cw
		Z = a0
		aa = e
		ab = v
		ac = d
		ad = x
		ae = al
		af = k
		ag = z
		ah = ar
		ai = w
		aj = 5
		goto b
	}
	in = im
	goto cD
ej:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 28
	px = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(px)))
	py = *(*int32)(unsafe.Add(a, uint32(aJ)))
	pz = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	pB = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	pC = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	pD = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	pE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ee = py
	bx = pE
	ef = pz
	ib = pA
	ic = pB
	cx = pC
	cy = pD
	goto ek
f:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = en
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ej
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = el
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = em
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 28
	im = 0
	goto u
el:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 4
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	cz = pL
	goto em
en:
	pN = m.G0
	id = pN - 16
	m.G0 = id
	cA = base.B2i32(0 <= bx)
	cB = id
	goto eo
ep:
	if cA != 0 {
		by = ee
		goto eu
	}
	pP = *(*int32)(unsafe.Add(a, _consts[20]))
	cC = pP
	goto eq
er:
	ig = 0
	m.StepsLeft = b - 1
	Fn3887(m, cC, 16963171, ig)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		ej = cC
		ek = cA
		el = cx
		em = cy
		en = ig
		goto f
	}
	goto es
et:
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	ih = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = ih
	cD = ih
	goto ew
ex:
	ii = 0
	m.StepsLeft = b - 1
	pV = Fn4353(m, cD, ii, 32794, 1610612736, ii, 16)
	a = m.M
	b = m.StepsLeft
	ij = 1
	pW = m.G1
	if pW == ij {
		ej = by
		ek = cD
		el = cx
		em = cy
		en = ij
		goto f
	}
	a2 = pV
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	ik = a2 + 12
	pY = 0
	*(*uint8)(unsafe.Add(a, uint32(ik))) = uint8(pY)
	il = a2 + 4
	*(*int64)(unsafe.Add(a, uint32(il))) = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = a2
	eg = ik
	eh = il
	goto eA
eB:
	m.StepsLeft = b - 1
	p0 = Fn4485(m, bx)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		ej = by
		ek = a2
		el = eg
		em = eh
		en = 2
		goto f
	}
	ei = p0
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(a2+8))) = bx
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(ef)
	m.G0 = cB + 16
	im = ei
	goto u
cF:
	ip = 0
	iq = base.B2i32(aZ == ip)
	if iq == ip {
		goto eE
	}
eF:
	cE = c + 8
	cF = iq
	goto cG
eE:
	base.MemoryCopy(m, a3, k, aZ)
	goto eF
cH:
	m.StepsLeft = b - 1
	Fn3186(m, cE, a3, z, aI, aB, 0)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
		N = n
		O = o
		P = cE
		Q = a3
		R = r
		S = s
		T = aB
		U = c
		V = aI
		W = t
		X = u
		Y = cF
		Z = a0
		aa = e
		ab = v
		ac = d
		ad = x
		ae = al
		af = k
		ag = z
		ah = ar
		ai = w
		aj = 6
		goto b
	}
	goto cI
cJ:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qh = base.B2i32(ir == 0)
	if ir == 0 {
		bz = qh
		bA = a3
		a4 = aB
		a5 = aI
		bB = cF
		a6 = a0
		goto d
	}
	cG = c + 48
	qi = *(*int32)(unsafe.Add(a, uint32(cG)))
	if qi == 0 {
		goto v
	}
	is = *(*int32)(unsafe.Add(a, uint32(cG)))
	it = 0
	*(*int32)(unsafe.Add(a, uint32(cG))) = it
	if is == it {
		goto v
	}
	iu = is + 4
	qj = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int64)(unsafe.Add(a, uint32(iu))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, qj)
	a = m.M
	b = m.StepsLeft
v:
	iv = cG
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 44
	ql = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(ql))) = uint8(eo)
	ep = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iw = ep + 16
	qm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+1)))
	qn = base.B2i32(ix&32 == eo)
	if ix&32 == eo {
		goto eG
	}
	qo = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = qo
eH:
	cH = qm - iy
	cI = ep
	eq = qn
	goto cM
eG:
	iy = iw
	goto eH
cN:
	m.StepsLeft = b - 1
	qq = Fn7418(m, cI, cH)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		N = n
		O = o
		P = cH
		Q = cI
		R = r
		S = s
		T = a4
		U = c
		V = a5
		W = t
		X = u
		Y = eq
		Z = a6
		aa = e
		ab = v
		ac = d
		ad = x
		ae = al
		af = k
		ag = z
		ah = ar
		ai = w
		aj = 7
		goto b
	}
	iz = qq
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 44
	qt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iA = qt
	goto cQ
cR:
	m.G0 = c + 112
	fr = n
	fs = o
	ft = r
	fu = s
	fv = t
	jk = u
	jl = e
	fw = v
	fx = d
	fy = w
	jm = er
	goto n
cT:
	iK = 0
	qw = m.G1
	if qw == 2 {
		goto eI
	}
	eB = cJ
	iM = iK
eJ:
	qD = m.G1
	if qD == 2 {
		goto eK
	}
	iN = iK
eL:
	qK = m.G1
	if qK == 0 {
		goto eM
	}
	eD = eB
	eE = iM
eN:
	qN = m.G1
	iO = 0
	if base.B2i32(qN == iO)|base.B2i32(iN == iO) != 0 {
		goto eO
	}
eP:
	qP = m.G1
	if qP == 0 {
		goto eQ
	}
eR:
	qZ = m.G1
	if qZ == 1 {
		N = n
		O = o
		P = es
		Q = et
		R = r
		S = s
		T = eu
		U = c
		V = ev
		W = t
		X = u
		Y = cJ
		Z = ew
		aa = e
		ab = v
		ac = d
		ad = ex
		ae = ey
		af = k
		ag = ez
		ah = eA
		ai = w
		aj = 8
		goto b
	}
	goto cU
eI:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 8
	qA = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(qA)))
	qB = *(*int32)(unsafe.Add(a, uint32(iL)))
	qC = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	eB = qB
	iM = qC
	goto eJ
eS:
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = 0
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 4
	qV = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = eD
	*(*int32)(unsafe.Add(a, uint32(iP)+4)) = eE
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 8
	goto eR
eK:
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG - 4
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	iN = qJ
	goto eL
eM:
	qL = m.G0
	eC = qL - 16
	m.G0 = eC
	*(*int32)(unsafe.Add(a, uint32(eC))) = eB
	qM = *(*int32)(unsafe.Add(a, _consts[20]))
	eD = qM
	eE = eC
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn3887(m, eD, 16903234, eE)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		goto eS
	}
	goto eP
eQ:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	q2 = *(*int32)(unsafe.Add(a, _consts[31]))
	cK = q2
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn3887(m, cK, 16975188, 0)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		N = eF
		O = eG
		P = cK
		Q = eH
		R = eI
		S = eJ
		T = eK
		U = eL
		V = eM
		W = eN
		X = eO
		Y = eP
		Z = eQ
		aa = eR
		ab = eT
		ac = eU
		ad = eV
		ae = eW
		af = eX
		ag = eY
		ah = eZ
		ai = e0
		aj = 9
		goto b
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	q7 = *(*int32)(unsafe.Add(a, _consts[20]))
	cL = q7
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn3887(m, cL, 16830110, 0)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		N = e1
		O = e2
		P = cL
		Q = e3
		R = e4
		S = e5
		T = e6
		U = e7
		V = e8
		W = e9
		X = fa
		Y = fb
		Z = fc
		aa = fd
		ab = ff
		ac = fg
		ad = fh
		ae = fi
		af = fj
		ag = fk
		ah = fl
		ai = fm
		aj = 10
		goto b
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	je = 0
	rc = m.G1
	if rc == 2 {
		goto eT
	}
	fo = fn
	jg = je
eU:
	rj = m.G1
	if rj == 2 {
		goto eV
	}
	jh = je
eW:
	rq = m.G1
	if rq == 0 {
		goto eX
	}
	fp = fo
	fq = jg
eY:
	rt = m.G1
	ji = 0
	if base.B2i32(rt == ji)|base.B2i32(jh == ji) != 0 {
		goto eZ
	}
e0:
	rv = m.G1
	if rv == 0 {
		goto e1
	}
e2:
	rF = m.G1
	if rF == 1 {
		N = iS
		O = iT
		P = iU
		Q = fn
		R = iV
		S = iW
		T = iX
		U = iY
		V = iZ
		W = i0
		X = i1
		Y = i2
		Z = i3
		aa = i4
		ab = i6
		ac = i7
		ad = i8
		ae = i9
		af = ja
		ag = jb
		ah = jc
		ai = jd
		aj = 11
		goto b
	}
	goto da
eT:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 8
	rg = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(rg)))
	rh = *(*int32)(unsafe.Add(a, uint32(jf)))
	ri = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	fo = rh
	jg = ri
	goto eU
e3:
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = 0
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA + 4
	rB = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = fp
	*(*int32)(unsafe.Add(a, uint32(jj)+4)) = fq
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE + 8
	goto e2
eV:
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm - 4
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	jh = rp
	goto eW
eX:
	rr = m.G0
	cM = rr - 16
	m.G0 = cM
	*(*int32)(unsafe.Add(a, uint32(cM))) = fo
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = 4
	rs = *(*int32)(unsafe.Add(a, _consts[20]))
	fp = rs
	fq = cM
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn3887(m, fp, 16956367, fq)
	a = m.M
	b = m.StepsLeft
	ru = m.G1
	if ru == 1 {
		goto e3
	}
	goto e0
e1:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.G0 = aM + 16
	m.StepsLeft = b
	return aL
aD:
	jx = 0
	rT = m.G1
	if rT == 2 {
		goto e4
	}
	fI = cN
	jz = jx
e5:
	r0 = m.G1
	if r0 == 2 {
		goto e6
	}
	jA = jx
e7:
	r7 = m.G1
	if r7 == 0 {
		goto e8
	}
	fK = fI
	fL = jz
e9:
	sa = m.G1
	jB = 0
	if base.B2i32(sa == jB)|base.B2i32(jA == jB) != 0 {
		goto fa
	}
fb:
	sc = m.G1
	if sc == 0 {
		goto fc
	}
fd:
	sm = m.G1
	if sm == 1 {
		A = fz
		B = cN
		C = fA
		D = fB
		E = fC
		F = fD
		G = fF
		H = fG
		I = fH
		J = 9
		goto a
	}
	goto aE
e4:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 8
	rX = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(rX)))
	rY = *(*int32)(unsafe.Add(a, uint32(jy)))
	rZ = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	fI = rY
	jz = rZ
	goto e5
fe:
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(se))) = 0
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + 4
	si = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = fK
	*(*int32)(unsafe.Add(a, uint32(jC)+4)) = fL
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 8
	goto fd
e6:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 4
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	jA = r6
	goto e7
e8:
	r8 = m.G0
	fJ = r8 - 16
	m.G0 = fJ
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fI
	r9 = *(*int32)(unsafe.Add(a, _consts[20]))
	fK = r9
	fL = fJ
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn3887(m, fK, 16903234, fL)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		goto fe
	}
	goto fb
fc:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	sp = *(*int32)(unsafe.Add(a, _consts[31]))
	cO = sp
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3887(m, cO, 16975188, 0)
	a = m.M
	b = m.StepsLeft
	sr = m.G1
	if sr == 1 {
		A = cO
		B = fM
		C = fN
		D = fO
		E = fP
		F = fQ
		G = fS
		H = fT
		I = fU
		J = 10
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	su = *(*int32)(unsafe.Add(a, _consts[20]))
	cP = su
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3887(m, cP, 16830110, 0)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		A = cP
		B = fV
		C = fW
		D = fX
		E = fY
		F = fZ
		G = f1
		H = f2
		I = f3
		J = 11
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	sz = *(*int32)(unsafe.Add(a, _consts[20]))
	f4 = sz
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3887(m, f4, 16830110, 0)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		A = f4
		B = jG
		C = jH
		D = jI
		E = jJ
		F = jK
		G = jM
		H = jN
		I = jO
		J = 12
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, lt, lu, lv, lw, lx, a4, ly, lz, lA, lB, lC, y, C, w, dz int32
	var gM, lD, lE, lF, lG, lH, lI, lJ, z, lK, lL, a5, A, D, lM, gN int32
	var lN, lO, lP, lQ, lR, ag, lS, lT, lU, lV, lW, lX, lY, B, x, bR int32
	var gO, dA, gP, bS, lZ, l4, l5, l6, l7, l8, l9, T, ma, a6, mb, gQ int32
	var dB, bT, dC, mc, bU, dD, dE, dF, md, gR, bV, me, mf, mg, mh, mi int32
	var bW, mj, mk, ml, mm, dG, bX, bY, gS, mn, mo, mp, mq, mr, ms, mt int32
	var dH, mu, mv, gT, a7, mw, gU, mx, my, dI, mz, dJ, mA, dK, mB, mC int32
	var gV, mD, gW, gX, mE, mF, mG, mH, mI, mJ, bZ, mK, mL, mM, gY, mN int32
	var gZ, t, dL, N, F, mO, g0, b0, U, mP, mQ, b1, mR, dM, mS, mT int32
	var mU, mV, mW, dN, mX, mY, mZ, V, dO, g1, m0, m1, m2, m3, m4, m5 int32
	var m6, dP, m7, g2, dQ, aK, m8, m9, na, g3, g4, nb, g5, nc, nd, dR int32
	var ne, dS, nf, ng, g6, nh, g7, b2, ni, g8, g9, nj, nk, nl, nm, nn int32
	var no, dT, np, nq, nr, ha, hb, ns, a8, nt, dU, nu, nv, hc, ah, aL int32
	var nw, nx, hd, ny, nz, dV, W, nA, b3, dW, he, hf, b4, b5, aM, hg int32
	var hh, a9, nB, nC, b6, nD, nE, nF, b7, nG, hi, hj, dX, G, H, I int32
	var nH, nI, J, nJ, nK, hk, hl, hm, hn, E, nL, nM, ho, nN, nO, b8 int32
	var nP, nQ, nR, nS, nT, nU, hp, nV, nW, b9, dY, nX, nY, nZ, n0, n1 int32
	var n2, n3, n4, hq, n5, n6, hr, n7, n8, n9, oa, ob, oc, od, hs, oe int32
	var of, og, ht, oh, ba, oi, hu, hv, ai, aj, ak, al, am, oj, ca, dZ int32
	var d0, d1, d2, d3, d4, ok, ol, om, on, oo, op, oq, or, d5, os, ot int32
	var ou, ov, ow, ox, oy, hw, oz, hx, oA, d6, oB, hy, oC, oD, oE, oF int32
	var oG, oH, oI, hz, oJ, oK, oL, oM, oN, oO, oP, hA, d7, d8, d9, ea int32
	var eb, ec, oQ, oR, cb, oS, oT, oU, hB, hC, hD, hE, hF, hG, hH, oV int32
	var oW, ed, oX, oY, oZ, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, o0, o1, o2, o3, o4, o5, aC, o6, o7, o8, cc, cd int32
	var ee, ce, cf, ef, eg, eh, o9, aN, bb, cg, hI, bc, hJ, ei, pa, pb int32
	var ch, ci, pc, cj, pd, pe, pf, pg, ph, X, pi, pj, pk, pl, pm, pn int32
	var po, pp, ej, hK, ek, e, d, ck, f, bd, pq, pr, ps, pt, pu, pv int32
	var pw, g, px, py, cl, cm, c, pz, hL, aO, pA, pB, pC, pD, pE, be int32
	var pF, pG, pH, pI, pJ, aP, hM, hN, hO, hP, pK, pL, pM, pN, pO, pP int32
	var pQ, hQ, pR, pS, el, cn, pT, pU, hR, hS, em, en, bf, eo, hT, pV int32
	var co, pW, pX, hU, hV, cp, cq, pY, hW, pZ, hX, p0, p1, hY, p2, p3 int32
	var p4, ep, hZ, p5, p6, h0, bg, p7, p8, p9, qa, qb, qc, qd, bh, qe int32
	var qf, qg, h1, qh, bi, qi, eq, qj, h2, qk, ql, qm, cr, h3, qn, h4 int32
	var er, h5, qo, h6, qp, es, et, aQ, O, v, qq, qr, h7, qs, aR, qt int32
	var qu, qv, qw, qx, qy, qz, h8, qA, qB, r, h9, qC, qD, eu, qE, qF int32
	var qG, qH, qI, qJ, qK, qL, ia, qM, ib, qN, ev, qO, ic, qP, qQ, qR int32
	var qS, qT, qU, qV, id, qW, qX, qY, ie, qZ, ew, q0, cs, q1, q2, ct int32
	var q3, bj, q4, q5, q6, q7, q8, cu, q9, ra, rb, rc, cv, ig, ih, ii int32
	var rd, re, rf, rg, rh, ri, rj, ij, rk, rl, ik, il, im, in, rm, io int32
	var ip, iq, rn, ro, rp, ex, ir, ey, ez, eA, is, it, eB, rq, iu, rr int32
	var rs, rt, ru, rv, rw, rx, ry, cw, rz, rA, rB, iv, rC, iw, rD, rE int32
	var ix, rF, iy, iz, iA, iB, rG, cx, rH, cy, eC, rI, rJ, rK, P, rL int32
	var eD, rM, rN, iC, cz, cA, rO, cB, iD, rP, eE, rQ, cC, eF, rR, rS int32
	var rT, eG, rU, iE, eH, rV, iF, iG, iH, eI, rW, iI, rX, bk, rY, rZ int32
	var r0, cD, aD, r1, r2, r3, r4, r5, r6, eJ, r7, r8, r9, cE, eK, cF int32
	var sa, sb, sc, sd, se, sf, sg, eL, sh, iJ, si, sj, sk, iK, sl, sm int32
	var iL, sn, so, sp, sq, sr, ss, eM, st, su, sv, iM, sw, iN, sx, sy int32
	var cG, sz, eN, sA, sB, sC, sD, sE, eO, sF, sG, sH, Y, eP, iO, sI int32
	var sJ, sK, sL, sM, sN, sO, eQ, sP, iP, eR, aS, sQ, sR, sS, iQ, iR int32
	var sT, iS, sU, sV, eS, sW, eT, sX, sY, iT, sZ, iU, cH, s0, iV, iW int32
	var s1, s2, s3, s4, s5, s6, eU, s7, s8, s9, iX, ta, cI, tb, tc, cJ int32
	var td, iY, te, tf, tg, th, ti, eV, tj, tk, tl, cK, eW, cL, tm, tn int32
	var to, tp, tq, tr, ts, eX, tt, iZ, tu, tv, tw, i0, tx, ty, i1, tz int32
	var tA, tB, tC, tD, tE, eY, tF, tG, tH, i2, tI, i3, Q, Z, R, tJ int32
	var tK, bl, i4, tL, tM, tN, tO, tP, tQ, tR, tS, cM, tT, tU, tV, tW int32
	var tX, tY, tZ, t0, i5, bm, t1, t2, i6, t3, t4, t5, t6, t7, t8, i7 int32
	var t9, ua, ub, uc, ud, i8, ue, aT, uf, ug, cN, uh, ui, uj, uk, ul int32
	var um, eZ, un, uo, up, cO, e0, cP, uq, ur, us, ut, uu, uv, uw, e1 int32
	var ux, i9, uy, uz, uA, ja, uB, uC, jb, uD, uE, uF, uG, uH, uI, e2 int32
	var uJ, uK, uL, jc, uM, jd, uN, uO, cQ, uP, uQ, je, jf, uR, jg, jh int32
	var uS, ji, cR, e3, cS, cT, uT, uU, cU, uV, e4, uW, jj, e5, e6, jk int32
	var uX, bn, uY, uZ, cV, u0, jl, e7, jm, jn, u, cW, e8, bo, aE, u1 int32
	var u2, jo, jp, u3, jq, jr, js, jt, u4, e9, u5, cX, cY, u6, fa, u7 int32
	var bp, aU, cZ, u8, u9, va, c0, vb, ju, jv, jw, jx, fb, vc, vd, jy int32
	var jz, ve, fc, jA, c1, fd, bq, aV, vf, vg, vh, aF, vi, vj, vk, vl int32
	var vm, vn, vo, jB, vp, vq, s, jC, vr, vs, fe, vt, vu, vv, vw, vx int32
	var vy, vz, vA, jD, vB, jE, vC, ff, vD, jF, vE, vF, vG, vH, vI, vJ int32
	var vK, jG, vL, vM, vN, jH, vO, c2, vP, jI, jJ, vQ, c3, c4, fg, vR int32
	var fh, vS, vT, vU, vV, vW, fi, vX, vY, vZ, S, jK, fj, v0, v1, v2 int32
	var v3, v4, v5, v6, fk, v7, v8, jL, jM, v9, fl, fm, wa, jN, fn, wb int32
	var wc, aG, wd, fo, we, wf, wg, wh, jO, wi, jP, jQ, wj, jR, jS, jT int32
	var wk, wl, wm, wn, wo, wp, fp, wq, wr, ws, fq, wt, K, wu, wv, ww int32
	var jU, br, jV, bs, c5, wx, jW, fr, wy, jX, jY, L, bt, aa, wz, jZ int32
	var j0, fs, c6, wA, c7, wB, wC, wD, wE, wF, bu, wG, wH, wI, wJ, wK int32
	var ft, c8, j1, fu, j2, wL, wM, wN, wO, wP, wQ, wR, fv, wS, j3, fw int32
	var fx, fy, wT, j4, wU, wV, aW, wW, j5, wX, wY, j6, fz, wZ, j7, w0 int32
	var w1, j8, j9, ka, w2, w3, w4, w5, w6, w7, bv, w8, w9, xa, kb, xb int32
	var fA, xc, aX, fB, xd, aY, xe, c9, xf, da, xg, xh, xi, xj, xk, bw int32
	var xl, xm, xn, xo, xp, fC, db, kc, fD, kd, xq, xr, xs, xt, xu, xv int32
	var xw, fE, xx, ke, fF, fG, fH, xy, kf, xz, xA, aZ, xB, kg, xC, xD int32
	var kh, fI, xE, ki, xF, xG, kj, kk, kl, xH, xI, xJ, xK, xL, xM, bx int32
	var xN, xO, xP, km, xQ, fJ, xR, kn, xS, dc, xT, dd, xU, xV, xW, xX int32
	var xY, by, xZ, x0, x1, x2, x3, fK, de, ko, fL, kp, x4, x5, x6, x7 int32
	var x8, x9, ya, fM, yb, kq, fN, fO, fP, yc, kr, yd, ye, a0, yf, ks int32
	var yg, yh, kt, fQ, yi, ku, yj, yk, kv, kw, kx, yl, ym, yn, yo, yp int32
	var yq, bz, yr, ys, yt, ky, yu, kz, bA, bB, yv, bC, yw, yx, yy, yz int32
	var yA, bD, yB, yC, yD, yE, yF, ab, fR, kA, fS, fT, yG, yH, yI, yJ int32
	var yK, yL, yM, df, yN, yO, fU, aH, yP, kB, yQ, yR, dg, yS, kC, fV int32
	var dh, yT, yU, kD, yV, kE, yW, yX, yY, kF, yZ, di, dj, bE, y0, fW int32
	var y1, y2, fX, y3, fY, fZ, kG, y4, y5, f0, f1, y6, kH, y7, y8, y9 int32
	var f2, f3, f4, f5, f6, za, zb, zc, zd, ze, zf, bF, zg, zh, zi, zj int32
	var zk, zl, bG, zm, f7, zn, kI, f8, f9, kJ, zo, bH, zp, zq, dk, zr int32
	var kK, bI, ac, bJ, a1, zs, zt, dl, zu, bK, zv, zw, zx, zy, zz, dm int32
	var zA, zB, zC, zD, dn, kL, kM, kN, zE, zF, zG, zH, zI, zJ, zK, kO int32
	var zL, zM, kP, kQ, kR, kS, zN, kT, kU, kV, zO, zP, zQ, ga, kW, gb int32
	var gc, gd, kX, kY, ge, zR, kZ, zS, zT, zU, zV, zW, zX, zY, zZ, do int32
	var z0, z1, z2, k0, z3, bL, z4, z5, z6, gf, z7, k1, gg, gh, k2, z8 int32
	var bM, z9, Aa, dp, Ab, dq, Ac, Ad, Ae, k3, k4, k5, bN, ad, ae, aI int32
	var aJ, Af, k6, k7, k8, k9, Ag, gi, gj, bO, Ah, Ai, dr, Aj, gk, Ak int32
	var la, lb, gl, gm, gn, ds, dt, Al, Am, gp, gq, gr, gs, gt, An, bP int32
	var du, dv, a2, dw, dx, dy, Ao, lc, ld, Ap, Aq, Ar, As, At, Au, Av int32
	var Aw, Ax, gu, Ay, Az, AA, AB, AC, AD, AE, le, AF, lf, AG, gv, AH int32
	var lg, AI, AJ, AK, AL, AM, AN, AO, lh, AP, AQ, AR, AS, AT, AU, AV int32
	var gw, gx, gy, a3, gz, gA, gB, AW, AX, AY, li, lj, AZ, A0, A1, A2 int32
	var A3, A4, A5, A6, A7, gC, A8, A9, Ba, Bb, Bc, Bd, Be, lk, Bf, ll int32
	var Bg, gD, Bh, lm, Bi, Bj, Bk, Bl, Bm, Bn, Bo, ln, Bp, Bq, Br, Bs int32
	var Bt, Bu, Bv, h, i, j, k, l, n, o, p, Bw, Bx, By, Bz, BA int32
	var BB, af, BC, BD, BE, lo, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO int32
	var BP, gE, BQ, BR, BS, BT, BU, BV, BW, lp, BX, lq, BY, gF, BZ, lr int32
	var B0, B1, B2, B3, B4, B5, B6, ls, B7, B8, B9, Ca, Cb, Cc, Cd, gG int32
	var gH, gI, gJ, gK, gL, Ce, Cf, Cg, Ch, Ci, Cj, bQ, Ck, Cl, Cm int32
	_, _, _, _ = sk, tw, uA, y7
	q = 0
	lt = m.G1
	if lt == 2 {
		goto as
	}
	y = l0
	C = l1
	w = l2
	dz = l3
	gM = q
at:
	lD = m.G1
	if lD == 2 {
		goto au
	}
	z = q
av:
	lK = m.G1
	if lK == 0 {
		goto aw
	}
	A = dz
	D = gM
ax:
	lM = m.G1
	gN = 0
	if base.B2i32(lM == gN)|base.B2i32(z == gN) != 0 {
		goto ay
	}
	aN = y
	bb = C
	cg = w
	hI = A
	bc = D
	hJ = q
	ei = z
az:
	pa = m.G1
	if pa == 0 {
		goto aA
	}
	ch = cg
	ci = hI
aB:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(ei == 1) != 0 {
		goto aC
	}
aD:
	BG = m.G1
	if BG == 0 {
		goto aE
	}
aF:
	BI = m.G1
	if base.B2i32(BI == 0)|base.B2i32(ei == 2) != 0 {
		goto aG
	}
aH:
	Cd = m.G1
	if Cd == 0 {
		goto aI
	}
	m.StepsLeft = b
	return
as:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 20
	lx = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(a4)))
	lz = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	lC = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	y = ly
	C = lC
	w = lz
	dz = lA
	gM = lB
	goto at
k:
	Ce = m.G2
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = gL
	Cg = m.G2
	Ch = m.G2
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	*(*int32)(unsafe.Add(a, uint32(Cg))) = Ci + 4
	Cj = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(Cj)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gG
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = gH
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = gJ
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = gK
	Ck = m.G2
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Ck))) = Cm + 20
	m.StepsLeft = b
	return
au:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	z = lJ
	goto av
aw:
	lL = m.G0
	a5 = lL - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dz
	A = a5 + 8
	D = a5
	goto ax
ay:
	lN = m.G1
	if lN == 2 {
		goto aJ
	}
	B = y
	x = A
	bR = w
	gO = q
	dA = q
	gP = q
	bS = q
aK:
	lZ = m.G1
	if lZ == 2 {
		goto aL
	}
	T = q
aM:
	ma = m.G1
	if ma != 0 {
		goto aN
	}
	a6 = base.B2i32(bR == 2)
aO:
	mb = m.G1
	if mb == 0 {
		goto aP
	}
	bU = bR
	dD = a6
	dE = dA
	dF = gP
aQ:
	md = m.G1
	gR = 0
	if base.B2i32(md == gR)|base.B2i32(T == gR) != 0 {
		goto aR
	}
	gZ = bU
aS:
	t = gZ
	dL = dD
	N = dE
	F = dF
z:
	mO = m.G1
	if mO == 0 {
		goto aT
	}
	b0 = dL
	U = bS
aU:
	mP = m.G1
	if mP == 0 {
		goto aV
	}
	b1 = b0
aW:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(T == 1) != 0 {
		goto aX
	}
	a8 = b1
aY:
	nt = m.G1
	if nt == 0 {
		goto aZ
	}
	a9 = a8
a0:
	nB = m.G1
	if nB == 0 {
		goto a1
	}
	b6 = B
a2:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(T == 2) != 0 {
		goto a3
	}
	b7 = b6
a4:
	nG = m.G1
	if nG == 0 {
		goto a5
	}
	hj = b7
a6:
	dX = hj
	G = a9
	H = N
	I = U
A:
	nH = m.G1
	if nH == 0 {
		goto a7
	}
	hl = dX
	hm = x
a8:
	hn = hl
	E = hm
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = m.G1
	if nL == 0 {
		goto ba
	}
	b8 = hn
bb:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(T == 3) != 0 {
		goto bc
	}
	ba = E
bd:
	oi = m.G1
	if oi == 0 {
		goto be
	}
	hv = b8
bf:
	ai = hv
	aj = ba
	ak = G
	al = H
	am = I
c:
	oj = m.G1
	if oj == 0 {
		cc = y
		cd = C
		ee = w
		ce = A
		cf = D
		ef = q
		eg = z
		eh = t
		goto l
	}
	ca = ai
	dZ = aj
	d0 = t
	d1 = ak
	d2 = al
	d3 = F
	d4 = am
bg:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(T == 4) != 0 {
		goto bh
	}
bi:
	oP = m.G1
	if oP == 0 {
		goto bj
	}
	hA = ca
	d7 = dZ
	d8 = d0
	d9 = d1
	ea = d2
	eb = d3
	ec = d4
bk:
	oQ = m.G1
	if oQ == 0 {
		goto bl
	}
	cb = hA
bm:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(T == 5) != 0 {
		goto bn
	}
bo:
	oU = m.G1
	if oU == 0 {
		goto bp
	}
	hB = cb
	hC = d7
	hD = d8
	hE = d9
	hF = ea
	hG = eb
	hH = ec
bq:
	oV = m.G1
	if oV == 0 {
		goto br
	}
	ed = hB
bs:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(T == 6) != 0 {
		goto bt
	}
bu:
	oZ = m.G1
	if oZ == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	o9 = m.G1
	if o9 == 1 {
		gG = cc
		gH = cd
		gI = ee
		gJ = ce
		gK = cf
		gL = 0
		goto k
	}
	aN = cc
	bb = cd
	cg = eh
	hI = ce
	bc = cf
	hJ = ef
	ei = eg
	goto az
aJ:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 28
	lR = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(ag)))
	lT = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	lV = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	lW = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	lX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	B = lS
	x = lY
	bR = lX
	gO = lT
	dA = lU
	gP = lW
	bS = lV
	goto aK
b:
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = aB
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 4
	o5 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ar
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = aw
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 28
	cc = an
	cd = ao
	ee = ap
	ce = aq
	cf = ay
	ef = az
	eg = aA
	eh = 0
	goto l
aL:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	T = l9
	goto aM
aN:
	a6 = gO
	goto aO
aP:
	if a6 == 0 {
		goto bw
	}
	dB = 1
	bT = *(*int32)(unsafe.Add(a, uint32(B+76)))
	if bT&dB != 0 {
		ca = B
		dZ = x
		d0 = bT
		d1 = a6
		d2 = dA
		d3 = dB
		d4 = bS
		goto bg
	}
	dC = base.B2i32(bT == 2)
	if dC == 0 {
		goto bx
	}
	mc = *(*int32)(unsafe.Add(a, _consts[32]))
	bU = mc
	dD = dC
	dE = 1
	dF = 0
	goto aQ
bw:
	gQ = 1
	t = bR
	dL = a6
	N = gQ
	F = gQ
	goto z
bx:
	t = bT
	dL = dC
	N = 0
	F = dB
	goto z
aR:
	bV = 0
	me = m.G1
	if me == 2 {
		goto by
	}
	dG = bU
	bX = bV
	bY = bV
	gS = bV
bz:
	mn = m.G1
	if mn == 2 {
		goto bA
	}
	dH = bV
bB:
	mu = m.G1
	if mu == 0 {
		goto bC
	}
	a7 = gS
bD:
	mw = m.G1
	gU = 0
	if base.B2i32(mw == gU)|base.B2i32(dH == gU) != 0 {
		goto bE
	}
	dI = bX
bF:
	mz = m.G1
	if mz == 0 {
		goto bG
	}
	dJ = dI
bH:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(dH == 1) != 0 {
		goto bI
	}
	gV = bY
bJ:
	mD = m.G1
	if mD == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mN = m.G1
	if mN == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = B
		as = x
		at = bU
		au = dD
		av = dE
		aw = dF
		ax = bS
		ay = D
		az = q
		aA = z
		aB = 0
		goto b
	}
	gZ = gY
	goto aS
by:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 16
	mi = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(bW)))
	mk = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	mm = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	dG = mj
	bX = mm
	bY = mk
	gS = ml
	goto bz
C:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = gX
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dG
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = a7
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 16
	gY = 0
	goto B
bA:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	dH = mt
	goto bB
bC:
	mv = m.G0
	gT = mv - 16
	m.G0 = gT
	a7 = gT
	goto bD
bE:
	m.StepsLeft = b - 1
	mx = Fn7433(m, bX, bY)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		gW = bX
		gX = 0
		goto C
	}
	dI = mx
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dI
	dJ = a7 + 12
	goto bH
bI:
	dK = 1
	m.StepsLeft = b - 1
	mB = Fn5978(m, dK, dJ, dG)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == dK {
		gW = dJ
		gX = dK
		goto C
	}
	gV = mB
	goto bJ
bK:
	m.G0 = a7 + 16
	gY = gV
	goto B
aT:
	g0 = *(*int32)(unsafe.Add(a, uint32(x)))
	b0 = g0
	U = g0 - 2
	goto aU
aV:
	switch U {
	case 0:
		dX = B
		G = b0
		H = N
		I = U
		goto A
	default:
		a9 = b0
		goto a0
	case 8:
	}
	if N != 0 {
		mQ = *(*int32)(unsafe.Add(a, _consts[33]))
		b1 = mQ
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	cc = y
	cd = C
	ee = w
	ce = A
	cf = D
	ef = q
	eg = z
	eh = t
	goto l
aX:
	dM = 0
	mS = m.G1
	if mS == 2 {
		goto bL
	}
	V = t
	dO = b1
	g1 = dM
bM:
	m0 = m.G1
	if m0 == 2 {
		goto bN
	}
	dP = dM
bO:
	m7 = m.G1
	if m7 == 0 {
		goto bP
	}
	dQ = dM
	aK = g1
bQ:
	m8 = m.G1
	m9 = m.G1
	if m9 != 0 {
		goto bR
	}
	if dQ != 0 {
		b2 = aK
		goto m
	}
	if V&3 != 0 {
		b2 = aK
		goto m
	}
	na = *(*int32)(unsafe.Add(a, uint32(V)))
	g3 = base.B2i32(na&30 != 2)
bS:
	if g3 != 0 {
		goto bT
	}
	g4 = 1
bU:
	if g4 != 0 {
		goto bV
	}
	dS = V
bW:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(dP == 1) != 0 {
		goto bX
	}
	g7 = aK
bY:
	b2 = g7
m:
	ni = m.G1
	if ni == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hb = 1
	ns = m.G1
	if ns == hb {
		an = y
		ao = C
		ap = w
		aq = A
		ar = B
		as = x
		at = t
		au = b1
		av = N
		aw = F
		ax = U
		ay = D
		az = q
		aA = z
		aB = hb
		goto b
	}
	a8 = ha
	goto aY
bL:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 12
	mW = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(dN)))
	mY = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	V = mX
	dO = mY
	g1 = mZ
	goto bM
E:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = g9
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = g8
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = aK
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 12
	ha = 0
	goto D
bN:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	dP = m6
	goto bO
bP:
	g2 = 0
	dQ = base.B2i32(V == g2)
	aK = g2
	goto bQ
bR:
	g3 = dQ
	goto bS
bT:
	g4 = m8
	goto bU
bV:
	nb = m.G1
	g5 = 0
	if base.B2i32(nb == g5)|base.B2i32(dP == g5) != 0 {
		goto b0
	}
	dR = V
b1:
	ne = m.G1
	if ne|dR == 0 {
		b2 = aK
		goto m
	}
	dS = dR
	goto bW
b0:
	m.StepsLeft = b - 1
	nc = Fn8369(m, V)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		g8 = V
		g9 = 0
		goto E
	}
	dR = nc
	goto b1
bX:
	m.StepsLeft = b - 1
	ng = Fn8399(m, dS, dO)
	a = m.M
	b = m.StepsLeft
	g6 = 1
	nh = m.G1
	if nh == g6 {
		g8 = dS
		g9 = g6
		goto E
	}
	g7 = ng
	goto bY
bZ:
	ha = b2
	goto D
aZ:
	if a8 != 0 {
		ai = B
		aj = x
		ak = a8
		al = N
		am = U
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(B+8)))
	nu = *(*int32)(unsafe.Add(a, uint32(B)))
	nv = *(*int32)(unsafe.Add(a, uint32(B+4)))
	hc = nu + nv<<2
	if uint32(dU) < uint32(hc) {
		goto b2
	}
	he = a8
	hf = dU
b3:
	b4 = he
	b5 = hf
	aM = 0
n:
	if aM != 0 {
		goto b4
	}
	hg = B + 76
b5:
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(x))) = hh
	dX = hh
	G = b4
	H = b5
	I = aM
	goto A
b2:
	ah = dU
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if nw&128 != 0 {
		b3 = aL
		goto o
	}
	nx = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	hd = 4
	ny = *(*int32)(unsafe.Add(a, uint32(nx+hd)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny+84))))
	switch nz&31 - hd {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
		b3 = aL
	}
o:
	dW = ah + 28
	if uint32(dW) < uint32(hc) {
		ah = dW
		goto b6
	}
	he = b3
	hf = dW
	goto b3
b8:
	dV = aL - 12
	W = *(*int32)(unsafe.Add(a, uint32(dV)))
	if W == 0 {
		goto F
	}
	if W&3 != 0 {
		goto F
	}
	nA = *(*int32)(unsafe.Add(a, uint32(W)))
	if nA&31 == 26 {
		b3 = W
		goto o
	}
	b4 = W
	b5 = ah
	aM = dV
	goto n
b7:
	b4 = aL
	b5 = ah
	aM = aL - 12
	goto n
F:
	if W&1 == 0 {
		b4 = W
		b5 = ah
		aM = dV
		goto n
	}
	b3 = W
	goto o
b4:
	hg = aM
	goto b5
a1:
	nC = *(*int32)(unsafe.Add(a, _consts[34]))
	b6 = nC
	goto a2
a3:
	m.StepsLeft = b - 1
	nE = Fn5966(m, a9, b6)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = b6
		as = x
		at = t
		au = a9
		av = N
		aw = F
		ax = U
		ay = D
		az = q
		aA = z
		aB = 2
		goto b
	}
	b7 = nE
	goto a4
a5:
	hi = base.B2i32(b7 == 0)
	if b7 == 0 {
		hA = hi
		d7 = x
		d8 = t
		d9 = a9
		ea = N
		eb = F
		ec = U
		goto bk
	}
	hj = hi
	goto a6
a7:
	nI = base.B2i32(F == 0)
	if F == 0 {
		ai = nI
		aj = x
		ak = G
		al = H
		am = I
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	nJ = base.B2i32(J == 2)
	if J == 2 {
		ai = nJ
		aj = J
		ak = G
		al = H
		am = I
		goto c
	}
	nK = base.B2i32(J == t)
	if J == t {
		ai = nK
		aj = J
		ak = G
		al = H
		am = I
		goto c
	}
	hk = base.B2i32(J == 10)
	if J == 10 {
		ai = hk
		aj = J
		ak = G
		al = H
		am = I
		goto c
	}
	hl = hk
	hm = J
	goto a8
ba:
	nM = base.B2i32(E == t)
	if E == t {
		hB = nM
		hC = E
		hD = t
		hE = G
		hF = H
		hG = F
		hH = I
		goto bq
	}
	if E == 0 {
		goto G
	}
	if E&3 != 0 {
		goto G
	}
	ho = *(*int32)(unsafe.Add(a, uint32(E)))
	nN = base.B2i32(ho&31 == 26)
	if ho&31 == 26 {
		ai = nN
		aj = E
		ak = G
		al = H
		am = I
		goto c
	}
G:
	nO = *(*int32)(unsafe.Add(a, _consts[33]))
	b8 = nO
	goto bb
bc:
	nQ = m.G1
	if nQ == 2 {
		goto b9
	}
	b9 = E
	dY = b8
ca:
	nX = m.G1
	nY = m.G1
	if nY == 2 {
		goto cb
	}
	hq = 0
cc:
	if base.B2i32(nX == 0)|base.B2i32(hq == 0) != 0 {
		goto cd
	}
	hr = b9
ce:
	n7 = m.G1
	if n7 == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	oh = m.G1
	if oh == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = b8
		as = E
		at = t
		au = G
		av = H
		aw = F
		ax = I
		ay = D
		az = q
		aA = z
		aB = 3
		goto b
	}
	ba = ht
	goto bd
b9:
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT - 8
	nU = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(nU)))
	nV = *(*int32)(unsafe.Add(a, uint32(hp)))
	nW = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	b9 = nV
	dY = nW
	goto ca
cg:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = 0
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = b9
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = dY
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 8
	ht = 0
	goto H
cb:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	hq = n4
	goto cc
cd:
	m.StepsLeft = b - 1
	n5 = Fn8376(m, b9, dY, 2)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		goto cg
	}
	hr = n5
	goto ce
cf:
	ht = hr
	goto H
be:
	hu = base.B2i32(ba != 2)
	if ba != 2 {
		hn = hu
		E = ba
		goto a9
	}
	hv = hu
	goto bf
bh:
	ol = m.G1
	if ol == 2 {
		goto ch
	}
	d5 = ca
ci:
	os = m.G1
	if os == 2 {
		goto cj
	}
	hw = 0
ck:
	oz = m.G1
	if oz == 0 {
		goto cl
	}
	d6 = d5
cm:
	oB = m.G1
	hy = 0
	if base.B2i32(oB == hy)|base.B2i32(hw == hy) != 0 {
		goto cn
	}
co:
	oD = m.G1
	if oD == 0 {
		goto cp
	}
cq:
	oO = m.G1
	if oO == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = ca
		as = dZ
		at = d0
		au = d1
		av = d2
		aw = d3
		ax = d4
		ay = D
		az = q
		aA = z
		aB = 4
		goto b
	}
	goto bi
ch:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	d5 = or
	goto ci
cr:
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = 0
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	hz = 4
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + hz
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = d6
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + hz
	goto cq
cj:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	hw = oy
	goto ck
cl:
	hx = *(*int32)(unsafe.Add(a, uint32(d5+12)))
	*(*int32)(unsafe.Add(a, uint32(hx+16))) = 8
	oA = *(*int32)(unsafe.Add(a, uint32(hx+8)))
	d6 = oA
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn9548(m, d6)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		goto cr
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	oR = *(*int32)(unsafe.Add(a, _consts[7]))
	cb = oR
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3887(m, cb, 16895989, 0)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = cb
		as = d7
		at = d8
		au = d9
		av = ea
		aw = eb
		ax = ec
		ay = D
		az = q
		aA = z
		aB = 5
		goto b
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	oW = *(*int32)(unsafe.Add(a, _consts[20]))
	ed = oW
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3887(m, ed, 16808286, 0)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		an = y
		ao = C
		ap = w
		aq = A
		ar = ed
		as = hC
		at = hD
		au = hE
		av = hF
		aw = hG
		ax = hH
		ay = D
		az = q
		aA = z
		aB = 6
		goto b
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cg
	pb = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ch = pb
	ci = cg
	goto aB
aC:
	cj = 0
	pd = m.G1
	if pd == 2 {
		goto cs
	}
	ej = ci
	hK = cj
	ek = cj
	e = ch
	d = aN
	ck = cj
	f = bb
	bd = hJ
ct:
	pq = m.G1
	if pq == 2 {
		goto cu
	}
	g = cj
cv:
	px = m.G1
	if px == 0 {
		goto cw
	}
	cm = ej
	c = hK
cx:
	pz = m.G1
	hL = 0
	if base.B2i32(pz == hL)|base.B2i32(g == hL) != 0 {
		goto cy
	}
	bi = cm
cz:
	qi = m.G1
	if qi == 0 {
		goto cA
	}
	eq = ek
cB:
	qj = m.G1
	if qj == 0 {
		goto cC
	}
	et = bi
	aQ = eq
	O = ck
	v = bd
cD:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(g == 1) != 0 {
		goto cE
	}
	aR = et
cF:
	qt = m.G1
	if qt == 0 {
		goto cG
	}
cH:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(g == 2) != 0 {
		goto cI
	}
	ew = aR
cJ:
	q0 = m.G1
	if q0 != 0 {
		goto cK
	}
	cs = base.B2i32(ew == 0)
cL:
	q1 = m.G1
	if q1 == 0 {
		goto cM
	}
	ct = cs
cN:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(g == 3) != 0 {
		goto cO
	}
	iw = ct
cP:
	rD = m.G1
	if rD == 0 {
		goto cQ
	}
	ix = iw
cR:
	rF = m.G1
	if rF == 0 {
		goto cS
	}
	cy = ix
	eC = aQ
cT:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(g == 4) != 0 {
		goto cU
	}
	P = cy
cV:
	rL = m.G1
	if rL != 0 {
		goto cW
	}
	eD = base.B2i32(e == 10)
cX:
	rM = m.G1
	if rM == 0 {
		goto cY
	}
	cz = eD
	cA = O
cZ:
	rO = m.G1
	if rO == 0 {
		goto c0
	}
	cC = cz
	eF = cA
c1:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(g == 5) != 0 {
		goto c2
	}
	eG = cC
c3:
	rU = m.G1
	if rU == 0 {
		goto c4
	}
c5:
	iE = eG
	eH = eF
c6:
	rV = m.G1
	if rV == 0 {
		goto c7
	}
	iG = iE
c8:
	iH = iG
	eI = eH
c9:
	rW = m.G1
	if rW == 0 {
		goto da
	}
	cD = iH
	aD = eI
db:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(g == 6) != 0 {
		goto dc
	}
	iN = cD
dd:
	sx = m.G1
	if sx == 0 {
		goto de
	}
	cG = iN
df:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(g == 7) != 0 {
		goto dg
	}
	cI = cG
dh:
	tb = m.G1
	if tb == 0 {
		goto di
	}
	cJ = cI
dj:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(g == 8) != 0 {
		goto dk
	}
	i3 = e
dl:
	Q = cJ
	Z = i3
	R = aD
d:
	tJ = m.G1
	tK = m.G1
	if tK != 0 {
		goto dm
	}
	bl = base.B2i32(P != 2)
dn:
	if bl != 0 {
		goto do
	}
	i4 = 1
dp:
	if i4 != 0 {
		goto dq
	}
	je = bl
	jf = Z
dr:
	uR = m.G1
	if uR != 0 {
		goto ds
	}
	jg = d + 84
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg))))
	if jh&1 != 0 {
		goto dt
	}
du:
	ji = d
dv:
	cR = Q
	e3 = jf
	cS = R
	cT = ji
I:
	uT = m.G1
	if uT == 0 {
		goto dw
	}
	jm = cT
	jn = e3
dx:
	u = jm
	cW = cR
	e8 = jn
	bo = cS
	aE = v
J:
	u1 = m.G1
	if u1 == 0 {
		goto dy
	}
	cX = cW
	cY = e8
dz:
	u6 = m.G1
	if u6 == 0 {
		goto dA
	}
	bp = cX
	aU = cY
	cZ = bo
dB:
	u8 = m.G1
	if base.B2i32(u8 == 0)|base.B2i32(g == 12) != 0 {
		goto dC
	}
	c0 = cZ
dD:
	vb = m.G1
	if vb == 0 {
		goto dE
	}
	c1 = bp
	fd = aU
	bq = c0
	aV = aE
dF:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(g == 13) != 0 {
		goto dG
	}
	aF = fd
dH:
	vi = m.G1
	if vi == 0 {
		goto dI
	}
dJ:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(g == 14) != 0 {
		goto dK
	}
	c2 = c1
dL:
	vP = m.G1
	if vP == 0 {
		goto dM
	}
	c3 = c2
	c4 = aF
	fg = bq
dN:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(g == 15) != 0 {
		goto dO
	}
	K = c3
dP:
	wu = m.G1
	if wu == 0 {
		goto dQ
	}
	L = c4
	bt = fg
	aa = aV
dR:
	wz = m.G1
	if wz == 0 {
		goto dS
	}
	fs = u
	c6 = bt
dT:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(g == 16) != 0 {
		goto dU
	}
	fA = fs
dV:
	xc = m.G1
	if xc == 0 {
		bA = fA
		bB = c6
		goto K
	}
	aX = fA
	fB = c6
L:
	xd = m.G1
	if xd != 0 {
		goto dW
	}
	aY = base.B2i32(aX == 0)
dX:
	xe = m.G1
	if xe == 0 {
		goto dY
	}
	c9 = aX
dZ:
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(g == 17) != 0 {
		goto d0
	}
	fJ = c9
d1:
	xR = m.G1
	if xR == 0 {
		bA = fJ
		bB = aY
		goto K
	}
	kn = fJ
d2:
	xS = m.G1
	if xS == 0 {
		goto d3
	}
	dc = kn
d4:
	xT = m.G1
	if base.B2i32(xT == 0)|base.B2i32(g == 18) != 0 {
		goto d5
	}
	kz = dc
d6:
	bA = kz
	bB = aY
K:
	yv = m.G1
	if base.B2i32(yv == 0)|base.B2i32(g == 19) != 0 {
		goto d7
	}
d8:
	zk = m.G1
	if zk == 0 {
		goto d9
	}
	kK = bA
	bI = K
	ac = L
	bJ = bB
	a1 = aa
ea:
	zs = m.G1
	if zs == 0 {
		goto eb
	}
	dl = kK
ec:
	zu = m.G1
	if base.B2i32(zu == 0)|base.B2i32(g == 20) != 0 {
		goto ed
	}
	bL = dl
ee:
	z4 = m.G1
	if z4 == 0 {
		goto ef
	}
	k4 = bL
	k5 = ac
eg:
	bN = k4
	ad = bI
	ae = k5
	aI = bJ
	aJ = a1
e:
	Af = m.G1
	if Af == 0 {
		goto eh
	}
	gj = bN
	bO = f
ei:
	Ah = m.G1
	if Ah == 0 {
		goto ej
	}
	gl = gj
	gm = ad
	gn = ae
	ds = d
	dt = bO
ek:
	Al = m.G1
	if base.B2i32(Al == 0)|base.B2i32(g == 21) != 0 {
		goto el
	}
em:
	gp = gl
	gq = gm
	gr = gn
	gs = ds
	gt = dt
M:
	An = m.G1
	if An == 0 {
		goto en
	}
	bP = gp
	du = gq
	dv = gr
	a2 = gs
	dw = aI
	dx = gt
	dy = aJ
N:
	Ao = m.G1
	if Ao == 0 {
		goto eo
	}
ep:
	Aq = m.G1
	if base.B2i32(Aq == 0)|base.B2i32(g == 22) != 0 {
		goto eq
	}
er:
	AV = m.G1
	if AV == 0 {
		goto es
	}
	gw = bP
	gx = du
	gy = dv
	a3 = a2
	gz = dw
	gA = dx
	gB = dy
O:
	AW = m.G1
	if AW == 0 {
		goto et
	}
eu:
	A0 = m.G1
	if base.B2i32(A0 == 0)|base.B2i32(g == 23) != 0 {
		goto ev
	}
ew:
	Bv = m.G1
	if Bv == 0 {
		goto ex
	}
P:
	lo = 1
	BF = m.G1
	if BF == lo {
		gG = aN
		gH = bb
		gI = ch
		gJ = ci
		gK = bc
		gL = lo
		goto k
	}
	goto aD
cs:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 32
	ph = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ph)))
	pi = *(*int32)(unsafe.Add(a, uint32(X)))
	pj = *(*int32)(unsafe.Add(a, uint32(X)+12))
	pk = *(*int32)(unsafe.Add(a, uint32(X)+16))
	pl = *(*int32)(unsafe.Add(a, uint32(X)+20))
	pm = *(*int32)(unsafe.Add(a, uint32(X)+24))
	pn = *(*int32)(unsafe.Add(a, uint32(X)+28))
	po = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ej = pp
	hK = pk
	ek = pl
	e = pj
	d = pi
	ck = pm
	f = po
	bd = pn
	goto ct
a:
	Bw = m.G2
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = p
	By = m.G2
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(By))) = BA + 4
	BB = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(BB)))
	*(*int32)(unsafe.Add(a, uint32(af))) = k
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = o
	BC = m.G2
	BD = m.G2
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	*(*int32)(unsafe.Add(a, uint32(BC))) = BE + 32
	goto P
cu:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	g = pw
	goto cv
cw:
	py = m.G0
	cl = py - 112
	m.G0 = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+64)) = ej
	cm = cl + 60
	c = cl
	goto cx
cy:
	aO = 0
	pA = m.G1
	if pA == 2 {
		goto ey
	}
	aP = cm
	hM = aO
	hN = aO
	hO = aO
	hP = aO
ez:
	pK = m.G1
	if pK == 2 {
		goto eA
	}
	hQ = aO
eB:
	pR = m.G1
	if pR == 0 {
		goto eC
	}
	em = hM
	en = hN
	bf = hO
	eo = hP
	hT = aO
eD:
	pV = m.G1
	if pV == 0 {
		goto eE
	}
	cp = em
	cq = en
eF:
	pY = m.G1
	if cq != 0 {
		goto eG
	}
	hW = 1
eH:
	if hW != 0 {
		goto eI
	}
eJ:
	p3 = m.G1
	if p3 == 0 {
		goto eK
	}
	h0 = bf
eL:
	bg = h0
f:
	p7 = m.G1
	if p7 == 0 {
		goto eM
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	qh = m.G1
	if qh == 1 {
		h = cm
		i = ek
		j = e
		k = d
		l = ck
		n = f
		o = bd
		p = 0
		goto a
	}
	bi = h1
	goto cz
ey:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 20
	pE = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(pE)))
	pF = *(*int32)(unsafe.Add(a, uint32(be)))
	pG = *(*int32)(unsafe.Add(a, uint32(be)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(be)+12))
	pI = *(*int32)(unsafe.Add(a, uint32(be)+16))
	pJ = *(*int32)(unsafe.Add(a, uint32(be)+8))
	aP = pF
	hM = pG
	hN = pJ
	hO = pH
	hP = pI
	goto ez
eN:
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = 0
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc + 4
	qd = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aP
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = eo
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 20
	h1 = 0
	goto Q
eA:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	hQ = pQ
	goto eB
eC:
	pS = m.G0
	el = pS - 16
	m.G0 = el
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = cn
	pT = *(*int32)(unsafe.Add(a, uint32(cn)))
	pU = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	hR = pT + pU<<2
	hS = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	em = hS
	en = hR
	bf = 0
	eo = el
	hT = base.B2i32(uint32(hR) <= uint32(hS))
	goto eD
eE:
	if hT == 0 {
		goto eO
	}
eP:
	if aP == 0 {
		bg = bf
		goto f
	}
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = hV
	bg = hV
	goto f
eQ:
	cp = co
	cq = base.B2i32(aP == 0)
	goto eF
eO:
	co = em
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = *(*int32)(unsafe.Add(a, uint32(co+16)))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(pW))))
	if pX&128 == 0 {
		goto eQ
	}
	hU = co + 28
	if uint32(hU) < uint32(en) {
		co = hU
		goto eR
	}
	goto eP
eG:
	hW = pY
	goto eH
eI:
	pZ = m.G1
	hX = 0
	if base.B2i32(pZ == hX)|base.B2i32(hQ == hX) != 0 {
		goto eS
	}
	hY = cq
eT:
	p2 = m.G1
	if p2 == 0 {
		goto eU
	}
eV:
	goto eJ
eS:
	m.StepsLeft = b - 1
	p0 = Fn8935(m, cp)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		goto eN
	}
	hY = p0
	goto eT
eU:
	*(*int32)(unsafe.Add(a, uint32(aP))) = hY
	goto eV
eK:
	p4 = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	m.StepsLeft = b - 1
	ep = Fn5558(m, p4)
	a = m.M
	b = m.StepsLeft
	if ep == 2 {
		bg = bf
		goto f
	}
	hZ = ep + 16
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+1)))
	if p5&32 == 0 {
		bg = hZ
		goto f
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = p6
	goto eL
eM:
	m.G0 = eo + 16
	h1 = bg
	goto Q
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bi
	eq = base.B2i32(bi == 0)
	goto cB
cC:
	if eq == 0 {
		goto eW
	}
	qm = base.B2i32(e == 10)
	if e == 10 {
		u = 0
		cW = qm
		e8 = e
		bo = ck
		aE = bd
		goto J
	}
R:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cr
	h3 = 12
	qn = *(*int32)(unsafe.Add(a, uint32(d+h3)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = qn
	h4 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	er = *(*int32)(unsafe.Add(a, uint32(h4+16)))
	h5 = *(*int32)(unsafe.Add(a, uint32(er+44)))
	qo = *(*int32)(unsafe.Add(a, uint32(h4+h3)))
	h6 = base.B2i32(h5 != qo)
	if h6 == cr {
		goto eX
	}
	es = cr
eY:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = es
	et = es
	aQ = h6
	O = er
	v = h5
	goto cD
eW:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	qk = base.B2i32(e != 10)
	if e != 10 {
		goto R
	}
	ql = base.B2i32(h2 != 2)
	if h2 != 2 {
		goto R
	}
	u = bi
	cW = ql
	e8 = e
	bo = qk
	aE = bd
	goto J
eX:
	qp = *(*int32)(unsafe.Add(a, uint32(er+48)))
	es = qp
	goto eY
cE:
	m.StepsLeft = b - 1
	qr = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	h7 = 1
	qs = m.G1
	if qs == h7 {
		h = et
		i = aQ
		j = e
		k = d
		l = O
		n = f
		o = v
		p = h7
		goto a
	}
	aR = qr
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aR
	goto cH
cI:
	qv = m.G1
	if qv == 2 {
		goto eZ
	}
	r = aR
	h9 = 0
e0:
	qC = m.G0
	qD = m.G1
	if qD != 0 {
		goto e1
	}
	eu = qC
e2:
	qE = m.G1
	qF = m.G1
	if qF == 2 {
		goto e3
	}
	ia = 0
e4:
	if base.B2i32(qE == 0)|base.B2i32(ia == 0) != 0 {
		goto e5
	}
	ic = r
e6:
	qP = m.G1
	if qP == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	qZ = m.G1
	if qZ == 1 {
		h = aR
		i = aQ
		j = e
		k = d
		l = O
		n = f
		o = v
		p = 2
		goto a
	}
	ew = ie
	goto cJ
e8:
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = 0
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 4
	qV = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(id))) = r
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = eu
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 8
	ie = 0
	goto S
eZ:
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy - 8
	qz = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(qz)))
	qA = *(*int32)(unsafe.Add(a, uint32(h8)))
	qB = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	r = qA
	h9 = qB
	goto e0
e1:
	eu = h9
	goto e2
e3:
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI - 4
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	ia = qL
	goto e4
e5:
	qM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	switch qM {
	case 0:
		goto e9
	case 1:
		goto fa
	default:
	case 3:
		goto fb
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	qO = m.G1
	if qO == 1 {
		goto e8
	}
	ic = ev
	goto e6
e9:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[36]))) = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = r
	*(*int32)(unsafe.Add(a, uint32(r+4))) = r + 24584
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 8
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[38]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[39])) = r
	m.StepsLeft = b - 1
	Fn9765(m, r)
	a = m.M
	b = m.StepsLeft
	ev = -1
	goto p
fb:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35]))) = 2
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	qN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	ev = qN
	goto p
fa:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35]))) = 2
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = ib
	ev = ib
	goto p
e7:
	m.G0 = eu
	ie = ic
	goto S
cK:
	cs = ew
	goto cL
cM:
	if cs != 0 {
		ix = cs
		goto cR
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ct = q2
	goto cN
cO:
	bj = 0
	q4 = m.G1
	if q4 == 2 {
		goto fc
	}
	cv = ct
	ig = bj
	ih = bj
	ii = bj
fd:
	rd = m.G1
	if rd == 2 {
		goto fe
	}
	ij = bj
ff:
	rk = m.G1
	rl = m.G1
	if rl != 0 {
		goto fg
	}
	ik = 12
	il = *(*int32)(unsafe.Add(a, uint32(cv+ik)))
	im = 16
	in = il + im
	rm = *(*int32)(unsafe.Add(a, uint32(in)))
	io = 0
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	ip = *(*int32)(unsafe.Add(a, uint32(cv+28)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip+im)))
	rn = *(*int32)(unsafe.Add(a, uint32(iq+44)))
	ro = *(*int32)(unsafe.Add(a, uint32(ip+ik)))
	if rn == ro {
		goto fh
	}
	ex = io
fi:
	ir = *(*int32)(unsafe.Add(a, uint32(il+20)))
	ey = rm
	ez = ir
	eA = ex
	is = base.B2i32(ex == ir)
fj:
	if is != 0 {
		goto fk
	}
	it = 1
fl:
	eB = 0
	rq = m.G1
	if base.B2i32(rq == eB)|base.B2i32(ij == eB) != 0 {
		goto fm
	}
	iu = eB
fn:
	if iu != 0 {
		goto fo
	}
fp:
	rs = m.G1
	if rs == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	rC = m.G1
	if rC == 1 {
		h = ct
		i = aQ
		j = e
		k = d
		l = O
		n = f
		o = v
		p = 3
		goto a
	}
	iw = iv
	goto cP
fc:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 16
	q8 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	ra = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = q9
	ig = rc
	ih = ra
	ii = rb
	goto fd
fr:
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = 0
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx + 4
	ry = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ey
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + 16
	iv = 0
	goto T
fe:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	ij = rj
	goto ff
fg:
	ey = ig
	ez = ih
	eA = ii
	is = bj
	goto fj
fh:
	rp = *(*int32)(unsafe.Add(a, uint32(iq+48)))
	ex = rp
	goto fi
fk:
	it = rk
	goto fl
fm:
	iu = it
	goto fn
fo:
	m.StepsLeft = b - 1
	Fn8982(m, ez, eA)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		goto fr
	}
	goto fp
fq:
	iv = ey
	goto T
cQ:
	rE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cR = aQ
	e3 = e
	cS = O
	cT = rE
	goto I
cS:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 68
	iy = 1
	iz = d + 84
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	iB = iA & iy
	if iB != 0 {
		goto fs
	}
	rG = iA | 1
	*(*uint8)(unsafe.Add(a, uint32(iz))) = uint8(rG)
	cx = 0
ft:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cx
	if iB != 0 {
		cR = cx
		e3 = e
		cS = O
		cT = d
		goto I
	}
	rH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cy = rH
	eC = cx
	goto cT
fs:
	cx = iy
	goto ft
cU:
	m.StepsLeft = b - 1
	rJ = Fn3920(m, cy)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		h = cy
		i = eC
		j = e
		k = d
		l = O
		n = f
		o = v
		p = 4
		goto a
	}
	P = rJ
	goto cV
cW:
	eD = eC
	goto cX
cY:
	if eD == 0 {
		goto fu
	}
fv:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cz = iC
	cA = base.B2i32(iC == 0)
	goto cZ
fu:
	rN = base.B2i32(P == 2)
	if P == 2 {
		iH = rN
		eI = O
		goto c9
	}
	goto fv
c0:
	if cA != 0 {
		eE = cA
		goto U
	}
	cB = cz & 3
	if cB != 0 {
		eE = cB
		goto U
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+1)))
	rP = base.B2i32(iD&8 == 0)
	if iD&8 == 0 {
		iE = rP
		eH = cB
		goto c6
	}
	eE = cB
U:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cC = rQ
	eF = eE
	goto c1
c2:
	m.StepsLeft = b - 1
	rS = Fn5958(m, cC)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		h = P
		i = cC
		j = e
		k = d
		l = eF
		n = f
		o = v
		p = 5
		goto a
	}
	eG = rS
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eG
	goto c5
c7:
	iF = base.B2i32(e == 10)
	if e == 10 {
		Q = iF
		Z = e
		R = eH
		goto d
	}
	iG = iF
	goto c8
da:
	if e == 0 {
		goto V
	}
	if e&3 != 0 {
		goto V
	}
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	rX = base.B2i32(iI&31 == 26)
	if iI&31 == 26 {
		Q = rX
		Z = e
		R = eI
		goto d
	}
V:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rY = base.B2i32(e == 2)
	if e == 2 {
		Q = bk
		Z = e
		R = rY
		goto d
	}
	rZ = base.B2i32(bk == e)
	if bk == e {
		Q = bk
		Z = e
		R = rZ
		goto d
	}
	r0 = *(*int32)(unsafe.Add(a, _consts[33]))
	cD = bk
	aD = r0
	goto db
dc:
	r2 = m.G1
	if r2 == 2 {
		goto fw
	}
	cE = cD
	eK = aD
	cF = e
fx:
	sa = m.G1
	if sa == 2 {
		goto fy
	}
	eL = 0
fz:
	sh = m.G1
	iJ = 0
	if base.B2i32(sh == iJ)|base.B2i32(eL == iJ) != 0 {
		goto fA
	}
fB:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(eL == 1) != 0 {
		goto fC
	}
fD:
	sm = m.G1
	if sm == 0 {
		goto fE
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	sw = m.G1
	if sw == 1 {
		h = P
		i = cD
		j = e
		k = d
		l = aD
		n = f
		o = v
		p = 6
		goto a
	}
	iN = iM
	goto dd
fw:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 12
	r6 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(r6)))
	r7 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	r8 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	cE = r7
	eK = r8
	cF = r9
	goto fx
X:
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(so))) = iL
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 4
	ss = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = cE
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = cF
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 12
	iM = 0
	goto W
fy:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 4
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	eL = sg
	goto fz
fA:
	m.StepsLeft = b - 1
	Fn8389(m, cE)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		iL = 0
		goto X
	}
	goto fB
fC:
	m.StepsLeft = b - 1
	sk = Fn8392(m, cE, eK, cF)
	a = m.M
	b = m.StepsLeft
	iK = 1
	sl = m.G1
	if sl == iK {
		iL = iK
		goto X
	}
	goto fD
fE:
	iM = cF
	goto W
de:
	sy = *(*int32)(unsafe.Add(a, _consts[33]))
	cG = sy
	goto df
dg:
	eN = 0
	sA = m.G1
	if sA == 2 {
		goto fF
	}
	Y = e
	eP = cG
	iO = eN
fG:
	sI = m.G1
	if sI == 2 {
		goto fH
	}
	eQ = eN
fI:
	sP = m.G1
	if sP == 0 {
		goto fJ
	}
	eR = eN
	aS = iO
fK:
	sQ = m.G1
	sR = m.G1
	if sR != 0 {
		goto fL
	}
	if eR != 0 {
		cH = aS
		goto q
	}
	if Y&3 != 0 {
		cH = aS
		goto q
	}
	sS = *(*int32)(unsafe.Add(a, uint32(Y)))
	iQ = base.B2i32(sS&30 != 2)
fM:
	if iQ != 0 {
		goto fN
	}
	iR = 1
fO:
	if iR != 0 {
		goto fP
	}
	eT = Y
fQ:
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(eQ == 1) != 0 {
		goto fR
	}
	iU = aS
fS:
	cH = iU
q:
	s0 = m.G1
	if s0 == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ta = m.G1
	if ta == 1 {
		h = P
		i = cG
		j = e
		k = d
		l = aD
		n = f
		o = v
		p = 7
		goto a
	}
	cI = iX
	goto dh
fF:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 12
	sE = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(sE)))
	sF = *(*int32)(unsafe.Add(a, uint32(eO)))
	sG = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	sH = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	Y = sF
	eP = sG
	iO = sH
	goto fG
Z:
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = iW
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 4
	s6 = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = iV
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(eU)+8)) = aS
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 12
	iX = 0
	goto Y
fH:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 4
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	eQ = sO
	goto fI
fJ:
	iP = 0
	eR = base.B2i32(Y == iP)
	aS = iP
	goto fK
fL:
	iQ = eR
	goto fM
fN:
	iR = sQ
	goto fO
fP:
	sT = m.G1
	iS = 0
	if base.B2i32(sT == iS)|base.B2i32(eQ == iS) != 0 {
		goto fU
	}
	eS = Y
fV:
	sW = m.G1
	if sW|eS == 0 {
		cH = aS
		goto q
	}
	eT = eS
	goto fQ
fU:
	m.StepsLeft = b - 1
	sU = Fn8369(m, Y)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		iV = Y
		iW = 0
		goto Z
	}
	eS = sU
	goto fV
fR:
	m.StepsLeft = b - 1
	sY = Fn8399(m, eT, eP)
	a = m.M
	b = m.StepsLeft
	iT = 1
	sZ = m.G1
	if sZ == iT {
		iV = eT
		iW = iT
		goto Z
	}
	iU = sY
	goto fS
fT:
	iX = cH
	goto Y
di:
	if cI != 0 {
		Q = cI
		Z = e
		R = aD
		goto d
	}
	tc = *(*int32)(unsafe.Add(a, _consts[33]))
	cJ = tc
	goto dj
dk:
	iY = 2
	te = m.G1
	if te == iY {
		goto fW
	}
	cK = e
	eW = cJ
	cL = iY
fX:
	tm = m.G1
	if tm == 2 {
		goto fY
	}
	eX = 0
fZ:
	tt = m.G1
	iZ = 0
	if base.B2i32(tt == iZ)|base.B2i32(eX == iZ) != 0 {
		goto f0
	}
f1:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(eX == 1) != 0 {
		goto f2
	}
f3:
	ty = m.G1
	if ty == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	tI = m.G1
	if tI == 1 {
		h = P
		i = cJ
		j = e
		k = d
		l = aD
		n = f
		o = v
		p = 8
		goto a
	}
	i3 = i2
	goto dl
fW:
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th - 12
	ti = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(ti)))
	tj = *(*int32)(unsafe.Add(a, uint32(eV)))
	tk = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	tl = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	cK = tj
	eW = tk
	cL = tl
	goto fX
ab:
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = i1
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD + 4
	tE = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = cK
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(eY)+8)) = cL
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH + 12
	i2 = 0
	goto aa
fY:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 4
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	eX = ts
	goto fZ
f0:
	m.StepsLeft = b - 1
	Fn8389(m, cK)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		i1 = 0
		goto ab
	}
	goto f1
f2:
	m.StepsLeft = b - 1
	tw = Fn8392(m, cK, eW, cL)
	a = m.M
	b = m.StepsLeft
	i0 = 1
	tx = m.G1
	if tx == i0 {
		i1 = i0
		goto ab
	}
	goto f3
f4:
	i2 = cL
	goto aa
dm:
	bl = P
	goto dn
do:
	i4 = tJ
	goto dp
dq:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(g == 9) != 0 {
		goto f5
	}
	aT = bl
f6:
	uf = m.G1
	if uf == 0 {
		goto f7
	}
	cN = Z
f8:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(g == 10) != 0 {
		goto f9
	}
	jd = cN
ga:
	uN = m.G1
	if uN == 0 {
		goto gb
	}
	cQ = jd
gc:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(g == 11) != 0 {
		goto gd
	}
ge:
	je = aT
	jf = cQ
	goto dr
f5:
	tM = m.G1
	if tM == 2 {
		goto gf
	}
	cM = d
gg:
	tT = m.G1
	tU = m.G1
	if tU == 2 {
		goto gh
	}
	i5 = 0
gi:
	if base.B2i32(tT == 0)|base.B2i32(i5 == 0) != 0 {
		goto gj
	}
	i6 = cM
gk:
	t3 = m.G1
	if t3 == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ue = m.G1
	if ue == 1 {
		h = bl
		i = Q
		j = Z
		k = d
		l = R
		n = f
		o = v
		p = 9
		goto a
	}
	aT = i8
	goto f6
gf:
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP - 4
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	cM = tS
	goto gg
gm:
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = bm
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	i7 = 4
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 + i7
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = cM
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud + i7
	i8 = 0
	goto ac
gh:
	tV = m.G2
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = tX - 4
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	i5 = t0
	goto gi
gj:
	bm = 0
	m.StepsLeft = b - 1
	t1 = Fn8942(m, cM, bm, -1, bm, bm, bm)
	a = m.M
	b = m.StepsLeft
	t2 = m.G1
	if t2 == 1 {
		goto gm
	}
	i6 = t1
	goto gk
gl:
	i8 = i6
	goto ac
f7:
	ug = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cN = ug
	goto f8
f9:
	ui = m.G1
	if ui == 2 {
		goto gn
	}
	cO = cN
	e0 = 3553
	cP = aT
gp:
	uq = m.G1
	if uq == 2 {
		goto gq
	}
	e1 = 0
gr:
	ux = m.G1
	i9 = 0
	if base.B2i32(ux == i9)|base.B2i32(e1 == i9) != 0 {
		goto gs
	}
gt:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(e1 == 1) != 0 {
		goto gu
	}
gv:
	uC = m.G1
	if uC == 0 {
		goto gw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	uM = m.G1
	if uM == 1 {
		h = aT
		i = Q
		j = cN
		k = d
		l = R
		n = f
		o = v
		p = 10
		goto a
	}
	jd = jc
	goto ga
gn:
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul - 12
	um = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(um)))
	un = *(*int32)(unsafe.Add(a, uint32(eZ)))
	uo = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	up = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	cO = un
	e0 = uo
	cP = up
	goto gp
ae:
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = jb
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH + 4
	uI = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = cO
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = cP
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 12
	jc = 0
	goto ad
gq:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 4
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	e1 = uw
	goto gr
gs:
	m.StepsLeft = b - 1
	Fn8389(m, cO)
	a = m.M
	b = m.StepsLeft
	uy = m.G1
	if uy == 1 {
		jb = 0
		goto ae
	}
	goto gt
gu:
	m.StepsLeft = b - 1
	uA = Fn8392(m, cO, e0, cP)
	a = m.M
	b = m.StepsLeft
	ja = 1
	uB = m.G1
	if uB == ja {
		jb = ja
		goto ae
	}
	goto gv
gw:
	jc = cP
	goto ad
gb:
	uO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cQ = uO
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn4033(m, cQ, aT)
	a = m.M
	b = m.StepsLeft
	uQ = m.G1
	if uQ == 1 {
		h = aT
		i = Q
		j = cQ
		k = d
		l = R
		n = f
		o = v
		p = 11
		goto a
	}
	goto ge
ds:
	ji = je
	goto dv
dt:
	uS = jh & 254
	*(*uint8)(unsafe.Add(a, uint32(jg))) = uint8(uS)
	goto du
dw:
	uU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(cT+12))) = uU
	cU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	uV = m.G0
	e4 = uV - 16
	m.G0 = e4
	if cU == 0 {
		goto r
	}
	uW = *(*int32)(unsafe.Add(a, _consts[40]))
	if uW != 0 {
		goto gx
	}
	m.StepsLeft = b - 1
	Fn9752(m, cU)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = e4 + 16
	jl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if e7 != 0 {
		gw = jl
		gx = cR
		gy = e7
		a3 = d
		gz = cS
		gA = f
		gB = v
		goto O
	}
	jm = jl
	jn = e7
	goto dx
gx:
	jj = *(*int32)(unsafe.Add(a, _consts[28]))
	if jj == 0 {
		goto gy
	}
	bn = jj
gz:
	if bn == 0 {
		cV = bn
		goto g
	}
	uY = *(*int32)(unsafe.Add(a, _consts[41]))
	if uY != 0 {
		cV = bn
		goto g
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(bn+328)))
	m.StepsLeft = b - 1
	Fn4431(m, uZ, cU)
	a = m.M
	b = m.StepsLeft
	goto r
g:
	m.StepsLeft = b - 1
	u0 = Fn4342(m, cV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, u0, cU)
	a = m.M
	b = m.StepsLeft
	goto r
gy:
	e5 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = e5
	e6 = 0
	if e5 == e6 {
		cV = e6
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(e5+28)))
	if jk == 0 {
		cV = e6
		goto g
	}
	uX = *(*int32)(unsafe.Add(a, uint32(jk+12)))
	bn = uX
	goto gz
dy:
	u2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if u2 != 2 {
		goto gA
	}
	jp = cW
gB:
	u3 = m.G0
	jq = *(*int32)(unsafe.Add(a, _consts[28]))
	if jq != 0 {
		e9 = jq
		goto af
	}
	jr = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(u3-16)+12)) = jr
	js = 0
	jt = *(*int32)(unsafe.Add(a, uint32(jr+28)))
	if jt == js {
		e9 = js
		goto af
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(jt+12)))
	e9 = u4
af:
	u5 = *(*int32)(unsafe.Add(a, uint32(e9+316)))
	cX = jp
	cY = base.B2i32(u5&-3 == 0)
	goto dz
gA:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d+76))) = jo
	jp = jo
	goto gB
dA:
	if cY != 0 {
		bN = u
		ad = cX
		ae = cY
		aI = bo
		aJ = aE
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if fa == 2 {
		bN = u
		ad = cX
		ae = fa
		aI = bo
		aJ = aE
		goto e
	}
	u7 = *(*int32)(unsafe.Add(a, _consts[42]))
	bp = 0
	aU = fa
	cZ = u7
	goto dB
dC:
	m.StepsLeft = b - 1
	u9 = Fn5966(m, aU, cZ)
	a = m.M
	b = m.StepsLeft
	va = m.G1
	if va == 1 {
		h = u
		i = bp
		j = aU
		k = d
		l = cZ
		n = f
		o = aE
		p = 12
		goto a
	}
	c0 = u9
	goto dD
dE:
	if c0 != 0 {
		bN = u
		ad = bp
		ae = aU
		aI = c0
		aJ = aE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 10
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ju
	jv = 12
	jw = *(*int32)(unsafe.Add(a, uint32(d+jv)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(d+28)))
	fb = *(*int32)(unsafe.Add(a, uint32(jx+16)))
	vc = *(*int32)(unsafe.Add(a, uint32(fb+44)))
	vd = *(*int32)(unsafe.Add(a, uint32(jx+jv)))
	jy = base.B2i32(vc != vd)
	if jy == ju {
		goto gC
	}
	fc = bp
	jA = jy
gD:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fc
	c1 = fc
	fd = jA
	bq = fb
	aV = jw
	goto dF
gC:
	jz = fb + 48
	ve = *(*int32)(unsafe.Add(a, uint32(jz)))
	fc = ve
	jA = jz
	goto gD
dG:
	m.StepsLeft = b - 1
	vg = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	vh = m.G1
	if vh == 1 {
		h = u
		i = c1
		j = fd
		k = d
		l = bq
		n = f
		o = aV
		p = 13
		goto a
	}
	aF = vg
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[35]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aF
	goto dJ
dK:
	vk = m.G1
	if vk == 2 {
		goto gE
	}
	s = aF
	jC = 0
gF:
	vr = m.G0
	vs = m.G1
	if vs != 0 {
		goto gG
	}
	fe = vr
gH:
	vt = m.G1
	vu = m.G1
	if vu == 2 {
		goto gI
	}
	jD = 0
gJ:
	if base.B2i32(vt == 0)|base.B2i32(jD == 0) != 0 {
		goto gK
	}
	jF = s
gL:
	vE = m.G1
	if vE == 0 {
		goto gM
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	vO = m.G1
	if vO == 1 {
		h = u
		i = c1
		j = aF
		k = d
		l = bq
		n = f
		o = aV
		p = 14
		goto a
	}
	c2 = jH
	goto dL
gN:
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = 0
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ + 4
	vK = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = s
	*(*int32)(unsafe.Add(a, uint32(jG)+4)) = fe
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN + 8
	jH = 0
	goto ag
gE:
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn - 8
	vo = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(vo)))
	vp = *(*int32)(unsafe.Add(a, uint32(jB)))
	vq = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	s = vp
	jC = vq
	goto gF
gG:
	fe = jC
	goto gH
gI:
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx - 4
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	jD = vA
	goto gJ
gK:
	vB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	switch vB {
	case 0:
		goto gO
	case 1:
		goto gP
	default:
	case 3:
		goto gQ
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	vD = m.G1
	if vD == 1 {
		goto gN
	}
	jF = ff
	goto gL
gO:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36]))) = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = s
	*(*int32)(unsafe.Add(a, uint32(s+4))) = s + 24584
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 8
	*(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[38]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[39])) = s
	m.StepsLeft = b - 1
	Fn9765(m, s)
	a = m.M
	b = m.StepsLeft
	ff = -1
	goto s
gQ:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35]))) = 2
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	vC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	ff = vC
	goto s
gP:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35]))) = 2
	jE = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = jE
	ff = jE
	goto s
gM:
	m.G0 = fe
	jH = jF
	goto ag
dM:
	if c2 != 0 {
		kK = u
		bI = c2
		ac = aF
		bJ = bq
		a1 = aV
		goto ea
	}
	jI = d + 76
	*(*int32)(unsafe.Add(a, uint32(jI))) = 2
	jJ = c + 68
	*(*int32)(unsafe.Add(a, uint32(d+12))) = jJ
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	c3 = vQ
	c4 = jI
	fg = jJ
	goto dN
dO:
	fh = 0
	vS = m.G1
	if vS == 2 {
		goto gR
	}
	S = c3
	jK = fh
	fj = fh
gS:
	v0 = m.G1
	if v0 == 2 {
		goto gT
	}
	fk = fh
gU:
	v7 = m.G1
	if v7 == 0 {
		goto gV
	}
	fm = jK
gW:
	wa = m.G1
	jN = 0
	if base.B2i32(wa == jN)|base.B2i32(fk == jN) != 0 {
		goto gX
	}
	aG = fm
gY:
	wd = m.G1
	if wd != 0 {
		goto gZ
	}
	fo = base.B2i32(aG == 0)
g0:
	we = m.G1
	if we == 0 {
		goto g1
	}
g2:
	wg = m.G1
	if base.B2i32(wg == 0)|base.B2i32(fk == 1) != 0 {
		goto g3
	}
	jP = aG
g4:
	jQ = jP
g5:
	wj = m.G1
	if wj == 0 {
		goto g6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	wt = m.G1
	if wt == 1 {
		h = u
		i = c3
		j = c4
		k = d
		l = fg
		n = f
		o = aV
		p = 15
		goto a
	}
	K = fq
	goto dP
gR:
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV - 12
	vW = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(vW)))
	vX = *(*int32)(unsafe.Add(a, uint32(fi)))
	vY = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	vZ = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	S = vX
	jK = vZ
	fj = vY
	goto gS
ah:
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = jT
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo + 4
	wp = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = S
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = jR
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = jS
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + 12
	fq = 0
	goto t
gT:
	v1 = m.G2
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(v1))) = v3 - 4
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	fk = v6
	goto gU
gV:
	v8 = base.B2i32(S == 0)
	if S == 0 {
		fl = v8
		goto u
	}
	jL = S & 3
	if jL != 0 {
		fl = jL
		goto u
	}
	jM = *(*int32)(unsafe.Add(a, uint32(S)))
	v9 = base.B2i32(jM&31 != 5)
	if jM&31 != 5 {
		fl = v9
		goto u
	}
	fq = S
	goto t
u:
	fm = fl
	goto gW
gX:
	fn = 0
	m.StepsLeft = b - 1
	wb = Fn8516(m, S, 3473, fn, fn)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		jR = fm
		jS = fj
		jT = fn
		goto ah
	}
	aG = wb
	goto gY
gZ:
	fo = fj
	goto g0
g1:
	if fo != 0 {
		goto ai
	}
	if aG&3 != 0 {
		goto ai
	}
	wf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if wf&31 == 5 {
		jQ = aG
		goto g5
	}
ai:
	goto g2
g3:
	m.StepsLeft = b - 1
	wh = Fn5963(m, S)
	a = m.M
	b = m.StepsLeft
	jO = 1
	wi = m.G1
	if wi == jO {
		jR = aG
		jS = fo
		jT = jO
		goto ah
	}
	jP = wh
	goto g4
g6:
	fq = jQ
	goto t
dQ:
	wv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c4))) = wv
	ww = *(*int32)(unsafe.Add(a, uint32(c)+60))
	jU = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if br == jU {
		goto aj
	}
	if br&3 != 0 {
		goto aj
	}
	bs = br + 4
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if c5 == 0 {
		goto g7
	}
	wx = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	if wx&8220 != 0 {
		goto g8
	}
	jX = c5
g9:
	jY = jX
ha:
	L = jY
	bt = ww
	aa = base.B2i32(u == jU)
	goto dR
aj:
	switch br {
	case 0:
		bs = 18728596
		goto h
	default:
	case 2:
		goto hb
	case 6:
		goto hc
	}
	if br&1 != 0 {
		goto hd
	}
	jV = 18730076
he:
	bs = jV
	goto h
hc:
	bs = 18728592
	goto h
hb:
	bs = 18728588
	goto h
hd:
	jV = 18728524
	goto he
g7:
	jY = 0
	goto ha
g8:
	jW = c5
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(jW+20)))
	wy = int32(*(*uint16)(unsafe.Add(a, uint32(fr))))
	if wy&8220 != 0 {
		jW = fr
		goto hf
	}
	jX = fr
	goto g9
dS:
	if aa != 0 {
		aX = u
		fB = bt
		goto L
	}
	jZ = base.B2i32(bt == 0)
	if bt == 0 {
		aX = u
		fB = jZ
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	fs = j0
	c6 = jZ
	goto dT
dU:
	c7 = 0
	wB = m.G1
	if wB == 2 {
		goto hg
	}
	ft = 17009646
	c8 = c
	j1 = c7
	fu = c7
	j2 = c7
hh:
	wL = m.G1
	if wL == 2 {
		goto hi
	}
	fv = c7
hj:
	wS = m.G1
	if wS == 0 {
		goto hk
	}
	fx = j1
	fy = j2
hl:
	wT = m.G1
	j4 = 0
	if base.B2i32(wT == j4)|base.B2i32(fv == j4) != 0 {
		goto hm
	}
	aW = fx
hn:
	wW = m.G1
	if wW == 0 {
		goto ho
	}
	fz = fu
hp:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(fv == 1) != 0 {
		goto hq
	}
hr:
	w1 = m.G1
	if w1 == 0 {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	xb = m.G1
	if xb == 1 {
		h = fs
		i = K
		j = L
		k = d
		l = c6
		n = f
		o = aa
		p = 16
		goto a
	}
	fA = kb
	goto dV
hg:
	wC = m.G2
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = wE - 20
	wF = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(wF)))
	wG = *(*int32)(unsafe.Add(a, uint32(bu)))
	wH = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	wI = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	wJ = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	wK = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ft = wG
	c8 = wK
	j1 = wH
	fu = wI
	j2 = wJ
	goto hh
al:
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = ka
	w4 = m.G2
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = w6 + 4
	w7 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ft
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = j8
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = j9
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = fy
	w8 = m.G2
	w9 = m.G2
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(w8))) = xa + 20
	kb = 0
	goto ak
hi:
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO - 4
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	fv = wR
	goto hj
hk:
	j3 = m.G0
	fw = j3 - 16
	m.G0 = fw
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = c8
	fx = j3
	fy = fw
	goto hl
hm:
	m.StepsLeft = b - 1
	wU = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	wV = m.G1
	if wV == 1 {
		j8 = fx
		j9 = fu
		ka = 0
		goto al
	}
	aW = wU
	goto hn
ho:
	j5 = aW + 16
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if wX&32 != 0 {
		goto ht
	}
	j6 = j5
hu:
	fz = j6
	goto hp
ht:
	wY = *(*int32)(unsafe.Add(a, uint32(j5)))
	j6 = wY
	goto hu
hq:
	m.StepsLeft = b - 1
	Fn7335(m, aW, fz, ft, c8)
	a = m.M
	b = m.StepsLeft
	j7 = 1
	w0 = m.G1
	if w0 == j7 {
		j8 = aW
		j9 = fz
		ka = j7
		goto al
	}
	goto hr
hs:
	m.G0 = fy + 16
	kb = aW
	goto ak
dW:
	aY = fB
	goto dX
dY:
	if aY != 0 {
		kn = aX
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	c9 = c + 16
	goto dZ
d0:
	da = 0
	xg = m.G1
	if xg == 2 {
		goto hv
	}
	fC = 17009615
	db = c9
	kc = da
	fD = da
	kd = da
hw:
	xq = m.G1
	if xq == 2 {
		goto hx
	}
	fE = da
hy:
	xx = m.G1
	if xx == 0 {
		goto hz
	}
	fG = kc
	fH = kd
hA:
	xy = m.G1
	kf = 0
	if base.B2i32(xy == kf)|base.B2i32(fE == kf) != 0 {
		goto hB
	}
	aZ = fG
hC:
	xB = m.G1
	if xB == 0 {
		goto hD
	}
	fI = fD
hE:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(fE == 1) != 0 {
		goto hF
	}
hG:
	xG = m.G1
	if xG == 0 {
		goto hH
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	xQ = m.G1
	if xQ == 1 {
		h = c9
		i = K
		j = L
		k = d
		l = aY
		n = f
		o = aa
		p = 17
		goto a
	}
	fJ = km
	goto d1
hv:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 20
	xk = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(xk)))
	xl = *(*int32)(unsafe.Add(a, uint32(bw)))
	xm = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	xn = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	xo = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	xp = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	fC = xl
	db = xp
	kc = xm
	fD = xn
	kd = xo
	goto hw
an:
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xI))) = kl
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL + 4
	xM = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = fC
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = kk
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = fH
	xN = m.G2
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = xP + 20
	km = 0
	goto am
hx:
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt - 4
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	fE = xw
	goto hy
hz:
	ke = m.G0
	fF = ke - 16
	m.G0 = fF
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = db
	fG = ke
	fH = fF
	goto hA
hB:
	m.StepsLeft = b - 1
	xz = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	xA = m.G1
	if xA == 1 {
		kj = fG
		kk = fD
		kl = 0
		goto an
	}
	aZ = xz
	goto hC
hD:
	kg = aZ + 16
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	if xC&32 != 0 {
		goto hI
	}
	kh = kg
hJ:
	fI = kh
	goto hE
hI:
	xD = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = xD
	goto hJ
hF:
	m.StepsLeft = b - 1
	Fn7335(m, aZ, fI, fC, db)
	a = m.M
	b = m.StepsLeft
	ki = 1
	xF = m.G1
	if xF == ki {
		kj = aZ
		kk = fI
		kl = ki
		goto an
	}
	goto hG
hH:
	m.G0 = fH + 16
	km = aZ
	goto am
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	dc = c + 32
	goto d4
d5:
	dd = 0
	xU = m.G1
	if xU == 2 {
		goto hK
	}
	fK = 17009680
	de = dc
	ko = dd
	fL = dd
	kp = dd
hL:
	x4 = m.G1
	if x4 == 2 {
		goto hM
	}
	fM = dd
hN:
	yb = m.G1
	if yb == 0 {
		goto hO
	}
	fO = ko
	fP = kp
hP:
	yc = m.G1
	kr = 0
	if base.B2i32(yc == kr)|base.B2i32(fM == kr) != 0 {
		goto hQ
	}
	a0 = fO
hR:
	yf = m.G1
	if yf == 0 {
		goto hS
	}
	fQ = fL
hT:
	yi = m.G1
	if base.B2i32(yi == 0)|base.B2i32(fM == 1) != 0 {
		goto hU
	}
hV:
	yk = m.G1
	if yk == 0 {
		goto hW
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	yu = m.G1
	if yu == 1 {
		h = dc
		i = K
		j = L
		k = d
		l = aY
		n = f
		o = aa
		p = 18
		goto a
	}
	kz = ky
	goto d6
hK:
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX - 20
	xY = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = *(*int32)(unsafe.Add(a, uint32(by)))
	x0 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	x1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	x2 = *(*int32)(unsafe.Add(a, uint32(by)+16))
	x3 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	fK = xZ
	de = x3
	ko = x0
	fL = x1
	kp = x2
	goto hL
ap:
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = kx
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp + 4
	yq = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = fK
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = kv
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = kw
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = fP
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt + 20
	ky = 0
	goto ao
hM:
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 - 4
	x8 = m.G2
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	fM = ya
	goto hN
hO:
	kq = m.G0
	fN = kq - 16
	m.G0 = fN
	*(*int32)(unsafe.Add(a, uint32(fN)+12)) = de
	fO = kq
	fP = fN
	goto hP
hQ:
	m.StepsLeft = b - 1
	yd = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	ye = m.G1
	if ye == 1 {
		kv = fO
		kw = fL
		kx = 0
		goto ap
	}
	a0 = yd
	goto hR
hS:
	ks = a0 + 16
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	if yg&32 != 0 {
		goto hX
	}
	kt = ks
hY:
	fQ = kt
	goto hT
hX:
	yh = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = yh
	goto hY
hU:
	m.StepsLeft = b - 1
	Fn7335(m, a0, fQ, fK, de)
	a = m.M
	b = m.StepsLeft
	ku = 1
	yj = m.G1
	if yj == ku {
		kv = a0
		kw = fQ
		kx = ku
		goto ap
	}
	goto hV
hW:
	m.G0 = fP + 16
	ky = a0
	goto ao
d7:
	bC = 0
	yw = m.G1
	if yw == 2 {
		goto hZ
	}
	ab = bA
	fR = bC
	kA = bC
	fS = bC
	fT = bC
h0:
	yG = m.G1
	if yG == 2 {
		goto h1
	}
	df = bC
h2:
	yN = m.G1
	if yN == 0 {
		goto h3
	}
	aH = kA
h4:
	yP = m.G1
	kB = 0
	if base.B2i32(yP == kB)|base.B2i32(df == kB) != 0 {
		goto h5
	}
	dg = fR
h6:
	yS = m.G1
	if yS == 0 {
		goto h7
	}
	fV = fS
	dh = fT
h8:
	yT = m.G1
	if yT == 0 {
		goto h9
	}
	di = ab
	dj = dg
	bE = fV
ia:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(df == 1) != 0 {
		goto ib
	}
	fX = di
ic:
	y3 = m.G1
	if y3 == 0 {
		goto id
	}
	fY = fX
	fZ = dj
	kG = bE
ie:
	y4 = m.G1
	if y4 == 0 {
		goto ig
	}
	f0 = fY
	f1 = kG
ih:
	y6 = m.G1
	if base.B2i32(y6 == 0)|base.B2i32(df == 2) != 0 {
		goto ii
	}
v:
	y9 = m.G1
	if y9 == 0 {
		goto ij
	}
aq:
	zj = m.G1
	if zj == 1 {
		h = bA
		i = K
		j = L
		k = d
		l = bB
		n = f
		o = aa
		p = 19
		goto a
	}
	goto d8
hZ:
	yx = m.G2
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = yz - 20
	yA = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(yA)))
	yB = *(*int32)(unsafe.Add(a, uint32(bD)))
	yC = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	yD = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	yE = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	yF = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ab = yB
	fR = yF
	kA = yC
	fS = yD
	fT = yE
	goto h0
w:
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = f6
	zc = m.G2
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(zc))) = ze + 4
	zf = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(zf)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = f2
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = f5
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi + 20
	goto aq
h1:
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ - 4
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	df = yM
	goto h2
h3:
	yO = m.G0
	fU = yO - 16
	m.G0 = fU
	*(*int32)(unsafe.Add(a, uint32(fU)+8)) = ab
	aH = fU
	goto h4
h5:
	m.StepsLeft = b - 1
	yQ = Fn6539(m)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		f2 = ab
		f3 = fR
		f4 = fS
		f5 = fT
		f6 = 0
		goto w
	}
	dg = yQ
	goto h6
h7:
	kC = *(*int32)(unsafe.Add(a, _consts[43]))
	fV = kC
	dh = base.B2i32(dg == kC)
	goto h8
h9:
	if dh == 0 {
		goto ik
	}
il:
	kE = ab + 16
	yW = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if yX&32 != 0 {
		goto im
	}
	kF = kE
in:
	yZ = *(*int32)(unsafe.Add(a, _consts[44]))
	di = yZ
	dj = kF
	bE = yW
	goto ia
ik:
	yU = *(*int32)(unsafe.Add(a, uint32(fV+12)))
	kD = *(*int32)(unsafe.Add(a, uint32(yU+8)))
	yV = base.B2i32(0 <= kD)
	if 0 <= kD {
		fY = ab
		fZ = dg
		kG = yV
		goto ie
	}
	goto il
im:
	yY = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = yY
	goto in
ib:
	fW = 1
	m.StepsLeft = b - 1
	y1 = Fn9715(m, dj, fW, bE, di)
	a = m.M
	b = m.StepsLeft
	y2 = m.G1
	if y2 == fW {
		f2 = di
		f3 = dj
		f4 = bE
		f5 = dh
		f6 = fW
		goto w
	}
	fX = y1
	goto ic
id:
	if uint32(bE) <= uint32(fX) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aH + 8
	goto v
ig:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = fY
	y5 = *(*int32)(unsafe.Add(a, _consts[45]))
	f0 = y5
	f1 = aH + 12
	goto ih
ii:
	kH = 1
	m.StepsLeft = b - 1
	y7 = Fn8603(m, fZ, f0, kH, f1)
	a = m.M
	b = m.StepsLeft
	y8 = m.G1
	if y8 == kH {
		f2 = f0
		f3 = fZ
		f4 = f1
		f5 = dh
		f6 = 2
		goto w
	}
	goto v
ij:
	m.G0 = aH + 16
	goto aq
d9:
	zl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = zl
	bG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	zm = m.G0
	f7 = zm - 16
	m.G0 = f7
	if bG == 0 {
		goto x
	}
	zn = *(*int32)(unsafe.Add(a, _consts[40]))
	if zn != 0 {
		goto io
	}
	m.StepsLeft = b - 1
	Fn9752(m, bG)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = f7 + 16
	bN = bG
	ad = K
	ae = L
	aI = bB
	aJ = aa
	goto e
io:
	kI = *(*int32)(unsafe.Add(a, _consts[28]))
	if kI == 0 {
		goto ip
	}
	bH = kI
iq:
	if bH == 0 {
		dk = bH
		goto i
	}
	zp = *(*int32)(unsafe.Add(a, _consts[41]))
	if zp != 0 {
		dk = bH
		goto i
	}
	zq = *(*int32)(unsafe.Add(a, uint32(bH+328)))
	m.StepsLeft = b - 1
	Fn4431(m, zq, bG)
	a = m.M
	b = m.StepsLeft
	goto x
i:
	m.StepsLeft = b - 1
	zr = Fn4342(m, dk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, zr, bG)
	a = m.M
	b = m.StepsLeft
	goto x
ip:
	f8 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = f8
	f9 = 0
	if f8 == f9 {
		dk = f9
		goto i
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(f8+28)))
	if kJ == 0 {
		dk = f9
		goto i
	}
	zo = *(*int32)(unsafe.Add(a, uint32(kJ+12)))
	bH = zo
	goto iq
eb:
	zt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dl = zt
	goto ec
ed:
	bK = 0
	zv = m.G1
	if zv == 2 {
		goto ir
	}
	dn = dl
	kL = bK
	kM = bK
	kN = bK
is:
	zE = m.G1
	if zE == 2 {
		goto it
	}
	kO = bK
iu:
	zL = m.G1
	zM = m.G1
	if zM != 0 {
		goto iv
	}
	kP = 12
	kQ = *(*int32)(unsafe.Add(a, uint32(dn+kP)))
	kR = 16
	kS = kQ + kR
	zN = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(kS))) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(dn+28)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU+kR)))
	zO = *(*int32)(unsafe.Add(a, uint32(kV+44)))
	zP = *(*int32)(unsafe.Add(a, uint32(kU+kP)))
	if zO == zP {
		goto iw
	}
	ga = kT
ix:
	kW = *(*int32)(unsafe.Add(a, uint32(kQ+20)))
	gb = zN
	gc = kW
	gd = ga
	kX = base.B2i32(ga == kW)
iy:
	if kX != 0 {
		goto iz
	}
	kY = 1
iA:
	ge = 0
	zR = m.G1
	if base.B2i32(zR == ge)|base.B2i32(kO == ge) != 0 {
		goto iB
	}
	kZ = ge
iC:
	if kZ != 0 {
		goto iD
	}
iE:
	zT = m.G1
	if zT == 0 {
		goto iF
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	z3 = m.G1
	if z3 == 1 {
		h = dl
		i = bI
		j = ac
		k = d
		l = bJ
		n = f
		o = a1
		p = 20
		goto a
	}
	bL = k0
	goto ee
ir:
	zw = m.G2
	zx = m.G2
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(zw))) = zy - 16
	zz = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(zz)))
	zA = *(*int32)(unsafe.Add(a, uint32(dm)))
	zB = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	zC = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	zD = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	dn = zA
	kL = zD
	kM = zB
	kN = zC
	goto is
iG:
	zU = m.G2
	zV = *(*int32)(unsafe.Add(a, uint32(zU)))
	*(*int32)(unsafe.Add(a, uint32(zV))) = 0
	zW = m.G2
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = zY + 4
	zZ = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(zZ)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dn
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = gb
	z0 = m.G2
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = z2 + 16
	k0 = 0
	goto ar
it:
	zF = m.G2
	zG = m.G2
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = zH - 4
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	kO = zK
	goto iu
iv:
	gb = kL
	gc = kM
	gd = kN
	kX = bK
	goto iy
iw:
	zQ = *(*int32)(unsafe.Add(a, uint32(kV+48)))
	ga = zQ
	goto ix
iz:
	kY = zL
	goto iA
iB:
	kZ = kY
	goto iC
iD:
	m.StepsLeft = b - 1
	Fn8982(m, gc, gd)
	a = m.M
	b = m.StepsLeft
	zS = m.G1
	if zS == 1 {
		goto iG
	}
	goto iE
iF:
	k0 = gb
	goto ar
ef:
	z5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(z5+12))) = a1
	z6 = m.G0
	gf = z6 - 16
	m.G0 = gf
	if ac == 0 {
		goto y
	}
	z7 = *(*int32)(unsafe.Add(a, _consts[40]))
	if z7 != 0 {
		goto iH
	}
	m.StepsLeft = b - 1
	Fn9752(m, ac)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = gf + 16
	if bL != 8 {
		bP = bL
		du = bI
		dv = ac
		a2 = d
		dw = bJ
		dx = f
		dy = a1
		goto N
	}
	dq = d + 76
	Ac = *(*int32)(unsafe.Add(a, uint32(dq)))
	Ad = *(*int32)(unsafe.Add(a, _consts[40]))
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad+204)))
	if Ac != Ae {
		bP = bL
		du = bI
		dv = dq
		a2 = d
		dw = bJ
		dx = f
		dy = a1
		goto N
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(dq))) = k3
	k4 = k3
	k5 = dq
	goto eg
iH:
	k1 = *(*int32)(unsafe.Add(a, _consts[28]))
	if k1 == 0 {
		goto iI
	}
	bM = k1
iJ:
	if bM == 0 {
		dp = bM
		goto j
	}
	z9 = *(*int32)(unsafe.Add(a, _consts[41]))
	if z9 != 0 {
		dp = bM
		goto j
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(bM+328)))
	m.StepsLeft = b - 1
	Fn4431(m, Aa, ac)
	a = m.M
	b = m.StepsLeft
	goto y
j:
	m.StepsLeft = b - 1
	Ab = Fn4342(m, dp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, Ab, ac)
	a = m.M
	b = m.StepsLeft
	goto y
iI:
	gg = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = gg
	gh = 0
	if gg == gh {
		dp = gh
		goto j
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(gg+28)))
	if k2 == 0 {
		dp = gh
		goto j
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(k2+12)))
	bM = z8
	goto iJ
eh:
	k6 = 1
	k7 = d + 84
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7))))
	k9 = k8 & k6
	if k9 != 0 {
		goto iK
	}
	Ag = k8 | 1
	*(*uint8)(unsafe.Add(a, uint32(k7))) = uint8(Ag)
	gi = 0
iL:
	if k9 != 0 {
		gw = gi
		gx = ad
		gy = ae
		a3 = d
		gz = aI
		gA = f
		gB = aJ
		goto O
	}
	gj = gi
	bO = base.B2i32(f == 8)
	goto ei
iK:
	gi = k6
	goto iL
ej:
	if bO != 0 {
		gp = gj
		gq = ad
		gr = ae
		gs = d
		gt = bO
		goto M
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(d+28)))
	dr = *(*int32)(unsafe.Add(a, uint32(Ai+12)))
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(dr+22))))
	if Aj&1 == 0 {
		gp = dr
		gq = ad
		gr = ae
		gs = d
		gt = bO
		goto M
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Ak = *(*int32)(unsafe.Add(a, uint32(gk+12)))
	la = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = la
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = lb
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Ak
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gk
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 65536
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = lb
	gl = dr
	gm = la
	gn = gk
	ds = c + 68
	dt = dr + 16
	goto ek
el:
	m.StepsLeft = b - 1
	Fn8990(m, ds, dt, 0)
	a = m.M
	b = m.StepsLeft
	Am = m.G1
	if Am == 1 {
		h = gl
		i = gm
		j = gn
		k = ds
		l = aI
		n = dt
		o = aJ
		p = 21
		goto a
	}
	goto em
en:
	m.G0 = c + 112
	goto P
eo:
	lc = a2 + 84
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc))))
	if ld&1 != 0 {
		goto iM
	}
iN:
	goto ep
iM:
	Ap = ld & 254
	*(*uint8)(unsafe.Add(a, uint32(lc))) = uint8(Ap)
	goto iN
eq:
	Ar = m.G1
	if Ar == 2 {
		goto iO
	}
	gu = a2
iP:
	Ay = m.G1
	if Ay == 2 {
		goto iQ
	}
	le = 0
iR:
	AF = m.G1
	if AF == 0 {
		goto iS
	}
	gv = gu
iT:
	AH = m.G1
	lg = 0
	if base.B2i32(AH == lg)|base.B2i32(le == lg) != 0 {
		goto iU
	}
iV:
	AJ = m.G1
	if AJ == 0 {
		goto iW
	}
iX:
	AU = m.G1
	if AU == 1 {
		h = bP
		i = du
		j = dv
		k = a2
		l = dw
		n = dx
		o = dy
		p = 22
		goto a
	}
	goto er
iO:
	As = m.G2
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(As))) = Au - 4
	Av = m.G2
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	gu = Ax
	goto iP
iY:
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = 0
	AM = m.G2
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	lh = 4
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO + lh
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = gv
	AR = m.G2
	AS = m.G2
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(AR))) = AT + lh
	goto iX
iQ:
	Az = m.G2
	AA = m.G2
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = AB - 4
	AC = m.G2
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	le = AE
	goto iR
iS:
	lf = *(*int32)(unsafe.Add(a, uint32(gu+12)))
	*(*int32)(unsafe.Add(a, uint32(lf+16))) = bP
	AG = *(*int32)(unsafe.Add(a, uint32(lf+8)))
	gv = AG
	goto iT
iU:
	m.StepsLeft = b - 1
	Fn9548(m, gv)
	a = m.M
	b = m.StepsLeft
	AI = m.G1
	if AI == 1 {
		goto iY
	}
	goto iV
iW:
	base.Wasm_trap_unreachable()
	for {
	}
es:
	base.Wasm_trap_unreachable()
	for {
	}
et:
	AX = *(*int32)(unsafe.Add(a, _consts[40]))
	AY = *(*int32)(unsafe.Add(a, uint32(AX+204)))
	*(*int32)(unsafe.Add(a, uint32(a3+76))) = AY
	li = a3 + 84
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	if lj&1 != 0 {
		goto iZ
	}
i0:
	goto eu
iZ:
	AZ = lj & 254
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(AZ)
	goto i0
ev:
	A1 = m.G1
	if A1 == 2 {
		goto i1
	}
	gC = a3
i2:
	A8 = m.G1
	if A8 == 2 {
		goto i3
	}
	lk = 0
i4:
	Bf = m.G1
	if Bf == 0 {
		goto i5
	}
	gD = gC
i6:
	Bh = m.G1
	lm = 0
	if base.B2i32(Bh == lm)|base.B2i32(lk == lm) != 0 {
		goto i7
	}
i8:
	Bj = m.G1
	if Bj == 0 {
		goto i9
	}
ja:
	Bu = m.G1
	if Bu == 1 {
		h = gw
		i = gx
		j = gy
		k = a3
		l = gz
		n = gA
		o = gB
		p = 23
		goto a
	}
	goto ew
i1:
	A2 = m.G2
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A4 - 4
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	gC = A7
	goto i2
jb:
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = 0
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	ln = 4
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + ln
	Bp = m.G2
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = gD
	Br = m.G2
	Bs = m.G2
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)))
	*(*int32)(unsafe.Add(a, uint32(Br))) = Bt + ln
	goto ja
i3:
	A9 = m.G2
	Ba = m.G2
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)))
	*(*int32)(unsafe.Add(a, uint32(A9))) = Bb - 4
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	lk = Be
	goto i4
i5:
	ll = *(*int32)(unsafe.Add(a, uint32(gC+12)))
	*(*int32)(unsafe.Add(a, uint32(ll+16))) = 8
	Bg = *(*int32)(unsafe.Add(a, uint32(ll+8)))
	gD = Bg
	goto i6
i7:
	m.StepsLeft = b - 1
	Fn9548(m, gD)
	a = m.M
	b = m.StepsLeft
	Bi = m.G1
	if Bi == 1 {
		goto jb
	}
	goto i8
i9:
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	BH = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+84))) = uint8(BH)
	goto aF
aG:
	BJ = m.G1
	if BJ == 2 {
		goto jc
	}
	gE = aN
jd:
	BQ = m.G1
	if BQ == 2 {
		goto je
	}
	lp = 0
jf:
	BX = m.G1
	if BX == 0 {
		goto jg
	}
	gF = gE
jh:
	BZ = m.G1
	lr = 0
	if base.B2i32(BZ == lr)|base.B2i32(lp == lr) != 0 {
		goto ji
	}
jj:
	B1 = m.G1
	if B1 == 0 {
		goto jk
	}
jl:
	Cc = m.G1
	if Cc == 1 {
		gG = aN
		gH = bb
		gI = ch
		gJ = ci
		gK = bc
		gL = 2
		goto k
	}
	goto aH
jc:
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM - 4
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	BP = *(*int32)(unsafe.Add(a, uint32(BO)))
	gE = BP
	goto jd
jm:
	B2 = m.G2
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)))
	*(*int32)(unsafe.Add(a, uint32(B3))) = 0
	B4 = m.G2
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	ls = 4
	*(*int32)(unsafe.Add(a, uint32(B4))) = B6 + ls
	B7 = m.G2
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	*(*int32)(unsafe.Add(a, uint32(B8))) = gF
	B9 = m.G2
	Ca = m.G2
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	*(*int32)(unsafe.Add(a, uint32(B9))) = Cb + ls
	goto jl
je:
	BR = m.G2
	BS = m.G2
	BT = *(*int32)(unsafe.Add(a, uint32(BS)))
	*(*int32)(unsafe.Add(a, uint32(BR))) = BT - 4
	BU = m.G2
	BV = *(*int32)(unsafe.Add(a, uint32(BU)))
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	lp = BW
	goto jf
jg:
	lq = *(*int32)(unsafe.Add(a, uint32(gE+12)))
	*(*int32)(unsafe.Add(a, uint32(lq+16))) = bb
	BY = *(*int32)(unsafe.Add(a, uint32(lq+8)))
	gF = BY
	goto jh
ji:
	m.StepsLeft = b - 1
	Fn9548(m, gF)
	a = m.M
	b = m.StepsLeft
	B0 = m.G1
	if B0 == 1 {
		goto jm
	}
	goto jj
jk:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, gx, gy, gz, gA, gB, Q, gC, gD, gE, gF, gG, gH, gI, z, x int32
	var dY, dZ, cu, d, ai, gJ, gK, gL, gM, gN, gO, gP, h, gQ, gR, d0 int32
	var c, aV, gS, d1, F, cv, gT, Y, gU, d2, gV, gW, d3, gX, aj, d4 int32
	var d5, cw, cx, cy, gY, d6, gZ, g0, d7, cz, cA, y, g1, aW, e, g2 int32
	var g3, g4, g5, g6, g7, g8, d8, d9, g9, aX, cB, ha, ea, eb, ec, ed int32
	var cC, ee, cD, ak, al, aY, ef, hb, eg, eh, ei, am, hc, ej, hd, cE int32
	var he, hf, f, hg, hh, aZ, a0, hi, hj, hk, an, hl, ek, hm, el, hn int32
	var em, en, cF, cG, ho, hp, a1, a2, hq, hr, hs, ao, ht, eo, hu, ep int32
	var hv, eq, er, cH, a3, hw, hx, a4, ap, hy, hz, hA, cI, hB, es, et int32
	var eu, cJ, cK, hC, hD, a5, a6, hE, hF, hG, aq, hH, ev, hI, ew, hJ int32
	var ex, ey, cL, cM, hK, hL, a7, a8, hM, hN, hO, ar, hP, cN, hQ, hR int32
	var ez, eA, cO, a9, hS, hT, ba, as, hU, hV, hW, eB, hX, eC, cP, cQ int32
	var hY, hZ, bb, bc, h0, h1, h2, at, h3, cR, h4, h5, eD, eE, au, bd int32
	var h6, h7, be, h8, h9, ia, cS, ib, eF, cT, eG, ic, id, bf, bg, Z int32
	var ie, ig, ih, bh, ii, ij, cU, ik, eH, eI, cV, eJ, il, im, bi, bj int32
	var aa, in, io, ip, bk, iq, ir, cW, is, eK, eL, cX, cY, it, iu, bl int32
	var bm, iv, iw, ix, av, iy, eM, iz, eN, iA, eO, eP, aw, bn, iB, iC int32
	var bo, iD, iE, iF, cZ, iG, eQ, eR, eS, ax, bp, iH, iI, bq, iJ, iK int32
	var iL, c0, iM, eT, eU, eV, c1, eW, iN, iO, ay, br, K, iP, iQ, iR int32
	var bs, iS, iT, c2, eX, eY, c3, bt, iU, eZ, iV, iW, iX, iY, iZ, c4 int32
	var i0, e0, i1, i2, i3, i4, i5, i6, i7, e1, i8, e2, i9, bu, ja, e3 int32
	var e4, jb, jc, L, jd, e5, e6, e7, je, e8, jf, jg, jh, ji, jj, jk int32
	var jl, c5, jm, jn, jo, c6, jp, c7, jq, e9, c8, c9, jr, js, bv, bw int32
	var jt, ju, jv, az, jw, fa, jx, fb, jy, fc, fd, da, db, jz, jA, bx int32
	var by, jB, jC, jD, aA, jE, dc, jF, jG, fe, ff, aB, bz, jH, jI, bA int32
	var jJ, jK, jL, dd, jM, fg, fh, fi, aC, bB, jN, jO, bC, jP, jQ, jR int32
	var de, jS, fj, fk, fl, aD, bD, jT, jU, bE, jV, fm, jW, jX, df, jY int32
	var fn, fo, fp, aE, bF, jZ, j0, bG, j1, fq, j2, j3, dg, j4, fr, fs int32
	var ft, dh, di, j5, j6, bH, bI, j7, j8, j9, aF, ka, fu, fv, kb, fw int32
	var N, B, E, dj, kc, kd, ke, kf, kg, kh, ki, kj, kk, bJ, bK, bL int32
	var fx, kl, fy, fz, fA, bM, km, fB, ab, kn, fC, ko, kp, bN, kq, kr int32
	var ks, bO, kt, fD, fE, bP, bQ, ku, bR, bS, bT, kv, kw, kx, dk, ky int32
	var ac, dl, G, kz, kA, aG, fF, kB, kC, kD, kE, kF, bU, bV, O, P int32
	var kG, kH, kI, bW, kJ, kK, aH, bX, kL, kM, kN, bY, kO, kP, fG, fH int32
	var ad, H, I, fI, kQ, fJ, aI, ae, kR, fK, dm, kS, kT, kU, kV, bZ int32
	var b0, D, kW, kX, kY, b1, kZ, k0, k1, b2, b3, aJ, k2, k3, k4, b4 int32
	var k5, k6, af, b5, V, fL, k7, fM, dn, fN, k8, fO, do, fP, k9, fQ int32
	var b6, aK, aL, aM, la, fR, fS, fT, dp, dq, dr, ds, lb, lc, b7, ld int32
	var le, lf, fU, dt, du, dv, dw, lg, lh, b8, b9, li, lj, lk, ca, ll int32
	var fV, lm, fW, ln, fX, fY, fZ, i, j, k, l, n, lo, dx, dy, dz int32
	var dA, dB, dC, lp, lq, lr, f0, dD, f1, aN, cb, cc, ls, lt, lu, dE int32
	var aO, lv, dF, lw, lx, ly, lz, lA, dG, lB, lC, lD, J, f2, f3, lE int32
	var lF, lG, lH, lI, lJ, lK, aP, lL, lM, f4, cd, ag, lN, lO, lP, aQ int32
	var lQ, f5, lR, f6, lS, lT, dH, lU, aR, lV, f7, lW, f8, lX, dI, lY int32
	var ce, lZ, l3, l4, f9, l5, l6, ga, cf, gb, l7, l8, l9, gc, ma, cg int32
	var ch, ci, mb, mc, md, me, mf, mg, dJ, mh, mi, mj, gd, mk, cj, ml int32
	var ge, mm, ck, mn, mo, mp, mq, mr, ms, dK, mt, mu, mv, cl, dL, dM int32
	var mw, mx, my, mz, mA, mB, mC, dN, mD, gf, mE, mF, dO, mG, gg, mH int32
	var mI, gh, gi, mJ, mK, mL, mM, mN, mO, dP, mP, mQ, mR, mS, mT, gj int32
	var gk, dQ, gl, gm, dR, mU, gn, dS, gp, gq, mV, dT, dU, gr, mW, mX int32
	var mY, o, p, q, r, s, t, u, mZ, m0, m1, m2, m3, m4, R, m5 int32
	var m6, m7 int32
	var m8, g, W, aS, m9, na, X, gs, gt, S, cm, cn, co, cp, cq, cr int64
	var cs, nb, T, nc, aT, A, gu, gv, nd, ne, C, U, aU, dV, dW, v int64
	var dX, ct, gw, w int64
	ah = 0
	gx = m.G1
	if gx == 2 {
		goto p
	}
	z = l0
	x = l1
	dY = l2
	dZ = ah
	cu = ah
	d = ah
	ai = ah
	g = 0
q:
	gJ = m.G1
	if gJ == 2 {
		goto r
	}
	h = ah
s:
	gQ = m.G1
	if gQ == 0 {
		goto t
	}
	c = dY
	aV = dZ
u:
	gS = m.G1
	if gS == 0 {
		goto v
	}
	F = aV
	cv = cu
w:
	gT = m.G1
	if gT == 0 {
		goto x
	}
	cx = cv
	cy = ai
y:
	gY = m.G1
	d6 = 0
	if base.B2i32(gY == d6)|base.B2i32(h == d6) != 0 {
		goto z
	}
	d7 = F
A:
	cz = cx
	cA = cy
	y = d7
i:
	g1 = m.G1
	if g1 == 0 {
		goto B
	}
	aW = cz
	e = cA
C:
	g2 = m.G1
	if g2 == 0 {
		goto D
	}
	am = aW
E:
	hc = m.G1
	if am != 0 {
		goto F
	}
	ej = 1
G:
	if ej == 0 {
		N = z
		B = x
		E = y
		dj = am
		T = g
		goto j
	}
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
I:
	hf = m.G1
	if hf != 0 {
		goto J
	}
	f = y&255 - 71
K:
	hg = m.G1
	if hg == 0 {
		goto L
	}
	aZ = z
	a0 = x
M:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	an = y
O:
	hl = m.G1
	if hl == 0 {
		goto P
	}
	en = aZ
	cF = a0
	cG = an
Q:
	ho = m.G1
	if ho == 0 {
		goto R
	}
	a1 = en
	a2 = cF
S:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	ao = cG
U:
	ht = m.G1
	if ht == 0 {
		goto V
	}
	er = a1
	cH = a2
	a3 = ao
W:
	hw = m.G1
	if hw == 0 {
		goto X
	}
	a4 = er
	ap = cH
Y:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
	cI = a4
aa:
	hB = m.G1
	if hB == 0 {
		goto ab
	}
	eu = cI
	cJ = ap
	cK = a3
ac:
	hC = m.G1
	if hC == 0 {
		goto ad
	}
	a5 = eu
	a6 = cJ
ae:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
	aq = cK
ag:
	hH = m.G1
	if hH == 0 {
		goto ah
	}
	ey = a5
	cL = a6
	cM = aq
ai:
	hK = m.G1
	if hK == 0 {
		goto aj
	}
	a7 = ey
	a8 = cL
ak:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(h == 6) != 0 {
		goto al
	}
	ar = cM
am:
	hP = m.G1
	if hP == 0 {
		goto an
	}
	eA = a7
	cO = a8
	a9 = ar
ao:
	hS = m.G1
	if hS == 0 {
		goto ap
	}
	ba = eA
	as = cO
aq:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(h == 7) != 0 {
		goto ar
	}
	eB = ba
as:
	hX = m.G1
	if hX == 0 {
		goto at
	}
	eC = eB
	cP = as
	cQ = a9
au:
	hY = m.G1
	if hY == 0 {
		goto av
	}
	bb = eC
	bc = cP
aw:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(h == 8) != 0 {
		goto ax
	}
	at = cQ
ay:
	h3 = m.G1
	if h3 == 0 {
		goto az
	}
	eE = bb
	au = bc
	bd = at
aA:
	h6 = m.G1
	if h6 == 0 {
		goto aB
	}
	be = eE
aC:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(h == 9) != 0 {
		goto aD
	}
	cS = be
aE:
	ib = m.G1
	if ib == 0 {
		i = cS
		j = au
		k = bd
		l = f
		n = d
		v = g
		goto b
	}
	eF = cS
	cT = au
	eG = bd
aF:
	ic = m.G1
	if ic == 0 {
		goto aG
	}
	bf = eF
	bg = cT
	Z = eG
aH:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(h == 10) != 0 {
		goto aI
	}
	bh = bg
aJ:
	ii = m.G1
	if ii == 0 {
		goto aK
	}
	eI = bf
	cV = bh
	eJ = Z
aL:
	il = m.G1
	if il == 0 {
		goto aM
	}
	bi = eI
	bj = cV
	aa = eJ
aN:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(h == 11) != 0 {
		goto aO
	}
	bk = bj
aP:
	iq = m.G1
	if iq == 0 {
		goto aQ
	}
	eL = bi
	cX = bk
	cY = aa
aR:
	it = m.G1
	if it == 0 {
		goto aS
	}
	bl = eL
	bm = cX
aT:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(h == 12) != 0 {
		goto aU
	}
	av = cY
aV:
	iy = m.G1
	if iy == 0 {
		goto aW
	}
	eP = bl
	aw = bm
	bn = av
aX:
	iB = m.G1
	if iB == 0 {
		goto aY
	}
	bo = eP
aZ:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(h == 13) != 0 {
		goto a0
	}
	cZ = bo
a1:
	iG = m.G1
	if iG == 0 {
		goto a2
	}
	eS = cZ
	ax = aw
	bp = bn
a3:
	iH = m.G1
	if iH == 0 {
		goto a4
	}
	bq = eS
a5:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(h == 14) != 0 {
		goto a6
	}
	c0 = bq
a7:
	iM = m.G1
	if iM == 0 {
		goto a8
	}
	eV = c0
	c1 = ax
	eW = bp
a9:
	iN = m.G1
	if iN == 0 {
		goto ba
	}
	ay = eV
	br = c1
	K = eW
bb:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(h == 15) != 0 {
		goto bc
	}
	bs = br
bd:
	iS = m.G1
	if iS == 0 {
		goto be
	}
	c3 = ay
	bt = bs
	aS = g
bf:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(h == 16) != 0 {
		goto bg
	}
	c7 = c3
bh:
	jq = m.G1
	if jq == 0 {
		i = c7
		j = bt
		k = K
		l = f
		n = d
		v = aS
		goto b
	}
	e9 = c7
	c8 = bt
	c9 = K
	cm = aS
bi:
	jr = m.G1
	if jr == 0 {
		goto bj
	}
	bv = e9
	bw = c8
bk:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 17) != 0 {
		goto bl
	}
	az = c9
bm:
	jw = m.G1
	if jw == 0 {
		goto bn
	}
	fd = bv
	da = bw
	db = az
	cn = cm
bo:
	jz = m.G1
	if jz == 0 {
		goto bp
	}
	bx = fd
	by = da
bq:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(h == 18) != 0 {
		goto br
	}
	aA = db
bs:
	jE = m.G1
	if jE == 0 {
		goto bt
	}
	ff = bx
	aB = by
	bz = aA
	co = cn
bu:
	jH = m.G1
	if jH == 0 {
		goto bv
	}
	bA = ff
bw:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(h == 19) != 0 {
		goto bx
	}
	dd = bA
by:
	jM = m.G1
	if jM == 0 {
		goto bz
	}
	fi = dd
	aC = aB
	bB = bz
	cp = co
bA:
	jN = m.G1
	if jN == 0 {
		goto bB
	}
	bC = fi
bC:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(h == 20) != 0 {
		goto bD
	}
	de = bC
bE:
	jS = m.G1
	if jS == 0 {
		goto bF
	}
	fl = de
	aD = aC
	bD = bB
	cq = cp
bG:
	jT = m.G1
	if jT == 0 {
		goto bH
	}
	bE = fl
bI:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 21) != 0 {
		goto bJ
	}
	df = bE
bK:
	jY = m.G1
	if jY == 0 {
		goto bL
	}
	fp = df
	aE = aD
	bF = bD
	cr = cq
bM:
	jZ = m.G1
	if jZ == 0 {
		goto bN
	}
	bG = fp
bO:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(h == 22) != 0 {
		goto bP
	}
	dg = bG
bQ:
	j4 = m.G1
	if j4 == 0 {
		goto bR
	}
	ft = dg
	dh = aE
	di = bF
	cs = cr
bS:
	j5 = m.G1
	if j5 == 0 {
		goto bT
	}
	bH = ft
	bI = dh
bU:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(h == 23) != 0 {
		goto bV
	}
	aF = di
bW:
	ka = m.G1
	if ka == 0 {
		goto bX
	}
	N = bH
	B = bI
	E = aF
	dj = f
	T = cs
j:
	kc = m.G1
	if kc == 0 {
		goto bY
	}
	bM = dj
bZ:
	km = m.G1
	if km == 0 {
		goto b0
	}
	ab = bM
b1:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(h == 24) != 0 {
		goto b2
	}
b3:
	kp = m.G1
	if kp != 0 {
		goto b4
	}
	bN = c + 176
b5:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(h == 25) != 0 {
		goto b6
	}
	bO = bN
b7:
	kt = m.G1
	if kt == 0 {
		goto b8
	}
	bR = N
	bS = ab
	bT = bO
	aT = T
b9:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(h == 26) != 0 {
		goto ca
	}
	dk = bR
cb:
	ky = m.G1
	if ky == 0 {
		i = dk
		j = B
		k = E
		l = bS
		n = bT
		v = aT
		goto b
	}
	ac = dk
	dl = bS
	G = bT
	A = aT
k:
	kz = m.G1
	kA = m.G1
	if kA != 0 {
		goto cc
	}
	aG = base.B2i32(E&255 != 45)
cd:
	if aG != 0 {
		goto ce
	}
	fF = 1
cf:
	if fF != 0 {
		goto cg
	}
	ad = ac
	H = B
	I = E
	fI = aG
ch:
	kQ = m.G1
	if kQ == 0 {
		goto ci
	}
	aI = fI
	ae = G
cj:
	kR = m.G1
	if kR == 0 {
		goto ck
	}
	dm = aI
cl:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(h == 30) != 0 {
		goto cm
	}
cn:
	kU = m.G1
	if kU == 0 {
		goto co
	}
	bZ = ad
	b0 = dm
	D = ae
cp:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(h == 31) != 0 {
		goto cq
	}
	b1 = b0
cr:
	kZ = m.G1
	if kZ == 0 {
		goto cs
	}
	b2 = bZ
	b3 = H
	aJ = b1
ct:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(h == 32) != 0 {
		goto cu
	}
	b4 = b3
cv:
	k5 = m.G1
	if k5 == 0 {
		goto cw
	}
	b6 = b2
	aK = b4
	aL = aJ
	aM = D
	aU = A
f:
	la = m.G1
	if la == 0 {
		goto cx
	}
	fS = b6
cy:
	fT = fS
	dp = aK
	dq = I
	dr = aL
	ds = aM
	dV = aU
cz:
	lb = m.G1
	if lb == 0 {
		goto cA
	}
	b7 = fT
cB:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(h == 33) != 0 {
		goto cC
	}
cD:
	lf = m.G1
	if lf == 0 {
		goto cE
	}
	fU = b7
	dt = dp
	du = dq
	dv = dr
	dw = ds
	dW = dV
cF:
	lg = m.G1
	if lg == 0 {
		goto cG
	}
	b8 = fU
	b9 = dt
cH:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(h == 34) != 0 {
		goto cI
	}
	ca = du
cJ:
	ll = m.G1
	if ll == 0 {
		goto cK
	}
	fY = b8
	fZ = b9
cL:
	i = fY
	j = fZ
	k = ca
	l = dv
	n = dw
	v = dW
b:
	lo = m.G1
	if lo == 0 {
		goto cM
	}
	dx = i
	dy = j
	dz = k
	dA = l
	dB = n
	dC = e
	dX = v
cN:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(h == 35) != 0 {
		goto cO
	}
cP:
	lr = m.G1
	if lr == 0 {
		goto cQ
	}
	f0 = dx
	dD = dy
	f1 = dz
	aN = dA
	cb = dB
	cc = dC
	ct = dX
cR:
	ls = m.G1
	if ls == 0 {
		goto cS
	}
	dE = f0
	aO = f1
cT:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(h == 36) != 0 {
		goto cU
	}
	cj = dD
cV:
	ml = m.G1
	if ml == 0 {
		goto cW
	}
	ck = dE
cX:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(h == 37) != 0 {
		goto cY
	}
cZ:
	mT = m.G1
	if mT == 0 {
		goto c0
	}
	gj = ck
	gk = cj
	dQ = aO
	gl = aN
	gm = cb
	dR = cc
	gw = ct
c1:
	mU = m.G1
	if mU == 0 {
		goto c2
	}
	dT = gj
	dU = gk
	gr = dQ
c3:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(h == 38) != 0 {
		goto c4
	}
c5:
	mY = m.G1
	if mY == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 36
	gB = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(Q)))
	gD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m8 = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	gH = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	gI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	z = gC
	x = gI
	dY = gD
	dZ = gE
	cu = gF
	d = gG
	ai = gH
	g = m8
	goto q
a:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = u
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 4
	m4 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = t
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 36
	m.StepsLeft = b
	return 0
r:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	h = gP
	goto s
t:
	gR = m.G0
	d0 = gR - 320
	m.G0 = d0
	c = d0
	aV = base.B2i32(z == 0)
	goto u
v:
	if aV != 0 {
		dx = z
		dy = x
		dz = aV
		dA = cu
		dB = d
		dC = ai
		dX = g
		goto cN
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	F = d1
	cv = base.B2i32(d1 == 0)
	goto w
x:
	if cv != 0 {
		aj = ai
		goto c
	}
	if F&3 != 0 {
		aj = ai
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if Y&31 != 5 {
		aj = Y
		goto c
	}
	gU = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if gU <= 0 {
		aj = Y
		goto c
	}
	d2 = F + 16
	gV = base.B2i32(Y&8192 == 0)
	if Y&8192 == 0 {
		goto c7
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = gW
c8:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	cz = gV
	cA = Y
	y = gX
	goto i
c:
	d4 = 1
	d5 = 0
	cw = base.B2i32(F&d4 == d5)
	if cw == d5 {
		cz = cw
		cA = aj
		y = F >> (uint(d4) % 32)
		goto i
	}
	cx = cw
	cy = aj
	goto y
c7:
	d3 = d2
	goto c8
z:
	m.StepsLeft = b - 1
	gZ = Fn5792(m, F)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		o = z
		p = x
		q = F
		r = cx
		s = d
		t = cy
		w = g
		u = 0
		goto a
	}
	d7 = gZ
	goto A
B:
	aW = base.B2i32(y&255 == 0)
	e = base.I32_extend8_s(y)
	goto C
D:
	if aW != 0 {
		fT = z
		dp = x
		dq = y
		dr = aW
		ds = d
		dV = g
		goto cz
	}
	g3 = 16777401
	g4 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if g4 == e&255 {
		goto c9
	}
	g5 = 16777402
	g6 = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if g6 == e&255 {
		ak = g5
		al = 22
		goto d
	}
	g7 = 16777403
	g8 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if g8 == e&255 {
		ak = g7
		al = 21
		goto d
	}
	d8 = 20
	d9 = 16777404
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if g9 == e&255 {
		ee = d9
		cD = d8
		goto da
	}
	aX = d9
	cB = d8
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aX)))
	ea = ha ^ e&255*16843009
	eb = -2139062144
	if (16843008-ea|ea)&eb != eb {
		ak = aX
		al = cB
		goto d
	}
	ec = 4
	ed = aX + ec
	cC = cB - ec
	if 3 < uint32(cC) {
		aX = ed
		cB = cC
		goto db
	}
	ee = ed
	cD = cC
da:
	if cD == 0 {
		goto dc
	}
	ak = ee
	al = cD
d:
	aY = ak
	ef = al
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if e&255 == hb {
		goto de
	}
	eg = 1
	eh = ef - eg
	if eh != 0 {
		aY = aY + eg
		ef = eh
		goto dd
	}
dc:
	ei = 0
df:
	am = base.B2i32(ei == 0)
	goto E
c9:
	ak = g3
	al = 23
	goto d
de:
	ei = aY
	goto df
F:
	ej = hc
	goto G
H:
	cE = 1
	m.StepsLeft = b - 1
	Fn4333(m, cE, z, x)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == cE {
		o = z
		p = x
		q = y
		r = am
		s = d
		t = e
		w = g
		u = cE
		goto a
	}
	goto I
J:
	f = am
	goto K
L:
	switch f {
	case 0:
		eA = z
		cO = x
		a9 = y
		goto ao
	default:
		N = z
		B = x
		E = y
		dj = f
		T = g
		goto j
	case 8:
		eI = z
		cV = x
		eJ = y
		goto aL
	case 11:
		eS = z
		ax = x
		bp = y
		goto a3
	case 12:
		e9 = z
		c8 = x
		c9 = y
		cm = g
		goto bi
	case 16:
		fi = z
		aC = x
		bB = y
		cp = g
		goto bA
	case 17:
		fp = z
		aE = x
		bF = y
		cr = g
		goto bM
	case 27:
		fU = z
		dt = x
		du = y
		dv = f
		dw = d
		dW = g
		goto cF
	case 28:
	case 29:
		en = z
		cF = x
		cG = y
		goto Q
	case 30:
		er = z
		cH = x
		a3 = y
		goto W
	case 31:
		eu = z
		cJ = x
		cK = y
		goto ac
	case 32:
		ey = z
		cL = x
		cM = y
		goto ai
	case 36:
		eC = z
		cP = x
		cQ = y
		goto au
	case 37:
		eE = z
		au = x
		bd = y
		goto aA
	case 40:
		eF = z
		cT = x
		eG = y
		goto aF
	case 41:
		eL = z
		cX = x
		cY = y
		goto aR
	case 43:
		eP = z
		aw = x
		bn = y
		goto aX
	case 44:
		eV = z
		c1 = x
		eW = y
		goto a9
	case 46:
		fd = z
		da = x
		db = y
		cn = g
		goto bo
	case 48:
		ff = z
		aB = x
		bz = y
		co = g
		goto bu
	case 49:
		fl = z
		aD = x
		bD = y
		cq = g
		goto bG
	case 51:
		ft = z
		dh = x
		di = y
		cs = g
		goto bS
	}
	hh = *(*int32)(unsafe.Add(a, uint32(x+4)))
	aZ = hh
	a0 = c + 176
	goto M
N:
	m.StepsLeft = b - 1
	hj = Fn4183(m, aZ, a0)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		o = aZ
		p = a0
		q = y
		r = f
		s = d
		t = e
		w = g
		u = 2
		goto a
	}
	an = hj
	goto O
P:
	ek = 0
	hm = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hm&61440 == 8192 {
		goto dg
	}
	el = ek
dh:
	hn = base.B2i32(an < 0)
	if an < 0 {
		goto di
	}
	em = el
dj:
	i = em
	j = hn
	k = an
	l = f
	n = d
	v = g
	goto b
dg:
	el = 6
	goto dh
di:
	em = ek
	goto dj
R:
	hp = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	a1 = hp
	a2 = c + 176
	goto S
T:
	m.StepsLeft = b - 1
	hr = Fn4183(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		o = a1
		p = a2
		q = cG
		r = f
		s = d
		t = e
		w = g
		u = 3
		goto a
	}
	ao = hr
	goto U
V:
	eo = 0
	hu = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hu&61440 == 16384 {
		goto dk
	}
	ep = eo
dl:
	hv = base.B2i32(ao < 0)
	if ao < 0 {
		goto dm
	}
	eq = ep
dn:
	i = eq
	j = hv
	k = ao
	l = f
	n = d
	v = g
	goto b
dk:
	ep = 6
	goto dl
dm:
	eq = eo
	goto dn
X:
	hx = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	a4 = hx
	ap = c + 176
	goto Y
Z:
	m.StepsLeft = b - 1
	hz = Fn4183(m, a4, ap)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		o = a4
		p = ap
		q = a3
		r = f
		s = d
		t = e
		w = g
		u = 4
		goto a
	}
	cI = hz
	goto aa
ab:
	es = 0
	if es <= cI {
		goto do
	}
	et = es
dp:
	i = et
	j = ap
	k = a3
	l = f
	n = d
	v = g
	goto b
do:
	et = 6
	goto dp
ad:
	hD = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	a5 = hD
	a6 = c + 176
	goto ae
af:
	m.StepsLeft = b - 1
	hF = Fn4183(m, a5, a6)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		o = a5
		p = a6
		q = cK
		r = f
		s = d
		t = e
		w = g
		u = 5
		goto a
	}
	aq = hF
	goto ag
ah:
	ev = 0
	hI = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hI&61440 == 32768 {
		goto dq
	}
	ew = ev
dr:
	hJ = base.B2i32(aq < 0)
	if aq < 0 {
		goto ds
	}
	ex = ew
dt:
	i = ex
	j = hJ
	k = aq
	l = f
	n = d
	v = g
	goto b
dq:
	ew = 6
	goto dr
ds:
	ex = ev
	goto dt
aj:
	hL = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	a7 = hL
	a8 = c + 176
	goto ak
al:
	m.StepsLeft = b - 1
	hN = Fn4183(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		o = a7
		p = a8
		q = cM
		r = f
		s = d
		t = e
		w = g
		u = 6
		goto a
	}
	ar = hN
	goto am
an:
	cN = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	hR = base.B2i32(ar < cN)
	if ar < cN {
		goto du
	}
	ez = hQ << 21 >> 31 & 6
dv:
	i = ez
	j = hR
	k = ar
	l = f
	n = d
	v = g
	goto b
du:
	ez = cN
	goto dv
ap:
	hT = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	ba = hT
	as = c + 176
	goto aq
ar:
	m.StepsLeft = b - 1
	hV = Fn4183(m, ba, as)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		o = ba
		p = as
		q = a9
		r = f
		s = d
		t = e
		w = g
		u = 7
		goto a
	}
	eB = hV
	goto as
at:
	i = 0
	j = as
	k = a9
	l = f
	n = d
	v = g
	goto b
av:
	hZ = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	bb = hZ
	bc = c + 176
	goto aw
ax:
	m.StepsLeft = b - 1
	h1 = Fn4183(m, bb, bc)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		o = bb
		p = bc
		q = cQ
		r = f
		s = d
		t = e
		w = g
		u = 8
		goto a
	}
	at = h1
	goto ay
az:
	cR = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	h5 = base.B2i32(at < cR)
	if at < cR {
		goto dw
	}
	eD = h4 << 22 >> 31 & 6
dx:
	i = eD
	j = h5
	k = at
	l = f
	n = d
	v = g
	goto b
dw:
	eD = cR
	goto dx
aB:
	h7 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	be = h7
	goto aC
aD:
	m.StepsLeft = b - 1
	h9 = Fn4231(m, c, be)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		o = be
		p = au
		q = bd
		r = f
		s = d
		t = e
		w = g
		u = 9
		goto a
	}
	cS = h9
	goto aE
aG:
	id = *(*int32)(unsafe.Add(a, uint32(cT+4)))
	bf = 0
	bg = id
	Z = c + 176
	goto aH
aI:
	m.StepsLeft = b - 1
	ig = Fn4183(m, bg, Z)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		o = bf
		p = bg
		q = Z
		r = f
		s = d
		t = e
		w = g
		u = 10
		goto a
	}
	bh = ig
	goto aJ
aK:
	ij = base.B2i32(bh < 0)
	if bh < 0 {
		i = bf
		j = ij
		k = Z
		l = f
		n = d
		v = g
		goto b
	}
	cU = 0
	ik = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if cU == ik {
		goto dy
	}
	eH = cU
dz:
	i = eH
	j = cU
	k = Z
	l = f
	n = d
	v = g
	goto b
dy:
	eH = 6
	goto dz
aM:
	im = *(*int32)(unsafe.Add(a, uint32(cV+4)))
	bi = 0
	bj = im
	aa = c + 176
	goto aN
aO:
	m.StepsLeft = b - 1
	io = Fn4183(m, bj, aa)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		o = bi
		p = bj
		q = aa
		r = f
		s = d
		t = e
		w = g
		u = 11
		goto a
	}
	bk = io
	goto aP
aQ:
	ir = base.B2i32(bk < 0)
	if bk < 0 {
		i = bi
		j = ir
		k = aa
		l = f
		n = d
		v = g
		goto b
	}
	cW = 0
	is = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if cW == is {
		goto dA
	}
	eK = cW
dB:
	i = eK
	j = cW
	k = aa
	l = f
	n = d
	v = g
	goto b
dA:
	eK = 6
	goto dB
aS:
	iu = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	bl = iu
	bm = c + 176
	goto aT
aU:
	m.StepsLeft = b - 1
	iw = Fn4183(m, bl, bm)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		o = bl
		p = bm
		q = cY
		r = f
		s = d
		t = e
		w = g
		u = 12
		goto a
	}
	av = iw
	goto aV
aW:
	eM = 0
	iz = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if iz&61440 == 4096 {
		goto dC
	}
	eN = eM
dD:
	iA = base.B2i32(av < 0)
	if av < 0 {
		goto dE
	}
	eO = eN
dF:
	i = eO
	j = iA
	k = av
	l = f
	n = d
	v = g
	goto b
dC:
	eN = 6
	goto dD
dE:
	eO = eM
	goto dF
aY:
	iC = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	bo = iC
	goto aZ
a0:
	m.StepsLeft = b - 1
	iE = Fn4316(m, bo, 4)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		o = bo
		p = aw
		q = bn
		r = f
		s = d
		t = e
		w = g
		u = 13
		goto a
	}
	cZ = iE
	goto a1
a2:
	eQ = 0
	if eQ <= cZ {
		goto dG
	}
	eR = eQ
dH:
	i = eR
	j = aw
	k = bn
	l = f
	n = d
	v = g
	goto b
dG:
	eR = 6
	goto dH
a4:
	iI = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	bq = iI
	goto a5
a6:
	m.StepsLeft = b - 1
	iK = Fn4317(m, bq, 4)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		o = bq
		p = ax
		q = bp
		r = f
		s = d
		t = e
		w = g
		u = 14
		goto a
	}
	c0 = iK
	goto a7
a8:
	eT = 0
	if eT <= c0 {
		goto dI
	}
	eU = eT
dJ:
	i = eU
	j = ax
	k = bp
	l = f
	n = d
	v = g
	goto b
dI:
	eU = 6
	goto dJ
ba:
	iO = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	ay = 2
	br = iO
	K = c + 176
	goto bb
bc:
	m.StepsLeft = b - 1
	iQ = Fn4183(m, br, K)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		o = ay
		p = br
		q = K
		r = f
		s = d
		t = e
		w = g
		u = 15
		goto a
	}
	bs = iQ
	goto bd
be:
	iT = base.B2i32(bs < 0)
	if bs < 0 {
		i = ay
		j = iT
		k = K
		l = f
		n = d
		v = g
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)+224))
	c2 = base.B2i32(W == 0)
	if W == 0 {
		i = ay
		j = c2
		k = K
		l = f
		n = d
		v = W
		goto b
	}
	eX = base.B2i32(2147483647 < uint64(W+1073741824))
	if eX != 0 {
		c3 = eX
		bt = c2
		aS = W
		goto bf
	}
	eY = 1
	i = base.I32_wrap_i64(W)<<(uint(eY)%32) | eY
	j = c2
	k = K
	l = f
	n = d
	v = W
	goto b
bg:
	eZ = 0
	iV = m.G1
	if iV == 2 {
		goto dK
	}
	X = aS
	e0 = eZ
	gs = 0
dL:
	i1 = m.G1
	if i1 == 2 {
		goto dM
	}
	e1 = eZ
dN:
	i8 = m.G1
	if i8 == 0 {
		goto dO
	}
	bu = e0
	S = gs
dP:
	ja = m.G1
	e3 = 0
	if base.B2i32(ja == e3)|base.B2i32(e1 == e3) != 0 {
		goto dQ
	}
	L = bu
dR:
	jd = m.G1
	if jd == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jp = m.G1
	if jp == 1 {
		o = c3
		p = bt
		q = K
		r = f
		s = d
		t = e
		w = aS
		u = 16
		goto a
	}
	c7 = c6
	goto bh
dK:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 20
	iZ = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	m9 = *(*int64)(unsafe.Add(a, uint32(c4)))
	na = *(*int64)(unsafe.Add(a, uint32(c4)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	X = m9
	e0 = i0
	gs = na
	goto dL
dT:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int64)(unsafe.Add(a, uint32(c5))) = X
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(c5)+12)) = S
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 20
	c6 = 0
	goto g
dM:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	e1 = i7
	goto dN
dO:
	if !(uint64(X+1073741824) <= 2147483647) {
		gt = X >> 63
		i9 = *(*int32)(unsafe.Add(a, _consts[2]))
		bu = i9
		S = gt ^ X - gt
		goto dP
	}
	e2 = 1
	c6 = base.I32_wrap_i64(X)<<(uint(e2)%32) | e2
	goto g
dQ:
	e4 = 1
	m.StepsLeft = b - 1
	jb = Fn3147(m, bu, 2, e4)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == e4 {
		goto dT
	}
	L = jb
	goto dR
dS:
	e5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if e5&16384 != 0 {
		goto dU
	}
	je = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*int64)(unsafe.Add(a, uint32(je))) = S
	if 4294967296 <= uint64(S) {
		goto dV
	}
	e8 = base.B2i32(base.I32_wrap_i64(S) != 0)
dW:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = e8
dX:
	if X < 0 {
		goto dY
	}
dZ:
	c6 = L
	goto g
dU:
	*(*int64)(unsafe.Add(a, uint32(L+12))) = S
	if base.I32_wrap_i64(S) != 0 {
		goto d0
	}
	e6 = 0
d1:
	if 4294967296 <= uint64(S) {
		goto d2
	}
	e7 = e6
d3:
	*(*int32)(unsafe.Add(a, uint32(L))) = e5&-16744449 | e7
	goto dX
d0:
	e6 = 32768
	goto d1
d2:
	e7 = 65536
	goto d3
dV:
	e8 = 2
	goto dW
dY:
	jf = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = jf & -8193
	goto dZ
bj:
	js = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	bv = js
	bw = c + 176
	goto bk
bl:
	m.StepsLeft = b - 1
	ju = Fn4183(m, bv, bw)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		o = bv
		p = bw
		q = c9
		r = f
		s = d
		t = e
		w = cm
		u = 17
		goto a
	}
	az = ju
	goto bm
bn:
	fa = 0
	jx = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if jx&61440 == 49152 {
		goto d4
	}
	fb = fa
d5:
	jy = base.B2i32(az < 0)
	if az < 0 {
		goto d6
	}
	fc = fb
d7:
	i = fc
	j = jy
	k = az
	l = f
	n = d
	v = cm
	goto b
d4:
	fb = 6
	goto d5
d6:
	fc = fa
	goto d7
bp:
	jA = *(*int32)(unsafe.Add(a, uint32(da+4)))
	bx = jA
	by = c + 176
	goto bq
br:
	m.StepsLeft = b - 1
	jC = Fn4183(m, bx, by)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		o = bx
		p = by
		q = db
		r = f
		s = d
		t = e
		w = cn
		u = 18
		goto a
	}
	aA = jC
	goto bs
bt:
	dc = 0
	jF = *(*int32)(unsafe.Add(a, uint32(c)+200))
	jG = base.B2i32(aA < dc)
	if aA < dc {
		goto d8
	}
	fe = jF << 20 >> 31 & 6
d9:
	i = fe
	j = jG
	k = aA
	l = f
	n = d
	v = cn
	goto b
d8:
	fe = dc
	goto d9
bv:
	jI = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	bA = jI
	goto bw
bx:
	m.StepsLeft = b - 1
	jK = Fn4316(m, bA, 2)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		o = bA
		p = aB
		q = bz
		r = f
		s = d
		t = e
		w = co
		u = 19
		goto a
	}
	dd = jK
	goto by
bz:
	fg = 0
	if fg <= dd {
		goto ea
	}
	fh = fg
eb:
	i = fh
	j = aB
	k = bz
	l = f
	n = d
	v = co
	goto b
ea:
	fh = 6
	goto eb
bB:
	jO = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	bC = jO
	goto bC
bD:
	m.StepsLeft = b - 1
	jQ = Fn4317(m, bC, 2)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		o = bC
		p = aC
		q = bB
		r = f
		s = d
		t = e
		w = cp
		u = 20
		goto a
	}
	de = jQ
	goto bE
bF:
	fj = 0
	if fj <= de {
		goto ec
	}
	fk = fj
ed:
	i = fk
	j = aC
	k = bB
	l = f
	n = d
	v = cp
	goto b
ec:
	fk = 6
	goto ed
bH:
	jU = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	bE = jU
	goto bI
bJ:
	fm = 1
	m.StepsLeft = b - 1
	jW = Fn4316(m, bE, fm)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == fm {
		o = bE
		p = aD
		q = bD
		r = f
		s = d
		t = e
		w = cq
		u = 21
		goto a
	}
	df = jW
	goto bK
bL:
	fn = 0
	if fn <= df {
		goto ee
	}
	fo = fn
ef:
	i = fo
	j = aD
	k = bD
	l = f
	n = d
	v = cq
	goto b
ee:
	fo = 6
	goto ef
bN:
	j0 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	bG = j0
	goto bO
bP:
	fq = 1
	m.StepsLeft = b - 1
	j2 = Fn4317(m, bG, fq)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == fq {
		o = bG
		p = aE
		q = bF
		r = f
		s = d
		t = e
		w = cr
		u = 22
		goto a
	}
	dg = j2
	goto bQ
bR:
	fr = 0
	if fr <= dg {
		goto eg
	}
	fs = fr
eh:
	i = fs
	j = aE
	k = bF
	l = f
	n = d
	v = cr
	goto b
eg:
	fs = 6
	goto eh
bT:
	j6 = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	bH = j6
	bI = c + 176
	goto bU
bV:
	m.StepsLeft = b - 1
	j8 = Fn4183(m, bH, bI)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		o = bH
		p = bI
		q = di
		r = f
		s = d
		t = e
		w = cs
		u = 23
		goto a
	}
	aF = j8
	goto bW
bX:
	fu = 0
	nb = *(*int64)(unsafe.Add(a, uint32(c)+224))
	if nb == 0 {
		goto ei
	}
	fv = fu
ej:
	kb = base.B2i32(aF < 0)
	if aF < 0 {
		goto ek
	}
	fw = fv
el:
	i = fw
	j = kb
	k = aF
	l = f
	n = d
	v = cs
	goto b
ei:
	fv = 6
	goto ej
ek:
	fw = fu
	goto el
bY:
	kd = 16934885
	ke = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if ke == e&255 {
		goto em
	}
	kf = 16934886
	kg = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if kg == e&255 {
		bJ = kf
		bK = 3
		goto h
	}
	kh = 16934887
	ki = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if ki == e&255 {
		bJ = kh
		bK = 2
		goto h
	}
	kj = 16934888
	kk = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if kk != e&255 {
	}
	bJ = kj
	bK = 1
h:
	bL = bJ
	fx = bK
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if e&255 == kl {
		goto eo
	}
	fy = 1
	fz = fx - fy
	if fz != 0 {
		bL = bL + fy
		fx = fz
		goto en
	}
	fA = 0
ep:
	bM = base.B2i32(fA == 0)
	goto bZ
em:
	bJ = kd
	bK = 4
	goto h
eo:
	fA = bL
	goto ep
b0:
	if bM != 0 {
		ac = N
		dl = bM
		G = d
		A = T
		goto k
	}
	fB = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fB
	ab = fB
	goto b1
b2:
	fC = 1
	m.StepsLeft = b - 1
	Fn4333(m, fC, N, B)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == fC {
		o = N
		p = B
		q = E
		r = ab
		s = d
		t = e
		w = T
		u = 24
		goto a
	}
	goto b3
b4:
	bN = d
	goto b5
b6:
	m.StepsLeft = b - 1
	kr = Fn4183(m, ab, bN)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		o = N
		p = B
		q = E
		r = ab
		s = bN
		t = e
		w = T
		u = 25
		goto a
	}
	bO = kr
	goto b7
b8:
	if bO == -1 {
		f0 = N
		dD = B
		f1 = E
		aN = ab
		cb = bO
		cc = e
		ct = T
		goto cR
	}
	fD = c + 248
	fE = c + 256
	switch E&255 - 65 {
	case 0:
		bP = fD
		bQ = fE
	default:
		ac = N
		dl = fD
		G = fE
		A = T
		goto k
	case 2:
		goto eq
	case 12:
		goto er
	}
l:
	nc = *(*int64)(unsafe.Add(a, uint32(bP)))
	ku = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = ku
	bS = bP
	bT = bQ
	aT = nc
	goto b9
eq:
	bP = c + 280
	bQ = c + 288
	goto l
er:
	bP = c + 264
	bQ = c + 272
	goto l
ca:
	m.StepsLeft = b - 1
	kw = Fn8104(m, aT, bR)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		o = bR
		p = B
		q = E
		r = bS
		s = bT
		t = e
		w = aT
		u = 26
		goto a
	}
	dk = kw
	goto cb
cc:
	aG = dl
	goto cd
ce:
	fF = kz
	goto cf
cg:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(h == 27) != 0 {
		goto es
	}
et:
	kD = m.G1
	if kD == 0 {
		goto eu
	}
	bU = ac
	bV = B
	O = E
	P = aG
ev:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(h == 28) != 0 {
		goto ew
	}
	bW = bV
ex:
	kJ = m.G1
	if kJ == 0 {
		goto ey
	}
	aH = bU
	bX = bW
ez:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(h == 29) != 0 {
		goto eA
	}
	bY = bX
eB:
	kO = m.G1
	if kO == 0 {
		goto eC
	}
	ad = aH
	H = bY
	I = O
	fI = P
	goto ch
es:
	m.StepsLeft = b - 1
	Fn4333(m, 2, ac, B)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		o = ac
		p = B
		q = E
		r = aG
		s = G
		t = e
		w = A
		u = 27
		goto a
	}
	goto et
eu:
	kE = *(*int32)(unsafe.Add(a, uint32(B+8)))
	kF = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bU = 0
	bV = kF
	O = kE
	P = c + 176
	goto ev
ew:
	m.StepsLeft = b - 1
	kH = Fn4183(m, bV, P)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		o = bU
		p = bV
		q = O
		r = P
		s = G
		t = e
		w = A
		u = 28
		goto a
	}
	bW = kH
	goto ex
ey:
	kK = base.B2i32(bW < 0)
	if bW < 0 {
		i = bU
		j = kK
		k = O
		l = P
		n = G
		v = A
		goto b
	}
	aH = 0
	bX = c + 32
	goto ez
eA:
	m.StepsLeft = b - 1
	kM = Fn4183(m, O, bX)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		o = aH
		p = bX
		q = O
		r = P
		s = G
		t = e
		w = A
		u = 29
		goto a
	}
	bY = kM
	goto eB
eC:
	kP = base.B2i32(bY < 0)
	if bY < 0 {
		i = aH
		j = kP
		k = O
		l = P
		n = G
		v = A
		goto b
	}
	gu = *(*int64)(unsafe.Add(a, uint32(c)+176))
	gv = *(*int64)(unsafe.Add(a, uint32(c)+32))
	fG = base.B2i32(gu != gv)
	if gu != gv {
		i = aH
		j = fG
		k = O
		l = P
		n = G
		v = A
		goto b
	}
	nd = *(*int64)(unsafe.Add(a, uint32(c)+184))
	ne = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if nd == ne {
		goto eD
	}
	fH = 0
eE:
	i = fH
	j = fG
	k = O
	l = P
	n = G
	v = A
	goto b
eD:
	fH = 6
	goto eE
ci:
	fJ = e & 255
	aI = fJ
	ae = base.B2i32(63 < uint32(fJ))
	goto cj
ck:
	if ae != 0 {
		b6 = ad
		aK = H
		aL = aI
		aM = ae
		aU = A
		goto f
	}
	fK = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(aI))%64)&8070450532247928833 == 0)
	if int64(1)<<(uint(base.I64_extend_i32_u(aI))%64)&8070450532247928833 == 0 {
		b6 = ad
		aK = H
		aL = fK
		aM = ae
		aU = A
		goto f
	}
	dm = fK
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn4333(m, 2, ad, H)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		o = ad
		p = H
		q = I
		r = dm
		s = ae
		t = e
		w = A
		u = 30
		goto a
	}
	goto cn
co:
	kV = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bZ = 0
	b0 = kV
	D = c + 176
	goto cp
cq:
	m.StepsLeft = b - 1
	kX = Fn4183(m, b0, D)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		o = bZ
		p = H
		q = I
		r = b0
		s = D
		t = e
		w = A
		u = 31
		goto a
	}
	b1 = kX
	goto cr
cs:
	k0 = base.B2i32(b1 < 0)
	if b1 < 0 {
		i = bZ
		j = H
		k = I
		l = k0
		n = D
		v = A
		goto b
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(H+8)))
	b2 = 0
	b3 = k1
	aJ = c + 32
	goto ct
cu:
	m.StepsLeft = b - 1
	k3 = Fn4183(m, b3, aJ)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		o = b2
		p = b3
		q = I
		r = aJ
		s = D
		t = e
		w = A
		u = 32
		goto a
	}
	b4 = k3
	goto cv
cw:
	k6 = base.B2i32(b4 < 0)
	if b4 < 0 {
		i = b2
		j = k6
		k = I
		l = aJ
		n = D
		v = A
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+128))
	C = *(*int64)(unsafe.Add(a, uint32(c)+120))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	U = *(*int64)(unsafe.Add(a, uint32(c)+264))
	V = I&255 - 60
	switch V {
	case 0:
	case 1:
		goto eF
	case 2:
		goto eG
	default:
		b6 = b5
		aK = af
		aL = V
		aM = D
		aU = C
		goto f
	}
	do = base.B2i32(C <= U)
	if do == 0 {
		goto eH
	}
	if b5 < af {
		goto eI
	}
	fP = 0
eJ:
	k9 = base.B2i32(C == U)
	if C == U {
		goto eK
	}
	fQ = 0
eL:
	i = fQ
	j = k9
	k = do
	l = V
	n = D
	v = C
	goto b
eG:
	dn = base.B2i32(U <= C)
	if dn == 0 {
		goto eM
	}
	if af < b5 {
		goto eN
	}
	fN = 0
eO:
	k8 = base.B2i32(C == U)
	if C == U {
		goto eP
	}
	fO = 0
eQ:
	i = fO
	j = k8
	k = dn
	l = V
	n = D
	v = C
	goto b
eF:
	if b5 == af {
		goto eR
	}
	fL = 0
eS:
	k7 = base.B2i32(C == U)
	if C == U {
		goto eT
	}
	fM = 0
eU:
	i = fM
	j = k7
	k = I
	l = V
	n = D
	v = C
	goto b
eR:
	fL = 6
	goto eS
eT:
	fM = fL
	goto eU
eM:
	i = 6
	j = af
	k = dn
	l = V
	n = D
	v = C
	goto b
eN:
	fN = 6
	goto eO
eP:
	fO = fN
	goto eQ
eH:
	i = 6
	j = af
	k = do
	l = V
	n = D
	v = C
	goto b
eI:
	fP = 6
	goto eJ
eK:
	fQ = fP
	goto eL
cx:
	fR = base.B2i32(4294967201 <= uint32(e-127))
	if 4294967201 <= uint32(e-127) {
		gj = fR
		gk = aK
		dQ = I
		gl = aL
		gm = aM
		dR = e
		gw = aU
		goto c1
	}
	fS = fR
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	lc = *(*int32)(unsafe.Add(a, _consts[20]))
	b7 = lc
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn3887(m, b7, 16979799, c)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		o = b7
		p = dp
		q = dq
		r = dr
		s = ds
		t = e
		w = dV
		u = 33
		goto a
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	lh = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	b8 = lh
	b9 = c + 176
	goto cH
cI:
	m.StepsLeft = b - 1
	lj = Fn4183(m, b8, b9)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		o = b8
		p = b9
		q = du
		r = dv
		s = dw
		t = e
		w = dW
		u = 34
		goto a
	}
	ca = lj
	goto cJ
cK:
	fV = 0
	lm = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if lm&61440 == 24576 {
		goto eV
	}
	fW = fV
eW:
	ln = base.B2i32(ca < 0)
	if ca < 0 {
		goto eX
	}
	fX = fW
eY:
	fY = fX
	fZ = ln
	goto cL
eV:
	fW = 6
	goto eW
eX:
	fX = fV
	goto eY
cM:
	m.G0 = c + 320
	m.StepsLeft = b
	return i
cO:
	m.StepsLeft = b - 1
	Fn8492(m, 0, 2, 3)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		o = dx
		p = dy
		q = dz
		r = dA
		s = dB
		t = dC
		w = dX
		u = 35
		goto a
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	lt = 18893940
	lu = *(*int32)(unsafe.Add(a, _consts[54]))
	dE = lt
	aO = lu
	goto cT
cU:
	dF = 0
	lw = m.G1
	if lw == 2 {
		goto eZ
	}
	J = aN
	f2 = dF
	f3 = dF
e0:
	lE = m.G1
	if lE == 2 {
		goto e1
	}
	aP = dF
e2:
	lL = m.G1
	if lL == 0 {
		goto e3
	}
	cd = f2
	ag = f3
e4:
	lN = m.G1
	if lN == 0 {
		goto e5
	}
	aQ = cd
e6:
	lQ = m.G1
	if aQ != 0 {
		goto e7
	}
	f5 = 1
e8:
	if f5 != 0 {
		goto e9
	}
	aR = aQ
fa:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(aP == 1) != 0 {
		goto fb
	}
	dI = J
fc:
	lY = m.G1
	if lY == 0 {
		goto fd
	}
	ce = dI
fe:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(aP == 2) != 0 {
		goto ff
	}
	f9 = ce
fg:
	l5 = m.G1
	if l5 == 0 {
		goto fh
	}
	ga = f9
fi:
	cf = ga
	gb = aR
fj:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(aP == 3) != 0 {
		goto fk
	}
	gc = cf
fl:
	ma = m.G1
	if ma == 0 {
		goto fm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mk = m.G1
	if mk == 1 {
		o = dE
		p = dD
		q = aO
		r = aN
		s = cb
		t = cc
		w = ct
		u = 36
		goto a
	}
	cj = gd
	goto cV
eZ:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 12
	lA = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = *(*int32)(unsafe.Add(a, uint32(dG)))
	lC = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	J = lB
	f2 = lD
	f3 = lC
	goto e0
e:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = ci
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = cg
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = ag
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 12
	gd = 0
	goto m
e1:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	aP = lK
	goto e2
e3:
	lM = m.G0
	f4 = lM - 16
	m.G0 = f4
	cd = base.B2i32(J == 0)
	ag = f4
	goto e4
e5:
	if cd != 0 {
		goto n
	}
	if J&3 != 0 {
		goto n
	}
	lO = *(*int32)(unsafe.Add(a, uint32(J)))
	if lO&31 == 5 {
		cf = J
		gb = cd
		goto fj
	}
n:
	lP = *(*int32)(unsafe.Add(a, _consts[55]))
	aQ = lP
	goto e6
e7:
	f5 = lQ
	goto e8
e9:
	lR = m.G1
	f6 = 0
	if base.B2i32(lR == f6)|base.B2i32(aP == f6) != 0 {
		goto fn
	}
	dH = aQ
fo:
	lU = m.G1
	if lU == 0 {
		goto fp
	}
fq:
	aR = dH
	goto fa
fn:
	m.StepsLeft = b - 1
	lS = Fn7829(m, 16855526, 7)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		cg = J
		ch = aQ
		ci = 0
		goto e
	}
	dH = lS
	goto fo
fp:
	*(*int32)(unsafe.Add(a, _consts[55])) = dH
	goto fq
fb:
	f7 = 0
	m.StepsLeft = b - 1
	lW = Fn8654(m, J, aR, f7, f7, J)
	a = m.M
	b = m.StepsLeft
	f8 = 1
	lX = m.G1
	if lX == f8 {
		cg = J
		ch = aR
		ci = f8
		goto e
	}
	dI = lW
	goto fc
fd:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dI
	ce = ag + 12
	goto fe
ff:
	m.StepsLeft = b - 1
	l3 = Fn7496(m, ce)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		cg = ce
		ch = aR
		ci = 2
		goto e
	}
	f9 = l3
	goto fg
fh:
	l6 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ga = l6
	goto fi
fk:
	m.StepsLeft = b - 1
	l8 = Fn4177(m, cf)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		cg = cf
		ch = gb
		ci = 3
		goto e
	}
	gc = l8
	goto fl
fm:
	m.G0 = ag + 16
	gd = gc
	goto m
cW:
	ge = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ge
	*(*int32)(unsafe.Add(a, uint32(ge))) = cj
	mm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ck = mm
	goto cX
cY:
	mo = m.G1
	if mo == 2 {
		goto fr
	}
	cl = 16786917
	dL = aO
	dM = ck
fs:
	mw = m.G1
	if mw == 2 {
		goto ft
	}
	dN = 0
fu:
	mD = m.G1
	gf = 0
	if base.B2i32(mD == gf)|base.B2i32(dN == gf) != 0 {
		goto fv
	}
	dO = cl
fw:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(dN == 1) != 0 {
		goto fx
	}
fy:
	mI = m.G1
	if mI == 0 {
		goto fz
	}
fA:
	mS = m.G1
	if mS == 1 {
		o = ck
		p = cj
		q = aO
		r = aN
		s = cb
		t = cc
		w = ct
		u = 37
		goto a
	}
	goto cZ
fr:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 12
	ms = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(dK)))
	mu = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	cl = mt
	dL = mu
	dM = mv
	goto fs
o:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = gi
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	mO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = gh
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = dM
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 12
	goto fA
ft:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	dN = mC
	goto fu
fv:
	m.StepsLeft = b - 1
	mE = Fn3993(m, cl, dL, dM)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		gh = cl
		gi = 0
		goto o
	}
	dO = mE
	goto fw
fx:
	m.StepsLeft = b - 1
	Fn4016(m, dO)
	a = m.M
	b = m.StepsLeft
	gg = 1
	mH = m.G1
	if mH == gg {
		gh = dO
		gi = gg
		goto o
	}
	goto fy
fz:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dR
	gn = 16911380
	dS = dQ & 255
	if dS == 92 {
		goto fB
	}
	gp = 17010062
fC:
	if dS == 39 {
		goto fD
	}
	gq = gp
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gq
	mV = *(*int32)(unsafe.Add(a, _consts[20]))
	dT = mV
	dU = c + 16
	gr = dS
	goto c3
fB:
	gp = gn
	goto fC
fD:
	gq = gn
	goto fE
c4:
	m.StepsLeft = b - 1
	Fn3887(m, dT, 16975522, dU)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		o = dT
		p = dU
		q = gr
		r = gl
		s = gm
		t = dR
		w = gw
		u = 38
		goto a
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, fI, fJ, fK, fL, fM, D, fN, fO, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, z, A, x, f, B, g, E, dA, cw, cx int32
	var dB, cy, cz, cA, cB, f2, f3, f4, f5, f6, f7, f8, h, f9, dC, dD int32
	var cC, c, ga, dE, gb, gc, N, gd, ge, gf, gg, cD, i, J, y, gh int32
	var af, S, dF, gi, aw, ax, gj, V, bg, bh, bi, ay, az, aA, dG, dH int32
	var cE, aB, O, dI, gk, cF, cG, gl, dJ, bj, aC, cH, cI, dK, dL, cJ int32
	var gm, dM, cK, bk, cL, gn, cM, dN, gp, cN, bl, gq, dO, bm, cO, bn int32
	var bo, gr, bp, cP, dP, gs, dQ, aD, aE, gt, dR, aF, W, d, ag, e int32
	var gu, gv, bq, gw, br, gx, cQ, gy, gz, aG, gA, dS, dT, cR, dU, dV int32
	var dW, dX, dY, dZ, d0, cS, gB, d1, gC, cT, bs, aH, gD, d2, d3, d4 int32
	var bt, d5, aI, bu, cU, gE, gF, gG, bv, gH, gI, gJ, d6, bw, bx, d7 int32
	var cV, d8, d9, ea, gK, eb, ec, ed, ee, ef, by, cW, ah, ai, gL, bz int32
	var gM, eg, gN, gO, aj, gP, cX, cY, ak, aJ, aK, gQ, cZ, c0, gR, gS int32
	var gT, bA, gU, eh, gV, c1, c2, gW, gX, gY, c3, gZ, al, g0, ei, g1 int32
	var g2, aL, g3, ej, ek, X, bB, bC, bD, T, U, g4, bE, g5, bF, g6 int32
	var el, g7, g8, Y, g9, c4, c5, Z, am, an, ha, hb, hc, ao, hd, c6 int32
	var c7, he, hf, hg, bG, hh, em, hi, c8, c9, hj, hk, hl, da, hm, ap int32
	var hn, en, ho, hp, aM, hq, eo, ep, aN, eq, db, dc, dd, hr, bH, hs int32
	var ht, hu, aa, C, er, aO, aP, F, G, hv, es, aq, hw, hx, hy, H int32
	var hz, bI, hA, et, hB, hC, P, hD, bJ, eu, de, ev, ew, hE, hF, ex int32
	var ey, hG, aQ, ab, bK, bL, hH, ez, hI, eA, eB, hJ, hK, aR, hL, df int32
	var dg, eC, eD, eE, eF, eG, bM, bN, bO, hM, hN, aS, hO, eH, hP, hQ int32
	var hR, hS, hT, hU, hV, hW, bP, hX, hY, hZ, h0, h1, h2, h3, h4, eI int32
	var h5, h6, h7, h8, h9, ia, ib, eJ, ic, id, ie, ig, ih, eK, ii, eL int32
	var eM, ij, bQ, ik, eN, il, im, aT, in, dh, di, eO, io, bR, ar, aU int32
	var bS, ip, eP, iq, ir, is, dj, it, bT, iu, eQ, iv, iw, aV, ix, eR int32
	var eS, K, aW, aX, aY, iy, bU, iz, iA, bV, iB, eT, iC, iD, ac, iE int32
	var bW, eU, dk, eV, eW, iF, iG, eX, eY, iH, bX, aZ, bY, bZ, iI, eZ int32
	var iJ, iK, iL, dl, iM, b0, iN, e0, iO, iP, a0, iQ, e1, e2, e3, b1 int32
	var b2, b3, iR, e4, dm, iS, e5, iT, iU, Q, iV, b4, e6, dn, e7, e8 int32
	var iW, iX, e9, fa, do, as, b5, iY, fb, iZ, i0, i1, i2, i3, dp, i4 int32
	var i5, i6, b6, b7, fc, i7, i8, i9, ja, jb, jc, jd, fd, je, jf, b8 int32
	var jg, jh, b9, ji, fe, jj, jk, dq, jl, ff, jm, jn, jo, jp, jq, jr int32
	var js, dr, jt, ju, jv, fg, jw, ca, jx, fh, jy, jz, a1, jA, fi, fj int32
	var fk, fl, fm, jB, fn, fo, fp, jC, jD, fq, fr, fs, ft, jE, fu, fv int32
	var fw, jF, jG, cb, fx, a2, cc, a3, ds, a4, cd, fy, ce, a5, jH, dt int32
	var cf, cg, ch, fz, du, dv, fA, ci, cj, ck, a6, cl, cm, cn, R, co int32
	var cp, at, ad, jI, cq, jJ, fB, cr, dw, cs, ct, jK, cu, dx, fC, jL int32
	var fD, fE, au, a7, a8, a9, ba, ae, bb, bc, av, bd, be, bf, jM, jN int32
	var dy, dz, jO, fF, jP, jQ, cv, jR, fG, fH, jS, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, jT, jU, jV, jW, jX, jY, I, jZ int32
	var j0, j1 int32
	_, _ = gr, jK
	L = 0
	fI = m.G1
	if fI == 2 {
		goto k
	}
	z = l0
	A = l1
	x = l2
	f = l3
	B = l4
	g = l5
	E = l6
	dA = L
	cw = L
	cx = L
	dB = L
	cy = L
	cz = L
	cA = L
	cB = L
l:
	f2 = m.G1
	if f2 == 2 {
		goto m
	}
	h = L
n:
	f9 = m.G1
	if f9 == 0 {
		goto o
	}
	cC = dA
	c = dB
p:
	ga = m.G1
	dE = 0
	if base.B2i32(ga == dE)|base.B2i32(h == dE) != 0 {
		goto q
	}
	N = cy
r:
	gd = m.G1
	if gd == 0 {
		goto s
	}
	cD = cC
	i = cx
	J = cA
	y = cB
t:
	gh = m.G1
	if gh == 0 {
		goto u
	}
	aF = cD
	W = cw
	d = N
	ag = cz
	e = J
v:
	gu = m.G1
	if gu == 0 {
		goto w
	}
	bq = aF
x:
	gw = m.G1
	if gw == 0 {
		goto y
	}
	br = bq
z:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	aG = br
B:
	gA = m.G1
	if gA == 0 {
		goto C
	}
	dV = W
	dW = i
	dX = ag
D:
	dY = aG
	dZ = dV
	d0 = dW
	cS = dX
E:
	gB = m.G1
	if gB == 0 {
		goto F
	}
	cT = dY
	bs = dZ
	aH = d0
G:
	gD = m.G1
	if gD == 0 {
		goto H
	}
	d3 = cT
	d4 = bs
	bt = cS
I:
	d5 = A
	aI = d3
	bu = d4
	cU = y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = m.G1
	if gE == 0 {
		goto K
	}
	bv = d5
L:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
N:
	gJ = m.G1
	if gJ == 0 {
		goto O
	}
	cV = bv
	d8 = aI
	d9 = bu
	ea = cU
P:
	gK = m.G1
	if gK == 0 {
		goto Q
	}
	ed = cV
	ee = d8
R:
	ef = ed
	by = ee
	cW = d9
	ah = bt
	ai = ea
S:
	gL = m.G1
	if gL == 0 {
		goto T
	}
	bz = ef
U:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 3) != 0 {
		goto V
	}
	aj = by
W:
	gP = m.G1
	if gP == 0 {
		goto X
	}
	ak = bz
	aJ = cW
	aK = aH
Y:
	gQ = m.G1
	if gQ == 0 {
		goto Z
	}
	c0 = aj
aa:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
	bA = c0
ac:
	gU = m.G1
	if gU == 0 {
		goto ad
	}
	eh = bA
ae:
	gV = m.G1
	if gV == 0 {
		goto af
	}
	c2 = eh
ag:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(h == 5) != 0 {
		goto ah
	}
	c3 = c2
ai:
	gZ = m.G1
	if gZ == 0 {
		goto aj
	}
ak:
	al = c3
e:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(h == 6) != 0 {
		goto al
	}
	aL = al
am:
	g3 = m.G1
	if g3 == 0 {
		goto an
	}
	X = ak
	bB = aL
	bC = aJ
	bD = aK
	T = ah
	U = ai
ao:
	g4 = m.G1
	if g4 != 0 {
		goto ap
	}
	bE = base.B2i32(E == 0)
aq:
	g5 = m.G1
	if g5 == 0 {
		goto ar
	}
	bF = bE
as:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(h == 7) != 0 {
		goto at
	}
	Y = bB
au:
	g9 = m.G1
	if g9 == 0 {
		goto av
	}
	Z = bF
	am = bC
	an = bD
aw:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 8) != 0 {
		goto ax
	}
ay:
	hc = m.G1
	if hc != 0 {
		goto az
	}
	ao = base.B2i32(uint32(x) < 16)
aA:
	hd = m.G1
	if hd == 0 {
		goto aB
	}
	c7 = Y
aC:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(h == 9) != 0 {
		goto aD
	}
	bG = c7
aE:
	hh = m.G1
	if hh == 0 {
		goto aF
	}
	em = bG
aG:
	hi = m.G1
	if hi == 0 {
		goto aH
	}
	c9 = em
aI:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 10) != 0 {
		goto aJ
	}
	da = c9
aK:
	hm = m.G1
	if hm == 0 {
		goto aL
	}
aM:
	ap = da
f:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(h == 11) != 0 {
		goto aN
	}
	aM = ap
aO:
	hq = m.G1
	if hq == 0 {
		goto aP
	}
	aN = ao
	eq = Z
	db = aM
	dc = am
	dd = an
aQ:
	hr = m.G1
	if hr != 0 {
		goto aR
	}
	bH = aN + 24
aS:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(h == 12) != 0 {
		goto aT
	}
aU:
	hu = m.G1
	if hu == 0 {
		goto b
	}
	aa = aN
	C = bH
	er = db
	aO = dc
	aP = dd
	F = T
	G = U
aV:
	hv = m.G1
	if hv == 0 {
		goto aW
	}
	aq = er
aX:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(h == 13) != 0 {
		goto aY
	}
aZ:
	hy = m.G1
	if hy != 0 {
		goto a0
	}
	H = base.B2i32(x&4 == 0)
a1:
	hz = m.G1
	if hz == 0 {
		goto a2
	}
	bI = x
a3:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 14) != 0 {
		goto a4
	}
	P = aq
a5:
	hD = m.G1
	if hD == 0 {
		goto a6
	}
	aQ = aa
	ab = bI
	bK = aO
	bL = aP
a7:
	hH = m.G1
	if aQ != 0 {
		goto a8
	}
	ez = 1
a9:
	if ez != 0 {
		goto ba
	}
	eG = aQ
	bM = P
	bN = bK
	bO = bL
bb:
	hM = m.G1
	if hM == 0 {
		goto bc
	}
	aS = eG
bd:
	hO = m.G1
	if aS != 0 {
		goto be
	}
	eH = 1
bf:
	if eH != 0 {
		goto bg
	}
	eM = aS
bh:
	ij = m.G1
	if ij == 0 {
		goto bi
	}
	bQ = eM
bj:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(h == 17) != 0 {
		goto bk
	}
	aT = bN
bl:
	in = m.G1
	if in == 0 {
		goto bm
	}
	bR = bQ
	ar = bM
	aU = aT
	bS = bO
bn:
	ip = m.G1
	if aU != 0 {
		goto bo
	}
	eP = 1
bp:
	if eP != 0 {
		goto bq
	}
	bT = aU
br:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(h == 19) != 0 {
		goto bs
	}
	aV = bT
bt:
	ix = m.G1
	if ix == 0 {
		goto bu
	}
	eS = bR
	K = ab
	aW = ar
	aX = aV
	aY = bS
bv:
	iy = m.G1
	if iy != 0 {
		goto bw
	}
	bU = base.B2i32(uint32(K) < 16)
bx:
	iz = m.G1
	if iz == 0 {
		goto by
	}
	bV = bU
bz:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(h == 20) != 0 {
		goto bA
	}
	ac = aW
bB:
	iE = m.G1
	if iE == 0 {
		goto bC
	}
	bX = bV
	aZ = ac
	bY = aX
	bZ = aY
bD:
	iI = m.G1
	if aZ != 0 {
		goto bE
	}
	eZ = 1
bF:
	if eZ != 0 {
		goto bG
	}
	b0 = aZ
bH:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(h == 22) != 0 {
		goto bI
	}
	a0 = b0
bJ:
	iQ = m.G1
	if iQ == 0 {
		goto bK
	}
	e3 = bX
	b1 = a0
	b2 = bY
	b3 = bZ
bL:
	iR = m.G1
	if iR == 0 {
		goto bM
	}
	dm = e3
bN:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 23) != 0 {
		goto bO
	}
	Q = b1
bP:
	iV = m.G1
	if iV == 0 {
		goto bQ
	}
	do = dm
	as = b2
	b5 = b3
bR:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(h == 24) != 0 {
		goto bS
	}
	ca = do
bT:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(h == 25) != 0 {
		goto bU
	}
	a1 = Q
bV:
	jA = m.G1
	if jA == 0 {
		goto bW
	}
	fj = ca
	fk = a1
	fl = as
	fm = b5
bX:
	jB = m.G1
	if jB == 0 {
		goto bY
	}
	fq = fj
	fr = fk
	fs = fl
	ft = fm
bZ:
	jE = m.G1
	if jE == 0 {
		goto b0
	}
	cb = fq
	fx = K
	a2 = H
	cc = C
	a3 = fr
	ds = fs
	a4 = ft
	cd = d
	fy = F
	ce = e
	a5 = G
b1:
	jH = m.G1
	if jH == 0 {
		goto b2
	}
	ci = cb
	cj = fx
	ck = f
	a6 = a2
	cl = cc
	cm = a3
	cn = ds
	R = a4
	co = cd
	cp = fy
	at = ce
	ad = a5
g:
	jI = m.G1
	if jI == 0 {
		goto b3
	}
	fE = cm
b4:
	au = ci
	a7 = cj
	a8 = ck
	a9 = a6
	ba = cl
	ae = fE
	bb = cn
	bc = R
	av = co
	bd = cp
	be = at
	bf = ad
c:
	jM = m.G1
	if jM == 0 {
		goto b5
	}
	dy = au
	dz = bb
b6:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(h == 26) != 0 {
		goto b7
	}
	cv = ae
b8:
	jR = m.G1
	if jR == 0 {
		goto b9
	}
b:
	jS = m.G1
	if jS == 0 {
		goto ca
	}
cb:
	m.StepsLeft = b
	return
k:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 60
	fM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(D)))
	fO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fS = *(*int32)(unsafe.Add(a, uint32(D)+24))
	fT = *(*int32)(unsafe.Add(a, uint32(D)+28))
	fU = *(*int32)(unsafe.Add(a, uint32(D)+32))
	fV = *(*int32)(unsafe.Add(a, uint32(D)+36))
	fW = *(*int32)(unsafe.Add(a, uint32(D)+40))
	fX = *(*int32)(unsafe.Add(a, uint32(D)+44))
	fY = *(*int32)(unsafe.Add(a, uint32(D)+48))
	fZ = *(*int32)(unsafe.Add(a, uint32(D)+52))
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+56))
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	z = fN
	A = f1
	x = fO
	f = fP
	B = fQ
	g = fR
	E = fS
	dA = fT
	cw = fU
	cx = fV
	dB = fW
	cy = fX
	cz = fY
	cA = fZ
	cB = f0
	goto l
a:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = w
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(I))) = z
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = v
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 60
	m.StepsLeft = b
	return
m:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	h = f8
	goto n
o:
	dC = m.G0
	dD = dC - 144
	m.G0 = dD
	cC = dC
	c = dD
	goto p
q:
	m.StepsLeft = b - 1
	gb = Fn5518(m, z, A, g)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		j = A
		k = x
		l = f
		n = g
		o = E
		p = cC
		q = cw
		r = cx
		s = cy
		t = cz
		u = cA
		v = cB
		w = 0
		goto a
	}
	N = gb
	goto r
s:
	ge = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	gf = *(*int32)(unsafe.Add(a, uint32(A+8)))
	gg = *(*int32)(unsafe.Add(a, uint32(g+60)))
	cD = base.B2i32(N == 10)
	i = gf
	J = gg
	y = ge
	goto t
u:
	if cD == 0 {
		goto cc
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J+8)))
	O = *(*int32)(unsafe.Add(a, uint32(g+112)))
	dI = aB + O<<2
	gk = *(*int32)(unsafe.Add(a, uint32(dI)))
	if uint32(gk) <= uint32(i) {
		goto cd
	}
	dM = O - 8
	if uint32(O) < uint32(dM) {
		goto ce
	}
	cK = dM
cf:
	bk = O
	cL = dI - 4
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = base.B2i32(uint32(bk) <= uint32(cK))
	if uint32(bk) <= uint32(cK) {
		cN = gn
		goto h
	}
	cM = bk - 1
	dN = *(*int32)(unsafe.Add(a, uint32(cL)))
	gp = base.B2i32(uint32(i) < uint32(dN))
	if uint32(i) < uint32(dN) {
		bk = cM
		cL = cL - 4
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(g+112))) = cM
	aD = cM + y
	aE = gp
d:
	gt = *(*int32)(unsafe.Add(a, uint32(A+4)))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aF = dR
	W = base.B2i32(dR == 66)
	d = aD
	ag = aE
	e = gt
	goto v
cc:
	af = *(*int32)(unsafe.Add(a, uint32(J+8)))
	S = *(*int32)(unsafe.Add(a, uint32(g+112)))
	dF = af + S<<2
	gi = *(*int32)(unsafe.Add(a, uint32(dF)))
	if uint32(i) < uint32(gi) {
		cb = A
		fx = x
		a2 = g
		cc = E
		a3 = S
		ds = dF
		a4 = i
		cd = N
		fy = af
		ce = J
		a5 = y
		goto b1
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = S + 1
	if uint32(ax) < uint32(aw) {
		goto ch
	}
ci:
	au = A
	a7 = aw
	a8 = f
	a9 = g
	ba = E
	ae = S + y
	bb = ax
	bc = i
	av = N
	bd = af
	be = J
	bf = y
	goto c
cj:
	V = S + 9
	bg = base.B2i32(uint32(V) < uint32(aw))
	if uint32(V) < uint32(aw) {
		goto ck
	}
	bh = aw
cl:
	if uint32(bh) <= uint32(ax) {
		ci = A
		cj = bh
		ck = V
		a6 = g
		cl = bg
		cm = S
		cn = ax
		R = i
		co = N
		cp = af
		at = J
		ad = y
		goto g
	}
	bi = bh - 1
	ay = S
	az = af + S<<2 + 4
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(i) < uint32(aA) {
		goto cn
	}
	if i == aA {
		goto co
	}
	dH = az + 4
	cE = ay + 1
	if cE != bi {
		ay = cE
		az = dH
		goto cm
	}
	ci = A
	cj = bi
	ck = V
	a6 = g
	cl = bg
	cm = cE
	cn = dH
	R = i
	co = N
	cp = aA
	at = J
	ad = y
	goto g
ch:
	gj = *(*int32)(unsafe.Add(a, uint32(af+ax<<2)))
	if uint32(gj) <= uint32(i) {
		goto cj
	}
	goto ci
ck:
	bh = V
	goto cl
cn:
	*(*int32)(unsafe.Add(a, uint32(g+112))) = ay
	au = A
	a7 = bi
	a8 = V
	a9 = g
	ba = bg
	ae = ay + y
	bb = az
	bc = i
	av = N
	bd = aA
	be = J
	bf = y
	goto c
co:
	dG = ay + 1
	*(*int32)(unsafe.Add(a, uint32(g+112))) = dG
	au = A
	a7 = bi
	a8 = V
	a9 = g
	ba = bg
	ae = dG + y
	bb = az
	bc = i
	av = N
	bd = aA
	be = J
	bf = y
	goto c
h:
	bl = c + 128
	gq = *(*int32)(unsafe.Add(a, uint32(J)))
	dO = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bm = 0
	cO = gq - 1
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(uint32(cO-bm)>>1) + bm
	bo = *(*int32)(unsafe.Add(a, uint32(dO+bn<<2)))
	if i == bo {
		goto cq
	}
	gr = base.B2i32(uint32(bo) < uint32(i))
	if uint32(bo) < uint32(i) {
		goto cr
	}
	bp = bm
cs:
	if uint32(bo) < uint32(i) {
		goto ct
	}
	cP = bn - 1
cu:
	if uint32(bp) <= uint32(cP) {
		bm = bp
		cO = cP
		goto cp
	}
	dP = bp - 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dP + y
	gs = *(*int32)(unsafe.Add(a, uint32(dO+dP<<2)))
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = i - gs
cv:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(g+112))) = dQ - y
	aD = dQ
	aE = cN
	goto d
cd:
	cF = O + 1
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cF) < uint32(cG) {
		goto cw
	}
cx:
	aD = O + y
	aE = aB
	goto d
cy:
	dJ = O + 9
	if uint32(dJ) < uint32(cG) {
		goto cz
	}
	bj = cG
cA:
	if uint32(bj) <= uint32(cF) {
		cN = aB
		goto h
	}
	aC = O
	cH = aB + O<<2 + 4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if uint32(i) < uint32(cI) {
		goto cC
	}
	dK = base.B2i32(i != cI)
	if dK == 0 {
		goto cD
	}
	cJ = aC + 1
	gm = base.B2i32(bj-1 != cJ)
	if bj-1 != cJ {
		aC = cJ
		cH = cH + 4
		goto cB
	}
	cN = gm
	goto h
cw:
	gl = *(*int32)(unsafe.Add(a, uint32(cF<<2+aB)))
	if uint32(gl) <= uint32(i) {
		goto cy
	}
	goto cx
cz:
	bj = dJ
	goto cA
cC:
	*(*int32)(unsafe.Add(a, uint32(g+112))) = aC
	aD = aC + y
	aE = cI
	goto d
cD:
	dL = aC + 1
	*(*int32)(unsafe.Add(a, uint32(g+112))) = dL
	aD = dL + y
	aE = dK
	goto d
ce:
	cK = 0
	goto cf
cq:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = y + bn
	goto cv
cr:
	bp = bn + 1
	goto cs
ct:
	cP = cO
	goto cu
w:
	if W != 0 {
		X = A
		bB = aF
		bC = W
		bD = i
		T = ag
		U = y
		goto ao
	}
	gv = base.B2i32(aF != 6)
	if aF != 6 {
		aa = A
		C = E
		er = gv
		aO = W
		aP = i
		F = ag
		G = y
		goto aV
	}
	bq = base.B2i32(E == 0)
	goto x
y:
	if bq != 0 {
		dY = bq
		dZ = W
		d0 = i
		cS = ag
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3
	br = c + 80
	goto z
A:
	cQ = 1
	m.StepsLeft = b - 1
	gy = Fn5308(m, z, d, e, 16, cQ, br)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == cQ {
		j = A
		k = x
		l = f
		n = g
		o = E
		p = br
		q = W
		r = i
		s = d
		t = ag
		u = e
		v = y
		w = cQ
		goto a
	}
	aG = gy
	goto B
C:
	dS = aG + 8
	dT = B + 12
	cR = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = cR
	*(*int32)(unsafe.Add(a, uint32(dT))) = aG
	dU = cR + 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = aG
	dV = dU
	dW = cR
	dX = dS
	goto D
F:
	d1 = A + 16
	gC = *(*int32)(unsafe.Add(a, uint32(d1)))
	cT = 1
	bs = base.B2i32(gC == 0)
	aH = d1
	goto G
H:
	if bs != 0 {
		ef = A
		by = cT
		cW = bs
		ah = cS
		ai = y
		goto S
	}
	d2 = 0
	d3 = d2
	d4 = d2
	bt = A + 20
	goto I
K:
	gF = *(*int32)(unsafe.Add(a, uint32(bt)))
	gG = *(*int32)(unsafe.Add(a, uint32(aI+gF)))
	bv = gG
	goto L
M:
	m.StepsLeft = b - 1
	Fn5495(m, z, bv, x, f, B, g, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		j = bv
		k = x
		l = f
		n = g
		o = E
		p = aI
		q = bu
		r = aH
		s = d
		t = bt
		u = e
		v = cU
		w = 2
		goto a
	}
	goto N
O:
	d6 = aI + 4
	bw = *(*int32)(unsafe.Add(a, uint32(aH)))
	bx = bu + 1
	d7 = base.B2i32(uint32(bx) < uint32(bw))
	if uint32(bx) < uint32(bw) {
		d5 = bw
		aI = d6
		bu = bx
		cU = d7
		goto J
	}
	cV = bw
	d8 = d6
	d9 = bx
	ea = d7
	goto P
Q:
	eb = 1
	ec = cV << (uint(eb) % 32)
	ed = ec
	ee = ec | eb
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = by
	bz = c - -64
	goto U
V:
	eg = 1
	m.StepsLeft = b - 1
	gN = Fn5308(m, z, d, e, 45, eg, bz)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == eg {
		j = bz
		k = x
		l = f
		n = g
		o = E
		p = by
		q = cW
		r = aH
		s = d
		t = ah
		u = e
		v = ai
		w = 3
		goto a
	}
	aj = gN
	goto W
X:
	cX = B + 12
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = cY
	*(*int32)(unsafe.Add(a, uint32(cX))) = aj
	*(*int32)(unsafe.Add(a, uint32(cY+4))) = aj
	if E == 0 {
		goto b
	}
	ak = base.B2i32(uint32(x) < 16)
	aJ = cX
	aK = cY
	goto Y
Z:
	if ak != 0 {
		eh = aj
		goto ae
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[56]))
	if cZ != 0 {
		al = cZ
		goto e
	}
	c0 = cZ
	goto aa
ab:
	m.StepsLeft = b - 1
	gS = Fn7829(m, 16779571, 19)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		j = ak
		k = x
		l = f
		n = g
		o = E
		p = c0
		q = aJ
		r = aK
		s = d
		t = ah
		u = e
		v = ai
		w = 4
		goto a
	}
	bA = gS
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[56])) = bA
	al = bA
	goto e
af:
	c1 = *(*int32)(unsafe.Add(a, _consts[57]))
	if c1 != 0 {
		al = c1
		goto e
	}
	c2 = c1
	goto ag
ah:
	m.StepsLeft = b - 1
	gX = Fn7829(m, 16881220, 14)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		j = ak
		k = x
		l = f
		n = g
		o = E
		p = c2
		q = aJ
		r = aK
		s = d
		t = ah
		u = e
		v = ai
		w = 5
		goto a
	}
	c3 = gX
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[57])) = c3
	goto ak
al:
	ei = 0
	m.StepsLeft = b - 1
	g1 = Fn5346(m, z, d, e, al, 3, ei, 33, ei)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		j = ak
		k = x
		l = f
		n = g
		o = E
		p = al
		q = aJ
		r = aK
		s = d
		t = ah
		u = e
		v = ai
		w = 6
		goto a
	}
	aL = g1
	goto am
an:
	ej = B + 12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = ek
	*(*int32)(unsafe.Add(a, uint32(ej))) = aL
	*(*int32)(unsafe.Add(a, uint32(ek+4))) = aL
	goto b
ap:
	bE = E
	goto aq
ar:
	if bE != 0 {
		aN = X
		eq = bE
		db = bB
		dc = bC
		dd = bD
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 3
	bF = c + 96
	goto as
at:
	el = 1
	m.StepsLeft = b - 1
	g7 = Fn5308(m, z, d, e, 16, el, bF)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == el {
		j = X
		k = x
		l = f
		n = g
		o = bF
		p = bB
		q = bC
		r = bD
		s = d
		t = T
		u = e
		v = U
		w = 7
		goto a
	}
	Y = g7
	goto au
av:
	c4 = B + 12
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = c5
	*(*int32)(unsafe.Add(a, uint32(c4))) = Y
	*(*int32)(unsafe.Add(a, uint32(c5+4))) = Y
	Z = X + 24
	am = c4
	an = c5
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5361(m, z, X, Z, x, f, 0, B, g)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		j = X
		k = x
		l = f
		n = g
		o = Z
		p = Y
		q = am
		r = an
		s = d
		t = T
		u = e
		v = U
		w = 8
		goto a
	}
	goto ay
az:
	ao = X
	goto aA
aB:
	if ao != 0 {
		em = Y
		goto aG
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c6 != 0 {
		ap = c6
		goto f
	}
	c7 = c6
	goto aC
aD:
	m.StepsLeft = b - 1
	hf = Fn7829(m, 16779571, 19)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		j = ao
		k = x
		l = f
		n = g
		o = Z
		p = c7
		q = am
		r = an
		s = d
		t = T
		u = e
		v = U
		w = 9
		goto a
	}
	bG = hf
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[58])) = bG
	ap = bG
	goto f
aH:
	c8 = *(*int32)(unsafe.Add(a, _consts[59]))
	if c8 != 0 {
		ap = c8
		goto f
	}
	c9 = c8
	goto aI
aJ:
	m.StepsLeft = b - 1
	hk = Fn7829(m, 16881220, 14)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = ao
		k = x
		l = f
		n = g
		o = Z
		p = c9
		q = am
		r = an
		s = d
		t = T
		u = e
		v = U
		w = 10
		goto a
	}
	da = hk
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[59])) = da
	goto aM
aN:
	en = 0
	m.StepsLeft = b - 1
	ho = Fn5346(m, z, d, e, ap, 3, en, 33, en)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		j = ao
		k = x
		l = f
		n = g
		o = Z
		p = ap
		q = am
		r = an
		s = d
		t = T
		u = e
		v = U
		w = 11
		goto a
	}
	aM = ho
	goto aO
aP:
	eo = B + 12
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = ep
	*(*int32)(unsafe.Add(a, uint32(eo))) = aM
	*(*int32)(unsafe.Add(a, uint32(ep+4))) = aM
	goto b
aR:
	bH = eq
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5361(m, z, aN, bH, x, f, 0, B, g)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		j = aN
		k = x
		l = f
		n = g
		o = bH
		p = db
		q = dc
		r = dd
		s = d
		t = T
		u = e
		v = U
		w = 12
		goto a
	}
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
	es = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = es
	aq = es
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5335(m, z, aa, aq, 0, g)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		j = aa
		k = x
		l = f
		n = g
		o = C
		p = aq
		q = aO
		r = aP
		s = d
		t = F
		u = e
		v = G
		w = 13
		goto a
	}
	goto aZ
a0:
	H = g
	goto a1
a2:
	if H != 0 {
		eS = aa
		K = x
		aW = aq
		aX = aO
		aY = aP
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 3
	bI = c + 48
	goto a3
a4:
	et = 1
	m.StepsLeft = b - 1
	hB = Fn5308(m, z, d, e, 16, et, bI)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == et {
		j = aa
		k = bI
		l = f
		n = H
		o = C
		p = aq
		q = aO
		r = aP
		s = d
		t = F
		u = e
		v = G
		w = 14
		goto a
	}
	P = hB
	goto a5
a6:
	bJ = B + 12
	eu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(eu+4))) = P
	*(*int32)(unsafe.Add(a, uint32(P+8))) = eu
	*(*int32)(unsafe.Add(a, uint32(bJ))) = P
	de = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ev = 0
	ew = base.B2i32(de == ev)
	if ew == ev {
		goto cE
	}
	ey = ew
cF:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aQ = base.B2i32(hG != 86)
	ab = ey
	bK = bJ
	bL = de
	goto a7
cE:
	*(*int32)(unsafe.Add(a, uint32(P+4))) = de
	hE = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ex = hF + 8
	*(*int32)(unsafe.Add(a, uint32(ex))) = P
	ey = ex
	goto cF
a8:
	ez = hH
	goto a9
ba:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(h == 15) != 0 {
		goto cG
	}
	aR = P
cH:
	hL = m.G1
	if hL == 0 {
		goto cI
	}
	eD = aQ
	eE = bK
	eF = bL
cJ:
	eG = eD
	bM = aR
	bN = eE
	bO = eF
	goto bb
cG:
	eA = 1
	eB = 0
	m.StepsLeft = b - 1
	hJ = Fn5346(m, z, d, e, 133, eA, eB, 33, eB)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == eA {
		j = aQ
		k = ab
		l = f
		n = H
		o = C
		p = P
		q = bK
		r = bL
		s = d
		t = F
		u = e
		v = G
		w = 15
		goto a
	}
	aR = hJ
	goto cH
cI:
	df = B + 12
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = dg
	*(*int32)(unsafe.Add(a, uint32(df))) = aR
	eC = dg + 4
	*(*int32)(unsafe.Add(a, uint32(eC))) = aR
	eD = eC
	eE = df
	eF = dg
	goto cJ
bc:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aS = hN & 1
	goto bd
be:
	eH = hO
	goto bf
bg:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(h == 16) != 0 {
		goto cK
	}
	eL = aS
cL:
	eM = eL
	goto bh
cK:
	hQ = m.G1
	if hQ == 2 {
		goto cM
	}
	bP = f
cN:
	hX = m.G1
	hY = m.G1
	if hY == 2 {
		goto cO
	}
	eI = 0
cP:
	if base.B2i32(hX == 0)|base.B2i32(eI == 0) != 0 {
		goto cQ
	}
cR:
	h6 = m.G1
	if h6 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ii = m.G1
	if ii == 1 {
		j = aS
		k = ab
		l = f
		n = H
		o = C
		p = bM
		q = bN
		r = bO
		s = d
		t = F
		u = e
		v = G
		w = 16
		goto a
	}
	eL = eK
	goto cL
cM:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bP = hW
	goto cN
cT:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	eJ = 4
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + eJ
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bP
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + eJ
	eK = 0
	goto i
cO:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	eI = h4
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn6521(m, bP)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto cT
	}
	goto cR
cS:
	eK = bP
	goto i
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	bQ = c + 32
	goto bj
bk:
	eN = 1
	m.StepsLeft = b - 1
	il = Fn5308(m, z, d, e, 7, eN, bQ)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == eN {
		j = bQ
		k = ab
		l = f
		n = H
		o = C
		p = bM
		q = bN
		r = bO
		s = d
		t = F
		u = e
		v = G
		w = 17
		goto a
	}
	aT = il
	goto bl
bm:
	dh = B + 12
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = di
	*(*int32)(unsafe.Add(a, uint32(dh))) = aT
	eO = di + 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = aT
	io = *(*int32)(unsafe.Add(a, _consts[60]))
	bR = eO
	ar = dh
	aU = io
	bS = di
	goto bn
bo:
	eP = ip
	goto bp
bq:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(h == 18) != 0 {
		goto cU
	}
	dj = aU
cV:
	it = m.G1
	if it == 0 {
		goto cW
	}
cX:
	bT = dj
	goto br
cU:
	m.StepsLeft = b - 1
	ir = Fn7829(m, 16881203, 16)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		j = bR
		k = ab
		l = f
		n = H
		o = C
		p = ar
		q = aU
		r = bS
		s = d
		t = F
		u = e
		v = G
		w = 18
		goto a
	}
	dj = ir
	goto cV
cW:
	*(*int32)(unsafe.Add(a, _consts[60])) = dj
	goto cX
bs:
	eQ = 0
	m.StepsLeft = b - 1
	iv = Fn5346(m, z, d, e, bT, 5, eQ, 33, eQ)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		j = bR
		k = ab
		l = f
		n = H
		o = C
		p = ar
		q = bT
		r = bS
		s = d
		t = F
		u = e
		v = G
		w = 19
		goto a
	}
	aV = iv
	goto bt
bu:
	eR = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = eR
	*(*int32)(unsafe.Add(a, uint32(ar))) = aV
	*(*int32)(unsafe.Add(a, uint32(eR+4))) = aV
	goto b
bw:
	bU = eS
	goto bx
by:
	if bU != 0 {
		e3 = bU
		b1 = aW
		b2 = aX
		b3 = aY
		goto bL
	}
	iA = base.B2i32(C == 0)
	if C == 0 {
		fj = iA
		fk = aW
		fl = aX
		fm = aY
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3
	bV = c + 16
	goto bz
bA:
	eT = 1
	m.StepsLeft = b - 1
	iC = Fn5308(m, z, d, e, 16, eT, bV)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == eT {
		j = bV
		k = K
		l = f
		n = H
		o = C
		p = aW
		q = aX
		r = aY
		s = d
		t = F
		u = e
		v = G
		w = 20
		goto a
	}
	ac = iC
	goto bB
bC:
	bW = B + 12
	eU = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(eU+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = eU
	*(*int32)(unsafe.Add(a, uint32(bW))) = ac
	dk = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eV = 0
	eW = base.B2i32(dk == eV)
	if eW == eV {
		goto cY
	}
	eY = eW
cZ:
	iH = *(*int32)(unsafe.Add(a, _consts[61]))
	bX = eY
	aZ = iH
	bY = bW
	bZ = dk
	goto bD
cY:
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = dk
	iF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(bW))) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eX = iG + 8
	*(*int32)(unsafe.Add(a, uint32(eX))) = ac
	eY = eX
	goto cZ
bE:
	eZ = iI
	goto bF
bG:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(h == 21) != 0 {
		goto c0
	}
	dl = aZ
c1:
	iM = m.G1
	if iM == 0 {
		goto c2
	}
c3:
	b0 = dl
	goto bH
c0:
	m.StepsLeft = b - 1
	iK = Fn7829(m, 16779571, 19)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = bX
		k = K
		l = f
		n = H
		o = C
		p = aZ
		q = bY
		r = bZ
		s = d
		t = F
		u = e
		v = G
		w = 21
		goto a
	}
	dl = iK
	goto c1
c2:
	*(*int32)(unsafe.Add(a, _consts[61])) = dl
	goto c3
bI:
	e0 = 0
	m.StepsLeft = b - 1
	iO = Fn5346(m, z, d, e, b0, 3, e0, 33, e0)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		j = bX
		k = K
		l = f
		n = H
		o = C
		p = b0
		q = bY
		r = bZ
		s = d
		t = F
		u = e
		v = G
		w = 22
		goto a
	}
	a0 = iO
	goto bJ
bK:
	e1 = B + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = e2
	*(*int32)(unsafe.Add(a, uint32(e1))) = a0
	*(*int32)(unsafe.Add(a, uint32(e2+4))) = a0
	goto b
bM:
	if uint32(K) < 8 {
		goto b
	}
	e4 = base.B2i32(C == 0)
	if C == 0 {
		fq = e4
		fr = b1
		fs = b2
		ft = b3
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	dm = e4
	goto bN
bO:
	e5 = 1
	m.StepsLeft = b - 1
	iT = Fn5308(m, z, d, e, 16, e5, c)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == e5 {
		j = dm
		k = K
		l = f
		n = H
		o = C
		p = b1
		q = b2
		r = b3
		s = d
		t = F
		u = e
		v = G
		w = 23
		goto a
	}
	Q = iT
	goto bP
bQ:
	b4 = B + 12
	e6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(e6+4))) = Q
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = e6
	*(*int32)(unsafe.Add(a, uint32(b4))) = Q
	dn = *(*int32)(unsafe.Add(a, uint32(c)+132))
	e7 = 0
	e8 = base.B2i32(dn == e7)
	if e8 == e7 {
		goto c4
	}
	fa = e8
c5:
	do = fa
	as = b4
	b5 = dn
	goto bR
c4:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = dn
	iW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b4))) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(c)+132))
	e9 = iX + 8
	*(*int32)(unsafe.Add(a, uint32(e9))) = Q
	fa = e9
	goto c5
bS:
	fb = 0
	iZ = m.G1
	if iZ == 2 {
		goto c6
	}
	b6 = 18725640
	b7 = 16881220
	fc = fb
c7:
	i7 = m.G1
	if i7 == 2 {
		goto c8
	}
	fd = fb
c9:
	je = m.G1
	if je == 0 {
		goto da
	}
	b8 = fc
db:
	jg = m.G1
	if jg == 0 {
		goto dc
	}
	b9 = b8
dd:
	ji = m.G1
	fe = 0
	if base.B2i32(ji == fe)|base.B2i32(fd == fe) != 0 {
		goto de
	}
	dq = b9
df:
	jl = m.G1
	if jl == 0 {
		goto dg
	}
dh:
	ff = dq
di:
	jm = m.G1
	if jm == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jw = m.G1
	if jw == 1 {
		j = do
		k = K
		l = f
		n = H
		o = C
		p = Q
		q = as
		r = b5
		s = d
		t = F
		u = e
		v = G
		w = 24
		goto a
	}
	ca = fg
	goto bT
c6:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 12
	i3 = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	i5 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	b6 = i4
	b7 = i5
	fc = i6
	goto c7
dk:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = 0
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = b6
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = b9
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 12
	fg = 0
	goto j
c8:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	fd = jd
	goto c9
da:
	jf = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = jf
	goto db
dc:
	if b8 != 0 {
		ff = b8
		goto di
	}
	m.StepsLeft = b - 1
	jh = Fn9743(m, b7)
	a = m.M
	b = m.StepsLeft
	b9 = jh
	goto dd
de:
	m.StepsLeft = b - 1
	jj = Fn7829(m, b7, b9)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto dk
	}
	dq = jj
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(b6))) = dq
	goto dh
dj:
	fg = ff
	goto j
bU:
	fh = 0
	m.StepsLeft = b - 1
	jy = Fn5346(m, z, d, e, ca, 3, fh, 33, fh)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		j = ca
		k = K
		l = f
		n = H
		o = C
		p = Q
		q = as
		r = b5
		s = d
		t = F
		u = e
		v = G
		w = 25
		goto a
	}
	a1 = jy
	goto bV
bW:
	fi = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(a1+8))) = fi
	*(*int32)(unsafe.Add(a, uint32(as))) = a1
	*(*int32)(unsafe.Add(a, uint32(fi+4))) = a1
	goto b
bY:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if fn == 0 {
		goto b
	}
	fo = B + 12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp+4))) = fn
	jC = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(fo))) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(jD+8))) = fp
	goto b
b0:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if fu == 0 {
		goto b
	}
	fv = B + 12
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw+4))) = fu
	jF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(fv))) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(jG+8))) = fw
	goto b
b2:
	dt = a3 - 8
	if uint32(a3) < uint32(dt) {
		goto dl
	}
	cf = dt
dm:
	cg = a3
	ch = ds - 4
	fz = dt
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cg) <= uint32(cf) {
		ci = cb
		cj = cf
		ck = f
		a6 = a2
		cl = cc
		cm = cg
		cn = ch
		R = a4
		co = cd
		cp = fz
		at = ce
		ad = a5
		goto g
	}
	du = cg - 1
	dv = *(*int32)(unsafe.Add(a, uint32(ch)))
	fA = ch - 4
	if uint32(a4) < uint32(dv) {
		cg = du
		ch = fA
		fz = dv
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(a2+112))) = du
	au = cb
	a7 = cf
	a8 = f
	a9 = a2
	ba = cc
	ae = du + a5
	bb = fA
	bc = a4
	av = cd
	bd = dv
	be = ce
	bf = a5
	goto c
dl:
	cf = 0
	goto dm
b3:
	cq = c + 128
	jJ = *(*int32)(unsafe.Add(a, uint32(at)))
	fB = *(*int32)(unsafe.Add(a, uint32(at+8)))
	cr = 0
	dw = jJ - 1
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = int32(uint32(dw-cr)>>1) + cr
	ct = *(*int32)(unsafe.Add(a, uint32(fB+cs<<2)))
	if R == ct {
		goto dp
	}
	jK = base.B2i32(uint32(ct) < uint32(R))
	if uint32(ct) < uint32(R) {
		goto dq
	}
	cu = cr
dr:
	if uint32(ct) < uint32(R) {
		goto ds
	}
	dx = cs - 1
dt:
	if uint32(cu) <= uint32(dx) {
		cr = cu
		dw = dx
		goto do
	}
	fC = cu - 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fC + ad
	jL = *(*int32)(unsafe.Add(a, uint32(fB+fC<<2)))
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = R - jL
du:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(a6+112))) = fD - ad
	fE = fD
	goto b4
dp:
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(cq))) = ad + cs
	goto du
dq:
	cu = cs + 1
	goto dr
ds:
	dx = dw
	goto dt
b5:
	jN = *(*int32)(unsafe.Add(a, uint32(au+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = av
	dy = c + 112
	dz = jN
	goto b6
b7:
	fF = 1
	m.StepsLeft = b - 1
	jP = Fn5308(m, z, ae, dz, 7, fF, dy)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == fF {
		j = dy
		k = a7
		l = a8
		n = a9
		o = ba
		p = ae
		q = dz
		r = bc
		s = av
		t = bd
		u = be
		v = bf
		w = 26
		goto a
	}
	cv = jP
	goto b8
b9:
	fG = B + 12
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(cv+8))) = fH
	*(*int32)(unsafe.Add(a, uint32(fG))) = cv
	*(*int32)(unsafe.Add(a, uint32(fH+4))) = cv
	goto b
ca:
	m.G0 = c + 144
	goto cb
}
func Fn6387(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, jK, jL, jM, jN, jO, F, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, c, fV, aZ, a0, K, P, a1, fW, at, I, au int32
	var x, av, w, j3, j4, j5, j6, j7, j8, j9, g, ka, kb, fX, bN, C int32
	var kc, fY, fZ, kd, f0, f1, bO, bP, d5, ke, a2, f2, d6, d7, d8, kf int32
	var f3, kg, kh, f4, f5, ki, f6, f7, kj, bQ, f8, bR, f9, d9, ea, ga int32
	var bS, gb, kk, bT, eb, bU, d, e, z, f, kl, ec, km, gc, kn, ko int32
	var kp, gd, kq, aw, bV, bW, kr, ks, ge, kt, Q, ku, kv, bX, kw, ed int32
	var gf, ee, kx, ef, ky, kz, kA, kB, kC, gg, kD, kE, gh, gi, kF, kG int32
	var kH, kI, kJ, kK, kL, gj, kM, kN, gk, kO, bY, bZ, kP, kQ, gl, b0 int32
	var kR, gm, kS, kT, gn, eg, kU, kV, kW, kX, kY, kZ, k0, gp, k1, k2 int32
	var k3, gq, k4, X, k5, k6, gr, k7, gs, ax, b1, k8, b2, k9, la, b3 int32
	var a3, a4, lb, lc, ld, b4, le, gt, lf, gu, gv, ay, b5, b6, b7, gw int32
	var lg, gx, b8, b9, ca, cb, cc, lh, li, lj, eh, ei, T, ej, ah, G int32
	var lk, gy, cd, al, a5, ll, ce, lm, az, ln, cf, gz, gA, gB, gC, gD int32
	var a6, Y, a7, ek, lo, cg, lp, el, em, gE, gF, en, aA, lq, eo, lr int32
	var ls, lt, lu, lv, gG, lw, lx, gH, gI, ly, lz, lA, lB, lC, lD, lE int32
	var gJ, lF, lG, gK, lH, ch, ci, lI, lJ, gL, cj, lK, gM, lL, lM, gN int32
	var ep, lN, lO, lP, lQ, lR, lS, lT, gO, lU, lV, lW, gP, lX, Z, lY int32
	var lZ, gQ, l1, gR, aB, ck, l2, cl, l3, l4, cm, a8, a9, l5, l6, l7 int32
	var cn, l8, gS, l9, gT, gU, aC, co, cp, cq, gV, ma, gW, eq, er, aD int32
	var cr, cs, mb, am, an, mc, ai, md, gX, gY, gZ, es, et, eu, ev, ew int32
	var me, ba, bb, aj, R, L, mf, g0, g1, mg, mh, aE, ct, mi, g2, mj int32
	var mk, ml, mm, mn, g3, mo, mp, cu, g4, mq, mr, ms, mt, mu, mv, mw int32
	var ex, mx, my, bc, mz, g5, mA, g6, mB, mC, ey, mD, ez, mE, mF, g7 int32
	var mG, g8, mH, g9, ha, mI, mJ, mK, mL, mM, mN, hb, mO, mP, mQ, hc int32
	var mR, ao, mS, mT, mU, cv, mV, mW, hd, mX, cw, U, mY, eA, he, eB int32
	var mZ, eC, m0, m1, m2, m3, m4, hf, m5, m6, hg, hh, m7, m8, m9, na int32
	var nb, nc, nd, hi, ne, nf, hj, ng, cx, cy, nh, ni, hk, cz, nj, hl int32
	var nk, nl, hm, eD, nm, nn, no, np, nq, nr, ns, hn, nt, nu, nv, ho int32
	var nw, aa, nx, ny, hp, nz, hq, aF, cA, nA, cB, nB, nC, cC, bd, be int32
	var nD, nE, nF, cD, nG, hr, nH, hs, ht, aG, cE, cF, cG, hu, nI, hv int32
	var eE, cH, cI, cJ, cK, nJ, hw, nK, eF, hx, ap, cL, eG, nL, cM, hy int32
	var nM, aH, ab, hz, hA, hB, nN, hC, aI, bf, bg, bh, nO, N, cN, eH int32
	var bi, aJ, nP, hD, eI, nQ, eJ, nR, nS, nT, nU, nV, hE, nW, nX, hF int32
	var hG, nY, nZ, n0, n1, n2, n3, n4, hH, n5, n6, hI, n7, cO, cP, n8 int32
	var n9, hJ, cQ, oa, hK, ob, oc, hL, eK, od, oe, of, og, oh, oi, oj int32
	var hM, ok, ol, om, hN, on, ac, oo, op, oq, or, hO, aK, cR, os, cS int32
	var ot, ou, cT, bj, bk, ov, ow, ox, cU, oy, hP, oz, hQ, hR, cV, aL int32
	var cW, cX, oA, hS, hT, hU, hV, eL, bl, aM, aq, cY, oB, hW, oC, cZ int32
	var V, oD, eM, hX, eN, oE, eO, oF, oG, oH, oI, oJ, hY, oK, oL, hZ int32
	var h0, oM, oN, oO, oP, oQ, oR, oS, h1, oT, oU, h2, oV, c0, c1, oW int32
	var oX, h3, c2, oY, h4, oZ, o0, h5, eP, o1, o2, o3, o4, o5, o6, o7 int32
	var h6, o8, o9, pa, h7, pb, ad, pc, pd, h8, pe, h9, aN, c3, pf, c4 int32
	var pg, ph, c5, bm, bn, pi, pj, pk, c6, pl, ia, pm, ib, ic, aO, c7 int32
	var c8, c9, id, pn, ie, eQ, eR, eS, eT, da, po, ig, pp, ih, ii, aP int32
	var aQ, aR, aS, aT, pq, ij, db, eU, aU, dc, dd, eV, pr, ps, pt, pu int32
	var de, df, B, bo, pv, ik, pw, il, im, px, py, dg, eW, pz, dh, eX int32
	var pA, pB, pC, pD, pE, pF, pG, pH, eY, pI, pJ, pK, pL, pM, pN, pO int32
	var in, pP, pQ, di, pR, io, pS, ip, iq, pT, pU, pV, pW, pX, pY, pZ int32
	var p0, ir, p1, p2, p3, p4, p5, is, p6, it, dj, dk, A, p7, D, eZ int32
	var e0, dl, bp, bq, e1, p8, iu, p9, qa, qb, qc, qd, e2, qe, qf, qg int32
	var e3, dm, iv, qh, dn, qi, qj, qk, ql, qm, qn, qo, qp, iw, ix, qq int32
	var qr, do, qs, iy, qt, iz, e4, qu, qv, qw, qx, qy, qz, e5, qA, qB int32
	var qC, iA, qD, y, qE, e6, e7, qF, dp, e8, J, qG, iB, iC, S, iD int32
	var ak, qH, iE, br, dq, qI, qJ, dr, qK, e9, qL, qM, qN, qO, qP, ds int32
	var qQ, qR, qS, qT, fa, dt, iF, iG, qU, qV, qW, qX, qY, qZ, q0, iH int32
	var q1, q2, fb, fc, du, q3, iI, q4, q5, iJ, q6, q7, iK, q8, q9, ra int32
	var rb, rc, rd, dv, re, rf, rg, iL, rh, ar, ri, iM, dw, rj, fd, rk int32
	var rl, rm, rn, ro, iN, rp, rq, W, dx, rr, rs, rt, ru, rv, rw, rx int32
	var iO, ry, iP, fe, iQ, rz, rA, dy, rB, ff, rC, iR, rD, rE, iS, as int32
	var rF, rG, rH, rI, rJ, rK, rL, iT, rM, rN, rO, iU, rP, dz, rQ, iV int32
	var rR, rS, rT, rU, rV, fg, rW, rX, rY, fh, dA, iW, rZ, dB, r0, r1 int32
	var r2, r3, r4, r5, r6, r7, iX, iY, r8, r9, dC, sa, iZ, sb, i0, fi int32
	var sc, sd, se, sf, sg, sh, fj, si, sj, sk, i1, sl, O, sm, sn, dD int32
	var i2, so, dE, dF, sp, sq, sr, dG, ss, i3, i4, dH, bs, bt, st, fk int32
	var fl, i5, i6, i7, i8, i9, ja, su, sv, jb, jc, dI, aV, dJ, sw, jd int32
	var je, sx, dK, ae, sy, fm, fn, jf, jg, fo, aW, sz, fp, sA, sB, sC int32
	var sD, sE, jh, sF, sG, ji, jj, sH, sI, sJ, sK, sL, sM, sN, jk, sO int32
	var sP, jl, sQ, dL, dM, sR, sS, jm, dN, sT, jn, sU, sV, jo, fq, sW int32
	var sX, sY, sZ, s0, s1, s2, jp, s3, s4, s5, jq, s6, af, s7, s8, jr int32
	var s9, js, aX, dO, ta, dP, tb, tc, dQ, bu, bv, td, te, tf, dR, tg int32
	var jt, th, ju, jv, aY, dS, dT, dU, jw, ti, jx, fr, dV, dW, dX, dY int32
	var tj, fs, ft, jy, jz, tk, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, tl, tm, tn, fu, dZ, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, to, jA, bI, fF, fG, d0, fH, d1, bJ, d2, d3, fI, fJ, fK, tp int32
	var fL, fM, tq, tr, jB, ag, jC, bK, ts, fN, fO, fP, jD, bL, d4, tt int32
	var jE, fQ, tu, jF, jG, fR, fS, fT, fU, jH, tv, jI, tw, tx, jJ, bM int32
	var ty, h, i, j, k, l, n, o, p, q, r, s, t, u, v, tz int32
	var tA, tB, tC, tD, tE, H, tF, tG, tH int32
	E = 0
	jK = m.G1
	if jK == 2 {
		goto ai
	}
	c = l0
	fV = E
	aZ = E
	a0 = E
	K = E
	P = E
	a1 = E
	fW = E
	at = E
	I = E
	au = E
	x = E
	av = E
	w = E
aj:
	j3 = m.G1
	if j3 == 2 {
		goto ak
	}
	g = E
al:
	ka = m.G1
	if ka == 0 {
		goto am
	}
	bN = fV
	C = fW
an:
	kc = m.G1
	if kc == 0 {
		goto ao
	}
	bO = bN
	bP = aZ
	d5 = a0
ap:
	ke = m.G1
	if ke == 0 {
		goto aq
	}
	d7 = d5
	d8 = a1
ar:
	kf = m.G1
	f3 = 0
	if base.B2i32(kf == f3)|base.B2i32(g == f3) != 0 {
		goto as
	}
at:
	kh = m.G1
	if kh == 0 {
		goto au
	}
	f4 = d7
	f5 = d8
av:
	ki = m.G1
	if ki == 0 {
		goto aw
	}
	bT = bO
	eb = bP
	bU = f4
	d = f5
	e = at
	z = au
	f = av
ax:
	kl = m.G1
	if kl == 0 {
		goto ay
	}
	aw = bT
	bV = eb
	bW = bU
az:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(g == 1) != 0 {
		goto aA
	}
	Q = bW
aB:
	ku = m.G1
	if ku == 0 {
		goto aC
	}
	bX = bV
aD:
	kw = m.G1
	if kw == 0 {
		goto aE
	}
	ee = bX
aF:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(g == 2) != 0 {
		goto aG
	}
	X = P
aH:
	k5 = m.G1
	if k5 == 0 {
		goto aI
	}
	ax = ee
	b1 = K
aJ:
	k8 = m.G1
	if k8 == 0 {
		goto aK
	}
	b3 = b1
	a3 = X
	a4 = I
aL:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(g == 3) != 0 {
		goto aM
	}
	b4 = b3
aN:
	le = m.G1
	if le == 0 {
		goto aO
	}
	gu = ax
	gv = b4
aP:
	ay = gu
	b5 = gv
	b6 = a3
	b7 = a4
i:
	if ay != 0 {
		goto aQ
	}
	gw = Q + 16
aR:
	lg = m.G1
	if lg != 0 {
		goto aS
	}
	gx = gw
aT:
	b8 = ay
	b9 = b5
	ca = b6
	cb = b7
	cc = gx
u:
	lh = m.G1
	if lh == 0 {
		goto aU
	}
	eh = aw
	ei = b8
	T = cc
	ej = b9
	ah = ca
	G = cb
v:
	lk = m.G1
	if lk == 0 {
		goto aV
	}
	cd = eh
	al = ei
	a5 = ej
aW:
	ll = m.G1
	if ll == 0 {
		goto aX
	}
	ce = cd
aY:
	lm = m.G1
	if lm == 0 {
		goto aZ
	}
	gB = ce
	gC = a5
a0:
	gD = gB
	a6 = al
	Y = T
	a7 = gC
	ek = ah
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = m.G1
	if lo != 0 {
		goto a2
	}
	cg = base.B2i32(a6&65536 == 0)
a3:
	lp = m.G1
	if lp == 0 {
		goto a4
	}
	en = cg
	aA = ek
a5:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(g == 4) != 0 {
		goto a6
	}
	Z = a6
a7:
	lY = m.G1
	if lY == 0 {
		goto a8
	}
	aB = en
	ck = a7
a9:
	l2 = m.G1
	if l2 == 0 {
		goto ba
	}
	cm = Z
	a8 = ck
	a9 = aA
bb:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(g == 5) != 0 {
		goto bc
	}
	cn = cm
bd:
	l8 = m.G1
	if l8 == 0 {
		goto be
	}
	gT = aB
	gU = cn
bf:
	aC = gT
	co = gU
	cp = a8
	cq = a9
j:
	if aC != 0 {
		goto bg
	}
	gV = Y + 16
bh:
	ma = m.G1
	if ma != 0 {
		goto bi
	}
	gW = gV
bj:
	eq = aC
	er = co
	aD = cp
	cr = cq
	cs = gW
w:
	mb = m.G1
	if mb == 0 {
		goto bk
	}
	es = eq
	et = er
	eu = cs
	ev = aD
	ew = cr
bl:
	me = m.G1
	if me == 0 {
		db = es
		eU = et
		aU = eu
		dc = ev
		dd = ew
		eV = G
		goto x
	}
	ba = es
	bb = et
	aj = eu
	R = ev
	L = ew
d:
	mf = m.G1
	if mf == 0 {
		goto bm
	}
	aE = ba
	ct = bb
bn:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(g == 6) != 0 {
		goto bo
	}
	ao = ct
bp:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(g == 7) != 0 {
		goto bq
	}
	cv = aj
br:
	mV = m.G1
	if mV == 0 {
		goto bs
	}
	cw = aE
	U = cv
bt:
	mY = m.G1
	if mY == 0 {
		goto bu
	}
	eB = cw
bv:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(g == 8) != 0 {
		goto bw
	}
	aa = ao
bx:
	nx = m.G1
	if nx == 0 {
		goto by
	}
	aF = eB
	cA = R
bz:
	nA = m.G1
	if nA == 0 {
		goto bA
	}
	cC = aa
	bd = cA
	be = L
bB:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(g == 9) != 0 {
		goto bC
	}
	cD = cC
bD:
	nG = m.G1
	if nG == 0 {
		goto bE
	}
	hs = aF
	ht = cD
bF:
	aG = hs
	cE = ht
	cF = bd
	cG = be
k:
	if aG != 0 {
		goto bG
	}
	hu = U + 16
bH:
	nI = m.G1
	if nI != 0 {
		goto bI
	}
	hv = hu
bJ:
	eE = aG
	cH = cE
	cI = cF
	cJ = cG
	cK = hv
y:
	nJ = m.G1
	if nJ == 0 {
		goto bK
	}
	eF = eE
	hx = cH
	ap = cK
	cL = cI
	eG = cJ
bL:
	nL = m.G1
	if nL == 0 {
		goto bM
	}
	N = eF
	cN = hx
	eH = ap
	bi = cL
	aJ = eG
bN:
	nP = m.G1
	if nP == 0 {
		goto bO
	}
	eI = eH
bP:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(g == 10) != 0 {
		goto bQ
	}
	ac = cN
bR:
	oo = m.G1
	if oo == 0 {
		goto bS
	}
	aK = eI
	cR = bi
bT:
	os = m.G1
	if os == 0 {
		goto bU
	}
	cT = ac
	bj = cR
	bk = aJ
bV:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(g == 11) != 0 {
		goto bW
	}
	cU = cT
bX:
	oy = m.G1
	if oy == 0 {
		goto bY
	}
	hQ = cU
	hR = aK
bZ:
	cV = hQ
	aL = hR
	cW = bj
	cX = bk
l:
	oA = m.G1
	if oA != 0 {
		goto b0
	}
	hS = N + 16
	if aL != 0 {
		goto b1
	}
	hT = hS
b2:
	hU = hS
	hV = hT
b3:
	eL = hU
	bl = cV
	aM = cW
	aq = cX
	cY = hV
z:
	oB = m.G1
	if oB == 0 {
		goto b4
	}
	cZ = eL
	V = cY
b5:
	oD = m.G1
	if oD == 0 {
		goto b6
	}
	eN = cZ
b7:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(g == 12) != 0 {
		goto b8
	}
	ad = bl
b9:
	pc = m.G1
	if pc == 0 {
		goto ca
	}
	aN = eN
	c3 = aM
cb:
	pf = m.G1
	if pf == 0 {
		goto cc
	}
	c5 = ad
	bm = c3
	bn = aq
cd:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(g == 13) != 0 {
		goto ce
	}
	c6 = c5
cf:
	pl = m.G1
	if pl == 0 {
		goto cg
	}
	ib = aN
	ic = c6
ch:
	aO = ib
	c7 = ic
	c8 = bm
	c9 = bn
m:
	if aO != 0 {
		goto ci
	}
	id = V + 16
cj:
	pn = m.G1
	if pn != 0 {
		goto ck
	}
	ie = id
cl:
	eQ = aO
	eR = c7
	eS = c8
	eT = c9
	da = ie
A:
	po = m.G1
	if po == 0 {
		goto cm
	}
	ih = eQ
	ii = da
cn:
	aP = ih
	aQ = eR
	aR = ii
	aS = eS
	aT = eT
c:
	pq = m.G1
	if pq != 0 {
		goto co
	}
	ij = d
cp:
	db = ij
	eU = aQ
	aU = aR
	dc = aS
	dd = aT
	eV = G
x:
	pr = m.G1
	if pr == 0 {
		goto cq
	}
	de = db
	df = eU
	B = eV
	bo = x
cr:
	pv = m.G1
	if pv == 0 {
		goto cs
	}
	dh = de
	eX = df
ct:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(g == 14) != 0 {
		goto cu
	}
	it = bo
cv:
	dj = dh
	dk = eX
	A = it
n:
	p7 = m.G1
	if p7 != 0 {
		goto cw
	}
	D = 2
cx:
	eZ = dj
	e0 = dk
	dl = aU
	bp = dc
	bq = dd
	e1 = w
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(g == 15) != 0 {
		goto cz
	}
	y = e0
cA:
	qE = m.G1
	if qE == 0 {
		goto cB
	}
	dp = eZ
	e8 = dl
	J = e1
cC:
	qG = m.G1
	if qG == 0 {
		goto cD
	}
	iB = e8
cE:
	iC = dp
	S = iB
	iD = bp
	ak = bq
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qH = m.G1
	if qH == 0 {
		goto cG
	}
	br = iC
	dq = iD
cH:
	qI = m.G1
	if qI == 0 {
		goto cI
	}
	dr = dq
cJ:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(g == 16) != 0 {
		goto cK
	}
	ar = br
cL:
	ri = m.G1
	if ri == 0 {
		goto cM
	}
	dw = dr
cN:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(g == 17) != 0 {
		goto cO
	}
	dz = ar
cP:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(g == 18) != 0 {
		goto cQ
	}
	O = dz
cR:
	sm = m.G1
	if sm == 0 {
		goto cS
	}
	dE = dw
	dF = ak
cT:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(g == 19) != 0 {
		goto cU
	}
	dG = dF
cV:
	ss = m.G1
	if ss == 0 {
		goto cW
	}
	i4 = dG
cX:
	dH = O
	bs = dE
	bt = i4
o:
	st = m.G1
	if st == 0 {
		goto cY
	}
	i5 = dH
	i6 = S
cZ:
	i7 = i5
	i8 = i6
	i9 = bs
	ja = bt
c0:
	su = m.G1
	if su == 0 {
		goto c1
	}
	jb = i8
c2:
	jc = i7
	dI = jb
	aV = i9
	dJ = ja
c3:
	sw = m.G1
	if sw == 0 {
		goto c4
	}
	dK = jc
	ae = dI
c5:
	sy = m.G1
	if sy == 0 {
		goto c6
	}
	fo = dK
	aW = dJ
c7:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(g == 20) != 0 {
		goto c8
	}
	af = y
c9:
	s7 = m.G1
	if s7 == 0 {
		goto da
	}
	aX = fo
	dO = aV
db:
	ta = m.G1
	if ta == 0 {
		goto dc
	}
	dQ = af
	bu = dO
	bv = aW
dd:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(g == 21) != 0 {
		goto de
	}
	dR = dQ
df:
	tg = m.G1
	if tg == 0 {
		goto dg
	}
	ju = aX
	jv = dR
dh:
	aY = ju
	dS = jv
	dT = bu
	dU = bv
p:
	if aY != 0 {
		goto di
	}
	jw = ae + 16
dj:
	ti = m.G1
	if ti != 0 {
		goto dk
	}
	jx = jw
dl:
	fr = aY
	dV = dS
	dW = dT
	dX = dU
	dY = jx
B:
	tj = m.G1
	if tj == 0 {
		goto dm
	}
	jy = fr
	jz = dY
dn:
	tk = m.G1
	if tk == 0 {
		bM = D
		goto e
	}
	bw = jy
	bx = dV
	by = jz
	bz = dW
	bA = dX
	bB = d
	bC = e
	bD = B
	bE = D
	bF = A
	bG = f
	bH = J
q:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(g == 22) != 0 {
		goto do
	}
dp:
	tn = m.G1
	if tn == 0 {
		goto dq
	}
	fu = bw
	dZ = bx
	fv = by
	fw = bz
	fx = bA
	fy = bB
	fz = bC
	fA = bD
	fB = bE
	fC = bF
	fD = bG
	fE = bH
C:
	to = m.G1
	if to != 0 {
		goto dr
	}
	jA = dZ
ds:
	bI = fu
	fF = dZ
	fG = fv
	d0 = jA
	fH = fx
	d1 = fy
	bJ = fz
	d2 = fA
	d3 = fB
	fI = fC
	fJ = fD
	fK = fE
D:
	tp = m.G1
	if tp == 0 {
		goto dt
	}
	fR = c
	fS = fF
	fT = fG
	fU = fH
	jH = d1
du:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(g == 23) != 0 {
		goto dv
	}
	jJ = d3
dw:
	bM = jJ
e:
	ty = m.G1
	if ty == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 56
	jO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(F)))
	jQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	jT = *(*int32)(unsafe.Add(a, uint32(F)+20))
	jU = *(*int32)(unsafe.Add(a, uint32(F)+24))
	jV = *(*int32)(unsafe.Add(a, uint32(F)+28))
	jW = *(*int32)(unsafe.Add(a, uint32(F)+32))
	jX = *(*int32)(unsafe.Add(a, uint32(F)+36))
	jY = *(*int32)(unsafe.Add(a, uint32(F)+40))
	jZ = *(*int32)(unsafe.Add(a, uint32(F)+44))
	j0 = *(*int32)(unsafe.Add(a, uint32(F)+48))
	j1 = *(*int32)(unsafe.Add(a, uint32(F)+52))
	j2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = jP
	fV = jQ
	aZ = j2
	a0 = jR
	K = jS
	P = jT
	a1 = jU
	fW = jV
	at = jW
	I = jX
	au = jY
	x = jZ
	av = j0
	w = j1
	goto aj
a:
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = v
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD + 4
	tE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = u
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH + 56
	m.StepsLeft = b
	return 0
ak:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	g = j9
	goto al
am:
	kb = m.G0
	fX = kb - 16
	m.G0 = fX
	bN = base.B2i32(c == 0)
	C = fX
	goto an
ao:
	if bN != 0 {
		bw = bN
		bx = aZ
		by = a0
		bz = K
		bA = P
		bB = a1
		bC = at
		bD = I
		bE = au
		bF = x
		bG = av
		bH = w
		goto q
	}
	fY = c & 3
	if fY != 0 {
		bw = fY
		bx = aZ
		by = a0
		bz = K
		bA = P
		bB = a1
		bC = at
		bD = I
		bE = au
		bF = x
		bG = av
		bH = w
		goto q
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	kd = base.B2i32(fZ&31 != 12)
	if fZ&31 != 12 {
		bw = kd
		bx = aZ
		by = a0
		bz = K
		bA = P
		bB = a1
		bC = at
		bD = I
		bE = au
		bF = x
		bG = av
		bH = w
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	f1 = f0 & -2
	bO = f0
	bP = f1
	d5 = f1
	goto ap
aq:
	a2 = d5
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = base.B2i32(a2 == 18065840)
	if a2 == 18065840 {
		f4 = a2
		f5 = f2
		goto av
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a2+52)))
	if d6 != 0 {
		a2 = d6
		goto dy
	}
	d7 = d6
	d8 = f2
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3913(m, bP, 18065840)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		h = c
		i = bO
		j = bP
		k = d7
		l = K
		n = P
		o = d8
		p = at
		q = I
		r = au
		s = x
		t = av
		u = w
		v = 0
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	f6 = c + 20
	f7 = 2
	if bO&1 == 0 {
		goto dz
	}
	bQ = f6
dA:
	f8 = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	if f8 == 0 {
		bM = f7
		goto e
	}
	bR = 0
	f9 = 16
	d9 = *(*int32)(unsafe.Add(a, uint32(bQ+f9)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+f9)))
	if ea == bR {
		bS = bR
		goto r
	}
	if ea&3 != 0 {
		bS = bR
		goto r
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ea)))
	if ga&31 != 3 {
		bS = bR
		goto r
	}
	bS = int32(uint32(ga&8192) >> 13)
r:
	gb = *(*int32)(unsafe.Add(a, uint32(d9+8)))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	bT = base.B2i32(kk&15 != 6)
	eb = d9
	bU = f8
	d = gb
	e = bQ
	z = f7
	f = bS
	goto ax
dz:
	kj = *(*int32)(unsafe.Add(a, uint32(f6)))
	bQ = kj
	goto dA
ay:
	if bT != 0 {
		eh = bT
		ei = eb
		T = bU
		ej = K
		ah = P
		G = I
		goto v
	}
	ec = e + 16
	km = *(*int32)(unsafe.Add(a, uint32(ec)))
	gc = *(*int32)(unsafe.Add(a, uint32(km+4)))
	kn = base.B2i32(gc == 0)
	if gc == 0 {
		eh = ec
		ei = kn
		T = bU
		ej = K
		ah = P
		G = I
		goto v
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ec)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko+4)))
	gd = *(*int32)(unsafe.Add(a, uint32(d+8)))
	kq = *(*int32)(unsafe.Add(a, uint32(gd+16)))
	aw = gd
	bV = kq
	bW = kp
	goto az
aA:
	m.StepsLeft = b - 1
	ks = Fn8518(m, bW, bV)
	a = m.M
	b = m.StepsLeft
	ge = 1
	kt = m.G1
	if kt == ge {
		h = c
		i = aw
		j = bV
		k = bW
		l = K
		n = P
		o = d
		p = e
		q = I
		r = z
		s = x
		t = f
		u = w
		v = ge
		goto a
	}
	Q = ks
	goto aB
aC:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	bX = base.B2i32(kv&1 == 0)
	goto aD
aE:
	if bX == 0 {
		goto dB
	}
	gf = bX
dC:
	b8 = gf
	b9 = K
	ca = P
	cb = I
	cc = Q + 16
	goto u
dD:
	ee = ed
	goto aF
dB:
	ed = *(*int32)(unsafe.Add(a, uint32(Q+96)))
	if ed != 0 {
		goto dD
	}
	gf = ed
	goto dC
aG:
	ef = 0
	ky = m.G1
	if ky == 2 {
		goto dE
	}
	gh = ef
	gi = ef
dF:
	kF = m.G1
	if kF == 2 {
		goto dG
	}
	gj = ef
dH:
	kM = m.G1
	if kM == 0 {
		goto dI
	}
	bY = gh
	bZ = gi
dJ:
	kP = m.G1
	if kP == 0 {
		goto dK
	}
	b0 = bY
dL:
	kR = m.G1
	gm = 0
	if base.B2i32(kR == gm)|base.B2i32(gj == gm) != 0 {
		goto dM
	}
	gn = b0
dN:
	eg = gn
E:
	kU = m.G1
	if kU == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	k4 = m.G1
	if k4 == 1 {
		h = c
		i = aw
		j = ee
		k = Q
		l = K
		n = P
		o = d
		p = e
		q = I
		r = z
		s = x
		t = f
		u = w
		v = 2
		goto a
	}
	X = gq
	goto aH
dE:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 8
	kC = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(gg)))
	kE = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	gh = kD
	gi = kE
	goto dF
dP:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = 0
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = b0
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = bZ
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 8
	gq = 0
	goto F
dG:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	gj = kL
	goto dH
dI:
	kN = m.G0
	gk = kN - 16
	m.G0 = gk
	kO = *(*int32)(unsafe.Add(a, _consts[62]))
	bY = kO
	bZ = gk
	goto dJ
dK:
	if bY == 0 {
		goto dQ
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[63]))
	if kQ == 0 {
		eg = bY
		goto E
	}
	gl = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gl
	b0 = gl
	goto dL
dQ:
	eg = 18712896
	goto E
dM:
	m.StepsLeft = b - 1
	kS = Fn8755(m, b0)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		goto dP
	}
	gn = kS
	goto dN
dO:
	m.G0 = bZ + 16
	gq = eg
	goto F
aI:
	if X == 0 {
		goto G
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(X+72))))
	if k6 != 0 {
		goto G
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(X+73))))
	if gr == 0 {
		b8 = gr
		b9 = K
		ca = X
		cb = I
		cc = Q + 16
		goto u
	}
G:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	gs = 0
	ax = gs
	b1 = base.B2i32(k7&1 == gs)
	goto aJ
aK:
	if b1 != 0 {
		ay = ax
		b5 = b1
		b6 = X
		b7 = I
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q+96)))
	k9 = base.B2i32(b2 == 0)
	if b2 == 0 {
		ay = ax
		b5 = k9
		b6 = X
		b7 = b2
		goto i
	}
	la = *(*int32)(unsafe.Add(a, uint32(X)))
	b3 = la
	a3 = C + 12
	a4 = b2
	goto aL
aM:
	m.StepsLeft = b - 1
	lc = Fn7354(m, a4, b3, a3)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		h = c
		i = aw
		j = ax
		k = Q
		l = b3
		n = a3
		o = d
		p = e
		q = a4
		r = z
		s = x
		t = f
		u = w
		v = 3
		goto a
	}
	b4 = lc
	goto aN
aO:
	gt = base.B2i32(b4 == 0)
	if b4 == 0 {
		ay = ax
		b5 = gt
		b6 = a3
		b7 = a4
		goto i
	}
	lf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gu = lf
	gv = gt
	goto aP
aQ:
	gw = ay
	goto aR
aS:
	gx = Q
	goto aT
aU:
	li = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	lj = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	db = li
	eU = b8
	aU = lj
	dc = b9
	dd = ca
	eV = cb
	goto x
aV:
	gy = *(*int32)(unsafe.Add(a, uint32(T)))
	cd = gy & 31
	al = gy
	a5 = base.B2i32(f == 0)
	goto aW
aX:
	if a5 != 0 {
		eF = cd
		hx = al
		ap = T
		cL = a5
		eG = ah
		goto bL
	}
	ce = base.B2i32(cd != 28)
	goto aY
aZ:
	if ce != 0 {
		ba = ce
		bb = al
		aj = T
		R = a5
		L = ah
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(T+4)))
	ln = base.B2i32(az == 0)
	if az == 0 {
		ba = az
		bb = al
		aj = T
		R = ln
		L = ah
		goto d
	}
	cf = az & 3
	if cf != 0 {
		ba = az
		bb = al
		aj = T
		R = cf
		L = ah
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(az)))
	gA = base.B2i32(gz&8223 != 8195)
	if gz&8223 != 8195 {
		ba = gA
		bb = al
		aj = T
		R = cf
		L = ah
		goto d
	}
	gB = gA
	gC = cf
	goto a0
a2:
	cg = gD
	goto a3
a4:
	if cg == 0 {
		goto dR
	}
	gE = cg
	gF = ek
dS:
	eq = gE
	er = a6
	aD = a7
	cr = gF
	cs = Y + 16
	goto w
dT:
	en = em
	aA = el
	goto a5
dR:
	el = Y + 96
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em != 0 {
		goto dT
	}
	gE = em
	gF = el
	goto dS
a6:
	eo = 0
	lr = m.G1
	if lr == 2 {
		goto dU
	}
	gH = eo
	gI = eo
dV:
	ly = m.G1
	if ly == 2 {
		goto dW
	}
	gJ = eo
dX:
	lF = m.G1
	if lF == 0 {
		goto dY
	}
	ch = gH
	ci = gI
dZ:
	lI = m.G1
	if lI == 0 {
		goto d0
	}
	cj = ch
d1:
	lK = m.G1
	gM = 0
	if base.B2i32(lK == gM)|base.B2i32(gJ == gM) != 0 {
		goto d2
	}
	gN = cj
d3:
	ep = gN
H:
	lN = m.G1
	if lN == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	lX = m.G1
	if lX == 1 {
		h = c
		i = en
		j = a6
		k = Y
		l = a7
		n = aA
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 4
		goto a
	}
	Z = gP
	goto a7
dU:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 8
	lv = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(gG)))
	lx = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	gH = lw
	gI = lx
	goto dV
d5:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = 0
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = cj
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = ci
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 8
	gP = 0
	goto I
dW:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	gJ = lE
	goto dX
dY:
	lG = m.G0
	gK = lG - 16
	m.G0 = gK
	lH = *(*int32)(unsafe.Add(a, _consts[62]))
	ch = lH
	ci = gK
	goto dZ
d0:
	if ch == 0 {
		goto d6
	}
	lJ = *(*int32)(unsafe.Add(a, _consts[63]))
	if lJ == 0 {
		ep = ch
		goto H
	}
	gL = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = gL
	cj = gL
	goto d1
d6:
	ep = 18712896
	goto H
d2:
	m.StepsLeft = b - 1
	lL = Fn8755(m, cj)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		goto d5
	}
	gN = lL
	goto d3
d4:
	m.G0 = ci + 16
	gP = ep
	goto I
a8:
	if Z == 0 {
		goto J
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+72))))
	if lZ != 0 {
		goto J
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+73))))
	if gQ == 0 {
		eq = gQ
		er = Z
		aD = a7
		cr = aA
		cs = Y + 16
		goto w
	}
J:
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	gR = 0
	aB = gR
	ck = base.B2i32(l1&1 == gR)
	goto a9
ba:
	if ck != 0 {
		aC = aB
		co = Z
		cp = ck
		cq = aA
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aA)))
	l3 = base.B2i32(cl == 0)
	if cl == 0 {
		aC = aB
		co = Z
		cp = l3
		cq = cl
		goto j
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	cm = l4
	a8 = C + 12
	a9 = cl
	goto bb
bc:
	m.StepsLeft = b - 1
	l6 = Fn7354(m, a9, cm, a8)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		h = c
		i = aB
		j = cm
		k = Y
		l = a8
		n = a9
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 5
		goto a
	}
	cn = l6
	goto bd
be:
	gS = base.B2i32(cn == 0)
	if cn == 0 {
		aC = aB
		co = gS
		cp = a8
		cq = a9
		goto j
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gT = l9
	gU = gS
	goto bf
bg:
	gV = aC
	goto bh
bi:
	gW = Y
	goto bj
bk:
	am = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	mc = base.B2i32(an&31 != 28)
	if an&31 != 28 {
		aP = mc
		aQ = an
		aR = am
		aS = aD
		aT = cr
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(am+4)))
	md = base.B2i32(ai == 0)
	if ai == 0 {
		aP = md
		aQ = an
		aR = am
		aS = aD
		aT = ai
		goto c
	}
	gX = ai & 3
	if gX != 0 {
		aP = gX
		aQ = an
		aR = am
		aS = aD
		aT = ai
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ai)))
	gZ = base.B2i32(gY&8223 == 8195)
	if gY&8223 == 8195 {
		gD = d
		a6 = an
		Y = am
		a7 = gZ
		ek = ai
		goto a1
	}
	es = d
	et = an
	eu = am
	ev = gZ
	ew = ai
	goto bl
bm:
	g0 = 16
	g1 = e + g0
	mg = *(*int32)(unsafe.Add(a, uint32(g1)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg+g0)))
	aE = g1
	ct = mh
	goto bn
bo:
	g2 = 0
	mj = m.G1
	if mj == 2 {
		goto d7
	}
	cu = ct
	g4 = g2
d8:
	mq = m.G1
	if mq == 2 {
		goto d9
	}
	ex = g2
ea:
	mx = m.G1
	if mx == 0 {
		goto eb
	}
	bc = g4
ec:
	mz = m.G1
	if bc != 0 {
		goto ed
	}
	g5 = 1
ee:
	if g5 != 0 {
		goto ef
	}
	ez = bc
eg:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(ex == 1) != 0 {
		goto eh
	}
	g8 = cu
ei:
	mH = m.G1
	if mH == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	mR = m.G1
	if mR == 1 {
		h = c
		i = aE
		j = ct
		k = aj
		l = R
		n = L
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 6
		goto a
	}
	ao = hc
	goto bp
d7:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 8
	mn = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(g3)))
	mp = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	cu = mo
	g4 = mp
	goto d8
L:
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = ha
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 4
	mN = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = cu
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = g9
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 8
	hc = 0
	goto K
d9:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	ex = mw
	goto ea
eb:
	my = *(*int32)(unsafe.Add(a, _consts[64]))
	bc = my
	goto ec
ed:
	g5 = mz
	goto ee
ef:
	mA = m.G1
	g6 = 0
	if base.B2i32(mA == g6)|base.B2i32(ex == g6) != 0 {
		goto ek
	}
	ey = bc
el:
	mD = m.G1
	if mD == 0 {
		goto em
	}
en:
	ez = ey
	goto eg
ek:
	m.StepsLeft = b - 1
	mB = Fn7829(m, 16910577, 17)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		g9 = bc
		ha = 0
		goto L
	}
	ey = mB
	goto el
em:
	*(*int32)(unsafe.Add(a, _consts[64])) = ey
	goto en
eh:
	m.StepsLeft = b - 1
	mF = Fn8378(m, cu, ez)
	a = m.M
	b = m.StepsLeft
	g7 = 1
	mG = m.G1
	if mG == g7 {
		g9 = ez
		ha = g7
		goto L
	}
	g8 = mF
	goto ei
ej:
	hc = g8
	goto K
bq:
	m.StepsLeft = b - 1
	mT = Fn6401(m, aj, ao)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		h = c
		i = aE
		j = ao
		k = aj
		l = R
		n = L
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 7
		goto a
	}
	cv = mT
	goto br
bs:
	if cv != 0 {
		aP = aE
		aQ = ao
		aR = cv
		aS = R
		aT = L
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aE)))
	hd = *(*int32)(unsafe.Add(a, uint32(mW+16)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(hd)+2)))
	cw = base.B2i32(mX&1 == 0)
	U = hd
	goto bt
bu:
	if cw == 0 {
		goto eo
	}
	he = cw
ep:
	eE = he
	cH = ao
	cI = R
	cJ = L
	cK = U + 16
	goto y
eq:
	eB = eA
	goto bv
eo:
	eA = *(*int32)(unsafe.Add(a, uint32(U+96)))
	if eA != 0 {
		goto eq
	}
	he = eA
	goto ep
bw:
	eC = 0
	m0 = m.G1
	if m0 == 2 {
		goto er
	}
	hg = eC
	hh = eC
es:
	m7 = m.G1
	if m7 == 2 {
		goto et
	}
	hi = eC
eu:
	ne = m.G1
	if ne == 0 {
		goto ev
	}
	cx = hg
	cy = hh
ew:
	nh = m.G1
	if nh == 0 {
		goto ex
	}
	cz = cx
ey:
	nj = m.G1
	hl = 0
	if base.B2i32(nj == hl)|base.B2i32(hi == hl) != 0 {
		goto ez
	}
	hm = cz
eA:
	eD = hm
M:
	nm = m.G1
	if nm == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	nw = m.G1
	if nw == 1 {
		h = c
		i = eB
		j = ao
		k = U
		l = R
		n = L
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 8
		goto a
	}
	aa = ho
	goto bx
er:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 8
	m4 = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(m4)))
	m5 = *(*int32)(unsafe.Add(a, uint32(hf)))
	m6 = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	hg = m5
	hh = m6
	goto es
eC:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = 0
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = cz
	*(*int32)(unsafe.Add(a, uint32(hn)+4)) = cy
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 8
	ho = 0
	goto N
et:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	hi = nd
	goto eu
ev:
	nf = m.G0
	hj = nf - 16
	m.G0 = hj
	ng = *(*int32)(unsafe.Add(a, _consts[62]))
	cx = ng
	cy = hj
	goto ew
ex:
	if cx == 0 {
		goto eD
	}
	ni = *(*int32)(unsafe.Add(a, _consts[63]))
	if ni == 0 {
		eD = cx
		goto M
	}
	hk = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = hk
	cz = hk
	goto ey
eD:
	eD = 18712896
	goto M
ez:
	m.StepsLeft = b - 1
	nk = Fn8755(m, cz)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		goto eC
	}
	hm = nk
	goto eA
eB:
	m.G0 = cy + 16
	ho = eD
	goto N
by:
	if aa == 0 {
		goto O
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(aa+72))))
	if ny != 0 {
		goto O
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(aa+73))))
	if hp == 0 {
		eE = hp
		cH = aa
		cI = R
		cJ = L
		cK = U + 16
		goto y
	}
O:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	hq = 0
	aF = hq
	cA = base.B2i32(nz&1 == hq)
	goto bz
bA:
	if cA != 0 {
		aG = aF
		cE = aa
		cF = cA
		cG = L
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(U+96)))
	nB = base.B2i32(cB == 0)
	if cB == 0 {
		aG = aF
		cE = aa
		cF = nB
		cG = cB
		goto k
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aa)))
	cC = nC
	bd = C + 12
	be = cB
	goto bB
bC:
	m.StepsLeft = b - 1
	nE = Fn7354(m, be, cC, bd)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		h = c
		i = aF
		j = cC
		k = U
		l = bd
		n = be
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 9
		goto a
	}
	cD = nE
	goto bD
bE:
	hr = base.B2i32(cD == 0)
	if cD == 0 {
		aG = aF
		cE = hr
		cF = bd
		cG = be
		goto k
	}
	nH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hs = nH
	ht = hr
	goto bF
bG:
	hu = aG
	goto bH
bI:
	hv = U
	goto bJ
bK:
	hw = cK + 4
	nK = *(*int32)(unsafe.Add(a, uint32(hw)))
	aP = hw
	aQ = cH
	aR = nK
	aS = cI
	aT = cJ
	goto c
bM:
	if eF != 28 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if cM == 0 {
		goto s
	}
	if cM&3 != 0 {
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cM)))
	nM = base.B2i32(hy&8223 == 8195)
	if hy&8223 == 8195 {
		aI = cM
		bf = nM
		bg = cL
		bh = eG
		goto f
	}
s:
	aH = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if ab == 0 {
		goto eE
	}
	hz = ab & 3
	if hz != 0 {
		aI = ap
		bf = ab
		bg = hz
		bh = aH
		goto f
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ab)))
	hB = base.B2i32(hA&31 != 2)
	if hA&31 != 2 {
		aI = ap
		bf = ab
		bg = hB
		bh = aH
		goto f
	}
	nN = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	if ab == nN {
		goto eF
	}
	hC = ab
eG:
	aI = hC
	bf = ab
	bg = hB
	bh = aH
f:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	N = aI
	cN = bf
	eH = base.B2i32(nO&1 == 0)
	bi = bg
	aJ = bh
	goto bN
eE:
	aI = ap
	bf = ab
	bg = cL
	bh = aH
	goto f
eF:
	hC = ap
	goto eG
bO:
	if eH == 0 {
		goto eH
	}
eI:
	eL = N
	bl = cN
	aM = bi
	aq = aJ
	cY = N + 16
	goto z
eJ:
	eI = hD
	goto bP
eH:
	hD = *(*int32)(unsafe.Add(a, uint32(N+96)))
	if hD != 0 {
		goto eJ
	}
	goto eI
bQ:
	eJ = 0
	nR = m.G1
	if nR == 2 {
		goto eK
	}
	hF = eJ
	hG = eJ
eL:
	nY = m.G1
	if nY == 2 {
		goto eM
	}
	hH = eJ
eN:
	n5 = m.G1
	if n5 == 0 {
		goto eO
	}
	cO = hF
	cP = hG
eP:
	n8 = m.G1
	if n8 == 0 {
		goto eQ
	}
	cQ = cO
eR:
	oa = m.G1
	hK = 0
	if base.B2i32(oa == hK)|base.B2i32(hH == hK) != 0 {
		goto eS
	}
	hL = cQ
eT:
	eK = hL
P:
	od = m.G1
	if od == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	on = m.G1
	if on == 1 {
		h = c
		i = N
		j = cN
		k = eI
		l = bi
		n = aJ
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 10
		goto a
	}
	ac = hN
	goto bR
eK:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 8
	nV = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(hE)))
	nX = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	hF = nW
	hG = nX
	goto eL
eV:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = 0
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = cQ
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = cP
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 8
	hN = 0
	goto Q
eM:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	hH = n4
	goto eN
eO:
	n6 = m.G0
	hI = n6 - 16
	m.G0 = hI
	n7 = *(*int32)(unsafe.Add(a, _consts[62]))
	cO = n7
	cP = hI
	goto eP
eQ:
	if cO == 0 {
		goto eW
	}
	n9 = *(*int32)(unsafe.Add(a, _consts[63]))
	if n9 == 0 {
		eK = cO
		goto P
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = hJ
	cQ = hJ
	goto eR
eW:
	eK = 18712896
	goto P
eS:
	m.StepsLeft = b - 1
	ob = Fn8755(m, cQ)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		goto eV
	}
	hL = ob
	goto eT
eU:
	m.G0 = cP + 16
	hN = eK
	goto Q
bS:
	if ac == 0 {
		goto R
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(ac+72))))
	if op != 0 {
		goto R
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(ac+73))))
	if oq == 0 {
		eL = N
		bl = ac
		aM = bi
		aq = aJ
		cY = N + 16
		goto z
	}
R:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	hO = 0
	aK = hO
	cR = base.B2i32(or&1 == hO)
	goto bT
bU:
	if cR != 0 {
		cV = ac
		aL = aK
		cW = cR
		cX = aJ
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N+96)))
	ot = base.B2i32(cS == 0)
	if cS == 0 {
		cV = ac
		aL = aK
		cW = ot
		cX = cS
		goto l
	}
	ou = *(*int32)(unsafe.Add(a, uint32(ac)))
	cT = ou
	bj = C + 12
	bk = cS
	goto bV
bW:
	m.StepsLeft = b - 1
	ow = Fn7354(m, bk, cT, bj)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		h = c
		i = N
		j = cT
		k = aK
		l = bj
		n = bk
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 11
		goto a
	}
	cU = ow
	goto bX
bY:
	hP = base.B2i32(cU == 0)
	if cU == 0 {
		cV = hP
		aL = aK
		cW = bj
		cX = bk
		goto l
	}
	oz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hQ = hP
	hR = oz
	goto bZ
b0:
	hU = N
	hV = aL
	goto b3
b1:
	hT = aL
	goto b2
b4:
	hW = *(*int32)(unsafe.Add(a, uint32(cY+44)))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+2)))
	cZ = base.B2i32(oC&1 == 0)
	V = hW
	goto b5
b6:
	if cZ == 0 {
		goto eX
	}
	hX = cZ
eY:
	eQ = hX
	eR = bl
	eS = aM
	eT = aq
	da = V + 16
	goto A
eZ:
	eN = eM
	goto b7
eX:
	eM = *(*int32)(unsafe.Add(a, uint32(V+96)))
	if eM != 0 {
		goto eZ
	}
	hX = eM
	goto eY
b8:
	eO = 0
	oF = m.G1
	if oF == 2 {
		goto e0
	}
	hZ = eO
	h0 = eO
e1:
	oM = m.G1
	if oM == 2 {
		goto e2
	}
	h1 = eO
e3:
	oT = m.G1
	if oT == 0 {
		goto e4
	}
	c0 = hZ
	c1 = h0
e5:
	oW = m.G1
	if oW == 0 {
		goto e6
	}
	c2 = c0
e7:
	oY = m.G1
	h4 = 0
	if base.B2i32(oY == h4)|base.B2i32(h1 == h4) != 0 {
		goto e8
	}
	h5 = c2
e9:
	eP = h5
S:
	o1 = m.G1
	if o1 == 0 {
		goto fa
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	pb = m.G1
	if pb == 1 {
		h = c
		i = eN
		j = bl
		k = V
		l = aM
		n = aq
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 12
		goto a
	}
	ad = h7
	goto b9
e0:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 8
	oJ = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oK = *(*int32)(unsafe.Add(a, uint32(hY)))
	oL = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	hZ = oK
	h0 = oL
	goto e1
fb:
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = 0
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 4
	o7 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = c2
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = c1
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 8
	h7 = 0
	goto T
e2:
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP - 4
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	h1 = oS
	goto e3
e4:
	oU = m.G0
	h2 = oU - 16
	m.G0 = h2
	oV = *(*int32)(unsafe.Add(a, _consts[62]))
	c0 = oV
	c1 = h2
	goto e5
e6:
	if c0 == 0 {
		goto fc
	}
	oX = *(*int32)(unsafe.Add(a, _consts[63]))
	if oX == 0 {
		eP = c0
		goto S
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = h3
	c2 = h3
	goto e7
fc:
	eP = 18712896
	goto S
e8:
	m.StepsLeft = b - 1
	oZ = Fn8755(m, c2)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == 1 {
		goto fb
	}
	h5 = oZ
	goto e9
fa:
	m.G0 = c1 + 16
	h7 = eP
	goto T
ca:
	if ad == 0 {
		goto U
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ad+72))))
	if pd != 0 {
		goto U
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+73))))
	if h8 == 0 {
		eQ = h8
		eR = ad
		eS = aM
		eT = aq
		da = V + 16
		goto A
	}
U:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	h9 = 0
	aN = h9
	c3 = base.B2i32(pe&1 == h9)
	goto cb
cc:
	if c3 != 0 {
		aO = aN
		c7 = ad
		c8 = c3
		c9 = aq
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(V+96)))
	pg = base.B2i32(c4 == 0)
	if c4 == 0 {
		aO = aN
		c7 = ad
		c8 = pg
		c9 = c4
		goto m
	}
	ph = *(*int32)(unsafe.Add(a, uint32(ad)))
	c5 = ph
	bm = C + 12
	bn = c4
	goto cd
ce:
	m.StepsLeft = b - 1
	pj = Fn7354(m, bn, c5, bm)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		h = c
		i = aN
		j = c5
		k = V
		l = bm
		n = bn
		o = d
		p = e
		q = G
		r = z
		s = x
		t = f
		u = w
		v = 13
		goto a
	}
	c6 = pj
	goto cf
cg:
	ia = base.B2i32(c6 == 0)
	if c6 == 0 {
		aO = aN
		c7 = ia
		c8 = bm
		c9 = bn
		goto m
	}
	pm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ib = pm
	ic = ia
	goto ch
ci:
	id = aO
	goto cj
ck:
	ie = V
	goto cl
cm:
	ig = da + 4
	pp = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = ig
	ii = pp
	goto cn
co:
	ij = aP
	goto cp
cq:
	ps = base.B2i32(aU == 0)
	if aU == 0 {
		bM = z
		goto e
	}
	pt = *(*int32)(unsafe.Add(a, uint32(db+32)))
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	de = pu & 15
	df = ps
	B = pt
	bo = 0
	goto cr
cs:
	switch de {
	case 0:
		goto fd
	default:
		dj = de
		dk = df
		A = bo
		goto n
	case 4:
	}
	il = *(*int32)(unsafe.Add(a, uint32(d+8)))
	im = il + 20
	px = int32(*(*uint8)(unsafe.Add(a, uint32(il+16))))
	if px&1 == 0 {
		goto fe
	}
	dg = im
ff:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if eW != 0 {
		dj = dg
		dk = eW
		A = bo
		goto n
	}
	pz = *(*int32)(unsafe.Add(a, uint32(dg+8)))
	dh = pz
	eX = eW
	goto ct
fd:
	ik = d + 12
	pw = *(*int32)(unsafe.Add(a, uint32(ik)))
	dj = ik
	dk = df
	A = pw
	goto n
fe:
	py = *(*int32)(unsafe.Add(a, uint32(im)))
	dg = py
	goto ff
cu:
	pB = m.G1
	if pB == 2 {
		goto fg
	}
	eY = dh
fh:
	pI = m.G1
	if pI == 2 {
		goto fi
	}
	in = 0
fj:
	pP = m.G1
	if pP == 0 {
		goto fk
	}
	di = eY
fl:
	pR = m.G1
	if di != 0 {
		goto fm
	}
	io = 1
fn:
	if io != 0 {
		goto fo
	}
fp:
	pV = m.G1
	if pV == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	p6 = m.G1
	if p6 == 1 {
		h = c
		i = dh
		j = eX
		k = aU
		l = dc
		n = dd
		o = d
		p = e
		q = B
		r = z
		s = bo
		t = f
		u = w
		v = 14
		goto a
	}
	it = is
	goto cv
fg:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 4
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	eY = pH
	goto fh
fr:
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = iq
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	ir = 4
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + ir
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = di
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + ir
	is = 0
	goto V
fi:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 4
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	in = pO
	goto fj
fk:
	m.StepsLeft = b - 1
	pQ = Fn8498(m, eY)
	a = m.M
	b = m.StepsLeft
	di = pQ
	goto fl
fm:
	io = pR
	goto fn
fo:
	pS = m.G1
	ip = 0
	if base.B2i32(pS == ip)|base.B2i32(in == ip) != 0 {
		goto fs
	}
ft:
	pU = m.G1
	if pU == 0 {
		goto fu
	}
	goto fp
fs:
	iq = 0
	m.StepsLeft = b - 1
	Fn3907(m, 16881001, iq)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		goto fr
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	is = di
	goto V
cw:
	D = z
	goto cx
cz:
	iu = 0
	p9 = m.G1
	if p9 == 2 {
		goto fv
	}
	e3 = dl
	dm = B
	iv = iu
fw:
	qh = m.G1
	if qh != 0 {
		goto fx
	}
	dn = 0
fy:
	qi = m.G1
	qj = m.G1
	if qj == 2 {
		goto fz
	}
	iw = iu
fA:
	if base.B2i32(qi == 0)|base.B2i32(iw == 0) != 0 {
		goto fB
	}
	do = dm
fC:
	qs = m.G1
	if qs == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	qD = m.G1
	if qD == 1 {
		h = c
		i = eZ
		j = e0
		k = dl
		l = bp
		n = bq
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = e1
		v = 15
		goto a
	}
	y = iA
	goto cA
fE:
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = ix
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 4
	qz = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e3
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = dn
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 12
	iA = 0
	goto W
fv:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 12
	qd = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(e2)))
	qf = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	e3 = qe
	dm = qf
	iv = qg
	goto fw
fx:
	dn = iv
	goto fy
fz:
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm - 4
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	iw = qp
	goto fA
fB:
	ix = 0
	m.StepsLeft = b - 1
	qq = Fn8509(m, e3, dm, ix)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		goto fE
	}
	do = qq
	goto fC
fD:
	if do == 0 {
		e4 = dn
		goto X
	}
	iy = *(*int32)(unsafe.Add(a, uint32(do+8)))
	if iy == 0 {
		e4 = dn
		goto X
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if qt&15 != 7 {
		goto fF
	}
	iz = 0
fG:
	e4 = iz
X:
	iA = e4
	goto W
fF:
	iz = do
	goto fG
cB:
	if y == 0 {
		bM = D
		goto e
	}
	e6 = y + 8
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if qF&15 == 11 {
		dp = base.B2i32(A == 0)
		e8 = e7
		J = e6
		goto cC
	}
	fu = y
	dZ = y
	fv = e7
	fw = bp
	fx = bq
	fy = d
	fz = e
	fA = B
	fB = D
	fC = A
	fD = f
	fE = e6
	goto C
cD:
	if dp != 0 {
		jc = dp
		dI = e8
		aV = bp
		dJ = bq
		goto c3
	}
	iB = A
	goto cE
cG:
	iE = *(*int32)(unsafe.Add(a, uint32(S+4)))
	br = iE
	dq = base.B2i32(iE == 2)
	goto cH
cI:
	if dq != 0 {
		dH = br
		bs = dq
		bt = ak
		goto o
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	dr = qJ
	goto cJ
cK:
	e9 = 0
	qL = m.G1
	if qL == 2 {
		goto fH
	}
	fa = br
	dt = dr
	iF = e9
	iG = e9
fI:
	qU = m.G1
	if qU == 2 {
		goto fJ
	}
	iH = e9
fK:
	q1 = m.G1
	if q1 == 0 {
		goto fL
	}
	fc = iF
	du = iG
fM:
	q3 = m.G1
	iI = 0
	if base.B2i32(q3 == iI)|base.B2i32(iH == iI) != 0 {
		goto fN
	}
	iJ = dt
fO:
	q6 = m.G1
	if q6 == 0 {
		goto fP
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	rh = m.G1
	if rh == 1 {
		h = c
		i = br
		j = y
		k = S
		l = dr
		n = ak
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 16
		goto a
	}
	ar = iL
	goto cL
fH:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 16
	qP = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(qP)))
	qQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	qR = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	fa = qQ
	dt = qR
	iF = qT
	iG = qS
	goto fI
fQ:
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = 0
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc + 4
	rd = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = fa
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = fc
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 16
	iL = 0
	goto Y
fJ:
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX - 4
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	iH = q0
	goto fK
fL:
	q2 = m.G0
	fb = q2 - 16
	m.G0 = fb
	fc = fb + 12
	du = fb
	goto fM
fN:
	m.StepsLeft = b - 1
	q4 = Fn4651(m, fa, dt, fc)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		goto fQ
	}
	iJ = q4
	goto fO
fP:
	q7 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	m.G0 = du + 16
	if iJ != 0 {
		goto fR
	}
	iK = 2
fS:
	iL = iK
	goto Y
fR:
	iK = q7
	goto fS
cM:
	iM = base.B2i32(ar == 2)
	if ar == 2 {
		dH = ar
		bs = iM
		bt = ak
		goto o
	}
	dw = iM
	goto cN
cO:
	fd = 0
	rk = m.G1
	if rk == 2 {
		goto fT
	}
	W = ar
	dx = y
fU:
	rr = m.G1
	if rr == 2 {
		goto fV
	}
	iO = fd
fW:
	ry = m.G1
	if ry == 0 {
		goto fX
	}
	fe = fd
	iQ = fd
fY:
	rz = m.G1
	if rz == 0 {
		goto fZ
	}
	ff = dx
f0:
	rC = m.G1
	iR = 0
	if base.B2i32(rC == iR)|base.B2i32(iO == iR) != 0 {
		goto f1
	}
	iS = W
f2:
	as = iS
b:
	rF = m.G1
	if rF == 0 {
		iU = as
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	rP = m.G1
	if rP == 1 {
		h = c
		i = ar
		j = y
		k = S
		l = dw
		n = ak
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 17
		goto a
	}
	dz = iU
	goto cP
fT:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 8
	ro = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = *(*int32)(unsafe.Add(a, uint32(iN)))
	rq = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	W = rp
	dx = rq
	goto fU
f3:
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = 0
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK + 4
	rL = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = W
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = ff
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 8
	iU = 0
	goto Z
fV:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 4
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	iO = rx
	goto fW
fX:
	iP = *(*int32)(unsafe.Add(a, uint32(dx+16)))
	fe = iP
	iQ = base.B2i32(iP == 0)
	goto fY
fZ:
	if iQ != 0 {
		as = W
		goto b
	}
	if fe&3 != 0 {
		as = W
		goto b
	}
	rA = *(*int32)(unsafe.Add(a, uint32(fe)))
	if rA&31 != 3 {
		as = W
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	if dy == 0 {
		as = W
		goto b
	}
	if dy&3 != 0 {
		as = W
		goto b
	}
	rB = *(*int32)(unsafe.Add(a, uint32(dy)))
	if rB&31 != 28 {
		as = W
		goto b
	}
	ff = dy
	goto f0
f1:
	m.StepsLeft = b - 1
	rD = Fn8522(m, W, ff)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		goto f3
	}
	iS = rD
	goto f2
cQ:
	iV = 0
	rR = m.G1
	if rR == 2 {
		goto f4
	}
	fh = dz
	dA = B
	iW = iV
f5:
	rZ = m.G1
	if rZ != 0 {
		goto f6
	}
	dB = 0
f7:
	r0 = m.G1
	r1 = m.G1
	if r1 == 2 {
		goto f8
	}
	iX = iV
f9:
	if base.B2i32(r0 == 0)|base.B2i32(iX == 0) != 0 {
		goto ga
	}
	dC = dA
gb:
	sa = m.G1
	if sa == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	sl = m.G1
	if sl == 1 {
		h = c
		i = dz
		j = y
		k = S
		l = dw
		n = ak
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 18
		goto a
	}
	O = i1
	goto cR
gd:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = iY
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 4
	sh = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fh
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(fj)+8)) = dB
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 12
	i1 = 0
	goto aa
f4:
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU - 12
	rV = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(rV)))
	rW = *(*int32)(unsafe.Add(a, uint32(fg)))
	rX = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	fh = rW
	dA = rX
	iW = rY
	goto f5
f6:
	dB = iW
	goto f7
f8:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 4
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	iX = r7
	goto f9
ga:
	iY = 0
	m.StepsLeft = b - 1
	r8 = Fn8509(m, fh, dA, iY)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		goto gd
	}
	dC = r8
	goto gb
gc:
	if dC == 0 {
		fi = dB
		goto ab
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(dC+8)))
	if iZ == 0 {
		fi = dB
		goto ab
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	if sb&15 != 7 {
		goto ge
	}
	i0 = 0
gf:
	fi = i0
ab:
	i1 = fi
	goto aa
ge:
	i0 = dC
	goto gf
cS:
	sn = base.B2i32(O == 0)
	if O == 0 {
		i7 = O
		i8 = S
		i9 = sn
		ja = ak
		goto c0
	}
	dD = *(*int32)(unsafe.Add(a, uint32(O+8)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	so = base.B2i32(i2&15 == 11)
	if i2&15 == 11 {
		dH = O
		bs = so
		bt = dD
		goto o
	}
	if f != 0 {
		dE = O
		dF = dD
		goto cT
	}
	bI = O
	fF = y
	fG = S
	d0 = O
	fH = dD
	d1 = d
	bJ = e
	d2 = B
	d3 = D
	fI = A
	fJ = f
	fK = J
	goto D
cU:
	m.StepsLeft = b - 1
	sq = Fn8594(m, dF, d)
	a = m.M
	b = m.StepsLeft
	sr = m.G1
	if sr == 1 {
		h = c
		i = O
		j = y
		k = S
		l = dE
		n = dF
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 19
		goto a
	}
	dG = sq
	goto cV
cW:
	i3 = base.B2i32(dG == 0)
	if dG == 0 {
		bI = O
		fF = y
		fG = S
		d0 = dE
		fH = i3
		d1 = d
		bJ = e
		d2 = B
		d3 = D
		fI = A
		fJ = f
		fK = J
		goto D
	}
	i4 = i3
	goto cX
cY:
	fk = S + 12
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if fl != 0 {
		iC = fk
		S = fl
		iD = bs
		ak = bt
		goto cF
	}
	i5 = fk
	i6 = fl
	goto cZ
c1:
	sv = *(*int32)(unsafe.Add(a, uint32(J)))
	jb = sv
	goto c2
c4:
	jd = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	if jd != 0 {
		fu = jd
		dZ = y
		fv = dI
		fw = aV
		fx = dJ
		fy = d
		fz = e
		fA = B
		fB = D
		fC = A
		fD = f
		fE = J
		goto C
	}
	je = *(*int32)(unsafe.Add(a, uint32(y+4)))
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(je)+2)))
	dK = base.B2i32(sx&1 == 0)
	ae = je
	goto c5
c6:
	if dK == 0 {
		goto gg
	}
	jf = dK
	jg = dJ
gh:
	fr = jf
	dV = y
	dW = aV
	dX = jg
	dY = ae + 16
	goto B
gi:
	fo = fn
	aW = fm
	goto c7
gg:
	fm = ae + 96
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fn != 0 {
		goto gi
	}
	jf = fn
	jg = fm
	goto gh
c8:
	fp = 0
	sA = m.G1
	if sA == 2 {
		goto gj
	}
	ji = fp
	jj = fp
gk:
	sH = m.G1
	if sH == 2 {
		goto gl
	}
	jk = fp
gm:
	sO = m.G1
	if sO == 0 {
		goto gn
	}
	dL = ji
	dM = jj
gp:
	sR = m.G1
	if sR == 0 {
		goto gq
	}
	dN = dL
gr:
	sT = m.G1
	jn = 0
	if base.B2i32(sT == jn)|base.B2i32(jk == jn) != 0 {
		goto gs
	}
	jo = dN
gt:
	fq = jo
ac:
	sW = m.G1
	if sW == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	s6 = m.G1
	if s6 == 1 {
		h = c
		i = fo
		j = y
		k = ae
		l = aV
		n = aW
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 20
		goto a
	}
	af = jq
	goto c9
gj:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 8
	sE = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(sE)))
	sF = *(*int32)(unsafe.Add(a, uint32(jh)))
	sG = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	ji = sF
	jj = sG
	goto gk
gv:
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = 0
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + 4
	s2 = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dN
	*(*int32)(unsafe.Add(a, uint32(jp)+4)) = dM
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 8
	jq = 0
	goto ad
gl:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 4
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	jk = sN
	goto gm
gn:
	sP = m.G0
	jl = sP - 16
	m.G0 = jl
	sQ = *(*int32)(unsafe.Add(a, _consts[62]))
	dL = sQ
	dM = jl
	goto gp
gq:
	if dL == 0 {
		goto gw
	}
	sS = *(*int32)(unsafe.Add(a, _consts[63]))
	if sS == 0 {
		fq = dL
		goto ac
	}
	jm = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = jm
	dN = jm
	goto gr
gw:
	fq = 18712896
	goto ac
gs:
	m.StepsLeft = b - 1
	sU = Fn8755(m, dN)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		goto gv
	}
	jo = sU
	goto gt
gu:
	m.G0 = dM + 16
	jq = fq
	goto ad
da:
	if af == 0 {
		goto ae
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(af+72))))
	if s8 != 0 {
		goto ae
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(af+73))))
	if jr == 0 {
		fr = jr
		dV = af
		dW = aV
		dX = aW
		dY = ae + 16
		goto B
	}
ae:
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	js = 0
	aX = js
	dO = base.B2i32(s9&1 == js)
	goto db
dc:
	if dO != 0 {
		aY = aX
		dS = af
		dT = dO
		dU = aW
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aW)))
	tb = base.B2i32(dP == 0)
	if dP == 0 {
		aY = aX
		dS = af
		dT = tb
		dU = dP
		goto p
	}
	tc = *(*int32)(unsafe.Add(a, uint32(af)))
	dQ = tc
	bu = C + 12
	bv = dP
	goto dd
de:
	m.StepsLeft = b - 1
	te = Fn7354(m, bv, dQ, bu)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		h = c
		i = aX
		j = dQ
		k = ae
		l = bu
		n = bv
		o = d
		p = e
		q = B
		r = D
		s = A
		t = f
		u = J
		v = 21
		goto a
	}
	dR = te
	goto df
dg:
	jt = base.B2i32(dR == 0)
	if dR == 0 {
		aY = aX
		dS = jt
		dT = bu
		dU = bv
		goto p
	}
	th = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ju = th
	jv = jt
	goto dh
di:
	jw = aY
	goto dj
dk:
	jx = ae
	goto dl
dm:
	fs = dY + 4
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft != 0 {
		eZ = fs
		e0 = dV
		dl = ft
		bp = dW
		bq = dX
		e1 = J
		goto cy
	}
	jy = fs
	jz = ft
	goto dn
do:
	m.StepsLeft = b - 1
	Fn3914(m, c, 16890545)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		h = c
		i = bw
		j = bx
		k = by
		l = bz
		n = bA
		o = bB
		p = bC
		q = bD
		r = bE
		s = bF
		t = bG
		u = bH
		v = 22
		goto a
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	jA = fw
	goto ds
dt:
	fL = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	fM = *(*int32)(unsafe.Add(a, uint32(bI+16)))
	if fM == 0 {
		goto t
	}
	if fM&3 != 0 {
		goto t
	}
	tq = *(*int32)(unsafe.Add(a, uint32(fM)))
	if tq&31 != 3 {
		goto t
	}
	tr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fN = fL
	fO = d1
	fP = tr
af:
	if c == 0 {
		goto ag
	}
	if c&3 != 0 {
		goto ag
	}
	bL = c + 4
g:
	d4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if d4 == 0 {
		goto gx
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(d4))))
	if tt&8220 != 0 {
		goto gy
	}
	jF = d4
gz:
	jG = jF
gA:
	fR = jG
	fS = fP
	fT = fL
	fU = fN
	jH = fO
	goto du
t:
	jB = 10
	ag = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ag == jB {
		fN = fL
		fO = ag
		fP = jB
		goto af
	}
	if ag == 0 {
		goto ah
	}
	if ag&3 != 0 {
		goto ah
	}
	bK = ag + 4
h:
	ts = *(*int32)(unsafe.Add(a, uint32(bK)))
	fN = ts
	fO = ag
	fP = ag
	goto af
ah:
	switch ag {
	case 0:
		bK = 18728596
		goto h
	default:
	case 2:
		goto gB
	case 6:
		goto gC
	}
	if ag&1 != 0 {
		goto gD
	}
	jC = 18730076
gE:
	bK = jC
	goto h
gC:
	bK = 18728592
	goto h
gB:
	bK = 18728588
	goto h
gD:
	jC = 18728524
	goto gE
ag:
	switch c {
	case 0:
		bL = 18728596
		goto g
	default:
	case 2:
		goto gF
	case 6:
		goto gG
	}
	if c&1 != 0 {
		goto gH
	}
	jD = 18730076
gI:
	bL = jD
	goto g
gG:
	bL = 18728592
	goto g
gF:
	bL = 18728588
	goto g
gH:
	jD = 18728524
	goto gI
gx:
	jG = 0
	goto gA
gy:
	jE = d4
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(jE+20)))
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(fQ))))
	if tu&8220 != 0 {
		jE = fQ
		goto gJ
	}
	jF = fQ
	goto gz
dv:
	jI = 0
	m.StepsLeft = b - 1
	tw = Fn6333(m, bI, fU, fT, fS, d2, fR, jI, jI)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		h = fR
		i = bI
		j = fS
		k = fT
		l = d0
		n = fU
		o = jH
		p = bJ
		q = d2
		r = d3
		s = fI
		t = fJ
		u = fK
		v = 23
		goto a
	}
	jJ = tw
	goto dw
dx:
	m.G0 = C + 16
	m.StepsLeft = b
	return bM
}
func Fn6402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ib, ic, id, ie, ig, y, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, it, iu, iv, iw, al, T, dK, dL, dM, dN, Z, eS, h int32
	var eT, aM, eU, eV, eW, i, c, ix, iy, iz, iA, iB, iC, iD, j, iE int32
	var iF, eX, eY, eZ, bc, iG, iH, b2, g, aa, D, G, iI, e0, e1, e2 int32
	var dO, iJ, e3, e4, iK, iL, iM, iN, iO, e5, iP, iQ, b3, e6, iR, iS int32
	var iT, iU, iV, iW, iX, dP, iY, iZ, bd, i0, e7, i1, e8, i2, i3, dQ int32
	var i4, dR, i5, i6, e9, i7, fa, i8, fb, fc, i9, ja, jb, jc, jd, je int32
	var fd, jf, jg, jh, fe, ji, be, jj, jk, ff, fg, fh, b4, w, d, jl int32
	var b5, jm, fi, fj, fk, dS, aN, jn, jo, fl, jp, dT, jq, fm, fn, fo int32
	var fp, dU, b6, jr, js, jt, b7, dV, b8, ju, jv, bf, b9, jw, fq, jx int32
	var jy, jz, jA, jB, jC, jD, jE, ca, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var fr, fs, jN, jO, ft, jP, jQ, jR, jS, jT, jU, fu, jV, jW, jX, jY int32
	var jZ, fv, j0, fw, ad, j1, cb, j2, fx, cc, aF, j3, fy, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, cd, kc, kd, ke, kf, kg, kh, ki, kj, fz, fA int32
	var kk, kl, fB, km, kn, ko, kp, kq, kr, fC, ks, kt, ku, kv, kw, fD int32
	var kx, dW, ky, kz, fE, e, E, kA, ce, kB, fF, fG, kC, fH, kD, aO int32
	var kE, cf, fI, fJ, am, ae, kF, fK, kG, kH, kI, kJ, kK, fL, kL, kM int32
	var cg, fM, kN, kO, kP, kQ, kR, kS, kT, dX, kU, kV, bg, kW, fN, kX int32
	var fO, kY, kZ, dY, k0, dZ, k1, k2, fP, k3, fQ, k4, fR, fS, k5, k6 int32
	var k7, k8, k9, la, fT, lb, lc, ld, fU, le, f, lf, lg, lh, d0, li int32
	var fV, d1, lj, d2, lk, ll, lm, ln, lo, fW, lp, lq, fX, fY, lr, ls int32
	var lt, lu, lv, lw, lx, fZ, ly, lz, f0, lA, ch, ci, lB, lC, f1, cj int32
	var lD, f2, lE, lF, f3, d3, lG, lH, lI, lJ, lK, lL, lM, f4, lN, lO int32
	var lP, f5, lQ, af, lR, lS, lT, lU, f6, aP, ck, lV, cl, lW, lX, cm int32
	var bh, bi, lY, lZ, l7, cn, l8, f7, l9, f8, f9, aQ, co, cp, cq, ma int32
	var ga, gb, gc, gd, d4, d5, cr, cs, mb, d6, ct, ge, gf, gg, gh, F int32
	var gi, ag, gj, cu, mc, an, md, gk, bj, d7, gl, cv, d8, bk, me, d9 int32
	var ea, gm, gn, eb, aR, mf, ec, mg, mh, mi, mj, mk, gp, ml, mm, gq int32
	var gr, mn, mo, mp, mq, mr, ms, mt, gs, mu, mv, gt, mw, cw, cx, mx int32
	var my, gu, cy, mz, gv, mA, mB, gw, ed, mC, mD, mE, mF, mG, mH, mI int32
	var gx, mJ, mK, mL, gy, mM, ah, mN, mO, gz, mP, gA, aS, cz, mQ, cA int32
	var mR, mS, cB, bl, bm, mT, mU, mV, cC, mW, gB, mX, gC, gD, aT, cD int32
	var cE, cF, gE, mY, gF, ee, ef, bn, bo, cG, mZ, eg, cH, gG, eh, ei int32
	var ej, m0, U, aU, ao, ap, aq, m1, m2, m3, ek, ar, cI, bp, bq, br int32
	var m4, m5, m6, el, gH, as, gI, gJ, cJ, cK, m7, aV, cL, m8, gK, gL int32
	var ab, gM, cM, em, bs, m9, na, cN, nb, en, eo, gN, gO, ep, aW, nc int32
	var eq, nd, ne, nf, ng, nh, gP, ni, nj, gQ, gR, nk, nl, nm, nn, no int32
	var np, nq, gS, nr, ns, gT, nt, cO, cP, nu, nv, gU, cQ, nw, gV, nx int32
	var ny, gW, er, nz, nA, nB, nC, nD, nE, nF, gX, nG, nH, nI, gY, nJ int32
	var ai, nK, nL, gZ, nM, g0, aX, cR, nN, cS, nO, nP, cT, bt, bu, nQ int32
	var nR, nS, cU, nT, g1, nU, g2, g3, aY, cV, cW, cX, g4, nV, g5, es int32
	var bv, bw, bx, cY, nW, aG, nX, g6, g7, g8, at, aZ, a0, a1, a2, nY int32
	var nZ, V, au, H, I, J, A, B, n0, cZ, n1, g9, ha, n2, a3, c0 int32
	var n3, hb, hc, ac, hd, et, by, c1, n4, n5, c2, n6, eu, ev, he, hf int32
	var ew, a4, n7, ex, n8, n9, oa, ob, oc, hg, od, oe, hh, hi, of, og int32
	var oh, oi, oj, ok, ol, hj, om, on, hk, oo, c3, c4, op, oq, hl, c5 int32
	var or, hm, os, ot, hn, ey, ou, ov, ow, ox, oy, oz, oA, ho, oB, oC int32
	var oD, hp, oE, aj, oF, oG, hq, oH, hr, a5, c6, oI, c7, oJ, oK, c8 int32
	var bz, bA, oL, oM, oN, c9, oO, hs, oP, ht, hu, a6, da, db, dc, hv int32
	var oQ, hw, ez, bB, bC, bD, dd, oR, aH, oS, hx, hy, hz, a7, bE, bF int32
	var bG, bH, oT, oU, hA, a8, av, aw, ax, ay, oV, oW, oX, oY, oZ, o0 int32
	var aI, o1, o2, o3, o4, o5, o6, o7, v, aJ, hB, S, aK, hC, K, o8 int32
	var o9, pa, pb, pc, pd, pe, a9, pf, pg, hD, bI, bJ, ph, pi, bK, hE int32
	var eA, de, hF, eB, hG, hH, df, dg, bL, pj, eC, hI, dh, pk, hJ, eD int32
	var pl, pm, pn, po, pp, hK, pq, pr, hL, hM, ps, pt, pu, pv, pw, px int32
	var py, hN, pz, pA, hO, pB, di, dj, pC, pD, hP, dk, pE, hQ, pF, pG int32
	var hR, eE, pH, pI, pJ, pK, pL, pM, pN, hS, pO, pP, pQ, hT, pR, ak int32
	var pS, pT, pU, pV, hU, ba, dl, pW, eF, pX, dm, bM, bN, pY, pZ, hV int32
	var p0, dn, p1, p2, hW, do, bb, dp, dq, hX, p3, hY, dr, ds, dt, du int32
	var dv, p4, p5, dw, p6, p7, p8, eG, p9, bO, bP, bQ, bR, bS, qa, qb int32
	var dx, qc, qd, qe, dy, dz, dA, dB, dC, dD, qf, qg, eH, qh, qi, qj int32
	var bT, bU, bV, bW, bX, bY, bZ, qk, ql, qm, qn, qo, qp, aL, qq, qr int32
	var qs, hZ, qt, b0, qu, h0, qv, qw, qx, eI, qy, eJ, dE, eK, eL, eM int32
	var eN, eO, eP, qz, qA, qB, L, W, N, O, P, C, Q, R, qC, qD int32
	var qE, b1, qF, h1, qG, qH, qI, h2, dF, qJ, qK, qL, qM, qN, qO, h3 int32
	var qP, qQ, dG, eQ, qR, qS, qT, qU, qV, qW, qX, qY, h4, qZ, q0, h5 int32
	var q1, q2, q3, q4, q5, q6, q7, h6, q8, q9, ra, h7, rb, h8, X, Y int32
	var az, aA, aB, aC, aD, aE, rc, rd, eR, re, rf, rg, h9, rh, ia, dH int32
	var dI, dJ, ri, k, l, n, o, p, q, r, s, t, u, rj, rk, rl int32
	var rm, rn, ro, z, rp, rq, rr int32
	x = 0
	ib = m.G1
	if ib == 2 {
		goto Y
	}
	al = l0
	T = l1
	dK = l2
	dL = l3
	dM = l4
	dN = l5
	Z = l6
	eS = x
	h = x
	eT = x
	aM = x
	eU = x
	eV = x
	eW = x
	i = x
	c = x
Z:
	ix = m.G1
	if ix == 2 {
		goto aa
	}
	j = x
ab:
	iE = m.G1
	if iE == 0 {
		goto ac
	}
	b2 = eS
	g = eT
	aa = eU
	D = eV
	G = eW
ad:
	iI = m.G1
	if iI == 0 {
		goto ae
	}
	dO = b2
af:
	iJ = m.G1
	e3 = 0
	if base.B2i32(iJ == e3)|base.B2i32(j == e3) != 0 {
		goto ag
	}
	be = aM
ah:
	jj = m.G1
	if jj == 0 {
		goto ai
	}
	fg = dO
	fh = aa
aj:
	b4 = fg
	w = be
	d = fh
g:
	jl = m.G1
	if jl != 0 {
		goto ak
	}
	b5 = base.B2i32(d == 0)
al:
	jm = m.G1
	if jm == 0 {
		goto am
	}
	aN = b5
an:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(j == 1) != 0 {
		goto ao
	}
	dT = T
ap:
	jq = m.G1
	if jq == 0 {
		goto aq
	}
	dU = al
	b6 = dT
ar:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(j == 2) != 0 {
		goto as
	}
at:
	jt = m.G1
	if jt == 0 {
		goto au
	}
	b7 = dU
	dV = b6
	b8 = aN
t:
	ju = m.G1
	if ju == 0 {
		goto av
	}
	bf = b7
	b9 = dV
aw:
	jw = m.G1
	if b9 != 0 {
		goto ax
	}
	fq = 1
ay:
	if fq != 0 {
		goto az
	}
	ad = bf
aA:
	j1 = m.G1
	if j1 == 0 {
		goto aB
	}
	cc = b9
	aF = b8
aC:
	j3 = m.G1
	if Z != 0 {
		goto aD
	}
	fy = 1
aE:
	if fy != 0 {
		goto aF
	}
	e = ad
	E = cc
aG:
	kA = m.G1
	if kA != 0 {
		goto aH
	}
	ce = base.B2i32(E == 0)
aI:
	kB = m.G1
	if kB == 0 {
		goto aJ
	}
	am = ce
	ae = aF
aK:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(j == 5) != 0 {
		goto aL
	}
	f = w
aM:
	lf = m.G1
	if lf == 0 {
		goto aN
	}
	d0 = E
aO:
	li = m.G1
	if li == 0 {
		goto aP
	}
	d1 = d0
aQ:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(j == 6) != 0 {
		goto aR
	}
	af = am
aS:
	lR = m.G1
	if lR == 0 {
		goto aT
	}
	aP = d1
	ck = ae
aU:
	lV = m.G1
	if lV == 0 {
		goto aV
	}
	cm = af
	bh = ck
	bi = h
aW:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(j == 7) != 0 {
		goto aX
	}
	cn = cm
aY:
	l8 = m.G1
	if l8 == 0 {
		goto aZ
	}
	f8 = aP
	f9 = cn
a0:
	aQ = f8
	co = f9
	cp = bh
	cq = bi
h:
	ma = m.G1
	if ma != 0 {
		goto a1
	}
	ga = g + 16
	if aQ != 0 {
		goto a2
	}
	gb = ga
a3:
	gc = ga
	gd = gb
a4:
	d4 = gc
	d5 = cp
	cr = cq
	cs = gd
u:
	mb = m.G1
	if mb == 0 {
		goto a5
	}
	gf = cs
	gg = d4
	gh = d5
a6:
	F = gf
	gi = gg
	ag = gh
	gj = cr
	cu = i
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = m.G1
	if mc == 0 {
		goto a8
	}
	cv = gi
	d8 = gj
	bk = cu
a9:
	me = m.G1
	if me == 0 {
		goto ba
	}
	eb = cv
	aR = d8
bb:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(j == 8) != 0 {
		goto bc
	}
	ah = ag
bd:
	mN = m.G1
	if mN == 0 {
		goto be
	}
	aS = eb
	cz = bk
bf:
	mQ = m.G1
	if mQ == 0 {
		goto bg
	}
	cB = ah
	bl = aR
	bm = cz
bh:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(j == 9) != 0 {
		goto bi
	}
	cC = cB
bj:
	mW = m.G1
	if mW == 0 {
		goto bk
	}
	gC = aS
	gD = cC
bl:
	aT = gC
	cD = gD
	cE = bl
	cF = bm
i:
	if aT != 0 {
		goto bm
	}
	gE = F + 16
bn:
	mY = m.G1
	if mY != 0 {
		goto bo
	}
	gF = gE
bp:
	ee = aT
	ef = cD
	bn = cE
	bo = cF
	cG = gF
v:
	mZ = m.G1
	if mZ == 0 {
		goto bq
	}
	eh = cG
	ei = ee
	ej = ef
br:
	m0 = m.G1
	if m0 == 0 {
		L = e
		W = eh
		N = ei
		O = ej
		P = bn
		C = f
		Q = bo
		R = c
		goto b
	}
	U = eh
	aU = ei
	ao = ej
	ap = bn
	aq = bo
j:
	m1 = m.G1
	if m1 == 0 {
		goto bs
	}
	ar = U
	cI = aU
	bp = ao
	bq = ap
	br = aq
bt:
	m4 = m.G1
	if m4 == 0 {
		goto bu
	}
	gH = cI
bv:
	as = ar
	gI = gH
	gJ = bp
	cJ = bq
	cK = br
bw:
	m7 = m.G1
	if m7 == 0 {
		goto bx
	}
	aV = gI
	cL = gJ
by:
	m8 = m.G1
	if m8 == 0 {
		goto bz
	}
	gL = cL
bA:
	ab = aV
	gM = gL
	cM = cJ
	em = cK
	bs = c
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = m.G1
	if m9 == 0 {
		goto bC
	}
	cN = gM
bD:
	nb = m.G1
	if nb == 0 {
		goto bE
	}
	ep = cN
	aW = em
bF:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(j == 10) != 0 {
		goto bG
	}
	ai = cM
bH:
	nK = m.G1
	if nK == 0 {
		goto bI
	}
	aX = ep
	cR = bs
bJ:
	nN = m.G1
	if nN == 0 {
		goto bK
	}
	cT = ai
	bt = aW
	bu = cR
bL:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(j == 11) != 0 {
		goto bM
	}
	cU = cT
bN:
	nT = m.G1
	if nT == 0 {
		goto bO
	}
	g2 = aX
	g3 = cU
bP:
	aY = g2
	cV = g3
	cW = bt
	cX = bu
k:
	if aY != 0 {
		goto bQ
	}
	g4 = ab + 16
bR:
	nV = m.G1
	if nV != 0 {
		goto bS
	}
	g5 = g4
bT:
	es = aY
	bv = cV
	bw = cW
	bx = cX
	cY = g5
w:
	nW = m.G1
	if nW == 0 {
		goto bU
	}
	g7 = cY
	g8 = es
bV:
	at = g7
	aZ = g8
	a0 = bv
	a1 = bw
	a2 = bx
l:
	nY = m.G1
	if nY == 0 {
		goto bW
	}
	V = as
	au = at
	H = aZ
	I = a0
	J = f
	A = a1
	B = a2
c:
	n0 = m.G1
	if n0 != 0 {
		goto bX
	}
	cZ = base.B2i32(g == 0)
bY:
	n1 = m.G1
	if n1 == 0 {
		goto bZ
	}
	a3 = V
	c0 = cZ
b0:
	n3 = m.G1
	if n3 == 0 {
		goto b1
	}
	hc = c0
b2:
	ac = a3
	hd = hc
	et = H
	by = I
	c1 = J
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = m.G1
	if n4 == 0 {
		goto b4
	}
	c2 = hd
b5:
	n6 = m.G1
	if n6 == 0 {
		goto b6
	}
	ew = c2
	a4 = et
b7:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(j == 12) != 0 {
		goto b8
	}
	aj = c1
b9:
	oF = m.G1
	if oF == 0 {
		goto ca
	}
	a5 = ew
	c6 = by
cb:
	oI = m.G1
	if oI == 0 {
		goto cc
	}
	c8 = a4
	bz = c6
	bA = aj
cd:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(j == 13) != 0 {
		goto ce
	}
	c9 = c8
cf:
	oO = m.G1
	if oO == 0 {
		goto cg
	}
	ht = a5
	hu = c9
ch:
	a6 = ht
	da = hu
	db = bz
	dc = bA
m:
	if a6 != 0 {
		goto ci
	}
	hv = ac + 16
cj:
	oQ = m.G1
	if oQ != 0 {
		goto ck
	}
	hw = hv
cl:
	ez = a6
	bB = da
	bC = db
	bD = dc
	dd = hw
x:
	oR = m.G1
	if oR == 0 {
		goto cm
	}
	hy = dd
	hz = ez
cn:
	a7 = hy
	bE = hz
	bF = bB
	bG = bC
	bH = bD
n:
	oT = m.G1
	if oT == 0 {
		goto co
	}
	hA = a7
cp:
	a8 = hA
	av = bE
	aw = bF
	ax = bG
	ay = bH
o:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(j == 14) != 0 {
		goto cq
	}
	b0 = a8
cr:
	qu = m.G1
	if b0 != 0 {
		goto cs
	}
	h0 = 1
ct:
	if h0 == 0 {
		X = e
		Y = b0
		az = av
		aA = aw
		aB = ax
		aC = ay
		aD = A
		aE = B
		goto d
	}
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(j == 15) != 0 {
		goto cu
	}
	eI = b0
cv:
	qy = m.G1
	if qy == 0 {
		X = e
		Y = eI
		az = av
		aA = aw
		aB = ax
		aC = ay
		aD = A
		aE = B
		goto d
	}
	eJ = e
	dE = eI
	eK = av
	eL = aw
	eM = ax
	eN = ay
	eO = A
	eP = B
cw:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(j == 16) != 0 {
		goto cx
	}
cy:
	qB = m.G1
	if qB == 0 {
		goto cz
	}
	L = eJ
	W = dE
	N = eK
	O = eL
	P = eM
	C = eN
	Q = eO
	R = eP
b:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(j == 17) != 0 {
		goto cA
	}
	b1 = W
cB:
	qF = m.G1
	if b1 != 0 {
		goto cC
	}
	h1 = 1
cD:
	if h1 != 0 {
		goto cE
	}
	dF = b1
cF:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(j == 19) != 0 {
		goto cG
	}
	h8 = dF
cH:
	X = L
	Y = h8
	az = N
	aA = O
	aB = P
	aC = C
	aD = Q
	aE = R
d:
	rc = m.G1
	if rc == 0 {
		goto cI
	}
	eR = az
cJ:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(j == 20) != 0 {
		goto cK
	}
	h9 = X
cL:
	rh = m.G1
	if rh != 0 {
		goto cM
	}
	ia = Y
cN:
	dH = h9
	dI = Y
	dJ = ia
p:
	ri = m.G1
	if ri == 0 {
		goto cO
	}
cP:
	m.StepsLeft = b
	return
Y:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + -64
	ig = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(y)))
	ii = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(y)+16))
	il = *(*int32)(unsafe.Add(a, uint32(y)+20))
	im = *(*int32)(unsafe.Add(a, uint32(y)+24))
	in = *(*int32)(unsafe.Add(a, uint32(y)+28))
	io = *(*int32)(unsafe.Add(a, uint32(y)+32))
	ip = *(*int32)(unsafe.Add(a, uint32(y)+36))
	iq = *(*int32)(unsafe.Add(a, uint32(y)+40))
	ir = *(*int32)(unsafe.Add(a, uint32(y)+44))
	is = *(*int32)(unsafe.Add(a, uint32(y)+48))
	it = *(*int32)(unsafe.Add(a, uint32(y)+52))
	iu = *(*int32)(unsafe.Add(a, uint32(y)+56))
	iv = *(*int32)(unsafe.Add(a, uint32(y)+60))
	iw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	al = ih
	T = iw
	dK = ii
	dL = ij
	dM = ik
	dN = il
	Z = im
	eS = in
	h = io
	eT = ip
	aM = iq
	eU = ir
	eV = is
	eW = it
	i = iu
	c = iv
	goto Z
a:
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = u
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn + 4
	ro = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dM
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = t
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr - -64
	m.StepsLeft = b
	return
aa:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	j = iD
	goto ab
ac:
	iF = m.G0
	eX = iF - 16
	m.G0 = eX
	eY = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if T == 0 {
		goto y
	}
	if T&3 != 0 {
		goto y
	}
	bc = T + 4
f:
	iG = *(*int32)(unsafe.Add(a, uint32(bc)))
	iH = *(*int32)(unsafe.Add(a, uint32(al+8)))
	b2 = base.B2i32(eY == 0)
	g = iH
	aa = eY
	D = iG
	G = eX
	goto ad
y:
	switch T {
	case 0:
		bc = 18728596
		goto f
	default:
	case 2:
		goto cQ
	case 6:
		goto cR
	}
	if T&1 != 0 {
		goto cS
	}
	eZ = 18730076
cT:
	bc = eZ
	goto f
cR:
	bc = 18728592
	goto f
cQ:
	bc = 18728588
	goto f
cS:
	eZ = 18728524
	goto cT
ae:
	if b2 != 0 {
		b4 = b2
		w = aM
		d = aa
		goto g
	}
	e0 = aa & 3
	if e0 != 0 {
		b4 = e0
		w = aM
		d = aa
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	e2 = base.B2i32(e1&31 != 3)
	if e1&31 != 3 {
		b4 = e2
		w = aM
		d = aa
		goto g
	}
	dO = e2
	goto af
ag:
	e4 = 0
	iK = m.G1
	if iK == 2 {
		goto cU
	}
	b3 = aa
	e6 = e4
cV:
	iR = m.G1
	if iR == 2 {
		goto cW
	}
	dP = e4
cX:
	iY = m.G1
	if iY == 0 {
		goto cY
	}
	bd = e6
cZ:
	i0 = m.G1
	if bd != 0 {
		goto c0
	}
	e7 = 1
c1:
	if e7 != 0 {
		goto c2
	}
	dR = bd
c3:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(dP == 1) != 0 {
		goto c4
	}
	fa = b3
c5:
	i8 = m.G1
	if i8 == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ji = m.G1
	if ji == 1 {
		k = al
		l = T
		n = Z
		o = dO
		p = h
		q = aM
		r = aa
		s = i
		t = c
		u = 0
		goto a
	}
	be = fe
	goto ah
cU:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 8
	iO = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(e5)))
	iQ = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	b3 = iP
	e6 = iQ
	goto cV
A:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = fc
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = b3
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = fb
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	fe = 0
	goto z
cW:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dP = iX
	goto cX
cY:
	iZ = *(*int32)(unsafe.Add(a, _consts[64]))
	bd = iZ
	goto cZ
c0:
	e7 = i0
	goto c1
c2:
	i1 = m.G1
	e8 = 0
	if base.B2i32(i1 == e8)|base.B2i32(dP == e8) != 0 {
		goto c7
	}
	dQ = bd
c8:
	i4 = m.G1
	if i4 == 0 {
		goto c9
	}
da:
	dR = dQ
	goto c3
c7:
	m.StepsLeft = b - 1
	i2 = Fn7829(m, 16910577, 17)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		fb = bd
		fc = 0
		goto A
	}
	dQ = i2
	goto c8
c9:
	*(*int32)(unsafe.Add(a, _consts[64])) = dQ
	goto da
c4:
	m.StepsLeft = b - 1
	i6 = Fn8378(m, b3, dR)
	a = m.M
	b = m.StepsLeft
	e9 = 1
	i7 = m.G1
	if i7 == e9 {
		fb = dR
		fc = e9
		goto A
	}
	fa = i6
	goto c5
c6:
	fe = fa
	goto z
ai:
	jk = base.B2i32(be == 2)
	if be == 2 {
		goto db
	}
	ff = be
dc:
	fg = jk
	fh = ff
	goto aj
db:
	ff = aa
	goto dc
ak:
	b5 = b4
	goto al
am:
	if b5 != 0 {
		dS = b5
		goto B
	}
	fi = d & 3
	if fi != 0 {
		dS = fi
		goto B
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	fk = base.B2i32(fj&31 == 3)
	if fj&31 == 3 {
		b7 = al
		dV = T
		b8 = fk
		goto t
	}
	dS = fk
B:
	aN = dS
	goto an
ao:
	m.StepsLeft = b - 1
	jo = Fn5966(m, T, d)
	a = m.M
	b = m.StepsLeft
	fl = 1
	jp = m.G1
	if jp == fl {
		k = al
		l = T
		n = Z
		o = aN
		p = h
		q = w
		r = d
		s = i
		t = c
		u = fl
		goto a
	}
	dT = jo
	goto ap
aq:
	fm = dT & -3
	if fm != 0 {
		b7 = al
		dV = fm
		b8 = aN
		goto t
	}
	fn = *(*int32)(unsafe.Add(a, _consts[7]))
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	fp = base.B2i32(fo&8223 == 8194)
	if fo&8223 == 8194 {
		eJ = fp
		dE = fn
		eK = Z
		eL = aN
		eM = h
		eN = w
		eO = i
		eP = c
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	dU = fp
	b6 = fn
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3887(m, b6, 16994086, G)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		k = dU
		l = b6
		n = Z
		o = aN
		p = h
		q = w
		r = d
		s = i
		t = c
		u = 2
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	jv = *(*int32)(unsafe.Add(a, uint32(b7+16)))
	bf = jv
	b9 = base.B2i32(Z == 0)
	goto aw
ax:
	fq = jw
	goto ay
az:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(j == 3) != 0 {
		goto dd
	}
	fw = bf
de:
	ad = fw
	goto aA
dd:
	jy = m.G1
	if jy == 2 {
		goto df
	}
	ca = bf
dg:
	jF = m.G1
	jG = m.G1
	if jG == 2 {
		goto dh
	}
	fr = 0
di:
	if base.B2i32(jF == 0)|base.B2i32(fr == 0) != 0 {
		goto dj
	}
	ft = ca
dk:
	jP = m.G1
	if jP == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	j0 = m.G1
	if j0 == 1 {
		k = bf
		l = b9
		n = Z
		o = b8
		p = h
		q = w
		r = d
		s = i
		t = c
		u = 3
		goto a
	}
	fw = fv
	goto de
df:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	ca = jE
	goto dg
dm:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = fs
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	fu = 4
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + fu
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = ca
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + fu
	fv = 0
	goto C
dh:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	fr = jM
	goto di
dj:
	fs = 0
	m.StepsLeft = b - 1
	jN = Fn8561(m, ca, fs)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		goto dm
	}
	ft = jN
	goto dk
dl:
	fv = ft
	goto C
aB:
	cb = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	if cb == 0 {
		goto dn
	}
	if cb&3 != 0 {
		goto do
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	fx = base.B2i32(j2&31 == 3)
	if fx == 0 {
		goto dp
	}
	cc = cb
	aF = fx
	goto aC
dn:
	dH = ad
	dI = g
	dJ = D
	goto p
do:
	dH = ad
	dI = g
	dJ = D
	goto p
dp:
	dH = ad
	dI = g
	dJ = D
	goto p
aD:
	fy = j3
	goto aE
aF:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(j == 4) != 0 {
		goto dq
	}
	dW = ad
dr:
	ky = m.G1
	if ky != 0 {
		goto ds
	}
	kz = *(*int32)(unsafe.Add(a, uint32(dW+16)))
	fE = kz
dt:
	e = dW
	E = fE
	goto aG
dq:
	j5 = m.G1
	if j5 == 2 {
		goto du
	}
	cd = ad
dv:
	kc = m.G1
	kd = m.G1
	if kd == 2 {
		goto dw
	}
	fz = 0
dx:
	if base.B2i32(kc == 0)|base.B2i32(fz == 0) != 0 {
		goto dy
	}
	fB = cd
dz:
	km = m.G1
	if km == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	kx = m.G1
	if kx == 1 {
		k = ad
		l = cc
		n = Z
		o = aF
		p = h
		q = w
		r = d
		s = i
		t = c
		u = 4
		goto a
	}
	dW = fD
	goto dr
du:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	cd = kb
	goto dv
dB:
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = fA
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	fC = 4
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + fC
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = cd
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + fC
	fD = 0
	goto D
dw:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	fz = kj
	goto dx
dy:
	fA = 0
	m.StepsLeft = b - 1
	kk = Fn8561(m, cd, fA)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		goto dB
	}
	fB = kk
	goto dz
dA:
	fD = fB
	goto D
ds:
	fE = cc
	goto dt
aH:
	ce = Z
	goto aI
aJ:
	if ce != 0 {
		V = E
		au = ce
		H = aF
		I = h
		J = w
		A = i
		B = c
		goto c
	}
	fF = E & 3
	if fF != 0 {
		V = E
		au = fF
		H = aF
		I = h
		J = w
		A = i
		B = c
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(E)))
	kC = base.B2i32(fG&8223 != 8195)
	if fG&8223 != 8195 {
		V = E
		au = kC
		H = aF
		I = h
		J = w
		A = i
		B = c
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	kD = base.B2i32(fH&31 != 28)
	if fH&31 != 28 {
		V = E
		au = kD
		H = aF
		I = h
		J = w
		A = i
		B = c
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	kE = base.B2i32(aO == 0)
	if aO == 0 {
		V = E
		au = aO
		H = kE
		I = h
		J = w
		A = i
		B = c
		goto c
	}
	cf = aO & 3
	if cf != 0 {
		V = E
		au = aO
		H = cf
		I = h
		J = w
		A = i
		B = c
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aO)))
	fJ = base.B2i32(fI&8223 != 8195)
	if fI&8223 != 8195 {
		V = E
		au = fJ
		H = cf
		I = h
		J = w
		A = i
		B = c
		goto c
	}
	am = fJ
	ae = cf
	goto aK
aL:
	fK = 0
	kG = m.G1
	if kG == 2 {
		goto dC
	}
	cg = E
	fM = fK
dD:
	kN = m.G1
	if kN == 2 {
		goto dE
	}
	dX = fK
dF:
	kU = m.G1
	if kU == 0 {
		goto dG
	}
	bg = fM
dH:
	kW = m.G1
	if bg != 0 {
		goto dI
	}
	fN = 1
dJ:
	if fN != 0 {
		goto dK
	}
	dZ = bg
dL:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(dX == 1) != 0 {
		goto dM
	}
	fQ = cg
dN:
	k4 = m.G1
	if k4 == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	le = m.G1
	if le == 1 {
		k = e
		l = E
		n = am
		o = ae
		p = h
		q = w
		r = d
		s = i
		t = c
		u = 5
		goto a
	}
	f = fU
	goto aM
dC:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 8
	kK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(fL)))
	kM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	cg = kL
	fM = kM
	goto dD
F:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = fS
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = cg
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = fR
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 8
	fU = 0
	goto E
dE:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	dX = kT
	goto dF
dG:
	kV = *(*int32)(unsafe.Add(a, _consts[64]))
	bg = kV
	goto dH
dI:
	fN = kW
	goto dJ
dK:
	kX = m.G1
	fO = 0
	if base.B2i32(kX == fO)|base.B2i32(dX == fO) != 0 {
		goto dP
	}
	dY = bg
dQ:
	k0 = m.G1
	if k0 == 0 {
		goto dR
	}
dS:
	dZ = dY
	goto dL
dP:
	m.StepsLeft = b - 1
	kY = Fn7829(m, 16910577, 17)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		fR = bg
		fS = 0
		goto F
	}
	dY = kY
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, _consts[64])) = dY
	goto dS
dM:
	m.StepsLeft = b - 1
	k2 = Fn8378(m, cg, dZ)
	a = m.M
	b = m.StepsLeft
	fP = 1
	k3 = m.G1
	if k3 == fP {
		fR = dZ
		fS = fP
		goto F
	}
	fQ = k2
	goto dN
dO:
	fU = fQ
	goto E
aN:
	if f == 0 {
		goto dT
	}
	if f&3 != 0 {
		goto dU
	}
	lg = *(*int32)(unsafe.Add(a, uint32(f)))
	if lg&31 != 3 {
		goto dV
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	d0 = base.B2i32(lh&1 == 0)
	goto aO
dT:
	X = e
	Y = g
	az = am
	aA = ae
	aB = h
	aC = f
	aD = i
	aE = c
	goto d
dU:
	X = e
	Y = g
	az = am
	aA = ae
	aB = h
	aC = f
	aD = i
	aE = c
	goto d
dV:
	X = e
	Y = g
	az = am
	aA = ae
	aB = h
	aC = f
	aD = i
	aE = c
	goto d
aP:
	if d0 == 0 {
		goto dW
	}
dX:
	d4 = am
	d5 = ae
	cr = h
	cs = g + 16
	goto u
dY:
	d1 = fV
	goto aQ
dW:
	fV = *(*int32)(unsafe.Add(a, uint32(g+96)))
	if fV != 0 {
		goto dY
	}
	goto dX
aR:
	d2 = 0
	lk = m.G1
	if lk == 2 {
		goto dZ
	}
	fX = d2
	fY = d2
d0:
	lr = m.G1
	if lr == 2 {
		goto d1
	}
	fZ = d2
d2:
	ly = m.G1
	if ly == 0 {
		goto d3
	}
	ch = fX
	ci = fY
d4:
	lB = m.G1
	if lB == 0 {
		goto d5
	}
	cj = ch
d6:
	lD = m.G1
	f2 = 0
	if base.B2i32(lD == f2)|base.B2i32(fZ == f2) != 0 {
		goto d7
	}
	f3 = cj
d8:
	d3 = f3
G:
	lG = m.G1
	if lG == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	lQ = m.G1
	if lQ == 1 {
		k = e
		l = d1
		n = am
		o = ae
		p = h
		q = f
		r = d
		s = i
		t = c
		u = 6
		goto a
	}
	af = f5
	goto aS
dZ:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 8
	lo = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = *(*int32)(unsafe.Add(a, uint32(fW)))
	lq = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	fX = lp
	fY = lq
	goto d0
ea:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = 0
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cj
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = ci
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 8
	f5 = 0
	goto H
d1:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	fZ = lx
	goto d2
d3:
	lz = m.G0
	f0 = lz - 16
	m.G0 = f0
	lA = *(*int32)(unsafe.Add(a, _consts[62]))
	ch = lA
	ci = f0
	goto d4
d5:
	if ch == 0 {
		goto eb
	}
	lC = *(*int32)(unsafe.Add(a, _consts[63]))
	if lC == 0 {
		d3 = ch
		goto G
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = f1
	cj = f1
	goto d6
eb:
	d3 = 18712896
	goto G
d7:
	m.StepsLeft = b - 1
	lE = Fn8755(m, cj)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		goto ea
	}
	f3 = lE
	goto d8
d9:
	m.G0 = ci + 16
	f5 = d3
	goto H
aT:
	if af == 0 {
		goto I
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(af+72))))
	if lS != 0 {
		goto I
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(af+73))))
	if lT == 0 {
		d4 = af
		d5 = ae
		cr = h
		cs = g + 16
		goto u
	}
I:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	f6 = 0
	aP = f6
	ck = base.B2i32(lU&1 == f6)
	goto aU
aV:
	if ck != 0 {
		aQ = aP
		co = af
		cp = ck
		cq = h
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g+96)))
	lW = base.B2i32(cl == 0)
	if cl == 0 {
		aQ = aP
		co = af
		cp = cl
		cq = lW
		goto h
	}
	lX = *(*int32)(unsafe.Add(a, uint32(af)))
	cm = lX
	bh = cl
	bi = G + 12
	goto aW
aX:
	m.StepsLeft = b - 1
	lZ = Fn7354(m, bh, cm, bi)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		k = e
		l = aP
		n = cm
		o = bh
		p = bi
		q = f
		r = d
		s = i
		t = c
		u = 7
		goto a
	}
	cn = lZ
	goto aY
aZ:
	f7 = base.B2i32(cn == 0)
	if cn == 0 {
		aQ = aP
		co = f7
		cp = bh
		cq = bi
		goto h
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f8 = l9
	f9 = f7
	goto a0
a1:
	gc = co
	gd = aQ
	goto a4
a2:
	gb = aQ
	goto a3
a5:
	d6 = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(d6)))
	ge = base.B2i32(ct&31 != 28)
	if ct&31 != 28 {
		L = e
		W = d6
		N = ge
		O = ct
		P = cr
		C = f
		Q = i
		R = c
		goto b
	}
	gf = d6
	gg = ge
	gh = ct
	goto a6
a8:
	an = *(*int32)(unsafe.Add(a, uint32(F+4)))
	md = base.B2i32(an == 0)
	if an == 0 {
		U = F
		aU = an
		ao = ag
		ap = md
		aq = cu
		goto j
	}
	gk = an & 3
	if gk != 0 {
		U = F
		aU = an
		ao = ag
		ap = gk
		aq = cu
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(an)))
	d7 = base.B2i32(bj&31 != 3)
	if bj&31 != 3 {
		U = F
		aU = an
		ao = ag
		ap = bj
		aq = d7
		goto j
	}
	gl = base.B2i32(bj&8192 == 0)
	if bj&8192 == 0 {
		ar = F
		cI = an
		bp = ag
		bq = gl
		br = d7
		goto bt
	}
	cv = base.B2i32(ag&65536 == 0)
	d8 = gl
	bk = d7
	goto a9
ba:
	if cv == 0 {
		goto ec
	}
	gm = cv
	gn = d8
ed:
	ee = gm
	ef = ag
	bn = gn
	bo = bk
	cG = F + 16
	goto v
ee:
	eb = ea
	aR = d9
	goto bb
ec:
	d9 = F + 96
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ea != 0 {
		goto ee
	}
	gm = ea
	gn = d9
	goto ed
bc:
	ec = 0
	mg = m.G1
	if mg == 2 {
		goto ef
	}
	gq = ec
	gr = ec
eg:
	mn = m.G1
	if mn == 2 {
		goto eh
	}
	gs = ec
ei:
	mu = m.G1
	if mu == 0 {
		goto ej
	}
	cw = gq
	cx = gr
ek:
	mx = m.G1
	if mx == 0 {
		goto el
	}
	cy = cw
em:
	mz = m.G1
	gv = 0
	if base.B2i32(mz == gv)|base.B2i32(gs == gv) != 0 {
		goto en
	}
	gw = cy
eo:
	ed = gw
J:
	mC = m.G1
	if mC == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	mM = m.G1
	if mM == 1 {
		k = e
		l = F
		n = eb
		o = ag
		p = aR
		q = f
		r = d
		s = bk
		t = c
		u = 8
		goto a
	}
	ah = gy
	goto bd
ef:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 8
	mk = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(mk)))
	ml = *(*int32)(unsafe.Add(a, uint32(gp)))
	mm = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	gq = ml
	gr = mm
	goto eg
eq:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = 0
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = cy
	*(*int32)(unsafe.Add(a, uint32(gx)+4)) = cx
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 8
	gy = 0
	goto K
eh:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	gs = mt
	goto ei
ej:
	mv = m.G0
	gt = mv - 16
	m.G0 = gt
	mw = *(*int32)(unsafe.Add(a, _consts[62]))
	cw = mw
	cx = gt
	goto ek
el:
	if cw == 0 {
		goto er
	}
	my = *(*int32)(unsafe.Add(a, _consts[63]))
	if my == 0 {
		ed = cw
		goto J
	}
	gu = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = gu
	cy = gu
	goto em
er:
	ed = 18712896
	goto J
en:
	m.StepsLeft = b - 1
	mA = Fn8755(m, cy)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		goto eq
	}
	gw = mA
	goto eo
ep:
	m.G0 = cx + 16
	gy = ed
	goto K
be:
	if ah == 0 {
		goto L
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(ah+72))))
	if mO != 0 {
		goto L
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(ah+73))))
	if gz == 0 {
		ee = gz
		ef = ah
		bn = aR
		bo = bk
		cG = F + 16
		goto v
	}
L:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	gA = 0
	aS = gA
	cz = base.B2i32(mP&1 == gA)
	goto bf
bg:
	if cz != 0 {
		aT = aS
		cD = ah
		cE = aR
		cF = cz
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aR)))
	mR = base.B2i32(cA == 0)
	if cA == 0 {
		aT = aS
		cD = ah
		cE = cA
		cF = mR
		goto i
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ah)))
	cB = mS
	bl = cA
	bm = G + 12
	goto bh
bi:
	m.StepsLeft = b - 1
	mU = Fn7354(m, bl, cB, bm)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		k = e
		l = F
		n = aS
		o = cB
		p = bl
		q = f
		r = d
		s = bm
		t = c
		u = 9
		goto a
	}
	cC = mU
	goto bj
bk:
	gB = base.B2i32(cC == 0)
	if cC == 0 {
		aT = aS
		cD = gB
		cE = bl
		cF = bm
		goto i
	}
	mX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gC = mX
	gD = gB
	goto bl
bm:
	gE = aT
	goto bn
bo:
	gF = F
	goto bp
bq:
	eg = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(eg)))
	gG = base.B2i32(cH&31 == 28)
	if cH&31 == 28 {
		F = eg
		gi = gG
		ag = cH
		gj = bn
		cu = bo
		goto a7
	}
	eh = eg
	ei = gG
	ej = cH
	goto br
bs:
	m2 = base.B2i32(aU != f)
	if aU != f {
		L = e
		W = U
		N = m2
		O = ao
		P = ap
		C = f
		Q = aq
		R = c
		goto b
	}
	m3 = base.B2i32(U == 0)
	if U == 0 {
		L = e
		W = U
		N = m3
		O = ao
		P = ap
		C = f
		Q = aq
		R = c
		goto b
	}
	ek = U & 3
	if ek != 0 {
		L = e
		W = U
		N = ek
		O = ao
		P = ap
		C = f
		Q = aq
		R = c
		goto b
	}
	as = U
	gI = ek
	gJ = ao
	cJ = ap
	cK = aq
	goto bw
bu:
	m5 = base.B2i32(cI != f)
	if cI != f {
		L = e
		W = ar
		N = m5
		O = bp
		P = bq
		C = f
		Q = br
		R = c
		goto b
	}
	m6 = base.B2i32(ar == 0)
	if ar == 0 {
		L = e
		W = ar
		N = m6
		O = bp
		P = bq
		C = f
		Q = br
		R = c
		goto b
	}
	el = ar & 3
	if el != 0 {
		L = e
		W = ar
		N = el
		O = bp
		P = bq
		C = f
		Q = br
		R = c
		goto b
	}
	gH = el
	goto bv
bx:
	aV = D
	cL = base.B2i32(D == 0)
	goto by
bz:
	if cL != 0 {
		at = aV
		aZ = cL
		a0 = cJ
		a1 = cK
		a2 = c
		goto l
	}
	gK = base.B2i32(as == aV)
	if as == aV {
		at = aV
		aZ = gK
		a0 = cJ
		a1 = cK
		a2 = c
		goto l
	}
	gL = gK
	goto bA
bC:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	cN = base.B2i32(na&1 == 0)
	goto bD
bE:
	if cN == 0 {
		goto es
	}
	gN = cN
	gO = em
et:
	es = gN
	bv = cM
	bw = gO
	bx = bs
	cY = ab + 16
	goto w
eu:
	ep = eo
	aW = en
	goto bF
es:
	en = ab + 96
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if eo != 0 {
		goto eu
	}
	gN = eo
	gO = en
	goto et
bG:
	eq = 0
	nd = m.G1
	if nd == 2 {
		goto ev
	}
	gQ = eq
	gR = eq
ew:
	nk = m.G1
	if nk == 2 {
		goto ex
	}
	gS = eq
ey:
	nr = m.G1
	if nr == 0 {
		goto ez
	}
	cO = gQ
	cP = gR
eA:
	nu = m.G1
	if nu == 0 {
		goto eB
	}
	cQ = cO
eC:
	nw = m.G1
	gV = 0
	if base.B2i32(nw == gV)|base.B2i32(gS == gV) != 0 {
		goto eD
	}
	gW = cQ
eE:
	er = gW
M:
	nz = m.G1
	if nz == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	nJ = m.G1
	if nJ == 1 {
		k = e
		l = as
		n = ab
		o = ep
		p = cM
		q = f
		r = d
		s = aW
		t = bs
		u = 10
		goto a
	}
	ai = gY
	goto bH
ev:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 8
	nh = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(nh)))
	ni = *(*int32)(unsafe.Add(a, uint32(gP)))
	nj = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	gQ = ni
	gR = nj
	goto ew
eG:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = 0
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = cQ
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = cP
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 8
	gY = 0
	goto N
ex:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	gS = nq
	goto ey
ez:
	ns = m.G0
	gT = ns - 16
	m.G0 = gT
	nt = *(*int32)(unsafe.Add(a, _consts[62]))
	cO = nt
	cP = gT
	goto eA
eB:
	if cO == 0 {
		goto eH
	}
	nv = *(*int32)(unsafe.Add(a, _consts[63]))
	if nv == 0 {
		er = cO
		goto M
	}
	gU = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = gU
	cQ = gU
	goto eC
eH:
	er = 18712896
	goto M
eD:
	m.StepsLeft = b - 1
	nx = Fn8755(m, cQ)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		goto eG
	}
	gW = nx
	goto eE
eF:
	m.G0 = cP + 16
	gY = er
	goto N
bI:
	if ai == 0 {
		goto O
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(ai+72))))
	if nL != 0 {
		goto O
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai+73))))
	if gZ == 0 {
		es = gZ
		bv = ai
		bw = aW
		bx = bs
		cY = ab + 16
		goto w
	}
O:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	g0 = 0
	aX = g0
	cR = base.B2i32(nM&1 == g0)
	goto bJ
bK:
	if cR != 0 {
		aY = aX
		cV = ai
		cW = aW
		cX = cR
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aW)))
	nO = base.B2i32(cS == 0)
	if cS == 0 {
		aY = aX
		cV = ai
		cW = cS
		cX = nO
		goto k
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ai)))
	cT = nP
	bt = cS
	bu = G + 12
	goto bL
bM:
	m.StepsLeft = b - 1
	nR = Fn7354(m, bt, cT, bu)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		k = e
		l = as
		n = ab
		o = aX
		p = cT
		q = f
		r = d
		s = bt
		t = bu
		u = 11
		goto a
	}
	cU = nR
	goto bN
bO:
	g1 = base.B2i32(cU == 0)
	if cU == 0 {
		aY = aX
		cV = g1
		cW = bt
		cX = bu
		goto k
	}
	nU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	g2 = nU
	g3 = g1
	goto bP
bQ:
	g4 = aY
	goto bR
bS:
	g5 = ab
	goto bT
bU:
	aG = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	nX = base.B2i32(aG == 0)
	if aG == 0 {
		at = aG
		aZ = nX
		a0 = bv
		a1 = bw
		a2 = bx
		goto l
	}
	g6 = base.B2i32(as != aG)
	if as != aG {
		ab = aG
		gM = g6
		cM = bv
		em = bw
		bs = bx
		goto bB
	}
	g7 = aG
	g8 = g6
	goto bV
bW:
	nZ = base.B2i32(at == 0)
	if at == 0 {
		L = e
		W = nZ
		N = at
		O = aZ
		P = a0
		C = f
		Q = a1
		R = a2
		goto b
	}
	X = e
	Y = g
	az = at
	aA = aZ
	aB = a0
	aC = f
	aD = a1
	aE = a2
	goto d
bX:
	cZ = au
	goto bY
bZ:
	if cZ != 0 {
		a8 = V
		av = cZ
		aw = H
		ax = I
		ay = J
		goto o
	}
	g9 = g & 3
	if g9 != 0 {
		a8 = V
		av = g9
		aw = H
		ax = I
		ay = J
		goto o
	}
	ha = *(*int32)(unsafe.Add(a, uint32(g)))
	n2 = base.B2i32(ha&31 != 28)
	if ha&31 != 28 {
		a8 = V
		av = n2
		aw = H
		ax = I
		ay = J
		goto o
	}
	a3 = D
	c0 = base.B2i32(D == 0)
	goto b0
b1:
	if c0 != 0 {
		a7 = a3
		bE = c0
		bF = H
		bG = I
		bH = J
		goto n
	}
	hb = base.B2i32(a3 == g)
	if a3 == g {
		a7 = a3
		bE = hb
		bF = H
		bG = I
		bH = J
		goto n
	}
	hc = hb
	goto b2
b4:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	c2 = base.B2i32(n5&1 == 0)
	goto b5
b6:
	if c2 == 0 {
		goto eI
	}
	he = c2
	hf = et
eJ:
	ez = he
	bB = hf
	bC = by
	bD = c1
	dd = ac + 16
	goto x
eK:
	ew = ev
	a4 = eu
	goto b7
eI:
	eu = ac + 96
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev != 0 {
		goto eK
	}
	he = ev
	hf = eu
	goto eJ
b8:
	ex = 0
	n8 = m.G1
	if n8 == 2 {
		goto eL
	}
	hh = ex
	hi = ex
eM:
	of = m.G1
	if of == 2 {
		goto eN
	}
	hj = ex
eO:
	om = m.G1
	if om == 0 {
		goto eP
	}
	c3 = hh
	c4 = hi
eQ:
	op = m.G1
	if op == 0 {
		goto eR
	}
	c5 = c3
eS:
	or = m.G1
	hm = 0
	if base.B2i32(or == hm)|base.B2i32(hj == hm) != 0 {
		goto eT
	}
	hn = c5
eU:
	ey = hn
P:
	ou = m.G1
	if ou == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	oE = m.G1
	if oE == 1 {
		k = e
		l = ac
		n = ew
		o = a4
		p = by
		q = c1
		r = d
		s = A
		t = B
		u = 12
		goto a
	}
	aj = hp
	goto b9
eL:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 8
	oc = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(oc)))
	od = *(*int32)(unsafe.Add(a, uint32(hg)))
	oe = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	hh = od
	hi = oe
	goto eM
eW:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = 0
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = c5
	*(*int32)(unsafe.Add(a, uint32(ho)+4)) = c4
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 8
	hp = 0
	goto Q
eN:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	hj = ol
	goto eO
eP:
	on = m.G0
	hk = on - 16
	m.G0 = hk
	oo = *(*int32)(unsafe.Add(a, _consts[62]))
	c3 = oo
	c4 = hk
	goto eQ
eR:
	if c3 == 0 {
		goto eX
	}
	oq = *(*int32)(unsafe.Add(a, _consts[63]))
	if oq == 0 {
		ey = c3
		goto P
	}
	hl = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = hl
	c5 = hl
	goto eS
eX:
	ey = 18712896
	goto P
eT:
	m.StepsLeft = b - 1
	os = Fn8755(m, c5)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		goto eW
	}
	hn = os
	goto eU
eV:
	m.G0 = c4 + 16
	hp = ey
	goto Q
ca:
	if aj == 0 {
		goto R
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(aj+72))))
	if oG != 0 {
		goto R
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aj+73))))
	if hq == 0 {
		ez = hq
		bB = a4
		bC = by
		bD = aj
		dd = ac + 16
		goto x
	}
R:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	hr = 0
	a5 = hr
	c6 = base.B2i32(oH&1 == hr)
	goto cb
cc:
	if c6 != 0 {
		a6 = a5
		da = a4
		db = c6
		dc = aj
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	oJ = base.B2i32(c7 == 0)
	if c7 == 0 {
		a6 = a5
		da = c7
		db = oJ
		dc = aj
		goto m
	}
	oK = *(*int32)(unsafe.Add(a, uint32(aj)))
	c8 = c7
	bz = G + 12
	bA = oK
	goto cd
ce:
	m.StepsLeft = b - 1
	oM = Fn7354(m, c8, bA, bz)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		k = e
		l = ac
		n = a5
		o = c8
		p = bz
		q = bA
		r = d
		s = A
		t = B
		u = 13
		goto a
	}
	c9 = oM
	goto cf
cg:
	hs = base.B2i32(c9 == 0)
	if c9 == 0 {
		a6 = a5
		da = hs
		db = bz
		dc = bA
		goto m
	}
	oP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ht = oP
	hu = hs
	goto ch
ci:
	hv = a6
	goto cj
ck:
	hw = ac
	goto cl
cm:
	aH = *(*int32)(unsafe.Add(a, uint32(dd+4)))
	oS = base.B2i32(aH == 0)
	if aH == 0 {
		a7 = aH
		bE = oS
		bF = bB
		bG = bC
		bH = bD
		goto n
	}
	hx = base.B2i32(aH != g)
	if aH != g {
		ac = aH
		hd = hx
		et = bB
		by = bC
		c1 = bD
		goto b3
	}
	hy = aH
	hz = hx
	goto cn
co:
	if a7 != 0 {
		X = e
		Y = a7
		az = bE
		aA = bF
		aB = bG
		aC = bH
		aD = A
		aE = B
		goto d
	}
	oU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	hA = oU
	goto cp
cq:
	oW = m.G1
	if oW == 2 {
		goto eY
	}
	v = a8
	aJ = x
	hB = x
	S = D
	aK = x
	hC = x
	K = x
eZ:
	o8 = m.G1
	if o8 == 2 {
		goto e0
	}
	a9 = x
e1:
	pf = m.G1
	if pf == 0 {
		goto e2
	}
	bI = hB
	bJ = hC
e3:
	ph = m.G1
	if ph == 0 {
		goto e4
	}
	df = aJ
	dg = bI
	bL = aK
e5:
	pj = m.G1
	if pj == 0 {
		goto e6
	}
	dh = dg
e7:
	pk = m.G1
	hJ = 0
	if base.B2i32(pk == hJ)|base.B2i32(a9 == hJ) != 0 {
		goto e8
	}
	ak = df
e9:
	pS = m.G1
	if pS == 0 {
		goto fa
	}
	ba = dh
	dl = bL
fb:
	pW = m.G1
	if pW == 0 {
		goto fc
	}
	dm = ak
	bM = dl
	bN = K
fd:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(a9 == 1) != 0 {
		goto fe
	}
	dn = dm
ff:
	p1 = m.G1
	if p1 == 0 {
		goto fg
	}
	hW = ba
fh:
	do = dn
	bb = hW
	dp = bM
	dq = bN
q:
	if bb != 0 {
		goto fi
	}
	hX = v + 16
fj:
	p3 = m.G1
	if p3 != 0 {
		goto fk
	}
	hY = hX
fl:
	dr = do
	ds = bb
	dt = dp
	du = dq
	dv = hY
S:
	p4 = m.G1
	if p4 == 0 {
		goto fm
	}
	dw = dv
fn:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(a9 == 2) != 0 {
		goto fo
	}
	eG = dw
fp:
	p9 = m.G1
	if p9 == 0 {
		goto fq
	}
	bO = eG
	bP = dr
	bQ = ds
	bR = dt
	bS = du
r:
	qa = m.G1
	if qa == 0 {
		goto fr
	}
	dx = S
fs:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(a9 == 3) != 0 {
		goto ft
	}
fu:
	qe = m.G1
	if qe == 0 {
		goto fv
	}
	dy = bO
	dz = bP
	dA = bQ
	dB = dx
	dC = bR
	dD = bS
s:
	qf = m.G1
	if qf == 0 {
		goto fw
	}
	eH = dB
fx:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(a9 == 4) != 0 {
		goto fy
	}
fz:
	qj = m.G1
	if qj == 0 {
		goto fA
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	qt = m.G1
	if qt == 1 {
		k = e
		l = a8
		n = av
		o = aw
		p = ax
		q = ay
		r = d
		s = A
		t = B
		u = 14
		goto a
	}
	b0 = hZ
	goto cr
eY:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 28
	o0 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(o0)))
	o1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	o2 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	o4 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	o5 = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	o6 = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	o7 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	v = o7
	aJ = o3
	hB = o2
	S = o1
	aK = o4
	hC = o5
	K = o6
	goto eZ
e:
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = bZ
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 4
	qp = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bW
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = bY
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 28
	hZ = 0
	goto T
e0:
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb - 4
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	a9 = pe
	goto e1
e2:
	pg = m.G0
	hD = pg - 16
	m.G0 = hD
	bI = base.B2i32(S == 0)
	bJ = hD
	goto e3
e4:
	if bI != 0 {
		bO = v
		bP = aJ
		bQ = bI
		bR = aK
		bS = K
		goto r
	}
	if S&3 != 0 {
		bO = v
		bP = aJ
		bQ = bI
		bR = aK
		bS = K
		goto r
	}
	pi = *(*int32)(unsafe.Add(a, uint32(S)))
	bK = pi & 31
	hE = 2
	if base.B2i32(uint32(hE) <= uint32(bK-hE))&base.B2i32(bK != 28) != 0 {
		bO = v
		bP = aJ
		bQ = bK
		bR = aK
		bS = K
		goto r
	}
	if v == 0 {
		dy = v
		dz = aJ
		dA = bK
		dB = S
		dC = aK
		dD = K
		goto s
	}
	if v&3 != 0 {
		dy = v
		dz = aJ
		dA = bK
		dB = S
		dC = aK
		dD = K
		goto s
	}
	eA = *(*int32)(unsafe.Add(a, uint32(v)))
	de = eA & 31
	hF = 2
	eB = base.B2i32(uint32(de-hF) < uint32(hF))
	if eB == 0 {
		goto fB
	}
	hH = de
fC:
	df = hH
	dg = base.B2i32(eA&65536 == 0)
	bL = eB
	goto e5
fB:
	hG = base.B2i32(de != 28)
	if de != 28 {
		dy = v
		dz = hG
		dA = eA
		dB = S
		dC = eB
		dD = K
		goto s
	}
	hH = hG
	goto fC
e6:
	if dg == 0 {
		goto fD
	}
	hI = dg
fE:
	dr = df
	ds = hI
	dt = bL
	du = K
	dv = v + 16
	goto S
fF:
	dh = eC
	goto e7
fD:
	eC = *(*int32)(unsafe.Add(a, uint32(v+96)))
	if eC != 0 {
		goto fF
	}
	hI = eC
	goto fE
e8:
	eD = 0
	pl = m.G1
	if pl == 2 {
		goto fG
	}
	hL = eD
	hM = eD
fH:
	ps = m.G1
	if ps == 2 {
		goto fI
	}
	hN = eD
fJ:
	pz = m.G1
	if pz == 0 {
		goto fK
	}
	di = hL
	dj = hM
fL:
	pC = m.G1
	if pC == 0 {
		goto fM
	}
	dk = di
fN:
	pE = m.G1
	hQ = 0
	if base.B2i32(pE == hQ)|base.B2i32(hN == hQ) != 0 {
		goto fO
	}
	hR = dk
fP:
	eE = hR
U:
	pH = m.G1
	if pH == 0 {
		goto fQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	pR = m.G1
	if pR == 1 {
		bT = v
		bU = df
		bV = dh
		bW = S
		bX = bL
		bY = K
		bZ = 0
		goto e
	}
	ak = hT
	goto e9
fG:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 8
	pp = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(pp)))
	pq = *(*int32)(unsafe.Add(a, uint32(hK)))
	pr = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	hL = pq
	hM = pr
	goto fH
fR:
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = 0
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 4
	pN = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = dk
	*(*int32)(unsafe.Add(a, uint32(hS)+4)) = dj
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + 8
	hT = 0
	goto V
fI:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 4
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	hN = py
	goto fJ
fK:
	pA = m.G0
	hO = pA - 16
	m.G0 = hO
	pB = *(*int32)(unsafe.Add(a, _consts[62]))
	di = pB
	dj = hO
	goto fL
fM:
	if di == 0 {
		goto fS
	}
	pD = *(*int32)(unsafe.Add(a, _consts[63]))
	if pD == 0 {
		eE = di
		goto U
	}
	hP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = hP
	dk = hP
	goto fN
fS:
	eE = 18712896
	goto U
fO:
	m.StepsLeft = b - 1
	pF = Fn8755(m, dk)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		goto fR
	}
	hR = pF
	goto fP
fQ:
	m.G0 = dj + 16
	hT = eE
	goto V
fa:
	if ak == 0 {
		goto W
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(ak+72))))
	if pT != 0 {
		goto W
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(ak+73))))
	if pU == 0 {
		dr = ak
		ds = dh
		dt = bL
		du = K
		dv = v + 16
		goto S
	}
W:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	hU = 0
	ba = hU
	dl = base.B2i32(pV&1 == hU)
	goto fb
fc:
	if dl != 0 {
		do = ak
		bb = ba
		dp = dl
		dq = K
		goto q
	}
	eF = *(*int32)(unsafe.Add(a, uint32(v+96)))
	if eF == 0 {
		do = ak
		bb = ba
		dp = eF
		dq = K
		goto q
	}
	pX = *(*int32)(unsafe.Add(a, uint32(ak)))
	dm = pX
	bM = eF
	bN = bJ + 12
	goto fd
fe:
	m.StepsLeft = b - 1
	pZ = Fn7354(m, bM, dm, bN)
	a = m.M
	b = m.StepsLeft
	hV = 1
	p0 = m.G1
	if p0 == hV {
		bT = v
		bU = dm
		bV = ba
		bW = S
		bX = bM
		bY = bN
		bZ = hV
		goto e
	}
	dn = pZ
	goto ff
fg:
	if dn == 0 {
		do = dn
		bb = ba
		dp = bM
		dq = bN
		goto q
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	hW = p2
	goto fh
fi:
	hX = bb
	goto fj
fk:
	hY = v
	goto fl
fm:
	p5 = *(*int32)(unsafe.Add(a, uint32(dv+44)))
	dw = p5
	goto fn
fo:
	m.StepsLeft = b - 1
	p7 = Fn5967(m, S, dw)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		bT = dw
		bU = dr
		bV = ds
		bW = S
		bX = dt
		bY = du
		bZ = 2
		goto e
	}
	eG = p7
	goto fp
fq:
	m.G0 = bJ + 16
	hZ = eG
	goto T
fr:
	qb = *(*int32)(unsafe.Add(a, _consts[7]))
	dx = qb
	goto fs
ft:
	m.StepsLeft = b - 1
	Fn3887(m, dx, 16897819, 0)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		bT = bO
		bU = bP
		bV = bQ
		bW = dx
		bX = bR
		bY = bS
		bZ = 3
		goto e
	}
	goto fu
fv:
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	qg = *(*int32)(unsafe.Add(a, _consts[7]))
	eH = qg
	goto fx
fy:
	m.StepsLeft = b - 1
	Fn3887(m, eH, 16897819, 0)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == 1 {
		bT = dy
		bU = dz
		bV = dA
		bW = eH
		bX = dC
		bY = dD
		bZ = 4
		goto e
	}
	goto fz
fA:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	h0 = qu
	goto ct
cu:
	m.StepsLeft = b - 1
	qw = Fn3322(m, d, D)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		k = e
		l = b0
		n = av
		o = aw
		p = ax
		q = ay
		r = d
		s = A
		t = B
		u = 15
		goto a
	}
	eI = qw
	goto cv
cx:
	m.StepsLeft = b - 1
	Fn3887(m, dE, 16797465, 0)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		k = eJ
		l = dE
		n = eK
		o = eL
		p = eM
		q = eN
		r = d
		s = eO
		t = eP
		u = 16
		goto a
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	qD = Fn6401(m, D, C)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		k = L
		l = W
		n = N
		o = O
		p = P
		q = C
		r = d
		s = Q
		t = R
		u = 17
		goto a
	}
	b1 = qD
	goto cB
cC:
	h1 = qF
	goto cD
cE:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(j == 18) != 0 {
		goto fT
	}
	h2 = b1
fU:
	dF = h2
	goto cF
fT:
	m.StepsLeft = b - 1
	qH = Fn3322(m, C, D)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		k = L
		l = b1
		n = N
		o = O
		p = P
		q = C
		r = d
		s = Q
		t = R
		u = 18
		goto a
	}
	h2 = qH
	goto fU
cG:
	qK = m.G1
	if qK == 2 {
		goto fV
	}
	dG = g
	eQ = dF
fW:
	qR = m.G1
	qS = m.G1
	if qS == 2 {
		goto fX
	}
	h4 = 0
fY:
	if base.B2i32(qR == 0)|base.B2i32(h4 == 0) != 0 {
		goto fZ
	}
	h5 = dG
f0:
	q1 = m.G1
	if q1 == 0 {
		h7 = h5
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	rb = m.G1
	if rb == 1 {
		k = L
		l = dF
		n = N
		o = O
		p = P
		q = C
		r = d
		s = Q
		t = R
		u = 19
		goto a
	}
	h8 = h7
	goto cH
fV:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 8
	qO = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = *(*int32)(unsafe.Add(a, uint32(h3)))
	qQ = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	dG = qP
	eQ = qQ
	goto fW
f1:
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = 0
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 + 4
	q7 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = dG
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = eQ
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + 8
	h7 = 0
	goto X
fX:
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV - 4
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	h4 = qY
	goto fY
fZ:
	m.StepsLeft = b - 1
	qZ = Fn8522(m, dG, eQ)
	a = m.M
	b = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		goto f1
	}
	h5 = qZ
	goto f0
cI:
	rd = *(*int32)(unsafe.Add(a, uint32(X+12)))
	eR = rd
	goto cJ
cK:
	m.StepsLeft = b - 1
	rf = Fn8520(m, X, eR, Y)
	a = m.M
	b = m.StepsLeft
	rg = m.G1
	if rg == 1 {
		k = X
		l = Y
		n = eR
		o = aA
		p = aB
		q = aC
		r = d
		s = aD
		t = aE
		u = 20
		goto a
	}
	h9 = rf
	goto cL
cM:
	ia = D
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(dK))) = d
	*(*int32)(unsafe.Add(a, uint32(dL))) = dJ
	*(*int32)(unsafe.Add(a, uint32(dN))) = dH
	*(*int32)(unsafe.Add(a, uint32(dM))) = dI
	m.G0 = G + 16
	goto cP
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, hw, hx, hy, hz, hA, T, hB, hC, hD, hE, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, L, E, D, eS, eT, eU, c6, eV, aQ, aj, a7, a8 int32
	var bD, hO, hP, hQ, hR, hS, hT, hU, g, hV, hW, eW, hX, hY, c7, hZ int32
	var h0, h1, z, bE, H, N, h2, eX, h3, h4, K, h5, h6, a9, h7, h8 int32
	var eY, h9, e, ia, eZ, ib, ic, id, ie, ig, ih, ii, aq, ij, ik, il int32
	var im, in, io, ip, e0, iq, e1, ir, is, it, e2, iu, iv, e3, e4, iw int32
	var ix, iy, iz, iA, iB, e5, iC, iD, iE, iF, iG, e6, iH, f, iI, c8 int32
	var iJ, ba, iK, c9, iL, iM, e7, bF, iN, da, e8, iO, iP, db, e9, iQ int32
	var iR, dc, fa, iS, iT, fb, bG, iU, dd, de, bH, bI, S, iV, iW, aR int32
	var iX, iY, bb, iZ, I, bJ, i0, i1, i2, X, i3, bK, i4, fc, i5, fd int32
	var i6, fe, bL, i7, ff, fg, df, dg, i8, bM, i9, ja, jb, jc, jd, bc int32
	var je, jf, jg, jh, ji, aS, bN, fh, fi, fj, jj, jk, jl, jm, jn, jo int32
	var jp, dh, jq, jr, aA, fk, bd, bO, bP, js, fl, jt, ju, be, jv, di int32
	var jw, dj, bQ, jx, jy, fm, bR, fn, jz, dk, jA, jB, dl, jC, fo, fp int32
	var fq, jD, fr, fs, ft, jE, jF, jG, jH, jI, jJ, bf, jK, jL, jM, fu int32
	var jN, bS, jO, fv, aT, jP, jQ, fw, dm, fx, jR, jS, ab, jT, jU, dn int32
	var fy, jV, fz, jW, jX, bT, jY, fA, bU, jZ, do, j0, dp, dq, bV, bW int32
	var dr, j1, j2, j3, ds, j4, bX, bY, bZ, b0, j5, fB, dt, du, dv, dw int32
	var dx, dy, j6, fC, j7, j8, b1, b2, b3, b4, b5, b6, j9, ka, b7, kb int32
	var kc, kd, dz, b8, b9, ca, cb, cc, cd, ke, kf, ce, kg, kh, ki, fD int32
	var dA, dB, dC, dD, dE, dF, kj, kk, cf, kl, km, kn, ak, al, aB, ar int32
	var as, at, au, ko, kp, fE, dG, fF, kq, kr, ks, dH, fG, kt, fH, ku int32
	var kv, cg, fI, fJ, kw, fK, ch, dI, kx, dJ, ky, kz, kA, kB, kC, aU int32
	var kD, kE, kF, kG, kH, kI, ci, dK, dL, dM, dN, fL, kJ, kK, kL, kM int32
	var kN, kO, kP, fM, kQ, kR, dO, kS, fN, kT, kU, fO, kV, kW, kX, kY int32
	var kZ, k0, k1, aV, k2, k3, k4, fP, k5, dP, k6, dQ, aW, am, O, ac int32
	var ad, y, x, k7, cj, k8, ck, k9, fQ, dR, fR, aC, fS, aD, fT, dS int32
	var cl, bg, la, lb, lc, fU, ld, fV, cm, fW, dT, cn, bh, le, dU, lf int32
	var lg, lh, li, lj, dV, lk, ll, lm, bi, fX, fY, ln, lo, lp, lq, lr int32
	var ls, lt, fZ, lu, f0, lv, co, cp, lw, f1, dW, lx, ly, aE, lz, dX int32
	var f2, lA, f3, f4, lB, lC, lD, lE, lF, lG, dY, lH, lI, lJ, f5, lK int32
	var f6, dZ, aX, lL, lM, lN, cq, lO, lP, lQ, d0, lR, f7, U, bj, aY int32
	var an, lS, lT, f8, f9, d1, cr, cs, av, ct, cu, lU, lV, d2, ga, d3 int32
	var d4, gb, bk, gc, gd, ge, cv, d5, d6, bl, cw, lW, lX, lY, gf, lZ int32
	var gg, cx, gh, gi, gj, gk, l3, d7, gl, d8, gm, d9, gn, l4, l5, ea int32
	var gp, eb, ec, gq, bm, gr, gs, gt, cy, ed, ee, bn, cz, l6, l7, l8 int32
	var gu, l9, gv, cA, gw, gx, gy, gz, ma, cB, cC, c, ae, P, h, bo int32
	var d, A, mb, cD, gA, bp, cE, J, mc, md, ef, me, eg, eh, cF, ei int32
	var mf, gB, mg, mh, ej, mi, gC, gD, gE, mj, aF, cG, mk, gF, bq, ml int32
	var mm, mn, gG, mo, cH, mp, cI, mq, mr, ms, gH, mt, gI, mu, ek, mv int32
	var el, cJ, cK, mw, mx, my, gJ, mz, aZ, em, aG, mA, C, mB, gK, en int32
	var mC, mD, mE, gL, mF, cL, mG, cM, mH, mI, mJ, gM, mK, gN, mL, aH int32
	var mM, eo, mN, mO, gO, cN, mP, ep, gP, mQ, mR, eq, gQ, mS, mT, er int32
	var gR, mU, mV, gS, cO, mW, es, et, mX, eu, cP, cQ, cR, mY, mZ, m0 int32
	var gT, m1, ev, cS, B, m2, m3, cT, gU, ew, a0, m4, m5, m6, cU, m7 int32
	var m8, gV, m9, na, ex, nb, gW, af, nc, nd, br, gX, ne, gY, nf, ng int32
	var cV, nh, ni, nj, gZ, g0, g1, ey, nk, nl, nm, cW, nn, no, g2, ez int32
	var a1, np, nq, nr, g3, ns, bs, nt, g4, nu, nv, bt, nw, nx, ny, cX int32
	var nz, g5, g6, nA, bu, R, nB, nC, nD, Q, nE, nF, g7, g8, nG, eA int32
	var eB, nH, nI, nJ, g9, nK, ha, nL, cY, nM, hb, nN, nO, cZ, nP, nQ int32
	var nR, eC, nS, nT, hc, hd, he, eD, nU, nV, nW, c0, nX, nY, hf, eE int32
	var a2, nZ, n0, n1, hg, n2, bv, n3, hh, n4, n5, bw, n6, n7, n8, c1 int32
	var n9, hi, hj, oa, hk, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, ob int32
	var oc, c2, od, oe, of, bx, aw, aa, a3, ao, ag, ah, V, by, ax, ay int32
	var og, oh, oi, bz, oj, hl, hm, hn, c3, aI, aJ, ok, ol, om, ho, on int32
	var bA, oo, hp, op, oq, a4, or, os, ot, aK, ou, eP, hq, hr, hs, ov int32
	var bB, aL, ai, a5, az, ap, aM, Y, aN, aO, aP, ow, ox, oy, eQ, oz int32
	var ht, c4, a6, oA, oB, oC, oD, bC, oE, hu, oF, oG, c5, oH, oI, oJ int32
	var eR, oK, hv, F, G, oL, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, oM, oN, oO, oP, oQ, oR, W, oS, oT, oU int32
	_ = oB
	Z = 0
	hw = m.G1
	if hw == 2 {
		goto M
	}
	L = l0
	E = l1
	D = l2
	eS = Z
	eT = Z
	eU = Z
	c6 = Z
	eV = Z
	aQ = Z
	aj = Z
	a7 = Z
	a8 = Z
	bD = Z
N:
	hO = m.G1
	if hO == 2 {
		goto O
	}
	g = Z
P:
	hV = m.G1
	if hV == 0 {
		goto Q
	}
	z = eS
	bE = eT
	H = eU
	N = eV
R:
	h2 = m.G1
	eX = 0
	if base.B2i32(h2 == eX)|base.B2i32(g == eX) != 0 {
		goto S
	}
	K = c6
T:
	h5 = m.G1
	if h5 == 0 {
		goto U
	}
	a9 = bE
V:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(g == 1) != 0 {
		goto W
	}
	e = bD
X:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
	f = a8
Z:
	iI = m.G1
	if iI == 0 {
		goto aa
	}
	bI = a9
	S = a7
ab:
	iV = m.G1
	if iV == 0 {
		goto ac
	}
	I = bI
	bJ = aQ
ad:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(g == 3) != 0 {
		goto ae
	}
	X = bJ
af:
	i3 = m.G1
	if i3 != 0 {
		goto ag
	}
	bK = base.B2i32(X == 0)
ah:
	i4 = m.G1
	if i4 == 0 {
		goto ai
	}
	dg = bK
aj:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 4) != 0 {
		goto ak
	}
	bS = dg
al:
	jO = m.G1
	if bS != 0 {
		goto am
	}
	fv = 1
an:
	if fv == 0 {
		dz = L
		b8 = D
		b9 = I
		ca = K
		cb = X
		cc = bS
		cd = S
		goto m
	}
	aT = bS
c:
	jP = m.G1
	if jP == 0 {
		goto ao
	}
	ab = aT
ap:
	jT = m.G1
	if jT == 0 {
		goto aq
	}
	bV = K
	bW = X
	dr = S
ar:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(g == 5) != 0 {
		goto as
	}
	ds = D
at:
	j4 = m.G1
	if j4 == 0 {
		F = ds
		G = N
		goto b
	}
	bX = ds
	bY = bV
	bZ = bW
	b0 = dr
au:
	j5 = m.G1
	if j5 == 0 {
		goto av
	}
	dt = bX
	du = I
	dv = bY
	dw = bZ
	dx = ab
	dy = b0
aw:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(g == 6) != 0 {
		goto ax
	}
ay:
	j8 = m.G1
	if j8 == 0 {
		goto az
	}
	b1 = dt
	b2 = du
	b3 = dv
	b4 = dw
	b5 = dx
	b6 = dy
n:
	j9 = m.G1
	if j9 == 0 {
		goto aA
	}
	b7 = L
aB:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(g == 7) != 0 {
		goto aC
	}
aD:
	kd = m.G1
	if kd == 0 {
		goto aE
	}
	dz = b7
	b8 = b1
	b9 = b2
	ca = b3
	cb = b4
	cc = b5
	cd = b6
m:
	ke = m.G1
	if ke == 0 {
		goto aF
	}
	ce = dz
aG:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(g == 8) != 0 {
		goto aH
	}
aI:
	ki = m.G1
	if ki == 0 {
		goto aJ
	}
	fD = ce
	dA = b8
	dB = b9
	dC = ca
	dD = cb
	dE = cc
	dF = cd
aK:
	kj = m.G1
	if kj == 0 {
		goto aL
	}
	cf = fD
aM:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(g == 9) != 0 {
		goto aN
	}
aO:
	kn = m.G1
	if kn == 0 {
		goto aP
	}
	ak = cf
	al = dA
	aB = dB
	ar = dC
	as = dD
	at = dE
	au = dF
d:
	ko = m.G1
	if ko == 0 {
		goto aQ
	}
	ch = z
	dI = aB
aR:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(g == 10) != 0 {
		goto aS
	}
	dP = al
aT:
	k6 = m.G1
	if k6 == 0 {
		F = dP
		G = N
		goto b
	}
	dQ = ak
	aW = dP
	am = ch
	O = dI
	ac = ar
	ad = as
	y = at
	x = au
o:
	k7 = m.G1
	if k7 != 0 {
		goto aU
	}
	cj = base.B2i32(am&1 == 0)
aV:
	k8 = m.G1
	if k8 == 0 {
		goto aW
	}
	ck = cj
aX:
	k9 = m.G1
	if k9 == 0 {
		goto aY
	}
	fR = ck
	aC = aW
	fS = am
	aD = H
	fT = N
aZ:
	dS = fR
	cl = fS
	bg = fT
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(g == 11) != 0 {
		goto a1
	}
	fU = dS
a2:
	ld = m.G1
	if ld == 0 {
		goto a3
	}
	dT = fU
	cn = cl
	bh = bg
a4:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(g == 12) != 0 {
		goto a5
	}
	f6 = cn
a6:
	dZ = dT
	aX = f6
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(g == 13) != 0 {
		goto a8
	}
	cq = dZ
a9:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(g == 14) != 0 {
		goto ba
	}
	d0 = aX
bb:
	lR = m.G1
	if lR == 0 {
		dZ = cq
		aX = d0
		goto a7
	}
	f7 = cq
	U = aC
	bj = d0
	aY = aD
	an = bh
bc:
	lS = m.G1
	if lS == 0 {
		goto bd
	}
	cr = f7
	cs = E
	av = aY
	ct = ac
	cu = ad
be:
	lU = m.G1
	if lU == 0 {
		goto bf
	}
	bk = cr
	gc = cs
	gd = bj
	ge = O
	cv = ct
	d5 = cu
bg:
	d6 = gc
	bl = gd
	cw = ge
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(g == 15) != 0 {
		goto bi
	}
	gf = d6
bj:
	lZ = m.G1
	if lZ == 0 {
		goto bk
	}
	gi = gf
	gj = bl
	gk = cw
bl:
	l3 = m.G1
	if l3 == 0 {
		F = U
		G = an
		goto b
	}
	d7 = bk
	gl = gi
	d8 = gj
	gm = gk
	d9 = cv
	gn = d5
bm:
	l4 = m.G1
	if l4 == 0 {
		goto bn
	}
	bm = d7
	gr = gl
	gs = d8
	gt = gm
	cy = d9
	ed = gn
bo:
	ee = gr
	bn = gs
	cz = gt
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(g == 16) != 0 {
		goto bq
	}
	gu = ee
br:
	l9 = m.G1
	if l9 == 0 {
		goto bs
	}
	gx = gu
	gy = bn
	gz = cz
bt:
	ma = m.G1
	if ma == 0 {
		F = U
		G = an
		goto b
	}
	cB = bm
	cC = gx
	c = U
	ae = gy
	P = gz
	h = av
	bo = cy
	d = an
	A = ed
g:
	mb = m.G1
	if mb == 0 {
		goto bu
	}
	bp = cB
	cE = cC
	J = bo
bv:
	mc = m.G1
	if mc == 0 {
		goto bw
	}
	cF = bp
	ei = cE
bx:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(g == 17) != 0 {
		goto by
	}
	ej = cF
bz:
	mi = m.G1
	if ej != 0 {
		goto bA
	}
	gC = 1
bB:
	if gC == 0 {
		F = c
		G = d
		goto b
	}
	gD = ej
	gE = ei
bC:
	mj = m.G1
	if mj == 0 {
		goto bD
	}
	aF = gD
	cG = gE
bE:
	mk = m.G1
	if mk == 0 {
		goto bF
	}
	bq = cG
bG:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(g == 18) != 0 {
		goto bH
	}
	gG = aF
bI:
	mo = m.G1
	if mo == 0 {
		goto bJ
	}
	cH = gG
bK:
	mp = m.G1
	if mp == 0 {
		goto bL
	}
	cI = cH
bM:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(g == 19) != 0 {
		goto bN
	}
	gH = cI
bO:
	mt = m.G1
	if mt == 0 {
		F = c
		G = d
		goto b
	}
	gI = gH
bP:
	mu = m.G1
	if mu == 0 {
		goto bQ
	}
	cJ = gI
	cK = ae
bR:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(g == 20) != 0 {
		goto bS
	}
	gJ = cJ
bT:
	mz = m.G1
	if mz == 0 {
		F = c
		G = d
		goto b
	}
	aZ = gJ
	em = bq
	aG = cK
p:
	mA = m.G1
	if mA != 0 {
		goto bU
	}
	C = base.B2i32(x == 2)
bV:
	mB = m.G1
	if mB == 0 {
		goto bW
	}
	en = aZ
bX:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(g == 21) != 0 {
		goto bY
	}
	gL = en
bZ:
	mF = m.G1
	if mF == 0 {
		goto b0
	}
	cL = gL
b1:
	mG = m.G1
	if mG == 0 {
		goto b2
	}
	cM = cL
b3:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(g == 22) != 0 {
		goto b4
	}
	gM = cM
b5:
	mK = m.G1
	if mK == 0 {
		F = c
		G = d
		goto b
	}
	gN = gM
b6:
	mL = m.G1
	if mL == 0 {
		goto b7
	}
	cP = gN
	cQ = aG
	cR = P
b8:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(g == 23) != 0 {
		goto b9
	}
	gT = cP
ca:
	m1 = m.G1
	if m1 == 0 {
		F = c
		G = d
		goto b
	}
	ev = gT
	cS = cQ
	B = cR
q:
	m2 = m.G1
	m3 = m.G1
	if m3 != 0 {
		goto cb
	}
	cT = base.B2i32(h != 2)
cc:
	if cT != 0 {
		goto cd
	}
	gU = 1
ce:
	if gU != 0 {
		goto cf
	}
	gW = cT
	af = cS
cg:
	nc = m.G1
	nd = m.G1
	if nd != 0 {
		goto ch
	}
	br = base.B2i32(J == 0)
ci:
	if br != 0 {
		goto cj
	}
	gX = 1
ck:
	if gX == 0 {
		bu = br
		R = af
		goto r
	}
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(g == 26) != 0 {
		goto cl
	}
	cV = br
cm:
	nh = m.G1
	if nh == 0 {
		goto cn
	}
	ey = cV
co:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(g == 27) != 0 {
		goto cp
	}
	cW = ey
cq:
	nn = m.G1
	if nn == 0 {
		goto cr
	}
	g2 = cW
cs:
	ez = g2
	a1 = af
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(g == 28) != 0 {
		goto cu
	}
	g3 = ez
cv:
	ns = m.G1
	if ns == 0 {
		goto cw
	}
	bs = g3
cx:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(g == 29) != 0 {
		goto cy
	}
	bt = a1
cz:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(g == 30) != 0 {
		goto cA
	}
	cX = bs
cB:
	nz = m.G1
	if nz == 0 {
		goto cC
	}
	g6 = cX
cD:
	nA = m.G1
	if nA == 0 {
		F = c
		G = d
		goto b
	}
	bu = g6
	R = bt
r:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(g == 31) != 0 {
		goto cE
	}
	Q = J
cF:
	nE = m.G1
	if nE == 0 {
		goto cG
	}
	eB = bu
cH:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(g == 32) != 0 {
		goto cI
	}
	g9 = eB
cJ:
	nK = m.G1
	if nK == 0 {
		F = c
		G = d
		goto b
	}
	ha = g9
cK:
	nL = m.G1
	if nL == 0 {
		goto cL
	}
	cY = ha
cM:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(g == 33) != 0 {
		goto cN
	}
	cZ = cY
cO:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(g == 34) != 0 {
		goto cP
	}
	eC = cZ
cQ:
	nS = m.G1
	if nS == 0 {
		goto cR
	}
	eD = eC
cS:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(g == 35) != 0 {
		goto cT
	}
	c0 = eD
cU:
	nX = m.G1
	if nX == 0 {
		goto cV
	}
	hf = c0
cW:
	eE = hf
	a2 = R
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(g == 36) != 0 {
		goto cY
	}
	hg = eE
cZ:
	n2 = m.G1
	if n2 == 0 {
		goto c0
	}
	bv = hg
c1:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(g == 37) != 0 {
		goto c2
	}
	bw = a2
c3:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(g == 38) != 0 {
		goto c4
	}
	c1 = bv
c5:
	n9 = m.G1
	if n9 == 0 {
		goto c6
	}
	hj = c1
c7:
	oa = m.G1
	if oa == 0 {
		F = c
		G = d
		goto b
	}
	hk = hj
	eF = C
	eG = c
	eH = bw
	eI = B
	eJ = h
	eK = Q
	eL = d
	eM = A
	eN = y
	eO = x
c8:
	ob = m.G1
	if ob == 0 {
		goto c9
	}
	c2 = hk
da:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(g == 39) != 0 {
		goto db
	}
dc:
	of = m.G1
	if of == 0 {
		goto dd
	}
	bx = c2
	aw = eF
	aa = eG
	a3 = eH
	ao = eI
	ag = eJ
	ah = eK
	V = eL
	by = eM
	ax = eN
	ay = eO
h:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(g == 40) != 0 {
		goto de
	}
	bz = bx
df:
	oj = m.G1
	if oj == 0 {
		goto dg
	}
	hn = by
dh:
	c3 = bz
	aI = a3
	aJ = hn
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(g == 41) != 0 {
		goto di
	}
	ho = c3
dj:
	on = m.G1
	if on == 0 {
		goto dk
	}
	bA = ho
dl:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(g == 42) != 0 {
		goto dm
	}
	a4 = aI
dn:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(g == 43) != 0 {
		goto do
	}
	aK = bA
dp:
	ou = m.G1
	if ou == 0 {
		goto dq
	}
	hr = aK
	hs = aJ
dr:
	ov = m.G1
	if ov == 0 {
		F = aa
		G = V
		goto b
	}
	bB = hr
	aL = aw
	ai = aa
	a5 = a4
	az = ao
	ap = ag
	aM = ah
	Y = V
	aN = hs
	aO = ax
	aP = ay
i:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(g == 44) != 0 {
		goto ds
	}
	eQ = bB
dt:
	oz = m.G1
	ht = 0
	if base.B2i32(oz == ht)&base.B2i32(ht < eQ) != 0 {
		F = ai
		G = Y
		goto b
	}
	c4 = eQ
	a6 = a5
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(g == 45) != 0 {
		goto dv
	}
dw:
	oD = m.G1
	if oD == 0 {
		goto dx
	}
	bC = c4
dy:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(g == 46) != 0 {
		goto dz
	}
	c5 = a6
dA:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(g == 47) != 0 {
		goto dB
	}
	eR = bC
dC:
	oK = m.G1
	hv = 0
	if base.B2i32(oK == hv)&base.B2i32(eR <= hv) != 0 {
		c4 = eR
		a6 = c5
		goto du
	}
	F = ai
	G = Y
b:
	oL = m.G1
	if oL == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 52
	hA = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(T)))
	hC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(T)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(T)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(T)+24))
	hH = *(*int32)(unsafe.Add(a, uint32(T)+28))
	hI = *(*int32)(unsafe.Add(a, uint32(T)+32))
	hJ = *(*int32)(unsafe.Add(a, uint32(T)+36))
	hK = *(*int32)(unsafe.Add(a, uint32(T)+40))
	hL = *(*int32)(unsafe.Add(a, uint32(T)+44))
	hM = *(*int32)(unsafe.Add(a, uint32(T)+48))
	hN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	L = hB
	E = hN
	D = hC
	eS = hD
	eT = hE
	eU = hF
	c6 = hG
	eV = hH
	aQ = hI
	aj = hJ
	a7 = hK
	a8 = hL
	bD = hM
	goto N
a:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = w
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = v
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 52
	m.StepsLeft = b
	return 0
O:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	g = hU
	goto P
Q:
	hW = m.G0
	eW = hW - 96
	m.G0 = eW
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(D)+1)))
	if hX&4064 != 0 {
		goto dE
	}
	hY = *(*int32)(unsafe.Add(a, uint32(D+20)))
	c7 = hY
dF:
	hZ = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	h0 = *(*int32)(unsafe.Add(a, _consts[5]))
	h1 = *(*int32)(unsafe.Add(a, uint32(c7)))
	z = h1
	bE = h0
	H = hZ
	N = eW
	goto R
dE:
	c7 = D + 16
	goto dF
S:
	m.StepsLeft = b - 1
	h3 = Fn5966(m, z, bE)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		i = L
		j = E
		k = D
		l = z
		n = bE
		o = H
		p = c6
		q = N
		r = aQ
		s = aj
		t = a7
		u = a8
		v = bD
		w = 0
		goto a
	}
	K = h3
	goto T
U:
	h6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a9 = h6
	goto V
W:
	m.StepsLeft = b - 1
	h8 = Fn5966(m, H, a9)
	a = m.M
	b = m.StepsLeft
	eY = 1
	h9 = m.G1
	if h9 == eY {
		i = L
		j = E
		k = D
		l = z
		n = a9
		o = H
		p = K
		q = N
		r = aQ
		s = aj
		t = a7
		u = a8
		v = bD
		w = eY
		goto a
	}
	e = h8
	goto X
Y:
	eZ = 0
	ib = m.G1
	if ib == 2 {
		goto dG
	}
	aq = z
dH:
	ij = m.G1
	if ij == 2 {
		goto dI
	}
	e0 = eZ
dJ:
	iq = m.G1
	if iq != 0 {
		goto dK
	}
	e1 = base.B2i32(aq == 0)
dL:
	ir = m.G1
	if ir == 0 {
		goto dM
	}
dN:
	it = m.G1
	e2 = 0
	if base.B2i32(it == e2)|base.B2i32(e0 == e2) != 0 {
		goto dO
	}
	e3 = aq
dP:
	e4 = e3
dQ:
	iw = m.G1
	if iw == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iH = m.G1
	if iH == 1 {
		i = L
		j = E
		k = D
		l = z
		n = a9
		o = H
		p = K
		q = N
		r = aQ
		s = aj
		t = a7
		u = a8
		v = e
		w = 2
		goto a
	}
	f = e6
	goto Z
dG:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	aq = ii
	goto dH
dS:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	e5 = 4
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + e5
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = aq
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + e5
	e6 = 0
	goto t
dI:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	e0 = ip
	goto dJ
dK:
	e1 = eZ
	goto dL
dM:
	if e1 != 0 {
		goto u
	}
	if aq&3 != 0 {
		goto u
	}
	is = *(*int32)(unsafe.Add(a, uint32(aq)))
	if is&31 == 5 {
		e4 = aq
		goto dQ
	}
u:
	goto dN
dO:
	m.StepsLeft = b - 1
	iu = Fn5987(m, aq, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		goto dS
	}
	e3 = iu
	goto dP
dR:
	e6 = e4
	goto t
aa:
	if z&255 != 14 {
		goto dT
	}
dU:
	ba = 0
	iK = m.G0
	c9 = iK - 16
	if z == ba {
		goto j
	}
	if z&3 != 0 {
		goto j
	}
	iL = *(*int32)(unsafe.Add(a, uint32(z)))
	if iL&31 != 20 {
		goto j
	}
	iM = *(*int32)(unsafe.Add(a, uint32(z+16)))
	de = iM
v:
	bH = de
k:
	bI = base.B2i32(2 <= uint32(L))
	S = bH
	goto ab
dT:
	c8 = 2
	if z == 0 {
		bH = c8
		goto k
	}
	if z&3 != 0 {
		bH = c8
		goto k
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if iJ&31 != 20 {
		bH = c8
		goto k
	}
	goto dU
j:
	if 44799 < uint32(z) {
		goto dV
	}
	e7 = 8
dW:
	bF = int32(uint32(z) >> (uint(e7) % 32))
	if bF == 0 {
		dd = ba
		goto w
	}
	iN = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(iN) <= uint32(bF) {
		dd = ba
		goto w
	}
	da = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = da
	e8 = da + 20
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(da+16))))
	if iO&1 == 0 {
		goto dX
	}
	db = e8
dY:
	e9 = int32(uint32(bF) >> 9)
	iQ = *(*int32)(unsafe.Add(a, uint32(db)))
	if uint32(iQ) <= uint32(e9) {
		bG = ba
		goto x
	}
	iR = *(*int32)(unsafe.Add(a, uint32(db+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(iR+e9<<2)))
	if dc == 0 {
		bG = ba
		goto x
	}
	fa = dc + 20
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(dc+16))))
	if iS&1 != 0 {
		goto dZ
	}
	iT = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = iT
d0:
	bG = fb + bF&511<<3 + 8
x:
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = c9 + 12
	if bG == 0 {
		goto d1
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	dd = iU
w:
	de = dd
	goto v
dV:
	e7 = 12
	goto dW
dX:
	iP = *(*int32)(unsafe.Add(a, uint32(e8)))
	db = iP
	goto dY
dZ:
	fb = fa
	goto d0
d1:
	de = 0
	goto v
ac:
	if bI != 0 {
		dt = D
		du = bI
		dv = K
		dw = aQ
		dx = aj
		dy = S
		goto aw
	}
	if L != 0 {
		goto d2
	}
	aR = 3
	if K != 0 {
		bb = aR
		goto e
	}
	if f != 2 {
		bb = aR
		goto e
	}
	if S != 2 {
		bb = aR
		goto e
	}
	iX = base.B2i32(z != 2)
	if z != 2 {
		b1 = D
		b2 = aR
		b3 = K
		b4 = iX
		b5 = aj
		b6 = S
		goto n
	}
	iY = base.B2i32(e == 0)
	if e == 0 {
		b1 = D
		b2 = aR
		b3 = K
		b4 = iY
		b5 = aj
		b6 = S
		goto n
	}
	bb = aR
e:
	iZ = *(*int32)(unsafe.Add(a, _consts[5]))
	I = bb
	bJ = iZ
	goto ad
d2:
	iW = *(*int32)(unsafe.Add(a, uint32(E)))
	bb = iW
	goto e
ae:
	m.StepsLeft = b - 1
	i1 = Fn5966(m, I, bJ)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		i = L
		j = E
		k = D
		l = z
		n = I
		o = H
		p = K
		q = N
		r = bJ
		s = aj
		t = S
		u = f
		v = e
		w = 3
		goto a
	}
	X = i1
	goto af
ag:
	bK = aj
	goto ah
ai:
	if bK != 0 {
		aT = bK
		goto c
	}
	fc = base.B2i32(K == 0)
	if K == 0 {
		aT = fc
		goto c
	}
	if I == 1 {
		dz = L
		b8 = D
		b9 = I
		ca = K
		cb = X
		cc = fc
		cd = S
		goto m
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	fd = i5 & 32
	if fd != 0 {
		df = fd
		goto y
	}
	i6 = base.B2i32(I == 0)
	if I == 0 {
		aT = i6
		goto c
	}
	fe = I & 3
	if fe != 0 {
		aT = fe
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I+4)))
	i7 = *(*int32)(unsafe.Add(a, _consts[21]))
	if bL == i7 {
		df = bL
		goto y
	}
	ff = *(*int32)(unsafe.Add(a, _consts[68]))
	fg = base.B2i32(ff == bL)
	if ff == bL {
		aT = fg
		goto c
	}
	df = fg
y:
	dg = df
	goto aj
ak:
	bM = 0
	i9 = m.G1
	if i9 == 2 {
		goto d3
	}
	aS = I
	bN = 1
	fh = bM
	fi = bM
	fj = bM
d4:
	jj = m.G1
	if jj == 2 {
		goto d5
	}
	dh = bM
d6:
	jq = m.G1
	if jq == 0 {
		goto d7
	}
	bd = fh
	bO = fi
	bP = fj
d8:
	js = m.G1
	fl = 0
	if base.B2i32(js == fl)|base.B2i32(dh == fl) != 0 {
		goto d9
	}
	be = bO
ea:
	jv = m.G1
	if jv != 0 {
		goto eb
	}
	di = base.B2i32(be == 0)
ec:
	jw = m.G1
	if jw == 0 {
		goto ed
	}
	fn = be
ee:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(dh == 1) != 0 {
		goto ef
	}
	dl = aS
eg:
	jC = m.G1
	if jC != 0 {
		goto eh
	}
	if dl&-3 != 0 {
		goto ei
	}
	fo = 0
ej:
	fp = fo
ek:
	fq = fp
el:
	jD = m.G1
	if jD == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jN = m.G1
	if jN == 1 {
		i = L
		j = E
		k = D
		l = z
		n = I
		o = H
		p = K
		q = N
		r = X
		s = dg
		t = S
		u = f
		v = e
		w = 4
		goto a
	}
	bS = fu
	goto al
d3:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 20
	jd = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(bc)))
	jf = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	ji = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aS = je
	bN = ji
	fh = jf
	fi = jg
	fj = jh
	goto d4
A:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = ft
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aS
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = fr
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = fs
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 20
	fu = 0
	goto z
d5:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	dh = jp
	goto d6
d7:
	jr = m.G0
	aA = jr - 32
	m.G0 = aA
	fk = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = fk
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 303130
	bd = aA
	bO = fk
	bP = aA + 8
	goto d8
d9:
	m.StepsLeft = b - 1
	jt = Fn8515(m, bO, aS, 140, bP)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		fr = bO
		fs = bP
		ft = 0
		goto A
	}
	be = jt
	goto ea
eb:
	di = bP
	goto ec
ed:
	if di != 0 {
		bR = be
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if dj == 0 {
		bR = dj
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(dj+8)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if jx&15 != 1 {
		bR = bQ
		goto f
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	if jy != 3323 {
		bR = bQ
		goto f
	}
	if aS == bN {
		goto en
	}
	fm = 0
eo:
	fq = fm
	goto el
f:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bN
	fn = bR
	goto ee
en:
	fm = 6
	goto eo
ef:
	dk = 1
	m.StepsLeft = b - 1
	jA = Fn8516(m, aS, 140, dk, bd)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == dk {
		fr = fn
		fs = di
		ft = dk
		goto A
	}
	dl = jA
	goto eg
eh:
	fp = dl
	goto ek
ei:
	fo = 6
	goto ej
em:
	m.G0 = bd + 32
	fu = fq
	goto z
am:
	fv = jO
	goto an
ao:
	jQ = m.G0
	fw = 16
	dm = jQ - fw
	m.G0 = dm
	fx = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = fx
	jR = *(*int32)(unsafe.Add(a, uint32(fx+8)))
	m.StepsLeft = b - 1
	jS = Fn8479(m, jR)
	a = m.M
	b = m.StepsLeft
	m.G0 = dm + fw
	ab = base.B2i32(jS != 0)
	goto ap
aq:
	if ab != 0 {
		bX = D
		bY = K
		bZ = X
		b0 = S
		goto au
	}
	if X == 0 {
		ak = L
		al = D
		aB = I
		ar = K
		as = X
		at = ab
		au = S
		goto d
	}
	if K != 0 {
		goto ep
	}
	if z != 2 {
		ak = L
		al = D
		aB = I
		ar = K
		as = X
		at = ab
		au = S
		goto d
	}
	if e == 0 {
		ak = L
		al = D
		aB = I
		ar = K
		as = X
		at = ab
		au = S
		goto d
	}
B:
	jU = m.G0
	dn = jU - 16
	m.G0 = dn
	fy = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = fy
	jV = *(*int32)(unsafe.Add(a, uint32(fy+8)))
	m.StepsLeft = b - 1
	fz = Fn8496(m, jV)
	a = m.M
	b = m.StepsLeft
	if fz != 0 {
		goto eq
	}
	bT = 0
er:
	m.G0 = dn + 16
	if bT&1 != 0 {
		goto es
	}
	m.StepsLeft = b - 1
	jY = Fn7835(m, bT)
	a = m.M
	b = m.StepsLeft
	fA = jY
et:
	bU = 0
	jZ = base.B2i32(D == bU)
	if D == bU {
		dp = bU
		dq = jZ
		goto C
	}
	do = D & 3
	if do != 0 {
		dp = bU
		dq = do
		goto C
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(D)))
	dp = int32(uint32(j0) >> 31)
	dq = do
C:
	bV = dp
	bW = fA
	dr = dq
	goto ar
ep:
	if H == 2 {
		goto B
	}
	if e != 0 {
		goto B
	}
	ak = L
	al = D
	aB = I
	ar = K
	as = X
	at = ab
	au = S
	goto d
eq:
	jW = *(*int32)(unsafe.Add(a, uint32(fz+8)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW+32)))
	bT = jX
	goto er
es:
	fA = bT<<8 | 14
	goto et
as:
	m.StepsLeft = b - 1
	j2 = Fn3741(m, D, bW, L, E, 3777, z, H, I, bV)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		i = L
		j = E
		k = D
		l = z
		n = I
		o = H
		p = bV
		q = N
		r = bW
		s = ab
		t = dr
		u = f
		v = e
		w = 5
		goto a
	}
	ds = j2
	goto at
av:
	fB = base.B2i32(z == 2)
	if z == 2 {
		fD = fB
		dA = bX
		dB = I
		dC = bY
		dD = bZ
		dE = ab
		dF = b0
		goto aK
	}
	dQ = fB
	aW = bX
	am = z
	O = I
	ac = bY
	ad = bZ
	y = ab
	x = b0
	goto o
ax:
	fC = 1
	m.StepsLeft = b - 1
	Fn8492(m, L, 0, fC)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == fC {
		i = L
		j = E
		k = dt
		l = z
		n = du
		o = H
		p = dv
		q = N
		r = dw
		s = dx
		t = dy
		u = f
		v = e
		w = 6
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	ka = *(*int32)(unsafe.Add(a, _consts[20]))
	b7 = ka
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3887(m, b7, 16809587, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		i = b7
		j = E
		k = b1
		l = z
		n = b2
		o = H
		p = b3
		q = N
		r = b4
		s = b5
		t = b6
		u = f
		v = e
		w = 7
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	kf = *(*int32)(unsafe.Add(a, _consts[20]))
	ce = kf
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3887(m, ce, 16948472, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		i = ce
		j = E
		k = b8
		l = z
		n = b9
		o = H
		p = ca
		q = N
		r = cb
		s = cc
		t = cd
		u = f
		v = e
		w = 8
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	kk = *(*int32)(unsafe.Add(a, _consts[20]))
	cf = kk
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3887(m, cf, 16802366, 0)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		i = cf
		j = E
		k = dA
		l = z
		n = dB
		o = H
		p = dC
		q = N
		r = dD
		s = dE
		t = dF
		u = f
		v = e
		w = 9
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if z == 2 {
		hk = ak
		eF = E
		eG = al
		eH = z
		eI = aB
		eJ = H
		eK = ar
		eL = N
		eM = as
		eN = at
		eO = au
		goto c8
	}
	kp = m.G0
	fE = 16
	dG = kp - fE
	m.G0 = dG
	fF = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = fF
	kq = *(*int32)(unsafe.Add(a, uint32(fF+8)))
	m.StepsLeft = b - 1
	kr = Fn8479(m, kq)
	a = m.M
	b = m.StepsLeft
	m.G0 = dG + fE
	if kr != 0 {
		dQ = ak
		aW = al
		am = z
		O = aB
		ac = ar
		ad = as
		y = at
		x = au
		goto o
	}
	ks = m.G0
	dH = ks - 16
	m.G0 = dH
	fG = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = fG
	kt = *(*int32)(unsafe.Add(a, uint32(fG+8)))
	m.StepsLeft = b - 1
	fH = Fn8496(m, kt)
	a = m.M
	b = m.StepsLeft
	if fH != 0 {
		goto eu
	}
	cg = 0
ev:
	m.G0 = dH + 16
	fI = 0
	fJ = base.B2i32(cg&1 == fI)
	if fJ == fI {
		goto ew
	}
	m.StepsLeft = b - 1
	kw = Fn7835(m, cg)
	a = m.M
	b = m.StepsLeft
	fK = kw
ex:
	ch = fK
	dI = fJ
	goto aR
eu:
	ku = *(*int32)(unsafe.Add(a, uint32(fH+8)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku+32)))
	cg = kv
	goto ev
ew:
	fK = cg<<8 | 14
	goto ex
aS:
	dJ = 0
	ky = m.G1
	if ky == 2 {
		goto ey
	}
	ci = al
	dK = ch
	dL = ak
	dM = E
	dN = dJ
	fL = dJ
ez:
	kJ = m.G1
	if kJ == 2 {
		goto eA
	}
	fM = dJ
eB:
	kQ = m.G1
	if kQ == 0 {
		goto eC
	}
	dO = fL
eD:
	kS = m.G1
	fN = 0
	if base.B2i32(kS == fN)|base.B2i32(fM == fN) != 0 {
		goto eE
	}
	fO = ci
eF:
	kV = m.G1
	if kV == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	k5 = m.G1
	if k5 == 1 {
		i = ak
		j = E
		k = al
		l = ch
		n = dI
		o = H
		p = ar
		q = N
		r = as
		s = at
		t = au
		u = f
		v = e
		w = 10
		goto a
	}
	dP = fP
	goto aT
ey:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 24
	kC = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(aU)))
	kE = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	ci = kD
	dK = kE
	dL = kF
	dM = kG
	dN = kH
	fL = kI
	goto ez
eH:
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = 0
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + 4
	k1 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ci
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = dN
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = dO
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 24
	fP = 0
	goto D
eA:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 4
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	fM = kP
	goto eB
eC:
	m.StepsLeft = b - 1
	kR = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	dO = kR
	goto eD
eE:
	m.StepsLeft = b - 1
	kT = Fn3737(m, ci, dK, dL, dM, dN, dO)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		goto eH
	}
	fO = kT
	goto eF
eG:
	fP = fO
	goto D
aU:
	cj = dQ
	goto aV
aW:
	if cj != 0 {
		cB = cj
		cC = E
		c = aW
		ae = am
		P = O
		h = H
		bo = ac
		d = N
		A = ad
		goto g
	}
	ck = base.B2i32(H != 2)
	goto aX
aY:
	if ck != 0 {
		f7 = ck
		U = aW
		bj = am
		aY = H
		an = N
		goto bc
	}
	fQ = base.B2i32(O&1 == 0)
	if O&1 == 0 {
		cB = fQ
		cC = E
		c = aW
		ae = am
		P = O
		h = H
		bo = ac
		d = N
		A = ad
		goto g
	}
	dR = 1
	fR = fQ
	aC = O & -2
	fS = am >> (uint(dR) % 32)
	aD = O >> (uint(dR) % 32)
	fT = am | dR
	goto aZ
a1:
	m.StepsLeft = b - 1
	lb = Fn8668(m, bg)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		i = dS
		j = E
		k = aC
		l = cl
		n = O
		o = aD
		p = ac
		q = bg
		r = ad
		s = y
		t = x
		u = f
		v = e
		w = 11
		goto a
	}
	fU = lb
	goto a2
a3:
	fV = aC + bg
	cm = cl + aD
	fW = base.B2i32(0 <= cm+1073741824)
	if 0 <= cm+1073741824 {
		dS = fW
		cl = cm
		bg = fV
		goto a0
	}
	dT = fW
	cn = cm
	bh = fV
	goto a4
a5:
	dU = 0
	lf = m.G1
	if lf == 2 {
		goto eI
	}
	bi = cn
	fX = dU
	fY = dU
eJ:
	ln = m.G1
	if ln == 2 {
		goto eK
	}
	fZ = dU
eL:
	lu = m.G1
	if lu == 0 {
		goto eM
	}
	co = fX
	cp = fY
eN:
	lw = m.G1
	f1 = 0
	if base.B2i32(lw == f1)|base.B2i32(fZ == f1) != 0 {
		goto eO
	}
	aE = co
eP:
	lz = m.G1
	if lz == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lK = m.G1
	if lK == 1 {
		i = dT
		j = E
		k = aC
		l = cn
		n = O
		o = aD
		p = ac
		q = bh
		r = ad
		s = y
		t = x
		u = f
		v = e
		w = 12
		goto a
	}
	f6 = f5
	goto a6
eI:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 12
	lj = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(dV)))
	ll = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	bi = lk
	fX = ll
	fY = lm
	goto eJ
eR:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = 0
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bi
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = cp
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 12
	f5 = 0
	goto E
eK:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	fZ = lt
	goto eL
eM:
	f0 = bi >> 31
	lv = *(*int32)(unsafe.Add(a, _consts[2]))
	co = lv
	cp = f0 ^ bi - f0
	goto eN
eO:
	dW = 1
	m.StepsLeft = b - 1
	lx = Fn3147(m, co, dW, dW)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == dW {
		goto eR
	}
	aE = lx
	goto eP
eQ:
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dX&16384 != 0 {
		goto eS
	}
	lA = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = cp
	f3 = dX
	f4 = 1
eT:
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = f4
	if bi < 0 {
		goto eU
	}
eV:
	f5 = aE
	goto E
eS:
	f2 = dX&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aE))) = f2
	f3 = f2
	f4 = cp
	goto eT
eU:
	*(*int32)(unsafe.Add(a, uint32(aE))) = f3 & -8193
	goto eV
a8:
	m.StepsLeft = b - 1
	lM = Fn8668(m, aX)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		i = dZ
		j = E
		k = aC
		l = aX
		n = O
		o = aD
		p = ac
		q = bh
		r = ad
		s = y
		t = x
		u = f
		v = e
		w = 13
		goto a
	}
	cq = lM
	goto a9
ba:
	m.StepsLeft = b - 1
	lP = Fn3204(m, aX, O)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		i = cq
		j = E
		k = aC
		l = aX
		n = O
		o = aD
		p = ac
		q = bh
		r = ad
		s = y
		t = x
		u = f
		v = e
		w = 14
		goto a
	}
	d0 = lP
	goto bb
bd:
	lT = base.B2i32(O&aY&1 == 0)
	if O&aY&1 == 0 {
		cB = lT
		cC = E
		c = U
		ae = bj
		P = O
		h = aY
		bo = ac
		d = an
		A = ad
		goto g
	}
	f8 = 1
	f9 = O >> (uint(f8) % 32)
	d1 = 0
	cr = base.B2i32(U&3 == d1) & base.B2i32(U != d1)
	cs = base.B2i32(d1 <= f9)
	av = f9
	ct = aY >> (uint(f8) % 32)
	cu = -1
	goto be
bf:
	if cs != 0 {
		d7 = cr
		gl = cs
		d8 = bj
		gm = O
		d9 = ct
		gn = cu
		goto bm
	}
	if cr != 0 {
		goto eW
	}
	d2 = cu
eX:
	ga = ct + d2
	d3 = bj >> 1
	if d3 <= ga {
		F = U
		G = an
		goto b
	}
	d4 = 1
	gb = d3 << (uint(d4) % 32)
	bk = ga
	gc = gb
	gd = gb | d4
	ge = d3
	cv = av << (uint(d4) % 32)
	d5 = d2
	goto bg
eW:
	lV = *(*int32)(unsafe.Add(a, uint32(U)))
	d2 = (lV ^ -1) >> 31
	goto eX
bi:
	m.StepsLeft = b - 1
	lX = Fn8668(m, bl)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		i = bk
		j = d6
		k = U
		l = bl
		n = cw
		o = av
		p = cv
		q = an
		r = d5
		s = y
		t = x
		u = f
		v = e
		w = 15
		goto a
	}
	gf = lX
	goto bj
bk:
	gg = bl + cv
	cx = cw + av
	gh = base.B2i32(bk < cx)
	if bk < cx {
		d6 = gh
		bl = gg
		cw = cx
		goto bh
	}
	gi = gh
	gj = gg
	gk = cx
	goto bl
bn:
	if d7 != 0 {
		goto eY
	}
	ea = 1
eZ:
	gp = d9 + ea
	eb = d8 >> 1
	if gp <= eb {
		F = U
		G = an
		goto b
	}
	ec = 1
	gq = eb << (uint(ec) % 32)
	bm = gp
	gr = gq
	gs = gq | ec
	gt = eb
	cy = av << (uint(ec) % 32)
	ed = ea
	goto bo
eY:
	l5 = *(*int32)(unsafe.Add(a, uint32(U)))
	ea = int32(uint32(l5^-1) >> 31)
	goto eZ
bq:
	m.StepsLeft = b - 1
	l7 = Fn8668(m, bn)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		i = bm
		j = ee
		k = U
		l = bn
		n = cz
		o = av
		p = cy
		q = an
		r = ed
		s = y
		t = x
		u = f
		v = e
		w = 16
		goto a
	}
	gu = l7
	goto br
bs:
	gv = bn + cy
	cA = cz + av
	gw = base.B2i32(cA < bm)
	if cA < bm {
		ee = gw
		bn = gv
		cz = cA
		goto bp
	}
	gx = gw
	gy = gv
	gz = cA
	goto bt
bu:
	cD = 0
	gA = base.B2i32(bo != cD) & base.B2i32(A != cD)
	bp = cD
	cE = base.B2i32(gA == cD)
	J = gA
	goto bv
bw:
	if cE != 0 {
		gD = bp
		gE = cE
		goto bC
	}
	md = base.B2i32(c == 0)
	if c == 0 {
		eg = bp
		eh = md
		goto F
	}
	ef = c & 3
	if ef != 0 {
		eg = bp
		eh = ef
		goto F
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)))
	eg = int32(uint32(me) >> 31)
	eh = ef
F:
	cF = eg
	ei = eh
	goto bx
by:
	gB = 1
	m.StepsLeft = b - 1
	mg = Fn5813(m, ae, h, P, cF, gB)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == gB {
		i = cF
		j = ei
		k = c
		l = ae
		n = P
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 17
		goto a
	}
	ej = mg
	goto bz
bA:
	gC = mi
	goto bB
bD:
	aF = P & 1
	cG = base.B2i32(f == 2)
	goto bE
bF:
	if cG != 0 {
		aZ = aF
		em = cG
		aG = ae
		goto p
	}
	gF = base.B2i32(aF == 0)
	if aF == 0 {
		aZ = aF
		em = gF
		aG = ae
		goto p
	}
	bq = gF
	goto bG
bH:
	m.StepsLeft = b - 1
	mm = Fn6750(m, P)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		i = aF
		j = bq
		k = c
		l = ae
		n = P
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 18
		goto a
	}
	gG = mm
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 3
	cH = base.B2i32(h != 2)
	goto bK
bL:
	if cH != 0 {
		gI = cH
		goto bP
	}
	cI = d + 88
	goto bM
bN:
	m.StepsLeft = b - 1
	mr = Fn7539(m, f, 3778, cI)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		i = cI
		j = bq
		k = c
		l = ae
		n = P
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 19
		goto a
	}
	gH = mr
	goto bO
bQ:
	ek = 0
	if c == ek {
		el = ek
		goto G
	}
	if c&3 != 0 {
		el = ek
		goto G
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)))
	el = int32(uint32(mv) >> 31)
G:
	cJ = d + 88
	cK = el
	goto bR
bS:
	m.StepsLeft = b - 1
	mx = Fn7538(m, f, h, cK, 3778, cJ)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		i = cJ
		j = bq
		k = c
		l = cK
		n = P
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 20
		goto a
	}
	gJ = mx
	goto bT
bU:
	C = em
	goto bV
bW:
	if C != 0 {
		ev = aZ
		cS = aG
		B = P
		goto q
	}
	gK = base.B2i32(aZ == 0)
	if aZ == 0 {
		ev = gK
		cS = aG
		B = P
		goto q
	}
	en = gK
	goto bX
bY:
	m.StepsLeft = b - 1
	mD = Fn6750(m, P)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		i = en
		j = C
		k = c
		l = aG
		n = P
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 21
		goto a
	}
	gL = mD
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 3
	cL = base.B2i32(h != 2)
	goto b1
b2:
	if cL != 0 {
		gN = cL
		goto b6
	}
	cM = d + 88
	goto b3
b4:
	m.StepsLeft = b - 1
	mI = Fn7539(m, x, 3779, cM)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		i = cM
		j = C
		k = c
		l = aG
		n = P
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 22
		goto a
	}
	gM = mI
	goto b5
b7:
	aH = 0
	mM = m.G0
	eo = mM - 16
	if h == aH {
		goto l
	}
	if h&3 != 0 {
		goto l
	}
	mN = *(*int32)(unsafe.Add(a, uint32(h)))
	if mN&31 != 20 {
		goto l
	}
	mO = *(*int32)(unsafe.Add(a, uint32(h+16)))
	et = mO
H:
	if c == 0 {
		eu = aH
		goto I
	}
	if c&3 != 0 {
		eu = aH
		goto I
	}
	mX = *(*int32)(unsafe.Add(a, uint32(c)))
	eu = int32(uint32(mX) >> 31)
I:
	cP = d + 88
	cQ = eu
	cR = et
	goto b8
l:
	if 44799 < uint32(h) {
		goto e0
	}
	gO = 8
e1:
	cN = int32(uint32(h) >> (uint(gO) % 32))
	if cN == 0 {
		es = aH
		goto J
	}
	mP = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(mP) <= uint32(cN) {
		es = aH
		goto J
	}
	ep = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = ep
	gP = ep + 20
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(ep+16))))
	if mQ&1 == 0 {
		goto e2
	}
	eq = gP
e3:
	gQ = int32(uint32(cN) >> 9)
	mS = *(*int32)(unsafe.Add(a, uint32(eq)))
	if uint32(mS) <= uint32(gQ) {
		cO = aH
		goto K
	}
	mT = *(*int32)(unsafe.Add(a, uint32(eq+4)))
	er = *(*int32)(unsafe.Add(a, uint32(mT+gQ<<2)))
	if er == 0 {
		cO = aH
		goto K
	}
	gR = er + 20
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(er+16))))
	if mU&1 != 0 {
		goto e4
	}
	mV = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = mV
e5:
	cO = gS + cN&511<<3 + 8
K:
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = eo + 12
	if cO == 0 {
		goto e6
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	es = mW
J:
	et = es
	goto H
e0:
	gO = 12
	goto e1
e2:
	mR = *(*int32)(unsafe.Add(a, uint32(gP)))
	eq = mR
	goto e3
e4:
	gS = gR
	goto e5
e6:
	et = 0
	goto H
b9:
	m.StepsLeft = b - 1
	mZ = Fn7538(m, x, cR, cQ, 3779, cP)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		i = cP
		j = C
		k = c
		l = cQ
		n = cR
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 23
		goto a
	}
	gT = mZ
	goto ca
cb:
	cT = ev
	goto cc
cd:
	gU = m2
	goto ce
cf:
	ew = cT
	a0 = cS
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(g == 24) != 0 {
		goto e8
	}
	cU = ew
e9:
	m7 = m.G1
	if m7 == 0 {
		goto fa
	}
fb:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(g == 25) != 0 {
		goto fc
	}
	ex = a0
fd:
	nb = m.G1
	if nb == 0 {
		ew = cU
		a0 = ex
		goto e7
	}
	gW = cU
	af = ex
	goto cg
e8:
	m.StepsLeft = b - 1
	m5 = Fn8668(m, a0)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		i = ew
		j = C
		k = c
		l = a0
		n = B
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 24
		goto a
	}
	cU = m5
	goto e9
fa:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto fb
fc:
	gV = 1
	m.StepsLeft = b - 1
	m9 = Fn8516(m, a0, 43, gV, d)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == gV {
		i = cU
		j = C
		k = c
		l = a0
		n = B
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 25
		goto a
	}
	ex = m9
	goto fd
ch:
	br = gW
	goto ci
cj:
	gX = nc
	goto ck
cl:
	gY = 1
	m.StepsLeft = b - 1
	nf = Fn6743(m, B, gY)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == gY {
		i = br
		j = C
		k = c
		l = af
		n = B
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 26
		goto a
	}
	cV = nf
	goto cm
cn:
	ni = base.B2i32(0 <= cV)
	if 0 <= cV {
		bu = ni
		R = af
		goto r
	}
	nj = base.B2i32(c == 0)
	if c == 0 {
		bB = nj
		aL = C
		ai = c
		a5 = af
		az = B
		ap = h
		aM = J
		Y = d
		aN = A
		aO = y
		aP = x
		goto i
	}
	gZ = c & 3
	if gZ != 0 {
		bB = gZ
		aL = C
		ai = c
		a5 = af
		az = B
		ap = h
		aM = J
		Y = d
		aN = A
		aO = y
		aP = x
		goto i
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	g1 = base.B2i32(0 <= g0)
	if 0 <= g0 {
		bB = g1
		aL = C
		ai = c
		a5 = af
		az = B
		ap = h
		aM = J
		Y = d
		aN = A
		aO = y
		aP = x
		goto i
	}
	ey = g1
	goto co
cp:
	m.StepsLeft = b - 1
	nl = Fn6743(m, h, af)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		i = ey
		j = C
		k = c
		l = af
		n = B
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 27
		goto a
	}
	cW = nl
	goto cq
cr:
	no = base.B2i32(0 <= cW)
	if 0 <= cW {
		F = c
		G = d
		goto b
	}
	g2 = no
	goto cs
cu:
	m.StepsLeft = b - 1
	nq = Fn8668(m, a1)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		i = ez
		j = C
		k = c
		l = a1
		n = B
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 28
		goto a
	}
	g3 = nq
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	bs = d + 32
	goto cx
cy:
	g4 = 1
	m.StepsLeft = b - 1
	nu = Fn8516(m, a1, 43, g4, bs)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == g4 {
		i = bs
		j = C
		k = c
		l = a1
		n = B
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 29
		goto a
	}
	bt = nu
	goto cz
cA:
	m.StepsLeft = b - 1
	nx = Fn6743(m, h, bt)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		i = bs
		j = C
		k = c
		l = bt
		n = B
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 30
		goto a
	}
	cX = nx
	goto cB
cC:
	g5 = base.B2i32(cX < 0)
	if cX < 0 {
		ez = g5
		a1 = bt
		goto ct
	}
	g6 = g5
	goto cD
cE:
	m.StepsLeft = b - 1
	nC = Fn6743(m, R, h)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		i = bu
		j = C
		k = c
		l = R
		n = B
		o = h
		p = J
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 31
		goto a
	}
	Q = nC
	goto cF
cG:
	if Q != 0 {
		ha = bu
		goto cK
	}
	nF = base.B2i32(c == 0)
	if c == 0 {
		eA = nF
		goto L
	}
	g7 = c & 3
	if g7 != 0 {
		eA = g7
		goto L
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	nG = base.B2i32(g8 < 0)
	if g8 < 0 {
		F = c
		G = d
		goto b
	}
	eA = nG
L:
	eB = eA
	goto cH
cI:
	m.StepsLeft = b - 1
	nI = Fn8668(m, R)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		i = eB
		j = C
		k = c
		l = R
		n = B
		o = h
		p = Q
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 32
		goto a
	}
	g9 = nI
	goto cJ
cL:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = B
	cY = d + 80
	goto cM
cN:
	hb = 1
	m.StepsLeft = b - 1
	nN = Fn8516(m, R, 43, hb, cY)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == hb {
		i = cY
		j = C
		k = c
		l = R
		n = B
		o = h
		p = Q
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 33
		goto a
	}
	cZ = nN
	goto cO
cP:
	m.StepsLeft = b - 1
	nQ = Fn6743(m, R, cZ)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		i = cZ
		j = C
		k = c
		l = R
		n = B
		o = h
		p = Q
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 34
		goto a
	}
	eC = nQ
	goto cQ
cR:
	if eC != Q {
		F = c
		G = d
		goto b
	}
	nT = base.B2i32(c == 0)
	if c == 0 {
		bx = nT
		aw = C
		aa = c
		a3 = R
		ao = B
		ag = h
		ah = Q
		V = d
		by = A
		ax = y
		ay = x
		goto h
	}
	hc = c & 3
	if hc != 0 {
		bx = hc
		aw = C
		aa = c
		a3 = R
		ao = B
		ag = h
		ah = Q
		V = d
		by = A
		ax = y
		ay = x
		goto h
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	he = base.B2i32(0 <= hd)
	if 0 <= hd {
		bx = he
		aw = C
		aa = c
		a3 = R
		ao = B
		ag = h
		ah = Q
		V = d
		by = A
		ax = y
		ay = x
		goto h
	}
	eD = he
	goto cS
cT:
	m.StepsLeft = b - 1
	nV = Fn6743(m, R, h)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		i = eD
		j = C
		k = c
		l = R
		n = B
		o = h
		p = Q
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 35
		goto a
	}
	c0 = nV
	goto cU
cV:
	nY = base.B2i32(c0 != Q)
	if c0 != Q {
		F = c
		G = d
		goto b
	}
	hf = nY
	goto cW
cY:
	m.StepsLeft = b - 1
	n0 = Fn8668(m, a2)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		i = eE
		j = C
		k = c
		l = a2
		n = B
		o = h
		p = Q
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 36
		goto a
	}
	hg = n0
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = B
	bv = d - -64
	goto c1
c2:
	hh = 1
	m.StepsLeft = b - 1
	n4 = Fn8516(m, a2, 43, hh, bv)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == hh {
		i = bv
		j = C
		k = c
		l = a2
		n = B
		o = h
		p = Q
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 37
		goto a
	}
	bw = n4
	goto c3
c4:
	m.StepsLeft = b - 1
	n7 = Fn6743(m, bw, h)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		i = bv
		j = C
		k = c
		l = bw
		n = B
		o = h
		p = Q
		q = d
		r = A
		s = y
		t = x
		u = f
		v = e
		w = 38
		goto a
	}
	c1 = n7
	goto c5
c6:
	hi = base.B2i32(c1 == Q)
	if c1 == Q {
		eE = hi
		a2 = bw
		goto cX
	}
	hj = hi
	goto c7
c9:
	oc = *(*int32)(unsafe.Add(a, _consts[20]))
	c2 = oc
	goto da
db:
	m.StepsLeft = b - 1
	Fn3887(m, c2, 16802418, 0)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		i = c2
		j = eF
		k = eG
		l = eH
		n = eI
		o = eJ
		p = eK
		q = eL
		r = eM
		s = eN
		t = eO
		u = f
		v = e
		w = 39
		goto a
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.StepsLeft = b - 1
	oh = Fn6743(m, a3, ag)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		i = bx
		j = aw
		k = aa
		l = a3
		n = ao
		o = ag
		p = ah
		q = V
		r = by
		s = ax
		t = ay
		u = f
		v = e
		w = 40
		goto a
	}
	bz = oh
	goto df
dg:
	hl = 0
	if bz != 0 {
		goto fe
	}
	hm = hl
ff:
	if hm != 0 {
		F = aa
		G = V
		goto b
	}
	hn = base.B2i32(bz == hl)
	goto dh
fe:
	hm = base.B2i32(bz != ah)
	goto ff
di:
	m.StepsLeft = b - 1
	ol = Fn8668(m, aI)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		i = c3
		j = aw
		k = aa
		l = aI
		n = ao
		o = ag
		p = ah
		q = V
		r = aJ
		s = ax
		t = ay
		u = f
		v = e
		w = 41
		goto a
	}
	ho = ol
	goto dj
dk:
	if aJ&1 != 0 {
		F = aa
		G = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = ao
	bA = V + 48
	goto dl
dm:
	hp = 1
	m.StepsLeft = b - 1
	op = Fn8516(m, aI, 43, hp, bA)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == hp {
		i = bA
		j = aw
		k = aa
		l = aI
		n = ao
		o = ag
		p = ah
		q = V
		r = aJ
		s = ax
		t = ay
		u = f
		v = e
		w = 42
		goto a
	}
	a4 = op
	goto dn
do:
	m.StepsLeft = b - 1
	os = Fn6743(m, a4, ag)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		i = bA
		j = aw
		k = aa
		l = a4
		n = ao
		o = ag
		p = ah
		q = V
		r = aJ
		s = ax
		t = ay
		u = f
		v = e
		w = 43
		goto a
	}
	aK = os
	goto dp
dq:
	eP = base.B2i32(aK == 0)
	if aK == ah {
		c3 = aK
		aI = a4
		aJ = eP
		goto s
	}
	hq = base.B2i32(aK == 0)
	if aK == 0 {
		c3 = hq
		aI = a4
		aJ = eP
		goto s
	}
	hr = hq
	hs = eP
	goto dr
ds:
	m.StepsLeft = b - 1
	ox = Fn6743(m, ap, a5)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		i = bB
		j = aL
		k = ai
		l = a5
		n = az
		o = ap
		p = aM
		q = Y
		r = aN
		s = aO
		t = aP
		u = f
		v = e
		w = 44
		goto a
	}
	eQ = ox
	goto dt
dv:
	m.StepsLeft = b - 1
	oB = Fn8668(m, a6)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		i = c4
		j = aL
		k = ai
		l = a6
		n = az
		o = ap
		p = aM
		q = Y
		r = aN
		s = aO
		t = aP
		u = f
		v = e
		w = 45
		goto a
	}
	goto dw
dx:
	if c4 == 0 {
		F = ai
		G = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = az
	bC = Y + 16
	goto dy
dz:
	hu = 1
	m.StepsLeft = b - 1
	oF = Fn8516(m, a6, 43, hu, bC)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == hu {
		i = bC
		j = aL
		k = ai
		l = a6
		n = az
		o = ap
		p = aM
		q = Y
		r = aN
		s = aO
		t = aP
		u = f
		v = e
		w = 46
		goto a
	}
	c5 = oF
	goto dA
dB:
	m.StepsLeft = b - 1
	oI = Fn6743(m, ap, c5)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		i = bC
		j = aL
		k = ai
		l = c5
		n = az
		o = ap
		p = aM
		q = Y
		r = aN
		s = aO
		t = aP
		u = f
		v = e
		w = 47
		goto a
	}
	eR = oI
	goto dC
dD:
	m.G0 = G + 96
	m.StepsLeft = b
	return F
}
func Fn7659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, j5, j6, j7, j8, j9, I, ka, kb, kc, kd, ke, kf, kg, kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, D, aq, c, aa, fV, ab, fW, R int32
	var fX, bK, V, S, e, d, g, h, f, kr, ks, kt, ku, kv, kw, kx int32
	var i, ky, kz, fY, kA, fZ, ef, f0, kB, kC, eg, a6, a7, J, kD, bL int32
	var a8, kE, ay, kF, f1, f2, f3, eh, ei, a9, kG, f4, f5, kH, kI, kJ int32
	var kK, kL, kM, kN, ar, kO, kP, kQ, kR, kS, kT, kU, f6, kV, f7, kW int32
	var kX, kY, f8, kZ, k0, f9, ga, k1, k2, k3, k4, k5, k6, gb, k7, k8 int32
	var k9, la, lb, gc, lc, az, ld, le, aJ, lf, gd, ge, gf, gg, ej, ek int32
	var el, bM, em, lg, lh, gh, li, en, lj, gi, aK, aL, B, lk, ll, bN int32
	var lm, ln, lo, ac, lp, gj, bO, ak, lq, bP, lr, gk, ls, gl, eo, lt int32
	var lu, aM, lv, lw, lx, ly, lz, lA, lB, lC, ba, lD, lE, lF, lG, lH int32
	var lI, lJ, gm, lK, lL, lM, ep, lN, gn, gp, lO, lP, lQ, lR, lS, lT int32
	var lU, gq, lV, lW, lX, lY, lZ, l3, l4, gr, l5, l6, l7, l8, l9, ma int32
	var mb, aA, mc, md, me, mf, mg, mh, mi, eq, mj, er, mk, ml, gs, gt int32
	var gu, es, mm, gv, mn, mo, mp, gw, mq, mr, gx, ms, mt, mu, mv, mw int32
	var gy, mx, my, mz, mA, mB, mC, et, mD, gz, gA, mE, mF, bb, mG, bQ int32
	var mH, mI, mJ, aN, mK, aB, mL, mM, mN, mO, gB, mP, mQ, eu, mR, gC int32
	var mS, ev, mT, mU, gD, aO, mV, mW, gE, mX, mY, gF, gG, ew, mZ, m0 int32
	var bR, af, ex, C, m1, gH, m2, m3, m4, m5, gI, m6, gJ, gK, gL, gM int32
	var gN, gO, ey, bS, bT, bU, m7, bV, m8, m9, na, nb, nc, bW, nd, ne int32
	var nf, ng, al, O, gP, gQ, nh, ni, nj, nk, nl, nm, nn, ez, no, gR int32
	var aP, aC, np, nq, eA, eB, aQ, nr, gS, gT, eC, gU, ns, eD, nt, eE int32
	var eF, nu, nv, bX, bY, eG, bZ, nw, gV, nx, ny, gW, aR, aS, aD, aT int32
	var nz, gX, gY, gZ, g0, nA, nB, eH, nC, g1, nD, nE, g2, g3, g4, g5 int32
	var g6, nF, nG, nH, nI, nJ, nK, b0, nL, nM, nN, g7, nO, eI, nP, b1 int32
	var g8, b2, g9, nQ, nR, ha, hb, hc, hd, eJ, he, eK, eL, nS, hf, hg int32
	var aU, eM, G, H, nT, eN, nU, nV, hh, hi, nW, bc, ad, W, ag, K int32
	var nX, hj, nY, nZ, n0, T, n1, n2, hk, hl, n3, eO, eP, n4, hm, n5 int32
	var n6, ah, n7, n8, hn, ho, hp, hq, bd, n9, b3, oa, ob, oc, aV, od int32
	var oe, of, og, oh, U, oi, oj, hr, hs, ok, eQ, eR, ol, ht, om, on int32
	var am, oo, op, hu, hv, hw, hx, aE, as, aF, oq, eS, or, os, ot, ou int32
	var ov, eT, ow, ox, oy, an, hy, hz, oz, oA, oB, oC, oD, oE, oF, eU int32
	var oG, oH, hA, hB, be, oI, b4, aW, oJ, hC, oK, oL, eV, oM, oN, oO int32
	var hD, oP, hE, oQ, hF, hG, oR, oS, oT, oU, oV, oW, eW, oX, oY, oZ int32
	var hH, o0, hI, X, bf, bg, o1, at, hJ, aG, o2, bh, o3, b5, b6, hK int32
	var b7, b8, b9, ca, o4, o5, o6, hL, eX, cb, eY, eZ, e0, e1, e2, o7 int32
	var o8, cc, o9, cd, pa, pb, pc, pd, pe, aX, pf, pg, ph, pi, pj, pk int32
	var bi, ce, au, hM, hN, hO, pl, pm, pn, po, pp, pq, pr, e3, ps, pt int32
	var pu, pv, cf, bj, cg, pw, px, py, ch, ci, pz, hP, pA, pB, e4, pC int32
	var cj, e5, hQ, pD, hR, e6, e7, pE, pF, hS, pG, hT, pH, hU, hV, hW int32
	var hX, pI, pJ, pK, pL, pM, pN, aY, pO, pP, pQ, e8, pR, e9, pS, L int32
	var ck, bk, aZ, E, Y, F, Q, pT, fa, pU, pV, pW, pX, pY, cl, pZ int32
	var p0, p1, p2, bl, cm, fb, cn, p3, p4, p5, p6, p7, p8, p9, co, qa int32
	var hY, qb, qc, cp, qd, qe, hZ, qf, fc, qg, qh, qi, h0, qj, fd, fe int32
	var ff, qk, ql, qm, qn, qo, qp, cq, qq, qr, qs, h1, qt, cr, qu, qv int32
	var h2, h3, cs, ct, qw, h4, qx, qy, qz, h5, cu, qA, h6, h7, h8, qB int32
	var qC, fg, h9, qD, qE, qF, ia, a0, ao, fh, av, qG, qH, qI, cv, qJ int32
	var cw, bm, qK, qL, qM, cx, qN, qO, qP, ib, ic, cy, cz, qQ, id, qR int32
	var qS, qT, ie, cA, qU, ig, ih, qV, qW, fi, ii, bn, cB, cC, cD, qX int32
	var qY, qZ, q0, q1, q2, q3, q4, ij, q5, q6, bo, bp, q7, q8, q9, ra int32
	var rb, rc, rd, fj, re, ik, rf, il, im, rg, rh, fk, ri, cE, rj, rk int32
	var fl, rl, rm, in, rn, io, ro, ip, iq, ir, rp, rq, rr, rs, rt, ru int32
	var is, rv, rw, rx, fm, ry, it, rz, fn, rA, fo, bq, iu, iv, iw, fp int32
	var fq, ix, rB, iy, iz, Z, ai, cF, aw, fr, ae, rC, iA, cG, fs, cH int32
	var rD, iB, iC, cI, cJ, rE, iD, rF, rG, rH, iE, cK, rI, iF, iG, rJ int32
	var rK, ft, rL, rM, iH, iI, aH, aj, rN, cL, rO, iJ, fu, fv, iK, rP int32
	var fw, iL, rQ, rR, iM, cM, cN, iN, a1, cO, cP, br, bs, cQ, rS, cR int32
	var rT, rU, rV, rW, rX, cS, rY, rZ, r0, r1, aI, iO, iP, iQ, r2, r3 int32
	var r4, r5, r6, r7, r8, cT, r9, sa, iR, sb, fx, ap, sc, iS, cU, sd int32
	var iT, fy, se, iU, sf, sg, cV, sh, si, iV, sj, fz, sk, iW, iX, sl int32
	var sm, sn, fA, fB, fC, so, sp, sq, sr, ss, st, cW, su, sv, sw, iY int32
	var sx, bt, sy, cX, sz, fD, iZ, i0, sA, fE, i1, i2, sB, sC, i3, cY int32
	var sD, bu, i4, i5, i6, i7, i8, i9, sE, ja, sF, jb, sG, a2, a3, bv int32
	var bw, cZ, bx, by, sH, sI, jc, jd, c0, je, jf, sJ, sK, sL, jg, c1 int32
	var sM, jh, ji, sN, sO, fF, jj, sP, jk, jl, jm, c2, sQ, c3, c4, sR int32
	var sS, sT, fG, sU, c5, c6, bz, c7, bA, bB, bC, bD, bE, sV, c8, sW int32
	var sX, bF, jn, fH, jo, sY, sZ, fI, jp, fJ, s0, jq, c9, a4, da, fK int32
	var fL, fM, s1, s2, jr, js, db, dc, s3, jt, s4, s5, s6, ju, dd, s7 int32
	var jv, jw, s8, s9, fN, ax, ta, tb, jx, jy, jz, de, df, tc, td, jA int32
	var te, jB, jC, jD, fO, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, jQ, tf, bG, dg, dh, di, dj, dk, bH, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, tg, th, ti, fP, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, tj, tk, dJ, tl, tm, tn, dK, dL, bI, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, to, tp, tq, bJ int32
	var fQ, fR, a5, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, tr int32
	var ts, tt, tu, jR, eb, ec, tv, jS, tw, tx, ty, tz, tA, jT, tB, tC int32
	var ed, fS, tD, tE, tF, tG, tH, tI, tJ, jU, tK, tL, tM, jV, jW, fT int32
	var jX, jY, fU, tN, jZ, tO, tP, j0, tQ, tR, tS, tT, tU, tV, tW, tX int32
	var j1, tY, tZ, t0, j2, t1, ee, t2, t3, t4, j3, t5, t6, t7, j, k int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, A, t8 int32
	var t9, ua, ub, uc, ud, N, ue, uf, ug int32
	var j4 int64
	P = 0
	j5 = m.G1
	if j5 == 2 {
		goto ad
	}
	D = l0
	aq = l1
	c = l2
	aa = P
	fV = P
	ab = P
	fW = P
	R = P
	fX = P
	bK = P
	V = P
	S = P
	e = P
	d = P
	g = P
	h = P
	f = P
ae:
	kr = m.G1
	if kr == 2 {
		goto af
	}
	i = P
ag:
	ky = m.G1
	if ky == 0 {
		goto ah
	}
	a6 = fV
	a7 = fW
	J = fX
ai:
	kD = m.G1
	if kD == 0 {
		goto aj
	}
	bL = a6
	a8 = bK
ak:
	kE = m.G1
	if kE == 0 {
		goto al
	}
	ei = bL
	a9 = a7
am:
	kG = m.G1
	f4 = 0
	if base.B2i32(kG == f4)|base.B2i32(i == f4) != 0 {
		goto an
	}
	az = a8
ao:
	ld = m.G1
	if ld == 0 {
		goto ap
	}
	el = ei
	bM = a9
	em = az
aq:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(i == 1) != 0 {
		goto ar
	}
	en = el
as:
	lj = m.G1
	if lj == 0 {
		goto at
	}
	gi = em
au:
	aK = en
	aL = bM
	B = gi
d:
	lk = m.G1
	if lk == 0 {
		goto av
	}
	bN = aq
aw:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(i == 2) != 0 {
		goto ax
	}
	ac = bN
ay:
	lp = m.G1
	if lp == 0 {
		goto az
	}
	bO = aK
	ak = aL
aA:
	lq = m.G1
	if lq == 0 {
		goto aB
	}
	bP = bO
aC:
	lr = m.G1
	if lr == 0 {
		goto aD
	}
	eo = bP
aE:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(i == 3) != 0 {
		goto aF
	}
aG:
	aM = eo
h:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(i == 4) != 0 {
		goto aH
	}
aI:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(i == 5) != 0 {
		goto aJ
	}
aK:
	et = aM
aL:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(i == 6) != 0 {
		goto aM
	}
	bb = ak
aN:
	mG = m.G1
	if mG != 0 {
		goto aO
	}
	bQ = base.B2i32(0 <= bb)
aP:
	mH = m.G1
	if mH == 0 {
		goto aQ
	}
	af = aa
	ex = bQ
	C = ab
aR:
	m1 = m.G1
	if m1 == 0 {
		goto aS
	}
	ey = ac
	bS = ex
	bT = bb
	bU = V
aT:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(i == 7) != 0 {
		goto aU
	}
	eI = ey
aV:
	nP = m.G1
	if nP == 0 {
		aU = eI
		eM = bS
		G = bT
		H = bU
		goto v
	}
	b1 = eI
	g8 = bS
	b2 = bT
	g9 = bU
aW:
	nQ = m.G1
	if nQ == 0 {
		goto aX
	}
	hc = g8
	hd = g9
aY:
	eJ = b1
	he = hc
	eK = b2
	eL = hd
aZ:
	nS = m.G1
	if nS == 0 {
		goto a0
	}
	hg = he
a1:
	aU = eJ
	eM = hg
	G = eK
	H = eL
v:
	nT = m.G1
	if nT == 0 {
		goto a2
	}
	bc = D
	ad = af
	W = eM
	ag = R
	K = S
a3:
	nX = m.G1
	if bc != 0 {
		goto a4
	}
	hj = 1
a5:
	if hj != 0 {
		goto a6
	}
	hq = bc
	bd = aU
a7:
	n9 = m.G1
	if n9 != 0 {
		goto a8
	}
	b3 = H - G
a9:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(i == 10) != 0 {
		goto ba
	}
	aV = b3
bb:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(i == 11) != 0 {
		goto bc
	}
bd:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(i == 12) != 0 {
		goto be
	}
	U = bd
bf:
	oi = m.G1
	if oi == 0 {
		goto bg
	}
	eR = aV
bh:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(i == 13) != 0 {
		goto bi
	}
	am = eR
bj:
	oo = m.G1
	if oo == 0 {
		goto bk
	}
	hx = ag
bl:
	aE = am
	as = U
	aF = hx
b:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(i == 14) != 0 {
		goto bm
	}
	hI = aE
bn:
	X = hI
	bf = as
	bg = aF
e:
	o1 = m.G1
	if o1 == 0 {
		goto bo
	}
	b7 = bf
	b8 = ad
	b9 = W
	ca = bg
bp:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(i == 15) != 0 {
		goto bq
	}
br:
	o6 = m.G1
	if o6 == 0 {
		L = X
		ck = b7
		bk = b8
		aZ = b9
		E = G
		Y = ca
		F = H
		Q = K
		goto w
	}
	hL = X
	eX = b7
	cb = b8
	eY = b9
	eZ = G
	e0 = ca
	e1 = H
	e2 = K
bs:
	o7 = m.G1
	if o7 == 0 {
		goto bt
	}
	cc = hL
bu:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(i == 16) != 0 {
		goto bv
	}
	e9 = cc
bw:
	pS = m.G1
	if pS == 0 {
		goto bx
	}
by:
	L = e9
	ck = eX
	bk = cb
	aZ = eY
	E = eZ
	Y = e0
	F = e1
	Q = e2
w:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(i == 17) != 0 {
		goto bz
	}
	cr = ck
bA:
	qu = m.G1
	if qu == 0 {
		goto bB
	}
	cs = cr
	ct = bk
bC:
	qw = m.G1
	if cs != 0 {
		goto bD
	}
	h4 = 1
bE:
	if h4 != 0 {
		goto bF
	}
	cu = ct
bG:
	qA = m.G1
	if qA == 0 {
		goto bH
	}
	a0 = cs
	ao = cu
	fh = aZ
	av = B
bI:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(i == 19) != 0 {
		goto bJ
	}
	cv = fh
bK:
	qJ = m.G1
	if qJ == 0 {
		goto bL
	}
	cw = a0
	bm = cv
bM:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(i == 20) != 0 {
		goto bN
	}
	cx = cw
bO:
	qN = m.G1
	if qN == 0 {
		goto bP
	}
	cy = cx
	cz = bm
bQ:
	qQ = m.G1
	if cz != 0 {
		goto bR
	}
	id = 1
bS:
	if id != 0 {
		goto bT
	}
	cA = cy
bU:
	qU = m.G1
	if qU == 0 {
		goto bV
	}
	ii = cA
bW:
	bn = ii
	cB = ao
	cC = cz
	cD = av
bX:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(i == 22) != 0 {
		goto bY
	}
bZ:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(i == 23) != 0 {
		goto b0
	}
	it = bn
b1:
	rz = m.G1
	if rz == 0 {
		goto b2
	}
	Z = L
	ai = it
	cF = cB
	aw = cC
	fr = C
	ae = cD
b3:
	rC = m.G1
	if rC == 0 {
		goto b4
	}
	cG = cF
	fs = fr
	cH = Y
b5:
	rD = m.G1
	if rD == 0 {
		goto b6
	}
	cI = cG
	cJ = fs
b7:
	rE = m.G1
	if cJ != 0 {
		goto b8
	}
	iD = 1
b9:
	if iD != 0 {
		goto ca
	}
	cK = cI
cb:
	rI = m.G1
	if rI == 0 {
		goto cc
	}
	iH = cK
	iI = cJ
cd:
	aH = iH
	aj = iI
ce:
	rN = m.G1
	if rN != 0 {
		goto cf
	}
	cL = aH & 8192
cg:
	rO = m.G1
	if rO == 0 {
		goto ch
	}
	a1 = aH
	cO = cL
	cP = Q
	br = e
	bs = g
	cQ = h
ci:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(i == 25) != 0 {
		goto cj
	}
	bt = d
ck:
	sy = m.G1
	if sy == 0 {
		goto cl
	}
	bu = a1
	i4 = cO
	i5 = cP
	i6 = br
	i7 = bt
	i8 = bs
	i9 = cQ
cm:
	sE = m.G1
	if sE == 0 {
		goto cn
	}
	a2 = i4
	a3 = i5
	bv = i6
	bw = i7
	cZ = i8
	bx = i9
	by = f
co:
	sH = m.G1
	sI = m.G1
	if sI != 0 {
		goto cp
	}
	if a2 != 0 {
		jm = bu
		c2 = cZ
		goto cq
	}
	jc = 127
	jd = int32(uint32(bu)>>22) & jc
	c0 = jd
	je = base.B2i32(jd != jc)
cr:
	if je != 0 {
		goto cs
	}
	jf = 1
ct:
	if jf != 0 {
		goto cu
	}
	c1 = c0
cv:
	sM = m.G1
	if sM == 0 {
		goto cw
	}
	jk = c1
	jl = cZ
cx:
	jm = jk
	c2 = jl
cq:
	sQ = m.G1
	if sQ == 0 {
		goto cy
	}
	c3 = jm
	c4 = aj
cz:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(i == 27) != 0 {
		goto cA
	}
	fG = c3
cB:
	sU = m.G1
	if sU == 0 {
		goto cC
	}
cD:
	c5 = fG
	c6 = c4
	bz = a2
	c7 = a3
	bA = bv
	bB = bw
	bC = c2
	bD = bx
	bE = by
i:
	sV = m.G1
	if sV == 0 {
		goto cE
	}
	c9 = Z
	a4 = ai
	da = c5
	fK = c6
	fL = F
	fM = c7
cF:
	s1 = m.G1
	if s1 == 0 {
		goto cG
	}
	db = c9
	dc = da
cH:
	s3 = m.G1
	if dc != 0 {
		goto cI
	}
	jt = 1
cJ:
	if jt != 0 {
		goto cK
	}
	dd = db
cL:
	s7 = m.G1
	if s7 == 0 {
		goto cM
	}
	jy = dd
	jz = dc
cN:
	de = jy
	df = jz
j:
	tc = m.G1
	if tc == 0 {
		goto cO
	}
	jB = de
cP:
	jC = jB
	jD = a4
	fO = c
	jE = df
	jF = aw
	jG = fK
	jH = E
	jI = bz
	jJ = ae
	jK = fL
	jL = fM
	jM = bA
	jN = bB
	jO = bC
	jP = bD
	jQ = bE
cQ:
	tf = m.G1
	if tf == 0 {
		goto cR
	}
	bG = jC
	dg = jD
	dh = fO
	di = jE
	dj = jF
	dk = jG
	bH = jH
	dl = jI
	dm = jJ
	dn = jK
	do = jL
	dp = jM
	dq = jN
	dr = jO
	ds = jP
	dt = jQ
x:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(i == 29) != 0 {
		goto cS
	}
cT:
	ti = m.G1
	if ti == 0 {
		goto cU
	}
	fP = bG
	du = dg
	dv = dh
	dw = di
	dx = dj
	dy = dk
	dz = bH
	dA = dl
	dB = dm
	dC = dn
	dD = do
	dE = dp
	dF = dq
	dG = dr
	dH = ds
	dI = dt
y:
	tj = m.G1
	if tj == 0 {
		goto cV
	}
	dJ = fP
cW:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(i == 30) != 0 {
		goto cX
	}
cY:
	tn = m.G1
	if tn == 0 {
		goto cZ
	}
	dK = dJ
	dL = du
	bI = dv
	dM = dw
	dN = dx
	dO = dy
	dP = dz
	dQ = dA
	dR = dB
	dS = dC
	dT = dD
	dU = dE
	dV = dF
	dW = dG
	dX = dH
	dY = dI
z:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(i == 31) != 0 {
		goto c0
	}
c1:
	tq = m.G1
	if tq == 0 {
		goto c2
	}
	bJ = dK
	fQ = dL
	fR = bI
	a5 = dM
	dZ = dN
	d0 = dO
	d1 = dP
	d2 = dQ
	d3 = dR
	d4 = dS
	d5 = dT
	d6 = dU
	d7 = dV
	d8 = dW
	d9 = dX
	ea = dY
A:
	tr = m.G1
	if tr == 0 {
		goto c3
	}
	eb = fQ
	ec = fR
c4:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(i == 32) != 0 {
		goto c5
	}
	ee = bJ
c6:
	t2 = m.G1
	if t2 == 0 {
		goto c7
	}
c8:
	t5 = m.G1
	if base.B2i32(t5 == 0)|base.B2i32(i == 33) != 0 {
		goto c9
	}
da:
	t7 = m.G1
	if t7 == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 68
	j9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = *(*int32)(unsafe.Add(a, uint32(I)))
	kb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ke = *(*int32)(unsafe.Add(a, uint32(I)+20))
	kf = *(*int32)(unsafe.Add(a, uint32(I)+24))
	kg = *(*int32)(unsafe.Add(a, uint32(I)+28))
	kh = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ki = *(*int32)(unsafe.Add(a, uint32(I)+36))
	kj = *(*int32)(unsafe.Add(a, uint32(I)+40))
	kk = *(*int32)(unsafe.Add(a, uint32(I)+44))
	kl = *(*int32)(unsafe.Add(a, uint32(I)+48))
	km = *(*int32)(unsafe.Add(a, uint32(I)+52))
	kn = *(*int32)(unsafe.Add(a, uint32(I)+56))
	ko = *(*int32)(unsafe.Add(a, uint32(I)+60))
	kp = *(*int32)(unsafe.Add(a, uint32(I)+64))
	kq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	D = ka
	aq = kq
	c = kb
	aa = kc
	fV = kd
	ab = ke
	fW = kf
	R = kg
	fX = kh
	bK = ki
	V = kj
	S = kk
	e = kl
	d = kn
	g = km
	h = ko
	f = kp
	goto ae
a:
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = A
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc + 4
	ud = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = z
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug + 68
	m.StepsLeft = b
	return 0
af:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	i = kx
	goto ag
ah:
	kz = m.G0
	fY = kz - 32
	m.G0 = fY
	kA = m.G0
	fZ = 16
	ef = kA - fZ
	m.G0 = ef
	f0 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = f0
	kB = *(*int32)(unsafe.Add(a, uint32(f0+8)))
	m.StepsLeft = b - 1
	kC = Fn8479(m, kB)
	a = m.M
	b = m.StepsLeft
	m.G0 = ef + fZ
	if kC != 0 {
		goto dc
	}
	eg = 2
dd:
	a6 = base.B2i32(D < eg)
	a7 = eg
	J = fY
	goto ai
dc:
	eg = 1
	goto dd
aj:
	if a6 != 0 {
		bG = D
		dg = aq
		dh = c
		di = aa
		dj = a6
		dk = ab
		bH = a7
		dl = R
		dm = bK
		dn = V
		do = S
		dp = e
		dq = d
		dr = g
		ds = h
		dt = f
		goto x
	}
	if 3 <= uint32(D) {
		bG = D
		dg = aq
		dh = c
		di = aa
		dj = a6
		dk = ab
		bH = a7
		dl = R
		dm = bK
		dn = V
		do = S
		dp = e
		dq = d
		dr = g
		ds = h
		dt = f
		goto x
	}
	bL = base.B2i32(D == 1)
	a8 = 2
	goto ak
al:
	if bL != 0 {
		aK = bL
		aL = a7
		B = a8
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = ay
	kF = base.B2i32(ay == 0)
	if ay == 0 {
		eh = kF
		goto B
	}
	f1 = ay & 3
	if f1 != 0 {
		eh = f1
		goto B
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	f3 = base.B2i32(f2&31 == 5)
	if f2&31 == 5 {
		aK = f3
		aL = ay
		B = a8
		goto d
	}
	eh = f3
B:
	ei = eh
	a9 = ay
	goto am
an:
	f5 = 0
	kH = m.G1
	if kH == 2 {
		goto de
	}
	ar = a9
df:
	kO = m.G1
	if kO == 2 {
		goto dg
	}
	f6 = f5
dh:
	kV = m.G1
	if kV != 0 {
		goto di
	}
	f7 = base.B2i32(ar == 0)
dj:
	kW = m.G1
	if kW == 0 {
		goto dk
	}
dl:
	kY = m.G1
	f8 = 0
	if base.B2i32(kY == f8)|base.B2i32(f6 == f8) != 0 {
		goto dm
	}
	f9 = ar
dn:
	ga = f9
do:
	k1 = m.G1
	if k1 == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	lc = m.G1
	if lc == 1 {
		j = D
		k = aq
		l = c
		n = aa
		o = ei
		p = ab
		q = a9
		r = R
		s = a8
		t = V
		u = S
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 0
		goto a
	}
	az = gc
	goto ao
de:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	ar = kN
	goto df
dq:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = 0
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	gb = 4
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + gb
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = ar
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + gb
	gc = 0
	goto C
dg:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	f6 = kU
	goto dh
di:
	f7 = f5
	goto dj
dk:
	if f7 != 0 {
		goto D
	}
	if ar&3 != 0 {
		goto D
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if kX&31 == 8 {
		ga = ar
		goto do
	}
D:
	goto dl
dm:
	m.StepsLeft = b - 1
	kZ = Fn5987(m, ar, 8, 16856581, 3409)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		goto dq
	}
	f9 = kZ
	goto dn
dp:
	gc = ga
	goto C
ap:
	le = base.B2i32(az != 2)
	if az != 2 {
		aK = le
		aL = a9
		B = az
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+28))
	lf = base.B2i32(aJ == 0)
	if aJ == 0 {
		ej = lf
		ek = az
		goto E
	}
	gd = aJ & 3
	if gd != 0 {
		ej = gd
		ek = az
		goto E
	}
	ge = 2
	gf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gg = base.B2i32(gf&31 == 5)
	if gf&31 == 5 {
		aK = gg
		aL = aJ
		B = ge
		goto d
	}
	ej = gg
	ek = ge
E:
	el = ej
	bM = aJ
	em = ek
	goto aq
ar:
	m.StepsLeft = b - 1
	lh = Fn5985(m, bM, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	gh = 1
	li = m.G1
	if li == gh {
		j = D
		k = aq
		l = c
		n = aa
		o = el
		p = ab
		q = bM
		r = R
		s = em
		t = V
		u = S
		v = e
		w = d
		x = g
		y = h
		z = f
		A = gh
		goto a
	}
	en = lh
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = en
	gi = 2
	goto au
av:
	ll = *(*int32)(unsafe.Add(a, uint32(aq)))
	bN = ll
	goto aw
ax:
	m.StepsLeft = b - 1
	ln = Fn7727(m, bN)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		j = D
		k = bN
		l = c
		n = aa
		o = aK
		p = ab
		q = aL
		r = R
		s = B
		t = V
		u = S
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 2
		goto a
	}
	ac = ln
	goto ay
az:
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = base.B2i32(gj&542720 == 0)
	ak = gj
	goto aA
aB:
	if bO != 0 {
		et = bO
		goto aL
	}
	bP = base.B2i32(c == 0)
	goto aC
aD:
	if bP != 0 {
		aM = bP
		goto h
	}
	gk = c & 3
	if gk != 0 {
		aM = gk
		goto h
	}
	ls = base.B2i32(ak&16415 != 16389)
	if ak&16415 != 16389 {
		aM = ls
		goto h
	}
	gl = ak & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = gl
	eo = gl
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3999(m, c)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		j = D
		k = ac
		l = c
		n = aa
		o = eo
		p = ab
		q = ak
		r = R
		s = B
		t = V
		u = S
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 3
		goto a
	}
	goto aG
aH:
	lw = m.G1
	if lw == 2 {
		goto dr
	}
	ba = c
ds:
	lD = m.G1
	if lD == 2 {
		goto dt
	}
	gm = 0
du:
	lK = m.G1
	if lK == 0 {
		goto dv
	}
	ep = ba
dw:
	lN = m.G1
	gn = 0
	if base.B2i32(lN == gn)|base.B2i32(gm == gn) != 0 {
		goto dx
	}
dy:
	lP = m.G1
	if lP == 0 {
		goto dz
	}
f:
	l3 = m.G1
	if l3 == 1 {
		j = D
		k = ac
		l = c
		n = aa
		o = aM
		p = ab
		q = ak
		r = R
		s = B
		t = V
		u = S
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 4
		goto a
	}
	goto aI
dr:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	ba = lC
	goto ds
dA:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = gp
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	gq = 4
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + gq
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = ep
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + gq
	goto f
dt:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	gm = lJ
	goto du
dv:
	if ba == 0 {
		goto f
	}
	if ba&3 != 0 {
		goto f
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+2)))
	if lL&8 == 0 {
		goto f
	}
	lM = *(*int32)(unsafe.Add(a, _consts[32]))
	ep = lM
	goto dw
dx:
	gp = 0
	m.StepsLeft = b - 1
	Fn3887(m, ep, 16899486, gp)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto dA
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	gr = 0
	l5 = m.G1
	if l5 == 2 {
		goto dB
	}
	aA = c
dC:
	mc = m.G1
	if mc == 2 {
		goto dD
	}
	eq = gr
dE:
	mj = m.G1
	if mj != 0 {
		goto dF
	}
	er = base.B2i32(aA == 0)
dG:
	mk = m.G1
	ml = m.G1
	if ml != 0 {
		goto dH
	}
	if er != 0 {
		goto k
	}
	if aA&3 != 0 {
		goto k
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aA)))
	if gs&2048 != 0 {
		goto k
	}
	gt = base.B2i32(gs&16415 != 16389)
dI:
	if gt != 0 {
		goto dJ
	}
	gu = 1
dK:
	es = 0
	mm = m.G1
	if base.B2i32(mm == es)|base.B2i32(eq == es) != 0 {
		goto dL
	}
	gv = es
dM:
	if gv != 0 {
		goto dN
	}
dO:
	mo = m.G1
	if mo == 0 {
		goto F
	}
k:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(eq == 1) != 0 {
		goto dP
	}
dQ:
	mr = m.G1
	if mr == 0 {
		goto dR
	}
F:
	mC = m.G1
	if mC == 1 {
		j = D
		k = ac
		l = c
		n = aa
		o = aM
		p = ab
		q = ak
		r = R
		s = B
		t = V
		u = S
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 5
		goto a
	}
	goto aK
dB:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 4
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	aA = mb
	goto dC
G:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = gx
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	gy = 4
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + gy
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = aA
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + gy
	goto F
dD:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 4
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	eq = mi
	goto dE
dF:
	er = gr
	goto dG
dH:
	gt = er
	goto dI
dJ:
	gu = mk
	goto dK
dL:
	gv = gu
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn7454(m, aA)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		gx = 0
		goto G
	}
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn3997(m, aA)
	a = m.M
	b = m.StepsLeft
	gw = 1
	mq = m.G1
	if mq == gw {
		gx = gw
		goto G
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	gz = 0
	gA = 1
	m.StepsLeft = b - 1
	mE = Fn7729(m, ac, c, gz, gA, gz)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == gA {
		j = D
		k = ac
		l = c
		n = aa
		o = et
		p = ab
		q = ak
		r = R
		s = B
		t = V
		u = S
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 6
		goto a
	}
	bb = mE
	goto aN
aO:
	bQ = et
	goto aP
aQ:
	if bQ == 0 {
		goto dS
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)))
	mJ = m.G0
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(mJ-16)+12)) = aN
	mK = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	aB = mK
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if mL != 0 {
		goto dU
	}
dV:
	mN = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	if mO&2147418113 == 1717960705 {
		goto dW
	}
	gB = aB + 28
	mP = *(*int32)(unsafe.Add(a, uint32(aN)))
	mQ = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if uint32(gB) < uint32(mP+mQ<<2) {
		aB = gB
		goto dT
	}
l:
	gF = aN + 68
dX:
	gG = 2
	ew = *(*int32)(unsafe.Add(a, uint32(gF)))
	if ew == 0 {
		bR = gG
		goto H
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(ew)))
	if mZ&126976 != 8192 {
		bR = gG
		goto H
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	bR = m0
H:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = bR
	af = bR
	ex = base.B2i32(ac == 0)
	C = mI
	goto aR
dS:
	jC = D
	jD = ac
	fO = 2
	jE = aa
	jF = bQ
	jG = ab
	jH = bb
	jI = R
	jJ = B
	jK = V
	jL = S
	jM = e
	jN = d
	jO = g
	jP = h
	jQ = f
	goto cQ
I:
	gF = aO - 8
	goto dX
m:
	mV = *(*int32)(unsafe.Add(a, uint32(aN - -64)))
	if mV == aO {
		goto l
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aO)))
	gE = 5
	if mW&gE != gE {
		goto I
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+1)))
	if mY&1 == 0 {
		goto I
	}
	goto l
dW:
	mU = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	gD = *(*int32)(unsafe.Add(a, uint32(mU+4)))
	if gD == 0 {
		goto l
	}
	aO = gD
	goto m
dY:
	eu = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if mR&2 != 0 {
		aO = eu
		goto m
	}
	gC = eu
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mS = *(*int32)(unsafe.Add(a, uint32(gC-4)))
	ev = mS & -4
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if mT&2 == 0 {
		gC = ev
		goto dZ
	}
	aO = ev
	goto m
dU:
	mM = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	if mM != 0 {
		goto dY
	}
	goto dV
aS:
	if ex != 0 {
		goto J
	}
	if ac&3 != 0 {
		goto J
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ac)))
	m2 = base.B2i32(gH&31 == 5)
	if gH&31 == 5 {
		b1 = ac
		g8 = m2
		b2 = bb
		g9 = V
		goto aW
	}
J:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if m3&32 != 0 {
		goto d0
	}
	gI = af + 36
	m6 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	gJ = gI
	gK = gI + m6<<2
d1:
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gN = 2
	gO = base.B2i32(D != 1)
	if D != 1 {
		eJ = gN
		he = gO
		eK = gM
		eL = gL
		goto aZ
	}
	ey = gN
	bS = gO
	bT = gM
	bU = gL
	goto aT
d0:
	m4 = *(*int32)(unsafe.Add(a, uint32(af+44)))
	m5 = *(*int32)(unsafe.Add(a, uint32(af+48)))
	gJ = m4
	gK = m5
	goto d1
aU:
	bV = 0
	m8 = m.G1
	if m8 == 2 {
		goto d2
	}
	al = bV
	O = af
	gP = bV
	gQ = bV
d3:
	nh = m.G1
	if nh == 2 {
		goto d4
	}
	ez = bV
d5:
	no = m.G1
	if no == 0 {
		goto d6
	}
	aP = gP
	aC = gQ
d7:
	np = m.G1
	if np == 0 {
		goto d8
	}
	bX = al
	bY = O
	eG = aP
	bZ = aC
d9:
	nw = m.G1
	gV = 0
	if base.B2i32(nw == gV)|base.B2i32(ez == gV) != 0 {
		goto ea
	}
	gW = eG
eb:
	aR = bX
	aS = bY
	aD = gW
	aT = bZ
c:
	nz = m.G1
	if nz == 0 {
		goto ec
	}
	gX = aR
	gY = aS
	gZ = aD
	g0 = aT
ed:
	nA = m.G1
	if nA == 0 {
		goto ee
	}
	eH = gX
ef:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(ez == 1) != 0 {
		goto eg
	}
eh:
	nE = m.G1
	if nE == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	nO = m.G1
	if nO == 1 {
		j = D
		k = ey
		l = c
		n = af
		o = bS
		p = C
		q = bT
		r = R
		s = B
		t = bU
		u = S
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 7
		goto a
	}
	eI = g7
	goto aV
d2:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 16
	nc = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(bW)))
	ne = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	al = nd
	O = ng
	gP = ne
	gQ = nf
	goto d3
L:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = g6
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = g2
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = g3
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = g4
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = g5
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 16
	g7 = 0
	goto K
d4:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	ez = nn
	goto d5
d6:
	gR = 2
	aP = gR
	aC = base.B2i32(O == gR)
	goto d7
d8:
	if aC != 0 {
		aR = al
		aS = O
		aD = aP
		aT = aC
		goto c
	}
	nq = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if nq == 0 {
		gX = al
		gY = O
		gZ = aP
		g0 = aC
		goto ed
	}
	eA = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if eA <= al {
		aR = al
		aS = O
		aD = aP
		aT = aC
		goto c
	}
	if al < 0 {
		goto ej
	}
	aQ = al
ek:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if nr&32 == 0 {
		goto el
	}
	gU = 2
	ns = *(*int32)(unsafe.Add(a, uint32(O+44)))
	eD = *(*int32)(unsafe.Add(a, uint32(ns+aQ<<(uint(gU)%32))))
	if eD == -1 {
		aR = aQ
		aS = O
		aD = gU
		aT = eD
		goto c
	}
	nt = *(*int32)(unsafe.Add(a, uint32(O+48)))
	eE = eD
	eF = nt
em:
	nu = *(*int32)(unsafe.Add(a, uint32(O+12)))
	nv = *(*int32)(unsafe.Add(a, uint32(eF+aQ<<2)))
	bX = nv - eE
	bY = nu
	eG = eF
	bZ = eE
	goto d9
ej:
	eB = al + eA
	if eB <= 0 {
		aR = eB
		aS = O
		aD = aP
		aT = aC
		goto c
	}
	aQ = eB
	goto ek
el:
	gS = 2
	gT = O + 36
	eC = *(*int32)(unsafe.Add(a, uint32(gT+aQ<<(uint(gS)%32))))
	if eC == -1 {
		aR = aQ
		aS = O
		aD = gS
		aT = eC
		goto c
	}
	eE = eC
	eF = gT + eA<<2
	goto em
ea:
	m.StepsLeft = b - 1
	nx = Fn7511(m, bY, bZ, bX)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		g2 = bX
		g3 = bY
		g4 = eG
		g5 = bZ
		g6 = 0
		goto L
	}
	gW = nx
	goto eb
ec:
	g7 = aD
	goto K
ee:
	nB = *(*int32)(unsafe.Add(a, _consts[7]))
	eH = nB
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn3887(m, eH, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	g1 = 1
	nD = m.G1
	if nD == g1 {
		g2 = eH
		g3 = gY
		g4 = gZ
		g5 = g0
		g6 = g1
		goto L
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	nR = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	ha = b2 + nR
	hb = base.B2i32(D == 1)
	if D == 1 {
		aU = b1
		eM = hb
		G = b2
		H = ha
		goto v
	}
	hc = hb
	hd = ha
	goto aY
a0:
	hf = base.B2i32(B == 2)
	if B == 2 {
		hL = D
		eX = eJ
		cb = af
		eY = hf
		eZ = eK
		e0 = R
		e1 = eL
		e2 = S
		goto bs
	}
	hg = hf
	goto a1
a2:
	eN = c + 16
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if nU&32 != 0 {
		goto en
	}
	hh = eN
eo:
	hi = c + 12
	nW = *(*int32)(unsafe.Add(a, uint32(hi)))
	bc = base.B2i32(D != 1)
	ad = eN
	W = hh
	ag = hi
	K = nW
	goto a3
en:
	nV = *(*int32)(unsafe.Add(a, uint32(eN)))
	hh = nV
	goto eo
a4:
	hj = nX
	goto a5
a6:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(i == 8) != 0 {
		goto ep
	}
	T = aU
eq:
	n1 = m.G1
	if n1 == 0 {
		goto er
	}
	eP = bc
es:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(i == 9) != 0 {
		goto et
	}
	ah = eP
eu:
	n7 = m.G1
	if n7 == 0 {
		goto ev
	}
	hq = ah
	bd = T
	goto a7
ep:
	m.StepsLeft = b - 1
	nZ = Fn8668(m, aU)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		j = bc
		k = aU
		l = c
		n = ad
		o = W
		p = C
		q = G
		r = ag
		s = B
		t = H
		u = K
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 8
		goto a
	}
	T = nZ
	goto eq
er:
	n2 = base.B2i32(T == 0)
	if T == 0 {
		eO = n2
		goto n
	}
	hk = T & 3
	if hk != 0 {
		eO = hk
		goto n
	}
	hl = *(*int32)(unsafe.Add(a, uint32(T)))
	n3 = base.B2i32(hl&31 != 5)
	if hl&31 != 5 {
		eO = n3
		goto n
	}
	X = T
	bf = T
	bg = ag
	goto e
n:
	eP = eO
	goto es
et:
	hm = 0
	m.StepsLeft = b - 1
	n5 = Fn8516(m, T, 3473, hm, hm)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		j = eP
		k = T
		l = c
		n = ad
		o = W
		p = C
		q = G
		r = ag
		s = B
		t = H
		u = K
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 9
		goto a
	}
	ah = n5
	goto eu
ev:
	n8 = base.B2i32(ah == 0)
	if ah == 0 {
		aE = ah
		as = T
		aF = n8
		goto b
	}
	hn = ah & 3
	if hn != 0 {
		aE = ah
		as = T
		aF = hn
		goto b
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ah)))
	hp = base.B2i32(ho&31 != 5)
	if ho&31 != 5 {
		aE = ah
		as = T
		aF = hp
		goto b
	}
	X = ah
	bf = T
	bg = hp
	goto e
a8:
	b3 = hq
	goto a9
ba:
	m.StepsLeft = b - 1
	ob = Fn7512(m, c, G, b3)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		j = b3
		k = bd
		l = c
		n = ad
		o = W
		p = C
		q = G
		r = ag
		s = B
		t = H
		u = K
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 10
		goto a
	}
	aV = ob
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn7498(m, aV, c)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		j = aV
		k = bd
		l = c
		n = ad
		o = W
		p = C
		q = G
		r = ag
		s = B
		t = H
		u = K
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 11
		goto a
	}
	goto bd
be:
	m.StepsLeft = b - 1
	og = Fn4652(m, B, aV)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		j = aV
		k = bd
		l = c
		n = ad
		o = W
		p = C
		q = G
		r = ag
		s = B
		t = H
		u = K
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 12
		goto a
	}
	U = og
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = U
	oj = base.B2i32(U == 0)
	if U == 0 {
		eQ = oj
		goto o
	}
	hr = U & 3
	if hr != 0 {
		eQ = hr
		goto o
	}
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	ok = base.B2i32(hs&31 != 5)
	if hs&31 != 5 {
		eQ = ok
		goto o
	}
	X = U
	bf = U
	bg = ag
	goto e
o:
	eR = eQ
	goto bh
bi:
	ht = 0
	m.StepsLeft = b - 1
	om = Fn8516(m, U, 3473, ht, ht)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		j = eR
		k = U
		l = c
		n = ad
		o = W
		p = C
		q = G
		r = ag
		s = B
		t = H
		u = K
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 13
		goto a
	}
	am = om
	goto bj
bk:
	op = base.B2i32(am == 0)
	if am == 0 {
		aE = am
		as = U
		aF = op
		goto b
	}
	hu = am & 3
	if hu != 0 {
		aE = am
		as = U
		aF = hu
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(am)))
	hw = base.B2i32(hv&31 == 5)
	if hv&31 == 5 {
		X = am
		bf = U
		bg = hw
		goto e
	}
	hx = hw
	goto bl
bm:
	eS = 0
	or = m.G1
	if or == 2 {
		goto ew
	}
	an = as
	hy = eS
	hz = eS
ex:
	oz = m.G1
	if oz == 2 {
		goto ey
	}
	eU = eS
ez:
	oG = m.G1
	if oG == 0 {
		goto eA
	}
	b4 = hy
	aW = hz
eB:
	oJ = m.G1
	hC = 0
	if base.B2i32(oJ == hC)|base.B2i32(eU == hC) != 0 {
		goto eC
	}
	eV = b4
eD:
	oM = m.G1
	if oM == 0 {
		goto eE
	}
eF:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(eU == 1) != 0 {
		goto eG
	}
	hE = an
eH:
	oQ = m.G1
	if oQ == 0 {
		goto eI
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	o0 = m.G1
	if o0 == 1 {
		j = aE
		k = as
		l = c
		n = ad
		o = W
		p = C
		q = G
		r = aF
		s = B
		t = H
		u = K
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 14
		goto a
	}
	hI = hH
	goto bn
ew:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 12
	ov = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(eT)))
	ox = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	an = ow
	hy = oy
	hz = ox
	goto ex
N:
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = hG
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 4
	oW = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = an
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(eW)+8)) = aW
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + 12
	hH = 0
	goto M
ey:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	eU = oF
	goto ez
eA:
	oH = m.G0
	hA = oH - 16
	m.G0 = hA
	if an == 0 {
		goto O
	}
	if an&3 != 0 {
		goto O
	}
	be = an + 4
g:
	oI = *(*int32)(unsafe.Add(a, uint32(be)))
	b4 = oI
	aW = hA
	goto eB
O:
	switch an {
	case 0:
		be = 18728596
		goto g
	default:
	case 2:
		goto eJ
	case 6:
		goto eK
	}
	if an&1 != 0 {
		goto eL
	}
	hB = 18730076
eM:
	be = hB
	goto g
eK:
	be = 18728592
	goto g
eJ:
	be = 18728588
	goto g
eL:
	hB = 18728524
	goto eM
eC:
	m.StepsLeft = b - 1
	oK = Fn8329(m, b4)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		hF = b4
		hG = 0
		goto N
	}
	eV = oK
	goto eD
eE:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aW))) = eV
	goto eF
eG:
	m.StepsLeft = b - 1
	oO = Fn7339(m, 16938196, aW)
	a = m.M
	b = m.StepsLeft
	hD = 1
	oP = m.G1
	if oP == hD {
		hF = eV
		hG = hD
		goto N
	}
	hE = oO
	goto eH
eI:
	m.G0 = aW + 16
	hH = hE
	goto M
bo:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = X
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	hJ = 0
	aG = base.B2i32(at&8192 == hJ)
	if aG == hJ {
		goto eN
	}
	bh = ad
eO:
	if bh != W {
		fP = X
		du = at
		dv = c
		dw = bh
		dx = W
		dy = C
		dz = G
		dA = aG
		dB = B
		dC = H
		dD = K
		dE = e
		dF = d
		dG = g
		dH = h
		dI = f
		goto y
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if K != o3 {
		fP = X
		du = at
		dv = c
		dw = bh
		dx = W
		dy = C
		dz = G
		dA = aG
		dB = B
		dC = H
		dD = K
		dE = e
		dF = d
		dG = g
		dH = h
		dI = f
		goto y
	}
	if c == 0 {
		dK = X
		dL = at
		bI = c
		dM = bh
		dN = W
		dO = C
		dP = G
		dQ = aG
		dR = B
		dS = H
		dT = K
		dU = e
		dV = d
		dW = g
		dX = h
		dY = f
		goto z
	}
	b5 = at & 2048
	b6 = b5 | c&3
	if b6 != 0 {
		dK = X
		dL = at
		bI = c
		dM = b5
		dN = b6
		dO = C
		dP = G
		dQ = aG
		dR = B
		dS = H
		dT = K
		dU = e
		dV = d
		dW = g
		dX = h
		dY = f
		goto z
	}
	hK = base.B2i32(at&16415 != 16389)
	if at&16415 != 16389 {
		L = X
		ck = hK
		bk = b5
		aZ = b6
		E = G
		Y = aG
		F = H
		Q = K
		goto w
	}
	b7 = hK
	b8 = b5
	b9 = b6
	ca = aG
	goto bp
eN:
	o2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	bh = o2
	goto eO
bq:
	m.StepsLeft = b - 1
	Fn7454(m, c)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		j = X
		k = b7
		l = c
		n = b8
		o = b9
		p = C
		q = G
		r = ca
		s = B
		t = H
		u = K
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 15
		goto a
	}
	goto br
bt:
	o8 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	cc = o8
	goto bu
bv:
	cd = 0
	pa = m.G1
	if pa == 2 {
		goto eP
	}
	bi = cc
	ce = c
	au = cb
	hM = cd
	hN = cd
	hO = cd
eQ:
	pl = m.G1
	if pl == 2 {
		goto eR
	}
	e3 = cd
eS:
	ps = m.G1
	if ps == 0 {
		goto eT
	}
	cf = hM
	bj = hN
	cg = hO
eU:
	pw = m.G1
	if pw == 0 {
		goto eV
	}
	ch = au
	ci = cf
eW:
	pz = m.G1
	hP = 0
	if base.B2i32(pz == hP)|base.B2i32(e3 == hP) != 0 {
		goto eX
	}
	e4 = bi
eY:
	pC = m.G1
	if pC == 0 {
		goto eZ
	}
	cj = e4
	e5 = ch
	hQ = ci
e0:
	pD = m.G1
	if pD == 0 {
		goto e1
	}
	e6 = e5
	e7 = hQ
e2:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(e3 == 1) != 0 {
		goto e3
	}
	hT = cj
e4:
	pH = m.G1
	if pH == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	pR = m.G1
	if pR == 1 {
		j = cc
		k = eX
		l = c
		n = cb
		o = eY
		p = C
		q = eZ
		r = e0
		s = B
		t = e1
		u = e2
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 16
		goto a
	}
	e9 = e8
	goto bw
eP:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 24
	pe = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(pe)))
	pf = *(*int32)(unsafe.Add(a, uint32(aX)))
	pg = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ph = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	pj = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	pk = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bi = pf
	ce = pk
	au = pg
	hM = ph
	hN = pi
	hO = pj
	goto eQ
P:
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = hX
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 4
	pN = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = hU
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = hV
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = hW
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = cg
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + 24
	e8 = 0
	goto p
eR:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 4
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	e3 = pr
	goto eS
eT:
	pt = *(*int32)(unsafe.Add(a, uint32(au+28)))
	pu = *(*int32)(unsafe.Add(a, uint32(au+16)))
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	cf = base.B2i32(pv&32 == 0)
	bj = pt
	cg = pu
	goto eU
eV:
	if cf != 0 {
		cj = bi
		e5 = au
		hQ = cf
		goto e0
	}
	px = *(*int32)(unsafe.Add(a, uint32(au+44)))
	py = *(*int32)(unsafe.Add(a, uint32(au+48)))
	ch = py
	ci = px
	goto eW
eX:
	m.StepsLeft = b - 1
	pA = Fn6877(m, bi, ce, cg, bj, ci, ch)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		hU = bi
		hV = ch
		hW = ci
		hX = 0
		goto P
	}
	e4 = pA
	goto eY
eZ:
	e8 = e4
	goto p
e1:
	hR = e5 + 36
	e6 = hR
	e7 = hR + bj<<2
	goto e2
e3:
	m.StepsLeft = b - 1
	pF = Fn6877(m, cj, ce, cg, bj, e6, e7)
	a = m.M
	b = m.StepsLeft
	hS = 1
	pG = m.G1
	if pG == hS {
		hU = cj
		hV = e6
		hW = e7
		hX = hS
		goto P
	}
	hT = pF
	goto e4
e5:
	e8 = hT
	goto p
bx:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = e9
	goto by
bz:
	fa = 0
	pU = m.G1
	if pU == 2 {
		goto e6
	}
	bl = c
	cm = L
	fb = fa
	cn = fa
e7:
	p3 = m.G1
	if p3 == 2 {
		goto e8
	}
	co = fa
e9:
	qa = m.G1
	hY = 0
	if base.B2i32(qa == hY)|base.B2i32(co == hY) != 0 {
		goto fa
	}
	cp = fb
fb:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(co == 1) != 0 {
		goto fc
	}
	fc = cn
fd:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(co == 2) != 0 {
		goto fe
	}
	h0 = bl
ff:
	qj = m.G1
	if qj == 0 {
		goto fg
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	qt = m.G1
	if qt == 1 {
		j = L
		k = ck
		l = c
		n = bk
		o = aZ
		p = C
		q = E
		r = Y
		s = B
		t = F
		u = Q
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 17
		goto a
	}
	cr = h1
	goto bA
e6:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 16
	pY = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(pY)))
	pZ = *(*int32)(unsafe.Add(a, uint32(cl)))
	p0 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	p1 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	p2 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	bl = pZ
	cm = p2
	fb = p0
	cn = p1
	goto e7
q:
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = ff
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 4
	qp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = bl
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = fe
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 16
	h1 = 0
	goto Q
e8:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 4
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	co = p9
	goto e9
fa:
	m.StepsLeft = b - 1
	qb = Fn3462(m, bl)
	a = m.M
	b = m.StepsLeft
	qc = m.G1
	if qc == 1 {
		fd = fb
		fe = cn
		ff = 0
		goto q
	}
	cp = qb
	goto fb
fc:
	m.StepsLeft = b - 1
	qe = Fn3462(m, cm)
	a = m.M
	b = m.StepsLeft
	hZ = 1
	qf = m.G1
	if qf == hZ {
		fd = cp
		fe = cn
		ff = hZ
		goto q
	}
	fc = qe
	goto fd
fe:
	m.StepsLeft = b - 1
	qh = Fn3495(m, bl, cm, cp, fc)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == 1 {
		fd = cp
		fe = fc
		ff = 2
		goto q
	}
	h0 = qh
	goto ff
fg:
	h1 = h0
	goto Q
bB:
	if cr != 0 {
		bn = cr
		cB = bk
		cC = aZ
		cD = B
		goto bX
	}
	qv = *(*int32)(unsafe.Add(a, uint32(c)))
	h2 = 127
	h3 = int32(uint32(qv)>>22) & h2
	cs = base.B2i32(h3 != h2)
	ct = h3
	goto bC
bD:
	h4 = qw
	goto bE
bF:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(i == 18) != 0 {
		goto fh
	}
	h5 = ct
fi:
	cu = h5
	goto bG
fh:
	m.StepsLeft = b - 1
	qy = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		j = L
		k = cs
		l = c
		n = ct
		o = aZ
		p = C
		q = E
		r = Y
		s = B
		t = F
		u = Q
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 18
		goto a
	}
	h5 = qy
	goto fi
bH:
	h6 = c + 16
	h7 = 0
	if cu < h7 {
		fg = h7
		goto R
	}
	h8 = cu & 16777215
	qB = *(*int32)(unsafe.Add(a, _consts[69]))
	if qB <= h8 {
		fg = 0
		goto R
	}
	qC = *(*int32)(unsafe.Add(a, uint32(h8<<4)+uint32(_consts[70])))
	fg = qC
R:
	h9 = c + 12
	qD = *(*int32)(unsafe.Add(a, uint32(h9)))
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if qE&32 != 0 {
		goto fj
	}
	ia = h6
fk:
	a0 = ia
	ao = fg
	fh = h9
	av = qD
	goto bI
fj:
	qF = *(*int32)(unsafe.Add(a, uint32(h6)))
	ia = qF
	goto fk
bJ:
	m.StepsLeft = b - 1
	qH = Fn7430(m, a0, E, ao)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		j = L
		k = a0
		l = c
		n = ao
		o = fh
		p = C
		q = E
		r = Y
		s = av
		t = F
		u = Q
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 19
		goto a
	}
	cv = qH
	goto bK
bL:
	if cv != 1048576 {
		bJ = L
		fQ = a0
		fR = c
		a5 = ao
		dZ = cv
		d0 = C
		d1 = E
		d2 = Y
		d3 = av
		d4 = F
		d5 = Q
		d6 = e
		d7 = d
		d8 = g
		d9 = h
		ea = f
		goto A
	}
	cw = av - F
	bm = a0 + F
	goto bM
bN:
	m.StepsLeft = b - 1
	qL = Fn7430(m, bm, cw, ao)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		j = L
		k = cw
		l = c
		n = ao
		o = bm
		p = C
		q = E
		r = Y
		s = av
		t = F
		u = Q
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 20
		goto a
	}
	cx = qL
	goto bO
bP:
	qO = base.B2i32(cx != 1048576)
	if cx != 1048576 {
		bJ = L
		fQ = qO
		fR = c
		a5 = ao
		dZ = bm
		d0 = C
		d1 = E
		d2 = Y
		d3 = av
		d4 = F
		d5 = Q
		d6 = e
		d7 = d
		d8 = g
		d9 = h
		ea = f
		goto A
	}
	qP = *(*int32)(unsafe.Add(a, uint32(L)))
	ib = 127
	ic = int32(uint32(qP)>>22) & ib
	cy = ic
	cz = base.B2i32(ic != ib)
	goto bQ
bR:
	id = qQ
	goto bS
bT:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(i == 21) != 0 {
		goto fl
	}
	ie = cy
fm:
	cA = ie
	goto bU
fl:
	m.StepsLeft = b - 1
	qS = Fn3462(m, L)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		j = L
		k = cy
		l = c
		n = ao
		o = cz
		p = C
		q = E
		r = Y
		s = av
		t = F
		u = Q
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 21
		goto a
	}
	ie = qS
	goto fm
bV:
	ig = 0
	if cA < ig {
		fi = ig
		goto S
	}
	ih = cA & 16777215
	qV = *(*int32)(unsafe.Add(a, _consts[69]))
	if qV <= ih {
		fi = 0
		goto S
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ih<<4)+uint32(_consts[70])))
	fi = qW
S:
	ii = fi
	goto bW
bY:
	m.StepsLeft = b - 1
	Fn7454(m, c)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		j = L
		k = bn
		l = c
		n = cB
		o = cC
		p = C
		q = E
		r = Y
		s = cD
		t = F
		u = Q
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 22
		goto a
	}
	goto bZ
b0:
	q0 = m.G1
	if q0 == 2 {
		goto fn
	}
	bo = c
	bp = bn
fo:
	q7 = m.G1
	if q7 == 2 {
		goto fp
	}
	fj = 0
fq:
	re = m.G1
	if bp != 0 {
		goto fr
	}
	ik = 1
fs:
	if ik != 0 {
		goto ft
	}
	cE = bo
fu:
	rj = m.G1
	if rj == 0 {
		goto fv
	}
	fl = bp
fw:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(fj == 1) != 0 {
		goto fx
	}
	io = cE
fy:
	ro = m.G1
	if ro == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ry = m.G1
	if ry == 1 {
		j = L
		k = bn
		l = c
		n = cB
		o = cC
		p = C
		q = E
		r = Y
		s = cD
		t = F
		u = Q
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 23
		goto a
	}
	it = fm
	goto b1
fn:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 8
	q4 = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(q4)))
	q5 = *(*int32)(unsafe.Add(a, uint32(ij)))
	q6 = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	bo = q5
	bp = q6
	goto fo
T:
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = ir
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 4
	ru = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(is))) = ip
	*(*int32)(unsafe.Add(a, uint32(is)+4)) = iq
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx + 8
	fm = 0
	goto r
fp:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 4
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	fj = rd
	goto fq
fr:
	ik = re
	goto fs
ft:
	rf = m.G1
	il = 0
	if base.B2i32(rf == il)|base.B2i32(fj == il) != 0 {
		goto fA
	}
	fk = bo
fB:
	ri = m.G1
	if ri == 0 {
		goto fC
	}
	cE = fk
	goto fu
fA:
	im = 0
	m.StepsLeft = b - 1
	rg = Fn3491(m, bo, im)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		ip = bo
		iq = bp
		ir = im
		goto T
	}
	fk = rg
	goto fB
fC:
	fm = fk
	goto r
fv:
	rk = *(*int32)(unsafe.Add(a, uint32(bp+68)))
	fl = rk & 16777215
	goto fw
fx:
	m.StepsLeft = b - 1
	rm = Fn3491(m, cE, fl)
	a = m.M
	b = m.StepsLeft
	in = 1
	rn = m.G1
	if rn == in {
		ip = cE
		iq = fl
		ir = in
		goto T
	}
	io = rm
	goto fy
fz:
	fm = io
	goto r
b2:
	fn = C & 3145728
	if 3145726 < uint32(fn-1) {
		goto fD
	}
	rA = *(*int32)(unsafe.Add(a, uint32(L)))
	fo = 3145728
	bq = rA & fo
	iu = base.B2i32(bq == fo)
	if bq == fo {
		fp = iu
		fq = 0
		goto U
	}
	if bq != 1048576 {
		goto fE
	}
	iv = 0
fF:
	if fn == 2097152 {
		goto fG
	}
	iw = bq
fH:
	fp = iu
	fq = iw
U:
	ix = 12
	rB = *(*int32)(unsafe.Add(a, uint32(c+ix)))
	iy = *(*int32)(unsafe.Add(a, uint32(L+ix)))
	iz = F - E
	Z = iy
	ai = iz
	cF = base.B2i32(iy <= iz)
	aw = fq
	fr = fp
	ae = rB
	goto b3
fD:
	fp = C
	fq = fn
	goto U
fE:
	iv = bq
	goto fF
fG:
	iw = iv
	goto fH
b4:
	if cF != 0 {
		c5 = cF
		c6 = fr
		bz = Y
		c7 = Q
		bA = e
		bB = d
		bC = g
		bD = h
		bE = f
		goto i
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = iA
	fs = 1
	cH = base.B2i32(uint32(iA&532676608) < 12582912)
	goto b5
b6:
	if cH != 0 {
		aH = cG
		aj = fs
		goto ce
	}
	iB = 127
	iC = int32(uint32(cG)>>22) & iB
	cI = iC
	cJ = base.B2i32(iC != iB)
	goto b7
b8:
	iD = rE
	goto b9
ca:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(i == 24) != 0 {
		goto fI
	}
	iE = cI
fJ:
	cK = iE
	goto cb
fI:
	m.StepsLeft = b - 1
	rG = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		j = Z
		k = ai
		l = c
		n = cI
		o = aw
		p = cJ
		q = E
		r = cH
		s = ae
		t = F
		u = Q
		v = e
		w = d
		x = g
		y = h
		z = f
		A = 24
		goto a
	}
	iE = rG
	goto fJ
cc:
	iF = 0
	if cK < iF {
		ft = iF
		goto V
	}
	iG = cK & 16777215
	rJ = *(*int32)(unsafe.Add(a, _consts[69]))
	if rJ <= iG {
		ft = 0
		goto V
	}
	rK = *(*int32)(unsafe.Add(a, uint32(iG<<4)+uint32(_consts[70])))
	ft = rK
V:
	rL = *(*int32)(unsafe.Add(a, uint32(ft+12)))
	rM = *(*int32)(unsafe.Add(a, uint32(c)))
	iH = rM
	iI = rL
	goto cd
cf:
	cL = cH
	goto cg
ch:
	if cL != 0 {
		bu = aH
		i4 = cL
		i5 = Q
		i6 = e
		i7 = d
		i8 = g
		i9 = h
		goto cm
	}
	iJ = 0
	fu = c & 3
	fv = base.B2i32(c == iJ) | base.B2i32(fu != iJ)
	if fv != 0 {
		goto s
	}
	if aH&31 != 26 {
		goto s
	}
	if aH&118810 == 53274 {
		goto s
	}
	if aH&131072 != 0 {
		goto fK
	}
	iK = 1610612736
fL:
	fw = iK
fM:
	iL = 66584576
	if fw&iL != iL {
		goto fN
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(rQ+16))))
	iM = rR
fO:
	cM = iM - 16
	cN = Z + ae - ai
	iN = base.B2i32(aj+cN <= cM)
	if aj+cN <= cM {
		c5 = cN
		c6 = aj
		bz = iN
		c7 = fv
		bA = e
		bB = d
		bC = fu
		bD = cM
		bE = f
		goto i
	}
	a1 = cN
	cO = iN
	cP = fv
	br = c + 16
	bs = fu
	cQ = cM
	goto ci
s:
	rP = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fw = rP
	goto fM
fK:
	iK = 1879048193
	goto fL
fN:
	iM = int32(uint32(fw)>>17)&508 + 12
	goto fO
cj:
	cR = 0
	rT = m.G1
	if rT == 2 {
		goto fP
	}
	aI = a1
	iO = cR
	iP = cR
	iQ = cR
fQ:
	r2 = m.G1
	if r2 == 2 {
		goto fR
	}
	cT = cR
fS:
	r9 = m.G1
	if r9 == 0 {
		goto fT
	}
	fx = iO
	ap = iP
	j4 = 0
fU:
	sc = m.G1
	if sc == 0 {
		goto fV
	}
	fy = iQ
fW:
	se = m.G1
	iU = 0
	if base.B2i32(se == iU)|base.B2i32(cT == iU) != 0 {
		goto fX
	}
fY:
	sg = m.G1
	if sg == 0 {
		goto fZ
	}
	cV = fy
f0:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(cT == 1) != 0 {
		goto f1
	}
	fz = aI
f2:
	sk = m.G1
	if sk == 0 {
		goto f3
	}
	iW = fz
	iX = cV
f4:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(cT == 2) != 0 {
		goto f5
	}
f6:
	sn = m.G1
	if sn == 0 {
		goto f7
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	sx = m.G1
	if sx == 1 {
		j = Z
		k = ai
		l = c
		n = a1
		o = aw
		p = aj
		q = E
		r = cO
		s = ae
		t = F
		u = cP
		v = br
		w = d
		x = bs
		y = cQ
		z = f
		A = 25
		goto a
	}
	bt = iY
	goto ck
fP:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 16
	rX = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(rX)))
	rY = *(*int32)(unsafe.Add(a, uint32(cS)))
	rZ = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	r1 = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	aI = rY
	iO = r1
	iP = rZ
	iQ = r0
	goto fQ
t:
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = fC
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss + 4
	st = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = fA
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = fB
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = fx
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 16
	iY = 0
	goto W
fR:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 4
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	cT = r8
	goto fS
fT:
	sa = m.G0
	iR = sa - 32
	m.G0 = iR
	sb = *(*int32)(unsafe.Add(a, _consts[20]))
	fx = sb
	ap = iR
	j4 = base.I64_extend_i32_u(aI)
	goto fU
fV:
	iS = base.I32_wrap_i64(j4)
	cU = aj + iS
	if uint32(iS) <= uint32(cU) {
		cV = cU
		goto f0
	}
	m.StepsLeft = b - 1
	sd = Fn4344(m)
	a = m.M
	b = m.StepsLeft
	if sd != 0 {
		iW = aI
		iX = cU
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(ap+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aj
	iT = 1
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = iT
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ap))) = iT
	fy = cU
	goto fW
fX:
	m.StepsLeft = b - 1
	Fn4345(m, fx, 16889450, ap)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		fA = aI
		fB = fy
		fC = 0
		goto t
	}
	goto fY
fZ:
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	m.StepsLeft = b - 1
	si = Fn4485(m, cV)
	a = m.M
	b = m.StepsLeft
	iV = 1
	sj = m.G1
	if sj == iV {
		fA = aI
		fB = cV
		fC = iV
		goto t
	}
	fz = si
	goto f2
f3:
	m.G0 = ap + 32
	iY = fz
	goto W
f5:
	m.StepsLeft = b - 1
	Fn4346(m)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		fA = iW
		fB = iX
		fC = 2
		goto t
	}
	goto f6
f7:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if cX&8192 != 0 {
		goto f8
	}
	fD = br
f9:
	iZ = c + 12
	if cP != 0 {
		goto u
	}
	if cX&31 != 26 {
		goto u
	}
	if cX&127002 == 53274 {
		goto u
	}
	if cX&131072 != 0 {
		goto ga
	}
	i0 = 1610612736
gb:
	fE = i0
gc:
	i1 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i2 = 66584576
	if fE&i2 != i2 {
		goto gd
	}
	sB = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(sB+16))))
	i3 = sC
ge:
	cY = i3 - 16
	if cY == 0 {
		goto X
	}
	if cY == 0 {
		goto X
	}
	base.MemoryCopy(m, bt, fD, cY)
X:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i1
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bt
	if c == 0 {
		goto Y
	}
	if bs != 0 {
		goto Y
	}
	sD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = sD&-405505 | 8192
Y:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a1
	c5 = a1
	c6 = cY
	bz = cO
	c7 = i1
	bA = fD
	bB = bt
	bC = bs
	bD = cQ
	bE = iZ
	goto i
f8:
	sz = *(*int32)(unsafe.Add(a, uint32(br)))
	fD = sz
	goto f9
u:
	sA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fE = sA
	goto gc
ga:
	i0 = 1879048193
	goto gb
gd:
	i3 = int32(uint32(fE)>>17)&508 + 12
	goto ge
cn:
	ja = c + 16
	sF = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = c + 20
	sG = *(*int32)(unsafe.Add(a, uint32(jb)))
	a2 = base.B2i32(uint32(bu&532676608) < 12582912)
	a3 = Z + ae - ai
	bv = jb
	bw = sG
	cZ = 1
	bx = sF
	by = ja
	goto co
cp:
	c0 = bu
	je = a2
	goto cr
cs:
	jf = sH
	goto ct
cu:
	sJ = m.G1
	if base.B2i32(sJ == 0)|base.B2i32(i == 26) != 0 {
		goto gf
	}
	jg = c0
gg:
	c1 = jg
	goto cv
gf:
	m.StepsLeft = b - 1
	sK = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		j = Z
		k = ai
		l = c
		n = c0
		o = aw
		p = aj
		q = E
		r = a2
		s = ae
		t = F
		u = a3
		v = bv
		w = bw
		x = cZ
		y = bx
		z = by
		A = 26
		goto a
	}
	jg = sK
	goto gg
cw:
	jh = 0
	if c1 < jh {
		fF = jh
		goto Z
	}
	ji = c1 & 16777215
	sN = *(*int32)(unsafe.Add(a, _consts[69]))
	if sN <= ji {
		fF = 0
		goto Z
	}
	sO = *(*int32)(unsafe.Add(a, uint32(ji<<4)+uint32(_consts[70])))
	fF = sO
Z:
	jj = fF + 12
	sP = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = jj
	jl = sP
	goto cx
cy:
	c3 = bw + c2
	c4 = aj + a3
	goto cz
cA:
	m.StepsLeft = b - 1
	sS = Fn4501(m, bx, c4, c3)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		j = Z
		k = ai
		l = c
		n = c3
		o = aw
		p = c4
		q = E
		r = a2
		s = ae
		t = F
		u = a3
		v = bv
		w = bw
		x = c2
		y = bx
		z = by
		A = 27
		goto a
	}
	fG = sS
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(bv))) = a3
	*(*int32)(unsafe.Add(a, uint32(by))) = fG
	goto cD
cE:
	c8 = c + 16
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if sW&32 != 0 {
		goto gh
	}
	bF = c8
gi:
	if Z == ai {
		goto aa
	}
	jn = ae - F
	if jn == 0 {
		goto aa
	}
	base.MemoryCopy(m, bF+E+Z, bF+F, jn)
aa:
	fH = *(*int32)(unsafe.Add(a, uint32(J)+28))
	jo = fH + 16
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+1)))
	if sY&32 != 0 {
		goto gj
	}
	fI = jo
gk:
	if Z != 0 {
		goto gl
	}
gm:
	jp = ae + (Z - ai)
	*(*int32)(unsafe.Add(a, uint32(c+12))) = jp
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if fJ&8192 != 0 {
		goto gn
	}
	jq = c8
gp:
	c9 = fJ
	a4 = jq + jp
	da = base.B2i32(12582911 < uint32(fJ&532676608))
	fK = bF
	fL = fI
	fM = fH
	goto cF
gh:
	sX = *(*int32)(unsafe.Add(a, uint32(c8)))
	bF = sX
	goto gi
gj:
	sZ = *(*int32)(unsafe.Add(a, uint32(jo)))
	fI = sZ
	goto gk
gl:
	base.MemoryCopy(m, bF+E, fI, Z)
	goto gm
gn:
	s0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	jq = s0
	goto gp
cG:
	if da != 0 {
		jr = 127
		js = int32(uint32(c9)>>22) & jr
		db = js
		dc = base.B2i32(js != jr)
		goto cH
	}
	s2 = 0
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(s2)
	de = c9
	df = da
	goto j
cI:
	jt = s3
	goto cJ
cK:
	s4 = m.G1
	if base.B2i32(s4 == 0)|base.B2i32(i == 28) != 0 {
		goto gq
	}
	ju = db
gr:
	dd = ju
	goto cL
gq:
	m.StepsLeft = b - 1
	s5 = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	s6 = m.G1
	if s6 == 1 {
		j = db
		k = a4
		l = c
		n = dc
		o = aw
		p = fK
		q = E
		r = bz
		s = ae
		t = fL
		u = fM
		v = bA
		w = bB
		x = bC
		y = bD
		z = bE
		A = 28
		goto a
	}
	ju = s5
	goto gr
cM:
	jv = 0
	if dd < jv {
		fN = jv
		goto ab
	}
	jw = dd & 16777215
	s8 = *(*int32)(unsafe.Add(a, _consts[69]))
	if s8 <= jw {
		fN = 0
		goto ab
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(jw<<4)+uint32(_consts[70])))
	fN = s9
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(fN+12)))
	ta = 0
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(ta)
	tb = base.B2i32(ax < 2)
	if ax < 2 {
		de = ax
		df = tb
		goto j
	}
	jx = base.B2i32(ax == 0)
	if ax == 0 {
		de = ax
		df = jx
		goto j
	}
	base.MemoryFill(m, a4, int32(0), ax)
	jy = ax
	jz = jx
	goto cN
cO:
	td = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw | td&-3145729
	jA = J + 24
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = jA
	te = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = te
	goto cP
cR:
	m.G0 = J + 32
	m.StepsLeft = b
	return fO
cS:
	m.StepsLeft = b - 1
	Fn8492(m, bG, bH, 2)
	a = m.M
	b = m.StepsLeft
	th = m.G1
	if th == 1 {
		j = bG
		k = dg
		l = dh
		n = di
		o = dj
		p = dk
		q = bH
		r = dl
		s = dm
		t = dn
		u = do
		v = dp
		w = dq
		x = dr
		y = ds
		z = dt
		A = 29
		goto a
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	tk = *(*int32)(unsafe.Add(a, _consts[32]))
	dJ = tk
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn3887(m, dJ, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		j = dJ
		k = du
		l = dv
		n = dw
		o = dx
		p = dy
		q = dz
		r = dA
		s = dB
		t = dC
		u = dD
		v = dE
		w = dF
		x = dG
		y = dH
		z = dI
		A = 30
		goto a
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	m.StepsLeft = b - 1
	Fn3997(m, bI)
	a = m.M
	b = m.StepsLeft
	tp = m.G1
	if tp == 1 {
		j = dK
		k = dL
		l = bI
		n = dM
		o = dN
		p = dO
		q = dP
		r = dQ
		s = dR
		t = dS
		u = dT
		v = dU
		w = dV
		x = dW
		y = dX
		z = dY
		A = 31
		goto a
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	ts = *(*int32)(unsafe.Add(a, _consts[71]))
	tt = *(*int32)(unsafe.Add(a, _consts[72]))
	if tt == a5 {
		goto gs
	}
	tu = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	jR = tu
gt:
	eb = jR
	ec = ts
	goto c4
gs:
	jR = 16967145
	goto gt
c5:
	jS = 0
	tw = m.G1
	if tw == 2 {
		goto gu
	}
	ed = bJ
	fS = jS
gv:
	tD = m.G1
	if tD == 2 {
		goto gw
	}
	jU = jS
gx:
	tK = m.G1
	tL = m.G1
	if tL != 0 {
		goto gy
	}
	tM = *(*int32)(unsafe.Add(a, uint32(ed)))
	jV = 127
	jW = int32(uint32(tM)>>22) & jV
	fT = jW
	jX = base.B2i32(jW != jV)
gz:
	if jX != 0 {
		goto gA
	}
	jY = 1
gB:
	fU = 0
	tN = m.G1
	if base.B2i32(tN == fU)|base.B2i32(jU == fU) != 0 {
		goto gC
	}
	jZ = fU
gD:
	if jZ != 0 {
		goto gE
	}
	j0 = fT
gF:
	tQ = m.G1
	if tQ == 0 {
		goto gG
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	t1 = m.G1
	if t1 == 1 {
		j = bJ
		k = eb
		l = ec
		n = a5
		o = dZ
		p = d0
		q = d1
		r = d2
		s = d3
		t = d4
		u = d5
		v = d6
		w = d7
		x = d8
		y = d9
		z = ea
		A = 32
		goto a
	}
	ee = j2
	goto c6
gu:
	tx = m.G2
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = tz - 8
	tA = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(tA)))
	tB = *(*int32)(unsafe.Add(a, uint32(jT)))
	tC = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	ed = tB
	fS = tC
	goto gv
gH:
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = 0
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 4
	tX = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = ed
	*(*int32)(unsafe.Add(a, uint32(j1)+4)) = fT
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 8
	j2 = 0
	goto ac
gw:
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG - 4
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	jU = tJ
	goto gx
gy:
	fT = fS
	jX = fS
	goto gz
gA:
	jY = tK
	goto gB
gC:
	jZ = jY
	goto gD
gE:
	m.StepsLeft = b - 1
	tO = Fn3462(m, ed)
	a = m.M
	b = m.StepsLeft
	tP = m.G1
	if tP == 1 {
		goto gH
	}
	j0 = tO
	goto gF
gG:
	m.StepsLeft = b - 1
	tR = Fn3469(m, j0)
	a = m.M
	b = m.StepsLeft
	j2 = tR
	goto ac
c7:
	t3 = *(*int32)(unsafe.Add(a, _consts[72]))
	if t3 == ee {
		goto gI
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(ee+4)))
	j3 = t4
gJ:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j3
	*(*int32)(unsafe.Add(a, uint32(J))) = eb
	goto c8
gI:
	j3 = 16967145
	goto gJ
c9:
	m.StepsLeft = b - 1
	Fn3887(m, ec, 16814204, J)
	a = m.M
	b = m.StepsLeft
	t6 = m.G1
	if t6 == 1 {
		j = ee
		k = eb
		l = ec
		n = a5
		o = dZ
		p = d0
		q = d1
		r = d2
		s = d3
		t = d4
		u = d5
		v = d6
		w = d7
		x = d8
		y = d9
		z = ea
		A = 33
		goto a
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, h3, h4, h5, h6, h7, H, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, ao, az, d, S, c5, e3, C, e4, e5, c6 int32
	var D, E, N, F, O, io, ip, iq, ir, is, it, iu, h, iv, iw, bI int32
	var e6, bJ, bl, y, ix, c7, e7, iy, e8, c8, e9, iz, fa, fb, c9, bm int32
	var aP, iA, fc, da, iB, iC, iD, iE, iF, fd, iG, iH, aQ, fe, iI, iJ int32
	var iK, iL, iM, iN, iO, db, iP, ff, bK, fg, iQ, bL, iR, fh, iS, iT int32
	var dc, iU, bn, fi, iV, iW, dd, iX, iY, fj, iZ, fk, i0, fl, fm, fn int32
	var i1, i2, i3, i4, i5, i6, fo, i7, i8, i9, de, ja, bM, jb, df, dg int32
	var dh, di, jc, fp, fq, fr, fs, dj, dk, ft, dl, jd, bN, bO, dm, dn int32
	var do, je, jf, fu, fv, fw, dp, dq, T, aA, ag, I, jg, fx, bP, dr int32
	var jh, fy, ah, bQ, ji, jj, fz, bo, jk, fA, ds, fB, jl, bR, fC, fD int32
	var bp, bq, br, dt, du, dv, jm, dw, jn, dx, dy, dz, jo, fE, bs, J int32
	var U, jp, bS, jq, jr, bt, js, fF, jt, ju, jv, dA, jw, fG, jx, bT int32
	var jy, fH, jz, jA, fI, jB, fJ, fK, fL, fM, fN, fO, aB, jC, jD, aR int32
	var jE, fP, jF, fQ, jG, jH, jI, dB, jJ, dC, jK, jL, jM, dD, jN, fR int32
	var jO, jP, bU, jQ, fS, dE, bV, ai, jR, fT, bu, bW, jS, fU, dF, jT int32
	var fV, fW, bX, jU, fX, jV, jW, dG, jX, jY, fY, dH, aj, jZ, fZ, j0 int32
	var f0, j1, f1, aC, bY, f, g, j2, f2, f3, f4, dI, dJ, j3, j4, j5 int32
	var dK, j6, at, f5, j7, j8, j9, aD, aE, ka, f6, kb, f7, kc, kd, ke int32
	var kf, kg, f8, kh, ki, bZ, f9, kj, dL, kk, kl, km, kn, ko, kp, kq int32
	var kr, ga, ks, kt, dM, ku, gb, kv, kw, dN, kx, ky, kz, kA, kB, kC int32
	var gc, kD, kE, kF, gd, kG, dO, kH, dP, kI, kJ, kK, ge, c, kL, e int32
	var kM, kN, gf, gg, gh, gi, gj, P, Q, ac, ap, b0, b1, ak, bv, kO int32
	var kP, kQ, dQ, kR, kS, gk, dR, b2, b3, kT, kU, kV, dS, kW, kX, kY int32
	var b4, aF, aS, kZ, k0, k1, b5, k2, dT, gl, aT, b6, b7, b8, gm, gn int32
	var b9, bw, dU, gp, bx, gq, k3, gr, gs, dV, aa, ca, cb, aq, al, V int32
	var am, k4, k5, k6, aG, k7, k8, k9, la, aU, gt, lb, lc, ld, dW, le int32
	var cc, lf, lg, lh, gu, li, dX, gv, dY, lj, gw, gx, gy, gz, gA, gB int32
	var gC, lk, aV, gD, dZ, d0, d1, d2, ll, gE, gF, gG, aW, ar, gH, aX int32
	var gI, lm, cd, gJ, ln, lo, gK, gL, gM, lp, d3, ce, aH, ad, cf, lq int32
	var lr, cg, ch, ls, lt, lu, d4, lv, lw, gN, gO, d5, gP, z, lx, gQ int32
	var ci, cj, ly, lz, gR, lA, lB, lC, ck, by, lD, lE, lF, aY, lG, lH int32
	var gS, lI, lJ, lK, lL, lM, gT, lN, lO, cl, gU, lP, lQ, lR, lS, lT int32
	var lU, lV, gV, lW, lX, gW, bz, lY, lZ, d6, gX, l4, d7, gY, d8, l5 int32
	var gZ, l6, l7, d9, l8, l9, ma, mb, mc, md, me, g0, mf, mg, mh, g1 int32
	var mi, cm, mj, cn, g2, mk, ml, mm, mn, mo, aZ, mp, mq, mr, ms, mt int32
	var mu, bA, ea, co, eb, g3, g4, mv, mw, mx, my, mz, mA, mB, ec, mC int32
	var mD, a0, cp, cq, ed, mE, g5, g6, mF, mG, ee, mH, mI, ef, mJ, mK int32
	var g7, mL, g8, mM, g9, ha, hb, mN, mO, mP, mQ, mR, mS, a1, mT, mU int32
	var mV, hc, mW, a2, mX, hd, mY, he, hf, mZ, hg, hh, m0, hi, hj, hk int32
	var hl, eg, eh, x, A, m1, hm, ei, ej, K, ek, a3, m2, hn, ae, ho int32
	var el, m3, m4, cr, hp, af, em, m5, m6, m7, bB, m8, hq, hr, m9, hs int32
	var ht, B, en, bC, na, hu, a4, nb, nc, nd, W, ne, nf, cs, ng, nh int32
	var ni, ct, nj, hv, bD, nk, nl, nm, a5, nn, no, np, nq, cu, nr, ns int32
	var hw, hx, hy, cv, aI, cw, nt, nu, au, cx, ab, nv, nw, nx, av, ny int32
	var nz, nA, nB, aw, hz, nC, nD, nE, eo, nF, ax, nG, nH, nI, hA, nJ int32
	var cy, nK, nL, hB, nM, bE, hC, hD, nN, nO, hE, ep, hF, hG, hH, hI int32
	var hJ, eq, er, es, nP, nQ, cz, nR, nS, nT, et, aJ, G, X, Y, nU int32
	var nV, nW, a6, nX, hK, nY, hL, nZ, n0, n1, R, n2, n3, cA, n4, n5 int32
	var n6, cB, n7, hM, bF, n8, n9, oa, a7, ob, oc, od, oe, cC, of, og int32
	var hN, hO, eu, an, oh, oi, ev, ew, ex, hP, oj, ok, hQ, ey, hR, cD int32
	var aK, ez, ol, om, on, cE, oo, op, hS, hT, hU, aL, aM, as, oq, or int32
	var a8, aN, aO, os, ot, ou, ay, ov, ow, ox, oy, bG, hV, oz, oA, oB int32
	var eA, oC, eB, oD, oE, oF, hW, hX, oG, hY, oH, hZ, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, h0, oI, h1, eC, eD, cF, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, oJ, bH, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, oK, h2, oL, oM, eO, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, oN, oO, c4, oP, oQ, oR, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, oS, oT, e2, oU, oV, oW int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, oX, oY int32
	var oZ, o0, o1, o2, L, o3, o4, o5 int32
	Z = 0
	h3 = m.G1
	if h3 == 2 {
		goto B
	}
	ao = l0
	az = l1
	d = l2
	S = l3
	c5 = Z
	e3 = Z
	C = Z
	e4 = Z
	e5 = Z
	c6 = Z
	D = Z
	E = Z
	N = Z
	F = Z
	O = Z
C:
	io = m.G1
	if io == 2 {
		goto D
	}
	h = Z
E:
	iv = m.G1
	if iv == 0 {
		goto F
	}
	bJ = e3
	bl = e4
	y = e5
G:
	ix = m.G1
	if ix == 0 {
		goto H
	}
	c9 = c5
	bm = bJ
	aP = c6
I:
	iA = m.G1
	fc = 0
	if base.B2i32(iA == fc)|base.B2i32(h == fc) != 0 {
		goto J
	}
	bM = c9
K:
	jb = m.G1
	if jb == 0 {
		goto L
	}
	dg = bM
	dh = bm
	di = aP
M:
	jc = m.G1
	if jc != 0 {
		goto N
	}
	if ao < 0 {
		bH = ao
		cG = az
		cH = d
		cI = dg
		cJ = dh
		cK = C
		cL = bl
		cM = di
		cN = D
		cO = E
		cP = N
		cQ = F
		cR = O
		goto h
	}
	fp = 2
	fq = fp
	fr = fp
O:
	fs = ao
	dj = fq
	dk = dh
	ft = di
	dl = fr
P:
	jd = m.G1
	if jd == 0 {
		goto Q
	}
	bN = fs
	bO = dl
	dm = dj
	dn = dk
	do = ft
i:
	je = m.G1
	if je == 0 {
		goto R
	}
	fu = bO
	fv = bl
	fw = do
S:
	dp = bN
	dq = fu
	T = dm
	aA = dn
	ag = fv
	I = fw
T:
	jg = m.G1
	if jg == 0 {
		goto U
	}
	bP = dp
	dr = dq
V:
	jh = m.G1
	if jh == 0 {
		goto W
	}
	ah = bP
	bQ = dr
X:
	ji = m.G1
	if ji == 0 {
		goto Y
	}
	dt = bQ
	du = aA
	dv = ag
Z:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
ab:
	dx = dt
	dy = du
	dz = dv
j:
	jo = m.G1
	if jo == 0 {
		goto ac
	}
ad:
	fE = ah
	bs = dx
	J = dy
	U = dz
ae:
	jp = m.G1
	if jp != 0 {
		goto af
	}
	bS = base.B2i32(T == 2)
ag:
	jq = m.G1
	if jq == 0 {
		goto ah
	}
	bt = bS
ai:
	js = m.G1
	if bt != 0 {
		goto aj
	}
	fF = 1
ak:
	if fF != 0 {
		goto al
	}
	fG = bt
am:
	jx = m.G1
	if jx != 0 {
		goto an
	}
	bT = y + 4
ao:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(h == 3) != 0 {
		goto ap
	}
	fI = bT
aq:
	jB = m.G1
	if jB == 0 {
		goto ar
	}
	fM = fI
	fN = bs
as:
	fO = fM
	aB = fN
at:
	jC = m.G1
	if jC == 0 {
		goto au
	}
	aR = fO
av:
	jE = m.G1
	if aR != 0 {
		goto aw
	}
	fP = 1
ax:
	if fP != 0 {
		goto ay
	}
	fR = aR
az:
	jO = m.G1
	if jO == 0 {
		goto aA
	}
	bU = fR
aB:
	jQ = m.G1
	if jQ == 0 {
		goto aC
	}
	dE = bU
	bV = aB
	ai = T
aD:
	jR = m.G1
	if jR == 0 {
		goto aE
	}
	bX = dE
aF:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(h == 6) != 0 {
		goto aG
	}
	dG = ai
aH:
	jX = m.G1
	if jX == 0 {
		goto aI
	}
	fY = bX
aJ:
	dH = fY
	aj = dG
aK:
	jZ = m.G1
	if jZ == 0 {
		goto aL
	}
	aC = dH
	bY = bV
	f = N
	g = O
aM:
	j2 = m.G1
	if j2 == 0 {
		goto aN
	}
	dJ = bY
aO:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(h == 7) != 0 {
		goto aP
	}
	dK = aC
aQ:
	j6 = m.G1
	if j6 == 0 {
		goto aR
	}
aS:
	at = dK
	f5 = dJ
aT:
	j7 = m.G1
	if j7 == 0 {
		goto aU
	}
	aD = f5
	aE = I
aV:
	ka = m.G1
	if aD != 0 {
		goto aW
	}
	f6 = 1
aX:
	if f6 != 0 {
		goto aY
	}
	dP = U
aZ:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(h == 9) != 0 {
		goto a0
	}
	ge = dP
a1:
	c = ge
a2:
	kL = m.G1
	if kL != 0 {
		goto a3
	}
	e = f + g
a4:
	kM = m.G1
	if kM == 0 {
		goto a5
	}
	gg = at
	gh = aD
	gi = J
	gj = D
	P = F
a6:
	Q = gg
	ac = gh
	ap = gi
	b0 = C
	b1 = aE
	ak = gj
	bv = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(h == 10) != 0 {
		goto a7
	}
	dQ = b0
a8:
	kR = m.G1
	if kR == 0 {
		goto a9
	}
	b2 = dQ
	b3 = b1
ba:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(h == 11) != 0 {
		goto bb
	}
	dS = b2
bc:
	kW = m.G1
	if kW == 0 {
		goto bd
	}
	b4 = dS
	aF = b3
	aS = bv
be:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(h == 12) != 0 {
		goto bf
	}
	b5 = b4
bg:
	k2 = m.G1
	if k2 == 0 {
		goto bh
	}
	aa = Q
	ca = ac
	cb = ap
	aq = b5
	al = aF
	V = ak
	am = aS
bi:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(h == 13) != 0 {
		goto bj
	}
	aG = ca
bk:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(h == 14) != 0 {
		goto bl
	}
bm:
	k9 = m.G1
	la = m.G1
	if la != 0 {
		goto bn
	}
	aU = base.B2i32(S == 0)
bo:
	if aU != 0 {
		goto bp
	}
	gt = 1
bq:
	if gt != 0 {
		goto br
	}
	cc = aG
bs:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(h == 16) != 0 {
		goto bt
	}
	gu = cc
bu:
	li = m.G1
	if li == 0 {
		goto bv
	}
	gz = gu
	gA = aU
bw:
	gB = gz
	gC = gA
bx:
	lk = m.G1
	if lk == 0 {
		goto by
	}
	dZ = gB
	d0 = gC
	d1 = aq
	d2 = V
bz:
	ll = m.G1
	if ll == 0 {
		a9 = aa
		ba = dZ
		bb = e
		bc = d0
		bd = d1
		be = c
		bf = al
		bg = d2
		bh = am
		bi = f
		bj = P
		bk = g
		goto c
	}
	gE = aa
	gF = dZ
	gG = d0
	aW = d1
	ar = al
	gH = d2
	aX = am
	gI = P
bA:
	lm = m.G1
	if lm == 0 {
		goto bB
	}
	d3 = gE
	ce = gF
	aH = gG
	ad = gH
	cf = gI
bC:
	lq = m.G1
	if lq == 0 {
		goto bD
	}
	cg = d3
	ch = ce
bE:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(h == 17) != 0 {
		goto bF
	}
	d4 = cg
bG:
	lv = m.G1
	if lv == 0 {
		goto bH
	}
	gN = d4
	gO = cf
bI:
	d5 = gN
	gP = ch
	z = gO
bJ:
	lx = m.G1
	if lx == 0 {
		goto bK
	}
	ci = d5
	cj = gP
bL:
	ly = m.G1
	if ly == 0 {
		goto bM
	}
	ck = ci
	by = cj
bN:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(h == 18) != 0 {
		goto bO
	}
	aY = ck
bP:
	lG = m.G1
	if lG == 0 {
		goto bQ
	}
bR:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(h == 19) != 0 {
		goto bS
	}
	cm = by
bT:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(h == 20) != 0 {
		goto bU
	}
	a2 = aY
bV:
	mX = m.G1
	if mX == 0 {
		goto bW
	}
	hi = a2
	hj = cm
	hk = ar
	hl = ad
bX:
	eg = hi
	eh = hj
	x = hk
	A = hl
l:
	m1 = m.G1
	if m1 != 0 {
		goto bY
	}
	hm = f
bZ:
	ei = eg
	ej = eh
	K = hm
	ek = aW
	a3 = aX
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = m.G1
	if m2 != 0 {
		goto b0
	}
	hn = K
b1:
	ae = hn
	ho = ej
	el = ek
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = m.G1
	if m3 == 0 {
		goto b3
	}
	af = ho
	em = el
b4:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(h == 21) != 0 {
		goto b5
	}
	bB = ae
b6:
	m8 = m.G1
	if m8 == 0 {
		goto b7
	}
	hr = em
b8:
	m9 = m.G1
	if m9 == 0 {
		goto b9
	}
	B = bB
	en = hr
	bC = a3
ca:
	na = m.G1
	if na == 0 {
		goto cb
	}
	a4 = en
cc:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(h == 22) != 0 {
		goto cd
	}
	W = af
ce:
	ne = m.G1
	if ne == 0 {
		goto cf
	}
	cs = bC
cg:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(h == 23) != 0 {
		goto ch
	}
	ct = cs
ci:
	nj = m.G1
	if nj == 0 {
		goto cj
	}
	bD = ct
ck:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(h == 24) != 0 {
		goto cl
	}
	a5 = a4
cm:
	nn = m.G1
	if nn|a5 == 0 {
		goto cn
	}
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(h == 25) != 0 {
		goto co
	}
	cu = bD
cp:
	nr = m.G1
	if nr == 0 {
		goto cq
	}
	hx = a5
	hy = cu
cr:
	cv = W
	aI = hx
	cw = hy
f:
	nt = m.G1
	if nt == 0 {
		goto cs
	}
	au = cv
	cx = K
	ab = cw
ct:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(h == 26) != 0 {
		goto cu
	}
	av = cx
cv:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(h == 27) != 0 {
		goto cw
	}
cx:
	nA = m.G1
	nB = m.G1
	if nB != 0 {
		goto cy
	}
	aw = base.B2i32(S == 0)
cz:
	if aw != 0 {
		goto cA
	}
	hz = 1
cB:
	if hz != 0 {
		goto cC
	}
	ax = au
cD:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(h == 29) != 0 {
		goto cE
	}
	hA = av
cF:
	nJ = m.G1
	if nJ == 0 {
		goto cG
	}
	hJ = B
	eq = ax
	er = hA
	es = aw
cH:
	nP = m.G1
	if nP == 0 {
		goto cI
	}
	cz = hJ
cJ:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(h == 30) != 0 {
		goto cK
	}
cL:
	nT = m.G1
	if nT == 0 {
		goto cM
	}
	et = cz
	aJ = eq
	G = er
	X = es
	Y = ab
n:
	nU = m.G1
	if nU == 0 {
		goto cN
	}
	a6 = et
cO:
	nX = m.G1
	if a6 != 0 {
		goto cP
	}
	hK = 1
cQ:
	if hK == 0 {
		aL = a6
		aM = aJ
		as = e
		goto b
	}
	nY = m.G1
	if z != 0 {
		goto cR
	}
	hL = 1
cS:
	if hL != 0 {
		goto cT
	}
	hO = a6
	eu = aJ
	an = e
cU:
	oh = m.G1
	if oh == 0 {
		goto cV
	}
	aK = hO
	ez = eu
cW:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(h == 35) != 0 {
		goto cX
	}
	cE = ez
cY:
	oo = m.G1
	if oo == 0 {
		goto cZ
	}
	hT = cE
	hU = an
c0:
	aL = aK
	aM = hT
	as = hU
b:
	oq = m.G1
	if oq == 0 {
		goto c1
	}
	a8 = aL
	aN = aM
	aO = G
c2:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(h == 36) != 0 {
		goto c3
	}
	ay = as
c4:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(h == 37) != 0 {
		goto c5
	}
c6:
	ox = m.G1
	oy = m.G1
	if oy != 0 {
		goto c7
	}
	bG = base.B2i32(S == 0)
c8:
	if bG != 0 {
		goto c9
	}
	hV = 1
da:
	if hV != 0 {
		goto db
	}
	eB = bG
dc:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(h == 39) != 0 {
		goto dd
	}
	hW = eB
de:
	hX = hW
df:
	oG = m.G1
	if oG == 0 {
		goto dg
	}
	hZ = hX
dh:
	a9 = hZ
	ba = aN
	bb = ay
	bc = aO
	bd = X
	be = c
	bf = x
	bg = A
	bh = Y
	bi = f
	bj = z
	bk = g
c:
	if S != 0 {
		goto di
	}
	h0 = d
dj:
	oI = m.G1
	if oI != 0 {
		goto dk
	}
	h1 = h0
dl:
	eC = a9
	eD = ba
	cF = h1
	eE = bb
	eF = bc
	eG = bd
	eH = be
	eI = bf
	eJ = bg
	eK = bh
	eL = bi
	eM = bj
	eN = bk
o:
	oJ = m.G1
	if oJ == 0 {
		goto dm
	}
	bH = eC
	cG = eD
	cH = cF
	cI = eE
	cJ = eF
	cK = eG
	cL = eH
	cM = eI
	cN = eJ
	cO = eK
	cP = eL
	cQ = eM
	cR = eN
h:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(h == 40) != 0 {
		goto dn
	}
do:
	oM = m.G1
	if oM == 0 {
		goto dp
	}
	eO = bH
	cS = cG
	cT = cH
	cU = cI
	cV = cJ
	cW = cK
	cX = cL
	cY = cM
	cZ = cN
	c0 = cO
	c1 = cP
	c2 = cQ
	c3 = cR
p:
	oN = m.G1
	if oN == 0 {
		goto dq
	}
	c4 = eO
dr:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(h == 41) != 0 {
		goto ds
	}
dt:
	oR = m.G1
	if oR == 0 {
		goto du
	}
	eP = c4
	eQ = cS
	eR = cT
	eS = cU
	eT = cV
	eU = cW
	eV = cX
	eW = cY
	eX = cZ
	eY = c0
	eZ = c1
	e0 = c2
	e1 = c3
q:
	oS = m.G1
	if oS == 0 {
		goto dv
	}
	e2 = eP
dw:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(h == 42) != 0 {
		goto dx
	}
dy:
	oW = m.G1
	if oW == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 60
	h7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(H)))
	h9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(H)+20))
	id = *(*int32)(unsafe.Add(a, uint32(H)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ig = *(*int32)(unsafe.Add(a, uint32(H)+32))
	ih = *(*int32)(unsafe.Add(a, uint32(H)+36))
	ii = *(*int32)(unsafe.Add(a, uint32(H)+40))
	ij = *(*int32)(unsafe.Add(a, uint32(H)+44))
	ik = *(*int32)(unsafe.Add(a, uint32(H)+48))
	il = *(*int32)(unsafe.Add(a, uint32(H)+52))
	im = *(*int32)(unsafe.Add(a, uint32(H)+56))
	in = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ao = h8
	az = in
	d = h9
	S = ia
	c5 = ib
	e3 = ic
	C = id
	e4 = ie
	e5 = ig
	c6 = ih
	D = ii
	E = ij
	N = ik
	F = il
	O = im
	goto C
a:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = w
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = v
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 60
	m.StepsLeft = b
	return 0
D:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	h = iu
	goto E
F:
	iw = m.G0
	bI = iw - 16
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = d
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = e6
	bJ = base.B2i32(ao <= e6)
	bl = 1
	y = bI
	goto G
H:
	if bJ != 0 {
		dg = c5
		dh = bJ
		di = c6
		goto M
	}
	c7 = 2
	e7 = *(*int32)(unsafe.Add(a, uint32(ao<<(uint(c7)%32)+az-4)))
	iy = m.G0
	e8 = 16
	c8 = iy - e8
	m.G0 = c8
	e9 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = e9
	iz = *(*int32)(unsafe.Add(a, uint32(e9+8)))
	m.StepsLeft = b - 1
	fa = Fn8478(m, iz)
	a = m.M
	b = m.StepsLeft
	m.G0 = c8 + e8
	fb = base.B2i32(fa == 0)
	if fa == 0 {
		bN = ao
		bO = az
		dm = c7
		dn = fb
		do = e7
		goto i
	}
	c9 = c7
	bm = fb
	aP = e7
	goto I
J:
	da = 0
	iB = m.G1
	if iB == 2 {
		goto dA
	}
	aQ = aP
	fe = da
dB:
	iI = m.G1
	if iI == 2 {
		goto dC
	}
	db = da
dD:
	iP = m.G1
	if iP == 0 {
		goto dE
	}
	bK = fe
	fg = da
dF:
	iQ = m.G1
	if iQ == 0 {
		goto dG
	}
	bL = bK
dH:
	iR = m.G1
	fh = 0
	if base.B2i32(iR == fh)|base.B2i32(db == fh) != 0 {
		goto dI
	}
	dc = aQ
dJ:
	iU = m.G1
	if iU == 0 {
		goto dK
	}
	bn = dc
	fi = bL
dL:
	iV = m.G1
	if iV == 0 {
		goto dM
	}
	dd = fi
dN:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(db == 1) != 0 {
		goto dO
	}
	fk = bn
dP:
	i0 = m.G1
	if i0 == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ja = m.G1
	if ja == 1 {
		i = ao
		j = az
		k = d
		l = c9
		n = bm
		o = C
		p = bl
		q = aP
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 0
		goto a
	}
	bM = de
	goto K
dA:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 8
	iF = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(fd)))
	iH = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	aQ = iG
	fe = iH
	goto dB
r:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = fn
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fl
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = fm
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 8
	de = 0
	goto g
dC:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	db = iO
	goto dD
dE:
	ff = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bK = ff
	fg = ff & 32768
	goto dF
dG:
	if fg != 0 {
		bn = aQ
		fi = bK
		goto dL
	}
	bL = int32(uint32(bK)>>16) & 15
	goto dH
dI:
	m.StepsLeft = b - 1
	iS = Fn4637(m, aQ, bL)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		fl = aQ
		fm = bL
		fn = 0
		goto r
	}
	dc = iS
	goto dJ
dK:
	de = dc
	goto g
dM:
	iW = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	dd = iW
	goto dN
dO:
	m.StepsLeft = b - 1
	iY = Fn4637(m, bn, dd)
	a = m.M
	b = m.StepsLeft
	fj = 1
	iZ = m.G1
	if iZ == fj {
		fl = bn
		fm = dd
		fn = fj
		goto r
	}
	fk = iY
	goto dP
dQ:
	de = fk
	goto g
L:
	df = ao - 1
	if df != 0 {
		bN = df
		bO = az
		dm = bM
		dn = bm
		do = aP
		goto i
	}
	fs = df
	dj = bM
	dk = bm
	ft = aP
	dl = 2
	goto P
N:
	fq = dg
	fr = az
	goto O
Q:
	dp = 0
	dq = dl
	T = dj
	aA = dk
	ag = bl
	I = 1
	goto T
R:
	jf = *(*int32)(unsafe.Add(a, uint32(bO)))
	fu = jf
	fv = 0
	fw = base.B2i32(bN == 1)
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dq
	fx = base.B2i32(I == 0)
	if I == 0 {
		bH = dp
		cG = fx
		cH = d
		cI = T
		cJ = aA
		cK = C
		cL = ag
		cM = I
		cN = D
		cO = E
		cP = N
		cQ = F
		cR = O
		goto h
	}
	bP = base.B2i32(ag == 0)
	dr = fx
	goto V
W:
	if bP != 0 {
		fE = bP
		bs = dr
		J = aA
		U = ag
		goto ae
	}
	fy = *(*int32)(unsafe.Add(a, _consts[73]))
	ah = fy
	bQ = base.B2i32(fy == 2)
	goto X
Y:
	if bQ != 0 {
		dx = bQ
		dy = aA
		dz = ag
		goto j
	}
	jj = base.B2i32(ah == 0)
	if ah == 0 {
		bp = jj
		bq = aA
		br = ag
		goto d
	}
	fz = ah & 3
	if fz != 0 {
		bp = fz
		bq = aA
		br = ag
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	jk = base.B2i32(bo&31 != 5)
	if bo&31 != 5 {
		bp = bo
		bq = jk
		br = ag
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	ds = base.B2i32(fA != 1)
	if fA != 1 {
		bp = bo
		bq = ds
		br = ag
		goto d
	}
	fB = ah + 16
	if bo&8192 != 0 {
		goto dR
	}
	bR = fB
dS:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	fD = base.B2i32(fC == 10)
	if fC == 10 {
		dx = fD
		dy = ds
		dz = bR
		goto j
	}
	bp = fD
	bq = ds
	br = bR
d:
	dt = bp
	du = bq
	dv = br
	goto Z
dR:
	jl = *(*int32)(unsafe.Add(a, uint32(fB)))
	bR = jl
	goto dS
aa:
	dw = 1
	m.StepsLeft = b - 1
	Fn3898(m, dw, 16865885, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == dw {
		i = ah
		j = dt
		k = d
		l = T
		n = du
		o = C
		p = dv
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = dw
		goto a
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ah
	goto ad
af:
	bS = fE
	goto ag
ah:
	if bS != 0 {
		fO = bS
		aB = bs
		goto at
	}
	jr = *(*int32)(unsafe.Add(a, _consts[74]))
	bt = jr
	goto ai
aj:
	fF = js
	goto ak
al:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 2) != 0 {
		goto dT
	}
	dA = bt
dU:
	jw = m.G1
	if jw == 0 {
		goto dV
	}
dW:
	fG = dA
	goto am
dT:
	m.StepsLeft = b - 1
	ju = Fn7829(m, 16832952, 5)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		i = bt
		j = bs
		k = d
		l = T
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 2
		goto a
	}
	dA = ju
	goto dU
dV:
	*(*int32)(unsafe.Add(a, _consts[74])) = dA
	goto dW
an:
	bT = fG
	goto ao
ap:
	fH = 1
	m.StepsLeft = b - 1
	jz = Fn3371(m, T, 18730092, fH, bT)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == fH {
		i = bT
		j = bs
		k = d
		l = T
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 3
		goto a
	}
	fI = jz
	goto aq
ar:
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fK = base.B2i32(fJ != 10)
	fL = fK & base.B2i32(fJ&-3 != 0)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = fL
	fM = fL
	fN = fK
	goto as
au:
	jD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aR = base.B2i32(jD != 2)
	goto av
aw:
	fP = jE
	goto ax
ay:
	jF = m.G1
	if S != 0 {
		goto dX
	}
	fQ = 1
dY:
	if fQ != 0 {
		goto dZ
	}
	dC = aR
d0:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(h == 5) != 0 {
		goto d1
	}
	dD = dC
d2:
	jN = m.G1
	if jN == 0 {
		goto d3
	}
	fR = dD
	goto az
dX:
	fQ = jF
	goto dY
dZ:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(h == 4) != 0 {
		goto d4
	}
	dB = aR
d5:
	jJ = m.G1
	if jJ == 0 {
		eC = dB
		eD = aB
		cF = d
		eE = T
		eF = J
		eG = C
		eH = U
		eI = I
		eJ = D
		eK = E
		eL = N
		eM = F
		eN = O
		goto o
	}
	dC = dB
	goto d0
d4:
	m.StepsLeft = b - 1
	jH = Fn8668(m, d)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		i = aR
		j = aB
		k = d
		l = T
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 4
		goto a
	}
	dB = jH
	goto d5
d1:
	m.StepsLeft = b - 1
	jL = Fn2972(m, S, d)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		i = dC
		j = aB
		k = d
		l = T
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 5
		goto a
	}
	dD = jL
	goto d2
d3:
	eC = dD
	eD = aB
	cF = S
	eE = T
	eF = J
	eG = C
	eH = U
	eI = I
	eJ = D
	eK = E
	eL = N
	eM = F
	eN = O
	goto o
aA:
	jP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bU = base.B2i32(jP == 0)
	goto aB
aC:
	if bU != 0 {
		a9 = bU
		ba = aB
		bb = T
		bc = J
		bd = C
		be = U
		bf = I
		bg = D
		bh = E
		bi = N
		bj = F
		bk = O
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	dE = fS
	bV = base.B2i32(fS&18432 == 2048)
	ai = d
	goto aD
aE:
	if bV != 0 {
		dH = dE
		aj = ai
		goto aK
	}
	if ai == 0 {
		goto s
	}
	if ai&3 != 0 {
		goto s
	}
	bu = ai + 4
e:
	bW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bW == 0 {
		goto d6
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if jS&8220 != 0 {
		goto d7
	}
	fV = bW
d8:
	fW = fV
d9:
	bX = fW
	goto aF
s:
	switch ai {
	case 0:
		bu = 18728596
		goto e
	default:
	case 2:
		goto ea
	case 6:
		goto eb
	}
	if ai&1 != 0 {
		goto ec
	}
	fT = 18730076
ed:
	bu = fT
	goto e
eb:
	bu = 18728592
	goto e
ea:
	bu = 18728588
	goto e
ec:
	fT = 18728524
	goto ed
d6:
	fW = 0
	goto d9
d7:
	fU = bW
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(fU+20)))
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if jT&8220 != 0 {
		fU = dF
		goto ee
	}
	fV = dF
	goto d8
aG:
	fX = 1
	m.StepsLeft = b - 1
	jV = Fn7422(m, bX, ai, fX)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == fX {
		i = bX
		j = bV
		k = d
		l = ai
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = N
		u = F
		v = O
		w = 6
		goto a
	}
	dG = jV
	goto aH
aI:
	jY = *(*int32)(unsafe.Add(a, uint32(dG)))
	fY = jY
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aj
	fZ = aj + 16
	if dH&8192 != 0 {
		goto ef
	}
	f0 = fZ
eg:
	j1 = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	f1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aC = f1
	bY = base.B2i32(f1 == 0)
	f = f0
	g = j1
	goto aM
ef:
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = j0
	goto eg
aN:
	if bY != 0 {
		dI = bY
		goto t
	}
	f2 = aC & 3
	if f2 != 0 {
		dI = f2
		goto t
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	f4 = base.B2i32(f3&31 == 5)
	if f3&31 == 5 {
		at = aC
		f5 = f4
		goto aT
	}
	dI = f4
t:
	dJ = dI
	goto aO
aP:
	m.StepsLeft = b - 1
	j4 = Fn5985(m, aC, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		i = aC
		j = dJ
		k = d
		l = aj
		n = J
		o = C
		p = U
		q = I
		r = D
		s = E
		t = f
		u = F
		v = g
		w = 7
		goto a
	}
	dK = j4
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dK
	goto aS
aU:
	j8 = *(*int32)(unsafe.Add(a, uint32(at+12)))
	j9 = *(*int32)(unsafe.Add(a, _consts[75]))
	aD = base.B2i32(j9 != at)
	aE = j8
	goto aV
aW:
	f6 = ka
	goto aX
aY:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(h == 8) != 0 {
		goto eh
	}
	dO = U
ei:
	kH = m.G1
	if kH == 0 {
		c = dO
		goto a2
	}
	dP = dO
	goto aZ
eh:
	f7 = 0
	kc = m.G1
	if kc == 2 {
		goto ej
	}
	bZ = aj
	f9 = f7
ek:
	kj = m.G1
	if kj != 0 {
		goto el
	}
	dL = 0
em:
	kk = m.G1
	kl = m.G1
	if kl == 2 {
		goto en
	}
	ga = f7
eo:
	if base.B2i32(kk == 0)|base.B2i32(ga == 0) != 0 {
		goto ep
	}
	dM = bZ
eq:
	ku = m.G1
	if ku == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kG = m.G1
	if kG == 1 {
		i = at
		j = aD
		k = d
		l = aj
		n = J
		o = C
		p = U
		q = aE
		r = D
		s = E
		t = f
		u = F
		v = g
		w = 8
		goto a
	}
	dO = gd
	goto ei
es:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = 0
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = bZ
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = dL
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 8
	gd = 0
	goto u
ej:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 8
	kg = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(f8)))
	ki = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	bZ = kh
	f9 = ki
	goto ek
el:
	dL = f9
	goto em
en:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ga = kr
	goto eo
ep:
	m.StepsLeft = b - 1
	ks = Fn3462(m, bZ)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		goto es
	}
	dM = ks
	goto eq
er:
	if dM < 0 {
		dN = dL
		goto v
	}
	gb = dM & 16777215
	kv = *(*int32)(unsafe.Add(a, _consts[69]))
	if kv <= gb {
		dN = 0
		goto v
	}
	kw = *(*int32)(unsafe.Add(a, uint32(gb<<4)+uint32(_consts[70])))
	dN = kw
v:
	gd = dN
	goto u
a0:
	m.StepsLeft = b - 1
	kJ = Fn3496(m, aj, at)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		i = at
		j = aD
		k = d
		l = aj
		n = J
		o = C
		p = dP
		q = aE
		r = D
		s = E
		t = f
		u = F
		v = g
		w = 9
		goto a
	}
	ge = kJ
	goto a1
a3:
	e = aj
	goto a4
a5:
	if aE != 0 {
		gE = at
		gF = aD
		gG = J
		aW = C
		ar = aE
		gH = D
		aX = E
		gI = F
		goto bA
	}
	kN = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		a9 = kN
		ba = aD
		bb = e
		bc = J
		bd = C
		be = c
		bf = aE
		bg = D
		bh = E
		bi = f
		bj = F
		bk = g
		goto c
	}
	gf = 0
	gg = f
	gh = f
	gi = gf
	gj = gf
	P = c + 16
	goto a6
a7:
	m.StepsLeft = b - 1
	kP = Fn3504(m, Q, e, y, c)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		i = Q
		j = ac
		k = d
		l = e
		n = ap
		o = b0
		p = c
		q = b1
		r = ak
		s = bv
		t = f
		u = P
		v = g
		w = 10
		goto a
	}
	dQ = kP
	goto a8
a9:
	if dQ == 13 {
		goto et
	}
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = gk
	dR = gk
eu:
	b2 = dR + Q
	b3 = dR
	goto ba
et:
	kS = *(*int32)(unsafe.Add(a, uint32(y)))
	dR = kS
	goto eu
bb:
	m.StepsLeft = b - 1
	kU = Fn3502(m, b2, e, c)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		i = Q
		j = ac
		k = d
		l = e
		n = ap
		o = b2
		p = c
		q = b3
		r = ak
		s = bv
		t = f
		u = P
		v = g
		w = 11
		goto a
	}
	dS = kU
	goto bc
bd:
	kX = *(*int32)(unsafe.Add(a, uint32(P)))
	kY = *(*int32)(unsafe.Add(a, uint32(y)))
	b4 = kY + Q
	aF = dS + b3
	aS = kX
	goto be
bf:
	m.StepsLeft = b - 1
	k0 = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, b4, e, c)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		i = Q
		j = ac
		k = d
		l = e
		n = ap
		o = b4
		p = c
		q = aF
		r = ak
		s = aS
		t = f
		u = P
		v = g
		w = 12
		goto a
	}
	b5 = k0
	goto bg
bh:
	if b5 != 0 {
		goto ev
	}
	if ac != 0 {
		goto ew
	}
	gl = Q
ex:
	aT = Q + aF
	b6 = gl
	b7 = ap
	b8 = ak
w:
	gm = 0
	gn = base.B2i32(uint32(aT) < uint32(e))
	if uint32(aT) < uint32(e) {
		Q = aT
		ac = b6
		ap = b7
		b0 = gn
		b1 = gm
		ak = b8
		bv = aS
		goto k
	}
	b9 = aT
	bw = b6
	dU = b7
	gp = gn
	bx = gm
	gq = b8
ey:
	if bw == 0 {
		a9 = b9
		ba = bw
		bb = e
		bc = dU
		bd = gp
		be = c
		bf = bx
		bg = gq
		bh = aS
		bi = f
		bj = P
		bk = g
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bx != 0 {
		goto ez
	}
	gr = 0
eA:
	gs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if gs != 0 {
		goto eB
	}
	dV = bx
eC:
	aa = b9
	ca = dV + (b9 - bw)
	cb = dV
	aq = bw - f
	al = bx
	V = k3
	am = gs
	goto bi
ev:
	if Q == ak {
		b9 = Q
		bw = ac
		dU = ap
		gp = b5
		bx = aF
		gq = ak
		goto ey
	}
	dT = Q + aF
	if ac != 0 {
		aT = dT
		b6 = ac
		b7 = 0 - aF
		b8 = dT
		goto w
	}
	aT = dT
	b6 = 0
	b7 = ap
	b8 = ak
	goto w
ew:
	gl = ac
	goto ex
ez:
	gr = dU
	goto eA
eB:
	dV = gr
	goto eC
bj:
	m.StepsLeft = b - 1
	k5 = Fn7512(m, V, aq, ca)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		i = aa
		j = ca
		k = d
		l = e
		n = cb
		o = aq
		p = c
		q = al
		r = V
		s = am
		t = f
		u = P
		v = g
		w = 13
		goto a
	}
	aG = k5
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn7498(m, aG, V)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		i = aa
		j = aG
		k = d
		l = e
		n = cb
		o = aq
		p = c
		q = al
		r = V
		s = am
		t = f
		u = P
		v = g
		w = 14
		goto a
	}
	goto bm
bn:
	aU = cb
	goto bo
bp:
	gt = k9
	goto bq
br:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(h == 15) != 0 {
		goto eD
	}
	dW = aG
eE:
	le = m.G1
	if le == 0 {
		gB = dW
		gC = aU
		goto bx
	}
	cc = dW
	goto bs
eD:
	m.StepsLeft = b - 1
	lc = Fn2972(m, S, aG)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		i = aa
		j = aG
		k = d
		l = e
		n = aU
		o = aq
		p = c
		q = al
		r = V
		s = am
		t = f
		u = P
		v = g
		w = 15
		goto a
	}
	dW = lc
	goto eE
bt:
	m.StepsLeft = b - 1
	lg = Fn8668(m, cc)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		i = aa
		j = cc
		k = d
		l = e
		n = aU
		o = aq
		p = c
		q = al
		r = V
		s = am
		t = f
		u = P
		v = g
		w = 16
		goto a
	}
	gu = lg
	goto bu
bv:
	dX = V + 16
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	dY = base.B2i32(gv&32 == 0)
	if gv&32 == 0 {
		goto eF
	}
	lj = *(*int32)(unsafe.Add(a, uint32(dX)))
	gw = lj
eG:
	if gw != f {
		eO = aa
		cS = dX
		cT = d
		cU = e
		cV = dY
		cW = aq
		cX = c
		cY = al
		cZ = V
		c0 = am
		c1 = f
		c2 = P
		c3 = g
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, uint32(V+12)))
	gy = base.B2i32(g != gx)
	if g != gx {
		eO = aa
		cS = gy
		cT = d
		cU = e
		cV = dY
		cW = aq
		cX = c
		cY = al
		cZ = V
		c0 = am
		c1 = f
		c2 = P
		c3 = g
		goto p
	}
	gz = gy
	gA = dY
	goto bw
eF:
	gw = dX
	goto eG
by:
	aV = 0
	gD = base.B2i32(uint32(aa) < uint32(e))
	if uint32(aa) < uint32(e) {
		Q = aa
		ac = aV
		ap = aV
		b0 = gD
		b1 = al
		ak = aV
		bv = am
		goto k
	}
	dZ = aV
	d0 = aV
	d1 = gD
	d2 = aV
	goto bz
bB:
	cd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gJ = cd + 16
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+1)))
	if ln&32 != 0 {
		goto eH
	}
	gK = gJ
eI:
	gL = 12
	gM = *(*int32)(unsafe.Add(a, uint32(cd+gL)))
	lp = *(*int32)(unsafe.Add(a, uint32(c+gL)))
	d3 = cd
	ce = gM
	aH = base.B2i32(gM != lp)
	ad = gK
	cf = 1
	goto bC
eH:
	lo = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = lo
	goto eI
bD:
	if aH != 0 {
		d5 = d3
		gP = ce
		z = cf
		goto bJ
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cg = ce + ad
	ch = lr
	goto bE
bF:
	m.StepsLeft = b - 1
	lt = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, ad, cg, c)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		i = cg
		j = ch
		k = d
		l = e
		n = aH
		o = aW
		p = c
		q = ar
		r = ad
		s = aX
		t = f
		u = cf
		v = g
		w = 17
		goto a
	}
	d4 = lt
	goto bG
bH:
	lw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gN = lw
	gO = base.B2i32(d4 == 0)
	goto bI
bK:
	gQ = *(*int32)(unsafe.Add(a, _consts[75]))
	ci = base.B2i32(gQ != d5)
	cj = gQ
	goto bL
bM:
	if ci != 0 {
		eg = ci
		eh = cj
		x = ar
		A = ad
		goto l
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if lz == 1 {
		goto eJ
	}
eK:
	lB = *(*int32)(unsafe.Add(a, _consts[72]))
	lC = *(*int32)(unsafe.Add(a, _consts[21]))
	ck = lC
	by = lB
	goto bN
eJ:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	lA = base.B2i32(gR&1 == 0)
	if gR&1 == 0 {
		eg = lA
		eh = cj
		x = ar
		A = ad
		goto l
	}
	goto eK
bO:
	m.StepsLeft = b - 1
	lE = Fn7417(m, ck, ad, ar, by)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		i = ck
		j = by
		k = d
		l = e
		n = aH
		o = aW
		p = c
		q = ar
		r = ad
		s = aX
		t = f
		u = z
		v = g
		w = 18
		goto a
	}
	aY = lE
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aY
	goto bR
bS:
	gS = 0
	lI = m.G1
	if lI == 2 {
		goto eL
	}
	cl = c
	gU = gS
eM:
	lP = m.G1
	if lP == 2 {
		goto eN
	}
	gV = gS
eO:
	lW = m.G1
	if lW == 0 {
		goto eP
	}
	bz = gU
eQ:
	lY = m.G1
	if lY == 0 {
		goto eR
	}
	d8 = cl
eS:
	l5 = m.G1
	gZ = 0
	if base.B2i32(l5 == gZ)|base.B2i32(gV == gZ) != 0 {
		goto eT
	}
eU:
	l7 = m.G1
	if l7 == 0 {
		goto eV
	}
	d9 = d8
x:
	l8 = m.G1
	if l8 == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mi = m.G1
	if mi == 1 {
		i = aY
		j = by
		k = d
		l = e
		n = aH
		o = aW
		p = c
		q = ar
		r = ad
		s = aX
		t = f
		u = z
		v = g
		w = 19
		goto a
	}
	cm = g1
	goto bT
eL:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 8
	lM = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(gT)))
	lO = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	cl = lN
	gU = lO
	goto eM
eX:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = 0
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = d8
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = bz
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 8
	g1 = 0
	goto y
eN:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	gV = lV
	goto eO
eP:
	lX = m.G0
	gW = lX - 16
	m.G0 = gW
	bz = gW
	goto eQ
eR:
	if cl == 0 {
		goto eY
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(cl+68)))
	d6 = lZ & 16777215
	gX = base.B2i32(255 < uint32(d6))
	if gX == 0 {
		goto eZ
	}
	gY = gX
e0:
	*(*int32)(unsafe.Add(a, uint32(bz))) = d6
	d8 = gY
	goto eS
eY:
	d9 = 2
	goto x
eZ:
	l4 = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	d7 = Fn2982(m, l4, d6)
	a = m.M
	b = m.StepsLeft
	if d7 != 2 {
		d9 = d7
		goto x
	}
	gY = d7
	goto e0
eT:
	m.StepsLeft = b - 1
	Fn3907(m, 16794929, bz)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		goto eX
	}
	goto eU
eV:
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	m.G0 = bz + 16
	g1 = d9
	goto y
bU:
	cn = 0
	g2 = 2
	mk = m.G1
	if mk == g2 {
		goto e1
	}
	bA = aY
	ea = cm
	co = cn
	eb = g2
	g3 = cn
	g4 = cn
e2:
	mv = m.G1
	if mv == 2 {
		goto e3
	}
	ec = cn
e4:
	mC = m.G1
	if mC == 0 {
		goto e5
	}
	cp = ea
	cq = g3
	ed = g4
e6:
	mE = m.G1
	g5 = 0
	if base.B2i32(mE == g5)|base.B2i32(ec == g5) != 0 {
		goto e7
	}
	ee = cp
e8:
	mH = m.G1
	if mH == 0 {
		goto e9
	}
	ef = co
fa:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(ec == 1) != 0 {
		goto fb
	}
	g8 = bA
fc:
	mM = m.G1
	if mM == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mW = m.G1
	if mW == 1 {
		i = aY
		j = cm
		k = d
		l = e
		n = aH
		o = aW
		p = c
		q = ar
		r = ad
		s = aX
		t = f
		u = z
		v = g
		w = 20
		goto a
	}
	a2 = hc
	goto bV
e1:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 24
	mo = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	mq = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	mt = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	mu = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	bA = mp
	ea = mu
	co = mq
	eb = mr
	g3 = ms
	g4 = mt
	goto e2
A:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = hb
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bA
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = ed
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 24
	hc = 0
	goto z
e3:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	ec = mB
	goto e4
e5:
	mD = m.G0
	a0 = mD - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bA
	cp = a0 + 12
	cq = a0
	ed = a0 + 8
	goto e6
e7:
	g6 = 1
	m.StepsLeft = b - 1
	mF = Fn8253(m, g6, cp, ed, co, eb)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == g6 {
		g9 = cp
		ha = co
		hb = 0
		goto A
	}
	ee = mF
	goto e8
e9:
	mI = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	ef = mI
	goto fa
fb:
	m.StepsLeft = b - 1
	mK = Fn8254(m, ef, bA, ee)
	a = m.M
	b = m.StepsLeft
	g7 = 1
	mL = m.G1
	if mL == g7 {
		g9 = ee
		ha = ef
		hb = g7
		goto A
	}
	g8 = mK
	goto fc
fd:
	m.G0 = cq + 16
	hc = g8
	goto z
bW:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a2
	hd = a2 + 16
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	he = 0
	hf = base.B2i32(mY&32 == he)
	if hf == he {
		goto fe
	}
	hg = hd
ff:
	hh = a2 + 12
	m0 = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = hh
	hj = hf
	hk = m0
	hl = hg
	goto bX
fe:
	mZ = *(*int32)(unsafe.Add(a, uint32(hd)))
	hg = mZ
	goto ff
bY:
	hm = aH
	goto bZ
b0:
	hn = ei
	goto b1
b3:
	m4 = base.B2i32(uint32(e) <= uint32(ae))
	if uint32(e) <= uint32(ae) {
		et = ae
		aJ = m4
		G = K
		X = el
		Y = a3
		goto n
	}
	m.StepsLeft = b - 1
	cr = Fn6828(m, A, x, ae, e-ae, c)
	a = m.M
	b = m.StepsLeft
	hp = base.B2i32(cr < 0)
	if cr < 0 {
		et = ae
		aJ = cr
		G = K
		X = hp
		Y = a3
		goto n
	}
	af = ae + cr
	em = hp
	goto b4
b5:
	m.StepsLeft = b - 1
	m6 = Fn6995(m, c, ae, af, e)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		i = ae
		j = af
		k = d
		l = e
		n = K
		o = em
		p = c
		q = x
		r = A
		s = a3
		t = f
		u = z
		v = g
		w = 21
		goto a
	}
	bB = m6
	goto b6
b7:
	hq = base.B2i32(bB != af)
	if bB != af {
		ae = bB
		ho = af
		el = hq
		goto b2
	}
	hr = hq
	goto b8
b9:
	hs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ht = 0
	B = af + x
	en = hs
	bC = base.B2i32((z|base.B2i32(hs == ht))&1 == ht)
	goto ca
cb:
	if bC != 0 {
		a4 = B
		goto cc
	}
	if en != 0 {
		goto fg
	}
	hu = B
fh:
	cv = af
	aI = hu
	cw = bC
	goto f
fg:
	hu = af
	goto fh
cd:
	m.StepsLeft = b - 1
	nc = Fn6996(m, c, K, B, B)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		i = B
		j = af
		k = d
		l = e
		n = K
		o = a4
		p = c
		q = x
		r = A
		s = bC
		t = f
		u = z
		v = g
		w = 22
		goto a
	}
	W = nc
	goto ce
cf:
	nf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cs = nf
	goto cg
ch:
	m.StepsLeft = b - 1
	nh = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, W, B, c)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		i = B
		j = W
		k = d
		l = e
		n = K
		o = a4
		p = c
		q = x
		r = A
		s = cs
		t = f
		u = z
		v = g
		w = 23
		goto a
	}
	ct = nh
	goto ci
cj:
	hv = base.B2i32(ct == 0)
	if ct == 0 {
		cv = W
		aI = a4
		cw = hv
		goto f
	}
	bD = hv
	goto ck
cl:
	m.StepsLeft = b - 1
	nl = Fn6996(m, c, K, W, W)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		i = B
		j = W
		k = d
		l = e
		n = K
		o = a4
		p = c
		q = x
		r = A
		s = bD
		t = f
		u = z
		v = g
		w = 24
		goto a
	}
	a5 = nl
	goto cm
cn:
	cv = W
	aI = W
	cw = bD
	goto f
co:
	m.StepsLeft = b - 1
	np = Fn3504(m, a5, W, 0, c)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		i = B
		j = W
		k = d
		l = e
		n = K
		o = a5
		p = c
		q = x
		r = A
		s = bD
		t = f
		u = z
		v = g
		w = 25
		goto a
	}
	cu = np
	goto cp
cq:
	ns = base.B2i32(cu == 13)
	if cu == 13 {
		goto fi
	}
	hw = W
fj:
	hx = hw
	hy = ns
	goto cr
fi:
	hw = a5
	goto fj
cs:
	nu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	au = nu
	cx = aI - K
	ab = K - f
	goto ct
cu:
	m.StepsLeft = b - 1
	nw = Fn7512(m, au, ab, cx)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		i = B
		j = au
		k = d
		l = e
		n = cx
		o = aI
		p = c
		q = x
		r = A
		s = ab
		t = f
		u = z
		v = g
		w = 26
		goto a
	}
	av = nw
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn7498(m, av, au)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		i = B
		j = au
		k = d
		l = e
		n = av
		o = aI
		p = c
		q = x
		r = A
		s = ab
		t = f
		u = z
		v = g
		w = 27
		goto a
	}
	goto cx
cy:
	aw = aI
	goto cz
cA:
	hz = nA
	goto cB
cC:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(h == 28) != 0 {
		goto fk
	}
	eo = au
fl:
	nF = m.G1
	if nF == 0 {
		goto fm
	}
	ax = eo
	goto cD
fk:
	m.StepsLeft = b - 1
	nD = Fn2972(m, S, av)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		i = B
		j = au
		k = d
		l = e
		n = av
		o = aw
		p = c
		q = x
		r = A
		s = ab
		t = f
		u = z
		v = g
		w = 28
		goto a
	}
	eo = nD
	goto fl
fm:
	ei = B
	ej = eo
	K = B
	ek = aw
	a3 = ab
	goto m
cE:
	m.StepsLeft = b - 1
	nH = Fn8668(m, av)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		i = B
		j = ax
		k = d
		l = e
		n = av
		o = aw
		p = c
		q = x
		r = A
		s = ab
		t = f
		u = z
		v = g
		w = 29
		goto a
	}
	hA = nH
	goto cF
cG:
	cy = ax + 16
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if nK&32 != 0 {
		goto fn
	}
	hB = cy
fo:
	if hB != f {
		eP = B
		eQ = ax
		eR = d
		eS = e
		eT = cy
		eU = aw
		eV = c
		eW = x
		eX = A
		eY = ab
		eZ = f
		e0 = z
		e1 = g
		goto q
	}
	nM = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if g != nM {
		eP = B
		eQ = ax
		eR = d
		eS = e
		eT = cy
		eU = aw
		eV = c
		eW = x
		eX = A
		eY = ab
		eZ = f
		e0 = z
		e1 = g
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hC = bE + 16
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	nN = base.B2i32(hD&32 == 0)
	if hD&32 == 0 {
		goto fp
	}
	nO = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = nO
fq:
	ep = base.B2i32(hE != A)
	if ep == 0 {
		goto fr
	}
	hH = B
	hI = nN
fs:
	hJ = hH
	eq = ep
	er = hI
	es = bE
	goto cH
fn:
	nL = *(*int32)(unsafe.Add(a, uint32(cy)))
	hB = nL
	goto fo
fp:
	hE = hC
	goto fq
fr:
	hF = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	hG = base.B2i32(x == hF)
	if x == hF {
		ei = hG
		ej = ep
		K = B
		ek = bE
		a3 = ab
		goto m
	}
	hH = hG
	hI = B
	goto fs
cI:
	nQ = *(*int32)(unsafe.Add(a, _consts[32]))
	cz = nQ
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn3887(m, cz, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		i = cz
		j = eq
		k = d
		l = e
		n = er
		o = es
		p = c
		q = x
		r = A
		s = ab
		t = f
		u = z
		v = g
		w = 30
		goto a
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	nV = base.B2i32(uint32(e) <= uint32(G))
	if uint32(e) <= uint32(G) {
		a9 = nV
		ba = aJ
		bb = e
		bc = G
		bd = X
		be = c
		bf = x
		bg = A
		bh = Y
		bi = f
		bj = z
		bk = g
		goto c
	}
	nW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a6 = base.B2i32(nW == 0)
	goto cO
cP:
	hK = nX
	goto cQ
cR:
	hL = nY
	goto cS
cT:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(h == 31) != 0 {
		goto ft
	}
	R = a6
fu:
	n2 = m.G1
	if n2 == 0 {
		goto fv
	}
	cA = aJ
fw:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(h == 32) != 0 {
		goto fx
	}
	cB = cA
fy:
	n7 = m.G1
	if n7 == 0 {
		goto fz
	}
	bF = cB
fA:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(h == 33) != 0 {
		goto fB
	}
	a7 = e
fC:
	ob = m.G1
	if ob|a7 == 0 {
		goto fD
	}
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(h == 34) != 0 {
		goto fE
	}
	cC = bF
fF:
	of = m.G1
	if of == 0 {
		goto fG
	}
	hO = R
	eu = cC
	an = a7
	goto cU
ft:
	m.StepsLeft = b - 1
	n0 = Fn6996(m, c, G, e, e)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		i = a6
		j = aJ
		k = d
		l = e
		n = G
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 31
		goto a
	}
	R = n0
	goto fu
fv:
	n3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cA = n3
	goto fw
fx:
	m.StepsLeft = b - 1
	n5 = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, R, e, c)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		i = R
		j = cA
		k = d
		l = e
		n = G
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 32
		goto a
	}
	cB = n5
	goto fy
fz:
	hM = base.B2i32(cB == 0)
	if cB == 0 {
		aL = R
		aM = hM
		as = e
		goto b
	}
	bF = hM
	goto fA
fB:
	m.StepsLeft = b - 1
	n9 = Fn6996(m, c, G, R, R)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		i = R
		j = bF
		k = d
		l = e
		n = G
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 33
		goto a
	}
	a7 = n9
	goto fC
fD:
	aL = R
	aM = bF
	as = R
	goto b
fE:
	m.StepsLeft = b - 1
	od = Fn3504(m, a7, R, 0, c)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		i = R
		j = bF
		k = d
		l = a7
		n = G
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 34
		goto a
	}
	cC = od
	goto fF
fG:
	og = base.B2i32(cC == 13)
	if cC == 13 {
		goto fH
	}
	hN = R
fI:
	aL = R
	aM = og
	as = hN
	goto b
fH:
	hN = a7
	goto fI
cV:
	oi = base.B2i32(an-G < x)
	if an-G < x {
		aL = oi
		aM = eu
		as = an
		goto b
	}
	ev = an - x
	if x != 0 {
		goto fJ
	}
fK:
	cD = 0
fL:
	if cD != 0 {
		aL = ev
		aM = cD
		as = an
		goto b
	}
	aK = ev
	ez = cD
	goto cW
fJ:
	ew = ev
	ex = A
	hP = x
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	hQ = oj - ok
	if hQ != 0 {
		cD = hQ
		goto fL
	}
	ey = 1
	hR = hP - ey
	if hR != 0 {
		ew = ew + ey
		ex = ex + ey
		hP = hR
		goto fM
	}
	goto fK
cX:
	m.StepsLeft = b - 1
	om = Fn7000(m, c, G, aK, an)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		i = aK
		j = ez
		k = d
		l = an
		n = G
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 35
		goto a
	}
	cE = om
	goto cY
cZ:
	op = base.B2i32(aK == cE)
	if aK == cE {
		goto fN
	}
	hS = an
fO:
	hT = op
	hU = hS
	goto c0
fN:
	hS = aK
	goto fO
c1:
	or = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a8 = or
	aN = G - f
	aO = as - G
	goto c2
c3:
	m.StepsLeft = b - 1
	ot = Fn7512(m, a8, aN, aO)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		i = a8
		j = aN
		k = d
		l = as
		n = aO
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 36
		goto a
	}
	ay = ot
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn7498(m, ay, a8)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		i = a8
		j = aN
		k = d
		l = ay
		n = aO
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 37
		goto a
	}
	goto c6
c7:
	bG = a8
	goto c8
c9:
	hV = ox
	goto da
db:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(h == 38) != 0 {
		goto fP
	}
	eA = bG
fQ:
	oC = m.G1
	if oC == 0 {
		hX = eA
		goto df
	}
	eB = eA
	goto dc
fP:
	m.StepsLeft = b - 1
	oA = Fn2972(m, S, ay)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		i = bG
		j = aN
		k = d
		l = ay
		n = aO
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 38
		goto a
	}
	eA = oA
	goto fQ
dd:
	m.StepsLeft = b - 1
	oE = Fn8668(m, ay)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		i = eB
		j = aN
		k = d
		l = ay
		n = aO
		o = X
		p = c
		q = x
		r = A
		s = Y
		t = f
		u = z
		v = g
		w = 39
		goto a
	}
	hW = oE
	goto de
dg:
	hY = y + 12
	*(*int32)(unsafe.Add(a, uint32(y))) = hY
	oH = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = oH
	goto dh
di:
	h0 = S
	goto dj
dk:
	h1 = d
	goto dl
dm:
	m.G0 = y + 16
	m.StepsLeft = b
	return cF
dn:
	h2 = 1
	m.StepsLeft = b - 1
	Fn8492(m, bH, 0, h2)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == h2 {
		i = bH
		j = cG
		k = cH
		l = cI
		n = cJ
		o = cK
		p = cL
		q = cM
		r = cN
		s = cO
		t = cP
		u = cQ
		v = cR
		w = 40
		goto a
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	oO = *(*int32)(unsafe.Add(a, _consts[32]))
	c4 = oO
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn3887(m, c4, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		i = c4
		j = cS
		k = cT
		l = cU
		n = cV
		o = cW
		p = cX
		q = cY
		r = cZ
		s = c0
		t = c1
		u = c2
		v = c3
		w = 41
		goto a
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	oT = *(*int32)(unsafe.Add(a, _consts[32]))
	e2 = oT
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn3887(m, e2, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		i = e2
		j = eQ
		k = eR
		l = eS
		n = eT
		o = eU
		p = eV
		q = eW
		r = eX
		s = eY
		t = eZ
		u = e0
		v = e1
		w = 42
		goto a
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, iH, iI, iJ, iK, iL, am, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, iY, iZ, c1, eq, c2, gu, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, i0, i1, i2, i3, i4, i5, i6, eB, i7, c3, i8, gv, gw int32
	var d, f, h, gx, c4, gy, ci, c, cj, ck, i, e, g, cl, aS, i9 int32
	var gz, c5, at, ja, jb, gA, eC, c6, jc, c7, jd, eD, je, gB, gC, gD int32
	var c8, bq, aT, aU, br, bs, bt, jf, jg, gE, gF, c9, eE, jh, cm, da int32
	var ji, gG, jj, jk, eF, jl, gH, db, eG, jm, dc, jn, eH, gI, aL, eI int32
	var eJ, eK, cn, aV, jo, dd, gJ, gK, gL, de, aW, aM, aX, aY, jp, jq int32
	var gM, gN, df, eL, jr, co, dg, js, jt, gO, ju, eM, jv, gP, cp, dh int32
	var jw, gQ, jx, di, jy, jz, jA, gR, an, ar, ao, ap, S, j, k, jB int32
	var ai, jC, jD, T, jE, gS, gT, gU, dj, aZ, a0, bu, jF, jG, gV, gW int32
	var dk, eN, jH, cq, dl, jI, jJ, jK, eO, jL, eP, dm, eQ, jM, jN, eR int32
	var eS, eT, eU, cr, jO, gX, gY, gZ, dn, a1, a2, bv, jP, jQ, g0, g1 int32
	var do, eV, jR, cs, dp, jS, jT, jU, eW, jV, g2, eX, eY, jW, eZ, jX int32
	var g3, e0, e1, g4, e2, e3, ct, jY, dq, g5, g6, g7, dr, a3, bw, a4 int32
	var bx, jZ, j0, g8, g9, ds, e4, j1, cu, dt, j2, j3, j4, e5, j5, e6 int32
	var du, e7, j6, j7, e8, e9, ha, fa, fb, cv, j8, dv, hb, hc, hd, dw int32
	var a5, by, a6, bz, j9, ka, he, hf, dx, fc, kb, cw, dy, kc, kd, ke int32
	var fd, kf, fe, dz, ff, kg, kh, fg, fh, hg, fi, fj, cx, ki, dA, hh int32
	var hi, hj, dB, a7, bA, a8, bB, kj, kk, hk, hl, dC, fk, kl, cy, dD int32
	var km, kn, ko, fl, kp, fm, dE, fn, kq, kr, dF, dG, hm, dH, dI, bC int32
	var ks, kt, U, ku, hn, ho, hp, dJ, a9, ba, bD, kv, kw, hq, hr, dK int32
	var fo, kx, cz, dL, ky, kz, kA, fp, kB, fq, dM, fr, kC, kD, fs, ft int32
	var fu, fv, cA, kE, hs, ht, hu, dN, bb, bc, bE, kF, kG, hv, hw, dO int32
	var fw, kH, cB, dP, kI, kJ, kK, fx, kL, hx, fy, fz, kM, fA, kN, hy int32
	var ay, bF, bG, fB, fC, hz, fD, az, fE, cC, bH, bI, bJ, bK, bL, kO int32
	var dQ, hA, hB, hC, dR, bd, bM, be, bN, kP, kQ, hD, hE, dS, fF, kR int32
	var cD, dT, kS, kT, kU, fG, kV, fH, dU, fI, kW, kX, aA, bO, bP, fJ int32
	var fK, hF, fL, aB, fM, cE, bQ, bR, bS, bT, bU, kY, dV, hG, hH, hI int32
	var dW, bf, bV, bg, bW, kZ, k0, hJ, hK, dX, fN, k1, cF, dY, k2, k3 int32
	var k4, fO, k5, fP, dZ, fQ, k6, k7, aC, bX, bY, fR, fS, hL, fT, aD int32
	var fU, cG, bZ, b0, b1, b2, b3, k8, d0, hM, hN, hO, d1, bh, b4, bi int32
	var b5, k9, la, hP, hQ, d2, fV, lb, cH, d3, lc, ld, le, fW, lf, fX int32
	var d4, fY, lg, lh, aj, av, au, fZ, f0, b6, cI, ak, aN, aE, aF, aw int32
	var ax, aG, aH, li, d5, hR, bj, f1, hS, f2, f3, d6, hT, hU, d7, cJ int32
	var bk, aO, lj, lk, hV, f4, d8, f5, hW, ll, cK, d9, lm, ln, lo, f6 int32
	var lp, hX, f7, hY, lq, hZ, lr, h0, cL, cM, cN, ea, bl, ls, eb, h1 int32
	var h2, ec, b7, bm, aI, lt, lu, h3, f8, ed, f9, h4, lv, cO, ee, lw int32
	var lx, ly, ga, lz, gb, ef, gc, lA, lB, aJ, b8, b9, gd, ge, h5, gf int32
	var aK, gg, cP, ca, cb, cc, cd, ce, lC, eg, h6, h7, h8, eh, bn, cf int32
	var bo, cg, lD, lE, h9, ia, ei, gh, lF, cQ, ej, lG, lH, lI, gi, lJ int32
	var gj, ek, gk, lK, lL, aP, cR, cS, gl, gm, ch, ib, aQ, gn, cT, cU int32
	var cV, cW, cX, cY, lM, el, ic, id, em, bp, aR, cZ, lN, lO, ie, gp int32
	var en, gq, ig, lP, c0, eo, lQ, lR, lS, gr, lT, ih, gs, ii, lU, V int32
	var W, B, al, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, lV, ep int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, lW, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, lX, iB, lY, lZ, l3, l4, l5, l6, l7, iC, l8, l9, ma, mb int32
	var mc, md, me, iD, mf, mg, gt, mh, iE, iF, mi, mj, mk, ml, mm, mn int32
	var mo, mp, iG, mq, mr, ms, mt, mu, mv, mw, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, mx, my, mz, mA, mB, mC, aq int32
	var mD, mE, mF int32
	_ = mi
	as = 0
	iH = m.G1
	if iH == 2 {
		goto g
	}
	c1 = l0
	eq = l1
	c2 = l2
	gu = as
	er = as
	es = as
	et = as
	eu = as
	ev = as
	ew = as
	ex = as
	ey = as
	ez = as
	eA = as
h:
	i0 = m.G1
	if i0 == 2 {
		goto i
	}
	eB = as
j:
	i7 = m.G1
	if i7 != 0 {
		goto k
	}
	c3 = base.B2i32(c2 == 0)
l:
	i8 = m.G1
	if i8 == 0 {
		goto m
	}
	gv = eu
	gw = ey
n:
	d = c1
	f = eq
	h = c2
	gx = c3
	c4 = er
	gy = es
	ci = et
	c = gv
	cj = ev
	ck = ew
	i = eB
	e = ex
	g = gw
	cl = ez
	aS = eA
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = m.G1
	if i9 == 0 {
		goto p
	}
	c5 = gx
	at = gy
q:
	ja = m.G1
	if ja == 0 {
		goto r
	}
	c6 = c5
s:
	jc = m.G1
	if jc == 0 {
		goto t
	}
	c8 = c6
	bq = c4
	aT = at
	aU = ci
	br = cj
	bs = ck
	bt = cl
u:
	jf = m.G1
	if jf == 0 {
		goto v
	}
	cm = c8
	da = aS
w:
	ji = m.G1
	gG = 0
	if base.B2i32(ji == gG)|base.B2i32(i == gG) != 0 {
		goto x
	}
	eF = aT
y:
	jl = m.G1
	if jl == 0 {
		goto z
	}
A:
	gH = cm
	db = eF
	eG = da
B:
	jm = m.G1
	if jm == 0 {
		goto C
	}
	eH = gH
	gI = bq
	aL = db
	eI = aU
	eJ = br
	eK = bs
	cn = bt
	aV = eG
D:
	jo = m.G1
	if jo == 0 {
		goto E
	}
	de = eH
	aW = gI
	aM = eI
	aX = eJ
	aY = eK
F:
	jp = m.G1
	if jp == 0 {
		goto G
	}
	co = de
	dg = cn
H:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	eM = aX
J:
	jv = m.G1
	if jv == 0 {
		goto K
	}
L:
	gP = co
	cp = eM
	dh = dg
M:
	jw = m.G1
	if jw == 0 {
		goto N
	}
	di = gP
O:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(i == 2) != 0 {
		goto P
	}
Q:
	jA = m.G1
	if jA == 0 {
		V = d
		W = f
		B = h
		al = di
		X = aW
		Y = aL
		Z = aM
		aa = c
		ab = cp
		ac = aY
		ad = i
		ae = e
		af = g
		ag = dh
		ah = aV
		goto c
	}
	gR = di
	an = aW
	ar = aL
	ao = aM
	ap = cp
	S = aY
	j = dh
	k = aV
R:
	jB = m.G1
	if jB != 0 {
		goto S
	}
	ai = ar - 7
T:
	jC = m.G1
	if jC == 0 {
		goto U
	}
	T = ar
V:
	jE = m.G1
	if jE == 0 {
		goto W
	}
	dj = ai
	aZ = an
	a0 = ao
	bu = ap
X:
	jF = m.G1
	if jF == 0 {
		goto Y
	}
	cq = dj
	dl = S
Z:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(i == 3) != 0 {
		goto aa
	}
	eO = aZ
ab:
	jL = m.G1
	if jL == 0 {
		goto ac
	}
ad:
	eP = cq
	dm = eO
	eQ = dl
ae:
	jM = m.G1
	if jM == 0 {
		goto af
	}
	eR = eP
	eS = dm
	eT = a0
	eU = bu
	cr = eQ
ag:
	jO = m.G1
	if jO == 0 {
		goto ah
	}
	dn = eR
	a1 = eS
	a2 = eT
	bv = eU
ai:
	jP = m.G1
	if jP == 0 {
		goto aj
	}
	cs = dn
	dp = cr
ak:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(i == 4) != 0 {
		goto al
	}
	eW = a1
am:
	jV = m.G1
	if jV == 0 {
		goto an
	}
ao:
	g2 = cs
	eX = eW
	eY = dp
ap:
	jW = m.G1
	if jW == 0 {
		goto aq
	}
	e0 = g2
	e1 = eX
	g4 = T
	e2 = a2
	e3 = bv
	ct = eY
ar:
	jY = m.G1
	if jY == 0 {
		goto as
	}
	dr = e0
	a3 = e1
	bw = g4
	a4 = e2
	bx = e3
at:
	jZ = m.G1
	if jZ == 0 {
		goto au
	}
	cu = dr
	dt = ct
av:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(i == 5) != 0 {
		goto aw
	}
	e5 = a3
ax:
	j5 = m.G1
	if j5 == 0 {
		goto ay
	}
az:
	e6 = cu
	du = e5
	e7 = dt
aA:
	j6 = m.G1
	if j6 == 0 {
		goto aB
	}
	e8 = e6
	e9 = du
	ha = bw
	fa = a4
	fb = bx
	cv = e7
aC:
	j8 = m.G1
	if j8 == 0 {
		goto aD
	}
	dw = e8
	a5 = e9
	by = ha
	a6 = fa
	bz = fb
aE:
	j9 = m.G1
	if j9 == 0 {
		goto aF
	}
	cw = dw
	dy = cv
aG:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(i == 6) != 0 {
		goto aH
	}
	fd = a5
aI:
	kf = m.G1
	if kf == 0 {
		goto aJ
	}
aK:
	fe = cw
	dz = fd
	ff = dy
aL:
	kg = m.G1
	if kg == 0 {
		goto aM
	}
	fg = fe
	fh = dz
	hg = by
	fi = a6
	fj = bz
	cx = ff
aN:
	ki = m.G1
	if ki == 0 {
		goto aO
	}
	dB = fg
	a7 = fh
	bA = hg
	a8 = fi
	bB = fj
aP:
	kj = m.G1
	if kj == 0 {
		goto aQ
	}
	cy = dB
	dD = cx
aR:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(i == 7) != 0 {
		goto aS
	}
	fl = a7
aT:
	kp = m.G1
	if kp == 0 {
		goto aU
	}
aV:
	fm = cy
	dE = fl
	fn = dD
aW:
	kq = m.G1
	if kq == 0 {
		goto aX
	}
	dF = fm
	dG = dE
	hm = bA
	dH = a8
	dI = bB
	bC = fn
aY:
	ks = m.G1
	if ks == 0 {
		goto aZ
	}
	U = hm
a0:
	ku = m.G1
	if ku == 0 {
		goto a1
	}
	dJ = dF
	a9 = dG
	ba = dH
	bD = dI
a2:
	kv = m.G1
	if kv == 0 {
		goto a3
	}
	cz = dJ
	dL = bC
a4:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(i == 8) != 0 {
		goto a5
	}
	fp = a9
a6:
	kB = m.G1
	if kB == 0 {
		goto a7
	}
a8:
	fq = cz
	dM = fp
	fr = dL
a9:
	kC = m.G1
	if kC == 0 {
		goto ba
	}
	fs = fq
	ft = dM
	fu = ba
	fv = bD
	cA = fr
bb:
	kE = m.G1
	if kE == 0 {
		goto bc
	}
	dN = fs
	bb = ft
	bc = fu
	bE = fv
bd:
	kF = m.G1
	if kF == 0 {
		goto be
	}
	cB = dN
	dP = cA
bf:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(i == 9) != 0 {
		goto bg
	}
	fx = bb
bh:
	kL = m.G1
	if kL == 0 {
		goto bi
	}
bj:
	hx = cB
	fy = fx
	fz = dP
bk:
	kM = m.G1
	if kM == 0 {
		goto bl
	}
	ay = d
	bF = f
	bG = h
	fB = hx
	fC = fy
	hz = U
	fD = bc
	az = c
	fE = bE
	cC = fz
	bH = i
	bI = e
	bJ = g
	bK = j
	bL = k
bm:
	kO = m.G1
	if kO == 0 {
		goto bn
	}
	dR = fB
	bd = fC
	bM = hz
	be = fD
	bN = fE
bo:
	kP = m.G1
	if kP == 0 {
		goto bp
	}
	cD = dR
	dT = cC
bq:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(bH == 10) != 0 {
		goto br
	}
	fG = bd
bs:
	kV = m.G1
	if kV == 0 {
		goto bt
	}
bu:
	fH = cD
	dU = fG
	fI = dT
bv:
	kW = m.G1
	if kW == 0 {
		goto bw
	}
	aA = ay
	bO = bF
	bP = bG
	fJ = fH
	fK = dU
	hF = bM
	fL = be
	aB = az
	fM = bN
	cE = fI
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
bx:
	kY = m.G1
	if kY == 0 {
		goto by
	}
	dW = fJ
	bf = fK
	bV = hF
	bg = fL
	bW = fM
bz:
	kZ = m.G1
	if kZ == 0 {
		goto bA
	}
	cF = dW
	dY = cE
bB:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(bQ == 11) != 0 {
		goto bC
	}
	fO = bf
bD:
	k5 = m.G1
	if k5 == 0 {
		goto bE
	}
bF:
	fP = cF
	dZ = fO
	fQ = dY
bG:
	k6 = m.G1
	if k6 == 0 {
		goto bH
	}
	aC = aA
	bX = bO
	bY = bP
	fR = fP
	fS = dZ
	hL = bV
	fT = bg
	aD = aB
	fU = bW
	cG = fQ
	bZ = bQ
	b0 = bR
	b1 = bS
	b2 = bT
	b3 = bU
bI:
	k8 = m.G1
	if k8 == 0 {
		goto bJ
	}
	d1 = fR
	bh = fS
	b4 = hL
	bi = fT
	b5 = fU
bK:
	k9 = m.G1
	if k9 == 0 {
		goto bL
	}
	cH = d1
	d3 = cG
bM:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(bZ == 12) != 0 {
		goto bN
	}
	fW = bh
bO:
	lf = m.G1
	if lf == 0 {
		goto bP
	}
bQ:
	fX = cH
	d4 = fW
	fY = d3
bR:
	lg = m.G1
	if lg == 0 {
		goto bS
	}
	aj = aC
	av = bX
	au = bY
	fZ = fX
	f0 = d4
	b6 = b4
	cI = bi
	ak = aD
	aN = b5
	aE = fY
	aF = bZ
	aw = b0
	ax = b1
	aG = b2
	aH = b3
bT:
	li = m.G1
	if li == 0 {
		goto bU
	}
	d7 = fZ
	cJ = f0
	bk = b6
	aO = cI
bV:
	lj = m.G1
	if lj == 0 {
		goto bW
	}
	cK = d7
	d9 = aN
bX:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(aF == 13) != 0 {
		goto bY
	}
	f6 = bk
bZ:
	lp = m.G1
	if lp == 0 {
		goto b0
	}
b1:
	hX = cK
	f7 = f6
	hY = d9
b2:
	lq = m.G1
	if lq == 0 {
		goto b3
	}
	h0 = hX
b4:
	cL = h0
	cM = cJ
	cN = f7
	ea = aO
	bl = hY
d:
	ls = m.G1
	if ls == 0 {
		goto b5
	}
	ec = cL
	b7 = cM
	bm = cN
	aI = ea
b6:
	lt = m.G1
	if lt == 0 {
		goto b7
	}
	cO = ec
	ee = bl
b8:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(aF == 14) != 0 {
		goto b9
	}
	ga = bm
ca:
	lz = m.G1
	if lz == 0 {
		goto cb
	}
cc:
	gb = cO
	ef = ga
	gc = ee
cd:
	lA = m.G1
	if lA == 0 {
		goto ce
	}
	aJ = aj
	b8 = av
	b9 = au
	gd = gb
	ge = b7
	h5 = ef
	gf = aI
	aK = ak
	gg = gc
	cP = aE
	ca = aF
	cb = aw
	cc = ax
	cd = aG
	ce = aH
cf:
	lC = m.G1
	if lC == 0 {
		goto cg
	}
	eh = gd
	bn = ge
	cf = h5
	bo = gf
	cg = gg
ch:
	lD = m.G1
	if lD == 0 {
		goto ci
	}
	cQ = eh
	ej = cP
cj:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(ca == 15) != 0 {
		goto ck
	}
	gi = bn
cl:
	lJ = m.G1
	if lJ == 0 {
		goto cm
	}
cn:
	gj = cQ
	ek = gi
	gk = ej
co:
	lK = m.G1
	if lK == 0 {
		goto cp
	}
	aP = aJ
	cR = b8
	cS = b9
	gl = gj
	gm = ek
	ch = cf
	ib = bo
	aQ = aK
	gn = cg
	cT = gk
	cU = ca
	cV = cb
	cW = cc
	cX = cd
	cY = ce
cq:
	lM = m.G1
	if lM == 0 {
		goto cr
	}
	em = gl
	bp = gm
	aR = ib
	cZ = gn
cs:
	lN = m.G1
	if lN == 0 {
		goto ct
	}
	c0 = em
	eo = cT
cu:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(cU == 16) != 0 {
		goto cv
	}
	gr = bp
cw:
	lT = m.G1
	if lT == 0 {
		goto cx
	}
cy:
	ih = c0
	gs = gr
	ii = eo
cz:
	lU = m.G1
	if lU == 0 {
		goto cA
	}
cB:
	V = aP
	W = cR
	B = cS
	al = ih
	X = gs
	Y = ch
	Z = aR
	aa = aQ
	ab = cZ
	ac = ii
	ad = cU
	ae = cV
	af = cW
	ag = cX
	ah = cY
c:
	lV = m.G1
	if lV == 0 {
		goto cC
	}
	ik = al
	il = af
cD:
	im = V
	in = W
	io = B
	ip = ik
	iq = X
	ir = Y
	is = Z
	it = aa
	iu = ab
	iv = ac
	iw = ad
	ix = ae
	iy = il
	iz = ag
	iA = ah
cE:
	lW = m.G1
	if lW == 0 {
		goto cF
	}
	l = im
	n = in
	o = io
	p = ip
	q = iq
	r = ir
	s = is
	t = it
	u = iu
	v = iv
	w = iw
	x = ix
	y = iy
	z = iz
	A = iA
a:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(w == 17) != 0 {
		goto cG
	}
cH:
	mw = m.G1
	if mw == 0 {
		goto cI
	}
	m.StepsLeft = b
	return
g:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 56
	iL = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(am)))
	iN = *(*int32)(unsafe.Add(a, uint32(am)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(am)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(am)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(am)+20))
	iR = *(*int32)(unsafe.Add(a, uint32(am)+24))
	iS = *(*int32)(unsafe.Add(a, uint32(am)+28))
	iT = *(*int32)(unsafe.Add(a, uint32(am)+32))
	iU = *(*int32)(unsafe.Add(a, uint32(am)+36))
	iV = *(*int32)(unsafe.Add(a, uint32(am)+40))
	iW = *(*int32)(unsafe.Add(a, uint32(am)+44))
	iX = *(*int32)(unsafe.Add(a, uint32(am)+48))
	iY = *(*int32)(unsafe.Add(a, uint32(am)+52))
	iZ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c1 = iM
	eq = iZ
	c2 = iN
	gu = iP
	er = iQ
	es = iR
	et = iS
	eu = iT
	ev = iU
	ew = iV
	ex = iO
	ey = iW
	ez = iX
	eA = iY
	goto h
b:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = R
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = C
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(aq)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = Q
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 56
	m.StepsLeft = b
	return
i:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	eB = i6
	goto j
k:
	c3 = gu
	goto l
m:
	if c3 != 0 {
		im = c1
		in = eq
		io = c2
		ip = c3
		iq = er
		ir = es
		is = et
		it = eu
		iu = ev
		iv = ew
		iw = eB
		ix = ex
		iy = ey
		iz = ez
		iA = eA
		goto cE
	}
	gv = c1 + 8
	gw = 0
	goto n
p:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	c5 = base.B2i32(uint32(gz) < 7)
	at = gz
	goto q
r:
	if c5 != 0 {
		eC = c5
		goto e
	}
	jb = base.B2i32(126 < uint32(at))
	if 126 < uint32(at) {
		eC = jb
		goto e
	}
	gA = base.B2i32(17 < uint32((at-14)&255))
	if 17 < uint32((at-14)&255) {
		gR = gA
		an = c4
		ar = at
		ao = ci
		ap = cj
		S = ck
		j = cl
		k = aS
		goto R
	}
	eC = gA
e:
	c6 = eC
	goto s
t:
	if e != 0 {
		eH = c6
		gI = c4
		aL = at
		eI = ci
		eJ = cj
		eK = ck
		cn = cl
		aV = aS
		goto D
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 4294967292 <= uint32(c7) {
		l = d
		n = f
		o = h
		p = c6
		q = c7
		r = at
		s = ci
		t = c
		u = cj
		v = ck
		w = i
		x = e
		y = g
		z = cl
		A = aS
		goto a
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(at&15)+uint32(_consts[77]))))
	eD = 4
	je = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(eD)%32)))+uint32(_consts[77]))))
	gB = d + eD
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = c7 + eD
	c8 = base.B2i32(uint32(gC) < uint32(gD))
	bq = c7
	aT = gC
	aU = gD
	br = jd
	bs = je
	bt = gB
	goto u
v:
	if c8 == 0 {
		goto cJ
	}
	gE = 1
	if uint32(aT) <= uint32(gE) {
		goto cK
	}
	gF = aT
cL:
	c9 = gF
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c9 < 0 {
		l = d
		n = f
		o = h
		p = c9
		q = bq
		r = aT
		s = aU
		t = c
		u = br
		v = bs
		w = i
		x = e
		y = g
		z = bt
		A = aS
		goto a
	}
	eE = c9 << 1
	if uint32(eE) < uint32(aU) {
		c9 = eE
		goto cM
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = eE
	da = jh
	goto w
cJ:
	jg = *(*int32)(unsafe.Add(a, uint32(c)))
	gH = c8
	db = jg
	eG = aS
	goto B
cK:
	gF = gE
	goto cL
x:
	m.StepsLeft = b - 1
	jj = Fn4501(m, da, cm, aT)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		C = d
		D = f
		E = h
		F = cm
		G = bq
		H = aT
		I = aU
		J = c
		K = br
		L = bs
		N = e
		O = g
		P = bt
		Q = da
		R = 0
		goto b
	}
	eF = jj
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cm
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	dc = bq + db
	*(*uint8)(unsafe.Add(a, uint32(dc)+3)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(dc)+2)) = uint8(bs)
	jn = 30812
	*(*uint16)(unsafe.Add(a, uint32(dc))) = uint16(jn)
	V = d
	W = f
	B = h
	al = dc
	X = bq
	Y = db
	Z = aU
	aa = c
	ab = br
	ac = bs
	ad = i
	ae = e
	af = g
	ag = bt
	ah = eG
	goto c
E:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 4294967294 <= uint32(dd) {
		l = d
		n = f
		o = h
		p = eH
		q = dd
		r = aL
		s = eI
		t = c
		u = eJ
		v = eK
		w = i
		x = e
		y = g
		z = cn
		A = aV
		goto a
	}
	gJ = dd + 2
	gK = d + 4
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	de = base.B2i32(uint32(gL) < uint32(gJ))
	aW = dd
	aM = gJ
	aX = gL
	aY = gK
	goto F
G:
	if de == 0 {
		goto cN
	}
	gM = 1
	if uint32(aX) <= uint32(gM) {
		goto cO
	}
	gN = aX
cP:
	df = gN
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if df < 0 {
		l = d
		n = f
		o = h
		p = df
		q = aW
		r = aL
		s = aM
		t = c
		u = aX
		v = aY
		w = i
		x = e
		y = g
		z = cn
		A = aV
		goto a
	}
	eL = df << 1
	if uint32(eL) < uint32(aM) {
		df = eL
		goto cQ
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)))
	co = eL
	dg = jr
	goto H
cN:
	jq = *(*int32)(unsafe.Add(a, uint32(c)))
	gP = de
	cp = jq
	dh = cn
	goto M
cO:
	gN = gM
	goto cP
I:
	m.StepsLeft = b - 1
	jt = Fn4501(m, dg, co, aX)
	a = m.M
	b = m.StepsLeft
	gO = 1
	ju = m.G1
	if ju == gO {
		C = d
		D = f
		E = h
		F = co
		G = aW
		H = aL
		I = aM
		J = c
		K = aX
		L = aY
		N = e
		O = g
		P = dg
		Q = aV
		R = gO
		goto b
	}
	eM = jt
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(aY))) = co
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	gQ = aW + cp
	jx = 30044
	*(*uint16)(unsafe.Add(a, uint32(gQ))) = uint16(jx)
	di = gQ
	goto O
P:
	m.StepsLeft = b - 1
	Fn9080(m, d, aL, 4)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		C = d
		D = f
		E = h
		F = di
		G = aW
		H = aL
		I = aM
		J = c
		K = cp
		L = aY
		N = e
		O = g
		P = dh
		Q = aV
		R = 2
		goto b
	}
	goto Q
S:
	ai = gR
	goto T
U:
	switch ai {
	case 0:
	case 1:
		e0 = ai
		e1 = an
		g4 = ar
		e2 = ao
		e3 = ap
		ct = S
		goto ar
	case 2:
		e8 = ai
		e9 = an
		ha = ar
		fa = ao
		fb = ap
		cv = S
		goto aC
	case 3:
		fg = ai
		fh = an
		hg = ar
		fi = ao
		fj = ap
		cx = S
		goto aN
	case 4:
		dF = ai
		dG = an
		hm = ar
		dH = ao
		dI = ap
		bC = S
		goto aY
	case 5:
		ay = d
		bF = f
		bG = h
		fB = ai
		fC = an
		hz = ar
		fD = ao
		az = c
		fE = ap
		cC = S
		bH = i
		bI = e
		bJ = g
		bK = j
		bL = k
		goto bm
	case 6:
		aA = d
		bO = f
		bP = h
		fJ = ai
		fK = an
		hF = ar
		fL = ao
		aB = c
		fM = ap
		cE = S
		bQ = i
		bR = e
		bS = g
		bT = j
		bU = k
		goto bx
	default:
		aP = d
		cR = f
		cS = h
		gl = ai
		gm = an
		ch = ar
		ib = ao
		aQ = c
		gn = ap
		cT = S
		cU = i
		cV = e
		cW = g
		cX = j
		cY = k
		goto cq
	case 27:
		aC = d
		bX = f
		bY = h
		fR = ai
		fS = an
		hL = ar
		fT = ao
		aD = c
		fU = ap
		cG = S
		bZ = i
		b0 = e
		b1 = g
		b2 = j
		b3 = k
		goto bI
	case 28:
		aj = d
		av = f
		au = h
		fZ = ai
		f0 = an
		b6 = ar
		cI = ao
		ak = c
		aN = ap
		aE = S
		aF = i
		aw = e
		ax = g
		aG = j
		aH = k
		goto bT
	case 85:
		aJ = d
		b8 = f
		b9 = h
		gd = ai
		ge = an
		h5 = ar
		gf = ao
		aK = c
		gg = ap
		cP = S
		ca = i
		cb = e
		cc = g
		cd = j
		ce = k
		goto cf
	}
	jD = *(*int32)(unsafe.Add(a, uint32(d)))
	T = jD
	goto V
W:
	if e != 0 {
		eR = ai
		eS = an
		eT = ao
		eU = ap
		cr = S
		goto ag
	}
	if 4294967294 <= uint32(T) {
		l = d
		n = f
		o = h
		p = ai
		q = an
		r = T
		s = ao
		t = c
		u = ap
		v = S
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	gS = d + 4
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = T + 2
	dj = base.B2i32(uint32(gT) < uint32(gU))
	aZ = gT
	a0 = gU
	bu = gS
	goto X
Y:
	if dj == 0 {
		goto cR
	}
	gV = 1
	if uint32(aZ) <= uint32(gV) {
		goto cS
	}
	gW = aZ
cT:
	dk = gW
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk < 0 {
		l = d
		n = f
		o = h
		p = dk
		q = aZ
		r = T
		s = a0
		t = c
		u = bu
		v = S
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	eN = dk << 1
	if uint32(eN) < uint32(a0) {
		dk = eN
		goto cU
	}
	jH = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = eN
	dl = jH
	goto Z
cR:
	jG = *(*int32)(unsafe.Add(a, uint32(c)))
	eP = dj
	dm = jG
	eQ = S
	goto ae
cS:
	gW = gV
	goto cT
aa:
	m.StepsLeft = b - 1
	jJ = Fn4501(m, dl, cq, aZ)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		C = d
		D = f
		E = h
		F = cq
		G = aZ
		H = T
		I = a0
		J = c
		K = bu
		L = dl
		N = e
		O = g
		P = j
		Q = k
		R = 3
		goto b
	}
	eO = jJ
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq
	*(*int32)(unsafe.Add(a, uint32(c))) = eO
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	jN = 24924
	*(*uint16)(unsafe.Add(a, uint32(dm+T))) = uint16(jN)
	V = d
	W = f
	B = h
	al = eP
	X = dm
	Y = T
	Z = a0
	aa = c
	ab = bu
	ac = eQ
	ad = i
	ae = e
	af = g
	ag = j
	ah = k
	goto c
ah:
	if 4294967290 <= uint32(T) {
		l = d
		n = f
		o = h
		p = eR
		q = eS
		r = T
		s = eT
		t = c
		u = eU
		v = cr
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	gX = d + 4
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = T + 6
	dn = base.B2i32(uint32(gY) < uint32(gZ))
	a1 = gY
	a2 = gZ
	bv = gX
	goto ai
aj:
	if dn == 0 {
		goto cV
	}
	g0 = 1
	if uint32(a1) <= uint32(g0) {
		goto cW
	}
	g1 = a1
cX:
	do = g1
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if do < 0 {
		l = d
		n = f
		o = h
		p = do
		q = a1
		r = T
		s = a2
		t = c
		u = bv
		v = cr
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	eV = do << 1
	if uint32(eV) < uint32(a2) {
		do = eV
		goto cY
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = eV
	dp = jR
	goto ak
cV:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)))
	g2 = dn
	eX = jQ
	eY = cr
	goto ap
cW:
	g1 = g0
	goto cX
al:
	m.StepsLeft = b - 1
	jT = Fn4501(m, dp, cs, a1)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		C = d
		D = f
		E = h
		F = cs
		G = a1
		H = T
		I = a2
		J = c
		K = bv
		L = dp
		N = e
		O = g
		P = j
		Q = k
		R = 4
		goto b
	}
	eW = jT
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cs
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	eZ = eX + T
	jX = int32(*(*uint16)(unsafe.Add(a, _consts[78])))
	*(*uint16)(unsafe.Add(a, uint32(eZ)+4)) = uint16(jX)
	g3 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = g3
	V = d
	W = f
	B = h
	al = eZ
	X = g3
	Y = T
	Z = a2
	aa = c
	ab = bv
	ac = eY
	ad = i
	ae = e
	af = g
	ag = j
	ah = k
	goto c
as:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 4294967294 <= uint32(dq) {
		l = d
		n = f
		o = h
		p = e0
		q = e1
		r = dq
		s = e2
		t = c
		u = e3
		v = ct
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	g5 = d + 4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = dq + 2
	dr = base.B2i32(uint32(g6) < uint32(g7))
	a3 = g6
	bw = dq
	a4 = g7
	bx = g5
	goto at
au:
	if dr == 0 {
		goto cZ
	}
	g8 = 1
	if uint32(a3) <= uint32(g8) {
		goto c0
	}
	g9 = a3
c1:
	ds = g9
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ds < 0 {
		l = d
		n = f
		o = h
		p = ds
		q = a3
		r = bw
		s = a4
		t = c
		u = bx
		v = ct
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	e4 = ds << 1
	if uint32(e4) < uint32(a4) {
		ds = e4
		goto c2
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = e4
	dt = j1
	goto av
cZ:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)))
	e6 = dr
	du = j0
	e7 = ct
	goto aA
c0:
	g9 = g8
	goto c1
aw:
	m.StepsLeft = b - 1
	j3 = Fn4501(m, dt, cu, a3)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		C = d
		D = f
		E = h
		F = cu
		G = a3
		H = bw
		I = a4
		J = c
		K = bx
		L = dt
		N = e
		O = g
		P = j
		Q = k
		R = 5
		goto b
	}
	e5 = j3
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(bx))) = cu
	*(*int32)(unsafe.Add(a, uint32(c))) = e5
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	j7 = 25180
	*(*uint16)(unsafe.Add(a, uint32(du+bw))) = uint16(j7)
	V = d
	W = f
	B = h
	al = e6
	X = du
	Y = bw
	Z = a4
	aa = c
	ab = bx
	ac = e7
	ad = i
	ae = e
	af = g
	ag = j
	ah = k
	goto c
aD:
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 4294967294 <= uint32(dv) {
		l = d
		n = f
		o = h
		p = e8
		q = e9
		r = dv
		s = fa
		t = c
		u = fb
		v = cv
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	hb = d + 4
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = dv + 2
	dw = base.B2i32(uint32(hc) < uint32(hd))
	a5 = hc
	by = dv
	a6 = hd
	bz = hb
	goto aE
aF:
	if dw == 0 {
		goto c3
	}
	he = 1
	if uint32(a5) <= uint32(he) {
		goto c4
	}
	hf = a5
c5:
	dx = hf
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dx < 0 {
		l = d
		n = f
		o = h
		p = dx
		q = a5
		r = by
		s = a6
		t = c
		u = bz
		v = cv
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	fc = dx << 1
	if uint32(fc) < uint32(a6) {
		dx = fc
		goto c6
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = fc
	dy = kb
	goto aG
c3:
	ka = *(*int32)(unsafe.Add(a, uint32(c)))
	fe = dw
	dz = ka
	ff = cv
	goto aL
c4:
	hf = he
	goto c5
aH:
	m.StepsLeft = b - 1
	kd = Fn4501(m, dy, cw, a5)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		C = d
		D = f
		E = h
		F = cw
		G = a5
		H = by
		I = a6
		J = c
		K = bz
		L = dy
		N = e
		O = g
		P = j
		Q = k
		R = 6
		goto b
	}
	fd = kd
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(bz))) = cw
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	kh = 29788
	*(*uint16)(unsafe.Add(a, uint32(dz+by))) = uint16(kh)
	V = d
	W = f
	B = h
	al = fe
	X = dz
	Y = by
	Z = a6
	aa = c
	ab = bz
	ac = ff
	ad = i
	ae = e
	af = g
	ag = j
	ah = k
	goto c
aO:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 4294967294 <= uint32(dA) {
		l = d
		n = f
		o = h
		p = fg
		q = fh
		r = dA
		s = fi
		t = c
		u = fj
		v = cx
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	hh = d + 4
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = dA + 2
	dB = base.B2i32(uint32(hi) < uint32(hj))
	a7 = hi
	bA = dA
	a8 = hj
	bB = hh
	goto aP
aQ:
	if dB == 0 {
		goto c7
	}
	hk = 1
	if uint32(a7) <= uint32(hk) {
		goto c8
	}
	hl = a7
c9:
	dC = hl
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dC < 0 {
		l = d
		n = f
		o = h
		p = dC
		q = a7
		r = bA
		s = a8
		t = c
		u = bB
		v = cx
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	fk = dC << 1
	if uint32(fk) < uint32(a8) {
		dC = fk
		goto da
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = fk
	dD = kl
	goto aR
c7:
	kk = *(*int32)(unsafe.Add(a, uint32(c)))
	fm = dB
	dE = kk
	fn = cx
	goto aW
c8:
	hl = hk
	goto c9
aS:
	m.StepsLeft = b - 1
	kn = Fn4501(m, dD, cy, a7)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		C = d
		D = f
		E = h
		F = cy
		G = a7
		H = bA
		I = a8
		J = c
		K = bB
		L = dD
		N = e
		O = g
		P = j
		Q = k
		R = 7
		goto b
	}
	fl = kn
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(bB))) = cy
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	kr = 28252
	*(*uint16)(unsafe.Add(a, uint32(dE+bA))) = uint16(kr)
	V = d
	W = f
	B = h
	al = fm
	X = dE
	Y = bA
	Z = a8
	aa = c
	ab = bB
	ac = fn
	ad = i
	ae = e
	af = g
	ag = j
	ah = k
	goto c
aZ:
	kt = *(*int32)(unsafe.Add(a, uint32(d)))
	U = kt
	goto a0
a1:
	if e != 0 {
		fs = dF
		ft = dG
		fu = dH
		fv = dI
		cA = bC
		goto bb
	}
	if 4294967294 <= uint32(U) {
		l = d
		n = f
		o = h
		p = dF
		q = dG
		r = U
		s = dH
		t = c
		u = dI
		v = bC
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	hn = d + 4
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = U + 2
	dJ = base.B2i32(uint32(ho) < uint32(hp))
	a9 = ho
	ba = hp
	bD = hn
	goto a2
a3:
	if dJ == 0 {
		goto db
	}
	hq = 1
	if uint32(a9) <= uint32(hq) {
		goto dc
	}
	hr = a9
dd:
	dK = hr
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dK < 0 {
		l = d
		n = f
		o = h
		p = dK
		q = a9
		r = U
		s = ba
		t = c
		u = bD
		v = bC
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	fo = dK << 1
	if uint32(fo) < uint32(ba) {
		dK = fo
		goto de
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = fo
	dL = kx
	goto a4
db:
	kw = *(*int32)(unsafe.Add(a, uint32(c)))
	fq = dJ
	dM = kw
	fr = bC
	goto a9
dc:
	hr = hq
	goto dd
a5:
	m.StepsLeft = b - 1
	kz = Fn4501(m, dL, cz, a9)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		C = d
		D = f
		E = h
		F = cz
		G = a9
		H = U
		I = ba
		J = c
		K = bD
		L = dL
		N = e
		O = g
		P = j
		Q = k
		R = 8
		goto b
	}
	fp = kz
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cz
	*(*int32)(unsafe.Add(a, uint32(c))) = fp
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	kD = 30300
	*(*uint16)(unsafe.Add(a, uint32(dM+U))) = uint16(kD)
	V = d
	W = f
	B = h
	al = fq
	X = dM
	Y = U
	Z = ba
	aa = c
	ab = bD
	ac = fr
	ad = i
	ae = e
	af = g
	ag = j
	ah = k
	goto c
bc:
	if 4294967290 <= uint32(U) {
		l = d
		n = f
		o = h
		p = fs
		q = ft
		r = U
		s = fu
		t = c
		u = fv
		v = cA
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	hs = d + 4
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = U + 6
	dN = base.B2i32(uint32(ht) < uint32(hu))
	bb = ht
	bc = hu
	bE = hs
	goto bd
be:
	if dN == 0 {
		goto df
	}
	hv = 1
	if uint32(bb) <= uint32(hv) {
		goto dg
	}
	hw = bb
dh:
	dO = hw
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO < 0 {
		l = d
		n = f
		o = h
		p = dO
		q = bb
		r = U
		s = bc
		t = c
		u = bE
		v = cA
		w = i
		x = e
		y = g
		z = j
		A = k
		goto a
	}
	fw = dO << 1
	if uint32(fw) < uint32(bc) {
		dO = fw
		goto di
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = fw
	dP = kH
	goto bf
df:
	kG = *(*int32)(unsafe.Add(a, uint32(c)))
	hx = dN
	fy = kG
	fz = cA
	goto bk
dg:
	hw = hv
	goto dh
bg:
	m.StepsLeft = b - 1
	kJ = Fn4501(m, dP, cB, bb)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		C = d
		D = f
		E = h
		F = cB
		G = bb
		H = U
		I = bc
		J = c
		K = bE
		L = dP
		N = e
		O = g
		P = j
		Q = k
		R = 9
		goto b
	}
	fx = kJ
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(bE))) = cB
	*(*int32)(unsafe.Add(a, uint32(c))) = fx
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	fA = fy + U
	kN = int32(*(*uint16)(unsafe.Add(a, _consts[80])))
	*(*uint16)(unsafe.Add(a, uint32(fA)+4)) = uint16(kN)
	hy = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(fA))) = hy
	V = d
	W = f
	B = h
	al = fA
	X = hy
	Y = U
	Z = bc
	aa = c
	ab = bE
	ac = fz
	ad = i
	ae = e
	af = g
	ag = j
	ah = k
	goto c
bn:
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 4294967294 <= uint32(dQ) {
		l = ay
		n = bF
		o = bG
		p = fB
		q = fC
		r = dQ
		s = fD
		t = az
		u = fE
		v = cC
		w = bH
		x = bI
		y = bJ
		z = bK
		A = bL
		goto a
	}
	hA = ay + 4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = dQ + 2
	dR = base.B2i32(uint32(hB) < uint32(hC))
	bd = hB
	bM = dQ
	be = hC
	bN = hA
	goto bo
bp:
	if dR == 0 {
		goto dj
	}
	hD = 1
	if uint32(bd) <= uint32(hD) {
		goto dk
	}
	hE = bd
dl:
	dS = hE
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dS < 0 {
		l = ay
		n = bF
		o = bG
		p = dS
		q = bd
		r = bM
		s = be
		t = az
		u = bN
		v = cC
		w = bH
		x = bI
		y = bJ
		z = bK
		A = bL
		goto a
	}
	fF = dS << 1
	if uint32(fF) < uint32(be) {
		dS = fF
		goto dm
	}
	kR = *(*int32)(unsafe.Add(a, uint32(az)))
	cD = fF
	dT = kR
	goto bq
dj:
	kQ = *(*int32)(unsafe.Add(a, uint32(az)))
	fH = dR
	dU = kQ
	fI = cC
	goto bv
dk:
	hE = hD
	goto dl
br:
	m.StepsLeft = b - 1
	kT = Fn4501(m, dT, cD, bd)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		C = ay
		D = bF
		E = bG
		F = cD
		G = bd
		H = bM
		I = be
		J = az
		K = bN
		L = dT
		N = bI
		O = bJ
		P = bK
		Q = bL
		R = 10
		goto b
	}
	fG = kT
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(bN))) = cD
	*(*int32)(unsafe.Add(a, uint32(az))) = fG
	goto bu
bw:
	*(*int32)(unsafe.Add(a, uint32(ay))) = be
	kX = 26204
	*(*uint16)(unsafe.Add(a, uint32(dU+bM))) = uint16(kX)
	V = ay
	W = bF
	B = bG
	al = fH
	X = dU
	Y = bM
	Z = be
	aa = az
	ab = bN
	ac = fI
	ad = bH
	ae = bI
	af = bJ
	ag = bK
	ah = bL
	goto c
by:
	dV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 4294967294 <= uint32(dV) {
		l = aA
		n = bO
		o = bP
		p = fJ
		q = fK
		r = dV
		s = fL
		t = aB
		u = fM
		v = cE
		w = bQ
		x = bR
		y = bS
		z = bT
		A = bU
		goto a
	}
	hG = aA + 4
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = dV + 2
	dW = base.B2i32(uint32(hH) < uint32(hI))
	bf = hH
	bV = dV
	bg = hI
	bW = hG
	goto bz
bA:
	if dW == 0 {
		goto dn
	}
	hJ = 1
	if uint32(bf) <= uint32(hJ) {
		goto do
	}
	hK = bf
dp:
	dX = hK
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dX < 0 {
		l = aA
		n = bO
		o = bP
		p = dX
		q = bf
		r = bV
		s = bg
		t = aB
		u = bW
		v = cE
		w = bQ
		x = bR
		y = bS
		z = bT
		A = bU
		goto a
	}
	fN = dX << 1
	if uint32(fN) < uint32(bg) {
		dX = fN
		goto dq
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	cF = fN
	dY = k1
	goto bB
dn:
	k0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	fP = dW
	dZ = k0
	fQ = cE
	goto bG
do:
	hK = hJ
	goto dp
bC:
	m.StepsLeft = b - 1
	k3 = Fn4501(m, dY, cF, bf)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		C = aA
		D = bO
		E = bP
		F = cF
		G = bf
		H = bV
		I = bg
		J = aB
		K = bW
		L = dY
		N = bR
		O = bS
		P = bT
		Q = bU
		R = 11
		goto b
	}
	fO = k3
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(bW))) = cF
	*(*int32)(unsafe.Add(a, uint32(aB))) = fO
	goto bF
bH:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bg
	k7 = 29276
	*(*uint16)(unsafe.Add(a, uint32(dZ+bV))) = uint16(k7)
	V = aA
	W = bO
	B = bP
	al = fP
	X = dZ
	Y = bV
	Z = bg
	aa = aB
	ab = bW
	ac = fQ
	ad = bQ
	ae = bR
	af = bS
	ag = bT
	ah = bU
	goto c
bJ:
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 4294967294 <= uint32(d0) {
		l = aC
		n = bX
		o = bY
		p = fR
		q = fS
		r = d0
		s = fT
		t = aD
		u = fU
		v = cG
		w = bZ
		x = b0
		y = b1
		z = b2
		A = b3
		goto a
	}
	hM = aC + 4
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = d0 + 2
	d1 = base.B2i32(uint32(hN) < uint32(hO))
	bh = hN
	b4 = d0
	bi = hO
	b5 = hM
	goto bK
bL:
	if d1 == 0 {
		goto dr
	}
	hP = 1
	if uint32(bh) <= uint32(hP) {
		goto ds
	}
	hQ = bh
dt:
	d2 = hQ
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d2 < 0 {
		l = aC
		n = bX
		o = bY
		p = d2
		q = bh
		r = b4
		s = bi
		t = aD
		u = b5
		v = cG
		w = bZ
		x = b0
		y = b1
		z = b2
		A = b3
		goto a
	}
	fV = d2 << 1
	if uint32(fV) < uint32(bi) {
		d2 = fV
		goto du
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aD)))
	cH = fV
	d3 = lb
	goto bM
dr:
	la = *(*int32)(unsafe.Add(a, uint32(aD)))
	fX = d1
	d4 = la
	fY = cG
	goto bR
ds:
	hQ = hP
	goto dt
bN:
	m.StepsLeft = b - 1
	ld = Fn4501(m, d3, cH, bh)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		C = aC
		D = bX
		E = bY
		F = cH
		G = bh
		H = b4
		I = bi
		J = aD
		K = b5
		L = d3
		N = b0
		O = b1
		P = b2
		Q = b3
		R = 12
		goto b
	}
	fW = ld
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b5))) = cH
	*(*int32)(unsafe.Add(a, uint32(aD))) = fW
	goto bQ
bS:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bi
	lh = 8796
	*(*uint16)(unsafe.Add(a, uint32(d4+b4))) = uint16(lh)
	V = aC
	W = bX
	B = bY
	al = fX
	X = d4
	Y = b4
	Z = bi
	aa = aD
	ab = b5
	ac = fY
	ad = bZ
	ae = b0
	af = b1
	ag = b2
	ah = b3
	goto c
bU:
	if aw != 0 {
		cL = fZ
		cM = f0
		cN = b6
		ea = cI
		bl = aN
		goto d
	}
	d5 = ax + 1
	hR = base.B2i32(uint32(au) <= uint32(d5))
	if uint32(au) <= uint32(d5) {
		cL = d5
		cM = hR
		cN = b6
		ea = cI
		bl = aN
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(av+d5))))
	if bj == 36 {
		f2 = bj
		f3 = hR
		goto f
	}
	f1 = base.B2i32(bj == 123)
	if bj == 123 {
		f2 = bj
		f3 = f1
		goto f
	}
	hS = base.B2i32(bj != 64)
	if bj != 64 {
		cL = hS
		cM = f1
		cN = b6
		ea = cI
		bl = aN
		goto d
	}
	f2 = hS
	f3 = f1
f:
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if d6 == -1 {
		l = aj
		n = av
		o = au
		p = f2
		q = f3
		r = b6
		s = d6
		t = ak
		u = aN
		v = aE
		w = aF
		x = aw
		y = ax
		z = aG
		A = aH
		goto a
	}
	hT = aj + 4
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	d7 = base.B2i32(uint32(hU) <= uint32(d6))
	cJ = hT
	bk = hU
	aO = d6
	goto bV
bW:
	if d7 == 0 {
		goto dv
	}
	hV = 1
	if uint32(bk) <= uint32(hV) {
		goto dw
	}
	f4 = bk
dx:
	if aO != 0 {
		goto dy
	}
	hW = f4
dz:
	ll = *(*int32)(unsafe.Add(a, uint32(ak)))
	cK = hW
	d9 = ll
	goto bX
dv:
	lk = *(*int32)(unsafe.Add(a, uint32(ak)))
	hX = d7
	f7 = lk
	hY = aN
	goto b2
dw:
	f4 = hV
	goto dx
dy:
	d8 = f4
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d8 < 0 {
		l = aj
		n = av
		o = au
		p = d8
		q = cJ
		r = bk
		s = aO
		t = ak
		u = aN
		v = aE
		w = aF
		x = aw
		y = ax
		z = aG
		A = aH
		goto a
	}
	f5 = d8 << 1
	if uint32(f5) <= uint32(aO) {
		d8 = f5
		goto dA
	}
	hW = f5
	goto dz
bY:
	m.StepsLeft = b - 1
	ln = Fn4501(m, d9, cK, bk)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		C = aj
		D = av
		E = au
		F = cK
		G = cJ
		H = bk
		I = aO
		J = ak
		K = d9
		L = aE
		N = aw
		O = ax
		P = aG
		Q = aH
		R = 13
		goto b
	}
	f6 = ln
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	*(*int32)(unsafe.Add(a, uint32(ak))) = f6
	goto b1
b3:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
	hZ = f7 + aO
	lr = 92
	*(*uint8)(unsafe.Add(a, uint32(hZ))) = uint8(lr)
	h0 = hZ
	goto b4
b5:
	eb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if eb == -1 {
		l = aj
		n = av
		o = au
		p = cL
		q = cM
		r = cN
		s = eb
		t = ak
		u = bl
		v = aE
		w = aF
		x = aw
		y = ax
		z = aG
		A = aH
		goto a
	}
	h1 = aj + 4
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ec = base.B2i32(uint32(h2) <= uint32(eb))
	b7 = h1
	bm = h2
	aI = eb
	goto b6
b7:
	if ec == 0 {
		goto dB
	}
	h3 = 1
	if uint32(bm) <= uint32(h3) {
		goto dC
	}
	f8 = bm
dD:
	if aI != 0 {
		goto dE
	}
	h4 = f8
dF:
	lv = *(*int32)(unsafe.Add(a, uint32(ak)))
	cO = h4
	ee = lv
	goto b8
dB:
	lu = *(*int32)(unsafe.Add(a, uint32(ak)))
	gb = ec
	ef = lu
	gc = bl
	goto cd
dC:
	f8 = h3
	goto dD
dE:
	ed = f8
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ed < 0 {
		l = aj
		n = av
		o = au
		p = ed
		q = b7
		r = bm
		s = aI
		t = ak
		u = bl
		v = aE
		w = aF
		x = aw
		y = ax
		z = aG
		A = aH
		goto a
	}
	f9 = ed << 1
	if uint32(f9) <= uint32(aI) {
		ed = f9
		goto dG
	}
	h4 = f9
	goto dF
b9:
	m.StepsLeft = b - 1
	lx = Fn4501(m, ee, cO, bm)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		C = aj
		D = av
		E = au
		F = cO
		G = b7
		H = bm
		I = aI
		J = ak
		K = ee
		L = aE
		N = aw
		O = ax
		P = aG
		Q = aH
		R = 14
		goto b
	}
	ga = lx
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(b7))) = cO
	*(*int32)(unsafe.Add(a, uint32(ak))) = ga
	goto cc
ce:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
	lB = 35
	*(*uint8)(unsafe.Add(a, uint32(ef+aI))) = uint8(lB)
	V = aj
	W = av
	B = au
	al = gb
	X = b7
	Y = ef
	Z = aI
	aa = ak
	ab = gc
	ac = aE
	ad = aF
	ae = aw
	af = ax
	ag = aG
	ah = aH
	goto c
cg:
	eg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 4294967294 <= uint32(eg) {
		l = aJ
		n = b8
		o = b9
		p = gd
		q = ge
		r = eg
		s = gf
		t = aK
		u = gg
		v = cP
		w = ca
		x = cb
		y = cc
		z = cd
		A = ce
		goto a
	}
	h6 = aJ + 4
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = eg + 2
	eh = base.B2i32(uint32(h7) < uint32(h8))
	bn = h7
	cf = eg
	bo = h8
	cg = h6
	goto ch
ci:
	if eh == 0 {
		goto dH
	}
	h9 = 1
	if uint32(bn) <= uint32(h9) {
		goto dI
	}
	ia = bn
dJ:
	ei = ia
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ei < 0 {
		l = aJ
		n = b8
		o = b9
		p = ei
		q = bn
		r = cf
		s = bo
		t = aK
		u = cg
		v = cP
		w = ca
		x = cb
		y = cc
		z = cd
		A = ce
		goto a
	}
	gh = ei << 1
	if uint32(gh) < uint32(bo) {
		ei = gh
		goto dK
	}
	lF = *(*int32)(unsafe.Add(a, uint32(aK)))
	cQ = gh
	ej = lF
	goto cj
dH:
	lE = *(*int32)(unsafe.Add(a, uint32(aK)))
	gj = eh
	ek = lE
	gk = cP
	goto co
dI:
	ia = h9
	goto dJ
ck:
	m.StepsLeft = b - 1
	lH = Fn4501(m, ej, cQ, bn)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		C = aJ
		D = b8
		E = b9
		F = cQ
		G = bn
		H = cf
		I = bo
		J = aK
		K = cg
		L = ej
		N = cb
		O = cc
		P = cd
		Q = ce
		R = 15
		goto b
	}
	gi = lH
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(cg))) = cQ
	*(*int32)(unsafe.Add(a, uint32(aK))) = gi
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo
	lL = 23644
	*(*uint16)(unsafe.Add(a, uint32(ek+cf))) = uint16(lL)
	V = aJ
	W = b8
	B = b9
	al = gj
	X = ek
	Y = cf
	Z = bo
	aa = aK
	ab = cg
	ac = gk
	ad = ca
	ae = cb
	af = cc
	ag = cd
	ah = ce
	goto c
cr:
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	if el == -1 {
		l = aP
		n = cR
		o = cS
		p = gl
		q = gm
		r = ch
		s = el
		t = aQ
		u = gn
		v = cT
		w = cU
		x = cV
		y = cW
		z = cX
		A = cY
		goto a
	}
	ic = aP + 4
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	em = base.B2i32(uint32(id) <= uint32(el))
	bp = id
	aR = el
	cZ = ic
	goto cs
ct:
	if em == 0 {
		goto dL
	}
	ie = 1
	if uint32(bp) <= uint32(ie) {
		goto dM
	}
	gp = bp
dN:
	if aR != 0 {
		goto dO
	}
	ig = gp
dP:
	lP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c0 = ig
	eo = lP
	goto cu
dL:
	lO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ih = em
	gs = lO
	ii = cT
	goto cz
dM:
	gp = ie
	goto dN
dO:
	en = gp
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if en < 0 {
		l = aP
		n = cR
		o = cS
		p = en
		q = bp
		r = ch
		s = aR
		t = aQ
		u = cZ
		v = cT
		w = cU
		x = cV
		y = cW
		z = cX
		A = cY
		goto a
	}
	gq = en << 1
	if uint32(gq) <= uint32(aR) {
		en = gq
		goto dQ
	}
	ig = gq
	goto dP
cv:
	m.StepsLeft = b - 1
	lR = Fn4501(m, eo, c0, bp)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		C = aP
		D = cR
		E = cS
		F = c0
		G = bp
		H = ch
		I = aR
		J = aQ
		K = cZ
		L = eo
		N = cV
		O = cW
		P = cX
		Q = cY
		R = 16
		goto b
	}
	gr = lR
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gr
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 1
	*(*uint8)(unsafe.Add(a, uint32(gs+aR))) = uint8(ch)
	goto cB
cC:
	ep = af + 1
	ij = base.B2i32(ep != B)
	if ep != B {
		d = V
		f = W
		h = B
		gx = ij
		c4 = X
		gy = Y
		ci = Z
		c = aa
		cj = ab
		ck = ac
		i = ad
		e = ae
		g = ep
		cl = ag
		aS = ah
		goto o
	}
	ik = ij
	il = ep
	goto cD
cF:
	m.StepsLeft = b
	return
cG:
	iB = 0
	lY = m.G1
	if lY == 2 {
		goto dR
	}
	iC = iB
dS:
	l8 = m.G1
	if l8 == 2 {
		goto dT
	}
	iD = iB
dU:
	mf = m.G1
	if mf == 0 {
		goto dV
	}
	gt = iC
dW:
	mh = m.G1
	iE = 0
	if base.B2i32(mh == iE)|base.B2i32(iD == iE) != 0 {
		goto dX
	}
dY:
	mk = m.G1
	if mk == 0 {
		goto dZ
	}
d0:
	mv = m.G1
	if mv == 1 {
		C = l
		D = n
		E = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = x
		O = y
		P = z
		Q = A
		R = 17
		goto b
	}
	goto cH
dR:
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 - 4
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	iC = l7
	goto dS
d1:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	iG = 4
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + iG
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = gt
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + iG
	goto d0
dT:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 4
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	iD = me
	goto dU
dV:
	mg = *(*int32)(unsafe.Add(a, _consts[44]))
	gt = mg
	goto dW
dX:
	iF = 1
	m.StepsLeft = b - 1
	mi = Fn9715(m, 16999327, 33, iF, gt)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == iF {
		goto d1
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fH, jV, jW, ad, ae, jX, fI, fJ, aH, fK, fL, fM, a4, bB, fN, fO int64
	var c3, c4, fP, fQ, fR, jY, fS, fT, fU, aI, w, bC, bD, a5, c5, fV int64
	var jZ, bE, fW, j0, bF, fX, j1, fY, j2, fZ, f0, c6, f1, f2, j3, f3 int64
	var f4, f5, a6, c7, f6, f7, c8, f8, aJ, aK, f9, ga, gb, j4, gc, gd int64
	var ge, bG, D, gf, j5, bH, gg, j6, bI, gh, j7, gi, j8, gj, gk, c9 int64
	var gl, gm, j9, gn, gp, gq, bJ, da, db, gr, bK, bL, gs, gt, bM, a7 int64
	var gu, gv, dc, gw, dd, de, af, bN, gx, a8, gy, gz, gA, ka, bO, gB int64
	var kb, bP, gC, kc, gD, kd, gE, df, gF, gG, ke, gH, gI, a9, bQ, dg int64
	var dh, di, gJ, gK, dj, E, dk, gL, bR, gM, gN, dl, dm, dn, ag, gO int64
	var kf, gP, kg, bS, gQ, kh, gR, ki, gS, do, gT, gU, kj, gV, gW, ba int64
	var bT, bU, dp, dq, dr, ds, dt, du, gX, gY, F, G int64
	var h, kk, kl, km, kn, ko, f, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA, kB, kC, o, j, q, bV, ah, bW, gZ, g0, dv, dw, r int32
	var g1, bX, bY, kD, kE, kF, kG, kH, kI, kJ, s, kK, kL, g2, kM, g3 int32
	var dx, g4, bZ, bb, g5, dy, g6, kN, g7, dz, b0, dA, ai, bc, k, kO int32
	var aj, dB, bd, g8, ak, dC, b1, kP, g9, ha, b2, aL, hb, hc, kQ, b3 int32
	var kR, kS, kT, dD, hd, dE, he, kU, hf, hg, dF, hh, hi, kV, hj, hk int32
	var hl, hm, dG, dH, dI, dJ, dK, b4, al, aM, aN, aO, c, kW, hn, kX int32
	var kY, d, b5, kZ, ho, k0, e, hp, k1, dL, hq, dM, hr, be, am, an int32
	var t, b6, bf, hs, ht, hu, b7, hv, hw, aP, b8, hx, k2, dN, dO, k3 int32
	var dP, k4, dQ, hy, k5, b9, ca, hz, hA, k6, dR, hB, hC, k7, bg, dS int32
	var k8, dT, dU, hD, k9, la, bh, dV, hE, hF, dW, hG, lb, bi, ao, hH int32
	var cb, bj, hI, cc, hJ, ap, lc, aQ, dX, ld, cd, ce, cf, dY, le, dZ int32
	var d0, d1, d2, d3, d4, lf, hK, lg, lh, li, lj, lk, ll, lm, hL, ln int32
	var lo, lp, lq, lr, ls, lt, hM, lu, lv, aR, d5, lw, hN, lx, ly, lz int32
	var lA, lB, lC, lD, lE, hO, lF, lG, lH, lI, lJ, hP, lK, lL, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, lM, hQ, lN, lO, lP, lQ, lR, lS, lT int32
	var hR, lU, lV, lW, lX, lY, lZ, l5, hS, l6, l7, aS, ef, l8, hT, l9 int32
	var ma, mb, mc, md, me, mf, mg, hU, mh, mi, mj, mk, ml, mm, mn, eg int32
	var H, eh, cg, aT, ch, ci, cj, ck, cl, mo, ei, hV, aq, hW, hX, hY int32
	var hZ, h0, cm, h1, h2, h3, cn, h4, ej, ek, el, h5, h6, h7, h8, h9 int32
	var co, ia, ib, em, ic, id, ie, ig, ih, mp, ii, ij, ik, il, im, I int32
	var p, ar, cp, aU, aV, aW, i, as, u, bk, l, x, at, au, mq, cq int32
	var av, in, cr, cs, io, ct, ip, bl, mr, bm, aw, en, iq, eo, ax, ir int32
	var is, it, iu, iv, ep, iw, ix, cu, iy, eq, er, es, iz, cv, iA, iB int32
	var cw, cx, cy, iC, iD, iE, et, iF, iG, J, cz, bn, bo, bp, ms, iH int32
	var eu, iI, iJ, ev, ew, iK, ex, cA, ey, ez, eA, eB, eC, mt, mu, y int32
	var cB, ay, cC, cD, cE, bq, br, aX, aY, cF, z, az, aA, K, mv, iL int32
	var iM, iN, iO, bs, aB, cG, A, aC, bt, mw, mx, eD, aD, cH, B, my int32
	var mz, iP, iQ, eE, eF, eG, eH, eI, eJ, eK, eL, mA, iR, mB, mC, iS int32
	var iT, cI, eM, iU, C, mD, eN, mE, eO, iV, eP, L, iW, eQ, aE, iX int32
	var iY, iZ, i0, cJ, cK, i1, eR, cL, i2, eS, eT, eU, eV, i3, cM, cN int32
	var cO, cP, cQ, i4, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, mF, i5, mG, mH, mI, mJ, mK, mL, mM, i6, mN, mO, mP int32
	var mQ, mR, mS, mT, i7, mU, mV, aZ, fb, mW, i8, mX, mY, mZ, m0, m1 int32
	var m2, m3, m4, i9, m5, m6, m7, m8, m9, na, nb, ja, jb, jc, jd, je int32
	var jf, fc, jg, jh, ji, jj, fd, jk, jl, jm, nc, cR, bu, cS, jn, a0 int32
	var bv, cT, v, n, bw, a1, N, cU, fe, ff, nd, fg, ne, jo, jp, fh int32
	var jq, jr, js, fi, fj, aF, jt, ju, jv, jw, cV, cW, jx, fk, cX, jy int32
	var fl, jz, jA, jB, jC, fm, fn, bx, fo, aG, by, a2, nf, jD, cY, bz int32
	var jE, cZ, fp, fq, ng, bA, jF, nh, c0, jG, c1, jH, fr, fs, ft, fu int32
	var fv, fw, fx, fy, c2, fz, fA, fB, fC, fD, fE, fF, ni, nj, nk, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, nl, jQ, nm, nn, no, np, nq, nr, ns int32
	var jR, nt, nu, nv, nw, nx, ny, nz, jS, nA, nB, a3, fG, nC, jT, nD int32
	var nE, nF, nG, nH, nI, nJ, nK, jU, nL, nM, nN, nO, nP, nQ, nR, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, nS, nT int32
	var nU, nV, nW, nX, g, nY, nZ, n0 int32
	_, _, _, _ = lx, l9, mX, nD
	fH = 0
	h = 0
	kk = m.G1
	if kk == 2 {
		goto u
	}
	o = l0
	j = l1
	q = l2
	bV = l3
	ah = l4
	ad = fH
	ae = fH
	bW = h
	gZ = h
	g0 = h
	dv = h
	dw = h
	r = h
	g1 = h
	bX = h
	bY = h
v:
	kD = m.G1
	if kD == 2 {
		goto w
	}
	s = h
x:
	kK = m.G1
	if kK == 0 {
		goto y
	}
	b0 = bV
	dA = gZ
	ai = g0
	bc = h
	k = g1
z:
	kO = m.G1
	if kO == 0 {
		goto A
	}
	b4 = b0
	al = ah
	aM = bW
	aN = dA
	aO = dv
	c = dw
B:
	kW = m.G1
	hn = 0
	if base.B2i32(kW == hn)|base.B2i32(s == hn) != 0 {
		goto C
	}
D:
	kY = m.G1
	if kY == 0 {
		goto E
	}
	dZ = b4
	d0 = al
	d1 = aM
	d2 = aN
	d3 = aO
	d4 = c
F:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(s == 1) != 0 {
		goto G
	}
H:
	lL = m.G1
	if lL == 0 {
		goto I
	}
	d6 = dZ
	d7 = d0
	d8 = d1
	d9 = d2
	ea = ai
	eb = d3
	ec = d4
	ed = bX
	ee = bY
J:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(s == 2) != 0 {
		goto K
	}
L:
	mn = m.G1
	if mn == 0 {
		goto M
	}
	eg = d6
	H = d7
	a5 = ad
	c5 = ae
	eh = d8
	cg = d9
	aT = ea
	ch = eb
	ci = ec
	cj = r
	ck = ed
	cl = ee
f:
	mo = m.G1
	if mo == 0 {
		goto N
	}
	h6 = eg
	f6 = a5
	f7 = c5
	h7 = eh
	h8 = cj
O:
	h9 = h6
	co = H
	c8 = f6
	f8 = f7
	ia = h7
	ib = cg
	em = aT
	ic = ch
	id = ci
	ie = h8
	ig = ck
	ih = cl
P:
	mp = m.G1
	if mp == 0 {
		goto Q
	}
	ik = h9
	il = co
	im = ib
R:
	I = o
	p = j
	ar = q
	cp = ik
	aU = il
	aJ = c8
	aK = f8
	aV = ia
	aW = im
	i = em
	as = ic
	u = id
	bk = ie
	l = k
	x = ig
	at = s
	au = ih
b:
	mq = m.G1
	if mq == 0 {
		goto S
	}
	cA = cp
	ey = aU
	dd = aJ
	de = aK
	ez = aV
	eA = aW
	eB = as
	eC = bk
T:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(at == 3) != 0 {
		goto U
	}
V:
	y = I
	cB = p
	ay = ar
	cC = cA
	cD = ey
	af = dd
	bN = de
	cE = ez
	bq = eA
	br = i
	aX = eB
	aY = u
	cF = eC
	z = l
	az = x
	aA = at
	K = au
c:
	mv = m.G1
	if mv == 0 {
		goto W
	}
	bs = cB
	aB = cC
	cG = cD
	a8 = bN
	A = cE
	aC = aY
	bt = cF
X:
	mw = m.G1
	if mw == 0 {
		goto Y
	}
	eI = cG
	eJ = bq
	eK = br
	eL = aX
Z:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(aA == 4) != 0 {
		goto aa
	}
	iS = eK
ab:
	iT = aB
	cI = eI
	eM = eJ
	iU = eL
	C = iS
ac:
	mD = m.G1
	if mD == 0 {
		goto ad
	}
	eW = y
	eX = bs
	eY = ay
	eZ = iT
	e0 = cI
	dh = af
	di = a8
	e1 = A
	e2 = eM
	e3 = C
	e4 = iU
	e5 = aC
	e6 = bt
	e7 = z
	e8 = az
	e9 = aA
	fa = K
ae:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(e9 == 5) != 0 {
		goto af
	}
ag:
	nb = m.G1
	if nb == 0 {
		goto ah
	}
	ja = eW
	jb = eX
	jc = eY
	jd = eZ
	je = e0
	gJ = dh
	gK = di
	jf = e1
	fc = e2
	jg = e3
	jh = e4
	ji = e5
	jj = e6
	fd = e7
	jk = e8
	jl = e9
	jm = fa
ai:
	nc = m.G1
	if nc == 0 {
		goto aj
	}
ak:
	cR = ja
	bu = jb
	cS = jc
	jn = jd
	a0 = je
	dj = gJ
	E = gK
	bv = jf
	cT = fc
	v = jg
	n = jh
	bw = ji
	a1 = jj
	N = fd
	cU = jk
	fe = jl
	ff = jm
al:
	nd = m.G1
	if nd != 0 {
		goto am
	}
	fg = base.B2i32(E == 0)
an:
	ne = m.G1
	if ne == 0 {
		goto ao
	}
	c2 = fg
	fz = a0
	dt = dj
	du = E
	fA = bv
	fB = cT
	fC = n
	fD = bw
	fE = a1
	fF = cU
ap:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(fe == 6) != 0 {
		goto aq
	}
ar:
	nk = m.G1
	if nk == 0 {
		goto as
	}
	jI = c2
	jJ = fz
	gX = dt
	gY = du
	jK = fA
	jL = fB
	jM = fC
	jN = fD
	jO = fE
	jP = fF
at:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(fe == 7) != 0 {
		goto au
	}
av:
	nR = m.G1
	if nR == 0 {
		goto aw
	}
	m.StepsLeft = b
	return
u:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 72
	ko = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = *(*int32)(unsafe.Add(a, uint32(f)))
	kq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jV = *(*int64)(unsafe.Add(a, uint32(f)+20))
	kt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	jW = *(*int64)(unsafe.Add(a, uint32(f)+32))
	ku = *(*int32)(unsafe.Add(a, uint32(f)+40))
	kv = *(*int32)(unsafe.Add(a, uint32(f)+44))
	kw = *(*int32)(unsafe.Add(a, uint32(f)+48))
	kx = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ky = *(*int32)(unsafe.Add(a, uint32(f)+56))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+60))
	kA = *(*int32)(unsafe.Add(a, uint32(f)+64))
	kB = *(*int32)(unsafe.Add(a, uint32(f)+68))
	kC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = kp
	j = kC
	q = kq
	bV = kr
	ah = ks
	ad = jV
	ae = jW
	bW = kt
	gZ = ku
	g0 = kv
	dv = kw
	dw = kx
	r = ky
	g1 = kz
	bX = kA
	bY = kB
	goto v
a:
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = ac
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 4
	nX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = T
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ab
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 72
	m.StepsLeft = b
	return
w:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	s = kJ
	goto x
y:
	kL = m.G0
	g2 = kL - 16
	m.G0 = g2
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	g3 = base.B2i32(kM == 43)
	dx = g3 + bV
	g4 = 46
	bZ = dx
	bb = ah - dx
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bb) < 8 {
		goto ay
	}
	g5 = 8
	jX = *(*int64)(unsafe.Add(a, uint32(bZ)))
	fI = jX ^ base.I64_extend_i32_u(g4)*72340172838076673
	fJ = -9187201950435737472
	if (72340172838076672-fI|fI)&fJ == fJ {
		bZ = bZ + g5
		bb = bb - g5
		goto ax
	}
az:
	dy = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = dy + bZ
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if kN == g4 {
		dz = g6
		goto aB
	}
	g7 = dy + 1
	if bb != g7 {
		dy = g7
		goto aA
	}
aC:
	dz = 0
aB:
	b0 = base.B2i32(dz == 0)
	dA = g3
	ai = dx
	bc = dz
	k = g2
	goto z
ay:
	if bb == 0 {
		goto aC
	}
	goto az
A:
	if b0 != 0 {
		dZ = b0
		d0 = ah
		d1 = bW
		d2 = dA
		d3 = dv
		d4 = dw
		goto F
	}
	aj = bc + 1
	if uint32(ah) <= uint32(aj) {
		ak = ah
		dC = bW
		goto g
	}
	dB = ah
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = dB - 1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if base.B2i32(g8 != 95)&base.B2i32(g8 != 48) != 0 {
		ak = dB
		dC = bd
		goto g
	}
	if uint32(aj) < uint32(bd) {
		dB = bd
		goto aD
	}
	ak = bc + 1
	dC = bd
g:
	b1 = 0
	kP = base.B2i32(uint32(ak) <= uint32(aj))
	if uint32(ak) <= uint32(aj) {
		dH = aj
		dI = dC
		dJ = kP
		dK = b1
		goto h
	}
	g9 = bc ^ -1 + ak
	ha = 3
	b2 = g9 & ha
	if uint32(ha) <= uint32(ak-bc-2) {
		goto aE
	}
	hf = aj
	hg = b1
aF:
	dF = hf
	hh = b2
	hi = hg
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	hj = base.B2i32(kV != 95)
	hk = hi + hj
	hl = 1
	hm = dF + hl
	dG = hh - hl
	if dG != 0 {
		dF = hm
		hh = dG
		hi = hk
		goto aG
	}
	dH = hm
	dI = dG
	dJ = hj
	dK = hk
h:
	b4 = dH
	al = ak
	aM = dI
	aN = dJ
	aO = b1
	c = dK
	goto B
aE:
	aL = aj
	hb = g9 & -4
	hc = b1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	b3 = 95
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+1))))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(aL+2))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(aL+3))))
	dD = hc + base.B2i32(kQ != b3) + base.B2i32(kR != b3) + base.B2i32(kS != b3) + base.B2i32(kT != b3)
	hd = 4
	dE = aL + hd
	he = hb - hd
	if he != 0 {
		aL = dE
		hb = he
		hc = dD
		goto aH
	}
	kU = base.B2i32(b2 == 0)
	if b2 == 0 {
		dH = dE
		dI = b2
		dJ = kU
		dK = dD
		goto h
	}
	hf = dE
	hg = dD
	goto aF
C:
	m.StepsLeft = b - 1
	Fn9237(m, o, j, 10, ai, al)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		O = o
		P = j
		Q = q
		R = b4
		S = al
		F = ad
		G = ae
		T = aM
		U = aN
		V = ai
		W = aO
		X = c
		Y = r
		Z = k
		aa = bX
		ab = bY
		ac = 0
		goto a
	}
	goto D
E:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto aI
	}
	b5 = 0
	kZ = base.B2i32(c == b5)
	if c == b5 {
		y = o
		cB = j
		ay = q
		cC = kZ
		cD = al
		af = ad
		bN = ae
		cE = aM
		bq = aN
		br = ai
		aX = aO
		aY = c
		cF = r
		z = k
		az = d
		aA = s
		K = b5
		goto c
	}
	ho = j + 8
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	if 3 <= uint32(d) {
		goto aJ
	}
	e = ho
aK:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	hp = *(*int32)(unsafe.Add(a, uint32(e+d<<2-4)))
	k1 = base.B2i32(hp == 0)
	if hp == 0 {
		d6 = k1
		d7 = al
		d8 = aM
		d9 = aN
		ea = e
		eb = aO
		ec = c
		ed = d
		ee = b5
		goto J
	}
	dL = e
	hq = -1
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = hq + 1
	hr = *(*int32)(unsafe.Add(a, uint32(dL)))
	if hr == 0 {
		dL = dL + 4
		hq = dM
		goto aL
	}
	be = 0
	aH = base.I64_extend_i32_u(c)
	fK = base.I64_extend_i32_u(base.I32_ctz(hr))
	fL = base.I64_extend_i32_u(dM)
	fM = fK | fL<<5
	if uint64(fM) < uint64(aH) {
		goto aM
	}
	a4 = aH
aN:
	am = base.I32_wrap_i64(a4)
	an = int32(uint32(am) >> 5)
	if uint32(an) < uint32(d) {
		goto aO
	}
	bh = be
	c4 = a4
	dV = dM
	hE = r
aP:
	hF = base.B2i32(13 <= uint32(c))
	if hF == 0 {
		goto aQ
	}
	dW = 13
	hG = c - dW
	lb = base.I32_rem_u_s(hG, dW)
	bi = e - 4
	ao = bh
	fP = aH
	fQ = c4
	hH = dV
	cb = bh
	bj = be
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto aS
	}
	hI = ao << 2
	cc = bi + hI
	fR = 0
	hJ = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = int64(*(*uint32)(unsafe.Add(a, uint32(cc))))
	fS = jY | fR<<32
	fT = 1220703125
	fU = base.I64_div_u_s(fS, fT)
	*(*uint32)(unsafe.Add(a, uint32(cc))) = uint32(fU)
	aI = fU * fT
	w = fS - aI
	ap = hJ - 1
	if ap != 0 {
		cc = cc - 4
		fR = w
		hJ = ap
		goto aT
	}
	lc = *(*int32)(unsafe.Add(a, uint32(e+hI-4)))
	if lc == 0 {
		goto aU
	}
	ld = base.B2i32(w != 0)
	if w != 0 {
		eg = ld
		H = ao
		a5 = w
		c5 = aI
		eh = ap
		cg = cb
		aT = e
		ch = bj
		ci = c
		cj = bi
		ck = d
		cl = am
		goto f
	}
	cd = ao
	bC = w
	bD = aI
	ce = ap
	cf = cb
i:
	dY = bj + 13
	le = base.B2i32(12 < uint32(c-dY))
	if 12 < uint32(c-dY) {
		ao = cd
		fP = bC
		fQ = bD
		hH = ce
		cb = cf
		bj = dY
		goto aR
	}
	I = o
	p = j
	ar = q
	cp = le
	aU = cd
	aJ = bC
	aK = bD
	aV = ce
	aW = cf
	i = e
	as = hG - lb + dW
	u = c
	bk = bi
	l = k
	x = d
	at = s
	au = am
	goto b
aI:
	y = o
	cB = j
	ay = q
	cC = b4
	cD = al
	af = ad
	bN = ae
	cE = aM
	bq = aN
	br = ai
	aX = aO
	aY = c
	cF = r
	z = k
	az = d
	aA = s
	K = 0
	goto c
aJ:
	k0 = *(*int32)(unsafe.Add(a, uint32(ho)))
	e = k0
	goto aK
aM:
	a4 = fM
	goto aN
aO:
	t = am & 31
	b6 = 32 - t
	bf = d - an
	hs = e + an<<2
	if d == an+1 {
		bg = 0
		c3 = a4
		dS = r
		goto j
	}
	if bf != 2 {
		goto aV
	}
	ca = be
	fO = a4
	hz = r
aW:
	hA = ca + 1
	if t == 0 {
		dR = h
		goto k
	}
	if hA == bf {
		dR = h
		goto k
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(hs+ca<<2+4)))
	dR = k6 << (uint(b6) % 32)
k:
	hB = 2
	hC = e + ca<<(uint(hB)%32)
	k7 = *(*int32)(unsafe.Add(a, uint32(hC+an<<(uint(hB)%32))))
	*(*int32)(unsafe.Add(a, uint32(hC))) = dR | int32(uint32(k7)>>(uint(t)%32))
	bg = hA
	c3 = fO
	dS = hz
j:
	if t == 0 {
		dT = h
		goto l
	}
	if bf == bg+1 {
		dT = h
		goto l
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(hs+bg<<2+4)))
	dT = k8 << (uint(b6) % 32)
l:
	dU = 2
	hD = e + bg<<(uint(dU)%32)
	k9 = *(*int32)(unsafe.Add(a, uint32(hD+an<<(uint(dU)%32))))
	*(*int32)(unsafe.Add(a, uint32(hD))) = dT | int32(uint32(k9)>>(uint(t)%32))
	la = *(*int32)(unsafe.Add(a, uint32(e+bf<<(uint(dU)%32)-4)))
	bh = bf - base.B2i32(la == 0)
	c4 = c3
	dV = t
	hE = dS
	goto aP
aV:
	bB = fK + fL<<5
	if uint64(bB) < uint64(aH) {
		goto aX
	}
	fN = aH
aY:
	ht = int32(uint32(base.I32_wrap_i64(fN)) >> 5)
	hu = 2
	b7 = ht << (uint(hu) % 32)
	hv = d - ht
	hw = hv - 1
	aP = e
	b8 = be
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = 0
	if t == hx {
		dN = hx
		goto m
	}
	if b8 == hw {
		dN = 0
		goto m
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aP+b7+4)))
	dN = k2 << (uint(b6) % 32)
m:
	dO = aP + b7
	k3 = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = dN | int32(uint32(k3)>>(uint(t)%32))
	dP = 0
	if t == dP {
		dQ = dP
		goto n
	}
	if b8 == hv-hu {
		dQ = dP
		goto n
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dO+8)))
	dQ = k4 << (uint(b6) % 32)
n:
	hy = 4
	k5 = *(*int32)(unsafe.Add(a, uint32(dO+hy)))
	*(*int32)(unsafe.Add(a, uint32(aP+hy))) = dQ | int32(uint32(k5)>>(uint(t)%32))
	b9 = b8 + 2
	if hw&-2 != b9 {
		aP = aP + 8
		b8 = b9
		goto aZ
	}
	if (d+(an^-1))&1 == 0 {
		bg = b9
		c3 = bB
		dS = b7
		goto j
	}
	ca = b9
	fO = bB
	hz = b7
	goto aW
aX:
	fN = bB
	goto aY
aQ:
	I = o
	p = j
	ar = q
	cp = hF
	aU = bh
	aJ = aH
	aK = c4
	aV = dV
	aW = bh
	i = e
	as = be
	u = c
	bk = hE
	l = k
	x = d
	at = s
	au = am
	goto b
aS:
	cd = 0
	bC = fP
	bD = fQ
	ce = hH
	cf = cb
	goto i
aU:
	aQ = ao - 1
	dX = base.B2i32(w != 0)
	if dX == 0 {
		goto a0
	}
	if aQ != 0 {
		eg = dX
		H = aQ
		a5 = w
		c5 = aI
		eh = ap
		cg = aQ
		aT = e
		ch = bj
		ci = c
		cj = bi
		ck = d
		cl = am
		goto f
	}
	h9 = dX
	co = 0
	c8 = w
	f8 = aI
	ia = ap
	ib = aQ
	em = e
	ic = bj
	id = c
	ie = bi
	ig = d
	ih = am
	goto P
a0:
	cd = aQ
	bC = w
	bD = aI
	ce = ap
	cf = aQ
	goto i
G:
	hK = 0
	lg = m.G1
	if lg == 2 {
		goto a1
	}
	hL = hK
a2:
	ln = m.G1
	if ln == 2 {
		goto a3
	}
	hM = hK
a4:
	lu = m.G1
	if lu == 0 {
		goto a5
	}
	d5 = hL
a6:
	lw = m.G1
	hN = 0
	if base.B2i32(lw == hN)|base.B2i32(hM == hN) != 0 {
		goto a7
	}
a8:
	lz = m.G1
	if lz == 0 {
		goto a9
	}
ba:
	hP = 1
	lK = m.G1
	if lK == hP {
		O = o
		P = j
		Q = q
		R = dZ
		S = d0
		F = ad
		G = ae
		T = d1
		U = d2
		V = ai
		W = d3
		X = d4
		Y = r
		Z = k
		aa = bX
		ab = bY
		ac = hP
		goto a
	}
	goto H
a1:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	hL = lm
	goto a2
bb:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = 0
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	hO = 4
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + hO
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = d5
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + hO
	goto ba
a3:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	hM = lt
	goto a4
a5:
	lv = m.G0
	aR = lv - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 410
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16850769
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16906772
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16968866
	d5 = aR
	goto a6
a7:
	m.StepsLeft = b - 1
	lx = Fn9710(m, 18698112, 17008085, d5)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		goto bb
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	hQ = 0
	lN = m.G1
	if lN == 2 {
		goto bc
	}
	hR = hQ
bd:
	lU = m.G1
	if lU == 2 {
		goto be
	}
	hS = hQ
bf:
	l6 = m.G1
	if l6 == 0 {
		goto bg
	}
	ef = hR
bh:
	l8 = m.G1
	hT = 0
	if base.B2i32(l8 == hT)|base.B2i32(hS == hT) != 0 {
		goto bi
	}
bj:
	mb = m.G1
	if mb == 0 {
		goto bk
	}
bl:
	mm = m.G1
	if mm == 1 {
		O = o
		P = j
		Q = q
		R = d6
		S = d7
		F = ad
		G = ae
		T = d8
		U = d9
		V = ea
		W = eb
		X = ec
		Y = r
		Z = k
		aa = ed
		ab = ee
		ac = 2
		goto a
	}
	goto L
bc:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	hR = lT
	goto bd
bm:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = 0
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	hU = 4
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + hU
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = ef
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + hU
	goto bl
be:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l5 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	hS = l5
	goto bf
bg:
	l7 = m.G0
	aS = l7 - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 167
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 16805162
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(aS))) = 16949282
	ef = aS
	goto bh
bi:
	m.StepsLeft = b - 1
	l9 = Fn9710(m, 18698112, 17008085, ef)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		goto bm
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ei = H & 3
	hV = 0
	if 4 <= uint32(H) {
		goto bn
	}
	f1 = a5
	h2 = hV
	h3 = cj
bo:
	cn = aT + h2<<2
	f2 = f1
	h4 = ei
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = int64(*(*uint32)(unsafe.Add(a, uint32(cn))))
	f3 = j3 * 1220703125
	f4 = f3 + f2
	*(*uint32)(unsafe.Add(a, uint32(cn))) = uint32(f4)
	f5 = int64(uint64(f4) >> 32)
	ej = h4 - 1
	if ej != 0 {
		cn = cn + 4
		f2 = f5
		h4 = ej
		goto bp
	}
	a6 = f5
	c7 = f3
	ek = ej
	el = h3
bq:
	h5 = base.B2i32(a6 == 0)
	if a6 == 0 {
		I = o
		p = j
		ar = q
		cp = h5
		aU = H
		aJ = a6
		aK = c7
		aV = ek
		aW = cg
		i = aT
		as = ch
		u = ci
		bk = el
		l = k
		x = ck
		at = s
		au = cl
		goto b
	}
	h6 = h5
	f6 = a6
	f7 = c7
	h7 = ek
	h8 = el
	goto O
bn:
	aq = aT
	fV = a5
	hW = hV
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	bE = 1220703125
	fW = jZ*bE + fV
	*(*uint32)(unsafe.Add(a, uint32(aq))) = uint32(fW)
	hX = 4
	hY = aq + hX
	j0 = int64(*(*uint32)(unsafe.Add(a, uint32(hY))))
	bF = 32
	fX = j0*bE + int64(uint64(fW)>>(uint(bF)%64))
	*(*uint32)(unsafe.Add(a, uint32(hY))) = uint32(fX)
	hZ = aq + 8
	j1 = int64(*(*uint32)(unsafe.Add(a, uint32(hZ))))
	fY = j1*bE + int64(uint64(fX)>>(uint(bF)%64))
	*(*uint32)(unsafe.Add(a, uint32(hZ))) = uint32(fY)
	h0 = aq + 12
	j2 = int64(*(*uint32)(unsafe.Add(a, uint32(h0))))
	fZ = j2 * bE
	f0 = fZ + int64(uint64(fY)>>(uint(bF)%64))
	*(*uint32)(unsafe.Add(a, uint32(h0))) = uint32(f0)
	c6 = int64(uint64(f0) >> (uint(bF) % 64))
	cm = hW + hX
	h1 = base.B2i32(H&-4 != cm)
	if H&-4 != cm {
		aq = aq + 16
		fV = c6
		hW = cm
		goto br
	}
	if ei == 0 {
		a6 = c6
		c7 = fZ
		ek = ei
		el = h1
		goto bq
	}
	f1 = c6
	h2 = cm
	h3 = h1
	goto bo
Q:
	ii = em + co<<2
	*(*uint32)(unsafe.Add(a, uint32(ii))) = uint32(c8)
	ij = co + 1
	ik = ii
	il = ij
	im = ij
	goto R
S:
	if uint32(as) < uint32(u) {
		goto bs
	}
	iD = aU
	gs = aJ
	gt = aK
	iE = aV
	et = aW
	iF = as
	iG = bk
bt:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = et
	J = iD
	bM = gs
	a7 = gt
	cz = iE
	bn = et
	bo = iF
	bp = iG
o:
	if uint32(x) <= 2 {
		goto bu
	}
	cA = l + 8
	ey = J
	dd = bM
	de = a7
	ez = cz
	eA = bn
	eB = bo
	eC = bp
	goto T
bs:
	cq = i - 4
	av = aU
	f9 = aJ
	ga = aK
	in = aV
	cr = aW
	cs = as
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto bw
	}
	io = av << 2
	ct = cq + io
	gb = 0
	ip = av
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = int64(*(*uint32)(unsafe.Add(a, uint32(ct))))
	gc = j4 | gb<<32
	gd = 5
	ge = base.I64_div_u_s(gc, gd)
	*(*uint32)(unsafe.Add(a, uint32(ct))) = uint32(ge)
	bG = ge * gd
	D = gc - bG
	bl = ip - 1
	if bl != 0 {
		ct = ct - 4
		gb = D
		ip = bl
		goto bx
	}
	mr = *(*int32)(unsafe.Add(a, uint32(i+io-4)))
	if mr == 0 {
		goto by
	}
	if D == 0 {
		cw = av
		bK = D
		bL = bG
		cx = bl
		cy = cr
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cr
	aw = av
bz:
	en = aw & 3
	iq = 0
	if 4 <= uint32(aw) {
		goto bA
	}
	iw = iq
	gl = D
	ix = cq
bB:
	cu = i + iw<<2
	gm = gl
	iy = en
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = int64(*(*uint32)(unsafe.Add(a, uint32(cu))))
	gn = j9 * 5
	gp = gn + gm
	*(*uint32)(unsafe.Add(a, uint32(cu))) = uint32(gp)
	gq = int64(uint64(gp) >> 32)
	eq = iy - 1
	if eq != 0 {
		cu = cu + 4
		gm = gq
		iy = eq
		goto bC
	}
	bJ = gq
	da = gn
	er = eq
	es = ix
bD:
	if bJ != 0 {
		db = bJ
		gr = da
		iz = er
		cv = aw
		iA = es
		goto p
	}
	J = aw
	bM = bJ
	a7 = da
	cz = er
	bn = aw
	bo = cs
	bp = es
	goto o
bE:
	iD = cw
	gs = bK
	gt = bL
	iE = cx
	et = cy
	iF = u
	iG = cq
	goto bt
d:
	iC = cs + 1
	if iC != u {
		av = cw
		f9 = bK
		ga = bL
		in = cx
		cr = cy
		cs = iC
		goto bv
	}
	goto bE
bw:
	cw = 0
	bK = f9
	bL = ga
	cx = in
	cy = cr
	goto d
p:
	*(*uint32)(unsafe.Add(a, uint32(i+cv<<2))) = uint32(db)
	iB = cv + 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iB
	J = iB
	bM = db
	a7 = gr
	cz = iz
	bn = cv
	bo = cs
	bp = iA
	goto o
bF:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bm
	if bm != 0 {
		aw = bm
		goto bz
	}
	db = D
	gr = bG
	iz = bl
	cv = 0
	iA = cq
	goto p
by:
	bm = av - 1
	if D != 0 {
		goto bF
	}
	cw = bm
	bK = D
	bL = bG
	cx = bl
	cy = bm
	goto d
bA:
	eo = aw & -4
	ax = i
	ir = iq
	gf = D
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	bH = 5
	gg = j5*bH + gf
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(gg)
	is = 4
	it = ax + is
	j6 = int64(*(*uint32)(unsafe.Add(a, uint32(it))))
	bI = 32
	gh = j6*bH + int64(uint64(gg)>>(uint(bI)%64))
	*(*uint32)(unsafe.Add(a, uint32(it))) = uint32(gh)
	iu = ax + 8
	j7 = int64(*(*uint32)(unsafe.Add(a, uint32(iu))))
	gi = j7*bH + int64(uint64(gh)>>(uint(bI)%64))
	*(*uint32)(unsafe.Add(a, uint32(iu))) = uint32(gi)
	iv = ax + 12
	j8 = int64(*(*uint32)(unsafe.Add(a, uint32(iv))))
	gj = j8 * bH
	gk = gj + int64(uint64(gi)>>(uint(bI)%64))
	*(*uint32)(unsafe.Add(a, uint32(iv))) = uint32(gk)
	c9 = int64(uint64(gk) >> (uint(bI) % 64))
	ep = ir + is
	if eo != ep {
		ax = ax + 16
		ir = ep
		gf = c9
		goto bG
	}
	if en == 0 {
		bJ = c9
		da = gj
		er = en
		es = eo
		goto bD
	}
	iw = ep
	gl = c9
	ix = eo
	goto bB
bu:
	ms = base.B2i32(3 <= uint32(J))
	if 3 <= uint32(J) {
		eW = I
		eX = p
		eY = ar
		eZ = ms
		e0 = J
		dh = bM
		di = a7
		e1 = cz
		e2 = bn
		e3 = i
		e4 = bo
		e5 = u
		e6 = bp
		e7 = l
		e8 = x
		e9 = at
		fa = au
		goto ae
	}
	if J == 0 {
		goto bH
	}
	iH = *(*int32)(unsafe.Add(a, uint32(i)))
	if J == 2 {
		goto bI
	}
	eu = iH
bJ:
	ev = 1
	dc = base.I64_extend_i32_u(eu)
	gw = a7
	ew = base.B2i32(eu == 0)
bK:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dc
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = iK
	if ew != 0 {
		goto bL
	}
	ex = ev
bM:
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	y = I
	cB = p
	ay = ar
	cC = ex
	cD = ev
	af = dc
	bN = gw
	cE = ew
	bq = bn
	br = i
	aX = bo
	aY = u
	cF = bp
	z = l
	az = x
	aA = at
	K = au
	goto c
bI:
	iI = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if iI != 0 {
		goto bN
	}
	iJ = 1
bO:
	gu = base.I64_extend_i32_u(iH)
	gv = gu | base.I64_extend_i32_u(iI)<<32
	ev = iJ
	dc = gv
	gw = gu
	ew = base.B2i32(gv == 0)
	goto bK
bH:
	eu = 0
	goto bJ
bN:
	iJ = 2
	goto bO
bL:
	ex = iK
	goto bM
U:
	m.StepsLeft = b - 1
	Fn9239(m, I, p, cA, x)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		O = I
		P = p
		Q = ar
		R = cA
		S = ey
		F = dd
		G = de
		T = ez
		U = eA
		V = i
		W = eB
		X = u
		Y = eC
		Z = l
		aa = x
		ab = au
		ac = 3
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
	iL = aY - K
	iM = aY - aX
	gx = base.I64_extend_i32_u(iM)
	iN = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(iL)+int64(uint64(gx*2378)>>10)+32) >> 5))
	iO = *(*int32)(unsafe.Add(a, uint32(y)))
	bs = iN
	aB = iO
	cG = base.B2i32(iO == 0)
	a8 = gx
	A = iN << 2
	aC = iM
	bt = iL
	goto X
Y:
	if cG != 0 {
		eE = cG
		eF = bq
		eG = br
		eH = aX
		goto e
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	aD = mx - eD
	cH = aB + eD
	B = (-12 - cH) & 3
	my = base.B2i32(uint32(aD) < uint32(B))
	if uint32(aD) < uint32(B) {
		eE = B
		eF = my
		eG = cH
		eH = aD
		goto e
	}
	mz = base.B2i32(uint32(aD-B) < uint32(A))
	if uint32(aD-B) < uint32(A) {
		eE = B
		eF = mz
		eG = cH
		eH = aD
		goto e
	}
	iP = A + eD + B
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = iP
	iQ = cH + 12
	iT = iQ
	cI = B
	eM = iP
	iU = aD
	C = B + iQ
	goto ac
e:
	eI = eE
	eJ = eF
	eK = eG
	eL = eH
	goto Z
aa:
	iR = 4
	m.StepsLeft = b - 1
	mB = Fn9069(m, y, A, iR)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		O = y
		P = bs
		Q = ay
		R = aB
		S = eI
		F = af
		G = a8
		T = A
		U = eJ
		V = eK
		W = eL
		X = aC
		Y = bt
		Z = z
		aa = az
		ab = K
		ac = iR
		goto a
	}
	iS = mB
	goto ab
ad:
	eN = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = eN
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = C
	mE = base.B2i32(uint32(aC) < 13)
	if uint32(aC) < 13 {
		cR = y
		bu = bs
		cS = ay
		jn = mE
		a0 = cI
		dj = af
		E = a8
		bv = A
		cT = eM
		v = C
		n = eN
		bw = aC
		a1 = bt
		N = z
		cU = az
		fe = aA
		ff = K
		goto al
	}
	eO = cI
	gy = af
	gz = a8
	iV = A
	eP = 1
	L = eN
	iW = aC
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto bQ
	}
	eQ = L & 3
	if uint32(L) < 4 {
		goto bR
	}
	aE = C
	gA = 0
	iX = 0
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = int64(*(*uint32)(unsafe.Add(a, uint32(aE))))
	bO = 1220703125
	gB = ka*bO + gA
	*(*uint32)(unsafe.Add(a, uint32(aE))) = uint32(gB)
	iY = 4
	iZ = aE + iY
	kb = int64(*(*uint32)(unsafe.Add(a, uint32(iZ))))
	bP = 32
	gC = kb*bO + int64(uint64(gB)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(iZ))) = uint32(gC)
	i0 = aE + 8
	kc = int64(*(*uint32)(unsafe.Add(a, uint32(i0))))
	gD = kc*bO + int64(uint64(gC)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(i0))) = uint32(gD)
	cJ = aE + 12
	kd = int64(*(*uint32)(unsafe.Add(a, uint32(cJ))))
	gE = kd*bO + int64(uint64(gD)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(cJ))) = uint32(gE)
	df = int64(uint64(gE) >> (uint(bP) % 64))
	cK = iX + iY
	if L&-4 != cK {
		aE = aE + 16
		gA = df
		iX = cK
		goto bS
	}
	if eQ == 0 {
		eT = cJ
		a9 = df
		eU = eQ
		eV = cK
		goto bT
	}
	i1 = cJ
	gF = df
	eR = cK
bU:
	cL = C + eR<<2
	gG = gF
	i2 = eQ
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = int64(*(*uint32)(unsafe.Add(a, uint32(cL))))
	gH = ke*1220703125 + gG
	*(*uint32)(unsafe.Add(a, uint32(cL))) = uint32(gH)
	gI = int64(uint64(gH) >> 32)
	eS = i2 - 1
	if eS != 0 {
		cL = cL + 4
		gG = gI
		i2 = eS
		goto bV
	}
	eT = i1
	a9 = gI
	eU = eS
	eV = eR
bT:
	if a9 == 0 {
		cM = eT
		bQ = a9
		cN = eU
		cO = eP
		cP = L
		cQ = eV
		goto q
	}
	*(*uint32)(unsafe.Add(a, uint32(C+L<<2))) = uint32(a9)
	i3 = L + 1
	cM = eT
	bQ = a9
	cN = eU
	cO = i3
	cP = i3
	cQ = eV
q:
	dg = gz - 13
	i4 = base.B2i32(uint64(dg) <= 12)
	if i4 == 0 {
		eO = cM
		gy = bQ
		gz = dg
		iV = cN
		eP = cO
		L = cP
		iW = cQ
		goto bP
	}
	ja = y
	jb = bs
	jc = ay
	jd = i4
	je = cM
	gJ = bQ
	gK = dg
	jf = cN
	fc = cO
	jg = C
	jh = cP
	ji = cQ
	jj = bt
	fd = z
	jk = az
	jl = aA
	jm = K
	goto ai
bQ:
	cM = eO
	bQ = gy
	cN = iV
	cO = eP
	cP = 0
	cQ = iW
	goto q
bR:
	i1 = eO
	gF = 0
	eR = 0
	goto bU
af:
	i5 = 0
	mG = m.G1
	if mG == 2 {
		goto bW
	}
	i6 = i5
bX:
	mN = m.G1
	if mN == 2 {
		goto bY
	}
	i7 = i5
bZ:
	mU = m.G1
	if mU == 0 {
		goto b0
	}
	fb = i6
b1:
	mW = m.G1
	i8 = 0
	if base.B2i32(mW == i8)|base.B2i32(i7 == i8) != 0 {
		goto b2
	}
b3:
	mZ = m.G1
	if mZ == 0 {
		goto b4
	}
b5:
	na = m.G1
	if na == 1 {
		O = eW
		P = eX
		Q = eY
		R = eZ
		S = e0
		F = dh
		G = di
		T = e1
		U = e2
		V = e3
		W = e4
		X = e5
		Y = e6
		Z = e7
		aa = e8
		ab = fa
		ac = 5
		goto a
	}
	goto ag
bW:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	i6 = mM
	goto bX
b6:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = 0
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	i9 = 4
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + i9
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = fb
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + i9
	goto b5
bY:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	i7 = mT
	goto bZ
b0:
	mV = m.G0
	aZ = mV - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 198
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 16944569
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 16946075
	fb = aZ
	goto b1
b2:
	m.StepsLeft = b - 1
	mX = Fn9710(m, 18698112, 17008085, fb)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		goto b6
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(fd)+8)) = fc
	goto ak
am:
	fg = jn
	goto an
ao:
	if fg != 0 {
		fm = a0
		bT = dj
		bU = E
		fn = bv
		bx = n
		fo = bw
		goto r
	}
	dk = E & 7
	jo = 1
	if 8 <= uint64(E) {
		goto b7
	}
	jq = jo
	gM = E
b8:
	jr = jq
	gN = dk
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = jr * 5
	dl = gN - 1
	if dl != 0 {
		jr = js
		gN = dl
		goto b9
	}
	fi = js
	dm = dl
	dn = gM
ca:
	if uint32(fi) < 2 {
		fm = a0
		bT = dm
		bU = dn
		fn = bv
		bx = n
		fo = bw
		goto r
	}
	if n == 0 {
		fs = a0
		dr = dm
		ds = dn
		ft = bv
		fu = cT
		fv = n
		fw = bw
		fx = a1
		fy = cU
		goto s
	}
	fj = n & 3
	ag = base.I64_extend_i32_u(fi)
	if uint32(n) < 4 {
		goto cb
	}
	aF = v
	gO = 0
	jt = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = int64(*(*uint32)(unsafe.Add(a, uint32(aF))))
	gP = kf*ag + gO
	*(*uint32)(unsafe.Add(a, uint32(aF))) = uint32(gP)
	ju = 4
	jv = aF + ju
	kg = int64(*(*uint32)(unsafe.Add(a, uint32(jv))))
	bS = 32
	gQ = kg*ag + int64(uint64(gP)>>(uint(bS)%64))
	*(*uint32)(unsafe.Add(a, uint32(jv))) = uint32(gQ)
	jw = aF + 8
	kh = int64(*(*uint32)(unsafe.Add(a, uint32(jw))))
	gR = kh*ag + int64(uint64(gQ)>>(uint(bS)%64))
	*(*uint32)(unsafe.Add(a, uint32(jw))) = uint32(gR)
	cV = aF + 12
	ki = int64(*(*uint32)(unsafe.Add(a, uint32(cV))))
	gS = ki*ag + int64(uint64(gR)>>(uint(bS)%64))
	*(*uint32)(unsafe.Add(a, uint32(cV))) = uint32(gS)
	do = int64(uint64(gS) >> (uint(bS) % 64))
	cW = jt + ju
	if n&-4 != cW {
		aF = aF + 16
		gO = do
		jt = cW
		goto cc
	}
	if fj == 0 {
		jz = cV
		ba = do
		jA = fj
		jB = cW
		goto cd
	}
	jx = cV
	gT = do
	fk = cW
ce:
	cX = v + fk<<2
	gU = gT
	jy = fj
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = int64(*(*uint32)(unsafe.Add(a, uint32(cX))))
	gV = kj*ag + gU
	*(*uint32)(unsafe.Add(a, uint32(cX))) = uint32(gV)
	gW = int64(uint64(gV) >> 32)
	fl = jy - 1
	if fl != 0 {
		cX = cX + 4
		gU = gW
		jy = fl
		goto cf
	}
	jz = jx
	ba = gW
	jA = fl
	jB = fk
cd:
	if ba == 0 {
		dp = ag
		dq = ba
		aG = n
		goto cg
	}
	*(*uint32)(unsafe.Add(a, uint32(v+n<<2))) = uint32(ba)
	jC = n + 1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = jC
	fm = jz
	bT = ag
	bU = ba
	fn = jA
	bx = jC
	fo = jB
r:
	if bx == 0 {
		fs = fm
		dr = bT
		ds = bU
		ft = fn
		fu = cT
		fv = bx
		fw = fo
		fx = a1
		fy = cU
		goto s
	}
	dp = bT
	dq = bU
	aG = bx
cg:
	by = int32(uint32(a1) >> 5)
	a2 = a1 & 31
	if a2 == 0 {
		goto ch
	}
	nf = *(*int32)(unsafe.Add(a, uint32(v+aG<<2-4)))
	jD = 32 - a2
	cY = jD
	bz = int32(uint32(nf) >> (uint(jD) % 32))
ci:
	jE = 2
	cZ = v + aG<<(uint(jE)%32)
	fp = aG
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = 0
	if a2 == fq {
		bA = fq
		goto t
	}
	if fp == 1 {
		bA = fq
		goto t
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cZ-8)))
	bA = int32(uint32(ng) >> (uint(cY) % 32))
t:
	jF = cZ - 4
	nh = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(cZ+(by<<(uint(jE)%32)-4)))) = int32(int64(nh<<(uint(a2)%32)) | int64(bA))
	c0 = fp - 1
	if c0 != 0 {
		cZ = jF
		fp = c0
		goto cj
	}
	jG = by << 2
	if jG != 0 {
		goto ck
	}
cl:
	c1 = aG + by
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c1
	if bz != 0 {
		goto cm
	}
	fr = c1
cn:
	if uint32(bu) < uint32(fr) {
		jI = fr
		jJ = a2
		gX = dp
		gY = dq
		jK = c0
		jL = cY
		jM = aG
		jN = bA
		jO = bz
		jP = by
		goto at
	}
	fs = a2
	dr = dp
	ds = dq
	ft = c0
	fu = cY
	fv = aG
	fw = bA
	fx = bz
	fy = by
s:
	c2 = N + 8
	fz = fs
	dt = dr
	du = ds
	fA = ft
	fB = fu
	fC = fv
	fD = fw
	fE = fx
	fF = fy
	goto ap
b7:
	jp = jo
	gL = E & 4294967288
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = jp * 390625
	bR = gL - 8
	if bR != 0 {
		jp = fh
		gL = bR
		goto co
	}
	if dk == 0 {
		fi = fh
		dm = dk
		dn = bR
		goto ca
	}
	jq = fh
	gM = bR
	goto b8
cb:
	jx = a0
	gT = 0
	fk = 0
	goto ce
ch:
	cY = 32
	bz = 0
	goto ci
ck:
	base.MemoryFill(m, v, int32(0), jG)
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(v+c1<<2))) = bz
	jH = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = jH
	fr = jH
	goto cn
aq:
	m.StepsLeft = b - 1
	Fn9239(m, cR, cS, c2, bu)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		O = cR
		P = bu
		Q = cS
		R = c2
		S = fz
		F = dt
		G = du
		T = fA
		U = fB
		V = v
		W = fC
		X = fD
		Y = fE
		Z = N
		aa = fF
		ab = ff
		ac = 6
		goto a
	}
	goto ar
as:
	m.G0 = N + 16
	m.StepsLeft = b
	return
au:
	jQ = 0
	nm = m.G1
	if nm == 2 {
		goto cp
	}
	jR = jQ
cq:
	nt = m.G1
	if nt == 2 {
		goto cr
	}
	jS = jQ
cs:
	nA = m.G1
	if nA == 0 {
		goto ct
	}
	fG = jR
cu:
	nC = m.G1
	jT = 0
	if base.B2i32(nC == jT)|base.B2i32(jS == jT) != 0 {
		goto cv
	}
cw:
	nF = m.G1
	if nF == 0 {
		goto cx
	}
cy:
	nQ = m.G1
	if nQ == 1 {
		O = cR
		P = bu
		Q = cS
		R = jI
		S = jJ
		F = gX
		G = gY
		T = jK
		U = jL
		V = v
		W = jM
		X = jN
		Y = jO
		Z = N
		aa = jP
		ab = ff
		ac = 7
		goto a
	}
	goto av
cp:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	jR = ns
	goto cq
cz:
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = 0
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	jU = 4
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + jU
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = fG
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + jU
	goto cy
cr:
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw - 4
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	jS = nz
	goto cs
ct:
	nB = m.G0
	a3 = nB - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = 463
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 16850769
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 16906772
	*(*int32)(unsafe.Add(a, uint32(a3))) = 16778107
	fG = a3
	goto cu
cv:
	m.StepsLeft = b - 1
	nD = Fn9710(m, 18698112, 17008085, fG)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		goto cz
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, iR, iS, iT, iU, iV, ac, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int32
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, al, ff, co, dR, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, jp, jq, jr, js, jt, ju, jv, fF, jw, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var d, l, s, cp, cq, a2, c, t, bq, a3, br, g, e, f, bs, aV int32
	var h, i, j, k, n, o, p, ag, u, q, r, v, w, af, jx, f2 int32
	var bV, bj, jy, f3, dS, jz, f4, jA, jB, jC, jD, jE, jF, cr, a4, bk int32
	var bt, jG, dT, jH, jI, jJ, jK, jL, f5, jM, jN, bD, f6, jO, jP, jQ int32
	var jR, jS, jT, jU, f7, jV, bW, f8, jW, f9, jX, dU, jY, ga, jZ, j0 int32
	var gb, j1, gc, j2, j3, gd, dV, j4, j5, j6, j7, j8, j9, ka, ge, kb int32
	var kc, kd, dW, gf, ke, cs, kf, gg, ct, gh, gi, gj, gk, bE, kg, cu int32
	var kh, bF, ki, dX, gl, gm, kj, dY, dZ, d0, kk, bX, bY, cv, bZ, cw int32
	var kl, km, kn, gn, b0, cx, aW, as, at, aj, au, ko, gp, d1, kp, kq int32
	var kr, b1, ks, kt, ku, ah, kv, gq, kw, kx, b2, ky, kz, bl, gr, kA int32
	var kB, kC, kD, cy, kE, d2, kF, kG, kH, kI, kJ, gs, kK, kL, bG, gt int32
	var kM, kN, kO, kP, kQ, kR, kS, gu, kT, b3, gv, kU, gw, kV, d3, kW int32
	var gx, kX, kY, gy, kZ, gz, k0, k1, gA, d4, k2, k3, k4, k5, k6, k7 int32
	var k8, gB, k9, la, lb, d5, lc, d6, ld, cz, le, cA, lf, lg, lh, li int32
	var bm, lj, gC, lk, ll, bu, lm, ln, lo, lp, bH, bI, lq, lr, ls, lt int32
	var lu, d7, lv, gD, gE, gF, lw, d8, gG, d9, lx, ly, aX, aY, b4, cB int32
	var cC, cD, lz, lA, lB, a5, lC, gH, a6, aZ, lD, lE, gI, lF, gJ, cE int32
	var b5, gK, ea, gL, lG, gM, gN, cF, gO, cG, eb, cH, cI, lH, lI, gP int32
	var a7, bJ, bK, lJ, cJ, lK, cK, lL, lM, lN, ec, lO, cL, lP, a8, lQ int32
	var cM, lR, lS, lT, cN, lU, gQ, ed, lV, cO, lW, lX, lY, b6, lZ, ee int32
	var l4, gR, gS, gT, a9, b7, b8, l5, gU, l6, gV, l7, gW, l8, cP, cQ int32
	var cR, l9, cS, ma, mb, mc, md, me, bL, mf, mg, mh, mi, mj, mk, cT int32
	var ef, eg, eh, gX, ei, ml, mm, mn, mo, mp, mq, mr, gY, ms, gZ, bv int32
	var g0, mt, mu, ej, g1, g2, cU, mv, g3, mw, mx, g4, bw, my, mz, mA int32
	var mB, mC, mD, mE, mF, bM, mG, mH, mI, g5, mJ, g6, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, mK, mL, mM, ek, mN, g7, c3, c4, b9, aw, am, an int32
	var ao, ap, aq, mO, c5, mP, mQ, mR, mS, ai, mT, g8, mU, mV, bx, mW int32
	var c6, mX, mY, mZ, c7, c8, m0, m1, g9, bN, m2, m3, ha, el, m4, hb int32
	var hc, hd, em, en, m5, he, m6, m7, ca, m8, m9, c9, hf, na, nb, nc int32
	var hg, eo, da, nd, ne, hh, bO, nf, ep, ng, hi, nh, eq, er, ni, cb int32
	var db, dc, nj, hj, nk, nl, nm, nn, hk, no, dd, de, np, nq, nr, hl int32
	var hm, ns, hn, ho, hp, df, dg, nt, dh, nu, nv, nw, nx, bn, ny, hq int32
	var nz, nA, bo, nB, di, nC, nD, nE, dj, dk, nF, nG, hr, hs, nH, ht int32
	var hu, cc, dl, nI, nJ, nK, es, nL, hv, dm, dn, ba, cd, bb, bc, bd int32
	var be, bf, nM, do, nN, nO, nP, nQ, ar, nR, hw, nS, nT, a0, nU, dp int32
	var nV, nW, nX, dq, dr, nY, nZ, hx, bP, n0, n1, hy, n2, n3, ce, n4 int32
	var n5, n6, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, n7, hz, bg, dC int32
	var dD, by, dE, bQ, cf, cg, ch, ci, n8, n9, hA, oa, dF, hB, ob, oc int32
	var hC, et, od, dG, eu, dH, dI, dJ, ev, oe, dK, of, og, oh, oi, oj int32
	var bz, ok, ol, om, on, oo, op, oq, dL, ew, ex, ey, ez, hD, eA, or int32
	var os, ot, ou, ov, ow, ox, hE, oy, hF, bA, hG, oz, oA, eB, hH, hI int32
	var dM, oB, hJ, oC, oD, hK, bp, oE, oF, oG, oH, oI, oJ, oK, oL, bB int32
	var oM, oN, oO, hL, oP, hM, oQ, hN, ax, aD, ak, aE, dN, cj, ay, aF int32
	var ck, cl, aG, av, aH, aI, az, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aA, aS, aT, aB, aC, aU, oR, hO, oS, oT, oU, oV, hP, bR, oW, eC int32
	var oX, eD, eE, hQ, hR, bS, a1, bh, bi, oY, hS, oZ, o0, hT, o1, o2 int32
	var cm, o3, hU, o4, o5, o6, bC, o7, hV, dO, dP, o8, eF, o9, pa, pb int32
	var pc, pd, hW, pe, pf, bT, hX, pg, ph, pi, pj, pk, pl, pm, hY, pn int32
	var cn, hZ, po, h0, pp, eG, pq, h1, pr, ps, h2, pt, h3, pu, pv, h4 int32
	var eH, pw, px, py, pz, pA, pB, pC, h5, pD, pE, pF, eI, pG, dQ, pH int32
	var h6, h7, h8, pI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, pJ, h9, pK, pL, pM, pN, pO, pP, pQ, ia, pR, pS, pT, pU int32
	var pV, pW, pX, ib, pY, pZ, bU, fd, p0, ic, p1, p2, p3, p4, p5, p6 int32
	var p7, p8, id, p9, qa, qb, qc, qd, qe, qf, ie, ig, ih, ii, ij, ik int32
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, qg, iJ, qh, qi, qj, qk, ql, qm int32
	var qn, iK, qo, qp, qq, qr, qs, qt, qu, iL, qv, qw, fe, qx, iM, iN int32
	var qy, qz, qA, qB, qC, qD, qE, qF, iO, qG, qH, qI, qJ, qK, qL, qM int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, qN, qO int32
	var qP, qQ, qR, qS, ad, qT, qU, qV int32
	var qW, qX, iP, iQ, qY, qZ, q0, q1, q2, q3, q4, q5 int64
	_, _ = p1, qy
	ae = 0
	iR = m.G1
	if iR == 2 {
		goto v
	}
	al = l0
	ff = l1
	co = l2
	dR = l3
	fg = ae
	fh = ae
	fi = ae
	fj = ae
	fk = ae
	fl = ae
	fm = ae
	fn = ae
	fo = ae
	fp = ae
	fq = ae
	fr = ae
	fs = ae
	ft = ae
	fu = ae
	fv = ae
	fw = ae
	fx = ae
	fy = ae
	fz = ae
	fA = ae
	fB = ae
	fC = ae
	fD = ae
	fE = ae
w:
	jp = m.G1
	if jp == 2 {
		goto x
	}
	fF = ae
y:
	jw = m.G1
	if jw == 0 {
		goto z
	}
	fJ = dR
	fK = fg
	fL = fi
	fM = fm
	fN = fn
	fO = fo
	fP = fp
	fQ = fr
	fR = fs
	fS = ft
	fT = fu
	fU = fv
	fV = fw
	fW = fx
	fX = fz
	fY = fA
	fZ = fB
	f0 = fC
	f1 = fD
A:
	d = al
	l = ff
	s = co
	cp = fJ
	cq = fK
	a2 = fh
	c = fL
	t = fF
	bq = fj
	a3 = fk
	br = fl
	g = fM
	e = fN
	f = fO
	bs = fP
	aV = fq
	h = fQ
	i = fR
	j = fS
	k = fT
	n = fU
	o = fV
	p = fW
	ag = fy
	u = fX
	q = fY
	r = fZ
	v = f0
	w = f1
	af = fE
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G1
	if jx == 0 {
		goto B
	}
	bV = cp
	bj = cq
C:
	jy = m.G1
	if jy == 0 {
		goto D
	}
	dS = bV
E:
	jz = m.G1
	f4 = 0
	if base.B2i32(jz == f4)|base.B2i32(t == f4) != 0 {
		goto F
	}
G:
	jB = m.G1
	if jB == 0 {
		goto H
	}
	cr = dS
	a4 = bq
	bk = br
	bt = bs
I:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(t == 1) != 0 {
		goto J
	}
	cs = cr
K:
	kf = m.G1
	if kf == 0 {
		goto L
	}
	bX = cs
	bY = bj
	cv = a2
	bZ = a3
	cw = aV
M:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(t == 2) != 0 {
		goto N
	}
O:
	kn = m.G1
	if kn == 0 {
		ds = bX
		dt = bY
		du = cv
		dv = a4
		dw = bZ
		dx = bk
		dy = bt
		dz = cw
		dA = ag
		dB = af
		goto d
	}
	gn = bX
	b0 = bY
	cx = cv
	aW = a4
	as = bZ
	at = bk
	aj = bt
	au = cw
P:
	ko = m.G1
	if ko == 0 {
		goto Q
	}
	d1 = gn
R:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(t == 3) != 0 {
		goto S
	}
T:
	kr = m.G1
	if kr != 0 {
		goto U
	}
	b1 = c + 56
V:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(t == 4) != 0 {
		goto W
	}
	ah = cx
X:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(t == 5) != 0 {
		goto Y
	}
	b2 = b1
Z:
	ky = m.G1
	kz = m.G1
	if kz != 0 {
		goto aa
	}
	bl = base.B2i32(b2 == 0)
ab:
	if bl != 0 {
		goto ac
	}
	gr = 1
ad:
	if gr != 0 {
		goto ae
	}
af:
	kC = m.G1
	if kC == 0 {
		goto ag
	}
	cy = b2
ah:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(t == 7) != 0 {
		goto ai
	}
	d6 = cy
aj:
	ld = m.G1
	if ld != 0 {
		goto ak
	}
	cz = base.B2i32(d6 == 0)
al:
	le = m.G1
	if le == 0 {
		goto am
	}
	cA = cz
an:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(t == 8) != 0 {
		goto ao
	}
ap:
	lh = m.G1
	if lh == 0 {
		goto aq
	}
	bm = cA
ar:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(t == 9) != 0 {
		goto as
	}
	bu = bl
at:
	lm = m.G1
	if lm == 0 {
		goto au
	}
	bH = bu
	bI = aW
av:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(t == 10) != 0 {
		goto aw
	}
ax:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(t == 11) != 0 {
		goto ay
	}
	d7 = bm
az:
	lv = m.G1
	if lv == 0 {
		ax = d
		aD = l
		ak = s
		aE = d7
		dN = bH
		cj = ah
		ay = c
		aF = t
		ck = bI
		cl = as
		aG = at
		av = g
		aH = e
		aI = f
		az = aj
		aJ = au
		aK = h
		aL = i
		aM = j
		aN = k
		aO = n
		aP = o
		aQ = p
		aR = ag
		aA = u
		aS = q
		aT = r
		aB = v
		aC = w
		aU = af
		goto e
	}
	gD = d7
	gE = bH
	gF = bI
aA:
	lw = m.G1
	if lw == 0 {
		goto aB
	}
	aX = gD
	aY = gE
	b4 = gF
	cB = as
	cC = at
	cD = au
aC:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(t == 12) != 0 {
		goto aD
	}
	a5 = cC
aE:
	lC = m.G1
	if lC == 0 {
		goto aF
	}
	a6 = cB
	aZ = cD
aG:
	lD = m.G1
	if lD == 0 {
		goto aH
	}
	cG = aX
	eb = b4
	cH = ag
	cI = af
aI:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(t == 13) != 0 {
		goto aJ
	}
aK:
	gP = cG
	a7 = eb
	bJ = cH
	bK = cI
aL:
	lJ = m.G1
	if lJ != 0 {
		goto aM
	}
	cJ = base.B2i32(a5 == 0)
aN:
	lK = m.G1
	if lK == 0 {
		goto aO
	}
	cK = cJ
aP:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(t == 14) != 0 {
		goto aQ
	}
	ec = cK
aR:
	lO = m.G1
	if lO == 0 {
		a9 = ec
		b7 = aY
		b8 = a7
		goto b
	}
	cL = ec
aS:
	lP = m.G1
	if lP != 0 {
		goto aT
	}
	a8 = base.B2i32(a6 == 33)
aU:
	lQ = m.G1
	if lQ == 0 {
		goto aV
	}
	cM = cL
aW:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(t == 15) != 0 {
		goto aX
	}
	cN = cM
aY:
	lU = m.G1
	if cN != 0 {
		goto aZ
	}
	gQ = 1
a0:
	if gQ == 0 {
		a9 = cN
		b7 = a8
		b8 = a7
		goto b
	}
	ed = cN
i:
	lV = m.G1
	if lV != 0 {
		goto a1
	}
	cO = c + 44
a2:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(t == 16) != 0 {
		goto a3
	}
	b6 = cO
a4:
	lZ = m.G1
	if lZ == 0 {
		goto a5
	}
	gS = a8
	gT = a7
a6:
	a9 = b6
	b7 = gS
	b8 = gT
b:
	l5 = m.G1
	if l5 == 0 {
		goto a7
	}
	cP = b7
	cQ = b8
	cR = a6
a8:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(t == 17) != 0 {
		goto a9
	}
	g6 = a9
ba:
	cV = g6
	cW = cP
	cX = cQ
	cY = cR
	cZ = a5
	c0 = aZ
	c1 = bJ
	c2 = bK
bb:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(t == 18) != 0 {
		goto bc
	}
	ek = cV
bd:
	mN = m.G1
	if mN == 0 {
		ax = d
		aD = l
		ak = s
		aE = ek
		dN = cW
		cj = ah
		ay = c
		aF = t
		ck = cX
		cl = cY
		aG = cZ
		av = g
		aH = e
		aI = f
		az = aj
		aJ = c0
		aK = h
		aL = i
		aM = j
		aN = k
		aO = n
		aP = o
		aQ = p
		aR = c1
		aA = u
		aS = q
		aT = r
		aB = v
		aC = w
		aU = c2
		goto e
	}
	g7 = ek
	c3 = cW
	c4 = ah
	b9 = cX
	aw = cY
	am = cZ
	an = aj
	ao = c0
	ap = c1
	aq = c2
be:
	mO = m.G1
	if mO != 0 {
		goto bf
	}
	c5 = c + 56
bg:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(t == 19) != 0 {
		goto bh
	}
bi:
	mR = m.G1
	if mR == 0 {
		goto bj
	}
	ai = c5
bk:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(t == 20) != 0 {
		goto bl
	}
	bx = c4
bm:
	mW = m.G1
	if mW != 0 {
		goto bn
	}
	c6 = base.B2i32(bx == 0)
bo:
	mX = m.G1
	if mX == 0 {
		goto bp
	}
	c7 = c6
	c8 = b9
bq:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(t == 21) != 0 {
		goto br
	}
bs:
	g9 = c7
	bN = c8
bt:
	m2 = m.G1
	if m2 == 0 {
		goto bu
	}
	em = g9
	en = bx
bv:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(t == 22) != 0 {
		goto bw
	}
	ca = en
bx:
	m8 = m.G1
	m9 = m.G1
	if m9 != 0 {
		goto by
	}
	c9 = base.B2i32(ca == 0)
bz:
	if c9 != 0 {
		goto bA
	}
	hf = 1
bB:
	if hf != 0 {
		goto bC
	}
bD:
	nc = m.G1
	if nc == 0 {
		goto bE
	}
	eo = c9
	da = ca
bF:
	nd = m.G1
	if nd == 0 {
		goto bG
	}
	cb = eo
	db = da
	dc = bN
bH:
	nj = m.G1
	if cb != 0 {
		goto bI
	}
	hj = 1
bJ:
	if hj != 0 {
		goto bK
	}
bL:
	nn = m.G1
	if nn == 0 {
		goto bM
	}
	dd = cb
	de = db
bN:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(t == 25) != 0 {
		goto bO
	}
bP:
	nr = m.G1
	if nr == 0 {
		goto bQ
	}
bR:
	hl = dd
	hm = de
bS:
	ns = m.G1
	if ns == 0 {
		goto bT
	}
	ho = hl
bU:
	hp = ho
	df = hm
	dg = dc
bV:
	nt = m.G1
	if nt != 0 {
		goto bW
	}
	dh = c + 44
bX:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(t == 26) != 0 {
		goto bY
	}
bZ:
	nw = m.G1
	if nw == 0 {
		goto b0
	}
	bn = dh
b1:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(t == 27) != 0 {
		goto b2
	}
	bo = df
b3:
	nB = m.G1
	if nB != 0 {
		goto b4
	}
	di = base.B2i32(bo == 0)
b5:
	nC = m.G1
	if nC == 0 {
		goto b6
	}
	dj = di
	dk = aw
b7:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(t == 28) != 0 {
		goto b8
	}
b9:
	hr = dj
	hs = dk
ca:
	nH = m.G1
	if nH == 0 {
		goto cb
	}
	cc = hr
	dl = hs
cc:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(t == 29) != 0 {
		goto cd
	}
	es = ai
ce:
	nL = m.G1
	if nL == 0 {
		ax = d
		aD = l
		ak = s
		aE = es
		dN = bn
		cj = bo
		ay = c
		aF = t
		ck = cc
		cl = dl
		aG = am
		av = g
		aH = e
		aI = f
		az = an
		aJ = ao
		aK = h
		aL = i
		aM = j
		aN = k
		aO = n
		aP = o
		aQ = p
		aR = ap
		aA = u
		aS = q
		aT = r
		aB = v
		aC = w
		aU = aq
		goto e
	}
	hv = es
	dm = bn
	dn = bo
	ba = cc
	cd = dl
	bb = am
	bc = an
	bd = ao
	be = ap
	bf = aq
cf:
	nM = m.G1
	if nM != 0 {
		goto cg
	}
	do = c + 56
ch:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(t == 30) != 0 {
		goto ci
	}
cj:
	nP = m.G1
	if nP == 0 {
		goto ck
	}
	ar = do
cl:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(t == 31) != 0 {
		goto cm
	}
	a0 = dn
cn:
	nU = m.G1
	if nU != 0 {
		goto co
	}
	dp = base.B2i32(a0 == 0)
cp:
	nV = m.G1
	if nV == 0 {
		goto cq
	}
	dq = dp
	dr = cd
cr:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(t == 32) != 0 {
		goto cs
	}
ct:
	hx = dq
	bP = dr
cu:
	n0 = m.G1
	if n0 == 0 {
		goto cv
	}
	ce = hx
cw:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(t == 33) != 0 {
		goto cx
	}
cy:
	n6 = m.G1
	if n6 == 0 {
		bg = ar
		dC = ce
		dD = a0
		by = ba
		dE = bP
		bQ = bb
		cf = bc
		cg = bd
		ch = be
		ci = bf
		goto j
	}
	ds = ar
	dt = ce
	du = a0
	dv = ba
	dw = bP
	dx = bb
	dy = bc
	dz = bd
	dA = be
	dB = bf
d:
	n7 = m.G1
	if n7 != 0 {
		goto cz
	}
	hz = 0
cA:
	bg = hz
	dC = dt
	dD = du
	by = dv
	dE = dw
	bQ = dx
	cf = dy
	cg = dz
	ch = dA
	ci = dB
j:
	n8 = m.G1
	if n8 == 0 {
		goto cB
	}
	dG = dC
	eu = dD
	dH = by
	dI = dE
	dJ = bQ
	ev = cf
cC:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(t == 34) != 0 {
		goto cD
	}
	hM = bg
cE:
	oQ = m.G1
	if oQ != 0 {
		goto cF
	}
	hN = 1
cG:
	ax = d
	aD = l
	ak = s
	aE = hM
	dN = dG
	cj = eu
	ay = c
	aF = t
	ck = dH
	cl = dI
	aG = dJ
	av = g
	aH = e
	aI = f
	az = hN
	aJ = cg
	aK = h
	aL = i
	aM = j
	aN = k
	aO = n
	aP = o
	aQ = p
	aR = ch
	aA = u
	aS = q
	aT = r
	aB = v
	aC = w
	aU = ci
e:
	oR = m.G1
	if oR == 0 {
		goto cH
	}
	bS = dN
	a1 = cj
	bh = ck
	bi = cl
cI:
	oY = m.G1
	if oY|bi == 0 {
		goto cJ
	}
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(aF == 35) != 0 {
		goto cK
	}
cL:
	hT = aE
cM:
	o1 = m.G1
	if o1 == 0 {
		goto cN
	}
	cm = hT
cO:
	o3 = m.G1
	if cm != 0 {
		goto cP
	}
	hU = 1
cQ:
	if hU != 0 {
		goto cR
	}
	h7 = cm
	h8 = bS
cS:
	pI = m.G1
	if pI == 0 {
		goto cT
	}
	eJ = ax
	eK = aD
	eL = ak
	eM = h7
	eN = h8
	eO = a1
	eP = ay
	eQ = aF
	eR = bh
	eS = bi
	eT = aG
	eU = av
	eV = aH
	eW = aI
	eX = az
	eY = aJ
	eZ = aK
	e0 = aL
	e1 = aM
	e2 = aN
	e3 = aO
	e4 = aP
	e5 = aQ
	e6 = aR
	e7 = aA
	e8 = aS
	e9 = aT
	fa = aB
	fb = aC
	fc = aU
cU:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(eQ == 38) != 0 {
		goto cV
	}
cW:
	qf = m.G1
	if qf == 0 {
		goto cX
	}
	ie = eJ
	ig = eK
	ih = eL
	ii = eM
	ij = eN
	ik = eO
	il = eP
	im = eQ
	in = eR
	io = eS
	ip = eT
	iq = eU
	ir = eV
	is = eW
	it = eX
	iu = eY
	iv = eZ
	iw = e0
	ix = e1
	iy = e2
	iz = e3
	iA = e4
	iB = e5
	iC = e6
	iD = e7
	iE = e8
	iF = e9
	iG = fa
	iH = fb
	iI = fc
cY:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(im == 39) != 0 {
		goto cZ
	}
c0:
	qM = m.G1
	if qM == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 116
	iV = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(ac)))
	iX = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	i1 = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	i2 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	i3 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	i4 = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	i5 = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	i6 = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	i7 = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	i8 = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	i9 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	ja = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	jb = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	jc = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	jd = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	je = *(*int32)(unsafe.Add(a, uint32(ac)+76))
	jf = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	jg = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	jh = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	ji = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	jj = *(*int32)(unsafe.Add(a, uint32(ac)+96))
	jk = *(*int32)(unsafe.Add(a, uint32(ac)+100))
	jl = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	jm = *(*int32)(unsafe.Add(a, uint32(ac)+108))
	jn = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	jo = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	al = iW
	ff = jo
	co = iX
	dR = iY
	fg = iZ
	fh = i1
	fi = i0
	fj = i2
	fk = i3
	fl = i4
	fm = i5
	fn = i6
	fo = i7
	fp = i8
	fq = i9
	fr = ja
	fs = jb
	ft = jc
	fu = jd
	fv = je
	fw = jf
	fx = jg
	fy = jh
	fz = ji
	fA = jj
	fB = jk
	fC = jl
	fD = jm
	fE = jn
	goto w
a:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = ab
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 4
	qS = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(ad)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(ad)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(ad)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(ad)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(ad)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(ad)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(ad)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(ad)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(ad)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(ad)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(ad)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(ad)+96)) = W
	*(*int32)(unsafe.Add(a, uint32(ad)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(ad)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(ad)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+112)) = aa
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 116
	m.StepsLeft = b
	return 0
x:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	fF = jv
	goto y
z:
	fG = m.G0
	fH = fG - 80
	m.G0 = fH
	fI = dR + 1
	fJ = fI
	fK = fG
	fL = fH
	fM = al + 196
	fN = al + 4
	fO = al + 276
	fP = 0
	fQ = al + 172
	fR = al + 184
	fS = fI & 65535
	fT = al + 28
	fU = al + 192
	fV = al + 188
	fW = al + 288
	fX = al + 156
	fY = al + 336
	fZ = al + 472
	f0 = co + 10
	f1 = co + 9
	goto A
B:
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = f2
	bj = base.B2i32(f2 == 116)
	goto C
D:
	if bj != 0 {
		gn = bV
		b0 = bj
		cx = a2
		aW = bq
		as = a3
		at = br
		aj = bs
		au = aV
		goto P
	}
	f3 = base.B2i32(bV != 166)
	if bV != 166 {
		g7 = f3
		c3 = bj
		c4 = a2
		b9 = bq
		aw = a3
		am = br
		an = bs
		ao = aV
		ap = ag
		aq = af
		goto be
	}
	dS = f3
	goto E
F:
	m.StepsLeft = b - 1
	Fn9258(m, d)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		x = d
		y = l
		z = s
		A = dS
		B = bj
		C = a2
		D = c
		E = bq
		F = a3
		G = br
		H = g
		I = e
		J = f
		K = bs
		L = aV
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 0
		goto a
	}
	goto G
H:
	jC = *(*int32)(unsafe.Add(a, uint32(n)))
	jD = *(*int32)(unsafe.Add(a, uint32(o)))
	jE = *(*int32)(unsafe.Add(a, uint32(i)))
	jF = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = jF
	a4 = jD
	bk = jC
	bt = jE
	goto I
J:
	dT = 0
	jH = m.G1
	if jH == 2 {
		goto c2
	}
	bD = cr
	f6 = dT
c3:
	jO = m.G1
	if jO == 2 {
		goto c4
	}
	f7 = dT
c5:
	jV = m.G1
	if jV == 0 {
		goto c6
	}
	bW = f6
	f8 = dT
c7:
	jW = m.G1
	if jW == 0 {
		goto c8
	}
	dU = bD
c9:
	jY = m.G1
	ga = 0
	if base.B2i32(jY == ga)|base.B2i32(f7 == ga) != 0 {
		goto da
	}
db:
	j0 = m.G1
	if j0 == 0 {
		goto dc
	}
	gb = dU
dd:
	j1 = m.G1
	if j1 == 0 {
		goto de
	}
	gc = gb
df:
	j2 = m.G1
	if j2 == 0 {
		goto dg
	}
	gd = bW
dh:
	dV = gd
k:
	j4 = m.G1
	if j4 == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gf = 1
	ke = m.G1
	if ke == gf {
		x = d
		y = l
		z = s
		A = cr
		B = bj
		C = a2
		D = c
		E = a4
		F = a3
		G = bk
		H = g
		I = e
		J = f
		K = bt
		L = aV
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = gf
		goto a
	}
	cs = dW
	goto K
c2:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 8
	jL = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(f5)))
	jN = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	bD = jM
	f6 = jN
	goto c3
dj:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = dU
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = bW
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 8
	dW = 0
	goto f
c4:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	f7 = jU
	goto c5
c6:
	bW = 0
	f8 = bD - 1
	goto c7
c8:
	switch f8 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		dV = bW
		goto k
	default:
		gc = bD
		goto df
	case 26, 156, 158, 159, 160, 161, 162, 163:
		gb = bD
		goto dd
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bD*12)+uint32(_consts[82])))
	jX = base.B2i32(f9 == 0)
	if f9 == 0 {
		dV = bW
		goto k
	}
	dU = jX
	goto c9
da:
	m.StepsLeft = b - 1
	Fn9640(m, 16915064, 16906871, 13365, 16833850)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		goto dj
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
de:
	dW = 1
	goto f
dg:
	j3 = *(*int32)(unsafe.Add(a, uint32(gc*12)+uint32(_consts[82])))
	gd = base.B2i32(j3 == 0)
	goto dh
di:
	dW = dV
	goto f
L:
	if cs != 0 {
		hv = cs
		dm = bj
		dn = a2
		ba = a4
		cd = a3
		bb = bk
		bc = bt
		bd = aV
		be = ag
		bf = af
		goto cf
	}
	gg = p
	ct = 0
	gh = aV
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = gg
	gj = gh
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = 20
	bE = *(*int32)(unsafe.Add(a, uint32(gi)))
	kg = base.B2i32(bE == 0)
	if bE == 0 {
		dY = gk
		dZ = kg
		d0 = gj
		goto l
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bE+30))))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(bE+28))))
	bF = kh & 2
	if bF == 0 {
		goto dm
	}
	dX = 1
	gl = base.B2i32(cu&dX == 0)
	if cu&dX == 0 {
		gg = bE
		ct = dX
		gh = bF
		goto dk
	}
	gm = 9
	kj = base.B2i32(ct&1 == 0)
	if ct&1 == 0 {
		ds = kj
		dt = gm
		du = gl
		dv = a4
		dw = ct
		dx = bk
		dy = bt
		dz = bF
		dA = ag
		dB = af
		goto d
	}
	dY = gm
	dZ = gl
	d0 = bF
l:
	kk = *(*int32)(unsafe.Add(a, uint32(h)))
	bX = a4 - kk
	bY = dY
	cv = dZ
	bZ = bk - a4
	cw = d0
	goto M
dm:
	ki = base.B2i32(cu&1 == 0)
	if cu&1 == 0 {
		gi = bE
		gj = bF
		goto dl
	}
	dY = gk
	dZ = ki
	d0 = bF
	goto l
N:
	m.StepsLeft = b - 1
	Fn9114(m, e, f, bX, bZ, bY)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		x = d
		y = l
		z = s
		A = bX
		B = bY
		C = cv
		D = c
		E = a4
		F = bZ
		G = bk
		H = g
		I = e
		J = f
		K = bt
		L = cw
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 2
		goto a
	}
	goto O
Q:
	gp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gp
	qW = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = qW
	d1 = gp
	goto R
S:
	m.StepsLeft = b - 1
	Fn9258(m, d)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		x = d
		y = l
		z = s
		A = d1
		B = b0
		C = cx
		D = c
		E = aW
		F = as
		G = at
		H = g
		I = e
		J = f
		K = aj
		L = au
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 3
		goto a
	}
	goto T
U:
	b1 = d1
	goto V
W:
	m.StepsLeft = b - 1
	kt = Fn9404(m, d, b1)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		x = d
		y = l
		z = s
		A = b1
		B = b0
		C = cx
		D = c
		E = aW
		F = as
		G = at
		H = g
		I = e
		J = f
		K = aj
		L = au
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 4
		goto a
	}
	ah = kt
	goto X
Y:
	gq = 1
	m.StepsLeft = b - 1
	kw = Fn9467(m, d, l, ah, gq)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == gq {
		x = d
		y = l
		z = s
		A = b1
		B = b0
		C = ah
		D = c
		E = aW
		F = as
		G = at
		H = g
		I = e
		J = f
		K = aj
		L = au
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 5
		goto a
	}
	b2 = kw
	goto Z
aa:
	bl = b0
	goto ab
ac:
	gr = ky
	goto ad
ae:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(t == 6) != 0 {
		goto dn
	}
do:
	goto af
dn:
	m.StepsLeft = b - 1
	Fn9375(m, d, b2, ah)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		x = d
		y = l
		z = s
		A = b2
		B = bl
		C = ah
		D = c
		E = aW
		F = as
		G = at
		H = g
		I = e
		J = f
		K = aj
		L = au
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 6
		goto a
	}
	goto do
ag:
	kD = *(*int32)(unsafe.Add(a, uint32(g)))
	cy = kD
	goto ah
ai:
	d2 = 0
	kF = m.G1
	if kF == 2 {
		goto dp
	}
	bG = cy
	gt = d2
dq:
	kM = m.G1
	if kM == 2 {
		goto dr
	}
	gu = d2
ds:
	kT = m.G1
	if kT == 0 {
		goto dt
	}
	b3 = gt
	gv = d2
du:
	kU = m.G1
	if kU == 0 {
		goto dv
	}
	d3 = bG
dw:
	kW = m.G1
	gx = 0
	if base.B2i32(kW == gx)|base.B2i32(gu == gx) != 0 {
		goto dx
	}
dy:
	kY = m.G1
	if kY == 0 {
		goto dz
	}
	gy = d3
dA:
	kZ = m.G1
	if kZ == 0 {
		goto dB
	}
	gz = gy
dC:
	k0 = m.G1
	if k0 == 0 {
		goto dD
	}
	gA = b3
dE:
	d4 = gA
m:
	k2 = m.G1
	if k2 == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lc = m.G1
	if lc == 1 {
		x = d
		y = l
		z = s
		A = cy
		B = bl
		C = ah
		D = c
		E = aW
		F = as
		G = at
		H = g
		I = e
		J = f
		K = aj
		L = au
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 7
		goto a
	}
	d6 = d5
	goto aj
dp:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 8
	kJ = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(gs)))
	kL = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	bG = kK
	gt = kL
	goto dq
dG:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = 0
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = d3
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = b3
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 8
	d5 = 0
	goto g
dr:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	gu = kS
	goto ds
dt:
	b3 = 0
	gv = bG - 1
	goto du
dv:
	switch gv {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		d4 = b3
		goto m
	default:
		gz = bG
		goto dC
	case 26, 156, 158, 159, 160, 161, 162, 163:
		gy = bG
		goto dA
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bG*12)+uint32(_consts[82])))
	kV = base.B2i32(gw == 0)
	if gw == 0 {
		d4 = b3
		goto m
	}
	d3 = kV
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn9640(m, 16915064, 16906871, 13365, 16833850)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		goto dG
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	d5 = 1
	goto g
dD:
	k1 = *(*int32)(unsafe.Add(a, uint32(gz*12)+uint32(_consts[82])))
	gA = base.B2i32(k1 == 0)
	goto dE
dF:
	d5 = d4
	goto g
ak:
	cz = d6
	goto al
am:
	if cz != 0 {
		gD = cz
		gE = bl
		gF = aW
		goto aA
	}
	cA = c + 44
	goto an
ao:
	m.StepsLeft = b - 1
	Fn9293(m, cA, d, 14, 4, 131, j)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		x = d
		y = l
		z = s
		A = cA
		B = bl
		C = ah
		D = c
		E = aW
		F = as
		G = at
		H = g
		I = e
		J = f
		K = aj
		L = au
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 8
		goto a
	}
	goto ap
aq:
	li = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = li
	goto ar
as:
	gC = 1
	m.StepsLeft = b - 1
	lk = Fn9349(m, d, bm, gC)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == gC {
		x = d
		y = l
		z = s
		A = bm
		B = bl
		C = ah
		D = c
		E = aW
		F = as
		G = at
		H = g
		I = e
		J = f
		K = aj
		L = au
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 9
		goto a
	}
	bu = lk
	goto at
au:
	ln = base.B2i32(bu == 0)
	if bu == 0 {
		cV = bm
		cW = bu
		cX = ln
		cY = as
		cZ = at
		c0 = au
		c1 = ag
		c2 = af
		goto bb
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	lp = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	bH = lp
	bI = lo
	goto av
aw:
	m.StepsLeft = b - 1
	Fn9114(m, e, f, bI, bH, 295)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		x = d
		y = l
		z = s
		A = bm
		B = bH
		C = ah
		D = c
		E = bI
		F = as
		G = at
		H = g
		I = e
		J = f
		K = aj
		L = au
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 10
		goto a
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	lt = Fn9263(m, d, ah, 0, bm)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		x = d
		y = l
		z = s
		A = bm
		B = bH
		C = ah
		D = c
		E = bI
		F = as
		G = at
		H = g
		I = e
		J = f
		K = aj
		L = au
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 11
		goto a
	}
	d7 = lt
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 69
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d8
	gG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d9 = gG - 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d9
	lx = *(*int32)(unsafe.Add(a, uint32(q)))
	ly = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = d8
	aY = d9 - d8
	b4 = d9
	cB = gG
	cC = lx
	cD = ly
	goto aC
aD:
	m.StepsLeft = b - 1
	lA = Fn9127(m, cC, aX, aY, cD)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		x = d
		y = l
		z = s
		A = aX
		B = aY
		C = ah
		D = c
		E = b4
		F = cB
		G = cC
		H = g
		I = e
		J = f
		K = aj
		L = cD
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ag
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = af
		ab = 12
		goto a
	}
	a5 = lA
	goto aE
aF:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cB-2))))
	a6 = gH
	aZ = base.B2i32(gH == 63)
	goto aG
aH:
	if aZ == 0 {
		goto dH
	}
dI:
	if a5 != 0 {
		goto dJ
	}
	gI = 151
dK:
	lF = *(*int32)(unsafe.Add(a, uint32(h)))
	if aX == b4 {
		goto dL
	}
	gJ = 0
	cE = aX
	b5 = aY
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b5) < 8 {
		goto dN
	}
	gK = 8
	qX = *(*int64)(unsafe.Add(a, uint32(cE)))
	iP = qX ^ base.I64_extend_i32_u(gJ)*72340172838076673
	iQ = -9187201950435737472
	if (72340172838076672-iP|iP)&iQ == iQ {
		cE = cE + gK
		b5 = b5 - gK
		goto dM
	}
dO:
	ea = 0
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = ea + cE
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if lG == gJ {
		gN = gL
		goto dQ
	}
	gM = ea + 1
	if b5 != gM {
		ea = gM
		goto dP
	}
dR:
	gN = 0
dQ:
	cF = gN
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aX
	if cF != 0 {
		goto dT
	}
	gO = aY
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gO
	qY = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = qY
	cG = c + 32
	eb = cF
	cH = gI
	cI = aX - lF
	goto aI
dH:
	lE = base.B2i32(a6 != 33)
	if a6 != 33 {
		gP = aX
		a7 = b4
		bJ = lE
		bK = af
		goto aL
	}
	goto dI
dJ:
	gI = 150
	goto dK
dL:
	cF = 0
	goto dS
dN:
	if b5 == 0 {
		goto dR
	}
	goto dO
dT:
	gO = cF - aX
	goto dU
aJ:
	m.StepsLeft = b - 1
	Fn9118(m, e, f, cI, aY, cH, cG)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		x = d
		y = l
		z = s
		A = cG
		B = aY
		C = ah
		D = c
		E = eb
		F = a6
		G = a5
		H = g
		I = e
		J = f
		K = aj
		L = aZ
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = cH
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = cI
		ab = 13
		goto a
	}
	goto aK
aM:
	cJ = gP
	goto aN
aO:
	if cJ != 0 {
		cL = cJ
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 45
	cK = c + 44
	goto aP
aQ:
	m.StepsLeft = b - 1
	lM = Fn9378(m, d, cK)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		x = d
		y = l
		z = s
		A = cK
		B = aY
		C = ah
		D = c
		E = a7
		F = a6
		G = a5
		H = g
		I = e
		J = f
		K = aj
		L = aZ
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = bJ
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = bK
		ab = 14
		goto a
	}
	ec = lM
	goto aR
aT:
	a8 = aY
	goto aU
aV:
	if a8 != 0 {
		ed = cL
		goto i
	}
	if aZ != 0 {
		ed = cL
		goto i
	}
	cM = c + 44
	goto aW
aX:
	m.StepsLeft = b - 1
	lS = Fn9309(m, d, cM)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		x = d
		y = l
		z = s
		A = cM
		B = a8
		C = ah
		D = c
		E = a7
		F = a6
		G = a5
		H = g
		I = e
		J = f
		K = aj
		L = aZ
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = bJ
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = bK
		ab = 15
		goto a
	}
	cN = lS
	goto aY
aZ:
	gQ = lU
	goto a0
a1:
	cO = ed
	goto a2
a3:
	m.StepsLeft = b - 1
	lX = Fn9310(m, d, cO)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		x = d
		y = l
		z = s
		A = cO
		B = a8
		C = ah
		D = c
		E = a7
		F = a6
		G = a5
		H = g
		I = e
		J = f
		K = aj
		L = aZ
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = bJ
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = bK
		ab = 16
		goto a
	}
	b6 = lX
	goto a4
a5:
	if a8 != 0 {
		a9 = b6
		b7 = a8
		b8 = a7
		goto b
	}
	if aZ != 0 {
		a9 = b6
		b7 = a8
		b8 = a7
		goto b
	}
	ee = b6 + 2
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	gR = l4 | 8
	*(*uint16)(unsafe.Add(a, uint32(ee))) = uint16(gR)
	gS = ee
	gT = gR
	goto a6
a7:
	gU = a9 + 12
	l6 = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = 1
	*(*int32)(unsafe.Add(a, uint32(gU))) = l6 + gV
	l7 = *(*int32)(unsafe.Add(a, uint32(k)))
	gW = l7 + gV
	*(*int32)(unsafe.Add(a, uint32(k))) = gW
	l8 = *(*int32)(unsafe.Add(a, uint32(d)))
	qZ = *(*int64)(unsafe.Add(a, uint32(a9+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = qZ
	cP = gW
	cQ = l8
	cR = c + 24
	goto a8
a9:
	cS = 0
	ma = m.G1
	if ma == 2 {
		goto dV
	}
	cT = cQ
	ef = cP
	eg = cR
	eh = a9
	gX = cS
	ei = cS
dW:
	ml = m.G1
	if ml == 2 {
		goto dX
	}
	gY = cS
dY:
	ms = m.G1
	if ms == 0 {
		goto dZ
	}
	bv = gX
	g0 = cS
d0:
	mt = m.G1
	if mt == 0 {
		goto d1
	}
d2:
	mv = m.G1
	g3 = 0
	if base.B2i32(mv == g3)|base.B2i32(gY == g3) != 0 {
		goto d3
	}
	g4 = bv
d4:
	bw = g4
d5:
	my = m.G1
	if my == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mJ = m.G1
	if mJ == 1 {
		x = d
		y = l
		z = s
		A = a9
		B = cP
		C = ah
		D = c
		E = cQ
		F = cR
		G = a5
		H = g
		I = e
		J = f
		K = aj
		L = aZ
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = bJ
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = bK
		ab = 17
		goto a
	}
	g6 = g5
	goto ba
dV:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 24
	me = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(bL)))
	mg = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	mi = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	mj = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	mk = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	cT = mf
	ef = mk
	eg = mh
	eh = mi
	gX = mj
	ei = mg
	goto dW
d7:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = 0
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = cT
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = eg
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = bv
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 24
	g5 = 0
	goto n
dX:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 4
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	gY = mr
	goto dY
dZ:
	gZ = *(*int32)(unsafe.Add(a, uint32(cT)))
	bv = gZ
	g0 = base.B2i32(gZ == 0)
	goto d0
d1:
	if g0 != 0 {
		goto o
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	ej = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	g1 = mu - ej
	g2 = bv + ej
	cU = (-12 - g2) & 3
	if uint32(g1) < uint32(cU) {
		goto o
	}
	if !(uint32(g1-cU) < 20) {
		*(*int32)(unsafe.Add(a, uint32(bv+8))) = cU + ej + 20
		bw = cU + (g2 + 12)
		goto d5
	}
o:
	goto d2
d3:
	m.StepsLeft = b - 1
	mw = Fn9069(m, cT, 20, 4)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		goto d7
	}
	g4 = mw
	goto d4
d6:
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ef
	*(*uint16)(unsafe.Add(a, uint32(bw)+2)) = uint16(ei)
	mz = 70
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(mz)
	q0 = *(*int64)(unsafe.Add(a, uint32(eg)))
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = q0
	g5 = bw
	goto n
bc:
	m.StepsLeft = b - 1
	mL = Fn9263(m, d, ah, 0, cV)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		x = d
		y = l
		z = s
		A = cV
		B = cW
		C = ah
		D = c
		E = cX
		F = cY
		G = cZ
		H = g
		I = e
		J = f
		K = aj
		L = c0
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = c1
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = c2
		ab = 18
		goto a
	}
	ek = mL
	goto bd
bf:
	c5 = g7
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn9293(m, c5, d, 14, 6, 132, j)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		x = d
		y = l
		z = s
		A = c5
		B = c3
		C = c4
		D = c
		E = b9
		F = aw
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 19
		goto a
	}
	goto bi
bj:
	mS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ai = mS
	goto bk
bl:
	g8 = 1
	m.StepsLeft = b - 1
	mU = Fn9349(m, d, ai, g8)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == g8 {
		x = d
		y = l
		z = s
		A = ai
		B = c3
		C = c4
		D = c
		E = b9
		F = aw
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 20
		goto a
	}
	bx = mU
	goto bm
bn:
	c6 = c3
	goto bo
bp:
	if c6 != 0 {
		g9 = c6
		bN = b9
		goto bt
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	mZ = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	c7 = mZ
	c8 = mY
	goto bq
br:
	m.StepsLeft = b - 1
	Fn9114(m, e, f, c7, c8, 295)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		x = d
		y = l
		z = s
		A = ai
		B = c7
		C = bx
		D = c
		E = c8
		F = aw
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 21
		goto a
	}
	goto bs
bu:
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	ha = base.B2i32(m3 != 142)
	if ha == 0 {
		goto d8
	}
	hc = ha
	hd = bx
d9:
	em = hc
	en = hd
	goto bv
d8:
	el = ai + 2
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(el))))
	hb = m4 | 18
	*(*uint16)(unsafe.Add(a, uint32(el))) = uint16(hb)
	hc = hb
	hd = el
	goto d9
bw:
	he = 1
	m.StepsLeft = b - 1
	m6 = Fn9467(m, d, l, ai, he)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == he {
		x = d
		y = l
		z = s
		A = ai
		B = em
		C = en
		D = c
		E = bN
		F = aw
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 22
		goto a
	}
	ca = m6
	goto bx
by:
	c9 = em
	goto bz
bA:
	hf = m8
	goto bB
bC:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(t == 23) != 0 {
		goto ea
	}
eb:
	goto bD
ea:
	m.StepsLeft = b - 1
	Fn9375(m, d, ca, ai)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		x = d
		y = l
		z = s
		A = ai
		B = c9
		C = ca
		D = c
		E = bN
		F = aw
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 23
		goto a
	}
	goto eb
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	eo = base.B2i32(hg != 87)
	da = hg
	goto bF
bG:
	if eo != 0 {
		goto ec
	}
	bO = 2
ed:
	nf = *(*int32)(unsafe.Add(a, uint32(ai+36)))
	if bO != nf {
		eq = bO
		er = bN
		goto p
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ai+32)))
	ng = *(*int32)(unsafe.Add(a, uint32(h)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bO+(ep+ng)-1))))
	nh = base.B2i32(hi == 58)
	if hi == 58 {
		hp = nh
		df = bO
		dg = ep
		goto bV
	}
	eq = bO
	er = ep
p:
	ni = *(*int32)(unsafe.Add(a, uint32(g)))
	cb = base.B2i32(ni != 57)
	db = eq
	dc = er
	goto bH
ec:
	if da != 144 {
		eq = da
		er = bN
		goto p
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	if ne != 0 {
		goto ee
	}
	hh = 1
ef:
	bO = hh
	goto ed
ee:
	hh = 2
	goto ef
bI:
	hj = nj
	goto bJ
bK:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(t == 24) != 0 {
		goto eg
	}
eh:
	nm = m.G1
	if nm == 0 {
		hl = cb
		hm = db
		goto bS
	}
	goto bL
eg:
	m.StepsLeft = b - 1
	Fn9258(m, d)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		x = d
		y = l
		z = s
		A = ai
		B = cb
		C = db
		D = c
		E = dc
		F = aw
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 24
		goto a
	}
	goto eh
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(n)))
	no = *(*int32)(unsafe.Add(a, uint32(h)))
	dd = hk - no
	de = hk
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn9114(m, e, f, dd, 0, 133)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		x = d
		y = l
		z = s
		A = ai
		B = dd
		C = de
		D = c
		E = dc
		F = aw
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 25
		goto a
	}
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	goto bR
bT:
	hn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hn
	q1 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = q1
	ho = hn
	goto bU
bW:
	dh = hp
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn9293(m, dh, d, 14, 4, 135, j)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		x = d
		y = l
		z = s
		A = ai
		B = dh
		C = df
		D = c
		E = dg
		F = aw
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 26
		goto a
	}
	goto bZ
b0:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bn = nx
	goto b1
b2:
	hq = 1
	m.StepsLeft = b - 1
	nz = Fn9349(m, d, bn, hq)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == hq {
		x = d
		y = l
		z = s
		A = ai
		B = bn
		C = df
		D = c
		E = dg
		F = aw
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 27
		goto a
	}
	bo = nz
	goto b3
b4:
	di = dg
	goto b5
b6:
	if di != 0 {
		hr = di
		hs = aw
		goto ca
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	nE = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	dj = nD
	dk = nE
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn9114(m, e, f, dj, dk, 295)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		x = d
		y = l
		z = s
		A = ai
		B = bn
		C = bo
		D = c
		E = dj
		F = dk
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 28
		goto a
	}
	goto b9
cb:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ht != 0 {
		goto ei
	}
	hu = 0
ej:
	cc = hu
	dl = ht
	goto cc
ei:
	hu = c + 56
	goto ej
cd:
	m.StepsLeft = b - 1
	nJ = Fn9263(m, d, ai, cc, bn)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		x = d
		y = l
		z = s
		A = ai
		B = bn
		C = bo
		D = c
		E = cc
		F = dl
		G = am
		H = g
		I = e
		J = f
		K = an
		L = ao
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ap
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = aq
		ab = 29
		goto a
	}
	es = nJ
	goto ce
cg:
	do = hv
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn9293(m, do, d, 14, 4, 100, j)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		x = d
		y = l
		z = s
		A = do
		B = dm
		C = dn
		D = c
		E = ba
		F = cd
		G = bb
		H = g
		I = e
		J = f
		K = bc
		L = bd
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = be
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = bf
		ab = 30
		goto a
	}
	goto cj
ck:
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ar = nQ
	goto cl
cm:
	hw = 1
	m.StepsLeft = b - 1
	nS = Fn9349(m, d, ar, hw)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == hw {
		x = d
		y = l
		z = s
		A = ar
		B = dm
		C = dn
		D = c
		E = ba
		F = cd
		G = bb
		H = g
		I = e
		J = f
		K = bc
		L = bd
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = be
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = bf
		ab = 31
		goto a
	}
	a0 = nS
	goto cn
co:
	dp = dm
	goto cp
cq:
	if dp != 0 {
		hx = dp
		bP = cd
		goto cu
	}
	nW = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	nX = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	dq = nX
	dr = nW
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn9114(m, e, f, dq, dr, 295)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		x = d
		y = l
		z = s
		A = ar
		B = dq
		C = a0
		D = c
		E = ba
		F = dr
		G = bb
		H = g
		I = e
		J = f
		K = bc
		L = bd
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = be
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = bf
		ab = 32
		goto a
	}
	goto ct
cv:
	n1 = base.B2i32(ar == 0)
	if ar == 0 {
		ds = ar
		dt = n1
		du = a0
		dv = ba
		dw = bP
		dx = bb
		dy = bc
		dz = bd
		dA = be
		dB = bf
		goto d
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	n2 = base.B2i32(hy != 66)
	if hy != 66 {
		bg = ar
		dC = n2
		dD = a0
		by = ba
		dE = bP
		bQ = bb
		cf = bc
		cg = bd
		ch = be
		ci = bf
		goto j
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	ce = n3
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn9405(m, d, l, ar, ce)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		x = d
		y = l
		z = s
		A = ar
		B = ce
		C = a0
		D = c
		E = ba
		F = bP
		G = bb
		H = g
		I = e
		J = f
		K = bc
		L = bd
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = be
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = bf
		ab = 33
		goto a
	}
	goto cy
cz:
	hz = ds
	goto cA
cB:
	if cf != 166 {
		eJ = d
		eK = l
		eL = s
		eM = bg
		eN = dC
		eO = dD
		eP = c
		eQ = t
		eR = by
		eS = dE
		eT = bQ
		eU = g
		eV = e
		eW = f
		eX = cf
		eY = cg
		eZ = h
		e0 = i
		e1 = j
		e2 = k
		e3 = n
		e4 = o
		e5 = p
		e6 = ch
		e7 = u
		e8 = q
		e9 = r
		fa = v
		fb = w
		fc = ci
		goto cU
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(k)))
	hA = n9 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = hA
	oa = *(*int32)(unsafe.Add(a, uint32(h)))
	dF = by - oa
	if bg == 0 {
		goto ek
	}
	ob = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	oc = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	hC = bQ - by
	et = ob + (oc - dF)
el:
	od = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dF
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hC
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dF
	q2 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q3
	dG = hA
	eu = dF
	dH = c + 16
	dI = c + 8
	dJ = od
	ev = et
	goto cC
ek:
	hB = bQ - by
	hC = hB
	et = hB
	goto el
cD:
	dK = 0
	of = m.G1
	if of == 2 {
		goto em
	}
	dL = dJ
	ew = dG
	ex = dH
	ey = bg
	ez = dI
	hD = dK
	eA = dK
en:
	or = m.G1
	if or == 2 {
		goto eo
	}
	hE = dK
ep:
	oy = m.G1
	if oy == 0 {
		goto eq
	}
	bA = hD
	hG = dK
er:
	oz = m.G1
	if oz == 0 {
		goto es
	}
et:
	oB = m.G1
	hJ = 0
	if base.B2i32(oB == hJ)|base.B2i32(hE == hJ) != 0 {
		goto eu
	}
	hK = bA
ev:
	bp = hK
ew:
	oE = m.G1
	if oE == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	oP = m.G1
	if oP == 1 {
		x = d
		y = l
		z = s
		A = bg
		B = dG
		C = eu
		D = c
		E = dH
		F = dI
		G = dJ
		H = g
		I = e
		J = f
		K = ev
		L = cg
		N = h
		O = i
		P = j
		Q = k
		R = n
		S = o
		T = p
		U = ch
		V = u
		W = q
		X = r
		Y = v
		Z = w
		aa = ci
		ab = 34
		goto a
	}
	hM = hL
	goto cE
em:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 28
	oj = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(oj)))
	ok = *(*int32)(unsafe.Add(a, uint32(bz)))
	ol = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	om = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	on = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	oo = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	op = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	oq = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	dL = ok
	ew = oq
	ex = om
	ey = on
	ez = oo
	hD = op
	eA = ol
	goto en
ey:
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = 0
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 4
	oL = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dL
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ex
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = ey
	*(*int32)(unsafe.Add(a, uint32(bB)+20)) = ez
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = bA
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 28
	hL = 0
	goto q
eo:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 4
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	hE = ox
	goto ep
eq:
	hF = *(*int32)(unsafe.Add(a, uint32(dL)))
	bA = hF
	hG = base.B2i32(hF == 0)
	goto er
es:
	if hG != 0 {
		goto r
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	eB = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	hH = oA - eB
	hI = bA + eB
	dM = (-12 - hI) & 3
	if uint32(hH) < uint32(dM) {
		goto r
	}
	if !(uint32(hH-dM) < 28) {
		*(*int32)(unsafe.Add(a, uint32(bA+8))) = dM + eB + 28
		bp = dM + (hI + 12)
		goto ew
	}
r:
	goto et
eu:
	m.StepsLeft = b - 1
	oC = Fn9069(m, dL, 28, 4)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		goto ey
	}
	hK = oC
	goto ev
ex:
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = ey
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ew
	*(*uint16)(unsafe.Add(a, uint32(bp)+2)) = uint16(eA)
	oF = 9
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(oF)
	q4 = *(*int64)(unsafe.Add(a, uint32(ez)))
	*(*int64)(unsafe.Add(a, uint32(bp)+20)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(ex)))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = q5
	hL = bp
	goto q
cF:
	hN = ev
	goto cG
cH:
	hO = 2
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(aE+hO))))
	if oS&hO == 0 {
		goto ez
	}
eA:
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if oU != 8 {
		eC = cj
		goto s
	}
	oV = 1
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(oV)
	hP = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(hP))))
	if bR == 144 {
		eD = bR
		goto t
	}
	if bR != 87 {
		eC = bR
		goto s
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(hP+2))))
	if oW&4 == 0 {
		eD = bR
		goto t
	}
	eC = bR
s:
	oX = 1
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(oX)
	eD = eC
t:
	eE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if eE == -1 {
		ie = ax
		ig = aD
		ih = ak
		ii = aE
		ij = eE
		ik = eD
		il = ay
		im = aF
		in = ck
		io = cl
		ip = aG
		iq = av
		ir = aH
		is = aI
		it = az
		iu = aJ
		iv = aK
		iw = aL
		ix = aM
		iy = aN
		iz = aO
		iA = aP
		iB = aQ
		iC = aR
		iD = aA
		iE = aS
		iF = aT
		iG = aB
		iH = aC
		iI = aU
		goto cY
	}
	hQ = ak + 4
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	bS = eE
	a1 = hR
	bh = hQ
	bi = base.B2i32(hR&31 == 0)
	goto cI
ez:
	oT = 1
	*(*uint8)(unsafe.Add(a, uint32(ak+8))) = uint8(oT)
	goto eA
cJ:
	*(*int32)(unsafe.Add(a, uint32(a1))) = aE
	*(*int32)(unsafe.Add(a, uint32(bh))) = a1 + 4
	hS = bS + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hS
	hT = hS
	goto cM
cK:
	m.StepsLeft = b - 1
	Fn9143(m, aA, ak, aE)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == 1 {
		x = ax
		y = aD
		z = ak
		A = aE
		B = bS
		C = a1
		D = ay
		E = bh
		F = bi
		G = aG
		H = av
		I = aH
		J = aI
		K = az
		L = aJ
		N = aK
		O = aL
		P = aM
		Q = aN
		R = aO
		S = aP
		T = aQ
		U = aR
		V = aA
		W = aS
		X = aT
		Y = aB
		Z = aC
		aa = aU
		ab = 35
		goto a
	}
	goto cL
cN:
	o2 = *(*int32)(unsafe.Add(a, uint32(av)))
	cm = base.B2i32(o2 != 3)
	goto cO
cP:
	hU = o3
	goto cQ
cR:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(aF == 36) != 0 {
		goto eB
	}
eC:
	o6 = m.G1
	if o6 == 0 {
		goto eD
	}
	dO = cm
	dP = bS
eE:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(aF == 37) != 0 {
		goto eF
	}
	dQ = dO
eG:
	pH = m.G1
	if dQ != 0 {
		goto eH
	}
	h6 = 1
eI:
	if h6 == 0 {
		d = ax
		l = aD
		s = ak
		cp = dQ
		cq = dP
		a2 = a1
		c = ay
		t = aF
		bq = bh
		a3 = bi
		br = aG
		g = av
		e = aH
		f = aI
		bs = az
		aV = aJ
		h = aK
		i = aL
		j = aM
		k = aN
		n = aO
		o = aP
		p = aQ
		ag = aR
		u = aA
		q = aS
		r = aT
		v = aB
		w = aC
		af = aU
		goto c
	}
	h7 = dQ
	h8 = dP
	goto cS
eB:
	m.StepsLeft = b - 1
	Fn9258(m, ax)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		x = ax
		y = aD
		z = ak
		A = cm
		B = bS
		C = a1
		D = ay
		E = bh
		F = bi
		G = aG
		H = av
		I = aH
		J = aI
		K = az
		L = aJ
		N = aK
		O = aL
		P = aM
		Q = aN
		R = aO
		S = aP
		T = aQ
		U = aR
		V = aA
		W = aS
		X = aT
		Y = aB
		Z = aC
		aa = aU
		ab = 36
		goto a
	}
	goto eC
eD:
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	o7 = base.B2i32(bC == 116)
	if bC == 116 {
		d = ax
		l = aD
		s = ak
		cp = bC
		cq = o7
		a2 = a1
		c = ay
		t = aF
		bq = bh
		a3 = bi
		br = aG
		g = av
		e = aH
		f = aI
		bs = az
		aV = aJ
		h = aK
		i = aL
		j = aM
		k = aN
		n = aO
		o = aP
		p = aQ
		ag = aR
		u = aA
		q = aS
		r = aT
		v = aB
		w = aC
		af = aU
		goto c
	}
	hV = base.B2i32(bC == 166)
	if bC == 166 {
		d = ax
		l = aD
		s = ak
		cp = bC
		cq = hV
		a2 = a1
		c = ay
		t = aF
		bq = bh
		a3 = bi
		br = aG
		g = av
		e = aH
		f = aI
		bs = az
		aV = aJ
		h = aK
		i = aL
		j = aM
		k = aN
		n = aO
		o = aP
		p = aQ
		ag = aR
		u = aA
		q = aS
		r = aT
		v = aB
		w = aC
		af = aU
		goto c
	}
	dO = bC
	dP = hV
	goto eE
eF:
	eF = 0
	o9 = m.G1
	if o9 == 2 {
		goto eJ
	}
	bT = dO
	hX = eF
eK:
	pg = m.G1
	if pg == 2 {
		goto eL
	}
	hY = eF
eM:
	pn = m.G1
	if pn == 0 {
		goto eN
	}
	cn = hX
	hZ = eF
eO:
	po = m.G1
	if po == 0 {
		goto eP
	}
	eG = bT
eQ:
	pq = m.G1
	h1 = 0
	if base.B2i32(pq == h1)|base.B2i32(hY == h1) != 0 {
		goto eR
	}
eS:
	ps = m.G1
	if ps == 0 {
		goto eT
	}
	h2 = eG
eU:
	pt = m.G1
	if pt == 0 {
		goto eV
	}
	h3 = h2
eW:
	pu = m.G1
	if pu == 0 {
		goto eX
	}
	h4 = cn
eY:
	eH = h4
u:
	pw = m.G1
	if pw == 0 {
		goto eZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	pG = m.G1
	if pG == 1 {
		x = ax
		y = aD
		z = ak
		A = dO
		B = dP
		C = a1
		D = ay
		E = bh
		F = bi
		G = aG
		H = av
		I = aH
		J = aI
		K = az
		L = aJ
		N = aK
		O = aL
		P = aM
		Q = aN
		R = aO
		S = aP
		T = aQ
		U = aR
		V = aA
		W = aS
		X = aT
		Y = aB
		Z = aC
		aa = aU
		ab = 37
		goto a
	}
	dQ = eI
	goto eG
eJ:
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc - 8
	pd = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(pd)))
	pe = *(*int32)(unsafe.Add(a, uint32(hW)))
	pf = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	bT = pe
	hX = pf
	goto eK
e0:
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(py))) = 0
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 4
	pC = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = eG
	*(*int32)(unsafe.Add(a, uint32(h5)+4)) = cn
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF + 8
	eI = 0
	goto h
eL:
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj - 4
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	hY = pm
	goto eM
eN:
	cn = 0
	hZ = bT - 1
	goto eO
eP:
	switch hZ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		eH = cn
		goto u
	default:
		h3 = bT
		goto eW
	case 26, 156, 158, 159, 160, 161, 162, 163:
		h2 = bT
		goto eU
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bT*12)+uint32(_consts[82])))
	pp = base.B2i32(h0 == 0)
	if h0 == 0 {
		eH = cn
		goto u
	}
	eG = pp
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn9640(m, 16915064, 16906871, 13365, 16833850)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		goto e0
	}
	goto eS
eT:
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	eI = 1
	goto h
eX:
	pv = *(*int32)(unsafe.Add(a, uint32(h3*12)+uint32(_consts[82])))
	h4 = base.B2i32(pv == 0)
	goto eY
eZ:
	eI = eH
	goto h
eH:
	h6 = pH
	goto eI
cT:
	m.G0 = ay + 80
	m.StepsLeft = b
	return az & 1
cV:
	h9 = 0
	pK = m.G1
	if pK == 2 {
		goto e1
	}
	ia = h9
e2:
	pR = m.G1
	if pR == 2 {
		goto e3
	}
	ib = h9
e4:
	pY = m.G1
	if pY == 0 {
		goto e5
	}
	fd = ia
e6:
	p0 = m.G1
	ic = 0
	if base.B2i32(p0 == ic)|base.B2i32(ib == ic) != 0 {
		goto e7
	}
e8:
	p3 = m.G1
	if p3 == 0 {
		goto e9
	}
fa:
	qe = m.G1
	if qe == 1 {
		x = eJ
		y = eK
		z = eL
		A = eM
		B = eN
		C = eO
		D = eP
		E = eR
		F = eS
		G = eT
		H = eU
		I = eV
		J = eW
		K = eX
		L = eY
		N = eZ
		O = e0
		P = e1
		Q = e2
		R = e3
		S = e4
		T = e5
		U = e6
		V = e7
		W = e8
		X = e9
		Y = fa
		Z = fb
		aa = fc
		ab = 38
		goto a
	}
	goto cW
e1:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	ia = pQ
	goto e2
fb:
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = 0
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	id = 4
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + id
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = fd
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + id
	goto fa
e3:
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU - 4
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	ib = pX
	goto e4
e5:
	pZ = m.G0
	bU = pZ - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = 2752
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = 16868090
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(bU))) = 16919571
	fd = bU
	goto e6
e7:
	m.StepsLeft = b - 1
	p1 = Fn9710(m, 18698112, 17008085, fd)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		goto fb
	}
	goto e8
e9:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	iJ = 0
	qh = m.G1
	if qh == 2 {
		goto fc
	}
	iK = iJ
fd:
	qo = m.G1
	if qo == 2 {
		goto fe
	}
	iL = iJ
ff:
	qv = m.G1
	if qv == 0 {
		goto fg
	}
	fe = iK
fh:
	qx = m.G1
	iM = 0
	if base.B2i32(qx == iM)|base.B2i32(iL == iM) != 0 {
		goto fi
	}
fj:
	qA = m.G1
	if qA == 0 {
		goto fk
	}
fl:
	qL = m.G1
	if qL == 1 {
		x = ie
		y = ig
		z = ih
		A = ii
		B = ij
		C = ik
		D = il
		E = in
		F = io
		G = ip
		H = iq
		I = ir
		J = is
		K = it
		L = iu
		N = iv
		O = iw
		P = ix
		Q = iy
		R = iz
		S = iA
		T = iB
		U = iC
		V = iD
		W = iE
		X = iF
		Y = iG
		Z = iH
		aa = iI
		ab = 39
		goto a
	}
	goto c0
fc:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 4
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	iK = qn
	goto fd
fm:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	iO = 4
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + iO
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = fe
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + iO
	goto fl
fe:
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr - 4
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	iL = qu
	goto ff
fg:
	qw = *(*int32)(unsafe.Add(a, _consts[44]))
	fe = qw
	goto fh
fi:
	iN = 1
	m.StepsLeft = b - 1
	qy = Fn9715(m, 16999327, 33, iN, fe)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == iN {
		goto fm
	}
	goto fj
fk:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	base.Wasm_trap_unreachable()
	for {
	}
}
