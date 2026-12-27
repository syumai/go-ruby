package p45

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p35"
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
	jn = Fn4349(m, w, b2)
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
	fE = base.B2i32(aZ == 17161812)
	if aZ == 17161812 {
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
	Fn2295(m, b4, 17161812)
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
	fL = base.B2i32(a3 == 17161812)
	if a3 == 17161812 {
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
	Fn2295(m, b5, 17161812)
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
	la = Fn6899(m, a6, 45, gm, cg)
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
	lU = Fn6899(m, co, 45, hg, cn)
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
	l2 = Fn6899(m, ah, cr, hi, cs)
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
	l7 = Fn6899(m, y, 60, hm, ct)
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
	mc = Fn6899(m, y, aO, hn, cv)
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
	mJ = Fn1529(m, cB, et, et)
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
	nm = Fn2738(m, cI, cJ, 4, 20)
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
	Fn6705(m, ax)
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
	nL = Fn4349(m, aP, cM)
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
	nS = Fn6212(m, 16910140, 2)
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
	nW = Fn6899(m, bq, bt, hS, hS)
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
	Fn2296(m, aR, 16854445)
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
	Fn2296(m, aS, 16854445)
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
	Fn2269(m, cP, 16884660, 0)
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
	og = Fn6899(m, bM, bN, hW, cZ)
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
	oo = Fn6899(m, H, bO, h5, c1)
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
	ot = Fn6899(m, H, 42, h7, c4)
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
	oQ = Fn5145(m, e3, c7, e2)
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
	o5 = Fn6899(m, aA, 43, ih, c8)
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
	ps = Fn5145(m, e8, db, e7)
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
	pH = Fn6899(m, aU, 43, ir, dc)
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
	pO = Fn6899(m, v, bR, iA, dd)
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
	qd = Fn5145(m, fe, dh, fd)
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
	qv = Fn6212(m, 16823766, 3)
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
	qB = Fn6899(m, bT, di, iJ, dj)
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
	qF = Fn6899(m, af, 43, iL, t)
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
	q2 = Fn5145(m, fn, do, fm)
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
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ly = Fn4175(m, aH)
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
	lE = *(*int32)(unsafe.Add(a, _consts[12]))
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
	me = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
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
	l9 = Fn2736(m, bp, aL, cm, gh, cn, d8)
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
	Fn2737(m, aj)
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
	mY = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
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
	mT = Fn2736(m, cu, cr, cs, gG, ct, eh)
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
	Fn2737(m, ak)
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
	ne = Fn2812(m, 0, 4)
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
	nl = Fn5054(m, bs, cA)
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
		ns = *(*int32)(unsafe.Add(a, _consts[12]))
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
	nY = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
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
	nT = Fn2736(m, bx, aV, cF, hk, cG, ev)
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
	Fn2737(m, am)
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
	oI = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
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
	oD = Fn2736(m, cN, cK, cL, hH, cM, eE)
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
	Fn2737(m, an)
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
	oY = Fn2812(m, 0, 4)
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
	o4 = *(*int32)(unsafe.Add(a, _consts[12]))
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
	pA = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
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
	pv = Fn2736(m, bB, a3, cT, h6, cU, eI)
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
	Fn2737(m, ao)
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
	qk = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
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
	qf = Fn2736(m, c1, cY, cZ, iu, c0, eR)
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
	Fn2737(m, ap)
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
	qA = Fn2812(m, 0, 4)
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
	qG = Fn1341(m, iP, c)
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
	qN = Fn1341(m, 2, bE)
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
	qV = Fn1341(m, 3, bG)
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
	q0 = *(*int32)(unsafe.Add(a, _consts[12]))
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
	q2 = Fn1339(m, ds, G)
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
	bP = 17885568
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
	Fn2269(m, dJ, 16886377, jJ)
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
	rR = Fn2747(m, fA, fz, 0, fv, bP, 24)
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
	sl = Fn5726(m, 18003472, dL)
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
	sA = *(*int32)(unsafe.Add(a, _consts[12]))
	dM = sA
	goto eL
eM:
	m.StepsLeft = b - 1
	sC = Fn1339(m, dM, y)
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
	sI = Fn5054(m, Z, bT)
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
	sS = Fn5738(m, A, ar, dP)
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
	sX = Fn5738(m, A, ah, dR)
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
	s2 = Fn5741(m, A, ah, dT)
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
	Fn2888(m, s7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, A)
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
	tc = *(*int32)(unsafe.Add(a, _consts[12]))
	dY = tc
	at = kp
	goto bq
fT:
	kp = int32(uint32(dW)>>15) & 127
	goto fU
br:
	m.StepsLeft = b - 1
	te = Fn1339(m, dY, at)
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
	Fn1343(m, B, 0, at, dZ, B)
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
	tp = Fn5054(m, bl, cc)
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
	tu = *(*int32)(unsafe.Add(a, _consts[12]))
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
	ty = *(*int32)(unsafe.Add(a, _consts[14]))
	f4 = ty
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn2269(m, f4, 16819770, 0)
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
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, fc, fd, fe, ff, fg, n, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, R, d, ap, c, k, g, s, e, t, z, bb int32
	var bc, bd, be, fv, fw, fx, fy, fz, fA, fB, aq, fC, cl, fD, fE, aa int32
	var bf, fF, cm, fG, cn, bg, j, h, f, I, fH, co, cp, cq, cr, J int32
	var S, bh, cs, ar, ct, cu, bi, cv, cw, cx, cy, cz, bj, cA, cB, cC int32
	var cD, cE, bk, cF, cG, fI, fJ, cH, cI, cJ, A, p, bl, u, fK, cK int32
	var T, cL, cM, cN, ab, cO, cP, bm, ac, fL, as, fM, cQ, fN, fO, cR int32
	var fP, fQ, cS, fR, fS, bn, cT, at, cU, fT, fU, cV, cW, au, cX, fV int32
	var bo, cY, cZ, c0, fW, c1, i, B, fX, bp, c2, fY, c3, v, ad, ae int32
	var bq, c4, c5, c6, c7, c8, br, c9, av, da, fZ, bs, bt, K, db, f0 int32
	var aw, dc, dd, f1, de, f2, df, f3, dg, ax, bu, dh, di, dj, dk, f4 int32
	var dl, f5, dm, ay, dn, az, do, dp, bv, dq, dr, ds, q, af, bw, bx int32
	var dt, du, by, U, ag, dv, dw, bz, dx, dy, dz, bA, aA, L, V, dA int32
	var dB, dC, bB, bC, N, aB, dD, W, aC, bD, dE, f6, dF, bE, dG, dH int32
	var dI, bF, dJ, F, dK, dL, dM, dN, dO, dP, dQ, bG, w, O, bH, f7 int32
	var f8, aD, f9, bI, aE, aF, dR, aG, aH, aI, bJ, bK, aJ, bL, ga, dS int32
	var gb, gc, gd, ge, gf, dT, gg, gh, bM, dU, gi, gj, gk, gl, gm, gn int32
	var gp, dV, gq, gr, aK, gs, bN, bO, gt, dW, gu, gv, gw, gx, gy, gz int32
	var gA, gB, dX, gC, gD, gE, dY, gF, gG, bP, dZ, bQ, aL, gH, d0, gI int32
	var gJ, gK, gL, gM, d1, gN, gO, bR, d2, gP, gQ, gR, gS, gT, gU, gV int32
	var d3, gW, gX, aM, gY, bS, bT, gZ, d4, g0, g1, g2, g3, g4, g5, g6 int32
	var g7, d5, g8, g9, ha, hb, hc, bU, bV, bW, hd, d6, x, C, D, E int32
	var he, hf, d7, ah, hg, d8, d9, aN, ea, bX, eb, ec, ed, bY, ee, ef int32
	var eg, eh, aO, aP, aQ, bZ, aR, ei, ej, hh, ek, el, b0, hi, em, en int32
	var b1, b2, eo, aS, ep, hj, eq, aT, aU, hk, er, hl, es, b3, b4, X int32
	var b5, hm, et, hn, eu, l, G, r, ho, ev, ew, aV, ex, ey, P, ez int32
	var eA, H, ai, aW, eB, eC, eD, eE, eF, eG, eH, b6, eI, aX, eJ, eK int32
	var eL, eM, eN, aj, ak, al, Y, am, hp, eO, aY, eP, aZ, eQ, a0, a1 int32
	var hq, hr, eR, eS, eT, b7, eU, a2, a3, hs, ht, eV, eW, eX, eY, a4 int32
	var eZ, a5, a6, hu, hv, e0, e1, e2, e3, a7, a8, hw, hx, e4, e5, e6 int32
	var an, Q, hy, Z, hz, b8, b9, ca, cb, cc, cd, ce, cf, cg, hA, hB int32
	var hC, hD, hE, hF, o, hG, hH, hI int32
	var hJ, e7, hK, e8, hL, e9, fa, ch, ci, hM, cj, fb, a9, hN, ck, hO int64
	var ao, hP, ba int64
	_, _, _, _ = f4, f5, hf, hg
	y = 0
	fc = m.G1
	if fc == 2 {
		goto C
	}
	R = l0
	d = l1
	ap = l2
	c = l3
	k = l4
	g = l5
	s = l6
	e = l7
	t = y
	z = y
	bb = y
	bc = y
	bd = y
	be = y
D:
	fv = m.G1
	if fv == 2 {
		goto E
	}
	aq = y
F:
	fC = m.G1
	cl = 0
	if base.B2i32(fC == cl)|base.B2i32(aq == cl) != 0 {
		goto G
	}
H:
	fE = m.G1
	if fE == 0 {
		goto I
	}
	bg = ap
	j = bb
	h = bc
	f = bd
	I = be
J:
	fH = m.G1
	if fH == 0 {
		goto K
	}
	bJ = R
	bK = bg
	aJ = t
	bL = z
L:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aq == 1) != 0 {
		goto M
	}
N:
	gG = m.G1
	if gG == 0 {
		goto O
	}
	bP = bJ
	dZ = bK
	bQ = aJ
	aL = bL
P:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(aq == 2) != 0 {
		goto Q
	}
R:
	hc = m.G1
	if hc == 0 {
		goto S
	}
	bU = bP
	bV = bQ
	bW = aL
p:
	hd = m.G1
	if hd != 0 {
		goto T
	}
	d6 = f << 1
U:
	x = d6
	C = d
	D = bV
	E = bW
a:
	he = m.G1
	if he == 0 {
		goto V
	}
	b3 = C
	b4 = D
	X = E
	b5 = I
q:
	hm = m.G1
	if hm == 0 {
		goto W
	}
	eu = b5
X:
	l = X
	G = j
	r = eu
b:
	ho = m.G1
	if ho == 0 {
		goto Y
	}
	eN = G
Z:
	aj = l
	ak = eN
	al = h
	Y = f
	am = r
e:
	hp = m.G1
	if hp == 0 {
		goto aa
	}
	an = al
	Q = Y
f:
	hy = m.G1
	if hy == 0 {
		goto ab
	}
	Z = Q
d:
	hz = m.G1
	if hz == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 56
	fg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	fi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(n)+24))
	fn = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+32))
	fp = *(*int32)(unsafe.Add(a, uint32(n)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(n)+40))
	fr = *(*int32)(unsafe.Add(a, uint32(n)+44))
	fs = *(*int32)(unsafe.Add(a, uint32(n)+48))
	ft = *(*int32)(unsafe.Add(a, uint32(n)+52))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = fh
	d = fu
	ap = fi
	c = fj
	k = fk
	g = fl
	s = fm
	e = fn
	t = fo
	z = fp
	bb = fq
	bc = fr
	bd = fs
	be = ft
	goto D
h:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = cg
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ca
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = cb
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = cc
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = cd
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = cf
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 56
	m.StepsLeft = b
	return 0
E:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	aq = fB
	goto F
G:
	m.StepsLeft = b - 1
	Fn1552(m, k, g, s, e, 1267)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		b8 = R
		b9 = ap
		ca = t
		cb = z
		cc = bb
		cd = bc
		ce = bd
		cf = be
		cg = 0
		goto h
	}
	goto H
I:
	aa = ap << 2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = d + aa
	fF = base.B2i32(uint32(bf) <= uint32(d))
	if uint32(bf) <= uint32(d) {
		goto ae
	}
	cm = aa - 4
	fG = *(*int32)(unsafe.Add(a, uint32(cm+d)))
	if fG == 0 {
		aa = cm
		goto ad
	}
ae:
	if aa != 0 {
		goto af
	}
	cn = 0
ag:
	bg = e & 1024
	j = bf
	h = aa
	f = cn
	I = fF
	goto J
af:
	cn = R
	goto ag
K:
	if bg != 0 {
		goto r
	}
	if f == 0 {
		goto ah
	}
	cr = 0
	if base.B2i32(s == cr)&base.B2i32(k == 1) == cr {
		goto ai
	}
	J = e & 112
	if g == 1 {
		S = y
		goto s
	}
	if J == 64 {
		S = y
		goto s
	}
	S = int32(uint32(e&16) >> 4)
s:
	bh = 0
	if base.B2i32(e&128 != bh)&base.B2i32(f <= bh) == bh {
		goto aj
	}
	switch g - 1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		A = J
	case 3:
		goto am
	}
c:
	if s != 0 {
		goto i
	}
	if e&3 != 2 {
		goto i
	}
	if A == 16 {
		goto i
	}
	p = k * g
	bl = 0
	if h == bl {
		T = bl
		goto j
	}
	u = h
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d+u-1))))
	if fK != 0 {
		goto ao
	}
	cK = u - 1
	if cK != 0 {
		u = cK
		goto an
	}
	T = 0
j:
	cL = p - T
	if cL != 0 {
		goto ap
	}
aq:
	cM = T
	cN = bl
	ab = 1
ar:
	if e&128 == 0 {
		an = ab
		Q = f
		goto f
	}
	if 0 <= f {
		an = ab
		Q = f
		goto f
	}
	if p == 0 {
		goto as
	}
	cO = p & 3
	cP = 0
	if uint32(p) < 4 {
		cT = cP
		goto t
	}
	bm = cP
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = c + bm
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	as = -1
	fM = fL ^ as
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fM)
	cQ = ac + 1
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	fO = fN ^ as
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(fO)
	cR = ac + 2
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	fQ = fP ^ as
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(fQ)
	cS = ac + 3
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	fS = fR ^ as
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(fS)
	bn = bm + 4
	if p&-4 != bn {
		bm = bn
		goto at
	}
	if cO != 0 {
		cT = bn
		goto t
	}
au:
	au = c
	cX = p
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bo = fV + 1
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bo)
	if bo == bo&255 {
		an = ab
		Q = f
		goto f
	}
	cY = 1
	cZ = cX - cY
	if cZ != 0 {
		au = au + cY
		cX = cZ
		goto av
	}
as:
	if cN == 0 {
		an = ab
		Q = f
		goto f
	}
	c0 = cM
aw:
	if p != c0-1 {
		goto k
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if fW == 1 {
		Z = f
		goto d
	}
k:
	m.StepsLeft = b
	return f << 1
ax:
	bJ = fX
	bK = A
	aJ = B
	bL = i
	goto L
r:
	ax = k * g
	if ax == 0 {
		goto ay
	}
	if h == 0 {
		goto az
	}
	if uint32(ax+c) <= uint32(c) {
		x = R
		C = d
		D = t
		E = z
		goto a
	}
	if I != 0 {
		x = R
		C = d
		D = t
		E = z
		goto a
	}
	f4 = base.B2i32(e&112 == 16)
	if e&112 == 16 {
		goto aA
	}
	dl = 0
aB:
	f5 = base.B2i32(e&3 == 1)
	if e&3 == 1 {
		goto aC
	}
	dm = g
aD:
	ay = s & 7
	dn = 0
	az = g - int32(uint32(s)>>3) - base.B2i32(ay != dn)
	do = 1
	dp = (k - do) * g
	if e&3 == 1 {
		goto aE
	}
	bv = dp
aF:
	if e&3 == 1 {
		goto aG
	}
	dq = 0
aH:
	dr = 8 - ay
	if ay != 0 {
		goto aI
	}
	ds = 0
aJ:
	fa = base.I64_extend_i32_u(ds)
	if e&112 == 16 {
		goto aK
	}
	q = 1
aL:
	af = c + dq
	bw = d
	bx = 0
	dt = t
	ch = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = af + dl
	if az != 0 {
		goto aN
	}
	aA = du
	L = bw
	V = bx
	dA = dt
	a9 = ch
aO:
	if ay != 0 {
		goto aP
	}
	bC = aA
	N = L
	aB = V
	dD = dA
	ao = a9
	W = az
aQ:
	if uint32(g) <= uint32(W) {
		w = dD
		goto u
	}
	aC = (g - W) & 7
	if aC == 0 {
		goto aR
	}
	bD = bC
	dE = aC
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(f6)
	dF = bD + q
	bE = dE - 1
	if bE != 0 {
		bD = dF
		dE = bE
		goto aS
	}
	dG = dF
	dH = bE
	dI = aC + W
aT:
	if 4294967288 < uint32(W-g) {
		w = dH
		goto u
	}
	bF = dG
	dJ = g - dI
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(F)
	dK = bF + q
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(F)
	dL = dK + q
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(F)
	dM = dL + q
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(F)
	dN = dM + q
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(F)
	dO = dN + q
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(F)
	dP = dO + q
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(F)
	dQ = dP + q
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(F)
	bG = dJ - 8
	if bG != 0 {
		bF = dQ + q
		dJ = bG
		goto aU
	}
	w = bG
u:
	O = base.B2i32(af != bv+c)
	if af != bv+c {
		af = af + dm
		bw = N
		bx = aB
		dt = w
		ch = ao
		goto aM
	}
	if uint32(j) <= uint32(N) {
		ba = ao
		bH = N
		goto v
	}
	if -33 < aB-65 {
		ba = ao
		bH = N
		goto v
	}
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	ba = hP<<(uint(base.I64_extend_i32_u(aB))%64) | ao
	bH = N + 4
v:
	if base.B2i32(bH == j)&base.B2i32(uint64(ba) < 2) == 0 {
		goto aV
	}
	if ba != 1 {
		goto aW
	}
	f7 = base.B2i32(e&128 == 0)
	if e&128 == 0 {
		bU = f7
		bV = w
		bW = O
		goto p
	}
	f8 = base.B2i32(0 <= f)
	if 0 <= f {
		bU = f8
		bV = w
		bW = O
		goto p
	}
	if I != 0 {
		aE = d
		goto w
	}
	aD = d
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if f9 != 0 {
		aE = aD
		goto w
	}
	bI = aD + 4
	if uint32(bI) < uint32(j) {
		aD = bI
		goto aX
	}
	aE = bI
w:
	if h != aE-d+4 {
		aG = d
		aH = w
		aI = O
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	dR = base.B2i32((aF-1)&aF == 0)
	if (aF-1)&aF == 0 {
		x = -1
		C = dR
		D = w
		E = O
		goto a
	}
	aG = dR
	aH = w
	aI = O
l:
	x = -2
	C = aG
	D = aH
	E = aI
	goto a
ah:
	co = 0
	cp = k * g
	if cp == co {
		Z = co
		goto d
	}
	cq = 0
	base.MemoryFill(m, c, cq, cp)
	m.StepsLeft = b
	return cq
ai:
	A = e & 112
	goto c
aj:
	switch g - 1 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
		A = J
		goto c
	case 3:
	}
	if c&3 != 0 {
		A = J
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = 16711935
	if S != 0 {
		goto a0
	}
	cw = bi
a1:
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	m.StepsLeft = b
	return f << (uint(base.B2i32(4 < h)) % 32)
aZ:
	if c&1 != 0 {
		A = J
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	ct = 8
	if S != 0 {
		goto a2
	}
	cu = ar
a3:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cu)
	m.StepsLeft = b
	return f << (uint(base.B2i32(4 < h)|base.B2i32(65535 < uint32(ar))) % 32)
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cs)
	m.StepsLeft = b
	return f << (uint(base.B2i32(4 < h)|base.B2i32(255 < uint32(cs))) % 32)
a2:
	cu = ar<<(uint(ct)%32) | int32(uint32(ar&65280)>>(uint(ct)%32))
	goto a3
a0:
	cw = base.I32_rotr(bi&cv, int32(8)) | base.I32_rotr(bi, int32(24))&cv
	goto a1
am:
	if c&3 != 0 {
		A = J
		goto c
	}
	hL = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	e9 = 0 - hL
	bk = base.I32_wrap_i64(e9)
	cF = 16711935
	if S != 0 {
		goto a4
	}
	cG = bk
a5:
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if h != 8 {
		goto m
	}
	fI = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if fI != 1 {
		goto m
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if fJ != 0 {
		goto m
	}
	m.StepsLeft = b
	return -1
al:
	if c&1 != 0 {
		A = J
		goto c
	}
	hK = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	e8 = 0 - hK
	bj = base.I32_wrap_i64(e8)
	cA = 8
	if S != 0 {
		goto a6
	}
	cB = bj
a7:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cB)
	cC = -2
	if uint64(e8) < 18446744073709486080 {
		goto a8
	}
	cD = -1
a9:
	if 4 < h {
		goto ba
	}
	cE = cD
bb:
	m.StepsLeft = b
	return cE
ak:
	hJ = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	e7 = 0 - hJ
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e7)
	cx = -2
	if uint64(e7) < 18446744073709551360 {
		goto bc
	}
	cy = -1
bd:
	if 4 < h {
		goto be
	}
	cz = cy
bf:
	m.StepsLeft = b
	return cz
bc:
	cy = cx
	goto bd
be:
	cz = cx
	goto bf
a6:
	cB = bj<<(uint(cA)%32) | int32(uint32(bj&65280)>>(uint(cA)%32))
	goto a7
a8:
	cD = cC
	goto a9
ba:
	cE = cC
	goto bb
a4:
	cG = base.I32_rotr(bk&cF, int32(8)) | base.I32_rotr(bk, int32(24))&cF
	goto a5
m:
	cH = -2
	if uint64(e9) < 18446744069414584320 {
		goto bg
	}
	cI = -1
bh:
	if 4 < h {
		goto bi
	}
	cJ = cI
bj:
	m.StepsLeft = b
	return cJ
bg:
	cI = cH
	goto bh
bi:
	cJ = cH
	goto bj
i:
	if s|(c|g)&3 != 0 {
		goto r
	}
	c1 = 2
	i = k * int32(uint32(g)>>(uint(c1)%32))
	B = h >> (uint(c1) % 32)
	if uint32(B) <= uint32(i) {
		goto bk
	}
	fY = base.B2i32(1073741824 <= uint32(i))
	if 1073741824 <= uint32(i) {
		bP = fY
		dZ = A
		bQ = B
		aL = i
		goto P
	}
	if i == 0 {
		goto bl
	}
	c3 = i << 2
	if c3 != 0 {
		goto bm
	}
bn:
	v = 1
n:
	if e&128 == 0 {
		l = i
		G = j
		r = v
		goto b
	}
	if 0 <= f {
		l = i
		G = j
		r = v
		goto b
	}
	if i != 0 {
		goto bo
	}
bp:
	if uint32(B) <= uint32(i) {
		l = i
		G = j
		r = v
		goto b
	}
	b3 = d
	b4 = B
	X = i
	b5 = v
	goto q
t:
	at = c + cT
	cU = cO
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	fU = fT ^ -1
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(fU)
	cV = 1
	cW = cU - cV
	if cW != 0 {
		at = at + cV
		cU = cW
		goto bq
	}
	goto au
br:
	if e&128 == 0 {
		goto k
	}
	if f < 0 {
		c0 = u
		goto aw
	}
	goto k
bs:
	if p == 0 {
		goto br
	}
	if p != 0 {
		goto bt
	}
bu:
	cM = u
	cN = 1
	ab = 0
	goto ar
ao:
	if uint32(p) < uint32(u) {
		goto bs
	}
	if u == 0 {
		T = u
		goto j
	}
	base.MemoryCopy(m, c, d, u)
	T = u
	goto j
ap:
	base.MemoryFill(m, T+c, int32(0), cL)
	goto aq
bt:
	base.MemoryCopy(m, c, d, p)
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0 - c4
	c7 = ae + 1
	if uint32(i) <= uint32(c7) {
		l = i
		G = j
		r = v
		goto b
	}
	c8 = i - ae
	br = c8 - 2
	if (c8-1)&3 != 0 {
		goto bw
	}
	bt = c7
bx:
	if uint32(br) < 3 {
		l = i
		G = br
		r = v
		goto b
	}
	K = c + bt<<2
	db = i - bt
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f0 ^ aw
	dc = 4
	dd = K + dc
	f1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = f1 ^ aw
	de = K + 8
	f2 = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = f2 ^ aw
	df = K + 12
	f3 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = f3 ^ aw
	dg = db - dc
	if dg != 0 {
		K = K + 16
		db = dg
		goto by
	}
	l = i
	G = br
	r = v
	goto b
bl:
	c6 = 0
	if base.B2i32(e&128 != c6)&base.B2i32(f < c6) != 0 {
		b3 = d
		b4 = B
		X = i
		b5 = I
		goto q
	}
	aj = i
	ak = base.B2i32(e&80 == 16)
	al = h
	Y = f
	am = 1
	goto e
bk:
	fX = base.B2i32(1073741824 <= uint32(B))
	if 1073741824 <= uint32(B) {
		goto ax
	}
	if h == 0 {
		goto x
	}
	if h == 0 {
		goto x
	}
	base.MemoryCopy(m, c, d, h)
x:
	bp = 0
	if B == i {
		v = bp
		goto n
	}
	c2 = i<<2 - h
	if c2 == 0 {
		v = bp
		goto n
	}
	base.MemoryFill(m, c+h, int32(0), c2)
	v = bp
	goto n
bm:
	base.MemoryCopy(m, c, d, c3)
	goto bn
bo:
	ad = c
	ae = 0
	bq = i + 3
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if c4 != 0 {
		goto bv
	}
	c5 = ae + 1
	if i != c5 {
		ad = ad + 4
		ae = c5
		bq = bq + 3
		goto bz
	}
	goto bp
bw:
	c9 = 0
	av = ad + 4
	da = c9
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = fZ ^ -1
	bs = da - 1
	if c9-bq&3 != bs {
		av = av + 4
		da = bs
		goto bA
	}
	bt = ae - bs + 1
	goto bx
ay:
	bu = 0
	if base.B2i32(e&128 != bu)&base.B2i32(f < bu) == bu {
		goto bB
	}
	if h != 4 {
		aG = d
		aH = t
		aI = z
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	di = base.B2i32(dh != 1)
	if dh != 1 {
		aG = di
		aH = t
		aI = z
		goto l
	}
	x = -1
	C = di
	D = t
	E = z
	goto a
bB:
	x = f << 1
	C = d
	D = t
	E = z
	goto a
az:
	dj = 0
	if ax == dj {
		Z = dj
		goto d
	}
	dk = 0
	base.MemoryFill(m, c, dk, ax)
	m.StepsLeft = b
	return dk
aA:
	dl = g - 1
	goto aB
aC:
	dm = 0 - g
	goto aD
aE:
	bv = dn
	goto aF
aG:
	dq = dp
	goto aH
aI:
	ds = dr
	goto aJ
aK:
	q = -1
	goto aL
aN:
	by = du
	U = bw
	ag = bx
	dv = az
	ci = ch
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(U) {
		goto y
	}
	if -33 < ag-65 {
		goto y
	}
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	bz = U + 4
	cj = hM<<(uint(base.I64_extend_i32_u(ag))%64) | ci
	dx = ag + 32
bD:
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(cj)
	dy = by + q
	dz = dx - 8
	fb = int64(uint64(cj) >> 8)
	bA = dv - 1
	if bA != 0 {
		by = dy
		U = bz
		ag = dz
		dv = bA
		ci = fb
		goto bC
	}
	aA = dy
	L = bz
	V = dz
	dA = bA
	a9 = fb
	goto aO
y:
	if U == j {
		goto bE
	}
	dw = ag
bF:
	bz = U
	cj = ci
	dx = dw
	goto bD
bE:
	dw = 64
	goto bF
aP:
	if uint32(j) <= uint32(L) {
		goto z
	}
	if -33 < V-65 {
		goto z
	}
	hN = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	dC = L + 4
	ck = hN<<(uint(base.I64_extend_i32_u(V))%64) | a9
	bB = V + 32
bG:
	hO = ck & (int64(-1)<<(uint(fa)%64) ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(hO)
	bC = aA + q
	N = dC
	aB = bB - dr
	dD = bB
	ao = int64(uint64(ck) >> (uint(fa) % 64))
	W = az + do
	goto aQ
z:
	if L == j {
		goto bH
	}
	dB = V
bI:
	dC = L
	ck = a9
	bB = dB
	goto bG
bH:
	dB = 64
	goto bI
aR:
	dG = bC
	dH = aC
	dI = W
	goto aT
aV:
	x = f << 1
	C = d
	D = w
	E = O
	goto a
aW:
	x = f
	C = d
	D = w
	E = O
	goto a
M:
	dS = 0
	gb = m.G1
	if gb == 2 {
		goto bJ
	}
	bM = 4
	dU = dS
bK:
	gi = m.G1
	if gi == 2 {
		goto bL
	}
	dV = dS
bM:
	gq = m.G1
	if gq == 0 {
		goto bN
	}
	bN = bM
	bO = dU
bO:
	gt = m.G1
	dW = 0
	if base.B2i32(gt == dW)|base.B2i32(dV == dW) != 0 {
		goto bP
	}
bQ:
	gv = m.G1
	if gv == 0 {
		goto bR
	}
bS:
	dY = 1
	gF = m.G1
	if gF == dY {
		b8 = bJ
		b9 = bK
		ca = aJ
		cb = bL
		cc = j
		cd = h
		ce = f
		cf = I
		cg = dY
		goto h
	}
	goto N
bJ:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 8
	gf = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(dT)))
	gh = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bM = gg
	dU = gh
	goto bK
bT:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bN
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bO
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 8
	goto bS
bL:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	dV = gp
	goto bM
bN:
	gr = m.G0
	aK = gr - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = bM
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	gs = *(*int32)(unsafe.Add(a, _consts[14]))
	bN = gs
	bO = aK
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn2269(m, bN, 16928276, bO)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bT
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	d0 = 0
	gI = m.G1
	if gI == 2 {
		goto bU
	}
	bR = 4
	d2 = d0
bV:
	gP = m.G1
	if gP == 2 {
		goto bW
	}
	d3 = d0
bX:
	gW = m.G1
	if gW == 0 {
		goto bY
	}
	bS = bR
	bT = d2
bZ:
	gZ = m.G1
	d4 = 0
	if base.B2i32(gZ == d4)|base.B2i32(d3 == d4) != 0 {
		goto b0
	}
b1:
	g1 = m.G1
	if g1 == 0 {
		goto b2
	}
b3:
	hb = m.G1
	if hb == 1 {
		b8 = bP
		b9 = dZ
		ca = bQ
		cb = aL
		cc = j
		cd = h
		ce = f
		cf = I
		cg = 2
		goto h
	}
	goto R
bU:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 8
	gM = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(d1)))
	gO = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	bR = gN
	d2 = gO
	goto bV
b4:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bS
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = bT
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 8
	goto b3
bW:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	d3 = gV
	goto bX
bY:
	gX = m.G0
	aM = gX - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM))) = bR
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	gY = *(*int32)(unsafe.Add(a, _consts[14]))
	bS = gY
	bT = aM
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn2269(m, bS, 16928276, bT)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto b4
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d6 = bU
	goto U
V:
	if k == 0 {
		goto o
	}
	if e&128 == 0 {
		goto o
	}
	if 0 <= x {
		goto o
	}
	hf = base.B2i32(e&112 == 16)
	if e&112 == 16 {
		goto b5
	}
	d7 = 0
b6:
	ah = 1
	hg = base.B2i32(e&3 == ah)
	if e&3 == ah {
		goto b7
	}
	d8 = g
b8:
	d9 = -1
	aN = s & 7
	ea = 8 - aN
	if aN != 0 {
		goto b9
	}
	bX = 0
ca:
	eb = int32(uint32(s) >> 3)
	ec = 0
	ed = base.B2i32(aN != ec)
	bY = g - eb - ed
	ee = 1
	ef = g * (k - ee)
	if e&3 == ah {
		goto cb
	}
	eg = ef
cc:
	if e&3 == ah {
		goto cd
	}
	eh = 0
ce:
	if e&112 == 16 {
		goto cf
	}
	aO = 1
cg:
	aP = ah
	aQ = c + eh
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = aQ + d7
	if bY == 0 {
		aT = bZ
		aU = aP
		goto A
	}
	if base.B2i32(eb+1 == g-ed) == 0 {
		goto ci
	}
	aS = bZ
	ep = aP
cj:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	eq = ep + (hj ^ 255)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(eq)
	aT = aS + aO
	aU = eq >> 8
A:
	if aN != 0 {
		goto ck
	}
	es = aU
cl:
	if aQ != eg+c {
		aP = es
		aQ = aQ + d8
		goto ch
	}
o:
	Z = x
	goto d
b5:
	d7 = g - 1
	goto b6
b7:
	d8 = 0 - g
	goto b8
b9:
	bX = int32(int64(d9<<(uint(ea)%32)) ^ int64(d9))
	goto ca
cb:
	eg = ec
	goto cc
cd:
	eh = ef
	goto ce
cf:
	aO = -1
	goto cg
ci:
	aR = bZ
	ei = aP
	ej = bY & -2
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ek = 255
	el = ei + (hh ^ ek)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(el)
	b0 = aR + aO
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	em = 8
	en = hi ^ ek + el>>(uint(em)%32)
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(en)
	b1 = en >> (uint(em) % 32)
	b2 = b0 + aO
	eo = ej - 2
	if eo != 0 {
		aR = b2
		ei = b1
		ej = eo
		goto cm
	}
	if bY&ee == 0 {
		aT = b2
		aU = b1
		goto A
	}
	aS = b2
	ep = b1
	goto cj
ck:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	er = aU + bX&(hk^-1)
	hl = bX & er
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(hl)
	es = er >> (uint(ea) % 32)
	goto cl
W:
	et = 1
	if X != b4-et {
		l = X
		G = j
		r = et
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b3+X<<2)))
	eu = base.B2i32(hn != 1)
	goto X
Y:
	ev = e & 80
	ew = 16
	aV = base.B2i32(ev == ew)
	if ev != ew {
		aj = l
		ak = aV
		al = h
		Y = f
		am = r
		goto e
	}
	if l == 0 {
		aj = l
		ak = aV
		al = h
		Y = f
		am = r
		goto e
	}
	ex = l & 3
	ey = 0
	if 4 <= uint32(l) {
		goto cn
	}
	eI = ey
co:
	aX = c + eI<<2
	eJ = ex
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aX)))
	eL = 16711935
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.I32_rotr(eK&eL, int32(8)) | base.I32_rotr(eK, int32(24))&eL
	eM = eJ - 1
	if eM != 0 {
		aX = aX + 4
		eJ = eM
		goto cp
	}
	eN = aV
	goto Z
cn:
	P = c
	ez = ey
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(P)))
	H = 16711935
	ai = 8
	aW = 24
	*(*int32)(unsafe.Add(a, uint32(P))) = base.I32_rotr(eA&H, ai) | base.I32_rotr(eA, aW)&H
	eB = 4
	eC = P + eB
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = base.I32_rotr(eD&H, ai) | base.I32_rotr(eD, aW)&H
	eE = P + ai
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = base.I32_rotr(eF&H, ai) | base.I32_rotr(eF, aW)&H
	eG = P + 12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = base.I32_rotr(eH&H, ai) | base.I32_rotr(eH, aW)&H
	b6 = ez + eB
	if l&-4 != b6 {
		P = P + 16
		ez = b6
		goto cq
	}
	if ex == 0 {
		aj = l
		ak = aV
		al = h
		Y = f
		am = r
		goto e
	}
	eI = b6
	goto co
aa:
	eO = e & 1
	if k == 0 {
		goto g
	}
	if ak^base.B2i32(eO == 0) != 0 {
		goto g
	}
	if k != 1 {
		goto cr
	}
	a4 = c
cs:
	eZ = a4 + g - 4
	if uint32(eZ) <= uint32(a4) {
		goto g
	}
	a5 = a4
	a6 = eZ
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(a5)))
	hv = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = hv
	*(*int32)(unsafe.Add(a, uint32(a6))) = hu
	e0 = 4
	e1 = a5 + e0
	e2 = a6 - e0
	if uint32(e1) < uint32(e2) {
		a5 = e1
		a6 = e2
		goto ct
	}
g:
	if eO == 0 {
		goto B
	}
	e3 = c + aj<<2 - 4
	if uint32(e3) <= uint32(c) {
		goto B
	}
	a7 = e3
	a8 = c
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	hx = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = hx
	*(*int32)(unsafe.Add(a, uint32(a7))) = hw
	e4 = 4
	e5 = a7 - e4
	e6 = a8 + e4
	if uint32(e6) < uint32(e5) {
		a7 = e5
		a8 = e6
		goto cu
	}
B:
	m.StepsLeft = b
	return Y << (uint(am) % 32)
cr:
	aY = c
	eP = 0
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY + g
	eQ = aZ - 4
	if uint32(aY) < uint32(eQ) {
		goto cw
	}
cx:
	b7 = g + aZ
	eU = b7 - 4
	if uint32(aZ) < uint32(eU) {
		goto cy
	}
cz:
	eY = eP + 2
	if k&-2 != eY {
		aY = b7
		eP = eY
		goto cv
	}
	if k&1 == 0 {
		goto g
	}
	a4 = b7
	goto cs
cw:
	a0 = aY
	a1 = eQ
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(a0)))
	hr = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = hr
	*(*int32)(unsafe.Add(a, uint32(a1))) = hq
	eR = 4
	eS = a0 + eR
	eT = a1 - eR
	if uint32(eS) < uint32(eT) {
		a0 = eS
		a1 = eT
		goto cA
	}
	goto cx
cy:
	a2 = aZ
	a3 = eU
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(a2)))
	ht = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ht
	*(*int32)(unsafe.Add(a, uint32(a3))) = hs
	eV = 4
	eW = a2 + eV
	eX = a3 - eV
	if uint32(eW) < uint32(eX) {
		a2 = eW
		a3 = eX
		goto cB
	}
	goto cz
ab:
	if an != 0 {
		Z = Q
		goto d
	}
	m.StepsLeft = b
	return Q << 1
ac:
	m.StepsLeft = b
	return Z
}
func Fn1569(m *base.Module, l0 int32, l1 int32) int32 {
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
	kg = Fn4212(m, f, p)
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
	Fn1537(m, f, bJ)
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
	bO = 16921354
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
	kO = *(*int32)(unsafe.Add(a, _consts[15]))
	dd = kO
	goto bf
bg:
	m.StepsLeft = b - 1
	kQ = Fn5826(m, dd, bO, dc, 2)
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
	k7 = Fn1555(m, f, ao, 0)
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
	lu = *(*int32)(unsafe.Add(a, _consts[16]))
	lv = *(*int32)(unsafe.Add(a, _consts[15]))
	dh = lv
	di = lu
	goto bp
bq:
	m.StepsLeft = b - 1
	lx = Fn5801(m, dh, bT, dg, di)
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
	l9 = *(*int32)(unsafe.Add(a, _consts[16]))
	ma = *(*int32)(unsafe.Add(a, _consts[15]))
	dn = ma
	do = l9
	goto bD
bE:
	m.StepsLeft = b - 1
	mc = Fn5801(m, dn, bY, dm, do)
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
	mt = Fn4372(m, f)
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
	mz = Fn1549(m, aD, bo, bn, aq, g, gP, b1, 17)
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
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(mD)+uint32(_consts[17]))))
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
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mG)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(mH)
	gW = aE + 1
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(mI)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(mJ)
	gX = aE + 2
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(mK)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(mL)
	dB = aE + 3
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+uint32(_consts[17]))))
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
	ca = 16921354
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
	nz = *(*int32)(unsafe.Add(a, _consts[15]))
	dM = nz
	goto dk
dl:
	m.StepsLeft = b - 1
	nB = Fn5826(m, dM, ca, dL, 2)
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
	nQ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[18])))
	cc = nQ
	aS = hl + 18625216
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
	nU = Fn1529(m, cd, 2, dQ)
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
	nX = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[19])))
	sM = *(*int64)(unsafe.Add(a, uint32(x<<3)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(x*132)+uint32(_consts[21]))) = nX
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
	hr = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dU = Fn8130(m, of, dT<<2)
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
	Fn2289(m, 16778572, hw)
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
	ov = Fn1561(m, j, aG, 0)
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
	oC = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = oC
	sN = *(*int64)(unsafe.Add(a, uint32(x<<3)+uint32(_consts[20])))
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
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cR-f5*jQ)<<1)+uint32(_consts[23]))))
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
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bC-jP*cQ))+uint32(_consts[17]))))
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
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(d4-hN))) = uint8(oK)
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+uint32(_consts[23]))))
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
	o4 = *(*int32)(unsafe.Add(a, _consts[16]))
	o5 = *(*int32)(unsafe.Add(a, _consts[15]))
	d9 = o5
	ea = o4
	goto d3
d4:
	m.StepsLeft = b - 1
	o7 = Fn5801(m, d9, cr, d8, ea)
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
	pP = *(*int32)(unsafe.Add(a, _consts[14]))
	cC = pP
	goto eq
er:
	ig = 0
	m.StepsLeft = b - 1
	Fn2269(m, cC, 16934528, ig)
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
	pV = Fn2735(m, cD, ii, 32794, 1610612736, ii, 16)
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
	Fn2745(m)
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
	p0 = Fn2867(m, bx)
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
	Fn1568(m, cE, a3, z, aI, aB, 0)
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
	Fn2888(m, qj)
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
	qq = Fn5802(m, cI, cH)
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
	qM = *(*int32)(unsafe.Add(a, _consts[14]))
	eD = qM
	eE = eC
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn2269(m, eD, 16882199, eE)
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
	q2 = *(*int32)(unsafe.Add(a, _consts[25]))
	cK = q2
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn2269(m, cK, 16942636, 0)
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
	q7 = *(*int32)(unsafe.Add(a, _consts[14]))
	cL = q7
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn2269(m, cL, 16819755, 0)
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
	rs = *(*int32)(unsafe.Add(a, _consts[14]))
	fp = rs
	fq = cM
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn2269(m, fp, 16928276, fq)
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
	r9 = *(*int32)(unsafe.Add(a, _consts[14]))
	fK = r9
	fL = fJ
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn2269(m, fK, 16882199, fL)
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
	sp = *(*int32)(unsafe.Add(a, _consts[25]))
	cO = sp
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2269(m, cO, 16942636, 0)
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
	su = *(*int32)(unsafe.Add(a, _consts[14]))
	cP = su
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2269(m, cP, 16819755, 0)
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
	sz = *(*int32)(unsafe.Add(a, _consts[14]))
	f4 = sz
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2269(m, f4, 16819755, 0)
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
func Fn2411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	mc = *(*int32)(unsafe.Add(a, _consts[26]))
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
	mx = Fn5817(m, bX, bY)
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
	mB = Fn4361(m, dK, dJ, dG)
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
		mQ = *(*int32)(unsafe.Add(a, _consts[27]))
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
	nc = Fn6752(m, V)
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
	ng = Fn6782(m, dS, dO)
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
	nC = *(*int32)(unsafe.Add(a, _consts[28]))
	b6 = nC
	goto a2
a3:
	m.StepsLeft = b - 1
	nE = Fn4349(m, a9, b6)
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
	nO = *(*int32)(unsafe.Add(a, _consts[27]))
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
	n5 = Fn6759(m, b9, dY, 2)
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
	Fn7931(m, d6)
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
	Fn2269(m, cb, 16876564, 0)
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
	oW = *(*int32)(unsafe.Add(a, _consts[14]))
	ed = oW
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2269(m, ed, 16802911, 0)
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
	p0 = Fn7317(m, cp)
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
	ep = Fn3941(m, p4)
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
	qr = Fn2867(m, 24600)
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
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[29]))) = 0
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
	qM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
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
	Fn8019(m, 16944970, 16885197, 108, 16836918)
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
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30]))) = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = r
	*(*int32)(unsafe.Add(a, uint32(r+4))) = r + 24584
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 8
	*(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[32]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[33])) = r
	m.StepsLeft = b - 1
	Fn8141(m, r)
	a = m.M
	b = m.StepsLeft
	ev = -1
	goto p
fb:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29]))) = 2
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
	qN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	ev = qN
	goto p
fa:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29]))) = 2
	ib = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = ib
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
	Fn7364(m, ez, eA)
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
	rJ = Fn2302(m, cy)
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
	rS = Fn4341(m, cC)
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
	r0 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn6772(m, cE)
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
	sk = Fn6775(m, cE, eK, cF)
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
	sy = *(*int32)(unsafe.Add(a, _consts[27]))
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
	sU = Fn6752(m, Y)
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
	sY = Fn6782(m, eT, eP)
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
	tc = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn6772(m, cK)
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
	tw = Fn6775(m, cK, eW, cL)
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
	t1 = Fn7324(m, cM, bm, -1, bm, bm, bm)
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
	Fn6772(m, cO)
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
	uA = Fn6775(m, cO, e0, cP)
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
	Fn2415(m, cQ, aT)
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
	uW = *(*int32)(unsafe.Add(a, _consts[34]))
	if uW != 0 {
		goto gx
	}
	m.StepsLeft = b - 1
	Fn8128(m, cU)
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
	jj = *(*int32)(unsafe.Add(a, _consts[22]))
	if jj == 0 {
		goto gy
	}
	bn = jj
gz:
	if bn == 0 {
		cV = bn
		goto g
	}
	uY = *(*int32)(unsafe.Add(a, _consts[35]))
	if uY != 0 {
		cV = bn
		goto g
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(bn+328)))
	m.StepsLeft = b - 1
	Fn2813(m, uZ, cU)
	a = m.M
	b = m.StepsLeft
	goto r
g:
	m.StepsLeft = b - 1
	u0 = Fn2724(m, cV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, u0, cU)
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
	jq = *(*int32)(unsafe.Add(a, _consts[22]))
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
	u7 = *(*int32)(unsafe.Add(a, _consts[36]))
	bp = 0
	aU = fa
	cZ = u7
	goto dB
dC:
	m.StepsLeft = b - 1
	u9 = Fn4349(m, aU, cZ)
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
	vg = Fn2867(m, 24600)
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
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[29]))) = 0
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
	vB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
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
	Fn8019(m, 16944970, 16885197, 108, 16836918)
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
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30]))) = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = s
	*(*int32)(unsafe.Add(a, uint32(s+4))) = s + 24584
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 8
	*(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[32]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[33])) = s
	m.StepsLeft = b - 1
	Fn8141(m, s)
	a = m.M
	b = m.StepsLeft
	ff = -1
	goto s
gQ:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29]))) = 2
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
	vC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	ff = vC
	goto s
gP:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29]))) = 2
	jE = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = jE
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
	wb = Fn6899(m, S, 3473, fn, fn)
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
	wh = Fn4346(m, S)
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
		bs = 18650180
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
	jV = 18651740
he:
	bs = jV
	goto h
hc:
	bs = 18650176
	goto h
hb:
	bs = 18650172
	goto h
hd:
	jV = 18650108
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
	ft = 16974256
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
	wU = Fn5832(m, 120)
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
	Fn5719(m, aW, fz, ft, c8)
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
	fC = 16974225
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
	xz = Fn5832(m, 120)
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
	Fn5719(m, aZ, fI, fC, db)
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
	fK = 16974290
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
	yd = Fn5832(m, 120)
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
	Fn5719(m, a0, fQ, fK, de)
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
	yQ = Fn4923(m)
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
	kC = *(*int32)(unsafe.Add(a, _consts[37]))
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
	yZ = *(*int32)(unsafe.Add(a, _consts[38]))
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
	y1 = Fn8092(m, dj, fW, bE, di)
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
	y5 = *(*int32)(unsafe.Add(a, _consts[39]))
	f0 = y5
	f1 = aH + 12
	goto ih
ii:
	kH = 1
	m.StepsLeft = b - 1
	y7 = Fn6986(m, fZ, f0, kH, f1)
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
	zn = *(*int32)(unsafe.Add(a, _consts[34]))
	if zn != 0 {
		goto io
	}
	m.StepsLeft = b - 1
	Fn8128(m, bG)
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
	kI = *(*int32)(unsafe.Add(a, _consts[22]))
	if kI == 0 {
		goto ip
	}
	bH = kI
iq:
	if bH == 0 {
		dk = bH
		goto i
	}
	zp = *(*int32)(unsafe.Add(a, _consts[35]))
	if zp != 0 {
		dk = bH
		goto i
	}
	zq = *(*int32)(unsafe.Add(a, uint32(bH+328)))
	m.StepsLeft = b - 1
	Fn2813(m, zq, bG)
	a = m.M
	b = m.StepsLeft
	goto x
i:
	m.StepsLeft = b - 1
	zr = Fn2724(m, dk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, zr, bG)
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
	Fn7364(m, gc, gd)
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
	z7 = *(*int32)(unsafe.Add(a, _consts[34]))
	if z7 != 0 {
		goto iH
	}
	m.StepsLeft = b - 1
	Fn8128(m, ac)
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
	Ad = *(*int32)(unsafe.Add(a, _consts[34]))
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
	k1 = *(*int32)(unsafe.Add(a, _consts[22]))
	if k1 == 0 {
		goto iI
	}
	bM = k1
iJ:
	if bM == 0 {
		dp = bM
		goto j
	}
	z9 = *(*int32)(unsafe.Add(a, _consts[35]))
	if z9 != 0 {
		dp = bM
		goto j
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(bM+328)))
	m.StepsLeft = b - 1
	Fn2813(m, Aa, ac)
	a = m.M
	b = m.StepsLeft
	goto y
j:
	m.StepsLeft = b - 1
	Ab = Fn2724(m, dp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, Ab, ac)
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
	Fn7372(m, ds, dt, 0)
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
	Fn7931(m, gv)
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
	AX = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn7931(m, gD)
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
	Fn7931(m, gF)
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
func Fn3234(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	return
}
func Fn3318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, mW, mX, mY, mZ, m0, I, m1, m2, m3, m4, m5, m6, m7, m8, m9 int32
	var na, nb, nc, r, a6, N, ha, ed, hb, Z, aa, ab, ac, ad, ae, nd int32
	var ne, nf, ng, nh, ni, nj, c, nk, nl, ee, nm, bU, q, nn, hc, hd int32
	var he, aH, af, no, hf, np, hg, bV, nq, nr, ns, nt, nu, ef, nv, nw int32
	var nx, bW, eg, hh, ny, nz, nA, nB, nC, nD, nE, hi, nF, nG, eh, nH int32
	var hj, hk, nI, nJ, hl, nK, nL, nM, nN, nO, nP, nQ, ei, nR, nS, nT int32
	var hm, nU, bX, nV, hn, nW, bY, nX, ej, nY, nZ, n0, n1, n2, ho, n3 int32
	var n4, bZ, hp, n5, n6, n7, n8, n9, oa, ob, hq, oc, hr, aw, hs, od int32
	var oe, of, ht, og, oh, ek, oi, hu, oj, ok, ol, om, on, oo, op, hv int32
	var oq, or, os, hw, hx, ot, a7, ou, ov, ow, b0, ox, oy, b1, an, oz int32
	var b2, oA, oB, oC, oD, oE, el, oF, oG, oH, O, hy, hz, oI, oJ, oK int32
	var oL, oM, oN, oO, hA, oP, hB, b3, em, hC, oQ, hD, hE, en, b4, oR int32
	var hF, eo, oS, hG, oT, oU, ep, oV, oW, oX, oY, hH, hI, aI, eq, oZ int32
	var hJ, o0, er, hK, o1, o2, o3, o4, o5, o6, o7, o8, o9, es, pa, pb int32
	var pc, a8, pd, b5, pe, b6, b7, hL, b8, et, eu, pf, pg, a9, ba, bb int32
	var bc, ph, pi, pj, hM, F, A, y, B, hN, ao, J, b9, hO, ca, pk int32
	var hP, cb, bd, pl, cc, pm, pn, cd, po, pp, pq, pr, hQ, P, ps, hR int32
	var pt, pu, ce, ax, aJ, pv, hS, pw, ev, px, py, pz, pA, pB, cf, pC int32
	var pD, pE, pF, cg, ew, hT, hU, pG, pH, pI, pJ, pK, pL, pM, hV, pN int32
	var pO, pP, ex, ey, pQ, hW, pR, pS, hX, pT, pU, pV, pW, pX, pY, pZ int32
	var ch, p0, p1, p2, hY, p3, ci, p4, cj, p5, p6, p7, hZ, ck, h0, p8 int32
	var p9, cl, qa, qb, qc, qd, qe, qf, h1, qg, qh, be, bf, qi, qj, qk int32
	var ql, qm, qn, qo, ez, qp, h2, qq, h3, h4, qr, qs, eA, qt, cm, qu int32
	var qv, eB, qw, qx, h5, qy, h6, qz, h7, h8, h9, qA, qB, qC, qD, qE int32
	var qF, ia, qG, qH, qI, eC, qJ, ib, qK, qL, aK, eD, aL, qM, qN, ic int32
	var qO, qP, eE, eF, id, ie, ig, ih, ii, cn, C, co, G, qQ, qR, qS int32
	var ag, qT, H, qU, ij, cp, bg, qV, cq, qW, qX, cr, qY, qZ, q0, ik int32
	var q1, il, im, in, cs, q2, ct, q3, eG, q4, q5, q6, q7, q8, bh, q9 int32
	var ra, rb, rc, rd, io, ap, ip, ah, ay, re, rf, rg, rh, ri, rj, rk int32
	var cu, rl, eH, rm, rn, ro, rp, rq, iq, cv, cw, ir, is, rr, it, eI int32
	var rs, rt, ru, rv, rw, cx, rx, ry, rz, rA, cy, eJ, iu, iv, rB, rC int32
	var rD, rE, rF, rG, rH, iw, rI, rJ, rK, eK, eL, rL, ix, rM, rN, iy int32
	var rO, rP, rQ, rR, rS, rT, rU, cz, rV, rW, rX, iz, rY, cA, rZ, cB int32
	var r0, r1, iA, r2, iB, iC, eM, r3, r4, eN, r5, r6, r7, r8, r9, sa int32
	var iD, sb, sc, bi, bj, sd, se, sf, sg, sh, si, sj, eO, sk, iE, sl int32
	var iF, iG, sm, sn, iH, so, eP, sp, sq, eQ, sr, ss, iI, st, su, iJ int32
	var iK, iL, sv, sw, sx, sy, sz, sA, iM, sB, sC, sD, sE, sF, eR, sG int32
	var eS, iN, iO, eT, sH, sI, iP, eU, eV, eW, sJ, sK, sL, sM, sN, sO int32
	var bk, sP, sQ, sR, sS, eX, eY, sT, sU, sV, sW, sX, sY, sZ, s0, eZ int32
	var s1, s2, s3, s4, s5, s6, s7, s8, iQ, s9, ta, tb, tc, td, te, tf int32
	var iR, tg, th, ti, tj, tk, tl, tm, aM, e0, tn, iS, iT, to, iU, iV int32
	var cC, cD, cE, tp, iW, tq, aN, tr, ts, tt, tu, tv, aO, tw, tx, ty int32
	var tz, tA, tB, X, iX, e1, iY, iZ, i0, tC, tD, tE, tF, tG, tH, tI int32
	var i1, tJ, tK, tL, tM, i2, i3, tN, e2, i4, e3, tO, i5, i6, cF, bl int32
	var e4, i7, tP, tQ, tR, e5, tS, i8, tT, tU, tV, tW, e6, i9, tX, tY int32
	var tZ, t0, t1, t2, t3, t4, t5, t6, aP, t7, t8, t9, ua, ub, uc, ja int32
	var e7, jb, jc, ud, jd, je, cG, bm, az, ue, uf, cH, ug, uh, jf, ui int32
	var uj, ai, bn, uk, jg, ul, cI, um, un, uo, up, uq, e8, ur, us, ut int32
	var Q, jh, ji, uu, uv, uw, ux, uy, uz, uA, jj, uB, jk, cJ, e9, jl int32
	var uC, jm, jn, fa, cK, uD, jo, fb, uE, jp, uF, uG, fc, uH, uI, uJ int32
	var uK, jq, jr, aQ, fd, uL, js, uM, fe, jt, uN, uO, uP, uQ, uR, uS int32
	var uT, uU, uV, ff, uW, uX, uY, bo, uZ, cL, u0, cM, ju, fg, cN, u1 int32
	var u2, u3, jv, u4, u5, jw, aA, bp, fh, u6, jx, u7, cO, bq, u8, jy int32
	var u9, fi, va, vb, vc, vd, ve, jz, vf, vg, jA, jB, vh, vi, vj, vk int32
	var vl, vm, vn, jC, vo, vp, cP, vq, fj, jD, vr, vs, fk, fl, cQ, vt int32
	var jE, vu, vv, fm, vw, jF, vx, vy, jG, cR, vz, vA, vB, vC, vD, vE int32
	var vF, jH, vG, vH, vI, fn, vJ, jI, cS, vK, vL, vM, vN, vO, vP, jJ int32
	var vQ, vR, br, bs, vS, vT, vU, vV, vW, vX, vY, fo, vZ, jK, v0, jL int32
	var jM, v1, v2, fp, v3, cT, v4, v5, fq, v6, v7, jN, v8, jO, v9, jP int32
	var jQ, jR, wa, wb, wc, wd, we, wf, jS, wg, wh, wi, fr, wj, jT, wk int32
	var s, bt, v, jU, aj, fs, ak, aq, ar, jV, as, wl, jW, wm, ft, bu int32
	var wn, jX, wo, fu, wp, wq, wr, ws, wt, jY, wu, wv, jZ, j0, ww, wx int32
	var wy, wz, wA, wB, wC, j1, wD, wE, cU, wF, fv, j2, wG, wH, fw, fx int32
	var cV, wI, j3, wJ, wK, fy, wL, j4, wM, wN, j5, cW, wO, wP, wQ, wR int32
	var wS, wT, wU, j6, wV, wW, wX, fz, wY, j7, u, wZ, j8, j9, bv, aR int32
	var R, w0, ka, w1, cX, w2, w3, w4, w5, w6, cY, w7, w8, w9, xa, cZ int32
	var fA, kb, kc, xb, xc, xd, xe, xf, xg, xh, kd, xi, xj, xk, fB, fC int32
	var xl, ke, xm, xn, kf, xo, xp, xq, xr, xs, xt, xu, c0, xv, xw, xx int32
	var kg, xy, c1, xz, kh, xA, c2, xB, fD, xC, xD, xE, xF, xG, ki, xH int32
	var xI, c3, kj, xJ, xK, xL, xM, xN, xO, xP, kk, xQ, kl, aB, km, xR int32
	var xS, xT, kn, xU, xV, fE, xW, ko, xX, xY, xZ, x0, x1, x2, x3, kp int32
	var x4, x5, x6, kq, x7, bw, x8, x9, ya, c4, yb, yc, c5, at, yd, c6 int32
	var ye, yf, yg, yh, yi, fF, yj, yk, yl, S, kr, ks, ym, yn, yo, yp int32
	var yq, yr, ys, kt, yt, ku, c7, fG, kv, yu, kw, kx, fH, c8, yv, ky int32
	var fI, yw, kz, yx, yy, fJ, yz, yA, yB, yC, kA, kB, aS, fK, yD, kC int32
	var yE, fL, kD, yF, yG, yH, yI, yJ, yK, yL, yM, yN, fM, yO, yP, yQ int32
	var bx, yR, c9, yS, da, db, kE, dc, fN, fO, yT, yU, dd, de, df, dg int32
	var yV, kF, kG, w, kH, x, D, kI, aT, t, aC, z, yW, yX, kJ, yY int32
	var kK, by, yZ, kL, y0, dh, y1, y2, y3, y4, y5, di, y6, y7, y8, y9 int32
	var dj, fP, kM, kN, za, zb, zc, zd, ze, zf, zg, kO, zh, zi, zj, fQ int32
	var fR, zk, kP, zl, zm, kQ, zn, zo, zp, zq, zr, zs, zt, dk, zu, zv int32
	var zw, kR, zx, dl, zy, kS, zz, bz, zA, fS, zB, zC, zD, zE, zF, kT int32
	var zG, zH, dm, kU, zI, zJ, zK, zL, zM, zN, zO, kV, zP, kW, aD, kX int32
	var zQ, zR, zS, kY, zT, zU, fT, zV, kZ, zW, zX, zY, zZ, z0, z1, z2 int32
	var k0, z3, z4, z5, k1, z6, bA, z7, z8, z9, k2, dn, k3, au, do, fU int32
	var Aa, dp, Ab, Ac, Ad, Ae, Af, fV, Ag, Ah, Ai, T, k4, k5, Aj, Ak int32
	var Al, Am, An, Ao, Ap, k6, Aq, k7, dq, fW, k8, Ar, k9, la, fX, dr int32
	var As, lb, fY, At, lc, Au, Av, fZ, Aw, Ax, Ay, Az, ld, le, aU, f0 int32
	var AA, lf, AB, f1, lg, AC, AD, AE, AF, AG, AH, AI, AJ, AK, f2, AL int32
	var AM, AN, bB, AO, ds, AP, dt, lh, li, du, f3, AQ, AR, AS, AT, lj int32
	var aE, dv, bC, AU, AV, dw, AW, lk, AX, dx, AY, AZ, A0, A1, A2, dy int32
	var A3, A4, A5, A6, aF, ll, lm, ln, A7, A8, A9, Ba, Bb, Bc, Bd, dz int32
	var Be, f4, dA, bD, f5, Bf, lo, lp, f6, dB, Bg, lq, f7, Bh, lr, Bi int32
	var Bj, f8, Bk, Bl, ls, Bm, lt, lu, lv, dC, Bn, Bo, bE, Bp, Bq, lw int32
	var Br, f9, Bs, ga, Bt, Bu, gb, gc, gd, ge, Bv, Bw, Bx, By, Bz, BA int32
	var dD, BB, BC, BD, BE, BF, BG, lx, aV, BH, ly, BI, BJ, lz, lA, bF int32
	var Y, BK, gf, BL, BM, BN, BO, BP, dE, BQ, BR, BS, BT, E, gg, gh int32
	var lB, BU, BV, BW, BX, BY, BZ, B0, bG, B1, bH, B2, B3, dF, dG, lC int32
	var lD, B4, lE, B5, B6, B7, lF, aW, B8, B9, Ca, lG, Cb, gi, Cc, aX int32
	var bI, Cd, Ce, Cf, lH, lI, Cg, Ch, gj, Ci, Cj, Ck, dH, dI, dJ, Cl int32
	var Cm, Cn, Co, Cp, Cq, dK, Cr, Cs, Ct, lJ, Cu, lK, Cv, dL, aY, bJ int32
	var Cw, Cx, bK, Cy, Cz, CA, gk, CB, CC, K, bL, CD, CE, CF, CG, dM int32
	var CH, lL, lM, CI, CJ, gl, dN, dO, CK, CL, CM, gm, CN, lN, lO, dP int32
	var aZ, CO, CP, CQ, av, CR, dQ, CS, CT, CU, CV, CW, gn, CX, CY, CZ int32
	var U, lP, lQ, C0, C1, C2, C3, C4, C5, C6, lR, C7, lS, dR, gp, lT int32
	var C8, lU, lV, gq, dS, C9, lW, gr, Da, lX, Db, Dc, gs, Dd, De, Df int32
	var Dg, lY, lZ, a0, gt, Dh, l3, Di, gu, l4, Dj, Dk, Dl, Dm, Dn, Do int32
	var Dp, Dq, Dr, gv, Ds, Dt, Du, bM, Dv, a1, Dw, Dx, dT, Dy, l5, dU int32
	var gw, Dz, l6, dV, gx, DA, DB, gy, gz, DC, dW, dX, dY, dZ, d0, DD int32
	var gA, DE, DF, DG, DH, DI, l7, DJ, DK, l8, l9, DL, DM, DN, DO, DP int32
	var DQ, DR, ma, DS, DT, gB, mb, gC, gD, DU, mc, DV, DW, DX, DY, DZ int32
	var D0, D1, D2, md, D3, D4, D5, D6, D7, D8, d1, D9, Ea, Eb, gE, me int32
	var gF, gG, gH, gI, Ec, Ed, Ee, d2, d3, Ef, Eg, Eh, Ei, Ej, Ek, gJ int32
	var El, Em, En, d4, gK, gL, Eo, Ep, Eq, Er, Es, Et, Eu, gM, Ev, mf int32
	var Ew, Ex, gN, Ey, mg, Ez, EA, mh, mi, EB, EC, ED, EE, EF, EG, gO int32
	var EH, EI, EJ, EK, EL, aG, gP, bN, a2, a3, a4, EM, EN, al, bO, EO int32
	var mj, EP, d5, EQ, ER, ES, ET, EU, gQ, EV, EW, EX, V, mk, ml, EY int32
	var EZ, E0, E1, E2, E3, E4, mm, E5, mn, d6, gR, mo, E6, mp, mq, gS int32
	var d7, E7, mr, gT, E8, ms, E9, Fa, gU, Fb, Fc, Fd, Fe, mt, mu, a5 int32
	var gV, Ff, mv, Fg, gW, mw, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, gX int32
	var Fq, Fr, Fs, bP, Ft, bQ, Fu, gY, d8, Fv, Fw, Fx, mx, Fy, Fz, my int32
	var am, d9, gZ, FA, FB, bR, FC, mz, FD, g0, FE, FF, FG, FH, FI, mA int32
	var FJ, FK, mB, mC, FL, FM, FN, FO, FP, FQ, FR, mD, FS, FT, ea, FU int32
	var g1, mE, FV, FW, g2, g3, eb, FX, mF, FY, FZ, g4, F0, mG, F1, F2 int32
	var mH, ec, F3, F4, F5, F6, F7, F8, F9, mI, Ga, Gb, Gc, g5, Gd, mJ int32
	var g6, Ge, Gf, Gg, Gh, Gi, Gj, mK, Gk, Gl, bS, bT, Gm, Gn, Go, Gp int32
	var Gq, Gr, Gs, g7, Gt, mL, Gu, mM, mN, Gv, Gw, mO, Gx, g8, Gy, Gz int32
	var g9, GA, GB, mP, GC, GD, mQ, mR, mS, GE, GF, GG, GH, GI, GJ, mT int32
	var GK, GL, GM, GN, GO, GP, GQ, GR, mU, mV, GS, d, e, f, g, h int32
	var i, j, k, l, n, o, p, GT, GU, GV, GW, GX, GY, L, GZ, G3 int32
	var G4 int32
	_, _ = ss, GB
	W = 0
	mW = m.G1
	if mW == 2 {
		goto ah
	}
	r = l0
	a6 = l1
	N = l2
	ha = W
	ed = W
	hb = W
	Z = W
	aa = W
	ab = W
	ac = W
	ad = W
	ae = W
ai:
	nd = m.G1
	if nd == 2 {
		goto aj
	}
	c = W
ak:
	nk = m.G1
	if nk == 0 {
		goto al
	}
	bU = ha
	q = hb
am:
	nn = m.G1
	if nn == 0 {
		goto an
	}
	aH = bU
	af = ed
ao:
	no = m.G1
	if af != 0 {
		goto ap
	}
	hf = 1
aq:
	if hf != 0 {
		goto ar
	}
	hn = a6
as:
	nW = m.G1
	if nW != 0 {
		goto at
	}
	bY = q + 4
au:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(c == 1) != 0 {
		goto av
	}
	a7 = bY
aw:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(c == 2) != 0 {
		goto ax
	}
ay:
	ow = m.G1
	if ow == 0 {
		goto az
	}
	b1 = a7
	an = aH
aA:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(c == 3) != 0 {
		goto aB
	}
	b5 = Z
aC:
	pe = m.G1
	if pe == 0 {
		goto aD
	}
	b8 = b1
	et = b5
	eu = aa
aE:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(c == 4) != 0 {
		goto aF
	}
aG:
	a9 = b8
	ba = an
	bb = et
	bc = eu
o:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(c == 5) != 0 {
		goto aH
	}
aI:
	pj = m.G1
	if pj == 0 {
		goto aJ
	}
	hM = ba
	F = bb
	A = ab
	y = ad
	B = ae
aK:
	hN = a9
	ao = N
	J = hM
	b9 = af
	hO = bc
	ca = ac
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = m.G1
	if pk == 0 {
		goto aM
	}
	cb = hN
	bd = hO
aN:
	pl = m.G1
	if pl == 0 {
		goto aO
	}
	cc = b9
aP:
	pm = m.G1
	if pm == 0 {
		goto aQ
	}
	cd = cb
aR:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(c == 6) != 0 {
		goto aS
	}
aT:
	pq = m.G1
	if pq == 0 {
		goto aU
	}
	hQ = cd
aV:
	P = hQ
aW:
	ps = m.G1
	if ps == 0 {
		goto aX
	}
	ce = cc
	ax = bd
	aJ = ca
aY:
	pv = m.G1
	if aJ != 0 {
		goto aZ
	}
	hS = 1
a0:
	if hS != 0 {
		goto a1
	}
	cj = ce
a2:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(c == 8) != 0 {
		goto a3
	}
	hZ = ax
a4:
	ck = cj
	h0 = hZ
a5:
	p8 = m.G1
	if p8 == 0 {
		goto a6
	}
	cl = h0
a7:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(c == 9) != 0 {
		goto a8
	}
	ib = ck
a9:
	qK = m.G1
	if qK == 0 {
		goto ba
	}
	ie = P
	ig = ib
	ih = cl
	ii = aJ
bb:
	cn = ie
	C = ig
	co = ih
	G = ii
F:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(c == 10) != 0 {
		goto bc
	}
	ag = cn
bd:
	qT = m.G1
	if qT != 0 {
		goto be
	}
	H = base.B2i32(ag&-5 == 2)
bf:
	qU = m.G1
	if qU == 0 {
		goto bg
	}
	cp = ao
	bg = J
bh:
	qV = m.G1
	if qV == 0 {
		goto bi
	}
	cq = cp
bj:
	qW = m.G1
	if qW == 0 {
		goto bk
	}
	cr = cq
bl:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(c == 11) != 0 {
		goto bm
	}
bn:
	q0 = m.G1
	if q0 == 0 {
		goto bo
	}
	il = cr
	im = bg
bp:
	in = il
	cs = im
bq:
	q2 = m.G1
	if q2 != 0 {
		goto br
	}
	ct = q + 4
bs:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(c == 12) != 0 {
		goto bt
	}
bu:
	eX = ct
	eY = cs
bv:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(c == 13) != 0 {
		goto bw
	}
bx:
	tm = m.G1
	if tm == 0 {
		goto by
	}
	aM = eX
	e0 = eY
bz:
	tn = m.G1
	if tn == 0 {
		goto bA
	}
	iT = ag
bB:
	to = m.G1
	if to == 0 {
		goto bC
	}
	cC = iT
	cD = e0
	cE = F
bD:
	tp = m.G1
	if cE != 0 {
		goto bE
	}
	iW = 1
bF:
	if iW != 0 {
		goto bG
	}
bH:
	uc = m.G1
	if uc == 0 {
		goto bI
	}
	cG = cC
	bm = cD
	az = cE
bJ:
	ue = m.G1
	if ue == 0 {
		goto bK
	}
	cH = cG
bL:
	ug = m.G1
	if base.B2i32(ug == 0)|base.B2i32(c == 15) != 0 {
		goto bM
	}
bN:
	jf = cH
bO:
	ui = m.G1
	if ui == 0 {
		goto bP
	}
	ai = jf
	bn = aM
bQ:
	uk = m.G1
	if bn != 0 {
		goto bR
	}
	jg = 1
bS:
	if jg == 0 {
		aA = ai
		bp = bn
		fh = bm
		goto G
	}
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(c == 16) != 0 {
		goto bT
	}
	cL = bn
bU:
	u0 = m.G1
	if u0 == 0 {
		goto bV
	}
	fg = cL
	cN = bm
bW:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(c == 17) != 0 {
		goto bX
	}
	jv = ai
bY:
	u4 = m.G1
	if u4 == 0 {
		goto bZ
	}
	jw = jv
b0:
	aA = jw
	bp = fg
	fh = cN
G:
	u6 = m.G1
	if u6 == 0 {
		goto b1
	}
	cO = r
	bq = fh
b2:
	u8 = m.G1
	if bq != 0 {
		goto b3
	}
	jy = 1
b4:
	if jy != 0 {
		goto b5
	}
	cS = bq
b6:
	vK = m.G1
	if base.B2i32(vK == 0)|base.B2i32(c == 19) != 0 {
		goto b7
	}
	jT = cO
b8:
	wk = m.G1
	if wk == 0 {
		mV = aA
		goto b9
	}
	s = jT
	bt = aA
	v = bp
	jU = cS
	aj = C
	fs = az
	ak = H
	aq = A
	ar = G
	jV = y
	as = B
ca:
	wl = m.G1
	if wl == 0 {
		goto cb
	}
	ft = jU
	bu = jV
cc:
	wn = m.G1
	if bu != 0 {
		goto cd
	}
	jX = 1
ce:
	if jX != 0 {
		goto cf
	}
	u = bu
cg:
	wZ = m.G1
	if wZ == 0 {
		goto ch
	}
	bv = bt
	aR = ft
	R = fs
ci:
	w0 = m.G1
	if bv != 0 {
		goto cj
	}
	ka = 1
ck:
	if ka != 0 {
		goto cl
	}
	kh = bv
cm:
	xA = m.G1
	if xA != 0 {
		goto cn
	}
	c2 = q + 4
co:
	xB = m.G1
	if base.B2i32(xB == 0)|base.B2i32(c == 22) != 0 {
		goto cp
	}
	bw = c2
cq:
	x8 = m.G1
	if base.B2i32(x8 == 0)|base.B2i32(c == 23) != 0 {
		goto cr
	}
cs:
	ya = m.G1
	if ya == 0 {
		goto ct
	}
	c5 = bw
	at = aR
cu:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(c == 24) != 0 {
		goto cv
	}
	c9 = aj
cw:
	yS = m.G1
	if yS == 0 {
		goto cx
	}
	dc = c5
	fN = c9
	fO = ak
cy:
	yT = m.G1
	if base.B2i32(yT == 0)|base.B2i32(c == 25) != 0 {
		goto cz
	}
cA:
	dd = dc
	de = at
	df = fN
	dg = fO
p:
	yV = m.G1
	if yV == 0 {
		goto cB
	}
	kG = dd
	w = dg
	kH = ar
	x = as
cC:
	D = kG
	kI = de
	aT = df
	t = R
	aC = aq
	z = kH
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yW = m.G1
	if yW == 0 {
		goto cE
	}
	by = kI
cF:
	yZ = m.G1
	if by != 0 {
		goto cG
	}
	kL = 1
cH:
	if kL != 0 {
		goto cI
	}
	kS = by
cJ:
	zz = m.G1
	if zz != 0 {
		goto cK
	}
	bz = q + 28
cL:
	zA = m.G1
	if base.B2i32(zA == 0)|base.B2i32(c == 27) != 0 {
		goto cM
	}
	bA = aT
cN:
	z7 = m.G1
	if base.B2i32(z7 == 0)|base.B2i32(c == 28) != 0 {
		goto cO
	}
cP:
	z9 = m.G1
	if z9 == 0 {
		goto cQ
	}
	au = bz
	do = bA
	fU = aC
cR:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(c == 29) != 0 {
		goto cS
	}
	ds = fU
cT:
	AP = m.G1
	if AP == 0 {
		goto cU
	}
	du = do
	f3 = ds
cV:
	AQ = m.G1
	if base.B2i32(AQ == 0)|base.B2i32(c == 30) != 0 {
		goto cW
	}
cX:
	AS = m.G1
	if AS == 0 {
		goto cY
	}
	lj = au
cZ:
	aE = lj
	dv = du
	bC = f3
q:
	AU = m.G1
	if AU == 0 {
		goto c0
	}
	dw = dv
c1:
	AW = m.G1
	if dw != 0 {
		goto c2
	}
	lk = 1
c3:
	if lk != 0 {
		goto c4
	}
	aV = aE
c5:
	BH = m.G1
	if BH == 0 {
		goto c6
	}
	bF = dw
	Y = bC
c7:
	BK = m.G1
	if base.B2i32(BK == 0)|base.B2i32(c == 32) != 0 {
		goto c8
	}
	lK = aV
c9:
	Cv = m.G1
	if Cv == 0 {
		goto da
	}
	aY = lK
	bJ = bF
db:
	Cw = m.G1
	if Cw == 0 {
		goto dc
	}
	bK = D
dd:
	Cy = m.G1
	if base.B2i32(Cy == 0)|base.B2i32(c == 33) != 0 {
		goto de
	}
df:
	CA = m.G1
	if CA == 0 {
		aG = s
		gP = bK
		bN = aY
		a2 = bJ
		a3 = Y
		a4 = z
		goto H
	}
	gk = bK
dg:
	CB = m.G1
	if CB == 0 {
		goto dh
	}
	K = gk
	bL = bJ
di:
	CD = m.G1
	if base.B2i32(CD == 0)|base.B2i32(c == 34) != 0 {
		goto dj
	}
dk:
	CF = m.G1
	if CF == 0 {
		goto dl
	}
	dM = aY
dm:
	CH = m.G1
	if CH == 0 {
		goto dn
	}
	dN = dM
	dO = bL
do:
	CK = m.G1
	if base.B2i32(CK == 0)|base.B2i32(c == 35) != 0 {
		goto dp
	}
	gm = dN
dq:
	CN = m.G1
	if CN != 0 {
		goto dr
	}
	lN = gm + z
ds:
	lO = gm
	dP = dO
	aZ = lN
dt:
	CO = m.G1
	if CO == 0 {
		goto du
	}
	av = lO
dv:
	CR = m.G1
	if base.B2i32(CR == 0)|base.B2i32(c == 36) != 0 {
		goto dw
	}
	a1 = dP
dx:
	Dw = m.G1
	if Dw == 0 {
		goto dy
	}
	dT = Y
dz:
	Dy = m.G1
	if Dy == 0 {
		goto dA
	}
	dV = a1
	gx = dT
dB:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(c == 37) != 0 {
		goto dC
	}
dD:
	gy = dV
	gz = gx
dE:
	DC = m.G1
	if DC == 0 {
		goto dF
	}
	dW = K
	dX = av
	dY = gy
	dZ = gz
	d0 = aZ
dG:
	DD = m.G1
	if base.B2i32(DD == 0)|base.B2i32(c == 38) != 0 {
		goto dH
	}
dI:
	D7 = m.G1
	if D7 == 0 {
		goto dJ
	}
	d1 = s
dK:
	D9 = m.G1
	if base.B2i32(D9 == 0)|base.B2i32(c == 39) != 0 {
		goto dL
	}
dM:
	Eb = m.G1
	if Eb == 0 {
		goto dN
	}
	gE = d1
	me = dW
	gF = dX
	gG = dY
	gH = dZ
	gI = d0
dO:
	Ec = m.G1
	if Ec == 0 {
		goto dP
	}
	d2 = gE
	d3 = me
dQ:
	Ef = m.G1
	if base.B2i32(Ef == 0)|base.B2i32(c == 40) != 0 {
		goto dR
	}
dS:
	EL = m.G1
	if EL == 0 {
		goto dT
	}
	aG = d2
	gP = d3
	bN = gF
	a2 = gG
	a3 = gH
	a4 = gI
H:
	EM = m.G1
	if EM == 0 {
		goto dU
	}
	al = gP
	bO = v
dV:
	EO = m.G1
	if bO != 0 {
		goto dW
	}
	mj = 1
dX:
	if mj == 0 {
		am = al
		d9 = bO
		gZ = bN
		goto I
	}
	EP = m.G1
	if base.B2i32(EP == 0)|base.B2i32(c == 41) != 0 {
		goto dY
	}
	bQ = bO
dZ:
	Fu = m.G1
	if Fu == 0 {
		goto d0
	}
	d8 = bN
d1:
	Fv = m.G1
	if base.B2i32(Fv == 0)|base.B2i32(c == 42) != 0 {
		goto d2
	}
	mx = al
d3:
	Fy = m.G1
	if Fy == 0 {
		goto d4
	}
	my = mx
d5:
	am = my
	d9 = bQ
	gZ = d8
I:
	FA = m.G1
	if FA == 0 {
		goto d6
	}
	bR = gZ
d7:
	FC = m.G1
	if bR != 0 {
		goto d8
	}
	mz = 1
d9:
	if mz != 0 {
		goto ea
	}
	g6 = bR
eb:
	Ge = m.G1
	if base.B2i32(Ge == 0)|base.B2i32(c == 44) != 0 {
		goto ec
	}
ed:
	GO = m.G1
	if GO == 0 {
		goto ee
	}
	mU = am
ef:
	mV = mU
b9:
	GS = m.G1
	if GS == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 48
	m0 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(I)))
	m2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m6 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	m7 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	m8 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	m9 = *(*int32)(unsafe.Add(a, uint32(I)+36))
	na = *(*int32)(unsafe.Add(a, uint32(I)+40))
	nb = *(*int32)(unsafe.Add(a, uint32(I)+44))
	nc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	r = m1
	a6 = nc
	N = m2
	ha = m3
	ed = m4
	hb = m5
	Z = m6
	aa = m7
	ab = m8
	ac = m9
	ad = na
	ae = nb
	goto ai
a:
	GT = m.G2
	GU = *(*int32)(unsafe.Add(a, uint32(GT)))
	*(*int32)(unsafe.Add(a, uint32(GU))) = p
	GV = m.G2
	GW = m.G2
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	*(*int32)(unsafe.Add(a, uint32(GV))) = GX + 4
	GY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(GY)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = o
	GZ = m.G2
	G3 = m.G2
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	*(*int32)(unsafe.Add(a, uint32(GZ))) = G4 + 48
	m.StepsLeft = b
	return 0
aj:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	c = nj
	goto ak
al:
	nl = m.G0
	ee = nl - 32
	m.G0 = ee
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = N
	nm = *(*int32)(unsafe.Add(a, uint32(r+72)))
	bU = nm
	q = ee
	goto am
an:
	if bU == 0 {
		goto eh
	}
	he = bU
ei:
	aH = he
	af = base.B2i32(N != 2)
	goto ao
eh:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(r+13))))
	hd = base.B2i32(hc&16 == 0)
	if hc&16 == 0 {
		s = r
		bt = a6
		v = N
		jU = hd
		aj = ed
		fs = Z
		ak = aa
		aq = ab
		ar = ac
		jV = ad
		as = ae
		goto ca
	}
	he = hd
	goto ei
ap:
	hf = no
	goto aq
ar:
	np = m.G1
	hg = 0
	if base.B2i32(np == hg)|base.B2i32(c == hg) != 0 {
		goto ej
	}
	bX = a6
ek:
	nV = m.G1
	if nV == 0 {
		goto el
	}
	hn = bX
	goto as
ej:
	bV = 0
	nq = m.G1
	if nq == 2 {
		goto em
	}
	bW = bV
	eg = bV
	hh = bV
en:
	ny = m.G1
	if ny == 2 {
		goto eo
	}
	hi = bV
ep:
	nF = m.G1
	if nF == 0 {
		goto eq
	}
	eh = hh
er:
	nH = m.G1
	hj = 0
	if base.B2i32(nH == hj)|base.B2i32(hi == hj) != 0 {
		goto es
	}
	hl = bW
et:
	nK = m.G1
	if nK == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	nU = m.G1
	if nU == 1 {
		d = r
		e = a6
		f = N
		g = aH
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 0
		goto a
	}
	bX = hm
	goto ek
em:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 12
	nu = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(nu)))
	nv = *(*int32)(unsafe.Add(a, uint32(ef)))
	nw = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	bW = nv
	eg = nw
	hh = nx
	goto en
ev:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = hk
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bW
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = eh
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 12
	hm = 0
	goto J
eo:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 4
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	hi = nE
	goto ep
eq:
	nG = *(*int32)(unsafe.Add(a, _consts[15]))
	eh = nG
	goto er
es:
	hk = 0
	m.StepsLeft = b - 1
	nI = Fn5826(m, eh, bW, eg, hk)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto ev
	}
	hl = nI
	goto et
eu:
	hm = hl
	goto J
el:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bX
	a9 = bX
	ba = aH
	bb = Z
	bc = aa
	goto o
at:
	bY = hn
	goto au
av:
	ej = 0
	nY = m.G1
	if nY == 2 {
		goto ew
	}
	bZ = bY
	hp = ej
ex:
	n5 = m.G1
	if n5 == 2 {
		goto ey
	}
	hq = ej
ez:
	oc = m.G1
	if oc == 0 {
		goto eA
	}
	aw = hp
	hs = ej
eB:
	od = m.G1
	if od == 0 {
		goto eC
	}
eD:
	of = m.G1
	ht = 0
	if base.B2i32(of == ht)|base.B2i32(hq == ht) != 0 {
		goto eE
	}
	ek = aw
eF:
	oi = m.G1
	if oi == 0 {
		goto eG
	}
eH:
	hu = ek
eI:
	oj = m.G1
	if oj == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	hx = 1
	ot = m.G1
	if ot == hx {
		d = r
		e = bY
		f = N
		g = aH
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = hx
		goto a
	}
	a7 = hw
	goto aw
ew:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 8
	n2 = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, uint32(ho)))
	n4 = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	bZ = n3
	hp = n4
	goto ex
eK:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = 0
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	op = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bZ
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = aw
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 8
	hw = 0
	goto K
ey:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 4
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	hq = ob
	goto ez
eA:
	hr = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aw = hr
	hs = base.B2i32(hr == 0)
	goto eB
eC:
	if hs != 0 {
		goto L
	}
	if aw&3 != 0 {
		goto L
	}
	oe = *(*int32)(unsafe.Add(a, uint32(aw)))
	if oe&31 == 5 {
		hu = aw
		goto eI
	}
L:
	goto eD
eE:
	m.StepsLeft = b - 1
	og = Fn4368(m, aw, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		goto eK
	}
	ek = og
	goto eF
eG:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ek
	goto eH
eJ:
	hw = hu
	goto K
ax:
	m.StepsLeft = b - 1
	Fn5838(m, a7)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		d = r
		e = a7
		f = N
		g = aH
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 2
		goto a
	}
	goto ay
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	ox = base.B2i32(0 <= b0)
	if 0 <= b0 {
		a9 = b0
		ba = ox
		bb = Z
		bc = aa
		goto o
	}
	oy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = b0
	an = oy
	goto aA
aB:
	b2 = 0
	oA = m.G1
	if oA == 2 {
		goto eL
	}
	O = an
	hy = b2
	hz = b2
eM:
	oI = m.G1
	if oI == 2 {
		goto eN
	}
	hA = b2
eO:
	oP = m.G1
	if oP == 0 {
		goto eP
	}
	b3 = hy
	em = hz
	hC = b2
eQ:
	oQ = m.G1
	if oQ == 0 {
		goto eR
	}
	en = b3
	b4 = em
eS:
	oR = m.G1
	if b4 != 0 {
		goto eT
	}
	hF = 1
eU:
	eo = 0
	oS = m.G1
	if base.B2i32(oS == eo)|base.B2i32(hA == eo) != 0 {
		goto eV
	}
	hG = eo
eW:
	if hG != 0 {
		goto eX
	}
	ep = en
eY:
	oV = m.G1
	if oV == 0 {
		goto eZ
	}
	hH = ep
	hI = b4
e0:
	aI = hH
	eq = hI
e1:
	oZ = m.G1
	if oZ == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	pd = m.G1
	if pd == 1 {
		d = r
		e = b1
		f = N
		g = an
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 3
		goto a
	}
	b5 = a8
	goto aC
eL:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 12
	oE = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(oE)))
	oF = *(*int32)(unsafe.Add(a, uint32(el)))
	oG = *(*int32)(unsafe.Add(a, uint32(el)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(el)+8))
	O = oF
	hy = oG
	hz = oH
	goto eM
e3:
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = 0
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 4
	o9 = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(es))) = O
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(es)+8)) = b4
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 12
	a8 = 0
	goto b
eN:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 4
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	hA = oO
	goto eO
eP:
	hB = *(*int32)(unsafe.Add(a, uint32(O)))
	b3 = hB
	em = -17
	hC = base.B2i32(uint32(hB&532676608) < 12582912)
	goto eQ
eR:
	if hC != 0 {
		aI = b3
		eq = em
		goto e1
	}
	hD = 127
	hE = int32(uint32(b3)>>22) & hD
	en = hE
	b4 = base.B2i32(hE != hD)
	goto eS
eT:
	hF = oR
	goto eU
eV:
	hG = hF
	goto eW
eX:
	m.StepsLeft = b - 1
	oT = Fn1843(m, O)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		goto e3
	}
	ep = oT
	goto eY
eZ:
	m.StepsLeft = b - 1
	oW = Fn1850(m, ep)
	a = m.M
	b = m.StepsLeft
	oX = *(*int32)(unsafe.Add(a, uint32(oW+12)))
	oY = *(*int32)(unsafe.Add(a, uint32(O)))
	hH = oY
	hI = -16 - oX
	goto e0
e2:
	if aI&8192 == 0 {
		goto e4
	}
	if aI&1073745920 != 0 {
		goto e5
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(O+20)))
	a8 = o3
	goto b
e4:
	if O == 0 {
		goto h
	}
	if O&3 != 0 {
		goto h
	}
	if aI&31 != 26 {
		goto h
	}
	if aI&118810 == 53274 {
		goto h
	}
	if aI&131072 != 0 {
		goto e6
	}
	hJ = 1610612736
e7:
	er = hJ
e8:
	hK = 66584576
	if er&hK != hK {
		goto e9
	}
	m.StepsLeft = b - 1
	o1 = Fn2734(m, O)
	a = m.M
	b = m.StepsLeft
	a8 = o1 + eq
	goto b
h:
	o0 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	er = o0
	goto e8
e6:
	hJ = 1879048193
	goto e7
e9:
	a8 = eq + (int32(uint32(er)>>17)&508 + 12)
	goto b
e5:
	o2 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	a8 = o2
	goto b
aD:
	b6 = 0 - b1
	b7 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	hL = base.B2i32(uint32(b6) <= uint32(b5-b7))
	if uint32(b6) <= uint32(b5-b7) {
		a9 = b6
		ba = an
		bb = hL
		bc = b7
		goto o
	}
	b8 = b6
	et = hL
	eu = b7
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5883(m, an, b8)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		d = r
		e = b8
		f = N
		g = an
		h = af
		i = et
		j = eu
		k = ab
		l = ac
		n = ad
		o = ae
		p = 4
		goto a
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3320(m, r, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		d = r
		e = a9
		f = N
		g = ba
		h = af
		i = bb
		j = bc
		k = ab
		l = ac
		n = ad
		o = ae
		p = 5
		goto a
	}
	goto aI
aJ:
	hM = r + 96
	F = r + 92
	A = r + 100
	y = r + 88
	B = r + 68
	goto aK
aM:
	hP = *(*int32)(unsafe.Add(a, uint32(J)))
	cb = hP
	bd = base.B2i32(hP == 0)
	goto aN
aO:
	if bd != 0 {
		cn = cb
		C = b9
		co = bd
		G = ca
		goto F
	}
	cc = base.B2i32(b9 == 0)
	goto aP
aQ:
	if cc != 0 {
		P = cb
		goto aW
	}
	pn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cd = pn
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5835(m, cd, 0)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		d = r
		e = cd
		f = ao
		g = J
		h = cc
		i = F
		j = bd
		k = A
		l = ca
		n = y
		o = B
		p = 6
		goto a
	}
	goto aT
aU:
	pr = *(*int32)(unsafe.Add(a, uint32(J)))
	hQ = pr
	goto aV
aX:
	hR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(y)))
	pu = *(*int32)(unsafe.Add(a, uint32(F)))
	ce = hR
	ax = pt + pu
	aJ = base.B2i32(hR != 2)
	goto aY
aZ:
	hS = pv
	goto a0
a1:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(c == 7) != 0 {
		goto fa
	}
	ci = ce
fb:
	p4 = m.G1
	if p4 == 0 {
		goto fc
	}
	cj = ci
	goto a2
fa:
	ev = 0
	px = m.G1
	if px == 2 {
		goto fd
	}
	cg = ax
	ew = P
	hT = ev
	hU = ev
fe:
	pG = m.G1
	if pG == 2 {
		goto ff
	}
	hV = ev
fg:
	pN = m.G1
	if pN == 0 {
		goto fh
	}
	ex = hT
	ey = hU
fi:
	pQ = m.G1
	hW = 0
	if base.B2i32(pQ == hW)|base.B2i32(hV == hW) != 0 {
		goto fj
	}
	hX = cg
fk:
	pT = m.G1
	if pT == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	p3 = m.G1
	if p3 == 1 {
		d = r
		e = P
		f = ao
		g = J
		h = ce
		i = F
		j = ax
		k = A
		l = aJ
		n = y
		o = B
		p = 7
		goto a
	}
	ci = hY
	goto fb
fd:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 16
	pB = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = *(*int32)(unsafe.Add(a, uint32(cf)))
	pD = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = pC
	ew = pD
	hT = pF
	hU = pE
	goto fe
fm:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = ey
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = ex
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 16
	hY = 0
	goto M
ff:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	hV = pM
	goto fg
fh:
	pO = *(*int32)(unsafe.Add(a, _consts[40]))
	pP = *(*int32)(unsafe.Add(a, _consts[15]))
	ex = pP
	ey = pO
	goto fi
fj:
	m.StepsLeft = b - 1
	pR = Fn5801(m, ex, cg, ew, ey)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		goto fm
	}
	hX = pR
	goto fk
fl:
	hY = hX
	goto M
fc:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ci
	ck = ci
	h0 = ax
	goto a5
a3:
	m.StepsLeft = b - 1
	p6 = Fn5839(m, cj, ax, P)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		d = r
		e = P
		f = ao
		g = J
		h = cj
		i = F
		j = ax
		k = A
		l = aJ
		n = y
		o = B
		p = 8
		goto a
	}
	hZ = p6
	goto a4
a6:
	p9 = *(*int32)(unsafe.Add(a, uint32(B)))
	cl = p9
	goto a7
a8:
	qb = m.G1
	if qb == 2 {
		goto fn
	}
	be = ck
	bf = cl
fo:
	qi = m.G1
	if qi == 2 {
		goto fp
	}
	ez = 0
fq:
	qp = m.G1
	if bf != 0 {
		goto fr
	}
	h2 = 1
fs:
	if h2 != 0 {
		goto ft
	}
	cm = be
fu:
	qu = m.G1
	if qu == 0 {
		goto fv
	}
	eB = bf
fw:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(ez == 1) != 0 {
		goto fx
	}
	h6 = cm
fy:
	qz = m.G1
	if qz == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	qJ = m.G1
	if qJ == 1 {
		d = r
		e = P
		f = ao
		g = J
		h = ck
		i = F
		j = cl
		k = A
		l = aJ
		n = y
		o = B
		p = 9
		goto a
	}
	ib = eC
	goto a9
fn:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 8
	qf = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = *(*int32)(unsafe.Add(a, uint32(h1)))
	qh = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	be = qg
	bf = qh
	goto fo
N:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = h9
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = h7
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = h8
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 8
	eC = 0
	goto r
fp:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 4
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	ez = qo
	goto fq
fr:
	h2 = qp
	goto fs
ft:
	qq = m.G1
	h3 = 0
	if base.B2i32(qq == h3)|base.B2i32(ez == h3) != 0 {
		goto fA
	}
	eA = be
fB:
	qt = m.G1
	if qt == 0 {
		goto fC
	}
	cm = eA
	goto fu
fA:
	h4 = 0
	m.StepsLeft = b - 1
	qr = Fn1872(m, be, h4)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		h7 = be
		h8 = bf
		h9 = h4
		goto N
	}
	eA = qr
	goto fB
fC:
	eC = eA
	goto r
fv:
	qv = *(*int32)(unsafe.Add(a, uint32(bf+68)))
	eB = qv & 16777215
	goto fw
fx:
	m.StepsLeft = b - 1
	qx = Fn1872(m, cm, eB)
	a = m.M
	b = m.StepsLeft
	h5 = 1
	qy = m.G1
	if qy == h5 {
		h7 = cm
		h8 = eB
		h9 = h5
		goto N
	}
	h6 = qx
	goto fy
fz:
	eC = h6
	goto r
ba:
	qL = *(*int32)(unsafe.Add(a, uint32(F)))
	aK = qL + P
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	eD = *(*int32)(unsafe.Add(a, uint32(J)))
	aL = eD - P
	*(*int32)(unsafe.Add(a, uint32(J))) = aL
	qM = base.B2i32(P == eD)
	if P == eD {
		eF = qM
		goto O
	}
	qN = *(*int32)(unsafe.Add(a, uint32(A)))
	ic = base.I32_div_s(qN, int32(2))
	qO = base.B2i32(aK <= ic)
	if aK <= ic {
		cn = qO
		C = 0
		co = aK
		G = aL
		goto F
	}
	qP = base.B2i32(aL == 0)
	if aL == 0 {
		eF = qP
		goto O
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, eE, aK+eE, aL)
	eF = eE
O:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = id
	ie = eF
	ig = id
	ih = aK
	ii = aL
	goto bb
bc:
	m.StepsLeft = b - 1
	qR = Fn3309(m, r, 0)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		d = r
		e = cn
		f = ao
		g = J
		h = C
		i = F
		j = co
		k = A
		l = G
		n = y
		o = B
		p = 10
		goto a
	}
	ag = qR
	goto bd
be:
	H = co
	goto bf
bg:
	if H != 0 {
		aM = ao
		e0 = J
		goto bz
	}
	ij = *(*int32)(unsafe.Add(a, uint32(r+96)))
	cp = base.B2i32(ij == 0)
	bg = ij
	goto bh
bi:
	if cp != 0 {
		eX = cp
		eY = bg
		goto bv
	}
	cq = base.B2i32(C == 0)
	goto bj
bk:
	if cq != 0 {
		in = cq
		cs = bg
		goto bq
	}
	qX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cr = qX
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5835(m, cr, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		d = r
		e = ag
		f = cr
		g = bg
		h = C
		i = F
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 11
		goto a
	}
	goto bn
bo:
	ik = r + 96
	q1 = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = ik
	im = q1
	goto bp
br:
	ct = in
	goto bs
bt:
	eG = 0
	q4 = m.G1
	if q4 == 2 {
		goto fD
	}
	io = eG
	ap = ct
	ip = eG
	ah = r
	ay = cs
fE:
	re = m.G1
	if re == 2 {
		goto fF
	}
	cu = eG
fG:
	rl = m.G1
	if rl != 0 {
		goto fH
	}
	eH = ap
fI:
	rm = base.B2i32(eH == 0)
	rn = m.G1
	ro = m.G1
	if ro != 0 {
		goto fJ
	}
	if eH == 0 {
		goto P
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ah+92)))
	rq = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	iq = *(*int32)(unsafe.Add(a, uint32(ap)))
	cv = rp + rq
	cw = iq
	ir = base.B2i32(iq != 2)
fK:
	if ir != 0 {
		goto fL
	}
	is = 1
fM:
	if is != 0 {
		goto fN
	}
	cB = cw
fO:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(cu == 1) != 0 {
		goto fP
	}
	iB = ap
fQ:
	iC = iB
	eM = cB
fR:
	r3 = m.G1
	if r3 == 0 {
		goto fS
	}
	eN = iC
fT:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(cu == 2) != 0 {
		goto fU
	}
P:
	sF = m.G1
	if sF == 0 {
		goto fV
	}
Q:
	sS = m.G1
	if sS == 1 {
		d = r
		e = ag
		f = ct
		g = cs
		h = C
		i = F
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 12
		goto a
	}
	goto bu
fD:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 20
	q8 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	ra = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	rd = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	io = rd
	ap = rb
	ip = rc
	ah = q9
	ay = ra
	goto fE
s:
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = eW
	sL = m.G2
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN + 4
	sO = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ah
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = eV
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = cv
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 20
	goto Q
fF:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 4
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	cu = rk
	goto fG
fH:
	eH = 1
	goto fI
fJ:
	cv = io
	cw = ip
	ir = rm
	goto fK
fL:
	is = rn
	goto fM
fN:
	rr = m.G1
	it = 0
	if base.B2i32(rr == it)|base.B2i32(cu == it) != 0 {
		goto fW
	}
	cA = cw
fX:
	rZ = m.G1
	if rZ == 0 {
		goto fY
	}
	cB = cA
	goto fO
fW:
	eI = 0
	rs = m.G1
	if rs == 2 {
		goto fZ
	}
	cy = cv
	eJ = ay
	iu = eI
	iv = eI
f0:
	rB = m.G1
	if rB == 2 {
		goto f1
	}
	iw = eI
f2:
	rI = m.G1
	if rI == 0 {
		goto f3
	}
	eK = iu
	eL = iv
f4:
	rL = m.G1
	ix = 0
	if base.B2i32(rL == ix)|base.B2i32(iw == ix) != 0 {
		goto f5
	}
	iy = cy
f6:
	rO = m.G1
	if rO == 0 {
		goto f7
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	rY = m.G1
	if rY == 1 {
		eU = ap
		eV = cw
		eW = 0
		goto s
	}
	cA = iz
	goto fX
fZ:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 16
	rw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(cx)))
	ry = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	rA = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = rx
	eJ = ry
	iu = rA
	iv = rz
	goto f0
f8:
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = 0
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 4
	rU = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = eK
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 16
	iz = 0
	goto R
f1:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	iw = rH
	goto f2
f3:
	rJ = *(*int32)(unsafe.Add(a, _consts[40]))
	rK = *(*int32)(unsafe.Add(a, _consts[15]))
	eK = rK
	eL = rJ
	goto f4
f5:
	m.StepsLeft = b - 1
	rM = Fn5801(m, eK, cy, eJ, eL)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		goto f8
	}
	iy = rM
	goto f6
f7:
	iz = iy
	goto R
fY:
	*(*int32)(unsafe.Add(a, uint32(ap))) = cA
	iC = ap
	eM = cA
	goto fR
fP:
	m.StepsLeft = b - 1
	r1 = Fn5839(m, cB, cv, ay)
	a = m.M
	b = m.StepsLeft
	iA = 1
	r2 = m.G1
	if r2 == iA {
		eU = ap
		eV = cB
		eW = iA
		goto s
	}
	iB = r1
	goto fQ
fS:
	r4 = *(*int32)(unsafe.Add(a, uint32(ah+68)))
	eN = r4
	goto fT
fU:
	r6 = m.G1
	if r6 == 2 {
		goto f9
	}
	bi = eM
	bj = eN
ga:
	sd = m.G1
	if sd == 2 {
		goto gb
	}
	eO = 0
gc:
	sk = m.G1
	if bj != 0 {
		goto gd
	}
	iE = 1
ge:
	if iE != 0 {
		goto gf
	}
	eP = bi
gg:
	sp = m.G1
	if sp == 0 {
		goto gh
	}
	eQ = bj
gi:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(eO == 1) != 0 {
		goto gj
	}
gk:
	su = m.G1
	if su == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	sE = m.G1
	if sE == 1 {
		eU = eN
		eV = eM
		eW = 2
		goto s
	}
	goto P
f9:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 8
	sa = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(sa)))
	sb = *(*int32)(unsafe.Add(a, uint32(iD)))
	sc = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	bi = sb
	bj = sc
	goto ga
S:
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = iL
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 4
	sA = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iJ
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = iK
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 8
	goto t
gb:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 4
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	eO = sj
	goto gc
gd:
	iE = sk
	goto ge
gf:
	sl = m.G1
	iF = 0
	if base.B2i32(sl == iF)|base.B2i32(eO == iF) != 0 {
		goto gl
	}
	iH = bi
gm:
	so = m.G1
	if so == 0 {
		goto t
	}
	eP = iH
	goto gg
gl:
	iG = 0
	m.StepsLeft = b - 1
	sm = Fn1872(m, bi, iG)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		iJ = bi
		iK = bj
		iL = iG
		goto S
	}
	iH = sm
	goto gm
gh:
	sq = *(*int32)(unsafe.Add(a, uint32(bj+68)))
	eQ = sq & 16777215
	goto gi
gj:
	m.StepsLeft = b - 1
	ss = Fn1872(m, eP, eQ)
	a = m.M
	b = m.StepsLeft
	iI = 1
	st = m.G1
	if st == iI {
		iJ = eP
		iK = eQ
		iL = iI
		goto S
	}
	goto gk
fV:
	eR = ah + 92
	sG = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = sG + ay
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	iN = ah + 96
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	eT = iO - ay
	*(*int32)(unsafe.Add(a, uint32(iN))) = eT
	if iO == ay {
		goto T
	}
	sH = *(*int32)(unsafe.Add(a, uint32(ah+100)))
	sI = base.I32_div_s(sH, int32(2))
	if eS <= sI {
		goto gn
	}
	if eT == 0 {
		goto T
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	base.MemoryCopy(m, iP, eS+iP, eT)
T:
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
gn:
	goto Q
bw:
	sU = m.G1
	if sU == 2 {
		goto gp
	}
	eZ = ag
gq:
	s1 = m.G1
	s2 = m.G1
	if s2 == 2 {
		goto gr
	}
	iQ = 0
gs:
	if base.B2i32(s1 == 0)|base.B2i32(iQ == 0) != 0 {
		goto gt
	}
gu:
	ta = m.G1
	if ta == 0 {
		goto gv
	}
gw:
	tl = m.G1
	if tl == 1 {
		d = r
		e = ag
		f = eX
		g = eY
		h = C
		i = F
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 13
		goto a
	}
	goto bx
gp:
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX - 4
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	eZ = s0
	goto gq
gx:
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = 0
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	iR = 4
	*(*int32)(unsafe.Add(a, uint32(td))) = tf + iR
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(th))) = eZ
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + iR
	goto gw
gr:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 4
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	iQ = s8
	goto gs
gt:
	m.StepsLeft = b - 1
	Fn2410(m, eZ, 6, 10)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == 1 {
		goto gx
	}
	goto gu
gv:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	iS = base.B2i32(ag != 2)
	if ag != 2 {
		hN = iS
		ao = aM
		J = e0
		b9 = C
		hO = H
		ca = G
		goto aL
	}
	iT = iS
	goto bB
bC:
	iU = r + 84
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cC = iU
	cD = iV
	cE = base.B2i32(iV == 0)
	goto bD
bE:
	iW = tp
	goto bF
bG:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(c == 14) != 0 {
		goto gy
	}
gz:
	ub = m.G1
	if ub == 0 {
		goto gA
	}
gB:
	goto bH
gy:
	aN = 0
	tr = m.G1
	if tr == 2 {
		goto gC
	}
	X = cD
	iX = aN
	e1 = aN
	iY = aN
	iZ = aN
	i0 = aN
gD:
	tC = m.G1
	if tC == 2 {
		goto gE
	}
	i1 = aN
gF:
	tJ = m.G1
	if tJ == 0 {
		goto gG
	}
	e2 = iX
	i4 = e1
	e3 = i0
gH:
	tO = m.G1
	if tO == 0 {
		goto gI
	}
	i5 = e2
	i6 = i4
	cF = iZ
gJ:
	bl = i5
	e4 = i6
	i7 = iY
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tP = m.G1
	if tP == 0 {
		goto gL
	}
	e5 = i7
gM:
	tS = m.G1
	i8 = 0
	if base.B2i32(tS == i8)|base.B2i32(i1 == i8) != 0 {
		goto gN
	}
gO:
	tU = m.G1
	if tU == 0 {
		goto gP
	}
U:
	tY = m.G1
	if tY == 0 {
		goto gQ
	}
V:
	ua = m.G1
	if ua == 1 {
		d = r
		e = cC
		f = aM
		g = cD
		h = C
		i = cE
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 14
		goto a
	}
	goto gz
gC:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 24
	tv = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(tv)))
	tw = *(*int32)(unsafe.Add(a, uint32(aO)))
	tx = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	tz = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	tA = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	tB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	X = tw
	iX = tB
	e1 = tx
	iY = ty
	iZ = tz
	i0 = tA
	goto gD
gR:
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = 0
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 4
	t6 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = X
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = e5
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = e3
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + 24
	goto V
gE:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 4
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	i1 = tI
	goto gF
gG:
	tK = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if tK != 0 {
		goto gS
	}
	i2 = e1
gT:
	i3 = X + 60
	tN = *(*int32)(unsafe.Add(a, uint32(i3)))
	e2 = base.B2i32(tN <= 0)
	i4 = i2
	e3 = i3
	goto gH
gS:
	tL = *(*int32)(unsafe.Add(a, uint32(X+16)))
	tM = *(*int32)(unsafe.Add(a, uint32(X+24)))
	m.StepsLeft = b - 1
	Fn2888(m, tL)
	a = m.M
	b = m.StepsLeft
	i2 = tM
	goto gT
gI:
	if e2 != 0 {
		goto U
	}
	i5 = 16
	i6 = 0
	cF = X + 48
	goto gJ
gL:
	tQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ+bl-16)))
	e5 = tR
	goto gM
gN:
	m.StepsLeft = b - 1
	Fn6615(m, e5)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		goto gR
	}
	goto gO
gP:
	tV = *(*int32)(unsafe.Add(a, uint32(cF)))
	tW = *(*int32)(unsafe.Add(a, uint32(tV+bl-12)))
	m.StepsLeft = b - 1
	Fn2888(m, tW)
	a = m.M
	b = m.StepsLeft
	e6 = e4 + 1
	i9 = *(*int32)(unsafe.Add(a, uint32(e3)))
	tX = base.B2i32(e6 < i9)
	if e6 < i9 {
		bl = bl + 24
		e4 = e6
		i7 = tX
		goto gK
	}
	goto U
gQ:
	tZ = *(*int32)(unsafe.Add(a, uint32(X+32)))
	m.StepsLeft = b - 1
	Fn2888(m, tZ)
	a = m.M
	b = m.StepsLeft
	t0 = *(*int32)(unsafe.Add(a, uint32(X+48)))
	m.StepsLeft = b - 1
	Fn2888(m, t0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, X)
	a = m.M
	b = m.StepsLeft
	goto V
gA:
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	goto gB
bI:
	ja = r + 88
	e7 = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = 0
	jc = base.B2i32(e7 == jb)
	if jc == jb {
		goto gU
	}
	jd = jc
gV:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(r+100))) = je
	*(*int64)(unsafe.Add(a, uint32(r+92))) = 0
	cG = base.B2i32(C == je)
	bm = e7
	az = jd
	goto bJ
gU:
	ud = *(*int32)(unsafe.Add(a, uint32(r+100)))
	m.StepsLeft = b - 1
	Fn2888(m, e7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jd = ud
	goto gV
bK:
	if cG != 0 {
		jf = cG
		goto bO
	}
	uf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cH = uf
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5835(m, cH, 0)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		d = r
		e = cH
		f = aM
		g = bm
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 15
		goto a
	}
	goto bN
bP:
	uj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ai = uj
	bn = base.B2i32(aM != 2)
	goto bQ
bR:
	jg = uk
	goto bS
bT:
	cI = 0
	um = m.G1
	if um == 2 {
		goto gW
	}
	Q = ai
	jh = cI
	ji = cI
gX:
	uu = m.G1
	if uu == 2 {
		goto gY
	}
	jj = cI
gZ:
	uB = m.G1
	if uB == 0 {
		goto g0
	}
	cJ = jh
	e9 = ji
	jl = cI
g1:
	uC = m.G1
	if uC == 0 {
		goto g2
	}
	fa = cJ
	cK = e9
g3:
	uD = m.G1
	if cK != 0 {
		goto g4
	}
	jo = 1
g5:
	fb = 0
	uE = m.G1
	if base.B2i32(uE == fb)|base.B2i32(jj == fb) != 0 {
		goto g6
	}
	jp = fb
g7:
	if jp != 0 {
		goto g8
	}
	fc = fa
g9:
	uH = m.G1
	if uH == 0 {
		goto ha
	}
	jq = fc
	jr = cK
hb:
	aQ = jq
	fd = jr
hc:
	uL = m.G1
	if uL == 0 {
		goto hd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	uZ = m.G1
	if uZ == 1 {
		d = r
		e = ai
		f = bn
		g = bm
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 16
		goto a
	}
	cL = bo
	goto bU
gW:
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up - 12
	uq = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(uq)))
	ur = *(*int32)(unsafe.Add(a, uint32(e8)))
	us = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	ut = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	Q = ur
	jh = us
	ji = ut
	goto gX
he:
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = 0
	uS = m.G2
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uU + 4
	uV = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = Q
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(ff)+8)) = cK
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY + 12
	bo = 0
	goto c
gY:
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux - 4
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	jj = uA
	goto gZ
g0:
	jk = *(*int32)(unsafe.Add(a, uint32(Q)))
	cJ = jk
	e9 = -17
	jl = base.B2i32(uint32(jk&532676608) < 12582912)
	goto g1
g2:
	if jl != 0 {
		aQ = cJ
		fd = e9
		goto hc
	}
	jm = 127
	jn = int32(uint32(cJ)>>22) & jm
	fa = jn
	cK = base.B2i32(jn != jm)
	goto g3
g4:
	jo = uD
	goto g5
g6:
	jp = jo
	goto g7
g8:
	m.StepsLeft = b - 1
	uF = Fn1843(m, Q)
	a = m.M
	b = m.StepsLeft
	uG = m.G1
	if uG == 1 {
		goto he
	}
	fc = uF
	goto g9
ha:
	m.StepsLeft = b - 1
	uI = Fn1850(m, fc)
	a = m.M
	b = m.StepsLeft
	uJ = *(*int32)(unsafe.Add(a, uint32(uI+12)))
	uK = *(*int32)(unsafe.Add(a, uint32(Q)))
	jq = uK
	jr = -16 - uJ
	goto hb
hd:
	if aQ&8192 == 0 {
		goto hf
	}
	if aQ&1073745920 != 0 {
		goto hg
	}
	uP = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	bo = uP
	goto c
hf:
	if Q == 0 {
		goto i
	}
	if Q&3 != 0 {
		goto i
	}
	if aQ&31 != 26 {
		goto i
	}
	if aQ&118810 == 53274 {
		goto i
	}
	if aQ&131072 != 0 {
		goto hh
	}
	js = 1610612736
hi:
	fe = js
hj:
	jt = 66584576
	if fe&jt != jt {
		goto hk
	}
	m.StepsLeft = b - 1
	uN = Fn2734(m, Q)
	a = m.M
	b = m.StepsLeft
	bo = uN + fd
	goto c
i:
	uM = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	fe = uM
	goto hj
hh:
	js = 1879048193
	goto hi
hk:
	bo = fd + (int32(uint32(fe)>>17)&508 + 12)
	goto c
hg:
	uO = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bo = uO
	goto c
bV:
	cM = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	ju = base.B2i32(uint32(cL-cM) < 4097)
	if uint32(cL-cM) < 4097 {
		aA = ai
		bp = ju
		fh = cM
		goto G
	}
	fg = ju
	cN = cM
	goto bW
bX:
	m.StepsLeft = b - 1
	u2 = Fn5802(m, ai, cN)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		d = r
		e = ai
		f = fg
		g = cN
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 17
		goto a
	}
	jv = u2
	goto bY
bZ:
	u5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jw = u5
	goto b0
b1:
	jx = r + 68
	u7 = *(*int32)(unsafe.Add(a, uint32(jx)))
	cO = jx
	bq = u7
	goto b2
b3:
	jy = u8
	goto b4
b5:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(c == 18) != 0 {
		goto hl
	}
	jI = bq
hm:
	cS = jI
	goto b6
hl:
	fi = 0
	va = m.G1
	if va == 2 {
		goto hn
	}
	jA = fi
	jB = fi
ho:
	vh = m.G1
	if vh == 2 {
		goto hp
	}
	jC = fi
hq:
	vo = m.G1
	if vo == 0 {
		goto hr
	}
	cP = jB
hs:
	vq = m.G1
	if vq == 0 {
		goto ht
	}
	fl = jA
	cQ = cP
hu:
	vt = m.G1
	jE = 0
	if base.B2i32(vt == jE)|base.B2i32(jC == jE) != 0 {
		goto hv
	}
	fm = fl
hw:
	vw = m.G1
	if vw == 0 {
		goto hx
	}
	jG = cQ
hy:
	cR = jG
u:
	vz = m.G1
	if vz == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	vJ = m.G1
	if vJ == 1 {
		d = cO
		e = aA
		f = bp
		g = bq
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 18
		goto a
	}
	jI = fn
	goto hm
hn:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 8
	ve = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(ve)))
	vf = *(*int32)(unsafe.Add(a, uint32(jz)))
	vg = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	jA = vg
	jB = vf
	goto ho
hA:
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = 0
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE + 4
	vF = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = cQ
	*(*int32)(unsafe.Add(a, uint32(jH)+4)) = fl
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI + 8
	fn = 0
	goto v
hp:
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk - 4
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	jC = vn
	goto hq
hr:
	vp = *(*int32)(unsafe.Add(a, _consts[41]))
	cP = vp
	goto hs
ht:
	if cP != 0 {
		cR = cP
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, _consts[42]))
	if !(0 <= fj) {
		fl = fj
		cQ = 0
		goto hu
	}
	jD = fj & 16777215
	vr = *(*int32)(unsafe.Add(a, _consts[43]))
	if jD < vr {
		goto hB
	}
	fk = 0
hC:
	*(*int32)(unsafe.Add(a, _consts[41])) = fk
	fn = fk
	goto v
hB:
	vs = *(*int32)(unsafe.Add(a, uint32(jD<<4)+uint32(_consts[44])))
	fk = vs
	goto hC
hv:
	m.StepsLeft = b - 1
	vu = Fn1889(m)
	a = m.M
	b = m.StepsLeft
	vv = m.G1
	if vv == 1 {
		goto hA
	}
	fm = vu
	goto hw
hx:
	if fm < 0 {
		cR = cQ
		goto u
	}
	jF = fm & 16777215
	vx = *(*int32)(unsafe.Add(a, _consts[43]))
	if vx <= jF {
		cR = 0
		goto u
	}
	vy = *(*int32)(unsafe.Add(a, uint32(jF<<4)+uint32(_consts[44])))
	jG = vy
	goto hy
hz:
	fn = cR
	goto v
b7:
	vL = m.G1
	if vL == 2 {
		goto hD
	}
	br = aA
	bs = cS
hE:
	vS = m.G1
	if vS == 2 {
		goto hF
	}
	fo = 0
hG:
	vZ = m.G1
	if bs != 0 {
		goto hH
	}
	jK = 1
hI:
	if jK != 0 {
		goto hJ
	}
	cT = br
hK:
	v4 = m.G1
	if v4 == 0 {
		goto hL
	}
	fq = bs
hM:
	v6 = m.G1
	if base.B2i32(v6 == 0)|base.B2i32(fo == 1) != 0 {
		goto hN
	}
	jO = cT
hO:
	v9 = m.G1
	if v9 == 0 {
		goto hP
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	wj = m.G1
	if wj == 1 {
		d = cO
		e = aA
		f = bp
		g = cS
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 19
		goto a
	}
	jT = fr
	goto b8
hD:
	vM = m.G2
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = vO - 8
	vP = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vQ = *(*int32)(unsafe.Add(a, uint32(jJ)))
	vR = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	br = vQ
	bs = vR
	goto hE
W:
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = jR
	wc = m.G2
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = we + 4
	wf = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jP
	*(*int32)(unsafe.Add(a, uint32(jS)+4)) = jQ
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi + 8
	fr = 0
	goto w
hF:
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV - 4
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	fo = vY
	goto hG
hH:
	jK = vZ
	goto hI
hJ:
	v0 = m.G1
	jL = 0
	if base.B2i32(v0 == jL)|base.B2i32(fo == jL) != 0 {
		goto hQ
	}
	fp = br
hR:
	v3 = m.G1
	if v3 == 0 {
		goto hS
	}
	cT = fp
	goto hK
hQ:
	jM = 0
	m.StepsLeft = b - 1
	v1 = Fn1872(m, br, jM)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == 1 {
		jP = br
		jQ = bs
		jR = jM
		goto W
	}
	fp = v1
	goto hR
hS:
	fr = fp
	goto w
hL:
	v5 = *(*int32)(unsafe.Add(a, uint32(bs+68)))
	fq = v5 & 16777215
	goto hM
hN:
	m.StepsLeft = b - 1
	v7 = Fn1872(m, cT, fq)
	a = m.M
	b = m.StepsLeft
	jN = 1
	v8 = m.G1
	if v8 == jN {
		jP = cT
		jQ = fq
		jR = jN
		goto W
	}
	jO = v7
	goto hO
hP:
	fr = jO
	goto w
cb:
	jW = s + 68
	wm = *(*int32)(unsafe.Add(a, uint32(jW)))
	ft = jW
	bu = wm
	goto cc
cd:
	jX = wn
	goto ce
cf:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(c == 20) != 0 {
		goto hT
	}
	j7 = bu
hU:
	u = j7
	goto cg
hT:
	fu = 0
	wp = m.G1
	if wp == 2 {
		goto hV
	}
	jZ = fu
	j0 = fu
hW:
	ww = m.G1
	if ww == 2 {
		goto hX
	}
	j1 = fu
hY:
	wD = m.G1
	if wD == 0 {
		goto hZ
	}
	cU = j0
h0:
	wF = m.G1
	if wF == 0 {
		goto h1
	}
	fx = jZ
	cV = cU
h2:
	wI = m.G1
	j3 = 0
	if base.B2i32(wI == j3)|base.B2i32(j1 == j3) != 0 {
		goto h3
	}
	fy = fx
h4:
	wL = m.G1
	if wL == 0 {
		goto h5
	}
	j5 = cV
h6:
	cW = j5
x:
	wO = m.G1
	if wO == 0 {
		goto h7
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	wY = m.G1
	if wY == 1 {
		d = s
		e = bt
		f = v
		g = ft
		h = aj
		i = fs
		j = ak
		k = aq
		l = ar
		n = bu
		o = as
		p = 20
		goto a
	}
	j7 = fz
	goto hU
hV:
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws - 8
	wt = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(wt)))
	wu = *(*int32)(unsafe.Add(a, uint32(jY)))
	wv = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	jZ = wv
	j0 = wu
	goto hW
h8:
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = 0
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT + 4
	wU = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = cV
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = fx
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX + 8
	fz = 0
	goto y
hX:
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz - 4
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	j1 = wC
	goto hY
hZ:
	wE = *(*int32)(unsafe.Add(a, _consts[41]))
	cU = wE
	goto h0
h1:
	if cU != 0 {
		cW = cU
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, _consts[42]))
	if !(0 <= fv) {
		fx = fv
		cV = 0
		goto h2
	}
	j2 = fv & 16777215
	wG = *(*int32)(unsafe.Add(a, _consts[43]))
	if j2 < wG {
		goto h9
	}
	fw = 0
ia:
	*(*int32)(unsafe.Add(a, _consts[41])) = fw
	fz = fw
	goto y
h9:
	wH = *(*int32)(unsafe.Add(a, uint32(j2<<4)+uint32(_consts[44])))
	fw = wH
	goto ia
h3:
	m.StepsLeft = b - 1
	wJ = Fn1889(m)
	a = m.M
	b = m.StepsLeft
	wK = m.G1
	if wK == 1 {
		goto h8
	}
	fy = wJ
	goto h4
h5:
	if fy < 0 {
		cW = cV
		goto x
	}
	j4 = fy & 16777215
	wM = *(*int32)(unsafe.Add(a, _consts[43]))
	if wM <= j4 {
		cW = 0
		goto x
	}
	wN = *(*int32)(unsafe.Add(a, uint32(j4<<4)+uint32(_consts[44])))
	j5 = wN
	goto h6
h7:
	fz = cW
	goto y
ch:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	j8 = bt + 1
	if bt != 0 {
		goto ib
	}
	j9 = 1024
ic:
	bv = base.B2i32(v != 2)
	aR = j8
	R = j9
	goto ci
ib:
	j9 = j8
	goto ic
cj:
	ka = w0
	goto ck
cl:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(c == 21) != 0 {
		goto id
	}
	c1 = bv
ie:
	xz = m.G1
	if xz == 0 {
		goto ig
	}
	kh = c1
	goto cm
id:
	cX = 0
	w2 = m.G1
	if w2 == 2 {
		goto ih
	}
	cZ = cX
	fA = R
	kb = cX
	kc = cX
ii:
	xb = m.G1
	if xb == 2 {
		goto ij
	}
	kd = cX
ik:
	xi = m.G1
	if xi == 0 {
		goto il
	}
	fB = kb
	fC = kc
im:
	xl = m.G1
	ke = 0
	if base.B2i32(xl == ke)|base.B2i32(kd == ke) != 0 {
		goto in
	}
	kf = cZ
io:
	xo = m.G1
	if xo == 0 {
		goto ip
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	xy = m.G1
	if xy == 1 {
		d = s
		e = bv
		f = v
		g = aR
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 21
		goto a
	}
	c1 = kg
	goto ie
ih:
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 - 16
	w6 = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(w6)))
	w7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	w8 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	xa = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	cZ = w7
	fA = w8
	kb = xa
	kc = w9
	goto ii
iq:
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = 0
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 4
	xu = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = fA
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = fB
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 16
	kg = 0
	goto X
ij:
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe - 4
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	kd = xh
	goto ik
il:
	xj = *(*int32)(unsafe.Add(a, _consts[40]))
	xk = *(*int32)(unsafe.Add(a, _consts[15]))
	fB = xk
	fC = xj
	goto im
in:
	m.StepsLeft = b - 1
	xm = Fn5801(m, fB, cZ, fA, fC)
	a = m.M
	b = m.StepsLeft
	xn = m.G1
	if xn == 1 {
		goto iq
	}
	kf = xm
	goto io
ip:
	kg = kf
	goto X
ig:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c1
	dd = c1
	de = aR
	df = aj
	dg = ak
	goto p
cn:
	c2 = kh
	goto co
cp:
	fD = 0
	xC = m.G1
	if xC == 2 {
		goto ir
	}
	c3 = c2
	kj = fD
is:
	xJ = m.G1
	if xJ == 2 {
		goto it
	}
	kk = fD
iu:
	xQ = m.G1
	if xQ == 0 {
		goto iv
	}
	aB = kj
	km = fD
iw:
	xR = m.G1
	if xR == 0 {
		goto ix
	}
iy:
	xT = m.G1
	kn = 0
	if base.B2i32(xT == kn)|base.B2i32(kk == kn) != 0 {
		goto iz
	}
	fE = aB
iA:
	xW = m.G1
	if xW == 0 {
		goto iB
	}
iC:
	ko = fE
iD:
	xX = m.G1
	if xX == 0 {
		goto iE
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	x7 = m.G1
	if x7 == 1 {
		d = s
		e = c2
		f = v
		g = aR
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 22
		goto a
	}
	bw = kq
	goto cq
ir:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 8
	xG = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(xG)))
	xH = *(*int32)(unsafe.Add(a, uint32(ki)))
	xI = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	c3 = xH
	kj = xI
	goto is
iF:
	xY = m.G2
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = 0
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 + 4
	x3 = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = c3
	*(*int32)(unsafe.Add(a, uint32(kp)+4)) = aB
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 + 8
	kq = 0
	goto Y
it:
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM - 4
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	kk = xP
	goto iu
iv:
	kl = *(*int32)(unsafe.Add(a, uint32(c3)))
	aB = kl
	km = base.B2i32(kl == 0)
	goto iw
ix:
	if km != 0 {
		goto Z
	}
	if aB&3 != 0 {
		goto Z
	}
	xS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if xS&31 == 5 {
		ko = aB
		goto iD
	}
Z:
	goto iy
iz:
	m.StepsLeft = b - 1
	xU = Fn4368(m, aB, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	xV = m.G1
	if xV == 1 {
		goto iF
	}
	fE = xU
	goto iA
iB:
	*(*int32)(unsafe.Add(a, uint32(c3))) = fE
	goto iC
iE:
	kq = ko
	goto Y
cr:
	m.StepsLeft = b - 1
	Fn5838(m, bw)
	a = m.M
	b = m.StepsLeft
	x9 = m.G1
	if x9 == 1 {
		d = s
		e = bw
		f = v
		g = aR
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 23
		goto a
	}
	goto cs
ct:
	c4 = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	yb = base.B2i32(R <= c4)
	if R <= c4 {
		dd = c4
		de = yb
		df = aj
		dg = ak
		goto p
	}
	yc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c5 = c4
	at = yc
	goto cu
cv:
	c6 = 0
	ye = m.G1
	if ye == 2 {
		goto iG
	}
	S = at
	kr = c6
	ks = c6
iH:
	ym = m.G1
	if ym == 2 {
		goto iI
	}
	kt = c6
iJ:
	yt = m.G1
	if yt == 0 {
		goto iK
	}
	c7 = kr
	fG = ks
	kv = c6
iL:
	yu = m.G1
	if yu == 0 {
		goto iM
	}
	fH = c7
	c8 = fG
iN:
	yv = m.G1
	if c8 != 0 {
		goto iO
	}
	ky = 1
iP:
	fI = 0
	yw = m.G1
	if base.B2i32(yw == fI)|base.B2i32(kt == fI) != 0 {
		goto iQ
	}
	kz = fI
iR:
	if kz != 0 {
		goto iS
	}
	fJ = fH
iT:
	yz = m.G1
	if yz == 0 {
		goto iU
	}
	kA = fJ
	kB = c8
iV:
	aS = kA
	fK = kB
iW:
	yD = m.G1
	if yD == 0 {
		goto iX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	yR = m.G1
	if yR == 1 {
		d = s
		e = c5
		f = v
		g = at
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 24
		goto a
	}
	c9 = bx
	goto cw
iG:
	yf = m.G2
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yf))) = yh - 12
	yi = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(yi)))
	yj = *(*int32)(unsafe.Add(a, uint32(fF)))
	yk = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	yl = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	S = yj
	kr = yk
	ks = yl
	goto iH
iY:
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = 0
	yK = m.G2
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = yM + 4
	yN = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = S
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(fM)+8)) = c8
	yO = m.G2
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(yO))) = yQ + 12
	bx = 0
	goto d
iI:
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp - 4
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	kt = ys
	goto iJ
iK:
	ku = *(*int32)(unsafe.Add(a, uint32(S)))
	c7 = ku
	fG = -17
	kv = base.B2i32(uint32(ku&532676608) < 12582912)
	goto iL
iM:
	if kv != 0 {
		aS = c7
		fK = fG
		goto iW
	}
	kw = 127
	kx = int32(uint32(c7)>>22) & kw
	fH = kx
	c8 = base.B2i32(kx != kw)
	goto iN
iO:
	ky = yv
	goto iP
iQ:
	kz = ky
	goto iR
iS:
	m.StepsLeft = b - 1
	yx = Fn1843(m, S)
	a = m.M
	b = m.StepsLeft
	yy = m.G1
	if yy == 1 {
		goto iY
	}
	fJ = yx
	goto iT
iU:
	m.StepsLeft = b - 1
	yA = Fn1850(m, fJ)
	a = m.M
	b = m.StepsLeft
	yB = *(*int32)(unsafe.Add(a, uint32(yA+12)))
	yC = *(*int32)(unsafe.Add(a, uint32(S)))
	kA = yC
	kB = -16 - yB
	goto iV
iX:
	if aS&8192 == 0 {
		goto iZ
	}
	if aS&1073745920 != 0 {
		goto i0
	}
	yH = *(*int32)(unsafe.Add(a, uint32(S+20)))
	bx = yH
	goto d
iZ:
	if S == 0 {
		goto j
	}
	if S&3 != 0 {
		goto j
	}
	if aS&31 != 26 {
		goto j
	}
	if aS&118810 == 53274 {
		goto j
	}
	if aS&131072 != 0 {
		goto i1
	}
	kC = 1610612736
i2:
	fL = kC
i3:
	kD = 66584576
	if fL&kD != kD {
		goto i4
	}
	m.StepsLeft = b - 1
	yF = Fn2734(m, S)
	a = m.M
	b = m.StepsLeft
	bx = yF + fK
	goto d
j:
	yE = *(*int32)(unsafe.Add(a, uint32(S+8)))
	fL = yE
	goto i3
i1:
	kC = 1879048193
	goto i2
i4:
	bx = fK + (int32(uint32(fL)>>17)&508 + 12)
	goto d
i0:
	yG = *(*int32)(unsafe.Add(a, uint32(S+12)))
	bx = yG
	goto d
cx:
	da = R - c5
	db = *(*int32)(unsafe.Add(a, uint32(at+12)))
	kE = base.B2i32(uint32(da) <= uint32(c9-db))
	if uint32(da) <= uint32(c9-db) {
		dd = da
		de = at
		df = kE
		dg = db
		goto p
	}
	dc = da
	fN = kE
	fO = db
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn5883(m, at, dc)
	a = m.M
	b = m.StepsLeft
	yU = m.G1
	if yU == 1 {
		d = s
		e = dc
		f = v
		g = at
		h = fN
		i = R
		j = fO
		k = aq
		l = ar
		n = u
		o = as
		p = 25
		goto a
	}
	goto cA
cB:
	kF = 0
	kG = kF
	w = s + 56
	kH = kF
	x = s + 8
	goto cC
cE:
	yX = *(*int32)(unsafe.Add(a, uint32(w)))
	if yX == 0 {
		goto i5
	}
i6:
	kK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = kK
	by = base.B2i32(kK != 2)
	goto cF
i5:
	kJ = *(*int32)(unsafe.Add(a, uint32(x)))
	yY = base.B2i32(kJ < 0)
	if kJ < 0 {
		dW = D
		dX = yY
		dY = aT
		dZ = aC
		d0 = z
		goto dG
	}
	goto i6
cG:
	kL = yZ
	goto cH
cI:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(c == 26) != 0 {
		goto i7
	}
	dl = by
i8:
	zy = m.G1
	if zy == 0 {
		goto i9
	}
	kS = dl
	goto cJ
i7:
	dh = 0
	y1 = m.G1
	if y1 == 2 {
		goto ja
	}
	dj = dh
	fP = t
	kM = dh
	kN = dh
jb:
	za = m.G1
	if za == 2 {
		goto jc
	}
	kO = dh
jd:
	zh = m.G1
	if zh == 0 {
		goto je
	}
	fQ = kM
	fR = kN
jf:
	zk = m.G1
	kP = 0
	if base.B2i32(zk == kP)|base.B2i32(kO == kP) != 0 {
		goto jg
	}
	kQ = dj
jh:
	zn = m.G1
	if zn == 0 {
		goto ji
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	zx = m.G1
	if zx == 1 {
		d = s
		e = D
		f = v
		g = by
		h = aT
		i = t
		j = w
		k = aC
		l = z
		n = u
		o = x
		p = 26
		goto a
	}
	dl = kR
	goto i8
ja:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 16
	y5 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(y5)))
	y6 = *(*int32)(unsafe.Add(a, uint32(di)))
	y7 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(di)+8))
	y9 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = y6
	fP = y7
	kM = y9
	kN = y8
	goto jb
jj:
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = 0
	zq = m.G2
	zr = m.G2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(zq))) = zs + 4
	zt = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = fQ
	zu = m.G2
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zu))) = zw + 16
	kR = 0
	goto aa
jc:
	zb = m.G2
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = zd - 4
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	kO = zg
	goto jd
je:
	zi = *(*int32)(unsafe.Add(a, _consts[40]))
	zj = *(*int32)(unsafe.Add(a, _consts[15]))
	fQ = zj
	fR = zi
	goto jf
jg:
	m.StepsLeft = b - 1
	zl = Fn5801(m, fQ, dj, fP, fR)
	a = m.M
	b = m.StepsLeft
	zm = m.G1
	if zm == 1 {
		goto jj
	}
	kQ = zl
	goto jh
ji:
	kR = kQ
	goto aa
i9:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dl
	aE = dl
	dv = aT
	bC = aC
	goto q
cK:
	bz = kS
	goto cL
cM:
	fS = 0
	zB = m.G1
	if zB == 2 {
		goto jk
	}
	dm = bz
	kU = fS
jl:
	zI = m.G1
	if zI == 2 {
		goto jm
	}
	kV = fS
jn:
	zP = m.G1
	if zP == 0 {
		goto jo
	}
	aD = kU
	kX = fS
jp:
	zQ = m.G1
	if zQ == 0 {
		goto jq
	}
jr:
	zS = m.G1
	kY = 0
	if base.B2i32(zS == kY)|base.B2i32(kV == kY) != 0 {
		goto js
	}
	fT = aD
jt:
	zV = m.G1
	if zV == 0 {
		goto ju
	}
jv:
	kZ = fT
jw:
	zW = m.G1
	if zW == 0 {
		goto jx
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	z6 = m.G1
	if z6 == 1 {
		d = s
		e = D
		f = v
		g = bz
		h = aT
		i = t
		j = w
		k = aC
		l = z
		n = u
		o = x
		p = 27
		goto a
	}
	bA = k1
	goto cN
jk:
	zC = m.G2
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = zE - 8
	zF = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(zF)))
	zG = *(*int32)(unsafe.Add(a, uint32(kT)))
	zH = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	dm = zG
	kU = zH
	goto jl
jy:
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zY))) = 0
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 + 4
	z2 = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(z2)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = dm
	*(*int32)(unsafe.Add(a, uint32(k0)+4)) = aD
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 + 8
	k1 = 0
	goto ab
jm:
	zJ = m.G2
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = zL - 4
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	kV = zO
	goto jn
jo:
	kW = *(*int32)(unsafe.Add(a, uint32(dm)))
	aD = kW
	kX = base.B2i32(kW == 0)
	goto jp
jq:
	if kX != 0 {
		goto ac
	}
	if aD&3 != 0 {
		goto ac
	}
	zR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if zR&31 == 5 {
		kZ = aD
		goto jw
	}
ac:
	goto jr
js:
	m.StepsLeft = b - 1
	zT = Fn4368(m, aD, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	zU = m.G1
	if zU == 1 {
		goto jy
	}
	fT = zT
	goto jt
ju:
	*(*int32)(unsafe.Add(a, uint32(dm))) = fT
	goto jv
jx:
	k1 = kZ
	goto ab
cO:
	m.StepsLeft = b - 1
	Fn5838(m, bA)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		d = s
		e = D
		f = v
		g = bz
		h = bA
		i = t
		j = w
		k = aC
		l = z
		n = u
		o = x
		p = 28
		goto a
	}
	goto cP
cQ:
	k2 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	k3 = base.B2i32(t <= dn)
	if t <= dn {
		aE = k2
		dv = dn
		bC = k3
		goto q
	}
	au = k2
	do = dn
	fU = k3
	goto cR
cS:
	dp = 0
	Ab = m.G1
	if Ab == 2 {
		goto jz
	}
	T = au
	k4 = dp
	k5 = dp
jA:
	Aj = m.G1
	if Aj == 2 {
		goto jB
	}
	k6 = dp
jC:
	Aq = m.G1
	if Aq == 0 {
		goto jD
	}
	dq = k4
	fW = k5
	k8 = dp
jE:
	Ar = m.G1
	if Ar == 0 {
		goto jF
	}
	fX = dq
	dr = fW
jG:
	As = m.G1
	if dr != 0 {
		goto jH
	}
	lb = 1
jI:
	fY = 0
	At = m.G1
	if base.B2i32(At == fY)|base.B2i32(k6 == fY) != 0 {
		goto jJ
	}
	lc = fY
jK:
	if lc != 0 {
		goto jL
	}
	fZ = fX
jM:
	Aw = m.G1
	if Aw == 0 {
		goto jN
	}
	ld = fZ
	le = dr
jO:
	aU = ld
	f0 = le
jP:
	AA = m.G1
	if AA == 0 {
		goto jQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	AO = m.G1
	if AO == 1 {
		d = s
		e = D
		f = v
		g = au
		h = do
		i = t
		j = w
		k = fU
		l = z
		n = u
		o = x
		p = 29
		goto a
	}
	ds = bB
	goto cT
jz:
	Ac = m.G2
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ae - 12
	Af = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ag = *(*int32)(unsafe.Add(a, uint32(fV)))
	Ah = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	Ai = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	T = Ag
	k4 = Ah
	k5 = Ai
	goto jA
jR:
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = 0
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 4
	AK = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = T
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = dr
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN + 12
	bB = 0
	goto e
jB:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 4
	An = m.G2
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	k6 = Ap
	goto jC
jD:
	k7 = *(*int32)(unsafe.Add(a, uint32(T)))
	dq = k7
	fW = -17
	k8 = base.B2i32(uint32(k7&532676608) < 12582912)
	goto jE
jF:
	if k8 != 0 {
		aU = dq
		f0 = fW
		goto jP
	}
	k9 = 127
	la = int32(uint32(dq)>>22) & k9
	fX = la
	dr = base.B2i32(la != k9)
	goto jG
jH:
	lb = As
	goto jI
jJ:
	lc = lb
	goto jK
jL:
	m.StepsLeft = b - 1
	Au = Fn1843(m, T)
	a = m.M
	b = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		goto jR
	}
	fZ = Au
	goto jM
jN:
	m.StepsLeft = b - 1
	Ax = Fn1850(m, fZ)
	a = m.M
	b = m.StepsLeft
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax+12)))
	Az = *(*int32)(unsafe.Add(a, uint32(T)))
	ld = Az
	le = -16 - Ay
	goto jO
jQ:
	if aU&8192 == 0 {
		goto jS
	}
	if aU&1073745920 != 0 {
		goto jT
	}
	AE = *(*int32)(unsafe.Add(a, uint32(T+20)))
	bB = AE
	goto e
jS:
	if T == 0 {
		goto k
	}
	if T&3 != 0 {
		goto k
	}
	if aU&31 != 26 {
		goto k
	}
	if aU&118810 == 53274 {
		goto k
	}
	if aU&131072 != 0 {
		goto jU
	}
	lf = 1610612736
jV:
	f1 = lf
jW:
	lg = 66584576
	if f1&lg != lg {
		goto jX
	}
	m.StepsLeft = b - 1
	AC = Fn2734(m, T)
	a = m.M
	b = m.StepsLeft
	bB = AC + f0
	goto e
k:
	AB = *(*int32)(unsafe.Add(a, uint32(T+8)))
	f1 = AB
	goto jW
jU:
	lf = 1879048193
	goto jV
jX:
	bB = f0 + (int32(uint32(f1)>>17)&508 + 12)
	goto e
jT:
	AD = *(*int32)(unsafe.Add(a, uint32(T+12)))
	bB = AD
	goto e
cU:
	dt = t - do
	lh = *(*int32)(unsafe.Add(a, uint32(au+12)))
	li = base.B2i32(uint32(dt) <= uint32(ds-lh))
	if uint32(dt) <= uint32(ds-lh) {
		aE = au
		dv = dt
		bC = li
		goto q
	}
	du = dt
	f3 = li
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn5883(m, au, du)
	a = m.M
	b = m.StepsLeft
	AR = m.G1
	if AR == 1 {
		d = s
		e = D
		f = v
		g = au
		h = du
		i = t
		j = w
		k = f3
		l = z
		n = u
		o = x
		p = 30
		goto a
	}
	goto cX
cY:
	AT = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lj = AT
	goto cZ
c0:
	AV = *(*int32)(unsafe.Add(a, uint32(w)))
	dw = AV
	goto c1
c2:
	lk = AW
	goto c3
c4:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(c == 31) != 0 {
		goto jY
	}
jZ:
	BF = m.G1
	if BF != 0 {
		goto j0
	}
	BG = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lx = BG
j1:
	aV = lx
	goto c5
jY:
	dx = 0
	AY = m.G1
	if AY == 2 {
		goto j2
	}
	aF = aE
	ll = dx
	lm = dx
	ln = dx
j3:
	A7 = m.G1
	if A7 == 2 {
		goto j4
	}
	dz = dx
j5:
	Be = m.G1
	if Be == 0 {
		goto j6
	}
	dA = ll
	bD = lm
	f5 = ln
j7:
	Bf = m.G1
	if Bf == 0 {
		goto j8
	}
	f6 = dA
	dB = f5
j9:
	Bg = m.G1
	if dB != 0 {
		goto ka
	}
	lq = 1
kb:
	f7 = 0
	Bh = m.G1
	if base.B2i32(Bh == f7)|base.B2i32(dz == f7) != 0 {
		goto kc
	}
	lr = f7
kd:
	if lr != 0 {
		goto ke
	}
	f8 = f6
kf:
	Bk = m.G1
	if Bk == 0 {
		goto kg
	}
	lt = f8
	lu = dB
kh:
	lv = lt
	dC = lu
ki:
	Bn = m.G1
	if Bn == 0 {
		goto kj
	}
	bE = lv
kk:
	Bp = m.G1
	if base.B2i32(Bp == 0)|base.B2i32(dz == 1) != 0 {
		goto kl
	}
	f9 = bD
km:
	Bs = m.G1
	if Bs != 0 {
		goto kn
	}
	ga = f9 - bE
ko:
	Bt = m.G1
	if base.B2i32(Bt == 0)|base.B2i32(dz == 2) != 0 {
		goto kp
	}
z:
	BE = m.G1
	if BE == 1 {
		d = s
		e = D
		f = v
		g = aE
		h = dw
		i = t
		j = w
		k = bC
		l = z
		n = u
		o = x
		p = 31
		goto a
	}
	goto jZ
j2:
	AZ = m.G2
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = A1 - 16
	A2 = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(A2)))
	A3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	A4 = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	A5 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	A6 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	aF = A3
	ll = A6
	lm = A4
	ln = A5
	goto j3
A:
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	*(*int32)(unsafe.Add(a, uint32(Bw))) = ge
	Bx = m.G2
	By = m.G2
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = Bz + 4
	BA = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(BA)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aF
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = gb
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = gc
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = gd
	BB = m.G2
	BC = m.G2
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = BD + 16
	goto z
j4:
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba - 4
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	dz = Bd
	goto j5
j6:
	f4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if f4&8192 != 0 {
		goto z
	}
	dA = f4
	bD = base.B2i32(uint32(f4&532676608) < 12582912)
	f5 = 1
	goto j7
j8:
	if bD != 0 {
		lv = dA
		dC = f5
		goto ki
	}
	lo = 127
	lp = int32(uint32(dA)>>22) & lo
	f6 = lp
	dB = base.B2i32(lp != lo)
	goto j9
ka:
	lq = Bg
	goto kb
kc:
	lr = lq
	goto kd
ke:
	m.StepsLeft = b - 1
	Bi = Fn1843(m, aF)
	a = m.M
	b = m.StepsLeft
	Bj = m.G1
	if Bj == 1 {
		gb = f6
		gc = bD
		gd = dB
		ge = 0
		goto A
	}
	f8 = Bi
	goto kf
kg:
	m.StepsLeft = b - 1
	Bl = Fn1850(m, f8)
	a = m.M
	b = m.StepsLeft
	ls = Bl + 12
	Bm = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = ls
	lu = Bm
	goto kh
kj:
	Bo = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	bE = Bo
	goto kk
kl:
	m.StepsLeft = b - 1
	Bq = Fn5797(m, aF)
	a = m.M
	b = m.StepsLeft
	lw = 1
	Br = m.G1
	if Br == lw {
		gb = bE
		gc = bD
		gd = dC
		ge = lw
		goto A
	}
	f9 = Bq
	goto km
kn:
	ga = f9
	goto ko
kp:
	m.StepsLeft = b - 1
	Fn5795(m, aF, bE, ga, dC)
	a = m.M
	b = m.StepsLeft
	Bu = m.G1
	if Bu == 1 {
		gb = bE
		gc = ga
		gd = dC
		ge = 2
		goto A
	}
	goto z
j0:
	lx = aE
	goto j1
c6:
	ly = aV + 16
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if BI&32 != 0 {
		goto kq
	}
	lz = ly
kr:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	lA = t - D
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = lA
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = lz
	bF = q + 8
	Y = lA
	goto c7
kq:
	BJ = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = BJ
	goto kr
c8:
	gf = 0
	BL = m.G1
	if BL == 2 {
		goto ks
	}
	E = aV
	gg = 2076
	gh = bF
	lB = gf
kt:
	BU = m.G1
	if BU == 2 {
		goto ku
	}
	bG = gf
kv:
	B1 = m.G1
	if B1 != 0 {
		goto kw
	}
	bH = base.B2i32(E == 0)
kx:
	B2 = m.G1
	B3 = m.G1
	if B3 != 0 {
		goto ky
	}
	if bH != 0 {
		aX = E
		bI = bH
		goto B
	}
	if E&3 != 0 {
		aX = E
		bI = bH
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)))
	if dF&2048 != 0 {
		aX = E
		bI = dF
		goto B
	}
	dG = dF
	lC = base.B2i32(dF&16415 != 16389)
kz:
	if lC != 0 {
		goto kA
	}
	lD = 1
kB:
	if lD != 0 {
		goto kC
	}
	aW = dG
kD:
	B8 = m.G1
	if B8 == 0 {
		goto kE
	}
kF:
	B9 = m.G1
	if base.B2i32(B9 == 0)|base.B2i32(bG == 1) != 0 {
		goto kG
	}
	gi = E
kH:
	Cc = m.G1
	if Cc == 0 {
		goto kI
	}
	aX = gi
	bI = aW
B:
	Cd = m.G1
	if base.B2i32(Cd == 0)|base.B2i32(bG == 2) != 0 {
		goto kJ
	}
kK:
	Cf = m.G1
	if Cf == 0 {
		goto kL
	}
	lH = aX
	lI = bI
kM:
	Cg = m.G1
	if Cg == 0 {
		goto kN
	}
	gj = lH
kO:
	Ci = m.G1
	if base.B2i32(Ci == 0)|base.B2i32(bG == 3) != 0 {
		goto kP
	}
kQ:
	Ck = m.G1
	if Ck == 0 {
		goto kR
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Cu = m.G1
	if Cu == 1 {
		d = s
		e = D
		f = v
		g = aV
		h = bF
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 32
		goto a
	}
	lK = lJ
	goto c9
ks:
	BM = m.G2
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BO - 16
	BP = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(BP)))
	BQ = *(*int32)(unsafe.Add(a, uint32(dE)))
	BR = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	BS = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	BT = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	E = BQ
	gg = BR
	gh = BS
	lB = BT
	goto kt
l:
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = dJ
	Cn = m.G2
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cp + 4
	Cq = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(Cq)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dH
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = dI
	Cr = m.G2
	Cs = m.G2
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	*(*int32)(unsafe.Add(a, uint32(Cr))) = Ct + 16
	lJ = 0
	goto ad
ku:
	BV = m.G2
	BW = m.G2
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	*(*int32)(unsafe.Add(a, uint32(BV))) = BX - 4
	BY = m.G2
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	bG = B0
	goto kv
kw:
	bH = lB
	goto kx
ky:
	dG = bH
	lC = gf
	goto kz
kA:
	lD = B2
	goto kB
kC:
	B4 = m.G1
	lE = 0
	if base.B2i32(B4 == lE)|base.B2i32(bG == lE) != 0 {
		goto kS
	}
kT:
	B6 = m.G1
	if B6 != 0 {
		goto kU
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(E)))
	lF = B7
kV:
	aW = lF
	goto kD
kS:
	m.StepsLeft = b - 1
	Fn5838(m, E)
	a = m.M
	b = m.StepsLeft
	B5 = m.G1
	if B5 == 1 {
		dH = E
		dI = dG
		dJ = 0
		goto l
	}
	goto kT
kU:
	lF = dG
	goto kV
kE:
	if aW&524288 != 0 {
		lH = E
		lI = aW
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW | 524288
	goto kF
kG:
	m.StepsLeft = b - 1
	Ca = Fn2426(m, gg, gh, 2255, E)
	a = m.M
	b = m.StepsLeft
	lG = 1
	Cb = m.G1
	if Cb == lG {
		dH = E
		dI = aW
		dJ = lG
		goto l
	}
	gi = Ca
	goto kH
kI:
	lJ = gi
	goto ad
kJ:
	m.StepsLeft = b - 1
	Fn2379(m, aX)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		dH = aX
		dI = bI
		dJ = 2
		goto l
	}
	goto kK
kL:
	base.Wasm_trap_unreachable()
	for {
	}
kN:
	Ch = *(*int32)(unsafe.Add(a, _consts[26]))
	gj = Ch
	goto kO
kP:
	m.StepsLeft = b - 1
	Fn2269(m, gj, 16845132, 0)
	a = m.M
	b = m.StepsLeft
	Cj = m.G1
	if Cj == 1 {
		dH = gj
		dI = lI
		dJ = 3
		goto l
	}
	goto kQ
kR:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	dL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if dL < 0 {
		gE = s
		me = D
		gF = dL
		gG = bF
		gH = Y
		gI = z
		goto dO
	}
	aY = dL
	bJ = D | dL
	goto db
dc:
	if bJ != 0 {
		gk = D
		goto dg
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bK = Cx
	goto dd
de:
	m.StepsLeft = b - 1
	Fn5835(m, bK, 0)
	a = m.M
	b = m.StepsLeft
	Cz = m.G1
	if Cz == 1 {
		d = s
		e = bK
		f = v
		g = aY
		h = bJ
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 33
		goto a
	}
	goto df
dh:
	CC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = gk + aY
	bL = CC
	goto di
dj:
	m.StepsLeft = b - 1
	Fn5835(m, bL, K)
	a = m.M
	b = m.StepsLeft
	CE = m.G1
	if CE == 1 {
		d = s
		e = K
		f = v
		g = aY
		h = bL
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 34
		goto a
	}
	goto dk
dl:
	CG = *(*int32)(unsafe.Add(a, uint32(q)))
	dM = base.B2i32(CG == 3145728)
	goto dm
dn:
	if dM != 0 {
		lO = dM
		dP = bL
		aZ = z
		goto dt
	}
	lL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lM = lL + 16
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+1)))
	if CI&32 != 0 {
		goto kW
	}
	gl = lM
kX:
	dN = K + gl
	dO = gl + z
	goto do
kW:
	CJ = *(*int32)(unsafe.Add(a, uint32(lM)))
	gl = CJ
	goto kX
dp:
	m.StepsLeft = b - 1
	CL = Fn5813(m, dO, dN, u, q)
	a = m.M
	b = m.StepsLeft
	CM = m.G1
	if CM == 1 {
		d = s
		e = K
		f = v
		g = dN
		h = dO
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 35
		goto a
	}
	gm = CL
	goto dq
dr:
	lN = z
	goto ds
du:
	CP = base.B2i32(K < t)
	if K < t {
		aG = s
		gP = K
		bN = CP
		a2 = dP
		a3 = Y
		a4 = aZ
		goto H
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	av = CQ
	goto dv
dw:
	dQ = 0
	CS = m.G1
	if CS == 2 {
		goto kY
	}
	U = av
	lP = dQ
	lQ = dQ
kZ:
	C0 = m.G1
	if C0 == 2 {
		goto k0
	}
	lR = dQ
k1:
	C7 = m.G1
	if C7 == 0 {
		goto k2
	}
	dR = lP
	gp = lQ
	lT = dQ
k3:
	C8 = m.G1
	if C8 == 0 {
		goto k4
	}
	gq = dR
	dS = gp
k5:
	C9 = m.G1
	if dS != 0 {
		goto k6
	}
	lW = 1
k7:
	gr = 0
	Da = m.G1
	if base.B2i32(Da == gr)|base.B2i32(lR == gr) != 0 {
		goto k8
	}
	lX = gr
k9:
	if lX != 0 {
		goto la
	}
	gs = gq
lb:
	Dd = m.G1
	if Dd == 0 {
		goto lc
	}
	lY = gs
	lZ = dS
ld:
	a0 = lY
	gt = lZ
le:
	Dh = m.G1
	if Dh == 0 {
		goto lf
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Dv = m.G1
	if Dv == 1 {
		d = s
		e = K
		f = v
		g = av
		h = dP
		i = t
		j = w
		k = Y
		l = aZ
		n = u
		o = x
		p = 36
		goto a
	}
	a1 = bM
	goto dx
kY:
	CT = m.G2
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	*(*int32)(unsafe.Add(a, uint32(CT))) = CV - 12
	CW = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(CW)))
	CX = *(*int32)(unsafe.Add(a, uint32(gn)))
	CY = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	CZ = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	U = CX
	lP = CY
	lQ = CZ
	goto kZ
lg:
	Dm = m.G2
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	*(*int32)(unsafe.Add(a, uint32(Dn))) = 0
	Do = m.G2
	Dp = m.G2
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)))
	*(*int32)(unsafe.Add(a, uint32(Do))) = Dq + 4
	Dr = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = U
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(gv)+8)) = dS
	Ds = m.G2
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(Ds))) = Du + 12
	bM = 0
	goto f
k0:
	C1 = m.G2
	C2 = m.G2
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	*(*int32)(unsafe.Add(a, uint32(C1))) = C3 - 4
	C4 = m.G2
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)))
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	lR = C6
	goto k1
k2:
	lS = *(*int32)(unsafe.Add(a, uint32(U)))
	dR = lS
	gp = -17
	lT = base.B2i32(uint32(lS&532676608) < 12582912)
	goto k3
k4:
	if lT != 0 {
		a0 = dR
		gt = gp
		goto le
	}
	lU = 127
	lV = int32(uint32(dR)>>22) & lU
	gq = lV
	dS = base.B2i32(lV != lU)
	goto k5
k6:
	lW = C9
	goto k7
k8:
	lX = lW
	goto k9
la:
	m.StepsLeft = b - 1
	Db = Fn1843(m, U)
	a = m.M
	b = m.StepsLeft
	Dc = m.G1
	if Dc == 1 {
		goto lg
	}
	gs = Db
	goto lb
lc:
	m.StepsLeft = b - 1
	De = Fn1850(m, gs)
	a = m.M
	b = m.StepsLeft
	Df = *(*int32)(unsafe.Add(a, uint32(De+12)))
	Dg = *(*int32)(unsafe.Add(a, uint32(U)))
	lY = Dg
	lZ = -16 - Df
	goto ld
lf:
	if a0&8192 == 0 {
		goto lh
	}
	if a0&1073745920 != 0 {
		goto li
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(U+20)))
	bM = Dl
	goto f
lh:
	if U == 0 {
		goto m
	}
	if U&3 != 0 {
		goto m
	}
	if a0&31 != 26 {
		goto m
	}
	if a0&118810 == 53274 {
		goto m
	}
	if a0&131072 != 0 {
		goto lj
	}
	l3 = 1610612736
lk:
	gu = l3
ll:
	l4 = 66584576
	if gu&l4 != l4 {
		goto lm
	}
	m.StepsLeft = b - 1
	Dj = Fn2734(m, U)
	a = m.M
	b = m.StepsLeft
	bM = Dj + gt
	goto f
m:
	Di = *(*int32)(unsafe.Add(a, uint32(U+8)))
	gu = Di
	goto ll
lj:
	l3 = 1879048193
	goto lk
lm:
	bM = gt + (int32(uint32(gu)>>17)&508 + 12)
	goto f
li:
	Dk = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bM = Dk
	goto f
dy:
	Dx = *(*int32)(unsafe.Add(a, uint32(av+12)))
	dT = base.B2i32(uint32(Dx+1024) <= uint32(a1))
	goto dz
dA:
	if dT != 0 {
		gy = a1
		gz = dT
		goto dE
	}
	l5 = 1024
	if uint32(a1) <= uint32(l5) {
		goto ln
	}
	dU = a1
lo:
	gw = 8388608
	Dz = base.B2i32(uint32(dU) < uint32(gw))
	if uint32(dU) < uint32(gw) {
		goto lp
	}
	l6 = gw
lq:
	dV = l6
	gx = Dz
	goto dB
ln:
	dU = l5
	goto lo
lp:
	l6 = dU
	goto lq
dC:
	m.StepsLeft = b - 1
	Fn5883(m, av, dV)
	a = m.M
	b = m.StepsLeft
	DB = m.G1
	if DB == 1 {
		d = s
		e = K
		f = v
		g = av
		h = dV
		i = t
		j = w
		k = gx
		l = aZ
		n = u
		o = x
		p = 37
		goto a
	}
	goto dD
dF:
	D = K
	kI = av
	aT = gy
	t = t + 1024
	aC = gz
	z = aZ
	goto cD
dH:
	gA = 0
	DE = m.G1
	if DE == 2 {
		goto lr
	}
	l8 = gA
	l9 = gA
ls:
	DL = m.G1
	if DL == 2 {
		goto lt
	}
	ma = gA
lu:
	DS = m.G1
	if DS == 0 {
		goto lv
	}
	gC = l8
	gD = l9
lw:
	DU = m.G1
	mc = 0
	if base.B2i32(DU == mc)|base.B2i32(ma == mc) != 0 {
		goto lx
	}
ly:
	DW = m.G1
	if DW == 0 {
		goto lz
	}
ae:
	D6 = m.G1
	if D6 == 1 {
		d = s
		e = dW
		f = v
		g = dX
		h = dY
		i = t
		j = w
		k = dZ
		l = d0
		n = u
		o = x
		p = 38
		goto a
	}
	goto dI
lr:
	DF = m.G2
	DG = m.G2
	DH = *(*int32)(unsafe.Add(a, uint32(DG)))
	*(*int32)(unsafe.Add(a, uint32(DF))) = DH - 8
	DI = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(DI)))
	DJ = *(*int32)(unsafe.Add(a, uint32(l7)))
	DK = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	l8 = DK
	l9 = DJ
	goto ls
lA:
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DY))) = 0
	DZ = m.G2
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(DZ))) = D1 + 4
	D2 = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(D2)))
	*(*int32)(unsafe.Add(a, uint32(md))) = gD
	*(*int32)(unsafe.Add(a, uint32(md)+4)) = gC
	D3 = m.G2
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(D3))) = D5 + 8
	goto ae
lt:
	DM = m.G2
	DN = m.G2
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	*(*int32)(unsafe.Add(a, uint32(DM))) = DO - 4
	DP = m.G2
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	ma = DR
	goto lu
lv:
	DT = m.G0
	gB = DT - 16
	m.G0 = gB
	mb = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = mb
	gC = mb
	gD = gB
	goto lw
lx:
	m.StepsLeft = b - 1
	Fn6360(m, gC)
	a = m.M
	b = m.StepsLeft
	DV = m.G1
	if DV == 1 {
		goto lA
	}
	goto ly
lz:
	m.G0 = gD + 16
	goto ae
dJ:
	D8 = *(*int32)(unsafe.Add(a, _consts[45]))
	d1 = D8
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn2269(m, d1, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	Ea = m.G1
	if Ea == 1 {
		d = d1
		e = dW
		f = v
		g = dX
		h = dY
		i = t
		j = w
		k = dZ
		l = d0
		n = u
		o = x
		p = 39
		goto a
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	Ed = *(*int32)(unsafe.Add(a, _consts[46]))
	Ee = *(*int32)(unsafe.Add(a, uint32(gE+24)))
	d2 = Ee
	d3 = Ed
	goto dQ
dR:
	Eg = m.G1
	if Eg == 2 {
		goto lB
	}
	d4 = 16881489
	gK = d3
	gL = d2
lC:
	Eo = m.G1
	if Eo == 2 {
		goto lD
	}
	gM = 0
lE:
	Ev = m.G1
	mf = 0
	if base.B2i32(Ev == mf)|base.B2i32(gM == mf) != 0 {
		goto lF
	}
	gN = d4
lG:
	Ey = m.G1
	if base.B2i32(Ey == 0)|base.B2i32(gM == 1) != 0 {
		goto lH
	}
lI:
	EA = m.G1
	if EA == 0 {
		goto lJ
	}
lK:
	EK = m.G1
	if EK == 1 {
		d = d2
		e = d3
		f = v
		g = gF
		h = gG
		i = t
		j = w
		k = gH
		l = gI
		n = u
		o = x
		p = 40
		goto a
	}
	goto dS
lB:
	Eh = m.G2
	Ei = m.G2
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	*(*int32)(unsafe.Add(a, uint32(Eh))) = Ej - 12
	Ek = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(Ek)))
	El = *(*int32)(unsafe.Add(a, uint32(gJ)))
	Em = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	En = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	d4 = El
	gK = Em
	gL = En
	goto lC
af:
	EB = m.G2
	EC = *(*int32)(unsafe.Add(a, uint32(EB)))
	*(*int32)(unsafe.Add(a, uint32(EC))) = mi
	ED = m.G2
	EE = m.G2
	EF = *(*int32)(unsafe.Add(a, uint32(EE)))
	*(*int32)(unsafe.Add(a, uint32(ED))) = EF + 4
	EG = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(EG)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = mh
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(gO)+8)) = gL
	EH = m.G2
	EI = m.G2
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	*(*int32)(unsafe.Add(a, uint32(EH))) = EJ + 12
	goto lK
lD:
	Ep = m.G2
	Eq = m.G2
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	*(*int32)(unsafe.Add(a, uint32(Ep))) = Er - 4
	Es = m.G2
	Et = *(*int32)(unsafe.Add(a, uint32(Es)))
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	gM = Eu
	goto lE
lF:
	m.StepsLeft = b - 1
	Ew = Fn2375(m, d4, gK, gL)
	a = m.M
	b = m.StepsLeft
	Ex = m.G1
	if Ex == 1 {
		mh = d4
		mi = 0
		goto af
	}
	gN = Ew
	goto lG
lH:
	m.StepsLeft = b - 1
	Fn2398(m, gN)
	a = m.M
	b = m.StepsLeft
	mg = 1
	Ez = m.G1
	if Ez == mg {
		mh = gN
		mi = mg
		goto af
	}
	goto lI
lJ:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	EN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = EN
	bO = base.B2i32(v != 2)
	goto dV
dW:
	mj = EO
	goto dX
dY:
	d5 = 0
	EQ = m.G1
	if EQ == 2 {
		goto lL
	}
	V = al
	mk = d5
	ml = d5
lM:
	EY = m.G1
	if EY == 2 {
		goto lN
	}
	mm = d5
lO:
	E5 = m.G1
	if E5 == 0 {
		goto lP
	}
	d6 = mk
	gR = ml
	mo = d5
lQ:
	E6 = m.G1
	if E6 == 0 {
		goto lR
	}
	gS = d6
	d7 = gR
lS:
	E7 = m.G1
	if d7 != 0 {
		goto lT
	}
	mr = 1
lU:
	gT = 0
	E8 = m.G1
	if base.B2i32(E8 == gT)|base.B2i32(mm == gT) != 0 {
		goto lV
	}
	ms = gT
lW:
	if ms != 0 {
		goto lX
	}
	gU = gS
lY:
	Fb = m.G1
	if Fb == 0 {
		goto lZ
	}
	mt = gU
	mu = d7
l0:
	a5 = mt
	gV = mu
l1:
	Ff = m.G1
	if Ff == 0 {
		goto l2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Ft = m.G1
	if Ft == 1 {
		d = aG
		e = al
		f = bO
		g = bN
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 41
		goto a
	}
	bQ = bP
	goto dZ
lL:
	ER = m.G2
	ES = m.G2
	ET = *(*int32)(unsafe.Add(a, uint32(ES)))
	*(*int32)(unsafe.Add(a, uint32(ER))) = ET - 12
	EU = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(EU)))
	EV = *(*int32)(unsafe.Add(a, uint32(gQ)))
	EW = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	EX = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	V = EV
	mk = EW
	ml = EX
	goto lM
l3:
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	*(*int32)(unsafe.Add(a, uint32(Fl))) = 0
	Fm = m.G2
	Fn = m.G2
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)))
	*(*int32)(unsafe.Add(a, uint32(Fm))) = Fo + 4
	Fp = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(Fp)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = V
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(gX)+8)) = d7
	Fq = m.G2
	Fr = m.G2
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	*(*int32)(unsafe.Add(a, uint32(Fq))) = Fs + 12
	bP = 0
	goto g
lN:
	EZ = m.G2
	E0 = m.G2
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)))
	*(*int32)(unsafe.Add(a, uint32(EZ))) = E1 - 4
	E2 = m.G2
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)))
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	mm = E4
	goto lO
lP:
	mn = *(*int32)(unsafe.Add(a, uint32(V)))
	d6 = mn
	gR = -17
	mo = base.B2i32(uint32(mn&532676608) < 12582912)
	goto lQ
lR:
	if mo != 0 {
		a5 = d6
		gV = gR
		goto l1
	}
	mp = 127
	mq = int32(uint32(d6)>>22) & mp
	gS = mq
	d7 = base.B2i32(mq != mp)
	goto lS
lT:
	mr = E7
	goto lU
lV:
	ms = mr
	goto lW
lX:
	m.StepsLeft = b - 1
	E9 = Fn1843(m, V)
	a = m.M
	b = m.StepsLeft
	Fa = m.G1
	if Fa == 1 {
		goto l3
	}
	gU = E9
	goto lY
lZ:
	m.StepsLeft = b - 1
	Fc = Fn1850(m, gU)
	a = m.M
	b = m.StepsLeft
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc+12)))
	Fe = *(*int32)(unsafe.Add(a, uint32(V)))
	mt = Fe
	mu = -16 - Fd
	goto l0
l2:
	if a5&8192 == 0 {
		goto l4
	}
	if a5&1073745920 != 0 {
		goto l5
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(V+20)))
	bP = Fj
	goto g
l4:
	if V == 0 {
		goto n
	}
	if V&3 != 0 {
		goto n
	}
	if a5&31 != 26 {
		goto n
	}
	if a5&118810 == 53274 {
		goto n
	}
	if a5&131072 != 0 {
		goto l6
	}
	mv = 1610612736
l7:
	gW = mv
l8:
	mw = 66584576
	if gW&mw != mw {
		goto l9
	}
	m.StepsLeft = b - 1
	Fh = Fn2734(m, V)
	a = m.M
	b = m.StepsLeft
	bP = Fh + gV
	goto g
n:
	Fg = *(*int32)(unsafe.Add(a, uint32(V+8)))
	gW = Fg
	goto l8
l6:
	mv = 1879048193
	goto l7
l9:
	bP = gV + (int32(uint32(gW)>>17)&508 + 12)
	goto g
l5:
	Fi = *(*int32)(unsafe.Add(a, uint32(V+12)))
	bP = Fi
	goto g
d0:
	gY = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if uint32(bQ-gY) < 4097 {
		am = al
		d9 = bQ
		gZ = gY
		goto I
	}
	d8 = gY
	goto d1
d2:
	m.StepsLeft = b - 1
	Fw = Fn5802(m, al, d8)
	a = m.M
	b = m.StepsLeft
	Fx = m.G1
	if Fx == 1 {
		d = aG
		e = al
		f = bQ
		g = d8
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 42
		goto a
	}
	mx = Fw
	goto d3
d4:
	Fz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	my = Fz
	goto d5
d6:
	FB = *(*int32)(unsafe.Add(a, uint32(aG+68)))
	bR = FB
	goto d7
d8:
	mz = FC
	goto d9
ea:
	FD = m.G1
	if base.B2i32(FD == 0)|base.B2i32(c == 43) != 0 {
		goto ma
	}
	mJ = bR
mb:
	g6 = mJ
	goto eb
ma:
	g0 = 0
	FE = m.G1
	if FE == 2 {
		goto mc
	}
	mB = g0
	mC = g0
md:
	FL = m.G1
	if FL == 2 {
		goto me
	}
	mD = g0
mf:
	FS = m.G1
	if FS == 0 {
		goto mg
	}
	ea = mC
mh:
	FU = m.G1
	if FU == 0 {
		goto mi
	}
	g3 = mB
	eb = ea
mj:
	FX = m.G1
	mF = 0
	if base.B2i32(FX == mF)|base.B2i32(mD == mF) != 0 {
		goto mk
	}
	g4 = g3
ml:
	F0 = m.G1
	if F0 == 0 {
		goto mm
	}
	mH = eb
mn:
	ec = mH
C:
	F3 = m.G1
	if F3 == 0 {
		goto mo
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Gd = m.G1
	if Gd == 1 {
		d = aG
		e = am
		f = d9
		g = bR
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 43
		goto a
	}
	mJ = g5
	goto mb
mc:
	FF = m.G2
	FG = m.G2
	FH = *(*int32)(unsafe.Add(a, uint32(FG)))
	*(*int32)(unsafe.Add(a, uint32(FF))) = FH - 8
	FI = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(FI)))
	FJ = *(*int32)(unsafe.Add(a, uint32(mA)))
	FK = *(*int32)(unsafe.Add(a, uint32(mA)+4))
	mB = FK
	mC = FJ
	goto md
mp:
	F4 = m.G2
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)))
	*(*int32)(unsafe.Add(a, uint32(F5))) = 0
	F6 = m.G2
	F7 = m.G2
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)))
	*(*int32)(unsafe.Add(a, uint32(F6))) = F8 + 4
	F9 = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = eb
	*(*int32)(unsafe.Add(a, uint32(mI)+4)) = g3
	Ga = m.G2
	Gb = m.G2
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	*(*int32)(unsafe.Add(a, uint32(Ga))) = Gc + 8
	g5 = 0
	goto D
me:
	FM = m.G2
	FN = m.G2
	FO = *(*int32)(unsafe.Add(a, uint32(FN)))
	*(*int32)(unsafe.Add(a, uint32(FM))) = FO - 4
	FP = m.G2
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)))
	mD = FR
	goto mf
mg:
	FT = *(*int32)(unsafe.Add(a, _consts[41]))
	ea = FT
	goto mh
mi:
	if ea != 0 {
		ec = ea
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[42]))
	if !(0 <= g1) {
		g3 = g1
		eb = 0
		goto mj
	}
	mE = g1 & 16777215
	FV = *(*int32)(unsafe.Add(a, _consts[43]))
	if mE < FV {
		goto mq
	}
	g2 = 0
mr:
	*(*int32)(unsafe.Add(a, _consts[41])) = g2
	g5 = g2
	goto D
mq:
	FW = *(*int32)(unsafe.Add(a, uint32(mE<<4)+uint32(_consts[44])))
	g2 = FW
	goto mr
mk:
	m.StepsLeft = b - 1
	FY = Fn1889(m)
	a = m.M
	b = m.StepsLeft
	FZ = m.G1
	if FZ == 1 {
		goto mp
	}
	g4 = FY
	goto ml
mm:
	if g4 < 0 {
		ec = eb
		goto C
	}
	mG = g4 & 16777215
	F1 = *(*int32)(unsafe.Add(a, _consts[43]))
	if F1 <= mG {
		ec = 0
		goto C
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(mG<<4)+uint32(_consts[44])))
	mH = F2
	goto mn
mo:
	g5 = ec
	goto D
ec:
	Gf = m.G1
	if Gf == 2 {
		goto ms
	}
	bS = am
	bT = g6
mt:
	Gm = m.G1
	if Gm == 2 {
		goto mu
	}
	g7 = 0
mv:
	Gt = m.G1
	if bT != 0 {
		goto mw
	}
	mL = 1
mx:
	if mL != 0 {
		goto my
	}
	g8 = bS
mz:
	Gy = m.G1
	if Gy == 0 {
		goto mA
	}
	g9 = bT
mB:
	GA = m.G1
	if base.B2i32(GA == 0)|base.B2i32(g7 == 1) != 0 {
		goto mC
	}
mD:
	GD = m.G1
	if GD == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	GN = m.G1
	if GN == 1 {
		d = aG
		e = am
		f = d9
		g = g6
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 44
		goto a
	}
	goto ed
ms:
	Gg = m.G2
	Gh = m.G2
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)))
	*(*int32)(unsafe.Add(a, uint32(Gg))) = Gi - 8
	Gj = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(Gj)))
	Gk = *(*int32)(unsafe.Add(a, uint32(mK)))
	Gl = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	bS = Gk
	bT = Gl
	goto mt
ag:
	GE = m.G2
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	*(*int32)(unsafe.Add(a, uint32(GF))) = mS
	GG = m.G2
	GH = m.G2
	GI = *(*int32)(unsafe.Add(a, uint32(GH)))
	*(*int32)(unsafe.Add(a, uint32(GG))) = GI + 4
	GJ = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(GJ)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mQ
	*(*int32)(unsafe.Add(a, uint32(mT)+4)) = mR
	GK = m.G2
	GL = m.G2
	GM = *(*int32)(unsafe.Add(a, uint32(GL)))
	*(*int32)(unsafe.Add(a, uint32(GK))) = GM + 8
	goto E
mu:
	Gn = m.G2
	Go = m.G2
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)))
	*(*int32)(unsafe.Add(a, uint32(Gn))) = Gp - 4
	Gq = m.G2
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)))
	g7 = Gs
	goto mv
mw:
	mL = Gt
	goto mx
my:
	Gu = m.G1
	mM = 0
	if base.B2i32(Gu == mM)|base.B2i32(g7 == mM) != 0 {
		goto mE
	}
	mO = bS
mF:
	Gx = m.G1
	if Gx == 0 {
		goto E
	}
	g8 = mO
	goto mz
mE:
	mN = 0
	m.StepsLeft = b - 1
	Gv = Fn1872(m, bS, mN)
	a = m.M
	b = m.StepsLeft
	Gw = m.G1
	if Gw == 1 {
		mQ = bS
		mR = bT
		mS = mN
		goto ag
	}
	mO = Gv
	goto mF
mA:
	Gz = *(*int32)(unsafe.Add(a, uint32(bT+68)))
	g9 = Gz & 16777215
	goto mB
mC:
	m.StepsLeft = b - 1
	GB = Fn1872(m, g8, g9)
	a = m.M
	b = m.StepsLeft
	mP = 1
	GC = m.G1
	if GC == mP {
		mQ = g8
		mR = g9
		mS = mP
		goto ag
	}
	goto mD
ee:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	GP = *(*int32)(unsafe.Add(a, uint32(q)))
	GQ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = GP | GQ&-3145729
	GR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mU = GR
	goto ef
eg:
	m.G0 = q + 32
	m.StepsLeft = b
	return mV
}
func Fn3410(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, fZ, f0, f1, f2, f3, O, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, aM, dQ, cq, D, E, F, G, H, P, dR, I, gf, gg, gh int32
	var gi, gj, gk, gl, e, gm, gn, cr, dS, gp, cs, dT, gq, gr, bb, d int32
	var gs, gt, ct, dU, gu, dV, gv, gw, bc, dW, dX, dY, gx, dZ, d0, cu int32
	var bd, gy, d1, aN, gz, gA, gB, gC, gD, av, gE, gF, gG, gH, gI, gJ int32
	var be, cv, cw, cx, cy, d2, gK, gL, gM, gN, gO, gP, gQ, d3, gR, gS int32
	var cz, gT, d4, gU, gV, d5, gW, gX, gY, gZ, g0, g1, g2, aw, g3, g4 int32
	var g5, d6, g6, cA, g7, z, d7, bf, g8, bg, g9, d8, bh, d9, bi, cB int32
	var ha, ea, hb, eb, hc, hd, ec, bj, c, he, hf, aO, hg, ed, hh, hi int32
	var hj, hk, cC, hl, ee, hm, ef, hn, cD, aP, ho, eg, hp, cE, hq, hr int32
	var hs, ht, hu, eh, hv, hw, ei, ej, hx, hy, hz, hA, hB, hC, hD, ek int32
	var hE, hF, bk, hG, cF, el, hH, hI, cG, cH, bl, hJ, em, hK, hL, cI int32
	var hM, en, hN, hO, eo, bm, hP, hQ, hR, hS, hT, hU, hV, ep, hW, hX int32
	var hY, cJ, hZ, eq, t, h0, er, h1, cK, cL, h2, h3, h4, bn, h5, h6 int32
	var es, s, u, x, w, y, et, eu, bo, h7, h8, h9, ev, ia, bp, bq int32
	var ib, ic, id, W, ie, br, ig, bs, ih, ii, ij, ew, bt, bu, ik, il int32
	var im, aQ, in, io, ex, ac, ap, ip, ey, bv, iq, ir, is, cM, it, bw int32
	var iu, ez, iv, iw, ix, iy, iz, eA, iA, iB, bx, eB, iC, iD, iE, iF int32
	var iG, iH, iI, eC, iJ, iK, by, iL, eD, cN, iM, iN, ax, iO, eE, iP int32
	var eF, iQ, iR, iS, iT, iU, iV, eG, iW, iX, iY, eH, iZ, bz, i0, i1 int32
	var i2, cO, i3, cP, X, ay, i4, eI, bA, cQ, cR, cS, cT, i5, eJ, bB int32
	var aq, aR, i6, ad, i7, i8, i9, ja, eK, bC, eL, cU, aS, aT, jb, jc int32
	var jd, bD, je, cV, eM, bE, ar, Q, jf, bF, jg, jh, ji, bG, jj, bH int32
	var jk, jl, jm, az, eN, jn, aU, jo, jp, eO, jq, jr, js, jt, ju, eP int32
	var jv, jw, bI, eQ, jx, jy, jz, jA, jB, jC, jD, eR, jE, jF, bJ, jG int32
	var eS, cW, jH, jI, aA, jJ, eT, jK, eU, jL, jM, jN, jO, jP, jQ, eV int32
	var jR, jS, jT, eW, jU, eX, bK, jV, jW, jX, eY, bL, aB, aC, jY, jZ int32
	var j0, eZ, e0, j1, bM, cX, j2, j3, j4, as, aV, aD, aE, j5, j6, j7 int32
	var bN, j8, j9, cY, bO, bP, bQ, bR, bS, bT, bU, bV, ka, cZ, kb, kc int32
	var kd, ke, kf, e1, kg, kh, e2, e3, ki, kj, kk, kl, km, kn, ko, e4 int32
	var kp, kq, c0, e5, c1, c2, kr, e6, ks, kt, ku, kv, kw, kx, ky, kz int32
	var e7, kA, kB, kC, kD, kE, kF, bW, kG, kH, kI, c3, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, kJ, c4, kK, kL, kM, kN, kO, e8, kP, kQ, e9, fa int32
	var kR, kS, kT, kU, kV, kW, kX, fb, kY, kZ, c5, fc, c6, c7, k0, fd int32
	var k1, k2, k3, k4, k5, k6, k7, k8, fe, k9, la, lb, lc, ld, le, b5 int32
	var lf, lg, lh, ff, c8, c9, da, db, dc, dd, de, df, li, lj, b6, lk int32
	var ll, lm, aF, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, ln, lo int32
	var lp, J, dg, v, K, dh, di, dj, dk, dl, A, B, dm, lq, fg, fh int32
	var C, fi, L, dn, Y, do, aa, dp, lr, ls, fj, dq, fk, lt, fl, b7 int32
	var b8, lu, fm, lv, fn, b9, ca, cb, lw, lx, ly, aG, lz, lA, cc, fo int32
	var fp, fq, fr, dr, ae, ds, lB, lC, lD, at, lE, dt, fs, ft, cd, lF int32
	var fu, fv, ce, cf, a7, lG, fw, lH, aH, lI, lJ, lK, lL, lM, aI, lN int32
	var lO, lP, lQ, lR, lS, Z, fx, du, fy, fz, fA, lT, lU, lV, lW, lX int32
	var lY, lZ, fB, l1, l2, l3, l4, fC, fD, l5, dv, fE, dw, l6, fF, fG int32
	var cg, a8, dx, fH, l7, l8, l9, dy, ma, fI, mb, mc, md, me, dz, fJ int32
	var mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, aJ, mp, mq, mr, ms, mt int32
	var mu, dA, dB, fK, dC, R, S, T, dD, mv, mw, mx, fL, my, ch, ci int32
	var mz, mA, mB, aK, mC, mD, mE, au, mF, mG, fM, mH, mI, mJ, mK, mL int32
	var fN, mM, mN, cj, fO, mO, mP, mQ, mR, mS, mT, mU, fP, mV, mW, ck int32
	var mX, fQ, dE, mY, mZ, aL, m0, fR, m1, fS, m2, m3, m4, m5, m6, m7 int32
	var fT, m8, m9, na, fU, nb, fV, fW, cl, nc, nd, ne, cm, nf, ng, nh int32
	var dF, dG, dH, dI, dJ, ni, nj, cn, nk, nl, nm, dK, co, dL, dM, dN int32
	var dO, nn, no, np, nq, nr, ns, nt, nu, dP, nv, nw, nx, ny, nz, nA int32
	var nB, nC, fX, nD, nE, nF, nG, nH, nI, nJ, fY, nK, nL, nM, nN, nO int32
	var nP, nQ, af, ag, ah, ai, aj, ak, al, am, an, ab, U, ao, nR, nS int32
	var nT, cp, nU, nV, nW, a9, ba, nX, f, g, h, i, j, k, l, n int32
	var o, p, q, r, nY, nZ, n0, n1, n2, n3, V, n4, n5, n6 int32
	N = 0
	fZ = m.G1
	if fZ == 2 {
		goto s
	}
	aM = l0
	dQ = N
	cq = N
	D = N
	E = N
	F = N
	G = N
	H = N
	P = N
	dR = N
	I = N
t:
	gf = m.G1
	if gf == 2 {
		goto u
	}
	e = N
v:
	gm = m.G1
	if gm == 0 {
		goto w
	}
	bb = dQ
	d = dR
x:
	gs = m.G1
	if gs == 0 {
		goto y
	}
	cu = bb
	bd = cq
z:
	gy = m.G1
	d1 = 0
	if base.B2i32(gy == d1)|base.B2i32(e == d1) != 0 {
		goto A
	}
	cA = aM
B:
	g7 = m.G1
	if g7 == 0 {
		a9 = cA
		ba = d
		goto c
	}
	z = cA
	d7 = cu
	bf = bd
C:
	g8 = m.G1
	if g8 != 0 {
		goto D
	}
	bg = base.B2i32(z == 0)
E:
	g9 = m.G1
	if g9 == 0 {
		goto F
	}
	bi = bg
	cB = bf
G:
	ha = m.G1
	if bi != 0 {
		goto H
	}
	ea = 1
I:
	if ea != 0 {
		goto J
	}
K:
	hd = m.G1
	if hd == 0 {
		goto L
	}
	bj = bi
	c = cB
M:
	he = m.G1
	if he == 0 {
		goto N
	}
	aO = bj
O:
	hg = m.G1
	if aO != 0 {
		goto P
	}
	ed = 1
Q:
	if ed != 0 {
		goto R
	}
	c3 = z
	bX = aO
	bY = D
	bZ = E
	b0 = F
	b1 = G
	b2 = H
	b3 = P
	b4 = I
S:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(e == 20) != 0 {
		goto T
	}
U:
	ld = m.G1
	if ld == 0 {
		goto V
	}
	b5 = c3
W:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(e == 21) != 0 {
		goto X
	}
Y:
	lh = m.G1
	if lh == 0 {
		goto Z
	}
	ff = b5
	c8 = bX
	c9 = bY
	da = bZ
	db = b0
	dc = b1
	dd = b2
	de = b3
	df = b4
aa:
	li = m.G1
	if li == 0 {
		goto ab
	}
	b6 = ff
ac:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(e == 22) != 0 {
		goto ad
	}
ae:
	lm = m.G1
	if lm == 0 {
		goto af
	}
	aF = b6
	aW = c8
	aX = c
	aY = e
	aZ = c9
	a0 = da
	a1 = db
	a2 = dc
	a3 = dd
	a4 = de
	a5 = d
	a6 = df
d:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(aY == 23) != 0 {
		goto ag
	}
ah:
	lp = m.G1
	if lp == 0 {
		goto ai
	}
	J = aF
	dg = aW
	v = aX
	K = aY
	dh = aZ
	di = a0
	dj = a1
	dk = a2
	dl = a3
	A = a4
	B = a5
	dm = a6
i:
	lq = m.G1
	if lq == 0 {
		goto aj
	}
	fg = dh
	fh = di
	C = dj
	fi = dk
	L = dm
ak:
	dn = dg
	Y = fg
	do = fh
	aa = fi
	dp = dl
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(K == 24) != 0 {
		goto am
	}
an:
	fj = dn
	dq = do
	fk = dp
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = m.G1
	if lt == 0 {
		goto ap
	}
	b7 = fj
	b8 = fk
aq:
	lu = m.G1
	if lu == 0 {
		goto ar
	}
	b9 = b7
	ca = dq
	cb = b8
as:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(K == 25) != 0 {
		goto at
	}
	aG = ca
au:
	lz = m.G1
	if lz == 0 {
		goto av
	}
	fq = b9
	fr = cb
aw:
	dr = fq
	ae = aG
	ds = fr
ax:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(K == 26) != 0 {
		goto ay
	}
	at = dr
az:
	lE = m.G1
	if lE == 0 {
		goto aA
	}
	ft = at
	cd = ds
aB:
	lF = m.G1
	if lF == 0 {
		goto aC
	}
	ce = ft
	cf = Y
	a7 = aa
aD:
	lG = m.G1
	if a7 != 0 {
		goto aE
	}
	fw = 1
aF:
	if fw != 0 {
		goto aG
	}
aH:
	mu = m.G1
	if mu == 0 {
		goto aI
	}
	dC = ce
	R = cf
	S = ae
	T = a7
	dD = cd
aJ:
	mv = m.G1
	if mv == 0 {
		goto aK
	}
	ch = dC
	ci = dD
aL:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(K == 28) != 0 {
		goto aM
	}
	aK = ch
aN:
	mC = m.G1
	if mC == 0 {
		goto aO
	}
	au = ci
aP:
	mF = m.G1
	if mF|au != 0 {
		goto aQ
	}
	fW = 1
	cl = aK<<(uint(fW)%32) | fW
aR:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(K == 30) != 0 {
		goto aS
	}
	cm = cl
aT:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(K == 31) != 0 {
		goto aU
	}
aV:
	nh = m.G1
	if nh == 0 {
		dn = cm
		Y = R
		do = S
		aa = T
		dp = au
		goto al
	}
	dF = cm
	dG = R
	dH = S
	dI = T
	dJ = au
aW:
	ni = m.G1
	if ni == 0 {
		goto aX
	}
	cn = J
aY:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(K == 32) != 0 {
		goto aZ
	}
a0:
	nm = m.G1
	if nm == 0 {
		goto a1
	}
	dK = cn
	co = dF
	dL = dG
	dM = dH
	dN = dI
	dO = dJ
a2:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(K == 33) != 0 {
		goto a3
	}
a4:
	nQ = m.G1
	if nQ == 0 {
		goto a5
	}
	af = dK
	ag = co
	ah = v
	ai = K
	aj = dL
	ak = dM
	al = C
	am = dN
	an = dO
	ab = A
	U = B
	ao = L
b:
	nR = m.G1
	if nR == 0 {
		goto a6
	}
	cp = af
a7:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(ai == 34) != 0 {
		goto a8
	}
a9:
	nW = m.G1
	if nW == 0 {
		goto ba
	}
	a9 = cp
	ba = U
c:
	nX = m.G1
	if nX == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 44
	f3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(O)))
	f5 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(O)+24))
	ga = *(*int32)(unsafe.Add(a, uint32(O)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(O)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(O)+36))
	gd = *(*int32)(unsafe.Add(a, uint32(O)+40))
	ge = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aM = f4
	dQ = ge
	cq = f5
	D = f6
	E = f7
	F = f8
	G = f9
	H = ga
	P = gb
	dR = gc
	I = gd
	goto t
a:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = r
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 4
	n3 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = q
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 44
	m.StepsLeft = b
	return 0
u:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	e = gl
	goto v
w:
	gn = m.G0
	cr = 16
	dS = gn - cr
	m.G0 = dS
	gp = m.G0
	cs = gp - cr
	m.G0 = cs
	dT = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = dT
	gq = *(*int32)(unsafe.Add(a, uint32(dT+8)))
	m.StepsLeft = b - 1
	gr = Fn6862(m, gq)
	a = m.M
	b = m.StepsLeft
	m.G0 = cs + cr
	bb = base.B2i32(gr != 0)
	d = dS
	goto x
y:
	if bb != 0 {
		z = aM
		d7 = bb
		bf = cq
		goto C
	}
	gt = m.G0
	ct = gt - 16
	m.G0 = ct
	dU = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = dU
	gu = *(*int32)(unsafe.Add(a, uint32(dU+8)))
	m.StepsLeft = b - 1
	dV = Fn6879(m, gu)
	a = m.M
	b = m.StepsLeft
	if dV != 0 {
		goto bc
	}
	bc = 0
bd:
	m.G0 = ct + 16
	dW = 0
	dX = base.B2i32(bc&1 == dW)
	if dX == dW {
		goto be
	}
	m.StepsLeft = b - 1
	gx = Fn6218(m, bc)
	a = m.M
	b = m.StepsLeft
	dZ = dX
	d0 = gx
bf:
	cu = dZ
	bd = d0
	goto z
bc:
	gv = *(*int32)(unsafe.Add(a, uint32(dV+8)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+32)))
	bc = gw
	goto bd
be:
	dY = bc << 8
	dZ = dY
	d0 = dY | 14
	goto bf
A:
	aN = 0
	gz = m.G1
	if gz == 2 {
		goto bg
	}
	be = aM
	cv = bd
	cw = aN
	cx = aN
	cy = aN
	d2 = aN
bh:
	gK = m.G1
	if gK == 2 {
		goto bi
	}
	d3 = aN
bj:
	gR = m.G1
	if gR == 0 {
		goto bk
	}
	cz = d2
bl:
	gT = m.G1
	d4 = 0
	if base.B2i32(gT == d4)|base.B2i32(d3 == d4) != 0 {
		goto bm
	}
	d5 = be
bn:
	gW = m.G1
	if gW == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g6 = m.G1
	if g6 == 1 {
		f = aM
		g = cu
		h = bd
		i = D
		j = E
		k = F
		l = G
		n = H
		o = P
		p = d
		q = I
		r = 0
		goto a
	}
	cA = d6
	goto B
bg:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 24
	gD = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(av)))
	gF = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(av)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(av)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(av)+20))
	be = gE
	cv = gF
	cw = gG
	cx = gH
	cy = gI
	d2 = gJ
	goto bh
bp:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = be
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = cz
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	d6 = 0
	goto j
bi:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	d3 = gQ
	goto bj
bk:
	m.StepsLeft = b - 1
	gS = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	cz = gS
	goto bl
bm:
	m.StepsLeft = b - 1
	gU = Fn2118(m, be, cv, cw, cx, cy, cz)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto bp
	}
	d5 = gU
	goto bn
bo:
	d6 = d5
	goto j
D:
	bg = d7
	goto E
F:
	if bg != 0 {
		aF = z
		aW = bg
		aX = bf
		aY = e
		aZ = D
		a0 = E
		a1 = F
		a2 = G
		a3 = H
		a4 = P
		a5 = d
		a6 = I
		goto d
	}
	d8 = z & 3
	if d8 != 0 {
		aF = z
		aW = d8
		aX = bf
		aY = e
		aZ = D
		a0 = E
		a1 = F
		a2 = G
		a3 = H
		a4 = P
		a5 = d
		a6 = I
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	d9 = bh & 2048
	if d9 != 0 {
		aF = z
		aW = d9
		aX = bh
		aY = e
		aZ = D
		a0 = E
		a1 = F
		a2 = G
		a3 = H
		a4 = P
		a5 = d
		a6 = I
		goto d
	}
	bi = base.B2i32(bh&16415 != 16389)
	cB = bh
	goto G
H:
	ea = ha
	goto I
J:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(e == 1) != 0 {
		goto bq
	}
br:
	goto K
bq:
	m.StepsLeft = b - 1
	Fn5838(m, z)
	a = m.M
	b = m.StepsLeft
	eb = 1
	hc = m.G1
	if hc == eb {
		f = z
		g = bi
		h = cB
		i = D
		j = E
		k = F
		l = G
		n = H
		o = P
		p = d
		q = I
		r = eb
		goto a
	}
	goto br
L:
	ec = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bj = base.B2i32(ec == 0)
	c = ec
	goto M
N:
	if bj != 0 {
		ff = z
		c8 = bj
		c9 = D
		da = E
		db = F
		dc = G
		dd = H
		de = P
		df = I
		goto aa
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aO = base.B2i32(hf < 0)
	goto O
P:
	ed = hg
	goto Q
R:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(e == 2) != 0 {
		goto bs
	}
bt:
	hj = m.G1
	if hj == 0 {
		goto bu
	}
	cC = aO
bv:
	hl = m.G1
	if hl == 0 {
		goto bw
	}
	cD = cC
	aP = P
bx:
	ho = m.G1
	if aP != 0 {
		goto by
	}
	eg = 1
bz:
	if eg != 0 {
		goto bA
	}
	t = aP
bB:
	h0 = m.G1
	if h0 == 0 {
		goto bC
	}
	cL = cD
bD:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(e == 4) != 0 {
		goto bE
	}
	bn = cL
bF:
	h5 = m.G1
	if h5 == 0 {
		goto bG
	}
	es = bn
	s = E
	u = G
	x = H
	w = I
bH:
	y = z
	et = es
	eu = D
	bo = F
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = m.G1
	if h7 == 0 {
		goto bJ
	}
	bp = et
	bq = eu
bK:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(e == 5) != 0 {
		goto bL
	}
	W = bq
bM:
	ie = m.G1
	if ie != 0 {
		goto bN
	}
	br = base.B2i32(W <= 0)
bO:
	ig = m.G1
	if ig == 0 {
		goto bP
	}
	bt = br
	bu = bo
bQ:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(e == 6) != 0 {
		goto bR
	}
	aQ = bt
bS:
	in = m.G1
	if in == 0 {
		goto bT
	}
	ac = W
	ap = bu
bU:
	ip = m.G1
	if ip == 0 {
		goto bV
	}
	bv = aQ
bW:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 7) != 0 {
		goto bX
	}
	cM = bv
bY:
	it = m.G1
	if it == 0 {
		bL = cM
		aB = ac
		aC = ap
		goto k
	}
	bw = cM
bZ:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(e == 8) != 0 {
		goto b0
	}
	bz = bw
b1:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(e == 9) != 0 {
		goto b2
	}
	cO = bz
b3:
	i3 = m.G1
	if i3 == 0 {
		bL = cO
		aB = ac
		aC = ap
		goto k
	}
	cP = cO
	X = ac
	ay = ap
b4:
	i4 = m.G1
	if i4 == 0 {
		goto b5
	}
	cR = cP
	cS = X
	cT = ay
b6:
	i5 = m.G1
	if i5 == 0 {
		goto b7
	}
	eJ = cT
b8:
	bB = cR
	aq = cS
	aR = eJ
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = m.G1
	if i6 == 0 {
		goto ca
	}
	cU = bB
	aS = aq
	aT = aR
cb:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(e == 10) != 0 {
		goto cc
	}
	bD = cU
cd:
	je = m.G1
	if je == 0 {
		goto ce
	}
	eM = bD
cf:
	bE = eM
	ar = aS
	Q = aT
e:
	jf = m.G1
	if jf != 0 {
		goto cg
	}
	bF = d + 8
ch:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(e == 11) != 0 {
		goto ci
	}
	bG = bF
cj:
	jj = m.G1
	if jj == 0 {
		goto ck
	}
	bH = bG
cl:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 12) != 0 {
		goto cm
	}
	az = bH
cn:
	eN = 1
	jn = m.G1
	if jn != 0 {
		goto co
	}
	aU = base.B2i32(1073741823 < uint32(az))
cp:
	jo = m.G1
	if aU|jo == 0 {
		bK = az<<(uint(eN)%32) | eN
		goto cq
	}
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(e == 13) != 0 {
		goto cr
	}
	eX = az
cs:
	bK = eX
cq:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(e == 14) != 0 {
		goto ct
	}
	eY = bK
cu:
	bL = eY
	aB = aU
	aC = Q
k:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(e == 15) != 0 {
		goto cv
	}
cw:
	j0 = m.G1
	if j0 == 0 {
		goto cx
	}
	bM = y
	cX = bL
cy:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(e == 16) != 0 {
		goto cz
	}
cA:
	j4 = m.G1
	if j4 == 0 {
		goto cB
	}
	as = bM
	aV = cX
	aD = aB
	aE = aC
f:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 17) != 0 {
		goto cC
	}
	bN = aV
cD:
	j8 = m.G1
	if j8 == 0 {
		goto cE
	}
	cY = as
	bO = bN
	bP = aD
	bQ = s
	bR = aE
	bS = u
	bT = x
	bU = t
	bV = w
cF:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(e == 18) != 0 {
		goto cG
	}
cH:
	kE = m.G1
	if kE == 0 {
		goto cI
	}
	bW = cY
cJ:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(e == 19) != 0 {
		goto cK
	}
cL:
	kI = m.G1
	if kI == 0 {
		goto cM
	}
	c3 = bW
	bX = bO
	bY = bP
	bZ = bQ
	b0 = bR
	b1 = bS
	b2 = bT
	b3 = bU
	b4 = bV
	goto S
bs:
	m.StepsLeft = b - 1
	Fn3290(m, c)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		f = z
		g = aO
		h = c
		i = D
		j = E
		k = F
		l = G
		n = H
		o = P
		p = d
		q = I
		r = 2
		goto a
	}
	goto bt
bu:
	hk = *(*int32)(unsafe.Add(a, uint32(c+56)))
	cC = hk
	goto bv
bw:
	if cC == 0 {
		goto cN
	}
cO:
	ef = c + 68
	hn = *(*int32)(unsafe.Add(a, uint32(ef)))
	cD = ef
	aP = hn
	goto bx
cN:
	ee = *(*int32)(unsafe.Add(a, uint32(c+8)))
	hm = base.B2i32(ee < 0)
	if ee < 0 {
		cY = z
		bO = hm
		bP = D
		bQ = E
		bR = F
		bS = G
		bT = H
		bU = P
		bV = I
		goto cF
	}
	goto cO
by:
	eg = ho
	goto bz
bA:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 3) != 0 {
		goto cP
	}
	eq = aP
cQ:
	t = eq
	goto bB
cP:
	cE = 0
	hq = m.G1
	if hq == 2 {
		goto cR
	}
	ei = cE
	ej = cE
cS:
	hx = m.G1
	if hx == 2 {
		goto cT
	}
	ek = cE
cU:
	hE = m.G1
	if hE == 0 {
		goto cV
	}
	bk = ej
cW:
	hG = m.G1
	if hG == 0 {
		goto cX
	}
	cH = ei
	bl = bk
cY:
	hJ = m.G1
	em = 0
	if base.B2i32(hJ == em)|base.B2i32(ek == em) != 0 {
		goto cZ
	}
	cI = cH
c0:
	hM = m.G1
	if hM == 0 {
		goto c1
	}
	eo = bl
c2:
	bm = eo
g:
	hP = m.G1
	if hP == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hZ = m.G1
	if hZ == 1 {
		f = z
		g = cD
		h = c
		i = D
		j = E
		k = F
		l = G
		n = H
		o = aP
		p = d
		q = I
		r = 3
		goto a
	}
	eq = cJ
	goto cQ
cR:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 8
	hu = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(eh)))
	hw = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ei = hw
	ej = hv
	goto cS
c4:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = 0
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bl
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = cH
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 8
	cJ = 0
	goto h
cT:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	ek = hD
	goto cU
cV:
	hF = *(*int32)(unsafe.Add(a, _consts[41]))
	bk = hF
	goto cW
cX:
	if bk != 0 {
		bm = bk
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, _consts[42]))
	if !(0 <= cF) {
		cH = cF
		bl = 0
		goto cY
	}
	el = cF & 16777215
	hH = *(*int32)(unsafe.Add(a, _consts[43]))
	if el < hH {
		goto c5
	}
	cG = 0
c6:
	*(*int32)(unsafe.Add(a, _consts[41])) = cG
	cJ = cG
	goto h
c5:
	hI = *(*int32)(unsafe.Add(a, uint32(el<<4)+uint32(_consts[44])))
	cG = hI
	goto c6
cZ:
	m.StepsLeft = b - 1
	hK = Fn1889(m)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto c4
	}
	cI = hK
	goto c0
c1:
	if cI < 0 {
		bm = bl
		goto g
	}
	en = cI & 16777215
	hN = *(*int32)(unsafe.Add(a, _consts[43]))
	if hN <= en {
		bm = 0
		goto g
	}
	hO = *(*int32)(unsafe.Add(a, uint32(en<<4)+uint32(_consts[44])))
	eo = hO
	goto c2
c3:
	cJ = bm
	goto h
bC:
	er = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if er != 0 {
		J = z
		dg = er
		v = c
		K = e
		dh = D
		di = E
		dj = F
		dk = G
		dl = H
		A = t
		B = d
		dm = I
		goto i
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	cK = h1 & 16
	if cK != 0 {
		J = z
		dg = cK
		v = c
		K = e
		dh = D
		di = E
		dj = F
		dk = G
		dl = H
		A = t
		B = d
		dm = I
		goto i
	}
	cL = cK
	goto bD
bE:
	m.StepsLeft = b - 1
	h3 = Fn3308(m, c)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		f = z
		g = cL
		h = c
		i = D
		j = E
		k = F
		l = G
		n = H
		o = t
		p = d
		q = I
		r = 4
		goto a
	}
	bn = h3
	goto bF
bG:
	h6 = base.B2i32(bn < 0)
	if bn < 0 {
		a9 = z
		ba = d
		goto c
	}
	es = h6
	s = c + 56
	u = c + 52
	x = c + 96
	w = c + 48
	goto bH
bJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(w)))
	h9 = *(*int32)(unsafe.Add(a, uint32(u)))
	ev = h8 + h9
	ia = *(*int32)(unsafe.Add(a, uint32(s)))
	bp = ev
	bq = ev + ia
	goto bK
bL:
	m.StepsLeft = b - 1
	ic = Fn1884(m, bp, bq, t)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		f = y
		g = bp
		h = c
		i = bq
		j = s
		k = bo
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 5
		goto a
	}
	W = ic
	goto bM
bN:
	br = bp
	goto bO
bP:
	if br != 0 {
		cP = br
		X = W
		ay = bo
		goto b4
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	ih = base.B2i32(bs < W)
	if bs < W {
		as = y
		aV = bs
		aD = W
		aE = ih
		goto f
	}
	ii = *(*int32)(unsafe.Add(a, uint32(w)))
	ij = *(*int32)(unsafe.Add(a, uint32(u)))
	ew = ii + ij
	bt = ew + bs
	bu = ew
	goto bQ
bR:
	m.StepsLeft = b - 1
	il = Fn1886(m, bu, bt, 0, t)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		f = y
		g = bt
		h = c
		i = W
		j = s
		k = bu
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 6
		goto a
	}
	aQ = il
	goto bS
bT:
	io = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = io + W
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ex - W
	ac = base.B2i32(1073741823 < uint32(aQ))
	ap = ex
	goto bU
bV:
	if ac != 0 {
		bw = aQ
		goto bZ
	}
	ey = 1
	bv = aQ<<(uint(ey)%32) | ey
	goto bW
bX:
	m.StepsLeft = b - 1
	ir = Fn7050(m, bv)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		f = y
		g = bv
		h = c
		i = ac
		j = s
		k = ap
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 7
		goto a
	}
	cM = ir
	goto bY
b0:
	ez = 0
	iv = m.G1
	if iv == 2 {
		goto c7
	}
	bx = bw
	eB = ez
c8:
	iC = m.G1
	if iC == 2 {
		goto c9
	}
	eC = ez
da:
	iJ = m.G1
	if iJ == 0 {
		goto db
	}
	by = eB
dc:
	iL = m.G1
	eD = 0
	if base.B2i32(iL == eD)|base.B2i32(eC == eD) != 0 {
		goto dd
	}
	ax = by
de:
	iO = m.G1
	if iO == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iZ = m.G1
	if iZ == 1 {
		f = y
		g = bw
		h = c
		i = ac
		j = s
		k = ap
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 8
		goto a
	}
	bz = eH
	goto b1
c7:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 8
	iz = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(eA)))
	iB = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	bx = iA
	eB = iB
	goto c8
dg:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bx
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = by
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 8
	eH = 0
	goto l
c9:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	eC = iI
	goto da
db:
	iK = *(*int32)(unsafe.Add(a, _consts[2]))
	by = iK
	goto dc
dd:
	cN = 1
	m.StepsLeft = b - 1
	iM = Fn1529(m, by, cN, cN)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == cN {
		goto dg
	}
	ax = iM
	goto de
df:
	eE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if eE&16384 != 0 {
		goto dh
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = bx
	eF = 1
di:
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = eF
	eH = ax
	goto l
dh:
	*(*int32)(unsafe.Add(a, uint32(ax))) = eE&-16744449 | 32768
	eF = bx
	goto di
b2:
	m.StepsLeft = b - 1
	i1 = Fn7050(m, bz)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		f = y
		g = bz
		h = c
		i = ac
		j = s
		k = ap
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 9
		goto a
	}
	cO = i1
	goto b3
b5:
	if X == -1 {
		af = y
		ag = cP
		ah = c
		ai = e
		aj = X
		ak = s
		al = ay
		am = u
		an = x
		ab = t
		U = d
		ao = w
		goto b
	}
	eI = base.B2i32(-1 <= X)
	if -1 <= X {
		as = y
		aV = eI
		aD = X
		aE = ay
		goto f
	}
	if uint32(X) < 4294967287 {
		af = y
		ag = eI
		ah = c
		ai = e
		aj = X
		ak = s
		al = ay
		am = u
		an = x
		ab = t
		U = d
		ao = w
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	cQ = bA + (X ^ -1)
	if 8 < cQ {
		af = y
		ag = bA
		ah = c
		ai = e
		aj = cQ
		ak = s
		al = ay
		am = u
		an = x
		ab = t
		U = d
		ao = w
		goto b
	}
	cR = bA
	cS = cQ
	cT = base.B2i32(0 < bA)
	goto b6
b7:
	if cT != 0 {
		eJ = d + 8
		goto b8
	}
	bE = cR
	ar = cS
	Q = d + 8
	goto e
ca:
	if bB < aq {
		goto dj
	}
	ad = aq
dk:
	if ad != 0 {
		goto dl
	}
dm:
	i9 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i9 + ad
	ja = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ja - ad
	if aq <= 0 {
		bE = ad
		ar = aq
		Q = aR
		goto e
	}
	eK = ad + aR
	bC = aq - ad
	eL = base.B2i32(bC <= 0)
	if bC <= 0 {
		bE = eL
		ar = bC
		Q = eK
		goto e
	}
	cU = eL
	aS = bC
	aT = eK
	goto cb
dj:
	ad = bB
	goto dk
dl:
	i7 = *(*int32)(unsafe.Add(a, uint32(w)))
	i8 = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, aR, i7+i8, ad)
	goto dm
cc:
	m.StepsLeft = b - 1
	jc = Fn3308(m, c)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		f = y
		g = cU
		h = c
		i = aS
		j = s
		k = aT
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 10
		goto a
	}
	bD = jc
	goto cd
ce:
	if bD < 0 {
		af = y
		ag = bD
		ah = c
		ai = e
		aj = aS
		ak = s
		al = aT
		am = u
		an = x
		ab = t
		U = d
		ao = w
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 < cV {
		bB = cV
		aq = aS
		aR = aT
		goto b9
	}
	eM = cV
	goto cf
cg:
	bF = bE
	goto ch
ci:
	m.StepsLeft = b - 1
	jh = Fn1884(m, bF, Q, t)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		f = y
		g = bF
		h = c
		i = ar
		j = s
		k = Q
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 11
		goto a
	}
	bG = jh
	goto cj
ck:
	if bG <= 0 {
		af = y
		ag = bG
		ah = c
		ai = e
		aj = ar
		ak = s
		al = Q
		am = u
		an = x
		ab = t
		U = d
		ao = w
		goto b
	}
	bH = d + 8
	goto cl
cm:
	m.StepsLeft = b - 1
	jl = Fn1886(m, bH, Q, 0, t)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		f = y
		g = bH
		h = c
		i = ar
		j = s
		k = Q
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 12
		goto a
	}
	az = jl
	goto cn
co:
	aU = ar
	goto cp
cr:
	eO = 0
	jq = m.G1
	if jq == 2 {
		goto dn
	}
	bI = az
	eQ = eO
do:
	jx = m.G1
	if jx == 2 {
		goto dp
	}
	eR = eO
dq:
	jE = m.G1
	if jE == 0 {
		goto dr
	}
	bJ = eQ
ds:
	jG = m.G1
	eS = 0
	if base.B2i32(jG == eS)|base.B2i32(eR == eS) != 0 {
		goto dt
	}
	aA = bJ
du:
	jJ = m.G1
	if jJ == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jU = m.G1
	if jU == 1 {
		f = y
		g = az
		h = c
		i = aU
		j = s
		k = Q
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 13
		goto a
	}
	eX = eW
	goto cs
dn:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 8
	ju = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(eP)))
	jw = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	bI = jv
	eQ = jw
	goto do
dw:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = 0
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 4
	jQ = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bI
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = bJ
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 8
	eW = 0
	goto m
dp:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	eR = jD
	goto dq
dr:
	jF = *(*int32)(unsafe.Add(a, _consts[2]))
	bJ = jF
	goto ds
dt:
	cW = 1
	m.StepsLeft = b - 1
	jH = Fn1529(m, bJ, cW, cW)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == cW {
		goto dw
	}
	aA = jH
	goto du
dv:
	eT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if eT&16384 != 0 {
		goto dx
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = bI
	eU = 1
dy:
	*(*int32)(unsafe.Add(a, uint32(aA+12))) = eU
	eW = aA
	goto m
dx:
	*(*int32)(unsafe.Add(a, uint32(aA))) = eT&-16744449 | 32768
	eU = bI
	goto dy
ct:
	m.StepsLeft = b - 1
	jW = Fn7050(m, bK)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		f = y
		g = bK
		h = c
		i = aU
		j = s
		k = Q
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 14
		goto a
	}
	eY = jW
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn3290(m, c)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		f = y
		g = bL
		h = c
		i = aB
		j = s
		k = aC
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 15
		goto a
	}
	goto cw
cx:
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	e0 = base.B2i32(eZ == 0)
	if eZ == 0 {
		as = y
		aV = e0
		aD = aB
		aE = aC
		goto f
	}
	j1 = *(*int32)(unsafe.Add(a, _consts[45]))
	bM = j1
	cX = e0
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn2269(m, bM, 16897196, 0)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		f = bM
		g = cX
		h = c
		i = aB
		j = s
		k = aC
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 16
		goto a
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	m.StepsLeft = b - 1
	j6 = Fn3308(m, c)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		f = as
		g = aV
		h = c
		i = aD
		j = s
		k = aE
		l = u
		n = x
		o = t
		p = d
		q = w
		r = 17
		goto a
	}
	bN = j6
	goto cD
cE:
	j9 = base.B2i32(bN < 0)
	if bN < 0 {
		a9 = as
		ba = d
		goto c
	}
	y = as
	et = j9
	eu = aD
	bo = aE
	goto bI
cG:
	cZ = 0
	kb = m.G1
	if kb == 2 {
		goto dz
	}
	e2 = cZ
	e3 = cZ
dA:
	ki = m.G1
	if ki == 2 {
		goto dB
	}
	e4 = cZ
dC:
	kp = m.G1
	if kp == 0 {
		goto dD
	}
	c1 = e2
	c2 = e3
dE:
	kr = m.G1
	e6 = 0
	if base.B2i32(kr == e6)|base.B2i32(e4 == e6) != 0 {
		goto dF
	}
dG:
	kt = m.G1
	if kt == 0 {
		goto dH
	}
n:
	kD = m.G1
	if kD == 1 {
		f = cY
		g = bO
		h = c
		i = bP
		j = bQ
		k = bR
		l = bS
		n = bT
		o = bU
		p = d
		q = bV
		r = 18
		goto a
	}
	goto cH
dz:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 8
	kf = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = *(*int32)(unsafe.Add(a, uint32(e1)))
	kh = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	e2 = kh
	e3 = kg
	goto dA
dI:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = 0
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = c2
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = c1
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 8
	goto n
dB:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	e4 = ko
	goto dC
dD:
	kq = m.G0
	c0 = kq - 16
	m.G0 = c0
	e5 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = e5
	c1 = e5
	c2 = c0
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn6360(m, c1)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		goto dI
	}
	goto dG
dH:
	m.G0 = c2 + 16
	goto n
cI:
	kF = *(*int32)(unsafe.Add(a, _consts[45]))
	bW = kF
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn2269(m, bW, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		f = bW
		g = bO
		h = c
		i = bP
		j = bQ
		k = bR
		l = bS
		n = bT
		o = bU
		p = d
		q = bV
		r = 19
		goto a
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	c4 = 0
	kK = m.G1
	if kK == 2 {
		goto dJ
	}
	e9 = c4
	fa = c4
dK:
	kR = m.G1
	if kR == 2 {
		goto dL
	}
	fb = c4
dM:
	kY = m.G1
	if kY == 0 {
		goto dN
	}
	c6 = e9
	c7 = fa
dO:
	k0 = m.G1
	fd = 0
	if base.B2i32(k0 == fd)|base.B2i32(fb == fd) != 0 {
		goto dP
	}
dQ:
	k2 = m.G1
	if k2 == 0 {
		goto dR
	}
o:
	lc = m.G1
	if lc == 1 {
		f = c3
		g = bX
		h = c
		i = bY
		j = bZ
		k = b0
		l = b1
		n = b2
		o = b3
		p = d
		q = b4
		r = 20
		goto a
	}
	goto U
dJ:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 8
	kO = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(kO)))
	kP = *(*int32)(unsafe.Add(a, uint32(e8)))
	kQ = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	e9 = kQ
	fa = kP
	goto dK
dS:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = 0
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = c7
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = c6
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 8
	goto o
dL:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	fb = kX
	goto dM
dN:
	kZ = m.G0
	c5 = kZ - 16
	m.G0 = c5
	fc = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = fc
	c6 = fc
	c7 = c5
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn6360(m, c6)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		goto dS
	}
	goto dQ
dR:
	m.G0 = c7 + 16
	goto o
V:
	le = *(*int32)(unsafe.Add(a, _consts[45]))
	b5 = le
	goto W
X:
	m.StepsLeft = b - 1
	Fn2269(m, b5, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		f = b5
		g = bX
		h = c
		i = bY
		j = bZ
		k = b0
		l = b1
		n = b2
		o = b3
		p = d
		q = b4
		r = 21
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	lj = *(*int32)(unsafe.Add(a, _consts[45]))
	b6 = lj
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2269(m, b6, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		f = b6
		g = c8
		h = c
		i = c9
		j = da
		k = db
		l = dc
		n = dd
		o = de
		p = d
		q = df
		r = 22
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn2379(m, aF)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		f = aF
		g = aW
		h = aX
		i = aZ
		j = a0
		k = a1
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 23
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	fg = v + 96
	fh = 1
	C = v + 88
	fi = v + 92
	L = v + 100
	goto ak
am:
	m.StepsLeft = b - 1
	Fn3320(m, v, 0)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		f = J
		g = dn
		h = v
		i = Y
		j = do
		k = C
		l = aa
		n = dp
		o = A
		p = B
		q = L
		r = 24
		goto a
	}
	goto an
ap:
	fl = *(*int32)(unsafe.Add(a, uint32(Y)))
	b7 = fl
	b8 = base.B2i32(fl == 0)
	goto aq
ar:
	if b8 != 0 {
		dr = b7
		ae = dq
		ds = b8
		goto ax
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aa)))
	lv = *(*int32)(unsafe.Add(a, uint32(C)))
	fn = fm + lv
	b9 = fn + b7
	ca = fn
	cb = fm
	goto as
at:
	m.StepsLeft = b - 1
	lx = Fn1884(m, ca, b9, A)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		f = J
		g = b9
		h = v
		i = Y
		j = ca
		k = C
		l = aa
		n = cb
		o = A
		p = B
		q = L
		r = 25
		goto a
	}
	aG = lx
	goto au
av:
	lA = base.B2i32(-2 < aG)
	if -2 < aG {
		dC = lA
		R = Y
		S = aG
		T = aa
		dD = cb
		goto aJ
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)))
	fp = base.B2i32(cc == fo)
	if cc == fo {
		dF = fp
		dG = Y
		dH = aG
		dI = aa
		dJ = cc
		goto aW
	}
	fq = fp
	fr = cc
	goto aw
ay:
	m.StepsLeft = b - 1
	lC = Fn3309(m, v, 262144)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		f = J
		g = dr
		h = v
		i = Y
		j = ae
		k = C
		l = aa
		n = ds
		o = A
		p = B
		q = L
		r = 26
		goto a
	}
	at = lC
	goto az
aA:
	dt = base.B2i32(at&-5 != 2)
	if at&-5 != 2 {
		dK = J
		co = at
		dL = Y
		dM = ae
		dN = aa
		dO = dt
		goto a2
	}
	fs = base.B2i32(at != 2)
	if at != 2 {
		fj = fs
		dq = ae
		fk = dt
		goto ao
	}
	ft = fs
	cd = dt
	goto aB
aC:
	fu = v + 84
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	ce = fu
	cf = fv
	a7 = base.B2i32(fv == 0)
	goto aD
aE:
	fw = lG
	goto aF
aG:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(K == 27) != 0 {
		goto dT
	}
dU:
	mt = m.G1
	if mt == 0 {
		goto dV
	}
dW:
	goto aH
dT:
	aH = 0
	lI = m.G1
	if lI == 2 {
		goto dX
	}
	Z = cf
	fx = aH
	du = aH
	fy = aH
	fz = aH
	fA = aH
dY:
	lT = m.G1
	if lT == 2 {
		goto dZ
	}
	fB = aH
d0:
	l1 = m.G1
	if l1 == 0 {
		goto d1
	}
	dv = fx
	fE = du
	dw = fA
d2:
	l6 = m.G1
	if l6 == 0 {
		goto d3
	}
	fF = dv
	fG = fE
	cg = fz
d4:
	a8 = fF
	dx = fG
	fH = fy
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l7 = m.G1
	if l7 == 0 {
		goto d6
	}
	dy = fH
d7:
	ma = m.G1
	fI = 0
	if base.B2i32(ma == fI)|base.B2i32(fB == fI) != 0 {
		goto d8
	}
d9:
	mc = m.G1
	if mc == 0 {
		goto ea
	}
p:
	mg = m.G1
	if mg == 0 {
		goto eb
	}
q:
	ms = m.G1
	if ms == 1 {
		f = J
		g = ce
		h = v
		i = cf
		j = ae
		k = C
		l = a7
		n = cd
		o = A
		p = B
		q = L
		r = 27
		goto a
	}
	goto dU
dX:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 24
	lM = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(aI)))
	lO = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	lQ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	lS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Z = lN
	fx = lS
	du = lO
	fy = lP
	fz = lQ
	fA = lR
	goto dY
ec:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = 0
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Z
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = dw
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 24
	goto q
dZ:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 4
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	fB = lZ
	goto d0
d1:
	l2 = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if l2 != 0 {
		goto ed
	}
	fC = du
ee:
	fD = Z + 60
	l5 = *(*int32)(unsafe.Add(a, uint32(fD)))
	dv = base.B2i32(l5 <= 0)
	fE = fC
	dw = fD
	goto d2
ed:
	l3 = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	l4 = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	m.StepsLeft = b - 1
	Fn2888(m, l3)
	a = m.M
	b = m.StepsLeft
	fC = l4
	goto ee
d3:
	if dv != 0 {
		goto p
	}
	fF = 16
	fG = 0
	cg = Z + 48
	goto d4
d6:
	l8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8+a8-16)))
	dy = l9
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn6615(m, dy)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		goto ec
	}
	goto d9
ea:
	md = *(*int32)(unsafe.Add(a, uint32(cg)))
	me = *(*int32)(unsafe.Add(a, uint32(md+a8-12)))
	m.StepsLeft = b - 1
	Fn2888(m, me)
	a = m.M
	b = m.StepsLeft
	dz = dx + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(dw)))
	mf = base.B2i32(dz < fJ)
	if dz < fJ {
		a8 = a8 + 24
		dx = dz
		fH = mf
		goto d5
	}
	goto p
eb:
	mh = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	m.StepsLeft = b - 1
	Fn2888(m, mh)
	a = m.M
	b = m.StepsLeft
	mi = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	m.StepsLeft = b - 1
	Fn2888(m, mi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, Z)
	a = m.M
	b = m.StepsLeft
	goto q
dV:
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	goto dW
aI:
	dA = v + 88
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if dB != 0 {
		goto ef
	}
eg:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(v+100))) = fK
	*(*int64)(unsafe.Add(a, uint32(v+92))) = 0
	if fK < ae {
		a9 = J
		ba = B
		goto c
	}
	af = J
	ag = dA
	ah = v
	ai = K
	aj = dB
	ak = ae
	al = C
	am = a7
	an = cd
	ab = A
	U = B
	ao = L
	goto b
ef:
	m.StepsLeft = b - 1
	Fn2888(m, dB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	goto eg
aK:
	if S == -1 {
		af = J
		ag = dC
		ah = v
		ai = K
		aj = R
		ak = S
		al = C
		am = T
		an = dD
		ab = A
		U = B
		ao = L
		goto b
	}
	mw = *(*int32)(unsafe.Add(a, uint32(C)))
	mx = *(*int32)(unsafe.Add(a, uint32(T)))
	fL = mw + mx
	my = *(*int32)(unsafe.Add(a, uint32(R)))
	ch = fL
	ci = fL + my
	goto aL
aM:
	m.StepsLeft = b - 1
	mA = Fn1886(m, ch, ci, 0, A)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		f = J
		g = ch
		h = v
		i = R
		j = S
		k = C
		l = T
		n = ci
		o = A
		p = B
		q = L
		r = 28
		goto a
	}
	aK = mA
	goto aN
aO:
	mD = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S + mD
	mE = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = mE - S
	au = base.B2i32(1073741823 < uint32(aK))
	goto aP
aQ:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(K == 29) != 0 {
		goto eh
	}
	fV = aK
ei:
	cl = fV
	goto aR
eh:
	fM = 0
	mH = m.G1
	if mH == 2 {
		goto ej
	}
	cj = aK
	fO = fM
ek:
	mO = m.G1
	if mO == 2 {
		goto el
	}
	fP = fM
em:
	mV = m.G1
	if mV == 0 {
		goto en
	}
	ck = fO
eo:
	mX = m.G1
	fQ = 0
	if base.B2i32(mX == fQ)|base.B2i32(fP == fQ) != 0 {
		goto ep
	}
	aL = ck
eq:
	m0 = m.G1
	if m0 == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	nb = m.G1
	if nb == 1 {
		f = J
		g = aK
		h = v
		i = R
		j = S
		k = C
		l = T
		n = au
		o = A
		p = B
		q = L
		r = 29
		goto a
	}
	fV = fU
	goto ei
ej:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 8
	mL = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = *(*int32)(unsafe.Add(a, uint32(fN)))
	mN = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	cj = mM
	fO = mN
	goto ek
es:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = 0
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 4
	m7 = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = cj
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = ck
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 8
	fU = 0
	goto r
el:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	fP = mU
	goto em
en:
	mW = *(*int32)(unsafe.Add(a, _consts[2]))
	ck = mW
	goto eo
ep:
	dE = 1
	m.StepsLeft = b - 1
	mY = Fn1529(m, ck, dE, dE)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == dE {
		goto es
	}
	aL = mY
	goto eq
er:
	fR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fR&16384 != 0 {
		goto et
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = cj
	fS = 1
eu:
	*(*int32)(unsafe.Add(a, uint32(aL+12))) = fS
	fU = aL
	goto r
et:
	*(*int32)(unsafe.Add(a, uint32(aL))) = fR&-16744449 | 32768
	fS = cj
	goto eu
aS:
	m.StepsLeft = b - 1
	nd = Fn7050(m, cl)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		f = J
		g = cl
		h = v
		i = R
		j = S
		k = C
		l = T
		n = au
		o = A
		p = B
		q = L
		r = 30
		goto a
	}
	cm = nd
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3290(m, v)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		f = J
		g = cm
		h = v
		i = R
		j = S
		k = C
		l = T
		n = au
		o = A
		p = B
		q = L
		r = 31
		goto a
	}
	goto aV
aX:
	nj = *(*int32)(unsafe.Add(a, _consts[45]))
	cn = nj
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2269(m, cn, 16817563, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f = cn
		g = dF
		h = v
		i = dG
		j = dH
		k = C
		l = dI
		n = dJ
		o = A
		p = B
		q = L
		r = 32
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	no = m.G1
	if no == 2 {
		goto ev
	}
	dP = co
ew:
	nv = m.G1
	nw = m.G1
	if nw == 2 {
		goto ex
	}
	fX = 0
ey:
	if base.B2i32(nv == 0)|base.B2i32(fX == 0) != 0 {
		goto ez
	}
eA:
	nE = m.G1
	if nE == 0 {
		goto eB
	}
eC:
	nP = m.G1
	if nP == 1 {
		f = dK
		g = co
		h = v
		i = dL
		j = dM
		k = C
		l = dN
		n = dO
		o = A
		p = B
		q = L
		r = 33
		goto a
	}
	goto a4
ev:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 4
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	dP = nu
	goto ew
eD:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = 0
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	fY = 4
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + fY
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = dP
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + fY
	goto eC
ex:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 4
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	fX = nC
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn2410(m, dP, 6, 10)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		goto eD
	}
	goto eA
eB:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	nS = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	*(*int32)(unsafe.Add(a, uint32(U))) = nS
	nT = *(*int32)(unsafe.Add(a, _consts[14]))
	cp = nT
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn2269(m, cp, 16806548, U)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		f = cp
		g = ag
		h = ah
		i = aj
		j = ak
		k = al
		l = am
		n = an
		o = ab
		p = U
		q = ao
		r = 34
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.G0 = ba + 16
	m.StepsLeft = b
	return a9
}
func Fn3878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	gb = Fn3901(m, z, A, g)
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
	gy = Fn3691(m, z, d, e, 16, cQ, br)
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
	Fn3878(m, z, bv, x, f, B, g, 0)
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
	gN = Fn3691(m, z, d, e, 45, eg, bz)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if cZ != 0 {
		al = cZ
		goto e
	}
	c0 = cZ
	goto aa
ab:
	m.StepsLeft = b - 1
	gS = Fn6212(m, 16779295, 19)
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
	*(*int32)(unsafe.Add(a, _consts[47])) = bA
	al = bA
	goto e
af:
	c1 = *(*int32)(unsafe.Add(a, _consts[48]))
	if c1 != 0 {
		al = c1
		goto e
	}
	c2 = c1
	goto ag
ah:
	m.StepsLeft = b - 1
	gX = Fn6212(m, 16863291, 14)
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
	*(*int32)(unsafe.Add(a, _consts[48])) = c3
	goto ak
al:
	ei = 0
	m.StepsLeft = b - 1
	g1 = Fn3729(m, z, d, e, al, 3, ei, 33, ei)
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
	g7 = Fn3691(m, z, d, e, 16, el, bF)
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
	Fn3744(m, z, X, Z, x, f, 0, B, g)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if c6 != 0 {
		ap = c6
		goto f
	}
	c7 = c6
	goto aC
aD:
	m.StepsLeft = b - 1
	hf = Fn6212(m, 16779295, 19)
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
	*(*int32)(unsafe.Add(a, _consts[49])) = bG
	ap = bG
	goto f
aH:
	c8 = *(*int32)(unsafe.Add(a, _consts[50]))
	if c8 != 0 {
		ap = c8
		goto f
	}
	c9 = c8
	goto aI
aJ:
	m.StepsLeft = b - 1
	hk = Fn6212(m, 16863291, 14)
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
	*(*int32)(unsafe.Add(a, _consts[50])) = da
	goto aM
aN:
	en = 0
	m.StepsLeft = b - 1
	ho = Fn3729(m, z, d, e, ap, 3, en, 33, en)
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
	Fn3744(m, z, aN, bH, x, f, 0, B, g)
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
	Fn3718(m, z, aa, aq, 0, g)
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
	hB = Fn3691(m, z, d, e, 16, et, bI)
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
	hJ = Fn3729(m, z, d, e, 133, eA, eB, 33, eB)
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
	Fn4905(m, bP)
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
	il = Fn3691(m, z, d, e, 7, eN, bQ)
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
	io = *(*int32)(unsafe.Add(a, _consts[51]))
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
	ir = Fn6212(m, 16863274, 16)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = dj
	goto cX
bs:
	eQ = 0
	m.StepsLeft = b - 1
	iv = Fn3729(m, z, d, e, bT, 5, eQ, 33, eQ)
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
	iC = Fn3691(m, z, d, e, 16, eT, bV)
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
	iH = *(*int32)(unsafe.Add(a, _consts[52]))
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
	iK = Fn6212(m, 16779295, 19)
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
	*(*int32)(unsafe.Add(a, _consts[52])) = dl
	goto c3
bI:
	e0 = 0
	m.StepsLeft = b - 1
	iO = Fn3729(m, z, d, e, b0, 3, e0, 33, e0)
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
	iT = Fn3691(m, z, d, e, 16, e5, c)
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
	b6 = 18647224
	b7 = 16863291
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
	jh = Fn8120(m, b7)
	a = m.M
	b = m.StepsLeft
	b9 = jh
	goto dd
de:
	m.StepsLeft = b - 1
	jj = Fn6212(m, b7, b9)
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
	jy = Fn3729(m, z, d, e, ca, 3, fh, 33, fh)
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
	jP = Fn3691(m, z, ae, dz, 7, fF, dy)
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
func Fn4770(m *base.Module, l0 int32) int32 {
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
	f2 = base.B2i32(a2 == 17995360)
	if a2 == 17995360 {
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
	Fn2295(m, bP, 17995360)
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
	ks = Fn6901(m, bW, bV)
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
	kO = *(*int32)(unsafe.Add(a, _consts[53]))
	bY = kO
	bZ = gk
	goto dJ
dK:
	if bY == 0 {
		goto dQ
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[54]))
	if kQ == 0 {
		eg = bY
		goto E
	}
	gl = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gl
	b0 = gl
	goto dL
dQ:
	eg = 18634480
	goto E
dM:
	m.StepsLeft = b - 1
	kS = Fn7137(m, b0)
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
	lc = Fn5738(m, a4, b3, a3)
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
	lH = *(*int32)(unsafe.Add(a, _consts[53]))
	ch = lH
	ci = gK
	goto dZ
d0:
	if ch == 0 {
		goto d6
	}
	lJ = *(*int32)(unsafe.Add(a, _consts[54]))
	if lJ == 0 {
		ep = ch
		goto H
	}
	gL = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = gL
	cj = gL
	goto d1
d6:
	ep = 18634480
	goto H
d2:
	m.StepsLeft = b - 1
	lL = Fn7137(m, cj)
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
	l6 = Fn5738(m, a9, cm, a8)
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
	my = *(*int32)(unsafe.Add(a, _consts[55]))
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
	mB = Fn6212(m, 16888719, 17)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = ey
	goto en
eh:
	m.StepsLeft = b - 1
	mF = Fn6761(m, cu, ez)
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
	mT = Fn4784(m, aj, ao)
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
	ng = *(*int32)(unsafe.Add(a, _consts[53]))
	cx = ng
	cy = hj
	goto ew
ex:
	if cx == 0 {
		goto eD
	}
	ni = *(*int32)(unsafe.Add(a, _consts[54]))
	if ni == 0 {
		eD = cx
		goto M
	}
	hk = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = hk
	cz = hk
	goto ey
eD:
	eD = 18634480
	goto M
ez:
	m.StepsLeft = b - 1
	nk = Fn7137(m, cz)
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
	nE = Fn5738(m, be, cC, bd)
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
	n7 = *(*int32)(unsafe.Add(a, _consts[53]))
	cO = n7
	cP = hI
	goto eP
eQ:
	if cO == 0 {
		goto eW
	}
	n9 = *(*int32)(unsafe.Add(a, _consts[54]))
	if n9 == 0 {
		eK = cO
		goto P
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = hJ
	cQ = hJ
	goto eR
eW:
	eK = 18634480
	goto P
eS:
	m.StepsLeft = b - 1
	ob = Fn7137(m, cQ)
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
	ow = Fn5738(m, bk, cT, bj)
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
	oV = *(*int32)(unsafe.Add(a, _consts[53]))
	c0 = oV
	c1 = h2
	goto e5
e6:
	if c0 == 0 {
		goto fc
	}
	oX = *(*int32)(unsafe.Add(a, _consts[54]))
	if oX == 0 {
		eP = c0
		goto S
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = h3
	c2 = h3
	goto e7
fc:
	eP = 18634480
	goto S
e8:
	m.StepsLeft = b - 1
	oZ = Fn7137(m, c2)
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
	pj = Fn5738(m, bn, c5, bm)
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
	pQ = Fn6881(m, eY)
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
	Fn2289(m, 16863072, iq)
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
	qq = Fn6892(m, e3, dm, ix)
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
	q4 = Fn3033(m, fa, dt, fc)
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
	rD = Fn6905(m, W, ff)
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
	r8 = Fn6892(m, fh, dA, iY)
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
	sq = Fn6977(m, dF, d)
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
	sQ = *(*int32)(unsafe.Add(a, _consts[53]))
	dL = sQ
	dM = jl
	goto gp
gq:
	if dL == 0 {
		goto gw
	}
	sS = *(*int32)(unsafe.Add(a, _consts[54]))
	if sS == 0 {
		fq = dL
		goto ac
	}
	jm = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = jm
	dN = jm
	goto gr
gw:
	fq = 18634480
	goto ac
gs:
	m.StepsLeft = b - 1
	sU = Fn7137(m, dN)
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
	te = Fn5738(m, bv, dQ, bu)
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
	Fn2296(m, c, 16871837)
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
		bK = 18650180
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
	jC = 18651740
gE:
	bK = jC
	goto h
gC:
	bK = 18650176
	goto h
gB:
	bK = 18650172
	goto h
gD:
	jC = 18650108
	goto gE
ag:
	switch c {
	case 0:
		bL = 18650180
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
	jD = 18651740
gI:
	bL = jD
	goto g
gG:
	bL = 18650176
	goto g
gF:
	bL = 18650172
	goto g
gH:
	jD = 18650108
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
	tw = Fn4716(m, bI, fU, fT, fS, d2, fR, jI, jI)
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
func Fn4785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
		bc = 18650180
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
	eZ = 18651740
cT:
	bc = eZ
	goto f
cR:
	bc = 18650176
	goto f
cQ:
	bc = 18650172
	goto f
cS:
	eZ = 18650108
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
	iZ = *(*int32)(unsafe.Add(a, _consts[55]))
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
	i2 = Fn6212(m, 16888719, 17)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = dQ
	goto da
c4:
	m.StepsLeft = b - 1
	i6 = Fn6761(m, b3, dR)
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
	jo = Fn4349(m, T, d)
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
	Fn2269(m, b6, 16958723, G)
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
	jN = Fn6944(m, ca, fs)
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
	kk = Fn6944(m, cd, fA)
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
	kV = *(*int32)(unsafe.Add(a, _consts[55]))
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
	kY = Fn6212(m, 16888719, 17)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = dY
	goto dS
dM:
	m.StepsLeft = b - 1
	k2 = Fn6761(m, cg, dZ)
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
	lA = *(*int32)(unsafe.Add(a, _consts[53]))
	ch = lA
	ci = f0
	goto d4
d5:
	if ch == 0 {
		goto eb
	}
	lC = *(*int32)(unsafe.Add(a, _consts[54]))
	if lC == 0 {
		d3 = ch
		goto G
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = f1
	cj = f1
	goto d6
eb:
	d3 = 18634480
	goto G
d7:
	m.StepsLeft = b - 1
	lE = Fn7137(m, cj)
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
	lZ = Fn5738(m, bh, cm, bi)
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
	mw = *(*int32)(unsafe.Add(a, _consts[53]))
	cw = mw
	cx = gt
	goto ek
el:
	if cw == 0 {
		goto er
	}
	my = *(*int32)(unsafe.Add(a, _consts[54]))
	if my == 0 {
		ed = cw
		goto J
	}
	gu = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = gu
	cy = gu
	goto em
er:
	ed = 18634480
	goto J
en:
	m.StepsLeft = b - 1
	mA = Fn7137(m, cy)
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
	mU = Fn5738(m, bl, cB, bm)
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
	nt = *(*int32)(unsafe.Add(a, _consts[53]))
	cO = nt
	cP = gT
	goto eA
eB:
	if cO == 0 {
		goto eH
	}
	nv = *(*int32)(unsafe.Add(a, _consts[54]))
	if nv == 0 {
		er = cO
		goto M
	}
	gU = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = gU
	cQ = gU
	goto eC
eH:
	er = 18634480
	goto M
eD:
	m.StepsLeft = b - 1
	nx = Fn7137(m, cQ)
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
	nR = Fn5738(m, bt, cT, bu)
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
	oo = *(*int32)(unsafe.Add(a, _consts[53]))
	c3 = oo
	c4 = hk
	goto eQ
eR:
	if c3 == 0 {
		goto eX
	}
	oq = *(*int32)(unsafe.Add(a, _consts[54]))
	if oq == 0 {
		ey = c3
		goto P
	}
	hl = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = hl
	c5 = hl
	goto eS
eX:
	ey = 18634480
	goto P
eT:
	m.StepsLeft = b - 1
	os = Fn7137(m, c5)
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
	oM = Fn5738(m, c8, bA, bz)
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
	pB = *(*int32)(unsafe.Add(a, _consts[53]))
	di = pB
	dj = hO
	goto fL
fM:
	if di == 0 {
		goto fS
	}
	pD = *(*int32)(unsafe.Add(a, _consts[54]))
	if pD == 0 {
		eE = di
		goto U
	}
	hP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = hP
	dk = hP
	goto fN
fS:
	eE = 18634480
	goto U
fO:
	m.StepsLeft = b - 1
	pF = Fn7137(m, dk)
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
	pZ = Fn5738(m, bM, dm, bN)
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
	p7 = Fn4350(m, S, dw)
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
	Fn2269(m, dx, 16878239, 0)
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
	Fn2269(m, eH, 16878239, 0)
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
	qw = Fn1703(m, d, D)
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
	Fn2269(m, dE, 16794523, 0)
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
	qD = Fn4784(m, D, C)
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
	qH = Fn1703(m, C, D)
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
	qZ = Fn6905(m, dG, eQ)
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
	rf = Fn6903(m, X, eR, Y)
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
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	kC = Fn6862(m, kB)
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
	kZ = Fn4370(m, ar, 8, 16842449, 3409)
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
	lh = Fn4368(m, bM, 5, 16845228, 3377)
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
	ln = Fn6111(m, bN)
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
	Fn2381(m, c)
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
	lM = *(*int32)(unsafe.Add(a, _consts[26]))
	ep = lM
	goto dw
dx:
	gp = 0
	m.StepsLeft = b - 1
	Fn2269(m, ep, 16879519, gp)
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
	Fn5838(m, aA)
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
	Fn2379(m, aA)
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
	mE = Fn6113(m, ac, c, gz, gA, gz)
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
	nx = Fn5895(m, bY, bZ, bX)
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
	Fn2269(m, eH, 16886353, 0)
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
	nZ = Fn7050(m, aU)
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
	n5 = Fn6899(m, T, 3473, hm, hm)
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
	ob = Fn5896(m, c, G, b3)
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
	Fn5882(m, aV, c)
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
	og = Fn3034(m, B, aV)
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
	om = Fn6899(m, U, 3473, ht, ht)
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
		be = 18650180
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
	hB = 18651740
eM:
	be = hB
	goto g
eK:
	be = 18650176
	goto g
eJ:
	be = 18650172
	goto g
eL:
	hB = 18650108
	goto eM
eC:
	m.StepsLeft = b - 1
	oK = Fn6712(m, b4)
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
	oO = Fn5723(m, 16912610, aW)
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
	Fn5838(m, c)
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
	pA = Fn5261(m, bi, ce, cg, bj, ci, ch)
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
	pF = Fn5261(m, cj, ce, cg, bj, e6, e7)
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
	qb = Fn1843(m, bl)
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
	qe = Fn1843(m, cm)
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
	qh = Fn1876(m, bl, cm, cp, fc)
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
	qy = Fn1843(m, c)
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
	qB = *(*int32)(unsafe.Add(a, _consts[43]))
	if qB <= h8 {
		fg = 0
		goto R
	}
	qC = *(*int32)(unsafe.Add(a, uint32(h8<<4)+uint32(_consts[44])))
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
	qH = Fn5814(m, a0, E, ao)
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
	qL = Fn5814(m, bm, cw, ao)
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
	qS = Fn1843(m, L)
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
	qV = *(*int32)(unsafe.Add(a, _consts[43]))
	if qV <= ih {
		fi = 0
		goto S
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ih<<4)+uint32(_consts[44])))
	fi = qW
S:
	ii = fi
	goto bW
bY:
	m.StepsLeft = b - 1
	Fn5838(m, c)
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
	rg = Fn1872(m, bo, im)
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
	rm = Fn1872(m, cE, fl)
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
	rG = Fn1843(m, c)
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
	rJ = *(*int32)(unsafe.Add(a, _consts[43]))
	if rJ <= iG {
		ft = 0
		goto V
	}
	rK = *(*int32)(unsafe.Add(a, uint32(iG<<4)+uint32(_consts[44])))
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
	sb = *(*int32)(unsafe.Add(a, _consts[14]))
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
	sd = Fn2726(m)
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
	Fn2727(m, fx, 16870788, ap)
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
	si = Fn2867(m, cV)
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
	Fn2728(m)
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
	sK = Fn1843(m, c)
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
	sN = *(*int32)(unsafe.Add(a, _consts[43]))
	if sN <= ji {
		fF = 0
		goto Z
	}
	sO = *(*int32)(unsafe.Add(a, uint32(ji<<4)+uint32(_consts[44])))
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
	sS = Fn2883(m, bx, c4, c3)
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
	s5 = Fn1843(m, c)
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
	s8 = *(*int32)(unsafe.Add(a, _consts[43]))
	if s8 <= jw {
		fN = 0
		goto ab
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(jw<<4)+uint32(_consts[44])))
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
	Fn6875(m, bG, bH, 2)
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
	tk = *(*int32)(unsafe.Add(a, _consts[26]))
	dJ = tk
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn2269(m, dJ, 16879649, 0)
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
	Fn2379(m, bI)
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
	ts = *(*int32)(unsafe.Add(a, _consts[56]))
	tt = *(*int32)(unsafe.Add(a, _consts[40]))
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
	jR = 16938068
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
	tO = Fn1843(m, ed)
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
	tR = Fn1850(m, j0)
	a = m.M
	b = m.StepsLeft
	j2 = tR
	goto ac
c7:
	t3 = *(*int32)(unsafe.Add(a, _consts[40]))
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
	j3 = 16938068
	goto gJ
c9:
	m.StepsLeft = b - 1
	Fn2269(m, ec, 16806955, J)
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
func Fn6107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fa = Fn6861(m, iz)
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
	iS = Fn3019(m, aQ, bL)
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
	iY = Fn3019(m, bn, dd)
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
	fy = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn2280(m, dw, 16850469, 0)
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
	jr = *(*int32)(unsafe.Add(a, _consts[58]))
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
	ju = Fn6212(m, 16822384, 5)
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
	*(*int32)(unsafe.Add(a, _consts[58])) = dA
	goto dW
an:
	bT = fG
	goto ao
ap:
	fH = 1
	m.StepsLeft = b - 1
	jz = Fn1752(m, T, 18651756, fH, bT)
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
	jH = Fn7050(m, d)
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
	jL = Fn1353(m, S, d)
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
		bu = 18650180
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
	fT = 18651740
ed:
	bu = fT
	goto e
eb:
	bu = 18650176
	goto e
ea:
	bu = 18650172
	goto e
ec:
	fT = 18650108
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
	jV = Fn5806(m, bX, ai, fX)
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
	j4 = Fn4368(m, aC, 5, 16845228, 3377)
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
	j9 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	ks = Fn1843(m, bZ)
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
	kv = *(*int32)(unsafe.Add(a, _consts[43]))
	if kv <= gb {
		dN = 0
		goto v
	}
	kw = *(*int32)(unsafe.Add(a, uint32(gb<<4)+uint32(_consts[44])))
	dN = kw
v:
	gd = dN
	goto u
a0:
	m.StepsLeft = b - 1
	kJ = Fn1877(m, aj, at)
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
	kP = Fn1885(m, Q, e, y, c)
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
	kU = Fn1883(m, b2, e, c)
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
	k5 = Fn5896(m, V, aq, ca)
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
	Fn5882(m, aG, V)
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
	lc = Fn1353(m, S, aG)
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
	lg = Fn7050(m, cc)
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
	gQ = *(*int32)(unsafe.Add(a, _consts[59]))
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
	lB = *(*int32)(unsafe.Add(a, _consts[40]))
	lC = *(*int32)(unsafe.Add(a, _consts[15]))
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
	lE = Fn5801(m, ck, ad, ar, by)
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
	l4 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	d7 = Fn1363(m, l4, d6)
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
	Fn2289(m, 16792301, bz)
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
	mF = Fn6636(m, g6, cp, ed, co, eb)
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
	mK = Fn6637(m, ef, bA, ee)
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
	cr = Fn5212(m, A, x, ae, e-ae, c)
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
	m6 = Fn5379(m, c, ae, af, e)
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
	nc = Fn5380(m, c, K, B, B)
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
	nl = Fn5380(m, c, K, W, W)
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
	np = Fn1885(m, a5, W, 0, c)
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
	nw = Fn5896(m, au, ab, cx)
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
	Fn5882(m, av, au)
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
	nD = Fn1353(m, S, av)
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
	nH = Fn7050(m, av)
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
	nQ = *(*int32)(unsafe.Add(a, _consts[26]))
	cz = nQ
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn2269(m, cz, 16879649, 0)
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
	n0 = Fn5380(m, c, G, e, e)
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
	n9 = Fn5380(m, c, G, R, R)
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
	od = Fn1885(m, a7, R, 0, c)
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
	om = Fn5384(m, c, G, aK, an)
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
	ot = Fn5896(m, a8, aN, aO)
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
	Fn5882(m, ay, a8)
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
	oA = Fn1353(m, S, ay)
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
	oE = Fn7050(m, ay)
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
	Fn6875(m, bH, 0, h2)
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
	oO = *(*int32)(unsafe.Add(a, _consts[26]))
	c4 = oO
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn2269(m, c4, 16879649, 0)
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
	oT = *(*int32)(unsafe.Add(a, _consts[26]))
	e2 = oT
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn2269(m, e2, 16879649, 0)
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
func Fn7042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, iN, iO, iP, iQ, iR, E, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, l, d, I, aV, e, b0, h, fA, fB int32
	var fC, fD, fE, fF, fG, fH, L, i8, i9, ja, jb, jc, jd, je, n, jf int32
	var jg, aW, aX, az, fI, eg, eh, fJ, fK, b1, b2, b3, b4, bG, b5, cM int32
	var c, bH, ab, aY, f, ei, aA, cN, jh, fL, ji, jj, i, jk, jl, b6 int32
	var fM, jm, jn, jo, jp, jq, jr, J, js, jt, ju, jv, jw, jx, jy, jz int32
	var jA, jB, jC, jD, jE, jF, fN, F, k, fO, ej, cO, P, T, Q, ac int32
	var b7, bI, b8, V, jG, jH, jI, jJ, jK, jL, jM, aB, jN, jO, fP, fQ int32
	var b9, jP, G, cP, jQ, fR, fS, jR, jS, N, jT, ca, jU, cQ, jV, cb int32
	var cc, aC, jW, jX, ek, fT, jY, jZ, j0, j1, j2, cR, j3, j4, j5, j6 int32
	var bJ, cS, fU, fV, j7, j8, j9, ka, kb, kc, kd, el, ke, kf, cT, kg int32
	var cU, cV, kh, fW, ki, kj, aZ, kk, kl, km, kn, em, en, ko, kp, fX int32
	var kq, fY, eo, kr, fZ, f0, f1, f2, ks, kt, ku, kv, kw, kx, cW, ky int32
	var kz, kA, f3, f4, kB, aD, kC, kD, cd, f5, f6, f7, f8, U, cX, f9 int32
	var kE, kF, ga, R, W, kG, gb, gc, gd, ep, kH, a0, kI, kJ, ce, ge int32
	var cY, cZ, kK, kL, kM, c0, kN, gf, gg, cf, aE, kO, kP, gh, gi, eq int32
	var er, gj, gk, gl, c1, gm, es, kQ, gn, et, eu, ev, kR, ew, kS, kT int32
	var kU, kV, kW, gp, kX, kY, a1, bK, kZ, k0, k1, k2, k3, k4, k5, c2 int32
	var k6, k7, gq, k8, c3, k9, gr, la, lb, ex, lc, gs, ld, le, gt, lf int32
	var lg, lh, li, lj, lk, ll, lm, ey, ez, ln, lo, lp, lq, lr, ls, gu int32
	var lt, lu, lv, lw, lx, a2, ad, a3, a4, a5, a6, a7, ly, lz, gv, gw int32
	var gx, bL, cg, bM, ch, bN, ci, cj, lA, lB, lC, eA, lD, g, eB, ck int32
	var c4, c5, c6, c7, lE, eC, c8, cl, lF, lG, lH, c9, da, db, lI, eD int32
	var lJ, lK, lL, lM, lN, a8, lO, lP, lQ, lR, lS, lT, lU, cm, cn, bO int32
	var ae, eE, gy, eF, lV, lW, lX, lY, lZ, l7, l8, co, l9, ma, mb, dc int32
	var mc, gz, md, me, a9, mf, mg, cp, mh, mi, gA, mj, dd, mk, ml, gB int32
	var gC, mm, mn, mo, eG, mp, eH, mq, mr, ms, mt, mu, gD, gE, mv, de int32
	var df, dg, dh, di, mw, mx, my, mz, mA, mB, ba, mC, mD, mE, gF, mF int32
	var gG, mG, mH, mI, gH, gI, dj, cq, dk, eI, mJ, eJ, gJ, dl, dm, gK int32
	var gL, mK, mL, mM, gM, gN, gO, mN, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, mO, mP, mQ, mR, mS, mT, K, mU, mV, mW, gP, gQ int32
	var mX, eK, mY, bP, mZ, dn, m0, m1, gR, m2, eL, do, gS, gT, cr, cs int32
	var dp, X, j, m3, gU, m4, m5, m6, eM, m7, O, m8, gV, m9, eN, eO int32
	var bn, na, nb, nc, ct, dq, nd, dr, ne, cu, nf, ng, nh, ni, nj, ds int32
	var nk, nl, nm, nn, dt, gW, gX, gY, no, np, nq, nr, ns, nt, nu, gZ int32
	var nv, nw, eP, g0, g1, g2, g3, g4, nx, du, ny, g5, dv, g6, dw, nz int32
	var g7, nA, g8, g9, ha, hb, hc, nB, eQ, eR, nC, hd, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, dx, nL, nM, nN, nO, he, nP, dy, nQ, hf, nR, nS int32
	var dz, nT, nU, cv, nV, nW, nX, bQ, nY, nZ, dA, n0, n1, eS, n2, hg int32
	var n3, dB, dC, hh, hi, hj, hk, o, hl, aF, hm, n4, n5, cw, af, Y int32
	var n6, n7, eT, hn, n8, n9, oa, ob, oc, dD, od, oe, of, og, bR, dE int32
	var ho, hp, oh, oi, oj, ok, ol, om, on, eU, oo, op, dF, oq, dG, dH int32
	var or, hq, os, ot, bo, ou, ov, ow, ox, eV, eW, oy, oz, hr, oA, hs int32
	var eX, oB, ht, hu, hv, hw, oC, oD, oE, oF, oG, oH, dI, oI, oJ, oK int32
	var hx, oL, ag, oM, hy, oN, oO, oP, eY, oQ, cx, oR, oS, bp, oT, hz int32
	var oU, oV, oW, eZ, oX, e0, oY, hA, oZ, hB, ah, aG, Z, dJ, o0, o1 int32
	var aH, o2, hC, bq, o3, o4, cy, hD, cz, dK, dL, o5, o6, o7, dM, o8 int32
	var hE, ai, aj, ak, al, am, aa, an, o9, pa, pb, e1, pc, ao, S, cA int32
	var ap, aq, ar, as, pd, hF, cB, pe, pf, pg, ph, pi, pj, pk, pl, aI int32
	var pm, pn, po, pp, pq, pr, ps, hG, pt, pu, hH, e2, e3, hI, hJ, hK int32
	var e4, hL, pv, pw, px, hM, e5, py, pz, pA, pB, pC, hN, pD, pE, br int32
	var bS, pF, pG, pH, pI, pJ, pK, pL, dN, pM, pN, hO, pO, dO, pP, hP int32
	var pQ, pR, e6, pS, hQ, pT, pU, hR, pV, pW, pX, pY, pZ, p0, p1, p2 int32
	var e7, e8, p3, p4, p5, p6, p7, p8, hS, p9, qa, qb, qc, qd, qe, qf int32
	var qg, qh, qi, hT, qj, qk, ql, qm, qn, qo, qp, qq, qr, e9, qs, bs int32
	var hU, dP, aJ, bt, fa, bu, bv, qt, dQ, qu, aK, qv, dR, dS, qw, dT int32
	var fb, bT, dU, qx, fc, hV, qy, qz, qA, qB, qC, dV, qD, qE, qF, qG int32
	var bU, dW, hW, hX, qH, qI, qJ, qK, qL, qM, qN, fd, qO, qP, dX, qQ int32
	var dY, dZ, qR, hY, qS, qT, bw, qU, qV, qW, qX, fe, ff, qY, qZ, hZ int32
	var q0, h0, fg, q1, h1, h2, h3, h4, q2, q3, q4, q5, q6, q7, d0, q8 int32
	var q9, ra, h5, rb, bV, rc, rd, bW, re, h6, h7, h8, h9, at, au, av int32
	var rf, rg, rh, fh, ri, aw, cC, bx, by, bz, cD, bA, bB, rj, rk, ia int32
	var fi, fj, ib, ic, id, fk, fl, cE, cF, rl, ie, rm, rn, ro, d1, d2 int32
	var d3, rp, fm, rq, rr, rs, rt, ru, bC, rv, rw, rx, ry, rz, rA, rB int32
	var cG, cH, bX, ax, fn, ig, fo, rC, rD, rE, rF, rG, rH, rI, cI, rJ int32
	var rK, rL, d4, rM, ih, rN, rO, bD, rP, rQ, cJ, rR, rS, ii, rT, d5 int32
	var rU, rV, ij, ik, rW, rX, rY, fp, rZ, fq, r0, r1, r2, r3, r4, il int32
	var im, r5, d6, d7, d8, d9, ea, r6, r7, r8, r9, sa, sb, bE, sc, sd int32
	var se, in, sf, io, sg, sh, si, ip, iq, bY, cK, fr, eb, cL, sj, fs int32
	var ir, ec, ed, ft, fu, sk, sl, sm, is, aL, ay, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, sn, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var so, fv, sp, iE, iF, iG, sq, fw, sr, ss, st, su, sv, iH, sw, sx int32
	var bF, bZ, sy, sz, sA, sB, sC, sD, sE, ee, sF, sG, iI, sH, ef, sI int32
	var iJ, sJ, sK, fx, sL, iK, sM, sN, iL, sO, sP, sQ, sR, sS, sT, sU int32
	var sV, fy, fz, sW, sX, sY, sZ, s0, s1, iM, s2, s3, s4, s5, s6, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, s7, s8, s9 int32
	var ta, tb, tc, H, td, te, tf int32
	D = 0
	iN = m.G1
	if iN == 2 {
		goto T
	}
	l = l0
	d = l1
	I = l2
	aV = l3
	e = l4
	b0 = l5
	h = l6
	fA = D
	fB = D
	fC = D
	fD = D
	fE = D
	fF = D
	fG = D
	fH = D
	L = D
U:
	i8 = m.G1
	if i8 == 2 {
		goto V
	}
	n = D
W:
	jf = m.G1
	if jf == 0 {
		goto X
	}
	cM = b0
	c = fA
	bH = fB
	ab = fC
	aY = fD
	f = fE
	ei = fF
	aA = fG
	cN = fH
Y:
	jh = m.G1
	fL = 0
	if base.B2i32(jh == fL)|base.B2i32(n == fL) != 0 {
		goto Z
	}
	i = ei
aa:
	jk = m.G1
	jl = m.G1
	if jl != 0 {
		goto ab
	}
	b6 = base.B2i32(i != 18009952)
ac:
	if b6 != 0 {
		goto ad
	}
	fM = 1
ae:
	if fM != 0 {
		goto af
	}
	bP = aV
ag:
	mZ = m.G1
	if mZ != 0 {
		goto ah
	}
	dn = base.B2i32(aY == 0)
ai:
	m0 = m.G1
	if m0 == 0 {
		goto aj
	}
	dp = dn
	X = bH
	j = aY
ak:
	m3 = m.G1
	if j != 0 {
		goto al
	}
	gU = 1
am:
	if gU != 0 {
		goto an
	}
	O = bP
ao:
	m8 = m.G1
	if m8 == 0 {
		goto ap
	}
	eN = dp
	eO = ab
	bn = aA
aq:
	na = m.G1
	if na == 0 {
		goto ar
	}
	ct = eN
	dq = eO
as:
	nd = m.G1
	if nd == 0 {
		goto at
	}
	dr = dq
au:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(n == 3) != 0 {
		goto av
	}
aw:
	he = dr
ax:
	nP = m.G1
	if nP != 0 {
		goto ay
	}
	dy = c + 52
az:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(n == 4) != 0 {
		goto aA
	}
	dz = ct
aB:
	nT = m.G1
	if nT == 0 {
		goto aC
	}
	cv = dy
aD:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(n == 5) != 0 {
		goto aE
	}
	bQ = dz
aF:
	nY = m.G1
	if nY == 0 {
		goto aG
	}
	hi = X
	hj = cv
	hk = bn
aH:
	o = bQ
	hl = hi
	aF = hj
	hm = hk
aI:
	n4 = m.G1
	if n4 == 0 {
		goto aJ
	}
	cw = hl
	af = hm
	Y = L
aK:
	n6 = m.G1
	if n6 == 0 {
		goto aL
	}
aM:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(n == 6) != 0 {
		goto aN
	}
	ag = cw
aO:
	oM = m.G1
	if ag != 0 {
		goto aP
	}
	hy = 1
aQ:
	if hy != 0 {
		goto aR
	}
	cx = O
aS:
	oR = m.G1
	if oR == 0 {
		goto aT
	}
	bp = aF
aU:
	oT = m.G1
	if bp != 0 {
		goto aV
	}
	hz = 1
aW:
	if hz != 0 {
		goto aX
	}
	e0 = cx
aY:
	oY = m.G1
	if oY == 0 {
		goto aZ
	}
	hB = af
a0:
	ah = e0
	aG = ag
	Z = bp
	dJ = hB
a1:
	o0 = m.G1
	if o0 == 0 {
		goto a2
	}
	cz = aG
	dK = dJ
	dL = Y
a3:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(n == 9) != 0 {
		goto a4
	}
	dM = h
a5:
	o8 = m.G1
	if dM != 0 {
		goto a6
	}
	hE = 1
a7:
	if hE == 0 {
		ao = ah
		S = o
		cA = dM
		ap = cz
		aq = Z
		ar = dK
		as = dL
		goto g
	}
	ai = ah
	aj = o
	ak = dM
	al = cz
	am = Z
	aa = dK
	an = dL
d:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(n == 10) != 0 {
		goto a8
	}
	e1 = ai
a9:
	pc = m.G1
	if pc == 0 {
		aL = d
		ay = e1
		aM = e
		aN = aj
		aO = ak
		aP = al
		aQ = am
		aR = j
		aS = f
		aT = aa
		aU = an
		goto b
	}
	ao = e1
	S = aj
	cA = ak
	ap = al
	aq = am
	ar = aa
	as = an
g:
	pd = m.G1
	if pd == 0 {
		goto ba
	}
	cB = cA
bb:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(n == 11) != 0 {
		goto bc
	}
bd:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(n == 12) != 0 {
		goto be
	}
	e9 = ao
bf:
	qs = m.G1
	if qs == 0 {
		aL = d
		ay = e9
		aM = e
		aN = S
		aO = cB
		aP = ap
		aQ = aq
		aR = j
		aS = f
		aT = ar
		aU = as
		goto b
	}
	bs = e9
	hU = S
	dP = cB
	aJ = ap
	bt = aq
	fa = j
	bu = ar
	bv = as
bg:
	qt = m.G1
	if qt != 0 {
		goto bh
	}
	dQ = base.B2i32(i == 0)
bi:
	qu = m.G1
	if qu == 0 {
		goto bj
	}
	fb = dQ
	bT = dP
	dU = fa
bk:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(n == 13) != 0 {
		goto bl
	}
	bV = dU
bm:
	rc = m.G1
	if rc == 0 {
		goto bn
	}
	h8 = fb
	h9 = bV
bo:
	at = h8
	au = bT
	av = h9
e:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(n == 14) != 0 {
		goto bp
	}
	fh = bs
bq:
	ri = m.G1
	if ri == 0 {
		aL = d
		ay = fh
		aM = e
		aN = at
		aO = au
		aP = aJ
		aQ = bt
		aR = av
		aS = f
		aT = bu
		aU = bv
		goto b
	}
	aw = fh
	cC = at
	bx = au
	by = aJ
	bz = bt
	cD = av
	bA = bu
	bB = bv
n:
	rj = m.G1
	if rj == 0 {
		goto br
	}
	cE = cC
	cF = cD
bs:
	rl = m.G1
	if rl == 0 {
		goto bt
	}
	d1 = aw
	d2 = cE
	d3 = bx
bu:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(n == 15) != 0 {
		goto bv
	}
	io = e
bw:
	sg = m.G1
	if sg == 0 {
		goto bx
	}
	ip = d1
	iq = cF
by:
	bY = ip
	cK = io
	fr = d2
	eb = d3
	cL = iq
v:
	sj = m.G1
	if sj == 0 {
		goto bz
	}
	ed = d
	ft = fr
	fu = f
bA:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(n == 16) != 0 {
		goto bB
	}
	is = bY
bC:
	aL = ed
	ay = is
	aM = cK
	aN = ft
	aO = eb
	aP = by
	aQ = bz
	aR = cL
	aS = fu
	aT = bA
	aU = bB
b:
	sn = m.G1
	if sn == 0 {
		goto bD
	}
	it = aL
	iu = ay
	iv = aM
	iw = aN
	ix = aO
	iy = aP
	iz = aQ
	iA = aR
	iB = aS
	iC = aT
	iD = aU
bE:
	so = m.G1
	if so == 0 {
		goto bF
	}
	iF = it
	iG = c
bG:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(n == 17) != 0 {
		goto bH
	}
bI:
	s6 = m.G1
	if s6 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + -64
	iR = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(E)))
	iT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(E)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(E)+24))
	iY = *(*int32)(unsafe.Add(a, uint32(E)+28))
	iZ = *(*int32)(unsafe.Add(a, uint32(E)+32))
	i0 = *(*int32)(unsafe.Add(a, uint32(E)+36))
	i1 = *(*int32)(unsafe.Add(a, uint32(E)+40))
	i2 = *(*int32)(unsafe.Add(a, uint32(E)+44))
	i3 = *(*int32)(unsafe.Add(a, uint32(E)+48))
	i4 = *(*int32)(unsafe.Add(a, uint32(E)+52))
	i5 = *(*int32)(unsafe.Add(a, uint32(E)+56))
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+60))
	i7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = iS
	d = i7
	I = iT
	aV = iU
	e = iV
	b0 = iW
	h = iX
	fA = iY
	fB = iZ
	fC = i0
	fD = i1
	fE = i2
	fF = i3
	fG = i4
	fH = i5
	L = i6
	goto U
a:
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = C
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 4
	tc = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = cN
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = B
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf - -64
	m.StepsLeft = b
	return 0
V:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	n = je
	goto W
X:
	jg = m.G0
	aW = jg - 96
	m.G0 = aW
	aX = 1
	az = 0
	fI = b0 - aX
	switch fI {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		b1 = az
		b2 = az
		b3 = aX
		b4 = aX
		bG = az
		b5 = aX
		goto h
	case 3:
		goto bM
	default:
	}
	fK = 0
	b1 = az
	b2 = az
	b3 = aX
	b4 = fK
	bG = az
	b5 = fK
h:
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(aW)+4)) = 303130
	cM = aW + 4
	c = aW
	bH = b1
	ab = b2
	aY = b3
	f = b4
	ei = bG
	aA = fI
	cN = b5
	goto Y
bL:
	eh = 0
	fJ = 8
	b1 = fJ
	b2 = b0
	b3 = eh
	b4 = eh
	bG = fJ
	b5 = eh
	goto h
bK:
	eg = 0
	b1 = az
	b2 = b0
	b3 = eg
	b4 = eg
	bG = 4
	b5 = eg
	goto h
bM:
	b1 = az
	b2 = 1
	b3 = 0
	b4 = aX
	bG = 4
	b5 = aX
	goto h
Z:
	m.StepsLeft = b - 1
	ji = Fn6898(m, l, d, I, cM)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		p = d
		q = aV
		r = e
		s = cM
		t = h
		u = c
		v = bH
		w = ab
		x = aY
		y = f
		z = ei
		A = aA
		B = L
		C = 0
		goto a
	}
	i = ji
	goto aa
ab:
	b6 = cM
	goto ac
ad:
	fM = jk
	goto ae
af:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(n == 1) != 0 {
		goto bN
	}
	eK = aV
bO:
	mY = m.G1
	if mY == 0 {
		aL = d
		ay = eK
		aM = e
		aN = b6
		aO = h
		aP = bH
		aQ = ab
		aR = aY
		aS = f
		aT = aA
		aU = L
		goto b
	}
	bP = eK
	goto ag
bN:
	jn = m.G1
	if jn == 2 {
		goto bP
	}
	fN = D
	F = ab
	k = d
	fO = D
	ej = D
	cO = D
	P = aV
	T = l
	Q = e
	ac = h
	b7 = D
	bI = f
	b8 = I
	V = D
bQ:
	jG = m.G1
	if jG == 2 {
		goto bR
	}
	aB = D
bS:
	jN = m.G1
	if jN == 0 {
		goto bT
	}
	G = fN
	cP = fO
bU:
	jQ = m.G1
	fR = 0
	if base.B2i32(jQ == fR)|base.B2i32(aB == fR) != 0 {
		goto bV
	}
	N = cP
bW:
	jT = m.G1
	if jT != 0 {
		goto bX
	}
	ca = base.B2i32(N == 0)
bY:
	jU = m.G1
	if jU == 0 {
		goto bZ
	}
	cb = ca
	cc = cO
	aC = b7
b0:
	jW = m.G1
	if jW == 0 {
		goto b1
	}
b2:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(aB == 1) != 0 {
		goto b3
	}
	aD = cb
b4:
	kC = m.G1
	if kC == 0 {
		goto b5
	}
	f7 = cc
	f8 = aC
b6:
	U = aD
	cX = f7
	f9 = f8
b7:
	kE = m.G1
	if kE == 0 {
		goto b8
	}
	R = f9
	W = V
b9:
	kG = m.G1
	if kG == 0 {
		goto ca
	}
	cY = F
	cZ = cX
cb:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(aB == 2) != 0 {
		goto cc
	}
	c0 = cY
cd:
	kN = m.G1
	if kN == 0 {
		goto ce
	}
	gg = c0
cf:
	cf = gg
	aE = cZ
i:
	kO = m.G1
	if kO == 0 {
		goto cg
	}
	et = G
	eu = cf
	ev = k
ch:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(aB == 3) != 0 {
		goto ci
	}
cj:
	lx = m.G1
	if lx == 0 {
		goto ck
	}
	a2 = et
	ad = eu
	a3 = ev
	a4 = U
	a5 = aE
	a6 = R
	a7 = W
f:
	ly = m.G1
	if ly == 0 {
		goto cl
	}
	gw = ad
	gx = a5
cm:
	bL = a2
	cg = gw
	bM = a3
	ch = a4
	bN = gx
	ci = a6
	cj = a7
o:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(aB == 4) != 0 {
		goto cn
	}
	eA = bM
co:
	lD = m.G1
	if lD == 0 {
		gN = bL
		gO = eA
		goto cp
	}
	g = bL
	eB = cg
	ck = eA
	c4 = ch
	c5 = bN
	c6 = ci
	c7 = cj
w:
	lE = m.G1
	if lE == 0 {
		goto cq
	}
	c8 = eB
	cl = ac
cr:
	lF = m.G1
	if lF == 0 {
		goto cs
	}
	c9 = c8
	da = P
	db = cl
ct:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(aB == 5) != 0 {
		goto cu
	}
	gG = Q
cv:
	mG = m.G1
	if mG == 0 {
		goto cw
	}
	gH = c9
	gI = da
cx:
	dj = gH
	cq = gI
	dk = gG
	eI = db
x:
	mJ = m.G1
	if mJ == 0 {
		goto cy
	}
	dm = ck
	gK = N
	gL = c5
cz:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(aB == 6) != 0 {
		goto cA
	}
	gM = dm
cB:
	gN = g
	gO = gM
cp:
	mN = m.G1
	if mN == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gQ = 1
	mX = m.G1
	if mX == gQ {
		p = d
		q = aV
		r = e
		s = b6
		t = h
		u = c
		v = bH
		w = ab
		x = aY
		y = f
		z = i
		A = aA
		B = L
		C = gQ
		goto a
	}
	eK = gP
	goto bO
bP:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 56
	jr = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(J)))
	jt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(J)+16))
	jw = *(*int32)(unsafe.Add(a, uint32(J)+20))
	jx = *(*int32)(unsafe.Add(a, uint32(J)+24))
	jy = *(*int32)(unsafe.Add(a, uint32(J)+28))
	jz = *(*int32)(unsafe.Add(a, uint32(J)+32))
	jA = *(*int32)(unsafe.Add(a, uint32(J)+36))
	jB = *(*int32)(unsafe.Add(a, uint32(J)+40))
	jC = *(*int32)(unsafe.Add(a, uint32(J)+44))
	jD = *(*int32)(unsafe.Add(a, uint32(J)+48))
	jE = *(*int32)(unsafe.Add(a, uint32(J)+52))
	jF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fN = jz
	F = jx
	k = jF
	fO = jA
	ej = jC
	cO = jB
	P = ju
	T = js
	Q = jv
	ac = jy
	b7 = jD
	bI = jw
	b8 = jt
	V = jE
	goto bQ
c:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = bm
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(K))) = T
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = bj
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = be
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = bg
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = bf
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+52)) = bl
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 56
	gP = 0
	goto y
bR:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	aB = jM
	goto bS
bT:
	jO = m.G0
	fP = jO - 96
	m.G0 = fP
	if k == 0 {
		goto z
	}
	if k&3 != 0 {
		goto z
	}
	b9 = k + 4
j:
	jP = *(*int32)(unsafe.Add(a, uint32(b9)))
	G = fP
	cP = jP
	goto bU
z:
	switch k {
	case 0:
		b9 = 18650180
		goto j
	default:
	case 2:
		goto cD
	case 6:
		goto cE
	}
	if k&1 != 0 {
		goto cF
	}
	fQ = 18651740
cG:
	b9 = fQ
	goto j
cE:
	b9 = 18650176
	goto j
cD:
	b9 = 18650172
	goto j
cF:
	fQ = 18650108
	goto cG
bV:
	fS = 0
	m.StepsLeft = b - 1
	jR = Fn6892(m, cP, b8, fS)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		bb = G
		bc = F
		bd = k
		be = cP
		bf = ej
		bg = cO
		bh = P
		bi = Q
		bj = ac
		bk = b7
		bl = V
		bm = fS
		goto c
	}
	N = jR
	goto bW
bX:
	ca = ej
	goto bY
bZ:
	if ca != 0 {
		a2 = G
		ad = F
		a3 = k
		a4 = ca
		a5 = cO
		a6 = b7
		a7 = V
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if cQ == 0 {
		a2 = G
		ad = F
		a3 = k
		a4 = ca
		a5 = cQ
		a6 = b7
		a7 = V
		goto f
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cb = N
	cc = cQ
	aC = jV&15 - 7
	goto b0
b1:
	switch aC {
	case 0:
		a2 = G
		ad = F
		a3 = k
		a4 = cb
		a5 = cc
		a6 = aC
		a7 = V
		goto f
	default:
		U = cb
		cX = cc
		f9 = aC
		goto b7
	case 4:
	}
	goto b2
b3:
	ek = 0
	fT = 2
	jY = m.G1
	if jY == fT {
		goto cH
	}
	bJ = N
	cS = fT
	fU = ek
	fV = ek
cI:
	j7 = m.G1
	if j7 == 2 {
		goto cJ
	}
	el = ek
cK:
	ke = m.G1
	if ke == 0 {
		goto cL
	}
	cU = fU
	cV = fV
cM:
	kh = m.G1
	fW = 0
	if base.B2i32(kh == fW)|base.B2i32(el == fW) != 0 {
		goto cN
	}
	aZ = cS
cO:
	kk = m.G1
	if kk == 0 {
		goto cP
	}
	em = bJ
	en = cV
cQ:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(el == 1) != 0 {
		goto cR
	}
	fY = aZ
cS:
	eo = fY
A:
	kr = m.G1
	if kr == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	f4 = 1
	kB = m.G1
	if kB == f4 {
		bb = G
		bc = F
		bd = k
		be = N
		bf = cb
		bg = cc
		bh = P
		bi = Q
		bj = ac
		bk = aC
		bl = V
		bm = f4
		goto c
	}
	aD = f3
	goto b4
cH:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 16
	j2 = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	j4 = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	bJ = j6
	cS = j3
	fU = j4
	fV = j5
	goto cI
C:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = f2
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = f0
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = f1
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 16
	f3 = 0
	goto B
cJ:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	el = kd
	goto cK
cL:
	kf = m.G0
	cT = kf - 16
	m.G0 = cT
	kg = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = kg
	cU = cT
	cV = cT + 12
	goto cM
cN:
	m.StepsLeft = b - 1
	ki = Fn6990(m, cS, bJ, cV)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		fZ = bJ
		f0 = cS
		f1 = cV
		f2 = 0
		goto C
	}
	aZ = ki
	goto cO
cP:
	if aZ == 0 {
		goto cU
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if kl != 0 {
		eo = aZ
		goto A
	}
	km = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	em = kn
	en = km
	goto cQ
cU:
	eo = 0
	goto A
cR:
	m.StepsLeft = b - 1
	kp = Fn6903(m, aZ, em, en)
	a = m.M
	b = m.StepsLeft
	fX = 1
	kq = m.G1
	if kq == fX {
		fZ = em
		f0 = aZ
		f1 = en
		f2 = fX
		goto C
	}
	fY = kp
	goto cS
cT:
	m.G0 = cU + 16
	f3 = eo
	goto B
b5:
	kD = base.B2i32(aD == 0)
	if aD == 0 {
		a2 = G
		ad = F
		a3 = k
		a4 = aD
		a5 = kD
		a6 = aC
		a7 = V
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if cd == 0 {
		a2 = G
		ad = F
		a3 = k
		a4 = aD
		a5 = cd
		a6 = aC
		a7 = V
		goto f
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	f6 = base.B2i32(f5&15 == 7)
	if f5&15 == 7 {
		a2 = G
		ad = F
		a3 = k
		a4 = aD
		a5 = cd
		a6 = f6
		a7 = V
		goto f
	}
	f7 = cd
	f8 = f6
	goto b6
b8:
	kF = *(*int32)(unsafe.Add(a, uint32(U)))
	ga = int32(uint32(kF)>>18) & 3
	R = ga
	W = base.B2i32(ga == 1)
	goto b9
ca:
	if W != 0 {
		cf = F
		aE = cX
		goto i
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cX+32)))
	gc = base.B2i32(gb == 2961)
	if gb == 2961 {
		cf = F
		aE = gc
		goto i
	}
	if F == 0 {
		goto cV
	}
	ep = gc
cW:
	if F != 0 {
		cf = F
		aE = ep
		goto i
	}
	kH = base.B2i32(R != 3)
	if R != 3 {
		cf = kH
		aE = ep
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if a0 == 0 {
		ce = a0
		goto p
	}
	if a0&3 != 0 {
		ce = a0
		goto p
	}
	kI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if kI&31 != 28 {
		ce = a0
		goto p
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	ce = kJ
p:
	ge = 2
	if ac == 10 {
		bL = G
		cg = ce
		bM = k
		ch = U
		bN = ge
		ci = R
		cj = W
		goto o
	}
	cY = ce
	cZ = ge
	goto cb
cV:
	gd = 1
	if R == 2 {
		bL = G
		cg = F
		bM = k
		ch = U
		bN = gd
		ci = R
		cj = W
		goto o
	}
	ep = gd
	goto cW
cc:
	m.StepsLeft = b - 1
	kL = Fn4349(m, ac, cY)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		bb = G
		bc = cY
		bd = k
		be = N
		bf = U
		bg = cZ
		bh = P
		bi = Q
		bj = ac
		bk = R
		bl = W
		bm = 2
		goto c
	}
	c0 = kL
	goto cd
ce:
	gf = base.B2i32(c0 == 0)
	if c0 == 0 {
		bL = G
		cg = gf
		bM = k
		ch = U
		bN = cZ
		ci = R
		cj = W
		goto o
	}
	gg = gf
	goto cf
cg:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(T+84))))
	gh = kP & 2
	if gh != 0 {
		g = G
		eB = gh
		ck = k
		c4 = U
		c5 = aE
		c6 = R
		c7 = W
		goto w
	}
	gi = T + 104
	m.StepsLeft = b - 1
	Fn6364(m, gi)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(gi)))
	er = *(*int32)(unsafe.Add(a, uint32(T+100)))
	if uint32(eq) < uint32(er) {
		goto cX
	}
	gj = (eq-er)>>2 + 1
cY:
	gk = *(*int32)(unsafe.Add(a, uint32(T+108)))
	gl = int32(uint32(gk) >> 2)
	if gl == 0 {
		goto cZ
	}
	if uint32(gk) < 8196 {
		goto c0
	}
	c1 = base.B2i32(uint32(gl-2048) < uint32(gj))
D:
	gm = base.B2i32(c1 == 0)
	if c1 == 0 {
		g = G
		eB = gm
		ck = k
		c4 = U
		c5 = aE
		c6 = R
		c7 = W
		goto w
	}
	es = T + 84
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	gn = kQ | 2
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(gn)
	et = es
	eu = gm
	ev = gn
	goto ch
cX:
	gj = (er - eq) >> 2
	goto cY
cZ:
	c1 = 0
	goto D
c0:
	c1 = 1
	goto D
ci:
	ew = 0
	kS = m.G1
	if kS == 2 {
		goto c1
	}
	a1 = T
	bK = ew
c2:
	kZ = m.G1
	if kZ == 2 {
		goto c3
	}
	c2 = ew
c4:
	k6 = m.G1
	if k6 == 0 {
		goto c5
	}
	gq = ew
c6:
	k8 = m.G1
	if k8 == 0 {
		goto c7
	}
	c3 = bK
c8:
	k9 = m.G1
	gr = 0
	if base.B2i32(k9 == gr)|base.B2i32(c2 == gr) != 0 {
		goto c9
	}
da:
	lb = m.G1
	if lb == 0 {
		goto db
	}
	ex = c3
dc:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(c2 == 1) != 0 {
		goto dd
	}
de:
	le = m.G1
	if le == 0 {
		goto df
	}
	gt = ex
dg:
	lf = m.G1
	if lf == 0 {
		goto dh
	}
di:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(c2 == 2) != 0 {
		goto dj
	}
dk:
	lm = m.G1
	if lm == 0 {
		goto dl
	}
dm:
	lw = m.G1
	if lw == 1 {
		bb = et
		bc = eu
		bd = ev
		be = N
		bf = U
		bg = aE
		bh = P
		bi = Q
		bj = ac
		bk = R
		bl = W
		bm = 3
		goto c
	}
	goto cj
c1:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 8
	kW = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(gp)))
	kY = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	a1 = kX
	bK = kY
	goto c2
q:
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = ez
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 4
	ls = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = a1
	*(*int32)(unsafe.Add(a, uint32(gu)+4)) = ey
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 8
	goto dm
c3:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	c2 = k5
	goto c4
c5:
	m.StepsLeft = b - 1
	k7 = Fn2726(m)
	a = m.M
	b = m.StepsLeft
	gq = k7
	goto c6
c7:
	if gq != 0 {
		ex = bK
		goto dc
	}
	if 2 <= uint32(bK) {
		gt = bK
		goto dg
	}
	c3 = bK ^ 1
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn6871(m, a1, c3)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		ey = c3
		ez = 0
		goto q
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.StepsLeft = b - 1
	Fn2289(m, 16910931, 0)
	a = m.M
	b = m.StepsLeft
	gs = 1
	ld = m.G1
	if ld == gs {
		ey = ex
		ez = gs
		goto q
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	lg = 2
	*(*uint8)(unsafe.Add(a, uint32(a1+84))) = uint8(lg)
	lh = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	li = *(*int32)(unsafe.Add(a, uint32(lh+16)))
	lj = *(*int32)(unsafe.Add(a, uint32(li+216)))
	*(*int32)(unsafe.Add(a, uint32(a1+76))) = lj
	goto di
dj:
	m.StepsLeft = b - 1
	Fn2418(m, a1, 6)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		ey = gt
		ez = 2
		goto q
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	lz = base.B2i32(ad == 2)
	if ad == 2 {
		goto dn
	}
	gv = 0
do:
	gw = lz
	gx = gv
	goto cm
dn:
	gv = 8
	goto do
cn:
	m.StepsLeft = b - 1
	lB = Fn6972(m, T, bM, b8, P, Q, bN, bI)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		bb = bL
		bc = cg
		bd = bM
		be = N
		bf = ch
		bg = bN
		bh = P
		bi = Q
		bj = ac
		bk = ci
		bl = cj
		bm = 4
		goto c
	}
	eA = lB
	goto co
cq:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 3947
	*(*int64)(unsafe.Add(a, uint32(g))) = 42962300954
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = P
	if bI != 0 {
		goto dp
	}
	eC = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = eC
	c8 = eC
	cl = base.B2i32(P < 129)
	goto cr
dp:
	eC = 64
	goto dq
cs:
	if cl != 0 {
		dj = c8
		cq = P
		dk = Q
		eI = cl
		goto x
	}
	lG = *(*int32)(unsafe.Add(a, uint32(N+8)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lG))))
	if lH&15 != 0 {
		dj = c8
		cq = P
		dk = Q
		eI = cl
		goto x
	}
	c9 = g + 88
	da = g + 80
	db = g + 92
	goto ct
cu:
	eD = 0
	lJ = m.G1
	if lJ == 2 {
		goto dr
	}
	cm = da
	cn = Q
	bO = c9
	ae = db
	eE = bI
	gy = eD
	eF = eD
ds:
	lV = m.G1
	if lV == 2 {
		goto dt
	}
	co = eD
du:
	l9 = m.G1
	if l9 == 0 {
		goto dv
	}
	dc = gy
dw:
	mc = m.G1
	gz = 0
	if base.B2i32(mc == gz)|base.B2i32(co == gz) != 0 {
		goto dx
	}
	a9 = dc
dy:
	mf = m.G1
	if mf == 0 {
		goto dz
	}
	cp = eF
dA:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(co == 1) != 0 {
		goto dB
	}
	dd = cn
dC:
	mk = m.G1
	ml = m.G1
	if ml != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = a9
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
	gB = base.B2i32(eE == 0)
dE:
	if gB != 0 {
		goto dF
	}
	gC = 1
dG:
	if gC != 0 {
		goto dH
	}
	eH = ae
dI:
	mq = m.G1
	if mq == 0 {
		goto dJ
	}
dK:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(co == 3) != 0 {
		goto dL
	}
	gD = eH
dM:
	gE = gD
dN:
	mv = m.G1
	if mv == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	mF = m.G1
	if mF == 1 {
		bb = g
		bc = c9
		bd = ck
		be = N
		bf = c4
		bg = c5
		bh = da
		bi = Q
		bj = db
		bk = c6
		bl = c7
		bm = 5
		goto c
	}
	gG = gF
	goto cv
dr:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 28
	lN = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(a8)))
	lP = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	lT = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	lU = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	cm = lO
	cn = lU
	bO = lP
	ae = lQ
	eE = lR
	gy = lS
	eF = lT
	goto ds
k:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = di
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cm
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = eE
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = dg
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = dh
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 28
	gF = 0
	goto E
dt:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	co = l8
	goto du
dv:
	ma = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ma | 1
	mb = *(*int32)(unsafe.Add(a, uint32(ae)))
	dc = mb
	goto dw
dx:
	m.StepsLeft = b - 1
	md = Fn1345(m, dc)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		de = cn
		df = ae
		dg = dc
		dh = eF
		di = 0
		goto k
	}
	a9 = md
	goto dy
dz:
	mg = *(*int32)(unsafe.Add(a, uint32(ae)))
	cp = mg
	goto dA
dB:
	m.StepsLeft = b - 1
	mi = Fn1355(m, a9, cn, cp)
	a = m.M
	b = m.StepsLeft
	gA = 1
	mj = m.G1
	if mj == gA {
		de = cn
		df = ae
		dg = a9
		dh = cp
		di = gA
		goto k
	}
	dd = mi
	goto dC
dD:
	gB = dd
	goto dE
dF:
	gC = mk
	goto dG
dH:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(co == 2) != 0 {
		goto dP
	}
	eG = ae
dQ:
	mp = m.G1
	if mp == 0 {
		gE = eG
		goto dN
	}
	eH = eG
	goto dI
dP:
	m.StepsLeft = b - 1
	mn = Fn1356(m, a9)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		de = dd
		df = ae
		dg = a9
		dh = cp
		di = 2
		goto k
	}
	eG = mn
	goto dQ
dJ:
	mr = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = mr | 64
	goto dK
dL:
	m.StepsLeft = b - 1
	mt = Fn3016(m)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		de = dd
		df = eH
		dg = a9
		dh = cp
		di = 3
		goto k
	}
	gD = mt
	goto dM
dO:
	*(*int32)(unsafe.Add(a, uint32(cm+4))) = gE
	gF = cm
	goto E
cw:
	mH = *(*int32)(unsafe.Add(a, uint32(g)+92))
	mI = *(*int32)(unsafe.Add(a, uint32(g)+88))
	gH = mI
	gI = mH
	goto cx
cy:
	eJ = T + 80
	gJ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(eJ))) = dl
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = dj
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 303130
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dl
	*(*int32)(unsafe.Add(a, uint32(g)+73)) = dl
	*(*uint8)(unsafe.Add(a, uint32(g)+72)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = cq
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = ck
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = dl
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = gJ
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = g + 24
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = g + 44
	dm = g + 52
	gK = eJ
	gL = gJ
	goto cz
cA:
	m.StepsLeft = b - 1
	mL = Fn6974(m, T, dm, dk)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		bb = g
		bc = dj
		bd = dm
		be = gK
		bf = c4
		bg = gL
		bh = cq
		bi = dk
		bj = eI
		bk = c6
		bl = c7
		bm = 6
		goto c
	}
	gM = mL
	goto cB
cC:
	m.G0 = gN + 96
	gP = gO
	goto y
ah:
	dn = b6
	goto ai
aj:
	if dn != 0 {
		bs = bP
		hU = dn
		dP = h
		aJ = bH
		bt = ab
		fa = aY
		bu = aA
		bv = L
		goto bg
	}
	if i != 0 {
		goto dR
	}
	gR = 0
dS:
	m2 = base.B2i32(d == 0)
	if d == 0 {
		do = m2
		goto F
	}
	eL = d & 3
	if eL != 0 {
		do = eL
		goto F
	}
	cr = eL
	cs = d + 4
l:
	dp = cr
	X = cs
	j = gR
	goto ak
dR:
	m1 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	gR = m1
	goto dS
F:
	switch d {
	case 0:
		cr = do
		cs = 18650180
		goto l
	default:
	case 2:
		goto dT
	case 6:
		goto dU
	}
	gS = d & 1
	if gS != 0 {
		goto dV
	}
	gT = 18651740
dW:
	cr = gS
	cs = gT
	goto l
dU:
	cr = do
	cs = 18650176
	goto l
dT:
	cr = do
	cs = 18650172
	goto l
dV:
	gT = 18650108
	goto dW
al:
	gU = m3
	goto am
an:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(n == 2) != 0 {
		goto dX
	}
	eM = bP
dY:
	m7 = m.G1
	if m7 == 0 {
		aL = d
		ay = eM
		aM = e
		aN = dp
		aO = h
		aP = X
		aQ = ab
		aR = j
		aS = f
		aT = aA
		aU = L
		goto b
	}
	O = eM
	goto ao
dX:
	m.StepsLeft = b - 1
	m5 = Fn6972(m, l, d, I, bP, e, 0, f)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		p = d
		q = bP
		r = e
		s = dp
		t = h
		u = c
		v = X
		w = ab
		x = j
		y = f
		z = i
		A = aA
		B = L
		C = 2
		goto a
	}
	eM = m5
	goto dY
ap:
	gV = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	eN = j
	eO = gV
	bn = base.B2i32(m9&15 != 11)
	goto aq
ar:
	if bn != 0 {
		o = eN
		hl = X
		aF = eO
		hm = bn
		goto aI
	}
	nb = *(*int32)(unsafe.Add(a, _consts[22]))
	nc = *(*int32)(unsafe.Add(a, uint32(X)))
	ct = nc
	dq = nb
	goto as
at:
	if dq != 0 {
		he = dq
		goto ax
	}
	dr = c + 24
	goto au
av:
	cu = 0
	nf = m.G1
	if nf == 2 {
		goto dZ
	}
	dt = dr
	gW = cu
	gX = cu
	gY = cu
d0:
	no = m.G1
	if no == 2 {
		goto d1
	}
	gZ = cu
d2:
	nv = m.G1
	if nv == 0 {
		goto d3
	}
	g5 = cu
	dv = gW
	g6 = gX
	dw = gY
d4:
	nz = m.G1
	if nz == 0 {
		goto d5
	}
	eR = g6
d6:
	nC = m.G1
	hd = 0
	if base.B2i32(nC == hd)|base.B2i32(gZ == hd) != 0 {
		goto d7
	}
G:
	nE = m.G1
	if nE == 0 {
		goto d8
	}
H:
	nO = m.G1
	if nO == 1 {
		p = d
		q = O
		r = e
		s = ct
		t = h
		u = c
		v = X
		w = dr
		x = j
		y = f
		z = i
		A = bn
		B = L
		C = 3
		goto a
	}
	goto aw
dZ:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 16
	nj = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(ds)))
	nl = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	nn = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	dt = nk
	gW = nn
	gX = nl
	gY = nm
	goto d0
d9:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = 0
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dt
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = dv
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 16
	goto H
d1:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 4
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	gZ = nu
	goto d2
d3:
	nw = m.G0
	eP = nw - 16
	m.G0 = eP
	g0 = *(*int32)(unsafe.Add(a, _consts[34]))
	g1 = *(*int32)(unsafe.Add(a, _consts[22]))
	if g1 != 0 {
		du = g1
		goto I
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(eP)+8)) = g2
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(g2+28)))
	if g4 == g3 {
		du = g3
		goto I
	}
	nx = *(*int32)(unsafe.Add(a, uint32(g4+12)))
	du = nx
I:
	ny = *(*int32)(unsafe.Add(a, uint32(g0+44)))
	g5 = base.B2i32(du != ny)
	dv = eP
	g6 = du
	dw = g0
	goto d4
d5:
	if g5 == 0 {
		goto ea
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[22]))
	if g9 != 0 {
		eQ = g9
		goto J
	}
	ha = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = ha
	hb = 0
	hc = *(*int32)(unsafe.Add(a, uint32(ha+28)))
	if hc == hb {
		eQ = hb
		goto J
	}
	nB = *(*int32)(unsafe.Add(a, uint32(hc+12)))
	eQ = nB
J:
	eR = eQ
	goto d6
ea:
	g7 = dw + 48
	nA = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = nA + 1
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8
	*(*int32)(unsafe.Add(a, uint32(dt))) = g8
	goto G
d7:
	m.StepsLeft = b - 1
	Fn7358(m, eR, dw, dt)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		goto d9
	}
	goto G
d8:
	m.G0 = dv + 16
	goto H
ay:
	dy = he
	goto az
aA:
	hf = 1
	m.StepsLeft = b - 1
	nR = Fn6989(m, ct, I, hf, dy)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == hf {
		p = d
		q = O
		r = e
		s = ct
		t = h
		u = c
		v = X
		w = dy
		x = j
		y = f
		z = i
		A = bn
		B = L
		C = 4
		goto a
	}
	dz = nR
	goto aB
aC:
	nU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cv = nU
	goto aD
aE:
	m.StepsLeft = b - 1
	nW = Fn6988(m, cv, I, dz)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		p = d
		q = O
		r = e
		s = dz
		t = h
		u = c
		v = X
		w = cv
		x = j
		y = f
		z = i
		A = bn
		B = L
		C = 5
		goto a
	}
	bQ = nW
	goto aF
aG:
	nZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if nZ == 0 {
		goto eb
	}
ec:
	dB = 0
	if bQ == dB {
		ai = O
		aj = bQ
		ak = h
		al = X
		am = cv
		aa = dB
		an = L
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	hh = base.B2i32(dC == 0)
	if dC == 0 {
		ai = O
		aj = bQ
		ak = h
		al = hh
		am = dC
		aa = dB
		an = L
		goto d
	}
	hi = hh
	hj = dC
	hk = dB
	goto aH
eb:
	dA = *(*int32)(unsafe.Add(a, _consts[34]))
	n0 = *(*int32)(unsafe.Add(a, uint32(dA+184)))
	n1 = *(*int32)(unsafe.Add(a, uint32(dA+44)))
	if n0 == n1 {
	}
	eS = dA + 48
	n2 = *(*int32)(unsafe.Add(a, uint32(eS)))
	hg = n2 - 1
	*(*int32)(unsafe.Add(a, uint32(eS))) = hg
	*(*int32)(unsafe.Add(a, uint32(c+24))) = hg
	n3 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if n3 == 0 {
		goto ed
	}
ee:
	goto ec
ed:
	*(*int32)(unsafe.Add(a, uint32(dA+44))) = 0
	goto ee
aJ:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cw = o
	af = 0
	Y = n5&15 - 7
	goto aK
aL:
	switch Y {
	case 0:
		ai = O
		aj = o
		ak = h
		al = cw
		am = aF
		aa = af
		an = Y
		goto d
	default:
		ah = O
		aG = cw
		Z = aF
		dJ = af
		goto a1
	case 4:
	}
	goto aM
aN:
	eT = 0
	hn = 2
	n8 = m.G1
	if n8 == hn {
		goto ef
	}
	bR = o
	dE = hn
	ho = eT
	hp = eT
eg:
	oh = m.G1
	if oh == 2 {
		goto eh
	}
	eU = eT
ei:
	oo = m.G1
	if oo == 0 {
		goto ej
	}
	dG = ho
	dH = hp
ek:
	or = m.G1
	hq = 0
	if base.B2i32(or == hq)|base.B2i32(eU == hq) != 0 {
		goto el
	}
	bo = dE
em:
	ou = m.G1
	if ou == 0 {
		goto en
	}
	eV = bR
	eW = dH
eo:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(eU == 1) != 0 {
		goto ep
	}
	hs = bo
eq:
	eX = hs
K:
	oB = m.G1
	if oB == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	oL = m.G1
	if oL == 1 {
		p = d
		q = O
		r = e
		s = o
		t = h
		u = c
		v = cw
		w = aF
		x = j
		y = f
		z = i
		A = af
		B = Y
		C = 6
		goto a
	}
	ag = hx
	goto aO
ef:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 16
	oc = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(oc)))
	od = *(*int32)(unsafe.Add(a, uint32(dD)))
	oe = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	of = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	og = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	bR = og
	dE = od
	ho = oe
	hp = of
	goto eg
M:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = hw
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = hu
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(dI)+12)) = hv
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 16
	hx = 0
	goto L
eh:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 4
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	eU = on
	goto ei
ej:
	op = m.G0
	dF = op - 16
	m.G0 = dF
	oq = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = oq
	dG = dF
	dH = dF + 12
	goto ek
el:
	m.StepsLeft = b - 1
	os = Fn6990(m, dE, bR, dH)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		ht = bR
		hu = dE
		hv = dH
		hw = 0
		goto M
	}
	bo = os
	goto em
en:
	if bo == 0 {
		goto es
	}
	ov = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if ov != 0 {
		eX = bo
		goto K
	}
	ow = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	eV = ox
	eW = ow
	goto eo
es:
	eX = 0
	goto K
ep:
	m.StepsLeft = b - 1
	oz = Fn6903(m, bo, eV, eW)
	a = m.M
	b = m.StepsLeft
	hr = 1
	oA = m.G1
	if oA == hr {
		ht = eV
		hu = bo
		hv = eW
		hw = hr
		goto M
	}
	hs = oz
	goto eq
er:
	m.G0 = dG + 16
	hx = eX
	goto L
aP:
	hy = oM
	goto aQ
aR:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(n == 7) != 0 {
		goto et
	}
	eY = O
eu:
	oQ = m.G1
	if oQ == 0 {
		aL = d
		ay = eY
		aM = e
		aN = o
		aO = h
		aP = ag
		aQ = aF
		aR = j
		aS = f
		aT = af
		aU = Y
		goto b
	}
	cx = eY
	goto aS
et:
	m.StepsLeft = b - 1
	oO = Fn6972(m, l, d, I, O, e, 0, f)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		p = d
		q = O
		r = e
		s = o
		t = h
		u = c
		v = ag
		w = aF
		x = j
		y = f
		z = i
		A = af
		B = Y
		C = 7
		goto a
	}
	eY = oO
	goto eu
aT:
	oS = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	bp = oS
	goto aU
aV:
	hz = oT
	goto aW
aX:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(n == 8) != 0 {
		goto ev
	}
	eZ = cx
ew:
	oX = m.G1
	if oX == 0 {
		aL = d
		ay = eZ
		aM = e
		aN = o
		aO = h
		aP = ag
		aQ = bp
		aR = j
		aS = f
		aT = af
		aU = Y
		goto b
	}
	e0 = eZ
	goto aY
ev:
	m.StepsLeft = b - 1
	oV = Fn6972(m, l, d, I, cx, e, 0, f)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		p = d
		q = cx
		r = e
		s = o
		t = h
		u = c
		v = ag
		w = bp
		x = j
		y = f
		z = i
		A = af
		B = Y
		C = 8
		goto a
	}
	eZ = oV
	goto ew
aZ:
	hA = 0
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if oZ&15 == 7 {
		ai = e0
		aj = o
		ak = h
		al = ag
		am = bp
		aa = hA
		an = Y
		goto d
	}
	hB = hA
	goto a0
a2:
	o1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = int32(uint32(o1)>>18) & 3
	if aH == 1 {
		ao = ah
		S = o
		cA = h
		ap = aG
		aq = Z
		ar = dJ
		as = aH
		goto g
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	if o2 == 2961 {
		ao = ah
		S = o
		cA = h
		ap = aG
		aq = Z
		ar = dJ
		as = aH
		goto g
	}
	hC = 1
	switch aH - 2 {
	case 0:
		ai = ah
		aj = o
		ak = h
		al = aG
		am = Z
		aa = hC
		an = aH
		goto d
	case 1:
	default:
		ao = ah
		S = o
		cA = h
		ap = aG
		aq = Z
		ar = hC
		as = aH
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	if bq == 0 {
		cy = bq
		goto r
	}
	if bq&3 != 0 {
		cy = bq
		goto r
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if o3&31 != 28 {
		cy = bq
		goto r
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	cy = o4
r:
	hD = 2
	if h == 10 {
		ai = ah
		aj = o
		ak = h
		al = cy
		am = Z
		aa = hD
		an = aH
		goto d
	}
	cz = cy
	dK = hD
	dL = aH
	goto a3
a4:
	m.StepsLeft = b - 1
	o6 = Fn4349(m, h, cz)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		p = d
		q = ah
		r = e
		s = o
		t = h
		u = c
		v = cz
		w = Z
		x = j
		y = f
		z = i
		A = dK
		B = dL
		C = 9
		goto a
	}
	dM = o6
	goto a5
a6:
	hE = o8
	goto a7
a8:
	m.StepsLeft = b - 1
	pa = Fn6972(m, l, d, I, ai, e, aa, f)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		p = d
		q = ai
		r = e
		s = aj
		t = ak
		u = c
		v = al
		w = am
		x = j
		y = f
		z = i
		A = aa
		B = an
		C = 10
		goto a
	}
	e1 = pa
	goto a9
ba:
	hF = base.B2i32(S == j)
	if S == j {
		aw = ao
		cC = S
		bx = hF
		by = ap
		bz = aq
		cD = j
		bA = ar
		bB = as
		goto n
	}
	cB = hF
	goto bb
bc:
	pf = m.G1
	if pf == 2 {
		goto ex
	}
	aI = l
ey:
	pm = m.G1
	if pm == 2 {
		goto ez
	}
	hG = 0
eA:
	pt = m.G1
	if pt == 0 {
		goto eB
	}
eC:
	px = m.G1
	hM = 0
	if base.B2i32(px == hM)|base.B2i32(hG == hM) != 0 {
		goto eD
	}
eE:
	qd = m.G1
	if qd == 0 {
		goto eF
	}
s:
	qo = m.G1
	if qo == 1 {
		p = d
		q = ao
		r = e
		s = S
		t = cB
		u = c
		v = ap
		w = aq
		x = j
		y = f
		z = i
		A = ar
		B = as
		C = 11
		goto a
	}
	goto bd
ex:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 4
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	aI = pl
	goto ey
eG:
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = 0
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	hT = 4
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + hT
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = aI
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + hT
	goto s
ez:
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp - 4
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	hG = ps
	goto eA
eB:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(aI+84))))
	if pu&2 != 0 {
		goto s
	}
	hH = aI + 104
	m.StepsLeft = b - 1
	Fn6364(m, hH)
	a = m.M
	b = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(hH)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aI+100)))
	if uint32(e2) < uint32(e3) {
		goto eH
	}
	hI = (e2-e3)>>2 + 1
eI:
	hJ = *(*int32)(unsafe.Add(a, uint32(aI+108)))
	hK = int32(uint32(hJ) >> 2)
	if hK == 0 {
		goto eJ
	}
	if uint32(hJ) < 8196 {
		goto eK
	}
	e4 = base.B2i32(uint32(hK-2048) < uint32(hI))
N:
	if e4 == 0 {
		goto s
	}
	hL = aI + 84
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	pw = pv | 2
	*(*uint8)(unsafe.Add(a, uint32(hL))) = uint8(pw)
	goto eC
eH:
	hI = (e3 - e2) >> 2
	goto eI
eJ:
	e4 = 0
	goto N
eK:
	e4 = 1
	goto N
eD:
	e5 = 0
	py = m.G1
	if py == 2 {
		goto eL
	}
	br = aI
	bS = e5
eM:
	pF = m.G1
	if pF == 2 {
		goto eN
	}
	dN = e5
eO:
	pM = m.G1
	if pM == 0 {
		goto eP
	}
	hO = e5
eQ:
	pO = m.G1
	if pO == 0 {
		goto eR
	}
	dO = bS
eS:
	pP = m.G1
	hP = 0
	if base.B2i32(pP == hP)|base.B2i32(dN == hP) != 0 {
		goto eT
	}
eU:
	pR = m.G1
	if pR == 0 {
		goto eV
	}
	e6 = dO
eW:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(dN == 1) != 0 {
		goto eX
	}
eY:
	pU = m.G1
	if pU == 0 {
		goto eZ
	}
	hR = e6
e0:
	pV = m.G1
	if pV == 0 {
		goto e1
	}
e2:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(dN == 2) != 0 {
		goto e3
	}
e4:
	p2 = m.G1
	if p2 == 0 {
		goto e5
	}
e6:
	qc = m.G1
	if qc == 1 {
		goto eG
	}
	goto eE
eL:
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB - 8
	pC = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(hN)))
	pE = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	br = pD
	bS = pE
	goto eM
t:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = e8
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = br
	*(*int32)(unsafe.Add(a, uint32(hS)+4)) = e7
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 8
	goto e6
eN:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 4
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	dN = pL
	goto eO
eP:
	m.StepsLeft = b - 1
	pN = Fn2726(m)
	a = m.M
	b = m.StepsLeft
	hO = pN
	goto eQ
eR:
	if hO != 0 {
		e6 = bS
		goto eW
	}
	if 2 <= uint32(bS) {
		hR = bS
		goto e0
	}
	dO = bS ^ 1
	goto eS
eT:
	m.StepsLeft = b - 1
	Fn6871(m, br, dO)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		e7 = dO
		e8 = 0
		goto t
	}
	goto eU
eV:
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	m.StepsLeft = b - 1
	Fn2289(m, 16910931, 0)
	a = m.M
	b = m.StepsLeft
	hQ = 1
	pT = m.G1
	if pT == hQ {
		e7 = e6
		e8 = hQ
		goto t
	}
	goto eY
eZ:
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	pW = 2
	*(*uint8)(unsafe.Add(a, uint32(br+84))) = uint8(pW)
	pX = *(*int32)(unsafe.Add(a, uint32(br+28)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX+16)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY+216)))
	*(*int32)(unsafe.Add(a, uint32(br+76))) = pZ
	goto e2
e3:
	m.StepsLeft = b - 1
	Fn2418(m, br, 6)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		e7 = hR
		e8 = 2
		goto t
	}
	goto e4
e5:
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	qq = Fn6917(m, l, d, I, ao, e, S, f)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		p = d
		q = ao
		r = e
		s = S
		t = cB
		u = c
		v = ap
		w = aq
		x = j
		y = f
		z = i
		A = ar
		B = as
		C = 12
		goto a
	}
	e9 = qq
	goto bf
bh:
	dQ = hU
	goto bi
bj:
	if dQ != 0 {
		at = dQ
		au = dP
		av = fa
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	qv = base.B2i32(aK == 0)
	if aK == 0 {
		at = qv
		au = dP
		av = aK
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	dS = base.B2i32(dR == 0)
	if dR == 0 {
		at = dR
		au = dS
		av = aK
		goto e
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	dT = qw&15 - 7
	switch dT {
	case 0:
		at = dT
		au = dS
		av = aK
		goto e
	default:
		aw = bs
		cC = dT
		bx = dS
		by = aJ
		bz = bt
		cD = aK
		bA = bu
		bB = bv
		goto n
	case 4:
	}
	fb = dT
	bT = dS
	dU = aK
	goto bk
bl:
	fc = 0
	hV = 2
	qy = m.G1
	if qy == hV {
		goto e7
	}
	bU = dU
	dW = hV
	hW = fc
	hX = fc
e8:
	qH = m.G1
	if qH == 2 {
		goto e9
	}
	fd = fc
fa:
	qO = m.G1
	if qO == 0 {
		goto fb
	}
	dY = hW
	dZ = hX
fc:
	qR = m.G1
	hY = 0
	if base.B2i32(qR == hY)|base.B2i32(fd == hY) != 0 {
		goto fd
	}
	bw = dW
fe:
	qU = m.G1
	if qU == 0 {
		goto ff
	}
	fe = bU
	ff = dZ
fg:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(fd == 1) != 0 {
		goto fh
	}
	h0 = bw
fi:
	fg = h0
O:
	q1 = m.G1
	if q1 == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	rb = m.G1
	if rb == 1 {
		p = d
		q = bs
		r = e
		s = fb
		t = bT
		u = c
		v = aJ
		w = bt
		x = dU
		y = f
		z = i
		A = bu
		B = bv
		C = 13
		goto a
	}
	bV = h5
	goto bm
e7:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 16
	qC = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(qC)))
	qD = *(*int32)(unsafe.Add(a, uint32(dV)))
	qE = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	qG = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	bU = qG
	dW = qD
	hW = qE
	hX = qF
	goto e8
Q:
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = h4
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 + 4
	q7 = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = h2
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = h1
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = h3
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + 16
	h5 = 0
	goto P
e9:
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK - 4
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	fd = qN
	goto fa
fb:
	qP = m.G0
	dX = qP - 16
	m.G0 = dX
	qQ = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = qQ
	dY = dX
	dZ = dX + 12
	goto fc
fd:
	m.StepsLeft = b - 1
	qS = Fn6990(m, dW, bU, dZ)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		h1 = bU
		h2 = dW
		h3 = dZ
		h4 = 0
		goto Q
	}
	bw = qS
	goto fe
ff:
	if bw == 0 {
		goto fk
	}
	qV = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	if qV != 0 {
		fg = bw
		goto O
	}
	qW = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	qX = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	fe = qX
	ff = qW
	goto fg
fk:
	fg = 0
	goto O
fh:
	m.StepsLeft = b - 1
	qZ = Fn6903(m, bw, fe, ff)
	a = m.M
	b = m.StepsLeft
	hZ = 1
	q0 = m.G1
	if q0 == hZ {
		h1 = fe
		h2 = bw
		h3 = ff
		h4 = hZ
		goto Q
	}
	h0 = qZ
	goto fi
fj:
	m.G0 = dY + 16
	h5 = fg
	goto P
bn:
	rd = base.B2i32(bV == 0)
	if bV == 0 {
		at = rd
		au = bT
		av = bV
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	re = base.B2i32(bW == 0)
	if bW == 0 {
		at = re
		au = bT
		av = bW
		goto e
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	h7 = base.B2i32(h6&15 != 7)
	if h6&15 != 7 {
		aw = bs
		cC = h7
		bx = bT
		by = aJ
		bz = bt
		cD = bW
		bA = bu
		bB = bv
		goto n
	}
	h8 = h7
	h9 = bW
	goto bo
bp:
	m.StepsLeft = b - 1
	rg = Fn6972(m, l, d, I, bs, e, aJ, f)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		p = d
		q = bs
		r = e
		s = at
		t = au
		u = c
		v = aJ
		w = bt
		x = av
		y = f
		z = i
		A = bu
		B = bv
		C = 14
		goto a
	}
	fh = rg
	goto bq
br:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(l+84))))
	if rk&2 == 0 {
		goto fl
	}
fm:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aw
	if cN != 0 {
		goto fn
	}
	fl = 0
fo:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fl
	cE = base.B2i32(aw < 129)
	cF = fl
	goto bs
fl:
	ia = l + 104
	m.StepsLeft = b - 1
	Fn6364(m, ia)
	a = m.M
	b = m.StepsLeft
	fi = *(*int32)(unsafe.Add(a, uint32(ia)))
	fj = *(*int32)(unsafe.Add(a, uint32(l+100)))
	if uint32(fi) < uint32(fj) {
		goto fp
	}
	ib = (fi-fj)>>2 + 1
fq:
	ic = *(*int32)(unsafe.Add(a, uint32(l+108)))
	id = int32(uint32(ic) >> 2)
	if id == 0 {
		goto fr
	}
	if uint32(ic) < 8196 {
		goto fs
	}
	fk = base.B2i32(uint32(id-2048) < uint32(ib))
R:
	if fk != 0 {
		it = d
		iu = aw
		iv = e
		iw = cC
		ix = bx
		iy = by
		iz = bz
		iA = cD
		iB = f
		iC = bA
		iD = bB
		goto bE
	}
	goto fm
fp:
	ib = (fj - fi) >> 2
	goto fq
fr:
	fk = 0
	goto R
fs:
	fk = 1
	goto R
fn:
	fl = 64
	goto fo
bt:
	if cE != 0 {
		bY = aw
		cK = e
		fr = cE
		eb = bx
		cL = cF
		goto v
	}
	ie = 8
	rm = *(*int32)(unsafe.Add(a, uint32(i+ie)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm+ie)))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(rn))))
	if ro&15 != 0 {
		bY = aw
		cK = e
		fr = cE
		eb = bx
		cL = cF
		goto v
	}
	d1 = c + 80
	d2 = c + 88
	d3 = c + 92
	goto bu
bv:
	fm = 0
	rq = m.G1
	if rq == 2 {
		goto ft
	}
	cG = d1
	cH = e
	bX = d2
	ax = d3
	fn = f
	ig = fm
	fo = fm
fu:
	rC = m.G1
	if rC == 2 {
		goto fv
	}
	cI = fm
fw:
	rJ = m.G1
	if rJ == 0 {
		goto fx
	}
	d4 = ig
fy:
	rM = m.G1
	ih = 0
	if base.B2i32(rM == ih)|base.B2i32(cI == ih) != 0 {
		goto fz
	}
	bD = d4
fA:
	rP = m.G1
	if rP == 0 {
		goto fB
	}
	cJ = fo
fC:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(cI == 1) != 0 {
		goto fD
	}
	d5 = cH
fE:
	rU = m.G1
	rV = m.G1
	if rV != 0 {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = bD
	*(*int32)(unsafe.Add(a, uint32(ax))) = 2
	ij = base.B2i32(fn == 0)
fG:
	if ij != 0 {
		goto fH
	}
	ik = 1
fI:
	if ik != 0 {
		goto fJ
	}
	fq = ax
fK:
	r0 = m.G1
	if r0 == 0 {
		goto fL
	}
fM:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(cI == 3) != 0 {
		goto fN
	}
	il = fq
fO:
	im = il
fP:
	r5 = m.G1
	if r5 == 0 {
		goto fQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	sf = m.G1
	if sf == 1 {
		p = d
		q = d1
		r = e
		s = d2
		t = d3
		u = c
		v = by
		w = bz
		x = cF
		y = f
		z = i
		A = bA
		B = bB
		C = 15
		goto a
	}
	io = in
	goto bw
ft:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 28
	ru = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ru)))
	rv = *(*int32)(unsafe.Add(a, uint32(bC)))
	rw = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	rx = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ry = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	rz = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	rA = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	rB = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	cG = rv
	cH = rB
	bX = rw
	ax = rx
	fn = ry
	ig = rz
	fo = rA
	goto fu
m:
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = ea
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa + 4
	sb = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = cG
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = fn
	*(*int32)(unsafe.Add(a, uint32(bE)+20)) = d8
	*(*int32)(unsafe.Add(a, uint32(bE)+24)) = d9
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se + 28
	in = 0
	goto S
fv:
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF - 4
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	cI = rI
	goto fw
fx:
	rK = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = rK | 1
	rL = *(*int32)(unsafe.Add(a, uint32(ax)))
	d4 = rL
	goto fy
fz:
	m.StepsLeft = b - 1
	rN = Fn1345(m, d4)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		d6 = cH
		d7 = ax
		d8 = d4
		d9 = fo
		ea = 0
		goto m
	}
	bD = rN
	goto fA
fB:
	rQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	cJ = rQ
	goto fC
fD:
	m.StepsLeft = b - 1
	rS = Fn1355(m, bD, cH, cJ)
	a = m.M
	b = m.StepsLeft
	ii = 1
	rT = m.G1
	if rT == ii {
		d6 = cH
		d7 = ax
		d8 = bD
		d9 = cJ
		ea = ii
		goto m
	}
	d5 = rS
	goto fE
fF:
	ij = d5
	goto fG
fH:
	ik = rU
	goto fI
fJ:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(cI == 2) != 0 {
		goto fR
	}
	fp = ax
fS:
	rZ = m.G1
	if rZ == 0 {
		im = fp
		goto fP
	}
	fq = fp
	goto fK
fR:
	m.StepsLeft = b - 1
	rX = Fn1356(m, bD)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		d6 = d5
		d7 = ax
		d8 = bD
		d9 = cJ
		ea = 2
		goto m
	}
	fp = rX
	goto fS
fL:
	r1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = r1 | 64
	goto fM
fN:
	m.StepsLeft = b - 1
	r3 = Fn3016(m)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		d6 = d5
		d7 = fq
		d8 = bD
		d9 = cJ
		ea = 3
		goto m
	}
	il = r3
	goto fO
fQ:
	*(*int32)(unsafe.Add(a, uint32(cG+4))) = im
	in = cG
	goto S
bx:
	sh = *(*int32)(unsafe.Add(a, uint32(c)+88))
	si = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ip = si
	iq = sh
	goto by
bz:
	fs = l + 80
	ir = *(*int32)(unsafe.Add(a, uint32(fs)))
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(fs))) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 303130
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+73)) = ec
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ir
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 44
	ed = c + 52
	ft = fs
	fu = ir
	goto bA
bB:
	m.StepsLeft = b - 1
	sl = Fn6974(m, l, ed, cK)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		p = ed
		q = bY
		r = cK
		s = ft
		t = eb
		u = c
		v = by
		w = bz
		x = cL
		y = fu
		z = i
		A = bA
		B = bB
		C = 16
		goto a
	}
	is = sl
	goto bC
bD:
	m.G0 = c + 96
	m.StepsLeft = b
	return ay
bF:
	fv = l + 84
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	iE = sp | 2
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(iE)
	iF = iE
	iG = fv
	goto bG
bH:
	fw = 0
	sr = m.G1
	if sr == 2 {
		goto fT
	}
	bF = l
	bZ = fw
fU:
	sy = m.G1
	if sy == 2 {
		goto fV
	}
	ee = fw
fW:
	sF = m.G1
	if sF == 0 {
		goto fX
	}
	iI = fw
fY:
	sH = m.G1
	if sH == 0 {
		goto fZ
	}
	ef = bZ
f0:
	sI = m.G1
	iJ = 0
	if base.B2i32(sI == iJ)|base.B2i32(ee == iJ) != 0 {
		goto f1
	}
f2:
	sK = m.G1
	if sK == 0 {
		goto f3
	}
	fx = ef
f4:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(ee == 1) != 0 {
		goto f5
	}
f6:
	sN = m.G1
	if sN == 0 {
		goto f7
	}
	iL = fx
f8:
	sO = m.G1
	if sO == 0 {
		goto f9
	}
ga:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(ee == 2) != 0 {
		goto gb
	}
gc:
	sV = m.G1
	if sV == 0 {
		goto gd
	}
ge:
	s5 = m.G1
	if s5 == 1 {
		p = iF
		q = iu
		r = iv
		s = iw
		t = ix
		u = iG
		v = iy
		w = iz
		x = iA
		y = iB
		z = i
		A = iC
		B = iD
		C = 17
		goto a
	}
	goto bI
fT:
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su - 8
	sv = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(sv)))
	sw = *(*int32)(unsafe.Add(a, uint32(iH)))
	sx = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	bF = sw
	bZ = sx
	goto fU
u:
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = fz
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 4
	s1 = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = bF
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = fy
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 + 8
	goto ge
fV:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 4
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	ee = sE
	goto fW
fX:
	m.StepsLeft = b - 1
	sG = Fn2726(m)
	a = m.M
	b = m.StepsLeft
	iI = sG
	goto fY
fZ:
	if iI != 0 {
		fx = bZ
		goto f4
	}
	if 2 <= uint32(bZ) {
		iL = bZ
		goto f8
	}
	ef = bZ ^ 1
	goto f0
f1:
	m.StepsLeft = b - 1
	Fn6871(m, bF, ef)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		fy = ef
		fz = 0
		goto u
	}
	goto f2
f3:
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	m.StepsLeft = b - 1
	Fn2289(m, 16910931, 0)
	a = m.M
	b = m.StepsLeft
	iK = 1
	sM = m.G1
	if sM == iK {
		fy = fx
		fz = iK
		goto u
	}
	goto f6
f7:
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	sP = 2
	*(*uint8)(unsafe.Add(a, uint32(bF+84))) = uint8(sP)
	sQ = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ+16)))
	sS = *(*int32)(unsafe.Add(a, uint32(sR+216)))
	*(*int32)(unsafe.Add(a, uint32(bF+76))) = sS
	goto ga
gb:
	m.StepsLeft = b - 1
	Fn2418(m, bF, 6)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == 1 {
		fy = iL
		fz = 2
		goto u
	}
	goto gc
gd:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, mM, mN, mO, mP, mQ, d, mR, mS, mT, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf int32
	var ng, h, cA, v, cB, w, i, hn, aV, aW, bn, ho, bo, aX, hp, bp int32
	var hq, bT, aY, aZ, a0, a1, bU, a2, a3, cC, a4, nh, ni, nj, nk, nl int32
	var nm, nn, y, no, hr, hs, dJ, ht, hu, dK, l, cD, c, g, o, np int32
	var dL, hv, hw, hx, dM, dN, hy, hz, hA, dO, hB, cE, cF, hC, bV, cG int32
	var hD, hE, cH, hF, hG, hH, cI, dP, hI, dQ, dR, hJ, hK, hL, hM, hN int32
	var dS, dT, dU, dV, hO, hP, dW, nq, hQ, at, cJ, I, nr, cK, hR, hS int32
	var bq, dX, ns, hT, hU, hV, hW, hX, hY, hZ, au, h0, h1, a5, bW, bX int32
	var bY, bZ, h2, br, b0, h3, cL, cM, a6, h4, bs, dY, h5, cN, cO, nt int32
	var h6, dZ, nu, h7, b1, cP, b2, bt, nv, h8, nw, nx, cQ, a7, bu, d0 int32
	var h9, d1, b3, cR, ia, ib, ic, id, ie, ig, cS, d2, ih, d3, d4, d5 int32
	var bv, a8, cT, b4, ny, nz, ii, bw, bx, by, bz, bA, bB, ij, ik, il int32
	var cU, im, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, nA, ei int32
	var a9, ba, ej, b5, bC, in, cV, bD, bE, cW, bF, ek, el, em, en, eo int32
	var b6, bb, nB, r, nC, io, nD, nE, ip, ep, iq, eq, bc, ap, bG, bd int32
	var be, bf, nF, nG, nH, bH, ir, aq, nI, is, er, cX, it, es, et, b7 int32
	var cY, iu, iv, iw, ix, iy, iz, iA, cZ, nJ, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, nK, iB, nL int32
	var nM, nN, nO, nP, nQ, nR, iC, nS, nT, nU, nV, nW, nX, nY, iD, nZ int32
	var n0, bI, eN, n1, iE, n2, n3, n4, n5, n6, n7, n8, n9, iF, oa, ob int32
	var oc, od, oe, of, og, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, oh, iG, oi, oj, ok, ol, om, on int32
	var oo, iH, op, oq, or, os, ot, ou, ov, iI, ow, ox, bJ, e7, oy, iJ int32
	var oz, oA, oB, oC, oD, oE, oF, oG, iK, oH, oI, oJ, oK, oL, oM, oN int32
	var e8, iL, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, b8, fl int32
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, oO, iM, iN, iO, iP int32
	var iQ, fx, iR, iS, iT, fy, iU, iV, iW, iX, iY, iZ, i0, i1, fz, i2 int32
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, oP, jc, fA, jd, je, jf, jg int32
	var s, jh, J, c0, K, n, c1, b9, ca, e, z, D, c2, L, ji, cb int32
	var bg, jj, c3, E, p, t, x, A, B, F, G, oQ, c4, cc, jk, jl int32
	var jm, jn, c5, c6, c7, jo, oR, jp, c8, fB, c9, fC, C, H, oS, jq int32
	var fD, jr, js, da, jt, ju, cd, db, jv, jw, jx, jy, jz, jA, jB, fE int32
	var oT, jC, oU, oV, oW, oX, oY, oZ, o0, jD, o1, o2, o3, o4, o5, o6 int32
	var o7, jE, o8, o9, bK, fF, pa, jF, pb, pc, pd, pe, pf, pg, ph, pi int32
	var jG, pj, pk, pl, pm, pn, po, pp, jH, ce, fG, fH, fI, fJ, pq, jI int32
	var jJ, jK, jL, jM, fK, jN, jO, pr, jP, fL, jQ, jR, jS, jT, jU, jV int32
	var dc, cf, cg, dd, ps, de, ch, jW, jX, jY, df, dg, jZ, j0, j1, pt int32
	var j2, ci, k, dh, di, u, q, pu, pv, pw, px, cj, dj, j3, ck, j4 int32
	var cl, cm, dk, j5, j6, j7, dl, j8, cn, j9, ka, dm, dn, kb, fM, fN int32
	var kc, kd, co, do, ke, kf, kg, fO, fP, kh, ki, kj, kk, kl, fQ, py int32
	var km, pz, pA, pB, pC, pD, pE, pF, kn, pG, pH, pI, pJ, pK, pL, pM int32
	var ko, pN, pO, bL, fR, pP, kp, pQ, pR, pS, pT, pU, pV, pW, pX, kq int32
	var pY, pZ, p0, p1, p2, p3, p4, fS, fT, fU, fV, fW, fX, fY, p5, kr int32
	var p6, p7, p8, p9, qa, qb, qc, ks, qd, qe, qf, qg, qh, qi, qj, kt int32
	var qk, ql, bM, fZ, qm, ku, qn, qo, qp, qq, qr, qs, qt, qu, kv, qv int32
	var qw, qx, qy, qz, qA, qB, f0, f1, f2, f3, f4, f5, dp, f6, f7, qC int32
	var kw, kx, f8, ky, kz, kA, kB, kC, kD, qD, f9, kE, ga, kF, kG, kH int32
	var gb, gc, dq, cp, dr, ds, dt, du, dv, qE, kI, cq, kJ, kK, dw, dx int32
	var kL, gd, ge, gf, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, bN, bO int32
	var qF, gg, kW, kX, kY, bh, cr, gh, gi, gj, bi, qG, kZ, k0, gk, k1 int32
	var k2, k3, gl, bP, gm, bj, bk, gn, gp, cs, dy, k4, k5, k6, k7, k8 int32
	var k9, la, gq, lb, lc, ld, gr, gs, gt, dz, bQ, ct, cu, bl, cv, cw int32
	var le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt int32
	var av, aw, ax, ay, az, ar, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, as, aT, qH, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, qI, lu, lv, lw, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR int32
	var lS, lT, lU, qJ, lV, qK, qL, qM, qN, qO, qP, qQ, lW, qR, qS, qT int32
	var qU, qV, qW, qX, lX, qY, qZ, bR, gV, q0, lY, q1, q2, q3, q4, q5 int32
	var q6, q7, q8, lZ, q9, ra, rb, rc, rd, re, rf, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, rg, rh, ri, rj, rk, rl, f, rm, rn, ro int32
	var rp, bm, l6, l7, l8, rq, rr, rs, l9, rt, ma, ru, rv, mb, gW, mc int64
	var rw, rx, ry, md, gX, gY, dA, me, mf, rz, rA, mg, rB, mh, rC, mi int64
	var gZ, mj, rD, rE, g0, g1, rF, cx, bS, g2, cy, mk, rG, rH, ml, rI int64
	var mm, rJ, mn, mo, g3, g4, g5, g6, rK, rL, g7, mp, dB, rM, cz, dC int64
	var g8, mq, rN, rO, mr, rP, ms, rQ, mt, mu, g9, ha, rR, rS, hb, mv int64
	var dD, rT, dE, dF, dG, mw, rU, mx, rV, hc, my, hd, mz, rW, mA, rX int64
	var mB, mC, he, hf, hg, rY, hh, mD, dH, hi, mE, mF, rZ, r0, mG, r1 int64
	var mH, r2, mI, hj, mJ, r3, r4, hk, hl, r5, dI, mK, aU, hm, mL, ao int64
	_, _, _, _, _, _ = n2, oz, pb, pQ, qn, q1
	j = 0
	mM = m.G1
	if mM == 2 {
		goto g
	}
	h = l0
	cA = l1
	v = l2
	cB = l3
	w = l4
	i = l5
	hn = j
	aV = j
	aW = j
	bn = j
	ho = j
	bo = j
	aX = j
	hp = j
	bp = j
	hq = j
	bT = j
	aY = j
	aZ = j
	a0 = j
	a1 = j
	bU = j
	a2 = j
	a3 = j
	cC = j
	a4 = j
	bm = 0
h:
	nh = m.G1
	if nh == 2 {
		goto i
	}
	y = j
j:
	no = m.G1
	if no == 0 {
		goto k
	}
	dK = cA
	l = cB
	cD = hn
	c = ho
	g = hp
	o = hq
l:
	np = m.G1
	if np == 0 {
		goto m
	}
	at = dK
	cJ = cD
	I = cC
n:
	nr = m.G1
	if nr == 0 {
		goto o
	}
	hW = at
	hX = v
	hY = w
	hZ = cJ
	au = bn
	h0 = bo
	h1 = bp
	a5 = bT
	bW = a0
	bX = bU
	bY = a2
	bZ = a4
p:
	h2 = hW
	br = hX
	b0 = hY
	h3 = hZ
	cL = aV
	cM = aW
	a6 = h0
	h4 = aX
	bs = h1
	dY = aY
	h5 = aZ
	cN = a1
	cO = a3
	dA = bm
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = m.G1
	if nt == 0 {
		goto r
	}
	b1 = h2
	cP = h3
	b2 = h4
	bt = h5
s:
	nv = m.G1
	h8 = 0
	if base.B2i32(nv == h8)|base.B2i32(y == h8) != 0 {
		goto t
	}
u:
	nx = m.G1
	if nx == 0 {
		goto v
	}
	d6 = b1
	d7 = br
	d8 = b0
	d9 = cP
	ea = cL
	eb = cM
	ec = a6
	ed = b2
	ee = bs
	ef = dY
	eg = cN
	eh = cO
	g2 = dA
w:
	nA = m.G1
	if nA == 0 {
		av = h
		aw = d6
		ax = d7
		ay = l
		az = d8
		ar = i
		aA = d9
		aB = ea
		aC = eb
		aD = au
		aE = c
		aF = ec
		aG = ed
		aH = g
		aI = ee
		aJ = o
		aK = a5
		aL = ef
		aM = bt
		aN = y
		aO = bW
		aP = eg
		aQ = bX
		aR = bY
		aS = eh
		as = I
		aT = bZ
		aU = g2
		goto b
	}
	ei = d6
	a9 = d7
	ba = d8
	ej = d9
	b5 = ea
	bC = eb
	in = au
	cV = ec
	bD = ed
	bE = ee
	cW = a5
	bF = ef
	ek = bt
	el = bW
	em = eg
	en = bX
	eo = bY
	b6 = eh
	bb = bZ
	cy = g2
x:
	nB = m.G1
	if nB != 0 {
		goto y
	}
	r = int32(uint32(c) >> 1)
z:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(y == 1) != 0 {
		goto A
	}
B:
	nE = m.G1
	if nE == 0 {
		goto C
	}
	eq = ei
	bc = ej
	ap = ek
	bG = el
	bd = em
	be = en
	bf = eo
D:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(y == 2) != 0 {
		goto E
	}
F:
	nH = m.G1
	if nH == 0 {
		goto G
	}
	eu = eq
	ev = a9
	ew = ba
	ex = bc
	ey = b5
	ez = bC
	eA = r
	eB = cV
	eC = bD
	eD = bE
	eE = cW
	eF = bF
	eG = ap
	eH = bG
	eI = bd
	eJ = be
	eK = bf
	eL = b6
	eM = bb
	g3 = cy
H:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(y == 3) != 0 {
		goto I
	}
J:
	og = m.G1
	if og == 0 {
		goto K
	}
	eO = eu
	eP = ev
	eQ = ew
	eR = ex
	eS = ey
	eT = ez
	eU = eA
	eV = eB
	eW = eC
	eX = eD
	eY = eE
	eZ = eF
	e0 = eG
	e1 = eH
	e2 = eI
	e3 = eJ
	e4 = eK
	e5 = eL
	e6 = eM
	g4 = g3
L:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(y == 4) != 0 {
		goto M
	}
N:
	oN = m.G1
	if oN == 0 {
		goto O
	}
	e8 = h
	iL = eO
	e9 = eP
	fa = l
	fb = eQ
	fc = i
	fd = eR
	fe = eS
	ff = eT
	fg = eU
	fh = c
	fi = eV
	fj = eW
	fk = g
	b8 = eX
	fl = o
	fm = eY
	fn = eZ
	fo = e0
	fp = y
	fq = e1
	fr = e2
	fs = e3
	ft = e4
	fu = e5
	fv = I
	fw = e6
	g5 = g4
P:
	oO = m.G1
	if oO == 0 {
		goto Q
	}
	iN = iL
R:
	iO = e8
	iP = iN
	iQ = e9
	fx = fa
	iR = fb
	iS = fc
	iT = fd
	fy = fe
	iU = ff
	iV = fg
	iW = fh
	iX = fi
	iY = fj
	iZ = fk
	i0 = b8
	i1 = fl
	fz = fm
	i2 = fn
	i3 = fo
	i4 = fp
	i5 = fq
	i6 = fr
	i7 = fs
	i8 = ft
	i9 = fu
	ja = fv
	jb = fw
	g6 = g5
S:
	oP = m.G1
	if oP == 0 {
		goto T
	}
	je = iP
	jf = iT
	jg = iU
	mp = g6
U:
	s = iO
	jh = je
	J = iQ
	c0 = fx
	K = iR
	n = iS
	c1 = jf
	b9 = fy
	ca = jg
	e = iV
	z = iW
	D = iX
	c2 = iY
	L = iZ
	ji = i0
	cb = i1
	bg = fz
	jj = i2
	c3 = i3
	E = i4
	p = i5
	t = i6
	x = i7
	A = i8
	B = i9
	F = ja
	G = jb
	dB = mp
V:
	oQ = m.G1
	if oQ == 0 {
		goto W
	}
	c8 = jh
	fB = c0
	c9 = c1
	fC = b9
	C = ji
	H = jj
	g8 = dB
X:
	oS = m.G1
	if oS|c8 == 0 {
		goto Y
	}
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(E == 5) != 0 {
		goto Z
	}
aa:
	pp = m.G1
	if pp == 0 {
		goto ab
	}
	jH = c8
	ce = fB
	fG = c9
	fH = fC
	fI = ca
	fJ = c2
	g9 = g8
ac:
	pq = m.G1
	if pq == 0 {
		goto ad
	}
	jJ = jH
ae:
	jK = jJ
	jL = ce
	jM = fG
	fK = fH
	jN = fI
	jO = fJ
	ha = g9
af:
	pr = m.G1
	if pr == 0 {
		goto ag
	}
	jR = jK
	jS = jM
	jT = jN
	mv = ha
ah:
	jU = jR
	jV = jL
	dc = jS
	cf = fK
	cg = jT
	dd = jO
	dD = mv
ai:
	ps = m.G1
	if ps == 0 {
		goto aj
	}
	ci = jU
	k = jV
	dh = dc
	di = cf
	u = cb
	q = c3
	dG = dD
ak:
	pu = m.G1
	if pu == 0 {
		goto al
	}
am:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(E == 6) != 0 {
		goto an
	}
ao:
	px = m.G1
	if px == 0 {
		goto ap
	}
aq:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(E == 7) != 0 {
		goto ar
	}
as:
	p4 = m.G1
	if p4 == 0 {
		goto at
	}
	fS = ci
	fT = dh
	fU = di
	fV = cg
	fW = dd
	fX = bg
	fY = H
	he = dG
au:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(E == 8) != 0 {
		goto av
	}
aw:
	qB = m.G1
	if qB == 0 {
		goto ax
	}
	f0 = fS
	f1 = fT
	f2 = fU
	f3 = fV
	f4 = D
	f5 = fW
	dp = C
	f6 = fX
	f7 = fY
	hf = he
ay:
	qC = m.G1
	if qC|dp == 0 {
		gb = f0
		gc = f1
		dq = f2
		cp = f3
		dr = f4
		ds = f5
		dt = dp
		du = f6
		dv = f7
		dH = hf
		goto az
	}
	kw = f0
	kx = f1
	f8 = f2
	ky = f3
	kz = f4
	kA = f5
	kB = dp
	kC = f6
	kD = f7
	hg = hf
aA:
	qD = m.G1
	if qD == 0 {
		goto aB
	}
	kF = kw
	kG = kx
	kH = ky
	mD = hg
aC:
	gb = kF
	gc = kG
	dq = f8
	cp = kH
	dr = kz
	ds = kA
	dt = kB
	du = kC
	dv = kD
	dH = mD
az:
	qE = m.G1
	if qE == 0 {
		goto aD
	}
	kM = gb
	kN = gc
	kO = dq
aE:
	kP = kM
	kQ = kN
	kR = kO
	kS = cp
	kT = dr
	kU = ds
	kV = dt
	bN = du
	bO = dv
	hi = dH
aF:
	qF = m.G1
	if qF == 0 {
		goto aG
	}
	li = kP
	lj = J
	lk = K
	ll = kQ
	lm = kR
	ln = kS
	lo = z
	lp = kT
	lq = kU
	lr = L
	ls = kV
	lt = u
	mK = hi
aH:
	av = s
	aw = li
	ax = lj
	ay = k
	az = lk
	ar = n
	aA = ll
	aB = lm
	aC = ln
	aD = e
	aE = lo
	aF = lp
	aG = lq
	aH = lr
	aI = ls
	aJ = lt
	aK = bN
	aL = bO
	aM = q
	aN = E
	aO = p
	aP = t
	aQ = x
	aR = A
	aS = B
	as = F
	aT = G
	aU = mK
b:
	qH = m.G1
	if qH == 0 {
		goto aI
	}
aJ:
	gu = av
	gv = aw
	gw = ax
	gx = ay
	gy = az
	gz = ar
	gA = aA
	gB = aB
	gC = aC
	gD = aD
	gE = aE
	gF = aF
	gG = aG
	gH = aH
	gI = aI
	gJ = aJ
	gK = aK
	gL = aL
	gM = aM
	gN = aN
	gO = aO
	gP = aP
	gQ = aQ
	gR = aR
	gS = aS
	gT = as
	gU = aT
	hm = aU
f:
	qI = m.G1
	if qI == 0 {
		goto aK
	}
	lu = gu
	lv = gv
	lw = gw
	lx = gx
	ly = gy
	lz = gz
	lA = gA
	lB = gB
	lC = gC
	lD = gD
	lE = gE
	lF = gF
	lG = gG
	lH = gH
	lI = gI
	lJ = gJ
	lK = gK
	lL = gL
	lM = gM
	lN = gN
	lO = gO
	lP = gP
	lQ = gQ
	lR = gR
	lS = gS
	lT = gT
	lU = gU
	mL = hm
aL:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(lN == 9) != 0 {
		goto aM
	}
aN:
	rf = m.G1
	if rf == 0 {
		goto aO
	}
	m.StepsLeft = b
	return
g:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 112
	mQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, uint32(d)))
	mS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	rp = *(*int64)(unsafe.Add(a, uint32(d)+28))
	mX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	mY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	mZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m4 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m5 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	m7 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	m8 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	na = *(*int32)(unsafe.Add(a, uint32(d)+88))
	nb = *(*int32)(unsafe.Add(a, uint32(d)+92))
	nc = *(*int32)(unsafe.Add(a, uint32(d)+96))
	nd = *(*int32)(unsafe.Add(a, uint32(d)+100))
	ne = *(*int32)(unsafe.Add(a, uint32(d)+104))
	nf = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ng = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = mR
	cA = ng
	v = mS
	cB = mT
	w = mU
	i = mV
	hn = mW
	aV = mX
	aW = mY
	bn = mZ
	ho = m0
	bo = m1
	aX = m2
	hp = m3
	bp = m4
	hq = m5
	bT = m6
	aY = m7
	aZ = m8
	a0 = m9
	a1 = na
	bU = nb
	a2 = nc
	a3 = nd
	cC = ne
	a4 = nf
	bm = rp
	goto h
a:
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = an
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 4
	rl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = am
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 112
	m.StepsLeft = b
	return
i:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	y = nn
	goto j
k:
	hr = base.B2i32(uint32(v) < uint32(w))
	if hr == 0 {
		goto aP
	}
	hs = cB
	dJ = v
	ht = cA
	hu = w
aQ:
	dK = base.B2i32(23 < uint32(dJ))
	l = hs
	cD = hr
	c = dJ
	g = hu
	o = ht
	goto l
aP:
	hs = cA
	dJ = w
	ht = cB
	hu = v
	goto aQ
m:
	if dK != 0 {
		nq = *(*int32)(unsafe.Add(a, uint32(i)))
		hQ = c << 1
		at = hQ
		cJ = base.B2i32(uint32(g) < uint32(hQ))
		I = nq
		goto n
	}
	dL = (v + w) << 2
	if dL != 0 {
		goto aR
	}
aS:
	if c == 0 {
		gu = h
		gv = dL
		gw = v
		gx = l
		gy = w
		gz = i
		gA = cD
		gB = aV
		gC = aW
		gD = bn
		gE = c
		gF = bo
		gG = aX
		gH = g
		gI = bp
		gJ = o
		gK = bT
		gL = aY
		gM = aZ
		gN = y
		gO = a0
		gP = a1
		gQ = bU
		gR = a2
		gS = a3
		gT = cC
		gU = a4
		hm = bm
		goto f
	}
	hv = g<<2 + h
	hw = g & -2
	hx = g & 1
	dM = h
	dN = 0
	hy = cD
	hz = aV
	hA = aW
	dO = aX
	l6 = bm
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = 0
	cE = dN << 2
	if g != 0 {
		goto aU
	}
	hN = hB
	dS = hy
	dT = hz
	dU = hA
	dV = dO
	gY = l6
	hO = hB
aV:
	*(*int32)(unsafe.Add(a, uint32(cE+hv))) = hO
	hP = dM + 4
	dW = dN + 1
	if c != dW {
		dM = hP
		dN = dW
		hy = dS
		hz = dT
		hA = dU
		dO = dV
		l6 = gY
		goto aT
	}
	gu = h
	gv = hN
	gw = hP
	gx = l
	gy = dW
	gz = hx
	gA = dS
	gB = dT
	gC = dU
	gD = hv
	gE = c
	gF = hw
	gG = dV
	gH = g
	gI = cE
	gJ = o
	gK = bT
	gL = aY
	gM = aZ
	gN = y
	gO = a0
	gP = a1
	gQ = bU
	gR = a2
	gS = a3
	gT = cC
	gU = a4
	hm = gY
	goto f
aR:
	base.MemoryFill(m, h, int32(0), dL)
	goto aS
aU:
	cF = cE + o
	l7 = 0
	hC = 0
	if g != 1 {
		goto aW
	}
	dP = hC
	hI = dO
	mc = l7
aX:
	dQ = dP << 2
	dR = dQ + (h + cE)
	rw = int64(*(*uint32)(unsafe.Add(a, uint32(dR))))
	rx = int64(*(*uint32)(unsafe.Add(a, uint32(dQ+l))))
	ry = int64(*(*uint32)(unsafe.Add(a, uint32(cF))))
	md = rx*ry + (rw + mc)
	*(*uint32)(unsafe.Add(a, uint32(dR))) = uint32(md)
	hJ = dQ
	hK = dR
	hL = dP
	hM = hI
	gX = int64(uint64(md) >> 32)
aY:
	hN = hJ
	dS = hK
	dT = cF
	dU = hL
	dV = hM
	gY = gX
	hO = base.I32_wrap_i64(gX)
	goto aV
aW:
	bV = dM
	cG = l
	hD = hC
	l8 = l7
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rq = int64(*(*uint32)(unsafe.Add(a, uint32(bV))))
	rr = int64(*(*uint32)(unsafe.Add(a, uint32(cG))))
	rs = int64(*(*uint32)(unsafe.Add(a, uint32(cF))))
	l9 = rq + l8 + rr*rs
	*(*uint32)(unsafe.Add(a, uint32(bV))) = uint32(l9)
	hE = 4
	cH = bV + hE
	rt = int64(*(*uint32)(unsafe.Add(a, uint32(cH))))
	ma = 32
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(cG+hE))))
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(cF))))
	mb = ru*rv + (rt + int64(uint64(l9)>>(uint(ma)%64)))
	*(*uint32)(unsafe.Add(a, uint32(cH))) = uint32(mb)
	gW = int64(uint64(mb) >> (uint(ma) % 64))
	hF = 8
	hG = bV + hF
	hH = cG + hF
	cI = hD + 2
	if hw != cI {
		bV = hG
		cG = hH
		hD = cI
		l8 = gW
		goto aZ
	}
	if hx == 0 {
		hJ = hG
		hK = hH
		hL = cI
		hM = cH
		gX = gW
		goto aY
	}
	dP = cI
	hI = cH
	mc = gW
	goto aX
o:
	if cJ != 0 {
		ei = at
		a9 = v
		ba = w
		ej = cJ
		b5 = aV
		bC = aW
		in = bn
		cV = bo
		bD = aX
		bE = bp
		cW = bT
		bF = aY
		ek = aZ
		el = a0
		em = a1
		en = bU
		eo = a2
		b6 = a3
		bb = a4
		cy = bm
		goto x
	}
	cK = v + w
	hR = cK << 2
	if hR != 0 {
		goto a0
	}
a1:
	hS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	dX = base.B2i32(uint32((hS-bq)>>2) < uint32(at))
	if uint32((hS-bq)>>2) < uint32(at) {
		eu = at
		ev = v
		ew = w
		ex = dX
		ey = aV
		ez = aW
		eA = bn
		eB = bo
		eC = aX
		eD = bp
		eE = bq
		eF = aY
		eG = aZ
		eH = a0
		eI = a1
		eJ = cK
		eK = a2
		eL = a3
		eM = a4
		g3 = bm
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bq + at<<2
	if g == 0 {
		av = h
		aw = at
		ax = v
		ay = l
		az = w
		ar = i
		aA = dX
		aB = aV
		aC = aW
		aD = bn
		aE = c
		aF = bo
		aG = aX
		aH = g
		aI = bp
		aJ = o
		aK = bq
		aL = aY
		aM = aZ
		aN = y
		aO = a0
		aP = a1
		aQ = cK
		aR = a2
		aS = a3
		as = I
		aT = a4
		aU = bm
		goto b
	}
	ns = base.B2i32(uint32(w) < uint32(v))
	if uint32(w) < uint32(v) {
		goto a2
	}
	hT = v
a3:
	hU = 1
	hV = 0
	hW = ns
	hX = h
	hY = hV
	hZ = dX
	au = hT
	h0 = hV
	h1 = g
	a5 = bq
	bW = c << 2
	bX = cK
	bY = c - hU
	bZ = c + hU
	goto p
a0:
	base.MemoryFill(m, h, int32(0), hR)
	goto a1
a2:
	hT = w
	goto a3
r:
	h6 = a6 << 2
	dZ = g - a6
	nu = base.B2i32(uint32(dZ) < uint32(c))
	if uint32(dZ) < uint32(c) {
		goto a4
	}
	h7 = c
a5:
	b1 = h7
	cP = nu
	b2 = h6 + l
	bt = h6
	goto s
a4:
	h7 = dZ
	goto a5
t:
	m.StepsLeft = b - 1
	Fn7616(m, a5, b2, b1, o, c, i)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		N = h
		O = b1
		P = br
		Q = l
		R = b0
		S = i
		T = cP
		U = cL
		V = cM
		W = au
		X = c
		Y = a6
		Z = b2
		aa = g
		ab = bs
		ac = o
		ad = a5
		ae = dY
		af = bt
		ag = bW
		ah = cN
		ai = bX
		aj = bY
		ak = cO
		al = I
		am = bZ
		ao = dA
		an = 0
		goto a
	}
	goto u
v:
	cQ = b1 + c
	if cQ == 0 {
		bw = cP
		bx = cL
		by = cM
		bz = b2
		bA = cN
		bB = cO
		bS = dA
		goto c
	}
	if uint32(au) < uint32(bs) {
		goto a6
	}
	a7 = bs
a7:
	bu = a7 + c
	d0 = 0
	me = 0
	h9 = g - b0*c
	if uint32(au) < uint32(h9) {
		goto a8
	}
	d1 = h9
a9:
	if d0-d1 != bY {
		goto ba
	}
	d2 = d0
	mj = me
bb:
	ih = d2 << 2
	d3 = ih + (h + bt)
	rD = int64(*(*uint32)(unsafe.Add(a, uint32(d3))))
	rE = int64(*(*uint32)(unsafe.Add(a, uint32(ih+a5))))
	g0 = rD + mj + rE
	*(*uint32)(unsafe.Add(a, uint32(d3))) = uint32(g0)
	d4 = d3
	d5 = d2
	bv = base.B2i32(4294967295 < uint64(g0))
	g1 = g0
bc:
	a8 = bX - a6
	if uint32(a8) <= uint32(cQ) {
		bw = d4
		bx = d5
		by = bv
		bz = a8
		bA = bu
		bB = a7
		bS = g1
		goto c
	}
	if bv == 0 {
		bw = d4
		bx = d5
		by = bv
		bz = a8
		bA = bu
		bB = a7
		bS = g1
		goto c
	}
	cT = br + bu<<2
	b4 = a7 + bZ
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rF = int64(*(*uint32)(unsafe.Add(a, uint32(cT))))
	cx = rF + 1
	*(*uint32)(unsafe.Add(a, uint32(cT))) = uint32(cx)
	ny = base.B2i32(cx != 4294967296)
	if cx != 4294967296 {
		bw = b4
		bx = ny
		by = bv
		bz = a8
		bA = bu
		bB = a7
		bS = cx
		goto c
	}
	nz = base.B2i32(uint32(b4) < uint32(a8))
	ii = b4 + 1
	if uint32(b4) < uint32(a8) {
		cT = cT + 4
		b4 = ii
		goto bd
	}
	bw = ii
	bx = nz
	by = bv
	bz = a8
	bA = bu
	bB = a7
	bS = cx
c:
	ij = bs - c
	ik = br + bW
	il = b0 + 1
	cU = c + a6
	im = base.B2i32(uint32(cU) < uint32(g))
	if uint32(cU) < uint32(g) {
		h2 = im
		br = ik
		b0 = il
		h3 = bw
		cL = bx
		cM = by
		a6 = cU
		h4 = bz
		bs = ij
		dY = cQ
		h5 = bt
		cN = bA
		cO = bB
		dA = bS
		goto q
	}
	d6 = im
	d7 = ik
	d8 = il
	d9 = bw
	ea = bx
	eb = by
	ec = cU
	ed = bz
	ee = ij
	ef = cQ
	eg = bA
	eh = bB
	g2 = bS
	goto w
a6:
	a7 = au
	goto a7
a8:
	d1 = au
	goto a9
ba:
	b3 = br
	cR = a5
	ia = d0
	mf = me
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rz = int64(*(*uint32)(unsafe.Add(a, uint32(cR))))
	rA = int64(*(*uint32)(unsafe.Add(a, uint32(b3))))
	mg = rz + (rA + mf)
	*(*uint32)(unsafe.Add(a, uint32(b3))) = uint32(mg)
	ib = 4
	ic = b3 + ib
	rB = int64(*(*uint32)(unsafe.Add(a, uint32(ic))))
	mh = 4294967295
	rC = int64(*(*uint32)(unsafe.Add(a, uint32(cR+ib))))
	mi = rB + base.I64_extend_i32_u(base.B2i32(uint64(mh) < uint64(mg))) + rC
	*(*uint32)(unsafe.Add(a, uint32(ic))) = uint32(mi)
	id = base.B2i32(uint64(mh) < uint64(mi))
	gZ = base.I64_extend_i32_u(id)
	ie = 8
	ig = cR + ie
	cS = ia + 2
	if bu&-2 != cS {
		b3 = b3 + ie
		cR = ig
		ia = cS
		mf = gZ
		goto be
	}
	if (d1+c)&1 == 0 {
		d4 = ig
		d5 = cS
		bv = id
		g1 = gZ
		goto bc
	}
	d2 = cS
	mj = gZ
	goto bb
y:
	r = in
	goto z
A:
	m.StepsLeft = b - 1
	Fn7616(m, h, l, r, o, r, i)
	a = m.M
	b = m.StepsLeft
	io = 1
	nD = m.G1
	if nD == io {
		N = h
		O = ei
		P = a9
		Q = l
		R = ba
		S = i
		T = ej
		U = b5
		V = bC
		W = r
		X = c
		Y = cV
		Z = bD
		aa = g
		ab = bE
		ac = o
		ad = cW
		ae = bF
		af = ek
		ag = el
		ah = em
		ai = en
		aj = eo
		ak = b6
		al = I
		am = bb
		ao = cy
		an = io
		goto a
	}
	goto B
C:
	ip = 2
	ep = r << (uint(ip) % 32)
	iq = c & -2
	eq = ep
	bc = l + ep
	ap = g - r
	bG = iq
	bd = c - r
	be = iq<<(uint(ip)%32) + h
	bf = ep + o
	goto D
E:
	m.StepsLeft = b - 1
	Fn7616(m, be, bc, ap, bf, bd, i)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		N = h
		O = eq
		P = a9
		Q = l
		R = ba
		S = i
		T = bc
		U = b5
		V = bC
		W = r
		X = c
		Y = cV
		Z = bD
		aa = g
		ab = bE
		ac = o
		ad = cW
		ae = bF
		af = ap
		ag = bG
		ah = bd
		ai = be
		aj = bf
		ak = b6
		al = I
		am = bb
		ao = cy
		an = 2
		goto a
	}
	goto F
G:
	bH = ap + 1
	ir = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	nI = base.B2i32(uint32((ir-aq)>>2) < uint32(bH))
	if uint32((ir-aq)>>2) < uint32(bH) {
		eO = nI
		eP = a9
		eQ = ba
		eR = bc
		eS = b5
		eT = bC
		eU = r
		eV = bH
		eW = bD
		eX = bE
		eY = aq
		eZ = bF
		e0 = ap
		e1 = bG
		e2 = bd
		e3 = be
		e4 = bf
		e5 = b6
		e6 = bb
		g4 = cy
		goto L
	}
	is = 2
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + bH<<(uint(is)%32)
	er = ap << (uint(is) % 32)
	if er != 0 {
		goto bf
	}
bg:
	cX = 0
	it = er + aq
	*(*int32)(unsafe.Add(a, uint32(it))) = cX
	es = r - 1
	if es == cX {
		goto bh
	}
	et = r & 2147483646
	b7 = aq
	cY = l
	iu = cX
	mk = 0
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rG = int64(*(*uint32)(unsafe.Add(a, uint32(cY))))
	rH = int64(*(*uint32)(unsafe.Add(a, uint32(b7))))
	ml = rG + (rH + mk)
	*(*uint32)(unsafe.Add(a, uint32(b7))) = uint32(ml)
	iv = 4
	iw = b7 + iv
	rI = int64(*(*uint32)(unsafe.Add(a, uint32(iw))))
	mm = 4294967295
	rJ = int64(*(*uint32)(unsafe.Add(a, uint32(cY+iv))))
	mn = rI + base.I64_extend_i32_u(base.B2i32(uint64(mm) < uint64(ml))) + rJ
	*(*uint32)(unsafe.Add(a, uint32(iw))) = uint32(mn)
	ix = base.B2i32(uint64(mm) < uint64(mn))
	mo = base.I64_extend_i32_u(ix)
	iy = 8
	iz = cY + iy
	iA = b7 + iy
	cZ = iu + 2
	nJ = base.B2i32(et != cZ)
	if et != cZ {
		b7 = iA
		cY = iz
		iu = cZ
		mk = mo
		goto bi
	}
	e8 = h
	iL = iA
	e9 = a9
	fa = l
	fb = ba
	fc = i
	fd = iz
	fe = cZ
	ff = ix
	fg = r
	fh = c
	fi = bH
	fj = et
	fk = g
	b8 = r & 1
	fl = o
	fm = aq
	fn = nJ
	fo = ap
	fp = y
	fq = bG
	fr = bd
	fs = be
	ft = bf
	fu = es
	fv = I
	fw = bb
	g5 = mo
	goto P
bf:
	base.MemoryCopy(m, aq, bc, er)
	goto bg
bh:
	iO = h
	iP = it
	iQ = a9
	fx = l
	iR = ba
	iS = i
	iT = bc
	fy = cX
	iU = bC
	iV = r
	iW = c
	iX = bH
	iY = bD
	iZ = g
	i0 = bE
	i1 = o
	fz = aq
	i2 = bF
	i3 = ap
	i4 = y
	i5 = bG
	i6 = bd
	i7 = be
	i8 = bf
	i9 = es
	ja = I
	jb = bb
	g6 = 0
	goto S
I:
	iB = 0
	nL = m.G1
	if nL == 2 {
		goto bj
	}
	iC = iB
bk:
	nS = m.G1
	if nS == 2 {
		goto bl
	}
	iD = iB
bm:
	nZ = m.G1
	if nZ == 0 {
		goto bn
	}
	eN = iC
bo:
	n1 = m.G1
	iE = 0
	if base.B2i32(n1 == iE)|base.B2i32(iD == iE) != 0 {
		goto bp
	}
bq:
	n4 = m.G1
	if n4 == 0 {
		goto br
	}
bs:
	of = m.G1
	if of == 1 {
		N = h
		O = eu
		P = ev
		Q = l
		R = ew
		S = i
		T = ex
		U = ey
		V = ez
		W = eA
		X = c
		Y = eB
		Z = eC
		aa = g
		ab = eD
		ac = o
		ad = eE
		ae = eF
		af = eG
		ag = eH
		ah = eI
		ai = eJ
		aj = eK
		ak = eL
		al = I
		am = eM
		ao = g3
		an = 3
		goto a
	}
	goto J
bj:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 4
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	iC = nR
	goto bk
bt:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = 0
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	iF = 4
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + iF
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = eN
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + iF
	goto bs
bl:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	iD = nY
	goto bm
bn:
	n0 = m.G0
	bI = n0 - 16
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = 16863526
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(bI))) = 16786954
	eN = bI
	goto bo
bp:
	m.StepsLeft = b - 1
	n2 = Fn8087(m, 18620688, 16972695, eN)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		goto bt
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	iG = 0
	oi = m.G1
	if oi == 2 {
		goto bu
	}
	iH = iG
bv:
	op = m.G1
	if op == 2 {
		goto bw
	}
	iI = iG
bx:
	ow = m.G1
	if ow == 0 {
		goto by
	}
	e7 = iH
bz:
	oy = m.G1
	iJ = 0
	if base.B2i32(oy == iJ)|base.B2i32(iI == iJ) != 0 {
		goto bA
	}
bB:
	oB = m.G1
	if oB == 0 {
		goto bC
	}
bD:
	oM = m.G1
	if oM == 1 {
		N = h
		O = eO
		P = eP
		Q = l
		R = eQ
		S = i
		T = eR
		U = eS
		V = eT
		W = eU
		X = c
		Y = eV
		Z = eW
		aa = g
		ab = eX
		ac = o
		ad = eY
		ae = eZ
		af = e0
		ag = e1
		ah = e2
		ai = e3
		aj = e4
		ak = e5
		al = I
		am = e6
		ao = g4
		an = 4
		goto a
	}
	goto N
bu:
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol - 4
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	iH = oo
	goto bv
bE:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = 0
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	iK = 4
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + iK
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = e7
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + iK
	goto bD
bw:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	iI = ov
	goto bx
by:
	ox = m.G0
	bJ = ox - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = 16863526
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 16786954
	e7 = bJ
	goto bz
bA:
	m.StepsLeft = b - 1
	oz = Fn8087(m, 18620688, 16972695, e7)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		goto bE
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	iM = base.B2i32(b8 == 0)
	if b8 == 0 {
		s = e8
		jh = iM
		J = e9
		c0 = fa
		K = fb
		n = fc
		c1 = fd
		b9 = fe
		ca = ff
		e = fg
		z = fh
		D = fi
		c2 = fj
		L = fk
		ji = b8
		cb = fl
		bg = fm
		jj = fn
		c3 = fo
		E = fp
		p = fq
		t = fr
		x = fs
		A = ft
		B = fu
		F = fv
		G = fw
		dB = g5
		goto V
	}
	iN = iM
	goto R
T:
	jc = fy << 2
	fA = fz + jc
	rK = int64(*(*uint32)(unsafe.Add(a, uint32(fA))))
	jd = jc + fx
	rL = int64(*(*uint32)(unsafe.Add(a, uint32(jd))))
	g7 = rK + g6 + rL
	*(*uint32)(unsafe.Add(a, uint32(fA))) = uint32(g7)
	je = jd
	jf = fA
	jg = base.B2i32(4294967295 < uint64(g7))
	mp = g7
	goto U
W:
	if uint32(D) <= uint32(e) {
		c5 = c0
		c6 = c1
		c7 = b9
		dC = dB
		goto d
	}
	if ca == 0 {
		c5 = c0
		c6 = c1
		c7 = b9
		dC = dB
		goto d
	}
	c4 = bg + e<<2
	cc = e + 1
	jk = b9
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rM = int64(*(*uint32)(unsafe.Add(a, uint32(c4))))
	cz = rM + 1
	*(*uint32)(unsafe.Add(a, uint32(c4))) = uint32(cz)
	jl = base.B2i32(cz != 4294967296)
	if cz != 4294967296 {
		c5 = jl
		c6 = cc
		c7 = jk
		dC = cz
		goto d
	}
	jm = base.B2i32(uint32(cc) < uint32(D))
	jn = cc + 1
	if uint32(cc) < uint32(D) {
		c4 = c4 + 4
		cc = jn
		jk = jm
		goto bF
	}
	c5 = jl
	c6 = jn
	c7 = jm
	dC = cz
d:
	jo = t + 1
	oR = *(*int32)(unsafe.Add(a, uint32(n+4)))
	jp = *(*int32)(unsafe.Add(a, uint32(n)))
	c8 = base.B2i32(uint32((oR-jp)>>2) < uint32(jo))
	fB = c5
	c9 = c6
	fC = c7
	C = jo
	H = jp
	g8 = dC
	goto X
Y:
	jq = 2
	*(*int32)(unsafe.Add(a, uint32(n))) = H + C<<(uint(jq)%32)
	fD = t << (uint(jq) % 32)
	jr = 0
	js = base.B2i32(fD == jr)
	if js == jr {
		goto bG
	}
bH:
	da = 0
	jt = fD + H
	*(*int32)(unsafe.Add(a, uint32(jt))) = da
	if B == da {
		goto bI
	}
	ju = e & 2147483646
	cd = H
	db = cb
	jv = da
	mq = 0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rN = int64(*(*uint32)(unsafe.Add(a, uint32(db))))
	rO = int64(*(*uint32)(unsafe.Add(a, uint32(cd))))
	mr = rN + (rO + mq)
	*(*uint32)(unsafe.Add(a, uint32(cd))) = uint32(mr)
	jw = 4
	jx = cd + jw
	rP = int64(*(*uint32)(unsafe.Add(a, uint32(jx))))
	ms = 4294967295
	rQ = int64(*(*uint32)(unsafe.Add(a, uint32(db+jw))))
	mt = rP + base.I64_extend_i32_u(base.B2i32(uint64(ms) < uint64(mr))) + rQ
	*(*uint32)(unsafe.Add(a, uint32(jx))) = uint32(mt)
	jy = base.B2i32(uint64(ms) < uint64(mt))
	mu = base.I64_extend_i32_u(jy)
	jz = 8
	jA = db + jz
	jB = cd + jz
	fE = jv + 2
	if ju != fE {
		cd = jB
		db = jA
		jv = fE
		mq = mu
		goto bJ
	}
	jH = jB
	ce = e & 1
	fG = jA
	fH = fE
	fI = jy
	fJ = ju
	g9 = mu
	goto ac
bG:
	base.MemoryCopy(m, H, A, fD)
	goto bH
bI:
	jK = jt
	jL = js
	jM = c9
	fK = da
	jN = ca
	jO = c2
	ha = 0
	goto af
Z:
	jC = 0
	oU = m.G1
	if oU == 2 {
		goto bK
	}
	jD = jC
bL:
	o1 = m.G1
	if o1 == 2 {
		goto bM
	}
	jE = jC
bN:
	o8 = m.G1
	if o8 == 0 {
		goto bO
	}
	fF = jD
bP:
	pa = m.G1
	jF = 0
	if base.B2i32(pa == jF)|base.B2i32(jE == jF) != 0 {
		goto bQ
	}
bR:
	pd = m.G1
	if pd == 0 {
		goto bS
	}
bT:
	po = m.G1
	if po == 1 {
		N = s
		O = c8
		P = J
		Q = fB
		R = K
		S = n
		T = c9
		U = fC
		V = ca
		W = e
		X = z
		Y = D
		Z = c2
		aa = L
		ab = C
		ac = cb
		ad = bg
		ae = H
		af = c3
		ag = p
		ah = t
		ai = x
		aj = A
		ak = B
		al = F
		am = G
		ao = g8
		an = 5
		goto a
	}
	goto aa
bK:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	jD = o0
	goto bL
bU:
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = 0
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	jG = 4
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi + jG
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = fF
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + jG
	goto bT
bM:
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 - 4
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	jE = o7
	goto bN
bO:
	o9 = m.G0
	bK = o9 - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = 16863526
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(bK))) = 16786954
	fF = bK
	goto bP
bQ:
	m.StepsLeft = b - 1
	pb = Fn8087(m, 18620688, 16972695, fF)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		goto bU
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	jI = base.B2i32(ce == 0)
	if ce == 0 {
		jU = jI
		jV = ce
		dc = fG
		cf = fH
		cg = fI
		dd = fJ
		dD = g9
		goto ai
	}
	jJ = jI
	goto ae
ag:
	jP = fK << 2
	fL = H + jP
	rR = int64(*(*uint32)(unsafe.Add(a, uint32(fL))))
	jQ = jP + cb
	rS = int64(*(*uint32)(unsafe.Add(a, uint32(jQ))))
	hb = rR + ha + rS
	*(*uint32)(unsafe.Add(a, uint32(fL))) = uint32(hb)
	jR = jQ
	jS = fL
	jT = base.B2i32(4294967295 < uint64(hb))
	mv = hb
	goto ah
aj:
	if uint32(C) <= uint32(e) {
		df = dc
		dg = cf
		dF = dD
		goto e
	}
	if cg == 0 {
		df = dc
		dg = cf
		dF = dD
		goto e
	}
	de = H + e<<2
	ch = e + 1
	jW = cf
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rT = int64(*(*uint32)(unsafe.Add(a, uint32(de))))
	dE = rT + 1
	*(*uint32)(unsafe.Add(a, uint32(de))) = uint32(dE)
	if dE != 4294967296 {
		df = ch
		dg = jW
		dF = dE
		goto e
	}
	jX = base.B2i32(uint32(ch) < uint32(C))
	jY = ch + 1
	if uint32(ch) < uint32(C) {
		de = de + 4
		ch = jY
		jW = jX
		goto bV
	}
	df = jY
	dg = jX
	dF = dE
e:
	jZ = c3 + t
	j0 = 2
	j1 = jZ + j0
	pt = *(*int32)(unsafe.Add(a, uint32(n+4)))
	j2 = *(*int32)(unsafe.Add(a, uint32(n)))
	ci = base.B2i32(uint32((pt-j2)>>(uint(j0)%32)) < uint32(j1))
	k = j2
	dh = df
	di = dg
	u = j1
	q = jZ
	dG = dF
	goto ak
al:
	if ci != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = k + u<<2
	goto am
an:
	m.StepsLeft = b - 1
	Fn7616(m, k, bg, D, H, C, n)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		N = s
		O = ci
		P = J
		Q = k
		R = K
		S = n
		T = dh
		U = di
		V = cg
		W = e
		X = z
		Y = D
		Z = dd
		aa = L
		ab = C
		ac = u
		ad = bg
		ae = H
		af = q
		ag = p
		ah = t
		ai = x
		aj = A
		ak = B
		al = F
		am = G
		ao = dG
		an = 6
		goto a
	}
	goto ao
ap:
	cj = k
	dj = s
	j3 = p
	mw = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	rU = int64(*(*uint32)(unsafe.Add(a, uint32(dj))))
	mx = rU + mw
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck - base.I32_wrap_i64(mx)
	j4 = 4
	cl = cj + j4
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	rV = int64(*(*uint32)(unsafe.Add(a, uint32(dj+j4))))
	hc = rV + base.I64_extend_i32_u(base.B2i32(uint64(base.I64_extend_i32_u(ck)) < uint64(mx)))
	dk = cm - base.I32_wrap_i64(hc)
	*(*int32)(unsafe.Add(a, uint32(cl))) = dk
	my = base.I64_extend_i32_u(cm)
	hd = base.I64_extend_i32_u(base.B2i32(uint64(my) < uint64(hc)))
	j5 = 8
	j6 = cj + j5
	j7 = dj + j5
	dl = j3 - 2
	if dl != 0 {
		cj = j6
		dj = j7
		j3 = dl
		mw = hd
		goto bW
	}
	if uint64(my) < uint64(hc) {
		goto bX
	}
	fM = j6
	fN = j7
	kc = dl
bY:
	if q == 0 {
		kP = fM
		kQ = fN
		kR = kc
		kS = ck
		kT = D
		kU = cm
		kV = C
		bN = cl
		bO = dk
		hi = hd
		goto aF
	}
	if J+K == z|1 {
		goto bZ
	}
	kd = q & -2
	co = k
	do = x
	ke = 0
	mz = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = *(*int32)(unsafe.Add(a, uint32(co)))
	rW = int64(*(*uint32)(unsafe.Add(a, uint32(do))))
	mA = rW + mz
	*(*int32)(unsafe.Add(a, uint32(co))) = kf - base.I32_wrap_i64(mA)
	kg = 4
	fO = co + kg
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	rX = int64(*(*uint32)(unsafe.Add(a, uint32(do+kg))))
	mB = rX + base.I64_extend_i32_u(base.B2i32(uint64(base.I64_extend_i32_u(kf)) < uint64(mA)))
	kh = fP - base.I32_wrap_i64(mB)
	*(*int32)(unsafe.Add(a, uint32(fO))) = kh
	ki = base.B2i32(uint64(base.I64_extend_i32_u(fP)) < uint64(mB))
	mC = base.I64_extend_i32_u(ki)
	kj = 8
	kk = co + kj
	kl = do + kj
	fQ = ke + 2
	if kd != fQ {
		co = kk
		do = kl
		ke = fQ
		mz = mC
		goto b0
	}
	f0 = kk
	f1 = kl
	f2 = fQ
	f3 = ki
	f4 = kd
	f5 = fP
	dp = q & 1
	f6 = fO
	f7 = kh
	hf = mC
	goto ay
bX:
	if uint32(u) < uint32(p) {
		goto b1
	}
	j8 = u
b2:
	cn = k + e<<3
	j9 = p + (j8 ^ -1)
	ka = dl
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = j9 + 1
	if dm == 0 {
		fS = cn
		fT = dm
		fU = ka
		fV = ck
		fW = cm
		fX = cl
		fY = dk
		he = hd
		goto au
	}
	dn = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = dn - 1
	kb = cn + 4
	if dn == 0 {
		cn = kb
		j9 = dm
		ka = dn
		goto b3
	}
	fM = kb
	fN = dm
	kc = dn
	goto bY
b1:
	j8 = p
	goto b2
bZ:
	kw = fM
	kx = fN
	f8 = 0
	ky = ck
	kz = D
	kA = cm
	kB = C
	kC = cl
	kD = dk
	hg = 0
	goto aA
ar:
	km = 0
	pz = m.G1
	if pz == 2 {
		goto b4
	}
	kn = km
b5:
	pG = m.G1
	if pG == 2 {
		goto b6
	}
	ko = km
b7:
	pN = m.G1
	if pN == 0 {
		goto b8
	}
	fR = kn
b9:
	pP = m.G1
	kp = 0
	if base.B2i32(pP == kp)|base.B2i32(ko == kp) != 0 {
		goto ca
	}
cb:
	pS = m.G1
	if pS == 0 {
		goto cc
	}
cd:
	p3 = m.G1
	if p3 == 1 {
		N = s
		O = ci
		P = J
		Q = k
		R = K
		S = n
		T = dh
		U = di
		V = cg
		W = e
		X = z
		Y = D
		Z = dd
		aa = L
		ab = C
		ac = u
		ad = bg
		ae = H
		af = q
		ag = p
		ah = t
		ai = x
		aj = A
		ak = B
		al = F
		am = G
		ao = dG
		an = 7
		goto a
	}
	goto as
b4:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 4
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	kn = pF
	goto b5
ce:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = 0
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	kq = 4
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + kq
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = fR
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + kq
	goto cd
b6:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	ko = pM
	goto b7
b8:
	pO = m.G0
	bL = pO - 16
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = 16863526
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(bL))) = 16786954
	fR = bL
	goto b9
ca:
	m.StepsLeft = b - 1
	pQ = Fn8087(m, 18620688, 16972695, fR)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		goto ce
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	kr = 0
	p6 = m.G1
	if p6 == 2 {
		goto cf
	}
	ks = kr
cg:
	qd = m.G1
	if qd == 2 {
		goto ch
	}
	kt = kr
ci:
	qk = m.G1
	if qk == 0 {
		goto cj
	}
	fZ = ks
ck:
	qm = m.G1
	ku = 0
	if base.B2i32(qm == ku)|base.B2i32(kt == ku) != 0 {
		goto cl
	}
cm:
	qp = m.G1
	if qp == 0 {
		goto cn
	}
co:
	qA = m.G1
	if qA == 1 {
		N = s
		O = fS
		P = J
		Q = k
		R = K
		S = n
		T = fT
		U = fU
		V = fV
		W = e
		X = z
		Y = D
		Z = fW
		aa = L
		ab = C
		ac = u
		ad = fX
		ae = fY
		af = q
		ag = p
		ah = t
		ai = x
		aj = A
		ak = B
		al = F
		am = G
		ao = he
		an = 8
		goto a
	}
	goto aw
cf:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 4
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	ks = qc
	goto cg
cp:
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = 0
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	kv = 4
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu + kv
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = fZ
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + kv
	goto co
ch:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 4
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	kt = qj
	goto ci
cj:
	ql = m.G0
	bM = ql - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = 59
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = 16795273
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 16885216
	*(*int32)(unsafe.Add(a, uint32(bM))) = 16841044
	fZ = bM
	goto ck
cl:
	m.StepsLeft = b - 1
	qn = Fn8087(m, 18620688, 16972695, fZ)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		goto cp
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	f9 = f8 << 2
	kE = k + f9
	ga = *(*int32)(unsafe.Add(a, uint32(kE)))
	rY = int64(*(*uint32)(unsafe.Add(a, uint32(f9+x))))
	hh = rY + hg
	*(*int32)(unsafe.Add(a, uint32(kE))) = ga - base.I32_wrap_i64(hh)
	kF = f9
	kG = ga
	kH = base.B2i32(uint64(base.I64_extend_i32_u(ga)) < uint64(hh))
	mD = hh
	goto aC
aD:
	if cp != 0 {
		goto cq
	}
	gd = gb
	ge = gc
	gf = dq
cr:
	if u == 0 {
		av = s
		aw = gd
		ax = J
		ay = k
		az = K
		ar = n
		aA = ge
		aB = gf
		aC = cp
		aD = e
		aE = z
		aF = dr
		aG = ds
		aH = L
		aI = dt
		aJ = u
		aK = du
		aL = dv
		aM = q
		aN = E
		aO = p
		aP = t
		aQ = x
		aR = A
		aS = B
		as = F
		aT = G
		aU = dH
		goto b
	}
	kM = gd
	kN = ge
	kO = gf
	goto aE
cq:
	if uint32(u) < uint32(q) {
		goto cs
	}
	kI = u
ct:
	cq = k + q<<2
	kJ = z + L + (kI ^ -1) - p
	kK = dq
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = kJ + 1
	if dw == 0 {
		lu = s
		lv = cq
		lw = J
		lx = k
		ly = K
		lz = n
		lA = dw
		lB = kK
		lC = cp
		lD = e
		lE = z
		lF = dr
		lG = ds
		lH = L
		lI = dt
		lJ = u
		lK = du
		lL = dv
		lM = q
		lN = E
		lO = p
		lP = t
		lQ = x
		lR = A
		lS = B
		lT = F
		lU = G
		mL = dH
		goto aL
	}
	dx = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = dx - 1
	kL = cq + 4
	if dx == 0 {
		cq = kL
		kJ = dw
		kK = dx
		goto cu
	}
	gd = kL
	ge = dw
	gf = dx
	goto cr
cs:
	kI = q
	goto ct
aG:
	gg = z + L
	kW = 2
	kX = gg << (uint(kW) % 32)
	kY = 0 - e<<1
	bh = J + K
	cr = kX - e<<(uint(kW)%32) + s + 8
	gh = kX - e<<3 + k + 4
	gi = -2 - gg
	gj = bh ^ -1
	bi = -3 - gg
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qG = *(*int32)(unsafe.Add(a, uint32(gh)))
	if qG != 0 {
		goto cw
	}
	kZ = 4
	k0 = gh - kZ
	gk = 1
	k1 = gj + gk
	k2 = bi + gk
	k3 = cr - kZ
	gl = gi + gk
	if kY != gl {
		cr = k3
		gh = k0
		gi = gl
		gj = k1
		bi = k2
		goto cv
	}
	av = s
	aw = k3
	ax = J
	ay = k
	az = K
	ar = n
	aA = k0
	aB = gl
	aC = k1
	aD = e
	aE = z
	aF = kY
	aG = k2
	aH = L
	aI = bh
	aJ = u
	aK = bN
	aL = bO
	aM = q
	aN = E
	aO = p
	aP = t
	aQ = x
	aR = A
	aS = B
	as = F
	aT = G
	aU = hi
	goto b
cw:
	bP = e<<2 + s
	gm = 0
	bj = gm - e<<1
	bk = bj - gi
	mE = 0
	if bj != gj {
		goto cx
	}
	lb = z
	lc = gm
	ld = u
	mJ = mE
cy:
	gr = lc << 2
	gs = gr + bP
	r3 = int64(*(*uint32)(unsafe.Add(a, uint32(gs))))
	r4 = int64(*(*uint32)(unsafe.Add(a, uint32(k+gr))))
	hk = r3 + mJ + r4
	*(*uint32)(unsafe.Add(a, uint32(gs))) = uint32(hk)
	gt = gr
	dz = gs
	bQ = base.B2i32(4294967295 < uint64(hk))
	ct = lb
	cu = ld
	hl = hk
cz:
	bl = bh - e
	if uint32(bl) <= uint32(bk) {
		av = s
		aw = cr
		ax = bP
		ay = k
		az = bj
		ar = n
		aA = gt
		aB = dz
		aC = bQ
		aD = e
		aE = ct
		aF = bl
		aG = bi
		aH = bk
		aI = bh
		aJ = cu
		aK = bN
		aL = bO
		aM = q
		aN = E
		aO = p
		aP = t
		aQ = x
		aR = A
		aS = B
		as = F
		aT = G
		aU = hl
		goto b
	}
	if bQ == 0 {
		av = s
		aw = cr
		ax = bP
		ay = k
		az = bj
		ar = n
		aA = gt
		aB = dz
		aC = bQ
		aD = e
		aE = ct
		aF = bl
		aG = bi
		aH = bk
		aI = bh
		aJ = cu
		aK = bN
		aL = bO
		aM = q
		aN = E
		aO = p
		aP = t
		aQ = x
		aR = A
		aS = B
		as = F
		aT = G
		aU = hl
		goto b
	}
	cv = cr
	cw = bj - bi
	le = dz
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = int64(*(*uint32)(unsafe.Add(a, uint32(cv))))
	dI = r5 + 1
	*(*uint32)(unsafe.Add(a, uint32(cv))) = uint32(dI)
	if dI != 4294967296 {
		av = s
		aw = cv
		ax = bP
		ay = k
		az = bj
		ar = n
		aA = cw
		aB = le
		aC = bQ
		aD = e
		aE = ct
		aF = bl
		aG = bi
		aH = bk
		aI = bh
		aJ = cu
		aK = bN
		aL = bO
		aM = q
		aN = E
		aO = p
		aP = t
		aQ = x
		aR = A
		aS = B
		as = F
		aT = G
		aU = dI
		goto b
	}
	lf = cv + 4
	lg = base.B2i32(uint32(cw) < uint32(bl))
	lh = cw + 1
	if uint32(cw) < uint32(bl) {
		cv = lf
		cw = lh
		le = lg
		goto cA
	}
	li = lf
	lj = bP
	lk = bj
	ll = lh
	lm = lg
	ln = bQ
	lo = ct
	lp = bl
	lq = bi
	lr = bk
	ls = bh
	lt = cu
	mK = dI
	goto aH
cx:
	gn = bk & 1
	gp = bk & -2
	cs = bP
	dy = k
	k4 = gm
	mF = mE
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rZ = int64(*(*uint32)(unsafe.Add(a, uint32(dy))))
	r0 = int64(*(*uint32)(unsafe.Add(a, uint32(cs))))
	mG = rZ + (r0 + mF)
	*(*uint32)(unsafe.Add(a, uint32(cs))) = uint32(mG)
	k5 = 4
	k6 = cs + k5
	r1 = int64(*(*uint32)(unsafe.Add(a, uint32(k6))))
	mH = 4294967295
	r2 = int64(*(*uint32)(unsafe.Add(a, uint32(dy+k5))))
	mI = r1 + base.I64_extend_i32_u(base.B2i32(uint64(mH) < uint64(mG))) + r2
	*(*uint32)(unsafe.Add(a, uint32(k6))) = uint32(mI)
	k7 = base.B2i32(uint64(mH) < uint64(mI))
	hj = base.I64_extend_i32_u(k7)
	k8 = 8
	k9 = dy + k8
	la = cs + k8
	gq = k4 + 2
	if gp != gq {
		cs = la
		dy = k9
		k4 = gq
		mF = hj
		goto cB
	}
	if gn == 0 {
		gt = la
		dz = k9
		bQ = k7
		ct = gp
		cu = gn
		hl = hj
		goto cz
	}
	lb = gp
	lc = gq
	ld = gn
	mJ = hj
	goto cy
aI:
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	goto aJ
aK:
	m.StepsLeft = b
	return
aM:
	lV = 0
	qK = m.G1
	if qK == 2 {
		goto cC
	}
	lW = lV
cD:
	qR = m.G1
	if qR == 2 {
		goto cE
	}
	lX = lV
cF:
	qY = m.G1
	if qY == 0 {
		goto cG
	}
	gV = lW
cH:
	q0 = m.G1
	lY = 0
	if base.B2i32(q0 == lY)|base.B2i32(lX == lY) != 0 {
		goto cI
	}
cJ:
	q3 = m.G1
	if q3 == 0 {
		goto cK
	}
cL:
	re = m.G1
	if re == 1 {
		N = lu
		O = lv
		P = lw
		Q = lx
		R = ly
		S = lz
		T = lA
		U = lB
		V = lC
		W = lD
		X = lE
		Y = lF
		Z = lG
		aa = lH
		ab = lI
		ac = lJ
		ad = lK
		ae = lL
		af = lM
		ag = lO
		ah = lP
		ai = lQ
		aj = lR
		ak = lS
		al = lT
		am = lU
		ao = mL
		an = 9
		goto a
	}
	goto aN
cC:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 4
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	lW = qQ
	goto cD
cM:
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = 0
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	lZ = 4
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + lZ
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = gV
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd + lZ
	goto cL
cE:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 4
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	lX = qX
	goto cF
cG:
	qZ = m.G0
	bR = qZ - 16
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = 59
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = 16795273
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = 16885216
	*(*int32)(unsafe.Add(a, uint32(bR))) = 16841044
	gV = bR
	goto cH
cI:
	m.StepsLeft = b - 1
	q1 = Fn8087(m, 18620688, 16972695, gV)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		goto cM
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn7620(m, o, j, 10, ai, al)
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
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16837031
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 16885132
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16938591
	d5 = aR
	goto a6
a7:
	m.StepsLeft = b - 1
	lx = Fn8087(m, 18620688, 16972695, d5)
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
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 16800580
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(aS))) = 16921295
	ef = aS
	goto bh
bi:
	m.StepsLeft = b - 1
	l9 = Fn8087(m, 18620688, 16972695, ef)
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
	Fn7622(m, I, p, cA, x)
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
	mB = Fn7452(m, y, A, iR)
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
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 16918080
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 16919387
	fb = aZ
	goto b1
b2:
	m.StepsLeft = b - 1
	mX = Fn8087(m, 18620688, 16972695, fb)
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
	Fn7622(m, cR, cS, c2, bu)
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
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 16837031
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 16885132
	*(*int32)(unsafe.Add(a, uint32(a3))) = 16778054
	fG = a3
	goto cu
cv:
	m.StepsLeft = b - 1
	nD = Fn8087(m, 18620688, 16972695, fG)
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
func Fn7717(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, gN, gO, gP, gQ, gR, B, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, e, ay, eE, eF, eG, ab, eH, ac, ad, ae, af, v int32
	var w, g5, g6, g7, g8, g9, ha, hb, f, hc, hd, eI, eJ, eK, ag, b int32
	var V, Q, he, hf, eL, hg, eM, eN, hh, eO, eP, hi, eQ, eR, hj, eS int32
	var eT, eU, aS, bp, bq, az, br, aT, aU, aV, aW, hk, eV, da, hl, hm int32
	var hn, ho, hp, R, hq, hr, hs, ht, hu, hv, hw, hx, hy, bs, db, dc int32
	var dd, de, df, dg, dh, eW, hz, hA, hB, hC, hD, hE, hF, eX, hG, eY int32
	var ah, eZ, hH, hI, di, e0, e1, bt, hJ, e2, hK, hL, e3, L, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, S, hU, hV, hW, e4, hX, aX, hY, e5, e6 int32
	var dj, hZ, bu, bv, dk, e7, e8, dl, dm, dn, do, h0, e9, h1, h2, aY int32
	var bw, fa, fb, fc, fd, dp, dq, ai, h3, dr, fe, h4, ds, h5, dt, aj int32
	var aZ, ak, h6, h7, h8, h9, ff, ia, a0, W, bx, al, ib, du, fg, by int32
	var dv, ic, id, ie, fh, ig, fi, ih, fj, fk, fl, a1, N, bz, ii, a2 int32
	var ij, fm, ik, il, im, in, fn, io, bA, bB, bC, bD, ip, iq, ir, fo int32
	var fp, fq, fr, fs, ft, is, it, fu, iu, iv, fv, fw, iw, ix, K, iy int32
	var iz, fx, am, dw, iA, iB, iC, bE, iD, iE, iF, fy, iG, C, fz, iH int32
	var fA, fB, fC, dx, fD, iI, bF, bG, bH, bI, bJ, bK, dy, iJ, iK, iL int32
	var iM, iN, iO, X, iP, iQ, iR, iS, iT, iU, iV, iW, dz, fE, dA, bL int32
	var dB, dC, dD, dE, iX, iY, iZ, i0, i1, i2, i3, fF, i4, fG, an, fH int32
	var i5, i6, dF, fI, fJ, bM, i7, fK, i8, i9, fL, T, ja, jb, jc, jd int32
	var je, jf, jg, jh, Y, ji, jj, jk, fM, jl, dG, jm, d, fN, bN, dH int32
	var dI, dJ, dK, dL, E, F, jn, fO, dM, jo, jp, jq, fP, jr, fQ, fR int32
	var js, y, O, G, H, x, I, J, jt, ju, jv, jw, jx, jy, dN, jz int32
	var dO, jA, jB, jC, fS, jD, fT, fU, bO, fV, jE, fW, jF, jG, a3, ao int32
	var aA, bP, aB, aC, bQ, jH, jI, fX, jJ, bR, bS, bT, jK, jL, jM, jN int32
	var jO, jP, bU, jQ, jR, jS, jT, bV, dP, dQ, dR, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, fY, fZ, j2, j3, f0, j4, j5, j6, j7, j8, j9, ka, bW int32
	var kb, kc, kd, f1, ke, dS, kf, f2, a4, bX, bY, bZ, kg, b0, kh, b1 int32
	var ki, kj, kk, kl, km, aD, kn, ko, kp, kq, kr, ks, b2, dT, dU, dV int32
	var f3, dW, kt, ku, kv, kw, kx, ky, kz, f4, kA, f5, ap, f6, kB, kC int32
	var dX, f7, f8, b3, kD, f9, kE, kF, ga, aq, kG, kH, kI, kJ, kK, kL int32
	var kM, kN, aE, kO, kP, kQ, gb, kR, dY, kS, b4, aF, a5, a6, a7, a8 int32
	var a9, ba, bb, kT, kU, kV, kW, kX, dZ, kY, b5, aG, bc, bd, be, bf int32
	var bg, bh, bi, kZ, k0, k1, k2, k3, d0, k4, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, k5, k6, k7, cf, d1, d2, d3, d4, d5, d6, d7, d8, k8 int32
	var gc, gd, ge, cg, ch, gf, gg, d9, ea, eb, ec, k9, la, ci, cj, ck int32
	var lb, lc, ld, gh, gi, gj, cl, cm, cn, co, cp, cq, le, lf, lg, gk int32
	var lh, gl, li, cr, bj, bk, lj, bl, lk, ll, lm, ln, lo, aH, lp, lq int32
	var lr, ls, lt, lu, cs, ed, ee, ef, gm, eg, lv, lw, lx, ly, lz, lA int32
	var lB, gn, lC, gp, ar, gq, lD, lE, eh, gr, gs, ct, lF, gt, lG, lH int32
	var gu, as, lI, lJ, lK, lL, lM, lN, lO, lP, aI, lQ, lR, lS, gv, lT int32
	var ei, lU, bm, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, lV, lW int32
	var lX, ej, lY, bn, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, lZ int32
	var l2, at, gw, gx, gy, gz, ek, el, em, en, eo, ep, eq, l3, er, l4 int32
	var l5, cQ, cR, es, cS, cT, l6, l7, l8, aJ, cU, cV, bo, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, l9, ma, mb, mc, md, gA, U, Z, P, z, aK int32
	var aL, au, aM, aN, aO, aP, aQ, aR, me, gB, mf, gC, mg, et, mh, mi int32
	var mj, eu, ev, ew, ex, mk, c4, ml, mm, mn, mo, mp, av, mq, mr, ms int32
	var mt, mu, mv, mw, ey, gD, c5, ez, eA, eB, eC, mx, my, mz, mA, mB int32
	var mC, mD, gE, mE, gF, aw, gG, mF, mG, eD, gH, gI, c6, mH, gJ, mI int32
	var mJ, gK, aa, mK, mL, mM, mN, mO, mP, mQ, mR, ax, mS, mT, mU, gL int32
	var mV, gM, c7, c8, mW, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, mX, mY, mZ, m0, m1, m2, D, m3, m4, m5 int32
	var c9, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk int64
	var nl, nm, nn, no, np, nq, nr int64
	A = 0
	gN = m.G1
	if gN == 2 {
		goto s
	}
	e = l0
	ay = l1
	eE = A
	eF = A
	eG = A
	ab = A
	eH = A
	ac = A
	ad = A
	ae = A
	af = A
	v = A
	w = A
t:
	g5 = m.G1
	if g5 == 2 {
		goto u
	}
	f = A
v:
	hc = m.G1
	if hc == 0 {
		goto w
	}
	ag = eE
	b = eF
	V = eG
	Q = eH
x:
	he = m.G1
	if he == 0 {
		goto y
	}
	aS = ay
	bp = ag
	bq = V
	az = ab
	br = Q
	aT = ac
	aU = ad
	aV = ae
	aW = af
z:
	hk = m.G1
	eV = 0
	if base.B2i32(hk == eV)|base.B2i32(f == eV) != 0 {
		goto A
	}
	aX = bp
B:
	hY = m.G1
	if hY == 0 {
		goto C
	}
	dl = aS
	dm = bq
	dn = az
	do = br
D:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	h2 = m.G1
	if h2 == 0 {
		c7 = aX
		c8 = b
		goto d
	}
	aY = dl
	bw = aX
	fa = dm
	fb = dn
	fc = do
	fd = aT
	dp = aU
	dq = aV
	ai = aW
G:
	h3 = m.G1
	if h3 == 0 {
		goto H
	}
	dt = fa
	aj = fb
	aZ = fc
	ak = fd
I:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
K:
	h8 = m.G1
	if h8 == 0 {
		goto L
	}
	a0 = bw
	W = dt
	bx = dp
	al = dq
M:
	ib = m.G1
	if ib == 0 {
		goto N
	}
	by = aY
	dv = bx
O:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	fh = aZ
Q:
	ig = m.G1
	if ig == 0 {
		goto R
	}
	fj = by
	fk = a0
S:
	fl = fj
	a1 = fk
	N = fh
	bz = dv
T:
	ii = m.G1
	if ii == 0 {
		goto U
	}
	a2 = fl
V:
	ij = m.G1
	if a2 != 0 {
		goto W
	}
	fm = 1
X:
	if fm != 0 {
		goto Y
	}
Z:
	in = m.G1
	if in == 0 {
		goto aa
	}
	bA = a2
	bB = a1
	bC = aj
	bD = ak
ab:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
ad:
	ir = m.G1
	if ir == 0 {
		goto ae
	}
	fp = bA
af:
	fq = fp
	fr = bB
	fs = bC
	ft = bD
ag:
	is = m.G1
	if is == 0 {
		goto ah
	}
	bF = e
	bG = fq
	bH = fr
	bI = W
	bJ = fs
	bK = ft
	dy = bz
ai:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	dG = bH
ak:
	jm = m.G1
	if jm == 0 {
		c7 = dG
		c8 = b
		goto d
	}
	d = bF
	fN = bG
	bN = dG
	dH = bI
	dI = bJ
	dJ = N
	dK = bK
	dL = dy
	E = al
	F = ai
al:
	jn = m.G1
	if jn == 0 {
		goto am
	}
	dM = fN
an:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
ap:
	jq = m.G1
	if jq == 0 {
		goto aq
	}
	y = dM
	O = bN
	G = dH
	H = dI
	x = dJ
	I = dK
	J = dL
ar:
	jt = m.G1
	if jt == 0 {
		goto as
	}
at:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
av:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	dN = O
ax:
	jz = m.G1
	if jz == 0 {
		U = d
		Z = y
		P = dN
		z = b
		aK = G
		aL = H
		au = x
		aM = I
		aN = J
		aO = E
		aP = F
		aQ = v
		aR = w
		goto c
	}
	dO = dN
ay:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	jC = m.G1
	if jC == 0 {
		goto aB
	}
	a3 = dO
	ao = G
	aA = H
	bP = I
	aB = J
	aC = E
	bQ = F
aC:
	jH = m.G1
	if jH == 0 {
		goto aD
	}
	bR = bQ
	bS = v
	bT = w
aE:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(f == 11) != 0 {
		goto aF
	}
	dS = bP
aG:
	kf = m.G1
	if kf == 0 {
		goto aH
	}
aI:
	f2 = a3
	a4 = dS
	bX = bR
	bY = bS
	bZ = bT
aJ:
	kg = m.G1
	if kg == 0 {
		goto aK
	}
	b0 = f2
aL:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
	dY = b0
aN:
	kS = m.G1
	if kS == 0 {
		U = d
		Z = y
		P = dY
		z = b
		aK = ao
		aL = aA
		au = x
		aM = a4
		aN = aB
		aO = aC
		aP = bX
		aQ = bY
		aR = bZ
		goto c
	}
	b4 = dY
	aF = ao
	a5 = aA
	a6 = a4
	a7 = aB
	a8 = aC
	a9 = bX
	ba = bY
	bb = bZ
aO:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(f == 13) != 0 {
		goto aP
	}
aQ:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(f == 14) != 0 {
		goto aR
	}
	dZ = b4
aS:
	kY = m.G1
	if kY == 0 {
		U = d
		Z = y
		P = dZ
		z = b
		aK = aF
		aL = a5
		au = x
		aM = a6
		aN = a7
		aO = a8
		aP = a9
		aQ = ba
		aR = bb
		goto c
	}
	b5 = dZ
	aG = aF
	bc = a5
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
aT:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 15) != 0 {
		goto aU
	}
aV:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(f == 16) != 0 {
		goto aW
	}
	d0 = b5
aX:
	k4 = m.G1
	if k4 == 0 {
		U = d
		Z = y
		P = d0
		z = b
		aK = aG
		aL = bc
		au = x
		aM = bd
		aN = be
		aO = bf
		aP = bg
		aQ = bh
		aR = bi
		goto c
	}
	b6 = d0
	b7 = aG
	b8 = bc
	b9 = bd
	ca = be
	cb = bf
	cc = bg
	cd = bh
	ce = bi
aY:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(f == 17) != 0 {
		goto aZ
	}
a0:
	k7 = m.G1
	if k7 == 0 {
		gh = b6
		gi = b7
		gj = b8
		cl = b9
		cm = ca
		cn = cb
		co = cc
		cp = cd
		cq = ce
		goto a1
	}
	cf = b6
	d1 = b7
	d2 = b8
	d3 = b9
	d4 = ca
	d5 = cb
	d6 = cc
	d7 = cd
	d8 = ce
a2:
	k8 = m.G1
	if k8 == 0 {
		goto a3
	}
	gd = cf
a4:
	ge = gd
	cg = d1
	ch = d2
	gf = d3
	gg = d4
	d9 = d5
	ea = d6
	eb = d7
	ec = d8
a5:
	k9 = m.G1
	if k9 == 0 {
		goto a6
	}
	ci = ge
	cj = gf
	ck = gg
a7:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(f == 18) != 0 {
		goto a8
	}
a9:
	ld = m.G1
	if ld == 0 {
		goto ba
	}
bb:
	gh = ci
	gi = cg
	gj = ch
	cl = cj
	cm = ck
	cn = d9
	co = ea
	cp = eb
	cq = ec
a1:
	le = m.G1
	if le == 0 {
		goto bc
	}
	cr = gh
	bj = gi
	bk = gj
bd:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(f == 19) != 0 {
		goto be
	}
	ei = cr
bf:
	lU = m.G1
	if lU == 0 {
		U = d
		Z = y
		P = ei
		z = b
		aK = bj
		aL = bk
		au = x
		aM = cl
		aN = cm
		aO = cn
		aP = co
		aQ = cp
		aR = cq
		goto c
	}
	bm = d
	cu = y
	cv = ei
	cw = bj
	cx = bk
	cy = x
	cz = cl
	cA = cm
	cB = cn
	cC = co
	cD = cp
	cE = cq
bg:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(f == 20) != 0 {
		goto bh
	}
	ej = cu
bi:
	lY = m.G1
	if lY == 0 {
		at = bm
		gw = ej
		gx = cv
		gy = cw
		gz = cx
		ek = cy
		el = cz
		em = cA
		en = cB
		eo = cC
		ep = cD
		eq = cE
		goto bj
	}
	bn = bm
	cF = ej
	cG = cv
	cH = cw
	cI = cx
	cJ = cy
	cK = cz
	cL = cA
	cM = cB
	cN = cC
	cO = cD
	cP = cE
f:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(f == 21) != 0 {
		goto bk
	}
bl:
	at = bn
	gw = cF
	gx = cG
	gy = cH
	gz = cI
	ek = cJ
	el = cK
	em = cL
	en = cM
	eo = cN
	ep = cO
	eq = cP
bj:
	l3 = m.G1
	if l3 == 0 {
		goto bm
	}
	cQ = at
	cR = gw
	es = gx
	cS = gy
	cT = gz
bn:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(f == 22) != 0 {
		goto bo
	}
bp:
	l8 = m.G1
	if l8 == 0 {
		goto bq
	}
	aJ = cQ
	cU = cR
	cV = es
	bo = cS
	cW = cT
	cX = ek
	cY = el
	cZ = em
	c0 = en
	c1 = eo
	c2 = ep
	c3 = eq
br:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(f == 23) != 0 {
		goto bs
	}
bt:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(f == 24) != 0 {
		goto bu
	}
	gA = cV
bv:
	U = aJ
	Z = cU
	P = gA
	z = b
	aK = bo
	aL = cW
	au = cX
	aM = cY
	aN = cZ
	aO = c0
	aP = c1
	aQ = c2
	aR = c3
c:
	me = m.G1
	if me == 0 {
		goto bw
	}
	eu = U
	ev = Z
	ew = aK
	ex = aL
bx:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(f == 25) != 0 {
		goto by
	}
	gM = P
bz:
	c7 = gM
	c8 = z
d:
	mW = m.G1
	if mW == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 52
	gR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(B)))
	gT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gY = *(*int32)(unsafe.Add(a, uint32(B)+28))
	gZ = *(*int32)(unsafe.Add(a, uint32(B)+32))
	g0 = *(*int32)(unsafe.Add(a, uint32(B)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	g2 = *(*int32)(unsafe.Add(a, uint32(B)+44))
	g3 = *(*int32)(unsafe.Add(a, uint32(B)+48))
	g4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = gS
	ay = g4
	eE = gT
	eF = gU
	eG = gV
	ab = gW
	eH = gX
	ac = gY
	ad = gZ
	ae = g0
	af = g1
	v = g3
	w = g2
	goto t
a:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = u
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = s
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 52
	m.StepsLeft = c
	return 0
u:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	f = hb
	goto v
w:
	hd = m.G0
	eI = hd - 128
	m.G0 = eI
	eJ = e + 196
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ag = eJ
	b = eI
	V = eK - 52
	Q = eK
	goto x
y:
	switch V {
	case 0:
		aY = ay
		bw = ag
		fa = V
		fb = ab
		fc = Q
		fd = ac
		dp = ad
		dq = ae
		ai = af
		goto G
	case 1:
		d = e
		fN = ay
		bN = ag
		dH = V
		dI = ab
		dJ = Q
		dK = ac
		dL = ad
		E = ae
		F = af
		goto al
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		bn = e
		cF = ay
		cG = ag
		cH = V
		cI = ab
		cJ = Q
		cK = ac
		cL = ad
		cM = ae
		cN = af
		cO = v
		cP = w
		goto f
	case 16:
		bm = e
		cu = ay
		cv = ag
		cw = V
		cx = ab
		cy = Q
		cz = ac
		cA = ad
		cB = ae
		cC = af
		cD = v
		cE = w
		goto bg
	default:
	}
	hf = base.B2i32(Q != 154)
	if Q != 154 {
		bn = e
		cF = hf
		cG = ag
		cH = V
		cI = ab
		cJ = Q
		cK = ac
		cL = ad
		cM = ae
		cN = af
		cO = v
		cP = w
		goto f
	}
	eL = e + 28
	hg = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = 1
	eN = hg + eM
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN
	hh = *(*int32)(unsafe.Add(a, uint32(e+204)))
	eO = *(*int32)(unsafe.Add(a, uint32(e+200)))
	eP = hh - eO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eP
	hi = *(*int32)(unsafe.Add(a, uint32(e+172)))
	eQ = eO - hi
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eQ
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e+477))))
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c9
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	eS = e + 416
	m8 = *(*int64)(unsafe.Add(a, uint32(eS)))
	*(*int64)(unsafe.Add(a, uint32(b))) = m8
	if eR == eM {
		goto bB
	}
	eT = 0
bC:
	if eR == 255 {
		goto bD
	}
	eU = eT
bE:
	aS = 0
	bp = eU
	bq = hj
	az = eS
	br = eN
	aT = b + 32
	aU = b + 24
	aV = b + 16
	aW = b + 8
	goto z
bB:
	eT = 18
	goto bC
bD:
	eU = 32
	goto bE
A:
	da = 0
	hl = m.G1
	if hl == 2 {
		goto bF
	}
	bs = bq
	db = br
	dc = bp
	dd = aT
	de = aU
	df = aV
	dg = aW
	dh = b
	eW = da
bG:
	hz = m.G1
	if hz == 2 {
		goto bH
	}
	eX = da
bI:
	hG = m.G1
	if hG == 0 {
		goto bJ
	}
	ah = eW
	eZ = da
bK:
	hH = m.G1
	if hH == 0 {
		goto bL
	}
bM:
	hJ = m.G1
	e2 = 0
	if base.B2i32(hJ == e2)|base.B2i32(eX == e2) != 0 {
		goto bN
	}
	e3 = ah
bO:
	L = e3
bP:
	hM = m.G1
	if hM == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hX = m.G1
	if hX == 1 {
		g = e
		h = aS
		i = bp
		j = b
		k = bq
		l = az
		n = br
		o = aT
		p = aU
		q = aV
		r = aW
		s = v
		t = w
		u = 0
		goto a
	}
	aX = e4
	goto B
bF:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 36
	hp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(R)))
	hr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(R)+24))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+28))
	hx = *(*int32)(unsafe.Add(a, uint32(R)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bs = hq
	db = hy
	dc = hr
	dd = hs
	de = ht
	df = hu
	dg = hv
	dh = hw
	eW = hx
	goto bG
bR:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = df
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = dh
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = ah
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 36
	e4 = 0
	goto g
bH:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	eX = hF
	goto bI
bJ:
	eY = *(*int32)(unsafe.Add(a, uint32(bs)))
	ah = eY
	eZ = base.B2i32(eY == 0)
	goto bK
bL:
	if eZ != 0 {
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	di = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	e0 = hI - di
	e1 = ah + di
	bt = (-12 - e1) & 3
	if uint32(e0) < uint32(bt) {
		goto h
	}
	if !(uint32(e0-bt) < 48) {
		*(*int32)(unsafe.Add(a, uint32(ah+8))) = bt + di + 48
		L = bt + (e1 + 12)
		goto bP
	}
h:
	goto bM
bN:
	m.StepsLeft = c - 1
	hK = Fn7452(m, bs, 48, 4)
	a = m.M
	c = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto bR
	}
	e3 = hK
	goto bO
bQ:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = db
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(dc)
	hN = 142
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(hN)
	m9 = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = nd
	e4 = L
	goto g
C:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(e+420))) = e5
	*(*int32)(unsafe.Add(a, uint32(az))) = 18027464
	e6 = *(*int32)(unsafe.Add(a, uint32(e+456)))
	if e6 == e5 {
		bu = aS
		bv = az
		goto e
	}
	if e6 == 18019280 {
		goto bS
	}
	dj = 18019292
	hZ = *(*int32)(unsafe.Add(a, uint32(e+336)))
	if dj != hZ {
		bu = aS
		bv = dj
		goto e
	}
	bu = 8
	bv = dj
e:
	dk = aX + 2
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	e8 = e7 | bu
	*(*uint16)(unsafe.Add(a, uint32(dk))) = uint16(e8)
	dl = e8
	dm = e7
	dn = bv
	do = dk
	goto D
bS:
	bu = 4
	bv = az
	goto e
E:
	m.StepsLeft = c - 1
	Fn7641(m, e)
	a = m.M
	c = m.StepsLeft
	e9 = 1
	h1 = m.G1
	if h1 == e9 {
		g = e
		h = dl
		i = aX
		j = b
		k = dm
		l = dn
		n = do
		o = aT
		p = aU
		q = aV
		r = aW
		s = v
		t = w
		u = e9
		goto a
	}
	goto F
H:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(e+456))) = dr
	fe = e + 44
	h4 = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 1
	ds = e + 56
	h5 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr
	dt = ds
	aj = h4
	aZ = dr
	ak = h5
	goto I
J:
	m.StepsLeft = c - 1
	Fn7641(m, e)
	a = m.M
	c = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		g = e
		h = aY
		i = bw
		j = b
		k = dt
		l = aj
		n = aZ
		o = ak
		p = dp
		q = dq
		r = ai
		s = v
		t = w
		u = 2
		goto a
	}
	goto K
L:
	h9 = *(*int32)(unsafe.Add(a, uint32(e+192)))
	ff = *(*int32)(unsafe.Add(a, uint32(bw)))
	ia = *(*int32)(unsafe.Add(a, uint32(e+188)))
	a0 = ff
	W = ia
	bx = base.B2i32(5 < uint32(ff))
	al = h9
	goto M
N:
	if bx == 0 {
		goto bT
	}
	fg = bx
bU:
	by = (aY + 1) & 65535
	dv = fg
	goto O
bT:
	du = int32(1) << (uint(a0) % 32) & 50
	if du != 0 {
		fl = aY
		a1 = a0
		N = aZ
		bz = du
		goto T
	}
	fg = du
	goto bU
P:
	m.StepsLeft = c - 1
	id = Fn7642(m, e, 14, by)
	a = m.M
	c = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		g = e
		h = by
		i = a0
		j = b
		k = W
		l = aj
		n = aZ
		o = ak
		p = dv
		q = al
		r = ai
		s = v
		t = w
		u = 3
		goto a
	}
	fh = id
	goto Q
R:
	fi = e + 196
	ih = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = fi
	fk = ih
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = aj
	*(*int32)(unsafe.Add(a, uint32(e+56))) = ak
	a2 = base.B2i32(a1 != 4)
	goto V
W:
	fm = ij
	goto X
Y:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(f == 4) != 0 {
		goto bV
	}
bW:
	im = m.G1
	if im == 0 {
		fq = a2
		fr = a1
		fs = aj
		ft = ak
		goto ag
	}
	goto Z
bV:
	m.StepsLeft = c - 1
	Fn7641(m, e)
	a = m.M
	c = m.StepsLeft
	il = m.G1
	if il == 1 {
		g = e
		h = a2
		i = a1
		j = b
		k = W
		l = aj
		n = N
		o = ak
		p = bz
		q = al
		r = ai
		s = v
		t = w
		u = 4
		goto a
	}
	goto bW
aa:
	fn = *(*int32)(unsafe.Add(a, uint32(e+192)))
	io = *(*int32)(unsafe.Add(a, uint32(e+172)))
	bA = e + 4
	bB = fn
	bC = e + 276
	bD = fn - io
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn7497(m, bA, bC, bD, 0, 74)
	a = m.M
	c = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		g = e
		h = bA
		i = bB
		j = b
		k = W
		l = bC
		n = N
		o = bD
		p = bz
		q = al
		r = ai
		s = v
		t = w
		u = 5
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e+184))) = 0
	fo = e + 188
	*(*int32)(unsafe.Add(a, uint32(fo))) = bB
	fp = fo
	goto af
ah:
	if N != 0 {
		goto bX
	}
bY:
	C = 0
b:
	fz = e + 28
	iH = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = iH + 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(e+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fB - W
	fC = *(*int32)(unsafe.Add(a, uint32(e+172)))
	dx = W - fC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al - W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dx
	fD = *(*int32)(unsafe.Add(a, uint32(e+188)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB - fD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fD - fC
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	ne = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ng
	bF = iI
	bG = C
	bH = fA
	bI = b + 56
	bJ = b + 48
	bK = b + 40
	dy = dx
	goto ai
bZ:
	fu = N + 20
	iu = *(*int32)(unsafe.Add(a, uint32(fu)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	fv = 2
	fw = iv + fv
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
	ix = iw & 65534
	*(*uint16)(unsafe.Add(a, uint32(fw))) = uint16(ix)
	K = 0
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(N+fv))))
	if iy&8 != 0 {
		C = K
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(fu)))
	fx = *(*int32)(unsafe.Add(a, uint32(iz)))
	if fx == 0 {
		C = K
		goto b
	}
	am = fx
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if dw != 11 {
		goto b1
	}
	iA = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if iA != 0 {
		C = K
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(am+32)))
	if iB != 0 {
		C = K
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(am+36)))
	if iC != 0 {
		C = K
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(am+24)))
	if bE == 0 {
		C = K
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	if iD != 1 {
		C = K
		goto b
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bE+2))))
	if iE&8 != 0 {
		C = K
		goto b
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	fy = *(*int32)(unsafe.Add(a, uint32(iF)))
	if fy != 0 {
		am = fy
		goto b0
	}
	C = K
	goto b
bX:
	it = *(*int32)(unsafe.Add(a, uint32(N+16)))
	if it == 1 {
		goto bZ
	}
	goto bY
i:
	C = 4
	goto b
b2:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(am+2))))
	if iG&16 == 0 {
		C = K
		goto b
	}
	goto i
b1:
	if dw == 86 {
		goto b2
	}
	if dw == 142 {
		goto i
	}
	C = K
	goto b
aj:
	iK = m.G1
	if iK == 2 {
		goto b3
	}
	dz = bK
	fE = A
	dA = bG
	bL = bF
	dB = bH
	dC = bI
	dD = bJ
	dE = N
b4:
	iX = m.G1
	if iX == 2 {
		goto b5
	}
	fF = A
b6:
	i4 = m.G1
	if i4 == 0 {
		goto b7
	}
	an = fE
	fH = A
b8:
	i5 = m.G1
	if i5 == 0 {
		goto b9
	}
ca:
	i7 = m.G1
	fK = 0
	if base.B2i32(i7 == fK)|base.B2i32(fF == fK) != 0 {
		goto cb
	}
	fL = an
cc:
	T = fL
cd:
	ja = m.G1
	if ja == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jl = m.G1
	if jl == 1 {
		g = bF
		h = bG
		i = bH
		j = b
		k = bI
		l = bJ
		n = N
		o = bK
		p = dy
		q = al
		r = ai
		s = v
		t = w
		u = 6
		goto a
	}
	dG = fM
	goto ak
b3:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 32
	iO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(X)))
	iQ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(X)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(X)+16))
	iT = *(*int32)(unsafe.Add(a, uint32(X)+20))
	iU = *(*int32)(unsafe.Add(a, uint32(X)+28))
	iV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(X)+24))
	dz = iW
	fE = iU
	dA = iQ
	bL = iP
	dB = iV
	dC = iR
	dD = iS
	dE = iT
	goto b4
cf:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = 0
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = dz
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = an
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 32
	fM = 0
	goto j
b5:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	fF = i3
	goto b6
b7:
	fG = *(*int32)(unsafe.Add(a, uint32(bL)))
	an = fG
	fH = base.B2i32(fG == 0)
	goto b8
b9:
	if fH != 0 {
		goto k
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(an+8)))
	fI = i6 - dF
	fJ = an + dF
	bM = (-12 - fJ) & 3
	if uint32(fI) < uint32(bM) {
		goto k
	}
	if !(uint32(fI-bM) < 36) {
		*(*int32)(unsafe.Add(a, uint32(an+8))) = bM + dF + 36
		T = bM + (fJ + 12)
		goto cd
	}
k:
	goto ca
cb:
	m.StepsLeft = c - 1
	i8 = Fn7452(m, bL, 36, 4)
	a = m.M
	c = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto cf
	}
	fL = i8
	goto cc
ce:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = dE
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dB
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(dA)
	jb = 48
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(jb)
	nh = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(T)+28)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(dD)))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = nj
	fM = T
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 1
	fO = d + 456
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	dM = fO
	goto an
ao:
	m.StepsLeft = c - 1
	Fn7641(m, d)
	a = m.M
	c = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		g = d
		h = dM
		i = bN
		j = b
		k = dH
		l = dI
		n = dJ
		o = dK
		p = dL
		q = E
		r = F
		s = v
		t = w
		u = 7
		goto a
	}
	goto ap
aq:
	fP = d + 192
	jr = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	fR = d + 188
	js = *(*int32)(unsafe.Add(a, uint32(fR)))
	y = js
	O = fQ
	G = d + 184
	H = fR
	x = jr
	I = fP
	J = fQ - 26
	goto ar
as:
	switch J {
	case 0:
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 41, 42, 44:
		ge = O
		cg = G
		ch = H
		gf = I
		gg = J
		d9 = E
		ea = F
		eb = v
		ec = w
		goto a5
	case 15:
		b5 = O
		aG = G
		bc = H
		bd = I
		be = J
		bf = E
		bg = F
		bh = v
		bi = w
		goto aT
	case 37:
		dO = O
		goto ay
	case 43:
		b6 = O
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = E
		cc = F
		cd = v
		ce = w
		goto aY
	case 45:
		b4 = O
		aF = G
		a5 = H
		a6 = I
		a7 = J
		a8 = E
		a9 = F
		ba = v
		bb = w
		goto aO
	default:
		cf = O
		d1 = G
		d2 = H
		d3 = I
		d4 = J
		d5 = E
		d6 = F
		d7 = v
		d8 = w
		goto a2
	}
	goto at
au:
	m.StepsLeft = c - 1
	Fn7641(m, d)
	a = m.M
	c = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = d
		h = y
		i = O
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 8
		goto a
	}
	goto av
aw:
	m.StepsLeft = c - 1
	jx = Fn7700(m, d, G)
	a = m.M
	c = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		g = d
		h = y
		i = O
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 9
		goto a
	}
	dN = jx
	goto ax
az:
	m.StepsLeft = c - 1
	Fn7641(m, d)
	a = m.M
	c = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		g = d
		h = y
		i = dO
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 10
		goto a
	}
	goto aA
aB:
	fS = d + 28
	jD = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = jD + 1
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(I)))
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	fV = fU - bO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
	jE = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO - jE
	fW = d + 32
	jF = *(*int32)(unsafe.Add(a, uint32(fW)))
	jG = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = bO
	ao = fU
	aA = jG
	bP = fV
	aB = fW
	aC = fT
	bQ = base.B2i32(jF != bO)
	goto aC
aD:
	if bQ != 0 {
		goto cg
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if jI == ao {
		fX = d + 40
		jJ = *(*int32)(unsafe.Add(a, uint32(fX)))
		f2 = fX
		a4 = jJ
		bX = bQ
		bY = v
		bZ = w
		goto aJ
	}
cg:
	bR = d + 40
	bS = d + 364
	bT = d + 4
	goto aE
aF:
	jL = m.G1
	if jL == 2 {
		goto ch
	}
	bV = bT
	dP = bS
	dQ = a3
	dR = bP
ci:
	jU = m.G1
	jV = m.G1
	if jV == 2 {
		goto cj
	}
	fY = 0
ck:
	if base.B2i32(jU == 0)|base.B2i32(fY == 0) != 0 {
		goto cl
	}
	f0 = bV
cm:
	j4 = m.G1
	if j4 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ke = m.G1
	if ke == 1 {
		g = d
		h = y
		i = a3
		j = b
		k = ao
		l = aA
		n = x
		o = bP
		p = aB
		q = aC
		r = bR
		s = bS
		t = bT
		u = 11
		goto a
	}
	dS = f1
	goto aG
ch:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 16
	jP = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	jR = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = jQ
	dP = jR
	dQ = jS
	dR = jT
	goto ci
co:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = fZ
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dR
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 16
	f1 = 0
	goto l
cj:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 4
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	fY = j1
	goto ck
cl:
	fZ = 0
	m.StepsLeft = c - 1
	j2 = Fn7491(m, bV, dP, dQ, dR, fZ)
	a = m.M
	c = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		goto co
	}
	f0 = j2
	goto cm
cn:
	f1 = f0
	goto l
aH:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dS
	*(*int32)(unsafe.Add(a, uint32(d+36))) = ao
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3
	goto aI
aK:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nk
	b0 = b + 88
	goto aL
aM:
	b1 = 0
	ki = m.G1
	if ki == 2 {
		goto cp
	}
	b2 = aA
	dT = aC
	dU = b0
	dV = a4
	f3 = b1
	dW = b1
cq:
	kt = m.G1
	if kt == 2 {
		goto cr
	}
	f4 = b1
cs:
	kA = m.G1
	if kA == 0 {
		goto ct
	}
	ap = f3
	f6 = b1
cu:
	kB = m.G1
	if kB == 0 {
		goto cv
	}
cw:
	kD = m.G1
	f9 = 0
	if base.B2i32(kD == f9)|base.B2i32(f4 == f9) != 0 {
		goto cx
	}
	ga = ap
cy:
	aq = ga
cz:
	kG = m.G1
	if kG == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kR = m.G1
	if kR == 1 {
		g = d
		h = y
		i = b0
		j = b
		k = ao
		l = aA
		n = x
		o = a4
		p = aB
		q = aC
		r = bX
		s = bY
		t = bZ
		u = 12
		goto a
	}
	dY = gb
	goto aN
cp:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 24
	km = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(aD)))
	ko = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	kr = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	ks = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b2 = kn
	dT = ks
	dU = kp
	dV = kq
	f3 = kr
	dW = ko
	goto cq
cB:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b2
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = ap
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 24
	gb = 0
	goto m
cr:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	f4 = kz
	goto cs
ct:
	f5 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ap = f5
	f6 = base.B2i32(f5 == 0)
	goto cu
cv:
	if f6 != 0 {
		goto n
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	f7 = kC - dX
	f8 = ap + dX
	b3 = (-12 - f8) & 3
	if uint32(f7) < uint32(b3) {
		goto n
	}
	if !(uint32(f7-b3) < 20) {
		*(*int32)(unsafe.Add(a, uint32(ap+8))) = b3 + dX + 20
		aq = b3 + (f8 + 12)
		goto cz
	}
n:
	goto cw
cx:
	m.StepsLeft = c - 1
	kE = Fn7452(m, b2, 20, 4)
	a = m.M
	c = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		goto cB
	}
	ga = kE
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dT
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(dW)
	kH = 63
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(kH)
	nl = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = nl
	gb = aq
	goto m
aP:
	m.StepsLeft = c - 1
	Fn7641(m, d)
	a = m.M
	c = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		g = d
		h = y
		i = b4
		j = b
		k = aF
		l = a5
		n = x
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = bb
		u = 13
		goto a
	}
	goto aQ
aR:
	m.StepsLeft = c - 1
	kW = Fn7701(m, d, aF)
	a = m.M
	c = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		g = d
		h = y
		i = b4
		j = b
		k = aF
		l = a5
		n = x
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = bb
		u = 14
		goto a
	}
	dZ = kW
	goto aS
aU:
	m.StepsLeft = c - 1
	Fn7641(m, d)
	a = m.M
	c = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		g = d
		h = y
		i = b5
		j = b
		k = aG
		l = bc
		n = x
		o = bd
		p = be
		q = bf
		r = bg
		s = bh
		t = bi
		u = 15
		goto a
	}
	goto aV
aW:
	m.StepsLeft = c - 1
	k2 = Fn7696(m, d, aG)
	a = m.M
	c = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		g = d
		h = y
		i = b5
		j = b
		k = aG
		l = bc
		n = x
		o = bd
		p = be
		q = bf
		r = bg
		s = bh
		t = bi
		u = 16
		goto a
	}
	d0 = k2
	goto aX
aZ:
	m.StepsLeft = c - 1
	Fn7641(m, d)
	a = m.M
	c = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		g = d
		h = y
		i = b6
		j = b
		k = b7
		l = b8
		n = x
		o = b9
		p = ca
		q = cb
		r = cc
		s = cd
		t = ce
		u = 17
		goto a
	}
	goto a0
a3:
	gc = base.B2i32(cf == 128)
	if cf == 128 {
		aJ = d
		cU = y
		cV = gc
		bo = d1
		cW = d2
		cX = x
		cY = d3
		cZ = d4
		c0 = d5
		c1 = d6
		c2 = d7
		c3 = d8
		goto br
	}
	gd = gc
	goto a4
a6:
	la = *(*int32)(unsafe.Add(a, uint32(d+172)))
	ci = d + 4
	cj = d + 276
	ck = x - la
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn7497(m, ci, cj, ck, 0, 75)
	a = m.M
	c = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		g = d
		h = y
		i = ci
		j = b
		k = cg
		l = ch
		n = x
		o = cj
		p = ck
		q = d9
		r = ea
		s = eb
		t = ec
		u = 18
		goto a
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	*(*int32)(unsafe.Add(a, uint32(ch))) = x
	goto bb
bc:
	lf = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lg = *(*int32)(unsafe.Add(a, uint32(d+192)))
	gk = d + 28
	lh = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = lh + 1
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lg - lf
	li = *(*int32)(unsafe.Add(a, uint32(d)))
	nm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nm
	cr = li
	bj = b + 80
	bk = gl
	goto bd
be:
	bl = 0
	lk = m.G1
	if lk == 2 {
		goto cC
	}
	cs = cr
	ed = bk
	ee = bj
	ef = bl
	gm = bl
	eg = bl
cD:
	lv = m.G1
	if lv == 2 {
		goto cE
	}
	gn = bl
cF:
	lC = m.G1
	if lC == 0 {
		goto cG
	}
	ar = gm
	gq = bl
cH:
	lD = m.G1
	if lD == 0 {
		goto cI
	}
cJ:
	lF = m.G1
	gt = 0
	if base.B2i32(lF == gt)|base.B2i32(gn == gt) != 0 {
		goto cK
	}
	gu = ar
cL:
	as = gu
cM:
	lI = m.G1
	if lI == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lT = m.G1
	if lT == 1 {
		g = d
		h = y
		i = cr
		j = b
		k = bj
		l = bk
		n = x
		o = cl
		p = cm
		q = cn
		r = co
		s = cp
		t = cq
		u = 19
		goto a
	}
	ei = gv
	goto bf
cC:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 24
	lo = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = *(*int32)(unsafe.Add(a, uint32(aH)))
	lq = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	lt = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	lu = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cs = lp
	ed = lu
	ee = lr
	ef = ls
	gm = lt
	eg = lq
	goto cD
cO:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = cs
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = ar
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 24
	gv = 0
	goto o
cE:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	gn = lB
	goto cF
cG:
	gp = *(*int32)(unsafe.Add(a, uint32(cs)))
	ar = gp
	gq = base.B2i32(gp == 0)
	goto cH
cI:
	if gq != 0 {
		goto p
	}
	lE = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	gr = lE - eh
	gs = ar + eh
	ct = (-12 - gs) & 3
	if uint32(gr) < uint32(ct) {
		goto p
	}
	if !(uint32(gr-ct) < 20) {
		*(*int32)(unsafe.Add(a, uint32(ar+8))) = ct + eh + 20
		as = ct + (gs + 12)
		goto cM
	}
p:
	goto cJ
cK:
	m.StepsLeft = c - 1
	lG = Fn7452(m, cs, 20, 4)
	a = m.M
	c = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto cO
	}
	gu = lG
	goto cL
cN:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ed
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(eg)
	lJ = 51
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(lJ)
	nn = *(*int64)(unsafe.Add(a, uint32(ee)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = nn
	gv = as
	goto o
bh:
	m.StepsLeft = c - 1
	lW = Fn7678(m, bm, cu, 0)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		g = bm
		h = cu
		i = cv
		j = b
		k = cw
		l = cx
		n = cy
		o = cz
		p = cA
		q = cB
		r = cC
		s = cD
		t = cE
		u = 20
		goto a
	}
	ej = lW
	goto bi
bk:
	m.StepsLeft = c - 1
	Fn7641(m, bn)
	a = m.M
	c = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		g = bn
		h = cF
		i = cG
		j = b
		k = cH
		l = cI
		n = cJ
		o = cK
		p = cL
		q = cM
		r = cN
		s = cO
		t = cP
		u = 21
		goto a
	}
	goto bl
bm:
	er = *(*int32)(unsafe.Add(a, uint32(at+188)))
	l4 = *(*int32)(unsafe.Add(a, uint32(at+172)))
	l5 = *(*int32)(unsafe.Add(a, uint32(at+192)))
	cQ = l5 - er
	cR = at + 4
	es = er
	cS = at + 276
	cT = er - l4
	goto bn
bo:
	m.StepsLeft = c - 1
	Fn7497(m, cR, cS, cT, cQ, 40)
	a = m.M
	c = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		g = cQ
		h = cR
		i = es
		j = b
		k = cS
		l = cT
		n = ek
		o = el
		p = em
		q = en
		r = eo
		s = ep
		t = eq
		u = 22
		goto a
	}
	goto bp
bq:
	c7 = 0
	c8 = b
	goto d
bs:
	m.StepsLeft = c - 1
	Fn7641(m, aJ)
	a = m.M
	c = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		g = aJ
		h = cU
		i = cV
		j = b
		k = bo
		l = cW
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c2
		t = c3
		u = 23
		goto a
	}
	goto bt
bu:
	m.StepsLeft = c - 1
	mc = Fn7698(m, aJ, bo)
	a = m.M
	c = m.StepsLeft
	md = m.G1
	if md == 1 {
		g = aJ
		h = cU
		i = cV
		j = b
		k = bo
		l = cW
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c2
		t = c3
		u = 24
		goto a
	}
	gA = mc
	goto bv
bw:
	gB = U + 28
	mf = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = mf + 1
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	*(*int32)(unsafe.Add(a, uint32(z)+116)) = au - Z
	mg = *(*int32)(unsafe.Add(a, uint32(U+172)))
	et = Z - mg
	*(*int32)(unsafe.Add(a, uint32(z)+112)) = et
	*(*int32)(unsafe.Add(a, uint32(z)+120)) = et
	mh = *(*int32)(unsafe.Add(a, uint32(P+12)))
	mi = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(z)+124)) = mh + mi - et
	mj = *(*int32)(unsafe.Add(a, uint32(U)))
	no = *(*int64)(unsafe.Add(a, uint32(z)+112))
	*(*int64)(unsafe.Add(a, uint32(z)+64)) = no
	np = *(*int64)(unsafe.Add(a, uint32(z)+120))
	*(*int64)(unsafe.Add(a, uint32(z)+72)) = np
	eu = mj
	ev = z + 72
	ew = gC
	ex = z - -64
	goto bx
by:
	c4 = 0
	ml = m.G1
	if ml == 2 {
		goto cP
	}
	ey = P
	gD = c4
	c5 = eu
	ez = ew
	eA = ev
	eB = ex
	eC = c4
cQ:
	mx = m.G1
	if mx == 2 {
		goto cR
	}
	gE = c4
cS:
	mE = m.G1
	if mE == 0 {
		goto cT
	}
	aw = gD
	gG = c4
cU:
	mF = m.G1
	if mF == 0 {
		goto cV
	}
cW:
	mH = m.G1
	gJ = 0
	if base.B2i32(mH == gJ)|base.B2i32(gE == gJ) != 0 {
		goto cX
	}
	gK = aw
cY:
	aa = gK
cZ:
	mK = m.G1
	if mK == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mV = m.G1
	if mV == 1 {
		g = eu
		h = ev
		i = P
		j = z
		k = ew
		l = ex
		n = au
		o = aM
		p = aN
		q = aO
		r = aP
		s = aQ
		t = aR
		u = 25
		goto a
	}
	gM = gL
	goto bz
cP:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 28
	mp = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(av)))
	mr = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(av)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(av)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(av)+24))
	mv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ey = mw
	gD = mu
	c5 = mq
	ez = mv
	eA = ms
	eB = mt
	eC = mr
	goto cQ
c1:
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = 0
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 4
	mR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c5
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = eB
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ey
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = aw
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 28
	gL = 0
	goto q
cR:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 4
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	gE = mD
	goto cS
cT:
	gF = *(*int32)(unsafe.Add(a, uint32(c5)))
	aw = gF
	gG = base.B2i32(gF == 0)
	goto cU
cV:
	if gG != 0 {
		goto r
	}
	mG = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	gH = mG - eD
	gI = aw + eD
	c6 = (-12 - gI) & 3
	if uint32(gH) < uint32(c6) {
		goto r
	}
	if !(uint32(gH-c6) < 28) {
		*(*int32)(unsafe.Add(a, uint32(aw+8))) = c6 + eD + 28
		aa = c6 + (gI + 12)
		goto cZ
	}
r:
	goto cW
cX:
	m.StepsLeft = c - 1
	mI = Fn7452(m, c5, 28, 4)
	a = m.M
	c = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		goto c1
	}
	gK = mI
	goto cY
c0:
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = ey
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ez
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(eC)
	mL = 49
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(mL)
	nq = *(*int64)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = nr
	gL = aa
	goto q
bA:
	m.G0 = c8 + 128
	m.StepsLeft = c
	return c7
}
func Fn7757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7641(m, d)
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
	f9 = *(*int32)(unsafe.Add(a, uint32(bD*12)+uint32(_consts[61])))
	jX = base.B2i32(f9 == 0)
	if f9 == 0 {
		dV = bW
		goto k
	}
	dU = jX
	goto c9
da:
	m.StepsLeft = b - 1
	Fn8019(m, 16892503, 16885231, 13365, 16822993)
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
	j3 = *(*int32)(unsafe.Add(a, uint32(gc*12)+uint32(_consts[61])))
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
	Fn7497(m, e, f, bX, bZ, bY)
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
	Fn7641(m, d)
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
	kt = Fn7787(m, d, b1)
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
	kw = Fn7850(m, d, l, ah, gq)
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
	Fn7758(m, d, b2, ah)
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
	gw = *(*int32)(unsafe.Add(a, uint32(bG*12)+uint32(_consts[61])))
	kV = base.B2i32(gw == 0)
	if gw == 0 {
		d4 = b3
		goto m
	}
	d3 = kV
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn8019(m, 16892503, 16885231, 13365, 16822993)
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
	k1 = *(*int32)(unsafe.Add(a, uint32(gz*12)+uint32(_consts[61])))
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
	Fn7676(m, cA, d, 14, 4, 131, j)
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
	lk = Fn7732(m, d, bm, gC)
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
	Fn7497(m, e, f, bI, bH, 295)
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
	lt = Fn7646(m, d, ah, 0, bm)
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
	lA = Fn7510(m, cC, aX, aY, cD)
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
	Fn7501(m, e, f, cI, aY, cH, cG)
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
	lM = Fn7761(m, d, cK)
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
	lS = Fn7692(m, d, cM)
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
	lX = Fn7693(m, d, cO)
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
	mw = Fn7452(m, cT, 20, 4)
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
	mL = Fn7646(m, d, ah, 0, cV)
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
	Fn7676(m, c5, d, 14, 6, 132, j)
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
	mU = Fn7732(m, d, ai, g8)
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
	Fn7497(m, e, f, c7, c8, 295)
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
	m6 = Fn7850(m, d, l, ai, he)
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
	Fn7758(m, d, ca, ai)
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
	Fn7641(m, d)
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
	Fn7497(m, e, f, dd, 0, 133)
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
	Fn7676(m, dh, d, 14, 4, 135, j)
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
	nz = Fn7732(m, d, bn, hq)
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
	Fn7497(m, e, f, dj, dk, 295)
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
	nJ = Fn7646(m, d, ai, cc, bn)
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
	Fn7676(m, do, d, 14, 4, 100, j)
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
	nS = Fn7732(m, d, ar, hw)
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
	Fn7497(m, e, f, dq, dr, 295)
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
	Fn7788(m, d, l, ar, ce)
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
	oC = Fn7452(m, dL, 28, 4)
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
	Fn7526(m, aA, ak, aE)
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
	Fn7641(m, ax)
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
	h0 = *(*int32)(unsafe.Add(a, uint32(bT*12)+uint32(_consts[61])))
	pp = base.B2i32(h0 == 0)
	if h0 == 0 {
		eH = cn
		goto u
	}
	eG = pp
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn8019(m, 16892503, 16885231, 13365, 16822993)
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
	pv = *(*int32)(unsafe.Add(a, uint32(h3*12)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = 16852467
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(bU))) = 16896198
	fd = bU
	goto e6
e7:
	m.StepsLeft = b - 1
	p1 = Fn8087(m, 18620688, 16972695, fd)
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
	qw = *(*int32)(unsafe.Add(a, _consts[38]))
	fe = qw
	goto fh
fi:
	iN = 1
	m.StepsLeft = b - 1
	qy = Fn8092(m, 16963964, 33, iN, fe)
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
