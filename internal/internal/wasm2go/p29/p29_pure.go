package p29

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p19"
	"unsafe"
)

func Fn48(m *base.Module) {
	return
}
func Fn325(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, kq, kr, ks, kt, ku, P, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var kE, kF, kG, kH, kI, kJ, kK, kL, z, aO, fW, fX, aj, aP, fY, aQ int32
	var bT, a8, J, S, aR, K, L, N, O, kM, kN, kO, kP, kQ, kR, kS int32
	var e, kT, fZ, ab, dH, aB, kU, dI, f0, kV, kW, f1, f2, kX, bU, bV int32
	var kY, f3, kZ, k0, bW, k1, f4, f5, aC, ae, f6, ap, f7, dJ, bX, k2 int32
	var aS, f8, k3, f9, k4, ga, gb, k5, bY, a9, ba, k6, k7, gc, k8, aT int32
	var k9, gd, dK, dL, dM, dN, dO, dP, dQ, la, ge, gf, gg, G, aq, bb int32
	var ar, bc, H, af, lb, gh, lc, dR, gi, bZ, dS, ld, le, lf, d, lg int32
	var lh, li, gj, as, bd, lj, gk, lk, dT, ll, lm, ln, lo, lp, gl, lq int32
	var lr, at, gm, ls, lt, lu, lv, lw, lx, ly, gn, lz, lA, gp, lB, gq int32
	var dU, lC, lD, gr, lE, gs, lF, lG, gt, lH, lI, gu, lJ, lK, lL, lM int32
	var gv, gw, lN, gx, gy, lO, gz, gA, lP, lQ, lR, lS, lT, lU, lV, lW int32
	var gB, lX, lY, lZ, l2, l3, l4, l5, be, bf, gC, l6, l7, l8, dV, l9 int32
	var gD, gE, bg, gF, bh, b0, gG, ma, dW, aU, b1, mb, dX, dY, mc, md int32
	var b2, me, gH, gI, gJ, dZ, gK, gL, gM, b3, b4, au, b5, V, mf, gN int32
	var gO, gP, gQ, gR, mg, aV, av, aW, mh, gS, mi, d0, mj, mk, ml, mm int32
	var mn, bi, mo, mp, mq, mr, ms, d1, d2, d3, d4, gT, mt, mu, mv, mw int32
	var mx, my, mz, gU, mA, d5, gV, mB, gW, gX, d6, d7, mC, gY, b6, gZ int32
	var mD, mE, g0, mF, mG, mH, mI, mJ, mK, mL, bj, mM, mN, mO, g1, mP int32
	var d8, mQ, d9, mR, ea, mS, mT, mU, mV, mW, bk, mX, mY, mZ, m0, m1 int32
	var eb, ec, ed, ee, g2, m2, m3, m4, m5, m6, m7, m8, g3, m9, ef, g4 int32
	var na, g5, g6, eg, eh, nb, g7, b7, g8, nc, nd, g9, ne, nf, ng, nh int32
	var ni, nj, nk, bl, nl, nm, nn, ha, no, aX, np, hb, ei, nq, nr, ns int32
	var ej, nt, hc, hd, he, c, hf, nu, hg, hh, hi, nv, hj, aD, ek, nw int32
	var hk, nx, ny, aY, nz, nA, nB, el, em, b8, nC, en, eo, nD, nE, ep int32
	var nF, eq, hl, hm, hn, ho, hp, bm, b9, ca, cb, nG, hq, hr, nH, er int32
	var nI, nJ, nK, nL, nM, es, nN, nO, nP, bn, hs, ht, nQ, nR, nS, nT int32
	var nU, nV, nW, et, nX, nY, nZ, cc, eu, n0, hu, n1, n2, ag, n3, n4 int32
	var n5, hv, n6, n7, hw, hx, ev, hy, n8, hz, hA, hB, hC, n9, oa, ob int32
	var oc, od, oe, ew, of, og, oh, hD, oi, hE, oj, ok, hF, aw, hG, bo int32
	var ol, om, hH, aE, on, hI, oo, op, aF, oq, or, os, ex, aZ, cd, ot int32
	var ey, ez, ou, ov, eA, ow, hJ, hK, hL, hM, hN, hO, hP, bp, bq, br int32
	var ce, ox, hQ, oy, eB, oz, oA, oB, oC, oD, hR, oE, oF, hS, hT, oG int32
	var oH, oI, oJ, oK, oL, oM, eC, oN, oO, oP, cf, cg, oQ, hU, oR, oS int32
	var aG, oT, eD, oU, oV, hV, oW, oX, oY, hW, hX, hY, oZ, o0, o1, o2 int32
	var o3, o4, hZ, o5, o6, o7, h0, o8, ax, o9, a0, pa, pb, pc, eE, pd int32
	var pe, pf, h1, h2, h3, x, pg, h4, B, h5, A, ch, ci, cj, ck, cl int32
	var a1, cm, cn, co, cp, cq, ph, h6, C, eF, eG, eH, eI, eJ, eK, a2 int32
	var eL, eM, eN, pi, h7, h8, h9, ia, ib, ic, id, y, aa, ie, ah, ay int32
	var D, E, T, pj, ig, eO, ac, pk, ih, pl, pm, pn, ii, po, eP, cr int32
	var bs, pp, bt, pq, ij, pr, eQ, ps, pt, pu, pv, pw, cs, px, py, pz int32
	var pA, eR, eS, ik, il, pB, pC, pD, pE, pF, pG, pH, im, pI, pJ, bu int32
	var ct, cu, eT, pK, in, pL, pM, io, pN, pO, eU, ip, pP, pQ, pR, pS int32
	var pT, pU, cv, pV, pW, pX, iq, pY, ir, eV, pZ, p0, p1, ak, p2, az int32
	var p3, cw, p4, p5, p6, eW, p7, cx, eX, p8, p9, qa, cy, qb, qc, qd int32
	var eY, qe, is, eZ, cz, cA, qf, qg, bv, it, qh, e0, qi, qj, qk, ql int32
	var qm, e1, qn, qo, qp, W, cB, iu, qq, qr, qs, qt, qu, qv, qw, bw int32
	var qx, bx, qy, by, cC, cD, aH, qz, iv, e2, qA, iw, qB, qC, qD, ix int32
	var e3, aI, qE, qF, cE, iy, qG, iz, qH, qI, qJ, iA, qK, cF, cG, qL int32
	var iB, qM, qN, qO, bz, bA, qP, qQ, qR, cH, cI, cJ, qS, qT, qU, qV int32
	var qW, qX, e4, qY, qZ, q0, cK, q1, iC, iD, q2, e5, cL, bB, q3, e6 int32
	var e7, q4, q5, e8, q6, e9, cM, F, cN, q7, q8, fa, I, q9, iE, ra int32
	var cO, iF, iG, fb, a3, a4, rb, rc, rd, bC, re, iH, rf, bD, rg, iI int32
	var rh, fc, ri, rj, rk, rl, rm, fd, rn, ro, rp, X, cP, iJ, rq, rr int32
	var rs, rt, ru, rv, rw, bE, rx, bF, ry, bG, cQ, cR, aJ, rz, iK, fe int32
	var rA, iL, rB, rC, rD, iM, ff, aK, rE, rF, cS, iN, rG, iO, rH, rI int32
	var rJ, iP, rK, cT, cU, rL, iQ, rM, rN, rO, bH, bI, rP, rQ, rR, cV int32
	var cW, cX, rS, rT, rU, rV, rW, rX, fg, rY, rZ, r0, cY, r1, iR, iS int32
	var r2, r3, cZ, r4, r5, r6, iT, a5, iU, a6, r7, iV, iW, iX, iY, r8 int32
	var iZ, i0, fh, al, r9, i1, sa, sb, a7, sc, sd, se, i2, c0, sf, fi int32
	var fj, sg, sh, fk, si, fl, i3, i4, i5, i6, c1, c2, c3, U, sj, c4 int32
	var sk, i7, i8, i9, ja, sl, jb, jc, fm, am, sm, jd, sn, so, c5, sp int32
	var sq, sr, fn, bJ, c6, ss, fo, fp, st, su, fq, sv, je, c7, jf, jg int32
	var jh, ji, Y, bK, ad, sw, sx, bL, jj, sy, sz, sA, c8, sB, jk, fr int32
	var sC, sD, sE, jl, jm, sF, fs, jn, jo, jp, sG, jq, jr, ft, fu, an int32
	var sH, js, sI, sJ, c9, sK, sL, sM, jt, ju, da, aL, sN, fv, fw, sO int32
	var sP, fx, sQ, fy, jv, jw, db, dc, sR, dd, sS, fz, sT, sU, sV, sW int32
	var sX, fA, sY, sZ, s0, bM, jx, jy, s1, s2, s3, s4, s5, s6, s7, fB int32
	var s8, s9, ta, de, fC, tb, jz, tc, td, ai, te, tf, tg, jA, th, ti int32
	var jB, jC, fD, jD, tj, jE, jF, jG, jH, tk, tl, tm, tn, to, tp, fE int32
	var tq, tr, ts, jI, tt, jJ, tu, tv, jK, jL, df, ao, tw, jM, jN, jO int32
	var tx, jP, jQ, fF, aA, ty, jR, tz, tA, bN, tB, tC, tD, fG, dg, fH int32
	var tE, fI, fJ, tF, tG, fK, tH, fL, jS, jT, jU, jV, jW, fM, dh, di int32
	var dj, dk, dl, tI, fN, tJ, tK, tL, tM, tN, fO, tO, tP, tQ, Z, dm int32
	var jX, tR, tS, tT, tU, tV, tW, tX, bO, tY, bP, tZ, bQ, dn, do, aM int32
	var t0, jY, fP, t1, jZ, t2, t3, t4, j0, fQ, aN, t5, t6, dp, j1, t7 int32
	var j2, t8, t9, ua, j3, ub, dq, dr, uc, j4, ud, ue, uf, bR, bS, ug int32
	var uh, ui, ds, dt, du, uj, uk, ul, um, un, uo, fR, up, uq, ur, dv int32
	var us, j5, ut, uu, dw, uv, uw, ux, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, uy, j6, j7, fS, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int32
	var kj, uz, kk, uA, uB, uC, uD, uE, kl, uF, uG, fT, km, uH, uI, uJ int32
	var uK, uL, uM, uN, kn, uO, uP, dG, uQ, fU, fV, uR, ko, uS, uT, uU int32
	var uV, uW, uX, uY, uZ, kp, u0, u1, u2, u3, u4, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, u5, u6, u7, u8 int32
	var u9, va, Q, vb, vc, vd int32
	_ = oV
	R = 0
	kq = m.G1
	if kq == 2 {
		goto O
	}
	z = l0
	aO = l1
	fW = R
	fX = R
	aj = R
	aP = R
	fY = R
	aQ = R
	bT = R
	a8 = R
	J = R
	S = R
	aR = R
	K = R
	L = R
	N = R
	O = R
P:
	kM = m.G1
	if kM == 2 {
		goto Q
	}
	e = R
R:
	kT = m.G1
	if kT == 0 {
		goto S
	}
	ab = fW
	dH = fX
	aB = fY
T:
	kU = m.G1
	if kU == 0 {
		goto U
	}
	bU = dH
	bV = bT
V:
	kY = m.G1
	f3 = 0
	if base.B2i32(kY == f3)|base.B2i32(e == f3) != 0 {
		goto W
	}
	bW = a8
X:
	k1 = m.G1
	if k1 == 0 {
		goto Y
	}
	f4 = bU
	f5 = aB
	aC = bV
Z:
	ae = f4
	f6 = aP
	ap = f5
	f7 = aQ
	dJ = bW
	bX = aR
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = m.G1
	if k2 == 0 {
		goto ab
	}
	bY = f6
	a9 = f7
	ba = bX
ac:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(e == 1) != 0 {
		goto ad
	}
	aT = dJ
ae:
	k9 = m.G1
	if k9 == 0 {
		goto af
	}
	dK = ae
	dL = bY
	dM = ap
	dN = a9
	dO = aC
	dP = aT
	dQ = ba
o:
	la = m.G1
	if la == 0 {
		goto ag
	}
	gf = dK
	gg = dP
ah:
	G = gf
	aq = dL
	bb = dM
	ar = dN
	bc = dO
	H = gg
	af = dQ
c:
	lb = m.G1
	if lb == 0 {
		goto ai
	}
	bZ = bb
	dS = bc
aj:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(e == 2) != 0 {
		goto ak
	}
	d = bZ
al:
	lg = m.G1
	if lg == 0 {
		goto am
	}
	as = ab
	bd = dS
an:
	lj = m.G1
	if bd != 0 {
		goto ao
	}
	gk = 1
ap:
	if gk != 0 {
		goto aq
	}
ar:
	l6 = m.G1
	if l6 == 0 {
		goto as
	}
	gD = ar
	gE = bd
at:
	bg = as
	gF = aq
	bh = gD
	b0 = gE
	gG = af
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = m.G1
	if ma == 0 {
		goto av
	}
	aU = gF
	b1 = gG
aw:
	mb = m.G1
	if mb == 0 {
		goto ax
	}
	dY = b1
ay:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(e == 4) != 0 {
		goto az
	}
aA:
	b2 = dY
p:
	me = m.G1
	if me == 0 {
		goto aB
	}
	gK = bg
	gL = bh
	gM = b0
aC:
	b3 = gK
	b4 = aU
	au = gL
	b5 = gM
	V = b2
m:
	mf = m.G1
	if mf == 0 {
		goto aD
	}
	aV = b3
	av = b4
	aW = b5
aE:
	mh = m.G1
	if aV != 0 {
		goto aF
	}
	gS = 1
aG:
	if gS != 0 {
		goto aH
	}
	d9 = aj
aI:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(e == 6) != 0 {
		goto aJ
	}
	aX = d9
aK:
	np = m.G1
	if np == 0 {
		goto aL
	}
	ei = aV
aM:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(e == 7) != 0 {
		goto aN
	}
	ej = ei
aO:
	nt = m.G1
	if nt == 0 {
		goto aP
	}
	hd = aW
aQ:
	he = ej
	c = aX
	hf = hd
aR:
	nu = m.G1
	if nu == 0 {
		goto aS
	}
	aD = he
	ek = hf
aT:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(e == 8) != 0 {
		goto aU
	}
	aY = au
aV:
	nz = m.G1
	if nz == 0 {
		goto aW
	}
	em = av
	b8 = ek
aX:
	nC = m.G1
	if nC == 0 {
		goto aY
	}
	eo = b8
aZ:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(e == 9) != 0 {
		goto a0
	}
a1:
	ep = eo
q:
	nF = m.G1
	if nF == 0 {
		goto a2
	}
	bm = aD
	b9 = G
	ca = em
	cb = ep
a3:
	nG = m.G1
	if nG|b9 == 0 {
		goto a4
	}
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(e == 10) != 0 {
		goto a5
	}
	hE = bm
a6:
	oj = m.G1
	if oj == 0 {
		goto a7
	}
	hF = ca
a8:
	aw = hE
	hG = b9
	bo = hF
a9:
	ol = m.G1
	if ol == 0 {
		goto ba
	}
	aE = hG
bb:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(e == 11) != 0 {
		goto bc
	}
	aF = aY
bd:
	oq = m.G1
	if oq == 0 {
		goto be
	}
	aZ = bo
	cd = cb
bf:
	ot = m.G1
	if ot == 0 {
		goto bg
	}
	ez = cd
bh:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(e == 12) != 0 {
		goto bi
	}
bj:
	eA = ez
r:
	ow = m.G1
	if ow == 0 {
		goto bk
	}
	bp = aw
	bq = aE
	br = eA
	ce = S
bl:
	ox = m.G1
	if bq != 0 {
		goto bm
	}
	hQ = 1
bn:
	if hQ != 0 {
		goto bo
	}
	h2 = z
	h3 = bq
	x = ce
bp:
	pg = m.G1
	if pg == 0 {
		goto bq
	}
	B = br
	h5 = J
	A = V
br:
	ch = h2
	ci = bp
	cj = h3
	ck = aZ
	cl = aF
	a1 = H
	cm = h5
	cn = K
	co = L
	cp = N
	cq = O
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = m.G1
	if ph == 0 {
		goto bs
	}
	h6 = co
	C = cq
bt:
	eF = ch
	eG = ci
	eH = cj
	eI = ck
	eJ = cl
	eK = a1
	a2 = cm
	eL = cn
	eM = h6
	eN = cp
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = m.G1
	if pi == 0 {
		goto bu
	}
	h8 = eF
	h9 = eH
	ia = eI
	ib = eL
bv:
	ic = h8
	id = eG
	y = h9
	aa = ia
	ie = eJ
	ah = eK
	ay = a2
	D = ib
	E = eM
	T = eN
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = m.G1
	if pj == 0 {
		goto bx
	}
	eO = ic
	ac = ie
by:
	pk = m.G1
	if pk == 0 {
		goto bz
	}
	cr = eO
	bs = id
bA:
	pp = m.G1
	if pp == 0 {
		goto bB
	}
	bt = cr
bC:
	pq = m.G1
	if bt != 0 {
		goto bD
	}
	ij = 1
bE:
	if ij != 0 {
		goto bF
	}
	eV = bt
bG:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(e == 17) != 0 {
		goto bH
	}
	ak = bs
bI:
	p2 = m.G1
	if p2 != 0 {
		goto bJ
	}
	az = base.B2i32(ak&1 == 0)
bK:
	p3 = m.G1
	if p3 == 0 {
		goto bL
	}
	cw = ay
bM:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(e == 18) != 0 {
		goto bN
	}
	eW = ah
bO:
	p7 = m.G1
	if p7 == 0 {
		ch = az
		ci = ak
		cj = y
		ck = aa
		cl = ac
		a1 = eW
		cm = cw
		cn = D
		co = E
		cp = T
		cq = C
		goto n
	}
	cx = eW
	eX = cw
bP:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(e == 19) != 0 {
		goto bQ
	}
	cy = eX
bR:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(e == 20) != 0 {
		goto bS
	}
	eY = cx
bT:
	qe = m.G1
	if qe == 0 {
		ch = az
		ci = ak
		cj = y
		ck = aa
		cl = ac
		a1 = eY
		cm = cy
		cn = D
		co = E
		cp = T
		cq = C
		goto n
	}
	is = az
	eZ = ak
	cz = eY
	cA = cy
bU:
	qf = m.G1
	qg = m.G1
	if qg != 0 {
		goto bV
	}
	bv = base.B2i32(x == 0)
bW:
	if bv != 0 {
		goto bX
	}
	it = 1
bY:
	if it != 0 {
		goto bZ
	}
	iD = bv
b0:
	q2 = m.G1
	if q2 == 0 {
		goto b1
	}
	cL = iD
	bB = eZ
b2:
	q3 = m.G1
	if q3 == 0 {
		goto b3
	}
	e7 = cL
b4:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(e == 22) != 0 {
		goto b5
	}
b6:
	e8 = e7
t:
	q6 = m.G1
	if q6 == 0 {
		goto b7
	}
	e9 = e8
	cM = bB
	F = cz
	cN = cA
u:
	q7 = m.G1
	if q7 == 0 {
		goto b8
	}
	fa = e9
	I = cM
b9:
	q9 = m.G1
	if q9|fa == 0 {
		goto ca
	}
	fb = fa
	a3 = ac
	a4 = cN
cb:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(e == 23) != 0 {
		goto cc
	}
	bC = aa
cd:
	re = m.G1
	if re == 0 {
		goto ce
	}
	bD = fb
cf:
	rg = m.G1
	if bD != 0 {
		goto cg
	}
	iI = 1
ch:
	if iI != 0 {
		goto ci
	}
	iS = bD
cj:
	r2 = m.G1
	if r2 == 0 {
		goto ck
	}
	cZ = iS
cl:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(e == 25) != 0 {
		goto cm
	}
cn:
	r6 = m.G1
	if r6 == 0 {
		goto co
	}
	iT = cZ
	a5 = bC
	iU = a3
	a6 = a4
cp:
	r7 = m.G1
	if r7 == 0 {
		goto cq
	}
	fh = iT
	al = iU
cr:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(e == 26) != 0 {
		goto cs
	}
	a7 = T
ct:
	sc = m.G1
	if sc == 0 {
		goto cu
	}
	c0 = fh
cv:
	sf = m.G1
	if sf == 0 {
		goto cw
	}
	fj = c0
cx:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(e == 27) != 0 {
		goto cy
	}
cz:
	fk = fj
v:
	si = m.G1
	if si == 0 {
		goto cA
	}
	i6 = fk
	c1 = a5
	c2 = al
	c3 = a6
	U = a7
cB:
	sj = m.G1
	if sj != 0 {
		goto cC
	}
	c4 = base.B2i32(c1 != 2)
cD:
	sk = m.G1
	if sk == 0 {
		goto cE
	}
	fm = c4
	am = c1
cF:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(e == 28) != 0 {
		goto cG
	}
	c5 = fm
cH:
	sp = m.G1
	if sp == 0 {
		goto cI
	}
	bJ = c2
	c6 = c3
cJ:
	ss = m.G1
	if ss == 0 {
		goto cK
	}
	fp = c6
cL:
	st = m.G1
	if base.B2i32(st == 0)|base.B2i32(e == 29) != 0 {
		goto cM
	}
cN:
	fq = fp
w:
	sv = m.G1
	if sv == 0 {
		goto cO
	}
	ji = c5
	Y = am
	bK = bJ
	ad = fq
cP:
	sw = m.G1
	sx = m.G1
	if sx != 0 {
		goto cQ
	}
	bL = base.B2i32(x == 0)
cR:
	if bL != 0 {
		goto cS
	}
	jj = 1
cT:
	if jj != 0 {
		goto cU
	}
	jm = bL
cV:
	sF = m.G1
	if sF == 0 {
		goto cW
	}
	ft = jm
	fu = I
	an = bK
cX:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(e == 32) != 0 {
		goto cY
	}
	c9 = ft
cZ:
	sK = m.G1
	if sK == 0 {
		goto c0
	}
	da = fu
	aL = E
c1:
	sN = m.G1
	if sN == 0 {
		goto c2
	}
	fw = da
c3:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(e == 33) != 0 {
		goto c4
	}
c5:
	fx = fw
x:
	sQ = m.G1
	if sQ == 0 {
		goto c6
	}
	db = c9
	dc = fx
c7:
	sR = m.G1
	if sR == 0 {
		goto c8
	}
	dd = db
c9:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(e == 34) != 0 {
		goto da
	}
	jJ = D
db:
	tu = m.G1
	if tu == 0 {
		goto dc
	}
	jK = dc
dd:
	jL = dd
	df = jK
	ao = jJ
de:
	tw = m.G1
	if tw == 0 {
		goto df
	}
	fF = jL
	aA = df
dg:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(e == 35) != 0 {
		goto dh
	}
	bN = an
di:
	tB = m.G1
	if tB == 0 {
		goto dj
	}
	dg = fF
	fH = y
dk:
	tE = m.G1
	if tE == 0 {
		goto dl
	}
	fJ = dg
dm:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(e == 36) != 0 {
		goto dn
	}
do:
	fK = fJ
y:
	tH = m.G1
	if tH == 0 {
		goto dp
	}
	fM = fK
	dh = aA
	di = fH
	dj = bN
	dk = ao
	dl = aL
dq:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(e == 37) != 0 {
		goto dr
	}
	j5 = fM
ds:
	ut = m.G1
	if ut == 0 {
		goto dt
	}
	dw = j5
du:
	uv = m.G1
	if base.B2i32(uv == 0)|base.B2i32(e == 38) != 0 {
		goto dv
	}
dw:
	ux = m.G1
	if ux == 0 {
		goto dx
	}
	dx = dw
	dy = dh
	dz = di
	dA = Y
	dB = dj
	dC = ad
	dD = dk
	dE = dl
	dF = U
z:
	uy = m.G1
	if uy == 0 {
		goto dy
	}
	j6 = dx
	j7 = dy
	fS = dz
	j8 = c
	j9 = dA
	ka = dB
	kb = B
	kc = F
	kd = dC
	ke = x
	kf = A
	kg = dD
	kh = dE
	ki = dF
	kj = C
dz:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(e == 39) != 0 {
		goto dA
	}
dB:
	u4 = m.G1
	if u4 == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 68
	ku = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = *(*int32)(unsafe.Add(a, uint32(P)))
	kw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(P)+16))
	kz = *(*int32)(unsafe.Add(a, uint32(P)+20))
	kA = *(*int32)(unsafe.Add(a, uint32(P)+24))
	kB = *(*int32)(unsafe.Add(a, uint32(P)+28))
	kC = *(*int32)(unsafe.Add(a, uint32(P)+32))
	kD = *(*int32)(unsafe.Add(a, uint32(P)+36))
	kE = *(*int32)(unsafe.Add(a, uint32(P)+40))
	kF = *(*int32)(unsafe.Add(a, uint32(P)+44))
	kG = *(*int32)(unsafe.Add(a, uint32(P)+48))
	kH = *(*int32)(unsafe.Add(a, uint32(P)+52))
	kI = *(*int32)(unsafe.Add(a, uint32(P)+56))
	kJ = *(*int32)(unsafe.Add(a, uint32(P)+60))
	kK = *(*int32)(unsafe.Add(a, uint32(P)+64))
	kL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	z = kv
	aO = kL
	fW = kw
	fX = kx
	aj = ky
	aP = kz
	fY = kA
	aQ = kC
	bT = kB
	a8 = kD
	J = kE
	S = kF
	aR = kG
	K = kH
	L = kI
	N = kK
	O = kJ
	goto P
a:
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = w
	u7 = m.G2
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u9 + 4
	va = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = u
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd + 68
	m.StepsLeft = b
	return 0
Q:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	e = kS
	goto R
S:
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = z + 8
	dH = base.B2i32(fZ&8192 == 0)
	aB = fZ
	goto T
U:
	if dH == 0 {
		goto dD
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	kV = base.B2i32(f0 <= 0)
	if f0 <= 0 {
		dK = kV
		dL = aP
		dM = aB
		dN = aQ
		dO = bT
		dP = a8
		dQ = aR
		goto o
	}
	kW = *(*int32)(unsafe.Add(a, uint32(z+16)))
	f1 = bT
	f2 = kW
dE:
	kX = *(*int32)(unsafe.Add(a, uint32(f2)))
	bU = kX
	bV = f1
	goto V
dD:
	dI = aB & 4161536
	if dI != 0 {
		f1 = dI
		f2 = ab
		goto dE
	}
	dK = ab
	dL = aP
	dM = aB
	dN = aQ
	dO = dI
	dP = a8
	dQ = aR
	goto o
W:
	m.StepsLeft = b - 1
	kZ = Fn2847(m, bU, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		f = z
		g = ab
		h = bU
		i = aj
		j = aP
		k = aB
		l = aQ
		n = bV
		o = a8
		p = J
		q = S
		r = aR
		s = K
		t = L
		u = N
		v = O
		w = 0
		goto a
	}
	bW = kZ
	goto X
Y:
	if bW == 2 {
		f4 = 1
		f5 = 4
		aC = z + 16
		goto Z
	}
	G = 0
	aq = aP
	bb = aB
	ar = aQ
	bc = bV
	H = bW
	af = aR
	goto c
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if aS&8192 == 0 {
		goto dF
	}
	f9 = base.B2i32(uint32(ae) < uint32(int32(uint32(aS)>>15)&127))
	if uint32(ae) < uint32(int32(uint32(aS)>>15)&127) {
		ga = f9
		gb = ab
		goto A
	}
	G = ae
	aq = ab
	bb = ap
	ar = aS
	bc = aC
	H = 2
	af = f9
	goto c
A:
	k5 = *(*int32)(unsafe.Add(a, uint32(gb+ap)))
	bY = k5
	a9 = aS
	ba = ga
	goto ac
dG:
	k4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	ga = bX
	gb = k4
	goto A
dF:
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	k3 = base.B2i32(ae < f8)
	if ae < f8 {
		goto dG
	}
	G = ae
	aq = k3
	bb = ap
	ar = aS
	bc = aC
	H = 2
	af = bX
	goto c
ad:
	m.StepsLeft = b - 1
	k7 = Fn2847(m, bY, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	gc = 1
	k8 = m.G1
	if k8 == gc {
		f = z
		g = ab
		h = ae
		i = aj
		j = bY
		k = ap
		l = a9
		n = aC
		o = dJ
		p = J
		q = S
		r = ba
		s = K
		t = L
		u = N
		v = O
		w = gc
		goto a
	}
	aT = k7
	goto ae
af:
	gd = base.B2i32(aT != 2)
	if aT != 2 {
		G = ae
		aq = gd
		bb = ap
		ar = a9
		bc = aC
		H = aT
		af = ba
		goto c
	}
	ae = ae + 1
	f6 = gd
	ap = ap + 4
	f7 = a9
	dJ = aT
	bX = ba
	goto aa
ag:
	ge = 0
	gf = ge
	gg = ge
	goto ah
ai:
	gh = *(*int32)(unsafe.Add(a, uint32(z)))
	if gh&8192 != 0 {
		goto dH
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ab)))
	dR = lc
dI:
	gi = base.B2i32(dR != G)
	if gi == 0 {
		goto dJ
	}
	bZ = dR
	dS = gi
	goto aj
dH:
	dR = int32(uint32(gh)>>15) & 127
	goto dI
dJ:
	m.StepsLeft = b
	return z
ak:
	m.StepsLeft = b - 1
	le = Fn169(m, 0, bZ)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		f = z
		g = ab
		h = G
		i = aj
		j = aq
		k = bZ
		l = ar
		n = dS
		o = H
		p = J
		q = S
		r = af
		s = K
		t = L
		u = N
		v = O
		w = 2
		goto a
	}
	d = le
	goto al
am:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if lh&32 != 0 {
		goto dK
	}
	li = *(*int32)(unsafe.Add(a, uint32(z+16)))
	gj = li
dL:
	as = gj
	bd = base.B2i32(uint32(G) < 33)
	goto an
dK:
	gj = ab
	goto dL
ao:
	gk = lj
	goto ap
aq:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(e == 3) != 0 {
		goto dM
	}
dN:
	l3 = m.G1
	if l3 == 0 {
		goto dO
	}
	goto ar
dM:
	dT = 0
	ll = m.G1
	if ll == 2 {
		goto dP
	}
	at = d
	gm = dT
dQ:
	ls = m.G1
	if ls == 2 {
		goto dR
	}
	gn = dT
dS:
	lz = m.G1
	if lz == 0 {
		goto dT
	}
	gq = dT
	dU = gm
dU:
	lC = m.G1
	if lC == 0 {
		goto dV
	}
dW:
	lI = m.G1
	gu = 0
	if base.B2i32(lI == gu)|base.B2i32(gn == gu) != 0 {
		goto dX
	}
dY:
	lK = m.G1
	if lK == 0 {
		goto b
	}
dZ:
	lL = m.G1
	if lL == 0 {
		goto d0
	}
b:
	l2 = m.G1
	if l2 == 1 {
		f = z
		g = as
		h = G
		i = aj
		j = aq
		k = d
		l = ar
		n = bd
		o = H
		p = J
		q = S
		r = af
		s = K
		t = L
		u = N
		v = O
		w = 3
		goto a
	}
	goto dN
dP:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 8
	lp = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(gl)))
	lr = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	at = lq
	gm = lr
	goto dQ
d1:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = 0
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = at
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = dU
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 8
	goto b
dR:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	gn = ly
	goto dS
dT:
	lA = *(*int32)(unsafe.Add(a, _consts[0]))
	gp = *(*int32)(unsafe.Add(a, uint32(lA+552)))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(gp+13))))
	gq = base.B2i32(lB&8 == 0)
	dU = gp
	goto dU
dV:
	if gq != 0 {
		goto dZ
	}
	lD = *(*int32)(unsafe.Add(a, uint32(at&-65536)))
	gr = at & 65535
	lE = base.I32_div_u_s(gr, int32(640))
	gs = lD + lE<<2
	lF = *(*int32)(unsafe.Add(a, uint32(gs+456)))
	lG = base.I32_div_u_s(gr, int32(20))
	gt = int32(1) << (uint(lG) % 32)
	if lF&gt == 0 {
		goto b
	}
	lH = *(*int32)(unsafe.Add(a, uint32(gs+1280)))
	if lH&gt != 0 {
		goto b
	}
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn1503(m, dU, at)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		goto d1
	}
	goto dY
d0:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if lM&32 == 0 {
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(at&-65536)))
	gw = at & 65535
	lN = base.I32_div_u_s(gw, int32(640))
	gx = gv + lN<<2 + 1692
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	lO = base.I32_div_u_s(gw, int32(20))
	gz = int32(1) << (uint(lO) % 32)
	if gy&gz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = int32(int64(gz) | int64(gy))
	gA = gv + 12
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	lQ = lP | 2
	*(*uint8)(unsafe.Add(a, uint32(gA))) = uint8(lQ)
	goto b
dO:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if l4&32 != 0 {
		goto d2
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	be = l5
d3:
	if 1073741824 <= uint32(G) {
		j6 = z
		j7 = as
		fS = G
		j8 = aj
		j9 = be
		ka = ar
		kb = bd
		kc = H
		kd = J
		ke = S
		kf = af
		kg = K
		kh = L
		ki = N
		kj = O
		goto dz
	}
	bf = G << 2
	gC = base.B2i32(bf == 0)
	if bf == 0 {
		b3 = as
		b4 = be
		au = bf
		b5 = gC
		V = af
		goto m
	}
	base.MemoryCopy(m, be, as, bf)
	b3 = as
	b4 = be
	au = bf
	b5 = gC
	V = af
	goto m
d2:
	be = d + 8
	goto d3
as:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if l7&32 != 0 {
		goto d4
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dV = l8
d5:
	l9 = base.B2i32(G == 0)
	if G == 0 {
		b3 = as
		b4 = aq
		au = dV
		b5 = l9
		V = af
		goto m
	}
	gD = dV
	gE = G
	goto at
d4:
	dV = d + 8
	goto d5
av:
	dW = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dW
	aU = dW
	b1 = base.B2i32(dW == 0)
	goto aw
ax:
	if b1 != 0 {
		b2 = b1
		goto p
	}
	dX = aU & 3
	if dX != 0 {
		b2 = dX
		goto p
	}
	dY = dX
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1499(m, d, aU)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		f = z
		g = bg
		h = G
		i = aj
		j = aU
		k = d
		l = bh
		n = b0
		o = H
		p = J
		q = S
		r = dY
		s = K
		t = L
		u = N
		v = O
		w = 4
		goto a
	}
	goto aA
aB:
	gH = 4
	gI = bh + gH
	gJ = bg + gH
	dZ = b0 - 1
	if dZ != 0 {
		bg = gJ
		gF = aU
		bh = gI
		b0 = dZ
		gG = b2
		goto au
	}
	gK = gJ
	gL = gI
	gM = dZ
	goto aC
aD:
	gN = *(*int32)(unsafe.Add(a, uint32(d)))
	gO = 0
	gP = base.B2i32(gN&8192 == gO)
	if gP == gO {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = G
	gR = gP
d7:
	mg = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = 0
	av = mg
	aW = gR
	goto aE
d6:
	gQ = gN & -4161537
	*(*int32)(unsafe.Add(a, uint32(d))) = gQ | G<<15
	gR = gQ
	goto d7
aF:
	gS = mh
	goto aG
aH:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(e == 5) != 0 {
		goto d8
	}
	d8 = aj
d9:
	mQ = m.G1
	if mQ == 0 {
		he = aV
		c = d8
		hf = aW
		goto aR
	}
	d9 = d8
	goto aI
d8:
	d0 = 0
	mj = m.G1
	if mj == 2 {
		goto ea
	}
	d1 = av
	d2 = d0
	d3 = 8199
	d4 = 72
	gT = d0
eb:
	mt = m.G1
	if mt == 2 {
		goto ec
	}
	gU = d0
ed:
	mA = m.G1
	if mA == 0 {
		goto ee
	}
	d6 = d1
	d7 = gT
ef:
	mC = m.G1
	gY = 0
	if base.B2i32(mC == gY)|base.B2i32(gU == gY) != 0 {
		goto eg
	}
	g0 = d6
eh:
	mF = m.G1
	if mF == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mP = m.G1
	if mP == 1 {
		f = z
		g = aV
		h = G
		i = aj
		j = av
		k = d
		l = au
		n = aW
		o = H
		p = J
		q = S
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 5
		goto a
	}
	d8 = g1
	goto d9
ea:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 20
	mn = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(bi)))
	mp = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	mq = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	d1 = mo
	d2 = mp
	d3 = mq
	d4 = mr
	gT = ms
	goto eb
ej:
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = b6
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 4
	mL = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = d6
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = d4
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = d7
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 20
	g1 = 0
	goto B
ec:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 4
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	gU = mz
	goto ed
ee:
	d5 = *(*int32)(unsafe.Add(a, uint32(d1+28)))
	if d5 != 0 {
		goto ek
	}
	gW = d5
	gX = 0
el:
	d6 = gW
	d7 = gX
	goto ef
ek:
	gV = d5 + 12
	mB = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = gV
	gX = mB
	goto el
eg:
	b6 = 0
	gZ = 1
	m.StepsLeft = b - 1
	mD = Fn1438(m, d7, d2, d3, b6, b6, b6, gZ, d4)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == gZ {
		goto ej
	}
	g0 = mD
	goto eh
ei:
	g1 = g0
	goto B
aJ:
	ea = 0
	mS = m.G1
	if mS == 2 {
		goto em
	}
	eb = av
	ec = ea
	ed = 7
	ee = 20
	g2 = ea
en:
	m2 = m.G1
	if m2 == 2 {
		goto eo
	}
	g3 = ea
ep:
	m9 = m.G1
	if m9 == 0 {
		goto eq
	}
	eg = eb
	eh = g2
er:
	nb = m.G1
	g7 = 0
	if base.B2i32(nb == g7)|base.B2i32(g3 == g7) != 0 {
		goto es
	}
	g9 = eg
et:
	ne = m.G1
	if ne == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	no = m.G1
	if no == 1 {
		f = z
		g = aV
		h = G
		i = d9
		j = av
		k = d
		l = au
		n = aW
		o = H
		p = J
		q = S
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 6
		goto a
	}
	aX = ha
	goto aK
em:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 20
	mW = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(bk)))
	mY = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	eb = mX
	ec = mY
	ed = mZ
	ee = m0
	g2 = m1
	goto en
ev:
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = b7
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 4
	nk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = eg
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = eh
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 20
	ha = 0
	goto C
eo:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	g3 = m8
	goto ep
eq:
	ef = *(*int32)(unsafe.Add(a, uint32(eb+28)))
	if ef != 0 {
		goto ew
	}
	g5 = ef
	g6 = 0
ex:
	eg = g5
	eh = g6
	goto er
ew:
	g4 = ef + 12
	na = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = g4
	g6 = na
	goto ex
es:
	b7 = 0
	g8 = 1
	m.StepsLeft = b - 1
	nc = Fn1438(m, eh, ec, ed, b7, b7, b7, g8, ee)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == g8 {
		goto ev
	}
	g9 = nc
	goto et
eu:
	ha = g9
	goto C
aL:
	hb = aX + 12
	*(*int32)(unsafe.Add(a, uint32(hb))) = 16
	ei = hb
	goto aM
aN:
	m.StepsLeft = b - 1
	nr = Fn1544(m, 16, 4)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		f = z
		g = ei
		h = G
		i = aX
		j = av
		k = d
		l = au
		n = aW
		o = H
		p = J
		q = S
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 7
		goto a
	}
	ej = nr
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = 0
	hc = aX + 16
	*(*int32)(unsafe.Add(a, uint32(hc))) = ej
	hd = hc
	goto aQ
aS:
	hg = *(*int32)(unsafe.Add(a, uint32(c)))
	hh = 0
	hi = base.B2i32(hg&8192 == hh)
	if hi == hh {
		goto ey
	}
	nv = *(*int32)(unsafe.Add(a, uint32(c+8)))
	hj = nv
ez:
	aD = hj
	ek = hi
	goto aT
ey:
	hj = int32(uint32(hg)>>15) & 127
	goto ez
aU:
	hk = 1
	m.StepsLeft = b - 1
	nx = Fn184(m, c, hk)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == hk {
		f = z
		g = aD
		h = G
		i = c
		j = av
		k = d
		l = au
		n = ek
		o = H
		p = J
		q = S
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 8
		goto a
	}
	aY = nx
	goto aV
aW:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if nA&32 != 0 {
		goto eA
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	el = nB
eB:
	*(*int32)(unsafe.Add(a, uint32(el+aD<<2))) = z
	em = el
	b8 = base.B2i32(z == 0)
	goto aX
eA:
	el = c + 8
	goto eB
aY:
	if b8 != 0 {
		ep = b8
		goto q
	}
	en = z & 3
	if en != 0 {
		ep = en
		goto q
	}
	eo = en
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1499(m, aY, z)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		f = z
		g = aD
		h = G
		i = c
		j = em
		k = d
		l = aY
		n = eo
		o = H
		p = J
		q = S
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 9
		goto a
	}
	goto a1
a2:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if eq&8192 != 0 {
		goto eC
	}
	hn = c + 8
	*(*int32)(unsafe.Add(a, uint32(hn))) = aD + 1
	ho = eq
	hp = hn
eD:
	bm = G + 1
	b9 = base.B2i32(G+1073741825 < 0)
	ca = ho
	cb = hp
	goto a3
eC:
	hl = eq & -4161537
	hm = hl | (aD<<15 + 32768)
	*(*int32)(unsafe.Add(a, uint32(c))) = hm
	ho = hm
	hp = hl
	goto eD
a4:
	hq = 1
	hr = bm << (uint(hq) % 32)
	aw = hr | hq
	hG = hr
	bo = ca
	goto a9
a5:
	er = 0
	nI = m.G1
	if nI == 2 {
		goto eE
	}
	bn = bm
	hs = er
	ht = er
eF:
	nQ = m.G1
	if nQ == 2 {
		goto eG
	}
	et = er
eH:
	nX = m.G1
	if nX == 0 {
		goto eI
	}
	cc = hs
	eu = ht
eJ:
	n0 = m.G1
	hu = 0
	if base.B2i32(n0 == hu)|base.B2i32(et == hu) != 0 {
		goto eK
	}
	ag = cc
eL:
	n3 = m.G1
	if n3 == 0 {
		goto eM
	}
eN:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(et == 1) != 0 {
		goto eO
	}
eP:
	n7 = m.G1
	if n7 == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	oi = m.G1
	if oi == 1 {
		f = z
		g = bm
		h = b9
		i = c
		j = ca
		k = d
		l = aY
		n = cb
		o = H
		p = J
		q = S
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 10
		goto a
	}
	hE = hD
	goto a6
eE:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 12
	nM = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = *(*int32)(unsafe.Add(a, uint32(es)))
	nO = *(*int32)(unsafe.Add(a, uint32(es)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(es)+4))
	bn = nN
	hs = nP
	ht = nO
	goto eF
E:
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = hC
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 4
	oe = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bn
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = hB
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = eu
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 12
	hD = 0
	goto D
eG:
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT - 4
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	et = nW
	goto eH
eI:
	nY = *(*int32)(unsafe.Add(a, _consts[2]))
	nZ = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = nZ
	eu = nY
	goto eJ
eK:
	m.StepsLeft = b - 1
	n1 = Fn1440(m, cc, eu, 10, 20)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		hB = cc
		hC = 0
		goto E
	}
	ag = n1
	goto eL
eM:
	n4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = n4&-253953 | 57344
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn4765(m, ag)
	a = m.M
	b = m.StepsLeft
	hv = 1
	n6 = m.G1
	if n6 == hv {
		hB = ag
		hC = hv
		goto E
	}
	goto eP
eQ:
	hw = bn >> 31
	hx = hw ^ bn - hw
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ev&16384 != 0 {
		goto eR
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = hx
	hz = ev
	hA = 1
eS:
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = hA
	if bn < 0 {
		goto eT
	}
eU:
	hD = ag
	goto D
eR:
	hy = ev&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(ag))) = hy
	hz = hy
	hA = hx
	goto eS
eT:
	*(*int32)(unsafe.Add(a, uint32(ag))) = hz & -8193
	goto eU
a7:
	ok = *(*int32)(unsafe.Add(a, uint32(c)))
	hF = ok
	goto a8
ba:
	if bo&8192 != 0 {
		goto eV
	}
	om = *(*int32)(unsafe.Add(a, uint32(c+8)))
	hH = om
eW:
	aE = hH
	goto bb
eV:
	hH = int32(uint32(bo)>>15) & 127
	goto eW
bc:
	hI = 1
	m.StepsLeft = b - 1
	oo = Fn184(m, c, hI)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == hI {
		f = z
		g = aw
		h = aE
		i = c
		j = bo
		k = d
		l = aY
		n = cb
		o = H
		p = J
		q = S
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 11
		goto a
	}
	aF = oo
	goto bd
be:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if or&32 != 0 {
		goto eX
	}
	os = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ex = os
eY:
	*(*int32)(unsafe.Add(a, uint32(ex+aE<<2))) = aw
	aZ = ex
	cd = base.B2i32(aw == 0)
	goto bf
eX:
	ex = c + 8
	goto eY
bg:
	if cd != 0 {
		eA = cd
		goto r
	}
	ey = aw & 3
	if ey != 0 {
		eA = ey
		goto r
	}
	ez = ey
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn1499(m, aF, aw)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		f = z
		g = aw
		h = aE
		i = c
		j = aZ
		k = d
		l = aF
		n = ez
		o = H
		p = J
		q = S
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 12
		goto a
	}
	goto bj
bk:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	hK = 0
	hL = base.B2i32(hJ&8192 == hK)
	if hL == hK {
		goto eZ
	}
	hN = c + 8
	*(*int32)(unsafe.Add(a, uint32(hN))) = aE + 1
	hO = hN
e0:
	hP = 0
	bp = hO
	bq = base.B2i32(hP <= aO)
	br = hL
	ce = hP
	goto bl
eZ:
	hM = hJ & -4161537
	*(*int32)(unsafe.Add(a, uint32(c))) = hM | (aE<<15 + 32768)
	hO = hM
	goto e0
bm:
	hQ = ox
	goto bn
bo:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(e == 13) != 0 {
		goto e1
	}
	ax = bq
e2:
	o9 = m.G1
	if o9 == 0 {
		goto e3
	}
	a0 = ce
e4:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(e == 14) != 0 {
		goto e5
	}
	eE = z
e6:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(e == 15) != 0 {
		goto e7
	}
	h1 = eE
e8:
	h2 = h1
	h3 = ax
	x = a0
	goto bp
e1:
	eB = 0
	oz = m.G1
	if oz == 2 {
		goto e9
	}
	hS = eB
	hT = eB
fa:
	oG = m.G1
	if oG == 2 {
		goto fb
	}
	eC = eB
fc:
	oN = m.G1
	if oN == 0 {
		goto fd
	}
	cf = hS
	cg = hT
fe:
	oQ = m.G1
	hU = 0
	if base.B2i32(oQ == hU)|base.B2i32(eC == hU) != 0 {
		goto ff
	}
	aG = cf
fg:
	oT = m.G1
	if oT == 0 {
		goto fh
	}
	eD = cg
fi:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(eC == 1) != 0 {
		goto fj
	}
fk:
	oX = m.G1
	if oX == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	o8 = m.G1
	if o8 == 1 {
		f = z
		g = bp
		h = bq
		i = c
		j = aZ
		k = d
		l = aF
		n = br
		o = H
		p = J
		q = ce
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 13
		goto a
	}
	ax = h0
	goto e2
e9:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 8
	oD = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(oD)))
	oE = *(*int32)(unsafe.Add(a, uint32(hR)))
	oF = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	hS = oE
	hT = oF
	goto fa
G:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = hY
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = hW
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = hX
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 8
	h0 = 0
	goto F
fb:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 4
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	eC = oM
	goto fc
fd:
	oO = *(*int32)(unsafe.Add(a, _consts[3]))
	oP = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = oP
	cg = oO
	goto fe
ff:
	m.StepsLeft = b - 1
	oR = Fn1440(m, cf, cg, 8, 48)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		hW = cf
		hX = cg
		hY = 0
		goto G
	}
	aG = oR
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(aG+8))) = 2
	eD = aG + 12
	goto fi
fj:
	m.StepsLeft = b - 1
	oV = Fn3934(m, eD, 17111232, 0)
	a = m.M
	b = m.StepsLeft
	hV = 1
	oW = m.G1
	if oW == hV {
		hW = aG
		hX = eD
		hY = hV
		goto G
	}
	goto fk
fl:
	oY = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = oY | 32768
	h0 = aG
	goto F
e3:
	if ax == 0 {
		goto H
	}
	if ax&3 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = 0
H:
	a0 = ax
	goto e4
e5:
	m.StepsLeft = b - 1
	pb = Fn1661(m, a0, z, 6)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		f = z
		g = bp
		h = ax
		i = c
		j = aZ
		k = d
		l = aF
		n = br
		o = H
		p = J
		q = a0
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 14
		goto a
	}
	eE = pb
	goto e6
e7:
	m.StepsLeft = b - 1
	pe = Fn1661(m, a0, H, 6)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		f = eE
		g = bp
		h = ax
		i = c
		j = aZ
		k = d
		l = aF
		n = br
		o = H
		p = J
		q = a0
		r = V
		s = K
		t = L
		u = N
		v = O
		w = 15
		goto a
	}
	h1 = pe
	goto e8
bq:
	h4 = 8
	B = d + h4
	h5 = 0
	A = c + h4
	goto br
bs:
	h6 = a1 + 8
	C = a1 + 16
	goto bt
bu:
	h7 = a2 << 1
	h8 = h7
	h9 = a2
	ia = a2 << 2
	ib = h7 + 3
	goto bv
bx:
	ig = *(*int32)(unsafe.Add(a, uint32(ah)))
	eO = ig & 8192
	ac = ig
	goto by
bz:
	if eO == 0 {
		goto fm
	}
	pn = base.B2i32(y < int32(uint32(ac)>>15)&127)
	if y < int32(uint32(ac)>>15)&127 {
		e9 = pn
		cM = E
		F = ah
		cN = ay
		goto u
	}
fn:
	ii = *(*int32)(unsafe.Add(a, uint32(c)))
	if ii&8192 != 0 {
		goto fo
	}
	po = *(*int32)(unsafe.Add(a, uint32(A)))
	eP = po
fp:
	cr = base.B2i32(eP == 0)
	bs = eP
	goto bA
fm:
	ih = *(*int32)(unsafe.Add(a, uint32(E)))
	pl = base.B2i32(ih <= y)
	if ih <= y {
		goto fn
	}
	pm = *(*int32)(unsafe.Add(a, uint32(C)))
	e9 = pl
	cM = pm
	F = ah
	cN = ay
	goto u
fo:
	eP = int32(uint32(ii)>>15) & 127
	goto fp
bB:
	if cr != 0 {
		is = cr
		eZ = bs
		cz = ah
		cA = ay
		goto bU
	}
	bt = base.B2i32(x == 0)
	goto bC
bD:
	ij = pq
	goto bE
bF:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(e == 16) != 0 {
		goto fq
	}
	ir = bt
fr:
	eV = ir
	goto bG
fq:
	eQ = 0
	ps = m.G1
	if ps == 2 {
		goto fs
	}
	eR = x
	eS = ah
	ik = eQ
	il = eQ
ft:
	pB = m.G1
	if pB == 2 {
		goto fu
	}
	im = eQ
fv:
	pI = m.G1
	if pI == 0 {
		goto fw
	}
	ct = eS
	cu = ik
	eT = il
fx:
	pK = m.G1
	in = 0
	if base.B2i32(pK == in)|base.B2i32(im == in) != 0 {
		goto fy
	}
	io = ct
fz:
	pN = m.G1
	if pN == 0 {
		goto fA
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pY = m.G1
	if pY == 1 {
		f = bt
		g = bs
		h = y
		i = c
		j = aa
		k = d
		l = ac
		n = B
		o = ah
		p = ay
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 16
		goto a
	}
	ir = iq
	goto fr
fs:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 16
	pw = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(cs)))
	py = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	eR = px
	eS = py
	ik = pz
	il = pA
	goto ft
fB:
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = 0
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + 4
	pU = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = eR
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = eT
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 16
	iq = 0
	goto I
fu:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 4
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	im = pH
	goto fv
fw:
	pJ = m.G0
	bu = pJ - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = eS
	ct = bu + 12
	cu = bu
	eT = bu + 8
	goto fx
fy:
	m.StepsLeft = b - 1
	pL = Fn1653(m, eR, ct, eT)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		goto fB
	}
	io = pL
	goto fz
fA:
	pO = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	m.G0 = cu + 16
	if io != 0 {
		goto fC
	}
	eU = 10
fD:
	if eU == 10 {
		goto fE
	}
	ip = eU
fF:
	iq = ip
	goto I
fC:
	eU = pO
	goto fD
fE:
	ip = 2
	goto fF
bH:
	m.StepsLeft = b - 1
	p0 = Fn186(m, c)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		f = eV
		g = bs
		h = y
		i = c
		j = aa
		k = d
		l = ac
		n = B
		o = ah
		p = ay
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 17
		goto a
	}
	ak = p0
	goto bI
bJ:
	az = eV
	goto bK
bL:
	if az != 0 {
		cx = ah
		eX = ay
		goto bP
	}
	cw = ak >> 1
	goto bM
bN:
	m.StepsLeft = b - 1
	p5 = Fn186(m, c)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == 1 {
		f = az
		g = ak
		h = y
		i = c
		j = aa
		k = d
		l = ac
		n = B
		o = ah
		p = cw
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 18
		goto a
	}
	eW = p5
	goto bO
bQ:
	m.StepsLeft = b - 1
	p9 = Fn2657(m, ak)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		f = az
		g = ak
		h = y
		i = c
		j = aa
		k = d
		l = ac
		n = B
		o = cx
		p = eX
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 19
		goto a
	}
	cy = p9
	goto bR
bS:
	m.StepsLeft = b - 1
	qc = Fn186(m, c)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		f = az
		g = ak
		h = y
		i = c
		j = aa
		k = d
		l = ac
		n = B
		o = cx
		p = cy
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 20
		goto a
	}
	eY = qc
	goto bT
bV:
	bv = is
	goto bW
bX:
	it = qf
	goto bY
bZ:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(e == 21) != 0 {
		goto fG
	}
	iC = bv
fH:
	iD = iC
	goto b0
fG:
	e0 = 0
	qi = m.G1
	if qi == 2 {
		goto fI
	}
	W = x
	cB = e0
	iu = e0
fJ:
	qq = m.G1
	if qq == 2 {
		goto fK
	}
	bw = e0
fL:
	qx = m.G1
	if qx != 0 {
		goto fM
	}
	bx = base.B2i32(W == 0)
fN:
	qy = m.G1
	if qy == 0 {
		goto fO
	}
	cD = cB
	aH = bx
fP:
	qz = m.G1
	if qz == 0 {
		goto fQ
	}
	e2 = cD
fR:
	qA = m.G1
	iw = 0
	if base.B2i32(qA == iw)|base.B2i32(bw == iw) != 0 {
		goto fS
	}
fT:
	qC = m.G1
	if qC == 0 {
		goto fU
	}
	ix = aH
fV:
	e3 = e2
	aI = ix
J:
	qE = m.G1
	qF = m.G1
	if qF != 0 {
		goto fW
	}
	cE = base.B2i32(uint32(aI) < 33554432)
fX:
	if cE != 0 {
		goto fY
	}
	iy = 1
fZ:
	if iy != 0 {
		goto f0
	}
f1:
	qJ = m.G1
	if qJ == 0 {
		goto f2
	}
	cF = cE
	cG = aI
f3:
	qL = m.G1
	if cF != 0 {
		goto f4
	}
	iB = 1
f5:
	if iB != 0 {
		goto f6
	}
f7:
	qO = m.G1
	if qO == 0 {
		goto f8
	}
	bz = cF
	bA = cG
d:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(bw == 3) != 0 {
		goto f9
	}
ga:
	qR = m.G1
	if qR == 0 {
		goto gb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q1 = m.G1
	if q1 == 1 {
		f = bv
		g = eZ
		h = y
		i = c
		j = aa
		k = d
		l = ac
		n = B
		o = cz
		p = cA
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 21
		goto a
	}
	iC = cK
	goto fH
fI:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 12
	qm = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(qm)))
	qn = *(*int32)(unsafe.Add(a, uint32(e1)))
	qo = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	W = qn
	cB = qp
	iu = qo
	goto fJ
f:
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = cJ
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + 4
	qX = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = W
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = cH
	qY = m.G2
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = q0 + 12
	cK = 0
	goto e
fK:
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt - 4
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	bw = qw
	goto fL
fM:
	bx = iu
	goto fN
fO:
	if bx != 0 {
		bz = cB
		bA = bx
		goto d
	}
	if W&3 != 0 {
		bz = cB
		bA = bx
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	cC = by & 31
	if cC == 27 {
		bz = cC
		bA = by
		goto d
	}
	if by&2048 != 0 {
		bz = cC
		bA = by
		goto d
	}
	cD = base.B2i32(cC != 5)
	aH = by
	goto fP
fQ:
	if cD != 0 {
		e3 = cD
		aI = aH
		goto J
	}
	iv = base.B2i32(aH&49152 == 0)
	if aH&49152 == 0 {
		e3 = iv
		aI = aH
		goto J
	}
	e2 = iv
	goto fR
fS:
	m.StepsLeft = b - 1
	Fn4019(m, W)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		cH = e2
		cI = aH
		cJ = 0
		goto f
	}
	goto fT
fU:
	qD = *(*int32)(unsafe.Add(a, uint32(W)))
	ix = qD
	goto fV
fW:
	cE = e3
	goto fX
fY:
	iy = qE
	goto fZ
f0:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(bw == 1) != 0 {
		goto gc
	}
gd:
	qI = m.G1
	if qI == 0 {
		goto ge
	}
	goto f1
gc:
	m.StepsLeft = b - 1
	Fn1626(m, W, 1016, 0)
	a = m.M
	b = m.StepsLeft
	iz = 1
	qH = m.G1
	if qH == iz {
		cH = cE
		cI = aI
		cJ = iz
		goto f
	}
	goto gd
ge:
	cK = W
	goto e
f2:
	if aI&32768 != 0 {
		iA = W + 12
		m.StepsLeft = b - 1
		Fn3941(m, iA)
		a = m.M
		b = m.StepsLeft
		qK = *(*int32)(unsafe.Add(a, uint32(W)))
		cF = base.B2i32(qK&-33521664 != 32768)
		cG = iA
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI & 16809983
	cK = W
	goto e
f4:
	iB = qL
	goto f5
f6:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(bw == 2) != 0 {
		goto gf
	}
gg:
	goto f7
gf:
	m.StepsLeft = b - 1
	Fn3969(m, cG)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		cH = cF
		cI = cG
		cJ = 2
		goto f
	}
	goto gg
f8:
	cK = W
	goto e
f9:
	m.StepsLeft = b - 1
	Fn1119(m, W)
	a = m.M
	b = m.StepsLeft
	qQ = m.G1
	if qQ == 1 {
		cH = bz
		cI = bA
		cJ = 3
		goto f
	}
	goto ga
gb:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	e5 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e5
	cL = base.B2i32(e5 == 0)
	bB = e5
	goto b2
b3:
	if cL != 0 {
		e8 = cL
		goto t
	}
	e6 = bB & 3
	if e6 != 0 {
		e8 = e6
		goto t
	}
	e7 = e6
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1499(m, d, bB)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		f = e7
		g = bB
		h = y
		i = c
		j = aa
		k = d
		l = ac
		n = B
		o = cz
		p = cA
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 22
		goto a
	}
	goto b6
b7:
	m.StepsLeft = b
	return d
b8:
	q8 = *(*int32)(unsafe.Add(a, uint32(cM+aa)))
	fa = base.B2i32(aO < 0)
	I = q8
	goto b9
ca:
	iE = *(*int32)(unsafe.Add(a, uint32(c)))
	if iE&8192 != 0 {
		goto gh
	}
	ra = *(*int32)(unsafe.Add(a, uint32(A)))
	cO = ra
gi:
	iF = base.I32_div_s(cO, int32(2))
	iG = base.B2i32(aO <= iF)
	if aO <= iF {
		iT = iG
		a5 = aa
		iU = cO
		a6 = cN
		goto cp
	}
	fb = iG
	a3 = cO
	a4 = y
	goto cb
gh:
	cO = int32(uint32(iE)>>15) & 127
	goto gi
cc:
	m.StepsLeft = b - 1
	rc = Fn2847(m, I, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	rd = m.G1
	if rd == 1 {
		f = fb
		g = I
		h = y
		i = c
		j = aa
		k = d
		l = a3
		n = B
		o = F
		p = a4
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 23
		goto a
	}
	bC = rc
	goto cd
ce:
	iH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	rf = base.B2i32(iH == 0)
	if iH == 0 {
		i6 = rf
		c1 = bC
		c2 = a3
		c3 = a4
		U = T
		goto cB
	}
	bD = base.B2i32(x&-3 == 0)
	goto cf
cg:
	iI = rg
	goto ch
ci:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(e == 24) != 0 {
		goto gj
	}
	iR = bD
gk:
	iS = iR
	goto cj
gj:
	fc = 0
	ri = m.G1
	if ri == 2 {
		goto gl
	}
	X = x
	cP = fc
	iJ = fc
gm:
	rq = m.G1
	if rq == 2 {
		goto gn
	}
	bE = fc
gp:
	rx = m.G1
	if rx != 0 {
		goto gq
	}
	bF = base.B2i32(X == 0)
gr:
	ry = m.G1
	if ry == 0 {
		goto gs
	}
	cR = cP
	aJ = bF
gt:
	rz = m.G1
	if rz == 0 {
		goto gu
	}
	fe = cR
gv:
	rA = m.G1
	iL = 0
	if base.B2i32(rA == iL)|base.B2i32(bE == iL) != 0 {
		goto gw
	}
gx:
	rC = m.G1
	if rC == 0 {
		goto gy
	}
	iM = aJ
gz:
	ff = fe
	aK = iM
K:
	rE = m.G1
	rF = m.G1
	if rF != 0 {
		goto gA
	}
	cS = base.B2i32(uint32(aK) < 33554432)
gB:
	if cS != 0 {
		goto gC
	}
	iN = 1
gD:
	if iN != 0 {
		goto gE
	}
gF:
	rJ = m.G1
	if rJ == 0 {
		goto gG
	}
	cT = cS
	cU = aK
gH:
	rL = m.G1
	if cT != 0 {
		goto gI
	}
	iQ = 1
gJ:
	if iQ != 0 {
		goto gK
	}
gL:
	rO = m.G1
	if rO == 0 {
		goto gM
	}
	bH = cT
	bI = cU
g:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(bE == 3) != 0 {
		goto gN
	}
gO:
	rR = m.G1
	if rR == 0 {
		goto gP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r1 = m.G1
	if r1 == 1 {
		f = bD
		g = I
		h = y
		i = c
		j = bC
		k = d
		l = a3
		n = B
		o = F
		p = a4
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 24
		goto a
	}
	iR = cY
	goto gk
gl:
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl - 12
	rm = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(rm)))
	rn = *(*int32)(unsafe.Add(a, uint32(fd)))
	ro = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	X = rn
	cP = rp
	iJ = ro
	goto gm
i:
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = cX
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 4
	rX = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = X
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(fg)+8)) = cV
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 12
	cY = 0
	goto h
gn:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 4
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	bE = rw
	goto gp
gq:
	bF = iJ
	goto gr
gs:
	if bF != 0 {
		bH = cP
		bI = bF
		goto g
	}
	if X&3 != 0 {
		bH = cP
		bI = bF
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	cQ = bG & 31
	if cQ == 27 {
		bH = cQ
		bI = bG
		goto g
	}
	if bG&2048 != 0 {
		bH = cQ
		bI = bG
		goto g
	}
	cR = base.B2i32(cQ != 5)
	aJ = bG
	goto gt
gu:
	if cR != 0 {
		ff = cR
		aK = aJ
		goto K
	}
	iK = base.B2i32(aJ&49152 == 0)
	if aJ&49152 == 0 {
		ff = iK
		aK = aJ
		goto K
	}
	fe = iK
	goto gv
gw:
	m.StepsLeft = b - 1
	Fn4019(m, X)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		cV = fe
		cW = aJ
		cX = 0
		goto i
	}
	goto gx
gy:
	rD = *(*int32)(unsafe.Add(a, uint32(X)))
	iM = rD
	goto gz
gA:
	cS = ff
	goto gB
gC:
	iN = rE
	goto gD
gE:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(bE == 1) != 0 {
		goto gQ
	}
gR:
	rI = m.G1
	if rI == 0 {
		goto gS
	}
	goto gF
gQ:
	m.StepsLeft = b - 1
	Fn1626(m, X, 1016, 0)
	a = m.M
	b = m.StepsLeft
	iO = 1
	rH = m.G1
	if rH == iO {
		cV = cS
		cW = aK
		cX = iO
		goto i
	}
	goto gR
gS:
	cY = X
	goto h
gG:
	if aK&32768 != 0 {
		iP = X + 12
		m.StepsLeft = b - 1
		Fn3941(m, iP)
		a = m.M
		b = m.StepsLeft
		rK = *(*int32)(unsafe.Add(a, uint32(X)))
		cT = base.B2i32(rK&-33521664 != 32768)
		cU = iP
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aK & 16809983
	cY = X
	goto h
gI:
	iQ = rL
	goto gJ
gK:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(bE == 2) != 0 {
		goto gT
	}
gU:
	goto gL
gT:
	m.StepsLeft = b - 1
	Fn3969(m, cU)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		cV = cT
		cW = cU
		cX = 2
		goto i
	}
	goto gU
gM:
	cY = X
	goto h
gN:
	m.StepsLeft = b - 1
	Fn1119(m, X)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		cV = bH
		cW = bI
		cX = 3
		goto i
	}
	goto gO
gP:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	r3 = *(*int32)(unsafe.Add(a, _consts[5]))
	cZ = r3
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn1016(m, cZ, 16858731, 0)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		f = cZ
		g = I
		h = y
		i = c
		j = bC
		k = d
		l = a3
		n = B
		o = F
		p = a4
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 25
		goto a
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	iV = *(*int32)(unsafe.Add(a, uint32(d)))
	iW = 0
	iX = base.B2i32(iV&8192 == iW)
	if iX == iW {
		goto gV
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(B)))
	iZ = iX
	i0 = r8
gW:
	fh = iZ
	al = i0
	goto cr
gV:
	iY = int32(uint32(iV) >> 15)
	iZ = iY
	i0 = iY & 127
	goto gW
cs:
	i1 = 1
	m.StepsLeft = b - 1
	sa = Fn184(m, d, i1)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == i1 {
		f = fh
		g = I
		h = y
		i = c
		j = a5
		k = d
		l = al
		n = B
		o = F
		p = a6
		q = x
		r = A
		s = D
		t = E
		u = T
		v = C
		w = 26
		goto a
	}
	a7 = sa
	goto ct
cu:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if sd&32 != 0 {
		goto gX
	}
	se = *(*int32)(unsafe.Add(a, uint32(d+16)))
	i2 = se
gY:
	*(*int32)(unsafe.Add(a, uint32(i2+al<<2))) = I
	c0 = base.B2i32(I == 0)
	goto cv
gX:
	i2 = B
	goto gY
cw:
	if c0 != 0 {
		fk = c0
		goto v
	}
	fi = I & 3
	if fi != 0 {
		fk = fi
		goto v
	}
	fj = fi
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn1499(m, a7, I)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		f = fj
		g = I
		h = y
		i = c
		j = a5
		k = d
		l = al
		n = B
		o = F
		p = a6
		q = x
		r = A
		s = D
		t = E
		u = a7
		v = C
		w = 27
		goto a
	}
	goto cz
cA:
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	if fl&8192 == 0 {
		i5 = al + 1
		*(*int32)(unsafe.Add(a, uint32(B))) = i5
		dx = i5
		dy = fl
		dz = y
		dA = a5
		dB = al
		dC = a6
		dD = D
		dE = E
		dF = a7
		goto z
	}
	i3 = fl & -4161537
	i4 = i3 | (al<<15 + 32768)
	*(*int32)(unsafe.Add(a, uint32(d))) = i4
	dx = i4
	dy = i3
	dz = y
	dA = a5
	dB = al
	dC = a6
	dD = D
	dE = E
	dF = a7
	goto z
cC:
	c4 = i6
	goto cD
cE:
	if c4 != 0 {
		ji = c4
		Y = c1
		bK = c2
		ad = c3
		goto cP
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(d)))
	i8 = 0
	i9 = base.B2i32(i7&8192 == i8)
	if i9 == i8 {
		goto gZ
	}
	sl = *(*int32)(unsafe.Add(a, uint32(B)))
	jb = i9
	jc = sl
g0:
	fm = jb
	am = jc
	goto cF
gZ:
	ja = int32(uint32(i7) >> 15)
	jb = ja
	jc = ja & 127
	goto g0
cG:
	jd = 1
	m.StepsLeft = b - 1
	sn = Fn184(m, d, jd)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == jd {
		f = fm
		g = I
		h = y
		i = c
		j = am
		k = d
		l = c2
		n = B
		o = F
		p = c3
		q = x
		r = A
		s = D
		t = E
		u = U
		v = C
		w = 28
		goto a
	}
	c5 = sn
	goto cH
cI:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if sq&32 == 0 {
		goto g1
	}
	fn = B
g2:
	*(*int32)(unsafe.Add(a, uint32(am<<2+fn))) = I
	bJ = fn
	c6 = base.B2i32(I == 0)
	goto cJ
g1:
	sr = *(*int32)(unsafe.Add(a, uint32(d+16)))
	fn = sr
	goto g2
cK:
	if c6 != 0 {
		fq = c6
		goto w
	}
	fo = I & 3
	if fo != 0 {
		fq = fo
		goto w
	}
	fp = fo
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn1499(m, c5, I)
	a = m.M
	b = m.StepsLeft
	su = m.G1
	if su == 1 {
		f = c5
		g = I
		h = y
		i = c
		j = am
		k = d
		l = bJ
		n = B
		o = F
		p = fp
		q = x
		r = A
		s = D
		t = E
		u = U
		v = C
		w = 29
		goto a
	}
	goto cN
cO:
	je = y + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c7&8192 == 0 {
		jh = am + 1
		*(*int32)(unsafe.Add(a, uint32(B))) = jh
		eF = jh
		eG = c7
		eH = y
		eI = am
		eJ = bJ
		eK = F
		a2 = je
		eL = D
		eM = E
		eN = U
		goto s
	}
	jf = c7 & -4161537
	jg = jf | (am<<15 + 32768)
	*(*int32)(unsafe.Add(a, uint32(d))) = jg
	eF = jg
	eG = c7
	eH = jf
	eI = am
	eJ = bJ
	eK = F
	a2 = je
	eL = D
	eM = E
	eN = U
	goto s
cQ:
	bL = ji
	goto cR
cS:
	jj = sw
	goto cT
cU:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(e == 30) != 0 {
		goto g3
	}
	c8 = bL
g4:
	sB = m.G1
	if sB == 0 {
		goto g5
	}
	fr = c8
g6:
	sC = m.G1
	if base.B2i32(sC == 0)|base.B2i32(e == 31) != 0 {
		goto g7
	}
	jl = fr
g8:
	jm = jl
	goto cV
g3:
	m.StepsLeft = b - 1
	sz = Fn1647(m, x, Y)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == 1 {
		f = bL
		g = I
		h = y
		i = c
		j = Y
		k = d
		l = bK
		n = B
		o = F
		p = ad
		q = x
		r = A
		s = D
		t = E
		u = U
		v = C
		w = 30
		goto a
	}
	c8 = sz
	goto g4
g5:
	jk = base.B2i32(c8 == 6)
	if c8 == 6 {
		fM = jk
		dh = I
		di = y
		dj = bK
		dk = D
		dl = E
		goto dq
	}
	fr = jk
	goto g6
g7:
	m.StepsLeft = b - 1
	sD = Fn1661(m, x, Y, 6)
	a = m.M
	b = m.StepsLeft
	sE = m.G1
	if sE == 1 {
		f = fr
		g = I
		h = y
		i = c
		j = Y
		k = d
		l = bK
		n = B
		o = F
		p = ad
		q = x
		r = A
		s = D
		t = E
		u = U
		v = C
		w = 31
		goto a
	}
	jl = sD
	goto g8
cW:
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	jn = 0
	jo = base.B2i32(fs&8192 == jn)
	if jo == jn {
		goto g9
	}
	sG = *(*int32)(unsafe.Add(a, uint32(A)))
	jq = jo
	jr = sG
ha:
	ft = jq
	fu = fs
	an = jr
	goto cX
g9:
	jp = int32(uint32(fs) >> 15)
	jq = jp
	jr = jp & 127
	goto ha
cY:
	js = 1
	m.StepsLeft = b - 1
	sI = Fn184(m, c, js)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == js {
		f = ft
		g = fu
		h = y
		i = c
		j = Y
		k = d
		l = an
		n = B
		o = F
		p = ad
		q = x
		r = A
		s = D
		t = E
		u = U
		v = C
		w = 32
		goto a
	}
	c9 = sI
	goto cZ
c0:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if sL&32 != 0 {
		goto hb
	}
	sM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	jt = sM
hc:
	ju = an << 2
	*(*int32)(unsafe.Add(a, uint32(jt+ju))) = F
	da = base.B2i32(F == 0)
	aL = ju
	goto c1
hb:
	jt = A
	goto hc
c2:
	if da != 0 {
		fx = da
		goto x
	}
	fv = F & 3
	if fv != 0 {
		fx = fv
		goto x
	}
	fw = fv
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn1499(m, c9, F)
	a = m.M
	b = m.StepsLeft
	sP = m.G1
	if sP == 1 {
		f = c9
		g = fw
		h = y
		i = c
		j = Y
		k = d
		l = an
		n = B
		o = F
		p = ad
		q = x
		r = A
		s = D
		t = aL
		u = U
		v = C
		w = 33
		goto a
	}
	goto c5
c6:
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if fy&8192 != 0 {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = an + 1
	jw = fy
he:
	db = base.B2i32(0 <= ad+1073741825)
	dc = jw
	goto c7
hd:
	jv = an<<15 + 32768 | fy&-4161537
	*(*int32)(unsafe.Add(a, uint32(c))) = jv
	jw = jv
	goto he
c8:
	if db != 0 {
		jL = db
		df = dc
		ao = D
		goto de
	}
	dd = y + 1
	goto c9
da:
	fz = 0
	sT = m.G1
	if sT == 2 {
		goto hf
	}
	bM = dd
	jx = fz
	jy = fz
hg:
	s1 = m.G1
	if s1 == 2 {
		goto hh
	}
	fB = fz
hi:
	s8 = m.G1
	if s8 == 0 {
		goto hj
	}
	de = jx
	fC = jy
hk:
	tb = m.G1
	jz = 0
	if base.B2i32(tb == jz)|base.B2i32(fB == jz) != 0 {
		goto hl
	}
	ai = de
hm:
	te = m.G1
	if te == 0 {
		goto hn
	}
ho:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(fB == 1) != 0 {
		goto hp
	}
hq:
	ti = m.G1
	if ti == 0 {
		goto hr
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	tt = m.G1
	if tt == 1 {
		f = dd
		g = dc
		h = y
		i = c
		j = Y
		k = d
		l = an
		n = B
		o = F
		p = ad
		q = x
		r = A
		s = D
		t = aL
		u = U
		v = C
		w = 34
		goto a
	}
	jJ = jI
	goto db
hf:
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW - 12
	sX = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(sX)))
	sY = *(*int32)(unsafe.Add(a, uint32(fA)))
	sZ = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	s0 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	bM = sY
	jx = s0
	jy = sZ
	goto hg
M:
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = jH
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 4
	tp = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bM
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = jG
	*(*int32)(unsafe.Add(a, uint32(fE)+8)) = fC
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts + 12
	jI = 0
	goto L
hh:
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 - 4
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	fB = s7
	goto hi
hj:
	s9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ta = *(*int32)(unsafe.Add(a, _consts[1]))
	de = ta
	fC = s9
	goto hk
hl:
	m.StepsLeft = b - 1
	tc = Fn1440(m, de, fC, 10, 20)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		jG = de
		jH = 0
		goto M
	}
	ai = tc
	goto hm
hn:
	tf = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = tf&-253953 | 57344
	goto ho
hp:
	m.StepsLeft = b - 1
	Fn4765(m, ai)
	a = m.M
	b = m.StepsLeft
	jA = 1
	th = m.G1
	if th == jA {
		jG = ai
		jH = jA
		goto M
	}
	goto hq
hr:
	jB = bM >> 31
	jC = jB ^ bM - jB
	fD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fD&16384 != 0 {
		goto hs
	}
	tj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = jC
	jE = fD
	jF = 1
ht:
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = jF
	if bM < 0 {
		goto hu
	}
hv:
	jI = ai
	goto L
hs:
	jD = fD&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(ai))) = jD
	jE = jD
	jF = jC
	goto ht
hu:
	*(*int32)(unsafe.Add(a, uint32(ai))) = jE & -8193
	goto hv
dc:
	tv = *(*int32)(unsafe.Add(a, uint32(c)))
	jK = tv
	goto dd
df:
	jM = 0
	jN = base.B2i32(df&8192 == jM)
	if jN == jM {
		goto hw
	}
	tx = *(*int32)(unsafe.Add(a, uint32(A)))
	jP = jN
	jQ = tx
hx:
	fF = jP
	aA = jQ
	goto dg
hw:
	jO = int32(uint32(df) >> 15)
	jP = jO
	jQ = jO & 127
	goto hx
dh:
	jR = 1
	m.StepsLeft = b - 1
	tz = Fn184(m, c, jR)
	a = m.M
	b = m.StepsLeft
	tA = m.G1
	if tA == jR {
		f = fF
		g = aA
		h = y
		i = c
		j = Y
		k = d
		l = an
		n = B
		o = F
		p = ad
		q = x
		r = A
		s = ao
		t = aL
		u = U
		v = C
		w = 35
		goto a
	}
	bN = tz
	goto di
dj:
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if tC&32 == 0 {
		goto hy
	}
	fG = A
hz:
	*(*int32)(unsafe.Add(a, uint32(fG+aA<<2))) = ao
	dg = base.B2i32(ao == 0)
	fH = fG
	goto dk
hy:
	tD = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fG = tD
	goto hz
dl:
	if dg != 0 {
		fK = dg
		goto y
	}
	fI = ao & 3
	if fI != 0 {
		fK = fI
		goto y
	}
	fJ = fI
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn1499(m, bN, ao)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		f = fJ
		g = aA
		h = fH
		i = c
		j = Y
		k = d
		l = bN
		n = B
		o = F
		p = ad
		q = x
		r = A
		s = ao
		t = aL
		u = U
		v = C
		w = 36
		goto a
	}
	goto do
dp:
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if fL&8192 != 0 {
		goto hA
	}
	jU = aA + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = jU
	jV = jU
	jW = fL
hB:
	ch = jV
	ci = aA
	cj = jW
	ck = Y
	cl = bN
	a1 = Y
	cm = 0
	cn = ao
	co = aL
	cp = U
	cq = C
	goto n
hA:
	jS = fL & -4161537
	jT = jS | (aA<<15 + 32768)
	*(*int32)(unsafe.Add(a, uint32(c))) = jT
	jV = jT
	jW = jS
	goto hB
dr:
	fN = 0
	tJ = m.G1
	if tJ == 2 {
		goto hC
	}
	Z = x
	dm = fN
	jX = fN
hD:
	tR = m.G1
	if tR == 2 {
		goto hE
	}
	bO = fN
hF:
	tY = m.G1
	if tY != 0 {
		goto hG
	}
	bP = base.B2i32(Z == 0)
hH:
	tZ = m.G1
	if tZ == 0 {
		goto hI
	}
	do = dm
	aM = bP
hJ:
	t0 = m.G1
	if t0 == 0 {
		goto hK
	}
	fP = do
hL:
	t1 = m.G1
	jZ = 0
	if base.B2i32(t1 == jZ)|base.B2i32(bO == jZ) != 0 {
		goto hM
	}
hN:
	t3 = m.G1
	if t3 == 0 {
		goto hO
	}
	j0 = aM
hP:
	fQ = fP
	aN = j0
N:
	t5 = m.G1
	t6 = m.G1
	if t6 != 0 {
		goto hQ
	}
	dp = base.B2i32(uint32(aN) < 33554432)
hR:
	if dp != 0 {
		goto hS
	}
	j1 = 1
hT:
	if j1 != 0 {
		goto hU
	}
hV:
	ua = m.G1
	if ua == 0 {
		goto hW
	}
	dq = dp
	dr = aN
hX:
	uc = m.G1
	if dq != 0 {
		goto hY
	}
	j4 = 1
hZ:
	if j4 != 0 {
		goto h0
	}
h1:
	uf = m.G1
	if uf == 0 {
		goto h2
	}
	bR = dq
	bS = dr
j:
	ug = m.G1
	if base.B2i32(ug == 0)|base.B2i32(bO == 3) != 0 {
		goto h3
	}
h4:
	ui = m.G1
	if ui == 0 {
		goto h5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	us = m.G1
	if us == 1 {
		f = fM
		g = dh
		h = di
		i = c
		j = Y
		k = d
		l = dj
		n = B
		o = F
		p = ad
		q = x
		r = A
		s = dk
		t = dl
		u = U
		v = C
		w = 37
		goto a
	}
	j5 = dv
	goto ds
hC:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 12
	tN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tO = *(*int32)(unsafe.Add(a, uint32(fO)))
	tP = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	Z = tO
	dm = tQ
	jX = tP
	goto hD
l:
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = du
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un + 4
	uo = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = Z
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(fR)+8)) = ds
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur + 12
	dv = 0
	goto k
hE:
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU - 4
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	bO = tX
	goto hF
hG:
	bP = jX
	goto hH
hI:
	if bP != 0 {
		bR = dm
		bS = bP
		goto j
	}
	if Z&3 != 0 {
		bR = dm
		bS = bP
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	dn = bQ & 31
	if dn == 27 {
		bR = dn
		bS = bQ
		goto j
	}
	if bQ&2048 != 0 {
		bR = dn
		bS = bQ
		goto j
	}
	do = base.B2i32(dn != 5)
	aM = bQ
	goto hJ
hK:
	if do != 0 {
		fQ = do
		aN = aM
		goto N
	}
	jY = base.B2i32(aM&49152 == 0)
	if aM&49152 == 0 {
		fQ = jY
		aN = aM
		goto N
	}
	fP = jY
	goto hL
hM:
	m.StepsLeft = b - 1
	Fn4019(m, Z)
	a = m.M
	b = m.StepsLeft
	t2 = m.G1
	if t2 == 1 {
		ds = fP
		dt = aM
		du = 0
		goto l
	}
	goto hN
hO:
	t4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	j0 = t4
	goto hP
hQ:
	dp = fQ
	goto hR
hS:
	j1 = t5
	goto hT
hU:
	t7 = m.G1
	if base.B2i32(t7 == 0)|base.B2i32(bO == 1) != 0 {
		goto h6
	}
h7:
	t9 = m.G1
	if t9 == 0 {
		goto h8
	}
	goto hV
h6:
	m.StepsLeft = b - 1
	Fn1626(m, Z, 1016, 0)
	a = m.M
	b = m.StepsLeft
	j2 = 1
	t8 = m.G1
	if t8 == j2 {
		ds = dp
		dt = aN
		du = j2
		goto l
	}
	goto h7
h8:
	dv = Z
	goto k
hW:
	if aN&32768 != 0 {
		j3 = Z + 12
		m.StepsLeft = b - 1
		Fn3941(m, j3)
		a = m.M
		b = m.StepsLeft
		ub = *(*int32)(unsafe.Add(a, uint32(Z)))
		dq = base.B2i32(ub&-33521664 != 32768)
		dr = j3
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN & 16809983
	dv = Z
	goto k
hY:
	j4 = uc
	goto hZ
h0:
	ud = m.G1
	if base.B2i32(ud == 0)|base.B2i32(bO == 2) != 0 {
		goto h9
	}
ia:
	goto h1
h9:
	m.StepsLeft = b - 1
	Fn3969(m, dr)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		ds = dq
		dt = dr
		du = 2
		goto l
	}
	goto ia
h2:
	dv = Z
	goto k
h3:
	m.StepsLeft = b - 1
	Fn1119(m, Z)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		ds = bR
		dt = bS
		du = 3
		goto l
	}
	goto h4
h5:
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	uu = *(*int32)(unsafe.Add(a, _consts[6]))
	dw = uu
	goto du
dv:
	m.StepsLeft = b - 1
	Fn1016(m, dw, 16779168, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == 1 {
		f = dw
		g = dh
		h = di
		i = c
		j = Y
		k = d
		l = dj
		n = B
		o = F
		p = ad
		q = x
		r = A
		s = dk
		t = dl
		u = U
		v = C
		w = 38
		goto a
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	ic = dx
	id = dy
	y = dz + 1
	aa = dA + 4
	ie = dB
	ah = F
	ay = dC
	D = dD + 2
	E = dE
	T = dF
	goto bw
dA:
	kk = 0
	uA = m.G1
	if uA == 2 {
		goto ib
	}
	fT = 4
	km = kk
ic:
	uH = m.G1
	if uH == 2 {
		goto id
	}
	kn = kk
ie:
	uO = m.G1
	if uO == 0 {
		goto ig
	}
	fU = fT
	fV = km
ih:
	uR = m.G1
	ko = 0
	if base.B2i32(uR == ko)|base.B2i32(kn == ko) != 0 {
		goto ii
	}
ij:
	uT = m.G1
	if uT == 0 {
		goto ik
	}
il:
	u3 = m.G1
	if u3 == 1 {
		f = j6
		g = j7
		h = fS
		i = j8
		j = j9
		k = d
		l = ka
		n = kb
		o = kc
		p = kd
		q = ke
		r = kf
		s = kg
		t = kh
		u = ki
		v = kj
		w = 39
		goto a
	}
	goto dB
ib:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 8
	uE = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(uE)))
	uF = *(*int32)(unsafe.Add(a, uint32(kl)))
	uG = *(*int32)(unsafe.Add(a, uint32(kl)+4))
	fT = uF
	km = uG
	goto ic
im:
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = 0
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY + 4
	uZ = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = fU
	*(*int32)(unsafe.Add(a, uint32(kp)+4)) = fV
	u0 = m.G2
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u2 + 8
	goto il
id:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 4
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	kn = uN
	goto ie
ig:
	uP = m.G0
	dG = uP - 16
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG))) = fT
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = fS
	uQ = *(*int32)(unsafe.Add(a, _consts[6]))
	fU = uQ
	fV = dG
	goto ih
ii:
	m.StepsLeft = b - 1
	Fn1016(m, fU, 16898163, fV)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == 1 {
		goto im
	}
	goto ij
ik:
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	j8 = Fn374(m, cI, w, b6)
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
	kk = Fn374(m, cN, n, cM)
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
	kz = Fn374(m, cT, aZ, cS)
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
	ld = Fn3998(m, e8, c3, e7, e9)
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
	lz = *(*int32)(unsafe.Add(a, _consts[6]))
	c7 = lz
	goto am
an:
	m.StepsLeft = b - 1
	Fn1016(m, c7, 16811597, 0)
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
	Fn353(m, i, H, y, f)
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
	Fn353(m, i, H, bV, f)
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
	Fn380(m, t, bY, co, dq, u, bW)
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
	Fn380(m, t, i, cr, cq, u, g)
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
	ms = Fn3998(m, fD, dC, fC, fE)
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
	mP = *(*int32)(unsafe.Add(a, _consts[6]))
	fG = mP
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1016(m, fG, 16811597, 0)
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
func Fn381(m *base.Module, l0 int32, l1 int32) int32 {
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
	bN = 16892115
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
	k9 = Fn4007(m, cZ, bN, cY, 2)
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
	lL = Fn3998(m, c6, bT, c5, c7)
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
	l2 = *(*int32)(unsafe.Add(a, _consts[6]))
	c9 = l2
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn1016(m, c9, 16861966, aI)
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
	Fn352(m, f, bX)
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
	b2 = 16892115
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
	mO = Fn4007(m, dy, b2, dx, 2)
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
	m5 = Fn368(m, f, ar, 0)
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
	nv = Fn3998(m, dC, b7, dB, dD)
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
	n8 = Fn3998(m, dI, cc, dH, dJ)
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
	oG = *(*int32)(unsafe.Add(a, _consts[1]))
	hf = oG + 8
	oH = *(*int32)(unsafe.Add(a, uint32(hf)))
	dN = hf
	dO = oH
	goto cE
cF:
	m.StepsLeft = b - 1
	oJ = Fn2843(m, as, 16811085, 3233, -1)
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
	oN = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2844(m, as, 16811085, 16784433, aC)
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
	o5 = Fn362(m, aK, bt, bs, au, g, ho, cg, 17)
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
	cp = 16892115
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
	p8 = Fn4007(m, ee, cp, ed, 2)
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
	aX = hR + 17844752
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
	qp = *(*int32)(unsafe.Add(a, _consts[2]))
	qq = *(*int32)(unsafe.Add(a, _consts[1]))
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
	qM = Fn1438(m, eo, ej, ek, cr, cr, cr, hZ, el)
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
	Fn4765(m, z)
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
	Fn5141(m, z)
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
	rc = Fn374(m, l, a0, 0)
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
	rI = Fn3998(m, eB, cA, eA, eC)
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
	sl = Fn1437(m, iA, 32794, 20)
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
	sp = Fn1509(m, eF)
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
	Fn380(m, cL, a5, y, aP, aE, 0)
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
	Fn1451(m, sH)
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
	sP = Fn3980(m, cN, cM)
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
	tc = *(*int32)(unsafe.Add(a, _consts[6]))
	e2 = tc
	e3 = e1
	goto fz
fA:
	m.StepsLeft = b - 1
	Fn1016(m, e2, 16861966, e3)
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
	Fn1016(m, cP, 16910413, 0)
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
	tx = *(*int32)(unsafe.Add(a, _consts[6]))
	cQ = tx
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn1016(m, cQ, 16811597, 0)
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
	tS = *(*int32)(unsafe.Add(a, _consts[6]))
	fq = tS
	fr = cR
	goto fK
fL:
	m.StepsLeft = b - 1
	Fn1016(m, fq, 16898163, fr)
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
	uz = *(*int32)(unsafe.Add(a, _consts[6]))
	fL = uz
	fM = fK
	goto fV
fW:
	m.StepsLeft = b - 1
	Fn1016(m, fL, 16861966, fM)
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
	Fn1016(m, cT, 16910413, 0)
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
	uU = *(*int32)(unsafe.Add(a, _consts[6]))
	cU = uU
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1016(m, cU, 16811597, 0)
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
	uZ = *(*int32)(unsafe.Add(a, _consts[6]))
	f5 = uZ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1016(m, f5, 16811597, 0)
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
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, lt, lu, lv, lw, lx, H, ly, lz, lA, lB, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, cf, dX, dY, dZ, d0, aM, gE, gF, gG, d1 int32
	var d2, cg, d3, d4, d5, lN, lO, lP, lQ, lR, lS, lT, e, lU, gH, d6 int32
	var gI, d7, d8, c, lV, gJ, d9, lW, lX, lY, lZ, l6, gK, l7, l8, gL int32
	var gM, l9, ma, mb, mc, md, me, mf, gN, mg, mh, ch, mi, ea, gO, mj int32
	var mk, eb, ec, a9, ml, gP, mm, mn, ed, mo, gQ, mp, mq, gR, ci, mr int32
	var ms, mt, mu, mv, mw, mx, gS, my, mz, mA, ee, mB, ai, mC, mD, ef int32
	var gT, gU, mE, mF, eg, eh, aN, mG, gV, ei, gW, ej, gX, gY, gZ, g0 int32
	var g1, w, f, d, g2, aO, t, ba, aj, ak, U, O, mH, bb, mI, mJ int32
	var mK, mL, mM, mN, mO, g3, mP, mQ, V, bc, mR, mS, mT, mU, mV, mW int32
	var mX, ek, mY, el, mZ, m0, g4, g5, g6, m1, m2, m3, g7, m4, m5, g8 int32
	var cj, m6, g9, m7, ha, m8, al, m9, em, na, hb, hc, aP, nb, hd, he int32
	var nc, nd, ne, nf, ng, nh, hf, ni, nj, nk, en, hg, nl, P, nm, ck int32
	var nn, cl, no, np, nq, nr, hh, aA, ns, eo, cm, hi, hj, hk, hl, hm int32
	var hn, bd, nt, cn, nu, ep, nv, nw, nx, ny, nz, ho, nA, nB, co, hp int32
	var nC, nD, nE, nF, nG, nH, nI, hq, nJ, hr, aB, hs, nK, nL, nM, ht int32
	var nN, nO, eq, nP, hu, nQ, nR, nS, nT, nU, nV, nW, hv, nX, nY, nZ int32
	var hw, n0, hx, n1, cp, n2, cq, n3, n4, n5, n6, n7, er, n8, n9, oa int32
	var be, hy, hz, ob, oc, od, oe, of, og, oh, bf, oi, oj, hA, hB, aC int32
	var hC, bg, ok, ol, om, hD, on, oo, es, op, cr, oq, bh, or, os, hE int32
	var ot, cs, ou, hF, ov, ct, ow, ox, oy, et, oz, eu, oA, oB, oC, cu int32
	var cv, cw, oD, oE, oF, oG, oH, oI, ev, oJ, oK, oL, hG, oM, bi, oN int32
	var oO, oP, am, oQ, oR, hH, hI, hJ, hK, oS, ew, cx, aQ, bj, cy, oT int32
	var hL, oU, aR, cz, bk, oV, hM, oW, oX, oY, oZ, o0, hN, o1, o2, cA int32
	var hO, o3, cB, o4, o5, o6, o7, o8, o9, pa, pb, hP, pc, pd, ex, pe int32
	var hQ, pf, pg, ey, ph, pi, pj, pk, pl, pm, hR, pn, po, pp, hS, pq int32
	var bl, pr, bm, bn, bo, ps, pt, pu, hT, bp, ez, hU, eA, eB, pv, hV int32
	var cC, cD, pw, px, py, eC, pz, pA, pB, pC, pD, hW, pE, pF, hX, hY int32
	var pG, pH, pI, pJ, pK, pL, pM, hZ, pN, pO, cE, pP, eD, h0, pQ, pR int32
	var eE, eF, bq, pS, h1, pT, pU, eG, pV, h2, pW, pX, h3, cF, pY, pZ int32
	var p0, p1, p2, p3, p4, h4, p5, p6, p7, eH, p8, h5, ac, p9, qa, eI int32
	var h6, h7, qb, qc, eJ, eK, aS, h8, h9, cG, cH, ia, ib, cI, aT, I int32
	var J, x, u, y, qd, eL, qe, an, ic, cJ, id, W, qf, eM, ie, ig int32
	var qg, qh, eN, eO, aU, ih, ii, ij, ik, eP, cK, cL, cM, qi, qj, cN int32
	var qk, ql, qm, aD, qn, qo, il, im, qp, cO, eQ, qq, qr, qs, N, eR int32
	var cP, qt, qu, cQ, qv, qw, qx, aV, qy, qz, br, in, qA, eS, qB, qC int32
	var qD, qE, qF, eT, qG, qH, qI, X, io, ip, qJ, qK, qL, qM, qN, qO int32
	var qP, eU, qQ, qR, qS, iq, qT, eV, eW, qU, ir, qV, qW, ao, qX, qY int32
	var qZ, q0, is, q1, q2, it, iu, q3, q4, q5, q6, q7, q8, eX, q9, ra int32
	var rb, cR, rc, aW, iv, rd, cS, re, rf, rg, rh, iw, cT, ri, ix, cU int32
	var ad, rj, iy, iz, rk, eY, rl, rm, rn, ro, rp, eZ, rq, rr, rs, bs int32
	var iA, iB, rt, ru, rv, rw, rx, ry, rz, e0, rA, rB, rC, cV, e1, rD int32
	var iC, rE, rF, Q, rG, rH, rI, iD, rJ, rK, iE, iF, e2, iG, rL, iH int32
	var iI, iJ, iK, rM, rN, rO, rP, rQ, rR, e3, rS, rT, rU, iL, rV, iM int32
	var iN, e4, rW, e5, bt, iO, iP, iQ, iR, iS, iT, iU, iV, iW, e6, bu int32
	var ap, bv, rX, cW, rY, rZ, r0, e7, aX, e8, iX, iY, r1, r2, e9, fa int32
	var bw, cX, cY, fb, fc, r3, cZ, Y, fd, aE, r4, r5, r6, bx, r7, iZ int32
	var r8, c0, by, bz, r9, aF, sa, sb, sc, sd, se, Z, sf, sg, sh, si int32
	var sj, sk, sl, sm, sn, so, ae, fe, i0, aY, i1, i2, c1, bA, bB, af int32
	var sp, sq, sr, ss, st, su, sv, v, sw, sx, i3, ff, R, sy, i4, sz int32
	var c2, aZ, sA, i5, sB, sC, S, sD, sE, c3, sF, sG, i6, sH, bC, sI int32
	var sJ, c4, sK, sL, sM, K, sN, c5, sO, i7, c6, i8, i9, ja, jb, aG int32
	var c7, aq, bD, sP, jc, jd, sQ, je, sR, fg, jf, sS, a0, sT, sU, sV int32
	var ar, sW, a1, sX, fh, jg, sY, sZ, fi, c8, s0, jh, s1, s2, s3, s4 int32
	var s5, ji, s6, s7, c9, jj, s8, s9, ta, tb, tc, td, te, jk, tf, tg int32
	var jl, bE, th, ti, fj, jm, tj, fk, jn, fl, tk, jo, tl, tm, fm, tn int32
	var to, tp, tq, tr, ts, tt, jp, tu, tv, tw, jq, tx, jr, fn, ty, fo int32
	var da, tz, db, tA, tB, tC, tD, tE, bF, tF, tG, tH, tI, tJ, dc, bG int32
	var js, jt, ju, tK, tL, tM, tN, tO, tP, tQ, fp, tR, tS, jv, tT, tU int32
	var as, fq, tV, tW, tX, dd, fr, tY, jw, jx, tZ, t0, fs, t1, t2, t3 int32
	var ft, fu, fv, t4, fw, t5, t6, t7, jy, jz, jA, jB, t8, t9, ua, ub int32
	var uc, ud, bH, ue, uf, ug, uh, ui, fx, fy, fz, fA, uj, jC, jD, fB int32
	var at, au, uk, de, ul, fC, um, un, uo, jE, av, bI, up, jF, bJ, aw int32
	var uq, ur, us, ut, uu, uv, uw, ux, uy, df, uz, uA, uB, uC, uD, uE int32
	var uF, uG, jG, uH, uI, jH, uJ, uK, uL, uM, uN, uO, jI, uP, uQ, uR int32
	var uS, uT, jJ, uU, a2, uV, dg, uW, dh, uX, di, uY, uZ, u0, u1, u2 int32
	var fD, u3, u4, u5, bK, jK, jL, u6, u7, u8, u9, va, vb, vc, bL, vd int32
	var ve, jM, jN, aH, jO, bM, vf, vg, vh, jP, vi, vj, fE, vk, dj, vl int32
	var bN, vm, vn, jQ, vo, dk, vp, jR, vq, dl, vr, vs, vt, fF, vu, fG int32
	var vv, vw, vx, dm, dn, do, vy, vz, vA, vB, vC, vD, fH, vE, vF, vG int32
	var jS, vH, a3, vI, jT, vJ, fI, bO, bP, vK, vL, vM, jU, a4, dp, vN int32
	var jV, ax, aa, ag, bQ, ay, az, vO, jW, jX, fJ, vP, vQ, vR, vS, vT int32
	var vU, vV, vW, dq, vX, vY, vZ, v0, v1, v2, v3, v4, jY, v5, v6, jZ int32
	var v7, v8, v9, wa, wb, wc, j0, wd, we, wf, wg, wh, j1, wi, dr, wj int32
	var ds, wk, dt, wl, du, wm, wn, wo, wp, wq, fK, wr, ws, wt, bR, j2 int32
	var j3, wu, wv, ww, wx, wy, wz, wA, bS, wB, wC, j4, j5, aI, j6, bT int32
	var wD, wE, wF, j7, wG, wH, fL, wI, dv, wJ, bU, wK, wL, j8, wM, dw int32
	var wN, j9, wO, dx, wP, wQ, wR, fM, wS, fN, wT, wU, wV, dy, dz, dA int32
	var wW, wX, wY, wZ, w0, w1, fO, w2, w3, w4, ka, w5, bV, w6, w7, dB int32
	var w8, kb, w9, xa, xb, xc, xd, kc, xe, xf, dC, kd, xg, dD, xh, xi int32
	var xj, xk, xl, xm, xn, xo, ke, xp, xq, fP, xr, kf, xs, xt, fQ, xu int32
	var xv, xw, xx, xy, xz, kg, xA, xB, xC, kh, xD, bW, xE, xF, xG, fR int32
	var dE, xH, xI, xJ, bX, xK, xL, bY, ki, xM, fS, xN, xO, xP, xQ, xR int32
	var kj, xS, xT, kk, kl, xU, xV, xW, xX, xY, xZ, x0, km, x1, x2, dF int32
	var x3, fT, kn, x4, x5, fU, fV, bZ, x6, ko, x7, x8, fW, x9, kp, ya int32
	var yb, kq, dG, yc, yd, ye, yf, yg, yh, yi, kr, yj, yk, yl, fX, ym int32
	var ks, ah, yn, yo, fY, kt, ku, yp, yq, fZ, f0, b0, kv, kw, kx, ky int32
	var kz, kA, kB, f1, kC, kD, kE, yr, f2, kF, b1, kG, dH, kH, kI, kJ int32
	var kK, ys, yt, b2, kL, yu, f3, yv, yw, yx, yy, yz, kM, yA, yB, kN int32
	var kO, yC, yD, yE, yF, yG, yH, yI, kP, yJ, yK, dI, yL, f4, kQ, yM int32
	var yN, f5, f6, b3, yO, kR, yP, yQ, f7, yR, kS, yS, yT, kT, dJ, yU int32
	var yV, yW, yX, yY, yZ, y0, kU, y1, y2, y3, f8, y4, kV, aJ, y5, y6 int32
	var f9, kW, kX, y7, y8, ga, gb, a5, kY, kZ, gc, k0, k1, gd, y9, k2 int32
	var dK, za, z, A, B, C, D, E, F, G, zb, zc, zd, ze, zf, zg int32
	var ab, zh, zi, zj, k3, zk, ge, zl, k4, k5, zm, k6, dL, dM, gf, zn int32
	var zo, zp, k7, a6, dN, dO, b4, aK, dP, a7, b5, zq, zr, zs, dQ, b6 int32
	var b7, zt, gg, zu, zv, zw, zx, zy, b8, zz, zA, zB, zC, zD, aL, b9 int32
	var a8, k8, k9, zE, zF, zG, zH, zI, zJ, zK, dR, zL, la, dS, ca, zM int32
	var zN, lb, gh, zO, lc, zP, zQ, cb, zR, zS, ld, le, zT, dT, gi, zU int32
	var lf, zV, zW, cc, gj, zX, gk, lg, dU, cd, zY, lh, li, lj, zZ, z0 int32
	var gl, z1, z2, z3, gm, gn, gp, z4, z5, z6, z7, z8, z9, ce, Aa, Ab int32
	var Ac, Ad, Ae, Af, Ag, Ah, lk, gq, gr, gs, gt, gu, gv, gw, Ai, Aj int32
	var dV, Ak, Al, Am, ll, gx, gy, gz, gA, lm, gB, gC, An, Ao, dW, Ap int32
	var Aq, Ar, ln, lo, lp, lq, gD, lr, ls, As, g, h, i, j, k, l int32
	var n, o, p, q, r, s, At, Au, Av, Aw, Ax, Ay, L, Az, AA, AB int32
	_ = t5
	T = 0
	lt = m.G1
	if lt == 2 {
		goto aB
	}
	cf = l0
	dX = l1
	dY = l2
	dZ = l3
	d0 = l4
	aM = l5
	gE = T
	gF = T
	gG = T
	d1 = T
	d2 = T
	cg = T
	d3 = T
	d4 = T
	d5 = T
aC:
	lN = m.G1
	if lN == 2 {
		goto aD
	}
	e = T
aE:
	lU = m.G1
	if lU == 0 {
		goto aF
	}
	d7 = gE
	d8 = gF
	c = gG
aG:
	lV = m.G1
	gJ = 0
	if base.B2i32(lV == gJ)|base.B2i32(e == gJ) != 0 {
		goto aH
	}
	ai = d1
aI:
	mC = m.G1
	if mC == 0 {
		goto aJ
	}
	gX = d7
	gY = ai
	gZ = d2
	g0 = cg
	g1 = d4
aK:
	w = cf
	f = dX
	d = dY
	g2 = gX
	aO = d8
	t = gY
	ba = gZ
	aj = g0
	ak = d3
	U = g1
	O = d5
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = m.G1
	if mH != 0 {
		goto aM
	}
	bb = base.B2i32(aO != 2)
aN:
	mI = m.G1
	if bb|mI == 0 {
		goto aO
	}
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(e == 1) != 0 {
		goto aP
	}
	P = aO
aQ:
	nm = m.G1
	if nm != 0 {
		goto aR
	}
	ck = base.B2i32(P == 2)
aS:
	nn = m.G1
	if nn == 0 {
		goto aT
	}
	cl = ck
aU:
	no = m.G1
	if no|cl != 0 {
		goto aV
	}
	aA = P >> 1
aW:
	ns = m.G1
	if ns == 0 {
		goto aX
	}
	hn = cl
	bd = aA
aY:
	nt = m.G1
	if nt != 0 {
		goto aZ
	}
	cn = c + 28
a0:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(e == 3) != 0 {
		goto a1
	}
	hx = cn
a2:
	n1 = m.G1
	if n1 != 0 {
		goto a3
	}
	cp = c + 28
a4:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(e == 4) != 0 {
		goto a5
	}
	bi = cp
a6:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(e == 5) != 0 {
		goto a7
	}
	am = P
a8:
	oQ = m.G1
	if oQ == 0 {
		goto a9
	}
	cx = bi
	aQ = bd
	bj = aj
	cy = ak
ba:
	oT = m.G1
	if oT == 0 {
		goto bb
	}
	aR = cx
	cz = am
	bk = U
bc:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(e == 6) != 0 {
		goto bd
	}
	bl = cz
be:
	pr = m.G1
	if pr == 0 {
		goto bf
	}
	bm = bj
	bn = cy
	bo = O
bg:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(e == 7) != 0 {
		goto bh
	}
bi:
	pu = m.G1
	if pu == 0 {
		cI = aR
		aT = bl
		I = aQ
		J = bm
		x = bn
		u = bk
		y = bo
		goto h
	}
	hT = aR
	bp = bl
	ez = bm
	hU = bn
	eA = bk
	eB = bo
bj:
	pv = m.G1
	if pv == 0 {
		goto bk
	}
	cC = hT
	cD = hU
bl:
	pw = m.G1
	if pw|cC == 0 {
		goto bm
	}
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(e == 8) != 0 {
		goto bn
	}
	h5 = cC
bo:
	ac = h5
bp:
	p9 = m.G1
	if p9 == 0 {
		goto bq
	}
	ia = bp
	ib = ez
br:
	cI = ac
	aT = ia
	I = aQ
	J = ib
	x = cD
	u = eA
	y = eB
h:
	qd = m.G1
	if qd != 0 {
		goto bs
	}
	eL = base.B2i32(d != 2)
bt:
	qe = m.G1
	if qe == 0 {
		goto bu
	}
	cM = eL
bv:
	qi = m.G1
	if qi == 0 {
		goto bw
	}
	cN = cM
bx:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(e == 9) != 0 {
		goto by
	}
	aD = aT
bz:
	qn = m.G1
	if qn == 0 {
		goto bA
	}
	cO = w
	eQ = cN
bB:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(e == 10) != 0 {
		goto bC
	}
bD:
	qs = m.G1
	if qs == 0 {
		goto bE
	}
	N = cO
	eR = eQ
	cP = aD
z:
	qt = m.G1
	if qt == 0 {
		goto bF
	}
	cQ = eR
bG:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(e == 11) != 0 {
		goto bH
	}
	aV = cP
bI:
	qy = m.G1
	qz = m.G1
	if qz != 0 {
		goto bJ
	}
	br = base.B2i32(aV == 2)
bK:
	if br != 0 {
		goto bL
	}
	in = 1
bM:
	if in != 0 {
		goto bN
	}
	iW = br
	e6 = aV
	bu = t
	ap = I
	bv = J
bO:
	rX = m.G1
	if rX != 0 {
		goto bP
	}
	cW = c + 24
bQ:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(e == 15) != 0 {
		goto bR
	}
bS:
	r0 = m.G1
	if r0 == 0 {
		goto bT
	}
	cZ = cW
	Y = e6
	fd = bu
	aE = bv
bU:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(e == 16) != 0 {
		goto bV
	}
	bx = fd
bW:
	r7 = m.G1
	if r7 == 0 {
		goto bX
	}
	c0 = f
	by = cZ
	bz = bx
bY:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(e == 17) != 0 {
		goto bZ
	}
	ge = c0
b0:
	zl = m.G1
	if zl == 0 {
		goto b1
	}
	dL = ge
	dM = by
	gf = bz
b2:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(e == 18) != 0 {
		goto b3
	}
	k7 = Y
b4:
	a6 = N
	dN = dL
	dO = d
	b4 = dM
	aK = k7
	dP = gf
	a7 = ap
	b5 = aE
i:
	zq = m.G1
	if zq == 0 {
		goto b5
	}
	dQ = dN
	b6 = dO
	b7 = dP
b6:
	zt = m.G1
	if base.B2i32(zt == 0)|base.B2i32(e == 19) != 0 {
		goto b7
	}
b8:
	Ae = m.G1
	if Ae == 0 {
		goto b9
	}
	lk = a6
	gq = dQ
	gr = b6
	gs = b4
	gt = aK
	gu = b7
	gv = a7
	gw = b5
ca:
	Ai = m.G1
	if Ai == 0 {
		goto cb
	}
	dV = lk
cc:
	Ak = m.G1
	if base.B2i32(Ak == 0)|base.B2i32(e == 20) != 0 {
		goto cd
	}
ce:
	Am = m.G1
	if Am == 0 {
		goto cf
	}
	ll = dV
	gx = gq
	gy = gr
	gz = gs
	gA = gt
	lm = gu
	gB = gv
	gC = gw
cg:
	An = m.G1
	if An == 0 {
		goto ch
	}
	dW = ll
ci:
	Ap = m.G1
	if base.B2i32(Ap == 0)|base.B2i32(e == 21) != 0 {
		goto cj
	}
ck:
	Ar = m.G1
	if Ar == 0 {
		goto cl
	}
	ln = dW
	lo = gx
	lp = gy
	lq = gz
	gD = gA
	lr = gB
	ls = gC
cm:
	As = m.G1
	if As == 0 {
		goto cn
	}
	m.StepsLeft = b
	return
aB:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 60
	lx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(H)))
	lz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	lC = *(*int32)(unsafe.Add(a, uint32(H)+20))
	lD = *(*int32)(unsafe.Add(a, uint32(H)+24))
	lE = *(*int32)(unsafe.Add(a, uint32(H)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(H)+32))
	lG = *(*int32)(unsafe.Add(a, uint32(H)+36))
	lH = *(*int32)(unsafe.Add(a, uint32(H)+40))
	lI = *(*int32)(unsafe.Add(a, uint32(H)+44))
	lJ = *(*int32)(unsafe.Add(a, uint32(H)+48))
	lK = *(*int32)(unsafe.Add(a, uint32(H)+52))
	lL = *(*int32)(unsafe.Add(a, uint32(H)+56))
	lM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cf = ly
	dX = lM
	dY = lz
	dZ = lA
	d0 = lB
	aM = lC
	gE = lD
	gF = lE
	gG = lF
	d1 = lG
	d2 = lH
	cg = lI
	d3 = lJ
	d4 = lK
	d5 = lL
	goto aC
a:
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(Au))) = s
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax + 4
	Ay = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(Ay)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = r
	Az = m.G2
	AA = m.G2
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = AB + 60
	m.StepsLeft = b
	return
aD:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	e = lT
	goto aE
aF:
	gH = m.G0
	d6 = gH - 32
	m.G0 = d6
	gI = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(d6)+28)) = gI
	d7 = gH
	d8 = gI
	c = d6
	goto aG
aH:
	d9 = 0
	lW = m.G1
	if lW == 2 {
		goto co
	}
	gL = d9
	gM = d9
cp:
	l9 = m.G1
	if l9 == 2 {
		goto cq
	}
	gN = d9
cr:
	mg = m.G1
	if mg == 0 {
		goto cs
	}
	ch = gM
ct:
	mi = m.G1
	if mi == 0 {
		goto cu
	}
	ec = gL
	a9 = ch
cv:
	ml = m.G1
	gP = 0
	if base.B2i32(ml == gP)|base.B2i32(gN == gP) != 0 {
		goto cw
	}
	ed = ec
cx:
	mo = m.G1
	if mo == 0 {
		goto cy
	}
	gR = a9
cz:
	ci = gR
j:
	mr = m.G1
	if mr == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	mB = m.G1
	if mB == 1 {
		g = cf
		h = dX
		i = dY
		j = d7
		k = d8
		l = d1
		n = d2
		o = cg
		p = d3
		q = d4
		r = d5
		s = 0
		goto a
	}
	ai = ee
	goto aI
co:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 8
	l6 = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(gK)))
	l8 = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	gL = l8
	gM = l7
	goto cp
cB:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = 0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = a9
	*(*int32)(unsafe.Add(a, uint32(gS)+4)) = ec
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 8
	ee = 0
	goto k
cq:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	gN = mf
	goto cr
cs:
	mh = *(*int32)(unsafe.Add(a, _consts[15]))
	ch = mh
	goto ct
cu:
	if ch != 0 {
		ci = ch
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, _consts[16]))
	if !(0 <= ea) {
		ec = ea
		a9 = 0
		goto cv
	}
	gO = ea & 16777215
	mj = *(*int32)(unsafe.Add(a, _consts[17]))
	if gO < mj {
		goto cC
	}
	eb = 0
cD:
	*(*int32)(unsafe.Add(a, _consts[15])) = eb
	ee = eb
	goto k
cC:
	mk = *(*int32)(unsafe.Add(a, uint32(gO*12)+uint32(_consts[18])))
	eb = mk
	goto cD
cw:
	m.StepsLeft = b - 1
	mm = Fn642(m)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		goto cB
	}
	ed = mm
	goto cx
cy:
	if ed < 0 {
		ci = a9
		goto j
	}
	gQ = ed & 16777215
	mp = *(*int32)(unsafe.Add(a, _consts[17]))
	if mp <= gQ {
		ci = a9
		goto j
	}
	mq = *(*int32)(unsafe.Add(a, uint32(gQ*12)+uint32(_consts[18])))
	gR = mq
	goto cz
cA:
	ee = ci
	goto k
aJ:
	mD = *(*int32)(unsafe.Add(a, _consts[19]))
	if ai == mD {
		goto cE
	}
	ef = *(*int32)(unsafe.Add(a, _consts[20]))
	if ef != 0 {
		eh = ef
		goto A
	}
	gT = *(*int32)(unsafe.Add(a, _consts[21]))
	if gT < 0 {
		eh = ef
		goto A
	}
	gU = gT & 16777215
	mE = *(*int32)(unsafe.Add(a, _consts[17]))
	if gU < mE {
		goto cF
	}
	eg = 0
cG:
	*(*int32)(unsafe.Add(a, _consts[20])) = eg
	eh = eg
A:
	aN = eh
cH:
	switch aN {
	case 0, 2:
		goto B
	default:
	}
	if ai == aN {
		goto B
	}
	ei = aN
	gW = cg
	ej = ai
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ei
	gX = ej
	gY = 1
	gZ = ei
	g0 = gW
	g1 = 0
	goto aK
B:
	mG = base.B2i32(ai == aN)
	if ai == aN {
		goto cJ
	}
	gV = 0
cK:
	ei = gV
	gW = mG
	ej = 0
	goto cI
cE:
	aN = 0
	goto cH
cF:
	mF = *(*int32)(unsafe.Add(a, uint32(gU*12)+uint32(_consts[18])))
	eg = mF
	goto cG
cJ:
	gV = ai
	goto cK
aM:
	bb = g2
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	cI = bb
	aT = aO
	I = 67108864
	J = aj
	x = ak
	u = U
	y = O
	goto h
aP:
	mK = m.G1
	if mK == 2 {
		goto cL
	}
	V = aO
	bc = 16784433
cM:
	mR = m.G1
	if mR == 2 {
		goto cN
	}
	ek = 0
cO:
	mY = m.G1
	if mY != 0 {
		goto cP
	}
	el = V & 1
cQ:
	mZ = m.G1
	if mZ != 0 {
		goto cR
	}
	if el != 0 {
		aP = V
		goto c
	}
	if V == 0 {
		goto C
	}
	if V&2 != 0 {
		goto C
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if m0&31 == 10 {
		aP = V
		goto c
	}
C:
	m.StepsLeft = b - 1
	g4 = Fn2842(m, bc)
	a = m.M
	b = m.StepsLeft
	g5 = g4
	g6 = base.B2i32(11 < uint32(g4))
cS:
	m1 = m.G1
	if g6|m1 == 0 {
		goto cT
	}
	m3 = m.G1
	g7 = 0
	if base.B2i32(m3 == g7)|base.B2i32(ek == g7) != 0 {
		goto cU
	}
	g8 = bc
cV:
	cj = g8
cW:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(ek == 1) != 0 {
		goto cX
	}
	al = cj
cY:
	m9 = m.G1
	if m9 == 0 {
		goto cZ
	}
	hc = V
c0:
	aP = hc
c:
	nb = m.G1
	if nb == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hg = 1
	nl = m.G1
	if nl == hg {
		g = w
		h = f
		i = d
		j = bb
		k = aO
		l = t
		n = ba
		o = aj
		p = ak
		q = U
		r = O
		s = hg
		goto a
	}
	P = en
	goto aQ
cL:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 8
	mO = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(g3)))
	mQ = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	V = mP
	bc = mQ
	goto cM
D:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = he
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = V
	*(*int32)(unsafe.Add(a, uint32(hf)+4)) = hd
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 8
	en = 0
	goto l
cN:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 4
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	ek = mX
	goto cO
cP:
	el = 0
	goto cQ
cR:
	g5 = el
	g6 = 0
	goto cS
cT:
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(g5<<3)+uint32(_consts[22]))))
	cj = m2
	goto cW
cU:
	m.StepsLeft = b - 1
	m4 = Fn4343(m, bc)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		hd = bc
		he = 0
		goto D
	}
	g8 = m4
	goto cV
cX:
	g9 = 0
	m.StepsLeft = b - 1
	m7 = Fn5042(m, V, cj, g9, g9)
	a = m.M
	b = m.StepsLeft
	ha = 1
	m8 = m.G1
	if m8 == ha {
		hd = cj
		he = ha
		goto D
	}
	al = m7
	goto cY
cZ:
	em = 2
	if al == 10 {
		aP = em
		goto c
	}
	if al&1 != 0 {
		goto c2
	}
	if al == 0 {
		aP = em
		goto c
	}
	if al&2 != 0 {
		aP = em
		goto c
	}
	na = *(*int32)(unsafe.Add(a, uint32(al)))
	if na&31 != 10 {
		goto c3
	}
	hb = al
c4:
	hc = hb
	goto c0
c2:
	en = al
	goto l
c3:
	hb = 2
	goto c4
c1:
	en = aP
	goto l
aR:
	ck = bb
	goto aS
aT:
	if ck != 0 {
		hn = ck
		bd = ba
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	cl = base.B2i32(P&1 == 0)
	goto aU
aV:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(e == 2) != 0 {
		goto c5
	}
	hh = ba
c6:
	aA = hh
	goto aW
c5:
	m.StepsLeft = b - 1
	nq = Fn2657(m, P)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		g = w
		h = f
		i = d
		j = cl
		k = P
		l = t
		n = ba
		o = aj
		p = ak
		q = U
		r = O
		s = 2
		goto a
	}
	hh = nq
	goto c6
aX:
	eo = aA & 503316480
	if eo != 335544320 {
		goto c7
	}
	cm = 3
m:
	hi = int32(uint32(aA)>>5) & 128
	hj = int32(uint32(aA) >> 4)
	hk = hi | (hj&2048 | aA<<6&64)
	hl = hk | hj&1024
	hm = cm | hl
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hm
	cI = hm
	aT = hl
	I = aA
	J = hk
	x = hi
	u = U
	y = O
	goto h
c7:
	if eo == 268435456 {
		cm = 2
		goto m
	}
	if eo != 67108864 {
		cm = 0
		goto m
	}
	cm = 1
	goto m
aZ:
	cn = hn
	goto a0
a1:
	ep = 0
	nv = m.G1
	if nv == 2 {
		goto c8
	}
	co = cn
	hp = ep
c9:
	nC = m.G1
	if nC == 2 {
		goto da
	}
	hq = ep
db:
	nJ = m.G1
	if nJ == 0 {
		goto dc
	}
	aB = hp
	hs = ep
dd:
	nK = m.G1
	if nK == 0 {
		goto de
	}
df:
	nM = m.G1
	ht = 0
	if base.B2i32(nM == ht)|base.B2i32(hq == ht) != 0 {
		goto dg
	}
	eq = aB
dh:
	nP = m.G1
	if nP == 0 {
		goto di
	}
dj:
	hu = eq
dk:
	nQ = m.G1
	if nQ == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	n0 = m.G1
	if n0 == 1 {
		g = w
		h = f
		i = d
		j = cn
		k = P
		l = t
		n = bd
		o = aj
		p = ak
		q = U
		r = O
		s = 3
		goto a
	}
	hx = hw
	goto a2
c8:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 8
	nz = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, uint32(ho)))
	nB = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	co = nA
	hp = nB
	goto c9
dm:
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = 0
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 4
	nW = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = co
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = aB
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 8
	hw = 0
	goto E
da:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 4
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	hq = nI
	goto db
dc:
	hr = *(*int32)(unsafe.Add(a, uint32(co)))
	aB = hr
	hs = base.B2i32(hr == 0)
	goto dd
de:
	if hs != 0 {
		goto F
	}
	if aB&3 != 0 {
		goto F
	}
	nL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if nL&31 == 5 {
		hu = aB
		goto dk
	}
F:
	goto df
dg:
	m.StepsLeft = b - 1
	nN = Fn2845(m, aB, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		goto dm
	}
	eq = nN
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(co))) = eq
	goto dj
dl:
	hw = hu
	goto E
a3:
	cp = hx
	goto a4
a5:
	cq = 0
	n3 = m.G1
	if n3 == 2 {
		goto dn
	}
	be = cp
	hy = cq
	hz = cq
do:
	ob = m.G1
	if ob == 2 {
		goto dp
	}
	bf = cq
dq:
	oi = m.G1
	if oi == 0 {
		goto dr
	}
	aC = hy
	hC = cq
	bg = hz
ds:
	ok = m.G1
	if ok == 0 {
		goto dt
	}
du:
	om = m.G1
	hD = 0
	if base.B2i32(om == hD)|base.B2i32(bf == hD) != 0 {
		goto dv
	}
	es = aC
dw:
	op = m.G1
	if op == 0 {
		goto dx
	}
dy:
	cr = es
dz:
	oq = m.G1
	if oq != 0 {
		goto dA
	}
	bh = bg + 12
dB:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(bf == 1) != 0 {
		goto dC
	}
	cs = cr
dD:
	ou = m.G1
	if ou == 0 {
		goto dE
	}
	ct = cs
dF:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(bf == 2) != 0 {
		goto dG
	}
dH:
	oy = m.G1
	if oy == 0 {
		goto dI
	}
	et = ct
dJ:
	oz = m.G1
	if oz == 0 {
		goto dK
	}
	eu = et
dL:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(bf == 3) != 0 {
		goto dM
	}
dN:
	oC = m.G1
	if oC == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oM = m.G1
	if oM == 1 {
		g = w
		h = f
		i = d
		j = cp
		k = P
		l = t
		n = bd
		o = aj
		p = ak
		q = U
		r = O
		s = 4
		goto a
	}
	bi = hG
	goto a6
dn:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 12
	n7 = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(n7)))
	n8 = *(*int32)(unsafe.Add(a, uint32(er)))
	n9 = *(*int32)(unsafe.Add(a, uint32(er)+4))
	oa = *(*int32)(unsafe.Add(a, uint32(er)+8))
	be = n8
	hy = n9
	hz = oa
	goto do
d:
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = cw
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 4
	oI = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = cu
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = bg
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 12
	hG = 0
	goto G
dp:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 4
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	bf = oh
	goto dq
dr:
	oj = m.G0
	hA = oj - 16
	m.G0 = hA
	hB = *(*int32)(unsafe.Add(a, uint32(be)))
	aC = hB
	hC = base.B2i32(hB == 0)
	bg = hA
	goto ds
dt:
	if hC != 0 {
		goto H
	}
	if aC&3 != 0 {
		goto H
	}
	ol = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ol&31 == 5 {
		cr = aC
		goto dz
	}
H:
	goto du
dv:
	m.StepsLeft = b - 1
	on = Fn2845(m, aC, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		cu = be
		cv = aC
		cw = 0
		goto d
	}
	es = on
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(be))) = es
	goto dy
dA:
	bh = be
	goto dB
dC:
	m.StepsLeft = b - 1
	os = Fn4059(m, cr, bh)
	a = m.M
	b = m.StepsLeft
	hE = 1
	ot = m.G1
	if ot == hE {
		cu = bh
		cv = cr
		cw = hE
		goto d
	}
	cs = os
	goto dD
dE:
	if cs != 0 {
		et = cs
		goto dJ
	}
	hF = *(*int32)(unsafe.Add(a, _consts[6]))
	ov = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if ov != 0 {
		eu = hF
		goto dL
	}
	ct = hF
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn1016(m, ct, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		cu = bh
		cv = ct
		cw = 2
		goto d
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	m.G0 = bg + 16
	hG = et
	goto G
dM:
	m.StepsLeft = b - 1
	Fn1016(m, eu, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		cu = bh
		cv = eu
		cw = 3
		goto d
	}
	goto dN
dO:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.StepsLeft = b - 1
	oO = Fn1930(m, bi)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		g = w
		h = f
		i = d
		j = bi
		k = P
		l = t
		n = bd
		o = aj
		p = ak
		q = U
		r = O
		s = 5
		goto a
	}
	am = oO
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	oR = *(*int32)(unsafe.Add(a, uint32(am&3<<2)+uint32(_consts[23])))
	hH = am << 5 & 4096
	hI = am << 4
	hJ = 58
	m.StepsLeft = b - 1
	hK = Fn6040(m, bi, hJ)
	a = m.M
	b = m.StepsLeft
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	if oS == hJ {
		goto dP
	}
	ew = 0
dQ:
	cx = ew
	aQ = oR | (hH | (hI&32768 | int32(uint32(am)>>6)&1) | hI&16384)
	bj = base.B2i32(ew == 0)
	cy = hH
	goto ba
dP:
	ew = hK
	goto dQ
bb:
	if bj != 0 {
		hT = cx
		bp = am
		ez = bj
		hU = cy
		eA = U
		eB = O
		goto bj
	}
	hL = 1
	oU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = cx + hL
	cz = oU
	bk = hL
	goto bc
bd:
	hM = 0
	oW = m.G1
	if oW == 2 {
		goto dR
	}
	cA = cz
	hO = hM
dS:
	o3 = m.G1
	if o3 != 0 {
		goto dT
	}
	cB = 0
dU:
	o4 = m.G1
	o5 = m.G1
	if o5 == 2 {
		goto dV
	}
	hP = hM
dW:
	if base.B2i32(o4 == 0)|base.B2i32(hP == 0) != 0 {
		goto dX
	}
	ex = cA
dY:
	pe = m.G1
	if pe == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pq = m.G1
	if pq == 1 {
		g = w
		h = f
		i = d
		j = aR
		k = cz
		l = t
		n = aQ
		o = bj
		p = cy
		q = bk
		r = O
		s = 6
		goto a
	}
	bl = hS
	goto be
d0:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = 0
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = cA
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = cB
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 8
	hS = 0
	goto I
dR:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 8
	o0 = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(o0)))
	o1 = *(*int32)(unsafe.Add(a, uint32(hN)))
	o2 = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	cA = o1
	hO = o2
	goto dS
dT:
	cB = hO
	goto dU
dV:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 4
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	hP = pb
	goto dW
dX:
	m.StepsLeft = b - 1
	pc = Fn604(m, cA)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		goto d0
	}
	ex = pc
	goto dY
dZ:
	if ex < 0 {
		ey = cB
		goto J
	}
	hQ = ex & 16777215
	pf = *(*int32)(unsafe.Add(a, _consts[17]))
	if pf <= hQ {
		ey = cB
		goto J
	}
	pg = *(*int32)(unsafe.Add(a, uint32(hQ*12)+uint32(_consts[18])))
	ey = pg
J:
	hS = ey
	goto I
bf:
	bm = c + 20
	bn = c + 16
	bo = c + 24
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn1931(m, aR, bl, bm, bn, bo)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		g = w
		h = f
		i = d
		j = aR
		k = bl
		l = t
		n = aQ
		o = bm
		p = bn
		q = bk
		r = bo
		s = 7
		goto a
	}
	goto bi
bk:
	hV = bp & 4
	cC = base.B2i32(hV == 0)
	cD = hV
	goto bl
bm:
	px = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = px
	goto bp
bn:
	eC = 0
	pz = m.G1
	if pz == 2 {
		goto d1
	}
	hX = eC
	hY = eC
d2:
	pG = m.G1
	if pG == 2 {
		goto d3
	}
	hZ = eC
d4:
	pN = m.G1
	if pN == 0 {
		goto d5
	}
	cE = hY
d6:
	pP = m.G1
	if pP == 0 {
		goto d7
	}
	eF = hX
	bq = cE
d8:
	pS = m.G1
	h1 = 0
	if base.B2i32(pS == h1)|base.B2i32(hZ == h1) != 0 {
		goto d9
	}
	eG = eF
ea:
	pV = m.G1
	if pV == 0 {
		goto eb
	}
	h3 = bq
ec:
	cF = h3
n:
	pY = m.G1
	if pY == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	p8 = m.G1
	if p8 == 1 {
		g = w
		h = f
		i = d
		j = cC
		k = bp
		l = t
		n = aQ
		o = ez
		p = cD
		q = eA
		r = eB
		s = 8
		goto a
	}
	h5 = eH
	goto bo
d1:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 8
	pD = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(hW)))
	pF = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = pF
	hY = pE
	goto d2
ee:
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = 0
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 4
	p4 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = bq
	*(*int32)(unsafe.Add(a, uint32(h4)+4)) = eF
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 8
	eH = 0
	goto o
d3:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	hZ = pM
	goto d4
d5:
	pO = *(*int32)(unsafe.Add(a, _consts[15]))
	cE = pO
	goto d6
d7:
	if cE != 0 {
		cF = cE
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, _consts[16]))
	if !(0 <= eD) {
		eF = eD
		bq = 0
		goto d8
	}
	h0 = eD & 16777215
	pQ = *(*int32)(unsafe.Add(a, _consts[17]))
	if h0 < pQ {
		goto ef
	}
	eE = 0
eg:
	*(*int32)(unsafe.Add(a, _consts[15])) = eE
	eH = eE
	goto o
ef:
	pR = *(*int32)(unsafe.Add(a, uint32(h0*12)+uint32(_consts[18])))
	eE = pR
	goto eg
d9:
	m.StepsLeft = b - 1
	pT = Fn642(m)
	a = m.M
	b = m.StepsLeft
	pU = m.G1
	if pU == 1 {
		goto ee
	}
	eG = pT
	goto ea
eb:
	if eG < 0 {
		cF = bq
		goto n
	}
	h2 = eG & 16777215
	pW = *(*int32)(unsafe.Add(a, _consts[17]))
	if pW <= h2 {
		cF = bq
		goto n
	}
	pX = *(*int32)(unsafe.Add(a, uint32(h2*12)+uint32(_consts[18])))
	h3 = pX
	goto ec
ed:
	eH = cF
	goto o
bq:
	qa = *(*int32)(unsafe.Add(a, _consts[19]))
	if ac == qa {
		goto eh
	}
	eI = *(*int32)(unsafe.Add(a, _consts[20]))
	if eI != 0 {
		eK = eI
		goto K
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[21]))
	if h6 < 0 {
		eK = eI
		goto K
	}
	h7 = h6 & 16777215
	qb = *(*int32)(unsafe.Add(a, _consts[17]))
	if h7 < qb {
		goto ei
	}
	eJ = 0
ej:
	*(*int32)(unsafe.Add(a, _consts[20])) = eJ
	eK = eJ
K:
	aS = eK
ek:
	switch aS {
	case 0, 2:
		goto L
	default:
	}
	if bp&1048576 != 0 {
		cG = aS
		cH = ac
		goto M
	}
	if ac == aS {
		goto L
	}
	cG = aS
	cH = ac
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cG
	ia = cH
	ib = cG
	goto br
L:
	if ac == aS {
		goto el
	}
	h8 = 0
em:
	if cD != 0 {
		goto en
	}
	h9 = h8
eo:
	cG = h9
	cH = 0
	goto M
eh:
	aS = 0
	goto ek
ei:
	qc = *(*int32)(unsafe.Add(a, uint32(h7*12)+uint32(_consts[18])))
	eJ = qc
	goto ej
el:
	h8 = ac
	goto em
en:
	h9 = ac
	goto eo
bs:
	eL = cI
	goto bt
bu:
	if eL != 0 {
		cM = base.B2i32(t&1 == 0)
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ic = base.B2i32(an&5 == 1)
	if an&5 == 1 {
		goto ep
	}
	cJ = 0
eq:
	id = base.B2i32(an&4 == 0)
	if an&4 == 0 {
		a6 = w
		dN = id
		dO = an
		b4 = ic
		aK = cJ
		dP = t
		a7 = I
		b5 = J
		goto i
	}
	if u != 0 {
		a6 = w
		dN = id
		dO = an
		b4 = ic
		aK = cJ
		dP = t
		a7 = I
		b5 = J
		goto i
	}
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	qf = base.B2i32(W != W)
	if W != W {
		goto er
	}
	aU = 0
es:
	switch aU {
	case 0, 2:
		ik = qf
		goto N
	default:
	}
	ih = 0
	ii = base.B2i32(an&1048576 == ih)
	if ii == ih {
		eP = ii
		cK = aU
		cL = W
		goto O
	}
	ij = base.B2i32(W == aU)
	if W == aU {
		ik = ij
		goto N
	}
	eP = ij
	cK = aU
	cL = W
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cK
	a6 = w
	dN = eP
	dO = cL
	b4 = W
	aK = cJ
	dP = cK
	a7 = I
	b5 = J
	goto i
ep:
	cJ = int32(uint32(an)>>4) & 256
	goto eq
N:
	eP = ik
	cK = W
	cL = 0
	goto O
er:
	eM = *(*int32)(unsafe.Add(a, _consts[20]))
	if eM != 0 {
		eO = eM
		goto P
	}
	ie = *(*int32)(unsafe.Add(a, _consts[21]))
	if ie < 0 {
		eO = eM
		goto P
	}
	ig = ie & 16777215
	qg = *(*int32)(unsafe.Add(a, _consts[17]))
	if ig < qg {
		goto et
	}
	eN = 0
eu:
	*(*int32)(unsafe.Add(a, _consts[20])) = eN
	eO = eN
P:
	aU = eO
	goto es
et:
	qh = *(*int32)(unsafe.Add(a, uint32(ig*12)+uint32(_consts[18])))
	eN = qh
	goto eu
bw:
	if cM != 0 {
		N = w
		eR = cM
		cP = aT
		goto z
	}
	qj = *(*int32)(unsafe.Add(a, _consts[24]))
	cN = qj
	goto bx
by:
	m.StepsLeft = b - 1
	ql = Fn1647(m, d, cN)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		g = w
		h = f
		i = d
		j = cN
		k = aT
		l = t
		n = I
		o = J
		p = x
		q = u
		r = y
		s = 9
		goto a
	}
	aD = ql
	goto bz
bA:
	qo = base.B2i32(aD == 2)
	if aD == 2 {
		N = w
		eR = qo
		cP = aD
		goto z
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+28))
	im = base.B2i32(il == 2)
	if il == 2 {
		ln = w
		lo = f
		lp = d
		lq = im
		gD = aD
		lr = I
		ls = J
		goto cm
	}
	qp = *(*int32)(unsafe.Add(a, _consts[6]))
	cO = qp
	eQ = im
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn1016(m, cO, 16852038, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		g = cO
		h = f
		i = d
		j = eQ
		k = aD
		l = t
		n = I
		o = J
		p = x
		q = u
		r = y
		s = 10
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	qu = *(*int32)(unsafe.Add(a, _consts[25]))
	cQ = qu
	goto bG
bH:
	m.StepsLeft = b - 1
	qw = Fn1647(m, d, cQ)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		g = N
		h = f
		i = d
		j = cQ
		k = cP
		l = t
		n = I
		o = J
		p = x
		q = u
		r = y
		s = 11
		goto a
	}
	aV = qw
	goto bI
bJ:
	br = cQ
	goto bK
bL:
	in = qy
	goto bM
bN:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(e == 12) != 0 {
		goto ev
	}
	aW = aV
ew:
	iv = 1
	rd = m.G1
	if rd != 0 {
		goto ex
	}
	cS = base.B2i32(aW&iv == 0)
ey:
	re = m.G1
	if cS|re == 0 {
		cT = aW >> (uint(iv) % 32)
		goto ez
	}
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(e == 13) != 0 {
		goto eA
	}
	iw = aW
eB:
	cT = iw
ez:
	ri = m.G1
	if ri == 0 {
		goto eC
	}
	cU = cS
	ad = I
eD:
	rj = m.G1
	if rj|cU == 0 {
		goto eE
	}
	rk = m.G1
	if base.B2i32(rk == 0)|base.B2i32(e == 14) != 0 {
		goto eF
	}
	iM = cT
eG:
	iN = cU
	e4 = iM
eH:
	rW = m.G1
	if rW == 0 {
		goto eI
	}
	iS = iN
	iT = e4
	iU = t
	iV = J
eJ:
	iW = iS
	e6 = iT
	bu = iU
	ap = ad
	bv = iV
	goto bO
ev:
	eS = 0
	qB = m.G1
	if qB == 2 {
		goto eK
	}
	X = aV
	io = eS
	ip = eS
eL:
	qJ = m.G1
	if qJ == 2 {
		goto eM
	}
	eU = eS
eN:
	qQ = m.G1
	if qQ == 0 {
		goto eO
	}
	eV = io
	eW = ip
eP:
	qU = m.G1
	ir = 0
	if base.B2i32(qU == ir)|base.B2i32(eU == ir) != 0 {
		goto eQ
	}
	ao = eV
eR:
	qX = m.G1
	if qX == 0 {
		goto eS
	}
eT:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(eU == 1) != 0 {
		goto eU
	}
eV:
	q2 = m.G1
	if q2 == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	rc = m.G1
	if rc == 1 {
		g = N
		h = f
		i = d
		j = br
		k = aV
		l = t
		n = I
		o = J
		p = x
		q = u
		r = y
		s = 12
		goto a
	}
	aW = cR
	goto ew
eK:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 12
	qF = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(qF)))
	qG = *(*int32)(unsafe.Add(a, uint32(eT)))
	qH = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	qI = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	X = qG
	io = qI
	ip = qH
	goto eL
Q:
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = iu
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 + 4
	q8 = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = X
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = it
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = eW
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 12
	cR = 0
	goto e
eM:
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM - 4
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	eU = qP
	goto eN
eO:
	if X&1 != 0 {
		goto eX
	}
	if X == 0 {
		goto p
	}
	if X&2 != 0 {
		goto p
	}
	qR = *(*int32)(unsafe.Add(a, uint32(X)))
	if qR&31 != 10 {
		goto p
	}
	cR = X
	goto e
eX:
	cR = X
	goto e
p:
	qS = *(*int32)(unsafe.Add(a, _consts[1]))
	iq = qS + 8
	qT = *(*int32)(unsafe.Add(a, uint32(iq)))
	eV = iq
	eW = qT
	goto eP
eQ:
	m.StepsLeft = b - 1
	qV = Fn2843(m, X, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		it = eV
		iu = 0
		goto Q
	}
	ao = qV
	goto eR
eS:
	if ao&1 == 0 {
		goto eY
	}
eZ:
	qZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(qZ+8))) = eW
	cR = ao
	goto e
q:
	goto eT
eY:
	if ao == 0 {
		goto q
	}
	if ao&2 != 0 {
		goto q
	}
	qY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if qY&31 != 10 {
		goto q
	}
	goto eZ
eU:
	m.StepsLeft = b - 1
	Fn2844(m, X, 16811085, 16784433, ao)
	a = m.M
	b = m.StepsLeft
	is = 1
	q1 = m.G1
	if q1 == is {
		it = ao
		iu = is
		goto Q
	}
	goto eV
eW:
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	cS = br
	goto ey
eA:
	m.StepsLeft = b - 1
	rg = Fn2657(m, aW)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		g = N
		h = f
		i = d
		j = cS
		k = aW
		l = t
		n = I
		o = J
		p = x
		q = u
		r = y
		s = 13
		goto a
	}
	iw = rg
	goto eB
eC:
	ix = cT | I
	cU = base.B2i32(ix+1073741824 < 0)
	ad = ix
	goto eD
eE:
	iy = 1
	iz = ad << (uint(iy) % 32)
	iN = iz
	e4 = iz | iy
	goto eH
eF:
	eY = 0
	rl = m.G1
	if rl == 2 {
		goto e0
	}
	bs = ad
	iA = eY
	iB = eY
e1:
	rt = m.G1
	if rt == 2 {
		goto e2
	}
	e0 = eY
e3:
	rA = m.G1
	if rA == 0 {
		goto e4
	}
	cV = iA
	e1 = iB
e5:
	rD = m.G1
	iC = 0
	if base.B2i32(rD == iC)|base.B2i32(e0 == iC) != 0 {
		goto e6
	}
	Q = cV
e7:
	rG = m.G1
	if rG == 0 {
		goto e8
	}
e9:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(e0 == 1) != 0 {
		goto fa
	}
fb:
	rK = m.G1
	if rK == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	rV = m.G1
	if rV == 1 {
		g = N
		h = f
		i = d
		j = cU
		k = cT
		l = t
		n = ad
		o = J
		p = x
		q = u
		r = y
		s = 14
		goto a
	}
	iM = iL
	goto eG
e0:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 12
	rp = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(rp)))
	rq = *(*int32)(unsafe.Add(a, uint32(eZ)))
	rr = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	rs = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	bs = rq
	iA = rs
	iB = rr
	goto e1
S:
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = iK
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ + 4
	rR = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bs
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = iJ
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = e1
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU + 12
	iL = 0
	goto R
e2:
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw - 4
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	e0 = rz
	goto e3
e4:
	rB = *(*int32)(unsafe.Add(a, _consts[2]))
	rC = *(*int32)(unsafe.Add(a, _consts[1]))
	cV = rC
	e1 = rB
	goto e5
e6:
	m.StepsLeft = b - 1
	rE = Fn1440(m, cV, e1, 10, 20)
	a = m.M
	b = m.StepsLeft
	rF = m.G1
	if rF == 1 {
		iJ = cV
		iK = 0
		goto S
	}
	Q = rE
	goto e7
e8:
	rH = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = rH&-253953 | 57344
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn4765(m, Q)
	a = m.M
	b = m.StepsLeft
	iD = 1
	rJ = m.G1
	if rJ == iD {
		iJ = Q
		iK = iD
		goto S
	}
	goto fb
fc:
	iE = bs >> 31
	iF = iE ^ bs - iE
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if e2&16384 != 0 {
		goto fd
	}
	rL = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = iF
	iH = e2
	iI = 1
fe:
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = iI
	if bs < 0 {
		goto ff
	}
fg:
	iL = Q
	goto R
fd:
	iG = e2&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(Q))) = iG
	iH = iG
	iI = iF
	goto fe
ff:
	*(*int32)(unsafe.Add(a, uint32(Q))) = iH & -8193
	goto fg
eI:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e4
	e5 = ad & 503316480
	if e5 != 335544320 {
		goto fh
	}
	bt = 3
r:
	iO = int32(uint32(ad)>>5) & 128
	iP = int32(uint32(ad) >> 4)
	iQ = iP & 1024
	iR = bt | (iO | (iP&2048 | ad<<6&64) | iQ)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iR
	iS = iR
	iT = bt
	iU = iQ
	iV = iO
	goto eJ
fh:
	if e5 == 268435456 {
		bt = 2
		goto r
	}
	if e5 != 67108864 {
		bt = 0
		goto r
	}
	bt = 1
	goto r
bP:
	cW = iW
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn1933(m, d, cW)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		g = N
		h = f
		i = d
		j = cW
		k = e6
		l = bu
		n = ap
		o = bv
		p = x
		q = u
		r = y
		s = 15
		goto a
	}
	goto bS
bT:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e7&4 == 0 {
		fb = bu
		fc = bv
		goto T
	}
	if u != 0 {
		fb = bu
		fc = bv
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, _consts[19]))
	if aX == aX {
		goto fi
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e8 != 0 {
		fa = e8
		goto U
	}
	iX = *(*int32)(unsafe.Add(a, _consts[21]))
	if iX < 0 {
		fa = e8
		goto U
	}
	iY = iX & 16777215
	r1 = *(*int32)(unsafe.Add(a, _consts[17]))
	if iY < r1 {
		goto fj
	}
	e9 = 0
fk:
	*(*int32)(unsafe.Add(a, _consts[20])) = e9
	fa = e9
U:
	bw = fa
fl:
	switch bw {
	case 0, 2:
		goto V
	default:
	}
	if e7&1048576 != 0 {
		cX = bw
		cY = aX
		goto W
	}
	if aX == bw {
		goto V
	}
	cX = bw
	cY = aX
W:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cX
	fb = cX
	fc = cY
T:
	r3 = *(*int32)(unsafe.Add(a, _consts[26]))
	cZ = r3
	Y = e7
	fd = fb
	aE = fc
	goto bU
V:
	cX = aX
	cY = 0
	goto W
fi:
	bw = 0
	goto fl
fj:
	r2 = *(*int32)(unsafe.Add(a, uint32(iY*12)+uint32(_consts[18])))
	e9 = r2
	goto fk
bV:
	m.StepsLeft = b - 1
	r5 = Fn1647(m, d, cZ)
	a = m.M
	b = m.StepsLeft
	r6 = m.G1
	if r6 == 1 {
		g = N
		h = f
		i = d
		j = cZ
		k = Y
		l = fd
		n = ap
		o = aE
		p = x
		q = u
		r = y
		s = 16
		goto a
	}
	bx = r5
	goto bW
bX:
	if f == 0 {
		goto X
	}
	if bx == 2 {
		goto X
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(f)))
	r8 = base.B2i32(iZ != 2)
	if iZ != 2 {
		lk = N
		gq = f
		gr = d
		gs = r8
		gt = Y
		gu = bx
		gv = ap
		gw = aE
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
X:
	c0 = c + 20
	by = c + 16
	bz = c + 24
	goto bY
bZ:
	aF = 0
	sa = m.G1
	if sa == 2 {
		goto fm
	}
	ae = d
	fe = aF
	i0 = aF
	aY = bz
	i1 = aF
	i2 = aF
	c1 = aF
	bA = c0
	bB = by
	af = aF
fn:
	sp = m.G1
	if sp == 2 {
		goto fo
	}
	v = aF
fp:
	sw = m.G1
	if sw == 0 {
		goto fq
	}
	ff = i1
	R = i2
fr:
	sy = m.G1
	if sy == 0 {
		goto fs
	}
	c2 = i0
	aZ = ff
ft:
	sA = m.G1
	i5 = 0
	if base.B2i32(sA == i5)|base.B2i32(v == i5) != 0 {
		goto fu
	}
	S = c2
fv:
	sD = m.G1
	if sD == 0 {
		goto fw
	}
	c3 = fe
fx:
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(v == 1) != 0 {
		goto fy
	}
	bC = c3
fz:
	sI = m.G1
	if sI == 0 {
		goto fA
	}
	c4 = c1
fB:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(v == 2) != 0 {
		goto fC
	}
	K = ae
fD:
	sN = m.G1
	if sN != 0 {
		goto fE
	}
	c5 = bC - 2
fF:
	sO = m.G1
	if sO == 0 {
		goto fG
	}
	aG = bC
	c7 = aY
	aq = aZ
	bD = c5
fH:
	sP = m.G1
	if sP == 0 {
		goto fI
	}
	a0 = c7
fJ:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(v == 3) != 0 {
		goto fK
	}
	ar = af
fL:
	sW = m.G1
	if sW != 0 {
		goto fM
	}
	a1 = base.B2i32(ar < 0)
fN:
	sX = m.G1
	if sX == 0 {
		goto fO
	}
	c8 = S
fP:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(v == 4) != 0 {
		goto fQ
	}
	jr = c8
fR:
	fn = jr
fS:
	ty = m.G1
	if ty == 0 {
		goto fT
	}
	da = fn
fU:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(v == 5) != 0 {
		goto fV
	}
fW:
	ui = m.G1
	if ui == 0 {
		jD = da
		fB = a0
		at = a1
		au = ar
		goto fX
	}
	fx = da
	fy = a0
	fz = a1
	fA = ar
Y:
	uj = m.G1
	if uj != 0 {
		goto fY
	}
	jC = 0
fZ:
	jD = fx
	fB = jC
	at = fz
	au = fA
fX:
	uk = m.G1
	if uk != 0 {
		goto f0
	}
	de = 0
f1:
	ul = m.G1
	if ul == 0 {
		goto f2
	}
	fC = fB
f3:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(v == 6) != 0 {
		goto f4
	}
	jE = de
f5:
	av = jE
	bI = fC
f6:
	up = m.G1
	if up == 0 {
		goto f7
	}
	bJ = aG
	aw = aq
f8:
	uq = m.G1
	if uq == 0 {
		goto f9
	}
ga:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(v == 7) != 0 {
		goto gb
	}
	a2 = bJ
gc:
	uV = m.G1
	if uV == 0 {
		goto gd
	}
	dg = bI
ge:
	uW = m.G1
	if uW == 0 {
		goto gf
	}
	dh = dg
gg:
	uX = m.G1
	if base.B2i32(uX == 0)|base.B2i32(v == 8) != 0 {
		goto gh
	}
	a3 = a2
gi:
	vI = m.G1
	if vI == 0 {
		goto gj
	}
	bO = a3
	bP = dh
s:
	vK = m.G1
	if base.B2i32(vK == 0)|base.B2i32(v == 9) != 0 {
		goto gk
	}
	jU = bO
gl:
	a4 = jU
	dp = bP
Z:
	vN = m.G1
	if vN == 0 {
		goto gm
	}
	ax = a4
	aa = av
	ag = dp
	bQ = aw
	ay = at
	az = au
gn:
	vO = m.G1
	if vO == 0 {
		goto gp
	}
	fJ = K
gq:
	vP = m.G1
	if base.B2i32(vP == 0)|base.B2i32(v == 10) != 0 {
		goto gr
	}
	dr = fJ
gs:
	wj = m.G1
	if wj == 0 {
		goto gt
	}
	ds = dr
gu:
	wk = m.G1
	if wk == 0 {
		goto gv
	}
	dt = ds
gw:
	wl = m.G1
	if base.B2i32(wl == 0)|base.B2i32(v == 11) != 0 {
		goto gx
	}
	bV = bQ
gy:
	w6 = m.G1
	if w6 == 0 {
		goto gz
	}
	dB = dt
gA:
	w8 = m.G1
	if base.B2i32(w8 == 0)|base.B2i32(v == 12) != 0 {
		goto gB
	}
	bW = dB
gC:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(v == 13) != 0 {
		goto gD
	}
gE:
	xG = m.G1
	if xG == 0 {
		gd = bW
		goto aa
	}
	fR = bW
	dE = bV
gF:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(v == 14) != 0 {
		goto gG
	}
	bX = aa
gH:
	xK = m.G1
	xL = m.G1
	if xL != 0 {
		goto gI
	}
	bY = bX
gJ:
	if bY != 0 {
		goto gK
	}
	ki = 1
gL:
	if ki != 0 {
		goto gM
	}
	ah = bY
gN:
	yn = m.G1
	if yn == 0 {
		goto gO
	}
	kz = ah
	kA = ax
	kB = bX
	f1 = ag
	kC = dE
	kD = ay
	kE = az
gP:
	yr = m.G1
	if yr == 0 {
		goto gQ
	}
	kF = kz
gR:
	b1 = kF
	kG = kA
	dH = kB
	kH = f1
	kI = kC
	kJ = kD
	kK = kE
gS:
	ys = m.G1
	yt = m.G1
	if yt != 0 {
		goto gT
	}
	b2 = dH
gU:
	if b2 != 0 {
		goto gV
	}
	kL = 1
gW:
	if kL != 0 {
		goto gX
	}
	aJ = b2
gY:
	y5 = m.G1
	if y5 == 0 {
		goto gZ
	}
	k1 = b1
g0:
	gd = k1
aa:
	y9 = m.G1
	if y9 != 0 {
		goto g1
	}
	k2 = 1
g2:
	dK = k2
t:
	za = m.G1
	if za == 0 {
		goto g3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	zk = m.G1
	if zk == 1 {
		g = N
		h = c0
		i = d
		j = by
		k = Y
		l = bz
		n = ap
		o = aE
		p = x
		q = u
		r = y
		s = 17
		goto a
	}
	ge = k3
	goto b0
fm:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 40
	se = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(se)))
	sf = *(*int32)(unsafe.Add(a, uint32(Z)))
	sg = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	sh = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	si = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	sj = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	sk = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	sl = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	sm = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	sn = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	so = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ae = sf
	fe = so
	i0 = si
	aY = sh
	i1 = sj
	i2 = sk
	c1 = sl
	bA = sn
	bB = sg
	af = sm
	goto fn
b:
	zb = m.G2
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	*(*int32)(unsafe.Add(a, uint32(zc))) = G
	zd = m.G2
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(zd))) = zf + 4
	zg = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = F
	zh = m.G2
	zi = m.G2
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = zj + 40
	k3 = 0
	goto ab
fo:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 4
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	v = sv
	goto fp
fq:
	sx = m.G0
	i3 = sx - 16
	m.G0 = i3
	ff = base.B2i32(ae != 2)
	R = i3
	goto fr
fs:
	i4 = 0
	if ff == i4 {
		dK = i4
		goto t
	}
	sz = *(*int32)(unsafe.Add(a, _consts[27]))
	c2 = sz
	aZ = 0
	goto ft
fu:
	m.StepsLeft = b - 1
	sB = Fn1648(m, ae, c2, 2)
	a = m.M
	b = m.StepsLeft
	sC = m.G1
	if sC == 1 {
		z = ae
		A = fe
		B = c2
		C = aY
		D = aZ
		E = c1
		F = af
		G = 0
		goto b
	}
	S = sB
	goto fv
fw:
	sE = *(*int32)(unsafe.Add(a, _consts[28]))
	c3 = sE
	goto fx
fy:
	m.StepsLeft = b - 1
	sG = Fn1648(m, ae, c3, 10)
	a = m.M
	b = m.StepsLeft
	i6 = 1
	sH = m.G1
	if sH == i6 {
		z = ae
		A = c3
		B = S
		C = aY
		D = aZ
		E = c1
		F = af
		G = i6
		goto b
	}
	bC = sG
	goto fz
fA:
	sJ = *(*int32)(unsafe.Add(a, _consts[29]))
	c4 = sJ
	goto fB
fC:
	m.StepsLeft = b - 1
	sL = Fn1648(m, ae, c4, 10)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		z = ae
		A = bC
		B = S
		C = aY
		D = aZ
		E = c4
		F = af
		G = 2
		goto b
	}
	K = sL
	goto fD
fE:
	c5 = c4
	goto fF
fG:
	switch c5 {
	case 0, 8:
		goto g4
	default:
		i9 = bC
		ja = aZ
		jb = c5
	}
g5:
	aG = i9
	c7 = base.B2i32(S == 2)
	aq = ja
	bD = jb
	goto fH
g4:
	i7 = 1
	c6 = 10
	i8 = base.B2i32(K == c6)
	if K == c6 {
		ax = c6
		aa = S
		ag = aY
		bQ = i7
		ay = i8
		az = af
		goto gn
	}
	i9 = c6
	ja = i7
	jb = i8
	goto g5
fI:
	if c7 != 0 {
		fx = S
		fy = c7
		fz = bD
		fA = af
		goto Y
	}
	jc = *(*int32)(unsafe.Add(a, _consts[30]))
	if jc != 0 {
		fg = jc
		goto ac
	}
	jd = 0
	sQ = *(*int32)(unsafe.Add(a, _consts[1]))
	je = *(*int32)(unsafe.Add(a, uint32(sQ+28)))
	if je == jd {
		fg = jd
		goto ac
	}
	sR = *(*int32)(unsafe.Add(a, uint32(je+12)))
	fg = sR
ac:
	jf = *(*int32)(unsafe.Add(a, uint32(fg+196)))
	sS = base.B2i32(jf == 2)
	if jf == 2 {
		fx = S
		fy = sS
		fz = bD
		fA = af
		goto Y
	}
	a0 = 0
	goto fJ
fK:
	m.StepsLeft = b - 1
	sU = Fn602(m, S)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		z = K
		A = aG
		B = S
		C = a0
		D = aq
		E = bD
		F = af
		G = 3
		goto b
	}
	ar = sU
	goto fL
fM:
	a1 = bD
	goto fN
fO:
	if a1 != 0 {
		fn = S
		goto fS
	}
	fh = 0
	if ar < fh {
		fi = fh
		goto ad
	}
	jg = ar & 16777215
	sY = *(*int32)(unsafe.Add(a, _consts[17]))
	if sY <= jg {
		fi = fh
		goto ad
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(jg*12)+uint32(_consts[18])))
	fi = sZ
ad:
	c8 = fi
	goto fP
fQ:
	jh = 0
	s1 = m.G1
	if s1 == 2 {
		goto g6
	}
	c9 = c8
	jj = jh
g7:
	s8 = m.G1
	if s8 == 2 {
		goto g8
	}
	jk = jh
g9:
	tf = m.G1
	if tf == 0 {
		goto ha
	}
	bE = jj
hb:
	th = m.G1
	if th == 0 {
		goto hc
	}
	fl = c9
hd:
	tk = m.G1
	jo = 0
	if base.B2i32(tk == jo)|base.B2i32(jk == jo) != 0 {
		goto he
	}
hf:
	tm = m.G1
	if tm == 0 {
		goto hg
	}
	fm = fl
ae:
	tn = m.G1
	if tn == 0 {
		goto hh
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	tx = m.G1
	if tx == 1 {
		z = K
		A = aG
		B = c8
		C = a0
		D = aq
		E = a1
		F = ar
		G = 4
		goto b
	}
	jr = jq
	goto fR
g6:
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 - 8
	s5 = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(s5)))
	s6 = *(*int32)(unsafe.Add(a, uint32(ji)))
	s7 = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	c9 = s6
	jj = s7
	goto g7
hi:
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = 0
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts + 4
	tt = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = fl
	*(*int32)(unsafe.Add(a, uint32(jp)+4)) = bE
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw + 8
	jq = 0
	goto af
g8:
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb - 4
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	jk = te
	goto g9
ha:
	tg = m.G0
	jl = tg - 16
	m.G0 = jl
	bE = jl
	goto hb
hc:
	if c9 == 0 {
		goto hj
	}
	ti = *(*int32)(unsafe.Add(a, uint32(c9+68)))
	fj = ti & 16777215
	jm = base.B2i32(255 < uint32(fj))
	if jm == 0 {
		goto hk
	}
	jn = jm
hl:
	*(*int32)(unsafe.Add(a, uint32(bE))) = fj
	fl = jn
	goto hd
hj:
	fm = 2
	goto ae
hk:
	tj = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	fk = Fn193(m, tj, fj)
	a = m.M
	b = m.StepsLeft
	if fk != 2 {
		fm = fk
		goto ae
	}
	jn = fk
	goto hl
he:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, bE)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == 1 {
		goto hi
	}
	goto hf
hg:
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	m.G0 = bE + 16
	jq = fm
	goto af
fT:
	*(*int32)(unsafe.Add(a, uint32(R))) = fn
	if aq != 0 {
		goto hm
	}
	fo = 16825376
hn:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = fo
	da = fo
	goto fU
hm:
	fo = 16825503
	goto hn
fV:
	db = 0
	tA = m.G1
	if tA == 2 {
		goto ho
	}
	dc = 16857729
	bG = R
	js = db
	jt = db
	ju = db
hp:
	tK = m.G1
	if tK == 2 {
		goto hq
	}
	fp = db
hr:
	tR = m.G1
	if tR == 0 {
		goto hs
	}
	as = js
	fq = jt
ht:
	tV = m.G1
	if tV == 0 {
		goto hu
	}
	dd = fq
	fr = ju
hv:
	tY = m.G1
	jw = 0
	if base.B2i32(tY == jw)|base.B2i32(fp == jw) != 0 {
		goto hw
	}
	fs = bG
hx:
	t1 = m.G1
	if t1 == 0 {
		goto hy
	}
	ft = dc
	fu = fs
	fv = dd
hz:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(fp == 1) != 0 {
		goto hA
	}
ag:
	t7 = m.G1
	if t7 == 0 {
		goto hB
	}
ah:
	uh = m.G1
	if uh == 1 {
		z = K
		A = aG
		B = da
		C = a0
		D = aq
		E = a1
		F = ar
		G = 5
		goto b
	}
	goto fW
ho:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 20
	tE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tF = *(*int32)(unsafe.Add(a, uint32(bF)))
	tG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	tH = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	tI = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	tJ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	dc = tF
	bG = tJ
	js = tG
	jt = tH
	ju = tI
	goto hp
ai:
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = jB
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc + 4
	ud = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = jy
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = jz
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = jA
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = fr
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug + 20
	goto ah
hq:
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN - 4
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	fp = tQ
	goto hr
hs:
	tS = m.G0
	jv = tS - 16
	m.G0 = jv
	m.StepsLeft = b - 1
	tT = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	as = jv
	fq = base.B2i32(tU == 2)
	goto ht
hu:
	if fq != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bG
	m.StepsLeft = b - 1
	tW = Fn5106(m, as+8)
	a = m.M
	b = m.StepsLeft
	tX = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dd = tW
	fr = tX
	goto hv
hw:
	jx = 0
	m.StepsLeft = b - 1
	tZ = Fn1023(m, jx, dd, fr, dc, bG)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		jy = dc
		jz = bG
		jA = dd
		jB = jx
		goto ai
	}
	fs = tZ
	goto hx
hy:
	t2 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = fs
	t3 = *(*int32)(unsafe.Add(a, _consts[33]))
	ft = t2
	fu = t3
	fv = as + 12
	goto hz
hA:
	fw = 1
	m.StepsLeft = b - 1
	t5 = Fn5004(m, ft, fu, fw, fv)
	a = m.M
	b = m.StepsLeft
	t6 = m.G1
	if t6 == fw {
		jy = ft
		jz = fu
		jA = fv
		jB = fw
		goto ai
	}
	goto ag
hB:
	m.G0 = as + 16
	goto ah
fY:
	jC = fy
	goto fZ
f0:
	de = jD
	goto f1
f2:
	if aq != 0 {
		av = de
		bI = fB
		goto f6
	}
	fC = 1
	goto f3
f4:
	m.StepsLeft = b - 1
	un = Fn608(m, aG)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == 1 {
		z = K
		A = aG
		B = de
		C = fC
		D = aq
		E = at
		F = au
		G = 6
		goto b
	}
	jE = un
	goto f5
f7:
	jF = 2
	bJ = jF
	aw = K - jF
	goto f8
f9:
	switch aw {
	case 0:
		a4 = bJ
		dp = bI
		goto Z
	default:
	case 8:
		kz = K
		kA = bJ
		kB = av
		f1 = bI
		kC = aw
		kD = at
		kE = au
		goto gP
	}
	goto ga
gb:
	us = m.G1
	if us == 2 {
		goto hC
	}
	df = K
hD:
	uz = m.G1
	uA = m.G1
	if uA == 2 {
		goto hE
	}
	jG = 0
hF:
	if base.B2i32(uz == 0)|base.B2i32(jG == 0) != 0 {
		goto hG
	}
	jH = df
hH:
	uJ = m.G1
	if uJ == 0 {
		goto hI
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	uU = m.G1
	if uU == 1 {
		z = K
		A = bJ
		B = av
		C = bI
		D = aw
		E = at
		F = au
		G = 7
		goto b
	}
	a2 = jJ
	goto gc
hC:
	ut = m.G2
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uv - 4
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	df = uy
	goto hD
hJ:
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = 0
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	jI = 4
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO + jI
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = df
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + jI
	jJ = 0
	goto aj
hE:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 4
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	jG = uG
	goto hF
hG:
	m.StepsLeft = b - 1
	uH = Fn2847(m, df, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		goto hJ
	}
	jH = uH
	goto hH
hI:
	jJ = jH
	goto aj
gd:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a2
	dg = base.B2i32(a2 == 2)
	goto ge
gf:
	if dg != 0 {
		bO = a2
		bP = dg
		goto s
	}
	dh = R + 12
	goto gg
gh:
	di = 0
	uY = m.G1
	if uY == 2 {
		goto hK
	}
	bK = dh
	jK = di
	jL = di
hL:
	u6 = m.G1
	if u6 == 2 {
		goto hM
	}
	bL = di
hN:
	vd = m.G1
	if vd == 0 {
		goto hO
	}
	aH = jK
	jO = di
	bM = jL
hP:
	vf = m.G1
	if vf == 0 {
		goto hQ
	}
hR:
	vh = m.G1
	jP = 0
	if base.B2i32(vh == jP)|base.B2i32(bL == jP) != 0 {
		goto hS
	}
	fE = aH
hT:
	vk = m.G1
	if vk == 0 {
		goto hU
	}
hV:
	dj = fE
hW:
	vl = m.G1
	if vl != 0 {
		goto hX
	}
	bN = bM + 12
hY:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(bL == 1) != 0 {
		goto hZ
	}
	dk = dj
h0:
	vp = m.G1
	if vp == 0 {
		goto h1
	}
	dl = dk
h2:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(bL == 2) != 0 {
		goto h3
	}
h4:
	vt = m.G1
	if vt == 0 {
		goto h5
	}
	fF = dl
h6:
	vu = m.G1
	if vu == 0 {
		goto h7
	}
	fG = fF
h8:
	vv = m.G1
	if base.B2i32(vv == 0)|base.B2i32(bL == 3) != 0 {
		goto h9
	}
ia:
	vx = m.G1
	if vx == 0 {
		goto ib
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	vH = m.G1
	if vH == 1 {
		z = K
		A = a2
		B = av
		C = dh
		D = aw
		E = at
		F = au
		G = 8
		goto b
	}
	a3 = jS
	goto gi
hK:
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 - 12
	u2 = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(u2)))
	u3 = *(*int32)(unsafe.Add(a, uint32(fD)))
	u4 = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	u5 = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	bK = u3
	jK = u4
	jL = u5
	goto hL
f:
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = do
	vA = m.G2
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = vC + 4
	vD = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = dm
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(fH)+8)) = bM
	vE = m.G2
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vG + 12
	jS = 0
	goto ak
hM:
	u7 = m.G2
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u9 - 4
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	bL = vc
	goto hN
hO:
	ve = m.G0
	jM = ve - 16
	m.G0 = jM
	jN = *(*int32)(unsafe.Add(a, uint32(bK)))
	aH = jN
	jO = base.B2i32(jN == 0)
	bM = jM
	goto hP
hQ:
	if jO != 0 {
		goto al
	}
	if aH&3 != 0 {
		goto al
	}
	vg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if vg&31 == 5 {
		dj = aH
		goto hW
	}
al:
	goto hR
hS:
	m.StepsLeft = b - 1
	vi = Fn2845(m, aH, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	vj = m.G1
	if vj == 1 {
		dm = bK
		dn = aH
		do = 0
		goto f
	}
	fE = vi
	goto hT
hU:
	*(*int32)(unsafe.Add(a, uint32(bK))) = fE
	goto hV
hX:
	bN = bK
	goto hY
hZ:
	m.StepsLeft = b - 1
	vn = Fn4059(m, dj, bN)
	a = m.M
	b = m.StepsLeft
	jQ = 1
	vo = m.G1
	if vo == jQ {
		dm = bN
		dn = dj
		do = jQ
		goto f
	}
	dk = vn
	goto h0
h1:
	if dk != 0 {
		fF = dk
		goto h6
	}
	jR = *(*int32)(unsafe.Add(a, _consts[6]))
	vq = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if vq != 0 {
		fG = jR
		goto h8
	}
	dl = jR
	goto h2
h3:
	m.StepsLeft = b - 1
	Fn1016(m, dl, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	vs = m.G1
	if vs == 1 {
		dm = bN
		dn = dl
		do = 2
		goto f
	}
	goto h4
h5:
	base.Wasm_trap_unreachable()
	for {
	}
h7:
	m.G0 = bM + 16
	jS = fF
	goto ak
h9:
	m.StepsLeft = b - 1
	Fn1016(m, fG, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	vw = m.G1
	if vw == 1 {
		dm = bN
		dn = fG
		do = 3
		goto f
	}
	goto ia
ib:
	base.Wasm_trap_unreachable()
	for {
	}
gj:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	vJ = base.B2i32(jT != 45)
	if jT != 45 {
		bO = a3
		bP = vJ
		goto s
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(a3+1))))
	if fI != 0 {
		bO = a3
		bP = fI
		goto s
	}
	a4 = 2
	dp = fI
	goto Z
gk:
	m.StepsLeft = b - 1
	vL = Fn608(m, K)
	a = m.M
	b = m.StepsLeft
	vM = m.G1
	if vM == 1 {
		z = K
		A = bO
		B = av
		C = bP
		D = aw
		E = at
		F = au
		G = 9
		goto b
	}
	jU = vL
	goto gl
gm:
	if a4 == av {
		goto ic
	}
	jV = a4
id:
	b1 = jV
	kG = a4
	dH = av
	kH = dp
	kI = aw
	kJ = at
	kK = au
	goto gS
ic:
	jV = 2
	goto id
gp:
	jW = 0
	jX = base.B2i32(aa != 2)
	if jX == jW {
		dK = jW
		goto t
	}
	fJ = jX
	goto gq
gr:
	vQ = m.G1
	if vQ == 2 {
		goto ie
	}
	dq = aa
ig:
	vX = m.G1
	vY = m.G1
	if vY == 2 {
		goto ih
	}
	jY = 0
ii:
	if base.B2i32(vX == 0)|base.B2i32(jY == 0) != 0 {
		goto ij
	}
	jZ = dq
ik:
	v7 = m.G1
	if v7 == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	wi = m.G1
	if wi == 1 {
		z = fJ
		A = ax
		B = aa
		C = ag
		D = bQ
		E = ay
		F = az
		G = 10
		goto b
	}
	dr = j1
	goto gs
ie:
	vR = m.G2
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = vT - 4
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	dq = vW
	goto ig
im:
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = 0
	wa = m.G2
	wb = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	j0 = 4
	*(*int32)(unsafe.Add(a, uint32(wa))) = wc + j0
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(we))) = dq
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + j0
	j1 = 0
	goto am
ih:
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 - 4
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	jY = v4
	goto ii
ij:
	m.StepsLeft = b - 1
	v5 = Fn2847(m, dq, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	v6 = m.G1
	if v6 == 1 {
		goto im
	}
	jZ = v5
	goto ik
il:
	j1 = jZ
	goto am
gt:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dr
	ds = base.B2i32(dr == 2)
	goto gu
gv:
	if ds != 0 {
		fR = ds
		dE = bQ
		goto gF
	}
	dt = R + 12
	goto gw
gx:
	du = 0
	wm = m.G1
	if wm == 2 {
		goto in
	}
	bR = dt
	j2 = du
	j3 = du
io:
	wu = m.G1
	if wu == 2 {
		goto ip
	}
	bS = du
iq:
	wB = m.G1
	if wB == 0 {
		goto ir
	}
	aI = j2
	j6 = du
	bT = j3
is:
	wD = m.G1
	if wD == 0 {
		goto it
	}
iu:
	wF = m.G1
	j7 = 0
	if base.B2i32(wF == j7)|base.B2i32(bS == j7) != 0 {
		goto iv
	}
	fL = aI
iw:
	wI = m.G1
	if wI == 0 {
		goto ix
	}
iy:
	dv = fL
iz:
	wJ = m.G1
	if wJ != 0 {
		goto iA
	}
	bU = bT + 12
iB:
	wK = m.G1
	if base.B2i32(wK == 0)|base.B2i32(bS == 1) != 0 {
		goto iC
	}
	dw = dv
iD:
	wN = m.G1
	if wN == 0 {
		goto iE
	}
	dx = dw
iF:
	wP = m.G1
	if base.B2i32(wP == 0)|base.B2i32(bS == 2) != 0 {
		goto iG
	}
iH:
	wR = m.G1
	if wR == 0 {
		goto iI
	}
	fM = dx
iJ:
	wS = m.G1
	if wS == 0 {
		goto iK
	}
	fN = fM
iL:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(bS == 3) != 0 {
		goto iM
	}
iN:
	wV = m.G1
	if wV == 0 {
		goto iO
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	w5 = m.G1
	if w5 == 1 {
		z = dt
		A = ax
		B = aa
		C = ag
		D = bQ
		E = ay
		F = az
		G = 11
		goto b
	}
	bV = ka
	goto gy
in:
	wn = m.G2
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = wp - 12
	wq = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(wq)))
	wr = *(*int32)(unsafe.Add(a, uint32(fK)))
	ws = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	wt = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	bR = wr
	j2 = ws
	j3 = wt
	goto io
g:
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = dA
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 + 4
	w1 = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = dy
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(fO)+8)) = bT
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 + 12
	ka = 0
	goto an
ip:
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx - 4
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	bS = wA
	goto iq
ir:
	wC = m.G0
	j4 = wC - 16
	m.G0 = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	aI = j5
	j6 = base.B2i32(j5 == 0)
	bT = j4
	goto is
it:
	if j6 != 0 {
		goto ao
	}
	if aI&3 != 0 {
		goto ao
	}
	wE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if wE&31 == 5 {
		dv = aI
		goto iz
	}
ao:
	goto iu
iv:
	m.StepsLeft = b - 1
	wG = Fn2845(m, aI, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		dy = bR
		dz = aI
		dA = 0
		goto g
	}
	fL = wG
	goto iw
ix:
	*(*int32)(unsafe.Add(a, uint32(bR))) = fL
	goto iy
iA:
	bU = bR
	goto iB
iC:
	m.StepsLeft = b - 1
	wL = Fn4059(m, dv, bU)
	a = m.M
	b = m.StepsLeft
	j8 = 1
	wM = m.G1
	if wM == j8 {
		dy = bU
		dz = dv
		dA = j8
		goto g
	}
	dw = wL
	goto iD
iE:
	if dw != 0 {
		fM = dw
		goto iJ
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[6]))
	wO = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if wO != 0 {
		fN = j9
		goto iL
	}
	dx = j9
	goto iF
iG:
	m.StepsLeft = b - 1
	Fn1016(m, dx, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	wQ = m.G1
	if wQ == 1 {
		dy = bU
		dz = dx
		dA = 2
		goto g
	}
	goto iH
iI:
	base.Wasm_trap_unreachable()
	for {
	}
iK:
	m.G0 = bT + 16
	ka = fM
	goto an
iM:
	m.StepsLeft = b - 1
	Fn1016(m, fN, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	wU = m.G1
	if wU == 1 {
		dy = bU
		dz = fN
		dA = 3
		goto g
	}
	goto iN
iO:
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	w7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dB = w7
	goto gA
gB:
	kb = 0
	w9 = m.G1
	if w9 == 2 {
		goto iP
	}
	dC = dB
	kd = kb
iQ:
	xg = m.G1
	if xg != 0 {
		goto iR
	}
	dD = 0
iS:
	xh = m.G1
	xi = m.G1
	if xi == 2 {
		goto iT
	}
	ke = kb
iU:
	if base.B2i32(xh == 0)|base.B2i32(ke == 0) != 0 {
		goto iV
	}
	fP = dC
iW:
	xr = m.G1
	if xr == 0 {
		goto iX
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	xD = m.G1
	if xD == 1 {
		z = dB
		A = ax
		B = aa
		C = ag
		D = bV
		E = ay
		F = az
		G = 12
		goto b
	}
	bW = kh
	goto gC
iY:
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = 0
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy + 4
	xz = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = dC
	*(*int32)(unsafe.Add(a, uint32(kg)+4)) = dD
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC + 8
	kh = 0
	goto ap
iP:
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc - 8
	xd = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(xd)))
	xe = *(*int32)(unsafe.Add(a, uint32(kc)))
	xf = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	dC = xe
	kd = xf
	goto iQ
iR:
	dD = kd
	goto iS
iT:
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl - 4
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	ke = xo
	goto iU
iV:
	m.StepsLeft = b - 1
	xp = Fn604(m, dC)
	a = m.M
	b = m.StepsLeft
	xq = m.G1
	if xq == 1 {
		goto iY
	}
	fP = xp
	goto iW
iX:
	if fP < 0 {
		fQ = dD
		goto aq
	}
	kf = fP & 16777215
	xs = *(*int32)(unsafe.Add(a, _consts[17]))
	if xs <= kf {
		fQ = dD
		goto aq
	}
	xt = *(*int32)(unsafe.Add(a, uint32(kf*12)+uint32(_consts[18])))
	fQ = xt
aq:
	kh = fQ
	goto ap
gD:
	m.StepsLeft = b - 1
	Fn1931(m, bV, bW, bA, bB, ag)
	a = m.M
	b = m.StepsLeft
	xF = m.G1
	if xF == 1 {
		z = bW
		A = ax
		B = aa
		C = ag
		D = bV
		E = ay
		F = az
		G = 13
		goto b
	}
	goto gE
gG:
	m.StepsLeft = b - 1
	xI = Fn608(m, aa)
	a = m.M
	b = m.StepsLeft
	xJ = m.G1
	if xJ == 1 {
		z = fR
		A = ax
		B = aa
		C = ag
		D = dE
		E = ay
		F = az
		G = 14
		goto b
	}
	bX = xI
	goto gH
gI:
	bY = fR
	goto gJ
gK:
	ki = xK
	goto gL
gM:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(v == 15) != 0 {
		goto iZ
	}
	ks = bY
i0:
	ah = ks
	goto gN
iZ:
	fS = 0
	xN = m.G1
	if xN == 2 {
		goto i1
	}
	kk = fS
	kl = fS
i2:
	xU = m.G1
	if xU == 2 {
		goto i3
	}
	km = fS
i4:
	x1 = m.G1
	if x1 == 0 {
		goto i5
	}
	dF = kl
i6:
	x3 = m.G1
	if x3 == 0 {
		goto i7
	}
	fV = kk
	bZ = dF
i8:
	x6 = m.G1
	ko = 0
	if base.B2i32(x6 == ko)|base.B2i32(km == ko) != 0 {
		goto i9
	}
	fW = fV
ja:
	x9 = m.G1
	if x9 == 0 {
		goto jb
	}
	kq = bZ
jc:
	dG = kq
u:
	yc = m.G1
	if yc == 0 {
		goto jd
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ym = m.G1
	if ym == 1 {
		z = bY
		A = ax
		B = bX
		C = ag
		D = dE
		E = ay
		F = az
		G = 15
		goto b
	}
	ks = fX
	goto i0
i1:
	xO = m.G2
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = xQ - 8
	xR = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(xR)))
	xS = *(*int32)(unsafe.Add(a, uint32(kj)))
	xT = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	kk = xT
	kl = xS
	goto i2
je:
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(ye))) = 0
	yf = m.G2
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yf))) = yh + 4
	yi = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = bZ
	*(*int32)(unsafe.Add(a, uint32(kr)+4)) = fV
	yj = m.G2
	yk = m.G2
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(yj))) = yl + 8
	fX = 0
	goto v
i3:
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX - 4
	xY = m.G2
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	km = x0
	goto i4
i5:
	x2 = *(*int32)(unsafe.Add(a, _consts[15]))
	dF = x2
	goto i6
i7:
	if dF != 0 {
		dG = dF
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, _consts[16]))
	if !(0 <= fT) {
		fV = fT
		bZ = 0
		goto i8
	}
	kn = fT & 16777215
	x4 = *(*int32)(unsafe.Add(a, _consts[17]))
	if kn < x4 {
		goto jf
	}
	fU = 0
jg:
	*(*int32)(unsafe.Add(a, _consts[15])) = fU
	fX = fU
	goto v
jf:
	x5 = *(*int32)(unsafe.Add(a, uint32(kn*12)+uint32(_consts[18])))
	fU = x5
	goto jg
i9:
	m.StepsLeft = b - 1
	x7 = Fn642(m)
	a = m.M
	b = m.StepsLeft
	x8 = m.G1
	if x8 == 1 {
		goto je
	}
	fW = x7
	goto ja
jb:
	if fW < 0 {
		dG = bZ
		goto u
	}
	kp = fW & 16777215
	ya = *(*int32)(unsafe.Add(a, _consts[17]))
	if ya <= kp {
		dG = bZ
		goto u
	}
	yb = *(*int32)(unsafe.Add(a, uint32(kp*12)+uint32(_consts[18])))
	kq = yb
	goto jc
jd:
	fX = dG
	goto v
gO:
	yo = *(*int32)(unsafe.Add(a, _consts[19]))
	if ah == yo {
		goto jh
	}
	fY = *(*int32)(unsafe.Add(a, _consts[20]))
	if fY != 0 {
		f0 = fY
		goto ar
	}
	kt = *(*int32)(unsafe.Add(a, _consts[21]))
	if kt < 0 {
		f0 = fY
		goto ar
	}
	ku = kt & 16777215
	yp = *(*int32)(unsafe.Add(a, _consts[17]))
	if ku < yp {
		goto ji
	}
	fZ = 0
jj:
	*(*int32)(unsafe.Add(a, _consts[20])) = fZ
	f0 = fZ
ar:
	b0 = f0
jk:
	switch b0 {
	case 0, 2:
		goto as
	default:
	}
	if ah == b0 {
		goto as
	}
	kx = b0
	ky = ah
jl:
	*(*int32)(unsafe.Add(a, uint32(bA))) = kx
	*(*int32)(unsafe.Add(a, uint32(bB))) = ky
	gd = ah
	goto aa
as:
	if ah == b0 {
		goto jm
	}
	kv = 0
jn:
	if bX != 0 {
		goto jo
	}
	kw = kv
jp:
	kx = kw
	ky = 0
	goto jl
jh:
	b0 = 0
	goto jk
ji:
	yq = *(*int32)(unsafe.Add(a, uint32(ku*12)+uint32(_consts[18])))
	fZ = yq
	goto jj
jm:
	kv = ah
	goto jn
jo:
	kw = ah
	goto jp
gQ:
	f2 = 0
	if f1 == f2 {
		dK = f2
		goto t
	}
	kF = f2
	goto gR
gT:
	b2 = kG
	goto gU
gV:
	kL = ys
	goto gW
gX:
	yu = m.G1
	if base.B2i32(yu == 0)|base.B2i32(v == 16) != 0 {
		goto jq
	}
	kV = b2
jr:
	aJ = kV
	goto gY
jq:
	f3 = 0
	yv = m.G1
	if yv == 2 {
		goto js
	}
	kN = f3
	kO = f3
jt:
	yC = m.G1
	if yC == 2 {
		goto ju
	}
	kP = f3
jv:
	yJ = m.G1
	if yJ == 0 {
		goto jw
	}
	dI = kO
jx:
	yL = m.G1
	if yL == 0 {
		goto jy
	}
	f6 = kN
	b3 = dI
jz:
	yO = m.G1
	kR = 0
	if base.B2i32(yO == kR)|base.B2i32(kP == kR) != 0 {
		goto jA
	}
	f7 = f6
jB:
	yR = m.G1
	if yR == 0 {
		goto jC
	}
	kT = b3
jD:
	dJ = kT
w:
	yU = m.G1
	if yU == 0 {
		goto jE
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y4 = m.G1
	if y4 == 1 {
		z = b1
		A = b2
		B = dH
		C = kH
		D = kI
		E = kJ
		F = kK
		G = 16
		goto b
	}
	kV = f8
	goto jr
js:
	yw = m.G2
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(yw))) = yy - 8
	yz = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(yz)))
	yA = *(*int32)(unsafe.Add(a, uint32(kM)))
	yB = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	kN = yB
	kO = yA
	goto jt
jF:
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yW))) = 0
	yX = m.G2
	yY = m.G2
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	*(*int32)(unsafe.Add(a, uint32(yX))) = yZ + 4
	y0 = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = b3
	*(*int32)(unsafe.Add(a, uint32(kU)+4)) = f6
	y1 = m.G2
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = y3 + 8
	f8 = 0
	goto x
ju:
	yD = m.G2
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = yF - 4
	yG = m.G2
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	kP = yI
	goto jv
jw:
	yK = *(*int32)(unsafe.Add(a, _consts[15]))
	dI = yK
	goto jx
jy:
	if dI != 0 {
		dJ = dI
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[16]))
	if !(0 <= f4) {
		f6 = f4
		b3 = 0
		goto jz
	}
	kQ = f4 & 16777215
	yM = *(*int32)(unsafe.Add(a, _consts[17]))
	if kQ < yM {
		goto jG
	}
	f5 = 0
jH:
	*(*int32)(unsafe.Add(a, _consts[15])) = f5
	f8 = f5
	goto x
jG:
	yN = *(*int32)(unsafe.Add(a, uint32(kQ*12)+uint32(_consts[18])))
	f5 = yN
	goto jH
jA:
	m.StepsLeft = b - 1
	yP = Fn642(m)
	a = m.M
	b = m.StepsLeft
	yQ = m.G1
	if yQ == 1 {
		goto jF
	}
	f7 = yP
	goto jB
jC:
	if f7 < 0 {
		dJ = b3
		goto w
	}
	kS = f7 & 16777215
	yS = *(*int32)(unsafe.Add(a, _consts[17]))
	if yS <= kS {
		dJ = b3
		goto w
	}
	yT = *(*int32)(unsafe.Add(a, uint32(kS*12)+uint32(_consts[18])))
	kT = yT
	goto jD
jE:
	f8 = dJ
	goto x
gZ:
	y6 = *(*int32)(unsafe.Add(a, _consts[19]))
	if aJ == y6 {
		goto jI
	}
	if b1 != 0 {
		a5 = b1
		goto at
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[20]))
	if f9 != 0 {
		gb = f9
		goto au
	}
	kW = *(*int32)(unsafe.Add(a, _consts[21]))
	if kW < 0 {
		gb = f9
		goto au
	}
	kX = kW & 16777215
	y7 = *(*int32)(unsafe.Add(a, _consts[17]))
	if kX < y7 {
		goto jJ
	}
	ga = 0
jK:
	*(*int32)(unsafe.Add(a, _consts[20])) = ga
	gb = ga
au:
	a5 = gb
at:
	switch a5 {
	case 0, 2:
		goto av
	default:
	}
	if a5 == aJ {
		goto av
	}
	gc = a5
	k0 = aJ
jL:
	*(*int32)(unsafe.Add(a, uint32(bA))) = gc
	*(*int32)(unsafe.Add(a, uint32(bB))) = k0
	k1 = gc
	goto g0
jI:
	a5 = 0
	goto at
jJ:
	y8 = *(*int32)(unsafe.Add(a, uint32(kX*12)+uint32(_consts[18])))
	ga = y8
	goto jK
av:
	if a5 == aJ {
		goto jM
	}
	kY = 0
jN:
	if dH != 0 {
		goto jO
	}
	kZ = kY
jP:
	gc = kZ
	k0 = 0
	goto jL
jM:
	kY = aJ
	goto jN
jO:
	kZ = aJ
	goto jP
g1:
	k2 = gd
	goto g2
g3:
	m.G0 = R + 16
	k3 = dK
	goto ab
b1:
	k4 = 0
	k5 = base.B2i32(ge == k4)
	if u&base.B2i32(k5 == k4) != 0 {
		ll = N
		gx = k5
		gy = d
		gz = by
		gA = Y
		lm = bz
		gB = ap
		gC = aE
		goto cg
	}
	zm = base.B2i32(Y&5 == 1)
	if Y&5 == 1 {
		goto jQ
	}
	k6 = 0
jR:
	dL = c + 12
	dM = k6
	gf = zm
	goto b2
jQ:
	k6 = int32(uint32(Y)>>4) & 256
	goto jR
b3:
	m.StepsLeft = b - 1
	zo = Fn4694(m, d, dL, dM)
	a = m.M
	b = m.StepsLeft
	zp = m.G1
	if zp == 1 {
		g = N
		h = dL
		i = d
		j = dM
		k = Y
		l = gf
		n = ap
		o = aE
		p = x
		q = u
		r = y
		s = 18
		goto a
	}
	k7 = zo
	goto b4
b5:
	zr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	zs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dQ = c + 24
	b6 = zr
	b7 = zs
	goto b6
b7:
	gg = 0
	zu = m.G1
	if zu == 2 {
		goto jS
	}
	aL = dQ
	b9 = aK
	a8 = b6
	k8 = gg
	k9 = gg
jT:
	zE = m.G1
	if zE == 2 {
		goto jU
	}
	dR = gg
jV:
	zL = m.G1
	if zL == 0 {
		goto jW
	}
	dS = k8
	ca = k9
jX:
	zM = m.G1
	if zM == 0 {
		goto jY
	}
jZ:
	zN = m.G1
	if a8 != 0 {
		goto j0
	}
	lb = 1
j1:
	gh = 0
	zO = m.G1
	if base.B2i32(zO == gh)|base.B2i32(dR == gh) != 0 {
		goto j2
	}
	lc = gh
j3:
	if lc != 0 {
		goto j4
	}
	cb = a8
j5:
	zR = m.G1
	if zR == 0 {
		goto j6
	}
	dT = aL
	gi = cb
j7:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(dR == 1) != 0 {
		goto j8
	}
j9:
	zW = m.G1
	if zW == 0 {
		goto ka
	}
	cc = dT
	gj = gi
aw:
	zX = m.G1
	if zX == 0 {
		goto kb
	}
	lg = gj
kc:
	dU = cc
	cd = lg
ax:
	zY = m.G1
	if zY == 0 {
		goto kd
	}
	li = dU
	lj = cd
ke:
	zZ = m.G1
	if zZ == 0 {
		goto kf
	}
	gl = li
kg:
	z1 = m.G1
	if base.B2i32(z1 == 0)|base.B2i32(dR == 2) != 0 {
		goto kh
	}
ki:
	z3 = m.G1
	if z3 == 0 {
		goto kj
	}
ay:
	Ad = m.G1
	if Ad == 1 {
		g = a6
		h = dQ
		i = b6
		j = b4
		k = aK
		l = b7
		n = a7
		o = b5
		p = x
		q = u
		r = y
		s = 19
		goto a
	}
	goto b8
jS:
	zv = m.G2
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(zv))) = zx - 20
	zy = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(zy)))
	zz = *(*int32)(unsafe.Add(a, uint32(b8)))
	zA = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	zB = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	zC = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	zD = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	aL = zz
	b9 = zA
	a8 = zB
	k8 = zD
	k9 = zC
	goto jT
y:
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z5))) = gp
	z6 = m.G2
	z7 = m.G2
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	*(*int32)(unsafe.Add(a, uint32(z6))) = z8 + 4
	z9 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(z9)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = gm
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = dS
	Aa = m.G2
	Ab = m.G2
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = Ac + 20
	goto ay
jU:
	zF = m.G2
	zG = m.G2
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = zH - 4
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	dR = zK
	goto jV
jW:
	la = *(*int32)(unsafe.Add(a, uint32(aL)))
	dS = la & 4
	ca = la
	goto jX
jY:
	if b7 != 0 {
		cc = aL
		gj = a8
		goto aw
	}
	if ca&5 != 1 {
		cc = aL
		gj = a8
		goto aw
	}
	goto jZ
j0:
	lb = zN
	goto j1
j2:
	lc = lb
	goto j3
j4:
	m.StepsLeft = b - 1
	zP = Fn646(m)
	a = m.M
	b = m.StepsLeft
	zQ = m.G1
	if zQ == 1 {
		gm = aL
		gn = a8
		gp = 0
		goto y
	}
	cb = zP
	goto j5
j6:
	zS = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	if zS != 1 {
		le = cb
		goto az
	}
	m.StepsLeft = b - 1
	ld = Fn601(m, cb)
	a = m.M
	b = m.StepsLeft
	if ld != 0 {
		le = ld
		goto az
	}
	dU = aL
	cd = base.B2i32(b9&32512 == 0)
	goto ax
az:
	zT = *(*int32)(unsafe.Add(a, _consts[6]))
	dT = zT
	gi = le
	goto j7
j8:
	m.StepsLeft = b - 1
	Fn1016(m, dT, 16847959, 0)
	a = m.M
	b = m.StepsLeft
	lf = 1
	zV = m.G1
	if zV == lf {
		gm = dT
		gn = gi
		gp = lf
		goto y
	}
	goto j9
ka:
	base.Wasm_trap_unreachable()
	for {
	}
kb:
	gk = base.B2i32(b9&32512 == 0)
	if b9&32512 == 0 {
		dU = cc
		cd = gk
		goto ax
	}
	if dS != 0 {
		li = cc
		lj = gk
		goto ke
	}
	lg = gk
	goto kc
kd:
	if cd != 0 {
		goto aA
	}
	if dS != 0 {
		goto aA
	}
	lh = ca | 4096
kk:
	*(*int32)(unsafe.Add(a, uint32(dU))) = lh
kl:
	goto ay
aA:
	if cd == 0 {
		goto kl
	}
	lh = ca & -4097
	goto kk
kf:
	z0 = *(*int32)(unsafe.Add(a, _consts[6]))
	gl = z0
	goto kg
kh:
	m.StepsLeft = b - 1
	Fn1016(m, gl, 16848014, 0)
	a = m.M
	b = m.StepsLeft
	z2 = m.G1
	if z2 == 1 {
		gm = gl
		gn = lj
		gp = 2
		goto y
	}
	goto ki
kj:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = a7
	Af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Af
	Ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d0))) = Ag
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = b7
	*(*int32)(unsafe.Add(a, uint32(aM))) = b6
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aM+12))) = Ah
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = aK
	m.G0 = c + 32
	m.StepsLeft = b
	return
cb:
	Aj = *(*int32)(unsafe.Add(a, _consts[6]))
	dV = Aj
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn1016(m, dV, 16851964, 0)
	a = m.M
	b = m.StepsLeft
	Al = m.G1
	if Al == 1 {
		g = dV
		h = gq
		i = gr
		j = gs
		k = gt
		l = gu
		n = gv
		o = gw
		p = x
		q = u
		r = y
		s = 20
		goto a
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	Ao = *(*int32)(unsafe.Add(a, _consts[6]))
	dW = Ao
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn1016(m, dW, 16851985, 0)
	a = m.M
	b = m.StepsLeft
	Aq = m.G1
	if Aq == 1 {
		g = dW
		h = gx
		i = gy
		j = gz
		k = gA
		l = lm
		n = gB
		o = gC
		p = x
		q = u
		r = y
		s = 21
		goto a
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gD
	w = ln
	f = lo
	d = lp
	g2 = lq
	aO = gD
	t = 0
	ba = lr
	aj = ls
	ak = x
	U = u
	O = y
	goto aL
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, io, ip, iq, ir, is, A, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, h, bA, e, F, z, f int32
	var B, N, d, O, e5, e6, e7, c9, e8, e9, da, fa, fb, iM, iN, iO int32
	var iP, iQ, iR, iS, j, iT, iU, fc, iV, iW, iX, iY, db, dc, fd, fe int32
	var ax, c, dd, bB, aS, bC, bD, bE, iZ, de, ff, df, bF, bG, i0, fg int32
	var fh, i1, i2, X, i3, fi, dg, fj, fk, fl, bH, bI, i4, fm, dh, Y int32
	var fn, fo, fp, fq, i5, fr, fs, ft, fu, i6, i7, i8, i9, di, dj, fv int32
	var fw, ay, dk, bJ, aT, bK, g, dl, ja, dm, fx, dn, bL, bM, jb, do int32
	var jc, jd, Z, je, fy, dp, fz, fA, fB, bN, bO, jf, bP, aa, fC, fD int32
	var fE, jg, fF, fG, fH, fI, fJ, jh, fK, fL, bQ, i, dq, bR, bS, bT int32
	var ji, jj, jk, fM, fN, fO, dr, ds, fP, jl, jm, fQ, fR, fS, jn, dt int32
	var bU, az, aA, jo, fT, jp, bV, du, jq, bW, jr, aB, js, fU, jt, ju int32
	var fV, fW, jv, fX, fY, jw, jx, bX, aU, ab, aC, P, jy, jz, jA, jB int32
	var jC, jD, jE, jF, fZ, jG, f0, aV, jH, f1, bY, dv, bZ, b0, jI, aW int32
	var dw, jJ, jK, f2, jL, jM, jN, jO, jP, jQ, jR, jS, jT, f3, jU, jV int32
	var aD, U, Q, ac, jW, jX, jY, jZ, j0, j1, j2, j3, f4, j4, f5, aX int32
	var j5, f6, b1, dx, b2, b3, j6, aY, dy, j7, j8, f7, j9, ka, kb, kc int32
	var kd, ke, kf, kg, kh, ki, dz, kj, kk, kl, km, kn, dA, ko, kp, kq int32
	var ad, f8, f9, kr, ks, kt, ku, kv, kw, kx, dB, ky, ga, kz, kA, b4 int32
	var dC, kB, gb, kC, kD, J, kE, kF, kG, gc, kH, kI, gd, ge, dD, gf int32
	var kJ, gg, gh, gi, gj, kK, kL, kM, kN, kO, kP, dE, kQ, kR, kS, dF int32
	var kT, b5, kU, gk, aE, aF, kV, kW, kX, b6, kY, gl, aZ, a0, a1, H int32
	var D, E, kZ, gm, gn, dG, gp, b7, ae, af, k0, a2, k1, k2, k3, dH int32
	var k4, k5, k6, a3, k7, gq, k8, k9, la, lb, lc, ld, le, lf, dI, lg int32
	var lh, li, lj, lk, ll, lm, gr, ln, lo, dJ, gs, b8, lp, gt, lq, lr int32
	var gu, ls, lt, lu, lv, lw, lx, gv, ly, lz, lA, lB, lC, dK, lD, dL int32
	var lE, gw, b9, lF, gx, lG, lH, a4, lI, dM, gy, gz, gA, dN, ca, ag int32
	var lJ, lK, dO, lL, lM, gB, aG, cb, lN, gC, gD, lO, gE, gF, lP, cc int32
	var dP, lQ, gG, gH, lR, lS, cd, ah, aH, ai, aj, lT, lU, lV, lW, lX int32
	var lY, lZ, ma, gI, mb, gJ, a5, mc, gK, ce, dQ, cf, cg, md, a6, dR int32
	var me, mf, gL, mg, mh, mi, mj, mk, ml, mm, mn, mo, gM, mp, mq, a7 int32
	var ak, aI, al, mr, ms, mt, mu, mv, mw, mx, my, gN, mz, gO, a8, mA int32
	var gP, ch, dS, ci, cj, mB, a9, dT, mC, mD, gQ, mE, mF, mG, mH, mI int32
	var mJ, mK, mL, mM, gR, gS, gT, dU, dV, ck, dW, cl, mN, cm, mO, gU int32
	var mP, mQ, ba, V, am, aJ, mR, mS, mT, mU, mV, mW, mX, mY, gV, mZ int32
	var gW, bb, m0, gX, cn, dX, co, cp, m1, bc, dY, m2, m3, gY, m4, m5 int32
	var m6, m7, m8, m9, na, nb, nc, dZ, d0, gZ, g0, g1, g2, nd, ne, g3 int32
	var bd, d1, d2, cq, cr, cs, nf, g4, ct, cu, ng, nh, d3, d4, d5, d6 int32
	var cv, d7, ni, nj, nk, d8, d9, g5, g6, aK, cw, cx, W, cy, nl, cz int32
	var g7, ea, g8, cA, cB, eb, nm, g9, nn, no, an, np, ha, hb, ec, hc int32
	var hd, he, hf, hg, cC, cD, nq, ao, hh, hi, ed, hj, nr, hk, ee, hl int32
	var ef, ns, hm, be, eg, eh, ei, ap, nt, hn, nu, nv, aq, nw, cE, nx int32
	var ej, ek, el, ny, ho, nz, nA, bf, nB, em, hp, hq, hr, cF, en, cG int32
	var cH, eo, cI, nC, bg, nD, ep, eq, nE, nF, hs, ht, hu, hv, hw, G int32
	var cJ, R, S, cK, cL, I, K, nG, nH, er, nI, es, et, hx, cM, ar int32
	var T, nJ, bh, nK, nL, nM, eu, nN, nO, hy, nP, cN, bi, nQ, hz, nR int32
	var nS, nT, nU, nV, nW, nX, nY, ev, nZ, n0, n1, n2, n3, n4, n5, hA int32
	var n6, n7, ew, hB, cO, n8, hC, n9, oa, hD, ob, oc, od, oe, of, og int32
	var hE, oh, oi, oj, ok, ol, ex, om, ey, on, hF, ez, cP, oo, hG, op int32
	var oq, bj, or, eA, hH, hI, hJ, eB, eC, bk, os, ot, eD, ou, ov, cQ int32
	var ow, ox, eE, hK, oy, eF, eG, oz, oA, oB, cR, oC, hL, eH, hM, eI int32
	var oD, oE, as, aL, bl, bm, cS, bn, aM, oF, oG, oH, oI, oJ, oK, oL int32
	var oM, hN, oN, hO, bo, oO, hP, cT, eJ, cU, cV, oP, bp, eK, oQ, oR int32
	var hQ, oS, oT, oU, oV, oW, oX, oY, oZ, o0, eL, o1, o2, at, au, aN int32
	var aO, eM, o3, o4, o5, o6, o7, o8, o9, pa, hR, pb, hS, bq, pc, hT int32
	var cW, eN, cX, cY, pd, br, eO, pe, pf, hU, pg, ph, pi, pj, pk, pl int32
	var pm, pn, po, hV, hW, hX, hY, bs, hZ, h0, h1, cZ, pp, h2, eP, pq int32
	var pr, av, aP, bt, aQ, c0, c1, ps, pt, pu, pv, pw, px, py, pz, h3 int32
	var pA, h4, bu, pB, h5, c2, eQ, c3, c4, pC, bv, eR, pD, pE, h6, pF int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, eS, pO, pP, aw, aR, bw, bx, eT int32
	var pQ, pR, pS, pT, pU, pV, pW, pX, h7, pY, h8, by, pZ, h9, c5, eU int32
	var c6, c7, p0, bz, eV, p1, p2, ia, p3, p4, p5, p6, p7, p8, p9, qa int32
	var qb, ib, ic, id, ie, eW, eX, eY, eZ, e0, c8, e1, e2, qc, ig, e3 int32
	var e4, qd, ih, qe, qf, ii, ij, ik, qg, qh, qi, il, im, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, qj, qk, ql, qm, qn int32
	var qo, C, qp, qq, qr int32
	var in, qs, qt, qu, qv, qw, qx, qy, qz, qA int64
	_, _, _, _, _, _, _, _, _ = jI, j6, md, mB, m1, oP, pd, pC, p0
	L = 0
	io = m.G1
	if io == 2 {
		goto y
	}
	h = l0
	bA = l1
	e = l2
	F = l3
	z = l4
	f = l5
	B = l6
	N = l7
	d = l8
	O = l9
	e5 = L
	e6 = L
	e7 = L
	c9 = L
	e8 = L
	e9 = L
	da = L
	fa = L
	fb = L
z:
	iM = m.G1
	if iM == 2 {
		goto A
	}
	j = L
B:
	iT = m.G1
	if iT == 0 {
		goto C
	}
	ax = bA
	c = e5
	dd = e6
	bB = e7
	aS = e8
	bC = e9
	bD = fa
	bE = fb
D:
	iZ = m.G1
	if iZ == 0 {
		goto E
	}
	bF = ax
	bG = dd
F:
	i0 = m.G1
	fg = 0
	if base.B2i32(i0 == fg)|base.B2i32(j == fg) != 0 {
		goto G
	}
	X = bG
H:
	i3 = m.G1
	if i3 == 0 {
		goto I
	}
	fj = bF
	fk = bB
J:
	fl = fj
	bH = X
	bI = fk
K:
	i4 = m.G1
	if i4 == 0 {
		goto L
	}
	ay = fl
	dk = bH
	bJ = bI
	aT = c9
	bK = aS
	g = bC
	dl = da
M:
	ja = m.G1
	if ja == 0 {
		goto N
	}
	bL = ay
	bM = dk
O:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(j == 1) != 0 {
		goto P
	}
	Z = bM
Q:
	je = m.G1
	if je == 0 {
		goto R
	}
	fz = bL
	fA = bJ
S:
	fB = fz
	bN = Z
	bO = fA
T:
	jf = m.G1
	if jf == 0 {
		goto U
	}
	bQ = fB
	i = bN
	dq = bO
	bR = aT
	bS = bK
	bT = dl
V:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(j == 2) != 0 {
		goto W
	}
X:
	jk = m.G1
	if jk == 0 {
		goto Y
	}
	dt = bQ
	bU = dq
	az = bR
	aA = bT
Z:
	jo = m.G1
	if jo == 0 {
		goto aa
	}
	bV = dt
	du = bS
ab:
	jq = m.G1
	if jq == 0 {
		goto ac
	}
	bX = bV
	aU = bU
	ab = az
	aC = du
	P = aA
ad:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(j == 3) != 0 {
		goto ae
	}
af:
	jT = m.G1
	if jT == 0 {
		goto ag
	}
	aD = bX
	U = aU
	Q = ab
	ac = aC
ah:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(j == 4) != 0 {
		goto ai
	}
aj:
	kh = m.G1
	if kh == 0 {
		goto ak
	}
al:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(j == 5) != 0 {
		goto am
	}
	b5 = aD
an:
	kU = m.G1
	if kU == 0 {
		goto ao
	}
	aE = F
	aF = U
ap:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(j == 6) != 0 {
		goto aq
	}
	b6 = ac
ar:
	kY = m.G1
	if kY == 0 {
		goto as
	}
	aZ = b5
	a0 = aE
	a1 = aF
	H = Q
	D = b6
	E = P
b:
	kZ = m.G1
	if kZ == 0 {
		goto at
	}
	b7 = aZ
	ae = a0
	af = a1
au:
	k0 = m.G1
	if k0 == 0 {
		goto av
	}
	a2 = b7
aw:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(j == 7) != 0 {
		goto ax
	}
ay:
	k3 = m.G1
	if k3 == 0 {
		dN = a2
		ca = ae
		ag = af
		goto r
	}
	dH = a2
az:
	k4 = m.G1
	if k4 == 0 {
		goto aA
	}
	a3 = dH
aB:
	k7 = m.G1
	if a3 != 0 {
		goto aC
	}
	gq = 1
aD:
	if gq != 0 {
		goto aE
	}
	b9 = a3
aF:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(j == 9) != 0 {
		goto aG
	}
	a4 = b9
aH:
	lI = m.G1
	if lI == 0 {
		goto aI
	}
	gz = ae
	gA = af
aJ:
	dN = a4
	ca = gz
	ag = gA
r:
	lJ = m.G1
	if lJ == 0 {
		goto aK
	}
	dO = dN
aL:
	lL = m.G1
	if lL == 0 {
		goto aM
	}
	aG = dO
	cb = ca
aN:
	lN = m.G1
	if lN == 0 {
		goto aO
	}
	cc = aG
	dP = cb
aP:
	lQ = m.G1
	if lQ == 0 {
		goto aQ
	}
	cd = cc
	ah = dP
	aH = B
	ai = ag
	aj = H
aR:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(j == 10) != 0 {
		goto aS
	}
aT:
	mo = m.G1
	if mo == 0 {
		goto aU
	}
	a7 = cd
	ak = ah
	aI = z
	al = aH
aV:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(j == 11) != 0 {
		goto aW
	}
aX:
	mM = m.G1
	if mM == 0 {
		goto aY
	}
	gT = a7
	dU = ak
	dV = aI
	ck = al
	dW = ai
	cl = aj
aZ:
	mN = m.G1
	if mN != 0 {
		goto a0
	}
	cm = base.B2i32(e != 67)
a1:
	mO = m.G1
	if mO == 0 {
		goto a2
	}
	ba = cm
	V = dU
	am = dV
	aJ = ck
a3:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(j == 12) != 0 {
		goto a4
	}
a5:
	nc = m.G1
	if nc == 0 {
		goto a6
	}
	gZ = ba
	g0 = V
	g1 = am
	g2 = aJ
a7:
	nd = m.G1
	if nd == 0 {
		goto a8
	}
	g3 = gZ
a9:
	bd = g3
	d1 = g0
	d2 = g1
	cq = g2
	cr = dW
	cs = cl
s:
	nf = m.G1
	if nf == 0 {
		goto ba
	}
	ct = d1
	cu = d2
bb:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(j == 13) != 0 {
		goto bc
	}
bd:
	d3 = bd
	d4 = ct
	d5 = cu
	d6 = cq
	cv = cr
	d7 = cs
t:
	ni = m.G1
	if ni == 0 {
		goto be
	}
	aK = d3
	cw = d4
	cx = d5
	W = d6
	cy = d7
bf:
	nl = m.G1
	if nl == 0 {
		goto bg
	}
	cA = aK
	cB = cw
	eb = cv
bh:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(j == 14) != 0 {
		goto bi
	}
	an = eb
bj:
	np = m.G1
	if np == 0 {
		goto bk
	}
	hc = cA
	hd = cB
	he = cy
bl:
	hf = hc
	hg = hd
	cC = an
	cD = he
bm:
	nq = m.G1
	if nq == 0 {
		goto bn
	}
	be = hf
	eg = hg
	eh = cx
	ei = cC
	ap = cD
bo:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(j == 15) != 0 {
		goto bp
	}
	aq = ei
bq:
	nw = m.G1
	if nw == 0 {
		goto br
	}
	ek = eg
	el = eh
bs:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(j == 16) != 0 {
		goto bt
	}
	bf = aq
bu:
	nB = m.G1
	if nB == 0 {
		goto bv
	}
	hq = ek
	hr = ap
bw:
	cF = be
	en = hq
	cG = el
	cH = W
	eo = bf
	cI = hr
u:
	nC = m.G1
	if nC == 0 {
		goto bx
	}
	ht = en
	hu = cG
	hv = eo
	hw = cI
by:
	G = cF
	cJ = ht
	R = hu
	S = cH
	cK = hv
	cL = hw
	I = D
	K = E
d:
	nG = m.G1
	if nG == 0 {
		goto bz
	}
	er = cJ
bA:
	nI = m.G1
	if nI == 0 {
		goto bB
	}
	cM = er
	ar = cK
	T = cL
bC:
	nJ = m.G1
	if nJ == 0 {
		goto bD
	}
	bh = cM
bE:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(j == 17) != 0 {
		goto bF
	}
bG:
	nM = m.G1
	if nM == 0 {
		eB = bh
		eC = i
		bk = ar
		goto v
	}
	eu = bh
bH:
	nN = m.G1
	if nN == 0 {
		goto bI
	}
	cN = eu
	bi = i
bJ:
	nQ = m.G1
	if bi != 0 {
		goto bK
	}
	hz = 1
bL:
	if hz != 0 {
		goto bM
	}
	ez = cN
	cP = bi
bN:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(j == 19) != 0 {
		goto bO
	}
	bj = cP
bP:
	or = m.G1
	if or == 0 {
		goto bQ
	}
	hI = ez
	hJ = ar
bR:
	eB = hI
	eC = bj
	bk = hJ
v:
	os = m.G1
	if os == 0 {
		goto bS
	}
	eD = eB
bT:
	ou = m.G1
	if ou == 0 {
		goto bU
	}
	eF = eD
	eG = eC
bV:
	oz = m.G1
	if oz == 0 {
		goto bW
	}
	cR = eF
bX:
	oC = m.G1
	if oC == 0 {
		goto bY
	}
	as = cR
	aL = R
	bl = f
	bm = S
	cS = eG
	bn = bk
	aM = g
bZ:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(j == 20) != 0 {
		goto b0
	}
b1:
	o0 = m.G1
	if o0 == 0 {
		goto b2
	}
	at = as
	au = aL
	aN = bl
	aO = bm
	eM = cS
b3:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(j == 21) != 0 {
		goto b4
	}
b5:
	po = m.G1
	if po == 0 {
		goto b6
	}
	hX = at
	hY = au
	bs = aN
	hZ = aO
	h0 = eM
	h1 = bn
	cZ = aM
b7:
	pp = m.G1
	if pp == 0 {
		goto b8
	}
	av = hX
	aP = hY
	bt = hZ
	aQ = d
	c0 = h0
	c1 = h1
b9:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(j == 22) != 0 {
		goto ca
	}
cb:
	pN = m.G1
	if pN == 0 {
		goto cc
	}
	aw = av
	aR = aP
	bw = bs
	bx = bt
	eT = c0
cd:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(j == 23) != 0 {
		goto ce
	}
cf:
	qb = m.G1
	if qb == 0 {
		goto cg
	}
	id = aw
	ie = eT
ch:
	eW = id
	eX = aR
	eY = bw
	eZ = bx
	e0 = aQ
	c8 = ie
	e1 = c1
	e2 = cZ
w:
	qc = m.G1
	if qc == 0 {
		goto ci
	}
	e3 = e
	e4 = eW
cj:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(j == 24) != 0 {
		goto ck
	}
c:
	qf = m.G1
	if qf == 0 {
		goto cl
	}
e:
	qi = m.G1
	if qi == 0 {
		goto cm
	}
cn:
	m.StepsLeft = b
	return
y:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 76
	is = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(A)))
	iu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(A)+20))
	iy = *(*int32)(unsafe.Add(a, uint32(A)+24))
	iz = *(*int32)(unsafe.Add(a, uint32(A)+28))
	iA = *(*int32)(unsafe.Add(a, uint32(A)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(A)+36))
	iC = *(*int32)(unsafe.Add(a, uint32(A)+40))
	iD = *(*int32)(unsafe.Add(a, uint32(A)+44))
	iE = *(*int32)(unsafe.Add(a, uint32(A)+48))
	iF = *(*int32)(unsafe.Add(a, uint32(A)+52))
	iG = *(*int32)(unsafe.Add(a, uint32(A)+56))
	iH = *(*int32)(unsafe.Add(a, uint32(A)+60))
	iI = *(*int32)(unsafe.Add(a, uint32(A)+64))
	iJ = *(*int32)(unsafe.Add(a, uint32(A)+68))
	iK = *(*int32)(unsafe.Add(a, uint32(A)+72))
	iL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = it
	bA = iL
	e = iu
	F = iv
	z = iw
	f = ix
	B = iy
	N = iz
	d = iA
	O = iB
	e5 = iC
	e6 = iD
	e7 = iE
	c9 = iF
	e8 = iG
	e9 = iH
	da = iI
	fa = iJ
	fb = iK
	goto z
a:
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = y
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 4
	qo = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = bE
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr + 76
	m.StepsLeft = b
	return
A:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	j = iS
	goto B
C:
	iU = m.G0
	fc = iU - 96
	m.G0 = fc
	iV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(bA)))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if iX&4 != 0 {
		goto co
	}
	db = 0
cp:
	dc = *(*int32)(unsafe.Add(a, uint32(db+32)))
	fd = *(*int32)(unsafe.Add(a, uint32(dc+4)))
	fe = *(*int32)(unsafe.Add(a, uint32(dc+8)))
	ax = fe
	c = fc
	dd = base.B2i32(uint32(fe) < uint32(fd+36))
	bB = fd
	aS = dc
	bC = db
	bD = iV
	bE = iW
	goto D
co:
	iY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	db = iY
	goto cp
E:
	if dd == 0 {
		goto cq
	}
	if uint32(ax) <= 35 {
		goto cr
	}
	df = ax
cs:
	bF = df
	bG = df + 12
	goto F
cq:
	fl = ax
	bH = aS
	bI = bB
	goto K
cr:
	de = ax
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = de << 1
	if uint32(de) < 18 {
		de = ff
		goto ct
	}
	df = ff
	goto cs
G:
	fh = 1
	m.StepsLeft = b - 1
	i1 = Fn1544(m, bG, fh)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == fh {
		k = bF
		l = e
		n = F
		o = z
		p = f
		q = B
		r = d
		s = bG
		t = bB
		u = c9
		v = aS
		w = bC
		x = da
		y = 0
		goto a
	}
	X = i1
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(aS))) = X
	*(*int32)(unsafe.Add(a, uint32(bC+32))) = X
	*(*int32)(unsafe.Add(a, uint32(X+8))) = bF
	fi = X + 4
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(fi))) = dg
	*(*int32)(unsafe.Add(a, uint32(X))) = dg
	fj = fi
	fk = dg
	goto J
L:
	fm = 4
	*(*int32)(unsafe.Add(a, uint32(bH+fm))) = bI + 36
	dh = 0
	Y = bH + bI
	*(*int32)(unsafe.Add(a, uint32(Y+16))) = dh
	fn = 12
	fo = Y + fn
	fp = 1
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	fq = h + fn
	i5 = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = i5 + 56
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = fs + fp
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft
	*(*int32)(unsafe.Add(a, uint32(Y+40))) = dh
	*(*int64)(unsafe.Add(a, uint32(Y+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(Y+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(Y+24))) = fs
	fu = Y + 44
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	i7 = i6 & 240
	*(*uint8)(unsafe.Add(a, uint32(fu))) = uint8(i7)
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if i8&fm != 0 {
		goto cu
	}
	di = dh
cv:
	dj = *(*int32)(unsafe.Add(a, uint32(di+32)))
	fv = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	fw = *(*int32)(unsafe.Add(a, uint32(dj+8)))
	ay = fw
	dk = base.B2i32(uint32(fw) < uint32(fv+36))
	bJ = fv
	aT = dj
	bK = di
	g = fo
	dl = ft
	goto M
cu:
	i9 = *(*int32)(unsafe.Add(a, uint32(fq)))
	di = i9
	goto cv
N:
	if dk == 0 {
		goto cw
	}
	if uint32(ay) <= 35 {
		goto cx
	}
	dn = ay
cy:
	bL = dn
	bM = dn + 12
	goto O
cw:
	fB = ay
	bN = aT
	bO = bJ
	goto T
cx:
	dm = ay
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = dm << 1
	if uint32(dm) < 18 {
		dm = fx
		goto cz
	}
	dn = fx
	goto cy
P:
	do = 1
	m.StepsLeft = b - 1
	jc = Fn1544(m, bM, do)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == do {
		k = bL
		l = e
		n = F
		o = z
		p = f
		q = B
		r = d
		s = bM
		t = bJ
		u = aT
		v = bK
		w = g
		x = dl
		y = do
		goto a
	}
	Z = jc
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(aT))) = Z
	*(*int32)(unsafe.Add(a, uint32(bK+32))) = Z
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = bL
	fy = Z + 4
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(fy))) = dp
	*(*int32)(unsafe.Add(a, uint32(Z))) = dp
	fz = fy
	fA = dp
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(bN+4))) = bO + 36
	bP = 0
	aa = bN + bO
	*(*int32)(unsafe.Add(a, uint32(aa+16))) = bP
	fC = 12
	fD = aa + fC
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	jg = *(*int32)(unsafe.Add(a, uint32(h+fC)))
	fF = jg + 56
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = fG + fE
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH
	*(*int32)(unsafe.Add(a, uint32(aa+40))) = bP
	*(*int64)(unsafe.Add(a, uint32(aa+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(aa+28))) = -1
	fI = aa + 24
	*(*int32)(unsafe.Add(a, uint32(fI))) = fG
	fJ = aa + 44
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	fK = jh & 240
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(fK)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bP
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	fL = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fL
	bQ = fL
	i = fD
	dq = fK
	bR = fI
	bS = bP
	bT = fH
	goto V
W:
	m.StepsLeft = b - 1
	Fn2407(m, h, bQ, B, g, i, 0, O)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		k = bQ
		l = e
		n = F
		o = z
		p = f
		q = B
		r = d
		s = i
		t = dq
		u = bR
		v = bS
		w = g
		x = bT
		y = 2
		goto a
	}
	goto X
Y:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fN = 0
	fO = base.B2i32(fM == fN)
	if fO == fN {
		goto cA
	}
	fQ = fO
	fR = bR
	fS = bT
cB:
	in = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = in
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = in
	jn = *(*int32)(unsafe.Add(a, uint32(g+28)))
	dt = jn
	bU = fQ
	az = fR
	aA = fS
	goto Z
cA:
	dr = N + 12
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	fP = ds + 4
	*(*int32)(unsafe.Add(a, uint32(fP))) = fM
	jl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(dr))) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(jm+8))) = ds
	fQ = dr
	fR = ds
	fS = fP
	goto cB
aa:
	if dt != 0 {
		fT = 0
		jp = *(*int32)(unsafe.Add(a, uint32(i+28)))
		bV = base.B2i32(jp == fT)
		du = fT
		goto ab
	}
	G = 0
	cJ = F
	R = z
	S = B
	cK = bU
	cL = az
	I = bS
	K = aA
	goto d
ac:
	if bV != 0 {
		aZ = bV
		a0 = F
		a1 = bU
		H = az
		D = du
		E = aA
		goto b
	}
	bW = 0
	jr = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(jr+136)))
	js = base.B2i32(aB == bW)
	if aB == bW {
		aZ = aB
		a0 = F
		a1 = js
		H = az
		D = bW
		E = aA
		goto b
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	jt = base.B2i32(fU&32 == 0)
	if fU&32 == 0 {
		goto cC
	}
	fV = aB + 8
cD:
	fW = *(*int32)(unsafe.Add(a, uint32(fV+4)))
	jv = base.B2i32(fW == 0)
	if fW == 0 {
		aZ = jv
		a0 = F
		a1 = jt
		H = az
		D = bW
		E = aA
		goto b
	}
	fX = O + 44
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	jw = *(*int32)(unsafe.Add(a, uint32(F+8)))
	jx = *(*int32)(unsafe.Add(a, uint32(fY+364)))
	bX = fX
	aU = jx
	ab = c + 32
	aC = fY + 332
	P = jw
	goto ad
cC:
	ju = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	fV = ju
	goto cD
ae:
	jz = m.G1
	if jz == 2 {
		goto cE
	}
	fZ = 0
cF:
	jG = m.G1
	if jG == 0 {
		goto cG
	}
cH:
	jK = m.G1
	f2 = 0
	if base.B2i32(jK == f2)|base.B2i32(fZ == f2) != 0 {
		goto cI
	}
cJ:
	jM = m.G1
	if jM == 0 {
		goto cK
	}
f:
	jS = m.G1
	if jS == 1 {
		k = bX
		l = e
		n = F
		o = z
		p = f
		q = B
		r = d
		s = i
		t = aU
		u = ab
		v = aC
		w = g
		x = P
		y = 3
		goto a
	}
	goto af
cL:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = 0
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	goto f
cE:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	fZ = jF
	goto cF
cG:
	f0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if !(uint32(f0) <= uint32(P)) {
		goto cH
	}
	aV = P - f0
	jH = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	bY = 0
	dv = jH - 1
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(uint32(dv-bY)>>1) + bY
	b0 = *(*int32)(unsafe.Add(a, uint32(f1+bZ<<2)))
	if b0 == aV {
		goto cN
	}
	jI = base.B2i32(uint32(b0) < uint32(aV))
	if uint32(b0) < uint32(aV) {
		goto cO
	}
	aW = bY
cP:
	if uint32(b0) < uint32(aV) {
		goto cQ
	}
	dw = bZ - 1
cR:
	if uint32(aW) <= uint32(dw) {
		bY = aW
		dv = dw
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + aU - 1
	jJ = *(*int32)(unsafe.Add(a, uint32(f1+aW<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aV - jJ
	goto f
cN:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = aU + bZ
	goto f
cO:
	aW = bZ + 1
	goto cP
cQ:
	dw = dv
	goto cR
cI:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		goto cL
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	f3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	jU = *(*int32)(unsafe.Add(a, uint32(F+12)))
	jV = *(*int32)(unsafe.Add(a, uint32(f3+364)))
	aD = jV
	U = c + 16
	Q = f3 + 332
	ac = jU
	goto ah
ai:
	jX = m.G1
	if jX == 2 {
		goto cS
	}
	f4 = 0
cT:
	j4 = m.G1
	if j4 == 0 {
		goto cU
	}
cV:
	j8 = m.G1
	f7 = 0
	if base.B2i32(j8 == f7)|base.B2i32(f4 == f7) != 0 {
		goto cW
	}
cX:
	ka = m.G1
	if ka == 0 {
		goto cY
	}
g:
	kg = m.G1
	if kg == 1 {
		k = aD
		l = e
		n = F
		o = z
		p = f
		q = B
		r = d
		s = i
		t = U
		u = Q
		v = ac
		w = g
		x = P
		y = 4
		goto a
	}
	goto aj
cZ:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = 0
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	goto g
cS:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	f4 = j3
	goto cT
cU:
	f5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if !(uint32(f5) <= uint32(ac)) {
		goto cV
	}
	aX = ac - f5
	j5 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	b1 = 0
	dx = j5 - 1
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(uint32(dx-b1)>>1) + b1
	b3 = *(*int32)(unsafe.Add(a, uint32(f6+b2<<2)))
	if b3 == aX {
		goto c1
	}
	j6 = base.B2i32(uint32(b3) < uint32(aX))
	if uint32(b3) < uint32(aX) {
		goto c2
	}
	aY = b1
c3:
	if uint32(b3) < uint32(aX) {
		goto c4
	}
	dy = b2 - 1
c5:
	if uint32(aY) <= uint32(dy) {
		b1 = aY
		dx = dy
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aY + aD - 1
	j7 = *(*int32)(unsafe.Add(a, uint32(f6+aY<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aX - j7
	goto g
c1:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + b2
	goto g
c2:
	aY = b2 + 1
	goto c3
c4:
	dy = dx
	goto c5
cW:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		goto cZ
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	qs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = qt
	goto al
am:
	dz = 0
	kj = m.G1
	if kj == 2 {
		goto c6
	}
	ad = F
	f8 = dz
	f9 = dz
c7:
	kr = m.G1
	if kr == 2 {
		goto c8
	}
	dB = dz
c9:
	ky = m.G1
	if ky == 0 {
		goto da
	}
	b4 = f8
	dC = f9
db:
	kB = m.G1
	gb = 0
	if base.B2i32(kB == gb)|base.B2i32(dB == gb) != 0 {
		goto dc
	}
	J = b4
dd:
	kE = m.G1
	if kE == 0 {
		goto de
	}
df:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(dB == 1) != 0 {
		goto dg
	}
dh:
	kI = m.G1
	if kI == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	kT = m.G1
	if kT == 1 {
		k = aD
		l = e
		n = F
		o = z
		p = f
		q = B
		r = d
		s = i
		t = U
		u = Q
		v = ac
		w = g
		x = P
		y = 5
		goto a
	}
	b5 = dF
	goto an
c6:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 12
	kn = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(dA)))
	kp = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	ad = ko
	f8 = kq
	f9 = kp
	goto c7
x:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = gj
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = ad
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = dC
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 12
	dF = 0
	goto h
c8:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	dB = kx
	goto c9
da:
	if !(0 <= ad+1073741824) {
		kz = *(*int32)(unsafe.Add(a, _consts[2]))
		kA = *(*int32)(unsafe.Add(a, _consts[1]))
		b4 = kA
		dC = kz
		goto db
	}
	ga = 1
	dF = ad<<(uint(ga)%32) | ga
	goto h
dc:
	m.StepsLeft = b - 1
	kC = Fn1440(m, b4, dC, 10, 20)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		gi = b4
		gj = 0
		goto x
	}
	J = kC
	goto dd
de:
	kF = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = kF&-253953 | 57344
	goto df
dg:
	m.StepsLeft = b - 1
	Fn4765(m, J)
	a = m.M
	b = m.StepsLeft
	gc = 1
	kH = m.G1
	if kH == gc {
		gi = J
		gj = gc
		goto x
	}
	goto dh
di:
	gd = ad >> 31
	ge = gd ^ ad - gd
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if dD&16384 != 0 {
		goto dj
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = ge
	gg = dD
	gh = 1
dk:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = gh
	if ad < 0 {
		goto dl
	}
dm:
	dF = J
	goto h
dj:
	gf = dD&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(J))) = gf
	gg = gf
	gh = ge
	goto dk
dl:
	*(*int32)(unsafe.Add(a, uint32(J))) = gg & -8193
	goto dm
ao:
	if e == 67 {
		goto dn
	}
	gk = 16793373
do:
	aE = c + 48
	aF = gk
	goto ap
dn:
	gk = 16833581
	goto do
aq:
	m.StepsLeft = b - 1
	kW = Fn2339(m, h, b5, aE, aF)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		k = b5
		l = e
		n = aE
		o = z
		p = f
		q = B
		r = d
		s = i
		t = aF
		u = Q
		v = ac
		w = g
		x = P
		y = 6
		goto a
	}
	b6 = kW
	goto ar
as:
	gl = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if gl != 0 {
		aZ = gl
		a0 = aE
		a1 = aF
		H = Q
		D = b6
		E = P
		goto b
	}
	G = 0
	cJ = aE
	R = z
	S = B
	cK = aF
	cL = Q
	I = b6
	K = P
	goto d
at:
	gm = g + 8
	gn = N + 12
	dG = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = dG
	*(*int32)(unsafe.Add(a, uint32(gn))) = g
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = g
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gp
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	b7 = base.B2i32(z == gp)
	ae = gm
	af = dG
	goto au
av:
	if b7 != 0 {
		dH = b7
		goto az
	}
	a2 = c + 32
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2271(m, h, z, a2, d, O)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		k = a2
		l = e
		n = ae
		o = z
		p = f
		q = B
		r = d
		s = i
		t = af
		u = H
		v = D
		w = g
		x = E
		y = 7
		goto a
	}
	goto ay
aA:
	if d != 0 {
		dN = dH
		ca = ae
		ag = af
		goto r
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5+52)))
	a3 = k6
	goto aB
aC:
	gq = k7
	goto aD
aE:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(j == 8) != 0 {
		goto dp
	}
	dL = a3
dq:
	lE = m.G1
	if lE != 0 {
		goto dr
	}
	gw = dL >> 1
ds:
	b9 = gw
	goto aF
dp:
	k9 = m.G1
	if k9 == 2 {
		goto dt
	}
	dI = h
du:
	lg = m.G1
	if lg == 2 {
		goto dv
	}
	gr = 0
dw:
	ln = m.G1
	if ln == 0 {
		goto dx
	}
	b8 = dI
dy:
	lp = m.G1
	gt = 0
	if base.B2i32(lp == gt)|base.B2i32(gr == gt) != 0 {
		goto dz
	}
	gu = b8
dA:
	ls = m.G1
	if ls == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lD = m.G1
	if lD == 1 {
		k = a3
		l = e
		n = ae
		o = z
		p = f
		q = B
		r = d
		s = i
		t = af
		u = H
		v = D
		w = g
		x = E
		y = 8
		goto a
	}
	dL = dK
	goto dq
dt:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	dI = lf
	goto du
dC:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = 0
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	gv = 4
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + gv
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = b8
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + gv
	dK = 0
	goto i
dv:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	gr = lm
	goto dw
dx:
	lo = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	dJ = *(*int32)(unsafe.Add(a, uint32(lo - -64)))
	if !(0 <= dJ+1073741824) {
		b8 = dJ
		goto dy
	}
	gs = 1
	dK = dJ<<(uint(gs)%32) | gs
	goto i
dz:
	m.StepsLeft = b - 1
	lq = Fn360(m, b8)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		goto dC
	}
	gu = lq
	goto dA
dB:
	dK = gu
	goto i
dr:
	gw = dL
	goto ds
aG:
	gx = 0
	m.StepsLeft = b - 1
	lG = Fn2244(m, h, b9, -1, 17, gx, gx)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		k = b9
		l = e
		n = ae
		o = z
		p = f
		q = B
		r = d
		s = i
		t = af
		u = H
		v = D
		w = g
		x = E
		y = 9
		goto a
	}
	a4 = lG
	goto aH
aI:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(a4+8))) = dM
	gy = dM + 4
	*(*int32)(unsafe.Add(a, uint32(gy))) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a4
	gz = gy
	gA = dM
	goto aJ
aK:
	lK = *(*int32)(unsafe.Add(a, uint32(i+28)))
	dO = lK
	goto aL
aM:
	if dO != 0 {
		lM = *(*int32)(unsafe.Add(a, uint32(h+8)))
		gB = *(*int32)(unsafe.Add(a, uint32(lM+136)))
		aG = gB
		cb = base.B2i32(gB == 0)
		goto aN
	}
	cF = 0
	en = ca
	cG = z
	cH = B
	eo = ag
	cI = H
	goto u
aO:
	if cb != 0 {
		d3 = aG
		d4 = cb
		d5 = z
		d6 = B
		cv = ag
		d7 = H
		goto t
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	gD = base.B2i32(gC&32 == 0)
	if gC&32 == 0 {
		goto dD
	}
	gE = aG + 8
dE:
	gF = *(*int32)(unsafe.Add(a, uint32(gE+4)))
	lP = base.B2i32(gF == 0)
	if gF == 0 {
		d3 = lP
		d4 = gD
		d5 = z
		d6 = B
		cv = ag
		d7 = H
		goto t
	}
	cc = base.B2i32(z == 0)
	dP = gD
	goto aP
dD:
	lO = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	gE = lO
	goto dE
aQ:
	if cc != 0 {
		gT = cc
		dU = dP
		dV = z
		ck = B
		dW = ag
		cl = H
		goto aZ
	}
	gG = O + 44
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	lR = *(*int32)(unsafe.Add(a, uint32(z+8)))
	lS = *(*int32)(unsafe.Add(a, uint32(gH+364)))
	cd = gG
	ah = c + 88
	aH = gH + 332
	ai = lS
	aj = lR
	goto aR
aS:
	lU = m.G1
	if lU == 2 {
		goto dF
	}
	gI = 0
dG:
	mb = m.G1
	if mb == 0 {
		goto dH
	}
dI:
	mf = m.G1
	gL = 0
	if base.B2i32(mf == gL)|base.B2i32(gI == gL) != 0 {
		goto dJ
	}
dK:
	mh = m.G1
	if mh == 0 {
		goto dL
	}
j:
	mn = m.G1
	if mn == 1 {
		k = cd
		l = e
		n = ah
		o = z
		p = f
		q = aH
		r = d
		s = i
		t = ai
		u = aj
		v = D
		w = g
		x = E
		y = 10
		goto a
	}
	goto aT
dM:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = 0
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	goto j
dF:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	ma = *(*int32)(unsafe.Add(a, uint32(lZ)))
	gI = ma
	goto dG
dH:
	gJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if !(uint32(gJ) <= uint32(aj)) {
		goto dI
	}
	a5 = aj - gJ
	mc = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	gK = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	ce = 0
	dQ = mc - 1
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(uint32(dQ-ce)>>1) + ce
	cg = *(*int32)(unsafe.Add(a, uint32(gK+cf<<2)))
	if cg == a5 {
		goto dO
	}
	md = base.B2i32(uint32(cg) < uint32(a5))
	if uint32(cg) < uint32(a5) {
		goto dP
	}
	a6 = ce
dQ:
	if uint32(cg) < uint32(a5) {
		goto dR
	}
	dR = cf - 1
dS:
	if uint32(a6) <= uint32(dR) {
		ce = a6
		dQ = dR
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + ai - 1
	me = *(*int32)(unsafe.Add(a, uint32(gK+a6<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = a5 - me
	goto j
dO:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + cf
	goto j
dP:
	a6 = cf + 1
	goto dQ
dR:
	dR = dQ
	goto dS
dJ:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		goto dM
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gM = *(*int32)(unsafe.Add(a, uint32(cd)))
	mp = *(*int32)(unsafe.Add(a, uint32(z+12)))
	mq = *(*int32)(unsafe.Add(a, uint32(gM+364)))
	a7 = mq
	ak = c + 80
	aI = mp
	al = gM + 332
	goto aV
aW:
	ms = m.G1
	if ms == 2 {
		goto dT
	}
	gN = 0
dU:
	mz = m.G1
	if mz == 0 {
		goto dV
	}
dW:
	mD = m.G1
	gQ = 0
	if base.B2i32(mD == gQ)|base.B2i32(gN == gQ) != 0 {
		goto dX
	}
dY:
	mF = m.G1
	if mF == 0 {
		goto dZ
	}
k:
	mL = m.G1
	if mL == 1 {
		k = a7
		l = e
		n = ak
		o = aI
		p = f
		q = al
		r = d
		s = i
		t = ai
		u = aj
		v = D
		w = g
		x = E
		y = 11
		goto a
	}
	goto aX
d0:
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = 0
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 4
	goto k
dT:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 4
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	gN = my
	goto dU
dV:
	gO = *(*int32)(unsafe.Add(a, uint32(al)))
	if !(uint32(gO) <= uint32(aI)) {
		goto dW
	}
	a8 = aI - gO
	mA = *(*int32)(unsafe.Add(a, uint32(al+4)))
	gP = *(*int32)(unsafe.Add(a, uint32(al+12)))
	ch = 0
	dS = mA - 1
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(uint32(dS-ch)>>1) + ch
	cj = *(*int32)(unsafe.Add(a, uint32(gP+ci<<2)))
	if cj == a8 {
		goto d2
	}
	mB = base.B2i32(uint32(cj) < uint32(a8))
	if uint32(cj) < uint32(a8) {
		goto d3
	}
	a9 = ch
d4:
	if uint32(cj) < uint32(a8) {
		goto d5
	}
	dT = ci - 1
d6:
	if uint32(a9) <= uint32(dT) {
		ch = a9
		dS = dT
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a9 + a7 - 1
	mC = *(*int32)(unsafe.Add(a, uint32(gP+a9<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a8 - mC
	goto k
d2:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7 + ci
	goto k
d3:
	a9 = ci + 1
	goto d4
d5:
	dT = dS
	goto d6
dX:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		goto d0
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	qu = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = qu
	gR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gS
	bd = gR
	d1 = gS
	d2 = aI
	cq = al
	cr = ai
	cs = aj
	goto s
a0:
	cm = gT
	goto a1
a2:
	if cm != 0 {
		gZ = cm
		g0 = dU
		g1 = dV
		g2 = ck
		goto a7
	}
	gU = *(*int32)(unsafe.Add(a, uint32(O+44)))
	mP = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	mQ = *(*int32)(unsafe.Add(a, uint32(gU+364)))
	ba = mQ
	V = c + 88
	am = gU + 332
	aJ = mP
	goto a3
a4:
	mS = m.G1
	if mS == 2 {
		goto d7
	}
	gV = 0
d8:
	mZ = m.G1
	if mZ == 0 {
		goto d9
	}
ea:
	m3 = m.G1
	gY = 0
	if base.B2i32(m3 == gY)|base.B2i32(gV == gY) != 0 {
		goto eb
	}
ec:
	m5 = m.G1
	if m5 == 0 {
		goto ed
	}
l:
	nb = m.G1
	if nb == 1 {
		k = ba
		l = e
		n = V
		o = am
		p = f
		q = aJ
		r = d
		s = i
		t = dW
		u = cl
		v = D
		w = g
		x = E
		y = 12
		goto a
	}
	goto a5
ee:
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = 0
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 4
	goto l
d7:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 4
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	gV = mY
	goto d8
d9:
	gW = *(*int32)(unsafe.Add(a, uint32(am)))
	if !(uint32(gW) <= uint32(aJ)) {
		goto ea
	}
	bb = aJ - gW
	m0 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	gX = *(*int32)(unsafe.Add(a, uint32(am+12)))
	cn = 0
	dX = m0 - 1
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(uint32(dX-cn)>>1) + cn
	cp = *(*int32)(unsafe.Add(a, uint32(gX+co<<2)))
	if cp == bb {
		goto eg
	}
	m1 = base.B2i32(uint32(cp) < uint32(bb))
	if uint32(cp) < uint32(bb) {
		goto eh
	}
	bc = cn
ei:
	if uint32(cp) < uint32(bb) {
		goto ej
	}
	dY = co - 1
ek:
	if uint32(bc) <= uint32(dY) {
		cn = bc
		dX = dY
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bc + ba - 1
	m2 = *(*int32)(unsafe.Add(a, uint32(gX+bc<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bb - m2
	goto l
eg:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + co
	goto l
eh:
	bc = co + 1
	goto ei
ej:
	dY = dX
	goto ek
eb:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		goto ee
	}
	goto ec
ed:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dZ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d0
	bd = dZ
	d1 = V
	d2 = am
	cq = aJ
	cr = d0
	cs = cl
	goto s
a8:
	qv = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = qw
	ne = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g3 = ne
	goto a9
ba:
	if e == 67 {
		goto el
	}
	g4 = 16839497
em:
	ct = c + 16
	cu = g4
	goto bb
el:
	g4 = 16821809
	goto em
bc:
	m.StepsLeft = b - 1
	Fn2340(m, h, N, ct, bd, 0, cu, D)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		k = bd
		l = e
		n = ct
		o = cu
		p = f
		q = cq
		r = d
		s = i
		t = cr
		u = cs
		v = D
		w = g
		x = E
		y = 13
		goto a
	}
	goto bd
be:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if nj&4 != 0 {
		goto en
	}
	d8 = 0
eo:
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+32)))
	g5 = *(*int32)(unsafe.Add(a, uint32(d9+4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(d9+8)))
	aK = g6
	cw = base.B2i32(uint32(g6) < uint32(g5+36))
	cx = d8
	W = d9
	cy = g5
	goto bf
en:
	nk = *(*int32)(unsafe.Add(a, uint32(h+12)))
	d8 = nk
	goto eo
bg:
	if cw == 0 {
		goto ep
	}
	if uint32(aK) <= 35 {
		goto eq
	}
	ea = aK
	g8 = cv
er:
	cA = ea
	cB = ea + 12
	eb = g8
	goto bh
ep:
	hf = aK
	hg = cw
	cC = W
	cD = cy
	goto bm
eq:
	cz = aK
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = cz << 1
	if uint32(cz) < 18 {
		cz = g7
		goto es
	}
	ea = g7
	g8 = cz
	goto er
bi:
	g9 = 1
	m.StepsLeft = b - 1
	nn = Fn1544(m, cB, g9)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == g9 {
		k = cA
		l = e
		n = cB
		o = cx
		p = f
		q = W
		r = d
		s = i
		t = eb
		u = cy
		v = D
		w = g
		x = E
		y = 14
		goto a
	}
	an = nn
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(W))) = an
	*(*int32)(unsafe.Add(a, uint32(cx+32))) = an
	ha = an + 8
	*(*int32)(unsafe.Add(a, uint32(ha))) = cA
	hb = an + 4
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(hb))) = ec
	*(*int32)(unsafe.Add(a, uint32(an))) = ec
	hc = hb
	hd = ha
	he = ec
	goto bl
bn:
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = cD + 36
	ao = cC + cD
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(ao+16))) = hh
	hi = 12
	ed = ao + hi
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(ed))) = hj
	nr = *(*int32)(unsafe.Add(a, uint32(h+hi)))
	hk = nr + 56
	ee = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = ee + hj
	hl = ao + 40
	*(*int32)(unsafe.Add(a, uint32(hl))) = hh
	*(*int64)(unsafe.Add(a, uint32(ao+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(ao+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(ao+24))) = ee
	ef = ao + 44
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	hm = ns & 240
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(hm)
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	be = ed
	eg = hm
	eh = ee
	ei = ef
	ap = hl
	goto bo
bp:
	hn = 1
	m.StepsLeft = b - 1
	nu = Fn2247(m, h, bE, bD, 71, hn, c)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == hn {
		k = be
		l = e
		n = eg
		o = eh
		p = f
		q = W
		r = d
		s = i
		t = ei
		u = ap
		v = D
		w = g
		x = E
		y = 15
		goto a
	}
	aq = nu
	goto bq
br:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = cE
	*(*int32)(unsafe.Add(a, uint32(cE+4))) = aq
	nx = *(*int32)(unsafe.Add(a, uint32(ap)))
	ej = nx + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ej
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aq
	if d != 0 {
		cF = be
		en = ej
		cG = cE
		cH = W
		eo = aq
		cI = ap
		goto u
	}
	ek = ej
	el = cE
	goto bs
bt:
	ho = 0
	m.StepsLeft = b - 1
	nz = Fn2244(m, h, bE, bD, 39, ho, ho)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		k = be
		l = e
		n = ek
		o = el
		p = f
		q = W
		r = d
		s = i
		t = aq
		u = ap
		v = D
		w = g
		x = E
		y = 16
		goto a
	}
	bf = nz
	goto bu
bv:
	em = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(bf+8))) = em
	hp = em + 4
	*(*int32)(unsafe.Add(a, uint32(hp))) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	hq = hp
	hr = em
	goto bw
bx:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	nD = base.B2i32(bg == 0)
	if bg == 0 {
		G = cF
		cJ = nD
		R = cG
		S = cH
		cK = bg
		cL = cI
		I = D
		K = E
		goto d
	}
	ep = N + 12
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq+4))) = bg
	nE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ep))) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hs = nF + 8
	*(*int32)(unsafe.Add(a, uint32(hs))) = eq
	ht = hs
	hu = eq
	hv = bg
	hw = ep
	goto by
bz:
	nH = *(*int32)(unsafe.Add(a, uint32(i+28)))
	er = base.B2i32(nH == 0)
	goto bA
bB:
	if er != 0 {
		goto e
	}
	es = N + 12
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = et
	*(*int32)(unsafe.Add(a, uint32(es))) = i
	*(*int32)(unsafe.Add(a, uint32(et+4))) = i
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hx
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	cM = base.B2i32(f == hx)
	ar = es
	T = et
	goto bC
bD:
	if cM != 0 {
		eu = cM
		goto bH
	}
	bh = c + 32
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn2271(m, h, f, bh, d, O)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		k = G
		l = e
		n = bh
		o = R
		p = f
		q = S
		r = d
		s = i
		t = ar
		u = T
		v = I
		w = g
		x = K
		y = 17
		goto a
	}
	goto bG
bI:
	if d != 0 {
		eB = eu
		eC = i
		bk = ar
		goto v
	}
	nO = *(*int32)(unsafe.Add(a, uint32(h+12)))
	hy = nO + 52
	nP = *(*int32)(unsafe.Add(a, uint32(hy)))
	cN = hy
	bi = nP
	goto bJ
bK:
	hz = nQ
	goto bL
bM:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(j == 18) != 0 {
		goto et
	}
	ey = cN
eu:
	on = m.G1
	if on != 0 {
		goto ev
	}
	hF = ey >> 1
ew:
	ez = ey
	cP = hF
	goto bN
et:
	nS = m.G1
	if nS == 2 {
		goto ex
	}
	ev = h
ey:
	nZ = m.G1
	if nZ == 2 {
		goto ez
	}
	hA = 0
eA:
	n6 = m.G1
	if n6 == 0 {
		goto eB
	}
	cO = ev
eC:
	n8 = m.G1
	hC = 0
	if base.B2i32(n8 == hC)|base.B2i32(hA == hC) != 0 {
		goto eD
	}
	hD = cO
eE:
	ob = m.G1
	if ob == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	om = m.G1
	if om == 1 {
		k = G
		l = e
		n = cN
		o = R
		p = f
		q = S
		r = d
		s = bi
		t = ar
		u = T
		v = I
		w = g
		x = K
		y = 18
		goto a
	}
	ey = ex
	goto eu
ex:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	ev = nY
	goto ey
eG:
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(od))) = 0
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	hE = 4
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + hE
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = cO
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + hE
	ex = 0
	goto m
ez:
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 - 4
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	hA = n5
	goto eA
eB:
	n7 = *(*int32)(unsafe.Add(a, uint32(ev+8)))
	ew = *(*int32)(unsafe.Add(a, uint32(n7 - -64)))
	if !(0 <= ew+1073741824) {
		cO = ew
		goto eC
	}
	hB = 1
	ex = ew<<(uint(hB)%32) | hB
	goto m
eD:
	m.StepsLeft = b - 1
	n9 = Fn360(m, cO)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		goto eG
	}
	hD = n9
	goto eE
eF:
	ex = hD
	goto m
ev:
	hF = bi
	goto ew
bO:
	hG = 0
	m.StepsLeft = b - 1
	op = Fn2244(m, h, cP, -1, 17, hG, hG)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		k = G
		l = e
		n = ez
		o = R
		p = f
		q = S
		r = d
		s = cP
		t = ar
		u = T
		v = I
		w = g
		x = K
		y = 19
		goto a
	}
	bj = op
	goto bP
bQ:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(bj+8))) = eA
	hH = eA + 4
	*(*int32)(unsafe.Add(a, uint32(hH))) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bj
	hI = hH
	hJ = eA
	goto bR
bS:
	ot = *(*int32)(unsafe.Add(a, uint32(g+28)))
	eD = base.B2i32(ot == 0)
	goto bT
bU:
	if eD != 0 {
		goto c
	}
	ov = *(*int32)(unsafe.Add(a, uint32(h+8)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ov+136)))
	if cQ == 0 {
		goto c
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+1)))
	if ow&32 != 0 {
		goto eH
	}
	ox = *(*int32)(unsafe.Add(a, uint32(cQ+16)))
	eE = ox
eI:
	hK = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	oy = base.B2i32(hK == 0)
	if hK == 0 {
		goto c
	}
	eF = oy
	eG = eE
	goto bV
eH:
	eE = cQ + 8
	goto eI
bW:
	if f != 0 {
		oB = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
		cR = base.B2i32(oB != 47)
		goto bX
	}
	qx = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = qy
	oA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = eF
	eX = R
	eY = f
	eZ = S
	e0 = d
	c8 = oA
	e1 = bk
	e2 = g
	goto w
bY:
	if cR != 0 {
		hX = cR
		hY = R
		bs = f
		hZ = S
		h0 = eG
		h1 = bk
		cZ = g
		goto b7
	}
	hL = O + 44
	eH = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if hM != 0 {
		goto eJ
	}
	eI = f
eK:
	oD = *(*int32)(unsafe.Add(a, uint32(eI+8)))
	oE = *(*int32)(unsafe.Add(a, uint32(eH+364)))
	as = c + 88
	aL = eH + 332
	bl = oD
	bm = oE
	cS = hL
	bn = eH
	aM = eI
	goto bZ
eJ:
	eI = hM
	goto eK
b0:
	oG = m.G1
	if oG == 2 {
		goto eL
	}
	hN = 0
eM:
	oN = m.G1
	if oN == 0 {
		goto eN
	}
eO:
	oR = m.G1
	hQ = 0
	if base.B2i32(oR == hQ)|base.B2i32(hN == hQ) != 0 {
		goto eP
	}
eQ:
	oT = m.G1
	if oT == 0 {
		goto eR
	}
n:
	oZ = m.G1
	if oZ == 1 {
		k = G
		l = e
		n = as
		o = aL
		p = bl
		q = bm
		r = d
		s = cS
		t = bn
		u = T
		v = I
		w = aM
		x = K
		y = 20
		goto a
	}
	goto b1
eS:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	goto n
eL:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 4
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	hN = oM
	goto eM
eN:
	hO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if !(uint32(hO) <= uint32(bl)) {
		goto eO
	}
	bo = bl - hO
	oO = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	hP = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	cT = 0
	eJ = oO - 1
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(uint32(eJ-cT)>>1) + cT
	cV = *(*int32)(unsafe.Add(a, uint32(hP+cU<<2)))
	if cV == bo {
		goto eU
	}
	oP = base.B2i32(uint32(cV) < uint32(bo))
	if uint32(cV) < uint32(bo) {
		goto eV
	}
	bp = cT
eW:
	if uint32(cV) < uint32(bo) {
		goto eX
	}
	eK = cU - 1
eY:
	if uint32(bp) <= uint32(eK) {
		cT = bp
		eJ = eK
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bp + bm - 1
	oQ = *(*int32)(unsafe.Add(a, uint32(hP+bp<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bo - oQ
	goto n
eU:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = bm + cU
	goto n
eV:
	bp = cU + 1
	goto eW
eX:
	eK = eJ
	goto eY
eP:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		goto eS
	}
	goto eQ
eR:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	eL = *(*int32)(unsafe.Add(a, uint32(cS)))
	o1 = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	o2 = *(*int32)(unsafe.Add(a, uint32(eL+364)))
	at = c + 80
	au = eL + 332
	aN = o1
	aO = o2
	eM = eL
	goto b3
b4:
	o4 = m.G1
	if o4 == 2 {
		goto eZ
	}
	hR = 0
e0:
	pb = m.G1
	if pb == 0 {
		goto e1
	}
e2:
	pf = m.G1
	hU = 0
	if base.B2i32(pf == hU)|base.B2i32(hR == hU) != 0 {
		goto e3
	}
e4:
	ph = m.G1
	if ph == 0 {
		goto e5
	}
o:
	pn = m.G1
	if pn == 1 {
		k = G
		l = e
		n = at
		o = au
		p = aN
		q = aO
		r = d
		s = eM
		t = bn
		u = T
		v = I
		w = aM
		x = K
		y = 21
		goto a
	}
	goto b5
e6:
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = 0
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm + 4
	goto o
eZ:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 4
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	hR = pa
	goto e0
e1:
	hS = *(*int32)(unsafe.Add(a, uint32(au)))
	if !(uint32(hS) <= uint32(aN)) {
		goto e2
	}
	bq = aN - hS
	pc = *(*int32)(unsafe.Add(a, uint32(au+4)))
	hT = *(*int32)(unsafe.Add(a, uint32(au+12)))
	cW = 0
	eN = pc - 1
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(uint32(eN-cW)>>1) + cW
	cY = *(*int32)(unsafe.Add(a, uint32(hT+cX<<2)))
	if cY == bq {
		goto e8
	}
	pd = base.B2i32(uint32(cY) < uint32(bq))
	if uint32(cY) < uint32(bq) {
		goto e9
	}
	br = cW
fa:
	if uint32(cY) < uint32(bq) {
		goto fb
	}
	eO = cX - 1
fc:
	if uint32(br) <= uint32(eO) {
		cW = br
		eN = eO
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = br + aO - 1
	pe = *(*int32)(unsafe.Add(a, uint32(hT+br<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bq - pe
	goto o
e8:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = aO + cX
	goto o
e9:
	br = cX + 1
	goto fa
fb:
	eO = eN
	goto fc
e3:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		goto e6
	}
	goto e4
e5:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	qz = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = qz
	hV = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hW
	eW = hW
	eX = au
	eY = aN
	eZ = aO
	e0 = d
	c8 = hV
	e1 = bn
	e2 = aM
	goto w
b8:
	h2 = O + 44
	eP = *(*int32)(unsafe.Add(a, uint32(h2)))
	pq = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	pr = *(*int32)(unsafe.Add(a, uint32(eP+364)))
	av = c + 88
	aP = eP + 332
	bt = pq
	aQ = pr
	c0 = h2
	c1 = eP
	goto b9
ca:
	pt = m.G1
	if pt == 2 {
		goto fd
	}
	h3 = 0
fe:
	pA = m.G1
	if pA == 0 {
		goto ff
	}
fg:
	pE = m.G1
	h6 = 0
	if base.B2i32(pE == h6)|base.B2i32(h3 == h6) != 0 {
		goto fh
	}
fi:
	pG = m.G1
	if pG == 0 {
		goto fj
	}
p:
	pM = m.G1
	if pM == 1 {
		k = G
		l = e
		n = av
		o = aP
		p = bs
		q = bt
		r = aQ
		s = c0
		t = c1
		u = T
		v = I
		w = cZ
		x = K
		y = 22
		goto a
	}
	goto cb
fk:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = 0
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 4
	goto p
fd:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 4
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	h3 = pz
	goto fe
ff:
	h4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if !(uint32(h4) <= uint32(bt)) {
		goto fg
	}
	bu = bt - h4
	pB = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	c2 = 0
	eQ = pB - 1
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = int32(uint32(eQ-c2)>>1) + c2
	c4 = *(*int32)(unsafe.Add(a, uint32(h5+c3<<2)))
	if c4 == bu {
		goto fm
	}
	pC = base.B2i32(uint32(c4) < uint32(bu))
	if uint32(c4) < uint32(bu) {
		goto fn
	}
	bv = c2
fo:
	if uint32(c4) < uint32(bu) {
		goto fp
	}
	eR = c3 - 1
fq:
	if uint32(bv) <= uint32(eR) {
		c2 = bv
		eQ = eR
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bv + aQ - 1
	pD = *(*int32)(unsafe.Add(a, uint32(h5+bv<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bu - pD
	goto p
fm:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = aQ + c3
	goto p
fn:
	bv = c3 + 1
	goto fo
fp:
	eR = eQ
	goto fq
fh:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		goto fk
	}
	goto fi
fj:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	eS = *(*int32)(unsafe.Add(a, uint32(c0)))
	pO = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	pP = *(*int32)(unsafe.Add(a, uint32(eS+364)))
	aw = c + 80
	aR = eS + 332
	bw = pO
	bx = pP
	eT = eS
	goto cd
ce:
	pR = m.G1
	if pR == 2 {
		goto fr
	}
	h7 = 0
fs:
	pY = m.G1
	if pY == 0 {
		goto ft
	}
fu:
	p2 = m.G1
	ia = 0
	if base.B2i32(p2 == ia)|base.B2i32(h7 == ia) != 0 {
		goto fv
	}
fw:
	p4 = m.G1
	if p4 == 0 {
		goto fx
	}
q:
	qa = m.G1
	if qa == 1 {
		k = G
		l = e
		n = aw
		o = aR
		p = bw
		q = bx
		r = aQ
		s = eT
		t = c1
		u = T
		v = I
		w = cZ
		x = K
		y = 23
		goto a
	}
	goto cf
fy:
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = 0
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 4
	goto q
fr:
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU - 4
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	h7 = pX
	goto fs
ft:
	h8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if !(uint32(h8) <= uint32(bw)) {
		goto fu
	}
	by = bw - h8
	pZ = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	h9 = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	c5 = 0
	eU = pZ - 1
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(uint32(eU-c5)>>1) + c5
	c7 = *(*int32)(unsafe.Add(a, uint32(h9+c6<<2)))
	if c7 == by {
		goto fA
	}
	p0 = base.B2i32(uint32(c7) < uint32(by))
	if uint32(c7) < uint32(by) {
		goto fB
	}
	bz = c5
fC:
	if uint32(c7) < uint32(by) {
		goto fD
	}
	eV = c6 - 1
fE:
	if uint32(bz) <= uint32(eV) {
		c5 = bz
		eU = eV
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bz + bx - 1
	p1 = *(*int32)(unsafe.Add(a, uint32(h9+bz<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = by - p1
	goto q
fA:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = bx + c6
	goto q
fB:
	bz = c6 + 1
	goto fC
fD:
	eV = eU
	goto fE
fv:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		goto fy
	}
	goto fw
fx:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	qA = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = qA
	ib = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ic
	id = ic
	ie = ib
	goto ch
ci:
	if e == 67 {
		goto fF
	}
	ig = 16821809
fG:
	e3 = ig
	e4 = c + 16
	goto cj
fF:
	ig = 16839497
	goto fG
ck:
	ih = 1
	m.StepsLeft = b - 1
	Fn2340(m, h, N, e4, c8, ih, e3, I)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == ih {
		k = G
		l = e3
		n = e4
		o = eX
		p = eY
		q = eZ
		r = e0
		s = c8
		t = e1
		u = T
		v = I
		w = e2
		x = K
		y = 24
		goto a
	}
	goto c
cl:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ii == 0 {
		goto e
	}
	ij = N + 12
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik+4))) = ii
	qg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ij))) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(qh+8))) = ik
	goto e
cm:
	if G != 0 {
		goto fH
	}
fI:
	m.G0 = c + 96
	goto cn
fH:
	il = N + 12
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = im
	*(*int32)(unsafe.Add(a, uint32(il))) = G
	*(*int32)(unsafe.Add(a, uint32(im+4))) = G
	goto fI
}
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2269(m, cg, O, hT)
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
	oi = Fn605(m, ck)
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
	ol = *(*int32)(unsafe.Add(a, _consts[17]))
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
	om = *(*int32)(unsafe.Add(a, uint32(h1*12)+uint32(_consts[18])))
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
	oR = *(*int32)(unsafe.Add(a, _consts[4]))
	eR = oR
	goto dW
dX:
	m.StepsLeft = b - 1
	oT = Fn169(m, eR, cp)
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
	pz = Fn3998(m, eY, ct, eW, eX)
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
	pN = Fn183(m, a5, cv)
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
	Fn5941(m, 16783780, 16864100, 63, 16841497)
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
	cH = 16804314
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
	i1 = *(*int32)(unsafe.Add(a, _consts[30]))
	if i1 != 0 {
		fe = i1
		goto z
	}
	i2 = 0
	qI = *(*int32)(unsafe.Add(a, _consts[1]))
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
	qN = Fn1023(m, cG, cF, fc, cH, bz)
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
	qQ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ff
	qR = *(*int32)(unsafe.Add(a, _consts[33]))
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
	ra = Fn4948(m, fj, fk, fl, fm, i7)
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
	cN = 16804314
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
	jg = *(*int32)(unsafe.Add(a, _consts[30]))
	if jg != 0 {
		fr = jg
		goto E
	}
	jh = 0
	rV = *(*int32)(unsafe.Add(a, _consts[1]))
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
	r0 = Fn1023(m, cM, cL, fp, cN, bA)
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
	r3 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = fs
	r4 = *(*int32)(unsafe.Add(a, _consts[33]))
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
	sn = Fn4948(m, fw, fx, fy, fz, jm)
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
	s6 = Fn3145(m)
	a = m.M
	b = m.StepsLeft
	jB = *(*int32)(unsafe.Add(a, _consts[34]))
	fE = 0
	jC = jB
	jD = base.B2i32(s6 == jB)
	goto fc
fd:
	if jD == 0 {
		goto fk
	}
fl:
	ta = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	tb = Fn6009(m, ta)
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
	td = Fn5925(m, cS)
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
	aC = 16871687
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
	Fn5922(m)
	a = m.M
	b = m.StepsLeft
	tJ = m.G1
	if tJ == 1 {
		goto ft
	}
	goto fr
fs:
	m.StepsLeft = b - 1
	jM = Fn6040(m, aC, 61)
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
	fH = *(*int32)(unsafe.Add(a, _consts[36]))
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
	tM = Fn6047(m, aC, fI, fG)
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
	t7 = Fn2312(m, d, cW)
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
	Fn5941(m, 16783780, 16864100, 63, 16841497)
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
	j8 = 16938476
fR:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j8
	c7 = c + 96
	bK = c + 32
	aD = j7
	goto bJ
fQ:
	j8 = 16804892
	goto fR
bK:
	bL = 0
	uC = m.G1
	if uC == 2 {
		goto fS
	}
	G = c7
	c8 = 16929554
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
	uX = Fn6024(m, fY, fY, c8, bk)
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
	kj = Fn6055(m, u1, kh)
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
	u4 = Fn6024(m, f1, f2, c8, bk)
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
	Fn5547(m, c+96, 10)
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
	Fn5941(m, 16783780, 16864100, 63, 16841497)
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
	dj = 16802607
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
	v7 = Fn6024(m, gc, gc, dj, bn)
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
	kL = Fn6055(m, wb, kJ)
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
	we = Fn6024(m, gf, gg, dj, bn)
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
	Fn5941(m, 16783780, 16864100, 63, 16841497)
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
	dt = 16802607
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
	xi = Fn6024(m, gs, gs, dt, bp)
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
	la = Fn6055(m, xm, k8)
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
	xp = Fn6024(m, gv, gw, dt, bp)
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
	xF = Fn2312(m, d, T)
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
	Fn5547(m, lh, 10)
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
	Fn2313(m, d, dz, dA, S, 0)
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
	xM = *(*int32)(unsafe.Add(a, _consts[6]))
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
	x9 = Fn3997(m, dD, dE)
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
	yd = Fn2836(m, gC, gB, gy)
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
	Fn6053(m, yr)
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
	Fn2313(m, dG, dI, dJ, dH, lt)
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
	yT = Fn3998(m, gO, dO, gM, gN)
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
	y7 = *(*int32)(unsafe.Add(a, _consts[37]))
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
	zr = Fn4050(m, dT)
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
	zv = Fn2836(m, gT, dV, gQ)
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
	zJ = *(*int32)(unsafe.Add(a, _consts[38]))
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
	z6 = Fn3998(m, gX, dY, gV, gW)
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
	Ak = Fn4342(m, 16828788, 5)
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
	Fn4019(m, au)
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
	Fn4817(m, au, g0, d1)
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
	Fn1119(m, au)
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
	Fn6053(m, AY)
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
	A2 = Fn1441(m, ea, 4)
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
	Bd = Fn4341(m, eg, ef, b3)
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
	By = Fn1509(m, 32)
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
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 17207584
	goto iF
iG:
	m.StepsLeft = b - 1
	BD = Fn1509(m, 48)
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
	BY = Fn3947(m, em, ca, b9)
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
	Cm = Fn642(m)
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
	Cp = *(*int32)(unsafe.Add(a, _consts[17]))
	if Cp <= mP {
		hn = ep
		goto X
	}
	Cq = *(*int32)(unsafe.Add(a, uint32(mP*12)+uint32(_consts[18])))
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
	CV = *(*int32)(unsafe.Add(a, _consts[6]))
	eu = CV
	goto i0
i1:
	mU = 0
	m.StepsLeft = b - 1
	Fn1016(m, eu, 16820950, mU)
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
	C1 = Fn6046(m, cc)
	a = m.M
	b = m.StepsLeft
	hs = C1
	ht = C0
	goto i6
i7:
	m.StepsLeft = b - 1
	C3 = Fn3998(m, ht, cc, hs, es)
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
	Dh = *(*int32)(unsafe.Add(a, _consts[39]))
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
	DB = Fn4050(m, ey)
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
	DF = Fn2836(m, hy, eA, hv)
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
	DT = Fn4342(m, 16828788, 5)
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
	Fn4019(m, ax)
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
	Fn4817(m, ax, hC, hD)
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
	Fn1119(m, ax)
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
	Fn1035(m, 16913817, eO)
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
func Fn2367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	hF = Fn2254(m, e, O, d, eu)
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
	hT = Fn4936(m, X, bG, G, Y)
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
	Fn1499(m, e, j)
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
	Fn1499(m, e, j)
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
	h8 = Fn2244(m, e, bb, bH, 42, eS, eS)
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
	id = Fn2247(m, e, bb, cf, 44, eU, cg)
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
	R = Fn6052(m, 24)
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
	is = Fn4936(m, Z, bI, aM, bJ)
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
	Fn1499(m, e, E)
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
	iG = Fn4936(m, bM, bN, aN, aq)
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
	Fn1499(m, e, aa)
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
	Fn1499(m, e, f)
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
	iU = Fn2244(m, e, S, T, 42, fo, fo)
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
	iZ = Fn2247(m, e, S, T, 35, fv, cq)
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
	i3 = Fn2244(m, e, S, T, 42, fC, fC)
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
	i8 = Fn2247(m, e, S, T, 34, fL, c)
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
	jh = Fn2244(m, e, cx, cy, 39, fU, fU)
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
	jo = Fn2244(m, e, cC, cB, 39, fV, fV)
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
	jx = Fn2244(m, e, cF, cG, 39, gc, gc)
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
	jF = Fn2346(m, e, aW, a1, a0, aX, d, ad, gn)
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
	jO = Fn2254(m, P, au, d, gt)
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
	N = Fn6052(m, 24)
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
	j1 = Fn2244(m, P, b8, b9, 39, gI, gI)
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
	j6 = Fn2254(m, bo, bq, d, gL)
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
	Fn1035(m, 16836285, 0)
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
	Fn1035(m, 16836285, 0)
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
func Fn2422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ck, cl, cm, cn, co, w, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, f, aB, Y, H, v, aC, bi, bj, bk, aD, aE, cA, cB, cC int32
	var cD, cE, cF, cG, h, cH, cI, bl, bm, cJ, cK, Z, I, aa, g, cL int32
	var bn, cM, cN, cO, cP, cQ, cR, cS, bo, cT, bp, ad, cU, cV, ae, aF int32
	var af, ag, cW, ah, aG, cX, bq, cY, cZ, c0, c1, c2, c3, c4, aH, c5 int32
	var d, c6, br, c7, c8, c9, aI, aJ, bs, bt, J, ai, aK, K, e, aj int32
	var da, aL, bu, aM, ak, al, db, aN, dc, dd, D, de, bv, bw, aO, bx int32
	var by, bz, bA, am, bB, an, df, z, bC, bD, bE, bF, dg, bG, bH, bI int32
	var aP, dh, bJ, aQ, E, u, aR, i, di, bK, dj, dk, L, dl, aS, bL int32
	var c, ao, dm, bM, dn, do, N, dp, bN, dq, ap, dr, bO, ds, dt, F int32
	var du, aT, bP, aU, aq, dv, bQ, dw, dx, dy, dz, dA, aV, dB, dC, dD int32
	var ar, ab, bR, dE, dF, dG, dH, dI, dJ, dK, aW, dL, dM, bS, y, dN int32
	var bT, aX, dO, bU, dP, dQ, as, dR, dS, at, dT, bV, dU, bW, dV, bX int32
	var dW, bY, bZ, dX, dY, dZ, d0, d1, d2, aY, d3, d4, d5, b0, d6, aZ int32
	var d7, au, d8, b1, d9, ea, O, eb, a0, av, a1, ec, b2, ed, ee, P int32
	var ef, a2, aw, a3, eg, b3, eh, ei, Q, ej, a4, b4, a5, a6, ek, b5 int32
	var b6, el, em, R, en, b7, b8, ax, S, eo, b9, ep, eq, T, er, a7 int32
	var ay, a8, es, ca, et, eu, U, ev, a9, A, G, ew, cb, ex, ey, V int32
	var ez, ba, bb, eA, cc, eB, eC, W, eD, bc, bd, eE, cd, eF, eG, B int32
	var eH, be, ce, az, eI, cf, eJ, eK, X, eL, bf, bg, eM, cg, eN, eO int32
	var ac, eP, bh, ch, eQ, ci, eR, eS, aA, eT, cj, j, k, l, n, o int32
	var p, q, r, s, t, eU, eV, eW, eX, eY, eZ, x, e0, e1, e2 int32
	_ = cW
	C = 0
	ck = m.G1
	if ck == 2 {
		goto f
	}
	f = l0
	aB = l1
	Y = l2
	H = l3
	v = l4
	aC = C
	bi = C
	bj = C
	bk = C
	aD = C
	aE = C
g:
	cA = m.G1
	if cA == 2 {
		goto h
	}
	h = C
i:
	cH = m.G1
	if cH == 0 {
		goto j
	}
	Z = aB
	I = bi
	aa = bj
	g = bk
k:
	cL = m.G1
	bn = 0
	if base.B2i32(cL == bn)|base.B2i32(h == bn) != 0 {
		goto l
	}
	d = Z
m:
	c6 = m.G1
	if c6 == 0 {
		goto n
	}
	J = Y
	ai = aC
	aK = I
	K = aa
	e = aD
	aj = aE
o:
	da = m.G1
	if da == 0 {
		goto p
	}
	ak = J
	al = aK
q:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	D = al
s:
	de = m.G1
	if de == 0 {
		goto t
	}
	bx = ak
	by = K
	bz = aj
u:
	bA = bx
	am = D
	bB = by
	an = bz
v:
	df = m.G1
	if df == 0 {
		goto w
	}
	aQ = bA
	E = ai
	u = am
	aR = bB
	i = an
x:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	L = aR
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
	c = aQ
	ao = H
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	N = L
D:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	ap = ao
F:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
	F = E
H:
	du = m.G1
	if du == 0 {
		goto I
	}
	aU = ap
	aq = N
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 5) != 0 {
		goto K
	}
	aZ = aU
L:
	d7 = m.G1
	if d7 == 0 {
		goto M
	}
	au = aZ
N:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 6) != 0 {
		goto O
	}
	O = F
P:
	eb = m.G1
	if eb == 0 {
		goto Q
	}
	av = au
	a1 = aq
R:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(h == 7) != 0 {
		goto S
	}
	P = O
T:
	ef = m.G1
	if ef == 0 {
		goto U
	}
	aw = av
	a3 = a1
V:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 8) != 0 {
		goto W
	}
	Q = P
X:
	ej = m.G1
	if ej == 0 {
		goto Y
	}
	a5 = aw
	a6 = a3
Z:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 9) != 0 {
		goto aa
	}
	R = Q
ab:
	en = m.G1
	if en == 0 {
		goto ac
	}
	ax = a5
	S = a6
ad:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(h == 10) != 0 {
		goto ae
	}
	T = R
af:
	er = m.G1
	if er == 0 {
		goto ag
	}
	ay = ax
	a8 = v
ah:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 11) != 0 {
		goto ai
	}
	U = T
aj:
	ev = m.G1
	if ev == 0 {
		goto ak
	}
	A = ay
	G = a8
al:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(h == 12) != 0 {
		goto am
	}
	V = U
an:
	ez = m.G1
	if ez == 0 {
		goto ao
	}
	bb = S
ap:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 13) != 0 {
		goto aq
	}
	W = V
ar:
	eD = m.G1
	if eD == 0 {
		goto as
	}
	bd = bb
at:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 14) != 0 {
		goto au
	}
	B = W
av:
	eH = m.G1
	if eH == 0 {
		goto aw
	}
	az = bd
ax:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(h == 15) != 0 {
		goto ay
	}
	X = u
az:
	eL = m.G1
	if eL == 0 {
		goto aA
	}
	bg = i
aB:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(h == 16) != 0 {
		goto aC
	}
	ac = X
aD:
	eP = m.G1
	if eP == 0 {
		goto aE
	}
	ch = bg
aF:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(h == 17) != 0 {
		goto aG
	}
	aA = f
aH:
	eT = m.G1
	if eT == 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b
	return
f:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 44
	co = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = cp
	aB = cz
	Y = cq
	H = cr
	v = cs
	aC = ct
	bi = cu
	bj = cv
	bk = cw
	aD = cx
	aE = cy
	goto g
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = t
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = s
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 44
	m.StepsLeft = b
	return
h:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	h = cG
	goto i
j:
	cI = m.G0
	bl = cI - 144
	m.G0 = bl
	bm = *(*int32)(unsafe.Add(a, uint32(aB+44)))
	cJ = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	cK = *(*int32)(unsafe.Add(a, uint32(bm+364)))
	Z = cK
	I = bm + 332
	aa = cJ
	g = bl
	goto k
l:
	cM = m.G1
	if cM == 2 {
		goto aK
	}
	bo = 0
aL:
	cT = m.G1
	if cT == 0 {
		goto aM
	}
aN:
	cX = m.G1
	bq = 0
	if base.B2i32(cX == bq)|base.B2i32(bo == bq) != 0 {
		goto aO
	}
aP:
	cZ = m.G1
	if cZ == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c5 = m.G1
	if c5 == 1 {
		j = Z
		k = Y
		l = H
		n = v
		o = aC
		p = I
		q = aa
		r = aD
		s = aE
		t = 0
		goto a
	}
	d = aH
	goto m
aR:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	aH = 0
	goto b
aK:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bo = cS
	goto aL
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(uint32(bp) <= uint32(aa)) {
		goto aN
	}
	ad = aa - bp
	cU = *(*int32)(unsafe.Add(a, uint32(I+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(I+12)))
	ae = 0
	aF = cU - 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(uint32(aF-ae)>>1) + ae
	ag = *(*int32)(unsafe.Add(a, uint32(cV+af<<2)))
	if ag == ad {
		goto aT
	}
	cW = base.B2i32(uint32(ag) < uint32(ad))
	if uint32(ag) < uint32(ad) {
		goto aU
	}
	ah = ae
aV:
	if uint32(ag) < uint32(ad) {
		goto aW
	}
	aG = af - 1
aX:
	if uint32(ah) <= uint32(aG) {
		ae = ah
		aF = aG
		goto aS
	}
	aH = ah + Z - 1
	goto b
aT:
	aH = Z + af
	goto b
aU:
	ah = af + 1
	goto aV
aW:
	aG = aF
	goto aX
aO:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 63, 16841497)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aR
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	br = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(Y+br)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if c8&br != 0 {
		goto aY
	}
	aI = 0
aZ:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+32)))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	J = bt
	ai = aI
	aK = base.B2i32(uint32(bt) < uint32(bs+36))
	K = aJ
	e = c7
	aj = bs
	goto o
aY:
	c9 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aI = c9
	goto aZ
p:
	if aK == 0 {
		goto a0
	}
	if uint32(J) <= 35 {
		goto a1
	}
	aM = J
a2:
	ak = aM
	al = aM + 12
	goto q
a0:
	bA = J
	am = K
	bB = K
	an = aj
	goto v
a1:
	aL = J
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = aL << 1
	if uint32(aL) < 18 {
		aL = bu
		goto a3
	}
	aM = bu
	goto a2
r:
	aN = 1
	m.StepsLeft = b - 1
	dc = Fn1544(m, al, aN)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == aN {
		j = d
		k = ak
		l = H
		n = v
		o = ai
		p = al
		q = K
		r = e
		s = aj
		t = aN
		goto a
	}
	D = dc
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(K))) = D
	*(*int32)(unsafe.Add(a, uint32(ai+32))) = D
	bv = D + 8
	*(*int32)(unsafe.Add(a, uint32(bv))) = ak
	bw = D + 4
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = aO
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	bx = bw
	by = bv
	bz = aO
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(am+4))) = an + 36
	z = am + an
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(z+16))) = bC
	bD = 12
	bE = z + bD
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	dg = *(*int32)(unsafe.Add(a, uint32(f+bD)))
	bG = dg + 56
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH + bF
	bI = z + 40
	*(*int32)(unsafe.Add(a, uint32(bI))) = bC
	*(*int64)(unsafe.Add(a, uint32(z+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(z+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(z+24))) = bH
	aP = z + 44
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	bJ = dh & 240
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bJ)
	aQ = aP
	E = bI
	u = z
	aR = bJ
	i = bE
	goto x
y:
	bK = 0
	m.StepsLeft = b - 1
	dj = Fn2244(m, f, d, e, 40, bK, bK)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = d
		k = aQ
		l = H
		n = v
		o = E
		p = u
		q = aR
		r = e
		s = i
		t = 2
		goto a
	}
	L = dj
	goto z
A:
	aS = H + 12
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bL
	*(*int32)(unsafe.Add(a, uint32(aS))) = L
	*(*int32)(unsafe.Add(a, uint32(bL+4))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = i
	c = aS
	ao = g + 128
	goto B
C:
	bM = 1
	m.StepsLeft = b - 1
	dn = Fn2247(m, f, d, e, 72, bM, ao)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == bM {
		j = d
		k = c
		l = ao
		n = v
		o = E
		p = u
		q = L
		r = e
		s = i
		t = 3
		goto a
	}
	N = dn
	goto D
E:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bN
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(bN+4))) = N
	dq = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = 3
	ap = g + 112
	goto F
G:
	bO = 1
	m.StepsLeft = b - 1
	ds = Fn2247(m, f, d, e, 20, bO, ap)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bO {
		j = d
		k = c
		l = ap
		n = v
		o = E
		p = u
		q = N
		r = e
		s = i
		t = 4
		goto a
	}
	F = ds
	goto H
I:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	bP = aT + 4
	*(*int32)(unsafe.Add(a, uint32(bP))) = F
	aU = bP
	aq = aT
	goto J
K:
	bQ = 0
	dw = m.G1
	if dw == 2 {
		goto a4
	}
	ar = 16834744
	ab = 30
	bR = bQ
a5:
	dE = m.G1
	if dE == 2 {
		goto a6
	}
	aW = bQ
a7:
	dL = m.G1
	if dL == 0 {
		goto a8
	}
	y = bR
a9:
	dN = m.G1
	if dN == 0 {
		goto ba
	}
	aX = ar
bb:
	dO = m.G1
	bU = 0
	if base.B2i32(dO == bU)|base.B2i32(aW == bU) != 0 {
		goto bc
	}
bd:
	dQ = m.G1
	if dQ == 0 {
		goto be
	}
	as = aX
c:
	dR = m.G1
	if dR == 0 {
		goto bf
	}
	at = as
bg:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aW == 1) != 0 {
		goto bh
	}
	bX = at
bi:
	dW = m.G1
	if dW == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d6 = m.G1
	if d6 == 1 {
		j = d
		k = c
		l = aU
		n = v
		o = F
		p = u
		q = aq
		r = e
		s = i
		t = 5
		goto a
	}
	aZ = b0
	goto L
a4:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(aV)))
	dC = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ar = dB
	ab = dC
	bR = dD
	goto a5
e:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bZ
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bY
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = y
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	b0 = 0
	goto d
a6:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aW = dK
	goto a7
a8:
	dM = m.G0
	bS = dM - 32
	m.G0 = bS
	y = bS
	goto a9
ba:
	if ar != 0 {
		as = ar
		goto c
	}
	bT = 16938476
	if ab == 0 {
		as = bT
		goto c
	}
	aX = bT
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1038(m, 16864332, 582, 16804911, 16892082)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bY = aX
		bZ = 0
		goto e
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ab
	dS = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dS
	at = y + 12
	goto bg
bh:
	bV = 0
	m.StepsLeft = b - 1
	dU = Fn3981(m, at, bV, bV)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dV = m.G1
	if dV == bW {
		bY = at
		bZ = bW
		goto e
	}
	bX = dU
	goto bi
bj:
	m.G0 = y + 32
	b0 = bX
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = aZ
	au = g + 96
	goto N
O:
	b1 = 1
	m.StepsLeft = b - 1
	d9 = Fn2247(m, f, d, e, 19, b1, au)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == b1 {
		j = d
		k = c
		l = au
		n = v
		o = F
		p = u
		q = aq
		r = e
		s = i
		t = 6
		goto a
	}
	O = d9
	goto P
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = a0
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 7
	av = g + 80
	a1 = a0
	goto R
S:
	b2 = 1
	m.StepsLeft = b - 1
	ed = Fn2247(m, f, d, e, 44, b2, av)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == b2 {
		j = d
		k = c
		l = av
		n = v
		o = O
		p = u
		q = a1
		r = e
		s = i
		t = 7
		goto a
	}
	P = ed
	goto T
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = a2
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = P
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 11
	aw = g - -64
	a3 = a2
	goto V
W:
	b3 = 1
	m.StepsLeft = b - 1
	eh = Fn2247(m, f, d, e, 44, b3, aw)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == b3 {
		j = d
		k = c
		l = aw
		n = v
		o = P
		p = u
		q = a3
		r = e
		s = i
		t = 8
		goto a
	}
	Q = eh
	goto X
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = a4
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	b4 = a4 + 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = Q
	a5 = b4
	a6 = a4
	goto Z
aa:
	b5 = 0
	b6 = 1
	m.StepsLeft = b - 1
	el = Fn2281(m, f, d, e, 169, 7, b5, b6, b5)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == b6 {
		j = d
		k = c
		l = a5
		n = v
		o = Q
		p = u
		q = a6
		r = e
		s = i
		t = 9
		goto a
	}
	R = el
	goto ab
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = b7
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = R
	b8 = v << 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = b8 + 5
	ax = g + 48
	S = b8
	goto ad
ae:
	b9 = 1
	m.StepsLeft = b - 1
	ep = Fn2247(m, f, d, e, 45, b9, ax)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == b9 {
		j = d
		k = c
		l = ax
		n = v
		o = R
		p = u
		q = S
		r = e
		s = i
		t = 10
		goto a
	}
	T = ep
	goto af
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = a7
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = T
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	ay = g + 32
	a8 = a7
	goto ah
ai:
	ca = 1
	m.StepsLeft = b - 1
	et = Fn2247(m, f, d, e, 19, ca, ay)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == ca {
		j = d
		k = c
		l = ay
		n = a8
		o = T
		p = u
		q = S
		r = e
		s = i
		t = 11
		goto a
	}
	U = et
	goto aj
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S + 9
	A = g + 16
	G = a9
	goto al
am:
	cb = 1
	m.StepsLeft = b - 1
	ex = Fn2247(m, f, d, e, 45, cb, A)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == cb {
		j = d
		k = c
		l = A
		n = G
		o = U
		p = u
		q = S
		r = e
		s = i
		t = 12
		goto a
	}
	V = ex
	goto an
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = ba
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = V
	bb = ba
	goto ap
aq:
	cc = 0
	m.StepsLeft = b - 1
	eB = Fn2244(m, f, d, e, 39, cc, cc)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		j = d
		k = c
		l = A
		n = G
		o = V
		p = u
		q = bb
		r = e
		s = i
		t = 13
		goto a
	}
	W = eB
	goto ar
as:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(bc+4))) = W
	bd = bc
	goto at
au:
	cd = 0
	m.StepsLeft = b - 1
	eF = Fn2244(m, f, d, e, 39, cd, cd)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		j = d
		k = c
		l = A
		n = G
		o = W
		p = u
		q = bd
		r = e
		s = i
		t = 14
		goto a
	}
	B = eF
	goto av
aw:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B+8))) = be
	ce = 4
	*(*int32)(unsafe.Add(a, uint32(be+ce))) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(u+20))) = B
	*(*int32)(unsafe.Add(a, uint32(B+ce))) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = 5
	az = be
	goto ax
ay:
	cf = 1
	m.StepsLeft = b - 1
	eJ = Fn2247(m, f, d, e, 45, cf, g)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == cf {
		j = d
		k = c
		l = A
		n = G
		o = B
		p = u
		q = az
		r = e
		s = i
		t = 15
		goto a
	}
	X = eJ
	goto az
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = bf
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = X
	bg = bf
	goto aB
aC:
	cg = 0
	m.StepsLeft = b - 1
	eN = Fn2244(m, f, d, e, 39, cg, cg)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		j = d
		k = c
		l = A
		n = G
		o = B
		p = X
		q = az
		r = e
		s = bg
		t = 16
		goto a
	}
	ac = eN
	goto aD
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = bh
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = ac
	ch = bh
	goto aF
aG:
	ci = 0
	m.StepsLeft = b - 1
	eR = Fn2244(m, f, d, e, 39, ci, ci)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		j = d
		k = c
		l = A
		n = G
		o = B
		p = ac
		q = az
		r = e
		s = ch
		t = 17
		goto a
	}
	aA = eR
	goto aH
aI:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = cj
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	*(*int32)(unsafe.Add(a, uint32(cj+4))) = aA
	m.G0 = g + 144
	goto aJ
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ns, nt, nu, nv, nw, I, nx, ny, nz, nA, nB, nC, nD, nE, nF int32
	var nG, nH, nI, t, aq, x, bc, hJ, hK, aJ, z, T, aK, u, B, nJ int32
	var nK, nL, nM, nN, nO, nP, d, nQ, nR, cz, ar, c, nS, hL, nT, nU int32
	var hM, nV, cA, nW, nX, bd, nY, hN, nZ, n0, n1, n2, n3, cB, n4, n5 int32
	var n6, n7, cC, eP, eQ, eR, n8, n9, oa, ob, oc, od, oe, eS, of, hO int32
	var hP, og, oh, be, oi, oj, ok, hQ, ol, eT, om, hR, hS, on, oo, op int32
	var oq, or, os, cD, ot, ou, ov, hT, hU, ow, eU, ox, hV, hW, oy, eV int32
	var eW, hX, hY, hZ, h0, F, oz, h1, eX, h2, h3, h4, cE, as, P, aL int32
	var oA, h5, oB, eY, eZ, oC, oD, oE, oF, oG, oH, oI, oJ, cF, oK, oL int32
	var oM, oN, oO, oP, oQ, oR, h6, oS, oT, h7, oU, oV, oW, oX, oY, oZ int32
	var h8, o0, o1, o2, o3, o4, h9, o5, cG, o6, ia, cH, ib, ic, id, Q int32
	var bf, J, o7, ai, o8, ie, o9, e0, e1, cI, pa, pb, pc, pd, pe, pf int32
	var pg, ph, cJ, pi, pj, pk, pl, pm, pn, po, pp, ig, pq, pr, ih, ps int32
	var pt, pu, pv, pw, px, ii, py, pz, pA, pB, pC, ij, pD, at, pE, pF int32
	var cK, ik, bg, bh, bi, bj, bk, bl, pG, il, pH, pI, bm, bn, bo, bp int32
	var bq, br, pJ, im, D, A, in, e2, w, r, pK, pL, cL, pM, pN, pO int32
	var pP, pQ, pR, pS, pT, cM, pU, pV, pW, pX, pY, pZ, p0, p1, io, p2 int32
	var p3, ip, p4, p5, p6, p7, p8, p9, iq, qa, qb, qc, qd, qe, ir, qf int32
	var U, qg, cN, qh, e3, cO, is, qi, qj, qk, e4, it, ql, cP, bs, bt int32
	var qm, e5, qn, qo, qp, qq, qr, iu, qs, qt, cQ, iv, qu, qv, qw, qx int32
	var qy, qz, qA, iw, qB, ix, au, iy, qC, qD, qE, iz, qF, qG, e6, qH int32
	var iA, qI, qJ, qK, qL, qM, qN, qO, iB, qP, qQ, qR, iC, qS, iD, qT int32
	var cR, qU, cS, qV, qW, qX, qY, qZ, e7, q0, q1, q2, bu, iE, iF, q3 int32
	var q4, q5, q6, q7, q8, q9, bv, ra, rb, iG, iH, av, iI, bw, rc, rd int32
	var re, iJ, rf, rg, e8, rh, cT, ri, bx, rj, rk, iK, rl, cU, rm, iL int32
	var rn, cV, ro, rp, rq, e9, rr, fa, rs, rt, ru, cW, cX, cY, rv, rw int32
	var rx, ry, rz, rA, fb, rB, rC, rD, iM, rE, iN, rF, rG, cZ, rH, iO int32
	var rI, rJ, rK, rL, rM, iP, rN, rO, aw, iQ, rP, rQ, rR, rS, rT, rU int32
	var rV, iR, rW, rX, fc, rY, rZ, fd, r0, iS, iT, r1, r2, iU, iV, r3 int32
	var r4, r5, r6, r7, r8, r9, iW, sa, sb, sc, iX, sd, fe, se, iY, iZ int32
	var i0, sf, i1, i2, V, aM, ff, sg, fg, sh, si, sj, sk, sl, i3, sm int32
	var sn, c0, i4, so, sp, sq, sr, ss, st, su, i5, sv, i6, ax, i7, sw int32
	var sx, sy, i8, sz, sA, fh, sB, i9, sC, sD, sE, sF, sG, sH, sI, ja int32
	var sJ, sK, sL, jb, sM, jc, sN, sO, c1, sP, jd, sQ, sR, sS, sT, sU int32
	var je, sV, sW, ay, jf, sX, sY, sZ, s0, s1, s2, s3, jg, s4, s5, fi int32
	var s6, s7, fj, s8, jh, ji, s9, ta, jj, jk, tb, tc, td, te, tf, tg int32
	var th, jl, ti, tj, tk, jm, tl, c2, tm, tn, c3, to, tp, tq, tr, ts int32
	var fk, tt, tu, tv, by, jn, jo, tw, tx, ty, tz, tA, tB, tC, bz, tD int32
	var tE, jp, jq, az, jr, bA, tF, tG, tH, js, tI, tJ, fl, tK, c4, tL int32
	var bB, tM, tN, jt, tO, c5, tP, ju, tQ, c6, tR, tS, tT, fm, tU, fn int32
	var tV, tW, tX, c7, c8, c9, tY, tZ, t0, t1, t2, t3, fo, t4, t5, t6 int32
	var jv, t7, aj, t8, jw, fp, jx, da, t9, jy, ua, jz, jA, jB, jC, jD int32
	var C, ak, y, ub, uc, ud, v, ue, db, uf, jE, ug, bC, jF, fq, fr int32
	var uh, ui, uj, jG, fs, aN, uk, ul, bD, jH, um, dc, un, uo, up, uq int32
	var ur, ft, us, ut, uu, jI, jJ, jK, uv, uw, ux, uy, uz, uA, uB, dd int32
	var uC, uD, uE, uF, bE, bF, de, uG, jL, uH, jM, uI, uJ, fu, uK, df int32
	var uL, uM, jN, uN, aO, uO, jO, fv, uP, uQ, uR, jP, uS, fw, fx, fy int32
	var uT, uU, uV, uW, uX, uY, fz, uZ, u0, u1, fA, u2, bG, u3, jQ, dg int32
	var u4, u5, u6, jR, u7, u8, jS, jT, jU, jV, jW, jX, jY, u9, fB, va int32
	var jZ, j0, fC, fD, vb, vc, fE, j1, fF, fG, fH, aA, fI, aB, vd, aC int32
	var aP, al, W, dh, j2, di, dj, ve, fJ, dk, dl, vf, aQ, vg, vh, vi int32
	var vj, vk, j3, j4, vl, dm, fK, vm, j5, j6, j7, j8, fL, j9, fM, bH int32
	var bI, dn, ka, vn, kb, kc, kd, ke, do, kf, dp, fN, kg, bJ, bK, aR int32
	var dq, bL, vo, kh, fO, vp, dr, vq, vr, vs, ds, vt, fP, ki, kj, kk int32
	var fQ, fR, dt, vu, kl, km, kn, ko, du, aS, aD, aT, R, K, vv, fS int32
	var fT, vw, aU, vx, vy, vz, vA, vB, bM, vC, vD, vE, vF, vG, bN, kp int32
	var kq, kr, ks, vH, vI, vJ, vK, vL, vM, vN, dv, vO, kt, vP, vQ, vR int32
	var bO, bP, dw, dx, vS, ku, vT, kv, vU, vV, fU, vW, bQ, vX, vY, kw int32
	var vZ, bR, v0, dy, fV, v1, kx, v2, v3, fW, v4, v5, fX, fY, fZ, f0 int32
	var v6, v7, v8, v9, wa, wb, bS, wc, wd, we, f1, wf, X, wg, wh, wi int32
	var dz, dA, ky, kz, kA, kB, aV, f2, am, Y, wj, an, wk, kC, kD, kE int32
	var dB, kF, dC, wl, kG, kH, wm, kI, f3, ao, dD, wn, wo, wp, f4, wq int32
	var kJ, wr, ws, dE, wt, f5, f6, dF, dG, f7, wu, kK, wv, f8, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, ww, wx, dQ, wy, wz, wA, dR, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, wB, kL, wC, wD, wE, wF, wG, kM int32
	var wH, wI, gj, kN, wJ, wK, wL, wM, wN, wO, wP, kO, wQ, wR, dS, wS int32
	var gk, gl, wT, kP, wU, wV, wW, wX, wY, wZ, w0, w1, kQ, w2, w3, w4 int32
	var w5, w6, aW, aa, dT, dU, aX, aY, ab, aZ, a0, a1, aE, w7, kR, kS int32
	var w8, w9, Z, xa, dV, xb, dW, xc, kT, dX, xd, gm, a2, kU, kV, kW int32
	var kX, gn, kY, kZ, k0, gp, k1, k2, xe, bT, k3, bU, gq, xf, k4, xg int32
	var xh, xi, xj, xk, gr, xl, xm, xn, dY, gs, dZ, xo, xp, xq, xr, xs int32
	var xt, xu, gt, xv, k5, xw, xx, d0, xy, k6, xz, xA, k7, k8, xB, xC int32
	var xD, xE, xF, xG, gu, xH, xI, xJ, k9, xK, a3, xL, la, gv, xM, xN int32
	var xO, xP, xQ, xR, lb, xS, xT, gw, d1, xU, xV, xW, xX, xY, xZ, x0 int32
	var gx, x1, lc, x2, x3, gy, x4, x5, ld, x6, le, lf, x7, x8, x9, ya int32
	var yb, yc, lg, yd, ye, yf, yg, yh, lh, yi, li, lj, S, gz, ac, d2 int32
	var d3, d4, s, G, ad, E, H, yj, d5, yk, lk, gA, ll, yl, ym, gB int32
	var gC, lm, yn, yo, ln, bV, d6, bW, d7, yp, yq, yr, ys, yt, yu, bX int32
	var yv, yw, yx, yy, yz, bY, lo, gD, gE, gF, yA, yB, yC, yD, yE, yF int32
	var yG, gG, lp, yH, d8, yI, yJ, lq, bZ, yK, yL, yM, yN, yO, yP, yQ int32
	var aF, yR, yS, yT, yU, yV, yW, yX, yY, lr, yZ, y0, ls, gH, y1, gI int32
	var lt, gJ, gK, y2, lu, y3, lv, b0, y4, y5, y6, y7, y8, lw, y9, za int32
	var zb, zc, zd, gL, ze, b1, zf, lx, zg, gM, d9, ly, lz, b2, ea, lA int32
	var zh, eb, zi, gN, zj, zk, lB, zl, lC, lD, lE, zm, zn, zo, zp, zq int32
	var zr, b3, zs, zt, zu, lF, zv, b4, zw, zx, ec, zy, zz, zA, zB, zC int32
	var ed, zD, zE, zF, zG, ee, gO, gP, gQ, zH, zI, zJ, zK, zL, zM, zN int32
	var gR, zO, zP, ef, zQ, lG, lH, zR, zS, b5, zT, zU, zV, zW, gS, gT int32
	var gU, zX, zY, lI, zZ, lJ, z0, lK, lL, lM, lN, lO, z1, z2, z3, z4 int32
	var z5, z6, eg, z7, z8, z9, lP, Aa, lQ, gV, Ab, lR, lS, lT, lU, b6 int32
	var aG, Ac, lV, eh, a4, Ad, gW, gX, Ae, a5, Af, Ag, Ah, Ai, Aj, b7 int32
	var Ak, Al, Am, An, Ao, b8, lW, lX, lY, lZ, Ap, Aq, Ar, As, At, Au int32
	var Av, ei, Aw, l4, Ax, Ay, Az, b9, ca, ej, ek, AA, l5, AB, l6, AC int32
	var AD, gY, AE, cb, AF, AG, l7, AH, cc, AI, el, gZ, AJ, l8, AK, AL int32
	var g0, AM, AN, g1, g2, g3, g4, AO, AP, AQ, AR, AS, AT, cd, AU, AV int32
	var AW, g5, AX, aH, AY, l9, em, AZ, ma, mb, g6, ce, a6, A0, A1, en int32
	var A2, eo, A3, A4, A5, A6, A7, g7, A8, A9, Ba, cf, mc, md, Bb, Bc int32
	var Bd, Be, Bf, Bg, Bh, cg, Bi, Bj, me, mf, aI, mg, ch, Bk, Bl, Bm int32
	var mh, Bn, Bo, g8, Bp, ep, Bq, ci, Br, Bs, mi, Bt, eq, Bu, mj, Bv int32
	var er, Bw, Bx, By, g9, Bz, ha, BA, BB, BC, es, et, eu, BD, BE, BF int32
	var BG, BH, BI, hb, BJ, BK, BL, mk, BM, ev, BN, BO, BP, cj, BQ, BR int32
	var BS, hc, BT, ml, hd, mm, mn, mo, mp, mq, mr, BU, ms, BV, mt, mu int32
	var he, ae, a7, ew, af, BW, ag, BX, ex, BY, ck, BZ, B0, B1, B2, B3 int32
	var cl, B4, B5, B6, B7, B8, cm, mv, mw, mx, my, B9, Ca, Cb, Cc, Cd int32
	var Ce, Cf, ey, Cg, mz, Ch, Ci, Cj, cn, co, ez, eA, Ck, mA, Cl, mB int32
	var Cm, Cn, hf, Co, cp, Cp, Cq, mC, Cr, cq, Cs, eB, hg, Ct, mD, Cu int32
	var Cv, hh, Cw, Cx, hi, hj, hk, hl, Cy, Cz, CA, CB, CC, CD, cr, CE int32
	var CF, CG, hm, CH, L, CI, eC, CJ, CK, CL, mE, CM, mF, hn, mG, CN int32
	var CO, cs, CP, mH, eD, ho, ap, CQ, mI, mJ, hp, CR, eE, CS, CT, CU int32
	var mK, CV, ah, CW, eF, CX, eG, CY, mL, eH, CZ, hq, a8, mM, mN, mO int32
	var mP, hr, mQ, mR, mS, hs, mT, mU, C0, ct, mV, cu, mW, mX, mY, mZ int32
	var cv, C1, eI, C2, C3, C4, m0, C5, cw, C6, ht, C7, C8, C9, Da, Db int32
	var m1, Dc, Dd, eJ, m2, De, Df, Dg, Dh, Di, Dj, Dk, m3, Dl, m4, a9 int32
	var m5, Dm, Dn, Do, m6, Dp, Dq, m7, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy int32
	var m8, Dz, DA, DB, DC, DD, hu, DE, DF, DG, DH, DI, hv, DJ, DK, DL int32
	var hw, hx, m9, DM, DN, DO, DP, DQ, DR, DS, na, DT, DU, eK, hy, DV int32
	var nb, DW, DX, nc, DY, DZ, D0, D1, D2, D3, D4, hz, D5, D6, D7, nd int32
	var D8, eL, D9, eM, ne, Ea, Eb, Ec, nf, hA, ba, hB, Ed, ng, Ee, Ef int32
	var Eg, Eh, Ei, nh, Ej, Ek, bb, ni, El, Em, En, Eo, Ep, Eq, Er, eN int32
	var Es, eO, Et, Eu, Ev, cx, Ew, nj, Ex, Ey, cy, Ez, hC, hD, EA, nk int32
	var EB, EC, nl, nm, ED, EE, EF, hE, hF, hG, EG, EH, EI, EJ, EK, EL int32
	var nn, EM, EN, EO, no, EP, hH, EQ, np, ER, hI, nq, nr, ES, e, f int32
	var g, h, i, j, k, l, n, o, p, q, ET, EU, EV, EW, EX, EY int32
	var N, EZ, E0, E1 int32
	_ = x5
	O = 0
	ns = m.G1
	if ns == 2 {
		goto at
	}
	t = l0
	aq = l1
	x = l2
	bc = l3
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
	hM = bc
aA:
	nV = m.G1
	if nV != 0 {
		goto aB
	}
	cA = base.B2i32(uint32(t) < 256)
aC:
	nW = m.G1
	if nW == 0 {
		goto aD
	}
	bd = cA
aE:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(d == 1) != 0 {
		goto aF
	}
	eU = aK
aG:
	ox = m.G1
	if ox == 0 {
		h0 = bd
		F = eU
		goto aH
	}
	hV = bd
	hW = eU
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
	cE = aq
	as = h0
	P = ar
	aL = aJ
aM:
	oA = m.G1
	if oA == 0 {
		goto aN
	}
	eZ = cE
aO:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(d == 2) != 0 {
		goto aP
	}
	cG = aL
aQ:
	o6 = m.G1
	if o6 == 0 {
		goto aR
	}
	ic = t
	id = eZ
aS:
	Q = ic
	bf = id
	J = cG
b:
	o7 = m.G1
	if o7 == 0 {
		goto aT
	}
	e1 = bf
	cI = as
aU:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(d == 3) != 0 {
		goto aV
	}
	at = e1
aW:
	pE = m.G1
	if pE == 0 {
		goto aX
	}
	bg = Q
	bh = at
	bi = cI
	bj = P
	bk = J
	bl = F
m:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(d == 4) != 0 {
		goto aY
	}
aZ:
	pI = m.G1
	if pI == 0 {
		goto a0
	}
	bm = bg
	bn = bh
	bo = bi
	bp = bj
	bq = bk
	br = bl
c:
	pJ = m.G1
	if pJ != 0 {
		goto a1
	}
	im = 2
a2:
	D = bm
	A = im
	in = bo
	e2 = bp
	w = bq
	r = br
a3:
	pK = m.G1
	if pK == 0 {
		goto a4
	}
	cL = in
a5:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(d == 5) != 0 {
		goto a6
	}
	U = cL
a7:
	qg = m.G1
	if qg != 0 {
		goto a8
	}
	cN = base.B2i32(U == 2)
a9:
	qh = m.G1
	if qh == 0 {
		goto ba
	}
	cP = U
	bs = cN
	bt = T
bb:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(d == 6) != 0 {
		goto bc
	}
	iD = cP
bd:
	qT = m.G1
	if qT != 0 {
		goto be
	}
	cR = c + 16
bf:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(d == 7) != 0 {
		goto bg
	}
	iN = cR
bh:
	rF = m.G1
	if rF == 0 {
		goto bi
	}
	cZ = iN
bj:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(d == 8) != 0 {
		goto bk
	}
	fe = cZ
bl:
	se = m.G1
	if se == 0 {
		goto bm
	}
bn:
	iY = fe
	iZ = bs
	i0 = bt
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
	ff = i0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(d == 9) != 0 {
		goto bs
	}
	jc = ff
bt:
	sN = m.G1
	if sN == 0 {
		goto bu
	}
	c1 = jc
bv:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(d == 10) != 0 {
		goto bw
	}
	c2 = c1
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
	aj = c2
bB:
	t8 = m.G1
	if t8 == 0 {
		goto bC
	}
	jx = V
	da = aM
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
	db = x
bJ:
	uf = m.G1
	if uf == 0 {
		goto bK
	}
	fq = db
	fr = da
bL:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(d == 13) != 0 {
		goto bM
	}
	jG = fq
bN:
	fs = jG
	aN = fr
A:
	uk = m.G1
	ul = m.G1
	if ul != 0 {
		goto bO
	}
	bD = base.B2i32(A == 2)
bP:
	if bD != 0 {
		goto bQ
	}
	jH = 1
bR:
	if jH != 0 {
		goto bS
	}
	jW = A
	jX = bD
	jY = ak
bT:
	u9 = m.G1
	if u9 == 0 {
		goto bU
	}
	fF = jW
	fG = jX
	fH = jY
	aA = w
	fI = aj
	aB = u
bV:
	vd = m.G1
	if vd == 0 {
		goto bW
	}
	bJ = fF
	bK = fG
	aR = fH
	dq = aN
	bL = fI
bX:
	vo = m.G1
	if vo == 0 {
		goto bY
	}
	dr = bJ
bZ:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(d == 16) != 0 {
		goto b0
	}
	ds = aR
b1:
	vt = m.G1
	if vt == 0 {
		goto b2
	}
	kj = dr
	kk = aB
b3:
	fQ = kj
	fR = ds
	dt = kk
B:
	vu = m.G1
	if vu == 0 {
		goto b4
	}
	kn = fQ
	ko = dt
b5:
	du = kn
	aS = bK
	aD = fR
	aT = dq
	R = bL
	K = ko
n:
	vv = m.G1
	if vv == 0 {
		goto b6
	}
	fT = du
b7:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(d == 17) != 0 {
		goto b8
	}
	X = fT
b9:
	wg = m.G1
	if wg == 0 {
		goto ca
	}
	kz = aS
	kA = aT
	kB = aA
cb:
	aV = kz
	f2 = aD
	am = kA
	Y = kB
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wj = m.G1
	if wj != 0 {
		goto cc
	}
	an = am & 255
cd:
	wk = m.G1
	if wk == 0 {
		goto ce
	}
	f3 = aV
	ao = an
	dD = am
cf:
	wn = m.G1
	if base.B2i32(wn == 0)|base.B2i32(d == 18) != 0 {
		goto cg
	}
	f4 = f3
ch:
	wq = m.G1
	if base.B2i32(wq == 0)|base.B2i32(d == 19) != 0 {
		goto ci
	}
	dE = f4
cj:
	wt = m.G1
	if wt == 0 {
		goto ck
	}
	dF = dE
	dG = ao
	f7 = dD
D:
	wu = m.G1
	if wu == 0 {
		goto cl
	}
	f8 = C
	dH = X
	dI = dF
	dJ = dG
	dK = f7
	dL = Y
	dM = v
	dN = R
	dO = K
	dP = y
E:
	ww = m.G1
	if ww == 0 {
		goto cm
	}
	dQ = f8
cn:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(d == 20) != 0 {
		goto co
	}
cp:
	wA = m.G1
	if wA == 0 {
		goto cq
	}
	dR = dQ
	f9 = dH
	ga = dI
	gb = dJ
	gc = dK
	gd = dL
	ge = dM
	gf = dN
	gg = r
	gh = dO
	gi = dP
cr:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(d == 21) != 0 {
		goto cs
	}
ct:
	w6 = m.G1
	if w6 == 0 {
		goto cu
	}
	aW = dR
	aa = f9
	dT = ga
	dU = gb
	aX = gc
	aY = gd
	ab = ge
	aZ = gf
	a0 = gg
	a1 = gh
	aE = gi
o:
	w7 = m.G1
	if w7 == 0 {
		goto cv
	}
	bU = dT
	gq = dU
cw:
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(d == 22) != 0 {
		goto cx
	}
	a3 = gq
cy:
	xL = m.G1
	if xL == 0 {
		goto cz
	}
	gv = aa
cA:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(d == 23) != 0 {
		goto cB
	}
cC:
	yh = m.G1
	if yh == 0 {
		goto cD
	}
	li = gv
	lj = a1
cE:
	S = aW
	gz = li
	ac = bU
	d2 = a3
	d3 = aX
	d4 = aY
	s = ab
	G = aZ
	ad = a0
	E = lj
	H = aE
F:
	yj = m.G1
	if yj != 0 {
		goto cF
	}
	d5 = E & 1
cG:
	yk = m.G1
	if yk == 0 {
		goto cH
	}
	bV = d5
	d6 = d2
	bW = d3
	d7 = d4
cI:
	yp = m.G1
	if base.B2i32(yp == 0)|base.B2i32(d == 24) != 0 {
		goto cJ
	}
	b4 = d6
cK:
	zw = m.G1
	if zw|b4 != 0 {
		goto cL
	}
	gV = 2
cM:
	Ab = m.G1
	if Ab == 0 {
		goto cN
	}
	lS = bV
cO:
	lT = lS
	lU = gV
	b6 = bW
	aG = d7
cP:
	Ac = m.G1
	if Ac == 0 {
		goto cQ
	}
	eh = lT
	a4 = lU
cR:
	Ad = m.G1
	if Ad == 0 {
		goto cS
	}
	gX = eh
cT:
	Ae = m.G1
	if base.B2i32(Ae == 0)|base.B2i32(d == 26) != 0 {
		goto cU
	}
	aH = b6
cV:
	AY = m.G1
	if AY == 0 {
		goto cW
	}
	em = gX
cX:
	AZ = m.G1
	if AZ == 0 {
		goto cY
	}
	ma = a4
cZ:
	mb = em
	g6 = ac
	ce = ma
	a6 = ad
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A0 = m.G1
	if A0 == 0 {
		goto c1
	}
	en = mb
c2:
	A2 = m.G1
	if base.B2i32(A2 == 0)|base.B2i32(d == 27) != 0 {
		goto c3
	}
	ev = en
c4:
	BN = m.G1
	if BN == 0 {
		goto c5
	}
	cj = g6
c6:
	BQ = m.G1
	if base.B2i32(BQ == 0)|base.B2i32(d == 28) != 0 {
		goto c7
	}
	hc = ev
c8:
	BT = m.G1
	if BT == 0 {
		goto c9
	}
	mm = ce
	mn = a6
da:
	mo = hc
	mp = cj
	mq = mm
	mr = mn
db:
	BU = m.G1
	if BU == 0 {
		goto dc
	}
	mt = mo
	mu = mq
dd:
	he = mt
	ae = mp
	a7 = mu
	ew = aH
	af = mr
G:
	BW = m.G1
	if BW != 0 {
		goto de
	}
	ag = a7 & 1
df:
	BX = m.G1
	if BX == 0 {
		goto dg
	}
	ex = S
dh:
	BY = m.G1
	if base.B2i32(BY == 0)|base.B2i32(d == 29) != 0 {
		goto di
	}
	L = ew
dj:
	CI = m.G1
	if CI == 0 {
		goto dk
	}
	eC = ex
dl:
	CJ = m.G1
	if base.B2i32(CJ == 0)|base.B2i32(d == 30) != 0 {
		goto dm
	}
	mE = eC
dn:
	CM = m.G1
	if CM == 0 {
		goto do
	}
	eD = mE
	ho = a7
	ap = aG
dp:
	CQ = m.G1
	if eD != 0 {
		goto dq
	}
	mI = 1
dr:
	if mI != 0 {
		goto ds
	}
	mZ = eD
	cv = ho
dt:
	C1 = m.G1
	if C1 != 0 {
		goto du
	}
	eI = c + 8
dv:
	C2 = m.G1
	if base.B2i32(C2 == 0)|base.B2i32(d == 32) != 0 {
		goto dw
	}
	m0 = eI
dx:
	C5 = m.G1
	if C5 == 0 {
		goto dy
	}
	cw = m0
dz:
	C6 = m.G1
	if base.B2i32(C6 == 0)|base.B2i32(d == 33) != 0 {
		goto dA
	}
dB:
	DD = m.G1
	if base.B2i32(DD == 0)|base.B2i32(d == 34) != 0 {
		goto dC
	}
	eL = L
dD:
	D9 = m.G1
	if D9 == 0 {
		goto dE
	}
	hA = ag
	ba = cv
	hB = ap
dF:
	Ed = m.G1
	if base.B2i32(Ed == 0)|base.B2i32(d == 35) != 0 {
		goto dG
	}
	hH = hB
dH:
	EQ = m.G1
	if EQ == 0 {
		goto dI
	}
H:
	ER = m.G1
	if ER == 0 {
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
	bc = nz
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
	ET = m.G2
	EU = *(*int32)(unsafe.Add(a, uint32(ET)))
	*(*int32)(unsafe.Add(a, uint32(EU))) = q
	EV = m.G2
	EW = m.G2
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	*(*int32)(unsafe.Add(a, uint32(EV))) = EX + 4
	EY = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(EY)))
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
	EZ = m.G2
	E0 = m.G2
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)))
	*(*int32)(unsafe.Add(a, uint32(EZ))) = E1 + 48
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
	cz = nR - 4128
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = bc
	ar = cz
	c = cz
	goto ay
az:
	m.StepsLeft = b - 1
	nT = Fn1043(m, bc, 17120464)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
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
		q = 0
		goto a
	}
	hM = nT
	goto aA
aB:
	cA = hM
	goto aC
aD:
	if cA != 0 {
		hV = cA
		hW = aK
		goto aI
	}
	nX = base.B2i32(1073741824 <= uint32(t))
	if 1073741824 <= uint32(t) {
		dR = t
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
	bd = t << 2
	goto aE
aF:
	hN = 0
	nZ = m.G1
	if nZ == 2 {
		goto dL
	}
	cC = c
	eP = bd
	eQ = t
	eR = hN
dM:
	n8 = m.G1
	if n8 == 2 {
		goto dN
	}
	eS = hN
dO:
	of = m.G1
	hO = 0
	if base.B2i32(of == hO)|base.B2i32(eS == hO) != 0 {
		goto dP
	}
	be = eR
dQ:
	oi = m.G1
	if oi == 0 {
		goto dR
	}
dS:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(eS == 1) != 0 {
		goto dT
	}
	eT = cC
dU:
	om = m.G1
	if om == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	hU = 1
	ow = m.G1
	if ow == hU {
		e = t
		f = aq
		g = x
		h = bd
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
	eU = hT
	goto aG
dL:
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 - 16
	n3 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(n3)))
	n4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	n5 = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = n4
	eP = n7
	eQ = n5
	eR = n6
	goto dM
J:
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = hS
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 4
	os = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cC
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = hR
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 16
	hT = 0
	goto I
dN:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	eS = oe
	goto dO
dP:
	hP = 0
	m.StepsLeft = b - 1
	og = Fn1437(m, hP, 32794, 20)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		hR = eR
		hS = hP
		goto J
	}
	be = og
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(cC))) = be
	goto dS
dT:
	m.StepsLeft = b - 1
	ok = Fn1509(m, eP)
	a = m.M
	b = m.StepsLeft
	hQ = 1
	ol = m.G1
	if ol == hQ {
		hR = be
		hS = hQ
		goto J
	}
	eT = ok
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(be+16))) = eQ
	*(*int32)(unsafe.Add(a, uint32(be+8))) = eT
	hT = eT
	goto I
aJ:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	eW = ar - (t<<2+15)&-16
	m.G0 = eW
	hX = base.B2i32(t == eV)
	if t == eV {
		bg = t
		bh = aq
		bi = hX
		bj = ar
		bk = aJ
		bl = eW
		goto m
	}
	hY = hX
	hZ = eW
	goto aK
aL:
	h1 = 2
	eX = t << (uint(h1) % 32)
	h2 = 0
	h3 = base.B2i32(eX == h2)
	if h3 == h2 {
		goto dW
	}
dX:
	h4 = *(*int32)(unsafe.Add(a, uint32(eX+F-4)))
	cE = base.B2i32(h4 == 0)
	as = h4
	P = h3
	aL = h1
	goto aM
dW:
	base.MemoryCopy(m, F, aq, eX)
	goto dX
aN:
	if cE != 0 {
		Q = t
		bf = cE
		J = aL
		goto b
	}
	h5 = as & 3
	if h5 != 0 {
		Q = t
		bf = h5
		J = aL
		goto b
	}
	oB = *(*int32)(unsafe.Add(a, uint32(as)))
	eY = oB&31 - 5
	switch eY {
	case 0, 2:
		Q = t
		bf = eY
		J = aL
		goto b
	default:
	}
	eZ = eY
	goto aO
aP:
	oD = m.G1
	if oD == 2 {
		goto dY
	}
	cF = as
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
	h7 = cF
d3:
	oU = m.G1
	if oU == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	o5 = m.G1
	if o5 == 1 {
		e = t
		f = eZ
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
	cG = h9
	goto aQ
dY:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	cF = oJ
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
	*(*int32)(unsafe.Add(a, uint32(o1))) = cF
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + h8
	h9 = 0
	goto K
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
	oS = Fn2847(m, cF, 8, 16829482, 3297)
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
	goto K
aR:
	ia = base.B2i32(cG != 2)
	if ia == 0 {
		goto d6
	}
	cH = t - 1
	ib = base.B2i32(cH == 0)
	if cH == 0 {
		bg = cH
		bh = ib
		bi = as
		bj = P
		bk = cG
		bl = F
		goto m
	}
	ic = cH
	id = ib
	goto aS
d6:
	Q = t
	bf = ia
	J = 2
	goto b
aT:
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	o8 = base.B2i32(ai == 0)
	if ai == 0 {
		bm = Q
		bn = o8
		bo = ai
		bp = P
		bq = J
		br = F
		goto c
	}
	ie = ai & 3
	if ie != 0 {
		bm = Q
		bn = ie
		bo = ai
		bp = P
		bq = J
		br = F
		goto c
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e0 = o9&31 - 5
	switch e0 {
	case 0, 2:
		bm = Q
		bn = e0
		bo = ai
		bp = P
		bq = J
		br = F
		goto c
	default:
	}
	e1 = e0
	cI = ai
	goto aU
aV:
	pb = m.G1
	if pb == 2 {
		goto d7
	}
	cJ = cI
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
	ih = cJ
ec:
	ps = m.G1
	if ps == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	pD = m.G1
	if pD == 1 {
		e = Q
		f = e1
		g = x
		h = cI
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
	cJ = ph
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
	*(*int32)(unsafe.Add(a, uint32(pz))) = cJ
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + ii
	ij = 0
	goto L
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
	pq = Fn2847(m, cJ, 8, 16829482, 3297)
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
	goto L
aX:
	pF = base.B2i32(at == 2)
	if at == 2 {
		bm = Q
		bn = at
		bo = pF
		bp = P
		bq = J
		br = F
		goto c
	}
	cK = Q - 1
	ik = base.B2i32(cK == 0)
	if cK == 0 {
		bg = cK
		bh = at
		bi = ik
		bj = P
		bk = J
		bl = F
		goto m
	}
	D = cK
	A = at
	in = ik
	e2 = P
	w = J
	r = F + 4
	goto a3
aY:
	il = 1
	m.StepsLeft = b - 1
	Fn4903(m, 0, il, -1)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == il {
		e = bg
		f = bh
		g = x
		h = bi
		i = bj
		j = bk
		k = z
		l = T
		n = bl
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
	im = bn
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	pL = *(*int32)(unsafe.Add(a, uint32(r)))
	cL = pL
	goto a5
a6:
	pN = m.G1
	if pN == 2 {
		goto ef
	}
	cM = cL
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
	ip = cM
ek:
	p4 = m.G1
	if p4 == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	qf = m.G1
	if qf == 1 {
		e = D
		f = A
		g = x
		h = cL
		i = e2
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
	cM = pT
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
	*(*int32)(unsafe.Add(a, uint32(qb))) = cM
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + iq
	ir = 0
	goto M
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
	p2 = Fn2847(m, cM, 7, 16779354, 3249)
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
	goto M
a8:
	cN = e2
	goto a9
ba:
	if cN != 0 {
		iY = U
		iZ = cN
		i0 = T
		goto bo
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(U)))
	cO = e3 & 8192
	if cO == 0 {
		goto en
	}
	qk = base.B2i32(e3&4161536 != 65536)
	if e3&4161536 != 65536 {
		f8 = D
		dH = A
		dI = x
		dJ = U
		dK = qk
		dL = w
		dM = z
		dN = cO
		dO = u
		dP = B
		goto E
	}
	e4 = U + 8
eo:
	it = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = it
	ql = *(*int32)(unsafe.Add(a, uint32(e4+4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ql
	cP = c + 16
	bs = it
	bt = cO
	goto bb
en:
	is = *(*int32)(unsafe.Add(a, uint32(U+8)))
	qi = base.B2i32(is != 2)
	if is != 2 {
		f8 = D
		dH = A
		dI = x
		dJ = U
		dK = qi
		dL = w
		dM = z
		dN = cO
		dO = u
		dP = B
		goto E
	}
	qj = *(*int32)(unsafe.Add(a, uint32(U+16)))
	e4 = qj
	goto eo
bc:
	e5 = 0
	qn = m.G1
	if qn == 2 {
		goto ep
	}
	cQ = cP
	iv = e5
eq:
	qu = m.G1
	if qu == 2 {
		goto er
	}
	iw = e5
es:
	qB = m.G1
	if qB == 0 {
		goto et
	}
	au = iv
	iy = e5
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
	e6 = au
ey:
	qH = m.G1
	if qH == 0 {
		goto ez
	}
eA:
	iA = e6
eB:
	qI = m.G1
	if qI == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	qS = m.G1
	if qS == 1 {
		e = D
		f = A
		g = x
		h = cP
		i = bs
		j = w
		k = z
		l = bt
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
	cQ = qs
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
	*(*int32)(unsafe.Add(a, uint32(iB))) = cQ
	*(*int32)(unsafe.Add(a, uint32(iB)+4)) = au
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 8
	iC = 0
	goto N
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
	ix = *(*int32)(unsafe.Add(a, uint32(cQ)))
	au = ix
	iy = base.B2i32(ix == 0)
	goto eu
ev:
	if iy != 0 {
		goto O
	}
	if au&3 != 0 {
		goto O
	}
	qD = *(*int32)(unsafe.Add(a, uint32(au)))
	if qD&31 == 5 {
		iA = au
		goto eB
	}
O:
	goto ew
ex:
	m.StepsLeft = b - 1
	qF = Fn2845(m, au, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		goto eD
	}
	e6 = qF
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e6
	goto eA
eC:
	iC = iA
	goto N
be:
	cR = iD
	goto bf
bg:
	cS = 0
	qV = m.G1
	if qV == 2 {
		goto eE
	}
	bu = cR
	iE = cS
	iF = cS
eF:
	q3 = m.G1
	if q3 == 2 {
		goto eG
	}
	bv = cS
eH:
	ra = m.G1
	if ra == 0 {
		goto eI
	}
	av = iE
	iI = cS
	bw = iF
eJ:
	rc = m.G1
	if rc == 0 {
		goto eK
	}
eL:
	re = m.G1
	iJ = 0
	if base.B2i32(re == iJ)|base.B2i32(bv == iJ) != 0 {
		goto eM
	}
	e8 = av
eN:
	rh = m.G1
	if rh == 0 {
		goto eO
	}
eP:
	cT = e8
eQ:
	ri = m.G1
	if ri != 0 {
		goto eR
	}
	bx = bw + 12
eS:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(bv == 1) != 0 {
		goto eT
	}
	cU = cT
eU:
	rm = m.G1
	if rm == 0 {
		goto eV
	}
	cV = cU
eW:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(bv == 2) != 0 {
		goto eX
	}
eY:
	rq = m.G1
	if rq == 0 {
		goto eZ
	}
	e9 = cV
e0:
	rr = m.G1
	if rr == 0 {
		goto e1
	}
	fa = e9
e2:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(bv == 3) != 0 {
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
P:
	rE = m.G1
	if rE == 1 {
		e = D
		f = A
		g = x
		h = cR
		i = bs
		j = w
		k = z
		l = bt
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
	e7 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q0 = *(*int32)(unsafe.Add(a, uint32(e7)))
	q1 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	bu = q0
	iE = q1
	iF = q2
	goto eF
d:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = cY
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 4
	rA = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = cW
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = bw
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 12
	iM = 0
	goto P
eG:
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 - 4
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	bv = q9
	goto eH
eI:
	rb = m.G0
	iG = rb - 16
	m.G0 = iG
	iH = *(*int32)(unsafe.Add(a, uint32(bu)))
	av = iH
	iI = base.B2i32(iH == 0)
	bw = iG
	goto eJ
eK:
	if iI != 0 {
		goto Q
	}
	if av&3 != 0 {
		goto Q
	}
	rd = *(*int32)(unsafe.Add(a, uint32(av)))
	if rd&31 == 5 {
		cT = av
		goto eQ
	}
Q:
	goto eL
eM:
	m.StepsLeft = b - 1
	rf = Fn2845(m, av, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	rg = m.G1
	if rg == 1 {
		cW = bu
		cX = av
		cY = 0
		goto d
	}
	e8 = rf
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(bu))) = e8
	goto eP
eR:
	bx = bu
	goto eS
eT:
	m.StepsLeft = b - 1
	rk = Fn4059(m, cT, bx)
	a = m.M
	b = m.StepsLeft
	iK = 1
	rl = m.G1
	if rl == iK {
		cW = bx
		cX = cT
		cY = iK
		goto d
	}
	cU = rk
	goto eU
eV:
	if cU != 0 {
		e9 = cU
		goto e0
	}
	iL = *(*int32)(unsafe.Add(a, _consts[6]))
	rn = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if rn != 0 {
		fa = iL
		goto e2
	}
	cV = iL
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn1016(m, cV, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == 1 {
		cW = bx
		cX = cV
		cY = 2
		goto d
	}
	goto eY
eZ:
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	m.G0 = bw + 16
	iM = e9
	goto P
e3:
	m.StepsLeft = b - 1
	Fn1016(m, fa, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		cW = bx
		cX = fa
		cY = 3
		goto d
	}
	goto e4
e5:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	rG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = rG
	goto bj
bk:
	iO = 0
	rI = m.G1
	if rI == 2 {
		goto e6
	}
	aw = cZ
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
	fc = iQ
fb:
	rY = m.G1
	if rY == 0 {
		goto fc
	}
	fd = fc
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
R:
	sd = m.G1
	if sd == 1 {
		e = D
		f = A
		g = x
		h = cZ
		i = bs
		j = w
		k = z
		l = bt
		n = r
		o = u
		p = B
		q = 8
		goto a
	}
	fe = iX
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
	*(*int32)(unsafe.Add(a, uint32(iW)+4)) = fd
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc + 8
	iX = 0
	goto R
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
	fc = base.B2i32(rX&51200 == 2048)
	goto fb
fc:
	if fc != 0 {
		iV = aw
		goto fg
	}
	m.StepsLeft = b - 1
	rZ = Fn2806(m, aw)
	a = m.M
	b = m.StepsLeft
	fd = rZ
	goto fd
fe:
	iT = 1
	m.StepsLeft = b - 1
	r1 = Fn3985(m, fd, aw, iT)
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
	goto R
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fe
	goto bn
bp:
	i1 = r
	i2 = D
	goto bq
bs:
	fg = 0
	sh = m.G1
	if sh == 2 {
		goto fj
	}
	c0 = V
	i4 = fg
fk:
	so = m.G1
	if so == 2 {
		goto fl
	}
	i5 = fg
fm:
	sv = m.G1
	if sv == 0 {
		goto fn
	}
	ax = i4
	i7 = fg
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
	fh = ax
fs:
	sB = m.G1
	if sB == 0 {
		goto ft
	}
fu:
	i9 = fh
fv:
	sC = m.G1
	if sC == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	sM = m.G1
	if sM == 1 {
		e = D
		f = A
		g = x
		h = V
		i = aM
		j = w
		k = z
		l = ff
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
	c0 = sm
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
	*(*int32)(unsafe.Add(a, uint32(ja))) = c0
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = ax
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 8
	jb = 0
	goto S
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
	i6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	ax = i6
	i7 = base.B2i32(i6 == 0)
	goto fo
fp:
	if i7 != 0 {
		goto T
	}
	if ax&3 != 0 {
		goto T
	}
	sx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if sx&31 == 5 {
		i9 = ax
		goto fv
	}
T:
	goto fq
fr:
	m.StepsLeft = b - 1
	sz = Fn2845(m, ax, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == 1 {
		goto fx
	}
	fh = sz
	goto fs
ft:
	*(*int32)(unsafe.Add(a, uint32(c0))) = fh
	goto fu
fw:
	jb = i9
	goto S
bu:
	sO = *(*int32)(unsafe.Add(a, uint32(V)))
	c1 = sO
	goto bv
bw:
	jd = 0
	sQ = m.G1
	if sQ == 2 {
		goto fy
	}
	ay = c1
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
	fi = jf
fD:
	s6 = m.G1
	if s6 == 0 {
		goto fE
	}
	fj = fi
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
U:
	tl = m.G1
	if tl == 1 {
		e = D
		f = A
		g = x
		h = V
		i = aM
		j = w
		k = z
		l = c1
		n = r
		o = u
		p = B
		q = 10
		goto a
	}
	c2 = jm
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
	*(*int32)(unsafe.Add(a, uint32(jl)+4)) = fj
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + 8
	jm = 0
	goto U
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
	fi = base.B2i32(s5&51200 == 2048)
	goto fD
fE:
	if fi != 0 {
		jk = ay
		goto fI
	}
	m.StepsLeft = b - 1
	s7 = Fn2806(m, ay)
	a = m.M
	b = m.StepsLeft
	fj = s7
	goto fF
fG:
	ji = 1
	m.StepsLeft = b - 1
	s9 = Fn3985(m, fj, ay, ji)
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
	goto U
by:
	*(*int32)(unsafe.Add(a, uint32(V))) = c2
	goto bz
bA:
	c3 = 0
	to = m.G1
	if to == 2 {
		goto fL
	}
	by = V
	jn = c3
	jo = c3
fM:
	tw = m.G1
	if tw == 2 {
		goto fN
	}
	bz = c3
fO:
	tD = m.G1
	if tD == 0 {
		goto fP
	}
	az = jn
	jr = c3
	bA = jo
fQ:
	tF = m.G1
	if tF == 0 {
		goto fR
	}
fS:
	tH = m.G1
	js = 0
	if base.B2i32(tH == js)|base.B2i32(bz == js) != 0 {
		goto fT
	}
	fl = az
fU:
	tK = m.G1
	if tK == 0 {
		goto fV
	}
fW:
	c4 = fl
fX:
	tL = m.G1
	if tL != 0 {
		goto fY
	}
	bB = bA + 12
fZ:
	tM = m.G1
	if base.B2i32(tM == 0)|base.B2i32(bz == 1) != 0 {
		goto f0
	}
	c5 = c4
f1:
	tP = m.G1
	if tP == 0 {
		goto f2
	}
	c6 = c5
f3:
	tR = m.G1
	if base.B2i32(tR == 0)|base.B2i32(bz == 2) != 0 {
		goto f4
	}
f5:
	tT = m.G1
	if tT == 0 {
		goto f6
	}
	fm = c6
f7:
	tU = m.G1
	if tU == 0 {
		goto f8
	}
	fn = fm
f9:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(bz == 3) != 0 {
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
V:
	t7 = m.G1
	if t7 == 1 {
		e = D
		f = A
		g = x
		h = V
		i = aM
		j = w
		k = z
		l = c2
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
	fk = *(*int32)(unsafe.Add(a, uint32(ts)))
	tt = *(*int32)(unsafe.Add(a, uint32(fk)))
	tu = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	tv = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	by = tt
	jn = tu
	jo = tv
	goto fM
e:
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = c9
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 + 4
	t3 = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = c7
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(fo)+8)) = bA
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 + 12
	jv = 0
	goto V
fN:
	tx = m.G2
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = tz - 4
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	bz = tC
	goto fO
fP:
	tE = m.G0
	jp = tE - 16
	m.G0 = jp
	jq = *(*int32)(unsafe.Add(a, uint32(by)))
	az = jq
	jr = base.B2i32(jq == 0)
	bA = jp
	goto fQ
fR:
	if jr != 0 {
		goto W
	}
	if az&3 != 0 {
		goto W
	}
	tG = *(*int32)(unsafe.Add(a, uint32(az)))
	if tG&31 == 5 {
		c4 = az
		goto fX
	}
W:
	goto fS
fT:
	m.StepsLeft = b - 1
	tI = Fn2845(m, az, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	tJ = m.G1
	if tJ == 1 {
		c7 = by
		c8 = az
		c9 = 0
		goto e
	}
	fl = tI
	goto fU
fV:
	*(*int32)(unsafe.Add(a, uint32(by))) = fl
	goto fW
fY:
	bB = by
	goto fZ
f0:
	m.StepsLeft = b - 1
	tN = Fn4059(m, c4, bB)
	a = m.M
	b = m.StepsLeft
	jt = 1
	tO = m.G1
	if tO == jt {
		c7 = bB
		c8 = c4
		c9 = jt
		goto e
	}
	c5 = tN
	goto f1
f2:
	if c5 != 0 {
		fm = c5
		goto f7
	}
	ju = *(*int32)(unsafe.Add(a, _consts[6]))
	tQ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if tQ != 0 {
		fn = ju
		goto f9
	}
	c6 = ju
	goto f3
f4:
	m.StepsLeft = b - 1
	Fn1016(m, c6, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		c7 = bB
		c8 = c6
		c9 = 2
		goto e
	}
	goto f5
f6:
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	m.G0 = bA + 16
	jv = fm
	goto V
ga:
	m.StepsLeft = b - 1
	Fn1016(m, fn, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	tW = m.G1
	if tW == 1 {
		c7 = bB
		c8 = fn
		c9 = 3
		goto e
	}
	goto gb
gc:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	jw = V + 4
	fp = aM - 1
	if fp != 0 {
		V = jw
		aM = fp
		ff = aj
		goto br
	}
	jx = jw
	da = fp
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = jD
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
	uc = Fn1043(m, ak, 17120464)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		e = C
		f = A
		g = x
		h = ak
		i = da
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
	db = base.B2i32(w == 2)
	goto bJ
bK:
	if db != 0 {
		fs = db
		aN = da
		goto A
	}
	jE = *(*int32)(unsafe.Add(a, uint32(w)))
	if jE&32768 == 0 {
		goto gj
	}
	ug = *(*int32)(unsafe.Add(a, uint32(w+24)))
	bC = ug
gk:
	jF = base.B2i32(bC == 0)
	if bC == 0 {
		fs = jF
		aN = bC
		goto A
	}
	fq = jF
	fr = bC
	goto bL
gj:
	bC = int32(uint32(jE)>>16) & 15
	goto gk
bM:
	m.StepsLeft = b - 1
	ui = Fn1624(m, w, 1934, ak)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == 1 {
		e = C
		f = A
		g = fq
		h = ak
		i = fr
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
	bD = fs
	goto bP
bQ:
	jH = uk
	goto bR
bS:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(d == 14) != 0 {
		goto gl
	}
	bG = ak
gm:
	u3 = m.G1
	if u3 == 0 {
		goto gn
	}
	dg = bD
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
	jV = dg
gt:
	jW = jU
	jX = jV
	jY = bG
	goto bT
gl:
	dc = 0
	un = m.G1
	if un == 2 {
		goto gu
	}
	jI = dc
	jJ = dc
	jK = dc
gv:
	uv = m.G1
	if uv == 2 {
		goto gw
	}
	dd = dc
gx:
	uC = m.G1
	if uC == 0 {
		goto gy
	}
	bE = jI
	bF = jJ
	de = jK
gz:
	uG = m.G1
	if bF != 0 {
		goto gA
	}
	jL = 1
gB:
	if jL != 0 {
		goto gC
	}
	df = bE
gD:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(dd == 1) != 0 {
		goto gE
	}
	aO = df
gF:
	uO = m.G1
	if uO == 0 {
		goto gG
	}
	fv = bF
gH:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(dd == 2) != 0 {
		goto gI
	}
	jP = fv
gJ:
	uS = m.G1
	if uS == 0 {
		goto gK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	u2 = m.G1
	if u2 == 1 {
		e = C
		f = A
		g = bD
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
	bG = fA
	goto gm
gu:
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq - 12
	ur = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(ur)))
	us = *(*int32)(unsafe.Add(a, uint32(ft)))
	ut = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	uu = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	jI = us
	jJ = uu
	jK = ut
	goto gv
q:
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = fy
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 4
	uY = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fw
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = de
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 + 12
	fA = 0
	goto p
gw:
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy - 4
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	dd = uB
	goto gx
gy:
	uD = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	uE = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	uF = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = uD
	bF = base.B2i32(uE == 0)
	de = uF
	goto gz
gA:
	jL = uG
	goto gB
gC:
	uH = m.G1
	jM = 0
	if base.B2i32(uH == jM)|base.B2i32(dd == jM) != 0 {
		goto gL
	}
	fu = bE
gM:
	uK = m.G1
	if uK == 0 {
		goto gN
	}
	df = fu
	goto gD
gL:
	m.StepsLeft = b - 1
	uI = Fn1440(m, de, bE, 8199, 8)
	a = m.M
	b = m.StepsLeft
	uJ = m.G1
	if uJ == 1 {
		fw = bE
		fx = bF
		fy = 0
		goto q
	}
	fu = uI
	goto gM
gN:
	fA = fu
	goto p
gE:
	m.StepsLeft = b - 1
	uM = Fn1440(m, de, df, 7, 20)
	a = m.M
	b = m.StepsLeft
	jN = 1
	uN = m.G1
	if uN == jN {
		fw = df
		fx = bF
		fy = jN
		goto q
	}
	aO = uM
	goto gF
gG:
	jO = aO + 12
	*(*int32)(unsafe.Add(a, uint32(jO))) = 0
	fv = jO
	goto gH
gI:
	m.StepsLeft = b - 1
	uQ = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	uR = m.G1
	if uR == 1 {
		fw = aO
		fx = fv
		fy = 2
		goto q
	}
	jP = uQ
	goto gJ
gK:
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(aO+16))) = jP
	fA = aO
	goto p
gn:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(bG+4))) = jQ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jQ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bG
	dg = c + 16
	goto gp
gq:
	m.StepsLeft = b - 1
	u5 = Fn1624(m, A, 1935, dg)
	a = m.M
	b = m.StepsLeft
	u6 = m.G1
	if u6 == 1 {
		e = C
		f = A
		g = dg
		h = bG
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
	fB = v + 32
	va = int32(*(*uint16)(unsafe.Add(a, uint32(fB))))
	jZ = va & -2
	j0 = base.B2i32(C == 0)
	fC = jZ | j0
	*(*uint16)(unsafe.Add(a, uint32(fB))) = uint16(fC)
	if C != 0 {
		S = C
		gz = jZ
		ac = j0
		d2 = fB
		d3 = aN
		d4 = w
		s = v
		G = aj
		ad = r
		E = fC
		H = y
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	fD = y + 12
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if vb&32 != 0 {
		goto gO
	}
	fE = fD
gP:
	j1 = 0
	fF = j1
	fG = fE
	fH = fE
	aA = fD
	fI = j1
	aB = fC
	goto bV
gO:
	vc = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = vc
	goto gP
bW:
	aC = fF
	aP = fG
	al = fH
	W = fI
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch dh {
	case 0:
		goto gR
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto X
	case 9:
		goto gS
	default:
	}
	if dh != 32 {
		goto X
	}
gS:
	if aC != 0 {
		di = aC
		dj = W
		goto r
	}
	if W == 0 {
		di = aC
		dj = W
		goto r
	}
	j2 = aP - W
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j2
	di = j2
	dj = W
r:
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	fJ = di
	dk = ve
	dl = dj
gT:
	vf = 16911761
	aQ = base.I32_extend8_s(dk)
	vg = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if vg == aQ&255 {
		goto gU
	}
	vh = 16911762
	vi = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if vi == aQ&255 {
		bH = vh
		bI = 21
		goto f
	}
	vj = 16911763
	vk = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if vk == aQ&255 {
		bH = vj
		bI = 20
		goto f
	}
	j3 = 19
	j4 = 16911764
	vl = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if vl == aQ&255 {
		j9 = j4
		fM = j3
		goto gV
	}
	dm = j4
	fK = j3
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vm = *(*int32)(unsafe.Add(a, uint32(dm)))
	j5 = vm ^ aQ&255*16843009
	j6 = -2139062144
	if (16843008-j5|j5)&j6 != j6 {
		bH = dm
		bI = fK
		goto f
	}
	j7 = 4
	j8 = dm + j7
	fL = fK - j7
	if 3 < uint32(fL) {
		dm = j8
		fK = fL
		goto gW
	}
	j9 = j8
	fM = fL
gV:
	if fM == 0 {
		goto gX
	}
	bH = j9
	bI = fM
f:
	dn = bH
	ka = bI
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if aQ&255 == vn {
		goto gZ
	}
	kb = 1
	kc = ka - kb
	if kc != 0 {
		dn = dn + kb
		ka = kc
		goto gY
	}
gX:
	kd = 0
g0:
	if fJ != 0 {
		dp = fJ
		fN = dk
		goto Y
	}
	ke = 0
	do = dk&255 - 47
	switch do {
	case 0:
		goto g1
	default:
		dp = ke
		fN = do
	case 14:
		du = ke
		aS = aP
		aD = al
		aT = do
		R = dl
		K = aB
		goto n
	}
Y:
	if kd != 0 {
		du = dp
		aS = aP
		aD = al
		aT = fN
		R = dl
		K = aB
		goto n
	}
	kg = 1
	aC = dp
	aP = aP + kg
	al = al + kg
	W = dl
	goto gQ
gR:
	bJ = aC
	bK = aP
	aR = base.B2i32(W == 0)
	dq = dh
	bL = W
	goto bX
X:
	if W != 0 {
		fJ = aC
		dk = dh
		dl = W
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	di = aC
	dj = al
	goto r
gU:
	bH = vf
	bI = 22
	goto f
gZ:
	kd = dn
	goto g0
g1:
	kf = 256
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kf
	dp = kf
	fN = do
	goto Y
bY:
	if aR != 0 {
		fQ = bJ
		fR = aR
		dt = aB
		goto B
	}
	if bJ == 0 {
		goto g2
	}
	fO = bJ
g3:
	vp = base.B2i32(8 < uint32(fO-1))
	if 8 < uint32(fO-1) {
		fQ = vp
		fR = aR
		dt = aB
		goto B
	}
	dr = c + 16
	goto bZ
g2:
	kh = bK - bL
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kh
	fO = kh
	goto g3
b0:
	m.StepsLeft = b - 1
	vr = Fn6027(m, dr, 17120512, 29, 9, 1936)
	a = m.M
	b = m.StepsLeft
	vs = m.G1
	if vs == 1 {
		e = C
		f = dr
		g = bK
		h = aR
		i = dq
		j = aA
		k = v
		l = bL
		n = r
		o = aB
		p = y
		q = 16
		goto a
	}
	ds = vr
	goto b1
b2:
	fP = v + 32
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	if ds != 0 {
		du = fP
		aS = bK
		aD = ds
		aT = dq
		R = bL
		K = ki
		goto n
	}
	kj = fP
	kk = ki
	goto b3
b4:
	kl = v + 32
	km = dt & 65534
	*(*uint16)(unsafe.Add(a, uint32(kl))) = uint16(km)
	kn = kl
	ko = km
	goto b5
b6:
	fS = K & 1
	if fS != 0 {
		S = C
		gz = fS
		ac = aS
		d2 = aD
		d3 = aT
		d4 = aA
		s = v
		G = R
		ad = r
		E = K
		H = y
		goto F
	}
	fT = fS
	goto b7
b8:
	aU = 0
	vx = m.G1
	if vx == 2 {
		goto g4
	}
	bN = aU
	kp = aU
	kq = aU
	kr = aU
	ks = aU
g5:
	vH = m.G1
	if vH == 2 {
		goto g6
	}
	dv = aU
g7:
	vO = m.G1
	if vO == 0 {
		goto g8
	}
	bO = kp
	bP = kq
	dw = kr
	dx = ks
g9:
	vS = m.G1
	if bO != 0 {
		goto ha
	}
	ku = 1
hb:
	if ku != 0 {
		goto hc
	}
	bQ = bN
hd:
	vX = m.G1
	if base.B2i32(vX == 0)|base.B2i32(dv == 1) != 0 {
		goto he
	}
	bR = bO
hf:
	v0 = m.G1
	if v0 == 0 {
		goto hg
	}
	dy = bQ
	fV = bP
hh:
	v1 = m.G1
	if base.B2i32(v1 == 0)|base.B2i32(dv == 2) != 0 {
		goto hi
	}
	fW = dy
hj:
	v4 = m.G1
	if v4 == 0 {
		goto hk
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	wf = m.G1
	if wf == 1 {
		e = C
		f = fT
		g = aS
		h = aD
		i = aT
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
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA - 20
	vB = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(vB)))
	vC = *(*int32)(unsafe.Add(a, uint32(bM)))
	vD = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	vE = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	vF = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	vG = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bN = vC
	kp = vG
	kq = vD
	kr = vE
	ks = vF
	goto g5
t:
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = f0
	v8 = m.G2
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = wa + 4
	wb = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = fX
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = dx
	wc = m.G2
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = we + 20
	f1 = 0
	goto s
g6:
	vI = m.G2
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = vK - 4
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	dv = vN
	goto g7
g8:
	kt = bN + 13
	m.StepsLeft = b - 1
	vP = Fn1448(m, kt)
	a = m.M
	b = m.StepsLeft
	vQ = *(*int32)(unsafe.Add(a, _consts[1]))
	vR = *(*int32)(unsafe.Add(a, _consts[9]))
	bO = base.B2i32(vP == 0)
	bP = kt
	dw = vQ
	dx = vR
	goto g9
ha:
	ku = vS
	goto hb
hc:
	vT = m.G1
	kv = 0
	if base.B2i32(vT == kv)|base.B2i32(dv == kv) != 0 {
		goto hl
	}
	fU = bN
hm:
	vW = m.G1
	if vW == 0 {
		goto hn
	}
	bQ = fU
	goto hd
hl:
	m.StepsLeft = b - 1
	vU = Fn1440(m, dw, dx, 5, bP)
	a = m.M
	b = m.StepsLeft
	vV = m.G1
	if vV == 1 {
		fX = bN
		fY = bO
		fZ = bP
		f0 = 0
		goto t
	}
	fU = vU
	goto hm
hn:
	f1 = fU
	goto s
he:
	m.StepsLeft = b - 1
	vY = Fn1440(m, dw, dx, 8197, 20)
	a = m.M
	b = m.StepsLeft
	kw = 1
	vZ = m.G1
	if vZ == kw {
		fX = bQ
		fY = bO
		fZ = bP
		f0 = kw
		goto t
	}
	bR = vY
	goto hf
hg:
	*(*int32)(unsafe.Add(a, uint32(bR+16))) = bQ
	dy = bQ + 1
	fV = bR + 12
	goto hh
hi:
	kx = 1
	m.StepsLeft = b - 1
	v2 = Fn1544(m, dy, kx)
	a = m.M
	b = m.StepsLeft
	v3 = m.G1
	if v3 == kx {
		fX = dy
		fY = bR
		fZ = fV
		f0 = 2
		goto t
	}
	fW = v2
	goto hj
hk:
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	v5 = 0
	*(*uint8)(unsafe.Add(a, uint32(fW))) = uint8(v5)
	f1 = bR
	goto s
ca:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = 0
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if wh&32 != 0 {
		goto ho
	}
	dz = aA
hp:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	ky = base.B2i32(dA == 0)
	if dA == 0 {
		aW = C
		aa = X
		dT = ky
		dU = aD
		aX = dA
		aY = dz
		ab = v
		aZ = R
		a0 = r
		a1 = K
		aE = y
		goto o
	}
	kz = ky
	kA = dA
	kB = dz
	goto cb
ho:
	wi = *(*int32)(unsafe.Add(a, uint32(aA)))
	dz = wi
	goto hp
cc:
	an = f2
	goto cd
ce:
	switch an {
	case 0:
		aW = C
		aa = X
		dT = aV
		dU = an
		aX = am
		aY = Y
		ab = v
		aZ = R
		a0 = r
		a1 = K
		aE = y
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8:
		kD = aV
		goto hq
	case 9:
		dF = aV
		dG = an
		f7 = am
		goto D
	default:
	}
	kC = base.B2i32(an == 32)
	if an == 32 {
		dF = kC
		dG = an
		f7 = am
		goto D
	}
	kD = kC
hq:
	kE = kD
	dB = 0
	kF = am
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = kF & 255
	switch dC {
	case 0, 9:
		kI = kE
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto hs
	default:
	}
	wl = base.B2i32(dC == 32)
	if dC == 32 {
		kI = wl
		goto Z
	}
hs:
	kG = 1
	kH = dB + Y + kG
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	kE = kH
	dB = dB + kG
	kF = wm
	goto hr
ht:
	f3 = kI
	ao = dB
	dD = dC
	goto cf
Z:
	goto ht
cg:
	m.StepsLeft = b - 1
	wo = Fn4020(m, X, Y, ao)
	a = m.M
	b = m.StepsLeft
	wp = m.G1
	if wp == 1 {
		e = C
		f = X
		g = f3
		h = ao
		i = dD
		j = Y
		k = v
		l = R
		n = r
		o = K
		p = y
		q = 18
		goto a
	}
	f4 = wo
	goto ch
ci:
	kJ = 1
	m.StepsLeft = b - 1
	wr = Fn4020(m, X, 16938476, kJ)
	a = m.M
	b = m.StepsLeft
	ws = m.G1
	if ws == kJ {
		e = C
		f = X
		g = f4
		h = ao
		i = dD
		j = Y
		k = v
		l = R
		n = r
		o = K
		p = y
		q = 19
		goto a
	}
	dE = wr
	goto cj
ck:
	f5 = ao + Y
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if f6 != 0 {
		aV = dE
		f2 = ao
		am = f6
		Y = f5
		goto C
	}
	aW = C
	aa = X
	dT = dE
	dU = ao
	aX = f6
	aY = f5
	ab = v
	aZ = R
	a0 = r
	a1 = K
	aE = y
	goto o
cl:
	kK = Y + 1
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	aV = dF
	f2 = dG
	am = wv
	Y = kK
	goto C
cm:
	wx = *(*int32)(unsafe.Add(a, _consts[6]))
	dQ = wx
	goto cn
co:
	m.StepsLeft = b - 1
	Fn1016(m, dQ, 16784800, 0)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		e = dQ
		f = dH
		g = dI
		h = dJ
		i = dK
		j = dL
		k = dM
		l = dN
		n = r
		o = dO
		p = dP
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
	wC = m.G1
	if wC == 2 {
		goto hu
	}
	gj = dR
	kN = kL
hv:
	wJ = m.G1
	if wJ == 2 {
		goto hw
	}
	kO = kL
hx:
	wQ = m.G1
	if wQ == 0 {
		goto hy
	}
	gk = gj
	gl = kN
hz:
	wT = m.G1
	kP = 0
	if base.B2i32(wT == kP)|base.B2i32(kO == kP) != 0 {
		goto hA
	}
hB:
	wV = m.G1
	if wV == 0 {
		goto hC
	}
hD:
	w5 = m.G1
	if w5 == 1 {
		e = dR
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
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF - 8
	wG = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(wG)))
	wH = *(*int32)(unsafe.Add(a, uint32(kM)))
	wI = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	gj = wH
	kN = wI
	goto hv
hE:
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = 0
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 + 4
	w1 = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = gk
	*(*int32)(unsafe.Add(a, uint32(kQ)+4)) = gl
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 + 8
	goto hD
hw:
	wK = m.G2
	wL = m.G2
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = wM - 4
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	kO = wP
	goto hx
hy:
	wR = m.G0
	dS = wR - 16
	m.G0 = dS
	*(*int32)(unsafe.Add(a, uint32(dS))) = gj
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = 4
	wS = *(*int32)(unsafe.Add(a, _consts[6]))
	gk = wS
	gl = dS
	goto hz
hA:
	m.StepsLeft = b - 1
	Fn1016(m, gk, 16898163, gl)
	a = m.M
	b = m.StepsLeft
	wU = m.G1
	if wU == 1 {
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
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if w8&32 != 0 {
		goto hF
	}
	Z = kS
hG:
	if Z&3 == 0 {
		a2 = Z
		goto g
	}
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if xa == 0 {
		goto hH
	}
	dV = Z + 1
	if dV&3 == 0 {
		a2 = dV
		goto g
	}
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if xb == 0 {
		bT = dV
		goto h
	}
	dW = Z + 2
	if dW&3 == 0 {
		a2 = dW
		goto g
	}
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if xc == 0 {
		bT = dW
		goto h
	}
	kT = 3
	dX = Z + kT
	if dX&kT == 0 {
		a2 = dX
		goto g
	}
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if xd == 0 {
		bT = dX
		goto h
	}
	gm = Z + 4
	if gm&3 != 0 {
		bT = gm
		goto h
	}
	a2 = gm
g:
	kU = a2 - 5
	kV = a2 - 4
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
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if xe != 0 {
		k0 = k2
		gp = gp + k1
		goto hJ
	}
	bT = k2
h:
	k3 = bT - Z
hK:
	bU = k3
	gq = Z
	goto cw
hF:
	w9 = *(*int32)(unsafe.Add(a, uint32(kS)))
	Z = w9
	goto hG
hH:
	k3 = 0
	goto hK
cx:
	k4 = 0
	xg = m.G1
	if xg == 2 {
		goto hL
	}
	dY = aa
	gs = k4
	dZ = bU
hM:
	xo = m.G1
	if xo == 2 {
		goto hN
	}
	gt = k4
hO:
	xv = m.G1
	k5 = 0
	if base.B2i32(xv == k5)|base.B2i32(gt == k5) != 0 {
		goto hP
	}
	d0 = dZ
hQ:
	xy = m.G1
	if base.B2i32(xy == 0)|base.B2i32(gt == 1) != 0 {
		goto hR
	}
hS:
	xA = m.G1
	if xA == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	xK = m.G1
	if xK == 1 {
		e = aW
		f = aa
		g = bU
		h = gq
		i = aX
		j = aY
		k = ab
		l = aZ
		n = a0
		o = a1
		p = aE
		q = 22
		goto a
	}
	a3 = k9
	goto cy
hL:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 12
	xk = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(xk)))
	xl = *(*int32)(unsafe.Add(a, uint32(gr)))
	xm = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	xn = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	dY = xl
	gs = xm
	dZ = xn
	goto hM
ab:
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = k8
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF + 4
	xG = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(xG)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = dY
	*(*int32)(unsafe.Add(a, uint32(gu)+4)) = gs
	*(*int32)(unsafe.Add(a, uint32(gu)+8)) = k7
	xH = m.G2
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xH))) = xJ + 12
	k9 = 0
	goto aa
hN:
	xp = m.G2
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xr - 4
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	gt = xu
	goto hO
hP:
	m.StepsLeft = b - 1
	xw = Fn4066(m, dY, gs, dZ)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		k7 = dZ
		k8 = 0
		goto ab
	}
	d0 = xw
	goto hQ
hR:
	m.StepsLeft = b - 1
	Fn4052(m, d0, dY)
	a = m.M
	b = m.StepsLeft
	k6 = 1
	xz = m.G1
	if xz == k6 {
		k7 = d0
		k8 = k6
		goto ab
	}
	goto hS
hT:
	k9 = d0
	goto aa
cz:
	la = a3 + 4
	*(*int32)(unsafe.Add(a, uint32(la))) = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = a3
	gv = la
	goto cA
cB:
	xN = m.G1
	if xN == 2 {
		goto hU
	}
	gw = a3
	d1 = aE
hV:
	xU = m.G1
	if xU == 2 {
		goto hW
	}
	gx = 0
hX:
	x1 = m.G1
	lc = 0
	if base.B2i32(x1 == lc)|base.B2i32(gx == lc) != 0 {
		goto hY
	}
	gy = d1
hZ:
	x4 = m.G1
	if base.B2i32(x4 == 0)|base.B2i32(gx == 1) != 0 {
		goto h0
	}
ac:
	yg = m.G1
	if yg == 1 {
		e = aW
		f = gv
		g = bU
		h = a3
		i = aX
		j = aY
		k = ab
		l = aZ
		n = a0
		o = a1
		p = aE
		q = 23
		goto a
	}
	goto cC
hU:
	xO = m.G2
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = xQ - 8
	xR = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(xR)))
	xS = *(*int32)(unsafe.Add(a, uint32(lb)))
	xT = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	gw = xS
	d1 = xT
	goto hV
ad:
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = lf
	x9 = m.G2
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = yb + 4
	yc = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(yc)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = gw
	*(*int32)(unsafe.Add(a, uint32(lg)+4)) = le
	yd = m.G2
	ye = m.G2
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	*(*int32)(unsafe.Add(a, uint32(yd))) = yf + 8
	goto ac
hW:
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX - 4
	xY = m.G2
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	gx = x0
	goto hX
hY:
	m.StepsLeft = b - 1
	x2 = Fn604(m, d1)
	a = m.M
	b = m.StepsLeft
	x3 = m.G1
	if x3 == 1 {
		le = d1
		lf = 0
		goto ad
	}
	gy = x2
	goto hZ
h0:
	m.StepsLeft = b - 1
	x5 = Fn626(m, gw, gy)
	a = m.M
	b = m.StepsLeft
	ld = 1
	x6 = m.G1
	if x6 == ld {
		le = gy
		lf = ld
		goto ad
	}
	goto ac
cD:
	lh = ab + 32
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(lh))))
	li = lh
	lj = yi
	goto cE
cF:
	d5 = gz
	goto cG
cH:
	if d5 != 0 {
		lT = d5
		lU = d2
		b6 = d3
		aG = d4
		goto cP
	}
	lk = 0
	gA = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if gA&-3 == lk {
		gB = lk
		goto ae
	}
	ll = gA + 12
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+1)))
	if yl&32 == 0 {
		gB = ll
		goto ae
	}
	ym = *(*int32)(unsafe.Add(a, uint32(ll)))
	gB = ym
ae:
	gC = *(*int32)(unsafe.Add(a, uint32(s)))
	lm = gC + 12
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+1)))
	if yn&32 != 0 {
		goto h1
	}
	ln = lm
h2:
	bV = c + 16
	d6 = ln
	bW = gB
	d7 = gC
	goto cI
h1:
	yo = *(*int32)(unsafe.Add(a, uint32(lm)))
	ln = yo
	goto h2
cJ:
	yq = m.G1
	if yq == 2 {
		goto h3
	}
	bY = bW
	lo = O
	gD = d6
	gE = bV
	gF = 4096
h4:
	yA = m.G1
	if yA == 2 {
		goto h5
	}
	gG = O
h6:
	lp = 0
	yH = m.G1
	if yH != 0 {
		goto h7
	}
	d8 = base.B2i32(bY == lp)
h8:
	yI = m.G1
	if d8|yI == 0 {
		b2 = bY
		ea = lp
		goto af
	}
	yJ = m.G1
	lq = 0
	if base.B2i32(yJ == lq)|base.B2i32(gG == lq) != 0 {
		goto h9
	}
	b1 = bY
ia:
	zf = m.G1
	if zf != 0 {
		goto ib
	}
	if b1 == 0 {
		goto ic
	}
	m.StepsLeft = b - 1
	zg = Fn6046(m, b1)
	a = m.M
	b = m.StepsLeft
	gM = zg + 1
	m.StepsLeft = b - 1
	d9 = Fn6052(m, gM)
	a = m.M
	b = m.StepsLeft
	if d9 == 0 {
		goto ag
	}
	if gM == 0 {
		goto ag
	}
	base.MemoryCopy(m, d9, b1, gM)
ag:
	ly = d9
	lz = d9
id:
	b2 = ly
	ea = lz
af:
	if b2 != 0 {
		goto ie
	}
	lA = 16896246
ig:
	zh = m.G1
	if zh != 0 {
		goto ih
	}
	eb = lA
ii:
	zi = m.G1
	if base.B2i32(zi == 0)|base.B2i32(gG == 1) != 0 {
		goto ij
	}
	lB = eb
ik:
	zl = m.G1
	if zl == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	zv = m.G1
	if zv == 1 {
		e = S
		f = bV
		g = ac
		h = d6
		i = bW
		j = d7
		k = s
		l = G
		n = ad
		o = E
		p = H
		q = 24
		goto a
	}
	b4 = lF
	goto cK
h3:
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt - 20
	yu = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(yu)))
	yv = *(*int32)(unsafe.Add(a, uint32(bX)))
	yw = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	yx = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	yy = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	yz = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = yz
	lo = yy
	gD = yv
	gE = yw
	gF = yx
	goto h4
ai:
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = lE
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 4
	zr = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = gD
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = lC
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = lD
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 20
	lF = 0
	goto ah
h5:
	yB = m.G2
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = yD - 4
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	gG = yG
	goto h6
h7:
	d8 = lo
	goto h8
h9:
	bZ = 0
	yK = m.G1
	if yK == 2 {
		goto im
	}
	aF = 16875512
in:
	yR = m.G1
	yS = m.G1
	if yS == 2 {
		goto io
	}
	lr = bZ
ip:
	if base.B2i32(yR == 0)|base.B2i32(lr == 0) != 0 {
		goto iq
	}
ir:
	y0 = m.G1
	if y0 == 0 {
		goto is
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ze = m.G1
	if ze == 1 {
		lC = bY
		lD = d8
		lE = 0
		goto ai
	}
	b1 = gL
	goto ia
im:
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN - 4
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	aF = yQ
	goto in
it:
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = 0
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	lw = 4
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 + lw
	y9 = m.G2
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	*(*int32)(unsafe.Add(a, uint32(za))) = aF
	zb = m.G2
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = zd + lw
	gL = 0
	goto u
io:
	yT = m.G2
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = yV - 4
	yW = m.G2
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	lr = yY
	goto ip
iq:
	m.StepsLeft = b - 1
	Fn5922(m)
	a = m.M
	b = m.StepsLeft
	yZ = m.G1
	if yZ == 1 {
		goto it
	}
	goto ir
is:
	m.StepsLeft = b - 1
	ls = Fn6040(m, aF, 61)
	a = m.M
	b = m.StepsLeft
	if aF == ls {
		goto iu
	}
	gH = ls - aF
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(gH+aF))))
	if y1 != 0 {
		b0 = bZ
		goto i
	}
	gI = *(*int32)(unsafe.Add(a, _consts[36]))
	if gI == 0 {
		b0 = bZ
		goto i
	}
	lt = *(*int32)(unsafe.Add(a, uint32(gI)))
	if lt == 0 {
		b0 = bZ
		goto i
	}
	gJ = lt
	gK = gI + 4
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	y2 = Fn6047(m, aF, gJ, gH)
	a = m.M
	b = m.StepsLeft
	if y2 == 0 {
		goto iw
	}
ix:
	lv = *(*int32)(unsafe.Add(a, uint32(gK)))
	if lv != 0 {
		gJ = lv
		gK = gK + 4
		goto iv
	}
	b0 = bZ
i:
	gL = b0
	goto u
iu:
	gL = 0
	goto u
iy:
	b0 = lu + 1
	goto i
iw:
	lu = gJ + gH
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	if y3 == 61 {
		goto iy
	}
	goto ix
ib:
	ly = b1
	lz = d8
	goto id
ic:
	lx = 0
	b2 = lx
	ea = lx
	goto af
ie:
	lA = b2
	goto ig
ih:
	eb = b2
	goto ii
ij:
	gN = 1
	m.StepsLeft = b - 1
	zj = Fn3037(m, gD, eb, gE, gF, gN)
	a = m.M
	b = m.StepsLeft
	zk = m.G1
	if zk == gN {
		lC = eb
		lD = ea
		lE = gN
		goto ai
	}
	lB = zj
	goto ik
il:
	m.StepsLeft = b - 1
	Fn6053(m, ea)
	a = m.M
	b = m.StepsLeft
	lF = lB
	goto ah
cL:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(d == 25) != 0 {
		goto iz
	}
	lQ = b4
iA:
	gV = lQ
	goto cM
iz:
	ec = 0
	zy = m.G1
	if zy == 2 {
		goto iB
	}
	ee = b4
	gO = ec
	gP = ec
	gQ = ec
iC:
	zH = m.G1
	if zH == 2 {
		goto iD
	}
	gR = ec
iE:
	zO = m.G1
	if zO == 0 {
		goto iF
	}
	ef = ee
iG:
	zQ = m.G1
	lG = 0
	if base.B2i32(zQ == lG)|base.B2i32(gR == lG) != 0 {
		goto iH
	}
iI:
	zS = m.G1
	if zS == 0 {
		goto iJ
	}
	b5 = ef
iK:
	zT = m.G1
	if zT == 0 {
		goto iL
	}
	gS = gO
	gT = gP
	gU = gQ
iM:
	zX = m.G1
	if base.B2i32(zX == 0)|base.B2i32(gR == 1) != 0 {
		goto iN
	}
	lJ = b5
iO:
	z0 = m.G1
	if z0 == 0 {
		goto iP
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Aa = m.G1
	if Aa == 1 {
		e = S
		f = bV
		g = ac
		h = b4
		i = bW
		j = d7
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
	zz = m.G2
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = zB - 16
	zC = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(zC)))
	zD = *(*int32)(unsafe.Add(a, uint32(ed)))
	zE = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	zF = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	zG = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	ee = zD
	gO = zG
	gP = zE
	gQ = zF
	goto iC
ak:
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z2))) = lO
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 + 4
	z6 = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(z6)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = lK
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = lM
	*(*int32)(unsafe.Add(a, uint32(eg)+8)) = lN
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = lL
	z7 = m.G2
	z8 = m.G2
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	*(*int32)(unsafe.Add(a, uint32(z7))) = z9 + 16
	lP = 0
	goto aj
iD:
	zI = m.G2
	zJ = m.G2
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = zK - 4
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	gR = zN
	goto iE
iF:
	if ee != 0 {
		b5 = ee
		goto iK
	}
	zP = *(*int32)(unsafe.Add(a, _consts[6]))
	ef = zP
	goto iG
iH:
	lH = 0
	m.StepsLeft = b - 1
	Fn1016(m, ef, 16820794, lH)
	a = m.M
	b = m.StepsLeft
	zR = m.G1
	if zR == 1 {
		lK = ef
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
	zU = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	zV = Fn6046(m, b5)
	a = m.M
	b = m.StepsLeft
	zW = *(*int32)(unsafe.Add(a, _consts[19]))
	gS = zV
	gT = zW
	gU = zU
	goto iM
iN:
	m.StepsLeft = b - 1
	zY = Fn3998(m, gU, b5, gS, gT)
	a = m.M
	b = m.StepsLeft
	lI = 1
	zZ = m.G1
	if zZ == lI {
		lK = b5
		lL = gS
		lM = gT
		lN = gU
		lO = lI
		goto ak
	}
	lJ = zY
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
	eh = lV & 1
	a4 = lV
	goto cR
cS:
	if eh != 0 {
		he = eh
		ae = ac
		a7 = a4
		ew = b6
		af = ad
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if gW != 0 {
		he = gW
		ae = ac
		a7 = a4
		ew = b6
		af = ad
		goto G
	}
	gX = gW
	goto cT
cU:
	a5 = 0
	Af = m.G1
	if Af == 2 {
		goto iQ
	}
	b8 = a5
	lW = a5
	lX = a5
	lY = a5
	lZ = a5
iR:
	Ap = m.G1
	if Ap == 2 {
		goto iS
	}
	ei = a5
iT:
	Aw = m.G1
	if Aw == 0 {
		goto iU
	}
	b9 = lW
	ca = lX
	ej = lY
	ek = lZ
iV:
	AA = m.G1
	if b9 != 0 {
		goto iW
	}
	l5 = 1
iX:
	if l5 != 0 {
		goto iY
	}
	cb = b8
iZ:
	AF = m.G1
	if base.B2i32(AF == 0)|base.B2i32(ei == 1) != 0 {
		goto i0
	}
	cc = b9
i1:
	AI = m.G1
	if AI == 0 {
		goto i2
	}
	el = cb
	gZ = ca
i3:
	AJ = m.G1
	if base.B2i32(AJ == 0)|base.B2i32(ei == 2) != 0 {
		goto i4
	}
	g0 = el
i5:
	AM = m.G1
	if AM == 0 {
		goto i6
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	AX = m.G1
	if AX == 1 {
		e = S
		f = gX
		g = ac
		h = a4
		i = b6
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
	Ag = m.G2
	Ah = m.G2
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = Ai - 20
	Aj = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(Aj)))
	Ak = *(*int32)(unsafe.Add(a, uint32(b7)))
	Al = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	Am = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	An = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	Ao = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = Ak
	lW = Ao
	lX = Al
	lY = Am
	lZ = An
	goto iR
w:
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AP))) = g4
	AQ = m.G2
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = AS + 4
	AT = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = g1
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = ej
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = ek
	AU = m.G2
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	*(*int32)(unsafe.Add(a, uint32(AU))) = AW + 20
	g5 = 0
	goto v
iS:
	Aq = m.G2
	Ar = m.G2
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = As - 4
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	ei = Av
	goto iT
iU:
	l4 = b8 + 13
	m.StepsLeft = b - 1
	Ax = Fn1448(m, l4)
	a = m.M
	b = m.StepsLeft
	Ay = *(*int32)(unsafe.Add(a, _consts[1]))
	Az = *(*int32)(unsafe.Add(a, _consts[9]))
	b9 = base.B2i32(Ax == 0)
	ca = l4
	ej = Ay
	ek = Az
	goto iV
iW:
	l5 = AA
	goto iX
iY:
	AB = m.G1
	l6 = 0
	if base.B2i32(AB == l6)|base.B2i32(ei == l6) != 0 {
		goto i7
	}
	gY = b8
i8:
	AE = m.G1
	if AE == 0 {
		goto i9
	}
	cb = gY
	goto iZ
i7:
	m.StepsLeft = b - 1
	AC = Fn1440(m, ej, ek, 5, ca)
	a = m.M
	b = m.StepsLeft
	AD = m.G1
	if AD == 1 {
		g1 = b8
		g2 = b9
		g3 = ca
		g4 = 0
		goto w
	}
	gY = AC
	goto i8
i9:
	g5 = gY
	goto v
i0:
	m.StepsLeft = b - 1
	AG = Fn1440(m, ej, ek, 8197, 20)
	a = m.M
	b = m.StepsLeft
	l7 = 1
	AH = m.G1
	if AH == l7 {
		g1 = cb
		g2 = b9
		g3 = ca
		g4 = l7
		goto w
	}
	cc = AG
	goto i1
i2:
	*(*int32)(unsafe.Add(a, uint32(cc+16))) = cb
	el = cb + 1
	gZ = cc + 12
	goto i3
i4:
	l8 = 1
	m.StepsLeft = b - 1
	AK = Fn1544(m, el, l8)
	a = m.M
	b = m.StepsLeft
	AL = m.G1
	if AL == l8 {
		g1 = el
		g2 = cc
		g3 = gZ
		g4 = 2
		goto w
	}
	g0 = AK
	goto i5
i6:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0
	AN = 0
	*(*uint8)(unsafe.Add(a, uint32(g0))) = uint8(AN)
	g5 = cc
	goto v
cW:
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(aH+4))) = l9
	em = base.B2i32(S <= l9)
	goto cX
cY:
	if em != 0 {
		mo = em
		mp = ac
		mq = a4
		mr = ad
		goto db
	}
	ma = S
	goto cZ
c1:
	A1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = A1
	en = c + 4124
	goto c2
c3:
	eo = 0
	A3 = m.G1
	if A3 == 2 {
		goto ja
	}
	cf = en
	mc = eo
	md = eo
jb:
	Bb = m.G1
	if Bb == 2 {
		goto jc
	}
	cg = eo
jd:
	Bi = m.G1
	if Bi == 0 {
		goto je
	}
	aI = mc
	mg = eo
	ch = md
jf:
	Bk = m.G1
	if Bk == 0 {
		goto jg
	}
jh:
	Bm = m.G1
	mh = 0
	if base.B2i32(Bm == mh)|base.B2i32(cg == mh) != 0 {
		goto ji
	}
	g8 = aI
jj:
	Bp = m.G1
	if Bp == 0 {
		goto jk
	}
jl:
	ep = g8
jm:
	Bq = m.G1
	if Bq != 0 {
		goto jn
	}
	ci = ch + 12
jo:
	Br = m.G1
	if base.B2i32(Br == 0)|base.B2i32(cg == 1) != 0 {
		goto jp
	}
	eq = ep
jq:
	Bu = m.G1
	if Bu == 0 {
		goto jr
	}
	er = eq
js:
	Bw = m.G1
	if base.B2i32(Bw == 0)|base.B2i32(cg == 2) != 0 {
		goto jt
	}
ju:
	By = m.G1
	if By == 0 {
		goto jv
	}
	g9 = er
jw:
	Bz = m.G1
	if Bz == 0 {
		goto jx
	}
	ha = g9
jy:
	BA = m.G1
	if base.B2i32(BA == 0)|base.B2i32(cg == 3) != 0 {
		goto jz
	}
jA:
	BC = m.G1
	if BC == 0 {
		goto jB
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	BM = m.G1
	if BM == 1 {
		e = S
		f = en
		g = g6
		h = ce
		i = aH
		j = aG
		k = s
		l = G
		n = a6
		o = E
		p = H
		q = 27
		goto a
	}
	ev = mk
	goto c4
ja:
	A4 = m.G2
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(A4))) = A6 - 12
	A7 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	A9 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	Ba = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	cf = A8
	mc = A9
	md = Ba
	goto jb
j:
	BD = m.G2
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	*(*int32)(unsafe.Add(a, uint32(BE))) = eu
	BF = m.G2
	BG = m.G2
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = BH + 4
	BI = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = es
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(hb)+8)) = ch
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL + 12
	mk = 0
	goto al
jc:
	Bc = m.G2
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = Be - 4
	Bf = m.G2
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	cg = Bh
	goto jd
je:
	Bj = m.G0
	me = Bj - 16
	m.G0 = me
	mf = *(*int32)(unsafe.Add(a, uint32(cf)))
	aI = mf
	mg = base.B2i32(mf == 0)
	ch = me
	goto jf
jg:
	if mg != 0 {
		goto am
	}
	if aI&3 != 0 {
		goto am
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if Bl&31 == 5 {
		ep = aI
		goto jm
	}
am:
	goto jh
ji:
	m.StepsLeft = b - 1
	Bn = Fn2845(m, aI, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	Bo = m.G1
	if Bo == 1 {
		es = cf
		et = aI
		eu = 0
		goto j
	}
	g8 = Bn
	goto jj
jk:
	*(*int32)(unsafe.Add(a, uint32(cf))) = g8
	goto jl
jn:
	ci = cf
	goto jo
jp:
	m.StepsLeft = b - 1
	Bs = Fn4059(m, ep, ci)
	a = m.M
	b = m.StepsLeft
	mi = 1
	Bt = m.G1
	if Bt == mi {
		es = ci
		et = ep
		eu = mi
		goto j
	}
	eq = Bs
	goto jq
jr:
	if eq != 0 {
		g9 = eq
		goto jw
	}
	mj = *(*int32)(unsafe.Add(a, _consts[6]))
	Bv = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if Bv != 0 {
		ha = mj
		goto jy
	}
	er = mj
	goto js
jt:
	m.StepsLeft = b - 1
	Fn1016(m, er, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	Bx = m.G1
	if Bx == 1 {
		es = ci
		et = er
		eu = 2
		goto j
	}
	goto ju
jv:
	base.Wasm_trap_unreachable()
	for {
	}
jx:
	m.G0 = ch + 16
	mk = g9
	goto al
jz:
	m.StepsLeft = b - 1
	Fn1016(m, ha, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	BB = m.G1
	if BB == 1 {
		es = ci
		et = ha
		eu = 3
		goto j
	}
	goto jA
jB:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	BO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	BP = *(*int32)(unsafe.Add(a, uint32(BO+8)))
	cj = BP + 1
	goto c6
c7:
	m.StepsLeft = b - 1
	BR = Fn4020(m, aH, ev, cj)
	a = m.M
	b = m.StepsLeft
	BS = m.G1
	if BS == 1 {
		e = S
		f = ev
		g = cj
		h = ce
		i = aH
		j = aG
		k = s
		l = G
		n = a6
		o = E
		p = H
		q = 28
		goto a
	}
	hc = BR
	goto c8
c9:
	ml = a6 + 4
	hd = ce - 1
	if hd != 0 {
		mb = hc
		g6 = cj
		ce = hd
		a6 = ml
		goto c0
	}
	mm = hd
	mn = ml
	goto da
dc:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = aH
	ms = s + 32
	BV = int32(*(*uint16)(unsafe.Add(a, uint32(ms))))
	mt = ms
	mu = BV
	goto dd
de:
	ag = he
	goto df
dg:
	if ag != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ex = S<<2 + 8
	goto dh
di:
	ck = 0
	BZ = m.G1
	if BZ == 2 {
		goto jC
	}
	cm = ex
	mv = ck
	mw = ck
	mx = ck
	my = ck
jD:
	B9 = m.G1
	if B9 == 2 {
		goto jE
	}
	ey = ck
jF:
	Cg = m.G1
	if Cg == 0 {
		goto jG
	}
	cn = mv
	co = mw
	ez = mx
	eA = my
jH:
	Ck = m.G1
	if cn != 0 {
		goto jI
	}
	mA = 1
jJ:
	if mA != 0 {
		goto jK
	}
	cp = cm
jL:
	Cp = m.G1
	if base.B2i32(Cp == 0)|base.B2i32(ey == 1) != 0 {
		goto jM
	}
	cq = cn
jN:
	Cs = m.G1
	if Cs == 0 {
		goto jO
	}
	eB = cp
	hg = co
jP:
	Ct = m.G1
	if base.B2i32(Ct == 0)|base.B2i32(ey == 2) != 0 {
		goto jQ
	}
	hh = eB
jR:
	Cw = m.G1
	if Cw == 0 {
		goto jS
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	CH = m.G1
	if CH == 1 {
		e = ex
		f = ag
		g = ae
		h = a7
		i = ew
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
	B0 = m.G2
	B1 = m.G2
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(B0))) = B2 - 20
	B3 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(B3)))
	B4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	B5 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	B6 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	B7 = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	B8 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cm = B4
	mv = B8
	mw = B5
	mx = B6
	my = B7
	goto jD
y:
	Cy = m.G2
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	*(*int32)(unsafe.Add(a, uint32(Cz))) = hl
	CA = m.G2
	CB = m.G2
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	*(*int32)(unsafe.Add(a, uint32(CA))) = CC + 4
	CD = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(CD)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = hi
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = ez
	*(*int32)(unsafe.Add(a, uint32(cr)+16)) = eA
	CE = m.G2
	CF = m.G2
	CG = *(*int32)(unsafe.Add(a, uint32(CF)))
	*(*int32)(unsafe.Add(a, uint32(CE))) = CG + 20
	hm = 0
	goto x
jE:
	Ca = m.G2
	Cb = m.G2
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = Cc - 4
	Cd = m.G2
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)))
	ey = Cf
	goto jF
jG:
	mz = cm + 13
	m.StepsLeft = b - 1
	Ch = Fn1448(m, mz)
	a = m.M
	b = m.StepsLeft
	Ci = *(*int32)(unsafe.Add(a, _consts[1]))
	Cj = *(*int32)(unsafe.Add(a, _consts[9]))
	cn = base.B2i32(Ch == 0)
	co = mz
	ez = Ci
	eA = Cj
	goto jH
jI:
	mA = Ck
	goto jJ
jK:
	Cl = m.G1
	mB = 0
	if base.B2i32(Cl == mB)|base.B2i32(ey == mB) != 0 {
		goto jT
	}
	hf = cm
jU:
	Co = m.G1
	if Co == 0 {
		goto jV
	}
	cp = hf
	goto jL
jT:
	m.StepsLeft = b - 1
	Cm = Fn1440(m, ez, eA, 5, co)
	a = m.M
	b = m.StepsLeft
	Cn = m.G1
	if Cn == 1 {
		hi = cm
		hj = cn
		hk = co
		hl = 0
		goto y
	}
	hf = Cm
	goto jU
jV:
	hm = hf
	goto x
jM:
	m.StepsLeft = b - 1
	Cq = Fn1440(m, ez, eA, 8197, 20)
	a = m.M
	b = m.StepsLeft
	mC = 1
	Cr = m.G1
	if Cr == mC {
		hi = cp
		hj = cn
		hk = co
		hl = mC
		goto y
	}
	cq = Cq
	goto jN
jO:
	*(*int32)(unsafe.Add(a, uint32(cq+16))) = cp
	eB = cp + 1
	hg = cq + 12
	goto jP
jQ:
	mD = 1
	m.StepsLeft = b - 1
	Cu = Fn1544(m, eB, mD)
	a = m.M
	b = m.StepsLeft
	Cv = m.G1
	if Cv == mD {
		hi = eB
		hj = cq
		hk = hg
		hl = 2
		goto y
	}
	hh = Cu
	goto jR
jS:
	*(*int32)(unsafe.Add(a, uint32(hg))) = hh
	Cx = 0
	*(*uint8)(unsafe.Add(a, uint32(hh))) = uint8(Cx)
	hm = cq
	goto x
dk:
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 0
	eC = c + 8
	goto dl
dm:
	m.StepsLeft = b - 1
	CK = Fn4020(m, L, eC, 4)
	a = m.M
	b = m.StepsLeft
	CL = m.G1
	if CL == 1 {
		e = eC
		f = ag
		g = ae
		h = a7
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
	mE = CK
	goto dn
do:
	mF = 12
	hn = *(*int32)(unsafe.Add(a, uint32(s+mF)))
	mG = hn + mF
	CN = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+1)))
	if CN&32 != 0 {
		goto jW
	}
	cs = mG
jX:
	CP = *(*int32)(unsafe.Add(a, uint32(hn+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cs
	mH = cs + CP
	eD = base.B2i32(uint32(mH) <= uint32(cs))
	ho = cs
	ap = mH
	goto dp
jW:
	CO = *(*int32)(unsafe.Add(a, uint32(mG)))
	cs = CO
	goto jX
dq:
	mI = CQ
	goto dr
ds:
	mJ = eD
	hp = ho
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CR = m.G1
	if CR != 0 {
		goto jZ
	}
	eE = c + 12
j0:
	CS = m.G1
	if base.B2i32(CS == 0)|base.B2i32(d == 31) != 0 {
		goto j1
	}
	mK = eE
j2:
	CV = m.G1
	if CV == 0 {
		goto j3
	}
	mX = mK
	mY = hp
j4:
	mZ = mX
	cv = mY
	goto dt
jZ:
	eE = mJ
	goto j0
j1:
	m.StepsLeft = b - 1
	CT = Fn4020(m, L, eE, 4)
	a = m.M
	b = m.StepsLeft
	CU = m.G1
	if CU == 1 {
		e = eE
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
	mK = CT
	goto j2
j3:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah&3 == 0 {
		a8 = ah
		goto k
	}
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if CW == 0 {
		goto j5
	}
	eF = ah + 1
	if eF&3 == 0 {
		a8 = eF
		goto k
	}
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if CX == 0 {
		ct = eF
		goto l
	}
	eG = ah + 2
	if eG&3 == 0 {
		a8 = eG
		goto k
	}
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if CY == 0 {
		ct = eG
		goto l
	}
	mL = 3
	eH = ah + mL
	if eH&mL == 0 {
		a8 = eH
		goto k
	}
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if CZ == 0 {
		ct = eH
		goto l
	}
	hq = ah + 4
	if hq&3 != 0 {
		ct = hq
		goto l
	}
	a8 = hq
k:
	mM = a8 - 5
	mN = a8 - 4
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
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if C0 != 0 {
		mS = mU
		hs = hs + mT
		goto j7
	}
	ct = mU
l:
	mV = ct - ah
j8:
	cu = mV + ah + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu
	mW = base.B2i32(uint32(cu) < uint32(ap))
	if uint32(cu) < uint32(ap) {
		mJ = mW
		hp = cu
		goto jY
	}
	mX = mW
	mY = cu
	goto j4
j5:
	mV = 0
	goto j8
du:
	eI = mZ
	goto dv
dw:
	m.StepsLeft = b - 1
	C3 = Fn4020(m, L, eI, 4)
	a = m.M
	b = m.StepsLeft
	C4 = m.G1
	if C4 == 1 {
		e = eI
		f = ag
		g = ae
		h = cv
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
	m0 = C3
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = L
	cw = c + 4124
	goto dz
dA:
	ht = 0
	C7 = m.G1
	if C7 == 2 {
		goto j9
	}
	eJ = cw
	m2 = ht
ka:
	De = m.G1
	if De == 2 {
		goto kb
	}
	m3 = ht
kc:
	Dl = m.G1
	if Dl == 0 {
		goto kd
	}
	a9 = m2
	m5 = ht
ke:
	Dm = m.G1
	if Dm == 0 {
		goto kf
	}
kg:
	Do = m.G1
	m6 = 0
	if base.B2i32(Do == m6)|base.B2i32(m3 == m6) != 0 {
		goto kh
	}
	m7 = a9
ki:
	Dr = m.G1
	if Dr == 0 {
		goto kj
	}
an:
	Ds = m.G1
	if Ds == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	DC = m.G1
	if DC == 1 {
		e = cw
		f = ag
		g = ae
		h = cv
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
	C8 = m.G2
	C9 = m.G2
	Da = *(*int32)(unsafe.Add(a, uint32(C9)))
	*(*int32)(unsafe.Add(a, uint32(C8))) = Da - 8
	Db = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(Db)))
	Dc = *(*int32)(unsafe.Add(a, uint32(m1)))
	Dd = *(*int32)(unsafe.Add(a, uint32(m1)+4))
	eJ = Dc
	m2 = Dd
	goto ka
kk:
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(Du))) = 0
	Dv = m.G2
	Dw = m.G2
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)))
	*(*int32)(unsafe.Add(a, uint32(Dv))) = Dx + 4
	Dy = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(Dy)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = eJ
	*(*int32)(unsafe.Add(a, uint32(m8)+4)) = a9
	Dz = m.G2
	DA = m.G2
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	*(*int32)(unsafe.Add(a, uint32(Dz))) = DB + 8
	goto ao
kb:
	Df = m.G2
	Dg = m.G2
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	*(*int32)(unsafe.Add(a, uint32(Df))) = Dh - 4
	Di = m.G2
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)))
	m3 = Dk
	goto kc
kd:
	m4 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	a9 = m4
	m5 = base.B2i32(m4 == 0)
	goto ke
kf:
	if m5 != 0 {
		goto ap
	}
	if a9&3 != 0 {
		goto ap
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if Dn&31 == 5 {
		goto an
	}
ap:
	goto kg
kh:
	m.StepsLeft = b - 1
	Dp = Fn2845(m, a9, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	Dq = m.G1
	if Dq == 1 {
		goto kk
	}
	m7 = Dp
	goto ki
kj:
	*(*int32)(unsafe.Add(a, uint32(eJ))) = m7
	goto an
dC:
	hu = 0
	DE = m.G1
	if DE == 2 {
		goto kl
	}
	hw = 8
	hx = hu
	m9 = hu
km:
	DM = m.G1
	if DM == 2 {
		goto kn
	}
	na = hu
ko:
	DT = m.G1
	if DT == 0 {
		goto kp
	}
	eK = hw
	hy = m9
kq:
	DV = m.G1
	nb = 0
	if base.B2i32(DV == nb)|base.B2i32(na == nb) != 0 {
		goto kr
	}
	nc = eK
ks:
	DY = m.G1
	if DY == 0 {
		goto kt
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	D8 = m.G1
	if D8 == 1 {
		e = cw
		f = ag
		g = ae
		h = cv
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
	eL = nd
	goto dD
kl:
	DF = m.G2
	DG = m.G2
	DH = *(*int32)(unsafe.Add(a, uint32(DG)))
	*(*int32)(unsafe.Add(a, uint32(DF))) = DH - 12
	DI = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(DI)))
	DJ = *(*int32)(unsafe.Add(a, uint32(hv)))
	DK = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	DL = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	hw = DJ
	hx = DK
	m9 = DL
	goto km
ku:
	DZ = m.G2
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)))
	*(*int32)(unsafe.Add(a, uint32(D0))) = 0
	D1 = m.G2
	D2 = m.G2
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)))
	*(*int32)(unsafe.Add(a, uint32(D1))) = D3 + 4
	D4 = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = eK
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(hz)+8)) = hy
	D5 = m.G2
	D6 = m.G2
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)))
	*(*int32)(unsafe.Add(a, uint32(D5))) = D7 + 12
	nd = 0
	goto aq
kn:
	DN = m.G2
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	*(*int32)(unsafe.Add(a, uint32(DN))) = DP - 4
	DQ = m.G2
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	na = DS
	goto ko
kp:
	DU = *(*int32)(unsafe.Add(a, _consts[1]))
	eK = hw<<12 | 26
	hy = DU
	goto kq
kr:
	m.StepsLeft = b - 1
	DW = Fn1440(m, hy, hx, eK, 20)
	a = m.M
	b = m.StepsLeft
	DX = m.G1
	if DX == 1 {
		goto ku
	}
	nc = DW
	goto ks
kt:
	nd = nc
	goto aq
dE:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	ne = eM + 12
	Ea = *(*int32)(unsafe.Add(a, uint32(eM+8)))
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+1)))
	if Eb&32 != 0 {
		goto kv
	}
	nf = ne
kw:
	hA = nf
	ba = Ea
	hB = eM
	goto dF
kv:
	Ec = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = Ec
	goto kw
dG:
	ng = 0
	Ee = m.G1
	if Ee == 2 {
		goto kx
	}
	bb = ba
	ni = ng
ky:
	El = m.G1
	if El == 2 {
		goto kz
	}
	eN = ng
kA:
	Es = m.G1
	if Es != 0 {
		goto kB
	}
	eO = base.B2i32(bb < 0)
kC:
	Et = m.G1
	if Et == 0 {
		goto kD
	}
	cx = eO
kE:
	Ew = m.G1
	nj = 0
	if base.B2i32(Ew == nj)|base.B2i32(eN == nj) != 0 {
		goto kF
	}
	cy = bb
kG:
	Ez = m.G1
	if Ez == 0 {
		goto kH
	}
	hC = cy
	hD = cx
kI:
	EA = m.G1
	if base.B2i32(EA == 0)|base.B2i32(eN == 1) != 0 {
		goto kJ
	}
kK:
	EC = m.G1
	if EC == 0 {
		goto kL
	}
	nl = hC
	nm = hD
kM:
	ED = m.G1
	if base.B2i32(ED == 0)|base.B2i32(eN == 2) != 0 {
		goto kN
	}
kO:
	EF = m.G1
	if EF == 0 {
		goto kP
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	EP = m.G1
	if EP == 1 {
		e = cw
		f = hA
		g = ae
		h = ba
		i = eL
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
	Ef = m.G2
	Eg = m.G2
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)))
	*(*int32)(unsafe.Add(a, uint32(Ef))) = Eh - 8
	Ei = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(Ei)))
	Ej = *(*int32)(unsafe.Add(a, uint32(nh)))
	Ek = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	bb = Ej
	ni = Ek
	goto ky
z:
	EG = m.G2
	EH = *(*int32)(unsafe.Add(a, uint32(EG)))
	*(*int32)(unsafe.Add(a, uint32(EH))) = hG
	EI = m.G2
	EJ = m.G2
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	*(*int32)(unsafe.Add(a, uint32(EI))) = EK + 4
	EL = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(EL)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = hE
	*(*int32)(unsafe.Add(a, uint32(nn)+4)) = hF
	EM = m.G2
	EN = m.G2
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(EM))) = EO + 8
	no = 0
	goto ar
kz:
	Em = m.G2
	En = m.G2
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	*(*int32)(unsafe.Add(a, uint32(Em))) = Eo - 4
	Ep = m.G2
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)))
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	eN = Er
	goto kA
kB:
	eO = ni
	goto kC
kD:
	if eO != 0 {
		hC = bb
		hD = eO
		goto kI
	}
	Eu = *(*int32)(unsafe.Add(a, _consts[0]))
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu+552)))
	cx = Ev
	goto kE
kF:
	m.StepsLeft = b - 1
	Ex = Fn1430(m, cx, bb)
	a = m.M
	b = m.StepsLeft
	Ey = m.G1
	if Ey == 1 {
		hE = bb
		hF = cx
		hG = 0
		goto z
	}
	cy = Ex
	goto kG
kH:
	if cy == 0 {
		nl = cy
		nm = cx
		goto kM
	}
	no = cy
	goto ar
kJ:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	nk = 1
	EB = m.G1
	if EB == nk {
		hE = hC
		hF = hD
		hG = nk
		goto z
	}
	goto kK
kL:
	base.Wasm_trap_unreachable()
	for {
	}
kN:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	EE = m.G1
	if EE == 1 {
		hE = nl
		hF = nm
		hG = 2
		goto z
	}
	goto kO
kP:
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	if ba == 0 {
		goto as
	}
	if ba == 0 {
		goto as
	}
	base.MemoryCopy(m, hH, hA, ba)
as:
	np = 8
	*(*int32)(unsafe.Add(a, uint32(eL+np))) = hH
	*(*int32)(unsafe.Add(a, uint32(s+np))) = eL
	goto H
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = c + 4120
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
	ES = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nq
	m.StepsLeft = b - 1
	Fn1451(m, ES)
	a = m.M
	b = m.StepsLeft
	goto kR
}
func Fn3620(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, lY, lZ, l1, l2, l3, L, l4, l5, l6, l7, l8, l9, ma, mb, mc int32
	var md, me, mf, mg, mh, mi, mj, mk, j, hb, aS, T, V, W, hc, aT int32
	var hd, he, hf, hg, hh, bI, bJ, hi, bK, ml, mm, mn, mo, mp, mq, mr int32
	var i, ms, mt, hj, mu, mv, hk, mw, mx, my, mz, ds, d, D, c, bL int32
	var e, f, g, mA, hl, dt, du, mB, hm, mC, mD, as, mE, hn, ho, dv int32
	var h, mF, mG, mH, mI, mJ, bM, E, F, G, mK, hp, mL, mM, mN, mO int32
	var mP, hq, mQ, mR, bN, hr, mS, mT, mU, mV, mW, mX, mY, hs, mZ, m0 int32
	var ht, aU, m1, m2, dw, hu, m3, dx, hv, dy, m4, hw, m5, m6, dz, m7 int32
	var m8, m9, na, nb, nc, nd, hx, ne, nf, ng, hy, hz, nh, dA, ni, aV int32
	var bO, nj, hA, nk, nl, hB, nm, nn, aW, aX, no, hC, np, nq, nr, an int32
	var ns, hD, aY, nt, aZ, nu, nv, nw, ac, nx, hE, bP, a0, ny, hF, nz int32
	var nA, nB, nC, nD, hG, nE, nF, bQ, hH, nG, nH, nI, nJ, nK, nL, nM int32
	var hI, nN, nO, dB, nP, hJ, hK, nQ, nR, hL, nS, nT, nU, nV, nW, nX int32
	var nY, hM, nZ, n0, n1, hN, n2, ad, n3, hO, hP, n4, n5, hQ, hR, bR int32
	var at, ao, dC, n6, a1, hS, n7, hT, hU, dD, dE, n8, a2, n9, oa, ob int32
	var oc, od, a3, oe, of, og, oh, oi, bS, a4, hV, hW, hX, oj, ok, ol int32
	var om, on, oo, op, dF, oq, or, hY, os, ot, ah, dG, ou, ov, ow, bT int32
	var dH, ox, hZ, h0, oy, oz, dI, oA, oB, oC, dJ, dK, dL, oD, dM, oE int32
	var oF, oG, h1, h2, h3, h4, oH, oI, oJ, oK, oL, oM, a5, oN, oO, oP int32
	var oQ, bU, bV, oR, h5, h6, bW, h7, dN, a6, bX, bY, bZ, dO, oS, oT int32
	var oU, dP, oV, ai, b0, a7, a8, b1, au, oW, h8, oX, oY, oZ, o0, o1 int32
	var h9, o2, o3, b2, ia, o4, o5, o6, o7, o8, o9, pa, ib, pb, pc, dQ int32
	var pd, ic, id, pe, pf, ie, pg, ph, pi, pj, pk, pl, pm, ig, pn, po int32
	var pp, ih, pq, b3, pr, b4, ps, ii, a9, ij, av, ik, aw, pt, il, pu int32
	var pv, im, in, ax, aa, b5, pw, io, px, ip, py, b6, pz, ba, iq, pA int32
	var ir, is, dR, dS, pB, bb, pC, pD, pE, pF, pG, bc, pH, pI, pJ, pK int32
	var pL, b7, bd, it, iu, iv, pM, pN, pO, pP, pQ, pR, pS, dT, pT, pU int32
	var iw, pV, pW, aj, dU, pX, pY, pZ, b8, dV, p0, ix, iy, p1, p2, dW int32
	var p3, p4, p5, dX, dY, dZ, p6, d0, p7, p8, p9, iz, iA, iB, iC, qa int32
	var qb, qc, qd, qe, qf, be, qg, qh, qi, qj, b9, ca, qk, d1, d2, iD int32
	var iE, ay, bf, ql, cb, qm, iF, qn, qo, qp, qq, qr, iG, qs, qt, cc int32
	var iH, qu, qv, qw, qx, qy, qz, qA, iI, qB, qC, d3, qD, iJ, iK, qE int32
	var qF, iL, qG, qH, qI, qJ, qK, qL, qM, iM, qN, qO, qP, iN, qQ, bg int32
	var qR, iO, iP, d4, d5, d6, d7, d8, qS, d9, qT, qU, qV, qW, qX, ea int32
	var qY, qZ, q0, bh, cd, iQ, q1, q2, q3, q4, q5, q6, q7, ce, q8, q9 int32
	var eb, cf, ra, iR, rb, rc, cg, rd, re, ch, rf, rg, iS, rh, ec, ri int32
	var iT, rj, rk, ed, ee, ef, eg, rl, rm, rn, ro, rp, rq, eh, rr, rs int32
	var rt, ru, rv, bi, ci, cj, az, ei, bj, rw, iU, ej, iV, rx, iW, ry int32
	var iX, ek, rz, iY, ck, el, cl, rA, em, rB, iZ, cm, en, eo, rC, rD int32
	var ep, eq, er, rE, i0, i1, rF, rG, rH, rI, rJ, es, rK, rL, rM, cn int32
	var et, i2, rN, rO, rP, rQ, rR, rS, rT, i3, rU, rV, eu, rW, i4, i5 int32
	var rX, rY, i6, rZ, r0, r1, r2, r3, r4, r5, ev, r6, r7, r8, i7, r9 int32
	var i8, bk, bl, co, cp, cq, cr, sa, sb, sc, i9, sd, ja, ew, cs, bm int32
	var X, Y, U, se, sf, sg, ex, sh, aA, si, jb, jc, sj, sk, jd, ey int32
	var ez, aB, sl, sm, sn, ab, so, sp, eA, je, sq, sr, eB, ss, jf, st int32
	var jg, jh, ct, cu, bn, su, aC, sv, ji, jj, sw, sx, jk, eC, eD, aD int32
	var sy, sz, sA, ae, sB, sC, eE, jl, sD, sE, eF, sF, jm, jn, jo, cv int32
	var cw, bo, sG, aE, sH, jp, jq, sI, sJ, jr, eG, eH, aF, sK, sL, sM int32
	var af, sN, sO, eI, js, sP, sQ, eJ, sR, jt, ju, jv, eK, cx, cy, sS int32
	var jw, jx, jy, jz, jA, jB, jC, jD, sT, jE, jF, jG, jH, cz, cA, cB int32
	var cC, cD, cE, cF, sU, sV, sW, jI, sX, jJ, sY, sZ, s0, s1, jK, jL int32
	var cG, O, eL, J, H, eM, eN, P, s2, jM, cH, bp, s3, eO, jN, s4 int32
	var s5, eP, s6, bq, s7, jO, s8, eQ, s9, ta, tb, tc, td, jP, te, tf int32
	var eR, jQ, tg, cI, th, ti, tj, tk, tl, tm, tn, to, jR, tp, tq, eS int32
	var tr, jS, ts, tt, eT, tu, tv, tw, tx, ty, tz, jT, tA, tB, tC, jU int32
	var tD, eU, tE, jV, tF, tG, jW, eV, K, tH, br, cJ, bs, aG, Q, R int32
	var S, tI, tJ, tK, tL, tM, tN, bt, tO, tP, tQ, tR, tS, cK, eW, eX int32
	var eY, eZ, tT, tU, tV, tW, tX, tY, tZ, t0, jX, t1, t2, jY, t3, t4 int32
	var jZ, t5, t6, t7, t8, t9, ua, ub, bu, uc, ud, ue, uf, ug, uh, ui int32
	var uj, uk, ul, cL, um, un, uo, up, j0, ak, e0, e1, uq, ur, us, ut int32
	var uu, uv, uw, ap, ux, uy, cM, uz, j1, e2, e3, uA, j2, uB, uC, aH int32
	var uD, j3, j4, aI, j5, uE, uF, cN, uG, uH, uI, uJ, uK, uL, j6, uM int32
	var uN, cO, e4, uO, uP, uQ, uR, uS, uT, uU, uV, j7, j8, e5, uW, uX int32
	var j9, uY, uZ, u0, u1, u2, u3, u4, ka, u5, u6, u7, kb, kc, u8, e6 int32
	var u9, e7, va, vb, aJ, vc, vd, ve, vf, vg, vh, kd, vi, vj, cP, e8 int32
	var vk, vl, vm, vn, vo, vp, vq, vr, ke, kf, e9, vs, vt, kg, vu, vv int32
	var vw, vx, vy, vz, vA, kh, vB, vC, vD, ki, vE, al, vF, vG, vH, vI int32
	var vJ, vK, vL, vM, fa, vN, vO, fb, vP, fc, vQ, vR, vS, vT, vU, fd int32
	var vV, vW, vX, fe, ff, fg, vY, vZ, v0, v1, v2, v3, v4, fh, v5, kj int32
	var kk, v6, v7, aK, v8, v9, wa, kl, wb, km, wc, kn, ko, wd, we, wf int32
	var wg, wh, wi, fi, wj, wk, wl, wm, aL, aM, aN, aO, wn, wo, wp, wq int32
	var wr, ws, cQ, wt, wu, wv, ww, wx, wy, ag, kp, wz, cR, wA, wB, wC int32
	var wD, wE, fj, wF, wG, wH, cS, fk, kq, wI, wJ, wK, wL, wM, wN, wO int32
	var kr, wP, wQ, fl, wR, ks, kt, wS, wT, ku, wU, wV, wW, wX, wY, wZ int32
	var w0, fm, w1, w2, w3, kv, w4, aP, w5, w6, w7, w8, w9, xa, kw, xb int32
	var xc, bv, bw, xd, xe, xf, xg, xh, xi, xj, fn, xk, kx, xl, ky, kz int32
	var xm, xn, fo, xo, cT, xp, xq, fp, xr, xs, kA, xt, kB, xu, kC, kD int32
	var kE, xv, xw, xx, xy, xz, xA, kF, xB, xC, xD, fq, xE, cU, xF, xG int32
	var xH, fr, xI, Z, fs, xJ, kG, xK, xL, xM, xN, xO, kH, xP, xQ, cV int32
	var kI, xR, xS, xT, xU, xV, xW, xX, kJ, xY, xZ, kK, bx, x0, x1, ft int32
	var kL, x2, fu, kM, fv, x3, kN, x4, x5, fw, x6, x7, x8, x9, ya, yb int32
	var yc, kO, yd, ye, yf, kP, yg, aQ, yh, kQ, yi, yj, yk, yl, ym, fx int32
	var yn, yo, yp, cW, fy, kR, yq, yr, ys, yt, yu, yv, yw, kS, yx, yy int32
	var fz, yz, kT, kU, yA, yB, kV, yC, yD, yE, yF, yG, yH, yI, fA, yJ int32
	var yK, yL, kW, yM, fB, yN, cX, yO, yP, yQ, cY, yR, cZ, yS, yT, yU int32
	var yV, yW, aq, yX, yY, yZ, y0, y1, y2, y3, aR, fC, c0, fD, kX, fE int32
	var c1, y4, y5, y6, y7, y8, y9, za, c2, zb, zc, fF, by, zd, kY, fG int32
	var ze, zf, bz, zg, zh, kZ, zi, bA, zj, zk, c3, fH, zl, zm, zn, k0 int32
	var zo, fI, fJ, fK, fL, zp, zq, zr, zs, zt, zu, ar, zv, zw, zx, k1 int32
	var zy, am, zz, zA, zB, zC, zD, zE, zF, zG, c4, zH, zI, zJ, zK, zL int32
	var zM, zN, fM, zO, k2, zP, zQ, fN, zR, zS, zT, c5, zU, k3, zV, zW int32
	var zX, zY, zZ, k4, z0, z1, c6, k5, z2, z3, z4, z5, z6, z7, z8, k6 int32
	var z9, Aa, k7, bB, Ab, Ac, fO, k8, Ad, fP, k9, fQ, Ae, la, Af, Ag int32
	var fR, Ah, Ai, Aj, Ak, Al, Am, An, lb, Ao, Ap, Aq, lc, ld, Ar, le int32
	var As, lf, lg, At, Au, Av, Aw, Ax, lh, Ay, Az, AA, AB, AC, li, AD int32
	var c7, AE, AF, lj, AG, AH, lk, AI, ll, fS, AJ, AK, AL, AM, AN, AO int32
	var AP, AQ, c8, AR, AS, AT, AU, AV, AW, AX, AY, lm, AZ, A0, ln, A1 int32
	var A2, A3, lo, A4, A5, A6, A7, A8, lp, A9, Ba, Bb, Bc, Bd, lq, Be int32
	var c9, Bf, lr, fT, Bg, ls, Bh, Bi, Bj, Bk, Bl, fU, Bm, Bn, Bo, fV int32
	var fW, lt, Bp, Bq, Br, Bs, Bt, Bu, Bv, lu, Bw, Bx, fX, By, lv, Bz int32
	var BA, BB, BC, BD, BE, BF, fY, BG, BH, BI, BJ, BK, lw, lx, da, db int32
	var bC, BL, ly, lz, fZ, f0, f1, dc, f2, bD, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, BM, BN, dd, de, BO, BP, BQ, lA, lB, gd, ge, gf int32
	var df, gg, bE, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, BR, BS, dg int32
	var dh, BT, BU, BV, lC, lD, gs, gt, gu, di, gv, bF, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, BW, BX, dj, dk, BY, BZ, B0, lE, lF, gG int32
	var gH, gI, dl, gJ, bG, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, B1 int32
	var B2, dm, dn, B3, B4, B5, lG, lH, gU, gV, gW, do, gX, bH, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, B6, B7, dp, dq, B8, B9, Ca, lI int32
	var lJ, lK, lL, lM, g8, lN, dr, lO, lP, lQ, lR, lS, lT, lU, lV, lW int32
	var lX, Cb, Cc, g9, ha, Cd, Ce, Cf, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, Cg, Ch, Ci, Cj, Ck, Cl int32
	var N, Cm, Cn, Co int32
	_, _, _, _ = oE, p7, sV, vI
	I = 0
	lY = m.G1
	if lY == 2 {
		goto ab
	}
	j = l0
	hb = I
	aS = I
	T = I
	V = I
	W = I
	hc = I
	aT = I
	hd = I
	he = I
	hf = I
	hg = I
	hh = I
	bI = I
	bJ = I
	hi = I
	bK = I
ac:
	ml = m.G1
	if ml == 2 {
		goto ad
	}
	i = I
ae:
	ms = m.G1
	if ms == 0 {
		goto af
	}
	ds = hb
	d = hc
	D = hd
	c = he
	bL = hf
	e = hg
	f = hh
	g = hi
ag:
	mA = m.G1
	if bL != 0 {
		goto ah
	}
	hl = 1
ai:
	if hl != 0 {
		goto aj
	}
	dv = ds
	h = bL
ak:
	mF = m.G1
	if mF == 0 {
		goto al
	}
	bM = dv
	E = bI
	F = bJ
	G = bK
am:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(i == 1) != 0 {
		goto an
	}
	dA = bM
ao:
	ni = m.G1
	if ni == 0 {
		goto ap
	}
	aV = dA
	bO = aS
aq:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(i == 2) != 0 {
		goto ar
	}
	hB = bO
as:
	nm = m.G1
	if nm == 0 {
		goto at
	}
	aW = hB
	aX = aT
au:
	no = m.G1
	if aW != 0 {
		goto av
	}
	hC = 1
aw:
	if hC == 0 {
		ai = aV
		b0 = aW
		a7 = T
		a8 = V
		b1 = W
		au = aX
		goto k
	}
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(i == 3) != 0 {
		goto ax
	}
	an = aW
ay:
	ns = m.G1
	if ns == 0 {
		goto az
	}
	aY = aV
aA:
	nt = m.G1
	if nt == 0 {
		goto aB
	}
	aZ = aX
aC:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(i == 4) != 0 {
		goto aD
	}
	ac = an
aE:
	nx = m.G1
	if nx == 0 {
		goto aF
	}
	bP = aY
	a0 = aZ
aG:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(i == 5) != 0 {
		goto aH
	}
	ad = V
aI:
	n3 = m.G1
	if n3 == 0 {
		goto aJ
	}
	bR = bP
	at = ac
	ao = T
	dC = W
aK:
	n6 = m.G1
	if n6 == 0 {
		goto aL
	}
	dD = bR
	dE = a0
aM:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(i == 6) != 0 {
		goto aN
	}
aO:
	bU = dD
	bV = dE
d:
	oR = m.G1
	if oR == 0 {
		goto aP
	}
	dN = bU
	a6 = at
	bX = ao
	bY = ad
	bZ = dC
	dO = bV
aQ:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(i == 7) != 0 {
		goto aR
	}
	dP = dN
aS:
	oV = m.G1
	if oV == 0 {
		goto aT
	}
	ai = dP
	b0 = a6
	a7 = bX
	a8 = bY
	b1 = bZ
	au = dO
k:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(i == 8) != 0 {
		goto aU
	}
	b3 = b0
aV:
	pr = m.G1
	if pr != 0 {
		goto aW
	}
	b4 = base.B2i32(b3 == 2)
aX:
	ps = m.G1
	if ps == 0 {
		goto aY
	}
	ii = au
aZ:
	a9 = b3
	ij = a7
	av = a8
	ik = b4
	aw = ii
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pt = m.G1
	if pt == 0 {
		goto a1
	}
	ax = a9
	aa = ij
	b5 = ik
a2:
	pw = m.G1
	if pw == 0 {
		goto a3
	}
	b6 = b5
a4:
	pz = m.G1
	if pz == 0 {
		goto a5
	}
	dR = av
	dS = b6
a6:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(i == 9) != 0 {
		goto a7
	}
a8:
	b9 = dR
	ca = dS
e:
	qk = m.G1
	if qk == 0 {
		goto a9
	}
	iD = b9
	iE = ca
ba:
	ay = iD
	bf = iE
f:
	ql = m.G1
	if ql != 0 {
		goto bb
	}
	cb = aw + 1
bc:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(i == 10) != 0 {
		goto bd
	}
	bg = ax
be:
	qR = m.G1
	if qR == 0 {
		goto bf
	}
	iP = bf
bg:
	d4 = bg
	d5 = aa
	d6 = ay
	d7 = iP
	d8 = cb
bh:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(i == 11) != 0 {
		goto bi
	}
bj:
	rv = m.G1
	if rv == 0 {
		goto bk
	}
	bi = ai
	ci = d4
	cj = d5
	az = d6
	ei = d7
	bj = d8
l:
	rw = m.G1
	if rw == 0 {
		goto bl
	}
	ck = ci
	el = cj
	cl = ei
bm:
	rA = m.G1
	if rA == 0 {
		goto bn
	}
	cm = ck
	en = el
	eo = cl
bo:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(i == 12) != 0 {
		goto bp
	}
bq:
	ep = cm
	eq = en
	er = eo
br:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(i == 13) != 0 {
		goto bs
	}
	i8 = ep
bt:
	bk = bi
	bl = i8
	co = eq
	cp = az
	cq = er
	cr = bj
m:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(i == 14) != 0 {
		goto bu
	}
	i9 = bl
bv:
	sd = m.G1
	if sd != 0 {
		goto bw
	}
	ja = base.B2i32(bk == 2)
bx:
	ew = bk
	cs = co
	bm = cp
	X = cq
	Y = cr
	U = ja
by:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(i == 15) != 0 {
		goto bz
	}
	ex = ew
bA:
	sh = m.G1
	if sh == 0 {
		goto bB
	}
	ey = ex
	ez = cs
	aB = bm
bC:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(i == 16) != 0 {
		goto bD
	}
	ab = ez
bE:
	so = m.G1
	if so == 0 {
		goto bF
	}
	jh = ey
bG:
	ct = jh
	cu = ab
	bn = aB
n:
	su = m.G1
	if su == 0 {
		goto bH
	}
	eC = ct
	eD = cu
	aD = bn
bI:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(i == 17) != 0 {
		goto bJ
	}
	ae = eD
bK:
	sB = m.G1
	if sB == 0 {
		goto bL
	}
	jo = eC
bM:
	cv = jo
	cw = ae
	bo = aD
o:
	sG = m.G1
	if sG == 0 {
		goto bN
	}
	eG = cv
	eH = cw
	aF = bo
bO:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(i == 18) != 0 {
		goto bP
	}
	af = eH
bQ:
	sN = m.G1
	if sN == 0 {
		goto bR
	}
	jv = eG
bS:
	eK = jv
	cx = af
	cy = aF
p:
	sS = m.G1
	if sS == 0 {
		goto bT
	}
	jx = eK
bU:
	jy = jx
	jz = U
	jA = cx
	jB = cy
	jC = X
	jD = Y
bV:
	sT = m.G1
	if sT == 0 {
		goto bW
	}
	jG = jy
	jH = D
bX:
	cz = jG
	cA = jz
	cB = jA
	cC = jB
	cD = jC
	cE = jD
	cF = jH
q:
	sU = m.G1
	if sU == 0 {
		goto bY
	}
bZ:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(i == 19) != 0 {
		goto b0
	}
b1:
	jK = cz
	jL = cA
	cG = cB
	O = cC
	eL = cD
	J = cE
	H = cF
	eM = E
	eN = F
	P = G
b2:
	s2 = m.G1
	if s2 == 0 {
		goto b3
	}
	cH = jK
	bp = jL
b4:
	s3 = m.G1
	if s3 == 0 {
		goto b5
	}
	bq = cH
b6:
	s7 = m.G1
	if bq != 0 {
		goto b7
	}
	jO = 1
b8:
	if jO != 0 {
		goto b9
	}
	jV = cG
ca:
	tF = m.G1
	if tF == 0 {
		goto cb
	}
	jW = jV
cc:
	eV = bq
	K = jW
r:
	tH = m.G1
	if tH == 0 {
		goto cd
	}
	bs = eV
	aG = bp
	Q = eL
	R = eM
	S = eN
ce:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(i == 21) != 0 {
		goto cf
	}
cg:
	ug = m.G1
	if base.B2i32(ug == 0)|base.B2i32(i == 22) != 0 {
		goto ch
	}
ci:
	wx = m.G1
	wy = m.G1
	if wy != 0 {
		goto cj
	}
	ag = base.B2i32(H != 2)
ck:
	if ag != 0 {
		goto cl
	}
	kp = 1
cm:
	if kp != 0 {
		goto cn
	}
	Z = j
	fs = aG
co:
	xJ = m.G1
	if base.B2i32(xJ == 0)|base.B2i32(i == 26) != 0 {
		goto cp
	}
	aQ = fs
cq:
	yh = m.G1
	if base.B2i32(yh == 0)|base.B2i32(i == 27) != 0 {
		goto cr
	}
	fB = ag
cs:
	yN = m.G1
	if yN == 0 {
		goto ct
	}
	cX = fB
cu:
	yO = m.G1
	if base.B2i32(yO == 0)|base.B2i32(i == 28) != 0 {
		goto cv
	}
	cY = cX
cw:
	yR = m.G1
	if base.B2i32(yR == 0)|base.B2i32(i == 29) != 0 {
		goto cx
	}
	am = aQ
cy:
	zz = m.G1
	if base.B2i32(zz == 0)|base.B2i32(i == 30) != 0 {
		goto cz
	}
	c7 = cY
cA:
	AE = m.G1
	if AE == 0 {
		goto cB
	}
cC:
	AF = m.G1
	if base.B2i32(AF == 0)|base.B2i32(i == 31) != 0 {
		goto cD
	}
	lk = c7
cE:
	AI = m.G1
	if AI == 0 {
		goto cF
	}
	fS = lk
cG:
	AJ = m.G1
	if base.B2i32(AJ == 0)|base.B2i32(i == 32) != 0 {
		goto cH
	}
	c9 = fS
cI:
	Bf = m.G1
	if Bf == 0 {
		goto cJ
	}
	fT = c9
cK:
	Bg = m.G1
	if base.B2i32(Bg == 0)|base.B2i32(i == 33) != 0 {
		goto cL
	}
cM:
	BK = m.G1
	if BK == 0 {
		goto cN
	}
	lx = Z
cO:
	da = lx
	db = fT
	bC = am
g:
	BL = m.G1
	if BL == 0 {
		goto cP
	}
	ly = da
	lz = db
	fZ = bC
	f0 = K
	f1 = i
	dc = O
	f2 = Q
	bD = d
	f3 = J
	f4 = H
	f5 = c
	f6 = h
	f7 = e
	f8 = f
	f9 = R
	ga = S
	gb = g
	gc = P
cQ:
	BM = m.G1
	if BM == 0 {
		goto cR
	}
	dd = ly
	de = lz
cS:
	BO = m.G1
	if base.B2i32(BO == 0)|base.B2i32(f1 == 34) != 0 {
		goto cT
	}
cU:
	BQ = m.G1
	if BQ == 0 {
		goto cV
	}
	lA = dd
	lB = de
	gd = fZ
	ge = f0
	gf = f1
	df = dc
	gg = f2
	bE = bD
	gh = f3
	gi = f4
	gj = f5
	gk = f6
	gl = f7
	gm = f8
	gn = f9
	gp = ga
	gq = gb
	gr = gc
cW:
	BR = m.G1
	if BR == 0 {
		goto cX
	}
	dg = lA
	dh = lB
cY:
	BT = m.G1
	if base.B2i32(BT == 0)|base.B2i32(gf == 35) != 0 {
		goto cZ
	}
c0:
	BV = m.G1
	if BV == 0 {
		goto c1
	}
	lC = dg
	lD = dh
	gs = gd
	gt = ge
	gu = gf
	di = df
	gv = gg
	bF = bE
	gw = gh
	gx = gi
	gy = gj
	gz = gk
	gA = gl
	gB = gm
	gC = gn
	gD = gp
	gE = gq
	gF = gr
c2:
	BW = m.G1
	if BW == 0 {
		goto c3
	}
	dj = lC
	dk = lD
c4:
	BY = m.G1
	if base.B2i32(BY == 0)|base.B2i32(gu == 36) != 0 {
		goto c5
	}
c6:
	B0 = m.G1
	if B0 == 0 {
		goto c7
	}
	lE = dj
	lF = dk
	gG = gs
	gH = gt
	gI = gu
	dl = di
	gJ = gv
	bG = bF
	gK = gw
	gL = gx
	gM = gy
	gN = gz
	gO = gA
	gP = gB
	gQ = gC
	gR = gD
	gS = gE
	gT = gF
c8:
	B1 = m.G1
	if B1 == 0 {
		goto c9
	}
	dm = lE
	dn = lF
da:
	B3 = m.G1
	if base.B2i32(B3 == 0)|base.B2i32(gI == 37) != 0 {
		goto db
	}
dc:
	B5 = m.G1
	if B5 == 0 {
		goto dd
	}
	lG = dm
	lH = dn
	gU = gG
	gV = gH
	gW = gI
	do = dl
	gX = gJ
	bH = bG
	gY = gK
	gZ = gL
	g0 = gM
	g1 = gN
	g2 = gO
	g3 = gP
	g4 = gQ
	g5 = gR
	g6 = gS
	g7 = gT
de:
	B6 = m.G1
	if B6 == 0 {
		goto df
	}
	dp = lG
	dq = lH
dg:
	B8 = m.G1
	if base.B2i32(B8 == 0)|base.B2i32(gW == 38) != 0 {
		goto dh
	}
di:
	Ca = m.G1
	if Ca == 0 {
		goto dj
	}
	lI = dp
	lJ = dq
	lK = gU
	lL = gV
	lM = gW
	g8 = do
	lN = gX
	dr = bH
	lO = gY
	lP = gZ
	lQ = g0
	lR = g1
	lS = g2
	lT = g3
	lU = g4
	lV = g5
	lW = g6
	lX = g7
dk:
	Cb = m.G1
	if Cb == 0 {
		goto dl
	}
	g9 = lI
	ha = lJ
dm:
	Cd = m.G1
	if base.B2i32(Cd == 0)|base.B2i32(lM == 39) != 0 {
		goto dn
	}
do:
	Cf = m.G1
	if Cf == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	lZ = m.G2
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l2 - 68
	l3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(L)))
	l5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	l8 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	l9 = *(*int32)(unsafe.Add(a, uint32(L)+24))
	ma = *(*int32)(unsafe.Add(a, uint32(L)+28))
	mb = *(*int32)(unsafe.Add(a, uint32(L)+32))
	mc = *(*int32)(unsafe.Add(a, uint32(L)+36))
	md = *(*int32)(unsafe.Add(a, uint32(L)+40))
	me = *(*int32)(unsafe.Add(a, uint32(L)+44))
	mf = *(*int32)(unsafe.Add(a, uint32(L)+48))
	mg = *(*int32)(unsafe.Add(a, uint32(L)+52))
	mh = *(*int32)(unsafe.Add(a, uint32(L)+56))
	mi = *(*int32)(unsafe.Add(a, uint32(L)+60))
	mj = *(*int32)(unsafe.Add(a, uint32(L)+64))
	mk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	j = l4
	hb = l5
	aS = mk
	T = l6
	V = l7
	W = l8
	hc = l9
	aT = ma
	hd = mb
	he = mc
	hf = md
	hg = me
	hh = mf
	bI = mh
	bJ = mi
	hi = mg
	bK = mj
	goto ac
a:
	Cg = m.G2
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	*(*int32)(unsafe.Add(a, uint32(Ch))) = C
	Ci = m.G2
	Cj = m.G2
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	*(*int32)(unsafe.Add(a, uint32(Ci))) = Ck + 4
	Cl = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = B
	Cm = m.G2
	Cn = m.G2
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = Co + 68
	m.StepsLeft = b
	return 0
ad:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 4
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	i = mr
	goto ae
af:
	mt = m.G0
	hj = mt - 144
	m.G0 = hj
	mu = *(*int32)(unsafe.Add(a, uint32(j+16)))
	mv = *(*int32)(unsafe.Add(a, uint32(j+12)))
	hk = j + 4
	mw = *(*int32)(unsafe.Add(a, uint32(hk)))
	mx = *(*int32)(unsafe.Add(a, uint32(j+8)))
	my = *(*int32)(unsafe.Add(a, _consts[46]))
	mz = *(*int32)(unsafe.Add(a, uint32(j)))
	ds = hk
	d = hj
	D = mu
	c = mv
	bL = my
	e = mz
	f = mw
	g = mx
	goto ag
ah:
	hl = mA
	goto ai
aj:
	dt = ds
	du = bL
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = m.G1
	hm = 0
	if base.B2i32(mB == hm)|base.B2i32(i == hm) != 0 {
		goto dr
	}
	as = du
ds:
	mE = m.G1
	if mE == 0 {
		goto dt
	}
	ho = dt
du:
	dv = ho
	h = as
	goto ak
dr:
	m.StepsLeft = b - 1
	mC = Fn4342(m, 16831873, 12)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		k = j
		l = dt
		n = aS
		o = T
		p = V
		q = W
		r = d
		s = aT
		t = D
		u = c
		v = du
		w = e
		x = f
		y = bI
		z = bJ
		A = g
		B = bK
		C = 0
		goto a
	}
	as = mC
	goto ds
dt:
	*(*int32)(unsafe.Add(a, _consts[46])) = as
	hn = base.B2i32(as == 0)
	if as == 0 {
		dt = hn
		du = as
		goto dq
	}
	ho = hn
	goto du
al:
	if g != 0 {
		mG = *(*int32)(unsafe.Add(a, uint32(c+28)))
		mH = *(*int32)(unsafe.Add(a, uint32(c+20)))
		mI = *(*int32)(unsafe.Add(a, uint32(c+12)))
		mJ = *(*int32)(unsafe.Add(a, _consts[19]))
		bM = mJ
		E = mH
		F = mI
		G = mG
		goto am
	}
	jK = dv
	jL = aS
	cG = T
	O = V
	eL = W
	J = 1
	H = D
	eM = bI
	eN = bJ
	P = bK
	goto b2
an:
	hp = 0
	mL = m.G1
	if mL == 2 {
		goto dv
	}
	bN = bM
	hr = hp
dw:
	mS = m.G1
	if mS == 2 {
		goto dx
	}
	hs = hp
dy:
	mZ = m.G1
	if mZ == 0 {
		goto dz
	}
	aU = hr
dA:
	m1 = m.G1
	if m1 == 0 {
		goto dB
	}
	dy = bN
dC:
	m4 = m.G1
	hw = 0
	if base.B2i32(m4 == hw)|base.B2i32(hs == hw) != 0 {
		goto dD
	}
dE:
	m6 = m.G1
	if m6 == 0 {
		goto dF
	}
	dz = dy
s:
	m7 = m.G1
	if m7 == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hz = 1
	nh = m.G1
	if nh == hz {
		k = j
		l = bM
		n = aS
		o = T
		p = V
		q = W
		r = d
		s = aT
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = hz
		goto a
	}
	dA = hy
	goto ao
dv:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 8
	mP = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(hq)))
	mR = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	bN = mQ
	hr = mR
	goto dw
dH:
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = 0
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 4
	nd = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = dy
	*(*int32)(unsafe.Add(a, uint32(hx)+4)) = aU
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 8
	hy = 0
	goto t
dx:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 4
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	hs = mY
	goto dy
dz:
	m0 = m.G0
	ht = m0 - 16
	m.G0 = ht
	aU = ht
	goto dA
dB:
	if bN == 0 {
		goto dI
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bN+68)))
	dw = m2 & 16777215
	hu = base.B2i32(255 < uint32(dw))
	if hu == 0 {
		goto dJ
	}
	hv = hu
dK:
	*(*int32)(unsafe.Add(a, uint32(aU))) = dw
	dy = hv
	goto dC
dI:
	dz = 2
	goto s
dJ:
	m3 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	dx = Fn193(m, m3, dw)
	a = m.M
	b = m.StepsLeft
	if dx != 2 {
		dz = dx
		goto s
	}
	hv = dx
	goto dK
dD:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, aU)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		goto dH
	}
	goto dE
dF:
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	m.G0 = aU + 16
	hy = dz
	goto t
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = dA
	aV = 1
	bO = d + 128
	goto aq
ar:
	hA = 1
	m.StepsLeft = b - 1
	nk = Fn5050(m, D, h, hA, bO)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == hA {
		k = j
		l = aV
		n = bO
		o = T
		p = V
		q = W
		r = d
		s = aT
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 2
		goto a
	}
	hB = nk
	goto as
at:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(c+68))))
	aW = nn & 4
	aX = 0
	goto au
av:
	hC = no
	goto aw
ax:
	m.StepsLeft = b - 1
	nq = Fn1916(m, D)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		k = j
		l = aV
		n = aW
		o = T
		p = V
		q = W
		r = d
		s = aX
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 3
		goto a
	}
	an = nq
	goto ay
az:
	hD = base.B2i32(an != 2)
	if hD != 0 {
		aY = base.B2i32(an != 71)
		goto aA
	}
	jy = hD
	jz = an
	jA = T
	jB = V
	jC = W
	jD = 1
	goto bV
aB:
	if aY != 0 {
		dN = aY
		a6 = an
		bX = T
		bY = V
		bZ = W
		dO = aX
		goto aQ
	}
	aZ = 1
	goto aC
aD:
	m.StepsLeft = b - 1
	nv = Fn1916(m, D)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		k = j
		l = aY
		n = an
		o = T
		p = V
		q = W
		r = d
		s = aZ
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 4
		goto a
	}
	ac = nv
	goto aE
aF:
	hE = base.B2i32(ac != 2)
	if hE == 0 {
		ew = hE
		cs = T
		bm = V
		X = W
		Y = aZ
		U = 1
		goto by
	}
	if ac == 67 {
		bP = ac
		a0 = 1
		goto aG
	}
	bk = ac
	bl = ac
	co = T
	cp = V
	cq = W
	cr = aZ
	goto m
aH:
	hF = 0
	nz = m.G1
	if nz == 2 {
		goto dL
	}
	bQ = D
	hH = hF
dM:
	nG = m.G1
	if nG == 2 {
		goto dN
	}
	hI = hF
dO:
	nN = m.G1
	if nN == 0 {
		goto dP
	}
	dB = hH
dQ:
	nP = m.G1
	hJ = 0
	if base.B2i32(nP == hJ)|base.B2i32(hI == hJ) != 0 {
		goto dR
	}
	hL = bQ
dS:
	nS = m.G1
	if nS == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	n2 = m.G1
	if n2 == 1 {
		k = j
		l = bP
		n = ac
		o = T
		p = V
		q = W
		r = d
		s = a0
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 5
		goto a
	}
	ad = hN
	goto aI
dL:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 8
	nD = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = *(*int32)(unsafe.Add(a, uint32(hG)))
	nF = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	bQ = nE
	hH = nF
	goto dM
dU:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = hK
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = bQ
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = dB
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 8
	hN = 0
	goto u
dN:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	hI = nM
	goto dO
dP:
	nO = *(*int32)(unsafe.Add(a, _consts[47]))
	dB = nO
	goto dQ
dR:
	hK = 0
	m.StepsLeft = b - 1
	nQ = Fn1910(m, dB, -1, hK, bQ)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		goto dU
	}
	hL = nQ
	goto dS
dT:
	hN = hL
	goto u
aJ:
	hO = base.B2i32(ad == 2)
	if ad == 2 {
		bk = bP
		bl = ac
		co = T
		cp = ad
		cq = hO
		cr = a0
		goto m
	}
	hP = ad + 12
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if n4&32 != 0 {
		goto dV
	}
	hQ = hP
dW:
	hR = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	bR = base.B2i32(hR < 2)
	at = hR
	ao = hQ
	dC = hO
	goto aK
dV:
	n5 = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = n5
	goto dW
aL:
	if bR != 0 {
		bU = bR
		bV = a0
		goto d
	}
	a1 = at + ao
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(a1-1))))
	n7 = base.B2i32(hS != 10)
	if hS != 10 {
		bU = n7
		bV = a1
		goto d
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(a1-2))))
	hU = base.B2i32(hT != 13)
	if hT != 13 {
		bU = hU
		bV = a1
		goto d
	}
	dD = hU
	dE = a1
	goto aM
aN:
	a2 = 0
	n9 = m.G1
	if n9 == 2 {
		goto dX
	}
	bS = 16796821
	a4 = a2
	hV = a2
	hW = a2
	hX = a2
dY:
	oj = m.G1
	if oj == 2 {
		goto dZ
	}
	dF = a2
d0:
	oq = m.G1
	if oq == 0 {
		goto d1
	}
	ah = hV
	dG = hW
d2:
	ou = m.G1
	if ou == 0 {
		goto d3
	}
	bT = dG
	dH = hX
d4:
	ox = m.G1
	hZ = 0
	if base.B2i32(ox == hZ)|base.B2i32(dF == hZ) != 0 {
		goto d5
	}
	dI = a4
d6:
	oA = m.G1
	if oA == 0 {
		goto d7
	}
	dJ = bS
	dK = dI
	dL = bT
d8:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(dF == 1) != 0 {
		goto d9
	}
v:
	oG = m.G1
	if oG == 0 {
		goto ea
	}
w:
	oQ = m.G1
	if oQ == 1 {
		k = j
		l = dD
		n = at
		o = ao
		p = ad
		q = dC
		r = d
		s = dE
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 6
		goto a
	}
	goto aO
dX:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 20
	od = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(a3)))
	of = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	og = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	oh = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	oi = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bS = oe
	a4 = oi
	hV = of
	hW = og
	hX = oh
	goto dY
x:
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = h4
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 4
	oM = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = h1
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = h3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dH
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 20
	goto w
dZ:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 4
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	dF = op
	goto d0
d1:
	or = m.G0
	hY = or - 16
	m.G0 = hY
	m.StepsLeft = b - 1
	os = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ah = hY
	dG = base.B2i32(ot == 2)
	goto d2
d3:
	if dG != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = a4
	m.StepsLeft = b - 1
	ov = Fn5106(m, ah+8)
	a = m.M
	b = m.StepsLeft
	ow = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bT = ov
	dH = ow
	goto d4
d5:
	h0 = 0
	m.StepsLeft = b - 1
	oy = Fn1023(m, h0, bT, dH, bS, a4)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		h1 = bS
		h2 = a4
		h3 = bT
		h4 = h0
		goto x
	}
	dI = oy
	goto d6
d7:
	oB = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dI
	oC = *(*int32)(unsafe.Add(a, _consts[33]))
	dJ = oB
	dK = oC
	dL = ah + 12
	goto d8
d9:
	dM = 1
	m.StepsLeft = b - 1
	oE = Fn5004(m, dJ, dK, dM, dL)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == dM {
		h1 = dJ
		h2 = dK
		h3 = dL
		h4 = dM
		goto x
	}
	goto v
ea:
	m.G0 = ah + 16
	goto w
aP:
	h5 = 1
	h6 = 67
	m.StepsLeft = b - 1
	bW = Fn6050(m, ao, 17212258)
	a = m.M
	b = m.StepsLeft
	h7 = base.B2i32(bW == 0)
	if bW == 0 {
		ai = h6
		b0 = at
		a7 = ao
		a8 = bW
		b1 = h7
		au = h5
		goto k
	}
	bi = h6
	ci = at
	cj = ao
	az = bW
	ei = h7
	bj = h5
	goto l
aR:
	m.StepsLeft = b - 1
	oT = Fn1917(m, D, a6)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		k = j
		l = dN
		n = a6
		o = bX
		p = bY
		q = bZ
		r = d
		s = dO
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 7
		goto a
	}
	dP = oT
	goto aS
aT:
	cz = dP
	cA = a6
	cB = bX
	cC = bY
	cD = bZ
	cE = 1
	cF = D
	goto q
aU:
	h8 = 0
	oX = m.G1
	if oX == 2 {
		goto eb
	}
	b2 = D
	ia = h8
ec:
	o4 = m.G1
	if o4 == 2 {
		goto ed
	}
	ib = h8
ee:
	pb = m.G1
	if pb == 0 {
		goto ef
	}
	dQ = ia
eg:
	pd = m.G1
	ic = 0
	if base.B2i32(pd == ic)|base.B2i32(ib == ic) != 0 {
		goto eh
	}
	ie = b2
ei:
	pg = m.G1
	if pg == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	pq = m.G1
	if pq == 1 {
		k = j
		l = ai
		n = b0
		o = a7
		p = a8
		q = b1
		r = d
		s = au
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 8
		goto a
	}
	b3 = ih
	goto aV
eb:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 8
	o1 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(h9)))
	o3 = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	b2 = o2
	ia = o3
	goto ec
ek:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = id
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = b2
	*(*int32)(unsafe.Add(a, uint32(ig)+4)) = dQ
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 8
	ih = 0
	goto y
ed:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 4
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	ib = pa
	goto ee
ef:
	pc = *(*int32)(unsafe.Add(a, _consts[47]))
	dQ = pc
	goto eg
eh:
	id = 0
	m.StepsLeft = b - 1
	pe = Fn1910(m, dQ, -1, id, b2)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		goto ek
	}
	ie = pe
	goto ei
ej:
	ih = ie
	goto y
aW:
	b4 = b1
	goto aX
aY:
	if b4 != 0 {
		d4 = b3
		d5 = a7
		d6 = a8
		d7 = b4
		d8 = au
		goto bh
	}
	ii = au + 1
	goto aZ
a1:
	il = a9 + 12
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if pu&32 != 0 {
		goto el
	}
	im = il
em:
	in = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	ax = in
	aa = im
	b5 = base.B2i32(in < 3)
	goto a2
el:
	pv = *(*int32)(unsafe.Add(a, uint32(il)))
	im = pv
	goto em
a3:
	if b5 != 0 {
		ay = av
		bf = b5
		goto f
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	px = base.B2i32(io != 35)
	if io != 35 {
		ay = av
		bf = px
		goto f
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	py = base.B2i32(ip != 33)
	if ip != 33 {
		ay = av
		bf = py
		goto f
	}
	b6 = base.B2i32(aw != 1)
	goto a4
a5:
	if b6 != 0 {
		b9 = av
		ca = b6
		goto e
	}
	ba = ax + aa
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ba-1))))
	pA = base.B2i32(iq != 10)
	if iq != 10 {
		b9 = ba
		ca = pA
		goto e
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ba-2))))
	is = base.B2i32(ir != 13)
	if ir != 13 {
		b9 = ba
		ca = is
		goto e
	}
	dR = ba
	dS = is
	goto a6
a7:
	bb = 0
	pC = m.G1
	if pC == 2 {
		goto en
	}
	b7 = 16796821
	bd = bb
	it = bb
	iu = bb
	iv = bb
eo:
	pM = m.G1
	if pM == 2 {
		goto ep
	}
	dT = bb
eq:
	pT = m.G1
	if pT == 0 {
		goto er
	}
	aj = it
	dU = iu
es:
	pX = m.G1
	if pX == 0 {
		goto et
	}
	b8 = dU
	dV = iv
eu:
	p0 = m.G1
	ix = 0
	if base.B2i32(p0 == ix)|base.B2i32(dT == ix) != 0 {
		goto ev
	}
	dW = bd
ew:
	p3 = m.G1
	if p3 == 0 {
		goto ex
	}
	dX = b7
	dY = dW
	dZ = b8
ey:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(dT == 1) != 0 {
		goto ez
	}
z:
	p9 = m.G1
	if p9 == 0 {
		goto eA
	}
A:
	qj = m.G1
	if qj == 1 {
		k = j
		l = ai
		n = ax
		o = aa
		p = dR
		q = dS
		r = d
		s = aw
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 9
		goto a
	}
	goto a8
en:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 20
	pG = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = *(*int32)(unsafe.Add(a, uint32(bc)))
	pI = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	pJ = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	pK = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	pL = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	b7 = pH
	bd = pL
	it = pI
	iu = pJ
	iv = pK
	goto eo
B:
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = iC
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 4
	qf = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = iz
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = iA
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = iB
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = dV
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + 20
	goto A
ep:
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP - 4
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	dT = pS
	goto eq
er:
	pU = m.G0
	iw = pU - 16
	m.G0 = iw
	m.StepsLeft = b - 1
	pV = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	aj = iw
	dU = base.B2i32(pW == 2)
	goto es
et:
	if dU != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bd
	m.StepsLeft = b - 1
	pY = Fn5106(m, aj+8)
	a = m.M
	b = m.StepsLeft
	pZ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	b8 = pY
	dV = pZ
	goto eu
ev:
	iy = 0
	m.StepsLeft = b - 1
	p1 = Fn1023(m, iy, b8, dV, b7, bd)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		iz = b7
		iA = bd
		iB = b8
		iC = iy
		goto B
	}
	dW = p1
	goto ew
ex:
	p4 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = dW
	p5 = *(*int32)(unsafe.Add(a, _consts[33]))
	dX = p4
	dY = p5
	dZ = aj + 12
	goto ey
ez:
	d0 = 1
	m.StepsLeft = b - 1
	p7 = Fn5004(m, dX, dY, d0, dZ)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == d0 {
		iz = dX
		iA = dY
		iB = dZ
		iC = d0
		goto B
	}
	goto z
eA:
	m.G0 = aj + 16
	goto A
a9:
	d1 = aa + 2
	m.StepsLeft = b - 1
	d2 = Fn6050(m, d1, 17212258)
	a = m.M
	b = m.StepsLeft
	if d2 != 0 {
		bi = ai
		ci = ax
		cj = aa
		az = d2
		ei = d1
		bj = aw
		goto l
	}
	iD = d2
	iE = d1
	goto ba
bb:
	cb = aw
	goto bc
bd:
	iF = 0
	qn = m.G1
	if qn == 2 {
		goto eB
	}
	cc = D
	iH = iF
eC:
	qu = m.G1
	if qu == 2 {
		goto eD
	}
	iI = iF
eE:
	qB = m.G1
	if qB == 0 {
		goto eF
	}
	d3 = iH
eG:
	qD = m.G1
	iJ = 0
	if base.B2i32(qD == iJ)|base.B2i32(iI == iJ) != 0 {
		goto eH
	}
	iL = cc
eI:
	qG = m.G1
	if qG == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qQ = m.G1
	if qQ == 1 {
		k = j
		l = ai
		n = ax
		o = aa
		p = ay
		q = bf
		r = d
		s = cb
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 10
		goto a
	}
	bg = iN
	goto be
eB:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 8
	qr = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(iG)))
	qt = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	cc = qs
	iH = qt
	goto eC
eK:
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = iK
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 4
	qM = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = cc
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = d3
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 8
	iN = 0
	goto C
eD:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	iI = qA
	goto eE
eF:
	qC = *(*int32)(unsafe.Add(a, _consts[47]))
	d3 = qC
	goto eG
eH:
	iK = 0
	m.StepsLeft = b - 1
	qE = Fn1910(m, d3, -1, iK, cc)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		goto eK
	}
	iL = qE
	goto eI
eJ:
	iN = iL
	goto C
bf:
	iO = base.B2i32(bg != 2)
	if bg != 2 {
		a9 = bg
		ij = aa
		av = ay
		ik = iO
		aw = cb
		goto a0
	}
	iP = iO
	goto bg
bi:
	d9 = 0
	qT = m.G1
	if qT == 2 {
		goto eL
	}
	bh = 16782292
	cd = d9
	iQ = d9
eM:
	q1 = m.G1
	if q1 == 2 {
		goto eN
	}
	ce = d9
eO:
	q8 = m.G1
	if q8 == 0 {
		goto eP
	}
	cf = iQ
eQ:
	ra = m.G1
	iR = 0
	if base.B2i32(ra == iR)|base.B2i32(ce == iR) != 0 {
		goto eR
	}
	cg = cd
eS:
	rd = m.G1
	if rd == 0 {
		goto eT
	}
	ch = cf
eU:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(ce == 1) != 0 {
		goto eV
	}
	ec = bh
eW:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(ce == 2) != 0 {
		goto eX
	}
eY:
	rk = m.G1
	if rk == 0 {
		goto eZ
	}
e0:
	ru = m.G1
	if ru == 1 {
		k = j
		l = ai
		n = d4
		o = d5
		p = d6
		q = d7
		r = d
		s = d8
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 11
		goto a
	}
	goto bj
eL:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 12
	qX = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(qX)))
	qY = *(*int32)(unsafe.Add(a, uint32(ea)))
	qZ = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	q0 = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	bh = qY
	cd = q0
	iQ = qZ
	goto eM
h:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = eg
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ed
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(eh)+8)) = ef
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 12
	goto e0
eN:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 4
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	ce = q7
	goto eO
eP:
	q9 = m.G0
	eb = q9 - 16
	m.G0 = eb
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = cd
	cf = eb
	goto eQ
eR:
	m.StepsLeft = b - 1
	rb = Fn643(m)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		ed = bh
		ee = cd
		ef = cf
		eg = 0
		goto h
	}
	cg = rb
	goto eS
eT:
	re = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	ch = re
	goto eU
eV:
	m.StepsLeft = b - 1
	rg = Fn3928(m, cg, bh, ch)
	a = m.M
	b = m.StepsLeft
	iS = 1
	rh = m.G1
	if rh == iS {
		ed = bh
		ee = cg
		ef = ch
		eg = iS
		goto h
	}
	ec = rg
	goto eW
eX:
	iT = 2
	m.StepsLeft = b - 1
	Fn1105(m, iT, ec)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		ed = ec
		ee = cg
		ef = ch
		eg = iT
		goto h
	}
	goto eY
eZ:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	iU = ci + cj
	ej = iU - 1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if iV == 10 {
		goto e1
	}
	iX = ej
	ek = iV
e2:
	if ek&255 == 13 {
		goto e3
	}
e4:
	m.StepsLeft = b - 1
	iY = Fn6050(m, az, 16897259)
	a = m.M
	b = m.StepsLeft
	ck = iY
	el = ek
	cl = base.B2i32(iY == 0)
	goto bm
e1:
	rx = 0
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(rx)
	iW = iU - 2
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	iX = iW
	ek = ry
	goto e2
e3:
	rz = 0
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(rz)
	goto e4
bn:
	if cl != 0 {
		ep = ck
		eq = el
		er = cl
		goto br
	}
	em = c + 68
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(em))))
	iZ = rB & 65527
	*(*uint16)(unsafe.Add(a, uint32(em))) = uint16(iZ)
	cm = ck + 1
	en = em
	eo = iZ
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3633(m, cm, c, 0)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		k = j
		l = bi
		n = cm
		o = en
		p = az
		q = eo
		r = d
		s = bj
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 12
		goto a
	}
	goto bq
bs:
	i0 = 2
	i1 = 0
	rF = m.G1
	if rF == i0 {
		goto e5
	}
	cn = 16938021
	et = i0
	i2 = i1
e6:
	rN = m.G1
	if rN == 2 {
		goto e7
	}
	i3 = i1
e8:
	rU = m.G1
	if rU == 0 {
		goto e9
	}
	eu = i2
fa:
	rW = m.G1
	i4 = 0
	if base.B2i32(rW == i4)|base.B2i32(i3 == i4) != 0 {
		goto fb
	}
	i6 = cn
fc:
	rZ = m.G1
	if rZ == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	r9 = m.G1
	if r9 == 1 {
		k = j
		l = bi
		n = ep
		o = eq
		p = az
		q = er
		r = d
		s = bj
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 13
		goto a
	}
	i8 = i7
	goto bt
e5:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 12
	rJ = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rK = *(*int32)(unsafe.Add(a, uint32(es)))
	rL = *(*int32)(unsafe.Add(a, uint32(es)+4))
	rM = *(*int32)(unsafe.Add(a, uint32(es)+8))
	cn = rK
	et = rL
	i2 = rM
	goto e6
fe:
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = i5
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 4
	r5 = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = cn
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = eu
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 12
	i7 = 0
	goto D
e7:
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ - 4
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	i3 = rT
	goto e8
e9:
	rV = *(*int32)(unsafe.Add(a, _consts[9]))
	eu = rV
	goto fa
fb:
	i5 = 0
	m.StepsLeft = b - 1
	rX = Fn4007(m, eu, cn, et, i5)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		goto fe
	}
	i6 = rX
	goto fc
fd:
	i7 = i6
	goto D
bu:
	m.StepsLeft = b - 1
	sb = Fn1917(m, D, bl)
	a = m.M
	b = m.StepsLeft
	sc = m.G1
	if sc == 1 {
		k = j
		l = bk
		n = bl
		o = co
		p = cp
		q = cq
		r = d
		s = cr
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 14
		goto a
	}
	i9 = sb
	goto bv
bw:
	ja = i9
	goto bx
bz:
	m.StepsLeft = b - 1
	sf = Fn1917(m, D, 71)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == 1 {
		k = j
		l = ew
		n = U
		o = cs
		p = bm
		q = X
		r = d
		s = Y
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 15
		goto a
	}
	ex = sf
	goto bA
bB:
	if F != 0 {
		ct = ex
		cu = cs
		bn = bm
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	si = base.B2i32(aA == 0)
	if aA == 0 {
		ct = si
		cu = aA
		bn = bm
		goto n
	}
	jb = aA + 12
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	sj = base.B2i32(jc&32 == 0)
	if jc&32 == 0 {
		goto ff
	}
	sk = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = sk
fg:
	ey = sj
	ez = aA
	aB = jd
	goto bC
ff:
	jd = jb
	goto fg
bD:
	m.StepsLeft = b - 1
	sm = Fn605(m, aB)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		k = j
		l = ey
		n = U
		o = ez
		p = aB
		q = X
		r = d
		s = Y
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 16
		goto a
	}
	ab = sm
	goto bE
bF:
	sp = base.B2i32(ab < 0)
	if ab < 0 {
		ly = j
		lz = sp
		fZ = U
		f0 = ab
		f1 = i
		dc = aB
		f2 = X
		bD = d
		f3 = Y
		f4 = D
		f5 = c
		f6 = h
		f7 = e
		f8 = f
		f9 = E
		ga = F
		gb = g
		gc = G
		goto cQ
	}
	eA = 0
	if ab < eA {
		eB = eA
		goto E
	}
	je = ab & 16777215
	sq = *(*int32)(unsafe.Add(a, _consts[17]))
	if sq <= je {
		eB = eA
		goto E
	}
	sr = *(*int32)(unsafe.Add(a, uint32(je*12)+uint32(_consts[18])))
	eB = sr
E:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(eB+71))))
	jf = ss & 1
	if jf != 0 {
		lA = j
		lB = jf
		gd = U
		ge = ab
		gf = i
		df = aB
		gg = X
		bE = d
		gh = Y
		gi = D
		gj = c
		gk = h
		gl = e
		gm = f
		gn = E
		gp = F
		gq = g
		gr = G
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ab
	st = *(*int32)(unsafe.Add(a, _consts[0]))
	jg = st + 516
	*(*int32)(unsafe.Add(a, uint32(jg))) = ab
	jh = jg
	goto bG
bH:
	if E != 0 {
		cv = ct
		cw = cu
		bo = bn
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+20)))
	sv = base.B2i32(aC == 0)
	if aC == 0 {
		cv = sv
		cw = aC
		bo = bn
		goto o
	}
	ji = aC + 12
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	sw = base.B2i32(jj&32 == 0)
	if jj&32 == 0 {
		goto fh
	}
	sx = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = sx
fi:
	eC = sw
	eD = aC
	aD = jk
	goto bI
fh:
	jk = ji
	goto fi
bJ:
	m.StepsLeft = b - 1
	sz = Fn605(m, aD)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == 1 {
		k = j
		l = eC
		n = U
		o = eD
		p = aD
		q = X
		r = d
		s = Y
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 17
		goto a
	}
	ae = sz
	goto bK
bL:
	sC = base.B2i32(ae < 0)
	if ae < 0 {
		lC = j
		lD = sC
		gs = U
		gt = ae
		gu = i
		di = aD
		gv = X
		bF = d
		gw = Y
		gx = D
		gy = c
		gz = h
		gA = e
		gB = f
		gC = E
		gD = F
		gE = g
		gF = G
		goto c2
	}
	eE = 0
	if ae < eE {
		eF = eE
		goto F
	}
	jl = ae & 16777215
	sD = *(*int32)(unsafe.Add(a, _consts[17]))
	if sD <= jl {
		eF = eE
		goto F
	}
	sE = *(*int32)(unsafe.Add(a, uint32(jl*12)+uint32(_consts[18])))
	eF = sE
F:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(eF+71))))
	jm = sF & 1
	if jm != 0 {
		lE = j
		lF = jm
		gG = U
		gH = ae
		gI = i
		dl = aD
		gJ = X
		bG = d
		gK = Y
		gL = D
		gM = c
		gN = h
		gO = e
		gP = f
		gQ = E
		gR = F
		gS = g
		gT = G
		goto c8
	}
	jn = c + 24
	*(*int32)(unsafe.Add(a, uint32(jn))) = ae
	jo = jn
	goto bM
bN:
	if G != 0 {
		eK = cv
		cx = cw
		cy = bo
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	sH = base.B2i32(aE == 0)
	if aE == 0 {
		eK = sH
		cx = aE
		cy = bo
		goto p
	}
	jp = aE + 12
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	sI = base.B2i32(jq&32 == 0)
	if jq&32 == 0 {
		goto fj
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = sJ
fk:
	eG = sI
	eH = aE
	aF = jr
	goto bO
fj:
	jr = jp
	goto fk
bP:
	m.StepsLeft = b - 1
	sL = Fn605(m, aF)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		k = j
		l = eG
		n = U
		o = eH
		p = aF
		q = X
		r = d
		s = Y
		t = D
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 18
		goto a
	}
	af = sL
	goto bQ
bR:
	sO = base.B2i32(af < 0)
	if af < 0 {
		lG = j
		lH = sO
		gU = U
		gV = af
		gW = i
		do = aF
		gX = X
		bH = d
		gY = Y
		gZ = D
		g0 = c
		g1 = h
		g2 = e
		g3 = f
		g4 = E
		g5 = F
		g6 = g
		g7 = G
		goto de
	}
	eI = 0
	if af < eI {
		eJ = eI
		goto G
	}
	js = af & 16777215
	sP = *(*int32)(unsafe.Add(a, _consts[17]))
	if sP <= js {
		eJ = eI
		goto G
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(js*12)+uint32(_consts[18])))
	eJ = sQ
G:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+71))))
	jt = sR & 1
	if jt != 0 {
		lI = j
		lJ = jt
		lK = U
		lL = af
		lM = i
		g8 = aF
		lN = X
		dr = d
		lO = Y
		lP = D
		lQ = c
		lR = h
		lS = e
		lT = f
		lU = E
		lV = F
		lW = g
		lX = G
		goto dk
	}
	ju = c + 32
	*(*int32)(unsafe.Add(a, uint32(ju))) = af
	jv = ju
	goto bS
bT:
	jw = base.B2i32(U == 0)
	if U == 0 {
		cz = jw
		cA = U
		cB = cx
		cC = cy
		cD = X
		cE = Y
		cF = D
		goto q
	}
	jx = jw
	goto bU
bW:
	jE = j + 16
	jF = 2
	*(*int32)(unsafe.Add(a, uint32(jE))) = jF
	jG = jE
	jH = jF
	goto bX
bY:
	sV = 17860504
	sW = *(*int32)(unsafe.Add(a, _consts[48]))
	jI = 16
	sX = *(*int32)(unsafe.Add(a, uint32(sW+jI)))
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(sX+12))) = jJ
	sY = *(*int32)(unsafe.Add(a, _consts[48]))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY+jI)))
	*(*int32)(unsafe.Add(a, uint32(sZ+8))) = jJ
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn3635(m, c)
	a = m.M
	b = m.StepsLeft
	s1 = m.G1
	if s1 == 1 {
		k = j
		l = cz
		n = cA
		o = cB
		p = cC
		q = cD
		r = d
		s = cE
		t = cF
		u = c
		v = h
		w = e
		x = f
		y = E
		z = F
		A = g
		B = G
		C = 19
		goto a
	}
	goto b1
b3:
	jM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cH = base.B2i32(jM < 0)
	bp = jM
	goto b4
b5:
	if cH != 0 {
		s6 = *(*int32)(unsafe.Add(a, _consts[49]))
		bq = base.B2i32(H != s6)
		goto b6
	}
	eO = 0
	if bp < eO {
		eP = eO
		goto H
	}
	jN = bp & 16777215
	s4 = *(*int32)(unsafe.Add(a, _consts[17]))
	if s4 <= jN {
		eP = eO
		goto H
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(jN*12)+uint32(_consts[18])))
	eP = s5
H:
	eV = cH
	K = eP
	goto r
b7:
	jO = s7
	goto b8
b9:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(i == 20) != 0 {
		goto fl
	}
	eU = cG
fm:
	tE = m.G1
	if tE == 0 {
		eV = bq
		K = eU
		goto r
	}
	jV = eU
	goto ca
fl:
	eQ = 0
	s9 = m.G1
	if s9 == 2 {
		goto fn
	}
	eR = eQ
	jQ = eQ
fo:
	tg = m.G1
	if tg != 0 {
		goto fp
	}
	cI = 0
fq:
	th = m.G1
	ti = m.G1
	if ti == 2 {
		goto fr
	}
	jR = eQ
fs:
	if base.B2i32(th == 0)|base.B2i32(jR == 0) != 0 {
		goto ft
	}
	eS = eR
fu:
	tr = m.G1
	if tr == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tD = m.G1
	if tD == 1 {
		k = j
		l = bq
		n = bp
		o = cG
		p = O
		q = eL
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = eM
		z = eN
		A = g
		B = P
		C = 20
		goto a
	}
	eU = jU
	goto fm
fw:
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = 0
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty + 4
	tz = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = eR
	*(*int32)(unsafe.Add(a, uint32(jT)+4)) = cI
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC + 8
	jU = 0
	goto I
fn:
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc - 8
	td = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(td)))
	te = *(*int32)(unsafe.Add(a, uint32(jP)))
	tf = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	eR = te
	jQ = tf
	goto fo
fp:
	cI = jQ
	goto fq
fr:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 4
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	jR = to
	goto fs
ft:
	m.StepsLeft = b - 1
	tp = Fn642(m)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == 1 {
		goto fw
	}
	eS = tp
	goto fu
fv:
	if eS < 0 {
		eT = cI
		goto J
	}
	jS = eS & 16777215
	ts = *(*int32)(unsafe.Add(a, _consts[17]))
	if ts <= jS {
		eT = cI
		goto J
	}
	tt = *(*int32)(unsafe.Add(a, uint32(jS*12)+uint32(_consts[18])))
	eT = tt
J:
	jU = eT
	goto I
cb:
	tG = *(*int32)(unsafe.Add(a, _consts[38]))
	jW = tG
	goto cc
cd:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+68))))
	cJ = 1
	bs = int32(uint32(br)>>8) & cJ
	aG = br
	Q = int32(uint32(br)>>7) & cJ
	R = int32(uint32(br)>>6) & cJ
	S = int32(uint32(br)>>5) & cJ
	goto ce
cf:
	tJ = m.G1
	if tJ == 2 {
		goto fx
	}
	cK = e
	eW = R
	eX = S
	eY = Q
	eZ = bs
fy:
	tT = m.G1
	tU = m.G1
	if tU == 2 {
		goto fz
	}
	jX = 0
fA:
	if base.B2i32(tT == 0)|base.B2i32(jX == 0) != 0 {
		goto fB
	}
	jY = cK
fC:
	t3 = m.G1
	if t3 == 0 {
		goto fD
	}
K:
	uf = m.G1
	if uf == 1 {
		k = j
		l = bs
		n = aG
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 21
		goto a
	}
	goto cg
fx:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 20
	tN = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(tN)))
	tO = *(*int32)(unsafe.Add(a, uint32(bt)))
	tP = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	tR = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	tS = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	cK = tO
	eW = tP
	eX = tQ
	eY = tR
	eZ = tS
	goto fy
fE:
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = 0
	t8 = m.G2
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = ua + 4
	ub = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cK
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = eY
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = eZ
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue + 20
	goto K
fz:
	tV = m.G2
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = tX - 4
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	jX = t0
	goto fA
fB:
	m.StepsLeft = b - 1
	t1 = Fn1043(m, cK, 17206144)
	a = m.M
	b = m.StepsLeft
	t2 = m.G1
	if t2 == 1 {
		goto fE
	}
	jY = t1
	goto fC
fD:
	t4 = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = t4 + 208
	t5 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = t5&-30721 | (eZ<<14&16384 | (eY<<13&8192 | (eX<<12&4096 | eW<<11&2048)))
	goto K
ch:
	uh = m.G1
	if uh == 2 {
		goto fF
	}
	j0 = I
	ak = e
	e0 = I
	e1 = f
fG:
	uq = m.G1
	if uq == 2 {
		goto fH
	}
	ap = I
fI:
	ux = m.G1
	if ux == 0 {
		goto fJ
	}
	cM = j0
fK:
	uz = m.G1
	if cM != 0 {
		goto fL
	}
	j1 = 1
fM:
	if j1 != 0 {
		goto fN
	}
	aI = cM
	j5 = e0
fO:
	uE = m.G1
	if uE == 0 {
		goto fP
	}
	cN = j5
fQ:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(ap == 1) != 0 {
		goto fR
	}
	e6 = cN
fS:
	u9 = m.G1
	if u9 != 0 {
		goto fT
	}
	e7 = base.B2i32(e6 == 0)
fU:
	va = m.G1
	if va == 0 {
		goto fV
	}
	aJ = e7
fW:
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(ap == 2) != 0 {
		goto fX
	}
	al = aI
fY:
	vF = m.G1
	if vF == 0 {
		goto fZ
	}
f0:
	vH = m.G1
	if base.B2i32(vH == 0)|base.B2i32(ap == 3) != 0 {
		goto f1
	}
f2:
	vK = m.G1
	if base.B2i32(vK == 0)|base.B2i32(ap == 4) != 0 {
		goto f3
	}
	fa = ak
f4:
	vN = m.G1
	if vN == 0 {
		goto f5
	}
	fb = fa
f6:
	vP = m.G1
	if base.B2i32(vP == 0)|base.B2i32(ap == 5) != 0 {
		goto f7
	}
b:
	ww = m.G1
	if ww == 1 {
		k = j
		l = bs
		n = aG
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 22
		goto a
	}
	goto ci
fF:
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk - 16
	ul = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(ul)))
	um = *(*int32)(unsafe.Add(a, uint32(cL)))
	un = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	uo = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	up = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	j0 = up
	ak = um
	e0 = un
	e1 = uo
	goto fG
c:
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = aO
	wp = m.G2
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = wr + 4
	ws = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = aN
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv + 16
	goto b
fH:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 4
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ap = uw
	goto fI
fJ:
	uy = *(*int32)(unsafe.Add(a, _consts[50]))
	cM = uy
	goto fK
fL:
	j1 = uz
	goto fM
fN:
	e2 = cM
	e3 = e0
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uA = m.G1
	j2 = 0
	if base.B2i32(uA == j2)|base.B2i32(ap == j2) != 0 {
		goto f9
	}
	aH = e2
ga:
	uD = m.G1
	if uD == 0 {
		goto gb
	}
	j4 = e3
gc:
	aI = aH
	j5 = j4
	goto fO
f9:
	m.StepsLeft = b - 1
	uB = Fn4342(m, 16867634, 14)
	a = m.M
	b = m.StepsLeft
	uC = m.G1
	if uC == 1 {
		aL = e2
		aM = ak
		aN = e3
		aO = 0
		goto c
	}
	aH = uB
	goto ga
gb:
	*(*int32)(unsafe.Add(a, _consts[50])) = aH
	j3 = base.B2i32(aH == 0)
	if aH == 0 {
		e2 = aH
		e3 = j3
		goto f8
	}
	j4 = j3
	goto gc
fP:
	uF = *(*int32)(unsafe.Add(a, _consts[51]))
	cN = uF
	goto fQ
fR:
	uH = m.G1
	if uH == 2 {
		goto gd
	}
	cO = cN
	e4 = aI
ge:
	uO = m.G1
	uP = m.G1
	if uP == 2 {
		goto gf
	}
	j7 = 0
gg:
	if base.B2i32(uO == 0)|base.B2i32(j7 == 0) != 0 {
		goto gh
	}
	j9 = cO
gi:
	uY = m.G1
	if uY == 0 {
		goto gj
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	kc = 1
	u8 = m.G1
	if u8 == kc {
		aL = aI
		aM = ak
		aN = cN
		aO = kc
		goto c
	}
	e6 = kb
	goto fS
gd:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 8
	uL = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(uL)))
	uM = *(*int32)(unsafe.Add(a, uint32(j6)))
	uN = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	cO = uM
	e4 = uN
	goto ge
gk:
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = e5
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 + 4
	u4 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(u4)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = cO
	*(*int32)(unsafe.Add(a, uint32(ka)+4)) = e4
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 + 8
	kb = 0
	goto L
gf:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 4
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	j7 = uV
	goto gg
gh:
	j8 = 1
	e5 = 0
	m.StepsLeft = b - 1
	uW = Fn4851(m, cO, e4, j8, e5, e5)
	a = m.M
	b = m.StepsLeft
	uX = m.G1
	if uX == j8 {
		goto gk
	}
	j9 = uW
	goto gi
gj:
	kb = j9
	goto L
fT:
	e7 = e6
	goto fU
fV:
	if e7 != 0 {
		goto b
	}
	vb = *(*int32)(unsafe.Add(a, _consts[51]))
	aJ = vb
	goto fW
fX:
	vd = m.G1
	if vd == 2 {
		goto gl
	}
	cP = aJ
	e8 = aI
gm:
	vk = m.G1
	vl = m.G1
	if vl == 2 {
		goto gn
	}
	ke = 0
gp:
	if base.B2i32(vk == 0)|base.B2i32(ke == 0) != 0 {
		goto gq
	}
	kg = cP
gr:
	vu = m.G1
	if vu == 0 {
		goto gs
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	vE = m.G1
	if vE == 1 {
		aL = aI
		aM = ak
		aN = aJ
		aO = 2
		goto c
	}
	al = ki
	goto fY
gl:
	ve = m.G2
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = vg - 8
	vh = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(vh)))
	vi = *(*int32)(unsafe.Add(a, uint32(kd)))
	vj = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	cP = vi
	e8 = vj
	goto gm
gt:
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = e9
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz + 4
	vA = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = cP
	*(*int32)(unsafe.Add(a, uint32(kh)+4)) = e8
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD + 8
	ki = 0
	goto M
gn:
	vm = m.G2
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vo - 4
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	ke = vr
	goto gp
gq:
	kf = 1
	e9 = 0
	m.StepsLeft = b - 1
	vs = Fn4841(m, cP, e8, kf, e9, e9)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == kf {
		goto gt
	}
	kg = vs
	goto gr
gs:
	ki = kg
	goto M
fZ:
	if al == 0 {
		goto b
	}
	if al&3 != 0 {
		goto b
	}
	vG = *(*int32)(unsafe.Add(a, uint32(al)))
	if vG&31 != 8 {
		goto b
	}
	goto f0
f1:
	m.StepsLeft = b - 1
	vI = Fn1661(m, al, e1, 6)
	a = m.M
	b = m.StepsLeft
	vJ = m.G1
	if vJ == 1 {
		aL = al
		aM = ak
		aN = aJ
		aO = 3
		goto c
	}
	goto f2
f3:
	m.StepsLeft = b - 1
	vL = Fn1043(m, ak, 17206144)
	a = m.M
	b = m.StepsLeft
	vM = m.G1
	if vM == 1 {
		aL = al
		aM = ak
		aN = aJ
		aO = 4
		goto c
	}
	fa = vL
	goto f4
f5:
	vO = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = vO
	goto f6
f7:
	fc = 0
	vQ = m.G1
	if vQ == 2 {
		goto gu
	}
	fe = fb
	ff = fc
	fg = fc
gv:
	vY = m.G1
	if vY == 2 {
		goto gw
	}
	fh = fc
gx:
	v5 = m.G1
	kj = 0
	if base.B2i32(v5 == kj)|base.B2i32(fh == kj) != 0 {
		goto gy
	}
	aK = ff
gz:
	v8 = m.G1
	if v8 == 0 {
		goto gA
	}
gB:
	v9 = m.G1
	if base.B2i32(v9 == 0)|base.B2i32(fh == 1) != 0 {
		goto gC
	}
	km = fg
gD:
	wc = m.G1
	if wc == 0 {
		goto gE
	}
N:
	wm = m.G1
	if wm == 1 {
		aL = al
		aM = fb
		aN = aJ
		aO = 5
		goto c
	}
	goto b
gu:
	vR = m.G2
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = vT - 12
	vU = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(vU)))
	vV = *(*int32)(unsafe.Add(a, uint32(fd)))
	vW = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	vX = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	fe = vV
	ff = vX
	fg = vW
	goto gv
O:
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(we))) = ko
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 4
	wi = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fe
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = kn
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = fg
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl + 12
	goto N
gw:
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 - 4
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	fh = v4
	goto gx
gy:
	kk = 1
	m.StepsLeft = b - 1
	v6 = Fn1441(m, kk, 16)
	a = m.M
	b = m.StepsLeft
	v7 = m.G1
	if v7 == kk {
		kn = ff
		ko = 0
		goto O
	}
	aK = v6
	goto gz
gA:
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 42949672960
	goto gB
gC:
	m.StepsLeft = b - 1
	wa = Fn1441(m, 10, 4)
	a = m.M
	b = m.StepsLeft
	kl = 1
	wb = m.G1
	if wb == kl {
		kn = aK
		ko = kl
		goto O
	}
	km = wa
	goto gD
gE:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 2
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = km
	*(*int32)(unsafe.Add(a, uint32(fe+216))) = aK
	goto N
cj:
	ag = bs
	goto ck
cl:
	kp = wx
	goto cm
cn:
	wz = m.G1
	if base.B2i32(wz == 0)|base.B2i32(i == 23) != 0 {
		goto gF
	}
	aP = aG
gG:
	w5 = m.G1
	if base.B2i32(w5 == 0)|base.B2i32(i == 24) != 0 {
		goto gH
	}
	cU = j
gI:
	xF = m.G1
	if base.B2i32(xF == 0)|base.B2i32(i == 25) != 0 {
		goto gJ
	}
	fr = aP
gK:
	xI = m.G1
	if xI == 0 {
		da = cU
		db = ag
		bC = fr
		goto g
	}
	Z = cU
	fs = fr
	goto co
gF:
	cR = 0
	wA = m.G1
	if wA == 2 {
		goto gL
	}
	cS = cR
	fk = cR
	kq = cR
gM:
	wI = m.G1
	if wI == 2 {
		goto gN
	}
	kr = cR
gO:
	wP = m.G1
	if wP == 0 {
		goto gP
	}
	fl = kq
gQ:
	wR = m.G1
	ks = 0
	if base.B2i32(wR == ks)|base.B2i32(kr == ks) != 0 {
		goto gR
	}
	ku = cS
gS:
	wU = m.G1
	if wU == 0 {
		goto gT
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	w4 = m.G1
	if w4 == 1 {
		k = j
		l = ag
		n = aG
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 23
		goto a
	}
	aP = kv
	goto gG
gL:
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD - 12
	wE = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(wE)))
	wF = *(*int32)(unsafe.Add(a, uint32(fj)))
	wG = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	wH = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	cS = wF
	fk = wG
	kq = wH
	goto gM
gU:
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = kt
	wX = m.G2
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = wZ + 4
	w0 = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cS
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(fm)+8)) = fl
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 + 12
	kv = 0
	goto P
gN:
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL - 4
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	kr = wO
	goto gO
gP:
	wQ = *(*int32)(unsafe.Add(a, _consts[9]))
	fl = wQ
	goto gQ
gR:
	kt = 0
	m.StepsLeft = b - 1
	wS = Fn4007(m, fl, cS, fk, kt)
	a = m.M
	b = m.StepsLeft
	wT = m.G1
	if wT == 1 {
		goto gU
	}
	ku = wS
	goto gS
gT:
	kv = ku
	goto P
gH:
	w6 = m.G1
	if w6 == 2 {
		goto gV
	}
	bv = aP
	bw = K
gW:
	xd = m.G1
	if xd == 2 {
		goto gX
	}
	fn = 0
gY:
	xk = m.G1
	if bw != 0 {
		goto gZ
	}
	kx = 1
g0:
	if kx != 0 {
		goto g1
	}
	cT = bv
g2:
	xp = m.G1
	if xp == 0 {
		goto g3
	}
	fp = bw
g4:
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(fn == 1) != 0 {
		goto g5
	}
	kB = cT
g6:
	xu = m.G1
	if xu == 0 {
		goto g7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	xE = m.G1
	if xE == 1 {
		k = j
		l = ag
		n = aP
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 24
		goto a
	}
	cU = fq
	goto gI
gV:
	w7 = m.G2
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w7))) = w9 - 8
	xa = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(xa)))
	xb = *(*int32)(unsafe.Add(a, uint32(kw)))
	xc = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	bv = xb
	bw = xc
	goto gW
Q:
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = kE
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz + 4
	xA = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kC
	*(*int32)(unsafe.Add(a, uint32(kF)+4)) = kD
	xB = m.G2
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = xD + 8
	fq = 0
	goto i
gX:
	xe = m.G2
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = xg - 4
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	fn = xj
	goto gY
gZ:
	kx = xk
	goto g0
g1:
	xl = m.G1
	ky = 0
	if base.B2i32(xl == ky)|base.B2i32(fn == ky) != 0 {
		goto g8
	}
	fo = bv
g9:
	xo = m.G1
	if xo == 0 {
		goto ha
	}
	cT = fo
	goto g2
g8:
	kz = 0
	m.StepsLeft = b - 1
	xm = Fn626(m, bv, kz)
	a = m.M
	b = m.StepsLeft
	xn = m.G1
	if xn == 1 {
		kC = bv
		kD = bw
		kE = kz
		goto Q
	}
	fo = xm
	goto g9
ha:
	fq = fo
	goto i
g3:
	xq = *(*int32)(unsafe.Add(a, uint32(bw+68)))
	fp = xq & 16777215
	goto g4
g5:
	m.StepsLeft = b - 1
	xs = Fn626(m, cT, fp)
	a = m.M
	b = m.StepsLeft
	kA = 1
	xt = m.G1
	if xt == kA {
		kC = cT
		kD = fp
		kE = kA
		goto Q
	}
	kB = xs
	goto g6
g7:
	fq = kB
	goto i
gJ:
	m.StepsLeft = b - 1
	xG = Fn3851(m, e, f, aP, J)
	a = m.M
	b = m.StepsLeft
	xH = m.G1
	if xH == 1 {
		k = cU
		l = ag
		n = aP
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 25
		goto a
	}
	fr = xG
	goto gK
cp:
	kG = 0
	xK = m.G1
	if xK == 2 {
		goto hb
	}
	cV = K
	kI = kG
hc:
	xR = m.G1
	if xR == 2 {
		goto hd
	}
	kJ = kG
he:
	xY = m.G1
	if xY == 0 {
		goto hf
	}
	bx = kI
hg:
	x0 = m.G1
	if x0 == 0 {
		goto hh
	}
	fv = cV
hi:
	x3 = m.G1
	kN = 0
	if base.B2i32(x3 == kN)|base.B2i32(kJ == kN) != 0 {
		goto hj
	}
hk:
	x5 = m.G1
	if x5 == 0 {
		goto hl
	}
	fw = fv
R:
	x6 = m.G1
	if x6 == 0 {
		goto hm
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	yg = m.G1
	if yg == 1 {
		k = Z
		l = ag
		n = fs
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 26
		goto a
	}
	aQ = kP
	goto cq
hb:
	xL = m.G2
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(xL))) = xN - 8
	xO = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(xO)))
	xP = *(*int32)(unsafe.Add(a, uint32(kH)))
	xQ = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	cV = xP
	kI = xQ
	goto hc
hn:
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = 0
	x9 = m.G2
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = yb + 4
	yc = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(yc)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = fv
	*(*int32)(unsafe.Add(a, uint32(kO)+4)) = bx
	yd = m.G2
	ye = m.G2
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	*(*int32)(unsafe.Add(a, uint32(yd))) = yf + 8
	kP = 0
	goto S
hd:
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU - 4
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	kJ = xX
	goto he
hf:
	xZ = m.G0
	kK = xZ - 16
	m.G0 = kK
	bx = kK
	goto hg
hh:
	if cV == 0 {
		goto ho
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(cV+68)))
	ft = x1 & 16777215
	kL = base.B2i32(255 < uint32(ft))
	if kL == 0 {
		goto hp
	}
	kM = kL
hq:
	*(*int32)(unsafe.Add(a, uint32(bx))) = ft
	fv = kM
	goto hi
ho:
	fw = 2
	goto R
hp:
	x2 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	fu = Fn193(m, x2, ft)
	a = m.M
	b = m.StepsLeft
	if fu != 2 {
		fw = fu
		goto R
	}
	kM = fu
	goto hq
hj:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, bx)
	a = m.M
	b = m.StepsLeft
	x4 = m.G1
	if x4 == 1 {
		goto hn
	}
	goto hk
hl:
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	m.G0 = bx + 16
	kP = fw
	goto S
cr:
	kQ = 0
	yi = m.G1
	if yi == 2 {
		goto hr
	}
	cW = 16897260
	fy = 1
	kR = kQ
hs:
	yq = m.G1
	if yq == 2 {
		goto ht
	}
	kS = kQ
hu:
	yx = m.G1
	if yx == 0 {
		goto hv
	}
	fz = kR
hw:
	yz = m.G1
	kT = 0
	if base.B2i32(yz == kT)|base.B2i32(kS == kT) != 0 {
		goto hx
	}
	kV = cW
hy:
	yC = m.G1
	if yC == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	yM = m.G1
	if yM == 1 {
		k = Z
		l = ag
		n = aQ
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 27
		goto a
	}
	fB = kW
	goto cs
hr:
	yj = m.G2
	yk = m.G2
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(yj))) = yl - 12
	ym = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(ym)))
	yn = *(*int32)(unsafe.Add(a, uint32(fx)))
	yo = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	yp = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	cW = yn
	fy = yo
	kR = yp
	goto hs
hA:
	yD = m.G2
	yE = *(*int32)(unsafe.Add(a, uint32(yD)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = kU
	yF = m.G2
	yG = m.G2
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	*(*int32)(unsafe.Add(a, uint32(yF))) = yH + 4
	yI = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = cW
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(fA)+8)) = fz
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL + 12
	kW = 0
	goto T
ht:
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt - 4
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	kS = yw
	goto hu
hv:
	yy = *(*int32)(unsafe.Add(a, _consts[9]))
	fz = yy
	goto hw
hx:
	kU = 0
	m.StepsLeft = b - 1
	yA = Fn4007(m, fz, cW, fy, kU)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		goto hA
	}
	kV = yA
	goto hy
hz:
	kW = kV
	goto T
ct:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aQ
	cX = d + 16
	goto cu
cv:
	m.StepsLeft = b - 1
	yP = Fn5050(m, H, h, 2, cX)
	a = m.M
	b = m.StepsLeft
	yQ = m.G1
	if yQ == 1 {
		k = Z
		l = cX
		n = aQ
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 28
		goto a
	}
	cY = yP
	goto cw
cx:
	cZ = 0
	yS = m.G1
	if yS == 2 {
		goto hB
	}
	aR = e
	fC = f
	c0 = H
	fD = J
	kX = cZ
	fE = cZ
	c1 = cZ
hC:
	y4 = m.G1
	if y4 == 2 {
		goto hD
	}
	c2 = cZ
hE:
	zb = m.G1
	if zb == 0 {
		goto hF
	}
	by = kX
hG:
	zd = m.G1
	kY = 0
	if base.B2i32(zd == kY)|base.B2i32(c2 == kY) != 0 {
		goto hH
	}
	bz = fE
hI:
	zg = m.G1
	if base.B2i32(zg == 0)|base.B2i32(c2 == 1) != 0 {
		goto hJ
	}
	bA = aR
hK:
	zj = m.G1
	if zj == 0 {
		goto hL
	}
	c3 = bA
	fH = c1
hM:
	zl = m.G1
	if base.B2i32(zl == 0)|base.B2i32(c2 == 2) != 0 {
		goto hN
	}
	k0 = c3
hO:
	zo = m.G1
	if zo == 0 {
		goto hP
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	zy = m.G1
	if zy == 1 {
		k = Z
		l = cY
		n = aQ
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 29
		goto a
	}
	am = k1
	goto cy
hB:
	yT = m.G2
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = yV - 28
	yW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(yW)))
	yX = *(*int32)(unsafe.Add(a, uint32(aq)))
	yY = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	yZ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	y0 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	y1 = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	y2 = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	y3 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aR = yX
	fC = y3
	c0 = yY
	fD = yZ
	kX = y0
	fE = y1
	c1 = y2
	goto hC
j:
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zq))) = fL
	zr = m.G2
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = zt + 4
	zu = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(zu)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = fI
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = fD
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = fJ
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = fK
	zv = m.G2
	zw = m.G2
	zx = *(*int32)(unsafe.Add(a, uint32(zw)))
	*(*int32)(unsafe.Add(a, uint32(zv))) = zx + 28
	k1 = 0
	goto U
hD:
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 - 4
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	c2 = za
	goto hE
hF:
	zc = m.G0
	fF = zc - 16
	m.G0 = fF
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = aR
	by = fF
	goto hG
hH:
	fG = 0
	m.StepsLeft = b - 1
	ze = Fn1445(m, fG, fG, 17206180)
	a = m.M
	b = m.StepsLeft
	zf = m.G1
	if zf == 1 {
		fI = aR
		fJ = fE
		fK = c1
		fL = fG
		goto j
	}
	bz = ze
	goto hI
hJ:
	m.StepsLeft = b - 1
	zh = Fn1043(m, aR, 17206144)
	a = m.M
	b = m.StepsLeft
	kZ = 1
	zi = m.G1
	if zi == kZ {
		fI = aR
		fJ = bz
		fK = c1
		fL = kZ
		goto j
	}
	bA = zh
	goto hK
hL:
	*(*int32)(unsafe.Add(a, uint32(bA+8))) = c0
	*(*int32)(unsafe.Add(a, uint32(bA+4))) = 1
	zk = *(*int32)(unsafe.Add(a, uint32(bA)))
	c3 = zk
	fH = bz + 16
	goto hM
hN:
	m.StepsLeft = b - 1
	zm = Fn3848(m, c3, 2312, fC, c0, fD)
	a = m.M
	b = m.StepsLeft
	zn = m.G1
	if zn == 1 {
		fI = c3
		fJ = bz
		fK = fH
		fL = 2
		goto j
	}
	k0 = zm
	goto hO
hP:
	*(*int32)(unsafe.Add(a, uint32(fH))) = k0
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = by + 12
	m.G0 = by + 16
	k1 = bz
	goto U
cz:
	zA = m.G1
	if zA == 2 {
		goto hQ
	}
	c4 = e
hR:
	zH = m.G1
	if zH == 2 {
		goto hS
	}
	fM = 0
hT:
	zO = m.G1
	k2 = 0
	if base.B2i32(zO == k2)|base.B2i32(fM == k2) != 0 {
		goto hU
	}
	fN = c4
hV:
	zR = m.G1
	if zR == 0 {
		goto hW
	}
	c5 = fN
hX:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(fM == 1) != 0 {
		goto hY
	}
	le = c5
hZ:
	As = m.G1
	if As == 0 {
		li = le
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	AD = m.G1
	if AD == 1 {
		k = Z
		l = cY
		n = am
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 30
		goto a
	}
	c7 = li
	goto cA
hQ:
	zB = m.G2
	zC = m.G2
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(zB))) = zD - 4
	zE = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	c4 = zG
	goto hR
W:
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(Au))) = lg
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	lh = 4
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax + lh
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = lf
	AA = m.G2
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AA))) = AC + lh
	li = 0
	goto V
hS:
	zI = m.G2
	zJ = m.G2
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = zK - 4
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	fM = zN
	goto hT
hU:
	m.StepsLeft = b - 1
	zP = Fn1043(m, c4, 17206144)
	a = m.M
	b = m.StepsLeft
	zQ = m.G1
	if zQ == 1 {
		lf = c4
		lg = 0
		goto W
	}
	fN = zP
	goto hV
hW:
	zS = *(*int32)(unsafe.Add(a, uint32(fN)))
	zT = *(*int32)(unsafe.Add(a, uint32(zS+128)))
	c5 = zT
	goto hX
hY:
	k3 = 0
	zV = m.G1
	if zV == 2 {
		goto h0
	}
	c6 = c5
	k5 = k3
h1:
	z2 = m.G1
	if z2 == 2 {
		goto h2
	}
	k6 = k3
h3:
	z9 = m.G1
	if z9 == 0 {
		goto h4
	}
	bB = k5
h5:
	Ab = m.G1
	if Ab == 0 {
		goto h6
	}
	fQ = c6
h7:
	Ae = m.G1
	la = 0
	if base.B2i32(Ae == la)|base.B2i32(k6 == la) != 0 {
		goto h8
	}
h9:
	Ag = m.G1
	if Ag == 0 {
		goto ia
	}
	fR = fQ
X:
	Ah = m.G1
	if Ah == 0 {
		goto ib
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ld = 1
	Ar = m.G1
	if Ar == ld {
		lf = c5
		lg = ld
		goto W
	}
	le = lc
	goto hZ
h0:
	zW = m.G2
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = zY - 8
	zZ = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(zZ)))
	z0 = *(*int32)(unsafe.Add(a, uint32(k4)))
	z1 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	c6 = z0
	k5 = z1
	goto h1
ic:
	Ai = m.G2
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = 0
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am + 4
	An = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(An)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = fQ
	*(*int32)(unsafe.Add(a, uint32(lb)+4)) = bB
	Ao = m.G2
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = Aq + 8
	lc = 0
	goto Y
h2:
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 - 4
	z6 = m.G2
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	k6 = z8
	goto h3
h4:
	Aa = m.G0
	k7 = Aa - 16
	m.G0 = k7
	bB = k7
	goto h5
h6:
	if c6 == 0 {
		goto id
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(c6+68)))
	fO = Ac & 16777215
	k8 = base.B2i32(255 < uint32(fO))
	if k8 == 0 {
		goto ie
	}
	k9 = k8
ig:
	*(*int32)(unsafe.Add(a, uint32(bB))) = fO
	fQ = k9
	goto h7
id:
	fR = 2
	goto X
ie:
	Ad = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	fP = Fn193(m, Ad, fO)
	a = m.M
	b = m.StepsLeft
	if fP != 2 {
		fR = fP
		goto X
	}
	k9 = fP
	goto ig
h8:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, bB)
	a = m.M
	b = m.StepsLeft
	Af = m.G1
	if Af == 1 {
		goto ic
	}
	goto h9
ia:
	base.Wasm_trap_unreachable()
	for {
	}
ib:
	m.G0 = bB + 16
	lc = fR
	goto Y
cB:
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	goto cC
cD:
	lj = 1
	m.StepsLeft = b - 1
	AG = Fn5050(m, H, h, lj, d)
	a = m.M
	b = m.StepsLeft
	AH = m.G1
	if AH == lj {
		k = Z
		l = c7
		n = am
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 31
		goto a
	}
	lk = AG
	goto cE
cF:
	ll = base.B2i32(g == 0)
	if g == 0 {
		da = Z
		db = ll
		bC = am
		goto g
	}
	fS = ll
	goto cG
cH:
	AK = m.G1
	if AK == 2 {
		goto ih
	}
	c8 = e
ii:
	AR = m.G1
	AS = m.G1
	if AS == 2 {
		goto ij
	}
	lm = 0
ik:
	if base.B2i32(AR == 0)|base.B2i32(lm == 0) != 0 {
		goto il
	}
	ln = c8
im:
	A1 = m.G1
	if A1 == 0 {
		goto in
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Be = m.G1
	if Be == 1 {
		k = Z
		l = fS
		n = am
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 32
		goto a
	}
	c9 = lq
	goto cI
ih:
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN - 4
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	c8 = AQ
	goto ii
io:
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A5))) = 0
	A6 = m.G2
	A7 = m.G2
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	lp = 4
	*(*int32)(unsafe.Add(a, uint32(A6))) = A8 + lp
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(Ba))) = c8
	Bb = m.G2
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = Bd + lp
	lq = 0
	goto Z
ij:
	AT = m.G2
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(AT))) = AV - 4
	AW = m.G2
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	lm = AY
	goto ik
il:
	m.StepsLeft = b - 1
	AZ = Fn1043(m, c8, 17206144)
	a = m.M
	b = m.StepsLeft
	A0 = m.G1
	if A0 == 1 {
		goto io
	}
	ln = AZ
	goto im
in:
	A2 = *(*int32)(unsafe.Add(a, uint32(ln)))
	A3 = *(*int32)(unsafe.Add(a, uint32(A2+208)))
	if int32(uint32(A3)>>4)&1 != 0 {
		goto ip
	}
	lo = 0
iq:
	lq = lo
	goto Z
ip:
	lo = 6
	goto iq
cJ:
	lr = base.B2i32(c9 == 0)
	if c9 == 0 {
		da = Z
		db = lr
		bC = am
		goto g
	}
	fT = lr
	goto cK
cL:
	ls = 0
	Bh = m.G1
	if Bh == 2 {
		goto ir
	}
	fV = 16884065
	fW = H
	lt = ls
is:
	Bp = m.G1
	if Bp == 2 {
		goto it
	}
	lu = ls
iu:
	Bw = m.G1
	if Bw == 0 {
		goto iv
	}
	fX = lt
iw:
	By = m.G1
	lv = 0
	if base.B2i32(By == lv)|base.B2i32(lu == lv) != 0 {
		goto ix
	}
aa:
	BJ = m.G1
	if BJ == 1 {
		k = Z
		l = fT
		n = am
		o = K
		p = O
		q = Q
		r = d
		s = J
		t = H
		u = c
		v = h
		w = e
		x = f
		y = R
		z = S
		A = g
		B = P
		C = 33
		goto a
	}
	goto cM
ir:
	Bi = m.G2
	Bj = m.G2
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	*(*int32)(unsafe.Add(a, uint32(Bi))) = Bk - 12
	Bl = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(Bl)))
	Bm = *(*int32)(unsafe.Add(a, uint32(fU)))
	Bn = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	Bo = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	fV = Bm
	fW = Bn
	lt = Bo
	goto is
iy:
	BA = m.G2
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = 0
	BC = m.G2
	BD = m.G2
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	*(*int32)(unsafe.Add(a, uint32(BC))) = BE + 4
	BF = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(BF)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fV
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(fY)+8)) = fX
	BG = m.G2
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = BI + 12
	goto aa
it:
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs - 4
	Bt = m.G2
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	lu = Bv
	goto iu
iv:
	Bx = *(*int32)(unsafe.Add(a, _consts[51]))
	fX = Bx
	goto iw
ix:
	m.StepsLeft = b - 1
	Fn4863(m, fX, fV, fW)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		goto iy
	}
	goto aa
cN:
	lw = Z + 16
	*(*int32)(unsafe.Add(a, uint32(lw))) = 2
	lx = lw
	goto cO
cP:
	m.G0 = d + 144
	m.StepsLeft = b
	return bC
cR:
	*(*int32)(unsafe.Add(a, uint32(bD)+96)) = dc
	BN = *(*int32)(unsafe.Add(a, _consts[5]))
	dd = bD + 96
	de = BN
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn1016(m, de, 16804222, dd)
	a = m.M
	b = m.StepsLeft
	BP = m.G1
	if BP == 1 {
		k = dd
		l = de
		n = fZ
		o = f0
		p = dc
		q = f2
		r = bD
		s = f3
		t = f4
		u = f5
		v = f6
		w = f7
		x = f8
		y = f9
		z = ga
		A = gb
		B = gc
		C = 34
		goto a
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(bE)+112)) = df
	BS = *(*int32)(unsafe.Add(a, _consts[5]))
	dg = bE + 112
	dh = BS
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn1016(m, dh, 16915450, dg)
	a = m.M
	b = m.StepsLeft
	BU = m.G1
	if BU == 1 {
		k = dg
		l = dh
		n = gd
		o = ge
		p = df
		q = gg
		r = bE
		s = gh
		t = gi
		u = gj
		v = gk
		w = gl
		x = gm
		y = gn
		z = gp
		A = gq
		B = gr
		C = 35
		goto a
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(bF)+64)) = di
	BX = *(*int32)(unsafe.Add(a, _consts[5]))
	dj = bF - -64
	dk = BX
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn1016(m, dk, 16804222, dj)
	a = m.M
	b = m.StepsLeft
	BZ = m.G1
	if BZ == 1 {
		k = dj
		l = dk
		n = gs
		o = gt
		p = di
		q = gv
		r = bF
		s = gw
		t = gx
		u = gy
		v = gz
		w = gA
		x = gB
		y = gC
		z = gD
		A = gE
		B = gF
		C = 36
		goto a
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(bG)+80)) = dl
	B2 = *(*int32)(unsafe.Add(a, _consts[5]))
	dm = bG + 80
	dn = B2
	goto da
db:
	m.StepsLeft = b - 1
	Fn1016(m, dn, 16915450, dm)
	a = m.M
	b = m.StepsLeft
	B4 = m.G1
	if B4 == 1 {
		k = dm
		l = dn
		n = gG
		o = gH
		p = dl
		q = gJ
		r = bG
		s = gK
		t = gL
		u = gM
		v = gN
		w = gO
		x = gP
		y = gQ
		z = gR
		A = gS
		B = gT
		C = 37
		goto a
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	*(*int32)(unsafe.Add(a, uint32(bH)+32)) = do
	B7 = *(*int32)(unsafe.Add(a, _consts[5]))
	dp = bH + 32
	dq = B7
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn1016(m, dq, 16804222, dp)
	a = m.M
	b = m.StepsLeft
	B9 = m.G1
	if B9 == 1 {
		k = dp
		l = dq
		n = gU
		o = gV
		p = do
		q = gX
		r = bH
		s = gY
		t = gZ
		u = g0
		v = g1
		w = g2
		x = g3
		y = g4
		z = g5
		A = g6
		B = g7
		C = 38
		goto a
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(dr)+48)) = g8
	Cc = *(*int32)(unsafe.Add(a, _consts[5]))
	g9 = dr + 48
	ha = Cc
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn1016(m, ha, 16915450, g9)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		k = g9
		l = ha
		n = lK
		o = lL
		p = g8
		q = lN
		r = dr
		s = lO
		t = lP
		u = lQ
		v = lR
		w = lS
		x = lT
		y = lU
		z = lV
		A = lW
		B = lX
		C = 39
		goto a
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i0 = Fn3838(m, iZ)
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
	bN = 16887359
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
	jn = Fn5168(m)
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
	jr = Fn1023(m, fz, bL, bM, bN, aw)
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
	ju = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dz
	jv = *(*int32)(unsafe.Add(a, _consts[33]))
	dA = jv
	dB = R + 12
	dC = ju
	goto cz
cA:
	dD = 1
	m.StepsLeft = b - 1
	jx = Fn5004(m, dC, dA, dD, dB)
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
	jQ = Fn3675(m, p, bP, d, q, r)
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
	bV = 16817486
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
	kh = Fn5168(m)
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
	kl = Fn1023(m, fN, bT, bU, bV, aC)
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
	ko = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = dG
	kp = *(*int32)(unsafe.Add(a, _consts[33]))
	dH = kp
	dI = T + 12
	dJ = ko
	goto cN
cO:
	dK = 1
	m.StepsLeft = b - 1
	kr = Fn5004(m, dJ, dH, dK, dI)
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
	b2 = 16813505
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
	k2 = Fn5168(m)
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
	k6 = Fn1023(m, fY, b0, b1, b2, aF)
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
	k9 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dM
	la = *(*int32)(unsafe.Add(a, _consts[33]))
	dN = la
	dO = U + 12
	dP = k9
	goto c1
c2:
	dQ = 1
	m.StepsLeft = b - 1
	lc = Fn5004(m, dP, dN, dQ, dO)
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
	f9 = 16817431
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
	ga = 16813421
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
	lP = Fn5168(m)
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
	lT = Fn1023(m, gf, b8, b9, ca, aI)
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
	lW = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dW
	lX = *(*int32)(unsafe.Add(a, _consts[33]))
	dX = lX
	dY = X + 12
	dZ = lW
	goto dh
di:
	d0 = 1
	m.StepsLeft = b - 1
	lZ = Fn5004(m, dZ, dX, d0, dY)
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
	gr = 16817431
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
	gt = 16813421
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
	mI = Fn5168(m)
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
	mM = Fn1023(m, gy, ch, ci, cj, aL)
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
	mP = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = d8
	mQ = *(*int32)(unsafe.Add(a, _consts[33]))
	d9 = mQ
	ea = Y + 12
	eb = mP
	goto dx
dy:
	ec = 1
	m.StepsLeft = b - 1
	mS = Fn5004(m, eb, d9, ec, ea)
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
	np = Fn2626(m, cm, 50, 28)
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
	nZ = Fn2626(m, cq, 57, 36)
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
	oi = Fn3675(m, cr, cw, cs, ct, cv)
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
	oo = Fn3675(m, Z, cB, el, aa, el)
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
	ot = Fn3675(m, Z, cD, en, aa, en)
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
	oA = Fn3839(m, Q, cF, I)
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
	oF = Fn3839(m, Q, aV, I)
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
	cL = 16817458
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
	o9 = Fn5168(m)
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
	pd = Fn1023(m, g6, cJ, cK, cL, a2)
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
	pg = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = et
	ph = *(*int32)(unsafe.Add(a, _consts[33]))
	eu = ph
	ev = af + 12
	ew = pg
	goto d6
d7:
	ex = 1
	m.StepsLeft = b - 1
	pj = Fn5004(m, ew, eu, ex, ev)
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
	cS = 16813477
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
	pU = Fn5168(m)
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
	pY = Fn1023(m, hh, cQ, cR, cS, a5)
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
	p1 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ez
	p2 = *(*int32)(unsafe.Add(a, _consts[33]))
	eA = p2
	eB = ag + 12
	eC = p1
	goto ek
el:
	eD = 1
	m.StepsLeft = b - 1
	p4 = Fn5004(m, eC, eA, eD, eB)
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
	cY = 16817493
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
	qG = Fn5168(m)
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
	qK = Fn1023(m, hs, cW, cX, cY, bd)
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
	qN = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = eF
	qO = *(*int32)(unsafe.Add(a, _consts[33]))
	eG = qO
	eH = aj + 12
	eI = qN
	goto ey
ez:
	eJ = 1
	m.StepsLeft = b - 1
	qQ = Fn5004(m, eI, eG, eJ, eH)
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
	c5 = 16813512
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
	rr = Fn5168(m)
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
	rv = Fn1023(m, hD, c3, c4, c5, bg)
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
	ry = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = eL
	rz = *(*int32)(unsafe.Add(a, _consts[33]))
	eM = rz
	eN = ak + 12
	eO = ry
	goto eM
eN:
	eP = 1
	m.StepsLeft = b - 1
	rB = Fn5004(m, eO, eM, eP, eN)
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
	db = 16817493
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
	sd = Fn5168(m)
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
	sh = Fn1023(m, hO, c9, da, db, bo)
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
	sk = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = eR
	sl = *(*int32)(unsafe.Add(a, _consts[33]))
	eS = sl
	eT = an + 12
	eU = sk
	goto e0
e1:
	eV = 1
	m.StepsLeft = b - 1
	sn = Fn5004(m, eU, eS, eV, eT)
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
	di = 16813512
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
	sY = Fn5168(m)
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
	s2 = Fn1023(m, hZ, dg, dh, di, br)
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
	s5 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = eX
	s6 = *(*int32)(unsafe.Add(a, _consts[33]))
	eY = s6
	eZ = ao + 12
	e0 = s5
	goto fe
ff:
	e1 = 1
	m.StepsLeft = b - 1
	s8 = Fn5004(m, e0, eY, e1, eZ)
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
	do = 16817493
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
	tJ = Fn5168(m)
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
	tN = Fn1023(m, ia, dm, dn, do, by)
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
	tQ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = e4
	tR = *(*int32)(unsafe.Add(a, _consts[33]))
	e5 = tR
	e6 = ar + 12
	e7 = tQ
	goto fs
ft:
	e8 = 1
	m.StepsLeft = b - 1
	tT = Fn5004(m, e7, e5, e8, e6)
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
	dt = 16813512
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
	uu = Fn5168(m)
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
	uy = Fn1023(m, ir, dr, ds, dt, bB)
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
	uB = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = fd
	uC = *(*int32)(unsafe.Add(a, _consts[33]))
	fe = uC
	ff = as + 12
	fg = uB
	goto fG
fH:
	fh = 1
	m.StepsLeft = b - 1
	uE = Fn5004(m, fg, fe, fh, ff)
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
func Fn3839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b8 = Fn3782(m, c, v)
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
	*(*int32)(unsafe.Add(a, uint32(K))) = 16819606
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
	ao = 16804314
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
	cG = Fn1903(m, T)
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
	cO = Fn1015(m, av, aw, at, as, V, ao, S)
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
	Fn3778(m, A, Y, w, X, Z)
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
	ag = 16813448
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
	dy = Fn5168(m)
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
	dC = Fn1023(m, bi, ae, af, ag, Q)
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
	dF = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = az
	dG = *(*int32)(unsafe.Add(a, _consts[33]))
	aA = dG
	aB = H + 12
	aC = dF
	goto aJ
aK:
	aD = 1
	m.StepsLeft = b - 1
	dI = Fn5004(m, aC, aA, aD, aB)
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
	dW = *(*int32)(unsafe.Add(a, _consts[52]))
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
	dZ = Fn4342(m, 16897136, 2)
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
	*(*int32)(unsafe.Add(a, _consts[52])) = I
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
	d5 = Fn2626(m, aj, 50, 28)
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
	ec = Fn2626(m, ak, 43, 36)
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
	ei = Fn2626(m, al, by, by)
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
	eo = Fn3675(m, aK, v, 2, g, bE)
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
func Fn4163(m *base.Module, l0 int32) int32 {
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
	i0 = Fn604(m, bz)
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
	i3 = *(*int32)(unsafe.Add(a, _consts[17]))
	if i3 <= fR {
		c4 = bA
		goto k
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(fR*12)+uint32(_consts[18])))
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
	ji = Fn3998(m, a9, x, 0, E)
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
	jl = Fn604(m, t)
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
	jq = *(*int32)(unsafe.Add(a, _consts[17]))
	if jq <= fV {
		aZ = c5
		goto l
	}
	jr = *(*int32)(unsafe.Add(a, uint32(fV*12)+uint32(_consts[18])))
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
	jx = Fn604(m, t)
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
	jA = *(*int32)(unsafe.Add(a, _consts[17]))
	if jA <= f1 {
		c7 = c6
		goto m
	}
	jB = *(*int32)(unsafe.Add(a, uint32(f1*12)+uint32(_consts[18])))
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
	jG = Fn3992(m, bH, bJ, bI)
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
	jN = Fn4059(m, t, bL)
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
	ks = Fn605(m, a2)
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
	kH = Fn626(m, e, aM)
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
	kP = Fn4018(m, e, y, gT, 0)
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
	k1 = Fn4018(m, e, bT, gW, 0)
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
	gZ = *(*int32)(unsafe.Add(a, _consts[53]))
	if gZ == 0 {
		goto d8
	}
	ds = gZ
d9:
	bk = ds
	a3 = base.B2i32(ds == u)
	goto ba
d8:
	g0 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[53])) = g0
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
	lp = Fn626(m, bl, g5)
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
	lv = Fn626(m, bW, dv)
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
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(lP)+uint32(_consts[54]))))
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
	l3 = Fn4018(m, e, b4, ao, 0)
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
	l8 = *(*int32)(unsafe.Add(a, _consts[5]))
	b5 = l8
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn1016(m, b5, 16841216, 0)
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
	md = *(*int32)(unsafe.Add(a, _consts[5]))
	b6 = md
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn1016(m, b6, 16904712, 0)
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
	mi = *(*int32)(unsafe.Add(a, _consts[5]))
	b7 = mi
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn1016(m, b7, 16784343, 0)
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
	mn = *(*int32)(unsafe.Add(a, _consts[6]))
	b8 = mn
	goto e5
e6:
	m.StepsLeft = b - 1
	Fn1016(m, b8, 16903506, 0)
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
	mt = *(*int32)(unsafe.Add(a, _consts[5]))
	cb = mt
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1016(m, cb, 16841239, 0)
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
	my = *(*int32)(unsafe.Add(a, _consts[5]))
	cc = my
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn1016(m, cc, 16841216, 0)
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
	mD = *(*int32)(unsafe.Add(a, _consts[5]))
	cd = mD
	goto by
bz:
	m.StepsLeft = b - 1
	Fn1016(m, cd, 16855782, 0)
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
	mI = *(*int32)(unsafe.Add(a, _consts[5]))
	ce = mI
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn1016(m, ce, 16841267, 0)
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
	mN = *(*int32)(unsafe.Add(a, _consts[5]))
	cf = mN
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn1016(m, cf, 16842648, 0)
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
	mS = *(*int32)(unsafe.Add(a, _consts[5]))
	cg = mS
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn1016(m, cg, 16832069, 0)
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
	mX = Fn4018(m, e, ch, hF, 0)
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
	m1 = Fn4018(m, bs, br, 2, 0)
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
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(m7)+uint32(_consts[54]))))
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
	na = Fn4018(m, ay, cx, hQ, 0)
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
	nf = *(*int32)(unsafe.Add(a, _consts[5]))
	cA = nf
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn1016(m, cA, 16855782, 0)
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
	nk = *(*int32)(unsafe.Add(a, _consts[5]))
	cB = nk
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn1016(m, cB, 16841017, 0)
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
	np = *(*int32)(unsafe.Add(a, _consts[5]))
	cC = np
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1016(m, cC, 16841017, 0)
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
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(nu)+uint32(_consts[54]))))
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
	nD = Fn4018(m, az, cI, aA, 0)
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
	nJ = *(*int32)(unsafe.Add(a, _consts[5]))
	cJ = nJ
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn1016(m, cJ, 16831276, 0)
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
	nO = *(*int32)(unsafe.Add(a, _consts[5]))
	cK = nO
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn1016(m, cK, 16841216, 0)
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
	nT = *(*int32)(unsafe.Add(a, _consts[5]))
	cL = nT
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn1016(m, cL, 16784343, 0)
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
	nY = *(*int32)(unsafe.Add(a, _consts[6]))
	cM = nY
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn1016(m, cM, 16903506, 0)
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
	n3 = *(*int32)(unsafe.Add(a, _consts[5]))
	cN = n3
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn1016(m, cN, 16835833, 0)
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
	n8 = *(*int32)(unsafe.Add(a, _consts[5]))
	cO = n8
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn1016(m, cO, 16856864, 0)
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
	oe = *(*int32)(unsafe.Add(a, _consts[55]))
	cX = oe
	goto dh
di:
	m.StepsLeft = b - 1
	Fn1016(m, cX, 16802747, a7)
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
	oj = *(*int32)(unsafe.Add(a, _consts[56]))
	cY = oj
	goto dn
do:
	m.StepsLeft = b - 1
	Fn1016(m, cY, 16790658, 0)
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
	oo = *(*int32)(unsafe.Add(a, _consts[5]))
	fD = oo
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn1016(m, fD, 16822209, 0)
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
func Fn4653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, kJ, kK, kL, kM, kN, ac, kO, kP, kQ, kR, kS, kT, kU, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, it, G, cn, h, as, iu, N int32
	var a4, al, a5, O, ed, H, a6, T, an, af, ap, k6, k7, k8, k9, la int32
	var lb, lc, i, ld, le, iv, bP, c, lf, iw, lg, lh, li, lj, lk, ll int32
	var lm, co, ln, lo, lp, lq, lr, ls, lt, lu, ix, lv, lw, iy, lx, ly int32
	var lz, lA, lB, lC, iz, lD, lE, lF, lG, lH, iA, lI, e, lJ, lK, cp int32
	var iB, lL, iC, lM, lN, lO, lP, lQ, iD, lR, lS, cq, iE, lT, cr, lU int32
	var lV, lW, lX, lY, lZ, l5, l6, iF, l7, l8, ee, l9, iG, ma, mb, ef int32
	var mc, md, me, mf, mg, mh, iH, mi, mj, mk, iI, iJ, ml, bQ, mm, mn int32
	var bR, mo, mp, iK, iL, iM, mq, mr, cs, ct, g, d, cu, f, ms, iN int32
	var eg, eh, mt, mu, mv, iO, ei, j, mw, bS, iP, mx, bT, iQ, my, cv int32
	var bU, mz, iR, mA, mB, k, mC, mD, ej, cw, aE, bV, ek, el, mE, cx int32
	var aF, K, ag, mF, mG, mH, F, mI, mJ, bW, mK, cy, bX, mL, mM, mN int32
	var J, mO, mP, aG, a7, mQ, aH, iS, iT, iU, em, iV, iW, cz, cA, Q int32
	var en, mR, mS, mT, U, mU, mV, iX, a8, cB, mW, aI, eo, mX, iY, iZ int32
	var mY, cC, cD, ep, eq, mZ, m0, m1, er, bY, i0, bZ, m2, cE, b0, m3 int32
	var m4, m5, ah, m6, m7, i1, a9, cF, m8, aJ, es, m9, i2, i3, na, cG int32
	var cH, et, eu, nb, nc, nd, ev, aq, i4, ew, ne, cI, aK, nf, ng, nh int32
	var ao, ni, nj, b1, nk, ex, aL, nl, b2, nm, aM, nn, ba, no, ey, cJ int32
	var cK, cL, cM, bb, np, nq, nr, aN, ns, bc, nt, nu, i5, cN, ez, i6 int32
	var i7, i8, i9, eA, eB, eC, eD, eE, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, nv, nw, c2, nx, ny, nz, b3, b4, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, nA, nB, c3, c4, nC int32
	var nD, nE, ja, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, nF, nG, c5, nH, nI, nJ, c6, jb, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, nK, nL, nM, c7, c8, nN, nO, nP, jc, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, nQ, nR, c9 int32
	var nS, nT, nU, jd, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, nV, nW, da, nX, nY, nZ, je, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, n0, n1, db, n2, n3 int32
	var n4, fQ, jf, fR, fS, fT, bq, fU, b5, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, n5, n6, dc, dd, n7, n8, n9, jg, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, oa, ob int32
	var de, oc, od, oe, gp, jh, gq, gr, gs, br, gt, b6, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, of, og, df, dg, oh, oi, oj, ji, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var gW, ok, ol, dh, om, on, oo, b7, bs, aO, aP, az, at, aQ, aw, aA int32
	var aR, aS, aT, aB, aU, aV, aW, aX, aY, aZ, op, jj, oq, or, os, ot int32
	var ou, jk, ov, ow, di, jl, ox, dj, oy, oz, oA, oB, oC, oD, oE, oF int32
	var jm, oG, oH, gX, oI, jn, oJ, oK, gY, oL, oM, oN, oO, oP, oQ, jo int32
	var oR, oS, oT, jp, oU, dk, oV, oW, oX, dl, oY, oZ, jq, jr, o0, dm int32
	var dn, o1, o2, o3, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, b8 int32
	var bE, b9, bF, bG, bH, bI, bJ, o4, js, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, gZ, dz, g0, dA, g1, dB, dC, dD, o5, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var hl, o6, dE, jt, ju, jv, jw, ar, ai, a0, av, aC, L, X, a1, I int32
	var P, a2, R, V, Y, W, Z, aa, ab, S, o7, ca, jx, dF, jy, hm int32
	var jz, aD, hn, ho, jA, a3, jB, cb, jC, hp, jD, cc, dG, dH, dI, dJ int32
	var hq, aj, ad, o8, dK, hr, dL, jE, jF, hs, jG, jH, dM, ht, au, o9 int32
	var cd, ce, pa, pb, pc, pd, pe, pf, hu, pg, ph, pi, dN, hv, dO, pj int32
	var pk, pl, pm, pn, po, pp, hw, pq, jI, pr, ps, dP, pt, jJ, pu, pv int32
	var jK, jL, pw, px, py, pz, pA, pB, hx, pC, pD, pE, jM, pF, hy, pG int32
	var jN, hz, hA, pH, jO, jP, jQ, hB, ax, pI, pJ, jR, dQ, ay, pK, dR int32
	var pL, pM, pN, pO, pP, pQ, jS, pR, pS, dS, hC, pT, pU, pV, pW, pX int32
	var pY, pZ, p0, jT, p1, p2, jU, p3, p4, p5, p6, p7, p8, p9, jV, qa int32
	var qb, qc, jW, qd, dT, qe, qf, qg, hD, qh, cf, qi, dU, qj, qk, ql int32
	var qm, qn, qo, jX, qp, qq, dV, hE, qr, qs, qt, qu, qv, qw, qx, qy int32
	var jY, qz, qA, jZ, qB, qC, qD, qE, qF, qG, qH, j0, qI, qJ, qK, j1 int32
	var qL, dW, qM, j2, qN, qO, qP, qQ, qR, hF, qS, qT, qU, dX, hG, j3 int32
	var qV, qW, qX, qY, qZ, q0, q1, j4, q2, q3, hH, q4, j5, q5, q6, j6 int32
	var q7, q8, q9, ra, rb, rc, rd, hI, re, rf, rg, j7, rh, j8, cg, ri int32
	var j9, hJ, bK, bL, bM, rj, rk, rl, rm, rn, ro, rp, rq, hK, rr, rs int32
	var rt, ru, rv, rw, rx, ry, ka, kb, rz, rA, rB, rC, rD, hL, rE, rF int32
	var rG, dY, hM, kc, rH, rI, rJ, rK, rL, rM, rN, kd, rO, rP, hN, rQ int32
	var ke, kf, rR, rS, kg, rT, rU, rV, rW, rX, rY, rZ, hO, r0, r1, r2 int32
	var kh, r3, ki, r4, r5, r6, r7, r8, r9, kj, sa, sb, sc, sd, se, kk int32
	var sf, bN, sg, kl, dZ, bO, sh, si, sj, km, sk, sl, ch, sm, kn, sn int32
	var so, sp, sq, sr, hP, ss, st, su, hQ, hR, ko, sv, sw, sx, sy, sz int32
	var sA, sB, hS, sC, sD, d0, d1, d2, sE, kp, sF, sG, kq, sH, d3, sI int32
	var hT, sJ, sK, kr, sL, ks, kt, sM, sN, sO, sP, sQ, sR, hU, sS, sT int32
	var sU, ku, sV, d4, sW, sX, sY, sZ, s0, s1, s2, s3, hV, s4, s5, s6 int32
	var s7, s8, s9, ta, tb, kv, tc, td, te, tf, tg, th, ti, kw, tj, tk int32
	var tl, tm, tn, to, tp, kx, hW, hX, hY, hZ, h0, tq, tr, d5, ts, tt int32
	var tu, h1, h2, h3, h4, h5, d6, h6, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih, ii, d7, tv, ky, ij, d8, ik, d9, il, ak, im, in, io, ea int32
	var ip, ci, iq, cj, ir, ck, cl, cm, is, tw, eb, tx, kz, ty, kA, kB int32
	var kC, kD, kE, kF, ec, tz, tA, tB, kG, kH, kI, tC, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E, tD int32
	var tE, tF, tG, tH, tI, ae, tJ, tK, tL int32
	var tM, tN, tO int64
	am = 0
	kJ = m.G1
	if kJ == 2 {
		goto E
	}
	it = l0
	G = l1
	cn = l2
	h = l3
	as = l4
	iu = am
	N = am
	a4 = am
	al = am
	a5 = am
	O = am
	ed = am
	H = am
	a6 = am
	T = am
	an = am
	af = am
	ap = am
F:
	k6 = m.G1
	if k6 == 2 {
		goto G
	}
	i = am
H:
	ld = m.G1
	if ld == 0 {
		goto I
	}
	bP = it
	c = iu
J:
	lf = m.G1
	iw = 0
	if base.B2i32(lf == iw)|base.B2i32(i == iw) != 0 {
		goto K
	}
	e = ed
L:
	lJ = m.G1
	lK = m.G1
	if lK != 0 {
		goto M
	}
	cp = base.B2i32(e == 2)
N:
	if cp != 0 {
		goto O
	}
	iB = 1
P:
	if iB != 0 {
		goto Q
	}
	kH = bP
	kI = c
R:
	tC = m.G1
	if tC == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 72
	kN = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(ac)))
	kP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kR = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	kT = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	kU = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	kV = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	kW = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	kX = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	kY = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	kZ = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	k0 = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	k1 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	k2 = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	k3 = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	k4 = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	it = kO
	G = k5
	cn = kP
	h = kQ
	as = kR
	iu = kS
	N = kT
	a4 = kU
	al = kV
	a5 = kW
	O = kX
	ed = kY
	H = k0
	a6 = kZ
	T = k1
	an = k2
	af = k3
	ap = k4
	goto F
a:
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = E
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH + 4
	tI = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(tI)))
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
	tJ = m.G2
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = tL + 72
	m.StepsLeft = b
	return 0
G:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	i = lc
	goto H
I:
	le = m.G0
	iv = le - 176
	m.G0 = iv
	bP = 2
	c = iv
	goto J
K:
	lg = m.G1
	if lg == 2 {
		goto T
	}
	co = cn
U:
	ln = m.G1
	lo = m.G1
	if lo == 2 {
		goto V
	}
	ix = 0
W:
	if base.B2i32(ln == 0)|base.B2i32(ix == 0) != 0 {
		goto X
	}
	iy = co
Y:
	lx = m.G1
	if lx == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lI = m.G1
	if lI == 1 {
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
		x = ed
		y = H
		z = a6
		A = T
		B = an
		C = af
		D = ap
		E = 0
		goto a
	}
	e = iA
	goto L
T:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	co = lm
	goto U
aa:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = 0
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	iz = 4
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + iz
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = co
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + iz
	iA = 0
	goto g
V:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 4
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	ix = lu
	goto W
X:
	m.StepsLeft = b - 1
	lv = Fn2847(m, co, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		goto aa
	}
	iy = lv
	goto Y
Z:
	iA = iy
	goto g
M:
	cp = cn
	goto N
O:
	iB = lJ
	goto P
Q:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(i == 1) != 0 {
		goto ab
	}
	bQ = bP
ac:
	mm = m.G1
	if mm == 0 {
		goto ad
	}
	bR = cp
ae:
	mo = m.G1
	if mo == 0 {
		goto af
	}
	ct = bQ
	g = bR
	d = a4
	cu = a5
	f = a6
ag:
	ms = m.G1
	if ms == 0 {
		goto ah
	}
	eh = ct
ai:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(i == 2) != 0 {
		goto aj
	}
	iO = cu
ak:
	ei = eh
	j = iO
h:
	mw = m.G1
	if mw == 0 {
		goto al
	}
	cv = ei
	bU = as
am:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(i == 3) != 0 {
		goto an
	}
	k = ap
ao:
	mC = m.G1
	if mC == 0 {
		goto ap
	}
	cx = cv
	aF = bU
	K = al
	ag = an
aq:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(i == 4) != 0 {
		goto ar
	}
	F = af
as:
	mI = m.G1
	if mI == 0 {
		goto at
	}
	cy = cx
	bX = aF
au:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(i == 5) != 0 {
		goto av
	}
	J = T
aw:
	mO = m.G1
	if mO == 0 {
		goto ax
	}
	cz = cy
	cA = bX
	Q = N
	en = O
ay:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(i == 6) != 0 {
		goto az
	}
	U = en
aA:
	mU = m.G1
	if mU == 0 {
		goto aB
	}
	a8 = cz
	cB = cA
aC:
	mW = m.G1
	if mW == 0 {
		goto aD
	}
	cC = a8
	cD = G
	ep = cB
	eq = H
aE:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(i == 7) != 0 {
		goto aF
	}
aG:
	m1 = m.G1
	if m1 == 0 {
		goto aH
	}
	er = cC
	bY = cD
	i0 = ep
	bZ = eq
aI:
	m2 = m.G1
	if m2 == 0 {
		goto aJ
	}
	cE = er
	b0 = i0
aK:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(i == 8) != 0 {
		goto aL
	}
	ah = ag
aM:
	m6 = m.G1
	if m6 == 0 {
		goto aN
	}
	a9 = cE
	cF = b0
aO:
	m8 = m.G1
	if m8 == 0 {
		goto aP
	}
	cG = a9
	cH = bY
	et = cF
	eu = bZ
aQ:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(i == 9) != 0 {
		goto aR
	}
aS:
	nd = m.G1
	if nd == 0 {
		goto aT
	}
	ev = cG
	aq = cH
	i4 = et
	ew = eu
aU:
	ne = m.G1
	if ne == 0 {
		goto aV
	}
	cI = ev
	aK = i4
aW:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(i == 10) != 0 {
		goto aX
	}
	ao = ew
aY:
	ni = m.G1
	if ni == 0 {
		goto aZ
	}
	cJ = cI
	cK = aK
	cL = Q
	cM = K
	bb = j
a0:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(i == 11) != 0 {
		goto a1
	}
	aN = cK
a2:
	ns = m.G1
	if ns == 0 {
		goto a3
	}
	eE = cJ
	cO = aq
	cP = g
	cQ = aN
	cR = cL
	cS = d
	cT = cM
	cU = bb
	cV = U
	cW = ao
	cX = f
	cY = J
	cZ = ah
	c0 = F
	c1 = k
i:
	nv = m.G1
	if nv == 0 {
		goto a4
	}
	c2 = eE
a5:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(i == 12) != 0 {
		goto a6
	}
a7:
	nz = m.G1
	if nz == 0 {
		goto a8
	}
	b3 = c2
	b4 = cO
	bd = cP
	be = cQ
	bf = cR
	bg = cS
	bh = cT
	bi = cU
	bj = cV
	bk = cW
	bl = cX
	bm = cY
	bn = cZ
	bo = c0
	bp = c1
c:
	nA = m.G1
	if nA == 0 {
		goto a9
	}
	c3 = b3
	c4 = b4
ba:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(i == 13) != 0 {
		goto bb
	}
bc:
	nE = m.G1
	if nE == 0 {
		goto bd
	}
	ja = c3
	eF = c4
	eG = bd
	eH = be
	eI = bf
	eJ = bg
	eK = bh
	eL = bi
	eM = bj
	eN = bk
	eO = bl
	eP = bm
	eQ = bn
	eR = bo
	eS = bp
be:
	nF = m.G1
	if nF == 0 {
		goto bf
	}
	c5 = ja
bg:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(i == 14) != 0 {
		goto bh
	}
bi:
	nJ = m.G1
	if nJ == 0 {
		goto bj
	}
	c6 = c5
	jb = eF
	eT = eG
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
bk:
	nK = m.G1
	if nK == 0 {
		goto bl
	}
	c7 = c6
	c8 = jb
bm:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(i == 15) != 0 {
		goto bn
	}
bo:
	nP = m.G1
	if nP == 0 {
		goto bp
	}
	jc = c7
	e6 = c8
	e7 = eT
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
bq:
	nQ = m.G1
	if nQ == 0 {
		goto br
	}
	c9 = jc
bs:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(i == 16) != 0 {
		goto bt
	}
bu:
	nU = m.G1
	if nU == 0 {
		goto bv
	}
	jd = c9
	fk = e6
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
bw:
	nV = m.G1
	if nV == 0 {
		goto bx
	}
	da = jd
by:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(i == 17) != 0 {
		goto bz
	}
bA:
	nZ = m.G1
	if nZ == 0 {
		goto bB
	}
	je = da
	fy = fk
	fz = fl
	fA = h
	fB = fm
	fC = c
	fD = i
	fE = fn
	fF = fo
	fG = fp
	fH = fq
	fI = fr
	fJ = e
	fK = fs
	fL = ft
	fM = fu
	fN = fv
	fO = fw
	fP = fx
bC:
	n0 = m.G1
	if n0 == 0 {
		goto bD
	}
	db = je
bE:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(fD == 18) != 0 {
		goto bF
	}
bG:
	n4 = m.G1
	if n4 == 0 {
		goto bH
	}
	fQ = db
	jf = fy
	fR = fz
	fS = fA
	fT = fB
	bq = fC
	fU = fD
	b5 = fE
	fV = fF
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
bI:
	n5 = m.G1
	if n5 == 0 {
		goto bJ
	}
	dc = fQ
	dd = jf
bK:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(fU == 19) != 0 {
		goto bL
	}
bM:
	n9 = m.G1
	if n9 == 0 {
		goto bN
	}
	jg = dc
	f6 = dd
	f7 = fR
	f8 = fS
	f9 = fT
	ga = bq
	gb = fU
	gc = b5
	gd = fV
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
bO:
	oa = m.G1
	if oa == 0 {
		goto bP
	}
	de = jg
bQ:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(gb == 20) != 0 {
		goto bR
	}
bS:
	oe = m.G1
	if oe == 0 {
		goto bT
	}
	gp = de
	jh = f6
	gq = f7
	gr = f8
	gs = f9
	br = ga
	gt = gb
	b6 = gc
	gu = gd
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
bU:
	of = m.G1
	if of == 0 {
		goto bV
	}
	df = gp
	dg = jh
bW:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(gt == 21) != 0 {
		goto bX
	}
bY:
	oj = m.G1
	if oj == 0 {
		goto bZ
	}
	ji = df
	gF = dg
	gG = gq
	gH = gr
	gI = gs
	gJ = br
	gK = gt
	gL = b6
	gM = gu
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
b0:
	ok = m.G1
	if ok == 0 {
		goto b1
	}
	dh = ji
b2:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(gK == 22) != 0 {
		goto b3
	}
b4:
	oo = m.G1
	if oo == 0 {
		goto b5
	}
	b7 = dh
	bs = gF
	aO = gG
	aP = gH
	az = gI
	at = gJ
	aQ = gK
	aw = gL
	aA = gM
	aR = gN
	aS = gO
	aT = gP
	aB = gQ
	aU = gR
	aV = gS
	aW = gT
	aX = gU
	aY = gV
	aZ = gW
e:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(aQ == 23) != 0 {
		goto b6
	}
	dk = b7
b7:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(aQ == 24) != 0 {
		goto b8
	}
	dl = dk
b9:
	oY = m.G1
	if oY == 0 {
		goto ca
	}
	dm = dl
	dn = bs
cb:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(aQ == 25) != 0 {
		goto cc
	}
cd:
	o3 = m.G1
	if o3 == 0 {
		goto ce
	}
	bt = dm
	bu = dn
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
	o4 = m.G1
	if o4 == 0 {
		goto cf
	}
	do = bt
	dp = bu
	dq = bv
	dr = bw
	ds = bx
	dt = by
	du = bz
	dv = bA
	dw = bB
	dx = bC
	dy = bD
	gZ = b8
	dz = bE
	g0 = b9
	dA = bF
	g1 = bG
	dB = bH
	dC = bI
	dD = bJ
j:
	o5 = m.G1
	if o5 == 0 {
		goto cg
	}
	g3 = do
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
	he = gZ
	hf = dz
	hg = g0
	hh = dA
	hi = g1
	hj = dB
	hk = dC
	hl = dD
k:
	o6 = m.G1
	if o6 == 0 {
		goto ch
	}
	jt = he
	ju = hg
	jv = hi
	jw = hk
ci:
	ar = g3
	ai = g4
	a0 = g5
	av = g6
	aC = g7
	L = g8
	X = g9
	a1 = ha
	I = hb
	P = hc
	a2 = hd
	R = jt
	V = hf
	Y = ju
	W = hh
	Z = jv
	aa = hj
	ab = jw
	S = hl
b:
	o7 = m.G1
	if o7 == 0 {
		goto cj
	}
	dI = ar
	dJ = a0
	hq = aC
	aj = a1
	ad = a2
ck:
	o8 = m.G1
	if o8 == 0 {
		goto cl
	}
	dM = dI
	ht = dJ
	au = hq
cm:
	o9 = m.G1
	if o9 == 0 {
		goto cn
	}
	cd = dM
	ce = ht
co:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(X == 26) != 0 {
		goto cp
	}
	hy = av
cq:
	pG = m.G1
	if pG == 0 {
		jQ = cd
		hB = ce
		ax = hy
		goto cr
	}
	jN = cd
	hz = ce
	hA = hy
cs:
	pH = m.G1
	if pH == 0 {
		goto ct
	}
	jP = jN
cu:
	jQ = jP
	hB = hz
	ax = hA
cr:
	pI = m.G1
	if pI == 0 {
		goto cv
	}
	dQ = jQ
	ay = hB
cw:
	pK = m.G1
	if pK == 0 {
		goto cx
	}
	dR = dQ
cy:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(X == 27) != 0 {
		goto cz
	}
	dT = dR
cA:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(X == 28) != 0 {
		goto cB
	}
	hD = dT
cC:
	qh = m.G1
	if qh == 0 {
		cg = hD
		goto cD
	}
	cf = hD
cE:
	qi = m.G1
	if qi == 0 {
		goto cF
	}
	dU = cf
cG:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(X == 29) != 0 {
		goto cH
	}
	dW = dU
cI:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(X == 30) != 0 {
		goto cJ
	}
	j8 = dW
cK:
	cg = j8
cD:
	ri = m.G1
	if ri == 0 {
		goto cL
	}
	hJ = cg
	bK = ay
	bL = ax
	bM = au
cM:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(X == 31) != 0 {
		goto cN
	}
	bN = hJ
cO:
	sg = m.G1
	if sg == 0 {
		goto cP
	}
	dZ = ai
	bO = L
cQ:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(X == 32) != 0 {
		goto cR
	}
	km = dZ
cS:
	sk = m.G1
	if sk == 0 {
		goto cT
	}
	ch = km
cU:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(X == 33) != 0 {
		goto cV
	}
	d4 = bN
cW:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(X == 34) != 0 {
		goto cX
	}
cY:
	tp = m.G1
	if tp == 0 {
		goto cZ
	}
	kx = d4
	hW = ch
	hX = bK
	hY = bL
	hZ = bM
	h0 = bO
c0:
	tq = m.G1
	if tq == 0 {
		goto c1
	}
	d5 = kx
c2:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(X == 35) != 0 {
		goto c3
	}
c4:
	tu = m.G1
	if tu == 0 {
		goto c5
	}
	h1 = d5
	h2 = hW
	h3 = hX
	h4 = hY
	h5 = hZ
	d6 = h0
	h6 = X
	h7 = aj
	h8 = I
	h9 = P
	ia = ad
	ib = R
	ic = V
	id = Y
	ie = W
	ig = Z
	ih = aa
	ii = ab
	d7 = S
l:
	tv = m.G1
	if tv == 0 {
		goto c6
	}
	ky = h9
c7:
	ij = h1
	d8 = h2
	ik = h3
	d9 = h4
	il = h5
	ak = d6
	im = h6
	in = h7
	io = h8
	ea = ky
	ip = ia
	ci = ib
	iq = ic
	cj = id
	ir = ie
	ck = ig
	cl = ih
	cm = ii
	is = d7
m:
	tw = m.G1
	if tw == 0 {
		goto c8
	}
	ec = ij
c9:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(im == 36) != 0 {
		goto da
	}
	kG = ec
db:
	kH = kG
	kI = ak
	goto R
ab:
	iC = 0
	lM = m.G1
	if lM == 2 {
		goto dc
	}
	cq = e
	iE = iC
dd:
	lT = m.G1
	if lT != 0 {
		goto de
	}
	cr = 0
df:
	lU = m.G1
	lV = m.G1
	if lV == 2 {
		goto dg
	}
	iF = iC
dh:
	if base.B2i32(lU == 0)|base.B2i32(iF == 0) != 0 {
		goto di
	}
	ee = cq
dj:
	l9 = m.G1
	if l9 == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iJ = 1
	ml = m.G1
	if ml == iJ {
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
		E = iJ
		goto a
	}
	bQ = iI
	goto ac
dl:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = 0
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = cq
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = cr
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 8
	iI = 0
	goto n
dc:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 8
	lQ = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = *(*int32)(unsafe.Add(a, uint32(iD)))
	lS = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	cq = lR
	iE = lS
	goto dd
de:
	cr = iE
	goto df
dg:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	iF = l6
	goto dh
di:
	m.StepsLeft = b - 1
	l7 = Fn604(m, cq)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		goto dl
	}
	ee = l7
	goto dj
dk:
	if ee < 0 {
		ef = cr
		goto o
	}
	iG = ee & 16777215
	ma = *(*int32)(unsafe.Add(a, _consts[17]))
	if ma <= iG {
		ef = cr
		goto o
	}
	mb = *(*int32)(unsafe.Add(a, uint32(iG*12)+uint32(_consts[18])))
	ef = mb
o:
	iI = ef
	goto n
ad:
	mn = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	bR = base.B2i32(mn != 1)
	goto ae
af:
	if bR != 0 {
		eE = bQ
		cO = G
		cP = bR
		cQ = as
		cR = N
		cS = a4
		cT = al
		cU = a5
		cV = O
		cW = H
		cX = a6
		cY = T
		cZ = an
		c0 = af
		c1 = ap
		goto i
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+71))))
	iK = mp & 1
	if iK != 0 {
		eE = iK
		cO = G
		cP = bR
		cQ = as
		cR = N
		cS = a4
		cT = al
		cU = a5
		cV = O
		cW = H
		cX = a6
		cY = T
		cZ = an
		c0 = af
		c1 = ap
		goto i
	}
	iL = e + 12
	iM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mq&32 != 0 {
		goto dm
	}
	cs = iL
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cs
	ct = base.B2i32(as == 2)
	g = iM
	d = iM + cs
	cu = -1
	f = cs
	goto ag
dm:
	mr = *(*int32)(unsafe.Add(a, uint32(iL)))
	cs = mr
	goto dn
ah:
	if ct != 0 {
		ei = ct
		j = cu
		goto h
	}
	iN = 0
	eg = base.B2i32(as&1 == iN)
	if eg != iN {
		eh = eg
		goto ai
	}
	ei = eg
	j = as >> 1
	goto h
aj:
	m.StepsLeft = b - 1
	mu = Fn2680(m, as)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		l = eh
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
	iO = mu
	goto ak
al:
	if uint32(f) < uint32(d) {
		goto do
	}
dp:
	cv = c + 172
	bU = c + 168
	goto am
do:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	iP = base.B2i32(bS == 32)
	if bS == 32 {
		b3 = bS
		b4 = G
		bd = g
		be = iP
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
	mx = base.B2i32(4294967290 < uint32(bS-14))
	if 4294967290 < uint32(bS-14) {
		b3 = mx
		b4 = G
		bd = g
		be = iP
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
	iQ = base.B2i32(bT == 32)
	if bT == 32 {
		b3 = bT
		b4 = G
		bd = g
		be = iQ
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
	my = base.B2i32(4294967291 <= uint32(bT-14))
	if 4294967291 <= uint32(bT-14) {
		b3 = my
		b4 = G
		bd = g
		be = iQ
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
	goto dp
an:
	iR = 1
	m.StepsLeft = b - 1
	mA = Fn371(m, f, g, cv, bU, 10, iR)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == iR {
		l = cv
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
	k = mA
	goto ao
ap:
	mD = base.B2i32(k == 2)
	if k == 2 {
		ja = mD
		eF = G
		eG = g
		eH = bU
		eI = N
		eJ = d
		eK = al
		eL = j
		eM = O
		eN = H
		eO = f
		eP = T
		eQ = an
		eR = af
		eS = k
		goto be
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cw = base.B2i32(uint32(ej) <= 3)
	if uint32(ej) <= 3 {
		c6 = ej
		jb = G
		eT = g
		eU = cw
		eV = N
		eW = d
		eX = al
		eY = j
		eZ = O
		e0 = H
		e1 = f
		e2 = T
		e3 = an
		e4 = af
		e5 = k
		goto bk
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aE == d {
		goto dq
	}
	ek = 2
	el = -1
	if d-aE <= 0 {
		g3 = aE
		g4 = G
		g5 = g
		g6 = h
		g7 = cw
		g8 = c
		g9 = i
		ha = N
		hb = d
		hc = ek
		hd = j
		he = O
		hf = e
		hg = H
		hh = f
		hi = T
		hj = el
		hk = af
		hl = k
		goto k
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if mE != 45 {
		g3 = aE
		g4 = G
		g5 = g
		g6 = h
		g7 = cw
		g8 = c
		g9 = i
		ha = N
		hb = d
		hc = ek
		hd = j
		he = O
		hf = e
		hg = H
		hh = f
		hi = T
		hj = el
		hk = af
		hl = k
		goto k
	}
	cx = aE + 1
	aF = c + 172
	K = ek
	ag = el
	goto aq
dq:
	bV = -1
	h1 = aE
	h2 = G
	h3 = g
	h4 = h
	h5 = cw
	d6 = c
	h6 = i
	h7 = N
	h8 = d
	h9 = al
	ia = j
	ib = bV
	ic = e
	id = bV
	ie = f
	ig = bV
	ih = bV
	ii = bV
	d7 = k
	goto l
ar:
	m.StepsLeft = b - 1
	mG = Fn4654(m, cx, d, aF, 16816440)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		l = cx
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
	F = mG
	goto as
at:
	mJ = base.B2i32(16 <= uint32(F))
	if 16 <= uint32(F) {
		jc = mJ
		e6 = G
		e7 = g
		e8 = aF
		e9 = N
		fa = d
		fb = K
		fc = j
		fd = O
		fe = H
		ff = f
		fg = T
		fh = ag
		fi = F
		fj = k
		goto bq
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if d-bW <= 0 {
		do = bW
		dp = G
		dq = g
		dr = h
		ds = aF
		dt = c
		du = i
		dv = N
		dw = d
		dx = K
		dy = j
		gZ = O
		dz = e
		g0 = H
		dA = f
		g1 = T
		dB = ag
		dC = F
		dD = k
		goto j
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if mK != 45 {
		do = bW
		dp = G
		dq = g
		dr = h
		ds = aF
		dt = c
		du = i
		dv = N
		dw = d
		dx = K
		dy = j
		gZ = O
		dz = e
		g0 = H
		dA = f
		g1 = T
		dB = ag
		dC = F
		dD = k
		goto j
	}
	cy = bW + 1
	bX = c + 172
	goto au
av:
	m.StepsLeft = b - 1
	mM = Fn4654(m, cy, d, bX, 16779378)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		l = cy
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
	J = mM
	goto aw
ax:
	mP = base.B2i32(32 <= uint32(J))
	if 32 <= uint32(J) {
		jd = mP
		fk = G
		fl = g
		fm = bX
		fn = N
		fo = d
		fp = K
		fq = j
		fr = O
		fs = H
		ft = f
		fu = J
		fv = ag
		fw = F
		fx = k
		goto bw
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+172))
	a7 = d - aG
	mQ = base.B2i32(a7 <= 0)
	if a7 <= 0 {
		bt = aG
		bu = G
		bv = g
		bw = h
		bx = a7
		by = c
		bz = i
		bA = mQ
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
	iS = base.B2i32(aH == 84)
	if iS == 0 {
		goto dr
	}
	iU = iS
ds:
	if a7 == 1 {
		bt = aG
		bu = G
		bv = g
		bw = h
		bx = a7
		by = c
		bz = i
		bA = iU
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
	em = aG + 1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	iW = base.B2i32(uint32((iV-58)&255) < 246)
	if uint32((iV-58)&255) < 246 {
		bt = aG
		bu = G
		bv = g
		bw = h
		bx = iW
		by = c
		bz = i
		bA = em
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
	cz = c + 172
	cA = iW
	Q = em
	en = aH
	goto ay
dr:
	iT = base.B2i32(aH != 32)
	if aH != 32 {
		bt = aG
		bu = G
		bv = g
		bw = h
		bx = a7
		by = c
		bz = i
		bA = iT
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
	iU = iT
	goto ds
az:
	m.StepsLeft = b - 1
	mS = Fn4654(m, Q, d, cz, 16804894)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		l = cz
		n = G
		o = g
		p = h
		q = cA
		r = c
		s = Q
		t = d
		u = K
		v = j
		w = en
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
	U = mS
	goto aA
aB:
	mV = base.B2i32(32 <= uint32(U))
	if 32 <= uint32(U) {
		je = mV
		fy = G
		fz = g
		fA = h
		fB = cA
		fC = c
		fD = i
		fE = Q
		fF = d
		fG = K
		fH = j
		fI = U
		fJ = e
		fK = H
		fL = f
		fM = J
		fN = ag
		fO = F
		fP = k
		goto bC
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+172))
	a8 = iX
	cB = base.B2i32(d-iX <= 0)
	goto aC
aD:
	if cB == 0 {
		goto dt
	}
	iY = cB
	iZ = H
du:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a8 - Q + 1
	mY = *(*int32)(unsafe.Add(a, _consts[6]))
	cC = mY
	cD = c + 48
	ep = iY
	eq = iZ
	goto aE
dt:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	eo = base.B2i32(aI == 58)
	if aI == 58 {
		er = a8
		bY = G
		i0 = aI
		bZ = eo
		goto aI
	}
	mX = base.B2i32(aI == 46)
	if aI == 46 {
		fQ = a8
		jf = mX
		fR = g
		fS = h
		fT = aI
		bq = c
		fU = i
		b5 = Q
		fV = d
		fW = K
		fX = j
		fY = U
		fZ = e
		f0 = eo
		f1 = f
		f2 = J
		f3 = ag
		f4 = F
		f5 = k
		goto bI
	}
	iY = aI
	iZ = eo
	goto du
aF:
	m.StepsLeft = b - 1
	Fn1016(m, cC, 16799723, cD)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		l = cC
		n = cD
		o = g
		p = h
		q = ep
		r = c
		s = Q
		t = d
		u = K
		v = j
		w = U
		x = e
		y = eq
		z = f
		A = J
		B = ag
		C = F
		D = k
		E = 7
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	cE = er + 1
	b0 = c + 172
	goto aK
aL:
	m.StepsLeft = b - 1
	m4 = Fn4654(m, cE, d, b0, 16820202)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		l = cE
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
	ah = m4
	goto aM
aN:
	m7 = base.B2i32(64 <= uint32(ah))
	if 64 <= uint32(ah) {
		jg = m7
		f6 = bY
		f7 = g
		f8 = h
		f9 = b0
		ga = c
		gb = i
		gc = Q
		gd = d
		ge = K
		gf = j
		gg = U
		gh = e
		gi = bZ
		gj = f
		gk = J
		gl = ah
		gm = F
		gn = k
		goto bO
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	a9 = i1
	cF = base.B2i32(d-i1 <= 0)
	goto aO
aP:
	if cF == 0 {
		goto dv
	}
	i2 = cF
	i3 = bZ
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a9 - Q + 1
	na = *(*int32)(unsafe.Add(a, _consts[6]))
	cG = na
	cH = c + 80
	et = i2
	eu = i3
	goto aQ
dv:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	es = base.B2i32(aJ == 58)
	if aJ == 58 {
		ev = a9
		aq = bY
		i4 = aJ
		ew = es
		goto aU
	}
	m9 = base.B2i32(aJ == 46)
	if aJ == 46 {
		gp = a9
		jh = m9
		gq = g
		gr = h
		gs = aJ
		br = c
		gt = i
		b6 = Q
		gu = d
		gv = K
		gw = j
		gx = U
		gy = e
		gz = es
		gA = f
		gB = J
		gC = ah
		gD = F
		gE = k
		goto bU
	}
	i2 = aJ
	i3 = es
	goto dw
aR:
	m.StepsLeft = b - 1
	Fn1016(m, cG, 16799746, cH)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		l = cG
		n = cH
		o = g
		p = h
		q = et
		r = c
		s = Q
		t = d
		u = K
		v = j
		w = U
		x = e
		y = eu
		z = f
		A = J
		B = ah
		C = F
		D = k
		E = 9
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	cI = ev + 1
	aK = c + 172
	goto aW
aX:
	m.StepsLeft = b - 1
	ng = Fn4654(m, cI, d, aK, 16864031)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		l = cI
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
		y = ew
		z = f
		A = J
		B = ah
		C = F
		D = k
		E = 10
		goto a
	}
	ao = ng
	goto aY
aZ:
	nj = base.B2i32(64 <= uint32(ao))
	if 64 <= uint32(ao) {
		ji = nj
		gF = aq
		gG = g
		gH = h
		gI = aK
		gJ = c
		gK = i
		gL = Q
		gM = d
		gN = K
		gO = j
		gP = U
		gQ = e
		gR = ao
		gS = f
		gT = J
		gU = ah
		gV = F
		gW = k
		goto b0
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
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if nk != 46 {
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
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ex
	aL = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aL
	nl = base.B2i32(j == ex)
	if j == ex {
		b7 = nl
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
	nm = base.B2i32(b2 <= 0)
	if b2 <= 0 {
		b7 = nm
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
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(aM+aL))))
	if uint32((nn-58)&255) < 246 {
		goto dy
	}
	ba = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ba
	if uint32(j) <= uint32(ba) {
		ey = ba
		goto p
	}
	if ba < b2 {
		aM = ba
		goto dx
	}
	ey = ba
p:
	cJ = ey
	cK = aL
	cL = c + 172
	cM = 2
	bb = c + 168
	goto a0
dy:
	no = base.B2i32(aM == 0)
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
		aS = no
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
	ey = aM
	goto p
a1:
	m.StepsLeft = b - 1
	nq = Fn371(m, cK, cJ, cL, bb, 10, 0)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		l = cJ
		n = aq
		o = g
		p = h
		q = cK
		r = c
		s = cL
		t = d
		u = cM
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
	aN = nq
	goto a2
a3:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	nt = base.B2i32(aN == 2)
	if aN == 2 {
		ar = bc
		ai = aq
		a0 = g
		av = h
		aC = aN
		L = c
		X = i
		a1 = nt
		I = d
		P = cM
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
	nu = base.B2i32(uint32(d) <= uint32(bc))
	if uint32(d) <= uint32(bc) {
		eB = bc
		eC = g
		eD = nu
		goto q
	}
	i5 = g + f
	cN = bc
	ez = i5 - bc
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	i7 = base.B2i32(uint32(i6-58) < 4294967286)
	if uint32(i6-58) < 4294967286 {
		eB = cN
		eC = ez
		eD = i7
		goto q
	}
	i8 = 1
	i9 = cN + i8
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = i9
	eA = ez - i8
	if eA != 0 {
		cN = i9
		ez = eA
		goto dz
	}
	eB = i5
	eC = eA
	eD = i7
q:
	ar = eB
	ai = aq
	a0 = eC
	av = h
	aC = aN
	L = c
	X = i
	a1 = eD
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
a4:
	nw = *(*int32)(unsafe.Add(a, _consts[6]))
	c2 = nw
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1016(m, c2, 16832541, 0)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		l = c2
		n = cO
		o = cP
		p = h
		q = cQ
		r = c
		s = cR
		t = cS
		u = cT
		v = cU
		w = cV
		x = e
		y = cW
		z = cX
		A = cY
		B = cZ
		C = c0
		D = c1
		E = 12
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = e
	nB = *(*int32)(unsafe.Add(a, _consts[6]))
	c3 = nB
	c4 = c + 128
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1016(m, c3, 16921256, c4)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		l = c3
		n = c4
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
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	nG = *(*int32)(unsafe.Add(a, _consts[6]))
	c5 = nG
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn1016(m, c5, 16921256, c)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		l = c5
		n = eF
		o = eG
		p = h
		q = eH
		r = c
		s = eI
		t = eJ
		u = eK
		v = eL
		w = eM
		x = e
		y = eN
		z = eO
		A = eP
		B = eQ
		C = eR
		D = eS
		E = 14
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c6
	nL = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nL - c6
	nM = *(*int32)(unsafe.Add(a, _consts[6]))
	c7 = nM
	c8 = c + 16
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1016(m, c7, 16799804, c8)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		l = c7
		n = c8
		o = eT
		p = h
		q = eU
		r = c
		s = eV
		t = eW
		u = eX
		v = eY
		w = eZ
		x = e
		y = e0
		z = e1
		A = e2
		B = e3
		C = e4
		D = e5
		E = 15
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	nR = *(*int32)(unsafe.Add(a, _consts[6]))
	c9 = nR
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn1016(m, c9, 16847225, 0)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		l = c9
		n = e6
		o = e7
		p = h
		q = e8
		r = c
		s = e9
		t = fa
		u = fb
		v = fc
		w = fd
		x = e
		y = fe
		z = ff
		A = fg
		B = fh
		C = fi
		D = fj
		E = 16
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	nW = *(*int32)(unsafe.Add(a, _consts[6]))
	da = nW
	goto by
bz:
	m.StepsLeft = b - 1
	Fn1016(m, da, 16847045, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		l = da
		n = fk
		o = fl
		p = h
		q = fm
		r = c
		s = fn
		t = fo
		u = fp
		v = fq
		w = fr
		x = e
		y = fs
		z = ft
		A = fu
		B = fv
		C = fw
		D = fx
		E = 17
		goto a
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	n1 = *(*int32)(unsafe.Add(a, _consts[6]))
	db = n1
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn1016(m, db, 16847207, 0)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		l = db
		n = fy
		o = fz
		p = fA
		q = fB
		r = fC
		s = fE
		t = fF
		u = fG
		v = fH
		w = fI
		x = fJ
		y = fK
		z = fL
		A = fM
		B = fN
		C = fO
		D = fP
		E = 18
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(bq)+68)) = b5
	*(*int32)(unsafe.Add(a, uint32(bq)+64)) = fQ - b5 + 1
	n6 = *(*int32)(unsafe.Add(a, _consts[6]))
	dc = n6
	dd = bq - -64
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn1016(m, dc, 16799901, dd)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		l = dc
		n = dd
		o = fR
		p = fS
		q = fT
		r = bq
		s = b5
		t = fV
		u = fW
		v = fX
		w = fY
		x = fZ
		y = f0
		z = f1
		A = f2
		B = f3
		C = f4
		D = f5
		E = 19
		goto a
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	ob = *(*int32)(unsafe.Add(a, _consts[6]))
	de = ob
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn1016(m, de, 16847242, 0)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		l = de
		n = f6
		o = f7
		p = f8
		q = f9
		r = ga
		s = gc
		t = gd
		u = ge
		v = gf
		w = gg
		x = gh
		y = gi
		z = gj
		A = gk
		B = gl
		C = gm
		D = gn
		E = 20
		goto a
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(br)+100)) = b6
	*(*int32)(unsafe.Add(a, uint32(br)+96)) = gp - b6 + 1
	og = *(*int32)(unsafe.Add(a, _consts[6]))
	df = og
	dg = br + 96
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn1016(m, df, 16799938, dg)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		l = df
		n = dg
		o = gq
		p = gr
		q = gs
		r = br
		s = b6
		t = gu
		u = gv
		v = gw
		w = gx
		x = gy
		y = gz
		z = gA
		A = gB
		B = gC
		C = gD
		D = gE
		E = 21
		goto a
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	ol = *(*int32)(unsafe.Add(a, _consts[6]))
	dh = ol
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn1016(m, dh, 16847305, 0)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		l = dh
		n = gF
		o = gG
		p = gH
		q = gI
		r = gJ
		s = gL
		t = gM
		u = gN
		v = gO
		w = gP
		x = gQ
		y = gR
		z = gS
		A = gT
		B = gU
		C = gV
		D = gW
		E = 22
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	jj = 0
	oq = m.G1
	if oq == 2 {
		goto dA
	}
	di = aB
	jl = jj
dB:
	ox = m.G1
	if ox != 0 {
		goto dC
	}
	dj = 0
dD:
	oy = m.G1
	oz = m.G1
	if oz == 2 {
		goto dE
	}
	jm = jj
dF:
	if base.B2i32(oy == 0)|base.B2i32(jm == 0) != 0 {
		goto dG
	}
	gX = di
dH:
	oI = m.G1
	if oI == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	oU = m.G1
	if oU == 1 {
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
	dk = jp
	goto b7
dJ:
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = 0
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 4
	oQ = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = di
	*(*int32)(unsafe.Add(a, uint32(jo)+4)) = dj
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT + 8
	jp = 0
	goto r
dA:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 8
	ou = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(jk)))
	ow = *(*int32)(unsafe.Add(a, uint32(jk)+4))
	di = ov
	jl = ow
	goto dB
dC:
	dj = jl
	goto dD
dE:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	jm = oF
	goto dF
dG:
	m.StepsLeft = b - 1
	oG = Fn604(m, di)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		goto dJ
	}
	gX = oG
	goto dH
dI:
	if gX < 0 {
		gY = dj
		goto s
	}
	jn = gX & 16777215
	oJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if oJ <= jn {
		gY = dj
		goto s
	}
	oK = *(*int32)(unsafe.Add(a, uint32(jn*12)+uint32(_consts[18])))
	gY = oK
s:
	jp = gY
	goto r
b8:
	m.StepsLeft = b - 1
	oW = Fn637(m, az, aA, dk)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		l = dk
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
	dl = oW
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(at)+116)) = aw
	oZ = *(*int32)(unsafe.Add(a, uint32(at)+172))
	jq = 0
	if jq < dl {
		goto dK
	}
	jr = jq
dL:
	*(*int32)(unsafe.Add(a, uint32(at)+112)) = oZ + (jr - aw)
	o0 = *(*int32)(unsafe.Add(a, _consts[6]))
	dm = o0
	dn = at + 112
	goto cb
dK:
	jr = dl
	goto dL
cc:
	m.StepsLeft = b - 1
	Fn1016(m, dm, 16799769, dn)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		l = dm
		n = dn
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
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	js = -1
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
	R = js
	V = bE
	Y = js
	W = bF
	Z = bG
	aa = bH
	ab = bI
	S = bJ
	goto b
cg:
	g2 = -1
	ar = do
	ai = dp
	a0 = dq
	av = dr
	aC = ds
	L = dt
	X = du
	a1 = dv
	I = dw
	P = dx
	a2 = dy
	R = g2
	V = dz
	Y = g2
	W = dA
	Z = g2
	aa = dB
	ab = dC
	S = dD
	goto b
ch:
	dE = -1
	jt = dE
	ju = dE
	jv = dE
	jw = dE
	goto ci
cj:
	if uint32(I) <= uint32(ar) {
		aD = ar
		hn = aC
		ho = ar
		goto t
	}
	ca = ar
	jx = I - ar
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	if dF == 32 {
		goto u
	}
	if 4294967291 <= uint32(dF-14) {
		goto u
	}
	aD = ca
	hn = dF
	ho = ca
t:
	if uint32(I) <= uint32(aD) {
		goto dN
	}
	jA = I - aD
	a3 = aD
	jB = jA
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	if cb == 32 {
		goto dP
	}
	if 4294967290 < uint32(cb-14) {
		goto dQ
	}
	jC = 1
	hp = a3 + jC
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hp
	jD = jB - jC
	if jD != 0 {
		a3 = hp
		jB = jD
		goto dO
	}
	cc = hp
	dG = cb
	dH = jA + aD
f:
	dI = cc
	dJ = base.B2i32(uint32(I) <= uint32(cc))
	hq = dG
	aj = dH
	ad = ho
	goto ck
dR:
	aD = hm
	hn = dF
	ho = I
	goto t
u:
	jy = 1
	hm = ca + jy
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hm
	jz = jx - jy
	if jz != 0 {
		ca = hm
		jx = jz
		goto dM
	}
	goto dR
dN:
	cc = aD
	dG = hn
	dH = aD
	goto f
dP:
	cc = a3
	dG = cb
	dH = a3
	goto f
dQ:
	cc = a3
	dG = cb
	dH = a3
	goto f
cl:
	if dJ == 0 {
		goto dS
	}
	jG = dJ
	jH = hq
dT:
	dM = base.B2i32(uint32(aj) <= uint32(ad))
	ht = jG
	au = jH
	goto cm
dS:
	dK = dI
	hr = I - dI
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	if base.B2i32(dL != 32)&base.B2i32(uint32(dL-14) < 4294967291) != 0 {
		hJ = dK
		bK = hr
		bL = av
		bM = dL
		goto cM
	}
	jE = 1
	jF = dK + jE
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = jF
	hs = hr - jE
	if hs != 0 {
		dK = jF
		hr = hs
		goto dU
	}
	jG = hs
	jH = dL
	goto dT
cn:
	if dM != 0 {
		jN = dM
		hz = ht
		hA = av
		goto cs
	}
	cd = ad - W
	ce = aj - ad
	goto co
cp:
	pb = m.G1
	if pb == 2 {
		goto dV
	}
	dN = V
	hv = cd
	dO = ce
dW:
	pj = m.G1
	if pj == 2 {
		goto dX
	}
	hw = 0
dY:
	pq = m.G1
	jI = 0
	if base.B2i32(pq == jI)|base.B2i32(hw == jI) != 0 {
		goto dZ
	}
	dP = dO
d0:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(hw == 1) != 0 {
		goto d1
	}
d2:
	pv = m.G1
	if pv == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pF = m.G1
	if pF == 1 {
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
	hy = jM
	goto cq
dV:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 12
	pf = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(pf)))
	pg = *(*int32)(unsafe.Add(a, uint32(hu)))
	ph = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	dN = pg
	hv = ph
	dO = pi
	goto dW
w:
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(px))) = jL
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + 4
	pB = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = dN
	*(*int32)(unsafe.Add(a, uint32(hx)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(hx)+8)) = jK
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 12
	jM = 0
	goto v
dX:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 4
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	hw = pp
	goto dY
dZ:
	m.StepsLeft = b - 1
	pr = Fn4066(m, dN, hv, dO)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		jK = dO
		jL = 0
		goto w
	}
	dP = pr
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn4052(m, dP, dN)
	a = m.M
	b = m.StepsLeft
	jJ = 1
	pu = m.G1
	if pu == jJ {
		jK = dP
		jL = jJ
		goto w
	}
	goto d2
d3:
	jM = dP
	goto v
ct:
	jO = base.B2i32(R == -1)
	if R == -1 {
		kx = jO
		hW = ai
		hX = hz
		hY = hA
		hZ = au
		h0 = L
		goto c0
	}
	jP = jO
	goto cu
cv:
	pJ = base.B2i32(P == 2)
	if P == 2 {
		h1 = pJ
		h2 = ai
		h3 = hB
		h4 = ax
		h5 = au
		d6 = L
		h6 = X
		h7 = aj
		h8 = I
		h9 = P
		ia = ad
		ib = R
		ic = V
		id = Y
		ie = W
		ig = Z
		ih = aa
		ii = ab
		d7 = S
		goto l
	}
	jR = *(*int32)(unsafe.Add(a, uint32(L)+168))
	dQ = jR
	ay = base.B2i32(8 < uint32(jR))
	goto cw
cx:
	if ay != 0 {
		cf = dQ
		goto cE
	}
	dR = 9 - dQ
	goto cy
cz:
	pM = m.G1
	if pM == 2 {
		goto d4
	}
	dS = 10
	hC = dR
d5:
	pT = m.G1
	pU = m.G1
	if pU == 2 {
		goto d6
	}
	jT = 0
d7:
	if base.B2i32(pT == 0)|base.B2i32(jT == 0) != 0 {
		goto d8
	}
	jU = dS
d9:
	p3 = m.G1
	if p3 == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qd = m.G1
	if qd == 1 {
		l = dR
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
	dT = jW
	goto cA
d4:
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP - 8
	pQ = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(pQ)))
	pR = *(*int32)(unsafe.Add(a, uint32(jS)))
	pS = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	dS = pR
	hC = pS
	goto d5
eb:
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = 0
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 4
	p9 = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = dS
	*(*int32)(unsafe.Add(a, uint32(jV)+4)) = hC
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc + 8
	jW = 0
	goto x
d6:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 4
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	jT = p0
	goto d7
d8:
	m.StepsLeft = b - 1
	p1 = Fn2665(m, dS, hC)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		goto eb
	}
	jU = p1
	goto d9
ea:
	jW = jU
	goto x
cB:
	m.StepsLeft = b - 1
	qf = Fn2669(m, P, dT)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		l = dT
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
	hD = qf
	goto cC
cF:
	if cf != 9 {
		dU = cf - 9
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	ij = cf
	d8 = ai
	ik = ay
	d9 = ax
	il = au
	ak = L
	im = X
	in = aj
	io = I
	ea = P
	ip = ad
	ci = R
	iq = V
	cj = Y
	ir = W
	ck = Z
	cl = aa
	cm = ab
	is = S
	goto m
cH:
	qk = m.G1
	if qk == 2 {
		goto ec
	}
	dV = 10
	hE = dU
ed:
	qr = m.G1
	qs = m.G1
	if qs == 2 {
		goto ee
	}
	jY = 0
ef:
	if base.B2i32(qr == 0)|base.B2i32(jY == 0) != 0 {
		goto eg
	}
	jZ = dV
eh:
	qB = m.G1
	if qB == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	qL = m.G1
	if qL == 1 {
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
		E = 29
		goto a
	}
	dW = j1
	goto cI
ec:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 8
	qo = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(qo)))
	qp = *(*int32)(unsafe.Add(a, uint32(jX)))
	qq = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	dV = qp
	hE = qq
	goto ed
ej:
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = 0
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 4
	qH = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = dV
	*(*int32)(unsafe.Add(a, uint32(j0)+4)) = hE
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 8
	j1 = 0
	goto y
ee:
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv - 4
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	jY = qy
	goto ef
eg:
	m.StepsLeft = b - 1
	qz = Fn2665(m, dV, hE)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		goto ej
	}
	jZ = qz
	goto eh
ei:
	j1 = jZ
	goto y
cJ:
	j2 = 0
	qN = m.G1
	if qN == 2 {
		goto ek
	}
	dX = P
	hG = dW
	j3 = j2
el:
	qV = m.G1
	if qV == 2 {
		goto em
	}
	j4 = j2
en:
	q2 = m.G1
	if q2 == 0 {
		goto eo
	}
	hH = j3
ep:
	q4 = m.G1
	j5 = 0
	if base.B2i32(q4 == j5)|base.B2i32(j4 == j5) != 0 {
		goto eq
	}
	j6 = dX
er:
	q7 = m.G1
	if q7 == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	rh = m.G1
	if rh == 1 {
		l = dW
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
	j8 = j7
	goto cK
ek:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 12
	qR = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(qR)))
	qS = *(*int32)(unsafe.Add(a, uint32(hF)))
	qT = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	dX = qS
	hG = qT
	j3 = qU
	goto el
et:
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = 0
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc + 4
	rd = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = dX
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(hI)+8)) = hH
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 12
	j7 = 0
	goto z
em:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 4
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	j4 = q1
	goto en
eo:
	q3 = *(*int32)(unsafe.Add(a, _consts[57]))
	hH = q3
	goto ep
eq:
	m.StepsLeft = b - 1
	q5 = Fn3315(m, hH, dX, hG)
	a = m.M
	b = m.StepsLeft
	q6 = m.G1
	if q6 == 1 {
		goto et
	}
	j6 = q5
	goto er
es:
	j7 = j6
	goto z
cL:
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	if cg == 2 {
		goto eu
	}
	j9 = cg
ev:
	ij = cg
	d8 = ai
	ik = ay
	d9 = ax
	il = au
	ak = L
	im = X
	in = aj
	io = I
	ea = j9
	ip = ad
	ci = R
	iq = V
	cj = Y
	ir = W
	ck = Z
	cl = aa
	cm = ab
	is = S
	goto m
eu:
	j9 = 1
	goto ev
cN:
	rk = m.G1
	if rk == 2 {
		goto ew
	}
	hK = 0
ex:
	rr = m.G1
	rs = m.G1
	if rs == 2 {
		goto ey
	}
	ka = 0
ez:
	if base.B2i32(rr == 0)|base.B2i32(ka == 0) != 0 {
		goto eA
	}
	ki = hK
eB:
	r4 = m.G1
	if r4 == 0 {
		kk = ki
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	sf = m.G1
	if sf == 1 {
		l = hJ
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
	bN = kk
	goto cO
ew:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 4
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	hK = rq
	goto ex
eC:
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = 0
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	kj = 4
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + kj
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = hK
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se + kj
	kk = 0
	goto A
ey:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 4
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	ka = ry
	goto ez
eA:
	kb = 0
	rz = m.G1
	if rz == 2 {
		goto eD
	}
	dY = 16915820
	hM = 16
	kc = kb
eE:
	rH = m.G1
	if rH == 2 {
		goto eF
	}
	kd = kb
eG:
	rO = m.G1
	if rO == 0 {
		goto eH
	}
	hN = kc
eI:
	rQ = m.G1
	ke = 0
	if base.B2i32(rQ == ke)|base.B2i32(kd == ke) != 0 {
		goto eJ
	}
	kg = dY
eK:
	rT = m.G1
	if rT == 0 {
		goto eL
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	r3 = m.G1
	if r3 == 1 {
		goto eC
	}
	ki = kh
	goto eB
eD:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 12
	rD = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(rD)))
	rE = *(*int32)(unsafe.Add(a, uint32(hL)))
	rF = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	dY = rE
	hM = rF
	kc = rG
	goto eE
eM:
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = kf
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY + 4
	rZ = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = dY
	*(*int32)(unsafe.Add(a, uint32(hO)+4)) = hM
	*(*int32)(unsafe.Add(a, uint32(hO)+8)) = hN
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 + 12
	kh = 0
	goto B
eF:
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK - 4
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	kd = rN
	goto eG
eH:
	rP = *(*int32)(unsafe.Add(a, _consts[9]))
	hN = rP
	goto eI
eJ:
	kf = 0
	m.StepsLeft = b - 1
	rR = Fn4007(m, hN, dY, hM, kf)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		goto eM
	}
	kg = rR
	goto eK
eL:
	kh = kg
	goto B
cP:
	kl = *(*int32)(unsafe.Add(a, uint32(L)+172))
	dZ = I - kl
	bO = kl
	goto cQ
cR:
	m.StepsLeft = b - 1
	si = Fn4020(m, bN, bO, dZ)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		l = bN
		n = dZ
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
	km = si
	goto cS
cT:
	sl = *(*int32)(unsafe.Add(a, _consts[6]))
	ch = sl
	goto cU
cV:
	kn = 0
	sn = m.G1
	if sn == 2 {
		goto eN
	}
	hQ = ch
	hR = bN
	ko = kn
eO:
	sv = m.G1
	if sv == 2 {
		goto eP
	}
	hS = kn
eQ:
	sC = m.G1
	if sC == 0 {
		goto eR
	}
	d1 = hR
	d2 = ko
eS:
	sE = m.G1
	kp = 0
	if base.B2i32(sE == kp)|base.B2i32(hS == kp) != 0 {
		goto eT
	}
	kq = d1
eU:
	sH = m.G1
	if sH != 0 {
		goto eV
	}
	d3 = d2 + 12
eW:
	sI = m.G1
	if base.B2i32(sI == 0)|base.B2i32(hS == 1) != 0 {
		goto eX
	}
	kr = d3
eY:
	sL = m.G1
	if sL == 0 {
		goto eZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sV = m.G1
	if sV == 1 {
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
	d4 = ku
	goto cW
eN:
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq - 12
	sr = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(sr)))
	ss = *(*int32)(unsafe.Add(a, uint32(hP)))
	st = *(*int32)(unsafe.Add(a, uint32(hP)+8))
	su = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	hQ = ss
	hR = su
	ko = st
	goto eO
D:
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = kt
	sO = m.G2
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sQ + 4
	sR = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hQ
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(hU)+8)) = d2
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU + 12
	ku = 0
	goto C
eP:
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy - 4
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	hS = sB
	goto eQ
eR:
	sD = m.G0
	d0 = sD - 16
	m.G0 = d0
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = hR
	d1 = d0 + 12
	d2 = d0
	goto eS
eT:
	m.StepsLeft = b - 1
	sF = Fn4050(m, d1)
	a = m.M
	b = m.StepsLeft
	sG = m.G1
	if sG == 1 {
		ks = d1
		kt = 0
		goto D
	}
	kq = sF
	goto eU
eV:
	d3 = kq
	goto eW
eX:
	hT = 1
	m.StepsLeft = b - 1
	sJ = Fn2836(m, hT, d3, hQ)
	a = m.M
	b = m.StepsLeft
	sK = m.G1
	if sK == hT {
		ks = d3
		kt = hT
		goto D
	}
	kr = sJ
	goto eY
eZ:
	m.G0 = d2 + 16
	ku = kr
	goto C
cX:
	sX = m.G1
	if sX == 2 {
		goto e0
	}
	hV = d4
e1:
	s4 = m.G1
	s5 = m.G1
	if s5 == 2 {
		goto e2
	}
	kv = 0
e3:
	if base.B2i32(s4 == 0)|base.B2i32(kv == 0) != 0 {
		goto e4
	}
e5:
	td = m.G1
	if td == 0 {
		goto e6
	}
e7:
	to = m.G1
	if to == 1 {
		l = d4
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
	goto cY
e0:
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 - 4
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	hV = s3
	goto e1
e8:
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = 0
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	kw = 4
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti + kw
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = hV
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + kw
	goto e7
e2:
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 - 4
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	kv = tb
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn1149(m, hV, 6, 10)
	a = m.M
	b = m.StepsLeft
	tc = m.G1
	if tc == 1 {
		goto e8
	}
	goto e5
e6:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	tr = *(*int32)(unsafe.Add(a, _consts[6]))
	d5 = tr
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn1016(m, d5, 16818616, 0)
	a = m.M
	b = m.StepsLeft
	tt = m.G1
	if tt == 1 {
		l = d5
		n = hW
		o = hX
		p = hY
		q = hZ
		r = h0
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
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(d6)+144)) = d7
	ky = 1
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(ak)+148)) = ea
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+152)) = eb
	tx = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(ak)+156)) = tx
	*(*uint16)(unsafe.Add(a, uint32(ak)+166)) = uint16(eb)
	if eb < cj {
		goto e9
	}
	kz = eb
fa:
	ty = kz&63 | 448
	*(*uint16)(unsafe.Add(a, uint32(ak)+164)) = uint16(ty)
	kA = 0
	if kA < cl {
		goto fb
	}
	kB = kA
fc:
	kC = 0
	if kC < ci {
		goto fd
	}
	kD = kC
fe:
	if ck < 0 {
		goto ff
	}
	kE = ck << 13 & 253952
fg:
	if cm < 0 {
		goto fh
	}
	kF = cm << 9 & 7680
fi:
	*(*int32)(unsafe.Add(a, uint32(ak)+160)) = kB<<23&528482304 | (kD<<18&8126464 | (kE | kF))
	tM = *(*int64)(unsafe.Add(a, uint32(ak)+144))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(ak)+152))
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(ak)+160))
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = tO
	ec = ak + 24
	goto c9
e9:
	kz = cj
	goto fa
fb:
	kB = cl
	goto fc
fd:
	kD = ci
	goto fe
ff:
	kE = 8192
	goto fg
fh:
	kF = 512
	goto fi
da:
	m.StepsLeft = b - 1
	tA = Fn4655(m, d8, ec, d9)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		l = ec
		n = d8
		o = ik
		p = d9
		q = il
		r = ak
		s = in
		t = io
		u = ea
		v = ip
		w = ci
		x = iq
		y = cj
		z = ir
		A = ck
		B = cl
		C = cm
		D = is
		E = 36
		goto a
	}
	kG = tA
	goto db
S:
	m.G0 = kI + 176
	m.StepsLeft = b
	return kH
}
func Fn5609(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5941(m, 16783780, 16864100, 93, 16820071)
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
	fS = Fn5609(m, O, P)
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
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16829093
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16864139
	*(*int32)(unsafe.Add(a, uint32(k))) = 16912678
	aJ = k
	goto bc
bd:
	m.StepsLeft = b - 1
	gr = Fn6012(m, 17843864, 16936608, aJ)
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
func Fn5709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bR = Fn6052(m, 8)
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
	jg = Fn5653(m, c, 6, fX, fY, bp, bS)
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
	jj = Fn5663(m, c, X)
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
	f0 = Fn6054(m, 1, 24)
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
	jz = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+21)) = uint8(jz)
	jA = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = jA
	m.StepsLeft = b - 1
	Fn5589(m, bV, aJ)
	a = m.M
	b = m.StepsLeft
	goto do
dh:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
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
	Fn5941(m, 16847646, 16864422, 758, 16847632)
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
	Fn5627(m, c)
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
	Fn5627(m, c)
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
	ge = Fn6054(m, 1, 24)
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
	j9 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(aK)+21)) = uint8(j9)
	ka = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = ka
	m.StepsLeft = b - 1
	Fn5589(m, bY, aK)
	a = m.M
	b = m.StepsLeft
	goto dB
du:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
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
	Fn5941(m, 16847646, 16864422, 758, 16847632)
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
	Fn6053(m, dk)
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
	kt = Fn5628(m, c, e, b1)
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
	Fn5627(m, c)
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
	Fn5684(m, c, X, 0)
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
	Z = Fn6052(m, dt)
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
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 16825533
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(a9))) = 16912678
	dw = a9
	goto dQ
dR:
	m.StepsLeft = b - 1
	k6 = Fn6012(m, 17843864, 16936608, dw)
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
	ln = Fn5783(m, c, b4, X, bu, aD, bv)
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
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[63]))))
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
	lx = Fn5592(m, aw, b8, b7, 313, b9)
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
	Fn5680(m, c, K, cb, gL, gL)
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
	Fn5627(m, c)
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
	bw = Fn6052(m, 8)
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
	lH = Fn5653(m, c, 6, gR, 0, 56, ax)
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
	lK = Fn5663(m, c, aB)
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
	gS = Fn6054(m, 1, 24)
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
	l5 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint8)(unsafe.Add(a, uint32(aM)+21)) = uint8(l5)
	l6 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = l6
	m.StepsLeft = b - 1
	Fn5589(m, an, aM)
	a = m.M
	b = m.StepsLeft
	goto eb
d4:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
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
	Fn5941(m, 16847646, 16864422, 758, 16847632)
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
	Fn5627(m, c)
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
	Fn5627(m, c)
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
	g5 = Fn6054(m, 1, 24)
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
	mF = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(aN)+21)) = uint8(mF)
	mG = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = mG
	m.StepsLeft = b - 1
	Fn5589(m, an, aN)
	a = m.M
	b = m.StepsLeft
	goto eo
eh:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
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
	Fn5941(m, 16847646, 16864422, 758, 16847632)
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
	Fn6053(m, hc)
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
	mX = Fn5628(m, c, 24, ci)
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
	Fn5627(m, c)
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
	m7 = Fn5783(m, c, cl, aB, by, be, bz)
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
	Fn5680(m, c, K, bA, hi, hi)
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
	Fn5941(m, 16783780, 16864100, 63, 16841497)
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
	Fn5627(m, c)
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
	nJ = Fn5628(m, c, 23, cu)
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
	Fn5627(m, c)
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
	Fn5680(m, c, aH, cw, hp, hp)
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
	Fn5627(m, c)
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
	hs = Fn6054(m, 1, 24)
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
	oc = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+21)) = uint8(oc)
	od = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = od
	m.StepsLeft = b - 1
	Fn5589(m, cx, aQ)
	a = m.M
	b = m.StepsLeft
	goto eR
eK:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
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
	Fn5941(m, 16847646, 16864422, 758, 16847632)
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
	ae = Fn6052(m, dY)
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
	Fn5680(m, c, cC, bk, a3, 0)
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
	Fn5627(m, c)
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
	hH = Fn6054(m, 1, 24)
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
	oS = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(a4)+21)) = uint8(oS)
	oT = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = oT
	m.StepsLeft = b - 1
	Fn5589(m, cD, a4)
	a = m.M
	b = m.StepsLeft
	goto fe
e7:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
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
	Fn5941(m, 16847646, 16864422, 758, 16847632)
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
	pb = *(*int32)(unsafe.Add(a, _consts[35]))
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
	eu = 16925499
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
	pw = Fn5876(m, et, eu, bL)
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
	pL = *(*int32)(unsafe.Add(a, _consts[35]))
	cK = pL
	goto cQ
cR:
	hU = 0
	pN = m.G1
	if pN == 2 {
		goto fr
	}
	eR = cK
	eS = 16925499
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
	p6 = Fn5876(m, eR, eS, bM)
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
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = 16825533
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(bm))) = 16912678
	fg = bm
	goto fG
fH:
	m.StepsLeft = b - 1
	qC = Fn6012(m, 17843864, 16936608, fg)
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
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = 16825533
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(bn))) = 16912678
	fG = bn
	goto fR
fS:
	m.StepsLeft = b - 1
	q9 = Fn6012(m, 17843864, 16936608, fG)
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
	Fn5669(m, bO, bQ)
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
	Fn6053(m, ru)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(iA))) = 0
	*(*int64)(unsafe.Add(a, uint32(aZ+96))) = 0
	goto fY
}
func Fn5969(m *base.Module, l0 float64, l1 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[68]))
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
	eB = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[69])))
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
	S = x<<(uint(bs)%32) - g<<(uint(bs)%32) + 17825096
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
	eM = *(*int32)(unsafe.Add(a, uint32(x<<(uint(bD)%32)+17825088+ac<<2)))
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
	e6 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	al = p + aj
	e7 = *(*float64)(unsafe.Add(a, uint32(al+24)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	e9 = *(*float64)(unsafe.Add(a, uint32(al+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	fb = *(*float64)(unsafe.Add(a, uint32(al+8)))
	fc = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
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
	fe = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[73])))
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
