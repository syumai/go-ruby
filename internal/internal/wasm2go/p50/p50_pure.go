package p50

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p40"
	"math"
	"unsafe"
)

func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, pK, pL, pM, pN, pO, Y, pP, pQ, pR, pS, pT, pU, pV, pW, pX int32
	var pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, f int32
	var aD, e4, mz, dw, mA, bM, bN, bO, bP, bQ, hB, bR, cb, bS, bT, cc int32
	var cd, ce, cf, cg, ch, ci, bU, qd, qe, qf, qg, qh, qi, qj, g, qk int32
	var mB, mC, hC, e, ql, mD, hD, qm, qn, qo, qp, qq, dx, qr, qs, qt int32
	var qu, qv, hE, hF, e5, mE, mF, qw, qx, qy, qz, qA, qB, qC, mG, qD int32
	var qE, hG, mH, qF, qG, qH, hH, hI, qI, mI, qJ, qK, mJ, qL, qM, qN int32
	var qO, qP, qQ, qR, dy, qS, qT, qU, mK, qV, c, qW, mL, qX, mM, qY int32
	var bV, hJ, hK, qZ, e6, q0, q1, q2, q3, q4, e7, q5, q6, q7, q8, bz int32
	var cj, dz, mN, q9, ra, rb, rc, rd, re, rf, hL, rg, ck, rh, ri, mO int32
	var mP, mQ, e8, e9, rj, hM, mR, rk, mS, rl, rm, rn, mT, ro, mU, fa int32
	var fb, rp, rq, hN, rr, mV, rs, rt, mW, mX, mY, mZ, ru, rv, rw, rx int32
	var ry, rz, fc, rA, rB, rC, m0, m1, rD, d, rE, rF, fd, rG, fe, rH int32
	var dA, rI, dB, hO, rJ, hP, dC, rK, hQ, dD, rL, hR, dE, rM, hS, dF int32
	var rN, hT, dG, rO, hU, cl, m2, rP, m3, ff, hV, rQ, dH, dI, a7, au int32
	var an, ak, P, al, Q, ao, Z, R, S, T, U, I, J, V, K, L int32
	var N, O, rR, rS, m4, rT, rU, rV, rW, rX, hW, rY, rZ, av, m5, r0 int32
	var r1, r2, r3, r4, r5, r6, cm, r7, hX, r8, r9, m6, m7, hY, sa, m8 int32
	var sb, sc, m9, sd, se, cn, sf, sg, na, sh, si, sj, sk, sl, sm, sn int32
	var so, sp, nb, sq, sr, nc, ss, dJ, dK, st, su, sv, sw, sx, sy, hZ int32
	var sz, sA, sB, sC, sD, nd, ne, nf, ng, h0, h1, sE, dL, sF, sG, sH int32
	var sI, sJ, dM, sK, sL, sM, sN, sO, dN, co, nh, ni, h2, sP, sQ, sR int32
	var sS, sT, sU, sV, fg, sW, sX, nj, sY, sZ, h3, bA, s0, fh, s1, nk int32
	var s2, s3, fi, s4, s5, fj, s6, s7, nl, s8, h4, s9, ta, tb, h5, h6 int32
	var h7, tc, nm, td, te, tf, h8, h9, ia, ib, ic, tg, th, ti, tj, tk int32
	var tl, dO, tm, tn, to, tp, tq, fk, tr, fl, ts, tt, tu, fm, tv, tw int32
	var dP, tx, ty, tz, tA, tB, dQ, tC, tD, tE, tF, tG, dR, cp, nn, no int32
	var id, tH, tI, tJ, tK, tL, tM, tN, fn, tO, tP, np, tQ, tR, ie, bB int32
	var tS, fo, tT, nq, tU, tV, fp, tW, tX, fq, tY, tZ, nr, t0, ig, t1 int32
	var t2, t3, ih, ii, ij, t4, ns, t5, t6, t7, ik, il, im, in, io, t8 int32
	var t9, ua, ub, uc, ud, dS, ue, uf, ug, uh, ui, nt, uj, uk, fr, ul int32
	var um, un, fs, uo, up, ft, uq, ur, us, cq, nu, ut, fu, uu, uv, uw int32
	var ux, nv, bW, uy, nw, a3, ip, uz, uA, nx, ny, nz, nA, cr, nB, nC int32
	var nD, nE, nF, uB, fv, cs, uC, nG, uD, uE, fw, uF, nH, dT, ct, uG int32
	var iq, nI, aK, dU, bC, aE, uH, uI, fx, uJ, uK, uL, fy, uM, uN, fz int32
	var uO, uP, uQ, cu, nJ, uR, fA, uS, uT, uU, uV, nK, bX, uW, nL, ap int32
	var ir, uX, uY, nM, nN, nO, nP, cv, nQ, nR, nS, nT, nU, uZ, fB, cw int32
	var u0, nV, u1, u2, fC, u3, nW, cx, cy, u4, nX, nY, nZ, aL, dV, bD int32
	var bk, aw, ax, u5, u6, fD, u7, u8, u9, fE, va, vb, fF, vc, vd, ve int32
	var cz, n0, vf, fG, vg, vh, vi, vj, n1, bE, vk, n2, aq, is, vl, vm int32
	var n3, n4, n5, n6, cA, n7, n8, n9, oa, ob, vn, fH, dW, vo, oc, vp int32
	var vq, fI, vr, od, cB, cC, vs, oe, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, vt, vu, fJ, vv int32
	var vw, vx, dX, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, vy, vz, vA, of, og, iN, iO, iP, iQ int32
	var iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, vB int32
	var vC, f4, f5, vD, vE, vF, oh, i6, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, vG, vH, f6, vI, vJ int32
	var vK, oi, oj, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, vL, vM, f7, f8, vN, vO, vP, ok, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int32
	var j1, j2, vQ, vR, f9, vS, vT, vU, ol, om, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, vV, vW, ga int32
	var gb, vX, vY, vZ, on, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, v0, v1, gc, v2, v3, v4, ay int32
	var bY, cD, bu, a8, bl, aM, aN, aO, ar, aP, aQ, aR, aS, aT, aU, az int32
	var aV, aW, aX, aY, v5, v6, gd, bm, v7, v8, v9, kG, wa, ge, wb, gf int32
	var wc, wd, we, cE, oo, wf, gg, wg, wh, wi, wj, op, bF, wk, oq, kH int32
	var as, wl, wm, or, os, ot, ou, cF, ov, ow, ox, oy, oz, wn, gh, dY int32
	var wo, oA, wp, wq, gi, wr, oB, gj, cG, ws, oC, oD, kI, kJ, kK, wt int32
	var wu, gk, gl, wv, ww, wx, oE, kL, kM, kN, kO, wy, wz, gm, wA, wB int32
	var wC, gn, gp, gq, gr, gs, wD, oF, oG, kP, bZ, cH, cI, cJ, b0, cK int32
	var cL, cM, cN, bn, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, wE, wF int32
	var gt, wG, wH, wI, gu, wJ, wK, gv, wL, wM, wN, wO, oH, oI, wP, oJ int32
	var oK, gw, oL, oM, gx, dZ, oN, gy, oO, gz, gA, gB, d0, oP, d1, gC int32
	var gD, gE, gF, gG, gH, gI, wQ, wR, gJ, gK, d2, d3, gL, wS, wT, wU int32
	var gM, wV, oQ, oR, oS, bo, at, a4, d4, cY, aZ, a9, aA, aF, ab, b1 int32
	var W, aG, ac, ad, ae, af, ag, ah, ai, wW, gN, wX, gO, wY, gP, wZ int32
	var oT, w0, w1, kQ, w2, kR, oU, w3, gQ, gR, oV, oW, oX, gS, d5, w4 int32
	var w5, gT, bv, w6, w7, w8, ba, w9, bb, xa, xb, xc, oY, oZ, gU, cZ int32
	var bp, xd, bG, xe, c0, xf, o0, d6, xg, gV, c1, gW, gX, b2, bH, b3 int32
	var bI, c2, xh, o1, gY, kS, xi, o2, xj, xk, o3, o4, gZ, d7, xl, bw int32
	var xm, xn, xo, b4, d8, g0, xp, kT, kU, xq, xr, g1, xs, xt, o5, o6 int32
	var kV, c3, a5, bx, kW, kX, bq, bc, a0, kY, xu, g2, br, bs, bd, be int32
	var bf, xv, xw, xx, g3, xy, xz, bJ, xA, c4, xB, d9, xC, g4, g5, bK int32
	var bL, xD, o7, g6, kZ, xE, o8, xF, xG, o9, pa, ea, k0, xH, pb, pc int32
	var pd, pe, by, xI, xJ, xK, b5, eb, g7, g8, k1, g9, xL, xM, xN, xO int32
	var xP, xQ, xR, pf, pg, ph, pi, pj, k2, aH, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, xS, k3, xT, xU, pk, k4, pl, pm, b6, pn, po, pp, pq int32
	var pr, ps, xV, hj, hk, xW, pt, xX, xY, hl, xZ, pu, ec, ed, x0, x1 int32
	var x2, pv, hm, hn, ee, x3, pw, px, k5, k6, k7, k8, k9, la, lb, lc int32
	var ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, x4, x5, ho, hp int32
	var x6, x7, x8, py, pz, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, x9, ya, hq, hr, yb, yc, yd int32
	var hs, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, ye, yf, ht, yg, yh, yi, eA, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, yj, yk, hu, yl, ym, yn, pA, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5, l6, yo, yp int32
	var hv, yq, yr, ys, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, yt, yu, l7, yv, yw, yx int32
	var h, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, yy, yz, yA, yB, yC, yD, aa, yE int32
	var yF, yG int32
	var pB, yH, yI, b7, b8, pC, bg, a6, yJ, b9, yK, yL, l8, l9, yM, ma float64
	var mb, pD, yN, eX, dq, bh, eY, mc, md, pE, ca, dr, pF, bt, bi, me float64
	var pG, aI, aJ, aB, aC, mf, mg, hw, hx, mh, mi, mj, mk, ml, mm, mn float64
	var mo, mp, mq, mr, ms, a1, a2, ds, dt, hy, hz, pH, X, eZ, yO, yP float64
	var yQ, pI, am, bj, hA, mt, mu, mv, mw, e0, e1, du, dv, mx, my, e2 float64
	var e3, G, H float64
	var pJ int64
	_, _ = td, t5
	aj = 0
	pB = float64(0)
	pK = m.G1
	if pK == 2 {
		goto Q
	}
	f = l0
	aD = l1
	e4 = l2
	mz = aj
	dw = aj
	mA = aj
	bM = aj
	bN = aj
	bO = aj
	bP = aj
	bQ = aj
	hB = aj
	bR = aj
	cb = aj
	bS = aj
	bT = aj
	cc = aj
	cd = aj
	ce = aj
	cf = aj
	cg = aj
	ch = aj
	ci = aj
	bU = aj
	b7 = pB
	b8 = pB
R:
	qd = m.G1
	if qd == 2 {
		goto S
	}
	g = aj
T:
	qk = m.G1
	if qk == 0 {
		goto U
	}
	hC = mz
	e = mA
V:
	ql = m.G1
	mD = 0
	if base.B2i32(ql == mD)|base.B2i32(g == mD) != 0 {
		goto W
	}
	c = hB
X:
	qW = m.G1
	if qW == 0 {
		goto Y
	}
	hJ = e4
	hK = hC
Z:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(g == 1) != 0 {
		goto aa
	}
	d = hJ
ab:
	rE = m.G1
	if rE == 0 {
		goto ac
	}
	fd = hK
ad:
	rG = m.G1
	if rG == 0 {
		goto ae
	}
	a7 = aD
	au = fd
	an = dw
	ak = bM
	P = bN
	al = bO
	Q = bP
	ao = bQ
	Z = bR
	R = cb
	S = bS
	T = bT
	U = cc
	I = cd
	J = ce
	V = cf
	K = cg
	L = ch
	N = ci
	O = bU
	bg = b7
	a6 = b8
af:
	rR = m.G1
	if rR == 0 {
		goto ag
	}
ah:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(g == 2) != 0 {
		goto ai
	}
	bh = bg
aj:
	sD = m.G1
	if sD == 0 {
		goto ak
	}
	h1 = a7
	md = a6
al:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(g == 3) != 0 {
		goto am
	}
an:
	tq = m.G1
	if tq != 0 {
		goto ao
	}
	pE = float64(2.299161e+06)
ap:
	fk = h1
	ca = pE
	dr = md
m:
	tr = m.G1
	if tr != 0 {
		goto aq
	}
	fl = e + 248
ar:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(g == 4) != 0 {
		goto as
	}
	fm = fl
at:
	tv = m.G1
	if tv == 0 {
		goto au
	}
av:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(g == 5) != 0 {
		goto aw
	}
y:
	ui = m.G1
	if ui != 0 {
		goto ax
	}
	pF = ca
ay:
	nt = fm
	bt = ca
	bi = pF
az:
	uj = m.G1
	if uj == 0 {
		goto aA
	}
	fr = nt
aB:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(g == 6) != 0 {
		goto aC
	}
	fs = fr
aD:
	uo = m.G1
	if uo == 0 {
		goto aE
	}
	ft = fs
aF:
	uq = m.G1
	if base.B2i32(uq == 0)|base.B2i32(g == 7) != 0 {
		goto aG
	}
	cq = ft
aH:
	nu = 1
	ut = m.G1
	if ut != 0 {
		goto aI
	}
	fu = base.B2i32(cq&nu == 0)
aJ:
	uu = m.G1
	if fu|uu == 0 {
		bW = cq >> (uint(nu) % 32)
		goto aK
	}
	uv = m.G1
	if base.B2i32(uv == 0)|base.B2i32(g == 8) != 0 {
		goto aL
	}
	nv = ao
aM:
	bW = nv
aK:
	uy = m.G1
	if uy == 0 {
		goto aN
	}
	a3 = cq
	ip = fu
aO:
	uz = m.G1
	if uz == 0 {
		goto aP
	}
	fv = ip
	cs = an
aQ:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(g == 9) != 0 {
		goto aR
	}
	fw = fv
aS:
	uF = m.G1
	if uF == 0 {
		goto aT
	}
	dT = fw
	ct = cs
e:
	uG = m.G1
	if uG == 0 {
		goto aU
	}
	nI = dT
	pG = bt
aV:
	aK = a3
	dU = nI
	bC = ct
	aE = bW
	aI = pG
	aJ = bi
f:
	uH = m.G1
	if uH == 0 {
		goto aW
	}
	fx = dU
aX:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(g == 10) != 0 {
		goto aY
	}
	fy = fx
aZ:
	uM = m.G1
	if uM == 0 {
		goto a0
	}
	fz = fy
a1:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(g == 11) != 0 {
		goto a2
	}
	cu = fz
a3:
	nJ = 1
	uR = m.G1
	if uR != 0 {
		goto a4
	}
	fA = base.B2i32(cu&nJ == 0)
a5:
	uS = m.G1
	if fA|uS == 0 {
		bX = cu >> (uint(nJ) % 32)
		goto a6
	}
	uT = m.G1
	if base.B2i32(uT == 0)|base.B2i32(g == 12) != 0 {
		goto a7
	}
	nK = al
a8:
	bX = nK
a6:
	uW = m.G1
	if uW == 0 {
		goto a9
	}
	ap = cu
	ir = fA
ba:
	uX = m.G1
	if uX == 0 {
		goto bb
	}
	fB = ir
	cw = ak
bc:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(g == 13) != 0 {
		goto bd
	}
	fC = fB
be:
	u3 = m.G1
	if u3 == 0 {
		goto bf
	}
	cx = fC
	cy = cw
g:
	u4 = m.G1
	if u4 == 0 {
		goto bg
	}
	nY = aK
	nZ = ap
bh:
	aL = nY
	dV = nZ
	bD = cx
	bk = cy
	aw = bX
	ax = aE
	aB = aI
	aC = aJ
h:
	u5 = m.G1
	if u5 == 0 {
		goto bi
	}
	fD = dV
bj:
	u7 = m.G1
	if base.B2i32(u7 == 0)|base.B2i32(g == 14) != 0 {
		goto bk
	}
	fE = fD
bl:
	va = m.G1
	if va == 0 {
		goto bm
	}
	fF = fE
bn:
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(g == 15) != 0 {
		goto bo
	}
	cz = fF
bp:
	n0 = 1
	vf = m.G1
	if vf != 0 {
		goto bq
	}
	fG = base.B2i32(cz&n0 == 0)
br:
	vg = m.G1
	if fG|vg == 0 {
		bE = cz >> (uint(n0) % 32)
		goto bs
	}
	vh = m.G1
	if base.B2i32(vh == 0)|base.B2i32(g == 16) != 0 {
		goto bt
	}
	n1 = Z
bu:
	bE = n1
bs:
	vk = m.G1
	if vk == 0 {
		goto bv
	}
	aq = cz
	is = fG
bw:
	vl = m.G1
	if vl == 0 {
		goto bx
	}
	fH = is
	dW = bk
by:
	vo = m.G1
	if base.B2i32(vo == 0)|base.B2i32(g == 17) != 0 {
		goto bz
	}
	fI = fH
bA:
	vr = m.G1
	if fI != 0 {
		goto bB
	}
	od = 1
bC:
	if od == 0 {
		ay = f
		bY = aL
		cD = aq
		bu = fI
		a8 = dW
		bl = P
		aM = aw
		aN = Q
		aO = ax
		ar = bE
		aP = R
		aQ = S
		aR = T
		aS = U
		aT = I
		aU = J
		az = V
		aV = K
		aW = L
		aX = N
		aY = O
		a1 = aB
		a2 = aC
		goto c
	}
	cB = fI
	cC = dW
n:
	vs = m.G1
	if vs == 0 {
		goto bD
	}
	it = aL
	iu = aq
	iv = cB
	iw = cC
	ix = P
	iy = aw
	iz = Q
	iA = ax
	iB = bE
	iC = R
	iD = S
	iE = T
	iF = U
	iG = I
	iH = J
	iI = V
	iJ = K
	iK = L
	iL = N
	iM = O
	mf = aB
	mg = aC
bE:
	vt = m.G1
	if vt == 0 {
		goto bF
	}
	fJ = f
bG:
	vv = m.G1
	if base.B2i32(vv == 0)|base.B2i32(g == 18) != 0 {
		goto bH
	}
bI:
	vx = m.G1
	if vx == 0 {
		goto bJ
	}
	dX = fJ
	fK = it
	fL = iu
	fM = iv
	fN = iw
	fO = ix
	fP = iy
	fQ = iz
	fR = iA
	fS = iB
	fT = iC
	fU = iD
	fV = iE
	fW = iF
	fX = iG
	fY = iH
	fZ = iI
	f0 = iJ
	f1 = iK
	f2 = iL
	f3 = iM
	hw = mf
	hx = mg
z:
	vy = m.G1
	if base.B2i32(vy == 0)|base.B2i32(g == 19) != 0 {
		goto bK
	}
bL:
	vA = m.G1
	if vA == 0 {
		goto bM
	}
	of = dX
	og = fK
	iN = fL
	iO = fM
	iP = fN
	iQ = fO
	iR = fP
	iS = fQ
	iT = fR
	iU = fS
	iV = fT
	iW = fU
	iX = fV
	iY = fW
	iZ = fX
	i0 = fY
	i1 = fZ
	i2 = f0
	i3 = f1
	i4 = f2
	i5 = f3
	mh = hw
	mi = hx
bN:
	vB = m.G1
	if vB == 0 {
		goto bO
	}
	f4 = of
	f5 = og
bP:
	vD = m.G1
	if base.B2i32(vD == 0)|base.B2i32(g == 20) != 0 {
		goto bQ
	}
bR:
	vF = m.G1
	if vF == 0 {
		goto bS
	}
	oh = f4
	i6 = f5
	i7 = iN
	i8 = iO
	i9 = iP
	ja = iQ
	jb = iR
	jc = iS
	jd = iT
	je = iU
	jf = iV
	jg = iW
	jh = iX
	ji = iY
	jj = iZ
	jk = i0
	jl = i1
	jm = i2
	jn = i3
	jo = i4
	jp = i5
	mj = mh
	mk = mi
bT:
	vG = m.G1
	if vG == 0 {
		goto bU
	}
	f6 = oh
bV:
	vI = m.G1
	if base.B2i32(vI == 0)|base.B2i32(g == 21) != 0 {
		goto bW
	}
bX:
	vK = m.G1
	if vK == 0 {
		goto bY
	}
	oi = f6
	oj = i6
	jq = i7
	jr = i8
	js = i9
	jt = ja
	ju = jb
	jv = jc
	jw = jd
	jx = je
	jy = jf
	jz = jg
	jA = jh
	jB = ji
	jC = jj
	jD = jk
	jE = jl
	jF = jm
	jG = jn
	jH = jo
	jI = jp
	ml = mj
	mm = mk
bZ:
	vL = m.G1
	if vL == 0 {
		goto b0
	}
	f7 = oi
	f8 = oj
b1:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(g == 22) != 0 {
		goto b2
	}
b3:
	vP = m.G1
	if vP == 0 {
		goto b4
	}
	ok = f7
	jJ = f8
	jK = jq
	jL = jr
	jM = js
	jN = jt
	jO = ju
	jP = jv
	jQ = jw
	jR = jx
	jS = jy
	jT = jz
	jU = jA
	jV = jB
	jW = jC
	jX = jD
	jY = jE
	jZ = jF
	j0 = jG
	j1 = jH
	j2 = jI
	mn = ml
	mo = mm
b5:
	vQ = m.G1
	if vQ == 0 {
		goto b6
	}
	f9 = ok
b7:
	vS = m.G1
	if base.B2i32(vS == 0)|base.B2i32(g == 23) != 0 {
		goto b8
	}
b9:
	vU = m.G1
	if vU == 0 {
		goto ca
	}
	ol = f9
	om = jJ
	j3 = jK
	j4 = jL
	j5 = jM
	j6 = jN
	j7 = jO
	j8 = jP
	j9 = jQ
	ka = jR
	kb = jS
	kc = jT
	kd = jU
	ke = jV
	kf = jW
	kg = jX
	kh = jY
	ki = jZ
	kj = j0
	kk = j1
	kl = j2
	mp = mn
	mq = mo
cb:
	vV = m.G1
	if vV == 0 {
		goto cc
	}
	ga = ol
	gb = om
cd:
	vX = m.G1
	if base.B2i32(vX == 0)|base.B2i32(g == 24) != 0 {
		goto ce
	}
cf:
	vZ = m.G1
	if vZ == 0 {
		goto cg
	}
	on = ga
	km = gb
	kn = j3
	ko = j4
	kp = j5
	kq = j6
	kr = j7
	ks = j8
	kt = j9
	ku = ka
	kv = kb
	kw = kc
	kx = kd
	ky = ke
	kz = kf
	kA = kg
	kB = kh
	kC = ki
	kD = kj
	kE = kk
	kF = kl
	mr = mp
	ms = mq
ch:
	v0 = m.G1
	if v0 == 0 {
		goto ci
	}
	gc = on
cj:
	v2 = m.G1
	if base.B2i32(v2 == 0)|base.B2i32(g == 25) != 0 {
		goto ck
	}
cl:
	v4 = m.G1
	if v4 == 0 {
		goto cm
	}
	ay = gc
	bY = km
	cD = kn
	bu = ko
	a8 = kp
	bl = kq
	aM = kr
	aN = ks
	aO = kt
	ar = ku
	aP = kv
	aQ = kw
	aR = kx
	aS = ky
	aT = kz
	aU = kA
	az = kB
	aV = kC
	aW = kD
	aX = kE
	aY = kF
	a1 = mr
	a2 = ms
c:
	v5 = m.G1
	if v5 == 0 {
		goto cn
	}
	gd = bY
	bm = cD
co:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(g == 26) != 0 {
		goto cp
	}
	kG = gd
cq:
	wa = m.G1
	if wa != 0 {
		goto cr
	}
	ge = base.B2i32(kG&-3 == 0)
cs:
	wb = m.G1
	if wb == 0 {
		goto ct
	}
	gf = ge
cu:
	wc = m.G1
	if base.B2i32(wc == 0)|base.B2i32(g == 27) != 0 {
		goto cv
	}
	cE = gf
cw:
	oo = 1
	wf = m.G1
	if wf != 0 {
		goto cx
	}
	gg = base.B2i32(cE&oo == 0)
cy:
	wg = m.G1
	if gg|wg == 0 {
		bF = cE >> (uint(oo) % 32)
		goto cz
	}
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(g == 28) != 0 {
		goto cA
	}
	op = cE
cB:
	bF = op
cz:
	wk = m.G1
	if wk == 0 {
		goto cC
	}
	kH = gg
	as = bl
cD:
	wl = m.G1
	if wl == 0 {
		goto cE
	}
	gh = kH
	dY = a8
cF:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(g == 29) != 0 {
		goto cG
	}
	gi = gh
cH:
	wr = m.G1
	if gi != 0 {
		goto cI
	}
	oB = 1
cJ:
	if oB == 0 {
		gn = ay
		gp = bF
		gq = gi
		gr = dY
		gs = as
		goto o
	}
	gj = gi
	cG = dY
p:
	ws = m.G1
	if ws == 0 {
		goto cK
	}
	oD = bF
	kI = gj
	kJ = cG
	kK = as
cL:
	wt = m.G1
	if wt == 0 {
		goto cM
	}
	gk = ay
	gl = oD
cN:
	wv = m.G1
	if base.B2i32(wv == 0)|base.B2i32(g == 30) != 0 {
		goto cO
	}
cP:
	wx = m.G1
	if wx == 0 {
		goto cQ
	}
	oE = gk
	kL = gl
	kM = kI
	kN = kJ
	kO = kK
cR:
	wy = m.G1
	if wy == 0 {
		goto cS
	}
	gm = oE
cT:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(g == 31) != 0 {
		goto cU
	}
cV:
	wC = m.G1
	if wC == 0 {
		goto cW
	}
	gn = gm
	gp = kL
	gq = kM
	gr = kN
	gs = kO
o:
	wD = m.G1
	if wD == 0 {
		goto cX
	}
	oF = gq
	oG = gs
cY:
	kP = gn
	bZ = gp
	cH = bm
	cI = oF
	cJ = gr
	b0 = oG
	cK = aM
	cL = aN
	cM = aO
	cN = ar
	bn = aP
	cO = aQ
	cP = aR
	cQ = aS
	cR = aT
	cS = aU
	cT = az
	cU = aV
	cV = aW
	cW = aX
	cX = aY
	ds = a1
	dt = a2
A:
	wE = m.G1
	if wE == 0 {
		goto cZ
	}
	gt = kP
c0:
	wG = m.G1
	if base.B2i32(wG == 0)|base.B2i32(g == 32) != 0 {
		goto c1
	}
	gu = gt
c2:
	wJ = m.G1
	if wJ == 0 {
		goto c3
	}
	gv = gu
c4:
	wL = m.G1
	if wL|gv != 0 {
		goto c5
	}
	oI = bn >> 1
c6:
	wP = m.G1
	if wP == 0 {
		goto c7
	}
	oJ = cJ
	oK = cO
c8:
	gw = oI
	oL = bZ
	oM = cH
	gx = cI
	dZ = oJ
	oN = b0
	gy = cK
	oO = cL
	gz = cM
	gA = cN
	gB = bn
	d0 = oK
	oP = cP
	d1 = cQ
	gC = cR
	gD = cS
	gE = cT
	gF = cU
	gG = cV
	gH = cW
	gI = cX
	hy = ds
	hz = dt
c9:
	wQ = m.G1
	if wQ == 0 {
		goto da
	}
	gJ = oL
	gK = oM
	d2 = oN
	d3 = oO
	gL = oP
db:
	wS = m.G1
	if base.B2i32(wS == 0)|base.B2i32(g == 34) != 0 {
		goto dc
	}
	gM = gw
dd:
	wV = m.G1
	if wV == 0 {
		goto de
	}
	oR = gM
df:
	oS = oR
	bo = gJ
	at = gK
	a4 = gx
	d4 = dZ
	cY = d2
	aZ = gy
	a9 = d3
	aA = gz
	aF = gA
	ab = gB
	b1 = d0
	W = gL
	aG = d1
	ac = gC
	ad = gD
	ae = gE
	af = gF
	ag = gG
	ah = gH
	ai = gI
	pH = hy
	X = hz
dg:
	wW = m.G1
	if wW == 0 {
		goto dh
	}
	gN = oS
	eZ = pH
di:
	wX = m.G1
	if wX == 0 {
		goto dj
	}
	gO = gN
dk:
	wY = m.G1
	if wY == 0 {
		goto dl
	}
	gP = gO
dm:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(g == 35) != 0 {
		goto dn
	}
	kQ = gP
do:
	w2 = m.G1
	if w2 == 0 {
		goto dp
	}
	oU = kQ
dq:
	w3 = m.G1
	if w3 == 0 {
		goto dr
	}
	oW = oU
	oX = d4
	pI = eZ
ds:
	gS = oW
	d5 = oX
	am = pI
q:
	w4 = m.G1
	if w4 == 0 {
		goto dt
	}
	gT = gS
	bv = d5
du:
	w6 = m.G1
	if base.B2i32(w6 == 0)|base.B2i32(g == 36) != 0 {
		goto dv
	}
dw:
	w8 = m.G1
	if w8 == 0 {
		goto dx
	}
	gV = gT
	c1 = bo
	gW = a4
	gX = bv
	b2 = cY
	bH = aZ
	b3 = a9
	bI = aA
	c2 = b1
dy:
	xh = m.G1
	if xh == 0 {
		goto dz
	}
	gY = gV
	kS = gW
dA:
	xi = m.G1
	if base.B2i32(xi == 0)|base.B2i32(g == 37) != 0 {
		goto dB
	}
	o3 = at
dC:
	o4 = gY
	gZ = o3
	d7 = kS
dD:
	xl = m.G1
	if xl == 0 {
		goto dE
	}
	d8 = o4
	g0 = gX
dF:
	xp = m.G1
	if xp == 0 {
		goto dG
	}
	kU = g0
dH:
	xq = m.G1
	if base.B2i32(xq == 0)|base.B2i32(g == 38) != 0 {
		goto dI
	}
dJ:
	g1 = kU
B:
	xs = m.G1
	if xs == 0 {
		goto dK
	}
	kV = d8
	c3 = c1
	a5 = gZ
	bx = d7
	kW = g1
	kX = b2
	bq = bH
	bc = b3
	a0 = bI
	kY = c2
	bj = am
C:
	xu = m.G1
	if xu == 0 {
		goto dL
	}
	g2 = kV
	br = kW
	bs = kX
	bd = aF
	be = kY
	bf = aG
dM:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(g == 39) != 0 {
		goto dN
	}
	g3 = g2
dO:
	xy = m.G1
	if xy == 0 {
		goto dP
	}
	g4 = g3
	g5 = c3
	bK = bx
	bL = bq
dQ:
	xD = m.G1
	if xD == 0 {
		goto dR
	}
	g6 = g4
	kZ = g5
dS:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(g == 40) != 0 {
		goto dT
	}
	o9 = a5
dU:
	pa = g6
	ea = kZ
	k0 = o9
dV:
	xH = m.G1
	if xH == 0 {
		goto dW
	}
	eb = pa
	g7 = br
	g8 = bs
	k1 = bc
	g9 = a0
dX:
	xL = m.G1
	if xL == 0 {
		goto dY
	}
dZ:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(g == 41) != 0 {
		goto d0
	}
r:
	xO = m.G1
	if xO == 0 {
		goto d1
	}
	ph = eb
	pi = ea
d2:
	pj = ph
	k2 = pi
	aH = k0
	ha = bK
	hb = g7
	hc = g8
	hd = bL
	he = k1
	hf = g9
	hg = bd
	hh = be
	hi = bf
	hA = bj
d3:
	xS = m.G1
	if xS != 0 {
		goto d4
	}
	k3 = base.B2i32(aH == 0)
d5:
	xT = m.G1
	if xT == 0 {
		goto d6
	}
	hj = k3
	hk = k2
d7:
	xW = m.G1
	if base.B2i32(xW == 0)|base.B2i32(g == 42) != 0 {
		goto d8
	}
	hl = hj
d9:
	xZ = m.G1
	if hl != 0 {
		goto ea
	}
	pu = 1
eb:
	if pu == 0 {
		hm = hl
		hn = hk
		ee = c
		goto s
	}
	ec = hl
	ed = hk
t:
	x0 = m.G1
	if base.B2i32(x0 == 0)|base.B2i32(g == 43) != 0 {
		goto ec
	}
	pv = c
ed:
	hm = ec
	hn = ed
	ee = pv
s:
	x3 = m.G1
	if x3 == 0 {
		goto ee
	}
	pw = hm
	px = hn
	k5 = aH
	k6 = ha
	k7 = hb
	k8 = hc
	k9 = hd
	la = he
	lb = hf
	lc = ee
	ld = hg
	le = ab
	lf = hh
	lg = W
	lh = hi
	li = ac
	lj = ad
	lk = ae
	ll = af
	lm = ag
	ln = ah
	lo = ai
	mt = hA
	mu = X
ef:
	x4 = m.G1
	if x4 == 0 {
		goto eg
	}
	ho = pw
	hp = px
eh:
	x6 = m.G1
	if base.B2i32(x6 == 0)|base.B2i32(g == 44) != 0 {
		goto ei
	}
ej:
	x8 = m.G1
	if x8 == 0 {
		goto ek
	}
	py = ho
	pz = hp
	lp = k5
	lq = k6
	lr = k7
	ls = k8
	lt = k9
	lu = la
	lv = lb
	lw = lc
	lx = ld
	ly = le
	lz = lf
	lA = lg
	lB = lh
	lC = li
	lD = lj
	lE = lk
	lF = ll
	lG = lm
	lH = ln
	lI = lo
	mv = mt
	mw = mu
el:
	x9 = m.G1
	if x9 == 0 {
		goto em
	}
	hq = py
	hr = pz
en:
	yb = m.G1
	if base.B2i32(yb == 0)|base.B2i32(g == 45) != 0 {
		goto eo
	}
ep:
	yd = m.G1
	if yd == 0 {
		goto eq
	}
	hs = hq
	ef = hr
	eg = lp
	eh = lq
	ei = lr
	ej = ls
	ek = lt
	el = lu
	em = lv
	en = lw
	eo = lx
	ep = ly
	eq = lz
	er = lA
	es = lB
	et = lC
	eu = lD
	ev = lE
	ew = lF
	ex = lG
	ey = lH
	ez = lI
	e0 = mv
	e1 = mw
u:
	ye = m.G1
	if ye == 0 {
		goto er
	}
	ht = hs
es:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(g == 46) != 0 {
		goto et
	}
eu:
	yi = m.G1
	if yi == 0 {
		goto ev
	}
	eA = ht
	c5 = ef
	c6 = eg
	c7 = eh
	c8 = ei
	c9 = ej
	da = ek
	db = el
	dc = em
	dd = en
	de = eo
	df = ep
	dg = eq
	dh = er
	di = es
	dj = et
	dk = eu
	dl = ev
	dm = ew
	dn = ex
	do = ey
	dp = ez
	du = e0
	dv = e1
i:
	yj = m.G1
	if yj == 0 {
		goto ew
	}
	hu = eA
ex:
	yl = m.G1
	if base.B2i32(yl == 0)|base.B2i32(g == 47) != 0 {
		goto ey
	}
ez:
	yn = m.G1
	if yn == 0 {
		goto eA
	}
	pA = hu
	lJ = c5
	lK = c6
	lL = c7
	lM = c8
	lN = c9
	lO = da
	lP = db
	lQ = dc
	lR = dd
	lS = de
	lT = df
	lU = dg
	lV = dh
	lW = di
	lX = dj
	lY = dk
	lZ = dl
	l3 = dm
	l4 = dn
	l5 = do
	l6 = dp
	mx = du
	my = dv
eB:
	yo = m.G1
	if yo == 0 {
		goto eC
	}
	hv = pA
eD:
	yq = m.G1
	if base.B2i32(yq == 0)|base.B2i32(g == 48) != 0 {
		goto eE
	}
eF:
	ys = m.G1
	if ys == 0 {
		goto eG
	}
	eB = hv
	eC = lJ
	eD = lK
	eE = lL
	eF = lM
	eG = lN
	eH = lO
	eI = lP
	eJ = lQ
	eK = lR
	eL = lS
	eM = lT
	eN = lU
	eO = lV
	eP = lW
	eQ = lX
	eR = lY
	eS = lZ
	eT = l3
	eU = l4
	eV = l5
	eW = l6
	e2 = mx
	e3 = my
j:
	yt = m.G1
	if yt == 0 {
		goto eH
	}
	l7 = eB
eI:
	yv = m.G1
	if base.B2i32(yv == 0)|base.B2i32(g == 49) != 0 {
		goto eJ
	}
eK:
	yx = m.G1
	if yx == 0 {
		goto eL
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 112
	pO = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(Y)))
	pQ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	pR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	pS = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	pT = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	pU = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	pV = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	yH = *(*float64)(unsafe.Add(a, uint32(Y)+32))
	pW = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	pX = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	pY = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	pZ = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	yI = *(*float64)(unsafe.Add(a, uint32(Y)+56))
	p0 = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	p1 = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	p2 = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	p3 = *(*int32)(unsafe.Add(a, uint32(Y)+76))
	p4 = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	p5 = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	p6 = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	p7 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	p8 = *(*int32)(unsafe.Add(a, uint32(Y)+96))
	p9 = *(*int32)(unsafe.Add(a, uint32(Y)+100))
	qa = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	qb = *(*int32)(unsafe.Add(a, uint32(Y)+108))
	qc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f = pP
	aD = qc
	e4 = pQ
	mz = pR
	dw = pS
	mA = pT
	bM = pU
	bN = pV
	bO = pW
	bP = pX
	bQ = pY
	hB = pZ
	bR = p0
	cb = p1
	bS = p2
	bT = p3
	cc = p4
	cd = p5
	ce = p6
	cf = p7
	cg = p8
	ch = p9
	ci = qa
	bU = qb
	b7 = yH
	b8 = yI
	goto R
a:
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yz))) = F
	yA = m.G2
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	*(*int32)(unsafe.Add(a, uint32(yA))) = yC + 4
	yD = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(yD)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = o
	*(*float64)(unsafe.Add(a, uint32(aa)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(aa)+52)) = s
	*(*float64)(unsafe.Add(a, uint32(aa)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(aa)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+108)) = E
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG + 112
	m.StepsLeft = b
	return 0
S:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 4
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	g = qj
	goto T
U:
	mB = m.G0
	mC = mB - 256
	m.G0 = mC
	hC = mB
	e = mC
	goto V
W:
	hD = 0
	qm = m.G1
	if qm == 2 {
		goto eM
	}
	hE = e4
	hF = 36
	e5 = 17197188
	mE = hD
	mF = hD
eN:
	qw = m.G1
	if qw == 2 {
		goto eO
	}
	mG = hD
eP:
	qD = m.G1
	if qD == 0 {
		goto eQ
	}
	hH = mE
	hI = mF
eR:
	qI = m.G1
	mI = 0
	if base.B2i32(qI == mI)|base.B2i32(mG == mI) != 0 {
		goto eS
	}
	mJ = e5
eT:
	qL = m.G1
	if qL == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qV = m.G1
	if qV == 1 {
		h = f
		i = aD
		j = e4
		k = hC
		l = dw
		n = bM
		o = bN
		p = bO
		q = bP
		r = bQ
		s = hB
		t = bR
		u = cb
		v = bS
		w = bT
		x = cc
		y = cd
		z = ce
		A = cf
		B = cg
		C = ch
		D = ci
		E = bU
		G = b7
		H = b8
		F = 0
		goto a
	}
	c = mK
	goto X
eM:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 20
	qq = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(qq)))
	qr = *(*int32)(unsafe.Add(a, uint32(dx)))
	qs = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	qv = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	hE = qr
	hF = qs
	e5 = qt
	mE = qv
	mF = qu
	goto eN
eV:
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = 0
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 4
	qR = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = hE
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = hI
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = hH
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 20
	mK = 0
	goto D
eO:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	mG = qC
	goto eP
eQ:
	qE = m.G0
	hG = qE - 16
	m.G0 = hG
	mH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hG)+12)) = mH
	qF = *(*int32)(unsafe.Add(a, uint32(mH+28)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF+12)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG+328)))
	hH = qH
	hI = hG
	goto eR
eS:
	m.StepsLeft = b - 1
	qJ = Fn4368(m, hH, hE, hF, e5)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		goto eV
	}
	mJ = qJ
	goto eT
eU:
	m.G0 = hI + 16
	mK = mJ
	goto D
Y:
	mL = c + 20
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	mM = qX & 1
	if mM == 0 {
		goto eW
	}
	bV = mL
eX:
	*(*int32)(unsafe.Add(a, uint32(bV)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = 5335732447000657921
	pJ = 0
	*(*int64)(unsafe.Add(a, uint32(bV)+24)) = pJ
	*(*int64)(unsafe.Add(a, uint32(bV)+16)) = pJ
	*(*int64)(unsafe.Add(a, uint32(bV))) = 131
	hJ = bV
	hK = mM
	goto Z
eW:
	qY = *(*int32)(unsafe.Add(a, uint32(mL)))
	bV = qY
	goto eX
aa:
	e6 = 0
	q0 = m.G1
	if q0 == 2 {
		goto eY
	}
	bz = c
	cj = 17197188
	dz = e6
	mN = e6
eZ:
	q9 = m.G1
	if q9 == 2 {
		goto e0
	}
	hL = e6
e1:
	rg = m.G1
	if rg != 0 {
		goto e2
	}
	ck = base.B2i32(bz == 0)
e3:
	rh = m.G1
	if rh == 0 {
		goto e4
	}
	mQ = e6
	e8 = dz
	e9 = ck
e5:
	rj = m.G1
	if rj == 0 {
		goto e6
	}
e7:
	rk = m.G1
	mS = 0
	if base.B2i32(rk == mS)|base.B2i32(hL == mS) != 0 {
		goto e8
	}
e9:
	rm = m.G1
	if rm == 0 {
		goto fa
	}
fb:
	rn = m.G1
	if rn == 0 {
		goto fc
	}
	fa = e8
	fb = e9
v:
	rp = m.G1
	if rp == 0 {
		goto fd
	}
	hN = cj
fe:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(hL == 1) != 0 {
		goto ff
	}
fg:
	rt = m.G1
	if rt == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m1 = 1
	rD = m.G1
	if rD == m1 {
		h = f
		i = aD
		j = hJ
		k = hK
		l = dw
		n = bM
		o = bN
		p = bO
		q = bP
		r = bQ
		s = c
		t = bR
		u = cb
		v = bS
		w = bT
		x = cc
		y = cd
		z = ce
		A = cf
		B = cg
		C = ch
		D = ci
		E = bU
		G = b7
		H = b8
		F = m1
		goto a
	}
	d = m0
	goto ab
eY:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 16
	q4 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q5 = *(*int32)(unsafe.Add(a, uint32(e7)))
	q6 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	q8 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	bz = q5
	cj = q6
	dz = q8
	mN = q7
	goto eZ
F:
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = mZ
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + 4
	rz = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bz
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = mW
	*(*int32)(unsafe.Add(a, uint32(fc)+8)) = mY
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = mX
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC + 16
	m0 = 0
	goto E
e0:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	hL = rf
	goto e1
e2:
	ck = mN
	goto e3
e4:
	if ck != 0 {
		fa = dz
		fb = ck
		goto v
	}
	if bz&3 != 0 {
		fa = dz
		fb = ck
		goto v
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ri&31 != 12 {
		fa = dz
		fb = ck
		goto v
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bz+16)))
	mP = mO & -2
	mQ = mP
	e8 = mO
	e9 = mP
	goto e5
e6:
	hM = mQ
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cj == hM {
		goto fb
	}
	mR = *(*int32)(unsafe.Add(a, uint32(hM+52)))
	if mR != 0 {
		hM = mR
		goto fi
	}
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn3913(m, e9, cj)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		mW = cj
		mX = e8
		mY = e9
		mZ = 0
		goto F
	}
	goto e9
fa:
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	mT = bz + 20
	if e8&1 != 0 {
		goto fj
	}
	ro = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = ro
fk:
	m0 = mU
	goto E
fj:
	mU = mT
	goto fk
fd:
	rq = *(*int32)(unsafe.Add(a, uint32(cj)))
	hN = rq
	goto fe
ff:
	m.StepsLeft = b - 1
	Fn3914(m, bz, hN)
	a = m.M
	b = m.StepsLeft
	mV = 1
	rs = m.G1
	if rs == mV {
		mW = hN
		mX = fa
		mY = fb
		mZ = mV
		goto F
	}
	goto fg
fh:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	fd = base.B2i32(rF&128 == 0)
	goto ad
ae:
	if fd != 0 {
		it = aD
		iu = fd
		iv = dw
		iw = bM
		ix = bN
		iy = bO
		iz = bP
		iA = bQ
		iB = bR
		iC = cb
		iD = bS
		iE = bT
		iF = cc
		iG = cd
		iH = ce
		iI = cf
		iJ = cg
		iK = ch
		iL = ci
		iM = bU
		mf = b7
		mg = b8
		goto bE
	}
	fe = 0
	rH = base.B2i32(f < fe)
	if f < fe {
		dX = f
		fK = aD
		fL = fe
		fM = rH
		fN = bM
		fO = bN
		fP = bO
		fQ = bP
		fR = bQ
		fS = bR
		fT = cb
		fU = bS
		fV = bT
		fW = cc
		fX = cd
		fY = ce
		fZ = cf
		f0 = cg
		f1 = ch
		f2 = ci
		f3 = bU
		hw = b7
		hx = b8
		goto z
	}
	dA = 2
	if f != 0 {
		goto fl
	}
	dB = fe
	hO = dA
fm:
	if uint32(f) <= uint32(dB) {
		hP = dA
		dC = dB
		goto fn
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(dB<<2+aD)))
	hP = rJ
	dC = dB + 1
fn:
	if uint32(f) <= uint32(dC) {
		goto fo
	}
	rK = *(*int32)(unsafe.Add(a, uint32(dC<<2+aD)))
	hQ = rK
	dD = dC + 1
fp:
	if uint32(f) <= uint32(dD) {
		goto fq
	}
	rL = *(*int32)(unsafe.Add(a, uint32(dD<<2+aD)))
	hR = rL
	dE = dD + 1
fr:
	if uint32(f) <= uint32(dE) {
		goto fs
	}
	rM = *(*int32)(unsafe.Add(a, uint32(dE<<2+aD)))
	hS = rM
	dF = dE + 1
ft:
	if uint32(f) <= uint32(dF) {
		goto fu
	}
	rN = *(*int32)(unsafe.Add(a, uint32(dF<<2+aD)))
	hT = rN
	dG = dF + 1
fv:
	if uint32(f) <= uint32(dG) {
		goto fw
	}
	rO = *(*int32)(unsafe.Add(a, uint32(dG<<2+aD)))
	hU = rO
	cl = dG + 1
fx:
	if uint32(f) <= uint32(cl) {
		goto fy
	}
	m2 = cl << 2
	rP = *(*int32)(unsafe.Add(a, uint32(m2+aD)))
	m3 = m2
	ff = cl + 1
	hV = rP
fz:
	rQ = base.B2i32(f != ff)
	if f != ff {
		dX = f
		fK = rQ
		fL = m3
		fM = ff
		fN = bM
		fO = bN
		fP = bO
		fQ = bP
		fR = bQ
		fS = bR
		fT = hP
		fU = bS
		fV = bT
		fW = hO
		fX = hR
		fY = hT
		fZ = hQ
		f0 = hS
		f1 = hV
		f2 = hU
		f3 = bU
		hw = b7
		hx = b8
		goto z
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = dH
	pC = float64(2.299161e+06)
	dI = 1
	a7 = dI
	au = dI
	an = dH
	ak = f
	P = dI
	al = dH
	Q = -9423
	ao = dH
	Z = dH
	R = hP
	S = f
	T = dI
	U = hO
	I = hR
	J = hT
	V = hQ
	K = hS
	L = hV
	N = hU
	O = f - dI
	bg = pC
	a6 = pC
	goto af
fl:
	rI = *(*int32)(unsafe.Add(a, uint32(aD)))
	dB = 1
	hO = rI
	goto fm
fo:
	hQ = 2
	dD = dC
	goto fp
fq:
	hR = dA
	dE = dD
	goto fr
fs:
	hS = 2
	dF = dE
	goto ft
fu:
	hT = dA
	dG = dF
	goto fv
fw:
	hU = 2
	cl = dG
	goto fx
fy:
	m3 = cl
	ff = cl
	hV = dA
	goto fz
ag:
	switch O {
	case 0:
		gw = f
		oL = a7
		oM = au
		gx = an
		dZ = ak
		oN = P
		gy = al
		oO = Q
		gz = ao
		gA = Z
		gB = R
		d0 = S
		oP = T
		d1 = U
		gC = I
		gD = J
		gE = V
		gF = K
		gG = L
		gH = N
		gI = O
		hy = bg
		hz = a6
		goto c9
	case 1:
		kP = f
		bZ = a7
		cH = au
		cI = an
		cJ = ak
		b0 = P
		cK = al
		cL = Q
		cM = ao
		cN = Z
		bn = R
		cO = S
		cP = T
		cQ = U
		cR = I
		cS = J
		cT = V
		cU = K
		cV = L
		cW = N
		cX = O
		ds = bg
		dt = a6
		goto A
	case 2:
		ay = f
		bY = a7
		cD = au
		bu = an
		a8 = ak
		bl = P
		aM = al
		aN = Q
		aO = ao
		ar = Z
		aP = R
		aQ = S
		aR = T
		aS = U
		aT = I
		aU = J
		az = V
		aV = K
		aW = L
		aX = N
		aY = O
		a1 = bg
		a2 = a6
		goto c
	case 3:
		aL = a7
		dV = au
		bD = an
		bk = ak
		aw = al
		ax = ao
		aB = bg
		aC = a6
		goto h
	case 4:
		aK = a7
		dU = au
		bC = an
		aE = ao
		aI = bg
		aJ = a6
		goto f
	case 5:
		nt = a7
		bt = bg
		bi = a6
		goto az
	case 6:
		fk = a7
		ca = bg
		dr = a6
		goto m
	case 7:
	default:
		oS = f
		bo = a7
		at = au
		a4 = an
		d4 = ak
		cY = P
		aZ = al
		a9 = Q
		aA = ao
		aF = Z
		ab = R
		b1 = S
		W = T
		aG = U
		ac = I
		ad = J
		ae = V
		af = K
		ag = L
		ah = N
		ai = O
		pH = bg
		X = a6
		goto dg
	}
	goto ah
ai:
	m4 = 0
	rT = m.G1
	if rT == 2 {
		goto fA
	}
	av = L
	m5 = m4
	b9 = float64(0)
fB:
	r0 = m.G1
	if r0 == 2 {
		goto fC
	}
	cm = m4
fD:
	r7 = m.G1
	if r7 != 0 {
		goto fE
	}
	hX = base.B2i32(av == 0)
fF:
	r8 = m.G1
	if r8 == 0 {
		goto fG
	}
	hY = hX
fH:
	sa = m.G1
	m8 = 0
	if base.B2i32(sa == m8)|base.B2i32(cm == m8) != 0 {
		goto fI
	}
fJ:
	sc = m.G1
	if sc == 0 {
		goto fK
	}
	m9 = hY
fL:
	sd = m.G1
	if sd == 0 {
		goto fM
	}
	cn = m9
fN:
	sf = m.G1
	if sf == 0 {
		goto fO
	}
fP:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(cm == 1) != 0 {
		goto fQ
	}
	l8 = b9
fR:
	si = m.G1
	if si == 0 {
		goto fS
	}
	l9 = l8
fT:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(cm == 2) != 0 {
		goto fU
	}
	ma = l9
fV:
	sl = m.G1
	if sl == 0 {
		goto fW
	}
	mb = ma
fX:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(cm == 3) != 0 {
		goto fY
	}
fZ:
	so = m.G1
	if so == 0 {
		goto f0
	}
	pD = mb
f1:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(cm == 4) != 0 {
		goto f2
	}
	nc = av
f3:
	ss = m.G1
	if ss == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	sC = m.G1
	if sC == 1 {
		h = f
		i = a7
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bg
		H = a6
		F = 2
		goto a
	}
	bh = dq
	goto aj
fA:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 16
	rX = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(rX)))
	rY = *(*int32)(unsafe.Add(a, uint32(hW)))
	rZ = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	yJ = *(*float64)(unsafe.Add(a, uint32(hW)+8))
	av = rY
	m5 = rZ
	b9 = yJ
	goto fB
d:
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(su))) = dK
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 4
	sy = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = av
	*(*int32)(unsafe.Add(a, uint32(hZ)+4)) = dJ
	*(*float64)(unsafe.Add(a, uint32(hZ)+8)) = eX
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB + 16
	dq = float64(0)
	goto b
fC:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 4
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	cm = r6
	goto fD
fE:
	hX = m5
	goto fF
fG:
	if hX == 0 {
		goto f5
	}
f6:
	m6 = 0
	m7 = base.B2i32(av&1 == m6)
	if m7 == m6 {
		goto f7
	}
	hY = m7
	goto fH
f5:
	r9 = base.B2i32(av&3 == 0)
	if av&3 == 0 {
		m9 = r9
		goto fL
	}
	goto f6
f7:
	dq = base.F64_convert_i32_s(av >> 1)
	goto b
fI:
	m.StepsLeft = b - 1
	Fn3930(m, av, 16798671)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		dJ = hY
		eX = b9
		dK = 0
		goto d
	}
	goto fJ
fK:
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	se = *(*int32)(unsafe.Add(a, uint32(av)))
	cn = se&31 - 4
	goto fN
fO:
	switch cn {
	case 0:
		goto f8
	case 1:
		mb = b9
		goto fX
	default:
		pD = b9
		goto f1
	case 6:
	case 11:
		l9 = b9
		goto fT
	}
	goto fP
f8:
	yK = *(*float64)(unsafe.Add(a, uint32(av+12)))
	dq = yK
	goto b
fQ:
	m.StepsLeft = b - 1
	yL = Fn3195(m, av)
	a = m.M
	b = m.StepsLeft
	na = 1
	sh = m.G1
	if sh == na {
		dJ = cn
		eX = b9
		dK = na
		goto d
	}
	l8 = yL
	goto fR
fS:
	dq = l8
	goto b
fU:
	m.StepsLeft = b - 1
	yM = Fn6006(m, av)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		dJ = cn
		eX = l9
		dK = 2
		goto d
	}
	ma = yM
	goto fV
fW:
	dq = ma
	goto b
fY:
	m.StepsLeft = b - 1
	Fn3930(m, av, 16798671)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		dJ = cn
		eX = mb
		dK = 3
		goto d
	}
	goto fZ
f0:
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	nb = 4
	m.StepsLeft = b - 1
	sq = Fn5985(m, av, nb, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	sr = m.G1
	if sr == 1 {
		dJ = cn
		eX = pD
		dK = nb
		goto d
	}
	nc = sq
	goto f3
f4:
	yN = *(*float64)(unsafe.Add(a, uint32(nc+12)))
	dq = yN
	goto b
ak:
	nd = base.F64_ne(bh, bh)
	if nd != 0 {
		h0 = nd
		mc = a6
		goto G
	}
	eY = base.F64_abs(bh)
	ne = base.F64_eq(eY, math.Float64frombits(uint64(0x7ff0000000000000)))
	if ne != 0 {
		fk = ne
		ca = bh
		dr = eY
		goto m
	}
	nf = base.F64_lt(bh, float64(2.298874e+06))
	if nf != 0 {
		h0 = nf
		mc = eY
		goto G
	}
	ng = base.B2i32(base.F64_gt(bh, float64(2.426355e+06)) == 0)
	if base.F64_gt(bh, float64(2.426355e+06)) == 0 {
		fk = ng
		ca = bh
		dr = eY
		goto m
	}
	h0 = ng
	mc = eY
G:
	h1 = h0
	md = mc
	goto al
am:
	dL = 0
	sF = m.G1
	if sF == 2 {
		goto f9
	}
	dN = 16897266
	co = dL
	nh = dL
	ni = dL
	h2 = dL
ga:
	sP = m.G1
	if sP == 2 {
		goto gb
	}
	fg = dL
gc:
	sW = m.G1
	if sW == 0 {
		goto gd
	}
	h3 = nh
	bA = ni
ge:
	s0 = m.G1
	if s0 == 0 {
		goto gf
	}
	fh = h3
gg:
	s1 = m.G1
	nk = 0
	if base.B2i32(s1 == nk)|base.B2i32(fg == nk) != 0 {
		goto gh
	}
	fi = fh
gi:
	s4 = m.G1
	if s4 == 0 {
		goto gj
	}
	fj = h2
gk:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(fg == 1) != 0 {
		goto gl
	}
	h4 = co
gm:
	s9 = m.G1
	if s9 == 0 {
		goto gn
	}
	h5 = dN
	h6 = h4
	h7 = fi
gp:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(fg == 2) != 0 {
		goto gq
	}
H:
	tf = m.G1
	if tf == 0 {
		goto gr
	}
I:
	tp = m.G1
	if tp == 1 {
		h = f
		i = h1
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bh
		H = md
		F = 3
		goto a
	}
	goto an
f9:
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI - 20
	sJ = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sK = *(*int32)(unsafe.Add(a, uint32(dM)))
	sL = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	sM = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	sN = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	sO = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	dN = sK
	co = sO
	nh = sL
	ni = sM
	h2 = sN
	goto ga
w:
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(th))) = ic
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + 4
	tl = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = h8
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = h9
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = ia
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(dO)+16)) = ib
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 20
	goto I
gb:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 4
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	fg = sV
	goto gc
gd:
	sX = m.G0
	nj = sX - 16
	m.G0 = nj
	m.StepsLeft = b - 1
	sY = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	h3 = base.B2i32(sZ&-3 == 0)
	bA = nj
	goto ge
gf:
	if h3 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = co
	fh = bA + 8
	goto gg
gh:
	m.StepsLeft = b - 1
	s2 = Fn8720(m, fh)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		h8 = dN
		h9 = co
		ia = fh
		ib = h2
		ic = 0
		goto w
	}
	fi = s2
	goto gi
gj:
	s5 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	fj = s5
	goto gk
gl:
	m.StepsLeft = b - 1
	s7 = Fn3894(m, 0, fi, fj, dN, co)
	a = m.M
	b = m.StepsLeft
	nl = 1
	s8 = m.G1
	if s8 == nl {
		h8 = dN
		h9 = co
		ia = fi
		ib = fj
		ic = nl
		goto w
	}
	h4 = s7
	goto gm
gn:
	ta = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = h4
	tb = *(*int32)(unsafe.Add(a, _consts[2]))
	h5 = ta
	h6 = tb
	h7 = bA + 12
	goto gp
gq:
	nm = 1
	m.StepsLeft = b - 1
	td = Fn8603(m, h5, h6, nm, h7)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == nm {
		h8 = h5
		h9 = h6
		ia = h7
		ib = fj
		ic = 2
		goto w
	}
	goto H
gr:
	m.G0 = bA + 16
	goto I
ao:
	pE = bh
	goto ap
aq:
	fl = fk
	goto ar
as:
	m.StepsLeft = b - 1
	tt = Fn375(m, N, fl)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		h = f
		i = fl
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = ca
		H = dr
		F = 4
		goto a
	}
	fm = tt
	goto at
au:
	if fm != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = 0
	goto av
aw:
	dP = 0
	tx = m.G1
	if tx == 2 {
		goto gs
	}
	dR = 16897321
	cp = dP
	nn = dP
	no = dP
	id = dP
gt:
	tH = m.G1
	if tH == 2 {
		goto gu
	}
	fn = dP
gv:
	tO = m.G1
	if tO == 0 {
		goto gw
	}
	ie = nn
	bB = no
gx:
	tS = m.G1
	if tS == 0 {
		goto gy
	}
	fo = ie
gz:
	tT = m.G1
	nq = 0
	if base.B2i32(tT == nq)|base.B2i32(fn == nq) != 0 {
		goto gA
	}
	fp = fo
gB:
	tW = m.G1
	if tW == 0 {
		goto gC
	}
	fq = id
gD:
	tY = m.G1
	if base.B2i32(tY == 0)|base.B2i32(fn == 1) != 0 {
		goto gE
	}
	ig = cp
gF:
	t1 = m.G1
	if t1 == 0 {
		goto gG
	}
	ih = dR
	ii = ig
	ij = fp
gH:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(fn == 2) != 0 {
		goto gI
	}
J:
	t7 = m.G1
	if t7 == 0 {
		goto gJ
	}
K:
	uh = m.G1
	if uh == 1 {
		h = f
		i = fm
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = ca
		H = dr
		F = 5
		goto a
	}
	goto y
gs:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 20
	tB = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(tB)))
	tC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	tD = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	tE = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	tF = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	tG = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	dR = tC
	cp = tG
	nn = tD
	no = tE
	id = tF
	goto gt
x:
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = io
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc + 4
	ud = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = ik
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = il
	*(*int32)(unsafe.Add(a, uint32(dS)+8)) = im
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(dS)+16)) = in
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug + 20
	goto K
gu:
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK - 4
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	fn = tN
	goto gv
gw:
	tP = m.G0
	np = tP - 16
	m.G0 = np
	m.StepsLeft = b - 1
	tQ = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	ie = base.B2i32(tR&-3 == 0)
	bB = np
	goto gx
gy:
	if ie != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = cp
	fo = bB + 8
	goto gz
gA:
	m.StepsLeft = b - 1
	tU = Fn8720(m, fo)
	a = m.M
	b = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		ik = dR
		il = cp
		im = fo
		in = id
		io = 0
		goto x
	}
	fp = tU
	goto gB
gC:
	tX = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	fq = tX
	goto gD
gE:
	m.StepsLeft = b - 1
	tZ = Fn3894(m, 0, fp, fq, dR, cp)
	a = m.M
	b = m.StepsLeft
	nr = 1
	t0 = m.G1
	if t0 == nr {
		ik = dR
		il = cp
		im = fp
		in = fq
		io = nr
		goto x
	}
	ig = tZ
	goto gF
gG:
	t2 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ig
	t3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ih = t2
	ii = t3
	ij = bB + 12
	goto gH
gI:
	ns = 1
	m.StepsLeft = b - 1
	t5 = Fn8603(m, ih, ii, ns, ij)
	a = m.M
	b = m.StepsLeft
	t6 = m.G1
	if t6 == ns {
		ik = ih
		il = ii
		im = ij
		in = fq
		io = 2
		goto x
	}
	goto J
gJ:
	m.G0 = bB + 16
	goto K
ax:
	pF = dr
	goto ay
aA:
	uk = *(*int32)(unsafe.Add(a, _consts[3]))
	fr = uk
	goto aB
aC:
	m.StepsLeft = b - 1
	um = Fn5966(m, J, fr)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == 1 {
		h = f
		i = fr
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bt
		H = bi
		F = 6
		goto a
	}
	fs = um
	goto aD
aE:
	up = base.B2i32(fs&-3 == 0)
	if fs&-3 == 0 {
		of = f
		og = up
		iN = au
		iO = an
		iP = ak
		iQ = P
		iR = al
		iS = Q
		iT = ao
		iU = Z
		iV = R
		iW = S
		iX = T
		iY = U
		iZ = I
		i0 = J
		i1 = V
		i2 = K
		i3 = L
		i4 = N
		i5 = O
		mh = bt
		mi = bi
		goto bN
	}
	ft = e + 252
	goto aF
aG:
	m.StepsLeft = b - 1
	ur = Fn376(m, J, ft)
	a = m.M
	b = m.StepsLeft
	us = m.G1
	if us == 1 {
		h = f
		i = ft
		j = d
		k = au
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bt
		H = bi
		F = 7
		goto a
	}
	cq = ur
	goto aH
aI:
	fu = au
	goto aJ
aL:
	m.StepsLeft = b - 1
	uw = Fn5792(m, cq)
	a = m.M
	b = m.StepsLeft
	ux = m.G1
	if ux == 1 {
		h = f
		i = cq
		j = d
		k = fu
		l = an
		n = ak
		o = P
		p = al
		q = Q
		r = ao
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bt
		H = bi
		F = 8
		goto a
	}
	nv = uw
	goto aM
aN:
	nw = *(*int32)(unsafe.Add(a, uint32(e)+252))
	a3 = nw
	ip = base.B2i32(nw == 0)
	goto aO
aP:
	if ip != 0 {
		goto L
	}
	if a3&3 != 0 {
		goto L
	}
	uA = *(*int32)(unsafe.Add(a, uint32(a3)))
	cr = an
	nB = uA & 31
gK:
	nC = nB - 10
	switch nC {
	case 0:
		dT = nC
		ct = cr
		goto e
	default:
	case 5:
		goto gL
	case 11:
		goto gM
	}
gN:
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = 1
	uB = *(*int32)(unsafe.Add(a, _consts[4]))
	fv = uB
	cs = e + 208
	goto aQ
gL:
	nE = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	nF = base.B2i32(nE != 1)
	if nE != 1 {
		dT = nF
		ct = cr
		goto e
	}
	aK = 1
	dU = nF
	bC = cr
	aE = bW
	aI = bt
	aJ = bi
	goto f
gM:
	nD = base.B2i32(2 <= uint32(a3))
	if 2 <= uint32(a3) {
		dT = nD
		ct = cr
		goto e
	}
	aK = 1
	dU = nD
	bC = cr
	aE = bW
	aI = bt
	aJ = bi
	goto f
L:
	nx = base.I32_rotl(a3, int32(31))
	ny = base.B2i32(5 < uint32(nx))
	nz = 1
	if nz<<(uint(nx)%32)&43 != 0 {
		goto gO
	}
	nA = nz
gP:
	if nA == 0 {
		goto gN
	}
	cr = ny
	nB = a3&1 | 20
	goto gK
gO:
	nA = ny
	goto gP
aR:
	nG = 1
	m.StepsLeft = b - 1
	uD = Fn8516(m, a3, fv, nG, cs)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == nG {
		h = f
		i = a3
		j = d
		k = fv
		l = cs
		n = ak
		o = P
		p = al
		q = Q
		r = bW
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = bt
		H = bi
		F = 9
		goto a
	}
	fw = uD
	goto aS
aT:
	nH = base.B2i32(fw == 0)
	if fw == 0 {
		dT = nH
		ct = cs
		goto e
	}
	aK = 1
	dU = nH
	bC = cs
	aE = bW
	aI = bt
	aJ = bi
	goto f
aU:
	me = *(*float64)(unsafe.Add(a, _consts[5]))
	iq = base.F64_lt(me, base.F64_convert_i32_u(f))
	if iq != 0 {
		oh = f
		i6 = a3
		i7 = iq
		i8 = ct
		i9 = ak
		ja = P
		jb = al
		jc = Q
		jd = bW
		je = Z
		jf = R
		jg = S
		jh = T
		ji = U
		jj = I
		jk = J
		jl = V
		jm = K
		jn = L
		jo = N
		jp = O
		mj = me
		mk = bi
		goto bT
	}
	nI = iq
	pG = me
	goto aV
aW:
	uI = *(*int32)(unsafe.Add(a, _consts[3]))
	fx = uI
	goto aX
aY:
	m.StepsLeft = b - 1
	uK = Fn5966(m, K, fx)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		h = f
		i = aK
		j = d
		k = fx
		l = bC
		n = ak
		o = P
		p = al
		q = Q
		r = aE
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aI
		H = aJ
		F = 10
		goto a
	}
	fy = uK
	goto aZ
a0:
	uN = base.B2i32(fy&-3 == 0)
	if fy&-3 == 0 {
		oi = f
		oj = aK
		jq = uN
		jr = bC
		js = ak
		jt = P
		ju = al
		jv = Q
		jw = aE
		jx = Z
		jy = R
		jz = S
		jA = T
		jB = U
		jC = I
		jD = J
		jE = V
		jF = K
		jG = L
		jH = N
		jI = O
		ml = aI
		mm = aJ
		goto bZ
	}
	fz = e + 252
	goto a1
a2:
	m.StepsLeft = b - 1
	uP = Fn377(m, K, fz)
	a = m.M
	b = m.StepsLeft
	uQ = m.G1
	if uQ == 1 {
		h = f
		i = aK
		j = d
		k = fz
		l = bC
		n = ak
		o = P
		p = al
		q = Q
		r = aE
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aI
		H = aJ
		F = 11
		goto a
	}
	cu = uP
	goto a3
a4:
	fA = bC
	goto a5
a7:
	m.StepsLeft = b - 1
	uU = Fn5792(m, cu)
	a = m.M
	b = m.StepsLeft
	uV = m.G1
	if uV == 1 {
		h = f
		i = aK
		j = d
		k = cu
		l = fA
		n = ak
		o = P
		p = al
		q = Q
		r = aE
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aI
		H = aJ
		F = 12
		goto a
	}
	nK = uU
	goto a8
a9:
	nL = *(*int32)(unsafe.Add(a, uint32(e)+252))
	ap = nL
	ir = base.B2i32(nL == 0)
	goto ba
bb:
	if ir != 0 {
		goto M
	}
	if ap&3 != 0 {
		goto M
	}
	uY = *(*int32)(unsafe.Add(a, uint32(ap)))
	cv = ak
	nQ = uY & 31
gQ:
	nR = nQ - 10
	switch nR {
	case 0:
		cx = nR
		cy = cv
		goto g
	default:
	case 5:
		goto gR
	case 11:
		goto gS
	}
gT:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 1
	uZ = *(*int32)(unsafe.Add(a, _consts[4]))
	fB = uZ
	cw = e + 192
	goto bc
gR:
	nT = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	nU = base.B2i32(nT != 1)
	if nT != 1 {
		cx = nU
		cy = cv
		goto g
	}
	aL = aK
	dV = ap
	bD = nU
	bk = cv
	aw = bX
	ax = aE
	aB = aI
	aC = aJ
	goto h
gS:
	nS = base.B2i32(2 <= uint32(ap))
	if 2 <= uint32(ap) {
		cx = nS
		cy = cv
		goto g
	}
	aL = aK
	dV = ap
	bD = nS
	bk = cv
	aw = bX
	ax = aE
	aB = aI
	aC = aJ
	goto h
M:
	nM = base.I32_rotl(ap, int32(31))
	nN = base.B2i32(5 < uint32(nM))
	nO = 1
	if nO<<(uint(nM)%32)&43 != 0 {
		goto gU
	}
	nP = nO
gV:
	if nP == 0 {
		goto gT
	}
	cv = nN
	nQ = ap&1 | 20
	goto gQ
gU:
	nP = nN
	goto gV
bd:
	nV = 1
	m.StepsLeft = b - 1
	u1 = Fn8516(m, ap, fB, nV, cw)
	a = m.M
	b = m.StepsLeft
	u2 = m.G1
	if u2 == nV {
		h = f
		i = aK
		j = d
		k = ap
		l = fB
		n = cw
		o = P
		p = bX
		q = Q
		r = aE
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aI
		H = aJ
		F = 13
		goto a
	}
	fC = u1
	goto be
bf:
	nW = base.B2i32(fC == 0)
	if fC == 0 {
		cx = nW
		cy = cw
		goto g
	}
	aL = aK
	dV = ap
	bD = nW
	bk = cw
	aw = bX
	ax = aE
	aB = aI
	aC = aJ
	goto h
bg:
	nX = base.B2i32(6 <= uint32(f))
	if 6 <= uint32(f) {
		ok = f
		jJ = ap
		jK = nX
		jL = cx
		jM = cy
		jN = P
		jO = bX
		jP = Q
		jQ = aE
		jR = Z
		jS = R
		jT = S
		jU = T
		jV = U
		jW = I
		jX = J
		jY = V
		jZ = K
		j0 = L
		j1 = N
		j2 = O
		mn = aI
		mo = aJ
		goto b5
	}
	nY = ap
	nZ = nX
	goto bh
bi:
	u6 = *(*int32)(unsafe.Add(a, _consts[3]))
	fD = u6
	goto bj
bk:
	m.StepsLeft = b - 1
	u8 = Fn5966(m, I, fD)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == 1 {
		h = f
		i = aL
		j = d
		k = fD
		l = bD
		n = bk
		o = P
		p = aw
		q = Q
		r = ax
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aB
		H = aC
		F = 14
		goto a
	}
	fE = u8
	goto bl
bm:
	vb = base.B2i32(fE&-3 == 0)
	if fE&-3 == 0 {
		ol = f
		om = aL
		j3 = vb
		j4 = bD
		j5 = bk
		j6 = P
		j7 = aw
		j8 = Q
		j9 = ax
		ka = Z
		kb = R
		kc = S
		kd = T
		ke = U
		kf = I
		kg = J
		kh = V
		ki = K
		kj = L
		kk = N
		kl = O
		mp = aB
		mq = aC
		goto cb
	}
	fF = e + 252
	goto bn
bo:
	m.StepsLeft = b - 1
	vd = Fn378(m, I, fF)
	a = m.M
	b = m.StepsLeft
	ve = m.G1
	if ve == 1 {
		h = f
		i = aL
		j = d
		k = fF
		l = bD
		n = bk
		o = P
		p = aw
		q = Q
		r = ax
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aB
		H = aC
		F = 15
		goto a
	}
	cz = vd
	goto bp
bq:
	fG = bD
	goto br
bt:
	m.StepsLeft = b - 1
	vi = Fn5792(m, cz)
	a = m.M
	b = m.StepsLeft
	vj = m.G1
	if vj == 1 {
		h = f
		i = aL
		j = d
		k = cz
		l = fG
		n = bk
		o = P
		p = aw
		q = Q
		r = ax
		s = c
		t = Z
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aB
		H = aC
		F = 16
		goto a
	}
	n1 = vi
	goto bu
bv:
	n2 = *(*int32)(unsafe.Add(a, uint32(e)+252))
	aq = n2
	is = base.B2i32(n2 == 0)
	goto bw
bx:
	if is != 0 {
		goto N
	}
	if aq&3 != 0 {
		goto N
	}
	vm = *(*int32)(unsafe.Add(a, uint32(aq)))
	cA = bk
	n7 = vm & 31
gW:
	n8 = n7 - 10
	switch n8 {
	case 0:
		cB = n8
		cC = cA
		goto n
	default:
	case 5:
		goto gX
	case 11:
		goto gY
	}
gZ:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	vn = *(*int32)(unsafe.Add(a, _consts[4]))
	fH = vn
	dW = e + 176
	goto by
gX:
	oa = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	ob = base.B2i32(oa != 1)
	if oa != 1 {
		cB = ob
		cC = cA
		goto n
	}
	ay = f
	bY = aL
	cD = aq
	bu = ob
	a8 = cA
	bl = P
	aM = aw
	aN = Q
	aO = ax
	ar = bE
	aP = R
	aQ = S
	aR = T
	aS = U
	aT = I
	aU = J
	az = V
	aV = K
	aW = L
	aX = N
	aY = O
	a1 = aB
	a2 = aC
	goto c
gY:
	n9 = base.B2i32(uint32(aq) < 2)
	if uint32(aq) < 2 {
		ay = f
		bY = aL
		cD = aq
		bu = n9
		a8 = cA
		bl = P
		aM = aw
		aN = Q
		aO = ax
		ar = bE
		aP = R
		aQ = S
		aR = T
		aS = U
		aT = I
		aU = J
		az = V
		aV = K
		aW = L
		aX = N
		aY = O
		a1 = aB
		a2 = aC
		goto c
	}
	cB = n9
	cC = cA
	goto n
N:
	n3 = base.I32_rotl(aq, int32(31))
	n4 = base.B2i32(5 < uint32(n3))
	n5 = 1
	if n5<<(uint(n3)%32)&43 != 0 {
		goto g0
	}
	n6 = n5
g1:
	if n6 == 0 {
		goto gZ
	}
	cA = n4
	n7 = aq&1 | 20
	goto gW
g0:
	n6 = n4
	goto g1
bz:
	oc = 1
	m.StepsLeft = b - 1
	vp = Fn8516(m, aq, fH, oc, dW)
	a = m.M
	b = m.StepsLeft
	vq = m.G1
	if vq == oc {
		h = f
		i = aL
		j = d
		k = aq
		l = fH
		n = dW
		o = P
		p = aw
		q = Q
		r = ax
		s = c
		t = bE
		u = R
		v = S
		w = T
		x = U
		y = I
		z = J
		A = V
		B = K
		C = L
		D = N
		E = O
		G = aB
		H = aC
		F = 17
		goto a
	}
	fI = vp
	goto bA
bB:
	od = vr
	goto bC
bD:
	oe = base.B2i32(5 <= uint32(f))
	if 5 <= uint32(f) {
		on = f
		km = aq
		kn = oe
		ko = cB
		kp = cC
		kq = P
		kr = aw
		ks = Q
		kt = ax
		ku = bE
		kv = R
		kw = S
		kx = T
		ky = U
		kz = I
		kA = J
		kB = V
		kC = K
		kD = L
		kE = N
		kF = O
		mr = aB
		ms = aC
		goto ch
	}
	ay = f
	bY = aq
	cD = oe
	bu = cB
	a8 = cC
	bl = P
	aM = aw
	aN = Q
	aO = ax
	ar = bE
	aP = R
	aQ = S
	aR = T
	aS = U
	aT = I
	aU = J
	az = V
	aV = K
	aW = L
	aX = N
	aY = O
	a1 = aB
	a2 = aC
	goto c
bF:
	vu = *(*int32)(unsafe.Add(a, _consts[6]))
	fJ = vu
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3887(m, fJ, 16896188, 0)
	a = m.M
	b = m.StepsLeft
	vw = m.G1
	if vw == 1 {
		h = fJ
		i = it
		j = d
		k = iu
		l = iv
		n = iw
		o = ix
		p = iy
		q = iz
		r = iA
		s = c
		t = iB
		u = iC
		v = iD
		w = iE
		x = iF
		y = iG
		z = iH
		A = iI
		B = iJ
		C = iK
		D = iL
		E = iM
		G = mf
		H = mg
		F = 18
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	m.StepsLeft = b - 1
	Fn8492(m, dX, 0, 8)
	a = m.M
	b = m.StepsLeft
	vz = m.G1
	if vz == 1 {
		h = dX
		i = fK
		j = d
		k = fL
		l = fM
		n = fN
		o = fO
		p = fP
		q = fQ
		r = fR
		s = c
		t = fS
		u = fT
		v = fU
		w = fV
		x = fW
		y = fX
		z = fY
		A = fZ
		B = f0
		C = f1
		D = f2
		E = f3
		G = hw
		H = hx
		F = 19
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 16890793
	vC = *(*int32)(unsafe.Add(a, _consts[6]))
	f4 = vC
	f5 = e - -64
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn3887(m, f4, 16967051, f5)
	a = m.M
	b = m.StepsLeft
	vE = m.G1
	if vE == 1 {
		h = f4
		i = f5
		j = d
		k = iN
		l = iO
		n = iP
		o = iQ
		p = iR
		q = iS
		r = iT
		s = c
		t = iU
		u = iV
		v = iW
		w = iX
		x = iY
		y = iZ
		z = i0
		A = i1
		B = i2
		C = i3
		D = i4
		E = i5
		G = mh
		H = mi
		F = 20
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	vH = *(*int32)(unsafe.Add(a, _consts[7]))
	f6 = vH
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn3887(m, f6, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	vJ = m.G1
	if vJ == 1 {
		h = f6
		i = i6
		j = d
		k = i7
		l = i8
		n = i9
		o = ja
		p = jb
		q = jc
		r = jd
		s = c
		t = je
		u = jf
		v = jg
		w = jh
		x = ji
		y = jj
		z = jk
		A = jl
		B = jm
		C = jn
		D = jo
		E = jp
		G = mj
		H = mk
		F = 21
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 16866808
	vM = *(*int32)(unsafe.Add(a, _consts[6]))
	f7 = vM
	f8 = e + 80
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn3887(m, f7, 16967051, f8)
	a = m.M
	b = m.StepsLeft
	vO = m.G1
	if vO == 1 {
		h = f7
		i = f8
		j = d
		k = jq
		l = jr
		n = js
		o = jt
		p = ju
		q = jv
		r = jw
		s = c
		t = jx
		u = jy
		v = jz
		w = jA
		x = jB
		y = jC
		z = jD
		A = jE
		B = jF
		C = jG
		D = jH
		E = jI
		G = ml
		H = mm
		F = 22
		goto a
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	vR = *(*int32)(unsafe.Add(a, _consts[7]))
	f9 = vR
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn3887(m, f9, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == 1 {
		h = f9
		i = jJ
		j = d
		k = jK
		l = jL
		n = jM
		o = jN
		p = jO
		q = jP
		r = jQ
		s = c
		t = jR
		u = jS
		v = jT
		w = jU
		x = jV
		y = jW
		z = jX
		A = jY
		B = jZ
		C = j0
		D = j1
		E = j2
		G = mn
		H = mo
		F = 23
		goto a
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 16819813
	vW = *(*int32)(unsafe.Add(a, _consts[6]))
	ga = vW
	gb = e + 96
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn3887(m, ga, 16967051, gb)
	a = m.M
	b = m.StepsLeft
	vY = m.G1
	if vY == 1 {
		h = ga
		i = gb
		j = d
		k = j3
		l = j4
		n = j5
		o = j6
		p = j7
		q = j8
		r = j9
		s = c
		t = ka
		u = kb
		v = kc
		w = kd
		x = ke
		y = kf
		z = kg
		A = kh
		B = ki
		C = kj
		D = kk
		E = kl
		G = mp
		H = mq
		F = 24
		goto a
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	v1 = *(*int32)(unsafe.Add(a, _consts[7]))
	gc = v1
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn3887(m, gc, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	v3 = m.G1
	if v3 == 1 {
		h = gc
		i = km
		j = d
		k = kn
		l = ko
		n = kp
		o = kq
		p = kr
		q = ks
		r = kt
		s = c
		t = ku
		u = kv
		v = kw
		w = kx
		x = ky
		y = kz
		z = kA
		A = kB
		B = kC
		C = kD
		D = kE
		E = kF
		G = mr
		H = ms
		F = 25
		goto a
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	v6 = *(*int32)(unsafe.Add(a, _consts[3]))
	gd = v6
	bm = bY
	goto co
cp:
	m.StepsLeft = b - 1
	v8 = Fn5966(m, az, gd)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		h = ay
		i = gd
		j = d
		k = bm
		l = bu
		n = a8
		o = bl
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 26
		goto a
	}
	kG = v8
	goto cq
cr:
	ge = kG
	goto cs
ct:
	if ge != 0 {
		oD = ge
		kI = bu
		kJ = a8
		kK = bl
		goto cL
	}
	gf = e + 252
	goto cu
cv:
	m.StepsLeft = b - 1
	wd = Fn347(m, az, gf)
	a = m.M
	b = m.StepsLeft
	we = m.G1
	if we == 1 {
		h = ay
		i = gf
		j = d
		k = bm
		l = bu
		n = a8
		o = bl
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 27
		goto a
	}
	cE = wd
	goto cw
cx:
	gg = bu
	goto cy
cA:
	m.StepsLeft = b - 1
	wi = Fn5792(m, cE)
	a = m.M
	b = m.StepsLeft
	wj = m.G1
	if wj == 1 {
		h = ay
		i = cE
		j = d
		k = bm
		l = gg
		n = a8
		o = bl
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 28
		goto a
	}
	op = wi
	goto cB
cC:
	oq = *(*int32)(unsafe.Add(a, uint32(e)+252))
	kH = base.B2i32(oq == 0)
	as = oq
	goto cD
cE:
	if kH != 0 {
		goto O
	}
	if as&3 != 0 {
		goto O
	}
	wm = *(*int32)(unsafe.Add(a, uint32(as)))
	cF = a8
	ov = wm & 31
g2:
	ow = ov - 10
	switch ow {
	case 0:
		gj = ow
		cG = cF
		goto p
	default:
	case 5:
		goto g3
	case 11:
		goto g4
	}
g5:
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 1
	wn = *(*int32)(unsafe.Add(a, _consts[4]))
	gh = wn
	dY = e + 160
	goto cF
g3:
	oy = *(*int32)(unsafe.Add(a, uint32(as+12)))
	oz = base.B2i32(oy != 1)
	if oy != 1 {
		gj = oz
		cG = cF
		goto p
	}
	gn = ay
	gp = bF
	gq = oz
	gr = cF
	gs = as
	goto o
g4:
	ox = base.B2i32(uint32(as) < 2)
	if uint32(as) < 2 {
		gn = ay
		gp = bF
		gq = ox
		gr = cF
		gs = as
		goto o
	}
	gj = ox
	cG = cF
	goto p
O:
	or = base.I32_rotl(as, int32(31))
	os = base.B2i32(5 < uint32(or))
	ot = 1
	if ot<<(uint(or)%32)&43 != 0 {
		goto g6
	}
	ou = ot
g7:
	if ou == 0 {
		goto g5
	}
	cF = os
	ov = as&1 | 20
	goto g2
g6:
	ou = os
	goto g7
cG:
	oA = 1
	m.StepsLeft = b - 1
	wp = Fn8516(m, as, gh, oA, dY)
	a = m.M
	b = m.StepsLeft
	wq = m.G1
	if wq == oA {
		h = ay
		i = bF
		j = d
		k = bm
		l = gh
		n = dY
		o = as
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 29
		goto a
	}
	gi = wp
	goto cH
cI:
	oB = wr
	goto cJ
cK:
	oC = base.B2i32(4 <= uint32(ay))
	if 4 <= uint32(ay) {
		oE = oC
		kL = bF
		kM = ar
		kN = cG
		kO = as
		goto cR
	}
	kP = oC
	bZ = bF
	cH = bm
	cI = ar
	cJ = cG
	b0 = as
	cK = aM
	cL = aN
	cM = aO
	cN = ar
	bn = aP
	cO = aQ
	cP = aR
	cQ = aS
	cR = aT
	cS = aU
	cT = az
	cU = aV
	cV = aW
	cW = aX
	cX = aY
	ds = a1
	dt = a2
	goto A
cM:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 16781573
	wu = *(*int32)(unsafe.Add(a, _consts[6]))
	gk = wu
	gl = e + 112
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn3887(m, gk, 16967051, gl)
	a = m.M
	b = m.StepsLeft
	ww = m.G1
	if ww == 1 {
		h = gk
		i = gl
		j = d
		k = bm
		l = kI
		n = kJ
		o = kK
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 30
		goto a
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	wz = *(*int32)(unsafe.Add(a, _consts[7]))
	gm = wz
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn3887(m, gm, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		h = gm
		i = kL
		j = d
		k = bm
		l = kM
		n = kN
		o = kO
		p = aM
		q = aN
		r = aO
		s = c
		t = ar
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		z = aU
		A = az
		B = aV
		C = aW
		D = aX
		E = aY
		G = a1
		H = a2
		F = 31
		goto a
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	oF = ar
	oG = bm
	goto cY
cZ:
	wF = *(*int32)(unsafe.Add(a, _consts[3]))
	gt = wF
	goto c0
c1:
	m.StepsLeft = b - 1
	wH = Fn5966(m, bn, gt)
	a = m.M
	b = m.StepsLeft
	wI = m.G1
	if wI == 1 {
		h = gt
		i = bZ
		j = d
		k = cH
		l = cI
		n = cJ
		o = b0
		p = cK
		q = cL
		r = cM
		s = c
		t = cN
		u = bn
		v = cO
		w = cP
		x = cQ
		y = cR
		z = cS
		A = cT
		B = cU
		C = cV
		D = cW
		E = cX
		G = ds
		H = dt
		F = 32
		goto a
	}
	gu = wH
	goto c2
c3:
	wK = base.B2i32(gu&-3 == 0)
	if gu&-3 == 0 {
		pw = wK
		px = bZ
		k5 = cH
		k6 = cI
		k7 = cJ
		k8 = b0
		k9 = cK
		la = cL
		lb = cM
		lc = c
		ld = cN
		le = bn
		lf = cO
		lg = cP
		lh = cQ
		li = cR
		lj = cS
		lk = cT
		ll = cU
		lm = cV
		ln = cW
		lo = cX
		mt = ds
		mu = dt
		goto ef
	}
	gv = base.B2i32(bn&1 == 0)
	goto c4
c5:
	wM = m.G1
	if base.B2i32(wM == 0)|base.B2i32(g == 33) != 0 {
		goto g8
	}
	oH = gv
g9:
	oI = oH
	goto c6
g8:
	m.StepsLeft = b - 1
	wN = Fn5792(m, bn)
	a = m.M
	b = m.StepsLeft
	wO = m.G1
	if wO == 1 {
		h = gv
		i = bZ
		j = d
		k = cH
		l = cI
		n = cJ
		o = b0
		p = cK
		q = cL
		r = cM
		s = c
		t = cN
		u = bn
		v = cO
		w = cP
		x = cQ
		y = cR
		z = cS
		A = cT
		B = cU
		C = cV
		D = cW
		E = cX
		G = ds
		H = dt
		F = 33
		goto a
	}
	oH = wN
	goto g9
c7:
	oJ = bZ
	oK = b0
	goto c8
da:
	wR = *(*int32)(unsafe.Add(a, _consts[3]))
	gJ = gw
	gK = d0
	d2 = wR
	d3 = d1
	gL = dZ
	goto db
dc:
	m.StepsLeft = b - 1
	wT = Fn5966(m, d3, d2)
	a = m.M
	b = m.StepsLeft
	wU = m.G1
	if wU == 1 {
		h = gw
		i = gJ
		j = d
		k = gK
		l = gx
		n = dZ
		o = d2
		p = gy
		q = d3
		r = gz
		s = c
		t = gA
		u = gB
		v = d0
		w = gL
		x = d1
		y = gC
		z = gD
		A = gE
		B = gF
		C = gG
		D = gH
		E = gI
		G = hy
		H = hz
		F = 34
		goto a
	}
	gM = wT
	goto dd
de:
	oQ = base.B2i32(gM&-3 == 0)
	if gM&-3 == 0 {
		py = oQ
		pz = gJ
		lp = gK
		lq = gx
		lr = dZ
		ls = d2
		lt = gy
		lu = d3
		lv = gz
		lw = c
		lx = gA
		ly = gB
		lz = d0
		lA = gL
		lB = d1
		lC = gC
		lD = gD
		lE = gE
		lF = gF
		lG = gG
		lH = gH
		lI = gI
		mv = hy
		mw = hz
		goto el
	}
	oR = oQ
	goto df
dh:
	gN = base.F64_eq(base.F64_abs(X), math.Float64frombits(uint64(0x7ff0000000000000)))
	eZ = X
	goto di
dj:
	if gN != 0 {
		gS = gN
		d5 = d4
		am = eZ
		goto q
	}
	gO = a9 & 1
	goto dk
dl:
	if gO != 0 {
		oU = gO
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 1
	gP = e + 48
	goto dm
dn:
	oT = 1
	m.StepsLeft = b - 1
	w0 = Fn8516(m, a9, 60, oT, gP)
	a = m.M
	b = m.StepsLeft
	w1 = m.G1
	if w1 == oT {
		h = gP
		i = bo
		j = d
		k = at
		l = a4
		n = d4
		o = cY
		p = aZ
		q = a9
		r = aA
		s = c
		t = aF
		u = ab
		v = b1
		w = W
		x = aG
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = eZ
		H = X
		F = 35
		goto a
	}
	kQ = w0
	goto do
dp:
	if kQ != 0 {
		goto ha
	}
	kR = 18699048
hb:
	yO = *(*float64)(unsafe.Add(a, uint32(kR)))
	gS = kR
	d5 = d4
	am = yO
	goto q
ha:
	kR = 18699040
	goto hb
dr:
	gQ = a9 >> 1
	gR = base.B2i32(1581 < gQ)
	if gR == 0 {
		goto hc
	}
	oV = base.B2i32(uint32(gQ) < 1931)
	if uint32(gQ) < 1931 {
		kV = oV
		c3 = bo
		a5 = at
		bx = a4
		kW = gR
		kX = cY
		bq = aZ
		bc = a9
		a0 = aA
		kY = b1
		bj = eZ
		goto C
	}
	yQ = *(*float64)(unsafe.Add(a, _consts[8]))
	oW = oV
	oX = gR
	pI = yQ
	goto ds
hc:
	yP = *(*float64)(unsafe.Add(a, _consts[5]))
	gS = gQ
	d5 = gR
	am = yP
	goto q
dt:
	w5 = base.B2i32(base.F64_lt(am, float64(0)) == 0)
	if base.F64_lt(am, float64(0)) == 0 {
		kV = w5
		c3 = bo
		a5 = at
		bx = a4
		kW = d5
		kX = cY
		bq = aZ
		bc = a9
		a0 = aA
		kY = b1
		bj = am
		goto C
	}
	gT = e + 244
	bv = e + 240
	goto du
dv:
	m.StepsLeft = b - 1
	Fn344(m, a9, float64(-1), gT, bv)
	a = m.M
	b = m.StepsLeft
	w7 = m.G1
	if w7 == 1 {
		h = gT
		i = bo
		j = d
		k = at
		l = a4
		n = bv
		o = cY
		p = aZ
		q = a9
		r = aA
		s = c
		t = aF
		u = ab
		v = b1
		w = W
		x = aG
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = am
		H = X
		F = 36
		goto a
	}
	goto dw
dx:
	if bo < 0 {
		goto hd
	}
	ba = bo
he:
	w9 = base.B2i32(uint32(ba-13) < 4294967284)
	if uint32(ba-13) < 4294967284 {
		hs = w9
		ef = bo
		eg = at
		eh = a4
		ei = bv
		ej = ba
		ek = aZ
		el = a9
		em = aA
		en = c
		eo = aF
		ep = ab
		eq = b1
		er = W
		es = aG
		et = ac
		eu = ad
		ev = ae
		ew = af
		ex = ag
		ey = ah
		ez = ai
		e0 = am
		e1 = X
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+240))
	xa = base.I32_rem_s(bb, int32(100))
	if bb&3 == 0 {
		goto hf
	}
hg:
	if bb < 0 {
		goto hh
	}
	xc = base.I32_rem_u_s(bb, int32(400))
	oY = xc
hi:
	oZ = base.B2i32(oY == 0)
hj:
	gU = *(*int32)(unsafe.Add(a, uint32(oZ*52+ba<<2)+uint32(_consts[9])))
	cZ = base.B2i32(W < 0)
	if W < 0 {
		goto hk
	}
	bp = W
hl:
	if bp <= 0 {
		hs = gU
		ef = bb
		eg = at
		eh = a4
		ei = bv
		ej = ba
		ek = aZ
		el = bp
		em = aA
		en = c
		eo = aF
		ep = ab
		eq = cZ
		er = W
		es = aG
		et = ac
		eu = ad
		ev = ae
		ew = af
		ex = ag
		ey = ah
		ez = ai
		e0 = am
		e1 = X
		goto u
	}
	xd = base.B2i32(gU < bp)
	if gU < bp {
		hs = xd
		ef = bb
		eg = at
		eh = a4
		ei = bv
		ej = ba
		ek = aZ
		el = bp
		em = aA
		en = c
		eo = aF
		ep = ab
		eq = cZ
		er = W
		es = aG
		et = ac
		eu = ad
		ev = ae
		ew = af
		ex = ag
		ey = ah
		ez = ai
		e0 = am
		e1 = X
		goto u
	}
	if a4 < 0 {
		goto hm
	}
	bG = a4
hn:
	xe = base.B2i32(24 < uint32(bG))
	if 24 < uint32(bG) {
		eA = xe
		c5 = bb
		c6 = at
		c7 = bG
		c8 = bv
		c9 = ba
		da = aZ
		db = bp
		dc = aA
		dd = c
		de = aF
		df = ab
		dg = cZ
		dh = W
		di = aG
		dj = ac
		dk = ad
		dl = ae
		dm = af
		dn = ag
		do = ah
		dp = ai
		du = am
		dv = X
		goto i
	}
	if aZ < 0 {
		goto ho
	}
	c0 = aZ
hp:
	xf = base.B2i32(59 < uint32(c0))
	if 59 < uint32(c0) {
		eA = xf
		c5 = bb
		c6 = at
		c7 = bG
		c8 = bv
		c9 = ba
		da = c0
		db = bp
		dc = aA
		dd = c
		de = aF
		df = ab
		dg = cZ
		dh = W
		di = aG
		dj = ac
		dk = ad
		dl = ae
		dm = af
		dn = ag
		do = ah
		dp = ai
		du = am
		dv = X
		goto i
	}
	o0 = base.B2i32(aA < 0)
	if aA < 0 {
		goto hq
	}
	d6 = aA
hr:
	xg = base.B2i32(59 < uint32(d6))
	if 59 < uint32(d6) {
		eA = xg
		c5 = bb
		c6 = at
		c7 = bG
		c8 = o0
		c9 = ba
		da = c0
		db = bp
		dc = d6
		dd = c
		de = aF
		df = ab
		dg = cZ
		dh = W
		di = aG
		dj = ac
		dk = ad
		dl = ae
		dm = af
		dn = ag
		do = ah
		dp = ai
		du = am
		dv = X
		goto i
	}
	gV = base.B2i32(bG != 24)
	c1 = bb
	gW = bG
	gX = o0
	b2 = ba
	bH = c0
	b3 = bp
	bI = d6
	c2 = cZ
	goto dy
hd:
	ba = bo + 13
	goto he
hf:
	if xa != 0 {
		oZ = 1
		goto hj
	}
	goto hg
hh:
	xb = base.I32_rem_u_s(bb^-1, int32(400))
	oY = 399 - xb
	goto hi
hk:
	bp = W + gU + 1
	goto hl
hm:
	bG = a4 + 24
	goto hn
ho:
	c0 = aZ + 60
	goto hp
hq:
	d6 = aA + 60
	goto hr
dz:
	if gV != 0 {
		o4 = gV
		gZ = at
		d7 = gW
		goto dD
	}
	o1 = bH | bI
	if o1 != 0 {
		eA = o1
		c5 = c1
		c6 = at
		c7 = gW
		c8 = gX
		c9 = b2
		da = bH
		db = b3
		dc = bI
		dd = c
		de = aF
		df = ab
		dg = c2
		dh = W
		di = aG
		dj = ac
		dk = ad
		dl = ae
		dm = af
		dn = ag
		do = ah
		dp = ai
		du = am
		dv = X
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 3
	gY = e + 16
	kS = 0
	goto dA
dB:
	o2 = 1
	m.StepsLeft = b - 1
	xj = Fn8516(m, at, 43, o2, gY)
	a = m.M
	b = m.StepsLeft
	xk = m.G1
	if xk == o2 {
		h = gY
		i = c1
		j = d
		k = at
		l = kS
		n = gX
		o = b2
		p = bH
		q = b3
		r = bI
		s = c
		t = aF
		u = ab
		v = c2
		w = W
		x = aG
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = am
		H = X
		F = 37
		goto a
	}
	o3 = xj
	goto dC
dE:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+244))
	if bw == 0 {
		b4 = bw
		goto k
	}
	if bw&3 != 0 {
		b4 = bw
		goto k
	}
	xm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if xm&31 != 15 {
		b4 = bw
		goto k
	}
	xn = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	if xn != 3 {
		b4 = bw
		goto k
	}
	xo = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	b4 = xo
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b4
	d8 = b4
	g0 = base.B2i32(b4 == 0)
	goto dF
dG:
	if g0 != 0 {
		g1 = g0
		goto B
	}
	kT = d8 & 3
	if kT != 0 {
		g1 = kT
		goto B
	}
	kU = kT
	goto dH
dI:
	m.StepsLeft = b - 1
	Fn4361(m, c, d8)
	a = m.M
	b = m.StepsLeft
	xr = m.G1
	if xr == 1 {
		h = d8
		i = c1
		j = d
		k = gZ
		l = d7
		n = kU
		o = b2
		p = bH
		q = b3
		r = bI
		s = c
		t = aF
		u = ab
		v = c2
		w = W
		x = aG
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = am
		H = X
		F = 38
		goto a
	}
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 140
	xt = *(*int32)(unsafe.Add(a, uint32(e)+248))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = xt
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c1
	*(*float32)(unsafe.Add(a, uint32(d)+12)) = base.F32_demote_f64(X)
	o5 = bH << 6
	o6 = bI | (o5 | (b3<<17 | b2<<22 | d7<<12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o6
	pj = o6
	k2 = o5
	aH = gZ
	ha = d7
	hb = g1
	hc = b2
	hd = bH
	he = b3
	hf = bI
	hg = aF
	hh = c2
	hi = aG
	hA = am
	goto d3
dL:
	g2 = e + 244
	br = e + 240
	bs = e + 232
	bd = e + 228
	be = e + 236
	bf = e + 224
	goto dM
dN:
	m.StepsLeft = b - 1
	xw = Fn345(m, bc, c3, W, X, g2, br, be, bs, bd, bf)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		h = g2
		i = c3
		j = d
		k = a5
		l = bx
		n = br
		o = bs
		p = bq
		q = bc
		r = a0
		s = c
		t = bd
		u = ab
		v = be
		w = W
		x = bf
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = bj
		H = X
		F = 39
		goto a
	}
	g3 = xw
	goto dO
dP:
	xz = base.B2i32(g3 == 0)
	if g3 == 0 {
		pA = xz
		lJ = c3
		lK = a5
		lL = bx
		lM = br
		lN = bs
		lO = bq
		lP = bc
		lQ = a0
		lR = c
		lS = bd
		lT = ab
		lU = be
		lV = W
		lW = bf
		lX = ac
		lY = ad
		lZ = ae
		l3 = af
		l4 = ag
		l5 = ah
		l6 = ai
		mx = bj
		my = X
		goto eB
	}
	if bx < 0 {
		goto hs
	}
	bJ = bx
ht:
	xA = base.B2i32(24 < uint32(bJ))
	if 24 < uint32(bJ) {
		eB = xA
		eC = bJ
		eD = a5
		eE = bx
		eF = br
		eG = bs
		eH = bq
		eI = bc
		eJ = a0
		eK = c
		eL = bd
		eM = ab
		eN = be
		eO = W
		eP = bf
		eQ = ac
		eR = ad
		eS = ae
		eT = af
		eU = ag
		eV = ah
		eW = ai
		e2 = bj
		e3 = X
		goto j
	}
	if bq < 0 {
		goto hu
	}
	c4 = bq
hv:
	xB = base.B2i32(59 < uint32(c4))
	if 59 < uint32(c4) {
		eB = xB
		eC = bJ
		eD = a5
		eE = c4
		eF = br
		eG = bs
		eH = bq
		eI = bc
		eJ = a0
		eK = c
		eL = bd
		eM = ab
		eN = be
		eO = W
		eP = bf
		eQ = ac
		eR = ad
		eS = ae
		eT = af
		eU = ag
		eV = ah
		eW = ai
		e2 = bj
		e3 = X
		goto j
	}
	if a0 < 0 {
		goto hw
	}
	d9 = a0
hx:
	xC = base.B2i32(59 < uint32(d9))
	if 59 < uint32(d9) {
		eB = xC
		eC = bJ
		eD = a5
		eE = c4
		eF = br
		eG = bs
		eH = d9
		eI = bc
		eJ = a0
		eK = c
		eL = bd
		eM = ab
		eN = be
		eO = W
		eP = bf
		eQ = ac
		eR = ad
		eS = ae
		eT = af
		eU = ag
		eV = ah
		eW = ai
		e2 = bj
		e3 = X
		goto j
	}
	g4 = base.B2i32(bJ != 24)
	g5 = bJ
	bK = c4
	bL = d9
	goto dQ
hs:
	bJ = bx + 24
	goto ht
hu:
	c4 = bq + 60
	goto hv
hw:
	d9 = a0 + 60
	goto hx
dR:
	if g4 != 0 {
		pa = g4
		ea = g5
		k0 = a5
		goto dV
	}
	o7 = bK | bL
	if o7 != 0 {
		eB = o7
		eC = g5
		eD = a5
		eE = bK
		eF = br
		eG = bs
		eH = bL
		eI = bc
		eJ = a0
		eK = c
		eL = bd
		eM = ab
		eN = be
		eO = W
		eP = bf
		eQ = ac
		eR = ad
		eS = ae
		eT = af
		eU = ag
		eV = ah
		eW = ai
		e2 = bj
		e3 = X
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 3
	g6 = e + 32
	kZ = 0
	goto dS
dT:
	o8 = 1
	m.StepsLeft = b - 1
	xF = Fn8516(m, a5, 43, o8, g6)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == o8 {
		h = g6
		i = kZ
		j = d
		k = a5
		l = bK
		n = br
		o = bs
		p = bL
		q = bc
		r = a0
		s = c
		t = bd
		u = ab
		v = be
		w = W
		x = bf
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = bj
		H = X
		F = 40
		goto a
	}
	o9 = xF
	goto dU
dW:
	pb = *(*int32)(unsafe.Add(a, uint32(e)+248))
	pc = bL + bK*60 + ea*3600 - pb
	if pc < 0 {
		goto hy
	}
	pd = base.B2i32(86399 < uint32(pc))
hz:
	pe = *(*int32)(unsafe.Add(a, uint32(e)+228))
	by = *(*int32)(unsafe.Add(a, uint32(e)+244))
	if by == 0 {
		b5 = by
		goto l
	}
	if by&3 != 0 {
		b5 = by
		goto l
	}
	xI = *(*int32)(unsafe.Add(a, uint32(by)))
	if xI&31 != 15 {
		b5 = by
		goto l
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(by+16)))
	if xJ != 3 {
		b5 = by
		goto l
	}
	xK = *(*int32)(unsafe.Add(a, uint32(by+12)))
	b5 = xK
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	eb = b5
	g7 = base.B2i32(b5 == 0)
	g8 = pd + pe
	k1 = pe
	g9 = pb
	goto dX
hy:
	pd = -1
	goto hz
dY:
	if g7 != 0 {
		goto r
	}
	if eb&3 != 0 {
		goto r
	}
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn4361(m, c, eb)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == 1 {
		h = eb
		i = ea
		j = d
		k = k0
		l = bK
		n = g7
		o = g8
		p = bL
		q = k1
		r = g9
		s = c
		t = bd
		u = ab
		v = be
		w = W
		x = bf
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = bj
		H = X
		F = 41
		goto a
	}
	goto r
d1:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g9
	xP = *(*int32)(unsafe.Add(a, uint32(e)+240))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = xP
	*(*int32)(unsafe.Add(a, uint32(d))) = 141
	*(*float32)(unsafe.Add(a, uint32(d)+12)) = base.F32_demote_f64(X)
	xQ = *(*int32)(unsafe.Add(a, uint32(e)+236))
	xR = *(*int32)(unsafe.Add(a, uint32(e)+232))
	pf = bK << 6
	pg = bL | (xQ<<22 | ea<<12 | xR<<17 | pf)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = pg
	ph = pg
	pi = pf
	goto d2
d4:
	k3 = pj
	goto d5
d6:
	if k3 != 0 {
		goto P
	}
	if aH&3 != 0 {
		goto P
	}
	xU = *(*int32)(unsafe.Add(a, uint32(aH)))
	b6 = k2
	pn = xU & 31
hA:
	po = pn - 10
	switch po {
	case 0:
		ec = po
		ed = b6
		goto t
	default:
		ps = b6
	case 5:
		goto hB
	case 11:
		goto hC
	}
hD:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	xV = *(*int32)(unsafe.Add(a, _consts[4]))
	hj = xV
	hk = ps
	goto d7
hB:
	pq = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	pr = base.B2i32(pq != 1)
	if pq != 1 {
		ec = pr
		ed = b6
		goto t
	}
	hm = pr
	hn = b6
	ee = c
	goto s
hC:
	pp = base.B2i32(2 <= uint32(aH))
	if 2 <= uint32(aH) {
		ec = pp
		ed = b6
		goto t
	}
	hm = pp
	hn = b6
	ee = c
	goto s
P:
	pk = base.I32_rotl(aH, int32(31))
	k4 = base.B2i32(5 < uint32(pk))
	pl = 1
	if pl<<(uint(pk)%32)&43 != 0 {
		goto hE
	}
	pm = pl
hF:
	if pm == 0 {
		ps = k4
		goto hD
	}
	b6 = k4
	pn = aH&1 | 20
	goto hA
hE:
	pm = k4
	goto hF
d8:
	pt = 1
	m.StepsLeft = b - 1
	xX = Fn8516(m, aH, hj, pt, e)
	a = m.M
	b = m.StepsLeft
	xY = m.G1
	if xY == pt {
		h = hj
		i = hk
		j = d
		k = aH
		l = ha
		n = hb
		o = hc
		p = hd
		q = he
		r = hf
		s = c
		t = hg
		u = ab
		v = hh
		w = W
		x = hi
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = hA
		H = X
		F = 42
		goto a
	}
	hl = xX
	goto d9
ea:
	pu = xZ
	goto eb
ec:
	m.StepsLeft = b - 1
	x1 = Fn279(m, c, aH)
	a = m.M
	b = m.StepsLeft
	x2 = m.G1
	if x2 == 1 {
		h = ec
		i = ed
		j = d
		k = aH
		l = ha
		n = hb
		o = hc
		p = hd
		q = he
		r = hf
		s = c
		t = hg
		u = ab
		v = hh
		w = W
		x = hi
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = ai
		G = hA
		H = X
		F = 43
		goto a
	}
	pv = x1
	goto ed
ee:
	m.G0 = e + 256
	m.StepsLeft = b
	return ee
eg:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 16855013
	x5 = *(*int32)(unsafe.Add(a, _consts[6]))
	ho = x5
	hp = e + 128
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn3887(m, ho, 16967051, hp)
	a = m.M
	b = m.StepsLeft
	x7 = m.G1
	if x7 == 1 {
		h = ho
		i = hp
		j = d
		k = k5
		l = k6
		n = k7
		o = k8
		p = k9
		q = la
		r = lb
		s = lc
		t = ld
		u = le
		v = lf
		w = lg
		x = lh
		y = li
		z = lj
		A = lk
		B = ll
		C = lm
		D = ln
		E = lo
		G = mt
		H = mu
		F = 44
		goto a
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
em:
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 16831398
	ya = *(*int32)(unsafe.Add(a, _consts[6]))
	hq = ya
	hr = e + 144
	goto en
eo:
	m.StepsLeft = b - 1
	Fn3887(m, hq, 16967051, hr)
	a = m.M
	b = m.StepsLeft
	yc = m.G1
	if yc == 1 {
		h = hq
		i = hr
		j = d
		k = lp
		l = lq
		n = lr
		o = ls
		p = lt
		q = lu
		r = lv
		s = lw
		t = lx
		u = ly
		v = lz
		w = lA
		x = lB
		y = lC
		z = lD
		A = lE
		B = lF
		C = lG
		D = lH
		E = lI
		G = mv
		H = mw
		F = 45
		goto a
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
er:
	yf = *(*int32)(unsafe.Add(a, _consts[7]))
	ht = yf
	goto es
et:
	m.StepsLeft = b - 1
	Fn3887(m, ht, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	yh = m.G1
	if yh == 1 {
		h = ht
		i = ef
		j = d
		k = eg
		l = eh
		n = ei
		o = ej
		p = ek
		q = el
		r = em
		s = en
		t = eo
		u = ep
		v = eq
		w = er
		x = es
		y = et
		z = eu
		A = ev
		B = ew
		C = ex
		D = ey
		E = ez
		G = e0
		H = e1
		F = 46
		goto a
	}
	goto eu
ev:
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	yk = *(*int32)(unsafe.Add(a, _consts[7]))
	hu = yk
	goto ex
ey:
	m.StepsLeft = b - 1
	Fn3887(m, hu, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	ym = m.G1
	if ym == 1 {
		h = hu
		i = c5
		j = d
		k = c6
		l = c7
		n = c8
		o = c9
		p = da
		q = db
		r = dc
		s = dd
		t = de
		u = df
		v = dg
		w = dh
		x = di
		y = dj
		z = dk
		A = dl
		B = dm
		C = dn
		D = do
		E = dp
		G = du
		H = dv
		F = 47
		goto a
	}
	goto ez
eA:
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	yp = *(*int32)(unsafe.Add(a, _consts[7]))
	hv = yp
	goto eD
eE:
	m.StepsLeft = b - 1
	Fn3887(m, hv, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	yr = m.G1
	if yr == 1 {
		h = hv
		i = lJ
		j = d
		k = lK
		l = lL
		n = lM
		o = lN
		p = lO
		q = lP
		r = lQ
		s = lR
		t = lS
		u = lT
		v = lU
		w = lV
		x = lW
		y = lX
		z = lY
		A = lZ
		B = l3
		C = l4
		D = l5
		E = l6
		G = mx
		H = my
		F = 48
		goto a
	}
	goto eF
eG:
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	yu = *(*int32)(unsafe.Add(a, _consts[7]))
	l7 = yu
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn3887(m, l7, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	yw = m.G1
	if yw == 1 {
		h = l7
		i = eC
		j = d
		k = eD
		l = eE
		n = eF
		o = eG
		p = eH
		q = eI
		r = eJ
		s = eK
		t = eL
		u = eM
		v = eN
		w = eO
		x = eP
		y = eQ
		z = eR
		A = eS
		B = eT
		C = eU
		D = eV
		E = eW
		G = e2
		H = e3
		F = 49
		goto a
	}
	goto eK
eL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1376(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, at, au, av, aw, ax, g, ay, az, aA, aB, aC, b, e, J, K int32
	var z, aD, aE, aF, aG, aH, aI, aJ, h, aK, L, aL, A, l, d, aM int32
	var N, aN, n, o, aO, O, aP, P, Q, B, aQ, aR, aS, R, i, aT int32
	var S, T, U, aU, aV, aW, p, q, aX, V, r, s, aY, W, aZ, C int32
	var a0, a1, X, a2, Y, Z, a3, D, aa, a4, ab, t, E, a5, ac, a6 int32
	var ad, a7, a8, ae, a9, af, ag, ah, ai, F, ba, bb, aj, ak, al, am int32
	var bc, an, f, ao, bd, ap, be, bf, aq, u, G, ar, as, bg, v, H int32
	var bh, bi, bj, I, bk, w, x, y, bl, bm, bn, bo, bp, bq, j, br int32
	var bs, bt int32
	k = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	b = l0
	e = l1
	J = k
	K = k
	z = k
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	h = k
g:
	aK = m.G1
	if aK == 0 {
		goto h
	}
	l = J
	d = K
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	n = l
	o = z
k:
	aO = m.G1
	if o != 0 {
		goto l
	}
	O = 1
m:
	if O != 0 {
		goto n
	}
	i = n
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	T = i
	U = o
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	p = T
	q = U
s:
	aX = m.G1
	if aX == 0 {
		goto t
	}
	r = p
	s = q
u:
	aY = m.G1
	if r != 0 {
		goto v
	}
	W = 1
w:
	if W != 0 {
		goto x
	}
y:
	a1 = m.G1
	if a1 == 0 {
		goto z
	}
	D = r
	aa = s
A:
	a4 = m.G1
	if a4 == 0 {
		goto B
	}
	t = D
	E = aa
C:
	a5 = m.G1
	if t != 0 {
		goto D
	}
	ac = 1
E:
	if ac != 0 {
		goto F
	}
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	ah = t
I:
	ai = ah
	F = E
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	ak = ai
L:
	al = ak
	am = F
M:
	bc = m.G1
	if bc != 0 {
		goto N
	}
	an = 0
O:
	f = an
	ao = am
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = m.G1
	if bd == 0 {
		goto Q
	}
	H = ao
R:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
T:
	bj = m.G1
	if bj == 0 {
		goto U
	}
b:
	m.StepsLeft = c
	return
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b = ay
	e = az
	J = aA
	K = aC
	z = aB
	goto e
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	m.StepsLeft = c
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	h = aJ
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L&8192 != 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = aL
W:
	l = base.B2i32(15 < uint32(A))
	d = A
	goto i
V:
	A = int32(uint32(L)>>15) & 127
	goto W
j:
	if l != 0 {
		T = l
		U = z
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = N
	o = base.B2i32(N != aN)
	goto k
l:
	O = aO
	goto m
n:
	aP = m.G1
	P = 0
	if base.B2i32(aP == P)|base.B2i32(h == P) != 0 {
		goto X
	}
Y:
	aR = m.G1
	if aR != 0 {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aS
aa:
	i = R
	goto o
X:
	Q = 0
	B = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, Q, B, B)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == B {
		w = n
		x = o
		y = Q
		goto a
	}
	goto Y
Z:
	R = n
	goto aa
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 1
	S = d | 144
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	if d != 0 {
		al = i
		am = S
		goto M
	}
	goto b
r:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = aV - aW
	q = base.B2i32(65535 < uint32(d))
	goto s
t:
	if q != 0 {
		D = p
		aa = q
		goto A
	}
	V = 2
	r = base.B2i32(uint32(V) < uint32(p))
	s = V
	goto u
v:
	W = aY
	goto w
x:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto ab
	}
ac:
	goto y
ab:
	C = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 3, C)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == C {
		w = r
		x = s
		y = C
		goto a
	}
	goto ac
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 1
	a2 = 220
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(a2)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = 8
	a3 = (d<<(uint(Z)%32) | int32(uint32(d)>>(uint(Z)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(a3)
	ai = Y
	F = s
	goto J
B:
	ab = 4
	t = base.B2i32(uint32(ab) < uint32(D))
	E = ab
	goto C
D:
	ac = a5
	goto E
F:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 2) != 0 {
		goto ad
	}
ae:
	goto G
ad:
	ad = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 5, ad)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == ad {
		w = t
		x = E
		y = 2
		goto a
	}
	goto ae
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 1
	a9 = 221
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a9)
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = 16711935
	*(*int32)(unsafe.Add(a, uint32(af))) = base.I32_rotr(d, int32(24))&ag | base.I32_rotr(d&ag, int32(8))
	ah = af
	goto I
K:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = F + bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = aj
	goto L
N:
	an = al
	goto O
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap&8192 != 0 {
		goto af
	}
	be = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aq = be
	u = bf
ag:
	G = 2
	if u == 0 {
		v = G
		goto c
	}
	if f < 0 {
		goto ah
	}
	if u <= f {
		v = G
		goto c
	}
	as = f
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(aq+as<<2)))
	v = bg
c:
	H = v
	goto R
af:
	aq = e + 12
	u = int32(uint32(ap)>>15) & 127
	goto ag
ah:
	ar = u + f
	if 0 <= ar {
		as = ar
		goto ai
	}
	v = G
	goto c
S:
	m.StepsLeft = c - 1
	Fn1377(m, b, H)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		w = f
		x = H
		y = 3
		goto a
	}
	goto T
U:
	I = f + 1
	bk = base.B2i32(d != I)
	if d != I {
		f = I
		ao = bk
		goto P
	}
	goto b
	goto b
}
func Fn1377(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, hY, hZ, h0, h1, h2, G, h3, h4, h5, h6, h7, h8, d, t, dQ int32
	var dR, dS, v, h9, ia, ib, ic, id, ie, ig, e, ih, ii, dT, dU, dV int32
	var u, dW, C, ij, ik, ag, dX, y, dY, dZ, il, aI, aJ, cv, im, d0 int32
	var in, d1, d2, cw, io, ip, iq, d3, aK, ir, is, cx, cy, aL, it, d4 int32
	var iu, aM, aN, iv, d5, iw, aO, ix, iy, iz, d6, aP, iA, iB, cz, cA int32
	var aQ, iC, d7, iD, aR, aS, iE, d8, iF, cB, iG, iH, iI, d9, aT, iJ int32
	var iK, cC, ea, aU, iL, eb, r, aV, iM, aW, iN, iO, ec, aX, cD, iP int32
	var ed, iQ, ee, iR, iS, ef, iT, iU, eg, iV, eh, ei, iW, iX, ej, cE int32
	var ah, ai, iY, aY, iZ, ek, i0, el, i1, i2, em, i3, i4, en, eo, ep int32
	var i5, i6, aZ, i7, eq, i8, a0, er, i9, es, ja, jb, jc, et, a1, jd int32
	var eu, je, ev, ew, cF, R, jf, a2, jg, ex, jh, a3, a4, ji, ey, jj int32
	var cG, jk, jl, jm, ez, a5, jn, eA, cH, jo, a6, jp, jq, eB, a7, a8 int32
	var jr, eC, js, eD, jt, ju, jv, eE, a9, jw, eF, jx, eG, eH, cI, jy int32
	var ba, jz, jA, eI, bb, cJ, jB, eJ, jC, eK, jD, jE, eL, jF, jG, eM int32
	var jH, jI, eN, eO, jJ, jK, eP, bc, cK, jL, eQ, jM, eR, jN, jO, eS int32
	var jP, jQ, eT, jR, z, eU, aj, ak, jS, jT, al, jU, eV, jV, jW, jX int32
	var cL, jY, jZ, j0, bd, be, j1, eW, j2, j3, eX, j4, bf, cM, j5, am int32
	var j6, cN, j7, j8, eY, bg, j9, cO, eZ, ka, kb, cP, e0, kc, kd, cQ int32
	var e1, ke, kf, e2, bh, kg, cR, cS, bi, kh, ki, kj, S, D, cT, e3 int32
	var bj, kk, e4, an, e5, kl, ao, bk, km, e6, kn, ko, kp, cU, kq, e7 int32
	var cV, kr, ks, kt, T, E, cW, e8, bl, ku, e9, ap, fa, kv, aq, bm int32
	var kw, fb, kx, ky, kz, cX, kA, fc, cY, kB, kC, kD, U, F, cZ, fd int32
	var bn, kE, fe, ar, ff, kF, as, bo, kG, fg, kH, kI, kJ, c0, kK, fh int32
	var c1, kL, kM, kN, b, B, fi, c2, K, kO, bp, kP, fj, kQ, kR, kS int32
	var kT, kU, c3, kV, kW, kX, bq, V, fk, kY, kZ, k0, k1, k2, k3, k4 int32
	var fl, k5, k6, fm, W, k7, fn, k8, k9, H, la, fo, fp, lb, lc, c4 int32
	var fq, br, c5, at, c6, fr, fs, ld, c7, le, ft, c8, lf, lg, lh, li int32
	var lj, lk, c9, ll, lm, ln, fu, lo, bs, lp, lq, L, lr, bt, ls, fv int32
	var fw, da, lt, lu, lv, db, lw, fx, au, lx, ly, lz, lA, lB, lC, fy int32
	var lD, av, lE, lF, lG, lH, lI, lJ, lK, dc, lL, fz, lM, lN, lO, lP int32
	var dd, lQ, fA, lR, lS, fB, fC, lT, lU, lV, lW, lX, lY, fD, lZ, l2 int32
	var l3, l4, l5, bu, l6, l7, l8, X, bv, Y, aw, l9, bw, ma, fE, mb int32
	var de, mc, md, me, fF, bx, mf, ax, df, mg, fG, mh, by, fH, mi, fI int32
	var mj, mk, ml, fJ, bz, mm, fK, mn, fL, fM, dg, dh, ay, mo, bA, mp int32
	var mq, fN, bB, bC, di, mr, fO, ms, fP, mt, mu, fQ, mv, mw, fR, fS int32
	var fT, mx, my, fU, dj, dk, mz, bD, mA, mB, fV, az, bE, dl, mC, fW int32
	var mD, fX, mE, mF, fY, mG, mH, fZ, mI, f0, f1, dm, mJ, mK, f2, bF int32
	var bG, mL, f3, mM, f4, mN, mO, mP, f5, bH, mQ, mR, mS, mT, Z, dn int32
	var f6, x, mU, mV, f7, bI, N, mW, f8, f9, do, mX, mY, mZ, dp, m0 int32
	var ga, O, m1, m2, m3, m4, m5, m6, gb, m7, aA, m8, m9, na, nb, nc int32
	var nd, ne, dq, nf, gc, ng, nh, ni, nj, dr, nk, gd, nl, nm, ge, gf int32
	var nn, no, np, nq, nr, ns, gg, nt, nu, nv, nw, nx, bJ, ny, bK, nz int32
	var bL, nA, nB, gh, bM, bN, nC, gi, nD, gj, nE, nF, nG, gk, bO, nH int32
	var nI, nJ, nK, gl, gm, nL, nM, gn, aB, bP, ds, nN, gp, nO, gq, nP int32
	var nQ, gr, nR, nS, gs, nT, gt, gu, gv, nU, nV, gw, dt, bQ, bR, nW int32
	var bS, bT, nX, gx, nY, gy, nZ, n0, gz, n1, n2, gA, gB, gC, n3, n4 int32
	var bU, du, n5, bV, bW, n6, gD, n7, gE, n8, n9, oa, gF, bX, ob, gG int32
	var oc, gH, gI, dv, dw, od, bY, oe, gJ, of, bZ, b0, b1, og, gK, oh int32
	var dx, oi, oj, ok, gL, b2, ol, gM, dy, dz, om, b3, on, oo, gN, aC int32
	var b4, b5, op, b6, b7, oq, gO, or, gP, os, ot, ou, gQ, b8, ov, gR int32
	var ow, gS, gT, dA, dB, ox, b9, ca, oy, gU, oz, gV, oA, oB, gW, oC int32
	var oD, gX, gY, gZ, oE, oF, g0, dC, cb, oG, cc, oH, oI, oJ, aD, cd int32
	var oK, g1, oL, g2, oM, oN, g3, oO, oP, g4, oQ, g5, g6, oR, oS, g7 int32
	var ce, cf, oT, g8, oU, g9, oV, oW, oX, ha, cg, oY, oZ, o0, o1, A int32
	var ch, dD, ci, cj, o2, hb, o3, o4, o5, o6, o7, dE, o8, o9, w, hc int32
	var pa, pb, pc, pd, pe, pf, pg, aa, ph, dF, pi, pj, hd, he, dG, pk int32
	var hf, pl, pm, hg, pn, po, ab, pp, pq, hh, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, hi, pA, pB, hj, pC, aE, aF, pD, pE, pF, pG, pH, pI int32
	var dH, pJ, pK, pL, pM, pN, pO, hk, ck, cl, pP, hl, pQ, hm, pR, pS int32
	var pT, hn, cm, pU, pV, pW, pX, P, ac, cn, co, cp, pY, pZ, p0, dI int32
	var p1, p2, p3, dJ, p4, ho, p5, p6, p7, g, h, i, j, k, l, p8 int32
	var p9, qa, qb, qc, qd, I, qe, qf, qg int32
	var qh, q, qi, dK, qj, aG, hp, hq, hr, s, hs, ht, hu, hv, hw, hx int64
	var hy, cq, qk, dL, ql, ad, hz, hA, hB, n, hC, hD, hE, hF, hG, hH int64
	var hI, hJ, hK, hL, hM, hN, hO, hP, cr, J, hQ, hR, hS, hT, hU, hV int64
	var hW, cs, o int64
	var qm, f, qn, Q, qo, qp, dM, dN, qq, dO, dP, hX, qr, aH, ae, ct float64
	var cu, p float64
	_ = p5
	af = 0
	hY = m.G1
	if hY == 2 {
		goto x
	}
	d = l0
	t = l1
	dQ = af
	dR = af
	dS = af
	v = af
	q = 0
	f = float64(0)
y:
	h9 = m.G1
	if h9 == 2 {
		goto z
	}
	e = af
A:
	ih = m.G1
	if ih == 0 {
		goto B
	}
	u = dQ
	dW = dR
	C = dS
C:
	ij = m.G1
	if ij == 0 {
		goto D
	}
	aI = t
	aJ = u
	cv = dW
E:
	im = m.G1
	if aJ != 0 {
		goto F
	}
	d0 = 1
G:
	if d0 != 0 {
		goto H
	}
	aK = aI
I:
	ir = m.G1
	if ir == 0 {
		goto J
	}
	cx = aK
	cy = aJ
	aL = cv
i:
	it = m.G1
	if it == 0 {
		goto K
	}
	aM = cx
	aN = cy
L:
	iv = m.G1
	if aN != 0 {
		goto M
	}
	d5 = 1
N:
	if d5 != 0 {
		goto O
	}
	aP = aM
P:
	iA = m.G1
	if iA == 0 {
		goto Q
	}
	cz = aP
	cA = aN
	aQ = aL
j:
	iC = m.G1
	if iC == 0 {
		goto R
	}
	aR = cz
	aS = cA
S:
	iE = m.G1
	if aS != 0 {
		goto T
	}
	d8 = 1
U:
	if d8 != 0 {
		goto V
	}
	aT = aR
W:
	iJ = m.G1
	if iJ == 0 {
		goto X
	}
	cC = aT
	ea = aS
	aU = aQ
Y:
	iL = m.G1
	if iL == 0 {
		goto Z
	}
	r = cC
	aV = ea
aa:
	iM = m.G1
	if iM == 0 {
		goto ab
	}
	aW = aV
ac:
	iN = m.G1
	if iN == 0 {
		goto ad
	}
	aX = aW
	cD = aU
ae:
	iP = m.G1
	if aX != 0 {
		goto af
	}
	ed = 1
ag:
	if ed != 0 {
		goto ah
	}
ai:
	iS = m.G1
	if iS == 0 {
		goto aj
	}
	eh = aX
	ei = cD
ak:
	iW = m.G1
	if iW == 0 {
		goto al
	}
	cE = eh
	ah = ei
	ai = v
am:
	iY = m.G1
	if iY == 0 {
		goto an
	}
	aY = cE
ao:
	iZ = m.G1
	if aY != 0 {
		goto ap
	}
	ek = 1
aq:
	if ek != 0 {
		goto ar
	}
as:
	i2 = m.G1
	if i2 == 0 {
		goto at
	}
	aZ = aY
au:
	i7 = m.G1
	eq = 1
	i8 = m.G1
	if i8 != 0 {
		goto av
	}
	a0 = base.B2i32(uint32(eq) < uint32(ah))
aw:
	if a0 != 0 {
		goto ax
	}
	er = eq
ay:
	if er != 0 {
		goto az
	}
	a1 = aZ
aA:
	jd = m.G1
	if jd == 0 {
		goto aB
	}
	ew = a1
	cF = a0
	R = ai
aC:
	jf = m.G1
	if jf != 0 {
		goto aD
	}
	a2 = base.B2i32(127 < r)
aE:
	jg = m.G1
	if jg == 0 {
		goto aF
	}
	a3 = a2
	a4 = cF
aG:
	ji = m.G1
	if a4 != 0 {
		goto aH
	}
	ey = 1
aI:
	if ey != 0 {
		goto aJ
	}
	a5 = a3
aK:
	jn = m.G1
	if jn == 0 {
		goto aL
	}
	eA = a5
	cH = a4
aM:
	jo = m.G1
	if jo != 0 {
		goto aN
	}
	a6 = base.B2i32(255 < uint32(r))
aO:
	jp = m.G1
	if jp == 0 {
		goto aP
	}
	a7 = a6
	a8 = cH
aQ:
	jr = m.G1
	if a8 != 0 {
		goto aR
	}
	eC = 1
aS:
	if eC != 0 {
		goto aT
	}
	a9 = a7
aU:
	jw = m.G1
	if jw == 0 {
		goto aV
	}
	eH = a9
	cI = a8
aW:
	jy = m.G1
	if jy != 0 {
		goto aX
	}
	ba = base.B2i32(65535 < uint32(r))
aY:
	jz = m.G1
	if jz == 0 {
		goto aZ
	}
	bb = ba
	cJ = cI
a0:
	jB = m.G1
	if bb != 0 {
		goto a1
	}
	eJ = 1
a2:
	if eJ != 0 {
		goto a3
	}
a4:
	jE = m.G1
	if jE == 0 {
		goto a5
	}
	eN = bb
	eO = cJ
a6:
	jJ = m.G1
	if jJ == 0 {
		goto a7
	}
	bc = eN
	cK = eO
a8:
	jL = m.G1
	if bc != 0 {
		goto a9
	}
	eQ = 1
ba:
	if eQ != 0 {
		goto bb
	}
bc:
	jO = m.G1
	if jO == 0 {
		goto bd
	}
	z = r
	eU = bc
	aj = cK
	ak = R
be:
	jS = m.G1
	if jS == 0 {
		goto bf
	}
	al = eU
bg:
	jU = m.G1
	if al != 0 {
		goto bh
	}
	eV = 1
bi:
	if eV != 0 {
		goto bj
	}
	bf = d
	cM = al
bk:
	j5 = m.G1
	if j5 == 0 {
		goto bl
	}
	bi = z
bm:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(e == 12) != 0 {
		goto bn
	}
bo:
	kj = m.G1
	if kj == 0 {
		goto b
	}
	S = bf
	D = bi
	cT = cM
	e3 = aj
	bj = ak
bp:
	kk = m.G1
	if kk == 0 {
		goto bq
	}
	ao = cT
	bk = e3
br:
	km = m.G1
	if ao != 0 {
		goto bs
	}
	e6 = 1
bt:
	if e6 != 0 {
		goto bu
	}
	cV = ao
bv:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(e == 14) != 0 {
		goto bw
	}
bx:
	kt = m.G1
	if kt == 0 {
		goto b
	}
	T = S
	E = D
	cW = cV
	e8 = bk
	bl = bj
by:
	ku = m.G1
	if ku == 0 {
		goto bz
	}
	aq = cW
	bm = e8
bA:
	kw = m.G1
	if aq != 0 {
		goto bB
	}
	fb = 1
bC:
	if fb != 0 {
		goto bD
	}
	cY = aq
bE:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(e == 16) != 0 {
		goto bF
	}
bG:
	kD = m.G1
	if kD == 0 {
		goto b
	}
	U = T
	F = E
	cZ = cY
	fd = bm
	bn = bl
bH:
	kE = m.G1
	if kE == 0 {
		goto bI
	}
	as = cZ
	bo = fd
bJ:
	kG = m.G1
	if as != 0 {
		goto bK
	}
	fg = 1
bL:
	if fg != 0 {
		goto bM
	}
	c1 = as
bN:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(e == 18) != 0 {
		goto bO
	}
bP:
	kN = m.G1
	if kN == 0 {
		goto b
	}
	b = U
	B = F
	fi = c1
	c2 = bo
	K = bn
bQ:
	kO = m.G1
	if kO != 0 {
		goto bR
	}
	bp = C + 28
bS:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(e == 19) != 0 {
		goto bT
	}
	bs = bp
bU:
	lp = m.G1
	if lp == 0 {
		goto bV
	}
	L = c2
bW:
	lr = m.G1
	if lr == 0 {
		goto bX
	}
	bt = bs
bY:
	ls = m.G1
	if ls == 0 {
		goto bZ
	}
	da = bt
b0:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(e == 20) != 0 {
		goto b1
	}
	db = da
b2:
	lw = m.G1
	if db != 0 {
		goto b3
	}
	fx = 1
b4:
	if fx == 0 {
		goto b
	}
	au = db
k:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(e == 21) != 0 {
		goto b5
	}
	s = q
b6:
	l5 = m.G1
	if l5 != 0 {
		goto b7
	}
	bu = base.B2i32(255 < uint64(s))
b8:
	l6 = m.G1
	if l6 == 0 {
		goto b9
	}
	X = bu
	bv = au
	Y = L
	aw = K
ca:
	l9 = m.G1
	if l9 == 0 {
		goto cb
	}
	bw = bv
cc:
	ma = m.G1
	if bw != 0 {
		goto cd
	}
	fE = 1
ce:
	if fE != 0 {
		goto cf
	}
	bx = X
cg:
	mf = m.G1
	if mf == 0 {
		goto ch
	}
	ax = bx
	df = bw
ci:
	mg = m.G1
	fG = 1
	mh = m.G1
	if mh != 0 {
		goto cj
	}
	by = base.B2i32(uint32(fG) < uint32(df-ax))
ck:
	if by != 0 {
		goto cl
	}
	fH = fG
cm:
	if fH != 0 {
		goto cn
	}
	bz = ax
co:
	mm = m.G1
	if mm == 0 {
		goto cp
	}
	fM = bz
	dg = by
	dh = Y
	ay = aw
cq:
	mo = m.G1
	if mo != 0 {
		goto cr
	}
	bA = base.B2i32(65535 < uint64(s))
cs:
	mp = m.G1
	if mp == 0 {
		goto ct
	}
	bB = bA
	bC = dg
	di = dh
cu:
	mr = m.G1
	if bC != 0 {
		goto cv
	}
	fO = 1
cw:
	if fO != 0 {
		goto cx
	}
cy:
	mu = m.G1
	if mu == 0 {
		goto cz
	}
	fU = bB
	dj = bC
	dk = di
cA:
	mz = m.G1
	if mz != 0 {
		goto cB
	}
	bD = base.B2i32(4294967295 < uint64(s))
cC:
	mA = m.G1
	if mA == 0 {
		goto cD
	}
	az = bD
	bE = dj
	dl = dk
cE:
	mC = m.G1
	if bE != 0 {
		goto cF
	}
	fW = 1
cG:
	if fW != 0 {
		goto cH
	}
cI:
	mF = m.G1
	if mF == 0 {
		goto cJ
	}
	f0 = az
	f1 = bE
	dm = dl
cK:
	mJ = m.G1
	if mJ == 0 {
		goto cL
	}
	bF = f0
	bG = f1
cM:
	mL = m.G1
	if bG != 0 {
		goto cN
	}
	f3 = 1
cO:
	if f3 != 0 {
		goto cP
	}
	bH = bF
cQ:
	mQ = m.G1
	if mQ == 0 {
		goto cR
	}
	Z = bH
	dn = bG
	f6 = dm
	x = ay
	cq = s
cS:
	mU = m.G1
	if mU == 0 {
		goto cT
	}
	bI = dn
	N = f6
cU:
	mW = m.G1
	if mW == 0 {
		goto cV
	}
	do = bI
cW:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(e == 27) != 0 {
		goto cX
	}
	dp = do
cY:
	m0 = m.G1
	if dp != 0 {
		goto cZ
	}
	ga = 1
c0:
	if ga == 0 {
		goto b
	}
	O = dp
l:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(e == 28) != 0 {
		goto c1
	}
	n = cq
c2:
	nx = m.G1
	if nx != 0 {
		goto c3
	}
	bJ = base.B2i32(-33 < n)
c4:
	ny = m.G1
	if ny == 0 {
		goto c5
	}
	bK = bJ
c6:
	nz = m.G1
	if nz == 0 {
		goto c7
	}
	bL = bK
c8:
	nA = m.G1
	if nA == 0 {
		goto c9
	}
	bM = bL
	bN = O
da:
	nC = m.G1
	if bN != 0 {
		goto db
	}
	gi = 1
dc:
	if gi != 0 {
		goto dd
	}
	bO = bM
de:
	nH = m.G1
	if nH == 0 {
		goto df
	}
	gl = bO
	gm = bN
dg:
	nL = m.G1
	if nL == 0 {
		goto dh
	}
	aB = gl
	bP = gm
	ds = N
di:
	nN = m.G1
	if bP != 0 {
		goto dj
	}
	gp = 1
dk:
	if gp != 0 {
		goto dl
	}
dm:
	nQ = m.G1
	if nQ == 0 {
		goto dn
	}
	gt = aB
	gu = bP
	gv = ds
do:
	nU = m.G1
	if nU == 0 {
		goto dp
	}
	dt = gt
	bQ = gu
	bR = gv
dq:
	nW = m.G1
	if nW == 0 {
		goto dr
	}
	bS = dt
	bT = bQ
ds:
	nX = m.G1
	if bT != 0 {
		goto dt
	}
	gx = 1
du:
	if gx != 0 {
		goto dv
	}
dw:
	n0 = m.G1
	if n0 == 0 {
		goto dx
	}
	bU = bS
	du = bT
dy:
	n5 = m.G1
	if n5 == 0 {
		goto dz
	}
	bV = du
	bW = bR
dA:
	n6 = m.G1
	if bV != 0 {
		goto dB
	}
	gD = 1
dC:
	if gD != 0 {
		goto dD
	}
	bX = bU
dE:
	ob = m.G1
	if ob == 0 {
		goto dF
	}
	gI = bX
	dv = bV
	dw = bW
dG:
	od = m.G1
	if od != 0 {
		goto dH
	}
	bY = base.B2i32(127 < n)
dI:
	oe = m.G1
	if oe == 0 {
		goto dJ
	}
	bZ = bY
	b0 = dv
	b1 = dw
dK:
	og = m.G1
	if b1 != 0 {
		goto dL
	}
	gK = 1
dM:
	if gK != 0 {
		goto dN
	}
	b2 = bZ
dO:
	ol = m.G1
	if ol == 0 {
		goto dP
	}
	gM = b2
	dy = b0
	dz = b1
dQ:
	om = m.G1
	if om != 0 {
		goto dR
	}
	b3 = base.B2i32(65535 < uint64(n))
dS:
	on = m.G1
	if on == 0 {
		goto dT
	}
	aC = b3
	b4 = dy
	b5 = dz
dU:
	op = m.G1
	if op == 0 {
		goto dV
	}
	b6 = b4
	b7 = b5
dW:
	oq = m.G1
	if b6 != 0 {
		goto dX
	}
	gO = 1
dY:
	if gO != 0 {
		goto dZ
	}
	b8 = aC
d0:
	ov = m.G1
	if ov == 0 {
		goto d1
	}
	gT = b8
	dA = b6
	dB = b7
d2:
	ox = m.G1
	if ox == 0 {
		goto d3
	}
	b9 = gT
	ca = dA
d4:
	oy = m.G1
	if ca != 0 {
		goto d5
	}
	gU = 1
d6:
	if gU != 0 {
		goto d7
	}
d8:
	oB = m.G1
	if oB == 0 {
		goto d9
	}
	g0 = b9
	dC = ca
	cb = dB
ea:
	oG = m.G1
	if oG != 0 {
		goto eb
	}
	cc = base.B2i32(4294967295 < uint64(n))
ec:
	oH = m.G1
	if oH == 0 {
		goto ed
	}
	aD = cc
	cd = dC
ee:
	oK = m.G1
	if cd != 0 {
		goto ef
	}
	g1 = 1
eg:
	if g1 != 0 {
		goto eh
	}
ei:
	oN = m.G1
	if oN == 0 {
		goto ej
	}
	g5 = aD
	g6 = cd
ek:
	oR = m.G1
	if oR == 0 {
		goto el
	}
	ce = g5
	cf = g6
em:
	oT = m.G1
	if cf != 0 {
		goto en
	}
	g8 = 1
eo:
	if g8 != 0 {
		goto ep
	}
	cg = ce
eq:
	oY = m.G1
	if oY == 0 {
		goto er
	}
	A = b
	ch = cg
	dD = cf
	ci = cb
	cj = x
	cr = n
es:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(e == 38) != 0 {
		goto et
	}
	ct = f
eu:
	pN = m.G1
	if pN == 0 {
		goto ev
	}
	ck = ch
	cl = dD
ew:
	pP = m.G1
	if cl != 0 {
		goto ex
	}
	hl = 1
ey:
	if hl != 0 {
		goto ez
	}
	cm = ck
eA:
	pU = m.G1
	if pU == 0 {
		goto eB
	}
	P = A
	ac = cm
	cn = cl
	co = ci
	cp = cj
	cs = cr
	cu = ct
m:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(e == 40) != 0 {
		goto eC
	}
	dI = cn
eD:
	p1 = m.G1
	if p1 == 0 {
		goto eE
	}
	dJ = dI
eF:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(e == 41) != 0 {
		goto eG
	}
b:
	p7 = m.G1
	if p7 == 0 {
		goto eH
	}
eI:
	m.StepsLeft = c
	return
x:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 40
	h2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(G)))
	h4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	qh = *(*int64)(unsafe.Add(a, uint32(G)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	h7 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	qm = *(*float64)(unsafe.Add(a, uint32(G)+32))
	h8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = h3
	t = h8
	dQ = h4
	dR = h5
	dS = h6
	v = h7
	q = qh
	f = qm
	goto y
a:
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = l
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc + 4
	qd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = k
	*(*float64)(unsafe.Add(a, uint32(I)+32)) = p
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 40
	m.StepsLeft = c
	return
z:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	e = ig
	goto A
B:
	ii = m.G0
	dT = ii - 32
	m.G0 = dT
	dU = 0
	dV = base.B2i32(t&3 != dU)
	u = dV | base.B2i32(t == dU)
	dW = dV
	C = dT
	goto C
D:
	if u == 0 {
		goto eJ
	}
	ag = base.I32_rotl(t, int32(31))
	switch ag {
	case 0:
		cz = t
		cA = u
		aQ = ag
		goto j
	case 1:
		dY = ag
		goto eK
	default:
	case 3:
		cx = t
		cy = u
		aL = ag
		goto i
	case 5:
		P = d
		ac = t
		cn = u
		co = ag
		cp = v
		cs = q
		cu = f
		goto m
	}
	dX = t&1 | 20
eL:
	y = dX - 4
	switch y {
	case 0:
		A = d
		ch = t
		dD = u
		ci = y
		cj = v
		cr = q
		goto es
	case 1:
		S = d
		D = t
		cT = u
		e3 = y
		bj = v
		goto bp
	default:
		P = d
		ac = t
		cn = u
		co = y
		cp = v
		cs = q
		cu = f
		goto m
	case 3:
		T = d
		E = t
		cW = u
		e8 = y
		bl = v
		goto by
	case 4:
		U = d
		F = t
		cZ = u
		fd = y
		bn = v
		goto bH
	case 6:
		b = d
		B = t
		fi = u
		c2 = y
		K = v
		goto bQ
	case 13:
		dY = y
	case 14:
		cx = t
		cy = u
		aL = y
		goto i
	case 15:
		cz = t
		cA = u
		aQ = y
		goto j
	case 16:
		z = t
		eU = u
		aj = y
		ak = v
		goto be
	case 17:
		cC = t
		ea = u
		aU = y
		goto Y
	}
eK:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	il = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = dZ
	aJ = base.B2i32(dZ != il)
	cv = dY
	goto E
eJ:
	ik = *(*int32)(unsafe.Add(a, uint32(t)))
	dX = ik & 31
	goto eL
F:
	d0 = im
	goto G
H:
	in = m.G1
	d1 = 0
	if base.B2i32(in == d1)|base.B2i32(e == d1) != 0 {
		goto eM
	}
eN:
	ip = m.G1
	if ip != 0 {
		goto eO
	}
	iq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = iq
eP:
	aK = d3
	goto I
eM:
	d2 = 0
	cw = 1
	m.StepsLeft = c - 1
	Fn1346(m, d, d2, cw, cw)
	a = m.M
	c = m.StepsLeft
	io = m.G1
	if io == cw {
		g = d
		h = aI
		i = aJ
		j = cv
		k = v
		o = q
		p = f
		l = d2
		goto a
	}
	goto eN
eO:
	d3 = aI
	goto eP
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aK + 1
	is = 192
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(is)
	goto b
K:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = d4
	aN = base.B2i32(d4 != iu)
	goto L
M:
	d5 = iv
	goto N
O:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(e == 1) != 0 {
		goto eQ
	}
eR:
	iy = m.G1
	if iy != 0 {
		goto eS
	}
	iz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d6 = iz
eT:
	aP = d6
	goto P
eQ:
	aO = 1
	m.StepsLeft = c - 1
	Fn1346(m, d, 0, aO, aO)
	a = m.M
	c = m.StepsLeft
	ix = m.G1
	if ix == aO {
		g = d
		h = aM
		i = aN
		j = aL
		k = v
		o = q
		p = f
		l = aO
		goto a
	}
	goto eR
eS:
	d6 = aM
	goto eT
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP + 1
	iB = 195
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(iB)
	goto b
R:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = d7
	aS = base.B2i32(d7 != iD)
	goto S
T:
	d8 = iE
	goto U
V:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 2) != 0 {
		goto eU
	}
eV:
	iH = m.G1
	if iH != 0 {
		goto eW
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d9 = iI
eX:
	aT = d9
	goto W
eU:
	cB = 1
	m.StepsLeft = c - 1
	Fn1346(m, d, 0, cB, cB)
	a = m.M
	c = m.StepsLeft
	iG = m.G1
	if iG == cB {
		g = d
		h = aR
		i = aS
		j = aQ
		k = v
		o = q
		p = f
		l = 2
		goto a
	}
	goto eV
eW:
	d9 = aR
	goto eX
X:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aT + 1
	iK = 194
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(iK)
	goto b
Z:
	eb = cC >> 1
	r = eb
	aV = base.B2i32(-33 < eb)
	goto aa
ab:
	if aV != 0 {
		ew = aV
		cF = aU
		R = v
		goto aC
	}
	aW = base.B2i32(4294934527 < uint32(r))
	goto ac
ad:
	if aW != 0 {
		eh = aW
		ei = aU
		goto ak
	}
	iO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = base.B2i32(4 < uint32(iO-ec))
	cD = ec
	goto ae
af:
	ed = iP
	goto ag
ah:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(e == 3) != 0 {
		goto eY
	}
eZ:
	goto ai
eY:
	ee = 1
	m.StepsLeft = c - 1
	Fn1346(m, d, 0, 5, ee)
	a = m.M
	c = m.StepsLeft
	iR = m.G1
	if iR == ee {
		g = d
		h = r
		i = aX
		j = cD
		k = v
		o = q
		p = f
		l = 3
		goto a
	}
	goto eZ
aj:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ef + 1
	iT = 210
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(iT)
	iU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eg = 16711935
	*(*int32)(unsafe.Add(a, uint32(iU))) = base.I32_rotr(r, int32(24))&eg | base.I32_rotr(r&eg, int32(8))
	iV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iV + 4
	goto b
al:
	iX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cE = ej
	ah = iX - ej
	ai = base.B2i32(4294967167 < uint32(r))
	goto am
an:
	if ai != 0 {
		aZ = cE
		goto au
	}
	aY = base.B2i32(2 < uint32(ah))
	goto ao
ap:
	ek = iZ
	goto aq
ar:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(e == 4) != 0 {
		goto e0
	}
e1:
	goto as
e0:
	el = 1
	m.StepsLeft = c - 1
	Fn1346(m, d, 0, 3, el)
	a = m.M
	c = m.StepsLeft
	i1 = m.G1
	if i1 == el {
		g = d
		h = r
		i = aY
		j = ah
		k = ai
		o = q
		p = f
		l = 4
		goto a
	}
	goto e1
at:
	em = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = em + 1
	i3 = 209
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(i3)
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	en = 65535
	eo = r & en
	ep = 8
	i5 = (eo<<(uint(ep)%32) | int32(uint32(eo)>>(uint(ep)%32))) & en
	*(*uint16)(unsafe.Add(a, uint32(i4))) = uint16(i5)
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i6 + 2
	goto b
av:
	a0 = ah
	goto aw
ax:
	er = i7
	goto ay
az:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 5) != 0 {
		goto e2
	}
e3:
	jb = m.G1
	if jb != 0 {
		goto e4
	}
	jc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	et = jc
e5:
	a1 = et
	goto aA
e2:
	es = 1
	m.StepsLeft = c - 1
	Fn1346(m, d, 0, 2, es)
	a = m.M
	c = m.StepsLeft
	ja = m.G1
	if ja == es {
		g = d
		h = r
		i = aZ
		j = a0
		k = ai
		o = q
		p = f
		l = 5
		goto a
	}
	goto e3
e4:
	et = aZ
	goto e5
aB:
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1 + eu
	je = 208
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(je)
	ev = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ev + eu
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(r)
	goto b
aD:
	a2 = ew
	goto aE
aF:
	if a2 != 0 {
		eA = a2
		cH = cF
		goto aM
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = ex
	a4 = base.B2i32(ex != jh)
	goto aG
aH:
	ey = ji
	goto aI
aJ:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(e == 6) != 0 {
		goto e6
	}
e7:
	jl = m.G1
	if jl != 0 {
		goto e8
	}
	jm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ez = jm
e9:
	a5 = ez
	goto aK
e6:
	cG = 1
	m.StepsLeft = c - 1
	Fn1346(m, d, 0, cG, cG)
	a = m.M
	c = m.StepsLeft
	jk = m.G1
	if jk == cG {
		g = d
		h = r
		i = a3
		j = a4
		k = R
		o = q
		p = f
		l = 6
		goto a
	}
	goto e7
e8:
	ez = a3
	goto e9
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5 + 1
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(r)
	goto b
aN:
	a6 = eA
	goto aO
aP:
	if a6 != 0 {
		eH = a6
		cI = cH
		goto aW
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = eB
	a8 = base.B2i32(1 < uint32(jq-eB))
	goto aQ
aR:
	eC = jr
	goto aS
aT:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(e == 7) != 0 {
		goto fa
	}
fb:
	ju = m.G1
	if ju != 0 {
		goto fc
	}
	jv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eE = jv
fd:
	a9 = eE
	goto aU
fa:
	eD = 1
	m.StepsLeft = c - 1
	Fn1346(m, d, 0, 2, eD)
	a = m.M
	c = m.StepsLeft
	jt = m.G1
	if jt == eD {
		g = d
		h = r
		i = a7
		j = a8
		k = R
		o = q
		p = f
		l = 7
		goto a
	}
	goto fb
fc:
	eE = a7
	goto fd
aV:
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a9 + eF
	jx = 204
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(jx)
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eG + eF
	*(*uint8)(unsafe.Add(a, uint32(eG))) = uint8(r)
	goto b
aX:
	ba = eH
	goto aY
aZ:
	if ba != 0 {
		eN = ba
		eO = cI
		goto a6
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = base.B2i32(2 < uint32(jA-eI))
	cJ = eI
	goto a0
a1:
	eJ = jB
	goto a2
a3:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(e == 8) != 0 {
		goto fe
	}
ff:
	goto a4
fe:
	eK = 1
	m.StepsLeft = c - 1
	Fn1346(m, d, 0, 3, eK)
	a = m.M
	c = m.StepsLeft
	jD = m.G1
	if jD == eK {
		g = d
		h = r
		i = bb
		j = cJ
		k = R
		o = q
		p = f
		l = 8
		goto a
	}
	goto ff
a5:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eL + 1
	jF = 205
	*(*uint8)(unsafe.Add(a, uint32(eL))) = uint8(jF)
	jG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eM = 8
	jH = (r<<(uint(eM)%32) | int32(uint32(r)>>(uint(eM)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(jG))) = uint16(jH)
	jI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jI + 2
	goto b
a7:
	jK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = base.B2i32(4 < uint32(jK-eP))
	cK = eP
	goto a8
a9:
	eQ = jL
	goto ba
bb:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(e == 9) != 0 {
		goto fg
	}
fh:
	goto bc
fg:
	eR = 1
	m.StepsLeft = c - 1
	Fn1346(m, d, 0, 5, eR)
	a = m.M
	c = m.StepsLeft
	jN = m.G1
	if jN == eR {
		g = d
		h = r
		i = bc
		j = cK
		k = R
		o = q
		p = f
		l = 9
		goto a
	}
	goto fh
bd:
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eS + 1
	jP = 206
	*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(jP)
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eT = 16711935
	*(*int32)(unsafe.Add(a, uint32(jQ))) = base.I32_rotr(r, int32(24))&eT | base.I32_rotr(r&eT, int32(8))
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jR + 4
	goto b
bf:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+94)))
	al = base.B2i32(jT != 1)
	goto bg
bh:
	eV = jU
	goto bi
bj:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(e == 10) != 0 {
		goto fi
	}
	cL = al
fj:
	jY = m.G1
	if jY == 0 {
		goto fk
	}
	bd = d
	be = cL
fl:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 11) != 0 {
		goto fm
	}
	eX = bd
fn:
	j4 = m.G1
	if j4 == 0 {
		goto b
	}
	bf = eX
	cM = be
	goto bk
fi:
	m.StepsLeft = c - 1
	jW = Fn1378(m, d, z)
	a = m.M
	c = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		g = d
		h = z
		i = al
		j = aj
		k = ak
		o = q
		p = f
		l = 10
		goto a
	}
	cL = jW
	goto fj
fk:
	if cL != 0 {
		goto b
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+80))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j0
	bd = C + 16
	be = jZ
	goto fl
fm:
	eW = 1
	m.StepsLeft = c - 1
	j2 = Fn8516(m, z, be, eW, bd)
	a = m.M
	c = m.StepsLeft
	j3 = m.G1
	if j3 == eW {
		g = bd
		h = z
		i = be
		j = aj
		k = ak
		o = q
		p = f
		l = 11
		goto a
	}
	eX = j2
	goto fn
bl:
	am = 0
	j6 = m.G0
	cN = j6 - 16
	if z == am {
		goto h
	}
	if z&3 != 0 {
		goto h
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if j7&31 != 20 {
		goto h
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	cS = j8
n:
	bi = cS
	goto bm
h:
	if 44799 < uint32(z) {
		goto fo
	}
	eY = 8
fp:
	bg = int32(uint32(z) >> (uint(eY) % 32))
	if bg == 0 {
		cR = am
		goto o
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(j9) <= uint32(bg) {
		cR = am
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = cO
	eZ = cO + 20
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(cO+16))))
	if ka&1 == 0 {
		goto fq
	}
	cP = eZ
fr:
	e0 = int32(uint32(bg) >> 9)
	kc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if uint32(kc) <= uint32(e0) {
		bh = am
		goto p
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(kd+e0<<2)))
	if cQ == 0 {
		bh = am
		goto p
	}
	e1 = cQ + 20
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+16))))
	if ke&1 != 0 {
		goto fs
	}
	kf = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = kf
ft:
	bh = e2 + bg&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = cN + 12
	if bh == 0 {
		goto fu
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	cR = kg
o:
	cS = cR
	goto n
fo:
	eY = 12
	goto fp
fq:
	kb = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cP = kb
	goto fr
fs:
	e2 = e1
	goto ft
fu:
	cS = 0
	goto n
bn:
	m.StepsLeft = c - 1
	Fn1379(m, bf, bi)
	a = m.M
	c = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		g = bf
		h = bi
		i = cM
		j = aj
		k = ak
		o = q
		p = f
		l = 12
		goto a
	}
	goto bo
bq:
	if cT == 0 {
		goto fv
	}
	switch D {
	case 0:
		an = 18728596
		goto e
	default:
	case 2:
		goto fw
	case 6:
		goto fx
	}
	if D&1 != 0 {
		goto fy
	}
	e4 = 18730076
fz:
	an = e4
e:
	e5 = *(*int32)(unsafe.Add(a, _consts[12]))
	kl = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = base.B2i32(e5 == kl)
	bk = e5
	goto br
fv:
	an = D + 4
	goto e
fx:
	an = 18728592
	goto e
fw:
	an = 18728588
	goto e
fy:
	e4 = 18728524
	goto fz
bs:
	e6 = km
	goto bt
bu:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(e == 13) != 0 {
		goto fA
	}
	cU = ao
fB:
	kq = m.G1
	if cU != 0 {
		goto fC
	}
	e7 = 1
fD:
	if e7 == 0 {
		goto b
	}
	cV = cU
	goto bv
fA:
	m.StepsLeft = c - 1
	ko = Fn1378(m, S, D)
	a = m.M
	c = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		g = S
		h = D
		i = ao
		j = bk
		k = bj
		o = q
		p = f
		l = 13
		goto a
	}
	cU = ko
	goto fB
fC:
	e7 = kq
	goto fD
bw:
	m.StepsLeft = c - 1
	Fn1379(m, S, D)
	a = m.M
	c = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		g = S
		h = D
		i = cV
		j = bk
		k = bj
		o = q
		p = f
		l = 14
		goto a
	}
	goto bx
bz:
	if cW == 0 {
		goto fE
	}
	switch E {
	case 0:
		ap = 18728596
		goto f
	default:
	case 2:
		goto fF
	case 6:
		goto fG
	}
	if E&1 != 0 {
		goto fH
	}
	e9 = 18730076
fI:
	ap = e9
f:
	fa = *(*int32)(unsafe.Add(a, _consts[13]))
	kv = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = base.B2i32(fa == kv)
	bm = fa
	goto bA
fE:
	ap = E + 4
	goto f
fG:
	ap = 18728592
	goto f
fF:
	ap = 18728588
	goto f
fH:
	e9 = 18728524
	goto fI
bB:
	fb = kw
	goto bC
bD:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(e == 15) != 0 {
		goto fJ
	}
	cX = aq
fK:
	kA = m.G1
	if cX != 0 {
		goto fL
	}
	fc = 1
fM:
	if fc == 0 {
		goto b
	}
	cY = cX
	goto bE
fJ:
	m.StepsLeft = c - 1
	ky = Fn1378(m, T, E)
	a = m.M
	c = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		g = T
		h = E
		i = aq
		j = bm
		k = bl
		o = q
		p = f
		l = 15
		goto a
	}
	cX = ky
	goto fK
fL:
	fc = kA
	goto fM
bF:
	m.StepsLeft = c - 1
	Fn1376(m, T, E)
	a = m.M
	c = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		g = T
		h = E
		i = cY
		j = bm
		k = bl
		o = q
		p = f
		l = 16
		goto a
	}
	goto bG
bI:
	if cZ == 0 {
		goto fN
	}
	switch F {
	case 0:
		ar = 18728596
		goto g
	default:
	case 2:
		goto fO
	case 6:
		goto fP
	}
	if F&1 != 0 {
		goto fQ
	}
	fe = 18730076
fR:
	ar = fe
g:
	ff = *(*int32)(unsafe.Add(a, _consts[14]))
	kF = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = base.B2i32(ff == kF)
	bo = ff
	goto bJ
fN:
	ar = F + 4
	goto g
fP:
	ar = 18728592
	goto g
fO:
	ar = 18728588
	goto g
fQ:
	fe = 18728524
	goto fR
bK:
	fg = kG
	goto bL
bM:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 17) != 0 {
		goto fS
	}
	c0 = as
fT:
	kK = m.G1
	if c0 != 0 {
		goto fU
	}
	fh = 1
fV:
	if fh == 0 {
		goto b
	}
	c1 = c0
	goto bN
fS:
	m.StepsLeft = c - 1
	kI = Fn1378(m, U, F)
	a = m.M
	c = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		g = U
		h = F
		i = as
		j = bo
		k = bn
		o = q
		p = f
		l = 17
		goto a
	}
	c0 = kI
	goto fT
fU:
	fh = kK
	goto fV
bO:
	m.StepsLeft = c - 1
	Fn1380(m, U, F)
	a = m.M
	c = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		g = U
		h = F
		i = c1
		j = bo
		k = bn
		o = q
		p = f
		l = 18
		goto a
	}
	goto bP
bR:
	bp = fi
	goto bS
bT:
	fj = 0
	kQ = m.G1
	if kQ == 2 {
		goto fW
	}
	bq = B
	V = bp
	fk = fj
fX:
	kY = m.G1
	if kY == 2 {
		goto fY
	}
	fl = fj
fZ:
	k5 = m.G1
	if k5 == 0 {
		goto f0
	}
	W = fk
f1:
	k7 = m.G1
	fn = 0
	if base.B2i32(k7 == fn)|base.B2i32(fl == fn) != 0 {
		goto f2
	}
	H = bq
f3:
	la = m.G1
	if la == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lo = m.G1
	if lo == 1 {
		g = b
		h = B
		i = bp
		j = c2
		k = K
		o = q
		p = f
		l = 19
		goto a
	}
	bs = fu
	goto bU
fW:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 12
	kU = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(c3)))
	kW = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	bq = kV
	V = kX
	fk = kW
	goto fX
f5:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = 0
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bq
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = W
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 12
	fu = 0
	goto q
fY:
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 - 4
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	fl = k4
	goto fZ
f0:
	k6 = m.G0
	fm = k6 - 16
	m.G0 = fm
	W = fm
	goto f1
f2:
	m.StepsLeft = c - 1
	k8 = Fn5989(m, bq)
	a = m.M
	c = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		goto f5
	}
	H = k8
	goto f3
f4:
	if H&1 != 0 {
		goto f6
	}
	fp = *(*int32)(unsafe.Add(a, uint32(H)))
	if fp&16384 == 0 {
		goto f7
	}
	c4 = H + 12
	fq = int32(uint32(fp)>>15) & 511
f8:
	br = c4
	c5 = fq<<2 + c4
f9:
	at = c5
	c6 = br - c5
ga:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(at) <= uint32(br) {
		goto gb
	}
	fr = 4
	fs = at - fr
	ld = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ld == 0 {
		at = fs
		c6 = c6 + fr
		goto ga
	}
gb:
	if at == br {
		goto gc
	}
	le = *(*int32)(unsafe.Add(a, uint32(at-4)))
	ft = base.I32_clz(le)
	if V != 0 {
		goto gd
	}
ge:
	c8 = 0 - (c6 + int32(uint32(ft)>>3))
r:
	m.G0 = W + 16
	fu = c8
	goto q
f6:
	fo = H >> 31
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = H>>1 ^ fo - fo
	br = W + 12
	c5 = W + 16
	goto f9
f7:
	lb = *(*int32)(unsafe.Add(a, uint32(H+16)))
	lc = *(*int32)(unsafe.Add(a, uint32(H+12)))
	c4 = lb
	fq = lc
	goto f8
gc:
	c7 = 0
	if V == c7 {
		c8 = c7
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	c8 = c7
	goto r
gd:
	*(*int32)(unsafe.Add(a, uint32(V))) = ft & 7
	goto ge
bV:
	lq = *(*int32)(unsafe.Add(a, uint32(B)))
	L = base.B2i32(int32(uint32(lq)>>13)&1 == 0)
	goto bW
bX:
	if L != 0 {
		Z = B
		dn = bs
		f6 = L
		x = K
		cq = q
		goto cS
	}
	bt = base.B2i32(uint32(bs) < 9)
	goto bY
bZ:
	if bt != 0 {
		au = bt
		goto k
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	fw = base.B2i32(fv != 1)
	if fv != 1 {
		au = fw
		goto k
	}
	da = fw
	goto b0
b1:
	m.StepsLeft = c - 1
	lu = Fn1378(m, b, B)
	a = m.M
	c = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		g = b
		h = B
		i = da
		j = L
		k = K
		o = q
		p = f
		l = 20
		goto a
	}
	db = lu
	goto b2
b3:
	fx = lw
	goto b4
b5:
	ly = m.G1
	if ly == 2 {
		goto gf
	}
	av = B
	dK = 0
gg:
	lE = m.G1
	if lE == 2 {
		goto gh
	}
	dc = 0
gi:
	lL = m.G1
	fz = 0
	if base.B2i32(lL == fz)|base.B2i32(dc == fz) != 0 {
		goto gj
	}
	aG = dK
gk:
	lN = m.G1
	if lN == 0 {
		goto gl
	}
	dd = av
gm:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(dc == 1) != 0 {
		goto gn
	}
gp:
	lS = m.G1
	if lS == 0 {
		goto gq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	l4 = m.G1
	if l4 == 1 {
		g = b
		h = B
		i = au
		j = L
		k = K
		o = q
		p = f
		l = 21
		goto a
	}
	s = hr
	goto b6
gf:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 12
	lC = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(fy)))
	qi = *(*int64)(unsafe.Add(a, uint32(fy)+4))
	av = lD
	dK = qi
	goto gg
t:
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = fC
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 4
	lY = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fB
	*(*int64)(unsafe.Add(a, uint32(fD)+4)) = hq
	lZ = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l3 + 12
	hr = 0
	goto s
gh:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	dc = lK
	goto gi
gj:
	m.StepsLeft = c - 1
	qj = Fn3191(m, av, 16857864)
	a = m.M
	c = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		fB = av
		hq = dK
		fC = 0
		goto t
	}
	aG = qj
	goto gk
gl:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if lO&32 != 0 {
		goto gr
	}
	if 9223372036854775808 < uint64(aG) {
		goto gs
	}
	hp = 0 - aG
gt:
	hr = hp
	goto s
gs:
	lP = *(*int32)(unsafe.Add(a, _consts[15]))
	dd = lP
	goto gm
gr:
	hp = aG
	goto gt
gn:
	m.StepsLeft = c - 1
	Fn3887(m, dd, 16857841, 0)
	a = m.M
	c = m.StepsLeft
	fA = 1
	lR = m.G1
	if lR == fA {
		fB = dd
		hq = aG
		fC = fA
		goto t
	}
	goto gp
gq:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	bu = B
	goto b8
b9:
	if bu != 0 {
		fM = bu
		dg = au
		dh = L
		ay = K
		goto cq
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = l8
	bv = l7
	Y = base.I32_wrap_i64(s)
	aw = base.B2i32(127 < uint64(s))
	goto ca
cb:
	if aw != 0 {
		ax = X
		df = bv
		goto ci
	}
	bw = base.B2i32(X != bv)
	goto cc
cd:
	fE = ma
	goto ce
cf:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(e == 22) != 0 {
		goto gu
	}
gv:
	md = m.G1
	if md != 0 {
		goto gw
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fF = me
gx:
	bx = fF
	goto cg
gu:
	de = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, de, de)
	a = m.M
	c = m.StepsLeft
	mc = m.G1
	if mc == de {
		g = b
		h = X
		i = bw
		j = Y
		k = aw
		o = s
		p = f
		l = 22
		goto a
	}
	goto gv
gw:
	fF = X
	goto gx
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx + 1
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(Y)
	goto b
cj:
	by = df
	goto ck
cl:
	fH = mg
	goto cm
cn:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(e == 23) != 0 {
		goto gy
	}
gz:
	mk = m.G1
	if mk != 0 {
		goto gA
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fJ = ml
gB:
	bz = fJ
	goto co
gy:
	fI = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 2, fI)
	a = m.M
	c = m.StepsLeft
	mj = m.G1
	if mj == fI {
		g = b
		h = ax
		i = by
		j = Y
		k = aw
		o = s
		p = f
		l = 23
		goto a
	}
	goto gz
gA:
	fJ = ax
	goto gB
cp:
	fK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz + fK
	mn = 204
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(mn)
	fL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fL + fK
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(Y)
	goto b
cr:
	bA = fM
	goto cs
ct:
	if bA != 0 {
		fU = bA
		dj = dg
		dk = dh
		goto cA
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bB = base.I32_wrap_i64(s)
	bC = base.B2i32(2 < uint32(mq-fN))
	di = fN
	goto cu
cv:
	fO = mr
	goto cw
cx:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(e == 24) != 0 {
		goto gC
	}
gD:
	goto cy
gC:
	fP = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 3, fP)
	a = m.M
	c = m.StepsLeft
	mt = m.G1
	if mt == fP {
		g = b
		h = bB
		i = bC
		j = di
		k = ay
		o = s
		p = f
		l = 24
		goto a
	}
	goto gD
cz:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fQ + 1
	mv = 205
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(mv)
	mw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fR = 65535
	fS = bB & fR
	fT = 8
	mx = (fS<<(uint(fT)%32) | int32(uint32(fS)>>(uint(fT)%32))) & fR
	*(*uint16)(unsafe.Add(a, uint32(mw))) = uint16(mx)
	my = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = my + 2
	goto b
cB:
	bD = fU
	goto cC
cD:
	if bD != 0 {
		f0 = bD
		f1 = dj
		dm = dk
		goto cK
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = base.I32_wrap_i64(s)
	bE = base.B2i32(4 < uint32(mB-fV))
	dl = fV
	goto cE
cF:
	fW = mC
	goto cG
cH:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(e == 25) != 0 {
		goto gE
	}
gF:
	goto cI
gE:
	fX = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 5, fX)
	a = m.M
	c = m.StepsLeft
	mE = m.G1
	if mE == fX {
		g = b
		h = az
		i = bE
		j = dl
		k = ay
		o = s
		p = f
		l = 25
		goto a
	}
	goto gF
cJ:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fY + 1
	mG = 206
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(mG)
	mH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fZ = 16711935
	*(*int32)(unsafe.Add(a, uint32(mH))) = base.I32_rotr(az, int32(24))&fZ | base.I32_rotr(az&fZ, int32(8))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mI + 4
	goto b
cL:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bF = f2
	bG = base.B2i32(8 < uint32(mK-f2))
	goto cM
cN:
	f3 = mL
	goto cO
cP:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(e == 26) != 0 {
		goto gG
	}
gH:
	mO = m.G1
	if mO != 0 {
		goto gI
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f5 = mP
gJ:
	bH = f5
	goto cQ
gG:
	f4 = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 9, f4)
	a = m.M
	c = m.StepsLeft
	mN = m.G1
	if mN == f4 {
		g = b
		h = bF
		i = bG
		j = dm
		k = ay
		o = s
		p = f
		l = 26
		goto a
	}
	goto gH
gI:
	f5 = bF
	goto gJ
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH + 1
	mR = 207
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(mR)
	mS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hs = 40
	ht = 65280
	hu = 56
	hv = 8
	hw = 4278190080
	hx = 24
	hy = 16711680
	*(*int64)(unsafe.Add(a, uint32(mS))) = int64(uint64(s)>>(uint(hs)%64))&ht | int64(uint64(s)>>(uint(hu)%64)) | (int64(uint64(s)>>(uint(hv)%64))&hw | int64(uint64(s)>>(uint(hx)%64))&hy) | (s&hy<<(uint(hx)%64) | s&hw<<(uint(hv)%64) | (s&ht<<(uint(hs)%64) | s<<(uint(hu)%64)))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mT + 8
	goto b
cT:
	mV = *(*int32)(unsafe.Add(a, uint32(C)+28))
	f7 = base.B2i32(mV == 0)
	bI = base.B2i32(uint32(f7+dn) < 9)
	N = f7
	goto cU
cV:
	if bI != 0 {
		O = bI
		goto l
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	f9 = base.B2i32(f8 != 1)
	if f8 != 1 {
		O = f9
		goto l
	}
	do = f9
	goto cW
cX:
	m.StepsLeft = c - 1
	mY = Fn1378(m, b, Z)
	a = m.M
	c = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		g = b
		h = Z
		i = do
		j = N
		k = x
		o = cq
		p = f
		l = 27
		goto a
	}
	dp = mY
	goto cY
cZ:
	ga = m0
	goto c0
c1:
	m2 = m.G1
	if m2 == 2 {
		goto gK
	}
	aA = Z
	dL = 0
gL:
	m8 = m.G1
	if m8 == 2 {
		goto gM
	}
	dq = 0
gN:
	nf = m.G1
	gc = 0
	if base.B2i32(nf == gc)|base.B2i32(dq == gc) != 0 {
		goto gO
	}
	ad = dL
gP:
	nh = m.G1
	if nh == 0 {
		goto gQ
	}
	dr = aA
gR:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(dq == 1) != 0 {
		goto gS
	}
gT:
	nm = m.G1
	if nm == 0 {
		goto gU
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	nw = m.G1
	if nw == 1 {
		g = b
		h = Z
		i = O
		j = N
		k = x
		o = cq
		p = f
		l = 28
		goto a
	}
	n = hB
	goto c2
gK:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 12
	m6 = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(m6)))
	m7 = *(*int32)(unsafe.Add(a, uint32(gb)))
	qk = *(*int64)(unsafe.Add(a, uint32(gb)+4))
	aA = m7
	dL = qk
	goto gL
v:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = gf
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = ge
	*(*int64)(unsafe.Add(a, uint32(gg)+4)) = hA
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 12
	hB = 0
	goto u
gM:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	dq = ne
	goto gN
gO:
	m.StepsLeft = c - 1
	ql = Fn3191(m, aA, 16857873)
	a = m.M
	c = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		ge = aA
		hA = dL
		gf = 0
		goto v
	}
	ad = ql
	goto gP
gQ:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if ni&32 != 0 {
		goto gV
	}
	if 9223372036854775808 < uint64(ad) {
		goto w
	}
	hz = 0 - ad
gW:
	hB = hz
	goto u
w:
	nj = *(*int32)(unsafe.Add(a, _consts[15]))
	dr = nj
	goto gR
gV:
	if 0 <= ad {
		hz = ad
		goto gW
	}
	goto w
gS:
	m.StepsLeft = c - 1
	Fn3887(m, dr, 16975145, 0)
	a = m.M
	c = m.StepsLeft
	gd = 1
	nl = m.G1
	if nl == gd {
		ge = dr
		hA = ad
		gf = gd
		goto v
	}
	goto gT
gU:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	bJ = Z
	goto c4
c5:
	if bJ != 0 {
		gI = bJ
		dv = O
		dw = N
		goto dG
	}
	bK = base.B2i32(18446744073709518847 < uint64(n))
	goto c6
c7:
	if bK != 0 {
		gt = bK
		gu = O
		gv = N
		goto do
	}
	bL = base.B2i32(18446744071562067967 < uint64(n))
	goto c8
c9:
	if bL != 0 {
		gl = bL
		gm = O
		goto dg
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bM = gh
	bN = base.B2i32(8 < uint32(nB-gh))
	goto da
db:
	gi = nC
	goto dc
dd:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(e == 29) != 0 {
		goto gX
	}
gY:
	nF = m.G1
	if nF != 0 {
		goto gZ
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gk = nG
g0:
	bO = gk
	goto de
gX:
	gj = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 9, gj)
	a = m.M
	c = m.StepsLeft
	nE = m.G1
	if nE == gj {
		g = b
		h = bM
		i = bN
		j = N
		k = x
		o = n
		p = f
		l = 29
		goto a
	}
	goto gY
gZ:
	gk = bM
	goto g0
df:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO + 1
	nI = 211
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(nI)
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hC = 40
	hD = 65280
	hE = 56
	hF = 8
	hG = 4278190080
	hH = 24
	hI = 16711680
	*(*int64)(unsafe.Add(a, uint32(nJ))) = int64(uint64(n)>>(uint(hC)%64))&hD | int64(uint64(n)>>(uint(hE)%64)) | (int64(uint64(n)>>(uint(hF)%64))&hG | int64(uint64(n)>>(uint(hH)%64))&hI) | (n&hI<<(uint(hH)%64) | n&hG<<(uint(hF)%64) | (n&hD<<(uint(hC)%64) | n<<(uint(hE)%64)))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nK + 8
	goto b
dh:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = base.I32_wrap_i64(n)
	bP = base.B2i32(4 < uint32(nM-gn))
	ds = gn
	goto di
dj:
	gp = nN
	goto dk
dl:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(e == 30) != 0 {
		goto g1
	}
g2:
	goto dm
g1:
	gq = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 5, gq)
	a = m.M
	c = m.StepsLeft
	nP = m.G1
	if nP == gq {
		g = b
		h = aB
		i = bP
		j = ds
		k = x
		o = n
		p = f
		l = 30
		goto a
	}
	goto g2
dn:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gr + 1
	nR = 210
	*(*uint8)(unsafe.Add(a, uint32(gr))) = uint8(nR)
	nS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gs = 16711935
	*(*int32)(unsafe.Add(a, uint32(nS))) = base.I32_rotr(aB, int32(24))&gs | base.I32_rotr(aB&gs, int32(8))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nT + 4
	goto b
dp:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dt = gw
	bQ = nV - gw
	bR = base.B2i32(18446744073709551487 < uint64(n))
	goto dq
dr:
	if bR != 0 {
		bU = dt
		du = bQ
		goto dy
	}
	bS = base.I32_wrap_i64(n)
	bT = base.B2i32(2 < uint32(bQ))
	goto ds
dt:
	gx = nX
	goto du
dv:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(e == 31) != 0 {
		goto g3
	}
g4:
	goto dw
g3:
	gy = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 3, gy)
	a = m.M
	c = m.StepsLeft
	nZ = m.G1
	if nZ == gy {
		g = b
		h = bS
		i = bT
		j = bR
		k = x
		o = n
		p = f
		l = 31
		goto a
	}
	goto g4
dx:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gz + 1
	n1 = 209
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(n1)
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gA = 65535
	gB = bS & gA
	gC = 8
	n3 = (gB<<(uint(gC)%32) | int32(uint32(gB)>>(uint(gC)%32))) & gA
	*(*uint16)(unsafe.Add(a, uint32(n2))) = uint16(n3)
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n4 + 2
	goto b
dz:
	bV = base.B2i32(1 < uint32(du))
	bW = base.I32_wrap_i64(n)
	goto dA
dB:
	gD = n6
	goto dC
dD:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(e == 32) != 0 {
		goto g5
	}
g6:
	n9 = m.G1
	if n9 != 0 {
		goto g7
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gF = oa
g8:
	bX = gF
	goto dE
g5:
	gE = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 2, gE)
	a = m.M
	c = m.StepsLeft
	n8 = m.G1
	if n8 == gE {
		g = b
		h = bU
		i = bV
		j = bW
		k = x
		o = n
		p = f
		l = 32
		goto a
	}
	goto g6
g7:
	gF = bU
	goto g8
dF:
	gG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX + gG
	oc = 208
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(oc)
	gH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gH + gG
	*(*uint8)(unsafe.Add(a, uint32(gH))) = uint8(bW)
	goto b
dH:
	bY = gI
	goto dI
dJ:
	if bY != 0 {
		gM = bY
		dy = dv
		dz = dw
		goto dQ
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	of = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bZ = gJ
	b0 = base.I32_wrap_i64(n)
	b1 = base.B2i32(gJ != of)
	goto dK
dL:
	gK = og
	goto dM
dN:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(e == 33) != 0 {
		goto g9
	}
ha:
	oj = m.G1
	if oj != 0 {
		goto hb
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gL = ok
hc:
	b2 = gL
	goto dO
g9:
	dx = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, dx, dx)
	a = m.M
	c = m.StepsLeft
	oi = m.G1
	if oi == dx {
		g = b
		h = bZ
		i = b0
		j = b1
		k = x
		o = n
		p = f
		l = 33
		goto a
	}
	goto ha
hb:
	gL = bZ
	goto hc
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b2 + 1
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b0)
	goto b
dR:
	b3 = gM
	goto dS
dT:
	if b3 != 0 {
		g0 = b3
		dC = dy
		cb = dz
		goto ea
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = gN
	b4 = oo - gN
	b5 = base.B2i32(255 < uint64(n))
	goto dU
dV:
	if b5 != 0 {
		gT = aC
		dA = b4
		dB = b5
		goto d2
	}
	b6 = base.B2i32(1 < uint32(b4))
	b7 = base.I32_wrap_i64(n)
	goto dW
dX:
	gO = oq
	goto dY
dZ:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(e == 34) != 0 {
		goto hd
	}
he:
	ot = m.G1
	if ot != 0 {
		goto hf
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gQ = ou
hg:
	b8 = gQ
	goto d0
hd:
	gP = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 2, gP)
	a = m.M
	c = m.StepsLeft
	os = m.G1
	if os == gP {
		g = b
		h = aC
		i = b6
		j = b7
		k = x
		o = n
		p = f
		l = 34
		goto a
	}
	goto he
hf:
	gQ = aC
	goto hg
d1:
	gR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8 + gR
	ow = 204
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(ow)
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gS + gR
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(b7)
	goto b
d3:
	b9 = base.I32_wrap_i64(n)
	ca = base.B2i32(2 < uint32(dA))
	goto d4
d5:
	gU = oy
	goto d6
d7:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(e == 35) != 0 {
		goto hh
	}
hi:
	goto d8
hh:
	gV = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 3, gV)
	a = m.M
	c = m.StepsLeft
	oA = m.G1
	if oA == gV {
		g = b
		h = b9
		i = ca
		j = dB
		k = x
		o = n
		p = f
		l = 35
		goto a
	}
	goto hi
d9:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gW + 1
	oC = 205
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gX = 65535
	gY = b9 & gX
	gZ = 8
	oE = (gY<<(uint(gZ)%32) | int32(uint32(gY)>>(uint(gZ)%32))) & gX
	*(*uint16)(unsafe.Add(a, uint32(oD))) = uint16(oE)
	oF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oF + 2
	goto b
eb:
	cc = g0
	goto ec
ed:
	if cc != 0 {
		g5 = cc
		g6 = dC
		goto ek
	}
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = base.I32_wrap_i64(n)
	cd = base.B2i32(4 < uint32(oI-oJ))
	goto ee
ef:
	g1 = oK
	goto eg
eh:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(e == 36) != 0 {
		goto hj
	}
hk:
	goto ei
hj:
	g2 = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 5, g2)
	a = m.M
	c = m.StepsLeft
	oM = m.G1
	if oM == g2 {
		g = b
		h = aD
		i = cd
		j = cb
		k = x
		o = n
		p = f
		l = 36
		goto a
	}
	goto hk
ej:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g3 + 1
	oO = 206
	*(*uint8)(unsafe.Add(a, uint32(g3))) = uint8(oO)
	oP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g4 = 16711935
	*(*int32)(unsafe.Add(a, uint32(oP))) = base.I32_rotr(aD, int32(24))&g4 | base.I32_rotr(aD&g4, int32(8))
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oQ + 4
	goto b
el:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ce = g7
	cf = base.B2i32(8 < uint32(oS-g7))
	goto em
en:
	g8 = oT
	goto eo
ep:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(e == 37) != 0 {
		goto hl
	}
hm:
	oW = m.G1
	if oW != 0 {
		goto hn
	}
	oX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ha = oX
ho:
	cg = ha
	goto eq
hl:
	g9 = 1
	m.StepsLeft = c - 1
	Fn1346(m, b, 0, 9, g9)
	a = m.M
	c = m.StepsLeft
	oV = m.G1
	if oV == g9 {
		g = b
		h = ce
		i = cf
		j = cb
		k = x
		o = n
		p = f
		l = 37
		goto a
	}
	goto hm
hn:
	ha = ce
	goto ho
er:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg + 1
	oZ = 207
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(oZ)
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hJ = 40
	hK = 65280
	hL = 56
	hM = 8
	hN = 4278190080
	hO = 24
	hP = 16711680
	*(*int64)(unsafe.Add(a, uint32(o0))) = int64(uint64(n)>>(uint(hJ)%64))&hK | int64(uint64(n)>>(uint(hL)%64)) | (int64(uint64(n)>>(uint(hM)%64))&hN | int64(uint64(n)>>(uint(hO)%64))&hP) | (n&hP<<(uint(hO)%64) | n&hN<<(uint(hM)%64) | (n&hK<<(uint(hJ)%64) | n<<(uint(hL)%64)))
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o1 + 8
	goto b
et:
	hb = 0
	o3 = m.G1
	if o3 == 2 {
		goto hp
	}
	w = ch
	hc = hb
	Q = float64(0)
hq:
	pa = m.G1
	if pa == 2 {
		goto hr
	}
	aa = hb
hs:
	ph = m.G1
	if ph != 0 {
		goto ht
	}
	dF = base.B2i32(w == 0)
hu:
	pi = m.G1
	if pi == 0 {
		goto hv
	}
	dG = dF
hw:
	pk = m.G1
	hf = 0
	if base.B2i32(pk == hf)|base.B2i32(aa == hf) != 0 {
		goto hx
	}
hy:
	pm = m.G1
	if pm == 0 {
		goto hz
	}
	hg = dG
hA:
	pn = m.G1
	if pn == 0 {
		goto hB
	}
	ab = hg
hC:
	pp = m.G1
	if pp == 0 {
		goto hD
	}
hE:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(aa == 1) != 0 {
		goto hF
	}
	dM = Q
hG:
	ps = m.G1
	if ps == 0 {
		goto hH
	}
	dN = dM
hI:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(aa == 2) != 0 {
		goto hJ
	}
	dO = dN
hK:
	pv = m.G1
	if pv == 0 {
		goto hL
	}
	dP = dO
hM:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(aa == 3) != 0 {
		goto hN
	}
hO:
	py = m.G1
	if py == 0 {
		goto hP
	}
	hX = dP
hQ:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(aa == 4) != 0 {
		goto hR
	}
	hj = w
hS:
	pC = m.G1
	if pC == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	pM = m.G1
	if pM == 1 {
		g = A
		h = ch
		i = dD
		j = ci
		k = cj
		o = cr
		p = f
		l = 38
		goto a
	}
	ct = ae
	goto eu
hp:
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 - 16
	o7 = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(o7)))
	o8 = *(*int32)(unsafe.Add(a, uint32(dE)))
	o9 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	qn = *(*float64)(unsafe.Add(a, uint32(dE)+8))
	w = o8
	hc = o9
	Q = qn
	goto hq
d:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = aF
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 4
	pI = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = w
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = aE
	*(*float64)(unsafe.Add(a, uint32(dH)+8)) = aH
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 16
	ae = float64(0)
	goto c
hr:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	aa = pg
	goto hs
ht:
	dF = hc
	goto hu
hv:
	if dF == 0 {
		goto hU
	}
hV:
	hd = 0
	he = base.B2i32(w&1 == hd)
	if he == hd {
		goto hW
	}
	dG = he
	goto hw
hU:
	pj = base.B2i32(w&3 == 0)
	if w&3 == 0 {
		hg = pj
		goto hA
	}
	goto hV
hW:
	ae = base.F64_convert_i32_s(w >> 1)
	goto c
hx:
	m.StepsLeft = c - 1
	Fn3930(m, w, 16798671)
	a = m.M
	c = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		aE = dG
		aH = Q
		aF = 0
		goto d
	}
	goto hy
hz:
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	po = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = po&31 - 4
	goto hC
hD:
	switch ab {
	case 0:
		goto hX
	case 1:
		dP = Q
		goto hM
	default:
		hX = Q
		goto hQ
	case 6:
	case 11:
		dN = Q
		goto hI
	}
	goto hE
hX:
	qo = *(*float64)(unsafe.Add(a, uint32(w+12)))
	ae = qo
	goto c
hF:
	m.StepsLeft = c - 1
	qp = Fn3195(m, w)
	a = m.M
	c = m.StepsLeft
	hh = 1
	pr = m.G1
	if pr == hh {
		aE = ab
		aH = Q
		aF = hh
		goto d
	}
	dM = qp
	goto hG
hH:
	ae = dM
	goto c
hJ:
	m.StepsLeft = c - 1
	qq = Fn6006(m, w)
	a = m.M
	c = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		aE = ab
		aH = dN
		aF = 2
		goto d
	}
	dO = qq
	goto hK
hL:
	ae = dO
	goto c
hN:
	m.StepsLeft = c - 1
	Fn3930(m, w, 16798671)
	a = m.M
	c = m.StepsLeft
	px = m.G1
	if px == 1 {
		aE = ab
		aH = dP
		aF = 3
		goto d
	}
	goto hO
hP:
	base.Wasm_trap_unreachable()
	for {
	}
hR:
	hi = 4
	m.StepsLeft = c - 1
	pA = Fn5985(m, w, hi, 16798671, 3505)
	a = m.M
	c = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		aE = ab
		aH = hX
		aF = hi
		goto d
	}
	hj = pA
	goto hS
hT:
	qr = *(*float64)(unsafe.Add(a, uint32(hj+12)))
	ae = qr
	goto c
ev:
	pO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ck = hk
	cl = base.B2i32(8 < uint32(pO-hk))
	goto ew
ex:
	hl = pP
	goto ey
ez:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(e == 39) != 0 {
		goto hY
	}
hZ:
	pS = m.G1
	if pS != 0 {
		goto h0
	}
	pT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hn = pT
h1:
	cm = hn
	goto eA
hY:
	hm = 1
	m.StepsLeft = c - 1
	Fn1346(m, A, 0, 9, hm)
	a = m.M
	c = m.StepsLeft
	pR = m.G1
	if pR == hm {
		g = A
		h = ck
		i = cl
		j = ci
		k = cj
		o = cr
		p = ct
		l = 39
		goto a
	}
	goto hZ
h0:
	hn = ck
	goto h1
eB:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cm + 1
	pV = 203
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(pV)
	J = base.I64_reinterpret_f64(ct)
	hQ = 56
	pW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hR = 40
	hS = 65280
	hT = 8
	hU = 4278190080
	hV = 24
	hW = 16711680
	*(*int64)(unsafe.Add(a, uint32(pW))) = int64(uint64(J)>>(uint(hR)%64))&hS | int64(uint64(J)>>(uint(hQ)%64)) | (int64(uint64(J)>>(uint(hT)%64))&hU | int64(uint64(J)>>(uint(hV)%64))&hW) | (J&hW<<(uint(hV)%64) | J&hU<<(uint(hT)%64) | (J<<(uint(hQ)%64) | J&hS<<(uint(hR)%64)))
	pX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = pX + 8
	goto b
eC:
	m.StepsLeft = c - 1
	pZ = Fn1378(m, P, ac)
	a = m.M
	c = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		g = P
		h = ac
		i = cn
		j = co
		k = cp
		o = cs
		p = cu
		l = 40
		goto a
	}
	dI = pZ
	goto eD
eE:
	if dI != 0 {
		goto b
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(P)+80))
	p3 = *(*int32)(unsafe.Add(a, uint32(P)+84))
	*(*int32)(unsafe.Add(a, uint32(C))) = p3
	dJ = p2
	goto eF
eG:
	ho = 1
	m.StepsLeft = c - 1
	p5 = Fn8516(m, ac, dJ, ho, C)
	a = m.M
	c = m.StepsLeft
	p6 = m.G1
	if p6 == ho {
		g = P
		h = ac
		i = dJ
		j = co
		k = cp
		o = cs
		p = cu
		l = 41
		goto a
	}
	goto b
eH:
	m.G0 = C + 32
	goto eI
}
func Fn2526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, lm, ln, lo, lp, lq, V, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, z, hg, bR, hh, hi, hj, hk, hl, e8, Y, Q, v int32
	var cQ, lE, lF, lG, lH, lI, lJ, lK, w, lL, lM, bS, lN, lO, aZ, hm int32
	var e9, c, aO, bT, d, a0, lP, bU, hn, lQ, lR, ho, fa, fb, fc, fd int32
	var lS, hp, hq, lT, lU, hr, aP, bV, ag, lV, hs, aF, cR, lW, cS, cT int32
	var lX, ht, hu, lY, fe, ff, fg, fh, lZ, fi, l3, l4, hv, bW, ah, Z int32
	var l5, hw, l6, cU, x, l7, fj, l8, l9, cV, cW, ma, hx, mb, mc, hy int32
	var md, me, mf, bX, fk, R, mg, hz, mh, mi, mj, fl, mk, hA, hB, ml int32
	var hC, bY, hD, fm, cX, fn, fo, fp, cY, hE, cZ, c0, hF, a1, c1, mm int32
	var mn, mo, a2, mp, mq, al, mr, ms, mt, ax, mu, c2, mv, mw, mx, hG int32
	var hH, hI, hJ, fq, c3, my, hK, hL, hM, hN, hO, hP, hQ, mz, c4, c5 int32
	var bZ, b0, mA, mB, mC, mD, c6, mE, hR, mF, mG, mH, mI, mJ, mK, b1 int32
	var mL, mM, mN, mO, mP, b2, hS, hT, hU, hV, mQ, mR, mS, mT, mU, mV int32
	var mW, hW, mX, fr, mY, hX, hY, hZ, h0, h1, c7, mZ, h2, h3, c8, aG int32
	var c9, m0, m1, m2, fs, m3, m4, da, ft, m5, h4, m6, h5, m7, h6, m8 int32
	var h7, m9, na, nb, nc, nd, ne, b3, nf, ng, nh, ni, nj, fu, h8, h9 int32
	var fv, nk, fw, ia, nl, db, fx, dc, dd, nm, nn, no, ib, ic, de, fy int32
	var b4, df, dg, np, id, ie, fz, b5, B, nq, a3, b6, a4, fA, b7, dh int32
	var fB, fC, ig, nr, b8, di, fD, fE, fF, ih, ns, ii, ij, ik, fG, il int32
	var im, in, io, a5, b9, ca, dj, A, cb, cc, nt, ip, nu, nv, nw, aH int32
	var nx, cd, ce, ny, nz, iq, nA, nB, nC, fH, nD, ai, nE, ir, nF, nG int32
	var is, it, nH, iu, dk, fI, nI, nJ, nK, iv, iw, dl, nL, nM, ix, dm int32
	var a6, nN, nO, fJ, nP, nQ, nR, dn, aI, S, aJ, aK, aa, nS, nT, nU int32
	var cf, nV, iy, iz, nW, nX, fK, nY, do, iA, dp, fL, nZ, n0, n1, iB int32
	var dq, n2, cg, n3, iC, fM, iD, iE, a7, ay, n4, n5, n6, dr, az, n7 int32
	var iF, n8, n9, iG, oa, ob, ds, oc, od, dt, oe, of, og, fN, oh, oi int32
	var oj, ok, ol, iH, iI, iJ, fO, om, on, du, oo, op, oq, aQ, iK, iL int32
	var or, os, iM, iN, iO, iP, ot, ou, dv, dw, ch, dx, ov, ow, ox, aR int32
	var oy, oz, oA, dy, oB, dz, oC, iQ, dA, oD, fP, a8, iR, iS, iT, iU int32
	var fQ, iV, iW, iX, fR, iY, iZ, oE, ci, fS, i0, fT, a9, oF, oG, oH int32
	var aA, oI, oJ, i1, fU, oK, cj, ck, oL, oM, fV, oN, oO, oP, oQ, oR int32
	var dB, oS, oT, oU, oV, fW, fX, cl, i2, oW, oX, oY, oZ, o0, o1, o2 int32
	var i3, o3, o4, fY, fZ, o5, i4, o6, o7, i5, o8, o9, pa, pb, pc, pd int32
	var pe, dC, pf, pg, ph, i6, pi, f0, pj, i7, f1, f2, pk, pl, dD, f3 int32
	var dE, dF, dG, dH, dI, dJ, pm, dK, pn, i8, po, pp, pq, pr, ps, dL int32
	var pt, pu, pv, pw, f4, f5, cm, i9, px, py, pz, pA, pB, pC, pD, ja int32
	var pE, pF, f6, f7, pG, jb, pH, pI, jc, pJ, pK, pL, pM, pN, pO, pP int32
	var dM, pQ, pR, pS, jd, pT, f8, pU, dN, dO, dP, dQ, dR, cn, dS, dT int32
	var pV, pW, je, pX, pY, pZ, p0, p1, dU, p2, p3, p4, p5, f9, ga, co int32
	var jf, p6, p7, p8, p9, qa, qb, qc, jg, qd, qe, gb, gc, qf, jh, qg int32
	var qh, ji, qi, qj, qk, ql, qm, qn, qo, dV, qp, qq, qr, jj, qs, jk int32
	var gd, dW, jl, ge, gf, gg, gh, gi, qt, ba, gj, gk, ad, aj, gl, bb int32
	var aS, cp, bc, cq, cr, dX, bd, qu, gm, jm, jn, dY, gn, dZ, qv, qw int32
	var qx, aL, qy, qz, cs, jo, jp, qA, d0, jq, jr, gp, gq, gr, gs, qB int32
	var gt, qC, qD, qE, qF, qG, d1, qH, qI, qJ, qK, gu, gv, ct, js, qL int32
	var qM, qN, qO, qP, qQ, qR, jt, qS, qT, gw, gx, qU, ju, qV, qW, jv int32
	var qX, qY, qZ, q0, q1, q2, q3, d2, q4, q5, q6, jw, q7, gy, q8, jx int32
	var d3, cu, d4, aT, q9, jy, d5, am, jz, ra, jA, rb, jB, rc, gz, jC int32
	var rd, re, jD, rf, rg, rh, gA, d6, jE, jF, d7, d8, jG, d9, ri, rj int32
	var gB, gC, rk, jH, jI, jJ, jK, jL, jM, jN, jO, F, gD, aU, e, gE int32
	var be, G, y, bf, C, aB, aM, H, D, rl, jP, ea, eb, rm, aV, rn int32
	var ro, rp, rq, rr, bg, ec, rs, rt, ed, ru, rv, rw, gF, rx, ry, jQ int32
	var rz, rA, jR, jS, jT, jU, gG, rB, rC, ee, rD, rE, gH, ef, bh, rF int32
	var rG, gI, eg, cv, jV, gJ, gK, eh, gL, jW, ei, rH, rI, rJ, jX, gM int32
	var ej, rK, rL, rM, jY, ek, gN, gO, jZ, j0, gP, el, rN, j1, rO, j2 int32
	var cw, em, en, eo, j3, j4, j5, j6, rP, j7, rQ, rR, j8, j9, rS, ep int32
	var eq, cx, cy, aW, bi, bj, rT, cz, rU, ka, rV, rW, er, rX, kb, kc int32
	var kd, rY, ke, cA, es, rZ, kf, kg, kh, bk, ki, bl, gQ, r0, r1, r2 int32
	var r3, et, r4, eu, cB, r5, r6, r7, ev, r8, kj, kk, gR, r9, kl, ew int32
	var km, kn, ko, kp, kq, kr, ks, kt, sa, sb, ex, I, cC, O, cD, T int32
	var U, sc, sd, se, ku, sf, kv, kw, sg, kx, cE, cF, ab, ky, kz, sh int32
	var si, sj, sk, gS, kA, kB, bm, sl, sm, sn, gT, so, sp, sq, ey, sr int32
	var kC, ss, st, gU, su, ez, kD, eA, gV, sv, sw, sx, kE, eB, sy, cG int32
	var sz, kF, gW, kG, kH, cH, cI, sA, kI, P, eC, sB, sC, sD, kJ, sE int32
	var kK, sF, cJ, sG, kL, sH, sI, sJ, sK, sL, eD, sM, sN, eE, sO, sP int32
	var sQ, gX, sR, sS, sT, sU, sV, kM, kN, kO, sW, sX, eF, sY, sZ, aX int32
	var s0, gY, s1, s2, s3, s4, s5, eG, s6, s7, s8, s9, gZ, g0, cK, kP int32
	var ta, tb, tc, td, te, tf, tg, kQ, th, ti, g1, g2, tj, kR, tk, tl int32
	var kS, tm, tn, to, tp, tq, tr, ts, eH, tt, tu, tv, kT, tw, g3, tx int32
	var kU, eI, ty, kV, eJ, tz, kW, tA, tB, tC, tD, tE, eK, tF, tG, tH int32
	var tI, g4, g5, cL, kX, tJ, tK, tL, tM, tN, tO, tP, kY, tQ, tR, g6 int32
	var g7, tS, kZ, tT, tU, k0, tV, tW, tX, tY, tZ, t0, t1, eL, t2, t3 int32
	var t4, k1, t5, k2, eM, g8, t6, eN, eO, eP, eQ, eR, eS, eT, cM, eU int32
	var eV, eW, eX, eY, eZ, t7, t8, k3, bn, aN, bo, bp, cN, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, t9, k4, k5, ae, e0, an, J, k6, ao, ap int32
	var ak, aq, ar, as, at, au, av, ua, ub, cO, uc, k7, ud, ue, k8, uf int32
	var g9, K, bz, ug, uh, ui, uj, uk, ul, k9, la, e1, um, un, uo, cP int32
	var up, uq, e2, ur, us, e3, ut, uu, uv, ha, uw, ux, uy, uz, uA, lb int32
	var lc, ld, hb, uB, uC, e4, uD, uE, aC, bA, W, bB, bC, bD, bE, aD int32
	var bF, bG, bH, bI, bJ, bK, uF, uG, uH, le, bL, uI, bM, bN, hc, lf int32
	var uJ, lg, uK, ac, uL, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, uM, uN, uO, uP, uQ, uR, X, uS, uT, uU int32
	var uV, E, uW, uX, uY, lh, af, li, aE, lj, hd, lk, ll, he, aY, e5 int64
	var e6, hf, bO, L, e7, bP, aw, bQ, u int64
	_, _, _, _, _, _, _, _ = oi, ok, ry, rz, sS, sU, ux, uz
	N = 0
	lm = m.G1
	if lm == 2 {
		goto K
	}
	z = l0
	hg = l1
	bR = l2
	hh = N
	hi = N
	hj = N
	hk = N
	hl = N
	e8 = N
	Y = N
	Q = N
	v = N
	cQ = N
	E = 0
L:
	lE = m.G1
	if lE == 2 {
		goto M
	}
	w = N
N:
	lL = m.G1
	if lL == 0 {
		goto O
	}
	e9 = hg
	c = hh
	aO = hi
	bT = hj
	d = hk
	a0 = hl
P:
	lP = m.G1
	if lP == 0 {
		goto Q
	}
	fb = e9
	fc = bT
	fd = e8
R:
	lS = m.G1
	hp = 0
	if base.B2i32(lS == hp)|base.B2i32(w == hp) != 0 {
		goto S
	}
	hr = fb
T:
	aP = hr
	bV = fc
	ag = fd
k:
	lV = m.G1
	if lV == 0 {
		goto U
	}
	aF = bR
	cR = aO
V:
	lW = m.G1
	if lW == 0 {
		goto W
	}
	fg = cR
	fh = bV
X:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(w == 1) != 0 {
		goto Y
	}
	hv = a0
Z:
	bW = fg
	ah = fh
	Z = hv
l:
	l5 = m.G1
	if l5 == 0 {
		goto aa
	}
	cU = aP
	x = cQ
ab:
	l7 = m.G1
	if l7 == 0 {
		goto ac
	}
	bX = cU
	fk = aF
	R = bW
ad:
	mg = m.G1
	if bX != 0 {
		goto ae
	}
	hz = 1
af:
	if hz != 0 {
		goto ag
	}
	hB = bX
ah:
	ml = m.G1
	if ml == 0 {
		goto ai
	}
	a1 = hB
	c1 = fk
aj:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(w == 3) != 0 {
		goto ak
	}
	a2 = c1
al:
	mp = m.G1
	if mp == 0 {
		goto am
	}
	al = ag
an:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(w == 4) != 0 {
		goto ao
	}
	ax = ah
ap:
	mu = m.G1
	if mu != 0 {
		goto aq
	}
	c2 = base.B2i32(ax == 0)
ar:
	mv = m.G1
	if mv == 0 {
		goto as
	}
	c4 = c2
	c5 = a2
	bZ = Z
	b0 = Y
at:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(w == 5) != 0 {
		goto au
	}
av:
	mC = m.G1
	if mC == 0 {
		goto aw
	}
	c6 = c4
ax:
	mE = m.G1
	if c6 != 0 {
		goto ay
	}
	hR = 1
az:
	if hR != 0 {
		goto aA
	}
aB:
	nj = m.G1
	if nj == 0 {
		goto aC
	}
	db = c6
	fx = c5
	dc = bZ
	dd = b0
aD:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(w == 7) != 0 {
		goto aE
	}
aF:
	no = m.G1
	if no == 0 {
		goto aG
	}
	ib = db
	ic = fx
	de = R
	fy = ax
	b4 = dc
	df = al
	dg = dd
aH:
	np = m.G1
	if np == 0 {
		goto aI
	}
	fz = ib
	b5 = ic
	B = Q
aJ:
	nq = m.G1
	if nq == 0 {
		goto aK
	}
	a5 = fz
	b9 = b5
	ca = de
	dj = fy
	A = b4
	cb = df
	cc = dg
aL:
	nt = m.G1
	if a5 != 0 {
		goto aM
	}
	ip = 1
aN:
	if ip != 0 {
		goto aO
	}
	ce = dj
aP:
	ny = m.G1
	if ny == 0 {
		goto aQ
	}
	af = E
aR:
	nz = m.G1
	if ce != 0 {
		goto aS
	}
	iq = 1
aT:
	if iq != 0 {
		goto aU
	}
	ai = ce
aV:
	nE = m.G1
	if nE == 0 {
		goto aW
	}
	fI = a5
aX:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(w == 10) != 0 {
		goto aY
	}
	iv = ai
aZ:
	iw = fI
	dl = iv
a0:
	nL = m.G1
	if nL == 0 {
		goto a1
	}
	ix = iw
a2:
	dm = ix
	a6 = dl
	aE = af
m:
	nN = m.G1
	if nN == 0 {
		goto a3
	}
	dn = dm
	aI = b9
	S = ca
	aJ = a6
	aK = cb
	aa = cc
a4:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(w == 11) != 0 {
		goto a5
	}
	cf = dn
a6:
	nV = m.G1
	if nV == 0 {
		goto a7
	}
	dp = cf
	fL = aI
a8:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(w == 12) != 0 {
		goto a9
	}
ba:
	n1 = m.G1
	if n1 == 0 {
		goto bb
	}
	iD = dp
	iE = fL
bc:
	a7 = iD
	ay = iE
c:
	n4 = m.G1
	if n4 == 0 {
		goto bd
	}
	dr = z
	az = a7
be:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(w == 13) != 0 {
		goto bf
	}
	iG = dr
bg:
	oa = m.G1
	if oa == 0 {
		goto bh
	}
	ds = iG
bi:
	oc = m.G1
	if oc == 0 {
		goto bj
	}
	dt = ds
bk:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(w == 14) != 0 {
		goto bl
	}
	fN = ay
bm:
	oh = m.G1
	if oh == 0 {
		goto bn
	}
	iI = dt
bo:
	iJ = iI
	fO = fN
bp:
	om = m.G1
	if om == 0 {
		goto bq
	}
	du = iJ
br:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(w == 15) != 0 {
		goto bs
	}
bt:
	oq = m.G1
	if oq == 0 {
		ac = d
		goto b
	}
	aQ = du
	iK = az
	iL = fO
bu:
	or = m.G1
	if or == 0 {
		goto bv
	}
	dv = iK
	dw = iL
	ch = aJ
	dx = aK
	he = aE
bw:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(w == 16) != 0 {
		goto bx
	}
	aR = dw
by:
	oy = m.G1
	if oy == 0 {
		goto bz
	}
	fT = dv
	a9 = dx
	aY = he
bA:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(w == 17) != 0 {
		goto bB
	}
	aA = fT
bC:
	oI = m.G1
	if oI == 0 {
		goto bD
	}
	cj = ch
	ck = a9
bE:
	oL = m.G1
	if oL == 0 {
		goto bF
	}
bG:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(w == 18) != 0 {
		goto bH
	}
	f0 = aA
bI:
	pj = m.G1
	if pj == 0 {
		goto bJ
	}
	i7 = aR
bK:
	f1 = f0
	f2 = i7
bL:
	pk = m.G1
	if pk == 0 {
		goto bM
	}
	dD = aQ
	f3 = f1
	dE = f2
	dF = S
	dG = cj
	dH = A
	dI = ck
	dJ = aa
	e5 = aY
bN:
	pm = m.G1
	if pm == 0 {
		goto bO
	}
	dK = f3
bP:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(w == 19) != 0 {
		goto bQ
	}
	f8 = dK
bR:
	pU = m.G1
	if pU == 0 {
		gd = dD
		dW = f8
		jl = dE
		ge = dF
		gf = dG
		gg = dH
		gh = dI
		gi = dJ
		hf = e5
		goto bS
	}
	dN = dD
	dO = f8
	dP = dE
	dQ = dF
	dR = dG
	cn = dH
	dS = dI
	dT = dJ
	e6 = e5
v:
	pV = m.G1
	if pV == 0 {
		goto bT
	}
bU:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(w == 20) != 0 {
		goto bV
	}
	jk = dO
bW:
	gd = dN
	dW = jk
	jl = dP
	ge = dQ
	gf = dR
	gg = cn
	gh = dS
	gi = dT
	hf = e6
bS:
	qt = m.G1
	if qt == 0 {
		goto bX
	}
	ba = gd
	gj = dW
	gk = jl
	ad = c
	aj = ge
	gl = gf
	bb = w
	aS = d
	cp = gg
	bc = gh
	cq = gi
	cr = B
	dX = v
	bd = x
	bO = hf
w:
	qu = m.G1
	if qu == 0 {
		goto bY
	}
	dY = gj
	gn = gk
	dZ = gl
bZ:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(bb == 21) != 0 {
		goto b0
	}
	aL = dY
b1:
	qy = m.G1
	if qy == 0 {
		goto b2
	}
b3:
	qz = m.G1
	if qz == 0 {
		goto b4
	}
	gp = aL
	gq = gn
	gr = dZ
	gs = dX
b5:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(bb == 22) != 0 {
		goto b6
	}
	gy = gp
b7:
	q8 = m.G1
	if q8 == 0 {
		goto b8
	}
	jx = gq
b9:
	d3 = gy
	cu = jx
	d4 = gr
	aT = gs
n:
	q9 = m.G1
	if q9 == 0 {
		goto ca
	}
	jJ = d3
	jK = cu
	jL = d4
	jM = cp
	jN = cq
	jO = cr
cb:
	F = ba
	gD = jJ
	aU = jK
	e = ad
	gE = aj
	be = jL
	G = bb
	y = aS
	bf = jM
	C = bc
	aB = jN
	aM = jO
	H = aT
	D = bd
	L = bO
x:
	rl = m.G1
	if rl == 0 {
		goto cc
	}
	ea = gD
	eb = gE
cd:
	rm = m.G1
	if rm == 0 {
		goto ce
	}
	bg = ea
	ec = eb
cf:
	rs = m.G1
	if rs == 0 {
		goto cg
	}
	ed = ec
ch:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(G == 23) != 0 {
		goto ci
	}
	gF = ed
cj:
	rx = m.G1
	if rx == 0 {
		goto ck
	}
	jS = gF
	jT = be
cl:
	jU = jS
	gG = jT
cm:
	rB = m.G1
	if rB == 0 {
		goto cn
	}
	ee = jU
co:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(G == 24) != 0 {
		goto cp
	}
cq:
	gH = bg
	ef = ee
	bh = gG
cr:
	rF = m.G1
	if rF == 0 {
		goto cs
	}
	ep = gH
	eq = aU
	cx = ef
	cy = bh
	aW = bf
	bi = aB
	bj = aM
ct:
	rT = m.G1
	if rT == 0 {
		goto cu
	}
	cz = ep
cv:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(G == 25) != 0 {
		goto cw
	}
	er = eq
cx:
	rX = m.G1
	if er != 0 {
		goto cy
	}
	kb = 1
cz:
	if kb == 0 {
		ex = cz
		I = er
		cC = cx
		O = cy
		cD = aW
		T = bi
		U = bj
		goto o
	}
	kc = cz
	kd = er
cA:
	rY = m.G1
	if rY == 0 {
		goto cB
	}
	cA = kc
	es = kd
cC:
	rZ = m.G1
	if rZ == 0 {
		goto cD
	}
	kg = cA
	kh = cx
cE:
	bk = kg
	ki = es
	bl = kh
	gQ = cy
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r0 = m.G1
	if r0 == 0 {
		goto cG
	}
	et = ki
cH:
	r4 = m.G1
	if r4 == 0 {
		goto cI
	}
	eu = et
	cB = gQ
cJ:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(G == 26) != 0 {
		goto cK
	}
	ev = eu
cL:
	r8 = m.G1
	if ev != 0 {
		goto cM
	}
	kj = 1
cN:
	if kj == 0 {
		ex = bk
		I = ev
		cC = bl
		O = cB
		cD = aW
		T = bi
		U = bj
		goto o
	}
	kk = ev
	gR = cB
cO:
	r9 = m.G1
	if r9 == 0 {
		goto cP
	}
	kn = bk
	ko = kk
	kp = bl
cQ:
	kq = kn
	kr = ko
	ks = kp
	kt = gR
cR:
	sa = m.G1
	if sa == 0 {
		goto cS
	}
	ex = kq
	I = kr
	cC = ks
	O = kt
	cD = aW
	T = bi
	U = bj
o:
	sc = m.G1
	sd = m.G1
	if sd != 0 {
		goto cT
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(e)+202)))
	ku = se & 8
	if ku != 0 {
		eN = F
		eO = ku
		eP = I
		eQ = e
		eR = cC
		eS = O
		eT = G
		cM = y
		eU = cD
		eV = C
		eW = T
		eX = U
		eY = H
		eZ = D
		e7 = L
		goto p
	}
	sf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kv = sf - 1
	kw = kv << 4
	sg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(kw+sg)+4))
	cE = kv
	cF = kw
	ab = kx
	ky = base.B2i32(kx == 0)
cU:
	if ky != 0 {
		goto cV
	}
	kz = 1
cW:
	if kz != 0 {
		goto cX
	}
	bm = cF
cY:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(G == 28) != 0 {
		goto cZ
	}
c0:
	sn = m.G1
	if sn == 0 {
		goto c1
	}
	gT = cE
c2:
	so = m.G1
	if so == 0 {
		goto c3
	}
	ey = gT
c4:
	sr = m.G1
	if sr == 0 {
		goto c5
	}
	eA = ey
	gV = bm
c6:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(G == 29) != 0 {
		goto c7
	}
c8:
	sx = m.G1
	if sx == 0 {
		goto c9
	}
	kG = eA
	kH = gV
da:
	cH = kG
	cI = kH
f:
	sA = m.G1
	if sA == 0 {
		goto db
	}
	P = cH
	eC = cI
dc:
	sB = m.G1
	if sB == 0 {
		goto dd
	}
	cJ = eC
de:
	sG = m.G1
	if cJ != 0 {
		goto df
	}
	kL = 1
dg:
	if kL != 0 {
		goto dh
	}
di:
	sK = m.G1
	if sK == 0 {
		goto dj
	}
	eD = cJ
dk:
	sM = m.G1
	if sM == 0 {
		goto dl
	}
	eE = eD
dm:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(G == 31) != 0 {
		goto dn
	}
	gX = eE
do:
	sR = m.G1
	if sR == 0 {
		goto dp
	}
	kN = gX
dq:
	kO = kN
dr:
	sW = m.G1
	if sW == 0 {
		goto ds
	}
	eF = kO
dt:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(G == 32) != 0 {
		goto du
	}
dv:
	aX = eF
g:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(G == 33) != 0 {
		goto dw
	}
	g3 = P
dx:
	tx = m.G1
	if tx == 0 {
		eM = g3
		g8 = aX
		goto dy
	}
	kU = g3
	eI = aX
dz:
	ty = m.G1
	if ty == 0 {
		goto dA
	}
	eJ = kU
dB:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(G == 34) != 0 {
		goto dC
	}
	k2 = eJ
dD:
	eM = k2
	g8 = eI
dy:
	t6 = m.G1
	if t6 == 0 {
		goto dE
	}
	eN = F
	eO = eM
	eP = I
	eQ = e
	eR = g8
	eS = O
	eT = G
	cM = y
	eU = ab
	eV = C
	eW = T
	eX = U
	eY = H
	eZ = D
	e7 = L
p:
	t7 = m.G1
	if t7 == 0 {
		goto dF
	}
	k3 = eO
dG:
	bn = eN
	aN = k3
	bo = eP
	bp = eQ
	cN = eR
	bq = eS
	br = eT
	bs = cM
	bt = eU
	bu = eV
	bv = eW
	bw = eX
	bx = eY
	by = eZ
	bP = e7
h:
	t9 = m.G1
	if t9 == 0 {
		goto dH
	}
	k5 = cN
dI:
	ae = bn
	e0 = aN
	an = bo
	J = bp
	k6 = k5
	ao = bq
	ap = br
	ak = bs
	aq = bt
	ar = bu
	as = bv
	at = bw
	au = bx
	av = by
	aw = bP
dJ:
	ua = m.G1
	if ua == 0 {
		goto dK
	}
	cO = k6
dL:
	uc = m.G1
	if base.B2i32(uc == 0)|base.B2i32(ap == 35) != 0 {
		goto dM
	}
	k8 = e0
dN:
	uf = m.G1
	if uf == 0 {
		goto dO
	}
	K = k8
	bz = cO
dP:
	ug = m.G1
	if ug == 0 {
		goto dQ
	}
	e1 = bz
dR:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(ap == 36) != 0 {
		goto dS
	}
dT:
	uo = m.G1
	if uo == 0 {
		aC = ae
		bA = K
		W = an
		bB = J
		bC = e1
		bD = ao
		bE = ap
		aD = ak
		bF = aq
		bG = ar
		bH = as
		bI = at
		bJ = au
		bK = av
		bQ = aw
		goto d
	}
	cP = e1
y:
	up = m.G1
	if up == 0 {
		goto dU
	}
	e2 = J
dV:
	ur = m.G1
	if ur == 0 {
		goto dW
	}
	e3 = e2
dX:
	ut = m.G1
	if base.B2i32(ut == 0)|base.B2i32(ap == 37) != 0 {
		goto dY
	}
	ha = cP
dZ:
	uw = m.G1
	if uw == 0 {
		goto d0
	}
	lc = e3
d1:
	ld = lc
	hb = ha
d2:
	uB = m.G1
	if uB == 0 {
		goto d3
	}
	e4 = ld
d4:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(ap == 38) != 0 {
		goto d5
	}
d6:
	aC = ae
	bA = K
	W = an
	bB = e4
	bC = hb
	bD = ao
	bE = ap
	aD = ak
	bF = aq
	bG = ar
	bH = as
	bI = at
	bJ = au
	bK = av
	bQ = aw
d:
	uF = m.G1
	if uF == 0 {
		goto d7
	}
	hc = bA
	lf = W
d8:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(bE == 39) != 0 {
		goto d9
	}
ea:
	ac = aD
b:
	uL = m.G1
	if uL == 0 {
		goto eb
	}
ec:
	m.StepsLeft = b
	return
K:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 60
	lq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(V)))
	ls = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(V)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(V)+16))
	lv = *(*int32)(unsafe.Add(a, uint32(V)+20))
	lw = *(*int32)(unsafe.Add(a, uint32(V)+24))
	lx = *(*int32)(unsafe.Add(a, uint32(V)+28))
	ly = *(*int32)(unsafe.Add(a, uint32(V)+32))
	lz = *(*int32)(unsafe.Add(a, uint32(V)+36))
	uV = *(*int64)(unsafe.Add(a, uint32(V)+40))
	lA = *(*int32)(unsafe.Add(a, uint32(V)+48))
	lB = *(*int32)(unsafe.Add(a, uint32(V)+52))
	lC = *(*int32)(unsafe.Add(a, uint32(V)+56))
	lD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	z = lr
	hg = lD
	bR = ls
	hh = lt
	hi = lu
	hj = lv
	hk = lw
	hl = lx
	e8 = ly
	Y = lz
	Q = lA
	v = lB
	cQ = lC
	E = uV
	goto L
a:
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = t
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ + 4
	uR = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(X))) = f
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = s
	uS = m.G2
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uU + 60
	m.StepsLeft = b
	return
M:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	w = lK
	goto N
O:
	lM = m.G0
	bS = lM + -64
	m.G0 = bS
	lN = *(*int32)(unsafe.Add(a, uint32(z)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+20))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(bS)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bS)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bS)+48)) = aZ
	hm = *(*int32)(unsafe.Add(a, uint32(bR)))
	e9 = aZ
	c = lO
	aO = hm
	bT = base.B2i32(hm == aZ)
	d = bS
	a0 = aZ
	goto P
Q:
	if bT != 0 {
		aP = e9
		bV = bT
		ag = e8
		goto k
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+16)))
	hn = 514
	if bU&hn != hn {
		goto ed
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+18)))
	if lQ == 1 {
		lR = *(*int32)(unsafe.Add(a, uint32(aO)+8))
		aP = lR
		bV = bT
		ag = bU
		goto k
	}
ed:
	ho = 0
	fa = bU & 1
	if fa != 0 {
		aP = ho
		bV = fa
		ag = bU
		goto k
	}
	fb = ho
	fc = fa
	fd = bU
	goto R
S:
	hq = 1
	m.StepsLeft = b - 1
	lT = Fn1596(m, aO, hq)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == hq {
		f = z
		g = fb
		h = bR
		i = c
		j = aO
		k = fc
		l = d
		n = a0
		o = fd
		p = Y
		q = Q
		r = v
		s = cQ
		u = E
		t = 0
		goto a
	}
	hr = lT
	goto T
U:
	hs = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	aF = hs
	cR = base.B2i32(hs == 0)
	goto V
W:
	if cR != 0 {
		bW = cR
		ah = bV
		Z = a0
		goto l
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+16)))
	cT = 514
	lX = base.B2i32(cS&cT != cT)
	if cS&cT != cT {
		fe = lX
		goto z
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+18)))
	hu = base.B2i32(ht != 1)
	if ht != 1 {
		fe = hu
		goto z
	}
	lY = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bW = cS
	ah = hu
	Z = lY
	goto l
z:
	ff = cS & 1
	if ff != 0 {
		bW = ff
		ah = fe
		Z = a0
		goto l
	}
	fg = ff
	fh = fe
	goto X
Y:
	fi = 1
	m.StepsLeft = b - 1
	l3 = Fn1596(m, aF, fi)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == fi {
		f = z
		g = aP
		h = aF
		i = c
		j = fg
		k = fh
		l = d
		n = a0
		o = ag
		p = Y
		q = Q
		r = v
		s = cQ
		u = E
		t = fi
		goto a
	}
	hv = l3
	goto Z
aa:
	if aP != 0 {
		goto ee
	}
	hw = 17010062
ef:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	cU = base.B2i32(l6&8 == 0)
	x = hw
	goto ab
ee:
	hw = aP
	goto ef
ac:
	if cU != 0 {
		ib = cU
		ic = aF
		de = bW
		fy = ah
		b4 = Z
		df = ag
		dg = Y
		goto aH
	}
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fj
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	cV = l8 + l9<<4
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	ma = base.B2i32(cW == fj)
	if cW == fj {
		hy = ma
		goto A
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+8)))
	mb = base.B2i32(hx == 0)
	if hx == 0 {
		hy = mb
		goto A
	}
	mc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bn = z
	aN = mc
	bo = 5
	bp = c
	cN = cV
	bq = ah
	br = w
	bs = d
	bt = Z
	bu = ag
	bv = Y
	bw = Q
	bx = v
	by = x
	bP = E
	goto h
A:
	md = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	if md == 0 {
		mf = *(*int32)(unsafe.Add(a, _consts[16]))
		bX = mf
		fk = hy
		R = cV
		goto ad
	}
	me = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bn = z
	aN = me
	bo = 5
	bp = c
	cN = cV
	bq = ah
	br = w
	bs = d
	bt = Z
	bu = ag
	bv = Y
	bw = Q
	bx = v
	by = x
	bP = E
	goto h
ae:
	hz = mg
	goto af
ag:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(w == 2) != 0 {
		goto eg
	}
	fl = bX
eh:
	mk = m.G1
	if fl != 0 {
		goto ei
	}
	hA = 1
ej:
	if hA == 0 {
		ac = d
		goto b
	}
	hB = fl
	goto ah
eg:
	m.StepsLeft = b - 1
	mi = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		f = z
		g = bX
		h = fk
		i = c
		j = R
		k = ah
		l = d
		n = Z
		o = ag
		p = Y
		q = Q
		r = v
		s = x
		u = E
		t = 2
		goto a
	}
	fl = mi
	goto eh
ei:
	hA = mk
	goto ej
ai:
	hC = *(*int32)(unsafe.Add(a, _consts[17]))
	if hC == 0 {
		ac = d
		goto b
	}
	bY = hC
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if cX == 0 {
		cZ = fm
		c0 = cX
		goto q
	}
	if fm != cX {
		cZ = fm
		c0 = cX
		goto q
	}
	fn = 16907831
	fo = hD + 1
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if cY == 0 {
		cZ = fp
		c0 = cY
		goto q
	}
	hE = 1
	if fp == cY {
		fn = fn + hE
		fo = fo + hE
		goto el
	}
	cZ = fp
	c0 = cY
q:
	if c0-cZ == 0 {
		goto em
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if hF != 0 {
		bY = hF
		goto ek
	}
	ac = d
	goto b
em:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bY
	a1 = bY
	c1 = d + 52
	goto aj
ak:
	m.StepsLeft = b - 1
	mn = Fn1774(m, a1, 17944300, c, c1, 0, 256)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		f = z
		g = a1
		h = c1
		i = c
		j = R
		k = ah
		l = d
		n = Z
		o = ag
		p = Y
		q = Q
		r = v
		s = x
		u = E
		t = 3
		goto a
	}
	a2 = mn
	goto al
am:
	if a2 != 0 {
		eN = z
		eO = a1
		eP = a2
		eQ = c
		eR = R
		eS = ah
		eT = w
		cM = d
		eU = Z
		eV = ag
		eW = Y
		eX = Q
		eY = v
		eZ = x
		e7 = E
		goto p
	}
	mq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	al = mq
	goto an
ao:
	m.StepsLeft = b - 1
	ms = Fn1827(m, c, al)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		f = z
		g = a1
		h = a2
		i = c
		j = R
		k = ah
		l = d
		n = Z
		o = al
		p = Y
		q = Q
		r = v
		s = x
		u = E
		t = 4
		goto a
	}
	ax = ms
	goto ap
aq:
	c2 = a1
	goto ar
as:
	if c2 != 0 {
		db = c2
		fx = a2
		dc = Z
		dd = Y
		goto aD
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+28))
	hG = *(*int32)(unsafe.Add(a, uint32(mx)+48))
	hH = 0
	hI = base.B2i32(hG == hH)
	if hI == hH {
		goto en
	}
	hO = hI
	hP = Z
	hQ = Y
eo:
	mz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c4 = mz
	c5 = hO
	bZ = hP
	b0 = hQ
	goto at
en:
	hJ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fq = hG
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	my = *(*int32)(unsafe.Add(a, uint32(c3)+28))
	hK = base.B2i32(hJ != my)
	if hK == 0 {
		goto eq
	}
	hM = hK
er:
	hN = *(*int32)(unsafe.Add(a, uint32(fq)))
	if hN != 0 {
		fq = hN
		goto ep
	}
	hO = c3
	hP = hJ
	hQ = hM
	goto eo
eq:
	hL = *(*int32)(unsafe.Add(a, uint32(c3)+24))
	*(*int32)(unsafe.Add(a, uint32(c3)+28)) = hL
	hM = hL
	goto er
au:
	m.StepsLeft = b - 1
	Fn1703(m, c4)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		f = z
		g = c4
		h = c5
		i = c
		j = R
		k = ax
		l = d
		n = bZ
		o = al
		p = b0
		q = Q
		r = v
		s = x
		u = E
		t = 5
		goto a
	}
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = al
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	c6 = mD
	goto ax
ay:
	hR = mE
	goto az
aA:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(w == 6) != 0 {
		goto es
	}
et:
	goto aB
es:
	mG = m.G1
	if mG == 2 {
		goto eu
	}
	b2 = c
	hS = N
	hT = N
	hU = N
	hV = N
ev:
	mQ = m.G1
	if mQ == 2 {
		goto ew
	}
	hW = N
ex:
	mX = m.G1
	if mX == 0 {
		goto ey
	}
	hX = hT
	hY = hV
ez:
	hZ = hS
	h0 = hX
	h1 = hU
	c7 = hY
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = m.G1
	if mZ == 0 {
		goto eB
	}
	c8 = hZ
	aG = h0
	c9 = h1
eC:
	m0 = m.G1
	if m0 == 0 {
		goto eD
	}
	fs = c9
eE:
	m3 = m.G1
	if m3|fs == 0 {
		goto eF
	}
	ft = fs
eG:
	m5 = m.G1
	h4 = 0
	if base.B2i32(m5 == h4)|base.B2i32(hW == h4) != 0 {
		goto eH
	}
eI:
	h5 = ft
eJ:
	m7 = m.G1
	if m7 == 0 {
		goto eK
	}
eL:
	h6 = h5
eM:
	m8 = m.G1
	if m8 == 0 {
		goto eN
	}
r:
	ni = m.G1
	if ni == 1 {
		f = z
		g = c6
		h = c5
		i = c
		j = R
		k = ax
		l = d
		n = bZ
		o = al
		p = b0
		q = Q
		r = v
		s = x
		u = E
		t = 6
		goto a
	}
	goto et
eu:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 20
	mK = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = *(*int32)(unsafe.Add(a, uint32(b1)))
	mM = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	b2 = mL
	hS = mP
	hT = mM
	hU = mN
	hV = mO
	goto ev
eO:
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(na))) = 0
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd + 4
	ne = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = c8
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 20
	goto r
ew:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	hW = mW
	goto ex
ey:
	fr = *(*int32)(unsafe.Add(a, uint32(b2)+420))
	mY = base.B2i32(fr == 0)
	if fr == 0 {
		goto r
	}
	hX = mY
	hY = fr
	goto ez
eB:
	h2 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+20))
	c8 = h2
	aG = h3
	c9 = base.B2i32(h3 == 0)
	goto eC
eD:
	if c9 != 0 {
		h6 = c9
		goto eM
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = m1 | 16384
	m2 = *(*int32)(unsafe.Add(a, uint32(b2)+552))
	fs = m2
	goto eE
eF:
	m4 = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	da = m4 - 1
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = da
	if da != 0 {
		h5 = da
		goto eJ
	}
	ft = da
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn1579(m, b2, aG)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		goto eO
	}
	goto eI
eK:
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = 0
	goto eL
eN:
	h7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if h7 != 0 {
		hZ = c8
		h0 = aG
		h1 = h6
		c7 = h7
		goto eA
	}
	goto r
aC:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = 0
	h9 = base.B2i32(fu == h8)
	if h9 == h8 {
		goto eP
	}
	ia = fu
eQ:
	nl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(nl)
	ba = z
	gj = ia
	gk = h9
	ad = c
	aj = R
	gl = ax
	bb = w
	aS = d
	cp = bZ
	bc = c + 91
	cq = b0
	cr = Q
	dX = v
	bd = x
	bO = E
	goto w
eP:
	fv = fu
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nk = 2
	*(*uint8)(unsafe.Add(a, uint32(fv)+152)) = uint8(nk)
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if fw != 0 {
		fv = fw
		goto eR
	}
	ia = fw
	goto eQ
aE:
	m.StepsLeft = b - 1
	Fn1703(m, al)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		f = z
		g = db
		h = fx
		i = c
		j = R
		k = ax
		l = d
		n = dc
		o = al
		p = dd
		q = Q
		r = v
		s = x
		u = E
		t = 7
		goto a
	}
	goto aF
aG:
	eN = z
	eO = db
	eP = 7
	eQ = c
	eR = R
	eS = ax
	eT = w
	cM = d
	eU = dc
	eV = al
	eW = dd
	eX = Q
	eY = v
	eZ = x
	e7 = E
	goto p
aI:
	id = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+156))
	fz = ie
	b5 = base.B2i32(ie+2 <= id)
	B = id
	goto aJ
aK:
	if b5 != 0 {
		dD = z
		f3 = fz
		dE = b5
		dF = de
		dG = fy
		dH = b4
		dI = df
		dJ = dg
		e5 = E
		goto bN
	}
	if b4 != 0 {
		goto eS
	}
	a3 = 17010062
eT:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < B {
		goto eU
	}
	il = b5
	im = de
	in = df
	io = dg
eV:
	a5 = base.B2i32(b6 != c+484)
	b9 = il
	ca = im
	dj = b6
	A = a3
	cb = in
	cc = io
	goto aL
eS:
	a3 = b4
	goto eT
eU:
	a4 = 0
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b6+a4<<4)))
	b7 = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b7+fA))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b7+a3))))
	if dh == fB {
		goto eY
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[19]))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[19]))))
	nr = base.B2i32(fC != ig)
	if fC != ig {
		goto eZ
	}
e0:
	b7 = b7 + 1
	goto eX
e1:
	il = ii
	im = ij
	in = ik
	io = fG
	goto eV
eZ:
	if a4 != 0 {
		ii = nr
		ij = fC
		ik = fA
		goto B
	}
	b8 = 0
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[20]))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b8+a3))))
	fE = base.B2i32(di != fD)
	if fE == 0 {
		goto e3
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[19]))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[19]))))
	ns = base.B2i32(fF != ih)
	if fF != ih {
		ii = ns
		ij = fF
		ik = fE
		goto B
	}
e4:
	b8 = b8 + 1
	goto e2
eY:
	if dh != 0 {
		goto e0
	}
	dN = z
	dO = b7
	dP = dh
	dQ = fB
	dR = b6
	cn = a3
	dS = fA
	dT = a4
	e6 = E
	goto v
B:
	fG = a4 + 1
	if B != fG {
		a4 = fG
		goto eW
	}
	goto e1
e3:
	if di != 0 {
		goto e4
	}
	dN = z
	dO = b8
	dP = di
	dQ = fD
	dR = b6
	cn = a3
	dS = fE
	dT = a4
	e6 = E
	goto v
aM:
	ip = nt
	goto aN
aO:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(w == 8) != 0 {
		goto e5
	}
	aH = dj
e6:
	nx = m.G1
	if nx == 0 {
		goto e7
	}
	ce = aH
	goto aP
e5:
	m.StepsLeft = b - 1
	nv = Fn1603(m, c, 48)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		f = z
		g = a5
		h = b9
		i = c
		j = ca
		k = dj
		l = d
		n = A
		o = cb
		p = cc
		q = B
		r = v
		s = x
		u = E
		t = 8
		goto a
	}
	aH = nv
	goto e6
e7:
	if aH == 0 {
		ac = d
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	uW = *(*int64)(unsafe.Add(a, uint32(cd)+24))
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = uY
	lh = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = lh
	dm = cd
	a6 = aH
	aE = lh
	goto m
aQ:
	af = base.I64_extend_i32_s(B)<<4 + 16
	goto aR
aS:
	iq = nz
	goto aT
aU:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(w == 9) != 0 {
		goto e8
	}
	fH = ce
e9:
	nD = m.G1
	if nD == 0 {
		iw = a5
		dl = fH
		goto a0
	}
	ai = fH
	goto aV
e8:
	m.StepsLeft = b - 1
	nB = Fn1603(m, c, af)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		f = z
		g = a5
		h = b9
		i = c
		j = ca
		k = ce
		l = d
		n = A
		o = cb
		p = cc
		q = B
		r = v
		s = x
		u = af
		t = 9
		goto a
	}
	fH = nB
	goto e9
aW:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+380))
	nF = base.B2i32(uint32(ir) <= uint32(ai))
	if uint32(ir) <= uint32(ai) {
		dk = nF
		goto s
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(nG) <= uint32(ai) {
		goto fa
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+376))
	nH = base.B2i32(uint32(ai) < uint32(it))
	if uint32(ai) < uint32(it) {
		dk = nH
		goto s
	}
	li = int64(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	iu = base.B2i32(uint64(af) <= uint64(li))
	if uint64(af) <= uint64(li) {
		dm = iu
		a6 = ai
		aE = af
		goto m
	}
	dk = iu
s:
	fI = dk
	goto aX
fa:
	is = base.B2i32(129 <= uint64(af))
	if 129 <= uint64(af) {
		dk = is
		goto s
	}
	dm = is
	a6 = ai
	aE = af
	goto m
aY:
	m.StepsLeft = b - 1
	nJ = Fn1604(m, c, ai, af)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		f = z
		g = fI
		h = b9
		i = c
		j = ca
		k = ai
		l = d
		n = A
		o = cb
		p = cc
		q = B
		r = v
		s = x
		u = af
		t = 10
		goto a
	}
	iv = nJ
	goto aZ
a1:
	nM = base.B2i32(dl == 0)
	if dl == 0 {
		ac = d
		goto b
	}
	ix = nM
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	nO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fJ = a6 + nO<<4
	lj = 0
	*(*int64)(unsafe.Add(a, uint32(fJ)+8)) = lj
	*(*int64)(unsafe.Add(a, uint32(fJ))) = lj
	nP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(c)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+16))
	dn = nR
	aI = d + 52
	S = fJ
	aJ = d + 44
	aK = d + 60
	aa = d + 56
	goto a4
a5:
	m.StepsLeft = b - 1
	nT = Fn1826(m, dn, x, aI, aJ, aK, aa)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		f = z
		g = dn
		h = aI
		i = c
		j = S
		k = aJ
		l = d
		n = A
		o = aK
		p = aa
		q = B
		r = v
		s = x
		u = aE
		t = 11
		goto a
	}
	cf = nT
	goto a6
a7:
	switch cf {
	case 0:
		aQ = z
		iK = cf
		iL = aI
		goto bu
	default:
		a7 = cf
		ay = aI
		goto c
	case 7:
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if iy != 0 {
		a7 = iy
		ay = aI
		goto c
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if iz != 0 {
		a7 = iz
		ay = aI
		goto c
	}
	nW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(nW)
	nX = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < nX {
		goto fb
	}
fc:
	fK = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(fK)
	nY = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = nY + 1
	do = *(*int32)(unsafe.Add(a, uint32(c)+288))
	iA = base.B2i32(do == fK)
	if do == fK {
		a7 = do
		ay = iA
		goto c
	}
	dp = do
	fL = iA
	goto a8
fb:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto fc
a9:
	m.StepsLeft = b - 1
	Fn1644(m, dp, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		f = z
		g = dp
		h = fL
		i = c
		j = S
		k = aJ
		l = d
		n = A
		o = aK
		p = aa
		q = B
		r = v
		s = x
		u = aE
		t = 12
		goto a
	}
	goto ba
bb:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(iB)+12)) = 7
	dq = *(*int32)(unsafe.Add(a, uint32(iB)+164))
	n2 = base.B2i32(dq == 0)
	if dq == 0 {
		a7 = dq
		ay = n2
		goto c
	}
	cg = dq
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = 7
	n3 = *(*int32)(unsafe.Add(a, uint32(cg)+40))
	iC = n3 + 1
	*(*int32)(unsafe.Add(a, uint32(cg)+40)) = iC
	fM = *(*int32)(unsafe.Add(a, uint32(cg)+164))
	if fM != 0 {
		cg = fM
		goto fd
	}
	iD = fM
	iE = iC
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 1
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	n6 = *(*int32)(unsafe.Add(a, uint32(z)))
	dr = n6
	az = n5
	goto be
bf:
	iF = 1
	m.StepsLeft = b - 1
	n8 = Fn1648(m, dr, az, -1, iF, -1)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == iF {
		f = dr
		g = az
		h = ay
		i = c
		j = S
		k = aJ
		l = d
		n = A
		o = aK
		p = aa
		q = B
		r = v
		s = x
		u = aE
		t = 13
		goto a
	}
	iG = n8
	goto bg
bh:
	if az == 0 {
		ac = d
		goto b
	}
	ob = *(*int32)(unsafe.Add(a, _consts[21]))
	ds = base.B2i32(ob == 0)
	goto bi
bj:
	if ds != 0 {
		iJ = ds
		fO = ay
		goto bp
	}
	od = *(*int32)(unsafe.Add(a, _consts[22]))
	dt = od
	goto bk
bl:
	m.StepsLeft = b - 1
	of = m.T0[dt].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		f = dt
		g = az
		h = ay
		i = c
		j = S
		k = aJ
		l = d
		n = A
		o = aK
		p = aa
		q = B
		r = v
		s = x
		u = aE
		t = 14
		goto a
	}
	fN = of
	goto bm
bn:
	oi = 18703064
	oj = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = oj - fN
	ok = 18703100
	ol = *(*int32)(unsafe.Add(a, _consts[24]))
	iH = ol - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = iH
	iI = iH
	goto bo
bq:
	on = *(*int32)(unsafe.Add(a, _consts[25]))
	du = on
	goto br
bs:
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32))(m, az)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		f = du
		g = az
		h = fO
		i = c
		j = S
		k = aJ
		l = d
		n = A
		o = aK
		p = aa
		q = B
		r = v
		s = x
		u = aE
		t = 15
		goto a
	}
	goto bt
bv:
	hd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if hd&137438953472 == 0 {
		goto fe
	}
	iM = *(*int32)(unsafe.Add(a, uint32(d)+52))
	lk = hd & 68719476736
	if lk == 0 {
		goto ff
	}
	iN = iM
fg:
	ll = lk
	iO = iN
fh:
	iP = iO | 256
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iP
	ot = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ou = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dv = iP
	dw = ou
	ch = ot
	dx = S + 4
	he = ll
	goto bw
fe:
	os = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ll = hd
	iO = os&-8 | 1
	goto fh
ff:
	iN = iM & -5
	goto fg
bx:
	m.StepsLeft = b - 1
	ow = Fn1774(m, dw, ch, c, dx, 0, dv)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		f = aQ
		g = dv
		h = dw
		i = c
		j = S
		k = ch
		l = d
		n = A
		o = dx
		p = aa
		q = B
		r = v
		s = x
		u = he
		t = 16
		goto a
	}
	aR = ow
	goto by
bz:
	oz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oz + 1
	if A&3 == 0 {
		a8 = A
		goto i
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if oA == 0 {
		goto fi
	}
	dy = A + 1
	if dy&3 == 0 {
		a8 = dy
		goto i
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if oB == 0 {
		ci = dy
		goto j
	}
	dz = A + 2
	if dz&3 == 0 {
		a8 = dz
		goto i
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if oC == 0 {
		ci = dz
		goto j
	}
	iQ = 3
	dA = A + iQ
	if dA&iQ == 0 {
		a8 = dA
		goto i
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if oD == 0 {
		ci = dA
		goto j
	}
	fP = A + 4
	if fP&3 != 0 {
		ci = fP
		goto j
	}
	a8 = fP
i:
	iR = a8 - 5
	iS = a8 - 4
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = 4
	iU = iR + iT
	fQ = iS + iT
	iV = *(*int32)(unsafe.Add(a, uint32(fQ)))
	iW = -2139062144
	if (16843008-iV|iV)&iW == iW {
		iR = iU
		iS = fQ
		goto fj
	}
	iX = iU
	fR = fQ
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = 1
	iZ = iX + iY
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if oE != 0 {
		iX = iZ
		fR = fR + iY
		goto fk
	}
	ci = iZ
j:
	fS = ci - A
fl:
	i0 = fS + 1
	fT = fS
	a9 = i0
	aY = base.I64_extend_i32_u(i0)
	goto bA
fi:
	fS = 0
	goto fl
bB:
	m.StepsLeft = b - 1
	oG = Fn1603(m, c, aY)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		f = aQ
		g = fT
		h = aR
		i = c
		j = S
		k = ch
		l = d
		n = A
		o = a9
		p = aa
		q = B
		r = v
		s = x
		u = aY
		t = 17
		goto a
	}
	aA = oG
	goto bC
bD:
	oJ = base.B2i32(aA == 0)
	if aA == 0 {
		fU = oJ
		goto C
	}
	i1 = base.B2i32(a9 == 0)
	if a9 == 0 {
		fU = i1
		goto C
	}
	base.MemoryCopy(m, aA, A, a9)
	fU = i1
C:
	oK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(oK)
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
	cj = fU
	ck = c + 91
	goto bE
bF:
	switch aR {
	case 0:
		ba = aQ
		gj = aA
		gk = aR
		ad = c
		aj = S
		gl = cj
		bb = w
		aS = d
		cp = A
		bc = ck
		cq = aa
		cr = B
		dX = v
		bd = x
		bO = aY
		goto w
	default:
		f1 = aA
		f2 = aR
		goto bL
	case 19:
	}
	goto bG
bH:
	fV = 0
	oN = m.G1
	if oN == 2 {
		goto fm
	}
	fW = c
	fX = 16900608
	cl = fV
	i2 = fV
fn:
	oW = m.G1
	if oW == 2 {
		goto fo
	}
	i3 = fV
fp:
	o3 = m.G1
	if o3 == 0 {
		goto fq
	}
	fZ = i2
fr:
	o5 = m.G1
	i4 = 0
	if base.B2i32(o5 == i4)|base.B2i32(i3 == i4) != 0 {
		goto fs
	}
	i5 = cl
ft:
	o8 = m.G1
	if o8 == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	pi = m.G1
	if pi == 1 {
		f = aQ
		g = aA
		h = aR
		i = c
		j = S
		k = cj
		l = d
		n = A
		o = ck
		p = aa
		q = B
		r = v
		s = x
		u = aY
		t = 18
		goto a
	}
	f0 = i6
	goto bI
fm:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 16
	oR = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(dB)))
	oT = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	fW = oS
	fX = oT
	cl = oU
	i2 = oV
	goto fn
fv:
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = 0
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 4
	pe = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = fW
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = fZ
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 16
	i6 = 0
	goto D
fo:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 4
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	i3 = o2
	goto fp
fq:
	o4 = m.G0
	fY = o4 - 16
	m.G0 = fY
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = cl
	fZ = fY
	goto fr
fs:
	m.StepsLeft = b - 1
	o6 = Fn1659(m, fW, fX, cl)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		goto fv
	}
	i5 = o6
	goto ft
fu:
	m.G0 = fZ + 16
	i6 = i5
	goto D
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f0
	i7 = 1
	goto bK
bM:
	pl = 3
	*(*uint8)(unsafe.Add(a, uint32(S)+8)) = uint8(pl)
	F = aQ
	gD = f1
	aU = f2
	e = c
	gE = S
	be = cj
	G = w
	y = d
	bf = A
	C = ck
	aB = aa
	aM = B
	H = v
	D = x
	L = aY
	goto x
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f3
	dK = d + 32
	goto bP
bQ:
	i8 = 0
	po = m.G1
	if po == 2 {
		goto fw
	}
	f4 = c
	f5 = 16903251
	cm = dK
	i9 = i8
fx:
	px = m.G1
	if px == 2 {
		goto fy
	}
	ja = i8
fz:
	pE = m.G1
	if pE == 0 {
		goto fA
	}
	f7 = i9
fB:
	pG = m.G1
	jb = 0
	if base.B2i32(pG == jb)|base.B2i32(ja == jb) != 0 {
		goto fC
	}
	jc = cm
fD:
	pJ = m.G1
	if pJ == 0 {
		goto fE
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pT = m.G1
	if pT == 1 {
		f = dD
		g = dK
		h = dE
		i = c
		j = dF
		k = dG
		l = d
		n = dH
		o = dI
		p = dJ
		q = B
		r = v
		s = x
		u = e5
		t = 19
		goto a
	}
	f8 = jd
	goto bR
fw:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 16
	ps = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = *(*int32)(unsafe.Add(a, uint32(dL)))
	pu = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	pw = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	f4 = pt
	f5 = pu
	cm = pv
	i9 = pw
	goto fx
fF:
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = 0
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 4
	pP = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = f4
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = f7
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 16
	jd = 0
	goto E
fy:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 4
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	ja = pD
	goto fz
fA:
	pF = m.G0
	f6 = pF - 16
	m.G0 = f6
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = cm
	f7 = f6
	goto fB
fC:
	m.StepsLeft = b - 1
	pH = Fn1659(m, f4, f5, cm)
	a = m.M
	b = m.StepsLeft
	pI = m.G1
	if pI == 1 {
		goto fF
	}
	jc = pH
	goto fD
fE:
	m.G0 = f7 + 16
	jd = jc
	goto E
bT:
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	goto bU
bV:
	je = 0
	pX = m.G1
	if pX == 2 {
		goto fG
	}
	f9 = c
	ga = 16870832
	co = d
	jf = je
fH:
	p6 = m.G1
	if p6 == 2 {
		goto fI
	}
	jg = je
fJ:
	qd = m.G1
	if qd == 0 {
		goto fK
	}
	gc = jf
fL:
	qf = m.G1
	jh = 0
	if base.B2i32(qf == jh)|base.B2i32(jg == jh) != 0 {
		goto fM
	}
	ji = co
fN:
	qi = m.G1
	if qi == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qs = m.G1
	if qs == 1 {
		f = dN
		g = dO
		h = dP
		i = c
		j = dQ
		k = dR
		l = d
		n = cn
		o = dS
		p = dT
		q = B
		r = v
		s = x
		u = e6
		t = 20
		goto a
	}
	jk = jj
	goto bW
fG:
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 - 16
	p1 = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(p1)))
	p2 = *(*int32)(unsafe.Add(a, uint32(dU)))
	p3 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	p5 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	f9 = p2
	ga = p3
	co = p4
	jf = p5
	goto fH
fP:
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = 0
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 4
	qo = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = f9
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(dV)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(dV)+12)) = gc
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr + 16
	jj = 0
	goto F
fI:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 4
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	jg = qc
	goto fJ
fK:
	qe = m.G0
	gb = qe - 16
	m.G0 = gb
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = co
	gc = gb
	goto fL
fM:
	m.StepsLeft = b - 1
	qg = Fn1659(m, f9, ga, co)
	a = m.M
	b = m.StepsLeft
	qh = m.G1
	if qh == 1 {
		goto fP
	}
	ji = qg
	goto fN
fO:
	m.G0 = gc + 16
	jj = ji
	goto F
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dW
	bn = gd
	aN = dW
	bo = 0
	bp = c
	cN = ge
	bq = gf
	br = w
	bs = d
	bt = gg
	bu = gh
	bv = gi
	bw = B
	bx = v
	by = x
	bP = hf
	goto h
bY:
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(jm)+4)) = jn
	dY = gm
	gn = jm
	dZ = jn
	goto bZ
b0:
	m.StepsLeft = b - 1
	qw = Fn1827(m, ad, dY)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		f = ba
		g = dY
		h = gn
		i = ad
		j = aj
		k = dZ
		l = aS
		n = cp
		o = bc
		p = cq
		q = cr
		r = dX
		s = bd
		u = bO
		t = 21
		goto a
	}
	aL = qw
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aL
	goto b3
b4:
	if aL == 0 {
		goto fQ
	}
	cs = 0
	jo = 1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+76)))
	qA = base.B2i32(jp == cs)
	if jp == cs {
		d3 = aL
		cu = cs
		d4 = qA
		aT = jo
		goto n
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+80)))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+77)))
	jr = base.B2i32(d0 == jq)
	if d0 == jq {
		d3 = jr
		cu = cs
		d4 = d0
		aT = jo
		goto n
	}
	gp = jr
	gq = cs
	gr = d0
	gs = 0
	goto b5
fQ:
	d3 = aL
	cu = 7
	d4 = dZ
	aT = 0
	goto n
b6:
	gt = 0
	qC = m.G1
	if qC == 2 {
		goto fR
	}
	gu = ad
	gv = 16872114
	ct = gt
	js = gt
fS:
	qL = m.G1
	if qL == 2 {
		goto fT
	}
	jt = gt
fU:
	qS = m.G1
	if qS == 0 {
		goto fV
	}
	gx = js
fW:
	qU = m.G1
	ju = 0
	if base.B2i32(qU == ju)|base.B2i32(jt == ju) != 0 {
		goto fX
	}
	jv = ct
fY:
	qX = m.G1
	if qX == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	q7 = m.G1
	if q7 == 1 {
		f = ba
		g = gp
		h = gq
		i = ad
		j = aj
		k = gr
		l = aS
		n = cp
		o = bc
		p = cq
		q = cr
		r = gs
		s = bd
		u = bO
		t = 22
		goto a
	}
	gy = jw
	goto b7
fR:
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF - 16
	qG = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(qG)))
	qH = *(*int32)(unsafe.Add(a, uint32(d1)))
	qI = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	qK = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	gu = qH
	gv = qI
	ct = qJ
	js = qK
	goto fS
f0:
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = 0
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 4
	q3 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = gu
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = gx
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 + 16
	jw = 0
	goto G
fT:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 4
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	jt = qR
	goto fU
fV:
	qT = m.G0
	gw = qT - 16
	m.G0 = gw
	*(*int32)(unsafe.Add(a, uint32(gw)+12)) = ct
	gx = gw
	goto fW
fX:
	m.StepsLeft = b - 1
	qV = Fn1659(m, gu, gv, ct)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		goto f0
	}
	jv = qV
	goto fY
fZ:
	m.G0 = gx + 16
	jw = jv
	goto G
b8:
	*(*int32)(unsafe.Add(a, uint32(aS)+48)) = gy
	jx = 1
	goto b9
ca:
	jy = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d5)))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(am)+12)))
	if jz != 0 {
		goto H
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	jA = *(*int32)(unsafe.Add(a, uint32(am)+232))
	if jA != 0 {
		goto f1
	}
f2:
	*(*uint8)(unsafe.Add(a, uint32(am)+4)) = uint8(ra)
H:
	jB = 0
	rc = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(rc)+4))
	if gz != 0 {
		goto f3
	}
	jD = jB
f4:
	rf = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = rf
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(d5)+24)))
	rh = rg&65523 | jD
	*(*uint16)(unsafe.Add(a, uint32(d5)+24)) = uint16(rh)
	gA = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if jz != 0 {
		goto f5
	}
	if gA&8 != 0 {
		goto f6
	}
	d6 = 2
f7:
	if gA&16 != 0 {
		goto f8
	}
	jE = d6 << 2
f9:
	jF = d6
	d7 = 0
	d8 = 1
	jG = jE | d6
ga:
	*(*uint8)(unsafe.Add(a, uint32(am)+11)) = uint8(jG)
	*(*uint8)(unsafe.Add(a, uint32(am)+10)) = uint8(jF)
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+9)) = uint8(d9)
	*(*uint8)(unsafe.Add(a, uint32(am)+8)) = uint8(d8)
	*(*uint8)(unsafe.Add(a, uint32(am)+7)) = uint8(d7)
	ri = 3
	*(*uint8)(unsafe.Add(a, uint32(aj)+8)) = uint8(ri)
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(am)+21)))
	gB = rj & 254
	gC = gB | base.B2i32(gA&32 == d9)
	*(*uint8)(unsafe.Add(a, uint32(am)+21)) = uint8(gC)
	rk = base.B2i32(aT == d9)
	if aT == d9 {
		F = ba
		gD = rk
		aU = cu
		e = ad
		gE = aj
		be = gC
		G = bb
		y = aS
		bf = gB
		C = bc
		aB = d7
		aM = d8
		H = aT
		D = bd
		L = bO
		goto x
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if jH != 0 {
		goto gb
	}
	jI = 7
gc:
	jJ = jH
	jK = jI
	jL = gC
	jM = gB
	jN = d7
	jO = d8
	goto cb
f1:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+43)))
	if rb == 2 {
		goto H
	}
	goto f2
f3:
	jC = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(jC)+4)) = rd
	re = int32(*(*uint16)(unsafe.Add(a, uint32(jC)+24)))
	jD = re & 12
	goto f4
f5:
	jF = 0
	d7 = 1
	d8 = jB
	jG = 0
	goto ga
f6:
	d6 = 3
	goto f7
f8:
	jE = 12
	goto f9
gb:
	jI = 0
	goto gc
cc:
	jP = *(*int32)(unsafe.Add(a, uint32(y)+60))
	ea = jP
	eb = base.B2i32(jP == 0)
	goto cd
ce:
	if eb != 0 {
		gH = ea
		ef = eb
		bh = be
		goto cr
	}
	aV = ea - 4
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(aV+3))))
	if rn != 0 {
		goto t
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(aV+2))))
	if ro != 0 {
		goto t
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	if rp != 0 {
		goto t
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if rq == 0 {
		goto ge
	}
t:
	aV = aV - 1
	goto gd
ge:
	rr = *(*int32)(unsafe.Add(a, _consts[21]))
	bg = aV
	ec = base.B2i32(rr == 0)
	goto cf
cg:
	if ec != 0 {
		jU = ec
		gG = be
		goto cm
	}
	rt = *(*int32)(unsafe.Add(a, _consts[22]))
	ed = rt
	goto ch
ci:
	m.StepsLeft = b - 1
	rv = m.T0[ed].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		f = F
		g = bg
		h = aU
		i = e
		j = ed
		k = be
		l = y
		n = bf
		o = C
		p = aB
		q = aM
		r = H
		s = D
		u = L
		t = 23
		goto a
	}
	gF = rv
	goto cj
ck:
	ry = 18703064
	jQ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = jQ - gF
	rz = 18703100
	rA = *(*int32)(unsafe.Add(a, _consts[24]))
	jR = rA - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = jR
	jS = jR
	jT = jQ
	goto cl
cn:
	rC = *(*int32)(unsafe.Add(a, _consts[25]))
	ee = rC
	goto co
cp:
	m.StepsLeft = b - 1
	m.T0[ee].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		f = F
		g = bg
		h = aU
		i = e
		j = ee
		k = gG
		l = y
		n = bf
		o = C
		p = aB
		q = aM
		r = H
		s = D
		u = L
		t = 24
		goto a
	}
	goto cq
cs:
	if aU != 0 {
		ex = gH
		I = aU
		cC = ef
		O = bh
		cD = bf
		T = aB
		U = aM
		goto o
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if rG == 0 {
		goto gf
	}
	j3 = ef
	j4 = bh
	j5 = aB
	j6 = aM
gg:
	rP = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+200)) = uint8(rP)
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j7 & -17
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+202)))
	if rQ&8 != 0 {
		ac = y
		goto b
	}
	rR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(rR)+12))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(j8)+77)))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(j9)
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(j8)+78)))
	ep = rS & 1
	eq = j9
	cx = j3
	cy = j4
	aW = j7
	bi = j5
	bj = j6
	goto ct
gf:
	gI = 1
	eg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eg <= 0 {
		cw = gI
		em = bh
		en = aB
		eo = aM
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jV = 0
	if eg != 1 {
		goto gh
	}
	gO = gI
	jZ = bh
	j0 = jV
	gP = aB
gi:
	el = *(*int32)(unsafe.Add(a, uint32(cv+j0<<4)+4))
	if el == 0 {
		cw = gO
		em = jZ
		en = gP
		eo = cv
		goto u
	}
	rN = *(*int32)(unsafe.Add(a, uint32(el)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(rN)+4)) = j1
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(el)+9)))
	if rO != 0 {
		goto gj
	}
	j2 = gO
gk:
	cw = j2
	em = j1
	en = gP
	eo = cv
u:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cw)
	j3 = cw
	j4 = em
	j5 = en
	j6 = eo
	goto gg
gh:
	gJ = eg & 1
	gK = eg & 2147483646
	eh = cv + 20
	gL = gI
	jW = jV
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh-16)))
	if ei != 0 {
		goto gm
	}
	gM = gL
gn:
	ej = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ej != 0 {
		goto gp
	}
	ek = gM
gq:
	gN = jW + 2
	if gN != gK {
		eh = eh + 32
		gL = ek
		jW = gN
		goto gl
	}
	if gJ == 0 {
		cw = ek
		em = gK
		en = gJ
		eo = cv
		goto u
	}
	gO = ek
	jZ = gK
	j0 = gN
	gP = gJ
	goto gi
gm:
	rH = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(rH)+4)) = rI
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+9)))
	if rJ != 0 {
		goto gr
	}
	jX = gL
gs:
	gM = jX
	goto gn
gr:
	jX = 0
	goto gs
gp:
	rK = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(rK)+4)) = rL
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+9)))
	if rM != 0 {
		goto gt
	}
	jY = gM
gu:
	ek = jY
	goto gq
gt:
	jY = 0
	goto gu
gj:
	j2 = 0
	goto gk
cu:
	if ep != 0 {
		kc = ep
		kd = eq
		goto cA
	}
	cz = y + 48
	goto cv
cw:
	ka = 0
	m.StepsLeft = b - 1
	rV = Fn1770(m, e, ka, cz, ka)
	a = m.M
	b = m.StepsLeft
	rW = m.G1
	if rW == 1 {
		f = F
		g = cz
		h = eq
		i = e
		j = cx
		k = cy
		l = y
		n = aW
		o = C
		p = bi
		q = bj
		r = H
		s = D
		u = L
		t = 25
		goto a
	}
	er = rV
	goto cx
cy:
	kb = rX
	goto cz
cB:
	ke = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cA = ke
	es = base.B2i32(ke < 2)
	goto cC
cD:
	if es != 0 {
		kq = cA
		kr = es
		ks = cx
		kt = cy
		goto cR
	}
	kf = 4
	kg = cA<<(uint(kf)%32) - kf
	kh = cA + 1
	goto cE
cG:
	r1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r2 = *(*int32)(unsafe.Add(a, uint32(r1+bk)))
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(r2)+78)))
	et = r3 & 1
	goto cH
cI:
	if et != 0 {
		kk = et
		gR = gQ
		goto cO
	}
	eu = bl - 2
	cB = y + 48
	goto cJ
cK:
	m.StepsLeft = b - 1
	r6 = Fn1770(m, e, eu, cB, 0)
	a = m.M
	b = m.StepsLeft
	r7 = m.G1
	if r7 == 1 {
		f = F
		g = bk
		h = eu
		i = e
		j = bl
		k = cB
		l = y
		n = aW
		o = C
		p = bi
		q = bj
		r = H
		s = D
		u = L
		t = 26
		goto a
	}
	ev = r6
	goto cL
cM:
	kj = r8
	goto cN
cP:
	kl = bk - 16
	ew = bl - 1
	km = base.B2i32(2 < uint32(ew))
	if 2 < uint32(ew) {
		bk = kl
		ki = km
		bl = ew
		gQ = gR
		goto cF
	}
	kn = kl
	ko = km
	kp = ew
	goto cQ
cS:
	if aW&1 != 0 {
		ac = y
		goto b
	}
	sb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = sb & -2
	ac = y
	goto b
cT:
	cE = ex
	cF = cC
	ab = cD
	ky = O
	goto cU
cV:
	kz = sc
	goto cW
cX:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(G == 27) != 0 {
		goto gv
	}
gw:
	sj = m.G1
	if sj == 0 {
		goto gx
	}
	kB = cF
gy:
	bm = kB
	goto cY
gv:
	m.StepsLeft = b - 1
	Fn1703(m, ab)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		f = F
		g = cE
		h = I
		i = e
		j = cF
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 27
		goto a
	}
	goto gw
gx:
	sk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gS = sk + cF
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(gS)+12)) = kA
	*(*int32)(unsafe.Add(a, uint32(gS)+4)) = kA
	kB = gS
	goto gy
cZ:
	m.StepsLeft = b - 1
	Fn1670(m, e)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		f = F
		g = cE
		h = I
		i = e
		j = bm
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 28
		goto a
	}
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cE
	gT = base.B2i32(I == 3082)
	goto c2
c3:
	if gT == 0 {
		goto gz
	}
gA:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	ey = sq
	goto c4
gz:
	sp = base.B2i32(I != 7)
	if I != 7 {
		kU = sp
		eI = bm
		goto dz
	}
	goto gA
c5:
	if ey != 0 {
		cH = ey
		cI = bm
		goto f
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if kC != 0 {
		cH = kC
		cI = bm
		goto f
	}
	ss = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(ss)
	st = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < st {
		goto gB
	}
gC:
	gU = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(gU)
	su = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = su + 1
	ez = *(*int32)(unsafe.Add(a, uint32(e)+288))
	kD = base.B2i32(ez == gU)
	if ez == gU {
		cH = ez
		cI = kD
		goto f
	}
	eA = ez
	gV = kD
	goto c6
gB:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto gC
c7:
	m.StepsLeft = b - 1
	Fn1644(m, eA, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		f = F
		g = eA
		h = I
		i = e
		j = gV
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 29
		goto a
	}
	goto c8
c9:
	kE = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(kE)+12)) = 7
	eB = *(*int32)(unsafe.Add(a, uint32(kE)+164))
	sy = base.B2i32(eB == 0)
	if eB == 0 {
		cH = eB
		cI = sy
		goto f
	}
	cG = eB
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = 7
	sz = *(*int32)(unsafe.Add(a, uint32(cG)+40))
	kF = sz + 1
	*(*int32)(unsafe.Add(a, uint32(cG)+40)) = kF
	gW = *(*int32)(unsafe.Add(a, uint32(cG)+164))
	if gW != 0 {
		cG = gW
		goto gD
	}
	kG = gW
	kH = kF
	goto da
db:
	kI = *(*int32)(unsafe.Add(a, uint32(y)+48))
	P = kI
	eC = base.B2i32(kI == 0)
	goto dc
dd:
	if eC != 0 {
		aX = eC
		goto g
	}
	sC = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(sC) <= uint32(P) {
		goto gE
	}
	sD = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(sD) <= uint32(P) {
		goto gF
	}
	sE = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(P) < uint32(sE)) {
		kK = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(P))) = kK
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = P
		aX = kK
		goto g
	}
gE:
	sF = *(*int32)(unsafe.Add(a, uint32(e)+552))
	cJ = base.B2i32(sF == 0)
	goto de
gF:
	kJ = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(P))) = kJ
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = P
	aX = kJ
	goto g
df:
	kL = sG
	goto dg
dh:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(G == 30) != 0 {
		goto gG
	}
gH:
	sJ = m.G1
	if sJ == 0 {
		aX = cJ
		goto g
	}
	goto di
gG:
	m.StepsLeft = b - 1
	Fn1582(m, e, P)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == 1 {
		f = F
		g = P
		h = I
		i = e
		j = cJ
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 30
		goto a
	}
	goto gH
dj:
	sL = *(*int32)(unsafe.Add(a, _consts[21]))
	eD = base.B2i32(sL == 0)
	goto dk
dl:
	if eD != 0 {
		kO = eD
		goto dr
	}
	sN = *(*int32)(unsafe.Add(a, _consts[22]))
	eE = sN
	goto dm
dn:
	m.StepsLeft = b - 1
	sP = m.T0[eE].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		f = F
		g = P
		h = I
		i = e
		j = eE
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 31
		goto a
	}
	gX = sP
	goto do
dp:
	sS = 18703064
	sT = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = sT - gX
	sU = 18703100
	sV = *(*int32)(unsafe.Add(a, _consts[24]))
	kM = sV - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = kM
	kN = kM
	goto dq
ds:
	sX = *(*int32)(unsafe.Add(a, _consts[25]))
	eF = sX
	goto dt
du:
	m.StepsLeft = b - 1
	m.T0[eF].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
		f = F
		g = P
		h = I
		i = e
		j = eF
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 32
		goto a
	}
	goto dv
dw:
	gY = 0
	s1 = m.G1
	if s1 == 2 {
		goto gI
	}
	gZ = e
	g0 = 16779079
	cK = gY
	kP = gY
gJ:
	ta = m.G1
	if ta == 2 {
		goto gK
	}
	kQ = gY
gL:
	th = m.G1
	if th == 0 {
		goto gM
	}
	g2 = kP
gN:
	tj = m.G1
	kR = 0
	if base.B2i32(tj == kR)|base.B2i32(kQ == kR) != 0 {
		goto gO
	}
	kS = cK
gP:
	tm = m.G1
	if tm == 0 {
		goto gQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tw = m.G1
	if tw == 1 {
		f = F
		g = P
		h = I
		i = e
		j = aX
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 33
		goto a
	}
	g3 = kT
	goto dx
gI:
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 - 16
	s5 = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(s5)))
	s6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	s7 = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	s9 = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	gZ = s6
	g0 = s7
	cK = s8
	kP = s9
	goto gJ
gR:
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(to))) = 0
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr + 4
	ts = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = g2
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + 16
	kT = 0
	goto I
gK:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 4
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	kQ = tg
	goto gL
gM:
	ti = m.G0
	g1 = ti - 16
	m.G0 = g1
	*(*int32)(unsafe.Add(a, uint32(g1)+12)) = cK
	g2 = g1
	goto gN
gO:
	m.StepsLeft = b - 1
	tk = Fn1659(m, gZ, g0, cK)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == 1 {
		goto gR
	}
	kS = tk
	goto gP
gQ:
	m.G0 = g2 + 16
	kT = kS
	goto I
dA:
	kV = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if kV != 0 {
		ae = F
		e0 = kV
		an = I
		J = e
		k6 = eI
		ao = O
		ap = G
		ak = y
		aq = ab
		ar = C
		as = T
		at = U
		au = H
		av = D
		aw = L
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = D
	eJ = y + 16
	goto dB
dC:
	kW = 0
	tA = m.G1
	if tA == 2 {
		goto gS
	}
	g4 = e
	g5 = 16816783
	cL = eJ
	kX = kW
gT:
	tJ = m.G1
	if tJ == 2 {
		goto gU
	}
	kY = kW
gV:
	tQ = m.G1
	if tQ == 0 {
		goto gW
	}
	g7 = kX
gX:
	tS = m.G1
	kZ = 0
	if base.B2i32(tS == kZ)|base.B2i32(kY == kZ) != 0 {
		goto gY
	}
	k0 = cL
gZ:
	tV = m.G1
	if tV == 0 {
		goto g0
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	t5 = m.G1
	if t5 == 1 {
		f = F
		g = eJ
		h = I
		i = e
		j = eI
		k = O
		l = y
		n = ab
		o = C
		p = T
		q = U
		r = H
		s = D
		u = L
		t = 34
		goto a
	}
	k2 = k1
	goto dD
gS:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 16
	tE = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(tE)))
	tF = *(*int32)(unsafe.Add(a, uint32(eK)))
	tG = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	tI = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	g4 = tF
	g5 = tG
	cL = tH
	kX = tI
	goto gT
g1:
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = 0
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 4
	t1 = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = g4
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = g7
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + 16
	k1 = 0
	goto J
gU:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	kY = tP
	goto gV
gW:
	tR = m.G0
	g6 = tR - 16
	m.G0 = g6
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = cL
	g7 = g6
	goto gX
gY:
	m.StepsLeft = b - 1
	tT = Fn1659(m, g4, g5, cL)
	a = m.M
	b = m.StepsLeft
	tU = m.G1
	if tU == 1 {
		goto g1
	}
	k0 = tT
	goto gZ
g0:
	m.G0 = g7 + 16
	k1 = k0
	goto J
dE:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = eM
	bn = F
	aN = eM
	bo = I
	bp = e
	cN = g8
	bq = O
	br = G
	bs = y
	bt = ab
	bu = C
	bv = T
	bw = U
	bx = H
	by = D
	bP = L
	goto h
dF:
	t8 = *(*int32)(unsafe.Add(a, uint32(cM)+48))
	k3 = t8
	goto dG
dH:
	k4 = base.B2i32(aN == 0)
	if aN == 0 {
		aC = bn
		bA = aN
		W = bo
		bB = bp
		bC = k4
		bD = bq
		bE = br
		aD = bs
		bF = bt
		bG = bu
		bH = bv
		bI = bw
		bJ = bx
		bK = by
		bQ = bP
		goto d
	}
	k5 = k4
	goto dI
dK:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = 1
	ub = *(*int32)(unsafe.Add(a, uint32(ae)))
	cO = ub
	goto dL
dM:
	k7 = 1
	m.StepsLeft = b - 1
	ud = Fn1648(m, cO, e0, -1, k7, -1)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == k7 {
		f = ae
		g = e0
		h = an
		i = J
		j = cO
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		u = aw
		t = 35
		goto a
	}
	k8 = ud
	goto dN
dO:
	g9 = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if g9 == 0 {
		aC = ae
		bA = g9
		W = an
		bB = J
		bC = cO
		bD = ao
		bE = ap
		aD = ak
		bF = aq
		bG = ar
		bH = as
		bI = at
		bJ = au
		bK = av
		bQ = aw
		goto d
	}
	K = g9
	bz = base.B2i32(J == 0)
	goto dP
dQ:
	if bz != 0 {
		cP = bz
		goto y
	}
	uh = *(*int32)(unsafe.Add(a, uint32(J)+380))
	if uint32(uh) <= uint32(K) {
		goto g2
	}
	ui = *(*int32)(unsafe.Add(a, uint32(J)+372))
	if uint32(ui) <= uint32(K) {
		goto g3
	}
	uk = *(*int32)(unsafe.Add(a, uint32(J)+376))
	if !(uint32(K) < uint32(uk)) {
		ul = *(*int32)(unsafe.Add(a, uint32(J)+360))
		*(*int32)(unsafe.Add(a, uint32(K))) = ul
		*(*int32)(unsafe.Add(a, uint32(J)+360)) = K
		aC = ae
		bA = K
		W = an
		bB = J
		bC = bz
		bD = ao
		bE = ap
		aD = ak
		bF = aq
		bG = ar
		bH = as
		bI = at
		bJ = au
		bK = av
		bQ = aw
		goto d
	}
g2:
	k9 = *(*int32)(unsafe.Add(a, uint32(J)+552))
	la = base.B2i32(k9 == 0)
	if k9 == 0 {
		cP = la
		goto y
	}
	e1 = la
	goto dR
g3:
	uj = *(*int32)(unsafe.Add(a, uint32(J)+368))
	*(*int32)(unsafe.Add(a, uint32(K))) = uj
	*(*int32)(unsafe.Add(a, uint32(J)+368)) = K
	aC = ae
	bA = K
	W = an
	bB = J
	bC = bz
	bD = ao
	bE = ap
	aD = ak
	bF = aq
	bG = ar
	bH = as
	bI = at
	bJ = au
	bK = av
	bQ = aw
	goto d
dS:
	m.StepsLeft = b - 1
	Fn1582(m, J, K)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == 1 {
		f = ae
		g = K
		h = an
		i = J
		j = e1
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		u = aw
		t = 36
		goto a
	}
	goto dT
dU:
	uq = *(*int32)(unsafe.Add(a, _consts[21]))
	e2 = base.B2i32(uq == 0)
	goto dV
dW:
	if e2 != 0 {
		ld = e2
		hb = cP
		goto d2
	}
	us = *(*int32)(unsafe.Add(a, _consts[22]))
	e3 = us
	goto dX
dY:
	m.StepsLeft = b - 1
	uu = m.T0[e3].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	uv = m.G1
	if uv == 1 {
		f = ae
		g = K
		h = an
		i = e3
		j = cP
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		u = aw
		t = 37
		goto a
	}
	ha = uu
	goto dZ
d0:
	ux = 18703064
	uy = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = uy - ha
	uz = 18703100
	uA = *(*int32)(unsafe.Add(a, _consts[24]))
	lb = uA - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = lb
	lc = lb
	goto d1
d3:
	uC = *(*int32)(unsafe.Add(a, _consts[25]))
	e4 = uC
	goto d4
d5:
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		f = ae
		g = K
		h = an
		i = e4
		j = hb
		k = ao
		l = ak
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		u = aw
		t = 38
		goto a
	}
	goto d6
d7:
	if W == 0 {
		ac = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = W
	uG = *(*int32)(unsafe.Add(a, uint32(aC)))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(uG)+16)))
	if uH&1 == 0 {
		ac = aD
		goto b
	}
	switch W - 100 {
	case 0:
		goto g4
	case 1:
		goto g5
	default:
	}
	if W == 516 {
		bM = 16924375
		bN = W
		goto e
	}
	le = 16823752
	bL = W & 255
	if 28 < uint32(bL) {
		bM = le
		bN = bL
		goto e
	}
	if int32(1)<<(uint(bL)%32)&21037060 != 0 {
		bM = le
		bN = bL
		goto e
	}
	uI = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[26])))
	bM = uI
	bN = bL
e:
	hc = bM
	lf = bN
	goto d8
g5:
	bM = 16879979
	bN = W
	goto e
g4:
	bM = 16879957
	bN = W
	goto e
d9:
	lg = 1
	m.StepsLeft = b - 1
	Fn1719(m, aC, hc, -1, lg, 0)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == lg {
		f = aC
		g = hc
		h = lf
		i = bB
		j = bC
		k = bD
		l = aD
		n = bF
		o = bG
		p = bH
		q = bI
		r = bJ
		s = bK
		u = bQ
		t = 39
		goto a
	}
	goto ea
eb:
	m.G0 = ac - -64
	goto ec
}
func Fn4196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, rv, rw, rx, ry, rz, T, rA, rB, rC, rD, rE, rF, rG, rH, rI int32
	var rJ, rK, rL, rM, rN, rO, rP, gA, ai, aE, aQ, as, gB, gC, km, gD int32
	var kn, dh, di, A, gE, cg, y, rQ, rR, rS, rT, rU, rV, rW, w, rX int32
	var rY, dj, ko, kp, kq, rZ, r0, gF, dk, aR, c, r1, kr, gG, r2, r3 int32
	var r4, r5, r6, gH, r7, r8, r9, dl, ks, kt, sa, sb, sc, sd, se, sf int32
	var sg, ku, sh, kv, dm, bh, si, kw, gI, gJ, gK, sj, kx, sk, sl, dn int32
	var sm, sn, ky, kz, kA, so, kB, sp, kC, sq, sr, ss, st, su, sv, gL int32
	var sw, sx, sy, kD, sz, L, sA, gM, sB, sC, kE, kF, do, aj, dp, z int32
	var sD, kG, sE, sF, kH, sG, kI, bG, sH, kJ, kK, sI, sJ, ch, sK, kL int32
	var dq, B, v, sL, kM, kN, sM, kO, kP, dr, ds, sN, kQ, sO, sP, sQ int32
	var kR, dt, sR, kS, kT, sS, sT, du, sU, gN, kU, kV, ci, gO, x, sV int32
	var aF, sW, kW, kX, gP, sX, kY, sY, gQ, sZ, s0, s1, s2, s3, gR, s4 int32
	var s5, s6, dv, gS, kZ, s7, s8, s9, ta, tb, tc, td, k0, te, tf, gT int32
	var tg, k1, th, ti, k2, tj, tk, tl, tm, tn, to, tp, gU, tq, tr, ts int32
	var k3, tt, k4, G, tu, gV, tv, tw, k5, k6, dw, ak, bH, Y, tx, k7 int32
	var k8, k9, dx, cj, ty, tz, tA, gW, tB, tC, tD, tE, tF, gX, tG, tH int32
	var tI, aG, gY, gZ, tJ, tK, tL, tM, tN, tO, tP, ck, tQ, la, tR, tS int32
	var bi, tT, dy, tU, tV, bj, tW, tX, lb, tY, tZ, lc, t0, t1, ld, t2 int32
	var dz, t3, t4, t5, t6, le, t7, t8, g0, t9, ua, ub, dA, dB, dC, dD int32
	var uc, ud, ue, uf, ug, uh, g1, ui, uj, uk, lf, ul, lg, um, lh, li int32
	var lj, lk, un, uo, up, ll, lm, bI, a6, bk, ln, uq, lo, ur, dE, us int32
	var lp, ut, uu, uv, lq, g2, uw, dF, lr, ls, lt, bl, lu, ux, lv, Z int32
	var cl, uy, lw, dG, uz, g3, cm, uA, uB, uC, lx, uD, ly, lz, uE, lA int32
	var lB, dH, bJ, g4, uF, uG, lC, g5, uH, lD, dI, cn, uI, uJ, uK, uL int32
	var uM, uN, uO, uP, lE, uQ, uR, co, cp, uS, uT, uU, uV, uW, uX, uY int32
	var g6, uZ, lF, u0, lG, lH, u1, u2, g7, u3, dJ, u4, u5, g8, u6, u7 int32
	var lI, u8, lJ, u9, lK, lL, lM, va, vb, vc, vd, ve, vf, lN, vg, vh int32
	var vi, g9, vj, ha, vk, vl, vm, lO, hb, bm, lP, lQ, cq, cr, bK, vn int32
	var vo, hc, vp, vq, lR, vr, bn, bL, bM, vs, lS, dK, vt, vu, vv, dL int32
	var vw, lT, vx, hd, vy, vz, vA, vB, vC, he, vD, vE, vF, dM, hf, lU int32
	var vG, vH, vI, vJ, vK, vL, vM, lV, vN, vO, hg, vP, lW, vQ, vR, lX int32
	var vS, vT, vU, vV, vW, vX, vY, hh, vZ, v0, v1, lY, v2, hi, v3, lZ int32
	var l5, l6, l7, cs, dN, v4, l8, v5, hj, l9, dO, aa, aq, E, aH, aS int32
	var F, D, C, v6, ma, v7, dP, v8, ct, v9, mb, wa, wb, wc, hk, wd int32
	var mc, we, md, me, mf, wf, wg, dQ, cu, aI, wh, dR, wi, wj, wk, wl int32
	var wm, dS, wn, wo, wp, wq, dT, hl, mg, mh, wr, ws, wt, wu, wv, ww int32
	var wx, mi, wy, wz, wA, hm, hn, wB, mj, wC, wD, mk, wE, wF, wG, wH int32
	var wI, wJ, wK, dU, wL, wM, wN, ml, wO, al, wP, wQ, wR, mm, wS, ho int32
	var wT, mn, wU, mo, bN, bO, wV, dV, wW, wX, wY, wZ, w0, dW, w1, w2 int32
	var w3, w4, dX, hp, mp, mq, w5, w6, w7, w8, w9, xa, xb, mr, xc, xd int32
	var xe, hq, hr, xf, ms, xg, xh, mt, xi, xj, xk, xl, xm, xn, xo, dY int32
	var xp, xq, xr, mu, xs, bo, xt, xu, xv, xw, xx, hs, xy, xz, ht, dZ int32
	var d0, am, aT, xA, xB, a7, xC, xD, xE, bP, xF, xG, mv, cv, xH, mw int32
	var xI, xJ, xK, cw, xL, xM, d1, mx, xN, xO, xP, my, d2, xQ, mz, mA int32
	var xR, xS, hu, mB, cx, d3, xT, xU, xV, xW, xX, xY, mC, xZ, x0, cy int32
	var cz, x1, x2, x3, x4, x5, x6, x7, hv, x8, mD, x9, mE, mF, ya, yb int32
	var hw, yc, d4, yd, ye, hx, yf, yg, mG, yh, mH, yi, mI, mJ, mK, yj int32
	var yk, yl, ym, yn, yo, mL, yp, yq, yr, hy, ys, hz, yt, mM, yu, hA int32
	var yv, yw, yx, yy, yz, hB, yA, yB, yC, d5, hC, mN, yD, yE, yF, yG int32
	var yH, yI, yJ, mO, yK, yL, hD, yM, mP, yN, yO, mQ, yP, yQ, yR, yS int32
	var yT, yU, yV, hE, yW, yX, yY, mR, yZ, mS, bQ, y0, mT, y1, y2, hF int32
	var mU, mV, d6, hG, aU, bR, d7, y3, y4, y5, d8, y6, mW, mX, y7, y8 int32
	var d9, hH, y9, ea, za, zb, zc, zd, ze, eb, zf, zg, zh, zi, ec, hI int32
	var mY, mZ, zj, zk, zl, zm, zn, zo, zp, m0, zq, zr, zs, hJ, hK, zt int32
	var m1, zu, zv, m2, zw, zx, zy, zz, zA, zB, zC, ed, zD, zE, zF, m3 int32
	var zG, m4, hL, hM, H, zH, zI, U, zJ, zK, zL, aV, zM, zN, ee, zO int32
	var zP, m5, zQ, cA, zR, m6, zS, ef, zT, zU, zV, zW, zX, eg, zY, zZ int32
	var z0, z1, aW, m7, m8, hN, z2, z3, z4, z5, z6, z7, z8, hO, z9, Aa int32
	var m9, na, eh, hP, Ab, nb, hQ, Ac, nc, Ad, Ae, hR, Af, nd, Ag, Ah int32
	var Ai, Aj, ne, ei, hS, hT, Ak, Al, nf, Am, hU, An, Ao, ng, nh, ni int32
	var nj, Ap, Aq, Ar, As, At, Au, ej, Av, Aw, Ax, nk, Ay, nl, ek, Az int32
	var nm, nn, cB, AA, bS, AB, AC, AD, AE, AF, bT, AG, AH, AI, AJ, AK int32
	var AL, bp, no, np, nq, el, hV, AM, AN, AO, AP, AQ, AR, AS, cC, AT int32
	var AU, hW, AV, nr, em, en, hX, AW, ns, AX, AY, aX, AZ, nt, hY, A0 int32
	var A1, nu, A2, cD, A3, A4, A5, nv, nw, eo, nx, ny, A6, A7, A8, nz int32
	var hZ, A9, Ba, Bb, Bc, Bd, ep, eq, er, es, Be, Bf, Bg, Bh, Bi, Bj int32
	var bU, Bk, Bl, Bm, nA, Bn, cE, Bo, Bp, Bq, Br, Bs, Bt, Bu, nB, Bv int32
	var Bw, cF, cG, Bx, By, Bz, BA, BB, BC, BD, h0, BE, nC, BF, nD, nE int32
	var BG, BH, h1, BI, et, BJ, BK, h2, BL, BM, nF, BN, nG, BO, nH, nI int32
	var nJ, BP, BQ, BR, BS, BT, BU, nK, BV, BW, BX, h3, BY, nL, X, h4 int32
	var BZ, eu, B0, B1, B2, B3, B4, h5, B5, B6, B7, at, nM, nN, B8, B9 int32
	var Ca, Cb, Cc, Cd, Ce, nO, Cf, nP, ev, h6, nQ, Cg, nR, nS, h7, ew int32
	var Ch, nT, h8, Ci, nU, Cj, Ck, h9, Cl, Cm, Cn, Co, nV, nW, bV, ia int32
	var Cp, nX, Cq, ib, nY, Cr, Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz, ic, CA int32
	var CB, CC, cH, CD, aY, CE, CF, cI, nZ, CG, id, CH, CI, CJ, CK, CL int32
	var ex, CM, CN, CO, CP, cJ, ey, ie, ez, CQ, CR, CS, CT, CU, CV, CW int32
	var eA, CX, n0, CY, CZ, eB, C0, C1, n1, C2, ig, C3, C4, C5, n2, C6 int32
	var ih, ii, ij, C7, C8, C9, Da, Db, Dc, eC, Dd, De, Df, n3, Dg, eD int32
	var Dh, n4, ik, Di, Dj, Dk, bq, Dl, Dm, n5, cK, Dn, n6, Do, Dp, Dq int32
	var cL, Dr, Ds, eE, n7, Dt, Du, Dv, n8, eF, Dw, n9, oa, Dx, Dy, il int32
	var ob, oc, eG, br, Dz, od, im, DA, DB, DC, DD, DE, DF, in, DG, DH int32
	var DI, eH, io, ip, DJ, DK, DL, DM, DN, DO, DP, DQ, oe, of, DR, DS int32
	var og, DT, DU, DV, DW, DX, DY, DZ, iq, D0, D1, D2, oh, D3, ir, D4 int32
	var bW, is, it, bs, D5, oi, D6, D7, oj, iu, ok, eI, D8, aZ, eJ, iv int32
	var bX, D9, Ea, Eb, ol, Ec, om, Ed, Ee, iw, on, Ef, cM, ix, Eg, Eh int32
	var Ei, Ej, Ek, El, oo, Em, En, cN, cO, Eo, Ep, Eq, Er, Es, Et, Eu int32
	var iy, Ev, op, Ew, oq, or, Ex, Ey, iz, Ez, eK, EA, EB, iA, EC, ED int32
	var os, EE, ot, EF, ou, ov, ow, EG, EH, EI, EJ, EK, EL, ox, EM, EN int32
	var EO, iB, EP, iC, EQ, oy, ER, iD, ES, ET, EU, EV, EW, iE, EX, EY int32
	var EZ, eL, iF, oz, E0, E1, E2, E3, E4, E5, E6, oA, E7, E8, iG, E9 int32
	var oB, Fa, Fb, oC, Fc, Fd, Fe, Ff, Fg, Fh, Fi, iH, Fj, Fk, Fl, oD int32
	var Fm, oE, cP, Fn, oF, Fo, Fp, oG, oH, Fq, oI, oJ, oK, oL, oM, bY int32
	var ab, bZ, iI, a0, bt, Fr, eM, Fs, oN, cQ, oO, oP, oQ, oR, iJ, eN int32
	var a8, Ft, Fu, iK, Fv, eO, oS, oT, eP, iL, Fw, eQ, Fx, oU, Fy, Fz int32
	var FA, oV, iM, FB, oW, oX, eR, eS, b0, FC, oY, oZ, FD, eT, eU, eV int32
	var eW, eX, cR, eY, eZ, e0, FE, FF, FG, iN, FH, FI, FJ, e1, iO, iP int32
	var iQ, iR, iS, iT, e2, iU, e3, FK, o0, iV, FL, FM, FN, FO, FP, FQ int32
	var e4, FR, FS, FT, FU, e5, iW, iX, e6, FV, FW, FX, FY, FZ, F0, F1 int32
	var e7, F2, F3, o1, F4, o2, F5, F6, e8, F7, F8, o3, F9, iY, Ga, Gb int32
	var Gc, iZ, i0, Gd, Ge, Gf, Gg, Gh, Gi, e9, Gj, Gk, Gl, Gm, Gn, i1 int32
	var i2, i3, i4, cS, cT, b1, i5, O, a1, Go, o4, Gp, i6, Gq, Gr, Gs int32
	var Gt, Gu, i7, Gv, Gw, Gx, fa, i8, o5, Gy, Gz, GA, GB, GC, GD, GE int32
	var o6, GF, GG, i9, GH, o7, GI, GJ, o8, GK, GL, GM, GN, GO, GP, GQ int32
	var ja, GR, GS, GT, o9, GU, pa, P, GV, jb, GW, GX, pb, pc, fb, jc int32
	var GY, pd, jd, fc, je, pe, au, fd, cU, fe, ff, fg, ac, GZ, pf, fh int32
	var G3, cV, jf, G4, G5, G6, pg, G7, G8, jg, G9, ph, pi, a9, fi, av int32
	var Ha, Hb, fj, pj, jh, fk, fl, fm, Hc, pk, Hd, pl, ji, pm, pn, He int32
	var fn, Hf, jj, po, pp, pq, jk, jl, pr, jm, ps, pt, jn, jo, jp, jq int32
	var jr, js, jt, fo, bu, fp, ju, bv, bw, Hg, Hh, Hi, Hj, bx, Hk, Hl int32
	var Hm, b2, Hn, Ho, pu, cW, Hp, pv, Hq, Hr, Hs, cX, Ht, Hu, fq, pw int32
	var Hv, Hw, Hx, px, fr, Hy, py, pz, Hz, HA, jv, pA, jw, fs, HB, jx int32
	var HC, HD, HE, HF, HG, HH, pB, HI, HJ, cY, cZ, HK, HL, HM, HN, HO int32
	var HP, HQ, jy, HR, pC, HS, pD, pE, HT, HU, jz, HV, ft, HW, HX, jA int32
	var HY, HZ, pF, H0, pG, H1, pH, pI, pJ, H2, H3, H4, H5, H6, H7, pK int32
	var H8, H9, Ia, jB, Ib, pL, ar, aJ, c0, by, J, b3, aw, ax, aK, aL int32
	var aM, aN, aO, Ic, jC, Id, fu, pM, Ie, pN, bz, jD, If, Ig, Ih, pO int32
	var fv, c1, Ii, pP, fw, Ij, fx, jE, Ik, Il, Im, pQ, In, pR, Io, pS int32
	var pT, Ip, jF, pU, pV, pW, pX, pY, jG, pZ, Iq, Ir, b4, p0, jH, p1 int32
	var b5, b6, Is, p2, c2, a2, It, Iu, Iv, fy, Iw, p3, fz, Ix, fA, jI int32
	var Iy, Iz, IA, p4, IB, p5, IC, p6, p7, ID, jJ, p8, p9, qa, jK, jL int32
	var fB, fC, IE, IF, fD, IG, qb, qc, qd, fE, Q, ay, fF, R, qe, K int32
	var N, a3, I, a4, az, aA, ba, aB, aC, ad, IH, II, c3, ae, IJ, b7 int32
	var IK, qf, IL, c4, c5, IM, fG, qg, qh, qi, qj, qk, fH, fI, b8, IN int32
	var b9, fJ, ql, IO, qm, qn, qo, fK, qp, ca, IP, IQ, c6, c7, IR, fL int32
	var qq, IS, IT, fM, IU, IV, IW, IX, IY, bA, IZ, I0, I1, I2, I3, I4 int32
	var I5, jM, bB, jN, qr, qs, qt, jO, I6, I7, I8, I9, Ja, Jb, Jc, qu int32
	var Jd, jP, jQ, Je, qv, bb, qw, fN, qx, Jf, Jg, jR, Jh, fO, qy, qz int32
	var Ji, jS, fP, Jj, qA, jT, Jk, qB, Jl, Jm, qC, Jn, qD, jU, qE, fQ int32
	var Jo, Jp, jV, Jq, Jr, Js, Jt, Ju, Jv, Jw, bC, Jx, Jy, Jz, qF, JA int32
	var qG, bD, qH, fR, fS, JB, qI, c8, c9, da, db, JC, JD, qJ, qK, jW int32
	var fT, jX, JE, qL, qM, bc, fU, bd, jY, JF, fV, JG, qN, dc, dd, JH int32
	var JI, JJ, qO, qP, de, cb, fW, JK, qQ, fX, JL, fY, jZ, JM, JN, JO int32
	var qR, JP, JQ, JR, j0, qS, qT, fZ, qU, j1, JS, qV, qW, qX, qY, JT int32
	var qZ, q0, q1, q2, q3, q4, q5, j2, q6, j3, j4, j5, j6, j7, j8, JU int32
	var q7, q8, f0, f1, f2, cc, f3, f4, f5, f6, f7, JV, f8, JW, q9, JX int32
	var JY, JZ, ra, j9, J0, f9, ga, gb, gc, gd, ge, gf, gg, cd, gh, J1 int32
	var rb, rc, V, af, S, be, aD, ag, ah, aP, an, ao, J2, rd, re, J3 int32
	var rf, rg, ka, ce, bE, J4, J5, J6, rh, ri, df, dg, bF, J7, rj, kb int32
	var gi, J8, J9, Ka, rk, Kb, rl, Kc, rm, rn, Kd, kc, ro, rp, rq, rr int32
	var rs, kd, gj, Ke, ke, rt, gk, kf, kg, Kf, Kg, kh, ki, gl, gm, a5 int32
	var gn, bf, bg, gp, gq, cf, gr, gs, gt, gu, gv, gw, Kh, Ki, kj, gx int32
	var Kj, ru, gy, gz, kk, Kk, Kl, Km, Kn, kl, Ko, Kp, Kq, Kr, Ks, d int32
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var Kt, Ku, Kv, Kw, Kx, Ky, W, Kz, KA, KB int32
	_, _, _ = tX, t4, Kp
	ap = 0
	rv = m.G1
	if rv == 2 {
		goto aj
	}
	gA = l0
	ai = l1
	aE = l2
	aQ = l3
	as = l4
	gB = ap
	gC = ap
	km = ap
	gD = ap
	kn = ap
	dh = ap
	di = ap
	A = ap
	gE = ap
	cg = ap
	y = ap
ak:
	rQ = m.G1
	if rQ == 2 {
		goto al
	}
	w = ap
am:
	rX = m.G1
	if rX == 0 {
		goto an
	}
	dk = gA
	aR = km
	c = kn
ao:
	r1 = m.G1
	kr = 0
	if base.B2i32(r1 == kr)|base.B2i32(w == kr) != 0 {
		goto ap
	}
	L = gD
aq:
	sA = m.G1
	if sA == 0 {
		goto ar
	}
	do = dk
	aj = gB
	dp = gC
	z = gE
as:
	sD = m.G1
	if z != 0 {
		goto at
	}
	kG = 1
au:
	if kG != 0 {
		goto av
	}
	bG = dp
aw:
	sH = m.G1
	if sH == 0 {
		goto ax
	}
	dq = do
	B = dh
	v = di
ay:
	sL = m.G1
	if sL == 0 {
		goto az
	}
	dr = dq
	ds = bG
aA:
	sN = m.G1
	if ds != 0 {
		goto aB
	}
	kQ = 1
aC:
	if kQ != 0 {
		goto aD
	}
	dt = dr
aE:
	sR = m.G1
	if sR != 0 {
		goto aF
	}
	kS = 0
	if dt < kS {
		du = kS
		goto r
	}
	kT = dt & 16777215
	sS = *(*int32)(unsafe.Add(a, _consts[27]))
	if sS <= kT {
		du = 0
		goto r
	}
	sT = *(*int32)(unsafe.Add(a, uint32(kT<<4)+uint32(_consts[28])))
	du = sT
r:
	if du == 0 {
		goto aG
	}
	sU = *(*int32)(unsafe.Add(a, uint32(du+68)))
	gN = sU & 16777215
aH:
	kU = gN
	kV = base.B2i32(uint32(gN) < 3)
aI:
	ci = kU
	gO = ds
	x = kV
s:
	sV = m.G1
	if sV != 0 {
		goto aJ
	}
	aF = base.B2i32(uint32(v) <= uint32(L))
aK:
	sW = m.G1
	if sW == 0 {
		goto aL
	}
	gP = ci
aM:
	sX = m.G1
	if as != 0 {
		goto aN
	}
	kY = 1
aO:
	if kY != 0 {
		goto aP
	}
	G = as
aQ:
	tu = m.G1
	if tu == 0 {
		goto aR
	}
	dw = gP
	ak = aE
	bH = aQ
	Y = aR
aS:
	tx = m.G1
	if tx == 0 {
		goto aT
	}
	dx = dw
	cj = ai
aU:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(w == 4) != 0 {
		goto aV
	}
aW:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(w == 5) != 0 {
		goto aX
	}
	lg = dx
aY:
	um = m.G1
	if um == 0 {
		goto aZ
	}
	lj = lg
	lk = cj
a0:
	un = m.G1
	if un == 0 {
		goto a1
	}
	lm = lj
	bI = aj
	a6 = aF
a2:
	bk = lm
	ln = lk
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uq = m.G1
	if uq == 0 {
		goto a4
	}
	dE = ln
a5:
	us = m.G1
	if a6 != 0 {
		goto a6
	}
	lp = 1
a7:
	if lp != 0 {
		goto a8
	}
	g2 = dE
a9:
	uw = m.G1
	if uw == 0 {
		goto ba
	}
	ls = bk
	lt = g2
bb:
	bl = ls
	lu = lt
bc:
	ux = m.G1
	if ux == 0 {
		goto bd
	}
	Z = lu
	cl = L
be:
	uy = m.G1
	if uy == 0 {
		goto bf
	}
	g3 = bH
	cm = bI
bg:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(w == 7) != 0 {
		goto bh
	}
	lx = g3
bi:
	uD = m.G1
	if uD == 0 {
		goto bj
	}
	lA = lx
	lB = cl
bk:
	dH = lA
	bJ = cm
	g4 = lB
t:
	uF = m.G1
	if uF == 0 {
		goto bl
	}
	dI = dH
	cn = g4
bm:
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(w == 8) != 0 {
		goto bn
	}
bo:
	uK = m.G1
	if base.B2i32(uK == 0)|base.B2i32(w == 9) != 0 {
		goto bp
	}
	ha = dI
bq:
	vk = m.G1
	if base.B2i32(vk == 0)|base.B2i32(w == 10) != 0 {
		goto br
	}
	lO = ha
bs:
	hb = bl
	bm = Z
	lP = lO
	lQ = bJ
	cq = a6
	cr = Y
	bK = cn
bt:
	vn = m.G1
	if vn == 0 {
		goto bu
	}
	bn = ak
	bL = lP
	bM = lQ
bv:
	vs = m.G1
	if vs == 0 {
		goto bw
	}
	dK = hb
bx:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(w == 11) != 0 {
		goto by
	}
bz:
	vv = m.G1
	if vv == 0 {
		goto bA
	}
	dL = dK
bB:
	vw = m.G1
	if G != 0 {
		goto bC
	}
	lT = 1
bD:
	if lT != 0 {
		goto bE
	}
	l7 = bm
	cs = G
	dN = bM
bF:
	v4 = m.G1
	if v4 == 0 {
		goto bG
	}
	dO = dL
	aa = l7
	aq = bn
	E = bL
	aH = cs
	aS = dN
	F = cq
	D = cr
	C = bK
h:
	v6 = m.G1
	if v6 == 0 {
		goto bH
	}
	dP = dO
bI:
	v8 = m.G1
	if v8 == 0 {
		goto bJ
	}
	ct = dP
bK:
	v9 = m.G1
	if ct != 0 {
		goto bL
	}
	mb = 1
bM:
	if mb != 0 {
		goto bN
	}
	mc = ct
bO:
	we = m.G1
	if we == 0 {
		goto bP
	}
	dQ = mc
	cu = aH
	aI = aS
bQ:
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(w == 14) != 0 {
		goto bR
	}
	al = dQ
bS:
	wP = m.G1
	if base.B2i32(wP == 0)|base.B2i32(w == 15) != 0 {
		goto bT
	}
	mm = aa
bU:
	wS = m.G1
	if wS == 0 {
		goto bV
	}
	bN = mm
	bO = aq
bW:
	wV = m.G1
	if base.B2i32(wV == 0)|base.B2i32(w == 16) != 0 {
		goto bX
	}
	bo = cu
bY:
	xt = m.G1
	if base.B2i32(xt == 0)|base.B2i32(w == 17) != 0 {
		goto bZ
	}
b0:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(w == 18) != 0 {
		goto b1
	}
	hs = bN
b2:
	xy = m.G1
	if base.B2i32(xy == 0)|base.B2i32(w == 19) != 0 {
		goto b3
	}
b4:
	ht = al
	dZ = hs
	d0 = bO
	am = bo
	aT = aI
u:
	xA = m.G1
	if xA == 0 {
		goto b5
	}
	a7 = ht
b6:
	xC = m.G1
	if base.B2i32(xC == 0)|base.B2i32(w == 20) != 0 {
		goto b7
	}
	bP = dZ
b8:
	xF = m.G1
	if xF == 0 {
		goto b9
	}
	cv = d0
ca:
	xH = m.G1
	if cv != 0 {
		goto cb
	}
	mw = 1
cc:
	if mw != 0 {
		goto cd
	}
	cx = bP
	d3 = cv
ce:
	xT = m.G1
	if base.B2i32(xT == 0)|base.B2i32(w == 23) != 0 {
		goto cf
	}
	hz = a7
cg:
	yt = m.G1
	if am != 0 {
		goto ch
	}
	mM = 1
ci:
	if mM != 0 {
		goto cj
	}
	bQ = am
ck:
	y0 = m.G1
	if y0 == 0 {
		goto cl
	}
	d6 = hz
	hG = cx
	aU = d3
	bR = bQ
	d7 = aT
cm:
	y3 = m.G1
	if base.B2i32(y3 == 0)|base.B2i32(w == 25) != 0 {
		goto cn
	}
	d8 = hG
co:
	y6 = m.G1
	if y6 == 0 {
		goto cp
	}
	d9 = d6
	hH = d8
cq:
	y9 = m.G1
	if base.B2i32(y9 == 0)|base.B2i32(w == 26) != 0 {
		goto cr
	}
	m4 = bR
cs:
	hL = d9
	hM = hH
	H = m4
ct:
	zH = m.G1
	if zH == 0 {
		goto cu
	}
	U = d7
cv:
	zJ = m.G1
	if base.B2i32(zJ == 0)|base.B2i32(w == 27) != 0 {
		goto cw
	}
	aV = hL
cx:
	zM = m.G1
	if zM == 0 {
		goto cy
	}
	ee = hM
cz:
	zO = m.G1
	if zO == 0 {
		goto cA
	}
	cA = ee
cB:
	zR = m.G1
	if cA != 0 {
		goto cC
	}
	m6 = 1
cD:
	if m6 != 0 {
		goto cE
	}
	ek = cA
cF:
	Az = m.G1
	if Az == 0 {
		goto cG
	}
	nn = ek
cH:
	cB = nn
v:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(w == 29) != 0 {
		goto cI
	}
	cE = aV
cJ:
	Bo = m.G1
	if Bo == 0 {
		goto cK
	}
cL:
	Bp = m.G1
	if base.B2i32(Bp == 0)|base.B2i32(w == 30) != 0 {
		goto cM
	}
	nL = cB
cN:
	X = cE
	h4 = nL
cO:
	BZ = m.G1
	if base.B2i32(BZ == 0)|base.B2i32(w == 31) != 0 {
		goto cP
	}
	aY = h4
cQ:
	CE = m.G1
	CF = m.G1
	if CF != 0 {
		goto cR
	}
	cI = base.B2i32(D == B)
cS:
	if cI != 0 {
		goto cT
	}
	nZ = 1
cU:
	if nZ == 0 {
		bW = X
		is = cI
		it = U
		bs = B
		goto w
	}
	CG = m.G1
	if base.B2i32(CG == 0)|base.B2i32(w == 32) != 0 {
		goto cV
	}
	eD = cI
cW:
	Dh = m.G1
	if Dh == 0 {
		goto cX
	}
	ik = eD
cY:
	Di = m.G1
	if base.B2i32(Di == 0)|base.B2i32(w == 33) != 0 {
		goto cZ
	}
	bq = B
c0:
	Dl = m.G1
	if Dl == 0 {
		goto c1
	}
	cK = ik
c2:
	Dn = m.G1
	if cK != 0 {
		goto c3
	}
	n6 = 1
c4:
	if n6 != 0 {
		goto c5
	}
	oc = cK
	eG = U
	br = bq
c6:
	Dz = m.G1
	if Dz == 0 {
		goto c7
	}
	im = oc
c8:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(w == 36) != 0 {
		goto c9
	}
	ir = X
da:
	D4 = m.G1
	if D4 == 0 {
		goto db
	}
dc:
	bW = ir
	is = im
	it = eG
	bs = br
w:
	D5 = m.G1
	if D5 == 0 {
		goto dd
	}
	aZ = bW
	eJ = aY
	iv = is
	bX = it
de:
	D9 = m.G1
	if base.B2i32(D9 == 0)|base.B2i32(w == 37) != 0 {
		goto df
	}
	ol = eJ
dg:
	Ec = m.G1
	if Ec == 0 {
		goto dh
	}
	cM = ol
	ix = iv
di:
	Eg = m.G1
	if base.B2i32(Eg == 0)|base.B2i32(w == 38) != 0 {
		goto dj
	}
	iC = ix
dk:
	EQ = m.G1
	if H != 0 {
		goto dl
	}
	oy = 1
dm:
	if oy != 0 {
		goto dn
	}
	cP = H
do:
	Fn = m.G1
	if Fn == 0 {
		goto dp
	}
	oI = aZ
	oJ = cM
	oK = iC
	oL = D
dq:
	oM = oI
	bY = oJ
	ab = oK
	bZ = cP
	iI = bX
	a0 = oL
	bt = bs
dr:
	Fr = m.G1
	if Fr == 0 {
		goto ds
	}
	oP = oM
	oQ = F
dt:
	oR = oP
	iJ = E
	eN = iI
	a8 = oQ
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ft = m.G1
	if Ft == 0 {
		goto dv
	}
	iK = oR
dw:
	Fv = m.G1
	if Fv == 0 {
		goto dx
	}
	eQ = iK
dy:
	Fx = m.G1
	if x != 0 {
		goto dz
	}
	oU = 1
dA:
	if oU != 0 {
		goto dB
	}
	iM = eQ
dC:
	FB = m.G1
	if FB != 0 {
		goto dD
	}
	oW = iM + a8
dE:
	oX = iM
	eR = iJ
	eS = eN
	b0 = oW
dF:
	FC = m.G1
	if FC == 0 {
		goto dG
	}
	oZ = oX
dH:
	FD = m.G1
	if FD == 0 {
		goto dI
	}
	eT = oZ
	eU = bY
	eV = ab
	eW = eR
	eX = bZ
	cR = eS
	eY = b0
	eZ = a0
	e0 = bt
dJ:
	FE = m.G1
	if base.B2i32(FE == 0)|base.B2i32(w == 41) != 0 {
		goto dK
	}
	iN = eT
dL:
	FH = m.G1
	if base.B2i32(FH == 0)|base.B2i32(w == 42) != 0 {
		goto dM
	}
dN:
	FJ = m.G1
	if FJ == 0 {
		goto dO
	}
	e1 = iN
	iO = eU
	iP = eV
	iQ = eW
	iR = eX
	iS = cR
	iT = eY
	e2 = eZ
	iU = C
	e3 = e0
dP:
	FK = m.G1
	if FK == 0 {
		goto dQ
	}
	iV = iO
dR:
	FL = m.G1
	if base.B2i32(FL == 0)|base.B2i32(w == 43) != 0 {
		goto dS
	}
dT:
	Gn = m.G1
	if Gn == 0 {
		goto dU
	}
	i1 = e1
	i2 = iV
	i3 = iP
	i4 = iQ
	cS = iR
	cT = iS
	b1 = iT
	i5 = e2
	O = iU
	a1 = e3
dV:
	Go = m.G1
	if cS != 0 {
		goto dW
	}
	o4 = 1
dX:
	if o4 != 0 {
		goto dY
	}
	P = cS
dZ:
	GV = m.G1
	if GV == 0 {
		goto d0
	}
	au = i1
	fd = i2
	cU = i3
	fe = i4
	ff = cT
	fg = i5
	ac = A
d1:
	GZ = m.G1
	if GZ == 0 {
		goto d2
	}
	cV = fd
	jf = fe
d3:
	G4 = m.G1
	if base.B2i32(G4 == 0)|base.B2i32(w == 45) != 0 {
		goto d4
	}
	pg = jf
d5:
	G7 = m.G1
	if G7 == 0 {
		goto d6
	}
	ph = pg
	pi = fg
d7:
	a9 = cV
	fi = ph
	av = pi
x:
	Ha = m.G1
	if Ha == 0 {
		goto d8
	}
	fo = cU
	bu = fi
	fp = ff
	ju = b1
	bv = z
	bw = y
d9:
	Hg = m.G1
	if base.B2i32(Hg == 0)|base.B2i32(w == 46) != 0 {
		goto ea
	}
eb:
	Hi = m.G1
	if Hi == 0 {
		goto ec
	}
	bx = ju
ed:
	Hk = m.G1
	if base.B2i32(Hk == 0)|base.B2i32(w == 47) != 0 {
		goto ee
	}
	b2 = fp
ef:
	Hn = m.G1
	if Hn == 0 {
		goto eg
	}
	cW = fo
eh:
	Hp = m.G1
	if cW != 0 {
		goto ei
	}
	pv = 1
ej:
	if pv != 0 {
		goto ek
	}
	jw = cW
	fs = b2
el:
	HB = m.G1
	if HB != 0 {
		goto em
	}
	jx = av + ac
en:
	HC = m.G1
	if base.B2i32(HC == 0)|base.B2i32(w == 50) != 0 {
		goto eo
	}
	pL = jw
ep:
	ar = au
	aJ = a9
	c0 = pL
	by = bu
	J = P
	b3 = fs
	aw = jx
	ax = av
	aK = O
	aL = a1
	aM = ac
	aN = bv
	aO = bw
d:
	Ic = m.G1
	if Ic != 0 {
		goto eq
	}
	jC = base.B2i32(uint32(aw) <= uint32(ax))
er:
	Id = m.G1
	if Id == 0 {
		goto es
	}
	bz = jC
	jD = b3
et:
	If = m.G1
	if base.B2i32(If == 0)|base.B2i32(w == 51) != 0 {
		goto eu
	}
ev:
	Ih = m.G1
	if Ih == 0 {
		goto ew
	}
	fv = by
	c1 = jD
ex:
	Ii = m.G1
	if Ii == 0 {
		goto ey
	}
	fx = aJ
	jE = fv
ez:
	Ik = m.G1
	if base.B2i32(Ik == 0)|base.B2i32(w == 52) != 0 {
		goto eA
	}
	pQ = jE
eB:
	In = m.G1
	if In == 0 {
		goto eC
	}
	pU = pQ
	pV = aw
	pW = ax
eD:
	pX = fx
	pY = pU
	jG = pV
	pZ = pW
eE:
	Iq = m.G1
	if Iq == 0 {
		goto eF
	}
eG:
	b4 = pX
	p0 = bz
	jH = pY
	p1 = c1
	b5 = jG
	b6 = pZ
eH:
	Is = m.G1
	if Is == 0 {
		goto eI
	}
	c2 = p0
	a2 = p1
eJ:
	It = m.G1
	if base.B2i32(It == 0)|base.B2i32(w == 53) != 0 {
		goto eK
	}
eL:
	Iv = m.G1
	if Iv != 0 {
		goto eM
	}
	fy = base.B2i32(uint32(a2) < uint32(b4))
eN:
	Iw = m.G1
	if Iw == 0 {
		goto eO
	}
	fA = b4
	jI = fy
eP:
	Iy = m.G1
	if base.B2i32(Iy == 0)|base.B2i32(w == 54) != 0 {
		goto eQ
	}
	p4 = jI
eR:
	IB = m.G1
	if IB == 0 {
		goto eS
	}
	p8 = p4
	p9 = b5
	qa = b6
eT:
	jK = fA
	jL = p8
	fB = p9
	fC = qa
eU:
	IE = m.G1
	if IE == 0 {
		goto eV
	}
	fD = c2
eW:
	IG = m.G1
	if IG == 0 {
		goto eX
	}
	qb = fD
	qc = aK
	qd = aN
eY:
	fE = ar
	Q = jK
	ay = qb
	fF = jL
	R = J
	qe = a2
	K = fB
	N = fC
	a3 = w
	I = qc
	a4 = c
	az = aL
	aA = v
	ba = aM
	aB = qd
	aC = x
	ad = aO
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IH = m.G1
	if IH == 0 {
		goto e0
	}
	c3 = fE
	ae = qe
e1:
	IJ = m.G1
	if IJ == 0 {
		goto e2
	}
	c4 = c3
	c5 = fF
e3:
	IM = m.G1
	if IM == 0 {
		goto e4
	}
	fH = c4
	fI = c5
	b8 = ba
e5:
	IN = m.G1
	if IN|fH == 0 {
		goto e6
	}
	IT = m.G1
	if base.B2i32(IT == 0)|base.B2i32(a3 == 55) != 0 {
		goto e7
	}
	qG = fH
e8:
	bD = qG
	qH = ay
	fR = fI
	fS = ae
e9:
	JB = m.G1
	if JB == 0 {
		goto fa
	}
	c8 = bD
	c9 = qH
	da = fR
	db = fS
i:
	JC = m.G1
	if JC == 0 {
		goto fb
	}
	qJ = c8
	qK = c9
	jW = da
	fT = db
	jX = b8
fc:
	JE = m.G1
	if JE == 0 {
		goto fd
	}
	qM = qJ
	bc = qK
	fU = jW
	bd = fT
	jY = jX
fe:
	JF = m.G1
	if JF != 0 {
		goto ff
	}
	fV = base.B2i32(uint32(bd) <= uint32(bc))
fg:
	JG = m.G1
	if JG == 0 {
		goto fh
	}
	dc = fV
	dd = jY
fi:
	JH = m.G1
	if base.B2i32(JH == 0)|base.B2i32(a3 == 56) != 0 {
		goto fj
	}
fk:
	JJ = m.G1
	if JJ == 0 {
		goto fl
	}
	de = dc
	cb = fU
	fW = ad
fm:
	JK = m.G1
	if JK == 0 {
		goto fn
	}
	fY = Q
	jZ = K
fo:
	JM = m.G1
	if base.B2i32(JM == 0)|base.B2i32(a3 == 57) != 0 {
		goto fp
	}
	qR = de
fq:
	JP = m.G1
	if JP == 0 {
		goto fr
	}
	qS = qR
	qT = jZ
fs:
	fZ = qS
	qU = fY
	j1 = qT
ft:
	JS = m.G1
	if JS == 0 {
		goto fu
	}
	q0 = bc
	q1 = j1
	q2 = N
	q3 = I
	q4 = dd
fv:
	q5 = fZ
	j2 = qU
	q6 = q0
	j3 = cb
	j4 = q1
	j5 = q2
	j6 = q3
	j7 = q4
	j8 = fW
fw:
	JU = m.G1
	if JU == 0 {
		goto fx
	}
	q8 = q5
	f0 = j2
	f1 = q6
	f2 = j3
	cc = bd
	f3 = j4
	f4 = j5
	f5 = j6
	f6 = j7
	f7 = j8
fy:
	JV = m.G1
	if JV != 0 {
		goto fz
	}
	f8 = 1
fA:
	JW = m.G1
	if aC != 0 {
		goto fB
	}
	q9 = 1
fC:
	if q9 != 0 {
		goto fD
	}
	j9 = f8
fE:
	J0 = m.G1
	if J0 == 0 {
		goto fF
	}
	f9 = j9
	ga = f0
	gb = f1
	gc = f2
	gd = cc
	ge = f3
	gf = f4
	gg = f5
	cd = f6
	gh = f7
j:
	J1 = m.G1
	if J1 == 0 {
		goto fG
	}
	rb = f9
	rc = gb
fH:
	V = rb
	af = ga
	S = rc
	be = gc
	aD = gd
	ag = ge
	ah = gf
	aP = gg
	an = cd
	ao = gh
b:
	J2 = m.G1
	if J2 == 0 {
		goto fI
	}
	re = be
fJ:
	J3 = m.G1
	if J3 == 0 {
		goto fK
	}
	ka = re
	ce = aP
	bE = aA
fL:
	J4 = m.G1
	if base.B2i32(J4 == 0)|base.B2i32(a3 == 59) != 0 {
		goto fM
	}
fN:
	J6 = m.G1
	if J6 == 0 {
		goto fO
	}
	df = V
	dg = ka
	bF = aD
fP:
	J7 = m.G1
	if J7 == 0 {
		goto fQ
	}
	gi = af
fR:
	J8 = m.G1
	if base.B2i32(J8 == 0)|base.B2i32(a3 == 60) != 0 {
		goto fS
	}
	rk = df
fT:
	Kb = m.G1
	if Kb == 0 {
		goto fU
	}
	ro = rk
	rp = ag
	rq = ah
fV:
	rr = ro
	rs = gi
	kd = rp
	gj = rq
fW:
	Ke = m.G1
	if Ke == 0 {
		goto fX
	}
	gk = rr
	kf = rs
	kg = kd
fY:
	Kf = m.G1
	if base.B2i32(Kf == 0)|base.B2i32(a3 == 61) != 0 {
		goto fZ
	}
f0:
	kh = gk
	ki = kf
	gl = S
	gm = dg
	a5 = R
	gn = bF
	bf = kg
	bg = gj
	gp = a3
	gq = ce
	cf = a4
	gr = az
	gs = bE
	gt = an
	gu = aB
	gv = aC
	gw = ao
y:
	Kh = m.G1
	if Kh == 0 {
		goto f1
	}
	gz = kh
	kk = ki
f2:
	Kk = m.G1
	if base.B2i32(Kk == 0)|base.B2i32(gp == 62) != 0 {
		goto f3
	}
f4:
	Km = m.G1
	if Km == 0 {
		goto f5
	}
	kl = gz
f6:
	Ko = m.G1
	if base.B2i32(Ko == 0)|base.B2i32(gp == 63) != 0 {
		goto f7
	}
f8:
	Kr = m.G1
	if Kr == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + -64
	rz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(rz)))
	rA = *(*int32)(unsafe.Add(a, uint32(T)))
	rB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	rC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	rD = *(*int32)(unsafe.Add(a, uint32(T)+16))
	rE = *(*int32)(unsafe.Add(a, uint32(T)+20))
	rF = *(*int32)(unsafe.Add(a, uint32(T)+24))
	rG = *(*int32)(unsafe.Add(a, uint32(T)+28))
	rH = *(*int32)(unsafe.Add(a, uint32(T)+32))
	rI = *(*int32)(unsafe.Add(a, uint32(T)+36))
	rJ = *(*int32)(unsafe.Add(a, uint32(T)+40))
	rK = *(*int32)(unsafe.Add(a, uint32(T)+44))
	rL = *(*int32)(unsafe.Add(a, uint32(T)+48))
	rM = *(*int32)(unsafe.Add(a, uint32(T)+52))
	rN = *(*int32)(unsafe.Add(a, uint32(T)+56))
	rO = *(*int32)(unsafe.Add(a, uint32(T)+60))
	rP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gA = rA
	ai = rP
	aE = rB
	aQ = rC
	as = rD
	gB = rE
	gC = rF
	km = rG
	gD = rH
	kn = rI
	dh = rJ
	di = rK
	A = rL
	gE = rM
	cg = rN
	y = rO
	goto ak
a:
	Kt = m.G2
	Ku = *(*int32)(unsafe.Add(a, uint32(Kt)))
	*(*int32)(unsafe.Add(a, uint32(Ku))) = u
	Kv = m.G2
	Kw = m.G2
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)))
	*(*int32)(unsafe.Add(a, uint32(Kv))) = Kx + 4
	Ky = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(Ky)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(W)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = t
	Kz = m.G2
	KA = m.G2
	KB = *(*int32)(unsafe.Add(a, uint32(KA)))
	*(*int32)(unsafe.Add(a, uint32(Kz))) = KB - -64
	m.StepsLeft = b
	return 0
al:
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT - 4
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	w = rW
	goto am
an:
	rY = m.G0
	dj = rY - 32
	m.G0 = dj
	*(*int32)(unsafe.Add(a, uint32(dj)+20)) = gA
	ko = 0
	kp = *(*int32)(unsafe.Add(a, _consts[29]))
	if kp < ko {
		gF = ko
		goto z
	}
	kq = kp & 16777215
	rZ = *(*int32)(unsafe.Add(a, _consts[27]))
	if rZ <= kq {
		gF = 0
		goto z
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(kq<<4)+uint32(_consts[28])))
	gF = r0
z:
	dk = dj + 20
	aR = gF
	c = dj
	goto ao
ap:
	gG = 0
	r2 = m.G1
	if r2 == 2 {
		goto ga
	}
	dl = dk
	ks = gG
	kt = gG
gb:
	sa = m.G1
	if sa == 2 {
		goto gc
	}
	ku = gG
gd:
	sh = m.G1
	if sh == 0 {
		goto ge
	}
	dm = ks
	bh = kt
gf:
	si = m.G1
	if si == 0 {
		goto gg
	}
	gK = dm
gh:
	sj = m.G1
	kx = 0
	if base.B2i32(sj == kx)|base.B2i32(ku == kx) != 0 {
		goto gi
	}
	dn = bh
gj:
	sm = m.G1
	if sm == 0 {
		goto gk
	}
	ky = gK
gl:
	kz = ky
	kA = dn
gm:
	so = m.G1
	if so == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	sz = m.G1
	if sz == 1 {
		d = dk
		e = ai
		f = aE
		g = aQ
		h = as
		i = gB
		j = gC
		k = aR
		l = gD
		n = c
		o = dh
		p = di
		q = A
		r = gE
		s = cg
		t = y
		u = 0
		goto a
	}
	L = kD
	goto aq
ga:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 12
	r6 = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(r6)))
	r7 = *(*int32)(unsafe.Add(a, uint32(gH)))
	r8 = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	dl = r7
	ks = r9
	kt = r8
	goto gb
gp:
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = 0
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 4
	sv = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = dl
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(gL)+8)) = gK
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 12
	kD = 0
	goto A
gc:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 4
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	ku = sg
	goto gd
ge:
	kv = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = base.B2i32(kv == 0)
	bh = kv
	goto gf
gg:
	if dm != 0 {
		gJ = dm
		goto B
	}
	kw = bh & 3
	if kw != 0 {
		gJ = kw
		goto B
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if gI&31 == 5 {
		kz = gI
		kA = bh
		goto gm
	}
	gJ = gI
B:
	gK = gJ
	goto gh
gi:
	m.StepsLeft = b - 1
	sk = Fn5985(m, bh, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	sl = m.G1
	if sl == 1 {
		goto gp
	}
	dn = sk
	goto gj
gk:
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn
	sn = *(*int32)(unsafe.Add(a, uint32(dn)))
	ky = sn
	goto gl
gn:
	kB = kA + 16
	if kz&8192 != 0 {
		goto gq
	}
	kC = kB
gr:
	kD = kC
	goto A
gq:
	sp = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = sp
	goto gr
ar:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sB = *(*int32)(unsafe.Add(a, uint32(gM+12)))
	sC = *(*int32)(unsafe.Add(a, uint32(gM)))
	kE = 127
	kF = int32(uint32(sC)>>22) & kE
	do = gM
	aj = sB
	dp = kF
	z = base.B2i32(kF != kE)
	goto as
at:
	kG = sD
	goto au
av:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(w == 1) != 0 {
		goto gs
	}
	kI = dp
gt:
	bG = kI
	goto aw
gs:
	m.StepsLeft = b - 1
	sF = Fn3462(m, do)
	a = m.M
	b = m.StepsLeft
	kH = 1
	sG = m.G1
	if sG == kH {
		d = do
		e = ai
		f = aE
		g = aQ
		h = as
		i = aj
		j = dp
		k = aR
		l = L
		n = c
		o = dh
		p = di
		q = A
		r = z
		s = cg
		t = y
		u = kH
		goto a
	}
	kI = sF
	goto gt
ax:
	kJ = 0
	if bG < kJ {
		ch = kJ
		goto C
	}
	kK = bG & 16777215
	sI = *(*int32)(unsafe.Add(a, _consts[27]))
	if sI <= kK {
		ch = 0
		goto C
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(kK<<4)+uint32(_consts[28])))
	ch = sJ
C:
	if ch == 0 {
		goto gu
	}
	sK = *(*int32)(unsafe.Add(a, uint32(ch+68)))
	kL = sK & 16777215
gv:
	dq = base.B2i32(uint32(kL) <= 2)
	B = ch
	v = aj + L
	goto ay
gu:
	kL = 0
	goto gv
az:
	kM = 0
	if dq == kM {
		ci = dq
		gO = bG
		x = kM
		goto s
	}
	kN = ai & -3
	if kN == 0 {
		ci = kN
		gO = bG
		x = 1
		goto s
	}
	sM = *(*int32)(unsafe.Add(a, uint32(ai)))
	kO = 127
	kP = int32(uint32(sM)>>22) & kO
	dr = kP
	ds = base.B2i32(kP != kO)
	goto aA
aB:
	kQ = sN
	goto aC
aD:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(w == 2) != 0 {
		goto gw
	}
	kR = dr
gx:
	dt = kR
	goto aE
gw:
	m.StepsLeft = b - 1
	sP = Fn3462(m, ai)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		d = dr
		e = ai
		f = aE
		g = aQ
		h = as
		i = aj
		j = ds
		k = aR
		l = L
		n = c
		o = B
		p = v
		q = A
		r = z
		s = cg
		t = y
		u = 2
		goto a
	}
	kR = sP
	goto gx
aF:
	kU = dt
	kV = cg
	goto aI
aG:
	gN = 0
	goto aH
aJ:
	aF = gO
	goto aK
aL:
	if aF != 0 {
		dO = ci
		aa = ai
		aq = aE
		E = aQ
		aH = as
		aS = aj
		F = aF
		D = aR
		C = L
		goto h
	}
	if aE != 0 {
		dO = ci
		aa = ai
		aq = aE
		E = aQ
		aH = as
		aS = aj
		F = aF
		D = aR
		C = L
		goto h
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	kX = base.B2i32(kW != 126)
	if kW != 126 {
		dO = kX
		aa = ai
		aq = aE
		E = aQ
		aH = as
		aS = aj
		F = aF
		D = aR
		C = L
		goto h
	}
	gP = kX
	goto aM
aN:
	kY = sX
	goto aO
aP:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(w == 3) != 0 {
		goto gy
	}
	k4 = as
gz:
	G = k4
	goto aQ
gy:
	gQ = 0
	sZ = m.G1
	if sZ == 2 {
		goto gA
	}
	dv = gQ
	gS = 1
	kZ = gQ
gB:
	s7 = m.G1
	if s7 == 2 {
		goto gC
	}
	k0 = gQ
gD:
	te = m.G1
	if te == 0 {
		goto gE
	}
	gT = kZ
gF:
	tg = m.G1
	k1 = 0
	if base.B2i32(tg == k1)|base.B2i32(k0 == k1) != 0 {
		goto gG
	}
	k2 = dv
gH:
	tj = m.G1
	if tj == 0 {
		goto gI
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	tt = m.G1
	if tt == 1 {
		d = gP
		e = ai
		f = aE
		g = aQ
		h = as
		i = aj
		j = aF
		k = aR
		l = L
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 3
		goto a
	}
	k4 = k3
	goto gz
gA:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 12
	s3 = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(s3)))
	s4 = *(*int32)(unsafe.Add(a, uint32(gR)))
	s5 = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	dv = s4
	gS = s5
	kZ = s6
	goto gB
gJ:
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = 0
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 4
	tp = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = dv
	*(*int32)(unsafe.Add(a, uint32(gU)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(gU)+8)) = gT
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts + 12
	k3 = 0
	goto D
gC:
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta - 4
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	k0 = td
	goto gD
gE:
	tf = *(*int32)(unsafe.Add(a, _consts[12]))
	gT = tf
	goto gF
gG:
	m.StepsLeft = b - 1
	th = Fn7442(m, gT, dv, gS, 2)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		goto gJ
	}
	k2 = th
	goto gH
gI:
	k3 = k2
	goto D
aR:
	gV = G + 16
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if tv&32 != 0 {
		goto gK
	}
	k5 = gV
gL:
	k6 = 1
	dw = base.B2i32(aj == k6)
	ak = gV
	bH = k5
	Y = L + k6
	goto aS
gK:
	tw = *(*int32)(unsafe.Add(a, uint32(gV)))
	k5 = tw
	goto gL
aT:
	if dw == 0 {
		goto gM
	}
	k9 = dw
gN:
	dx = k9
	cj = 0
	goto aU
gM:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	k8 = base.B2i32(k7 != 47)
	if k7 != 47 {
		lj = k8
		lk = ai
		goto a0
	}
	k9 = k8
	goto gN
aV:
	m.StepsLeft = b - 1
	Fn7451(m, G, 0)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		d = dx
		e = cj
		f = ak
		g = bH
		h = G
		i = aj
		j = aF
		k = Y
		l = L
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 4
		goto a
	}
	goto aW
aX:
	gW = 0
	tB = m.G1
	if tB == 2 {
		goto gO
	}
	aG = G
	gY = gW
	gZ = gW
gP:
	tJ = m.G1
	if tJ == 2 {
		goto gQ
	}
	ck = gW
gR:
	tQ = m.G1
	la = 0
	if base.B2i32(tQ == la)|base.B2i32(ck == la) != 0 {
		goto gS
	}
	bi = gZ
gT:
	tT = m.G1
	if tT != 0 {
		goto gU
	}
	dy = base.B2i32(bi == 0)
gV:
	tU = m.G1
	if tU == 0 {
		goto gW
	}
	bj = dy
gX:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(ck == 1) != 0 {
		goto gY
	}
gZ:
	tZ = m.G1
	if tZ == 0 {
		goto g0
	}
	dz = bj
g1:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(ck == 2) != 0 {
		goto g2
	}
g3:
	t6 = m.G1
	if t6 == 0 {
		goto g4
	}
	le = dz
g5:
	t7 = m.G1
	if t7 == 0 {
		goto g6
	}
	g0 = aG
g7:
	t9 = m.G1
	if base.B2i32(t9 == 0)|base.B2i32(ck == 3) != 0 {
		goto g8
	}
g9:
	ub = m.G1
	if ub == 0 {
		goto ha
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ul = m.G1
	if ul == 1 {
		d = dx
		e = cj
		f = ak
		g = bH
		h = G
		i = aj
		j = aF
		k = Y
		l = L
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 5
		goto a
	}
	lg = lf
	goto aY
gO:
	tC = m.G2
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tE - 12
	tF = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(tF)))
	tG = *(*int32)(unsafe.Add(a, uint32(gX)))
	tH = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	tI = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	aG = tG
	gY = tH
	gZ = tI
	goto gP
e:
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = dD
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug + 4
	uh = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = dA
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(g1)+8)) = dC
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk + 12
	lf = 0
	goto E
gQ:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	ck = tP
	goto gR
gS:
	m.StepsLeft = b - 1
	tR = Fn9637(m, 16927318)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		dA = aG
		dB = gY
		dC = gZ
		dD = 0
		goto e
	}
	bi = tR
	goto gT
gU:
	dy = gY
	goto gV
gW:
	if dy != 0 {
		le = dy
		goto g5
	}
	m.StepsLeft = b - 1
	tV = Fn9743(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = tV
	goto gX
gY:
	m.StepsLeft = b - 1
	tX = Fn7418(m, aG, bj)
	a = m.M
	b = m.StepsLeft
	lb = 1
	tY = m.G1
	if tY == lb {
		dA = aG
		dB = bj
		dC = bi
		dD = lb
		goto e
	}
	goto gZ
g0:
	lc = aG + 16
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if t0&32 != 0 {
		goto hb
	}
	ld = lc
hc:
	if bj == 0 {
		goto F
	}
	if bj == 0 {
		goto F
	}
	base.MemoryCopy(m, ld, bi, bj)
F:
	t2 = *(*int32)(unsafe.Add(a, _consts[29]))
	dz = t2
	goto g1
hb:
	t1 = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = t1
	goto hc
g2:
	m.StepsLeft = b - 1
	t4 = Fn3491(m, aG, dz)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		dA = aG
		dB = dz
		dC = bi
		dD = 2
		goto e
	}
	goto g3
g4:
	lf = aG
	goto E
g6:
	t8 = *(*int32)(unsafe.Add(a, _consts[30]))
	g0 = t8
	goto g7
g8:
	m.StepsLeft = b - 1
	Fn3887(m, g0, 16973450, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.G1
	if ua == 1 {
		dA = g0
		dB = le
		dC = bi
		dD = 3
		goto e
	}
	goto g9
ha:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	lh = L + 2
	if uint32(Y) < uint32(v) {
		goto hd
	}
	li = Y
he:
	hb = li
	bm = cj
	lP = lh
	lQ = aj
	cq = aF
	cr = 0
	bK = L
	goto bt
hd:
	li = lh
	goto he
a1:
	uo = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if B == 0 {
		goto hf
	}
	up = *(*int32)(unsafe.Add(a, uint32(B+68)))
	ll = up & 16777215
hg:
	lm = L
	bI = uo
	a6 = base.B2i32(uint32(ll) < 3)
	goto a2
hf:
	ll = 0
	goto hg
a4:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	ur = base.B2i32(lo == 47)
	if lo == 47 {
		bl = bk
		lu = ur
		goto bc
	}
	dE = 1
	goto a5
a6:
	lp = us
	goto a7
a8:
	ut = m.G1
	if base.B2i32(ut == 0)|base.B2i32(w == 6) != 0 {
		goto hh
	}
	lq = dE
hi:
	g2 = lq
	goto a9
hh:
	m.StepsLeft = b - 1
	uu = Fn3502(m, bk, v, B)
	a = m.M
	b = m.StepsLeft
	uv = m.G1
	if uv == 1 {
		d = bk
		e = dE
		f = ak
		g = bH
		h = G
		i = bI
		j = a6
		k = Y
		l = L
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 6
		goto a
	}
	lq = uu
	goto hi
ba:
	dF = bk + g2
	lr = base.B2i32(uint32(dF) < uint32(v))
	if uint32(dF) < uint32(v) {
		bk = dF
		ln = lr
		goto a3
	}
	ls = dF
	lt = lr
	goto bb
bd:
	lv = bl - Y
	Z = lv
	cl = base.B2i32(uint32(lv) < uint32(bI))
	goto be
bf:
	if cl != 0 {
		dH = bH
		bJ = bI
		g4 = cl
		goto t
	}
	lw = bI
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = lw << 1
	uz = base.B2i32(uint32(dG) <= uint32(Z))
	if uint32(dG) <= uint32(Z) {
		lw = dG
		goto hj
	}
	g3 = uz
	cm = dG
	goto bg
bh:
	m.StepsLeft = b - 1
	uB = Fn7418(m, G, cm)
	a = m.M
	b = m.StepsLeft
	uC = m.G1
	if uC == 1 {
		d = bl
		e = Z
		f = ak
		g = g3
		h = G
		i = cm
		j = a6
		k = Y
		l = cl
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 7
		goto a
	}
	lx = uB
	goto bi
bj:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	lz = base.B2i32(ly&32 == 0)
	if ly&32 == 0 {
		dH = ak
		bJ = cm
		g4 = lz
		goto t
	}
	uE = *(*int32)(unsafe.Add(a, uint32(ak)))
	lA = uE
	lB = lz
	goto bk
bl:
	uG = base.B2i32(Z == 0)
	if Z == 0 {
		g5 = uG
		goto G
	}
	lC = base.B2i32(Z == 0)
	if Z == 0 {
		g5 = lC
		goto G
	}
	base.MemoryCopy(m, dH, Y, Z)
	g5 = lC
G:
	uH = *(*int32)(unsafe.Add(a, uint32(G)))
	lD = uH & -3145729
	*(*int32)(unsafe.Add(a, uint32(G))) = lD
	dI = lD
	cn = g5
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn7451(m, G, Z)
	a = m.M
	b = m.StepsLeft
	uJ = m.G1
	if uJ == 1 {
		d = bl
		e = Z
		f = ak
		g = dI
		h = G
		i = bJ
		j = a6
		k = Y
		l = cn
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 8
		goto a
	}
	goto bo
bp:
	uL = m.G1
	if uL == 2 {
		goto hk
	}
	co = G
	cp = B
hl:
	uS = m.G1
	if uS == 2 {
		goto hm
	}
	g6 = 0
hn:
	uZ = m.G1
	if cp != 0 {
		goto ho
	}
	lF = 1
hp:
	if lF != 0 {
		goto hq
	}
	dJ = co
hr:
	u4 = m.G1
	if u4 == 0 {
		goto hs
	}
	g8 = cp
ht:
	u6 = m.G1
	if base.B2i32(u6 == 0)|base.B2i32(g6 == 1) != 0 {
		goto hu
	}
	lJ = dJ
hv:
	u9 = m.G1
	if u9 == 0 {
		goto hw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	vj = m.G1
	if vj == 1 {
		d = bl
		e = Z
		f = ak
		g = dI
		h = G
		i = bJ
		j = a6
		k = Y
		l = cn
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 9
		goto a
	}
	ha = g9
	goto bq
hk:
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO - 8
	uP = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(uP)))
	uQ = *(*int32)(unsafe.Add(a, uint32(lE)))
	uR = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	co = uQ
	cp = uR
	goto hl
H:
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = lM
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve + 4
	vf = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lK
	*(*int32)(unsafe.Add(a, uint32(lN)+4)) = lL
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi + 8
	g9 = 0
	goto k
hm:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 4
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	g6 = uY
	goto hn
ho:
	lF = uZ
	goto hp
hq:
	u0 = m.G1
	lG = 0
	if base.B2i32(u0 == lG)|base.B2i32(g6 == lG) != 0 {
		goto hx
	}
	g7 = co
hy:
	u3 = m.G1
	if u3 == 0 {
		goto hz
	}
	dJ = g7
	goto hr
hx:
	lH = 0
	m.StepsLeft = b - 1
	u1 = Fn3491(m, co, lH)
	a = m.M
	b = m.StepsLeft
	u2 = m.G1
	if u2 == 1 {
		lK = co
		lL = cp
		lM = lH
		goto H
	}
	g7 = u1
	goto hy
hz:
	g9 = g7
	goto k
hs:
	u5 = *(*int32)(unsafe.Add(a, uint32(cp+68)))
	g8 = u5 & 16777215
	goto ht
hu:
	m.StepsLeft = b - 1
	u7 = Fn3491(m, dJ, g8)
	a = m.M
	b = m.StepsLeft
	lI = 1
	u8 = m.G1
	if u8 == lI {
		lK = dJ
		lL = g8
		lM = lI
		goto H
	}
	lJ = u7
	goto hv
hw:
	g9 = lJ
	goto k
br:
	m.StepsLeft = b - 1
	vl = Fn4194(m, G, G)
	a = m.M
	b = m.StepsLeft
	vm = m.G1
	if vm == 1 {
		d = bl
		e = Z
		f = ak
		g = ha
		h = G
		i = bJ
		j = a6
		k = Y
		l = cn
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 10
		goto a
	}
	lO = vl
	goto bs
bu:
	vo = *(*int32)(unsafe.Add(a, uint32(G)))
	hc = vo & 8192
	vp = base.B2i32(hc == 0)
	if hc == 0 {
		goto hA
	}
	vq = *(*int32)(unsafe.Add(a, uint32(ak)))
	lR = vq
hB:
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(lR))))
	bn = base.B2i32(vr == 47)
	bL = vp
	bM = hc
	goto bv
hA:
	lR = ak
	goto hB
bw:
	if bn != 0 {
		dL = hb
		goto bB
	}
	lS = *(*int32)(unsafe.Add(a, _consts[30]))
	if bm != 0 {
		e1 = lS
		iO = bm
		iP = bn
		iQ = bL
		iR = G
		iS = bM
		iT = cq
		e2 = cr
		iU = bK
		e3 = B
		goto dP
	}
	dK = lS
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3887(m, dK, 16875535, 0)
	a = m.M
	b = m.StepsLeft
	vu = m.G1
	if vu == 1 {
		d = dK
		e = bm
		f = bn
		g = bL
		h = G
		i = bM
		j = cq
		k = cr
		l = bK
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 11
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	lT = vw
	goto bD
bE:
	vx = m.G1
	if base.B2i32(vx == 0)|base.B2i32(w == 12) != 0 {
		goto hC
	}
	hi = G
hD:
	v3 = m.G1
	if v3 != 0 {
		goto hE
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(hi)))
	l5 = lZ
	l6 = lZ & 8192
hF:
	l7 = l5
	cs = hi
	dN = l6
	goto bF
hC:
	hd = 0
	vy = m.G1
	if vy == 2 {
		goto hG
	}
	dM = hd
	hf = 1
	lU = hd
hH:
	vG = m.G1
	if vG == 2 {
		goto hI
	}
	lV = hd
hJ:
	vN = m.G1
	if vN == 0 {
		goto hK
	}
	hg = lU
hL:
	vP = m.G1
	lW = 0
	if base.B2i32(vP == lW)|base.B2i32(lV == lW) != 0 {
		goto hM
	}
	lX = dM
hN:
	vS = m.G1
	if vS == 0 {
		goto hO
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	v2 = m.G1
	if v2 == 1 {
		d = dL
		e = bm
		f = bn
		g = bL
		h = G
		i = bM
		j = cq
		k = cr
		l = bK
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 12
		goto a
	}
	hi = lY
	goto hD
hG:
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB - 12
	vC = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(vC)))
	vD = *(*int32)(unsafe.Add(a, uint32(he)))
	vE = *(*int32)(unsafe.Add(a, uint32(he)+4))
	vF = *(*int32)(unsafe.Add(a, uint32(he)+8))
	dM = vD
	hf = vE
	lU = vF
	goto hH
hP:
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = 0
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX + 4
	vY = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = dM
	*(*int32)(unsafe.Add(a, uint32(hh)+4)) = hf
	*(*int32)(unsafe.Add(a, uint32(hh)+8)) = hg
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 + 12
	lY = 0
	goto I
hI:
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ - 4
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	lV = vM
	goto hJ
hK:
	vO = *(*int32)(unsafe.Add(a, _consts[12]))
	hg = vO
	goto hL
hM:
	m.StepsLeft = b - 1
	vQ = Fn7442(m, hg, dM, hf, 2)
	a = m.M
	b = m.StepsLeft
	vR = m.G1
	if vR == 1 {
		goto hP
	}
	lX = vQ
	goto hN
hO:
	lY = lX
	goto I
hE:
	l5 = bm
	l6 = bM
	goto hF
bG:
	l8 = cs + 16
	if dN != 0 {
		goto hQ
	}
	hj = l8
hR:
	l9 = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	ar = dL
	aJ = l9
	c0 = bn
	by = bL
	J = cs
	b3 = dN
	aw = hj + l9
	ax = hj
	aK = bK
	aL = B
	aM = A
	aN = z
	aO = y
	goto d
hQ:
	v5 = *(*int32)(unsafe.Add(a, uint32(l8)))
	hj = v5
	goto hR
bH:
	if aS != 0 {
		goto hS
	}
hT:
	dP = base.B2i32(aa == 2)
	goto bI
hS:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	v7 = base.B2i32(ma == 47)
	if ma == 47 {
		i1 = v7
		i2 = aa
		i3 = aq
		i4 = E
		cS = aH
		cT = aS
		b1 = F
		i5 = D
		O = C
		a1 = B
		goto dV
	}
	goto hT
bJ:
	if dP != 0 {
		d6 = dP
		hG = aa
		aU = aq
		bR = aH
		d7 = aS
		goto cm
	}
	ct = base.B2i32(aH == 0)
	goto bK
bL:
	mb = v9
	goto bM
bN:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(w == 13) != 0 {
		goto hU
	}
	hk = ct
hV:
	wd = m.G1
	if wd == 0 {
		ht = hk
		dZ = aa
		d0 = aq
		am = aH
		aT = aS
		goto u
	}
	mc = hk
	goto bO
hU:
	m.StepsLeft = b - 1
	wb = Fn4196(m, aa, 2, aq, E, aH)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		d = ct
		e = aa
		f = aq
		g = E
		h = aH
		i = aS
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 13
		goto a
	}
	hk = wb
	goto hV
bP:
	md = 12
	me = aa + md
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	wf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	wg = *(*int32)(unsafe.Add(a, uint32(wf+md)))
	dQ = mf + wg + 1
	cu = mf
	aI = me
	goto bQ
bR:
	dR = 0
	wi = m.G1
	if wi == 2 {
		goto hW
	}
	dT = dR
	hl = dQ
	mg = dR
	mh = dR
hX:
	wr = m.G1
	if wr == 2 {
		goto hY
	}
	mi = dR
hZ:
	wy = m.G1
	if wy == 0 {
		goto h0
	}
	hm = mg
	hn = mh
h1:
	wB = m.G1
	mj = 0
	if base.B2i32(wB == mj)|base.B2i32(mi == mj) != 0 {
		goto h2
	}
	mk = dT
h3:
	wE = m.G1
	if wE == 0 {
		goto h4
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	wO = m.G1
	if wO == 1 {
		d = dQ
		e = aa
		f = aq
		g = E
		h = cu
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 14
		goto a
	}
	al = ml
	goto bS
hW:
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl - 16
	wm = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(wm)))
	wn = *(*int32)(unsafe.Add(a, uint32(dS)))
	wo = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	wp = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	wq = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	dT = wn
	hl = wo
	mg = wq
	mh = wp
	goto hX
h5:
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = 0
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 4
	wK = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dT
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = hl
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = hn
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = hm
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 16
	ml = 0
	goto J
hY:
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu - 4
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	mi = wx
	goto hZ
h0:
	wz = *(*int32)(unsafe.Add(a, _consts[31]))
	wA = *(*int32)(unsafe.Add(a, _consts[12]))
	hm = wA
	hn = wz
	goto h1
h2:
	m.StepsLeft = b - 1
	wC = Fn7417(m, hm, dT, hl, hn)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == 1 {
		goto h5
	}
	mk = wC
	goto h3
h4:
	ml = mk
	goto J
bT:
	m.StepsLeft = b - 1
	wQ = Fn4196(m, aa, 2, aq, E, al)
	a = m.M
	b = m.StepsLeft
	wR = m.G1
	if wR == 1 {
		d = al
		e = aa
		f = aq
		g = E
		h = cu
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 15
		goto a
	}
	mm = wQ
	goto bU
bV:
	ho = *(*int32)(unsafe.Add(a, uint32(al+12)))
	wT = *(*int32)(unsafe.Add(a, uint32(aI)))
	mn = base.B2i32(wT < ho)
	if mn != 0 {
		wU = *(*int32)(unsafe.Add(a, uint32(c)+20))
		mo = *(*int32)(unsafe.Add(a, uint32(wU+12)))
		bN = mo + ho + 1
		bO = mo
		goto bW
	}
	ht = al
	dZ = ho
	d0 = mn
	am = al
	aT = aI
	goto u
bX:
	dV = 0
	wW = m.G1
	if wW == 2 {
		goto h6
	}
	dX = dV
	hp = bN
	mp = dV
	mq = dV
h7:
	w5 = m.G1
	if w5 == 2 {
		goto h8
	}
	mr = dV
h9:
	xc = m.G1
	if xc == 0 {
		goto ia
	}
	hq = mp
	hr = mq
ib:
	xf = m.G1
	ms = 0
	if base.B2i32(xf == ms)|base.B2i32(mr == ms) != 0 {
		goto ic
	}
	mt = dX
id:
	xi = m.G1
	if xi == 0 {
		goto ie
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	xs = m.G1
	if xs == 1 {
		d = al
		e = bN
		f = bO
		g = E
		h = cu
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 16
		goto a
	}
	bo = mu
	goto bY
h6:
	wX = m.G2
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = wZ - 16
	w0 = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(w0)))
	w1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	w2 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	w3 = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	w4 = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	dX = w1
	hp = w2
	mp = w4
	mq = w3
	goto h7
ig:
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = 0
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 4
	xo = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dX
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = hp
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = hr
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = hq
	xp = m.G2
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xr + 16
	mu = 0
	goto K
h8:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 4
	w9 = m.G2
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	mr = xb
	goto h9
ia:
	xd = *(*int32)(unsafe.Add(a, _consts[31]))
	xe = *(*int32)(unsafe.Add(a, _consts[12]))
	hq = xe
	hr = xd
	goto ib
ic:
	m.StepsLeft = b - 1
	xg = Fn7417(m, hq, dX, hp, hr)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == 1 {
		goto ig
	}
	mt = xg
	goto id
ie:
	mu = mt
	goto K
bZ:
	m.StepsLeft = b - 1
	Fn7451(m, bo, 0)
	a = m.M
	b = m.StepsLeft
	xu = m.G1
	if xu == 1 {
		d = al
		e = bN
		f = bO
		g = E
		h = bo
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 17
		goto a
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	xw = Fn7523(m, bo, al)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		d = al
		e = bN
		f = bO
		g = E
		h = bo
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 18
		goto a
	}
	hs = xw
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn7451(m, al, 0)
	a = m.M
	b = m.StepsLeft
	xz = m.G1
	if xz == 1 {
		d = al
		e = hs
		f = bO
		g = E
		h = bo
		i = aI
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 19
		goto a
	}
	goto b4
b5:
	xB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = xB
	goto b6
b7:
	m.StepsLeft = b - 1
	xD = Fn3494(m, am, a7)
	a = m.M
	b = m.StepsLeft
	xE = m.G1
	if xE == 1 {
		d = a7
		e = dZ
		f = d0
		g = E
		h = am
		i = aT
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 20
		goto a
	}
	bP = xD
	goto b8
b9:
	if bP == 0 {
		goto ih
	}
	xG = *(*int32)(unsafe.Add(a, uint32(bP+68)))
	mv = xG & 16777215
ii:
	cv = base.B2i32(mv != 2)
	goto ca
ih:
	mv = 0
	goto ii
cb:
	mw = xH
	goto cc
cd:
	xI = m.G1
	if base.B2i32(xI == 0)|base.B2i32(w == 21) != 0 {
		goto ij
	}
	cw = bP
ik:
	xL = m.G1
	xM = m.G1
	if xM != 0 {
		goto il
	}
	d1 = base.B2i32(cw != 2)
im:
	if d1 != 0 {
		goto in
	}
	mx = 1
io:
	if mx != 0 {
		goto ip
	}
	d2 = cw
iq:
	xQ = m.G1
	if xQ != 0 {
		goto ir
	}
	mz = 0
	if d2 < mz {
		hu = mz
		goto L
	}
	mA = d2 & 16777215
	xR = *(*int32)(unsafe.Add(a, _consts[27]))
	if xR <= mA {
		hu = 0
		goto L
	}
	xS = *(*int32)(unsafe.Add(a, uint32(mA<<4)+uint32(_consts[28])))
	hu = xS
L:
	mB = hu
is:
	cx = mB
	d3 = d1
	goto ce
ij:
	m.StepsLeft = b - 1
	xJ = Fn3462(m, am)
	a = m.M
	b = m.StepsLeft
	xK = m.G1
	if xK == 1 {
		d = a7
		e = bP
		f = cv
		g = E
		h = am
		i = aT
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 21
		goto a
	}
	cw = xJ
	goto ik
il:
	d1 = cv
	goto im
in:
	mx = xL
	goto io
ip:
	xN = m.G1
	if base.B2i32(xN == 0)|base.B2i32(w == 22) != 0 {
		goto it
	}
	my = cw
iu:
	d2 = my
	goto iq
it:
	m.StepsLeft = b - 1
	xO = Fn3462(m, a7)
	a = m.M
	b = m.StepsLeft
	xP = m.G1
	if xP == 1 {
		d = a7
		e = cw
		f = d1
		g = E
		h = am
		i = aT
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 22
		goto a
	}
	my = xO
	goto iu
ir:
	mB = d2
	goto is
cf:
	xU = m.G1
	if xU == 2 {
		goto iv
	}
	cy = am
	cz = cx
iw:
	x1 = m.G1
	if x1 == 2 {
		goto ix
	}
	hv = 0
iy:
	x8 = m.G1
	if cz != 0 {
		goto iz
	}
	mD = 1
iA:
	if mD != 0 {
		goto iB
	}
	d4 = cy
iC:
	yd = m.G1
	if yd == 0 {
		goto iD
	}
	hx = cz
iE:
	yf = m.G1
	if base.B2i32(yf == 0)|base.B2i32(hv == 1) != 0 {
		goto iF
	}
	mH = d4
iG:
	yi = m.G1
	if yi == 0 {
		goto iH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ys = m.G1
	if ys == 1 {
		d = a7
		e = cx
		f = d3
		g = E
		h = am
		i = aT
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 23
		goto a
	}
	hz = hy
	goto cg
iv:
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX - 8
	xY = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = *(*int32)(unsafe.Add(a, uint32(mC)))
	x0 = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	cy = xZ
	cz = x0
	goto iw
M:
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = mK
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn + 4
	yo = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mI
	*(*int32)(unsafe.Add(a, uint32(mL)+4)) = mJ
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr + 8
	hy = 0
	goto l
ix:
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 - 4
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	hv = x7
	goto iy
iz:
	mD = x8
	goto iA
iB:
	x9 = m.G1
	mE = 0
	if base.B2i32(x9 == mE)|base.B2i32(hv == mE) != 0 {
		goto iI
	}
	hw = cy
iJ:
	yc = m.G1
	if yc == 0 {
		goto iK
	}
	d4 = hw
	goto iC
iI:
	mF = 0
	m.StepsLeft = b - 1
	ya = Fn3491(m, cy, mF)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		mI = cy
		mJ = cz
		mK = mF
		goto M
	}
	hw = ya
	goto iJ
iK:
	hy = hw
	goto l
iD:
	ye = *(*int32)(unsafe.Add(a, uint32(cz+68)))
	hx = ye & 16777215
	goto iE
iF:
	m.StepsLeft = b - 1
	yg = Fn3491(m, d4, hx)
	a = m.M
	b = m.StepsLeft
	mG = 1
	yh = m.G1
	if yh == mG {
		mI = d4
		mJ = hx
		mK = mG
		goto M
	}
	mH = yg
	goto iG
iH:
	hy = mH
	goto l
ch:
	mM = yt
	goto ci
cj:
	yu = m.G1
	if base.B2i32(yu == 0)|base.B2i32(w == 24) != 0 {
		goto iL
	}
	mS = am
iM:
	bQ = mS
	goto ck
iL:
	hA = 0
	yv = m.G1
	if yv == 2 {
		goto iN
	}
	d5 = hA
	hC = 1
	mN = hA
iO:
	yD = m.G1
	if yD == 2 {
		goto iP
	}
	mO = hA
iQ:
	yK = m.G1
	if yK == 0 {
		goto iR
	}
	hD = mN
iS:
	yM = m.G1
	mP = 0
	if base.B2i32(yM == mP)|base.B2i32(mO == mP) != 0 {
		goto iT
	}
	mQ = d5
iU:
	yP = m.G1
	if yP == 0 {
		goto iV
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	yZ = m.G1
	if yZ == 1 {
		d = hz
		e = cx
		f = d3
		g = E
		h = am
		i = aT
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 24
		goto a
	}
	mS = mR
	goto iM
iN:
	yw = m.G2
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(yw))) = yy - 12
	yz = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(yz)))
	yA = *(*int32)(unsafe.Add(a, uint32(hB)))
	yB = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	yC = *(*int32)(unsafe.Add(a, uint32(hB)+8))
	d5 = yA
	hC = yB
	mN = yC
	goto iO
iW:
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = 0
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU + 4
	yV = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = d5
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = hC
	*(*int32)(unsafe.Add(a, uint32(hE)+8)) = hD
	yW = m.G2
	yX = m.G2
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(yW))) = yY + 12
	mR = 0
	goto N
iP:
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG - 4
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	mO = yJ
	goto iQ
iR:
	yL = *(*int32)(unsafe.Add(a, _consts[12]))
	hD = yL
	goto iS
iT:
	m.StepsLeft = b - 1
	yN = Fn7442(m, hD, d5, hC, 2)
	a = m.M
	b = m.StepsLeft
	yO = m.G1
	if yO == 1 {
		goto iW
	}
	mQ = yN
	goto iU
iV:
	mR = mQ
	goto N
cl:
	mT = bQ + 16
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if y1&32 != 0 {
		goto iX
	}
	hF = mT
iY:
	mU = bQ + 12
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	oM = mU
	bY = mV
	ab = hF + mV
	bZ = bQ
	iI = aT
	a0 = hF
	bt = B
	goto dr
iX:
	y2 = *(*int32)(unsafe.Add(a, uint32(mT)))
	hF = y2
	goto iY
cn:
	m.StepsLeft = b - 1
	y4 = Fn4088(m)
	a = m.M
	b = m.StepsLeft
	y5 = m.G1
	if y5 == 1 {
		d = d6
		e = hG
		f = aU
		g = E
		h = bR
		i = d7
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 25
		goto a
	}
	d8 = y4
	goto co
cp:
	if bR != 0 {
		hL = d6
		hM = d8
		H = bR
		goto ct
	}
	mW = 12
	mX = *(*int32)(unsafe.Add(a, uint32(d8+mW)))
	y7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y8 = *(*int32)(unsafe.Add(a, uint32(y7+mW)))
	d9 = mX + y8 + 1
	hH = mX
	goto cq
cr:
	ea = 0
	za = m.G1
	if za == 2 {
		goto iZ
	}
	ec = ea
	hI = d9
	mY = ea
	mZ = ea
i0:
	zj = m.G1
	if zj == 2 {
		goto i1
	}
	m0 = ea
i2:
	zq = m.G1
	if zq == 0 {
		goto i3
	}
	hJ = mY
	hK = mZ
i4:
	zt = m.G1
	m1 = 0
	if base.B2i32(zt == m1)|base.B2i32(m0 == m1) != 0 {
		goto i5
	}
	m2 = ec
i6:
	zw = m.G1
	if zw == 0 {
		goto i7
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	zG = m.G1
	if zG == 1 {
		d = d9
		e = hH
		f = aU
		g = E
		h = bR
		i = d7
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 26
		goto a
	}
	m4 = m3
	goto cs
iZ:
	zb = m.G2
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = zd - 16
	ze = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ze)))
	zf = *(*int32)(unsafe.Add(a, uint32(eb)))
	zg = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	zh = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	zi = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = zf
	hI = zg
	mY = zi
	mZ = zh
	goto i0
i8:
	zx = m.G2
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = 0
	zz = m.G2
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = zB + 4
	zC = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ec
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = hI
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = hK
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = hJ
	zD = m.G2
	zE = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = zF + 16
	m3 = 0
	goto O
i1:
	zk = m.G2
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = zm - 4
	zn = m.G2
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	m0 = zp
	goto i2
i3:
	zr = *(*int32)(unsafe.Add(a, _consts[31]))
	zs = *(*int32)(unsafe.Add(a, _consts[12]))
	hJ = zs
	hK = zr
	goto i4
i5:
	m.StepsLeft = b - 1
	zu = Fn7417(m, hJ, ec, hI, hK)
	a = m.M
	b = m.StepsLeft
	zv = m.G1
	if zv == 1 {
		goto i8
	}
	m2 = zu
	goto i6
i7:
	m3 = m2
	goto O
cu:
	zI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = zI
	goto cv
cw:
	m.StepsLeft = b - 1
	zK = Fn4088(m)
	a = m.M
	b = m.StepsLeft
	zL = m.G1
	if zL == 1 {
		d = hL
		e = hM
		f = aU
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 27
		goto a
	}
	aV = zK
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	zN = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ee = base.B2i32(zN != 1)
	goto cz
cA:
	if ee != 0 {
		cB = ee
		goto v
	}
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(D+71))))
	m5 = zP & 1
	if m5 != 0 {
		cB = m5
		goto v
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	cA = zQ & 3145728
	goto cB
cC:
	m6 = zR
	goto cD
cE:
	zS = m.G1
	if base.B2i32(zS == 0)|base.B2i32(w == 28) != 0 {
		goto i9
	}
	nl = cA
ja:
	ek = nl
	goto cF
i9:
	ef = 0
	zT = m.G1
	if zT == 2 {
		goto jb
	}
	aW = aV
	m7 = ef
	m8 = ef
	hN = ef
jc:
	z2 = m.G1
	if z2 == 2 {
		goto jd
	}
	hO = ef
je:
	z9 = m.G1
	if z9 == 0 {
		goto jf
	}
	eh = m7
	hP = m8
jg:
	Ab = m.G1
	if eh != 0 {
		goto jh
	}
	nb = 1
ji:
	hQ = 0
	Ac = m.G1
	if base.B2i32(Ac == hQ)|base.B2i32(hO == hQ) != 0 {
		goto jj
	}
	nc = hQ
jk:
	if nc != 0 {
		goto jl
	}
	hR = hP
jm:
	Af = m.G1
	if Af == 0 {
		goto jn
	}
	ei = eh
	hS = hR
	hT = hN
jo:
	Ak = m.G1
	if base.B2i32(Ak == 0)|base.B2i32(hO == 1) != 0 {
		goto jp
	}
	hU = ei
jq:
	An = m.G1
	if An == 0 {
		goto jr
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Ay = m.G1
	if Ay == 1 {
		d = aV
		e = cA
		f = aU
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 28
		goto a
	}
	nl = nk
	goto ja
jb:
	zU = m.G2
	zV = m.G2
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = zW - 16
	zX = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(zX)))
	zY = *(*int32)(unsafe.Add(a, uint32(eg)))
	zZ = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	z0 = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	z1 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	aW = zY
	m7 = z1
	m8 = zZ
	hN = z0
	goto jc
Q:
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = nj
	Ar = m.G2
	As = m.G2
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = At + 4
	Au = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aW
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ng
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = nh
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = ni
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax + 16
	nk = 0
	goto P
jd:
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 - 4
	z6 = m.G2
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	hO = z8
	goto je
jf:
	Aa = *(*int32)(unsafe.Add(a, uint32(aW)))
	m9 = 127
	na = int32(uint32(Aa)>>22) & m9
	eh = base.B2i32(na != m9)
	hP = na
	goto jg
jh:
	nb = Ab
	goto ji
jj:
	nc = nb
	goto jk
jl:
	m.StepsLeft = b - 1
	Ad = Fn3462(m, aW)
	a = m.M
	b = m.StepsLeft
	Ae = m.G1
	if Ae == 1 {
		ng = eh
		nh = hP
		ni = hN
		nj = 0
		goto Q
	}
	hR = Ad
	goto jm
jn:
	nd = aW + 16
	m.StepsLeft = b - 1
	Ag = Fn3469(m, hR)
	a = m.M
	b = m.StepsLeft
	Ah = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if Ai&32 != 0 {
		goto js
	}
	ne = nd
jt:
	ei = ne
	hS = Ag
	hT = Ah
	goto jo
js:
	Aj = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = Aj
	goto jt
jp:
	m.StepsLeft = b - 1
	Al = Fn7430(m, ei, hT, hS)
	a = m.M
	b = m.StepsLeft
	nf = 1
	Am = m.G1
	if Am == nf {
		ng = ei
		nh = hS
		ni = hT
		nj = nf
		goto Q
	}
	hU = Al
	goto jq
jr:
	Ao = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = Ao&-3145729 | hU
	nk = hU
	goto P
cG:
	nm = base.B2i32(ek == 1048576)
	if ek == 1048576 {
		X = aV
		h4 = nm
		goto cO
	}
	nn = nm
	goto cH
cI:
	bS = 0
	AB = m.G1
	if AB == 2 {
		goto ju
	}
	bp = aV
	no = bS
	np = bS
	nq = bS
	el = bS
	hV = bS
jv:
	AM = m.G1
	if AM == 2 {
		goto jw
	}
	cC = bS
jx:
	AT = m.G1
	if AT == 0 {
		goto jy
	}
	em = no
	en = np
	hX = nq
jz:
	AW = m.G1
	ns = 0
	if base.B2i32(AW == ns)|base.B2i32(cC == ns) != 0 {
		goto jA
	}
	aX = em
jB:
	AZ = m.G1
	if AZ == 0 {
		goto jC
	}
	hY = en
jD:
	A0 = m.G1
	if base.B2i32(A0 == 0)|base.B2i32(cC == 1) != 0 {
		goto jE
	}
	cD = el
jF:
	A3 = m.G1
	A4 = m.G1
	if A4 != 0 {
		goto jG
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	nv = 127
	nw = int32(uint32(A5)>>22) & nv
	eo = nw
	nx = base.B2i32(nw != nv)
jH:
	if nx != 0 {
		goto jI
	}
	ny = 1
jJ:
	if ny != 0 {
		goto jK
	}
	hZ = eo
jL:
	A9 = m.G1
	if base.B2i32(A9 == 0)|base.B2i32(cC == 3) != 0 {
		goto jM
	}
jN:
	Bb = m.G1
	if Bb == 0 {
		goto jO
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Bn = m.G1
	if Bn == 1 {
		d = aV
		e = cB
		f = aU
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 29
		goto a
	}
	cE = nA
	goto cJ
ju:
	AC = m.G2
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = AE - 24
	AF = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(AF)))
	AG = *(*int32)(unsafe.Add(a, uint32(bT)))
	AH = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	AI = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	AJ = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	AK = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	AL = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bp = AG
	no = AL
	np = AH
	nq = AI
	el = AJ
	hV = AK
	goto jv
f:
	Be = m.G2
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	*(*int32)(unsafe.Add(a, uint32(Bf))) = es
	Bg = m.G2
	Bh = m.G2
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	*(*int32)(unsafe.Add(a, uint32(Bg))) = Bi + 4
	Bj = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(Bj)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bp
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = hX
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = er
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = hV
	Bk = m.G2
	Bl = m.G2
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(Bk))) = Bm + 24
	nA = 0
	goto R
jw:
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP - 4
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	cC = AS
	goto jx
jy:
	AU = m.G0
	hW = AU - 16
	m.G0 = hW
	m.StepsLeft = b - 1
	AV = Fn5948(m, bp)
	a = m.M
	b = m.StepsLeft
	nr = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hW)+12)) = nr
	em = AV
	en = nr
	hX = hW
	goto jz
jA:
	m.StepsLeft = b - 1
	AX = Fn4356(m, en, em, 8197, 24)
	a = m.M
	b = m.StepsLeft
	AY = m.G1
	if AY == 1 {
		ep = em
		eq = en
		er = el
		es = 0
		goto f
	}
	aX = AX
	goto jB
jC:
	*(*int32)(unsafe.Add(a, uint32(aX+20))) = 0
	nt = aX + 12
	*(*int64)(unsafe.Add(a, uint32(nt))) = 0
	hY = nt
	goto jD
jE:
	m.StepsLeft = b - 1
	A1 = Fn7420(m, aX, bp)
	a = m.M
	b = m.StepsLeft
	nu = 1
	A2 = m.G1
	if A2 == nu {
		ep = aX
		eq = hY
		er = el
		es = nu
		goto f
	}
	cD = A1
	goto jF
jG:
	eo = hY
	nx = hV
	goto jH
jI:
	ny = A3
	goto jJ
jK:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(cC == 2) != 0 {
		goto jP
	}
	nz = eo
jQ:
	hZ = nz
	goto jL
jP:
	m.StepsLeft = b - 1
	A7 = Fn3462(m, bp)
	a = m.M
	b = m.StepsLeft
	A8 = m.G1
	if A8 == 1 {
		ep = aX
		eq = eo
		er = cD
		es = 2
		goto f
	}
	nz = A7
	goto jQ
jM:
	m.StepsLeft = b - 1
	Fn3489(m, cD, hZ)
	a = m.M
	b = m.StepsLeft
	Ba = m.G1
	if Ba == 1 {
		ep = aX
		eq = hZ
		er = cD
		es = 3
		goto f
	}
	goto jN
jO:
	Bc = *(*int32)(unsafe.Add(a, uint32(bp)))
	Bd = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = Bc&3145728 | Bd&-3145729
	m.G0 = hX + 16
	nA = cD
	goto R
cK:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cE
	goto cL
cM:
	Bq = m.G1
	if Bq == 2 {
		goto jR
	}
	cF = cE
	cG = D
jS:
	Bx = m.G1
	if Bx == 2 {
		goto jT
	}
	h0 = 0
jU:
	BE = m.G1
	if cG != 0 {
		goto jV
	}
	nC = 1
jW:
	if nC != 0 {
		goto jX
	}
	et = cF
jY:
	BJ = m.G1
	if BJ == 0 {
		goto jZ
	}
	h2 = cG
j0:
	BL = m.G1
	if base.B2i32(BL == 0)|base.B2i32(h0 == 1) != 0 {
		goto j1
	}
	nG = et
j2:
	BO = m.G1
	if BO == 0 {
		goto j3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	BY = m.G1
	if BY == 1 {
		d = cE
		e = cB
		f = aU
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 30
		goto a
	}
	nL = h3
	goto cN
jR:
	Br = m.G2
	Bs = m.G2
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)))
	*(*int32)(unsafe.Add(a, uint32(Br))) = Bt - 8
	Bu = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(Bu)))
	Bv = *(*int32)(unsafe.Add(a, uint32(nB)))
	Bw = *(*int32)(unsafe.Add(a, uint32(nB)+4))
	cF = Bv
	cG = Bw
	goto jS
S:
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BQ))) = nJ
	BR = m.G2
	BS = m.G2
	BT = *(*int32)(unsafe.Add(a, uint32(BS)))
	*(*int32)(unsafe.Add(a, uint32(BR))) = BT + 4
	BU = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(BU)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nH
	*(*int32)(unsafe.Add(a, uint32(nK)+4)) = nI
	BV = m.G2
	BW = m.G2
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	*(*int32)(unsafe.Add(a, uint32(BV))) = BX + 8
	h3 = 0
	goto m
jT:
	By = m.G2
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(By))) = BA - 4
	BB = m.G2
	BC = *(*int32)(unsafe.Add(a, uint32(BB)))
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	h0 = BD
	goto jU
jV:
	nC = BE
	goto jW
jX:
	BF = m.G1
	nD = 0
	if base.B2i32(BF == nD)|base.B2i32(h0 == nD) != 0 {
		goto j4
	}
	h1 = cF
j5:
	BI = m.G1
	if BI == 0 {
		goto j6
	}
	et = h1
	goto jY
j4:
	nE = 0
	m.StepsLeft = b - 1
	BG = Fn3491(m, cF, nE)
	a = m.M
	b = m.StepsLeft
	BH = m.G1
	if BH == 1 {
		nH = cF
		nI = cG
		nJ = nE
		goto S
	}
	h1 = BG
	goto j5
j6:
	h3 = h1
	goto m
jZ:
	BK = *(*int32)(unsafe.Add(a, uint32(cG+68)))
	h2 = BK & 16777215
	goto j0
j1:
	m.StepsLeft = b - 1
	BM = Fn3491(m, et, h2)
	a = m.M
	b = m.StepsLeft
	nF = 1
	BN = m.G1
	if BN == nF {
		nH = et
		nI = h2
		nJ = nF
		goto S
	}
	nG = BM
	goto j2
j3:
	h3 = nG
	goto m
cP:
	eu = 0
	B0 = m.G1
	if B0 == 2 {
		goto j7
	}
	at = H
	nM = eu
	nN = eu
j8:
	B8 = m.G1
	if B8 == 2 {
		goto j9
	}
	nO = eu
ka:
	Cf = m.G1
	if Cf == 0 {
		goto kb
	}
	ev = nM
	h6 = nN
	nQ = eu
kc:
	Cg = m.G1
	if Cg == 0 {
		goto kd
	}
	h7 = ev
	ew = h6
ke:
	Ch = m.G1
	if ew != 0 {
		goto kf
	}
	nT = 1
kg:
	h8 = 0
	Ci = m.G1
	if base.B2i32(Ci == h8)|base.B2i32(nO == h8) != 0 {
		goto kh
	}
	nU = h8
ki:
	if nU != 0 {
		goto kj
	}
	h9 = h7
kk:
	Cl = m.G1
	if Cl == 0 {
		goto kl
	}
	nV = h9
	nW = ew
km:
	bV = nV
	ia = nW
kn:
	Cp = m.G1
	if Cp == 0 {
		goto ko
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	CD = m.G1
	if CD == 1 {
		d = X
		e = h4
		f = aU
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 31
		goto a
	}
	aY = cH
	goto cQ
j7:
	B1 = m.G2
	B2 = m.G2
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)))
	*(*int32)(unsafe.Add(a, uint32(B1))) = B3 - 12
	B4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	B5 = *(*int32)(unsafe.Add(a, uint32(h5)))
	B6 = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	B7 = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	at = B5
	nM = B6
	nN = B7
	goto j8
kp:
	Cu = m.G2
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)))
	*(*int32)(unsafe.Add(a, uint32(Cv))) = 0
	Cw = m.G2
	Cx = m.G2
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = Cy + 4
	Cz = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = at
	*(*int32)(unsafe.Add(a, uint32(ic)+4)) = h7
	*(*int32)(unsafe.Add(a, uint32(ic)+8)) = ew
	CA = m.G2
	CB = m.G2
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	*(*int32)(unsafe.Add(a, uint32(CA))) = CC + 12
	cH = 0
	goto c
j9:
	B9 = m.G2
	Ca = m.G2
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	*(*int32)(unsafe.Add(a, uint32(B9))) = Cb - 4
	Cc = m.G2
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	nO = Ce
	goto ka
kb:
	nP = *(*int32)(unsafe.Add(a, uint32(at)))
	ev = nP
	h6 = -17
	nQ = base.B2i32(uint32(nP&532676608) < 12582912)
	goto kc
kd:
	if nQ != 0 {
		bV = ev
		ia = h6
		goto kn
	}
	nR = 127
	nS = int32(uint32(ev)>>22) & nR
	h7 = nS
	ew = base.B2i32(nS != nR)
	goto ke
kf:
	nT = Ch
	goto kg
kh:
	nU = nT
	goto ki
kj:
	m.StepsLeft = b - 1
	Cj = Fn3462(m, at)
	a = m.M
	b = m.StepsLeft
	Ck = m.G1
	if Ck == 1 {
		goto kp
	}
	h9 = Cj
	goto kk
kl:
	m.StepsLeft = b - 1
	Cm = Fn3469(m, h9)
	a = m.M
	b = m.StepsLeft
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm+12)))
	Co = *(*int32)(unsafe.Add(a, uint32(at)))
	nV = Co
	nW = -16 - Cn
	goto km
ko:
	if bV&8192 == 0 {
		goto kq
	}
	if bV&1073745920 != 0 {
		goto kr
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(at+20)))
	cH = Ct
	goto c
kq:
	if at == 0 {
		goto g
	}
	if at&3 != 0 {
		goto g
	}
	if bV&31 != 26 {
		goto g
	}
	if bV&118810 == 53274 {
		goto g
	}
	if bV&131072 != 0 {
		goto ks
	}
	nX = 1610612736
kt:
	ib = nX
ku:
	nY = 66584576
	if ib&nY != nY {
		goto kv
	}
	m.StepsLeft = b - 1
	Cr = Fn4352(m, at)
	a = m.M
	b = m.StepsLeft
	cH = Cr + ia
	goto c
g:
	Cq = *(*int32)(unsafe.Add(a, uint32(at+8)))
	ib = Cq
	goto ku
ks:
	nX = 1879048193
	goto kt
kv:
	cH = ia + (int32(uint32(ib)>>17)&508 + 12)
	goto c
kr:
	Cs = *(*int32)(unsafe.Add(a, uint32(at+12)))
	cH = Cs
	goto c
cR:
	cI = aU
	goto cS
cT:
	nZ = CE
	goto cU
cV:
	id = 0
	CH = m.G1
	if CH == 2 {
		goto kw
	}
	cJ = U
	ey = X
	ie = id
	ez = id
kx:
	CQ = m.G1
	if CQ == 2 {
		goto ky
	}
	eA = id
kz:
	CX = m.G1
	n0 = 0
	if base.B2i32(CX == n0)|base.B2i32(eA == n0) != 0 {
		goto kA
	}
	eB = ie
kB:
	C0 = m.G1
	if base.B2i32(C0 == 0)|base.B2i32(eA == 1) != 0 {
		goto kC
	}
	ig = ez
kD:
	C3 = m.G1
	if base.B2i32(C3 == 0)|base.B2i32(eA == 2) != 0 {
		goto kE
	}
	n2 = cJ
kF:
	C6 = m.G1
	if C6 == 0 {
		goto kG
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Dg = m.G1
	if Dg == 1 {
		d = X
		e = aY
		f = cI
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 32
		goto a
	}
	eD = n3
	goto cW
kw:
	CI = m.G2
	CJ = m.G2
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	*(*int32)(unsafe.Add(a, uint32(CI))) = CK - 16
	CL = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(CL)))
	CM = *(*int32)(unsafe.Add(a, uint32(ex)))
	CN = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	CO = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	CP = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	cJ = CM
	ey = CP
	ie = CN
	ez = CO
	goto kx
n:
	C7 = m.G2
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)))
	*(*int32)(unsafe.Add(a, uint32(C8))) = ij
	C9 = m.G2
	Da = m.G2
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	*(*int32)(unsafe.Add(a, uint32(C9))) = Db + 4
	Dc = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(Dc)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cJ
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = ih
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = ii
	Dd = m.G2
	De = m.G2
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	*(*int32)(unsafe.Add(a, uint32(Dd))) = Df + 16
	n3 = 0
	goto T
ky:
	CR = m.G2
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(CR))) = CT - 4
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	eA = CW
	goto kz
kA:
	m.StepsLeft = b - 1
	CY = Fn3462(m, cJ)
	a = m.M
	b = m.StepsLeft
	CZ = m.G1
	if CZ == 1 {
		ih = ie
		ii = ez
		ij = 0
		goto n
	}
	eB = CY
	goto kB
kC:
	m.StepsLeft = b - 1
	C1 = Fn3462(m, ey)
	a = m.M
	b = m.StepsLeft
	n1 = 1
	C2 = m.G1
	if C2 == n1 {
		ih = eB
		ii = ez
		ij = n1
		goto n
	}
	ig = C1
	goto kD
kE:
	m.StepsLeft = b - 1
	C4 = Fn3495(m, cJ, ey, eB, ig)
	a = m.M
	b = m.StepsLeft
	C5 = m.G1
	if C5 == 1 {
		ih = eB
		ii = ig
		ij = 2
		goto n
	}
	n2 = C4
	goto kF
kG:
	n3 = n2
	goto T
cX:
	n4 = base.B2i32(eD == 0)
	if eD == 0 {
		eT = X
		eU = aY
		eV = n4
		eW = E
		eX = H
		cR = U
		eY = F
		eZ = D
		e0 = B
		goto dJ
	}
	ik = n4
	goto cY
cZ:
	m.StepsLeft = b - 1
	Dj = Fn3494(m, U, X)
	a = m.M
	b = m.StepsLeft
	Dk = m.G1
	if Dk == 1 {
		d = X
		e = aY
		f = ik
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = B
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 33
		goto a
	}
	bq = Dj
	goto c0
c1:
	if bq == 0 {
		goto kH
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(bq+68)))
	n5 = Dm & 16777215
kI:
	cK = base.B2i32(n5 != 2)
	goto c2
kH:
	n5 = 0
	goto kI
c3:
	n6 = Dn
	goto c4
c5:
	Do = m.G1
	if base.B2i32(Do == 0)|base.B2i32(w == 34) != 0 {
		goto kJ
	}
	cL = U
kK:
	Dr = m.G1
	Ds = m.G1
	if Ds != 0 {
		goto kL
	}
	eE = base.B2i32(cL != 2)
kM:
	if eE != 0 {
		goto kN
	}
	n7 = 1
kO:
	if n7 != 0 {
		goto kP
	}
	eF = cL
kQ:
	Dw = m.G1
	if Dw != 0 {
		goto kR
	}
	n9 = 0
	if eF < n9 {
		il = n9
		goto U
	}
	oa = eF & 16777215
	Dx = *(*int32)(unsafe.Add(a, _consts[27]))
	if Dx <= oa {
		il = 0
		goto U
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(oa<<4)+uint32(_consts[28])))
	il = Dy
U:
	ob = il
kS:
	oc = eE
	eG = eF
	br = ob
	goto c6
kJ:
	m.StepsLeft = b - 1
	Dp = Fn3462(m, U)
	a = m.M
	b = m.StepsLeft
	Dq = m.G1
	if Dq == 1 {
		d = X
		e = aY
		f = cK
		g = E
		h = H
		i = U
		j = F
		k = D
		l = C
		n = c
		o = bq
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 34
		goto a
	}
	cL = Dp
	goto kK
kL:
	eE = cK
	goto kM
kN:
	n7 = Dr
	goto kO
kP:
	Dt = m.G1
	if base.B2i32(Dt == 0)|base.B2i32(w == 35) != 0 {
		goto kT
	}
	n8 = cL
kU:
	eF = n8
	goto kQ
kT:
	m.StepsLeft = b - 1
	Du = Fn3462(m, X)
	a = m.M
	b = m.StepsLeft
	Dv = m.G1
	if Dv == 1 {
		d = X
		e = aY
		f = eE
		g = E
		h = H
		i = cL
		j = F
		k = D
		l = C
		n = c
		o = bq
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 35
		goto a
	}
	n8 = Du
	goto kU
kR:
	ob = bq
	goto kS
c7:
	od = base.B2i32(D == br)
	if D == br {
		bW = X
		is = od
		it = eG
		bs = br
		goto w
	}
	im = od
	goto c8
c9:
	DB = m.G1
	if DB == 2 {
		goto kV
	}
	eH = X
	io = D
	ip = br
kW:
	DJ = m.G1
	DK = m.G1
	if DK == 2 {
		goto kX
	}
	oe = 0
kY:
	if base.B2i32(DJ == 0)|base.B2i32(oe == 0) != 0 {
		goto kZ
	}
	og = eH
k0:
	DT = m.G1
	if DT == 0 {
		goto k1
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	D3 = m.G1
	if D3 == 1 {
		d = X
		e = aY
		f = im
		g = E
		h = H
		i = eG
		j = F
		k = D
		l = C
		n = c
		o = br
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 36
		goto a
	}
	ir = oh
	goto da
kV:
	DC = m.G2
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = DE - 12
	DF = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(DF)))
	DG = *(*int32)(unsafe.Add(a, uint32(in)))
	DH = *(*int32)(unsafe.Add(a, uint32(in)+4))
	DI = *(*int32)(unsafe.Add(a, uint32(in)+8))
	eH = DG
	io = DH
	ip = DI
	goto kW
k2:
	DU = m.G2
	DV = *(*int32)(unsafe.Add(a, uint32(DU)))
	*(*int32)(unsafe.Add(a, uint32(DV))) = of
	DW = m.G2
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DW))) = DY + 4
	DZ = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(DZ)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = eH
	*(*int32)(unsafe.Add(a, uint32(iq)+4)) = io
	*(*int32)(unsafe.Add(a, uint32(iq)+8)) = ip
	D0 = m.G2
	D1 = m.G2
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	*(*int32)(unsafe.Add(a, uint32(D0))) = D2 + 12
	oh = 0
	goto V
kX:
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN - 4
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	oe = DQ
	goto kY
kZ:
	of = 0
	m.StepsLeft = b - 1
	DR = Fn7446(m, eH, io, ip, of, 2)
	a = m.M
	b = m.StepsLeft
	DS = m.G1
	if DS == 1 {
		goto k2
	}
	og = DR
	goto k0
k1:
	oh = og
	goto V
db:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ir
	goto dc
dd:
	oi = bW + 16
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+1)))
	if D6&32 != 0 {
		goto k3
	}
	oj = oi
k4:
	iu = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	ok = aY
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = ok << 1
	D8 = base.B2i32(uint32(eI) < uint32(iu))
	if uint32(eI) < uint32(iu) {
		ok = eI
		goto k5
	}
	aZ = iu
	eJ = eI
	iv = D8
	bX = oj
	goto de
k3:
	D7 = *(*int32)(unsafe.Add(a, uint32(oi)))
	oj = D7
	goto k4
df:
	m.StepsLeft = b - 1
	Ea = Fn7418(m, H, eJ)
	a = m.M
	b = m.StepsLeft
	Eb = m.G1
	if Eb == 1 {
		d = aZ
		e = eJ
		f = iv
		g = E
		h = H
		i = bX
		j = F
		k = D
		l = C
		n = c
		o = bs
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 37
		goto a
	}
	ol = Ea
	goto dg
dh:
	om = H + 16
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if Ed&32 != 0 {
		goto k6
	}
	iw = om
k7:
	if aZ == 0 {
		goto W
	}
	if aZ == 0 {
		goto W
	}
	base.MemoryCopy(m, iw, bX, aZ)
W:
	on = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = on
	Ef = *(*int32)(unsafe.Add(a, uint32(on)))
	cM = iw
	ix = Ef
	goto di
k6:
	Ee = *(*int32)(unsafe.Add(a, uint32(om)))
	iw = Ee
	goto k7
dj:
	Eh = m.G1
	if Eh == 2 {
		goto k8
	}
	cN = H
	cO = bs
k9:
	Eo = m.G1
	if Eo == 2 {
		goto la
	}
	iy = 0
lb:
	Ev = m.G1
	if cO != 0 {
		goto lc
	}
	op = 1
ld:
	if op != 0 {
		goto le
	}
	eK = cN
lf:
	EA = m.G1
	if EA == 0 {
		goto lg
	}
	iA = cO
lh:
	EC = m.G1
	if base.B2i32(EC == 0)|base.B2i32(iy == 1) != 0 {
		goto li
	}
	ot = eK
lj:
	EF = m.G1
	if EF == 0 {
		goto lk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	EP = m.G1
	if EP == 1 {
		d = aZ
		e = cM
		f = ix
		g = E
		h = H
		i = bX
		j = F
		k = D
		l = C
		n = c
		o = bs
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 38
		goto a
	}
	iC = iB
	goto dk
k8:
	Ei = m.G2
	Ej = m.G2
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)))
	*(*int32)(unsafe.Add(a, uint32(Ei))) = Ek - 8
	El = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(El)))
	Em = *(*int32)(unsafe.Add(a, uint32(oo)))
	En = *(*int32)(unsafe.Add(a, uint32(oo)+4))
	cN = Em
	cO = En
	goto k9
X:
	EG = m.G2
	EH = *(*int32)(unsafe.Add(a, uint32(EG)))
	*(*int32)(unsafe.Add(a, uint32(EH))) = ow
	EI = m.G2
	EJ = m.G2
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	*(*int32)(unsafe.Add(a, uint32(EI))) = EK + 4
	EL = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(EL)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = ou
	*(*int32)(unsafe.Add(a, uint32(ox)+4)) = ov
	EM = m.G2
	EN = m.G2
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(EM))) = EO + 8
	iB = 0
	goto o
la:
	Ep = m.G2
	Eq = m.G2
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	*(*int32)(unsafe.Add(a, uint32(Ep))) = Er - 4
	Es = m.G2
	Et = *(*int32)(unsafe.Add(a, uint32(Es)))
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	iy = Eu
	goto lb
lc:
	op = Ev
	goto ld
le:
	Ew = m.G1
	oq = 0
	if base.B2i32(Ew == oq)|base.B2i32(iy == oq) != 0 {
		goto ll
	}
	iz = cN
lm:
	Ez = m.G1
	if Ez == 0 {
		goto ln
	}
	eK = iz
	goto lf
ll:
	or = 0
	m.StepsLeft = b - 1
	Ex = Fn3491(m, cN, or)
	a = m.M
	b = m.StepsLeft
	Ey = m.G1
	if Ey == 1 {
		ou = cN
		ov = cO
		ow = or
		goto X
	}
	iz = Ex
	goto lm
ln:
	iB = iz
	goto o
lg:
	EB = *(*int32)(unsafe.Add(a, uint32(cO+68)))
	iA = EB & 16777215
	goto lh
li:
	m.StepsLeft = b - 1
	ED = Fn3491(m, eK, iA)
	a = m.M
	b = m.StepsLeft
	os = 1
	EE = m.G1
	if EE == os {
		ou = eK
		ov = iA
		ow = os
		goto X
	}
	ot = ED
	goto lj
lk:
	iB = ot
	goto o
dl:
	oy = EQ
	goto dm
dn:
	ER = m.G1
	if base.B2i32(ER == 0)|base.B2i32(w == 39) != 0 {
		goto lo
	}
	oE = H
lp:
	cP = oE
	goto do
lo:
	iD = 0
	ES = m.G1
	if ES == 2 {
		goto lq
	}
	eL = iD
	iF = 1
	oz = iD
lr:
	E0 = m.G1
	if E0 == 2 {
		goto ls
	}
	oA = iD
lt:
	E7 = m.G1
	if E7 == 0 {
		goto lu
	}
	iG = oz
lv:
	E9 = m.G1
	oB = 0
	if base.B2i32(E9 == oB)|base.B2i32(oA == oB) != 0 {
		goto lw
	}
	oC = eL
lx:
	Fc = m.G1
	if Fc == 0 {
		goto ly
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fm = m.G1
	if Fm == 1 {
		d = aZ
		e = cM
		f = iC
		g = E
		h = H
		i = bX
		j = F
		k = D
		l = C
		n = c
		o = bs
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 39
		goto a
	}
	oE = oD
	goto lp
lq:
	ET = m.G2
	EU = m.G2
	EV = *(*int32)(unsafe.Add(a, uint32(EU)))
	*(*int32)(unsafe.Add(a, uint32(ET))) = EV - 12
	EW = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(EW)))
	EX = *(*int32)(unsafe.Add(a, uint32(iE)))
	EY = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	EZ = *(*int32)(unsafe.Add(a, uint32(iE)+8))
	eL = EX
	iF = EY
	oz = EZ
	goto lr
lz:
	Fd = m.G2
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	*(*int32)(unsafe.Add(a, uint32(Fe))) = 0
	Ff = m.G2
	Fg = m.G2
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	*(*int32)(unsafe.Add(a, uint32(Ff))) = Fh + 4
	Fi = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = eL
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = iF
	*(*int32)(unsafe.Add(a, uint32(iH)+8)) = iG
	Fj = m.G2
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	*(*int32)(unsafe.Add(a, uint32(Fj))) = Fl + 12
	oD = 0
	goto Y
ls:
	E1 = m.G2
	E2 = m.G2
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)))
	*(*int32)(unsafe.Add(a, uint32(E1))) = E3 - 4
	E4 = m.G2
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)))
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	oA = E6
	goto lt
lu:
	E8 = *(*int32)(unsafe.Add(a, _consts[12]))
	iG = E8
	goto lv
lw:
	m.StepsLeft = b - 1
	Fa = Fn7442(m, iG, eL, iF, 2)
	a = m.M
	b = m.StepsLeft
	Fb = m.G1
	if Fb == 1 {
		goto lz
	}
	oC = Fa
	goto lx
ly:
	oD = oC
	goto Y
dp:
	oF = cP + 16
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+1)))
	if Fo&32 != 0 {
		goto lA
	}
	oG = oF
lB:
	oH = cP + 12
	Fq = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = oH
	oJ = Fq
	oK = aZ + cM
	oL = oG
	goto dq
lA:
	Fp = *(*int32)(unsafe.Add(a, uint32(oF)))
	oG = Fp
	goto lB
ds:
	if uint32(ab) <= uint32(a0) {
		cQ = a0
		goto Z
	}
	eM = a0
lC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if Fs != 47 {
		cQ = eM
		goto Z
	}
	oN = eM + 1
	if oN != ab {
		eM = oN
		goto lC
	}
	cQ = ab
Z:
	oO = base.B2i32(uint32(cQ) < uint32(ab))
	if oO != 0 {
		oP = oO
		oQ = cQ
		goto dt
	}
	ar = C
	aJ = bY
	c0 = ab
	by = E
	J = bZ
	b3 = iI
	aw = cQ
	ax = a0
	aK = C
	aL = bt
	aM = A
	aN = z
	aO = y
	goto d
dv:
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	iK = base.B2i32(Fu != 47)
	goto dw
dx:
	if iK != 0 {
		eQ = 1
		goto dy
	}
	eO = a8 + 1
	oS = eN
lD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = base.B2i32(uint32(eO) < uint32(ab))
	if oT == 0 {
		goto lE
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	iL = eO + 1
	Fw = base.B2i32(eP == 47)
	if eP == 47 {
		eO = iL
		oS = eP
		goto lD
	}
	oX = iL
	eR = Fw
	eS = eP
	b0 = iL - 1
	goto dF
lE:
	ar = C
	aJ = bY
	c0 = ab
	by = oT
	J = bZ
	b3 = oS
	aw = a8
	ax = a0
	aK = C
	aL = bt
	aM = A
	aN = z
	aO = y
	goto d
dz:
	oU = Fx
	goto dA
dB:
	Fy = m.G1
	if base.B2i32(Fy == 0)|base.B2i32(w == 40) != 0 {
		goto lF
	}
	oV = eQ
lG:
	iM = oV
	goto dC
lF:
	m.StepsLeft = b - 1
	Fz = Fn3502(m, a8, ab, bt)
	a = m.M
	b = m.StepsLeft
	FA = m.G1
	if FA == 1 {
		d = eQ
		e = bY
		f = ab
		g = iJ
		h = bZ
		i = eN
		j = a8
		k = a0
		l = C
		n = c
		o = bt
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 40
		goto a
	}
	oV = Fz
	goto lG
dD:
	oW = a8
	goto dE
dG:
	oY = base.B2i32(uint32(b0) < uint32(ab))
	if uint32(b0) < uint32(ab) {
		oR = oY
		iJ = eR
		eN = eS
		a8 = b0
		goto du
	}
	oZ = oY
	goto dH
dI:
	ar = C
	aJ = bY
	c0 = ab
	by = eR
	J = bZ
	b3 = eS
	aw = b0
	ax = a0
	aK = C
	aL = bt
	aM = A
	aN = z
	aO = y
	goto d
dK:
	m.StepsLeft = b - 1
	FF = Fn3496(m, cR, eT)
	a = m.M
	b = m.StepsLeft
	FG = m.G1
	if FG == 1 {
		d = eT
		e = eU
		f = eV
		g = eW
		h = eX
		i = cR
		j = eY
		k = eZ
		l = C
		n = c
		o = e0
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 41
		goto a
	}
	iN = FF
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn3907(m, 16881156, 0)
	a = m.M
	b = m.StepsLeft
	FI = m.G1
	if FI == 1 {
		d = iN
		e = eU
		f = eV
		g = eW
		h = eX
		i = cR
		j = eY
		k = eZ
		l = C
		n = c
		o = e0
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 42
		goto a
	}
	goto dN
dO:
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = iO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e2
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o0
	iV = o0
	goto dR
dS:
	FM = m.G1
	if FM == 2 {
		goto lH
	}
	e5 = e3
	iW = e1
	iX = 16990498
	e6 = c
lI:
	FV = m.G1
	if FV == 2 {
		goto lJ
	}
	e7 = 0
lK:
	F2 = m.G1
	if F2 == 0 {
		goto lL
	}
lM:
	F4 = m.G1
	o2 = 0
	if base.B2i32(F4 == o2)|base.B2i32(e7 == o2) != 0 {
		goto lN
	}
	e8 = e5
lO:
	F7 = m.G1
	if base.B2i32(F7 == 0)|base.B2i32(e7 == 1) != 0 {
		goto lP
	}
	iY = e8
lQ:
	Ga = m.G1
	if base.B2i32(Ga == 0)|base.B2i32(e7 == 2) != 0 {
		goto lR
	}
lS:
	Gc = m.G1
	if Gc == 0 {
		goto lT
	}
lU:
	Gm = m.G1
	if Gm == 1 {
		d = e1
		e = iV
		f = iP
		g = iQ
		h = iR
		i = iS
		j = iT
		k = e2
		l = iU
		n = c
		o = e3
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 43
		goto a
	}
	goto dT
lH:
	FN = m.G2
	FO = m.G2
	FP = *(*int32)(unsafe.Add(a, uint32(FO)))
	*(*int32)(unsafe.Add(a, uint32(FN))) = FP - 16
	FQ = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(FQ)))
	FR = *(*int32)(unsafe.Add(a, uint32(e4)))
	FS = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	FT = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	FU = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	e5 = FR
	iW = FS
	iX = FT
	e6 = FU
	goto lI
p:
	Gd = m.G2
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)))
	*(*int32)(unsafe.Add(a, uint32(Ge))) = i0
	Gf = m.G2
	Gg = m.G2
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)))
	*(*int32)(unsafe.Add(a, uint32(Gf))) = Gh + 4
	Gi = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(Gi)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = iZ
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = iW
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = iX
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = e6
	Gj = m.G2
	Gk = m.G2
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)))
	*(*int32)(unsafe.Add(a, uint32(Gj))) = Gl + 16
	goto lU
lJ:
	FW = m.G2
	FX = m.G2
	FY = *(*int32)(unsafe.Add(a, uint32(FX)))
	*(*int32)(unsafe.Add(a, uint32(FW))) = FY - 4
	FZ = m.G2
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	e7 = F1
	goto lK
lL:
	F3 = m.G0
	o1 = F3 - 16
	m.G0 = o1
	*(*int32)(unsafe.Add(a, uint32(o1)+12)) = e6
	goto lM
lN:
	m.StepsLeft = b - 1
	F5 = Fn7329(m, e5, iX, e6)
	a = m.M
	b = m.StepsLeft
	F6 = m.G1
	if F6 == 1 {
		iZ = e5
		i0 = 0
		goto p
	}
	e8 = F5
	goto lO
lP:
	m.StepsLeft = b - 1
	F8 = Fn3891(m, iW, e8)
	a = m.M
	b = m.StepsLeft
	o3 = 1
	F9 = m.G1
	if F9 == o3 {
		iZ = e8
		i0 = o3
		goto p
	}
	iY = F8
	goto lQ
lR:
	m.StepsLeft = b - 1
	Fn4016(m, iY)
	a = m.M
	b = m.StepsLeft
	Gb = m.G1
	if Gb == 1 {
		iZ = iY
		i0 = 2
		goto p
	}
	goto lS
lT:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	o4 = Go
	goto dX
dY:
	Gp = m.G1
	if base.B2i32(Gp == 0)|base.B2i32(w == 44) != 0 {
		goto lV
	}
	pa = cS
lW:
	P = pa
	goto dZ
lV:
	i6 = 0
	Gq = m.G1
	if Gq == 2 {
		goto lX
	}
	fa = i6
	i8 = 1
	o5 = i6
lY:
	Gy = m.G1
	if Gy == 2 {
		goto lZ
	}
	o6 = i6
l0:
	GF = m.G1
	if GF == 0 {
		goto l1
	}
	i9 = o5
l2:
	GH = m.G1
	o7 = 0
	if base.B2i32(GH == o7)|base.B2i32(o6 == o7) != 0 {
		goto l3
	}
	o8 = fa
l4:
	GK = m.G1
	if GK == 0 {
		goto l5
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	GU = m.G1
	if GU == 1 {
		d = i1
		e = i2
		f = i3
		g = i4
		h = cS
		i = cT
		j = b1
		k = i5
		l = O
		n = c
		o = a1
		p = v
		q = A
		r = z
		s = x
		t = y
		u = 44
		goto a
	}
	pa = o9
	goto lW
lX:
	Gr = m.G2
	Gs = m.G2
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	*(*int32)(unsafe.Add(a, uint32(Gr))) = Gt - 12
	Gu = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(Gu)))
	Gv = *(*int32)(unsafe.Add(a, uint32(i7)))
	Gw = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	Gx = *(*int32)(unsafe.Add(a, uint32(i7)+8))
	fa = Gv
	i8 = Gw
	o5 = Gx
	goto lY
l6:
	GL = m.G2
	GM = *(*int32)(unsafe.Add(a, uint32(GL)))
	*(*int32)(unsafe.Add(a, uint32(GM))) = 0
	GN = m.G2
	GO = m.G2
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	*(*int32)(unsafe.Add(a, uint32(GN))) = GP + 4
	GQ = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(GQ)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = fa
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(ja)+8)) = i9
	GR = m.G2
	GS = m.G2
	GT = *(*int32)(unsafe.Add(a, uint32(GS)))
	*(*int32)(unsafe.Add(a, uint32(GR))) = GT + 12
	o9 = 0
	goto aa
lZ:
	Gz = m.G2
	GA = m.G2
	GB = *(*int32)(unsafe.Add(a, uint32(GA)))
	*(*int32)(unsafe.Add(a, uint32(Gz))) = GB - 4
	GC = m.G2
	GD = *(*int32)(unsafe.Add(a, uint32(GC)))
	GE = *(*int32)(unsafe.Add(a, uint32(GD)))
	o6 = GE
	goto l0
l1:
	GG = *(*int32)(unsafe.Add(a, _consts[12]))
	i9 = GG
	goto l2
l3:
	m.StepsLeft = b - 1
	GI = Fn7442(m, i9, fa, i8, 2)
	a = m.M
	b = m.StepsLeft
	GJ = m.G1
	if GJ == 1 {
		goto l6
	}
	o8 = GI
	goto l4
l5:
	o9 = o8
	goto aa
d0:
	jb = P + 16
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if GW&32 != 0 {
		goto l7
	}
	pb = jb
l8:
	pc = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if b1 != 0 {
		fc = O
		je = cT
		goto ab
	}
	fb = O
	jc = cT
l9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if GY != 47 {
		fc = fb
		je = jc
		goto ab
	}
	pd = 1
	jd = jc - pd
	if jd != 0 {
		fb = fb + pd
		jc = jd
		goto l9
	}
	fc = v
	je = jd
ab:
	pe = fc - O
	au = fc
	fd = pc
	cU = jb
	fe = base.B2i32(uint32(pe) < uint32(pc))
	ff = je
	fg = pb
	ac = pe
	goto d1
l7:
	GX = *(*int32)(unsafe.Add(a, uint32(jb)))
	pb = GX
	goto l8
d2:
	if fe != 0 {
		a9 = fd
		fi = fe
		av = fg
		goto x
	}
	pf = fd
ma:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = pf << 1
	G3 = base.B2i32(uint32(fh) <= uint32(ac))
	if uint32(fh) <= uint32(ac) {
		pf = fh
		goto ma
	}
	cV = fh
	jf = G3
	goto d3
d4:
	m.StepsLeft = b - 1
	G5 = Fn7418(m, P, cV)
	a = m.M
	b = m.StepsLeft
	G6 = m.G1
	if G6 == 1 {
		d = au
		e = cV
		f = cU
		g = jf
		h = P
		i = ff
		j = b1
		k = fg
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = z
		s = x
		t = y
		u = 45
		goto a
	}
	pg = G5
	goto d5
d6:
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	jg = G8 & 32
	if jg != 0 {
		G9 = *(*int32)(unsafe.Add(a, uint32(cU)))
		ph = jg
		pi = G9
		goto d7
	}
	a9 = cV
	fi = jg
	av = cU
	goto x
d8:
	Hb = base.B2i32(au == O)
	if au == O {
		jo = Hb
		jp = fi
		jq = ff
		jr = b1
		js = z
		jt = y
		goto ac
	}
	fj = ac & 3
	pj = 0
	if uint32(O-au) <= 4294967292 {
		goto mb
	}
	jj = pj
	po = z
	pp = y
mc:
	pq = fj
	jk = jj + O
	jl = jj + av
md:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	*(*uint8)(unsafe.Add(a, uint32(jl))) = uint8(pr)
	jm = 1
	ps = jk + jm
	pt = jl + jm
	jn = pq - jm
	if jn != 0 {
		pq = jn
		jk = ps
		jl = pt
		goto md
	}
	jo = pr
	jp = jn
	jq = ps
	jr = pt
	js = po
	jt = pp
ac:
	fo = jo
	bu = jp
	fp = jq
	ju = jr
	bv = js
	bw = jt
	goto d9
mb:
	jh = ac & -4
	fk = pj
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = fk + av
	fm = fk + O
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(Hc)
	pk = 1
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(fm+pk))))
	*(*uint8)(unsafe.Add(a, uint32(fl+pk))) = uint8(Hd)
	pl = 2
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(fm+pl))))
	*(*uint8)(unsafe.Add(a, uint32(fl+pl))) = uint8(ji)
	pm = 3
	pn = fl + pm
	He = int32(*(*uint8)(unsafe.Add(a, uint32(fm+pm))))
	*(*uint8)(unsafe.Add(a, uint32(pn))) = uint8(He)
	fn = fk + 4
	if jh != fn {
		fk = fn
		goto me
	}
	Hf = base.B2i32(fj == 0)
	if fj == 0 {
		jo = Hf
		jp = fj
		jq = pn
		jr = fn
		js = jh
		jt = ji
		goto ac
	}
	jj = fn
	po = jh
	pp = ji
	goto mc
ea:
	m.StepsLeft = b - 1
	Fn7451(m, P, ac)
	a = m.M
	b = m.StepsLeft
	Hh = m.G1
	if Hh == 1 {
		d = au
		e = a9
		f = fo
		g = bu
		h = P
		i = fp
		j = ju
		k = av
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = bv
		s = x
		t = bw
		u = 46
		goto a
	}
	goto eb
ec:
	Hj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bx = Hj
	goto ed
ee:
	m.StepsLeft = b - 1
	Hl = Fn3494(m, P, bx)
	a = m.M
	b = m.StepsLeft
	Hm = m.G1
	if Hm == 1 {
		d = au
		e = a9
		f = fo
		g = bu
		h = P
		i = fp
		j = bx
		k = av
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = bv
		s = x
		t = bw
		u = 47
		goto a
	}
	b2 = Hl
	goto ef
eg:
	if b2 == 0 {
		goto mf
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(b2+68)))
	pu = Ho & 16777215
mg:
	cW = base.B2i32(pu != 2)
	goto eh
mf:
	pu = 0
	goto mg
ei:
	pv = Hp
	goto ej
ek:
	Hq = m.G1
	if base.B2i32(Hq == 0)|base.B2i32(w == 48) != 0 {
		goto mh
	}
	cX = b2
mi:
	Ht = m.G1
	Hu = m.G1
	if Hu != 0 {
		goto mj
	}
	fq = base.B2i32(cX != 2)
mk:
	if fq != 0 {
		goto ml
	}
	pw = 1
mm:
	if pw != 0 {
		goto mn
	}
	fr = cX
mo:
	Hy = m.G1
	if Hy != 0 {
		goto mp
	}
	py = 0
	if fr < py {
		jv = py
		goto ad
	}
	pz = fr & 16777215
	Hz = *(*int32)(unsafe.Add(a, _consts[27]))
	if Hz <= pz {
		jv = 0
		goto ad
	}
	HA = *(*int32)(unsafe.Add(a, uint32(pz<<4)+uint32(_consts[28])))
	jv = HA
ad:
	pA = jv
mq:
	jw = fq
	fs = pA
	goto el
mh:
	m.StepsLeft = b - 1
	Hr = Fn3462(m, P)
	a = m.M
	b = m.StepsLeft
	Hs = m.G1
	if Hs == 1 {
		d = au
		e = a9
		f = cW
		g = bu
		h = P
		i = b2
		j = bx
		k = av
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = bv
		s = x
		t = bw
		u = 48
		goto a
	}
	cX = Hr
	goto mi
mj:
	fq = cW
	goto mk
ml:
	pw = Ht
	goto mm
mn:
	Hv = m.G1
	if base.B2i32(Hv == 0)|base.B2i32(w == 49) != 0 {
		goto mr
	}
	px = cX
ms:
	fr = px
	goto mo
mr:
	m.StepsLeft = b - 1
	Hw = Fn3462(m, bx)
	a = m.M
	b = m.StepsLeft
	Hx = m.G1
	if Hx == 1 {
		d = au
		e = a9
		f = fq
		g = bu
		h = P
		i = cX
		j = bx
		k = av
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = bv
		s = x
		t = bw
		u = 49
		goto a
	}
	px = Hw
	goto ms
mp:
	pA = fr
	goto mq
em:
	jx = bx
	goto en
eo:
	HD = m.G1
	if HD == 2 {
		goto mt
	}
	cY = P
	cZ = fs
mu:
	HK = m.G1
	if HK == 2 {
		goto mv
	}
	jy = 0
mw:
	HR = m.G1
	if cZ != 0 {
		goto mx
	}
	pC = 1
my:
	if pC != 0 {
		goto mz
	}
	ft = cY
mA:
	HW = m.G1
	if HW == 0 {
		goto mB
	}
	jA = cZ
mC:
	HY = m.G1
	if base.B2i32(HY == 0)|base.B2i32(jy == 1) != 0 {
		goto mD
	}
	pG = ft
mE:
	H1 = m.G1
	if H1 == 0 {
		goto mF
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Ib = m.G1
	if Ib == 1 {
		d = au
		e = a9
		f = jw
		g = bu
		h = P
		i = fs
		j = jx
		k = av
		l = O
		n = c
		o = a1
		p = v
		q = ac
		r = bv
		s = x
		t = bw
		u = 50
		goto a
	}
	pL = jB
	goto ep
mt:
	HE = m.G2
	HF = m.G2
	HG = *(*int32)(unsafe.Add(a, uint32(HF)))
	*(*int32)(unsafe.Add(a, uint32(HE))) = HG - 8
	HH = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(HH)))
	HI = *(*int32)(unsafe.Add(a, uint32(pB)))
	HJ = *(*int32)(unsafe.Add(a, uint32(pB)+4))
	cY = HI
	cZ = HJ
	goto mu
ae:
	H2 = m.G2
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)))
	*(*int32)(unsafe.Add(a, uint32(H3))) = pJ
	H4 = m.G2
	H5 = m.G2
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)))
	*(*int32)(unsafe.Add(a, uint32(H4))) = H6 + 4
	H7 = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(H7)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pH
	*(*int32)(unsafe.Add(a, uint32(pK)+4)) = pI
	H8 = m.G2
	H9 = m.G2
	Ia = *(*int32)(unsafe.Add(a, uint32(H9)))
	*(*int32)(unsafe.Add(a, uint32(H8))) = Ia + 8
	jB = 0
	goto q
mv:
	HL = m.G2
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	*(*int32)(unsafe.Add(a, uint32(HL))) = HN - 4
	HO = m.G2
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)))
	jy = HQ
	goto mw
mx:
	pC = HR
	goto my
mz:
	HS = m.G1
	pD = 0
	if base.B2i32(HS == pD)|base.B2i32(jy == pD) != 0 {
		goto mG
	}
	jz = cY
mH:
	HV = m.G1
	if HV == 0 {
		goto mI
	}
	ft = jz
	goto mA
mG:
	pE = 0
	m.StepsLeft = b - 1
	HT = Fn3491(m, cY, pE)
	a = m.M
	b = m.StepsLeft
	HU = m.G1
	if HU == 1 {
		pH = cY
		pI = cZ
		pJ = pE
		goto ae
	}
	jz = HT
	goto mH
mI:
	jB = jz
	goto q
mB:
	HX = *(*int32)(unsafe.Add(a, uint32(cZ+68)))
	jA = HX & 16777215
	goto mC
mD:
	m.StepsLeft = b - 1
	HZ = Fn3491(m, ft, jA)
	a = m.M
	b = m.StepsLeft
	pF = 1
	H0 = m.G1
	if H0 == pF {
		pH = ft
		pI = jA
		pJ = pF
		goto ae
	}
	pG = HZ
	goto mE
mF:
	jB = pG
	goto q
eq:
	jC = c0
	goto er
es:
	if jC != 0 {
		pN = b3
		goto af
	}
	fu = aw - 1
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	Ie = base.B2i32(pM != 47)
	if pM != 47 {
		pN = fu
		goto af
	}
	b4 = aJ
	p0 = Ie
	jH = by
	p1 = fu
	b5 = fu
	b6 = ax
	goto eH
af:
	bz = aw - ax
	jD = pN
	goto et
eu:
	m.StepsLeft = b - 1
	Fn7451(m, J, bz)
	a = m.M
	b = m.StepsLeft
	Ig = m.G1
	if Ig == 1 {
		d = ar
		e = aJ
		f = bz
		g = by
		h = J
		i = jD
		j = aw
		k = ax
		l = aK
		n = c
		o = aL
		p = v
		q = aM
		r = aN
		s = x
		t = aO
		u = 51
		goto a
	}
	goto ev
ew:
	pO = bz + 1
	fv = base.B2i32(uint32(pO) < uint32(aJ))
	c1 = pO
	goto ex
ey:
	if fv != 0 {
		pX = aJ
		pY = fv
		jG = aw
		pZ = ax
		goto eE
	}
	pP = aJ
mJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = pP << 1
	Ij = base.B2i32(uint32(fw) <= uint32(c1))
	if uint32(fw) <= uint32(c1) {
		pP = fw
		goto mJ
	}
	fx = fw
	jE = Ij
	goto ez
eA:
	m.StepsLeft = b - 1
	Il = Fn7418(m, J, fx)
	a = m.M
	b = m.StepsLeft
	Im = m.G1
	if Im == 1 {
		d = ar
		e = fx
		f = bz
		g = jE
		h = J
		i = c1
		j = aw
		k = ax
		l = aK
		n = c
		o = aL
		p = v
		q = aM
		r = aN
		s = x
		t = aO
		u = 52
		goto a
	}
	pQ = Il
	goto eB
eC:
	pR = J + 16
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	pS = 0
	pT = base.B2i32(Io&32 == pS)
	if pT == pS {
		goto mK
	}
	jF = pR
mL:
	pU = pT
	pV = bz + jF
	pW = jF
	goto eD
mK:
	Ip = *(*int32)(unsafe.Add(a, uint32(pR)))
	jF = Ip
	goto mL
eF:
	Ir = 47
	*(*uint8)(unsafe.Add(a, uint32(jG))) = uint8(Ir)
	goto eG
eI:
	p2 = b5 - b6
	c2 = p2
	a2 = p2 + 1
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn7451(m, J, a2)
	a = m.M
	b = m.StepsLeft
	Iu = m.G1
	if Iu == 1 {
		d = ar
		e = b4
		f = c2
		g = jH
		h = J
		i = a2
		j = b5
		k = b6
		l = aK
		n = c
		o = aL
		p = v
		q = aM
		r = aN
		s = x
		t = aO
		u = 53
		goto a
	}
	goto eL
eM:
	fy = jH
	goto eN
eO:
	if fy != 0 {
		jK = b4
		jL = fy
		fB = b5
		fC = b6
		goto eU
	}
	p3 = b4
mM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = p3 << 1
	Ix = base.B2i32(uint32(fz) <= uint32(a2))
	if uint32(fz) <= uint32(a2) {
		p3 = fz
		goto mM
	}
	fA = fz
	jI = Ix
	goto eP
eQ:
	m.StepsLeft = b - 1
	Iz = Fn7418(m, J, fA)
	a = m.M
	b = m.StepsLeft
	IA = m.G1
	if IA == 1 {
		d = ar
		e = fA
		f = c2
		g = jI
		h = J
		i = a2
		j = b5
		k = b6
		l = aK
		n = c
		o = aL
		p = v
		q = aM
		r = aN
		s = x
		t = aO
		u = 54
		goto a
	}
	p4 = Iz
	goto eR
eS:
	p5 = J + 16
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	p6 = 0
	p7 = base.B2i32(IC&32 == p6)
	if p7 == p6 {
		goto mN
	}
	jJ = p5
mO:
	p8 = p7
	p9 = c2 + jJ
	qa = jJ
	goto eT
mN:
	ID = *(*int32)(unsafe.Add(a, uint32(p5)))
	jJ = ID
	goto mO
eV:
	IF = 0
	*(*uint8)(unsafe.Add(a, uint32(fB+1))) = uint8(IF)
	fD = base.B2i32(uint32(v) <= uint32(ar))
	goto eW
eX:
	if fD != 0 {
		kh = ar
		ki = jK
		gl = fD
		gm = jL
		a5 = J
		gn = a2
		bf = fB
		bg = fC
		gp = w
		gq = aK
		cf = c
		gr = aL
		gs = v
		gt = aM
		gu = aN
		gv = x
		gw = aO
		goto y
	}
	qb = ar
	qc = fC
	qd = J + 16
	goto eY
e0:
	II = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	c3 = II - 46
	ae = fE
	goto e1
e2:
	switch c3 {
	case 0:
	case 1:
		qM = c3
		bc = ay
		fU = fF
		bd = ae
		jY = ba
		goto fe
	default:
		q8 = c3
		f0 = Q
		f1 = ay
		f2 = fF
		cc = ae
		f3 = K
		f4 = N
		f5 = I
		f6 = ba
		f7 = ad
		goto fy
	}
	b7 = ae + 1
	IK = base.B2i32(ay != ae)
	if ay != ae {
		V = b7
		af = Q
		S = ay
		be = IK
		aD = ae
		ag = K
		ah = N
		aP = I
		an = ba
		ao = ad
		goto b
	}
	qf = base.B2i32(b7 != aA)
	if qf != 0 {
		IL = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
		c4 = b7
		c5 = IL - 46
		goto e3
	}
	V = b7
	af = Q
	S = b7
	be = qf
	aD = ae
	ag = K
	ah = N
	aP = I
	an = ba
	ao = ad
	goto b
e4:
	switch c5 {
	case 0:
	case 1:
		qJ = c4
		qK = ay
		jW = c5
		fT = ae
		jX = ba
		goto fc
	default:
		V = c4
		af = Q
		S = ay
		be = c5
		aD = ae
		ag = K
		ah = N
		aP = I
		an = ba
		ao = ad
		goto b
	}
	fG = ae + 2
	qg = base.B2i32(aA == fG)
	if qg == 0 {
		goto mP
	}
	qj = qg
mQ:
	qk = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(qk)
	fH = base.B2i32(aC == qk)
	fI = qj
	b8 = fG
	goto e5
mP:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	qi = base.B2i32(qh != 47)
	if qh != 47 {
		V = c4
		af = Q
		S = ay
		be = qi
		aD = ae
		ag = K
		ah = N
		aP = I
		an = fG
		ao = ad
		goto b
	}
	qj = qi
	goto mQ
e6:
	b9 = K - 1
	fJ = K - 2
	ql = fI
mR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IO = base.B2i32(uint32(b9) < uint32(I))
	if uint32(b9) < uint32(I) {
		c8 = b9
		c9 = IO
		da = ql
		db = fJ
		goto i
	}
	qm = 1
	qn = fJ - qm
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	fK = base.B2i32(qo == 47)
	if qo == 47 {
		b9 = b9 - qm
		fJ = qn
		ql = fK
		goto mR
	}
	qp = qn
	ca = fJ
mS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IP = base.B2i32(uint32(ca) < uint32(I))
	if uint32(ca) < uint32(I) {
		c8 = IP
		c9 = qp
		da = fK
		db = ca
		goto i
	}
	IQ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	c6 = ca - 1
	if IQ != 47 {
		qp = c6
		ca = c6
		goto mS
	}
	c7 = c6 + 1
mT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IR = base.B2i32(uint32(c7) <= uint32(I))
	if uint32(c7) <= uint32(I) {
		bD = c7
		qH = IR
		fR = fK
		fS = c6
		goto e9
	}
	fL = c7 - 1
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	IS = base.B2i32(qq == 47)
	if qq == 47 {
		c7 = fL
		goto mT
	}
	f9 = fL
	ga = Q
	gb = IS
	gc = fK
	gd = c6
	ge = fL + 1
	gf = N
	gg = I
	cd = b8
	gh = ad
	goto j
e7:
	fM = 0
	IU = m.G1
	if IU == 2 {
		goto mU
	}
	jM = I
	bB = K
	jN = az
	qr = fM
	qs = fM
	qt = fM
	jO = 1
mV:
	I6 = m.G1
	if I6 == 2 {
		goto mW
	}
	qu = fM
mX:
	Jd = m.G1
	if Jd == 0 {
		goto mY
	}
	jP = qr
	jQ = qs
mZ:
	Je = m.G1
	if Je == 0 {
		goto m0
	}
	qv = jQ
m1:
	bb = jM
	qw = jP
	fN = qv
	qx = qt
m2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jf = m.G1
	if Jf == 0 {
		goto m3
	}
	jR = qw
m4:
	Jh = m.G1
	if Jh == 0 {
		goto m5
	}
	jS = jR
	fP = qx
m6:
	Jj = m.G1
	if fP != 0 {
		goto m7
	}
	qA = 1
m8:
	jT = 0
	Jk = m.G1
	if base.B2i32(Jk == jT)|base.B2i32(qu == jT) != 0 {
		goto m9
	}
	qB = jT
na:
	if qB != 0 {
		goto nb
	}
	qC = jS
nc:
	Jn = m.G1
	if Jn != 0 {
		goto nd
	}
	qD = qC + bb
ne:
	jU = fN
	qE = fP
	fQ = qD
nf:
	Jo = m.G1
	if Jo == 0 {
		goto ng
	}
nh:
	jV = jU
ag:
	Jq = m.G1
	if Jq == 0 {
		goto ni
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	JA = m.G1
	if JA == 1 {
		d = fH
		e = Q
		f = ay
		g = fI
		h = R
		i = ae
		j = K
		k = N
		l = I
		n = a4
		o = az
		p = aA
		q = b8
		r = aB
		s = aC
		t = ad
		u = 55
		goto a
	}
	qG = qF
	goto e8
mU:
	IV = m.G2
	IW = m.G2
	IX = *(*int32)(unsafe.Add(a, uint32(IW)))
	*(*int32)(unsafe.Add(a, uint32(IV))) = IX - 28
	IY = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(IY)))
	IZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	I0 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	I1 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	I2 = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	I3 = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	I4 = *(*int32)(unsafe.Add(a, uint32(bA)+24))
	I5 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	jM = IZ
	bB = I5
	jN = I1
	qr = I2
	qs = I3
	qt = I4
	jO = I0
	goto mV
nj:
	Jr = m.G2
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)))
	*(*int32)(unsafe.Add(a, uint32(Js))) = 0
	Jt = m.G2
	Ju = m.G2
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)))
	*(*int32)(unsafe.Add(a, uint32(Jt))) = Jv + 4
	Jw = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(Jw)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bb
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = jO
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = jN
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = jS
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = fN
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = fP
	Jx = m.G2
	Jy = m.G2
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)))
	*(*int32)(unsafe.Add(a, uint32(Jx))) = Jz + 28
	qF = 0
	goto ah
mW:
	I7 = m.G2
	I8 = m.G2
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
	*(*int32)(unsafe.Add(a, uint32(I7))) = I9 - 4
	Ja = m.G2
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)))
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	qu = Jc
	goto mX
mY:
	jP = base.B2i32(uint32(bB) <= uint32(jM))
	jQ = 0
	goto mZ
m0:
	if jP != 0 {
		jV = jQ
		goto ag
	}
	qv = 0
	goto m1
m3:
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	jR = base.B2i32(Jg != 47)
	goto m4
m5:
	if jR != 0 {
		jS = 1
		fP = base.B2i32(jO == 0)
		goto m6
	}
	fO = bb + 1
nk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bB) <= uint32(fO) {
		jV = fN
		goto ag
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	qz = fO + 1
	Ji = base.B2i32(qy == 47)
	if qy == 47 {
		fO = qz
		goto nk
	}
	jU = bb
	qE = Ji
	fQ = qz - 1
	goto nf
m7:
	qA = Jj
	goto m8
m9:
	qB = qA
	goto na
nb:
	m.StepsLeft = b - 1
	Jl = Fn3502(m, bb, bB, jN)
	a = m.M
	b = m.StepsLeft
	Jm = m.G1
	if Jm == 1 {
		goto nj
	}
	qC = Jl
	goto nc
nd:
	qD = bb
	goto ne
ng:
	Jp = base.B2i32(uint32(fQ) < uint32(bB))
	if uint32(fQ) < uint32(bB) {
		bb = fQ
		qw = Jp
		fN = jU
		qx = qE
		goto m2
	}
	goto nh
ni:
	qF = jV
	goto ah
fa:
	qI = base.B2i32(bD == 0)
	if bD == 0 {
		c8 = bD
		c9 = qI
		da = fR
		db = fS
		goto i
	}
	f9 = bD
	ga = Q
	gb = qI
	gc = fR
	gd = fS
	ge = bD
	gf = N
	gg = I
	cd = b8
	gh = ad
	goto j
fb:
	JD = 47
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(JD)
	f9 = c8
	ga = Q
	gb = c9
	gc = da
	gd = db
	ge = K
	gf = N
	gg = I
	cd = b8
	gh = ad
	goto j
fd:
	qL = fT + 2
	V = qL
	af = Q
	S = qL
	be = jW
	aD = fT
	ag = K
	ah = N
	aP = I
	an = jX
	ao = ad
	goto b
ff:
	fV = qM
	goto fg
fh:
	if fV != 0 {
		q5 = fV
		j2 = Q
		q6 = bc
		j3 = fU
		j4 = K
		j5 = N
		j6 = I
		j7 = jY
		j8 = ad
		goto fw
	}
	qN = K - N
	dc = qN + 1
	dd = qN
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn7451(m, R, dc)
	a = m.M
	b = m.StepsLeft
	JI = m.G1
	if JI == 1 {
		d = dc
		e = Q
		f = bc
		g = fU
		h = R
		i = bd
		j = K
		k = N
		l = I
		n = a4
		o = az
		p = aA
		q = dd
		r = aB
		s = aC
		t = ad
		u = 56
		goto a
	}
	goto fk
fl:
	qO = bd - bc
	qP = qO + dc
	de = qP
	cb = qO
	fW = base.B2i32(uint32(Q) <= uint32(qP))
	goto fm
fn:
	if fW == 0 {
		goto nl
	}
	qQ = Q
nm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = qQ << 1
	JL = base.B2i32(uint32(fX) <= uint32(de))
	if uint32(fX) <= uint32(de) {
		qQ = fX
		goto nm
	}
	fY = fX
	jZ = JL
	goto fo
nl:
	fZ = N
	qU = Q
	j1 = K
	goto ft
fp:
	m.StepsLeft = b - 1
	JN = Fn7418(m, R, fY)
	a = m.M
	b = m.StepsLeft
	JO = m.G1
	if JO == 1 {
		d = de
		e = fY
		f = bc
		g = cb
		h = R
		i = bd
		j = jZ
		k = N
		l = I
		n = a4
		o = az
		p = aA
		q = dd
		r = aB
		s = aC
		t = fW
		u = 57
		goto a
	}
	qR = JN
	goto fq
fr:
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if JQ&32 != 0 {
		goto nn
	}
	j0 = aB
no:
	qS = j0
	qT = j0 + dd
	goto fs
nn:
	JR = *(*int32)(unsafe.Add(a, uint32(aB)))
	j0 = JR
	goto no
fu:
	qV = j1 + 1
	qW = 0
	qX = base.B2i32(cb == qW)
	if qX == qW {
		goto np
	}
nq:
	qY = cb + qV
	JT = 47
	*(*uint8)(unsafe.Add(a, uint32(qY))) = uint8(JT)
	qZ = I - N
	q0 = qZ
	q1 = qY
	q2 = fZ
	q3 = qZ + fZ
	q4 = qX
	goto fv
np:
	base.MemoryCopy(m, qV, bc, cb)
	goto nq
fx:
	q7 = bd + 1
	V = q7
	af = j2
	S = q7
	be = j3
	aD = bd
	ag = j4
	ah = j5
	aP = j6
	an = j7
	ao = j8
	goto b
fz:
	f8 = q8
	goto fA
fB:
	q9 = JW
	goto fC
fD:
	JX = m.G1
	if base.B2i32(JX == 0)|base.B2i32(a3 == 58) != 0 {
		goto nr
	}
	ra = f8
ns:
	j9 = ra
	goto fE
nr:
	m.StepsLeft = b - 1
	JY = Fn3502(m, cc, aA, az)
	a = m.M
	b = m.StepsLeft
	JZ = m.G1
	if JZ == 1 {
		d = f8
		e = f0
		f = f1
		g = f2
		h = R
		i = cc
		j = f3
		k = f4
		l = f5
		n = a4
		o = az
		p = aA
		q = f6
		r = aB
		s = aC
		t = f7
		u = 58
		goto a
	}
	ra = JY
	goto ns
fF:
	V = j9 + cc
	af = f0
	S = f1
	be = f2
	aD = cc
	ag = f3
	ah = f4
	aP = f5
	an = f6
	ao = f7
	goto b
fG:
	rb = cd
	rc = cd
	goto fH
fI:
	rd = base.B2i32(uint32(V) < uint32(aA))
	if uint32(V) < uint32(aA) {
		fE = V
		Q = af
		ay = S
		fF = rd
		qe = aD
		K = ag
		N = ah
		I = aP
		ba = an
		ad = ao
		goto eZ
	}
	re = rd
	goto fJ
fK:
	rf = base.B2i32(uint32(V) <= uint32(S))
	if uint32(V) <= uint32(S) {
		kh = V
		ki = af
		gl = S
		gm = rf
		a5 = R
		gn = aD
		bf = ag
		bg = ah
		gp = a3
		gq = aP
		cf = a4
		gr = az
		gs = aA
		gt = an
		gu = aB
		gv = aC
		gw = ao
		goto y
	}
	rg = ag - ah
	ka = rf
	ce = rg
	bE = rg + 1
	goto fL
fM:
	m.StepsLeft = b - 1
	Fn7451(m, R, bE)
	a = m.M
	b = m.StepsLeft
	J5 = m.G1
	if J5 == 1 {
		d = V
		e = af
		f = S
		g = ka
		h = R
		i = aD
		j = ag
		k = ah
		l = ce
		n = a4
		o = az
		p = bE
		q = an
		r = aB
		s = aC
		t = ao
		u = 59
		goto a
	}
	goto fN
fO:
	rh = V - S
	ri = bE + rh
	df = ri
	dg = base.B2i32(uint32(ri) < uint32(af))
	bF = rh
	goto fP
fQ:
	if dg != 0 {
		rr = df
		rs = af
		kd = ag
		gj = ah
		goto fW
	}
	rj = af
nt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = rj << 1
	if uint32(kb) <= uint32(df) {
		rj = kb
		goto nt
	}
	gi = kb
	goto fR
fS:
	m.StepsLeft = b - 1
	J9 = Fn7418(m, R, gi)
	a = m.M
	b = m.StepsLeft
	Ka = m.G1
	if Ka == 1 {
		d = df
		e = gi
		f = S
		g = dg
		h = R
		i = bF
		j = ag
		k = ah
		l = ce
		n = a4
		o = az
		p = bE
		q = an
		r = aB
		s = aC
		t = ao
		u = 60
		goto a
	}
	rk = J9
	goto fT
fU:
	rl = R + 16
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	rm = 0
	rn = base.B2i32(Kc&32 == rm)
	if rn == rm {
		goto nu
	}
	kc = rl
nv:
	ro = rn
	rp = kc + ce
	rq = kc
	goto fV
nu:
	Kd = *(*int32)(unsafe.Add(a, uint32(rl)))
	kc = Kd
	goto nv
fX:
	ke = kd + 1
	if bF != 0 {
		goto nw
	}
nx:
	rt = ke + bF
	gk = rt - gj
	kf = ke
	kg = rt
	goto fY
nw:
	base.MemoryCopy(m, ke, S, bF)
	goto nx
fZ:
	m.StepsLeft = b - 1
	Fn7451(m, R, gk)
	a = m.M
	b = m.StepsLeft
	Kg = m.G1
	if Kg == 1 {
		d = gk
		e = kf
		f = S
		g = dg
		h = R
		i = bF
		j = kg
		k = gj
		l = ce
		n = a4
		o = az
		p = bE
		q = an
		r = aB
		s = aC
		t = ao
		u = 61
		goto a
	}
	goto f0
f1:
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	kj = bf + base.B2i32(Ki != 0)
	if uint32(kj) <= uint32(bg) {
		goto ny
	}
	gx = bg
nz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	if Kj != 47 {
		gy = gx
		goto ai
	}
	ru = gx + 1
	if ru != kj {
		gx = ru
		goto nz
	}
	gy = kj
ai:
	gz = bf + base.B2i32(bf == gy-1) - bg
	kk = gy
	goto f2
ny:
	gy = bg
	goto ai
f3:
	m.StepsLeft = b - 1
	Fn7451(m, a5, gz)
	a = m.M
	b = m.StepsLeft
	Kl = m.G1
	if Kl == 1 {
		d = gz
		e = kk
		f = gl
		g = gm
		h = a5
		i = gn
		j = bf
		k = bg
		l = gq
		n = cf
		o = gr
		p = gs
		q = gt
		r = gu
		s = gv
		t = gw
		u = 62
		goto a
	}
	goto f4
f5:
	Kn = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	kl = Kn
	goto f6
f7:
	m.StepsLeft = b - 1
	Kp = Fn3496(m, kl, a5)
	a = m.M
	b = m.StepsLeft
	Kq = m.G1
	if Kq == 1 {
		d = kl
		e = kk
		f = gl
		g = gm
		h = a5
		i = gn
		j = bf
		k = bg
		l = gq
		n = cf
		o = gr
		p = gs
		q = gt
		r = gu
		s = gv
		t = gw
		u = 63
		goto a
	}
	goto f8
f9:
	Ks = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Ks & -3145729
	m.G0 = cf + 32
	m.StepsLeft = b
	return a5
}
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, tu, tv, tw, tx, ty, V, tz, tA, tB, tC, tD, tE, tF, tG, tH int32
	var tI, tJ, tK, tL, tM, tN, tO, H, G, B, T, y, Q, d, e, mi int32
	var h5, mj, h6, C, D, E, z, tP, tQ, tR, tS, tT, tU, tV, x, tW int32
	var tX, bV, mk, ev, c, tY, ml, R, F, A, tZ, t0, mm, h7, t1, t2 int32
	var t3, t4, t5, h8, t6, t7, t8, h9, mn, mo, t9, ua, ub, uc, ud, ue int32
	var uf, mp, ug, ia, uh, ui, uj, ew, ib, ic, uk, mq, ul, um, ex, un int32
	var uo, up, uq, ur, us, ut, uu, id, uv, uw, ux, ie, uy, ig, uz, ih int32
	var uA, ey, uB, uC, uD, uE, uF, ez, uG, uH, uI, uJ, cM, mr, ms, mt int32
	var uK, uL, uM, uN, uO, uP, uQ, ii, uR, ij, uS, uT, uU, eA, ik, il int32
	var uV, mu, uW, uX, im, uY, uZ, eB, u0, mv, u1, mw, u2, mx, u3, my int32
	var mz, mA, u4, u5, u6, u7, u8, u9, eC, va, vb, vc, mB, mC, vd, in int32
	var ve, io, vf, vg, vh, vi, vj, vk, vl, vm, ip, vn, vo, vp, vq, vr int32
	var vs, vt, mD, vu, iq, mE, eD, vv, mF, vw, vx, mG, vy, vz, vA, vB int32
	var vC, vD, mH, vE, vF, vG, vH, vI, ir, vJ, is, vK, it, vL, iu, vM int32
	var vN, vO, vP, vQ, iv, vR, vS, vT, bW, mI, mJ, vU, vV, vW, vX, vY int32
	var vZ, v0, iw, v1, v2, v3, eE, ix, v4, mK, v5, v6, cN, v7, v8, v9 int32
	var mL, mM, wa, wb, mN, wc, mO, mP, wd, mQ, mR, we, wf, wg, wh, wi int32
	var wj, iy, wk, wl, wm, mS, wn, iz, wo, iA, wp, wq, wr, ws, wt, wu int32
	var mT, wv, eF, ww, wx, wy, wz, wA, wB, wC, mU, wD, wE, mV, iB, wF int32
	var mW, wG, wH, mX, wI, wJ, wK, wL, wM, wN, wO, mY, wP, wQ, wR, mZ int32
	var wS, iC, wT, iD, wU, eG, wV, wW, wX, wY, wZ, eH, w0, w1, w2, w3 int32
	var bf, m0, m1, m2, w4, w5, w6, w7, w8, w9, xa, iE, xb, xc, xd, xe int32
	var eI, iF, iG, xf, m3, xg, xh, cO, xi, xj, xk, m4, m5, xl, xm, m6 int32
	var xn, m7, m8, xo, m9, na, xp, xq, xr, xs, xt, xu, eJ, xv, xw, xx int32
	var nb, xy, iH, xz, iI, xA, xB, xC, iJ, xD, iK, xE, xF, xG, xH, xI int32
	var xJ, xK, xL, iL, xM, xN, xO, xP, xQ, xR, xS, nc, xT, xU, eK, xV int32
	var nd, xW, xX, ne, xY, xZ, x0, x1, x2, x3, nf, x4, x5, x6, x7, x8 int32
	var ng, x9, iM, ya, nh, yb, iN, eL, eM, yc, yd, ni, nj, ye, nk, yf int32
	var nl, nm, iO, eN, yg, nn, yh, yi, bX, yj, no, np, iP, nq, nr, ns int32
	var nt, nu, nv, yk, nw, ap, am, aq, ar, as, yl, eO, ym, yn, yo, eP int32
	var yp, yq, nx, ny, nz, nA, nB, nC, nD, yr, nE, bg, eQ, aX, nF, cP int32
	var eR, ys, eS, yt, yu, yv, eT, yw, yx, nG, eU, iQ, eV, yy, yz, yA int32
	var eW, eX, yB, nH, nI, yC, yD, cQ, yE, nJ, nK, iR, nL, nM, nN, nO int32
	var nP, nQ, nR, nS, nT, yF, bh, iS, iT, bY, iU, iV, cR, yG, iW, yH int32
	var yI, yJ, yK, yL, iX, yM, yN, yO, iY, nU, nV, yP, yQ, yR, yS, yT int32
	var yU, yV, iZ, yW, i0, yX, yY, yZ, eY, eZ, i1, y0, nW, y1, y2, cS int32
	var y3, y4, y5, nX, nY, y6, y7, nZ, y8, y9, n0, n1, za, zb, zc, zd int32
	var ze, zf, i2, zg, zh, zi, n2, zj, aH, zk, zl, zm, e0, e1, e2, cT int32
	var zn, n3, zo, zp, bZ, zq, n4, n5, i3, e3, i4, i5, zr, i6, i7, zs int32
	var zt, i8, zu, aY, e4, n6, n7, aZ, n8, i9, cU, zv, n9, zw, e5, bi int32
	var e6, b0, e7, zx, oa, zy, zz, cV, zA, ja, ob, zB, zC, e8, e9, fa int32
	var a0, zD, oc, zE, zF, cW, zG, od, oe, zH, zI, fb, fc, jb, zJ, of int32
	var og, zK, zL, cX, zM, oh, aI, bj, jc, jd, bk, cY, cZ, je, bl, zN int32
	var b1, zO, zP, zQ, zR, zS, c0, zT, zU, zV, zW, zX, oi, oj, ok, jf int32
	var fd, zY, zZ, z0, z1, z2, z3, z4, fe, z5, z6, ol, z7, z8, c1, ff int32
	var fg, z9, om, Aa, on, Ab, Ac, jg, Ad, fh, Ae, oo, fi, Af, Ag, op int32
	var Ah, c2, Ai, oq, or, jh, ji, Aj, Ak, Al, os, Am, ot, An, jj, jk int32
	var jl, jm, Ao, Ap, Aq, Ar, As, At, c3, Au, Av, Aw, ou, Ax, ad, Ay int32
	var c4, a1, Az, AA, jn, jo, AB, AC, c5, AD, AE, AF, AG, AH, AI, AJ int32
	var AK, fj, AL, AM, AN, AO, AP, AQ, AR, AS, ov, AT, AU, AV, AW, AX int32
	var AY, AZ, ow, A0, A1, A2, A3, A4, ox, A5, oy, A6, A7, A8, fk, fl int32
	var fm, c6, A9, oz, Ba, Bb, b2, Bc, oA, oB, jp, fn, jq, jr, Bd, Be int32
	var Bf, Bg, aJ, a2, aK, aL, aM, fo, js, jt, oC, Bh, aN, Bi, b3, Bj int32
	var Bk, Bl, Bm, Bn, c7, Bo, Bp, Bq, Br, Bs, oD, oE, oF, ju, fp, Bt int32
	var Bu, Bv, Bw, Bx, By, Bz, fq, BA, BB, oG, BC, BD, c8, fr, fs, BE int32
	var oH, BF, oI, BG, BH, jv, BI, ft, BJ, oJ, fu, BK, BL, oK, BM, c9 int32
	var BN, oL, oM, jw, jx, BO, BP, BQ, oN, BR, oO, BS, jy, jz, jA, jB int32
	var BT, BU, BV, BW, BX, BY, da, BZ, B0, B1, oP, B2, oQ, B3, oR, oS int32
	var a3, an, jC, jD, jE, B4, B5, db, B6, dc, a4, a5, B7, B8, B9, jF int32
	var Ca, fv, Cb, dd, oT, oU, jG, fw, Cc, Cd, Ce, jH, Cf, oV, oW, Cg int32
	var b4, de, a6, a7, Ch, Ci, oX, df, b5, Cj, oY, Ck, Cl, Cm, jI, Cn int32
	var jJ, Co, Cp, Cq, oZ, Cr, o0, fx, b6, b7, b8, b9, Cs, jK, jL, jM int32
	var jN, Ct, W, ai, X, Y, Z, bm, o1, dg, jO, jP, ca, cb, Cu, o2 int32
	var Cv, jQ, jR, o3, o4, fy, o5, o6, o7, Cw, jS, o8, o9, jT, fz, fA int32
	var Cx, pa, Cy, Cz, CA, CB, CC, CD, CE, pb, CF, CG, CH, CI, CJ, CK int32
	var CL, pc, CM, CN, fB, CO, pd, CP, CQ, jU, CR, CS, CT, CU, CV, CW int32
	var pe, CX, CY, CZ, C0, C1, pf, C2, jV, C3, fC, pg, at, ph, pi, fD int32
	var aE, pj, pk, pl, pm, pn, C4, po, pp, C5, pq, C6, C7, fE, a8, au int32
	var cc, cd, av, C8, C9, Da, fF, Db, Dc, Dd, fG, De, pr, jW, Df, jX int32
	var Dg, Dh, Di, Dj, Dk, jY, Dl, Dm, Dn, ae, ps, dh, Do, Dp, Dq, Dr int32
	var Ds, Dt, Du, di, Dv, dj, Dw, fH, fI, fJ, Dx, pt, Dy, pu, Dz, DA int32
	var DB, pv, ce, DC, DD, fK, pw, DE, px, DF, DG, DH, py, DI, fL, fM int32
	var DJ, pz, DK, DL, DM, fN, fO, DN, DO, DP, fP, fQ, fR, DQ, DR, DS int32
	var DT, DU, DV, jZ, DW, DX, DY, fS, DZ, pA, D0, pB, j0, aj, D1, fT int32
	var aO, aP, D2, D3, D4, fU, D5, D6, D7, bn, fV, D8, pC, fW, D9, j1 int32
	var Ea, Eb, Ec, Ed, Ee, j2, Ef, Eg, Eh, af, pD, dk, Ei, Ej, Ek, El int32
	var Em, En, Eo, dl, Ep, dm, Eq, fX, fY, fZ, Er, pE, Es, pF, Et, Eu int32
	var Ev, pG, cf, Ew, Ex, f0, pH, Ey, pI, Ez, EA, EB, pJ, EC, f1, f2 int32
	var ED, pK, EE, EF, EG, f3, f4, EH, EI, EJ, f5, f6, f7, EK, EL, EM int32
	var EN, EO, EP, j3, EQ, ER, ES, f8, ET, j4, EU, dn, f9, EV, EW, pL int32
	var cg, ga, EX, gb, pM, do, gc, EY, EZ, E0, j5, E1, gd, ge, gf, E2 int32
	var j6, E3, E4, E5, E6, E7, j7, E8, E9, Fa, ag, pN, dp, Fb, Fc, Fd int32
	var Fe, Ff, Fg, Fh, dq, Fi, dr, Fj, gg, gh, gi, Fk, pO, Fl, pP, Fm int32
	var Fn, Fo, pQ, ch, Fp, Fq, gj, pR, Fr, pS, Fs, Ft, Fu, pT, Fv, gk int32
	var gl, Fw, pU, Fx, Fy, Fz, gm, gn, FA, FB, FC, gp, gq, gr, FD, FE int32
	var FF, FG, FH, FI, j8, FJ, FK, FL, gs, FM, pV, FN, pW, gt, ds, dt int32
	var du, FO, FP, j9, pX, ci, cj, ck, cl, cm, cn, co, bo, cp, cq, cr int32
	var cs, ct, FQ, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km int32
	var FR, ak, I, dv, U, J, dw, dx, ah, K, L, N, O, P, FS, gu int32
	var FT, FU, pY, dy, S, aQ, FV, gv, gw, FW, cu, FX, FY, FZ, F0, F1 int32
	var dz, F2, F3, F4, F5, F6, pZ, p0, p1, kn, gx, F7, F8, F9, Ga, Gb int32
	var Gc, Gd, gy, Ge, Gf, p2, Gg, Gh, dA, gz, gA, Gi, p3, Gj, p4, Gk int32
	var Gl, ko, Gm, gB, Gn, p5, gC, Go, Gp, p6, Gq, dB, Gr, p7, p8, kp int32
	var kq, Gs, Gt, Gu, p9, Gv, qa, Gw, kr, ks, kt, ku, Gx, Gy, Gz, GA int32
	var GB, GC, dC, GD, GE, GF, qb, GG, kv, GH, qc, qd, GI, cv, qe, gD int32
	var GJ, kw, dD, GK, kx, qf, GL, GM, ky, qg, GN, GO, kz, qh, GP, GQ int32
	var qi, gE, GR, kA, qj, kB, kC, GS, qk, ql, GT, GU, GV, GW, GX, kD int32
	var GY, GZ, G3, gF, kE, qm, G4, G5, G6, G7, G8, G9, Ha, qn, Hb, Hc int32
	var kF, Hd, qo, qp, He, Hf, qq, Hg, Hh, Hi, Hj, Hk, Hl, Hm, kG, Hn int32
	var Ho, Hp, qr, Hq, dE, Hr, kH, gG, Hs, kI, dF, Ht, kJ, qs, Hu, Hv int32
	var kK, qt, Hw, Hx, kL, qu, Hy, Hz, qv, gH, HA, kM, qw, gI, HB, kN int32
	var HC, HD, HE, HF, HG, kO, HH, HI, HJ, kP, aR, qx, HK, HL, HM, HN int32
	var HO, HP, HQ, kQ, HR, HS, kR, qy, gJ, HT, HU, HV, qz, HW, HX, kS int32
	var HY, gK, HZ, H0, qA, H1, qB, H2, qC, qD, H3, H4, H5, H6, H7, H8 int32
	var kT, H9, Ia, Ib, qE, Ic, kU, Id, dG, a9, Ie, kV, If, Ig, Ih, Ii int32
	var Ij, qF, Ik, Il, qG, qH, Im, In, Io, Ip, Iq, Ir, Is, qI, It, Iu int32
	var qJ, Iv, qK, gL, dH, Iw, Ix, qL, Iy, Iz, IA, IB, IC, ID, IE, IF int32
	var IG, qM, IH, II, IJ, qN, IK, gM, IL, IM, IN, IO, gN, qO, kW, IP int32
	var qP, IQ, kX, cw, IR, cx, IS, IT, IU, IV, IW, dI, IX, IY, IZ, I0 int32
	var I1, qQ, qR, qS, kY, gO, I2, I3, I4, I5, I6, I7, I8, gP, I9, Ja int32
	var qT, Jb, Jc, dJ, gQ, gR, Jd, qU, Je, qV, Jf, Jg, kZ, Jh, gS, Ji int32
	var qW, gT, Jj, Jk, qX, Jl, dK, Jm, qY, qZ, k0, k1, Jn, Jo, Jp, q0 int32
	var Jq, q1, Jr, k2, k3, k4, k5, Js, Jt, Ju, Jv, Jw, Jx, dL, Jy, Jz int32
	var JA, q2, JB, k6, JC, q3, q4, aS, q5, q6, az, q7, aw, q8, JD, JE int32
	var q9, gU, aA, JF, JG, JH, k7, gV, JI, k8, dM, JJ, k9, ra, JK, JL int32
	var la, rb, JM, JN, lb, rc, JO, JP, rd, gW, JQ, lc, re, gX, JR, JS int32
	var JT, gY, JU, gZ, JV, JW, JX, JY, JZ, ld, J0, J1, J2, g0, le, rf int32
	var J3, J4, J5, J6, J7, J8, J9, rg, Ka, Kb, lf, Kc, rh, ri, Kd, Ke int32
	var rj, Kf, Kg, Kh, Ki, Kj, Kk, Kl, lg, Km, Kn, Ko, rk, Kp, lh, Kq int32
	var rl, g1, Kr, li, g2, Ks, lj, dN, Kt, lk, rm, Ku, Kv, ll, rn, Kw int32
	var Kx, lm, ro, Ky, Kz, rp, g3, KA, ln, rq, g4, KB, KC, KD, rr, KE int32
	var lo, lp, rs, rt, g5, g6, lq, KF, ru, KG, KH, KI, KJ, KK, lr, KL int32
	var KM, KN, g7, ls, rv, KO, KP, KQ, KR, KS, KT, KU, rw, KV, KW, lt int32
	var KX, rx, ry, KY, KZ, rz, K0, K1, K2, K3, K4, K5, K6, lu, K7, K8 int32
	var K9, rA, La, lv, Lb, g8, lw, lx, ly, rB, lz, Lc, g9, Ld, Le, Lf int32
	var lA, Lg, bp, dO, rC, ha, ba, hb, rD, hc, hd, he, hf, hg, hh, Lh int32
	var rE, dP, cy, Li, Lj, Lk, rF, dQ, dR, dS, Ll, rG, Lm, Ln, lB, Lo int32
	var rH, rI, dT, rJ, Lp, Lq, Lr, Ls, rK, hi, hj, hk, Lt, rL, Lu, Lv int32
	var rM, rN, rO, dU, rP, Lw, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ int32
	var Lx, r0, r1, r2, r3, r4, Ly, Lz, aT, bq, r5, hl, ax, cz, r6, hm int32
	var cA, cB, cC, cD, cE, LA, r7, dV, cF, LB, LC, LD, r8, dW, dX, dY int32
	var LE, r9, LF, LG, lC, LH, sa, sb, hn, sc, LI, LJ, LK, LL, sd, ho int32
	var hp, hq, LM, se, LN, LO, sf, sg, sh, dZ, si, LP, lD, sj, sk, sl int32
	var sm, hr, hs, lE, LQ, d0, LR, LS, LT, aU, d1, lF, lG, d2, br, bs int32
	var bt, lH, ht, bu, aV, bv, bw, bx, by, bz, LU, LV, LW, aB, LX, LY int32
	var sn, hu, bA, lI, hv, LZ, so, L0, L2, bb, L6, hw, d3, sp, L9, lJ int32
	var lK, lL, lM, Ma, Mb, hx, hy, hz, hA, hB, hC, d4, d5, hD, d6, hE int32
	var d7, hF, hG, hH, hI, hJ, Mc, sq, sr, ss, st, lN, su, sv, sw, sx int32
	var sy, sz, sA, sB, sC, sD, sE, sF, sG, Md, hK, hL, Me, lO, d8, Mf int32
	var lP, sH, Mg, Mh, lQ, sI, Mi, Mj, lR, sJ, Mk, Ml, sK, hM, Mm, lS int32
	var sL, sM, sN, bB, bC, hN, cG, bD, bE, bF, bG, aW, bc, bH, bI, bJ int32
	var bK, bL, bM, bN, Mn, Mo, Mp, lT, Mq, d9, Mr, Ms, Mt, Mu, Mv, lU int32
	var Mw, Mx, My, al, sO, sP, Mz, MA, MB, MC, MD, ME, MF, hO, MG, MH int32
	var sQ, lV, MI, sR, hP, hQ, cH, sS, MJ, MK, sT, sU, lW, ML, sV, MM int32
	var MN, sW, MO, MP, MQ, MR, hR, sX, hS, hT, MS, lX, sY, MT, sZ, MU int32
	var MV, MW, lY, MX, MY, MZ, M0, M1, M2, lZ, M3, M4, M5, s0, M6, ea int32
	var M7, s1, s2, M8, M9, Na, Nb, Nc, l8, Nd, Ne, Nf, hU, l9, s3, Ng int32
	var Nh, Ni, Nj, Nk, Nl, Nm, s4, Nn, No, ma, Np, s5, s6, Nq, Nr, s7 int32
	var Ns, Nt, Nu, Nv, Nw, Nx, Ny, mb, Nz, NA, NB, s8, NC, hV, ND, NE int32
	var NF, s9, eb, ec, ed, ee, cI, ef, eg, eh, cJ, ei, ej, ek, el, em int32
	var en, eo, ep, NG, NH, NI, ta, NJ, NK, tb, ay, aF, aC, tc, aD, td int32
	var bd, be, te, mc, bO, ao, bP, bQ, bR, bS, bT, NL, tf, NM, hW, eq int32
	var hX, hY, NN, tg, NO, NP, er, NQ, md, th, ti, me, hZ, bU, NR, NS int32
	var NT, mf, NU, NV, NW, h0, cK, h1, NX, tj, NY, NZ, cL, N0, tk, es int32
	var N1, N2, N3, N4, N5, N6, N7, et, eu, h2, N8, tl, N9, Oa, Ob, mg int32
	var Oc, h3, Od, tm, Oe, Of, h4, Og, tn, to, tp, tq, aa, ab, Oh, f int32
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var Oi, Oj, Ok, Ol, Om, On, ac, Oo, Op, Oq int32
	var Or, tr, ts, tt, mh float64
	_ = y7
	aG = 0
	tu = m.G1
	if tu == 2 {
		goto au
	}
	H = l0
	G = l1
	B = l2
	T = l3
	y = l4
	Q = l5
	d = l6
	e = l7
	mi = aG
	h5 = aG
	mj = aG
	h6 = aG
	C = aG
	D = aG
	E = aG
	z = aG
av:
	tP = m.G1
	if tP == 2 {
		goto aw
	}
	x = aG
ax:
	tW = m.G1
	if tW == 0 {
		goto ay
	}
	ev = mi
	c = mj
az:
	tY = m.G1
	if tY == 0 {
		goto aA
	}
	R = ev
	F = h5
	A = h6
aB:
	tZ = m.G1
	if tZ == 0 {
		goto aC
	}
aD:
	t0 = m.G1
	mm = 0
	if base.B2i32(t0 == mm)|base.B2i32(x == mm) != 0 {
		goto aE
	}
	ig = R
aF:
	uz = m.G1
	if uz == 0 {
		ap = B
		am = y
		aq = ig
		ar = F
		as = A
		goto c
	}
	ih = ig
aG:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(x == 1) != 0 {
		goto aH
	}
	in = ih
aI:
	ve = m.G1
	if ve == 0 {
		ap = B
		am = y
		aq = in
		ar = F
		as = A
		goto c
	}
	io = in
aJ:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(x == 2) != 0 {
		goto aK
	}
	is = io
aL:
	vK = m.G1
	if vK == 0 {
		ap = B
		am = y
		aq = is
		ar = F
		as = A
		goto c
	}
	it = is
aM:
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(x == 3) != 0 {
		goto aN
	}
	iz = it
aO:
	wo = m.G1
	if wo == 0 {
		ap = B
		am = y
		aq = iz
		ar = F
		as = A
		goto c
	}
	iA = iz
aP:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(x == 4) != 0 {
		goto aQ
	}
	iC = iA
aR:
	wT = m.G1
	if wT == 0 {
		ap = B
		am = y
		aq = iC
		ar = F
		as = A
		goto c
	}
	iD = iC
aS:
	wU = m.G1
	if base.B2i32(wU == 0)|base.B2i32(x == 5) != 0 {
		goto aT
	}
	iH = iD
aU:
	xz = m.G1
	if xz == 0 {
		ap = B
		am = y
		aq = iH
		ar = F
		as = A
		goto c
	}
	iI = iH
aV:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(x == 6) != 0 {
		goto aW
	}
	iJ = iI
aX:
	xD = m.G1
	if xD == 0 {
		ap = B
		am = y
		aq = iJ
		ar = F
		as = A
		goto c
	}
	iK = iJ
aY:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(x == 7) != 0 {
		goto aZ
	}
	iM = iK
a0:
	ya = m.G1
	if ya == 0 {
		ap = B
		am = y
		aq = iM
		ar = F
		as = A
		goto c
	}
	nh = iM
a1:
	yb = m.G1
	if yb == 0 {
		goto a2
	}
	iN = nh
	eL = F
	eM = A
a3:
	yc = m.G1
	if yc == 0 {
		goto a4
	}
	iO = B
	eN = y
a5:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(x == 8) != 0 {
		goto a6
	}
	bX = eN
a7:
	yj = m.G1
	if yj == 0 {
		goto a8
	}
	nr = iO
	ns = bX
	nt = iN
	nu = eL
	nv = eM
a9:
	yk = m.G1
	if yk != 0 {
		goto ba
	}
	nw = 0
bb:
	ap = nr
	am = ns
	aq = nw
	ar = nu
	as = nv
c:
	yl = m.G1
	if yl == 0 {
		goto bc
	}
	eO = aq
bd:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(x == 9) != 0 {
		goto be
	}
	eP = H
bf:
	yp = m.G1
	if yp == 0 {
		goto bg
	}
	nx = eP
bh:
	ny = nx
	nz = ap
	nA = am
	nB = eO
	nC = ar
	nD = as
bi:
	yr = m.G1
	if yr == 0 {
		goto bj
	}
	bg = ny
	eQ = nz
	aX = nA
	nF = nB
	cP = nC
	eR = nD
bk:
	ys = m.G1
	if ys != 0 {
		goto bl
	}
	eS = 0
bm:
	yt = m.G1
	if base.B2i32(yt == 0)|base.B2i32(x == 10) != 0 {
		goto bn
	}
	eT = T
bo:
	yw = m.G1
	if yw == 0 {
		goto bp
	}
	eU = eQ
	iQ = eT
	eV = eS
bq:
	yy = m.G1
	if yy == 0 {
		goto br
	}
	eW = eU
	eX = iQ
bs:
	yB = m.G1
	if base.B2i32(yB == 0)|base.B2i32(x == 11) != 0 {
		goto bt
	}
	cQ = aX
bu:
	yE = m.G1
	if yE == 0 {
		goto bv
	}
	nM = bg
	nN = eW
	nO = cP
bw:
	nP = nM
	nQ = nN
	nR = eX
	nS = cQ
	nT = nO
bx:
	yF = m.G1
	if yF == 0 {
		goto by
	}
	bh = nP
	iS = nQ
	iT = nR
	bY = nS
	iU = eV
	iV = nT
	cR = eR
bz:
	yG = m.G1
	if base.B2i32(yG == 0)|base.B2i32(x == 12) != 0 {
		goto bA
	}
	aH = iV
bB:
	zk = m.G1
	if zk == 0 {
		goto bC
	}
	e0 = iS
	e1 = iT
	e2 = bY
	cT = iU
bD:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(x == 13) != 0 {
		goto bE
	}
	bZ = e2
bF:
	zq = m.G1
	if zq == 0 {
		goto bG
	}
	e3 = G
	i4 = e0
	i5 = e1
bH:
	zr = m.G1
	if zr == 0 {
		goto bI
	}
	i7 = e3
bJ:
	zs = m.G1
	if base.B2i32(zs == 0)|base.B2i32(x == 14) != 0 {
		goto bK
	}
bL:
	i8 = i7
C:
	zu = m.G1
	if zu == 0 {
		goto bM
	}
	aY = bh
	e4 = i8
	n6 = i4
	n7 = i5
	aZ = bZ
	n8 = cT
	i9 = aH
	cU = cR
bN:
	zv = m.G1
	if zv == 0 {
		goto bO
	}
	e5 = n6
	bi = n7
	e6 = Q
	b0 = n8
	e7 = i9
bP:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(x == 15) != 0 {
		goto bQ
	}
	cV = e5
bR:
	zA = m.G1
	if zA == 0 {
		goto bS
	}
	e8 = e4
	e9 = cV
	fa = e6
	a0 = e7
bT:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(x == 16) != 0 {
		goto bU
	}
	cW = e8
bV:
	zG = m.G1
	if zG == 0 {
		goto bW
	}
	fb = cW
	fc = e9
	jb = fa
bX:
	zJ = m.G1
	if base.B2i32(zJ == 0)|base.B2i32(x == 17) != 0 {
		goto bY
	}
	cX = aZ
bZ:
	zM = m.G1
	if zM == 0 {
		goto b0
	}
	aI = aY
	bj = fb
	jc = fc
	jd = bi
	bk = cX
	cY = jb
	cZ = b0
	je = a0
	bl = cU
b1:
	zN = m.G1
	if base.B2i32(zN == 0)|base.B2i32(x == 18) != 0 {
		goto b2
	}
	ad = je
b3:
	Ay = m.G1
	if Ay == 0 {
		goto b4
	}
	c4 = jc
	a1 = jd
b5:
	Az = m.G1
	if Az == 0 {
		goto b6
	}
	jo = c4
b7:
	AB = m.G1
	if base.B2i32(AB == 0)|base.B2i32(x == 19) != 0 {
		goto b8
	}
b9:
	c5 = jo
j:
	AD = m.G1
	if base.B2i32(AD == 0)|base.B2i32(x == 20) != 0 {
		goto ca
	}
	oy = c5
cb:
	A6 = m.G1
	if A6 == 0 {
		goto cc
	}
	fk = oy
	fl = bk
	fm = cY
	c6 = cZ
cd:
	A9 = m.G1
	if base.B2i32(A9 == 0)|base.B2i32(x == 21) != 0 {
		goto ce
	}
	b2 = fl
cf:
	Bc = m.G1
	if Bc == 0 {
		goto cg
	}
	fn = bj
	jq = fk
	jr = fm
ch:
	Bd = m.G1
	if Bd == 0 {
		goto ci
	}
cj:
	Be = m.G1
	if base.B2i32(Be == 0)|base.B2i32(x == 22) != 0 {
		goto ck
	}
k:
	Bg = m.G1
	if Bg == 0 {
		goto cl
	}
	aJ = aI
	a2 = fn
	aK = jq
	aL = a1
	aM = b2
	fo = jr
	js = c6
	jt = ad
	oC = bl
cm:
	Bh = m.G1
	if Bh != 0 {
		goto cn
	}
	aN = fo + 1
co:
	Bi = m.G1
	if base.B2i32(Bi == 0)|base.B2i32(x == 23) != 0 {
		goto cp
	}
	oQ = jt
cq:
	B3 = m.G1
	if B3 != 0 {
		goto cr
	}
	oR = aM
cs:
	oS = fo
	a3 = oR
	an = oQ
	jC = C
	jD = D
	jE = E
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B4 = m.G1
	if B4 == 0 {
		goto cu
	}
	db = oS
cv:
	B6 = m.G1
	if B6 == 0 {
		goto cw
	}
	dc = jC
	a4 = jD
	a5 = jE
cx:
	B7 = m.G1
	if base.B2i32(B7 == 0)|base.B2i32(x == 24) != 0 {
		goto cy
	}
	jF = db
cz:
	Ca = m.G1
	if Ca != 0 {
		goto cA
	}
	fv = base.B2i32(jF == 0)
cB:
	Cb = m.G1
	if Cb == 0 {
		goto cC
	}
	jG = fv
	fw = dc
cD:
	Cc = m.G1
	if base.B2i32(Cc == 0)|base.B2i32(x == 25) != 0 {
		goto cE
	}
	jH = jG
cF:
	Cf = m.G1
	if Cf == 0 {
		goto cG
	}
	oV = jH
	oW = fw
cH:
	Cg = m.G1
	if Cg == 0 {
		goto cI
	}
	b4 = oV
	de = oW
	a6 = a4
	a7 = a5
l:
	Ch = m.G1
	if Ch == 0 {
		goto cJ
	}
	df = b4
	b5 = de
cK:
	Cj = m.G1
	if b5 != 0 {
		goto cL
	}
	oY = 1
cM:
	if oY != 0 {
		goto cN
	}
	jJ = df
cO:
	Co = m.G1
	if base.B2i32(Co == 0)|base.B2i32(x == 27) != 0 {
		goto cP
	}
	oZ = jJ
cQ:
	Cr = m.G1
	if Cr != 0 {
		goto cR
	}
	o0 = 2
cS:
	fx = oZ
	b6 = o0
	b7 = b5
	b8 = a6
	b9 = a7
m:
	Cs = m.G1
	if Cs == 0 {
		goto cT
	}
	jM = fx
	jN = a3
cU:
	Ct = m.G1
	if Ct == 0 {
		ci = aJ
		cj = a2
		ck = aK
		cl = aL
		cm = aM
		cn = jM
		co = jN
		bo = b6
		cp = aN
		cq = b7
		cr = b8
		cs = b9
		ct = z
		goto D
	}
	W = aJ
	ai = a2
	X = aK
	Y = aL
	Z = aM
	bm = jM
	o1 = jN
	dg = b6
	jO = aN
	jP = b7
	ca = b8
	cb = b9
cV:
	Cu = m.G1
	if Cu == 0 {
		goto cW
	}
	jT = o1
	fz = jO
	fA = jP
cX:
	Cx = m.G1
	if base.B2i32(Cx == 0)|base.B2i32(x == 28) != 0 {
		goto cY
	}
	jV = dg
cZ:
	C3 = m.G1
	if C3 == 0 {
		goto c0
	}
	at = bm
	ph = jT
	pi = fz
c1:
	fD = ph
	aE = jV
	pj = pi
	pk = fA
	pl = ca
	pm = cb
	pn = z
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C4 = m.G1
	if C4 == 0 {
		goto c3
	}
	fE = fD
	a8 = pj
	au = pk
	cc = pl
	cd = pm
	av = pn
c4:
	C8 = m.G1
	if base.B2i32(C8 == 0)|base.B2i32(x == 29) != 0 {
		goto c5
	}
	fF = fE
c6:
	Db = m.G1
	if Db == 0 {
		goto c7
	}
	fG = fF
c8:
	De = m.G1
	if De == 0 {
		goto c9
	}
	jW = fG
da:
	Df = m.G1
	if base.B2i32(Df == 0)|base.B2i32(x == 30) != 0 {
		goto db
	}
	pA = jW
dc:
	D0 = m.G1
	if D0 != 0 {
		goto dd
	}
	pB = 0
de:
	j0 = pA
	aj = pB
E:
	D1 = m.G1
	if D1 == 0 {
		goto df
	}
	fT = j0
	aO = cc
	aP = cd
dg:
	D2 = m.G1
	if base.B2i32(D2 == 0)|base.B2i32(x == 31) != 0 {
		goto dh
	}
	fU = fT
di:
	D5 = m.G1
	if D5 == 0 {
		goto dj
	}
	bn = fU
	fV = a8
dk:
	D8 = m.G1
	if D8 == 0 {
		goto dl
	}
	fW = fV
dm:
	D9 = m.G1
	if base.B2i32(D9 == 0)|base.B2i32(x == 32) != 0 {
		goto dn
	}
	j4 = bn
do:
	EU = m.G1
	if EU == 0 {
		goto dp
	}
	dn = j4
	f9 = fW
F:
	EV = m.G1
	if EV == 0 {
		goto dq
	}
	cg = dn
	ga = f9
dr:
	EX = m.G1
	if EX == 0 {
		goto ds
	}
	do = ga
	gc = aO
dt:
	EY = m.G1
	if base.B2i32(EY == 0)|base.B2i32(x == 33) != 0 {
		goto du
	}
	j5 = cg
dv:
	E1 = m.G1
	if E1 == 0 {
		gt = j5
		ds = aj
		dt = do
		du = gc
		goto n
	}
	gd = j5
	ge = do
	gf = gc
G:
	E2 = m.G1
	if base.B2i32(E2 == 0)|base.B2i32(x == 34) != 0 {
		goto dw
	}
	pV = gd
dx:
	FN = m.G1
	if FN != 0 {
		goto dy
	}
	pW = 2
dz:
	gt = pV
	ds = pW
	dt = ge
	du = gf
n:
	FO = m.G1
	if FO == 0 {
		goto dA
	}
	pX = gt
dB:
	ci = W
	cj = ai
	ck = X
	cl = Y
	cm = Z
	cn = at
	co = pX
	bo = ds
	cp = dt
	cq = au
	cr = du
	cs = aP
	ct = av
D:
	FQ = m.G1
	if FQ == 0 {
		goto dC
	}
	ka = ci
	kb = cj
	kc = ck
	kd = cl
	ke = cm
	kf = cn
	kg = co
	kh = bo
	ki = cp
	kj = cq
	kk = cr
	kl = cs
	km = ct
H:
	FR = m.G1
	if FR == 0 {
		goto dD
	}
	ak = ka
	I = kb
	dv = kc
	U = kd
	J = ke
	dw = kf
	dx = kg
	ah = kh
	K = ki
	L = kj
	N = kk
	O = kl
	P = km
o:
	FS = m.G1
	if FS != 0 {
		goto dE
	}
	gu = base.B2i32(dv != 1)
dF:
	FT = m.G1
	if FT == 0 {
		goto dG
	}
	dy = gu
	S = dw
	aQ = dx
dH:
	FV = m.G1
	if FV == 0 {
		goto dI
	}
	gw = dy
dJ:
	FW = m.G1
	if base.B2i32(FW == 0)|base.B2i32(x == 35) != 0 {
		goto dK
	}
	kv = aQ
dL:
	GH = m.G1
	if GH == 0 {
		aS = ak
		q5 = gw
		q6 = U
		az = kv
		goto dM
	}
	qc = gw
	qd = kv
dN:
	GI = m.G1
	if GI == 0 {
		goto dO
	}
	kB = qc
	kC = qd
dP:
	GS = m.G1
	if base.B2i32(GS == 0)|base.B2i32(x == 36) != 0 {
		goto dQ
	}
	dE = kC
dR:
	Hr = m.G1
	if Hr == 0 {
		goto dS
	}
	gI = kB
dT:
	HB = m.G1
	if base.B2i32(HB == 0)|base.B2i32(x == 37) != 0 {
		goto dU
	}
	kU = gI
dV:
	Id = m.G1
	if Id == 0 {
		eb = ak
		ec = I
		ed = kU
		ee = U
		cI = J
		ef = S
		eg = d
		eh = e
		cJ = dE
		ei = ah
		ej = x
		ek = c
		el = K
		em = L
		en = N
		eo = O
		ep = P
		goto p
	}
	dG = kU
	a9 = dE
I:
	Ie = m.G1
	if base.B2i32(Ie == 0)|base.B2i32(x == 38) != 0 {
		goto dW
	}
	gM = ak
dX:
	IL = m.G1
	if IL == 0 {
		goto dY
	}
dZ:
	IM = m.G1
	if base.B2i32(IM == 0)|base.B2i32(x == 39) != 0 {
		goto d0
	}
d1:
	IO = m.G1
	if IO == 0 {
		goto d2
	}
	gN = gM
	qO = dG
	kW = a9
d3:
	IP = m.G1
	if IP == 0 {
		goto d4
	}
	kX = qO
	cw = U
d5:
	IR = m.G1
	if base.B2i32(IR == 0)|base.B2i32(x == 40) != 0 {
		goto d6
	}
	k6 = kW
d7:
	JC = m.G1
	if JC == 0 {
		goto d8
	}
	q4 = kX
d9:
	aS = gN
	q5 = q4
	q6 = cw
	az = k6
dM:
	q7 = q5
	aw = q6
	q8 = ah
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JD = m.G1
	if JD == 0 {
		goto eb
	}
	gU = q7
	aA = q8
ec:
	JF = m.G1
	if JF == 0 {
		goto ed
	}
	gX = gU
ee:
	JR = m.G1
	if base.B2i32(JR == 0)|base.B2i32(x == 41) != 0 {
		goto ef
	}
	gY = gX
eg:
	JU = m.G1
	if base.B2i32(JU == 0)|base.B2i32(x == 42) != 0 {
		goto eh
	}
	lh = aA
ei:
	Kq = m.G1
	if Kq == 0 {
		bB = aS
		bC = I
		hN = gY
		cG = aw
		bD = J
		bE = S
		bF = d
		bG = e
		aW = az
		bc = lh
		bH = x
		bI = c
		bJ = K
		bK = L
		bL = N
		bM = O
		bN = P
		goto J
	}
	rl = gY
	g1 = lh
ej:
	Kr = m.G1
	if Kr == 0 {
		goto ek
	}
	g4 = rl
el:
	KB = m.G1
	if base.B2i32(KB == 0)|base.B2i32(x == 43) != 0 {
		goto em
	}
	rr = g4
en:
	KE = m.G1
	if KE == 0 {
		goto eo
	}
	rs = rr
	rt = aw
ep:
	g5 = rs
	g6 = rt
	lq = g1
eq:
	KF = m.G1
	if base.B2i32(KF == 0)|base.B2i32(x == 44) != 0 {
		goto er
	}
	lv = lq
es:
	Lb = m.G1
	if Lb == 0 {
		bB = aS
		bC = I
		hN = g5
		cG = g6
		bD = J
		bE = S
		bF = d
		bG = e
		aW = az
		bc = lv
		bH = x
		bI = c
		bJ = K
		bK = L
		bL = N
		bM = O
		bN = P
		goto J
	}
	g8 = aS
	lw = g5
	lx = g6
	ly = S
	rB = az
	lz = lv
et:
	Lc = m.G1
	if Lc != 0 {
		goto eu
	}
	g9 = 0
ev:
	Ld = m.G1
	if base.B2i32(Ld == 0)|base.B2i32(x == 45) != 0 {
		goto ew
	}
	lA = g8
ex:
	Lg = m.G1
	if Lg == 0 {
		goto ey
	}
	bp = lA
	dO = I
	rC = lw
	ha = lx
	ba = J
	hb = ly
	rD = g9
	hc = lz
	hd = K
	he = L
	hf = N
	hg = O
	hh = P
ez:
	Lh = m.G1
	if Lh == 0 {
		goto eA
	}
	dP = rC
	cy = rD
eB:
	Li = m.G1
	if Li == 0 {
		goto eC
	}
	dQ = dP
	dR = ha
	dS = hc
eD:
	Ll = m.G1
	if base.B2i32(Ll == 0)|base.B2i32(x == 46) != 0 {
		goto eE
	}
	lB = ba
eF:
	Lo = m.G1
	if Lo == 0 {
		rN = dQ
		rO = dR
		dU = lB
		rP = dS
		goto eG
	}
	rH = dQ
	rI = dR
	dT = lB
	rJ = dS
eH:
	Lp = m.G1
	if Lp == 0 {
		goto eI
	}
	hi = rH
	hj = rI
	hk = rJ
eJ:
	Lt = m.G1
	if base.B2i32(Lt == 0)|base.B2i32(x == 47) != 0 {
		goto eK
	}
	rM = dT
eL:
	rN = hi
	rO = hj
	dU = rM
	rP = hk
eG:
	Lw = m.G1
	if Lw == 0 {
		goto eM
	}
	rT = bp
	rU = rN
eN:
	rV = rT
	rW = rU
	rX = rO
	rY = dU
	rZ = rP
eO:
	Lx = m.G1
	if Lx == 0 {
		goto eP
	}
	aT = rV
	bq = dO
	r5 = rW
	hl = rX
	ax = rY
	cz = hb
	r6 = cy
	hm = rZ
	cA = hd
	cB = he
	cC = hf
	cD = hg
	cE = hh
eQ:
	LA = m.G1
	if LA == 0 {
		goto eR
	}
	dV = r5
	cF = r6
eS:
	LB = m.G1
	if LB == 0 {
		goto eT
	}
	dW = dV
	dX = hl
	dY = hm
eU:
	LE = m.G1
	if base.B2i32(LE == 0)|base.B2i32(x == 48) != 0 {
		goto eV
	}
	lC = cF
eW:
	LH = m.G1
	if LH == 0 {
		sg = dW
		sh = dX
		dZ = lC
		si = dY
		goto eX
	}
	sa = dW
	sb = dX
	hn = lC
	sc = dY
eY:
	LI = m.G1
	if LI == 0 {
		goto eZ
	}
	ho = sa
	hp = sb
	hq = sc
e0:
	LM = m.G1
	if base.B2i32(LM == 0)|base.B2i32(x == 49) != 0 {
		goto e1
	}
	sf = hn
e2:
	sg = ho
	sh = hp
	dZ = sf
	si = hq
eX:
	LP = m.G1
	if LP == 0 {
		goto e3
	}
	sk = sg
	sl = si
e4:
	sm = sk
	hr = sh
	hs = dZ
	lE = sl
e5:
	LQ = m.G1
	if LQ != 0 {
		goto e6
	}
	d0 = c + 192
e7:
	LR = m.G1
	if base.B2i32(LR == 0)|base.B2i32(x == 50) != 0 {
		goto e8
	}
e9:
	LT = m.G1
	if LT == 0 {
		goto fa
	}
	aU = aT
	d1 = bq
	lF = d0
	lG = hr
	d2 = ax
	br = cz
	bs = d
	bt = e
	lH = hs
	ht = lE
	bu = x
	aV = c
	bv = cA
	bw = cB
	bx = cC
	by = cD
	bz = cE
fb:
	LU = m.G1
	if base.B2i32(LU == 0)|base.B2i32(bu == 51) != 0 {
		goto fc
	}
	aB = ht
fd:
	LX = m.G1
	if LX == 0 {
		goto fe
	}
	hu = lF
	bA = lG
	lI = d2
	hv = lH
ff:
	LZ = m.G1
	if base.B2i32(LZ == 0)|base.B2i32(bu == 52) != 0 {
		goto fg
	}
	bb = lI
fh:
	L6 = m.G1
	if L6 == 0 {
		goto fi
	}
	lK = d1
	lL = hu
	lM = hv
fj:
	Ma = m.G1
	if base.B2i32(Ma == 0)|base.B2i32(bu == 53) != 0 {
		goto fk
	}
fl:
	hx = aU
	hy = lK
	hz = lL
	hA = bA
	hB = bb
	hC = br
	d4 = bs
	d5 = bt
	hD = lM
	d6 = aB
	hE = bu
	d7 = aV
	hF = bv
	hG = bw
	hH = bx
	hI = by
	hJ = bz
q:
	Mc = m.G1
	if Mc == 0 {
		goto fm
	}
	sr = hx
	ss = hy
	st = hz
	lN = hA
	su = hB
	sv = hC
	sw = d4
	sx = d5
	sy = hD
	sz = d6
	sA = hE
	sB = d7
	sC = hF
	sD = hG
	sE = hH
	sF = hI
	sG = hJ
fn:
	Md = m.G1
	if Md == 0 {
		goto fo
	}
	sM = st
	sN = sz
fp:
	bB = sr
	bC = ss
	hN = sM
	cG = lN
	bD = su
	bE = sv
	bF = sw
	bG = sx
	aW = sy
	bc = sN
	bH = sA
	bI = sB
	bJ = sC
	bK = sD
	bL = sE
	bM = sF
	bN = sG
J:
	Mn = m.G1
	if base.B2i32(Mn == 0)|base.B2i32(bH == 54) != 0 {
		goto fq
	}
	lT = hN
fr:
	Mq = m.G1
	if base.B2i32(Mq == 0)|base.B2i32(bH == 55) != 0 {
		goto fs
	}
	ea = lT
ft:
	M7 = m.G1
	if base.B2i32(M7 == 0)|base.B2i32(bH == 56) != 0 {
		goto fu
	}
	hV = cG
fv:
	ND = m.G1
	if base.B2i32(ND == 0)|base.B2i32(bH == 57) != 0 {
		goto fw
	}
	s9 = aW
fx:
	eb = bB
	ec = bC
	ed = ea
	ee = hV
	cI = bD
	ef = bE
	eg = bF
	eh = bG
	cJ = s9
	ei = bc
	ej = bH
	ek = bI
	el = bJ
	em = bK
	en = bL
	eo = bM
	ep = bN
p:
	NG = m.G1
	if base.B2i32(NG == 0)|base.B2i32(ej == 58) != 0 {
		goto fy
	}
	ta = ed
fz:
	NJ = m.G1
	if NJ == 0 {
		goto fA
	}
	tb = ei
fB:
	ay = eb
	aF = ec
	aC = ta
	tc = ee
	aD = cI
	td = ef
	bd = eg
	be = eh
	te = cJ
	mc = tb
	bO = ej
	ao = ek
	bP = el
	bQ = em
	bR = en
	bS = eo
	bT = ep
fC:
	NL = m.G1
	if NL == 0 {
		goto fD
	}
	hW = tc
	eq = td
	hX = te
	hY = mc
fE:
	NN = m.G1
	if base.B2i32(NN == 0)|base.B2i32(bO == 59) != 0 {
		goto fF
	}
	er = hX
fG:
	NQ = m.G1
	if NQ == 0 {
		goto fH
	}
	me = hW
	hZ = er
	bU = hY
fI:
	NR = m.G1
	if base.B2i32(NR == 0)|base.B2i32(bO == 60) != 0 {
		goto fJ
	}
	mf = me
fK:
	NU = m.G1
	if NU == 0 {
		goto fL
	}
	h0 = mf
	cK = eq
	h1 = hZ
fM:
	NX = m.G1
	if base.B2i32(NX == 0)|base.B2i32(bO == 61) != 0 {
		goto fN
	}
	cL = h1
fO:
	N0 = m.G1
	if N0 == 0 {
		goto fP
	}
	es = h0
fQ:
	N1 = m.G1
	if N1 == 0 {
		goto fR
	}
fS:
	N2 = m.G1
	if base.B2i32(N2 == 0)|base.B2i32(bO == 62) != 0 {
		goto fT
	}
r:
	N4 = m.G1
	if N4 == 0 {
		goto fU
	}
	et = aD
	eu = cL
	h2 = bU
fV:
	N8 = m.G1
	if et != 0 {
		goto fW
	}
	tl = 1
fX:
	if tl != 0 {
		goto fY
	}
	h3 = et
fZ:
	Od = m.G1
	if base.B2i32(Od == 0)|base.B2i32(bO == 64) != 0 {
		goto f0
	}
	h4 = h3
f1:
	Og = m.G1
	if Og == 0 {
		goto f2
	}
	tq = eu
f3:
	aa = tq
	ab = ao
b:
	Oh = m.G1
	if Oh == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx + -64
	ty = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ty)))
	tz = *(*int32)(unsafe.Add(a, uint32(V)))
	tA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	tB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	tC = *(*int32)(unsafe.Add(a, uint32(V)+16))
	tD = *(*int32)(unsafe.Add(a, uint32(V)+20))
	tE = *(*int32)(unsafe.Add(a, uint32(V)+24))
	tF = *(*int32)(unsafe.Add(a, uint32(V)+28))
	tG = *(*int32)(unsafe.Add(a, uint32(V)+32))
	tH = *(*int32)(unsafe.Add(a, uint32(V)+36))
	tI = *(*int32)(unsafe.Add(a, uint32(V)+40))
	tJ = *(*int32)(unsafe.Add(a, uint32(V)+44))
	tK = *(*int32)(unsafe.Add(a, uint32(V)+48))
	tL = *(*int32)(unsafe.Add(a, uint32(V)+52))
	tM = *(*int32)(unsafe.Add(a, uint32(V)+56))
	tN = *(*int32)(unsafe.Add(a, uint32(V)+60))
	tO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	H = tz
	G = tO
	B = tA
	T = tB
	y = tC
	Q = tD
	d = tE
	e = tF
	mi = tG
	h5 = tH
	mj = tI
	h6 = tJ
	C = tK
	D = tL
	E = tM
	z = tN
	goto av
a:
	Oi = m.G2
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)))
	*(*int32)(unsafe.Add(a, uint32(Oj))) = w
	Ok = m.G2
	Ol = m.G2
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)))
	*(*int32)(unsafe.Add(a, uint32(Ok))) = Om + 4
	On = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(On)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(ac)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(ac)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+60)) = v
	Oo = m.G2
	Op = m.G2
	Oq = *(*int32)(unsafe.Add(a, uint32(Op)))
	*(*int32)(unsafe.Add(a, uint32(Oo))) = Oq - -64
	m.StepsLeft = b
	return 0
aw:
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS - 4
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	x = tV
	goto ax
ay:
	tX = m.G0
	bV = tX - 208
	m.G0 = bV
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(bV)+200)) = mk
	*(*int64)(unsafe.Add(a, uint32(bV)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(bV)+204)) = bV + 192
	ev = base.B2i32(y == mk)
	c = bV
	goto az
aA:
	if ev != 0 {
		iN = ev
		eL = h5
		eM = h6
		goto a3
	}
	ml = *(*int32)(unsafe.Add(a, uint32(y)))
	R = 6
	F = ml
	A = int32(uint32(ml)>>8)&127 - 43
	goto aB
aC:
	switch A {
	case 0:
		aJ = H
		a2 = G
		aK = B
		aL = T
		aM = y
		fo = Q
		js = R
		jt = F
		oC = A
		goto cm
	case 1:
		aI = H
		bj = G
		jc = B
		jd = T
		bk = y
		cY = Q
		cZ = R
		je = F
		bl = A
		goto b1
	case 2:
		W = H
		ai = G
		X = B
		Y = T
		Z = y
		bm = Q
		o1 = R
		dg = F
		jO = A
		jP = C
		ca = D
		cb = E
		goto cV
	default:
		ak = H
		I = G
		dv = B
		U = T
		J = y
		dw = Q
		dx = R
		ah = F
		K = A
		L = C
		N = D
		O = E
		P = z
		goto o
	case 16:
		it = R
		goto aM
	case 17:
		iA = R
		goto aP
	case 18:
		iD = R
		goto aS
	case 19:
		iI = R
		goto aV
	case 20:
		bh = H
		iS = B
		iT = T
		bY = y
		iU = R
		iV = F
		cR = A
		goto bz
	case 21:
		bg = H
		eQ = B
		aX = y
		nF = R
		cP = F
		eR = A
		goto bk
	case 25:
		ih = R
		goto aG
	case 52:
		nh = R
		goto a1
	case 53:
		ap = B
		am = y
		aq = R
		ar = F
		as = A
		goto c
	case 54:
		nr = B
		ns = y
		nt = R
		nu = F
		nv = A
		goto a9
	case 58:
	case 66:
		io = R
		goto aJ
	case 67:
		aY = H
		e4 = G
		n6 = B
		n7 = T
		aZ = y
		n8 = R
		i9 = F
		cU = A
		goto bN
	case 68:
		iK = R
		goto aY
	}
	goto aD
aE:
	h7 = 0
	t1 = m.G1
	if t1 == 2 {
		goto f5
	}
	h9 = y
	mn = h7
	mo = h7
f6:
	t9 = m.G1
	if t9 == 2 {
		goto f7
	}
	mp = h7
f8:
	ug = m.G1
	if ug == 0 {
		goto f9
	}
	ew = h9
	ib = mn
	ic = mo
ga:
	uk = m.G1
	mq = 0
	if base.B2i32(uk == mq)|base.B2i32(mp == mq) != 0 {
		goto gb
	}
	ex = ew
gc:
	un = m.G1
	if un == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	uy = m.G1
	if uy == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = R
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 0
		goto a
	}
	ig = ie
	goto aF
f5:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 12
	t5 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t6 = *(*int32)(unsafe.Add(a, uint32(h8)))
	t7 = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	t8 = *(*int32)(unsafe.Add(a, uint32(h8)+8))
	h9 = t6
	mn = t8
	mo = t7
	goto f6
ge:
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = 0
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 4
	uu = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ew
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = ic
	*(*int32)(unsafe.Add(a, uint32(id)+8)) = ib
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux + 12
	ie = 0
	goto s
f7:
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc - 4
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	mp = uf
	goto f8
f9:
	ia = *(*int32)(unsafe.Add(a, uint32(h9+24)))
	uh = *(*int32)(unsafe.Add(a, uint32(ia+12)))
	ui = *(*int32)(unsafe.Add(a, uint32(ia+8)))
	uj = *(*int32)(unsafe.Add(a, uint32(ia+4)))
	ew = uj
	ib = ui
	ic = uh
	goto ga
gb:
	m.StepsLeft = b - 1
	ul = Fn7827(m, ic, ib, ew)
	a = m.M
	b = m.StepsLeft
	um = m.G1
	if um == 1 {
		goto ge
	}
	ex = ul
	goto gc
gd:
	if ex&1 == 0 {
		m.StepsLeft = b - 1
		uo = Fn7835(m, ex)
		a = m.M
		b = m.StepsLeft
		ie = uo
		goto s
	}
	ie = ex<<8 | 14
	goto s
aH:
	ey = 0
	uB = m.G1
	if uB == 2 {
		goto gf
	}
	cM = y
	mr = ey
	ms = ey
	mt = ey
gg:
	uK = m.G1
	if uK == 2 {
		goto gh
	}
	ii = ey
gi:
	uR = m.G1
	if uR == 0 {
		goto gj
	}
	eA = mr
	ik = ms
	il = mt
gk:
	uV = m.G1
	mu = 0
	if base.B2i32(uV == mu)|base.B2i32(ii == mu) != 0 {
		goto gl
	}
	im = eA
gm:
	uY = m.G1
	if uY == 0 {
		goto gn
	}
	eB = cM
gp:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(ii == 1) != 0 {
		goto gq
	}
	mx = eB
gr:
	u3 = m.G1
	if u3 == 0 {
		goto gs
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	mC = 1
	vd = m.G1
	if vd == mC {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = ih
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = mC
		goto a
	}
	in = mB
	goto aI
gf:
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE - 16
	uF = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(uF)))
	uG = *(*int32)(unsafe.Add(a, uint32(ez)))
	uH = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	uI = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	uJ = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	cM = uG
	mr = uJ
	ms = uH
	mt = uI
	goto gg
L:
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = mA
	u6 = m.G2
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = u8 + 4
	u9 = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = my
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = mz
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = ik
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = il
	va = m.G2
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(va))) = vc + 16
	mB = 0
	goto K
gh:
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN - 4
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	ii = uQ
	goto gi
gj:
	ij = *(*int32)(unsafe.Add(a, uint32(cM+24)))
	uS = *(*int32)(unsafe.Add(a, uint32(ij+12)))
	uT = *(*int32)(unsafe.Add(a, uint32(ij+8)))
	uU = *(*int32)(unsafe.Add(a, uint32(ij+4)))
	eA = uU
	ik = uS
	il = uT
	goto gk
gl:
	m.StepsLeft = b - 1
	uW = Fn7436(m, ik, il, eA)
	a = m.M
	b = m.StepsLeft
	uX = m.G1
	if uX == 1 {
		my = cM
		mz = eA
		mA = 0
		goto L
	}
	im = uW
	goto gm
gn:
	uZ = *(*int32)(unsafe.Add(a, uint32(cM+28)))
	eB = uZ
	goto gp
gq:
	mv = 0
	m.StepsLeft = b - 1
	u1 = Fn6865(m, im, eB, mv, mv)
	a = m.M
	b = m.StepsLeft
	mw = 1
	u2 = m.G1
	if u2 == mw {
		my = eB
		mz = im
		mA = mw
		goto L
	}
	mx = u1
	goto gr
gs:
	mB = mx
	goto K
aK:
	vg = m.G1
	if vg == 2 {
		goto gt
	}
	ip = y
gu:
	vn = m.G1
	if vn == 2 {
		goto gv
	}
	mD = 0
gw:
	vu = m.G1
	if vu == 0 {
		goto gx
	}
	eD = ip
gy:
	vv = m.G1
	mF = 0
	if base.B2i32(vv == mF)|base.B2i32(mD == mF) != 0 {
		goto gz
	}
	mG = eD
gA:
	vy = m.G1
	if vy == 0 {
		goto gB
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	vJ = m.G1
	if vJ == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = io
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 2
		goto a
	}
	is = ir
	goto aL
gt:
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj - 4
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	ip = vm
	goto gu
gC:
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = 0
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	mH = 4
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD + mH
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = eD
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI + mH
	ir = 0
	goto t
gv:
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq - 4
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	mD = vt
	goto gw
gx:
	iq = *(*int32)(unsafe.Add(a, uint32(ip+4)))
	if !(0 <= iq+1073741824) {
		eD = iq
		goto gy
	}
	mE = 1
	ir = iq<<(uint(mE)%32) | mE
	goto t
gz:
	m.StepsLeft = b - 1
	vw = Fn3164(m, eD)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		goto gC
	}
	mG = vw
	goto gA
gB:
	ir = mG
	goto t
aN:
	iu = 0
	vM = m.G1
	if vM == 2 {
		goto gD
	}
	bW = y
	mI = iu
	mJ = iu
gE:
	vU = m.G1
	if vU == 2 {
		goto gF
	}
	iw = iu
gG:
	v1 = m.G1
	if v1 == 0 {
		goto gH
	}
	eE = mI
	ix = mJ
gI:
	v4 = m.G1
	mK = 0
	if base.B2i32(v4 == mK)|base.B2i32(iw == mK) != 0 {
		goto gJ
	}
	cN = eE
gK:
	v7 = m.G1
	v8 = m.G1
	if v8 != 0 {
		goto gL
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	mL = base.B2i32(v9 == 0)
gM:
	if mL != 0 {
		goto gN
	}
	mM = 1
gO:
	if mM != 0 {
		goto gP
	}
	mP = cN
gQ:
	wd = m.G1
	if wd == 0 {
		goto gR
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	wn = m.G1
	if wn == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = it
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 3
		goto a
	}
	iz = mS
	goto aO
gD:
	vN = m.G2
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = vP - 12
	vQ = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(vQ)))
	vR = *(*int32)(unsafe.Add(a, uint32(iv)))
	vS = *(*int32)(unsafe.Add(a, uint32(iv)+8))
	vT = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	bW = vR
	mI = vT
	mJ = vS
	goto gE
N:
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = mR
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi + 4
	wj = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bW
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = mQ
	*(*int32)(unsafe.Add(a, uint32(iy)+8)) = ix
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm + 12
	mS = 0
	goto M
gF:
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX - 4
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	iw = v0
	goto gG
gH:
	v2 = *(*int32)(unsafe.Add(a, uint32(bW+32)))
	v3 = *(*int32)(unsafe.Add(a, uint32(bW+24)))
	eE = v3
	ix = v2
	goto gI
gJ:
	m.StepsLeft = b - 1
	v5 = Fn3175(m, eE, ix)
	a = m.M
	b = m.StepsLeft
	v6 = m.G1
	if v6 == 1 {
		mQ = eE
		mR = 0
		goto N
	}
	cN = v5
	goto gK
gL:
	mL = bW
	goto gM
gN:
	mM = v7
	goto gO
gP:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(iw == 1) != 0 {
		goto gS
	}
	mO = cN
gT:
	mP = mO
	goto gQ
gS:
	m.StepsLeft = b - 1
	wb = Fn7141(m, cN)
	a = m.M
	b = m.StepsLeft
	mN = 1
	wc = m.G1
	if wc == mN {
		mQ = cN
		mR = mN
		goto N
	}
	mO = wb
	goto gT
gR:
	mS = mP
	goto M
aQ:
	wq = m.G1
	if wq == 2 {
		goto gU
	}
	eF = y
	tr = float64(0)
gV:
	ww = m.G1
	if ww == 2 {
		goto gW
	}
	mU = 0
gX:
	wD = m.G1
	if wD == 0 {
		goto gY
	}
	iB = eF
	mh = tr
gZ:
	wF = m.G1
	mW = 0
	if base.B2i32(wF == mW)|base.B2i32(mU == mW) != 0 {
		goto g0
	}
	mX = iB
g1:
	wI = m.G1
	if wI == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wS = m.G1
	if wS == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = iA
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 4
		goto a
	}
	iC = mZ
	goto aR
gU:
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt - 12
	wu = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(wu)))
	wv = *(*int32)(unsafe.Add(a, uint32(mT)))
	Or = *(*float64)(unsafe.Add(a, uint32(mT)+4))
	eF = wv
	tr = Or
	goto gV
g3:
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = 0
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 4
	wO = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = iB
	*(*float64)(unsafe.Add(a, uint32(mY)+4)) = mh
	wP = m.G2
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = wR + 12
	mZ = 0
	goto O
gW:
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz - 4
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	mU = wC
	goto gX
gY:
	wE = *(*int32)(unsafe.Add(a, uint32(eF+24)))
	m.StepsLeft = b - 1
	ts = Fn8304(m, wE, 0)
	a = m.M
	b = m.StepsLeft
	mV = *(*int32)(unsafe.Add(a, uint32(eF+28)))
	if mV != 0 {
		goto g4
	}
	tt = ts
g5:
	iB = mV
	mh = tt
	goto gZ
g4:
	tt = base.F64_neg(ts)
	goto g5
g0:
	m.StepsLeft = b - 1
	wG = Fn5779(m, mh)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		goto g3
	}
	mX = wG
	goto g1
g2:
	mZ = mX
	goto O
aT:
	eG = 0
	wV = m.G1
	if wV == 2 {
		goto g6
	}
	bf = y
	m0 = eG
	m1 = eG
	m2 = eG
g7:
	w4 = m.G1
	if w4 == 2 {
		goto g8
	}
	iE = eG
g9:
	xb = m.G1
	if xb == 0 {
		goto ha
	}
	eI = m0
	iF = m1
	iG = m2
hb:
	xf = m.G1
	m3 = 0
	if base.B2i32(xf == m3)|base.B2i32(iE == m3) != 0 {
		goto hc
	}
	cO = eI
hd:
	xi = m.G1
	xj = m.G1
	if xj != 0 {
		goto he
	}
	xk = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	m4 = base.B2i32(xk == 0)
hf:
	if m4 != 0 {
		goto hg
	}
	m5 = 1
hh:
	if m5 != 0 {
		goto hi
	}
	m8 = cO
hj:
	xo = m.G1
	if xo == 0 {
		goto hk
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	xy = m.G1
	if xy == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = iD
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 5
		goto a
	}
	iH = nb
	goto aU
g6:
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY - 16
	wZ = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w0 = *(*int32)(unsafe.Add(a, uint32(eH)))
	w1 = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	w2 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	w3 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	bf = w0
	m0 = w3
	m1 = w1
	m2 = w2
	goto g7
Q:
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = na
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 4
	xu = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bf
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = m9
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = iF
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = iG
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 16
	nb = 0
	goto P
g8:
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 - 4
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	iE = xa
	goto g9
ha:
	xc = *(*int32)(unsafe.Add(a, uint32(bf+32)))
	xd = *(*int32)(unsafe.Add(a, uint32(bf+36)))
	xe = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	eI = xe
	iF = xc
	iG = xd
	goto hb
hc:
	m.StepsLeft = b - 1
	xg = Fn7144(m, eI, iF, iG)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == 1 {
		m9 = eI
		na = 0
		goto Q
	}
	cO = xg
	goto hd
he:
	m4 = bf
	goto hf
hg:
	m5 = xi
	goto hh
hi:
	xl = m.G1
	if base.B2i32(xl == 0)|base.B2i32(iE == 1) != 0 {
		goto hl
	}
	m7 = cO
hm:
	m8 = m7
	goto hj
hl:
	m.StepsLeft = b - 1
	xm = Fn7141(m, cO)
	a = m.M
	b = m.StepsLeft
	m6 = 1
	xn = m.G1
	if xn == m6 {
		m9 = cO
		na = m6
		goto Q
	}
	m7 = xm
	goto hm
hk:
	nb = m8
	goto P
aW:
	m.StepsLeft = b - 1
	xB = Fn7145(m, y)
	a = m.M
	b = m.StepsLeft
	xC = m.G1
	if xC == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = iI
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 6
		goto a
	}
	iJ = xB
	goto aX
aZ:
	xF = m.G1
	if xF == 2 {
		goto hn
	}
	iL = y
ho:
	xM = m.G1
	if xM == 2 {
		goto hp
	}
	nc = 0
hq:
	xT = m.G1
	if xT == 0 {
		goto hr
	}
	eK = iL
hs:
	xV = m.G1
	nd = 0
	if base.B2i32(xV == nd)|base.B2i32(nc == nd) != 0 {
		goto ht
	}
	ne = eK
hu:
	xY = m.G1
	if xY == 0 {
		goto hv
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	x9 = m.G1
	if x9 == 1 {
		f = H
		g = G
		h = B
		i = T
		j = y
		k = Q
		l = d
		n = e
		o = iK
		p = F
		q = c
		r = A
		s = C
		t = D
		u = E
		v = z
		w = 7
		goto a
	}
	iM = ng
	goto a0
hn:
	xG = m.G2
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xI - 4
	xJ = m.G2
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)))
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	iL = xL
	goto ho
hw:
	xZ = m.G2
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = 0
	x1 = m.G2
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	nf = 4
	*(*int32)(unsafe.Add(a, uint32(x1))) = x3 + nf
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = eK
	x6 = m.G2
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(x6))) = x8 + nf
	ng = 0
	goto R
hp:
	xN = m.G2
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = xP - 4
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	nc = xS
	goto hq
hr:
	xU = *(*int32)(unsafe.Add(a, uint32(iL+24)))
	eK = xU
	goto hs
ht:
	m.StepsLeft = b - 1
	xW = Fn3457(m, eK)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		goto hw
	}
	ne = xW
	goto hu
hv:
	ng = ne
	goto R
a2:
	ap = B
	am = y
	aq = 2
	ar = F
	as = A
	goto c
a4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	yd = *(*int32)(unsafe.Add(a, uint32(H+8)))
	ni = yd - -64
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	if nj != 0 {
		goto hx
	}
	ye = *(*int32)(unsafe.Add(a, uint32(H+4)))
	nk = ye + 36
	yf = *(*int32)(unsafe.Add(a, uint32(nk)))
	nl = nk
	nm = yf
hy:
	iO = nl
	eN = nm
	goto a5
hx:
	nl = ni
	nm = nj
	goto hy
a6:
	nn = 0
	m.StepsLeft = b - 1
	yh = Fn5305(m, H, eN, -1, 14, nn, nn)
	a = m.M
	b = m.StepsLeft
	yi = m.G1
	if yi == 1 {
		f = H
		g = G
		h = iO
		i = T
		j = eN
		k = Q
		l = d
		n = e
		o = iN
		p = eL
		q = c
		r = eM
		s = C
		t = D
		u = E
		v = z
		w = 8
		goto a
	}
	bX = yh
	goto a7
a8:
	no = bX + 8
	np = G + 12
	iP = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = iP
	*(*int32)(unsafe.Add(a, uint32(np))) = bX
	nq = iP + 4
	*(*int32)(unsafe.Add(a, uint32(nq))) = bX
	ny = nq
	nz = no
	nA = bX
	nB = iP
	nC = eL
	nD = eM
	goto bi
ba:
	nw = nt
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	eO = 0
	goto bd
be:
	m.StepsLeft = b - 1
	yn = Fn5312(m, H, G, am, 0)
	a = m.M
	b = m.StepsLeft
	yo = m.G1
	if yo == 1 {
		f = H
		g = G
		h = ap
		i = T
		j = am
		k = Q
		l = d
		n = e
		o = eO
		p = ar
		q = c
		r = as
		s = C
		t = D
		u = E
		v = z
		w = 9
		goto a
	}
	eP = yn
	goto bf
bg:
	yq = base.B2i32(eP == 0)
	if eP == 0 {
		aa = eO
		ab = c
		goto b
	}
	nx = yq
	goto bh
bj:
	nE = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = nE
	aa = nE
	ab = c
	goto b
bl:
	eS = nF
	goto bm
bn:
	m.StepsLeft = b - 1
	yu = Fn5312(m, bg, G, aX, 0)
	a = m.M
	b = m.StepsLeft
	yv = m.G1
	if yv == 1 {
		f = bg
		g = G
		h = eQ
		i = T
		j = aX
		k = Q
		l = d
		n = e
		o = eS
		p = cP
		q = c
		r = eR
		s = C
		t = D
		u = E
		v = z
		w = 10
		goto a
	}
	eT = yu
	goto bo
bp:
	yx = base.B2i32(eT == 0)
	if eT == 0 {
		aa = eS
		ab = c
		goto b
	}
	nG = 1
	eU = base.B2i32(eQ != nG)
	iQ = yx
	eV = nG
	goto bq
br:
	if eU != 0 {
		nP = bg
		nQ = eU
		nR = iQ
		nS = aX
		nT = cP
		goto bx
	}
	yz = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	yA = *(*int32)(unsafe.Add(a, uint32(aX)))
	eW = yA >> 15
	eX = yz
	goto bs
bt:
	nH = 1
	nI = 0
	m.StepsLeft = b - 1
	yC = Fn5346(m, bg, eW, eX, 133, nH, nI, 33, nI)
	a = m.M
	b = m.StepsLeft
	yD = m.G1
	if yD == nH {
		f = bg
		g = G
		h = eW
		i = eX
		j = aX
		k = Q
		l = d
		n = e
		o = eV
		p = cP
		q = c
		r = eR
		s = C
		t = D
		u = E
		v = z
		w = 11
		goto a
	}
	cQ = yC
	goto bu
bv:
	nJ = cQ + 8
	nK = G + 12
	iR = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = iR
	*(*int32)(unsafe.Add(a, uint32(nK))) = cQ
	nL = iR + 4
	*(*int32)(unsafe.Add(a, uint32(nL))) = cQ
	nM = nL
	nN = nJ
	nO = iR
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	aa = eV
	ab = c
	goto b
bA:
	iW = 0
	yH = m.G1
	if yH == 2 {
		goto hz
	}
	iY = bY
	nU = iW
	nV = iW
hA:
	yP = m.G1
	if yP == 2 {
		goto hB
	}
	iZ = iW
hC:
	yW = m.G1
	if yW == 0 {
		goto hD
	}
	eY = iY
	eZ = nU
	i1 = nV
hE:
	y0 = m.G1
	nW = 0
	if base.B2i32(y0 == nW)|base.B2i32(iZ == nW) != 0 {
		goto hF
	}
	cS = eY
hG:
	y3 = m.G1
	y4 = m.G1
	if y4 != 0 {
		goto hH
	}
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+2)))
	nX = y5 & 48
hI:
	if nX != 0 {
		goto hJ
	}
	nY = 1
hK:
	if nY != 0 {
		goto hL
	}
hM:
	y9 = m.G1
	if y9 == 0 {
		goto hN
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	zj = m.G1
	if zj == 1 {
		f = bh
		g = G
		h = iS
		i = iT
		j = bY
		k = Q
		l = d
		n = e
		o = iU
		p = iV
		q = c
		r = cR
		s = C
		t = D
		u = E
		v = z
		w = 12
		goto a
	}
	aH = n2
	goto bB
hz:
	yI = m.G2
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = yK - 12
	yL = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(yL)))
	yM = *(*int32)(unsafe.Add(a, uint32(iX)))
	yN = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	yO = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	iY = yM
	nU = yO
	nV = yN
	goto hA
T:
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = n1
	zc = m.G2
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(zc))) = ze + 4
	zf = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(zf)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = n0
	*(*int32)(unsafe.Add(a, uint32(i2)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(i2)+8)) = i1
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi + 12
	n2 = 0
	goto S
hB:
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS - 4
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	iZ = yV
	goto hC
hD:
	i0 = *(*int32)(unsafe.Add(a, uint32(iY+24)))
	yX = *(*int32)(unsafe.Add(a, uint32(i0+12)))
	yY = *(*int32)(unsafe.Add(a, uint32(i0+8)))
	yZ = *(*int32)(unsafe.Add(a, uint32(i0+4)))
	eY = yZ
	eZ = yX
	i1 = yY
	goto hE
hF:
	m.StepsLeft = b - 1
	y1 = Fn7572(m, eZ, i1, eY)
	a = m.M
	b = m.StepsLeft
	y2 = m.G1
	if y2 == 1 {
		n0 = eY
		n1 = 0
		goto T
	}
	cS = y1
	goto hG
hH:
	nX = eZ
	goto hI
hJ:
	nY = y3
	goto hK
hL:
	y6 = m.G1
	if base.B2i32(y6 == 0)|base.B2i32(iZ == 1) != 0 {
		goto hO
	}
hP:
	goto hM
hO:
	m.StepsLeft = b - 1
	y7 = Fn7431(m, cS)
	a = m.M
	b = m.StepsLeft
	nZ = 1
	y8 = m.G1
	if y8 == nZ {
		n0 = cS
		n1 = nZ
		goto T
	}
	goto hP
hN:
	n2 = cS
	goto S
bC:
	zl = *(*int32)(unsafe.Add(a, uint32(bY+20)))
	zm = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aH
	e0 = zm >> 15
	e1 = zl
	e2 = c + 48
	cT = 1
	goto bD
bE:
	n3 = 1
	m.StepsLeft = b - 1
	zo = Fn5308(m, bh, e0, e1, 7, n3, e2)
	a = m.M
	b = m.StepsLeft
	zp = m.G1
	if zp == n3 {
		f = bh
		g = G
		h = e0
		i = e1
		j = e2
		k = Q
		l = d
		n = e
		o = cT
		p = aH
		q = c
		r = cR
		s = C
		t = D
		u = E
		v = z
		w = 13
		goto a
	}
	bZ = zo
	goto bF
bG:
	n4 = bZ + 8
	n5 = G + 12
	i3 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = i3
	*(*int32)(unsafe.Add(a, uint32(n5))) = bZ
	*(*int32)(unsafe.Add(a, uint32(i3+4))) = bZ
	e3 = base.B2i32(aH == 0)
	i4 = n4
	i5 = i3
	goto bH
bI:
	if e3 != 0 {
		i8 = e3
		goto C
	}
	i6 = aH & 3
	if i6 != 0 {
		i8 = i6
		goto C
	}
	i7 = i6
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn4361(m, bh, aH)
	a = m.M
	b = m.StepsLeft
	zt = m.G1
	if zt == 1 {
		f = bh
		g = i7
		h = i4
		i = i5
		j = bZ
		k = Q
		l = d
		n = e
		o = cT
		p = aH
		q = c
		r = cR
		s = C
		t = D
		u = E
		v = z
		w = 14
		goto a
	}
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	aa = cT
	ab = c
	goto b
bO:
	n9 = aZ + 20
	zw = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3
	e5 = zw
	bi = n9
	e6 = i9 >> 15
	b0 = 1
	e7 = c + 80
	goto bP
bQ:
	oa = 1
	m.StepsLeft = b - 1
	zy = Fn5308(m, aY, e6, e5, 16, oa, e7)
	a = m.M
	b = m.StepsLeft
	zz = m.G1
	if zz == oa {
		f = aY
		g = e4
		h = e5
		i = bi
		j = aZ
		k = e6
		l = d
		n = e
		o = b0
		p = e7
		q = c
		r = cU
		s = C
		t = D
		u = E
		v = z
		w = 15
		goto a
	}
	cV = zy
	goto bR
bS:
	ja = e4 + 12
	ob = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(cV+8))) = ob
	*(*int32)(unsafe.Add(a, uint32(ja))) = cV
	*(*int32)(unsafe.Add(a, uint32(ob+4))) = cV
	zB = *(*int32)(unsafe.Add(a, uint32(bi)))
	zC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 3
	e8 = zB
	e9 = zC >> 15
	fa = c - -64
	a0 = ja
	goto bT
bU:
	oc = 1
	m.StepsLeft = b - 1
	zE = Fn5308(m, aY, e9, e8, 7, oc, fa)
	a = m.M
	b = m.StepsLeft
	zF = m.G1
	if zF == oc {
		f = aY
		g = e8
		h = e9
		i = bi
		j = aZ
		k = fa
		l = d
		n = e
		o = b0
		p = a0
		q = c
		r = cU
		s = C
		t = D
		u = E
		v = z
		w = 16
		goto a
	}
	cW = zE
	goto bV
bW:
	od = cW + 8
	oe = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(od))) = oe
	*(*int32)(unsafe.Add(a, uint32(a0))) = cW
	*(*int32)(unsafe.Add(a, uint32(oe+4))) = cW
	zH = *(*int32)(unsafe.Add(a, uint32(bi)))
	zI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fb = zI >> 15
	fc = zH
	jb = od
	goto bX
bY:
	of = 0
	og = 1
	m.StepsLeft = b - 1
	zK = Fn5346(m, aY, fb, fc, 166, 3, of, og, of)
	a = m.M
	b = m.StepsLeft
	zL = m.G1
	if zL == og {
		f = aY
		g = fb
		h = fc
		i = bi
		j = aZ
		k = jb
		l = d
		n = e
		o = b0
		p = a0
		q = c
		r = cU
		s = C
		t = D
		u = E
		v = z
		w = 17
		goto a
	}
	cX = zK
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	oh = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(cX+8))) = oh
	*(*int32)(unsafe.Add(a, uint32(a0))) = cX
	*(*int32)(unsafe.Add(a, uint32(oh+4))) = cX
	aa = b0
	ab = c
	goto b
b2:
	b1 = 0
	zO = m.G1
	if zO == 2 {
		goto hQ
	}
	oi = b1
	oj = b1
	ok = b1
	jf = b1
	fd = b1
hR:
	zY = m.G1
	if zY == 2 {
		goto hS
	}
	fe = b1
hT:
	z5 = m.G1
	if z5 == 0 {
		goto hU
	}
	c1 = oi
	ff = oj
	fg = ok
hV:
	z9 = m.G1
	if ff != 0 {
		goto hW
	}
	om = 1
hX:
	if om != 0 {
		goto hY
	}
	fh = c1
hZ:
	Ae = m.G1
	if Ae == 0 {
		goto h0
	}
	fi = ff
h1:
	Af = m.G1
	if base.B2i32(Af == 0)|base.B2i32(fe == 1) != 0 {
		goto h2
	}
	c2 = fh
h3:
	Ai = m.G1
	if Ai == 0 {
		goto h4
	}
	jh = fi
	ji = fd
h5:
	Aj = m.G1
	if base.B2i32(Aj == 0)|base.B2i32(fe == 2) != 0 {
		goto h6
	}
	os = jf
h7:
	Am = m.G1
	if Am == 0 {
		goto h8
	}
h9:
	ot = c2
ia:
	An = m.G1
	if An == 0 {
		goto ib
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Ax = m.G1
	if Ax == 1 {
		f = aI
		g = bj
		h = jc
		i = jd
		j = bk
		k = cY
		l = d
		n = e
		o = cZ
		p = je
		q = c
		r = bl
		s = C
		t = D
		u = E
		v = z
		w = 18
		goto a
	}
	ad = ou
	goto b3
hQ:
	zP = m.G2
	zQ = m.G2
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	*(*int32)(unsafe.Add(a, uint32(zP))) = zR - 20
	zS = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(zS)))
	zT = *(*int32)(unsafe.Add(a, uint32(c0)))
	zU = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	zV = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	zW = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	zX = *(*int32)(unsafe.Add(a, uint32(c0)+16))
	oi = zT
	oj = zU
	ok = zV
	jf = zX
	fd = zW
	goto hR
u:
	Ao = m.G2
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	*(*int32)(unsafe.Add(a, uint32(Ap))) = jm
	Aq = m.G2
	Ar = m.G2
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = As + 4
	At = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = jj
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = jk
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = jl
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = jf
	Au = m.G2
	Av = m.G2
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	*(*int32)(unsafe.Add(a, uint32(Au))) = Aw + 20
	ou = 0
	goto U
hS:
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 - 4
	z2 = m.G2
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	fe = z4
	goto hT
hU:
	z6 = m.G0
	ol = z6 - 16
	m.G0 = ol
	z7 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	z8 = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	c1 = z7
	ff = base.B2i32(z8 == 0)
	fg = ol
	goto hV
hW:
	om = z9
	goto hX
hY:
	Aa = m.G1
	on = 0
	if base.B2i32(Aa == on)|base.B2i32(fe == on) != 0 {
		goto ic
	}
	jg = c1
id:
	Ad = m.G1
	if Ad == 0 {
		ot = jg
		goto ia
	}
	fh = jg
	goto hZ
ic:
	m.StepsLeft = b - 1
	Ab = Fn4357(m, c1, 8199, 24)
	a = m.M
	b = m.StepsLeft
	Ac = m.G1
	if Ac == 1 {
		jj = c1
		jk = ff
		jl = fd
		jm = 0
		goto u
	}
	jg = Ab
	goto id
h0:
	oo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fg)+12)) = oo
	fi = oo
	goto h1
h2:
	m.StepsLeft = b - 1
	Ag = Fn4356(m, fi, fh, 7, 24)
	a = m.M
	b = m.StepsLeft
	op = 1
	Ah = m.G1
	if Ah == op {
		jj = fh
		jk = fi
		jl = fd
		jm = op
		goto u
	}
	c2 = Ag
	goto h3
h4:
	oq = c2 + 20
	*(*int32)(unsafe.Add(a, uint32(oq))) = 0
	or = c2 + 12
	*(*int64)(unsafe.Add(a, uint32(or))) = 0
	jh = oq
	ji = or
	goto h5
h6:
	m.StepsLeft = b - 1
	Ak = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	Al = m.G1
	if Al == 1 {
		jj = c2
		jk = jh
		jl = ji
		jm = 2
		goto u
	}
	os = Ak
	goto h7
h8:
	*(*int32)(unsafe.Add(a, uint32(ji))) = 0
	*(*int32)(unsafe.Add(a, uint32(jh))) = os
	goto h9
ib:
	m.G0 = fg + 16
	ou = ot
	goto U
b4:
	c4 = base.B2i32(ad == 0)
	a1 = ad & 3
	goto b5
b6:
	if c4 != 0 {
		c5 = c4
		goto j
	}
	if a1 != 0 {
		c5 = c4
		goto j
	}
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	jn = AA & 8
	if jn != 0 {
		c5 = jn
		goto j
	}
	jo = jn
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn8322(m, ad)
	a = m.M
	b = m.StepsLeft
	AC = m.G1
	if AC == 1 {
		f = aI
		g = bj
		h = jo
		i = a1
		j = bk
		k = cY
		l = d
		n = e
		o = cZ
		p = ad
		q = c
		r = bl
		s = C
		t = D
		u = E
		v = z
		w = 19
		goto a
	}
	goto b9
ca:
	AE = m.G1
	if AE == 2 {
		goto ie
	}
	fj = ad
ig:
	AL = m.G1
	AM = m.G1
	if AM == 2 {
		goto ih
	}
	ov = 0
ii:
	if base.B2i32(AL == 0)|base.B2i32(ov == 0) != 0 {
		goto ij
	}
ik:
	AU = m.G1
	if AU == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	A5 = m.G1
	if A5 == 1 {
		f = aI
		g = bj
		h = c5
		i = a1
		j = bk
		k = cY
		l = d
		n = e
		o = cZ
		p = ad
		q = c
		r = bl
		s = C
		t = D
		u = E
		v = z
		w = 20
		goto a
	}
	oy = ox
	goto cb
ie:
	AF = m.G2
	AG = m.G2
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(AF))) = AH - 4
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	fj = AK
	goto ig
im:
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	*(*int32)(unsafe.Add(a, uint32(AW))) = 0
	AX = m.G2
	AY = m.G2
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)))
	ow = 4
	*(*int32)(unsafe.Add(a, uint32(AX))) = AZ + ow
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(A1))) = fj
	A2 = m.G2
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A4 + ow
	ox = 0
	goto V
ih:
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP - 4
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	ov = AS
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn6521(m, fj)
	a = m.M
	b = m.StepsLeft
	AT = m.G1
	if AT == 1 {
		goto im
	}
	goto ik
il:
	ox = fj
	goto V
cc:
	A7 = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	A8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ad
	fk = A7
	fl = A8 >> 15
	fm = c + 96
	c6 = 1
	goto cd
ce:
	oz = 1
	m.StepsLeft = b - 1
	Ba = Fn5308(m, aI, fl, fk, 7, oz, fm)
	a = m.M
	b = m.StepsLeft
	Bb = m.G1
	if Bb == oz {
		f = aI
		g = bj
		h = fk
		i = a1
		j = fl
		k = fm
		l = d
		n = e
		o = c6
		p = ad
		q = c
		r = bl
		s = C
		t = D
		u = E
		v = z
		w = 21
		goto a
	}
	b2 = Ba
	goto cf
cg:
	oA = b2 + 8
	oB = bj + 12
	jp = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = jp
	*(*int32)(unsafe.Add(a, uint32(oB))) = b2
	*(*int32)(unsafe.Add(a, uint32(jp+4))) = b2
	fn = base.B2i32(ad == 0)
	jq = jp
	jr = oA
	goto ch
ci:
	if fn != 0 {
		goto k
	}
	if a1 != 0 {
		goto k
	}
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn4361(m, aI, ad)
	a = m.M
	b = m.StepsLeft
	Bf = m.G1
	if Bf == 1 {
		f = aI
		g = fn
		h = jq
		i = a1
		j = b2
		k = jr
		l = d
		n = e
		o = c6
		p = ad
		q = c
		r = bl
		s = C
		t = D
		u = E
		v = z
		w = 22
		goto a
	}
	goto k
cl:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	aa = c6
	ab = c
	goto b
cn:
	aN = oC
	goto co
cp:
	b3 = 0
	Bj = m.G1
	if Bj == 2 {
		goto in
	}
	oD = b3
	oE = b3
	oF = b3
	ju = b3
	fp = b3
io:
	Bt = m.G1
	if Bt == 2 {
		goto ip
	}
	fq = b3
iq:
	BA = m.G1
	if BA == 0 {
		goto ir
	}
	c8 = oD
	fr = oE
	fs = oF
is:
	BE = m.G1
	if fr != 0 {
		goto it
	}
	oH = 1
iu:
	if oH != 0 {
		goto iv
	}
	ft = c8
iw:
	BJ = m.G1
	if BJ == 0 {
		goto ix
	}
	fu = fr
iy:
	BK = m.G1
	if base.B2i32(BK == 0)|base.B2i32(fq == 1) != 0 {
		goto iz
	}
	c9 = ft
iA:
	BN = m.G1
	if BN == 0 {
		goto iB
	}
	jw = fu
	jx = fp
iC:
	BO = m.G1
	if base.B2i32(BO == 0)|base.B2i32(fq == 2) != 0 {
		goto iD
	}
	oN = ju
iE:
	BR = m.G1
	if BR == 0 {
		goto iF
	}
iG:
	oO = c9
iH:
	BS = m.G1
	if BS == 0 {
		goto iI
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	B2 = m.G1
	if B2 == 1 {
		f = aJ
		g = a2
		h = aK
		i = aL
		j = aM
		k = fo
		l = d
		n = e
		o = js
		p = jt
		q = c
		r = aN
		s = C
		t = D
		u = E
		v = z
		w = 23
		goto a
	}
	oQ = oP
	goto cq
in:
	Bk = m.G2
	Bl = m.G2
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(Bk))) = Bm - 20
	Bn = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(Bn)))
	Bo = *(*int32)(unsafe.Add(a, uint32(c7)))
	Bp = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	Bq = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	Br = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	Bs = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	oD = Bo
	oE = Bp
	oF = Bq
	ju = Bs
	fp = Br
	goto io
v:
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BU))) = jB
	BV = m.G2
	BW = m.G2
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	*(*int32)(unsafe.Add(a, uint32(BV))) = BX + 4
	BY = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(BY)))
	*(*int32)(unsafe.Add(a, uint32(da))) = jy
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = jz
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = jA
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = ju
	BZ = m.G2
	B0 = m.G2
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = B1 + 20
	oP = 0
	goto W
ip:
	Bu = m.G2
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	*(*int32)(unsafe.Add(a, uint32(Bu))) = Bw - 4
	Bx = m.G2
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	fq = Bz
	goto iq
ir:
	BB = m.G0
	oG = BB - 16
	m.G0 = oG
	BC = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	BD = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	c8 = BC
	fr = base.B2i32(BD == 0)
	fs = oG
	goto is
it:
	oH = BE
	goto iu
iv:
	BF = m.G1
	oI = 0
	if base.B2i32(BF == oI)|base.B2i32(fq == oI) != 0 {
		goto iJ
	}
	jv = c8
iK:
	BI = m.G1
	if BI == 0 {
		oO = jv
		goto iH
	}
	ft = jv
	goto iw
iJ:
	m.StepsLeft = b - 1
	BG = Fn4357(m, c8, 8199, 24)
	a = m.M
	b = m.StepsLeft
	BH = m.G1
	if BH == 1 {
		jy = c8
		jz = fr
		jA = fp
		jB = 0
		goto v
	}
	jv = BG
	goto iK
ix:
	oJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = oJ
	fu = oJ
	goto iy
iz:
	m.StepsLeft = b - 1
	BL = Fn4356(m, fu, ft, 7, 24)
	a = m.M
	b = m.StepsLeft
	oK = 1
	BM = m.G1
	if BM == oK {
		jy = ft
		jz = fu
		jA = fp
		jB = oK
		goto v
	}
	c9 = BL
	goto iA
iB:
	oL = c9 + 20
	*(*int32)(unsafe.Add(a, uint32(oL))) = 0
	oM = c9 + 12
	*(*int64)(unsafe.Add(a, uint32(oM))) = 0
	jw = oL
	jx = oM
	goto iC
iD:
	m.StepsLeft = b - 1
	BP = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	BQ = m.G1
	if BQ == 1 {
		jy = c9
		jz = jw
		jA = jx
		jB = 2
		goto v
	}
	oN = BP
	goto iE
iF:
	*(*int32)(unsafe.Add(a, uint32(jx))) = 0
	*(*int32)(unsafe.Add(a, uint32(jw))) = oN
	goto iG
iI:
	m.G0 = fs + 16
	oP = oO
	goto W
cr:
	oR = js
	goto cs
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 10
	B5 = *(*int32)(unsafe.Add(a, uint32(a3+24)))
	db = B5
	goto cv
cw:
	if db != 0 {
		dc = c + 192
		a4 = c + 188
		a5 = c + 184
		goto cx
	}
	b4 = an & -3
	de = jC
	a6 = jD
	a7 = jE
	goto l
cy:
	m.StepsLeft = b - 1
	B8 = Fn5422(m, aJ, dc, aK, aL, db, aN, a4, a5)
	a = m.M
	b = m.StepsLeft
	B9 = m.G1
	if B9 == 1 {
		f = aJ
		g = a2
		h = aK
		i = aL
		j = aM
		k = db
		l = d
		n = e
		o = a3
		p = an
		q = c
		r = aN
		s = dc
		t = a4
		u = a5
		v = z
		w = 24
		goto a
	}
	jF = B8
	goto cz
cA:
	fv = jF
	goto cB
cC:
	if fv != 0 {
		oV = fv
		oW = dc
		goto cH
	}
	dd = an & -3
	oT = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if oT != 0 {
		b4 = dd
		de = oT
		a6 = a4
		a7 = a5
		goto l
	}
	oU = base.B2i32(dd == 0)
	if dd == 0 {
		b4 = dd
		de = oU
		a6 = a4
		a7 = a5
		goto l
	}
	jG = dd
	fw = oU
	goto cD
cE:
	m.StepsLeft = b - 1
	Cd = Fn3021(m, an)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		f = aJ
		g = a2
		h = aK
		i = aL
		j = aM
		k = jG
		l = d
		n = e
		o = a3
		p = an
		q = c
		r = aN
		s = fw
		t = a4
		u = a5
		v = z
		w = 25
		goto a
	}
	jH = Cd
	goto cF
cG:
	fx = jH
	b6 = 0
	b7 = fw
	b8 = a4
	b9 = a5
	goto m
cI:
	aa = 0
	ab = c
	goto b
cJ:
	Ci = base.B2i32(b4 == 0)
	if b4 == 0 {
		fx = Ci
		b6 = an
		b7 = de
		b8 = a6
		b9 = a7
		goto m
	}
	oX = *(*int32)(unsafe.Add(a, uint32(c)+188))
	df = oX
	b5 = base.B2i32(oX == 10)
	goto cK
cL:
	oY = Cj
	goto cM
cN:
	Ck = m.G1
	if base.B2i32(Ck == 0)|base.B2i32(x == 26) != 0 {
		goto iL
	}
	jI = df
iM:
	Cn = m.G1
	if Cn == 0 {
		fx = jI
		b6 = an
		b7 = b5
		b8 = a6
		b9 = a7
		goto m
	}
	jJ = jI
	goto cO
iL:
	m.StepsLeft = b - 1
	Cl = Fn2972(m, an, df)
	a = m.M
	b = m.StepsLeft
	Cm = m.G1
	if Cm == 1 {
		f = aJ
		g = a2
		h = aK
		i = aL
		j = aM
		k = df
		l = d
		n = e
		o = a3
		p = an
		q = c
		r = aN
		s = b5
		t = a6
		u = a7
		v = z
		w = 26
		goto a
	}
	jI = Cl
	goto iM
cP:
	m.StepsLeft = b - 1
	Cp = Fn3021(m, an)
	a = m.M
	b = m.StepsLeft
	Cq = m.G1
	if Cq == 1 {
		f = aJ
		g = a2
		h = aK
		i = aL
		j = aM
		k = jJ
		l = d
		n = e
		o = a3
		p = an
		q = c
		r = aN
		s = b5
		t = a6
		u = a7
		v = z
		w = 27
		goto a
	}
	oZ = Cp
	goto cQ
cR:
	o0 = an
	goto cS
cT:
	jK = a3 + 32
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	if jL != 0 {
		oS = jK
		a3 = jL
		an = b6
		jC = b7
		jD = b8
		jE = b9
		goto ct
	}
	jM = jK
	jN = jL
	goto cU
cW:
	o2 = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	Cv = base.B2i32(o2 == 0)
	if o2 == 0 {
		ak = W
		I = ai
		dv = X
		U = Y
		J = Z
		dw = bm
		dx = Cv
		ah = dg
		K = jO
		L = jP
		N = ca
		O = cb
		P = z
		goto o
	}
	jQ = Z + 24
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	o3 = 0
	o4 = base.B2i32(jR == o3)
	if o4 == o3 {
		goto iN
	}
	o8 = jR
	o9 = o4
iO:
	jT = o8
	fz = jQ
	fA = o9
	goto cX
iN:
	fy = jR
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(fy+24)))
	o6 = base.B2i32(o5 == 0)
	if o5 == 0 {
		ak = W
		I = ai
		dv = X
		U = Y
		J = Z
		dw = bm
		dx = fy
		ah = dg
		K = jQ
		L = o6
		N = ca
		O = cb
		P = z
		goto o
	}
	o7 = 32
	Cw = *(*int32)(unsafe.Add(a, uint32(fy+o7)))
	jS = *(*int32)(unsafe.Add(a, uint32(Cw+o7)))
	if jS != 0 {
		fy = jS
		goto iP
	}
	o8 = jS
	o9 = o6
	goto iO
cY:
	pa = 0
	Cy = m.G1
	if Cy == 2 {
		goto iQ
	}
	pb = pa
iR:
	CF = m.G1
	if CF == 2 {
		goto iS
	}
	pc = pa
iT:
	CM = m.G1
	if CM == 0 {
		goto iU
	}
	fB = pb
iV:
	CO = m.G1
	pd = 0
	if base.B2i32(CO == pd)|base.B2i32(pc == pd) != 0 {
		goto iW
	}
	jU = fB
iX:
	CR = m.G1
	if CR == 0 {
		goto iY
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	C2 = m.G1
	if C2 == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = bm
		l = d
		n = e
		o = jT
		p = dg
		q = c
		r = fz
		s = fA
		t = ca
		u = cb
		v = z
		w = 28
		goto a
	}
	jV = pf
	goto cZ
iQ:
	Cz = m.G2
	CA = m.G2
	CB = *(*int32)(unsafe.Add(a, uint32(CA)))
	*(*int32)(unsafe.Add(a, uint32(Cz))) = CB - 4
	CC = m.G2
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	pb = CE
	goto iR
iZ:
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(CT))) = 0
	CU = m.G2
	CV = m.G2
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	pe = 4
	*(*int32)(unsafe.Add(a, uint32(CU))) = CW + pe
	CX = m.G2
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	*(*int32)(unsafe.Add(a, uint32(CY))) = fB
	CZ = m.G2
	C0 = m.G2
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)))
	*(*int32)(unsafe.Add(a, uint32(CZ))) = C1 + pe
	pf = 0
	goto X
iS:
	CG = m.G2
	CH = m.G2
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	*(*int32)(unsafe.Add(a, uint32(CG))) = CI - 4
	CJ = m.G2
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	pc = CL
	goto iT
iU:
	CN = *(*int32)(unsafe.Add(a, _consts[14]))
	fB = CN
	goto iV
iW:
	m.StepsLeft = b - 1
	CP = Fn4357(m, fB, 8, 40)
	a = m.M
	b = m.StepsLeft
	CQ = m.G1
	if CQ == 1 {
		goto iZ
	}
	jU = CP
	goto iX
iY:
	*(*int64)(unsafe.Add(a, uint32(jU+12))) = 2
	pf = jU
	goto X
c0:
	fC = *(*int32)(unsafe.Add(a, uint32(fz)))
	pg = base.B2i32(fC == 0)
	if fC == 0 {
		ci = W
		cj = ai
		ck = X
		cl = Y
		cm = Z
		cn = bm
		co = fC
		bo = jV
		cp = pg
		cq = fA
		cr = ca
		cs = cb
		ct = z
		goto D
	}
	at = bm + 1
	ph = fC
	pi = pg
	goto c1
c3:
	po = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = po
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = po
	pp = fD + 32
	C5 = *(*int32)(unsafe.Add(a, uint32(pp)))
	pq = 24
	C6 = *(*int32)(unsafe.Add(a, uint32(C5+pq)))
	C7 = *(*int32)(unsafe.Add(a, uint32(fD+pq)))
	fE = C7
	a8 = C6
	au = pp
	cc = c + 192
	cd = c + 188
	av = c + 180
	goto c4
c5:
	m.StepsLeft = b - 1
	C9 = Fn5422(m, W, cc, X, Y, fE, at, cd, av)
	a = m.M
	b = m.StepsLeft
	Da = m.G1
	if Da == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = fE
		p = aE
		q = c
		r = a8
		s = au
		t = cc
		u = cd
		v = av
		w = 29
		goto a
	}
	fF = C9
	goto c6
c7:
	Dc = base.B2i32(fF == 0)
	if fF == 0 {
		ka = W
		kb = ai
		kc = X
		kd = Y
		ke = Z
		kf = at
		kg = Dc
		kh = aE
		ki = a8
		kj = au
		kk = cc
		kl = cd
		km = av
		goto H
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(c)+180))
	fG = Dd
	goto c8
c9:
	if fG != 0 {
		j0 = fG
		aj = aE
		goto E
	}
	pr = base.B2i32(aE&-3 == 0)
	if aE&-3 == 0 {
		j0 = pr
		aj = aE
		goto E
	}
	jW = pr
	goto da
db:
	jX = 0
	Dg = m.G1
	if Dg == 2 {
		goto i0
	}
	ae = aE
	ps = jX
	dh = jX
i1:
	Do = m.G1
	if Do == 2 {
		goto i2
	}
	di = jX
i3:
	Dv = m.G1
	if Dv != 0 {
		goto i4
	}
	dj = base.B2i32(ae == 0)
i5:
	Dw = m.G1
	if Dw == 0 {
		goto i6
	}
	fI = dj
	fJ = dh
i7:
	Dx = m.G1
	if fJ != 0 {
		goto i8
	}
	pt = 1
i9:
	if pt != 0 {
		goto ja
	}
	ce = fI
jb:
	DC = m.G1
	DD = m.G1
	if DD != 0 {
		goto jc
	}
	fK = base.B2i32(uint32(ce) < 33554432)
jd:
	if fK != 0 {
		goto je
	}
	pw = 1
jf:
	if pw != 0 {
		goto jg
	}
jh:
	DH = m.G1
	if DH == 0 {
		goto ji
	}
	fL = ce
	fM = fK
jj:
	DJ = m.G1
	if fM != 0 {
		goto jk
	}
	pz = 1
jl:
	if pz != 0 {
		goto jm
	}
jn:
	DM = m.G1
	if DM == 0 {
		goto jo
	}
	fN = fL
	fO = fM
w:
	DN = m.G1
	if base.B2i32(DN == 0)|base.B2i32(di == 3) != 0 {
		goto jp
	}
jq:
	DP = m.G1
	if DP == 0 {
		goto jr
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	DZ = m.G1
	if DZ == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = jW
		p = aE
		q = c
		r = a8
		s = au
		t = cc
		u = cd
		v = av
		w = 30
		goto a
	}
	pA = fS
	goto dc
i0:
	Dh = m.G2
	Di = m.G2
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	*(*int32)(unsafe.Add(a, uint32(Dh))) = Dj - 12
	Dk = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(Dk)))
	Dl = *(*int32)(unsafe.Add(a, uint32(jY)))
	Dm = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	Dn = *(*int32)(unsafe.Add(a, uint32(jY)+8))
	ae = Dl
	ps = Dm
	dh = Dn
	goto i1
e:
	DQ = m.G2
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	*(*int32)(unsafe.Add(a, uint32(DR))) = fR
	DS = m.G2
	DT = m.G2
	DU = *(*int32)(unsafe.Add(a, uint32(DT)))
	*(*int32)(unsafe.Add(a, uint32(DS))) = DU + 4
	DV = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(DV)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = ae
	*(*int32)(unsafe.Add(a, uint32(jZ)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(jZ)+8)) = fQ
	DW = m.G2
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DW))) = DY + 12
	fS = 0
	goto d
i2:
	Dp = m.G2
	Dq = m.G2
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = Dr - 4
	Ds = m.G2
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	di = Du
	goto i3
i4:
	dj = ps
	goto i5
i6:
	if dj != 0 {
		fN = dj
		fO = dh
		goto w
	}
	if ae&3 != 0 {
		fN = dj
		fO = dh
		goto w
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if fH&2048 != 0 {
		fN = fH
		fO = dh
		goto w
	}
	fI = fH
	fJ = base.B2i32(fH&16415 != 16389)
	goto i7
i8:
	pt = Dx
	goto i9
ja:
	Dy = m.G1
	pu = 0
	if base.B2i32(Dy == pu)|base.B2i32(di == pu) != 0 {
		goto js
	}
jt:
	DA = m.G1
	if DA != 0 {
		goto ju
	}
	DB = *(*int32)(unsafe.Add(a, uint32(ae)))
	pv = DB
jv:
	ce = pv
	goto jb
js:
	m.StepsLeft = b - 1
	Fn7454(m, ae)
	a = m.M
	b = m.StepsLeft
	Dz = m.G1
	if Dz == 1 {
		fP = fI
		fQ = fJ
		fR = 0
		goto e
	}
	goto jt
ju:
	pv = fI
	goto jv
jc:
	fK = fJ
	goto jd
je:
	pw = DC
	goto jf
jg:
	DE = m.G1
	if base.B2i32(DE == 0)|base.B2i32(di == 1) != 0 {
		goto jw
	}
jx:
	DG = m.G1
	if DG == 0 {
		goto jy
	}
	goto jh
jw:
	m.StepsLeft = b - 1
	Fn4626(m, ae, 2541, 0)
	a = m.M
	b = m.StepsLeft
	px = 1
	DF = m.G1
	if DF == px {
		fP = ce
		fQ = fK
		fR = px
		goto e
	}
	goto jx
jy:
	fS = ae
	goto d
ji:
	if ce&32768 != 0 {
		py = ae + 16
		m.StepsLeft = b - 1
		Fn7349(m, py)
		a = m.M
		b = m.StepsLeft
		DI = *(*int32)(unsafe.Add(a, uint32(ae)))
		fL = py
		fM = base.B2i32(DI&-33521664 != 32768)
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce & 16809983
	fS = ae
	goto d
jk:
	pz = DJ
	goto jl
jm:
	DK = m.G1
	if base.B2i32(DK == 0)|base.B2i32(di == 2) != 0 {
		goto jz
	}
jA:
	goto jn
jz:
	m.StepsLeft = b - 1
	Fn7381(m, fL)
	a = m.M
	b = m.StepsLeft
	DL = m.G1
	if DL == 1 {
		fP = fL
		fQ = fM
		fR = 2
		goto e
	}
	goto jA
jo:
	fS = ae
	goto d
jp:
	m.StepsLeft = b - 1
	Fn3997(m, ae)
	a = m.M
	b = m.StepsLeft
	DO = m.G1
	if DO == 1 {
		fP = fN
		fQ = fO
		fR = 3
		goto e
	}
	goto jq
jr:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	pB = aE
	goto de
df:
	fT = c + 192
	aO = c + 184
	aP = c + 180
	goto dg
dh:
	m.StepsLeft = b - 1
	D3 = Fn5422(m, W, fT, X, Y, a8, at, aO, aP)
	a = m.M
	b = m.StepsLeft
	D4 = m.G1
	if D4 == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = fT
		p = aj
		q = c
		r = a8
		s = au
		t = aO
		u = aP
		v = av
		w = 31
		goto a
	}
	fU = D3
	goto di
dj:
	D6 = base.B2i32(fU == 0)
	if fU == 0 {
		ka = W
		kb = ai
		kc = X
		kd = Y
		ke = Z
		kf = at
		kg = D6
		kh = aj
		ki = a8
		kj = au
		kk = aO
		kl = aP
		km = av
		goto H
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	bn = aj & -3
	fV = D7
	goto dk
dl:
	if fV != 0 {
		dn = bn
		f9 = fV
		goto F
	}
	pC = base.B2i32(bn == 0)
	if bn == 0 {
		dn = bn
		f9 = pC
		goto F
	}
	fW = pC
	goto dm
dn:
	j1 = 0
	Ea = m.G1
	if Ea == 2 {
		goto jB
	}
	af = aj
	pD = j1
	dk = j1
jC:
	Ei = m.G1
	if Ei == 2 {
		goto jD
	}
	dl = j1
jE:
	Ep = m.G1
	if Ep != 0 {
		goto jF
	}
	dm = base.B2i32(af == 0)
jG:
	Eq = m.G1
	if Eq == 0 {
		goto jH
	}
	fY = dm
	fZ = dk
jI:
	Er = m.G1
	if fZ != 0 {
		goto jJ
	}
	pE = 1
jK:
	if pE != 0 {
		goto jL
	}
	cf = fY
jM:
	Ew = m.G1
	Ex = m.G1
	if Ex != 0 {
		goto jN
	}
	f0 = base.B2i32(uint32(cf) < 33554432)
jO:
	if f0 != 0 {
		goto jP
	}
	pH = 1
jQ:
	if pH != 0 {
		goto jR
	}
jS:
	EB = m.G1
	if EB == 0 {
		goto jT
	}
	f1 = cf
	f2 = f0
jU:
	ED = m.G1
	if f2 != 0 {
		goto jV
	}
	pK = 1
jW:
	if pK != 0 {
		goto jX
	}
jY:
	EG = m.G1
	if EG == 0 {
		goto jZ
	}
	f3 = f1
	f4 = f2
x:
	EH = m.G1
	if base.B2i32(EH == 0)|base.B2i32(dl == 3) != 0 {
		goto j0
	}
j1:
	EJ = m.G1
	if EJ == 0 {
		goto j2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ET = m.G1
	if ET == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = bn
		p = aj
		q = c
		r = fW
		s = au
		t = aO
		u = aP
		v = av
		w = 32
		goto a
	}
	j4 = f8
	goto do
jB:
	Eb = m.G2
	Ec = m.G2
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
	*(*int32)(unsafe.Add(a, uint32(Eb))) = Ed - 12
	Ee = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(Ee)))
	Ef = *(*int32)(unsafe.Add(a, uint32(j2)))
	Eg = *(*int32)(unsafe.Add(a, uint32(j2)+4))
	Eh = *(*int32)(unsafe.Add(a, uint32(j2)+8))
	af = Ef
	pD = Eg
	dk = Eh
	goto jC
g:
	EK = m.G2
	EL = *(*int32)(unsafe.Add(a, uint32(EK)))
	*(*int32)(unsafe.Add(a, uint32(EL))) = f7
	EM = m.G2
	EN = m.G2
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(EM))) = EO + 4
	EP = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(EP)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = af
	*(*int32)(unsafe.Add(a, uint32(j3)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(j3)+8)) = f6
	EQ = m.G2
	ER = m.G2
	ES = *(*int32)(unsafe.Add(a, uint32(ER)))
	*(*int32)(unsafe.Add(a, uint32(EQ))) = ES + 12
	f8 = 0
	goto f
jD:
	Ej = m.G2
	Ek = m.G2
	El = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(Ej))) = El - 4
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	dl = Eo
	goto jE
jF:
	dm = pD
	goto jG
jH:
	if dm != 0 {
		f3 = dm
		f4 = dk
		goto x
	}
	if af&3 != 0 {
		f3 = dm
		f4 = dk
		goto x
	}
	fX = *(*int32)(unsafe.Add(a, uint32(af)))
	if fX&2048 != 0 {
		f3 = fX
		f4 = dk
		goto x
	}
	fY = fX
	fZ = base.B2i32(fX&16415 != 16389)
	goto jI
jJ:
	pE = Er
	goto jK
jL:
	Es = m.G1
	pF = 0
	if base.B2i32(Es == pF)|base.B2i32(dl == pF) != 0 {
		goto j3
	}
j4:
	Eu = m.G1
	if Eu != 0 {
		goto j5
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(af)))
	pG = Ev
j6:
	cf = pG
	goto jM
j3:
	m.StepsLeft = b - 1
	Fn7454(m, af)
	a = m.M
	b = m.StepsLeft
	Et = m.G1
	if Et == 1 {
		f5 = fY
		f6 = fZ
		f7 = 0
		goto g
	}
	goto j4
j5:
	pG = fY
	goto j6
jN:
	f0 = fZ
	goto jO
jP:
	pH = Ew
	goto jQ
jR:
	Ey = m.G1
	if base.B2i32(Ey == 0)|base.B2i32(dl == 1) != 0 {
		goto j7
	}
j8:
	EA = m.G1
	if EA == 0 {
		goto j9
	}
	goto jS
j7:
	m.StepsLeft = b - 1
	Fn4626(m, af, 2541, 0)
	a = m.M
	b = m.StepsLeft
	pI = 1
	Ez = m.G1
	if Ez == pI {
		f5 = cf
		f6 = f0
		f7 = pI
		goto g
	}
	goto j8
j9:
	f8 = af
	goto f
jT:
	if cf&32768 != 0 {
		pJ = af + 16
		m.StepsLeft = b - 1
		Fn7349(m, pJ)
		a = m.M
		b = m.StepsLeft
		EC = *(*int32)(unsafe.Add(a, uint32(af)))
		f1 = pJ
		f2 = base.B2i32(EC&-33521664 != 32768)
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cf & 16809983
	f8 = af
	goto f
jV:
	pK = ED
	goto jW
jX:
	EE = m.G1
	if base.B2i32(EE == 0)|base.B2i32(dl == 2) != 0 {
		goto ka
	}
kb:
	goto jY
ka:
	m.StepsLeft = b - 1
	Fn7381(m, f1)
	a = m.M
	b = m.StepsLeft
	EF = m.G1
	if EF == 1 {
		f5 = f1
		f6 = f2
		f7 = 2
		goto g
	}
	goto kb
jZ:
	f8 = af
	goto f
j0:
	m.StepsLeft = b - 1
	Fn3997(m, af)
	a = m.M
	b = m.StepsLeft
	EI = m.G1
	if EI == 1 {
		f5 = f3
		f6 = f4
		f7 = 3
		goto g
	}
	goto j1
j2:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	gt = j4
	ds = 0
	dt = fW
	du = aO
	goto n
dq:
	EW = base.B2i32(dn == 0)
	if dn == 0 {
		gt = EW
		ds = aj
		dt = f9
		du = aO
		goto n
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c)+188))
	cg = pL
	ga = base.B2i32(pL == 10)
	goto dr
ds:
	if ga != 0 {
		gd = cg
		ge = ga
		gf = aO
		goto G
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+184))
	pM = base.B2i32(gb == 10)
	if gb == 10 {
		gd = cg
		ge = gb
		gf = pM
		goto G
	}
	do = gb
	gc = pM
	goto dt
du:
	m.StepsLeft = b - 1
	EZ = Fn4667(m, aj, cg, do)
	a = m.M
	b = m.StepsLeft
	E0 = m.G1
	if E0 == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = cg
		p = aj
		q = c
		r = do
		s = au
		t = gc
		u = aP
		v = av
		w = 33
		goto a
	}
	j5 = EZ
	goto dv
dw:
	j6 = 0
	E3 = m.G1
	if E3 == 2 {
		goto kc
	}
	ag = aj
	pN = j6
	dp = j6
kd:
	Fb = m.G1
	if Fb == 2 {
		goto ke
	}
	dq = j6
kf:
	Fi = m.G1
	if Fi != 0 {
		goto kg
	}
	dr = base.B2i32(ag == 0)
kh:
	Fj = m.G1
	if Fj == 0 {
		goto ki
	}
	gh = dr
	gi = dp
kj:
	Fk = m.G1
	if gi != 0 {
		goto kk
	}
	pO = 1
kl:
	if pO != 0 {
		goto km
	}
	ch = gh
kn:
	Fp = m.G1
	Fq = m.G1
	if Fq != 0 {
		goto ko
	}
	gj = base.B2i32(uint32(ch) < 33554432)
kp:
	if gj != 0 {
		goto kq
	}
	pR = 1
kr:
	if pR != 0 {
		goto ks
	}
kt:
	Fu = m.G1
	if Fu == 0 {
		goto ku
	}
	gk = ch
	gl = gj
kv:
	Fw = m.G1
	if gl != 0 {
		goto kw
	}
	pU = 1
kx:
	if pU != 0 {
		goto ky
	}
kz:
	Fz = m.G1
	if Fz == 0 {
		goto kA
	}
	gm = gk
	gn = gl
y:
	FA = m.G1
	if base.B2i32(FA == 0)|base.B2i32(dq == 3) != 0 {
		goto kB
	}
kC:
	FC = m.G1
	if FC == 0 {
		goto kD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	FM = m.G1
	if FM == 1 {
		f = W
		g = ai
		h = X
		i = Y
		j = Z
		k = at
		l = d
		n = e
		o = gd
		p = aj
		q = c
		r = ge
		s = au
		t = gf
		u = aP
		v = av
		w = 34
		goto a
	}
	pV = gs
	goto dx
kc:
	E4 = m.G2
	E5 = m.G2
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	*(*int32)(unsafe.Add(a, uint32(E4))) = E6 - 12
	E7 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(E7)))
	E8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	E9 = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	Fa = *(*int32)(unsafe.Add(a, uint32(j7)+8))
	ag = E8
	pN = E9
	dp = Fa
	goto kd
i:
	FD = m.G2
	FE = *(*int32)(unsafe.Add(a, uint32(FD)))
	*(*int32)(unsafe.Add(a, uint32(FE))) = gr
	FF = m.G2
	FG = m.G2
	FH = *(*int32)(unsafe.Add(a, uint32(FG)))
	*(*int32)(unsafe.Add(a, uint32(FF))) = FH + 4
	FI = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(FI)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ag
	*(*int32)(unsafe.Add(a, uint32(j8)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(j8)+8)) = gq
	FJ = m.G2
	FK = m.G2
	FL = *(*int32)(unsafe.Add(a, uint32(FK)))
	*(*int32)(unsafe.Add(a, uint32(FJ))) = FL + 12
	gs = 0
	goto h
ke:
	Fc = m.G2
	Fd = m.G2
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	*(*int32)(unsafe.Add(a, uint32(Fc))) = Fe - 4
	Ff = m.G2
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	dq = Fh
	goto kf
kg:
	dr = pN
	goto kh
ki:
	if dr != 0 {
		gm = dr
		gn = dp
		goto y
	}
	if ag&3 != 0 {
		gm = dr
		gn = dp
		goto y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if gg&2048 != 0 {
		gm = gg
		gn = dp
		goto y
	}
	gh = gg
	gi = base.B2i32(gg&16415 != 16389)
	goto kj
kk:
	pO = Fk
	goto kl
km:
	Fl = m.G1
	pP = 0
	if base.B2i32(Fl == pP)|base.B2i32(dq == pP) != 0 {
		goto kE
	}
kF:
	Fn = m.G1
	if Fn != 0 {
		goto kG
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(ag)))
	pQ = Fo
kH:
	ch = pQ
	goto kn
kE:
	m.StepsLeft = b - 1
	Fn7454(m, ag)
	a = m.M
	b = m.StepsLeft
	Fm = m.G1
	if Fm == 1 {
		gp = gh
		gq = gi
		gr = 0
		goto i
	}
	goto kF
kG:
	pQ = gh
	goto kH
ko:
	gj = gi
	goto kp
kq:
	pR = Fp
	goto kr
ks:
	Fr = m.G1
	if base.B2i32(Fr == 0)|base.B2i32(dq == 1) != 0 {
		goto kI
	}
kJ:
	Ft = m.G1
	if Ft == 0 {
		goto kK
	}
	goto kt
kI:
	m.StepsLeft = b - 1
	Fn4626(m, ag, 2541, 0)
	a = m.M
	b = m.StepsLeft
	pS = 1
	Fs = m.G1
	if Fs == pS {
		gp = ch
		gq = gj
		gr = pS
		goto i
	}
	goto kJ
kK:
	gs = ag
	goto h
ku:
	if ch&32768 != 0 {
		pT = ag + 16
		m.StepsLeft = b - 1
		Fn7349(m, pT)
		a = m.M
		b = m.StepsLeft
		Fv = *(*int32)(unsafe.Add(a, uint32(ag)))
		gk = pT
		gl = base.B2i32(Fv&-33521664 != 32768)
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch & 16809983
	gs = ag
	goto h
kw:
	pU = Fw
	goto kx
ky:
	Fx = m.G1
	if base.B2i32(Fx == 0)|base.B2i32(dq == 2) != 0 {
		goto kL
	}
kM:
	goto kz
kL:
	m.StepsLeft = b - 1
	Fn7381(m, gk)
	a = m.M
	b = m.StepsLeft
	Fy = m.G1
	if Fy == 1 {
		gp = gk
		gq = gl
		gr = 2
		goto i
	}
	goto kM
kA:
	gs = ag
	goto h
kB:
	m.StepsLeft = b - 1
	Fn3997(m, ag)
	a = m.M
	b = m.StepsLeft
	FB = m.G1
	if FB == 1 {
		gp = gm
		gq = gn
		gr = 3
		goto i
	}
	goto kC
kD:
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	pW = aj
	goto dz
dA:
	FP = *(*int32)(unsafe.Add(a, uint32(au)))
	j9 = *(*int32)(unsafe.Add(a, uint32(FP+32)))
	if j9 != 0 {
		fD = j9
		aE = ds
		pj = dt
		pk = au
		pl = du
		pm = aP
		pn = av
		goto c2
	}
	pX = j9
	goto dB
dC:
	switch bo {
	case 0:
		bp = ci
		dO = cj
		rC = ck
		ha = cl
		ba = cm
		hb = cn
		rD = co
		hc = bo
		hd = cp
		he = cq
		hf = cr
		hg = cs
		hh = ct
		goto ez
	default:
		aU = ci
		d1 = cj
		lF = ck
		lG = cl
		d2 = cm
		br = cn
		bs = d
		bt = e
		lH = co
		ht = bo
		bu = x
		aV = c
		bv = cp
		bw = cq
		bx = cr
		by = cs
		bz = ct
		goto fb
	case 2:
		aT = ci
		bq = cj
		r5 = ck
		hl = cl
		ax = cm
		cz = cn
		r6 = co
		hm = bo
		cA = cp
		cB = cq
		cC = cr
		cD = cs
		cE = ct
		goto eQ
	}
dD:
	aa = 0
	ab = c
	goto b
dE:
	gu = dv
	goto dF
dG:
	if gu != 0 {
		g8 = ak
		lw = gu
		lx = U
		ly = dw
		rB = dx
		lz = ah
		goto et
	}
	FU = *(*int32)(unsafe.Add(a, uint32(U)))
	pY = int32(uint32(FU)>>8) & 127
	dy = 2
	S = pY - 29
	aQ = pY
	goto dH
dI:
	switch S {
	case 0:
		qc = dy
		qd = aQ
		goto dN
	case 1, 2, 3, 4, 5, 6:
		dG = dy
		a9 = aQ
		goto I
	case 7:
		ay = ak
		aF = I
		aC = dy
		tc = U
		aD = J
		td = S
		bd = d
		be = e
		te = aQ
		mc = ah
		bO = x
		ao = c
		bP = K
		bQ = L
		bR = N
		bS = O
		bT = P
		goto fC
	default:
	}
	gv = aQ - 88
	switch gv {
	case 0:
	case 1:
		kB = gv
		kC = aQ
		goto dP
	default:
		dG = gv
		a9 = aQ
		goto I
	}
	gw = gv
	goto dJ
dK:
	cu = 0
	FX = m.G1
	if FX == 2 {
		goto kN
	}
	pZ = cu
	p0 = cu
	p1 = cu
	kn = cu
	gx = cu
kO:
	F7 = m.G1
	if F7 == 2 {
		goto kP
	}
	gy = cu
kQ:
	Ge = m.G1
	if Ge == 0 {
		goto kR
	}
	dA = pZ
	gz = p0
	gA = p1
kS:
	Gi = m.G1
	if gz != 0 {
		goto kT
	}
	p3 = 1
kU:
	if p3 != 0 {
		goto kV
	}
	gB = dA
kW:
	Gn = m.G1
	if Gn == 0 {
		goto kX
	}
	gC = gz
kY:
	Go = m.G1
	if base.B2i32(Go == 0)|base.B2i32(gy == 1) != 0 {
		goto kZ
	}
	dB = gB
k0:
	Gr = m.G1
	if Gr == 0 {
		goto k1
	}
	kp = gC
	kq = gx
k2:
	Gs = m.G1
	if base.B2i32(Gs == 0)|base.B2i32(gy == 2) != 0 {
		goto k3
	}
	p9 = kn
k4:
	Gv = m.G1
	if Gv == 0 {
		goto k5
	}
k6:
	qa = dB
k7:
	Gw = m.G1
	if Gw == 0 {
		goto k8
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	GG = m.G1
	if GG == 1 {
		f = ak
		g = I
		h = gw
		i = U
		j = J
		k = S
		l = d
		n = e
		o = aQ
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 35
		goto a
	}
	kv = qb
	goto dL
kN:
	FY = m.G2
	FZ = m.G2
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	*(*int32)(unsafe.Add(a, uint32(FY))) = F0 - 20
	F1 = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(F1)))
	F2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	F3 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	F4 = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	F5 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	F6 = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	pZ = F2
	p0 = F3
	p1 = F4
	kn = F6
	gx = F5
	goto kO
z:
	Gx = m.G2
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	*(*int32)(unsafe.Add(a, uint32(Gy))) = ku
	Gz = m.G2
	GA = m.G2
	GB = *(*int32)(unsafe.Add(a, uint32(GA)))
	*(*int32)(unsafe.Add(a, uint32(Gz))) = GB + 4
	GC = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(GC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = kr
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = kt
	*(*int32)(unsafe.Add(a, uint32(dC)+16)) = kn
	GD = m.G2
	GE = m.G2
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	*(*int32)(unsafe.Add(a, uint32(GD))) = GF + 20
	qb = 0
	goto Y
kP:
	F8 = m.G2
	F9 = m.G2
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(F8))) = Ga - 4
	Gb = m.G2
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)))
	gy = Gd
	goto kQ
kR:
	Gf = m.G0
	p2 = Gf - 16
	m.G0 = p2
	Gg = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Gh = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	dA = Gg
	gz = base.B2i32(Gh == 0)
	gA = p2
	goto kS
kT:
	p3 = Gi
	goto kU
kV:
	Gj = m.G1
	p4 = 0
	if base.B2i32(Gj == p4)|base.B2i32(gy == p4) != 0 {
		goto k9
	}
	ko = dA
la:
	Gm = m.G1
	if Gm == 0 {
		qa = ko
		goto k7
	}
	gB = ko
	goto kW
k9:
	m.StepsLeft = b - 1
	Gk = Fn4357(m, dA, 8199, 24)
	a = m.M
	b = m.StepsLeft
	Gl = m.G1
	if Gl == 1 {
		kr = dA
		ks = gz
		kt = gx
		ku = 0
		goto z
	}
	ko = Gk
	goto la
kX:
	p5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gA)+12)) = p5
	gC = p5
	goto kY
kZ:
	m.StepsLeft = b - 1
	Gp = Fn4356(m, gC, gB, 7, 24)
	a = m.M
	b = m.StepsLeft
	p6 = 1
	Gq = m.G1
	if Gq == p6 {
		kr = gB
		ks = gC
		kt = gx
		ku = p6
		goto z
	}
	dB = Gp
	goto k0
k1:
	p7 = dB + 20
	*(*int32)(unsafe.Add(a, uint32(p7))) = 0
	p8 = dB + 12
	*(*int64)(unsafe.Add(a, uint32(p8))) = 0
	kp = p7
	kq = p8
	goto k2
k3:
	m.StepsLeft = b - 1
	Gt = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	Gu = m.G1
	if Gu == 1 {
		kr = dB
		ks = kp
		kt = kq
		ku = 2
		goto z
	}
	p9 = Gt
	goto k4
k5:
	*(*int32)(unsafe.Add(a, uint32(kq))) = 0
	*(*int32)(unsafe.Add(a, uint32(kp))) = p9
	goto k6
k8:
	m.G0 = gA + 16
	qb = qa
	goto Y
dO:
	cv = *(*int32)(unsafe.Add(a, uint32(U+24)))
	qe = base.B2i32(cv == 0)
	if cv == 0 {
		gN = ak
		qO = qe
		kW = cv
		goto d3
	}
	gD = 0
	GJ = m.G0
	kw = GJ - 16
	if 174 < uint32(cv) {
		goto lb
	}
	dD = cv
lc:
	if dD == 0 {
		kA = gD
		goto Z
	}
	GK = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(GK) <= uint32(dD) {
		kA = gD
		goto Z
	}
	kx = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(kw)+12)) = kx
	qf = kx + 20
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(kx+16))))
	if GL&1 == 0 {
		goto ld
	}
	ky = qf
le:
	qg = int32(uint32(dD) >> 9)
	GN = *(*int32)(unsafe.Add(a, uint32(ky)))
	if uint32(GN) <= uint32(qg) {
		gE = gD
		goto aa
	}
	GO = *(*int32)(unsafe.Add(a, uint32(ky+4)))
	kz = *(*int32)(unsafe.Add(a, uint32(GO+qg<<2)))
	if kz == 0 {
		gE = gD
		goto aa
	}
	qh = kz + 20
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(kz+16))))
	if GP&1 != 0 {
		goto lf
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(qh)))
	qi = GQ
lg:
	gE = qi + dD&511<<3 + 8
aa:
	*(*int32)(unsafe.Add(a, uint32(kw)+8)) = kw + 12
	if gE == 0 {
		goto lh
	}
	GR = *(*int32)(unsafe.Add(a, uint32(gE+4)))
	kA = GR
Z:
	qj = kA
li:
	eb = ak
	ec = I
	ed = qe
	ee = U
	cI = J
	ef = S
	eg = d
	eh = e
	cJ = qj
	ei = ah
	ej = x
	ek = c
	el = K
	em = L
	en = N
	eo = O
	ep = P
	goto p
lb:
	dD = int32(uint32(cv) >> 4)
	goto lc
ld:
	GM = *(*int32)(unsafe.Add(a, uint32(qf)))
	ky = GM
	goto le
lf:
	qi = qh
	goto lg
lh:
	qj = 0
	goto li
dQ:
	qk = 2
	ql = 0
	GT = m.G1
	if GT == qk {
		goto lj
	}
	gF = 16942493
	kE = qk
	qm = ql
lk:
	G4 = m.G1
	if G4 == 2 {
		goto ll
	}
	qn = ql
lm:
	Hb = m.G1
	if Hb == 0 {
		goto ln
	}
	kF = qm
lo:
	Hd = m.G1
	qo = 0
	if base.B2i32(Hd == qo)|base.B2i32(qn == qo) != 0 {
		goto lp
	}
	qq = gF
lq:
	Hg = m.G1
	if Hg == 0 {
		goto lr
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Hq = m.G1
	if Hq == 1 {
		f = ak
		g = I
		h = kB
		i = U
		j = J
		k = S
		l = d
		n = e
		o = kC
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 36
		goto a
	}
	dE = qr
	goto dR
lj:
	GU = m.G2
	GV = m.G2
	GW = *(*int32)(unsafe.Add(a, uint32(GV)))
	*(*int32)(unsafe.Add(a, uint32(GU))) = GW - 12
	GX = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(GX)))
	GY = *(*int32)(unsafe.Add(a, uint32(kD)))
	GZ = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	G3 = *(*int32)(unsafe.Add(a, uint32(kD)+8))
	gF = GY
	kE = GZ
	qm = G3
	goto lk
ls:
	Hh = m.G2
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)))
	*(*int32)(unsafe.Add(a, uint32(Hi))) = qp
	Hj = m.G2
	Hk = m.G2
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)))
	*(*int32)(unsafe.Add(a, uint32(Hj))) = Hl + 4
	Hm = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(Hm)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = gF
	*(*int32)(unsafe.Add(a, uint32(kG)+4)) = kE
	*(*int32)(unsafe.Add(a, uint32(kG)+8)) = kF
	Hn = m.G2
	Ho = m.G2
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)))
	*(*int32)(unsafe.Add(a, uint32(Hn))) = Hp + 12
	qr = 0
	goto ab
ll:
	G5 = m.G2
	G6 = m.G2
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)))
	*(*int32)(unsafe.Add(a, uint32(G5))) = G7 - 4
	G8 = m.G2
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)))
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)))
	qn = Ha
	goto lm
ln:
	Hc = *(*int32)(unsafe.Add(a, _consts[12]))
	kF = Hc
	goto lo
lp:
	qp = 0
	m.StepsLeft = b - 1
	He = Fn7442(m, kF, gF, kE, qp)
	a = m.M
	b = m.StepsLeft
	Hf = m.G1
	if Hf == 1 {
		goto ls
	}
	qq = He
	goto lq
lr:
	qr = qq
	goto ab
dS:
	kH = *(*int32)(unsafe.Add(a, uint32(U+24)))
	gG = 0
	Hs = m.G0
	kI = Hs - 16
	if 174 < uint32(kH) {
		goto lt
	}
	dF = kH
lu:
	if dF == 0 {
		kM = gG
		goto ac
	}
	Ht = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(Ht) <= uint32(dF) {
		kM = gG
		goto ac
	}
	kJ = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(kI)+12)) = kJ
	qs = kJ + 20
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(kJ+16))))
	if Hu&1 == 0 {
		goto lv
	}
	kK = qs
lw:
	qt = int32(uint32(dF) >> 9)
	Hw = *(*int32)(unsafe.Add(a, uint32(kK)))
	if uint32(Hw) <= uint32(qt) {
		gH = gG
		goto ad
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(kK+4)))
	kL = *(*int32)(unsafe.Add(a, uint32(Hx+qt<<2)))
	if kL == 0 {
		gH = gG
		goto ad
	}
	qu = kL + 20
	Hy = int32(*(*uint8)(unsafe.Add(a, uint32(kL+16))))
	if Hy&1 != 0 {
		goto lx
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(qu)))
	qv = Hz
ly:
	gH = qv + dF&511<<3 + 8
ad:
	*(*int32)(unsafe.Add(a, uint32(kI)+8)) = kI + 12
	if gH == 0 {
		goto lz
	}
	HA = *(*int32)(unsafe.Add(a, uint32(gH+4)))
	kM = HA
ac:
	qw = kM
lA:
	gI = qw
	goto dT
lt:
	dF = int32(uint32(kH) >> 4)
	goto lu
lv:
	Hv = *(*int32)(unsafe.Add(a, uint32(qs)))
	kK = Hv
	goto lw
lx:
	qv = qu
	goto ly
lz:
	qw = 0
	goto lA
dU:
	kN = 0
	HC = m.G1
	if HC == 2 {
		goto lB
	}
	kP = dE
	aR = gI
	qx = kN
lC:
	HK = m.G1
	if HK == 2 {
		goto lD
	}
	kQ = kN
lE:
	HR = m.G1
	if HR == 0 {
		goto lF
	}
	qy = kN
	gJ = qx
lG:
	HT = m.G1
	if HT == 0 {
		goto lH
	}
lI:
	HV = m.G1
	qz = 0
	if base.B2i32(HV == qz)|base.B2i32(kQ == qz) != 0 {
		goto lJ
	}
	kS = aR
lK:
	HY = m.G1
	if HY == 0 {
		goto lL
	}
lM:
	gK = kS
lN:
	HZ = m.G1
	if base.B2i32(HZ == 0)|base.B2i32(kQ == 1) != 0 {
		goto lO
	}
	qB = gK
lP:
	H2 = m.G1
	if H2 == 0 {
		goto lQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Ic = m.G1
	if Ic == 1 {
		f = ak
		g = I
		h = gI
		i = U
		j = J
		k = S
		l = d
		n = e
		o = dE
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 37
		goto a
	}
	kU = qE
	goto dV
lB:
	HD = m.G2
	HE = m.G2
	HF = *(*int32)(unsafe.Add(a, uint32(HE)))
	*(*int32)(unsafe.Add(a, uint32(HD))) = HF - 12
	HG = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(HG)))
	HH = *(*int32)(unsafe.Add(a, uint32(kO)))
	HI = *(*int32)(unsafe.Add(a, uint32(kO)+4))
	HJ = *(*int32)(unsafe.Add(a, uint32(kO)+8))
	kP = HH
	aR = HI
	qx = HJ
	goto lC
af:
	H3 = m.G2
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)))
	*(*int32)(unsafe.Add(a, uint32(H4))) = qD
	H5 = m.G2
	H6 = m.G2
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)))
	*(*int32)(unsafe.Add(a, uint32(H5))) = H7 + 4
	H8 = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(H8)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kP
	*(*int32)(unsafe.Add(a, uint32(kT)+4)) = qC
	*(*int32)(unsafe.Add(a, uint32(kT)+8)) = gJ
	H9 = m.G2
	Ia = m.G2
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	*(*int32)(unsafe.Add(a, uint32(H9))) = Ib + 12
	qE = 0
	goto ae
lD:
	HL = m.G2
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	*(*int32)(unsafe.Add(a, uint32(HL))) = HN - 4
	HO = m.G2
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)))
	kQ = HQ
	goto lE
lF:
	HS = m.G0
	kR = HS - 16
	m.G0 = kR
	*(*int32)(unsafe.Add(a, uint32(kR)+12)) = aR
	qy = base.B2i32(aR == 0)
	gJ = kR
	goto lG
lH:
	if qy != 0 {
		goto ag
	}
	if aR&3 != 0 {
		goto ag
	}
	HU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if HU&31 == 5 {
		gK = aR
		goto lN
	}
ag:
	goto lI
lJ:
	m.StepsLeft = b - 1
	HW = Fn5985(m, aR, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	HX = m.G1
	if HX == 1 {
		qC = aR
		qD = 0
		goto af
	}
	kS = HW
	goto lK
lL:
	*(*int32)(unsafe.Add(a, uint32(gJ)+12)) = kS
	goto lM
lO:
	m.StepsLeft = b - 1
	H0 = Fn7523(m, kP, gK)
	a = m.M
	b = m.StepsLeft
	qA = 1
	H1 = m.G1
	if H1 == qA {
		qC = gK
		qD = qA
		goto af
	}
	qB = H0
	goto lP
lQ:
	m.G0 = gJ + 16
	qE = qB
	goto ae
dW:
	kV = 0
	If = m.G1
	if If == 2 {
		goto lR
	}
	qG = kV
	qH = kV
lS:
	Im = m.G1
	if Im == 2 {
		goto lT
	}
	qI = kV
lU:
	It = m.G1
	if It == 0 {
		goto lV
	}
	gL = qG
	dH = qH
lW:
	Iw = m.G1
	if Iw == 0 {
		goto lX
	}
lY:
	Ix = m.G1
	qL = 0
	if base.B2i32(Ix == qL)|base.B2i32(qI == qL) != 0 {
		goto lZ
	}
l0:
	Iz = m.G1
	if Iz == 0 {
		goto l1
	}
l2:
	IA = m.G1
	if IA == 0 {
		goto l3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	IK = m.G1
	if IK == 1 {
		f = ak
		g = I
		h = dG
		i = U
		j = J
		k = S
		l = d
		n = e
		o = a9
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 38
		goto a
	}
	gM = qN
	goto dX
lR:
	Ig = m.G2
	Ih = m.G2
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)))
	*(*int32)(unsafe.Add(a, uint32(Ig))) = Ii - 8
	Ij = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(Ij)))
	Ik = *(*int32)(unsafe.Add(a, uint32(qF)))
	Il = *(*int32)(unsafe.Add(a, uint32(qF)+4))
	qG = Il
	qH = Ik
	goto lS
l4:
	IB = m.G2
	IC = *(*int32)(unsafe.Add(a, uint32(IB)))
	*(*int32)(unsafe.Add(a, uint32(IC))) = 0
	ID = m.G2
	IE = m.G2
	IF = *(*int32)(unsafe.Add(a, uint32(IE)))
	*(*int32)(unsafe.Add(a, uint32(ID))) = IF + 4
	IG = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(IG)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = dH
	*(*int32)(unsafe.Add(a, uint32(qM)+4)) = gL
	IH = m.G2
	II = m.G2
	IJ = *(*int32)(unsafe.Add(a, uint32(II)))
	*(*int32)(unsafe.Add(a, uint32(IH))) = IJ + 8
	qN = 0
	goto ah
lT:
	In = m.G2
	Io = m.G2
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
	*(*int32)(unsafe.Add(a, uint32(In))) = Ip - 4
	Iq = m.G2
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)))
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)))
	qI = Is
	goto lU
lV:
	Iu = m.G0
	qJ = Iu - 16
	m.G0 = qJ
	if uint32(a9) <= 111 {
		goto l5
	}
	qK = 0
l6:
	gL = qK
	dH = qJ
	goto lW
l5:
	Iv = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[32])))
	qK = Iv
	goto l6
lX:
	if gL != 0 {
		goto l2
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = a9
	goto lY
lZ:
	m.StepsLeft = b - 1
	Fn3907(m, 16905166, dH)
	a = m.M
	b = m.StepsLeft
	Iy = m.G1
	if Iy == 1 {
		goto l4
	}
	goto l0
l1:
	base.Wasm_trap_unreachable()
	for {
	}
l3:
	m.G0 = dH + 16
	qN = gL
	goto ah
dY:
	*(*int32)(unsafe.Add(a, uint32(c))) = gM
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn3907(m, 16817761, c)
	a = m.M
	b = m.StepsLeft
	IN = m.G1
	if IN == 1 {
		f = gM
		g = I
		h = dG
		i = U
		j = J
		k = S
		l = d
		n = e
		o = a9
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 39
		goto a
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	qP = U + 32
	IQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	kX = qP
	cw = IQ
	goto d5
d6:
	cx = 0
	IS = m.G1
	if IS == 2 {
		goto l7
	}
	qQ = cx
	qR = cx
	qS = cx
	kY = cx
	gO = cx
l8:
	I2 = m.G1
	if I2 == 2 {
		goto l9
	}
	gP = cx
ma:
	I9 = m.G1
	if I9 == 0 {
		goto mb
	}
	dJ = qQ
	gQ = qR
	gR = qS
mc:
	Jd = m.G1
	if gQ != 0 {
		goto md
	}
	qU = 1
me:
	if qU != 0 {
		goto mf
	}
	gS = dJ
mg:
	Ji = m.G1
	if Ji == 0 {
		goto mh
	}
	gT = gQ
mi:
	Jj = m.G1
	if base.B2i32(Jj == 0)|base.B2i32(gP == 1) != 0 {
		goto mj
	}
	dK = gS
mk:
	Jm = m.G1
	if Jm == 0 {
		goto ml
	}
	k0 = gT
	k1 = gO
mm:
	Jn = m.G1
	if base.B2i32(Jn == 0)|base.B2i32(gP == 2) != 0 {
		goto mn
	}
	q0 = kY
mo:
	Jq = m.G1
	if Jq == 0 {
		goto mp
	}
mq:
	q1 = dK
mr:
	Jr = m.G1
	if Jr == 0 {
		goto ms
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	JB = m.G1
	if JB == 1 {
		f = gN
		g = I
		h = kX
		i = cw
		j = J
		k = S
		l = d
		n = e
		o = kW
		p = ah
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 40
		goto a
	}
	k6 = q2
	goto d7
l7:
	IT = m.G2
	IU = m.G2
	IV = *(*int32)(unsafe.Add(a, uint32(IU)))
	*(*int32)(unsafe.Add(a, uint32(IT))) = IV - 20
	IW = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(IW)))
	IX = *(*int32)(unsafe.Add(a, uint32(dI)))
	IY = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	IZ = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	I0 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	I1 = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	qQ = IX
	qR = IY
	qS = IZ
	kY = I1
	gO = I0
	goto l8
A:
	Js = m.G2
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)))
	*(*int32)(unsafe.Add(a, uint32(Jt))) = k5
	Ju = m.G2
	Jv = m.G2
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	*(*int32)(unsafe.Add(a, uint32(Ju))) = Jw + 4
	Jx = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(Jx)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = k2
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = k3
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = k4
	*(*int32)(unsafe.Add(a, uint32(dL)+16)) = kY
	Jy = m.G2
	Jz = m.G2
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)))
	*(*int32)(unsafe.Add(a, uint32(Jy))) = JA + 20
	q2 = 0
	goto ai
l9:
	I3 = m.G2
	I4 = m.G2
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)))
	*(*int32)(unsafe.Add(a, uint32(I3))) = I5 - 4
	I6 = m.G2
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)))
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)))
	gP = I8
	goto ma
mb:
	Ja = m.G0
	qT = Ja - 16
	m.G0 = qT
	Jb = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Jc = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	dJ = Jb
	gQ = base.B2i32(Jc == 0)
	gR = qT
	goto mc
md:
	qU = Jd
	goto me
mf:
	Je = m.G1
	qV = 0
	if base.B2i32(Je == qV)|base.B2i32(gP == qV) != 0 {
		goto mt
	}
	kZ = dJ
mu:
	Jh = m.G1
	if Jh == 0 {
		q1 = kZ
		goto mr
	}
	gS = kZ
	goto mg
mt:
	m.StepsLeft = b - 1
	Jf = Fn4357(m, dJ, 8199, 24)
	a = m.M
	b = m.StepsLeft
	Jg = m.G1
	if Jg == 1 {
		k2 = dJ
		k3 = gQ
		k4 = gO
		k5 = 0
		goto A
	}
	kZ = Jf
	goto mu
mh:
	qW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gR)+12)) = qW
	gT = qW
	goto mi
mj:
	m.StepsLeft = b - 1
	Jk = Fn4356(m, gT, gS, 7, 24)
	a = m.M
	b = m.StepsLeft
	qX = 1
	Jl = m.G1
	if Jl == qX {
		k2 = gS
		k3 = gT
		k4 = gO
		k5 = qX
		goto A
	}
	dK = Jk
	goto mk
ml:
	qY = dK + 20
	*(*int32)(unsafe.Add(a, uint32(qY))) = 0
	qZ = dK + 12
	*(*int64)(unsafe.Add(a, uint32(qZ))) = 0
	k0 = qY
	k1 = qZ
	goto mm
mn:
	m.StepsLeft = b - 1
	Jo = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	Jp = m.G1
	if Jp == 1 {
		k2 = dK
		k3 = k0
		k4 = k1
		k5 = 2
		goto A
	}
	q0 = Jo
	goto mo
mp:
	*(*int32)(unsafe.Add(a, uint32(k1))) = 0
	*(*int32)(unsafe.Add(a, uint32(k0))) = q0
	goto mq
ms:
	m.G0 = gR + 16
	q2 = q1
	goto ai
d8:
	q3 = base.B2i32(cw == 0)
	if cw == 0 {
		eb = gN
		ec = I
		ed = q3
		ee = cw
		cI = J
		ef = S
		eg = d
		eh = e
		cJ = k6
		ei = ah
		ej = x
		ek = c
		el = K
		em = L
		en = N
		eo = O
		ep = P
		goto p
	}
	q4 = q3
	goto d9
eb:
	JE = *(*int32)(unsafe.Add(a, uint32(aw)))
	q9 = int32(uint32(JE)>>8) & 127
	gU = base.B2i32(q9 == 88)
	aA = q9
	goto ec
ed:
	if gU != 0 {
		rl = gU
		g1 = aA
		goto ej
	}
	JG = base.B2i32(aA == 52)
	if aA == 52 {
		sr = aS
		ss = I
		st = JG
		lN = aw
		su = J
		sv = S
		sw = d
		sx = e
		sy = az
		sz = aA
		sA = x
		sB = c
		sC = K
		sD = L
		sE = N
		sF = O
		sG = P
		goto fn
	}
	JH = base.B2i32(aA != 89)
	if aA != 89 {
		g5 = JH
		g6 = aw
		lq = aA
		goto eq
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	gV = 0
	JI = m.G0
	k8 = JI - 16
	if 174 < uint32(k7) {
		goto mv
	}
	dM = k7
mw:
	if dM == 0 {
		lc = gV
		goto aj
	}
	JJ = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(JJ) <= uint32(dM) {
		lc = gV
		goto aj
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(k8)+12)) = k9
	ra = k9 + 20
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(k9+16))))
	if JK&1 == 0 {
		goto mx
	}
	la = ra
my:
	rb = int32(uint32(dM) >> 9)
	JM = *(*int32)(unsafe.Add(a, uint32(la)))
	if uint32(JM) <= uint32(rb) {
		gW = gV
		goto ak
	}
	JN = *(*int32)(unsafe.Add(a, uint32(la+4)))
	lb = *(*int32)(unsafe.Add(a, uint32(JN+rb<<2)))
	if lb == 0 {
		gW = gV
		goto ak
	}
	rc = lb + 20
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(lb+16))))
	if JO&1 != 0 {
		goto mz
	}
	JP = *(*int32)(unsafe.Add(a, uint32(rc)))
	rd = JP
mA:
	gW = rd + dM&511<<3 + 8
ak:
	*(*int32)(unsafe.Add(a, uint32(k8)+8)) = k8 + 12
	if gW == 0 {
		goto mB
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(gW+4)))
	lc = JQ
aj:
	re = lc
mC:
	gX = re
	goto ee
mv:
	dM = int32(uint32(k7) >> 4)
	goto mw
mx:
	JL = *(*int32)(unsafe.Add(a, uint32(ra)))
	la = JL
	goto my
mz:
	rd = rc
	goto mA
mB:
	re = 0
	goto mC
ef:
	m.StepsLeft = b - 1
	JS = Fn2972(m, az, gX)
	a = m.M
	b = m.StepsLeft
	JT = m.G1
	if JT == 1 {
		f = aS
		g = I
		h = gX
		i = aw
		j = J
		k = S
		l = d
		n = e
		o = az
		p = aA
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 41
		goto a
	}
	gY = JS
	goto eg
eh:
	gZ = 0
	JV = m.G1
	if JV == 2 {
		goto mD
	}
	g0 = gZ
	le = gZ
	rf = gZ
mE:
	J3 = m.G1
	if J3 == 2 {
		goto mF
	}
	rg = gZ
mG:
	Ka = m.G1
	if Ka == 0 {
		goto mH
	}
	lf = rf
mI:
	Kc = m.G1
	rh = 0
	if base.B2i32(Kc == rh)|base.B2i32(rg == rh) != 0 {
		goto mJ
	}
	rj = g0
mK:
	Kf = m.G1
	if Kf == 0 {
		goto mL
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Kp = m.G1
	if Kp == 1 {
		f = aS
		g = I
		h = gY
		i = aw
		j = J
		k = S
		l = d
		n = e
		o = az
		p = aA
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 42
		goto a
	}
	lh = rk
	goto ei
mD:
	JW = m.G2
	JX = m.G2
	JY = *(*int32)(unsafe.Add(a, uint32(JX)))
	*(*int32)(unsafe.Add(a, uint32(JW))) = JY - 12
	JZ = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(JZ)))
	J0 = *(*int32)(unsafe.Add(a, uint32(ld)))
	J1 = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	J2 = *(*int32)(unsafe.Add(a, uint32(ld)+8))
	g0 = J0
	le = J1
	rf = J2
	goto mE
mM:
	Kg = m.G2
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)))
	*(*int32)(unsafe.Add(a, uint32(Kh))) = ri
	Ki = m.G2
	Kj = m.G2
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)))
	*(*int32)(unsafe.Add(a, uint32(Ki))) = Kk + 4
	Kl = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(Kl)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = g0
	*(*int32)(unsafe.Add(a, uint32(lg)+4)) = le
	*(*int32)(unsafe.Add(a, uint32(lg)+8)) = lf
	Km = m.G2
	Kn = m.G2
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)))
	*(*int32)(unsafe.Add(a, uint32(Km))) = Ko + 12
	rk = 0
	goto al
mF:
	J4 = m.G2
	J5 = m.G2
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)))
	*(*int32)(unsafe.Add(a, uint32(J4))) = J6 - 4
	J7 = m.G2
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)))
	J9 = *(*int32)(unsafe.Add(a, uint32(J8)))
	rg = J9
	goto mG
mH:
	Kb = *(*int32)(unsafe.Add(a, _consts[12]))
	lf = Kb
	goto mI
mJ:
	ri = 0
	m.StepsLeft = b - 1
	Kd = Fn7442(m, lf, g0, le, ri)
	a = m.M
	b = m.StepsLeft
	Ke = m.G1
	if Ke == 1 {
		goto mM
	}
	rj = Kd
	goto mK
mL:
	rk = rj
	goto al
ek:
	li = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	g2 = 0
	Ks = m.G0
	lj = Ks - 16
	if 174 < uint32(li) {
		goto mN
	}
	dN = li
mO:
	if dN == 0 {
		ln = g2
		goto am
	}
	Kt = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(Kt) <= uint32(dN) {
		ln = g2
		goto am
	}
	lk = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(lj)+12)) = lk
	rm = lk + 20
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(lk+16))))
	if Ku&1 == 0 {
		goto mP
	}
	ll = rm
mQ:
	rn = int32(uint32(dN) >> 9)
	Kw = *(*int32)(unsafe.Add(a, uint32(ll)))
	if uint32(Kw) <= uint32(rn) {
		g3 = g2
		goto an
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(ll+4)))
	lm = *(*int32)(unsafe.Add(a, uint32(Kx+rn<<2)))
	if lm == 0 {
		g3 = g2
		goto an
	}
	ro = lm + 20
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(lm+16))))
	if Ky&1 != 0 {
		goto mR
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = Kz
mS:
	g3 = rp + dN&511<<3 + 8
an:
	*(*int32)(unsafe.Add(a, uint32(lj)+8)) = lj + 12
	if g3 == 0 {
		goto mT
	}
	KA = *(*int32)(unsafe.Add(a, uint32(g3+4)))
	ln = KA
am:
	rq = ln
mU:
	g4 = rq
	goto el
mN:
	dN = int32(uint32(li) >> 4)
	goto mO
mP:
	Kv = *(*int32)(unsafe.Add(a, uint32(rm)))
	ll = Kv
	goto mQ
mR:
	rp = ro
	goto mS
mT:
	rq = 0
	goto mU
em:
	m.StepsLeft = b - 1
	KC = Fn2972(m, az, g4)
	a = m.M
	b = m.StepsLeft
	KD = m.G1
	if KD == 1 {
		f = aS
		g = I
		h = g4
		i = aw
		j = J
		k = S
		l = d
		n = e
		o = az
		p = g1
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 43
		goto a
	}
	rr = KC
	goto en
eo:
	lo = aw + 24
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	if lp != 0 {
		q7 = lo
		aw = lp
		q8 = g1
		goto ea
	}
	rs = lo
	rt = lp
	goto ep
er:
	ru = 0
	KG = m.G1
	if KG == 2 {
		goto mV
	}
	g7 = 16954403
	ls = 3
	rv = ru
mW:
	KO = m.G1
	if KO == 2 {
		goto mX
	}
	rw = ru
mY:
	KV = m.G1
	if KV == 0 {
		goto mZ
	}
	lt = rv
m0:
	KX = m.G1
	rx = 0
	if base.B2i32(KX == rx)|base.B2i32(rw == rx) != 0 {
		goto m1
	}
	rz = g7
m2:
	K0 = m.G1
	if K0 == 0 {
		goto m3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	La = m.G1
	if La == 1 {
		f = aS
		g = I
		h = g5
		i = g6
		j = J
		k = S
		l = d
		n = e
		o = az
		p = lq
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 44
		goto a
	}
	lv = rA
	goto es
mV:
	KH = m.G2
	KI = m.G2
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(KH))) = KJ - 12
	KK = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(KK)))
	KL = *(*int32)(unsafe.Add(a, uint32(lr)))
	KM = *(*int32)(unsafe.Add(a, uint32(lr)+4))
	KN = *(*int32)(unsafe.Add(a, uint32(lr)+8))
	g7 = KL
	ls = KM
	rv = KN
	goto mW
m4:
	K1 = m.G2
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)))
	*(*int32)(unsafe.Add(a, uint32(K2))) = ry
	K3 = m.G2
	K4 = m.G2
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)))
	*(*int32)(unsafe.Add(a, uint32(K3))) = K5 + 4
	K6 = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(K6)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = g7
	*(*int32)(unsafe.Add(a, uint32(lu)+4)) = ls
	*(*int32)(unsafe.Add(a, uint32(lu)+8)) = lt
	K7 = m.G2
	K8 = m.G2
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)))
	*(*int32)(unsafe.Add(a, uint32(K7))) = K9 + 12
	rA = 0
	goto ao
mX:
	KP = m.G2
	KQ = m.G2
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)))
	*(*int32)(unsafe.Add(a, uint32(KP))) = KR - 4
	KS = m.G2
	KT = *(*int32)(unsafe.Add(a, uint32(KS)))
	KU = *(*int32)(unsafe.Add(a, uint32(KT)))
	rw = KU
	goto mY
mZ:
	KW = *(*int32)(unsafe.Add(a, _consts[12]))
	lt = KW
	goto m0
m1:
	ry = 0
	m.StepsLeft = b - 1
	KY = Fn7442(m, lt, g7, ls, ry)
	a = m.M
	b = m.StepsLeft
	KZ = m.G1
	if KZ == 1 {
		goto m4
	}
	rz = KY
	goto m2
m3:
	rA = rz
	goto ao
eu:
	g9 = rB
	goto ev
ew:
	m.StepsLeft = b - 1
	Le = Fn5312(m, g8, I, J, 0)
	a = m.M
	b = m.StepsLeft
	Lf = m.G1
	if Lf == 1 {
		f = g8
		g = I
		h = lw
		i = lx
		j = J
		k = ly
		l = d
		n = e
		o = g9
		p = lz
		q = c
		r = K
		s = L
		t = N
		u = O
		v = P
		w = 45
		goto a
	}
	lA = Le
	goto ex
ey:
	if lA == 0 {
		aa = g9
		ab = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	aa = 1
	ab = c
	goto b
eA:
	rE = *(*int32)(unsafe.Add(a, uint32(ba)))
	dP = int32(uint32(rE)>>8)&127 - 43
	cy = rE
	goto eB
eC:
	switch dP {
	case 0:
	default:
		rV = bp
		rW = dP
		rX = ha
		rY = ba
		rZ = hc
		goto eO
	case 2:
		rH = dP
		rI = ha
		dT = ba
		rJ = hc
		goto eH
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(ba+20)))
	Lk = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	rF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = Lk<<(uint(rF)%32) | rF
	dQ = cy >> 15
	dR = c + 128
	dS = Lj
	goto eD
eE:
	rG = 1
	m.StepsLeft = b - 1
	Lm = Fn5308(m, bp, dQ, dS, 45, rG, dR)
	a = m.M
	b = m.StepsLeft
	Ln = m.G1
	if Ln == rG {
		f = bp
		g = dO
		h = dQ
		i = dR
		j = ba
		k = hb
		l = d
		n = e
		o = cy
		p = dS
		q = c
		r = hd
		s = he
		t = hf
		u = hg
		v = hh
		w = 46
		goto a
	}
	lB = Lm
	goto eF
eI:
	Lq = *(*int32)(unsafe.Add(a, uint32(dT+20)))
	Lr = *(*int32)(unsafe.Add(a, uint32(dT+24)))
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr+28)))
	rK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = Ls<<(uint(rK)%32) | rK
	hi = cy >> 15
	hj = c + 144
	hk = Lq
	goto eJ
eK:
	rL = 1
	m.StepsLeft = b - 1
	Lu = Fn5308(m, bp, hi, hk, 26, rL, hj)
	a = m.M
	b = m.StepsLeft
	Lv = m.G1
	if Lv == rL {
		f = bp
		g = dO
		h = hi
		i = hj
		j = dT
		k = hb
		l = d
		n = e
		o = cy
		p = hk
		q = c
		r = hd
		s = he
		t = hf
		u = hg
		v = hh
		w = 47
		goto a
	}
	rM = Lu
	goto eL
eM:
	rQ = dU + 8
	rR = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rR
	rS = rR + 4
	*(*int32)(unsafe.Add(a, uint32(rS))) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = dU
	rT = rS
	rU = rQ
	goto eN
eP:
	r0 = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = r0
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	r1 = 1
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if r2 == r0 {
		aa = r1
		ab = c
		goto b
	}
	r3 = dO + 12
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r4+4))) = r2
	Ly = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(r3))) = Ly
	Lz = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(Lz+8))) = r4
	aa = r1
	ab = c
	goto b
eR:
	r7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	dV = int32(uint32(r7)>>8)&127 - 43
	cF = r7
	goto eS
eT:
	switch dV {
	case 0:
	default:
		sm = dV
		hr = hl
		hs = cF
		lE = hm
		goto e5
	case 2:
		sa = dV
		sb = hl
		hn = cF
		sc = hm
		goto eY
	}
	LC = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	LD = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	r8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = LD<<(uint(r8)%32) | r8
	dW = cF >> 15
	dX = c + 160
	dY = LC
	goto eU
eV:
	r9 = 1
	m.StepsLeft = b - 1
	LF = Fn5308(m, aT, dW, dY, 45, r9, dX)
	a = m.M
	b = m.StepsLeft
	LG = m.G1
	if LG == r9 {
		f = aT
		g = bq
		h = dW
		i = dX
		j = ax
		k = cz
		l = d
		n = e
		o = cF
		p = dY
		q = c
		r = cA
		s = cB
		t = cC
		u = cD
		v = cE
		w = 48
		goto a
	}
	lC = LF
	goto eW
eZ:
	LJ = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	LK = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	LL = *(*int32)(unsafe.Add(a, uint32(LK+28)))
	sd = 1
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = LL<<(uint(sd)%32) | sd
	ho = hn >> 15
	hp = c + 176
	hq = LJ
	goto e0
e1:
	se = 1
	m.StepsLeft = b - 1
	LN = Fn5308(m, aT, ho, hq, 26, se, hp)
	a = m.M
	b = m.StepsLeft
	LO = m.G1
	if LO == se {
		f = aT
		g = bq
		h = ho
		i = hp
		j = ax
		k = cz
		l = d
		n = e
		o = hn
		p = hq
		q = c
		r = cA
		s = cB
		t = cC
		u = cD
		v = cE
		w = 49
		goto a
	}
	sf = LN
	goto e2
e3:
	lD = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(dZ+8))) = lD
	sj = lD + 4
	*(*int32)(unsafe.Add(a, uint32(sj))) = dZ
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = dZ
	sk = sj
	sl = lD
	goto e4
e6:
	d0 = sm
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn5423(m, aT, bq, d0, ax, 0)
	a = m.M
	b = m.StepsLeft
	LS = m.G1
	if LS == 1 {
		f = aT
		g = bq
		h = d0
		i = hr
		j = ax
		k = cz
		l = d
		n = e
		o = hs
		p = lE
		q = c
		r = cA
		s = cB
		t = cC
		u = cD
		v = cE
		w = 50
		goto a
	}
	goto e9
fa:
	hx = aT
	hy = bq
	hz = d0
	hA = hr
	hB = ax
	hC = cz
	d4 = d
	d5 = e
	hD = hs
	d6 = 10
	hE = x
	d7 = c
	hF = cA
	hG = cB
	hH = cC
	hI = cD
	hJ = cE
	goto q
fc:
	m.StepsLeft = b - 1
	LV = Fn6549(m, ht)
	a = m.M
	b = m.StepsLeft
	LW = m.G1
	if LW == 1 {
		f = aU
		g = d1
		h = lF
		i = lG
		j = d2
		k = br
		l = bs
		n = bt
		o = lH
		p = ht
		q = aV
		r = bv
		s = bw
		t = bx
		u = by
		v = bz
		w = 51
		goto a
	}
	aB = LV
	goto fd
fe:
	LY = *(*int32)(unsafe.Add(a, uint32(d2+20)))
	sn = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aV)+112)) = aB
	hu = sn >> 15
	bA = aV + 112
	lI = sn
	hv = LY
	goto ff
fg:
	so = 1
	m.StepsLeft = b - 1
	L0 = Fn5308(m, aU, hu, hv, 7, so, bA)
	a = m.M
	b = m.StepsLeft
	L2 = m.G1
	if L2 == so {
		f = aU
		g = d1
		h = hu
		i = bA
		j = lI
		k = br
		l = bs
		n = bt
		o = hv
		p = aB
		q = aV
		r = bv
		s = bw
		t = bx
		u = by
		v = bz
		w = 52
		goto a
	}
	bb = L0
	goto fh
fi:
	hw = bb + 8
	d3 = d1 + 12
	sp = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = sp
	*(*int32)(unsafe.Add(a, uint32(d3))) = bb
	*(*int32)(unsafe.Add(a, uint32(sp+4))) = bb
	L9 = base.B2i32(aB == 0)
	if aB == 0 {
		hx = aU
		hy = L9
		hz = hw
		hA = bA
		hB = bb
		hC = br
		d4 = bs
		d5 = bt
		hD = d3
		d6 = aB
		hE = bu
		d7 = aV
		hF = bv
		hG = bw
		hH = bx
		hI = by
		hJ = bz
		goto q
	}
	lJ = aB & 3
	if lJ != 0 {
		hx = aU
		hy = lJ
		hz = hw
		hA = bA
		hB = bb
		hC = br
		d4 = bs
		d5 = bt
		hD = d3
		d6 = aB
		hE = bu
		d7 = aV
		hF = bv
		hG = bw
		hH = bx
		hI = by
		hJ = bz
		goto q
	}
	lK = lJ
	lL = hw
	lM = d3
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn4361(m, aU, aB)
	a = m.M
	b = m.StepsLeft
	Mb = m.G1
	if Mb == 1 {
		f = aU
		g = lK
		h = lL
		i = bA
		j = bb
		k = br
		l = bs
		n = bt
		o = lM
		p = aB
		q = aV
		r = bv
		s = bw
		t = bx
		u = by
		v = bz
		w = 53
		goto a
	}
	goto fl
fm:
	sq = 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = sq
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6
	aa = sq
	ab = d7
	goto b
fo:
	hK = *(*int32)(unsafe.Add(a, uint32(lN+24)))
	hL = 0
	Me = m.G0
	lO = Me - 16
	if 174 < uint32(hK) {
		goto m5
	}
	d8 = hK
m6:
	if d8 == 0 {
		lS = hL
		goto ap
	}
	Mf = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(Mf) <= uint32(d8) {
		lS = hL
		goto ap
	}
	lP = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(lO)+12)) = lP
	sH = lP + 20
	Mg = int32(*(*uint8)(unsafe.Add(a, uint32(lP+16))))
	if Mg&1 == 0 {
		goto m7
	}
	lQ = sH
m8:
	sI = int32(uint32(d8) >> 9)
	Mi = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if uint32(Mi) <= uint32(sI) {
		hM = hL
		goto aq
	}
	Mj = *(*int32)(unsafe.Add(a, uint32(lQ+4)))
	lR = *(*int32)(unsafe.Add(a, uint32(Mj+sI<<2)))
	if lR == 0 {
		hM = hL
		goto aq
	}
	sJ = lR + 20
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(lR+16))))
	if Mk&1 != 0 {
		goto m9
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sK = Ml
na:
	hM = sK + d8&511<<3 + 8
aq:
	*(*int32)(unsafe.Add(a, uint32(lO)+8)) = lO + 12
	if hM == 0 {
		goto nb
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(hM+4)))
	lS = Mm
ap:
	sL = lS
nc:
	sM = hK
	sN = sL
	goto fp
m5:
	d8 = int32(uint32(hK) >> 4)
	goto m6
m7:
	Mh = *(*int32)(unsafe.Add(a, uint32(sH)))
	lQ = Mh
	goto m8
m9:
	sK = sJ
	goto na
nb:
	sL = 0
	goto nc
fq:
	m.StepsLeft = b - 1
	Mo = Fn2972(m, aW, bc)
	a = m.M
	b = m.StepsLeft
	Mp = m.G1
	if Mp == 1 {
		f = bB
		g = bC
		h = hN
		i = cG
		j = bD
		k = bE
		l = bF
		n = bG
		o = aW
		p = bc
		q = bI
		r = bJ
		s = bK
		t = bL
		u = bM
		v = bN
		w = 54
		goto a
	}
	lT = Mo
	goto fr
fs:
	d9 = 0
	Mr = m.G1
	if Mr == 2 {
		goto nd
	}
	al = aW
	sO = d9
	sP = d9
ne:
	Mz = m.G1
	if Mz == 2 {
		goto nf
	}
	hO = d9
ng:
	MG = m.G1
	if MG == 0 {
		goto nh
	}
	hP = d9
	hQ = sO
	cH = sP
	sS = d9
ni:
	MJ = m.G1
	MK = m.G1
	if MK != 0 {
		goto nj
	}
	if sS != 0 {
		goto ar
	}
	if hP&2048|al&3 != 0 {
		goto ar
	}
	sT = base.B2i32(hP&16415 != 16389)
nk:
	if sT != 0 {
		goto nl
	}
	sU = 1
nm:
	lW = 0
	ML = m.G1
	if base.B2i32(ML == lW)|base.B2i32(hO == lW) != 0 {
		goto nn
	}
	sV = lW
no:
	if sV != 0 {
		goto np
	}
nq:
	MN = m.G1
	if base.B2i32(MN == 0)|base.B2i32(hO == 1) != 0 {
		goto nr
	}
ns:
	MP = m.G1
	if MP == 0 {
		goto nt
	}
ar:
	MU = m.G1
	if base.B2i32(MU == 0)|base.B2i32(hO == 2) != 0 {
		goto nu
	}
nv:
	MW = m.G1
	if MW == 0 {
		goto nw
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	M6 = m.G1
	if M6 == 1 {
		f = bB
		g = bC
		h = lT
		i = cG
		j = bD
		k = bE
		l = bF
		n = bG
		o = aW
		p = bc
		q = bI
		r = bJ
		s = bK
		t = bL
		u = bM
		v = bN
		w = 55
		goto a
	}
	ea = s0
	goto ft
nd:
	Ms = m.G2
	Mt = m.G2
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(Ms))) = Mu - 12
	Mv = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(Mv)))
	Mw = *(*int32)(unsafe.Add(a, uint32(lU)))
	Mx = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	My = *(*int32)(unsafe.Add(a, uint32(lU)+8))
	al = Mw
	sO = Mx
	sP = My
	goto ne
B:
	MX = m.G2
	MY = *(*int32)(unsafe.Add(a, uint32(MX)))
	*(*int32)(unsafe.Add(a, uint32(MY))) = lY
	MZ = m.G2
	M0 = m.G2
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)))
	*(*int32)(unsafe.Add(a, uint32(MZ))) = M1 + 4
	M2 = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(M2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = al
	*(*int32)(unsafe.Add(a, uint32(lZ)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(lZ)+8)) = cH
	M3 = m.G2
	M4 = m.G2
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)))
	*(*int32)(unsafe.Add(a, uint32(M3))) = M5 + 12
	s0 = 0
	goto as
nf:
	MA = m.G2
	MB = m.G2
	MC = *(*int32)(unsafe.Add(a, uint32(MB)))
	*(*int32)(unsafe.Add(a, uint32(MA))) = MC - 4
	MD = m.G2
	ME = *(*int32)(unsafe.Add(a, uint32(MD)))
	MF = *(*int32)(unsafe.Add(a, uint32(ME)))
	hO = MF
	goto ng
nh:
	MH = m.G0
	sQ = MH - 16
	m.G0 = sQ
	lV = *(*int32)(unsafe.Add(a, uint32(al)))
	if lV&8192 != 0 {
		goto nx
	}
	MI = *(*int32)(unsafe.Add(a, uint32(al+12)))
	sR = MI
ny:
	hP = lV
	hQ = sR
	cH = sQ
	sS = base.B2i32(al == 0)
	goto ni
nx:
	sR = int32(uint32(lV)>>15) & 127
	goto ny
nj:
	sT = hP
	goto nk
nl:
	sU = MJ
	goto nm
nn:
	sV = sU
	goto no
np:
	m.StepsLeft = b - 1
	Fn7454(m, al)
	a = m.M
	b = m.StepsLeft
	MM = m.G1
	if MM == 1 {
		lY = 0
		goto B
	}
	goto nq
nr:
	m.StepsLeft = b - 1
	Fn2953(m, al)
	a = m.M
	b = m.StepsLeft
	sW = 1
	MO = m.G1
	if MO == sW {
		lY = sW
		goto B
	}
	goto ns
nt:
	if 2 <= hQ {
		goto nz
	}
nA:
	m.G0 = cH + 16
	s0 = al
	goto as
nz:
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = al
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if MQ&32 != 0 {
		goto nB
	}
	MR = *(*int32)(unsafe.Add(a, uint32(al+20)))
	hR = MR
nC:
	sX = hQ<<2 + hR
	if uint32(hR) < uint32(sX-4) {
		goto nD
	}
nE:
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cH + 12
	goto nA
nB:
	hR = al + 12
	goto nC
nD:
	hS = hR
	hT = sX - 8
nF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MS = *(*int32)(unsafe.Add(a, uint32(hS)))
	lX = 4
	sY = hT + lX
	MT = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = MT
	*(*int32)(unsafe.Add(a, uint32(sY))) = MS
	sZ = hS + lX
	if uint32(sZ) < uint32(hT) {
		hS = sZ
		hT = hT - lX
		goto nF
	}
	goto nE
nu:
	m.StepsLeft = b - 1
	Fn3997(m, al)
	a = m.M
	b = m.StepsLeft
	MV = m.G1
	if MV == 1 {
		lY = 2
		goto B
	}
	goto nv
nw:
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	s1 = 2
	s2 = 0
	M8 = m.G1
	if M8 == s1 {
		goto nG
	}
	hU = 16942493
	l9 = s1
	s3 = s2
nH:
	Ng = m.G1
	if Ng == 2 {
		goto nI
	}
	s4 = s2
nJ:
	Nn = m.G1
	if Nn == 0 {
		goto nK
	}
	ma = s3
nL:
	Np = m.G1
	s5 = 0
	if base.B2i32(Np == s5)|base.B2i32(s4 == s5) != 0 {
		goto nM
	}
	s7 = hU
nN:
	Ns = m.G1
	if Ns == 0 {
		goto nO
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	NC = m.G1
	if NC == 1 {
		f = bB
		g = bC
		h = ea
		i = cG
		j = bD
		k = bE
		l = bF
		n = bG
		o = aW
		p = bc
		q = bI
		r = bJ
		s = bK
		t = bL
		u = bM
		v = bN
		w = 56
		goto a
	}
	hV = s8
	goto fv
nG:
	M9 = m.G2
	Na = m.G2
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)))
	*(*int32)(unsafe.Add(a, uint32(M9))) = Nb - 12
	Nc = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(Nc)))
	Nd = *(*int32)(unsafe.Add(a, uint32(l8)))
	Ne = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	Nf = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	hU = Nd
	l9 = Ne
	s3 = Nf
	goto nH
nP:
	Nt = m.G2
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)))
	*(*int32)(unsafe.Add(a, uint32(Nu))) = s6
	Nv = m.G2
	Nw = m.G2
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	*(*int32)(unsafe.Add(a, uint32(Nv))) = Nx + 4
	Ny = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(Ny)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = hU
	*(*int32)(unsafe.Add(a, uint32(mb)+4)) = l9
	*(*int32)(unsafe.Add(a, uint32(mb)+8)) = ma
	Nz = m.G2
	NA = m.G2
	NB = *(*int32)(unsafe.Add(a, uint32(NA)))
	*(*int32)(unsafe.Add(a, uint32(Nz))) = NB + 12
	s8 = 0
	goto at
nI:
	Nh = m.G2
	Ni = m.G2
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)))
	*(*int32)(unsafe.Add(a, uint32(Nh))) = Nj - 4
	Nk = m.G2
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)))
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)))
	s4 = Nm
	goto nJ
nK:
	No = *(*int32)(unsafe.Add(a, _consts[12]))
	ma = No
	goto nL
nM:
	s6 = 0
	m.StepsLeft = b - 1
	Nq = Fn7442(m, ma, hU, l9, s6)
	a = m.M
	b = m.StepsLeft
	Nr = m.G1
	if Nr == 1 {
		goto nP
	}
	s7 = Nq
	goto nN
nO:
	s8 = s7
	goto at
fw:
	m.StepsLeft = b - 1
	NE = Fn3002(m, ea, hV)
	a = m.M
	b = m.StepsLeft
	NF = m.G1
	if NF == 1 {
		f = bB
		g = bC
		h = ea
		i = hV
		j = bD
		k = bE
		l = bF
		n = bG
		o = aW
		p = bc
		q = bI
		r = bJ
		s = bK
		t = bL
		u = bM
		v = bN
		w = 57
		goto a
	}
	s9 = NE
	goto fx
fy:
	m.StepsLeft = b - 1
	NH = Fn7416(m, cJ)
	a = m.M
	b = m.StepsLeft
	NI = m.G1
	if NI == 1 {
		f = eb
		g = ec
		h = ed
		i = ee
		j = cI
		k = ef
		l = eg
		n = eh
		o = cJ
		p = ei
		q = ek
		r = el
		s = em
		t = en
		u = eo
		v = ep
		w = 58
		goto a
	}
	ta = NH
	goto fz
fA:
	NK = *(*int32)(unsafe.Add(a, uint32(cI)))
	tb = NK
	goto fB
fD:
	tf = aD + 20
	NM = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(ao)+32)) = 3
	hW = mc >> 15
	eq = tf
	hX = NM
	hY = ao + 32
	goto fE
fF:
	tg = 1
	m.StepsLeft = b - 1
	NO = Fn5308(m, ay, hW, hX, 16, tg, hY)
	a = m.M
	b = m.StepsLeft
	NP = m.G1
	if NP == tg {
		f = ay
		g = aF
		h = aC
		i = hW
		j = aD
		k = eq
		l = bd
		n = be
		o = hX
		p = hY
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 59
		goto a
	}
	er = NO
	goto fG
fH:
	md = aF + 12
	th = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(er+8))) = th
	*(*int32)(unsafe.Add(a, uint32(md))) = er
	ti = th + 4
	*(*int32)(unsafe.Add(a, uint32(ti))) = er
	me = ti
	hZ = 0
	bU = md
	goto fI
fJ:
	m.StepsLeft = b - 1
	NS = Fn5312(m, ay, aF, aD, 0)
	a = m.M
	b = m.StepsLeft
	NT = m.G1
	if NT == 1 {
		f = ay
		g = aF
		h = aC
		i = me
		j = aD
		k = eq
		l = bd
		n = be
		o = hZ
		p = bU
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 60
		goto a
	}
	mf = NS
	goto fK
fL:
	if mf == 0 {
		aa = hZ
		ab = ao
		goto b
	}
	NV = *(*int32)(unsafe.Add(a, uint32(eq)))
	NW = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = aC
	h0 = NW >> 15
	cK = ao + 16
	h1 = NV
	goto fM
fN:
	tj = 1
	m.StepsLeft = b - 1
	NY = Fn5308(m, ay, h0, h1, 7, tj, cK)
	a = m.M
	b = m.StepsLeft
	NZ = m.G1
	if NZ == tj {
		f = ay
		g = aF
		h = aC
		i = h0
		j = aD
		k = cK
		l = bd
		n = be
		o = h1
		p = bU
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 61
		goto a
	}
	cL = NY
	goto fO
fP:
	tk = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(cL+8))) = tk
	*(*int32)(unsafe.Add(a, uint32(bU))) = cL
	*(*int32)(unsafe.Add(a, uint32(tk+4))) = cL
	es = base.B2i32(aC == 0)
	goto fQ
fR:
	if es != 0 {
		goto r
	}
	if aC&3 != 0 {
		goto r
	}
	goto fS
fT:
	m.StepsLeft = b - 1
	Fn4361(m, ay, aC)
	a = m.M
	b = m.StepsLeft
	N3 = m.G1
	if N3 == 1 {
		f = ay
		g = aF
		h = aC
		i = es
		j = aD
		k = cK
		l = bd
		n = be
		o = cL
		p = bU
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 62
		goto a
	}
	goto r
fU:
	N5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	N6 = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	N7 = *(*int32)(unsafe.Add(a, _consts[33]))
	et = N7
	eu = N5 >> 15
	h2 = N6
	goto fV
fW:
	tl = N8
	goto fX
fY:
	N9 = m.G1
	if base.B2i32(N9 == 0)|base.B2i32(bO == 63) != 0 {
		goto nQ
	}
	mg = et
nR:
	Oc = m.G1
	if Oc == 0 {
		goto nS
	}
nT:
	h3 = mg
	goto fZ
nQ:
	m.StepsLeft = b - 1
	Oa = Fn7829(m, 16881203, 16)
	a = m.M
	b = m.StepsLeft
	Ob = m.G1
	if Ob == 1 {
		f = ay
		g = aF
		h = aC
		i = es
		j = et
		k = cK
		l = bd
		n = be
		o = eu
		p = h2
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 63
		goto a
	}
	mg = Oa
	goto nR
nS:
	*(*int32)(unsafe.Add(a, _consts[33])) = mg
	goto nT
f0:
	tm = 0
	m.StepsLeft = b - 1
	Oe = Fn5346(m, ay, eu, h2, h3, 5, tm, 33, tm)
	a = m.M
	b = m.StepsLeft
	Of = m.G1
	if Of == 1 {
		f = ay
		g = aF
		h = aC
		i = es
		j = h3
		k = cK
		l = bd
		n = be
		o = eu
		p = h2
		q = ao
		r = bP
		s = bQ
		t = bR
		u = bS
		v = bT
		w = 64
		goto a
	}
	h4 = Oe
	goto f1
f2:
	*(*int32)(unsafe.Add(a, uint32(bd))) = 10
	tn = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = tn
	to = aF + 12
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(h4+8))) = tp
	*(*int32)(unsafe.Add(a, uint32(to))) = h4
	*(*int32)(unsafe.Add(a, uint32(tp+4))) = h4
	tq = tn
	goto f3
f4:
	m.G0 = ab + 208
	m.StepsLeft = b
	return aa
}
func Fn6379(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, rE, rF, rG, rH, rI, ap, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int32
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, F int32
	var b8, b9, kR, bi, bj, bk, bl, bm, kS, ar, O, ca, ad, Y, W, Q int32
	var R, aj, ah, af, ae, T, P, r7, r8, r9, sa, sb, sc, sd, e, se int32
	var sf, kT, bO, ay, sg, sh, kU, kV, f9, dt, du, si, cb, kW, ga, gb int32
	var gc, sj, kX, sk, sl, gd, kY, sm, ge, sn, kZ, k0, cc, dv, so, k1 int32
	var gf, sp, k2, k3, dw, an, Z, sq, dx, sr, ss, st, su, sv, cd, sw int32
	var sx, sy, sz, sA, gg, dy, k4, gh, k5, sB, sC, sD, sE, sF, sG, sH int32
	var gi, sI, k6, gj, gk, gl, sJ, k7, sK, sL, bP, sM, k8, sN, sO, k9 int32
	var gm, sP, la, sQ, sR, lb, lc, ld, sS, sT, sU, sV, sW, sX, ce, sY int32
	var sZ, s0, le, lf, s1, c, s2, lg, s3, a5, s4, s5, dz, lh, s6, gn int32
	var s7, s8, gp, li, gq, s9, a6, lj, ta, tb, dA, lk, gr, aP, a7, gs int32
	var cf, X, tc, a8, td, ll, lm, ln, te, dB, dC, bn, gt, tf, gu, tg int32
	var th, ti, tj, tk, gv, tl, tm, tn, dD, dE, cg, to, tp, tq, tr, ts int32
	var tt, tu, a9, tv, lo, gw, tw, tx, dF, ty, tz, lp, tA, az, tB, tC int32
	var ch, tD, lq, tE, tF, tG, lr, bQ, tH, tI, gx, tJ, ls, lt, dG, tK int32
	var tL, tM, dH, tN, ci, gy, tO, tP, tQ, cj, tR, tS, gz, tT, tU, tV int32
	var gA, tW, lu, lv, lw, tX, tY, tZ, lx, dI, t0, bo, bp, bq, br, t1 int32
	var t2, t3, t4, t5, t6, gB, t7, t8, t9, ly, ua, dJ, ub, uc, ud, ck int32
	var ue, lz, lA, dK, dL, dM, uf, lB, ug, uh, ui, uj, uk, dN, ul, um int32
	var un, uo, gC, gD, cl, lC, up, uq, ur, us, ut, uu, uv, lD, uw, ux int32
	var gE, gF, uy, lE, uz, uA, lF, uB, uC, uD, uE, uF, uG, uH, dO, uI int32
	var uJ, uK, lG, uL, gG, uM, cm, gH, aD, cn, uN, uO, aG, uP, lH, uQ int32
	var aE, gI, uR, gJ, uS, uT, uU, uV, uW, gK, uX, uY, uZ, dP, dQ, co int32
	var u0, u1, u2, u3, u4, u5, u6, ba, u7, lI, gL, u8, u9, dR, va, vb int32
	var lJ, vc, aA, vd, ve, cp, vf, lK, vg, vh, vi, lL, bR, vj, vk, gM int32
	var vl, lM, lN, dS, vm, vn, vo, dT, vp, cq, gN, vq, vr, vs, cr, vt int32
	var vu, gO, vv, vw, vx, gP, vy, lO, lP, lQ, vz, vA, vB, lR, dU, vC int32
	var bs, bt, bu, bv, vD, vE, vF, vG, vH, vI, gQ, vJ, vK, vL, lS, vM int32
	var dV, vN, vO, vP, lT, vQ, lU, lV, gR, bw, vR, lW, vS, vT, gS, vU int32
	var gT, vV, vW, vX, vY, vZ, gU, v0, v1, v2, dW, dX, cs, v3, v4, v5 int32
	var v6, v7, v8, v9, bb, wa, lX, gV, wb, wc, dY, wd, we, lY, wf, aB int32
	var wg, wh, ct, wi, lZ, wj, wk, wl, l1, bS, wm, wn, gW, wo, l2, l3 int32
	var dZ, wp, wq, wr, d0, ws, cu, gX, wt, wu, wv, cv, ww, wx, gY, wy int32
	var wz, wA, gZ, wB, l4, l5, l6, wC, wD, wE, l7, d1, wF, bx, by, bz int32
	var bA, wG, wH, wI, wJ, wK, wL, g0, wM, wN, wO, l8, wP, d2, wQ, wR int32
	var wS, g1, wT, l9, wU, wV, g2, wW, ma, aL, mb, wX, bB, wY, wZ, cw int32
	var mc, cx, d3, d4, w0, bT, w1, d5, md, me, g3, g4, mf, mg, aQ, d6 int32
	var mh, bU, g5, w2, d7, w3, g6, g7, mi, mj, g8, bV, w4, g9, w5, w6 int32
	var w7, w8, w9, mk, xa, xb, ml, mm, xc, xd, xe, xf, xg, xh, xi, mn int32
	var xj, xk, mo, xl, d8, d9, xm, xn, mp, ea, xo, mq, xp, xq, mr, ha int32
	var xr, xs, xt, xu, xv, xw, xx, ms, xy, xz, xA, mt, xB, aR, xC, xD int32
	var mu, xE, mv, eb, bW, xF, ec, xG, xH, cy, ed, cz, xI, xJ, xK, ee int32
	var xL, mw, xM, mx, my, ef, eg, bX, eh, mz, xN, mA, bY, hb, cA, bZ int32
	var ei, xO, bc, xP, mB, ej, mC, mD, mE, mF, aM, aS, b0, bC, aT, xQ int32
	var hc, xR, xS, xT, xU, xV, hd, xW, xX, xY, ek, el, cB, xZ, x0, x1 int32
	var x2, x3, x4, x5, bd, x6, mG, he, x7, x8, em, x9, ya, mH, yb, aC int32
	var yc, yd, cC, ye, mI, yf, yg, yh, mJ, b1, yi, yj, hf, yk, mK, mL int32
	var en, yl, ym, yn, eo, yo, cD, hg, yp, yq, yr, cE, ys, yt, hh, yu int32
	var yv, yw, hi, yx, mM, mN, mO, yy, yz, yA, mP, ep, yB, bD, bE, bF int32
	var bG, yC, yD, yE, yF, yG, yH, hj, yI, yJ, yK, mQ, yL, eq, yM, yN int32
	var yO, er, yP, mR, mS, hk, es, hl, yQ, mT, yR, yS, yT, yU, yV, et int32
	var yW, yX, yY, yZ, hm, hn, cF, mU, y0, y1, y2, y3, y4, y5, y6, mV int32
	var y7, y8, ho, hp, y9, mW, za, zb, mX, zc, zd, ze, zf, zg, zh, zi int32
	var eu, zj, zk, zl, mY, zm, mZ, bH, bI, as, at, aH, au, zn, m0, zo int32
	var zp, zq, zr, zs, hq, zt, zu, zv, hr, cG, hs, zw, zx, zy, zz, zA int32
	var zB, zC, ht, zD, zE, ev, zF, m1, m2, zG, zH, ew, zI, zJ, hu, zK int32
	var zL, m3, zM, m4, zN, m5, m6, m7, zO, zP, zQ, zR, zS, zT, hv, zU int32
	var zV, zW, m8, zX, hw, zY, m9, na, zZ, hx, ex, z0, hy, cH, z1, hz int32
	var nb, z2, z3, hA, nc, z4, z5, hB, nd, z6, z7, ne, ey, z8, hC, nf int32
	var ez, eA, z9, hD, Aa, Ab, Ac, Ad, Ae, hE, Af, Ag, Ah, hF, aU, ng int32
	var Ai, Aj, Ak, Al, Am, An, Ao, hG, Ap, Aq, hH, nh, eB, Ar, As, At int32
	var ni, Au, Av, hI, Aw, eC, Ax, Ay, nj, Az, nk, AA, nl, nm, AB, AC int32
	var AD, AE, AF, AG, hJ, AH, AI, AJ, nn, AK, no, AL, AM, np, nq, be int32
	var ax, eD, AN, eE, AO, hK, cI, AP, hL, nr, AQ, AR, hM, ns, AS, AT int32
	var hN, nt, AU, AV, nu, eF, AW, hO, nv, eG, AX, nw, AY, AZ, A0, A1 int32
	var A2, eH, A3, A4, A5, A6, hP, hQ, cJ, nx, A7, A8, A9, Ba, Bb, Bc int32
	var Bd, ny, Be, Bf, hR, hS, Bg, nz, Bh, Bi, nA, Bj, Bk, Bl, Bm, Bn int32
	var Bo, Bp, eI, Bq, Br, Bs, nB, Bt, nC, nD, Bu, Bv, cK, Bw, nE, Bx int32
	var By, Bz, nF, eJ, BA, BB, BC, E, BD, BE, cL, BF, nG, BG, BH, BI int32
	var hT, BJ, cM, BK, nH, nI, nJ, BL, nK, nL, BM, cN, hU, G, BN, nM int32
	var BO, BP, BQ, hV, BR, cO, BS, nN, nO, nP, BT, nQ, nR, BU, cP, hW int32
	var H, BV, nS, BW, BX, BY, hX, BZ, cQ, B0, nT, nU, nV, B1, nW, nX int32
	var B2, cR, hY, I, B3, nY, B4, B5, B6, hZ, B7, cS, B8, nZ, n0, n1 int32
	var B9, n2, n3, Ca, cT, h0, K, Cb, n4, Cc, Cd, Ce, h1, Cf, cU, Cg int32
	var n5, n6, n7, Ch, n8, n9, Ci, cV, h2, J, Cj, oa, Ck, Cl, Cm, h3 int32
	var Cn, cW, Co, ob, oc, od, Cp, oe, of, Cq, cX, h4, L, Cr, og, Cs int32
	var Ct, Cu, h5, Cv, cY, Cw, oh, oi, oj, Cx, ok, ol, Cy, cZ, h6, N int32
	var Cz, om, CA, CB, CC, h7, CD, c0, CE, on, oo, op, CF, oq, or, CG int32
	var c1, h8, U, CH, os, CI, CJ, CK, h9, CL, b2, CM, ot, ou, ov, ow int32
	var CN, ox, oy, ia, aF, V, CO, oz, CP, CQ, oA, CR, oB, CS, CT, oC int32
	var ib, CU, oD, CV, oE, CW, oF, b3, eK, CX, CY, CZ, oG, ic, C0, oH int32
	var C1, oI, C2, oJ, eL, C3, C4, C5, oK, id, C6, oL, C7, oM, C8, oN int32
	var ie, oO, C9, oP, aI, aJ, aK, oQ, oR, oS, oT, S, aa, ab, ac, bf int32
	var aN, oU, c2, eM, oV, bg, aV, Da, oW, ig, aO, Db, oX, Dc, Dd, oY int32
	var oZ, o0, eN, bh, De, o1, Df, Dg, o2, Dh, Di, eO, Dj, o3, o4, o5 int32
	var o6, ih, bJ, bK, Dk, c3, Dl, o7, ii, ij, ik, Dm, Dn, Do, o8, il int32
	var Dp, Dq, im, Dr, Ds, eP, c4, Dt, Du, Dv, bL, Dw, eQ, Dx, o9, Dy int32
	var pa, Dz, pb, in, io, ip, DA, pc, DB, DC, DD, DE, DF, eR, DG, DH int32
	var DI, DJ, iq, ir, c5, pd, DK, DL, DM, DN, DO, DP, DQ, pe, DR, DS int32
	var is, it, DT, pf, DU, DV, pg, DW, DX, DY, DZ, D0, D1, D2, eS, D3 int32
	var D4, D5, ph, D6, pi, iu, iv, D7, pj, D8, D9, pk, Ea, eT, iw, ix int32
	var iy, iz, Eb, Ec, Ed, ak, ag, eU, ai, iA, al, Ee, eV, pl, iB, pm int32
	var Ef, iC, pn, po, iD, Eg, eW, iE, iF, iG, bM, d, am, Eh, eX, Ei int32
	var c6, Ej, iH, Ek, El, pp, eY, Em, iI, pq, En, Eo, iJ, pr, Ep, Eq int32
	var iK, ps, Er, Es, pt, eZ, Et, iL, iM, e0, Eu, iN, Ev, Ew, Ex, Ey int32
	var Ez, iO, EA, EB, EC, iP, aW, pu, ED, EE, EF, EG, EH, EI, EJ, iQ int32
	var EK, EL, iR, pv, e1, EM, EN, EO, pw, EP, EQ, iS, ER, e2, ES, ET int32
	var px, EU, py, EV, pz, pA, EW, EX, EY, EZ, E0, E1, iT, E2, E3, E4 int32
	var pB, E5, iU, E6, iV, E7, pC, E8, E9, Fa, Fb, Fc, iW, Fd, Fe, Ff int32
	var iX, c7, iY, Fg, Fh, Fi, Fj, Fk, Fl, Fm, iZ, Fn, Fo, e3, Fp, pD int32
	var pE, Fq, Fr, e4, Fs, Ft, i0, Fu, Fv, pF, Fw, pG, Fx, pH, pI, pJ int32
	var Fy, Fz, FA, FB, FC, FD, i1, FE, FF, FG, pK, FH, i2, FI, e5, FJ int32
	var aX, FK, e6, FL, c8, FM, i3, FN, FO, pL, e7, FP, i4, pM, FQ, FR int32
	var i5, pN, FS, FT, i6, pO, FU, FV, pP, e8, FW, i7, i8, e9, FX, i9 int32
	var FY, FZ, F0, F1, F2, ja, F3, F4, F5, jb, aY, pQ, F6, F7, F8, F9 int32
	var Ga, Gb, Gc, jc, Gd, Ge, jd, pR, fa, Gf, Gg, Gh, pS, Gi, Gj, je int32
	var Gk, fb, Gl, Gm, pT, Gn, pU, Go, pV, pW, Gp, Gq, Gr, Gs, Gt, Gu int32
	var jf, Gv, Gw, Gx, pX, Gy, jg, Gz, GA, GB, jh, GC, ji, GD, pY, GE int32
	var GF, GG, GH, GI, jj, GJ, GK, GL, jk, c9, jl, GM, GN, GO, GP, GQ int32
	var GR, GS, jm, GT, GU, fc, GV, pZ, p0, GW, GX, fd, GY, GZ, jn, G3 int32
	var G4, p1, G5, p2, G6, p3, p4, p5, G7, G8, G9, Ha, Hb, Hc, jo, Hd int32
	var He, Hf, p6, Hg, jp, Hh, Hi, Hj, jq, Hk, fe, Hl, b4, Hm, ff, Hn int32
	var da, Ho, jr, Hp, Hq, p7, fg, Hr, js, p8, Hs, Ht, jt, p9, Hu, Hv int32
	var ju, qa, Hw, Hx, qb, fh, Hy, jv, jw, fi, Hz, jx, HA, HB, HC, HD int32
	var HE, jy, HF, HG, HH, jz, aZ, qc, HI, HJ, HK, HL, HM, HN, HO, jA int32
	var HP, HQ, jB, qd, fj, HR, HS, HT, qe, HU, HV, jC, HW, fk, HX, HY int32
	var qf, HZ, qg, H0, qh, qi, H1, H2, H3, H4, H5, H6, jD, H7, H8, H9 int32
	var qj, Ia, qk, jE, Ib, ql, Ic, Id, jF, Ie, fl, If, b5, Ig, fm, Ih int32
	var db, Ii, jG, Ij, Ik, qm, fn, Il, jH, qn, Im, In, jI, qo, Io, Ip int32
	var jJ, qp, Iq, Ir, qq, fo, Is, jK, jL, fp, It, jM, Iu, Iv, Iw, Ix int32
	var Iy, jN, Iz, IA, IB, jO, a0, qr, IC, ID, IE, IF, IG, IH, II, jP int32
	var IJ, IK, jQ, qs, fq, IL, IM, IN, qt, IO, IP, jR, IQ, fr, IR, IS int32
	var qu, IT, qv, IU, qw, qx, IV, IW, IX, IY, IZ, I0, jS, I1, I2, I3 int32
	var qy, I4, qz, jT, I5, I6, I7, jU, I8, dc, I9, Ja, dd, qA, Jb, qB int32
	var Jc, Jd, Je, Jf, Jg, jV, Jh, Ji, Jj, jW, de, jX, Jk, Jl, Jm, Jn int32
	var Jo, Jp, Jq, jY, Jr, Js, fs, Jt, qC, qD, Ju, Jv, ft, Jw, Jx, jZ int32
	var Jy, Jz, qE, JA, qF, JB, qG, qH, qI, JC, JD, JE, JF, JG, JH, j0 int32
	var JI, JJ, JK, qJ, JL, qK, JM, j1, j2, JN, df, JO, j3, JP, JQ, qL int32
	var fu, JR, j4, qM, JS, JT, j5, qN, JU, JV, j6, qO, JW, JX, qP, fv int32
	var JY, j7, j8, fw, fx, JZ, j9, J0, J1, J2, J3, J4, ka, J5, J6, J7 int32
	var kb, a1, qQ, J8, J9, Ka, Kb, Kc, Kd, Ke, kc, Kf, Kg, kd, qR, fy int32
	var Kh, Ki, Kj, qS, Kk, Kl, ke, Km, fz, Kn, Ko, qT, Kp, qU, Kq, qV int32
	var qW, Kr, Ks, Kt, Ku, Kv, Kw, kf, Kx, Ky, Kz, qX, KA, kg, KB, fA int32
	var qY, KC, b6, KD, KE, dg, KF, qZ, KG, KH, KI, dh, KJ, KK, di, KL int32
	var kh, KM, KN, q0, fB, KO, ki, q1, KP, KQ, kj, q2, KR, KS, kk, q3 int32
	var KT, KU, q4, fC, KV, kl, km, dj, KW, kn, KX, KY, KZ, K0, K1, ko int32
	var K2, K3, K4, kp, a2, q5, K5, K6, K7, K8, K9, La, Lb, kq, Lc, Ld int32
	var kr, q6, fD, Le, Lf, Lg, q7, Lh, Li, ks, Lj, fE, Lk, Ll, q8, Lm int32
	var q9, Ln, ra, rb, Lo, Lp, Lq, Lr, Ls, Lt, kt, Lu, Lv, Lw, rc, Lx int32
	var ku, Ly, rd, b7, Lz, fF, LA, LB, dk, LC, LD, LE, kv, LF, LG, LH int32
	var kw, LI, fG, re, LJ, a3, LK, LL, dl, LM, rf, LN, LO, dm, LP, LQ int32
	var LR, kx, LS, LT, LU, ky, LV, kz, LW, rg, LX, LY, dn, LZ, L0, do int32
	var L2, kA, L6, L9, rh, fH, Ma, kB, ri, Mb, Mc, kC, rj, Md, Me, kD int32
	var rk, Mf, Mg, rl, fI, Mh, kE, kF, dp, Mi, kG, Mj, Mk, Ml, Mm, Mn int32
	var kH, Mo, Mp, Mq, kI, a4, rm, Mr, Ms, Mt, Mu, Mv, Mw, Mx, kJ, My int32
	var Mz, kK, rn, fJ, MA, MB, MC, ro, MD, ME, kL, MF, fK, MG, MH, rp int32
	var MI, rq, MJ, rr, rs, MK, ML, MM, MN, MO, MP, kM, MQ, MR, MS, rt int32
	var MT, kN, MU, dq, ru, MV, MW, bN, rv, MX, MY, MZ, kO, M0, fL, M1 int32
	var rw, kP, M2, M3, M4, rx, av, aw, M5, ry, rz, rA, M6, rB, dr, fM int32
	var M7, rC, M8, M9, Na, rD, kQ, Nb, ds, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, Nc int32
	var Nd, Ne, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, Nf, Ng, Nh, Ni, Nj, Nk int32
	var aq, Nl, Nm, Nn int32
	var No int64
	ao = 0
	rE = m.G1
	if rE == 2 {
		goto a0
	}
	F = l0
	b8 = ao
	b9 = ao
	kR = ao
	bi = ao
	bj = ao
	bk = ao
	bl = ao
	bm = ao
	kS = ao
	ar = ao
	O = ao
	ca = ao
	ad = ao
	Y = ao
	W = ao
	Q = ao
	R = ao
	aj = ao
	ah = ao
	af = ao
	ae = ao
	T = ao
	P = ao
a1:
	r7 = m.G1
	if r7 == 2 {
		goto a2
	}
	e = ao
a3:
	se = m.G1
	if se == 0 {
		goto a4
	}
	bO = kR
	ay = kS
a5:
	sg = m.G1
	if sg == 0 {
		goto a6
	}
	f9 = b8
	dt = b9
	du = bO
a7:
	si = m.G1
	if si == 0 {
		goto a8
	}
	gb = f9
	gc = ca
a9:
	sj = m.G1
	kX = 0
	if base.B2i32(sj == kX)|base.B2i32(e == kX) != 0 {
		goto ba
	}
bb:
	sl = m.G1
	if sl == 0 {
		goto bc
	}
	gd = gb
	kY = gc
bd:
	sm = m.G1
	if sm == 0 {
		goto be
	}
	dw = dt
	an = du
	Z = kY
bf:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(e == 1) != 0 {
		goto bg
	}
	c = bk
bh:
	s2 = m.G1
	if s2 == 0 {
		goto bi
	}
	gr = gd
	aP = dw
	a7 = bi
	gs = bj
	cf = bl
	X = bm
bj:
	tc = m.G1
	if tc == 0 {
		goto bk
	}
	bn = gr
	gt = gs
bl:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(e == 2) != 0 {
		goto bm
	}
	dJ = gt
bn:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(e == 3) != 0 {
		goto bo
	}
	ck = dJ
bp:
	ue = m.G1
	if ue == 0 {
		goto bq
	}
	dK = bn
	dL = aP
	dM = cf
br:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(e == 4) != 0 {
		goto bs
	}
	gG = dL
bt:
	uM = m.G1
	if uM == 0 {
		bH = dK
		bI = gG
		as = a7
		at = ck
		aH = dM
		au = ar
		goto h
	}
	cm = dK
	gH = gG
	aD = ck
	cn = dM
bu:
	uN = m.G1
	if uN == 0 {
		goto bv
	}
	aG = a7
bw:
	uP = m.G1
	if uP == 0 {
		goto bx
	}
	aE = cm
	gI = gH
by:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(e == 5) != 0 {
		goto bz
	}
	dV = gI
bA:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(e == 6) != 0 {
		goto bB
	}
	lT = dV
bC:
	vQ = m.G1
	if vQ == 0 {
		goto bD
	}
	gR = lT
	bw = cn
bE:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(e == 7) != 0 {
		goto bF
	}
	gS = gR
bG:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(e == 8) != 0 {
		goto bH
	}
	d2 = gS
bI:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(e == 9) != 0 {
		goto bJ
	}
	g1 = d2
bK:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(e == 10) != 0 {
		goto bL
	}
	g2 = g1
bM:
	wW = m.G1
	if wW == 0 {
		bH = aE
		bI = g2
		as = aG
		at = aD
		aH = bw
		au = ar
		goto h
	}
	ma = aE
	aL = g2
	mb = bw
bN:
	wX = m.G1
	if wX == 0 {
		goto bO
	}
	cx = ma
	d3 = aD
	d4 = mb
bP:
	w0 = m.G1
	if w0 == 0 {
		goto bQ
	}
	mf = aG
	mg = d3
bR:
	aQ = cx
	d6 = mf
	mh = mg
	bU = d4
	g5 = ar
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w2 = m.G1
	if w2 != 0 {
		goto bT
	}
	d7 = base.B2i32(bU&65536 == 0)
bU:
	w3 = m.G1
	if w3 == 0 {
		goto bV
	}
	g8 = d7
	bV = g5
bW:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(e == 11) != 0 {
		goto bX
	}
	aR = g8
bY:
	xC = m.G1
	if xC == 0 {
		goto bZ
	}
	eb = d6
	bW = bU
b0:
	xF = m.G1
	if xF == 0 {
		goto b1
	}
	cy = eb
	ed = aR
	cz = bV
b2:
	xI = m.G1
	if base.B2i32(xI == 0)|base.B2i32(e == 12) != 0 {
		goto b3
	}
	ee = ed
b4:
	xL = m.G1
	if xL == 0 {
		goto b5
	}
	mx = ee
	my = bW
b6:
	ef = cy
	eg = mx
	bX = my
	eh = cz
k:
	if bX != 0 {
		goto b7
	}
	mz = aQ + 16
b8:
	xN = m.G1
	if xN != 0 {
		goto b9
	}
	mA = mz
ca:
	bY = ef
	hb = eg
	cA = bX
	bZ = eh
	ei = mA
B:
	xO = m.G1
	if xO == 0 {
		goto cb
	}
	mD = ei
	mE = hb
	mF = cA
cc:
	aM = mD
	aS = bY
	b0 = mE
	bC = mF
	aT = bZ
i:
	xQ = m.G1
	if base.B2i32(xQ == 0)|base.B2i32(e == 13) != 0 {
		goto cd
	}
	eq = b0
ce:
	yM = m.G1
	if base.B2i32(yM == 0)|base.B2i32(e == 14) != 0 {
		goto cf
	}
	er = eq
cg:
	yP = m.G1
	if yP == 0 {
		goto ch
	}
	hk = aM
	es = aL
	hl = bC
ci:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(e == 15) != 0 {
		goto cj
	}
	mZ = es
ck:
	bH = hk
	bI = mZ
	as = aS
	at = er
	aH = hl
	au = aT
h:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(e == 16) != 0 {
		goto cl
	}
	hw = bI
cm:
	zY = m.G1
	if zY == 0 {
		goto cn
	}
	ez = bH
	eA = an
co:
	z9 = m.G1
	if base.B2i32(z9 == 0)|base.B2i32(e == 17) != 0 {
		goto cp
	}
	no = eA
cq:
	AL = m.G1
	if AL == 0 {
		goto cr
	}
	be = ez
	ax = hw
	eD = no
cs:
	AN = m.G1
	if AN == 0 {
		goto ct
	}
	eG = eD
cu:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(e == 18) != 0 {
		goto cv
	}
	nC = eG
cw:
	nD = nC
cx:
	Bu = m.G1
	if Bu == 0 {
		goto cy
	}
	cK = nD
cz:
	Bw = m.G1
	if cK != 0 {
		goto cA
	}
	nE = 1
cB:
	if nE != 0 {
		goto cC
	}
	eJ = cK
cD:
	BA = m.G1
	if base.B2i32(BA == 0)|base.B2i32(e == 20) != 0 {
		goto cE
	}
	E = aH
cF:
	BD = m.G1
	if BD == 0 {
		goto cG
	}
	cL = be
cH:
	BF = m.G1
	if cL != 0 {
		goto cI
	}
	nG = 1
cJ:
	if nG != 0 {
		goto cK
	}
	cM = cL
cL:
	BK = m.G1
	if BK == 0 {
		goto cM
	}
	cN = cM
	hU = eJ
	G = aj
cN:
	BN = m.G1
	if cN != 0 {
		goto cO
	}
	nM = 1
cP:
	if nM != 0 {
		goto cQ
	}
	cO = cN
cR:
	BS = m.G1
	if BS == 0 {
		goto cS
	}
	cP = cO
	hW = hU
	H = ah
cT:
	BV = m.G1
	if cP != 0 {
		goto cU
	}
	nS = 1
cV:
	if nS != 0 {
		goto cW
	}
	cQ = cP
cX:
	B0 = m.G1
	if B0 == 0 {
		goto cY
	}
	cR = cQ
	hY = hW
	I = af
cZ:
	B3 = m.G1
	if cR != 0 {
		goto c0
	}
	nY = 1
c1:
	if nY != 0 {
		goto c2
	}
	cS = cR
c3:
	B8 = m.G1
	if B8 == 0 {
		goto c4
	}
	cT = cS
	h0 = hY
	K = ae
c5:
	Cb = m.G1
	if cT != 0 {
		goto c6
	}
	n4 = 1
c7:
	if n4 != 0 {
		goto c8
	}
	cU = cT
c9:
	Cg = m.G1
	if Cg == 0 {
		goto da
	}
	cV = cU
	h2 = h0
	J = ad
db:
	Cj = m.G1
	if cV != 0 {
		goto dc
	}
	oa = 1
dd:
	if oa != 0 {
		goto de
	}
	cW = cV
df:
	Co = m.G1
	if Co == 0 {
		goto dg
	}
	cX = cW
	h4 = h2
	L = Y
dh:
	Cr = m.G1
	if cX != 0 {
		goto di
	}
	og = 1
dj:
	if og != 0 {
		goto dk
	}
	cY = cX
dl:
	Cw = m.G1
	if Cw == 0 {
		goto dm
	}
	cZ = cY
	h6 = h4
	N = W
dn:
	Cz = m.G1
	if cZ != 0 {
		goto do
	}
	om = 1
dp:
	if om != 0 {
		goto dq
	}
	c0 = cZ
dr:
	CE = m.G1
	if CE == 0 {
		goto ds
	}
	c1 = c0
	h8 = h6
	U = T
dt:
	CH = m.G1
	if c1 != 0 {
		goto du
	}
	os = 1
dv:
	if os != 0 {
		goto dw
	}
	b2 = c1
dx:
	CM = m.G1
	if CM == 0 {
		goto dy
	}
	ia = h8
	aF = Q
	V = R
dz:
	CO = m.G1
	if base.B2i32(CO == 0)|base.B2i32(e == 30) != 0 {
		goto dA
	}
	oA = ia
dB:
	CR = m.G1
	if CR == 0 {
		goto dC
	}
	oR = b2
	oS = ax
	oT = oA
	S = at
	aa = O
	ab = aF
	ac = P
dD:
	bf = F
	aN = oR
	oU = oS
	c2 = oT
	eM = as
	oV = X
	bg = au
	aV = Z
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Da = m.G1
	if Da == 0 {
		goto dF
	}
	ig = oU
	aO = oV
dG:
	Db = m.G1
	if Db == 0 {
		goto dH
	}
	eN = ig
	bh = eM
dI:
	De = m.G1
	if base.B2i32(De == 0)|base.B2i32(e == 31) != 0 {
		goto dJ
	}
	o2 = c2
dK:
	Dh = m.G1
	if Dh == 0 {
		goto dL
	}
	eO = o2
dM:
	Dj = m.G1
	if Dj == 0 {
		goto dN
	}
	o6 = bf
	ih = aN
	bJ = eN
	bK = eO
dO:
	Dk = m.G1
	if Dk == 0 {
		goto dP
	}
	ij = o6
	ik = ih
dQ:
	Dm = m.G1
	if base.B2i32(Dm == 0)|base.B2i32(e == 32) != 0 {
		goto dR
	}
dS:
	Do = m.G1
	if Do == 0 {
		goto dT
	}
	o8 = ij
	il = ik
dU:
	Dp = m.G1
	if Dp == 0 {
		goto dV
	}
	eP = o8
	c4 = aV
dW:
	Dt = m.G1
	if base.B2i32(Dt == 0)|base.B2i32(e == 33) != 0 {
		goto dX
	}
	bL = il
dY:
	Dw = m.G1
	if Dw != 0 {
		goto dZ
	}
	eQ = base.B2i32(bL == 2)
d0:
	Dx = m.G1
	if Dx == 0 {
		goto d1
	}
	io = eQ
	ip = bL
d2:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(e == 34) != 0 {
		goto d3
	}
	pi = io
d4:
	iu = pi
	iv = ip
d5:
	D7 = m.G1
	if base.B2i32(D7 == 0)|base.B2i32(e == 35) != 0 {
		goto d6
	}
	pk = iu
d7:
	Ea = m.G1
	if Ea == 0 {
		goto d8
	}
	eT = pk
	iw = iv
	ix = bJ
	iy = bK
	iz = c4
d9:
	Eb = m.G1
	if base.B2i32(Eb == 0)|base.B2i32(e == 36) != 0 {
		goto ea
	}
eb:
	Ed = m.G1
	if Ed == 0 {
		goto ec
	}
	ak = eT
	ag = iw
	eU = ix
	ai = iy
	iA = bh
	al = iz
C:
	Ee = m.G1
	if Ee == 0 {
		goto ed
	}
	iG = eU
	bM = iA
	d = aO
	am = bg
ee:
	Eh = m.G1
	if Eh == 0 {
		goto ef
	}
	eX = iG
eg:
	Ei = m.G1
	if Ei == 0 {
		goto eh
	}
	e0 = eX
ei:
	Eu = m.G1
	if base.B2i32(Eu == 0)|base.B2i32(e == 37) != 0 {
		goto ej
	}
	iU = e0
ek:
	E6 = m.G1
	if E6 == 0 {
		av = iU
		aw = bM
		goto b
	}
	iV = iU
el:
	E7 = m.G1
	if base.B2i32(E7 == 0)|base.B2i32(e == 38) != 0 {
		goto em
	}
	i2 = iV
en:
	FI = m.G1
	if FI == 0 {
		av = i2
		aw = bM
		goto b
	}
	e5 = i2
eo:
	FJ = m.G1
	if FJ != 0 {
		goto ep
	}
	aX = base.B2i32(e5 != H)
eq:
	FK = m.G1
	if FK == 0 {
		goto er
	}
	e6 = e5
es:
	FL = m.G1
	if FL == 0 {
		goto et
	}
	e9 = e6
eu:
	FX = m.G1
	if base.B2i32(FX == 0)|base.B2i32(e == 39) != 0 {
		goto ev
	}
	jg = e9
ew:
	Gz = m.G1
	if base.B2i32(Gz == 0)|base.B2i32(e == 40) != 0 {
		goto ex
	}
	jh = jg
ey:
	GC = m.G1
	if GC == 0 {
		av = jh
		aw = aX
		goto b
	}
	ji = jh
ez:
	GD = m.G1
	if base.B2i32(GD == 0)|base.B2i32(e == 41) != 0 {
		goto eA
	}
	jp = ji
eB:
	Hh = m.G1
	if base.B2i32(Hh == 0)|base.B2i32(e == 42) != 0 {
		goto eC
	}
	jq = jp
eD:
	Hk = m.G1
	if Hk == 0 {
		av = jq
		aw = aX
		goto b
	}
	fe = jq
eE:
	Hl = m.G1
	if Hl != 0 {
		goto eF
	}
	b4 = base.B2i32(fe != I)
eG:
	Hm = m.G1
	if Hm == 0 {
		goto eH
	}
	ff = fe
eI:
	Hn = m.G1
	if Hn == 0 {
		goto eJ
	}
	fi = ff
eK:
	Hz = m.G1
	if base.B2i32(Hz == 0)|base.B2i32(e == 43) != 0 {
		goto eL
	}
	qk = fi
eM:
	jE = qk
eN:
	Ib = m.G1
	if base.B2i32(Ib == 0)|base.B2i32(e == 44) != 0 {
		goto eO
	}
	jF = jE
eP:
	Ie = m.G1
	if Ie == 0 {
		av = jF
		aw = b4
		goto b
	}
	fl = jF
eQ:
	If = m.G1
	if If != 0 {
		goto eR
	}
	b5 = base.B2i32(fl != K)
eS:
	Ig = m.G1
	if Ig == 0 {
		goto eT
	}
	fm = fl
eU:
	Ih = m.G1
	if Ih == 0 {
		goto eV
	}
	fp = fm
eW:
	It = m.G1
	if base.B2i32(It == 0)|base.B2i32(e == 45) != 0 {
		goto eX
	}
	qz = fp
eY:
	jT = qz
eZ:
	I5 = m.G1
	if base.B2i32(I5 == 0)|base.B2i32(e == 46) != 0 {
		goto e0
	}
	jU = jT
e1:
	I8 = m.G1
	if I8 == 0 {
		av = jU
		aw = b5
		goto b
	}
	dc = jU
e2:
	I9 = m.G1
	Ja = m.G1
	if Ja != 0 {
		goto e3
	}
	dd = base.B2i32(dc != J)
e4:
	if dd != 0 {
		goto e5
	}
	qA = 1
e6:
	if qA != 0 {
		goto e7
	}
	fA = dc
	qY = dd
e8:
	KC = m.G1
	if KC != 0 {
		goto e9
	}
	b6 = base.B2i32(fA != L)
fa:
	KD = m.G1
	if KD == 0 {
		goto fb
	}
	dg = fA
fc:
	KF = m.G1
	if dg != 0 {
		goto fd
	}
	qZ = 1
fe:
	if qZ != 0 {
		goto ff
	}
	rd = dg
	b7 = b6
fg:
	Lz = m.G1
	if Lz != 0 {
		goto fh
	}
	fF = base.B2i32(ag <= 0)
fi:
	LA = m.G1
	if LA == 0 {
		goto fj
	}
	dk = fF
fk:
	LC = m.G1
	if base.B2i32(LC == 0)|base.B2i32(e == 51) != 0 {
		goto fl
	}
fm:
	LE = m.G1
	if LE == 0 {
		av = dk
		aw = b7
		goto b
	}
	kv = dk
fn:
	LF = m.G1
	if base.B2i32(LF == 0)|base.B2i32(e == 52) != 0 {
		goto fo
	}
	kw = kv
fp:
	LI = m.G1
	if LI == 0 {
		av = kw
		aw = b7
		goto b
	}
	fG = kw
	re = b7
fq:
	LJ = m.G1
	if LJ != 0 {
		goto fr
	}
	a3 = base.B2i32(fG != N)
fs:
	LK = m.G1
	if LK == 0 {
		goto ft
	}
	dl = fG
fu:
	LM = m.G1
	if dl != 0 {
		goto fv
	}
	rf = 1
fw:
	if rf != 0 {
		goto fx
	}
	kz = dl
fy:
	LW = m.G1
	if base.B2i32(LW == 0)|base.B2i32(e == 55) != 0 {
		goto fz
	}
	dn = kz
fA:
	LZ = m.G1
	if LZ == 0 {
		goto fB
	}
	dp = a3
fC:
	Mi = m.G1
	if base.B2i32(Mi == 0)|base.B2i32(e == 56) != 0 {
		goto fD
	}
	kN = dn
fE:
	MU = m.G1
	if MU == 0 {
		av = kN
		aw = dp
		goto b
	}
	dq = kN
	ru = dp
fF:
	MV = m.G1
	MW = m.G1
	if MW != 0 {
		goto fG
	}
	bN = base.B2i32(dq != U)
fH:
	if bN != 0 {
		goto fI
	}
	rv = 1
fJ:
	if rv != 0 {
		goto fK
	}
	fL = dq
fL:
	M1 = m.G1
	if M1 == 0 {
		goto fM
	}
	kP = fL
fN:
	M2 = m.G1
	if base.B2i32(M2 == 0)|base.B2i32(e == 58) != 0 {
		goto fO
	}
	rx = kP
fP:
	av = rx
	aw = bN
b:
	M5 = m.G1
	if M5 == 0 {
		goto fQ
	}
	dr = av
	fM = aw
fR:
	M7 = m.G1
	if dr != 0 {
		goto fS
	}
	rC = 1
fT:
	if rC != 0 {
		goto fU
	}
	kQ = dr
fV:
	Nb = m.G1
	if Nb == 0 {
		goto fW
	}
	ds = ak
	fN = ag
	fO = kQ
	fP = ai
	fQ = fM
	fR = S
	fS = c
	fT = E
	fU = d
	fV = am
	fW = aa
	fX = al
	fY = J
	fZ = L
	f0 = N
	f1 = ab
	f2 = V
	f3 = G
	f4 = H
	f5 = I
	f6 = K
	f7 = U
	f8 = ac
l:
	Nc = m.G1
	if base.B2i32(Nc == 0)|base.B2i32(e == 60) != 0 {
		goto fX
	}
fY:
	Ne = m.G1
	if Ne == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH - 96
	rI = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	rK = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	rM = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	rN = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	rO = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	rP = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	rQ = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	rR = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	rS = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	rT = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	rU = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	rV = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	rW = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	rX = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	rY = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	rZ = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	r0 = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	r1 = *(*int32)(unsafe.Add(a, uint32(ap)+76))
	r2 = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	r3 = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	r4 = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	r5 = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	r6 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	F = rJ
	b8 = rK
	b9 = r6
	kR = rL
	bi = rM
	bj = rN
	bk = rO
	bl = rP
	bm = rQ
	kS = rR
	ar = rS
	O = rT
	ca = rU
	ad = rV
	Y = rW
	W = rX
	Q = rY
	R = rZ
	aj = r0
	ah = r1
	af = r2
	ae = r3
	T = r4
	P = r5
	goto a1
a:
	Nf = m.G2
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)))
	*(*int32)(unsafe.Add(a, uint32(Ng))) = D
	Nh = m.G2
	Ni = m.G2
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)))
	*(*int32)(unsafe.Add(a, uint32(Nh))) = Nj + 4
	Nk = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(Nk)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = f
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(aq)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(aq)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(aq)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(aq)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(aq)+92)) = C
	Nl = m.G2
	Nm = m.G2
	Nn = *(*int32)(unsafe.Add(a, uint32(Nm)))
	*(*int32)(unsafe.Add(a, uint32(Nl))) = Nn + 96
	m.StepsLeft = b
	return 0
a2:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	e = sd
	goto a3
a4:
	sf = m.G0
	kT = sf - 80
	m.G0 = kT
	bO = base.B2i32(F == 0)
	ay = kT
	goto a5
a6:
	if bO != 0 {
		ds = F
		fN = b8
		fO = b9
		fP = bO
		fQ = bi
		fR = bj
		fS = bk
		fT = bl
		fU = bm
		fV = ar
		fW = O
		fX = ca
		fY = ad
		fZ = Y
		f0 = W
		f1 = Q
		f2 = R
		f3 = aj
		f4 = ah
		f5 = af
		f6 = ae
		f7 = T
		f8 = P
		goto l
	}
	if F&3 != 0 {
		ds = F
		fN = b8
		fO = b9
		fP = bO
		fQ = bi
		fR = bj
		fS = bk
		fT = bl
		fU = bm
		fV = ar
		fW = O
		fX = ca
		fY = ad
		fZ = Y
		f0 = W
		f1 = Q
		f2 = R
		f3 = aj
		f4 = ah
		f5 = af
		f6 = ae
		f7 = T
		f8 = P
		goto l
	}
	sh = *(*int32)(unsafe.Add(a, uint32(F)))
	if sh&31 != 12 {
		ds = F
		fN = b8
		fO = b9
		fP = bO
		fQ = bi
		fR = bj
		fS = bk
		fT = bl
		fU = bm
		fV = ar
		fW = O
		fX = ca
		fY = ad
		fZ = Y
		f0 = W
		f1 = Q
		f2 = R
		f3 = aj
		f4 = ah
		f5 = af
		f6 = ae
		f7 = T
		f8 = P
		goto l
	}
	kU = *(*int32)(unsafe.Add(a, uint32(F+16)))
	kV = kU & -2
	f9 = kV
	dt = kU
	du = kV
	goto a7
a8:
	cb = f9
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = base.B2i32(cb == 18065840)
	if cb == 18065840 {
		gd = cb
		kY = kW
		goto bd
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cb+52)))
	if ga != 0 {
		cb = ga
		goto f0
	}
	gb = ga
	gc = kW
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn3913(m, du, 18065840)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		f = F
		g = gb
		h = dt
		i = du
		j = bi
		k = bj
		l = bk
		n = bl
		o = bm
		p = ar
		q = O
		r = gc
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 0
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	ge = F + 20
	if dt&1 == 0 {
		goto f1
	}
	kZ = ge
f2:
	if F == 0 {
		goto D
	}
	if F&3 != 0 {
		goto D
	}
	cc = F + 4
j:
	dv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if dv == 0 {
		goto f3
	}
	so = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	if so&8220 != 0 {
		goto f4
	}
	k2 = dv
f5:
	k3 = k2
f6:
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = k3
	dw = ay - -64
	an = kZ
	Z = ge
	goto bf
f1:
	sn = *(*int32)(unsafe.Add(a, uint32(ge)))
	kZ = sn
	goto f2
D:
	switch F {
	case 0:
		cc = 18728596
		goto j
	default:
	case 2:
		goto f7
	case 6:
		goto f8
	}
	if F&1 != 0 {
		goto f9
	}
	k0 = 18730076
ga:
	cc = k0
	goto j
f8:
	cc = 18728592
	goto j
f7:
	cc = 18728588
	goto j
f9:
	k0 = 18728524
	goto ga
f3:
	k3 = 0
	goto f6
f4:
	k1 = dv
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(k1+20)))
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	if sp&8220 != 0 {
		k1 = gf
		goto gb
	}
	k2 = gf
	goto f5
bg:
	dx = 0
	sr = m.G1
	if sr == 2 {
		goto gc
	}
	gg = 16990242
	dy = dw
	k4 = dx
	gh = dx
	k5 = dx
gd:
	sB = m.G1
	if sB == 2 {
		goto ge
	}
	gi = dx
gf:
	sI = m.G1
	if sI == 0 {
		goto gg
	}
	gk = k4
	gl = k5
gh:
	sJ = m.G1
	k7 = 0
	if base.B2i32(sJ == k7)|base.B2i32(gi == k7) != 0 {
		goto gi
	}
	bP = gk
gj:
	sM = m.G1
	if sM == 0 {
		goto gk
	}
	gm = gh
gl:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(gi == 1) != 0 {
		goto gm
	}
gn:
	sR = m.G1
	if sR == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lf = 1
	s1 = m.G1
	if s1 == lf {
		f = F
		g = gd
		h = dw
		i = an
		j = bi
		k = bj
		l = bk
		n = bl
		o = bm
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = lf
		goto a
	}
	c = le
	goto bh
gc:
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su - 20
	sv = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(sv)))
	sw = *(*int32)(unsafe.Add(a, uint32(cd)))
	sx = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	sy = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	sz = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	sA = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	gg = sw
	dy = sA
	k4 = sx
	gh = sy
	k5 = sz
	goto gd
F:
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = ld
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 4
	sX = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = gg
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = lb
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = lc
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = gl
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 20
	le = 0
	goto E
ge:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 4
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	gi = sH
	goto gf
gg:
	k6 = m.G0
	gj = k6 - 16
	m.G0 = gj
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = dy
	gk = k6
	gl = gj
	goto gh
gi:
	m.StepsLeft = b - 1
	sK = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		lb = gk
		lc = gh
		ld = 0
		goto F
	}
	bP = sK
	goto gj
gk:
	k8 = bP + 16
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	if sN&32 != 0 {
		goto gq
	}
	k9 = k8
gr:
	gm = k9
	goto gl
gq:
	sO = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = sO
	goto gr
gm:
	m.StepsLeft = b - 1
	Fn7335(m, bP, gm, gg, dy)
	a = m.M
	b = m.StepsLeft
	la = 1
	sQ = m.G1
	if sQ == la {
		lb = bP
		lc = gm
		ld = la
		goto F
	}
	goto gn
gp:
	m.G0 = gl + 16
	le = bP
	goto E
bi:
	lg = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if lg == 0 {
		goto gs
	}
	a5 = lg
gt:
	if a5 == 0 {
		dz = a5
		goto m
	}
	if a5&3 != 0 {
		dz = a5
		goto m
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if s4&31 != 28 {
		dz = a5
		goto m
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	dz = s5
m:
	lh = an + 16
	s6 = *(*int32)(unsafe.Add(a, uint32(lh)))
	gn = *(*int32)(unsafe.Add(a, uint32(s6+8)))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	if s7&15 == 6 {
		goto gu
	}
	gp = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(gp+4)))
	if li != 0 {
		a6 = li
		lj = gp
		goto gv
	}
	gq = gp
gw:
	s9 = *(*int32)(unsafe.Add(a, uint32(gq+16)))
	a6 = s9
	lj = gq
gv:
	if a6 == 0 {
		dA = a6
		goto n
	}
	if a6&3 != 0 {
		dA = a6
		goto n
	}
	ta = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ta&31 != 28 {
		dA = a6
		goto n
	}
	tb = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	dA = tb
n:
	lk = *(*int32)(unsafe.Add(a, uint32(an)))
	gr = dz
	aP = dA
	a7 = base.B2i32(lk != 10)
	gs = lk
	cf = lj
	X = gn
	goto bj
gs:
	s3 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	a5 = s3
	goto gt
gu:
	s8 = *(*int32)(unsafe.Add(a, uint32(gn+8)))
	gq = s8
	goto gw
bk:
	if a7 != 0 {
		cm = gr
		gH = aP
		aD = gs
		cn = cf
		goto bu
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	td = base.B2i32(a8 == 0)
	if a8 == 0 {
		dB = a8
		dC = td
		goto o
	}
	ll = a8 & 3
	if ll != 0 {
		dB = a8
		dC = ll
		goto o
	}
	lm = *(*int32)(unsafe.Add(a, uint32(a8)))
	ln = base.B2i32(lm&31 != 28)
	if lm&31 != 28 {
		dB = a8
		dC = ln
		goto o
	}
	te = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	dB = te
	dC = ln
o:
	bn = dB
	gt = dC
	goto bl
bm:
	gu = 0
	tg = m.G1
	if tg == 2 {
		goto gx
	}
	dD = bn
	dE = gu
	cg = gu
gy:
	to = m.G1
	if to == 2 {
		goto gz
	}
	a9 = gu
gA:
	tv = m.G1
	lo = 0
	if base.B2i32(tv == lo)|base.B2i32(a9 == lo) != 0 {
		goto gB
	}
	dF = dD
gC:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(a9 == 1) != 0 {
		goto gD
	}
	az = dF
gE:
	tB = m.G1
	if tB == 0 {
		goto gF
	}
	ch = dE
gG:
	tD = m.G1
	if ch != 0 {
		goto gH
	}
	lq = 1
gI:
	if lq != 0 {
		goto gJ
	}
	bQ = ch
gK:
	tH = m.G1
	if tH == 0 {
		goto gL
	}
	gx = cg
gM:
	tJ = m.G1
	if tJ|gx == 0 {
		goto gN
	}
	dG = gx
gO:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(a9 == 3) != 0 {
		goto gP
	}
	dH = bQ
gQ:
	tN = m.G1
	if tN == 0 {
		goto gR
	}
	ci = dH
	gy = dG
gS:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(a9 == 4) != 0 {
		goto gT
	}
	cj = gy
gU:
	tR = m.G1
	if tR == 0 {
		goto gV
	}
	gz = ci
gW:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(a9 == 5) != 0 {
		goto gX
	}
	gA = gz
gY:
	tW = m.G1
	if gA != 0 {
		goto gZ
	}
	lu = 1
g0:
	if lu == 0 {
		dI = az
		goto p
	}
	lv = gA
	lw = cj
g1:
	tX = m.G1
	if base.B2i32(tX == 0)|base.B2i32(a9 == 6) != 0 {
		goto g2
	}
	lx = az
g3:
	dI = lx
p:
	t0 = m.G1
	if t0 == 0 {
		goto g4
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ua = m.G1
	if ua == 1 {
		f = F
		g = bn
		h = aP
		i = an
		j = a7
		k = gt
		l = c
		n = cf
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 2
		goto a
	}
	dJ = ly
	goto bn
gx:
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj - 12
	tk = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(tk)))
	tl = *(*int32)(unsafe.Add(a, uint32(gv)))
	tm = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	dD = tl
	dE = tn
	cg = tm
	goto gy
d:
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = br
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 4
	t6 = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = bo
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = bq
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + 12
	ly = 0
	goto G
gz:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	a9 = tu
	goto gA
gB:
	gw = 0
	m.StepsLeft = b - 1
	tw = Fn8603(m, dD, 2865, gw, gw)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		bo = dD
		bp = dE
		bq = cg
		br = gw
		goto d
	}
	dF = tw
	goto gC
gD:
	m.StepsLeft = b - 1
	tz = Fn7476(m, dF)
	a = m.M
	b = m.StepsLeft
	lp = 1
	tA = m.G1
	if tA == lp {
		bo = dF
		bp = dE
		bq = cg
		br = lp
		goto d
	}
	az = tz
	goto gE
gF:
	m.StepsLeft = b - 1
	tC = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	ch = tC
	goto gG
gH:
	lq = tD
	goto gI
gJ:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(a9 == 2) != 0 {
		goto g5
	}
	lr = ch
g6:
	bQ = lr
	goto gK
g5:
	m.StepsLeft = b - 1
	tF = Fn3511(m)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		bo = az
		bp = ch
		bq = cg
		br = 2
		goto d
	}
	lr = tF
	goto g6
gL:
	tI = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	gx = base.B2i32(tI != 1)
	goto gM
gN:
	m.StepsLeft = b - 1
	ls = Fn3459(m, bQ)
	a = m.M
	b = m.StepsLeft
	lt = base.B2i32(ls == 0)
	if ls == 0 {
		ci = bQ
		gy = lt
		goto gS
	}
	dG = lt
	goto gO
gP:
	m.StepsLeft = b - 1
	tL = Fn7432(m, az)
	a = m.M
	b = m.StepsLeft
	tM = m.G1
	if tM == 1 {
		bo = az
		bp = bQ
		bq = dG
		br = 3
		goto d
	}
	dH = tL
	goto gQ
gR:
	if dH == 0 {
		lv = dH
		lw = dG
		goto g1
	}
	dI = az
	goto p
gT:
	m.StepsLeft = b - 1
	tP = Fn3464(m, az)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		bo = az
		bp = ci
		bq = gy
		br = 4
		goto d
	}
	cj = tP
	goto gU
gV:
	tS = base.B2i32(ci == cj)
	if ci == cj {
		dI = az
		goto p
	}
	gz = tS
	goto gW
gX:
	m.StepsLeft = b - 1
	tU = Fn7432(m, az)
	a = m.M
	b = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		bo = az
		bp = gz
		bq = cj
		br = 5
		goto d
	}
	gA = tU
	goto gY
gZ:
	lu = tW
	goto g0
g2:
	m.StepsLeft = b - 1
	tY = Fn7549(m, az)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == 1 {
		bo = az
		bp = lv
		bq = lw
		br = 6
		goto d
	}
	lx = tY
	goto g3
g4:
	ly = dI
	goto G
bo:
	m.StepsLeft = b - 1
	uc = Fn7523(m, c, dJ)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		f = F
		g = bn
		h = aP
		i = an
		j = a7
		k = dJ
		l = c
		n = cf
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 3
		goto a
	}
	ck = uc
	goto bp
bq:
	lz = 16977543
	lA = base.B2i32(bn == aP)
	if bn == aP {
		bH = lA
		bI = aP
		as = a7
		at = ck
		aH = lz
		au = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+32)) = aP
	dK = lA
	dL = ay + 32
	dM = lz
	goto br
bs:
	lB = 0
	ug = m.G1
	if ug == 2 {
		goto g7
	}
	gC = c
	gD = 16973367
	cl = dL
	lC = lB
g8:
	up = m.G1
	if up == 2 {
		goto g9
	}
	lD = lB
ha:
	uw = m.G1
	if uw == 0 {
		goto hb
	}
	gF = lC
hc:
	uy = m.G1
	lE = 0
	if base.B2i32(uy == lE)|base.B2i32(lD == lE) != 0 {
		goto hd
	}
	lF = cl
he:
	uB = m.G1
	if uB == 0 {
		goto hf
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	uL = m.G1
	if uL == 1 {
		f = F
		g = dK
		h = dL
		i = an
		j = a7
		k = ck
		l = c
		n = dM
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 4
		goto a
	}
	gG = lG
	goto bt
g7:
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj - 16
	uk = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = *(*int32)(unsafe.Add(a, uint32(dN)))
	um = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	un = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	uo = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	gC = ul
	gD = um
	cl = un
	lC = uo
	goto g8
hg:
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = 0
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG + 4
	uH = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = gC
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = gF
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK + 16
	lG = 0
	goto H
g9:
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us - 4
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	lD = uv
	goto ha
hb:
	ux = m.G0
	gE = ux - 16
	m.G0 = gE
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = cl
	gF = gE
	goto hc
hd:
	m.StepsLeft = b - 1
	uz = Fn7330(m, gC, gD, cl)
	a = m.M
	b = m.StepsLeft
	uA = m.G1
	if uA == 1 {
		goto hg
	}
	lF = uz
	goto he
hf:
	m.G0 = gF + 16
	lG = lF
	goto H
bv:
	uO = *(*int32)(unsafe.Add(a, uint32(cm)))
	aG = base.B2i32(uO&8223 != 8194)
	goto bw
bx:
	if aG != 0 {
		ma = cm
		aL = gH
		mb = cn
		goto bN
	}
	lH = cm + 68
	uQ = *(*int32)(unsafe.Add(a, uint32(lH)))
	aE = uQ
	gI = lH
	goto by
bz:
	gJ = 0
	uS = m.G1
	if uS == 2 {
		goto hh
	}
	dP = aD
	dQ = gJ
	co = gJ
hi:
	u0 = m.G1
	if u0 == 2 {
		goto hj
	}
	ba = gJ
hk:
	u7 = m.G1
	lI = 0
	if base.B2i32(u7 == lI)|base.B2i32(ba == lI) != 0 {
		goto hl
	}
	dR = dP
hm:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(ba == 1) != 0 {
		goto hn
	}
	aA = dR
ho:
	vd = m.G1
	if vd == 0 {
		goto hp
	}
	cp = dQ
hq:
	vf = m.G1
	if cp != 0 {
		goto hr
	}
	lK = 1
hs:
	if lK != 0 {
		goto ht
	}
	bR = cp
hu:
	vj = m.G1
	if vj == 0 {
		goto hv
	}
	gM = co
hw:
	vl = m.G1
	if vl|gM == 0 {
		goto hx
	}
	dS = gM
hy:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(ba == 3) != 0 {
		goto hz
	}
	dT = bR
hA:
	vp = m.G1
	if vp == 0 {
		goto hB
	}
	cq = dT
	gN = dS
hC:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(ba == 4) != 0 {
		goto hD
	}
	cr = gN
hE:
	vt = m.G1
	if vt == 0 {
		goto hF
	}
	gO = cq
hG:
	vv = m.G1
	if base.B2i32(vv == 0)|base.B2i32(ba == 5) != 0 {
		goto hH
	}
	gP = gO
hI:
	vy = m.G1
	if gP != 0 {
		goto hJ
	}
	lO = 1
hK:
	if lO == 0 {
		dU = aA
		goto q
	}
	lP = gP
	lQ = cr
hL:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(ba == 6) != 0 {
		goto hM
	}
	lR = aA
hN:
	dU = lR
q:
	vC = m.G1
	if vC == 0 {
		goto hO
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	vM = m.G1
	if vM == 1 {
		f = F
		g = aE
		h = gI
		i = an
		j = aG
		k = aD
		l = c
		n = cn
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 5
		goto a
	}
	dV = lS
	goto bA
hh:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 12
	uW = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(uW)))
	uX = *(*int32)(unsafe.Add(a, uint32(gK)))
	uY = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	uZ = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	dP = uX
	dQ = uZ
	co = uY
	goto hi
e:
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = bv
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH + 4
	vI = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = bs
	*(*int32)(unsafe.Add(a, uint32(gQ)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(gQ)+8)) = bu
	vJ = m.G2
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vL + 12
	lS = 0
	goto I
hj:
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 - 4
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	ba = u6
	goto hk
hl:
	gL = 0
	m.StepsLeft = b - 1
	u8 = Fn8603(m, dP, 2865, gL, gL)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == 1 {
		bs = dP
		bt = dQ
		bu = co
		bv = gL
		goto e
	}
	dR = u8
	goto hm
hn:
	m.StepsLeft = b - 1
	vb = Fn7476(m, dR)
	a = m.M
	b = m.StepsLeft
	lJ = 1
	vc = m.G1
	if vc == lJ {
		bs = dR
		bt = dQ
		bu = co
		bv = lJ
		goto e
	}
	aA = vb
	goto ho
hp:
	m.StepsLeft = b - 1
	ve = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	cp = ve
	goto hq
hr:
	lK = vf
	goto hs
ht:
	vg = m.G1
	if base.B2i32(vg == 0)|base.B2i32(ba == 2) != 0 {
		goto hP
	}
	lL = cp
hQ:
	bR = lL
	goto hu
hP:
	m.StepsLeft = b - 1
	vh = Fn3511(m)
	a = m.M
	b = m.StepsLeft
	vi = m.G1
	if vi == 1 {
		bs = aA
		bt = cp
		bu = co
		bv = 2
		goto e
	}
	lL = vh
	goto hQ
hv:
	vk = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	gM = base.B2i32(vk != 1)
	goto hw
hx:
	m.StepsLeft = b - 1
	lM = Fn3459(m, bR)
	a = m.M
	b = m.StepsLeft
	lN = base.B2i32(lM == 0)
	if lM == 0 {
		cq = bR
		gN = lN
		goto hC
	}
	dS = lN
	goto hy
hz:
	m.StepsLeft = b - 1
	vn = Fn7432(m, aA)
	a = m.M
	b = m.StepsLeft
	vo = m.G1
	if vo == 1 {
		bs = aA
		bt = bR
		bu = dS
		bv = 3
		goto e
	}
	dT = vn
	goto hA
hB:
	if dT == 0 {
		lP = dT
		lQ = dS
		goto hL
	}
	dU = aA
	goto q
hD:
	m.StepsLeft = b - 1
	vr = Fn3464(m, aA)
	a = m.M
	b = m.StepsLeft
	vs = m.G1
	if vs == 1 {
		bs = aA
		bt = cq
		bu = gN
		bv = 4
		goto e
	}
	cr = vr
	goto hE
hF:
	vu = base.B2i32(cq == cr)
	if cq == cr {
		dU = aA
		goto q
	}
	gO = vu
	goto hG
hH:
	m.StepsLeft = b - 1
	vw = Fn7432(m, aA)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		bs = aA
		bt = gO
		bu = cr
		bv = 5
		goto e
	}
	gP = vw
	goto hI
hJ:
	lO = vy
	goto hK
hM:
	m.StepsLeft = b - 1
	vA = Fn7549(m, aA)
	a = m.M
	b = m.StepsLeft
	vB = m.G1
	if vB == 1 {
		bs = aA
		bt = lP
		bu = lQ
		bv = 6
		goto e
	}
	lR = vA
	goto hN
hO:
	lS = dU
	goto I
bB:
	m.StepsLeft = b - 1
	vO = Fn7523(m, c, dV)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		f = F
		g = aE
		h = dV
		i = an
		j = aG
		k = aD
		l = c
		n = cn
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 6
		goto a
	}
	lT = vO
	goto bC
bD:
	lU = 16955226
	lV = base.B2i32(aE == aD)
	if aE == aD {
		bH = aE
		bI = lV
		as = aG
		at = aD
		aH = lU
		au = ar
		goto h
	}
	gR = lV
	bw = lU
	goto bE
bF:
	lW = 1
	m.StepsLeft = b - 1
	vS = Fn7455(m, c, 16973448, lW)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == lW {
		f = F
		g = aE
		h = gR
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 7
		goto a
	}
	gS = vS
	goto bG
bH:
	gT = 0
	vV = m.G1
	if vV == 2 {
		goto hR
	}
	dW = aE
	dX = gT
	cs = gT
hS:
	v3 = m.G1
	if v3 == 2 {
		goto hT
	}
	bb = gT
hU:
	wa = m.G1
	lX = 0
	if base.B2i32(wa == lX)|base.B2i32(bb == lX) != 0 {
		goto hV
	}
	dY = dW
hW:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(bb == 1) != 0 {
		goto hX
	}
	aB = dY
hY:
	wg = m.G1
	if wg == 0 {
		goto hZ
	}
	ct = dX
h0:
	wi = m.G1
	if ct != 0 {
		goto h1
	}
	lZ = 1
h2:
	if lZ != 0 {
		goto h3
	}
	bS = ct
h4:
	wm = m.G1
	if wm == 0 {
		goto h5
	}
	gW = cs
h6:
	wo = m.G1
	if wo|gW == 0 {
		goto h7
	}
	dZ = gW
h8:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(bb == 3) != 0 {
		goto h9
	}
	d0 = bS
ia:
	ws = m.G1
	if ws == 0 {
		goto ib
	}
	cu = d0
	gX = dZ
ic:
	wt = m.G1
	if base.B2i32(wt == 0)|base.B2i32(bb == 4) != 0 {
		goto id
	}
	cv = gX
ie:
	ww = m.G1
	if ww == 0 {
		goto ig
	}
	gY = cu
ih:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(bb == 5) != 0 {
		goto ii
	}
	gZ = gY
ij:
	wB = m.G1
	if gZ != 0 {
		goto ik
	}
	l4 = 1
il:
	if l4 == 0 {
		d1 = aB
		goto r
	}
	l5 = gZ
	l6 = cv
im:
	wC = m.G1
	if base.B2i32(wC == 0)|base.B2i32(bb == 6) != 0 {
		goto in
	}
	l7 = aB
io:
	d1 = l7
r:
	wF = m.G1
	if wF == 0 {
		goto ip
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	wP = m.G1
	if wP == 1 {
		f = F
		g = aE
		h = gS
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 8
		goto a
	}
	d2 = l8
	goto bI
hR:
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY - 12
	vZ = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(vZ)))
	v0 = *(*int32)(unsafe.Add(a, uint32(gU)))
	v1 = *(*int32)(unsafe.Add(a, uint32(gU)+8))
	v2 = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	dW = v0
	dX = v2
	cs = v1
	goto hS
f:
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = bA
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 4
	wL = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = bx
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g0)+8)) = bz
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 12
	l8 = 0
	goto J
hT:
	v4 = m.G2
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = v6 - 4
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	bb = v9
	goto hU
hV:
	gV = 0
	m.StepsLeft = b - 1
	wb = Fn8603(m, dW, 2865, gV, gV)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		bx = dW
		by = dX
		bz = cs
		bA = gV
		goto f
	}
	dY = wb
	goto hW
hX:
	m.StepsLeft = b - 1
	we = Fn7476(m, dY)
	a = m.M
	b = m.StepsLeft
	lY = 1
	wf = m.G1
	if wf == lY {
		bx = dY
		by = dX
		bz = cs
		bA = lY
		goto f
	}
	aB = we
	goto hY
hZ:
	m.StepsLeft = b - 1
	wh = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	ct = wh
	goto h0
h1:
	lZ = wi
	goto h2
h3:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(bb == 2) != 0 {
		goto iq
	}
	l1 = ct
ir:
	bS = l1
	goto h4
iq:
	m.StepsLeft = b - 1
	wk = Fn3511(m)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		bx = aB
		by = ct
		bz = cs
		bA = 2
		goto f
	}
	l1 = wk
	goto ir
h5:
	wn = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	gW = base.B2i32(wn != 1)
	goto h6
h7:
	m.StepsLeft = b - 1
	l2 = Fn3459(m, bS)
	a = m.M
	b = m.StepsLeft
	l3 = base.B2i32(l2 == 0)
	if l2 == 0 {
		cu = bS
		gX = l3
		goto ic
	}
	dZ = l3
	goto h8
h9:
	m.StepsLeft = b - 1
	wq = Fn7432(m, aB)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == 1 {
		bx = aB
		by = bS
		bz = dZ
		bA = 3
		goto f
	}
	d0 = wq
	goto ia
ib:
	if d0 == 0 {
		l5 = d0
		l6 = dZ
		goto im
	}
	d1 = aB
	goto r
id:
	m.StepsLeft = b - 1
	wu = Fn3464(m, aB)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		bx = aB
		by = cu
		bz = gX
		bA = 4
		goto f
	}
	cv = wu
	goto ie
ig:
	wx = base.B2i32(cu == cv)
	if cu == cv {
		d1 = aB
		goto r
	}
	gY = wx
	goto ih
ii:
	m.StepsLeft = b - 1
	wz = Fn7432(m, aB)
	a = m.M
	b = m.StepsLeft
	wA = m.G1
	if wA == 1 {
		bx = aB
		by = gY
		bz = cv
		bA = 5
		goto f
	}
	gZ = wz
	goto ij
ik:
	l4 = wB
	goto il
in:
	m.StepsLeft = b - 1
	wD = Fn7549(m, aB)
	a = m.M
	b = m.StepsLeft
	wE = m.G1
	if wE == 1 {
		bx = aB
		by = l5
		bz = l6
		bA = 6
		goto f
	}
	l7 = wD
	goto io
ip:
	l8 = d1
	goto J
bJ:
	m.StepsLeft = b - 1
	wR = Fn7523(m, c, d2)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == 1 {
		f = F
		g = aE
		h = d2
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 9
		goto a
	}
	g1 = wR
	goto bK
bL:
	l9 = 1
	m.StepsLeft = b - 1
	wU = Fn7455(m, c, 16973376, l9)
	a = m.M
	b = m.StepsLeft
	wV = m.G1
	if wV == l9 {
		f = F
		g = aE
		h = g1
		i = an
		j = aG
		k = aD
		l = c
		n = bw
		o = X
		p = ar
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 10
		goto a
	}
	g2 = wU
	goto bM
bO:
	bB = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bB == 0 {
		cw = bB
		goto s
	}
	if bB&3 != 0 {
		cw = bB
		goto s
	}
	wY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if wY&31 != 28 {
		cw = bB
		goto s
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	cw = wZ
s:
	mc = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = cw
	d3 = base.B2i32(mc&8223 != 8194)
	d4 = mc
	goto bP
bQ:
	if d3 != 0 {
		aM = cx
		aS = aG
		b0 = d3
		bC = d4
		aT = ar
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(cx+68)))
	w1 = base.B2i32(bT == 0)
	if bT == 0 {
		g3 = w1
		g4 = bT
		goto K
	}
	d5 = bT & 3
	if d5 != 0 {
		g3 = d5
		g4 = bT
		goto K
	}
	md = *(*int32)(unsafe.Add(a, uint32(bT)))
	me = base.B2i32(md&30 == 2)
	if md&30 == 2 {
		aM = cx
		aS = d5
		b0 = me
		bC = d4
		aT = ar
		goto i
	}
	g3 = d5
	g4 = me
K:
	mf = g3
	mg = g4
	goto bR
bT:
	d7 = mh
	goto bU
bV:
	if d7 == 0 {
		goto is
	}
	mi = d7
	mj = g5
it:
	bY = d6
	hb = mi
	cA = bU
	bZ = mj
	ei = aQ + 16
	goto B
iu:
	g8 = g7
	bV = g6
	goto bW
is:
	g6 = aQ + 96
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if g7 != 0 {
		goto iu
	}
	mi = g7
	mj = g6
	goto it
bX:
	g9 = 0
	w5 = m.G1
	if w5 == 2 {
		goto iv
	}
	ml = g9
	mm = g9
iw:
	xc = m.G1
	if xc == 2 {
		goto ix
	}
	mn = g9
iy:
	xj = m.G1
	if xj == 0 {
		goto iz
	}
	d8 = ml
	d9 = mm
iA:
	xm = m.G1
	if xm == 0 {
		goto iB
	}
	ea = d8
iC:
	xo = m.G1
	mq = 0
	if base.B2i32(xo == mq)|base.B2i32(mn == mq) != 0 {
		goto iD
	}
	mr = ea
iE:
	ha = mr
L:
	xr = m.G1
	if xr == 0 {
		goto iF
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	xB = m.G1
	if xB == 1 {
		f = F
		g = aQ
		h = aL
		i = an
		j = d6
		k = g8
		l = c
		n = bU
		o = X
		p = bV
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 11
		goto a
	}
	aR = mt
	goto bY
iv:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 8
	w9 = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(w9)))
	xa = *(*int32)(unsafe.Add(a, uint32(mk)))
	xb = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	ml = xa
	mm = xb
	goto iw
iG:
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = 0
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw + 4
	xx = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = ea
	*(*int32)(unsafe.Add(a, uint32(ms)+4)) = d9
	xy = m.G2
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = xA + 8
	mt = 0
	goto M
ix:
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf - 4
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	mn = xi
	goto iy
iz:
	xk = m.G0
	mo = xk - 16
	m.G0 = mo
	xl = *(*int32)(unsafe.Add(a, _consts[34]))
	d8 = xl
	d9 = mo
	goto iA
iB:
	if d8 == 0 {
		goto iH
	}
	xn = *(*int32)(unsafe.Add(a, _consts[35]))
	if xn == 0 {
		ha = d8
		goto L
	}
	mp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = mp
	ea = mp
	goto iC
iH:
	ha = 18712896
	goto L
iD:
	m.StepsLeft = b - 1
	xp = Fn8755(m, ea)
	a = m.M
	b = m.StepsLeft
	xq = m.G1
	if xq == 1 {
		goto iG
	}
	mr = xp
	goto iE
iF:
	m.G0 = d9 + 16
	mt = ha
	goto M
bZ:
	if aR == 0 {
		goto N
	}
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(aR+72))))
	if xD != 0 {
		goto N
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aR+73))))
	if mu == 0 {
		bY = mu
		hb = aR
		cA = bU
		bZ = bV
		ei = aQ + 16
		goto B
	}
N:
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+2)))
	mv = 0
	eb = base.B2i32(xE&1 == mv)
	bW = mv
	goto b0
b1:
	if eb != 0 {
		ef = eb
		eg = aR
		bX = bW
		eh = bV
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bV)))
	xG = base.B2i32(ec == 0)
	if ec == 0 {
		ef = xG
		eg = aR
		bX = bW
		eh = ec
		goto k
	}
	xH = *(*int32)(unsafe.Add(a, uint32(aR)))
	cy = xH
	ed = ay + 76
	cz = ec
	goto b2
b3:
	m.StepsLeft = b - 1
	xJ = Fn7354(m, cz, cy, ed)
	a = m.M
	b = m.StepsLeft
	xK = m.G1
	if xK == 1 {
		f = F
		g = aQ
		h = aL
		i = an
		j = cy
		k = ed
		l = c
		n = bW
		o = X
		p = cz
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 12
		goto a
	}
	ee = xJ
	goto b4
b5:
	mw = base.B2i32(ee == 0)
	if ee == 0 {
		ef = cy
		eg = mw
		bX = bW
		eh = cz
		goto k
	}
	xM = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	mx = mw
	my = xM
	goto b6
b7:
	mz = bX
	goto b8
b9:
	mA = aQ
	goto ca
cb:
	bc = *(*int32)(unsafe.Add(a, uint32(ei+4)))
	xP = base.B2i32(bc == 0)
	if bc == 0 {
		aM = bc
		aS = bY
		b0 = xP
		bC = cA
		aT = bZ
		goto i
	}
	mB = bc & 3
	if mB != 0 {
		aM = bc
		aS = bY
		b0 = mB
		bC = cA
		aT = bZ
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	mC = base.B2i32(ej&31 == 28)
	if ej&31 == 28 {
		aQ = bc
		d6 = bY
		mh = mC
		bU = ej
		g5 = bZ
		goto bS
	}
	mD = bc
	mE = mC
	mF = ej
	goto cc
cd:
	hc = 0
	xR = m.G1
	if xR == 2 {
		goto iI
	}
	ek = aM
	el = hc
	cB = hc
iJ:
	xZ = m.G1
	if xZ == 2 {
		goto iK
	}
	bd = hc
iL:
	x6 = m.G1
	mG = 0
	if base.B2i32(x6 == mG)|base.B2i32(bd == mG) != 0 {
		goto iM
	}
	em = ek
iN:
	x9 = m.G1
	if base.B2i32(x9 == 0)|base.B2i32(bd == 1) != 0 {
		goto iO
	}
	aC = em
iP:
	yc = m.G1
	if yc == 0 {
		goto iQ
	}
	cC = el
iR:
	ye = m.G1
	if cC != 0 {
		goto iS
	}
	mI = 1
iT:
	if mI != 0 {
		goto iU
	}
	b1 = cC
iV:
	yi = m.G1
	if yi == 0 {
		goto iW
	}
	hf = cB
iX:
	yk = m.G1
	if yk|hf == 0 {
		goto iY
	}
	en = hf
iZ:
	yl = m.G1
	if base.B2i32(yl == 0)|base.B2i32(bd == 3) != 0 {
		goto i0
	}
	eo = b1
i1:
	yo = m.G1
	if yo == 0 {
		goto i2
	}
	cD = eo
	hg = en
i3:
	yp = m.G1
	if base.B2i32(yp == 0)|base.B2i32(bd == 4) != 0 {
		goto i4
	}
	cE = hg
i5:
	ys = m.G1
	if ys == 0 {
		goto i6
	}
	hh = cD
i7:
	yu = m.G1
	if base.B2i32(yu == 0)|base.B2i32(bd == 5) != 0 {
		goto i8
	}
	hi = hh
i9:
	yx = m.G1
	if hi != 0 {
		goto ja
	}
	mM = 1
jb:
	if mM == 0 {
		ep = aC
		goto t
	}
	mN = hi
	mO = cE
jc:
	yy = m.G1
	if base.B2i32(yy == 0)|base.B2i32(bd == 6) != 0 {
		goto jd
	}
	mP = aC
je:
	ep = mP
t:
	yB = m.G1
	if yB == 0 {
		goto jf
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	yL = m.G1
	if yL == 1 {
		f = F
		g = aM
		h = aL
		i = an
		j = aS
		k = b0
		l = c
		n = bC
		o = X
		p = aT
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 13
		goto a
	}
	eq = mQ
	goto ce
iI:
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU - 12
	xV = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(xV)))
	xW = *(*int32)(unsafe.Add(a, uint32(hd)))
	xX = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	xY = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	ek = xW
	el = xY
	cB = xX
	goto iJ
g:
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = bG
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG + 4
	yH = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = bD
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(hj)+8)) = bF
	yI = m.G2
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = yK + 12
	mQ = 0
	goto O
iK:
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 - 4
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	bd = x5
	goto iL
iM:
	he = 0
	m.StepsLeft = b - 1
	x7 = Fn8603(m, ek, 2865, he, he)
	a = m.M
	b = m.StepsLeft
	x8 = m.G1
	if x8 == 1 {
		bD = ek
		bE = el
		bF = cB
		bG = he
		goto g
	}
	em = x7
	goto iN
iO:
	m.StepsLeft = b - 1
	ya = Fn7476(m, em)
	a = m.M
	b = m.StepsLeft
	mH = 1
	yb = m.G1
	if yb == mH {
		bD = em
		bE = el
		bF = cB
		bG = mH
		goto g
	}
	aC = ya
	goto iP
iQ:
	m.StepsLeft = b - 1
	yd = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	cC = yd
	goto iR
iS:
	mI = ye
	goto iT
iU:
	yf = m.G1
	if base.B2i32(yf == 0)|base.B2i32(bd == 2) != 0 {
		goto jg
	}
	mJ = cC
jh:
	b1 = mJ
	goto iV
jg:
	m.StepsLeft = b - 1
	yg = Fn3511(m)
	a = m.M
	b = m.StepsLeft
	yh = m.G1
	if yh == 1 {
		bD = aC
		bE = cC
		bF = cB
		bG = 2
		goto g
	}
	mJ = yg
	goto jh
iW:
	yj = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	hf = base.B2i32(yj != 1)
	goto iX
iY:
	m.StepsLeft = b - 1
	mK = Fn3459(m, b1)
	a = m.M
	b = m.StepsLeft
	mL = base.B2i32(mK == 0)
	if mK == 0 {
		cD = b1
		hg = mL
		goto i3
	}
	en = mL
	goto iZ
i0:
	m.StepsLeft = b - 1
	ym = Fn7432(m, aC)
	a = m.M
	b = m.StepsLeft
	yn = m.G1
	if yn == 1 {
		bD = aC
		bE = b1
		bF = en
		bG = 3
		goto g
	}
	eo = ym
	goto i1
i2:
	if eo == 0 {
		mN = eo
		mO = en
		goto jc
	}
	ep = aC
	goto t
i4:
	m.StepsLeft = b - 1
	yq = Fn3464(m, aC)
	a = m.M
	b = m.StepsLeft
	yr = m.G1
	if yr == 1 {
		bD = aC
		bE = cD
		bF = hg
		bG = 4
		goto g
	}
	cE = yq
	goto i5
i6:
	yt = base.B2i32(cD == cE)
	if cD == cE {
		ep = aC
		goto t
	}
	hh = yt
	goto i7
i8:
	m.StepsLeft = b - 1
	yv = Fn7432(m, aC)
	a = m.M
	b = m.StepsLeft
	yw = m.G1
	if yw == 1 {
		bD = aC
		bE = hh
		bF = cE
		bG = 5
		goto g
	}
	hi = yv
	goto i9
ja:
	mM = yx
	goto jb
jd:
	m.StepsLeft = b - 1
	yz = Fn7549(m, aC)
	a = m.M
	b = m.StepsLeft
	yA = m.G1
	if yA == 1 {
		bD = aC
		bE = mN
		bF = mO
		bG = 6
		goto g
	}
	mP = yz
	goto je
jf:
	mQ = ep
	goto O
cf:
	m.StepsLeft = b - 1
	yN = Fn7523(m, c, eq)
	a = m.M
	b = m.StepsLeft
	yO = m.G1
	if yO == 1 {
		f = F
		g = aM
		h = aL
		i = an
		j = aS
		k = eq
		l = c
		n = bC
		o = X
		p = aT
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 14
		goto a
	}
	er = yN
	goto cg
ch:
	mR = 16977543
	mS = base.B2i32(aM == aL)
	if aM == aL {
		bH = mS
		bI = aL
		as = aS
		at = er
		aH = mR
		au = aT
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+48)) = aL
	hk = mS
	es = ay + 48
	hl = mR
	goto ci
cj:
	mT = 0
	yR = m.G1
	if yR == 2 {
		goto ji
	}
	hm = c
	hn = 16973367
	cF = es
	mU = mT
jj:
	y0 = m.G1
	if y0 == 2 {
		goto jk
	}
	mV = mT
jl:
	y7 = m.G1
	if y7 == 0 {
		goto jm
	}
	hp = mU
jn:
	y9 = m.G1
	mW = 0
	if base.B2i32(y9 == mW)|base.B2i32(mV == mW) != 0 {
		goto jo
	}
	mX = cF
jp:
	zc = m.G1
	if zc == 0 {
		goto jq
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	zm = m.G1
	if zm == 1 {
		f = F
		g = hk
		h = es
		i = an
		j = aS
		k = er
		l = c
		n = hl
		o = X
		p = aT
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 15
		goto a
	}
	mZ = mY
	goto ck
ji:
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU - 16
	yV = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(yV)))
	yW = *(*int32)(unsafe.Add(a, uint32(et)))
	yX = *(*int32)(unsafe.Add(a, uint32(et)+4))
	yY = *(*int32)(unsafe.Add(a, uint32(et)+8))
	yZ = *(*int32)(unsafe.Add(a, uint32(et)+12))
	hm = yW
	hn = yX
	cF = yY
	mU = yZ
	goto jj
jr:
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(ze))) = 0
	zf = m.G2
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = zh + 4
	zi = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = hm
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = hn
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = hp
	zj = m.G2
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = zl + 16
	mY = 0
	goto P
jk:
	y1 = m.G2
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = y3 - 4
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	mV = y6
	goto jl
jm:
	y8 = m.G0
	ho = y8 - 16
	m.G0 = ho
	*(*int32)(unsafe.Add(a, uint32(ho)+12)) = cF
	hp = ho
	goto jn
jo:
	m.StepsLeft = b - 1
	za = Fn7330(m, hm, hn, cF)
	a = m.M
	b = m.StepsLeft
	zb = m.G1
	if zb == 1 {
		goto jr
	}
	mX = za
	goto jp
jq:
	m.G0 = hp + 16
	mY = mX
	goto P
cl:
	m0 = 0
	zo = m.G1
	if zo == 2 {
		goto js
	}
	hr = c
	cG = aH
	hs = m0
jt:
	zw = m.G1
	if zw == 2 {
		goto ju
	}
	ht = m0
jv:
	zD = m.G1
	if zD == 0 {
		goto jw
	}
	ev = hr
jx:
	zF = m.G1
	m1 = 0
	if base.B2i32(zF == m1)|base.B2i32(ht == m1) != 0 {
		goto jy
	}
jz:
	zH = m.G1
	if zH == 0 {
		goto jA
	}
	ew = ev
jB:
	zI = m.G1
	if zI == 0 {
		goto jC
	}
	hu = hs
jD:
	zK = m.G1
	if base.B2i32(zK == 0)|base.B2i32(ht == 1) != 0 {
		goto jE
	}
	m4 = ew
jF:
	zN = m.G1
	if zN == 0 {
		goto jG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	zX = m.G1
	if zX == 1 {
		f = F
		g = bH
		h = bI
		i = an
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 16
		goto a
	}
	hw = m8
	goto cm
js:
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr - 12
	zs = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(zs)))
	zt = *(*int32)(unsafe.Add(a, uint32(hq)))
	zu = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	zv = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	hr = zt
	cG = zu
	hs = zv
	goto jt
R:
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int32)(unsafe.Add(a, uint32(zP))) = m7
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS + 4
	zT = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(zT)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = m5
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(hv)+8)) = m6
	zU = m.G2
	zV = m.G2
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = zW + 12
	m8 = 0
	goto Q
ju:
	zx = m.G2
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = zz - 4
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	ht = zC
	goto jv
jw:
	if cG != 0 {
		ew = hr
		goto jB
	}
	zE = *(*int32)(unsafe.Add(a, _consts[30]))
	ev = zE
	goto jx
jy:
	m2 = 0
	m.StepsLeft = b - 1
	Fn3887(m, ev, 16844581, m2)
	a = m.M
	b = m.StepsLeft
	zG = m.G1
	if zG == 1 {
		m5 = ev
		m6 = hs
		m7 = m2
		goto R
	}
	goto jz
jA:
	base.Wasm_trap_unreachable()
	for {
	}
jC:
	m.StepsLeft = b - 1
	zJ = Fn9743(m, cG)
	a = m.M
	b = m.StepsLeft
	hu = zJ
	goto jD
jE:
	m.StepsLeft = b - 1
	zL = Fn7455(m, ew, cG, hu)
	a = m.M
	b = m.StepsLeft
	m3 = 1
	zM = m.G1
	if zM == m3 {
		m5 = ew
		m6 = hu
		m7 = m3
		goto R
	}
	m4 = zL
	goto jF
jG:
	m8 = m4
	goto Q
cn:
	m9 = 16
	na = an + m9
	zZ = *(*int32)(unsafe.Add(a, uint32(na)))
	hx = *(*int32)(unsafe.Add(a, uint32(zZ+12)))
	ex = 0
	z0 = m.G0
	hy = z0 - m9
	if 174 < uint32(hx) {
		goto jH
	}
	cH = hx
jI:
	if cH == 0 {
		hC = ex
		goto S
	}
	z1 = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(z1) <= uint32(cH) {
		hC = ex
		goto S
	}
	hz = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(hy)+12)) = hz
	nb = hz + 20
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(hz+16))))
	if z2&1 == 0 {
		goto jJ
	}
	hA = nb
jK:
	nc = int32(uint32(cH) >> 9)
	z4 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if uint32(z4) <= uint32(nc) {
		ey = ex
		goto T
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(hA+4)))
	hB = *(*int32)(unsafe.Add(a, uint32(z5+nc<<2)))
	if hB == 0 {
		ey = ex
		goto T
	}
	nd = hB + 20
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(hB+16))))
	if z6&1 != 0 {
		goto jL
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = z7
jM:
	ey = ne + cH&511<<3 + 8
T:
	*(*int32)(unsafe.Add(a, uint32(hy)+8)) = hy + 12
	if ey == 0 {
		goto jN
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(ey+4)))
	hC = z8
S:
	nf = hC
jO:
	ez = na
	eA = nf
	goto co
jH:
	cH = int32(uint32(hx) >> 4)
	goto jI
jJ:
	z3 = *(*int32)(unsafe.Add(a, uint32(nb)))
	hA = z3
	goto jK
jL:
	ne = nd
	goto jM
jN:
	nf = 0
	goto jO
cp:
	hD = 0
	Aa = m.G1
	if Aa == 2 {
		goto jP
	}
	hF = c
	aU = eA
	ng = hD
jQ:
	Ai = m.G1
	if Ai == 2 {
		goto jR
	}
	hG = hD
jS:
	Ap = m.G1
	if Ap == 0 {
		goto jT
	}
	nh = hD
	eB = ng
jU:
	Ar = m.G1
	if Ar == 0 {
		goto jV
	}
jW:
	At = m.G1
	ni = 0
	if base.B2i32(At == ni)|base.B2i32(hG == ni) != 0 {
		goto jX
	}
	hI = aU
jY:
	Aw = m.G1
	if Aw == 0 {
		goto jZ
	}
j0:
	eC = hI
j1:
	Ax = m.G1
	if base.B2i32(Ax == 0)|base.B2i32(hG == 1) != 0 {
		goto j2
	}
	nk = eC
j3:
	AA = m.G1
	if AA == 0 {
		goto j4
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	AK = m.G1
	if AK == 1 {
		f = F
		g = ez
		h = hw
		i = eA
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 17
		goto a
	}
	no = nn
	goto cq
jP:
	Ab = m.G2
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Ad - 12
	Ae = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(Ae)))
	Af = *(*int32)(unsafe.Add(a, uint32(hE)))
	Ag = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	Ah = *(*int32)(unsafe.Add(a, uint32(hE)+8))
	hF = Af
	aU = Ag
	ng = Ah
	goto jQ
V:
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = nm
	AD = m.G2
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AD))) = AF + 4
	AG = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hF
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = nl
	*(*int32)(unsafe.Add(a, uint32(hJ)+8)) = eB
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 12
	nn = 0
	goto U
jR:
	Aj = m.G2
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Al - 4
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	hG = Ao
	goto jS
jT:
	Aq = m.G0
	hH = Aq - 16
	m.G0 = hH
	*(*int32)(unsafe.Add(a, uint32(hH)+12)) = aU
	nh = base.B2i32(aU == 0)
	eB = hH
	goto jU
jV:
	if nh != 0 {
		goto W
	}
	if aU&3 != 0 {
		goto W
	}
	As = *(*int32)(unsafe.Add(a, uint32(aU)))
	if As&31 == 5 {
		eC = aU
		goto j1
	}
W:
	goto jW
jX:
	m.StepsLeft = b - 1
	Au = Fn5985(m, aU, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		nl = aU
		nm = 0
		goto V
	}
	hI = Au
	goto jY
jZ:
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = hI
	goto j0
j2:
	m.StepsLeft = b - 1
	Ay = Fn7523(m, hF, eC)
	a = m.M
	b = m.StepsLeft
	nj = 1
	Az = m.G1
	if Az == nj {
		nl = eC
		nm = nj
		goto V
	}
	nk = Ay
	goto j3
j4:
	m.G0 = eB + 16
	nn = nk
	goto U
cr:
	AM = *(*int32)(unsafe.Add(a, uint32(ez)))
	np = *(*int32)(unsafe.Add(a, uint32(AM+12)))
	nq = *(*int32)(unsafe.Add(a, uint32(X+32)))
	be = nq
	ax = np
	eD = base.B2i32(np == nq)
	goto cs
ct:
	if eD != 0 {
		nD = eD
		goto cx
	}
	eE = 0
	AO = m.G0
	hK = AO - 16
	if 174 < uint32(be) {
		goto j5
	}
	cI = be
j6:
	if cI == 0 {
		hO = eE
		goto X
	}
	AP = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(AP) <= uint32(cI) {
		hO = eE
		goto X
	}
	hL = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(hK)+12)) = hL
	nr = hL + 20
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(hL+16))))
	if AQ&1 == 0 {
		goto j7
	}
	hM = nr
j8:
	ns = int32(uint32(cI) >> 9)
	AS = *(*int32)(unsafe.Add(a, uint32(hM)))
	if uint32(AS) <= uint32(ns) {
		eF = eE
		goto Y
	}
	AT = *(*int32)(unsafe.Add(a, uint32(hM+4)))
	hN = *(*int32)(unsafe.Add(a, uint32(AT+ns<<2)))
	if hN == 0 {
		eF = eE
		goto Y
	}
	nt = hN + 20
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(hN+16))))
	if AU&1 != 0 {
		goto j9
	}
	AV = *(*int32)(unsafe.Add(a, uint32(nt)))
	nu = AV
ka:
	eF = nu + cI&511<<3 + 8
Y:
	*(*int32)(unsafe.Add(a, uint32(hK)+8)) = hK + 12
	if eF == 0 {
		goto kb
	}
	AW = *(*int32)(unsafe.Add(a, uint32(eF+4)))
	hO = AW
X:
	nv = hO
kc:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = nv
	eG = ay + 16
	goto cu
j5:
	cI = int32(uint32(be) >> 4)
	goto j6
j7:
	AR = *(*int32)(unsafe.Add(a, uint32(nr)))
	hM = AR
	goto j8
j9:
	nu = nt
	goto ka
kb:
	nv = 0
	goto kc
cv:
	nw = 0
	AY = m.G1
	if AY == 2 {
		goto kd
	}
	hP = c
	hQ = 16972781
	cJ = eG
	nx = nw
ke:
	A7 = m.G1
	if A7 == 2 {
		goto kf
	}
	ny = nw
kg:
	Be = m.G1
	if Be == 0 {
		goto kh
	}
	hS = nx
ki:
	Bg = m.G1
	nz = 0
	if base.B2i32(Bg == nz)|base.B2i32(ny == nz) != 0 {
		goto kj
	}
	nA = cJ
kk:
	Bj = m.G1
	if Bj == 0 {
		goto kl
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Bt = m.G1
	if Bt == 1 {
		f = F
		g = be
		h = ax
		i = eG
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 18
		goto a
	}
	nC = nB
	goto cw
kd:
	AZ = m.G2
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = A1 - 16
	A2 = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(A2)))
	A3 = *(*int32)(unsafe.Add(a, uint32(eH)))
	A4 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	A5 = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	A6 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	hP = A3
	hQ = A4
	cJ = A5
	nx = A6
	goto ke
km:
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = 0
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + 4
	Bp = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(Bp)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = hP
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = hS
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs + 16
	nB = 0
	goto Z
kf:
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba - 4
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	ny = Bd
	goto kg
kh:
	Bf = m.G0
	hR = Bf - 16
	m.G0 = hR
	*(*int32)(unsafe.Add(a, uint32(hR)+12)) = cJ
	hS = hR
	goto ki
kj:
	m.StepsLeft = b - 1
	Bh = Fn7330(m, hP, hQ, cJ)
	a = m.M
	b = m.StepsLeft
	Bi = m.G1
	if Bi == 1 {
		goto km
	}
	nA = Bh
	goto kk
kl:
	m.G0 = hS + 16
	nB = nA
	goto Z
cy:
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cK = base.B2i32(Bv&15 != 8)
	goto cz
cA:
	nE = Bw
	goto cB
cC:
	Bx = m.G1
	if base.B2i32(Bx == 0)|base.B2i32(e == 19) != 0 {
		goto kn
	}
	nF = cK
ko:
	eJ = nF
	goto cD
kn:
	m.StepsLeft = b - 1
	By = Fn7455(m, c, 16965545, 18)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		f = F
		g = be
		h = ax
		i = cK
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 19
		goto a
	}
	nF = By
	goto ko
cE:
	m.StepsLeft = b - 1
	BB = Fn6386(m, F)
	a = m.M
	b = m.StepsLeft
	BC = m.G1
	if BC == 1 {
		f = F
		g = be
		h = ax
		i = eJ
		j = as
		k = at
		l = c
		n = aH
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 20
		goto a
	}
	E = BB
	goto cF
cG:
	BE = *(*int32)(unsafe.Add(a, _consts[36]))
	cL = BE
	goto cH
cI:
	nG = BF
	goto cJ
cK:
	BG = m.G1
	if base.B2i32(BG == 0)|base.B2i32(e == 21) != 0 {
		goto kp
	}
	hT = cL
kq:
	BJ = m.G1
	if BJ == 0 {
		goto kr
	}
ks:
	cM = hT
	goto cL
kp:
	m.StepsLeft = b - 1
	BH = Fn7829(m, 16831541, 3)
	a = m.M
	b = m.StepsLeft
	BI = m.G1
	if BI == 1 {
		f = F
		g = cL
		h = ax
		i = eJ
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = aj
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 21
		goto a
	}
	hT = BH
	goto kq
kr:
	*(*int32)(unsafe.Add(a, _consts[36])) = hT
	goto ks
cM:
	nH = 0
	nI = base.B2i32(cM&1 == nH)
	if nI == nH {
		goto kt
	}
	m.StepsLeft = b - 1
	BL = Fn7835(m, cM)
	a = m.M
	b = m.StepsLeft
	nK = nI
	nL = BL
ku:
	BM = *(*int32)(unsafe.Add(a, _consts[37]))
	cN = BM
	hU = nK
	G = nL
	goto cN
kt:
	nJ = cM << 8
	nK = nJ
	nL = nJ | 14
	goto ku
cO:
	nM = BN
	goto cP
cQ:
	BO = m.G1
	if base.B2i32(BO == 0)|base.B2i32(e == 22) != 0 {
		goto kv
	}
	hV = cN
kw:
	BR = m.G1
	if BR == 0 {
		goto kx
	}
ky:
	cO = hV
	goto cR
kv:
	m.StepsLeft = b - 1
	BP = Fn7829(m, 16788160, 3)
	a = m.M
	b = m.StepsLeft
	BQ = m.G1
	if BQ == 1 {
		f = F
		g = cN
		h = ax
		i = hU
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = ah
		z = af
		A = ae
		B = T
		C = P
		D = 22
		goto a
	}
	hV = BP
	goto kw
kx:
	*(*int32)(unsafe.Add(a, _consts[37])) = hV
	goto ky
cS:
	nN = 0
	nO = base.B2i32(cO&1 == nN)
	if nO == nN {
		goto kz
	}
	m.StepsLeft = b - 1
	BT = Fn7835(m, cO)
	a = m.M
	b = m.StepsLeft
	nQ = nO
	nR = BT
kA:
	BU = *(*int32)(unsafe.Add(a, _consts[38]))
	cP = BU
	hW = nQ
	H = nR
	goto cT
kz:
	nP = cO << 8
	nQ = nP
	nR = nP | 14
	goto kA
cU:
	nS = BV
	goto cV
cW:
	BW = m.G1
	if base.B2i32(BW == 0)|base.B2i32(e == 23) != 0 {
		goto kB
	}
	hX = cP
kC:
	BZ = m.G1
	if BZ == 0 {
		goto kD
	}
kE:
	cQ = hX
	goto cX
kB:
	m.StepsLeft = b - 1
	BX = Fn7829(m, 16831538, 6)
	a = m.M
	b = m.StepsLeft
	BY = m.G1
	if BY == 1 {
		f = F
		g = cP
		h = ax
		i = hW
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = af
		A = ae
		B = T
		C = P
		D = 23
		goto a
	}
	hX = BX
	goto kC
kD:
	*(*int32)(unsafe.Add(a, _consts[38])) = hX
	goto kE
cY:
	nT = 0
	nU = base.B2i32(cQ&1 == nT)
	if nU == nT {
		goto kF
	}
	m.StepsLeft = b - 1
	B1 = Fn7835(m, cQ)
	a = m.M
	b = m.StepsLeft
	nW = nU
	nX = B1
kG:
	B2 = *(*int32)(unsafe.Add(a, _consts[39]))
	cR = B2
	hY = nW
	I = nX
	goto cZ
kF:
	nV = cQ << 8
	nW = nV
	nX = nV | 14
	goto kG
c0:
	nY = B3
	goto c1
c2:
	B4 = m.G1
	if base.B2i32(B4 == 0)|base.B2i32(e == 24) != 0 {
		goto kH
	}
	hZ = cR
kI:
	B7 = m.G1
	if B7 == 0 {
		goto kJ
	}
kK:
	cS = hZ
	goto c3
kH:
	m.StepsLeft = b - 1
	B5 = Fn7829(m, 16780594, 3)
	a = m.M
	b = m.StepsLeft
	B6 = m.G1
	if B6 == 1 {
		f = F
		g = cR
		h = ax
		i = hY
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = ae
		B = T
		C = P
		D = 24
		goto a
	}
	hZ = B5
	goto kI
kJ:
	*(*int32)(unsafe.Add(a, _consts[39])) = hZ
	goto kK
c4:
	nZ = 0
	n0 = base.B2i32(cS&1 == nZ)
	if n0 == nZ {
		goto kL
	}
	m.StepsLeft = b - 1
	B9 = Fn7835(m, cS)
	a = m.M
	b = m.StepsLeft
	n2 = n0
	n3 = B9
kM:
	Ca = *(*int32)(unsafe.Add(a, _consts[40]))
	cT = Ca
	h0 = n2
	K = n3
	goto c5
kL:
	n1 = cS << 8
	n2 = n1
	n3 = n1 | 14
	goto kM
c6:
	n4 = Cb
	goto c7
c8:
	Cc = m.G1
	if base.B2i32(Cc == 0)|base.B2i32(e == 25) != 0 {
		goto kN
	}
	h1 = cT
kO:
	Cf = m.G1
	if Cf == 0 {
		goto kP
	}
kQ:
	cU = h1
	goto c9
kN:
	m.StepsLeft = b - 1
	Cd = Fn7829(m, 16787253, 4)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		f = F
		g = cT
		h = ax
		i = h0
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = ad
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 25
		goto a
	}
	h1 = Cd
	goto kO
kP:
	*(*int32)(unsafe.Add(a, _consts[40])) = h1
	goto kQ
da:
	n5 = 0
	n6 = base.B2i32(cU&1 == n5)
	if n6 == n5 {
		goto kR
	}
	m.StepsLeft = b - 1
	Ch = Fn7835(m, cU)
	a = m.M
	b = m.StepsLeft
	n8 = n6
	n9 = Ch
kS:
	Ci = *(*int32)(unsafe.Add(a, _consts[41]))
	cV = Ci
	h2 = n8
	J = n9
	goto db
kR:
	n7 = cU << 8
	n8 = n7
	n9 = n7 | 14
	goto kS
dc:
	oa = Cj
	goto dd
de:
	Ck = m.G1
	if base.B2i32(Ck == 0)|base.B2i32(e == 26) != 0 {
		goto kT
	}
	h3 = cV
kU:
	Cn = m.G1
	if Cn == 0 {
		goto kV
	}
kW:
	cW = h3
	goto df
kT:
	m.StepsLeft = b - 1
	Cl = Fn7829(m, 16786967, 7)
	a = m.M
	b = m.StepsLeft
	Cm = m.G1
	if Cm == 1 {
		f = F
		g = cV
		h = ax
		i = h2
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = Y
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 26
		goto a
	}
	h3 = Cl
	goto kU
kV:
	*(*int32)(unsafe.Add(a, _consts[41])) = h3
	goto kW
dg:
	ob = 0
	oc = base.B2i32(cW&1 == ob)
	if oc == ob {
		goto kX
	}
	m.StepsLeft = b - 1
	Cp = Fn7835(m, cW)
	a = m.M
	b = m.StepsLeft
	oe = oc
	of = Cp
kY:
	Cq = *(*int32)(unsafe.Add(a, _consts[42]))
	cX = Cq
	h4 = oe
	L = of
	goto dh
kX:
	od = cW << 8
	oe = od
	of = od | 14
	goto kY
di:
	og = Cr
	goto dj
dk:
	Cs = m.G1
	if base.B2i32(Cs == 0)|base.B2i32(e == 27) != 0 {
		goto kZ
	}
	h5 = cX
k0:
	Cv = m.G1
	if Cv == 0 {
		goto k1
	}
k2:
	cY = h5
	goto dl
kZ:
	m.StepsLeft = b - 1
	Ct = Fn7829(m, 16853747, 5)
	a = m.M
	b = m.StepsLeft
	Cu = m.G1
	if Cu == 1 {
		f = F
		g = cX
		h = ax
		i = h4
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = W
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 27
		goto a
	}
	h5 = Ct
	goto k0
k1:
	*(*int32)(unsafe.Add(a, _consts[42])) = h5
	goto k2
dm:
	oh = 0
	oi = base.B2i32(cY&1 == oh)
	if oi == oh {
		goto k3
	}
	m.StepsLeft = b - 1
	Cx = Fn7835(m, cY)
	a = m.M
	b = m.StepsLeft
	ok = oi
	ol = Cx
k4:
	Cy = *(*int32)(unsafe.Add(a, _consts[43]))
	cZ = Cy
	h6 = ok
	N = ol
	goto dn
k3:
	oj = cY << 8
	ok = oj
	ol = oj | 14
	goto k4
do:
	om = Cz
	goto dp
dq:
	CA = m.G1
	if base.B2i32(CA == 0)|base.B2i32(e == 28) != 0 {
		goto k5
	}
	h7 = cZ
k6:
	CD = m.G1
	if CD == 0 {
		goto k7
	}
k8:
	c0 = h7
	goto dr
k5:
	m.StepsLeft = b - 1
	CB = Fn7829(m, 16780316, 5)
	a = m.M
	b = m.StepsLeft
	CC = m.G1
	if CC == 1 {
		f = F
		g = cZ
		h = ax
		i = h6
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = N
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = T
		C = P
		D = 28
		goto a
	}
	h7 = CB
	goto k6
k7:
	*(*int32)(unsafe.Add(a, _consts[43])) = h7
	goto k8
ds:
	on = 0
	oo = base.B2i32(c0&1 == on)
	if oo == on {
		goto k9
	}
	m.StepsLeft = b - 1
	CF = Fn7835(m, c0)
	a = m.M
	b = m.StepsLeft
	oq = oo
	or = CF
la:
	CG = *(*int32)(unsafe.Add(a, _consts[44]))
	c1 = CG
	h8 = oq
	U = or
	goto dt
k9:
	op = c0 << 8
	oq = op
	or = op | 14
	goto la
du:
	os = CH
	goto dv
dw:
	CI = m.G1
	if base.B2i32(CI == 0)|base.B2i32(e == 29) != 0 {
		goto lb
	}
	h9 = c1
lc:
	CL = m.G1
	if CL == 0 {
		goto ld
	}
le:
	b2 = h9
	goto dx
lb:
	m.StepsLeft = b - 1
	CJ = Fn7829(m, 16851936, 7)
	a = m.M
	b = m.StepsLeft
	CK = m.G1
	if CK == 1 {
		f = F
		g = c1
		h = ax
		i = h8
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = N
		v = Q
		w = R
		x = G
		y = H
		z = I
		A = K
		B = U
		C = P
		D = 29
		goto a
	}
	h9 = CJ
	goto lc
ld:
	*(*int32)(unsafe.Add(a, _consts[44])) = h9
	goto le
dy:
	ot = 1
	ou = 0
	ov = base.B2i32(b2&ot == ou)
	if ov == ou {
		goto lf
	}
	m.StepsLeft = b - 1
	CN = Fn7835(m, b2)
	a = m.M
	b = m.StepsLeft
	ox = ov
	oy = CN
lg:
	ia = ox
	aF = ot
	V = oy
	goto dz
lf:
	ow = b2 << 8
	ox = ow
	oy = ow | 14
	goto lg
dA:
	oz = 1
	m.StepsLeft = b - 1
	CP = Fn7455(m, c, 16973448, oz)
	a = m.M
	b = m.StepsLeft
	CQ = m.G1
	if CQ == oz {
		f = F
		g = b2
		h = ax
		i = ia
		j = as
		k = at
		l = c
		n = E
		o = X
		p = au
		q = O
		r = Z
		s = J
		t = L
		u = N
		v = aF
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = P
		D = 30
		goto a
	}
	oA = CP
	goto dB
dC:
	oB = *(*int32)(unsafe.Add(a, uint32(E)))
	if oB&8192 == 0 {
		goto lh
	}
	if oB&4161536 != 98304 {
		goto li
	}
	oC = E + 12
lj:
	ib = *(*int32)(unsafe.Add(a, uint32(oC)))
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+1)))
	if CU&32 == 0 {
		goto lk
	}
	oE = ib + 12
	CW = *(*int32)(unsafe.Add(a, uint32(oE)))
	if J == CW {
		oF = oE
		goto aa
	}
	aI = ax
	aJ = 16955465
	aK = aF
c:
	oQ = 0
	oR = oQ
	oS = aI
	oT = oQ
	S = E + 12
	aa = aJ
	ab = aK
	ac = E + 20
	goto dD
aa:
	b3 = 16955465
	eK = *(*int32)(unsafe.Add(a, uint32(oF+4)))
	m.StepsLeft = b - 1
	CX = Fn7835(m, 42)
	a = m.M
	b = m.StepsLeft
	if CX != eK {
		aI = eK
		aJ = b3
		aK = aF
		goto c
	}
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if CY&32 != 0 {
		goto ll
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(E+20)))
	oG = CZ
lm:
	ic = *(*int32)(unsafe.Add(a, uint32(oG+4)))
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+1)))
	if C0&32 == 0 {
		goto ln
	}
	oI = ic + 12
	C2 = *(*int32)(unsafe.Add(a, uint32(oI)))
	if L != C2 {
		aI = eK
		aJ = b3
		aK = aF
		goto c
	}
	oJ = oI
lo:
	eL = *(*int32)(unsafe.Add(a, uint32(oJ+4)))
	m.StepsLeft = b - 1
	C3 = Fn7835(m, 134)
	a = m.M
	b = m.StepsLeft
	if C3 != eL {
		aI = eL
		aJ = b3
		aK = aF
		goto c
	}
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if C4&32 != 0 {
		goto lp
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(E+20)))
	oK = C5
lq:
	id = *(*int32)(unsafe.Add(a, uint32(oK+8)))
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(id)+1)))
	if C6&32 == 0 {
		goto lr
	}
	oM = id + 12
	C8 = *(*int32)(unsafe.Add(a, uint32(oM)))
	if N != C8 {
		aI = eL
		aJ = b3
		aK = aF
		goto c
	}
	oN = oM
ls:
	ie = *(*int32)(unsafe.Add(a, uint32(oN+4)))
	m.StepsLeft = b - 1
	oO = Fn7835(m, 38)
	a = m.M
	b = m.StepsLeft
	C9 = base.B2i32(oO != ie)
	if oO != ie {
		goto lt
	}
	oP = 16954403
lu:
	aI = ie
	aJ = oP
	aK = C9
	goto c
lv:
	CT = *(*int32)(unsafe.Add(a, uint32(E+20)))
	oC = CT
	goto lj
lh:
	CS = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if CS == 3 {
		goto lv
	}
	aI = ax
	aJ = 16955465
	aK = aF
	goto c
li:
	aI = ax
	aJ = 16955465
	aK = aF
	goto c
lk:
	oD = *(*int32)(unsafe.Add(a, uint32(ib+20)))
	CV = *(*int32)(unsafe.Add(a, uint32(oD)))
	if J == CV {
		oF = oD
		goto aa
	}
	aI = ax
	aJ = 16955465
	aK = aF
	goto c
ll:
	oG = E + 12
	goto lm
ln:
	oH = *(*int32)(unsafe.Add(a, uint32(ic+20)))
	C1 = *(*int32)(unsafe.Add(a, uint32(oH)))
	if L == C1 {
		oJ = oH
		goto lo
	}
	aI = eK
	aJ = b3
	aK = aF
	goto c
lp:
	oK = E + 12
	goto lq
lr:
	oL = *(*int32)(unsafe.Add(a, uint32(id+20)))
	C7 = *(*int32)(unsafe.Add(a, uint32(oL)))
	if N == C7 {
		oN = oL
		goto ls
	}
	aI = eL
	aJ = b3
	aK = aF
	goto c
lt:
	oP = 16955465
	goto lu
dF:
	oW = *(*int32)(unsafe.Add(a, uint32(E)))
	ig = oW & 8192
	aO = oW
	goto dG
dH:
	if ig == 0 {
		goto lw
	}
	oY = base.B2i32(aN < int32(uint32(aO)>>15)&127)
	if aN < int32(uint32(aO)>>15)&127 {
		ak = bf
		ag = aN
		eU = S
		ai = c2
		iA = oY
		al = aV
		goto C
	}
	oZ = S
	o0 = oY
lx:
	eN = oZ
	bh = o0
	goto dI
lw:
	oX = *(*int32)(unsafe.Add(a, uint32(S)))
	Dc = base.B2i32(oX <= aN)
	if oX <= aN {
		oZ = Dc
		o0 = eM
		goto lx
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(ac)))
	ak = bf
	ag = aN
	eU = Dd
	ai = c2
	iA = eM
	al = aV
	goto C
dJ:
	o1 = 1
	m.StepsLeft = b - 1
	Df = Fn7455(m, c, 16973376, o1)
	a = m.M
	b = m.StepsLeft
	Dg = m.G1
	if Dg == o1 {
		f = bf
		g = aN
		h = eN
		i = c2
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = aV
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 31
		goto a
	}
	o2 = Df
	goto dK
dL:
	Di = *(*int32)(unsafe.Add(a, uint32(bf)))
	eO = base.B2i32(Di&31 != 12)
	goto dM
dN:
	if eO != 0 {
		eT = bf
		iw = aN
		ix = eN
		iy = eO
		iz = aV
		goto d9
	}
	o3 = bf + 16
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = o4 & -2
	o6 = o3
	ih = o5
	bJ = o5
	bK = o4
	goto dO
dP:
	c3 = ih
ly:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dl = base.B2i32(c3 == 18065840)
	if c3 == 18065840 {
		o8 = Dl
		il = c3
		goto dU
	}
	o7 = c3 + 52
	ii = *(*int32)(unsafe.Add(a, uint32(o7)))
	if ii != 0 {
		c3 = ii
		goto ly
	}
	ij = o7
	ik = ii
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn3913(m, bJ, 18065840)
	a = m.M
	b = m.StepsLeft
	Dn = m.G1
	if Dn == 1 {
		f = ij
		g = ik
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = aV
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 32
		goto a
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	if bK&1 == 0 {
		goto lz
	}
	im = aV
lA:
	Dr = *(*int32)(unsafe.Add(a, uint32(im+16)))
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr+8)))
	eP = Ds
	c4 = im
	goto dW
lz:
	Dq = *(*int32)(unsafe.Add(a, uint32(aV)))
	im = Dq
	goto lA
dX:
	m.StepsLeft = b - 1
	Du = Fn6342(m, eP)
	a = m.M
	b = m.StepsLeft
	Dv = m.G1
	if Dv == 1 {
		f = eP
		g = il
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = c4
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 33
		goto a
	}
	bL = Du
	goto dY
dZ:
	eQ = eP
	goto d0
d1:
	if eQ != 0 {
		iu = eQ
		iv = bL
		goto d5
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	Dy = base.B2i32(o9&32 == 0)
	if o9&32 == 0 {
		goto lB
	}
	pb = Dy
	in = bL + 12
lC:
	No = *(*int64)(unsafe.Add(a, uint32(in)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = No
	io = pb
	ip = in
	goto d2
lB:
	pa = bL + 20
	Dz = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = pa
	in = Dz
	goto lC
d3:
	pc = 0
	DB = m.G1
	if DB == 2 {
		goto lD
	}
	iq = c
	ir = 16991134
	c5 = ay
	pd = pc
lE:
	DK = m.G1
	if DK == 2 {
		goto lF
	}
	pe = pc
lG:
	DR = m.G1
	if DR == 0 {
		goto lH
	}
	it = pd
lI:
	DT = m.G1
	pf = 0
	if base.B2i32(DT == pf)|base.B2i32(pe == pf) != 0 {
		goto lJ
	}
	pg = c5
lK:
	DW = m.G1
	if DW == 0 {
		goto lL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	D6 = m.G1
	if D6 == 1 {
		f = io
		g = ip
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = c4
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 34
		goto a
	}
	pi = ph
	goto d4
lD:
	DC = m.G2
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = DE - 16
	DF = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(DF)))
	DG = *(*int32)(unsafe.Add(a, uint32(eR)))
	DH = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	DI = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	DJ = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	iq = DG
	ir = DH
	c5 = DI
	pd = DJ
	goto lE
lM:
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DY))) = 0
	DZ = m.G2
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(DZ))) = D1 + 4
	D2 = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(D2)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = iq
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = ir
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = it
	D3 = m.G2
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(D3))) = D5 + 16
	ph = 0
	goto ab
lF:
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN - 4
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	pe = DQ
	goto lG
lH:
	DS = m.G0
	is = DS - 16
	m.G0 = is
	*(*int32)(unsafe.Add(a, uint32(is)+12)) = c5
	it = is
	goto lI
lJ:
	m.StepsLeft = b - 1
	DU = Fn7330(m, iq, ir, c5)
	a = m.M
	b = m.StepsLeft
	DV = m.G1
	if DV == 1 {
		goto lM
	}
	pg = DU
	goto lK
lL:
	m.G0 = it + 16
	ph = pg
	goto ab
d6:
	pj = 1
	m.StepsLeft = b - 1
	D8 = Fn7455(m, c, 16939087, pj)
	a = m.M
	b = m.StepsLeft
	D9 = m.G1
	if D9 == pj {
		f = iu
		g = iv
		h = bJ
		i = bK
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = c4
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 35
		goto a
	}
	pk = D8
	goto d7
d8:
	m.G0 = ay + 80
	m.StepsLeft = b
	return c
ea:
	m.StepsLeft = b - 1
	Fn3914(m, eT, 16890545)
	a = m.M
	b = m.StepsLeft
	Ec = m.G1
	if Ec == 1 {
		f = eT
		g = iw
		h = ix
		i = iy
		j = bh
		k = S
		l = c
		n = E
		o = aO
		p = bg
		q = aa
		r = iz
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 36
		goto a
	}
	goto eb
ec:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	eV = *(*int32)(unsafe.Add(a, uint32(eU+ai)))
	pl = *(*int32)(unsafe.Add(a, uint32(eV)))
	if pl&8192 == 0 {
		goto lN
	}
	iC = eV + 12
	pn = *(*int32)(unsafe.Add(a, uint32(iC)))
	if pl&4128768 != 0 {
		po = pn
		iD = iC
		goto ac
	}
	eW = pn
	iE = iC
	iF = 2
ad:
	iG = eW
	bM = base.B2i32(eW != G)
	d = iF
	am = iE
	goto ee
ac:
	Eg = *(*int32)(unsafe.Add(a, uint32(iD+4)))
	eW = po
	iE = iD
	iF = Eg
	goto ad
lN:
	iB = *(*int32)(unsafe.Add(a, uint32(eV+20)))
	pm = *(*int32)(unsafe.Add(a, uint32(iB)))
	Ef = *(*int32)(unsafe.Add(a, uint32(eV+12)))
	if 1 < Ef {
		po = pm
		iD = iB
		goto ac
	}
	eW = pm
	iE = iB
	iF = 2
	goto ad
ef:
	if bM != 0 {
		e5 = iG
		goto eo
	}
	eX = base.B2i32(d == 2)
	goto eg
eh:
	if eX != 0 {
		iV = eX
		goto el
	}
	c6 = 0
	Ej = m.G0
	iH = Ej - 16
	if d == c6 {
		goto u
	}
	if d&3 != 0 {
		goto u
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if Ek&31 != 20 {
		goto u
	}
	El = *(*int32)(unsafe.Add(a, uint32(d+16)))
	iM = El
ae:
	e0 = iM
	goto ei
u:
	if 44799 < uint32(d) {
		goto lO
	}
	pp = 8
lP:
	eY = int32(uint32(d) >> (uint(pp) % 32))
	if eY == 0 {
		iL = c6
		goto af
	}
	Em = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(Em) <= uint32(eY) {
		iL = c6
		goto af
	}
	iI = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(iH)+12)) = iI
	pq = iI + 20
	En = int32(*(*uint8)(unsafe.Add(a, uint32(iI+16))))
	if En&1 == 0 {
		goto lQ
	}
	iJ = pq
lR:
	pr = int32(uint32(eY) >> 9)
	Ep = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if uint32(Ep) <= uint32(pr) {
		eZ = c6
		goto ag
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(iJ+4)))
	iK = *(*int32)(unsafe.Add(a, uint32(Eq+pr<<2)))
	if iK == 0 {
		eZ = c6
		goto ag
	}
	ps = iK + 20
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(iK+16))))
	if Er&1 != 0 {
		goto lS
	}
	Es = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = Es
lT:
	eZ = pt + eY&511<<3 + 8
ag:
	*(*int32)(unsafe.Add(a, uint32(iH)+8)) = iH + 12
	if eZ == 0 {
		goto lU
	}
	Et = *(*int32)(unsafe.Add(a, uint32(eZ+4)))
	iL = Et
af:
	iM = iL
	goto ae
lO:
	pp = 12
	goto lP
lQ:
	Eo = *(*int32)(unsafe.Add(a, uint32(pq)))
	iJ = Eo
	goto lR
lS:
	pt = ps
	goto lT
lU:
	iM = 0
	goto ae
ej:
	iN = 0
	Ev = m.G1
	if Ev == 2 {
		goto lV
	}
	iP = c
	aW = e0
	pu = iN
lW:
	ED = m.G1
	if ED == 2 {
		goto lX
	}
	iQ = iN
lY:
	EK = m.G1
	if EK == 0 {
		goto lZ
	}
	pv = iN
	e1 = pu
l0:
	EM = m.G1
	if EM == 0 {
		goto l1
	}
l2:
	EO = m.G1
	pw = 0
	if base.B2i32(EO == pw)|base.B2i32(iQ == pw) != 0 {
		goto l3
	}
	iS = aW
l4:
	ER = m.G1
	if ER == 0 {
		goto l5
	}
l6:
	e2 = iS
l7:
	ES = m.G1
	if base.B2i32(ES == 0)|base.B2i32(iQ == 1) != 0 {
		goto l8
	}
	py = e2
l9:
	EV = m.G1
	if EV == 0 {
		goto ma
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	E5 = m.G1
	if E5 == 1 {
		f = ak
		g = ag
		h = e0
		i = ai
		j = bM
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 37
		goto a
	}
	iU = pB
	goto ek
lV:
	Ew = m.G2
	Ex = m.G2
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = Ey - 12
	Ez = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(Ez)))
	EA = *(*int32)(unsafe.Add(a, uint32(iO)))
	EB = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	EC = *(*int32)(unsafe.Add(a, uint32(iO)+8))
	iP = EA
	aW = EB
	pu = EC
	goto lW
ai:
	EW = m.G2
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	*(*int32)(unsafe.Add(a, uint32(EX))) = pA
	EY = m.G2
	EZ = m.G2
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	*(*int32)(unsafe.Add(a, uint32(EY))) = E0 + 4
	E1 = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(E1)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iP
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = pz
	*(*int32)(unsafe.Add(a, uint32(iT)+8)) = e1
	E2 = m.G2
	E3 = m.G2
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	*(*int32)(unsafe.Add(a, uint32(E2))) = E4 + 12
	pB = 0
	goto ah
lX:
	EE = m.G2
	EF = m.G2
	EG = *(*int32)(unsafe.Add(a, uint32(EF)))
	*(*int32)(unsafe.Add(a, uint32(EE))) = EG - 4
	EH = m.G2
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	iQ = EJ
	goto lY
lZ:
	EL = m.G0
	iR = EL - 16
	m.G0 = iR
	*(*int32)(unsafe.Add(a, uint32(iR)+12)) = aW
	pv = base.B2i32(aW == 0)
	e1 = iR
	goto l0
l1:
	if pv != 0 {
		goto aj
	}
	if aW&3 != 0 {
		goto aj
	}
	EN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if EN&31 == 5 {
		e2 = aW
		goto l7
	}
aj:
	goto l2
l3:
	m.StepsLeft = b - 1
	EP = Fn5985(m, aW, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	EQ = m.G1
	if EQ == 1 {
		pz = aW
		pA = 0
		goto ai
	}
	iS = EP
	goto l4
l5:
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = iS
	goto l6
l8:
	m.StepsLeft = b - 1
	ET = Fn7523(m, iP, e2)
	a = m.M
	b = m.StepsLeft
	px = 1
	EU = m.G1
	if EU == px {
		pz = e2
		pA = px
		goto ai
	}
	py = ET
	goto l9
ma:
	m.G0 = e1 + 16
	pB = py
	goto ah
em:
	pC = 0
	E8 = m.G1
	if E8 == 2 {
		goto mb
	}
	iX = c
	c7 = 16911038
	iY = pC
mc:
	Fg = m.G1
	if Fg == 2 {
		goto md
	}
	iZ = pC
me:
	Fn = m.G1
	if Fn == 0 {
		goto mf
	}
	e3 = iX
mg:
	Fp = m.G1
	pD = 0
	if base.B2i32(Fp == pD)|base.B2i32(iZ == pD) != 0 {
		goto mh
	}
mi:
	Fr = m.G1
	if Fr == 0 {
		goto mj
	}
	e4 = e3
mk:
	Fs = m.G1
	if Fs == 0 {
		goto ml
	}
	i0 = iY
mm:
	Fu = m.G1
	if base.B2i32(Fu == 0)|base.B2i32(iZ == 1) != 0 {
		goto mn
	}
	pG = e4
mo:
	Fx = m.G1
	if Fx == 0 {
		goto mp
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	FH = m.G1
	if FH == 1 {
		f = ak
		g = ag
		h = iV
		i = ai
		j = bM
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 38
		goto a
	}
	i2 = pK
	goto en
mb:
	E9 = m.G2
	Fa = m.G2
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)))
	*(*int32)(unsafe.Add(a, uint32(E9))) = Fb - 12
	Fc = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(Fc)))
	Fd = *(*int32)(unsafe.Add(a, uint32(iW)))
	Fe = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	Ff = *(*int32)(unsafe.Add(a, uint32(iW)+8))
	iX = Fd
	c7 = Fe
	iY = Ff
	goto mc
al:
	Fy = m.G2
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)))
	*(*int32)(unsafe.Add(a, uint32(Fz))) = pJ
	FA = m.G2
	FB = m.G2
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	*(*int32)(unsafe.Add(a, uint32(FA))) = FC + 4
	FD = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(FD)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = pH
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(i1)+8)) = pI
	FE = m.G2
	FF = m.G2
	FG = *(*int32)(unsafe.Add(a, uint32(FF)))
	*(*int32)(unsafe.Add(a, uint32(FE))) = FG + 12
	pK = 0
	goto ak
md:
	Fh = m.G2
	Fi = m.G2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = Fj - 4
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)))
	iZ = Fm
	goto me
mf:
	if c7 != 0 {
		e4 = iX
		goto mk
	}
	Fo = *(*int32)(unsafe.Add(a, _consts[30]))
	e3 = Fo
	goto mg
mh:
	pE = 0
	m.StepsLeft = b - 1
	Fn3887(m, e3, 16844581, pE)
	a = m.M
	b = m.StepsLeft
	Fq = m.G1
	if Fq == 1 {
		pH = e3
		pI = iY
		pJ = pE
		goto al
	}
	goto mi
mj:
	base.Wasm_trap_unreachable()
	for {
	}
ml:
	m.StepsLeft = b - 1
	Ft = Fn9743(m, c7)
	a = m.M
	b = m.StepsLeft
	i0 = Ft
	goto mm
mn:
	m.StepsLeft = b - 1
	Fv = Fn7455(m, e4, c7, i0)
	a = m.M
	b = m.StepsLeft
	pF = 1
	Fw = m.G1
	if Fw == pF {
		pH = e4
		pI = i0
		pJ = pF
		goto al
	}
	pG = Fv
	goto mo
mp:
	pK = pG
	goto ak
ep:
	aX = bM
	goto eq
er:
	if aX != 0 {
		fe = e5
		goto eE
	}
	e6 = base.B2i32(d == 2)
	goto es
et:
	if e6 != 0 {
		ji = e6
		goto ez
	}
	c8 = 0
	FM = m.G0
	i3 = FM - 16
	if d == c8 {
		goto v
	}
	if d&3 != 0 {
		goto v
	}
	FN = *(*int32)(unsafe.Add(a, uint32(d)))
	if FN&31 != 20 {
		goto v
	}
	FO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	i8 = FO
am:
	e9 = i8
	goto eu
v:
	if 44799 < uint32(d) {
		goto mq
	}
	pL = 8
mr:
	e7 = int32(uint32(d) >> (uint(pL) % 32))
	if e7 == 0 {
		i7 = c8
		goto an
	}
	FP = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(FP) <= uint32(e7) {
		i7 = c8
		goto an
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(i3)+12)) = i4
	pM = i4 + 20
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(i4+16))))
	if FQ&1 == 0 {
		goto ms
	}
	i5 = pM
mt:
	pN = int32(uint32(e7) >> 9)
	FS = *(*int32)(unsafe.Add(a, uint32(i5)))
	if uint32(FS) <= uint32(pN) {
		e8 = c8
		goto ao
	}
	FT = *(*int32)(unsafe.Add(a, uint32(i5+4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(FT+pN<<2)))
	if i6 == 0 {
		e8 = c8
		goto ao
	}
	pO = i6 + 20
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(i6+16))))
	if FU&1 != 0 {
		goto mu
	}
	FV = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = FV
mv:
	e8 = pP + e7&511<<3 + 8
ao:
	*(*int32)(unsafe.Add(a, uint32(i3)+8)) = i3 + 12
	if e8 == 0 {
		goto mw
	}
	FW = *(*int32)(unsafe.Add(a, uint32(e8+4)))
	i7 = FW
an:
	i8 = i7
	goto am
mq:
	pL = 12
	goto mr
ms:
	FR = *(*int32)(unsafe.Add(a, uint32(pM)))
	i5 = FR
	goto mt
mu:
	pP = pO
	goto mv
mw:
	i8 = 0
	goto am
ev:
	i9 = 0
	FY = m.G1
	if FY == 2 {
		goto mx
	}
	jb = c
	aY = e9
	pQ = i9
my:
	F6 = m.G1
	if F6 == 2 {
		goto mz
	}
	jc = i9
mA:
	Gd = m.G1
	if Gd == 0 {
		goto mB
	}
	pR = i9
	fa = pQ
mC:
	Gf = m.G1
	if Gf == 0 {
		goto mD
	}
mE:
	Gh = m.G1
	pS = 0
	if base.B2i32(Gh == pS)|base.B2i32(jc == pS) != 0 {
		goto mF
	}
	je = aY
mG:
	Gk = m.G1
	if Gk == 0 {
		goto mH
	}
mI:
	fb = je
mJ:
	Gl = m.G1
	if base.B2i32(Gl == 0)|base.B2i32(jc == 1) != 0 {
		goto mK
	}
	pU = fb
mL:
	Go = m.G1
	if Go == 0 {
		goto mM
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Gy = m.G1
	if Gy == 1 {
		f = ak
		g = ag
		h = e9
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 39
		goto a
	}
	jg = pX
	goto ew
mx:
	FZ = m.G2
	F0 = m.G2
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = F1 - 12
	F2 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(F2)))
	F3 = *(*int32)(unsafe.Add(a, uint32(ja)))
	F4 = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	F5 = *(*int32)(unsafe.Add(a, uint32(ja)+8))
	jb = F3
	aY = F4
	pQ = F5
	goto my
aq:
	Gp = m.G2
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	*(*int32)(unsafe.Add(a, uint32(Gq))) = pW
	Gr = m.G2
	Gs = m.G2
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	*(*int32)(unsafe.Add(a, uint32(Gr))) = Gt + 4
	Gu = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(Gu)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jb
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(jf)+8)) = fa
	Gv = m.G2
	Gw = m.G2
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)))
	*(*int32)(unsafe.Add(a, uint32(Gv))) = Gx + 12
	pX = 0
	goto ap
mz:
	F7 = m.G2
	F8 = m.G2
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
	*(*int32)(unsafe.Add(a, uint32(F7))) = F9 - 4
	Ga = m.G2
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)))
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	jc = Gc
	goto mA
mB:
	Ge = m.G0
	jd = Ge - 16
	m.G0 = jd
	*(*int32)(unsafe.Add(a, uint32(jd)+12)) = aY
	pR = base.B2i32(aY == 0)
	fa = jd
	goto mC
mD:
	if pR != 0 {
		goto ar
	}
	if aY&3 != 0 {
		goto ar
	}
	Gg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if Gg&31 == 5 {
		fb = aY
		goto mJ
	}
ar:
	goto mE
mF:
	m.StepsLeft = b - 1
	Gi = Fn5985(m, aY, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	Gj = m.G1
	if Gj == 1 {
		pV = aY
		pW = 0
		goto aq
	}
	je = Gi
	goto mG
mH:
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = je
	goto mI
mK:
	m.StepsLeft = b - 1
	Gm = Fn7523(m, jb, fb)
	a = m.M
	b = m.StepsLeft
	pT = 1
	Gn = m.G1
	if Gn == pT {
		pV = fb
		pW = pT
		goto aq
	}
	pU = Gm
	goto mL
mM:
	m.G0 = fa + 16
	pX = pU
	goto ap
ex:
	m.StepsLeft = b - 1
	GA = Fn7455(m, c, 16954381, 4)
	a = m.M
	b = m.StepsLeft
	GB = m.G1
	if GB == 1 {
		f = ak
		g = ag
		h = jg
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 40
		goto a
	}
	jh = GA
	goto ey
eA:
	pY = 0
	GE = m.G1
	if GE == 2 {
		goto mN
	}
	jk = c
	c9 = 16911038
	jl = pY
mO:
	GM = m.G1
	if GM == 2 {
		goto mP
	}
	jm = pY
mQ:
	GT = m.G1
	if GT == 0 {
		goto mR
	}
	fc = jk
mS:
	GV = m.G1
	pZ = 0
	if base.B2i32(GV == pZ)|base.B2i32(jm == pZ) != 0 {
		goto mT
	}
mU:
	GX = m.G1
	if GX == 0 {
		goto mV
	}
	fd = fc
mW:
	GY = m.G1
	if GY == 0 {
		goto mX
	}
	jn = jl
mY:
	G3 = m.G1
	if base.B2i32(G3 == 0)|base.B2i32(jm == 1) != 0 {
		goto mZ
	}
	p2 = fd
m0:
	G6 = m.G1
	if G6 == 0 {
		goto m1
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Hg = m.G1
	if Hg == 1 {
		f = ak
		g = ag
		h = ji
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 41
		goto a
	}
	jp = p6
	goto eB
mN:
	GF = m.G2
	GG = m.G2
	GH = *(*int32)(unsafe.Add(a, uint32(GG)))
	*(*int32)(unsafe.Add(a, uint32(GF))) = GH - 12
	GI = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(GI)))
	GJ = *(*int32)(unsafe.Add(a, uint32(jj)))
	GK = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	GL = *(*int32)(unsafe.Add(a, uint32(jj)+8))
	jk = GJ
	c9 = GK
	jl = GL
	goto mO
at:
	G7 = m.G2
	G8 = *(*int32)(unsafe.Add(a, uint32(G7)))
	*(*int32)(unsafe.Add(a, uint32(G8))) = p5
	G9 = m.G2
	Ha = m.G2
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)))
	*(*int32)(unsafe.Add(a, uint32(G9))) = Hb + 4
	Hc = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(Hc)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = p3
	*(*int32)(unsafe.Add(a, uint32(jo)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(jo)+8)) = p4
	Hd = m.G2
	He = m.G2
	Hf = *(*int32)(unsafe.Add(a, uint32(He)))
	*(*int32)(unsafe.Add(a, uint32(Hd))) = Hf + 12
	p6 = 0
	goto as
mP:
	GN = m.G2
	GO = m.G2
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	*(*int32)(unsafe.Add(a, uint32(GN))) = GP - 4
	GQ = m.G2
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)))
	GS = *(*int32)(unsafe.Add(a, uint32(GR)))
	jm = GS
	goto mQ
mR:
	if c9 != 0 {
		fd = jk
		goto mW
	}
	GU = *(*int32)(unsafe.Add(a, _consts[30]))
	fc = GU
	goto mS
mT:
	p0 = 0
	m.StepsLeft = b - 1
	Fn3887(m, fc, 16844581, p0)
	a = m.M
	b = m.StepsLeft
	GW = m.G1
	if GW == 1 {
		p3 = fc
		p4 = jl
		p5 = p0
		goto at
	}
	goto mU
mV:
	base.Wasm_trap_unreachable()
	for {
	}
mX:
	m.StepsLeft = b - 1
	GZ = Fn9743(m, c9)
	a = m.M
	b = m.StepsLeft
	jn = GZ
	goto mY
mZ:
	m.StepsLeft = b - 1
	G4 = Fn7455(m, fd, c9, jn)
	a = m.M
	b = m.StepsLeft
	p1 = 1
	G5 = m.G1
	if G5 == p1 {
		p3 = fd
		p4 = jn
		p5 = p1
		goto at
	}
	p2 = G4
	goto m0
m1:
	p6 = p2
	goto as
eC:
	m.StepsLeft = b - 1
	Hi = Fn7455(m, c, 16954381, 4)
	a = m.M
	b = m.StepsLeft
	Hj = m.G1
	if Hj == 1 {
		f = ak
		g = ag
		h = jp
		i = ai
		j = aX
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 42
		goto a
	}
	jq = Hi
	goto eD
eF:
	b4 = aX
	goto eG
eH:
	if b4 != 0 {
		fl = fe
		goto eQ
	}
	ff = base.B2i32(d == 2)
	goto eI
eJ:
	if ff != 0 {
		jE = ff
		goto eN
	}
	da = 0
	Ho = m.G0
	jr = Ho - 16
	if d == da {
		goto w
	}
	if d&3 != 0 {
		goto w
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(d)))
	if Hp&31 != 20 {
		goto w
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	jw = Hq
au:
	fi = jw
	goto eK
w:
	if 44799 < uint32(d) {
		goto m2
	}
	p7 = 8
m3:
	fg = int32(uint32(d) >> (uint(p7) % 32))
	if fg == 0 {
		jv = da
		goto av
	}
	Hr = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(Hr) <= uint32(fg) {
		jv = da
		goto av
	}
	js = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(jr)+12)) = js
	p8 = js + 20
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(js+16))))
	if Hs&1 == 0 {
		goto m4
	}
	jt = p8
m5:
	p9 = int32(uint32(fg) >> 9)
	Hu = *(*int32)(unsafe.Add(a, uint32(jt)))
	if uint32(Hu) <= uint32(p9) {
		fh = da
		goto aw
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(jt+4)))
	ju = *(*int32)(unsafe.Add(a, uint32(Hv+p9<<2)))
	if ju == 0 {
		fh = da
		goto aw
	}
	qa = ju + 20
	Hw = int32(*(*uint8)(unsafe.Add(a, uint32(ju+16))))
	if Hw&1 != 0 {
		goto m6
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = Hx
m7:
	fh = qb + fg&511<<3 + 8
aw:
	*(*int32)(unsafe.Add(a, uint32(jr)+8)) = jr + 12
	if fh == 0 {
		goto m8
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(fh+4)))
	jv = Hy
av:
	jw = jv
	goto au
m2:
	p7 = 12
	goto m3
m4:
	Ht = *(*int32)(unsafe.Add(a, uint32(p8)))
	jt = Ht
	goto m5
m6:
	qb = qa
	goto m7
m8:
	jw = 0
	goto au
eL:
	jx = 0
	HA = m.G1
	if HA == 2 {
		goto m9
	}
	jz = c
	aZ = fi
	qc = jx
na:
	HI = m.G1
	if HI == 2 {
		goto nb
	}
	jA = jx
nc:
	HP = m.G1
	if HP == 0 {
		goto nd
	}
	qd = jx
	fj = qc
ne:
	HR = m.G1
	if HR == 0 {
		goto nf
	}
ng:
	HT = m.G1
	qe = 0
	if base.B2i32(HT == qe)|base.B2i32(jA == qe) != 0 {
		goto nh
	}
	jC = aZ
ni:
	HW = m.G1
	if HW == 0 {
		goto nj
	}
nk:
	fk = jC
nl:
	HX = m.G1
	if base.B2i32(HX == 0)|base.B2i32(jA == 1) != 0 {
		goto nm
	}
	qg = fk
nn:
	H0 = m.G1
	if H0 == 0 {
		goto no
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Ia = m.G1
	if Ia == 1 {
		f = ak
		g = ag
		h = fi
		i = ai
		j = b4
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 43
		goto a
	}
	qk = qj
	goto eM
m9:
	HB = m.G2
	HC = m.G2
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	*(*int32)(unsafe.Add(a, uint32(HB))) = HD - 12
	HE = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(HE)))
	HF = *(*int32)(unsafe.Add(a, uint32(jy)))
	HG = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	HH = *(*int32)(unsafe.Add(a, uint32(jy)+8))
	jz = HF
	aZ = HG
	qc = HH
	goto na
ay:
	H1 = m.G2
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)))
	*(*int32)(unsafe.Add(a, uint32(H2))) = qi
	H3 = m.G2
	H4 = m.G2
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)))
	*(*int32)(unsafe.Add(a, uint32(H3))) = H5 + 4
	H6 = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(H6)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jz
	*(*int32)(unsafe.Add(a, uint32(jD)+4)) = qh
	*(*int32)(unsafe.Add(a, uint32(jD)+8)) = fj
	H7 = m.G2
	H8 = m.G2
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	*(*int32)(unsafe.Add(a, uint32(H7))) = H9 + 12
	qj = 0
	goto ax
nb:
	HJ = m.G2
	HK = m.G2
	HL = *(*int32)(unsafe.Add(a, uint32(HK)))
	*(*int32)(unsafe.Add(a, uint32(HJ))) = HL - 4
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	jA = HO
	goto nc
nd:
	HQ = m.G0
	jB = HQ - 16
	m.G0 = jB
	*(*int32)(unsafe.Add(a, uint32(jB)+12)) = aZ
	qd = base.B2i32(aZ == 0)
	fj = jB
	goto ne
nf:
	if qd != 0 {
		goto az
	}
	if aZ&3 != 0 {
		goto az
	}
	HS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if HS&31 == 5 {
		fk = aZ
		goto nl
	}
az:
	goto ng
nh:
	m.StepsLeft = b - 1
	HU = Fn5985(m, aZ, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	HV = m.G1
	if HV == 1 {
		qh = aZ
		qi = 0
		goto ay
	}
	jC = HU
	goto ni
nj:
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = jC
	goto nk
nm:
	m.StepsLeft = b - 1
	HY = Fn7523(m, jz, fk)
	a = m.M
	b = m.StepsLeft
	qf = 1
	HZ = m.G1
	if HZ == qf {
		qh = fk
		qi = qf
		goto ay
	}
	qg = HY
	goto nn
no:
	m.G0 = fj + 16
	qj = qg
	goto ax
eO:
	ql = 1
	m.StepsLeft = b - 1
	Ic = Fn7455(m, c, 16942521, ql)
	a = m.M
	b = m.StepsLeft
	Id = m.G1
	if Id == ql {
		f = ak
		g = ag
		h = jE
		i = ai
		j = b4
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 44
		goto a
	}
	jF = Ic
	goto eP
eR:
	b5 = b4
	goto eS
eT:
	if b5 != 0 {
		dc = fl
		goto e2
	}
	fm = base.B2i32(d == 2)
	goto eU
eV:
	if fm != 0 {
		jT = fm
		goto eZ
	}
	db = 0
	Ii = m.G0
	jG = Ii - 16
	if d == db {
		goto x
	}
	if d&3 != 0 {
		goto x
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if Ij&31 != 20 {
		goto x
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(d+16)))
	jL = Ik
aA:
	fp = jL
	goto eW
x:
	if 44799 < uint32(d) {
		goto np
	}
	qm = 8
nq:
	fn = int32(uint32(d) >> (uint(qm) % 32))
	if fn == 0 {
		jK = db
		goto aB
	}
	Il = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(Il) <= uint32(fn) {
		jK = db
		goto aB
	}
	jH = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(jG)+12)) = jH
	qn = jH + 20
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(jH+16))))
	if Im&1 == 0 {
		goto nr
	}
	jI = qn
ns:
	qo = int32(uint32(fn) >> 9)
	Io = *(*int32)(unsafe.Add(a, uint32(jI)))
	if uint32(Io) <= uint32(qo) {
		fo = db
		goto aC
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(jI+4)))
	jJ = *(*int32)(unsafe.Add(a, uint32(Ip+qo<<2)))
	if jJ == 0 {
		fo = db
		goto aC
	}
	qp = jJ + 20
	Iq = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+16))))
	if Iq&1 != 0 {
		goto nt
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(qp)))
	qq = Ir
nu:
	fo = qq + fn&511<<3 + 8
aC:
	*(*int32)(unsafe.Add(a, uint32(jG)+8)) = jG + 12
	if fo == 0 {
		goto nv
	}
	Is = *(*int32)(unsafe.Add(a, uint32(fo+4)))
	jK = Is
aB:
	jL = jK
	goto aA
np:
	qm = 12
	goto nq
nr:
	In = *(*int32)(unsafe.Add(a, uint32(qn)))
	jI = In
	goto ns
nt:
	qq = qp
	goto nu
nv:
	jL = 0
	goto aA
eX:
	jM = 0
	Iu = m.G1
	if Iu == 2 {
		goto nw
	}
	jO = c
	a0 = fp
	qr = jM
nx:
	IC = m.G1
	if IC == 2 {
		goto ny
	}
	jP = jM
nz:
	IJ = m.G1
	if IJ == 0 {
		goto nA
	}
	qs = jM
	fq = qr
nB:
	IL = m.G1
	if IL == 0 {
		goto nC
	}
nD:
	IN = m.G1
	qt = 0
	if base.B2i32(IN == qt)|base.B2i32(jP == qt) != 0 {
		goto nE
	}
	jR = a0
nF:
	IQ = m.G1
	if IQ == 0 {
		goto nG
	}
nH:
	fr = jR
nI:
	IR = m.G1
	if base.B2i32(IR == 0)|base.B2i32(jP == 1) != 0 {
		goto nJ
	}
	qv = fr
nK:
	IU = m.G1
	if IU == 0 {
		goto nL
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	I4 = m.G1
	if I4 == 1 {
		f = ak
		g = ag
		h = fp
		i = ai
		j = b5
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 45
		goto a
	}
	qz = qy
	goto eY
nw:
	Iv = m.G2
	Iw = m.G2
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)))
	*(*int32)(unsafe.Add(a, uint32(Iv))) = Ix - 12
	Iy = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(Iy)))
	Iz = *(*int32)(unsafe.Add(a, uint32(jN)))
	IA = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	IB = *(*int32)(unsafe.Add(a, uint32(jN)+8))
	jO = Iz
	a0 = IA
	qr = IB
	goto nx
aE:
	IV = m.G2
	IW = *(*int32)(unsafe.Add(a, uint32(IV)))
	*(*int32)(unsafe.Add(a, uint32(IW))) = qx
	IX = m.G2
	IY = m.G2
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)))
	*(*int32)(unsafe.Add(a, uint32(IX))) = IZ + 4
	I0 = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(I0)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jO
	*(*int32)(unsafe.Add(a, uint32(jS)+4)) = qw
	*(*int32)(unsafe.Add(a, uint32(jS)+8)) = fq
	I1 = m.G2
	I2 = m.G2
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)))
	*(*int32)(unsafe.Add(a, uint32(I1))) = I3 + 12
	qy = 0
	goto aD
ny:
	ID = m.G2
	IE = m.G2
	IF = *(*int32)(unsafe.Add(a, uint32(IE)))
	*(*int32)(unsafe.Add(a, uint32(ID))) = IF - 4
	IG = m.G2
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	II = *(*int32)(unsafe.Add(a, uint32(IH)))
	jP = II
	goto nz
nA:
	IK = m.G0
	jQ = IK - 16
	m.G0 = jQ
	*(*int32)(unsafe.Add(a, uint32(jQ)+12)) = a0
	qs = base.B2i32(a0 == 0)
	fq = jQ
	goto nB
nC:
	if qs != 0 {
		goto aF
	}
	if a0&3 != 0 {
		goto aF
	}
	IM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if IM&31 == 5 {
		fr = a0
		goto nI
	}
aF:
	goto nD
nE:
	m.StepsLeft = b - 1
	IO = Fn5985(m, a0, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	IP = m.G1
	if IP == 1 {
		qw = a0
		qx = 0
		goto aE
	}
	jR = IO
	goto nF
nG:
	*(*int32)(unsafe.Add(a, uint32(fq)+12)) = jR
	goto nH
nJ:
	m.StepsLeft = b - 1
	IS = Fn7523(m, jO, fr)
	a = m.M
	b = m.StepsLeft
	qu = 1
	IT = m.G1
	if IT == qu {
		qw = fr
		qx = qu
		goto aE
	}
	qv = IS
	goto nK
nL:
	m.G0 = fq + 16
	qy = qv
	goto aD
e0:
	m.StepsLeft = b - 1
	I6 = Fn7455(m, c, 16954401, 5)
	a = m.M
	b = m.StepsLeft
	I7 = m.G1
	if I7 == 1 {
		f = ak
		g = ag
		h = jT
		i = ai
		j = b5
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 46
		goto a
	}
	jU = I6
	goto e1
e3:
	dd = b5
	goto e4
e5:
	qA = I9
	goto e6
e7:
	Jb = m.G1
	if base.B2i32(Jb == 0)|base.B2i32(e == 47) != 0 {
		goto nM
	}
	qK = dc
nN:
	JM = m.G1
	if JM == 0 {
		goto nO
	}
	fw = qK
	fx = dd
nP:
	JZ = m.G1
	if base.B2i32(JZ == 0)|base.B2i32(e == 48) != 0 {
		goto nQ
	}
	kg = fw
nR:
	KB = m.G1
	if KB == 0 {
		av = kg
		aw = fx
		goto b
	}
	fA = kg
	qY = fx
	goto e8
nM:
	qB = 0
	Jc = m.G1
	if Jc == 2 {
		goto nS
	}
	jW = c
	de = aa
	jX = qB
nT:
	Jk = m.G1
	if Jk == 2 {
		goto nU
	}
	jY = qB
nV:
	Jr = m.G1
	if Jr == 0 {
		goto nW
	}
	fs = jW
nX:
	Jt = m.G1
	qC = 0
	if base.B2i32(Jt == qC)|base.B2i32(jY == qC) != 0 {
		goto nY
	}
nZ:
	Jv = m.G1
	if Jv == 0 {
		goto n0
	}
	ft = fs
n1:
	Jw = m.G1
	if Jw == 0 {
		goto n2
	}
	jZ = jX
n3:
	Jy = m.G1
	if base.B2i32(Jy == 0)|base.B2i32(jY == 1) != 0 {
		goto n4
	}
	qF = ft
n5:
	JB = m.G1
	if JB == 0 {
		goto n6
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	JL = m.G1
	if JL == 1 {
		f = ak
		g = ag
		h = dc
		i = ai
		j = dd
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 47
		goto a
	}
	qK = qJ
	goto nN
nS:
	Jd = m.G2
	Je = m.G2
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)))
	*(*int32)(unsafe.Add(a, uint32(Jd))) = Jf - 12
	Jg = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(Jg)))
	Jh = *(*int32)(unsafe.Add(a, uint32(jV)))
	Ji = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	Jj = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	jW = Jh
	de = Ji
	jX = Jj
	goto nT
aH:
	JC = m.G2
	JD = *(*int32)(unsafe.Add(a, uint32(JC)))
	*(*int32)(unsafe.Add(a, uint32(JD))) = qI
	JE = m.G2
	JF = m.G2
	JG = *(*int32)(unsafe.Add(a, uint32(JF)))
	*(*int32)(unsafe.Add(a, uint32(JE))) = JG + 4
	JH = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(JH)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = qG
	*(*int32)(unsafe.Add(a, uint32(j0)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(j0)+8)) = qH
	JI = m.G2
	JJ = m.G2
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)))
	*(*int32)(unsafe.Add(a, uint32(JI))) = JK + 12
	qJ = 0
	goto aG
nU:
	Jl = m.G2
	Jm = m.G2
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)))
	*(*int32)(unsafe.Add(a, uint32(Jl))) = Jn - 4
	Jo = m.G2
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)))
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)))
	jY = Jq
	goto nV
nW:
	if de != 0 {
		ft = jW
		goto n1
	}
	Js = *(*int32)(unsafe.Add(a, _consts[30]))
	fs = Js
	goto nX
nY:
	qD = 0
	m.StepsLeft = b - 1
	Fn3887(m, fs, 16844581, qD)
	a = m.M
	b = m.StepsLeft
	Ju = m.G1
	if Ju == 1 {
		qG = fs
		qH = jX
		qI = qD
		goto aH
	}
	goto nZ
n0:
	base.Wasm_trap_unreachable()
	for {
	}
n2:
	m.StepsLeft = b - 1
	Jx = Fn9743(m, de)
	a = m.M
	b = m.StepsLeft
	jZ = Jx
	goto n3
n4:
	m.StepsLeft = b - 1
	Jz = Fn7455(m, ft, de, jZ)
	a = m.M
	b = m.StepsLeft
	qE = 1
	JA = m.G1
	if JA == qE {
		qG = ft
		qH = jZ
		qI = qE
		goto aH
	}
	qF = Jz
	goto n5
n6:
	qJ = qF
	goto aG
nO:
	m.StepsLeft = b - 1
	j1 = Fn7835(m, 42)
	a = m.M
	b = m.StepsLeft
	j2 = base.B2i32(d == 2)
	if d == 2 {
		av = j1
		aw = j2
		goto b
	}
	JN = base.B2i32(j1 == d)
	if j1 == d {
		av = JN
		aw = j2
		goto b
	}
	df = 0
	JO = m.G0
	j3 = JO - 16
	if d == df {
		goto y
	}
	if d&3 != 0 {
		goto y
	}
	JP = *(*int32)(unsafe.Add(a, uint32(d)))
	if JP&31 != 20 {
		goto y
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j8 = JQ
aI:
	fw = j8
	fx = j2
	goto nP
y:
	if 44799 < uint32(d) {
		goto n7
	}
	qL = 8
n8:
	fu = int32(uint32(d) >> (uint(qL) % 32))
	if fu == 0 {
		j7 = df
		goto aJ
	}
	JR = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(JR) <= uint32(fu) {
		j7 = df
		goto aJ
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(j3)+12)) = j4
	qM = j4 + 20
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(j4+16))))
	if JS&1 == 0 {
		goto n9
	}
	j5 = qM
oa:
	qN = int32(uint32(fu) >> 9)
	JU = *(*int32)(unsafe.Add(a, uint32(j5)))
	if uint32(JU) <= uint32(qN) {
		fv = df
		goto aK
	}
	JV = *(*int32)(unsafe.Add(a, uint32(j5+4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(JV+qN<<2)))
	if j6 == 0 {
		fv = df
		goto aK
	}
	qO = j6 + 20
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(j6+16))))
	if JW&1 != 0 {
		goto ob
	}
	JX = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = JX
oc:
	fv = qP + fu&511<<3 + 8
aK:
	*(*int32)(unsafe.Add(a, uint32(j3)+8)) = j3 + 12
	if fv == 0 {
		goto od
	}
	JY = *(*int32)(unsafe.Add(a, uint32(fv+4)))
	j7 = JY
aJ:
	j8 = j7
	goto aI
n7:
	qL = 12
	goto n8
n9:
	JT = *(*int32)(unsafe.Add(a, uint32(qM)))
	j5 = JT
	goto oa
ob:
	qP = qO
	goto oc
od:
	j8 = 0
	goto aI
nQ:
	j9 = 0
	J0 = m.G1
	if J0 == 2 {
		goto oe
	}
	kb = c
	a1 = fw
	qQ = j9
of:
	J8 = m.G1
	if J8 == 2 {
		goto og
	}
	kc = j9
oh:
	Kf = m.G1
	if Kf == 0 {
		goto oi
	}
	qR = j9
	fy = qQ
oj:
	Kh = m.G1
	if Kh == 0 {
		goto ok
	}
ol:
	Kj = m.G1
	qS = 0
	if base.B2i32(Kj == qS)|base.B2i32(kc == qS) != 0 {
		goto om
	}
	ke = a1
on:
	Km = m.G1
	if Km == 0 {
		goto oo
	}
op:
	fz = ke
oq:
	Kn = m.G1
	if base.B2i32(Kn == 0)|base.B2i32(kc == 1) != 0 {
		goto or
	}
	qU = fz
os:
	Kq = m.G1
	if Kq == 0 {
		goto ot
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	KA = m.G1
	if KA == 1 {
		f = ak
		g = ag
		h = fw
		i = ai
		j = fx
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 48
		goto a
	}
	kg = qX
	goto nR
oe:
	J1 = m.G2
	J2 = m.G2
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)))
	*(*int32)(unsafe.Add(a, uint32(J1))) = J3 - 12
	J4 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(J4)))
	J5 = *(*int32)(unsafe.Add(a, uint32(ka)))
	J6 = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	J7 = *(*int32)(unsafe.Add(a, uint32(ka)+8))
	kb = J5
	a1 = J6
	qQ = J7
	goto of
aM:
	Kr = m.G2
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)))
	*(*int32)(unsafe.Add(a, uint32(Ks))) = qW
	Kt = m.G2
	Ku = m.G2
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	*(*int32)(unsafe.Add(a, uint32(Kt))) = Kv + 4
	Kw = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(Kw)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kb
	*(*int32)(unsafe.Add(a, uint32(kf)+4)) = qV
	*(*int32)(unsafe.Add(a, uint32(kf)+8)) = fy
	Kx = m.G2
	Ky = m.G2
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)))
	*(*int32)(unsafe.Add(a, uint32(Kx))) = Kz + 12
	qX = 0
	goto aL
og:
	J9 = m.G2
	Ka = m.G2
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)))
	*(*int32)(unsafe.Add(a, uint32(J9))) = Kb - 4
	Kc = m.G2
	Kd = *(*int32)(unsafe.Add(a, uint32(Kc)))
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	kc = Ke
	goto oh
oi:
	Kg = m.G0
	kd = Kg - 16
	m.G0 = kd
	*(*int32)(unsafe.Add(a, uint32(kd)+12)) = a1
	qR = base.B2i32(a1 == 0)
	fy = kd
	goto oj
ok:
	if qR != 0 {
		goto aN
	}
	if a1&3 != 0 {
		goto aN
	}
	Ki = *(*int32)(unsafe.Add(a, uint32(a1)))
	if Ki&31 == 5 {
		fz = a1
		goto oq
	}
aN:
	goto ol
om:
	m.StepsLeft = b - 1
	Kk = Fn5985(m, a1, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	Kl = m.G1
	if Kl == 1 {
		qV = a1
		qW = 0
		goto aM
	}
	ke = Kk
	goto on
oo:
	*(*int32)(unsafe.Add(a, uint32(fy)+12)) = ke
	goto op
or:
	m.StepsLeft = b - 1
	Ko = Fn7523(m, kb, fz)
	a = m.M
	b = m.StepsLeft
	qT = 1
	Kp = m.G1
	if Kp == qT {
		qV = fz
		qW = qT
		goto aM
	}
	qU = Ko
	goto os
ot:
	m.G0 = fy + 16
	qX = qU
	goto aL
e9:
	b6 = qY
	goto fa
fb:
	if b6 != 0 {
		fG = fA
		re = b6
		goto fq
	}
	m.StepsLeft = b - 1
	KE = Fn7835(m, 134)
	a = m.M
	b = m.StepsLeft
	dg = base.B2i32(KE == d)
	goto fc
fd:
	qZ = KF
	goto fe
ff:
	KG = m.G1
	if base.B2i32(KG == 0)|base.B2i32(e == 49) != 0 {
		goto ou
	}
	dh = dg
ov:
	KJ = m.G1
	if KJ == 0 {
		goto ow
	}
	dj = b6
ox:
	KW = m.G1
	if base.B2i32(KW == 0)|base.B2i32(e == 50) != 0 {
		goto oy
	}
	ku = dh
oz:
	Ly = m.G1
	if Ly == 0 {
		av = ku
		aw = dj
		goto b
	}
	rd = ku
	b7 = dj
	goto fg
ou:
	m.StepsLeft = b - 1
	KH = Fn7455(m, c, 16955461, 2)
	a = m.M
	b = m.StepsLeft
	KI = m.G1
	if KI == 1 {
		f = ak
		g = ag
		h = dg
		i = ai
		j = b6
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 49
		goto a
	}
	dh = KH
	goto ov
ow:
	KK = base.B2i32(d == 2)
	if d == 2 {
		av = dh
		aw = KK
		goto b
	}
	di = 0
	KL = m.G0
	kh = KL - 16
	if d == di {
		goto z
	}
	if d&3 != 0 {
		goto z
	}
	KM = *(*int32)(unsafe.Add(a, uint32(d)))
	if KM&31 != 20 {
		goto z
	}
	KN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	km = KN
aO:
	dj = km
	goto ox
z:
	if 44799 < uint32(d) {
		goto oA
	}
	q0 = 8
oB:
	fB = int32(uint32(d) >> (uint(q0) % 32))
	if fB == 0 {
		kl = di
		goto aP
	}
	KO = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(KO) <= uint32(fB) {
		kl = di
		goto aP
	}
	ki = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(kh)+12)) = ki
	q1 = ki + 20
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(ki+16))))
	if KP&1 == 0 {
		goto oC
	}
	kj = q1
oD:
	q2 = int32(uint32(fB) >> 9)
	KR = *(*int32)(unsafe.Add(a, uint32(kj)))
	if uint32(KR) <= uint32(q2) {
		fC = di
		goto aQ
	}
	KS = *(*int32)(unsafe.Add(a, uint32(kj+4)))
	kk = *(*int32)(unsafe.Add(a, uint32(KS+q2<<2)))
	if kk == 0 {
		fC = di
		goto aQ
	}
	q3 = kk + 20
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(kk+16))))
	if KT&1 != 0 {
		goto oE
	}
	KU = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = KU
oF:
	fC = q4 + fB&511<<3 + 8
aQ:
	*(*int32)(unsafe.Add(a, uint32(kh)+8)) = kh + 12
	if fC == 0 {
		goto oG
	}
	KV = *(*int32)(unsafe.Add(a, uint32(fC+4)))
	kl = KV
aP:
	km = kl
	goto aO
oA:
	q0 = 12
	goto oB
oC:
	KQ = *(*int32)(unsafe.Add(a, uint32(q1)))
	kj = KQ
	goto oD
oE:
	q4 = q3
	goto oF
oG:
	km = 0
	goto aO
oy:
	kn = 0
	KX = m.G1
	if KX == 2 {
		goto oH
	}
	kp = dh
	a2 = dj
	q5 = kn
oI:
	K5 = m.G1
	if K5 == 2 {
		goto oJ
	}
	kq = kn
oK:
	Lc = m.G1
	if Lc == 0 {
		goto oL
	}
	q6 = kn
	fD = q5
oM:
	Le = m.G1
	if Le == 0 {
		goto oN
	}
oO:
	Lg = m.G1
	q7 = 0
	if base.B2i32(Lg == q7)|base.B2i32(kq == q7) != 0 {
		goto oP
	}
	ks = a2
oQ:
	Lj = m.G1
	if Lj == 0 {
		goto oR
	}
oS:
	fE = ks
oT:
	Lk = m.G1
	if base.B2i32(Lk == 0)|base.B2i32(kq == 1) != 0 {
		goto oU
	}
	q9 = fE
oV:
	Ln = m.G1
	if Ln == 0 {
		goto oW
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Lx = m.G1
	if Lx == 1 {
		f = ak
		g = ag
		h = dh
		i = ai
		j = dj
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 50
		goto a
	}
	ku = rc
	goto oz
oH:
	KY = m.G2
	KZ = m.G2
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	*(*int32)(unsafe.Add(a, uint32(KY))) = K0 - 12
	K1 = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(K1)))
	K2 = *(*int32)(unsafe.Add(a, uint32(ko)))
	K3 = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	K4 = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	kp = K2
	a2 = K3
	q5 = K4
	goto oI
aS:
	Lo = m.G2
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)))
	*(*int32)(unsafe.Add(a, uint32(Lp))) = rb
	Lq = m.G2
	Lr = m.G2
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)))
	*(*int32)(unsafe.Add(a, uint32(Lq))) = Ls + 4
	Lt = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(Lt)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kp
	*(*int32)(unsafe.Add(a, uint32(kt)+4)) = ra
	*(*int32)(unsafe.Add(a, uint32(kt)+8)) = fD
	Lu = m.G2
	Lv = m.G2
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)))
	*(*int32)(unsafe.Add(a, uint32(Lu))) = Lw + 12
	rc = 0
	goto aR
oJ:
	K6 = m.G2
	K7 = m.G2
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)))
	*(*int32)(unsafe.Add(a, uint32(K6))) = K8 - 4
	K9 = m.G2
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	Lb = *(*int32)(unsafe.Add(a, uint32(La)))
	kq = Lb
	goto oK
oL:
	Ld = m.G0
	kr = Ld - 16
	m.G0 = kr
	*(*int32)(unsafe.Add(a, uint32(kr)+12)) = a2
	q6 = base.B2i32(a2 == 0)
	fD = kr
	goto oM
oN:
	if q6 != 0 {
		goto aT
	}
	if a2&3 != 0 {
		goto aT
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if Lf&31 == 5 {
		fE = a2
		goto oT
	}
aT:
	goto oO
oP:
	m.StepsLeft = b - 1
	Lh = Fn5985(m, a2, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	Li = m.G1
	if Li == 1 {
		ra = a2
		rb = 0
		goto aS
	}
	ks = Lh
	goto oQ
oR:
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = ks
	goto oS
oU:
	m.StepsLeft = b - 1
	Ll = Fn7523(m, kp, fE)
	a = m.M
	b = m.StepsLeft
	q8 = 1
	Lm = m.G1
	if Lm == q8 {
		ra = fE
		rb = q8
		goto aS
	}
	q9 = Ll
	goto oV
oW:
	m.G0 = fD + 16
	rc = q9
	goto aR
fh:
	fF = rd
	goto fi
fj:
	if fF != 0 {
		kv = fF
		goto fn
	}
	LB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dk = LB - 2
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn7451(m, c, dk)
	a = m.M
	b = m.StepsLeft
	LD = m.G1
	if LD == 1 {
		f = ak
		g = ag
		h = dk
		i = ai
		j = b7
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 51
		goto a
	}
	goto fm
fo:
	m.StepsLeft = b - 1
	LG = Fn7455(m, c, 16955461, 2)
	a = m.M
	b = m.StepsLeft
	LH = m.G1
	if LH == 1 {
		f = ak
		g = ag
		h = kv
		i = ai
		j = b7
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 52
		goto a
	}
	kw = LG
	goto fp
fr:
	a3 = re
	goto fs
ft:
	if a3 != 0 {
		dq = fG
		ru = a3
		goto fF
	}
	m.StepsLeft = b - 1
	LL = Fn7835(m, 38)
	a = m.M
	b = m.StepsLeft
	dl = base.B2i32(LL != d)
	goto fu
fv:
	rf = LM
	goto fw
fx:
	LN = m.G1
	if LN == 0 {
		goto oX
	}
	dm = dl
oY:
	LP = m.G1
	if base.B2i32(LP == 0)|base.B2i32(e == 53) != 0 {
		goto oZ
	}
o0:
	LR = m.G1
	if LR == 0 {
		av = dm
		aw = a3
		goto b
	}
	kx = dm
o1:
	LS = m.G1
	if base.B2i32(LS == 0)|base.B2i32(e == 54) != 0 {
		goto o2
	}
	ky = kx
o3:
	LV = m.G1
	if LV == 0 {
		av = ky
		aw = a3
		goto b
	}
	kz = ky
	goto fy
oX:
	if ab != 0 {
		kx = dl
		goto o1
	}
	LO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dm = LO - 2
	goto oY
oZ:
	m.StepsLeft = b - 1
	Fn7451(m, c, dm)
	a = m.M
	b = m.StepsLeft
	LQ = m.G1
	if LQ == 1 {
		f = ak
		g = ag
		h = dm
		i = ai
		j = a3
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 53
		goto a
	}
	goto o0
o2:
	m.StepsLeft = b - 1
	LT = Fn7455(m, c, 16954403, 3)
	a = m.M
	b = m.StepsLeft
	LU = m.G1
	if LU == 1 {
		f = ak
		g = ag
		h = kx
		i = ai
		j = a3
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 54
		goto a
	}
	ky = LT
	goto o3
fz:
	rg = 1
	m.StepsLeft = b - 1
	LX = Fn7455(m, c, 16977381, rg)
	a = m.M
	b = m.StepsLeft
	LY = m.G1
	if LY == rg {
		f = ak
		g = ag
		h = kz
		i = ai
		j = a3
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 55
		goto a
	}
	dn = LX
	goto fA
fB:
	L0 = base.B2i32(d == 2)
	if d == 2 {
		av = dn
		aw = L0
		goto b
	}
	do = 0
	L2 = m.G0
	kA = L2 - 16
	if d == do {
		goto A
	}
	if d&3 != 0 {
		goto A
	}
	L6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if L6&31 != 20 {
		goto A
	}
	L9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	kF = L9
aU:
	dp = kF
	goto fC
A:
	if 44799 < uint32(d) {
		goto o4
	}
	rh = 8
o5:
	fH = int32(uint32(d) >> (uint(rh) % 32))
	if fH == 0 {
		kE = do
		goto aV
	}
	Ma = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(Ma) <= uint32(fH) {
		kE = do
		goto aV
	}
	kB = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(kA)+12)) = kB
	ri = kB + 20
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(kB+16))))
	if Mb&1 == 0 {
		goto o6
	}
	kC = ri
o7:
	rj = int32(uint32(fH) >> 9)
	Md = *(*int32)(unsafe.Add(a, uint32(kC)))
	if uint32(Md) <= uint32(rj) {
		fI = do
		goto aW
	}
	Me = *(*int32)(unsafe.Add(a, uint32(kC+4)))
	kD = *(*int32)(unsafe.Add(a, uint32(Me+rj<<2)))
	if kD == 0 {
		fI = do
		goto aW
	}
	rk = kD + 20
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(kD+16))))
	if Mf&1 != 0 {
		goto o8
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = Mg
o9:
	fI = rl + fH&511<<3 + 8
aW:
	*(*int32)(unsafe.Add(a, uint32(kA)+8)) = kA + 12
	if fI == 0 {
		goto pa
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(fI+4)))
	kE = Mh
aV:
	kF = kE
	goto aU
o4:
	rh = 12
	goto o5
o6:
	Mc = *(*int32)(unsafe.Add(a, uint32(ri)))
	kC = Mc
	goto o7
o8:
	rl = rk
	goto o9
pa:
	kF = 0
	goto aU
fD:
	kG = 0
	Mj = m.G1
	if Mj == 2 {
		goto pb
	}
	kI = dn
	a4 = dp
	rm = kG
pc:
	Mr = m.G1
	if Mr == 2 {
		goto pd
	}
	kJ = kG
pe:
	My = m.G1
	if My == 0 {
		goto pf
	}
	rn = kG
	fJ = rm
pg:
	MA = m.G1
	if MA == 0 {
		goto ph
	}
pi:
	MC = m.G1
	ro = 0
	if base.B2i32(MC == ro)|base.B2i32(kJ == ro) != 0 {
		goto pj
	}
	kL = a4
pk:
	MF = m.G1
	if MF == 0 {
		goto pl
	}
pm:
	fK = kL
pn:
	MG = m.G1
	if base.B2i32(MG == 0)|base.B2i32(kJ == 1) != 0 {
		goto po
	}
	rq = fK
pp:
	MJ = m.G1
	if MJ == 0 {
		goto pq
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	MT = m.G1
	if MT == 1 {
		f = ak
		g = ag
		h = dn
		i = ai
		j = dp
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 56
		goto a
	}
	kN = rt
	goto fE
pb:
	Mk = m.G2
	Ml = m.G2
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)))
	*(*int32)(unsafe.Add(a, uint32(Mk))) = Mm - 12
	Mn = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(Mn)))
	Mo = *(*int32)(unsafe.Add(a, uint32(kH)))
	Mp = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	Mq = *(*int32)(unsafe.Add(a, uint32(kH)+8))
	kI = Mo
	a4 = Mp
	rm = Mq
	goto pc
aY:
	MK = m.G2
	ML = *(*int32)(unsafe.Add(a, uint32(MK)))
	*(*int32)(unsafe.Add(a, uint32(ML))) = rs
	MM = m.G2
	MN = m.G2
	MO = *(*int32)(unsafe.Add(a, uint32(MN)))
	*(*int32)(unsafe.Add(a, uint32(MM))) = MO + 4
	MP = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(MP)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kI
	*(*int32)(unsafe.Add(a, uint32(kM)+4)) = rr
	*(*int32)(unsafe.Add(a, uint32(kM)+8)) = fJ
	MQ = m.G2
	MR = m.G2
	MS = *(*int32)(unsafe.Add(a, uint32(MR)))
	*(*int32)(unsafe.Add(a, uint32(MQ))) = MS + 12
	rt = 0
	goto aX
pd:
	Ms = m.G2
	Mt = m.G2
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(Ms))) = Mu - 4
	Mv = m.G2
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)))
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)))
	kJ = Mx
	goto pe
pf:
	Mz = m.G0
	kK = Mz - 16
	m.G0 = kK
	*(*int32)(unsafe.Add(a, uint32(kK)+12)) = a4
	rn = base.B2i32(a4 == 0)
	fJ = kK
	goto pg
ph:
	if rn != 0 {
		goto aZ
	}
	if a4&3 != 0 {
		goto aZ
	}
	MB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if MB&31 == 5 {
		fK = a4
		goto pn
	}
aZ:
	goto pi
pj:
	m.StepsLeft = b - 1
	MD = Fn5985(m, a4, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	ME = m.G1
	if ME == 1 {
		rr = a4
		rs = 0
		goto aY
	}
	kL = MD
	goto pk
pl:
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = kL
	goto pm
po:
	m.StepsLeft = b - 1
	MH = Fn7523(m, kI, fK)
	a = m.M
	b = m.StepsLeft
	rp = 1
	MI = m.G1
	if MI == rp {
		rr = fK
		rs = rp
		goto aY
	}
	rq = MH
	goto pp
pq:
	m.G0 = fJ + 16
	rt = rq
	goto aX
fG:
	bN = ru
	goto fH
fI:
	rv = MV
	goto fJ
fK:
	MX = m.G1
	if base.B2i32(MX == 0)|base.B2i32(e == 57) != 0 {
		goto pr
	}
	kO = dq
ps:
	M0 = m.G1
	if M0 == 0 {
		av = kO
		aw = bN
		goto b
	}
	fL = kO
	goto fL
pr:
	m.StepsLeft = b - 1
	MY = Fn7455(m, c, 16848971, 5)
	a = m.M
	b = m.StepsLeft
	MZ = m.G1
	if MZ == 1 {
		f = ak
		g = ag
		h = dq
		i = ai
		j = bN
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 57
		goto a
	}
	kO = MY
	goto ps
fM:
	rw = base.B2i32(fL != V)
	if fL != V {
		av = rw
		aw = bN
		goto b
	}
	kP = rw
	goto fN
fO:
	m.StepsLeft = b - 1
	M3 = Fn7455(m, c, 16848977, 4)
	a = m.M
	b = m.StepsLeft
	M4 = m.G1
	if M4 == 1 {
		f = ak
		g = ag
		h = kP
		i = ai
		j = bN
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 58
		goto a
	}
	rx = M3
	goto fP
fQ:
	ry = *(*int32)(unsafe.Add(a, uint32(E)))
	rz = 0
	rA = base.B2i32(ry&8192 == rz)
	if rA == rz {
		goto pt
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(S)))
	rB = M6
pu:
	dr = base.B2i32(rB-1 <= ag)
	fM = rA
	goto fR
pt:
	rB = int32(uint32(ry)>>15) & 127
	goto pu
fS:
	rC = M7
	goto fT
fU:
	M8 = m.G1
	if base.B2i32(M8 == 0)|base.B2i32(e == 59) != 0 {
		goto pv
	}
	rD = dr
pw:
	kQ = rD
	goto fV
pv:
	m.StepsLeft = b - 1
	M9 = Fn7455(m, c, 16990453, 2)
	a = m.M
	b = m.StepsLeft
	Na = m.G1
	if Na == 1 {
		f = ak
		g = ag
		h = dr
		i = ai
		j = fM
		k = S
		l = c
		n = E
		o = d
		p = am
		q = aa
		r = al
		s = J
		t = L
		u = N
		v = ab
		w = V
		x = G
		y = H
		z = I
		A = K
		B = U
		C = ac
		D = 59
		goto a
	}
	rD = M9
	goto pw
fW:
	bf = ak
	aN = ag + 1
	oU = kQ
	c2 = ai + 4
	eM = fM
	oV = d
	bg = am
	aV = al
	goto dE
fX:
	m.StepsLeft = b - 1
	Fn3914(m, ds, 16890545)
	a = m.M
	b = m.StepsLeft
	Nd = m.G1
	if Nd == 1 {
		f = ds
		g = fN
		h = fO
		i = fP
		j = fQ
		k = fR
		l = fS
		n = fT
		o = fU
		p = fV
		q = fW
		r = fX
		s = fY
		t = fZ
		u = f0
		v = f1
		w = f2
		x = f3
		y = f4
		z = f5
		A = f6
		B = f7
		C = f8
		D = 60
		goto a
	}
	goto fY
fZ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6724(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, nV, nW, nX, nY, nZ, aa, n0, n1, n2, n3, n4, n5, n6, n7, ab int32
	var ie, br, ig, ih, ii, ij, ik, n8, n9, oa, ob, oc, od, oe, c, of int32
	var og, il, oh, oi, eB, im, in, io, ip, ci, cj, aZ, a3, a4, r, oj int32
	var iq, ok, ir, eC, is, ol, om, ck, eD, on, oo, eE, it, op, iu, oq int32
	var or, cl, iv, iw, os, ix, cm, eF, ot, iy, bs, ou, ov, ow, ox, oy int32
	var a5, oz, oA, oB, oC, oD, oE, cn, eG, eH, eI, eJ, iz, oF, oG, oH int32
	var oI, oJ, oK, oL, iA, oM, oN, eK, oO, iB, oP, oQ, iC, oR, oS, oT int32
	var oU, oV, oW, oX, a6, oY, oZ, o0, iD, o1, eL, o2, iE, iF, o3, co int32
	var iG, iH, o4, eM, o5, eN, eO, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var eP, eQ, iR, eR, ai, aq, o6, o7, o8, eS, iS, aH, ar, aN, o9, pa int32
	var iT, pb, N, pc, eT, pd, pe, iU, iV, iW, pf, cp, pg, ph, pi, cq int32
	var pj, pk, cr, pl, iX, pm, pn, cs, po, iY, pp, pq, bt, pr, ps, iZ int32
	var i0, eU, eV, pt, i1, ct, eW, bu, pu, cu, cv, bv, i2, i3, i4, i5 int32
	var i6, pv, ac, a7, ad, eX, y, O, S, pw, eY, px, i7, py, pz, i8 int32
	var i9, ja, jb, bw, bx, pA, jc, pB, pC, pD, pE, pF, pG, pH, pI, cw int32
	var pJ, pK, pL, pM, pN, pO, pP, pQ, jd, je, pR, pS, jf, pT, pU, pV int32
	var pW, pX, pY, jg, pZ, p0, p1, p2, p3, jh, p4, eZ, p5, ji, jj, jk int32
	var p6, by, p7, jl, p8, p9, qa, qb, qc, qd, qe, qf, cx, qg, qh, qi int32
	var qj, qk, ql, qm, qn, jm, jn, qo, qp, jo, qq, qr, qs, qt, qu, qv int32
	var jp, qw, qx, qy, qz, qA, jq, qB, e0, qC, jr, js, jt, qD, qE, ju int32
	var e1, jv, qF, qG, cy, qH, qI, e2, jw, qJ, jx, qK, qL, cz, jy, jz int32
	var qM, jA, cA, e3, qN, bz, qO, qP, qQ, qR, qS, a8, qT, qU, qV, qW int32
	var qX, qY, cB, e4, e5, e6, e7, jB, qZ, q0, q1, q2, q3, q4, q5, jC int32
	var q6, q7, e8, q8, jD, q9, ra, jE, rb, rc, rd, re, rf, rg, rh, a9 int32
	var ri, rj, rk, jF, rl, e9, rm, jG, aO, rn, ro, jH, jI, jJ, jK, cC int32
	var cD, jL, rp, rq, cE, aD, rr, cF, rs, rt, ru, rv, rw, cG, rx, ry int32
	var rz, jM, jN, jO, rA, rB, rC, rD, rE, rF, rG, fa, rH, rI, fb, jP int32
	var rJ, cH, cI, fc, rK, jQ, rL, rM, aP, rN, fd, rO, rP, rQ, jR, rR int32
	var rS, jS, jT, jU, rT, rU, rV, rW, rX, rY, cJ, rZ, r0, r1, jV, r2 int32
	var as, r3, r4, r5, P, r6, fe, r7, r8, jW, jX, jY, r9, cK, sa, sb int32
	var sc, cL, sd, se, cM, sf, jZ, sg, sh, cN, si, j0, sj, sk, bA, sl int32
	var sm, j1, j2, ff, fg, sn, j3, j4, cO, bB, so, j5, j6, sp, G, at int32
	var bC, z, A, sq, fh, j7, sr, ss, bD, ba, st, j8, su, sv, sw, fi int32
	var sx, cP, sy, fj, sz, sA, sB, sC, sD, cQ, sE, sF, sG, sH, cR, fk int32
	var fl, fm, sI, sJ, sK, sL, sM, sN, sO, sP, j9, ka, sQ, sR, kb, sS int32
	var sT, sU, sV, sW, sX, sY, cS, sZ, s0, s1, kc, s2, bE, s3, fn, kd int32
	var aQ, bF, s4, ke, s5, s6, bG, s7, kf, s8, s9, ta, fo, tb, cT, tc int32
	var fp, td, te, tf, tg, th, cU, ti, tj, tk, tl, cV, fq, fr, fs, tm int32
	var tn, to, tp, tq, tr, ts, tt, kg, kh, tu, tv, ki, tw, tx, ty, tz int32
	var tA, tB, tC, cW, tD, tE, tF, kj, tG, bb, tH, ft, fu, kk, kl, bc int32
	var bH, tI, tJ, km, fv, kn, tK, tL, cX, tM, tN, fw, ko, tO, kp, tP int32
	var tQ, cY, kq, kr, tR, ks, cZ, fx, tS, bI, tT, tU, tV, tW, tX, bd int32
	var tY, tZ, t0, t1, t2, t3, c0, fy, fz, fA, fB, kt, t4, t5, t6, t7 int32
	var t8, t9, ua, ku, ub, uc, fC, ud, kv, ue, uf, kw, ug, uh, ui, uj int32
	var uk, ul, um, be, un, uo, up, kx, uq, fD, ur, ky, kz, us, c1, ut int32
	var fE, kA, fF, fG, fH, fI, c2, fJ, uu, uv, uw, fK, ux, fL, c3, fM int32
	var fN, uy, kB, aI, kC, aJ, bf, uz, kD, uA, uB, bJ, uC, kE, uD, uE int32
	var uF, fO, uG, c4, uH, fP, uI, uJ, uK, uL, uM, c5, uN, uO, uP, uQ int32
	var c6, fQ, fR, fS, uR, uS, uT, uU, uV, uW, uX, uY, kF, kG, uZ, u0 int32
	var kH, u1, u2, u3, u4, u5, u6, u7, c7, u8, u9, va, kI, vb, a0, vc int32
	var c8, vd, kJ, c9, fT, da, db, ve, kK, kL, T, kM, aj, fU, vf, vg int32
	var kN, fV, kO, vh, vi, dc, vj, vk, fW, kP, vl, kQ, vm, vn, dd, kR int32
	var kS, vo, kT, de, fX, vp, bK, vq, vr, vs, vt, vu, bg, vv, vw, vx int32
	var vy, vz, vA, df, fY, fZ, f0, f1, kU, vB, vC, vD, vE, vF, vG, vH int32
	var kV, vI, vJ, f2, vK, kW, vL, vM, kX, vN, vO, vP, vQ, vR, vS, vT int32
	var bh, vU, vV, vW, kY, vX, f3, vY, kZ, k0, k1, k2, dg, f4, ae, U int32
	var vZ, bL, v0, k3, v1, v2, H, v3, v4, v5, J, v6, f5, v7, v8, k4 int32
	var v9, wa, dh, wb, wc, wd, di, we, wf, dj, wg, k5, wh, wi, bM, wj int32
	var k6, wk, wl, dk, wm, bN, dl, wn, k7, k8, k9, dm, wo, bO, wp, la int32
	var wq, wr, f6, ws, lb, lc, ld, wt, le, lf, dn, do, wu, dp, wv, ww int32
	var lg, f7, lh, wx, wy, dq, wz, wA, f8, li, wB, lj, wC, wD, dr, lk int32
	var ll, wE, lm, ds, f9, wF, bP, wG, wH, wI, wJ, wK, bi, wL, wM, wN int32
	var wO, wP, wQ, dt, ga, gb, gc, gd, ln, wR, wS, wT, wU, wV, wW, wX int32
	var lo, wY, wZ, ge, w0, lp, w1, w2, lq, w3, w4, w5, w6, w7, w8, w9 int32
	var bj, xa, xb, xc, lr, xd, gf, xe, gg, ls, xf, lt, gh, gi, xg, lu int32
	var lv, lw, lx, ly, gj, gk, lz, gl, ak, au, xh, xi, xj, gm, lA, aK int32
	var av, aR, xk, xl, xm, Q, xn, gn, xo, xp, lB, lC, lD, xq, du, xr int32
	var xs, xt, dv, xu, xv, dw, xw, lE, xx, xy, dx, xz, lF, xA, xB, bQ int32
	var xC, xD, lG, lH, gp, gq, xE, lI, dy, gr, bR, xF, dz, dA, bS, lJ int32
	var lK, lL, lM, lN, xG, gs, gt, gu, gv, dB, gw, dC, xH, xI, xJ, gx int32
	var xK, lO, lP, gy, gz, aS, gA, gB, xL, xM, lQ, bT, dD, xN, lR, gC int32
	var xO, lS, gD, gE, dE, xP, xQ, xR, lT, lU, gF, gG, gH, aT, gI, xS int32
	var xT, lV, bU, dF, xU, lW, gJ, xV, lX, lY, dG, dH, xW, xX, xY, lZ int32
	var aU, gK, gL, gM, l1, gN, xZ, x0, l2, bV, dI, x1, l3, gO, x2, l4 int32
	var l5, dJ, dK, x3, x4, x5, l6, l7, gP, gQ, aV, gR, gS, x6, x7, l8 int32
	var bW, dL, x8, l9, gT, x9, ma, mb, dM, dN, ya, yb, yc, al, bX, aE int32
	var aF, aw, V, am, yd, bY, ye, mc, yf, yg, bZ, yh, md, yi, yj, yk int32
	var gU, yl, dO, ym, gV, yn, yo, yp, yq, yr, dP, ys, yt, yu, yv, dQ int32
	var gW, gX, gY, yw, yx, yy, yz, yA, yB, yC, yD, me, mf, yE, yF, mg int32
	var yG, yH, yI, yJ, yK, yL, yM, dR, yN, yO, yP, mh, yQ, a1, yR, gZ int32
	var mi, mj, mk, ml, dS, yS, yT, b0, yU, dT, yV, yW, yX, yY, yZ, dU int32
	var y0, y1, y2, y3, a2, mm, mn, mo, y4, y5, y6, y7, y8, y9, za, mp int32
	var zb, zc, g0, mq, b1, zd, ze, g1, dV, g2, g3, zf, mr, zg, zh, dW int32
	var zi, ms, zj, zk, g4, zl, zm, zn, zo, zp, zq, dX, zr, zs, zt, mt int32
	var zu, g5, zv, dY, zw, zx, zy, L, b2, bk, zz, zA, mu, g6, mv, zB int32
	var zC, dZ, zD, mw, mx, ax, d0, my, af, W, d1, zE, d2, zF, mz, zG int32
	var zH, K, zI, zJ, zK, I, zL, g7, zM, zN, zO, zP, d3, zQ, zR, zS int32
	var d4, zT, d5, zU, mA, zV, zW, b3, zX, mB, zY, zZ, d6, z0, d7, b4 int32
	var z1, mC, mD, mE, d8, b5, z2, d9, z3, mF, z4, z5, g8, z6, b6, b7 int32
	var g9, b8, z7, ea, z8, z9, mG, ha, mH, Aa, Ab, eb, Ac, Ad, hb, mI int32
	var Ae, mJ, Af, Ag, ec, mK, mL, Ah, mM, ed, hc, Ai, b9, Aj, Ak, Al int32
	var Am, An, bl, Ao, Ap, Aq, Ar, As, At, ee, hd, he, hf, hg, mN, Au int32
	var Av, Aw, Ax, Ay, Az, AA, mO, AB, AC, hh, AD, mP, AE, AF, mQ, AG int32
	var AH, AI, AJ, AK, AL, AM, bm, AN, AO, AP, mR, AQ, hi, AR, hj, hk int32
	var AS, mS, ef, hl, AT, mT, mU, mV, mW, mX, mY, hm, hn, mZ, ho, an int32
	var ay, AU, AV, AW, hp, m0, aL, az, aW, AX, AY, AZ, R, A0, hq, A1 int32
	var A2, m1, m2, m3, A3, eg, A4, A5, A6, eh, A7, ei, A8, m4, A9, Ba int32
	var ej, Bb, m5, Bc, Bd, ca, Be, Bf, m6, m7, hr, hs, Bg, m8, ek, ht int32
	var cb, Bh, el, em, cc, m9, na, nb, nc, nd, Bi, hu, hv, hw, en, hx int32
	var eo, hy, Bj, Bk, Bl, hz, Bm, ne, nf, hA, hB, hC, hD, aX, Bn, Bo int32
	var ng, cd, ep, Bp, nh, hE, Bq, ni, nj, eq, er, Br, Bs, Bt, nk, nl int32
	var hF, hG, aY, hH, hI, Bu, Bv, nm, ce, es, Bw, nn, hJ, Bx, no, np int32
	var et, eu, By, Bz, BA, hK, nq, nr, ns, nt, nu, nv, BB, BC, hL, nw int32
	var BD, nx, BE, BF, ev, BG, ny, ew, BH, cf, BI, BJ, BK, BL, BM, bn int32
	var BN, BO, BP, BQ, BR, BS, ex, hM, hN, hO, hP, nz, BT, BU, BV, BW int32
	var BX, BY, BZ, nA, B0, B1, hQ, B2, nB, B3, B4, nC, B5, B6, B7, B8 int32
	var B9, Ca, Cb, bo, Cc, Cd, Ce, nD, Cf, nE, x, Cg, d, e, f, g int32
	var h, i, j, k, Ch, Ci, Cj, Ck, Cl, Cm, ag, Cn, Co, Cp int32
	var hR, Cq, Cr, Cs, X, Y, Z, nF, ey, nG, nH, nI, hS, nJ, nK, nL int64
	var nM, ah, nN, ao, Ct, Cu, bp, nO, aA, cg, ch, nP, nQ, s, t, u int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, B, C, D, l int64
	var n, o int64
	var nR, Cv, Cw, aB, ap, ez, Cx, nS, bq, eA, Cy, nT, aC, nU, aG, Cz float64
	var h5, v, w, h6, h7, h8, h9, ia, ib, ic, id, E, F, p, q float64
	aM = 0
	hR = 0
	nR = float64(0)
	nV = m.G1
	if nV == 2 {
		goto ae
	}
	ab = l0
	ie = aM
	br = aM
	ig = aM
	ih = aM
	ii = aM
	ij = aM
	ik = aM
	X = hR
	Y = hR
	Z = hR
	aB = nR
	ap = nR
af:
	n8 = m.G1
	if n8 == 2 {
		goto ag
	}
	c = aM
ah:
	of = m.G1
	if of == 0 {
		goto ai
	}
	ci = ie
	cj = ig
	aZ = ih
	a3 = ii
	a4 = ij
	r = ik
aj:
	oj = m.G1
	if oj == 0 {
		goto ak
	}
	ck = ci
	eD = cj
al:
	on = m.G1
	if on == 0 {
		goto am
	}
	cm = ck
	eF = eD
an:
	ot = m.G1
	iy = 0
	if base.B2i32(ot == iy)|base.B2i32(c == iy) != 0 {
		goto ao
	}
	eL = cm
ap:
	o2 = m.G1
	if o2 == 0 {
		x = eL
		goto b
	}
	iE = eL
	iF = eF
aq:
	o3 = m.G1
	if o3 == 0 {
		goto ar
	}
	iK = ab
	iL = iE
	iM = iF
	iN = aZ
	iO = a3
	iP = a4
as:
	iQ = iK
	eP = iL
	eQ = br
	iR = iM
	eR = iN
	ai = iO
	aq = iP
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = m.G1
	if o6 == 0 {
		goto au
	}
	aH = iQ
	ar = eP
	aN = iR
av:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(c == 1) != 0 {
		goto aw
	}
	N = eR
ax:
	pc = m.G1
	if pc != 0 {
		goto ay
	}
	eT = base.B2i32(N&1 == 0)
az:
	pd = m.G1
	if pd == 0 {
		goto aA
	}
	cp = eT
aB:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(c == 2) != 0 {
		goto aC
	}
	cq = cp
aD:
	pj = m.G1
	if pj == 0 {
		goto aE
	}
	cr = cq
aF:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(c == 3) != 0 {
		goto aG
	}
	cs = cr
aH:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(c == 4) != 0 {
		goto aI
	}
	bt = N
aJ:
	pr = m.G1
	if pr != 0 {
		goto aK
	}
	ps = base.B2i32(bt == 0)
	if bt == 0 {
		x = ar
		goto b
	}
	iZ = ps
	i0 = int32(uint32(bt) >> 31)
aL:
	eU = iZ
	eV = i0
p:
	pt = m.G1
	if pt != 0 {
		goto aM
	}
	i1 = aN
aN:
	ct = i1
	eW = eU
	bu = eV
aO:
	pu = m.G1
	if pu == 0 {
		goto aP
	}
	i3 = aH
	i4 = aN
	i5 = ai
	i6 = aq
aQ:
	pv = m.G1
	if pv == 0 {
		x = ct
		goto b
	}
	ac = i3
	a7 = ct
	ad = eW
	eX = i4
	y = bu
	O = i5
	S = i6
q:
	pw = m.G1
	if pw != 0 {
		goto aR
	}
	eY = base.B2i32(S == 0)
aS:
	px = m.G1
	if px == 0 {
		goto aT
	}
	bw = a7
	bx = eY
	ez = aB
aU:
	pA = m.G1
	if bw != 0 {
		goto aV
	}
	jc = 1
aW:
	if jc != 0 {
		goto aX
	}
	jk = bw
	bq = ez
aY:
	p6 = m.G1
	if p6 == 0 {
		goto aZ
	}
	by = jk
	eA = ap
a0:
	p7 = m.G1
	if by != 0 {
		goto a1
	}
	jl = 1
a2:
	if jl != 0 {
		goto a3
	}
	jt = by
	aC = eA
a4:
	qD = m.G1
	if qD == 0 {
		goto a5
	}
	cy = jt
a6:
	qH = m.G1
	if qH == 0 {
		goto a7
	}
	cA = cy
	e3 = bx
a8:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(c == 7) != 0 {
		goto a9
	}
	e9 = cA
ba:
	rm = m.G1
	if rm == 0 {
		x = e9
		goto b
	}
	jG = e9
	aO = e3
bb:
	rn = m.G1
	if rn == 0 {
		goto bc
	}
	jI = ac
	jJ = jG
	nK = X
	nL = Y
	nM = Z
bd:
	jK = jI
	cC = jJ
	cD = O
	jL = S
	ah = nK
	nN = nL
	ao = nM
	nU = bq
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = m.G1
	if rp == 0 {
		goto bf
	}
	cE = jK
	aD = jL
	aA = nN
	aG = nU
bg:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(c == 8) != 0 {
		goto bh
	}
	as = cC
bi:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(c == 9) != 0 {
		goto bj
	}
	P = cD
bk:
	r6 = m.G1
	if r6 != 0 {
		goto bl
	}
	fe = base.B2i32(P&1 == 0)
bm:
	r7 = m.G1
	if r7 == 0 {
		goto bn
	}
	cK = fe
bo:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(c == 10) != 0 {
		goto bp
	}
	cL = cK
bq:
	sd = m.G1
	if sd == 0 {
		goto br
	}
	cM = cL
bs:
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(c == 11) != 0 {
		goto bt
	}
	cN = cM
bu:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(c == 12) != 0 {
		goto bv
	}
	bA = P
bw:
	sl = m.G1
	if sl != 0 {
		goto bx
	}
	sm = base.B2i32(bA == 0)
	if bA == 0 {
		x = as
		goto b
	}
	j1 = sm
	j2 = int32(uint32(bA) >> 31)
by:
	ff = j1
	fg = j2
r:
	sn = m.G1
	if sn != 0 {
		goto bz
	}
	j3 = aD
bA:
	j4 = ff
	cO = j3
	bB = fg
bB:
	so = m.G1
	if so == 0 {
		goto bC
	}
	j6 = j4
	nP = ah
	nQ = ao
bD:
	sp = m.G1
	if sp == 0 {
		x = cO
		goto b
	}
	G = j6
	at = cO
	bC = aO
	z = bB
	A = aD
	s = nP
	t = aA
	u = nQ
	v = aG
	w = aC
m:
	sq = m.G1
	if sq == 0 {
		goto bE
	}
	bD = ad
	ba = bC
bF:
	st = m.G1
	if bD != 0 {
		goto bG
	}
	j8 = 1
bH:
	if j8 != 0 {
		goto bI
	}
	cP = bD
bJ:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(c == 14) != 0 {
		goto bK
	}
	bE = cP
bL:
	s3 = m.G1
	if s3 == 0 {
		goto bM
	}
	kd = bE
bN:
	aQ = kd
	bF = ba
n:
	s4 = m.G1
	if s4 == 0 {
		goto bO
	}
	bG = bF
bP:
	s7 = m.G1
	if bG != 0 {
		goto bQ
	}
	kf = 1
bR:
	if kf != 0 {
		goto bS
	}
	cT = bG
bT:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(c == 16) != 0 {
		goto bU
	}
	bb = cT
bV:
	tH = m.G1
	if tH == 0 {
		goto bW
	}
	kk = aQ
	kl = bb
bX:
	bc = kk
	bH = kl
o:
	tI = m.G1
	if tI == 0 {
		goto bY
	}
	cX = at
bZ:
	tM = m.G1
	if tM == 0 {
		goto b0
	}
	cZ = cX
	fx = bH
b1:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(c == 17) != 0 {
		goto b2
	}
	fD = cZ
b3:
	ur = m.G1
	if ur == 0 {
		x = fD
		goto b
	}
	ky = fD
	kz = fx
b4:
	us = m.G1
	if us == 0 {
		goto b5
	}
	fI = G
	c2 = ky
	fJ = kz
b6:
	uu = m.G1
	if base.B2i32(uu == 0)|base.B2i32(c == 18) != 0 {
		goto b7
	}
	fK = c2
b8:
	ux = m.G1
	if ux == 0 {
		x = fK
		goto b
	}
	fL = fI
	c3 = fK
	fM = bc
	fN = fJ
b9:
	uy = m.G1
	if uy == 0 {
		goto ca
	}
	kB = fN
cb:
	aI = fL
	kC = c3
	aJ = fM
	bf = kB
cc:
	uz = m.G1
	if uz == 0 {
		goto cd
	}
	bJ = kC
ce:
	uC = m.G1
	if bJ != 0 {
		goto cf
	}
	kE = 1
cg:
	if kE != 0 {
		goto ch
	}
	c4 = bJ
ci:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(c == 20) != 0 {
		goto cj
	}
	a0 = c4
ck:
	vc = m.G1
	if vc == 0 {
		goto cl
	}
	c9 = aI
	fT = a0
	da = aJ
	db = bf
s:
	ve = m.G1
	if ve == 0 {
		goto cm
	}
	kL = fT
cn:
	T = c9
	kM = kL
	aj = da
	fU = db
co:
	vf = m.G1
	if vf == 0 {
		goto cp
	}
	dc = kM
cq:
	vj = m.G1
	if vj == 0 {
		goto cr
	}
	de = dc
	fX = fU
cs:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(c == 21) != 0 {
		goto ct
	}
	f3 = de
cu:
	vY = m.G1
	if vY == 0 {
		x = f3
		goto b
	}
	kZ = f3
	k0 = fX
	k1 = z
cv:
	k2 = kZ
	dg = k0
	f4 = y
	ae = k1
	U = A
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vZ = m.G1
	if vZ == 0 {
		goto cx
	}
	bL = k2
cy:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(c == 22) != 0 {
		goto cz
	}
	H = f4
cA:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(c == 23) != 0 {
		goto cB
	}
	J = bL
cC:
	v6 = m.G1
	if v6 != 0 {
		goto cD
	}
	f5 = base.B2i32(J&1 == 0)
cE:
	v7 = m.G1
	if v7 == 0 {
		goto cF
	}
	dh = f5
cG:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(c == 24) != 0 {
		goto cH
	}
	di = dh
cI:
	we = m.G1
	if we == 0 {
		goto cJ
	}
	dj = di
cK:
	wg = m.G1
	if base.B2i32(wg == 0)|base.B2i32(c == 25) != 0 {
		goto cL
	}
	bM = dj
cM:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(c == 26) != 0 {
		goto cN
	}
	dk = J
cO:
	wm = m.G1
	if wm == 0 {
		goto cP
	}
	bN = dk
	dl = bM
t:
	wn = m.G1
	if wn == 0 {
		goto cQ
	}
	k8 = bN
cR:
	k9 = k8
	dm = dl
cS:
	wo = m.G1
	if wo == 0 {
		goto cT
	}
	bO = k9
cU:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(c == 27) != 0 {
		goto cV
	}
	f6 = ae
cW:
	ws = m.G1
	if ws == 0 {
		goto cX
	}
	lb = bO
	lc = dm
	ld = f6
cY:
	wt = m.G1
	if wt != 0 {
		goto cZ
	}
	le = 2
c0:
	lf = lc
	dn = ld
	do = le
c1:
	wu = m.G1
	if wu != 0 {
		goto c2
	}
	dp = base.B2i32(H&U&1 == 0)
c3:
	wv = m.G1
	if wv == 0 {
		goto c4
	}
	dq = dp
c5:
	wz = m.G1
	if wz == 0 {
		goto c6
	}
	ds = do
	f9 = dq
c7:
	wF = m.G1
	if base.B2i32(wF == 0)|base.B2i32(c == 28) != 0 {
		goto c8
	}
	gf = ds
c9:
	xe = m.G1
	if xe == 0 {
		x = gf
		goto b
	}
	gg = gf
	ls = f9
da:
	xf = m.G1
	if xf == 0 {
		goto db
	}
	lv = T
	lw = dn
	lx = U
dc:
	ly = lv
	gj = gg
	gk = aj
	lz = ls
	gl = H
	ak = lw
	au = lx
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xh = m.G1
	if xh == 0 {
		goto de
	}
	aK = ly
	av = gj
	aR = lz
df:
	xk = m.G1
	if base.B2i32(xk == 0)|base.B2i32(c == 29) != 0 {
		goto dg
	}
	Q = gl
dh:
	xn = m.G1
	if xn != 0 {
		goto di
	}
	gn = base.B2i32(Q&1 == 0)
dj:
	xo = m.G1
	if xo == 0 {
		goto dk
	}
	du = gn
dl:
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(c == 30) != 0 {
		goto dm
	}
	dv = du
dn:
	xu = m.G1
	if xu == 0 {
		goto do
	}
	dw = dv
dp:
	xw = m.G1
	if base.B2i32(xw == 0)|base.B2i32(c == 31) != 0 {
		goto dq
	}
	dx = dw
dr:
	xz = m.G1
	if base.B2i32(xz == 0)|base.B2i32(c == 32) != 0 {
		goto ds
	}
	bQ = Q
dt:
	xC = m.G1
	if xC != 0 {
		goto du
	}
	xD = base.B2i32(bQ == 0)
	if bQ == 0 {
		x = av
		goto b
	}
	lG = xD
	lH = int32(uint32(bQ) >> 31)
dv:
	gp = lG
	gq = lH
u:
	xE = m.G1
	if xE != 0 {
		goto dw
	}
	lI = aR
dx:
	dy = lI
	gr = gp
	bR = gq
dy:
	xF = m.G1
	if xF == 0 {
		goto dz
	}
	lK = aK
	lL = aR
	lM = ak
	lN = au
dA:
	xG = m.G1
	if xG == 0 {
		x = dy
		goto b
	}
	gs = lK
	gt = dy
	gu = gr
	gv = lL
	dB = bR
	gw = lM
	dC = lN
dB:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(c == 33) != 0 {
		goto dC
	}
	gx = gt
dD:
	xK = m.G1
	if xK == 0 {
		x = gx
		goto b
	}
	lO = gs
	lP = gx
	gy = gu
	gz = gv
	aS = dB
	gA = gw
	gB = dC
	hT = s
	hU = t
	hV = u
	h6 = v
	h7 = w
dE:
	xL = m.G1
	if xL == 0 {
		goto dF
	}
	gE = lO
	dE = lP
dG:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(c == 34) != 0 {
		goto dH
	}
dI:
	xR = m.G1
	if xR == 0 {
		goto dJ
	}
	lT = gE
	lU = dE
	gF = gy
	gG = gz
	gH = aS
	aT = gA
	gI = gB
	hW = hT
	hX = hU
	hY = hV
	h8 = h6
	h9 = h7
dK:
	xS = m.G1
	if xS == 0 {
		goto dL
	}
	dG = lT
	dH = lU
dM:
	xW = m.G1
	if base.B2i32(xW == 0)|base.B2i32(c == 35) != 0 {
		goto dN
	}
dO:
	xY = m.G1
	if xY == 0 {
		goto dP
	}
	lZ = dG
	aU = dH
	gK = gF
	gL = gG
	gM = gH
	l1 = aT
	gN = gI
	hZ = hW
	h0 = hX
	h1 = hY
	ia = h8
	ib = h9
dQ:
	xZ = m.G1
	if xZ == 0 {
		goto dR
	}
	dJ = lZ
	dK = l1
dS:
	x3 = m.G1
	if base.B2i32(x3 == 0)|base.B2i32(c == 36) != 0 {
		goto dT
	}
dU:
	x5 = m.G1
	if x5 == 0 {
		goto dV
	}
	l6 = dJ
	l7 = aU
	gP = gK
	gQ = gL
	aV = gM
	gR = dK
	gS = gN
	h2 = hZ
	h3 = h0
	h4 = h1
	ic = ia
	id = ib
dW:
	x6 = m.G1
	if x6 == 0 {
		goto dX
	}
	dM = l6
	dN = l7
dY:
	ya = m.G1
	if base.B2i32(ya == 0)|base.B2i32(c == 37) != 0 {
		goto dZ
	}
d0:
	yc = m.G1
	if yc == 0 {
		goto d1
	}
	al = dM
	bX = dN
	aE = gP
	aF = gQ
	aw = aV
	V = gR
	am = gS
	B = h2
	C = h3
	D = h4
	E = ic
	F = id
c:
	yd = m.G1
	if yd != 0 {
		goto d2
	}
	bY = base.B2i32(am != 2)
d3:
	ye = m.G1
	if ye == 0 {
		goto d4
	}
	bZ = bY
d5:
	yh = m.G1
	if bZ != 0 {
		goto d6
	}
	md = 1
d7:
	if md != 0 {
		goto d8
	}
	dO = bZ
d9:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(c == 39) != 0 {
		goto ea
	}
	a1 = dO
eb:
	yR = m.G1
	if yR == 0 {
		goto ec
	}
	mj = a1
	mk = aF
ed:
	ml = mj
	dS = mk
ee:
	yS = m.G1
	if yS == 0 {
		goto ef
	}
	b0 = ml
eg:
	yU = m.G1
	if base.B2i32(yU == 0)|base.B2i32(c == 40) != 0 {
		goto eh
	}
	g5 = al
ei:
	zv = m.G1
	if zv == 0 {
		goto ej
	}
	dY = g5
ek:
	zw = m.G1
	if base.B2i32(zw == 0)|base.B2i32(c == 41) != 0 {
		goto el
	}
em:
	zy = m.G1
	if zy == 0 {
		goto en
	}
	L = dY
	b2 = b0
	bk = dS
d:
	zz = m.G1
	if zz == 0 {
		goto eo
	}
	dZ = b2
ep:
	zD = m.G1
	if zD == 0 {
		goto eq
	}
	mw = dZ
	mx = aw
er:
	ax = mw
	d0 = aE
	my = bk
	af = mx
	W = V
	d1 = am
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zE = m.G1
	if zE == 0 {
		goto et
	}
	d2 = my
eu:
	zF = m.G1
	if base.B2i32(zF == 0)|base.B2i32(c == 42) != 0 {
		goto ev
	}
	K = d2
ew:
	zI = m.G1
	if base.B2i32(zI == 0)|base.B2i32(c == 43) != 0 {
		goto ex
	}
	I = d1
ey:
	zL = m.G1
	if zL != 0 {
		goto ez
	}
	g7 = base.B2i32(I&1 == 0)
eA:
	zM = m.G1
	if zM == 0 {
		goto eB
	}
	d3 = g7
eC:
	zQ = m.G1
	if base.B2i32(zQ == 0)|base.B2i32(c == 44) != 0 {
		goto eD
	}
	d4 = d3
eE:
	zT = m.G1
	if zT == 0 {
		goto eF
	}
	d5 = d4
eG:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(c == 45) != 0 {
		goto eH
	}
	b3 = d5
eI:
	zX = m.G1
	if base.B2i32(zX == 0)|base.B2i32(c == 46) != 0 {
		goto eJ
	}
	d6 = I
eK:
	z0 = m.G1
	if z0 == 0 {
		goto eL
	}
	d7 = b3
	b4 = d6
v:
	z1 = m.G1
	if z1 != 0 {
		goto eM
	}
	mC = base.B2i32(0 <= b4)
	if 0 <= b4 {
		b6 = ax
		b7 = d7
		g9 = af
		b8 = mC
		goto w
	}
	mD = mC
	mE = ax
eN:
	d8 = mD
	b5 = mE
eO:
	z2 = m.G1
	if z2 == 0 {
		goto eP
	}
	d9 = ax
eQ:
	z3 = m.G1
	if base.B2i32(z3 == 0)|base.B2i32(c == 47) != 0 {
		goto eR
	}
	g8 = af
eS:
	z6 = m.G1
	if z6 == 0 {
		goto eT
	}
	b6 = d9
	b7 = b5
	g9 = g8
	b8 = d8
w:
	z7 = m.G1
	if z7 != 0 {
		goto eU
	}
	ea = base.B2i32(K&W&1 == 0)
eV:
	z8 = m.G1
	if z8 == 0 {
		goto eW
	}
	eb = ea
eX:
	Ac = m.G1
	if Ac == 0 {
		goto eY
	}
	ed = b6
	hc = K
eZ:
	Ai = m.G1
	if base.B2i32(Ai == 0)|base.B2i32(c == 48) != 0 {
		goto e0
	}
	hi = ed
e1:
	AR = m.G1
	if AR == 0 {
		x = hi
		goto b
	}
	hj = hi
	hk = hc
e2:
	AS = m.G1
	if AS == 0 {
		goto e3
	}
	mU = L
	mV = hk
	mW = W
	mX = b8
e4:
	mY = mU
	hm = hj
	hn = b7
	mZ = mV
	ho = eb
	an = mW
	ay = mX
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AU = m.G1
	if AU == 0 {
		goto e6
	}
	aL = mY
	az = hm
	aW = mZ
e7:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(c == 49) != 0 {
		goto e8
	}
	R = ho
e9:
	A0 = m.G1
	if A0 != 0 {
		goto fa
	}
	hq = base.B2i32(R&1 == 0)
fb:
	A1 = m.G1
	if A1 == 0 {
		goto fc
	}
	eg = hq
fd:
	A4 = m.G1
	if base.B2i32(A4 == 0)|base.B2i32(c == 50) != 0 {
		goto fe
	}
	eh = eg
ff:
	A7 = m.G1
	if A7 == 0 {
		goto fg
	}
	ei = eh
fh:
	A8 = m.G1
	if base.B2i32(A8 == 0)|base.B2i32(c == 51) != 0 {
		goto fi
	}
	ej = ei
fj:
	Bb = m.G1
	if base.B2i32(Bb == 0)|base.B2i32(c == 52) != 0 {
		goto fk
	}
	ca = R
fl:
	Be = m.G1
	if Be != 0 {
		goto fm
	}
	Bf = base.B2i32(ca == 0)
	if ca == 0 {
		x = az
		goto b
	}
	m6 = Bf
	m7 = int32(uint32(ca) >> 31)
fn:
	hr = m6
	hs = m7
x:
	Bg = m.G1
	if Bg != 0 {
		goto fo
	}
	m8 = aW
fp:
	ek = m8
	ht = hr
	cb = hs
fq:
	Bh = m.G1
	if Bh == 0 {
		goto fr
	}
	na = aL
	nb = aW
	nc = an
	nd = ay
fs:
	Bi = m.G1
	if Bi == 0 {
		x = ek
		goto b
	}
	hu = na
	hv = ek
	hw = ht
	en = nb
	hx = cb
	eo = nc
	hy = nd
ft:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(c == 53) != 0 {
		goto fu
	}
	hz = hv
fv:
	Bm = m.G1
	if Bm == 0 {
		x = hz
		goto b
	}
	ne = hu
	nf = hz
	hA = hw
	hB = en
	hC = hx
	hD = eo
	aX = hy
fw:
	Bn = m.G1
	if Bn == 0 {
		goto fx
	}
	eq = ne
	er = nf
fy:
	Br = m.G1
	if base.B2i32(Br == 0)|base.B2i32(c == 54) != 0 {
		goto fz
	}
fA:
	Bt = m.G1
	if Bt == 0 {
		goto fB
	}
	nk = eq
	nl = er
	hF = hA
	hG = hB
	aY = hC
	hH = hD
	hI = aX
fC:
	Bu = m.G1
	if Bu == 0 {
		goto fD
	}
	et = nk
	eu = nl
fE:
	By = m.G1
	if base.B2i32(By == 0)|base.B2i32(c == 55) != 0 {
		goto fF
	}
fG:
	BA = m.G1
	if BA == 0 {
		goto fH
	}
	hK = et
	nq = eu
	nr = hF
	ns = hG
	nt = aY
	nu = hH
	nv = hI
fI:
	BB = m.G1
	if BB == 0 {
		goto fJ
	}
	ew = nq
fK:
	BH = m.G1
	if base.B2i32(BH == 0)|base.B2i32(c == 56) != 0 {
		goto fL
	}
	nE = ew
fM:
	x = nE
b:
	Cg = m.G1
	if Cg == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 72
	nZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	n1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	n3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	n4 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	n5 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	n6 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	Cq = *(*int64)(unsafe.Add(a, uint32(aa)+32))
	Cr = *(*int64)(unsafe.Add(a, uint32(aa)+40))
	Cv = *(*float64)(unsafe.Add(a, uint32(aa)+48))
	Cs = *(*int64)(unsafe.Add(a, uint32(aa)+56))
	Cw = *(*float64)(unsafe.Add(a, uint32(aa)+64))
	n7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = n0
	ie = n7
	br = n2
	ig = n1
	ih = n3
	ii = n4
	ij = n5
	ik = n6
	X = Cq
	Y = Cr
	Z = Cs
	aB = Cv
	ap = Cw
	goto af
a:
	Ch = m.G2
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	*(*int32)(unsafe.Add(a, uint32(Ci))) = k
	Cj = m.G2
	Ck = m.G2
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = Cl + 4
	Cm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(Cm)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = n
	*(*float64)(unsafe.Add(a, uint32(ag)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(ag)+56)) = o
	*(*float64)(unsafe.Add(a, uint32(ag)+64)) = q
	Cn = m.G2
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cp + 72
	m.StepsLeft = b
	return 0
ag:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	c = oe
	goto ah
ai:
	og = m.G0
	il = og - 272
	m.G0 = il
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+1)))
	if oh&4064 != 0 {
		goto fO
	}
	oi = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	eB = oi
fP:
	im = *(*int32)(unsafe.Add(a, uint32(eB+4)))
	in = 1
	io = *(*int32)(unsafe.Add(a, uint32(eB)))
	ip = io & in
	ci = ip
	cj = base.B2i32(ip == 0)
	aZ = im & in
	a3 = im
	a4 = io
	r = il
	goto aj
fO:
	eB = ab + 16
	goto fP
ak:
	if cj != 0 {
		ac = ab
		a7 = ci
		ad = br
		eX = cj
		y = aZ
		O = a3
		S = a4
		goto q
	}
	iq = base.B2i32(aZ == 0)
	if aZ == 0 {
		ac = ab
		a7 = ci
		ad = br
		eX = iq
		y = aZ
		O = a3
		S = a4
		goto q
	}
	ok = m.G0
	ir = 16
	eC = ok - ir
	m.G0 = eC
	is = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = is
	ol = *(*int32)(unsafe.Add(a, uint32(is+8)))
	m.StepsLeft = b - 1
	om = Fn8479(m, ol)
	a = m.M
	b = m.StepsLeft
	m.G0 = eC + ir
	ck = base.B2i32(om != 0)
	eD = iq
	goto al
am:
	if ck != 0 {
		iE = ck
		iF = eD
		goto aq
	}
	oo = m.G0
	eE = oo - 16
	m.G0 = eE
	it = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = it
	op = *(*int32)(unsafe.Add(a, uint32(it+8)))
	m.StepsLeft = b - 1
	iu = Fn8496(m, op)
	a = m.M
	b = m.StepsLeft
	if iu != 0 {
		goto fQ
	}
	cl = 0
fR:
	m.G0 = eE + 16
	iv = 0
	iw = base.B2i32(cl&1 == iv)
	if iw == iv {
		goto fS
	}
	m.StepsLeft = b - 1
	os = Fn7835(m, cl)
	a = m.M
	b = m.StepsLeft
	ix = os
fT:
	cm = ix
	eF = iw
	goto an
fQ:
	oq = *(*int32)(unsafe.Add(a, uint32(iu+8)))
	or = *(*int32)(unsafe.Add(a, uint32(oq+32)))
	cl = or
	goto fR
fS:
	ix = cl<<8 | 14
	goto fT
ao:
	bs = 0
	ou = m.G1
	if ou == 2 {
		goto fU
	}
	cn = ab
	eG = cm
	eH = bs
	eI = bs
	eJ = bs
	iz = bs
fV:
	oF = m.G1
	if oF == 2 {
		goto fW
	}
	iA = bs
fX:
	oM = m.G1
	if oM == 0 {
		goto fY
	}
	eK = iz
fZ:
	oO = m.G1
	iB = 0
	if base.B2i32(oO == iB)|base.B2i32(iA == iB) != 0 {
		goto f0
	}
	iC = cn
f1:
	oR = m.G1
	if oR == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	o1 = m.G1
	if o1 == 1 {
		d = ab
		e = cm
		f = br
		g = eF
		h = aZ
		i = a3
		j = a4
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 0
		goto a
	}
	eL = iD
	goto ap
fU:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 24
	oy = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(a5)))
	oA = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	oE = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	cn = oz
	eG = oA
	eH = oB
	eI = oC
	eJ = oD
	iz = oE
	goto fV
f3:
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = 0
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 4
	oX = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cn
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = eI
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = eJ
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = eK
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 24
	iD = 0
	goto y
fW:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 4
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	iA = oL
	goto fX
fY:
	m.StepsLeft = b - 1
	oN = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	eK = oN
	goto fZ
f0:
	m.StepsLeft = b - 1
	oP = Fn3737(m, cn, eG, eH, eI, eJ, eK)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		goto f3
	}
	iC = oP
	goto f1
f2:
	iD = iC
	goto y
ar:
	co = 1
	iG = a3 >> (uint(co) % 32)
	iH = a4 >> (uint(co) % 32)
	o4 = base.B2i32(ab == 0)
	if ab == 0 {
		eN = co
		eO = o4
		goto z
	}
	eM = ab & 3
	if eM != 0 {
		eN = co
		eO = eM
		goto z
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	eN = int32(uint32(o5^-1) >> 31)
	eO = eM
z:
	iI = eN + iG
	iJ = base.B2i32(iH < iI)
	if iJ != 0 {
		iK = iJ
		iL = 2
		iM = eO
		iN = iG
		iO = iH - 1
		iP = iI
		goto as
	}
	x = 2
	goto b
au:
	if 0 <= ai^aq {
		goto f4
	}
	o8 = base.I32_div_s(ai+aq, int32(2))
	eS = o8
f5:
	iS = 1
	aH = eS
	ar = eS<<(uint(iS)%32) | iS
	aN = eP
	goto av
f4:
	o7 = base.I32_div_s(aq-ai, int32(2))
	eS = ai + o7
	goto f5
aw:
	m.StepsLeft = b - 1
	pa = Fn8668(m, ar)
	a = m.M
	b = m.StepsLeft
	iT = 1
	pb = m.G1
	if pb == iT {
		d = aH
		e = ar
		f = eQ
		g = aN
		h = eR
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = iT
		goto a
	}
	N = pa
	goto ax
ay:
	eT = eQ
	goto az
aA:
	if eT == 0 {
		goto f6
	}
	iU = base.B2i32(N != 6)
	if iU == 0 {
		goto f7
	}
	iV = 0
	iW = base.B2i32(4 <= uint32(N))
	if iW == iV {
		eU = iW
		eV = iV
		goto p
	}
	pf = *(*int32)(unsafe.Add(a, _consts[3]))
	cp = pf
	goto aB
f6:
	pe = base.B2i32(N == 1)
	if N == 1 {
		x = ar
		goto b
	}
	eU = pe
	eV = int32(uint32(N) >> 31)
	goto p
f7:
	ct = ar
	eW = iU
	bu = 1
	goto aO
aC:
	m.StepsLeft = b - 1
	ph = Fn5966(m, N, cp)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		d = aH
		e = ar
		f = cp
		g = aN
		h = N
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 2
		goto a
	}
	cq = ph
	goto aD
aE:
	pk = base.B2i32(cq == 0)
	if cq == 0 {
		lO = aH
		lP = ar
		gy = pk
		gz = aN
		aS = N
		gA = ai
		gB = aq
		hT = X
		hU = Y
		hV = Z
		h6 = aB
		h7 = ap
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	cr = r + 16
	goto aF
aG:
	iX = 1
	m.StepsLeft = b - 1
	pm = Fn8516(m, N, 135, iX, cr)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == iX {
		d = aH
		e = ar
		f = cr
		g = aN
		h = N
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 3
		goto a
	}
	cs = pm
	goto aH
aI:
	iY = 1
	m.StepsLeft = b - 1
	pp = Fn3158(m, cs, N, iY)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == iY {
		d = aH
		e = ar
		f = cs
		g = aN
		h = N
		i = ai
		j = aq
		l = X
		n = Y
		o = Z
		p = aB
		q = ap
		k = 4
		goto a
	}
	bt = pp
	goto aJ
aK:
	iZ = cs
	i0 = bt
	goto aL
aM:
	i1 = ar
	goto aN
aP:
	if bu != 0 {
		goto f8
	}
	cu = aH
f9:
	cv = cu + 1
	if bu != 0 {
		goto ga
	}
	bv = aq
gb:
	i2 = base.B2i32(cv < bv)
	if cv < bv {
		iQ = i2
		eP = ct
		eQ = eW
		iR = cv
		eR = bu
		ai = cu
		aq = bv
		goto at
	}
	i3 = i2
	i4 = cv
	i5 = cu
	i6 = bv
	goto aQ
f8:
	cu = ai
	goto f9
ga:
	bv = aH
	goto gb
aR:
	eY = eX
	goto aS
aT:
	if eY != 0 {
		goto A
	}
	if S&3 != 0 {
		goto A
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(S)))
	py = base.B2i32(i7&31 == 4)
	if i7&31 == 4 {
		jb = py
		goto gc
	}
A:
	pz = base.B2i32(O == 0)
	if O == 0 {
		G = ac
		at = a7
		bC = pz
		z = O
		A = S
		s = X
		t = Y
		u = Z
		v = aB
		w = ap
		goto m
	}
	i8 = O & 3
	if i8 != 0 {
		G = ac
		at = a7
		bC = i8
		z = O
		A = S
		s = X
		t = Y
		u = Z
		v = aB
		w = ap
		goto m
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(O)))
	ja = base.B2i32(i9&31 != 4)
	if i9&31 != 4 {
		G = ac
		at = a7
		bC = ja
		z = O
		A = S
		s = X
		t = Y
		u = Z
		v = aB
		w = ap
		goto m
	}
	jb = ja
gc:
	bw = base.B2i32(S == 2)
	bx = jb
	ez = math.Float64frombits(uint64(0xfff0000000000000))
	goto aU
aV:
	jc = pA
	goto aW
aX:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(c == 5) != 0 {
		goto gd
	}
	eZ = bw
ge:
	p5 = m.G1
	if p5 != 0 {
		goto gf
	}
	ji = eZ + 12
	Cx = *(*float64)(unsafe.Add(a, uint32(ji)))
	jj = ji
	nS = Cx
gg:
	jk = jj
	bq = nS
	goto aY
gd:
	pC = m.G1
	if pC == 2 {
		goto gh
	}
	cw = S
gi:
	pJ = m.G1
	pK = m.G1
	if pK == 2 {
		goto gj
	}
	jd = 0
gk:
	if base.B2i32(pJ == 0)|base.B2i32(jd == 0) != 0 {
		goto gl
	}
	jf = cw
gm:
	pT = m.G1
	if pT == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	p4 = m.G1
	if p4 == 1 {
		d = ac
		e = bw
		f = ad
		g = bx
		h = y
		i = O
		j = S
		l = X
		n = Y
		o = Z
		p = ez
		q = ap
		k = 5
		goto a
	}
	eZ = jh
	goto ge
gh:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	cw = pI
	goto gi
gp:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	jg = 4
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + jg
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = cw
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + jg
	jh = 0
	goto B
gj:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	jd = pQ
	goto gk
gl:
	je = 1
	m.StepsLeft = b - 1
	pR = Fn6002(m, cw, je)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == je {
		goto gp
	}
	jf = pR
	goto gm
gn:
	jh = jf
	goto B
gf:
	jj = eZ
	nS = ez
	goto gg
aZ:
	by = base.B2i32(O == 2)
	eA = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a0
a1:
	jl = p7
	goto a2
a3:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(c == 6) != 0 {
		goto gq
	}
	e0 = by
gr:
	qC = m.G1
	if qC != 0 {
		goto gs
	}
	jr = e0 + 12
	Cy = *(*float64)(unsafe.Add(a, uint32(jr)))
	js = jr
	nT = Cy
gt:
	jt = js
	aC = nT
	goto a4
gq:
	p9 = m.G1
	if p9 == 2 {
		goto gu
	}
	cx = O
gv:
	qg = m.G1
	qh = m.G1
	if qh == 2 {
		goto gw
	}
	jm = 0
gx:
	if base.B2i32(qg == 0)|base.B2i32(jm == 0) != 0 {
		goto gy
	}
	jo = cx
gz:
	qq = m.G1
	if qq == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qB = m.G1
	if qB == 1 {
		d = ac
		e = by
		f = ad
		g = bx
		h = y
		i = O
		j = S
		l = X
		n = Y
		o = Z
		p = bq
		q = eA
		k = 6
		goto a
	}
	e0 = jq
	goto gr
gu:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 4
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	cx = qf
	goto gv
gB:
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = 0
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	jp = 4
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + jp
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = cx
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + jp
	jq = 0
	goto C
gw:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 4
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	jm = qn
	goto gx
gy:
	jn = 1
	m.StepsLeft = b - 1
	qo = Fn6002(m, cx, jn)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == jn {
		goto gB
	}
	jo = qo
	goto gz
gA:
	jq = jo
	goto C
gs:
	js = e0
	nT = eA
	goto gt
a5:
	qE = m.G0
	ju = 16
	e1 = qE - ju
	m.G0 = e1
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = jv
	qF = *(*int32)(unsafe.Add(a, uint32(jv+8)))
	m.StepsLeft = b - 1
	qG = Fn8479(m, qF)
	a = m.M
	b = m.StepsLeft
	m.G0 = e1 + ju
	cy = base.B2i32(qG != 0)
	goto a6
a7:
	if cy != 0 {
		jG = cy
		aO = bx
		goto bb
	}
	qI = m.G0
	e2 = qI - 16
	m.G0 = e2
	jw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = jw
	qJ = *(*int32)(unsafe.Add(a, uint32(jw+8)))
	m.StepsLeft = b - 1
	jx = Fn8496(m, qJ)
	a = m.M
	b = m.StepsLeft
	if jx != 0 {
		goto gC
	}
	cz = 0
gD:
	m.G0 = e2 + 16
	jy = 0
	jz = base.B2i32(cz&1 == jy)
	if jz == jy {
		goto gE
	}
	m.StepsLeft = b - 1
	qM = Fn7835(m, cz)
	a = m.M
	b = m.StepsLeft
	jA = qM
gF:
	cA = jA
	e3 = jz
	goto a8
gC:
	qK = *(*int32)(unsafe.Add(a, uint32(jx+8)))
	qL = *(*int32)(unsafe.Add(a, uint32(qK+32)))
	cz = qL
	goto gD
gE:
	jA = cz<<8 | 14
	goto gF
a9:
	bz = 0
	qO = m.G1
	if qO == 2 {
		goto gG
	}
	cB = ac
	e4 = cA
	e5 = bz
	e6 = bz
	e7 = bz
	jB = bz
gH:
	qZ = m.G1
	if qZ == 2 {
		goto gI
	}
	jC = bz
gJ:
	q6 = m.G1
	if q6 == 0 {
		goto gK
	}
	e8 = jB
gL:
	q8 = m.G1
	jD = 0
	if base.B2i32(q8 == jD)|base.B2i32(jC == jD) != 0 {
		goto gM
	}
	jE = cB
gN:
	rb = m.G1
	if rb == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rl = m.G1
	if rl == 1 {
		d = ac
		e = cA
		f = ad
		g = e3
		h = y
		i = O
		j = S
		l = X
		n = Y
		o = Z
		p = bq
		q = aC
		k = 7
		goto a
	}
	e9 = jF
	goto ba
gG:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 24
	qS = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(qS)))
	qT = *(*int32)(unsafe.Add(a, uint32(a8)))
	qU = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	qX = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	qY = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	cB = qT
	e4 = qU
	e5 = qV
	e6 = qW
	e7 = qX
	jB = qY
	goto gH
gP:
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = 0
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 4
	rh = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cB
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = e6
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = e7
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = e8
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 24
	jF = 0
	goto D
gI:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 4
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	jC = q5
	goto gJ
gK:
	m.StepsLeft = b - 1
	q7 = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	e8 = q7
	goto gL
gM:
	m.StepsLeft = b - 1
	q9 = Fn3737(m, cB, e4, e5, e6, e7, e8)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		goto gP
	}
	jE = q9
	goto gN
gO:
	jF = jE
	goto D
bc:
	nF = base.I64_reinterpret_f64(bq) & 9223372036854775807
	if base.F64_lt(bq, float64(0)) != 0 {
		goto gQ
	}
	ey = nF
gR:
	nG = base.I64_reinterpret_f64(aC) & 9223372036854775807
	if base.F64_lt(aC, float64(0)) != 0 {
		goto gS
	}
	nH = nG
gT:
	nI = 1
	if ac == 0 {
		hS = nI
		goto E
	}
	if ac&3 != 0 {
		hS = nI
		goto E
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ac)))
	hS = base.I64_extend_i32_u(base.B2i32(0 <= ro))
E:
	nJ = hS + nH
	jH = base.B2i32(ey < nJ)
	if jH == 0 {
		goto gU
	}
	jI = jH
	jJ = 2
	nK = ey - 1
	nL = ey
	nM = nJ
	goto bd
gQ:
	ey = 0 - nF
	goto gR
gS:
	nH = 0 - nG
	goto gT
gU:
	x = 2
	goto b
bf:
	if 0 <= ah^ao {
		goto gV
	}
	Cu = base.I64_div_s(ah+ao, int64(2))
	bp = Cu
gW:
	rq = base.B2i32(bp < 0)
	if bp < 0 {
		goto gX
	}
	nO = bp
gY:
	cE = rq
	aD = cC
	aA = bp
	aG = base.F64_reinterpret_i64(nO)
	goto bg
gV:
	Ct = base.I64_div_s(ao-ah, int64(2))
	bp = ah + Ct
	goto gW
gX:
	nO = int64(-9223372036854775807-1) - bp
	goto gY
bh:
	cF = 0
	rs = m.G1
	if rs == 2 {
		goto gZ
	}
	h5 = aG
	jM = cF
	jN = cF
	jO = cF
g0:
	rA = m.G1
	if rA == 2 {
		goto g1
	}
	fa = cF
g2:
	rH = m.G1
	if rH == 0 {
		goto g3
	}
	cH = jM
	cI = jN
	fc = jO
g4:
	rK = m.G1
	jQ = 0
	if base.B2i32(rK == jQ)|base.B2i32(fa == jQ) != 0 {
		goto g5
	}
	aP = cH
g6:
	rN = m.G1
	if rN == 0 {
		goto g7
	}
	fd = cI
g8:
	rO = m.G1
	if rO == 0 {
		goto g9
	}
ha:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(fa == 1) != 0 {
		goto hb
	}
e:
	rS = m.G1
	if rS == 0 {
		goto hc
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	r2 = m.G1
	if r2 == 1 {
		d = cE
		e = cC
		f = ad
		g = aO
		h = y
		i = cD
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 8
		goto a
	}
	as = jV
	goto bi
gZ:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 20
	rw = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(rw)))
	Cz = *(*float64)(unsafe.Add(a, uint32(cG)))
	rx = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	ry = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	rz = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	h5 = Cz
	jM = rz
	jN = rx
	jO = ry
	goto g0
G:
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = jU
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 4
	rY = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*float64)(unsafe.Add(a, uint32(cJ))) = h5
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = jS
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = jT
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = fc
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 + 20
	jV = 0
	goto F
g1:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	fa = rG
	goto g2
g3:
	rI = m.G0
	fb = rI - 16
	m.G0 = fb
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = jP
	rJ = *(*int32)(unsafe.Add(a, _consts[45]))
	cH = jP
	cI = rJ
	fc = fb
	goto g4
g5:
	m.StepsLeft = b - 1
	rL = Fn4356(m, cH, cI, 4, 20)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		jS = cH
		jT = cI
		jU = 0
		goto G
	}
	aP = rL
	goto g6
g7:
	*(*float64)(unsafe.Add(a, uint32(aP+12))) = h5
	fd = base.B2i32(aP == 0)
	goto g8
g9:
	if fd != 0 {
		goto e
	}
	if aP&3 != 0 {
		goto e
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	if rP&8 != 0 {
		goto e
	}
	goto ha
hb:
	m.StepsLeft = b - 1
	Fn8322(m, aP)
	a = m.M
	b = m.StepsLeft
	jR = 1
	rR = m.G1
	if rR == jR {
		jS = aP
		jT = fd
		jU = jR
		goto G
	}
	goto e
hc:
	m.G0 = fc + 16
	jV = aP
	goto F
bj:
	m.StepsLeft = b - 1
	r4 = Fn8668(m, as)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		d = cE
		e = as
		f = ad
		g = aO
		h = y
		i = cD
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 9
		goto a
	}
	P = r4
	goto bk
bl:
	fe = cE
	goto bm
bn:
	if fe == 0 {
		goto hd
	}
	jW = base.B2i32(P != 6)
	if jW == 0 {
		goto he
	}
	jX = 0
	jY = base.B2i32(4 <= uint32(P))
	if jY == jX {
		ff = jY
		fg = jX
		goto r
	}
	r9 = *(*int32)(unsafe.Add(a, _consts[3]))
	cK = r9
	goto bo
hd:
	r8 = base.B2i32(P == 1)
	if P == 1 {
		x = as
		goto b
	}
	ff = r8
	fg = int32(uint32(P) >> 31)
	goto r
he:
	j4 = jW
	cO = as
	bB = 1
	goto bB
bp:
	m.StepsLeft = b - 1
	sb = Fn5966(m, P, cK)
	a = m.M
	b = m.StepsLeft
	sc = m.G1
	if sc == 1 {
		d = cK
		e = as
		f = ad
		g = aO
		h = y
		i = P
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 10
		goto a
	}
	cL = sb
	goto bq
br:
	se = base.B2i32(cL == 0)
	if cL == 0 {
		lT = se
		lU = as
		gF = ad
		gG = aO
		gH = y
		aT = P
		gI = aD
		hW = ah
		hX = aA
		hY = ao
		h8 = aG
		h9 = aC
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(r)+256)) = 1
	cM = r + 256
	goto bs
bt:
	jZ = 1
	m.StepsLeft = b - 1
	sg = Fn8516(m, P, 135, jZ, cM)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == jZ {
		d = cM
		e = as
		f = ad
		g = aO
		h = y
		i = P
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 11
		goto a
	}
	cN = sg
	goto bu
bv:
	j0 = 1
	m.StepsLeft = b - 1
	sj = Fn3158(m, cN, P, j0)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == j0 {
		d = cN
		e = as
		f = ad
		g = aO
		h = y
		i = P
		j = aD
		l = ah
		n = aA
		o = ao
		p = aG
		q = aC
		k = 12
		goto a
	}
	bA = sj
	goto bw
bx:
	j1 = cN
	j2 = bA
	goto by
bz:
	j3 = as
	goto bA
bC:
	if bB != 0 {
		goto hf
	}
	cg = ao
hg:
	if bB != 0 {
		goto hh
	}
	ch = aA
hi:
	j5 = base.B2i32(ch+1 < cg)
	if ch+1 < cg {
		jK = j5
		cC = cO
		cD = bB
		jL = aD
		ah = ch
		nN = aA
		ao = cg
		nU = aG
		goto be
	}
	j6 = j5
	nP = ch
	nQ = cg
	goto bD
hf:
	cg = aA
	goto hg
hh:
	ch = ah
	goto hi
bE:
	if at != 0 {
		aQ = ad
		bF = bC
		goto n
	}
	fh = A & 2
	if A == 0 {
		goto H
	}
	if fh != 0 {
		goto H
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(A)))
	sr = base.B2i32(j7&31 == 10)
	if j7&31 == 10 {
		aQ = sr
		bF = fh
		goto n
	}
H:
	ss = *(*int32)(unsafe.Add(a, _consts[46]))
	bD = ss
	ba = fh
	goto bF
bG:
	j8 = st
	goto bH
bI:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(c == 13) != 0 {
		goto hj
	}
	fi = bD
hk:
	sx = m.G1
	if sx == 0 {
		goto hl
	}
hm:
	cP = fi
	goto bJ
hj:
	m.StepsLeft = b - 1
	sv = Fn7829(m, 16936011, 8)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		d = G
		e = at
		f = bD
		g = ba
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 13
		goto a
	}
	fi = sv
	goto hk
hl:
	*(*int32)(unsafe.Add(a, _consts[46])) = fi
	goto hm
bK:
	fj = 0
	sz = m.G1
	if sz == 2 {
		goto hn
	}
	cR = A
	fk = cP
	fl = fj
	fm = fj
ho:
	sI = m.G1
	sJ = m.G1
	if sJ == 2 {
		goto hp
	}
	j9 = fj
hq:
	if base.B2i32(sI == 0)|base.B2i32(j9 == 0) != 0 {
		goto hr
	}
	kb = cR
hs:
	sS = m.G1
	if sS == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	s2 = m.G1
	if s2 == 1 {
		d = G
		e = at
		f = cP
		g = ba
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 14
		goto a
	}
	bE = kc
	goto bL
hn:
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC - 16
	sD = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(sD)))
	sE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	sF = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = sE
	fk = sF
	fl = sG
	fm = sH
	goto ho
hu:
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = ka
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 4
	sY = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = fm
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + 16
	kc = 0
	goto I
hp:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 4
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	j9 = sP
	goto hq
hr:
	ka = 0
	m.StepsLeft = b - 1
	sQ = Fn8528(m, cR, fk, fl, fm, 10, ka)
	a = m.M
	b = m.StepsLeft
	sR = m.G1
	if sR == 1 {
		goto hu
	}
	kb = sQ
	goto hs
ht:
	kc = kb
	goto I
bM:
	if 10 < uint32(bE) {
		aQ = bE
		bF = ba
		goto n
	}
	fn = int32(1) << (uint(bE) % 32) & 1029
	if fn != 0 {
		aI = G
		kC = at
		aJ = fn
		bf = ba
		goto cc
	}
	kd = fn
	goto bN
bO:
	if y != 0 {
		bc = aQ
		bH = bF
		goto o
	}
	if z == 0 {
		goto J
	}
	if z&2 != 0 {
		goto J
	}
	ke = *(*int32)(unsafe.Add(a, uint32(z)))
	s5 = base.B2i32(ke&31 == 10)
	if ke&31 == 10 {
		bc = aQ
		bH = s5
		goto o
	}
J:
	s6 = *(*int32)(unsafe.Add(a, _consts[46]))
	bG = s6
	goto bP
bQ:
	kf = s7
	goto bR
bS:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(c == 15) != 0 {
		goto hv
	}
	fo = bG
hw:
	tb = m.G1
	if tb == 0 {
		goto hx
	}
hy:
	cT = fo
	goto bT
hv:
	m.StepsLeft = b - 1
	s9 = Fn7829(m, 16936011, 8)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == 1 {
		d = G
		e = at
		f = aQ
		g = bG
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 15
		goto a
	}
	fo = s9
	goto hw
hx:
	*(*int32)(unsafe.Add(a, _consts[46])) = fo
	goto hy
bU:
	fp = 0
	td = m.G1
	if td == 2 {
		goto hz
	}
	cV = z
	fq = cT
	fr = fp
	fs = fp
hA:
	tm = m.G1
	tn = m.G1
	if tn == 2 {
		goto hB
	}
	kg = fp
hC:
	if base.B2i32(tm == 0)|base.B2i32(kg == 0) != 0 {
		goto hD
	}
	ki = cV
hE:
	tw = m.G1
	if tw == 0 {
		goto hF
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	tG = m.G1
	if tG == 1 {
		d = G
		e = at
		f = aQ
		g = cT
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 16
		goto a
	}
	bb = kj
	goto bV
hz:
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg - 16
	th = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(th)))
	ti = *(*int32)(unsafe.Add(a, uint32(cU)))
	tj = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	tl = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cV = ti
	fq = tj
	fr = tk
	fs = tl
	goto hA
hG:
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = kh
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB + 4
	tC = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = fs
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF + 16
	kj = 0
	goto K
hB:
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq - 4
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	kg = tt
	goto hC
hD:
	kh = 0
	m.StepsLeft = b - 1
	tu = Fn8528(m, cV, fq, fr, fs, 10, kh)
	a = m.M
	b = m.StepsLeft
	tv = m.G1
	if tv == 1 {
		goto hG
	}
	ki = tu
	goto hE
hF:
	kj = ki
	goto K
bW:
	ft = base.B2i32(10 < uint32(bb))
	if 10 < uint32(bb) {
		bc = ft
		bH = bb
		goto o
	}
	fu = int32(1) << (uint(bb) % 32) & 1029
	if fu != 0 {
		fL = G
		c3 = at
		fM = ft
		fN = fu
		goto b9
	}
	kk = ft
	kl = fu
	goto bX
bY:
	tJ = m.G0
	km = 16
	fv = tJ - km
	m.G0 = fv
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = kn
	tK = *(*int32)(unsafe.Add(a, uint32(kn+8)))
	m.StepsLeft = b - 1
	tL = Fn8479(m, tK)
	a = m.M
	b = m.StepsLeft
	m.G0 = fv + km
	cX = base.B2i32(tL != 0)
	goto bZ
b0:
	if cX != 0 {
		ky = cX
		kz = bH
		goto b4
	}
	tN = m.G0
	fw = tN - 16
	m.G0 = fw
	ko = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = ko
	tO = *(*int32)(unsafe.Add(a, uint32(ko+8)))
	m.StepsLeft = b - 1
	kp = Fn8496(m, tO)
	a = m.M
	b = m.StepsLeft
	if kp != 0 {
		goto hH
	}
	cY = 0
hI:
	m.G0 = fw + 16
	kq = 0
	kr = base.B2i32(cY&1 == kq)
	if kr == kq {
		goto hJ
	}
	m.StepsLeft = b - 1
	tR = Fn7835(m, cY)
	a = m.M
	b = m.StepsLeft
	ks = tR
hK:
	cZ = ks
	fx = kr
	goto b1
hH:
	tP = *(*int32)(unsafe.Add(a, uint32(kp+8)))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP+32)))
	cY = tQ
	goto hI
hJ:
	ks = cY<<8 | 14
	goto hK
b2:
	bI = 0
	tT = m.G1
	if tT == 2 {
		goto hL
	}
	c0 = G
	fy = cZ
	fz = bI
	fA = bI
	fB = bI
	kt = bI
hM:
	t4 = m.G1
	if t4 == 2 {
		goto hN
	}
	ku = bI
hO:
	ub = m.G1
	if ub == 0 {
		goto hP
	}
	fC = kt
hQ:
	ud = m.G1
	kv = 0
	if base.B2i32(ud == kv)|base.B2i32(ku == kv) != 0 {
		goto hR
	}
	kw = c0
hS:
	ug = m.G1
	if ug == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	uq = m.G1
	if uq == 1 {
		d = G
		e = cZ
		f = bc
		g = fx
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 17
		goto a
	}
	fD = kx
	goto b3
hL:
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW - 24
	tX = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(tX)))
	tY = *(*int32)(unsafe.Add(a, uint32(bd)))
	tZ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	t0 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	t1 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	t2 = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	t3 = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	c0 = tY
	fy = tZ
	fz = t0
	fA = t1
	fB = t2
	kt = t3
	goto hM
hU:
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = 0
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul + 4
	um = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c0
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = fA
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = fB
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = fC
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up + 24
	kx = 0
	goto L
hN:
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 - 4
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ku = ua
	goto hO
hP:
	m.StepsLeft = b - 1
	uc = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	fC = uc
	goto hQ
hR:
	m.StepsLeft = b - 1
	ue = Fn3737(m, c0, fy, fz, fA, fB, fC)
	a = m.M
	b = m.StepsLeft
	uf = m.G1
	if uf == 1 {
		goto hU
	}
	kw = ue
	goto hS
hT:
	kx = kw
	goto L
b5:
	c1 = 0
	ut = base.B2i32(G == c1)
	if G == c1 {
		fF = G
		fG = c1
		fH = ut
		goto M
	}
	fE = G & 3
	if fE != 0 {
		fF = G
		fG = c1
		fH = fE
		goto M
	}
	kA = *(*int32)(unsafe.Add(a, uint32(G)))
	fF = kA
	fG = int32(uint32(kA) >> 31)
	fH = fE
M:
	fI = fF
	c2 = fG
	fJ = fH
	goto b6
b7:
	m.StepsLeft = b - 1
	uv = Fn6754(m, A, z, c2)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == 1 {
		d = fI
		e = c2
		f = bc
		g = fJ
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 18
		goto a
	}
	fK = uv
	goto b8
ca:
	if c3 != 0 {
		c9 = fL
		fT = c3
		da = fM
		db = fN
		goto s
	}
	kB = A & 2
	goto cb
cd:
	if A == 0 {
		goto N
	}
	if bf != 0 {
		goto N
	}
	kD = *(*int32)(unsafe.Add(a, uint32(A)))
	uA = base.B2i32(kD&31 == 10)
	if kD&31 == 10 {
		c9 = aI
		fT = uA
		da = aJ
		db = bf
		goto s
	}
N:
	uB = *(*int32)(unsafe.Add(a, _consts[46]))
	bJ = uB
	goto ce
cf:
	kE = uC
	goto cg
ch:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(c == 19) != 0 {
		goto hV
	}
	fO = bJ
hW:
	uG = m.G1
	if uG == 0 {
		goto hX
	}
hY:
	c4 = fO
	goto ci
hV:
	m.StepsLeft = b - 1
	uE = Fn7829(m, 16936011, 8)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		d = aI
		e = bJ
		f = aJ
		g = bf
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 19
		goto a
	}
	fO = uE
	goto hW
hX:
	*(*int32)(unsafe.Add(a, _consts[46])) = fO
	goto hY
cj:
	fP = 0
	uI = m.G1
	if uI == 2 {
		goto hZ
	}
	c6 = A
	fQ = c4
	fR = fP
	fS = fP
h0:
	uR = m.G1
	uS = m.G1
	if uS == 2 {
		goto h1
	}
	kF = fP
h2:
	if base.B2i32(uR == 0)|base.B2i32(kF == 0) != 0 {
		goto h3
	}
	kH = c6
h4:
	u1 = m.G1
	if u1 == 0 {
		goto h5
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	vb = m.G1
	if vb == 1 {
		d = aI
		e = c4
		f = aJ
		g = bf
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 20
		goto a
	}
	a0 = kI
	goto ck
hZ:
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL - 16
	uM = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(uM)))
	uN = *(*int32)(unsafe.Add(a, uint32(c5)))
	uO = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	uP = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	uQ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	c6 = uN
	fQ = uO
	fR = uP
	fS = uQ
	goto h0
h6:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = kG
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = fS
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 16
	kI = 0
	goto O
h1:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 4
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	kF = uY
	goto h2
h3:
	kG = 0
	m.StepsLeft = b - 1
	uZ = Fn8528(m, c6, fQ, fR, fS, 10, kG)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		goto h6
	}
	kH = uZ
	goto h4
h5:
	kI = kH
	goto O
cl:
	c8 = base.B2i32(a0&-3 == 0)
	if a0&-3 == 0 {
		al = aI
		bX = a0
		aE = aJ
		aF = c8
		aw = y
		V = z
		am = A
		B = s
		C = t
		D = u
		E = v
		F = w
		goto c
	}
	vd = base.B2i32(a0 == 10)
	if a0 == 10 {
		al = aI
		bX = vd
		aE = aJ
		aF = c8
		aw = y
		V = z
		am = A
		B = s
		C = t
		D = u
		E = v
		F = w
		goto c
	}
	kJ = base.B2i32(z == 2)
	if z == 2 {
		T = aI
		kM = kJ
		aj = aJ
		fU = c8
		goto co
	}
	al = aI
	bX = kJ
	aE = aJ
	aF = c8
	aw = y
	V = z
	am = A
	B = s
	C = t
	D = u
	E = v
	F = w
	goto c
cm:
	kK = base.B2i32(z != 2)
	if z != 2 {
		al = c9
		bX = kK
		aE = da
		aF = db
		aw = y
		V = z
		am = A
		B = s
		C = t
		D = u
		E = v
		F = w
		goto c
	}
	kL = kK
	goto cn
cp:
	vg = m.G0
	kN = 16
	fV = vg - kN
	m.G0 = fV
	kO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fV)+12)) = kO
	vh = *(*int32)(unsafe.Add(a, uint32(kO+8)))
	m.StepsLeft = b - 1
	vi = Fn8479(m, vh)
	a = m.M
	b = m.StepsLeft
	m.G0 = fV + kN
	dc = base.B2i32(base.B2i32(vi != 0) == 0)
	goto cq
cr:
	if dc == 0 {
		goto h7
	}
	vk = m.G0
	fW = vk - 16
	m.G0 = fW
	kP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = kP
	vl = *(*int32)(unsafe.Add(a, uint32(kP+8)))
	m.StepsLeft = b - 1
	kQ = Fn8496(m, vl)
	a = m.M
	b = m.StepsLeft
	if kQ != 0 {
		goto h8
	}
	dd = 0
h9:
	m.G0 = fW + 16
	kR = 0
	kS = base.B2i32(dd&1 == kR)
	if kS == kR {
		goto ia
	}
	m.StepsLeft = b - 1
	vo = Fn7835(m, dd)
	a = m.M
	b = m.StepsLeft
	kT = vo
ib:
	de = kT
	fX = kS
	goto cs
h7:
	kZ = dc
	k0 = fU
	k1 = 3
	goto cv
h8:
	vm = *(*int32)(unsafe.Add(a, uint32(kQ+8)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm+32)))
	dd = vn
	goto h9
ia:
	kT = dd<<8 | 14
	goto ib
ct:
	bK = 0
	vq = m.G1
	if vq == 2 {
		goto ic
	}
	df = T
	fY = de
	fZ = bK
	f0 = bK
	f1 = bK
	kU = bK
id:
	vB = m.G1
	if vB == 2 {
		goto ie
	}
	kV = bK
ig:
	vI = m.G1
	if vI == 0 {
		goto ih
	}
	f2 = kU
ii:
	vK = m.G1
	kW = 0
	if base.B2i32(vK == kW)|base.B2i32(kV == kW) != 0 {
		goto ij
	}
	kX = df
ik:
	vN = m.G1
	if vN == 0 {
		goto il
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	vX = m.G1
	if vX == 1 {
		d = T
		e = de
		f = aj
		g = fX
		h = y
		i = z
		j = A
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 21
		goto a
	}
	f3 = kY
	goto cu
ic:
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt - 24
	vu = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(vu)))
	vv = *(*int32)(unsafe.Add(a, uint32(bg)))
	vw = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	vx = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	vy = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	vz = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	vA = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	df = vv
	fY = vw
	fZ = vx
	f0 = vy
	f1 = vz
	kU = vA
	goto id
im:
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = 0
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS + 4
	vT = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = df
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = f0
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = f1
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = f2
	vU = m.G2
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = vW + 24
	kY = 0
	goto P
ie:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 4
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	kV = vH
	goto ig
ih:
	m.StepsLeft = b - 1
	vJ = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	f2 = vJ
	goto ii
ij:
	m.StepsLeft = b - 1
	vL = Fn3737(m, df, fY, fZ, f0, f1, f2)
	a = m.M
	b = m.StepsLeft
	vM = m.G1
	if vM == 1 {
		goto im
	}
	kX = vL
	goto ik
il:
	kY = kX
	goto P
cx:
	*(*int32)(unsafe.Add(a, uint32(r)+224)) = ae
	bL = r + 224
	goto cy
cz:
	k3 = 1
	m.StepsLeft = b - 1
	v1 = Fn8516(m, U, 43, k3, bL)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == k3 {
		d = T
		e = bL
		f = aj
		g = dg
		h = f4
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 22
		goto a
	}
	H = v1
	goto cA
cB:
	m.StepsLeft = b - 1
	v4 = Fn8668(m, H)
	a = m.M
	b = m.StepsLeft
	v5 = m.G1
	if v5 == 1 {
		d = T
		e = bL
		f = aj
		g = dg
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 23
		goto a
	}
	J = v4
	goto cC
cD:
	f5 = dg
	goto cE
cF:
	if f5 == 0 {
		goto in
	}
	k4 = base.B2i32(J != 6)
	if k4 == 0 {
		lf = k4
		dn = ae
		do = H
		goto c1
	}
	v9 = base.B2i32(uint32(J) < 4)
	if uint32(J) < 4 {
		k9 = J
		dm = v9
		goto cS
	}
	wa = *(*int32)(unsafe.Add(a, _consts[3]))
	dh = wa
	goto cG
in:
	v8 = base.B2i32(J != 1)
	if J != 1 {
		bN = J
		dl = v8
		goto t
	}
	x = H
	goto b
cH:
	m.StepsLeft = b - 1
	wc = Fn5966(m, J, dh)
	a = m.M
	b = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		d = T
		e = J
		f = aj
		g = dh
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 24
		goto a
	}
	di = wc
	goto cI
cJ:
	wf = base.B2i32(di == 0)
	if di == 0 {
		lZ = T
		aU = J
		gK = aj
		gL = wf
		gM = H
		l1 = ae
		gN = U
		hZ = s
		h0 = t
		h1 = u
		ia = v
		ib = w
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = 1
	dj = r + 208
	goto cK
cL:
	k5 = 1
	m.StepsLeft = b - 1
	wh = Fn8516(m, J, 135, k5, dj)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == k5 {
		d = T
		e = J
		f = aj
		g = dj
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 25
		goto a
	}
	bM = wh
	goto cM
cN:
	k6 = 1
	m.StepsLeft = b - 1
	wk = Fn3158(m, bM, J, k6)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == k6 {
		d = T
		e = J
		f = aj
		g = bM
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 26
		goto a
	}
	dk = wk
	goto cO
cP:
	if dk != 0 {
		bN = dk
		dl = bM
		goto t
	}
	x = H
	goto b
cQ:
	k7 = base.B2i32(bN < 0)
	if bN < 0 {
		lb = k7
		lc = dl
		ld = ae
		goto cY
	}
	k8 = k7
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = 5
	bO = r + 176
	goto cU
cV:
	la = 1
	m.StepsLeft = b - 1
	wq = Fn8516(m, ae, 42, la, bO)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == la {
		d = T
		e = bO
		f = aj
		g = dm
		h = H
		i = ae
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 27
		goto a
	}
	f6 = wq
	goto cW
cX:
	k2 = bO
	dg = dm
	f4 = H
	ae = f6
	U = H
	goto cw
cZ:
	le = lb
	goto c0
c2:
	dp = lf
	goto c3
c4:
	if dp != 0 {
		gs = T
		gt = do
		gu = aj
		gv = dp
		dB = H
		gw = dn
		dC = U
		goto dB
	}
	ww = m.G0
	lg = 16
	f7 = ww - lg
	m.G0 = f7
	lh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = lh
	wx = *(*int32)(unsafe.Add(a, uint32(lh+8)))
	m.StepsLeft = b - 1
	wy = Fn8479(m, wx)
	a = m.M
	b = m.StepsLeft
	m.G0 = f7 + lg
	dq = base.B2i32(wy != 0)
	goto c5
c6:
	if dq != 0 {
		gg = do
		ls = dq
		goto da
	}
	wA = m.G0
	f8 = wA - 16
	m.G0 = f8
	li = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f8)+12)) = li
	wB = *(*int32)(unsafe.Add(a, uint32(li+8)))
	m.StepsLeft = b - 1
	lj = Fn8496(m, wB)
	a = m.M
	b = m.StepsLeft
	if lj != 0 {
		goto io
	}
	dr = 0
ip:
	m.G0 = f8 + 16
	lk = 0
	ll = base.B2i32(dr&1 == lk)
	if ll == lk {
		goto iq
	}
	m.StepsLeft = b - 1
	wE = Fn7835(m, dr)
	a = m.M
	b = m.StepsLeft
	lm = wE
ir:
	ds = lm
	f9 = ll
	goto c7
io:
	wC = *(*int32)(unsafe.Add(a, uint32(lj+8)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC+32)))
	dr = wD
	goto ip
iq:
	lm = dr<<8 | 14
	goto ir
c8:
	bP = 0
	wG = m.G1
	if wG == 2 {
		goto is
	}
	dt = T
	ga = ds
	gb = bP
	gc = bP
	gd = bP
	ln = bP
it:
	wR = m.G1
	if wR == 2 {
		goto iu
	}
	lo = bP
iv:
	wY = m.G1
	if wY == 0 {
		goto iw
	}
	ge = ln
ix:
	w0 = m.G1
	lp = 0
	if base.B2i32(w0 == lp)|base.B2i32(lo == lp) != 0 {
		goto iy
	}
	lq = dt
iz:
	w3 = m.G1
	if w3 == 0 {
		goto iA
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	xd = m.G1
	if xd == 1 {
		d = T
		e = ds
		f = aj
		g = f9
		h = H
		i = dn
		j = U
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 28
		goto a
	}
	gf = lr
	goto c9
is:
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ - 24
	wK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(wK)))
	wL = *(*int32)(unsafe.Add(a, uint32(bi)))
	wM = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	wN = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	wO = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	wP = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	wQ = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	dt = wL
	ga = wM
	gb = wN
	gc = wO
	gd = wP
	ln = wQ
	goto it
iB:
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = 0
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 + 4
	w9 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dt
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = gd
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = ge
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc + 24
	lr = 0
	goto Q
iu:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 4
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	lo = wX
	goto iv
iw:
	m.StepsLeft = b - 1
	wZ = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	ge = wZ
	goto ix
iy:
	m.StepsLeft = b - 1
	w1 = Fn3737(m, dt, ga, gb, gc, gd, ge)
	a = m.M
	b = m.StepsLeft
	w2 = m.G1
	if w2 == 1 {
		goto iB
	}
	lq = w1
	goto iz
iA:
	lr = lq
	goto Q
db:
	lt = 1
	gh = U >> (uint(lt) % 32)
	gi = H >> (uint(lt) % 32)
	xg = base.B2i32(gi < gh)
	if gi < gh {
		x = gg
		goto b
	}
	lu = 1
	lv = xg
	lw = gh - lu
	lx = gi + lu
	goto dc
de:
	if 0 <= ak^au {
		goto iC
	}
	xj = base.I32_div_s(ak+au, int32(2))
	gm = xj
iD:
	lA = 1
	aK = gm
	av = gm<<(uint(lA)%32) | lA
	aR = gj
	goto df
iC:
	xi = base.I32_div_s(au-ak, int32(2))
	gm = ak + xi
	goto iD
dg:
	m.StepsLeft = b - 1
	xl = Fn8668(m, av)
	a = m.M
	b = m.StepsLeft
	xm = m.G1
	if xm == 1 {
		d = aK
		e = av
		f = gk
		g = aR
		h = gl
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 29
		goto a
	}
	Q = xl
	goto dh
di:
	gn = gk
	goto dj
dk:
	if gn == 0 {
		goto iE
	}
	lB = base.B2i32(Q != 6)
	if lB == 0 {
		goto iF
	}
	lC = 0
	lD = base.B2i32(4 <= uint32(Q))
	if lD == lC {
		gp = lD
		gq = lC
		goto u
	}
	xq = *(*int32)(unsafe.Add(a, _consts[3]))
	du = xq
	goto dl
iE:
	xp = base.B2i32(Q == 1)
	if Q == 1 {
		x = av
		goto b
	}
	gp = xp
	gq = int32(uint32(Q) >> 31)
	goto u
iF:
	dy = av
	gr = lB
	bR = 1
	goto dy
dm:
	m.StepsLeft = b - 1
	xs = Fn5966(m, Q, du)
	a = m.M
	b = m.StepsLeft
	xt = m.G1
	if xt == 1 {
		d = aK
		e = av
		f = du
		g = aR
		h = Q
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 30
		goto a
	}
	dv = xs
	goto dn
do:
	xv = base.B2i32(dv == 0)
	if dv == 0 {
		l6 = aK
		l7 = av
		gP = xv
		gQ = aR
		aV = Q
		gR = ak
		gS = au
		h2 = s
		h3 = t
		h4 = u
		ic = v
		id = w
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = 1
	dw = r + 160
	goto dp
dq:
	lE = 1
	m.StepsLeft = b - 1
	xx = Fn8516(m, Q, 135, lE, dw)
	a = m.M
	b = m.StepsLeft
	xy = m.G1
	if xy == lE {
		d = aK
		e = av
		f = dw
		g = aR
		h = Q
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 31
		goto a
	}
	dx = xx
	goto dr
ds:
	lF = 1
	m.StepsLeft = b - 1
	xA = Fn3158(m, dx, Q, lF)
	a = m.M
	b = m.StepsLeft
	xB = m.G1
	if xB == lF {
		d = aK
		e = av
		f = dx
		g = aR
		h = Q
		i = ak
		j = au
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 32
		goto a
	}
	bQ = xA
	goto dt
du:
	lG = dx
	lH = bQ
	goto dv
dw:
	lI = av
	goto dx
dz:
	if bR != 0 {
		goto iG
	}
	dz = aK
iH:
	dA = dz + 1
	if bR != 0 {
		goto iI
	}
	bS = au
iJ:
	lJ = base.B2i32(dA < bS)
	if dA < bS {
		ly = lJ
		gj = dy
		gk = gr
		lz = dA
		gl = bR
		ak = dz
		au = bS
		goto dd
	}
	lK = lJ
	lL = dA
	lM = dz
	lN = bS
	goto dA
iG:
	dz = ak
	goto iH
iI:
	bS = aK
	goto iJ
dC:
	m.StepsLeft = b - 1
	xI = Fn6754(m, dC, dB, 0)
	a = m.M
	b = m.StepsLeft
	xJ = m.G1
	if xJ == 1 {
		d = gs
		e = gt
		f = gu
		g = gv
		h = dB
		i = gw
		j = dC
		l = s
		n = t
		o = u
		p = v
		q = w
		k = 33
		goto a
	}
	gx = xI
	goto dD
dF:
	xM = *(*int32)(unsafe.Add(a, _consts[6]))
	if aS == 0 {
		goto R
	}
	if aS&3 != 0 {
		goto R
	}
	bT = aS + 4
f:
	dD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dD == 0 {
		goto iK
	}
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	if xN&8220 != 0 {
		goto iL
	}
	lS = dD
iM:
	gD = lS
iN:
	*(*int32)(unsafe.Add(a, uint32(r))) = gD
	gE = gD
	dE = xM
	goto dG
R:
	switch aS {
	case 0:
		bT = 18728596
		goto f
	default:
	case 2:
		goto iO
	case 6:
		goto iP
	}
	if aS&1 != 0 {
		goto iQ
	}
	lQ = 18730076
iR:
	bT = lQ
	goto f
iP:
	bT = 18728592
	goto f
iO:
	bT = 18728588
	goto f
iQ:
	lQ = 18728524
	goto iR
iK:
	gD = 0
	goto iN
iL:
	lR = dD
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(lR+20)))
	xO = int32(*(*uint16)(unsafe.Add(a, uint32(gC))))
	if xO&8220 != 0 {
		lR = gC
		goto iS
	}
	lS = gC
	goto iM
dH:
	m.StepsLeft = b - 1
	Fn3887(m, dE, 16962181, r)
	a = m.M
	b = m.StepsLeft
	xQ = m.G1
	if xQ == 1 {
		d = gE
		e = dE
		f = gy
		g = gz
		h = aS
		i = gA
		j = gB
		l = hT
		n = hU
		o = hV
		p = h6
		q = h7
		k = 34
		goto a
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	xT = *(*int32)(unsafe.Add(a, _consts[6]))
	if aT == 0 {
		goto S
	}
	if aT&3 != 0 {
		goto S
	}
	bU = aT + 4
g:
	dF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if dF == 0 {
		goto iT
	}
	xU = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if xU&8220 != 0 {
		goto iU
	}
	lX = dF
iV:
	lY = lX
iW:
	*(*int32)(unsafe.Add(a, uint32(r)+240)) = lY
	dG = r + 240
	dH = xT
	goto dM
S:
	switch aT {
	case 0:
		bU = 18728596
		goto g
	default:
	case 2:
		goto iX
	case 6:
		goto iY
	}
	if aT&1 != 0 {
		goto iZ
	}
	lV = 18730076
i0:
	bU = lV
	goto g
iY:
	bU = 18728592
	goto g
iX:
	bU = 18728588
	goto g
iZ:
	lV = 18728524
	goto i0
iT:
	lY = 0
	goto iW
iU:
	lW = dF
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(lW+20)))
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	if xV&8220 != 0 {
		lW = gJ
		goto i1
	}
	lX = gJ
	goto iV
dN:
	m.StepsLeft = b - 1
	Fn3887(m, dH, 16962181, dG)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		d = dG
		e = dH
		f = gF
		g = gG
		h = gH
		i = aT
		j = gI
		l = hW
		n = hX
		o = hY
		p = h8
		q = h9
		k = 35
		goto a
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	x0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if aU == 0 {
		goto T
	}
	if aU&3 != 0 {
		goto T
	}
	bV = aU + 4
h:
	dI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dI == 0 {
		goto i2
	}
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(dI))))
	if x1&8220 != 0 {
		goto i3
	}
	l4 = dI
i4:
	l5 = l4
i5:
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = l5
	dJ = r + 192
	dK = x0
	goto dS
T:
	switch aU {
	case 0:
		bV = 18728596
		goto h
	default:
	case 2:
		goto i6
	case 6:
		goto i7
	}
	if aU&1 != 0 {
		goto i8
	}
	l2 = 18730076
i9:
	bV = l2
	goto h
i7:
	bV = 18728592
	goto h
i6:
	bV = 18728588
	goto h
i8:
	l2 = 18728524
	goto i9
i2:
	l5 = 0
	goto i5
i3:
	l3 = dI
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	x2 = int32(*(*uint16)(unsafe.Add(a, uint32(gO))))
	if x2&8220 != 0 {
		l3 = gO
		goto ja
	}
	l4 = gO
	goto i4
dT:
	m.StepsLeft = b - 1
	Fn3887(m, dK, 16962181, dJ)
	a = m.M
	b = m.StepsLeft
	x4 = m.G1
	if x4 == 1 {
		d = dJ
		e = aU
		f = gK
		g = gL
		h = gM
		i = dK
		j = gN
		l = hZ
		n = h0
		o = h1
		p = ia
		q = ib
		k = 36
		goto a
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	x7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if aV == 0 {
		goto U
	}
	if aV&3 != 0 {
		goto U
	}
	bW = aV + 4
i:
	dL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dL == 0 {
		goto jb
	}
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if x8&8220 != 0 {
		goto jc
	}
	ma = dL
jd:
	mb = ma
je:
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = mb
	dM = r + 144
	dN = x7
	goto dY
U:
	switch aV {
	case 0:
		bW = 18728596
		goto i
	default:
	case 2:
		goto jf
	case 6:
		goto jg
	}
	if aV&1 != 0 {
		goto jh
	}
	l8 = 18730076
ji:
	bW = l8
	goto i
jg:
	bW = 18728592
	goto i
jf:
	bW = 18728588
	goto i
jh:
	l8 = 18728524
	goto ji
jb:
	mb = 0
	goto je
jc:
	l9 = dL
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l9+20)))
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(gT))))
	if x9&8220 != 0 {
		l9 = gT
		goto jj
	}
	ma = gT
	goto jd
dZ:
	m.StepsLeft = b - 1
	Fn3887(m, dN, 16962181, dM)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		d = dM
		e = dN
		f = gP
		g = gQ
		h = aV
		i = gR
		j = gS
		l = h2
		n = h3
		o = h4
		p = ic
		q = id
		k = 37
		goto a
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	bY = bX
	goto d3
d4:
	if bY != 0 {
		ml = bY
		dS = aF
		goto ee
	}
	if aw != 0 {
		L = al
		b2 = bY
		bk = aF
		goto d
	}
	if V == 0 {
		goto V
	}
	if V&2 != 0 {
		goto V
	}
	mc = *(*int32)(unsafe.Add(a, uint32(V)))
	yf = base.B2i32(mc&31 == 10)
	if mc&31 == 10 {
		L = al
		b2 = yf
		bk = aF
		goto d
	}
V:
	yg = *(*int32)(unsafe.Add(a, _consts[46]))
	bZ = yg
	goto d5
d6:
	md = yh
	goto d7
d8:
	yi = m.G1
	if base.B2i32(yi == 0)|base.B2i32(c == 38) != 0 {
		goto jk
	}
	gU = bZ
jl:
	yl = m.G1
	if yl == 0 {
		goto jm
	}
jn:
	dO = gU
	goto d9
jk:
	m.StepsLeft = b - 1
	yj = Fn7829(m, 16936011, 8)
	a = m.M
	b = m.StepsLeft
	yk = m.G1
	if yk == 1 {
		d = al
		e = bZ
		f = aE
		g = aF
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 38
		goto a
	}
	gU = yj
	goto jl
jm:
	*(*int32)(unsafe.Add(a, _consts[46])) = gU
	goto jn
ea:
	gV = 0
	yn = m.G1
	if yn == 2 {
		goto jo
	}
	dQ = V
	gW = dO
	gX = gV
	gY = gV
jp:
	yw = m.G1
	yx = m.G1
	if yx == 2 {
		goto jq
	}
	me = gV
jr:
	if base.B2i32(yw == 0)|base.B2i32(me == 0) != 0 {
		goto js
	}
	mg = dQ
jt:
	yG = m.G1
	if yG == 0 {
		goto ju
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	yQ = m.G1
	if yQ == 1 {
		d = al
		e = dO
		f = aE
		g = aF
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 39
		goto a
	}
	a1 = mh
	goto eb
jo:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 16
	yr = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(yr)))
	ys = *(*int32)(unsafe.Add(a, uint32(dP)))
	yt = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	yu = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	yv = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = ys
	gW = yt
	gX = yu
	gY = yv
	goto jp
jv:
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = mf
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL + 4
	yM = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = gY
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP + 16
	mh = 0
	goto W
jq:
	yy = m.G2
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = yA - 4
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	me = yD
	goto jr
js:
	mf = 0
	m.StepsLeft = b - 1
	yE = Fn8528(m, dQ, gW, gX, gY, 10, mf)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		goto jv
	}
	mg = yE
	goto jt
ju:
	mh = mg
	goto W
ec:
	gZ = base.B2i32(10 < uint32(a1))
	if 10 < uint32(a1) {
		L = al
		b2 = a1
		bk = gZ
		goto d
	}
	mi = base.B2i32(int32(1)<<(uint(a1)%32)&1029 == 0)
	if int32(1)<<(uint(a1)%32)&1029 == 0 {
		L = al
		b2 = mi
		bk = gZ
		goto d
	}
	mj = mi
	mk = gZ
	goto ed
ef:
	yT = *(*int32)(unsafe.Add(a, _consts[6]))
	b0 = yT
	goto eg
eh:
	dT = 0
	yV = m.G1
	if yV == 2 {
		goto jw
	}
	a2 = am
	mm = dT
	mn = dT
	mo = dT
jx:
	y4 = m.G1
	if y4 == 2 {
		goto jy
	}
	mp = dT
jz:
	zb = m.G1
	if zb == 0 {
		goto jA
	}
	g1 = a2
	dV = mm
	g2 = mn
	g3 = mo
jB:
	zf = m.G1
	mr = 0
	if base.B2i32(zf == mr)|base.B2i32(mp == mr) != 0 {
		goto jC
	}
	dW = dV
jD:
	zi = m.G1
	if zi == 0 {
		goto jE
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	zu = m.G1
	if zu == 1 {
		d = al
		e = b0
		f = aE
		g = dS
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 40
		goto a
	}
	g5 = mt
	goto ei
jw:
	yW = m.G2
	yX = m.G2
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(yW))) = yY - 16
	yZ = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(yZ)))
	y0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	y1 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	y2 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	y3 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	a2 = y0
	mm = y1
	mn = y3
	mo = y2
	goto jx
jF:
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zm))) = 0
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp + 4
	zq = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = g1
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = g2
	zr = m.G2
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = zt + 16
	mt = 0
	goto X
jy:
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 - 4
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	mp = za
	goto jz
jA:
	zc = m.G0
	g0 = zc - 16
	m.G0 = g0
	if a2 == 0 {
		goto Y
	}
	if a2&3 != 0 {
		goto Y
	}
	b1 = a2 + 4
j:
	zd = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.StepsLeft = b - 1
	ze = Fn5947(m, zd)
	a = m.M
	b = m.StepsLeft
	g1 = 0
	dV = ze
	g2 = g0 + 15
	g3 = g0
	goto jB
Y:
	switch a2 {
	case 0:
		b1 = 18728596
		goto j
	default:
	case 2:
		goto jG
	case 6:
		goto jH
	}
	if a2&1 != 0 {
		goto jI
	}
	mq = 18730076
jJ:
	b1 = mq
	goto j
jH:
	b1 = 18728592
	goto j
jG:
	b1 = 18728588
	goto j
jI:
	mq = 18728524
	goto jJ
jC:
	m.StepsLeft = b - 1
	zg = Fn8321(m, dV, g2, 4561)
	a = m.M
	b = m.StepsLeft
	zh = m.G1
	if zh == 1 {
		goto jF
	}
	dW = zg
	goto jD
jE:
	if dW == 2 {
		g4 = g1
		goto Z
	}
	ms = dW + 16
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+1)))
	if zj&32 == 0 {
		g4 = ms
		goto Z
	}
	zk = *(*int32)(unsafe.Add(a, uint32(ms)))
	g4 = zk
Z:
	m.G0 = g3 + 16
	mt = g4
	goto X
ej:
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = g5
	dY = r + 128
	goto ek
el:
	m.StepsLeft = b - 1
	Fn3887(m, b0, 16812749, dY)
	a = m.M
	b = m.StepsLeft
	zx = m.G1
	if zx == 1 {
		d = dY
		e = b0
		f = aE
		g = dS
		h = aw
		i = V
		j = am
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 41
		goto a
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	zA = m.G0
	mu = 16
	g6 = zA - mu
	m.G0 = g6
	mv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = mv
	zB = *(*int32)(unsafe.Add(a, uint32(mv+8)))
	m.StepsLeft = b - 1
	zC = Fn8479(m, zB)
	a = m.M
	b = m.StepsLeft
	m.G0 = g6 + mu
	dZ = base.B2i32(base.B2i32(zC != 0) == 0)
	goto ep
eq:
	if dZ != 0 {
		hK = L
		nq = dZ
		nr = aE
		ns = bk
		nt = aw
		nu = V
		nv = am
		goto fI
	}
	mw = 2
	mx = -1
	goto er
et:
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = af
	d2 = r + 112
	goto eu
ev:
	mz = 1
	m.StepsLeft = b - 1
	zG = Fn8516(m, W, 43, mz, d2)
	a = m.M
	b = m.StepsLeft
	zH = m.G1
	if zH == mz {
		d = L
		e = ax
		f = d0
		g = d2
		h = af
		i = W
		j = d1
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 42
		goto a
	}
	K = zG
	goto ew
ex:
	m.StepsLeft = b - 1
	zJ = Fn8668(m, K)
	a = m.M
	b = m.StepsLeft
	zK = m.G1
	if zK == 1 {
		d = L
		e = ax
		f = d0
		g = K
		h = af
		i = W
		j = d1
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 43
		goto a
	}
	I = zJ
	goto ey
ez:
	g7 = d0
	goto eA
eB:
	if g7 == 0 {
		goto jK
	}
	if I == 6 {
		d8 = I
		b5 = K
		goto eO
	}
	zO = base.B2i32(uint32(I) < 4)
	if uint32(I) < 4 {
		b6 = ax
		b7 = zO
		g9 = af
		b8 = I
		goto w
	}
	zP = *(*int32)(unsafe.Add(a, _consts[3]))
	d3 = zP
	goto eC
jK:
	zN = base.B2i32(I != 1)
	if I != 1 {
		d7 = zN
		b4 = I
		goto v
	}
	x = K
	goto b
eD:
	m.StepsLeft = b - 1
	zR = Fn5966(m, I, d3)
	a = m.M
	b = m.StepsLeft
	zS = m.G1
	if zS == 1 {
		d = L
		e = ax
		f = d3
		g = K
		h = af
		i = W
		j = I
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 44
		goto a
	}
	d4 = zR
	goto eE
eF:
	if d4 == 0 {
		ne = L
		nf = ax
		hA = d4
		hB = K
		hC = af
		hD = W
		aX = I
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = 1
	d5 = r + 96
	goto eG
eH:
	mA = 1
	m.StepsLeft = b - 1
	zV = Fn8516(m, I, 135, mA, d5)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == mA {
		d = L
		e = ax
		f = d5
		g = K
		h = af
		i = W
		j = I
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 45
		goto a
	}
	b3 = zV
	goto eI
eJ:
	mB = 1
	m.StepsLeft = b - 1
	zY = Fn3158(m, b3, I, mB)
	a = m.M
	b = m.StepsLeft
	zZ = m.G1
	if zZ == mB {
		d = L
		e = ax
		f = b3
		g = K
		h = af
		i = W
		j = I
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 46
		goto a
	}
	d6 = zY
	goto eK
eL:
	if d6 != 0 {
		d7 = b3
		b4 = d6
		goto v
	}
	x = K
	goto b
eM:
	mD = b4
	mE = d7
	goto eN
eP:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 5
	d9 = r + 32
	goto eQ
eR:
	mF = 1
	m.StepsLeft = b - 1
	z4 = Fn8516(m, af, 42, mF, d9)
	a = m.M
	b = m.StepsLeft
	z5 = m.G1
	if z5 == mF {
		d = L
		e = d9
		f = b5
		g = K
		h = af
		i = W
		j = d8
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 47
		goto a
	}
	g8 = z4
	goto eS
eT:
	ax = b5
	d0 = b5
	my = K
	af = g8
	W = K
	d1 = d8
	goto es
eU:
	ea = g9
	goto eV
eW:
	if ea != 0 {
		hu = L
		hv = b6
		hw = b7
		en = K
		hx = ea
		eo = W
		hy = b8
		goto ft
	}
	z9 = m.G0
	mG = 16
	ha = z9 - mG
	m.G0 = ha
	mH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ha)+12)) = mH
	Aa = *(*int32)(unsafe.Add(a, uint32(mH+8)))
	m.StepsLeft = b - 1
	Ab = Fn8479(m, Aa)
	a = m.M
	b = m.StepsLeft
	m.G0 = ha + mG
	eb = base.B2i32(Ab != 0)
	goto eX
eY:
	if eb != 0 {
		hj = b6
		hk = K
		goto e2
	}
	Ad = m.G0
	hb = Ad - 16
	m.G0 = hb
	mI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hb)+12)) = mI
	Ae = *(*int32)(unsafe.Add(a, uint32(mI+8)))
	m.StepsLeft = b - 1
	mJ = Fn8496(m, Ae)
	a = m.M
	b = m.StepsLeft
	if mJ != 0 {
		goto jL
	}
	ec = 0
jM:
	m.G0 = hb + 16
	mK = 0
	mL = base.B2i32(ec&1 == mK)
	if mL == mK {
		goto jN
	}
	m.StepsLeft = b - 1
	Ah = Fn7835(m, ec)
	a = m.M
	b = m.StepsLeft
	mM = Ah
jO:
	ed = mM
	hc = mL
	goto eZ
jL:
	Af = *(*int32)(unsafe.Add(a, uint32(mJ+8)))
	Ag = *(*int32)(unsafe.Add(a, uint32(Af+32)))
	ec = Ag
	goto jM
jN:
	mM = ec<<8 | 14
	goto jO
e0:
	b9 = 0
	Aj = m.G1
	if Aj == 2 {
		goto jP
	}
	ee = L
	hd = ed
	he = b9
	hf = b9
	hg = b9
	mN = b9
jQ:
	Au = m.G1
	if Au == 2 {
		goto jR
	}
	mO = b9
jS:
	AB = m.G1
	if AB == 0 {
		goto jT
	}
	hh = mN
jU:
	AD = m.G1
	mP = 0
	if base.B2i32(AD == mP)|base.B2i32(mO == mP) != 0 {
		goto jV
	}
	mQ = ee
jW:
	AG = m.G1
	if AG == 0 {
		goto jX
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	AQ = m.G1
	if AQ == 1 {
		d = L
		e = ed
		f = b7
		g = hc
		h = eb
		i = W
		j = b8
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 48
		goto a
	}
	hi = mR
	goto e1
jP:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 24
	An = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(An)))
	Ao = *(*int32)(unsafe.Add(a, uint32(bl)))
	Ap = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Aq = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	Ar = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	As = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	At = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	ee = Ao
	hd = Ap
	he = Aq
	hf = Ar
	hg = As
	mN = At
	goto jQ
jY:
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	*(*int32)(unsafe.Add(a, uint32(AI))) = 0
	AJ = m.G2
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AJ))) = AL + 4
	AM = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ee
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = hf
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = hg
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = hh
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP + 24
	mR = 0
	goto aa
jR:
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax - 4
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	mO = AA
	goto jS
jT:
	m.StepsLeft = b - 1
	AC = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	hh = AC
	goto jU
jV:
	m.StepsLeft = b - 1
	AE = Fn3737(m, ee, hd, he, hf, hg, hh)
	a = m.M
	b = m.StepsLeft
	AF = m.G1
	if AF == 1 {
		goto jY
	}
	mQ = AE
	goto jW
jX:
	mR = mQ
	goto aa
e3:
	mS = 1
	ef = hk >> (uint(mS) % 32)
	hl = W >> (uint(mS) % 32)
	AT = base.B2i32(hl < ef)
	if hl < ef {
		x = hj
		goto b
	}
	mT = 1
	mU = ef
	mV = AT
	mW = ef - mT
	mX = hl + mT
	goto e4
e6:
	if 0 <= an^ay {
		goto jZ
	}
	AW = base.I32_div_s(an+ay, int32(2))
	hp = AW
j0:
	m0 = 1
	aL = hp
	az = hp<<(uint(m0)%32) | m0
	aW = hm
	goto e7
jZ:
	AV = base.I32_div_s(ay-an, int32(2))
	hp = an + AV
	goto j0
e8:
	m.StepsLeft = b - 1
	AY = Fn8668(m, az)
	a = m.M
	b = m.StepsLeft
	AZ = m.G1
	if AZ == 1 {
		d = aL
		e = az
		f = hn
		g = aW
		h = ho
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 49
		goto a
	}
	R = AY
	goto e9
fa:
	hq = hn
	goto fb
fc:
	if hq == 0 {
		goto j1
	}
	m1 = base.B2i32(R != 6)
	if m1 == 0 {
		goto j2
	}
	m2 = 0
	m3 = base.B2i32(4 <= uint32(R))
	if m3 == m2 {
		hr = m3
		hs = m2
		goto x
	}
	A3 = *(*int32)(unsafe.Add(a, _consts[3]))
	eg = A3
	goto fd
j1:
	A2 = base.B2i32(R == 1)
	if R == 1 {
		x = az
		goto b
	}
	hr = A2
	hs = int32(uint32(R) >> 31)
	goto x
j2:
	ek = az
	ht = m1
	cb = 1
	goto fq
fe:
	m.StepsLeft = b - 1
	A5 = Fn5966(m, R, eg)
	a = m.M
	b = m.StepsLeft
	A6 = m.G1
	if A6 == 1 {
		d = aL
		e = az
		f = eg
		g = aW
		h = R
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 50
		goto a
	}
	eh = A5
	goto ff
fg:
	if eh == 0 {
		nk = aL
		nl = az
		hF = eh
		hG = aW
		aY = R
		hH = an
		hI = ay
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 1
	ei = r - -64
	goto fh
fi:
	m4 = 1
	m.StepsLeft = b - 1
	A9 = Fn8516(m, R, 135, m4, ei)
	a = m.M
	b = m.StepsLeft
	Ba = m.G1
	if Ba == m4 {
		d = aL
		e = az
		f = ei
		g = aW
		h = R
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 51
		goto a
	}
	ej = A9
	goto fj
fk:
	m5 = 1
	m.StepsLeft = b - 1
	Bc = Fn3158(m, ej, R, m5)
	a = m.M
	b = m.StepsLeft
	Bd = m.G1
	if Bd == m5 {
		d = aL
		e = az
		f = ej
		g = aW
		h = R
		i = an
		j = ay
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 52
		goto a
	}
	ca = Bc
	goto fl
fm:
	m6 = ej
	m7 = ca
	goto fn
fo:
	m8 = az
	goto fp
fr:
	if cb != 0 {
		goto j3
	}
	el = aL
j4:
	em = el + 1
	if cb != 0 {
		goto j5
	}
	cc = ay
j6:
	m9 = base.B2i32(em < cc)
	if em < cc {
		mY = m9
		hm = ek
		hn = ht
		mZ = em
		ho = cb
		an = el
		ay = cc
		goto e5
	}
	na = m9
	nb = em
	nc = el
	nd = cc
	goto fs
j3:
	el = an
	goto j4
j5:
	cc = aL
	goto j6
fu:
	m.StepsLeft = b - 1
	Bk = Fn6754(m, en, eo, 0)
	a = m.M
	b = m.StepsLeft
	Bl = m.G1
	if Bl == 1 {
		d = hu
		e = hv
		f = hw
		g = en
		h = hx
		i = eo
		j = hy
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 53
		goto a
	}
	hz = Bk
	goto fv
fx:
	Bo = *(*int32)(unsafe.Add(a, _consts[6]))
	if aX == 0 {
		goto ab
	}
	if aX&3 != 0 {
		goto ab
	}
	cd = aX + 4
k:
	ep = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ep == 0 {
		goto j7
	}
	Bp = int32(*(*uint16)(unsafe.Add(a, uint32(ep))))
	if Bp&8220 != 0 {
		goto j8
	}
	ni = ep
j9:
	nj = ni
ka:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = nj
	eq = r + 80
	er = Bo
	goto fy
ab:
	switch aX {
	case 0:
		cd = 18728596
		goto k
	default:
	case 2:
		goto kb
	case 6:
		goto kc
	}
	if aX&1 != 0 {
		goto kd
	}
	ng = 18730076
ke:
	cd = ng
	goto k
kc:
	cd = 18728592
	goto k
kb:
	cd = 18728588
	goto k
kd:
	ng = 18728524
	goto ke
j7:
	nj = 0
	goto ka
j8:
	nh = ep
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(nh+20)))
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(hE))))
	if Bq&8220 != 0 {
		nh = hE
		goto kf
	}
	ni = hE
	goto j9
fz:
	m.StepsLeft = b - 1
	Fn3887(m, er, 16962181, eq)
	a = m.M
	b = m.StepsLeft
	Bs = m.G1
	if Bs == 1 {
		d = eq
		e = er
		f = hA
		g = hB
		h = hC
		i = hD
		j = aX
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 54
		goto a
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	Bv = *(*int32)(unsafe.Add(a, _consts[6]))
	if aY == 0 {
		goto ac
	}
	if aY&3 != 0 {
		goto ac
	}
	ce = aY + 4
l:
	es = *(*int32)(unsafe.Add(a, uint32(ce)))
	if es == 0 {
		goto kg
	}
	Bw = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	if Bw&8220 != 0 {
		goto kh
	}
	no = es
ki:
	np = no
kj:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = np
	et = r + 48
	eu = Bv
	goto fE
ac:
	switch aY {
	case 0:
		ce = 18728596
		goto l
	default:
	case 2:
		goto kk
	case 6:
		goto kl
	}
	if aY&1 != 0 {
		goto km
	}
	nm = 18730076
kn:
	ce = nm
	goto l
kl:
	ce = 18728592
	goto l
kk:
	ce = 18728588
	goto l
km:
	nm = 18728524
	goto kn
kg:
	np = 0
	goto kj
kh:
	nn = es
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(nn+20)))
	Bx = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	if Bx&8220 != 0 {
		nn = hJ
		goto ko
	}
	no = hJ
	goto ki
fF:
	m.StepsLeft = b - 1
	Fn3887(m, eu, 16962181, et)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		d = et
		e = eu
		f = hF
		g = hG
		h = aY
		i = hH
		j = hI
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 55
		goto a
	}
	goto fG
fH:
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	BC = m.G0
	hL = BC - 16
	m.G0 = hL
	nw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hL)+12)) = nw
	BD = *(*int32)(unsafe.Add(a, uint32(nw+8)))
	m.StepsLeft = b - 1
	nx = Fn8496(m, BD)
	a = m.M
	b = m.StepsLeft
	if nx != 0 {
		goto kp
	}
	ev = 0
kq:
	m.G0 = hL + 16
	if ev&1 != 0 {
		goto kr
	}
	m.StepsLeft = b - 1
	BG = Fn7835(m, ev)
	a = m.M
	b = m.StepsLeft
	ny = BG
ks:
	ew = ny
	goto fK
kp:
	BE = *(*int32)(unsafe.Add(a, uint32(nx+8)))
	BF = *(*int32)(unsafe.Add(a, uint32(BE+32)))
	ev = BF
	goto kq
kr:
	ny = ev<<8 | 14
	goto ks
fL:
	cf = 0
	BI = m.G1
	if BI == 2 {
		goto kt
	}
	ex = hK
	hM = ew
	hN = cf
	hO = cf
	hP = cf
	nz = cf
ku:
	BT = m.G1
	if BT == 2 {
		goto kv
	}
	nA = cf
kw:
	B0 = m.G1
	if B0 == 0 {
		goto kx
	}
	hQ = nz
ky:
	B2 = m.G1
	nB = 0
	if base.B2i32(B2 == nB)|base.B2i32(nA == nB) != 0 {
		goto kz
	}
	nC = ex
kA:
	B5 = m.G1
	if B5 == 0 {
		goto kB
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Cf = m.G1
	if Cf == 1 {
		d = hK
		e = ew
		f = nr
		g = ns
		h = nt
		i = nu
		j = nv
		l = B
		n = C
		o = D
		p = E
		q = F
		k = 56
		goto a
	}
	nE = nD
	goto fM
kt:
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL - 24
	BM = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(BM)))
	BN = *(*int32)(unsafe.Add(a, uint32(bn)))
	BO = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	BP = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	BQ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	BR = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	BS = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	ex = BN
	hM = BO
	hN = BP
	hO = BQ
	hP = BR
	nz = BS
	goto ku
kC:
	B6 = m.G2
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	*(*int32)(unsafe.Add(a, uint32(B7))) = 0
	B8 = m.G2
	B9 = m.G2
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)))
	*(*int32)(unsafe.Add(a, uint32(B8))) = Ca + 4
	Cb = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ex
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = hM
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = hN
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = hO
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = hP
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = hQ
	Cc = m.G2
	Cd = m.G2
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = Ce + 24
	nD = 0
	goto ad
kv:
	BU = m.G2
	BV = m.G2
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	*(*int32)(unsafe.Add(a, uint32(BU))) = BW - 4
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	nA = BZ
	goto kw
kx:
	m.StepsLeft = b - 1
	B1 = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	hQ = B1
	goto ky
kz:
	m.StepsLeft = b - 1
	B3 = Fn3737(m, ex, hM, hN, hO, hP, hQ)
	a = m.M
	b = m.StepsLeft
	B4 = m.G1
	if B4 == 1 {
		goto kC
	}
	nC = B3
	goto kA
kB:
	nD = nC
	goto ad
fN:
	m.G0 = r + 272
	m.StepsLeft = b
	return x
}
func Fn7035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, lV, lW, lX, lY, lZ, cx, l6, l7, l8, l9, ma, mb, mc, h, j int32
	var k, i, l, n, o, md, me, mf, mg, mh, mi, mj, mk, ia, ml, mm int32
	var mn, mo, mp, aw, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, an, ib, dj, ic, T, q, id, f, er, U, r int32
	var es, et, Y, p, eu, dk, mH, mI, mJ, mK, mL, mM, mN, s, mO, mP int32
	var ie, gw, c, mQ, mR, gx, ig, dl, ih, ii, ij, ik, il, mS, im, in int32
	var io, mT, ip, iq, mU, mV, gy, ev, gz, ew, ex, ir, gA, ey, is, ez int32
	var cb, cO, gB, it, iu, eA, iv, gC, iw, ix, gD, gE, iy, iz, iA, gF int32
	var eB, eC, eD, eE, eF, eG, gG, eH, gH, X, cy, bo, bp, ax, V, mW int32
	var bq, mX, iB, iC, gI, iD, mY, gJ, gK, eI, gL, mZ, iE, m0, cz, cP int32
	var eJ, m1, iF, iG, m2, m3, ay, m4, iH, m5, eK, cc, m6, m7, iI, m8 int32
	var eL, m9, iJ, na, eM, dm, nb, iK, nc, nd, a2, ne, nf, iL, iM, ng int32
	var eN, dn, do, nh, ni, nj, gM, nk, eO, nl, iN, nm, dp, eP, dq, eQ int32
	var nn, no, iO, np, nq, nr, iP, ns, nt, iQ, eR, gN, gO, nu, eS, nv int32
	var nw, nx, gP, iR, ny, iS, cA, cB, cC, bh, nz, nA, iT, eT, iU, dr int32
	var ds, dt, du, nB, gQ, gR, gS, cd, ce, cf, cg, ch, nC, iV, nD, gT int32
	var iW, cQ, cD, dv, nE, gU, nF, nG, bi, nH, nI, eU, nJ, eV, ci, aW int32
	var az, eW, bj, eX, eY, cj, nK, iX, iY, nL, dw, br, eZ, cE, nM, dx int32
	var nN, e0, iZ, nO, e1, gV, e2, nP, nQ, nR, i0, nS, nT, i1, cR, gW int32
	var cF, nU, i2, i3, e3, nV, dy, e4, e5, i4, nW, i5, i6, e6, cS, e7 int32
	var nX, i7, nY, e8, e9, fa, nZ, n0, n1, i8, i9, gX, dz, n2, n3, gY int32
	var fb, dA, bQ, dB, dC, cG, dD, dE, dF, dG, n4, ja, jb, jc, n5, jd int32
	var je, jf, a3, ao, aF, W, d, ap, e, g, aA, aq, ar, n6, gZ, fc int32
	var dH, n7, fd, n8, n9, fe, oa, ob, oc, jg, jh, cH, od, ji, oe, jj int32
	var dI, bk, of, ff, jk, og, jl, g0, jm, jn, jo, jp, jq, bR, bS, bT int32
	var jr, js, dJ, jt, fg, bU, ju, fh, oh, fi, dK, bs, oi, oj, ok, fj int32
	var ol, om, dL, on, jv, g1, oo, fk, g2, fl, g3, cI, op, jw, jx, fm int32
	var fn, cT, oq, dM, aR, or, os, ot, ck, ou, ov, g4, jy, ow, fo, fp int32
	var fq, ox, oy, jz, oz, oA, oB, jA, jB, fr, oC, fs, jC, jD, jE, jF int32
	var jG, jH, ft, fu, fv, cU, oD, jI, g5, oE, jJ, g6, g7, g8, dN, g9 int32
	var jK, ha, jL, hb, oF, fw, jM, jN, jO, jP, jQ, dO, dP, dQ, cV, dR int32
	var cW, dS, jR, fx, oG, fy, aE, oH, oI, oJ, fz, oK, hc, jS, jT, jU int32
	var aG, aX, aY, aZ, jV, dT, jW, hd, cX, cY, oL, dU, a4, oM, oN, oO int32
	var cl, oP, oQ, he, jX, oR, fA, dV, fB, oS, oT, jY, oU, oV, oW, jZ int32
	var j0, fC, oX, oY, fD, hf, oZ, j1, j2, j3, at, j4, cZ, hg, o0, o1 int32
	var o2, fE, aB, aa, o3, j5, o4, fF, a5, o5, o6, o7, fG, o8, o9, j6 int32
	var pa, fH, fI, pb, pc, j7, pd, pe, pf, j8, j9, hh, pg, fJ, ph, pi int32
	var fK, cJ, pj, pk, pl, fL, pm, pn, po, fM, pp, pq, pr, fN, ps, ka int32
	var kb, fO, cm, bV, pt, pu, fP, pv, pw, px, fQ, py, pz, hi, kc, pA int32
	var dW, fR, dX, pB, kd, pC, pD, pE, fS, pF, ke, pG, hj, kf, kg, hk int32
	var hl, pH, dY, dZ, d0, d1, d2, pI, kh, ki, kj, c0, fT, c1, fU, pJ int32
	var kk, hm, hn, pK, kl, fV, c2, fW, c3, c4, fX, ho, fY, c5, aC, pL int32
	var pM, fZ, pN, f0, f1, pO, km, pP, f2, f3, pQ, pR, pS, kn, ko, kp int32
	var aS, pT, hp, hq, pU, kq, pV, pW, f4, c6, c7, aT, f5, pX, kr, ks int32
	var bW, bX, bY, kt, ku, kv, cn, kw, pY, hr, kx, f6, d3, f7, bt, pZ int32
	var p0, p1, f8, p2, hs, ht, p3, f9, ga, hu, p4, ky, co, gb, hv, p5 int32
	var p6, gc, p7, p8, p9, bu, qa, d4, qb, qc, qd, bZ, qe, qf, kz, kA int32
	var kB, kC, kD, gd, ge, c8, qg, kE, hw, qh, hx, c9, d5, da, d6, d7 int32
	var hy, d8, qi, gf, d9, qj, qk, ql, gg, qm, kF, kG, kH, kI, kJ, kK int32
	var kL, kM, db, dc, dd, de, qn, cK, cL, kN, hz, gh, cp, qo, qp, gi int32
	var qq, qr, qs, bl, qt, ea, qu, qv, qw, bv, qx, qy, kO, hA, hB, qz int32
	var hC, hD, hE, hF, hG, hH, bw, hI, bx, by, bz, qA, bA, bB, kP, eb int32
	var kQ, hJ, df, qB, ec, au, qC, qD, qE, cq, qF, qG, hK, kR, qH, gj int32
	var gk, gl, qI, qJ, kS, qK, qL, qM, kT, kU, dg, qN, gm, kV, hL, cM int32
	var cr, qO, dh, qP, qQ, qR, b0, qS, qT, ab, ac, ad, av, ae, af, ag int32
	var ah, Z, ai, aj, ak, al, am, qU, hM, qV, qW, qX, a6, a7, a8, a9 int32
	var ba, bb, bC, bc, bd, a0, bm, be, as, bD, bn, bE, bF, aU, bG, aH int32
	var bH, bf, bI, qY, qZ, q0, q1, cs, kW, hN, hO, kX, kY, q2, hP, q3 int32
	var q4, q5, gn, kZ, hQ, k0, k1, k2, k3, q6, hR, gp, ed, gq, hS, hT int32
	var q7, ee, hU, gr, k4, k5, hV, gs, k6, ef, ct, di, hW, k7, k8, k9 int32
	var gt, la, hX, lb, lc, hY, hZ, ld, le, lf, lg, lh, h0, eg, eh, ei int32
	var ej, ek, el, em, q8, li, lj, lk, ll, h1, lm, h2, ln, q9, h3, ra int32
	var rb, rc, rd, re, lo, rf, rg, en, lp, rh, ri, rj, rk, rl, rm, rn int32
	var h4, ro, rp, lq, eo, lr, rq, rr, ls, rs, rt, ru, rv, h5, rw, lt int32
	var rx, ry, lu, lv, rz, rA, rB, rC, rD, rE, lw, rF, rG, rH, rI, rJ int32
	var bJ, bK, bL, bM, bN, bO, cu, aV, cv, cw, bP, rK, rL, rM, rN, lx int32
	var ep, ly, lz, h6, lA, lB, rO, lC, rP, rQ, rR, h7, lD, rS, b1, b2 int32
	var b3, b4, b5, b6, b7, a1, b8, b9, ca, rT, rU, rV, rW, eq, lE, lF int32
	var lG, lH, h8, rX, lI, rY, rZ, r0, h9, lJ, r1, lK, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, r2, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, r3 int32
	var r4, r5, r6, r7, r8, aD, r9, sa, sb, lL, lM, lN, lO, lP, lQ, lR int32
	var lS, sc, lT, sd, se, sf, sg, sh, si, sj, cN, sk, sl, sm int32
	var lU, gu, gv int64
	bg = 0
	lV = m.G1
	if lV == 2 {
		goto u
	}
	h = l0
	j = l1
	k = l2
	i = l3
	l = l4
	n = l5
	o = bg
v:
	md = m.G1
	me = m.G1
	if me == 2 {
		goto w
	}
	ia = 0
x:
	if base.B2i32(md == 0)|base.B2i32(ia == 0) != 0 {
		goto y
	}
	lT = h
z:
	sd = m.G1
	if sd == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 28
	lZ = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	l7 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	mb = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	mc = *(*int32)(unsafe.Add(a, uint32(cx)+24))
	h = l6
	j = l7
	k = l8
	i = l9
	l = ma
	n = mb
	o = mc
	goto v
B:
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = 0
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si + 4
	sj = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = lL
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = lM
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = lN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = lO
	*(*int32)(unsafe.Add(a, uint32(cN)+16)) = lP
	*(*int32)(unsafe.Add(a, uint32(cN)+20)) = lQ
	*(*int32)(unsafe.Add(a, uint32(cN)+24)) = lR
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm + 28
	m.StepsLeft = b
	return 0
w:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ia = mk
	goto x
y:
	ml = m.G1
	if ml == 2 {
		goto C
	}
	an = i
	ib = bg
	dj = bg
	ic = bg
	T = i
	q = k
	id = bg
	f = h
	er = bg
	U = l
	r = j
	es = bg
	et = bg
	Y = o
	p = n
	eu = bg
	dk = bg
D:
	mH = m.G1
	if mH == 2 {
		goto E
	}
	s = bg
F:
	mO = m.G1
	if mO == 0 {
		goto G
	}
	gw = ib
	c = id
H:
	mQ = m.G1
	if mQ == 0 {
		goto I
	}
	eH = gw
	gH = dj
	X = ic
	cy = er
	bo = es
	bp = et
	ax = eu
	V = dk
J:
	mW = m.G1
	if mW == 0 {
		goto K
	}
	gK = eH
	eI = gH
	gL = cy
L:
	mZ = m.G1
	if mZ == 0 {
		goto M
	}
	cz = gK
	cP = eI
	eJ = gL
N:
	m1 = m.G1
	iF = 0
	if base.B2i32(m1 == iF)|base.B2i32(s == iF) != 0 {
		goto O
	}
	ay = eJ
P:
	m4 = m.G1
	if m4 == 0 {
		goto Q
	}
	eK = bo
	cc = bp
R:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(s == 1) != 0 {
		goto S
	}
	eL = eK
T:
	m9 = m.G1
	if m9 == 0 {
		goto U
	}
	eM = cz
	dm = eL
V:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(s == 2) != 0 {
		goto W
	}
	a2 = eM
X:
	ne = m.G1
	if ne == 0 {
		goto Y
	}
	eN = cP
	dn = dm
	do = cc
Z:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(s == 3) != 0 {
		goto aa
	}
	gM = eN
ab:
	nk = m.G1
	if nk == 0 {
		goto ac
	}
	dp = gM
	eP = dn
	dq = do
	eQ = ax
ad:
	nn = m.G1
	if nn|eQ == 0 {
		goto ae
	}
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(s == 4) != 0 {
		goto af
	}
	iP = eP
ag:
	ns = m.G1
	if ns == 0 {
		goto ah
	}
	iQ = dp
ai:
	eR = iQ
	gN = iP
	gO = eQ
aj:
	nu = m.G1
	if nu != 0 {
		goto ak
	}
	eS = a2 + gN
al:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(s == 5) != 0 {
		goto am
	}
	gP = eR
an:
	if gP == 10 {
		goto ao
	}
	iR = ay
ap:
	ny = m.G1
	if ny != 0 {
		goto aq
	}
	iS = iR
ar:
	cA = eS
	cB = dq
	cC = gO
	bh = iS
k:
	nz = m.G1
	if nz == 0 {
		goto as
	}
	eT = a2
	iU = bh
	dr = ay
	ds = cA
	dt = cB
	du = cC
at:
	nB = m.G1
	if nB == 0 {
		goto au
	}
	gS = eT
	cd = iU
	ce = dr
	cf = ds
	cg = dt
	ch = du
o:
	nC = m.G1
	if nC == 0 {
		goto av
	}
	cQ = gS
	cD = q
	dv = r
aw:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(s == 6) != 0 {
		goto ax
	}
	bi = X
ay:
	nH = m.G1
	if nH == 0 {
		goto az
	}
	eV = cQ
	ci = cd
	aW = bi
	az = cD
	eW = ce
	bj = dv
	eX = cf
	eY = cg
	cj = ch
l:
	nK = m.G1
	if nK == 0 {
		goto aA
	}
	dw = eV
	br = eW
	eZ = eX
	cE = eY
aB:
	nM = m.G1
	if nM == 0 {
		goto aC
	}
	dx = eZ
aD:
	nN = m.G1
	if nN == 0 {
		goto aE
	}
	e1 = dw
	gV = ci
	e2 = T
aF:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(s == 7) != 0 {
		goto aG
	}
	i0 = e2
aH:
	nS = m.G1
	if nS == 0 {
		goto aI
	}
	i1 = e1
aJ:
	cR = i1
	gW = gV
	cF = i0
p:
	nU = m.G1
	if nU == 0 {
		goto aK
	}
	dy = cR
	e4 = gW
	e5 = cF
	i4 = dx
aL:
	nW = m.G1
	if nW == 0 {
		goto aM
	}
	e6 = e4
	cS = U
	e7 = i4
aN:
	nX = m.G1
	if nX == 0 {
		goto aO
	}
	e8 = dy
	e9 = e6
	fa = e5
aP:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(s == 8) != 0 {
		goto aQ
	}
	i8 = fa
aR:
	i9 = e8
	gX = e9
	dz = i8
aS:
	n2 = m.G1
	if n2 == 0 {
		goto aT
	}
	gY = i9
	fb = gX
	dA = aW
	bQ = dz
	dB = az
	dC = br
	cG = cS
	dD = bj
	dE = e7
	dF = cE
	dG = cj
q:
	n4 = m.G1
	if n4 == 0 {
		goto aU
	}
	je = gY
	jf = cG
aV:
	a3 = je
	ao = fb
	aF = dA
	W = bQ
	d = dB
	ap = dC
	e = jf
	g = dD
	aA = dE
	aq = dF
	ar = dG
d:
	n6 = m.G1
	if n6 == 0 {
		goto aW
	}
	fc = an
	dH = a3
aX:
	n7 = m.G1
	if n7 == 0 {
		goto aY
	}
	fd = fc
aZ:
	n8 = m.G1
	if n8 == 0 {
		goto a0
	}
	fe = fd
a1:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(s == 9) != 0 {
		goto a2
	}
	jg = dH
a3:
	jh = fe
	cH = jg
a4:
	od = m.G1
	if od == 0 {
		goto a5
	}
	dI = jh
	bk = aF
a6:
	of = m.G1
	if of == 0 {
		goto a7
	}
	jq = dI
	bR = ap
	bS = aA
	bT = aq
	jr = Y
a8:
	js = jq
	dJ = cH
	jt = ao
	fg = bk
	bU = W
	ju = jr
	fh = ar
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = m.G1
	if oh == 0 {
		goto ba
	}
	fi = js
	dK = jt
	bs = ju
bb:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(s == 10) != 0 {
		goto bc
	}
	fj = fi
bd:
	ol = m.G1
	if ol == 0 {
		goto be
	}
	fk = fj
	g2 = dK
	fl = fg
	g3 = bU
	cI = fh
bf:
	op = m.G1
	if op|fk == 0 {
		goto bg
	}
	jw = fk
	jx = dJ
	fm = g2
	fn = fl
	cT = g3
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oq = m.G1
	if oq == 0 {
		goto bi
	}
	dM = jw
	aR = jx
bj:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(s == 11) != 0 {
		goto bk
	}
	ck = fn
bl:
	ou = m.G1
	if ou == 0 {
		goto bm
	}
	fo = dM
	fp = fm
	fq = ck
bn:
	ox = m.G1
	if ox|fo == 0 {
		goto bo
	}
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(s == 12) != 0 {
		goto bp
	}
	jA = fp
bq:
	jB = fo
	fr = jA
br:
	oC = m.G1
	if oC == 0 {
		goto bs
	}
	jE = jB
	jF = fq
	jG = cT
bt:
	jH = jE
	ft = aR
	fu = fr
	fv = jF
	cU = jG
bu:
	oD = m.G1
	if oD == 0 {
		goto bv
	}
	g5 = jH
bw:
	oE = m.G1
	if oE == 0 {
		ab = g5
		ac = ft
		ad = fu
		av = fv
		ae = cU
		af = d
		ag = bR
		ah = e
		Z = g
		ai = bS
		aj = bT
		ak = bs
		al = cI
		am = V
		goto b
	}
	jJ = g5
	g6 = ft
	g7 = fu
	g8 = fv
	dN = cU
	g9 = bR
	jK = bS
	ha = bT
	jL = bs
	hb = cI
bx:
	oF = m.G1
	if oF == 0 {
		goto by
	}
	jN = jJ
	jO = jK
	jP = jL
bz:
	jQ = jN
	dO = g6
	dP = g7
	dQ = g8
	cV = dN
	dR = g9
	cW = jO
	dS = ha
	jR = jP
	fx = hb
bA:
	oG = m.G1
	if oG == 0 {
		goto bB
	}
	fy = jQ
	aE = jR
bC:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(s == 13) != 0 {
		goto bD
	}
	fz = fy
bE:
	oK = m.G1
	if oK == 0 {
		goto bF
	}
	jU = fz
	aG = dR
	aX = dS
	aY = fx
	aZ = V
bG:
	jV = jU
	dT = dO
	jW = dP
	hd = dQ
	cX = cV
	cY = cW
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oL = m.G1
	if oL == 0 {
		goto bI
	}
	dU = jV
	a4 = jW
bJ:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(s == 14) != 0 {
		goto bK
	}
	cl = hd
bL:
	oP = m.G1
	if oP == 0 {
		goto bM
	}
	fA = dU
	dV = dT
	fB = cl
bN:
	oS = m.G1
	if oS|fA == 0 {
		goto bO
	}
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(s == 15) != 0 {
		goto bP
	}
	jZ = fB
bQ:
	j0 = fA
	fC = jZ
bR:
	oX = m.G1
	if oX == 0 {
		goto bS
	}
	fD = j0
	hf = cX
bT:
	oZ = m.G1
	if fD != 0 {
		goto bU
	}
	j1 = 1
bV:
	if j1 != 0 {
		goto bW
	}
	ki = fD
	kj = dV
	c0 = a4
	fT = fC
	c1 = hf
	fU = cY
bX:
	pJ = m.G1
	if pJ == 0 {
		goto bY
	}
	hm = ki
	hn = kj
bZ:
	pK = m.G1
	if pK == 0 {
		ab = hm
		ac = hn
		ad = c0
		av = fT
		ae = c1
		af = d
		ag = aG
		ah = e
		Z = g
		ai = fU
		aj = aX
		ak = aE
		al = aY
		am = aZ
		goto b
	}
	kl = hm
	fV = hn
	c2 = c0
	fW = fT
	c3 = c1
	c4 = aG
	fX = fU
	ho = aX
	fY = aE
	c5 = aY
	aC = aZ
b0:
	pL = m.G1
	if pL == 0 {
		goto b1
	}
	fZ = kl
b2:
	pN = m.G1
	if pN == 0 {
		goto b3
	}
	f0 = fZ
	f1 = ho
b4:
	pO = m.G1
	if pO == 0 {
		goto b5
	}
	f2 = f0
	f3 = fW
b6:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(s == 22) != 0 {
		goto b7
	}
	kn = f1
b8:
	ko = f2
	kp = f3
	aS = kn
b9:
	pT = m.G1
	if pT == 0 {
		goto ca
	}
	f4 = ko
	c6 = fV
	c7 = kp
	aT = fX
	f5 = fY
cb:
	pX = m.G1
	if pX == 0 {
		goto cc
	}
	ks = f4
	bW = c2
	bX = c4
	bY = c5
cd:
	kt = ks
	ku = c6
	kv = c7
	cn = c3
	kw = f5
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pY = m.G1
	if pY == 0 {
		goto cf
	}
	f6 = kt
	d3 = ku
	f7 = kv
	bt = kw
cg:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(s == 23) != 0 {
		goto ch
	}
	f8 = f6
ci:
	p2 = m.G1
	if p2 == 0 {
		goto cj
	}
	f9 = f8
	ga = d3
	hu = f7
ck:
	p4 = m.G1
	if p4|f9 == 0 {
		goto cl
	}
	ky = f9
	co = ga
	gb = hu
	hv = cn
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = m.G1
	if p5 == 0 {
		goto cn
	}
	gc = ky
co:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(s == 24) != 0 {
		goto cp
	}
	bu = hv
cq:
	qa = m.G1
	if qa != 0 {
		goto cr
	}
	d4 = c + 16
cs:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(s == 25) != 0 {
		goto ct
	}
	bZ = gb
cu:
	qe = m.G1
	if qe == 0 {
		goto cv
	}
	kB = d4
	kC = co
cw:
	kD = kB
	gd = kC
	ge = bZ
	c8 = bu
cx:
	qg = m.G1
	if qg == 0 {
		goto cy
	}
	hw = kD
cz:
	qh = m.G1
	if qh == 0 {
		ab = hw
		ac = gd
		ad = bW
		av = ge
		ae = c8
		af = d
		ag = bX
		ah = e
		Z = g
		ai = aT
		aj = aS
		ak = bt
		al = bY
		am = aC
		goto b
	}
	hx = hw
	c9 = gd
	d5 = bW
	da = ge
	d6 = c8
	d7 = bX
	hy = bt
	d8 = bY
cA:
	qi = m.G1
	if qi == 0 {
		goto cB
	}
	gf = hx
	d9 = hy
cC:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(s == 26) != 0 {
		goto cD
	}
	gg = gf
cE:
	qm = m.G1
	if qm == 0 {
		goto cF
	}
	kG = gg
cG:
	kH = kG
	kI = c9
	kJ = d5
	kK = da
	kL = d6
	kM = d7
	db = aT
	dc = aS
	dd = d9
	de = d8
cH:
	qn = m.G1
	if qn == 0 {
		goto cI
	}
	cK = kJ
	cL = kM
cJ:
	kN = kH
	hz = kI
	gh = kK
	cp = kL
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qo = m.G1
	if qo == 0 {
		goto cL
	}
	gi = kN
cM:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(s == 27) != 0 {
		goto cN
	}
	bl = hz
cO:
	qt = m.G1
	if qt != 0 {
		goto cP
	}
	ea = c + 16
cQ:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(s == 28) != 0 {
		goto cR
	}
	bv = gh
cS:
	qx = m.G1
	if qx == 0 {
		goto cT
	}
	hA = ea
	hB = cp
cU:
	qz = m.G1
	if qz == 0 {
		ab = hA
		ac = bl
		ad = cK
		av = bv
		ae = hB
		af = d
		ag = cL
		ah = e
		Z = g
		ai = db
		aj = dc
		ak = dd
		al = de
		am = aC
		goto b
	}
	hC = hA
	hD = bl
	hE = cK
	hF = bv
	hG = hB
	hH = cL
	bw = db
	hI = dc
	bx = dd
	by = de
	bz = aC
r:
	qA = m.G1
	if qA == 0 {
		goto cV
	}
	bA = hH
	bB = hI
cW:
	kP = hC
	eb = hD
	kQ = hE
	hJ = hF
	df = hG
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qB = m.G1
	if qB == 0 {
		goto cY
	}
	ec = kP
	au = kQ
cZ:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(s == 29) != 0 {
		goto c0
	}
	cq = hJ
c1:
	qF = m.G1
	if qF == 0 {
		goto c2
	}
	gj = ec
	gk = eb
	gl = cq
c3:
	qI = m.G1
	if qI|gj == 0 {
		goto c4
	}
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(s == 30) != 0 {
		goto c5
	}
	kT = gl
c6:
	kU = gj
	dg = kT
c7:
	qN = m.G1
	if qN == 0 {
		goto c8
	}
	hL = kU
	cM = gk
	cr = df
c9:
	qO = m.G1
	if qO == 0 {
		goto da
	}
	dh = hL
db:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(s == 31) != 0 {
		goto dc
	}
	b0 = dg
dd:
	qS = m.G1
	if qS == 0 {
		goto de
	}
df:
	ab = dh
	ac = cM
	ad = au
	av = b0
	ae = cr
	af = d
	ag = bA
	ah = e
	Z = g
	ai = bw
	aj = bB
	ak = bx
	al = by
	am = bz
b:
	qU = m.G1
	if qU == 0 {
		goto dg
	}
	a6 = h
	a7 = j
	a8 = k
	a9 = i
	ba = l
	bb = n
	bC = ab
	bc = ac
	bd = ad
	a0 = av
	bm = ae
	be = af
	as = c
	bD = ag
	bn = ah
	bE = Z
	bF = ai
	aU = aj
	bG = ak
	aH = p
	bH = al
	bf = o
	bI = am
e:
	qY = m.G1
	if qY == 0 {
		goto dh
	}
	li = bc
	lj = bd
	lk = bm
	ll = be
	h1 = f
	lm = bD
	h2 = bE
	ln = aU
di:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(s == 32) != 0 {
		goto dj
	}
dk:
	rJ = m.G1
	if rJ == 0 {
		goto dl
	}
	bJ = a6
	bK = a7
	bL = a8
	bM = a9
	bN = ba
	bO = bb
	cu = a0
	aV = as
	cv = bn
	cw = h2
	bP = bf
g:
	rK = m.G1
	if rK == 0 {
		goto dm
	}
	b1 = bJ
	b2 = bK
	b3 = bL
	b4 = bM
	b5 = bN
	b6 = bO
	b7 = cu
	a1 = aV
	b8 = cv
	b9 = cw
	ca = bP
f:
	rT = m.G1
	if rT == 0 {
		goto dn
	}
	lK = b7
do:
	aI = b1
	aJ = b2
	aK = b3
	aL = b4
	aM = b5
	aN = b6
	aO = lK
	aP = a1
	aQ = ca
c:
	r2 = m.G1
	if r2 == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	sc = m.G1
	if sc == 1 {
		goto B
	}
	lT = lS
	goto z
C:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 68
	mp = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(aw)))
	mr = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	mv = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	mw = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	mx = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	my = *(*int32)(unsafe.Add(a, uint32(aw)+40))
	mz = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	mA = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	mB = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	mC = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	mD = *(*int32)(unsafe.Add(a, uint32(aw)+60))
	mE = *(*int32)(unsafe.Add(a, uint32(aw)+64))
	mF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	an = ms
	ib = mG
	dj = mx
	ic = my
	T = mt
	q = mr
	id = mz
	f = mq
	er = mA
	U = mu
	r = mF
	es = mB
	et = mC
	Y = mw
	p = mv
	eu = mD
	dk = mE
	goto D
a:
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = S
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 + 4
	r8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(aD)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(aD)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(aD)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(aD)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(aD)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(aD)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(aD)+64)) = R
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb + 68
	lL = t
	lM = u
	lN = v
	lO = w
	lP = x
	lQ = y
	lR = Q
	lS = 0
	goto s
E:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	s = mN
	goto F
G:
	mP = m.G0
	ie = mP - 96
	m.G0 = ie
	gw = base.B2i32(p == 0)
	c = ie
	goto H
I:
	if gw != 0 {
		eB = dj
		eC = er
		eD = es
		eE = et
		eF = eu
		eG = dk
		goto m
	}
	mR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	gx = mR + 1
	ig = 4
	if gx <= ig {
		goto dq
	}
	dl = gx
dr:
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if ih == 0 {
		goto ds
	}
	if dl <= ih {
		goto dt
	}
	il = p + 8
	mS = *(*int32)(unsafe.Add(a, uint32(il)))
	im = dl << 2
	m.StepsLeft = b - 1
	in = Fn9754(m, mS, im)
	a = m.M
	b = m.StepsLeft
	if in == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = in
	io = p + 12
	mT = *(*int32)(unsafe.Add(a, uint32(io)))
	m.StepsLeft = b - 1
	ip = Fn9754(m, mT, im)
	a = m.M
	b = m.StepsLeft
	if ip == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
du:
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
dt:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = gx
	gy = 0
dv:
	if gy != 0 {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = gy
		aP = c
		aQ = o
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ev <= 0 {
		eB = dj
		eC = er
		eD = es
		eE = et
		eF = eu
		eG = dk
		goto m
	}
	gz = ev & 3
	ew = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ex = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ir = 0
	if 4 <= uint32(ev) {
		goto dw
	}
	iv = dj
	gC = ir
	iw = dk
dx:
	ix = gC << 2
	gD = ix + ew
	gE = ex + ix
	iy = gz
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = iz
	*(*int32)(unsafe.Add(a, uint32(gD))) = iz
	iA = 4
	gF = iy - 1
	if gF != 0 {
		gD = gD + iA
		gE = gE + iA
		iy = gF
		goto dy
	}
	eB = iv
	eC = gF
	eD = ew
	eE = gC
	eF = ex
	eG = iw
m:
	gG = -1
	if uint32(q) < uint32(T) {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = gG
		aP = c
		aQ = o
		goto c
	}
	if uint32(T) < uint32(r) {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = gG
		aP = c
		aQ = o
		goto c
	}
	eH = base.B2i32(uint32(q) <= uint32(r))
	gH = eB
	X = gG
	cy = eC
	bo = eD
	bp = eE
	ax = eF
	V = eG
	goto J
dq:
	dl = ig
	goto dr
h:
	iq = p + 8
	mU = *(*int32)(unsafe.Add(a, uint32(iq)))
	m.StepsLeft = b - 1
	Fn9752(m, mU)
	a = m.M
	b = m.StepsLeft
	mV = *(*int32)(unsafe.Add(a, uint32(p+12)))
	m.StepsLeft = b - 1
	Fn9752(m, mV)
	a = m.M
	b = m.StepsLeft
	lU = 0
	*(*int64)(unsafe.Add(a, uint32(iq))) = lU
	*(*int64)(unsafe.Add(a, uint32(p))) = lU
	gy = -5
	goto dv
ds:
	ii = dl << 2
	m.StepsLeft = b - 1
	ij = Fn9751(m, ii)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p+8))) = ij
	m.StepsLeft = b - 1
	ik = Fn9751(m, ii)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p+12))) = ik
	if ij == 0 {
		goto h
	}
	if ik != 0 {
		goto du
	}
	goto h
dw:
	gA = ev & 2147483644
	ey = 0
	is = ir
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = ey + ex
	cb = -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = cb
	cO = ey + ew
	*(*int32)(unsafe.Add(a, uint32(cO))) = cb
	gB = 4
	*(*int32)(unsafe.Add(a, uint32(ez+gB))) = cb
	*(*int32)(unsafe.Add(a, uint32(cO+gB))) = cb
	it = 8
	*(*int32)(unsafe.Add(a, uint32(ez+it))) = cb
	*(*int32)(unsafe.Add(a, uint32(cO+it))) = cb
	iu = 12
	*(*int32)(unsafe.Add(a, uint32(ez+iu))) = cb
	*(*int32)(unsafe.Add(a, uint32(cO+iu))) = cb
	eA = is + gB
	if gA != eA {
		ey = ey + 16
		is = eA
		goto dz
	}
	if gz == 0 {
		eB = cO
		eC = gz
		eD = ew
		eE = eA
		eF = ex
		eG = gA
		goto m
	}
	iv = cO
	gC = eA
	iw = gA
	goto dx
K:
	if eH != 0 {
		gS = eH
		cd = gH
		ce = cy
		cf = bo
		cg = bp
		ch = ax
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f+84)))
	mX = base.B2i32(bq == 0)
	if bq == 0 {
		gS = bq
		cd = mX
		ce = cy
		cf = bo
		cg = bp
		ch = ax
		goto o
	}
	iB = bq & 4
	if iB != 0 {
		gY = bq
		fb = iB
		dA = X
		bQ = T
		dB = q
		dC = cy
		cG = U
		dD = r
		dE = bo
		dF = bp
		dG = ax
		goto q
	}
	iC = 0
	gI = base.B2i32(bq&1 == iC)
	if gI == iC {
		goto dA
	}
	gJ = bq & 8
	if gJ != 0 {
		eV = bq
		ci = q
		aW = X
		az = q
		eW = gJ
		bj = r
		eX = bo
		eY = bp
		cj = ax
		goto l
	}
	gK = bq
	eI = base.B2i32(bq&16 == 0)
	gL = gJ
	goto L
dA:
	iD = base.B2i32(uint32(U) <= uint32(T))
	if iD == 0 {
		goto dB
	}
	mY = base.B2i32(base.B2i32(uint32(r) < uint32(U)) == 0)
	if base.B2i32(uint32(r) < uint32(U)) == 0 {
		a3 = mY
		ao = gI
		aF = X
		W = r
		d = q
		ap = cy
		e = r
		g = r
		aA = bo
		aq = bp
		ar = ax
		goto d
	}
	aI = h
	aJ = j
	aK = k
	aL = i
	aM = l
	aN = n
	aO = X
	aP = c
	aQ = o
	goto c
dB:
	if T != r {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = X
		aP = c
		aQ = o
		goto c
	}
	a3 = iD
	ao = gI
	aF = X
	W = T
	d = q
	ap = cy
	e = r + 1
	g = r
	aA = bo
	aq = bp
	ar = ax
	goto d
M:
	if eI != 0 {
		eT = gK
		iU = eI
		dr = gL
		ds = bo
		dt = bp
		du = ax
		goto at
	}
	iE = f + 60
	m0 = *(*int32)(unsafe.Add(a, uint32(iE)))
	cz = iE
	cP = q
	eJ = m0
	goto N
O:
	iG = 1
	m.StepsLeft = b - 1
	m2 = Fn6997(m, eJ, r, q, q, iG)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == iG {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = cz
		B = cP
		C = X
		D = T
		E = q
		F = c
		G = f
		H = eJ
		I = U
		J = r
		K = bo
		L = bp
		N = Y
		O = p
		P = ax
		Q = o
		R = V
		S = 0
		goto a
	}
	ay = m2
	goto P
Q:
	iH = *(*int32)(unsafe.Add(a, uint32(cz)))
	m5 = *(*int32)(unsafe.Add(a, uint32(iH+16)))
	eK = m5
	cc = iH
	goto R
S:
	m.StepsLeft = b - 1
	m7 = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, ay, q, cc)
	a = m.M
	b = m.StepsLeft
	iI = 1
	m8 = m.G1
	if m8 == iI {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = cz
		B = cP
		C = X
		D = T
		E = q
		F = c
		G = f
		H = ay
		I = U
		J = r
		K = eK
		L = cc
		N = Y
		O = p
		P = ax
		Q = o
		R = V
		S = iI
		goto a
	}
	eL = m7
	goto T
U:
	iJ = base.B2i32(eL == 0)
	if eL == 0 {
		eV = cz
		ci = cP
		aW = X
		az = q
		eW = ay
		bj = r
		eX = iJ
		eY = cc
		cj = ax
		goto l
	}
	na = *(*int32)(unsafe.Add(a, uint32(cz)))
	eM = na
	dm = iJ
	goto V
W:
	iK = 1
	m.StepsLeft = b - 1
	nc = Fn6997(m, eM, r, ay, q, iK)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == iK {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = eM
		B = cP
		C = X
		D = T
		E = q
		F = c
		G = f
		H = ay
		I = U
		J = r
		K = dm
		L = cc
		N = Y
		O = p
		P = ax
		Q = o
		R = V
		S = 2
		goto a
	}
	a2 = nc
	goto X
Y:
	if a2 == 0 {
		cA = dm
		cB = cc
		cC = ax
		bh = ay
		goto k
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(f+54))))
	if nf&1 == 0 {
		cA = dm
		cB = cc
		cC = ax
		bh = ay
		goto k
	}
	iL = f + 60
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	ng = *(*int32)(unsafe.Add(a, uint32(iM+20)))
	eN = iM
	dn = ng
	do = iL
	goto Z
aa:
	m.StepsLeft = b - 1
	ni = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, a2, q, eN)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = a2
		B = eN
		C = X
		D = T
		E = q
		F = c
		G = f
		H = ay
		I = U
		J = r
		K = dn
		L = do
		N = Y
		O = p
		P = ax
		Q = o
		R = V
		S = 3
		goto a
	}
	gM = ni
	goto ab
ac:
	if gM != 13 {
		cA = dn
		cB = do
		cC = ax
		bh = ay
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(do)))
	nl = *(*int32)(unsafe.Add(a, uint32(eO+20)))
	iN = *(*int32)(unsafe.Add(a, uint32(eO+8)))
	nm = *(*int32)(unsafe.Add(a, uint32(eO+12)))
	dp = eO
	eP = iN
	dq = nl
	eQ = base.B2i32(iN != nm)
	goto ad
ae:
	no = base.B2i32(uint32(a2) < uint32(q))
	if uint32(a2) < uint32(q) {
		goto dC
	}
	iO = 0
dD:
	eR = dp
	gN = iO
	gO = no
	goto aj
dC:
	iO = eP
	goto dD
af:
	m.StepsLeft = b - 1
	nq = Fn6993(m, a2, q, dp)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = a2
		B = dp
		C = X
		D = T
		E = q
		F = c
		G = f
		H = ay
		I = U
		J = r
		K = eP
		L = dq
		N = Y
		O = p
		P = eQ
		Q = o
		R = V
		S = 4
		goto a
	}
	iP = nq
	goto ag
ah:
	nt = *(*int32)(unsafe.Add(a, uint32(f+60)))
	iQ = nt
	goto ai
ak:
	eS = gN
	goto al
am:
	m.StepsLeft = b - 1
	nw = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, eS, q, eR)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = a2
		B = eR
		C = X
		D = T
		E = q
		F = c
		G = f
		H = ay
		I = U
		J = r
		K = eS
		L = dq
		N = Y
		O = p
		P = gO
		Q = o
		R = V
		S = 5
		goto a
	}
	gP = nw
	goto an
ao:
	iR = a2
	goto ap
aq:
	iS = gP
	goto ar
as:
	nA = base.B2i32(uint32(bh) <= uint32(r))
	if uint32(bh) <= uint32(r) {
		a3 = nA
		ao = bh
		aF = X
		W = T
		d = q
		ap = ay
		e = U
		g = r
		aA = cA
		aq = cB
		ar = cC
		goto d
	}
	iT = base.B2i32(uint32(T) <= uint32(bh))
	if uint32(T) <= uint32(bh) {
		eV = iT
		ci = bh
		aW = X
		az = q
		eW = ay
		bj = r
		eX = cA
		eY = cB
		cj = cC
		goto l
	}
	a3 = iT
	ao = bh
	aF = X
	W = T
	d = q
	ap = ay
	e = U
	g = r
	aA = cA
	aq = cB
	ar = cC
	goto d
au:
	gQ = base.B2i32(uint32(U) <= uint32(T))
	if uint32(U) <= uint32(T) {
		a3 = eT
		ao = gQ
		aF = X
		W = T
		d = q
		ap = dr
		e = U
		g = r
		aA = ds
		aq = dt
		ar = du
		goto d
	}
	gR = eT & 32768
	if gR != 0 {
		gY = gR
		fb = gQ
		dA = X
		bQ = T
		dB = q
		dC = dr
		cG = U
		dD = r
		dE = ds
		dF = dt
		dG = du
		goto q
	}
	a3 = gR
	ao = gQ
	aF = X
	W = T
	d = q
	ap = dr
	e = U
	g = r
	aA = ds
	aq = dt
	ar = du
	goto d
av:
	iV = base.B2i32(q != r)
	if q != r {
		a3 = iV
		ao = cd
		aF = X
		W = T
		d = q
		ap = ce
		e = U
		g = r
		aA = cf
		aq = cg
		ar = ch
		goto d
	}
	nD = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if nD != 0 {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = X
		aP = c
		aQ = o
		goto c
	}
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	gT = 18069816
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gT
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gT
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iW
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gu
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iW
	cQ = iV
	cD = c + 16
	dv = gT
	goto aw
ax:
	gU = 18069816
	m.StepsLeft = b - 1
	nF = Fn7027(m, f, gU, gU, gU, 0, cD)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = cQ
		B = cd
		C = X
		D = T
		E = cD
		F = c
		G = f
		H = ce
		I = U
		J = dv
		K = cf
		L = cg
		N = Y
		O = p
		P = ch
		Q = o
		R = V
		S = 6
		goto a
	}
	bi = nF
	goto ay
az:
	if bi == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = bi
		aV = c
		cv = U
		cw = dv
		bP = o
		goto g
	}
	if bi == -1 {
		ab = an
		ac = cQ
		ad = cd
		av = bi
		ae = T
		af = cD
		ag = ce
		ah = U
		Z = dv
		ai = cf
		aj = cg
		ak = Y
		al = ch
		am = V
		goto b
	}
	nI = base.B2i32(bi < 0)
	if bi < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = an
		bc = cQ
		bd = cd
		a0 = bi
		bm = T
		be = cD
		as = c
		bD = ce
		bn = U
		bE = nI
		bF = cf
		aU = cg
		bG = Y
		aH = p
		bH = ch
		bf = o
		bI = V
		goto e
	}
	eU = 18069816
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+52))))
	if nJ&16 != 0 {
		ab = an
		ac = cQ
		ad = cd
		av = bi
		ae = T
		af = cD
		ag = ce
		ah = eU
		Z = eU
		ai = cf
		aj = cg
		ak = Y
		al = ch
		am = V
		goto b
	}
	b1 = h
	b2 = j
	b3 = k
	b4 = i
	b5 = l
	b6 = n
	b7 = bi
	a1 = c
	b8 = eU
	b9 = eU
	ca = o
	goto f
aA:
	iX = *(*int32)(unsafe.Add(a, uint32(f+88)))
	iY = az - bj
	if uint32(iY) < uint32(iX) {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = aW
		aP = c
		aQ = o
		goto c
	}
	nL = *(*int32)(unsafe.Add(a, uint32(f+92)))
	dw = iX
	br = nL
	eZ = base.B2i32(uint32(U) <= uint32(T))
	cE = iY
	goto aB
aC:
	if eZ != 0 {
		dy = dw
		e4 = ci
		e5 = T
		i4 = eZ
		goto aL
	}
	dx = base.B2i32(uint32(ci-T) <= uint32(br))
	goto aD
aE:
	if dx != 0 {
		cR = dw
		gW = ci
		cF = T
		goto p
	}
	e0 = ci - br
	iZ = base.B2i32(uint32(az) <= uint32(e0))
	if uint32(az) <= uint32(e0) {
		cR = dw
		gW = iZ
		cF = e0
		goto p
	}
	nO = *(*int32)(unsafe.Add(a, uint32(f+60)))
	e1 = nO
	gV = iZ
	e2 = e0
	goto aF
aG:
	m.StepsLeft = b - 1
	nQ = Fn6995(m, e1, bj, e2, az)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = e1
		B = gV
		C = aW
		D = e2
		E = az
		F = c
		G = f
		H = br
		I = U
		J = bj
		K = dx
		L = cE
		N = Y
		O = p
		P = cj
		Q = o
		R = V
		S = 7
		goto a
	}
	i0 = nQ
	goto aH
aI:
	nT = *(*int32)(unsafe.Add(a, uint32(f+88)))
	i1 = nT
	goto aJ
aK:
	i2 = base.B2i32(uint32(cR) <= uint32(az-U+1))
	if i2 == 0 {
		goto dE
	}
	e3 = U
dF:
	nV = base.B2i32(uint32(cF) <= uint32(e3))
	if uint32(cF) <= uint32(e3) {
		a3 = nV
		ao = i2
		aF = aW
		W = cF
		d = az
		ap = br
		e = e3
		g = bj
		aA = dx
		aq = cE
		ar = cj
		goto d
	}
	aI = h
	aJ = j
	aK = k
	aL = i
	aM = l
	aN = n
	aO = aW
	aP = c
	aQ = o
	goto c
dE:
	if uint32(cE+1) < uint32(cR) {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = aW
		aP = c
		aQ = o
		goto c
	}
	i3 = az - cR + 1
	if uint32(i3) <= uint32(cF) {
		aI = h
		aJ = j
		aK = k
		aL = i
		aM = l
		aN = n
		aO = aW
		aP = c
		aQ = o
		goto c
	}
	e3 = i3
	goto dF
aM:
	i5 = e4 - br
	if uint32(br) < uint32(e4-U) {
		goto dG
	}
	i6 = U
dH:
	e6 = base.B2i32(uint32(dy) <= uint32(az-e5))
	cS = i6
	e7 = i5
	goto aN
dG:
	i6 = i5
	goto dH
aO:
	if e6 != 0 {
		i9 = dy
		gX = e6
		dz = e5
		goto aS
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(f+60)))
	nY = *(*int32)(unsafe.Add(a, uint32(i7+56)))
	e8 = i7
	e9 = nY
	fa = az - dy
	goto aP
aQ:
	m.StepsLeft = b - 1
	n0 = m.T0[e9].(func(*base.Module, int32, int32, int32, int32) int32)(m, bj, fa, az, e8)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = an
		A = e8
		B = e9
		C = aW
		D = fa
		E = az
		F = c
		G = f
		H = br
		I = cS
		J = bj
		K = e7
		L = cE
		N = Y
		O = p
		P = cj
		Q = o
		R = V
		S = 8
		goto a
	}
	i8 = n0
	goto aR
aT:
	n3 = base.B2i32(uint32(cS) <= uint32(dz))
	if uint32(cS) <= uint32(dz) {
		a3 = n3
		ao = gX
		aF = aW
		W = dz
		d = az
		ap = br
		e = cS
		g = bj
		aA = e7
		aq = cE
		ar = cj
		goto d
	}
	aI = h
	aJ = j
	aK = k
	aL = i
	aM = l
	aN = n
	aO = aW
	aP = c
	aQ = o
	goto c
aU:
	ja = base.B2i32(uint32(bQ) < uint32(cG))
	if ja == 0 {
		goto dI
	}
	jb = base.B2i32(uint32(an) <= uint32(bQ))
	if jb == 0 {
		goto dJ
	}
	je = jb
	jf = bQ + 1
	goto aV
dI:
	a3 = ja
	ao = fb
	aF = dA
	W = bQ
	d = dB
	ap = dC
	e = bQ
	g = dD
	aA = dE
	aq = dF
	ar = dG
	goto d
dJ:
	jc = an + 1
	n5 = base.B2i32(uint32(an) < uint32(cG))
	if uint32(an) < uint32(cG) {
		goto dK
	}
	jd = cG
dL:
	a3 = jc
	ao = n5
	aF = dA
	W = bQ
	d = dB
	ap = dC
	e = jd
	g = dD
	aA = dE
	aq = dF
	ar = dG
	goto d
dK:
	jd = jc
	goto dL
aW:
	gv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gv
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gZ
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gv
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = gv
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = gv
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = gZ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	fc = base.B2i32(uint32(e) <= uint32(W))
	dH = gZ
	goto aX
aY:
	if fc != 0 {
		kl = fc
		fV = dH
		c2 = ao
		fW = aF
		c3 = W
		c4 = ap
		fX = aA
		ho = aq
		fY = Y
		c5 = ar
		aC = V
		goto b0
	}
	fd = base.B2i32(uint32(W) <= uint32(g))
	goto aZ
a0:
	if fd != 0 {
		jh = fd
		cH = dH
		goto a4
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(f+60)))
	fe = n9
	goto a1
a2:
	m.StepsLeft = b - 1
	ob = Fn6996(m, fe, g, W, d)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fe
		A = dH
		B = ao
		C = aF
		D = W
		E = d
		F = c
		G = f
		H = ap
		I = e
		J = g
		K = aA
		L = aq
		N = Y
		O = p
		P = ar
		Q = o
		R = V
		S = 9
		goto a
	}
	jg = ob
	goto a3
a5:
	ji = *(*int32)(unsafe.Add(a, uint32(f+76)))
	oe = base.B2i32(ji == 0)
	if ji == 0 {
		hC = oe
		hD = cH
		hE = ao
		hF = aF
		hG = W
		hH = ap
		bw = aA
		hI = aq
		bx = Y
		by = ar
		bz = V
		goto r
	}
	jj = *(*int32)(unsafe.Add(a, uint32(f+376)))
	dI = jj + 1
	bk = jj
	goto a6
a7:
	switch dI {
	case 0:
		jJ = dI
		g6 = cH
		g7 = ao
		g8 = bk
		dN = W
		g9 = ap
		jK = aA
		ha = aq
		jL = Y
		hb = ar
		goto bx
	case 1:
		goto dM
	default:
	}
	og = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if d-W < og {
		ab = dI
		ac = cH
		ad = ao
		av = bk
		ae = W
		af = d
		ag = ap
		ah = e
		Z = g
		ai = aA
		aj = aq
		ak = Y
		al = ar
		am = V
		goto b
	}
	jl = base.B2i32(uint32(d-e) < uint32(bk))
	if uint32(d-e) < uint32(bk) {
		goto dN
	}
	g0 = bk + e
dO:
	jm = base.B2i32(bk == -1)
	if bk == -1 {
		jQ = jm
		dO = cH
		dP = ao
		dQ = bk
		cV = W
		dR = ap
		cW = g0
		dS = aq
		jR = jl
		fx = ar
		goto bA
	}
	jn = jm
	jo = g0
	jp = jl
dP:
	jq = jn
	bR = f + 60
	bS = jo
	bT = f + 52
	jr = jp
	goto a8
dM:
	ff = *(*int32)(unsafe.Add(a, uint32(f+80)))
	jk = base.B2i32(ff <= d-W)
	if ff <= d-W {
		jn = jk
		jo = e
		jp = ff
		goto dP
	}
	ab = jk
	ac = cH
	ad = ao
	av = bk
	ae = W
	af = d
	ag = ap
	ah = e
	Z = g
	ai = e
	aj = aq
	ak = ff
	al = ar
	am = V
	goto b
dN:
	g0 = d
	goto dO
ba:
	fi = c + 12
	dK = c + 4
	bs = c + 8
	goto bb
bc:
	m.StepsLeft = b - 1
	oj = Fn7036(m, f, g, d, bU, bS, fi, bs, dK)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fi
		A = dJ
		B = dK
		C = fg
		D = bU
		E = d
		F = c
		G = f
		H = bR
		I = e
		J = g
		K = bS
		L = bT
		N = bs
		O = p
		P = fh
		Q = o
		R = V
		S = 10
		goto a
	}
	fj = oj
	goto bd
be:
	if fj == 0 {
		ab = fj
		ac = dJ
		ad = dK
		av = fg
		ae = bU
		af = d
		ag = bR
		ah = e
		Z = g
		ai = bS
		aj = bT
		ak = bs
		al = fh
		am = V
		goto b
	}
	om = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	on = base.B2i32(uint32(bU) < uint32(dL))
	if uint32(bU) < uint32(dL) {
		goto dQ
	}
	jv = dJ
dR:
	if uint32(bU) < uint32(dL) {
		goto dS
	}
	g1 = bU
dT:
	oo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fk = base.B2i32(uint32(g1) <= uint32(oo))
	g2 = dL
	fl = jv
	g3 = g1
	cI = on
	goto bf
dQ:
	jv = om
	goto dR
dS:
	g1 = dL
	goto dT
bg:
	jH = fk
	ft = fl
	fu = g2
	fv = fl
	cU = g3
	goto bu
bi:
	dM = c + 16
	aR = cT
	goto bj
bk:
	m.StepsLeft = b - 1
	os = Fn7027(m, f, g, d, aR, fn, dM)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = dM
		A = aR
		B = fm
		C = fn
		D = cT
		E = d
		F = c
		G = f
		H = bR
		I = e
		J = g
		K = bS
		L = bT
		N = bs
		O = p
		P = cI
		Q = o
		R = V
		S = 11
		goto a
	}
	ck = os
	goto bl
bm:
	if ck == -1 {
		goto dU
	}
	if ck == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = ck
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if ck < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = dM
		bc = aR
		bd = fm
		a0 = ck
		bm = cT
		be = d
		as = c
		bD = bR
		bn = e
		bE = g
		bF = bS
		aU = bT
		bG = bs
		aH = p
		bH = cI
		bf = o
		bI = V
		goto e
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if ov&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = ck
		a1 = c
		b8 = aR
		b9 = g
		ca = o
		goto f
	}
dU:
	g4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	jy = *(*int32)(unsafe.Add(a, uint32(g4+8)))
	ow = *(*int32)(unsafe.Add(a, uint32(g4+12)))
	fo = base.B2i32(jy != ow)
	fp = jy
	fq = g4
	goto bn
bo:
	oy = base.B2i32(uint32(aR) < uint32(d))
	if uint32(aR) < uint32(d) {
		goto dV
	}
	jz = 0
dW:
	jB = oy
	fr = jz
	goto br
dV:
	jz = fp
	goto dW
bp:
	m.StepsLeft = b - 1
	oA = Fn6993(m, aR, d, fq)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fo
		A = aR
		B = fp
		C = fq
		D = cT
		E = d
		F = c
		G = f
		H = bR
		I = e
		J = g
		K = bS
		L = bT
		N = bs
		O = p
		P = cI
		Q = o
		R = V
		S = 12
		goto a
	}
	jA = oA
	goto bq
bs:
	fs = aR + fr
	jC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jD = base.B2i32(uint32(fs) <= uint32(jC))
	if uint32(fs) <= uint32(jC) {
		jw = jD
		jx = aR
		fm = fr
		fn = aR
		cT = fs
		goto bh
	}
	jE = jD
	jF = aR
	jG = fs
	goto bt
bv:
	jI = base.B2i32(uint32(cU) < uint32(e))
	if uint32(cU) < uint32(e) {
		js = jI
		dJ = ft
		jt = fu
		fg = fv
		bU = cU
		ju = bs
		fh = cI
		goto a9
	}
	g5 = jI
	goto bw
by:
	fw = *(*int32)(unsafe.Add(a, uint32(f+80)))
	jM = base.B2i32(d-dN < fw)
	if d-dN < fw {
		ab = jM
		ac = g6
		ad = g7
		av = g8
		ae = dN
		af = d
		ag = g9
		ah = e
		Z = g
		ai = d
		aj = ha
		ak = fw
		al = hb
		am = V
		goto b
	}
	jN = jM
	jO = d
	jP = fw
	goto bz
bB:
	fy = c + 12
	aE = c + 8
	goto bC
bD:
	m.StepsLeft = b - 1
	oI = Fn7036(m, f, g, d, cV, cW, fy, aE, 0)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fy
		A = dO
		B = dP
		C = dQ
		D = cV
		E = d
		F = c
		G = f
		H = dR
		I = e
		J = g
		K = cW
		L = dS
		N = aE
		O = p
		P = fx
		Q = o
		R = V
		S = 13
		goto a
	}
	fz = oI
	goto bE
bF:
	if fz == 0 {
		ab = fz
		ac = dO
		ad = dP
		av = dQ
		ae = cV
		af = d
		ag = dR
		ah = e
		Z = g
		ai = cW
		aj = dS
		ak = aE
		al = fx
		am = V
		goto b
	}
	hc = f + 85
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	jT = base.B2i32(jS&64 == 0)
	if jS&64 == 0 {
		hC = jT
		hD = dO
		hE = dP
		hF = dQ
		hG = cV
		hH = dR
		bw = cW
		hI = dS
		bx = aE
		by = hc
		bz = V
		goto r
	}
	jU = jT
	aG = f + 60
	aX = f + 54
	aY = hc
	aZ = f + 52
	goto bG
bI:
	dU = c + 16
	a4 = cX
	goto bJ
bK:
	m.StepsLeft = b - 1
	oN = Fn7027(m, f, g, d, a4, dT, dU)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = dU
		A = dT
		B = a4
		C = hd
		D = cX
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = cY
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 14
		goto a
	}
	cl = oN
	goto bL
bM:
	if cl == -1 {
		goto dX
	}
	if cl == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = cl
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if cl < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = dU
		bc = dT
		bd = a4
		a0 = cl
		bm = cX
		be = d
		as = c
		bD = aG
		bn = e
		bE = g
		bF = cY
		aU = aX
		bG = aE
		aH = p
		bH = aY
		bf = o
		bI = aZ
		goto e
	}
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if oQ&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = cl
		a1 = c
		b8 = a4
		b9 = g
		ca = o
		goto f
	}
dX:
	he = *(*int32)(unsafe.Add(a, uint32(aG)))
	jX = *(*int32)(unsafe.Add(a, uint32(he+8)))
	oR = *(*int32)(unsafe.Add(a, uint32(he+12)))
	fA = base.B2i32(jX != oR)
	dV = jX
	fB = he
	goto bN
bO:
	oT = base.B2i32(uint32(a4) < uint32(d))
	if uint32(a4) < uint32(d) {
		goto dY
	}
	jY = 0
dZ:
	j0 = oT
	fC = jY
	goto bR
dY:
	jY = dV
	goto dZ
bP:
	m.StepsLeft = b - 1
	oV = Fn6993(m, a4, d, fB)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fA
		A = dV
		B = a4
		C = fB
		D = cX
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = cY
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 15
		goto a
	}
	jZ = oV
	goto bQ
bS:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	fD = oY & 24
	hf = a4 + fC
	goto bT
bU:
	j1 = oZ
	goto bV
bW:
	j2 = fD
	j3 = dV
	at = a4
	j4 = fC
	cZ = hf
	hg = cY
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = m.G1
	if o0 == 0 {
		goto d1
	}
	fE = j2
	aB = j3
	aa = j4
d2:
	o3 = m.G1
	if o3 == 0 {
		goto d3
	}
	fF = fE
	a5 = hg
d4:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(s == 16) != 0 {
		goto d5
	}
	fG = fF
d6:
	o8 = m.G1
	if o8 == 0 {
		goto d7
	}
	fH = fG
	fI = cZ
d8:
	pb = m.G1
	if pb|fH == 0 {
		goto d9
	}
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(s == 17) != 0 {
		goto ea
	}
	j8 = fI
eb:
	j9 = fH
	hh = j8
ec:
	pg = m.G1
	if pg == 0 {
		goto ed
	}
	fK = j9
	cJ = hh
ee:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(s == 18) != 0 {
		goto ef
	}
	fL = fK
eg:
	pm = m.G1
	if pm == 0 {
		goto eh
	}
	fM = fL
ei:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(s == 19) != 0 {
		goto ej
	}
	fN = fM
ek:
	ps = m.G1
	if ps == 0 {
		goto el
	}
	kb = fN
em:
	fO = kb
	cm = cJ
	bV = a5
n:
	pt = m.G1
	if pt == 0 {
		goto en
	}
	fP = fO
eo:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(s == 20) != 0 {
		goto ep
	}
	fQ = fP
eq:
	py = m.G1
	if py == 0 {
		goto er
	}
	dW = fQ
	fR = at
	dX = aa
es:
	pB = m.G1
	if dW != 0 {
		goto et
	}
	kd = 1
eu:
	if kd != 0 {
		goto ev
	}
	ke = dW
ew:
	pG = m.G1
	if pG != 0 {
		goto ex
	}
	if uint32(aB) < uint32(d) {
		goto ey
	}
	hj = 0
ez:
	kf = hj
	kg = aB + hj
eA:
	hk = kf
	hl = kg
eB:
	pH = m.G1
	if pH == 0 {
		goto eC
	}
	dY = hk
	dZ = fR
	d0 = dX
	d1 = hl
	d2 = bV
i:
	pI = m.G1
	if pI != 0 {
		goto eD
	}
	kh = aB
eE:
	ki = dY
	kj = aB
	c0 = dZ
	fT = d0
	c1 = kh
	fU = d2
	goto bX
d1:
	o1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	fE = base.B2i32(o2&1 == 0)
	aB = cZ
	aa = o1
	goto d2
d3:
	if fE != 0 {
		fO = fE
		cm = cZ
		bV = hg
		goto n
	}
	j5 = aa + 20
	o4 = *(*int32)(unsafe.Add(a, uint32(j5)))
	fF = o4
	a5 = j5
	goto d4
d5:
	m.StepsLeft = b - 1
	o6 = m.T0[fF].(func(*base.Module, int32, int32, int32) int32)(m, at, d, aa)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fF
		A = aB
		B = at
		C = aa
		D = cZ
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = a5
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 16
		goto a
	}
	fG = o6
	goto d6
d7:
	o9 = base.B2i32(fG == 10)
	if fG == 10 {
		dY = o9
		dZ = at
		d0 = aa
		d1 = cZ
		d2 = a5
		goto i
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	pa = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	fH = base.B2i32(j6 != pa)
	fI = j6
	goto d8
d9:
	pc = base.B2i32(uint32(at) < uint32(d))
	if uint32(at) < uint32(d) {
		goto eF
	}
	j7 = 0
eG:
	j9 = pc
	hh = j7
	goto ec
eF:
	j7 = fI
	goto eG
ea:
	m.StepsLeft = b - 1
	pe = Fn6993(m, at, d, aa)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fH
		A = aB
		B = at
		C = aa
		D = fI
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = a5
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 17
		goto a
	}
	j8 = pe
	goto eb
ed:
	fJ = at + hh
	ph = base.B2i32(uint32(d) <= uint32(fJ))
	if uint32(d) <= uint32(fJ) {
		fO = ph
		cm = fJ
		bV = a5
		goto n
	}
	pi = *(*int32)(unsafe.Add(a, uint32(a5)))
	fK = pi
	cJ = fJ
	goto ee
ef:
	m.StepsLeft = b - 1
	pk = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, at, d, aa)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fK
		A = aB
		B = at
		C = aa
		D = cJ
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = a5
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 18
		goto a
	}
	fL = pk
	goto eg
eh:
	pn = base.B2i32(fL != 13)
	if fL != 13 {
		fO = pn
		cm = cJ
		bV = a5
		goto n
	}
	po = *(*int32)(unsafe.Add(a, uint32(a5)))
	fM = po
	goto ei
ej:
	m.StepsLeft = b - 1
	pq = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, cJ, d, aa)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fM
		A = aB
		B = at
		C = aa
		D = cJ
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = a5
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 19
		goto a
	}
	fN = pq
	goto ek
el:
	ka = base.B2i32(fN == 10)
	if fN == 10 {
		dY = ka
		dZ = at
		d0 = aa
		d1 = cJ
		d2 = a5
		goto i
	}
	kb = ka
	goto em
en:
	pu = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	fP = pu
	goto eo
ep:
	m.StepsLeft = b - 1
	pw = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, at, d, aa)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = fP
		A = aB
		B = at
		C = aa
		D = cm
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = bV
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 20
		goto a
	}
	fQ = pw
	goto eq
er:
	if fQ != 0 {
		dY = fQ
		dZ = at
		d0 = aa
		d1 = cm
		d2 = bV
		goto i
	}
	pz = base.B2i32(uint32(e) <= uint32(aB))
	if uint32(e) <= uint32(aB) {
		dY = pz
		dZ = at
		d0 = aa
		d1 = cm
		d2 = bV
		goto i
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aG)))
	kc = *(*int32)(unsafe.Add(a, uint32(hi+8)))
	pA = *(*int32)(unsafe.Add(a, uint32(hi+12)))
	dW = base.B2i32(kc == pA)
	fR = kc
	dX = hi
	goto es
et:
	kd = pB
	goto eu
ev:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(s == 21) != 0 {
		goto eH
	}
	fS = dW
eI:
	pF = m.G1
	if pF == 0 {
		hk = fS
		hl = fS + aB
		goto eB
	}
	ke = fS
	goto ew
eH:
	m.StepsLeft = b - 1
	pD = Fn6993(m, aB, d, dX)
	a = m.M
	b = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = dW
		A = aB
		B = fR
		C = dX
		D = cm
		E = d
		F = c
		G = f
		H = aG
		I = e
		J = g
		K = bV
		L = aX
		N = aE
		O = p
		P = aY
		Q = o
		R = aZ
		S = 21
		goto a
	}
	fS = pD
	goto eI
ex:
	kf = ke
	kg = cm
	goto eA
ey:
	hj = fR
	goto ez
eC:
	j2 = hk
	j3 = aB
	at = aB
	j4 = dX
	cZ = hl
	hg = bV
	goto d0
eD:
	kh = d1
	goto eE
bY:
	kk = base.B2i32(uint32(c1) < uint32(e))
	if uint32(c1) < uint32(e) {
		jV = kk
		dT = c0
		jW = c0
		hd = fT
		cX = c1
		cY = fU
		goto bH
	}
	hm = kk
	hn = c0
	goto bZ
b1:
	pM = *(*int32)(unsafe.Add(a, uint32(f+76)))
	fZ = base.B2i32(pM == 0)
	goto b2
b3:
	if fZ != 0 {
		kH = fZ
		kI = fV
		kJ = c2
		kK = fW
		kL = c3
		kM = c4
		db = fX
		dc = ho
		dd = fY
		de = c5
		goto cH
	}
	f0 = base.B2i32(uint32(d) <= uint32(e))
	f1 = d
	goto b4
b5:
	if f0 != 0 {
		ko = f0
		kp = fW
		aS = f1
		goto b9
	}
	km = *(*int32)(unsafe.Add(a, uint32(f+60)))
	pP = *(*int32)(unsafe.Add(a, uint32(km+56)))
	f2 = pP
	f3 = km
	goto b6
b7:
	m.StepsLeft = b - 1
	pR = m.T0[f2].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, e, d, f3)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = f2
		A = fV
		B = c2
		C = f3
		D = c3
		E = d
		F = c
		G = f
		H = c4
		I = e
		J = g
		K = fX
		L = f1
		N = fY
		O = p
		P = c5
		Q = o
		R = aC
		S = 22
		goto a
	}
	kn = pR
	goto b8
ca:
	hp = *(*int32)(unsafe.Add(a, uint32(f+372)))
	hq = d - e
	pU = base.B2i32(uint32(hp) < uint32(hq))
	if uint32(hp) < uint32(hq) {
		goto eJ
	}
	kq = d
eK:
	pV = *(*int32)(unsafe.Add(a, uint32(f+80)))
	pW = *(*int32)(unsafe.Add(a, uint32(f+376)))
	f4 = base.B2i32(pW == -1)
	c6 = hq
	c7 = pV
	aT = kq
	f5 = pU
	goto cb
eJ:
	kq = hp + e
	goto eK
cc:
	if f4 != 0 {
		hx = f4
		c9 = c6
		d5 = c2
		da = c7
		d6 = c3
		d7 = c4
		hy = f5
		d8 = c5
		goto cA
	}
	kr = base.B2i32(c6 < c7)
	if c6 < c7 {
		ab = kr
		ac = c6
		ad = c2
		av = c7
		ae = c3
		af = d
		ag = c4
		ah = e
		Z = g
		ai = aT
		aj = aS
		ak = f5
		al = c5
		am = aC
		goto b
	}
	ks = kr
	bW = f + 60
	bX = f + 52
	bY = f + 376
	goto cd
cf:
	hr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if uint32(hr) < uint32(d-cn) {
		goto eL
	}
	kx = d
eM:
	f6 = kx
	d3 = c + 8
	f7 = hr
	bt = c + 12
	goto cg
eL:
	kx = hr + cn
	goto eM
ch:
	m.StepsLeft = b - 1
	p0 = Fn7037(m, f, g, d, f6, aT, aS, bt, d3)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = f6
		A = d3
		B = bW
		C = f7
		D = cn
		E = d
		F = c
		G = f
		H = bX
		I = e
		J = g
		K = aT
		L = aS
		N = bt
		O = p
		P = bY
		Q = o
		R = aC
		S = 23
		goto a
	}
	f8 = p0
	goto ci
cj:
	if f8 == 0 {
		ab = f8
		ac = d3
		ad = bW
		av = f7
		ae = cn
		af = d
		ag = bX
		ah = e
		Z = g
		ai = aT
		aj = aS
		ak = bt
		al = bY
		am = aC
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(hs) < uint32(cn) {
		goto eN
	}
	ht = cn
eO:
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f9 = base.B2i32(uint32(p3) <= uint32(ht))
	ga = ht
	hu = hs
	goto ck
eN:
	ht = hs
	goto eO
cl:
	kD = f9
	gd = ga
	ge = hu
	c8 = ga
	goto cx
cn:
	p6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	gc = p6
	goto co
cp:
	m.StepsLeft = b - 1
	p8 = Fn6996(m, gc, g, co, d)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = gc
		A = co
		B = bW
		C = gb
		D = hv
		E = d
		F = c
		G = f
		H = bX
		I = e
		J = g
		K = aT
		L = aS
		N = bt
		O = p
		P = bY
		Q = o
		R = aC
		S = 24
		goto a
	}
	bu = p8
	goto cq
cr:
	d4 = gc
	goto cs
ct:
	m.StepsLeft = b - 1
	qc = Fn7027(m, f, g, d, co, bu, d4)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = d4
		A = co
		B = bW
		C = gb
		D = bu
		E = d
		F = c
		G = f
		H = bX
		I = e
		J = g
		K = aT
		L = aS
		N = bt
		O = p
		P = bY
		Q = o
		R = aC
		S = 25
		goto a
	}
	bZ = qc
	goto cu
cv:
	if bZ == -1 {
		goto eP
	}
	if bZ == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = bZ
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if bZ < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = d4
		bc = co
		bd = bW
		a0 = bZ
		bm = bu
		be = d
		as = c
		bD = bX
		bn = e
		bE = g
		bF = aT
		aU = aS
		bG = bt
		aH = p
		bH = bY
		bf = o
		bI = aC
		goto e
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if qf&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = bZ
		a1 = c
		b8 = co
		b9 = g
		ca = o
		goto f
	}
eP:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kA = base.B2i32(uint32(kz) <= uint32(bu))
	if uint32(kz) <= uint32(bu) {
		ky = kA
		co = bu
		gb = bZ
		hv = bu
		goto cm
	}
	kB = kA
	kC = bu
	goto cw
cy:
	kE = base.B2i32(uint32(e) <= uint32(c8))
	if uint32(e) <= uint32(c8) {
		kt = kE
		ku = gd
		kv = ge
		cn = c8
		kw = bt
		goto ce
	}
	hw = kE
	goto cz
cB:
	if c9 < da {
		ab = hx
		ac = c9
		ad = d5
		av = da
		ae = d6
		af = d
		ag = d7
		ah = e
		Z = g
		ai = aT
		aj = aS
		ak = hy
		al = d8
		am = aC
		goto b
	}
	gf = c + 12
	d9 = c + 8
	goto cC
cD:
	m.StepsLeft = b - 1
	qk = Fn7037(m, f, g, d, d, aT, aS, gf, d9)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = gf
		A = c9
		B = d5
		C = da
		D = d6
		E = d
		F = c
		G = f
		H = d7
		I = e
		J = g
		K = aT
		L = aS
		N = d9
		O = p
		P = d8
		Q = o
		R = aC
		S = 26
		goto a
	}
	gg = qk
	goto cE
cF:
	kF = base.B2i32(gg == 0)
	if gg == 0 {
		ab = kF
		ac = c9
		ad = d5
		av = da
		ae = d6
		af = d
		ag = d7
		ah = e
		Z = g
		ai = aT
		aj = aS
		ak = d9
		al = d8
		am = aC
		goto b
	}
	kG = kF
	goto cG
cI:
	cK = f + 60
	cL = f + 52
	goto cJ
cL:
	qp = *(*int32)(unsafe.Add(a, uint32(cK)))
	gi = qp
	goto cM
cN:
	m.StepsLeft = b - 1
	qr = Fn6996(m, gi, g, cp, d)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = gi
		A = hz
		B = cK
		C = gh
		D = cp
		E = d
		F = c
		G = f
		H = cL
		I = e
		J = g
		K = db
		L = dc
		N = dd
		O = p
		P = de
		Q = o
		R = aC
		S = 27
		goto a
	}
	bl = qr
	goto cO
cP:
	ea = gi
	goto cQ
cR:
	m.StepsLeft = b - 1
	qv = Fn7027(m, f, g, d, cp, bl, ea)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = ea
		A = bl
		B = cK
		C = gh
		D = cp
		E = d
		F = c
		G = f
		H = cL
		I = e
		J = g
		K = db
		L = dc
		N = dd
		O = p
		P = de
		Q = o
		R = aC
		S = 28
		goto a
	}
	bv = qv
	goto cS
cT:
	if bv == -1 {
		goto eQ
	}
	if bv == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = bv
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if bv < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = ea
		bc = bl
		bd = cK
		a0 = bv
		bm = cp
		be = d
		as = c
		bD = cL
		bn = e
		bE = g
		bF = db
		aU = dc
		bG = dd
		aH = p
		bH = de
		bf = o
		bI = aC
		goto e
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if qy&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = bv
		a1 = c
		b8 = cp
		b9 = g
		ca = o
		goto f
	}
eQ:
	kO = base.B2i32(uint32(e) <= uint32(bl))
	if uint32(e) <= uint32(bl) {
		kN = kO
		hz = bl
		gh = bv
		cp = bl
		goto cK
	}
	hA = kO
	hB = bl
	goto cU
cV:
	bA = f + 60
	bB = f + 52
	goto cW
cY:
	ec = c + 16
	au = df
	goto cZ
c0:
	m.StepsLeft = b - 1
	qD = Fn7027(m, f, g, d, au, eb, ec)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = ec
		A = eb
		B = au
		C = hJ
		D = df
		E = d
		F = c
		G = f
		H = bA
		I = e
		J = g
		K = bw
		L = bB
		N = bx
		O = p
		P = by
		Q = o
		R = bz
		S = 29
		goto a
	}
	cq = qD
	goto c1
c2:
	if cq == -1 {
		goto eR
	}
	if cq == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = cq
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if cq < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = ec
		bc = eb
		bd = au
		a0 = cq
		bm = df
		be = d
		as = c
		bD = bA
		bn = e
		bE = g
		bF = bw
		aU = bB
		bG = bx
		aH = p
		bH = by
		bf = o
		bI = bz
		goto e
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if qG&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = cq
		a1 = c
		b8 = au
		b9 = g
		ca = o
		goto f
	}
eR:
	hK = *(*int32)(unsafe.Add(a, uint32(bA)))
	kR = *(*int32)(unsafe.Add(a, uint32(hK+8)))
	qH = *(*int32)(unsafe.Add(a, uint32(hK+12)))
	gj = base.B2i32(kR != qH)
	gk = kR
	gl = hK
	goto c3
c4:
	qJ = base.B2i32(uint32(au) < uint32(d))
	if uint32(au) < uint32(d) {
		goto eS
	}
	kS = 0
eT:
	kU = qJ
	dg = kS
	goto c7
eS:
	kS = gk
	goto eT
c5:
	m.StepsLeft = b - 1
	qL = Fn6993(m, au, d, gl)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = gj
		A = gk
		B = au
		C = gl
		D = df
		E = d
		F = c
		G = f
		H = bA
		I = e
		J = g
		K = bw
		L = bB
		N = bx
		O = p
		P = by
		Q = o
		R = bz
		S = 30
		goto a
	}
	kT = qL
	goto c6
c8:
	gm = dg + au
	kV = base.B2i32(uint32(gm) < uint32(e))
	if uint32(gm) < uint32(e) {
		kP = kV
		eb = au
		kQ = au
		hJ = dg
		df = gm
		goto cX
	}
	hL = kV
	cM = au
	cr = gm
	goto c9
da:
	if cr != e {
		ab = hL
		ac = cM
		ad = au
		av = dg
		ae = cr
		af = d
		ag = bA
		ah = e
		Z = g
		ai = bw
		aj = bB
		ak = bx
		al = by
		am = bz
		goto b
	}
	dh = c + 16
	goto db
dc:
	m.StepsLeft = b - 1
	qQ = Fn7027(m, f, g, d, cr, cM, dh)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		t = h
		u = j
		v = k
		w = i
		x = l
		y = n
		z = dh
		A = cM
		B = au
		C = dg
		D = cr
		E = d
		F = c
		G = f
		H = bA
		I = e
		J = g
		K = bw
		L = bB
		N = bx
		O = p
		P = by
		Q = o
		R = bz
		S = 31
		goto a
	}
	b0 = qQ
	goto dd
de:
	if b0 == -23 {
		bJ = h
		bK = j
		bL = k
		bM = i
		bN = l
		bO = n
		cu = b0
		aV = c
		cv = e
		cw = g
		bP = o
		goto g
	}
	if b0 == -1 {
		ab = dh
		ac = cM
		ad = au
		av = b0
		ae = cr
		af = d
		ag = bA
		ah = e
		Z = g
		ai = bw
		aj = bB
		ak = bx
		al = by
		am = bz
		goto b
	}
	if b0 < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = dh
		bc = cM
		bd = au
		a0 = b0
		bm = cr
		be = d
		as = c
		bD = bA
		bn = e
		bE = g
		bF = bw
		aU = bB
		bG = bx
		aH = p
		bH = by
		bf = o
		bI = bz
		goto e
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(f+52))))
	if qT&16 == 0 {
		b1 = h
		b2 = j
		b3 = k
		b4 = i
		b5 = l
		b6 = n
		b7 = b0
		a1 = c
		b8 = e
		b9 = g
		ca = o
		goto f
	}
	goto df
dg:
	hM = -1
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(f+52))))
	if qV&16 == 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = ab
		bc = ac
		bd = ad
		a0 = hM
		bm = ae
		be = af
		as = c
		bD = ag
		bn = ah
		bE = Z
		bF = ai
		aU = aj
		bG = ak
		aH = p
		bH = al
		bf = o
		bI = am
		goto e
	}
	qW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if qW < 0 {
		a6 = h
		a7 = j
		a8 = k
		a9 = i
		ba = l
		bb = n
		bC = ab
		bc = ac
		bd = ad
		a0 = hM
		bm = ae
		be = af
		as = c
		bD = ag
		bn = ah
		bE = Z
		bF = ai
		aU = aj
		bG = ak
		aH = p
		bH = al
		bf = o
		bI = am
		goto e
	}
	qX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b1 = h
	b2 = j
	b3 = k
	b4 = i
	b5 = l
	b6 = n
	b7 = hM
	a1 = c
	b8 = qX
	b9 = Z
	ca = o
	goto f
dh:
	qZ = *(*int32)(unsafe.Add(a, uint32(as)+16))
	m.StepsLeft = b - 1
	Fn9752(m, qZ)
	a = m.M
	b = m.StepsLeft
	q0 = *(*int32)(unsafe.Add(a, uint32(as)+76))
	m.StepsLeft = b - 1
	Fn9752(m, q0)
	a = m.M
	b = m.StepsLeft
	q1 = *(*int32)(unsafe.Add(a, uint32(as)+84))
	m.StepsLeft = b - 1
	Fn9752(m, q1)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(as)+88))
	if cs != 0 {
		goto eU
	}
	hR = bc
	gp = bd
	ed = bm
	gq = be
eV:
	*(*int64)(unsafe.Add(a, uint32(as)+84)) = 0
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = hS
	hT = base.B2i32(aH == hS)
	if aH == hS {
		eg = hR
		eh = gp
		ei = ed
		ej = gq
		ek = cs
		el = hT
		em = aU
		goto j
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if q7&32 == 0 {
		eg = hR
		eh = gp
		ei = ed
		ej = gq
		ek = cs
		el = hT
		em = aU
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if ee <= 0 {
		eg = ee
		eh = gp
		ei = ed
		ej = gq
		ek = cs
		el = hT
		em = aU
		goto j
	}
	hU = ee & 3
	gr = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	k4 = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	k5 = 0
	if 4 <= uint32(ee) {
		goto eW
	}
	la = ed
	hX = k5
	lb = aU
eX:
	lc = hX << 2
	hY = lc + k4
	hZ = lc + gr
	ld = hU
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = le
	*(*int32)(unsafe.Add(a, uint32(hZ))) = le
	lf = 4
	lg = hY + lf
	lh = hZ + lf
	h0 = ld - 1
	if h0 != 0 {
		hY = lg
		hZ = lh
		ld = h0
		goto eY
	}
	eg = lg
	eh = lh
	ei = la
	ej = h0
	ek = hX
	el = gr
	em = lb
j:
	if a0 != -1100 {
		aI = a6
		aJ = a7
		aK = a8
		aL = a9
		aM = ba
		aN = bb
		aO = a0
		aP = as
		aQ = bf
		goto c
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(as)+52))
	li = eg
	lj = eh
	lk = ei
	ll = ej
	h1 = q8
	lm = ek
	h2 = el
	ln = em
	goto di
eU:
	kW = cs + 4
	hN = *(*int32)(unsafe.Add(a, uint32(kW)))
	if hN != 0 {
		goto eZ
	}
	k0 = bc
	k1 = bd
	k2 = hN
	k3 = be
e0:
	q6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.StepsLeft = b - 1
	Fn9752(m, q6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, cs)
	a = m.M
	b = m.StepsLeft
	hR = k0
	gp = k1
	ed = k2
	gq = k3
	goto eV
eZ:
	hO = 12
	kX = 0
	kY = hN
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(cs)))
	hP = hO + q2
	q3 = *(*int32)(unsafe.Add(a, uint32(hP-12)))
	if 0 <= q3 {
		goto e2
	}
	gn = kY
e3:
	kZ = hO + 16
	hQ = kX + 1
	if uint32(hQ) < uint32(gn) {
		hO = kZ
		kX = hQ
		kY = gn
		goto e1
	}
	k0 = kZ
	k1 = hQ
	k2 = gn
	k3 = hP
	goto e0
e2:
	q4 = *(*int32)(unsafe.Add(a, uint32(hP)))
	m.StepsLeft = b - 1
	Fn9752(m, q4)
	a = m.M
	b = m.StepsLeft
	q5 = *(*int32)(unsafe.Add(a, uint32(kW)))
	gn = q5
	goto e3
eW:
	hV = ee & 2147483644
	gs = 0
	k6 = k5
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = gs + k4
	ct = -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = ct
	di = gs + gr
	*(*int32)(unsafe.Add(a, uint32(di))) = ct
	hW = 4
	*(*int32)(unsafe.Add(a, uint32(ef+hW))) = ct
	*(*int32)(unsafe.Add(a, uint32(di+hW))) = ct
	k7 = 8
	*(*int32)(unsafe.Add(a, uint32(ef+k7))) = ct
	*(*int32)(unsafe.Add(a, uint32(di+k7))) = ct
	k8 = 12
	*(*int32)(unsafe.Add(a, uint32(ef+k8))) = ct
	*(*int32)(unsafe.Add(a, uint32(di+k8))) = ct
	k9 = gs + 16
	gt = k6 + hW
	if hV != gt {
		gs = k9
		k6 = gt
		goto e4
	}
	if hU == 0 {
		eg = k9
		eh = ef
		ei = di
		ej = hU
		ek = gt
		el = gr
		em = hV
		goto j
	}
	la = di
	hX = gt
	lb = hV
	goto eX
dj:
	h3 = 0
	ra = m.G1
	if ra == 2 {
		goto e5
	}
	en = h1
	lp = h3
e6:
	rh = m.G1
	if rh == 2 {
		goto e7
	}
	h4 = h3
e8:
	ro = m.G1
	if ro == 0 {
		goto e9
	}
	eo = lp
	lr = h3
fa:
	rq = m.G1
	if rq == 0 {
		goto fb
	}
fc:
	rr = m.G1
	ls = 0
	if base.B2i32(rr == ls)|base.B2i32(h4 == ls) != 0 {
		goto fd
	}
fe:
	rt = m.G1
	if rt == 0 {
		goto ff
	}
fg:
	ru = m.G1
	if ru == 0 {
		goto fh
	}
	h5 = eo
fi:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(h4 == 1) != 0 {
		goto fj
	}
fk:
	ry = m.G1
	if ry == 0 {
		goto fl
	}
fm:
	rI = m.G1
	if rI == 1 {
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = bb
		z = bC
		A = li
		B = lj
		C = a0
		D = lk
		E = ll
		F = as
		G = h1
		H = lm
		I = bn
		J = h2
		K = bF
		L = ln
		N = bG
		O = aH
		P = bH
		Q = bf
		R = bI
		S = 32
		goto a
	}
	goto dk
e5:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 8
	re = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(re)))
	rf = *(*int32)(unsafe.Add(a, uint32(lo)))
	rg = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	en = rf
	lp = rg
	goto e6
t:
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = lv
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 4
	rE = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = en
	*(*int32)(unsafe.Add(a, uint32(lw)+4)) = lu
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 8
	goto fm
e7:
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk - 4
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	h4 = rn
	goto e8
e9:
	rp = m.G0
	lq = rp - 16
	m.G0 = lq
	eo = lq
	lr = base.B2i32(4294967287 < uint32(en-9))
	goto fa
fb:
	if lr != 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = en
	goto fc
fd:
	m.StepsLeft = b - 1
	Fn3907(m, 16903464, eo)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		lu = eo
		lv = 0
		goto t
	}
	goto fe
ff:
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	m.StepsLeft = b - 1
	rv = Fn4021(m)
	a = m.M
	b = m.StepsLeft
	h5 = rv
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn4036(m, h5, en)
	a = m.M
	b = m.StepsLeft
	lt = 1
	rx = m.G1
	if rx == lt {
		lu = h5
		lv = lt
		goto t
	}
	goto fk
fl:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	rL = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	m.StepsLeft = b - 1
	Fn9752(m, rL)
	a = m.M
	b = m.StepsLeft
	rM = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	m.StepsLeft = b - 1
	Fn9752(m, rM)
	a = m.M
	b = m.StepsLeft
	rN = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	m.StepsLeft = b - 1
	Fn9752(m, rN)
	a = m.M
	b = m.StepsLeft
	lx = -23
	ep = *(*int32)(unsafe.Add(a, uint32(aV)+88))
	if ep == 0 {
		aI = bJ
		aJ = bK
		aK = bL
		aL = bM
		aM = bN
		aN = bO
		aO = lx
		aP = aV
		aQ = bP
		goto c
	}
	ly = ep + 4
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	if lz != 0 {
		goto fn
	}
fo:
	rS = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.StepsLeft = b - 1
	Fn9752(m, rS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, ep)
	a = m.M
	b = m.StepsLeft
	aI = bJ
	aJ = bK
	aK = bL
	aL = bM
	aM = bN
	aN = bO
	aO = lx
	aP = aV
	aQ = bP
	goto c
fn:
	h6 = 12
	lA = 0
	lB = lz
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = *(*int32)(unsafe.Add(a, uint32(ep)))
	lC = h6 + rO
	rP = *(*int32)(unsafe.Add(a, uint32(lC-12)))
	if 0 <= rP {
		goto fq
	}
	h7 = lB
fr:
	lD = lA + 1
	if uint32(lD) < uint32(h7) {
		h6 = h6 + 16
		lA = lD
		lB = h7
		goto fp
	}
	goto fo
fq:
	rQ = *(*int32)(unsafe.Add(a, uint32(lC)))
	m.StepsLeft = b - 1
	Fn9752(m, rQ)
	a = m.M
	b = m.StepsLeft
	rR = *(*int32)(unsafe.Add(a, uint32(ly)))
	h7 = rR
	goto fr
dn:
	rU = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	m.StepsLeft = b - 1
	Fn9752(m, rU)
	a = m.M
	b = m.StepsLeft
	rV = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	m.StepsLeft = b - 1
	Fn9752(m, rV)
	a = m.M
	b = m.StepsLeft
	rW = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	m.StepsLeft = b - 1
	Fn9752(m, rW)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(a1)+88))
	if eq != 0 {
		goto fs
	}
ft:
	lK = b8 - b9
	goto do
fs:
	lE = eq + 4
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	if lF != 0 {
		goto fu
	}
fv:
	r1 = *(*int32)(unsafe.Add(a, uint32(eq)))
	m.StepsLeft = b - 1
	Fn9752(m, r1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, eq)
	a = m.M
	b = m.StepsLeft
	goto ft
fu:
	lG = 0
	lH = lF
	h8 = 12
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rX = *(*int32)(unsafe.Add(a, uint32(eq)))
	lI = h8 + rX
	rY = *(*int32)(unsafe.Add(a, uint32(lI-12)))
	if 0 <= rY {
		goto fx
	}
	h9 = lH
fy:
	lJ = lG + 1
	if uint32(lJ) < uint32(h9) {
		lG = lJ
		lH = h9
		h8 = h8 + 16
		goto fw
	}
	goto fv
fx:
	rZ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.StepsLeft = b - 1
	Fn9752(m, rZ)
	a = m.M
	b = m.StepsLeft
	r0 = *(*int32)(unsafe.Add(a, uint32(lE)))
	h9 = r0
	goto fy
dp:
	m.G0 = aP + 96
	lL = aI
	lM = aJ
	lN = aK
	lO = aL
	lP = aM
	lQ = aN
	lR = aQ
	lS = aO
	goto s
A:
	m.StepsLeft = b
	return lT
}
func Fn7742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, qi, qj, qk, ql, qm, ab, qn, qo, qp, qq, qr, qs, qt, qu, qv int32
	var qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL int32
	var qM, K, cX, cY, W, kd, ke, aZ, cZ, c0, kf, aR, Q, aJ, aA, af int32
	var a6, Y, Z, aS, aK, R, S, T, U, V, I, qN, qO, qP, qQ, qR int32
	var qS, qT, f, qU, kg, ez, eA, hj, bt, c, qV, kh, ki, kj, hk, hl int32
	var qW, kk, qX, qY, hm, qZ, kl, ao, q0, km, eB, bu, q1, kn, ko, kp int32
	var hn, ho, q2, q3, kq, q4, hp, q5, kr, aL, q6, q7, eC, eD, q8, eE int32
	var q9, ra, c1, ks, rb, eF, aa, c2, c3, rc, eG, rd, kt, re, rf, hq int32
	var rg, eH, rh, ri, rj, ap, rk, rl, aB, rm, rn, ro, d, rp, bR, rq int32
	var rr, rs, hr, rt, ru, eI, ku, rv, rw, rx, kv, P, ry, kw, rz, rA int32
	var eJ, hs, kx, bv, c4, bS, eK, bT, rB, eL, rC, rD, rE, eM, rF, rG int32
	var ht, c5, ky, kz, kA, kB, kC, eN, eO, aM, e, rH, hu, kD, rI, kE int32
	var kF, rJ, eP, hv, rK, kG, hw, hx, hy, ag, ak, rL, hz, c6, kH, kI int32
	var eQ, hA, eR, eS, rM, rN, rO, eT, rP, rQ, eU, kJ, kK, a7, c7, bU int32
	var rR, eV, rS, kL, kM, rT, kN, rU, kO, rV, rW, rX, rY, rZ, r0, r1 int32
	var kP, r2, r3, r4, r5, r6, r7, r8, kQ, r9, sa, eW, sb, kR, sc, sd int32
	var hB, se, sf, sg, sh, si, sj, kS, sk, sl, sm, sn, so, kT, sp, kU int32
	var c8, sq, eX, sr, kV, kW, ss, kX, st, su, sv, sw, sx, kY, sy, sz int32
	var eY, kZ, sA, sB, sC, sD, sE, sF, sG, k0, sH, sI, eZ, sJ, k1, hC int32
	var sK, sL, bV, sM, k2, sN, k3, sO, sP, sQ, sR, sS, sT, k4, sU, sV int32
	var sW, k5, sX, k6, hD, e0, sY, sZ, s0, k7, k8, hE, e1, e2, s1, e3 int32
	var s2, s3, s4, c9, s5, k9, la, lb, e4, e5, da, lc, s6, e6, s7, s8 int32
	var s9, e7, ta, ld, le, tb, tc, a8, e8, td, te, tf, db, tg, hF, lf int32
	var dc, th, lg, lh, li, ti, lj, lk, ll, tj, hG, lm, hH, tk, ln, hI int32
	var tl, lo, lp, hJ, lq, a0, hK, a1, tm, e9, fa, tn, to, tp, fb, tq int32
	var hL, lr, ls, lt, aT, hM, ba, hN, bk, tr, fc, ts, tt, tu, dd, tv int32
	var tw, tx, lu, bW, fd, hO, ty, lv, lw, fe, ff, tz, tA, tB, fg, tC int32
	var tD, lx, bl, hP, bX, tE, ly, tF, lz, tG, tH, tI, tJ, tK, tL, tM int32
	var lA, tN, tO, tP, tQ, tR, tS, tT, lB, tU, tV, fh, tW, lC, tX, tY int32
	var hQ, tZ, t0, t1, t2, t3, t4, lD, t5, t6, t7, t8, t9, lE, ua, lF int32
	var bY, ub, fi, uc, lG, lH, ud, lI, ue, uf, ug, uh, ui, lJ, uj, uk int32
	var fj, lK, ul, um, un, uo, up, uq, ur, lL, us, ut, fk, uu, lM, hR int32
	var uv, uw, bZ, ux, lN, uy, lO, uz, uA, uB, uC, uD, uE, lP, uF, uG int32
	var uH, lQ, uI, lR, lS, de, uJ, df, uK, uL, lT, uM, uN, uO, uP, uQ int32
	var lU, uR, uS, fl, lV, uT, uU, uV, uW, uX, uY, uZ, lW, u0, u1, fm int32
	var u2, lX, hS, u3, u4, b0, u5, lY, u6, lZ, u7, u8, u9, va, vb, vc int32
	var l4, vd, ve, vf, l5, vg, l6, l7, fn, vh, vi, vj, l8, l9, hT, ma int32
	var fo, fp, fq, vk, fr, fs, vl, vm, vn, dg, vo, mb, mc, vp, md, b1 int32
	var bw, hU, b2, bx, by, N, ft, O, vq, vr, me, vs, vt, mf, mg, hV int32
	var hW, hX, b3, vu, dh, vv, vw, vx, vy, vz, di, vA, vB, vC, vD, vE int32
	var aU, mh, mi, hY, hZ, vF, vG, vH, vI, vJ, vK, vL, fu, vM, mj, fv int32
	var fw, vN, mk, vO, ml, vP, vQ, bm, vR, fx, h0, fy, fz, vS, mm, mn int32
	var fA, fB, vT, mo, vU, vV, mp, vW, mq, h1, vX, vY, mr, vZ, ms, mt int32
	var h2, h3, v0, v1, v2, v3, mu, bz, v4, mv, h4, h5, h6, h7, h8, v5 int32
	var v6, v7, v8, v9, wa, dj, wb, wc, wd, we, wf, wg, wh, h9, mw, mx int32
	var my, wi, b4, fC, fD, L, b5, J, wj, fE, wk, fF, wl, wm, wn, wo int32
	var wp, fG, wq, wr, ws, wt, bA, mz, mA, mB, wu, wv, ww, wx, wy, wz int32
	var wA, fH, wB, wC, mC, wD, ia, bb, wE, mD, fI, wF, mE, ib, wG, mF int32
	var wH, wI, fJ, wJ, wK, mG, wL, ic, wM, mH, mI, wN, wO, wP, id, ie int32
	var ig, wQ, wR, wS, wT, wU, wV, fK, wW, wX, wY, mJ, wZ, dk, w0, fL int32
	var w1, mK, mL, mM, aC, aD, aE, aq, ah, bc, aV, ih, dl, aw, al, ii int32
	var ax, dm, ai, ar, ay, aN, w2, w3, w4, bn, w5, fM, w6, w7, fN, w8 int32
	var w9, xa, as, xb, fO, bB, xc, mN, xd, xe, xf, mO, aW, xg, aO, ij int32
	var xh, mP, xi, xj, fP, xk, xl, mQ, xm, xn, xo, xp, xq, mR, xr, xs int32
	var fQ, mS, xt, xu, xv, xw, xx, xy, xz, mT, xA, xB, fR, xC, mU, ik int32
	var xD, xE, b6, xF, mV, xG, mW, xH, xI, xJ, xK, xL, xM, mX, xN, xO int32
	var xP, mY, xQ, mZ, m0, fS, xR, il, xS, xT, xU, xV, xW, fT, xX, xY int32
	var xZ, x0, im, fU, m1, m2, x1, x2, x3, x4, x5, x6, x7, m3, x8, x9 int32
	var in, io, fV, ya, m4, yb, yc, m5, yd, ye, m6, yf, yg, yh, yi, yj int32
	var yk, fW, yl, ym, yn, m7, yo, bo, yp, ip, yq, m8, iq, ir, yr, ys int32
	var yt, m9, aX, fX, yu, fY, fZ, yv, yw, na, f0, f1, f2, yx, yy, yz int32
	var is, yA, it, iu, iv, iw, ix, iy, yB, yC, yD, f3, f4, yE, yF, yG int32
	var dn, do, dp, dq, dr, b7, ds, dt, yH, nb, nc, nd, du, b8, bC, bD int32
	var bE, a2, ne, dv, iz, b9, yI, yJ, nf, ng, f5, f6, dw, yK, nh, f7 int32
	var f8, iA, yL, yM, yN, iB, yO, ni, ca, iC, iD, iE, yP, yQ, f9, yR int32
	var yS, yT, nj, yU, iF, iG, nk, yV, yW, nl, iH, nm, nn, no, np, iI int32
	var yX, nq, nr, ns, nt, nu, nv, ga, gb, cb, gc, iJ, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, yY, nw, nx, aF, cc, ny, cd, nz, iK, bd int32
	var bp, iL, iM, ce, cf, cg, ch, ci, cj, ck, cl, yZ, nA, cm, gn, y0 int32
	var y1, y2, gp, gq, gr, gs, y3, nB, nC, gt, gu, y4, nD, y5, y6, y7 int32
	var nE, gv, y8, nF, nG, y9, za, iN, nH, zb, nI, nJ, nK, iO, nL, zc int32
	var nM, dx, dy, dz, dA, dB, zd, ze, nN, iP, iQ, iR, iS, iT, iU, gw int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, zf, zg, zh, gx, gy, zi int32
	var zj, zk, ac, ad, be, i5, aj, dC, dD, bF, cn, bG, co, bH, bf, bI int32
	var bJ, bK, bL, bM, zl, zm, nO, i6, cp, nP, nQ, i7, nR, nS, i8, nT int32
	var nU, nV, gz, nW, gA, i9, gB, ja, nX, gC, nY, jb, gD, gE, nZ, n0 int32
	var n1, jc, n2, n3, jd, je, n4, jf, n5, n6, gF, dE, zn, gG, zo, zp int32
	var zq, zr, zs, gH, zt, zu, zv, zw, bN, n7, n8, n9, zx, zy, zz, zA int32
	var zB, zC, zD, gI, zE, zF, oa, zG, jg, bg, zH, ob, gJ, zI, oc, jh int32
	var zJ, od, zK, zL, gK, zM, zN, oe, zO, ji, zP, of, og, zQ, zR, zS int32
	var jj, jk, jl, zT, zU, zV, zW, zX, zY, gL, zZ, z0, z1, oh, z2, dF int32
	var z3, gM, z4, oi, oj, an, aG, aH, am, aY, dG, aP, gN, dH, cq, az int32
	var at, aI, jm, a3, a4, z5, z6, z7, au, z8, z9, gO, Aa, Ab, Ac, av int32
	var Ad, gP, gQ, Ae, ok, Af, Ag, Ah, ol, bh, Ai, jn, Aj, om, Ak, on int32
	var gR, gS, Al, Am, oo, An, Ao, Ap, Aq, Ar, op, As, At, gT, oq, Au int32
	var Av, Aw, Ax, Ay, Az, AA, or, AB, AC, gU, AD, os, jo, AE, AF, cr int32
	var AG, ot, AH, ou, AI, AJ, AK, AL, AM, AN, ov, AO, AP, AQ, ow, AR int32
	var ox, oy, gV, AS, jp, AT, AU, AV, AW, AX, gW, AY, AZ, A0, A1, jq int32
	var gX, oz, oA, A2, A3, A4, A5, A6, A7, A8, oB, A9, Ba, jr, js, gY int32
	var Bb, oC, Bc, Bd, oD, Be, Bf, oE, Bg, Bh, Bi, Bj, Bk, Bl, gZ, Bm int32
	var Bn, Bo, oF, Bp, bq, Bq, Br, oG, oH, jt, ju, Bs, Bt, Bu, oI, dI int32
	var a5, Bv, oJ, jv, jw, jx, Bw, Bx, By, oK, Bz, oL, oM, bi, a9, dJ int32
	var aQ, dK, br, BA, oN, oO, g0, g1, cs, BB, oP, g2, jy, g3, BC, BD int32
	var BE, jz, BF, oQ, ct, g4, g5, g6, BG, BH, g7, BI, BJ, BK, BL, jA int32
	var jB, oR, BM, BN, oS, jC, oT, oU, oV, jD, oW, oX, jE, oY, g8, oZ int32
	var o0, o1, o2, o3, o4, o5, cu, dL, dM, bs, dN, dO, dP, bO, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, BO, BP, BQ, o6, o7, BR, BS, BT, BU, BV int32
	var BW, g9, BX, BY, BZ, B0, cv, o8, o9, pa, B1, B2, B3, B4, B5, B6 int32
	var B7, pb, B8, B9, Ca, pc, pd, jF, pe, pf, jG, Cb, Cc, pg, ph, jH int32
	var pi, pj, jI, Cd, pk, Ce, Cf, jJ, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn int32
	var Co, ha, Cp, Cq, Cr, Cs, Ct, Cu, hb, pl, pm, pn, po, pp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, Cv, Cw, cw, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, cx, d9, ea, eb, ec, ed, ee int32
	var Cx, bj, ef, eg, cy, eh, ei, ej, ek, el, em, en, bP, eo, ep, eq int32
	var er, es, et, eu, ev, Cy, Cz, CA, CB, CC, CD, CE, CF, pD, CG, CH int32
	var ew, ex, CI, CJ, CK, CL, CM, CN, CO, jK, CP, pE, CQ, pF, pG, CR int32
	var CS, jL, CT, hc, CU, CV, jM, CW, CX, pH, CY, pI, CZ, pJ, pK, pL int32
	var C0, C1, C2, C3, C4, C5, pM, C6, C7, C8, jN, C9, pN, Da, pO, cz int32
	var bQ, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, Db, pP, pQ, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, ey, jW, hd, jX, jY, jZ, he, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, j8, j9, Dc, Dd, De, hf, hg, Df, Dg, Dh, pR, ka, pS, pT int32
	var pU, pV, pW, pX, pY, pZ, hh, p0, kb, p1, p2, p3, p4, p5, p6, p7 int32
	var p8, p9, qa, qb, qc, qd, qe, Di, Dj, Dk, kc, Dl, Dm, Dn, g, h int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, Do, Dp, Dq, Dr, Ds, Dt, ae int32
	var Du, Dv, Dw int32
	var qf, hi, qg, qh int64
	_ = BJ
	X = 0
	qi = m.G1
	if qi == 2 {
		goto M
	}
	K = l0
	cX = l1
	cY = l2
	W = l3
	kd = X
	ke = X
	aZ = X
	cZ = X
	c0 = X
	kf = X
	aR = X
	Q = X
	aJ = X
	aA = X
	af = X
	a6 = X
	Y = X
	Z = X
	aS = X
	aK = X
	R = X
	S = X
	T = X
	U = X
	V = X
	I = X
N:
	qN = m.G1
	if qN == 2 {
		goto O
	}
	f = X
P:
	qU = m.G1
	if qU == 0 {
		goto Q
	}
	eA = cX
	hj = kd
	bt = ke
	c = kf
R:
	qV = m.G1
	if qV == 0 {
		goto S
	}
	hl = eA
T:
	qW = m.G1
	kk = 0
	if base.B2i32(qW == kk)|base.B2i32(f == kk) != 0 {
		goto U
	}
	hm = bt
V:
	qZ = m.G1
	if qZ == 0 {
		goto W
	}
X:
	kl = hl
	ao = hm
Y:
	q0 = m.G1
	if q0 == 0 {
		goto Z
	}
	eB = kl
	bu = hj
aa:
	q1 = m.G1
	if q1 == 0 {
		goto ab
	}
	ho = eB
ac:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(f == 1) != 0 {
		goto ad
	}
	hp = bu
ae:
	q5 = m.G1
	if q5 == 0 {
		goto af
	}
ag:
	kr = ho
	aL = hp
ah:
	q6 = m.G1
	if q6 == 0 {
		goto ai
	}
	eC = kr
	eD = cY
aj:
	q8 = m.G1
	if q8 == 0 {
		goto ak
	}
	eF = eC
	aa = eD
	c2 = cZ
	c3 = c0
al:
	rc = m.G1
	if rc == 0 {
		goto am
	}
	eG = eF
an:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(f == 2) != 0 {
		goto ao
	}
	hq = eG
ap:
	rg = m.G1
	if rg == 0 {
		cz = K
		bQ = hq
		cA = aa
		cB = W
		cC = aL
		cD = ao
		cE = aZ
		cF = c2
		cG = c3
		cH = aR
		cI = Q
		cJ = aJ
		cK = aA
		cL = af
		cM = a6
		cN = Y
		cO = Z
		cP = aS
		cQ = aK
		cR = R
		cS = S
		cT = T
		cU = U
		cV = V
		cW = I
		goto b
	}
	eH = hq
aq:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(f == 3) != 0 {
		goto ar
	}
	ap = c2
as:
	rk = m.G1
	if rk == 0 {
		goto at
	}
	aB = c3
au:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(f == 4) != 0 {
		goto av
	}
	d = a6
aw:
	rp = m.G1
	if rp != 0 {
		goto ax
	}
	bR = d
ay:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
	hr = aZ
aA:
	rt = m.G1
	ru = m.G1
	if ru != 0 {
		goto aB
	}
	eI = base.B2i32(bR == hr)
aC:
	if eI != 0 {
		goto aD
	}
	ku = 1
aE:
	if ku != 0 {
		goto aF
	}
	P = bR
aG:
	ry = m.G1
	if ry == 0 {
		goto aH
	}
	bv = aL
	c4 = ao
	bS = eI
	eK = aR
	bT = aS
aI:
	rB = m.G1
	if rB == 0 {
		goto aJ
	}
	eL = eK
aK:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(f == 7) != 0 {
		goto aL
	}
	eM = eL
aM:
	rF = m.G1
	if rF == 0 {
		goto aN
	}
	kz = bv
	kA = c4
	kB = eM
	kC = bT
aO:
	eN = kz
	eO = kA
	aM = kB
	e = kC
g:
	rH = m.G1
	if rH == 0 {
		goto aP
	}
	hw = eN
	hx = eO
	hy = bS
	ag = aJ
	ak = aK
aQ:
	rL = m.G1
	if rL == 0 {
		goto aR
	}
	eQ = hw
	hA = hx
	eR = hy
	eS = aA
aS:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(f == 8) != 0 {
		goto aT
	}
	eT = hA
aU:
	rP = m.G1
	rQ = m.G1
	if rQ != 0 {
		goto aV
	}
	eU = base.B2i32(eT == -1)
aW:
	if eU != 0 {
		goto aX
	}
	kJ = 1
aY:
	if kJ != 0 {
		goto aZ
	}
	lb = eU
	e4 = eT
	e5 = eR
	da = eS
a0:
	lc = lb
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = m.G1
	if s6 != 0 {
		goto a2
	}
	e6 = c + 56
a3:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(f == 13) != 0 {
		goto a4
	}
	e7 = e6
a5:
	ta = m.G1
	if ta == 0 {
		goto a6
	}
	le = e7
a7:
	tb = m.G1
	if tb == 0 {
		goto a8
	}
	a8 = le
	e8 = aB
a9:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(f == 14) != 0 {
		goto ba
	}
	db = af
bb:
	tg = m.G1
	if tg == 0 {
		goto bc
	}
	lp = a8
	hJ = e4
	lq = e5
	a0 = e8
	hK = da
	a1 = db
bd:
	tm = m.G1
	if tm == 0 {
		goto be
	}
	e9 = lp
	fa = lq
bf:
	tn = m.G1
	if base.B2i32(tn == 0)|base.B2i32(f == 15) != 0 {
		goto bg
	}
	fb = hJ
bh:
	tq = m.G1
	if tq == 0 {
		goto bi
	}
	lr = fa
	ls = hK
bj:
	lt = e9
	aT = fb
	hM = lr
	ba = ap
	hN = aM
	bk = ls
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tr = m.G1
	if tr != 0 {
		goto bl
	}
	fc = c + 56
bm:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(f == 16) != 0 {
		goto bn
	}
	dd = fc
bo:
	tv = m.G1
	if tv == 0 {
		goto bp
	}
	bW = dd
	fd = hM
	hO = hN
bq:
	ty = m.G1
	if ty == 0 {
		goto br
	}
	fe = fd
	ff = hO
bs:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(f == 17) != 0 {
		goto bt
	}
	fg = bW
bu:
	tC = m.G1
	if tC == 0 {
		goto bv
	}
	bl = fg
	hP = fe
	bX = ff
bw:
	tE = m.G1
	if bk != 0 {
		goto bx
	}
	ly = 1
by:
	if ly != 0 {
		goto bz
	}
	bY = bk
bA:
	ub = m.G1
	if ub != 0 {
		goto bB
	}
	fi = base.B2i32(1073741823 < uint32(aT))
bC:
	uc = m.G1
	if fi|uc == 0 {
		goto bD
	}
	ud = m.G1
	if base.B2i32(ud == 0)|base.B2i32(f == 19) != 0 {
		goto bE
	}
	lR = aT
bF:
	lS = fi
	de = lR
bG:
	uJ = m.G1
	if uJ != 0 {
		goto bH
	}
	df = base.B2i32(1073741823 < uint32(bl))
bI:
	uK = m.G1
	if df|uK != 0 {
		goto bJ
	}
	l7 = 1
	fn = bl<<(uint(l7)%32) | l7
bK:
	vh = m.G1
	if base.B2i32(vh == 0)|base.B2i32(f == 21) != 0 {
		goto bL
	}
	l8 = fn
bM:
	l9 = l8
	hT = de
	ma = df
	fo = ba
	fp = bX
	fq = bY
bN:
	vk = m.G1
	if vk == 0 {
		goto bO
	}
	fr = l9
	fs = ma
bP:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(f == 22) != 0 {
		goto bQ
	}
	dg = hT
bR:
	vo = m.G1
	if vo == 0 {
		goto bS
	}
	mc = fs
bT:
	vp = m.G1
	if vp != 0 {
		goto bU
	}
	md = 0
bV:
	b1 = fr
	bw = dg
	hU = mc
	b2 = fo
	bx = a0
	by = fp
	N = fq
	ft = a1
	O = md
n:
	vq = m.G1
	if vq == 0 {
		goto bW
	}
	hX = hU
	b3 = ag
bX:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(f == 23) != 0 {
		goto bY
	}
bZ:
	wf = m.G1
	if wf == 0 {
		goto b0
	}
	b4 = aa
	fC = W
	fD = hX
	L = ft
	b5 = Y
	J = Z
b1:
	wj = m.G1
	if wj == 0 {
		goto b2
	}
	fE = fC
b3:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(f == 24) != 0 {
		goto b4
	}
	dk = fD
b5:
	w0 = m.G1
	if w0 != 0 {
		goto b6
	}
	fL = base.B2i32(uint32(b4) < uint32(L))
b7:
	w1 = m.G1
	if w1 == 0 {
		goto b8
	}
	mK = fE
	mL = b2
	mM = by
	aC = S
	aD = T
	aE = V
b9:
	aq = K
	ah = P
	bc = b4
	aV = mK
	ih = fL
	dl = bw
	aw = dk
	al = mL
	ii = bx
	ax = mM
	dm = Q
	ai = b3
	ar = b5
	ay = R
	aN = U
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w2 = m.G1
	if base.B2i32(w2 == 0)|base.B2i32(f == 25) != 0 {
		goto cb
	}
	bn = ih
cc:
	w5 = m.G1
	if w5 != 0 {
		goto cd
	}
	fM = base.B2i32(bn <= 0)
ce:
	w6 = m.G1
	if w6 == 0 {
		goto cf
	}
	fN = fM
cg:
	w8 = m.G1
	if base.B2i32(w8 == 0)|base.B2i32(f == 26) != 0 {
		goto ch
	}
	as = fN
ci:
	xb = m.G1
	if xb == 0 {
		goto cj
	}
	fO = dl
	bB = dm
ck:
	xc = m.G1
	if bB != 0 {
		goto cl
	}
	mN = 1
cm:
	if mN != 0 {
		goto cn
	}
	aW = fO
co:
	xg = m.G1
	if xg == 0 {
		goto cp
	}
	aO = bc
	ij = bn
cq:
	xh = m.G1
	if xh == 0 {
		goto cr
	}
	fP = ij
cs:
	xk = m.G1
	if xk|fP != 0 {
		goto ct
	}
	m0 = 1
	fS = as<<(uint(m0)%32) | m0
cu:
	xR = m.G1
	if base.B2i32(xR == 0)|base.B2i32(f == 29) != 0 {
		goto cv
	}
	bo = fS
cw:
	yp = m.G1
	if yp == 0 {
		goto cx
	}
	ir = bB
cy:
	yr = m.G1
	if base.B2i32(yr == 0)|base.B2i32(f == 30) != 0 {
		goto cz
	}
	m9 = bo
cA:
	aX = m9
	fX = ir
h:
	yu = m.G1
	if yu == 0 {
		goto cB
	}
	f0 = as
	f1 = fX
	f2 = ay
cC:
	yx = m.G1
	if base.B2i32(yx == 0)|base.B2i32(f == 31) != 0 {
		goto cD
	}
	is = aW
cE:
	yA = m.G1
	if yA == 0 {
		goto cF
	}
	it = aO
	iu = aX
	iv = is
	iw = f0
	ix = f1
	iy = f2
cG:
	yB = m.G1
	if yB == 0 {
		goto cH
	}
	f3 = aq
	f4 = ah
cI:
	yE = m.G1
	if base.B2i32(yE == 0)|base.B2i32(f == 32) != 0 {
		goto cJ
	}
cK:
	yG = m.G1
	if yG == 0 {
		goto cL
	}
	dn = f3
	do = f4
	dp = it
	dq = iu
	dr = iv
	b7 = iw
	ds = ix
	dt = iy
d:
	yH = m.G1
	if yH == 0 {
		goto cM
	}
	nb = dq
	nc = ax
	nd = dt
cN:
	du = dn
	b8 = do
	bC = dp
	bD = aV
	bE = nb
	a2 = dr
	ne = b7
	dv = nc
	iz = ds
	b9 = nd
cO:
	yI = m.G1
	if yI == 0 {
		goto cP
	}
	f5 = ne
	f6 = iz
	dw = aN
cQ:
	yK = m.G1
	if yK == 0 {
		goto cR
	}
	f7 = aw
	f8 = f6
	iA = ar
cS:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(f == 33) != 0 {
		goto cT
	}
	iB = al
cU:
	yO = m.G1
	if yO != 0 {
		goto cV
	}
	ni = iB + f5
cW:
	ca = ni
	iC = iB
	iD = f8
	iE = iA
cX:
	yP = m.G1
	if yP == 0 {
		goto cY
	}
	f9 = f5
cZ:
	yR = m.G1
	if base.B2i32(yR == 0)|base.B2i32(f == 34) != 0 {
		goto c0
	}
	nj = f9
c1:
	yU = m.G1
	if yU == 0 {
		goto c2
	}
	nr = bD
	ns = bE
	nt = ca
	nu = nj
	nv = ai
c3:
	ga = du
	gb = b8
	cb = bC
	gc = nr
	iJ = ns
	gd = a2
	ge = nt
	gf = iC
	gg = nu
	gh = dv
	gi = iD
	gj = nv
	gk = iE
	gl = b9
	gm = dw
o:
	yY = m.G1
	if yY == 0 {
		goto c4
	}
	nx = iJ
c5:
	aF = ga
	cc = gb
	ny = cb
	cd = gc
	nz = nx
	iK = gd
	bd = ge
	bp = gf
	iL = gg
	iM = gh
	ce = gi
	cf = gj
	cg = gk
	ch = gl
	ci = aC
	cj = aD
	ck = gm
	cl = aE
c6:
	yZ = m.G1
	if yZ == 0 {
		goto c7
	}
	cm = ny
	gn = nz
c8:
	y0 = m.G1
	if y0 == 0 {
		goto c9
	}
	gp = gn
	gq = iK
	gr = iL
	gs = iM
da:
	y3 = m.G1
	if y3 == 0 {
		goto db
	}
	gt = cm
	gu = gs
dc:
	y4 = m.G1
	if gu != 0 {
		goto dd
	}
	nD = 1
de:
	if nD != 0 {
		goto df
	}
	gv = gt
dg:
	y8 = m.G1
	if y8 == 0 {
		goto dh
	}
	nI = gv
	nJ = gq
di:
	nK = nI
	iO = nJ
	nL = gu
dj:
	zc = m.G1
	if zc == 0 {
		goto dk
	}
	nM = nK
dl:
	dx = nM
	dy = gp
	dz = iO
	dA = gr
	dB = nL
dm:
	zd = m.G1
	if zd == 0 {
		goto dn
	}
	nN = aF
	iP = cc
	iQ = dx
	iR = cd
	iS = dy
	iT = dz
	iU = bd
	gw = bp
	iV = dA
	iW = dB
	iX = ce
	iY = cf
	iZ = cg
	i0 = ch
	i1 = ci
	i2 = cj
	i3 = ck
	i4 = cl
do:
	zf = m.G1
	if zf == 0 {
		goto dp
	}
	gx = nN
	gy = iP
dq:
	zi = m.G1
	if base.B2i32(zi == 0)|base.B2i32(f == 36) != 0 {
		goto dr
	}
ds:
	zk = m.G1
	if zk == 0 {
		goto dt
	}
	ac = gx
	ad = gy
	be = iQ
	i5 = iR
	aj = iS
	dC = iT
	dD = iU
	bF = gw
	cn = iV
	bG = iW
	co = iX
	bH = iY
	bf = iZ
	bI = i0
	bJ = i1
	bK = i2
	bL = i3
	bM = i4
du:
	zl = m.G1
	if zl == 0 {
		goto dv
	}
	gF = i5
	dE = bf
dw:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(f == 37) != 0 {
		goto dx
	}
	dF = dD
dy:
	z3 = m.G1
	if z3 != 0 {
		goto dz
	}
	gM = base.B2i32(uint32(be) < uint32(L))
dA:
	z4 = m.G1
	if z4 == 0 {
		goto dB
	}
	oi = gF
	oj = co
	an = bK
	aG = bL
	aH = bM
dC:
	am = be
	aY = oi
	dG = dC
	aP = dF
	gN = gM
	dH = cn
	cq = bG
	az = oj
	at = bH
	aI = dE
	jm = bI
	a3 = bJ
	a4 = I
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z5 = m.G1
	if base.B2i32(z5 == 0)|base.B2i32(f == 38) != 0 {
		goto dE
	}
	au = jm
dF:
	z8 = m.G1
	if z8 == 0 {
		goto dG
	}
	gO = gN
dH:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(f == 39) != 0 {
		goto dI
	}
	av = dG
dJ:
	Ad = m.G1
	if Ad == 0 {
		goto dK
	}
	gP = gO
	gQ = dH
dL:
	Ae = m.G1
	if gP != 0 {
		goto dM
	}
	ok = 1
dN:
	if ok != 0 {
		goto dO
	}
	bh = gQ
dP:
	Ai = m.G1
	if Ai != 0 {
		goto dQ
	}
	jn = base.B2i32(255 < uint32(av))
dR:
	Aj = m.G1
	if Aj == 0 {
		goto dS
	}
	gR = jn
	gS = cq
dT:
	Al = m.G1
	if Al|gR != 0 {
		goto dU
	}
	oy = 1
	gV = av<<(uint(oy)%32) | oy
dV:
	AS = m.G1
	if base.B2i32(AS == 0)|base.B2i32(f == 42) != 0 {
		goto dW
	}
	bq = gV
dX:
	Bq = m.G1
	if Bq == 0 {
		goto dY
	}
	ju = gS
dZ:
	Bs = m.G1
	if base.B2i32(Bs == 0)|base.B2i32(f == 43) != 0 {
		goto d0
	}
	oI = bq
d1:
	dI = ju
	a5 = oI
e:
	Bv = m.G1
	if Bv == 0 {
		goto d2
	}
	jv = aY
	jw = dI
	jx = a3
d3:
	Bw = m.G1
	if base.B2i32(Bw == 0)|base.B2i32(f == 44) != 0 {
		goto d4
	}
	oK = bh
d5:
	Bz = m.G1
	if Bz != 0 {
		goto d6
	}
	oL = a5
	oM = 1
d7:
	bi = jv
	a9 = oL
	dJ = a5
	aQ = oK
	dK = jx
	br = oM
i:
	BA = m.G1
	if BA == 0 {
		goto d8
	}
	g0 = dJ
	g1 = dK
	cs = a4
d9:
	BB = m.G1
	if BB == 0 {
		goto ea
	}
	g2 = aP
	jy = aI
	g3 = g1
eb:
	BC = m.G1
	if base.B2i32(BC == 0)|base.B2i32(f == 45) != 0 {
		goto ec
	}
	jz = az
ed:
	BF = m.G1
	if BF != 0 {
		goto ee
	}
	oQ = g0 + jz
ef:
	ct = oQ
	g4 = jz
	g5 = jy
	g6 = g3
eg:
	BG = m.G1
	if BG == 0 {
		goto eh
	}
	g7 = g0
ei:
	BI = m.G1
	if base.B2i32(BI == 0)|base.B2i32(f == 46) != 0 {
		goto ej
	}
ek:
	BL = m.G1
	if BL == 0 {
		goto el
	}
	o0 = am
	o1 = bi
	o2 = ct
	o3 = g7
	o4 = br
	o5 = at
em:
	cu = o0
	dL = o1
	dM = a9
	bs = o2
	dN = o3
	dO = aQ
	dP = o4
	bO = g4
	dQ = o5
	dR = g5
	dS = au
	dT = g6
	dU = an
	dV = aG
	dW = aH
	dX = cs
en:
	BO = m.G1
	BP = m.G1
	if BP != 0 {
		goto eo
	}
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	o6 = base.B2i32(BQ&32 == 0)
ep:
	if o6 != 0 {
		goto eq
	}
	o7 = 1
er:
	if o7 != 0 {
		goto es
	}
et:
	Ct = m.G1
	if Ct == 0 {
		goto eu
	}
ev:
	hb = ac
	pl = ad
	pm = cu
	pn = dL
	po = aj
	pp = dM
	pq = bs
	pr = dN
	ps = dO
	pt = dP
	pu = bO
	pv = dQ
	pw = dR
	px = dS
	py = dT
	pz = dU
	pA = dV
	pB = dW
	pC = dX
ew:
	Cv = m.G1
	if Cv == 0 {
		goto ex
	}
ey:
	cw = hb
	dY = pl
	dZ = pm
	d0 = pn
	d1 = po
	d2 = pp
	d3 = pq
	d4 = pr
	d5 = ps
	d6 = pt
	d7 = pu
	d8 = pv
	cx = pw
	d9 = px
	ea = py
	eb = pz
	ec = pA
	ed = pB
	ee = pC
f:
	Cx = m.G1
	if Cx == 0 {
		goto ez
	}
eA:
	bj = cw
	ef = dY
	eg = dZ
	cy = d0
	eh = d1
	ei = d2
	ej = d3
	ek = d4
	el = d5
	em = d6
	en = d7
	bP = d8
	eo = L
	ep = cx
	eq = d9
	er = ea
	es = eb
	et = ec
	eu = ed
	ev = ee
p:
	Cy = m.G1
	if Cy == 0 {
		goto eB
	}
eC:
	CA = m.G1
	if base.B2i32(CA == 0)|base.B2i32(f == 48) != 0 {
		goto eD
	}
	pN = ef
eE:
	Da = m.G1
	if Da != 0 {
		goto eF
	}
	pO = bj
eG:
	cz = bj
	bQ = pO
	cA = eg
	cB = cy
	cC = eh
	cD = ei
	cE = ej
	cF = ek
	cG = el
	cH = em
	cI = en
	cJ = bP
	cK = N
	cL = eo
	cM = d
	cN = ep
	cO = J
	cP = e
	cQ = O
	cR = eq
	cS = er
	cT = es
	cU = et
	cV = eu
	cW = ev
b:
	Db = m.G1
	if Db == 0 {
		goto eH
	}
	pP = cz
	pQ = bQ
	jO = cA
	jP = cB
	jQ = cC
	jR = cD
	jS = cE
	jT = cF
	jU = f
	jV = cG
	ey = c
	jW = cH
	hd = cI
	jX = cJ
	jY = cK
	jZ = cL
	he = cM
	j0 = cN
	j1 = cO
	j2 = cP
	j3 = cQ
	j4 = cR
	j5 = cS
	j6 = cT
	j7 = cU
	j8 = cV
	j9 = cW
eI:
	Dc = m.G1
	if Dc == 0 {
		goto eJ
	}
	hf = pP
	hg = pQ
eK:
	Df = m.G1
	if base.B2i32(Df == 0)|base.B2i32(jU == 49) != 0 {
		goto eL
	}
eM:
	Dh = m.G1
	if Dh == 0 {
		goto eN
	}
	pR = hf
	ka = hg
	pS = jO
	pT = jP
	pU = jQ
	pV = jR
	pW = jS
	pX = jT
	pY = jU
	pZ = jV
	hh = ey
	p0 = jW
	kb = hd
	p1 = jX
	p2 = jY
	p3 = jZ
	p4 = he
	p5 = j0
	p6 = j1
	p7 = j2
	p8 = j3
	p9 = j4
	qa = j5
	qb = j6
	qc = j7
	qd = j8
	qe = j9
eO:
	Di = m.G1
	if Di == 0 {
		goto eP
	}
	kc = pR
eQ:
	Dl = m.G1
	if base.B2i32(Dl == 0)|base.B2i32(pY == 50) != 0 {
		goto eR
	}
eS:
	Dn = m.G1
	if Dn == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 104
	qm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(qm)))
	qn = *(*int32)(unsafe.Add(a, uint32(ab)))
	qo = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	qq = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	qr = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	qs = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	qt = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	qu = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	qv = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	qw = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	qx = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	qy = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	qz = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	qA = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	qB = *(*int32)(unsafe.Add(a, uint32(ab)+60))
	qC = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	qD = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	qE = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	qF = *(*int32)(unsafe.Add(a, uint32(ab)+76))
	qG = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	qH = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	qI = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	qJ = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	qK = *(*int32)(unsafe.Add(a, uint32(ab)+96))
	qL = *(*int32)(unsafe.Add(a, uint32(ab)+100))
	qM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	K = qn
	cX = qM
	cY = qo
	W = qp
	kd = qq
	ke = qr
	aZ = qs
	cZ = qt
	c0 = qv
	kf = qu
	aR = qw
	Q = qx
	aJ = qy
	aA = qD
	af = qC
	a6 = qB
	Y = qz
	Z = qA
	aS = qE
	aK = qF
	R = qH
	S = qG
	T = qI
	U = qJ
	V = qK
	I = qL
	goto N
a:
	Do = m.G2
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = H
	Dq = m.G2
	Dr = m.G2
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(Dq))) = Ds + 4
	Dt = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(ae)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(ae)+100)) = G
	Du = m.G2
	Dv = m.G2
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)))
	*(*int32)(unsafe.Add(a, uint32(Du))) = Dw + 104
	m.StepsLeft = b
	return 0
O:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 4
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	f = qT
	goto P
Q:
	kg = m.G0
	ez = kg - 1136
	m.G0 = ez
	*(*int32)(unsafe.Add(a, uint32(ez)+1132)) = cX
	*(*int32)(unsafe.Add(a, uint32(ez)+1128)) = cY
	eA = base.B2i32(cX == 0)
	hj = kg
	bt = cX
	c = ez
	goto R
S:
	if eA != 0 {
		hk = eA
		goto q
	}
	kh = bt & 3
	if kh != 0 {
		hk = kh
		goto q
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bt)))
	kj = base.B2i32(ki&31 == 5)
	if ki&31 == 5 {
		kl = kj
		ao = bt
		goto Y
	}
	hk = kj
q:
	hl = hk
	goto T
U:
	m.StepsLeft = b - 1
	qX = Fn5985(m, bt, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		g = K
		h = hl
		i = cY
		j = W
		k = hj
		l = bt
		n = aZ
		o = cZ
		p = c0
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = a6
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 0
		goto a
	}
	hm = qX
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = hm
	goto X
Z:
	km = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	eB = base.B2i32(km == 0)
	bu = km
	goto aa
ab:
	if eB != 0 {
		hn = eB
		goto r
	}
	kn = bu & 3
	if kn != 0 {
		hn = kn
		goto r
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bu)))
	kp = base.B2i32(ko&31 == 5)
	if ko&31 == 5 {
		kr = kp
		aL = bu
		goto ah
	}
	hn = kp
r:
	ho = hn
	goto ac
ad:
	m.StepsLeft = b - 1
	q3 = Fn5985(m, bu, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	kq = 1
	q4 = m.G1
	if q4 == kq {
		g = K
		h = ho
		i = cY
		j = W
		k = bu
		l = ao
		n = aZ
		o = cZ
		p = c0
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = a6
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = kq
		goto a
	}
	hp = q3
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = hp
	goto ag
ai:
	q7 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	eC = 2
	eD = base.B2i32(q7 == 0)
	goto aj
ak:
	if eD != 0 {
		cz = K
		bQ = eC
		cA = eD
		cB = W
		cC = aL
		cD = ao
		cE = aZ
		cF = cZ
		cG = c0
		cH = aR
		cI = Q
		cJ = aJ
		cK = aA
		cL = af
		cM = a6
		cN = Y
		cO = Z
		cP = aS
		cQ = aK
		cR = R
		cS = S
		cT = T
		cU = U
		cV = V
		cW = I
		goto b
	}
	eE = K + 16
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if q9&32 != 0 {
		goto eU
	}
	c1 = eE
eV:
	ks = base.B2i32(c1 == 0)
	if c1 == 0 {
		cz = K
		bQ = eC
		cA = eE
		cB = W
		cC = aL
		cD = ao
		cE = aZ
		cF = ks
		cG = c1
		cH = aR
		cI = Q
		cJ = aJ
		cK = aA
		cL = af
		cM = a6
		cN = Y
		cO = Z
		cP = aS
		cQ = aK
		cR = R
		cS = S
		cT = T
		cU = U
		cV = V
		cW = I
		goto b
	}
	rb = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	eF = rb
	aa = eE
	c2 = ks
	c3 = c1
	goto al
eU:
	ra = *(*int32)(unsafe.Add(a, uint32(eE)))
	c1 = ra
	goto eV
am:
	if eF != 0 {
		eH = eF
		goto aq
	}
	eG = c + 1132
	goto an
ao:
	kt = 1
	m.StepsLeft = b - 1
	re = Fn7675(m, kt, eG, K)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == kt {
		g = K
		h = eG
		i = aa
		j = W
		k = aL
		l = ao
		n = aZ
		o = c2
		p = c3
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = a6
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 2
		goto a
	}
	hq = re
	goto ap
ar:
	m.StepsLeft = b - 1
	ri = Fn7492(m, K)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		g = K
		h = eH
		i = aa
		j = W
		k = aL
		l = ao
		n = aZ
		o = c2
		p = c3
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = a6
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 3
		goto a
	}
	ap = ri
	goto as
at:
	rl = *(*int32)(unsafe.Add(a, uint32(K)))
	aB = rl
	goto au
av:
	m.StepsLeft = b - 1
	rn = Fn3496(m, K, ao)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		g = K
		h = eH
		i = aa
		j = W
		k = aL
		l = ao
		n = aZ
		o = ap
		p = aB
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = a6
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 4
		goto a
	}
	d = rn
	goto aw
ax:
	bR = eH
	goto ay
az:
	m.StepsLeft = b - 1
	rr = Fn3496(m, K, aL)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		g = K
		h = bR
		i = aa
		j = W
		k = aL
		l = ao
		n = aZ
		o = ap
		p = aB
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = d
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 5
		goto a
	}
	hr = rr
	goto aA
aB:
	eI = hr
	goto aC
aD:
	ku = rt
	goto aE
aF:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(f == 6) != 0 {
		goto eW
	}
	kv = bR
eX:
	P = kv
	goto aG
eW:
	m.StepsLeft = b - 1
	rw = Fn3496(m, ao, aL)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		g = K
		h = bR
		i = aa
		j = W
		k = aL
		l = ao
		n = eI
		o = ap
		p = aB
		q = c
		r = aR
		s = Q
		t = aJ
		u = aA
		v = af
		w = d
		x = Y
		y = Z
		z = aS
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 6
		goto a
	}
	kv = rw
	goto eX
aH:
	kw = ao + 16
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if rz&32 != 0 {
		goto eY
	}
	eJ = kw
eZ:
	hs = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eJ
	kx = eJ + hs
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = kx
	bv = eJ
	c4 = hs
	bS = kx
	eK = base.B2i32(hs < 2)
	bT = 1
	goto aI
eY:
	rA = *(*int32)(unsafe.Add(a, uint32(kw)))
	eJ = rA
	goto eZ
aJ:
	if eK != 0 {
		eN = bv
		eO = c4
		aM = eK
		e = bT
		goto g
	}
	eL = c + 52
	goto aK
aL:
	m.StepsLeft = b - 1
	rD = Fn3504(m, bv, bS, eL, P)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = bv
		l = c4
		n = bS
		o = ap
		p = aB
		q = c
		r = eL
		s = Q
		t = aJ
		u = aA
		v = af
		w = d
		x = Y
		y = Z
		z = bT
		A = aK
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 7
		goto a
	}
	eM = rD
	goto aM
aN:
	rG = base.B2i32(eM != 94)
	if eM != 94 {
		eN = bv
		eO = c4
		aM = rG
		e = bT
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)+52))
	c5 = ht + bv
	ky = base.B2i32(uint32(bS) <= uint32(c5))
	if uint32(bS) <= uint32(c5) {
		eN = ky
		eO = c5
		aM = ht
		e = bT
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c5
	kz = ky
	kA = c5
	kB = ht
	kC = 0
	goto aO
aP:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	kD = hu + 16
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+1)))
	kE = 0
	kF = base.B2i32(rI&32 == kE)
	if kF == kE {
		goto e0
	}
	eP = kD
e1:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hv
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hv
	qf = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = qf
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = qf
	rK = *(*int32)(unsafe.Add(a, uint32(hu+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eP
	kG = rK + eP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = kG
	hw = kG
	hx = eP
	hy = kF
	ag = aB & 3145728
	ak = hv
	goto aQ
e0:
	rJ = *(*int32)(unsafe.Add(a, uint32(kD)))
	eP = rJ
	goto e1
aR:
	if e != 0 {
		lp = hw
		hJ = hx
		lq = hy
		a0 = aB
		hK = aA
		a1 = af
		goto bd
	}
	hz = -1024
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = c + 96 + hz
	hi = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c6+1048))) = hi
	*(*int64)(unsafe.Add(a, uint32(c6+1040))) = hi
	*(*int64)(unsafe.Add(a, uint32(c6+1032))) = hi
	kH = c6 + 1024
	*(*int64)(unsafe.Add(a, uint32(kH))) = hi
	kI = hz + 32
	if kI != 0 {
		hz = kI
		goto e2
	}
	eQ = c + 76
	hA = c6
	eR = kH
	eS = 0
	goto aS
aT:
	m.StepsLeft = b - 1
	rN = Fn7757(m, eQ, P)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = eQ
		l = hA
		n = eR
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = eS
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 8
		goto a
	}
	eT = rN
	goto aU
aV:
	eU = eQ
	goto aW
aX:
	kJ = rP
	goto aY
aZ:
	kK = eU
	a7 = eT
	c7 = eR
	bU = eS
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = m.G1
	if rR != 0 {
		goto e4
	}
	eV = base.B2i32(255 < uint32(a7))
e5:
	rS = m.G1
	if eV|rS == 0 {
		goto e6
	}
	rT = m.G1
	if bU != 0 {
		goto e7
	}
	kN = 1
e8:
	if kN != 0 {
		goto e9
	}
	c8 = bU
fa:
	sq = m.G1
	if sq != 0 {
		goto fb
	}
	eX = base.B2i32(1073741823 < uint32(a7))
fc:
	sr = m.G1
	if eX|sr == 0 {
		goto fd
	}
	ss = m.G1
	if base.B2i32(ss == 0)|base.B2i32(f == 10) != 0 {
		goto fe
	}
	k6 = a7
ff:
	hD = eX
	e0 = k6
fg:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(f == 11) != 0 {
		goto fh
	}
	k7 = hD
fi:
	k8 = k7
	hE = e0
	e1 = c7
	e2 = c8
fj:
	s1 = m.G1
	if s1 != 0 {
		goto fk
	}
	e3 = c + 76
fl:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(f == 12) != 0 {
		goto fm
	}
	c9 = hE
fn:
	s5 = m.G1
	if s5 == 0 {
		goto fo
	}
	la = e3
fp:
	lb = la
	e4 = c9
	e5 = e1
	da = e2
	goto a0
e4:
	eV = kK
	goto e5
e6:
	kL = a7 << 2
	kM = kL + (c + 96)
	*(*int32)(unsafe.Add(a, uint32(kM))) = -1
	k8 = kM
	hE = a7
	e1 = kL
	e2 = bU
	goto fj
e7:
	kN = rT
	goto e8
e9:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(f == 9) != 0 {
		goto fq
	}
	kU = bU
fr:
	c8 = kU
	goto fa
fq:
	kO = 0
	rV = m.G1
	if rV == 2 {
		goto fs
	}
	kP = kO
ft:
	r2 = m.G1
	if r2 == 2 {
		goto fu
	}
	kQ = kO
fv:
	r9 = m.G1
	if r9 == 0 {
		goto fw
	}
	eW = kP
fx:
	sb = m.G1
	kR = 0
	if base.B2i32(sb == kR)|base.B2i32(kQ == kR) != 0 {
		goto fy
	}
	hB = eW
fz:
	se = m.G1
	if se == 0 {
		goto fA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	sp = m.G1
	if sp == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = eV
		l = a7
		n = c7
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = bU
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 9
		goto a
	}
	kU = kT
	goto fr
fs:
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY - 4
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	kP = r1
	goto ft
fB:
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = 0
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	kS = 4
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + kS
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = eW
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so + kS
	kT = 0
	goto s
fu:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 4
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	kQ = r8
	goto fv
fw:
	sa = *(*int32)(unsafe.Add(a, _consts[14]))
	eW = sa
	goto fx
fy:
	m.StepsLeft = b - 1
	sc = Fn4357(m, eW, 8, 40)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		goto fB
	}
	hB = sc
	goto fz
fA:
	*(*int64)(unsafe.Add(a, uint32(hB+12))) = 2
	kT = hB
	goto s
fb:
	eX = eV
	goto fc
fd:
	kV = 1
	kW = a7 << (uint(kV) % 32)
	hD = kW
	e0 = kW | kV
	goto fg
fe:
	kX = 0
	st = m.G1
	if st == 2 {
		goto fC
	}
	eY = a7
	kZ = kX
fD:
	sA = m.G1
	if sA == 2 {
		goto fE
	}
	k0 = kX
fF:
	sH = m.G1
	if sH == 0 {
		goto fG
	}
	eZ = kZ
fH:
	sJ = m.G1
	k1 = 0
	if base.B2i32(sJ == k1)|base.B2i32(k0 == k1) != 0 {
		goto fI
	}
	bV = eZ
fJ:
	sM = m.G1
	if sM == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	sX = m.G1
	if sX == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = eX
		l = a7
		n = c7
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = c8
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 10
		goto a
	}
	k6 = k5
	goto ff
fC:
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw - 8
	sx = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(sx)))
	sy = *(*int32)(unsafe.Add(a, uint32(kY)))
	sz = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	eY = sy
	kZ = sz
	goto fD
fL:
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = 0
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS + 4
	sT = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = eY
	*(*int32)(unsafe.Add(a, uint32(k4)+4)) = eZ
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 8
	k5 = 0
	goto t
fE:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 4
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	k0 = sG
	goto fF
fG:
	sI = *(*int32)(unsafe.Add(a, _consts[47]))
	eZ = sI
	goto fH
fI:
	hC = 1
	m.StepsLeft = b - 1
	sK = Fn3147(m, eZ, hC, hC)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == hC {
		goto fL
	}
	bV = sK
	goto fJ
fK:
	k2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if k2&16384 != 0 {
		goto fM
	}
	sN = *(*int32)(unsafe.Add(a, uint32(bV+16)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = eY
	k3 = 1
fN:
	*(*int32)(unsafe.Add(a, uint32(bV+12))) = k3
	k5 = bV
	goto t
fM:
	*(*int32)(unsafe.Add(a, uint32(bV))) = k2&-16744449 | 32768
	k3 = eY
	goto fN
fh:
	m.StepsLeft = b - 1
	sZ = Fn4667(m, c8, e0, 6)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = hD
		l = e0
		n = c7
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = c8
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 11
		goto a
	}
	k7 = sZ
	goto fi
fk:
	e3 = k8
	goto fl
fm:
	m.StepsLeft = b - 1
	s3 = Fn7757(m, e3, P)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = e3
		l = hE
		n = e1
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = e2
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 12
		goto a
	}
	c9 = s3
	goto fn
fo:
	k9 = base.B2i32(c9 != -1)
	if c9 != -1 {
		kK = k9
		a7 = c9
		c7 = e1
		bU = e2
		goto e3
	}
	la = k9
	goto fp
a2:
	e6 = lc
	goto a3
a4:
	m.StepsLeft = b - 1
	s8 = Fn7757(m, e6, P)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = e6
		l = e4
		n = e5
		o = ap
		p = aB
		q = c
		r = aM
		s = Q
		t = ag
		u = da
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 13
		goto a
	}
	e7 = s8
	goto a5
a6:
	ld = base.B2i32(e7 != -1)
	if e7 != -1 {
		lc = ld
		goto a1
	}
	le = ld
	goto a7
a8:
	tc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a8 = tc
	e8 = 0
	goto a9
ba:
	m.StepsLeft = b - 1
	te = Fn3506(m, a8, P)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = a8
		l = e4
		n = e5
		o = ap
		p = e8
		q = c
		r = aM
		s = Q
		t = ag
		u = da
		v = af
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 14
		goto a
	}
	db = te
	goto bb
bc:
	hF = e8
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = -1
	dc = hF + (c + 96)
	th = *(*int32)(unsafe.Add(a, uint32(dc)))
	if th == lf {
		goto fP
	}
	lg = a8
fQ:
	*(*int32)(unsafe.Add(a, uint32(dc))) = lg
	lh = -1
	li = dc + 4
	ti = *(*int32)(unsafe.Add(a, uint32(li)))
	if ti == lh {
		goto fR
	}
	lj = a8
fS:
	*(*int32)(unsafe.Add(a, uint32(li))) = lj
	lk = -1
	ll = dc + 8
	tj = *(*int32)(unsafe.Add(a, uint32(ll)))
	if tj == lk {
		goto fT
	}
	hG = a8
fU:
	*(*int32)(unsafe.Add(a, uint32(ll))) = hG
	lm = -1
	hH = dc + 12
	tk = *(*int32)(unsafe.Add(a, uint32(hH)))
	if tk == lm {
		goto fV
	}
	ln = a8
fW:
	*(*int32)(unsafe.Add(a, uint32(hH))) = ln
	hI = hF + 16
	if hI != 1024 {
		hF = hI
		goto fO
	}
	tl = base.B2i32(db == 1)
	if db == 1 {
		goto fX
	}
	lo = 0
fY:
	b1 = a8
	bw = hH
	hU = tl
	b2 = lo
	bx = hI
	by = hG
	N = da
	ft = db
	O = a8
	goto n
fP:
	lg = lf
	goto fQ
fR:
	lj = lh
	goto fS
fT:
	hG = lk
	goto fU
fV:
	ln = lm
	goto fW
fX:
	lo = ap
	goto fY
be:
	base.MemoryFill(m, c+96, int32(255), int32(1024))
	e9 = -1
	fa = c + 76
	goto bf
bg:
	m.StepsLeft = b - 1
	to = Fn7757(m, fa, P)
	a = m.M
	b = m.StepsLeft
	tp = m.G1
	if tp == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = e9
		l = hJ
		n = fa
		o = ap
		p = a0
		q = c
		r = aM
		s = Q
		t = ag
		u = hK
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 15
		goto a
	}
	fb = to
	goto bh
bi:
	hL = base.B2i32(fb != -1)
	if hL != 0 {
		lr = hL
		ls = 0
		goto bj
	}
	b1 = e9
	bw = fb
	hU = hL
	b2 = ap
	bx = a0
	by = aM
	N = 0
	ft = a1
	O = ak
	goto n
bl:
	fc = lt
	goto bm
bn:
	m.StepsLeft = b - 1
	tt = Fn7757(m, fc, P)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = fc
		l = aT
		n = hM
		o = ba
		p = a0
		q = c
		r = hN
		s = Q
		t = ag
		u = bk
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 16
		goto a
	}
	dd = tt
	goto bo
bp:
	tw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	tx = base.B2i32(dd == -1)
	if dd == -1 {
		goto fZ
	}
	lu = dd
f0:
	bW = lu
	fd = base.B2i32(255 < uint32(aT))
	hO = tx
	goto bq
fZ:
	lu = tw
	goto f0
br:
	if fd != 0 {
		bl = bW
		hP = fd
		bX = hO
		goto bw
	}
	lv = aT << 2
	lw = lv + (c + 96)
	*(*int32)(unsafe.Add(a, uint32(lw))) = bW
	fe = lw
	ff = lv
	goto bs
bt:
	m.StepsLeft = b - 1
	tA = Fn3506(m, bW, P)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = bW
		l = aT
		n = fe
		o = ba
		p = a0
		q = c
		r = ff
		s = Q
		t = ag
		u = bk
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 17
		goto a
	}
	fg = tA
	goto bu
bv:
	tD = base.B2i32(fg == 1)
	if fg == 1 {
		goto f1
	}
	lx = 0
f2:
	l9 = tD
	hT = aT
	ma = fe
	fo = lx
	fp = ff
	fq = bk
	goto bN
f1:
	lx = ba
	goto f2
bx:
	ly = tE
	goto by
bz:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(f == 18) != 0 {
		goto f3
	}
	lF = bk
f4:
	bY = lF
	goto bA
f3:
	lz = 0
	tG = m.G1
	if tG == 2 {
		goto f5
	}
	lA = lz
f6:
	tN = m.G1
	if tN == 2 {
		goto f7
	}
	lB = lz
f8:
	tU = m.G1
	if tU == 0 {
		goto f9
	}
	fh = lA
ga:
	tW = m.G1
	lC = 0
	if base.B2i32(tW == lC)|base.B2i32(lB == lC) != 0 {
		goto gb
	}
	hQ = fh
gc:
	tZ = m.G1
	if tZ == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ua = m.G1
	if ua == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = bl
		l = aT
		n = hP
		o = ba
		p = a0
		q = c
		r = bX
		s = Q
		t = ag
		u = bk
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 18
		goto a
	}
	lF = lE
	goto f4
f5:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 4
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	lA = tM
	goto f6
ge:
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = 0
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	lD = 4
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + lD
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = fh
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + lD
	lE = 0
	goto u
f7:
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ - 4
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	lB = tT
	goto f8
f9:
	tV = *(*int32)(unsafe.Add(a, _consts[14]))
	fh = tV
	goto ga
gb:
	m.StepsLeft = b - 1
	tX = Fn4357(m, fh, 8, 40)
	a = m.M
	b = m.StepsLeft
	tY = m.G1
	if tY == 1 {
		goto ge
	}
	hQ = tX
	goto gc
gd:
	*(*int64)(unsafe.Add(a, uint32(hQ+12))) = 2
	lE = hQ
	goto u
bB:
	fi = hP
	goto bC
bD:
	lG = 1
	lH = aT << (uint(lG) % 32)
	lS = lH
	de = lH | lG
	goto bG
bE:
	lI = 0
	ue = m.G1
	if ue == 2 {
		goto gf
	}
	fj = aT
	lK = lI
gg:
	ul = m.G1
	if ul == 2 {
		goto gh
	}
	lL = lI
gi:
	us = m.G1
	if us == 0 {
		goto gj
	}
	fk = lK
gk:
	uu = m.G1
	lM = 0
	if base.B2i32(uu == lM)|base.B2i32(lL == lM) != 0 {
		goto gl
	}
	bZ = fk
gm:
	ux = m.G1
	if ux == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	uI = m.G1
	if uI == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = bl
		l = aT
		n = fi
		o = ba
		p = a0
		q = c
		r = bX
		s = Q
		t = ag
		u = bY
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 19
		goto a
	}
	lR = lQ
	goto bF
gf:
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh - 8
	ui = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(ui)))
	uj = *(*int32)(unsafe.Add(a, uint32(lJ)))
	uk = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	fj = uj
	lK = uk
	goto gg
gp:
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = 0
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD + 4
	uE = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = fj
	*(*int32)(unsafe.Add(a, uint32(lP)+4)) = fk
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH + 8
	lQ = 0
	goto v
gh:
	um = m.G2
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(um))) = uo - 4
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	lL = ur
	goto gi
gj:
	ut = *(*int32)(unsafe.Add(a, _consts[47]))
	fk = ut
	goto gk
gl:
	hR = 1
	m.StepsLeft = b - 1
	uv = Fn3147(m, fk, hR, hR)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == hR {
		goto gp
	}
	bZ = uv
	goto gm
gn:
	lN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if lN&16384 != 0 {
		goto gq
	}
	uy = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = fj
	lO = 1
gr:
	*(*int32)(unsafe.Add(a, uint32(bZ+12))) = lO
	lQ = bZ
	goto v
gq:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lN&-16744449 | 32768
	lO = fj
	goto gr
bH:
	df = lS
	goto bI
bJ:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(f == 20) != 0 {
		goto gs
	}
	l6 = bl
gt:
	fn = l6
	goto bK
gs:
	lT = 0
	uM = m.G1
	if uM == 2 {
		goto gu
	}
	fl = bl
	lV = lT
gv:
	uT = m.G1
	if uT == 2 {
		goto gw
	}
	lW = lT
gx:
	u0 = m.G1
	if u0 == 0 {
		goto gy
	}
	fm = lV
gz:
	u2 = m.G1
	lX = 0
	if base.B2i32(u2 == lX)|base.B2i32(lW == lX) != 0 {
		goto gA
	}
	b0 = fm
gB:
	u5 = m.G1
	if u5 == 0 {
		goto gC
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	vg = m.G1
	if vg == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = bl
		l = de
		n = df
		o = ba
		p = a0
		q = c
		r = bX
		s = Q
		t = ag
		u = bY
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 20
		goto a
	}
	l6 = l5
	goto gt
gu:
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP - 8
	uQ = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uR = *(*int32)(unsafe.Add(a, uint32(lU)))
	uS = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	fl = uR
	lV = uS
	goto gv
gD:
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = 0
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb + 4
	vc = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = fl
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fm
	vd = m.G2
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = vf + 8
	l5 = 0
	goto w
gw:
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW - 4
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	lW = uZ
	goto gx
gy:
	u1 = *(*int32)(unsafe.Add(a, _consts[47]))
	fm = u1
	goto gz
gA:
	hS = 1
	m.StepsLeft = b - 1
	u3 = Fn3147(m, fm, hS, hS)
	a = m.M
	b = m.StepsLeft
	u4 = m.G1
	if u4 == hS {
		goto gD
	}
	b0 = u3
	goto gB
gC:
	lY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if lY&16384 != 0 {
		goto gE
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = fl
	lZ = 1
gF:
	*(*int32)(unsafe.Add(a, uint32(b0+12))) = lZ
	l5 = b0
	goto w
gE:
	*(*int32)(unsafe.Add(a, uint32(b0))) = lY&-16744449 | 32768
	lZ = fl
	goto gF
bL:
	m.StepsLeft = b - 1
	vi = Fn4667(m, bY, de, fn)
	a = m.M
	b = m.StepsLeft
	vj = m.G1
	if vj == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = fn
		l = de
		n = df
		o = ba
		p = a0
		q = c
		r = bX
		s = Q
		t = ag
		u = bY
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 21
		goto a
	}
	l8 = vi
	goto bM
bO:
	fr = -1
	fs = c + 76
	goto bP
bQ:
	m.StepsLeft = b - 1
	vm = Fn7757(m, fs, P)
	a = m.M
	b = m.StepsLeft
	vn = m.G1
	if vn == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = fr
		l = hT
		n = fs
		o = fo
		p = a0
		q = c
		r = fp
		s = Q
		t = ag
		u = fq
		v = a1
		w = d
		x = Y
		y = Z
		z = e
		A = ak
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 22
		goto a
	}
	dg = vm
	goto bR
bS:
	mb = base.B2i32(dg != -1)
	if dg != -1 {
		lt = fr
		aT = dg
		hM = mb
		ba = fo
		hN = fp
		bk = fq
		goto bk
	}
	mc = mb
	goto bT
bU:
	md = ak
	goto bV
bW:
	vr = base.B2i32(ag != 2097152)
	if ag != 2097152 {
		hV = vr
		hW = ag
		goto x
	}
	me = *(*int32)(unsafe.Add(a, uint32(d+12)))
	vs = base.B2i32(me != 1)
	if me != 1 {
		hV = vs
		hW = 2097152
		goto x
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	mf = vt & 1
	if mf != 0 {
		goto gG
	}
	mg = 1048576
gH:
	hV = mf
	hW = mg
x:
	hX = hV
	b3 = hW
	goto bX
gG:
	mg = 2097152
	goto gH
bY:
	dh = 0
	vv = m.G1
	if vv == 2 {
		goto gI
	}
	aU = K
	mh = dh
	mi = dh
	hY = dh
	hZ = dh
gJ:
	vF = m.G1
	if vF == 2 {
		goto gK
	}
	fu = dh
gL:
	vM = m.G1
	if vM == 0 {
		goto gM
	}
	fv = mh
	fw = mi
gN:
	vN = m.G1
	if fw != 0 {
		goto gO
	}
	mk = 1
gP:
	if mk == 0 {
		bz = fv
		goto c
	}
	vO = m.G1
	ml = 0
	if base.B2i32(vO == ml)|base.B2i32(fu == ml) != 0 {
		goto gQ
	}
gR:
	vQ = m.G1
	if vQ == 0 {
		goto gS
	}
	fx = fv
	h0 = fw
	fy = hY
	fz = hZ
gT:
	vS = m.G1
	if vS == 0 {
		goto gU
	}
	fA = fx
	fB = h0
gV:
	vT = m.G1
	if fB != 0 {
		goto gW
	}
	mo = 1
gX:
	if mo != 0 {
		goto gY
	}
	h1 = fA
gZ:
	vX = m.G1
	if vX == 0 {
		goto g0
	}
	ms = h1
	mt = fB
g1:
	h2 = ms
	h3 = mt
g2:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(fu == 2) != 0 {
		goto g3
	}
g4:
	v2 = m.G1
	if v2 == 0 {
		goto g5
	}
	mu = h2
g6:
	bz = mu
c:
	v4 = m.G1
	mv = 3145728
	if base.B2i32(v4 == 0)&base.B2i32(bz&mv == mv) != 0 {
		goto g7
	}
y:
	we = m.G1
	if we == 1 {
		g = K
		h = P
		i = aa
		j = W
		k = b1
		l = bw
		n = hX
		o = b2
		p = bx
		q = c
		r = by
		s = Q
		t = b3
		u = N
		v = ft
		w = d
		x = Y
		y = Z
		z = e
		A = O
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 23
		goto a
	}
	goto bZ
gI:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 20
	vz = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(vz)))
	vA = *(*int32)(unsafe.Add(a, uint32(di)))
	vB = *(*int32)(unsafe.Add(a, uint32(di)+8))
	vC = *(*int32)(unsafe.Add(a, uint32(di)+12))
	vD = *(*int32)(unsafe.Add(a, uint32(di)+16))
	vE = *(*int32)(unsafe.Add(a, uint32(di)+4))
	aU = vA
	mh = vE
	mi = vB
	hY = vD
	hZ = vC
	goto gJ
j:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = h8
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aU
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = h4
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = h5
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = h7
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = h6
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 20
	goto y
gK:
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI - 4
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	fu = vL
	goto gL
gM:
	mj = *(*int32)(unsafe.Add(a, uint32(aU)))
	fv = mj
	fw = base.B2i32(mj&1074288640 == 0)
	goto gN
gO:
	mk = vN
	goto gP
gQ:
	m.StepsLeft = b - 1
	Fn7421(m, aU)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		h4 = fv
		h5 = fw
		h6 = hY
		h7 = hZ
		h8 = 0
		goto j
	}
	goto gR
gS:
	bm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bm&8192 == 0 {
		bz = bm
		goto c
	}
	if aU == 0 {
		bz = bm
		goto c
	}
	if aU&3 != 0 {
		bz = bm
		goto c
	}
	if bm&1073745920 == 0 {
		bz = bm
		goto c
	}
	vR = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	fx = bm
	h0 = 1
	fy = base.B2i32(uint32(bm&532676608) < 12582912)
	fz = vR
	goto gT
gU:
	if fy != 0 {
		h2 = fx
		h3 = h0
		goto g2
	}
	mm = 127
	mn = int32(uint32(fx)>>22) & mm
	fA = mn
	fB = base.B2i32(mn != mm)
	goto gV
gW:
	mo = vT
	goto gX
gY:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(fu == 1) != 0 {
		goto g8
	}
	mq = fA
g9:
	h1 = mq
	goto gZ
g8:
	m.StepsLeft = b - 1
	vV = Fn3462(m, aU)
	a = m.M
	b = m.StepsLeft
	mp = 1
	vW = m.G1
	if vW == mp {
		h4 = fA
		h5 = fB
		h6 = fy
		h7 = fz
		h8 = mp
		goto j
	}
	mq = vV
	goto g9
g0:
	m.StepsLeft = b - 1
	vY = Fn3469(m, h1)
	a = m.M
	b = m.StepsLeft
	mr = vY + 12
	vZ = *(*int32)(unsafe.Add(a, uint32(mr)))
	ms = mr
	mt = vZ
	goto g1
g3:
	m.StepsLeft = b - 1
	Fn7411(m, aU, fz, 0, h3)
	a = m.M
	b = m.StepsLeft
	v1 = m.G1
	if v1 == 1 {
		h4 = h2
		h5 = h3
		h6 = fy
		h7 = fz
		h8 = 2
		goto j
	}
	goto g4
g5:
	v3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	mu = v3
	goto g6
g7:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bz & -3145729
	goto y
b0:
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if wg&32 != 0 {
		goto ha
	}
	h9 = aa
hb:
	mw = 12
	mx = *(*int32)(unsafe.Add(a, uint32(K+mw)))
	my = P + mw
	wi = *(*int32)(unsafe.Add(a, uint32(my)))
	b4 = h9
	fC = base.B2i32(W == 0)
	fD = my
	L = mx + h9
	b5 = mx
	J = wi
	goto b1
ha:
	wh = *(*int32)(unsafe.Add(a, uint32(aa)))
	h9 = wh
	goto hb
b2:
	if fC != 0 {
		ac = K
		ad = P
		be = b4
		i5 = fC
		aj = b1
		dC = bw
		dD = fD
		bF = b2
		cn = bx
		bG = by
		co = Q
		bH = b3
		bf = b5
		bI = R
		bJ = S
		bK = T
		bL = U
		bM = V
		goto du
	}
	fE = 0
	goto b3
b4:
	fF = 0
	wl = m.G1
	if wl == 2 {
		goto hc
	}
	bA = b5
	mz = fF
	mA = fF
	mB = fF
hd:
	wu = m.G1
	if wu == 2 {
		goto he
	}
	fH = fF
hf:
	wB = m.G1
	if wB == 0 {
		goto hg
	}
	ia = mz
	bb = mA
	qg = 0
hh:
	wE = m.G1
	if wE == 0 {
		goto hi
	}
	ib = mB
hj:
	wG = m.G1
	mF = 0
	if base.B2i32(wG == mF)|base.B2i32(fH == mF) != 0 {
		goto hk
	}
hl:
	wI = m.G1
	if wI == 0 {
		goto hm
	}
	fJ = ib
hn:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(fH == 1) != 0 {
		goto ho
	}
	ic = bA
hp:
	wM = m.G1
	if wM == 0 {
		goto hq
	}
	mH = ic
	mI = fJ
hr:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(fH == 2) != 0 {
		goto hs
	}
ht:
	wP = m.G1
	if wP == 0 {
		goto hu
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	wZ = m.G1
	if wZ == 1 {
		g = K
		h = P
		i = b4
		j = fE
		k = b1
		l = bw
		n = fD
		o = b2
		p = bx
		q = c
		r = by
		s = Q
		t = b3
		u = N
		v = L
		w = d
		x = b5
		y = J
		z = e
		A = O
		B = R
		C = S
		D = T
		E = U
		F = V
		G = I
		H = 24
		goto a
	}
	dk = mJ
	goto b5
hc:
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo - 16
	wp = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(wp)))
	wq = *(*int32)(unsafe.Add(a, uint32(fG)))
	wr = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	ws = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	wt = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	bA = wq
	mz = wt
	mA = wr
	mB = ws
	goto hd
k:
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = ig
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU + 4
	wV = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = id
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(fK)+8)) = ie
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = ia
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY + 16
	mJ = 0
	goto z
he:
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx - 4
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	fH = wA
	goto hf
hg:
	wC = m.G0
	mC = wC - 32
	m.G0 = mC
	wD = *(*int32)(unsafe.Add(a, _consts[30]))
	ia = wD
	bb = mC
	qg = base.I64_extend_i32_u(bA)
	goto hh
hi:
	mD = base.I32_wrap_i64(qg)
	fI = J + mD
	if uint32(mD) <= uint32(fI) {
		fJ = fI
		goto hn
	}
	m.StepsLeft = b - 1
	wF = Fn4344(m)
	a = m.M
	b = m.StepsLeft
	if wF != 0 {
		mH = bA
		mI = fI
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(bb+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = J
	mE = 1
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = mE
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bb))) = mE
	ib = fI
	goto hj
hk:
	m.StepsLeft = b - 1
	Fn4345(m, ia, 16889450, bb)
	a = m.M
	b = m.StepsLeft
	wH = m.G1
	if wH == 1 {
		id = bA
		ie = ib
		ig = 0
		goto k
	}
	goto hl
hm:
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	m.StepsLeft = b - 1
	wK = Fn4485(m, fJ)
	a = m.M
	b = m.StepsLeft
	mG = 1
	wL = m.G1
	if wL == mG {
		id = bA
		ie = fJ
		ig = mG
		goto k
	}
	ic = wK
	goto hp
hq:
	m.G0 = bb + 32
	mJ = ic
	goto z
hs:
	m.StepsLeft = b - 1
	Fn4346(m)
	a = m.M
	b = m.StepsLeft
	wO = m.G1
	if wO == 1 {
		id = mH
		ie = mI
		ig = 2
		goto k
	}
	goto ht
hu:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	fL = b1
	goto b7
b8:
	if fL != 0 {
		mK = 0
		mL = dk
		mM = -1
		aC = d + 20
		aD = P + 28
		aE = base.B2i32(P == d)
		goto b9
	}
	aF = K
	cc = P
	ny = b4
	cd = fE
	nz = fL
	iK = bw
	bd = dk
	bp = dk
	iL = bx
	iM = by
	ce = Q
	cf = b3
	cg = b5
	ch = R
	ci = S
	cj = T
	ck = U
	cl = V
	goto c6
cb:
	m.StepsLeft = b - 1
	w3 = Fn3503(m, bc, L, d)
	a = m.M
	b = m.StepsLeft
	w4 = m.G1
	if w4 == 1 {
		g = aq
		h = ah
		i = bc
		j = aV
		k = ih
		l = dl
		n = aw
		o = al
		p = ii
		q = c
		r = ax
		s = dm
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 25
		goto a
	}
	bn = w3
	goto cc
cd:
	fM = ii
	goto ce
cf:
	if fM != 0 {
		it = bc
		iu = bn
		iv = dl
		iw = fM
		ix = dm
		iy = ay
		goto cG
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	fN = w7
	goto cg
ch:
	m.StepsLeft = b - 1
	w9 = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, bc, L, d)
	a = m.M
	b = m.StepsLeft
	xa = m.G1
	if xa == 1 {
		g = aq
		h = ah
		i = bc
		j = aV
		k = bn
		l = dl
		n = aw
		o = al
		p = fN
		q = c
		r = ax
		s = dm
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 26
		goto a
	}
	as = w9
	goto ci
cj:
	fO = bn
	bB = base.B2i32(ah == d)
	goto ck
cl:
	mN = xc
	goto cm
cn:
	xd = m.G1
	if base.B2i32(xd == 0)|base.B2i32(f == 27) != 0 {
		goto hv
	}
	mO = fO
hw:
	aW = mO
	goto co
hv:
	m.StepsLeft = b - 1
	xe = Fn3506(m, as, ah)
	a = m.M
	b = m.StepsLeft
	xf = m.G1
	if xf == 1 {
		g = aq
		h = ah
		i = bc
		j = aV
		k = bn
		l = fO
		n = aw
		o = al
		p = as
		q = c
		r = ax
		s = bB
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 27
		goto a
	}
	mO = xe
	goto hw
cp:
	aO = bc + bn
	ij = base.B2i32(255 < uint32(as))
	goto cq
cr:
	if ij == 0 {
		goto hx
	}
	xj = base.B2i32(N == 0)
	if N == 0 {
		dn = aq
		do = ah
		dp = aO
		dq = xj
		dr = aW
		b7 = as
		ds = bB
		dt = ay
		goto d
	}
	fP = base.B2i32(1073741823 < uint32(as))
	goto cs
hx:
	mP = as << 2
	xi = *(*int32)(unsafe.Add(a, uint32(mP+(c+96))))
	aX = xi
	fX = mP
	goto h
ct:
	xl = m.G1
	if base.B2i32(xl == 0)|base.B2i32(f == 28) != 0 {
		goto hy
	}
	mZ = fP
hz:
	fS = mZ
	goto cu
hy:
	mQ = 0
	xm = m.G1
	if xm == 2 {
		goto hA
	}
	fQ = as
	mS = mQ
hB:
	xt = m.G1
	if xt == 2 {
		goto hC
	}
	mT = mQ
hD:
	xA = m.G1
	if xA == 0 {
		goto hE
	}
	fR = mS
hF:
	xC = m.G1
	mU = 0
	if base.B2i32(xC == mU)|base.B2i32(mT == mU) != 0 {
		goto hG
	}
	b6 = fR
hH:
	xF = m.G1
	if xF == 0 {
		goto hI
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	xQ = m.G1
	if xQ == 1 {
		g = aq
		h = ah
		i = aO
		j = aV
		k = fP
		l = aW
		n = aw
		o = al
		p = as
		q = c
		r = ax
		s = bB
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 28
		goto a
	}
	mZ = mY
	goto hz
hA:
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp - 8
	xq = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(xq)))
	xr = *(*int32)(unsafe.Add(a, uint32(mR)))
	xs = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	fQ = xr
	mS = xs
	goto hB
hJ:
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xI))) = 0
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL + 4
	xM = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = fQ
	*(*int32)(unsafe.Add(a, uint32(mX)+4)) = fR
	xN = m.G2
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = xP + 8
	mY = 0
	goto A
hC:
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw - 4
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	mT = xz
	goto hD
hE:
	xB = *(*int32)(unsafe.Add(a, _consts[47]))
	fR = xB
	goto hF
hG:
	ik = 1
	m.StepsLeft = b - 1
	xD = Fn3147(m, fR, ik, ik)
	a = m.M
	b = m.StepsLeft
	xE = m.G1
	if xE == ik {
		goto hJ
	}
	b6 = xD
	goto hH
hI:
	mV = *(*int32)(unsafe.Add(a, uint32(b6)))
	if mV&16384 != 0 {
		goto hK
	}
	xG = *(*int32)(unsafe.Add(a, uint32(b6+16)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = fQ
	mW = 1
hL:
	*(*int32)(unsafe.Add(a, uint32(b6+12))) = mW
	mY = b6
	goto A
hK:
	*(*int32)(unsafe.Add(a, uint32(b6))) = mV&-16744449 | 32768
	mW = fQ
	goto hL
cv:
	il = 0
	xS = m.G1
	if xS == 2 {
		goto hM
	}
	im = N
	fU = fS
	m1 = il
	m2 = il
hN:
	x1 = m.G1
	if x1 == 2 {
		goto hO
	}
	m3 = il
hP:
	x8 = m.G1
	if x8 == 0 {
		goto hQ
	}
	io = m1
	fV = m2
hR:
	ya = m.G1
	m4 = 0
	if base.B2i32(ya == m4)|base.B2i32(m3 == m4) != 0 {
		goto hS
	}
	m5 = fU
hT:
	yd = m.G1
	if yd == 0 {
		goto hU
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	yo = m.G1
	if yo == 1 {
		g = aq
		h = ah
		i = aO
		j = aV
		k = fS
		l = aW
		n = aw
		o = al
		p = as
		q = c
		r = ax
		s = bB
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 29
		goto a
	}
	bo = m7
	goto cw
hM:
	xT = m.G2
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = xV - 16
	xW = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(xW)))
	xX = *(*int32)(unsafe.Add(a, uint32(fT)))
	xY = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	xZ = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	x0 = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	im = xX
	fU = xY
	m1 = x0
	m2 = xZ
	goto hN
hV:
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = 0
	yh = m.G2
	yi = m.G2
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = yj + 4
	yk = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = im
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = io
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn + 16
	m7 = 0
	goto B
hO:
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 - 4
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	m3 = x7
	goto hP
hQ:
	x9 = m.G0
	in = x9 - 16
	m.G0 = in
	io = in + 12
	fV = in
	goto hR
hS:
	m.StepsLeft = b - 1
	yb = Fn4651(m, im, fU, io)
	a = m.M
	b = m.StepsLeft
	yc = m.G1
	if yc == 1 {
		goto hV
	}
	m5 = yb
	goto hT
hU:
	ye = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	m.G0 = fV + 16
	if m5 != 0 {
		goto hW
	}
	m6 = 2
hX:
	m7 = m6
	goto B
hW:
	m6 = ye
	goto hX
cx:
	ip = base.B2i32(bo != 2)
	if ip == 0 {
		goto hY
	}
	yq = base.B2i32(e == 0)
	if e == 0 {
		dn = aq
		do = ah
		dp = aO
		dq = bo
		dr = aW
		b7 = as
		ds = yq
		dt = ay
		goto d
	}
	m8 = 0
	iq = base.B2i32(bo&1 == m8)
	if iq == m8 {
		goto hZ
	}
	ir = iq
	goto cy
hY:
	if e != 0 {
		dn = aq
		do = ah
		dp = aO
		dq = O
		dr = aW
		b7 = as
		ds = ip
		dt = ay
		goto d
	}
	aX = O
	fX = ip
	goto h
hZ:
	aX = bo >> 1
	fX = iq
	goto h
cz:
	m.StepsLeft = b - 1
	ys = Fn5792(m, bo)
	a = m.M
	b = m.StepsLeft
	yt = m.G1
	if yt == 1 {
		g = aq
		h = ah
		i = aO
		j = aV
		k = bo
		l = aW
		n = aw
		o = al
		p = as
		q = c
		r = ax
		s = ir
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = ay
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 30
		goto a
	}
	m9 = ys
	goto cA
cB:
	fY = base.B2i32(aX == -1)
	if aX == -1 {
		dn = aq
		do = ah
		dp = aO
		dq = aX
		dr = aW
		b7 = as
		ds = fY
		dt = ay
		goto d
	}
	fZ = base.B2i32(aX != ax)
	if fZ != 0 {
		f0 = fZ
		f1 = fY
		f2 = 1
		goto cC
	}
	yv = base.B2i32(ai != 1048576)
	if ai != 1048576 {
		ga = aq
		gb = ah
		cb = aO
		gc = aV
		iJ = yv
		gd = aW
		ge = aw
		gf = al
		gg = fZ
		gh = ax
		gi = fY
		gj = ai
		gk = ar
		gl = ay
		gm = aN
		goto o
	}
	yw = base.B2i32(127 < uint32(ax))
	if 127 < uint32(ax) {
		goto h0
	}
	na = 1048576
h1:
	ga = aq
	gb = ah
	cb = aO
	gc = aV
	iJ = yw
	gd = aW
	ge = aw
	gf = al
	gg = fZ
	gh = ax
	gi = fY
	gj = na
	gk = ar
	gl = ay
	gm = aN
	goto o
h0:
	na = 2097152
	goto h1
cD:
	m.StepsLeft = b - 1
	yy = Fn3506(m, aX, ah)
	a = m.M
	b = m.StepsLeft
	yz = m.G1
	if yz == 1 {
		g = aq
		h = ah
		i = aO
		j = aV
		k = aX
		l = aW
		n = aw
		o = al
		p = f0
		q = c
		r = ax
		s = f1
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = f2
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 31
		goto a
	}
	is = yy
	goto cE
cF:
	du = aq
	b8 = ah
	bC = aO
	bD = 1
	bE = aX
	a2 = is
	ne = f0
	dv = aX
	iz = f1
	b9 = f2
	goto cO
cH:
	m.StepsLeft = b - 1
	Fn4506(m, al)
	a = m.M
	b = m.StepsLeft
	yC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = yC
	yD = *(*int32)(unsafe.Add(a, _consts[30]))
	f3 = yD
	f4 = c + 48
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn3887(m, f3, 16813307, f4)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		g = f3
		h = f4
		i = it
		j = aV
		k = iu
		l = iv
		n = aw
		o = al
		p = iw
		q = c
		r = ax
		s = ix
		t = ai
		u = N
		v = L
		w = d
		x = ar
		y = J
		z = e
		A = O
		B = iy
		C = aC
		D = aD
		E = aN
		F = aE
		G = I
		H = 32
		goto a
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	nb = b7
	nc = -1
	nd = aE
	goto cN
cP:
	yJ = base.B2i32(a2 <= 0)
	if a2 <= 0 {
		nN = du
		iP = b8
		iQ = bC
		iR = bD
		iS = bE
		iT = a2
		iU = aw
		gw = al
		iV = yJ
		iW = dv
		iX = iz
		iY = ai
		iZ = ar
		i0 = b9
		i1 = aC
		i2 = aD
		i3 = aN
		i4 = aE
		goto do
	}
	nf = aw - al
	ng = nf + a2
	f5 = nf
	f6 = ng
	dw = base.B2i32(ng <= ar)
	goto cQ
cR:
	if dw != 0 {
		ca = aw
		iC = al
		iD = f6
		iE = ar
		goto cX
	}
	nh = L - bC + f6
	f7 = ar + J
	f8 = J + nh
	iA = nh
	goto cS
cT:
	m.StepsLeft = b - 1
	yM = Fn4501(m, al, f8, f7)
	a = m.M
	b = m.StepsLeft
	yN = m.G1
	if yN == 1 {
		g = du
		h = b8
		i = bC
		j = bD
		k = bE
		l = a2
		n = f7
		o = al
		p = f5
		q = c
		r = dv
		s = f8
		t = ai
		u = N
		v = L
		w = d
		x = iA
		y = J
		z = e
		A = O
		B = b9
		C = aC
		D = aD
		E = dw
		F = aE
		G = I
		H = 33
		goto a
	}
	iB = yM
	goto cU
cV:
	ni = f7
	goto cW
cY:
	yQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	f9 = yQ
	goto cZ
c0:
	m.StepsLeft = b - 1
	yS = m.T0[f9].(func(*base.Module, int32, int32, int32) int32)(m, bE, ca, b8)
	a = m.M
	b = m.StepsLeft
	yT = m.G1
	if yT == 1 {
		g = du
		h = b8
		i = bC
		j = bD
		k = bE
		l = a2
		n = ca
		o = iC
		p = f9
		q = c
		r = dv
		s = iD
		t = ai
		u = N
		v = L
		w = d
		x = iE
		y = J
		z = e
		A = O
		B = b9
		C = aC
		D = aD
		E = dw
		F = aE
		G = I
		H = 34
		goto a
	}
	nj = yS
	goto c1
c2:
	if b9 == 0 {
		goto h2
	}
	np = bD
h3:
	if 127 < uint32(bE) {
		goto h4
	}
	iI = 1048576
h5:
	yX = base.B2i32(ai == 1048576)
	if ai == 1048576 {
		goto h6
	}
	nq = ai
h7:
	nr = np
	ns = iI
	nt = a2 + ca
	nu = yX
	nv = nq
	goto c3
h2:
	if a2 != 0 {
		goto h8
	}
h9:
	nn = 0
ia:
	if nn != 0 {
		goto ib
	}
	no = bD
ic:
	np = no
	goto h3
h8:
	iF = bC
	iG = ca
	nk = a2
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	nl = yV - yW
	if nl != 0 {
		nn = nl
		goto ia
	}
	iH = 1
	nm = nk - iH
	if nm != 0 {
		iF = iF + iH
		iG = iG + iH
		nk = nm
		goto id
	}
	goto h9
ib:
	no = 1
	goto ic
h4:
	iI = 2097152
	goto h5
h6:
	nq = iI
	goto h7
c4:
	nw = base.B2i32(uint32(cb) < uint32(L))
	if uint32(cb) < uint32(L) {
		aq = ga
		ah = gb
		bc = cb
		aV = gc
		ih = nw
		dl = gd
		aw = ge
		al = gf
		ii = gg
		ax = gh
		dm = gi
		ai = gj
		ar = gk
		ay = gl
		aN = gm
		goto ca
	}
	nx = nw
	goto c5
c7:
	nA = *(*int32)(unsafe.Add(a, uint32(aF)))
	cm = nA
	gn = base.B2i32(nA&8192 == 0)
	goto c8
c9:
	if gn != 0 {
		dx = cm
		dy = gn
		dz = iK
		dA = iL
		dB = iM
		goto dm
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	y2 = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	gp = y2
	gq = 1
	gr = y1
	gs = base.B2i32(uint32(cm&532676608) < 12582912)
	goto da
db:
	if gs != 0 {
		nK = cm
		iO = gq
		nL = gs
		goto dj
	}
	nB = 127
	nC = int32(uint32(cm)>>22) & nB
	gt = nC
	gu = base.B2i32(nC != nB)
	goto dc
dd:
	nD = y4
	goto de
df:
	y5 = m.G1
	if base.B2i32(y5 == 0)|base.B2i32(f == 35) != 0 {
		goto ie
	}
	nE = gt
ig:
	gv = nE
	goto dg
ie:
	m.StepsLeft = b - 1
	y6 = Fn3462(m, aF)
	a = m.M
	b = m.StepsLeft
	y7 = m.G1
	if y7 == 1 {
		g = aF
		h = cc
		i = gt
		j = cd
		k = gp
		l = gq
		n = bd
		o = bp
		p = gr
		q = c
		r = gu
		s = ce
		t = cf
		u = N
		v = L
		w = d
		x = cg
		y = J
		z = e
		A = O
		B = ch
		C = ci
		D = cj
		E = ck
		F = cl
		G = I
		H = 35
		goto a
	}
	nE = y6
	goto ig
dh:
	nF = 0
	if gv < nF {
		iN = nF
		goto C
	}
	nG = gv & 16777215
	y9 = *(*int32)(unsafe.Add(a, _consts[27]))
	if y9 <= nG {
		iN = 0
		goto C
	}
	za = *(*int32)(unsafe.Add(a, uint32(nG<<4)+uint32(_consts[28])))
	iN = za
C:
	nH = iN + 12
	zb = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = nH
	nJ = zb
	goto di
dk:
	m.StepsLeft = b - 1
	Fn4506(m, gr)
	a = m.M
	b = m.StepsLeft
	nM = gp + iO
	goto dl
dn:
	ze = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(ze)
	if J < 2 {
		goto D
	}
	if J == 0 {
		goto D
	}
	base.MemoryFill(m, bd, int32(0), J)
D:
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = bd - bp
	*(*int32)(unsafe.Add(a, uint32(aF+16))) = bp
	if aF == 0 {
		cw = aF
		dY = cc
		dZ = dx
		d0 = cd
		d1 = dy
		d2 = dz
		d3 = bd
		d4 = bp
		d5 = dA
		d6 = dB
		d7 = ce
		d8 = cf
		cx = cg
		d9 = ch
		ea = ci
		eb = cj
		ec = ck
		ed = cl
		ee = I
		goto f
	}
	if aF&3 == 0 {
		hb = aF
		pl = cc
		pm = dx
		pn = cd
		po = dy
		pp = dz
		pq = bd
		pr = bp
		ps = dA
		pt = dB
		pu = ce
		pv = cf
		pw = cg
		px = ch
		py = ci
		pz = cj
		pA = ck
		pB = cl
		pC = I
		goto ew
	}
	cw = aF
	dY = cc
	dZ = dx
	d0 = cd
	d1 = dy
	d2 = dz
	d3 = bd
	d4 = bp
	d5 = dA
	d6 = dB
	d7 = ce
	d8 = cf
	cx = cg
	d9 = ch
	ea = ci
	eb = cj
	ec = ck
	ed = cl
	ee = I
	goto f
dp:
	m.StepsLeft = b - 1
	Fn4506(m, gw)
	a = m.M
	b = m.StepsLeft
	zg = *(*int32)(unsafe.Add(a, uint32(iP+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = zg
	zh = *(*int32)(unsafe.Add(a, _consts[30]))
	gx = zh
	gy = c + 32
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn3887(m, gx, 16813283, gy)
	a = m.M
	b = m.StepsLeft
	zj = m.G1
	if zj == 1 {
		g = gx
		h = gy
		i = iQ
		j = iR
		k = iS
		l = iT
		n = iU
		o = gw
		p = iV
		q = c
		r = iW
		s = iX
		t = iY
		u = N
		v = L
		w = d
		x = iZ
		y = J
		z = e
		A = O
		B = i0
		C = i1
		D = i2
		E = i3
		F = i4
		G = I
		H = 36
		goto a
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	zm = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if zm != 1 {
		goto ih
	}
ii:
	if uint32(L) <= uint32(be) {
		goto ij
	}
	nO = 0
	if bf != 1 {
		goto ik
	}
	gE = be
	nZ = nO
	n0 = dD
	n1 = cn
	jc = bH
	n2 = L
il:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	jd = *(*int32)(unsafe.Add(a, uint32(c+96+n3<<2)))
	if jd != -1 {
		goto im
	}
	n4 = nZ
	jf = n3
in:
	if 127 < uint32(jf) {
		goto io
	}
	n5 = 1048576
ip:
	if jc == 1048576 {
		goto iq
	}
	n6 = jc
ir:
	bj = ac
	ef = ad
	eg = gE
	cy = n4
	eh = jd
	ei = jf
	ej = n0
	ek = bF
	el = n1
	em = bG
	en = co
	bP = n6
	eo = n2
	ep = bf
	eq = bI
	er = bJ
	es = bK
	et = bL
	eu = bM
	ev = I
	goto p
E:
	gF = 0
	dE = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(bf), float64(1.2)))
	goto dw
ih:
	if bF == 0 {
		goto E
	}
	if N != 0 {
		goto E
	}
	goto ii
ij:
	cz = ac
	bQ = 2
	cA = be
	cB = i5
	cC = aj
	cD = dC
	cE = dD
	cF = bF
	cG = cn
	cH = bG
	cI = co
	cJ = bH
	cK = N
	cL = L
	cM = d
	cN = bf
	cO = J
	cP = e
	cQ = O
	cR = bI
	cS = bJ
	cT = bK
	cU = bL
	cV = bM
	cW = I
	goto b
ik:
	i6 = bf & 1
	cp = be
	nP = nO
	nQ = bf & -2
	i7 = bH
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	nS = *(*int32)(unsafe.Add(a, uint32(c+96+nR<<2)))
	if nS != -1 {
		goto it
	}
	nT = nP
	nU = nR
iu:
	if 127 < uint32(nU) {
		goto iv
	}
	nV = 1048576
iw:
	if i7 == 1048576 {
		goto ix
	}
	gz = i7
iy:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(cp+1))))
	gA = *(*int32)(unsafe.Add(a, uint32(c+96+nW<<2)))
	if gA != -1 {
		goto iz
	}
	gB = nT
	ja = nW
iA:
	if 127 < uint32(ja) {
		goto iB
	}
	nX = 1048576
iC:
	if gz == 1048576 {
		goto iD
	}
	gC = gz
iE:
	nY = 2
	jb = cp + nY
	gD = nQ - nY
	if gD != 0 {
		cp = jb
		nP = gB
		nQ = gD
		i7 = gC
		goto is
	}
	if i6 == 0 {
		bj = ac
		ef = ad
		eg = jb
		cy = gB
		eh = ja
		ei = gz
		ej = gA
		ek = bF
		el = gD
		em = bG
		en = co
		bP = gC
		eo = i6
		ep = bf
		eq = bI
		er = bJ
		es = bK
		et = bL
		eu = bM
		ev = I
		goto p
	}
	gE = jb
	nZ = gB
	n0 = gA
	n1 = gD
	jc = gC
	n2 = i6
	goto il
it:
	if e != 0 {
		goto iF
	}
	i8 = O
iG:
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(i8)
	nT = 1
	nU = i8
	goto iu
iF:
	i8 = nS
	goto iG
iv:
	nV = 2097152
	goto iw
ix:
	gz = nV
	goto iy
iz:
	if e != 0 {
		goto iH
	}
	i9 = O
iI:
	*(*uint8)(unsafe.Add(a, uint32(cp+1))) = uint8(i9)
	gB = 1
	ja = i9
	goto iA
iH:
	i9 = gA
	goto iI
iB:
	nX = 2097152
	goto iC
iD:
	gC = nX
	goto iE
im:
	if e != 0 {
		goto iJ
	}
	je = O
iK:
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(je)
	n4 = 1
	jf = je
	goto in
iJ:
	je = jd
	goto iK
io:
	n5 = 2097152
	goto ip
iq:
	n6 = n5
	goto ir
dx:
	gG = 0
	zo = m.G1
	if zo == 2 {
		goto iL
	}
	bN = dE
	n7 = gG
	n8 = gG
	n9 = gG
iM:
	zx = m.G1
	if zx == 2 {
		goto iN
	}
	gI = gG
iO:
	zE = m.G1
	if zE == 0 {
		goto iP
	}
	jg = n7
	bg = n8
	qh = 0
iQ:
	zH = m.G1
	if zH == 0 {
		goto iR
	}
	jh = n9
iS:
	zJ = m.G1
	od = 0
	if base.B2i32(zJ == od)|base.B2i32(gI == od) != 0 {
		goto iT
	}
iU:
	zL = m.G1
	if zL == 0 {
		goto iV
	}
	gK = jh
iW:
	zM = m.G1
	if base.B2i32(zM == 0)|base.B2i32(gI == 1) != 0 {
		goto iX
	}
	ji = bN
iY:
	zP = m.G1
	if zP == 0 {
		goto iZ
	}
	of = ji
	og = gK
i0:
	zQ = m.G1
	if base.B2i32(zQ == 0)|base.B2i32(gI == 2) != 0 {
		goto i1
	}
i2:
	zS = m.G1
	if zS == 0 {
		goto i3
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	z2 = m.G1
	if z2 == 1 {
		g = ac
		h = ad
		i = be
		j = gF
		k = aj
		l = dC
		n = dD
		o = bF
		p = cn
		q = c
		r = bG
		s = co
		t = bH
		u = N
		v = L
		w = d
		x = dE
		y = J
		z = e
		A = O
		B = bI
		C = bJ
		D = bK
		E = bL
		F = bM
		G = I
		H = 37
		goto a
	}
	dF = oh
	goto dy
iL:
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr - 16
	zs = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(zs)))
	zt = *(*int32)(unsafe.Add(a, uint32(gH)))
	zu = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	zv = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	zw = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	bN = zt
	n7 = zw
	n8 = zu
	n9 = zv
	goto iM
l:
	zT = m.G2
	zU = *(*int32)(unsafe.Add(a, uint32(zT)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = jl
	zV = m.G2
	zW = m.G2
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	*(*int32)(unsafe.Add(a, uint32(zV))) = zX + 4
	zY = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = jj
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(gL)+8)) = jk
	*(*int32)(unsafe.Add(a, uint32(gL)+12)) = jg
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 + 16
	oh = 0
	goto F
iN:
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA - 4
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	gI = zD
	goto iO
iP:
	zF = m.G0
	oa = zF - 32
	m.G0 = oa
	zG = *(*int32)(unsafe.Add(a, _consts[30]))
	jg = zG
	bg = oa
	qh = base.I64_extend_i32_u(bN)
	goto iQ
iR:
	ob = base.I32_wrap_i64(qh)
	gJ = J + ob
	if uint32(ob) <= uint32(gJ) {
		gK = gJ
		goto iW
	}
	m.StepsLeft = b - 1
	zI = Fn4344(m)
	a = m.M
	b = m.StepsLeft
	if zI != 0 {
		of = bN
		og = gJ
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(bg+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = J
	oc = 1
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = oc
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bg))) = oc
	jh = gJ
	goto iS
iT:
	m.StepsLeft = b - 1
	Fn4345(m, jg, 16889450, bg)
	a = m.M
	b = m.StepsLeft
	zK = m.G1
	if zK == 1 {
		jj = bN
		jk = jh
		jl = 0
		goto l
	}
	goto iU
iV:
	base.Wasm_trap_unreachable()
	for {
	}
iX:
	m.StepsLeft = b - 1
	zN = Fn4485(m, gK)
	a = m.M
	b = m.StepsLeft
	oe = 1
	zO = m.G1
	if zO == oe {
		jj = bN
		jk = gK
		jl = oe
		goto l
	}
	ji = zN
	goto iY
iZ:
	m.G0 = bg + 32
	oh = ji
	goto F
i1:
	m.StepsLeft = b - 1
	Fn4346(m)
	a = m.M
	b = m.StepsLeft
	zR = m.G1
	if zR == 1 {
		jj = of
		jk = og
		jl = 2
		goto l
	}
	goto i2
i3:
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	gM = bF
	goto dA
dB:
	if gM != 0 {
		oi = 0
		oj = dF
		an = base.B2i32(ad == d)
		aG = ad + 28
		aH = d + 20
		goto dC
	}
	cu = be
	dL = gF
	dM = dC
	bs = dF
	dN = gM
	dO = cn
	dP = bG
	bO = dF
	dQ = bH
	dR = dE
	dS = bI
	dT = bJ
	dU = bK
	dV = bL
	dW = bM
	dX = I
	goto en
dE:
	m.StepsLeft = b - 1
	z6 = Fn3503(m, am, L, d)
	a = m.M
	b = m.StepsLeft
	z7 = m.G1
	if z7 == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = dG
		n = aP
		o = gN
		p = dH
		q = c
		r = cq
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = jm
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 38
		goto a
	}
	au = z6
	goto dF
dG:
	if au <= 0 {
		pP = ac
		pQ = ad
		jO = am
		jP = aY
		jQ = aj
		jR = dG
		jS = aP
		jT = gN
		jU = f
		jV = dH
		ey = c
		jW = cq
		hd = az
		jX = at
		jY = N
		jZ = L
		he = d
		j0 = aI
		j1 = J
		j2 = e
		j3 = O
		j4 = au
		j5 = a3
		j6 = an
		j7 = aG
		j8 = aH
		j9 = a4
		goto eI
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	gO = z9
	goto dH
dI:
	m.StepsLeft = b - 1
	Ab = m.T0[gO].(func(*base.Module, int32, int32, int32) int32)(m, am, L, d)
	a = m.M
	b = m.StepsLeft
	Ac = m.G1
	if Ac == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = dG
		n = aP
		o = gO
		p = dH
		q = c
		r = cq
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 39
		goto a
	}
	av = Ab
	goto dJ
dK:
	gP = base.B2i32(ad == d)
	gQ = au
	goto dL
dM:
	ok = Ae
	goto dN
dO:
	Af = m.G1
	if base.B2i32(Af == 0)|base.B2i32(f == 40) != 0 {
		goto i4
	}
	ol = gQ
i5:
	bh = ol
	goto dP
i4:
	m.StepsLeft = b - 1
	Ag = Fn3506(m, av, ad)
	a = m.M
	b = m.StepsLeft
	Ah = m.G1
	if Ah == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = av
		n = aP
		o = gP
		p = gQ
		q = c
		r = cq
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 40
		goto a
	}
	ol = Ag
	goto i5
dQ:
	jn = gP
	goto dR
dS:
	if jn == 0 {
		goto i6
	}
	on = base.B2i32(N == 0)
	if N == 0 {
		dI = on
		a5 = aj
		goto e
	}
	gR = base.B2i32(1073741823 < uint32(av))
	gS = on
	goto dT
i6:
	om = av << 2
	Ak = *(*int32)(unsafe.Add(a, uint32(om+(c+96))))
	dI = om
	a5 = Ak
	goto e
dU:
	Am = m.G1
	if base.B2i32(Am == 0)|base.B2i32(f == 41) != 0 {
		goto i7
	}
	ox = gR
i8:
	gV = ox
	goto dV
i7:
	oo = 0
	An = m.G1
	if An == 2 {
		goto i9
	}
	gT = av
	oq = oo
ja:
	Au = m.G1
	if Au == 2 {
		goto jb
	}
	or = oo
jc:
	AB = m.G1
	if AB == 0 {
		goto jd
	}
	gU = oq
je:
	AD = m.G1
	os = 0
	if base.B2i32(AD == os)|base.B2i32(or == os) != 0 {
		goto jf
	}
	cr = gU
jg:
	AG = m.G1
	if AG == 0 {
		goto jh
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	AR = m.G1
	if AR == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = av
		n = aP
		o = gR
		p = bh
		q = c
		r = gS
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 41
		goto a
	}
	ox = ow
	goto i8
i9:
	Ao = m.G2
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = Aq - 8
	Ar = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(Ar)))
	As = *(*int32)(unsafe.Add(a, uint32(op)))
	At = *(*int32)(unsafe.Add(a, uint32(op)+4))
	gT = As
	oq = At
	goto ja
ji:
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AJ))) = 0
	AK = m.G2
	AL = m.G2
	AM = *(*int32)(unsafe.Add(a, uint32(AL)))
	*(*int32)(unsafe.Add(a, uint32(AK))) = AM + 4
	AN = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = gT
	*(*int32)(unsafe.Add(a, uint32(ov)+4)) = gU
	AO = m.G2
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = AQ + 8
	ow = 0
	goto G
jb:
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax - 4
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	or = AA
	goto jc
jd:
	AC = *(*int32)(unsafe.Add(a, _consts[47]))
	gU = AC
	goto je
jf:
	jo = 1
	m.StepsLeft = b - 1
	AE = Fn3147(m, gU, jo, jo)
	a = m.M
	b = m.StepsLeft
	AF = m.G1
	if AF == jo {
		goto ji
	}
	cr = AE
	goto jg
jh:
	ot = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ot&16384 != 0 {
		goto jj
	}
	AH = *(*int32)(unsafe.Add(a, uint32(cr+16)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = gT
	ou = 1
jk:
	*(*int32)(unsafe.Add(a, uint32(cr+12))) = ou
	ow = cr
	goto G
jj:
	*(*int32)(unsafe.Add(a, uint32(cr))) = ot&-16744449 | 32768
	ou = gT
	goto jk
dW:
	jp = 0
	AT = m.G1
	if AT == 2 {
		goto jl
	}
	jq = N
	gX = gV
	oz = jp
	oA = jp
jm:
	A2 = m.G1
	if A2 == 2 {
		goto jn
	}
	oB = jp
jo:
	A9 = m.G1
	if A9 == 0 {
		goto jp
	}
	js = oz
	gY = oA
jq:
	Bb = m.G1
	oC = 0
	if base.B2i32(Bb == oC)|base.B2i32(oB == oC) != 0 {
		goto jr
	}
	oD = gX
js:
	Be = m.G1
	if Be == 0 {
		goto jt
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Bp = m.G1
	if Bp == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = av
		n = aP
		o = gV
		p = bh
		q = c
		r = gS
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 42
		goto a
	}
	bq = oF
	goto dX
jl:
	AU = m.G2
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	*(*int32)(unsafe.Add(a, uint32(AU))) = AW - 16
	AX = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(AX)))
	AY = *(*int32)(unsafe.Add(a, uint32(gW)))
	AZ = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	A0 = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	A1 = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	jq = AY
	gX = AZ
	oz = A1
	oA = A0
	goto jm
ju:
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = 0
	Bi = m.G2
	Bj = m.G2
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	*(*int32)(unsafe.Add(a, uint32(Bi))) = Bk + 4
	Bl = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(Bl)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = jq
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(gZ)+8)) = gY
	*(*int32)(unsafe.Add(a, uint32(gZ)+12)) = js
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo + 16
	oF = 0
	goto H
jn:
	A3 = m.G2
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A3))) = A5 - 4
	A6 = m.G2
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	oB = A8
	goto jo
jp:
	Ba = m.G0
	jr = Ba - 16
	m.G0 = jr
	js = jr + 12
	gY = jr
	goto jq
jr:
	m.StepsLeft = b - 1
	Bc = Fn4651(m, jq, gX, js)
	a = m.M
	b = m.StepsLeft
	Bd = m.G1
	if Bd == 1 {
		goto ju
	}
	oD = Bc
	goto js
jt:
	Bf = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	m.G0 = gY + 16
	if oD != 0 {
		goto jv
	}
	oE = 2
jw:
	oF = oE
	goto H
jv:
	oE = Bf
	goto jw
dY:
	if bq == 2 {
		goto jx
	}
	if e == 0 {
		bi = aY
		a9 = av
		dJ = bq
		aQ = bh
		dK = a3
		br = an
		goto i
	}
	oG = 1
	oH = 0
	jt = base.B2i32(bq&oG == oH)
	if jt == oH {
		dI = jt
		a5 = bq >> (uint(oG) % 32)
		goto e
	}
	ju = jt
	goto dZ
jx:
	Br = base.B2i32(e == 0)
	if e == 0 {
		dI = Br
		a5 = O
		goto e
	}
	bi = aY
	a9 = av
	dJ = O
	aQ = bh
	dK = a3
	br = an
	goto i
d0:
	m.StepsLeft = b - 1
	Bt = Fn5792(m, bq)
	a = m.M
	b = m.StepsLeft
	Bu = m.G1
	if Bu == 1 {
		g = ac
		h = ad
		i = am
		j = aY
		k = aj
		l = av
		n = aP
		o = bq
		p = bh
		q = c
		r = ju
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = a3
		D = an
		E = aG
		F = aH
		G = a4
		H = 43
		goto a
	}
	oI = Bt
	goto d1
d2:
	oJ = base.B2i32(a5 == -1)
	if a5 == -1 {
		bi = aY
		a9 = av
		dJ = a5
		aQ = bh
		dK = oJ
		br = an
		goto i
	}
	jv = 1
	jw = an
	jx = oJ
	goto d3
d4:
	m.StepsLeft = b - 1
	Bx = Fn3506(m, a5, ad)
	a = m.M
	b = m.StepsLeft
	By = m.G1
	if By == 1 {
		g = ac
		h = ad
		i = am
		j = jv
		k = aj
		l = av
		n = aP
		o = a5
		p = bh
		q = c
		r = jw
		s = az
		t = at
		u = N
		v = L
		w = d
		x = aI
		y = J
		z = e
		A = O
		B = au
		C = jx
		D = an
		E = aG
		F = aH
		G = a4
		H = 44
		goto a
	}
	oK = Bx
	goto d5
d6:
	oL = av
	oM = jw
	goto d7
d8:
	if aQ <= 0 {
		pR = ac
		ka = ad
		pS = am
		pT = bi
		pU = aj
		pV = a9
		pW = aP
		pX = dJ
		pY = f
		pZ = aQ
		hh = c
		p0 = br
		kb = az
		p1 = at
		p2 = N
		p3 = L
		p4 = d
		p5 = aI
		p6 = J
		p7 = e
		p8 = O
		p9 = au
		qa = dK
		qb = an
		qc = aG
		qd = aH
		qe = a4
		goto eO
	}
	oN = aP - az
	oO = aQ + oN
	g0 = oN
	g1 = oO
	cs = base.B2i32(oO <= aI)
	goto d9
ea:
	if cs != 0 {
		ct = aP
		g4 = az
		g5 = aI
		g6 = g1
		goto eg
	}
	oP = g1 + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(L-am), float64(1.2)))
	g2 = aI + J
	jy = oP
	g3 = J + oP
	goto eb
ec:
	m.StepsLeft = b - 1
	BD = Fn4501(m, az, g3, g2)
	a = m.M
	b = m.StepsLeft
	BE = m.G1
	if BE == 1 {
		g = ac
		h = ad
		i = am
		j = bi
		k = aj
		l = a9
		n = g2
		o = g0
		p = aQ
		q = c
		r = br
		s = az
		t = at
		u = N
		v = L
		w = d
		x = jy
		y = J
		z = e
		A = O
		B = au
		C = g3
		D = an
		E = aG
		F = aH
		G = cs
		H = 45
		goto a
	}
	jz = BD
	goto ed
ee:
	oQ = g2
	goto ef
eh:
	BH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g7 = BH
	goto ei
ej:
	m.StepsLeft = b - 1
	BJ = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, a9, ct, ad)
	a = m.M
	b = m.StepsLeft
	BK = m.G1
	if BK == 1 {
		g = ac
		h = ad
		i = am
		j = bi
		k = aj
		l = a9
		n = ct
		o = g7
		p = aQ
		q = c
		r = br
		s = g4
		t = at
		u = N
		v = L
		w = d
		x = g5
		y = J
		z = e
		A = O
		B = au
		C = g6
		D = an
		E = aG
		F = aH
		G = cs
		H = 46
		goto a
	}
	goto ek
el:
	if br == 0 {
		goto jy
	}
	jD = bi
jz:
	if 127 < uint32(a9) {
		goto jA
	}
	oW = 1048576
jB:
	oX = base.B2i32(at == 1048576)
	if at == 1048576 {
		goto jC
	}
	jE = at
jD:
	oY = ct + aQ
	g8 = am + au
	oZ = base.B2i32(uint32(g8) < uint32(L))
	if uint32(g8) < uint32(L) {
		am = g8
		aY = jD
		dG = a9
		aP = oY
		gN = oZ
		dH = aQ
		cq = oX
		az = g4
		at = jE
		aI = g5
		jm = au
		a3 = g6
		a4 = cs
		goto dD
	}
	o0 = g8
	o1 = jD
	o2 = oY
	o3 = oZ
	o4 = oX
	o5 = jE
	goto em
jy:
	if aQ != 0 {
		goto jE
	}
jF:
	oU = 0
jG:
	if oU != 0 {
		goto jH
	}
	oV = bi
jI:
	jD = oV
	goto jz
jE:
	jA = am
	jB = ct
	oR = aQ
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	oS = BM - BN
	if oS != 0 {
		oU = oS
		goto jG
	}
	jC = 1
	oT = oR - jC
	if oT != 0 {
		jA = jA + jC
		jB = jB + jC
		oR = oT
		goto jJ
	}
	goto jF
jH:
	oV = 1
	goto jI
jA:
	oW = 2097152
	goto jB
jC:
	jE = oW
	goto jD
eo:
	o6 = cu
	goto ep
eq:
	o7 = BO
	goto er
es:
	BR = m.G1
	if base.B2i32(BR == 0)|base.B2i32(f == 47) != 0 {
		goto jK
	}
jL:
	goto et
jK:
	BS = m.G1
	if BS == 2 {
		goto jM
	}
	cv = ac
	o8 = X
	o9 = X
	pa = X
jN:
	B1 = m.G1
	if B1 == 2 {
		goto jO
	}
	pb = X
jP:
	B8 = m.G1
	if B8 == 0 {
		goto jQ
	}
	pd = X
	jF = o8
	pe = o9
	pf = pa
	jG = X
jR:
	Cb = m.G1
	Cc = m.G1
	if Cc != 0 {
		goto jS
	}
	if pd != 0 {
		goto I
	}
	pg = 127
	ph = int32(uint32(jG)>>22) & pg
	jH = ph
	pi = base.B2i32(ph != pg)
jT:
	if pi != 0 {
		goto jU
	}
	pj = 1
jV:
	jI = 0
	Cd = m.G1
	if base.B2i32(Cd == jI)|base.B2i32(pb == jI) != 0 {
		goto jW
	}
	pk = jI
jX:
	if pk != 0 {
		goto jY
	}
	jJ = jH
jZ:
	Cg = m.G1
	if Cg == 0 {
		goto j0
	}
I:
	Ci = m.G1
	if Ci == 0 {
		goto j1
	}
J:
	Cs = m.G1
	if Cs == 1 {
		g = ac
		h = ad
		i = cu
		j = dL
		k = aj
		l = dM
		n = bs
		o = dN
		p = dO
		q = c
		r = dP
		s = bO
		t = dQ
		u = N
		v = L
		w = d
		x = dR
		y = J
		z = e
		A = O
		B = dS
		C = dT
		D = dU
		E = dV
		F = dW
		G = dX
		H = 47
		goto a
	}
	goto jL
jM:
	BT = m.G2
	BU = m.G2
	BV = *(*int32)(unsafe.Add(a, uint32(BU)))
	*(*int32)(unsafe.Add(a, uint32(BT))) = BV - 16
	BW = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(BW)))
	BX = *(*int32)(unsafe.Add(a, uint32(g9)))
	BY = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	B0 = *(*int32)(unsafe.Add(a, uint32(g9)+12))
	cv = BX
	o8 = B0
	o9 = BY
	pa = BZ
	goto jN
j2:
	Cj = m.G2
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	*(*int32)(unsafe.Add(a, uint32(Ck))) = 0
	Cl = m.G2
	Cm = m.G2
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	*(*int32)(unsafe.Add(a, uint32(Cl))) = Cn + 4
	Co = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = cv
	*(*int32)(unsafe.Add(a, uint32(ha)+4)) = jH
	*(*int32)(unsafe.Add(a, uint32(ha)+8)) = pf
	*(*int32)(unsafe.Add(a, uint32(ha)+12)) = jF
	Cp = m.G2
	Cq = m.G2
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	*(*int32)(unsafe.Add(a, uint32(Cp))) = Cr + 16
	goto J
jO:
	B2 = m.G2
	B3 = m.G2
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)))
	*(*int32)(unsafe.Add(a, uint32(B2))) = B4 - 4
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	pb = B7
	goto jP
jQ:
	B9 = *(*int32)(unsafe.Add(a, uint32(cv+20)))
	Ca = *(*int32)(unsafe.Add(a, uint32(cv+16)))
	pc = *(*int32)(unsafe.Add(a, uint32(cv)))
	pd = base.B2i32(uint32(pc&532676608) < 12582912)
	jF = Ca
	pe = 1
	pf = B9
	jG = pc
	goto jR
jS:
	jH = pe
	pi = jG
	goto jT
jU:
	pj = Cb
	goto jV
jW:
	pk = pj
	goto jX
jY:
	m.StepsLeft = b - 1
	Ce = Fn3462(m, cv)
	a = m.M
	b = m.StepsLeft
	Cf = m.G1
	if Cf == 1 {
		goto j2
	}
	jJ = Ce
	goto jZ
j0:
	if jJ < 0 {
		goto j3
	}
	Ch = *(*int32)(unsafe.Add(a, _consts[27]))
	if !(Ch <= jJ&16777215) {
	}
j3:
	goto I
j1:
	m.StepsLeft = b - 1
	Fn4506(m, jF)
	a = m.M
	b = m.StepsLeft
	goto J
eu:
	Cu = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(Cu)
	if J < 2 {
		goto K
	}
	if J == 0 {
		goto K
	}
	base.MemoryFill(m, bs, int32(0), J)
K:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = bs - bO
	*(*int32)(unsafe.Add(a, uint32(ac+16))) = bO
	if ac == 0 {
		cw = ac
		dY = ad
		dZ = cu
		d0 = dL
		d1 = aj
		d2 = dM
		d3 = bs
		d4 = dN
		d5 = dO
		d6 = dP
		d7 = bO
		d8 = dQ
		cx = dR
		d9 = dS
		ea = dT
		eb = dU
		ec = dV
		ed = dW
		ee = dX
		goto f
	}
	if ac&3 != 0 {
		cw = ac
		dY = ad
		dZ = cu
		d0 = dL
		d1 = aj
		d2 = dM
		d3 = bs
		d4 = dN
		d5 = dO
		d6 = dP
		d7 = bO
		d8 = dQ
		cx = dR
		d9 = dS
		ea = dT
		eb = dU
		ec = dV
		ed = dW
		ee = dX
		goto f
	}
	goto ev
ex:
	Cw = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = Cw&-405505 | 8192
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(cw+20))) = cx
	goto eA
eB:
	if cy == 0 {
		goto j4
	}
	if bP != 3145728 {
		goto j5
	}
j6:
	goto eC
j4:
	cz = bj
	bQ = 2
	cA = eg
	cB = cy
	cC = eh
	cD = ei
	cE = ej
	cF = ek
	cG = el
	cH = em
	cI = en
	cJ = bP
	cK = N
	cL = eo
	cM = d
	cN = ep
	cO = J
	cP = e
	cQ = O
	cR = eq
	cS = er
	cT = es
	cU = et
	cV = eu
	cW = ev
	goto b
j5:
	Cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bP | Cz&-3145729
	goto j6
eD:
	CB = m.G1
	if CB == 2 {
		goto j7
	}
	ew = bj
	ex = ef
j8:
	CI = m.G1
	if CI == 2 {
		goto j9
	}
	jK = 0
ka:
	CP = m.G1
	if ex != 0 {
		goto kb
	}
	pE = 1
kc:
	if pE != 0 {
		goto kd
	}
	hc = ew
ke:
	CU = m.G1
	if CU == 0 {
		goto kf
	}
	jM = ex
kg:
	CW = m.G1
	if base.B2i32(CW == 0)|base.B2i32(jK == 1) != 0 {
		goto kh
	}
	pI = hc
ki:
	CZ = m.G1
	if CZ == 0 {
		goto kj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	C9 = m.G1
	if C9 == 1 {
		g = bj
		h = ef
		i = eg
		j = cy
		k = eh
		l = ei
		n = ej
		o = ek
		p = el
		q = c
		r = em
		s = en
		t = bP
		u = N
		v = eo
		w = d
		x = ep
		y = J
		z = e
		A = O
		B = eq
		C = er
		D = es
		E = et
		F = eu
		G = ev
		H = 48
		goto a
	}
	pN = jN
	goto eE
j7:
	CC = m.G2
	CD = m.G2
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	*(*int32)(unsafe.Add(a, uint32(CC))) = CE - 8
	CF = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(CF)))
	CG = *(*int32)(unsafe.Add(a, uint32(pD)))
	CH = *(*int32)(unsafe.Add(a, uint32(pD)+4))
	ew = CG
	ex = CH
	goto j8
L:
	C0 = m.G2
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)))
	*(*int32)(unsafe.Add(a, uint32(C1))) = pL
	C2 = m.G2
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(C2))) = C4 + 4
	C5 = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pJ
	*(*int32)(unsafe.Add(a, uint32(pM)+4)) = pK
	C6 = m.G2
	C7 = m.G2
	C8 = *(*int32)(unsafe.Add(a, uint32(C7)))
	*(*int32)(unsafe.Add(a, uint32(C6))) = C8 + 8
	jN = 0
	goto m
j9:
	CJ = m.G2
	CK = m.G2
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	*(*int32)(unsafe.Add(a, uint32(CJ))) = CL - 4
	CM = m.G2
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	jK = CO
	goto ka
kb:
	pE = CP
	goto kc
kd:
	CQ = m.G1
	pF = 0
	if base.B2i32(CQ == pF)|base.B2i32(jK == pF) != 0 {
		goto kk
	}
	jL = ew
kl:
	CT = m.G1
	if CT == 0 {
		goto km
	}
	hc = jL
	goto ke
kk:
	pG = 0
	m.StepsLeft = b - 1
	CR = Fn3491(m, ew, pG)
	a = m.M
	b = m.StepsLeft
	CS = m.G1
	if CS == 1 {
		pJ = ew
		pK = ex
		pL = pG
		goto L
	}
	jL = CR
	goto kl
km:
	jN = jL
	goto m
kf:
	CV = *(*int32)(unsafe.Add(a, uint32(ex+68)))
	jM = CV & 16777215
	goto kg
kh:
	m.StepsLeft = b - 1
	CX = Fn3491(m, hc, jM)
	a = m.M
	b = m.StepsLeft
	pH = 1
	CY = m.G1
	if CY == pH {
		pJ = hc
		pK = jM
		pL = pH
		goto L
	}
	pI = CX
	goto ki
kj:
	jN = pI
	goto m
eF:
	pO = pN
	goto eG
eH:
	m.G0 = c + 1136
	m.StepsLeft = b
	return bQ
eJ:
	m.StepsLeft = b - 1
	Fn4506(m, hd)
	a = m.M
	b = m.StepsLeft
	Dd = *(*int32)(unsafe.Add(a, uint32(he+4)))
	*(*int32)(unsafe.Add(a, uint32(ey)+16)) = Dd
	De = *(*int32)(unsafe.Add(a, _consts[30]))
	hf = De
	hg = ey + 16
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn3887(m, hf, 16813307, hg)
	a = m.M
	b = m.StepsLeft
	Dg = m.G1
	if Dg == 1 {
		g = hf
		h = hg
		i = jO
		j = jP
		k = jQ
		l = jR
		n = jS
		o = jT
		p = jV
		q = ey
		r = jW
		s = hd
		t = jX
		u = jY
		v = jZ
		w = he
		x = j0
		y = j1
		z = j2
		A = j3
		B = j4
		C = j5
		D = j6
		E = j7
		F = j8
		G = j9
		H = 49
		goto a
	}
	goto eM
eN:
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	m.StepsLeft = b - 1
	Fn4506(m, kb)
	a = m.M
	b = m.StepsLeft
	Dj = *(*int32)(unsafe.Add(a, uint32(ka+4)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = Dj
	Dk = *(*int32)(unsafe.Add(a, _consts[30]))
	kc = Dk
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn3887(m, kc, 16813283, hh)
	a = m.M
	b = m.StepsLeft
	Dm = m.G1
	if Dm == 1 {
		g = kc
		h = ka
		i = pS
		j = pT
		k = pU
		l = pV
		n = pW
		o = pX
		p = pZ
		q = hh
		r = p0
		s = kb
		t = p1
		u = p2
		v = p3
		w = p4
		x = p5
		y = p6
		z = p7
		A = p8
		B = p9
		C = qa
		D = qb
		E = qc
		F = qd
		G = qe
		H = 50
		goto a
	}
	goto eS
eT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, mi, mj, mk, ml, mm, L, mn, mo, mp, mq, mr, ms, mt, mu, mv int32
	var mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, H, bH, dd, hH, hI int32
	var hJ, fl, a6, a7, fm, a8, N, O, A, B, C, D, E, F, G, mH int32
	var mI, mJ, mK, mL, mM, mN, e, mO, mP, hK, hL, mQ, mR, b, de, a9 int32
	var mS, hM, mT, mU, hN, hO, bn, bo, bp, mV, hP, hQ, mW, cg, bI, mX int32
	var ch, mY, mZ, hR, m0, fn, m1, df, dg, m2, m3, m4, fo, fp, m5, m6 int32
	var m7, m8, m9, na, bJ, nb, nc, nd, ne, nf, ng, ap, fq, fr, hS, ci int32
	var fs, nh, ni, nj, nk, nl, nm, nn, ft, no, hT, fu, cj, np, hU, fv int32
	var nq, hV, nr, ns, hW, nt, hX, nu, fw, fx, fy, fz, nv, hY, nw, nx int32
	var hZ, h0, h1, h2, h3, ny, nz, nA, nB, nC, nD, bK, nE, nF, nG, nH int32
	var h4, h5, nI, h6, nJ, h7, h8, h9, ia, ib, ic, nK, fA, id, nL, dh int32
	var di, dj, bL, bM, bN, bO, dk, bP, nM, ie, fB, nN, nO, nP, nQ, nR int32
	var ax, nS, nT, nU, nV, nW, nX, nY, nZ, n0, dl, fC, fD, fE, fF, fG int32
	var fH, fI, ig, n1, n2, n3, n4, n5, n6, n7, ih, n8, ii, bq, ij, n9 int32
	var oa, fJ, ik, il, dm, ob, im, oc, od, in, aq, oe, of, og, oh, oi int32
	var oj, ok, ol, ay, om, on, oo, io, op, bQ, oq, or, os, dn, ck, br int32
	var ot, ip, ou, ov, ow, ox, oy, fK, oz, oA, oB, do, cl, dp, oC, oD int32
	var oE, oF, oG, oH, oI, iq, oJ, oK, ir, oL, is, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, oU, fL, oV, oW, oX, oY, oZ, it, o0, iu, iv, iw, o1 int32
	var fM, fN, ix, iy, iz, iA, iB, fO, fP, o2, iC, bs, dq, iD, bR, cm int32
	var cn, co, cp, af, o3, dr, o4, o5, cq, o6, iE, iF, iG, iH, fQ, o7 int32
	var o8, o9, iI, iJ, iK, pa, iL, fR, fS, iM, fT, pb, iN, pc, cr, cs int32
	var ct, ds, cu, cv, cw, dt, du, pd, iO, fU, pe, pf, pg, ph, pi, az int32
	var pj, pk, pl, pm, pn, po, pp, pq, pr, dv, fV, fW, fX, fY, fZ, f0 int32
	var f1, iP, ps, pt, pu, pv, pw, px, py, iQ, pz, iR, bt, iS, pA, pB int32
	var f2, iT, iU, dw, pC, iV, pD, pE, iW, ar, pF, pG, pH, pI, pJ, pK int32
	var pL, pM, aA, pN, pO, pP, iX, pQ, f3, pR, J, ba, f4, iY, f5, cx int32
	var bb, bc, bd, pS, iZ, dx, bS, pT, pU, pV, V, pW, dy, pX, pY, dz int32
	var pZ, bT, i0, i1, i2, i3, i4, i5, i6, dA, dB, f6, dC, p0, i7, p1 int32
	var p2, p3, i8, p4, p5, i9, p6, dD, dE, dF, dG, p7, p8, p9, ja, jb int32
	var jc, jd, dH, je, qa, jf, qb, jg, qc, f7, jh, ji, jj, jk, qd, jl int32
	var jm, dI, dJ, dK, dL, bU, bV, bW, bX, bY, bZ, qe, jn, f8, qf, qg int32
	var qh, qi, qj, aB, qk, ql, qm, qn, qo, qp, qq, qr, qs, dM, f9, ga int32
	var gb, gc, gd, ge, gf, jo, qt, qu, qv, qw, qx, qy, qz, jp, qA, jq int32
	var bu, jr, qB, qC, gg, js, jt, dN, qD, ju, qE, qF, jv, as, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, aC, qO, qP, qQ, jw, qR, cy, qS, qT, qU int32
	var jx, jy, qV, jz, jA, jB, b0, cz, cA, dO, qW, qX, qY, dP, qZ, q0 int32
	var q1, ah, be, gh, bf, ai, gi, bg, gj, bh, bi, bj, bk, q2, jC, q3 int32
	var gk, cB, cC, q4, dQ, q5, q6, q7, gl, q8, q9, dR, jD, ra, jE, jF int32
	var jG, cD, jH, b1, rb, jI, jJ, jK, cE, cF, rc, rd, re, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, rf, I, aD, gm, dS, gn, gp int32
	var gq, gr, R, gs, gt, gu, rg, bv, aE, S, T, U, dT, dU, bw, bl int32
	var rh, bx, ri, jX, gv, gw, rj, rk, rl, ag, rm, rn, ro, cG, rp, jY int32
	var rq, rr, rs, dV, rt, jZ, ru, j0, dW, rv, cH, dX, j1, gx, j2, cI int32
	var dY, dZ, rw, rx, ry, bm, cJ, aj, ak, rz, j3, j4, j5, j6, d0, d1 int32
	var rA, rB, j7, rC, j8, d2, d3, cK, by, b2, rD, rE, rF, b3, b4, rG int32
	var j9, rH, rI, d4, rJ, gy, d5, d6, d7, d8, d9, rK, rL, rM, ka, kb int32
	var kc, kd, gz, rN, ke, rO, ea, eb, ec, ed, rP, rQ, rR, kf, kg, kh int32
	var ki, kj, ee, ef, rS, kk, cL, cM, eg, rT, rU, rV, gA, rW, kl, km int32
	var kn, ko, kp, gB, eh, gC, gD, rX, gE, rY, kq, d, X, kr, ks, gF int32
	var cN, gG, gH, Q, cO, gI, cP, rZ, kt, r0, cQ, ei, r1, ku, kv, r2 int32
	var kw, r3, cR, b5, bz, bA, bB, r4, r5, r6, kx, r7, gJ, r8, ky, kz int32
	var kA, kB, r9, kC, kD, kE, sa, kF, kG, b6, ej, cS, cT, cU, W, Y int32
	var Z, aa, ab, ac, ad, ae, sb, gK, sc, sd, se, sf, sg, aF, sh, si int32
	var sj, sk, sl, sm, sn, so, sp, ek, gL, gM, gN, gO, gP, gQ, gR, kH int32
	var sq, sr, ss, st, su, sv, sw, kI, sx, kJ, bC, kK, sy, sz, gS, kL int32
	var kM, el, sA, kN, sB, sC, kO, at, sD, sE, sF, sG, sH, sI, sJ, sK int32
	var aG, sL, sM, sN, kP, sO, em, sP, sQ, sR, sS, kQ, kR, sT, kS, kT int32
	var sU, kU, kV, sV, kW, kX, en, cV, eo, cW, al, am, an, ao, sW, gT int32
	var sX, sY, sZ, s0, s1, aH, s2, s3, s4, s5, s6, s7, s8, s9, ta, ep int32
	var gU, gV, gW, gX, gY, gZ, g0, kY, tb, tc, td, te, tf, tg, th, kZ int32
	var ti, k0, bD, k1, tj, tk, g1, k2, k3, eq, tl, k4, tm, tn, k5, au int32
	var to, tp, tq, tr, ts, tt, tu, tv, aI, tw, tx, ty, k6, tz, aJ, tA int32
	var g2, k7, g3, cX, aK, tB, k8, k9, er, tC, tD, la, cY, tE, lb, lc int32
	var ld, le, cZ, tF, tG, tH, tI, c0, tJ, lf, tK, tL, tM, tN, lg, tO int32
	var es, et, eu, ev, tP, tQ, tR, lh, li, lj, lk, ll, ew, tS, lm, c1 int32
	var c2, ex, tT, tU, tV, g4, tW, g5, ln, lo, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, tX, tY, ey, b7, tZ, lp, t0, t1 int32
	var t2, t3, t4, hk, t5, t6, t7, ez, c3, eA, t8, t9, ua, ub, uc, ud int32
	var ue, lq, uf, ug, lr, uh, ls, ui, uj, uk, ul, um, un, uo, up, uq int32
	var hl, ur, us, ut, uu, uv, lt, eB, lu, bE, bF, eC, eD, c4, eE, c5 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, uw, lv, c6, c7, ux, uy, lw, uz int32
	var lx, c8, c9, da, db, eF, uA, uB, uC, eG, eH, eI, eJ, eK, uD, uE int32
	var uF, ly, lz, lA, lB, hm, uG, lC, uH, eL, eM, eN, eO, uI, uJ, uK int32
	var lD, lE, hn, ho, hp, hq, aL, hr, uL, lF, uM, lG, lH, lI, uN, hs int32
	var ht, lJ, lK, lL, lM, lN, eP, hu, eQ, lO, uO, lP, lQ, uP, lR, uQ int32
	var uR, lS, uS, lT, lU, lV, eR, eS, eT, eU, eV, eW, eX, hv, eY, hw int32
	var uT, hx, uU, uV, uW, uX, uY, aM, uZ, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, eZ, hy, hz, hA, hB, hC, hD, hE, lW, u8, u9, va, vb, vc, vd int32
	var ve, lX, vf, lY, bG, lZ, vg, vh, hF, l3, l4, e0, vi, l5, vj, vk int32
	var l6, av, vl, vm, vn, vo, vp, vq, vr, vs, aN, vt, vu, vv, l7, vw int32
	var l8, aO, aP, aQ, aw, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, vx, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, vy, l9, vz, vA, vB, vC, vD, vE int32
	var vF, ma, vG, vH, vI, vJ, vK, vL, vM, mb, vN, vO, hG, vP, mc, md int32
	var vQ, vR, vS, vT, vU, vV, vW, vX, me, vY, vZ, v0, v1, v2, v3, v4 int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, v5, v6, v7, v8, v9, wa, P, wb, wc, wd int32
	var we, mf, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws int64
	var wt, wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, mg int64
	var mh, wI, dc, wJ, wK, wL, wM, wN, wO, wP, wQ, fk, wR, wS, wT, wU int64
	var wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8 int64
	_ = vQ
	K = 0
	mi = m.G1
	if mi == 2 {
		goto B
	}
	H = l0
	bH = l1
	dd = l2
	hH = K
	hI = K
	hJ = K
	fl = K
	a6 = K
	a7 = K
	fm = K
	a8 = K
	N = K
	O = K
	A = K
	B = K
	C = K
	D = K
	E = K
	F = K
	G = K
C:
	mH = m.G1
	if mH == 2 {
		goto D
	}
	e = K
E:
	mO = m.G1
	if mO == 0 {
		goto F
	}
	b = hH
	de = hI
	a9 = hJ
G:
	mS = m.G1
	hM = 0
	if base.B2i32(mS == hM)|base.B2i32(e == hM) != 0 {
		goto H
	}
I:
	mU = m.G1
	if mU == 0 {
		goto J
	}
	bn = de
	bo = fl
	bp = fm
K:
	mV = m.G1
	if mV == 0 {
		goto L
	}
	cg = bH
	bI = dd
M:
	mX = m.G1
	if mX == 0 {
		goto N
	}
	ch = cg
O:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(e == 1) != 0 {
		goto P
	}
	fn = bn
Q:
	m1 = m.G1
	if m1 == 0 {
		aO = H
		aP = ch
		aQ = bI
		aw = fn
		aR = a9
		aS = bo
		aT = a6
		aU = a7
		aV = bp
		aW = a8
		aX = N
		aY = O
		aZ = A
		a0 = B
		a1 = C
		a2 = D
		a3 = E
		a4 = F
		a5 = G
		goto b
	}
	df = ch
	dg = fn
R:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
T:
	m4 = m.G1
	if m4 == 0 {
		h4 = df
		h5 = dg
		goto U
	}
	fo = df
	fp = dg
V:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
X:
	h4 = fo
	h5 = fp
U:
	nI = m.G1
	if nI == 0 {
		goto Y
	}
	dh = h4
	di = bI
	dj = h5
	bL = a9
	bM = bo
	bN = a6
	bO = a7
	dk = bp
	bP = a8
Z:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(e == 4) != 0 {
		goto aa
	}
	bQ = dj
ab:
	oq = m.G1
	if oq == 0 {
		goto ac
	}
	dn = dh
	ck = di
	br = dk
ad:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
af:
	oZ = m.G1
	if oZ == 0 {
		goto ag
	}
	bs = dn
	dq = ck
	iD = bQ
	bR = bL
	cm = bM
	cn = bN
	co = bO
	cp = br
	af = bP
ah:
	o3 = m.G1
	if o3 != 0 {
		goto ai
	}
	dr = base.B2i32(bR&1 == 0)
aj:
	o4 = m.G1
	if o4 == 0 {
		goto ak
	}
	cq = dr
al:
	o6 = m.G1
	if o6 == 0 {
		goto am
	}
	fQ = dq
an:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
ap:
	o9 = m.G1
	if o9 == 0 {
		goto aq
	}
	cr = H
	cs = bs
	ct = fQ
	ds = cq
	cu = bR
	cv = cm
	cw = cn
	dt = co
	du = cp
ar:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	f3 = ds
at:
	pR = m.G1
	if pR == 0 {
		aO = cr
		aP = cs
		aQ = ct
		aw = f3
		aR = cu
		aS = cv
		aT = cw
		aU = dt
		aV = du
		aW = af
		aX = N
		aY = O
		aZ = A
		a0 = B
		a1 = C
		a2 = D
		a3 = E
		a4 = F
		a5 = G
		goto b
	}
	J = cr
	ba = cs
	f4 = ct
	iY = f3
	f5 = cu
	cx = cv
	bb = cw
	bc = dt
	bd = du
au:
	pS = m.G1
	if pS == 0 {
		goto av
	}
	dx = f4
	bS = iY
aw:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	V = f5
ay:
	pW = m.G1
	if pW != 0 {
		goto az
	}
	dy = base.B2i32(V == 0)
aA:
	pX = m.G1
	if pX == 0 {
		goto aB
	}
	dz = dy
aC:
	pZ = m.G1
	if pZ == 0 {
		goto aD
	}
	dA = ba
	dB = dz
	f6 = bS
	dC = cx
aE:
	p0 = m.G1
	if dA != 0 {
		goto aF
	}
	i7 = 1
aG:
	if i7 != 0 {
		goto aH
	}
aI:
	p5 = m.G1
	if p5 == 0 {
		goto aJ
	}
	dD = dA
	dE = dB
	dF = f6
	dG = dC
aK:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
aM:
	p9 = m.G1
	if p9 == 0 {
		goto aN
	}
	jb = dD
aO:
	jc = jb
	jd = dE
	dH = dF
	je = dG
aP:
	qa = m.G1
	if qa == 0 {
		goto aQ
	}
	dI = jc
	dJ = jd
	dK = dH
	dL = je
	bU = bb
	bV = bc
	bW = bd
	bX = af
	bY = N
	bZ = O
aR:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(e == 11) != 0 {
		goto aS
	}
	cy = dK
aT:
	qS = m.G1
	if qS == 0 {
		goto aU
	}
	b0 = dI
	cz = dJ
	cA = V
	dO = dL
aV:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(e == 12) != 0 {
		goto aW
	}
	dP = J
aX:
	qZ = m.G1
	if qZ == 0 {
		goto aY
	}
	ah = dP
	be = b0
	gh = cz
	bf = cy
	ai = cA
	gi = dO
	bg = bU
	gj = bV
	bh = bW
	bi = bX
	bj = bY
	bk = bZ
f:
	q2 = m.G1
	if q2 == 0 {
		goto aZ
	}
	gk = gh
	cB = gi
	cC = gj
a0:
	q4 = m.G1
	if q4 == 0 {
		goto a1
	}
	dQ = gk
a2:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(e == 13) != 0 {
		goto a3
	}
	gl = dQ
a4:
	q8 = m.G1
	if q8 == 0 {
		goto a5
	}
	jE = gl
	jF = cB
	jG = cC
a6:
	cD = jE
	jH = jF
	b1 = jG
a7:
	rb = m.G1
	if rb == 0 {
		goto a8
	}
	cE = cD
	cF = jH
a9:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(e == 14) != 0 {
		goto ba
	}
bb:
	re = m.G1
	if re == 0 {
		I = ah
		aD = be
		gm = cE
		dS = bf
		gn = ai
		gp = cF
		gq = bg
		gr = b1
		R = bh
		gs = bi
		gt = bj
		gu = bk
		goto g
	}
	jL = ah
	jM = be
	jN = cE
	jO = bf
	jP = ai
	jQ = cF
	jR = bg
	jS = b1
	jT = bh
	jU = bi
	jV = bj
	jW = bk
bc:
	rf = m.G1
	if rf == 0 {
		goto bd
	}
be:
	I = jL
	aD = jM
	gm = jN
	dS = jO
	gn = jP
	gp = jQ
	gq = jR
	gr = jS
	R = jT
	gs = jU
	gt = jV
	gu = jW
g:
	rg = m.G1
	if rg == 0 {
		goto bf
	}
	bv = gm
	aE = gp
	S = gr
	T = gs
	U = gt
bg:
	dT = dS
	dU = gn
	bw = gq
	bl = gu
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rh = m.G1
	if rh == 0 {
		goto bh
	}
	gv = dT
	gw = dU
bi:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(e == 15) != 0 {
		goto bj
	}
	ag = gv
bk:
	rm = m.G1
	if rm == 0 {
		goto bl
	}
	cG = gw
bm:
	rp = m.G1
	if cG != 0 {
		goto bn
	}
	jY = 1
bo:
	if jY == 0 {
		dW = cG
		goto h
	}
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(e == 16) != 0 {
		goto bp
	}
	dV = cG
bq:
	rt = m.G1
	if rt == 0 {
		goto br
	}
	j0 = dV
bs:
	dW = j0
h:
	rv = m.G1
	if rv == 0 {
		goto bt
	}
	cI = dW
	dY = bw
	dZ = bl
bu:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(e == 17) != 0 {
		goto bv
	}
bw:
	ry = m.G1
	if ry == 0 {
		dT = ag
		dU = cI
		bw = dY
		bl = dZ
		goto c
	}
	bm = ag
	cJ = cI
	aj = dY
	ak = dZ
i:
	rz = m.G1
	if rz == 0 {
		goto bx
	}
	d0 = aD
	d1 = bv
by:
	rA = m.G1
	if rA == 0 {
		goto bz
	}
	d2 = d0
	d3 = d1
	cK = bm
	by = cJ
	b2 = aE
bA:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(e == 18) != 0 {
		goto bB
	}
bC:
	rF = m.G1
	if rF == 0 {
		goto bD
	}
	b3 = d2
	b4 = d3
bE:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(e == 19) != 0 {
		goto bF
	}
	d4 = cK
bG:
	rJ = m.G1
	if rJ == 0 {
		goto bH
	}
	d5 = b3
	d6 = b4
	d7 = d4
	d8 = by
	d9 = b2
bI:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(e == 20) != 0 {
		goto bJ
	}
bK:
	rM = m.G1
	if rM == 0 {
		kh = d5
		ki = d6
		kj = d7
		ee = d8
		ef = d9
		goto bL
	}
	ka = d5
	kb = d6
	kc = d7
	kd = d8
	gz = d9
bM:
	rN = m.G1
	if rN == 0 {
		goto bN
	}
	ea = ka
	eb = kb
	ec = kc
	ed = kd
bO:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(e == 21) != 0 {
		goto bP
	}
bQ:
	rR = m.G1
	if rR == 0 {
		goto bR
	}
	kg = ea
bS:
	kh = kg
	ki = eb
	kj = ec
	ee = ed
	ef = gz
bL:
	rS = m.G1
	if rS == 0 {
		goto bT
	}
	cL = kh
	cM = ki
	eg = kj
bU:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(e == 22) != 0 {
		goto bV
	}
	gA = eg
bW:
	rW = m.G1
	if rW == 0 {
		goto bX
	}
	kn = I
bY:
	ko = kn
	kp = cL
	gB = cM
	eh = gA
	gC = ee
	gD = ef
bZ:
	rX = m.G1
	if rX == 0 {
		goto b0
	}
	d = ko
	X = kp
	kr = gB
	ks = eh
	gF = gC
	cN = gD
	gG = aj
	gH = S
	Q = R
	cO = T
	gI = U
	cP = ak
b1:
	rZ = m.G1
	if rZ == 0 {
		goto b2
	}
	cQ = kr
	ei = ks
b3:
	r1 = m.G1
	if r1 == 0 {
		goto b4
	}
	cR = ei
	b5 = gF
	bz = gG
	bA = gH
	bB = gI
b5:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(e == 23) != 0 {
		goto b6
	}
b7:
	r6 = m.G1
	if r6 == 0 {
		goto b8
	}
	b6 = cQ
	ej = cR
	cS = b5
	cT = cN
	cU = cO
	W = cP
	Y = A
	Z = B
	aa = C
	ab = D
	ac = E
	ad = F
	ae = G
b9:
	sb = m.G1
	if base.B2i32(sb == 0)|base.B2i32(e == 24) != 0 {
		goto ca
	}
	em = ej
cb:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(e == 25) != 0 {
		goto cc
	}
cd:
	sR = m.G1
	if sR == 0 {
		goto ce
	}
	en = b6
	cV = em
	eo = cS
	cW = cT
	al = bz
	am = bA
	an = cU
	ao = bB
cf:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(e == 26) != 0 {
		goto cg
	}
	aJ = eo
ch:
	tA = m.G1
	if tA == 0 {
		goto ci
	}
	g3 = en
	cX = cV
	aK = cW
cj:
	tB = m.G1
	if tB == 0 {
		goto ck
	}
	er = g3
cl:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(e == 27) != 0 {
		goto cm
	}
cn:
	la = er
	cY = cX
co:
	tE = m.G1
	if tE == 0 {
		goto cp
	}
	cZ = la
cq:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(e == 28) != 0 {
		goto cr
	}
cs:
	tH = m.G1
	if tH == 0 {
		goto ct
	}
	c0 = X
cu:
	tJ = m.G1
	if c0 != 0 {
		goto cv
	}
	lf = 1
cw:
	if lf != 0 {
		goto cx
	}
cy:
	tN = m.G1
	if tN == 0 {
		goto cz
	}
	es = c0
	et = cZ
	eu = cY
	ev = aJ
cA:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(e == 30) != 0 {
		goto cB
	}
cC:
	tR = m.G1
	if tR == 0 {
		goto cD
	}
	li = es
cE:
	lj = li
	lk = et
	ll = eu
	ew = ev
cF:
	tS = m.G1
	if tS == 0 {
		goto cG
	}
	c1 = lj
	c2 = lk
	ex = ll
cH:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(e == 31) != 0 {
		goto cI
	}
	g4 = ex
cJ:
	tW = m.G1
	if tW == 0 {
		aO = d
		aP = c1
		aQ = c2
		aw = g4
		aR = ew
		aS = aK
		aT = al
		aU = am
		aV = Q
		aW = an
		aX = ao
		aY = W
		aZ = Y
		a0 = Z
		a1 = aa
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = ae
		goto b
	}
	g5 = c1
	ln = c2
	lo = g4
	g6 = ew
	g7 = aK
	g8 = al
	g9 = am
	ha = an
	hb = ao
	hc = W
	hd = Y
	he = Z
	hf = aa
	hg = ab
	hh = ac
	hi = ad
	hj = ae
cK:
	tX = m.G1
	if tX == 0 {
		goto cL
	}
	ey = ln
	b7 = lo
cM:
	tZ = m.G1
	if base.B2i32(tZ == 0)|base.B2i32(e == 32) != 0 {
		goto cN
	}
cO:
	uv = m.G1
	if uv != 0 {
		goto cP
	}
	lt = b7
cQ:
	eB = g5
	lu = ey
	bE = b7
	bF = lt
	eC = g7
	eD = g8
	c4 = g9
	eE = ha
	c5 = hb
	b8 = hc
	b9 = hd
	ca = he
	cb = hf
	cc = hg
	cd = hh
	ce = hi
	cf = hj
cR:
	uw = m.G1
	if uw == 0 {
		goto cS
	}
	c6 = eB
	c7 = lu
cT:
	ux = m.G1
	if ux == 0 {
		goto cU
	}
	c8 = c6
	c9 = c7
	da = eC
	db = eD
	eF = eE
cV:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(e == 33) != 0 {
		goto cW
	}
cX:
	uC = m.G1
	if uC == 0 {
		goto cY
	}
	eG = c8
	eH = c9
	eI = da
	eJ = db
	eK = eF
cZ:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(e == 34) != 0 {
		goto c0
	}
c1:
	uF = m.G1
	if uF == 0 {
		hn = eG
		ho = eH
		hp = eI
		hq = eJ
		aL = Q
		hr = eK
		goto j
	}
	ly = eG
	lz = eH
	lA = eI
	lB = eJ
	hm = eK
c2:
	uG = m.G1
	if uG == 0 {
		goto c3
	}
	eL = ly
	eM = lz
	eN = lA
	eO = lB
c4:
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(e == 35) != 0 {
		goto c5
	}
c6:
	uK = m.G1
	if uK == 0 {
		goto c7
	}
	lE = eM
c8:
	hn = eL
	ho = lE
	hp = eN
	hq = eO
	aL = Q
	hr = hm
j:
	uL = m.G1
	if uL == 0 {
		goto c9
	}
	eR = d
	eS = hn
	eT = ho
	eU = bE
	eV = bF
	eW = hp
	eX = hq
	hv = c4
	eY = hr
	hw = c5
da:
	uT = m.G1
	if base.B2i32(uT == 0)|base.B2i32(e == 36) != 0 {
		goto db
	}
	l8 = eU
dc:
	aO = eR
	aP = eS
	aQ = eT
	aw = l8
	aR = eV
	aS = eW
	aT = eX
	aU = hv
	aV = aL
	aW = eY
	aX = hw
	aY = b8
	aZ = b9
	a0 = ca
	a1 = cb
	a2 = cc
	a3 = cd
	a4 = ce
	a5 = cf
b:
	vx = m.G1
	if vx == 0 {
		goto dd
	}
	e1 = aO
	e2 = aP
	e3 = aQ
	e4 = aw
	e5 = aR
	e6 = aS
	e7 = aT
	e8 = aU
	e9 = aV
	fa = aW
	fb = aX
	fc = aY
	fd = aZ
	fe = a0
	ff = a1
	fg = a2
	fh = a3
	fi = a4
	fj = a5
d:
	vy = m.G1
	if base.B2i32(vy == 0)|base.B2i32(e == 37) != 0 {
		goto de
	}
df:
	v4 = m.G1
	if v4 == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 80
	mm = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(mm)))
	mn = *(*int32)(unsafe.Add(a, uint32(L)))
	mo = *(*int32)(unsafe.Add(a, uint32(L)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(L)+16))
	mr = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(L)+24))
	mt = *(*int32)(unsafe.Add(a, uint32(L)+28))
	mu = *(*int32)(unsafe.Add(a, uint32(L)+32))
	mv = *(*int32)(unsafe.Add(a, uint32(L)+36))
	mw = *(*int32)(unsafe.Add(a, uint32(L)+40))
	mx = *(*int32)(unsafe.Add(a, uint32(L)+44))
	my = *(*int32)(unsafe.Add(a, uint32(L)+48))
	mz = *(*int32)(unsafe.Add(a, uint32(L)+52))
	mA = *(*int32)(unsafe.Add(a, uint32(L)+56))
	mB = *(*int32)(unsafe.Add(a, uint32(L)+60))
	mC = *(*int32)(unsafe.Add(a, uint32(L)+64))
	mD = *(*int32)(unsafe.Add(a, uint32(L)+68))
	mE = *(*int32)(unsafe.Add(a, uint32(L)+72))
	mF = *(*int32)(unsafe.Add(a, uint32(L)+76))
	mG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	H = mn
	bH = mG
	dd = mo
	hH = mp
	hI = mq
	hJ = mr
	fl = ms
	a6 = mt
	a7 = mu
	fm = mv
	a8 = mw
	N = mx
	O = my
	A = mz
	B = mA
	C = mB
	D = mC
	E = mD
	F = mE
	G = mF
	goto C
a:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = z
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(P))) = f
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = y
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 80
	m.StepsLeft = c
	return 0
D:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	e = mN
	goto E
F:
	mP = m.G0
	hK = mP - 320
	m.G0 = hK
	hL = *(*int32)(unsafe.Add(a, uint32(H+112)))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+8)))
	mR = *(*int32)(unsafe.Add(a, uint32(hL)))
	b = hK
	de = mR
	a9 = mQ
	goto G
H:
	m.StepsLeft = c - 1
	Fn9258(m, H)
	a = m.M
	c = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		f = H
		g = bH
		h = dd
		i = de
		j = a9
		k = fl
		l = a6
		n = a7
		o = fm
		p = a8
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 0
		goto a
	}
	goto I
J:
	hN = *(*int32)(unsafe.Add(a, uint32(H+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hN
	hO = H + 184
	we = *(*int64)(unsafe.Add(a, uint32(hO)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = we
	bn = base.B2i32(de == 6)
	bo = hN
	bp = hO
	goto K
L:
	if bn != 0 {
		bs = bH
		dq = dd
		iD = bn
		bR = a9
		cm = bo
		cn = a6
		co = a7
		cp = bp
		af = a8
		goto ah
	}
	hP = H + 44
	if bH != 0 {
		goto dh
	}
	hQ = 2
di:
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	mW = *(*int32)(unsafe.Add(a, uint32(H+196)))
	cg = mW - 6
	bI = hP
	goto M
dh:
	hQ = bH
	goto di
N:
	switch cg {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 20, 35, 39, 57, 63, 65, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 87, 88, 89, 90, 91, 92, 94, 95, 96, 97, 98, 99, 100, 102, 104, 106, 107, 108, 109, 118, 122:
		df = cg
		dg = bn
		goto R
	default:
		fo = cg
		fp = bn
		goto V
	case 12, 14, 19, 21, 22, 23, 29, 30, 32, 49, 50, 52, 58, 59, 60, 113, 114, 115, 116, 119, 126, 136, 141, 143, 145, 151, 152, 156, 157, 158, 159, 160:
	}
	ch = b + 272
	goto O
P:
	m.StepsLeft = c - 1
	mZ = Fn9403(m, H, ch, 0)
	a = m.M
	c = m.StepsLeft
	hR = 1
	m0 = m.G1
	if m0 == hR {
		f = H
		g = ch
		h = bI
		i = bn
		j = a9
		k = bo
		l = a6
		n = a7
		o = bp
		p = a8
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = hR
		goto a
	}
	fn = mZ
	goto Q
S:
	m.StepsLeft = c - 1
	Fn9258(m, H)
	a = m.M
	c = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		f = H
		g = df
		h = bI
		i = dg
		j = a9
		k = bo
		l = a6
		n = a7
		o = bp
		p = a8
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 2
		goto a
	}
	goto T
W:
	m6 = m.G1
	if m6 == 2 {
		goto dj
	}
	ap = H
	fq = K
	fr = 69
	hS = K
	ci = 124
	fs = 275
dk:
	nh = m.G1
	if nh == 2 {
		goto dl
	}
	ft = K
dm:
	no = m.G1
	if no == 0 {
		goto dn
	}
	fu = fr
	cj = hS
do:
	np = m.G1
	if np|fu == 0 {
		goto dp
	}
	fv = fu
dq:
	nq = m.G1
	hV = 0
	if base.B2i32(nq == hV)|base.B2i32(ft == hV) != 0 {
		goto dr
	}
ds:
	ns = m.G1
	if ns == 0 {
		goto e
	}
	hW = fv
dt:
	nt = m.G1
	if nt == 0 {
		goto du
	}
	fw = fq
	fx = hW
	fy = cj
	fz = ci
dv:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(ft == 1) != 0 {
		goto dw
	}
dx:
	nx = m.G1
	if nx == 0 {
		goto dy
	}
e:
	nH = m.G1
	if nH == 1 {
		f = H
		g = fo
		h = bI
		i = fp
		j = a9
		k = bo
		l = a6
		n = a7
		o = bp
		p = a8
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 3
		goto a
	}
	goto X
dj:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 24
	na = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	nc = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	ng = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	ap = nb
	fq = ng
	fr = nc
	hS = nf
	ci = nd
	fs = ne
	goto dk
k:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = h3
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ap
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = h2
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = fs
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = h1
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = hZ
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 24
	goto e
dl:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	ft = nn
	goto dm
dn:
	hT = *(*int32)(unsafe.Add(a, uint32(ap+196)))
	fu = base.B2i32(hT == fr)
	cj = hT
	goto do
dp:
	hU = base.B2i32(cj != ci)
	if cj != ci {
		hW = hU
		goto dt
	}
	fv = hU
	goto dq
dr:
	m.StepsLeft = c - 1
	Fn9258(m, ap)
	a = m.M
	c = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		hZ = fq
		h0 = fv
		h1 = cj
		h2 = ci
		h3 = 0
		goto k
	}
	goto ds
du:
	hX = *(*int32)(unsafe.Add(a, uint32(ap+192)))
	nu = *(*int32)(unsafe.Add(a, uint32(ap+172)))
	fw = hX - nu
	fx = hX
	fy = ap + 276
	fz = ap + 4
	goto dv
dw:
	m.StepsLeft = c - 1
	Fn9114(m, fz, fy, fw, 0, fs)
	a = m.M
	c = m.StepsLeft
	hY = 1
	nw = m.G1
	if nw == hY {
		hZ = fw
		h0 = fx
		h1 = fy
		h2 = fz
		h3 = hY
		goto k
	}
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(ap+184))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap+188))) = fx
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 18097944
	h6 = H + 28
	nJ = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = nJ + 1
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7
	mf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mf
	h8 = H + 192
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = H + 188
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h9 - ib
	ic = *(*int32)(unsafe.Add(a, uint32(H+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ib - ic
	nK = *(*int32)(unsafe.Add(a, uint32(b)+280))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = nK - fA
	id = fA - ic
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h9 - fA
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = id
	nL = *(*int32)(unsafe.Add(a, uint32(H)))
	wf = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = wf
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wi
	dh = h7
	di = ia
	dj = nL
	bL = h8
	bM = b + 240
	bN = b + 232
	bO = b + 216
	dk = b + 208
	bP = b + 224
	goto Z
aa:
	ie = 2
	fB = 0
	nN = m.G1
	if nN == ie {
		goto dz
	}
	dl = dj
	fC = dh
	fD = ie
	fE = bM
	fF = bN
	fG = bP
	fH = bO
	fI = dk
	ig = fB
dA:
	n1 = m.G1
	if n1 == 2 {
		goto dB
	}
	ih = fB
dC:
	n8 = m.G1
	if n8 == 0 {
		goto dD
	}
	bq = ig
	ij = fB
dE:
	n9 = m.G1
	if n9 == 0 {
		goto dF
	}
dG:
	ob = m.G1
	im = 0
	if base.B2i32(ob == im)|base.B2i32(ih == im) != 0 {
		goto dH
	}
	in = bq
dI:
	aq = in
dJ:
	oe = m.G1
	if oe == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	op = m.G1
	if op == 1 {
		f = H
		g = dh
		h = di
		i = dj
		j = bL
		k = bM
		l = bN
		n = bO
		o = dk
		p = bP
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 4
		goto a
	}
	bQ = io
	goto ab
dz:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 36
	nR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(ax)))
	nT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	nV = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	nY = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	nZ = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	n0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dl = nS
	fC = n0
	fD = nT
	fE = nU
	fF = nV
	fG = nW
	fH = nX
	fI = nY
	ig = nZ
	goto dA
dL:
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = 0
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 4
	ol = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = dl
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = fD
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = fG
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = fH
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = fI
	*(*int32)(unsafe.Add(a, uint32(ay)+32)) = bq
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 36
	io = 0
	goto l
dB:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	ih = n7
	goto dC
dD:
	ii = *(*int32)(unsafe.Add(a, uint32(dl)))
	bq = ii
	ij = base.B2i32(ii == 0)
	goto dE
dF:
	if ij != 0 {
		goto m
	}
	oa = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	fJ = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	ik = oa - fJ
	il = bq + fJ
	dm = (-12 - il) & 3
	if uint32(ik) < uint32(dm) {
		goto m
	}
	if !(uint32(ik-dm) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bq+8))) = dm + fJ + 48
		aq = dm + (il + 12)
		goto dJ
	}
m:
	goto dG
dH:
	m.StepsLeft = c - 1
	oc = Fn9069(m, dl, 48, 4)
	a = m.M
	c = m.StepsLeft
	od = m.G1
	if od == 1 {
		goto dL
	}
	in = oc
	goto dI
dK:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fC
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(fD)
	of = 144
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(of)
	wj = *(*int64)(unsafe.Add(a, uint32(fI)))
	*(*int64)(unsafe.Add(a, uint32(aq)+40)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(fH)))
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(fG)))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(fF)))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = wn
	io = aq
	goto l
ac:
	or = *(*int32)(unsafe.Add(a, uint32(di)))
	os = *(*int32)(unsafe.Add(a, uint32(bL)))
	dn = or
	ck = os
	br = bQ + 40
	goto ad
ae:
	ip = 0
	ou = m.G1
	if ou == 2 {
		goto dM
	}
	do = br
	cl = dn
	dp = ck
dN:
	oC = m.G1
	if oC == 2 {
		goto dO
	}
	iq = ip
dP:
	oJ = m.G1
	oK = m.G1
	if oK != 0 {
		goto dQ
	}
	ir = base.B2i32(uint32(cl) <= uint32(dp))
dR:
	if base.B2i32(oJ == 0)&ir == 0 {
		goto dS
	}
dT:
	oO = m.G1
	if oO == 0 {
		goto dU
	}
n:
	oY = m.G1
	if oY == 1 {
		f = H
		g = dn
		h = ck
		i = bQ
		j = bL
		k = bM
		l = bN
		n = bO
		o = br
		p = bP
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 5
		goto a
	}
	goto af
dM:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 12
	oy = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(fK)))
	oA = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	do = oz
	cl = oA
	dp = oB
	goto dN
dV:
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = 0
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT + 4
	oU = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = do
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(fL)+8)) = dp
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 12
	goto n
dO:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	iq = oI
	goto dP
dQ:
	ir = ip
	goto dR
dS:
	oL = m.G1
	is = 0
	if base.B2i32(oL == is)|base.B2i32(iq == is) != 0 {
		goto dW
	}
dX:
	oN = m.G1
	if oN == 0 {
		goto dY
	}
	goto dT
dW:
	m.StepsLeft = c - 1
	Fn9640(m, 16891544, 16906600, 10, 16794061)
	a = m.M
	c = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		goto dV
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(do))) = cl
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dp - cl
	goto n
ag:
	it = *(*int32)(unsafe.Add(a, uint32(H+456)))
	if it != 0 {
		goto dZ
	}
	iv = 0
	iw = *(*int32)(unsafe.Add(a, uint32(br+4)))
	if iw == iv {
		goto d0
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(br)))
	fM = o1
	fN = iw - 1
d1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ix = int32(*(*int8)(unsafe.Add(a, uint32(fM))))
	iy = 0
	if ix < iy {
		goto d2
	}
	iz = 1
	if fN != 0 {
		fM = fM + iz
		fN = fN - iz
		goto d1
	}
d2:
	iA = base.B2i32(iy <= ix)
d3:
	if iA != 0 {
		goto d4
	}
	iB = iv
d5:
	fO = iB
o:
	fP = bQ + 2
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	iC = fO | o2
	*(*uint16)(unsafe.Add(a, uint32(fP))) = uint16(iC)
	aO = iC
	aP = fP
	aQ = ck
	aw = bQ
	aR = bL
	aS = bM
	aT = bN
	aU = bO
	aV = br
	aW = bP
	aX = N
	aY = O
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
dZ:
	if it == 18089760 {
		fO = 4
		goto o
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(H+336)))
	if o0 == 18089772 {
		goto d6
	}
	iu = 0
d7:
	fO = iu
	goto o
d6:
	iu = 8
	goto d7
d0:
	iA = 1
	goto d3
d4:
	iB = 16
	goto d5
ai:
	dr = iD
	goto aj
ak:
	if dr != 0 {
		d = H
		X = bs
		kr = dq
		ks = dr
		gF = bR
		cN = cm
		gG = cn
		gH = co
		Q = cp
		cO = af
		gI = N
		cP = O
		goto b1
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(H+196)))
	cq = base.B2i32(o5 != 155)
	goto al
am:
	if cq != 0 {
		J = H
		ba = bs
		f4 = dq
		iY = cq
		f5 = bR
		cx = cm
		bb = cn
		bc = co
		bd = cp
		goto au
	}
	iE = 0
	iF = base.B2i32(bs == iE)
	if iF == iE {
		goto d8
	}
	iH = iF
d9:
	fQ = iH
	goto an
d8:
	iG = H + 44
	*(*int32)(unsafe.Add(a, uint32(iG))) = bs
	iH = iG
	goto d9
ao:
	m.StepsLeft = c - 1
	Fn9258(m, H)
	a = m.M
	c = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		f = H
		g = bs
		h = fQ
		i = cq
		j = bR
		k = cm
		l = cn
		n = co
		o = cp
		p = af
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 6
		goto a
	}
	goto ap
aq:
	iI = *(*int32)(unsafe.Add(a, uint32(H+188)))
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 18097944
	iK = H + 28
	pa = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = pa + 1
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL
	fR = *(*int32)(unsafe.Add(a, uint32(H+192)))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fR - fS
	iM = *(*int32)(unsafe.Add(a, uint32(H+172)))
	fT = fS - iM
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fT
	pb = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = pb - fS
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iJ
	iN = iI - iM
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fR - iI
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iN
	pc = *(*int32)(unsafe.Add(a, uint32(H)))
	wo = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ws
	cr = pc
	cs = b + 40
	ct = b + 32
	ds = b + 24
	cu = iL
	cv = b + 16
	cw = b + 8
	dt = fT
	du = fR
	goto ar
as:
	iO = 2
	fU = 0
	pe = m.G1
	if pe == iO {
		goto ea
	}
	dv = cr
	fV = cu
	fW = iO
	fX = cs
	fY = ct
	fZ = ds
	f0 = cv
	f1 = cw
	iP = fU
eb:
	ps = m.G1
	if ps == 2 {
		goto ec
	}
	iQ = fU
ed:
	pz = m.G1
	if pz == 0 {
		goto ee
	}
	bt = iP
	iS = fU
ef:
	pA = m.G1
	if pA == 0 {
		goto eg
	}
eh:
	pC = m.G1
	iV = 0
	if base.B2i32(pC == iV)|base.B2i32(iQ == iV) != 0 {
		goto ei
	}
	iW = bt
ej:
	ar = iW
ek:
	pF = m.G1
	if pF == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	pQ = m.G1
	if pQ == 1 {
		f = cr
		g = cs
		h = ct
		i = ds
		j = cu
		k = cv
		l = cw
		n = dt
		o = du
		p = af
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 7
		goto a
	}
	f3 = iX
	goto at
ea:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 36
	pi = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pi)))
	pj = *(*int32)(unsafe.Add(a, uint32(az)))
	pk = *(*int32)(unsafe.Add(a, uint32(az)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(az)+12))
	pm = *(*int32)(unsafe.Add(a, uint32(az)+16))
	pn = *(*int32)(unsafe.Add(a, uint32(az)+20))
	po = *(*int32)(unsafe.Add(a, uint32(az)+24))
	pp = *(*int32)(unsafe.Add(a, uint32(az)+28))
	pq = *(*int32)(unsafe.Add(a, uint32(az)+32))
	pr = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dv = pj
	fV = pr
	fW = pk
	fX = pl
	fY = pm
	fZ = pn
	f0 = po
	f1 = pp
	iP = pq
	goto eb
em:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = 0
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 4
	pM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = dv
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fX
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = fY
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = fZ
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = f0
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = f1
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = bt
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 36
	iX = 0
	goto p
ec:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 4
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	iQ = py
	goto ed
ee:
	iR = *(*int32)(unsafe.Add(a, uint32(dv)))
	bt = iR
	iS = base.B2i32(iR == 0)
	goto ef
eg:
	if iS != 0 {
		goto q
	}
	pB = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	iT = pB - f2
	iU = bt + f2
	dw = (-12 - iU) & 3
	if uint32(iT) < uint32(dw) {
		goto q
	}
	if !(uint32(iT-dw) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bt+8))) = dw + f2 + 48
		ar = dw + (iU + 12)
		goto ek
	}
q:
	goto eh
ei:
	m.StepsLeft = c - 1
	pD = Fn9069(m, dv, 48, 4)
	a = m.M
	c = m.StepsLeft
	pE = m.G1
	if pE == 1 {
		goto em
	}
	iW = pD
	goto ej
el:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fV
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(fW)
	pG = 144
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(pG)
	wt = *(*int64)(unsafe.Add(a, uint32(f1)))
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(f0)))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(fY)))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(fX)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = wx
	iX = ar
	goto p
av:
	iZ = f4 + 1
	dx = iZ & 65535
	bS = iZ
	goto aw
ax:
	m.StepsLeft = c - 1
	pU = Fn9334(m, J, dx)
	a = m.M
	c = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		f = J
		g = ba
		h = dx
		i = bS
		j = f5
		k = cx
		l = bb
		n = bc
		o = bd
		p = af
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 8
		goto a
	}
	V = pU
	goto ay
az:
	dy = dx
	goto aA
aB:
	if dy != 0 {
		jL = J
		jM = ba
		jN = dy
		jO = bS
		jP = V
		jQ = cx
		jR = bb
		jS = bc
		jT = bd
		jU = af
		jV = N
		jW = O
		goto bc
	}
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	dz = base.B2i32(pY != 142)
	goto aC
aD:
	if dz != 0 {
		ah = J
		be = ba
		gh = dz
		bf = bS
		ai = V
		gi = cx
		bg = bb
		gj = bc
		bh = bd
		bi = af
		bj = N
		bk = O
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J+196)))
	i0 = base.B2i32(bT == 155)
	if i0 == 0 {
		goto en
	}
	i2 = i0
eo:
	i3 = 0
	i4 = base.B2i32(ba == i3)
	if i4 == i3 {
		goto ep
	}
	i6 = i4
eq:
	dA = base.B2i32(bT != 155)
	dB = bT
	f6 = i6
	dC = i2
	goto aE
en:
	i1 = base.B2i32(bT != 1)
	if bT != 1 {
		ah = J
		be = ba
		gh = bT
		bf = bS
		ai = V
		gi = i1
		bg = bb
		gj = bc
		bh = bd
		bi = af
		bj = N
		bk = O
		goto f
	}
	i2 = i1
	goto eo
ep:
	i5 = J + 44
	*(*int32)(unsafe.Add(a, uint32(i5))) = ba
	i6 = i5
	goto eq
aF:
	i7 = p0
	goto aG
aH:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(e == 9) != 0 {
		goto er
	}
es:
	p3 = m.G1
	if p3 == 0 {
		goto et
	}
	goto aI
er:
	m.StepsLeft = c - 1
	Fn9258(m, J)
	a = m.M
	c = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		f = J
		g = dA
		h = dB
		i = f6
		j = V
		k = dC
		l = bb
		n = bc
		o = bd
		p = af
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 9
		goto a
	}
	goto es
et:
	i8 = J + 188
	p4 = *(*int32)(unsafe.Add(a, uint32(i8)))
	jc = i8
	jd = dB
	dH = p4
	je = dC
	goto aP
aJ:
	i9 = *(*int32)(unsafe.Add(a, uint32(J+192)))
	p6 = *(*int32)(unsafe.Add(a, uint32(J+172)))
	dD = J + 4
	dE = J + 276
	dF = i9
	dG = i9 - p6
	goto aK
aL:
	m.StepsLeft = c - 1
	Fn9114(m, dD, dE, dG, 0, 277)
	a = m.M
	c = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		f = J
		g = dD
		h = dE
		i = dF
		j = V
		k = dG
		l = bb
		n = bc
		o = bd
		p = af
		q = N
		r = O
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 10
		goto a
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(J+184))) = 0
	ja = J + 188
	*(*int32)(unsafe.Add(a, uint32(ja))) = dF
	jb = ja
	goto aO
aQ:
	jf = J + 28
	qb = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = qb + 1
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg
	qc = *(*int32)(unsafe.Add(a, uint32(b)+280))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = qc - f7
	jh = J + 172
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = f7 - ji
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(J+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jk - f7
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jj
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jk - dH
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dH - ji
	qd = *(*int32)(unsafe.Add(a, uint32(J)))
	wy = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wz
	jl = V + 24
	wA = *(*int64)(unsafe.Add(a, uint32(jl)))
	wB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wA
	jm = V + 40
	wC = *(*int64)(unsafe.Add(a, uint32(jm)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wC
	dI = jl
	dJ = jh
	dK = qd
	dL = b + 80
	bU = b + 72
	bV = jm
	bW = jg
	bX = b - -64
	bY = b + 56
	bZ = b + 48
	goto aR
aS:
	jn = 2
	f8 = 0
	qf = m.G1
	if qf == jn {
		goto eu
	}
	dM = dK
	f9 = bW
	ga = jn
	gb = dL
	gc = bU
	gd = bX
	ge = bY
	gf = bZ
	jo = f8
ev:
	qt = m.G1
	if qt == 2 {
		goto ew
	}
	jp = f8
ex:
	qA = m.G1
	if qA == 0 {
		goto ey
	}
	bu = jo
	jr = f8
ez:
	qB = m.G1
	if qB == 0 {
		goto eA
	}
eB:
	qD = m.G1
	ju = 0
	if base.B2i32(qD == ju)|base.B2i32(jp == ju) != 0 {
		goto eC
	}
	jv = bu
eD:
	as = jv
eE:
	qG = m.G1
	if qG == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	qR = m.G1
	if qR == 1 {
		f = J
		g = dI
		h = dJ
		i = dK
		j = V
		k = dL
		l = bU
		n = bV
		o = bW
		p = bX
		q = bY
		r = bZ
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 11
		goto a
	}
	cy = jw
	goto aT
eu:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 36
	qj = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(aB)))
	ql = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	qm = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	qn = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	qo = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	qp = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	qq = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	qr = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	qs = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dM = qk
	f9 = qs
	ga = ql
	gb = qm
	gc = qn
	gd = qo
	ge = qp
	gf = qq
	jo = qr
	goto ev
eG:
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = 0
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM + 4
	qN = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = dM
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = f9
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ga
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = gb
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = gd
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = ge
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = gf
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = bu
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 36
	jw = 0
	goto r
ew:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 4
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	jp = qz
	goto ex
ey:
	jq = *(*int32)(unsafe.Add(a, uint32(dM)))
	bu = jq
	jr = base.B2i32(jq == 0)
	goto ez
eA:
	if jr != 0 {
		goto s
	}
	qC = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	gg = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	js = qC - gg
	jt = bu + gg
	dN = (-12 - jt) & 3
	if uint32(js) < uint32(dN) {
		goto s
	}
	if !(uint32(js-dN) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bu+8))) = dN + gg + 48
		as = dN + (jt + 12)
		goto eE
	}
s:
	goto eB
eC:
	m.StepsLeft = c - 1
	qE = Fn9069(m, dM, 48, 4)
	a = m.M
	c = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		goto eG
	}
	jv = qE
	goto eD
eF:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = f9
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(ga)
	qH = 144
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(qH)
	wD = *(*int64)(unsafe.Add(a, uint32(gf)))
	*(*int64)(unsafe.Add(a, uint32(as)+40)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(ge)))
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(gd)))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(gc)))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(gb)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = wH
	jw = as
	goto r
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 69
	qT = *(*int32)(unsafe.Add(a, uint32(dI)))
	qU = *(*int32)(unsafe.Add(a, uint32(dJ)))
	jx = qT + qU
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jx
	jy = 28
	qV = *(*int32)(unsafe.Add(a, uint32(V+jy)))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = qV + jx
	jz = 18089784
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(V+2))))
	if jA&4 != 0 {
		goto eH
	}
	jB = jz & (jA << (uint(jy) % 32) >> 31)
eI:
	b0 = cy + 2
	cz = jB
	cA = b + 256
	dO = jz
	goto aV
eH:
	jB = 18089760
	goto eI
aW:
	m.StepsLeft = c - 1
	qX = Fn9382(m, J, cz, cA, bV)
	a = m.M
	c = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		f = J
		g = b0
		h = cz
		i = cy
		j = cA
		k = dO
		l = bU
		n = bV
		o = bW
		p = bX
		q = bY
		r = bZ
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 12
		goto a
	}
	dP = qX
	goto aX
aY:
	q0 = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	q1 = q0 | dP
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(q1)
	aO = dP
	aP = b0
	aQ = cz
	aw = cy
	aR = cA
	aS = dO
	aT = bU
	aU = bV
	aV = bW
	aW = bX
	aX = bY
	aY = bZ
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
aZ:
	mg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mg
	jC = 1
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+486))))
	gk = 0
	cB = base.B2i32(q3 != jC)
	cC = jC
	goto a0
a1:
	if cB != 0 {
		cD = gk
		jH = cB
		b1 = cC
		goto a7
	}
	dQ = b + 264
	goto a2
a3:
	m.StepsLeft = c - 1
	q6 = Fn9380(m, ah, ai, dQ)
	a = m.M
	c = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		f = ah
		g = be
		h = dQ
		i = bf
		j = ai
		k = cB
		l = bg
		n = cC
		o = bh
		p = bi
		q = bj
		r = bk
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 13
		goto a
	}
	gl = q6
	goto a4
a5:
	if gl == 2 {
		goto eJ
	}
eK:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	jD = base.B2i32(dR == -1)
	if dR == -1 {
		e1 = ah
		e2 = be
		e3 = dR
		e4 = bf
		e5 = ai
		e6 = jD
		e7 = bg
		e8 = cC
		e9 = bh
		fa = bi
		fb = bj
		fc = bk
		fd = A
		fe = B
		ff = C
		fg = D
		fh = E
		fi = F
		fj = G
		goto d
	}
	ra = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jE = ra
	jF = jD
	jG = dR + 1
	goto a6
eJ:
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(q9)
	goto eK
a8:
	jI = 0
	jJ = base.B2i32(cD&31 == jI)
	if jJ != jI {
		cE = ah + 156
		cF = b + 256
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b1
	jK = cD + 4
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jK
	I = ah
	aD = be
	gm = jK
	dS = bf
	gn = ai
	gp = jJ
	gq = bg
	gr = b1
	R = bh
	gs = bi
	gt = bj
	gu = bk
	goto g
ba:
	m.StepsLeft = c - 1
	Fn9143(m, cE, cF, ai)
	a = m.M
	c = m.StepsLeft
	rd = m.G1
	if rd == 1 {
		f = ah
		g = be
		h = cE
		i = bf
		j = ai
		k = cF
		l = bg
		n = b1
		o = bh
		p = bi
		q = bj
		r = bk
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 14
		goto a
	}
	goto bb
bd:
	mh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mh
	goto be
bf:
	bv = I + 196
	aE = b + 264
	S = dS & 65535
	T = I + 156
	U = I + 486
	goto bg
bh:
	bx = *(*int32)(unsafe.Add(a, uint32(bv)))
	ri = base.B2i32(bx == 1)
	if bx == 1 {
		bm = bx
		cJ = ri
		aj = bw
		ak = bl
		goto i
	}
	jX = base.B2i32(bx == 155)
	if bx == 155 {
		bm = bx
		cJ = jX
		aj = bw
		ak = bl
		goto i
	}
	gv = bx
	gw = jX
	goto bi
bj:
	m.StepsLeft = c - 1
	rk = Fn9334(m, I, S)
	a = m.M
	c = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		f = I
		g = aD
		h = bv
		i = gv
		j = gw
		k = aE
		l = bw
		n = S
		o = R
		p = T
		q = U
		r = bl
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 15
		goto a
	}
	ag = rk
	goto bk
bl:
	rn = base.B2i32(ag == 0)
	if ag == 0 {
		dT = ag
		dU = rn
		goto c
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cG = base.B2i32(ro != 1)
	goto bm
bn:
	jY = rp
	goto bo
bp:
	m.StepsLeft = c - 1
	rr = Fn9380(m, I, ag, aE)
	a = m.M
	c = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		f = I
		g = aD
		h = bv
		i = ag
		j = cG
		k = aE
		l = bw
		n = S
		o = R
		p = T
		q = U
		r = bl
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 16
		goto a
	}
	dV = rr
	goto bq
br:
	jZ = base.B2i32(dV != 2)
	if dV != 2 {
		dW = jZ
		goto h
	}
	ru = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(ru)
	j0 = jZ
	goto bs
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cH == -1 {
		e1 = I
		e2 = aD
		e3 = bv
		e4 = ag
		e5 = dW
		e6 = aE
		e7 = cH
		e8 = S
		e9 = R
		fa = T
		fb = U
		fc = bl
		fd = A
		fe = B
		ff = C
		fg = D
		fh = E
		fi = F
		fj = G
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	j1 = 0
	gx = base.B2i32(dX&31 == j1)
	if gx != j1 {
		cI = b + 256
		dY = cH
		dZ = gx
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dX + 4
	j2 = cH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = j2
	dT = j2
	dU = dX
	bw = cH
	bl = gx
	goto c
bv:
	m.StepsLeft = c - 1
	Fn9143(m, T, cI, ag)
	a = m.M
	c = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		f = I
		g = aD
		h = bv
		i = ag
		j = cI
		k = aE
		l = dY
		n = S
		o = R
		p = T
		q = U
		r = dZ
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 17
		goto a
	}
	goto bw
bx:
	j3 = 0
	j4 = base.B2i32(aD == j3)
	if j4 == j3 {
		goto eL
	}
	j6 = j4
eM:
	d0 = base.B2i32(bm == 155)
	d1 = j6
	goto by
eL:
	j5 = I + 44
	*(*int32)(unsafe.Add(a, uint32(j5))) = aD
	j6 = j5
	goto eM
bz:
	if d0 != 0 {
		d5 = d0
		d6 = d1
		d7 = bm
		d8 = cJ
		d9 = aE
		goto bI
	}
	rB = base.B2i32(bm != 1)
	if bm != 1 {
		ka = rB
		kb = d1
		kc = bm
		kd = cJ
		gz = aE
		goto bM
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	rC = *(*int32)(unsafe.Add(a, uint32(I+172)))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	d2 = I + 4
	d3 = I + 276
	cK = j8 - j7
	by = j7 - rC
	b2 = j8
	goto bA
bB:
	m.StepsLeft = c - 1
	Fn9114(m, d2, d3, by, cK, 277)
	a = m.M
	c = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		f = I
		g = d2
		h = d3
		i = cK
		j = by
		k = b2
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 18
		goto a
	}
	goto bC
bD:
	b3 = b + 272
	b4 = b + 256
	goto bE
bF:
	j9 = 0
	m.StepsLeft = c - 1
	rH = Fn9383(m, I, b3, j9, b4, j9)
	a = m.M
	c = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		f = I
		g = b3
		h = b4
		i = cK
		j = by
		k = b2
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 19
		goto a
	}
	d4 = rH
	goto bG
bH:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if gy != 0 {
		ko = gy
		kp = b3
		gB = b4
		eh = d4
		gC = by
		gD = b2
		goto bZ
	}
	aO = gy
	aP = b3
	aQ = b4
	aw = d4
	aR = by
	aS = b2
	aT = aj
	aU = S
	aV = R
	aW = T
	aX = U
	aY = ak
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
bJ:
	m.StepsLeft = c - 1
	Fn9258(m, I)
	a = m.M
	c = m.StepsLeft
	rL = m.G1
	if rL == 1 {
		f = I
		g = d5
		h = d6
		i = d7
		j = d8
		k = d9
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 20
		goto a
	}
	goto bK
bN:
	ke = *(*int32)(unsafe.Add(a, uint32(I+192)))
	rO = *(*int32)(unsafe.Add(a, uint32(I+172)))
	ea = I + 4
	eb = I + 276
	ec = ke
	ed = ke - rO
	goto bO
bP:
	m.StepsLeft = c - 1
	Fn9114(m, ea, eb, ed, 0, 277)
	a = m.M
	c = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		f = I
		g = ea
		h = eb
		i = ec
		j = ed
		k = gz
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 21
		goto a
	}
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(I+184))) = 0
	kf = I + 188
	*(*int32)(unsafe.Add(a, uint32(kf))) = ec
	kg = kf
	goto bS
bT:
	kk = b + 272
	cL = kk
	cM = kk
	eg = b + 256
	goto bU
bV:
	m.StepsLeft = c - 1
	rU = Fn9383(m, I, cL, cM, eg, R)
	a = m.M
	c = m.StepsLeft
	rV = m.G1
	if rV == 1 {
		f = I
		g = cL
		h = cM
		i = eg
		j = ee
		k = ef
		l = aj
		n = S
		o = R
		p = T
		q = U
		r = ak
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 22
		goto a
	}
	gA = rU
	goto bW
bX:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	km = base.B2i32(kl != 1)
	if kl != 1 {
		aO = km
		aP = cL
		aQ = cM
		aw = gA
		aR = ee
		aS = ef
		aT = aj
		aU = S
		aV = R
		aW = T
		aX = U
		aY = ak
		aZ = A
		a0 = B
		a1 = C
		a2 = D
		a3 = E
		a4 = F
		a5 = G
		goto b
	}
	kn = km
	goto bY
b0:
	gE = eh + 2
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(gE))))
	kq = rY & 65533
	*(*uint16)(unsafe.Add(a, uint32(gE))) = uint16(kq)
	aO = gE
	aP = kq
	aQ = gB
	aw = eh
	aR = gC
	aS = gD
	aT = aj
	aU = S
	aV = R
	aW = T
	aX = U
	aY = ak
	aZ = A
	a0 = B
	a1 = C
	a2 = D
	a3 = E
	a4 = F
	a5 = G
	goto b
b2:
	kt = d + 196
	r0 = *(*int32)(unsafe.Add(a, uint32(kt)))
	cQ = kt
	ei = base.B2i32(r0 != 154)
	goto b3
b4:
	if ei != 0 {
		g5 = X
		ln = cQ
		lo = ei
		g6 = gF
		g7 = cN
		g8 = gG
		g9 = gH
		ha = cO
		hb = gI
		hc = cP
		hd = A
		he = B
		hf = C
		hg = D
		hh = E
		hi = F
		hj = G
		goto cK
	}
	ku = d + 416
	wI = *(*int64)(unsafe.Add(a, uint32(ku)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = wI
	kv = d + 200
	r2 = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = d + 204
	r3 = *(*int32)(unsafe.Add(a, uint32(kw)))
	cR = r3
	b5 = r2
	bz = kw
	bA = ku
	bB = kv
	goto b5
b6:
	m.StepsLeft = c - 1
	Fn9258(m, d)
	a = m.M
	c = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		f = d
		g = X
		h = cQ
		i = cR
		j = b5
		k = cN
		l = bz
		n = bA
		o = Q
		p = cO
		q = bB
		r = cP
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = G
		z = 23
		goto a
	}
	goto b7
b8:
	kx = *(*int32)(unsafe.Add(a, uint32(cQ)))
	r7 = base.B2i32(kx != 154)
	if kx != 154 {
		eB = X
		lu = r7
		bE = cR
		bF = b5
		eC = cN
		eD = bz
		c4 = bA
		eE = cO
		c5 = bB
		b8 = cP
		b9 = A
		ca = B
		cb = C
		cc = D
		cd = E
		ce = F
		cf = G
		goto cR
	}
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	gJ = d + 28
	r8 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ky = 1
	kz = r8 + ky
	*(*int32)(unsafe.Add(a, uint32(gJ))) = kz
	kA = cR - b5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kA
	kB = d + 172
	r9 = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = b5 - r9
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kA
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dc
	kD = d + 477
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD))))
	sa = *(*int32)(unsafe.Add(a, uint32(d)))
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = wJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dc
	wK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = wK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dc
	wL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wL
	if kE == ky {
		goto eN
	}
	kF = 0
eO:
	if kE == 255 {
		goto eP
	}
	kG = kF
eQ:
	b6 = gJ
	ej = kG
	cS = kD
	cT = kz
	cU = kB
	W = d + 156
	Y = sa
	Z = b + 248
	aa = b + 160
	ab = b + 152
	ac = b + 144
	ad = b + 136
	ae = b + 128
	goto b9
eN:
	kF = 18
	goto eO
eP:
	kG = 32
	goto eQ
ca:
	gK = 0
	sc = m.G1
	if sc == 2 {
		goto eR
	}
	ek = Y
	gL = cT
	gM = ej
	gN = aa
	gO = ab
	gP = ac
	gQ = ad
	gR = ae
	kH = gK
eS:
	sq = m.G1
	if sq == 2 {
		goto eT
	}
	kI = gK
eU:
	sx = m.G1
	if sx == 0 {
		goto eV
	}
	bC = kH
	kK = gK
eW:
	sy = m.G1
	if sy == 0 {
		goto eX
	}
eY:
	sA = m.G1
	kN = 0
	if base.B2i32(sA == kN)|base.B2i32(kI == kN) != 0 {
		goto eZ
	}
	kO = bC
e0:
	at = kO
e1:
	sD = m.G1
	if sD == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	sO = m.G1
	if sO == 1 {
		f = d
		g = X
		h = b6
		i = ej
		j = cS
		k = cT
		l = bz
		n = bA
		o = Q
		p = cU
		q = bB
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 24
		goto a
	}
	em = kP
	goto cb
eR:
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf - 36
	sg = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(sg)))
	sh = *(*int32)(unsafe.Add(a, uint32(aF)))
	si = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	sj = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	sk = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	sl = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	sm = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	sn = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	so = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	sp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ek = sh
	gL = sp
	gM = si
	gN = sj
	gO = sk
	gP = sl
	gQ = sm
	gR = sn
	kH = so
	goto eS
e3:
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = 0
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 4
	sK = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ek
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = gO
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = gP
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = gQ
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = gR
	*(*int32)(unsafe.Add(a, uint32(aG)+32)) = bC
	sL = m.G2
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN + 36
	kP = 0
	goto t
eT:
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st - 4
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	kI = sw
	goto eU
eV:
	kJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	bC = kJ
	kK = base.B2i32(kJ == 0)
	goto eW
eX:
	if kK != 0 {
		goto u
	}
	sz = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	gS = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	kL = sz - gS
	kM = bC + gS
	el = (-12 - kM) & 3
	if uint32(kL) < uint32(el) {
		goto u
	}
	if !(uint32(kL-el) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bC+8))) = el + gS + 48
		at = el + (kM + 12)
		goto e1
	}
u:
	goto eY
eZ:
	m.StepsLeft = c - 1
	sB = Fn9069(m, ek, 48, 4)
	a = m.M
	c = m.StepsLeft
	sC = m.G1
	if sC == 1 {
		goto e3
	}
	kO = sB
	goto e0
e2:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = gL
	*(*uint16)(unsafe.Add(a, uint32(at)+2)) = uint16(gM)
	sE = 142
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(sE)
	wM = *(*int64)(unsafe.Add(a, uint32(gR)))
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(gQ)))
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(gP)))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(gO)))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(gN)))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = wQ
	kP = at
	goto t
cc:
	m.StepsLeft = c - 1
	Fn9143(m, W, Z, em)
	a = m.M
	c = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		f = d
		g = X
		h = b6
		i = em
		j = cS
		k = cT
		l = bz
		n = bA
		o = Q
		p = cU
		q = bB
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 25
		goto a
	}
	goto cd
ce:
	sS = *(*int32)(unsafe.Add(a, uint32(b6)))
	kQ = 1
	kR = sS + kQ
	*(*int32)(unsafe.Add(a, uint32(b6))) = kR
	sT = *(*int32)(unsafe.Add(a, uint32(bz)))
	kS = *(*int32)(unsafe.Add(a, uint32(bB)))
	kT = sT - kS
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kT
	sU = *(*int32)(unsafe.Add(a, uint32(cU)))
	kU = kS - sU
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = kU
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fk
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	sV = *(*int32)(unsafe.Add(a, uint32(d)))
	wR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = wR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fk
	wS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = wS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fk
	wT = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = wT
	if kV == kQ {
		goto e4
	}
	kW = 0
e5:
	if kV == 255 {
		goto e6
	}
	kX = kW
e7:
	en = kX
	cV = b + 120
	eo = sV
	cW = kR
	al = b + 112
	am = b + 96
	an = b + 104
	ao = b + 88
	goto cf
e4:
	kW = 18
	goto e5
e6:
	kX = 32
	goto e7
cg:
	gT = 0
	sX = m.G1
	if sX == 2 {
		goto e8
	}
	ep = eo
	gU = cW
	gV = en
	gW = cV
	gX = al
	gY = an
	gZ = am
	g0 = ao
	kY = gT
e9:
	tb = m.G1
	if tb == 2 {
		goto fa
	}
	kZ = gT
fb:
	ti = m.G1
	if ti == 0 {
		goto fc
	}
	bD = kY
	k1 = gT
fd:
	tj = m.G1
	if tj == 0 {
		goto fe
	}
ff:
	tl = m.G1
	k4 = 0
	if base.B2i32(tl == k4)|base.B2i32(kZ == k4) != 0 {
		goto fg
	}
	k5 = bD
fh:
	au = k5
fi:
	to = m.G1
	if to == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	tz = m.G1
	if tz == 1 {
		f = d
		g = X
		h = en
		i = cV
		j = eo
		k = cW
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 26
		goto a
	}
	aJ = k6
	goto ch
e8:
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 - 36
	s1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(s1)))
	s2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	s3 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	s4 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	s5 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	s6 = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	s7 = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	s8 = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	s9 = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	ta = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ep = s2
	gU = ta
	gV = s3
	gW = s4
	gX = s5
	gY = s6
	gZ = s7
	g0 = s8
	kY = s9
	goto e9
fk:
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = 0
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu + 4
	tv = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = gU
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = gV
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = gW
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = gX
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = gY
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = gZ
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = g0
	*(*int32)(unsafe.Add(a, uint32(aI)+32)) = bD
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty + 36
	k6 = 0
	goto v
fa:
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te - 4
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	kZ = th
	goto fb
fc:
	k0 = *(*int32)(unsafe.Add(a, uint32(ep)))
	bD = k0
	k1 = base.B2i32(k0 == 0)
	goto fd
fe:
	if k1 != 0 {
		goto w
	}
	tk = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	k2 = tk - g1
	k3 = bD + g1
	eq = (-12 - k3) & 3
	if uint32(k2) < uint32(eq) {
		goto w
	}
	if !(uint32(k2-eq) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bD+8))) = eq + g1 + 48
		au = eq + (k3 + 12)
		goto fi
	}
w:
	goto ff
fg:
	m.StepsLeft = c - 1
	tm = Fn9069(m, ep, 48, 4)
	a = m.M
	c = m.StepsLeft
	tn = m.G1
	if tn == 1 {
		goto fk
	}
	k5 = tm
	goto fh
fj:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = gU
	*(*uint16)(unsafe.Add(a, uint32(au)+2)) = uint16(gV)
	tp = 142
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(tp)
	wU = *(*int64)(unsafe.Add(a, uint32(g0)))
	*(*int64)(unsafe.Add(a, uint32(au)+40)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(gY)))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(gX)))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(gW)))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = wY
	k6 = au
	goto v
ci:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if g2 == -1 {
		e1 = d
		e2 = X
		e3 = g2
		e4 = cV
		e5 = aJ
		e6 = cW
		e7 = al
		e8 = am
		e9 = Q
		fa = an
		fb = ao
		fc = W
		fd = Y
		fe = Z
		ff = aa
		fg = ab
		fh = ac
		fi = ad
		fj = ae
		goto d
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	g3 = g2
	cX = k7
	aK = base.B2i32(k7&31 == 0)
	goto cj
ck:
	if aK != 0 {
		er = b + 248
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = aJ
	k8 = cX + 4
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = k8
	k9 = g3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k9
	la = k9
	cY = k8
	goto co
cm:
	m.StepsLeft = c - 1
	Fn9143(m, W, er, aJ)
	a = m.M
	c = m.StepsLeft
	tD = m.G1
	if tD == 1 {
		f = d
		g = X
		h = er
		i = cX
		j = aJ
		k = aK
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 27
		goto a
	}
	goto cn
cp:
	lb = 0
	lc = base.B2i32(X == lb)
	if lc == lb {
		goto fl
	}
	le = lc
fm:
	cZ = le
	goto cq
fl:
	ld = d + 44
	*(*int32)(unsafe.Add(a, uint32(ld))) = X
	le = ld
	goto fm
cr:
	m.StepsLeft = c - 1
	Fn9258(m, d)
	a = m.M
	c = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		f = d
		g = X
		h = cZ
		i = cY
		j = aJ
		k = aK
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 28
		goto a
	}
	goto cs
ct:
	tI = *(*int32)(unsafe.Add(a, uint32(d+196)))
	c0 = base.B2i32(tI != 155)
	goto cu
cv:
	lf = tJ
	goto cw
cx:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(e == 29) != 0 {
		goto fn
	}
fo:
	tM = m.G1
	if tM == 0 {
		lj = c0
		lk = cZ
		ll = cY
		ew = aJ
		goto cF
	}
	goto cy
fn:
	m.StepsLeft = c - 1
	Fn9258(m, d)
	a = m.M
	c = m.StepsLeft
	tL = m.G1
	if tL == 1 {
		f = d
		g = c0
		h = cZ
		i = cY
		j = aJ
		k = aK
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 29
		goto a
	}
	goto fo
cz:
	lg = *(*int32)(unsafe.Add(a, uint32(d+192)))
	tO = *(*int32)(unsafe.Add(a, uint32(d+172)))
	es = d + 4
	et = d + 276
	eu = lg
	ev = lg - tO
	goto cA
cB:
	m.StepsLeft = c - 1
	Fn9114(m, es, et, ev, 0, 276)
	a = m.M
	c = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		f = d
		g = es
		h = et
		i = eu
		j = ev
		k = aK
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 30
		goto a
	}
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(d+184))) = 0
	lh = d + 188
	*(*int32)(unsafe.Add(a, uint32(lh))) = eu
	li = lh
	goto cE
cG:
	lm = b + 272
	c1 = lm
	c2 = lm
	ex = b + 248
	goto cH
cI:
	m.StepsLeft = c - 1
	tU = Fn9383(m, d, c1, c2, ex, Q)
	a = m.M
	c = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		f = d
		g = c1
		h = c2
		i = ex
		j = ew
		k = aK
		l = al
		n = am
		o = Q
		p = an
		q = ao
		r = W
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = ae
		z = 31
		goto a
	}
	g4 = tU
	goto cJ
cL:
	tY = *(*int32)(unsafe.Add(a, uint32(d+192)))
	ey = b + 288
	b7 = tY
	goto cM
cN:
	lp = 0
	t0 = m.G1
	if t0 == 2 {
		goto fp
	}
	ez = ey
	c3 = b7
	eA = b7
fq:
	t8 = m.G1
	if t8 == 2 {
		goto fr
	}
	lq = lp
fs:
	uf = m.G1
	ug = m.G1
	if ug != 0 {
		goto ft
	}
	lr = base.B2i32(uint32(c3) <= uint32(eA))
fu:
	if base.B2i32(uf == 0)&lr == 0 {
		goto fv
	}
fw:
	uk = m.G1
	if uk == 0 {
		goto fx
	}
x:
	uu = m.G1
	if uu == 1 {
		f = d
		g = g5
		h = ey
		i = b7
		j = g6
		k = g7
		l = g8
		n = g9
		o = Q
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
		z = 32
		goto a
	}
	goto cO
fp:
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 - 12
	t4 = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(t4)))
	t5 = *(*int32)(unsafe.Add(a, uint32(hk)))
	t6 = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	t7 = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	ez = t5
	c3 = t6
	eA = t7
	goto fq
fy:
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(um))) = 0
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up + 4
	uq = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ez
	*(*int32)(unsafe.Add(a, uint32(hl)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(hl)+8)) = eA
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 12
	goto x
fr:
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub - 4
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	lq = ue
	goto fs
ft:
	lr = lp
	goto fu
fv:
	uh = m.G1
	ls = 0
	if base.B2i32(uh == ls)|base.B2i32(lq == ls) != 0 {
		goto fz
	}
fA:
	uj = m.G1
	if uj == 0 {
		goto fB
	}
	goto fw
fz:
	m.StepsLeft = c - 1
	Fn9640(m, 16891544, 16906600, 10, 16794061)
	a = m.M
	c = m.StepsLeft
	ui = m.G1
	if ui == 1 {
		goto fy
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	*(*int32)(unsafe.Add(a, uint32(ez))) = c3
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = eA - c3
	goto x
cP:
	lt = g6
	goto cQ
cS:
	if eB != 0 {
		goto fC
	}
fD:
	lv = *(*int32)(unsafe.Add(a, uint32(d+196)))
	c6 = lv
	c7 = base.B2i32(lv == 155)
	goto cT
fC:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = eB
	goto fD
cU:
	if c7 != 0 {
		eG = c6
		eH = c7
		eI = eC
		eJ = eD
		eK = eE
		goto cZ
	}
	uy = base.B2i32(c6 != 1)
	if c6 != 1 {
		ly = uy
		lz = c7
		lA = eC
		lB = eD
		hm = eE
		goto c2
	}
	lw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	uz = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	c8 = lx - lw
	c9 = d + 4
	da = d + 276
	db = lw - uz
	eF = lx
	goto cV
cW:
	m.StepsLeft = c - 1
	Fn9114(m, c9, da, db, c8, 276)
	a = m.M
	c = m.StepsLeft
	uB = m.G1
	if uB == 1 {
		f = d
		g = c8
		h = c9
		i = bE
		j = bF
		k = da
		l = db
		n = c4
		o = Q
		p = eF
		q = c5
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 33
		goto a
	}
	goto cX
cY:
	hn = c8
	ho = c9
	hp = da
	hq = db
	aL = 0
	hr = eF
	goto j
c0:
	m.StepsLeft = c - 1
	Fn9258(m, d)
	a = m.M
	c = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		f = d
		g = eG
		h = eH
		i = bE
		j = bF
		k = eI
		l = eJ
		n = c4
		o = Q
		p = eK
		q = c5
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 34
		goto a
	}
	goto c1
c3:
	lC = *(*int32)(unsafe.Add(a, uint32(d+192)))
	uH = *(*int32)(unsafe.Add(a, uint32(d+172)))
	eL = lC
	eM = d + 4
	eN = d + 276
	eO = lC - uH
	goto c4
c5:
	m.StepsLeft = c - 1
	Fn9114(m, eM, eN, eO, 0, 276)
	a = m.M
	c = m.StepsLeft
	uJ = m.G1
	if uJ == 1 {
		f = d
		g = eL
		h = eM
		i = bE
		j = bF
		k = eN
		l = eO
		n = c4
		o = Q
		p = hm
		q = c5
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 35
		goto a
	}
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(d+184))) = 0
	lD = d + 188
	*(*int32)(unsafe.Add(a, uint32(lD))) = eL
	lE = lD
	goto c8
c9:
	lF = *(*int32)(unsafe.Add(a, uint32(d+456)))
	if lF != 0 {
		goto fE
	}
	lH = 0
	lI = *(*int32)(unsafe.Add(a, uint32(b+292)))
	if lI == lH {
		goto fF
	}
	uN = *(*int32)(unsafe.Add(a, uint32(b+288)))
	hs = uN
	ht = lI - 1
fG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lJ = int32(*(*int8)(unsafe.Add(a, uint32(hs))))
	lK = 0
	if lJ < lK {
		goto fH
	}
	lL = 1
	if ht != 0 {
		hs = hs + lL
		ht = ht - lL
		goto fG
	}
fH:
	lM = base.B2i32(lK <= lJ)
fI:
	if lM != 0 {
		goto fJ
	}
	lN = lH
fK:
	eP = lN
y:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eQ = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lO = hu - eQ
	if aL != 0 {
		goto fL
	}
	lP = bE
fM:
	lQ = d + 28
	uP = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = uP + 1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lP - hu
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = uQ - hu
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bE - bF
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bF - eQ
	uR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL == 0 {
		goto fN
	}
	uS = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	lT = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	lU = uS - lT
	lV = lT - eQ
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = lU
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lV
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w3
	eR = uR
	eS = eP | 2
	eT = b + 200
	eU = b + 192
	eV = b + 184
	eW = lR
	eX = b + 176
	hv = eQ
	eY = b + 168
	hw = eP
	goto da
fE:
	if lF == 18089760 {
		eP = 4
		goto y
	}
	uM = *(*int32)(unsafe.Add(a, uint32(d+336)))
	if uM == 18089772 {
		goto fP
	}
	lG = 0
fQ:
	eP = lG
	goto y
fP:
	lG = 8
	goto fQ
fF:
	lM = 1
	goto fI
fJ:
	lN = 16
	goto fK
fL:
	uO = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	lP = uO
	goto fM
fN:
	lS = 0
	lU = lS
	lV = lS
	goto fO
db:
	hx = 0
	uU = m.G1
	if uU == 2 {
		goto fR
	}
	eZ = eR
	hy = eW
	hz = eS
	hA = eT
	hB = eU
	hC = eV
	hD = eX
	hE = eY
	lW = hx
fS:
	u8 = m.G1
	if u8 == 2 {
		goto fT
	}
	lX = hx
fU:
	vf = m.G1
	if vf == 0 {
		goto fV
	}
	bG = lW
	lZ = hx
fW:
	vg = m.G1
	if vg == 0 {
		goto fX
	}
fY:
	vi = m.G1
	l5 = 0
	if base.B2i32(vi == l5)|base.B2i32(lX == l5) != 0 {
		goto fZ
	}
	l6 = bG
f0:
	av = l6
f1:
	vl = m.G1
	if vl == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	vw = m.G1
	if vw == 1 {
		f = eR
		g = eS
		h = eT
		i = eU
		j = eV
		k = eW
		l = eX
		n = hv
		o = aL
		p = eY
		q = hw
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		y = cf
		z = 36
		goto a
	}
	l8 = l7
	goto dc
fR:
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX - 36
	uY = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(uY)))
	uZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	u0 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	u1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	u2 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	u3 = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	u4 = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	u5 = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	u6 = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	u7 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eZ = uZ
	hy = u7
	hz = u0
	hA = u1
	hB = u2
	hC = u3
	hD = u4
	hE = u5
	lW = u6
	goto fS
f3:
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = 0
	vp = m.G2
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vr + 4
	vs = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = eZ
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = hz
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = hA
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = hB
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = hC
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = hD
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = hE
	*(*int32)(unsafe.Add(a, uint32(aN)+32)) = bG
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv + 36
	l7 = 0
	goto z
fT:
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb - 4
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	lX = ve
	goto fU
fV:
	lY = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bG = lY
	lZ = base.B2i32(lY == 0)
	goto fW
fX:
	if lZ != 0 {
		goto A
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	hF = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	l3 = vh - hF
	l4 = bG + hF
	e0 = (-12 - l4) & 3
	if uint32(l3) < uint32(e0) {
		goto A
	}
	if !(uint32(l3-e0) < 48) {
		*(*int32)(unsafe.Add(a, uint32(bG+8))) = e0 + hF + 48
		av = e0 + (l4 + 12)
		goto f1
	}
A:
	goto fY
fZ:
	m.StepsLeft = c - 1
	vj = Fn9069(m, eZ, 48, 4)
	a = m.M
	c = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		goto f3
	}
	l6 = vj
	goto f0
f2:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = hy
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(hz)
	vm = 144
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(vm)
	w4 = *(*int64)(unsafe.Add(a, uint32(hE)))
	*(*int64)(unsafe.Add(a, uint32(av)+40)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(hD)))
	*(*int64)(unsafe.Add(a, uint32(av)+32)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(hC)))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(hB)))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(hA)))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = w8
	l7 = av
	goto z
dd:
	m.G0 = b + 320
	m.StepsLeft = c
	return aw
de:
	l9 = 0
	vz = m.G1
	if vz == 2 {
		goto f4
	}
	ma = l9
f5:
	vG = m.G1
	if vG == 2 {
		goto f6
	}
	mb = l9
f7:
	vN = m.G1
	if vN == 0 {
		goto f8
	}
	hG = ma
f9:
	vP = m.G1
	mc = 0
	if base.B2i32(vP == mc)|base.B2i32(mb == mc) != 0 {
		goto ga
	}
gb:
	vS = m.G1
	if vS == 0 {
		goto gc
	}
gd:
	v3 = m.G1
	if v3 == 1 {
		f = e1
		g = e2
		h = e3
		i = e4
		j = e5
		k = e6
		l = e7
		n = e8
		o = e9
		p = fa
		q = fb
		r = fc
		s = fd
		t = fe
		u = ff
		v = fg
		w = fh
		x = fi
		y = fj
		z = 37
		goto a
	}
	goto df
f4:
	vA = m.G2
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = vC - 4
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	ma = vF
	goto f5
ge:
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = 0
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	me = 4
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX + me
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = hG
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 + me
	goto gd
f6:
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ - 4
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	mb = vM
	goto f7
f8:
	vO = *(*int32)(unsafe.Add(a, _consts[48]))
	hG = vO
	goto f9
ga:
	md = 1
	m.StepsLeft = c - 1
	vQ = Fn9715(m, 16999327, 33, md, hG)
	a = m.M
	c = m.StepsLeft
	vR = m.G1
	if vR == md {
		goto ge
	}
	goto gb
gc:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9751(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aM, eU, au, bS, bT, bU, bV, bW, bX, bY, aN, l, bZ, b0, b1, b2 int32
	var b3, eV, b4, B, Q, p, b5, av, aw, b6, b7, ad, b8, ax, aO, b9 int32
	var eW, C, ca, cb, ae, cc, af, aP, cd, aQ, aR, ce, aS, cf, ay, cg int32
	var eX, aT, aU, aV, eY, aW, v, h, ch, ci, az, eZ, aA, e0, cj, ck int32
	var ag, aB, cl, cm, cn, co, cp, D, ah, aX, ai, cq, cr, cs, q, E int32
	var ct, cu, cv, aj, cw, cx, cy, F, aY, aZ, a0, cz, e1, a1, a2, a3 int32
	var a4, a5, cA, a6, a7, a8, a9, ba, cB, cC, e2, bb, bc, cD, cE, cF int32
	var ak, al, cG, e3, aC, e4, bd, be, cH, e5, bf, k, i, e6, am, aD int32
	var cI, cJ, cK, cL, cM, G, an, bg, ao, cN, cO, e, ap, R, aE, cP int32
	var cQ, e7, cR, cS, cT, bh, cU, cV, cW, e8, e9, bi, cX, bj, cY, cZ int32
	var A, c0, c1, c2, fa, S, c3, fb, c4, T, c5, c6, y, c7, c8, c9 int32
	var da, db, dc, aF, H, dd, de, df, U, fc, fd, V, I, dg, W, dh int32
	var di, dj, bk, dk, aG, dl, dm, fe, ff, fg, dn, do, dp, X, bl, dq int32
	var g, n, fh, fi, bm, fj, d, Y, dr, ds, dt, du, dv, fk, o, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, fl, fm, dG, dH, fn, fo, dI int32
	var dJ, fp, fq, J, bn, dK, fr, aH, dL, fs, aI, ft, dM, dN, dO, dP int32
	var dQ, dR, dS, w, fu, fv, fw, bo, dT, fx, z, bp, dU, dV, dW, fy int32
	var bq, dX, dY, Z, br, dZ, d0, d1, fz, bs, K, fA, d2, d3, d4, bt int32
	var bu, bv, bw, d5, fB, bx, d6, d7, fC, d8, d9, by, j, c, aJ, fD int32
	var fE, fF, ea, fG, fH, fI, aK, aq, eb, L, bz, fJ, fK, ar, ec, ed int32
	var ee, ef, eg, bA, as, N, at, eh, ei, r, ej, ek, fL, fM, fN, fO int32
	var bB, bC, el, fP, s, em, en, bD, eo, ep, eq, fQ, bE, er, es, aa int32
	var bF, et, eu, ev, fR, O, bG, fS, ew, ex, ey, t, ez, eA, fT, eB int32
	var fU, bH, bI, ab, eC, eD, fV, f, bJ, eE, eF, eG, fW, bK, eH, eI int32
	var ac, bL, eJ, eK, fX, P, bM, fY, eL, eM, eN, u, eO, eP, fZ, f0 int32
	var bN, bO, eQ, eR, f1, bP, bQ, eS, aL, eT, f2, bR, x int32
	var f3, f4 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = e0, e4, ff, fh, fn, fv, fw, fB, fE, fH, fJ, fM
	aM = 0
	eU = m.G0
	au = eU - 16
	m.G0 = au
	bS = *(*int32)(unsafe.Add(a, _consts[49]))
	if bS == aM {
		goto J
	}
	B = bS
K:
	if uint32(l0) <= 236 {
		goto L
	}
	if 4294967231 < uint32(l0) {
		e = -1
		goto c
	}
	cs = l0 + 19
	q = cs & -16
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	if E == 0 {
		e = q
		goto c
	}
	ct = 0 - q
	if uint32(l0) <= 16777196 {
		goto M
	}
	aj = 31
N:
	cw = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[51])))
	if cw == 0 {
		goto O
	}
	cx = 0
	if aj != 31 {
		goto P
	}
	cy = cx
Q:
	F = cw
	aY = cx
	aZ = ct
	a0 = q << (uint(cy) % 32)
	cz = aM
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a1 = e1&-8 - q
	if uint32(aZ) <= uint32(a1) {
		a2 = aZ
		a3 = cz
		goto n
	}
	if a1 != 0 {
		a2 = a1
		a3 = F
		goto n
	}
	cD = F
	cE = 0
	cF = F
S:
	ak = cD
	al = cE
	cG = cF
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aC = e3&-8 - q
	e4 = base.B2i32(uint32(aC) < uint32(al))
	if uint32(aC) < uint32(al) {
		goto U
	}
	bd = al
V:
	if uint32(aC) < uint32(al) {
		goto W
	}
	be = cG
X:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if cH != 0 {
		goto Y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	bf = e5
Z:
	if bf != 0 {
		ak = bf
		al = bd
		cG = be
		goto T
	}
	k = bd
	i = be
aa:
	if i == 0 {
		e = q
		goto c
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(e6-q) <= uint32(k) {
		e = q
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if i != aD {
		goto ab
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cJ != 0 {
		goto ac
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cK == 0 {
		goto ad
	}
	cL = cK
	cM = i + 16
ae:
	an = cL
	ao = cM
	G = an
	bg = ao
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cN != 0 {
		an = cN
		ao = G + 20
		G = an
		bg = ao
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cO != 0 {
		an = cO
		ao = G + 16
		G = an
		bg = ao
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	t = G
p:
	if am == 0 {
		ab = E
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eA = ez << 2
	fT = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[51])))
	if fT == i {
		goto af
	}
	fU = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if i == fU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = t
ah:
	if t == 0 {
		ab = E
		goto h
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = am
	bH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bH != 0 {
		goto aj
	}
ak:
	bI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bI == 0 {
		ab = E
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+24)) = t
	ab = E
h:
	if uint32(k) <= 15 {
		goto al
	}
	f = q + i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k | 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q | 3
	*(*int32)(unsafe.Add(a, uint32(k+f))) = k
	if uint32(k) <= 255 {
		goto am
	}
	if uint32(k) <= 16777215 {
		goto an
	}
	ac = 31
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	bL = ac << 2
	eJ = int32(1) << (uint(ac) % 32)
	if ab&eJ == 0 {
		goto ap
	}
	if ac != 31 {
		goto aq
	}
	eK = 0
ar:
	fX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[51])))
	P = fX
	bM = k << (uint(eK) % 32)
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if fY&-8 == k {
		goto at
	}
	eL = P + int32(uint32(bM)>>29)&4
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+16))
	if eM != 0 {
		P = eM
		bM = bM << 1
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(eL+16))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
i:
	x = i + 8
a:
	m.G0 = au + 16
	m.StepsLeft = b
	return x
J:
	bT = *(*int32)(unsafe.Add(a, _consts[53]))
	if bT == 0 {
		goto au
	}
	bX = bT
av:
	bY = 18896800
	*(*int32)(unsafe.Add(a, _consts[54])) = bY
	*(*int32)(unsafe.Add(a, _consts[55])) = bY
	*(*int32)(unsafe.Add(a, _consts[56])) = bX
	*(*int32)(unsafe.Add(a, _consts[57])) = -1
	aN = 43104
	*(*int32)(unsafe.Add(a, _consts[58])) = aN
	*(*int32)(unsafe.Add(a, _consts[59])) = aN
	*(*int32)(unsafe.Add(a, _consts[60])) = aN
	l = -256
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = l + 18896600
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61]))) = bZ
	b0 = l + 18896592
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51]))) = b0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62]))) = b0
	b1 = l + 18896608
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63]))) = b1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64]))) = bZ
	b2 = l + 18896616
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65]))) = b2
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66]))) = b1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67]))) = b2
	b3 = l + 32
	if b3 != 0 {
		l = b3
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 56
	eV = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = eV
	b4 = 18896808
	*(*int32)(unsafe.Add(a, _consts[49])) = b4
	*(*int32)(unsafe.Add(a, _consts[71])) = 43040
	*(*int32)(unsafe.Add(a, _consts[72])) = 43041
	B = b4
	goto K
au:
	bU = 65536
	*(*int32)(unsafe.Add(a, _consts[73])) = bU
	*(*int64)(unsafe.Add(a, _consts[74])) = -1
	*(*int32)(unsafe.Add(a, _consts[75])) = bU
	bV = (au+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[53])) = bV
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = bW
	*(*int32)(unsafe.Add(a, _consts[77])) = bW
	bX = bV
	goto av
l:
	if ag == 0 {
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	eP = eO << 2
	fZ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[51])))
	if fZ == h {
		goto ax
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if h == f0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = u
az:
	if u == 0 {
		goto j
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ag
	bN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bN != 0 {
		goto aB
	}
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bO == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = u
j:
	if uint32(v) <= 15 {
		goto aD
	}
	bP = h + p
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = v | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(bP+v))) = v
	if C != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[78])) = bP
	*(*int32)(unsafe.Add(a, _consts[52])) = v
aG:
	x = h + 8
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	fC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = fC + n
	d8 = -8
	d9 = 15
	by = g + (d8-g)&d9
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = e | 3
	j = bn + (d8-bn)&d9
	c = e + by
	aJ = j - c
	fD = *(*int32)(unsafe.Add(a, _consts[49]))
	if fD == j {
		goto aI
	}
	fG = *(*int32)(unsafe.Add(a, _consts[78]))
	if fG == j {
		goto aJ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aq&3 == 1 {
		goto aK
	}
	s = aJ
	em = aq
	en = j
aL:
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = em & -2
	*(*int32)(unsafe.Add(a, uint32(c+s))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s | 1
	if uint32(s) <= 255 {
		goto aM
	}
	if uint32(s) <= 16777215 {
		goto aN
	}
	aa = 31
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bF = aa << 2
	et = *(*int32)(unsafe.Add(a, _consts[50]))
	eu = int32(1) << (uint(aa) % 32)
	if et&eu == 0 {
		goto aP
	}
	if aa != 31 {
		goto aQ
	}
	ev = 0
aR:
	fR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[51])))
	O = fR
	bG = s << (uint(ev) % 32)
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fS&-8 == s {
		goto aT
	}
	ew = O + int32(uint32(bG)>>29)&4
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+16))
	if ex != 0 {
		O = ex
		bG = bG << 1
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ew+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
g:
	x = by + 8
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[79])) = 48
	x = 0
	goto a
e:
	fh = 18896728
	fi = *(*int32)(unsafe.Add(a, _consts[60]))
	bm = fi + n
	*(*int32)(unsafe.Add(a, _consts[60])) = bm
	fj = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(fj) < uint32(bm) {
		goto aU
	}
aV:
	d = *(*int32)(unsafe.Add(a, _consts[49]))
	if d != 0 {
		goto aW
	}
	du = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(du) <= uint32(g) {
		goto aX
	}
	dv = 0
aY:
	if dv == 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, _consts[58])) = n
	*(*int32)(unsafe.Add(a, _consts[54])) = g
	*(*int32)(unsafe.Add(a, _consts[57])) = -1
	fk = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[56])) = fk
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	o = -256
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = o + 18896600
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61]))) = dw
	dx = o + 18896592
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51]))) = dx
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62]))) = dx
	dy = o + 18896608
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63]))) = dy
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64]))) = dw
	dz = o + 18896616
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65]))) = dz
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66]))) = dy
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67]))) = dz
	dA = o + 32
	if dA != 0 {
		o = dA
		goto a1
	}
	dB = (-8 - g) & 15
	dC = g + dB
	dD = 56
	dE = n - dD
	dF = dE - dB
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = dF | 1
	fl = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = fl
	*(*int32)(unsafe.Add(a, _consts[71])) = dF
	*(*int32)(unsafe.Add(a, _consts[49])) = dC
	*(*int32)(unsafe.Add(a, uint32(dE+g)+4)) = dD
m:
	d5 = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(d5) <= uint32(e) {
		goto d
	}
	fB = 18896320
	bx = *(*int32)(unsafe.Add(a, _consts[49]))
	d6 = bx + e
	d7 = d5 - e
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = d7 | 1
	*(*int32)(unsafe.Add(a, _consts[71])) = d7
	*(*int32)(unsafe.Add(a, _consts[49])) = d6
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = e | 3
	x = bx + 8
	goto a
q:
	if 2147483646 < uint32(A) {
		goto d
	}
	if A == 0 {
		goto a2
	}
	dn = 16
	do = int32(uint32(A) >> (uint(dn) % 32))
	if A-do<<(uint(dn)%32) != 0 {
		goto r
	}
	if A < 0 {
		goto r
	}
	dp = base.MemoryGrow(m, do)
	a = m.M
	if dp == -1 {
		goto a3
	}
	X = dp << 16
s:
	bl = base.MemorySize(m) << 16
	if X == -1 {
		goto d
	}
	if bl == -1 {
		goto d
	}
	if uint32(bl) <= uint32(X) {
		goto d
	}
	dq = bl - X
	if uint32(dq) <= uint32(e+56) {
		goto d
	}
	g = X
	n = dq
	goto e
b:
	ff = 18896740
	fg = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = fg | 4
	goto q
a4:
	if U != -1 {
		g = U
		n = H
		goto e
	}
	goto b
ad:
	t = 0
	goto p
a5:
	u = 0
	goto l
c:
	ap = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(e) <= uint32(ap) {
		goto a6
	}
	bh = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(e) < uint32(bh) {
		goto a7
	}
	cW = e + 71
	e8 = *(*int32)(unsafe.Add(a, _consts[53]))
	if e8 != 0 {
		goto a8
	}
	bi = 65536
	*(*int32)(unsafe.Add(a, _consts[73])) = bi
	*(*int64)(unsafe.Add(a, _consts[74])) = -1
	*(*int32)(unsafe.Add(a, _consts[75])) = bi
	*(*int32)(unsafe.Add(a, _consts[53])) = (au+12)&-16 ^ 1431655768
	cX = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = cX
	*(*int32)(unsafe.Add(a, _consts[77])) = cX
	bj = bi
a9:
	cY = cW + bj
	cZ = 0 - bj
	A = cY & cZ
	if uint32(A) <= uint32(e) {
		goto ba
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[81]))
	if c0 == 0 {
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[60]))
	c2 = c1 + A
	if base.B2i32(uint32(c1) < uint32(c2))&base.B2i32(uint32(c2) <= uint32(c0)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 48
	x = 0
	goto a
L:
	Q = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(l0) < 11 {
		goto bb
	}
	p = (l0 + 19) & 496
bc:
	b5 = 3
	av = int32(uint32(p) >> (uint(b5) % 32))
	aw = int32(uint32(Q) >> (uint(av) % 32))
	if aw&b5 != 0 {
		goto bd
	}
	C = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(p) <= uint32(C) {
		e = p
		goto c
	}
	if aw != 0 {
		goto be
	}
	aU = *(*int32)(unsafe.Add(a, _consts[50]))
	if aU == 0 {
		e = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aU)<<2)+uint32(_consts[51])))
	eY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = aV
	v = eY&-8 - p
	h = aV
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if ch == 0 {
		goto bg
	}
	az = ch
bh:
	eZ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = eZ&-8 - p
	e0 = base.B2i32(uint32(aA) < uint32(v))
	if uint32(aA) < uint32(v) {
		goto bi
	}
	cj = v
bj:
	if uint32(aA) < uint32(v) {
		goto bk
	}
	ck = h
bl:
	aW = az
	v = cj
	h = ck
	goto bf
bb:
	p = 16
	goto bc
bd:
	b6 = 1
	b7 = aw&b6 | av ^ b6
	ad = b7 << 3
	b8 = ad + 18896336
	ax = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[83])))
	aO = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if b8 == aO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[83]))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = b8
bn:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ad | 3
	b9 = ad + ax
	eW = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = eW | 1
	x = ax + 8
	goto a
bm:
	*(*int32)(unsafe.Add(a, _consts[82])) = Q & base.I32_rotl(int32(-2), b7)
	goto bn
be:
	ca = int32(2) << (uint(av) % 32)
	cb = base.I32_ctz(aw << (uint(av) % 32) & int32(int64(ca)|int64(0-ca)))
	ae = cb << 3
	cc = ae + 18896336
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[83])))
	aP = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if cc == aP {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[83]))) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cc
	aQ = Q
bp:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = p | 3
	aR = ae - p
	*(*int32)(unsafe.Add(a, uint32(af+ae))) = aR
	ce = af + p
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aR | 1
	if C != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, _consts[78])) = ce
	*(*int32)(unsafe.Add(a, _consts[52])) = aR
	x = af + 8
	goto a
bo:
	cd = Q & base.I32_rotl(int32(-2), cb)
	*(*int32)(unsafe.Add(a, _consts[82])) = cd
	aQ = cd
	goto bp
bq:
	aS = C & -8
	cf = aS + 18896336
	ay = *(*int32)(unsafe.Add(a, _consts[78]))
	cg = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if aQ&cg == 0 {
		goto bs
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[83])))
	aT = eX
bt:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[83]))) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aT
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[82])) = int32(int64(cg) | int64(aQ))
	aT = cf
	goto bt
bu:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if h != aB {
		goto bv
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cm != 0 {
		goto bw
	}
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cn == 0 {
		goto a5
	}
	co = cn
	cp = h + 16
bx:
	ah = co
	ai = cp
	D = ah
	aX = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if cq != 0 {
		ah = cq
		ai = D + 20
		D = ah
		aX = ai
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cr != 0 {
		ah = cr
		ai = D + 16
		D = ah
		aX = ai
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	u = D
	goto l
bg:
	ci = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if ci == 0 {
		goto bu
	}
	az = ci
	goto bh
bi:
	cj = aA
	goto bj
bk:
	ck = az
	goto bl
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cl
	u = aB
	goto l
bw:
	co = cm
	cp = h + 20
	goto bx
M:
	cu = base.I32_clz(int32(uint32(cs) >> 8))
	cv = 1
	aj = int32(uint32(q)>>(uint(38-cu)%32))&cv - cu<<(uint(cv)%32) + 62
	goto N
v:
	if a7|a9 == 0 {
		goto by
	}
	bb = a7
	bc = a9
bz:
	if bb == 0 {
		k = a8
		i = bc
		goto aa
	}
	cD = bb
	cE = a8
	cF = bc
	goto S
O:
	a7 = 0
	a8 = ct
	a9 = aM
	goto v
P:
	cy = 25 - int32(uint32(aj)>>1)
	goto Q
bA:
	a7 = a6
	a8 = a2
	a9 = a3
	goto v
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(a0)>>29)&4)+16))
	if a4 == a5 {
		goto bB
	}
	cA = a4
bC:
	if a4 != 0 {
		goto bD
	}
	a6 = aY
bE:
	if a5 != 0 {
		F = a5
		aY = a6
		aZ = a2
		a0 = a0 << 1
		cz = a3
		goto R
	}
	goto bA
bB:
	cA = aY
	goto bC
bD:
	a6 = cA
	goto bE
by:
	ba = 0
	cB = int32(2) << (uint(aj) % 32)
	cC = int32(int64(cB)|int64(ba-cB)) & E
	if cC == ba {
		e = q
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cC)<<2)+uint32(_consts[51])))
	bb = e2
	bc = ba
	goto bz
U:
	bd = aC
	goto V
W:
	be = ak
	goto X
Y:
	bf = cH
	goto Z
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cI
	t = aD
	goto p
ac:
	cL = cJ
	cM = i + 20
	goto ae
a6:
	R = *(*int32)(unsafe.Add(a, _consts[78]))
	aE = ap - e
	if 16 <= uint32(aE) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap | 3
	cQ = ap + R
	e7 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = e7 | 1
	cR = 0
	cS = cR
	cT = cR
bG:
	*(*int32)(unsafe.Add(a, _consts[52])) = cS
	*(*int32)(unsafe.Add(a, _consts[78])) = cT
	x = R + 8
	goto a
bF:
	cP = R + e
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aE | 1
	*(*int32)(unsafe.Add(a, uint32(ap+R))) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e | 3
	cS = aE
	cT = cP
	goto bG
a7:
	cU = e + B
	cV = bh - e
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cV | 1
	*(*int32)(unsafe.Add(a, _consts[49])) = cU
	*(*int32)(unsafe.Add(a, _consts[71])) = cV
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e | 3
	x = B + 8
	goto a
a8:
	e9 = *(*int32)(unsafe.Add(a, _consts[73]))
	bj = e9
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[79])) = 48
	x = 0
	goto a
t:
	fa = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if fa&4 != 0 {
		goto q
	}
	if B != 0 {
		goto bH
	}
bI:
	T = base.MemorySize(m) << 16
	if T == -1 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[75]))
	c6 = c5 - 1
	if c6&T != 0 {
		goto bJ
	}
	y = A
bK:
	if uint32(y) <= uint32(e) {
		goto b
	}
	if 2147483646 < uint32(y) {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[81]))
	if c7 != 0 {
		goto bL
	}
bM:
	if y == 0 {
		goto bN
	}
	da = 16
	db = int32(uint32(y) >> (uint(da) % 32))
	if y-db<<(uint(da)%32) != 0 {
		goto w
	}
	if y < 0 {
		goto w
	}
	dc = base.MemoryGrow(m, db)
	a = m.M
	if dc == -1 {
		goto bO
	}
	aF = dc << 16
x:
	if aF != T {
		V = aF
		I = y
		goto y
	}
	g = T
	n = y
	goto e
y:
	if uint32(e+72) <= uint32(I) {
		goto z
	}
	if V == -1 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, _consts[73]))
	W = (dg + (cW - I)) & (0 - dg)
	if 2147483646 < uint32(W) {
		goto bP
	}
	if W == 0 {
		goto bQ
	}
	dh = 16
	di = int32(uint32(W) >> (uint(dh) % 32))
	if W-di<<(uint(dh)%32) != 0 {
		goto A
	}
	if W < 0 {
		goto A
	}
	dj = base.MemoryGrow(m, di)
	a = m.M
	if dj == -1 {
		goto bR
	}
	bk = dj << 16
B:
	if bk != -1 {
		goto bS
	}
	dk = 0
	aG = dk - I
	if aG == dk {
		goto C
	}
	dl = 16
	dm = int32(uint32(aG) >> (uint(dl) % 32))
	if aG-dm<<(uint(dl)%32) != 0 {
		goto D
	}
	if aG < 0 {
		goto D
	}
	fe = base.MemoryGrow(m, dm)
	a = m.M
	if fe == -1 {
		goto bT
	}
C:
	goto b
bU:
	H = (cY - bh) & cZ
	if 2147483646 < uint32(H) {
		goto b
	}
	if H == 0 {
		goto bV
	}
	dd = 16
	de = int32(uint32(H) >> (uint(dd) % 32))
	if H-de<<(uint(dd)%32) != 0 {
		goto E
	}
	if H < 0 {
		goto E
	}
	df = base.MemoryGrow(m, de)
	a = m.M
	if df == -1 {
		goto bW
	}
	U = df << 16
F:
	fc = *(*int32)(unsafe.Add(a, uint32(S)))
	fd = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if U == fc+fd {
		goto a4
	}
	V = U
	I = H
	goto y
bH:
	S = 18896744
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(c3) <= uint32(B) {
		goto bY
	}
bZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if c4 != 0 {
		S = c4
		goto bX
	}
	goto bI
bY:
	fb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(B) < uint32(c3+fb) {
		goto bU
	}
	goto bZ
bJ:
	y = A - T + (c6+T)&(0-c5)
	goto bK
bL:
	c8 = *(*int32)(unsafe.Add(a, _consts[60]))
	c9 = c8 + y
	if uint32(c9) <= uint32(c8) {
		goto b
	}
	if uint32(c7) < uint32(c9) {
		goto b
	}
	goto bM
bN:
	aF = base.MemorySize(m) << 16
	goto x
w:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, _consts[79])) = 48
	aF = -1
	goto x
bV:
	U = base.MemorySize(m) << 16
	goto F
E:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, _consts[79])) = 48
	U = -1
	goto F
z:
	if V != -1 {
		g = V
		n = I
		goto e
	}
	goto b
bP:
	g = V
	n = I
	goto e
bQ:
	bk = base.MemorySize(m) << 16
	goto B
A:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, _consts[79])) = 48
	bk = -1
	goto B
bS:
	g = V
	n = W + I
	goto e
D:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	*(*int32)(unsafe.Add(a, _consts[79])) = 48
	goto C
a2:
	X = base.MemorySize(m) << 16
	goto s
r:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, _consts[79])) = 48
	X = -1
	goto s
aU:
	*(*int32)(unsafe.Add(a, _consts[59])) = bm
	goto aV
k:
	fq = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(g) < uint32(fq) {
		goto b0
	}
b1:
	J = 18896744
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if g+n != bn {
		goto b3
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if fr&8 == 0 {
		goto aH
	}
b4:
	aH = 18896744
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(dL) <= uint32(d) {
		goto b6
	}
b7:
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aH = ft
	goto b5
b8:
	if uint32(g) <= uint32(d) {
		goto k
	}
	if uint32(d) < uint32(dr) {
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if fm&8 != 0 {
		goto k
	}
	dG = (-8 - d) & 15
	dH = d + dG
	fn = 18896308
	fo = *(*int32)(unsafe.Add(a, _consts[71]))
	dI = fo + n
	dJ = dI - dG
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dJ | 1
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = ds + n
	fp = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = fp
	*(*int32)(unsafe.Add(a, _consts[71])) = dJ
	*(*int32)(unsafe.Add(a, _consts[49])) = dH
	*(*int32)(unsafe.Add(a, uint32(d+dI)+4)) = 56
	goto m
aW:
	Y = 18896744
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if g == dr+ds {
		goto b8
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if dt != 0 {
		Y = dt
		goto b9
	}
	goto k
aX:
	dv = du
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, _consts[55])) = g
	goto a0
b0:
	*(*int32)(unsafe.Add(a, _consts[55])) = g
	goto b1
b3:
	dK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if dK != 0 {
		J = dK
		goto b2
	}
	goto b4
ca:
	dM = 15
	dN = (-8 - g) & dM
	dO = g + dN
	dP = 56
	dQ = n - dP
	dR = dQ - dN
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = dR | 1
	*(*int32)(unsafe.Add(a, uint32(g+dQ)+4)) = dP
	dS = aI + (55-aI)&dM - 63
	if uint32(dS) < uint32(d+16) {
		goto cb
	}
	w = dS
cc:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 35
	fu = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = fu
	*(*int32)(unsafe.Add(a, _consts[71])) = dR
	*(*int32)(unsafe.Add(a, _consts[49])) = dO
	fv = 18896752
	f3 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = f3
	fw = 18896744
	f4 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = f4
	*(*int32)(unsafe.Add(a, _consts[84])) = w + 8
	*(*int32)(unsafe.Add(a, _consts[58])) = n
	*(*int32)(unsafe.Add(a, _consts[54])) = g
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	bo = w + 36
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = 7
	dT = bo + 4
	if uint32(dT) < uint32(aI) {
		bo = dT
		goto cd
	}
	if d == w {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = fx & -2
	z = w - d
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z | 1
	if uint32(z) <= 255 {
		goto ce
	}
	if uint32(z) <= 16777215 {
		goto cf
	}
	Z = 31
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	br = Z << 2
	dZ = *(*int32)(unsafe.Add(a, _consts[50]))
	d0 = int32(1) << (uint(Z) % 32)
	if dZ&d0 == 0 {
		goto ch
	}
	if Z != 31 {
		goto ci
	}
	d1 = 0
cj:
	fz = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[51])))
	bs = z << (uint(d1) % 32)
	K = fz
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if fA&-8 == z {
		goto cl
	}
	d2 = K + int32(uint32(bs)>>29)&4
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+16))
	if d3 != 0 {
		bs = bs << 1
		K = d3
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d2+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
cm:
	bt = d
	bu = d
	bv = 8
	bw = 12
G:
	*(*int32)(unsafe.Add(a, uint32(bw+d))) = bt
	*(*int32)(unsafe.Add(a, uint32(d+bv))) = bu
	goto m
b6:
	fs = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = dL + fs
	if uint32(d) < uint32(aI) {
		goto ca
	}
	goto b7
cb:
	w = d
	goto cc
ce:
	bp = z & 248
	dU = bp + 18896336
	dV = *(*int32)(unsafe.Add(a, _consts[82]))
	dW = int32(1) << (uint(int32(uint32(z)>>3)) % 32)
	if dV&dW == 0 {
		goto cn
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[83])))
	bq = fy
co:
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[83]))) = d
	bt = bq
	bu = dU
	bv = 12
	bw = 8
	goto G
cn:
	*(*int32)(unsafe.Add(a, _consts[82])) = int32(int64(dV) | int64(dW))
	bq = dU
	goto co
cf:
	dX = base.I32_clz(int32(uint32(z) >> 8))
	dY = 1
	Z = int32(uint32(z)>>(uint(38-dX)%32))&dY | dX<<(uint(dY)%32) ^ 62
	goto cg
cl:
	d4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d4
	bt = K
	bu = 0
	bv = 24
	bw = 12
	goto G
ch:
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, _consts[50])) = int32(int64(dZ) | int64(d0))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = br + 18896600
	goto cm
ci:
	d1 = 25 - int32(uint32(Z)>>1)
	goto cj
aI:
	*(*int32)(unsafe.Add(a, _consts[49])) = c
	fE = 18896308
	fF = *(*int32)(unsafe.Add(a, _consts[71]))
	ea = fF + aJ
	*(*int32)(unsafe.Add(a, _consts[71])) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ea | 1
	goto g
aJ:
	*(*int32)(unsafe.Add(a, _consts[78])) = c
	fH = 18896304
	fI = *(*int32)(unsafe.Add(a, _consts[52]))
	aK = fI + aJ
	*(*int32)(unsafe.Add(a, _consts[52])) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK | 1
	*(*int32)(unsafe.Add(a, uint32(c+aK))) = aK
	goto g
aK:
	eb = aq & -8
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(aq) <= 255 {
		goto cp
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if L != j {
		goto cq
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ed != 0 {
		goto cr
	}
	ee = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ee == 0 {
		goto cs
	}
	ef = ee
	eg = j + 16
ct:
	as = eg
	at = ef
	bA = as
	N = at
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if eh != 0 {
		as = N + 20
		at = eh
		bA = as
		N = at
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ei != 0 {
		as = N + 16
		at = ei
		bA = as
		N = at
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	r = N
I:
	if ar == 0 {
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ek = ej << 2
	fL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[51])))
	if fL == j {
		goto cu
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if j == fO {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = r
cw:
	if r == 0 {
		goto f
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ar
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bB != 0 {
		goto cy
	}
cz:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bC == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = r
f:
	el = j + eb
	fP = *(*int32)(unsafe.Add(a, uint32(el)+4))
	s = aJ + eb
	em = fP
	en = el
	goto aL
cp:
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bz != L {
		*(*int32)(unsafe.Add(a, uint32(L)+8)) = bz
		*(*int32)(unsafe.Add(a, uint32(bz)+12)) = L
		goto f
	}
	fJ = 18896296
	fK = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = fK & base.I32_rotl(int32(-2), int32(uint32(aq)>>3))
	goto f
cq:
	ec = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ec
	r = L
	goto I
cs:
	r = 0
	goto I
cr:
	ef = ed
	eg = j + 20
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[51]))) = r
	if r != 0 {
		goto cx
	}
	fM = 18896300
	fN = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = fN & base.I32_rotl(int32(-2), ej)
	goto f
cv:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = r
	goto cw
cy:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = r
	goto cz
aM:
	bD = s & 248
	eo = bD + 18896336
	ep = *(*int32)(unsafe.Add(a, _consts[82]))
	eq = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if ep&eq == 0 {
		goto cA
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[83])))
	bE = fQ
cB:
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[83]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bE
	goto g
cA:
	*(*int32)(unsafe.Add(a, _consts[82])) = int32(int64(eq) | int64(ep))
	bE = eo
	goto cB
aN:
	er = base.I32_clz(int32(uint32(s) >> 8))
	es = 1
	aa = int32(uint32(s)>>(uint(38-er)%32))&es | er<<(uint(es)%32) ^ 62
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[51]))) = c
	*(*int32)(unsafe.Add(a, _consts[50])) = int32(int64(et) | int64(eu))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF + 18896600
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto g
aQ:
	ev = 25 - int32(uint32(aa)>>1)
	goto aR
aT:
	ey = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[51]))) = t
	if t != 0 {
		goto ai
	}
	eB = E & base.I32_rotl(int32(-2), ez)
	*(*int32)(unsafe.Add(a, _consts[50])) = eB
	ab = eB
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = t
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = t
	goto ak
al:
	eC = k | q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = eC | 3
	eD = eC + i
	fV = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = fV | 1
	goto i
am:
	bJ = k & 248
	eE = bJ + 18896336
	eF = *(*int32)(unsafe.Add(a, _consts[82]))
	eG = int32(1) << (uint(int32(uint32(k)>>3)) % 32)
	if eF&eG == 0 {
		goto cC
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[83])))
	bK = fW
cD:
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[83]))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bK
	goto i
cC:
	*(*int32)(unsafe.Add(a, _consts[82])) = int32(int64(eG) | int64(eF))
	bK = eE
	goto cD
an:
	eH = base.I32_clz(int32(uint32(k) >> 8))
	eI = 1
	ac = int32(uint32(k)>>(uint(38-eH)%32))&eI | eH<<(uint(eI)%32) ^ 62
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, _consts[50])) = int32(int64(eJ) | int64(ab))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bL + 18896600
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	goto i
aq:
	eK = 25 - int32(uint32(ac)>>1)
	goto ar
at:
	eN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eN
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[51]))) = u
	if u != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = aU & base.I32_rotl(int32(-2), eO)
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = u
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = u
	goto aC
aD:
	eQ = v | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eQ | 3
	eR = eQ + h
	f1 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = f1 | 1
	goto aG
aE:
	bQ = C & -8
	eS = bQ + 18896336
	aL = *(*int32)(unsafe.Add(a, _consts[78]))
	eT = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if eT&Q == 0 {
		goto cE
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[83])))
	bR = f2
cF:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[83]))) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = eS
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bR
	goto aF
cE:
	*(*int32)(unsafe.Add(a, _consts[82])) = int32(int64(eT) | int64(Q))
	bR = eS
	goto cF
}
