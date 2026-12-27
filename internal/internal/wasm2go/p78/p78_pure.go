package p78

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p68"
	"math"
	"unsafe"
)

func Fn413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, jq, jr, js, jt, ju, C, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, as, T, fz, bN, bh, z, q, fA, y, dH, jF, jG, jH, jI, jJ int32
	var jK, jL, c, jM, fB, fC, dI, U, jN, fD, dJ, jO, jP, jQ, jR, jS int32
	var bO, jT, jU, jV, jW, G, r, fE, fF, jX, jY, jZ, j0, j1, j2, j3 int32
	var dK, j4, fG, at, V, j5, j6, dL, dM, au, j7, fH, fI, dN, fJ, j8 int32
	var dO, j9, dP, dQ, ka, kb, bP, bQ, dR, bR, kc, fK, kd, ke, fL, av int32
	var aw, W, ax, kf, fM, fN, fO, fP, kg, kh, dS, ki, fQ, kj, kk, fR int32
	var fS, fT, fU, fV, kl, km, kn, ko, kp, kq, bS, kr, ks, kt, fW, ku int32
	var D, kv, fX, dT, kw, kx, ky, kz, kA, bT, kB, kC, kD, kE, H, s int32
	var fY, fZ, kF, kG, kH, kI, kJ, kK, kL, dU, kM, f0, ay, X, kN, kO int32
	var dV, dW, az, kP, f1, f2, dX, f3, kQ, dY, kR, dZ, d0, kS, kT, bU int32
	var bV, d1, bW, kU, f4, kV, kW, f5, aA, aB, Y, aC, kX, f6, f7, f8 int32
	var f9, kY, kZ, d2, k0, ga, k1, k2, gb, gc, gd, ge, gf, k3, k4, k5 int32
	var k6, k7, k8, bX, k9, la, lb, gg, gh, lc, Z, ld, bi, le, lf, bj int32
	var lg, gi, lh, li, lj, d3, lk, bY, ll, lm, bZ, ln, lo, lp, gj, gk int32
	var bk, b0, lq, lr, aD, ls, gl, lt, gm, lu, lv, P, lw, lx, ly, gn int32
	var lz, lA, b1, b2, gp, d4, d5, lB, lC, lD, lE, lF, lG, lH, lI, bl int32
	var lJ, lK, lL, lM, lN, lO, lP, gq, lQ, lR, gr, lS, lT, lU, lV, lW int32
	var lX, gs, lY, lZ, l2, l3, l4, l5, d6, Q, d7, l6, l7, l8, bm, aa int32
	var l9, gt, ma, mb, mc, d8, md, b3, me, b4, mf, gu, mg, mh, l, mi int32
	var mj, b5, gv, mk, d9, ml, mm, mn, mo, mp, b6, mq, mr, ms, mt, I int32
	var t, gw, gx, mu, mv, mw, mx, my, mz, mA, ea, mB, gy, aE, ab, mC int32
	var mD, eb, ec, aF, mE, gz, gA, ed, gB, mF, ee, mG, ef, eg, mH, mI int32
	var b7, b8, eh, b9, mJ, gC, mK, mL, gD, aG, aH, ac, aI, mM, gE, gF int32
	var gG, gH, mN, mO, ei, mP, gI, mQ, mR, gJ, gK, gL, gM, gN, mS, mT int32
	var mU, mV, mW, mX, ca, mY, mZ, m0, gO, m1, cb, m2, bn, m3, m4, m5 int32
	var m6, m7, aJ, m8, m9, na, nb, nc, nd, ej, aK, cc, gP, cd, ce, ne int32
	var nf, ng, nh, ni, nj, nk, bo, nl, nm, cf, cg, ad, nn, gQ, no, np int32
	var gR, nq, nr, ch, ns, gS, nt, nu, ek, gT, nv, nw, gU, gV, nx, ci int32
	var cj, ck, ny, nz, nA, bp, nB, el, nC, nD, cl, nE, nF, nG, cm, nH int32
	var gW, cn, co, cp, cq, cr, nI, nJ, nK, nL, nM, nN, aL, nO, nP, nQ int32
	var gX, nR, p, nS, bq, nT, gY, em, nU, nV, nW, nX, nY, cs, nZ, n0 int32
	var n1, n2, J, u, gZ, g0, n3, n4, n5, n6, n7, n8, n9, en, oa, g1 int32
	var aM, ae, ob, oc, eo, ep, aN, od, g2, g3, eq, g4, oe, er, of, es int32
	var et, og, oh, ct, cu, eu, cv, oi, g5, oj, ok, g6, aO, aP, af, aQ int32
	var ol, g7, g8, g9, ha, om, on, ev, oo, hb, op, oq, hc, hd, he, hf int32
	var hg, or, os, ot, ou, ov, ow, cw, ox, oy, oz, hh, oA, br, oB, oC int32
	var bs, hi, oD, bt, oE, oF, oG, oH, oI, aR, oJ, oK, oL, oM, oN, oO int32
	var ew, aS, cx, hj, cy, cz, oP, oQ, oR, oS, oT, oU, oV, bu, oW, oX int32
	var cA, cB, ag, oY, hk, oZ, o0, hl, o1, o2, cC, o3, hm, o4, o5, ex int32
	var hn, o6, o7, ho, hp, o8, cD, cE, cF, o9, pa, pb, bv, pc, ey, pd int32
	var pe, cG, pf, pg, ph, cH, pi, hq, cI, cJ, cK, cL, cM, pj, pk, pl int32
	var pm, pn, po, aT, pp, pq, pr, hr, ps, hs, n, pt, ht, ah, bw, pu int32
	var ez, pv, pw, px, py, pz, cN, pA, pB, pC, pD, K, v, hu, hv, pE int32
	var pF, pG, pH, pI, pJ, pK, eA, pL, hw, aU, ai, pM, pN, eB, eC, aV int32
	var pO, hx, hy, eD, hz, pP, eE, pQ, eF, eG, pR, pS, cO, cP, eH, cQ int32
	var pT, hA, pU, pV, hB, aW, aX, aj, aY, pW, hC, hD, hE, hF, pX, pY int32
	var eI, pZ, hG, p0, p1, hH, hI, hJ, hK, hL, p2, p3, p4, p5, p6, p7 int32
	var cR, p8, p9, qa, hM, qb, aZ, qc, qd, bx, hN, qe, by, qf, qg, qh int32
	var qi, qj, a0, qk, ql, qm, qn, qo, qp, eJ, a1, cS, hO, cT, cU, qq int32
	var qr, qs, qt, qu, qv, qw, bz, qx, qy, cV, cW, ak, qz, hP, qA, qB int32
	var hQ, qC, qD, cX, qE, hR, qF, qG, eK, hS, qH, qI, hT, hU, qJ, cY int32
	var cZ, c0, qK, qL, qM, bA, qN, eL, qO, qP, c1, qQ, qR, qS, c2, qT int32
	var hV, c3, c4, c5, c6, c7, qU, qV, qW, qX, qY, qZ, a2, q0, q1, q2 int32
	var hW, q3, hX, o, q4, eM, q5, q6, q7, q8, q9, c8, ra, rb, rc, rd int32
	var L, w, hY, hZ, re, rf, rg, rh, ri, rj, rk, eN, rl, h0, a3, al int32
	var rm, rn, eO, eP, a4, ro, h1, h2, eQ, h3, rp, eR, rq, eS, eT, rr int32
	var rs, c9, da, eU, db, rt, h4, ru, rv, h5, a5, a6, am, a7, rw, h6 int32
	var h7, h8, h9, rx, ry, eV, rz, ia, rA, rB, ib, ic, id, ie, ig, rC int32
	var rD, rE, rF, rG, rH, dc, rI, rJ, rK, ih, rL, R, rM, rN, bB, ii int32
	var rO, bC, rP, rQ, rR, rS, rT, a8, rU, rV, rW, rX, rY, rZ, eW, a9 int32
	var dd, ij, de, df, r0, r1, r2, r3, r4, r5, r6, bD, r7, r8, dg, dh int32
	var an, r9, ik, sa, sb, il, sc, sd, di, se, im, sf, sg, eX, in, sh int32
	var si, io, ip, sj, dj, dk, dl, sk, sl, sm, bE, sn, eY, so, sp, dm int32
	var sq, sr, ss, dn, st, iq, do, dp, dq, dr, ds, su, sv, sw, sx, sy int32
	var sz, ba, sA, sB, sC, ir, sD, ao, sE, sF, bF, sG, is, sH, sI, sJ int32
	var eZ, sK, bb, sL, it, bG, iu, sM, iv, sN, e0, sO, sP, sQ, sR, sS int32
	var e1, sT, sU, sV, bH, iw, ix, sW, sX, sY, sZ, s0, s1, s2, iy, s3 int32
	var iz, s4, dt, du, s5, iA, e2, s6, s7, ap, s8, e3, iB, s9, iC, iD int32
	var ta, tb, tc, td, te, tf, e4, tg, th, ti, iE, tj, iF, dv, tk, tl int32
	var iG, tm, tn, dw, to, iH, tp, tq, tr, ts, tt, e5, tu, tv, tw, dx int32
	var e6, iI, tx, ty, tz, tA, tB, tC, tD, iJ, tE, tF, e7, tG, iK, tH int32
	var tI, iL, tJ, tK, tL, tM, tN, tO, tP, e8, tQ, tR, tS, iM, tT, iN int32
	var e9, A, fa, tU, fb, tV, tW, tX, tY, tZ, dy, t0, t1, t2, t3, N int32
	var x, iO, iP, t4, t5, t6, t7, t8, t9, ua, fc, ub, iQ, bc, aq, uc int32
	var ud, fd, fe, bd, ue, iR, iS, ff, iT, uf, fg, ug, fh, fi, uh, ui int32
	var dz, dA, fj, dB, uj, iU, uk, ul, iV, be, bf, ar, bg, um, iW, iX int32
	var iY, iZ, un, uo, fk, up, i0, uq, ur, i1, i2, i3, i4, i5, us, ut int32
	var uu, uv, uw, ux, dC, uy, uz, uA, i6, uB, S, uC, B, uD, i7, uE int32
	var uF, uG, uH, i8, fl, uI, i9, uJ, fm, uK, fn, fo, ja, fp, jb, jc int32
	var jd, je, jf, bI, jg, uL, uM, bJ, uN, jh, uO, uP, uQ, fq, uR, fr int32
	var uS, uT, O, uU, uV, uW, ji, uX, dD, uY, uZ, bK, u0, jj, u1, u2 int32
	var u3, fs, u4, ft, u5, u6, dE, u7, u8, u9, jk, jl, va, dF, vb, vc int32
	var bL, vd, jm, ve, vf, vg, fu, vh, fv, vi, vj, dG, vk, vl, vm, jn int32
	var jo, vn, vo, bM, vp, jp, vq, vr, vs, fw, vt, fx, vu, vv, fy, vw int32
	var vx, vy, vz, d, e, f, g, h, i, j, k, vA, vB, vC, vD, vE int32
	var vF, E, vG, vH, vI int32
	_, _ = lA, vx
	F = 0
	jq = m.G1
	if jq == 2 {
		goto O
	}
	as = l0
	T = l1
	fz = F
	bN = F
	bh = F
	z = F
	q = F
	fA = F
	y = F
	dH = F
P:
	jF = m.G1
	if jF == 2 {
		goto Q
	}
	c = F
R:
	jM = m.G1
	if jM == 0 {
		goto S
	}
	dI = fz
	U = fA
T:
	jN = m.G1
	fD = 0
	if base.B2i32(jN == fD)|base.B2i32(c == fD) != 0 {
		goto U
	}
	D = dI
V:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(c == 1) != 0 {
		goto W
	}
	Z = as
X:
	ld = m.G1
	if ld != 0 {
		goto Y
	}
	bi = base.B2i32(Z == 2)
Z:
	le = m.G1
	if le == 0 {
		goto aa
	}
	bj = bh
ab:
	lg = m.G1
	if bj != 0 {
		goto ac
	}
	gi = 1
ad:
	if gi != 0 {
		goto ae
	}
	bY = bj
af:
	ll = m.G1
	if ll == 0 {
		goto ag
	}
	bZ = bi
ah:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(c == 3) != 0 {
		goto ai
	}
	gj = Z
aj:
	gk = gj
	bk = bZ
	b0 = bY
ak:
	lq = m.G1
	if lq == 0 {
		goto al
	}
	aD = gk
am:
	ls = m.G1
	if aD != 0 {
		goto an
	}
	gl = 1
ao:
	if gl == 0 {
		d6 = aD
		Q = bk
		d7 = b0
		goto o
	}
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(c == 4) != 0 {
		goto ap
	}
	P = b0
aq:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(c == 5) != 0 {
		goto ar
	}
	gn = aD
as:
	lz = m.G1
	if lz == 0 {
		goto at
	}
	d4 = gn
	d5 = bk
au:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(c == 6) != 0 {
		goto av
	}
aw:
	d6 = d4
	Q = d5
	d7 = P
o:
	l6 = m.G1
	if l6 == 0 {
		goto ax
	}
	bm = d6
	aa = d7
ay:
	l9 = m.G1
	if bm != 0 {
		goto az
	}
	gt = 1
aA:
	if gt != 0 {
		goto aB
	}
	b3 = bm
aC:
	me = m.G1
	if me == 0 {
		goto aD
	}
	b4 = D
aE:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(c == 8) != 0 {
		goto aF
	}
	l = b3
aG:
	mi = m.G1
	mj = m.G1
	if mj != 0 {
		goto aH
	}
	b5 = base.B2i32(l == 2)
aI:
	if b5 != 0 {
		goto aJ
	}
	gv = 1
aK:
	if gv == 0 {
		goto n
	}
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(c == 9) != 0 {
		goto aL
	}
	cb = b5
aM:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(c == 10) != 0 {
		goto aN
	}
	p = cb
aO:
	nS = m.G1
	if nS != 0 {
		goto aP
	}
	bq = 2
aQ:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(c == 11) != 0 {
		goto aR
	}
	br = z
aS:
	oB = m.G1
	oC = m.G1
	if oC != 0 {
		goto aT
	}
	bs = base.B2i32(br == 2)
aU:
	if bs != 0 {
		goto aV
	}
	hi = 1
aW:
	if hi != 0 {
		goto aX
	}
	n = bq
aY:
	pt = m.G1
	if pt == 0 {
		goto aZ
	}
	ah = br
	bw = y
a0:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(c == 13) != 0 {
		goto a1
	}
	aZ = bs
a2:
	qc = m.G1
	qd = m.G1
	if qd != 0 {
		goto a3
	}
	bx = base.B2i32(aZ == 2)
a4:
	if bx != 0 {
		goto a5
	}
	hN = 1
a6:
	if hN != 0 {
		goto a7
	}
	o = bw
a8:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(c == 15) != 0 {
		goto a9
	}
	R = aZ
ba:
	rM = m.G1
	rN = m.G1
	if rN != 0 {
		goto bb
	}
	bB = base.B2i32(R == 2)
bc:
	if bB != 0 {
		goto bd
	}
	ii = 1
be:
	if ii != 0 {
		goto bf
	}
	e9 = R
	A = ah
	fa = bB
bg:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(c == 21) != 0 {
		goto bh
	}
	S = e9
bi:
	uC = m.G1
	if uC != 0 {
		goto bj
	}
	B = base.B2i32(S == 2)
bk:
	uD = m.G1
	if uD != 0 {
		goto bl
	}
	if B != 0 {
		bI = p
		jg = S
		goto bm
	}
	i7 = base.B2i32(p&1 == 0)
bn:
	uE = m.G1
	if i7|uE != 0 {
		goto bo
	}
	fl = p >> 1
bp:
	uI = m.G1
	if uI == 0 {
		goto bq
	}
	je = fl
	jf = S
br:
	bI = je
	jg = jf
bm:
	uL = m.G1
	if uL == 0 {
		goto bs
	}
	bJ = jg
bt:
	uN = m.G1
	if bJ != 0 {
		goto bu
	}
	jh = 1
bv:
	if jh != 0 {
		goto bw
	}
	fr = bJ
bx:
	uS = m.G1
	if uS == 0 {
		goto by
	}
	O = fr
bz:
	uU = m.G1
	if base.B2i32(uU == 0)|base.B2i32(c == 24) != 0 {
		goto bA
	}
	ji = bI
bB:
	uX = m.G1
	if uX != 0 {
		goto bC
	}
	dD = base.B2i32(n == 2)
bD:
	uY = m.G1
	if uY == 0 {
		goto bE
	}
	bK = dD
bF:
	u0 = m.G1
	if bK != 0 {
		goto bG
	}
	jj = 1
bH:
	if jj != 0 {
		goto bI
	}
	ft = bK
bJ:
	u5 = m.G1
	if u5 == 0 {
		goto bK
	}
	dE = ft
bL:
	u7 = m.G1
	if base.B2i32(u7 == 0)|base.B2i32(c == 26) != 0 {
		goto bM
	}
	jk = dE
bN:
	jl = jk
bO:
	va = m.G1
	if va != 0 {
		goto bP
	}
	dF = base.B2i32(o == 2)
bQ:
	vb = m.G1
	if vb == 0 {
		goto bR
	}
	bL = dF
bS:
	vd = m.G1
	if bL != 0 {
		goto bT
	}
	jm = 1
bU:
	if jm != 0 {
		goto bV
	}
	fv = bL
bW:
	vi = m.G1
	if vi == 0 {
		goto bX
	}
	dG = fv
bY:
	vk = m.G1
	if base.B2i32(vk == 0)|base.B2i32(c == 28) != 0 {
		goto bZ
	}
	jn = dG
b0:
	jo = jn
b1:
	vn = m.G1
	if vn == 0 {
		goto b2
	}
	bM = jo
b3:
	vp = m.G1
	if bM != 0 {
		goto b4
	}
	jp = 1
b5:
	if jp != 0 {
		goto b6
	}
	fx = bM
b7:
	vu = m.G1
	if vu == 0 {
		goto b8
	}
	fy = fx
b9:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(c == 30) != 0 {
		goto ca
	}
n:
	vz = m.G1
	if vz == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 40
	ju = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(C)))
	jw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(C)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(C)+24))
	jB = *(*int32)(unsafe.Add(a, uint32(C)+28))
	jC = *(*int32)(unsafe.Add(a, uint32(C)+32))
	jD = *(*int32)(unsafe.Add(a, uint32(C)+36))
	jE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	as = jv
	T = jE
	fz = jw
	bN = jx
	bh = jy
	z = jz
	q = jA
	fA = jB
	y = jC
	dH = jD
	goto P
a:
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = k
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE + 4
	vF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = dH
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI + 40
	m.StepsLeft = b
	return 0
Q:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	c = jL
	goto R
S:
	fB = m.G0
	fC = fB - 32
	m.G0 = fC
	dI = fB
	U = fC
	goto T
U:
	dJ = 0
	jO = m.G1
	if jO == 2 {
		goto cc
	}
	G = 1
	r = as
	fE = dJ
	fF = dJ
cd:
	jX = m.G1
	if jX == 2 {
		goto ce
	}
	dK = dJ
cf:
	j4 = m.G1
	if j4 == 0 {
		goto cg
	}
	at = fE
	V = fF
ch:
	j5 = m.G1
	if j5 == 0 {
		goto ci
	}
	bP = G
	bQ = r
	dR = at
	bR = V
cj:
	kc = m.G1
	fK = 0
	if base.B2i32(kc == fK)|base.B2i32(dK == fK) != 0 {
		goto ck
	}
	fL = dR
cl:
	av = bP
	aw = bQ
	W = fL
	ax = bR
b:
	kf = m.G1
	if kf == 0 {
		goto cm
	}
	fM = av
	fN = aw
	fO = W
	fP = ax
cn:
	kg = m.G1
	if kg == 0 {
		goto co
	}
	dS = fM
cp:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(dK == 1) != 0 {
		goto cq
	}
cr:
	kk = m.G1
	if kk == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ku = m.G1
	if ku == 1 {
		d = as
		e = dI
		f = bN
		g = bh
		h = z
		i = q
		j = y
		k = 0
		goto a
	}
	D = fW
	goto V
cc:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 16
	jS = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(bO)))
	jU = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	G = jT
	r = jW
	fE = jU
	fF = jV
	goto cd
q:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = fV
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = fR
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = fS
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = fT
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = fU
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 16
	fW = 0
	goto p
ce:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	dK = j3
	goto cf
cg:
	fG = 2
	at = fG
	V = base.B2i32(r == fG)
	goto ch
ci:
	if V != 0 {
		av = G
		aw = r
		W = at
		ax = V
		goto b
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if j6 == 0 {
		fM = G
		fN = r
		fO = at
		fP = V
		goto cn
	}
	dL = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if dL <= G {
		av = G
		aw = r
		W = at
		ax = V
		goto b
	}
	if G < 0 {
		goto ct
	}
	au = G
cu:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if j7&32 == 0 {
		goto cv
	}
	fJ = 2
	j8 = *(*int32)(unsafe.Add(a, uint32(r+44)))
	dO = *(*int32)(unsafe.Add(a, uint32(j8+au<<(uint(fJ)%32))))
	if dO == -1 {
		av = au
		aw = r
		W = fJ
		ax = dO
		goto b
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(r+48)))
	dP = dO
	dQ = j9
cw:
	ka = *(*int32)(unsafe.Add(a, uint32(r+12)))
	kb = *(*int32)(unsafe.Add(a, uint32(dQ+au<<2)))
	bP = kb - dP
	bQ = ka
	dR = dQ
	bR = dP
	goto cj
ct:
	dM = G + dL
	if dM <= 0 {
		av = dM
		aw = r
		W = at
		ax = V
		goto b
	}
	au = dM
	goto cu
cv:
	fH = 2
	fI = r + 36
	dN = *(*int32)(unsafe.Add(a, uint32(fI+au<<(uint(fH)%32))))
	if dN == -1 {
		av = au
		aw = r
		W = fH
		ax = dN
		goto b
	}
	dP = dN
	dQ = fI + dL<<2
	goto cw
ck:
	m.StepsLeft = b - 1
	kd = Fn7511(m, bQ, bR, bP)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		fR = bP
		fS = bQ
		fT = dR
		fU = bR
		fV = 0
		goto q
	}
	fL = kd
	goto cl
cm:
	fW = W
	goto p
co:
	kh = *(*int32)(unsafe.Add(a, _consts[0]))
	dS = kh
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn3887(m, dS, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	fQ = 1
	kj = m.G1
	if kj == fQ {
		fR = dS
		fS = fN
		fT = fO
		fU = fP
		fV = fQ
		goto q
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	fX = 2
	dT = 0
	kw = m.G1
	if kw == fX {
		goto cx
	}
	H = fX
	s = as
	fY = dT
	fZ = dT
cy:
	kF = m.G1
	if kF == 2 {
		goto cz
	}
	dU = dT
cA:
	kM = m.G1
	if kM == 0 {
		goto cB
	}
	ay = fY
	X = fZ
cC:
	kN = m.G1
	if kN == 0 {
		goto cD
	}
	bU = H
	bV = s
	d1 = ay
	bW = X
cE:
	kU = m.G1
	f4 = 0
	if base.B2i32(kU == f4)|base.B2i32(dU == f4) != 0 {
		goto cF
	}
	f5 = d1
cG:
	aA = bU
	aB = bV
	Y = f5
	aC = bW
c:
	kX = m.G1
	if kX == 0 {
		goto cH
	}
	f6 = aA
	f7 = aB
	f8 = Y
	f9 = aC
cI:
	kY = m.G1
	if kY == 0 {
		goto cJ
	}
	d2 = f6
cK:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(dU == 1) != 0 {
		goto cL
	}
cM:
	k2 = m.G1
	if k2 == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gh = 1
	lc = m.G1
	if lc == gh {
		d = as
		e = D
		f = bN
		g = bh
		h = z
		i = q
		j = y
		k = gh
		goto a
	}
	Z = gg
	goto X
cx:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 16
	kA = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(bT)))
	kC = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	H = kB
	s = kE
	fY = kC
	fZ = kD
	goto cy
s:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = gf
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = gb
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = ge
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 16
	gg = 0
	goto r
cz:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	dU = kL
	goto cA
cB:
	f0 = 2
	ay = f0
	X = base.B2i32(s == f0)
	goto cC
cD:
	if X != 0 {
		aA = H
		aB = s
		Y = ay
		aC = X
		goto c
	}
	kO = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if kO == 0 {
		f6 = H
		f7 = s
		f8 = ay
		f9 = X
		goto cI
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if dV <= H {
		aA = H
		aB = s
		Y = ay
		aC = X
		goto c
	}
	if H < 0 {
		goto cO
	}
	az = H
cP:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if kP&32 == 0 {
		goto cQ
	}
	f3 = 2
	kQ = *(*int32)(unsafe.Add(a, uint32(s+44)))
	dY = *(*int32)(unsafe.Add(a, uint32(kQ+az<<(uint(f3)%32))))
	if dY == -1 {
		aA = az
		aB = s
		Y = f3
		aC = dY
		goto c
	}
	kR = *(*int32)(unsafe.Add(a, uint32(s+48)))
	dZ = dY
	d0 = kR
cR:
	kS = *(*int32)(unsafe.Add(a, uint32(s+12)))
	kT = *(*int32)(unsafe.Add(a, uint32(d0+az<<2)))
	bU = kT - dZ
	bV = kS
	d1 = d0
	bW = dZ
	goto cE
cO:
	dW = H + dV
	if dW <= 0 {
		aA = dW
		aB = s
		Y = ay
		aC = X
		goto c
	}
	az = dW
	goto cP
cQ:
	f1 = 2
	f2 = s + 36
	dX = *(*int32)(unsafe.Add(a, uint32(f2+az<<(uint(f1)%32))))
	if dX == -1 {
		aA = az
		aB = s
		Y = f1
		aC = dX
		goto c
	}
	dZ = dX
	d0 = f2 + dV<<2
	goto cR
cF:
	m.StepsLeft = b - 1
	kV = Fn7511(m, bV, bW, bU)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		gb = bU
		gc = bV
		gd = d1
		ge = bW
		gf = 0
		goto s
	}
	f5 = kV
	goto cG
cH:
	gg = Y
	goto r
cJ:
	kZ = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = kZ
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn3887(m, d2, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	ga = 1
	k1 = m.G1
	if k1 == ga {
		gb = d2
		gc = f7
		gd = f8
		ge = f9
		gf = ga
		goto s
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bi = bN
	goto Z
aa:
	if bi != 0 {
		gk = Z
		bk = bi
		b0 = bh
		goto ak
	}
	lf = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = lf
	goto ab
ac:
	gi = lg
	goto ad
ae:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(c == 2) != 0 {
		goto cS
	}
	d3 = bj
cT:
	lk = m.G1
	if lk == 0 {
		goto cU
	}
cV:
	bY = d3
	goto af
cS:
	m.StepsLeft = b - 1
	li = Fn7829(m, 16874517, 4)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		d = Z
		e = D
		f = bi
		g = bj
		h = z
		i = q
		j = y
		k = 2
		goto a
	}
	d3 = li
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[1])) = d3
	goto cV
ag:
	m.StepsLeft = b - 1
	lm = Fn7835(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = lm
	goto ah
ai:
	m.StepsLeft = b - 1
	lo = Fn4667(m, T, bZ, Z)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		d = Z
		e = D
		f = bZ
		g = bY
		h = z
		i = q
		j = y
		k = 3
		goto a
	}
	gj = lo
	goto aj
al:
	lr = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = base.B2i32(lr != 2)
	goto am
an:
	gl = ls
	goto ao
ap:
	gm = 1
	m.StepsLeft = b - 1
	lu = Fn6864(m, 17205312, 90, gm)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == gm {
		d = aD
		e = D
		f = bk
		g = b0
		h = z
		i = q
		j = y
		k = 4
		goto a
	}
	P = lu
	goto aq
ar:
	m.StepsLeft = b - 1
	lx = Fn5968(m, P)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		d = aD
		e = D
		f = bk
		g = P
		h = z
		i = q
		j = y
		k = 5
		goto a
	}
	gn = lx
	goto as
at:
	lA = 18688072
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b1 == 2 {
		goto cW
	}
	b2 = b1
cX:
	*(*int32)(unsafe.Add(a, _consts[2])) = b2
	gp = base.B2i32(b1 != 2)
	if b1 != 2 {
		d6 = gp
		Q = b2
		d7 = P
		goto o
	}
	d4 = gp
	d5 = b2
	goto au
cW:
	b2 = P
	goto cX
av:
	lC = m.G1
	if lC == 2 {
		goto cY
	}
	bl = P
cZ:
	lJ = m.G1
	if lJ == 2 {
		goto c0
	}
	gq = 0
c1:
	lQ = m.G1
	if lQ == 0 {
		goto c2
	}
c3:
	lR = m.G1
	gr = 0
	if base.B2i32(lR == gr)|base.B2i32(gq == gr) != 0 {
		goto c4
	}
i:
	l5 = m.G1
	if l5 == 1 {
		d = d4
		e = D
		f = d5
		g = P
		h = z
		i = q
		j = y
		k = 6
		goto a
	}
	goto aw
cY:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	bl = lI
	goto cZ
c5:
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = 0
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	gs = 4
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + gs
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = bl
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + gs
	goto i
c0:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 4
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	gq = lP
	goto c1
c2:
	if bl == 0 {
		goto i
	}
	if bl&3 != 0 {
		goto i
	}
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn8696(m, bl)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		goto c5
	}
	goto i
ax:
	l7 = *(*int32)(unsafe.Add(a, _consts[2]))
	l8 = *(*int32)(unsafe.Add(a, _consts[3]))
	bm = l8
	aa = l7
	goto ay
az:
	gt = l9
	goto aA
aB:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(c == 7) != 0 {
		goto c6
	}
	d8 = bm
c7:
	md = m.G1
	if md == 0 {
		goto c8
	}
c9:
	b3 = d8
	goto aC
c6:
	m.StepsLeft = b - 1
	mb = Fn7829(m, 16856898, 5)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		d = bm
		e = D
		f = Q
		g = aa
		h = z
		i = q
		j = y
		k = 7
		goto a
	}
	d8 = mb
	goto c7
c8:
	*(*int32)(unsafe.Add(a, _consts[3])) = d8
	goto c9
aD:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = D
	b4 = U + 16
	goto aE
aF:
	gu = 1
	m.StepsLeft = b - 1
	mg = Fn8516(m, aa, b3, gu, b4)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == gu {
		d = b3
		e = b4
		f = Q
		g = aa
		h = z
		i = q
		j = y
		k = 8
		goto a
	}
	l = mg
	goto aG
aH:
	b5 = b4
	goto aI
aJ:
	gv = mi
	goto aK
aL:
	d9 = 0
	ml = m.G1
	if ml == 2 {
		goto da
	}
	I = 1
	t = l
	gw = d9
	gx = d9
db:
	mu = m.G1
	if mu == 2 {
		goto dc
	}
	ea = d9
dd:
	mB = m.G1
	if mB == 0 {
		goto de
	}
	aE = gw
	ab = gx
df:
	mC = m.G1
	if mC == 0 {
		goto dg
	}
	b7 = I
	b8 = t
	eh = aE
	b9 = ab
dh:
	mJ = m.G1
	gC = 0
	if base.B2i32(mJ == gC)|base.B2i32(ea == gC) != 0 {
		goto di
	}
	gD = eh
dj:
	aG = b7
	aH = b8
	ac = gD
	aI = b9
d:
	mM = m.G1
	if mM == 0 {
		goto dk
	}
	gE = aG
	gF = aH
	gG = ac
	gH = aI
dl:
	mN = m.G1
	if mN == 0 {
		goto dm
	}
	ei = gE
dn:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(ea == 1) != 0 {
		goto do
	}
dp:
	mR = m.G1
	if mR == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m1 = m.G1
	if m1 == 1 {
		d = l
		e = b5
		f = Q
		g = aa
		h = z
		i = q
		j = y
		k = 9
		goto a
	}
	cb = gO
	goto aM
da:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 16
	mp = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(b6)))
	mr = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	I = mq
	t = mt
	gw = mr
	gx = ms
	goto db
u:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = gN
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = gJ
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = gL
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = gM
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 16
	gO = 0
	goto t
dc:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 4
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	ea = mA
	goto dd
de:
	gy = 2
	aE = gy
	ab = base.B2i32(t == gy)
	goto df
dg:
	if ab != 0 {
		aG = I
		aH = t
		ac = aE
		aI = ab
		goto d
	}
	mD = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if mD == 0 {
		gE = I
		gF = t
		gG = aE
		gH = ab
		goto dl
	}
	eb = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if eb <= I {
		aG = I
		aH = t
		ac = aE
		aI = ab
		goto d
	}
	if I < 0 {
		goto dr
	}
	aF = I
ds:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if mE&32 == 0 {
		goto dt
	}
	gB = 2
	mF = *(*int32)(unsafe.Add(a, uint32(t+44)))
	ee = *(*int32)(unsafe.Add(a, uint32(mF+aF<<(uint(gB)%32))))
	if ee == -1 {
		aG = aF
		aH = t
		ac = gB
		aI = ee
		goto d
	}
	mG = *(*int32)(unsafe.Add(a, uint32(t+48)))
	ef = ee
	eg = mG
du:
	mH = *(*int32)(unsafe.Add(a, uint32(t+12)))
	mI = *(*int32)(unsafe.Add(a, uint32(eg+aF<<2)))
	b7 = mI - ef
	b8 = mH
	eh = eg
	b9 = ef
	goto dh
dr:
	ec = I + eb
	if ec <= 0 {
		aG = ec
		aH = t
		ac = aE
		aI = ab
		goto d
	}
	aF = ec
	goto ds
dt:
	gz = 2
	gA = t + 36
	ed = *(*int32)(unsafe.Add(a, uint32(gA+aF<<(uint(gz)%32))))
	if ed == -1 {
		aG = aF
		aH = t
		ac = gz
		aI = ed
		goto d
	}
	ef = ed
	eg = gA + eb<<2
	goto du
di:
	m.StepsLeft = b - 1
	mK = Fn7511(m, b8, b9, b7)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		gJ = b7
		gK = b8
		gL = eh
		gM = b9
		gN = 0
		goto u
	}
	gD = mK
	goto dj
dk:
	gO = ac
	goto t
dm:
	mO = *(*int32)(unsafe.Add(a, _consts[0]))
	ei = mO
	goto dn
do:
	m.StepsLeft = b - 1
	Fn3887(m, ei, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	gI = 1
	mQ = m.G1
	if mQ == gI {
		gJ = ei
		gK = gF
		gL = gG
		gM = gH
		gN = gI
		goto u
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bn = 0
	m3 = m.G1
	if m3 == 2 {
		goto dv
	}
	ej = cb
	aK = 10
	cc = bn
	gP = bn
	cd = bn
	ce = bn
dw:
	ne = m.G1
	if ne == 2 {
		goto dx
	}
	bo = bn
dy:
	nl = m.G1
	if nl == 0 {
		goto dz
	}
	cg = ej
	ad = gP
dA:
	nn = m.G1
	gQ = 0
	if base.B2i32(nn == gQ)|base.B2i32(bo == gQ) != 0 {
		goto dB
	}
	gR = cg
dC:
	nq = m.G1
	if nq == 0 {
		goto dD
	}
	ch = gR
dE:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(bo == 1) != 0 {
		goto dF
	}
dG:
	nu = m.G1
	if nu == 0 {
		goto dH
	}
	ci = ch
	cj = cd
	ck = ce
dI:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(bo == 2) != 0 {
		goto dJ
	}
	bp = ci
dK:
	nB = m.G1
	if nB != 0 {
		goto dL
	}
	el = base.B2i32(cc == 0)
dM:
	nC = m.G1
	if nC == 0 {
		goto dN
	}
	cl = bp
dO:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(bo == 3) != 0 {
		goto dP
	}
dQ:
	nG = m.G1
	if nG == 0 {
		goto dR
	}
	cm = cl
v:
	nH = m.G1
	if nH == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nR = m.G1
	if nR == 1 {
		d = l
		e = cb
		f = Q
		g = aa
		h = z
		i = q
		j = y
		k = 10
		goto a
	}
	p = gX
	goto aO
dv:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 24
	m7 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(m7)))
	m8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m9 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	na = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	nb = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	nc = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	nd = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ej = m8
	aK = nd
	cc = m9
	gP = na
	cd = nb
	ce = nc
	goto dw
j:
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = cr
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 4
	nN = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cn
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = cq
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 24
	gX = 0
	goto w
dx:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	bo = nk
	goto dy
dz:
	nm = m.G0
	cf = nm - 16
	m.G0 = cf
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = ej
	cg = cf + 12
	ad = cf
	goto dA
dB:
	m.StepsLeft = b - 1
	no = Fn7496(m, cg)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		cn = cg
		co = aK
		cp = cd
		cq = ce
		cr = 0
		goto j
	}
	gR = no
	goto dC
dD:
	nr = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ch = nr
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn7500(m, ch)
	a = m.M
	b = m.StepsLeft
	gS = 1
	nt = m.G1
	if nt == gS {
		cn = ch
		co = aK
		cp = cd
		cq = ce
		cr = gS
		goto j
	}
	goto dG
dH:
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	gT = ek + 16
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+1)))
	if nv&32 != 0 {
		goto dT
	}
	gU = gT
dU:
	if cc != 0 {
		goto dV
	}
	gV = ad + 8
dW:
	nx = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	ci = nx
	cj = gU
	ck = gV
	goto dI
dT:
	nw = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = nw
	goto dU
dV:
	gV = 0
	goto dW
dJ:
	m.StepsLeft = b - 1
	nz = Fn3176(m, cj, ci, ck, 0, aK, 7)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		cn = ci
		co = aK
		cp = cj
		cq = ck
		cr = 2
		goto j
	}
	bp = nz
	goto dK
dL:
	el = aK
	goto dM
dN:
	if el != 0 {
		cm = bp
		goto v
	}
	if bp != 2 {
		cm = bp
		goto v
	}
	nD = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cl = nD
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn3181(m, cl)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		cn = cl
		co = el
		cp = cj
		cq = ck
		cr = 3
		goto j
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	m.G0 = ad + 16
	if cm == 2 {
		goto dX
	}
	gW = cm
dY:
	gX = gW
	goto w
dX:
	gW = 1
	goto dY
aP:
	bq = aa
	goto aQ
aR:
	gY = 2
	em = 0
	nU = m.G1
	if nU == gY {
		goto dZ
	}
	J = gY
	u = l
	gZ = em
	g0 = em
d0:
	n3 = m.G1
	if n3 == 2 {
		goto d1
	}
	en = em
d2:
	oa = m.G1
	if oa == 0 {
		goto d3
	}
	aM = gZ
	ae = g0
d4:
	ob = m.G1
	if ob == 0 {
		goto d5
	}
	ct = J
	cu = u
	eu = aM
	cv = ae
d6:
	oi = m.G1
	g5 = 0
	if base.B2i32(oi == g5)|base.B2i32(en == g5) != 0 {
		goto d7
	}
	g6 = eu
d8:
	aO = ct
	aP = cu
	af = g6
	aQ = cv
e:
	ol = m.G1
	if ol == 0 {
		goto d9
	}
	g7 = aO
	g8 = aP
	g9 = af
	ha = aQ
ea:
	om = m.G1
	if om == 0 {
		goto eb
	}
	ev = g7
ec:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(en == 1) != 0 {
		goto ed
	}
ee:
	oq = m.G1
	if oq == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oA = m.G1
	if oA == 1 {
		d = l
		e = p
		f = Q
		g = bq
		h = z
		i = q
		j = y
		k = 11
		goto a
	}
	br = hh
	goto aS
dZ:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 16
	nY = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(nY)))
	nZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	n0 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	n1 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	n2 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	J = nZ
	u = n2
	gZ = n0
	g0 = n1
	goto d0
y:
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = hg
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 4
	ow = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = hc
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = hf
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 16
	hh = 0
	goto x
d1:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 4
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	en = n9
	goto d2
d3:
	g1 = 2
	aM = g1
	ae = base.B2i32(u == g1)
	goto d4
d5:
	if ae != 0 {
		aO = J
		aP = u
		af = aM
		aQ = ae
		goto e
	}
	oc = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if oc == 0 {
		g7 = J
		g8 = u
		g9 = aM
		ha = ae
		goto ea
	}
	eo = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if eo <= J {
		aO = J
		aP = u
		af = aM
		aQ = ae
		goto e
	}
	if J < 0 {
		goto eg
	}
	aN = J
eh:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if od&32 == 0 {
		goto ei
	}
	g4 = 2
	oe = *(*int32)(unsafe.Add(a, uint32(u+44)))
	er = *(*int32)(unsafe.Add(a, uint32(oe+aN<<(uint(g4)%32))))
	if er == -1 {
		aO = aN
		aP = u
		af = g4
		aQ = er
		goto e
	}
	of = *(*int32)(unsafe.Add(a, uint32(u+48)))
	es = er
	et = of
ej:
	og = *(*int32)(unsafe.Add(a, uint32(u+12)))
	oh = *(*int32)(unsafe.Add(a, uint32(et+aN<<2)))
	ct = oh - es
	cu = og
	eu = et
	cv = es
	goto d6
eg:
	ep = J + eo
	if ep <= 0 {
		aO = ep
		aP = u
		af = aM
		aQ = ae
		goto e
	}
	aN = ep
	goto eh
ei:
	g2 = 2
	g3 = u + 36
	eq = *(*int32)(unsafe.Add(a, uint32(g3+aN<<(uint(g2)%32))))
	if eq == -1 {
		aO = aN
		aP = u
		af = g2
		aQ = eq
		goto e
	}
	es = eq
	et = g3 + eo<<2
	goto ej
d7:
	m.StepsLeft = b - 1
	oj = Fn7511(m, cu, cv, ct)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		hc = ct
		hd = cu
		he = eu
		hf = cv
		hg = 0
		goto y
	}
	g6 = oj
	goto d8
d9:
	hh = af
	goto x
eb:
	on = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = on
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn3887(m, ev, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	hb = 1
	op = m.G1
	if op == hb {
		hc = ev
		hd = g8
		he = g9
		hf = ha
		hg = hb
		goto y
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bs = Q
	goto aU
aV:
	hi = oB
	goto aW
aX:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(c == 12) != 0 {
		goto ek
	}
	hs = bq
el:
	n = hs
	goto aY
ek:
	bt = 0
	oE = m.G1
	if oE == 2 {
		goto em
	}
	ew = br
	aS = 10
	cx = bt
	hj = bt
	cy = bt
	cz = bt
en:
	oP = m.G1
	if oP == 2 {
		goto eo
	}
	bu = bt
ep:
	oW = m.G1
	if oW == 0 {
		goto eq
	}
	cB = ew
	ag = hj
er:
	oY = m.G1
	hk = 0
	if base.B2i32(oY == hk)|base.B2i32(bu == hk) != 0 {
		goto es
	}
	hl = cB
et:
	o1 = m.G1
	if o1 == 0 {
		goto eu
	}
	cC = hl
ev:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(bu == 1) != 0 {
		goto ew
	}
ex:
	o5 = m.G1
	if o5 == 0 {
		goto ey
	}
	cD = cC
	cE = cy
	cF = cz
ez:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(bu == 2) != 0 {
		goto eA
	}
	bv = cD
eB:
	pc = m.G1
	if pc != 0 {
		goto eC
	}
	ey = base.B2i32(cx == 0)
eD:
	pd = m.G1
	if pd == 0 {
		goto eE
	}
	cG = bv
eF:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(bu == 3) != 0 {
		goto eG
	}
eH:
	ph = m.G1
	if ph == 0 {
		goto eI
	}
	cH = cG
z:
	pi = m.G1
	if pi == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ps = m.G1
	if ps == 1 {
		d = l
		e = p
		f = bs
		g = bq
		h = br
		i = q
		j = y
		k = 12
		goto a
	}
	hs = hr
	goto el
em:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 24
	oI = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(oI)))
	oJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	oK = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	oM = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	oN = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ew = oJ
	aS = oO
	cx = oK
	hj = oL
	cy = oM
	cz = oN
	goto en
k:
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = cM
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 4
	po = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cI
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = cL
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 24
	hr = 0
	goto A
eo:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	bu = oV
	goto ep
eq:
	oX = m.G0
	cA = oX - 16
	m.G0 = cA
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = ew
	cB = cA + 12
	ag = cA
	goto er
es:
	m.StepsLeft = b - 1
	oZ = Fn7496(m, cB)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == 1 {
		cI = cB
		cJ = aS
		cK = cy
		cL = cz
		cM = 0
		goto k
	}
	hl = oZ
	goto et
eu:
	o2 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cC = o2
	goto ev
ew:
	m.StepsLeft = b - 1
	Fn7500(m, cC)
	a = m.M
	b = m.StepsLeft
	hm = 1
	o4 = m.G1
	if o4 == hm {
		cI = cC
		cJ = aS
		cK = cy
		cL = cz
		cM = hm
		goto k
	}
	goto ex
ey:
	ex = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	hn = ex + 16
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+1)))
	if o6&32 != 0 {
		goto eK
	}
	ho = hn
eL:
	if cx != 0 {
		goto eM
	}
	hp = ag + 8
eN:
	o8 = *(*int32)(unsafe.Add(a, uint32(ex+12)))
	cD = o8
	cE = ho
	cF = hp
	goto ez
eK:
	o7 = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = o7
	goto eL
eM:
	hp = 0
	goto eN
eA:
	m.StepsLeft = b - 1
	pa = Fn3176(m, cE, cD, cF, 0, aS, 7)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		cI = cD
		cJ = aS
		cK = cE
		cL = cF
		cM = 2
		goto k
	}
	bv = pa
	goto eB
eC:
	ey = aS
	goto eD
eE:
	if ey != 0 {
		cH = bv
		goto z
	}
	if bv != 2 {
		cH = bv
		goto z
	}
	pe = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cG = pe
	goto eF
eG:
	m.StepsLeft = b - 1
	Fn3181(m, cG)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		cI = cG
		cJ = ey
		cK = cE
		cL = cF
		cM = 3
		goto k
	}
	goto eH
eI:
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	m.G0 = ag + 16
	if cH == 2 {
		goto eO
	}
	hq = cH
eP:
	hr = hq
	goto A
eO:
	hq = 1
	goto eP
aZ:
	ht = 2
	ah = ht
	bw = ht
	goto a0
a1:
	ez = 0
	pv = m.G1
	if pv == 2 {
		goto eQ
	}
	K = 3
	v = l
	hu = ez
	hv = ez
eR:
	pE = m.G1
	if pE == 2 {
		goto eS
	}
	eA = ez
eT:
	pL = m.G1
	if pL == 0 {
		goto eU
	}
	aU = hu
	ai = hv
eV:
	pM = m.G1
	if pM == 0 {
		goto eW
	}
	cO = K
	cP = v
	eH = aU
	cQ = ai
eX:
	pT = m.G1
	hA = 0
	if base.B2i32(pT == hA)|base.B2i32(eA == hA) != 0 {
		goto eY
	}
	hB = eH
eZ:
	aW = cO
	aX = cP
	aj = hB
	aY = cQ
f:
	pW = m.G1
	if pW == 0 {
		goto e0
	}
	hC = aW
	hD = aX
	hE = aj
	hF = aY
e1:
	pX = m.G1
	if pX == 0 {
		goto e2
	}
	eI = hC
e3:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(eA == 1) != 0 {
		goto e4
	}
e5:
	p1 = m.G1
	if p1 == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	qb = m.G1
	if qb == 1 {
		d = l
		e = p
		f = bs
		g = n
		h = ah
		i = q
		j = bw
		k = 13
		goto a
	}
	aZ = hM
	goto a2
eQ:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 16
	pz = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(pz)))
	pA = *(*int32)(unsafe.Add(a, uint32(cN)))
	pB = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	pC = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	pD = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	K = pA
	v = pD
	hu = pB
	hv = pC
	goto eR
C:
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = hL
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 4
	p7 = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = hH
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = hI
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = hJ
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = hK
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 16
	hM = 0
	goto B
eS:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	eA = pK
	goto eT
eU:
	hw = 2
	aU = hw
	ai = base.B2i32(v == hw)
	goto eV
eW:
	if ai != 0 {
		aW = K
		aX = v
		aj = aU
		aY = ai
		goto f
	}
	pN = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if pN == 0 {
		hC = K
		hD = v
		hE = aU
		hF = ai
		goto e1
	}
	eB = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if eB <= K {
		aW = K
		aX = v
		aj = aU
		aY = ai
		goto f
	}
	if K < 0 {
		goto e7
	}
	aV = K
e8:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if pO&32 == 0 {
		goto e9
	}
	hz = 2
	pP = *(*int32)(unsafe.Add(a, uint32(v+44)))
	eE = *(*int32)(unsafe.Add(a, uint32(pP+aV<<(uint(hz)%32))))
	if eE == -1 {
		aW = aV
		aX = v
		aj = hz
		aY = eE
		goto f
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(v+48)))
	eF = eE
	eG = pQ
fa:
	pR = *(*int32)(unsafe.Add(a, uint32(v+12)))
	pS = *(*int32)(unsafe.Add(a, uint32(eG+aV<<2)))
	cO = pS - eF
	cP = pR
	eH = eG
	cQ = eF
	goto eX
e7:
	eC = K + eB
	if eC <= 0 {
		aW = eC
		aX = v
		aj = aU
		aY = ai
		goto f
	}
	aV = eC
	goto e8
e9:
	hx = 2
	hy = v + 36
	eD = *(*int32)(unsafe.Add(a, uint32(hy+aV<<(uint(hx)%32))))
	if eD == -1 {
		aW = aV
		aX = v
		aj = hx
		aY = eD
		goto f
	}
	eF = eD
	eG = hy + eB<<2
	goto fa
eY:
	m.StepsLeft = b - 1
	pU = Fn7511(m, cP, cQ, cO)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		hH = cO
		hI = cP
		hJ = eH
		hK = cQ
		hL = 0
		goto C
	}
	hB = pU
	goto eZ
e0:
	hM = aj
	goto B
e2:
	pY = *(*int32)(unsafe.Add(a, _consts[0]))
	eI = pY
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn3887(m, eI, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	hG = 1
	p0 = m.G1
	if p0 == hG {
		hH = eI
		hI = hD
		hJ = hE
		hK = hF
		hL = hG
		goto C
	}
	goto e5
e6:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bx = q
	goto a4
a5:
	hN = qc
	goto a6
a7:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(c == 14) != 0 {
		goto fb
	}
	hX = bw
fc:
	o = hX
	goto a8
fb:
	by = 0
	qf = m.G1
	if qf == 2 {
		goto fd
	}
	eJ = aZ
	a1 = 10
	cS = by
	hO = by
	cT = by
	cU = by
fe:
	qq = m.G1
	if qq == 2 {
		goto ff
	}
	bz = by
fg:
	qx = m.G1
	if qx == 0 {
		goto fh
	}
	cW = eJ
	ak = hO
fi:
	qz = m.G1
	hP = 0
	if base.B2i32(qz == hP)|base.B2i32(bz == hP) != 0 {
		goto fj
	}
	hQ = cW
fk:
	qC = m.G1
	if qC == 0 {
		goto fl
	}
	cX = hQ
fm:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(bz == 1) != 0 {
		goto fn
	}
fo:
	qG = m.G1
	if qG == 0 {
		goto fp
	}
	cY = cX
	cZ = cT
	c0 = cU
fq:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(bz == 2) != 0 {
		goto fr
	}
	bA = cY
fs:
	qN = m.G1
	if qN != 0 {
		goto ft
	}
	eL = base.B2i32(cS == 0)
fu:
	qO = m.G1
	if qO == 0 {
		goto fv
	}
	c1 = bA
fw:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(bz == 3) != 0 {
		goto fx
	}
fy:
	qS = m.G1
	if qS == 0 {
		goto fz
	}
	c2 = c1
D:
	qT = m.G1
	if qT == 0 {
		goto fA
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	q3 = m.G1
	if q3 == 1 {
		d = l
		e = p
		f = aZ
		g = n
		h = ah
		i = bx
		j = bw
		k = 14
		goto a
	}
	hX = hW
	goto fc
fd:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 24
	qj = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(a0)))
	ql = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	qm = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	qn = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	qo = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	qp = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	eJ = qk
	a1 = qp
	cS = ql
	hO = qm
	cT = qn
	cU = qo
	goto fe
l:
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = c7
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 4
	qZ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = c3
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = c6
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 24
	hW = 0
	goto E
ff:
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt - 4
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	bz = qw
	goto fg
fh:
	qy = m.G0
	cV = qy - 16
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = eJ
	cW = cV + 12
	ak = cV
	goto fi
fj:
	m.StepsLeft = b - 1
	qA = Fn7496(m, cW)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		c3 = cW
		c4 = a1
		c5 = cT
		c6 = cU
		c7 = 0
		goto l
	}
	hQ = qA
	goto fk
fl:
	qD = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	cX = qD
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn7500(m, cX)
	a = m.M
	b = m.StepsLeft
	hR = 1
	qF = m.G1
	if qF == hR {
		c3 = cX
		c4 = a1
		c5 = cT
		c6 = cU
		c7 = hR
		goto l
	}
	goto fo
fp:
	eK = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hS = eK + 16
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+1)))
	if qH&32 != 0 {
		goto fB
	}
	hT = hS
fC:
	if cS != 0 {
		goto fD
	}
	hU = ak + 8
fE:
	qJ = *(*int32)(unsafe.Add(a, uint32(eK+12)))
	cY = qJ
	cZ = hT
	c0 = hU
	goto fq
fB:
	qI = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = qI
	goto fC
fD:
	hU = 0
	goto fE
fr:
	m.StepsLeft = b - 1
	qL = Fn3176(m, cZ, cY, c0, 0, a1, 7)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		c3 = cY
		c4 = a1
		c5 = cZ
		c6 = c0
		c7 = 2
		goto l
	}
	bA = qL
	goto fs
ft:
	eL = a1
	goto fu
fv:
	if eL != 0 {
		c2 = bA
		goto D
	}
	if bA != 2 {
		c2 = bA
		goto D
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	c1 = qP
	goto fw
fx:
	m.StepsLeft = b - 1
	Fn3181(m, c1)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		c3 = c1
		c4 = eL
		c5 = cZ
		c6 = c0
		c7 = 3
		goto l
	}
	goto fy
fz:
	base.Wasm_trap_unreachable()
	for {
	}
fA:
	m.G0 = ak + 16
	if c2 == 2 {
		goto fF
	}
	hV = c2
fG:
	hW = hV
	goto E
fF:
	hV = 1
	goto fG
a9:
	eM = 0
	q5 = m.G1
	if q5 == 2 {
		goto fH
	}
	L = 4
	w = l
	hY = eM
	hZ = eM
fI:
	re = m.G1
	if re == 2 {
		goto fJ
	}
	eN = eM
fK:
	rl = m.G1
	if rl == 0 {
		goto fL
	}
	a3 = hY
	al = hZ
fM:
	rm = m.G1
	if rm == 0 {
		goto fN
	}
	c9 = L
	da = w
	eU = a3
	db = al
fO:
	rt = m.G1
	h4 = 0
	if base.B2i32(rt == h4)|base.B2i32(eN == h4) != 0 {
		goto fP
	}
	h5 = eU
fQ:
	a5 = c9
	a6 = da
	am = h5
	a7 = db
g:
	rw = m.G1
	if rw == 0 {
		goto fR
	}
	h6 = a5
	h7 = a6
	h8 = am
	h9 = a7
fS:
	rx = m.G1
	if rx == 0 {
		goto fT
	}
	eV = h6
fU:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(eN == 1) != 0 {
		goto fV
	}
fW:
	rB = m.G1
	if rB == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	rL = m.G1
	if rL == 1 {
		d = l
		e = p
		f = aZ
		g = n
		h = ah
		i = bx
		j = o
		k = 15
		goto a
	}
	R = ih
	goto ba
fH:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 16
	q9 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = *(*int32)(unsafe.Add(a, uint32(c8)))
	rb = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	rd = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	L = ra
	w = rd
	hY = rb
	hZ = rc
	goto fI
G:
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = ig
	rE = m.G2
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = rG + 4
	rH = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ib
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = ic
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = id
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = ie
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK + 16
	ih = 0
	goto F
fJ:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 4
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	eN = rk
	goto fK
fL:
	h0 = 2
	a3 = h0
	al = base.B2i32(w == h0)
	goto fM
fN:
	if al != 0 {
		a5 = L
		a6 = w
		am = a3
		a7 = al
		goto g
	}
	rn = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if rn == 0 {
		h6 = L
		h7 = w
		h8 = a3
		h9 = al
		goto fS
	}
	eO = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if eO <= L {
		a5 = L
		a6 = w
		am = a3
		a7 = al
		goto g
	}
	if L < 0 {
		goto fY
	}
	a4 = L
fZ:
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if ro&32 == 0 {
		goto f0
	}
	h3 = 2
	rp = *(*int32)(unsafe.Add(a, uint32(w+44)))
	eR = *(*int32)(unsafe.Add(a, uint32(rp+a4<<(uint(h3)%32))))
	if eR == -1 {
		a5 = a4
		a6 = w
		am = h3
		a7 = eR
		goto g
	}
	rq = *(*int32)(unsafe.Add(a, uint32(w+48)))
	eS = eR
	eT = rq
f1:
	rr = *(*int32)(unsafe.Add(a, uint32(w+12)))
	rs = *(*int32)(unsafe.Add(a, uint32(eT+a4<<2)))
	c9 = rs - eS
	da = rr
	eU = eT
	db = eS
	goto fO
fY:
	eP = L + eO
	if eP <= 0 {
		a5 = eP
		a6 = w
		am = a3
		a7 = al
		goto g
	}
	a4 = eP
	goto fZ
f0:
	h1 = 2
	h2 = w + 36
	eQ = *(*int32)(unsafe.Add(a, uint32(h2+a4<<(uint(h1)%32))))
	if eQ == -1 {
		a5 = a4
		a6 = w
		am = h1
		a7 = eQ
		goto g
	}
	eS = eQ
	eT = h2 + eO<<2
	goto f1
fP:
	m.StepsLeft = b - 1
	ru = Fn7511(m, da, db, c9)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == 1 {
		ib = c9
		ic = da
		id = eU
		ie = db
		ig = 0
		goto G
	}
	h5 = ru
	goto fQ
fR:
	ih = am
	goto F
fT:
	ry = *(*int32)(unsafe.Add(a, _consts[0]))
	eV = ry
	goto fU
fV:
	m.StepsLeft = b - 1
	Fn3887(m, eV, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	ia = 1
	rA = m.G1
	if rA == ia {
		ib = eV
		ic = h7
		id = h8
		ie = h9
		ig = ia
		goto G
	}
	goto fW
fX:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bB = bx
	goto bc
bd:
	ii = rM
	goto be
bf:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(c == 16) != 0 {
		goto f2
	}
	ao = bB
f3:
	sE = m.G1
	if sE == 0 {
		goto f4
	}
	bF = ah
f5:
	sG = m.G1
	if bF != 0 {
		goto f6
	}
	is = 1
f7:
	if is != 0 {
		goto f8
	}
	bb = bF
f9:
	sL = m.G1
	if sL != 0 {
		goto ga
	}
	it = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bG = it
	iu = base.B2i32(it+1073741824 < 0)
gb:
	sM = m.G1
	if iu|sM == 0 {
		goto gc
	}
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(c == 18) != 0 {
		goto gd
	}
	iF = bG
ge:
	dv = iF
gf:
	tk = m.G1
	if tk == 0 {
		goto gg
	}
gh:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(c == 19) != 0 {
		goto gi
	}
	dw = dv
gj:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(c == 20) != 0 {
		goto gk
	}
	iN = bb
gl:
	e9 = dw
	A = iN
	fa = ao
	goto bg
f2:
	bC = 0
	rP = m.G1
	if rP == 2 {
		goto gm
	}
	eW = R
	a9 = 10
	dd = bC
	ij = bC
	de = bC
	df = bC
gn:
	r0 = m.G1
	if r0 == 2 {
		goto gp
	}
	bD = bC
gq:
	r7 = m.G1
	if r7 == 0 {
		goto gr
	}
	dh = eW
	an = ij
gs:
	r9 = m.G1
	ik = 0
	if base.B2i32(r9 == ik)|base.B2i32(bD == ik) != 0 {
		goto gt
	}
	il = dh
gu:
	sc = m.G1
	if sc == 0 {
		goto gv
	}
	di = il
gw:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(bD == 1) != 0 {
		goto gx
	}
gy:
	sg = m.G1
	if sg == 0 {
		goto gz
	}
	dj = di
	dk = de
	dl = df
gA:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(bD == 2) != 0 {
		goto gB
	}
	bE = dj
gC:
	sn = m.G1
	if sn != 0 {
		goto gD
	}
	eY = base.B2i32(dd == 0)
gE:
	so = m.G1
	if so == 0 {
		goto gF
	}
	dm = bE
gG:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(bD == 3) != 0 {
		goto gH
	}
gI:
	ss = m.G1
	if ss == 0 {
		goto gJ
	}
	dn = dm
H:
	st = m.G1
	if st == 0 {
		goto gK
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	sD = m.G1
	if sD == 1 {
		d = l
		e = p
		f = R
		g = n
		h = ah
		i = bB
		j = o
		k = 16
		goto a
	}
	ao = ir
	goto f3
gm:
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS - 24
	rT = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(rT)))
	rU = *(*int32)(unsafe.Add(a, uint32(a8)))
	rV = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	rW = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	rX = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	rY = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	rZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eW = rU
	a9 = rZ
	dd = rV
	ij = rW
	de = rX
	df = rY
	goto gn
m:
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = ds
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 4
	sz = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = do
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = dq
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = dr
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 24
	ir = 0
	goto I
gp:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 4
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	bD = r6
	goto gq
gr:
	r8 = m.G0
	dg = r8 - 16
	m.G0 = dg
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = eW
	dh = dg + 12
	an = dg
	goto gs
gt:
	m.StepsLeft = b - 1
	sa = Fn7496(m, dh)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		do = dh
		dp = a9
		dq = de
		dr = df
		ds = 0
		goto m
	}
	il = sa
	goto gu
gv:
	sd = *(*int32)(unsafe.Add(a, uint32(an)+12))
	di = sd
	goto gw
gx:
	m.StepsLeft = b - 1
	Fn7500(m, di)
	a = m.M
	b = m.StepsLeft
	im = 1
	sf = m.G1
	if sf == im {
		do = di
		dp = a9
		dq = de
		dr = df
		ds = im
		goto m
	}
	goto gy
gz:
	eX = *(*int32)(unsafe.Add(a, uint32(an)+12))
	in = eX + 16
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+1)))
	if sh&32 != 0 {
		goto gL
	}
	io = in
gM:
	if dd != 0 {
		goto gN
	}
	ip = an + 8
gO:
	sj = *(*int32)(unsafe.Add(a, uint32(eX+12)))
	dj = sj
	dk = io
	dl = ip
	goto gA
gL:
	si = *(*int32)(unsafe.Add(a, uint32(in)))
	io = si
	goto gM
gN:
	ip = 0
	goto gO
gB:
	m.StepsLeft = b - 1
	sl = Fn3176(m, dk, dj, dl, 0, a9, 7)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		do = dj
		dp = a9
		dq = dk
		dr = dl
		ds = 2
		goto m
	}
	bE = sl
	goto gC
gD:
	eY = a9
	goto gE
gF:
	if eY != 0 {
		dn = bE
		goto H
	}
	if bE != 2 {
		dn = bE
		goto H
	}
	sp = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dm = sp
	goto gG
gH:
	m.StepsLeft = b - 1
	Fn3181(m, dm)
	a = m.M
	b = m.StepsLeft
	sr = m.G1
	if sr == 1 {
		do = dm
		dp = eY
		dq = dk
		dr = dl
		ds = 3
		goto m
	}
	goto gI
gJ:
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	m.G0 = an + 16
	if dn == 2 {
		goto gP
	}
	iq = dn
gQ:
	ir = iq
	goto I
gP:
	iq = 1
	goto gQ
f4:
	sF = *(*int32)(unsafe.Add(a, _consts[4]))
	bF = sF
	goto f5
f6:
	is = sG
	goto f7
f8:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(c == 17) != 0 {
		goto gR
	}
	eZ = bF
gS:
	sK = m.G1
	if sK == 0 {
		goto gT
	}
gU:
	bb = eZ
	goto f9
gR:
	m.StepsLeft = b - 1
	sI = Fn7829(m, 16955461, 2)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		d = l
		e = p
		f = R
		g = n
		h = bF
		i = ao
		j = o
		k = 17
		goto a
	}
	eZ = sI
	goto gS
gT:
	*(*int32)(unsafe.Add(a, _consts[4])) = eZ
	goto gU
ga:
	bG = R
	iu = dH
	goto gb
gc:
	iv = 1
	dv = bG<<(uint(iv)%32) | iv
	goto gf
gd:
	e0 = 0
	sO = m.G1
	if sO == 2 {
		goto gV
	}
	bH = bG
	iw = e0
	ix = e0
gW:
	sW = m.G1
	if sW == 2 {
		goto gX
	}
	iy = e0
gY:
	s3 = m.G1
	if s3 == 0 {
		goto gZ
	}
	dt = iw
	du = ix
g0:
	s5 = m.G1
	iA = 0
	if base.B2i32(s5 == iA)|base.B2i32(iy == iA) != 0 {
		goto g1
	}
	ap = dt
g2:
	s8 = m.G1
	if s8 == 0 {
		goto g3
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	tj = m.G1
	if tj == 1 {
		d = l
		e = p
		f = bG
		g = n
		h = bb
		i = ao
		j = o
		k = 18
		goto a
	}
	iF = iE
	goto ge
gV:
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR - 12
	sS = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(sS)))
	sT = *(*int32)(unsafe.Add(a, uint32(e1)))
	sU = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	sV = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	bH = sT
	iw = sU
	ix = sV
	goto gW
g4:
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = 0
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 4
	tf = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = bH
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = du
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti + 12
	iE = 0
	goto J
gX:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 4
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	iy = s2
	goto gY
gZ:
	iz = bH >> 31
	s4 = *(*int32)(unsafe.Add(a, _consts[5]))
	dt = s4
	du = iz ^ bH - iz
	goto g0
g1:
	e2 = 1
	m.StepsLeft = b - 1
	s6 = Fn3147(m, dt, e2, e2)
	a = m.M
	b = m.StepsLeft
	s7 = m.G1
	if s7 == e2 {
		goto g4
	}
	ap = s6
	goto g2
g3:
	e3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if e3&16384 != 0 {
		goto g5
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = du
	iC = e3
	iD = 1
g6:
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = iD
	if bH < 0 {
		goto g7
	}
g8:
	iE = ap
	goto J
g5:
	iB = e3&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ap))) = iB
	iC = iB
	iD = du
	goto g6
g7:
	*(*int32)(unsafe.Add(a, uint32(ap))) = iC & -8193
	goto g8
gg:
	*(*int32)(unsafe.Add(a, uint32(U))) = dv
	goto gh
gi:
	iG = 1
	m.StepsLeft = b - 1
	tm = Fn8516(m, 21, bb, iG, U)
	a = m.M
	b = m.StepsLeft
	tn = m.G1
	if tn == iG {
		d = l
		e = p
		f = dv
		g = n
		h = bb
		i = ao
		j = o
		k = 19
		goto a
	}
	dw = tm
	goto gj
gk:
	iH = 0
	tp = m.G1
	if tp == 2 {
		goto g9
	}
	dx = ao
	e6 = dw
	iI = iH
ha:
	tx = m.G1
	if tx == 2 {
		goto hb
	}
	iJ = iH
hc:
	tE = m.G1
	if tE == 0 {
		goto hd
	}
	e7 = iI
he:
	tG = m.G1
	iK = 0
	if base.B2i32(tG == iK)|base.B2i32(iJ == iK) != 0 {
		goto hf
	}
	iL = dx
hg:
	tJ = m.G1
	if tJ == 0 {
		goto hh
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	tT = m.G1
	if tT == 1 {
		d = l
		e = p
		f = dw
		g = n
		h = bb
		i = ao
		j = o
		k = 20
		goto a
	}
	iN = iM
	goto gl
g9:
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts - 12
	tt = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(tt)))
	tu = *(*int32)(unsafe.Add(a, uint32(e5)))
	tv = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	tw = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	dx = tu
	e6 = tv
	iI = tw
	goto ha
hi:
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = 0
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO + 4
	tP = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = dx
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = e7
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 12
	iM = 0
	goto K
hb:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 4
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	iJ = tD
	goto hc
hd:
	tF = *(*int32)(unsafe.Add(a, _consts[6]))
	e7 = tF
	goto he
hf:
	m.StepsLeft = b - 1
	tH = Fn6761(m, e7, dx, e6)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		goto hi
	}
	iL = tH
	goto hg
hh:
	iM = iL
	goto K
bh:
	fb = 0
	tV = m.G1
	if tV == 2 {
		goto hj
	}
	N = 5
	x = l
	iO = fb
	iP = fb
hk:
	t4 = m.G1
	if t4 == 2 {
		goto hl
	}
	fc = fb
hm:
	ub = m.G1
	if ub == 0 {
		goto hn
	}
	bc = iO
	aq = iP
ho:
	uc = m.G1
	if uc == 0 {
		goto hp
	}
	dz = N
	dA = x
	fj = bc
	dB = aq
hq:
	uj = m.G1
	iU = 0
	if base.B2i32(uj == iU)|base.B2i32(fc == iU) != 0 {
		goto hr
	}
	iV = fj
hs:
	be = dz
	bf = dA
	ar = iV
	bg = dB
h:
	um = m.G1
	if um == 0 {
		goto ht
	}
	iW = be
	iX = bf
	iY = ar
	iZ = bg
hu:
	un = m.G1
	if un == 0 {
		goto hv
	}
	fk = iW
hw:
	up = m.G1
	if base.B2i32(up == 0)|base.B2i32(fc == 1) != 0 {
		goto hx
	}
hy:
	ur = m.G1
	if ur == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	uB = m.G1
	if uB == 1 {
		d = l
		e = p
		f = e9
		g = n
		h = A
		i = fa
		j = o
		k = 21
		goto a
	}
	S = i6
	goto bi
hj:
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY - 16
	tZ = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t0 = *(*int32)(unsafe.Add(a, uint32(dy)))
	t1 = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	t2 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	t3 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	N = t0
	x = t3
	iO = t1
	iP = t2
	goto hk
M:
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = i5
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw + 4
	ux = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = i1
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = i2
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = i3
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = i4
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA + 16
	i6 = 0
	goto L
hl:
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 - 4
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	fc = ua
	goto hm
hn:
	iQ = 2
	bc = iQ
	aq = base.B2i32(x == iQ)
	goto ho
hp:
	if aq != 0 {
		be = N
		bf = x
		ar = bc
		bg = aq
		goto h
	}
	ud = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if ud == 0 {
		iW = N
		iX = x
		iY = bc
		iZ = aq
		goto hu
	}
	fd = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if fd <= N {
		be = N
		bf = x
		ar = bc
		bg = aq
		goto h
	}
	if N < 0 {
		goto hA
	}
	bd = N
hB:
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if ue&32 == 0 {
		goto hC
	}
	iT = 2
	uf = *(*int32)(unsafe.Add(a, uint32(x+44)))
	fg = *(*int32)(unsafe.Add(a, uint32(uf+bd<<(uint(iT)%32))))
	if fg == -1 {
		be = bd
		bf = x
		ar = iT
		bg = fg
		goto h
	}
	ug = *(*int32)(unsafe.Add(a, uint32(x+48)))
	fh = fg
	fi = ug
hD:
	uh = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ui = *(*int32)(unsafe.Add(a, uint32(fi+bd<<2)))
	dz = ui - fh
	dA = uh
	fj = fi
	dB = fh
	goto hq
hA:
	fe = N + fd
	if fe <= 0 {
		be = fe
		bf = x
		ar = bc
		bg = aq
		goto h
	}
	bd = fe
	goto hB
hC:
	iR = 2
	iS = x + 36
	ff = *(*int32)(unsafe.Add(a, uint32(iS+bd<<(uint(iR)%32))))
	if ff == -1 {
		be = bd
		bf = x
		ar = iR
		bg = ff
		goto h
	}
	fh = ff
	fi = iS + fd<<2
	goto hD
hr:
	m.StepsLeft = b - 1
	uk = Fn7511(m, dA, dB, dz)
	a = m.M
	b = m.StepsLeft
	ul = m.G1
	if ul == 1 {
		i1 = dz
		i2 = dA
		i3 = fj
		i4 = dB
		i5 = 0
		goto M
	}
	iV = uk
	goto hs
ht:
	i6 = ar
	goto L
hv:
	uo = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = uo
	goto hw
hx:
	m.StepsLeft = b - 1
	Fn3887(m, fk, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	i0 = 1
	uq = m.G1
	if uq == i0 {
		i1 = fk
		i2 = iX
		i3 = iY
		i4 = iZ
		i5 = i0
		goto M
	}
	goto hy
hz:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	B = fa
	goto bk
bl:
	i7 = B
	goto bn
bo:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(c == 22) != 0 {
		goto hE
	}
	i8 = p
hF:
	fl = i8
	goto bp
hE:
	m.StepsLeft = b - 1
	uG = Fn5792(m, p)
	a = m.M
	b = m.StepsLeft
	uH = m.G1
	if uH == 1 {
		d = l
		e = p
		f = S
		g = n
		h = A
		i = B
		j = o
		k = 22
		goto a
	}
	i8 = uG
	goto hF
bq:
	i9 = base.I32_rem_s(fl, int32(12))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if uJ&32 == 0 {
		goto hG
	}
	uK = *(*int32)(unsafe.Add(a, uint32(S)+16))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(uK))))
	if fn == 80 {
		fp = fn
		goto N
	}
	fo = fn
hH:
	ja = base.B2i32(fo != 112)
	if fo != 112 {
		jb = i9
		jc = ja
		goto hI
	}
	fp = ja
N:
	jb = i9 + 12
	jc = fp
hI:
	jd = 1
	je = jb<<(uint(jd)%32) | jd
	jf = jc
	goto br
hG:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if fm != 80 {
		fo = fm
		goto hH
	}
	fp = fm
	goto N
bs:
	uM = *(*int32)(unsafe.Add(a, _consts[7]))
	bJ = uM
	goto bt
bu:
	jh = uN
	goto bv
bw:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(c == 23) != 0 {
		goto hJ
	}
	fq = bJ
hK:
	uR = m.G1
	if uR == 0 {
		goto hL
	}
hM:
	fr = fq
	goto bx
hJ:
	m.StepsLeft = b - 1
	uP = Fn7829(m, 16819813, 4)
	a = m.M
	b = m.StepsLeft
	uQ = m.G1
	if uQ == 1 {
		d = l
		e = bI
		f = bJ
		g = n
		h = A
		i = B
		j = o
		k = 23
		goto a
	}
	fq = uP
	goto hK
hL:
	*(*int32)(unsafe.Add(a, _consts[7])) = fq
	goto hM
by:
	m.StepsLeft = b - 1
	uT = Fn7835(m, fr)
	a = m.M
	b = m.StepsLeft
	O = uT
	goto bz
bA:
	m.StepsLeft = b - 1
	uV = Fn4667(m, T, O, bI)
	a = m.M
	b = m.StepsLeft
	uW = m.G1
	if uW == 1 {
		d = l
		e = bI
		f = O
		g = n
		h = A
		i = B
		j = o
		k = 24
		goto a
	}
	ji = uV
	goto bB
bC:
	dD = ji
	goto bD
bE:
	if dD != 0 {
		jl = dD
		goto bO
	}
	uZ = *(*int32)(unsafe.Add(a, _consts[8]))
	bK = uZ
	goto bF
bG:
	jj = u0
	goto bH
bI:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(c == 25) != 0 {
		goto hN
	}
	fs = bK
hO:
	u4 = m.G1
	if u4 == 0 {
		goto hP
	}
hQ:
	ft = fs
	goto bJ
hN:
	m.StepsLeft = b - 1
	u2 = Fn7829(m, 16843811, 3)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		d = l
		e = bK
		f = O
		g = n
		h = A
		i = B
		j = o
		k = 25
		goto a
	}
	fs = u2
	goto hO
hP:
	*(*int32)(unsafe.Add(a, _consts[8])) = fs
	goto hQ
bK:
	m.StepsLeft = b - 1
	u6 = Fn7835(m, ft)
	a = m.M
	b = m.StepsLeft
	dE = u6
	goto bL
bM:
	m.StepsLeft = b - 1
	u8 = Fn4667(m, T, dE, n)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == 1 {
		d = l
		e = dE
		f = O
		g = n
		h = A
		i = B
		j = o
		k = 26
		goto a
	}
	jk = u8
	goto bN
bP:
	dF = jl
	goto bQ
bR:
	if dF != 0 {
		jo = dF
		goto b1
	}
	vc = *(*int32)(unsafe.Add(a, _consts[9]))
	bL = vc
	goto bS
bT:
	jm = vd
	goto bU
bV:
	ve = m.G1
	if base.B2i32(ve == 0)|base.B2i32(c == 27) != 0 {
		goto hR
	}
	fu = bL
hS:
	vh = m.G1
	if vh == 0 {
		goto hT
	}
hU:
	fv = fu
	goto bW
hR:
	m.StepsLeft = b - 1
	vf = Fn7829(m, 16906490, 3)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		d = l
		e = bL
		f = O
		g = n
		h = A
		i = B
		j = o
		k = 27
		goto a
	}
	fu = vf
	goto hS
hT:
	*(*int32)(unsafe.Add(a, _consts[9])) = fu
	goto hU
bX:
	m.StepsLeft = b - 1
	vj = Fn7835(m, fv)
	a = m.M
	b = m.StepsLeft
	dG = vj
	goto bY
bZ:
	m.StepsLeft = b - 1
	vl = Fn4667(m, T, dG, o)
	a = m.M
	b = m.StepsLeft
	vm = m.G1
	if vm == 1 {
		d = l
		e = dG
		f = O
		g = n
		h = A
		i = B
		j = o
		k = 28
		goto a
	}
	jn = vl
	goto b0
b2:
	if A == 2 {
		goto n
	}
	vo = *(*int32)(unsafe.Add(a, _consts[10]))
	bM = vo
	goto b3
b4:
	jp = vp
	goto b5
b6:
	vq = m.G1
	if base.B2i32(vq == 0)|base.B2i32(c == 29) != 0 {
		goto hV
	}
	fw = bM
hW:
	vt = m.G1
	if vt == 0 {
		goto hX
	}
hY:
	fx = fw
	goto b7
hV:
	m.StepsLeft = b - 1
	vr = Fn7829(m, 16840135, 12)
	a = m.M
	b = m.StepsLeft
	vs = m.G1
	if vs == 1 {
		d = l
		e = bM
		f = O
		g = n
		h = A
		i = B
		j = o
		k = 29
		goto a
	}
	fw = vr
	goto hW
hX:
	*(*int32)(unsafe.Add(a, _consts[10])) = fw
	goto hY
b8:
	m.StepsLeft = b - 1
	vv = Fn7835(m, fx)
	a = m.M
	b = m.StepsLeft
	fy = vv
	goto b9
ca:
	m.StepsLeft = b - 1
	vx = Fn4667(m, T, fy, A)
	a = m.M
	b = m.StepsLeft
	vy = m.G1
	if vy == 1 {
		d = l
		e = fy
		f = O
		g = n
		h = A
		i = B
		j = o
		k = 30
		goto a
	}
	goto n
cb:
	m.G0 = U + 32
	m.StepsLeft = b
	return base.B2i32(l != 2)
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, fh, fi, fj, fk, fl, F, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, O, aD, bg, dg, G, cq, dh, x, A, ad, y, fx, fy, fz int32
	var fA, fB, fC, fD, H, fE, fF, cr, I, c, fG, di, dj, dk, fH, fI int32
	var dl, fJ, bh, e, fK, bi, fL, bj, dm, bk, aZ, J, fM, dn, do, fN int32
	var dp, bl, bm, bn, fO, bo, fP, fQ, fR, fS, fT, cs, fU, fV, fW, a0 int32
	var dq, dr, fX, fY, fZ, f0, f1, f2, f3, a1, f4, f5, ds, dt, an, du int32
	var a2, f6, f7, f8, dv, f9, ga, ct, gb, bp, gc, a3, gd, ge, dw, gf int32
	var bq, gg, dx, gh, br, gi, gj, gk, cu, gl, cv, gm, gn, gp, bs, bt int32
	var bu, gq, gr, gs, gt, gu, gv, cw, gw, gx, gy, dy, dz, gz, aE, gA int32
	var gB, dA, cx, bv, aF, bw, cy, aG, gC, bx, aH, gD, dB, by, a4, a5 int32
	var gE, bz, gF, gG, gH, gI, dC, aI, gJ, bA, gK, gL, bB, cz, gM, gN int32
	var gO, dD, ae, a6, bC, aJ, af, gP, gQ, ao, dE, bD, gR, ap, cA, aK int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, gS, dQ, dR, dS, bE int32
	var aq, bF, a7, ar, as, gT, bG, dT, a8, dU, dV, gU, dW, dX, dY, C int32
	var d, B, P, u, K, f, gV, dZ, d0, d1, d2, d3, d4, bH, E, gW int32
	var bI, gX, gY, gZ, g0, g1, bJ, g2, g3, g4, g5, bK, cB, d5, d6, g6 int32
	var g7, g8, g9, ha, hb, hc, d7, hd, he, hf, cC, cD, hg, d8, hh, hi int32
	var d9, hj, hk, hl, hm, hn, ho, hp, bL, hq, hr, hs, ea, ht, a9, hu int32
	var eb, hv, hw, ec, hx, hy, v, h, hz, ed, hA, hB, hC, L, hD, hE int32
	var cE, ee, at, au, av, aL, hF, hG, ef, eg, eh, ei, ej, ek, bM, aw int32
	var bN, aM, ai, hH, hI, el, hJ, em, en, eo, ep, eq, hK, bO, bP, bQ int32
	var cF, er, bR, hL, hM, hN, ba, bS, bT, bU, bV, bW, bX, hO, es, hP int32
	var hQ, aN, j, bY, aO, aP, aQ, z, aR, w, hR, et, cG, cH, cI, bb int32
	var aj, cJ, bZ, b0, eu, ev, ew, cK, b1, cL, hS, cM, cN, cO, ak, ag int32
	var ax, ah, al, b2, ex, hT, hU, hV, ey, hW, hX, ez, eA, eB, eC, eD int32
	var hY, cP, cQ, cR, eE, eF, eG, bc, eH, cS, bd, b3, b4, cT, hZ, eI int32
	var b5, b6, b7, cU, b8, b9, eJ, cV, cW, cX, ay, ca, az, eK, eL, eM int32
	var cb, aA, cc, aS, am, h0, h1, eN, h2, eO, eP, eQ, eR, eS, h3, aB int32
	var be, aT, cY, cd, h4, h5, eT, ce, cf, aU, cg, h6, aV, h7, eU, eV int32
	var ch, cZ, c0, c1, ci, c2, c3, c4, h8, cj, h9, ia, ib, ic, id, aW int32
	var ie, ig, ih, ii, ij, ik, aC, ck, c5, cl, eW, eX, il, im, in, io int32
	var ip, iq, ir, eY, is, it, eZ, cm, D, iu, e0, e1, iv, e2, c6, c7 int32
	var c8, iw, e3, ix, iy, c9, iz, iA, iB, da, iC, iD, iE, iF, iG, iH int32
	var iI, aX, iJ, iK, iL, e4, iM, e5, k, l, n, o, p, q, i, r int32
	var g, s, t, iN, iO, iP, cn, iQ, co, iR, e6, cp, iS, db, aY, e7 int32
	var e8, e9, fa, dc, fb, fc, fd, dd, fe, ff, iT, bf, fg, de, df, iU int32
	var iV, iW, iX, iY, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var iZ, i0, i1, i2, i3, i4, N, i5, i6, i7 int32
	_ = iV
	ac = 0
	fh = m.G1
	if fh == 2 {
		goto x
	}
	O = l0
	aD = l1
	bg = l2
	dg = ac
	G = ac
	cq = ac
	dh = ac
	x = ac
	A = ac
	ad = ac
	y = ac
y:
	fx = m.G1
	if fx == 2 {
		goto z
	}
	H = ac
A:
	fE = m.G1
	if fE == 0 {
		goto B
	}
	I = dg
	c = dh
C:
	fG = m.G1
	di = 0
	if base.B2i32(fG == di)|base.B2i32(H == di) != 0 {
		goto D
	}
E:
	fI = m.G1
	if fI == 0 {
		goto F
	}
	bh = bg
	e = cq
G:
	fK = m.G1
	if fK == 0 {
		goto H
	}
	bi = bh
I:
	fL = m.G1
	if fL == 0 {
		goto J
	}
	bk = O
	aZ = aD
	J = bi
K:
	fM = m.G1
	if fM == 0 {
		goto L
	}
	bl = bk
	bm = aZ
	bn = ad
M:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(H == 1) != 0 {
		goto N
	}
	aE = bl
O:
	gA = m.G1
	if gA == 0 {
		goto P
	}
	by = aE
	a4 = bm
	a5 = bn
g:
	gE = m.G1
	if gE != 0 {
		goto Q
	}
	bz = base.B2i32(J&1 == 0)
R:
	gF = m.G1
	if bz|gF != 0 {
		goto S
	}
	aI = J >> 1
T:
	gJ = m.G1
	if gJ == 0 {
		goto U
	}
	bB = bz
	cz = a5
V:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(H == 3) != 0 {
		goto W
	}
X:
	gO = m.G1
	if gO == 0 {
		goto Y
	}
	dD = bB
	ae = aI
	a6 = J
	bC = I
	aJ = G
	af = cz
Z:
	gP = m.G1
	if gP == 0 {
		goto aa
	}
	dK = dD
	dL = ae
	dM = a6
	dN = bC
	dO = aJ
	dP = af
ab:
	gS = m.G1
	if gS == 0 {
		goto ac
	}
	dR = dL
	dS = dP
ad:
	bE = dK
	aq = dR
	bF = dM
	a7 = dN
	ar = dO
	as = dS
h:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
	dW = bE
	dX = bF
	dY = a7
af:
	C = dW
	d = aq
	B = dX
	P = dY
	u = ar
	K = A
	f = as
c:
	gV = m.G1
	if gV == 0 {
		goto ag
	}
	bH = C
	E = P
ah:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(H == 4) != 0 {
		goto ai
	}
	a9 = bH
aj:
	hu = m.G1
	if hu == 0 {
		goto ak
	}
	v = a9
	h = K
al:
	hz = m.G1
	if B != 0 {
		goto am
	}
	ed = 1
an:
	if ed != 0 {
		goto ao
	}
	bR = B
ap:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(H == 6) != 0 {
		goto aq
	}
ar:
	hN = m.G1
	if hN == 0 {
		k = v
		l = d
		n = bR
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	ba = v
	bS = d
	bT = bR
	bU = E
	bV = u
	bW = h
	bX = f
l:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(H == 7) != 0 {
		goto as
	}
at:
	hQ = m.G1
	if hQ == 0 {
		goto au
	}
	aN = ba
	j = bS
	bY = bT
	aO = bU
	aP = bV
	aQ = x
	z = bW
	aR = bX
	w = y
i:
	hR = m.G1
	if hR == 0 {
		goto av
	}
	ch = aN
	cZ = j
	c0 = bY
	c1 = aO
	ci = aP
	c2 = e
	c3 = aQ
	c4 = aR
aw:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(H == 8) != 0 {
		goto ax
	}
	e5 = ch
ay:
	k = e5
	l = cZ
	n = c0
	o = c1
	p = ci
	q = c2
	i = c
	r = c3
	g = z
	s = c4
	t = w
a:
	iN = m.G1
	if iN == 0 {
		goto az
	}
	de = k
	df = l
aA:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(H == 9) != 0 {
		goto aB
	}
aC:
	iX = m.G1
	if iX == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 44
	fl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(F)))
	fn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(F)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(F)+32))
	fu = *(*int32)(unsafe.Add(a, uint32(F)+36))
	fv = *(*int32)(unsafe.Add(a, uint32(F)+40))
	fw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	O = fm
	aD = fw
	bg = fn
	dg = fo
	G = fp
	cq = fq
	dh = fr
	x = fs
	A = ft
	ad = fu
	y = fv
	goto y
b:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = ab
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = Q
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = aa
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 44
	m.StepsLeft = b
	return 0
z:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	H = fD
	goto A
B:
	fF = m.G0
	cr = fF - 32
	m.G0 = cr
	I = cr + 24
	c = cr
	goto C
D:
	dj = 0
	dk = 1
	m.StepsLeft = b - 1
	Fn514(m, I, bg, dj, dk)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == dk {
		Q = O
		R = aD
		S = bg
		T = I
		U = G
		V = cq
		W = c
		X = x
		Y = A
		Z = ad
		aa = y
		ab = dj
		goto b
	}
	goto E
F:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dl
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fJ
	bh = base.B2i32(O < 0)
	e = dl
	goto G
H:
	if bh != 0 {
		ba = O
		bS = aD
		bT = bh
		bU = I
		bV = G
		bW = A
		bX = ad
		goto l
	}
	bi = base.B2i32(O == 0)
	goto I
J:
	if bi != 0 {
		dK = O
		dL = aD
		dM = bi
		dN = I
		dO = G
		dP = ad
		goto ab
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	dm = base.B2i32(O != 1)
	if O != 1 {
		ba = O
		bS = dm
		bT = bj
		bU = I
		bV = G
		bW = A
		bX = ad
		goto l
	}
	bk = base.B2i32(bj == 0)
	aZ = dm
	J = bj
	goto K
L:
	if bk != 0 {
		by = bk
		a4 = aZ
		a5 = ad
		goto g
	}
	dn = J & 3
	if dn != 0 {
		by = dn
		a4 = aZ
		a5 = ad
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	fN = base.B2i32(do&31 != 5)
	if do&31 != 5 {
		by = fN
		a4 = aZ
		a5 = ad
		goto g
	}
	dp = 0
	bl = c + 12
	bm = dp
	bn = dp
	goto M
N:
	bo = 0
	fP = m.G1
	if fP == 2 {
		goto aE
	}
	a0 = bl
	dq = bo
	dr = bo
aF:
	fX = m.G1
	if fX == 2 {
		goto aG
	}
	a1 = bo
aH:
	f4 = m.G1
	if f4 == 0 {
		goto aI
	}
	an = dq
	du = bo
	a2 = dr
aJ:
	f6 = m.G1
	if f6 == 0 {
		goto aK
	}
aL:
	f8 = m.G1
	dv = 0
	if base.B2i32(f8 == dv)|base.B2i32(a1 == dv) != 0 {
		goto aM
	}
	ct = an
aN:
	gb = m.G1
	if gb == 0 {
		goto aO
	}
aP:
	bp = ct
aQ:
	gc = m.G1
	if gc != 0 {
		goto aR
	}
	a3 = a2 + 12
aS:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a1 == 1) != 0 {
		goto aT
	}
	bq = bp
aU:
	gg = m.G1
	if gg == 0 {
		goto aV
	}
	br = bq
aW:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(a1 == 2) != 0 {
		goto aX
	}
aY:
	gk = m.G1
	if gk == 0 {
		goto aZ
	}
	cu = br
a0:
	gl = m.G1
	if gl == 0 {
		goto a1
	}
	cv = cu
a2:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(a1 == 3) != 0 {
		goto a3
	}
a4:
	gp = m.G1
	if gp == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dz = 1
	gz = m.G1
	if gz == dz {
		Q = bl
		R = bm
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = bn
		aa = y
		ab = dz
		goto b
	}
	aE = dy
	goto O
aE:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(cs)))
	fV = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	a0 = fU
	dq = fV
	dr = fW
	goto aF
d:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = bu
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bs
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = a2
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 12
	dy = 0
	goto m
aG:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	a1 = f3
	goto aH
aI:
	f5 = m.G0
	ds = f5 - 16
	m.G0 = ds
	dt = *(*int32)(unsafe.Add(a, uint32(a0)))
	an = dt
	du = base.B2i32(dt == 0)
	a2 = ds
	goto aJ
aK:
	if du != 0 {
		goto n
	}
	if an&3 != 0 {
		goto n
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if f7&31 == 5 {
		bp = an
		goto aQ
	}
n:
	goto aL
aM:
	m.StepsLeft = b - 1
	f9 = Fn5985(m, an, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		bs = a0
		bt = an
		bu = 0
		goto d
	}
	ct = f9
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(a0))) = ct
	goto aP
aR:
	a3 = a0
	goto aS
aT:
	m.StepsLeft = b - 1
	ge = Fn7504(m, bp, a3)
	a = m.M
	b = m.StepsLeft
	dw = 1
	gf = m.G1
	if gf == dw {
		bs = a3
		bt = bp
		bu = dw
		goto d
	}
	bq = ge
	goto aU
aV:
	if bq != 0 {
		cu = bq
		goto a0
	}
	dx = *(*int32)(unsafe.Add(a, _consts[11]))
	gh = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if gh != 0 {
		cv = dx
		goto a2
	}
	br = dx
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3887(m, br, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bs = a3
		bt = br
		bu = 2
		goto d
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = a2 + 16
	dy = cu
	goto m
a3:
	m.StepsLeft = b - 1
	Fn3887(m, cv, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		bs = a3
		bt = cv
		bu = 3
		goto d
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch gB - 32 {
	case 0:
		goto a6
	default:
		cx = aE
		bv = bn
	case 11:
		goto a7
	}
o:
	aF = cx
	bw = bm
	cy = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	gC = base.B2i32(aG == 0)
	if aG == 0 {
		bE = aF
		aq = bw
		bF = aG
		a7 = gC
		ar = cy
		as = bv
		goto h
	}
	bx = aF + 1
	if aG == 32 {
		aF = bx
		goto j
	}
	aH = base.I32_extend8_s(aG)
	gD = base.B2i32(4294967290 < uint32(aH-14))
	if 4294967290 < uint32(aH-14) {
		aF = bx
		cy = gD
		goto j
	}
	dB = base.B2i32(uint32(aH-58) < 4294967286)
	if uint32(aH-58) < 4294967286 {
		dD = bx
		ae = bw
		a6 = aG
		bC = aH
		aJ = dB
		af = bv
		goto Z
	}
	aF = bx
	bw = aH + bw*10 - 48
	cy = dB
	goto j
a7:
	cx = aE + 1
	bv = 2
	goto o
a6:
	dA = 1
	cx = aE + dA
	bv = dA
	goto o
Q:
	bz = by
	goto R
S:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(H == 2) != 0 {
		goto a8
	}
	dC = a4
a9:
	aI = dC
	goto T
a8:
	m.StepsLeft = b - 1
	gH = Fn5792(m, J)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		Q = bz
		R = a4
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = a5
		aa = y
		ab = 2
		goto b
	}
	dC = gH
	goto a9
U:
	bA = 0
	gK = base.B2i32(bA < aI)
	if bA < aI {
		bE = gK
		aq = aI
		bF = J
		a7 = I
		ar = G
		as = bA
		goto h
	}
	gL = *(*int32)(unsafe.Add(a, _consts[11]))
	bB = gL
	cz = bA
	goto V
W:
	m.StepsLeft = b - 1
	Fn3887(m, bB, 16864167, 0)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		Q = bB
		R = aI
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = cz
		aa = y
		ab = 3
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gQ = base.B2i32(a6&223 != 70)
	if a6&223 != 70 {
		bE = gQ
		aq = ae
		bF = a6
		a7 = bC
		ar = aJ
		as = af
		goto h
	}
	ao = 0
	if e == ao {
		goto ba
	}
	dE = 32
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	switch bD {
	case 0, 3:
		C = dE
		d = ae
		B = ao
		P = bD
		u = aJ
		K = A
		f = af
		goto c
	case 1, 2:
		goto bb
	default:
	}
	gR = base.B2i32(bD == 65533)
	if bD == 65533 {
		C = dE
		d = ae
		B = ao
		P = gR
		u = aJ
		K = A
		f = af
		goto c
	}
bb:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = ap*9 + 11
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = 0
	dG = base.B2i32(dF <= aK)
	if dG == dF {
		goto bc
	}
	dI = base.B2i32(uint32(aK) <= uint32(ap))
	if uint32(aK) <= uint32(ap) {
		C = cA
		d = ae
		B = ao
		P = aK
		u = ap
		K = dI
		f = af
		goto c
	}
	dJ = (aK - ap) * 9
	C = dJ + cA
	d = ae
	B = ao
	P = dJ
	u = ap
	K = dI
	f = af
	goto c
ba:
	C = 24
	d = ae
	B = ao
	P = bC
	u = aJ
	K = A
	f = af
	goto c
bc:
	dH = aK * -9
	C = dH + cA
	d = ae
	B = ao
	P = dH
	u = ap
	K = dG
	f = af
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	dQ = 0
	dR = dQ
	dS = dQ
	goto ad
ae:
	bG = 1
	if e == 0 {
		goto bd
	}
	dT = 32
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	switch a8 {
	case 0, 3:
		C = dT
		d = aq
		B = bG
		P = a8
		u = ar
		K = A
		f = as
		goto c
	case 1, 2:
		dV = a8
		goto be
	default:
	}
	dU = base.B2i32(a8 == 65533)
	if a8 == 65533 {
		C = dT
		d = aq
		B = bG
		P = dU
		u = ar
		K = A
		f = as
		goto c
	}
	dV = dU
be:
	gU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = gU*9 + 25
	dX = bG
	dY = dV
	goto af
bd:
	C = 24
	d = aq
	B = bG
	P = a7
	u = ar
	K = A
	f = as
	goto c
ag:
	dZ = 0
	d0 = base.B2i32(d == dZ)
	if d0 == dZ {
		goto bf
	}
	d3 = C
	d4 = d0
bg:
	bH = d3
	E = d4
	goto ah
bf:
	d1 = 1
	d2 = base.I32_div_u_s(C+d-d1, d)
	d3 = d2 + C + d1
	d4 = d2
	goto bg
ai:
	bI = 0
	gX = m.G1
	if gX == 2 {
		goto bh
	}
	bK = bI
	cB = bH
	d5 = bI
	d6 = bI
bi:
	g6 = m.G1
	if g6 == 2 {
		goto bj
	}
	d7 = bI
bk:
	hd = m.G1
	if hd == 0 {
		goto bl
	}
	cC = d5
	cD = d6
bm:
	hg = m.G1
	d8 = 0
	if base.B2i32(hg == d8)|base.B2i32(d7 == d8) != 0 {
		goto bn
	}
	d9 = bK
bo:
	hj = m.G1
	if hj == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ht = m.G1
	if ht == 1 {
		Q = bH
		R = d
		S = B
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = K
		Z = f
		aa = y
		ab = 4
		goto b
	}
	a9 = ea
	goto aj
bh:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 16
	g1 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = g2
	cB = g3
	d5 = g5
	d6 = g4
	goto bi
bq:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = cC
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	ea = 0
	goto p
bj:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	d7 = hc
	goto bk
bl:
	he = *(*int32)(unsafe.Add(a, _consts[12]))
	hf = *(*int32)(unsafe.Add(a, _consts[13]))
	cC = hf
	cD = he
	goto bm
bn:
	m.StepsLeft = b - 1
	hh = Fn7417(m, cC, bK, cB, cD)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto bq
	}
	d9 = hh
	goto bo
bp:
	ea = d9
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a9
	eb = a9 + 16
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if hv&32 != 0 {
		goto br
	}
	ec = eb
bs:
	hx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	v = hy
	h = ec
	goto al
br:
	hw = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = hw
	goto bs
am:
	ed = hz
	goto an
ao:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(H == 5) != 0 {
		goto bt
	}
	L = B
bu:
	hD = m.G1
	if hD == 0 {
		goto bv
	}
	bR = L
	goto ap
bt:
	m.StepsLeft = b - 1
	hB = Fn519(m, e, h, v, f)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		Q = v
		R = d
		S = B
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = h
		Z = f
		aa = y
		ab = 5
		goto b
	}
	L = hB
	goto bu
bv:
	if L != 0 {
		k = v
		l = d
		n = L
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	hE = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	if hE < 0 {
		goto bw
	}
	switch f - 1 {
	case 0:
		goto bx
	case 1:
		goto by
	default:
		at = v
		au = h
	}
bz:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aL {
		goto bA
	}
	if at == 0 {
		k = at
		l = d
		n = L
		o = E
		p = au
		q = e
		i = c
		r = aL
		g = h
		s = f
		t = av
		goto a
	}
	hF = 48
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(hF)
	if at == 1 {
		k = at
		l = d
		n = L
		o = E
		p = au
		q = e
		i = c
		r = aL
		g = h
		s = f
		t = av
		goto a
	}
	hG = 46
	*(*uint8)(unsafe.Add(a, uint32(au)+1)) = uint8(hG)
	ef = 2
	eg = at - ef
	eh = au + ef
	if 0 <= aL {
		goto bB
	}
	ei = eg
	ej = d
	ek = eh
	bM = aL
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = ei
	bN = 9
	aM = ej
	ai = ek
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		k = aw
		l = d
		n = bN
		o = aM
		p = ai
		q = e
		i = c
		r = bM
		g = h
		s = f
		t = av
		goto a
	}
	if d == 0 {
		goto q
	}
	if aM != 0 {
		goto q
	}
	hH = 32
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hH)
	if aw == 1 {
		k = aw
		l = d
		n = bN
		o = aM
		p = ai
		q = e
		i = c
		r = bM
		g = h
		s = f
		t = av
		goto a
	}
	hI = 48
	*(*uint8)(unsafe.Add(a, uint32(ai)+1)) = uint8(hI)
	el = 2
	ep = aw - el
	eq = ai + el
bE:
	hK = base.I32_rem_u_s(aM+1, d)
	bO = ep
	bP = hK
	bQ = eq
bF:
	cF = bN - 1
	if cF != 0 {
		aw = bO
		bN = cF
		aM = bP
		ai = bQ
		goto bD
	}
	er = bM + 1
	if er != 0 {
		ei = bO
		ej = bP
		ek = bQ
		bM = er
		goto bC
	}
	aN = bO
	j = d
	bY = cF
	aO = bP
	aP = bQ
	aQ = 0
	z = h
	aR = f
	w = av
	goto i
k:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cE)
	ee = 1
	at = v - ee
	au = h + ee
	goto bz
bw:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cE = 45
	goto k
by:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = h
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cE = 43
	goto k
bx:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = h
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cE = 32
	goto k
bA:
	aN = at
	j = d
	bY = L
	aO = d
	aP = au
	aQ = aL
	z = h
	aR = f
	w = av
	goto i
bB:
	aN = eg
	j = d
	bY = L
	aO = d
	aP = eh
	aQ = 0
	z = h
	aR = f
	w = av
	goto i
q:
	hJ = 48
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hJ)
	em = 1
	en = aw - em
	eo = ai + em
	if d == 0 {
		bO = en
		bP = aM
		bQ = eo
		goto bF
	}
	ep = en
	eq = eo
	goto bE
aq:
	m.StepsLeft = b - 1
	Fn520(m, e, h, v, d, f)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		Q = v
		R = d
		S = bR
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = h
		Z = f
		aa = y
		ab = 6
		goto b
	}
	goto ar
as:
	es = 1
	m.StepsLeft = b - 1
	Fn8492(m, ba, 0, es)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == es {
		Q = ba
		R = bS
		S = bT
		T = bU
		U = bV
		V = e
		W = c
		X = x
		Y = bW
		Z = bX
		aa = y
		ab = 7
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if w != 0 {
		goto bG
	}
	cV = aN
	cW = aO
	cX = aP
	ay = e
	ca = aQ
	az = aR
bH:
	if 0 < ca {
		goto bI
	}
	ce = cV
	cf = cW
	aU = cX
	cg = ca
bJ:
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(h6)
	aV = aU - 1
	h7 = base.B2i32(uint32(aV) <= uint32(z))
	if uint32(aV) <= uint32(z) {
		k = ce
		l = h7
		n = aV
		o = cf
		p = aU
		q = ay
		i = c
		r = cg
		g = z
		s = az
		t = w
		goto a
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	eV = base.B2i32(eU != 46)
	if eU != 46 {
		k = ce
		l = eV
		n = aV
		o = cf
		p = aU
		q = ay
		i = c
		r = cg
		g = z
		s = az
		t = w
		goto a
	}
	ch = ce
	cZ = eV
	c0 = aV
	c1 = cf
	ci = aU
	c2 = ay
	c3 = cg
	c4 = az
	goto aw
bG:
	et = 1
	cG = aN
	cH = aO
	cI = aP
	bb = 0
	aj = aQ
	cJ = aR
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+16+bb<<2)))
	b0 = 100000000
	if aj <= 0 {
		cN = b0
		cO = cH
		goto r
	}
	if bb != 0 {
		cN = b0
		cO = cH
		goto r
	}
	if 99999999 < uint32(bZ) {
		goto bL
	}
	eu = b0
	ev = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = ev + 1
	cK = base.I32_div_u_s(eu, int32(10))
	if uint32(bZ) < uint32(cK) {
		eu = cK
		ev = ew
		goto bM
	}
	b1 = cK
	cL = ew
bN:
	if j != 0 {
		goto bO
	}
	cM = cL
bP:
	if b1 == 0 {
		bc = cG
		eH = b1
		cS = cM
		bd = cI
		b3 = bZ
		b4 = cJ
		goto bQ
	}
	cN = b1
	cO = cM
r:
	ak = cG
	ag = cN
	ax = cO
	ah = cI
	al = bZ
	b2 = cJ
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = 0
	if base.B2i32(al != ex)|(base.B2i32(uint32(bb) < uint32(w-et))|base.B2i32(0 < aj)) == ex {
		goto bS
	}
	if ak == 0 {
		k = ak
		l = j
		n = ag
		o = ax
		p = ah
		q = al
		i = c
		r = aj
		g = z
		s = b2
		t = w
		goto a
	}
	if j == 0 {
		goto s
	}
	if ax != 0 {
		goto s
	}
	hT = 32
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(hT)
	if ak == 1 {
		k = ak
		l = j
		n = ag
		o = ax
		p = ah
		q = al
		i = c
		r = aj
		g = z
		s = b2
		t = w
		goto a
	}
	hU = base.I32_div_u_s(al, ag)
	hV = hU + 48
	*(*uint8)(unsafe.Add(a, uint32(ah)+1)) = uint8(hV)
	ey = 2
	eC = ak - ey
	eD = ah + ey
bT:
	hY = base.I32_rem_u_s(ax+1, j)
	cP = eC
	cQ = hY
	cR = eD
bU:
	eE = base.I32_rem_u_s(al, ag)
	eF = base.B2i32(9 < uint32(ag))
	eG = base.I32_div_u_s(ag, int32(10))
	if 9 < uint32(ag) {
		ak = cP
		ag = eG
		ax = cQ
		ah = cR
		al = eE
		b2 = eF
		goto bR
	}
	bc = cP
	eH = eG
	cS = cQ
	bd = cR
	b3 = eE
	b4 = eF
bQ:
	cT = aj - 1
	if cT != 0 {
		b5 = bc
		b6 = cS
		b7 = bd
		cU = b3
		b8 = cT
		b9 = b4
		goto t
	}
	if bc == 0 {
		k = bc
		l = j
		n = eH
		o = cS
		p = bd
		q = b3
		i = c
		r = cT
		g = z
		s = b4
		t = w
		goto a
	}
	hZ = 46
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(hZ)
	eI = 1
	b5 = bc - eI
	b6 = j
	b7 = bd + eI
	cU = b3
	b8 = 0
	b9 = b4
t:
	eJ = bb + 1
	if w != eJ {
		cG = b5
		cH = b6
		cI = b7
		bb = eJ
		aj = b8
		cJ = b9
		goto bK
	}
	cV = b5
	cW = b6
	cX = b7
	ay = cU
	ca = b8
	az = b9
	goto bH
bL:
	b1 = b0
	cL = 0
	goto bN
bO:
	hS = base.I32_rem_u_s(aj*9-cL, j)
	cM = j<<(uint(et)%32) - hS
	goto bP
bS:
	b5 = ak
	b6 = ax
	b7 = ah
	cU = al
	b8 = aj - 1
	b9 = b2
	goto t
s:
	hW = base.I32_div_u_s(al, ag)
	hX = hW + 48
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(hX)
	ez = 1
	eA = ak - ez
	eB = ah + ez
	if j == 0 {
		cP = eA
		cQ = ax
		cR = eB
		goto bU
	}
	eC = eA
	eD = eB
	goto bT
bI:
	eK = cV
	eL = cW
	eM = cX
	cb = ca
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = eK
	cc = 9
	aS = eL
	am = eM
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		k = aA
		l = j
		n = cc
		o = aS
		p = am
		q = ay
		i = c
		r = cb
		g = z
		s = az
		t = w
		goto a
	}
	if j == 0 {
		goto u
	}
	if aS != 0 {
		goto u
	}
	h0 = 32
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(h0)
	if aA == 1 {
		k = aA
		l = j
		n = cc
		o = aS
		p = am
		q = ay
		i = c
		r = cb
		g = z
		s = az
		t = w
		goto a
	}
	h1 = 48
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(h1)
	eN = 2
	eR = aA - eN
	eS = am + eN
bX:
	h3 = base.I32_rem_u_s(aS+1, j)
	aB = eR
	be = h3
	aT = eS
bY:
	cY = cc - 1
	if cY != 0 {
		aA = aB
		cc = cY
		aS = be
		am = aT
		goto bW
	}
	cd = cb - 1
	if cd != 0 {
		eK = aB
		eL = be
		eM = aT
		cb = cd
		goto bV
	}
	h4 = base.B2i32(aB == 0)
	if aB == 0 {
		k = aB
		l = h4
		n = cY
		o = be
		p = aT
		q = ay
		i = c
		r = cd
		g = z
		s = az
		t = w
		goto a
	}
	h5 = 46
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(h5)
	eT = 1
	ce = aB - eT
	cf = be
	aU = aT + eT
	cg = cd
	goto bJ
u:
	h2 = 48
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(h2)
	eO = 1
	eP = aA - eO
	eQ = am + eO
	if j == 0 {
		aB = eP
		be = aS
		aT = eQ
		goto bY
	}
	eR = eP
	eS = eQ
	goto bX
ax:
	cj = 0
	h9 = m.G1
	if h9 == 2 {
		goto bZ
	}
	aC = ci
	ck = ch
	c5 = 16949341
	cl = cj
	eW = cj
	eX = cj
b0:
	il = m.G1
	if il == 2 {
		goto b1
	}
	eY = cj
b2:
	is = m.G1
	if is == 0 {
		goto b3
	}
	cm = eW
	D = eX
b4:
	iu = m.G1
	if iu == 0 {
		goto b5
	}
	c7 = ck
	c8 = cm
b6:
	iw = m.G1
	e3 = 0
	if base.B2i32(iw == e3)|base.B2i32(eY == e3) != 0 {
		goto b7
	}
	c9 = c8
b8:
	iz = m.G1
	if iz == 0 {
		goto b9
	}
ca:
	da = c9
v:
	iC = m.G1
	if iC == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iM = m.G1
	if iM == 1 {
		Q = ch
		R = cZ
		S = c0
		T = c1
		U = ci
		V = c2
		W = c
		X = c3
		Y = z
		Z = c4
		aa = w
		ab = 8
		goto b
	}
	e5 = e4
	goto ay
bZ:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 24
	id = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(aW)))
	ig = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	ik = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	aC = ie
	ck = ig
	c5 = ih
	cl = ii
	eW = ik
	eX = ij
	goto b0
cc:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aC
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = c8
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 24
	e4 = 0
	goto w
b1:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	eY = ir
	goto b2
b3:
	it = m.G0
	eZ = it - 32
	m.G0 = eZ
	cm = base.B2i32(aC == 0)
	D = eZ
	goto b4
b5:
	if cm == 0 {
		goto cd
	}
	e1 = cm
ce:
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aC
	iv = 520
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(iv)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 4072
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = e2
	if aC != 0 {
		goto cf
	}
	c6 = e2
cg:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = c6
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c6
	c7 = D + 4
	c8 = e1
	goto b6
cd:
	e0 = -1
	if ck <= 0 {
		da = e0
		goto v
	}
	e1 = e0
	goto ce
cf:
	c6 = ck - 1
	goto cg
b7:
	m.StepsLeft = b - 1
	ix = Fn7333(m, c7, c5, cl)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto cc
	}
	c9 = ix
	goto b8
b9:
	if aC == 0 {
		da = c9
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iB = 0
	*(*uint8)(unsafe.Add(a, uint32(iA))) = uint8(iB)
	goto ca
cb:
	m.G0 = D + 32
	e4 = da
	goto w
az:
	iO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if g&3 == 0 {
		aY = g
		goto e
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if iP == 0 {
		goto ch
	}
	cn = g + 1
	if cn&3 == 0 {
		aY = cn
		goto e
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if iQ == 0 {
		bf = cn
		goto f
	}
	co = g + 2
	if co&3 == 0 {
		aY = co
		goto e
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if iR == 0 {
		bf = co
		goto f
	}
	e6 = 3
	cp = g + e6
	if cp&e6 == 0 {
		aY = cp
		goto e
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if iS == 0 {
		bf = cp
		goto f
	}
	db = g + 4
	if db&3 != 0 {
		bf = db
		goto f
	}
	aY = db
e:
	e7 = aY - 5
	e8 = aY - 4
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = 4
	fa = e7 + e9
	dc = e8 + e9
	fb = *(*int32)(unsafe.Add(a, uint32(dc)))
	fc = -2139062144
	if (16843008-fb|fb)&fc == fc {
		e7 = fa
		e8 = dc
		goto ci
	}
	fd = fa
	dd = dc
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = 1
	ff = fd + fe
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if iT != 0 {
		fd = ff
		dd = dd + fe
		goto cj
	}
	bf = ff
f:
	fg = bf - g
ck:
	de = iO
	df = fg
	goto aA
ch:
	fg = 0
	goto ck
aB:
	m.StepsLeft = b - 1
	iV = Fn7418(m, de, df)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		Q = de
		R = df
		S = n
		T = o
		U = p
		V = q
		W = i
		X = r
		Y = g
		Z = s
		aa = t
		ab = 9
		goto b
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 16
	iY = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.G0 = i + 32
	m.StepsLeft = b
	return iY
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, e7, e8, e9, fa, fb, P, fc, fd, fe, ff, fg, fh, fi, c, f int32
	var g, d, c1, c2, c3, fj, fk, fl, fm, fn, fo, fp, h, fq, fr, c4 int32
	var aN, C, e, fs, ft, c5, fu, c6, A, c7, I, fv, fw, c8, c9, aO int32
	var fx, da, fy, fz, aP, fA, db, ai, dc, aj, aQ, aR, fB, dd, bK, fC int32
	var fD, fE, fF, fG, ak, fH, fI, fJ, fK, fL, al, aS, am, de, bL, fM int32
	var fN, fO, fP, fQ, fR, fS, aT, fT, fU, bM, an, fV, df, fW, fX, aU int32
	var fY, fZ, f0, ao, aV, f1, dg, f2, f3, dh, f4, bN, f5, bO, f6, f7 int32
	var di, f8, f9, ga, gb, gc, bP, bQ, bR, bS, gd, ge, gf, gg, gh, gi int32
	var ap, gj, gk, gl, gm, gn, i, T, E, gp, aW, gq, gr, gs, gt, gu int32
	var bT, gv, gw, gx, bU, aq, dj, gy, gz, gA, gB, gC, gD, gE, dk, gF int32
	var gG, dl, dm, dn, do, bV, ar, dp, dq, gH, gI, dr, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, bW, gR, gS, gT, ds, dt, gU, aX, gV, du, bX, dv int32
	var gW, dw, bY, gX, dx, bZ, dy, gY, dz, b0, gZ, dA, b1, aY, g0, dB int32
	var b2, g1, aZ, as, dC, g2, b3, dD, g3, dE, dF, g4, b4, dG, g5, dH int32
	var b5, g6, dI, dJ, b6, dK, dL, b7, a0, g7, dM, dN, g8, dO, b8, g9 int32
	var dP, ha, b9, ca, a1, cb, cc, hb, dQ, dR, cd, ce, cf, a2, dS, hc int32
	var dT, hd, he, at, au, dU, hf, cg, dV, hg, dW, dX, dY, hh, ch, dZ int32
	var hi, d0, ci, U, cj, hj, hk, ck, hl, hm, a3, hn, ho, hp, n, hq int32
	var d1, hr, hs, H, cl, av, ht, cm, cn, hu, d2, d3, co, cp, cq, a4 int32
	var d4, hv, d5, hw, hx, aw, ax, d6, hy, cr, d7, hz, d8, d9, ea, hA int32
	var cs, eb, hB, ec, ct, V, cu, hC, hD, ay, cv, a5, hE, hF, a6, hG int32
	var hH, hI, o, hJ, ed, hK, hL, a7, ee, ef, hM, a8, hN, az, a9, ba int32
	var hO, bb, hP, cw, aA, hQ, cx, eg, hR, hS, cy, eh, hT, hU, cz, ei int32
	var hV, hW, ej, bc, hX, cA, cB, bd, hY, cC, hZ, h0, h1, h2, h3, aB int32
	var h4, h5, h6, h7, h8, aC, be, aD, ek, cD, h9, ia, ib, ic, id, ie int32
	var ig, bf, ih, ii, cE, aE, ij, el, ik, il, bg, im, in, io, aF, bh int32
	var ip, em, iq, ir, en, is, cF, it, cG, iu, iv, eo, iw, ix, iy, iz int32
	var iA, cH, cI, cJ, cK, iB, iC, iD, iE, iF, iG, aG, iH, iI, iJ, iK int32
	var iL, W, bi, bj, X, ep, cL, bk, cM, iM, iN, bl, iO, iP, iQ, p int32
	var iR, eq, iS, iT, Y, bm, bn, Z, er, cN, bo, cO, iU, iV, bp, iW int32
	var iX, iY, q, iZ, es, i0, i1, aa, bq, br, ab, et, bs, bt, cP, i2 int32
	var i3, bu, i4, i5, i6, k, i7, eu, i8, i9, ac, bv, bw, ad, ev, cQ int32
	var bx, cR, ja, jb, by, jc, jd, je, r, jf, ew, jg, jh, ex, ey, ez int32
	var eA, eB, eC, eD, eE, ji, eF, l, J, K, F, j, L, B, G, jj int32
	var jk, jl, bz, jm, bA, jn, eG, bB, jo, cS, ae, eH, eI, eJ, eK, cT int32
	var eL, eM, eN, cU, eO, eP, jp, aH, eQ, jq, bC, bD, aI, jr, eR, js int32
	var jt, ju, jv, jw, bE, jx, jy, jz, jA, bF, cV, cW, eS, jB, jC, jD int32
	var jE, jF, jG, jH, eT, jI, jJ, cX, jK, eU, jL, jM, eV, jN, jO, jP int32
	var jQ, jR, jS, jT, bG, jU, jV, jW, eW, jX, cY, jY, jZ, j0, bH, bI int32
	var bJ, j1, j2, j3, cZ, j4, j5, eX, eY, N, aJ, aK, O, af, aL, ag int32
	var aM, j6, j7, c0, j8, j9, ka, D, kb, eZ, kc, kd, Q, R, ke, s int32
	var t, u, v, w, x, y, z, kf, kg, kh, ki, kj, kk, S, kl, km int32
	var kn int32
	var e0, ko, kp, e1, kq, kr, e2, ks, kt, e3, ku, kv, e4, kw, kx, e5 int64
	var ky, kz, e6, kA, kB int64
	_, _ = f8, iw
	ah = 0
	e7 = m.G1
	if e7 == 2 {
		goto K
	}
	c = l0
	f = l1
	g = l2
	d = l3
	c1 = ah
	c2 = ah
	c3 = ah
L:
	fj = m.G1
	if fj == 2 {
		goto M
	}
	h = ah
N:
	fq = m.G1
	if fq == 0 {
		goto O
	}
	aN = c1
	C = c2
	e = c3
P:
	fs = m.G1
	if fs == 0 {
		goto Q
	}
	A = aN
	c7 = ah
	I = C
R:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	c9 = c7
	aO = I
T:
	fx = m.G1
	if fx == 0 {
		goto U
	}
	aP = aO
V:
	fA = m.G1
	if fA == 0 {
		goto W
	}
	aj = f
	aQ = A
	aR = aP
X:
	fB = m.G1
	dd = 0
	if base.B2i32(fB == dd)|base.B2i32(h == dd) != 0 {
		goto Y
	}
Z:
	gn = m.G1
	if gn == 0 {
		N = c
		aJ = aj
		aK = g
		O = d
		af = aQ
		aL = aR
		ag = e
		aM = h
		goto d
	}
	i = aj
	T = aQ
	E = aR
e:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
	aX = T
ab:
	gV = m.G1
	if gV == 0 {
		goto ac
	}
	aY = aX
ad:
	g0 = m.G1
	if g0 == 0 {
		goto ae
	}
	cj = aY
af:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 2) != 0 {
		goto ag
	}
ah:
	ck = cj
q:
	hl = m.G1
	if hl == 0 {
		goto ai
	}
	a3 = ck
aj:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(h == 3) != 0 {
		goto ak
	}
	n = a3
al:
	hq = m.G1
	if hq == 0 {
		goto am
	}
	H = i
	cl = n
	av = E
r:
	ht = m.G1
	if ht == 0 {
		goto an
	}
	cu = cl
ao:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(h == 4) != 0 {
		goto ap
	}
aq:
	ay = H
	cv = cu
	a5 = av
s:
	hE = m.G1
	if hE == 0 {
		goto ar
	}
	a6 = cv
as:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(h == 5) != 0 {
		goto at
	}
	o = a6
au:
	hJ = m.G1
	if hJ == 0 {
		goto av
	}
	a7 = ay
	ee = o
	ef = a5
aw:
	hM = m.G1
	if hM == 0 {
		goto ax
	}
	az = a7
	a9 = ee
	ba = ef
ay:
	hO = m.G1
	if hO == 0 {
		goto az
	}
	bd = az
aA:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 6) != 0 {
		goto aB
	}
aC:
	iL = m.G1
	if iL == 0 {
		N = c
		aJ = bd
		aK = g
		O = d
		af = a9
		aL = ba
		ag = e
		aM = h
		goto d
	}
	W = c
	bi = bd
	bj = g
	X = d
	ep = a9
	cL = ba
	bk = e
	cM = h
aD:
	iM = m.G1
	if iM == 0 {
		goto aE
	}
	bl = ep
aF:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(cM == 7) != 0 {
		goto aG
	}
	p = bl
aH:
	iR = m.G1
	if iR == 0 {
		goto aI
	}
	Y = W
	bm = bi
	bn = bj
	Z = X
	er = p
	cN = cL
	bo = bk
	cO = cM
aJ:
	iU = m.G1
	if iU == 0 {
		goto aK
	}
	bp = er
aL:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(cO == 8) != 0 {
		goto aM
	}
	q = bp
aN:
	iZ = m.G1
	if iZ == 0 {
		goto aO
	}
	aa = Y
	bq = bm
	br = bn
	ab = Z
	et = q
	bs = cN
	bt = bo
	cP = cO
aP:
	i2 = m.G1
	if i2 == 0 {
		goto aQ
	}
	bu = et
aR:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(cP == 9) != 0 {
		goto aS
	}
	k = bu
aT:
	i7 = m.G1
	if i7 == 0 {
		goto aU
	}
	ac = aa
	bv = bq
	bw = br
	ad = ab
	ev = k
	cQ = bs
	bx = bt
	cR = cP
aV:
	ja = m.G1
	if ja == 0 {
		goto aW
	}
	by = ev
aX:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(cR == 10) != 0 {
		goto aY
	}
	r = by
aZ:
	jf = m.G1
	if jf == 0 {
		goto a0
	}
	ex = ac
	ey = bv
	ez = bw
	eA = ad
	eB = r
	eC = cQ
	eD = bx
	eE = cR
a1:
	ji = m.G1
	if ji != 0 {
		goto a2
	}
	eF = 16849116
a3:
	l = ex
	J = ey
	K = ez
	F = eA
	j = eF
	L = eC
	B = eD
	G = eE
b:
	jj = m.G1
	if jj == 0 {
		goto a4
	}
	bC = J
	bD = K
	aI = L
a5:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(G == 11) != 0 {
		goto a6
	}
	cY = j
a7:
	jY = m.G1
	if jY == 0 {
		goto a8
	}
	bH = bC
	bI = bD
	bJ = cY
a9:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(G == 12) != 0 {
		goto ba
	}
	cZ = bH
bb:
	j4 = m.G1
	if j4 == 0 {
		goto bc
	}
	eY = cZ
bd:
	N = l
	aJ = eY
	aK = bI
	O = F
	af = bJ
	aL = aI
	ag = B
	aM = G
d:
	j6 = m.G1
	if j6 == 0 {
		goto be
	}
	c0 = aJ
bf:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(aM == 13) != 0 {
		goto bg
	}
	D = af
bh:
	kb = m.G1
	if kb == 0 {
		goto bi
	}
bj:
	Q = D
	R = ag
c:
	ke = m.G1
	if ke == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 28
	fb = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(P)))
	fd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(P)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(P)+24))
	c = fc
	f = fd
	g = fe
	d = ff
	c1 = fg
	c2 = fh
	c3 = fi
	goto L
a:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = z
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(S))) = s
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = y
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 28
	m.StepsLeft = b
	return 0
M:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	h = fp
	goto N
O:
	fr = m.G0
	c4 = fr - 48
	m.G0 = c4
	aN = 16862255
	C = f - 288
	e = c4
	goto P
Q:
	switch C {
	case 0:
		l = c
		J = f
		K = g
		F = d
		j = aN
		L = C
		B = e
		G = h
		goto b
	case 1:
		ex = c
		ey = f
		ez = g
		eA = d
		eB = aN
		eC = C
		eD = e
		eE = h
		goto a1
	case 2:
		goto bl
	case 3:
		goto bm
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto bn
	case 16:
		goto bo
	case 17:
		goto bp
	case 18:
		goto bq
	default:
	}
	ft = base.B2i32(f == 0)
	if f == 0 {
		N = c
		aJ = f
		aK = g
		O = d
		af = ft
		aL = C
		ag = e
		aM = h
		goto d
	}
bn:
	c5 = f & 14
	fu = base.B2i32(174 < uint32(f))
	if 174 < uint32(f) {
		goto br
	}
	c6 = -1
bs:
	A = c5
	c7 = fu
	I = c6
	goto R
bq:
	l = c
	J = f
	K = g
	F = d
	j = 16910812
	L = C
	B = e
	G = h
	goto b
bo:
	l = c
	J = f
	K = g
	F = d
	j = 16910898
	L = C
	B = e
	G = h
	goto b
bp:
	l = c
	J = f
	K = g
	F = d
	j = 16910987
	L = C
	B = e
	G = h
	goto b
bm:
	l = c
	J = f
	K = g
	F = d
	j = 16871412
	L = C
	B = e
	G = h
	goto b
bl:
	l = c
	J = f
	K = g
	F = d
	j = 16865198
	L = C
	B = e
	G = h
	goto b
br:
	c6 = int32(uint32(c5) >> 1)
	goto bs
S:
	switch I {
	case 0:
	case 1:
		Y = c
		bm = f
		bn = g
		Z = d
		er = A
		cN = I
		bo = e
		cO = h
		goto aJ
	default:
		az = f
		a9 = A
		ba = I
		goto ay
	case 3:
		W = c
		bi = f
		bj = g
		X = d
		ep = A
		cL = I
		bk = e
		cM = h
		goto aD
	case 5:
		a7 = f
		ee = A
		ef = I
		goto aw
	case 6:
		ac = c
		bv = f
		bw = g
		ad = d
		ev = A
		cQ = I
		bx = e
		cR = h
		goto aV
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+128))
	c8 = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	c9 = base.B2i32(uint32(c8) < 2)
	aO = c8
	goto T
U:
	if c9 != 0 {
		H = f
		cl = A
		av = aO
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	fy = base.B2i32(da == 0)
	if da == 0 {
		H = f
		cl = A
		av = fy
		goto r
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+216))
	aP = base.B2i32(fz <= 0)
	goto V
W:
	if aP != 0 {
		i = f
		T = A
		E = aP
		goto e
	}
	db = base.B2i32(uint32(f) < 3904)
	if uint32(f) < 3904 {
		i = f
		T = A
		E = db
		goto e
	}
	if A != 0 {
		i = f
		T = A
		E = db
		goto e
	}
	ai = int32(uint32(f)>>4) - 243
	dc = base.B2i32(9 < uint32(ai))
	if 9 < uint32(ai) {
		i = f
		T = ai
		E = dc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	aj = e + 16
	aQ = ai
	aR = dc
	goto X
Y:
	bK = 0
	fC = m.G1
	if fC == 2 {
		goto bt
	}
	al = c
	aS = 16902416
	am = aj
	de = bK
	bL = bK
bu:
	fM = m.G1
	if fM == 2 {
		goto bv
	}
	aT = bK
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	an = de
by:
	fV = m.G1
	df = 0
	if base.B2i32(fV == df)|base.B2i32(aT == df) != 0 {
		goto bz
	}
	aU = aS
bA:
	fY = m.G1
	if fY == 0 {
		goto bB
	}
	ao = am
	aV = bL
bC:
	f1 = m.G1
	if ao != 0 {
		goto bD
	}
	dg = 1
bE:
	if dg != 0 {
		goto bF
	}
	bO = ao
bG:
	f6 = m.G1
	if f6 == 0 {
		goto bH
	}
bI:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(aT == 2) != 0 {
		goto bJ
	}
bK:
	ga = m.G1
	if ga == 0 {
		goto bL
	}
t:
	gm = m.G1
	if gm == 1 {
		s = c
		t = aj
		u = g
		v = d
		w = aQ
		x = aR
		y = e
		z = 0
		goto a
	}
	goto Z
bt:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 20
	fG = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(ak)))
	fI = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = fH
	aS = fL
	am = fI
	de = fJ
	bL = fK
	goto bu
h:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bS
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bR
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 20
	goto t
bv:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	aT = fS
	goto bw
bx:
	fU = m.G0
	bM = fU - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = am
	an = bM
	goto by
bz:
	m.StepsLeft = b - 1
	fW = Fn7338(m, aS, am)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		bP = aS
		bQ = am
		bR = bL
		bS = 0
		goto h
	}
	aU = fW
	goto bA
bB:
	fZ = *(*int32)(unsafe.Add(a, uint32(al)+256))
	f0 = *(*int32)(unsafe.Add(a, _consts[14]))
	ao = f0
	aV = fZ
	goto bC
bD:
	dg = f1
	goto bE
bF:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aT == 1) != 0 {
		goto bM
	}
	bN = ao
bN:
	f5 = m.G1
	if f5 == 0 {
		goto bO
	}
bP:
	bO = bN
	goto bG
bM:
	m.StepsLeft = b - 1
	f3 = Fn7829(m, 16823604, 13)
	a = m.M
	b = m.StepsLeft
	dh = 1
	f4 = m.G1
	if f4 == dh {
		bP = aU
		bQ = ao
		bR = aV
		bS = dh
		goto h
	}
	bN = f3
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[14])) = bN
	goto bP
bH:
	*(*int32)(unsafe.Add(a, uint32(an))) = aU
	goto bI
bJ:
	di = 1
	m.StepsLeft = b - 1
	f8 = Fn8516(m, aV, bO, di, an)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == di {
		bP = aU
		bQ = bO
		bR = aV
		bS = 2
		goto h
	}
	goto bK
bL:
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(al)+240)))
	gc = gb | 4096
	*(*uint16)(unsafe.Add(a, uint32(al)+240)) = uint16(gc)
	m.G0 = an + 16
	goto t
aa:
	aW = 0
	gq = m.G1
	if gq == 2 {
		goto bQ
	}
	bU = c
	aq = i
	dj = aW
bR:
	gy = m.G1
	if gy == 2 {
		goto bS
	}
	dk = aW
bT:
	gF = m.G1
	if gF == 0 {
		goto bU
	}
	bV = aq
	ar = dj
	dp = aW
	dq = aW
bV:
	gH = m.G1
	if gH == 0 {
		goto bW
	}
bX:
	gI = m.G1
	dr = 0
	if base.B2i32(gI == dr)|base.B2i32(dk == dr) != 0 {
		goto bY
	}
u:
	gK = m.G1
	if gK == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dt = 1
	gU = m.G1
	if gU == dt {
		s = c
		t = i
		u = g
		v = d
		w = T
		x = E
		y = e
		z = dt
		goto a
	}
	aX = ds
	goto ab
bQ:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bT)))
	gw = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bU = gv
	aq = gw
	dj = gx
	goto bR
b0:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bU
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = ar
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	ds = 0
	goto v
bS:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	dk = gE
	goto bT
bU:
	gG = m.G0
	dl = gG - 16
	m.G0 = dl
	dm = 0
	dn = int32(uint32(aq)>>4) - 243
	do = base.B2i32(aq&14 == dm) & base.B2i32(3903 < uint32(aq)) & base.B2i32(uint32(dn) < 10)
	bV = do
	ar = dl
	dp = base.B2i32(do == dm)
	dq = dn
	goto bV
bW:
	if dp != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn865(m, bU, 16827037, ar)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto b0
	}
	goto u
bZ:
	m.G0 = ar + 16
	ds = bV
	goto v
ac:
	if aX != 0 {
		N = c
		aJ = i
		aK = g
		O = d
		af = aX
		aL = E
		ag = e
		aM = h
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bX = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(bX) < 2 {
		goto w
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if dv <= 0 {
		goto w
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bX)))
	dw = dv
	bY = gW
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if i == gX {
		b1 = 1
		goto x
	}
	dx = dw - 1
	if dx != 0 {
		dw = dx
		bY = bY + 4
		goto b1
	}
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if uint32(bZ) < 2 {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if dy <= 0 {
		goto y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dz = dy
	b0 = gY
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if i == gZ {
		b1 = 1
		goto x
	}
	dA = dz - 1
	if dA != 0 {
		dz = dA
		b0 = b0 + 4
		goto b2
	}
y:
	b1 = 0
x:
	aY = b1
	goto ad
ae:
	if aY != 0 {
		ck = aY
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+128)))
	b2 = *(*int32)(unsafe.Add(a, uint32(dB+4)))
	if 2 <= uint32(b2) {
		goto b3
	}
	dI = b2
b4:
	dJ = 0
	if dI != 1 {
		ca = dJ
		goto i
	}
	if uint32(i) < 3904 {
		goto z
	}
	if i&14 != 0 {
		goto z
	}
	if 4294967285 < uint32(int32(uint32(i)>>4)-253) {
		ca = dJ
		goto i
	}
z:
	b6 = 0
	dK = *(*int32)(unsafe.Add(a, uint32(c+236)))
	if dK == b6 {
		b9 = b6
		goto A
	}
	dL = dK
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(dL+b7)))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+84))))
	dM = g7 & 31
	if base.B2i32(uint32(b7) <= uint32(dM-b7))&base.B2i32(dM != 2) != 0 {
		b9 = b6
		goto A
	}
	dN = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if dN == 0 {
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a0+24)))
	dO = dN
	b8 = g8
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if i != g9 {
		goto b7
	}
	b9 = 1
A:
	a1 = b9
C:
	if a1 != 0 {
		ck = a1
		goto q
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hb = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	dR = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if dR == cb {
		at = dQ
		au = cb
		goto j
	}
	cd = dQ
	ce = hb
	cf = dR
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if 2 <= uint32(a2) {
		goto b9
	}
	if a2 != 1 {
		at = cd
		au = cf
		goto j
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	he = Fn5322(m, i, hd)
	a = m.M
	b = m.StepsLeft
	U = he
k:
	if U != 0 {
		ay = i
		cv = U
		a5 = E
		goto s
	}
	cj = U
	goto af
i:
	a1 = ca
	goto C
ca:
	ca = 1
	goto i
b3:
	g1 = *(*int32)(unsafe.Add(a, uint32(dB)))
	aZ = b2
	as = g1
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(as) < 2 {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if dC <= 0 {
		goto D
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(as)))
	b3 = g2
	dD = dC
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if i == g3 {
		goto cd
	}
	dE = dD - 1
	if dE != 0 {
		b3 = b3 + 4
		dD = dE
		goto cc
	}
D:
	dF = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if 0 < dF {
		goto ce
	}
cf:
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	g6 = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if 1 < uint32(b5) {
		aZ = b5
		as = g6
		goto cb
	}
	dI = b5
	goto b4
cd:
	a1 = 1
	goto C
ce:
	g4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b4 = 0
	dG = dF
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b4+g4)))
	if g5 == i {
		goto ca
	}
	dH = dG - 1
	if dH != 0 {
		b4 = b4 + 4
		dG = dH
		goto cg
	}
	goto cf
B:
	ha = *(*int32)(unsafe.Add(a, uint32(a0+104)))
	dL = ha
	goto b5
b7:
	dP = dO - 1
	if dP != 0 {
		dO = dP
		b8 = b8 + 4
		goto b6
	}
	goto B
j:
	if uint32(at) < 2 {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if dU <= 0 {
		goto E
	}
	hf = *(*int32)(unsafe.Add(a, uint32(at)))
	cg = hf
	dV = dU
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cg)))
	if i == hg {
		goto ci
	}
	dW = dV - 1
	if dW != 0 {
		cg = cg + 4
		dV = dW
		goto ch
	}
E:
	dX = 0
	if uint32(au) < 2 {
		ci = dX
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if dY <= 0 {
		ci = dX
		goto l
	}
	hh = *(*int32)(unsafe.Add(a, uint32(au)))
	ch = 0
	dZ = dY
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ch+hh)))
	if hi == i {
		goto ck
	}
	d0 = dZ - 1
	if d0 != 0 {
		ch = ch + 4
		dZ = d0
		goto cj
	}
	U = 0
	goto k
b9:
	dS = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if ce != 0 {
		goto cl
	}
	dT = 0
cm:
	if a2 != 0 {
		cd = dS
		ce = dT
		cf = a2
		goto b8
	}
	at = dS
	au = cb
	goto j
cl:
	hc = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	dT = hc
	goto cm
ci:
	U = 1
	goto k
l:
	U = ci
	goto k
ck:
	ci = 1
	goto l
ag:
	m.StepsLeft = b - 1
	Fn812(m, c, i)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		s = c
		t = i
		u = g
		v = d
		w = cj
		x = E
		y = e
		z = 2
		goto a
	}
	goto ah
ai:
	hm = *(*int32)(unsafe.Add(a, uint32(c)+204))
	a3 = hm
	goto aj
ak:
	m.StepsLeft = b - 1
	ho = Fn5759(m, a3, 26, 32)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		s = c
		t = i
		u = g
		v = d
		w = a3
		x = E
		y = e
		z = 3
		goto a
	}
	n = ho
	goto al
am:
	e0 = 0
	*(*int64)(unsafe.Add(a, uint32(n+4))) = e0
	*(*int64)(unsafe.Add(a, uint32(n+12))) = e0
	*(*int32)(unsafe.Add(a, uint32(n+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = 6656
	ko = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = kp
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = i
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = d1 + 1
	hr = *(*int32)(unsafe.Add(a, uint32(n)))
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n))) = hr&32767 | hs<<15
	Q = n
	R = e
	goto c
an:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hu = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	d3 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if d3 == cm {
		aw = d2
		ax = cm
		goto m
	}
	co = d2
	cp = hu
	cq = d3
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if 2 <= uint32(a4) {
		goto co
	}
	if a4 != 1 {
		aw = co
		ax = cq
		goto m
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	hx = Fn5322(m, H, hw)
	a = m.M
	b = m.StepsLeft
	V = hx
n:
	if V != 0 {
		ay = H
		cv = V
		a5 = av
		goto s
	}
	cu = V
	goto ao
m:
	if uint32(aw) < 2 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if d6 <= 0 {
		goto F
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aw)))
	cr = hy
	d7 = d6
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cr)))
	if H == hz {
		goto cq
	}
	d8 = d7 - 1
	if d8 != 0 {
		cr = cr + 4
		d7 = d8
		goto cp
	}
F:
	d9 = 0
	if uint32(ax) < 2 {
		ct = d9
		goto o
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ea <= 0 {
		ct = d9
		goto o
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ax)))
	cs = 0
	eb = ea
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cs+hA)))
	if hB == H {
		goto cs
	}
	ec = eb - 1
	if ec != 0 {
		cs = cs + 4
		eb = ec
		goto cr
	}
	V = 0
	goto n
co:
	d4 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	if cp != 0 {
		goto ct
	}
	d5 = 0
cu:
	if a4 != 0 {
		co = d4
		cp = d5
		cq = a4
		goto cn
	}
	aw = d4
	ax = cm
	goto m
ct:
	hv = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	d5 = hv
	goto cu
cq:
	V = 1
	goto n
o:
	V = ct
	goto n
cs:
	ct = 1
	goto o
ap:
	m.StepsLeft = b - 1
	Fn812(m, c, H)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		s = c
		t = H
		u = g
		v = d
		w = cu
		x = av
		y = e
		z = 4
		goto a
	}
	goto aq
ar:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+204))
	a6 = hF
	goto as
at:
	m.StepsLeft = b - 1
	hH = Fn5759(m, a6, 25, 32)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		s = c
		t = ay
		u = g
		v = d
		w = a6
		x = a5
		y = e
		z = 5
		goto a
	}
	o = hH
	goto au
av:
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(o+4))) = e1
	*(*int64)(unsafe.Add(a, uint32(o+12))) = e1
	*(*int32)(unsafe.Add(a, uint32(o+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = 6400
	kq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = kr
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ay
	ed = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ed + 1
	hK = *(*int32)(unsafe.Add(a, uint32(o)))
	hL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(o))) = hK&32767 | hL<<15
	Q = o
	R = e
	goto c
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	hN = base.B2i32(a8&8 == 0)
	if a8&8 == 0 {
		aa = c
		bq = a7
		br = g
		ab = d
		et = hN
		bs = a8
		bt = e
		cP = h
		goto aP
	}
	l = c
	J = a7
	K = g
	F = d
	j = 16791147
	L = a8
	B = e
	G = h
	goto b
az:
	bb = 0
	hP = m.G0
	cw = hP - 16
	if 174 < uint32(az) {
		goto cv
	}
	aA = az
cw:
	if aA == 0 {
		cA = bb
		goto G
	}
	hQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(hQ) <= uint32(aA) {
		cA = bb
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = cx
	eg = cx + 20
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(cx+16))))
	if hR&1 == 0 {
		goto cx
	}
	cy = eg
cy:
	eh = int32(uint32(aA) >> 9)
	hT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if uint32(hT) <= uint32(eh) {
		bc = bb
		goto H
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cy+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(hU+eh<<2)))
	if cz == 0 {
		bc = bb
		goto H
	}
	ei = cz + 20
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(cz+16))))
	if hV&1 != 0 {
		goto cz
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = hW
cA:
	bc = ej + aA&511<<3 + 8
H:
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = cw + 12
	if bc == 0 {
		goto cB
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	cA = hX
G:
	cB = cA
cC:
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	bd = cB
	goto aA
cv:
	aA = int32(uint32(az) >> 4)
	goto cw
cx:
	hS = *(*int32)(unsafe.Add(a, uint32(eg)))
	cy = hS
	goto cy
cz:
	ej = ei
	goto cA
cB:
	cB = 0
	goto cC
aB:
	cC = 0
	hZ = m.G1
	if hZ == 2 {
		goto cD
	}
	aC = c
	be = 16796038
	aD = e
	ek = cC
	cD = cC
cE:
	h9 = m.G1
	if h9 == 2 {
		goto cF
	}
	bf = cC
cG:
	ih = m.G1
	if ih == 0 {
		goto cH
	}
	aE = ek
cI:
	ij = m.G1
	el = 0
	if base.B2i32(ij == el)|base.B2i32(bf == el) != 0 {
		goto cJ
	}
	bg = be
cK:
	im = m.G1
	if im == 0 {
		goto cL
	}
	aF = aD
	bh = cD
cM:
	ip = m.G1
	if aF != 0 {
		goto cN
	}
	em = 1
cO:
	if em != 0 {
		goto cP
	}
	cG = aF
cQ:
	iu = m.G1
	if iu == 0 {
		goto cR
	}
cS:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(bf == 2) != 0 {
		goto cT
	}
cU:
	iy = m.G1
	if iy == 0 {
		goto cV
	}
I:
	iK = m.G1
	if iK == 1 {
		s = c
		t = bd
		u = g
		v = d
		w = a9
		x = ba
		y = e
		z = 6
		goto a
	}
	goto aC
cD:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 20
	h3 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = h4
	be = h8
	aD = h5
	ek = h6
	cD = h7
	goto cE
p:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = cK
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = cJ
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 20
	goto I
cF:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	bf = ig
	goto cG
cH:
	ii = m.G0
	cE = ii - 16
	m.G0 = cE
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = aD
	aE = cE
	goto cI
cJ:
	m.StepsLeft = b - 1
	ik = Fn7338(m, be, aD)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		cH = be
		cI = aD
		cJ = cD
		cK = 0
		goto p
	}
	bg = ik
	goto cK
cL:
	in = *(*int32)(unsafe.Add(a, uint32(aC)+256))
	io = *(*int32)(unsafe.Add(a, _consts[14]))
	aF = io
	bh = in
	goto cM
cN:
	em = ip
	goto cO
cP:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(bf == 1) != 0 {
		goto cW
	}
	cF = aF
cX:
	it = m.G1
	if it == 0 {
		goto cY
	}
cZ:
	cG = cF
	goto cQ
cW:
	m.StepsLeft = b - 1
	ir = Fn7829(m, 16823604, 13)
	a = m.M
	b = m.StepsLeft
	en = 1
	is = m.G1
	if is == en {
		cH = bg
		cI = aF
		cJ = bh
		cK = en
		goto p
	}
	cF = ir
	goto cX
cY:
	*(*int32)(unsafe.Add(a, _consts[14])) = cF
	goto cZ
cR:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bg
	goto cS
cT:
	eo = 1
	m.StepsLeft = b - 1
	iw = Fn8516(m, bh, cG, eo, aE)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == eo {
		cH = bg
		cI = cG
		cJ = bh
		cK = 2
		goto p
	}
	goto cU
cV:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+240)))
	iA = iz | 4096
	*(*uint16)(unsafe.Add(a, uint32(aC)+240)) = uint16(iA)
	m.G0 = aE + 16
	goto I
aE:
	iN = *(*int32)(unsafe.Add(a, uint32(W)+204))
	bl = iN
	goto aF
aG:
	m.StepsLeft = b - 1
	iP = Fn5759(m, bl, 27, 32)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		s = W
		t = bi
		u = bj
		v = X
		w = bl
		x = cL
		y = bk
		z = 7
		goto a
	}
	p = iP
	goto aH
aI:
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(p+4))) = e2
	*(*int64)(unsafe.Add(a, uint32(p+12))) = e2
	*(*int32)(unsafe.Add(a, uint32(p+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = 6912
	ks = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = kt
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bj
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bi
	eq = *(*int32)(unsafe.Add(a, uint32(W)+208))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = eq
	*(*int32)(unsafe.Add(a, uint32(W)+208)) = eq + 1
	iS = *(*int32)(unsafe.Add(a, uint32(p)))
	iT = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(p))) = iS&32767 | iT<<15
	Q = p
	R = bk
	goto c
aK:
	iV = *(*int32)(unsafe.Add(a, uint32(Y)+204))
	bp = iV
	goto aL
aM:
	m.StepsLeft = b - 1
	iX = Fn5759(m, bp, 28, 32)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		s = Y
		t = bm
		u = bn
		v = Z
		w = bp
		x = cN
		y = bo
		z = 8
		goto a
	}
	q = iX
	goto aN
aO:
	e3 = 0
	*(*int64)(unsafe.Add(a, uint32(q+4))) = e3
	*(*int64)(unsafe.Add(a, uint32(q+12))) = e3
	*(*int32)(unsafe.Add(a, uint32(q+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = 7168
	ku = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = kv
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bn
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bm
	es = *(*int32)(unsafe.Add(a, uint32(Y)+208))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(Y)+208)) = es + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(q)))
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i0&32767 | i1<<15
	Q = q
	R = bo
	goto c
aQ:
	i3 = *(*int32)(unsafe.Add(a, uint32(aa)+204))
	bu = i3
	goto aR
aS:
	m.StepsLeft = b - 1
	i5 = Fn5759(m, bu, 29, 40)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		s = aa
		t = bq
		u = br
		v = ab
		w = bu
		x = bs
		y = bt
		z = 9
		goto a
	}
	k = i5
	goto aT
aU:
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = e4
	*(*int64)(unsafe.Add(a, uint32(k+12))) = e4
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 7424
	kw = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = kx
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = int32(uint32(bs)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = br
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bq
	eu = *(*int32)(unsafe.Add(a, uint32(aa)+208))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = eu
	*(*int32)(unsafe.Add(a, uint32(aa)+208)) = eu + 1
	i8 = *(*int32)(unsafe.Add(a, uint32(k)))
	i9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i8&32767 | i9<<15
	Q = k
	R = bt
	goto c
aW:
	jb = *(*int32)(unsafe.Add(a, uint32(ac)+204))
	by = jb
	goto aX
aY:
	m.StepsLeft = b - 1
	jd = Fn5759(m, by, 30, 32)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		s = ac
		t = bv
		u = bw
		v = ad
		w = by
		x = cQ
		y = bx
		z = 10
		goto a
	}
	r = jd
	goto aZ
a0:
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(r+4))) = e5
	*(*int64)(unsafe.Add(a, uint32(r+12))) = e5
	*(*int32)(unsafe.Add(a, uint32(r+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(r))) = 7680
	ky = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = kz
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bw
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bv
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+208))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ew
	*(*int32)(unsafe.Add(a, uint32(ac)+208)) = ew + 1
	jg = *(*int32)(unsafe.Add(a, uint32(r)))
	jh = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(r))) = jg&32767 | jh<<15
	Q = r
	R = bx
	goto c
a2:
	eF = eB
	goto a3
a4:
	jk = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if j&3 == 0 {
		ae = j
		goto f
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if jl == 0 {
		goto c0
	}
	bz = j + 1
	if bz&3 == 0 {
		ae = bz
		goto f
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if jm == 0 {
		aH = bz
		goto g
	}
	bA = j + 2
	if bA&3 == 0 {
		ae = bA
		goto f
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if jn == 0 {
		aH = bA
		goto g
	}
	eG = 3
	bB = j + eG
	if bB&eG == 0 {
		ae = bB
		goto f
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if jo == 0 {
		aH = bB
		goto g
	}
	cS = j + 4
	if cS&3 != 0 {
		aH = cS
		goto g
	}
	ae = cS
f:
	eH = ae - 5
	eI = ae - 4
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = 4
	eK = eH + eJ
	cT = eI + eJ
	eL = *(*int32)(unsafe.Add(a, uint32(cT)))
	eM = -2139062144
	if (16843008-eL|eL)&eM == eM {
		eH = eK
		eI = cT
		goto c1
	}
	eN = eK
	cU = cT
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = 1
	eP = eN + eO
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if jp != 0 {
		eN = eP
		cU = cU + eO
		goto c2
	}
	aH = eP
g:
	eQ = aH - j
c3:
	jq = *(*int32)(unsafe.Add(a, uint32(l)+156))
	bC = jk
	bD = eQ
	aI = jq
	goto a5
c0:
	eQ = 0
	goto c3
a6:
	eR = 0
	js = m.G1
	if js == 2 {
		goto c4
	}
	bF = j
	cV = bD
	cW = aI
	eS = eR
c5:
	jB = m.G1
	if jB == 2 {
		goto c6
	}
	eT = eR
c7:
	jI = m.G1
	if jI == 0 {
		goto c8
	}
	cX = eS
c9:
	jK = m.G1
	eU = 0
	if base.B2i32(jK == eU)|base.B2i32(eT == eU) != 0 {
		goto da
	}
	eV = bF
db:
	jN = m.G1
	if jN == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	jX = m.G1
	if jX == 1 {
		s = l
		t = bC
		u = bD
		v = F
		w = j
		x = aI
		y = B
		z = 11
		goto a
	}
	cY = eW
	goto a7
c4:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 16
	jw = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = *(*int32)(unsafe.Add(a, uint32(bE)))
	jy = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = jx
	cV = jy
	cW = jz
	eS = jA
	goto c5
dd:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = 0
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = cX
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 16
	eW = 0
	goto J
c6:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	eT = jH
	goto c7
c8:
	jJ = *(*int32)(unsafe.Add(a, _consts[13]))
	cX = jJ
	goto c9
da:
	m.StepsLeft = b - 1
	jL = Fn7417(m, cX, bF, cV, cW)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		goto dd
	}
	eV = jL
	goto db
dc:
	eW = eV
	goto J
a8:
	jZ = *(*int32)(unsafe.Add(a, uint32(l)+256))
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = bC
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = cY
	j0 = *(*int32)(unsafe.Add(a, _consts[17]))
	bH = j0
	bI = jZ
	bJ = B + 32
	goto a9
ba:
	m.StepsLeft = b - 1
	j2 = Fn8516(m, bI, bH, 2, bJ)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		s = l
		t = bH
		u = bI
		v = F
		w = bJ
		x = aI
		y = B
		z = 12
		goto a
	}
	cZ = j2
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(l)+272)) = cZ
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+240)))
	eX = j5 | 4096
	*(*uint16)(unsafe.Add(a, uint32(l)+240)) = uint16(eX)
	eY = eX
	goto bd
be:
	j7 = *(*int32)(unsafe.Add(a, uint32(N)+204))
	c0 = j7
	goto bf
bg:
	m.StepsLeft = b - 1
	j9 = Fn5759(m, c0, 108, 24)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		s = N
		t = c0
		u = aK
		v = O
		w = af
		x = aL
		y = ag
		z = 13
		goto a
	}
	D = j9
	goto bh
bi:
	e6 = 0
	*(*int64)(unsafe.Add(a, uint32(D+4))) = e6
	*(*int64)(unsafe.Add(a, uint32(D+12))) = e6
	*(*int32)(unsafe.Add(a, uint32(D+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(D))) = 27648
	kA = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = kB
	eZ = *(*int32)(unsafe.Add(a, uint32(N)+208))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = eZ
	*(*int32)(unsafe.Add(a, uint32(N)+208)) = eZ + 1
	kc = *(*int32)(unsafe.Add(a, uint32(D)))
	kd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(D))) = kc&32767 | kd<<15
	goto bj
bk:
	m.G0 = R + 48
	m.StepsLeft = b
	return Q
}
func Fn1205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, dl, dm, dn, do, dp, B, dq, dr, ds, dt, du, dv, dw, f, q int32
	var r, bG, S, T, U, dx, dy, dz, dA, dB, dC, dD, t, dE, G, dF int32
	var dG, bH, bI, al, aU, H, dH, V, bJ, aV, aW, aX, dI, bK, dJ, dK int32
	var bL, W, dL, bM, dM, aY, bN, s, am, X, dN, an, dO, aZ, bO, dP int32
	var a0, ao, ap, aq, ar, dQ, a1, a2, dR, bP, dS, dT, dU, bQ, bR, dV int32
	var bS, bT, bU, bV, bW, as, at, a3, Y, Z, au, aa, a4, dW, av, dX int32
	var dY, dZ, d0, d1, I, d2, d3, d4, d5, d6, d7, bX, bY, u, bZ, aw int32
	var ab, d8, d9, ea, eb, ec, ed, ee, b0, ef, g, a5, eg, eh, ei, ac int32
	var ej, a6, ax, ek, el, b1, a7, c, J, em, b2, b3, en, b4, eo, ay int32
	var b5, ep, a8, az, eq, b6, er, es, b7, et, a9, eu, ev, ew, ex, b8 int32
	var ba, ey, b9, ez, ad, ca, eA, cb, d, cc, cd, ce, aA, cf, cg, ch int32
	var ci, cj, ck, cl, C, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, eB, cD, cE, cF, cG, aB, cH, cI, cJ, cK int32
	var cL, cM, cN, D, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, eC, bb, c4, c5, aC, eD, eE, eF, eG, c6, e, eH int32
	var eI, eJ, eK, eL, eM, eN, K, eO, eP, eQ, c7, eR, L, N, w, x int32
	var y, z, eS, eT, ae, af, eU, c8, c9, aD, aE, bc, eV, eW, eX, v int32
	var bd, da, eY, db, dc, O, E, P, eZ, e0, e1, ag, e2, e3, e4, e5 int32
	var e6, ah, e7, e8, e9, fa, fb, ai, Q, dd, de, be, fc, fd, fe, ff int32
	var fg, fh, fi, aF, fj, fk, df, fl, fm, bf, A, fn, aG, fo, dg, fp int32
	var fq, aH, fr, fs, aI, ft, fu, dh, fv, bg, fw, fx, fy, bh, bi, bj int32
	var fz, di, fA, fB, fC, bk, bl, bm, bn, bo, fD, fE, fF, fG, fH, fI int32
	var aj, fJ, fK, fL, fM, fN, fO, fP, fQ, bp, bq, aJ, br, fR, fS, aK int32
	var fT, fU, fV, dj, bs, bt, bu, bv, bw, bx, by, fW, fX, aL, fY, fZ int32
	var f0, dk, bz, bA, bB, bC, bD, bE, bF, f1, f2, aM, f3, f4, f5, ak int32
	var aN, aO, aP, aQ, aR, aS, aT, f6, f7, f8, h, i, j, k, l, n int32
	var o, p, f9, ga, gb, gc, gd, ge, F, gf, gg, gh int32
	_ = fA
	R = 0
	dl = m.G1
	if dl == 2 {
		goto l
	}
	f = l0
	q = l1
	r = l2
	bG = R
	S = R
	T = R
	U = R
m:
	dx = m.G1
	if dx == 2 {
		goto n
	}
	t = R
o:
	dE = m.G1
	if dE != 0 {
		goto p
	}
	G = base.B2i32(f == 0)
q:
	dF = m.G1
	if dF == 0 {
		goto r
	}
	al = G
	aU = S
	H = T
s:
	dH = m.G1
	if dH == 0 {
		goto t
	}
	aW = aU
	aX = U
u:
	dI = m.G1
	bK = 0
	if base.B2i32(dI == bK)|base.B2i32(t == bK) != 0 {
		goto v
	}
w:
	dK = m.G1
	if dK == 0 {
		goto x
	}
	bL = aW
	W = aX
y:
	dL = m.G1
	if dL == 0 {
		goto z
	}
	s = f
	am = al
	X = bL
A:
	dN = m.G1
	if dN == 0 {
		goto B
	}
	an = am
C:
	dO = m.G1
	if dO == 0 {
		goto D
	}
	a0 = q
	ao = r
	ap = an
	aq = X
	ar = H
E:
	dQ = m.G1
	if dQ|a0 == 0 {
		goto F
	}
	a2 = a0
G:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(t == 1) != 0 {
		goto H
	}
I:
	dT = m.G1
	if dT == 0 {
		goto J
	}
	bQ = a2
K:
	bR = bQ
L:
	dV = m.G1
	if dV == 0 {
		goto M
	}
	bU = ap
	bV = aq
	bW = ar
N:
	as = s
	at = bR
	a3 = ao
	Y = bU
	Z = bV
	au = t
	aa = bW
	a4 = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(au == 2) != 0 {
		goto P
	}
	L = as
	N = a3
	w = Y
	x = Z
	y = au
	z = aa
Q:
	eS = m.G1
	if eS == 0 {
		goto R
	}
	ae = at
	af = a4
S:
	eU = m.G1
	if eU == 0 {
		goto T
	}
	aD = L
	aE = ae
	bc = N
U:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(y == 3) != 0 {
		goto V
	}
W:
	eX = m.G1
	if eX == 0 {
		goto X
	}
	v = aD
	bd = aE
	da = bc
Y:
	eY = m.G1
	if eY == 0 {
		goto Z
	}
	O = bd
	E = da
	P = af
aa:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(y == 4) != 0 {
		goto ab
	}
ac:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(y == 5) != 0 {
		goto ad
	}
ae:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(y == 6) != 0 {
		goto af
	}
ag:
	fP = m.G1
	if fP == 0 {
		goto ah
	}
	bp = v
	bq = O
	aJ = E
	br = P
ai:
	fR = m.G1
	if fR == 0 {
		goto aj
	}
	aK = bp
ak:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(y == 7) != 0 {
		goto al
	}
am:
	fV = m.G1
	if fV == 0 {
		goto an
	}
	dj = aK
	bs = bq
	bt = aJ
	bu = w
	bv = x
	bw = y
	bx = z
	by = br
ao:
	fW = m.G1
	if fW == 0 {
		goto ap
	}
	aL = dj
aq:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(bw == 8) != 0 {
		goto ar
	}
as:
	f0 = m.G1
	if f0 == 0 {
		goto at
	}
	dk = aL
	bz = bs
	bA = bt
	bB = bu
	bC = bv
	bD = bw
	bE = bx
	bF = by
au:
	f1 = m.G1
	if f1 == 0 {
		goto av
	}
	aM = dk
aw:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(bD == 9) != 0 {
		goto ax
	}
ay:
	f5 = m.G1
	if f5 == 0 {
		goto az
	}
	ak = aM
	aN = bz
	aO = bA
	aP = bB
	aQ = bC
	aR = bD
	aS = bE
	aT = bF
c:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(aR == 10) != 0 {
		goto aA
	}
aB:
	f8 = m.G1
	if f8 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 28
	dp = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	dr = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+16))
	du = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = dq
	q = dw
	r = dr
	bG = ds
	S = dt
	T = du
	U = dv
	goto m
b:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = p
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = o
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 28
	m.StepsLeft = b
	return 0
n:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	t = dD
	goto o
p:
	G = bG
	goto q
r:
	if G != 0 {
		ak = f
		aN = q
		aO = r
		aP = G
		aQ = S
		aR = t
		aS = T
		aT = U
		goto c
	}
	if f&3 != 0 {
		ak = f
		aN = q
		aO = r
		aP = G
		aQ = S
		aR = t
		aS = T
		aT = U
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if dG&31 != 12 {
		ak = f
		aN = q
		aO = r
		aP = G
		aQ = S
		aR = t
		aS = T
		aT = U
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bI = bH & -2
	al = bI
	aU = bI
	H = bH
	goto s
t:
	V = aU
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = base.B2i32(V == 17920360)
	if V == 17920360 {
		bL = V
		W = bJ
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if aV != 0 {
		V = aV
		goto aD
	}
	aW = aV
	aX = bJ
	goto u
v:
	m.StepsLeft = b - 1
	Fn3913(m, al, 17920360)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		h = f
		i = q
		j = r
		k = al
		l = aW
		n = H
		o = aX
		p = 0
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bM = f + 20
	if H&1 == 0 {
		goto aE
	}
	aY = bM
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = aY
	am = base.B2i32(bN&1 == 0)
	X = bN
	goto A
aE:
	dM = *(*int32)(unsafe.Add(a, uint32(bM)))
	aY = dM
	goto aF
B:
	if am != 0 {
		dk = s
		bz = q
		bA = r
		bB = am
		bC = X
		bD = t
		bE = H
		bF = W
		goto au
	}
	an = X & 64
	goto C
D:
	if an != 0 {
		dj = s
		bs = q
		bt = r
		bu = an
		bv = X
		bw = t
		bx = H
		by = W
		goto ao
	}
	aZ = 2
	bO = 1
	dP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = base.B2i32(dP == aZ)
	ao = r >> (uint(bO) % 32)
	ap = q >> (uint(bO) % 32)
	aq = base.B2i32(r == aZ)
	ar = base.B2i32(q == aZ)
	goto E
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if a1 != 0 {
		bR = a1
		goto L
	}
	a2 = a1
	goto G
H:
	m.StepsLeft = b - 1
	Fn1278(m, s)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dS = m.G1
	if dS == bP {
		h = s
		i = a2
		j = ao
		k = ap
		l = aq
		n = ar
		o = W
		p = bP
		goto b
	}
	goto I
J:
	dU = *(*int32)(unsafe.Add(a, uint32(s)+36))
	bQ = dU
	goto K
M:
	if ar != 0 {
		goto aG
	}
	bS = ap
aH:
	if aq != 0 {
		goto aI
	}
	bT = ao
aJ:
	bU = s + 20
	bV = bT
	bW = bS
	goto N
aG:
	bS = -1
	goto aH
aI:
	bT = 0
	goto aJ
P:
	av = 0
	dX = m.G1
	if dX == 2 {
		goto aK
	}
	bX = av
	bY = av
	u = Y
	bZ = av
	aw = aa
	ab = Z
aL:
	d8 = m.G1
	if d8 == 2 {
		goto aM
	}
	b0 = av
aN:
	ef = m.G1
	if ef == 0 {
		goto aO
	}
	g = bY
	a5 = bZ
aP:
	eg = m.G1
	if eg == 0 {
		goto aQ
	}
	b1 = bX
	a7 = g
	c = a5
	J = aw
aR:
	em = m.G1
	if em == 0 {
		goto aS
	}
	a8 = b1
	az = a7
aT:
	eq = m.G1
	b6 = 0
	if base.B2i32(eq == b6)|base.B2i32(b0 == b6) != 0 {
		goto aU
	}
	b7 = a8
aV:
	et = m.G1
	if et == 0 {
		goto aW
	}
	b8 = az
aX:
	ba = b8
e:
	ey = m.G1
	if ey == 0 {
		goto aY
	}
	c6 = ba
aZ:
	e = c6
a:
	eH = m.G1
	if eH == 0 {
		c7 = e
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eR = m.G1
	if eR == 1 {
		h = as
		i = at
		j = a3
		k = Y
		l = Z
		n = aa
		o = a4
		p = 2
		goto b
	}
	L = as
	N = c7
	w = Y
	x = Z
	y = au
	z = aa
	goto Q
aK:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bX = d7
	bY = d6
	u = d2
	bZ = d5
	aw = d3
	ab = d4
	goto aL
a0:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = a8
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	c7 = 0
	goto f
aM:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b0 = ee
	goto aN
aO:
	g = -2
	a5 = base.B2i32(u == 0)
	goto aP
aQ:
	if a5 != 0 {
		e = g
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if eh == 0 {
		e = g
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if ei == 0 {
		e = g
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if ac == 0 {
		e = g
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ej != u {
		e = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	switch a6 - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = g
		goto a
	default:
	}
	if a6 == 666 {
		goto g
	}
	if a6 != 42 {
		e = g
		goto a
	}
g:
	if 4 < uint32(ab) {
		e = g
		goto a
	}
	if aw == -1 {
		goto a1
	}
	ax = aw
a2:
	ek = base.B2i32(9 < uint32(ax))
	if 9 < uint32(ax) {
		e = g
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(ac)+136))
	b1 = ek
	a7 = base.B2i32(el != ab)
	c = ac
	J = ax
	goto aR
a1:
	ax = 6
	goto a2
aS:
	if a7 == 0 {
		goto a3
	}
a4:
	ay = -2
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ep = base.B2i32(b5 == ay)
	if b5 == ay {
		ba = ay
		goto e
	}
	a8 = ep
	az = ay
	goto aT
a3:
	b2 = 12
	b3 = *(*int32)(unsafe.Add(a, uint32(J*b2)+uint32(_consts[18])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b4 = *(*int32)(unsafe.Add(a, uint32(en*b2)+uint32(_consts[18])))
	eo = base.B2i32(b3 == b4)
	if b3 == b4 {
		ba = eo
		goto e
	}
	goto a4
aU:
	m.StepsLeft = b - 1
	er = Fn1153(m, u, 5)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto a0
	}
	b7 = er
	goto aV
aW:
	if b7 == -2 {
		e = az
		goto a
	}
	a9 = -5
	eu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eu != 0 {
		e = a9
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ev-ew != 0-ex {
		e = a9
		goto a
	}
	b8 = a9
	goto aX
aY:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if b9 != J {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ab
	c6 = 0
	goto aZ
a5:
	if b9 != 0 {
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	switch ez {
	case 0:
		goto h
	case 1:
		goto a7
	default:
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bb = eC<<1 - 2
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	c5 = 0
	*(*uint16)(unsafe.Add(a, uint32(bb+c4))) = uint16(c5)
	if bb == c5 {
		goto i
	}
	base.MemoryFill(m, c4, int32(0), bb)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = J
	aC = J * 12
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+uint32(_consts[20]))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = eD
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+uint32(_consts[21]))))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eE
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+uint32(_consts[22]))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eF
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+uint32(_consts[23]))))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eG
	goto a6
a7:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ca = 1
	eA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cb = eA + ad<<(uint(ca)%32)
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cc = ad & 3
	if cc != 0 {
		goto a8
	}
	cj = ad
	ck = cb
a9:
	if 3 <= uint32(ad-ca) {
		goto ba
	}
bb:
	cC = 1
	eB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cD = eB + d<<(uint(cC)%32)
	cE = d & 3
	if cE == 0 {
		goto bc
	}
	cF = cE
	cG = cD
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = cG - 2
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	cI = cH - d
	if uint32(cI) <= uint32(cH) {
		goto be
	}
	cJ = 0
bf:
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(cJ)
	cK = cF - 1
	if cK != 0 {
		cF = cK
		cG = aB
		goto bd
	}
	cL = d & -4
	cM = aB
bg:
	if 3 <= uint32(d-cC) {
		goto bh
	}
bi:
	goto i
a8:
	cd = cc
	ce = cb
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = ce - 2
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	cg = cf - d
	if uint32(cg) <= uint32(cf) {
		goto bk
	}
	ch = 0
bl:
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(ch)
	ci = cd - 1
	if ci != 0 {
		cd = ci
		ce = aA
		goto bj
	}
	cj = ad & -4
	ck = aA
	goto a9
bk:
	ch = cg
	goto bl
ba:
	cl = cj
	C = ck - 8
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	cn = cm - d
	if uint32(cn) <= uint32(cm) {
		goto bn
	}
	co = 0
bo:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(co)
	cp = C + 6
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	cr = cq - d
	if uint32(cr) <= uint32(cq) {
		goto bp
	}
	cs = 0
bq:
	*(*uint16)(unsafe.Add(a, uint32(cp))) = uint16(cs)
	ct = C + 4
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	cv = cu - d
	if uint32(cv) <= uint32(cu) {
		goto br
	}
	cw = 0
bs:
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(cw)
	cx = C + 2
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	cz = cy - d
	if uint32(cz) <= uint32(cy) {
		goto bt
	}
	cA = 0
bu:
	*(*uint16)(unsafe.Add(a, uint32(cx))) = uint16(cA)
	cB = cl - 4
	if cB != 0 {
		cl = cB
		C = C - 8
		goto bm
	}
	goto bb
bn:
	co = cn
	goto bo
bp:
	cs = cr
	goto bq
br:
	cw = cv
	goto bs
bt:
	cA = cz
	goto bu
bc:
	cL = d
	cM = cD
	goto bg
be:
	cJ = cI
	goto bf
bh:
	cN = cL
	D = cM - 8
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	cP = cO - d
	if uint32(cP) <= uint32(cO) {
		goto bw
	}
	cQ = 0
bx:
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cQ)
	cR = D + 6
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	cT = cS - d
	if uint32(cT) <= uint32(cS) {
		goto by
	}
	cU = 0
bz:
	*(*uint16)(unsafe.Add(a, uint32(cR))) = uint16(cU)
	cV = D + 4
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	cX = cW - d
	if uint32(cX) <= uint32(cW) {
		goto bA
	}
	cY = 0
bB:
	*(*uint16)(unsafe.Add(a, uint32(cV))) = uint16(cY)
	cZ = D + 2
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	c1 = c0 - d
	if uint32(c1) <= uint32(c0) {
		goto bC
	}
	c2 = 0
bD:
	*(*uint16)(unsafe.Add(a, uint32(cZ))) = uint16(c2)
	c3 = cN - 4
	if c3 != 0 {
		cN = c3
		D = D - 8
		goto bv
	}
	goto bi
bw:
	cQ = cP
	goto bx
by:
	cU = cT
	goto bz
bA:
	cY = cX
	goto bB
bC:
	c2 = c1
	goto bD
R:
	eT = *(*int32)(unsafe.Add(a, uint32(L)+36))
	ae = at - eT
	af = base.B2i32(N == -5)
	goto S
T:
	if af != 0 {
		v = L
		bd = ae
		da = N
		goto Y
	}
	if N != 0 {
		bp = L
		bq = ae
		aJ = N
		br = af
		goto ai
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	aD = c8
	aE = c9 + ae
	bc = c9
	goto U
V:
	m.StepsLeft = b - 1
	Fn7451(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		h = aD
		i = aE
		j = bc
		k = w
		l = x
		n = z
		o = af
		p = 3
		goto b
	}
	goto W
X:
	m.StepsLeft = b
	return 2
Z:
	db = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+12))
	O = dc + bd
	E = db
	P = dc
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn7451(m, E, O)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		h = v
		i = O
		j = E
		k = w
		l = x
		n = z
		o = P
		p = 4
		goto b
	}
	goto ac
ad:
	ag = 0
	e2 = m.G1
	if e2 == 2 {
		goto bE
	}
	ai = 16918659
	Q = ag
	dd = ag
	de = ag
	be = ag
bF:
	fc = m.G1
	if fc == 2 {
		goto bG
	}
	aF = ag
bH:
	fj = m.G1
	if fj == 0 {
		goto bI
	}
	bf = dd
	A = de
bJ:
	fn = m.G1
	if fn == 0 {
		goto bK
	}
	aG = bf
bL:
	fo = m.G1
	dg = 0
	if base.B2i32(fo == dg)|base.B2i32(aF == dg) != 0 {
		goto bM
	}
	aH = aG
bN:
	fr = m.G1
	if fr == 0 {
		goto bO
	}
	aI = be
bP:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aF == 1) != 0 {
		goto bQ
	}
	bg = Q
bR:
	fw = m.G1
	if fw == 0 {
		goto bS
	}
	bh = ai
	bi = bg
	bj = aH
bT:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(aF == 2) != 0 {
		goto bU
	}
j:
	fC = m.G1
	if fC == 0 {
		goto bV
	}
k:
	fM = m.G1
	if fM == 1 {
		h = v
		i = O
		j = E
		k = w
		l = x
		n = z
		o = P
		p = 5
		goto b
	}
	goto ae
bE:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = e7
	Q = fb
	dd = e8
	de = e9
	be = fa
	goto bF
d:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bo
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bn
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 20
	goto k
bG:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aF = fi
	goto bH
bI:
	fk = m.G0
	df = fk - 16
	m.G0 = df
	m.StepsLeft = b - 1
	fl = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bf = base.B2i32(fm&-3 == 0)
	A = df
	goto bJ
bK:
	if bf != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	aG = A + 8
	goto bL
bM:
	m.StepsLeft = b - 1
	fp = Fn8720(m, aG)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		bk = ai
		bl = Q
		bm = aG
		bn = be
		bo = 0
		goto d
	}
	aH = fp
	goto bN
bO:
	fs = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aI = fs
	goto bP
bQ:
	m.StepsLeft = b - 1
	fu = Fn3894(m, 0, aH, aI, ai, Q)
	a = m.M
	b = m.StepsLeft
	dh = 1
	fv = m.G1
	if fv == dh {
		bk = ai
		bl = Q
		bm = aH
		bn = aI
		bo = dh
		goto d
	}
	bg = fu
	goto bR
bS:
	fx = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bg
	fy = *(*int32)(unsafe.Add(a, _consts[25]))
	bh = fx
	bi = fy
	bj = A + 12
	goto bT
bU:
	di = 1
	m.StepsLeft = b - 1
	fA = Fn8603(m, bh, bi, di, bj)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == di {
		bk = bh
		bl = bi
		bm = bj
		bn = aI
		bo = 2
		goto d
	}
	goto j
bV:
	m.G0 = A + 16
	goto k
af:
	m.StepsLeft = b - 1
	Fn1278(m, v)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = v
		i = O
		j = E
		k = w
		l = x
		n = z
		o = P
		p = 6
		goto b
	}
	goto ag
ah:
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+36))
	as = v
	at = fQ
	a3 = E
	Y = w
	Z = x
	au = y
	aa = z
	a4 = P
	goto O
aj:
	fS = *(*int32)(unsafe.Add(a, uint32(bp)+44))
	aK = fS
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1268(m, aJ, aK)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = aK
		i = bq
		j = aJ
		k = w
		l = x
		n = z
		o = br
		p = 7
		goto b
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	fX = *(*int32)(unsafe.Add(a, _consts[26]))
	aL = fX
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3887(m, aL, 16802289, 0)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		h = aL
		i = bs
		j = bt
		k = bu
		l = bv
		n = bx
		o = by
		p = 8
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	f2 = *(*int32)(unsafe.Add(a, _consts[27]))
	aM = f2
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3887(m, aM, 16780883, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		h = aM
		i = bz
		j = bA
		k = bB
		l = bC
		n = bE
		o = bF
		p = 9
		goto b
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn3914(m, ak, 16847427)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		h = ak
		i = aN
		j = aO
		k = aP
		l = aQ
		n = aS
		o = aT
		p = 10
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c8, c9, da, db, dc, J, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, c, e, h, d, Y, b7, Z, aa, b8, v, dn, do, dp, dq, dr int32
	var ds, dt, f, du, dv, b9, aC, g, dw, ca, cb, dx, cc, cd, aD, F int32
	var bd, dy, ab, ce, be, bf, bg, dz, cf, dA, dB, G, cg, dC, ch, aE int32
	var dD, Q, dE, dF, ci, cj, dG, aF, z, dH, dI, ck, cl, cm, dJ, bh int32
	var ac, dK, cn, dL, dM, co, dN, bi, dO, aG, dP, dQ, ad, dR, dS, dT int32
	var I, dU, dV, ae, dW, cp, dX, dY, dZ, bj, d0, af, d1, d2, aH, d3 int32
	var d4, d5, D, d6, d7, cq, aI, d8, d9, bk, cr, bl, ea, aJ, bm, eb int32
	var ec, bn, cs, bo, ed, ct, cu, cv, bp, ee, aK, cw, cx, cy, cz, cA int32
	var bq, br, bs, bt, ef, eg, aL, eh, ei, ej, cB, L, bu, bv, bw, ek int32
	var el, cC, ag, aM, em, cD, bx, en, cE, cF, aN, aO, eo, ep, eq, cG int32
	var cH, by, bz, bA, N, er, es, cI, ah, aP, et, cJ, bB, eu, cK, cL int32
	var aQ, aR, ev, ew, ex, R, ai, aj, ak, al, am, an, ey, ez, eA, cM int32
	var bC, bD, bE, bF, bG, bH, eB, eC, aS, eD, eE, eF, bI, aT, bJ, bK int32
	var bL, bM, bN, eG, eH, eI, aU, ao, S, T, U, V, W, eJ, eK, ap int32
	var eL, aV, eM, eN, eO, eP, eQ, aW, eR, eS, eT, eU, P, cN, cO, cP int32
	var eV, eW, eX, eY, eZ, e0, e1, cQ, e2, e3, bO, cR, aq, e4, e5, bP int32
	var aX, bQ, bR, e6, cS, e7, e8, aY, e9, cT, fa, fb, bS, fc, fd, fe int32
	var ff, fg, fh, aZ, fi, fj, fk, cU, fl, a0, fm, fn, fo, fp, ar, as int32
	var at, au, av, aw, ax, fq, fr, fs, A, ay, w, x, a1, E, B, u int32
	var y, H, ft, cV, C, a2, fu, fv, a3, fw, bT, fx, fy, cW, bU, fz int32
	var az, fA, cX, fB, fC, fD, bV, fE, bW, fF, fG, a4, fH, fI, fJ, bX int32
	var fK, cY, a5, fL, cZ, fM, fN, fO, a6, fP, c0, fQ, aA, fR, c1, fS int32
	var fT, fU, bY, fV, bZ, fW, fX, a7, fY, fZ, f0, a8, f1, f2, f3, f4 int32
	var aB, f5, c2, f6, f7, f8, b0, f9, b1, ga, gb, a9, gc, gd, ge, b2 int32
	var gf, c3, b3, X, gg, gh, gi, ba, gj, gk, gl, b4, b5, gm, gn, bb int32
	var bc, gp, gq, gr, c4, c5, c6, c7, gs, gt, b6, gu, gv, gw, i, j int32
	var k, l, n, o, p, q, r, s, t, gx, gy, gz, gA, gB, gC, K int32
	var gD, gE, gF int32
	O = 0
	c8 = m.G1
	if c8 == 2 {
		goto q
	}
	c = l0
	e = l1
	h = l2
	d = l3
	Y = O
	b7 = O
	Z = O
	aa = O
	b8 = O
	v = O
r:
	dn = m.G1
	if dn == 2 {
		goto s
	}
	f = O
t:
	du = m.G1
	if du == 0 {
		goto u
	}
	aC = b7
	g = b8
v:
	dw = m.G1
	if dw == 0 {
		goto w
	}
	aD = aC
	F = Z
	bd = aa
x:
	dy = m.G1
	if dy == 0 {
		goto y
	}
	bf = Y
	bg = bd
z:
	dz = m.G1
	cf = 0
	if base.B2i32(dz == cf)|base.B2i32(f == cf) != 0 {
		goto A
	}
B:
	dB = m.G1
	if dB == 0 {
		goto C
	}
	G = bf
	cg = bg
D:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	aF = aD
	z = cg
F:
	dH = m.G1
	if dH == 0 {
		goto G
	}
	bh = aF
	ac = F
H:
	dK = m.G1
	if ac != 0 {
		goto I
	}
	cn = 1
J:
	if cn != 0 {
		goto K
	}
	aG = ac
L:
	dP = m.G1
	if dP == 0 {
		goto M
	}
	ad = bh
N:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
	I = G
P:
	dU = m.G1
	if dU == 0 {
		goto Q
	}
	ae = aG
R:
	dW = m.G1
	if ae != 0 {
		goto S
	}
	cp = 1
T:
	if cp != 0 {
		goto U
	}
	af = ae
V:
	d1 = m.G1
	if d1 == 0 {
		goto W
	}
	aH = ad
X:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	D = v
Z:
	d6 = m.G1
	if d6 == 0 {
		goto aa
	}
	ct = I
	cu = aH
	cv = af
	bp = D
ab:
	ee = m.G1
	if ee == 0 {
		goto ac
	}
	cy = ct
	cz = cu
	cA = cv
ad:
	bq = cy
	br = cz
	bs = cA
	bt = bp
ae:
	ef = m.G1
	if ef == 0 {
		goto af
	}
	aL = c
ag:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
ai:
	ej = m.G1
	if ej == 0 {
		goto aj
	}
	cB = aL
	L = bq
	bu = br
	bv = bs
	bw = bt
ak:
	ek = m.G1
	if ek == 0 {
		goto al
	}
	aN = cB
	aO = e
am:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 6) != 0 {
		goto an
	}
ao:
	eq = m.G1
	if eq == 0 {
		goto ap
	}
	cG = aN
	cH = aO
	by = L
	bz = bu
	bA = bv
	N = bw
aq:
	er = m.G1
	if er == 0 {
		goto ar
	}
	aQ = cG
	aR = cH
as:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 7) != 0 {
		goto at
	}
au:
	ex = m.G1
	if ex == 0 {
		goto av
	}
	R = aQ
	ai = aR
	aj = by
	ak = bz
	al = bA
	am = z
	an = N
e:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
ax:
	eA = m.G1
	if eA == 0 {
		goto ay
	}
	cM = R
	bC = ai
	bD = aj
	bE = ak
	bF = al
	bG = am
	bH = an
az:
	eB = m.G1
	if eB == 0 {
		goto aA
	}
	aS = cM
aB:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 9) != 0 {
		goto aC
	}
aD:
	eF = m.G1
	if eF == 0 {
		goto aE
	}
	bI = aS
	aT = bC
	bJ = bD
	bK = bE
	bL = bF
	bM = bG
	bN = bH
aF:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 10) != 0 {
		goto aG
	}
aH:
	eI = m.G1
	if eI == 0 {
		goto aI
	}
	aU = bI
	ao = aT
	S = bJ
	T = bK
	U = bL
	V = bM
	W = bN
f:
	eJ = m.G1
	if eJ == 0 {
		goto aJ
	}
	ap = aU
aK:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 11) != 0 {
		goto aL
	}
	a0 = ao
aM:
	fm = m.G1
	if fm == 0 {
		goto aN
	}
aO:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 12) != 0 {
		goto aP
	}
aQ:
	fp = m.G1
	if fp == 0 {
		goto aR
	}
	ar = ap
	as = a0
	at = S
	au = T
	av = U
	aw = V
	ax = W
g:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 13) != 0 {
		goto aS
	}
aT:
	fs = m.G1
	if fs == 0 {
		goto aU
	}
	A = ar
	ay = as
	w = h
	x = d
	a1 = at
	E = au
	B = av
	u = aw
	y = g
	H = ax
h:
	ft = m.G1
	if ft == 0 {
		goto aV
	}
	C = ay
	a2 = a1
aW:
	fu = m.G1
	if fu == 0 {
		goto aX
	}
	a3 = a2
aY:
	fw = m.G1
	if fw == 0 {
		goto aZ
	}
	bT = a3
a0:
	fx = m.G1
	if fx == 0 {
		goto a1
	}
	az = bT
a2:
	fA = m.G1
	if az != 0 {
		goto a3
	}
	cX = 1
a4:
	if cX != 0 {
		goto a5
	}
	bW = az
a6:
	fF = m.G1
	if fF == 0 {
		goto a7
	}
	a4 = bW
a8:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 15) != 0 {
		goto a9
	}
	bX = a4
ba:
	fK = m.G1
	if fK != 0 {
		goto bb
	}
	cY = base.B2i32(bX&-3 != 0)
bc:
	a5 = cY
k:
	fL = m.G1
	if fL == 0 {
		goto bd
	}
be:
	cZ = a5
bf:
	fM = m.G1
	if fM == 0 {
		goto bg
	}
	a6 = cZ
bh:
	fP = m.G1
	if fP == 0 {
		goto bi
	}
	aA = a6
bj:
	fR = m.G1
	if aA != 0 {
		goto bk
	}
	c1 = 1
bl:
	if c1 != 0 {
		goto bm
	}
	bZ = aA
bn:
	fW = m.G1
	if fW == 0 {
		goto bo
	}
	a7 = bZ
bp:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(f == 17) != 0 {
		goto bq
	}
	a8 = a7
br:
	f1 = m.G1
	if f1 == 0 {
		goto bs
	}
	aB = a8
bt:
	f5 = m.G1
	if aB != 0 {
		goto bu
	}
	c2 = 1
bv:
	if c2 != 0 {
		goto bw
	}
	b1 = aB
bx:
	ga = m.G1
	if ga == 0 {
		goto by
	}
	a9 = b1
bz:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 19) != 0 {
		goto bA
	}
	b2 = x
bB:
	gf = m.G1
	if gf != 0 {
		goto bC
	}
	c3 = base.B2i32(b2&-3 != 0)
bD:
	b3 = a9
	X = c3
bE:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 20) != 0 {
		goto bF
	}
bG:
	gi = m.G1
	if gi != 0 {
		goto bH
	}
	ba = u + 8
bI:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 21) != 0 {
		goto bJ
	}
bK:
	gl = m.G1
	if gl == 0 {
		goto bL
	}
	b4 = X
	b5 = ba
bM:
	gm = m.G1
	if gm == 0 {
		goto bN
	}
	bb = A
	bc = C
bO:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 22) != 0 {
		goto bP
	}
bQ:
	gr = m.G1
	if gr == 0 {
		goto bR
	}
	c4 = bb
	c5 = bc
	c6 = b4
	c7 = b5
bS:
	gs = m.G1
	if gs == 0 {
		goto bT
	}
	b6 = c4
bU:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 23) != 0 {
		goto bV
	}
bW:
	gw = m.G1
	if gw == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 40
	dc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	de = *(*int32)(unsafe.Add(a, uint32(J)+8))
	df = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+20))
	di = *(*int32)(unsafe.Add(a, uint32(J)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(J)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(J)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(J)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = dd
	e = dm
	h = de
	d = df
	Y = dg
	b7 = dh
	Z = di
	aa = dj
	b8 = dk
	v = dl
	goto r
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = t
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = s
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 40
	m.StepsLeft = b
	return 0
s:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	f = dt
	goto t
u:
	dv = m.G0
	b9 = dv + -64
	m.G0 = b9
	aC = base.B2i32(c == 0)
	g = b9
	goto v
w:
	if aC != 0 {
		R = c
		ai = e
		aj = Y
		ak = aC
		al = Z
		am = aa
		an = v
		goto e
	}
	ca = c & 3
	if ca != 0 {
		R = c
		ai = e
		aj = Y
		ak = ca
		al = Z
		am = aa
		an = v
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = base.B2i32(cb&31 != 12)
	if cb&31 != 12 {
		R = c
		ai = e
		aj = Y
		ak = dx
		al = Z
		am = aa
		an = v
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = cc & -2
	aD = cd
	F = cc
	bd = cd
	goto x
y:
	ab = bd
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = base.B2i32(ab == 17920772)
	if ab == 17920772 {
		G = ce
		cg = ab
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if be != 0 {
		ab = be
		goto bY
	}
	bf = ce
	bg = be
	goto z
A:
	m.StepsLeft = b - 1
	Fn3913(m, aD, 17920772)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = c
		j = e
		k = h
		l = d
		n = bf
		o = aD
		p = F
		q = bg
		r = g
		s = v
		t = 0
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ch = c + 20
	if F&1 == 0 {
		goto bZ
	}
	Q = ch
b0:
	dE = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		bI = c
		aT = e
		bJ = G
		bK = dE
		bL = F
		bM = Q
		bN = v
		goto aF
	}
	dF = base.B2i32(h == 0)
	if h == 0 {
		aU = c
		ao = e
		S = G
		T = dF
		U = F
		V = Q
		W = v
		goto f
	}
	ci = h & 3
	if ci != 0 {
		aU = c
		ao = e
		S = G
		T = ci
		U = F
		V = Q
		W = v
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	dG = base.B2i32(cj&30 != 2)
	if cj&30 != 2 {
		aU = c
		ao = e
		S = G
		T = dG
		U = F
		V = Q
		W = v
		goto f
	}
	aF = base.B2i32(d == 2)
	z = Q
	goto F
bZ:
	aE = *(*int32)(unsafe.Add(a, uint32(ch)))
	dD = base.B2i32(aE == 0)
	if aE == 0 {
		cM = c
		bC = e
		bD = G
		bE = dD
		bF = F
		bG = aE
		bH = v
		goto az
	}
	Q = aE
	goto b0
G:
	if aF != 0 {
		ct = G
		cu = aF
		cv = F
		bp = v
		goto ab
	}
	dI = base.B2i32(d == 0)
	if d == 0 {
		ar = c
		as = e
		at = G
		au = dI
		av = F
		aw = z
		ax = v
		goto g
	}
	ck = d & 3
	if ck != 0 {
		ar = c
		as = e
		at = G
		au = ck
		av = F
		aw = z
		ax = v
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = base.B2i32(cl&31 != 8)
	if cl&31 != 8 {
		ar = c
		as = e
		at = G
		au = cm
		av = F
		aw = z
		ax = v
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[28]))
	bh = cm
	ac = dJ
	goto H
I:
	cn = dK
	goto J
K:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 1) != 0 {
		goto b1
	}
	bi = ac
b2:
	dO = m.G1
	if dO == 0 {
		goto b3
	}
b4:
	aG = bi
	goto L
b1:
	m.StepsLeft = b - 1
	dM = Fn7829(m, 16828268, 6)
	a = m.M
	b = m.StepsLeft
	co = 1
	dN = m.G1
	if dN == co {
		i = c
		j = e
		k = h
		l = d
		n = G
		o = bh
		p = ac
		q = z
		r = g
		s = v
		t = co
		goto a
	}
	bi = dM
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[28])) = bi
	goto b4
M:
	m.StepsLeft = b - 1
	dQ = Fn7835(m, aG)
	a = m.M
	b = m.StepsLeft
	ad = dQ
	goto N
O:
	m.StepsLeft = b - 1
	dS = Fn4652(m, d, ad)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		i = c
		j = e
		k = h
		l = d
		n = G
		o = ad
		p = aG
		q = z
		r = g
		s = v
		t = 2
		goto a
	}
	I = dS
	goto P
Q:
	dV = *(*int32)(unsafe.Add(a, _consts[29]))
	ae = dV
	goto R
S:
	cp = dW
	goto T
U:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 3) != 0 {
		goto b5
	}
	bj = ae
b6:
	d0 = m.G1
	if d0 == 0 {
		goto b7
	}
b8:
	af = bj
	goto V
b5:
	m.StepsLeft = b - 1
	dY = Fn7829(m, 16828209, 8)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		i = c
		j = e
		k = h
		l = d
		n = I
		o = ad
		p = ae
		q = z
		r = g
		s = v
		t = 3
		goto a
	}
	bj = dY
	goto b6
b7:
	*(*int32)(unsafe.Add(a, _consts[29])) = bj
	goto b8
W:
	m.StepsLeft = b - 1
	d2 = Fn7835(m, af)
	a = m.M
	b = m.StepsLeft
	aH = d2
	goto X
Y:
	m.StepsLeft = b - 1
	d4 = Fn4652(m, d, aH)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		i = c
		j = e
		k = h
		l = d
		n = I
		o = aH
		p = af
		q = z
		r = g
		s = v
		t = 4
		goto a
	}
	D = d4
	goto Z
aa:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cq = d7 & 8
	if cq != 0 {
		bq = I
		br = cq
		bs = af
		bt = D
		goto ae
	}
	aI = 2
	if I != aI {
		goto b9
	}
	aJ = aI
ca:
	bm = base.B2i32(D == 2)
	if D == 2 {
		A = c
		ay = e
		w = h
		x = d
		a1 = bm
		E = aI
		B = aJ
		u = z
		y = g
		H = D
		goto h
	}
	if D == 0 {
		goto i
	}
	if D&3 != 0 {
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if eb&31 != 12 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bn = ec & -2
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == 18065712 {
		bo = 6
		goto cc
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bn+52)))
	if cs != 0 {
		bn = cs
		goto cb
	}
i:
	bo = 0
cc:
	ed = base.B2i32(bo == 0)
	if bo == 0 {
		cG = c
		cH = e
		by = bm
		bz = ed
		bA = aJ
		N = D
		goto aq
	}
	A = c
	ay = e
	w = h
	x = d
	a1 = bm
	E = D
	B = aJ
	u = z
	y = g
	H = D
	goto h
b9:
	if I == 0 {
		goto j
	}
	if I&3 != 0 {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d8&31 != 12 {
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I+16)))
	bk = d9 & -2
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 18065712 {
		bl = 6
		goto ce
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bk+52)))
	if cr != 0 {
		bk = cr
		goto cd
	}
j:
	bl = 0
ce:
	ea = base.B2i32(bl == 0)
	if bl == 0 {
		cB = c
		L = I
		bu = aI
		bv = ea
		bw = D
		goto ak
	}
	aJ = I
	goto ca
ac:
	aK = 2
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cx = base.B2i32(cw&8 == 0)
	if cw&8 == 0 {
		A = c
		ay = e
		w = h
		x = d
		a1 = cx
		E = aK
		B = aK
		u = z
		y = g
		H = bp
		goto h
	}
	cy = cx
	cz = aK
	cA = aK
	goto ad
af:
	eg = *(*int32)(unsafe.Add(a, _consts[30]))
	aL = eg
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3887(m, aL, 16778597, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		i = aL
		j = e
		k = h
		l = d
		n = bq
		o = br
		p = bs
		q = z
		r = g
		s = bt
		t = 5
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	el = *(*int32)(unsafe.Add(a, _consts[0]))
	if L == 0 {
		goto l
	}
	if L&3 != 0 {
		goto l
	}
	ag = L + 4
b:
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aM == 0 {
		goto cf
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if em&8220 != 0 {
		goto cg
	}
	cE = aM
ch:
	cF = cE
ci:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cF
	aN = el
	aO = g + 48
	goto am
l:
	switch L {
	case 0:
		ag = 18728596
		goto b
	default:
	case 2:
		goto cj
	case 6:
		goto ck
	}
	if L&1 != 0 {
		goto cl
	}
	cC = 18730076
cm:
	ag = cC
	goto b
ck:
	ag = 18728592
	goto b
cj:
	ag = 18728588
	goto b
cl:
	cC = 18728524
	goto cm
cf:
	cF = 0
	goto ci
cg:
	cD = aM
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(cD+20)))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if en&8220 != 0 {
		cD = bx
		goto cn
	}
	cE = bx
	goto ch
an:
	m.StepsLeft = b - 1
	Fn3887(m, aN, 16966967, aO)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = aN
		j = aO
		k = h
		l = d
		n = L
		o = bu
		p = bv
		q = z
		r = g
		s = bw
		t = 6
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	if N == 0 {
		goto m
	}
	if N&3 != 0 {
		goto m
	}
	ah = N + 4
c:
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aP == 0 {
		goto co
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if et&8220 != 0 {
		goto cp
	}
	cK = aP
cq:
	cL = cK
cr:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cL
	aQ = es
	aR = g + 32
	goto as
m:
	switch N {
	case 0:
		ah = 18728596
		goto c
	default:
	case 2:
		goto cs
	case 6:
		goto ct
	}
	if N&1 != 0 {
		goto cu
	}
	cI = 18730076
cv:
	ah = cI
	goto c
ct:
	ah = 18728592
	goto c
cs:
	ah = 18728588
	goto c
cu:
	cI = 18728524
	goto cv
co:
	cL = 0
	goto cr
cp:
	cJ = aP
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(cJ+20)))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if eu&8220 != 0 {
		cJ = bB
		goto cw
	}
	cK = bB
	goto cq
at:
	m.StepsLeft = b - 1
	Fn3887(m, aQ, 16966967, aR)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		i = aQ
		j = aR
		k = h
		l = d
		n = by
		o = bz
		p = bA
		q = z
		r = g
		s = N
		t = 7
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn3914(m, R, 16778581)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = R
		j = ai
		k = h
		l = d
		n = aj
		o = ak
		p = al
		q = am
		r = g
		s = an
		t = 8
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	eC = *(*int32)(unsafe.Add(a, _consts[11]))
	aS = eC
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3887(m, aS, 16797410, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		i = aS
		j = bC
		k = h
		l = d
		n = bD
		o = bE
		p = bF
		q = bG
		r = g
		s = bH
		t = 9
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn3890(m, aT, 21)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		i = bI
		j = aT
		k = h
		l = d
		n = bJ
		o = bK
		p = bL
		q = bM
		r = g
		s = bN
		t = 10
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	eK = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = eK
	goto aK
aL:
	aV = 0
	eM = m.G1
	if eM == 2 {
		goto cx
	}
	P = h
	cN = aV
	cO = aV
	cP = aV
cy:
	eV = m.G1
	if eV == 2 {
		goto cz
	}
	cQ = aV
cA:
	e2 = m.G1
	if e2 == 0 {
		goto cB
	}
	bP = P
	aX = cN
	bQ = cO
	bR = cP
cC:
	e6 = m.G1
	cS = 0
	if base.B2i32(e6 == cS)|base.B2i32(cQ == cS) != 0 {
		goto cD
	}
	aY = aX
cE:
	e9 = m.G1
	if e9 == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fl = m.G1
	if fl == 1 {
		i = ap
		j = ao
		k = h
		l = d
		n = S
		o = T
		p = U
		q = V
		r = g
		s = W
		t = 11
		goto a
	}
	a0 = cU
	goto aM
cx:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(aW)))
	eS = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	P = eR
	cN = eS
	cO = eU
	cP = eT
	goto cy
cG:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bP
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bQ
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	cU = 0
	goto n
cz:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	cQ = e1
	goto cA
cB:
	e3 = m.G0
	bO = e3 - 16
	m.G0 = bO
	if P == 0 {
		goto o
	}
	if P&3 != 0 {
		goto o
	}
	aq = P + 4
d:
	e4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	e5 = Fn5947(m, e4)
	a = m.M
	b = m.StepsLeft
	bP = 0
	aX = e5
	bQ = bO + 15
	bR = bO
	goto cC
o:
	switch P {
	case 0:
		aq = 18728596
		goto d
	default:
	case 2:
		goto cH
	case 6:
		goto cI
	}
	if P&1 != 0 {
		goto cJ
	}
	cR = 18730076
cK:
	aq = cR
	goto d
cI:
	aq = 18728592
	goto d
cH:
	aq = 18728588
	goto d
cJ:
	cR = 18728524
	goto cK
cD:
	m.StepsLeft = b - 1
	e7 = Fn8321(m, aX, bQ, 4561)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto cG
	}
	aY = e7
	goto cE
cF:
	if aY == 2 {
		bS = bP
		goto p
	}
	cT = aY + 16
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if fa&32 == 0 {
		bS = cT
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(cT)))
	bS = fb
p:
	m.G0 = bR + 16
	cU = bS
	goto n
aN:
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3887(m, ap, 16951070, g)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		i = ap
		j = a0
		k = h
		l = d
		n = S
		o = T
		p = U
		q = V
		r = g
		s = W
		t = 12
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = b - 1
	Fn3890(m, d, 8)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		i = ar
		j = as
		k = h
		l = d
		n = at
		o = au
		p = av
		q = aw
		r = g
		s = ax
		t = 13
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	cV = ay >> 1
	C = cV
	a2 = base.B2i32(uint32(cV-128) <= 4294967039)
	goto aW
aX:
	if a2 != 0 {
		b4 = x
		b5 = a2
		goto bM
	}
	fv = *(*int32)(unsafe.Add(a, _consts[31]))
	a3 = base.B2i32(fv != w)
	goto aY
aZ:
	if a3 != 0 {
		cZ = a3
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = C
	bT = base.B2i32(x != 2)
	goto a0
a1:
	if bT == 0 {
		goto cL
	}
	cW = -3
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+13)) = uint8(base.B2i32(B&cW != bU))
	if x&cW == bU {
		a5 = bU
		goto k
	}
	fz = *(*int32)(unsafe.Add(a, _consts[32]))
	az = fz
	goto a2
cL:
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+13)) = uint8(fy)
	a5 = 0
	goto k
a3:
	cX = fA
	goto a4
a5:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 14) != 0 {
		goto cM
	}
	bV = az
cN:
	fE = m.G1
	if fE == 0 {
		goto cO
	}
cP:
	bW = bV
	goto a6
cM:
	m.StepsLeft = b - 1
	fC = Fn7829(m, 16858221, 25)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		i = A
		j = C
		k = w
		l = x
		n = az
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 14
		goto a
	}
	bV = fC
	goto cN
cO:
	*(*int32)(unsafe.Add(a, _consts[32])) = bV
	goto cP
a7:
	m.StepsLeft = b - 1
	fG = Fn7835(m, bW)
	a = m.M
	b = m.StepsLeft
	a4 = fG
	goto a8
a9:
	m.StepsLeft = b - 1
	fI = Fn4652(m, x, a4)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = A
		j = C
		k = w
		l = x
		n = a4
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 15
		goto a
	}
	bX = fI
	goto ba
bb:
	cY = bX
	goto bc
bd:
	*(*uint8)(unsafe.Add(a, uint32(u)+14)) = uint8(a5)
	goto be
bg:
	fN = *(*int32)(unsafe.Add(a, _consts[5]))
	if w == fN {
		goto cQ
	}
cR:
	a6 = x & -3
	goto bh
cQ:
	fO = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(fO)
	goto cR
bi:
	c0 = 0
	if a6 == c0 {
		b3 = a6
		X = c0
		goto bE
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[33]))
	aA = fQ
	goto bj
bk:
	c1 = fR
	goto bl
bm:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 16) != 0 {
		goto cS
	}
	bY = aA
cT:
	fV = m.G1
	if fV == 0 {
		goto cU
	}
cV:
	bZ = bY
	goto bn
cS:
	m.StepsLeft = b - 1
	fT = Fn7829(m, 16843098, 27)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		i = A
		j = C
		k = w
		l = x
		n = aA
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 16
		goto a
	}
	bY = fT
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[33])) = bY
	goto cV
bo:
	m.StepsLeft = b - 1
	fX = Fn7835(m, bZ)
	a = m.M
	b = m.StepsLeft
	a7 = fX
	goto bp
bq:
	m.StepsLeft = b - 1
	fZ = Fn4652(m, x, a7)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = A
		j = C
		k = w
		l = x
		n = a7
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 17
		goto a
	}
	a8 = fZ
	goto br
bs:
	if a8&-3 != 0 {
		goto cW
	}
cX:
	f4 = *(*int32)(unsafe.Add(a, _consts[34]))
	aB = f4
	goto bt
cW:
	f2 = *(*int32)(unsafe.Add(a, _consts[5]))
	if f2 != w {
		c4 = A
		c5 = C
		c6 = x
		c7 = a8
		goto bS
	}
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(f3)
	goto cX
bu:
	c2 = f5
	goto bv
bw:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 18) != 0 {
		goto cY
	}
	b0 = aB
cZ:
	f9 = m.G1
	if f9 == 0 {
		goto c0
	}
c1:
	b1 = b0
	goto bx
cY:
	m.StepsLeft = b - 1
	f7 = Fn7829(m, 16865091, 9)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = A
		j = C
		k = w
		l = x
		n = aB
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 18
		goto a
	}
	b0 = f7
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, _consts[34])) = b0
	goto c1
by:
	m.StepsLeft = b - 1
	gb = Fn7835(m, b1)
	a = m.M
	b = m.StepsLeft
	a9 = gb
	goto bz
bA:
	m.StepsLeft = b - 1
	gd = Fn4652(m, x, a9)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		i = A
		j = C
		k = w
		l = x
		n = a9
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 19
		goto a
	}
	b2 = gd
	goto bB
bC:
	c3 = b2
	goto bD
bF:
	m.StepsLeft = b - 1
	Fn1389(m, A, u, w, C, X, B)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		i = A
		j = C
		k = w
		l = X
		n = b3
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 20
		goto a
	}
	goto bG
bH:
	ba = b3
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1473(m, A, ba, w, C, X, E)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		i = A
		j = C
		k = w
		l = X
		n = ba
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 21
		goto a
	}
	goto bK
bL:
	m.G0 = y - -64
	m.StepsLeft = b
	return 2
bN:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = C
	gn = *(*int32)(unsafe.Add(a, _consts[35]))
	bb = gn
	bc = y + 16
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn3887(m, bb, 16974881, bc)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		i = bb
		j = bc
		k = w
		l = b4
		n = b5
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 22
		goto a
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	gt = *(*int32)(unsafe.Add(a, _consts[11]))
	b6 = gt
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3887(m, b6, 16803086, 0)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		i = b6
		j = c5
		k = w
		l = c6
		n = c7
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 23
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, fe, ff, fg, fh, fi, z, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, c, e, bF, d, G, cY, cZ, X, x, w, ft, fu, fv, fw, fx int32
	var fy, fz, f, fA, c0, at, aO, Y, ah, fB, c1, bG, fC, fD, fE, fF int32
	var fG, c2, fH, fI, aP, c3, fJ, fK, fL, fM, fN, fO, fP, c4, fQ, c5 int32
	var Z, c6, fR, fS, fT, c7, fU, fV, bH, fW, c8, fX, fY, fZ, f0, f1 int32
	var f2, f3, c9, f4, f5, f6, da, f7, db, f8, aQ, f9, bI, ga, gb, gc int32
	var gd, ge, dc, gf, gg, aR, dd, gh, gi, gj, gk, gl, gm, gn, de, gp int32
	var df, aa, dg, gq, gr, gs, dh, gt, gu, bJ, gv, di, gw, gx, gy, gz int32
	var gA, gB, gC, dj, gD, gE, gF, dk, dl, gG, dm, gH, ai, gI, gJ, dn int32
	var do, aS, bK, ab, gK, au, dp, bL, bM, bN, gL, gM, gN, dq, aj, gO int32
	var dr, gP, aT, bO, bP, g, gQ, aU, gR, gS, gT, gU, gV, bQ, gW, gX int32
	var gY, H, av, ds, gZ, g0, g1, g2, g3, g4, g5, bR, g6, ak, g7, g8 int32
	var dt, du, dv, aV, aW, g9, bS, dw, ha, dx, hb, hc, hd, dy, he, dz int32
	var aX, aY, hf, dA, hg, hh, dB, dC, dD, hi, hj, hk, hl, hm, hn, bT int32
	var ho, hp, hq, dE, hr, h, hs, aZ, ht, hu, hv, hw, hx, bU, hy, hz int32
	var hA, I, aw, dF, hB, hC, hD, hE, hF, hG, hH, bV, hI, al, hJ, hK int32
	var dG, dH, dI, a0, a1, hL, bW, dJ, hM, dK, hN, hO, hP, dL, hQ, dM int32
	var a2, a3, hR, dN, hS, hT, dO, dP, dQ, hU, hV, hW, hX, hY, hZ, bX int32
	var h0, h1, h2, dR, h3, J, h4, h5, a4, h6, am, a5, h7, bY, h8, h9 int32
	var ia, ib, ic, bZ, id, ie, ig, a6, dS, dT, ih, ii, ij, ik, il, im int32
	var in, dU, io, dV, a7, ac, ip, dW, b0, b1, b2, iq, dX, ir, is, a8 int32
	var it, iu, dY, dZ, d0, iv, d1, iw, d2, ix, iy, iz, iA, iB, iC, b3 int32
	var iD, iE, iF, d3, iG, C, iH, iI, ax, a9, iJ, b4, iK, iL, iM, iN int32
	var iO, b5, iP, iQ, iR, ba, d4, d5, iS, iT, iU, iV, iW, iX, iY, d6 int32
	var iZ, d7, bb, ad, i0, d8, b6, b7, b8, i1, d9, i2, i3, bc, i4, i5 int32
	var ea, eb, ec, i6, ed, i7, ee, i8, i9, ja, jb, jc, jd, b9, je, jf int32
	var jg, ef, jh, K, ji, jj, jk, jl, jm, jn, L, jo, jp, jq, jr, js int32
	var jt, ju, v, eg, u, ca, A, cb, cc, jv, jw, jx, jy, jz, jA, jB int32
	var D, jC, jD, ay, eh, jE, ei, ej, ek, jF, el, jG, jH, jI, bd, jJ int32
	var be, jK, em, bf, jL, cd, an, en, eo, ep, eq, ce, er, es, et, cf int32
	var eu, ev, jM, az, cg, ew, ch, ex, ci, ae, ao, jN, jO, ey, jP, i int32
	var jQ, jR, jS, ez, jT, jU, cj, ap, jV, jW, jX, af, jY, jZ, j0, N int32
	var j1, eA, aA, j2, j3, j4, eB, j5, j6, j7, bg, j8, j9, bh, ka, kb int32
	var kc, ck, kd, ke, eC, kf, kg, eD, eE, eF, eG, cl, kh, ki, cm, kj int32
	var kk, eH, kl, cn, km, kn, O, P, Q, R, S, T, U, ko, kp, kq int32
	var kr, ks, kt, V, ku, kv, kw, aB, kx, aC, ky, ag, kz, aq, kA, kB int32
	var kC, kD, bi, kE, co, cp, kF, kG, bj, kH, eI, cq, bk, kI, kJ, ar int32
	var kK, aD, kL, kM, kN, kO, kP, cr, kQ, kR, kS, as, eJ, eK, kT, kU int32
	var kV, kW, kX, kY, kZ, cs, k0, k1, eL, aE, E, ct, k2, eM, eN, eO int32
	var k3, bl, bm, k4, eP, k5, k6, k7, eQ, k8, k9, aF, bn, la, lb, lc int32
	var ld, eR, bo, le, eS, lf, lg, lh, li, lj, lk, cu, ll, lm, ln, eT int32
	var lo, bp, lp, lq, eU, eV, eW, eX, lr, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, ls, lt, lu, bq, br, bs, bt, bu, bv, bw, bx, lv, lw, lx, ly int32
	var lz, lA, lB, lC, by, lD, lE, lF, lG, lH, lI, lJ, cv, lK, eY, lL int32
	var lM, bz, lN, lO, eZ, lP, e0, lQ, e1, e2, lR, lS, lT, lU, lV, e3 int32
	var lW, lX, lY, lZ, l5, e4, l6, bA, l7, l8, l9, e5, cw, cx, cy, cz int32
	var cA, cB, cC, cD, ma, mb, bB, mc, md, me, e6, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, mf, mg, bC, mh, mi, mj, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, mk, ml, mm, mn, mo, mp, mq, mr, bD, ms, mt, mu, mv, mw int32
	var mx, my, cV, mz, e7, mA, mB, bE, mC, mD, e8, mE, e9, mF, fa, fb int32
	var mG, mH, mI, mJ, mK, fc, mL, mM, mN, mO, mP, fd, mQ, cW, mR, mS int32
	var mT, j, k, l, n, o, p, q, r, s, t, mU, mV, mW, mX, mY int32
	var mZ, B, m0, m1, m2 int32
	var m3, cX, F, W int64
	_, _ = ke, kf
	y = 0
	fe = m.G1
	if fe == 2 {
		goto F
	}
	c = l0
	e = l1
	bF = l2
	d = l3
	G = l4
	cY = y
	cZ = y
	X = y
	x = y
	w = y
G:
	ft = m.G1
	if ft == 2 {
		goto H
	}
	f = y
I:
	fA = m.G1
	if fA == 0 {
		goto J
	}
	aO = bF
	Y = cY
	ah = cZ
K:
	fB = m.G1
	c1 = 0
	if base.B2i32(fB == c1)|base.B2i32(f == c1) != 0 {
		goto L
	}
	db = aO
M:
	f8 = m.G1
	if f8 != 0 {
		goto N
	}
	aQ = ah + 8
O:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	dm = aQ
Q:
	gH = m.G1
	if gH != 0 {
		goto R
	}
	ai = base.B2i32(c == 0)
S:
	gI = m.G1
	if gI == 0 {
		goto T
	}
	aS = ai
	bK = G
	ab = Y
U:
	gK = m.G1
	if gK == 0 {
		goto V
	}
	bM = bK
	bN = X
W:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(f == 2) != 0 {
		goto X
	}
Y:
	gN = m.G1
	if gN == 0 {
		goto Z
	}
	dq = bM
	aj = bN
aa:
	gO = m.G1
	if gO == 0 {
		goto ab
	}
	bP = aS
	g = dq
ac:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(f == 3) != 0 {
		goto ad
	}
	h = bP
ae:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
	J = ab
ag:
	h4 = m.G1
	if h4 == 0 {
		goto ah
	}
	am = aj
	a5 = x
ai:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	C = a5
ak:
	iH = m.G1
	if iH == 0 {
		goto al
	}
	ax = J
	a9 = w
am:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 6) != 0 {
		goto an
	}
	K = a9
ao:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
	aC = ax
aq:
	ky = m.G1
	if ky != 0 {
		goto ar
	}
	ag = base.B2i32(aC == 0)
as:
	kz = m.G1
	if kz == 0 {
		goto at
	}
	aq = aC
au:
	kA = m.G1
	if kA == 0 {
		goto av
	}
aw:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(f == 8) != 0 {
		goto ax
	}
f:
	kD = m.G1
	if kD == 0 {
		goto ay
	}
	bi = e
az:
	kE = m.G1
	if kE == 0 {
		goto aA
	}
	cp = bi
aB:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(f == 9) != 0 {
		goto aC
	}
aD:
	bj = cp
l:
	kH = m.G1
	if kH == 0 {
		goto aE
	}
	cq = bj
	bk = aq
aF:
	kI = m.G1
	if kI == 0 {
		goto aG
	}
	ar = g
aH:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(f == 10) != 0 {
		goto aI
	}
	bp = cq
aJ:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(f == 11) != 0 {
		goto aK
	}
aL:
	eU = bp
	eV = d
	eW = ar
	eX = bk
aM:
	lr = m.G1
	if lr == 0 {
		goto aN
	}
	aG = eU
	aH = h
	aI = eV
	aJ = eW
	aK = eX
	aL = ag
	aM = C
	aN = K
g:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
aP:
	lu = m.G1
	if lu == 0 {
		goto aQ
	}
	bq = aG
	br = aH
	bs = aI
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
aR:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(f == 13) != 0 {
		goto aS
	}
	bA = c
aT:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(f == 14) != 0 {
		goto aU
	}
aV:
	l9 = m.G1
	if l9 == 0 {
		goto aW
	}
	e5 = bA
	cw = bq
	cx = br
	cy = bs
	cz = bt
	cA = bu
	cB = bv
	cC = bw
	cD = bx
aX:
	ma = m.G1
	if ma == 0 {
		goto aY
	}
	bB = e5
aZ:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(f == 15) != 0 {
		goto a0
	}
a1:
	me = m.G1
	if me == 0 {
		goto a2
	}
	e6 = bB
	cE = cw
	cF = cx
	cG = cy
	cH = cz
	cI = cA
	cJ = cB
	cK = cC
	cL = cD
a3:
	mf = m.G1
	if mf == 0 {
		goto a4
	}
	bC = e6
a5:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(f == 16) != 0 {
		goto a6
	}
a7:
	mj = m.G1
	if mj == 0 {
		goto a8
	}
	cM = bC
	cN = cE
	cO = cF
	cP = cG
	cQ = cH
	cR = cI
	cS = cJ
	cT = cK
	cU = cL
a9:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(f == 17) != 0 {
		goto ba
	}
	cW = cM
bb:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(f == 18) != 0 {
		goto bc
	}
bd:
	mT = m.G1
	if mT == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 40
	fi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(z)))
	fk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fp = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(z)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = fj
	e = fs
	bF = fk
	d = fl
	G = fm
	cY = fn
	cZ = fo
	X = fp
	x = fq
	w = fr
	goto G
a:
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = t
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 4
	mZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = s
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 40
	m.StepsLeft = b
	return 0
H:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	f = fz
	goto I
J:
	c0 = m.G0
	at = c0 - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bF
	aO = at + 12
	Y = c0
	ah = at
	goto K
L:
	bG = 0
	fC = m.G1
	if fC == 2 {
		goto bf
	}
	aP = aO
	c3 = bG
bg:
	fJ = m.G1
	if fJ == 2 {
		goto bh
	}
	c4 = bG
bi:
	fQ = m.G1
	if fQ == 0 {
		goto bj
	}
	Z = c3
	c6 = bG
bk:
	fR = m.G1
	if fR == 0 {
		goto bl
	}
bm:
	fT = m.G1
	c7 = 0
	if base.B2i32(fT == c7)|base.B2i32(c4 == c7) != 0 {
		goto bn
	}
	bH = Z
bo:
	fW = m.G1
	if fW == 0 {
		goto bp
	}
bq:
	c8 = bH
br:
	fX = m.G1
	if fX == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f7 = m.G1
	if f7 == 1 {
		j = c
		k = e
		l = aO
		n = d
		o = G
		p = Y
		q = X
		r = x
		s = w
		t = 0
		goto a
	}
	db = da
	goto M
bf:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 8
	fG = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(c2)))
	fI = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aP = fH
	c3 = fI
	goto bg
bt:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aP
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = Z
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 8
	da = 0
	goto m
bh:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	c4 = fP
	goto bi
bj:
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	Z = c5
	c6 = base.B2i32(c5 == 0)
	goto bk
bl:
	if c6 != 0 {
		goto n
	}
	if Z&3 != 0 {
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fS&31 == 5 {
		c8 = Z
		goto br
	}
n:
	goto bm
bn:
	m.StepsLeft = b - 1
	fU = Fn5985(m, Z, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bt
	}
	bH = fU
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH
	goto bq
bs:
	da = c8
	goto m
N:
	aQ = db
	goto O
P:
	bI = 0
	ga = m.G1
	if ga == 2 {
		goto bu
	}
	aR = aQ
	dd = bI
bv:
	gh = m.G1
	if gh == 2 {
		goto bw
	}
	de = bI
bx:
	gp = m.G1
	if gp == 0 {
		goto by
	}
	aa = dd
	dg = bI
bz:
	gq = m.G1
	if gq == 0 {
		goto bA
	}
bB:
	gs = m.G1
	dh = 0
	if base.B2i32(gs == dh)|base.B2i32(de == dh) != 0 {
		goto bC
	}
	bJ = aa
bD:
	gv = m.G1
	if gv == 0 {
		goto bE
	}
bF:
	di = bJ
bG:
	gw = m.G1
	if gw == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dl = 1
	gG = m.G1
	if gG == dl {
		j = c
		k = e
		l = aQ
		n = d
		o = G
		p = Y
		q = X
		r = x
		s = w
		t = dl
		goto a
	}
	dm = dk
	goto Q
bu:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 8
	ge = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(dc)))
	gg = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	aR = gf
	dd = gg
	goto bv
bI:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aR
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = aa
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 8
	dk = 0
	goto o
bw:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	de = gn
	goto bx
by:
	df = *(*int32)(unsafe.Add(a, uint32(aR)))
	aa = df
	dg = base.B2i32(df == 0)
	goto bz
bA:
	if dg != 0 {
		goto p
	}
	if aa&3 != 0 {
		goto p
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gr&31 == 5 {
		di = aa
		goto bG
	}
p:
	goto bB
bC:
	m.StepsLeft = b - 1
	gt = Fn5985(m, aa, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bI
	}
	bJ = gt
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bJ
	goto bF
bH:
	dk = di
	goto o
R:
	ai = dm
	goto S
T:
	if ai != 0 {
		aG = e
		aH = ai
		aI = d
		aJ = G
		aK = Y
		aL = X
		aM = x
		aN = w
		goto g
	}
	if c&3 != 0 {
		aG = e
		aH = ai
		aI = d
		aJ = G
		aK = Y
		aL = X
		aM = x
		aN = w
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gJ&31 != 12 {
		aG = e
		aH = ai
		aI = d
		aJ = G
		aK = Y
		aL = X
		aM = x
		aN = w
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	do = dn & -2
	aS = dn
	bK = do
	ab = do
	goto U
V:
	au = bK
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = base.B2i32(au == 17920964)
	if au == 17920964 {
		dq = au
		aj = dp
		goto aa
	}
	bL = *(*int32)(unsafe.Add(a, uint32(au)+52))
	if bL != 0 {
		au = bL
		goto bJ
	}
	bM = bL
	bN = dp
	goto W
X:
	m.StepsLeft = b - 1
	Fn3913(m, ab, 17920964)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		j = c
		k = e
		l = aS
		n = d
		o = bM
		p = ab
		q = bN
		r = x
		s = w
		t = 2
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dr = c + 20
	if aS&1 == 0 {
		goto bK
	}
	aT = dr
bL:
	bO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bO != 0 {
		bq = e
		br = bO
		bs = d
		bt = aT
		bu = ab
		bv = aj
		bw = x
		bx = w
		goto aR
	}
	bP = bO
	g = aT
	goto ac
bK:
	gP = *(*int32)(unsafe.Add(a, uint32(dr)))
	aT = gP
	goto bL
ad:
	aU = 0
	gR = m.G1
	if gR == 2 {
		goto bM
	}
	H = e
	av = aU
	ds = aU
bN:
	gZ = m.G1
	if gZ == 2 {
		goto bO
	}
	bR = aU
bP:
	g6 = m.G1
	if g6 != 0 {
		goto bQ
	}
	ak = base.B2i32(H == 0)
bR:
	g7 = m.G1
	if g7 == 0 {
		goto bS
	}
	dv = aU
	aV = av
	aW = ak
bT:
	g9 = m.G1
	if g9 == 0 {
		goto bU
	}
bV:
	ha = m.G1
	dx = 0
	if base.B2i32(ha == dx)|base.B2i32(bR == dx) != 0 {
		goto bW
	}
bX:
	hc = m.G1
	if hc == 0 {
		goto bY
	}
bZ:
	hd = m.G1
	if hd == 0 {
		goto b0
	}
	aX = aV
	aY = aW
h:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(bR == 1) != 0 {
		goto b1
	}
b2:
	hh = m.G1
	if hh == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hr = m.G1
	if hr == 1 {
		j = c
		k = e
		l = bP
		n = d
		o = g
		p = ab
		q = aj
		r = x
		s = w
		t = 3
		goto a
	}
	h = dE
	goto ae
bM:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	gX = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	H = gW
	av = gY
	ds = gX
	goto bN
r:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = dD
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = H
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = dB
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 12
	dE = 0
	goto q
bO:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bR = g5
	goto bP
bQ:
	ak = ds
	goto bR
bS:
	if ak != 0 {
		aX = av
		aY = ak
		goto h
	}
	if H&3 != 0 {
		aX = av
		aY = ak
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if g8&31 != 12 {
		aX = av
		aY = ak
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(H)+16))
	du = dt & -2
	dv = du
	aV = dt
	aW = du
	goto bT
bU:
	bS = dv
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 17921028 {
		goto bZ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bS)+52))
	if dw != 0 {
		bS = dw
		goto b4
	}
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn3913(m, aW, 17921028)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		dB = aV
		dC = aW
		dD = 0
		goto r
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	dy = H + 20
	if aV&1 != 0 {
		goto b5
	}
	he = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = he
b6:
	dE = dz
	goto q
b5:
	dz = dy
	goto b6
b1:
	m.StepsLeft = b - 1
	Fn3914(m, H, 16872366)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hg = m.G1
	if hg == dA {
		dB = aX
		dC = aY
		dD = dA
		goto r
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aZ = 0
	ht = m.G1
	if ht == 2 {
		goto b7
	}
	I = d
	aw = aZ
	dF = aZ
b8:
	hB = m.G1
	if hB == 2 {
		goto b9
	}
	bV = aZ
ca:
	hI = m.G1
	if hI != 0 {
		goto cb
	}
	al = base.B2i32(I == 0)
cc:
	hJ = m.G1
	if hJ == 0 {
		goto cd
	}
	dI = aZ
	a0 = aw
	a1 = al
ce:
	hL = m.G1
	if hL == 0 {
		goto cf
	}
cg:
	hM = m.G1
	dK = 0
	if base.B2i32(hM == dK)|base.B2i32(bV == dK) != 0 {
		goto ch
	}
ci:
	hO = m.G1
	if hO == 0 {
		goto cj
	}
ck:
	hP = m.G1
	if hP == 0 {
		goto cl
	}
	a2 = a0
	a3 = a1
i:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(bV == 1) != 0 {
		goto cm
	}
cn:
	hT = m.G1
	if hT == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h3 = m.G1
	if h3 == 1 {
		j = c
		k = e
		l = h
		n = d
		o = g
		p = ab
		q = aj
		r = x
		s = w
		t = 4
		goto a
	}
	J = dR
	goto ag
b7:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 12
	hx = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(bU)))
	hz = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	I = hy
	aw = hA
	dF = hz
	goto b8
t:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = dQ
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = I
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = dO
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	dR = 0
	goto s
b9:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	bV = hH
	goto ca
cb:
	al = dF
	goto cc
cd:
	if al != 0 {
		a2 = aw
		a3 = al
		goto i
	}
	if I&3 != 0 {
		a2 = aw
		a3 = al
		goto i
	}
	hK = *(*int32)(unsafe.Add(a, uint32(I)))
	if hK&31 != 12 {
		a2 = aw
		a3 = al
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dH = dG & -2
	dI = dH
	a0 = dG
	a1 = dH
	goto ce
cf:
	bW = dI
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW == 17921028 {
		goto ck
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bW)+52))
	if dJ != 0 {
		bW = dJ
		goto cp
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn3913(m, a1, 17921028)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		dO = a0
		dP = a1
		dQ = 0
		goto t
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	dL = I + 20
	if a0&1 != 0 {
		goto cq
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = hQ
cr:
	dR = dM
	goto s
cq:
	dM = dL
	goto cr
cm:
	m.StepsLeft = b - 1
	Fn3914(m, I, 16872366)
	a = m.M
	b = m.StepsLeft
	dN = 1
	hS = m.G1
	if hS == dN {
		dO = a2
		dP = a3
		dQ = dN
		goto t
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	h5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if h5 == 0 {
		e5 = c
		cw = e
		cx = h
		cy = d
		cz = g
		cA = J
		cB = aj
		cC = x
		cD = w
		goto aX
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4 == 0 {
		e6 = c
		cE = e
		cF = h
		cG = d
		cH = g
		cI = J
		cJ = a4
		cK = x
		cL = w
		goto a3
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if h6 != 0 {
		cM = c
		cN = e
		cO = h
		cP = d
		cQ = g
		cR = J
		cS = a4
		cT = x
		cU = w
		goto a9
	}
	am = a4
	a5 = ah + 12
	goto ai
aj:
	bY = 0
	h8 = m.G1
	if h8 == 2 {
		goto cs
	}
	a6 = a5
	dS = bY
	dT = bY
ct:
	ih = m.G1
	if ih == 2 {
		goto cu
	}
	dU = bY
cv:
	io = m.G1
	if io == 0 {
		goto cw
	}
	a7 = dS
	ac = dT
cx:
	ip = m.G1
	if ip == 0 {
		goto cy
	}
	b2 = a7
cz:
	iq = m.G1
	dX = 0
	if base.B2i32(iq == dX)|base.B2i32(dU == dX) != 0 {
		goto cA
	}
	a8 = ac
cB:
	it = m.G1
	if it == 0 {
		goto cC
	}
	dY = b2
cD:
	dZ = dY
	d0 = a8
cE:
	iv = m.G1
	if iv == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iG = m.G1
	if iG == 1 {
		j = c
		k = e
		l = h
		n = d
		o = g
		p = J
		q = am
		r = a5
		s = w
		t = 5
		goto a
	}
	C = d3
	goto ak
cs:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ie = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	a6 = id
	dS = ig
	dT = ie
	goto ct
cG:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = a6
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b2
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 12
	d3 = 0
	goto u
cu:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	dU = in
	goto cv
cw:
	dV = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = base.B2i32(dV == 0)
	ac = dV
	goto cx
cy:
	if a7 != 0 {
		b1 = a7
		goto v
	}
	dW = ac & 3
	if dW != 0 {
		b1 = dW
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b0&31 == 5 {
		dZ = b0
		d0 = ac
		goto cE
	}
	b1 = b0
v:
	b2 = b1
	goto cz
cA:
	m.StepsLeft = b - 1
	ir = Fn5985(m, ac, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		goto cG
	}
	a8 = ir
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8
	iu = *(*int32)(unsafe.Add(a, uint32(a8)))
	dY = iu
	goto cD
cF:
	d1 = d0 + 16
	if dZ&8192 != 0 {
		goto cH
	}
	d2 = d1
cI:
	d3 = d2
	goto u
cH:
	iw = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = iw
	goto cI
al:
	iI = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = iI
	a9 = ah + 8
	goto am
an:
	b4 = 0
	iK = m.G1
	if iK == 2 {
		goto cJ
	}
	ba = a9
	d4 = b4
	d5 = b4
cK:
	iS = m.G1
	if iS == 2 {
		goto cL
	}
	d6 = b4
cM:
	iZ = m.G1
	if iZ == 0 {
		goto cN
	}
	bb = d4
	ad = d5
cO:
	i0 = m.G1
	if i0 == 0 {
		goto cP
	}
	b8 = bb
cQ:
	i1 = m.G1
	d9 = 0
	if base.B2i32(i1 == d9)|base.B2i32(d6 == d9) != 0 {
		goto cR
	}
	bc = ad
cS:
	i4 = m.G1
	if i4 == 0 {
		goto cT
	}
	ea = b8
cU:
	eb = ea
	ec = bc
cV:
	i6 = m.G1
	if i6 == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jh = m.G1
	if jh == 1 {
		j = c
		k = e
		l = h
		n = d
		o = g
		p = ax
		q = am
		r = C
		s = a9
		t = 6
		goto a
	}
	K = ef
	goto ao
cJ:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 12
	iO = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(b5)))
	iQ = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ba = iP
	d4 = iR
	d5 = iQ
	goto cK
cX:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ba
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b8
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 12
	ef = 0
	goto w
cL:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	d6 = iY
	goto cM
cN:
	d7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = base.B2i32(d7 == 0)
	ad = d7
	goto cO
cP:
	if bb != 0 {
		b7 = bb
		goto x
	}
	d8 = ad & 3
	if d8 != 0 {
		b7 = d8
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b6&31 == 5 {
		eb = b6
		ec = ad
		goto cV
	}
	b7 = b6
x:
	b8 = b7
	goto cQ
cR:
	m.StepsLeft = b - 1
	i2 = Fn5985(m, ad, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		goto cX
	}
	bc = i2
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc
	i5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	ea = i5
	goto cU
cW:
	ed = ec + 16
	if eb&8192 != 0 {
		goto cY
	}
	ee = ed
cZ:
	ef = ee
	goto w
cY:
	i7 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = i7
	goto cZ
ap:
	jj = m.G1
	if jj == 2 {
		goto c0
	}
	v = am
	eg = y
	u = C
	ca = y
	A = ax
	cb = y
	cc = K
	cX = 0
c1:
	jv = m.G1
	if jv == 2 {
		goto c2
	}
	D = y
c3:
	jC = m.G1
	jD = m.G1
	if jD != 0 {
		goto c4
	}
	ay = base.B2i32(v != A)
c5:
	if ay != 0 {
		goto c6
	}
	eh = 1
c7:
	if eh != 0 {
		goto c8
	}
c9:
	jH = m.G1
	if jH == 0 {
		goto da
	}
	ci = ay
	ae = ca
	ao = cb
	F = cX
db:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(D == 1) != 0 {
		goto dc
	}
	i = ci
dd:
	jQ = m.G1
	if jQ == 0 {
		goto de
	}
df:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(D == 2) != 0 {
		goto dg
	}
dh:
	ez = 0
	jT = m.G1
	if jT == ez {
		aB = ez
		goto c
	}
di:
	jU = m.G1
	if jU == 0 {
		goto dj
	}
	ap = ao
dk:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(D == 3) != 0 {
		goto dl
	}
	af = ae
dm:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(D == 4) != 0 {
		goto dn
	}
	N = u
do:
	j1 = m.G1
	if j1 == 0 {
		goto dp
	}
	aA = A
dq:
	j2 = m.G1
	if j2 == 0 {
		goto dr
	}
ds:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(D == 5) != 0 {
		goto dt
	}
j:
	j6 = m.G1
	if j6 == 0 {
		goto du
	}
	bg = v
dv:
	j8 = m.G1
	if j8 == 0 {
		goto dw
	}
	bh = bg
dx:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(D == 6) != 0 {
		goto dy
	}
	ck = bh
dz:
	kd = m.G1
	if kd == 0 {
		goto dA
	}
	eE = ck
	eF = N
dB:
	eG = eE
	cl = eF
dC:
	kh = m.G1
	if kh == 0 {
		goto dD
	}
	cm = eG
dE:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(D == 7) != 0 {
		goto dF
	}
dG:
	eH = 0
	kl = m.G1
	if kl == eH {
		aB = eH
		goto c
	}
	cn = cl
dH:
	km = m.G1
	if km == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	kx = m.G1
	if kx == 1 {
		j = c
		k = e
		l = h
		n = d
		o = g
		p = ax
		q = am
		r = C
		s = K
		t = 7
		goto a
	}
	aC = aB
	goto aq
c0:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 36
	jn = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(L)))
	jp = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(L)+16))
	js = *(*int32)(unsafe.Add(a, uint32(L)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(L)+24))
	m3 = *(*int64)(unsafe.Add(a, uint32(L)+28))
	ju = *(*int32)(unsafe.Add(a, uint32(L)+4))
	v = jo
	eg = jr
	u = ju
	ca = js
	A = jp
	cb = jt
	cc = jq
	cX = m3
	goto c1
b:
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = U
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 4
	kt = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(V))) = O
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(V)+28)) = W
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 36
	aB = 0
	goto c
c2:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	D = jB
	goto c3
c4:
	ay = eg
	goto c5
c6:
	eh = jC
	goto c7
c8:
	jE = m.G1
	ei = 0
	if base.B2i32(jE == ei)|base.B2i32(D == ei) != 0 {
		goto dJ
	}
dK:
	el = 0
	jG = m.G1
	if jG == el {
		aB = el
		goto c
	}
	goto c9
dJ:
	ej = 1
	ek = 0
	m.StepsLeft = b - 1
	Fn1656(m, v, ej, 16796978, ek)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == ej {
		O = v
		P = ay
		Q = u
		R = ca
		S = A
		T = cb
		W = cX
		U = ek
		goto b
	}
	goto dK
da:
	if u != 0 {
		goto dL
	}
	ew = ay
	ch = 0
dM:
	ex = ch + 53
	ci = ew
	ae = ch
	ao = ex
	F = base.I64_extend_i32_u(ex)
	goto db
dL:
	if u&3 == 0 {
		an = u
		goto d
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if jI == 0 {
		goto dN
	}
	bd = u + 1
	if bd&3 == 0 {
		an = bd
		goto d
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if jJ == 0 {
		az = bd
		goto e
	}
	be = u + 2
	if be&3 == 0 {
		an = be
		goto d
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if jK == 0 {
		az = be
		goto e
	}
	em = 3
	bf = u + em
	if bf&em == 0 {
		an = bf
		goto d
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if jL == 0 {
		az = bf
		goto e
	}
	cd = u + 4
	if cd&3 != 0 {
		az = cd
		goto e
	}
	an = cd
d:
	en = an - 5
	eo = an - 4
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = 4
	eq = en + ep
	ce = eo + ep
	er = *(*int32)(unsafe.Add(a, uint32(ce)))
	es = -2139062144
	if (16843008-er|er)&es == es {
		en = eq
		eo = ce
		goto dO
	}
	et = eq
	cf = ce
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = 1
	ev = et + eu
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if jM != 0 {
		et = ev
		cf = cf + eu
		goto dP
	}
	az = ev
e:
	cg = az - u
dQ:
	ew = cg
	ch = cg & 1073741823
	goto dM
dN:
	cg = 0
	goto dQ
dc:
	m.StepsLeft = b - 1
	jO = Fn1588(m, F)
	a = m.M
	b = m.StepsLeft
	ey = 1
	jP = m.G1
	if jP == ey {
		O = v
		P = ci
		Q = u
		R = ae
		S = A
		T = ao
		W = F
		U = ey
		goto b
	}
	i = jO
	goto dd
de:
	if i != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = 7
	goto df
dg:
	m.StepsLeft = b - 1
	Fn1651(m, v, 7)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		O = v
		P = i
		Q = u
		R = ae
		S = A
		T = ao
		W = F
		U = 2
		goto b
	}
	goto dh
dj:
	if ao != 0 {
		goto dR
	}
dS:
	cj = i + 52
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cj
	if ae != 0 {
		goto dT
	}
dU:
	ap = cj
	goto dk
dR:
	base.MemoryFill(m, i, int32(0), ao)
	goto dS
dT:
	base.MemoryCopy(m, cj, u, ae)
	goto dU
dl:
	m.StepsLeft = b - 1
	jW = Fn1657(m, v, v, u)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		O = v
		P = i
		Q = u
		R = ae
		S = A
		T = ap
		W = F
		U = 3
		goto b
	}
	af = jW
	goto dm
dn:
	m.StepsLeft = b - 1
	jZ = Fn1657(m, v, A, cc)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		O = v
		P = i
		Q = u
		R = af
		S = A
		T = ap
		W = F
		U = 4
		goto b
	}
	N = jZ
	goto do
dp:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = N
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = eA
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 1
	aA = base.B2i32(N == eA)
	goto dq
dr:
	if aA != 0 {
		goto j
	}
	if af == 0 {
		goto j
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if j3 == 0 {
		cn = N
		goto dH
	}
	goto ds
dt:
	eB = 1
	m.StepsLeft = b - 1
	Fn1656(m, v, eB, 16870881, 0)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == eB {
		O = v
		P = i
		Q = N
		R = af
		S = aA
		T = ap
		W = F
		U = 5
		goto b
	}
	goto j
du:
	j7 = *(*int32)(unsafe.Add(a, _consts[36]))
	bg = base.B2i32(j7 == 0)
	goto dv
dw:
	if bg != 0 {
		eG = bg
		cl = N
		goto dC
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[37]))
	bh = j9
	goto dx
dy:
	m.StepsLeft = b - 1
	kb = m.T0[bh].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		O = bh
		P = i
		Q = N
		R = af
		S = aA
		T = ap
		W = F
		U = 6
		goto b
	}
	ck = kb
	goto dz
dA:
	ke = 18703064
	eC = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = eC - ck
	kf = 18703100
	kg = *(*int32)(unsafe.Add(a, _consts[39]))
	eD = kg - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = eD
	eE = eD
	eF = eC
	goto dB
dD:
	ki = *(*int32)(unsafe.Add(a, _consts[40]))
	cm = ki
	goto dE
dF:
	m.StepsLeft = b - 1
	m.T0[cm].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		O = cm
		P = i
		Q = cl
		R = af
		S = aA
		T = ap
		W = F
		U = 7
		goto b
	}
	goto dG
dI:
	kn = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = kn + 1
	aB = i
	goto c
ar:
	ag = am
	goto as
at:
	if ag != 0 {
		cq = e
		bk = aC
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	aq = base.B2i32(e == 0)
	goto au
av:
	if aq != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4361(m, c, e)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		j = c
		k = e
		l = h
		n = d
		o = g
		p = aq
		q = ag
		r = C
		s = K
		t = 8
		goto a
	}
	goto f
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	bi = base.B2i32(d == 0)
	goto az
aA:
	if bi != 0 {
		bj = bi
		goto l
	}
	co = d & 3
	if co != 0 {
		bj = co
		goto l
	}
	cp = co
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4361(m, c, d)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		j = c
		k = cp
		l = h
		n = d
		o = g
		p = aq
		q = ag
		r = C
		s = K
		t = 9
		goto a
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	eI = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eI
	eU = bj
	eV = eI
	eW = g
	eX = aq
	goto aM
aG:
	kJ = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = kJ
	goto aH
aI:
	aD = 0
	kL = m.G1
	if kL == 2 {
		goto dV
	}
	as = ar
	eJ = aD
	eK = aD
dW:
	kT = m.G1
	if kT == 2 {
		goto dX
	}
	cs = aD
dY:
	k0 = m.G1
	if k0 == 0 {
		goto dZ
	}
	aE = eJ
	E = eK
	ct = aD
d0:
	k2 = m.G1
	if k2 == 0 {
		goto d1
	}
	eN = ct
	eO = aD
d2:
	k3 = m.G1
	if k3 == 0 {
		goto d3
	}
	bl = as
	bm = aE
d4:
	k4 = m.G1
	eP = 0
	if base.B2i32(k4 == eP)|base.B2i32(cs == eP) != 0 {
		goto d5
	}
d6:
	k6 = m.G1
	if k6 == 0 {
		goto d7
	}
d8:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(cs == 1) != 0 {
		goto d9
	}
ea:
	k9 = m.G1
	if k9 == 0 {
		bo = bm
		goto k
	}
	aF = bl
	bn = bm
y:
	la = m.G1
	if la == 0 {
		goto eb
	}
	eR = bn
ec:
	bo = eR
k:
	le = m.G1
	if le == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lo = m.G1
	if lo == 1 {
		j = c
		k = cq
		l = h
		n = d
		o = ar
		p = bk
		q = ag
		r = C
		s = K
		t = 10
		goto a
	}
	bp = eT
	goto aJ
dV:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 12
	kP = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	kR = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	as = kQ
	eJ = kS
	eK = kR
	goto dW
A:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = eS
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bl
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = bm
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 12
	eT = 0
	goto z
dX:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	cs = kZ
	goto dY
dZ:
	k1 = m.G0
	eL = k1 - 32
	m.G0 = eL
	aE = 7
	E = eL
	ct = base.B2i32(as == 0)
	goto d0
d1:
	if ct != 0 {
		bo = aE
		goto k
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+93)))
	eN = eM
	eO = eM - 109
	goto d2
d3:
	switch eO {
	case 0, 9:
		aF = as
		bn = aE
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto ee
	default:
	}
	if eN == 186 {
		aF = as
		bn = aE
		goto y
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 16893413
	bl = E + 16
	bm = 21
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn1577(m, 21, 16825810, bl)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		eS = 0
		goto A
	}
	goto d6
d7:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(E))) = 16870143
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn1577(m, 21, 16911088, E)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	k8 = m.G1
	if k8 == eQ {
		eS = eQ
		goto A
	}
	goto ea
eb:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+83)))
	if lb != 0 {
		bo = bn
		goto k
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	ld = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	eR = lc & ld
	goto ec
ed:
	m.G0 = E + 32
	eT = bo
	goto z
aK:
	m.StepsLeft = b - 1
	Fn1474(m, ar, bp)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		j = c
		k = bp
		l = h
		n = d
		o = ar
		p = bk
		q = ag
		r = C
		s = K
		t = 11
		goto a
	}
	goto aL
aN:
	m.G0 = ah + 16
	m.StepsLeft = b
	return c
aO:
	m.StepsLeft = b - 1
	Fn3914(m, c, 16832166)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		j = c
		k = aG
		l = aH
		n = aI
		o = aJ
		p = aK
		q = aL
		r = aM
		s = aN
		t = 12
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	lw = m.G1
	if lw == 2 {
		goto ef
	}
	by = 16838476
eg:
	lD = m.G1
	if lD == 2 {
		goto eh
	}
	cv = 0
ei:
	lK = m.G1
	eY = 0
	if base.B2i32(lK == eY)|base.B2i32(cv == eY) != 0 {
		goto ej
	}
	bz = by
ek:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(cv == 1) != 0 {
		goto el
	}
	e0 = bz
em:
	lQ = m.G1
	if lQ == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	l6 = m.G1
	if l6 == 1 {
		j = c
		k = bq
		l = br
		n = bs
		o = bt
		p = bu
		q = bv
		r = bw
		s = bx
		t = 13
		goto a
	}
	bA = e4
	goto aT
ef:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	by = lC
	goto eg
C:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = e2
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	e3 = 4
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + e3
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = e1
	lY = m.G2
	lZ = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l5 + e3
	e4 = 0
	goto B
eh:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	cv = lJ
	goto ei
ej:
	m.StepsLeft = b - 1
	lL = Fn7437(m, by)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		e1 = by
		e2 = 0
		goto C
	}
	bz = lL
	goto ek
el:
	m.StepsLeft = b - 1
	lO = Fn8326(m, bz)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	lP = m.G1
	if lP == eZ {
		e1 = bz
		e2 = eZ
		goto C
	}
	e0 = lO
	goto em
en:
	e4 = e0
	goto B
aU:
	m.StepsLeft = b - 1
	Fn3887(m, bA, 16894090, 0)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		j = bA
		k = bq
		l = br
		n = bs
		o = bt
		p = bu
		q = bv
		r = bw
		s = bx
		t = 14
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	mb = *(*int32)(unsafe.Add(a, _consts[11]))
	bB = mb
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3887(m, bB, 16872217, 0)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		j = bB
		k = cw
		l = cx
		n = cy
		o = cz
		p = cA
		q = cB
		r = cC
		s = cD
		t = 15
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	mg = *(*int32)(unsafe.Add(a, _consts[11]))
	bC = mg
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3887(m, bC, 16872182, 0)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		j = bC
		k = cE
		l = cF
		n = cG
		o = cH
		p = cI
		q = cJ
		r = cK
		s = cL
		t = 16
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	ml = m.G1
	if ml == 2 {
		goto eo
	}
	bD = 16837799
ep:
	ms = m.G1
	if ms == 2 {
		goto eq
	}
	cV = 0
er:
	mz = m.G1
	e7 = 0
	if base.B2i32(mz == e7)|base.B2i32(cV == e7) != 0 {
		goto es
	}
	bE = bD
et:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(cV == 1) != 0 {
		goto eu
	}
	e9 = bE
ev:
	mF = m.G1
	if mF == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	mQ = m.G1
	if mQ == 1 {
		j = cM
		k = cN
		l = cO
		n = cP
		o = cQ
		p = cR
		q = cS
		r = cT
		s = cU
		t = 17
		goto a
	}
	cW = fd
	goto bb
eo:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 4
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	bD = mr
	goto ep
E:
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = fb
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	fc = 4
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + fc
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = fa
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + fc
	fd = 0
	goto D
eq:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 4
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	cV = my
	goto er
es:
	m.StepsLeft = b - 1
	mA = Fn7437(m, bD)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		fa = bD
		fb = 0
		goto E
	}
	bE = mA
	goto et
eu:
	m.StepsLeft = b - 1
	mD = Fn8326(m, bE)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	mE = m.G1
	if mE == e8 {
		fa = bE
		fb = e8
		goto E
	}
	e9 = mD
	goto ev
ew:
	fd = e9
	goto D
bc:
	m.StepsLeft = b - 1
	Fn3887(m, cW, 16864016, 0)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		j = cW
		k = cN
		l = cO
		n = cP
		o = cQ
		p = cR
		q = cS
		r = cT
		s = cU
		t = 18
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1679(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ch, ci, cj, ck, cl, p, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var c, aZ, a0, a1, a2, a3, a4, a5, a6, cv, cw, cx, cy, cz, cA, cB int32
	var d, cC, cD, aA, aB, cE, cF, cG, cH, a7, cI, z, n, A, S, e int32
	var B, F, G, cJ, cK, T, cL, cM, U, cN, a8, cO, cP, aC, cQ, cR int32
	var cS, cT, cU, a9, ba, bb, cV, cW, V, cX, bc, cY, aD, cZ, aE, W int32
	var c0, bd, v, be, bf, c1, c2, c3, s, X, c4, c5, Y, c6, c7, c8 int32
	var aF, c9, da, db, dc, dd, bg, bh, bi, de, df, H, dg, dh, di, bj int32
	var bk, aG, aH, dj, bl, Z, dk, bm, I, bn, bo, dl, dm, J, K, dn int32
	var do, dp, aI, bp, bq, L, aa, dq, ab, dr, ds, ac, dt, du, ad, dv int32
	var dw, dx, aJ, dy, dz, br, dA, dB, bs, bt, bu, bv, aK, dC, dD, ae int32
	var dE, dF, bw, aL, dG, af, l, dH, bx, by, w, bz, dI, dJ, dK, t int32
	var ag, dL, dM, ah, dN, dO, dP, aM, dQ, dR, dS, dT, dU, bA, bB, bC int32
	var dV, dW, N, dX, dY, dZ, bD, aN, bE, aO, d0, ai, d1, bF, bG, O int32
	var bH, d2, bI, x, aj, d3, d4, d5, aP, ak, d6, d7, al, d8, aQ, bJ int32
	var P, bK, q, d9, am, ea, eb, an, ec, ed, ao, ee, ef, eg, aR, eh int32
	var ei, bL, ej, ek, bM, bN, bO, aS, bP, el, em, ap, en, eo, aT, bQ int32
	var ep, eq, aq, bR, bS, bT, y, er, es, et, ar, u, eu, ev, as, ew int32
	var ex, ey, aU, ez, eA, eB, eC, eD, bU, bV, bW, eE, eF, Q, eG, eH int32
	var eI, bX, bY, bZ, b0, eJ, eK, b1, b2, at, R, C, eL, eM, au, eN int32
	var eO, av, eP, eQ, eR, aV, eS, eT, eU, eV, eW, b3, b4, b5, eX, eY int32
	var aw, eZ, e0, b6, e1, aW, aX, e2, b7, b8, D, b9, e3, e4, e5, ax int32
	var E, e6, e7, ay, e8, e9, fa, aY, fb, fc, fd, fe, ff, ca, cb, cc int32
	var fg, fh, az, fi, fj, fk, fl, cd, ce, fm, fn, f, g, h, i, j int32
	var k, fo, fp, fq, fr, fs, ft, r, fu, fv, fw int32
	var cf, cg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cR, cT, da, dc, dz, dA, dR, dT, ei, ej, eA, eC, eT, eV, fc, fe
	o = 0
	ch = m.G1
	if ch == 2 {
		goto c
	}
	c = l0
	aZ = o
	a0 = o
	a1 = o
	a2 = o
	a3 = o
	a4 = o
	a5 = o
	a6 = o
d:
	cv = m.G1
	if cv == 2 {
		goto e
	}
	d = o
f:
	cC = m.G1
	if cC == 0 {
		goto g
	}
	z = aZ
	n = a0
	A = a1
	S = a2
	e = a3
	B = a4
	F = a5
	G = a6
h:
	cJ = m.G1
	if cJ == 0 {
		goto i
	}
	T = S
j:
	cL = m.G1
	if cL == 0 {
		goto k
	}
	U = T
l:
	cN = m.G1
	a8 = 0
	if base.B2i32(cN == a8)|base.B2i32(d == a8) != 0 {
		goto m
	}
	aC = U
n:
	cQ = m.G1
	if cQ == 0 {
		goto o
	}
	ba = aC
p:
	bb = ba
q:
	cV = m.G1
	if cV == 0 {
		goto r
	}
	V = bb
s:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	aD = V
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	W = A
x:
	c0 = m.G1
	if W != 0 {
		goto y
	}
	bd = 1
z:
	if bd != 0 {
		goto A
	}
	bk = z
	aG = W
	aH = aD
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	Z = bk
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	bm = Z
F:
	I = bm
	bn = aG
	bo = aH
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = m.G1
	if dl == 0 {
		goto H
	}
	J = bn
	K = bo
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	bp = I
M:
	bq = bp
	L = J
	aa = K
N:
	dq = m.G1
	if dq != 0 {
		goto O
	}
	ab = base.B2i32(F == 0)
P:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	ac = ab
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	ad = ac
T:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	aJ = ad
V:
	dy = m.G1
	if dy == 0 {
		goto W
	}
	bt = aJ
	bu = L
X:
	bv = bt
	aK = bu
Y:
	dC = m.G1
	if dC == 0 {
		goto Z
	}
	ae = bv
aa:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 6) != 0 {
		goto ab
	}
ac:
	bw = ae
	aL = aK
ad:
	dG = m.G1
	if dG == 0 {
		goto ae
	}
	af = bw
	l = aa
af:
	dH = m.G1
	if af != 0 {
		goto ag
	}
	bx = 1
ah:
	if bx != 0 {
		goto ai
	}
	aN = af
	bE = n
	aO = aL
aj:
	d0 = m.G1
	if d0 == 0 {
		goto ak
	}
	ai = bE
al:
	d1 = m.G1
	if d1 == 0 {
		goto am
	}
	bF = ai
an:
	bG = aN
	O = bF
	bH = aO
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	x = bG
	aj = bH
aq:
	d3 = m.G1
	if d3 == 0 {
		goto ar
	}
	ak = aj
as:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 9) != 0 {
		goto at
	}
au:
	al = ak
b:
	d8 = m.G1
	if d8 == 0 {
		goto av
	}
	bJ = O
aw:
	P = x
	bK = bJ
	q = al
ax:
	d9 = m.G1
	if d9 != 0 {
		goto ay
	}
	am = base.B2i32(G == 0)
az:
	ea = m.G1
	if ea == 0 {
		goto aA
	}
	an = am
aB:
	ec = m.G1
	if ec == 0 {
		goto aC
	}
	ao = an
aD:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 10) != 0 {
		goto aE
	}
	aR = ao
aF:
	eh = m.G1
	if eh == 0 {
		goto aG
	}
	bN = P
	bO = aR
aH:
	aS = bN
	bP = bO
aI:
	el = m.G1
	if el == 0 {
		goto aJ
	}
	ap = bP
aK:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
aM:
	aT = aS
	bQ = ap
aN:
	ep = m.G1
	eq = m.G1
	if eq != 0 {
		goto aO
	}
	aq = base.B2i32(e == 0)
aP:
	if aq != 0 {
		goto aQ
	}
	bR = 1
aR:
	if bR != 0 {
		goto aS
	}
	bY = aT
	bZ = aq
	b0 = e
aT:
	eJ = m.G1
	if eJ == 0 {
		goto aU
	}
	at = bY
	R = bZ
	C = b0
aV:
	eL = m.G1
	if eL == 0 {
		goto aW
	}
	au = at
aX:
	eN = m.G1
	if eN == 0 {
		goto aY
	}
	av = au
aZ:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 14) != 0 {
		goto a0
	}
	aV = av
a1:
	eS = m.G1
	if eS == 0 {
		goto a2
	}
	b4 = aV
a3:
	b5 = b4
a4:
	eX = m.G1
	if eX == 0 {
		goto a5
	}
	aw = b5
a6:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 15) != 0 {
		goto a7
	}
a8:
	b6 = aw
a9:
	e1 = m.G1
	if e1 == 0 {
		goto ba
	}
	aX = b6
bb:
	e2 = m.G1
	if aX != 0 {
		goto bc
	}
	b7 = 1
bd:
	if b7 != 0 {
		goto be
	}
bf:
	fl = m.G1
	if fl == 0 {
		goto bg
	}
bh:
	m.StepsLeft = b
	return
c:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 36
	cl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	co = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = cm
	aZ = cu
	a0 = cn
	a1 = co
	a2 = cp
	a3 = cq
	a4 = cr
	a5 = cs
	a6 = ct
	goto d
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = k
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = G
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 36
	m.StepsLeft = b
	return
e:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	d = cB
	goto f
g:
	cD = m.G0
	aA = cD - 576
	m.G0 = aA
	aB = 0
	base.MemoryFill(m, aA+8, aB, int32(568))
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cf
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cf
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aB
	cH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = cG
	n = cF
	A = a7
	S = base.B2i32(a7 == aB)
	e = cI
	B = aA
	F = cE
	G = cH
	goto h
i:
	if S != 0 {
		aD = S
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, _consts[36]))
	T = base.B2i32(cK == 0)
	goto j
k:
	if T != 0 {
		bb = T
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, _consts[37]))
	U = cM
	goto l
m:
	m.StepsLeft = b - 1
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = z
		g = n
		h = A
		i = U
		j = e
		k = 0
		goto a
	}
	aC = cO
	goto n
o:
	cR = 18703064
	cS = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = cS - aC
	cT = 18703100
	cU = *(*int32)(unsafe.Add(a, _consts[39]))
	a9 = cU - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = a9
	ba = a9
	goto p
r:
	cW = *(*int32)(unsafe.Add(a, _consts[40]))
	V = cW
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cY = m.G1
	if cY == bc {
		f = z
		g = n
		h = A
		i = V
		j = e
		k = bc
		goto a
	}
	goto u
w:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aE
	W = base.B2i32(z == aE)
	goto x
y:
	bd = c0
	goto z
A:
	v = z
	be = W
	bf = aD
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if c1 == 0 {
		goto bj
	}
	s = be
	X = bf
bk:
	c4 = m.G1
	if c4 == 0 {
		goto bl
	}
	Y = X
bm:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(d == 2) != 0 {
		goto bn
	}
	aF = Y
bo:
	c9 = m.G1
	if c9 == 0 {
		goto bp
	}
	bh = aF
bq:
	bi = bh
br:
	de = m.G1
	if de == 0 {
		goto bs
	}
	H = bi
bt:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 3) != 0 {
		goto bu
	}
bv:
	di = m.G1
	if di == 0 {
		goto bw
	}
	bj = v
bx:
	bk = bj
	aG = s
	aH = H
	goto B
bj:
	c2 = *(*int32)(unsafe.Add(a, _consts[36]))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	s = c3
	X = base.B2i32(c2 == 0)
	goto bk
bl:
	if X != 0 {
		bi = X
		goto br
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[37]))
	Y = c5
	goto bm
bn:
	m.StepsLeft = b - 1
	c7 = m.T0[Y].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		f = v
		g = n
		h = s
		i = Y
		j = e
		k = 2
		goto a
	}
	aF = c7
	goto bo
bp:
	da = 18703064
	db = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = db - aF
	dc = 18703100
	dd = *(*int32)(unsafe.Add(a, _consts[39]))
	bg = dd - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bg
	bh = bg
	goto bq
bs:
	df = *(*int32)(unsafe.Add(a, _consts[40]))
	H = df
	goto bt
bu:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		f = v
		g = n
		h = s
		i = H
		j = e
		k = 3
		goto a
	}
	goto bv
bw:
	if s != 0 {
		v = s
		be = s
		bf = H
		goto bi
	}
	bj = s
	goto bx
C:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	Z = base.B2i32(n == bl)
	goto D
E:
	if Z != 0 {
		bq = Z
		L = aG
		aa = aH
		goto N
	}
	bm = n
	goto F
H:
	dm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = B + 8
	K = dm
	goto I
J:
	m.StepsLeft = b - 1
	Fn1578(m, J, K)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		f = I
		g = n
		h = J
		i = K
		j = e
		k = 4
		goto a
	}
	goto K
L:
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	if aI != 0 {
		I = aI
		bn = J
		bo = K
		goto G
	}
	bp = aI
	goto M
O:
	ab = bq
	goto P
Q:
	if ab != 0 {
		bw = ab
		aL = L
		goto ad
	}
	ds = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = base.B2i32(ds == 0)
	goto R
S:
	if ac != 0 {
		bv = ac
		aK = L
		goto Y
	}
	du = *(*int32)(unsafe.Add(a, _consts[37]))
	ad = du
	goto T
U:
	m.StepsLeft = b - 1
	dw = m.T0[ad].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		f = ad
		g = n
		h = L
		i = aa
		j = e
		k = 5
		goto a
	}
	aJ = dw
	goto V
W:
	dz = 18703064
	br = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = br - aJ
	dA = 18703100
	dB = *(*int32)(unsafe.Add(a, _consts[39]))
	bs = dB - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bs
	bt = bs
	bu = br
	goto X
Z:
	dD = *(*int32)(unsafe.Add(a, _consts[40]))
	ae = dD
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = ae
		g = n
		h = aK
		i = aa
		j = e
		k = 6
		goto a
	}
	goto ac
ae:
	af = base.B2i32(n == 0)
	l = c + 8
	goto af
ag:
	bx = dH
	goto ah
ai:
	by = af
	w = n
	bz = aL
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto bz
	}
	t = by
	ag = bz
bA:
	dL = m.G1
	if dL == 0 {
		goto bB
	}
	ah = ag
bC:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 7) != 0 {
		goto bD
	}
	aM = ah
bE:
	dQ = m.G1
	if dQ == 0 {
		goto bF
	}
	bB = aM
bG:
	bC = bB
bH:
	dV = m.G1
	if dV == 0 {
		goto bI
	}
	N = bC
bJ:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(d == 8) != 0 {
		goto bK
	}
bL:
	dZ = m.G1
	if dZ == 0 {
		goto bM
	}
	bD = w
bN:
	aN = t
	bE = bD
	aO = N
	goto aj
bz:
	dJ = *(*int32)(unsafe.Add(a, _consts[36]))
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	t = dK
	ag = base.B2i32(dJ == 0)
	goto bA
bB:
	if ag != 0 {
		bC = ag
		goto bH
	}
	dM = *(*int32)(unsafe.Add(a, _consts[37]))
	ah = dM
	goto bC
bD:
	m.StepsLeft = b - 1
	dO = m.T0[ah].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = t
		g = w
		h = ah
		i = l
		j = e
		k = 7
		goto a
	}
	aM = dO
	goto bE
bF:
	dR = 18703064
	dS = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = dS - aM
	dT = 18703100
	dU = *(*int32)(unsafe.Add(a, _consts[39]))
	bA = dU - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bA
	bB = bA
	goto bG
bI:
	dW = *(*int32)(unsafe.Add(a, _consts[40]))
	N = dW
	goto bJ
bK:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = t
		g = w
		h = N
		i = l
		j = e
		k = 8
		goto a
	}
	goto bL
bM:
	if t != 0 {
		by = t
		w = t
		bz = N
		goto by
	}
	bD = t
	goto bN
ak:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(l))) = cg
	ai = base.B2i32(e == 0)
	goto al
am:
	if ai != 0 {
		P = aN
		bK = ai
		q = aO
		goto ax
	}
	bF = e
	goto an
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	x = bI
	aj = base.B2i32(bI == 0)
	goto aq
ar:
	if aj != 0 {
		al = aj
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+560))
	if d4 == 0 {
		goto bO
	}
bP:
	ak = B + 8
	goto as
bO:
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	aP = d5 - 1
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aP
	if aP != 0 {
		al = aP
		goto b
	}
	goto bP
at:
	m.StepsLeft = b - 1
	Fn1579(m, ak, x)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		f = x
		g = O
		h = ak
		i = l
		j = e
		k = 9
		goto a
	}
	goto au
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aQ != 0 {
		bG = x
		O = aQ
		bH = al
		goto ao
	}
	bJ = aQ
	goto aw
ay:
	am = bK
	goto az
aA:
	if am != 0 {
		aT = P
		bQ = am
		goto aN
	}
	eb = *(*int32)(unsafe.Add(a, _consts[36]))
	an = base.B2i32(eb == 0)
	goto aB
aC:
	if an != 0 {
		aS = P
		bP = an
		goto aI
	}
	ed = *(*int32)(unsafe.Add(a, _consts[37]))
	ao = ed
	goto aD
aE:
	m.StepsLeft = b - 1
	ef = m.T0[ao].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = P
		g = ao
		h = q
		i = l
		j = e
		k = 10
		goto a
	}
	aR = ef
	goto aF
aG:
	ei = 18703064
	bL = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = bL - aR
	ej = 18703100
	ek = *(*int32)(unsafe.Add(a, _consts[39]))
	bM = ek - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bM
	bN = bL
	bO = bM
	goto aH
aJ:
	em = *(*int32)(unsafe.Add(a, _consts[40]))
	ap = em
	goto aK
aL:
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = aS
		g = ap
		h = q
		i = l
		j = e
		k = 11
		goto a
	}
	goto aM
aO:
	aq = bQ
	goto aP
aQ:
	bR = ep
	goto aR
aS:
	bS = aT
	bT = aq
	y = e
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = m.G1
	if er == 0 {
		goto bR
	}
	ar = bS
	u = bT
bS:
	eu = m.G1
	if eu == 0 {
		goto bT
	}
	as = ar
bU:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 12) != 0 {
		goto bV
	}
	aU = as
bW:
	ez = m.G1
	if ez == 0 {
		goto bX
	}
	bV = aU
bY:
	bW = bV
bZ:
	eE = m.G1
	if eE == 0 {
		goto b0
	}
	Q = bW
b1:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 13) != 0 {
		goto b2
	}
b3:
	eI = m.G1
	if eI == 0 {
		goto b4
	}
	bX = y
b5:
	bY = Q
	bZ = u
	b0 = bX
	goto aT
bR:
	es = *(*int32)(unsafe.Add(a, uint32(y)))
	et = *(*int32)(unsafe.Add(a, _consts[36]))
	ar = base.B2i32(et == 0)
	u = es
	goto bS
bT:
	if ar != 0 {
		bW = ar
		goto bZ
	}
	ev = *(*int32)(unsafe.Add(a, _consts[37]))
	as = ev
	goto bU
bV:
	m.StepsLeft = b - 1
	ex = m.T0[as].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = as
		g = u
		h = q
		i = l
		j = y
		k = 12
		goto a
	}
	aU = ex
	goto bW
bX:
	eA = 18703064
	eB = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = eB - aU
	eC = 18703100
	eD = *(*int32)(unsafe.Add(a, _consts[39]))
	bU = eD - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bU
	bV = bU
	goto bY
b0:
	eF = *(*int32)(unsafe.Add(a, _consts[40]))
	Q = eF
	goto b1
b2:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = Q
		g = u
		h = q
		i = l
		j = y
		k = 13
		goto a
	}
	goto b3
b4:
	if u != 0 {
		bS = Q
		bT = u
		y = u
		goto bQ
	}
	bX = u
	goto b5
aU:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	at = base.B2i32(b2 == b1)
	R = eK
	C = b2
	goto aV
aW:
	if at != 0 {
		b6 = at
		goto a9
	}
	eM = *(*int32)(unsafe.Add(a, _consts[36]))
	au = base.B2i32(eM == 0)
	goto aX
aY:
	if au != 0 {
		b5 = au
		goto a4
	}
	eO = *(*int32)(unsafe.Add(a, _consts[37]))
	av = eO
	goto aZ
a0:
	m.StepsLeft = b - 1
	eQ = m.T0[av].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = av
		g = R
		h = q
		i = l
		j = C
		k = 14
		goto a
	}
	aV = eQ
	goto a1
a2:
	eT = 18703064
	eU = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = eU - aV
	eV = 18703100
	eW = *(*int32)(unsafe.Add(a, _consts[39]))
	b3 = eW - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = b3
	b4 = b3
	goto a3
a5:
	eY = *(*int32)(unsafe.Add(a, _consts[40]))
	aw = eY
	goto a6
a7:
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		f = aw
		g = R
		h = q
		i = l
		j = C
		k = 15
		goto a
	}
	goto a8
ba:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aW
	aX = base.B2i32(R == aW)
	goto bb
bc:
	b7 = e2
	goto bd
be:
	b8 = aX
	D = R
	b9 = C
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = m.G1
	if e3 == 0 {
		goto b7
	}
	ax = b8
	E = b9
b8:
	e6 = m.G1
	if e6 == 0 {
		goto b9
	}
	ay = ax
ca:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 16) != 0 {
		goto cb
	}
	aY = ay
cc:
	fb = m.G1
	if fb == 0 {
		goto cd
	}
	cb = aY
ce:
	cc = cb
cf:
	fg = m.G1
	if fg == 0 {
		goto cg
	}
	az = cc
ch:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 17) != 0 {
		goto ci
	}
cj:
	fk = m.G1
	if fk == 0 {
		goto ck
	}
cl:
	goto bf
b7:
	e4 = *(*int32)(unsafe.Add(a, uint32(D)))
	e5 = *(*int32)(unsafe.Add(a, _consts[36]))
	ax = base.B2i32(e5 == 0)
	E = e4
	goto b8
b9:
	if ax != 0 {
		cc = ax
		goto cf
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[37]))
	ay = e7
	goto ca
cb:
	m.StepsLeft = b - 1
	e9 = m.T0[ay].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		f = ay
		g = D
		h = q
		i = l
		j = E
		k = 16
		goto a
	}
	aY = e9
	goto cc
cd:
	fc = 18703064
	fd = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = fd - aY
	fe = 18703100
	ff = *(*int32)(unsafe.Add(a, _consts[39]))
	ca = ff - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = ca
	cb = ca
	goto ce
cg:
	fh = *(*int32)(unsafe.Add(a, _consts[40]))
	az = fh
	goto ch
ci:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		f = az
		g = D
		h = q
		i = l
		j = E
		k = 17
		goto a
	}
	goto cj
ck:
	if E != 0 {
		b8 = az
		D = E
		b9 = E
		goto b6
	}
	goto cl
bg:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cd
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c)+78)))
	if ce&1 != 0 {
		goto cm
	}
cn:
	fn = ce & 65526
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(fn)
	m.G0 = B + 576
	goto bh
cm:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fm + 1
	goto cn
}
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cr, i, Q, d, ai, aj, aW, cs, ak, R, aX, ct, y, C, aY, aZ int32
	var cu, a0, a1, al, cv, cw, cx, a2, a3, a4, p, cy, a5, cz, a6, cA int32
	var a7, cB, cC, cD, cE, am, an, D, cF, ao, cG, ap, aq, a8, q, cH int32
	var k, S, e, E, n, f, a9, T, ba, bb, ar, bc, cI, as, at, cJ int32
	var bd, z, F, be, bf, cK, bg, bh, au, cL, cM, cN, bi, bj, bk, r int32
	var cO, bl, cP, bm, cQ, bn, cR, cS, cT, cU, av, aw, G, cV, ax, cW int32
	var ay, az, bo, s, cX, bp, bq, H, br, aA, cY, bs, cZ, j, aB, I int32
	var c0, l, c1, J, c2, bt, bu, c3, U, aC, c4, bv, bw, bx, by, aD int32
	var bz, aE, aF, aG, V, bA, c5, bB, bC, bD, W, X, c6, c7, c8, c9 int32
	var da, db, dc, dd, Y, de, df, t, bE, aH, bF, dg, o, bG, K, aI int32
	var dh, A, aJ, bH, di, u, v, bI, Z, h, aa, bJ, ab, bK, dj, bL int32
	var bM, aK, dk, bN, L, ac, bO, bP, bQ, bR, bS, dl, aL, bT, aM, dm int32
	var ad, dn, do, bU, bV, bW, dp, N, bX, ae, dq, bY, bZ, b0, af, b1 int32
	var dr, b2, g, ag, b3, b4, aN, b5, ds, aO, aP, dt, b6, B, O, b7 int32
	var b8, du, b9, ca, aQ, dv, dw, dx, cb, cc, cd, w, dy, ce, dz, cf int32
	var dA, cg, dB, dC, dD, dE, aR, aS, P, dF, aT, dG, aU, aV, ch, x int32
	var dH, ci, cj, ah, ck, b int32
	var cl, cm, cn, co, cp, cq int64
	_ = cZ
	cr = m.G0
	i = cr - 16
	m.G0 = i
	if 1001 <= uint32(l3) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) <= uint32(l1) {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+l1))))
	aj = int32(uint32(ai) >> 4)
	if 192 <= uint32(ai) {
		goto C
	}
	ak = aj
	R = 1
D:
	aX = ak & 255
	cl = base.I64_extend_i32_u(R) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(ak)&255)
	if uint64(cl) <= uint64(base.I64_extend_i32_u(Q)) {
		k = aX
		S = R
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(Q-ct)) < uint64(cl) {
		goto g
	}
	k = aX
	S = R
o:
	e = l1 + S
	if l2 != e+k {
		goto E
	}
	E = 0
	n = ai & 15
	switch n {
	case 0, 1, 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5, 6:
		goto I
	case 7:
		goto J
	case 8, 9:
		goto K
	case 10:
		b = E
		goto a
	case 11:
		goto L
	case 12:
		goto M
	default:
	}
	b = l1 + 1
a:
	m.G0 = i + 16
	m.StepsLeft = c
	return b
B:
	b = l1 + 1
	goto a
N:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = cH
	S = q
	goto o
g:
	b = l1 + 1
	goto a
O:
	y = i + 12
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aj - 13 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	a2 = l1 + 8
	if uint32(C) <= uint32(a2) {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = a4 + l1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if cy != 0 {
		goto S
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if cz != 0 {
		goto T
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if cA != 0 {
		goto U
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	if cB != 0 {
		ap = 0
		aq = 0
		goto p
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	am = cC<<16 | cD<<24 | cE<<8
	an = a2 + a4
	D = 9
q:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = am | cF
	cm = base.I64_extend_i32_u(D) + (base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(l1))
	if uint64(cm) <= uint64(base.I64_extend_i32_u(C)) {
		ap = D
		aq = ao
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(C-cG)) < uint64(cm) {
		goto k
	}
	ap = D
	aq = ao
p:
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	q = ap
c:
	if q != 0 {
		goto N
	}
	goto g
C:
	if aj != 12 {
		goto O
	}
	aW = l1 + 1
	if uint32(Q) <= uint32(aW) {
		goto g
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aW+d))))
	ak = cs
	R = 2
	goto D
k:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	q = a8
	goto c
Q:
	a0 = l1 + 4
	if uint32(C) <= uint32(a0) {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = a1 + l1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	am = cv<<16 | cw<<24 | cx<<8
	an = a0 + a1
	D = 5
	goto q
P:
	aY = l1 + 2
	if uint32(C) <= uint32(aY) {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aZ+1))))
	am = cu << 8
	an = aZ + aY
	D = 3
	goto q
R:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	q = a3
	goto c
S:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	q = a5
	goto c
T:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	q = a6
	goto c
U:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	q = a7
	goto c
E:
	b = l1 + 1
	goto a
L:
	if uint32(l2) <= uint32(e) {
		b = E
		goto a
	}
	g = e
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) <= uint32(g) {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+g))))
	aN = int32(uint32(b4) >> 4)
	if 192 <= uint32(b4) {
		goto W
	}
	aO = aN
	aP = 1
X:
	cp = base.I64_extend_i32_u(aP) + (base.I64_extend_i32_u(g) + base.I64_extend_i32_u(aO)&255)
	if uint64(base.I64_extend_i32_u(ag)) < uint64(cp) {
		goto Y
	}
Z:
	b6 = aO & 255
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b6
	ci = b6
	cj = aP
aa:
	ah = cj + g + ci
	if uint32(l2) < uint32(ah) {
		goto ab
	}
	m.StepsLeft = c - 1
	ck = Fn2114(m, l0, g, ah, l3+1)
	a = m.M
	c = m.StepsLeft
	if ck != 0 {
		b = ck
		goto a
	}
	if uint32(ah) < uint32(l2) {
		g = ah
		goto V
	}
	b = 0
	goto a
J:
	if uint32(l2) <= uint32(e) {
		b = E
		goto a
	}
	af = e
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(af+d))))
	if b1 != 39 {
		goto ad
	}
ae:
	b2 = af + 1
	if l2 != b2 {
		af = b2
		goto ac
	}
	b = E
	goto a
F:
	bZ = 1
	if k+S != bZ {
		goto af
	}
	b0 = 0
ag:
	b = b0
	goto a
G:
	if k == 0 {
		goto ah
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if bV == 45 {
		goto ai
	}
	N = e
	bX = bV
aj:
	if base.B2i32(bX&255 == 48)&base.B2i32(uint32(N) < uint32(l2-1)) == 0 {
		goto ak
	}
	b = N + 1
	goto a
H:
	if uint32(k) <= 2 {
		goto al
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if bR == 45 {
		goto am
	}
	aL = e
	bT = bR
an:
	if bT&255 != 48 {
		goto ao
	}
	aM = aL + 2
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aL+d+1))))
	if dm|32 != 120 {
		b = aM
		goto a
	}
	if uint32(l2) <= uint32(aM) {
		goto ap
	}
	ad = aM
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ad+d))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[41]))))
	if do&8 == 0 {
		goto ar
	}
	bU = ad + 1
	if uint32(bU) < uint32(l2) {
		ad = bU
		goto aq
	}
	b = 0
	goto a
I:
	if uint32(k) <= 1 {
		goto as
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if aH == 45 {
		goto at
	}
	o = e
	bG = aH
au:
	K = 0
	switch bG&255 - 46 {
	case 0:
		goto av
	default:
		u = o
		v = K
	case 2:
		goto aw
	}
d:
	if uint32(u) < uint32(l2) {
		goto ax
	}
	bP = v
ay:
	if bP&255 != 0 {
		goto az
	}
	bQ = l1 + 1
aA:
	b = bQ
	goto a
K:
	if uint32(l2) <= uint32(e) {
		b = E
		goto a
	}
	cZ = base.B2i32(n != 8)
	j = e
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = j + d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if I == 39 {
		goto aC
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[42]))))
	if c0 != 0 {
		goto aD
	}
	if I == 34 {
		goto aE
	}
	if uint32(I) <= 31 {
		goto aF
	}
	l = j + 1
	if I != 92 {
		b = l
		goto a
	}
	if uint32(l2) <= uint32(l) {
		b = l
		goto a
	}
	c1 = 16787683
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if c2 == J&255 {
		goto aG
	}
	bt = 8
	bu = 16787684
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if c3 == J&255 {
		bz = bu
		aE = bt
		goto aH
	}
	U = bu
	aC = bt
aI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	bv = c4 ^ J&255*16843009
	bw = -2139062144
	if (16843008-bv|bv)&bw != bw {
		aF = U
		aG = aC
		goto r
	}
	bx = 4
	by = U + bx
	aD = aC - bx
	if 3 < uint32(aD) {
		U = by
		aC = aD
		goto aI
	}
	bz = by
	aE = aD
aH:
	if aE == 0 {
		goto aJ
	}
	aF = bz
	aG = aE
r:
	V = aF
	bA = aG
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if J&255 == c5 {
		goto aL
	}
	bB = 1
	bC = bA - bB
	if bC != 0 {
		V = V + bB
		bA = bC
		goto aK
	}
aJ:
	bD = 0
aM:
	if bD != 0 {
		t = l
		goto b
	}
	if J == 117 {
		goto aN
	}
	if n != 9 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = c - 1
	de = Fn2124(m, aB, l2-j, i+8)
	a = m.M
	c = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if df == 629145 {
		b = l
		goto a
	}
	t = de + j - 1
b:
	bE = t + 1
	if uint32(bE) < uint32(l2) {
		j = bE
		goto aB
	}
	b = 0
	goto a
i:
	b = f + 1
	goto a
M:
	if uint32(l2) <= uint32(e) {
		goto s
	}
	f = e
	a9 = -1
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(T) <= uint32(f) {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+f))))
	ar = int32(uint32(bb) >> 4)
	if 192 <= uint32(bb) {
		goto aP
	}
	as = ar
	at = 1
aQ:
	cn = base.I64_extend_i32_u(at) + (base.I64_extend_i32_u(f) + base.I64_extend_i32_u(as)&255)
	if uint64(base.I64_extend_i32_u(T)) < uint64(cn) {
		goto aR
	}
aS:
	bd = as & 255
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bd
	bp = bd
	bq = at
aT:
	H = bq + f + bp
	if uint32(l2) < uint32(H) {
		goto aU
	}
	br = 1
	aA = a9 + br
	if aA&br != 0 {
		goto t
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	if 4294967291 < uint32(cY&15-11) {
		goto t
	}
	b = f + 1
	goto a
s:
	b = 0
	goto a
aV:
	if aA&1 != 0 {
		goto s
	}
	b = H + 1
	goto a
aW:
	z = i + 12
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ar - 13 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	bi = f + 8
	if uint32(F) <= uint32(bi) {
		goto aZ
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = bk + f
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if cO != 0 {
		goto a0
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if cP != 0 {
		goto a1
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	if cQ != 0 {
		goto a2
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	if cR != 0 {
		ay = 0
		az = 0
		goto u
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(r+7))))
	av = cS<<16 | cT<<24 | cU<<8
	aw = bi + bk
	G = 9
v:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ax = av | cV
	co = base.I64_extend_i32_u(G) + (base.I64_extend_i32_u(ax) + base.I64_extend_i32_u(f))
	if uint64(co) <= uint64(base.I64_extend_i32_u(F)) {
		ay = G
		az = ax
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(F-cW)) < uint64(co) {
		goto l
	}
	ay = G
	az = ax
u:
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	s = ay
e:
	if s == 0 {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = cX
	bq = s
	goto aT
aP:
	if ar != 12 {
		goto aW
	}
	bc = f + 1
	if uint32(T) <= uint32(bc) {
		goto i
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bc+ba))))
	as = cI
	at = 2
	goto aQ
aR:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(T-cJ)) < uint64(cn) {
		goto i
	}
	goto aS
l:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	s = bo
	goto e
aY:
	bg = f + 4
	if uint32(F) <= uint32(bg) {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = bh + f
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(au+1))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(au+3))))
	av = cL<<16 | cM<<24 | cN<<8
	aw = bg + bh
	G = 5
	goto v
aX:
	be = f + 2
	if uint32(F) <= uint32(be) {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(f+bf+1))))
	av = cK << 8
	aw = bf + be
	G = 3
	goto v
aZ:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	s = bj
	goto e
a0:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	s = bl
	goto e
a1:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	s = bm
	goto e
a2:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	s = bn
	goto e
aU:
	b = f + 1
	goto a
t:
	m.StepsLeft = c - 1
	bs = Fn2114(m, l0, f, H, l3+1)
	a = m.M
	c = m.StepsLeft
	if bs != 0 {
		b = bs
		goto a
	}
	if uint32(H) < uint32(l2) {
		f = H
		a9 = aA
		goto aO
	}
	goto aV
aC:
	t = j
	goto b
aD:
	t = j
	goto b
aE:
	if n == 8 {
		b = j + 1
		goto a
	}
	t = j
	goto b
aF:
	if n == 8 {
		b = j + 1
		goto a
	}
	t = j
	goto b
aG:
	aF = c1
	aG = 9
	goto r
aL:
	bD = V
	goto aM
aN:
	if uint32(l2) <= uint32(j+5) {
		b = l
		goto a
	}
	W = 0
	X = aB + 2
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[41]))))
	if c7&8 == W {
		Y = W
		goto m
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[41]))))
	if c9&8 == 0 {
		Y = W
		goto m
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[41]))))
	if db&8 == 0 {
		Y = W
		goto m
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[41]))))
	Y = int32(uint32(dd)>>3) & 1
m:
	if Y != 0 {
		t = l
		goto b
	}
	b = l
	goto a
as:
	b = l1 + 1
	goto a
a3:
	b = l1 + 1
	goto a
at:
	if k == 2 {
		goto a3
	}
	bF = e + 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d+bF))))
	o = bF
	bG = dg
	goto au
aw:
	if n == 5 {
		goto a4
	}
	bH = o + 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d+bH))))
	if 245 < uint32((di-58)&255) {
		b = bH
		goto a
	}
	u = o
	v = K
	goto d
av:
	aI = o + 1
	if n == 5 {
		b = aI
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aI+d))))
	if uint32((dh-58)&255) < 246 {
		b = aI
		goto a
	}
	u = o + 2
	v = 1
	goto d
a4:
	A = o + 1
	if uint32(l2) < uint32(o+3) {
		b = A
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+d))))
	if aJ == 46 {
		goto a5
	}
	if aJ == 69 {
		goto a6
	}
	if aJ == 101 {
		u = A
		v = K
		goto d
	}
	b = A
	goto a
a5:
	u = A
	v = K
	goto d
a6:
	u = A
	v = K
	goto d
ax:
	bI = 1
	Z = l2 - bI
	h = u
	aa = v
a7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bJ = h + d
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if 245 < uint32((ab-58)&255) {
		bN = aa
		goto w
	}
	if ab == 101 {
		goto x
	}
	if ab == 69 {
		goto x
	}
	if ab != 46 {
		goto a8
	}
	if aa&255 != 0 {
		goto a9
	}
	bK = 1
	if n != 5 {
		bN = bK
		goto w
	}
	if h == Z {
		goto ba
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+1))))
	if 245 < uint32((dj-58)&255) {
		L = bK
		ac = h
		goto j
	}
	bL = h
bb:
	b = bL + 1
	goto a
bc:
	bP = L
	goto ay
j:
	bO = ac + 1
	if uint32(bO) < uint32(l2) {
		h = bO
		aa = L
		goto a7
	}
	goto bc
w:
	L = bN
	ac = h
	goto j
a8:
	b = h + 1
	goto a
x:
	if aa&255 == 2 {
		goto y
	}
	if h == e {
		goto y
	}
	if base.B2i32(aH != 45)|base.B2i32(h != e+bI) != 0 {
		goto bd
	}
y:
	b = h + 1
	goto a
a9:
	b = h + 1
	goto a
ba:
	bL = Z
	goto bb
bd:
	if h == Z {
		goto be
	}
	bM = 2
	aK = h + 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d+aK))))
	switch dk - 43 {
	case 0, 2:
		goto bf
	default:
		L = bM
		ac = h
		goto j
	}
be:
	b = l2
	goto a
bf:
	if Z != aK {
		L = bM
		ac = aK
		goto j
	}
	b = h + 2
	goto a
az:
	bQ = 0
	goto aA
al:
	b = l1 + 1
	goto a
am:
	if k != 3 {
		bS = e + 1
		dl = int32(*(*uint8)(unsafe.Add(a, uint32(d+bS))))
		aL = bS
		bT = dl
		goto an
	}
	b = l1 + 1
	goto a
ao:
	b = l1 + 1
	goto a
ap:
	b = 0
	goto a
ar:
	b = ad + 1
	goto a
ah:
	b = l1 + 1
	goto a
bg:
	b = l1 + 1
	goto a
bh:
	ae = N
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ae+d))))
	if uint32((dq-58)&255) < 246 {
		goto bj
	}
	bY = ae + 1
	if uint32(bY) < uint32(l2) {
		ae = bY
		goto bi
	}
	b = 0
	goto a
ai:
	if k == 1 {
		goto bg
	}
	bW = e + 1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d+bW))))
	N = bW
	bX = dp
	goto aj
ak:
	if uint32(N) < uint32(l2) {
		goto bh
	}
	b = 0
	goto a
bj:
	b = ae + 1
	goto a
af:
	b0 = l1 + bZ
	goto ag
bk:
	b = af + 1
	goto a
ad:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[42]))))
	if dr == 0 {
		goto bk
	}
	goto ae
h:
	b = g + 1
	goto a
bl:
	B = i + 12
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aN - 13 {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
	}
	cb = g + 8
	if uint32(O) <= uint32(cb) {
		goto bo
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = cd + g
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if dy != 0 {
		goto bp
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if dz != 0 {
		goto bq
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	if dA != 0 {
		goto br
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if dB != 0 {
		aU = 0
		aV = 0
		goto z
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(w+6))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	aR = dC<<16 | dD<<24 | dE<<8
	aS = cb + cd
	P = 9
A:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = aR | dF
	cq = base.I64_extend_i32_u(P) + (base.I64_extend_i32_u(aT) + base.I64_extend_i32_u(g))
	if uint64(cq) <= uint64(base.I64_extend_i32_u(O)) {
		aU = P
		aV = aT
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(O-dG)) < uint64(cq) {
		goto n
	}
	aU = P
	aV = aT
z:
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	x = aU
f:
	if x == 0 {
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ci = dH
	cj = x
	goto aa
W:
	if aN != 12 {
		goto bl
	}
	b5 = g + 1
	if uint32(ag) <= uint32(b5) {
		goto h
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b5+b3))))
	aO = ds
	aP = 2
	goto X
Y:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(ag-dt)) < uint64(cp) {
		goto h
	}
	goto Z
n:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = ch
	x = ch
	goto f
bn:
	b9 = g + 4
	if uint32(O) <= uint32(b9) {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = ca + g
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+2))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+1))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+3))))
	aR = dv<<16 | dw<<24 | dx<<8
	aS = b9 + ca
	P = 5
	goto A
bm:
	b7 = g + 2
	if uint32(O) <= uint32(b7) {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g+b8+1))))
	aR = du << 8
	aS = b8 + b7
	P = 3
	goto A
bo:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	x = cc
	goto f
bp:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	x = ce
	goto f
bq:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	x = cf
	goto f
br:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = cg
	x = cg
	goto f
ab:
	b = g + 1
	goto a
}
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, do, dp, dq, dr, ds, n, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, I, g, af, d, ag, bP, bQ, ah, ai, bR, dD, dE, dF, dG, dH int32
	var dI, dJ, j, dK, bS, bT, dL, bU, c, J, dM, bV, bW, aP, bX, bY int32
	var bZ, aj, b0, dN, dO, b1, b2, aQ, b3, aR, dP, b4, b5, D, b6, dQ int32
	var dR, aS, K, aT, b7, dS, dT, b8, b9, ca, aU, ak, L, al, cb, dU int32
	var aV, aW, aX, am, dV, aY, cc, cd, ce, cf, aZ, a0, a1, a2, dW, an int32
	var N, ao, h, i, dX, dY, dZ, ap, d0, aq, d1, cg, ar, d2, a3, E int32
	var ch, ci, cj, ck, a4, cl, cm, cn, a5, co, cp, d3, O, a6, cq, a7 int32
	var F, d4, cr, d5, d6, e, d7, d8, d9, ea, as, y, eb, cs, ec, ed int32
	var ee, ef, ct, eg, cu, eh, P, ei, cv, ej, ek, el, em, en, at, eo int32
	var ep, au, eq, er, es, a8, et, eu, ev, ew, ex, cw, cx, cy, a9, ey int32
	var ez, av, eA, eB, Q, B, A, eC, eD, R, eE, cz, eF, eG, eH, f int32
	var eI, S, eJ, eK, eL, cA, eM, eN, cB, eO, cC, cD, ba, T, eP, cE int32
	var eQ, eR, bb, bc, eS, eT, eU, cF, cG, C, eV, eW, eX, eY, eZ, aw int32
	var ax, ay, e0, e1, U, V, W, X, e2, e3, cH, bd, be, bf, bg, e4 int32
	var cI, cJ, cK, cL, bh, cM, cN, e5, cO, cP, bi, cQ, cR, cS, cT, bj int32
	var bk, cU, e6, e7, cV, cW, bl, cX, cY, cZ, c0, c1, G, e8, e9, bm int32
	var Y, bn, c2, fa, fb, c3, bo, c4, az, aA, Z, aa, fc, c5, bp, bq int32
	var br, bs, bt, fd, fe, c6, bu, aB, aC, bv, k, ff, fg, aD, c7, c8 int32
	var c9, bw, da, db, bx, dc, dd, de, by, fh, aE, fi, fj, df, dg, bz int32
	var dh, bA, bB, di, dj, H, fk, fl, bC, ab, bD, dk, fm, fn, dl, bE int32
	var bF, bG, bH, bI, bJ, fo, dm, fp, bK, bL, bM, ac, fq, bN, aF, ad int32
	var aG, aH, aI, aJ, fr, fs, ft, fu, dn, aK, fv, o, p, q, r, s int32
	var t, u, fw, fx, fy, fz, fA, fB, v, fC, fD, fE int32
	var fF, aL, l, w, ae, aM, bO, aN, fG, fH, aO, x int64
	_, _ = eu, ew
	z = 0
	do = m.G1
	if do == 2 {
		goto p
	}
	I = l0
	g = l1
	af = l2
	d = l3
	ag = z
	bP = z
	bQ = z
	ah = z
	ai = z
	bR = z
	aL = 0
q:
	dD = m.G1
	if dD == 2 {
		goto r
	}
	j = z
s:
	dK = m.G1
	if dK == 0 {
		goto t
	}
	bU = bP
	c = bQ
	J = bR
u:
	dM = m.G1
	if dM == 0 {
		goto v
	}
	an = af
	N = ag
	ao = bU
	h = ah
	i = ai
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	a7 = an
	F = ao
	l = aL
y:
	d4 = m.G1
	cr = 0
	if base.B2i32(d4 == cr)|base.B2i32(j == cr) != 0 {
		goto z
	}
	e = N
A:
	d7 = m.G1
	if d7 == 0 {
		goto B
	}
	as = a7
	y = F
C:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
E:
	ed = m.G1
	if ed == 0 {
		goto F
	}
	P = as
G:
	ei = m.G1
	if P != 0 {
		goto H
	}
	cv = 1
I:
	if cv != 0 {
		goto J
	}
K:
	em = m.G1
	if em == 0 {
		goto L
	}
	at = P
M:
	eo = m.G1
	if eo == 0 {
		goto N
	}
	au = at
O:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(j == 3) != 0 {
		goto P
	}
	a8 = y
Q:
	et = m.G1
	if et == 0 {
		goto R
	}
	cx = au
S:
	cy = cx
	a9 = a8
T:
	ey = m.G1
	if ey == 0 {
		goto U
	}
	av = cy
V:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
X:
	Q = av
	B = e
	A = a9
	w = l
b:
	eC = m.G1
	if eC == 0 {
		goto Y
	}
	R = Q
Z:
	eE = m.G1
	if R != 0 {
		goto aa
	}
	cz = 1
ab:
	if cz != 0 {
		goto ac
	}
	cH = R
	bd = B
	be = A
	bf = h
	bg = i
ad:
	e4 = m.G1
	if e4 == 0 {
		goto ae
	}
	cJ = cH
af:
	cK = cJ
	cL = bd
	bh = be
	cM = bf
	cN = bg
	aM = w
ag:
	e5 = m.G1
	if e5 == 0 {
		goto ah
	}
	bp = cK
	bq = cL
	br = bh
	bs = cM
	bt = cN
	bO = aM
k:
	fd = m.G1
	if fd != 0 {
		goto ai
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = fe
aj:
	bu = bq
	aB = br
	aC = bs
	bv = bt
	aN = bO
	k = c6
ak:
	ff = m.G1
	if ff == 0 {
		goto al
	}
	aF = g
	ad = k
	aG = bu
	aH = aB
	aI = aC
	aJ = bv
	aO = aN
e:
	fr = m.G1
	if fr == 0 {
		goto am
	}
an:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(j == 10) != 0 {
		goto ao
	}
ap:
	fu = m.G1
	if fu == 0 {
		goto aq
	}
	dn = ad
ar:
	aK = dn
f:
	fv = m.G1
	if fv == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 48
	ds = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	du = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(n)+36))
	fF = *(*int64)(unsafe.Add(a, uint32(n)+40))
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = dt
	g = dC
	af = du
	d = dv
	ag = dw
	bP = dx
	bQ = dy
	ah = dz
	ai = dA
	bR = dB
	aL = fF
	goto q
a:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = u
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = J
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = x
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 48
	m.StepsLeft = b
	return 0
r:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	j = dJ
	goto s
t:
	bS = m.G0
	bT = bS - 16
	m.G0 = bT
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	bU = bS
	c = dL
	J = bT
	goto u
v:
	if af == 0 {
		goto at
	}
	aY = af
	cc = ag
	cd = ah
	ce = ai
au:
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cf != 0 {
		aK = aY
		goto f
	}
	aZ = cc
	a0 = cf
	a1 = cd
	a2 = ce
l:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+300))
	an = base.B2i32(dW == 0)
	N = aZ
	ao = a0
	h = a1
	i = a2
	goto w
at:
	if d != 0 {
		goto av
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = ag
	aW = ah
	aX = ai
	am = dU
aw:
	dV = base.B2i32(am == 0)
	if am == 0 {
		aZ = aV
		a0 = dV
		a1 = aW
		a2 = aX
		goto l
	}
	aY = am
	cc = aV
	cd = aW
	ce = aX
	goto au
av:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bV == 0 {
		goto ax
	}
	bW = bV
	aP = d + 1
	bX = z
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = (bX + bW&223) * -1640531535
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bZ != 0 {
		bW = bZ
		aP = aP + 1
		bX = bY
		goto ay
	}
	aj = bY
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if b0 != 0 {
		goto aA
	}
	b2 = c + 460
	aQ = c + 464
aB:
	b3 = 18703460
	aR = *(*int32)(unsafe.Add(a, uint32(b2)))
	dP = base.B2i32(aR == 0)
	if aR == 0 {
		aU = dP
		ak = aQ
		L = b3
		goto g
	}
	b4 = aR
	b5 = aQ
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dQ = base.B2i32(aj != b6)
	if aj != b6 {
		b9 = dQ
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aS = dR
	K = d
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aT == b7 {
		goto aE
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[45]))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[45]))))
	if dS != dT {
		b9 = K
		goto m
	}
aF:
	b8 = 1
	aS = aS + b8
	K = K + b8
	goto aD
ax:
	aj = z
	goto az
aA:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+456))
	dO = base.I32_rem_u_s(aj, dN)
	b1 = b0 + dO<<3
	b2 = b1
	aQ = b1 + 4
	goto aB
g:
	al = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if al == 0 {
		aZ = al
		a0 = aU
		a1 = ak
		a2 = L
		goto l
	}
	cb = 20
	aV = al
	aW = ak
	aX = L
	am = al + g*cb - cb
	goto aw
aG:
	aU = b9
	ak = D
	L = b3
	goto g
m:
	ca = b4 - 1
	if ca != 0 {
		b4 = ca
		b5 = D
		goto aC
	}
	goto aG
aE:
	if aT != 0 {
		goto aF
	}
	aU = K
	ak = D
	L = D
	goto g
x:
	if an != 0 {
		Q = an
		B = N
		A = ao
		w = aL
		goto b
	}
	dY = base.B2i32(d == 0)
	if d == 0 {
		bp = dY
		bq = N
		br = ao
		bs = h
		bt = i
		bO = aL
		goto k
	}
	if d&3 == 0 {
		E = d
		goto c
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dZ == 0 {
		goto aH
	}
	ap = d + 1
	if ap&3 == 0 {
		E = ap
		goto c
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if d0 == 0 {
		O = ap
		goto d
	}
	aq = d + 2
	if aq&3 == 0 {
		E = aq
		goto c
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if d1 == 0 {
		O = aq
		goto d
	}
	cg = 3
	ar = d + cg
	if ar&cg == 0 {
		E = ar
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if d2 == 0 {
		O = ar
		goto d
	}
	a3 = d + 4
	if a3&3 != 0 {
		O = a3
		goto d
	}
	E = a3
c:
	ch = E - 5
	ci = E - 4
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 4
	ck = ch + cj
	a4 = ci + cj
	cl = *(*int32)(unsafe.Add(a, uint32(a4)))
	cm = -2139062144
	if (16843008-cl|cl)&cm == cm {
		ch = ck
		ci = a4
		goto aI
	}
	cn = ck
	a5 = a4
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 1
	cp = cn + co
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if d3 != 0 {
		cn = cp
		a5 = a5 + co
		goto aJ
	}
	O = cp
d:
	a6 = O - d
aK:
	cq = a6 + 1
	a7 = a6
	F = cq
	l = base.I64_extend_i32_u(cq)
	goto y
aH:
	a6 = 0
	goto aK
z:
	m.StepsLeft = b - 1
	d5 = Fn1603(m, c, l)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		o = g
		p = a7
		q = N
		r = F
		s = h
		t = i
		x = l
		u = 0
		goto a
	}
	e = d5
	goto A
B:
	d8 = base.B2i32(e == 0)
	if e == 0 {
		cK = d8
		cL = e
		bh = F
		cM = h
		cN = i
		aM = l
		goto ag
	}
	if F != 0 {
		goto aL
	}
aM:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+300))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+308))
	as = ea
	y = d9
	goto C
aL:
	base.MemoryCopy(m, e, d, F)
	goto aM
D:
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, as, c, g, e)
	a = m.M
	b = m.StepsLeft
	cs = 1
	ec = m.G1
	if ec == cs {
		o = g
		p = as
		q = e
		r = y
		s = h
		t = i
		x = l
		u = cs
		goto a
	}
	goto E
F:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ee) <= uint32(e) {
		goto aN
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ef) <= uint32(e) {
		goto aO
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(eg)) {
		cu = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = cu
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		Q = cu
		B = e
		A = y
		w = l
		goto b
	}
aN:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+552))
	P = base.B2i32(eh == 0)
	goto G
aO:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	Q = ct
	B = e
	A = y
	w = l
	goto b
H:
	cv = ei
	goto I
J:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(j == 2) != 0 {
		goto aP
	}
aQ:
	el = m.G1
	if el == 0 {
		Q = P
		B = e
		A = y
		w = l
		goto b
	}
	goto K
aP:
	m.StepsLeft = b - 1
	Fn1582(m, c, e)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		o = g
		p = P
		q = e
		r = y
		s = h
		t = i
		x = l
		u = 2
		goto a
	}
	goto aQ
L:
	en = *(*int32)(unsafe.Add(a, _consts[36]))
	at = base.B2i32(en == 0)
	goto M
N:
	if at != 0 {
		cy = at
		a9 = y
		goto T
	}
	ep = *(*int32)(unsafe.Add(a, _consts[37]))
	au = ep
	goto O
P:
	m.StepsLeft = b - 1
	er = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		o = g
		p = au
		q = e
		r = y
		s = h
		t = i
		x = l
		u = 3
		goto a
	}
	a8 = er
	goto Q
R:
	eu = 18703064
	ev = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = ev - a8
	ew = 18703100
	ex = *(*int32)(unsafe.Add(a, _consts[39]))
	cw = ex - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = cw
	cx = cw
	goto S
U:
	ez = *(*int32)(unsafe.Add(a, _consts[40]))
	av = ez
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		o = g
		p = av
		q = e
		r = a9
		s = h
		t = i
		x = l
		u = 4
		goto a
	}
	goto X
Y:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+304))
	R = base.B2i32(eD == 0)
	goto Z
aa:
	cz = eE
	goto ab
ac:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(j == 5) != 0 {
		goto aR
	}
	f = B
aS:
	eI = m.G1
	if eI != 0 {
		goto aT
	}
	S = base.B2i32(f == 0)
aU:
	eJ = m.G1
	if eJ == 0 {
		goto aV
	}
aW:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(j == 6) != 0 {
		goto aX
	}
	cB = S
aY:
	eO = m.G1
	if eO == 0 {
		goto aZ
	}
	ba = cB
	T = A
a0:
	eP = m.G1
	if eP == 0 {
		goto a1
	}
	bc = ba
a2:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(j == 7) != 0 {
		goto a3
	}
	cF = T
a4:
	cG = bc
	C = cF
a5:
	eV = m.G1
	if eV == 0 {
		goto a6
	}
	aw = cG
	ax = h
	ay = i
a7:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(j == 8) != 0 {
		goto a8
	}
a9:
	U = aw
	V = C
	W = ax
	X = ay
h:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(j == 9) != 0 {
		goto ba
	}
bb:
	cH = U
	bd = f
	be = V
	bf = W
	bg = X
	goto ad
aR:
	m.StepsLeft = b - 1
	eG = Fn1603(m, c, 40)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		o = g
		p = R
		q = B
		r = A
		s = h
		t = i
		x = w
		u = 5
		goto a
	}
	f = eG
	goto aS
aT:
	S = R
	goto aU
aV:
	if S != 0 {
		U = S
		V = A
		W = h
		X = i
		goto h
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	eK = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(eK)
	goto aW
aX:
	cA = 1
	m.StepsLeft = b - 1
	eM = Fn1648(m, f, d, -1, cA, 0)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == cA {
		o = g
		p = S
		q = f
		r = A
		s = h
		t = i
		x = w
		u = 6
		goto a
	}
	cB = eM
	goto aY
aZ:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	cD = 514
	ba = base.B2i32(cC&cD != cD)
	T = cC
	goto a0
a1:
	if ba != 0 {
		goto bc
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	eQ = base.B2i32(cE != 2)
	if cE == 2 {
		eR = *(*int32)(unsafe.Add(a, uint32(f)+8))
		cG = eQ
		C = eR
		goto a5
	}
bc:
	bb = T & 1
	if bb != 0 {
		U = bb
		V = T
		W = h
		X = i
		goto h
	}
	bc = bb
	goto a2
a3:
	m.StepsLeft = b - 1
	eT = Fn1596(m, f, 2)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		o = g
		p = bc
		q = f
		r = T
		s = h
		t = i
		x = w
		u = 7
		goto a
	}
	cF = eT
	goto a4
a6:
	eW = base.B2i32(C == 0)
	if C == 0 {
		U = eW
		V = C
		W = h
		X = i
		goto h
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+304))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+308))
	aw = eZ
	ax = eX
	ay = eY
	goto a7
a8:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32, int32, int32))(m, aw, c, ax, C)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		o = g
		p = aw
		q = f
		r = C
		s = ax
		t = ay
		x = w
		u = 8
		goto a
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1706(m, f)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		o = g
		p = U
		q = f
		r = V
		s = W
		t = X
		x = w
		u = 9
		goto a
	}
	goto bb
ae:
	cI = base.B2i32(d == 0)
	if d == 0 {
		bp = cI
		bq = bd
		br = be
		bs = bf
		bt = bg
		bO = w
		goto k
	}
	cJ = cI
	goto af
ah:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cO == 0 {
		goto bd
	}
	cP = cO
	bi = d + 1
	cQ = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = (cQ + cP&223) * -1640531535
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cT = bi + 1
	if cS != 0 {
		cP = cS
		bi = cT
		cQ = cR
		goto be
	}
	bj = cT
	bk = cR
bf:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if cU != 0 {
		goto bg
	}
	cW = c + 460
	bl = c + 464
bh:
	cX = 18703460
	cY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cY == 0 {
		az = bj
		aA = bl
		Z = cX
		goto i
	}
	cZ = cY
	c0 = bj
	c1 = bl
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(c1)))
	e8 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bk != e8 {
		bo = c0
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bm = e9
	Y = d
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bn == c2 {
		goto bk
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[45]))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[45]))))
	if fa != fb {
		bo = Y
		goto n
	}
bl:
	c3 = 1
	bm = bm + c3
	Y = Y + c3
	goto bj
bd:
	bj = bh
	bk = 0
	goto bf
bg:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	e7 = base.I32_rem_u_s(bk, e6)
	cV = cU + e7<<3
	cW = cV
	bl = cV + 4
	goto bh
i:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fc = base.B2i32(aa == 0)
	if aa == 0 {
		aF = g
		ad = fc
		aG = aa
		aH = az
		aI = aA
		aJ = Z
		aO = aM
		goto e
	}
	c5 = 20
	bu = aa
	aB = az
	aC = aA
	bv = Z
	aN = aM
	k = aa + g*c5 - c5
	goto ak
bm:
	az = bo
	aA = G
	Z = cX
	goto i
n:
	c4 = cZ - 1
	if c4 != 0 {
		cZ = c4
		c0 = bo
		c1 = G
		goto bi
	}
	goto bm
bk:
	if bn != 0 {
		goto bl
	}
	az = Y
	aA = G
	Z = G
	goto i
ai:
	c6 = bp
	goto aj
al:
	if k == 0 {
		aF = g
		ad = k
		aG = bu
		aH = aB
		aI = aC
		aJ = bv
		aO = aN
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fg != 0 {
		aK = k
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	c7 = g
	c8 = aB
	c9 = aC
	bw = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD != 0 {
		goto bo
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = c7
	bL = c8
	bM = c9
	ac = fp
bp:
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if fq == 0 {
		goto bq
	}
	fG = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(k))) = fH
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	aK = k
	goto f
bo:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if da == 0 {
		goto br
	}
	db = da
	bx = aD + 1
	dc = 0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = (dc + db&223) * -1640531535
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if de != 0 {
		db = de
		bx = bx + 1
		dc = dd
		goto bs
	}
	by = dd
bt:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[46]))))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if aE != 0 {
		goto bu
	}
	dg = c + 460
	bz = c + 464
bv:
	dh = 18703460
	bA = *(*int32)(unsafe.Add(a, uint32(dg)))
	if bA == 0 {
		bG = bA
		bH = aE
		bI = bz
		bJ = dh
		goto j
	}
	bB = bA
	di = aE
	dj = bz
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(dj)))
	fk = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if by != fk {
		bE = di
		goto o
	}
	fl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bC = fl
	ab = aD
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bD == dk {
		goto by
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[45]))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[45]))))
	if fm != fn {
		bE = ab
		goto o
	}
bz:
	dl = 1
	bC = bC + dl
	ab = ab + dl
	goto bx
br:
	by = 0
	goto bt
bu:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+456))
	fj = base.I32_rem_u_s(by, fi)
	df = aE + fj<<3
	dg = df
	bz = df + 4
	goto bv
j:
	fo = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	dm = 20
	bK = bG
	bL = bH
	bM = bI
	ac = fo + fh*dm - dm
	goto bp
bA:
	bG = bF
	bH = bE
	bI = H
	bJ = dh
	goto j
o:
	bF = bB - 1
	if bF != 0 {
		bB = bF
		di = bE
		dj = H
		goto bw
	}
	goto bA
by:
	if bD != 0 {
		goto bz
	}
	bG = bB
	bH = ab
	bI = H
	bJ = H
	goto j
bq:
	bN = bw + 1
	if bN == 3 {
		aF = bK
		ad = k
		aG = ac
		aH = bL
		aI = bM
		aJ = bN
		aO = aN
		goto e
	}
	c7 = bK
	c8 = bL
	c9 = bM
	bw = bN
	goto bn
am:
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1644(m, I, 16817816, J)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		o = aF
		p = ad
		q = aG
		r = aH
		s = aI
		t = aJ
		x = aO
		u = 10
		goto a
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 257
	dn = 0
	goto ar
as:
	m.G0 = J + 16
	m.StepsLeft = b
	return aK
}
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dT, dU, dV, dW, dX, d, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, e, i, C, T, j, b3, av, b4 int32
	var n, o, D, b5, E, p, F, b6, b7, ef, eg, eh, ei, ej, ek, el int32
	var k, em, en, eo, ep, ab, eq, er, b8, bu, aI, c, aw, J, ax, es int32
	var et, eu, aJ, ev, b9, ew, ca, cb, ex, cc, cd, ey, ay, ac, g, ez int32
	var ce, eA, cf, cg, eB, eC, bv, eD, ch, eE, ci, ad, cj, ck, cl, cm int32
	var cn, eF, co, eG, az, ae, eH, cp, eI, eJ, cq, eK, bw, eL, cr, eM int32
	var cs, ct, af, cu, cv, cw, cx, cy, aA, bx, eN, eO, ag, eP, eQ, cz int32
	var aB, U, cA, cB, eR, cC, aK, eS, by, bz, aL, bA, G, ah, K, eT int32
	var cD, cE, cF, cG, ai, cH, eU, cI, cJ, eV, eW, eX, bB, bC, eY, cK int32
	var bD, cL, eZ, aC, aj, aD, ak, e0, cM, e1, e2, e3, bE, e4, bF, e5 int32
	var cN, al, cO, cP, cQ, bG, bH, e6, aM, cR, cS, cT, aN, cU, aO, aP int32
	var aQ, e7, cV, e8, aE, aR, e9, cW, fa, aS, fb, fc, fd, fe, ff, V int32
	var fg, fh, fi, fj, fk, fl, fm, H, aT, aU, aV, aW, bI, cX, fn, fo int32
	var fp, fq, fr, fs, ft, cY, fu, fv, cZ, fw, aX, c0, c1, fx, c2, fy int32
	var fz, bJ, fA, aY, fB, fC, W, bK, bL, fD, fE, fF, fG, c3, fH, fI int32
	var fJ, fK, fL, fM, fN, X, fO, fP, fQ, c4, fR, bM, fS, aZ, fT, c5 int32
	var c6, am, c7, c8, c9, bN, a0, bO, a1, fU, fV, fW, da, fX, db, bP int32
	var fY, fZ, dc, f0, dd, de, df, dg, dh, bQ, di, dj, dk, dl, an, L int32
	var N, O, P, Q, ao, R, S, Y, f1, f2, a2, Z, f3, f4, f5, ap int32
	var f6, f7, a3, f8, dm, dn, do, l, dp, bR, bS, aq, bT, aF, dq, f9 int32
	var dr, ga, I, aa, gb, gc, a4, gd, a5, bU, ds, dt, du, ar, ge, a6 int32
	var a7, a8, gf, gg, gh, bV, bW, dv, dw, dx, dy, bX, dz, gi, dA, dB int32
	var bY, a9, ba, bb, gj, gk, bc, bd, aG, gl, dC, gm, be, as, at, bf int32
	var bg, dD, dE, gn, dF, gp, gq, gr, gs, gt, aH, dG, bZ, bh, bi, bj int32
	var bk, gu, dH, dI, bl, dJ, dK, dL, dM, dN, bm, bn, b0, b1, bo, bp int32
	var bq, br, gv, gw, au, gx, gy, gz, bs, gA, gB, dO, bt, dP, dQ, gC int32
	var dR, gD, gE, dS, b2, gF, gG, q, r, s, t, u, v, w, x, y int32
	var z, A, B, gH, gI, gJ, gK, gL, gM, f, gN, gO, gP int32
	_ = gp
	h = 0
	dT = m.G1
	if dT == 2 {
		goto j
	}
	e = l0
	i = l1
	C = l2
	T = l3
	j = l4
	b3 = h
	av = h
	b4 = h
	n = h
	o = h
	D = h
	b5 = h
	E = h
	p = h
	F = h
	b6 = h
	b7 = h
k:
	ef = m.G1
	if ef == 2 {
		goto l
	}
	k = h
m:
	em = m.G1
	if em == 0 {
		goto n
	}
	aI = b3
	c = b4
	aw = b5
	J = b6
	ax = b7
o:
	es = m.G1
	if es == 0 {
		goto p
	}
	aJ = aI
q:
	ev = m.G1
	if ev == 0 {
		goto r
	}
	ay = T
	ac = aJ
	g = av
s:
	ez = m.G1
	if ay != 0 {
		goto t
	}
	ce = 1
u:
	if ce != 0 {
		goto v
	}
	ch = ay
w:
	eE = m.G1
	if eE == 0 {
		goto x
	}
	ck = ch
	cl = ac
y:
	cm = ck
	cn = cl
z:
	eF = m.G1
	if eF == 0 {
		goto A
	}
	az = cm
	ae = cn
B:
	eH = m.G1
	if az != 0 {
		goto C
	}
	cp = 1
D:
	if cp != 0 {
		goto E
	}
	cr = az
F:
	eM = m.G1
	if eM == 0 {
		goto G
	}
	cv = cr
	cw = j
	cx = ae
H:
	cy = cv
	aA = cw
	bx = cx
I:
	eN = m.G1
	if eN == 0 {
		goto J
	}
	aB = cy
	U = aA
	cA = bx
	cB = g
K:
	eR = m.G1
	if eR == 0 {
		goto L
	}
	aL = cA
	bA = cB
	G = D
	ah = E
	K = F
M:
	eT = m.G1
	if eT == 0 {
		goto N
	}
	cD = o
O:
	cE = aL
	cF = bA
	cG = n
	ai = cD
	cH = p
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = m.G1
	if eU == 0 {
		goto Q
	}
	aC = cE
	aj = cF
	aD = cG
	ak = cH
R:
	e0 = m.G1
	if aD != 0 {
		goto S
	}
	cM = 1
T:
	if cM != 0 {
		goto U
	}
	bF = aC
V:
	e5 = m.G1
	if e5 == 0 {
		goto W
	}
	cO = aj
	cP = aD
X:
	cQ = bF
	bG = cO
	bH = cP
Y:
	e6 = m.G1
	if e6 == 0 {
		goto Z
	}
	cS = cQ
	cT = ai
aa:
	aN = cS
	cU = bG
	aO = bH
	aP = cT
	aQ = ak
ab:
	e7 = m.G1
	if e7 == 0 {
		goto ac
	}
	aE = aB
	aR = cU
ad:
	e9 = m.G1
	if aE != 0 {
		goto ae
	}
	cW = 1
af:
	if cW != 0 {
		goto ag
	}
	aZ = aR
ah:
	fT = m.G1
	if fT == 0 {
		goto ai
	}
	c7 = aE
	c8 = U
	c9 = aN
aj:
	bN = c7
	a0 = c8
	bO = c9
	a1 = aZ
ak:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(k == 4) != 0 {
		goto al
	}
	da = bN
am:
	fX = m.G1
	if fX == 0 {
		goto an
	}
	di = da
	dj = a0
	dk = bO
	dl = aO
ao:
	an = di
	L = dj
	N = dk
	O = a1
	P = dl
	Q = aP
	ao = G
	R = ah
	S = aQ
	Y = K
b:
	f1 = m.G1
	if f1 == 0 {
		goto ap
	}
	a2 = an
	Z = ao
aq:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(k == 5) != 0 {
		goto ar
	}
	ap = Y
as:
	f6 = m.G1
	if f6 == 0 {
		goto at
	}
	a3 = a2
au:
	f8 = m.G1
	if f8 == 0 {
		goto av
	}
	dn = a3
	do = R
aw:
	l = dn
	dp = L
	bR = N
	bS = O
	aq = P
	bT = Q
	aF = do
	dq = S
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = m.G1
	if f9 == 0 {
		goto ay
	}
	I = dp
	aa = dq
az:
	gb = m.G1
	gc = m.G1
	if gc != 0 {
		goto aA
	}
	if I != 0 {
		bZ = I
		bh = bR
		bi = bS
		bj = aq
		bk = bT
		goto d
	}
	a4 = base.I32_extend16_s(l)
	if a4 < 0 {
		bc = I
		bd = aq
		aG = a4
		goto c
	}
	gd = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if gd&32 == 0 {
		bc = I
		bd = aq
		aG = a4
		goto c
	}
	if l&65535 == 0 {
		goto aB
	}
	a5 = 0
	if 3 <= uint32(l-1) {
		goto aC
	}
	dv = I
	dw = a5
	dx = a5
aD:
	dy = dw
	bX = aa + dx*12 + 10
	dz = aF & 3
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	dA = 1
	dB = dy + int32(uint32(gi^-1)>>5)&dA
	bY = dz - dA
	if bY != 0 {
		dy = dB
		bX = bX + 12
		dz = bY
		goto aE
	}
	a9 = dv
	ba = dB
	bb = bY
e:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aa+a4*12)+10)))
	if gj&32 == 0 {
		goto aF
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(C)+36)))
	bc = a9
	bd = bb
	aG = gk + (l - ba)
c:
	gl = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+112))
	be = bc
	as = dC
	at = gl + base.I32_extend16_s(aG)
	bf = bd
	bg = aG
	dD = base.B2i32(dC < gm)
aG:
	if dD != 0 {
		goto aH
	}
	dE = 1
aI:
	if dE != 0 {
		goto aJ
	}
aK:
	gs = m.G1
	if gs == 0 {
		goto aL
	}
	dG = as
aM:
	bZ = be
	bh = dG
	bi = at
	bj = bf
	bk = bg
d:
	gu = m.G1
	if gu == 0 {
		goto aN
	}
	dL = l
	dM = bZ
	dN = aF
aO:
	bm = dL
	bn = dM
	b0 = bh
	b1 = bi
	bo = bj
	bp = bk
	bq = dN
	br = aa
aP:
	gv = m.G1
	if gv == 0 {
		goto aQ
	}
	au = i
aR:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(k == 7) != 0 {
		goto aS
	}
	bs = b1
aT:
	gA = m.G1
	gB = m.G1
	if gB != 0 {
		goto aU
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bt = dO
	dP = base.B2i32(dO == 0)
aV:
	if dP != 0 {
		goto aW
	}
	dQ = 1
aX:
	if dQ != 0 {
		goto aY
	}
	b2 = Z
aZ:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(k == 9) != 0 {
		goto a0
	}
f:
	m.StepsLeft = b
	return
j:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 68
	dX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = dY
	i = ee
	C = dZ
	T = d0
	j = d1
	b3 = d2
	av = d3
	b4 = d4
	n = d5
	o = d6
	D = d9
	b5 = d7
	E = d8
	p = ea
	F = ec
	b6 = eb
	b7 = ed
	goto k
a:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = B
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = ax
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 68
	m.StepsLeft = b
	return
l:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	k = el
	goto m
n:
	en = *(*int32)(unsafe.Add(a, uint32(i)+40))
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	ep = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = i
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eq == 0 {
		bu = ab
		goto g
	}
	er = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if er == T {
		bu = ab
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if b8 != 0 {
		ab = b8
		goto a1
	}
	bu = 0
g:
	aI = base.B2i32(T == 0)
	c = ep
	aw = bu
	J = en
	ax = eo
	goto o
p:
	if aI != 0 {
		an = T
		L = j
		N = aI
		O = av
		P = n
		Q = o
		ao = D
		R = E
		S = p
		Y = F
		goto b
	}
	et = base.B2i32(j == J)
	if j == J {
		an = T
		L = j
		N = et
		O = av
		P = n
		Q = o
		ao = D
		R = E
		S = p
		Y = F
		goto b
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+28)))
	aJ = eu & 128
	goto q
r:
	if aJ != 0 {
		aB = T
		U = j
		cA = aJ
		cB = av
		goto K
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if b9 == 0 {
		goto a2
	}
	cb = b9 - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(cb)
	ex = *(*int32)(unsafe.Add(a, uint32(cb&255<<2+e)+132))
	cc = ex
a3:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ay = base.B2i32(cd < ey)
	ac = cd
	g = cc
	goto s
a2:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ca = ew + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ca
	cc = ca
	goto a3
t:
	ce = ez
	goto u
v:
	eA = m.G1
	cf = 0
	if base.B2i32(eA == cf)|base.B2i32(k == cf) != 0 {
		goto a4
	}
	bv = ay
a5:
	eD = m.G1
	if eD == 0 {
		cm = bv
		cn = ac
		goto z
	}
	ch = bv
	goto w
a4:
	cg = 0
	m.StepsLeft = b - 1
	eB = Fn1777(m, c, 144, j, g, cg)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		q = i
		r = ay
		s = j
		t = ac
		u = g
		v = n
		w = o
		x = D
		y = E
		z = p
		A = F
		B = cg
		goto a
	}
	bv = eB
	goto a5
x:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ac + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ad = ci + ac*20
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = cj
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ad))) = 144
	ck = ci
	cl = ad
	goto y
A:
	co = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	az = base.B2i32(co < eG)
	ae = co
	goto B
C:
	cp = eH
	goto D
E:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(k == 1) != 0 {
		goto a6
	}
	bw = az
a7:
	eL = m.G1
	if eL == 0 {
		cy = bw
		aA = j
		bx = ae
		goto I
	}
	cr = bw
	goto F
a6:
	m.StepsLeft = b - 1
	eJ = Fn1777(m, c, 29, J, 0, g)
	a = m.M
	b = m.StepsLeft
	cq = 1
	eK = m.G1
	if eK == cq {
		q = i
		r = az
		s = j
		t = ae
		u = g
		v = n
		w = o
		x = D
		y = E
		z = p
		A = F
		B = cq
		goto a
	}
	bw = eJ
	goto a7
G:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ae + 1
	cs = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ct = ae * 20
	af = cs + ct
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(af))) = 29
	cv = cs
	cw = ct
	cx = af
	goto H
J:
	eO = base.B2i32(g == 0)
	if g == 0 {
		an = eO
		L = aA
		N = bx
		O = g
		P = n
		Q = o
		ao = D
		R = E
		S = p
		Y = F
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	eP = base.B2i32(7 < uint32(ag))
	if 7 < uint32(ag) {
		an = eP
		L = aA
		N = ag
		O = g
		P = n
		Q = o
		ao = D
		R = E
		S = p
		Y = F
		goto b
	}
	eQ = ag + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(eQ)
	cz = ag<<2 + e
	*(*int32)(unsafe.Add(a, uint32(cz)+132)) = g
	an = cz
	L = aA
	N = ag
	O = g
	P = n
	Q = o
	ao = D
	R = E
	S = p
	Y = F
	goto b
L:
	cC = C + 8
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(cC)))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+55)))
	if eS&3 != 2 {
		cC = aK + 20
		goto a8
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+50)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = by + bz
	aL = base.B2i32(bz == 0)
	bA = by
	G = bz
	ah = aK
	K = by + 1
	goto M
N:
	if aL != 0 {
		aN = aL
		cU = bA
		aO = n
		aP = o
		aQ = p
		goto ab
	}
	cD = 0
	goto O
Q:
	cI = -1
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+52)))
	if cJ == 0 {
		bD = cI
		goto h
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(eW+ai<<1))))
	bB = 0
	bC = eV
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if eY == eX {
		goto ba
	}
	cK = bB + 1
	if cJ != cK {
		bB = cK
		bC = bC + 2
		goto a9
	}
	bD = cI
h:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aC = ai + K
	aj = cL
	aD = base.B2i32(cL < eZ)
	ak = bD
	goto R
ba:
	bD = bB
	goto h
S:
	cM = e0
	goto T
U:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(k == 2) != 0 {
		goto bb
	}
	bE = aC
bc:
	e4 = m.G1
	if e4 == 0 {
		cQ = bE
		bG = aj
		bH = aD
		goto Y
	}
	bF = bE
	goto V
bb:
	m.StepsLeft = b - 1
	e2 = Fn1777(m, c, 95, U, ak, aC)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		q = i
		r = aB
		s = U
		t = aC
		u = aj
		v = aD
		w = ai
		x = G
		y = ah
		z = ak
		A = K
		B = 2
		goto a
	}
	bE = e2
	goto bc
W:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aj + 1
	cN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	al = cN + aj*20
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(al))) = 95
	cO = al
	cP = cN
	goto X
Z:
	aM = ai + 1
	cR = base.B2i32(G != aM)
	if G != aM {
		cE = cR
		cF = bG
		cG = bH
		ai = aM
		cH = ak
		goto P
	}
	cS = cR
	cT = aM
	goto aa
ac:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aE = base.B2i32(cV < e8)
	aR = cV
	goto ad
ae:
	cW = e9
	goto af
ag:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 3) != 0 {
		goto bd
	}
	bM = aR
be:
	fS = m.G1
	if fS == 0 {
		bN = aE
		a0 = U
		bO = aN
		a1 = bM
		goto ak
	}
	aZ = bM
	goto ah
bd:
	aS = 0
	fb = m.G1
	if fb == 2 {
		goto bf
	}
	H = c
	aT = 28
	aU = J
	aV = aS
	aW = K
	bI = G
	cX = aS
bg:
	fn = m.G1
	if fn == 2 {
		goto bh
	}
	cY = aS
bi:
	fu = m.G1
	fv = m.G1
	if fv != 0 {
		goto bj
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(H)+112))
	aX = cZ
	c0 = base.B2i32(cZ < fw)
bk:
	if c0 != 0 {
		goto bl
	}
	c1 = 1
bm:
	if c1 != 0 {
		goto bn
	}
	aY = aX
bo:
	fB = m.G1
	if fB == 0 {
		goto bp
	}
bq:
	bL = aY
br:
	fD = m.G1
	if fD == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fR = m.G1
	if fR == 1 {
		q = i
		r = aE
		s = U
		t = aN
		u = aR
		v = aO
		w = aP
		x = G
		y = ah
		z = aQ
		A = K
		B = 3
		goto a
	}
	bM = c4
	goto be
bf:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 28
	ff = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(V)))
	fh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(V)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(V)+24))
	H = fg
	aT = fh
	aU = fi
	aV = fj
	aW = fk
	bI = fl
	cX = fm
	goto bg
bt:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(X))) = H
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = aX
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 28
	c4 = 0
	goto i
bh:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cY = ft
	goto bi
bj:
	aX = cX
	c0 = aS
	goto bk
bl:
	c1 = fu
	goto bm
bn:
	fx = m.G1
	c2 = 0
	if base.B2i32(fx == c2)|base.B2i32(cY == c2) != 0 {
		goto bu
	}
	bJ = aX
bv:
	fA = m.G1
	if fA == 0 {
		bL = bJ
		goto br
	}
	aY = bJ
	goto bo
bu:
	m.StepsLeft = b - 1
	fy = Fn1777(m, H, aT, aU, aV, aW)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bt
	}
	bJ = fy
	goto bv
bp:
	*(*int32)(unsafe.Add(a, uint32(H)+108)) = aY + 1
	fC = *(*int32)(unsafe.Add(a, uint32(H)+104))
	W = fC + aY*20
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aU
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(bK)
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(W)+1)) = uint8(bK)
	goto bq
bs:
	fE = *(*int32)(unsafe.Add(a, uint32(H)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+83)))
	if fF == 0 {
		goto bw
	}
bx:
	c4 = bL
	goto i
bw:
	fG = *(*int32)(unsafe.Add(a, uint32(H)+104))
	c3 = fG + bL*20
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = bI
	fH = 253
	*(*uint8)(unsafe.Add(a, uint32(c3)+1)) = uint8(fH)
	goto bx
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aZ + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c6 = aZ * 20
	am = c5 + c6
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(am))) = 64796
	c7 = c5
	c8 = c6
	c9 = am
	goto aj
al:
	m.StepsLeft = b - 1
	fV = Fn2208(m, c, 71, 11, 2, 0, 16872097, -1)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		q = i
		r = bN
		s = a0
		t = bO
		u = a1
		v = aO
		w = aP
		x = G
		y = ah
		z = aQ
		A = K
		B = 4
		goto a
	}
	da = fV
	goto am
an:
	db = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if db != 0 {
		goto by
	}
	bP = e
bz:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+27)))
	fZ = fY | 2
	*(*uint16)(unsafe.Add(a, uint32(bP)+27)) = uint16(fZ)
	dc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+83)))
	if dd == 0 {
		goto bA
	}
	dg = dd
	dh = a0
	bQ = 18703480
bB:
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = dc
	di = dg
	dj = dh
	dk = bQ
	dl = dc
	goto ao
by:
	bP = db
	goto bz
bA:
	de = *(*int32)(unsafe.Add(a, uint32(c)+104))
	df = a1 * 20
	dg = de
	dh = df
	bQ = de + df
	goto bB
ap:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	a2 = f2
	Z = 0
	goto aq
ar:
	m.StepsLeft = b - 1
	f4 = Fn2361(m, ax, a2, 0)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		q = i
		r = a2
		s = L
		t = N
		u = O
		v = P
		w = Q
		x = Z
		y = R
		z = S
		A = Y
		B = 5
		goto a
	}
	ap = f4
	goto as
at:
	f7 = int32(*(*int16)(unsafe.Add(a, uint32(C)+34)))
	a3 = base.B2i32(f7 <= 0)
	goto au
av:
	if a3 != 0 {
		bm = a3
		bn = L
		b0 = N
		b1 = O
		bo = P
		bp = Q
		bq = R
		br = S
		goto aP
	}
	dm = 0
	dn = dm
	do = dm
	goto aw
ay:
	dr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(dr+l*12)+5)))
	I = base.B2i32(ga != 69)
	aa = dr
	goto az
aA:
	be = I
	as = bR
	at = bS
	bf = aq
	bg = bT
	dD = I
	goto aG
aB:
	a9 = I
	ba = 0
	bb = aq
	goto e
aC:
	bU = l & 3
	ds = l & 2147450876
	dt = a5
	du = a5
	ar = aa + 46
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(ar-36))))
	a6 = -1
	a7 = 5
	a8 = 1
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(ar-24))))
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(ar-12))))
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	bV = int32(uint32(ge^a6)>>(uint(a7)%32))&a8 + dt + int32(uint32(gf^a6)>>(uint(a7)%32))&a8 + int32(uint32(gg^a6)>>(uint(a7)%32))&a8 + int32(uint32(gh^a6)>>(uint(a7)%32))&a8
	bW = du + 4
	if bW != ds {
		dt = bV
		du = bW
		ar = ar + 48
		goto bC
	}
	if bU == 0 {
		a9 = bU
		ba = bV
		bb = ds
		goto e
	}
	dv = bU
	dw = bV
	dx = bW
	goto aD
aF:
	bc = a9
	bd = bb
	aG = ba
	goto c
aH:
	dE = gb
	goto aI
aJ:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(k == 6) != 0 {
		goto bD
	}
bE:
	gr = m.G1
	if gr == 0 {
		bZ = be
		bh = as
		bi = at
		bj = bf
		bk = bg
		goto d
	}
	goto aK
bD:
	dF = 0
	m.StepsLeft = b - 1
	gp = Fn1777(m, c, 88, at, dF, dF)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		q = i
		r = l
		s = be
		t = as
		u = at
		v = bf
		w = bg
		x = Z
		y = aF
		z = aa
		A = ap
		B = 6
		goto a
	}
	goto bE
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = as + 1
	gt = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aH = gt + as*20
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aH))) = 88
	dG = aH
	goto aM
aN:
	dH = 1
	dI = aF + dH
	bl = l + dH
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(C)+34)))
	dK = base.B2i32(bl < dJ)
	if bl < dJ {
		l = bl
		dp = dK
		bR = bh
		bS = bi
		aq = bj
		bT = bk
		aF = dI
		dq = aa
		goto ax
	}
	dL = bl
	dM = dK
	dN = dI
	goto aO
aQ:
	gw = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	au = gw
	goto aR
aS:
	m.StepsLeft = b - 1
	gy = Fn2249(m, ax, au, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		q = au
		r = bm
		s = bn
		t = b0
		u = b1
		v = bo
		w = bp
		x = Z
		y = bq
		z = br
		A = ap
		B = 7
		goto a
	}
	bs = gy
	goto aT
aU:
	bt = b0
	dP = au
	goto aV
aW:
	dQ = gA
	goto aX
aY:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(k == 8) != 0 {
		goto bF
	}
	dS = Z
bG:
	b2 = dS
	goto aZ
bF:
	dR = 0
	m.StepsLeft = b - 1
	gD = Fn2230(m, ax, bt, dR, dR)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		q = au
		r = bm
		s = bn
		t = bt
		u = bs
		v = bo
		w = bp
		x = Z
		y = bq
		z = br
		A = ap
		B = 8
		goto a
	}
	dS = gD
	goto bG
a0:
	m.StepsLeft = b - 1
	Fn2176(m, e, ap, bs, b2, 2, aw)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		q = au
		r = bm
		s = bn
		t = bt
		u = bs
		v = bo
		w = bp
		x = b2
		y = bq
		z = br
		A = ap
		B = 9
		goto a
	}
	goto f
	goto f
}
func Fn2544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, hS, hT, hU, hV, hW, E, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, am, d8, w, d9, ea, eb, ec, O, ed, U, h7, h8, h9, ia, ib int32
	var ic, id, h, ie, ee, cr, ef, eg, as, cs, at, au, P, ig, eh, ih int32
	var ii, ei, aX, ej, ij, ek, el, ct, cu, cv, cw, ik, em, il, im, in int32
	var io, ip, en, iq, ir, bu, bv, is, it, iu, iv, iw, ix, iy, iz, eo int32
	var iA, iB, ep, iC, iD, iE, iF, iG, iH, iI, iJ, eq, iK, iL, iM, cx int32
	var iN, er, iO, es, iP, et, eu, aY, aA, D, A, f, iQ, cy, iR, ev int32
	var iS, iT, cz, ew, aZ, ex, iU, ey, cA, cB, cC, iV, iW, iX, iY, iZ int32
	var i0, ez, i1, i2, bw, bx, i3, i4, i5, i6, i7, i8, i9, ja, eA, jb int32
	var jc, eB, jd, je, jf, jg, jh, ji, jj, jk, eC, jl, jm, jn, cD, eD int32
	var jo, eE, by, Q, d, jp, jq, bz, jr, js, bA, jt, a0, ju, jv, jw int32
	var jx, jy, a1, jz, jA, jB, jC, jD, x, eF, eG, cE, bB, jE, jF, jG int32
	var jH, jI, jJ, jK, cF, jL, eH, an, bC, jM, jN, aB, bD, jO, cG, jP int32
	var eI, eJ, eK, bE, bF, jQ, eL, eM, jR, jS, cH, jT, eN, jU, jV, jW int32
	var jX, eO, jY, eP, eQ, bG, bH, cI, cJ, jZ, j0, j1, bI, eR, eS, cK int32
	var j2, eT, j3, j4, j5, cL, j6, j7, eU, eV, j8, eW, eX, eY, eZ, e0 int32
	var j9, ka, kb, kc, kd, ke, a2, kf, kg, kh, aC, ki, bJ, kj, kk, a3 int32
	var kl, a4, km, kn, ko, kp, kq, a5, kr, ks, kt, ku, kv, y, e1, e2 int32
	var cM, bK, kw, kx, ky, kz, kA, kB, kC, cN, kD, e3, ao, bL, kE, kF int32
	var aD, bM, kG, cO, kH, e4, e5, e6, bN, bO, kI, e7, e8, kJ, kK, cP int32
	var kL, e9, kM, kN, kO, kP, fa, kQ, fb, fc, bP, bQ, cQ, cR, kR, kS int32
	var kT, bR, fd, fe, cS, kU, ff, kV, kW, kX, cT, kY, kZ, fg, fh, k0 int32
	var fi, fj, fk, fl, fm, k1, k2, k3, k4, k5, k6, a6, k7, k8, k9, aE int32
	var la, cU, lb, fn, cV, av, lc, cW, ld, cX, bS, cY, ap, aw, le, bT int32
	var bU, lf, fo, fp, lg, cZ, fq, c0, c1, c2, c3, lh, fr, li, lj, fs int32
	var bV, aF, aq, lk, V, ll, a7, ft, fu, lm, ln, fv, c4, c5, bW, c6 int32
	var c7, lo, fw, lp, lq, fx, bX, bY, bZ, b0, b1, b2, a8, lr, fy, fz int32
	var c8, c9, da, db, dc, dd, ls, fA, R, a9, ba, W, de, B, lt, G int32
	var lu, lv, lw, b3, lx, b4, ly, fB, lz, lA, lB, lC, lD, fC, lE, lF int32
	var aG, df, lG, lH, lI, lJ, lK, lL, lM, dg, lN, lO, fD, lP, bb, fE int32
	var fF, lQ, fG, lR, lS, lT, lU, lV, dh, lW, fH, lX, H, di, lY, lZ int32
	var l3, l4, fI, l5, fJ, dj, l6, fK, l7, l8, fL, fM, bc, l9, fN, fO int32
	var fP, fQ, ma, mb, mc, md, me, mf, fR, mg, mh, mi, mj, mk, c, ml int32
	var fS, fT, dk, bd, mm, fU, mn, mo, dl, dm, mp, fV, mq, mr, fW, fX int32
	var j, ms, mt, fY, dn, i, mu, fZ, mv, mw, f0, mx, f1, f2, do, dp int32
	var dq, my, mz, mA, mB, mC, mD, f3, mE, mF, b5, b6, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, f4, mO, mP, f5, mQ, mR, mS, mT, mU, mV, mW, mX int32
	var f6, mY, mZ, m0, dr, m1, f7, aH, z, m2, m3, be, m4, m5, m6, e int32
	var m7, f8, f9, ds, ar, m8, ga, m9, na, b7, nb, b8, nc, gb, nd, ne int32
	var nf, ng, nh, gc, ni, nj, aI, dt, nk, nl, nm, nn, no, np, nq, du int32
	var nr, ns, gd, nt, bf, ge, gf, nu, gg, nv, nw, nx, ny, nz, dv, nA int32
	var gh, nB, I, dw, nC, nD, nE, nF, gi, nG, gj, dx, nH, gk, nI, nJ int32
	var gl, gm, bg, nK, gn, gp, gq, gr, nL, nM, nN, nO, nP, nQ, gs, nR int32
	var nS, nT, nU, nV, dy, nW, gt, nX, nY, gu, dz, J, nZ, b9, n0, gv int32
	var n1, n2, n3, n4, n5, gw, n6, n7, aJ, dA, n8, n9, oa, ob, oc, od int32
	var oe, dB, of, og, gx, oh, bh, gy, gz, oi, gA, oj, ok, ol, om, on int32
	var dC, oo, gB, op, K, dD, oq, or, os, ot, gC, ou, gD, dE, ov, gE int32
	var ow, ox, gF, gG, bi, oy, gH, gI, gJ, gK, oz, oA, oB, oC, oD, oE int32
	var gL, oF, oG, oH, oI, oJ, gM, oK, S, gN, oL, oM, gO, oN, gP, gQ int32
	var dF, ca, cb, dG, oO, oP, oQ, oR, oS, oT, gR, oU, oV, cc, cd, oW int32
	var oX, oY, oZ, o0, o1, o2, o3, gS, o4, o5, gT, o6, o7, o8, o9, pa int32
	var pb, pc, pd, gU, pe, pf, pg, dH, ph, dI, pi, dJ, ce, gV, bj, cf int32
	var cg, gW, bk, ch, pj, ci, bl, gX, gY, gZ, ax, X, Y, Z, aa, C int32
	var ab, T, L, pk, g0, pl, g1, dK, bm, g2, cj, pm, dL, dM, g3, pn int32
	var po, g4, dN, g5, dO, pp, dP, bn, bo, g6, g7, pq, bp, g8, pr, g9 int32
	var ha, hb, hc, hd, he, ac, ad, ae, af, ag, ah, ai, aj, ak, ps, hf int32
	var pt, pu, pv, pw, px, hg, py, pz, aK, dQ, pA, pB, pC, pD, pE, pF int32
	var pG, dR, pH, pI, hh, pJ, bq, hi, hj, pK, hk, pL, pM, pN, pO, pP int32
	var dS, pQ, hl, pR, N, dT, pS, pT, pU, pV, hm, pW, hn, dU, pX, ho int32
	var pY, pZ, hp, hq, br, p0, hr, hs, ht, hu, p1, p2, p3, p4, p5, p6 int32
	var hv, p7, p8, p9, qa, qb, dV, dW, dX, dY, dZ, d0, d1, d2, d3, qc int32
	var hw, hx, hy, ck, cl, bs, d4, cm, cn, co, cp, cq, qd, qe, hz, qf int32
	var aL, hA, hB, qg, hC, qh, qi, qj, qk, ql, hD, qm, aM, qn, qo, qp int32
	var qq, qr, qs, qt, hE, qu, qv, qw, hF, hG, d5, qx, hH, qy, qz, qA int32
	var qB, qC, qD, qE, qF, qG, hI, qH, qI, qJ, qK, qL, qM, qN, qO, hJ int32
	var ay, aN, aO, aP, aQ, aR, az, aS, aT, qP, qQ, qR, qS, k, l, n int32
	var o, p, q, r, s, t, u, qT, qU, qV, qW, qX, qY, F, qZ, q0 int32
	var q1 int32
	var hK, q2, q3, hL, hM, hN, hO, hP, aU, bt, hQ, g, d6, hR, aV, q4 int64
	var d7, aW, v int64
	al = 0
	hK = 0
	hS = m.G1
	if hS == 2 {
		goto H
	}
	am = l0
	d8 = l1
	w = l2
	d9 = al
	ea = al
	eb = al
	ec = al
	O = al
	ed = al
	U = al
	hL = hK
	hM = hK
I:
	h7 = m.G1
	if h7 == 2 {
		goto J
	}
	h = al
K:
	ie = m.G1
	if ie == 0 {
		goto L
	}
	as = d8
	cs = d9
	at = ea
	au = eb
	P = ec
	aU = hL
	bt = hM
M:
	ig = m.G1
	if ig == 0 {
		goto N
	}
	cu = as
	cv = cs
	cw = ed
O:
	ik = m.G1
	em = 0
	if base.B2i32(ik == em)|base.B2i32(h == em) != 0 {
		goto P
	}
	er = cw
Q:
	iO = m.G1
	if iO == 0 {
		goto R
	}
	et = at
	eu = au
S:
	aY = cu
	aA = cv
	D = et
	A = eu
	f = er
j:
	iQ = m.G1
	if iQ != 0 {
		goto T
	}
	cy = base.B2i32(D&2 == 0)
U:
	iR = m.G1
	if iR == 0 {
		goto V
	}
	cB = cy
	cC = aA
W:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	eE = P
Y:
	by = cB
	Q = cC
	d = eE
m:
	jp = m.G1
	if jp == 0 {
		goto Z
	}
	bz = by
	g = aU
aa:
	jr = m.G1
	if jr == 0 {
		goto ab
	}
	bA = bz
ac:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 2) != 0 {
		goto ad
	}
	bJ = D
ae:
	kj = m.G1
	if kj == 0 {
		goto af
	}
	a3 = bA
ag:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(h == 3) != 0 {
		goto ah
	}
	cU = U
ai:
	lb = m.G1
	if lb == 0 {
		bX = a3
		bY = w
		bZ = Q
		b0 = bJ
		b1 = A
		b2 = O
		a8 = cU
		goto t
	}
	fn = a3
	cV = bJ
	av = cU
aj:
	lc = m.G1
	if lc == 0 {
		goto ak
	}
	bS = fn
	cY = cV
	ap = A
	aw = O
al:
	le = m.G1
	if le == 0 {
		goto am
	}
	c1 = bS
	c2 = Q
	c3 = cY
an:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(h == 4) != 0 {
		goto ao
	}
	fs = c3
ap:
	bV = c1
	aF = c2
	aq = fs
n:
	lk = m.G1
	if lk == 0 {
		goto aq
	}
	c5 = bV
	bW = w
	c6 = aF
	c7 = ap
ar:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(h == 5) != 0 {
		goto as
	}
	fx = av
at:
	bX = c5
	bY = bW
	bZ = c6
	b0 = aq
	b1 = c7
	b2 = aw
	a8 = fx
t:
	lr = m.G1
	if lr == 0 {
		goto au
	}
	fy = b2
av:
	fz = bX
	c8 = bY
	c9 = bZ
	da = b0
	db = b1
	dc = fy
	dd = a8
aw:
	ls = m.G1
	if ls == 0 {
		goto ax
	}
	fA = fz
	R = c8
	a9 = c9
	ba = da
	W = db
	de = dc
	B = dd
ay:
	lt = m.G1
	if lt != 0 {
		goto az
	}
	G = 0
aA:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(h == 6) != 0 {
		goto aB
	}
	b3 = de
aC:
	lx = m.G1
	if lx == 0 {
		goto aD
	}
	b4 = b3
aE:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(h == 7) != 0 {
		goto aF
	}
aG:
	mk = m.G1
	if mk == 0 {
		ay = G
		aN = R
		aO = a9
		aP = ba
		aQ = W
		aR = d
		az = b4
		aS = f
		aT = B
		aW = g
		goto k
	}
	c = b4
aH:
	ml = m.G1
	if ml == 0 {
		goto aI
	}
	dk = a9
	bd = ba
aJ:
	mm = m.G1
	if mm == 0 {
		goto aK
	}
	dm = dk
aL:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(h == 8) != 0 {
		goto aM
	}
	fW = bd
aN:
	fX = dm
	j = fW
aO:
	ms = m.G1
	if ms == 0 {
		goto aP
	}
	dn = fX
	i = W
aQ:
	mu = m.G1
	if mu == 0 {
		goto aR
	}
	dp = dn
	dq = f
aS:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(h == 9) != 0 {
		goto aT
	}
	f7 = dq
aU:
	aH = dp
	z = f7
l:
	m2 = m.G1
	if m2 == 0 {
		goto aV
	}
	be = R
aW:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(h == 10) != 0 {
		goto aX
	}
	e = aH
aY:
	m7 = m.G1
	if m7 == 0 {
		goto aZ
	}
	ds = G
	ar = be
a0:
	m8 = m.G1
	if m8 == 0 {
		goto a1
	}
	b7 = ds
a2:
	nb = m.G1
	if nb == 0 {
		goto a3
	}
	b8 = b7
a4:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(h == 11) != 0 {
		goto a5
	}
a6:
	nV = m.G1
	if nV == 0 {
		ay = b8
		aN = ar
		aO = e
		aP = j
		aQ = i
		aR = d
		az = c
		aS = z
		aT = B
		aW = g
		goto k
	}
	dy = b8
a7:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(h == 12) != 0 {
		goto a8
	}
	gu = B
a9:
	dz = dy
	J = gu
ba:
	nZ = m.G1
	if nZ == 0 {
		goto bb
	}
	b9 = dz
bc:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(h == 13) != 0 {
		goto bd
	}
be:
	oJ = m.G1
	if oJ == 0 {
		ay = b9
		aN = ar
		aO = e
		aP = j
		aQ = i
		aR = d
		az = c
		aS = z
		aT = J
		aW = g
		goto k
	}
	gM = b9
bf:
	oK = m.G1
	if oK == 0 {
		goto bg
	}
	ca = gM
	cb = ar
	dG = d
bh:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(h == 14) != 0 {
		goto bi
	}
	dI = dG
bj:
	pi = m.G1
	if pi == 0 {
		ax = ca
		X = cb
		Y = e
		Z = j
		aa = i
		C = dI
		ab = c
		T = z
		L = J
		goto b
	}
	dJ = ca
	ce = cb
	gV = e
	bj = j
	cf = i
	cg = dI
	gW = c
	bk = z
	ch = J
bk:
	pj = m.G1
	if pj == 0 {
		goto bl
	}
	gX = dJ
	gY = gV
	gZ = gW
bm:
	ax = gX
	X = ce
	Y = gY
	Z = bj
	aa = cf
	C = cg
	ab = gZ
	T = bk
	L = ch
b:
	pk = m.G1
	if pk == 0 {
		goto bn
	}
	ac = ax
	ad = X
	ae = Y
	af = Z
	ag = aa
	ah = C
	ai = ab
	aj = T
	ak = L
c:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(h == 15) != 0 {
		goto bo
	}
bp:
	qb = m.G1
	if qb == 0 {
		ay = ac
		aN = ad
		aO = ae
		aP = af
		aQ = ag
		aR = ah
		az = ai
		aS = aj
		aT = ak
		aW = g
		goto k
	}
	dV = ac
	dW = ad
	dX = ae
	dY = af
	dZ = ag
	d0 = ah
	d1 = ai
	d2 = aj
	d3 = ak
	d6 = g
u:
	qc = m.G1
	if qc == 0 {
		goto bq
	}
	hx = dX
	hy = d1
	hR = d6
br:
	ck = dV
	cl = dW
	bs = hx
	d4 = dY
	cm = dZ
	cn = d0
	co = hy
	cp = d2
	cq = d3
	aV = hR
v:
	qd = m.G1
	qe = m.G1
	if qe != 0 {
		goto bs
	}
	hz = *(*int32)(unsafe.Add(a, uint32(am)))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+17)))
	aL = hz
	hA = base.B2i32(qf&144 == 0)
bt:
	if hA != 0 {
		goto bu
	}
	hB = 1
bv:
	if hB != 0 {
		goto bw
	}
bx:
	qM = m.G1
	if qM == 0 {
		goto by
	}
w:
	qO = m.G1
	if qO != 0 {
		goto bz
	}
	hJ = bs
bA:
	ay = hJ
	aN = cl
	aO = bs
	aP = aL
	aQ = cm
	aR = cn
	az = co
	aS = cp
	aT = cq
	aW = aV
k:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(h == 17) != 0 {
		goto bB
	}
bC:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(h == 18) != 0 {
		goto bD
	}
o:
	m.StepsLeft = b
	return
H:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 56
	hW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(E)))
	hY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	h5 = *(*int32)(unsafe.Add(a, uint32(E)+36))
	q2 = *(*int64)(unsafe.Add(a, uint32(E)+40))
	q3 = *(*int64)(unsafe.Add(a, uint32(E)+48))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	am = hX
	d8 = h6
	w = hY
	d9 = hZ
	ea = h0
	eb = h1
	ec = h2
	O = h3
	ed = h4
	U = h5
	hL = q2
	hM = q3
	goto I
a:
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = u
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 4
	qY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = am
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = t
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = bt
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 56
	m.StepsLeft = b
	return
J:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	h = id
	goto K
L:
	hN = 1
	ee = *(*int32)(unsafe.Add(a, uint32(w)))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ee)+16)))
	ef = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+16)))
	hO = hN<<(uint(base.I64_extend_i32_u(cr))%64) | hN<<(uint(base.I64_extend_i32_u(eg))%64)
	hP = hO & -6148914691236517206
	if hP != 0 {
		goto o
	}
	as = cr
	cs = base.B2i32(cr&2 == 0)
	at = eg
	au = ef
	P = ee
	aU = hP
	bt = hO
	goto M
N:
	if cs != 0 {
		goto bE
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	ih = base.B2i32(eh != 1)
	if eh == 1 {
		ii = *(*int32)(unsafe.Add(a, uint32(P)+12))
		aY = as
		aA = ih
		D = at
		A = au
		f = ii
		goto j
	}
bE:
	ei = 0
	aX = base.B2i32(as&16 == ei)
	if aX == ei {
		goto bF
	}
	el = 0
	ct = as & 1
	if ct != 0 {
		aY = ct
		aA = aX
		D = at
		A = au
		f = el
		goto j
	}
	cu = ct
	cv = aX
	cw = el
	goto O
bF:
	ej = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ij = base.B2i32(as&1024 == 0)
	if as&1024 == 0 {
		aY = ij
		aA = aX
		D = at
		A = au
		f = ej
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(P)))
	aY = ek
	aA = aX
	D = at
	A = au
	f = ej + ek
	goto j
P:
	il = m.G1
	if il == 2 {
		goto bG
	}
	bu = P
	bv = 1
bH:
	is = m.G1
	it = m.G1
	if it == 2 {
		goto bI
	}
	eo = 0
bJ:
	if base.B2i32(is == 0)|base.B2i32(eo == 0) != 0 {
		goto bK
	}
	ep = bv
bL:
	iC = m.G1
	if iC == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iN = m.G1
	if iN == 1 {
		k = cu
		l = w
		n = cv
		o = at
		p = au
		q = P
		r = O
		s = cw
		t = U
		v = aU
		u = 0
		goto a
	}
	er = cx
	goto Q
bG:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 8
	ip = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(en)))
	ir = *(*int32)(unsafe.Add(a, uint32(en)+4))
	bu = iq
	bv = ir
	goto bH
bN:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bu
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = bv
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 8
	cx = 0
	goto p
bI:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	eo = iz
	goto bJ
bK:
	m.StepsLeft = b - 1
	iA = Fn1596(m, bu, bv)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto bN
	}
	ep = iA
	goto bL
bM:
	if ep != 0 {
		iD = *(*int32)(unsafe.Add(a, uint32(bu)+12))
		cx = iD
		goto p
	}
	cx = 0
	goto p
R:
	es = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(es)+16)))
	et = iP
	eu = es
	goto S
T:
	cy = aY
	goto U
V:
	if cy != 0 {
		goto bO
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	iS = base.B2i32(ev != 1)
	if ev == 1 {
		iT = *(*int32)(unsafe.Add(a, uint32(A)+12))
		by = iS
		Q = aA
		d = iT
		goto m
	}
bO:
	cz = D & 65535
	ew = 0
	aZ = base.B2i32(D&16 == ew)
	if aZ == ew {
		goto bP
	}
	cA = cz & 1
	if cA != 0 {
		dV = cA
		dW = w
		dX = aZ
		dY = D
		dZ = A
		d0 = P
		d1 = O
		d2 = f
		d3 = U
		d6 = aU
		goto u
	}
	cB = cA
	cC = aZ
	goto W
bP:
	ex = *(*int32)(unsafe.Add(a, uint32(A)+12))
	iU = base.B2i32(cz&1024 == 0)
	if cz&1024 == 0 {
		by = iU
		Q = aZ
		d = ex
		goto m
	}
	ey = *(*int32)(unsafe.Add(a, uint32(A)))
	by = ey
	Q = aZ
	d = ex + ey
	goto m
X:
	iW = m.G1
	if iW == 2 {
		goto bQ
	}
	bw = A
	bx = 1
bR:
	i3 = m.G1
	i4 = m.G1
	if i4 == 2 {
		goto bS
	}
	eA = 0
bT:
	if base.B2i32(i3 == 0)|base.B2i32(eA == 0) != 0 {
		goto bU
	}
	eB = bx
bV:
	jd = m.G1
	if jd == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eD = 1
	jo = m.G1
	if jo == eD {
		k = cB
		l = w
		n = cC
		o = D
		p = A
		q = P
		r = O
		s = f
		t = U
		v = aU
		u = eD
		goto a
	}
	eE = cD
	goto Y
bQ:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 8
	i0 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	bw = i1
	bx = i2
	goto bR
bX:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = 0
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bw
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = bx
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 8
	cD = 0
	goto q
bS:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	eA = ja
	goto bT
bU:
	m.StepsLeft = b - 1
	jb = Fn1596(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto bX
	}
	eB = jb
	goto bV
bW:
	if eB != 0 {
		je = *(*int32)(unsafe.Add(a, uint32(bw)+12))
		cD = je
		goto q
	}
	cD = 0
	goto q
Z:
	jq = base.B2i32(d <= 0)
	if d <= 0 {
		dV = jq
		dW = w
		dX = Q
		dY = D
		dZ = A
		d0 = d
		d1 = O
		d2 = f
		d3 = U
		d6 = aU
		goto u
	}
	hQ = bt & -281474976776194
	bz = base.B2i32(hQ != 0)
	g = hQ
	goto aa
ab:
	if bz != 0 {
		fn = bz
		cV = D
		av = U
		goto aj
	}
	js = *(*int32)(unsafe.Add(a, uint32(w)))
	bA = js
	goto ac
ad:
	a0 = 0
	ju = m.G1
	if ju == 2 {
		goto bY
	}
	x = bA
	eF = a0
	eG = a0
	cE = a0
	bB = a0
bZ:
	jE = m.G1
	if jE == 2 {
		goto b0
	}
	cF = a0
b1:
	jL = m.G1
	if jL == 0 {
		goto b2
	}
	an = eF
	bC = eG
b3:
	jM = m.G1
	if jM == 0 {
		goto b4
	}
	aB = bC
	bD = cE
b5:
	jO = m.G1
	if jO == 0 {
		goto b6
	}
	bE = bD
	bF = bB
b7:
	jQ = m.G1
	eL = 0
	if base.B2i32(jQ == eL)|base.B2i32(cF == eL) != 0 {
		goto b8
	}
	cH = an
b9:
	jT = m.G1
	if jT == 0 {
		goto ca
	}
	eP = cH
	eQ = aB
cb:
	bG = eP
	bH = eQ
	cI = bE
	cJ = bF
x:
	jZ = m.G1
	if jZ == 0 {
		goto cc
	}
	bI = bG
	eR = bH
	eS = cI
	cK = cJ
cd:
	j2 = m.G1
	if j2 == 0 {
		goto ce
	}
cf:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(cF == 1) != 0 {
		goto cg
	}
	eU = cK
ch:
	eV = eU
ci:
	j8 = m.G1
	if j8 == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ki = m.G1
	if ki == 1 {
		k = bA
		l = w
		n = Q
		o = D
		p = A
		q = d
		r = O
		s = f
		t = U
		v = g
		u = 2
		goto a
	}
	bJ = aC
	goto ae
bY:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 20
	jy = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(a1)))
	jA = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	jD = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	x = jz
	eF = jD
	eG = jA
	cE = jB
	bB = jC
	goto bZ
y:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = e0
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = x
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = eY
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = eZ
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 20
	aC = 0
	goto d
b0:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	cF = jK
	goto b1
b2:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	an = eH
	bC = base.B2i32(eH&18 == 0)
	goto b3
b4:
	if bC != 0 {
		bI = an
		eR = bC
		eS = cE
		cK = bB
		goto cd
	}
	jN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aB = jN
	bD = base.B2i32(an&1024 == 0)
	goto b5
b6:
	if bD != 0 {
		bG = an
		bH = aB
		cI = bD
		cJ = bB
		goto x
	}
	cG = 0
	jP = *(*int32)(unsafe.Add(a, uint32(x)))
	eI = jP + aB
	if eI <= cG {
		goto ck
	}
	eK = eI
cl:
	bE = eK
	bF = cG
	goto b7
ck:
	eJ = 1
	if an&16 == 0 {
		bG = an
		bH = aB
		cI = eJ
		cJ = cG
		goto x
	}
	eK = eJ
	goto cl
b8:
	eM = 1
	m.StepsLeft = b - 1
	jR = Fn1645(m, x, bE, eM)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == eM {
		eW = an
		eX = aB
		eY = bE
		eZ = bF
		e0 = 0
		goto y
	}
	cH = jR
	goto b9
ca:
	if cH != 0 {
		eV = bF
		goto ci
	}
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if eN != 0 {
		goto cm
	}
cn:
	jW = *(*int32)(unsafe.Add(a, uint32(x)))
	jX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eO = jW + jX
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = eO
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	eP = jY & -1537
	eQ = eO
	goto cb
cm:
	jU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	base.MemoryFill(m, jU+jV, int32(0), eN)
	goto cn
cc:
	j0 = bG | 16
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(j0)
	if bH != 0 {
		j1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aC = j1
		goto d
	}
	aC = 0
	goto d
ce:
	eT = 514
	if bI&eT != eT {
		goto co
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if j3 == 1 {
		j4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aC = j4
		goto d
	}
co:
	if bI&1 == 0 {
		goto cf
	}
	aC = 0
	goto d
cg:
	cL = 1
	m.StepsLeft = b - 1
	j6 = Fn1596(m, x, cL)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == cL {
		eW = bI
		eX = eR
		eY = eS
		eZ = cK
		e0 = cL
		goto y
	}
	eU = j6
	goto ch
cj:
	aC = eV
	goto d
af:
	kk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = kk
	goto ag
ah:
	a4 = 0
	km = m.G1
	if km == 2 {
		goto cp
	}
	y = a3
	e1 = a4
	e2 = a4
	cM = a4
	bK = a4
cq:
	kw = m.G1
	if kw == 2 {
		goto cr
	}
	cN = a4
cs:
	kD = m.G1
	if kD == 0 {
		goto ct
	}
	ao = e1
	bL = e2
cu:
	kE = m.G1
	if kE == 0 {
		goto cv
	}
	aD = bL
	bM = cM
cw:
	kG = m.G1
	if kG == 0 {
		goto cx
	}
	bN = bM
	bO = bK
cy:
	kI = m.G1
	e7 = 0
	if base.B2i32(kI == e7)|base.B2i32(cN == e7) != 0 {
		goto cz
	}
	cP = ao
cA:
	kL = m.G1
	if kL == 0 {
		goto cB
	}
	fb = cP
	fc = aD
cC:
	bP = fb
	bQ = fc
	cQ = bN
	cR = bO
z:
	kR = m.G1
	if kR == 0 {
		goto cD
	}
	bR = bP
	fd = bQ
	fe = cQ
	cS = cR
cE:
	kU = m.G1
	if kU == 0 {
		goto cF
	}
cG:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(cN == 1) != 0 {
		goto cH
	}
	fg = cS
cI:
	fh = fg
cJ:
	k0 = m.G1
	if k0 == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	la = m.G1
	if la == 1 {
		k = a3
		l = w
		n = Q
		o = bJ
		p = A
		q = d
		r = O
		s = f
		t = U
		v = g
		u = 3
		goto a
	}
	cU = aE
	goto ai
cp:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 20
	kq = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(a5)))
	ks = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	kv = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	y = kr
	e1 = kv
	e2 = ks
	cM = kt
	bK = ku
	goto cq
A:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = fm
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = y
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = fl
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 20
	aE = 0
	goto e
cr:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	cN = kC
	goto cs
ct:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	ao = e3
	bL = base.B2i32(e3&18 == 0)
	goto cu
cv:
	if bL != 0 {
		bR = ao
		fd = bL
		fe = cM
		cS = bK
		goto cE
	}
	kF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aD = kF
	bM = base.B2i32(ao&1024 == 0)
	goto cw
cx:
	if bM != 0 {
		bP = ao
		bQ = aD
		cQ = bM
		cR = bK
		goto z
	}
	cO = 0
	kH = *(*int32)(unsafe.Add(a, uint32(y)))
	e4 = kH + aD
	if e4 <= cO {
		goto cL
	}
	e6 = e4
cM:
	bN = e6
	bO = cO
	goto cy
cL:
	e5 = 1
	if ao&16 == 0 {
		bP = ao
		bQ = aD
		cQ = e5
		cR = cO
		goto z
	}
	e6 = e5
	goto cM
cz:
	e8 = 1
	m.StepsLeft = b - 1
	kJ = Fn1645(m, y, bN, e8)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == e8 {
		fi = ao
		fj = aD
		fk = bN
		fl = bO
		fm = 0
		goto A
	}
	cP = kJ
	goto cA
cB:
	if cP != 0 {
		fh = bO
		goto cJ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if e9 != 0 {
		goto cN
	}
cO:
	kO = *(*int32)(unsafe.Add(a, uint32(y)))
	kP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fa = kO + kP
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fa
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	fb = kQ & -1537
	fc = fa
	goto cC
cN:
	kM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	base.MemoryFill(m, kM+kN, int32(0), e9)
	goto cO
cD:
	kS = bP | 16
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(kS)
	if bQ != 0 {
		kT = *(*int32)(unsafe.Add(a, uint32(y)+8))
		aE = kT
		goto e
	}
	aE = 0
	goto e
cF:
	ff = 514
	if bR&ff != ff {
		goto cP
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	if kV == 1 {
		kW = *(*int32)(unsafe.Add(a, uint32(y)+8))
		aE = kW
		goto e
	}
cP:
	if bR&1 == 0 {
		goto cG
	}
	aE = 0
	goto e
cH:
	cT = 1
	m.StepsLeft = b - 1
	kY = Fn1596(m, y, cT)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == cT {
		fi = bR
		fj = fd
		fk = fe
		fl = cS
		fm = cT
		goto A
	}
	fg = kY
	goto cI
cK:
	aE = fh
	goto e
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	ld = base.B2i32(bt&281474976776193 != 0)
	if bt&281474976776193 != 0 {
		fA = ld
		R = w
		a9 = Q
		ba = cV
		W = cW
		de = O
		B = av
		goto ay
	}
	cX = 0
	bS = base.B2i32(cW == cX)
	cY = cX
	ap = cW
	aw = cX
	goto al
am:
	if bS != 0 {
		bV = bS
		aF = Q
		aq = cY
		goto n
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+16)))
	bU = 514
	lf = base.B2i32(bT&bU != bU)
	if bT&bU != bU {
		cZ = lf
		goto B
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+18)))
	fp = base.B2i32(fo != 1)
	if fo != 1 {
		cZ = fp
		goto B
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bV = bT
	aF = fp
	aq = lg
	goto n
B:
	fq = 0
	c0 = bT & 1
	if c0 != 0 {
		bV = c0
		aF = cZ
		aq = fq
		goto n
	}
	c1 = c0
	c2 = cZ
	c3 = fq
	goto an
ao:
	fr = 1
	m.StepsLeft = b - 1
	li = Fn1596(m, ap, fr)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == fr {
		k = c1
		l = w
		n = c2
		o = c3
		p = ap
		q = d
		r = aw
		s = f
		t = av
		v = g
		u = 4
		goto a
	}
	fs = li
	goto ap
aq:
	V = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ll = base.B2i32(V == 0)
	if V == 0 {
		fz = ll
		c8 = V
		c9 = aF
		da = aq
		db = ap
		dc = aw
		dd = av
		goto aw
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+16)))
	ft = 514
	if a7&ft != ft {
		goto cQ
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(V)+18)))
	lm = base.B2i32(fu != 1)
	if fu == 1 {
		ln = *(*int32)(unsafe.Add(a, uint32(V)+8))
		bX = lm
		bY = V
		bZ = aF
		b0 = aq
		b1 = a7
		b2 = aw
		a8 = ln
		goto t
	}
cQ:
	fv = 0
	c4 = a7 & 1
	if c4 != 0 {
		ac = fv
		ad = V
		ae = c4
		af = aq
		ag = a7
		ah = d
		ai = aw
		aj = f
		ak = av
		goto c
	}
	c5 = fv
	bW = V
	c6 = c4
	c7 = a7
	goto ar
as:
	fw = 1
	m.StepsLeft = b - 1
	lp = Fn1596(m, bW, fw)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == fw {
		k = c5
		l = bW
		n = c6
		o = aq
		p = c7
		q = d
		r = aw
		s = f
		t = av
		v = g
		u = 5
		goto a
	}
	fx = lp
	goto at
au:
	if a8 != 0 {
		dJ = bX
		ce = bY
		gV = bZ
		bj = b0
		cf = b1
		cg = d
		gW = b2
		bk = f
		ch = a8
		goto bk
	}
	fy = 0
	goto av
ax:
	ac = 0
	ad = c8
	ae = c9
	af = da
	ag = db
	ah = d
	ai = dc
	aj = f
	ak = dd
	goto c
az:
	G = fA
	goto aA
aB:
	m.StepsLeft = b - 1
	lv = Fn1716(m, W)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		k = G
		l = R
		n = a9
		o = ba
		p = W
		q = d
		r = de
		s = f
		t = B
		v = g
		u = 6
		goto a
	}
	b3 = lv
	goto aC
aD:
	if b3 != 0 {
		c = b3
		goto aH
	}
	b4 = 0
	goto aE
aF:
	fB = 0
	lz = m.G1
	if lz == 2 {
		goto cR
	}
	aG = am
	df = fB
cS:
	lG = m.G1
	if lG == 2 {
		goto cT
	}
	dg = fB
cU:
	lN = m.G1
	lO = m.G1
	if lO != 0 {
		goto cV
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aG)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+17)))
	bb = fD
	fE = base.B2i32(lP&144 == 0)
cW:
	if fE != 0 {
		goto cX
	}
	fF = 1
cY:
	if fF != 0 {
		goto cZ
	}
c0:
	lU = m.G1
	if lU == 0 {
		goto c1
	}
c2:
	dh = bb
c3:
	lW = m.G1
	if lW == 0 {
		goto c4
	}
	H = aG
	di = dh
c5:
	lY = m.G1
	if lY == 0 {
		goto c6
	}
	dj = di
c7:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(dg == 1) != 0 {
		goto c8
	}
c9:
	l8 = m.G1
	if l8 == 0 {
		goto da
	}
f:
	mj = m.G1
	if mj == 1 {
		k = G
		l = R
		n = a9
		o = ba
		p = W
		q = d
		r = b4
		s = f
		t = B
		v = g
		u = 7
		goto a
	}
	goto aG
cR:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 8
	lD = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(fC)))
	lF = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	aG = lE
	df = lF
	goto cS
C:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = fQ
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fO
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = fP
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 8
	goto f
cT:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	dg = lM
	goto cU
cV:
	bb = df
	fE = df
	goto cW
cX:
	fF = lN
	goto cY
cZ:
	lQ = m.G1
	fG = 0
	if base.B2i32(lQ == fG)|base.B2i32(dg == fG) != 0 {
		goto db
	}
dc:
	lS = m.G1
	if lS == 0 {
		goto dd
	}
	goto c0
db:
	m.StepsLeft = b - 1
	Fn1649(m, bb)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		fO = aG
		fP = bb
		fQ = 0
		goto C
	}
	goto dc
dd:
	lT = *(*int32)(unsafe.Add(a, uint32(aG)))
	dh = lT
	goto c3
c1:
	lV = 1
	*(*uint16)(unsafe.Add(a, uint32(bb)+16)) = uint16(lV)
	goto c2
c4:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = 7
	fH = *(*int32)(unsafe.Add(a, uint32(dh)+20))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+83)))
	H = fH
	di = lX
	goto c5
c6:
	if di != 0 {
		goto f
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+84)))
	if lZ != 0 {
		goto f
	}
	l3 = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+83)) = uint8(l3)
	l4 = *(*int32)(unsafe.Add(a, uint32(H)+220))
	if 0 < l4 {
		goto de
	}
df:
	fI = 0
	*(*uint16)(unsafe.Add(a, uint32(H)+332)) = uint16(fI)
	l5 = *(*int32)(unsafe.Add(a, uint32(H)+328))
	*(*int32)(unsafe.Add(a, uint32(H)+328)) = l5 + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(H)+288))
	if fJ == fI {
		goto f
	}
	dj = fJ
	goto c7
de:
	*(*int32)(unsafe.Add(a, uint32(H)+320)) = 1
	goto df
c8:
	m.StepsLeft = b - 1
	Fn1644(m, dj, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	fK = 1
	l7 = m.G1
	if l7 == fK {
		fO = H
		fP = dj
		fQ = fK
		goto C
	}
	goto c9
da:
	fL = *(*int32)(unsafe.Add(a, uint32(H)+288))
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = 7
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+164))
	if fM == 0 {
		goto f
	}
	bc = fM
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = 7
	l9 = *(*int32)(unsafe.Add(a, uint32(bc)+40))
	*(*int32)(unsafe.Add(a, uint32(bc)+40)) = l9 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(bc)+164))
	if fN != 0 {
		bc = fN
		goto dg
	}
	goto f
aI:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	fT = 514
	dk = base.B2i32(fS&fT != fT)
	bd = fS
	goto aJ
aK:
	if dk != 0 {
		goto dh
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	mn = base.B2i32(fU != 1)
	if fU == 1 {
		mo = *(*int32)(unsafe.Add(a, uint32(c)+8))
		fX = mn
		j = mo
		goto aO
	}
dh:
	dl = bd & 1
	if dl != 0 {
		ac = G
		ad = R
		ae = dl
		af = bd
		ag = W
		ah = d
		ai = c
		aj = f
		ak = B
		goto c
	}
	dm = dl
	goto aL
aM:
	fV = 1
	m.StepsLeft = b - 1
	mq = Fn1596(m, c, fV)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == fV {
		k = G
		l = R
		n = dm
		o = bd
		p = W
		q = d
		r = c
		s = f
		t = B
		v = g
		u = 8
		goto a
	}
	fW = mq
	goto aN
aP:
	mt = base.B2i32(j == 0)
	if j == 0 {
		ac = G
		ad = R
		ae = mt
		af = j
		ag = W
		ah = d
		ai = c
		aj = f
		ak = B
		goto c
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	dn = base.B2i32(fY&2 == 0)
	i = fY
	goto aQ
aR:
	if dn != 0 {
		goto di
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	mv = base.B2i32(fZ != 1)
	if fZ == 1 {
		mw = *(*int32)(unsafe.Add(a, uint32(c)+12))
		aH = mv
		z = mw
		goto l
	}
di:
	if i&16 != 0 {
		goto dj
	}
	f2 = 0
	do = i & 1
	if do != 0 {
		aH = do
		z = f2
		goto l
	}
	dp = do
	dq = f2
	goto aS
dj:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mx = base.B2i32(i&1024 == 0)
	if i&1024 == 0 {
		aH = mx
		z = f0
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = f1
	z = f0 + f1
	goto l
aT:
	mz = m.G1
	if mz == 2 {
		goto dk
	}
	b5 = c
	b6 = 1
dl:
	mG = m.G1
	mH = m.G1
	if mH == 2 {
		goto dm
	}
	f4 = 0
dn:
	if base.B2i32(mG == 0)|base.B2i32(f4 == 0) != 0 {
		goto do
	}
	f5 = b6
dp:
	mQ = m.G1
	if mQ == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m1 = m.G1
	if m1 == 1 {
		k = G
		l = R
		n = dp
		o = j
		p = i
		q = d
		r = c
		s = dq
		t = B
		v = g
		u = 9
		goto a
	}
	f7 = dr
	goto aU
dk:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 8
	mD = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = *(*int32)(unsafe.Add(a, uint32(f3)))
	mF = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	b5 = mE
	b6 = mF
	goto dl
dr:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = 0
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = b5
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = b6
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 8
	dr = 0
	goto r
dm:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	f4 = mN
	goto dn
do:
	m.StepsLeft = b - 1
	mO = Fn1596(m, b5, b6)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		goto dr
	}
	f5 = mO
	goto dp
dq:
	if f5 != 0 {
		mR = *(*int32)(unsafe.Add(a, uint32(b5)+12))
		dr = mR
		goto r
	}
	dr = 0
	goto r
aV:
	m3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	be = m3
	goto aW
aX:
	m.StepsLeft = b - 1
	m5 = Fn1716(m, be)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		k = G
		l = be
		n = aH
		o = j
		p = i
		q = d
		r = c
		s = z
		t = B
		v = g
		u = 10
		goto a
	}
	e = m5
	goto aY
aZ:
	if e == 0 {
		ac = G
		ad = be
		ae = e
		af = j
		ag = i
		ah = d
		ai = c
		aj = z
		ak = B
		goto c
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	f9 = 514
	ds = base.B2i32(f8&f9 != f9)
	ar = f8
	goto a0
a1:
	if ds != 0 {
		goto ds
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m9 = base.B2i32(ga != 1)
	if ga == 1 {
		na = *(*int32)(unsafe.Add(a, uint32(e)+8))
		dz = m9
		J = na
		goto ba
	}
ds:
	b7 = base.B2i32(ar&1 == 0)
	goto a2
a3:
	if b7 != 0 {
		dy = b7
		goto a7
	}
	b8 = e
	goto a4
a5:
	gb = 0
	nd = m.G1
	if nd == 2 {
		goto dt
	}
	aI = am
	dt = gb
du:
	nk = m.G1
	if nk == 2 {
		goto dv
	}
	du = gb
dw:
	nr = m.G1
	ns = m.G1
	if ns != 0 {
		goto dx
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aI)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+17)))
	bf = gd
	ge = base.B2i32(nt&144 == 0)
dy:
	if ge != 0 {
		goto dz
	}
	gf = 1
dA:
	if gf != 0 {
		goto dB
	}
dC:
	ny = m.G1
	if ny == 0 {
		goto dD
	}
dE:
	dv = bf
dF:
	nA = m.G1
	if nA == 0 {
		goto dG
	}
	I = aI
	dw = dv
dH:
	nC = m.G1
	if nC == 0 {
		goto dI
	}
	dx = dw
dJ:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(du == 1) != 0 {
		goto dK
	}
dL:
	nJ = m.G1
	if nJ == 0 {
		goto dM
	}
g:
	nU = m.G1
	if nU == 1 {
		k = b8
		l = ar
		n = e
		o = j
		p = i
		q = d
		r = c
		s = z
		t = B
		v = g
		u = 11
		goto a
	}
	goto a6
dt:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 8
	nh = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(nh)))
	ni = *(*int32)(unsafe.Add(a, uint32(gc)))
	nj = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	aI = ni
	dt = nj
	goto du
D:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = gr
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gp
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = gq
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 8
	goto g
dv:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	du = nq
	goto dw
dx:
	bf = dt
	ge = dt
	goto dy
dz:
	gf = nr
	goto dA
dB:
	nu = m.G1
	gg = 0
	if base.B2i32(nu == gg)|base.B2i32(du == gg) != 0 {
		goto dN
	}
dO:
	nw = m.G1
	if nw == 0 {
		goto dP
	}
	goto dC
dN:
	m.StepsLeft = b - 1
	Fn1649(m, bf)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		gp = aI
		gq = bf
		gr = 0
		goto D
	}
	goto dO
dP:
	nx = *(*int32)(unsafe.Add(a, uint32(aI)))
	dv = nx
	goto dF
dD:
	nz = 1
	*(*uint16)(unsafe.Add(a, uint32(bf)+16)) = uint16(nz)
	goto dE
dG:
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = 7
	gh = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+83)))
	I = gh
	dw = nB
	goto dH
dI:
	if dw != 0 {
		goto g
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+84)))
	if nD != 0 {
		goto g
	}
	nE = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+83)) = uint8(nE)
	nF = *(*int32)(unsafe.Add(a, uint32(I)+220))
	if 0 < nF {
		goto dQ
	}
dR:
	gi = 0
	*(*uint16)(unsafe.Add(a, uint32(I)+332)) = uint16(gi)
	nG = *(*int32)(unsafe.Add(a, uint32(I)+328))
	*(*int32)(unsafe.Add(a, uint32(I)+328)) = nG + 1
	gj = *(*int32)(unsafe.Add(a, uint32(I)+288))
	if gj == gi {
		goto g
	}
	dx = gj
	goto dJ
dQ:
	*(*int32)(unsafe.Add(a, uint32(I)+320)) = 1
	goto dR
dK:
	m.StepsLeft = b - 1
	Fn1644(m, dx, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	gk = 1
	nI = m.G1
	if nI == gk {
		gp = I
		gq = dx
		gr = gk
		goto D
	}
	goto dL
dM:
	gl = *(*int32)(unsafe.Add(a, uint32(I)+288))
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = 7
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+164))
	if gm == 0 {
		goto g
	}
	bg = gm
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = 7
	nK = *(*int32)(unsafe.Add(a, uint32(bg)+40))
	*(*int32)(unsafe.Add(a, uint32(bg)+40)) = nK + 1
	gn = *(*int32)(unsafe.Add(a, uint32(bg)+164))
	if gn != 0 {
		bg = gn
		goto dS
	}
	goto g
a8:
	gt = 1
	m.StepsLeft = b - 1
	nX = Fn1596(m, e, gt)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == gt {
		k = dy
		l = ar
		n = e
		o = j
		p = i
		q = d
		r = c
		s = z
		t = B
		v = g
		u = 12
		goto a
	}
	gu = nX
	goto a9
bb:
	if J != 0 {
		gM = dz
		goto bf
	}
	b9 = e
	goto bc
bd:
	gv = 0
	n1 = m.G1
	if n1 == 2 {
		goto dT
	}
	aJ = am
	dA = gv
dU:
	n8 = m.G1
	if n8 == 2 {
		goto dV
	}
	dB = gv
dW:
	of = m.G1
	og = m.G1
	if og != 0 {
		goto dX
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+17)))
	bh = gx
	gy = base.B2i32(oh&144 == 0)
dY:
	if gy != 0 {
		goto dZ
	}
	gz = 1
d0:
	if gz != 0 {
		goto d1
	}
d2:
	om = m.G1
	if om == 0 {
		goto d3
	}
d4:
	dC = bh
d5:
	oo = m.G1
	if oo == 0 {
		goto d6
	}
	K = aJ
	dD = dC
d7:
	oq = m.G1
	if oq == 0 {
		goto d8
	}
	dE = dD
d9:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(dB == 1) != 0 {
		goto ea
	}
eb:
	ox = m.G1
	if ox == 0 {
		goto ec
	}
h:
	oI = m.G1
	if oI == 1 {
		k = b9
		l = ar
		n = e
		o = j
		p = i
		q = d
		r = c
		s = z
		t = J
		v = g
		u = 13
		goto a
	}
	goto be
dT:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 8
	n5 = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(n5)))
	n6 = *(*int32)(unsafe.Add(a, uint32(gw)))
	n7 = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	aJ = n6
	dA = n7
	goto dU
E:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = gK
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gI
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = gJ
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 8
	goto h
dV:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	dB = oe
	goto dW
dX:
	bh = dA
	gy = dA
	goto dY
dZ:
	gz = of
	goto d0
d1:
	oi = m.G1
	gA = 0
	if base.B2i32(oi == gA)|base.B2i32(dB == gA) != 0 {
		goto ed
	}
ee:
	ok = m.G1
	if ok == 0 {
		goto ef
	}
	goto d2
ed:
	m.StepsLeft = b - 1
	Fn1649(m, bh)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		gI = aJ
		gJ = bh
		gK = 0
		goto E
	}
	goto ee
ef:
	ol = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dC = ol
	goto d5
d3:
	on = 1
	*(*uint16)(unsafe.Add(a, uint32(bh)+16)) = uint16(on)
	goto d4
d6:
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = 7
	gB = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+83)))
	K = gB
	dD = op
	goto d7
d8:
	if dD != 0 {
		goto h
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(K)+84)))
	if or != 0 {
		goto h
	}
	os = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+83)) = uint8(os)
	ot = *(*int32)(unsafe.Add(a, uint32(K)+220))
	if 0 < ot {
		goto eg
	}
eh:
	gC = 0
	*(*uint16)(unsafe.Add(a, uint32(K)+332)) = uint16(gC)
	ou = *(*int32)(unsafe.Add(a, uint32(K)+328))
	*(*int32)(unsafe.Add(a, uint32(K)+328)) = ou + 1
	gD = *(*int32)(unsafe.Add(a, uint32(K)+288))
	if gD == gC {
		goto h
	}
	dE = gD
	goto d9
eg:
	*(*int32)(unsafe.Add(a, uint32(K)+320)) = 1
	goto eh
ea:
	m.StepsLeft = b - 1
	Fn1644(m, dE, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	gE = 1
	ow = m.G1
	if ow == gE {
		gI = K
		gJ = dE
		gK = gE
		goto E
	}
	goto eb
ec:
	gF = *(*int32)(unsafe.Add(a, uint32(K)+288))
	*(*int32)(unsafe.Add(a, uint32(gF)+12)) = 7
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+164))
	if gG == 0 {
		goto h
	}
	bi = gG
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = 7
	oy = *(*int32)(unsafe.Add(a, uint32(bi)+40))
	*(*int32)(unsafe.Add(a, uint32(bi)+40)) = oy + 1
	gH = *(*int32)(unsafe.Add(a, uint32(bi)+164))
	if gH != 0 {
		bi = gH
		goto ei
	}
	goto h
bg:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if S&2 == 0 {
		goto ej
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	oL = base.B2i32(gN != 1)
	if gN == 1 {
		oM = *(*int32)(unsafe.Add(a, uint32(e)+12))
		ax = oL
		X = S
		Y = e
		Z = j
		aa = i
		C = oM
		ab = c
		T = z
		L = J
		goto b
	}
ej:
	if S&16 != 0 {
		goto ek
	}
	gQ = 0
	dF = S & 1
	if dF != 0 {
		ax = dF
		X = S
		Y = e
		Z = j
		aa = i
		C = gQ
		ab = c
		T = z
		L = J
		goto b
	}
	ca = dF
	cb = S
	dG = gQ
	goto bh
ek:
	gO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	oN = base.B2i32(S&1024 == 0)
	if S&1024 == 0 {
		ax = oN
		X = S
		Y = e
		Z = j
		aa = i
		C = gO
		ab = c
		T = z
		L = J
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = gP
	X = S
	Y = e
	Z = j
	aa = i
	C = gO + gP
	ab = c
	T = z
	L = J
	goto b
bi:
	oP = m.G1
	if oP == 2 {
		goto el
	}
	cc = e
	cd = 1
em:
	oW = m.G1
	oX = m.G1
	if oX == 2 {
		goto en
	}
	gS = 0
eo:
	if base.B2i32(oW == 0)|base.B2i32(gS == 0) != 0 {
		goto ep
	}
	gT = cd
eq:
	o6 = m.G1
	if o6 == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ph = m.G1
	if ph == 1 {
		k = ca
		l = cb
		n = e
		o = j
		p = i
		q = dG
		r = c
		s = z
		t = J
		v = g
		u = 14
		goto a
	}
	dI = dH
	goto bj
el:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 8
	oT = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(oT)))
	oU = *(*int32)(unsafe.Add(a, uint32(gR)))
	oV = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	cc = oU
	cd = oV
	goto em
es:
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = 0
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 4
	pd = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = cc
	*(*int32)(unsafe.Add(a, uint32(gU)+4)) = cd
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + 8
	dH = 0
	goto s
en:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 4
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	gS = o3
	goto eo
ep:
	m.StepsLeft = b - 1
	o4 = Fn1596(m, cc, cd)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		goto es
	}
	gT = o4
	goto eq
er:
	if gT != 0 {
		o7 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
		dH = o7
		goto s
	}
	dH = 0
	goto s
bl:
	ci = 0
	if bk == ci {
		goto et
	}
	bl = 0
	if bj == bl {
		ac = bl
		ad = ce
		ae = bl
		af = bj
		ag = cf
		ah = cg
		ai = ci
		aj = bk
		ak = ch
		goto c
	}
	gX = bl
	gY = bl
	gZ = ci
	goto bm
et:
	ax = dJ
	X = ce
	Y = 0
	Z = bj
	aa = cf
	C = cg
	ab = ci
	T = bk
	L = ch
	goto b
bn:
	g0 = base.B2i32(C <= T)
	if g0 == 0 {
		goto eu
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	g1 = X
	dK = 1
	bm = Z
	g2 = aa
	cj = T
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if pm == pl {
		goto ew
	}
ex:
	dP = 1
	bn = bm + dP
	bo = cj + dP
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto ez
	}
	g6 = 1
	g7 = bo - g6
	pq = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	if pq < -64 {
		bn = bn + g6
		bo = g7
		goto ey
	}
	bp = g7
eA:
	g8 = bo - 2
	pr = base.B2i32(C < bp)
	if C < bp {
		g1 = bp
		dK = dK + dP
		bm = bn
		g2 = bo
		cj = g8
		goto ev
	}
	g9 = pr
	ha = bp
	hb = 0
	hc = bn
	hd = bo
	he = g8
eB:
	ck = g9
	cl = ha
	bs = Y
	d4 = hc
	cm = hd
	cn = C
	co = ab
	cp = he
	cq = L
	aV = base.I64_extend_i32_u(hb)
	goto v
eu:
	ck = g0
	cl = X
	bs = Y
	d4 = Z
	cm = aa
	cn = C
	co = ab
	cp = T
	cq = L
	aV = 0
	goto v
ew:
	if C != 0 {
		goto eC
	}
eD:
	dO = 0
eE:
	pp = base.B2i32(dO == 0)
	if dO == 0 {
		g9 = pp
		ha = g1
		hb = dK
		hc = bm
		hd = g2
		he = cj
		goto eB
	}
	goto ex
eC:
	dL = bm
	dM = L
	g3 = C
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	po = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	g4 = pn - po
	if g4 != 0 {
		dO = g4
		goto eE
	}
	dN = 1
	g5 = g3 - dN
	if g5 != 0 {
		dL = dL + dN
		dM = dM + dN
		g3 = g5
		goto eF
	}
	goto eD
ez:
	bp = cj
	goto eA
bo:
	hf = 0
	pt = m.G1
	if pt == 2 {
		goto eG
	}
	aK = am
	dQ = hf
eH:
	pA = m.G1
	if pA == 2 {
		goto eI
	}
	dR = hf
eJ:
	pH = m.G1
	pI = m.G1
	if pI != 0 {
		goto eK
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aK)))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+17)))
	bq = hh
	hi = base.B2i32(pJ&144 == 0)
eL:
	if hi != 0 {
		goto eM
	}
	hj = 1
eN:
	if hj != 0 {
		goto eO
	}
eP:
	pO = m.G1
	if pO == 0 {
		goto eQ
	}
eR:
	dS = bq
eS:
	pQ = m.G1
	if pQ == 0 {
		goto eT
	}
	N = aK
	dT = dS
eU:
	pS = m.G1
	if pS == 0 {
		goto eV
	}
	dU = dT
eW:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(dR == 1) != 0 {
		goto eX
	}
eY:
	pZ = m.G1
	if pZ == 0 {
		goto eZ
	}
i:
	qa = m.G1
	if qa == 1 {
		k = ac
		l = ad
		n = ae
		o = af
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		v = g
		u = 15
		goto a
	}
	goto bp
eG:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 8
	px = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(px)))
	py = *(*int32)(unsafe.Add(a, uint32(hg)))
	pz = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	aK = py
	dQ = pz
	goto eH
F:
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = hu
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 4
	p6 = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hs
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = ht
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 8
	goto i
eI:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	dR = pG
	goto eJ
eK:
	bq = dQ
	hi = dQ
	goto eL
eM:
	hj = pH
	goto eN
eO:
	pK = m.G1
	hk = 0
	if base.B2i32(pK == hk)|base.B2i32(dR == hk) != 0 {
		goto e0
	}
e1:
	pM = m.G1
	if pM == 0 {
		goto e2
	}
	goto eP
e0:
	m.StepsLeft = b - 1
	Fn1649(m, bq)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		hs = aK
		ht = bq
		hu = 0
		goto F
	}
	goto e1
e2:
	pN = *(*int32)(unsafe.Add(a, uint32(aK)))
	dS = pN
	goto eS
eQ:
	pP = 1
	*(*uint16)(unsafe.Add(a, uint32(bq)+16)) = uint16(pP)
	goto eR
eT:
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = 7
	hl = *(*int32)(unsafe.Add(a, uint32(dS)+20))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+83)))
	N = hl
	dT = pR
	goto eU
eV:
	if dT != 0 {
		goto i
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(N)+84)))
	if pT != 0 {
		goto i
	}
	pU = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+83)) = uint8(pU)
	pV = *(*int32)(unsafe.Add(a, uint32(N)+220))
	if 0 < pV {
		goto e3
	}
e4:
	hm = 0
	*(*uint16)(unsafe.Add(a, uint32(N)+332)) = uint16(hm)
	pW = *(*int32)(unsafe.Add(a, uint32(N)+328))
	*(*int32)(unsafe.Add(a, uint32(N)+328)) = pW + 1
	hn = *(*int32)(unsafe.Add(a, uint32(N)+288))
	if hn == hm {
		goto i
	}
	dU = hn
	goto eW
e3:
	*(*int32)(unsafe.Add(a, uint32(N)+320)) = 1
	goto e4
eX:
	m.StepsLeft = b - 1
	Fn1644(m, dU, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	ho = 1
	pY = m.G1
	if pY == ho {
		hs = N
		ht = dU
		hu = ho
		goto F
	}
	goto eY
eZ:
	hp = *(*int32)(unsafe.Add(a, uint32(N)+288))
	*(*int32)(unsafe.Add(a, uint32(hp)+12)) = 7
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+164))
	if hq == 0 {
		goto i
	}
	br = hq
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 7
	p0 = *(*int32)(unsafe.Add(a, uint32(br)+40))
	*(*int32)(unsafe.Add(a, uint32(br)+40)) = p0 + 1
	hr = *(*int32)(unsafe.Add(a, uint32(br)+164))
	if hr != 0 {
		br = hr
		goto e5
	}
	goto i
bq:
	hw = 0
	hx = hw
	hy = hw
	hR = 1
	goto br
bs:
	aL = d4
	hA = am
	goto bt
bu:
	hB = qd
	goto bv
bw:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(h == 16) != 0 {
		goto e6
	}
e7:
	qL = m.G1
	if qL == 0 {
		goto w
	}
	goto bx
e6:
	hC = 0
	qh = m.G1
	if qh == 2 {
		goto e8
	}
	aM = aL
	d7 = aV
e9:
	qn = m.G1
	if qn == 2 {
		goto fa
	}
	hE = hC
fb:
	qu = m.G1
	qv = m.G1
	if qv != 0 {
		goto fc
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+17)))
	hF = base.B2i32(qw&144 == 0)
fd:
	if hF != 0 {
		goto fe
	}
	hG = 1
ff:
	d5 = 0
	qx = m.G1
	if base.B2i32(qx == d5)|base.B2i32(hE == d5) != 0 {
		goto fg
	}
	hH = d5
fh:
	if hH != 0 {
		goto fi
	}
fj:
	qz = m.G1
	if qz == 0 {
		goto fk
	}
G:
	qK = m.G1
	if qK == 1 {
		k = ck
		l = cl
		n = bs
		o = aL
		p = cm
		q = cn
		r = co
		s = cp
		t = cq
		v = aV
		u = 16
		goto a
	}
	goto e7
e8:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 12
	ql = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = *(*int32)(unsafe.Add(a, uint32(hD)))
	q4 = *(*int64)(unsafe.Add(a, uint32(hD)+4))
	aM = qm
	d7 = q4
	goto e9
fl:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 4
	qG = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = aM
	*(*int64)(unsafe.Add(a, uint32(hI)+4)) = d7
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 12
	goto G
fa:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	hE = qt
	goto fb
fc:
	hF = hC
	goto fd
fe:
	hG = qu
	goto ff
fg:
	hH = hG
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn1649(m, aM)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		goto fl
	}
	goto fj
fk:
	qA = 4
	*(*uint16)(unsafe.Add(a, uint32(aM)+16)) = uint16(qA)
	*(*int64)(unsafe.Add(a, uint32(aM))) = d7
	goto G
by:
	qN = 4
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(qN)
	*(*int64)(unsafe.Add(a, uint32(aL))) = aV
	goto w
bz:
	hJ = ck
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn1706(m, az)
	a = m.M
	b = m.StepsLeft
	qQ = m.G1
	if qQ == 1 {
		k = ay
		l = aN
		n = aO
		o = aP
		p = aQ
		q = aR
		r = az
		s = aS
		t = aT
		v = aW
		u = 17
		goto a
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn1706(m, ay)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		k = ay
		l = aN
		n = aO
		o = aP
		p = aQ
		q = aR
		r = az
		s = aS
		t = aT
		v = aW
		u = 18
		goto a
	}
	goto o
	goto o
}
func Fn2579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, eM, eN, eO, eP, eQ, E, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var at, au, d, cK, bM, cL, z, A, x, e0, e1, e2, e3, e4, e5, e6 int32
	var f, e7, e8, cM, e9, a4, a5, fa, cN, fb, cO, bN, fc, fd, fe, ff int32
	var fg, a6, fh, fi, fj, fk, a7, ab, cP, cQ, fl, fm, fn, fo, fp, fq int32
	var fr, bO, fs, ft, a8, g, fu, fv, a9, fw, cR, fx, cS, fy, fz, fA int32
	var fB, fC, cT, bP, fD, fE, aD, fF, cU, fG, fH, cV, fI, cW, fJ, fK int32
	var cX, fL, cY, cZ, bQ, fM, fN, fO, fP, c0, c1, c2, fQ, fR, fS, fT int32
	var fU, fV, ba, fW, fX, fY, bb, fZ, bR, f0, bS, f1, f2, c3, b, f3 int32
	var f4, f5, f6, f7, f8, bc, O, av, f9, bd, ga, be, aE, gb, c4, gc int32
	var gd, c5, ge, aF, gf, c6, c7, bT, c8, gg, c9, da, bf, db, gh, bg int32
	var gi, bU, bV, gj, dc, dd, gk, gl, F, bh, gm, de, df, bi, bj, gn int32
	var dg, dh, gp, bW, di, bX, bY, bZ, b0, gq, dj, gr, gs, dk, gt, gu int32
	var dl, v, b1, e, b2, gv, dm, b3, ac, gw, gx, gy, dn, do, dp, dq int32
	var b4, b5, b6, gz, gA, gB, gC, gD, gE, dr, gF, gG, bk, bl, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, ds, gP, gQ, dt, gR, gS, gT, gU, gV, gW int32
	var gX, gY, du, gZ, g0, g1, b7, g2, dv, aG, aH, h, g3, dw, bm, aI int32
	var g4, dx, dy, g5, aw, aJ, aK, g6, dz, g7, g8, g9, ha, hb, hc, bn int32
	var hd, he, hf, ad, b8, bo, hg, hh, hi, hj, hk, hl, hm, hn, ho, dA int32
	var hp, hq, aL, hr, dB, hs, ht, hu, hv, hw, hx, hy, hz, hA, bp, hB int32
	var hC, hD, hE, hF, hG, b9, hH, hI, dC, dD, dE, ca, cb, hJ, dF, cc int32
	var i, P, B, hK, ax, hL, dG, dH, dI, hM, hN, aM, aN, Q, hO, dJ int32
	var hP, hQ, hR, bq, hS, dK, br, hT, dL, cd, hU, hV, hW, G, hX, hY int32
	var aO, hZ, ce, dM, bs, C, dN, dO, cf, R, dP, cg, ch, h0, dQ, dR int32
	var ci, dS, dT, cj, y, dU, dV, ck, bt, bu, bv, h1, dW, cl, S, h2 int32
	var h3, h4, dX, dY, dZ, d0, cm, cn, co, h5, h6, h7, h8, h9, ia, d1 int32
	var ib, ic, bw, bx, id, ie, ig, ih, ii, ij, ik, il, d2, im, in, d3 int32
	var io, ip, iq, ir, is, it, iu, iv, d4, iw, ix, iy, cp, iz, d5, ay int32
	var az, ae, iA, T, cq, cr, af, aA, ag, ah, iB, iC, iD, aP, aQ, iE int32
	var d6, iF, iG, iH, by, iI, d7, bz, iJ, d8, bA, iK, iL, iM, bB, iN int32
	var d9, bC, ai, aj, ak, al, am, an, iO, iP, ea, eb, bD, iQ, iR, iS int32
	var aR, aS, aT, aB, ao, aU, aC, iT, cs, ec, ed, ee, ef, eg, eh, U int32
	var V, W, X, H, I, J, iU, iV, ei, ej, ek, Y, bE, bF, iW, el int32
	var em, iX, ct, en, cu, cv, cw, cx, iY, eo, iZ, i0, ep, i1, i2, eq int32
	var w, cy, ap, aV, i3, er, cz, aq, i4, i5, i6, es, et, eu, ev, cA int32
	var cB, cC, i7, i8, i9, ja, jb, jc, ew, jd, je, bG, bH, jf, jg, jh int32
	var ji, jj, jk, jl, jm, ex, jn, jo, ey, jp, jq, jr, js, jt, ju, jv int32
	var jw, ez, jx, jy, jz, cD, jA, eA, aW, aX, K, jB, jC, eB, eC, jD int32
	var cE, cF, eD, eE, jE, jF, jG, jH, jI, jJ, bI, jK, jL, jM, ar, cG int32
	var bJ, jN, jO, jP, jQ, jR, jS, jT, jU, jV, eF, jW, jX, aY, jY, eG int32
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, bK, j8, j9, ka, kb, kc, kd int32
	var ke, j, k, l, n, o, p, q, r, s, t, kf, kg, kh, ki, kj int32
	var kk, L, kl, km, kn int32
	var ko, eH, kp, eI, aZ, kq, eJ, kr, a0, cH, D, ks, eK, cI, Z, bL int64
	var a1, a2, as, a3, N, kt, eL, cJ, u int64
	aa = 0
	eM = m.G1
	if eM == 2 {
		goto x
	}
	at = l0
	au = l1
	d = l2
	cK = aa
	bM = aa
	cL = aa
	z = aa
	A = aa
	x = aa
	eH = 0
y:
	e0 = m.G1
	if e0 == 2 {
		goto z
	}
	f = aa
A:
	e7 = m.G1
	if e7 == 0 {
		goto B
	}
	a4 = cK
	a5 = cL
	aZ = eH
C:
	fa = m.G1
	if a5 != 0 {
		goto D
	}
	cN = 1
E:
	if cN != 0 {
		goto F
	}
	bS = a4
G:
	f1 = m.G1
	if f1 == 0 {
		goto H
	}
	c3 = bS
I:
	b = c3
J:
	f3 = m.G1
	if f3 == 0 {
		goto K
	}
	bc = at
	O = bM
	av = a5
L:
	f9 = m.G1
	if f9 == 0 {
		goto M
	}
	bd = bc
N:
	ga = m.G1
	if ga == 0 {
		goto O
	}
	be = bd
	aE = au
	a0 = aZ
P:
	gb = m.G1
	if aE != 0 {
		goto Q
	}
	c4 = 1
R:
	if c4 != 0 {
		goto S
	}
	bT = be
	c8 = aE
T:
	gg = m.G1
	if gg == 0 {
		goto U
	}
	bU = bT
	bV = c8
	cH = a0
V:
	gj = m.G1
	if gj == 0 {
		goto W
	}
	dc = bU
	dd = bV
	D = cH
X:
	gk = m.G1
	if gk == 0 {
		goto Y
	}
	F = dc
	bh = dd
Z:
	gm = m.G1
	if gm == 0 {
		goto aa
	}
	bi = bh
	bj = av
ab:
	gn = m.G1
	if gn == 0 {
		goto ac
	}
	bY = bi
	bZ = O
	b0 = bj
ad:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 2) != 0 {
		goto ae
	}
	dk = bZ
af:
	gt = m.G1
	if gt == 0 {
		goto ag
	}
	dl = F
ah:
	v = dl
	b1 = bY
	e = dk
	b2 = b0
m:
	gv = m.G1
	if gv == 0 {
		goto ai
	}
	b3 = b1
	ac = b2
aj:
	gw = m.G1
	if gw == 0 {
		goto ak
	}
	b5 = b3
	b6 = ac
al:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 3) != 0 {
		goto am
	}
	dv = b5
an:
	aG = v
	aH = b6
	h = dv
d:
	g3 = m.G1
	if g3 == 0 {
		goto ao
	}
	bm = aG
	aI = aH
ap:
	g4 = m.G1
	if g4 == 0 {
		goto aq
	}
	aw = bm
	aJ = z
	aK = A
ar:
	g6 = m.G1
	if aJ != 0 {
		goto as
	}
	dz = 1
at:
	if dz != 0 {
		goto au
	}
av:
	hG = m.G1
	if hG == 0 {
		goto aw
	}
	dD = aw
	dE = aJ
ax:
	ca = dD
	cb = dE
n:
	hJ = m.G1
	if hJ != 0 {
		goto ay
	}
	dF = h
az:
	cc = ca
	i = dF
	P = cb
	B = aK
o:
	hK = m.G1
	if hK == 0 {
		goto aA
	}
	aM = cc
	aN = h
	Q = x
aB:
	hO = m.G1
	if aN != 0 {
		goto aC
	}
	dJ = 1
aD:
	if dJ != 0 {
		goto aE
	}
	br = aN
aF:
	hT = m.G1
	if hT == 0 {
		goto aG
	}
	cd = aM
	Z = D
aH:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(f == 6) != 0 {
		goto aI
	}
	G = P
aJ:
	hX = m.G1
	if hX == 0 {
		goto aK
	}
	y = cd
	dU = br
	dV = e
	ck = i
	bt = G
	bu = B
	bv = Q
	bL = Z
aL:
	h1 = m.G1
	if h1 == 0 {
		goto aM
	}
	cl = dU
	S = dV
aN:
	h2 = m.G1
	if h2 == 0 {
		goto aO
	}
	cn = cl
	co = ck
aP:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 7) != 0 {
		goto aQ
	}
	d5 = cn
aR:
	ay = y
	az = co
	ae = d5
e:
	iA = m.G1
	if iA == 0 {
		goto aS
	}
	T = ay
	cq = ae
	cr = S
	af = az
	aA = bt
	ag = bu
	ah = bv
	a1 = bL
p:
	iB = m.G1
	if iB == 0 {
		goto aT
	}
	aP = cq
	aQ = cr
aU:
	iE = m.G1
	if aQ != 0 {
		goto aV
	}
	d6 = 1
aW:
	if d6 != 0 {
		goto aX
	}
	bz = aQ
aY:
	iJ = m.G1
	if iJ == 0 {
		goto aZ
	}
	bA = aP
	a2 = a1
a0:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(f == 9) != 0 {
		goto a1
	}
	bB = aA
a2:
	iN = m.G1
	if bB != 0 {
		goto a3
	}
	d9 = 1
a4:
	if d9 == 0 {
		aR = T
		aS = bA
		aT = bz
		aB = af
		ao = bB
		aU = ag
		aC = ah
		a3 = a2
		goto f
	}
	bC = T
	ai = bA
	aj = bz
	ak = af
	al = bB
	am = ag
	an = ah
	as = a2
i:
	iO = m.G1
	if iO == 0 {
		goto a5
	}
	bD = bC
a6:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(f == 10) != 0 {
		goto a7
	}
a8:
	iS = m.G1
	if iS == 0 {
		U = bD
		V = ai
		W = aj
		X = ak
		H = al
		I = am
		J = an
		N = as
		goto b
	}
	aR = bD
	aS = ai
	aT = aj
	aB = ak
	ao = al
	aU = am
	aC = an
	a3 = as
f:
	iT = m.G1
	if iT == 0 {
		goto a9
	}
	eg = aR
	eh = aS
ba:
	U = eg
	V = eh
	W = aT
	X = aB
	H = ao
	I = aU
	J = aC
	N = a3
b:
	iU = m.G1
	if iU == 0 {
		goto bb
	}
	Y = U
	bE = V
	bF = X
bc:
	iW = m.G1
	if iW == 0 {
		goto bd
	}
	cv = bE
	cw = W
	cx = bF
be:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(f == 11) != 0 {
		goto bf
	}
	ep = cw
bg:
	i1 = m.G1
	if i1 == 0 {
		goto bh
	}
	eq = Y
bi:
	w = eq
	cy = cv
	ap = ep
	aV = cx
q:
	i3 = m.G1
	if i3 == 0 {
		goto bj
	}
	cz = cy
	aq = d
bk:
	i4 = m.G1
	if i4 == 0 {
		goto bl
	}
	cB = cz
	cC = aq
bm:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 12) != 0 {
		goto bn
	}
	eA = cB
bo:
	aW = w
	aX = cC
	K = eA
g:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto bp
	}
	if ap == 0 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eC = eB + K
	jD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cE = eC
	cF = eB
	eD = base.B2i32(uint32(eC) < uint32(jD))
bq:
	if eD != 0 {
		goto br
	}
	eE = 1
bs:
	if eE != 0 {
		goto bt
	}
bu:
	kd = m.G1
	if kd == 0 {
		goto bv
	}
c:
	m.StepsLeft = c
	return
x:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 44
	eQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(E)))
	eS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(E)+24))
	ko = *(*int64)(unsafe.Add(a, uint32(E)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(E)+36))
	eY = *(*int32)(unsafe.Add(a, uint32(E)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	at = eR
	au = eZ
	d = eS
	cK = eT
	bM = eU
	cL = eV
	z = eW
	A = eX
	x = eY
	eH = ko
	goto y
a:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = t
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(L)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = s
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 44
	m.StepsLeft = c
	return
z:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	f = e6
	goto A
B:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	kp = int64(*(*uint16)(unsafe.Add(a, uint32(e8)+16)))
	eI = int64(1) << (uint(kp) % 64) & -6148914691236517206
	if eI != 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(at)+8))
	e9 = int32(*(*int16)(unsafe.Add(a, uint32(cM)+16)))
	a4 = cM
	a5 = base.B2i32(e9 < 0)
	aZ = eI
	goto C
D:
	cN = fa
	goto E
F:
	fb = m.G1
	cO = 0
	if base.B2i32(fb == cO)|base.B2i32(f == cO) != 0 {
		goto bw
	}
	bR = a4
bx:
	f0 = m.G1
	if f0 == 0 {
		b = bR
		goto J
	}
	bS = bR
	goto G
bw:
	bN = 0
	fc = m.G1
	if fc == 2 {
		goto by
	}
	a7 = at
	ab = 36
	cP = bN
	cQ = bN
bz:
	fl = m.G1
	if fl == 2 {
		goto bA
	}
	bO = bN
bB:
	fs = m.G1
	if fs == 0 {
		goto bC
	}
	a8 = cP
	g = cQ
bD:
	fu = m.G1
	if fu == 0 {
		goto bE
	}
	a9 = a7
bF:
	fw = m.G1
	if a9 != 0 {
		goto bG
	}
	cR = 1
bH:
	if cR != 0 {
		goto bI
	}
bJ:
	fA = m.G1
	if fA == 0 {
		goto bK
	}
r:
	fC = m.G1
	if fC == 0 {
		goto bL
	}
	bP = a9
bM:
	fD = m.G1
	if fD == 0 {
		goto bN
	}
	aD = a8
bO:
	fF = m.G1
	if aD != 0 {
		goto bP
	}
	cU = 1
bQ:
	if cU != 0 {
		goto bR
	}
	cX = aD
bS:
	fL = m.G1
	if fL == 0 {
		goto bT
	}
	cZ = cX
bU:
	bQ = cZ
bV:
	fM = m.G1
	if fM == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fZ = m.G1
	if fZ == 1 {
		j = at
		k = au
		l = d
		n = a4
		o = bM
		p = a5
		q = z
		r = A
		s = x
		u = aZ
		t = 0
		goto a
	}
	bR = bb
	goto bx
by:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 16
	fg = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(a6)))
	fi = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = fh
	ab = fi
	cP = fk
	cQ = fj
	goto bz
s:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = c2
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = c0
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = c1
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 16
	bb = 0
	goto h
bA:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bO = fr
	goto bB
bC:
	ft = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = base.B2i32(0 < ab)
	g = ft
	goto bD
bE:
	if a8 != 0 {
		bP = a7
		goto bM
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	a9 = base.B2i32(fv&144 == 0)
	goto bF
bG:
	cR = fw
	goto bH
bI:
	fx = m.G1
	cS = 0
	if base.B2i32(fx == cS)|base.B2i32(bO == cS) != 0 {
		goto bX
	}
bY:
	fz = m.G1
	if fz == 0 {
		goto r
	}
	goto bJ
bX:
	m.StepsLeft = c - 1
	Fn1649(m, g)
	a = m.M
	c = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		c0 = a9
		c1 = a8
		c2 = 0
		goto s
	}
	goto bY
bK:
	fB = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(fB)
	goto r
bL:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cT
	bb = cT
	goto h
bN:
	fE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = base.B2i32(ab <= fE)
	goto bO
bP:
	cU = fF
	goto bQ
bR:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(bO == 1) != 0 {
		goto bZ
	}
	cW = aD
b0:
	fJ = m.G1
	if fJ == 0 {
		goto b1
	}
	cX = cW
	goto bS
bZ:
	m.StepsLeft = c - 1
	fH = Fn1645(m, g, ab, 0)
	a = m.M
	c = m.StepsLeft
	cV = 1
	fI = m.G1
	if fI == cV {
		c0 = bP
		c1 = aD
		c2 = cV
		goto s
	}
	cW = fH
	goto b0
b1:
	fK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bQ = fK
	goto bV
bT:
	cY = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cY
	cZ = cY
	goto bU
bW:
	fN = 32768
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = fO
	if bQ == 0 {
		goto b2
	}
	if ab != 0 {
		goto b3
	}
b4:
	fP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = fP
	goto h
b2:
	bb = 0
	goto h
b3:
	base.MemoryFill(m, bQ, int32(0), ab)
	goto b4
H:
	f2 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	c3 = f2
	goto I
K:
	f4 = base.B2i32(b == 0)
	if b == 0 {
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(at)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f8
	bc = base.B2i32(au != 1)
	O = f5
	av = f4
	goto L
M:
	if bc != 0 {
		dc = bc
		dd = au
		D = aZ
		goto X
	}
	bd = base.B2i32(O == 0)
	goto N
O:
	if bd != 0 {
		bU = bd
		bV = au
		cH = aZ
		goto V
	}
	kq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eJ = kq + 1
	kr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	be = 1
	aE = base.B2i32(uint64(eJ) < uint64(kr))
	a0 = eJ
	goto P
Q:
	c4 = gb
	goto R
S:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 1) != 0 {
		goto b5
	}
	aF = be
b6:
	gf = m.G1
	if gf == 0 {
		goto b7
	}
	c7 = aE
b8:
	bT = aF
	c8 = c7
	goto T
b5:
	m.StepsLeft = c - 1
	gd = Fn1597(m, b, 1)
	a = m.M
	c = m.StepsLeft
	c5 = 1
	ge = m.G1
	if ge == c5 {
		j = be
		k = aE
		l = d
		n = b
		o = O
		p = av
		q = z
		r = A
		s = x
		u = a0
		t = c5
		goto a
	}
	aF = gd
	goto b6
b7:
	c6 = base.B2i32(aF <= 0)
	if aF <= 0 {
		U = aF
		V = c6
		W = O
		X = av
		H = z
		I = A
		J = x
		N = a0
		goto b
	}
	c7 = c6
	goto b8
U:
	c9 = bT + 1
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da + bf
	db = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gh = 44
	*(*uint8)(unsafe.Add(a, uint32(db+da))) = uint8(gh)
	bg = c9 - bf
	gi = base.B2i32(uint32(bf) < uint32(bg))
	if uint32(bf) < uint32(bg) {
		c9 = bg
		goto b9
	}
	U = bg
	V = gi
	W = O
	X = db
	H = z
	I = A
	J = x
	N = a0
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	U = bU
	V = bV
	W = O
	X = av
	H = z
	I = A
	J = x
	N = cH
	goto b
Y:
	gl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = gl
	bh = base.B2i32(O == 0)
	goto Z
aa:
	if bh != 0 {
		y = F
		dU = bh
		dV = O
		ck = av
		bt = z
		bu = A
		bv = x
		bL = D
		goto aL
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(F)+16)))
	df = 514
	bi = de
	bj = base.B2i32(de&df != df)
	goto ab
ac:
	if bj != 0 {
		bW = bj
		goto t
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	dh = base.B2i32(dg != 1)
	if dg != 1 {
		bW = dh
		goto t
	}
	gp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	v = F
	b1 = bi
	e = gp
	b2 = dh
	goto m
t:
	di = 0
	bX = bi & 1
	if bX != 0 {
		v = F
		b1 = bX
		e = di
		b2 = bW
		goto m
	}
	bY = bX
	bZ = di
	b0 = bW
	goto ad
ae:
	dj = 1
	m.StepsLeft = c - 1
	gr = Fn1596(m, F, dj)
	a = m.M
	c = m.StepsLeft
	gs = m.G1
	if gs == dj {
		j = F
		k = bY
		l = d
		n = b
		o = bZ
		p = b0
		q = z
		r = A
		s = x
		u = D
		t = 2
		goto a
	}
	dk = gr
	goto af
ag:
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = gu
	goto ah
ai:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(v)+16)))
	b3 = base.B2i32(dm&2 == 0)
	ac = dm
	goto aj
ak:
	if b3 != 0 {
		goto ca
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+18)))
	if gx == 1 {
		gy = *(*int32)(unsafe.Add(a, uint32(v)+12))
		aG = v
		aH = ac
		h = gy
		goto d
	}
ca:
	if ac&16 != 0 {
		goto cb
	}
	dq = 0
	b4 = ac & 1
	if b4 != 0 {
		aG = v
		aH = b4
		h = dq
		goto d
	}
	b5 = dq
	b6 = b4
	goto al
cb:
	dn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	do = base.B2i32(ac&1024 == 0)
	if ac&1024 == 0 {
		aG = v
		aH = do
		h = dn
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = dp
	aH = do
	h = dn + dp
	goto d
am:
	gA = m.G1
	if gA == 2 {
		goto cc
	}
	bk = v
	bl = 1
cd:
	gH = m.G1
	gI = m.G1
	if gI == 2 {
		goto ce
	}
	ds = 0
cf:
	if base.B2i32(gH == 0)|base.B2i32(ds == 0) != 0 {
		goto cg
	}
	dt = bl
ch:
	gR = m.G1
	if gR == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g2 = m.G1
	if g2 == 1 {
		j = v
		k = b5
		l = d
		n = b
		o = e
		p = b6
		q = z
		r = A
		s = x
		u = D
		t = 3
		goto a
	}
	dv = b7
	goto an
cc:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 8
	gE = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(dr)))
	gG = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	bk = gF
	bl = gG
	goto cd
cj:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = 0
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bk
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = bl
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 8
	b7 = 0
	goto j
ce:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ds = gO
	goto cf
cg:
	m.StepsLeft = c - 1
	gP = Fn1596(m, bk, bl)
	a = m.M
	c = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto cj
	}
	dt = gP
	goto ch
ci:
	if dt != 0 {
		gS = *(*int32)(unsafe.Add(a, uint32(bk)+12))
		b7 = gS
		goto j
	}
	b7 = 0
	goto j
ao:
	dw = 0
	bm = base.B2i32(e == dw)
	aI = dw
	goto ap
aq:
	if bm != 0 {
		cc = bm
		i = aI
		P = z
		B = A
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dy = dx + h
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = dy
	aJ = base.B2i32(uint32(dy) < uint32(g5))
	aK = dx
	goto ar
as:
	dz = g6
	goto at
au:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 4) != 0 {
		goto ck
	}
cl:
	hF = m.G1
	if hF == 0 {
		ca = aw
		cb = aJ
		goto n
	}
	goto av
ck:
	g8 = m.G1
	if g8 == 2 {
		goto cm
	}
	ad = b
	b8 = e
	bo = h
	eK = 0
cn:
	hg = m.G1
	if hg != 0 {
		goto co
	}
	cI = base.I64_extend_i32_s(bo)
cp:
	hh = m.G1
	hi = m.G1
	if hi == 2 {
		goto cq
	}
	dA = 0
cr:
	if base.B2i32(hh == 0)|base.B2i32(dA == 0) != 0 {
		goto cs
	}
	aL = bo
ct:
	hr = m.G1
	dB = 0
	if base.B2i32(hr == dB)&base.B2i32(dB < aL) != 0 {
		goto cu
	}
u:
	hE = m.G1
	if hE == 1 {
		j = aw
		k = h
		l = d
		n = b
		o = e
		p = aI
		q = aJ
		r = aK
		s = x
		u = D
		t = 4
		goto a
	}
	goto cl
cm:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 20
	hc = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(bn)))
	he = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ks = *(*int64)(unsafe.Add(a, uint32(bn)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ad = hd
	b8 = hf
	bo = he
	eK = ks
	goto cn
cv:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = 0
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ad
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(bp)+12)) = cI
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 20
	goto u
co:
	cI = eK
	goto cp
cq:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	dA = ho
	goto cr
cs:
	m.StepsLeft = c - 1
	hp = Fn1597(m, ad, cI)
	a = m.M
	c = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto cv
	}
	aL = hp
	goto ct
cu:
	if aL != 0 {
		goto cw
	}
cx:
	hu = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aL + hu
	goto u
cw:
	hs = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	base.MemoryCopy(m, hs+ht, b8, aL)
	goto cx
aw:
	b9 = base.B2i32(h == 0)
	if h == 0 {
		cc = aw
		i = aI
		P = b9
		B = aK
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	hH = base.B2i32(h == 0)
	if h == 0 {
		ca = hH
		cb = b9
		goto n
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = aK + hI
	base.MemoryCopy(m, dC, e, h)
	dD = dC
	dE = b9
	goto ax
ay:
	dF = aI
	goto az
aA:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dG = base.B2i32(i != hL)
	if dG == 0 {
		goto cy
	}
	dI = b + 32
	if ax != 0 {
		T = ax
		cq = dG
		cr = e
		af = i
		aA = P
		ag = B
		ah = dI
		a1 = D
		goto p
	}
	hM = *(*int32)(unsafe.Add(a, _consts[47]))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = hN
	aN = hM
	Q = dI
	goto aB
cy:
	dH = base.B2i32(ax == 0)
	if ax == 0 {
		U = ax
		V = dH
		W = e
		X = i
		H = P
		I = B
		J = x
		N = D
		goto b
	}
	T = ax
	cq = dH
	cr = e
	af = i
	aA = P
	ag = B
	ah = b + 32
	a1 = D
	goto p
aC:
	dJ = hO
	goto aD
aE:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(f == 5) != 0 {
		goto cz
	}
	bq = aN
cA:
	hS = m.G1
	if bq != 0 {
		goto cB
	}
	dK = 1
cC:
	if dK == 0 {
		bC = aM
		ai = bq
		aj = e
		ak = i
		al = P
		am = B
		an = Q
		as = D
		goto i
	}
	br = bq
	goto aF
cz:
	m.StepsLeft = c - 1
	hQ = Fn1587(m)
	a = m.M
	c = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		j = aM
		k = aN
		l = d
		n = b
		o = e
		p = i
		q = P
		r = B
		s = Q
		u = D
		t = 5
		goto a
	}
	bq = hQ
	goto cA
cB:
	dK = hS
	goto cC
aG:
	dL = aM<<2 + 4
	cd = dL
	Z = base.I64_extend_i32_u(dL)
	goto aH
aI:
	m.StepsLeft = c - 1
	hV = Fn1588(m, Z)
	a = m.M
	c = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		j = cd
		k = br
		l = d
		n = b
		o = e
		p = i
		q = P
		r = B
		s = Q
		u = Z
		t = 6
		goto a
	}
	G = hV
	goto aJ
aK:
	hY = base.B2i32(G == 0)
	if G == 0 {
		bC = hY
		ai = br
		aj = e
		ak = i
		al = G
		am = B
		an = Q
		as = Z
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hZ = base.B2i32(aO < 2)
	if aO < 2 {
		aR = hZ
		aS = aO
		aT = e
		aB = i
		ao = G
		aU = B
		aC = Q
		a3 = Z
		goto f
	}
	ce = aO - 1
	dM = 7
	bs = ce & dM
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dN = 0
	if uint32(dM) <= uint32(aO-2) {
		goto cD
	}
	dQ = dN
	dR = ce
cE:
	ci = G + dQ<<2
	dS = bs
cF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = C
	dT = ci + 4
	cj = dS - 1
	if cj != 0 {
		ci = dT
		dS = cj
		goto cF
	}
	aR = C
	aS = dT
	aT = cj
	aB = i
	ao = G
	aU = dR
	aC = Q
	a3 = Z
	goto f
cD:
	dO = dN
	cf = 0
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = G + cf
	*(*int32)(unsafe.Add(a, uint32(R))) = C
	*(*int32)(unsafe.Add(a, uint32(R+28))) = C
	*(*int32)(unsafe.Add(a, uint32(R+24))) = C
	*(*int32)(unsafe.Add(a, uint32(R+20))) = C
	*(*int32)(unsafe.Add(a, uint32(R+16))) = C
	*(*int32)(unsafe.Add(a, uint32(R+12))) = C
	dP = 8
	*(*int32)(unsafe.Add(a, uint32(R+dP))) = C
	*(*int32)(unsafe.Add(a, uint32(R+4))) = C
	cg = cf + 32
	ch = dO + dP
	if ce&-8 != ch {
		dO = ch
		cf = cg
		goto cG
	}
	h0 = base.B2i32(bs == 0)
	if bs == 0 {
		aR = C
		aS = h0
		aT = bs
		aB = i
		ao = G
		aU = cg
		aC = Q
		a3 = Z
		goto f
	}
	dQ = ch
	dR = cg
	goto cE
aM:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	cl = base.B2i32(dW&2 == 0)
	S = dW
	goto aN
aO:
	if cl != 0 {
		goto cH
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	if h3 == 1 {
		h4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
		ay = y
		az = ck
		ae = h4
		goto e
	}
cH:
	if S&16 != 0 {
		goto cI
	}
	d0 = 0
	cm = S & 1
	if cm != 0 {
		ay = y
		az = cm
		ae = d0
		goto e
	}
	cn = d0
	co = cm
	goto aP
cI:
	dX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dY = base.B2i32(S&1024 == 0)
	if S&1024 == 0 {
		ay = y
		az = dY
		ae = dX
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = dZ
	az = dY
	ae = dX + dZ
	goto e
aQ:
	h6 = m.G1
	if h6 == 2 {
		goto cJ
	}
	bw = y
	bx = 1
cK:
	id = m.G1
	ie = m.G1
	if ie == 2 {
		goto cL
	}
	d2 = 0
cM:
	if base.B2i32(id == 0)|base.B2i32(d2 == 0) != 0 {
		goto cN
	}
	d3 = bx
cO:
	io = m.G1
	if io == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iz = m.G1
	if iz == 1 {
		j = y
		k = cn
		l = d
		n = b
		o = S
		p = co
		q = bt
		r = bu
		s = bv
		u = bL
		t = 7
		goto a
	}
	d5 = cp
	goto aR
cJ:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 8
	ia = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(d1)))
	ic = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	bw = ib
	bx = ic
	goto cK
cQ:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bw
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = bx
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 8
	cp = 0
	goto k
cL:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	d2 = il
	goto cM
cN:
	m.StepsLeft = c - 1
	im = Fn1596(m, bw, bx)
	a = m.M
	c = m.StepsLeft
	in = m.G1
	if in == 1 {
		goto cQ
	}
	d3 = im
	goto cO
cP:
	if d3 != 0 {
		ip = *(*int32)(unsafe.Add(a, uint32(bw)+12))
		cp = ip
		goto k
	}
	cp = 0
	goto k
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	U = ay
	V = ae
	W = S
	X = az
	H = bt
	I = bu
	J = bv
	N = bL
	goto b
aT:
	iC = *(*int32)(unsafe.Add(a, _consts[47]))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = iD
	aQ = iC
	goto aU
aV:
	d6 = iE
	goto aW
aX:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(f == 8) != 0 {
		goto cR
	}
	by = aQ
cS:
	iI = m.G1
	if by != 0 {
		goto cT
	}
	d7 = 1
cU:
	if d7 == 0 {
		bC = T
		ai = aP
		aj = by
		ak = af
		al = aA
		am = ag
		an = ah
		as = a1
		goto i
	}
	bz = by
	goto aY
cR:
	m.StepsLeft = c - 1
	iG = Fn1587(m)
	a = m.M
	c = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		j = T
		k = aP
		l = d
		n = b
		o = aQ
		p = af
		q = aA
		r = ag
		s = ah
		u = a1
		t = 8
		goto a
	}
	by = iG
	goto cS
cT:
	d7 = iI
	goto cU
aZ:
	d8 = aP << 2
	bA = d8
	a2 = base.I64_extend_i32_u(d8)
	goto a0
a1:
	m.StepsLeft = c - 1
	iL = Fn1591(m, T, a2)
	a = m.M
	c = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		j = T
		k = bA
		l = d
		n = b
		o = bz
		p = af
		q = aA
		r = ag
		s = ah
		u = a2
		t = 9
		goto a
	}
	bB = iL
	goto a2
a3:
	d9 = iN
	goto a4
a5:
	iP = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(iP)
	ea = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eb = base.B2i32(ea == 0)
	if ea == 0 {
		U = eb
		V = ai
		W = aj
		X = ak
		H = al
		I = am
		J = an
		N = as
		goto b
	}
	bD = eb
	goto a6
a7:
	m.StepsLeft = c - 1
	Fn1599(m, b)
	a = m.M
	c = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		j = bD
		k = ai
		l = d
		n = b
		o = aj
		p = ak
		q = al
		r = am
		s = an
		u = as
		t = 10
		goto a
	}
	goto a8
a9:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ec = 0
	ed = base.B2i32(cs <= ec)
	if ed == ec {
		goto cV
	}
	ef = cs
cW:
	*(*int32)(unsafe.Add(a, uint32(aC))) = ao
	eg = ef
	eh = ed
	goto ba
cV:
	ee = ao + cs<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = aB
	ef = ee
	goto cW
bb:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iV + 1
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(ei)+16)))
	ek = 514
	Y = ei
	bE = ej
	bF = base.B2i32(ej&ek != ek)
	goto bc
bd:
	if bF != 0 {
		ct = bF
		goto v
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+18)))
	em = base.B2i32(el != 1)
	if el != 1 {
		ct = em
		goto v
	}
	iX = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	w = Y
	cy = bE
	ap = iX
	aV = em
	goto q
v:
	en = 0
	cu = bE & 1
	if cu != 0 {
		w = Y
		cy = cu
		ap = en
		aV = ct
		goto q
	}
	cv = cu
	cw = en
	cx = ct
	goto be
bf:
	eo = 1
	m.StepsLeft = c - 1
	iZ = Fn1596(m, Y, eo)
	a = m.M
	c = m.StepsLeft
	i0 = m.G1
	if i0 == eo {
		j = Y
		k = cv
		l = d
		n = b
		o = cw
		p = cx
		q = H
		r = I
		s = J
		u = N
		t = 11
		goto a
	}
	ep = iZ
	goto bg
bh:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = i2
	goto bi
bj:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	cz = base.B2i32(er&2 == 0)
	aq = er
	goto bk
bl:
	if cz != 0 {
		goto cX
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	if i5 == 1 {
		i6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
		aW = w
		aX = aq
		K = i6
		goto g
	}
cX:
	if aq&16 != 0 {
		goto cY
	}
	ev = 0
	cA = aq & 1
	if cA != 0 {
		aW = w
		aX = cA
		K = ev
		goto g
	}
	cB = ev
	cC = cA
	goto bm
cY:
	es = *(*int32)(unsafe.Add(a, uint32(w)+12))
	et = base.B2i32(aq&1024 == 0)
	if aq&1024 == 0 {
		aW = w
		aX = et
		K = es
		goto g
	}
	eu = *(*int32)(unsafe.Add(a, uint32(w)))
	aW = eu
	aX = et
	K = es + eu
	goto g
bn:
	i8 = m.G1
	if i8 == 2 {
		goto cZ
	}
	bG = w
	bH = 1
c0:
	jf = m.G1
	jg = m.G1
	if jg == 2 {
		goto c1
	}
	ex = 0
c2:
	if base.B2i32(jf == 0)|base.B2i32(ex == 0) != 0 {
		goto c3
	}
	ey = bH
c4:
	jp = m.G1
	if jp == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jA = m.G1
	if jA == 1 {
		j = w
		k = cB
		l = cC
		n = b
		o = ap
		p = aV
		q = H
		r = I
		s = J
		u = N
		t = 12
		goto a
	}
	eA = cD
	goto bo
cZ:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 8
	jc = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(ew)))
	je = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	bG = jd
	bH = je
	goto c0
c6:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = 0
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bG
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = bH
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 8
	cD = 0
	goto l
c1:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	ex = jm
	goto c2
c3:
	m.StepsLeft = c - 1
	jn = Fn1596(m, bG, bH)
	a = m.M
	c = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		goto c6
	}
	ey = jn
	goto c4
c5:
	if ey != 0 {
		jq = *(*int32)(unsafe.Add(a, uint32(bG)+12))
		cD = jq
		goto l
	}
	cD = 0
	goto l
bp:
	cE = aW
	cF = aX
	eD = aV
	goto bq
br:
	eE = jB
	goto bs
bt:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(f == 13) != 0 {
		goto c7
	}
c8:
	kc = m.G1
	if kc == 0 {
		goto c9
	}
	goto bu
c7:
	jF = m.G1
	if jF == 2 {
		goto da
	}
	ar = b
	cG = ap
	bJ = K
	eL = 0
db:
	jN = m.G1
	if jN != 0 {
		goto dc
	}
	cJ = base.I64_extend_i32_s(bJ)
dd:
	jO = m.G1
	jP = m.G1
	if jP == 2 {
		goto de
	}
	eF = 0
df:
	if base.B2i32(jO == 0)|base.B2i32(eF == 0) != 0 {
		goto dg
	}
	aY = bJ
dh:
	jY = m.G1
	eG = 0
	if base.B2i32(jY == eG)&base.B2i32(eG < aY) != 0 {
		goto di
	}
w:
	kb = m.G1
	if kb == 1 {
		j = cE
		k = K
		l = cF
		n = b
		o = ap
		p = aV
		q = H
		r = I
		s = J
		u = N
		t = 13
		goto a
	}
	goto c8
da:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 20
	jJ = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(bI)))
	jL = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	kt = *(*int64)(unsafe.Add(a, uint32(bI)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ar = jK
	cG = jM
	bJ = jL
	eL = kt
	goto db
dj:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 4
	j7 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ar
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(bK)+12)) = cJ
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 20
	goto w
dc:
	cJ = eL
	goto dd
de:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	eF = jV
	goto df
dg:
	m.StepsLeft = c - 1
	jW = Fn1597(m, ar, cJ)
	a = m.M
	c = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		goto dj
	}
	aY = jW
	goto dh
di:
	if aY != 0 {
		goto dk
	}
dl:
	j1 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = aY + j1
	goto w
dk:
	jZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	base.MemoryCopy(m, jZ+j0, cG, aY)
	goto dl
c9:
	m.StepsLeft = c
	return
bv:
	if K == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	if K == 0 {
		goto c
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, cF+ke, ap, K)
	goto c
}
func Fn2715(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cr, cs, ct, cu, cv, w, cw, cx, cy, cz, cA, cB, cC, l, a7 int32
	var aM, F, a8, Q, G, cD, cE, cF, cG, cH, cI, cJ, c, cK, a9, R int32
	var k, cL, aN, ba, S, T, cM, bb, U, aO, cN, bc, bd, H, A, be int32
	var I, bf, cO, bg, V, x, cP, cQ, W, cR, cS, X, cT, bh, cU, cV int32
	var aP, cW, cX, cY, cZ, c0, bi, bj, bk, aQ, c1, c2, Y, c3, bl, c4 int32
	var c5, c6, bm, bn, J, c7, bo, Z, bp, bq, br, bs, bt, aa, ab, ac int32
	var ad, c8, c9, ae, da, db, af, dc, dd, de, aR, df, dg, dh, di, dj int32
	var bu, bv, bw, aS, dk, dl, ag, dm, dn, bx, by, bz, bA, bB, do, bC int32
	var r, o, p, q, dp, dq, ah, dr, ds, dt, bD, du, dv, ai, dw, dx int32
	var dy, bE, dz, dA, aj, dB, dC, dD, bF, dE, dF, ak, dG, dH, dI, bG int32
	var dJ, dK, al, dL, dM, dN, bH, dO, dP, am, dQ, dR, dS, bI, dT, dU int32
	var an, dV, dW, dX, bJ, dY, dZ, ao, d0, d1, d2, bK, d3, d4, ap, d5 int32
	var d6, d7, bL, d8, d9, aq, ea, eb, ec, bM, ed, bN, ar, n, ee, bO int32
	var aT, as, ef, bP, aU, bQ, bR, B, aV, eg, eh, bS, aW, at, ei, bT int32
	var bU, y, bV, au, ej, ek, el, s, av, em, en, aw, eo, ep, eq, aX int32
	var er, es, et, eu, ev, bW, bX, bY, ax, ew, ex, K, ey, ez, eA, bZ int32
	var eB, eC, b0, L, b1, aY, aZ, eD, ay, b2, b3, b4, a0, b5, C, D int32
	var E, eE, b6, eF, b7, b8, az, t, eG, eH, aA, eI, eJ, aB, eK, eL int32
	var eM, a1, eN, eO, eP, eQ, eR, b9, ca, cb, eS, eT, aC, eU, eV, cc int32
	var eW, eX, aD, eY, eZ, aE, e0, e1, e2, a2, e3, e4, e5, e6, e7, cd int32
	var ce, cf, a3, e8, e9, aF, fa, fb, cg, ch, N, O, P, fc, ci, aG int32
	var u, fd, fe, aH, ff, fg, aI, fh, fi, fj, a4, fk, fl, fm, fn, fo int32
	var cj, ck, cl, fp, fq, aJ, fr, fs, cm, ft, fu, aK, fv, fw, aL, fx int32
	var fy, fz, a5, fA, fB, fC, fD, fE, cn, co, cp, cq, fF, fG, a6, fH int32
	var fI, d, e, f, g, h, i, j, fJ, fK, fL, fM, fN, fO, z, fP int32
	var fQ, fR int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cX, cZ, dg, di, es, eu, eO, eQ, e4, e6, fl, fn, fB, fD
	v = 0
	cr = m.G1
	if cr == 2 {
		goto c
	}
	l = l0
	a7 = v
	aM = v
	F = v
	a8 = v
	Q = v
	G = v
d:
	cD = m.G1
	if cD == 2 {
		goto e
	}
	c = v
f:
	cK = m.G1
	if cK == 0 {
		goto g
	}
	R = a7
	k = a8
h:
	cL = m.G1
	if cL == 0 {
		goto i
	}
	S = R
	T = aM
j:
	cM = m.G1
	if cM == 0 {
		goto k
	}
	U = S
	aO = Q
l:
	cN = m.G1
	if cN == 0 {
		goto m
	}
	bc = U
	bd = T
n:
	H = bc
	A = bd
	be = F
	I = aO
	bf = G
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if cO == 0 {
		goto p
	}
	V = be
	x = bf
q:
	cP = m.G1
	if cP == 0 {
		goto r
	}
	W = V
s:
	cR = m.G1
	if cR == 0 {
		goto t
	}
	X = W
u:
	cT = m.G1
	bh = 0
	if base.B2i32(cT == bh)|base.B2i32(c == bh) != 0 {
		goto v
	}
	aP = I
w:
	cW = m.G1
	if cW == 0 {
		goto x
	}
	bj = X
y:
	bk = bj
	aQ = aP
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	Y = bk
B:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(c == 1) != 0 {
		goto C
	}
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	bm = aQ
F:
	bn = Y
	J = bm
G:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	bq = H
	br = A
	bs = bn
I:
	bt = bq
	aa = br
	ab = bs
	ac = J
	ad = x
J:
	c8 = m.G1
	if c8 == 0 {
		goto K
	}
	ae = bt
L:
	da = m.G1
	if da == 0 {
		goto M
	}
	af = ae
N:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(c == 2) != 0 {
		goto O
	}
	aR = aa
P:
	df = m.G1
	if df == 0 {
		goto Q
	}
	bv = af
R:
	bw = bv
	aS = aR
S:
	dk = m.G1
	if dk == 0 {
		goto T
	}
	ag = bw
U:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(c == 3) != 0 {
		goto V
	}
W:
	bx = ag
	by = aS
	bz = ab
	bA = ac
	bB = ad
X:
	do = m.G1
	if do == 0 {
		goto Y
	}
Z:
	bC = bx
	r = by
	o = bz
	p = bA
	q = bB
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	ah = bC
ac:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	bD = ah
ae:
	du = m.G1
	if du == 0 {
		goto af
	}
	ai = bD
ag:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(c == 5) != 0 {
		goto ah
	}
	bE = ai
ai:
	dz = m.G1
	if dz == 0 {
		goto aj
	}
	aj = bE
ak:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	bF = aj
am:
	dE = m.G1
	if dE == 0 {
		goto an
	}
	ak = bF
ao:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(c == 7) != 0 {
		goto ap
	}
	bG = ak
aq:
	dJ = m.G1
	if dJ == 0 {
		goto ar
	}
	al = bG
as:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(c == 8) != 0 {
		goto at
	}
	bH = al
au:
	dO = m.G1
	if dO == 0 {
		goto av
	}
	am = bH
aw:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(c == 9) != 0 {
		goto ax
	}
	bI = am
ay:
	dT = m.G1
	if dT == 0 {
		goto az
	}
	an = bI
aA:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(c == 10) != 0 {
		goto aB
	}
	bJ = an
aC:
	dY = m.G1
	if dY == 0 {
		goto aD
	}
	ao = bJ
aE:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(c == 11) != 0 {
		goto aF
	}
	bK = ao
aG:
	d3 = m.G1
	if d3 == 0 {
		goto aH
	}
	ap = bK
aI:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(c == 12) != 0 {
		goto aJ
	}
	bL = ap
aK:
	d8 = m.G1
	if d8 == 0 {
		goto aL
	}
	aq = bL
aM:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 13) != 0 {
		goto aN
	}
	bM = aq
aO:
	ed = m.G1
	if ed == 0 {
		goto aP
	}
	ar = bM
	n = k
aQ:
	ee = m.G1
	if ee == 0 {
		goto aR
	}
	aT = ar
	as = r
aS:
	ef = m.G1
	if ef == 0 {
		goto aT
	}
	bP = p
aU:
	aU = aT
	bQ = as
	bR = o
	B = bP
	aV = q
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = m.G1
	if eg == 0 {
		goto aW
	}
	aW = bQ
	at = bR
aX:
	ei = m.G1
	if at != 0 {
		goto aY
	}
	bT = 1
aZ:
	if bT != 0 {
		goto a0
	}
	L = aU
	b1 = aW
	aY = at
	aZ = aV
a1:
	eD = m.G1
	if eD == 0 {
		goto a2
	}
	b3 = b1
	b4 = B
a3:
	a0 = L
	b5 = b3
	C = aY
	D = b4
	E = aZ
a4:
	eE = m.G1
	if eE == 0 {
		goto a5
	}
	az = a0
	t = b5
a6:
	eG = m.G1
	if eG == 0 {
		goto a7
	}
	aA = az
a8:
	eI = m.G1
	if eI == 0 {
		goto a9
	}
	aB = aA
ba:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 16) != 0 {
		goto bb
	}
	a1 = aB
bc:
	eN = m.G1
	if eN == 0 {
		goto bd
	}
	ca = a1
be:
	cb = ca
bf:
	eS = m.G1
	if eS == 0 {
		goto bg
	}
	aC = cb
bh:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(c == 17) != 0 {
		goto bi
	}
bj:
	cc = aC
bk:
	eW = m.G1
	if eW == 0 {
		goto bl
	}
	aD = cc
bm:
	eY = m.G1
	if eY == 0 {
		goto bn
	}
	aE = aD
bo:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(c == 18) != 0 {
		goto bp
	}
	a2 = t
bq:
	e3 = m.G1
	if e3 == 0 {
		goto br
	}
	ce = aE
bs:
	cf = ce
	a3 = a2
bt:
	e8 = m.G1
	if e8 == 0 {
		goto bu
	}
	aF = cf
bv:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 19) != 0 {
		goto bw
	}
bx:
	cg = aF
	ch = a3
	N = C
	O = D
	P = E
by:
	fc = m.G1
	if fc == 0 {
		goto bz
	}
	aG = cg
	u = ch
bA:
	fd = m.G1
	if fd == 0 {
		goto bB
	}
	aH = aG
bC:
	ff = m.G1
	if ff == 0 {
		goto bD
	}
	aI = aH
bE:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(c == 20) != 0 {
		goto bF
	}
	a4 = aI
bG:
	fk = m.G1
	if fk == 0 {
		goto bH
	}
	ck = a4
bI:
	cl = ck
bJ:
	fp = m.G1
	if fp == 0 {
		goto bK
	}
	aJ = cl
bL:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 21) != 0 {
		goto bM
	}
bN:
	cm = aJ
bO:
	ft = m.G1
	if ft == 0 {
		goto bP
	}
	aK = cm
bQ:
	fv = m.G1
	if fv == 0 {
		goto bR
	}
	aL = aK
bS:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(c == 22) != 0 {
		goto bT
	}
	a5 = u
bU:
	fA = m.G1
	if fA == 0 {
		goto bV
	}
	co = aL
bW:
	cp = co
	cq = a5
bX:
	fF = m.G1
	if fF == 0 {
		goto bY
	}
	a6 = cp
bZ:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(c == 23) != 0 {
		goto b0
	}
b:
	m.StepsLeft = b
	return
c:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 28
	cv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l = cw
	a7 = cC
	aM = cx
	F = cy
	a8 = cz
	Q = cA
	G = cB
	goto d
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = j
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = i
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 28
	m.StepsLeft = b
	return
e:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	c = cJ
	goto f
g:
	if l == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+112))
	R = base.B2i32(a9 == 0)
	k = a9
	goto h
i:
	if R != 0 {
		bC = R
		r = aM
		o = F
		p = Q
		q = G
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN - ba
	S = base.B2i32(ba < aN)
	T = aN
	goto j
k:
	if S != 0 {
		bx = S
		by = T
		bz = F
		bA = Q
		bB = G
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+28))
	U = base.B2i32(bb <= 0)
	aO = bb
	goto l
m:
	if U != 0 {
		bt = U
		aa = T
		ab = F
		ac = aO
		ad = G
		goto J
	}
	bc = 0
	bd = k + 40
	goto n
p:
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	V = base.B2i32(bg == 0)
	x = bg
	goto q
r:
	if V != 0 {
		bn = V
		J = I
		goto G
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[36]))
	W = base.B2i32(cQ == 0)
	goto s
t:
	if W != 0 {
		bk = W
		aQ = I
		goto z
	}
	cS = *(*int32)(unsafe.Add(a, _consts[37]))
	X = cS
	goto u
v:
	m.StepsLeft = b - 1
	cU = m.T0[X].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		d = H
		e = A
		f = X
		g = k
		h = I
		i = x
		j = 0
		goto a
	}
	aP = cU
	goto w
x:
	cX = 18703064
	cY = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = cY - aP
	cZ = 18703100
	c0 = *(*int32)(unsafe.Add(a, _consts[39]))
	bi = c0 - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bi
	bj = bi
	goto y
A:
	c2 = *(*int32)(unsafe.Add(a, _consts[40]))
	Y = c2
	goto B
C:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	bl = 1
	c4 = m.G1
	if c4 == bl {
		d = H
		e = A
		f = Y
		g = k
		h = aQ
		i = x
		j = bl
		goto a
	}
	goto D
E:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bm = c6
	goto F
H:
	bo = A + 12
	Z = H + 1
	bp = base.B2i32(Z < J)
	if Z < J {
		H = Z
		A = bo
		be = bp
		I = J
		bf = x
		goto o
	}
	bq = Z
	br = bo
	bs = bp
	goto I
K:
	c9 = *(*int32)(unsafe.Add(a, _consts[36]))
	ae = base.B2i32(c9 == 0)
	goto L
M:
	if ae != 0 {
		bw = ae
		aS = aa
		goto S
	}
	db = *(*int32)(unsafe.Add(a, _consts[37]))
	af = db
	goto N
O:
	m.StepsLeft = b - 1
	dd = m.T0[af].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		d = af
		e = aa
		f = ab
		g = k
		h = ac
		i = ad
		j = 2
		goto a
	}
	aR = dd
	goto P
Q:
	dg = 18703064
	dh = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = dh - aR
	di = 18703100
	dj = *(*int32)(unsafe.Add(a, _consts[39]))
	bu = dj - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bu
	bv = bu
	goto R
T:
	dl = *(*int32)(unsafe.Add(a, _consts[40]))
	ag = dl
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		d = ag
		e = aS
		f = ab
		g = k
		h = ac
		i = ad
		j = 3
		goto a
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+112)) = 0
	goto Z
ab:
	dq = *(*int32)(unsafe.Add(a, uint32(l)+60))
	ah = dq
	goto ac
ad:
	m.StepsLeft = b - 1
	ds = Fn1639(m, ah)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		d = ah
		e = r
		f = o
		g = k
		h = p
		i = q
		j = 4
		goto a
	}
	bD = ds
	goto ae
af:
	dv = *(*int32)(unsafe.Add(a, uint32(l)+64))
	ai = dv
	goto ag
ah:
	m.StepsLeft = b - 1
	dx = Fn1639(m, ai)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		d = ai
		e = r
		f = o
		g = k
		h = p
		i = q
		j = 5
		goto a
	}
	bE = dx
	goto ai
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(l)+68))
	aj = dA
	goto ak
al:
	m.StepsLeft = b - 1
	dC = Fn1639(m, aj)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		d = aj
		e = r
		f = o
		g = k
		h = p
		i = q
		j = 6
		goto a
	}
	bF = dC
	goto am
an:
	dF = *(*int32)(unsafe.Add(a, uint32(l)+72))
	ak = dF
	goto ao
ap:
	m.StepsLeft = b - 1
	dH = Fn1639(m, ak)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		d = ak
		e = r
		f = o
		g = k
		h = p
		i = q
		j = 7
		goto a
	}
	bG = dH
	goto aq
ar:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+76))
	al = dK
	goto as
at:
	m.StepsLeft = b - 1
	dM = Fn1639(m, al)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		d = al
		e = r
		f = o
		g = k
		h = p
		i = q
		j = 8
		goto a
	}
	bH = dM
	goto au
av:
	dP = *(*int32)(unsafe.Add(a, uint32(l)+80))
	am = dP
	goto aw
ax:
	m.StepsLeft = b - 1
	dR = Fn1639(m, am)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		d = am
		e = r
		f = o
		g = k
		h = p
		i = q
		j = 9
		goto a
	}
	bI = dR
	goto ay
az:
	dU = *(*int32)(unsafe.Add(a, uint32(l)+100))
	an = dU
	goto aA
aB:
	m.StepsLeft = b - 1
	dW = Fn1639(m, an)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		d = an
		e = r
		f = o
		g = k
		h = p
		i = q
		j = 10
		goto a
	}
	bJ = dW
	goto aC
aD:
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+88))
	ao = dZ
	goto aE
aF:
	m.StepsLeft = b - 1
	d1 = Fn1639(m, ao)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		d = ao
		e = r
		f = o
		g = k
		h = p
		i = q
		j = 11
		goto a
	}
	bK = d1
	goto aG
aH:
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	ap = d4
	goto aI
aJ:
	m.StepsLeft = b - 1
	d6 = Fn1639(m, ap)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		d = ap
		e = r
		f = o
		g = k
		h = p
		i = q
		j = 12
		goto a
	}
	bL = d6
	goto aK
aL:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+96))
	aq = d9
	goto aM
aN:
	m.StepsLeft = b - 1
	eb = Fn1639(m, aq)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		d = aq
		e = r
		f = o
		g = k
		h = p
		i = q
		j = 13
		goto a
	}
	bM = eb
	goto aO
aP:
	bN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ar = base.B2i32(bN == 0)
	n = bN
	goto aQ
aR:
	if ar != 0 {
		cg = ar
		ch = r
		N = o
		O = p
		P = q
		goto by
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aT = bO
	as = base.B2i32(bO <= 0)
	goto aS
aT:
	if as != 0 {
		a0 = aT
		b5 = as
		C = o
		D = p
		E = q
		goto a4
	}
	bP = 0
	goto aU
aW:
	eh = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(eh+B<<2)))
	aW = bS
	at = base.B2i32(bS == 0)
	goto aX
aY:
	bT = ei
	goto aZ
a0:
	bU = aU
	y = aW
	bV = at
	au = aV
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = m.G1
	if ej == 0 {
		goto b2
	}
	s = bU
	av = bV
b3:
	em = m.G1
	if em == 0 {
		goto b4
	}
	aw = av
b5:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(c == 14) != 0 {
		goto b6
	}
	aX = au
b7:
	er = m.G1
	if er == 0 {
		goto b8
	}
	bX = aw
b9:
	bY = bX
	ax = aX
ca:
	ew = m.G1
	if ew == 0 {
		goto cb
	}
	K = bY
cc:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(c == 15) != 0 {
		goto cd
	}
ce:
	eA = m.G1
	if eA == 0 {
		goto cf
	}
	bZ = y
cg:
	eB = m.G1
	if eB != 0 {
		goto ch
	}
	eC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b0 = eC
ci:
	L = b0
	b1 = bZ
	aY = K
	aZ = ax
	goto a1
b2:
	ek = *(*int32)(unsafe.Add(a, _consts[36]))
	el = *(*int32)(unsafe.Add(a, uint32(y)))
	s = el
	av = base.B2i32(ek == 0)
	goto b3
b4:
	if av != 0 {
		bY = av
		ax = au
		goto ca
	}
	en = *(*int32)(unsafe.Add(a, _consts[37]))
	aw = en
	goto b5
b6:
	m.StepsLeft = b - 1
	ep = m.T0[aw].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		d = s
		e = y
		f = aw
		g = n
		h = B
		i = au
		j = 14
		goto a
	}
	aX = ep
	goto b7
b8:
	es = 18703064
	et = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = et - aX
	eu = 18703100
	ev = *(*int32)(unsafe.Add(a, _consts[39]))
	bW = ev - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = bW
	bX = bW
	goto b9
cb:
	ex = *(*int32)(unsafe.Add(a, _consts[40]))
	K = ex
	goto cc
cd:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		d = s
		e = y
		f = K
		g = n
		h = B
		i = ax
		j = 15
		goto a
	}
	goto ce
cf:
	if s != 0 {
		bU = s
		y = s
		bV = K
		au = ax
		goto b1
	}
	bZ = s
	goto cg
ch:
	b0 = s
	goto ci
a2:
	ay = B + 1
	b2 = base.B2i32(ay < L)
	if ay < L {
		aU = L
		bQ = b2
		bR = aY
		B = ay
		aV = aZ
		goto aV
	}
	b3 = b2
	b4 = ay
	goto a3
a5:
	b6 = a0 << 2
	if b6 != 0 {
		goto cj
	}
ck:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	az = base.B2i32(b8 == b7)
	t = b8
	goto a6
cj:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	base.MemoryFill(m, eF, int32(0), b6)
	goto ck
a7:
	if az != 0 {
		cc = az
		goto bk
	}
	eH = *(*int32)(unsafe.Add(a, _consts[36]))
	aA = base.B2i32(eH == 0)
	goto a8
a9:
	if aA != 0 {
		cb = aA
		goto bf
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[37]))
	aB = eJ
	goto ba
bb:
	m.StepsLeft = b - 1
	eL = m.T0[aB].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		d = aB
		e = t
		f = C
		g = n
		h = D
		i = E
		j = 16
		goto a
	}
	a1 = eL
	goto bc
bd:
	eO = 18703064
	eP = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = eP - a1
	eQ = 18703100
	eR = *(*int32)(unsafe.Add(a, _consts[39]))
	b9 = eR - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = b9
	ca = b9
	goto be
bg:
	eT = *(*int32)(unsafe.Add(a, _consts[40]))
	aC = eT
	goto bh
bi:
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		d = aC
		e = t
		f = C
		g = n
		h = D
		i = E
		j = 17
		goto a
	}
	goto bj
bl:
	eX = *(*int32)(unsafe.Add(a, _consts[36]))
	aD = base.B2i32(eX == 0)
	goto bm
bn:
	if aD != 0 {
		cf = aD
		a3 = t
		goto bt
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[37]))
	aE = eZ
	goto bo
bp:
	m.StepsLeft = b - 1
	e1 = m.T0[aE].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		d = aE
		e = t
		f = C
		g = n
		h = D
		i = E
		j = 18
		goto a
	}
	a2 = e1
	goto bq
br:
	e4 = 18703064
	e5 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = e5 - a2
	e6 = 18703100
	e7 = *(*int32)(unsafe.Add(a, _consts[39]))
	cd = e7 - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = cd
	ce = cd
	goto bs
bu:
	e9 = *(*int32)(unsafe.Add(a, _consts[40]))
	aF = e9
	goto bv
bw:
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		d = aF
		e = a3
		f = C
		g = n
		h = D
		i = E
		j = 19
		goto a
	}
	goto bx
bz:
	ci = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aG = base.B2i32(ci == 0)
	u = ci
	goto bA
bB:
	if aG != 0 {
		cm = aG
		goto bO
	}
	fe = *(*int32)(unsafe.Add(a, _consts[36]))
	aH = base.B2i32(fe == 0)
	goto bC
bD:
	if aH != 0 {
		cl = aH
		goto bJ
	}
	fg = *(*int32)(unsafe.Add(a, _consts[37]))
	aI = fg
	goto bE
bF:
	m.StepsLeft = b - 1
	fi = m.T0[aI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		d = aI
		e = u
		f = N
		g = n
		h = O
		i = P
		j = 20
		goto a
	}
	a4 = fi
	goto bG
bH:
	fl = 18703064
	fm = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = fm - a4
	fn = 18703100
	fo = *(*int32)(unsafe.Add(a, _consts[39]))
	cj = fo - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = cj
	ck = cj
	goto bI
bK:
	fq = *(*int32)(unsafe.Add(a, _consts[40]))
	aJ = fq
	goto bL
bM:
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		d = aJ
		e = u
		f = N
		g = n
		h = O
		i = P
		j = 21
		goto a
	}
	goto bN
bP:
	fu = *(*int32)(unsafe.Add(a, _consts[36]))
	aK = base.B2i32(fu == 0)
	goto bQ
bR:
	if aK != 0 {
		cp = aK
		cq = u
		goto bX
	}
	fw = *(*int32)(unsafe.Add(a, _consts[37]))
	aL = fw
	goto bS
bT:
	m.StepsLeft = b - 1
	fy = m.T0[aL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = aL
		e = u
		f = N
		g = n
		h = O
		i = P
		j = 22
		goto a
	}
	a5 = fy
	goto bU
bV:
	fB = 18703064
	fC = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = fC - a5
	fD = 18703100
	fE = *(*int32)(unsafe.Add(a, _consts[39]))
	cn = fE - 1
	*(*int32)(unsafe.Add(a, _consts[39])) = cn
	co = cn
	goto bW
bY:
	fG = *(*int32)(unsafe.Add(a, _consts[40]))
	a6 = fG
	goto bZ
b0:
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		d = a6
		e = cq
		f = N
		g = n
		h = O
		i = P
		j = 23
		goto a
	}
	goto b
	goto b
}
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, fL, fM, fN, fO, fP, o, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, c, bN, cX, cY, s, E, cZ, bO, i, j, k, f1, f2, f3 int32
	var f4, f5, f6, f7, p, f8, f9, c0, bP, bQ, d, ga, Y, c1, c2, aN int32
	var bR, aO, gb, e, bS, bT, bU, gc, bV, aP, gd, bW, c3, ge, c4, bX int32
	var l, aQ, gf, gg, aR, gh, aS, gi, c5, aT, gj, bY, Z, c6, c7, c8 int32
	var c9, bZ, da, db, dc, b0, dd, de, gk, aq, df, dg, aU, b1, gl, dh int32
	var gm, gn, aV, gp, di, dj, dk, dl, gq, dm, F, G, aW, gr, gs, aX int32
	var gt, dn, b2, gu, aY, gv, do, H, dp, gw, aZ, gx, a0, gy, dq, a1 int32
	var gz, b3, aa, dr, ds, dt, du, b4, dv, dw, dx, b5, dy, dz, gA, ar int32
	var dA, b6, dB, a2, b7, as, gB, gC, dC, gD, ab, gE, U, at, au, gF int32
	var g, gG, gH, a3, gI, a4, gJ, dD, a5, gK, b8, ac, dE, dF, dG, dH int32
	var b9, dI, dJ, dK, ca, dL, dM, gL, av, dN, dO, a6, cb, cc, gM, gN int32
	var gO, a7, gP, dP, dQ, ad, ae, aw, gQ, dR, dS, O, P, a8, gR, dT int32
	var gS, dU, dV, cd, ce, gT, h, gU, gV, a9, gW, ba, gX, dW, bb, gY int32
	var cf, af, dX, dY, dZ, d0, cg, d1, d2, d3, ch, d4, d5, gZ, ax, d6 int32
	var d7, bc, ci, cj, g0, g1, g2, bd, g3, d8, d9, ck, cl, cm, g4, ag int32
	var be, bf, n, g5, bg, g6, ea, I, eb, g7, bh, g8, bi, g9, ec, bj int32
	var ha, cn, ah, ed, ee, ef, eg, co, eh, ei, ej, cp, ek, el, hb, ay int32
	var em, cq, en, bk, az, aA, hc, hd, he, aB, hf, aC, bl, bm, hg, eo int32
	var ep, cr, hh, eq, hi, cs, bn, hj, er, bo, es, et, eu, ev, ew, hk int32
	var hl, hm, hn, aD, aE, ai, aj, Q, ho, hp, hq, R, hr, ex, hs, bp int32
	var ct, ht, hu, hv, hw, hx, hy, bq, br, bs, ak, hz, hA, hB, cu, hC int32
	var al, bt, hD, ey, ez, V, cv, eA, eB, eC, eD, eE, eF, eG, eH, cw int32
	var cx, bu, bv, bw, hE, hF, aF, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, hG, eS, f, W, S, J, K, L, N, hH, hI, hJ, bx, hK, eT int32
	var T, aG, hL, eU, cy, hM, cz, eV, t, eW, hN, by, hO, bz, hP, eX int32
	var bA, hQ, cA, am, eY, eZ, e0, e1, cB, e2, e3, e4, cC, e5, e6, hR int32
	var aH, e7, e8, e9, bB, cD, cE, hS, hT, hU, bC, hV, fa, fb, cF, cG int32
	var cH, hW, bD, an, aI, hX, q, hY, bE, hZ, bF, h0, fc, bG, h1, cI int32
	var ao, fd, fe, ff, fg, cJ, fh, fi, fj, cK, fk, fl, h2, aJ, cL, fm int32
	var bH, cM, cN, h3, h4, h5, bI, h6, fn, fo, cO, cP, cQ, h7, fp, aK int32
	var fq, fr, h8, fs, ft, u, fu, h9, bJ, ia, bK, ib, fv, bL, ic, cR int32
	var ap, fw, fx, fy, fz, cS, fA, fB, fC, cT, fD, fE, id, aL, fF, cU int32
	var fG, fH, cV, fI, ie, ig, ih, bM, ii, fJ, fK, cW, ij, aM, ik, v int32
	var w, x, y, z, A, B, C, D, il, im, in, io, ip, iq, r, ir int32
	var is, it int32
	X = 0
	fL = m.G1
	if fL == 2 {
		goto G
	}
	c = l0
	bN = l1
	cX = l2
	cY = l3
	s = l4
	E = l5
	cZ = X
	bO = X
	i = X
	j = X
	k = X
H:
	f1 = m.G1
	if f1 == 2 {
		goto I
	}
	p = X
J:
	f8 = m.G1
	if f8 == 0 {
		goto K
	}
	bP = bN
	bQ = cX
	d = cY
L:
	ga = m.G1
	if ga == 0 {
		goto M
	}
	e = bP
	bS = bQ
	bT = cZ
	bU = bO
N:
	gc = m.G1
	if gc == 0 {
		goto O
	}
	bX = bS
	l = bT
	aQ = bU
P:
	gf = m.G1
	if gf == 0 {
		goto Q
	}
	aU = bX
	b1 = aQ
R:
	gl = m.G1
	dh = 0
	if base.B2i32(gl == dh)|base.B2i32(p == dh) != 0 {
		goto S
	}
	aV = aU
T:
	gp = m.G1
	if gp == 0 {
		goto U
	}
	dj = aV
V:
	dk = dj
	dl = b1
W:
	gq = m.G1
	if gq == 0 {
		goto X
	}
	dm = l
Y:
	F = dk
	G = dm
	aW = dl
t:
	gr = m.G1
	if gr == 0 {
		goto Z
	}
	aX = aW
aa:
	gt = m.G1
	if gt == 0 {
		goto ab
	}
	b2 = aX
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	a2 = F
	b7 = G
	as = b2
ae:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(p == 1) != 0 {
		goto af
	}
	ab = b7
ag:
	gE = m.G1
	if gE == 0 {
		goto ah
	}
	U = a2
	at = ab
	au = as
u:
	gF = m.G1
	if gF == 0 {
		goto ai
	}
	a6 = U
	cb = at
	cc = au
aj:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(p == 2) != 0 {
		goto ak
	}
	a7 = a6
al:
	gP = m.G1
	if gP == 0 {
		goto am
	}
	dQ = a7
an:
	ad = dQ
	ae = cb
	aw = cc
v:
	gQ = m.G1
	if gQ == 0 {
		goto ao
	}
	O = ad
	P = ae
	a8 = aw
x:
	gR = m.G1
	if gR == 0 {
		goto ap
	}
	cd = s
	ce = a8
aq:
	gT = m.G1
	if gT == 0 {
		goto ar
	}
	bc = O
	ci = cd
	cj = P
as:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(p == 3) != 0 {
		goto at
	}
	bd = bc
au:
	g3 = m.G1
	if g3 == 0 {
		goto av
	}
	d9 = bd
aw:
	ck = d9
	cl = ci
	cm = cj
y:
	g4 = m.G1
	if g4 == 0 {
		goto ax
	}
ay:
	ag = ck
	be = cl
	bf = cm
	n = ce
z:
	g5 = m.G1
	if g5 == 0 {
		goto az
	}
	bk = ag
	az = be
	aA = bf
aA:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(p == 4) != 0 {
		goto aB
	}
	aB = bk
aC:
	hf = m.G1
	if hf == 0 {
		goto aD
	}
	aC = aB
	bl = az
	bm = aA
A:
	hg = m.G1
	if hg == 0 {
		goto aE
	}
aF:
	eo = aC
	ep = bl
	cr = bm
aG:
	hh = m.G1
	if hh == 0 {
		goto aH
	}
	cs = eo
	bn = ep
aI:
	hj = m.G1
	if bn != 0 {
		goto aJ
	}
	er = 1
aK:
	if er != 0 {
		goto aL
	}
	eM = cs
	eN = bn
	eO = cr
	eP = i
	eQ = j
	eR = k
aM:
	hG = m.G1
	if hG != 0 {
		goto aN
	}
	eS = 0
aO:
	f = eS
	W = eN
	S = eO
	J = n
	K = eP
	L = eQ
	N = eR
b:
	hH = m.G1
	if hH == 0 {
		goto aP
	}
	bx = W
aQ:
	hK = m.G1
	if hK == 0 {
		goto aR
	}
	T = bx
	aG = S
aS:
	hL = m.G1
	if hL == 0 {
		goto aT
	}
	cy = e
aU:
	hM = m.G1
	if hM == 0 {
		goto aV
	}
	bB = cy
	cD = f
	cE = T
aW:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(p == 7) != 0 {
		goto aX
	}
	bC = cD
aY:
	hV = m.G1
	if hV == 0 {
		goto aZ
	}
	fb = bC
a0:
	cF = bB
	cG = fb
	cH = cE
B:
	hW = m.G1
	if hW == 0 {
		goto a1
	}
a2:
	bD = cF
	an = cG
	aI = cH
C:
	hX = m.G1
	if hX == 0 {
		goto a3
	}
	bH = bD
	cM = an
	cN = aI
a4:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(p == 8) != 0 {
		goto a5
	}
	bI = cM
a6:
	h6 = m.G1
	if h6 == 0 {
		goto a7
	}
	fo = bI
a8:
	cO = bH
	cP = fo
	cQ = cN
D:
	h7 = m.G1
	if h7 == 0 {
		goto a9
	}
ba:
	fp = cO
	aK = cP
	fq = cQ
	fr = aG
bb:
	h8 = m.G1
	if h8 == 0 {
		goto bc
	}
	fH = fp
	cV = aK
	fI = fq
bd:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(p == 9) != 0 {
		goto be
	}
	bM = cV
bf:
	ii = m.G1
	if ii == 0 {
		goto bg
	}
	fK = bM
bh:
	cW = fK
E:
	ij = m.G1
	if ij == 0 {
		goto bi
	}
bj:
	aM = cW
c:
	ik = m.G1
	if ik == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 44
	fP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(o)))
	fR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fW = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fX = *(*int32)(unsafe.Add(a, uint32(o)+32))
	fY = *(*int32)(unsafe.Add(a, uint32(o)+36))
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+40))
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = fQ
	bN = f0
	cX = fR
	cY = fS
	s = fT
	E = fU
	cZ = fV
	bO = fW
	i = fX
	j = fY
	k = fZ
	goto H
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = D
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = C
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 44
	m.StepsLeft = b
	return 0
I:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	p = f7
	goto J
K:
	f9 = m.G0
	c0 = f9 - 144
	m.G0 = c0
	bP = bN & 1
	bQ = 0
	d = c0
	goto L
M:
	if bP != 0 {
		aM = bQ
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c1 < 0 {
		aO = bO
		goto w
	}
	c2 = 0
	if c1 < Y {
		aM = c2
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = base.B2i32(Y < aN)
	if Y < aN {
		aM = c2
		goto c
	}
	if aN == 0 {
		aO = bR
		goto w
	}
	if Y != aN {
		aO = bR
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	aO = bR
w:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e = Y
	bS = gb
	bT = 1
	bU = aO
	goto N
O:
	if bS == 0 {
		goto bl
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bV < e {
		goto bm
	}
bn:
	bW = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ge = base.B2i32(s <= c3)
	if s <= c3 {
		F = bW
		G = bW
		aW = ge
		goto t
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = bW
	l = c4
	aQ = base.B2i32(c4 == 0)
	goto P
bl:
	F = 0
	G = bT
	aW = bU
	goto t
bm:
	aP = 0
	gd = base.B2i32(aP <= bV)
	if aP <= bV {
		F = aP
		G = aP
		aW = gd
		goto t
	}
	goto bn
Q:
	if aQ != 0 {
		dk = bX
		dl = aQ
		goto W
	}
	if l&3 == 0 {
		Z = l
		goto d
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if gg == 0 {
		goto bo
	}
	aR = l + 1
	if aR&3 == 0 {
		Z = aR
		goto d
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if gh == 0 {
		aq = aR
		goto e
	}
	aS = l + 2
	if aS&3 == 0 {
		Z = aS
		goto d
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if gi == 0 {
		aq = aS
		goto e
	}
	c5 = 3
	aT = l + c5
	if aT&c5 == 0 {
		Z = aT
		goto d
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if gj == 0 {
		aq = aT
		goto e
	}
	bY = l + 4
	if bY&3 != 0 {
		aq = bY
		goto e
	}
	Z = bY
d:
	c6 = Z - 5
	c7 = Z - 4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 4
	c9 = c6 + c8
	bZ = c7 + c8
	da = *(*int32)(unsafe.Add(a, uint32(bZ)))
	db = -2139062144
	if (16843008-da|da)&db == db {
		c6 = c9
		c7 = bZ
		goto bp
	}
	dc = c9
	b0 = bZ
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = 1
	de = dc + dd
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if gk != 0 {
		dc = de
		b0 = b0 + dd
		goto bq
	}
	aq = de
e:
	df = aq - l
br:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = df
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dg
	aU = d + 112
	b1 = dg
	goto R
bo:
	df = 0
	goto br
S:
	m.StepsLeft = b - 1
	gm = Fn1608(m, 16810813, aU)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		v = e
		w = aU
		x = s
		y = l
		z = b1
		A = i
		B = j
		C = k
		D = 0
		goto a
	}
	aV = gm
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aV
	if aV != 0 {
		goto bs
	}
	di = 7
bt:
	dj = di
	goto V
bs:
	di = 0
	goto bt
X:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	dm = 1
	goto Y
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aX = base.B2i32(gs != e)
	goto aa
ab:
	if aX != 0 {
		O = F
		P = G
		a8 = aX
		goto x
	}
	dn = base.B2i32(G == 0)
	if G == 0 {
		O = F
		P = G
		a8 = dn
		goto x
	}
	b2 = dn
	goto ac
ad:
	if F != 0 {
		U = F
		at = G
		au = b2
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gv = base.B2i32(aY == 0)
	if aY == 0 {
		U = F
		at = aY
		au = gv
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+56))
	H = do + aY
	dp = s - do
	if dp < 0 {
		goto bu
	}
	b6 = dp
bv:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = b6
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dB
	a2 = d + 80
	b7 = b6
	as = dB
	goto ae
bu:
	if H&3 == 0 {
		aa = H
		goto f
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if gw == 0 {
		goto bw
	}
	aZ = H + 1
	if aZ&3 == 0 {
		aa = aZ
		goto f
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if gx == 0 {
		ar = aZ
		goto g
	}
	a0 = H + 2
	if a0&3 == 0 {
		aa = a0
		goto f
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if gy == 0 {
		ar = a0
		goto g
	}
	dq = 3
	a1 = H + dq
	if a1&dq == 0 {
		aa = a1
		goto f
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gz == 0 {
		ar = a1
		goto g
	}
	b3 = H + 4
	if b3&3 != 0 {
		ar = b3
		goto g
	}
	aa = b3
f:
	dr = aa - 5
	ds = aa - 4
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 4
	du = dr + dt
	b4 = ds + dt
	dv = *(*int32)(unsafe.Add(a, uint32(b4)))
	dw = -2139062144
	if (16843008-dv|dv)&dw == dw {
		dr = du
		ds = b4
		goto bx
	}
	dx = du
	b5 = b4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 1
	dz = dx + dy
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if gA != 0 {
		dx = dz
		b5 = b5 + dy
		goto by
	}
	ar = dz
g:
	dA = ar - H
bz:
	b6 = dA
	goto bv
bw:
	dA = 0
	goto bz
af:
	m.StepsLeft = b - 1
	gC = Fn1608(m, 16810813, a2)
	a = m.M
	b = m.StepsLeft
	dC = 1
	gD = m.G1
	if gD == dC {
		v = e
		w = a2
		x = s
		y = b7
		z = as
		A = i
		B = j
		C = k
		D = dC
		goto a
	}
	ab = gC
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ab
	if ab != 0 {
		U = 0
		at = ab
		au = as
		goto u
	}
	ad = 7
	ae = ab
	aw = as
	goto v
ai:
	if U != 0 {
		ad = U
		ae = at
		aw = au
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gG = base.B2i32(g == 0)
	if g == 0 {
		ad = U
		ae = g
		aw = gG
		goto v
	}
	if g&3 == 0 {
		ac = g
		goto h
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gH == 0 {
		goto bA
	}
	a3 = g + 1
	if a3&3 == 0 {
		ac = a3
		goto h
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if gI == 0 {
		av = a3
		goto i
	}
	a4 = g + 2
	if a4&3 == 0 {
		ac = a4
		goto h
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if gJ == 0 {
		av = a4
		goto i
	}
	dD = 3
	a5 = g + dD
	if a5&dD == 0 {
		ac = a5
		goto h
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if gK == 0 {
		av = a5
		goto i
	}
	b8 = g + 4
	if b8&3 != 0 {
		av = b8
		goto i
	}
	ac = b8
h:
	dE = ac - 5
	dF = ac - 4
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = 4
	dH = dE + dG
	b9 = dF + dG
	dI = *(*int32)(unsafe.Add(a, uint32(b9)))
	dJ = -2139062144
	if (16843008-dI|dI)&dJ == dJ {
		dE = dH
		dF = b9
		goto bB
	}
	dK = dH
	ca = b9
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 1
	dM = dK + dL
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if gL != 0 {
		dK = dM
		ca = ca + dL
		goto bC
	}
	av = dM
i:
	dN = av - g
bD:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dN
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dO
	a6 = d - -64
	cb = g
	cc = dO
	goto aj
bA:
	dN = 0
	goto bD
ak:
	m.StepsLeft = b - 1
	gN = Fn1608(m, 16810813, a6)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		v = e
		w = a6
		x = s
		y = cb
		z = cc
		A = i
		B = j
		C = k
		D = 2
		goto a
	}
	a7 = gN
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a7
	if a7 != 0 {
		goto bE
	}
	dP = 7
bF:
	dQ = dP
	goto an
bE:
	dP = 0
	goto bF
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	dR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dS = base.B2i32(dR != e)
	if dR != e {
		f = ad
		W = dS
		S = ae
		J = aw
		K = i
		L = j
		N = k
		goto b
	}
	ag = ad
	be = dS
	bf = ae
	n = c + 48
	goto z
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gS = base.B2i32(dT != e)
	if dT != e {
		f = O
		W = gS
		S = P
		J = a8
		K = i
		L = j
		N = k
		goto b
	}
	dU = c + 48
	dV = base.B2i32(P == 0)
	if P == 0 {
		ag = O
		be = dV
		bf = P
		n = dU
		goto z
	}
	cd = dV
	ce = dU
	goto aq
ar:
	if O != 0 {
		ck = O
		cl = cd
		cm = P
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gU = base.B2i32(h == 0)
	if h == 0 {
		ck = O
		cl = h
		cm = gU
		goto y
	}
	if h&3 == 0 {
		af = h
		goto j
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gV == 0 {
		goto bG
	}
	a9 = h + 1
	if a9&3 == 0 {
		af = a9
		goto j
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if gW == 0 {
		ax = a9
		goto k
	}
	ba = h + 2
	if ba&3 == 0 {
		af = ba
		goto j
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if gX == 0 {
		ax = ba
		goto k
	}
	dW = 3
	bb = h + dW
	if bb&dW == 0 {
		af = bb
		goto j
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if gY == 0 {
		ax = bb
		goto k
	}
	cf = h + 4
	if cf&3 != 0 {
		ax = cf
		goto k
	}
	af = cf
j:
	dX = af - 5
	dY = af - 4
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 4
	d0 = dX + dZ
	cg = dY + dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	d2 = -2139062144
	if (16843008-d1|d1)&d2 == d2 {
		dX = d0
		dY = cg
		goto bH
	}
	d3 = d0
	ch = cg
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 1
	d5 = d3 + d4
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if gZ != 0 {
		d3 = d5
		ch = ch + d4
		goto bI
	}
	ax = d5
k:
	d6 = ax - h
bJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d6
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d7
	bc = d + 96
	ci = h
	cj = d7
	goto as
bG:
	d6 = 0
	goto bJ
at:
	m.StepsLeft = b - 1
	g1 = Fn1608(m, 16810813, bc)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		v = e
		w = bc
		x = ci
		y = cj
		z = ce
		A = i
		B = j
		C = k
		D = 3
		goto a
	}
	bd = g1
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bd
	if bd != 0 {
		goto bK
	}
	d8 = 7
bL:
	d9 = d8
	goto aw
bK:
	d8 = 0
	goto bL
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	goto ay
az:
	if ag != 0 {
		aC = ag
		bl = be
		bm = bf
		goto A
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g6 = base.B2i32(bg == 0)
	if bg == 0 {
		aC = ag
		bl = bg
		bm = g6
		goto A
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+56))
	I = ea + bg
	eb = E - ea
	if eb < 0 {
		goto bM
	}
	cq = eb
bN:
	en = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cq
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = en
	bk = d + 48
	az = cq
	aA = en
	goto aA
bM:
	if I&3 == 0 {
		ah = I
		goto l
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if g7 == 0 {
		goto bO
	}
	bh = I + 1
	if bh&3 == 0 {
		ah = bh
		goto l
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if g8 == 0 {
		ay = bh
		goto m
	}
	bi = I + 2
	if bi&3 == 0 {
		ah = bi
		goto l
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if g9 == 0 {
		ay = bi
		goto m
	}
	ec = 3
	bj = I + ec
	if bj&ec == 0 {
		ah = bj
		goto l
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if ha == 0 {
		ay = bj
		goto m
	}
	cn = I + 4
	if cn&3 != 0 {
		ay = cn
		goto m
	}
	ah = cn
l:
	ed = ah - 5
	ee = ah - 4
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = 4
	eg = ed + ef
	co = ee + ef
	eh = *(*int32)(unsafe.Add(a, uint32(co)))
	ei = -2139062144
	if (16843008-eh|eh)&ei == ei {
		ed = eg
		ee = co
		goto bP
	}
	ej = eg
	cp = co
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = 1
	el = ej + ek
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if hb != 0 {
		ej = el
		cp = cp + ek
		goto bQ
	}
	ay = el
m:
	em = ay - I
bR:
	cq = em
	goto bN
bO:
	em = 0
	goto bR
aB:
	m.StepsLeft = b - 1
	hd = Fn1608(m, 16810813, bk)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		v = e
		w = bk
		x = az
		y = aA
		z = n
		A = i
		B = j
		C = k
		D = 4
		goto a
	}
	aB = hd
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aB
	if aB != 0 {
		eo = aB
		ep = az
		cr = aA
		goto aG
	}
	f = 7
	W = az
	S = aA
	J = n
	K = i
	L = j
	N = k
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	if aC != 0 {
		f = aC
		W = bl
		S = bm
		J = n
		K = i
		L = j
		N = k
		goto b
	}
	goto aF
aH:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = -1
	eq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cs = eq
	bn = base.B2i32(hi <= eq)
	goto aI
aJ:
	er = hj
	goto aK
aL:
	bo = cs
	es = bn
	et = cr
	eu = i
	ev = j
	ew = k
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = m.G1
	if hk == 0 {
		goto bT
	}
	aD = es
	aE = et
	ai = eu
	aj = ev
	Q = ew
bU:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(p == 5) != 0 {
		goto bV
	}
	R = bo
bW:
	hr = m.G1
	if hr == 0 {
		goto bX
	}
	bp = aD
	ct = aE
bY:
	ht = m.G1
	if ht == 0 {
		goto bZ
	}
	bq = bp
	br = ct
	bs = ai
	ak = aj
b0:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(p == 6) != 0 {
		goto b1
	}
	cu = br
b2:
	hC = m.G1
	if hC == 0 {
		goto b3
	}
	eE = R
	eF = bq
	eG = cu
	eH = bs
b4:
	cw = eE
	cx = eF
	bu = eG
	bv = eH
	bw = ak
F:
	hE = m.G1
	if hE == 0 {
		goto b5
	}
	eK = cw
	eL = cx
b6:
	eM = eK
	eN = eL
	eO = bu
	eP = bv
	eQ = bw
	eR = Q
	goto aM
bT:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+36))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = hn
	aE = d + 140
	ai = d + 136
	aj = d + 132
	Q = hm
	goto bU
bV:
	m.StepsLeft = b - 1
	hp = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aD, bo, aE, ai, aj)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		v = e
		w = bo
		x = aD
		y = aE
		z = n
		A = ai
		B = aj
		C = Q
		D = 5
		goto a
	}
	R = hp
	goto bW
bX:
	if R != 0 {
		f = R
		W = aD
		S = aE
		J = n
		K = ai
		L = aj
		N = Q
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(d)+136))
	bp = base.B2i32(ex != hs)
	ct = ex
	goto bY
bZ:
	if bp != 0 {
		cw = R
		cx = bp
		bu = ct
		bv = ai
		bw = aj
		goto F
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+140))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+28))
	hy = *(*int32)(unsafe.Add(a, uint32(d)+132))
	bq = hy
	br = hu
	bs = hv
	ak = hx
	goto b0
b1:
	m.StepsLeft = b - 1
	hA = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, br, bs)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		v = e
		w = R
		x = bq
		y = br
		z = n
		A = bs
		B = ak
		C = Q
		D = 6
		goto a
	}
	cu = hA
	goto b2
b3:
	al = bq + cu - 1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+132))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ey = 0
	ez = base.B2i32(ey <= hD)
	if ez == ey {
		goto b7
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	cv = base.B2i32(V < bt)
	if V < bt {
		f = R
		W = al
		S = cv
		J = n
		K = V
		L = ak
		N = Q
		goto b
	}
	eA = base.B2i32(al <= V)
	if al <= V {
		cw = eA
		cx = al
		bu = cv
		bv = V
		bw = ak
		goto F
	}
	eB = eA
	eC = cv
	eD = V
b8:
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	eE = eB
	eF = al
	eG = eC
	eH = eD
	goto b4
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bt
	eB = R
	eC = bt
	eD = ez
	goto b8
b5:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = hF + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aF
	eI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eJ = base.B2i32(aF < eI)
	if aF < eI {
		bo = aF
		es = eJ
		et = bu
		eu = bv
		ev = bw
		ew = Q
		goto bS
	}
	eK = aF
	eL = eJ
	goto b6
aN:
	eS = eM
	goto aO
aP:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hI != e {
		aM = f
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bx = base.B2i32(hJ == 0)
	goto aQ
aR:
	if bx != 0 {
		fp = e
		aK = f
		fq = bx
		fr = S
		goto bb
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = eT
	aG = base.B2i32(eT < 0)
	goto aS
aT:
	if aG != 0 {
		bD = e
		an = f
		aI = T
		goto C
	}
	eU = base.B2i32(e < T)
	if e < T {
		bD = eU
		an = f
		aI = T
		goto C
	}
	cy = eU
	goto aU
aV:
	if f != 0 {
		cF = cy
		cG = f
		cH = T
		goto B
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cz == 0 {
		cF = cz
		cG = f
		cH = T
		goto B
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = eV + cz
	eW = E - eV
	if eW < 0 {
		goto b9
	}
	e8 = eW
ca:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e8
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e9
	bB = d + 32
	cD = t
	cE = e9
	goto aW
b9:
	if t&3 == 0 {
		am = t
		goto n
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if hN == 0 {
		goto cb
	}
	by = t + 1
	if by&3 == 0 {
		am = by
		goto n
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if hO == 0 {
		aH = by
		goto o
	}
	bz = t + 2
	if bz&3 == 0 {
		am = bz
		goto n
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if hP == 0 {
		aH = bz
		goto o
	}
	eX = 3
	bA = t + eX
	if bA&eX == 0 {
		am = bA
		goto n
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if hQ == 0 {
		aH = bA
		goto o
	}
	cA = t + 4
	if cA&3 != 0 {
		aH = cA
		goto o
	}
	am = cA
n:
	eY = am - 5
	eZ = am - 4
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = 4
	e1 = eY + e0
	cB = eZ + e0
	e2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	e3 = -2139062144
	if (16843008-e2|e2)&e3 == e3 {
		eY = e1
		eZ = cB
		goto cc
	}
	e4 = e1
	cC = cB
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = 1
	e6 = e4 + e5
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if hR != 0 {
		e4 = e6
		cC = cC + e5
		goto cd
	}
	aH = e6
o:
	e7 = aH - t
ce:
	e8 = e7
	goto ca
cb:
	e7 = 0
	goto ce
aX:
	m.StepsLeft = b - 1
	hT = Fn1608(m, 16810813, bB)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		v = bB
		w = cD
		x = cE
		y = aG
		z = J
		A = K
		B = L
		C = N
		D = 7
		goto a
	}
	bC = hT
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bC
	if bC != 0 {
		goto cf
	}
	fa = 7
cg:
	fb = fa
	goto a0
cf:
	fa = 0
	goto cg
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	goto a2
a3:
	if an != 0 {
		cO = bD
		cP = an
		cQ = aI
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		cO = q
		cP = an
		cQ = aI
		goto D
	}
	if q&3 == 0 {
		ao = q
		goto p
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if hY == 0 {
		goto ch
	}
	bE = q + 1
	if bE&3 == 0 {
		ao = bE
		goto p
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if hZ == 0 {
		aJ = bE
		goto q
	}
	bF = q + 2
	if bF&3 == 0 {
		ao = bF
		goto p
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if h0 == 0 {
		aJ = bF
		goto q
	}
	fc = 3
	bG = q + fc
	if bG&fc == 0 {
		ao = bG
		goto p
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if h1 == 0 {
		aJ = bG
		goto q
	}
	cI = q + 4
	if cI&3 != 0 {
		aJ = cI
		goto q
	}
	ao = cI
p:
	fd = ao - 5
	fe = ao - 4
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = 4
	fg = fd + ff
	cJ = fe + ff
	fh = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fi = -2139062144
	if (16843008-fh|fh)&fi == fi {
		fd = fg
		fe = cJ
		goto ci
	}
	fj = fg
	cK = cJ
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = 1
	fl = fj + fk
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if h2 != 0 {
		fj = fl
		cK = cK + fk
		goto cj
	}
	aJ = fl
q:
	cL = aJ - q
ck:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fm
	bH = d + 16
	cM = cL
	cN = fm
	goto a4
ch:
	cL = 0
	goto ck
a5:
	m.StepsLeft = b - 1
	h4 = Fn1608(m, 16810813, bH)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		v = bH
		w = cM
		x = cN
		y = aG
		z = J
		A = K
		B = L
		C = N
		D = 8
		goto a
	}
	bI = h4
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bI
	if bI != 0 {
		goto cl
	}
	fn = 7
cm:
	fo = fn
	goto a8
cl:
	fn = 0
	goto cm
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	goto ba
bc:
	if aK != 0 {
		cW = aK
		goto E
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fs == 0 {
		cW = aK
		goto E
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+56))
	u = ft + fs
	fu = E - ft
	if fu < 0 {
		goto cn
	}
	cU = fu
co:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(d))) = fG
	fH = cU
	cV = u
	fI = fG
	goto bd
cn:
	if u&3 == 0 {
		ap = u
		goto r
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if h9 == 0 {
		goto cp
	}
	bJ = u + 1
	if bJ&3 == 0 {
		ap = bJ
		goto r
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if ia == 0 {
		aL = bJ
		goto s
	}
	bK = u + 2
	if bK&3 == 0 {
		ap = bK
		goto r
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ib == 0 {
		aL = bK
		goto s
	}
	fv = 3
	bL = u + fv
	if bL&fv == 0 {
		ap = bL
		goto r
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if ic == 0 {
		aL = bL
		goto s
	}
	cR = u + 4
	if cR&3 != 0 {
		aL = cR
		goto s
	}
	ap = cR
r:
	fw = ap - 5
	fx = ap - 4
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = 4
	fz = fw + fy
	cS = fx + fy
	fA = *(*int32)(unsafe.Add(a, uint32(cS)))
	fB = -2139062144
	if (16843008-fA|fA)&fB == fB {
		fw = fz
		fx = cS
		goto cq
	}
	fC = fz
	cT = cS
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = 1
	fE = fC + fD
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if id != 0 {
		fC = fE
		cT = cT + fD
		goto cr
	}
	aL = fE
s:
	fF = aL - u
cs:
	cU = fF
	goto co
cp:
	fF = 0
	goto cs
be:
	m.StepsLeft = b - 1
	ig = Fn1608(m, 16810813, d)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		v = fH
		w = cV
		x = fI
		y = fr
		z = J
		A = K
		B = L
		C = N
		D = 9
		goto a
	}
	bM = ig
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bM
	if bM != 0 {
		goto ct
	}
	fJ = 7
cu:
	fK = fJ
	goto bh
ct:
	fJ = 0
	goto cu
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	goto bj
bk:
	m.G0 = d + 144
	m.StepsLeft = b
	return aM
}
func Fn3224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f0, f1, f2, f3, f4, B, f5, f6, f7, f8, f9, ga, gb, t, cn int32
	var co, cp, cq, cr, e, gc, gd, ge, gf, gg, gh, gi, c, gj, d, aQ int32
	var cs, y, w, gk, d5, bm, bn, ar, bo, bp, gl, gm, d6, d7, gn, gp int32
	var d8, aR, ct, cu, C, ah, d9, cv, gq, J, ea, eb, D, K, L, N int32
	var cw, gr, bq, cx, cy, cz, cA, cB, gs, ec, ed, gt, gu, E, ai, aj int32
	var br, as, aS, gv, at, gw, ee, bs, f, gx, cC, F, gy, ef, eg, gz int32
	var bt, bu, gA, bv, gB, gC, au, gD, eh, gE, cD, ei, ej, ek, av, bw int32
	var aw, gF, gG, gH, x, gI, cE, gJ, gK, el, em, en, cF, gL, eo, gM int32
	var gN, cG, gO, ax, gP, ep, gQ, gR, gS, gT, gU, cH, gV, gW, u, eq int32
	var gX, gY, gZ, g0, g1, g2, g3, ay, g4, cI, g5, g6, er, es, cJ, g7 int32
	var et, g8, g9, eu, ha, hb, az, hc, hd, ev, he, hf, hg, hh, hi, hj int32
	var hk, hl, hm, ew, hn, ho, ex, hp, aT, aU, hq, hr, hs, ht, hu, hv int32
	var cK, hw, hx, hy, hz, hA, hB, bx, hC, hD, hE, hF, hG, by, hH, hI int32
	var hJ, ey, ez, eA, hK, hL, hM, hN, hO, hP, hQ, cL, hR, hS, cM, eB int32
	var hT, bz, bA, cN, hU, eC, hV, hW, O, hX, cO, hY, hZ, h0, eD, h1 int32
	var h2, eE, eF, eG, h3, h4, h5, h6, h7, h8, bB, h9, ia, ib, eH, ic int32
	var cP, id, v, aV, cQ, aA, aB, ie, eI, ig, ih, ak, ii, eJ, eK, eL int32
	var eM, eN, bC, aW, al, P, ij, ik, bD, eO, il, im, in, aX, io, cR int32
	var cS, ip, eP, eQ, eR, am, iq, eS, cT, bE, ir, is, it, z, iu, cU int32
	var eT, iv, iw, aC, cV, ix, cW, Q, eU, iy, cX, iz, cY, eV, bF, cZ int32
	var c0, iA, iB, R, S, G, T, iC, c1, c2, iD, iE, iF, c3, iG, bG int32
	var bH, c4, c5, c6, c7, c8, iH, eW, iI, iJ, iK, iL, iM, bI, iN, iO int32
	var iP, iQ, c9, da, db, eX, iR, iS, iT, iU, iV, iW, iX, dc, iY, iZ int32
	var aD, bJ, bK, an, i0, eY, i1, i2, i3, i4, dd, i5, de, i6, i7, eZ int32
	var i8, e0, e1, i9, ja, jb, jc, jd, je, bL, jf, jg, jh, e2, ji, df int32
	var jj, bM, bN, aY, bO, bP, bQ, bR, jk, e3, e4, e5, e6, e7, e8, e9 int32
	var jl, fa, dg, fb, fc, fd, fe, ff, fg, jm, bS, aZ, a0, a1, a2, a3 int32
	var a4, a5, jn, jo, bT, jp, jq, jr, bU, dh, bV, di, dj, dk, dl, dm int32
	var js, jt, fh, U, bW, a6, bX, bY, bZ, b0, b1, ju, fi, jv, jw, b2 int32
	var fj, dn, fk, jx, fl, fm, a7, aE, aF, aG, aH, aI, aJ, aK, jy, jz int32
	var jA, jB, a8, fn, jC, a9, jD, jE, jF, jG, jH, ba, jI, jJ, jK, jL int32
	var jM, bb, aL, fo, fp, do, jN, jO, jP, jQ, jR, jS, jT, b3, jU, jV int32
	var fq, jW, jX, dp, V, jY, b4, jZ, fr, j0, j1, b5, j2, j3, b6, j4 int32
	var j5, fs, j6, dq, j7, j8, j9, dr, ds, dt, ka, ft, kb, kc, kd, du int32
	var dv, dw, dx, dy, ke, kf, kg, kh, ki, kj, bc, kk, kl, km, kn, ko int32
	var fu, fv, dz, kp, kq, kr, ks, dA, kt, W, X, Y, Z, aa, ab, ac int32
	var ad, ku, kv, kw, kx, bd, fw, ky, be, kz, kA, kB, kC, kD, bf, kE int32
	var kF, kG, kH, kI, bg, aM, fx, fy, dB, kJ, kK, kL, kM, kN, kO, kP int32
	var b7, kQ, kR, fz, kS, kT, dC, ae, kU, b8, kV, fA, kW, kX, b9, kY int32
	var kZ, ca, k0, k1, fB, k2, dD, k3, k4, k5, dE, dF, dG, k6, fC, k7 int32
	var k8, k9, dH, dI, dJ, dK, dL, la, lb, lc, ld, le, lf, bh, lg, lh int32
	var li, lj, lk, fD, fE, dM, ll, lm, cb, ln, lo, lp, lq, lr, cc, ls int32
	var lt, lu, fF, fG, fH, lv, lw, lx, ly, lz, lA, lB, dN, lC, lD, dO int32
	var fI, lE, cd, ce, dP, lF, fJ, lG, lH, af, lI, dQ, lJ, lK, lL, fK int32
	var lM, lN, fL, fM, fN, lO, lP, lQ, lR, lS, lT, cf, lU, lV, lW, fO int32
	var lX, fP, lY, g, h, i, j, k, l, n, o, lZ, l2, l3, l4, l5 int32
	var l6, H, l7, l8, l9 int32
	var fQ, ma, mb, s, p, bi, mc, ao, md, me, dR, dS, mf, dT, dU, fR float64
	var mg, bj, aN, dV, cg, mh, dW, A, dX, ch, ci, fS, fT, fU, fV, bk float64
	var bl, dY, dZ, cj, ck, cl, ag, mi, aO, fW, fX, d0, mj, cm, ap, I float64
	var mk, aP, fY, fZ, d1, ml, d2, mm, d3, q, r float64
	var d4 int64
	_, _ = kb, k7
	aq = 0
	fQ = float64(0)
	f0 = m.G1
	if f0 == 2 {
		goto y
	}
	t = l0
	cn = l1
	co = aq
	cp = aq
	cq = aq
	cr = aq
	e = aq
	s = fQ
	p = fQ
z:
	gc = m.G1
	if gc == 2 {
		goto A
	}
	c = aq
B:
	gj = m.G1
	if gj == 0 {
		goto C
	}
	bq = t
	cx = cn
	cy = co
	cz = cp
	cA = cq
	cB = cr
D:
	gs = m.G1
	ec = 0
	if base.B2i32(gs == ec)|base.B2i32(c == ec) != 0 {
		goto E
	}
F:
	gu = m.G1
	if gu == 0 {
		goto G
	}
	E = bq
	ai = cx
	aj = cy
	br = cz
	as = cA
	aS = cB
i:
	gv = m.G1
	if gv != 0 {
		goto H
	}
	at = base.B2i32(ai&1 == 0)
I:
	gw = m.G1
	if gw == 0 {
		goto J
	}
	bs = ai
	f = aS
K:
	gx = m.G1
	if gx == 0 {
		goto L
	}
	cC = bs
	F = as
M:
	gy = m.G1
	if gy == 0 {
		goto N
	}
	bt = cC
	bu = at
O:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(c == 1) != 0 {
		goto P
	}
	au = aj
Q:
	gD = m.G1
	if gD == 0 {
		goto R
	}
	ej = bt
	ek = bu
S:
	av = ej
	bw = au
	aw = ek
T:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(c == 2) != 0 {
		goto U
	}
	x = bw
V:
	gI = m.G1
	if gI != 0 {
		goto W
	}
	cE = x & 1
X:
	gJ = m.G1
	if cE|gJ == 0 {
		goto Y
	}
	cF = cE
Z:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(c == 3) != 0 {
		goto aa
	}
	cG = cF
ab:
	gO = m.G1
	if gO == 0 {
		goto ac
	}
	ax = cG
j:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	dV = s
ae:
	hA = m.G1
	if hA != 0 {
		goto af
	}
	cg = base.F64_div(float64(1), dV)
ag:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(c == 5) != 0 {
		goto ah
	}
	cP = ax
ai:
	id = m.G1
	if id == 0 {
		goto aj
	}
	v = cP
	aV = av
	cQ = x
	aA = aw
	aB = F
	A = cg
ak:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	ak = cQ
am:
	ii = m.G1
	if ii == 0 {
		goto an
	}
	eK = aV
	eL = aA
	eM = e
ao:
	eN = eK
	bC = ak
	aW = eL
	al = aB
	P = eM
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = m.G1
	ik = m.G1
	if ik != 0 {
		goto aq
	}
	bD = base.B2i32(aW == 0)
ar:
	if bD != 0 {
		goto as
	}
	eO = 1
at:
	if eO != 0 {
		goto au
	}
	cS = bC
av:
	ip = m.G1
	if ip == 0 {
		goto aw
	}
	eR = bD
	am = cS
ax:
	iq = m.G1
	if iq == 0 {
		goto ay
	}
	cT = eR
	bE = aW
az:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(c == 8) != 0 {
		goto aA
	}
	z = bE
aB:
	iu = m.G1
	if iu == 0 {
		goto aC
	}
	bF = cT
	cZ = am
	c0 = al
aD:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(c == 9) != 0 {
		goto aE
	}
aF:
	R = bF
	S = cZ
	G = z
	T = c0
d:
	iC = m.G1
	if iC == 0 {
		goto aG
	}
	c2 = P
aH:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(c == 10) != 0 {
		goto aI
	}
	c3 = v
aJ:
	iG = m.G1
	if iG == 0 {
		goto aK
	}
	bG = c3
	bH = R
	c4 = S
	c5 = G
	c6 = T
	c7 = f
	c8 = c2
	dX = A
aL:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(c == 11) != 0 {
		goto aM
	}
	df = bG
aN:
	jj = m.G1
	if jj == 0 {
		goto aO
	}
	bM = df
	bN = bH
	aY = c4
	bO = c5
	bP = c6
	bQ = c7
	bR = c8
	ch = dX
	ci = p
aP:
	jk = m.G1
	if jk == 0 {
		goto aQ
	}
	e3 = bM
	e4 = bN
	e5 = aY
	e6 = bO
	e7 = bP
	e8 = bQ
	e9 = bR
	fS = ch
	fT = ci
aR:
	jl = m.G1
	if jl != 0 {
		goto aS
	}
	fa = 3
aT:
	dg = fa
	fb = e4
	fc = e5
	fd = e6
	fe = e7
	ff = e8
	fg = e9
	fU = fS
	fV = fT
aU:
	jm = m.G1
	if jm == 0 {
		goto aV
	}
	bS = dg
	aZ = fb
	a0 = fc
	a1 = fd
	a2 = c
	a3 = fe
	a4 = ff
	a5 = fg
	bk = fU
	bl = fV
k:
	jn = m.G1
	if jn == 0 {
		goto aW
	}
	bT = bS
aX:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(a2 == 12) != 0 {
		goto aY
	}
aZ:
	jr = m.G1
	if jr == 0 {
		goto a0
	}
	bU = bT
	dh = aZ
	bV = a0
	di = a1
	dj = a2
	dk = a3
	dl = a4
	dm = a5
	dY = bk
	dZ = bl
a1:
	js = m.G1
	if js == 0 {
		goto a2
	}
	fh = bV
a3:
	U = bU
	bW = dh
	a6 = fh
	bX = di
	bY = dj
	bZ = dk
	b0 = dl
	b1 = dm
	cj = dY
	ck = dZ
a4:
	ju = m.G1
	if ju == 0 {
		goto a5
	}
a6:
	a7 = U
	aE = bW
	aF = a6
	aG = bX
	aH = bY
	aI = bZ
	aJ = b0
	aK = b1
	cl = cj
	ag = ck
n:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(aH == 13) != 0 {
		goto a7
	}
	aO = cl
a8:
	jA = m.G1
	jB = m.G1
	if jB != 0 {
		goto a9
	}
	a8 = base.F64_ne(base.F64_abs(aO), math.Float64frombits(uint64(0x7ff0000000000000)))
ba:
	if a8 != 0 {
		goto bb
	}
	fn = 1
bc:
	if fn != 0 {
		goto bd
	}
	dz = a8
	d0 = aO
be:
	kp = m.G1
	if kp == 0 {
		goto bf
	}
	cm = d0
bg:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(aH == 15) != 0 {
		goto bh
	}
	dA = dz
bi:
	kt = m.G1
	if kt == 0 {
		goto bj
	}
	W = dA
	X = aE
	Y = aF
	Z = aG
	aa = aH
	ab = aI
	ac = aJ
	ad = aK
	ap = cm
	I = ag
e:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(aa == 16) != 0 {
		goto bk
	}
	aP = ap
bl:
	kw = m.G1
	kx = m.G1
	if kx != 0 {
		goto bm
	}
	bd = base.F64_ne(base.F64_abs(aP), math.Float64frombits(uint64(0x7ff0000000000000)))
bn:
	if bd != 0 {
		goto bo
	}
	fw = 1
bp:
	if fw != 0 {
		goto bq
	}
	dM = bd
	d1 = aP
br:
	ll = m.G1
	if ll == 0 {
		goto bs
	}
	d2 = d1
bt:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(aa == 18) != 0 {
		goto bu
	}
	fP = dM
bv:
	lY = m.G1
	if lY == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 44
	f4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(B)))
	f6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ma = *(*float64)(unsafe.Add(a, uint32(B)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ga = *(*int32)(unsafe.Add(a, uint32(B)+32))
	mb = *(*float64)(unsafe.Add(a, uint32(B)+36))
	gb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = f5
	cn = gb
	co = f6
	cp = f7
	cq = f8
	cr = f9
	e = ga
	s = ma
	p = mb
	goto z
a:
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	*(*float64)(unsafe.Add(a, uint32(H)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = n
	*(*float64)(unsafe.Add(a, uint32(H)+36)) = r
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 44
	m.StepsLeft = b
	return 0
A:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	c = gi
	goto B
C:
	d = cn
	aQ = co
	cs = cp
	y = cq
	w = cr
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch d - 1 {
	case 0:
		e3 = t
		e4 = d
		e5 = aQ
		e6 = cs
		e7 = y
		e8 = w
		e9 = e
		fS = s
		fT = p
		goto aR
	default:
	case 2:
		dg = t
		fb = d
		fc = aQ
		fd = cs
		fe = y
		ff = w
		fg = e
		fU = s
		fV = p
		goto aU
	}
	gk = base.B2i32(d == 0)
	if d == 0 {
		E = t
		ai = d
		aj = aQ
		br = gk
		as = y
		aS = w
		goto i
	}
	d5 = d & 3
	if d5 != 0 {
		E = t
		ai = d
		aj = aQ
		br = d5
		as = y
		aS = w
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = bm & 31
	if bn != 10 {
		goto by
	}
	if bm&16384 != 0 {
		goto bz
	}
	d7 = d + 12
	gn = *(*int32)(unsafe.Add(a, uint32(d7)))
	gp = *(*int32)(unsafe.Add(a, uint32(d+16)))
	d8 = d7
	aR = gn
	ct = gp
bA:
	if aR == 0 {
		goto bB
	}
	cu = ct + aR<<2 - 4
	C = aR
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ah != 0 {
		goto bD
	}
	d9 = cu - 4
	cv = C - 1
	if cv != 0 {
		cu = d9
		C = cv
		goto bC
	}
	D = 1
	K = d9
	L = cv
	N = ah
b:
	cw = D & 1
	if cw != 0 {
		d = D
		aQ = K
		cs = cw
		y = L
		w = N
		goto bx
	}
	gr = *(*int32)(unsafe.Add(a, _consts[11]))
	bq = gr
	cx = D
	cy = K
	cz = cw
	cA = L
	cB = N
	goto D
by:
	ar = base.B2i32(bn != 4)
	if bn != 4 {
		E = t
		ai = d
		aj = bn
		br = ar
		as = y
		aS = w
		goto i
	}
	bi = *(*float64)(unsafe.Add(a, uint32(d+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if bo&8192 != 0 {
		W = t
		X = d
		Y = bo
		Z = ar
		aa = c
		ab = y
		ac = w
		ad = e
		ap = s
		I = bi
		goto e
	}
	if bo&16384 != 0 {
		bM = t
		bN = d
		aY = bo
		bO = ar
		bP = y
		bQ = w
		bR = e
		ch = s
		ci = bi
		goto aP
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bp == 0 {
		W = t
		X = d
		Y = bp
		Z = ar
		aa = c
		ab = y
		ac = w
		ad = e
		ap = s
		I = bi
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(t+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if gm == 0 {
		U = t
		bW = d
		a6 = bp
		bX = ar
		bY = c
		bZ = y
		b0 = w
		b1 = e
		cj = s
		ck = bi
		goto a4
	}
	a7 = t
	aE = d
	aF = bp
	aG = ar
	aH = c
	aI = y
	aJ = w
	aK = e
	cl = s
	ag = bi
	goto n
bz:
	d6 = int32(uint32(bm) >> 15)
	d8 = d6
	aR = d6 & 511
	ct = d + 12
	goto bA
bB:
	D = 1
	K = d8
	L = aR
	N = w
	goto b
bD:
	gq = base.B2i32(C != 1)
	if C != 1 {
		D = d
		K = gq
		L = C
		N = ah
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(ct)))
	if bm&8192 != 0 {
		goto bE
	}
	if 1073741824 < uint32(J) {
		D = d
		K = J
		L = C
		N = ah
		goto b
	}
	eb = 1
	D = eb - J<<(uint(eb)%32)
	K = J
	L = C
	N = ah
	goto b
bE:
	if 1073741823 < uint32(J) {
		D = d
		K = J
		L = C
		N = ah
		goto b
	}
	ea = 1
	D = J<<(uint(ea)%32) | ea
	K = J
	L = C
	N = ah
	goto b
E:
	ed = 0
	m.StepsLeft = b - 1
	Fn3887(m, bq, 16881749, ed)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		g = bq
		h = cx
		i = cy
		j = cz
		k = cA
		l = cB
		n = e
		q = s
		r = p
		o = ed
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	at = br
	goto I
J:
	if at != 0 {
		bG = E
		bH = ai
		c4 = aj
		c5 = at
		c6 = as
		c7 = aS
		c8 = e
		dX = s
		goto aL
	}
	ee = ai >> 1
	bs = base.B2i32(0 <= ee)
	f = ee
	goto K
L:
	if bs != 0 {
		v = E
		aV = bs
		cQ = aj
		aA = at
		aB = as
		A = s
		goto ak
	}
	cC = base.B2i32(uint32(f) < 3221225473)
	F = 0 - f
	goto M
N:
	if cC != 0 {
		gz = *(*int32)(unsafe.Add(a, _consts[5]))
		bt = 1
		bu = gz
		goto O
	}
	ef = 1
	eg = F << (uint(ef) % 32)
	av = eg
	bw = eg | ef
	aw = at
	goto T
P:
	bv = 1
	m.StepsLeft = b - 1
	gB = Fn3147(m, bu, bv, bv)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == bv {
		g = E
		h = bt
		i = aj
		j = bu
		k = F
		l = f
		n = e
		q = s
		r = p
		o = bv
		goto a
	}
	au = gB
	goto Q
R:
	eh = *(*int32)(unsafe.Add(a, uint32(au)))
	if eh&16384 != 0 {
		goto bF
	}
	gE = *(*int32)(unsafe.Add(a, uint32(au+16)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = F
	cD = bt
bG:
	ei = au + 12
	*(*int32)(unsafe.Add(a, uint32(ei))) = cD
	ej = cD
	ek = ei
	goto S
bF:
	*(*int32)(unsafe.Add(a, uint32(au))) = eh&-16744449 | 32768
	cD = 1073741824
	goto bG
U:
	m.StepsLeft = b - 1
	gG = Fn3224(m, E, bw)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		g = E
		h = av
		i = bw
		j = aw
		k = F
		l = f
		n = e
		q = s
		r = p
		o = 2
		goto a
	}
	x = gG
	goto V
W:
	cE = E
	goto X
Y:
	gK = base.B2i32(x == 0)
	if x == 0 {
		ax = gK
		goto j
	}
	el = x & 2
	if el != 0 {
		ax = el
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(x)))
	en = base.B2i32(em&31 != 10)
	if em&31 != 10 {
		ax = en
		goto j
	}
	cF = en
	goto Z
aa:
	eo = 3
	m.StepsLeft = b - 1
	gM = Fn6793(m, eo, x)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		g = cF
		h = av
		i = x
		j = aw
		k = F
		l = f
		n = e
		q = s
		r = p
		o = eo
		goto a
	}
	cG = gM
	goto ab
ac:
	m.StepsLeft = b
	return cG
ad:
	ep = 0
	gQ = m.G1
	if gQ == 2 {
		goto bH
	}
	u = x
	eq = ep
	ao = float64(0)
bI:
	gX = m.G1
	if gX == 2 {
		goto bJ
	}
	ay = ep
bK:
	g4 = m.G1
	if g4 != 0 {
		goto bL
	}
	cI = base.B2i32(u == 0)
bM:
	g5 = m.G1
	if g5 == 0 {
		goto bN
	}
	cJ = cI
bO:
	g7 = m.G1
	et = 0
	if base.B2i32(g7 == et)|base.B2i32(ay == et) != 0 {
		goto bP
	}
bQ:
	g9 = m.G1
	if g9 == 0 {
		goto bR
	}
	eu = cJ
bS:
	ha = m.G1
	if ha == 0 {
		goto bT
	}
	az = eu
bU:
	hc = m.G1
	if hc == 0 {
		goto bV
	}
bW:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(ay == 1) != 0 {
		goto bX
	}
	dR = ao
bY:
	hf = m.G1
	if hf == 0 {
		goto bZ
	}
	dS = dR
b0:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(ay == 2) != 0 {
		goto b1
	}
	dT = dS
b2:
	hi = m.G1
	if hi == 0 {
		goto b3
	}
	dU = dT
b4:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(ay == 3) != 0 {
		goto b5
	}
b6:
	hl = m.G1
	if hl == 0 {
		goto b7
	}
	fR = dU
b8:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(ay == 4) != 0 {
		goto b9
	}
	ex = u
ca:
	hp = m.G1
	if hp == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hz = m.G1
	if hz == 1 {
		g = ax
		h = av
		i = x
		j = aw
		k = F
		l = f
		n = e
		q = s
		r = p
		o = 4
		goto a
	}
	dV = aN
	goto ae
bH:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 16
	gU = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(cH)))
	gW = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	mc = *(*float64)(unsafe.Add(a, uint32(cH)+8))
	u = gV
	eq = gW
	ao = mc
	goto bI
f:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = aU
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = u
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = aT
	*(*float64)(unsafe.Add(a, uint32(cK)+8)) = bj
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 16
	aN = float64(0)
	goto c
bJ:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	ay = g3
	goto bK
bL:
	cI = eq
	goto bM
bN:
	if cI == 0 {
		goto cc
	}
cd:
	er = 0
	es = base.B2i32(u&1 == er)
	if es == er {
		goto ce
	}
	cJ = es
	goto bO
cc:
	g6 = base.B2i32(u&3 == 0)
	if u&3 == 0 {
		eu = g6
		goto bS
	}
	goto cd
ce:
	aN = base.F64_convert_i32_s(u >> 1)
	goto c
bP:
	m.StepsLeft = b - 1
	Fn3930(m, u, 16798671)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		aT = cJ
		bj = ao
		aU = 0
		goto f
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	hb = *(*int32)(unsafe.Add(a, uint32(u)))
	az = hb&31 - 4
	goto bU
bV:
	switch az {
	case 0:
		goto cf
	case 1:
		dU = ao
		goto b4
	default:
		fR = ao
		goto b8
	case 6:
	case 11:
		dS = ao
		goto b0
	}
	goto bW
cf:
	md = *(*float64)(unsafe.Add(a, uint32(u+12)))
	aN = md
	goto c
bX:
	m.StepsLeft = b - 1
	me = Fn3195(m, u)
	a = m.M
	b = m.StepsLeft
	ev = 1
	he = m.G1
	if he == ev {
		aT = az
		bj = ao
		aU = ev
		goto f
	}
	dR = me
	goto bY
bZ:
	aN = dR
	goto c
b1:
	m.StepsLeft = b - 1
	mf = Fn6006(m, u)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aT = az
		bj = dS
		aU = 2
		goto f
	}
	dT = mf
	goto b2
b3:
	aN = dT
	goto c
b5:
	m.StepsLeft = b - 1
	Fn3930(m, u, 16798671)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		aT = az
		bj = dU
		aU = 3
		goto f
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	ew = 4
	m.StepsLeft = b - 1
	hn = Fn5985(m, u, ew, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		aT = az
		bj = fR
		aU = ew
		goto f
	}
	ex = hn
	goto ca
cb:
	mg = *(*float64)(unsafe.Add(a, uint32(ex+12)))
	aN = mg
	goto c
af:
	cg = dV
	goto ag
ah:
	bx = 0
	hC = m.G1
	if hC == 2 {
		goto cg
	}
	dW = cg
	ey = bx
	ez = bx
	eA = bx
ch:
	hK = m.G1
	if hK == 2 {
		goto ci
	}
	cL = bx
cj:
	hR = m.G1
	if hR == 0 {
		goto ck
	}
	bz = ey
	bA = ez
	cN = eA
cl:
	hU = m.G1
	eC = 0
	if base.B2i32(hU == eC)|base.B2i32(cL == eC) != 0 {
		goto cm
	}
	O = bz
cn:
	hX = m.G1
	if hX == 0 {
		goto co
	}
	cO = bA
cp:
	hY = m.G1
	if hY == 0 {
		goto cq
	}
cr:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(cL == 1) != 0 {
		goto cs
	}
g:
	h2 = m.G1
	if h2 == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ic = m.G1
	if ic == 1 {
		g = ax
		h = av
		i = x
		j = aw
		k = F
		l = f
		n = e
		q = cg
		r = p
		o = 5
		goto a
	}
	cP = eH
	goto ai
cg:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 20
	hG = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hG)))
	mh = *(*float64)(unsafe.Add(a, uint32(by)))
	hH = *(*int32)(unsafe.Add(a, uint32(by)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(by)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(by)+8))
	dW = mh
	ey = hJ
	ez = hH
	eA = hI
	goto ch
p:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = eG
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*float64)(unsafe.Add(a, uint32(bB))) = dW
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = cN
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 20
	eH = 0
	goto o
ci:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	cL = hQ
	goto cj
ck:
	hS = m.G0
	cM = hS - 16
	m.G0 = cM
	eB = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = eB
	hT = *(*int32)(unsafe.Add(a, _consts[49]))
	bz = eB
	bA = hT
	cN = cM
	goto cl
cm:
	m.StepsLeft = b - 1
	hV = Fn4356(m, bz, bA, 4, 20)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		eE = bz
		eF = bA
		eG = 0
		goto p
	}
	O = hV
	goto cn
co:
	*(*float64)(unsafe.Add(a, uint32(O+12))) = dW
	cO = base.B2i32(O == 0)
	goto cp
cq:
	if cO != 0 {
		goto g
	}
	if O&3 != 0 {
		goto g
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if hZ&8 != 0 {
		goto g
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn8322(m, O)
	a = m.M
	b = m.StepsLeft
	eD = 1
	h1 = m.G1
	if h1 == eD {
		eE = O
		eF = cO
		eG = eD
		goto p
	}
	goto g
ct:
	m.G0 = cN + 16
	eH = O
	goto o
aj:
	m.StepsLeft = b
	return cP
al:
	eI = 1
	m.StepsLeft = b - 1
	ig = Fn3173(m, v, eI, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == eI {
		g = v
		h = aV
		i = cQ
		j = aA
		k = aB
		l = f
		n = e
		q = A
		r = p
		o = 6
		goto a
	}
	ak = ig
	goto am
an:
	if 2147483648 < uint32(ak) {
		bS = v
		aZ = aV
		a0 = ak
		a1 = aA
		a2 = c
		a3 = aB
		a4 = f
		a5 = e
		bk = A
		bl = p
		goto k
	}
	d4 = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(ak)
	if base.I32_wrap_i64(int64(uint64(d4)>>32)) != 0 {
		bS = v
		aZ = aV
		a0 = ak
		a1 = aA
		a2 = c
		a3 = aB
		a4 = f
		a5 = e
		bk = A
		bl = p
		goto k
	}
	eJ = base.B2i32(base.I32_wrap_i64(d4) < 0)
	if base.I32_wrap_i64(d4) < 0 {
		bS = v
		aZ = eJ
		a0 = ak
		a1 = aA
		a2 = c
		a3 = aB
		a4 = f
		a5 = e
		bk = A
		bl = p
		goto k
	}
	eK = eJ
	eL = 0
	eM = 1073741824
	goto ao
aq:
	bD = eN
	goto ar
as:
	eO = ij
	goto at
au:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(c == 7) != 0 {
		goto cu
	}
	aX = bC
cv:
	io = m.G1
	if io == 0 {
		goto cw
	}
	cS = aX
	goto av
cu:
	m.StepsLeft = b - 1
	im = Fn3212(m, aW)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		g = v
		h = bD
		i = bC
		j = aW
		k = al
		l = f
		n = P
		q = A
		r = p
		o = 7
		goto a
	}
	aX = im
	goto cv
cw:
	cR = f & P
	if cR != 0 {
		eR = cR
		am = aX
		goto ax
	}
	R = cR
	S = aX
	G = aX
	T = al
	goto d
aw:
	eP = f & P
	if eP != 0 {
		goto cx
	}
	eQ = 0
cy:
	R = eP
	S = cS
	G = eQ
	T = al
	goto d
cx:
	eQ = v
	goto cy
ay:
	eS = base.B2i32(am == 0)
	if am == 0 {
		R = eS
		S = am
		G = v
		T = al
		goto d
	}
	cT = eS
	bE = v
	goto az
aA:
	m.StepsLeft = b - 1
	is = Fn3211(m, am, bE)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		g = v
		h = cT
		i = am
		j = bE
		k = al
		l = f
		n = P
		q = A
		r = p
		o = 8
		goto a
	}
	z = is
	goto aB
aC:
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	eT = cU & 16384
	if eT != 0 {
		goto cz
	}
	iv = *(*int32)(unsafe.Add(a, uint32(z+12)))
	iw = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aC = iv
	cV = iw
cA:
	ix = base.B2i32(aC == 0)
	if aC == 0 {
		R = ix
		S = cV
		G = z
		T = aC
		goto d
	}
	cW = cV + aC<<2 - 4
	Q = aC
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 1 {
		goto cC
	}
	cX = Q
cD:
	if eT == 0 {
		goto cE
	}
	cY = int32(uint32(cU)>>15) & 511
cF:
	eV = base.B2i32(uint32(cY) <= uint32(Q))
	if uint32(cY) <= uint32(Q) {
		R = Q
		S = eV
		G = z
		T = cX
		goto d
	}
	bF = Q
	cZ = eV
	c0 = cX
	goto aD
cz:
	aC = int32(uint32(cU)>>15) & 511
	cV = z + 12
	goto cA
cC:
	eU = Q - 1
	iy = *(*int32)(unsafe.Add(a, uint32(cW)))
	if iy == 0 {
		cW = cW - 4
		Q = eU
		goto cB
	}
	cX = eU
	goto cD
cE:
	iz = *(*int32)(unsafe.Add(a, uint32(z+12)))
	cY = iz
	goto cF
aE:
	m.StepsLeft = b - 1
	Fn3155(m, z, bF)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		g = v
		h = bF
		i = cZ
		j = z
		k = c0
		l = f
		n = P
		q = A
		r = p
		o = 9
		goto a
	}
	goto aF
aG:
	c1 = int32(uint32(P) >> 1)
	if c1 != 0 {
		eN = R
		bC = S
		aW = G
		al = T
		P = c1
		goto ap
	}
	c2 = c1
	goto aH
aI:
	m.StepsLeft = b - 1
	iE = Fn3162(m, G)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		g = v
		h = R
		i = S
		j = G
		k = T
		l = f
		n = c2
		q = A
		r = p
		o = 10
		goto a
	}
	c3 = iE
	goto aJ
aK:
	m.StepsLeft = b
	return c3
aM:
	eW = 0
	iI = m.G1
	if iI == 2 {
		goto cG
	}
	c9 = bG
	da = bH
	db = 134
	eX = eW
cH:
	iR = m.G1
	if iR == 2 {
		goto cI
	}
	dc = eW
cJ:
	iY = m.G1
	if iY == 0 {
		goto cK
	}
	bJ = c9
	bK = da
	an = eX
cL:
	i0 = m.G1
	eY = 0
	if base.B2i32(i0 == eY)|base.B2i32(dc == eY) != 0 {
		goto cM
	}
cN:
	i2 = m.G1
	if i2 == 0 {
		goto cO
	}
	dd = bJ
cP:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(dc == 1) != 0 {
		goto cQ
	}
	eZ = bK
cR:
	i8 = m.G1
	if i8 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ji = m.G1
	if ji == 1 {
		g = bG
		h = bH
		i = c4
		j = c5
		k = c6
		l = c7
		n = c8
		q = dX
		r = p
		o = 11
		goto a
	}
	df = e2
	goto aN
cG:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(bI)))
	iO = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	c9 = iN
	da = iO
	db = iP
	eX = iQ
	goto cH
r:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = e1
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = e0
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = an
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 16
	e2 = 0
	goto q
cI:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dc = iX
	goto cJ
cK:
	iZ = m.G0
	aD = iZ - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = c9
	bJ = aD + 12
	bK = aD + 8
	an = aD
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn5774(m, bJ, bK)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		e0 = bJ
		e1 = 0
		goto r
	}
	goto cN
cO:
	i3 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dd = i4
	goto cP
cQ:
	de = 1
	m.StepsLeft = b - 1
	i6 = Fn8516(m, dd, db, de, an)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == de {
		e0 = dd
		e1 = de
		goto r
	}
	eZ = i6
	goto cR
cS:
	m.G0 = an + 16
	e2 = eZ
	goto q
aO:
	m.StepsLeft = b
	return df
aQ:
	if aY&16744448 != 0 {
		bU = bM
		dh = bN
		bV = aY
		di = bO
		dj = c
		dk = bP
		dl = bQ
		dm = bR
		dY = ch
		dZ = ci
		goto a1
	}
	W = bM
	X = bN
	Y = aY
	Z = bO
	aa = c
	ab = bP
	ac = bQ
	ad = bR
	ap = ch
	I = ci
	goto e
aS:
	fa = e3
	goto aT
aV:
	m.StepsLeft = b
	return dg
aW:
	jo = *(*int32)(unsafe.Add(a, _consts[11]))
	bT = jo
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3887(m, bT, 16881749, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		g = bT
		h = aZ
		i = a0
		j = a1
		k = a3
		l = a4
		n = a5
		q = bk
		r = bl
		o = 12
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	jt = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	if jt != 0 {
		a7 = bU
		aE = dh
		aF = bV
		aG = di
		aH = dj
		aI = dk
		aJ = dl
		aK = dm
		cl = dY
		ag = dZ
		goto n
	}
	fh = int32(uint32(bV)>>15) & 511
	goto a3
a5:
	if a6 == 1 {
		W = U
		X = bW
		Y = a6
		Z = bX
		aa = bY
		ab = bZ
		ac = b0
		ad = b1
		ap = cj
		I = ck
		goto e
	}
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if fi&16384 == 0 {
		goto cT
	}
	b2 = int32(uint32(fi)>>15) & 511
	fj = U + 12
cU:
	if b2 != 0 {
		goto cV
	}
cW:
	fm = 1
cX:
	if fm != 0 {
		W = U
		X = bW
		Y = a6
		Z = bX
		aa = bY
		ab = bZ
		ac = b0
		ad = b1
		ap = cj
		I = ck
		goto e
	}
	goto a6
cT:
	jv = *(*int32)(unsafe.Add(a, uint32(U+12)))
	jw = *(*int32)(unsafe.Add(a, uint32(U+16)))
	b2 = jv
	fj = jw
	goto cU
cV:
	dn = b2<<2 + fj - 4
	fk = b2
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(dn)))
	if jx != 0 {
		fm = 0
		goto cX
	}
	fl = fk - 1
	if fl != 0 {
		dn = dn - 4
		fk = fl
		goto cY
	}
	goto cW
a7:
	m.StepsLeft = b - 1
	mi = Fn3196(m, a7)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		g = a7
		h = aE
		i = aF
		j = aG
		k = aI
		l = aJ
		n = aK
		q = cl
		r = ag
		o = 13
		goto a
	}
	aO = mi
	goto a8
a9:
	a8 = a7
	goto ba
bb:
	fn = jA
	goto bc
bd:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(aH == 14) != 0 {
		goto cZ
	}
c0:
	ko = m.G1
	if ko != 0 {
		goto c1
	}
	fu = base.F64_lt(aO, float64(0))
	if fu != 0 {
		goto c2
	}
	fW = math.Float64frombits(uint64(0x7ff0000000000000))
c3:
	fv = fu
	fX = fW
c4:
	dz = fv
	d0 = fX
	goto be
cZ:
	a9 = 0
	jD = m.G1
	if jD == 2 {
		goto c5
	}
	bb = 16881964
	aL = a9
	fo = a9
	fp = a9
	do = a9
c6:
	jN = m.G1
	if jN == 2 {
		goto c7
	}
	b3 = a9
c8:
	jU = m.G1
	if jU == 0 {
		goto c9
	}
	dp = fo
	V = fp
da:
	jY = m.G1
	if jY == 0 {
		goto db
	}
	b4 = dp
dc:
	jZ = m.G1
	fr = 0
	if base.B2i32(jZ == fr)|base.B2i32(b3 == fr) != 0 {
		goto dd
	}
	b5 = b4
de:
	j2 = m.G1
	if j2 == 0 {
		goto df
	}
	b6 = do
dg:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(b3 == 1) != 0 {
		goto dh
	}
	dq = aL
di:
	j7 = m.G1
	if j7 == 0 {
		goto dj
	}
	dr = bb
	ds = dq
	dt = b5
dk:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(b3 == 2) != 0 {
		goto dl
	}
s:
	kd = m.G1
	if kd == 0 {
		goto dm
	}
t:
	kn = m.G1
	if kn == 1 {
		g = a8
		h = aE
		i = aF
		j = aG
		k = aI
		l = aJ
		n = aK
		q = aO
		r = ag
		o = 14
		goto a
	}
	goto c0
c5:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 20
	jH = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(ba)))
	jJ = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = jI
	aL = jM
	fo = jJ
	fp = jK
	do = jL
	goto c6
l:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = dy
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = du
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = dx
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 20
	goto t
c7:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	b3 = jT
	goto c8
c9:
	jV = m.G0
	fq = jV - 16
	m.G0 = fq
	m.StepsLeft = b - 1
	jW = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	dp = base.B2i32(jX&-3 == 0)
	V = fq
	goto da
db:
	if dp != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aL
	b4 = V + 8
	goto dc
dd:
	m.StepsLeft = b - 1
	j0 = Fn8720(m, b4)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		du = bb
		dv = aL
		dw = b4
		dx = do
		dy = 0
		goto l
	}
	b5 = j0
	goto de
df:
	j3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b6 = j3
	goto dg
dh:
	m.StepsLeft = b - 1
	j5 = Fn3894(m, 0, b5, b6, bb, aL)
	a = m.M
	b = m.StepsLeft
	fs = 1
	j6 = m.G1
	if j6 == fs {
		du = bb
		dv = aL
		dw = b5
		dx = b6
		dy = fs
		goto l
	}
	dq = j5
	goto di
dj:
	j8 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dq
	j9 = *(*int32)(unsafe.Add(a, _consts[25]))
	dr = j8
	ds = j9
	dt = V + 12
	goto dk
dl:
	ft = 1
	m.StepsLeft = b - 1
	kb = Fn8603(m, dr, ds, ft, dt)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == ft {
		du = dr
		dv = ds
		dw = dt
		dx = b6
		dy = 2
		goto l
	}
	goto s
dm:
	m.G0 = V + 16
	goto t
c1:
	fv = a8
	fX = aO
	goto c4
c2:
	fW = math.Float64frombits(uint64(0xfff0000000000000))
	goto c3
bf:
	m.StepsLeft = b - 1
	mj = Fn9692(m, base.F64_neg(d0), ag)
	a = m.M
	b = m.StepsLeft
	cm = mj
	goto bg
bh:
	m.StepsLeft = b - 1
	kr = Fn3384(m, cm, ag)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		g = dz
		h = aE
		i = aF
		j = aG
		k = aI
		l = aJ
		n = aK
		q = cm
		r = ag
		o = 15
		goto a
	}
	dA = kr
	goto bi
bj:
	m.StepsLeft = b
	return dA
bk:
	m.StepsLeft = b - 1
	mk = Fn3196(m, W)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		g = W
		h = X
		i = Y
		j = Z
		k = ab
		l = ac
		n = ad
		q = ap
		r = I
		o = 16
		goto a
	}
	aP = mk
	goto bl
bm:
	bd = W
	goto bn
bo:
	fw = kw
	goto bp
bq:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(aa == 17) != 0 {
		goto dn
	}
do:
	lk = m.G1
	if lk != 0 {
		goto dp
	}
	fD = base.F64_lt(aP, float64(0))
	if fD != 0 {
		goto dq
	}
	fY = math.Float64frombits(uint64(0x7ff0000000000000))
dr:
	fE = fD
	fZ = fY
ds:
	dM = fE
	d1 = fZ
	goto br
dn:
	be = 0
	kz = m.G1
	if kz == 2 {
		goto dt
	}
	bg = 16881964
	aM = be
	fx = be
	fy = be
	dB = be
du:
	kJ = m.G1
	if kJ == 2 {
		goto dv
	}
	b7 = be
dw:
	kQ = m.G1
	if kQ == 0 {
		goto dx
	}
	dC = fx
	ae = fy
dy:
	kU = m.G1
	if kU == 0 {
		goto dz
	}
	b8 = dC
dA:
	kV = m.G1
	fA = 0
	if base.B2i32(kV == fA)|base.B2i32(b7 == fA) != 0 {
		goto dB
	}
	b9 = b8
dC:
	kY = m.G1
	if kY == 0 {
		goto dD
	}
	ca = dB
dE:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(b7 == 1) != 0 {
		goto dF
	}
	dD = aM
dG:
	k3 = m.G1
	if k3 == 0 {
		goto dH
	}
	dE = bg
	dF = dD
	dG = b9
dI:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(b7 == 2) != 0 {
		goto dJ
	}
u:
	k9 = m.G1
	if k9 == 0 {
		goto dK
	}
v:
	lj = m.G1
	if lj == 1 {
		g = bd
		h = X
		i = Y
		j = Z
		k = ab
		l = ac
		n = ad
		q = aP
		r = I
		o = 17
		goto a
	}
	goto do
dt:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 20
	kD = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(bf)))
	kF = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = kE
	aM = kI
	fx = kF
	fy = kG
	dB = kH
	goto du
m:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = dL
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dH
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = dK
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 20
	goto v
dv:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 4
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	b7 = kP
	goto dw
dx:
	kR = m.G0
	fz = kR - 16
	m.G0 = fz
	m.StepsLeft = b - 1
	kS = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	dC = base.B2i32(kT&-3 == 0)
	ae = fz
	goto dy
dz:
	if dC != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aM
	b8 = ae + 8
	goto dA
dB:
	m.StepsLeft = b - 1
	kW = Fn8720(m, b8)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		dH = bg
		dI = aM
		dJ = b8
		dK = dB
		dL = 0
		goto m
	}
	b9 = kW
	goto dC
dD:
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ca = kZ
	goto dE
dF:
	m.StepsLeft = b - 1
	k1 = Fn3894(m, 0, b9, ca, bg, aM)
	a = m.M
	b = m.StepsLeft
	fB = 1
	k2 = m.G1
	if k2 == fB {
		dH = bg
		dI = aM
		dJ = b9
		dK = ca
		dL = fB
		goto m
	}
	dD = k1
	goto dG
dH:
	k4 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dD
	k5 = *(*int32)(unsafe.Add(a, _consts[25]))
	dE = k4
	dF = k5
	dG = ae + 12
	goto dI
dJ:
	fC = 1
	m.StepsLeft = b - 1
	k7 = Fn8603(m, dE, dF, fC, dG)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == fC {
		dH = dE
		dI = dF
		dJ = dG
		dK = ca
		dL = 2
		goto m
	}
	goto u
dK:
	m.G0 = ae + 16
	goto v
dp:
	fE = bd
	fZ = aP
	goto ds
dq:
	fY = math.Float64frombits(uint64(0xfff0000000000000))
	goto dr
bs:
	m.StepsLeft = b - 1
	ml = Fn9692(m, d1, I)
	a = m.M
	b = m.StepsLeft
	d2 = ml
	goto bt
bu:
	cb = 0
	ln = m.G1
	if ln == 2 {
		goto dL
	}
	d3 = d2
	fF = cb
	fG = cb
	fH = cb
dM:
	lv = m.G1
	if lv == 2 {
		goto dN
	}
	dN = cb
dO:
	lC = m.G1
	if lC == 0 {
		goto dP
	}
	cd = fF
	ce = fG
	dP = fH
dQ:
	lF = m.G1
	fJ = 0
	if base.B2i32(lF == fJ)|base.B2i32(dN == fJ) != 0 {
		goto dR
	}
	af = cd
dS:
	lI = m.G1
	if lI == 0 {
		goto dT
	}
	dQ = ce
dU:
	lJ = m.G1
	if lJ == 0 {
		goto dV
	}
dW:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(dN == 1) != 0 {
		goto dX
	}
h:
	lN = m.G1
	if lN == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lX = m.G1
	if lX == 1 {
		g = dM
		h = X
		i = Y
		j = Z
		k = ab
		l = ac
		n = ad
		q = d2
		r = I
		o = 18
		goto a
	}
	fP = fO
	goto bv
dL:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 20
	lr = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(lr)))
	mm = *(*float64)(unsafe.Add(a, uint32(cc)))
	ls = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	lt = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	lu = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	d3 = mm
	fF = lu
	fG = ls
	fH = lt
	goto dM
x:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = fN
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*float64)(unsafe.Add(a, uint32(cf))) = d3
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = fM
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = dP
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 20
	fO = 0
	goto w
dN:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	dN = lB
	goto dO
dP:
	lD = m.G0
	dO = lD - 16
	m.G0 = dO
	fI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = fI
	lE = *(*int32)(unsafe.Add(a, _consts[49]))
	cd = fI
	ce = lE
	dP = dO
	goto dQ
dR:
	m.StepsLeft = b - 1
	lG = Fn4356(m, cd, ce, 4, 20)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		fL = cd
		fM = ce
		fN = 0
		goto x
	}
	af = lG
	goto dS
dT:
	*(*float64)(unsafe.Add(a, uint32(af+12))) = d3
	dQ = base.B2i32(af == 0)
	goto dU
dV:
	if dQ != 0 {
		goto h
	}
	if af&3 != 0 {
		goto h
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if lK&8 != 0 {
		goto h
	}
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn8322(m, af)
	a = m.M
	b = m.StepsLeft
	fK = 1
	lM = m.G1
	if lM == fK {
		fL = af
		fM = dQ
		fN = fK
		goto x
	}
	goto h
dY:
	m.G0 = dP + 16
	fO = af
	goto w
bw:
	m.StepsLeft = b
	return fP
}
func Fn4391(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, gz, gA, gB, gC, gD, d, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, f, eE, dz, eF, dA, eG, cH, dB, ax, ay, az, aA, aB, aC, dC int32
	var dD, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, g4, g5, g6, g7, g8 int32
	var g9, ha, aN, hb, eH, hc, eI, bD, bE, i, hd, aV, aW, eJ, bF, dE int32
	var dF, dG, eK, eL, eM, cI, he, dH, eN, dI, dJ, hf, cJ, eO, bG, dK int32
	var dL, dM, eP, eQ, eR, cK, hg, dN, eS, dO, dP, hh, cL, eT, bH, dQ int32
	var dR, dS, eU, eV, eW, cM, hi, dT, eX, dU, dV, hj, cN, eY, bI, dW int32
	var dX, dY, eZ, e0, e1, cO, hk, e2, e3, dZ, d0, hl, bJ, e4, bK, d1 int32
	var d2, d3, e5, e6, cP, hm, e7, d4, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, g, fo, fp, d5, bL, bM, bN, cQ int32
	var af, bO, t, j, d6, bP, bQ, o, p, k, d7, bR, q, bS, r, s int32
	var fq, bT, bU, hn, fr, fs, cR, aX, l, ho, cS, aY, bV, d8, d9, ft int32
	var hp, fu, fv, fw, fx, u, v, w, fy, ea, eb, cT, ec, aZ, h, x int32
	var a0, a1, bW, a2, a3, hq, hr, cU, hs, ht, hu, hv, hw, a4, bX, cV int32
	var bY, hx, a5, fz, ed, hy, fA, fB, fC, fD, fE, D, aO, aP, fF, fG int32
	var ee, fH, ef, fI, fJ, fK, hz, fL, fM, fN, fO, fP, aQ, a6, cW, eg int32
	var fQ, eh, ei, hA, fR, ej, cX, hB, fS, a7, ag, a8, fT, ek, cY, hC int32
	var cZ, hD, bZ, hE, el, hF, em, en, hG, hH, fU, b0, c0, b1, b2, hI int32
	var fV, hJ, hK, c1, hL, hM, fW, ah, c2, aR, aS, hN, eo, fX, ep, fY int32
	var c3, c4, hO, fZ, c5, f0, f1, eq, c6, c7, b3, c8, hP, f2, f3, c9 int32
	var f4, er, es, et, eu, hQ, ev, ai, a9, f5, aT, ba, y, z, A, B int32
	var C, hR, hS, da, n, hT, f6, hU, f7, hV, f8, f9, ga, aj, gb, b4 int32
	var gc, hW, ew, hX, gd, ge, gf, db, ex, dc, hY, dd, hZ, h0, gg, de int32
	var b5, b6, b7, h1, h2, gh, h3, df, h4, h5, gi, ey, b8, bb, b9, h6 int32
	var dg, gj, ez, eA, h7, dh, aU, di, E, ak, h8, gk, ca, dj, h9, ia int32
	var cb, ib, ic, id, dk, ie, gl, eB, cc, ig, eC, ih, dl, cd, ii, ij int32
	var ik, dm, il, gm, am, an, ao, ap, aq, ar, as, at, au, av, aw, im int32
	var gn, dn, in, gp, gq, gr, gs, gt, do, dp, dq, dr, ds, ce, dt, du int32
	var dv, dw, dx, io, cf, eD, gu, gv, F, al, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, ip, dy, gw, gx, gy, iq, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, ir, is, it, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, iu, iv, iw, ix, iy, iz, e, iA, iB, iC int32
	var iD, iE int64
	c = 0
	gz = m.G1
	if gz == 2 {
		goto h
	}
	f = l0
	eE = c
	dz = c
	eF = c
	dA = c
	eG = c
	cH = c
	dB = c
	ax = c
	ay = c
	az = c
	aA = c
	aB = c
	aC = c
	dC = c
	dD = c
	aD = c
	aE = c
	aF = c
	aG = c
	aH = c
	aI = c
	aJ = c
	aK = c
	aL = c
	aM = c
i:
	g4 = m.G1
	if g4 == 2 {
		goto j
	}
	aN = c
k:
	hb = m.G1
	if hb == 0 {
		goto l
	}
	bD = eE
	bE = eF
	i = eG
m:
	hd = m.G1
	if hd == 0 {
		goto n
	}
	fa = bD
	fb = dz
	fc = bE
	fd = dA
	fe = cH
	ff = dB
	fg = ax
	fh = az
	fi = dC
	fj = dD
	fk = aD
	fl = aG
	fm = aI
	fn = aJ
o:
	g = f
	fo = fa
	fp = fb
	d5 = fc
	bL = fd
	bM = i
	bN = fe
	cQ = ff
	af = fg
	bO = ay
	t = aN
	j = fh
	d6 = aA
	bP = aB
	bQ = aC
	o = fi
	p = fj
	k = fk
	d7 = aE
	bR = aF
	q = fl
	bS = aH
	r = fm
	s = fn
	fq = aK
	bT = aL
	bU = aM
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = m.G1
	if hn == 0 {
		goto q
	}
	cR = fo
	aX = fp
	l = fq
r:
	ho = m.G1
	if ho == 0 {
		goto s
	}
	fu = cR
	fv = d5
	fw = cQ
	fx = bO
	u = d6
	v = d7
	w = bS
t:
	fy = fu
	ea = aX
	eb = fv
	cT = bL
	ec = bM
	aZ = bN
	h = fw
	x = fx
	a0 = bP
	a1 = bQ
	bW = bR
	a2 = bT
	a3 = bU
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = m.G1
	if hq == 0 {
		goto v
	}
	cU = fy
w:
	hs = m.G1
	if hs == 0 {
		goto x
	}
	a4 = cU
	bX = ea
	cV = eb
	bY = ec
y:
	hx = m.G1
	if hx == 0 {
		goto z
	}
	fC = a4
	fD = cV
	fE = cT
	D = bW
	aO = a2
	aP = a3
A:
	fF = fC
	fG = bX
	ee = fD
	fH = fE
	ef = bY
	fI = aZ
	fJ = a0
	fK = a1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = m.G1
	if hz == 0 {
		goto C
	}
	fM = fF
	fN = fH
	fO = fJ
D:
	fP = fM
	aQ = fG
	a6 = ee
	cW = fN
	eg = ef
	fQ = fI
	eh = fO
	ei = fK
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = m.G1
	if hA == 0 {
		goto F
	}
	ej = fP
	cX = fQ
G:
	hB = m.G1
	if hB == 0 {
		goto H
	}
	fS = cW
I:
	a7 = ej
	ag = fS
	a8 = eg
	fT = cX
	ek = eh
	cY = ei
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = m.G1
	if hC != 0 {
		goto K
	}
	cZ = base.B2i32(a7&1 == 0)
L:
	hD = m.G1
	if hD == 0 {
		goto M
	}
	b0 = a8
	c0 = cZ
	b1 = ek
	b2 = cY
N:
	hI = m.G1
	fV = 0
	if base.B2i32(hI == fV)|base.B2i32(t == fV) != 0 {
		goto O
	}
	c1 = c0
P:
	hL = m.G1
	if hL == 0 {
		goto Q
	}
	fW = b0
R:
	ah = fW
	c2 = c1
	aR = b1
	aS = b2
e:
	hN = m.G1
	if hN == 0 {
		goto S
	}
	fY = a7
	c3 = ag
	c4 = c2
T:
	hO = m.G1
	if hO == 0 {
		goto U
	}
	f1 = fY
	eq = c3
	c6 = ah
	c7 = c4
	b3 = aR
	c8 = aS
V:
	hP = m.G1
	if hP == 0 {
		goto W
	}
	er = f1
	es = aQ
	et = a6
	eu = eq
X:
	hQ = m.G1
	if hQ == 0 {
		am = er
		an = es
		ao = et
		ap = eu
		aq = c6
		ar = c7
		as = b3
		at = c8
		au = D
		av = aO
		aw = aP
		goto b
	}
	ev = er
	ai = es
	a9 = et
	f5 = eu
	aT = c6
	ba = c7
	y = b3
	z = c8
	A = D
	B = aO
	C = aP
Y:
	hR = m.G1
	if hR == 0 {
		goto Z
	}
	da = ev
	n = f5
aa:
	hT = m.G1
	if hT == 0 {
		goto ab
	}
	f9 = da
ac:
	ga = f9
	aj = ai
	gb = a9
	b4 = aT
	gc = ba
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = m.G1
	if hW == 0 {
		goto ae
	}
	db = ga
	ex = gb
	dc = gc
af:
	hY = m.G1
	if hY == 0 {
		goto ag
	}
	de = db
	b5 = ex
	b6 = b4
	b7 = dc
ah:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(t == 1) != 0 {
		goto ai
	}
	df = de
aj:
	h4 = m.G1
	if h4 == 0 {
		goto ak
	}
	gi = b6
al:
	ey = df
	b8 = b5
	bb = gi
	b9 = b7
g:
	h6 = m.G1
	if h6 == 0 {
		goto am
	}
	ez = ey
	eA = aj
an:
	h7 = m.G1
	if h7 == 0 {
		am = ez
		an = eA
		ao = b8
		ap = n
		aq = bb
		ar = b9
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto b
	}
	dh = ez
	aU = eA
	di = b8
	E = bb
	ak = b9
f:
	h8 = m.G1
	if h8 == 0 {
		goto ao
	}
	ca = dh
	dj = di
ap:
	h9 = m.G1
	if h9 == 0 {
		goto aq
	}
	cb = dj
ar:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(t == 2) != 0 {
		goto as
	}
	dk = ca
at:
	ie = m.G1
	if dk != 0 {
		goto au
	}
	gl = 1
av:
	if gl == 0 {
		F = g
		al = dk
		G = aU
		H = cb
		I = n
		J = E
		K = ak
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = y
		S = z
		T = o
		U = p
		V = k
		W = v
		X = A
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = B
		ae = C
		goto a
	}
	eB = dk
	cc = cb
aw:
	ig = m.G1
	if ig == 0 {
		goto ax
	}
	dl = eB
	cd = aU
ay:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(t == 3) != 0 {
		goto az
	}
	dm = dl
aA:
	il = m.G1
	if dm != 0 {
		goto aB
	}
	gm = 1
aC:
	if gm == 0 {
		F = g
		al = dm
		G = cd
		H = cc
		I = n
		J = E
		K = ak
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = y
		S = z
		T = o
		U = p
		V = k
		W = v
		X = A
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = B
		ae = C
		goto a
	}
	am = dm
	an = cd
	ao = cc
	ap = n
	aq = E
	ar = ak
	as = y
	at = z
	au = A
	av = B
	aw = C
b:
	im = m.G1
	if im == 0 {
		goto aD
	}
	gq = an
	gr = ao
	gs = h
aE:
	gt = am
	do = gq
	dp = gr
	dq = ap
	dr = aq
	ds = ar
	ce = gs
	dt = as
	du = at
	dv = au
	dw = av
	dx = aw
aF:
	io = m.G1
	if io == 0 {
		goto aG
	}
	gu = gt
	gv = x
aH:
	F = g
	al = gu
	G = do
	H = dp
	I = dq
	J = dr
	K = ds
	L = ce
	N = gv
	O = t
	P = j
	Q = u
	R = dt
	S = du
	T = o
	U = p
	V = k
	W = v
	X = dv
	Y = q
	Z = w
	aa = r
	ab = s
	ac = l
	ad = dw
	ae = dx
a:
	ip = m.G1
	if ip == 0 {
		goto aI
	}
	gx = al
	gy = af
aJ:
	iq = m.G1
	if iq == 0 {
		goto aK
	}
	bc = F
	bd = gx
	be = G
	bf = H
	bg = I
	bh = J
	bi = K
	bj = L
	bk = gy
	bl = N
	bm = O
	bn = P
	bo = Q
	bp = R
	bq = S
	br = T
	bs = U
	bt = V
	bu = W
	bv = X
	bw = Y
	bx = Z
	by = aa
	bz = ab
	bA = ac
	bB = ad
	bC = ae
c:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(bm == 4) != 0 {
		goto aL
	}
aM:
	it = m.G1
	if it == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 104
	gD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	gF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	gR = *(*int32)(unsafe.Add(a, uint32(d)+56))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gT = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gU = *(*int32)(unsafe.Add(a, uint32(d)+68))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+72))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+76))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+80))
	gY = *(*int32)(unsafe.Add(a, uint32(d)+84))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = gE
	eE = g3
	dz = gG
	eF = gF
	dA = gH
	eG = gI
	cH = gK
	dB = gJ
	ax = gL
	ay = gO
	az = gM
	aA = gN
	aB = gP
	aC = gQ
	dC = gR
	dD = gS
	aD = gT
	aE = gV
	aF = gX
	aG = gU
	aH = gW
	aI = gY
	aJ = gZ
	aK = g0
	aL = g1
	aM = g2
	goto i
d:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = cG
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cm
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cq
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cr
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cp
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cs
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ct
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cu
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cv
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cw
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cz
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = cx
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cA
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cy
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cB
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = cC
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = cD
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = cE
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = cF
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 104
	m.StepsLeft = b
	return 0
j:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	aN = ha
	goto k
l:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	hc = *(*int32)(unsafe.Add(a, uint32(eH+104)))
	m.StepsLeft = b - 1
	eI = Fn9751(m, hc<<2)
	a = m.M
	b = m.StepsLeft
	bD = base.B2i32(eI == 0)
	bE = eI
	i = eH
	goto m
n:
	if bD != 0 {
		bc = f
		bd = bD
		be = dz
		bf = bE
		bg = dA
		bh = i
		bi = cH
		bj = dB
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = dC
		bs = dD
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	aV = f + 40
	aW = f + 20
	eJ = 0
	bF = i + 80
	dE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dE != bF {
		goto aO
	}
	dH = bD
	eN = dE
	dI = eJ
	dJ = cH
aP:
	*(*int32)(unsafe.Add(a, uint32(aV))) = dI
	*(*int32)(unsafe.Add(a, uint32(aW))) = bE
	hf = *(*int32)(unsafe.Add(a, uint32(i+192)))
	m.StepsLeft = b - 1
	cJ = Fn9751(m, hf<<2)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		bc = f
		bd = dH
		be = eN
		bf = cJ
		bg = dI
		bh = i
		bi = dJ
		bj = bF
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	eO = 0
	bG = i + 168
	dK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dK != bG {
		goto aQ
	}
	dN = dH
	eS = dK
	dO = eO
	dP = dJ
aR:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = dO
	*(*int32)(unsafe.Add(a, uint32(f+24))) = cJ
	hh = *(*int32)(unsafe.Add(a, uint32(i+280)))
	m.StepsLeft = b - 1
	cL = Fn9751(m, hh<<2)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		bc = f
		bd = dN
		be = eS
		bf = cL
		bg = dO
		bh = i
		bi = dP
		bj = bG
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	eT = 0
	bH = i + 256
	dQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dQ != bH {
		goto aS
	}
	dT = dN
	eX = dQ
	dU = eT
	dV = dP
aT:
	*(*int32)(unsafe.Add(a, uint32(f+48))) = dU
	*(*int32)(unsafe.Add(a, uint32(f+28))) = cL
	hj = *(*int32)(unsafe.Add(a, uint32(i+368)))
	m.StepsLeft = b - 1
	cN = Fn9751(m, hj<<2)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		bc = f
		bd = dT
		be = eX
		bf = cN
		bg = dU
		bh = i
		bi = dV
		bj = bH
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	eY = 0
	bI = i + 344
	dW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dW != bI {
		goto aU
	}
	e2 = dT
	e3 = dW
	dZ = eY
	d0 = dV
aV:
	*(*int32)(unsafe.Add(a, uint32(f+52))) = dZ
	*(*int32)(unsafe.Add(a, uint32(f+32))) = cN
	hl = *(*int32)(unsafe.Add(a, uint32(i+456)))
	m.StepsLeft = b - 1
	bJ = Fn9751(m, hl<<2)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		bc = f
		bd = e2
		be = e3
		bf = bJ
		bg = dZ
		bh = i
		bi = d0
		bj = bI
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	e4 = 0
	bK = i + 432
	d1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if d1 != bK {
		goto aW
	}
	e7 = d1
	d4 = e4
	e8 = d0
aX:
	*(*int32)(unsafe.Add(a, uint32(f+56))) = d4
	e9 = f + 36
	*(*int32)(unsafe.Add(a, uint32(e9))) = bJ
	fa = e9
	fb = e7
	fc = bJ
	fd = d4
	fe = e8
	ff = bK
	fg = 0
	fh = f + 8
	fi = aV
	fj = aW
	fk = i + 1340
	fl = f + 12
	fm = i + 24
	fn = f + 6
	goto o
aO:
	dF = bE
	dG = dE
	eK = eJ
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG - 52
	eL = dF + 4
	eM = eK + 1
	cI = *(*int32)(unsafe.Add(a, uint32(dG)))
	he = base.B2i32(bF != cI)
	if bF != cI {
		dF = eL
		dG = cI
		eK = eM
		goto aY
	}
	dH = eL
	eN = cI
	dI = eM
	dJ = he
	goto aP
aQ:
	dL = cJ
	dM = dK
	eP = eO
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM - 52
	eQ = dL + 4
	eR = eP + 1
	cK = *(*int32)(unsafe.Add(a, uint32(dM)))
	hg = base.B2i32(bG != cK)
	if bG != cK {
		dL = eQ
		dM = cK
		eP = eR
		goto aZ
	}
	dN = eQ
	eS = cK
	dO = eR
	dP = hg
	goto aR
aS:
	dR = cL
	dS = dQ
	eU = eT
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS - 52
	eV = dR + 4
	eW = eU + 1
	cM = *(*int32)(unsafe.Add(a, uint32(dS)))
	hi = base.B2i32(bH != cM)
	if bH != cM {
		dR = eV
		dS = cM
		eU = eW
		goto a0
	}
	dT = eV
	eX = cM
	dU = eW
	dV = hi
	goto aT
aU:
	dX = cN
	dY = dW
	eZ = eY
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY - 52
	e0 = dX + 4
	e1 = eZ + 1
	cO = *(*int32)(unsafe.Add(a, uint32(dY)))
	hk = base.B2i32(bI != cO)
	if bI != cO {
		dX = e0
		dY = cO
		eZ = e1
		goto a1
	}
	e2 = e0
	e3 = cO
	dZ = e1
	d0 = hk
	goto aV
aW:
	d2 = bJ
	d3 = d1
	e5 = e4
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3 - 52
	e6 = e5 + 1
	cP = *(*int32)(unsafe.Add(a, uint32(d3)))
	hm = base.B2i32(bK != cP)
	if bK != cP {
		d2 = d2 + 4
		d3 = cP
		e5 = e6
		goto a2
	}
	e7 = cP
	d4 = e6
	e8 = hm
	goto aX
q:
	fr = af << 2
	fs = *(*int32)(unsafe.Add(a, uint32(o+fr)))
	cR = base.B2i32(fs == 0)
	aX = fr
	l = fs
	goto r
s:
	if cR != 0 {
		F = g
		al = cR
		G = aX
		H = d5
		I = bL
		J = bM
		K = bN
		L = cQ
		N = bO
		O = t
		P = j
		Q = d6
		R = bP
		S = bQ
		T = o
		U = p
		V = k
		W = d7
		X = bR
		Y = q
		Z = bS
		aa = r
		ab = s
		ac = l
		ad = bT
		ae = bU
		goto a
	}
	cS = r + af*88
	aY = cS + 56
	bV = *(*int32)(unsafe.Add(a, uint32(aY)))
	d8 = base.B2i32(bV == aY)
	if bV == aY {
		F = g
		al = bV
		G = aX
		H = d8
		I = bL
		J = bM
		K = bN
		L = cQ
		N = bO
		O = t
		P = j
		Q = cS
		R = bP
		S = bQ
		T = o
		U = p
		V = k
		W = aY
		X = bR
		Y = q
		Z = bS
		aa = r
		ab = s
		ac = l
		ad = bT
		ae = bU
		goto a
	}
	d9 = bV - 52
	if d9 == 0 {
		F = g
		al = bV
		G = aX
		H = d8
		I = bL
		J = bM
		K = bN
		L = d9
		N = bO
		O = t
		P = j
		Q = cS
		R = bP
		S = bQ
		T = o
		U = p
		V = k
		W = aY
		X = bR
		Y = q
		Z = bS
		aa = r
		ab = s
		ac = l
		ad = bT
		ae = bU
		goto a
	}
	ft = aX + p
	hp = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = ft
	fv = d8
	fw = d9
	fx = 0
	u = cS
	v = aY
	w = hp
	goto t
v:
	hr = *(*int32)(unsafe.Add(a, uint32(w+x<<2)))
	cU = base.B2i32(h != hr)
	goto w
x:
	if cU != 0 {
		gt = cU
		do = ea
		dp = eb
		dq = cT
		dr = ec
		ds = aZ
		ce = h
		dt = a0
		du = a1
		dv = bW
		dw = a2
		dx = a3
		goto aF
	}
	ht = int32(*(*int16)(unsafe.Add(a, uint32(u))))
	hu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(h+18))))
	a4 = hw
	bX = hu
	cV = base.B2i32(hv != 1)
	bY = ht
	goto y
z:
	if cV != 0 {
		ev = a4
		ai = bX
		a9 = cV
		f5 = cT
		aT = bY
		ba = aZ
		y = a0
		z = a1
		A = bW
		B = a2
		C = a3
		goto Y
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+28))))
	fz = base.B2i32(a5&16 == 0)
	if a5&16 == 0 {
		am = a4
		an = bX
		ao = fz
		ap = a5
		aq = bY
		ar = aZ
		as = a0
		at = a1
		au = bW
		av = a2
		aw = a3
		goto b
	}
	ed = int32(uint32(a4+31) >> 5)
	if ed == 0 {
		am = a4
		an = bX
		ao = fz
		ap = a5
		aq = bY
		ar = aZ
		as = a0
		at = a1
		au = ed
		av = a2
		aw = a3
		goto b
	}
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	fA = 0
	fB = base.B2i32(hy != fA)
	fC = fB
	fD = fA
	fE = a5
	D = ed
	aO = a5 & fB
	aP = h + 1340
	goto A
C:
	fL = base.I32_extend16_s(ef)
	fM = fL
	fN = aP + ee<<2
	fO = fL << 5
	goto D
F:
	fR = *(*int32)(unsafe.Add(a, uint32(cW)))
	ej = fR
	cX = base.B2i32(fR == 0)
	goto G
H:
	if cX != 0 {
		f1 = ej
		eq = cW
		c6 = eg
		c7 = cX
		b3 = eh
		c8 = ei
		goto V
	}
	fS = aQ
	goto I
K:
	cZ = fT
	goto L
M:
	if cZ != 0 {
		ah = a8
		c2 = cZ
		aR = ek
		aS = cY
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	hE = base.B2i32(bZ == 0)
	if bZ == 0 {
		ah = a8
		c2 = hE
		aR = bZ
		aS = cY
		goto e
	}
	if aO != 0 {
		goto a3
	}
a4:
	hH = *(*int32)(unsafe.Add(a, uint32(g+16)))
	fU = base.I32_extend16_s(a8)
	b0 = fU
	c0 = fU + ag
	b1 = bZ
	b2 = hH
	goto N
a3:
	el = *(*int32)(unsafe.Add(a, uint32(ag&-65536)))
	iD = *(*int64)(unsafe.Add(a, uint32(el+8)))
	hF = *(*int32)(unsafe.Add(a, uint32(el+4)))
	em = base.I32_wrap_i64(int64(uint64(iD*base.I64_extend_i32_u(ag-hF)) >> 48))
	en = *(*int32)(unsafe.Add(a, uint32(el+int32(uint32(em)>>3)&8188+316)))
	hG = base.B2i32(int32(uint32(en)>>(uint(em)%32))&1 == 0)
	if int32(uint32(en)>>(uint(em)%32))&1 == 0 {
		ah = a8
		c2 = hG
		aR = bZ
		aS = en
		goto e
	}
	goto a4
O:
	m.StepsLeft = b - 1
	hJ = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, ag, c0, b0, b2)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		cg = g
		ch = a7
		ci = aQ
		cj = a6
		ck = ag
		cl = b0
		cm = c0
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = b1
		ct = b2
		cu = o
		cv = p
		cw = k
		cx = v
		cy = D
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = aO
		cF = aP
		cG = 0
		goto d
	}
	c1 = hJ
	goto P
Q:
	if c1 != 0 {
		F = g
		al = a7
		G = aQ
		H = a6
		I = ag
		J = b0
		K = c1
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = b1
		S = b2
		T = o
		U = p
		V = k
		W = v
		X = D
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = aO
		ae = aP
		goto a
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	fW = hM
	goto R
S:
	eo = base.I32_extend16_s(ah)
	fX = ag + eo
	ep = int32(uint32(a7) >> 1)
	if ep != 0 {
		a7 = ep
		ag = fX
		a8 = ah
		fT = eo
		ek = aR
		cY = aS
		goto J
	}
	fY = ep
	c3 = fX
	c4 = eo
	goto T
U:
	fZ = aQ + base.I32_extend16_s(ah)<<5
	c5 = a6 + 1
	f0 = base.B2i32(uint32(c5) < uint32(D))
	if uint32(c5) < uint32(D) {
		fF = f0
		fG = fZ
		ee = c5
		fH = c3
		ef = ah
		fI = c4
		fJ = aR
		fK = aS
		goto B
	}
	am = f0
	an = fZ
	ao = c5
	ap = c3
	aq = ah
	ar = c4
	as = aR
	at = aS
	au = D
	av = aO
	aw = aP
	goto b
W:
	f2 = aQ + b3
	f3 = eq + 4
	c9 = a6 + 1
	f4 = base.B2i32(uint32(c9) < uint32(D))
	if uint32(c9) < uint32(D) {
		fP = f4
		aQ = f2
		a6 = c9
		cW = f3
		eg = c6
		fQ = c7
		eh = b3
		ei = c8
		goto E
	}
	er = f4
	es = f2
	et = c9
	eu = f3
	goto X
Z:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	da = base.B2i32(hS != 1)
	n = ai + ev*aT
	goto aa
ab:
	if da != 0 {
		dh = da
		aU = ai
		di = a9
		E = aT
		ak = ba
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)))
	hU = base.B2i32(f6 == 0)
	if f6 == 0 {
		dh = hU
		aU = ai
		di = a9
		E = aT
		ak = ba
		goto f
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+28))))
	hV = base.B2i32(f7&1 == 0)
	if f7&1 == 0 {
		dh = hV
		aU = ai
		di = a9
		E = aT
		ak = ba
		goto f
	}
	f8 = base.B2i32(uint32(n) <= uint32(ai))
	if uint32(n) <= uint32(ai) {
		am = f8
		an = ai
		ao = a9
		ap = n
		aq = aT
		ar = ba
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto b
	}
	f9 = f8
	goto ac
ae:
	ew = *(*int32)(unsafe.Add(a, uint32(aj&-65536)))
	iE = *(*int64)(unsafe.Add(a, uint32(ew+8)))
	hX = *(*int32)(unsafe.Add(a, uint32(ew+4)))
	gd = base.I32_wrap_i64(int64(uint64(iE*base.I64_extend_i32_u(aj-hX)) >> 48))
	ge = int32(uint32(gd)>>3) & 8188
	gf = *(*int32)(unsafe.Add(a, uint32(ew+ge+316)))
	db = base.B2i32(int32(uint32(gf)>>(uint(gd)%32))&1 == 0)
	ex = gf
	dc = ge
	goto af
ag:
	if db != 0 {
		ey = db
		b8 = ex
		bb = b4
		b9 = dc
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	hZ = base.B2i32(dd == 0)
	if dd == 0 {
		ey = dd
		b8 = hZ
		bb = b4
		b9 = dc
		goto g
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	gg = base.I32_extend16_s(b4)
	de = dd
	b5 = gg + aj
	b6 = gg
	b7 = h0
	goto ah
ai:
	m.StepsLeft = b - 1
	h2 = m.T0[de].(func(*base.Module, int32, int32, int32, int32) int32)(m, aj, b5, b6, b7)
	a = m.M
	b = m.StepsLeft
	gh = 1
	h3 = m.G1
	if h3 == gh {
		cg = g
		ch = de
		ci = aj
		cj = b5
		ck = n
		cl = b6
		cm = b7
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = y
		ct = z
		cu = o
		cv = p
		cw = k
		cx = v
		cy = A
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = B
		cF = C
		cG = gh
		goto d
	}
	df = h2
	goto aj
ak:
	if df != 0 {
		F = g
		al = df
		G = aj
		H = b5
		I = n
		J = b6
		K = b7
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = y
		S = z
		T = o
		U = p
		V = k
		W = v
		X = A
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = B
		ae = C
		goto a
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	gi = h5
	goto al
am:
	dg = aj + base.I32_extend16_s(bb)
	gj = base.B2i32(uint32(dg) < uint32(n))
	if uint32(dg) < uint32(n) {
		ga = gj
		aj = dg
		gb = b8
		b4 = bb
		gc = b9
		goto ad
	}
	ez = gj
	eA = dg
	goto an
ao:
	gk = *(*int32)(unsafe.Add(a, uint32(j)))
	ca = gk
	dj = base.B2i32(gk == 0)
	goto ap
aq:
	if dj != 0 {
		eB = ca
		cc = dj
		goto aw
	}
	ia = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cb = ia
	goto ar
as:
	m.StepsLeft = b - 1
	ic = m.T0[ca].(func(*base.Module, int32, int32, int32, int32) int32)(m, aU, n, E, cb)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		cg = g
		ch = ca
		ci = aU
		cj = cb
		ck = n
		cl = E
		cm = ak
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = y
		ct = z
		cu = o
		cv = p
		cw = k
		cx = v
		cy = A
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = B
		cF = C
		cG = 2
		goto d
	}
	dk = ic
	goto at
au:
	gl = ie
	goto av
ax:
	eC = *(*int32)(unsafe.Add(a, uint32(q)))
	if eC == 0 {
		am = eB
		an = eC
		ao = cc
		ap = n
		aq = E
		ar = ak
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto b
	}
	ih = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dl = ih
	cd = eC
	goto ay
az:
	m.StepsLeft = b - 1
	ij = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, h, dl)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		cg = g
		ch = dl
		ci = cd
		cj = cc
		ck = n
		cl = E
		cm = ak
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = y
		ct = z
		cu = o
		cv = p
		cw = k
		cx = v
		cy = A
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = B
		cF = C
		cG = 3
		goto d
	}
	dm = ij
	goto aA
aB:
	gm = il
	goto aC
aD:
	gn = 52
	dn = *(*int32)(unsafe.Add(a, uint32(h+gn)))
	in = base.B2i32(dn == v)
	if dn == v {
		goto a5
	}
	gp = dn - gn
a6:
	gq = dn
	gr = in
	gs = gp
	goto aE
a5:
	gp = 0
	goto a6
aG:
	cf = x + 1
	eD = base.B2i32(uint32(l) <= uint32(cf))
	if uint32(l) <= uint32(cf) {
		F = g
		al = eD
		G = do
		H = dp
		I = dq
		J = dr
		K = ds
		L = ce
		N = cf
		O = t
		P = j
		Q = u
		R = dt
		S = du
		T = o
		U = p
		V = k
		W = v
		X = dv
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = dw
		ae = dx
		goto a
	}
	if ce != 0 {
		fy = eD
		ea = do
		eb = dp
		cT = dq
		ec = dr
		aZ = ds
		h = ce
		x = cf
		a0 = dt
		a1 = du
		bW = dv
		a2 = dw
		a3 = dx
		goto u
	}
	gu = eD
	gv = cf
	goto aH
aI:
	dy = af + 1
	gw = base.B2i32(dy != 5)
	if dy != 5 {
		g = F
		fo = gw
		fp = G
		d5 = H
		bL = I
		bM = J
		bN = K
		cQ = L
		af = dy
		bO = N
		t = O
		j = P
		d6 = Q
		bP = R
		bQ = S
		o = T
		p = U
		k = V
		d7 = W
		bR = X
		q = Y
		bS = Z
		r = aa
		s = ab
		fq = ac
		bT = ad
		bU = ae
		goto p
	}
	gx = gw
	gy = dy
	goto aJ
aK:
	m.StepsLeft = b
	return 2
aL:
	m.StepsLeft = b - 1
	Fn4346(m)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		cg = bc
		ch = bd
		ci = be
		cj = bf
		ck = bg
		cl = bh
		cm = bi
		cn = bj
		co = bk
		cp = bl
		cq = bn
		cr = bo
		cs = bp
		ct = bq
		cu = br
		cv = bs
		cw = bt
		cx = bu
		cy = bv
		cz = bw
		cA = bx
		cB = by
		cC = bz
		cD = bA
		cE = bB
		cF = bC
		cG = 4
		goto d
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, eV, eW, eX, eY, eZ, aa, e0, e1, e2, e3, e4, cp, a3, ab, a4 int32
	var cq, e5, e6, e7, e8, e9, fa, fb, w, fc, fd, cr, cs, ct, a5, cu int32
	var A, ac, fe, ff, cv, fg, cw, fh, cx, fi, ad, x, a6, cy, cz, cA int32
	var B, W, a7, fj, fk, ae, cB, cC, fl, fm, g, fn, cD, ay, t, e int32
	var fo, I, a8, fp, fq, af, cE, cF, cG, cH, cI, J, ag, a9, ah, cJ int32
	var cK, cL, cM, o, cN, cO, fr, fs, ft, fu, ba, bb, c, k, ai, fv int32
	var fw, fx, cP, fy, cQ, cR, fz, fA, az, aj, K, bc, fB, fC, ak, cS int32
	var cT, cU, cV, cW, L, al, bd, am, cX, cY, p, cZ, c0, fD, fE, fF int32
	var fG, be, bf, y, bg, c1, c2, c3, fH, bh, c4, c5, X, bi, c6, c7 int32
	var c8, fI, bj, N, fJ, c9, da, db, v, bk, bl, bm, dc, bn, aA, dd int32
	var fK, h, de, aB, u, f, fL, O, bo, fM, fN, an, df, dg, dh, di int32
	var dj, P, ao, bp, ap, dk, dl, dm, dn, q, do, dp, fO, fP, fQ, fR int32
	var bq, br, d, l, aq, fS, fT, fU, dq, fV, dr, ds, fW, fX, aC, ar int32
	var Q, bs, fY, fZ, as, dt, du, dv, dw, dx, R, at, bt, au, dy, dz int32
	var r, dA, dB, f0, f1, f2, f3, bu, bv, z, bw, dC, dD, dE, f4, bx int32
	var dF, dG, Y, by, dH, dI, dJ, f5, bz, S, f6, dK, dL, dM, av, f7 int32
	var dN, j, f8, aD, bA, n, f9, ga, Z, T, aE, aF, bB, aw, gb, aG int32
	var bC, aH, aI, dO, dP, bD, aJ, gc, bE, U, bF, aK, V, gd, dQ, dR int32
	var bG, bH, dS, dT, aL, dU, bI, dV, dW, aM, bJ, ge, dX, dY, gf, dZ int32
	var gg, d0, gh, gi, d1, gj, d2, d3, aN, gk, aO, bK, gl, aP, bL, bM int32
	var bN, bO, gm, bP, gn, bQ, aQ, bR, d4, d5, d6, d7, gp, gq, gr, d8 int32
	var gs, gt, gu, bS, i, aR, gv, d9, ea, eb, ec, ed, C, aS, bT, gw int32
	var bU, gx, gy, ee, ef, gz, eg, bV, eh, ei, ej, ek, el, em, gA, aT int32
	var en, gB, eo, gC, ep, eq, gD, er, es, gE, et, eu, bW, ev, ew, bX int32
	var bY, gF, ex, gG, gH, bZ, b0, aU, gI, gJ, ey, gK, gL, b1, aV, b2 int32
	var aW, gM, gN, gO, gP, b3, aX, b4, b5, gQ, ez, gR, gS, gT, gU, gV int32
	var eA, gW, gX, b6, eB, gY, gZ, g0, g1, g2, g3, g4, eC, g5, g6, aY int32
	var g7, b7, b8, g8, eD, g9, ha, hb, hc, hd, he, hf, hg, eE, hh, hi int32
	var hj, hk, hl, aZ, b9, ca, cb, hm, eF, hn, ho, hp, hq, hr, eG, hs int32
	var ht, cc, eH, hu, hv, hw, hx, hy, hz, hA, eI, hB, hC, a0, hD, cd int32
	var ce, hE, eJ, hF, hG, hH, hI, hJ, hK, hL, hM, eK, hN, hO, hP, hQ int32
	var hR, cf, cg, ch, ci, hS, hT, hU, cj, ck, a1, cl, hV, eL, hW, hX int32
	var hY, hZ, h0, eM, h1, h2, cm, eN, h3, h4, h5, h6, h7, h8, h9, eO int32
	var ia, ib, a2, ic, cn, co, id, eP, ie, ig, ih, ii, ij, ik, il, im int32
	var eQ, in, io, ip, iq, ir, eR, eS, eT, eU, is, it, iu, D, E, F int32
	var G, H, iv, iw, ix, iy, iz, iA, ax, iB, iC, iD int32
	var iE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fp, fs, fw, fz, fB, fE, fM, fP, fT, fW, fY, f1, f7, gn, gq
	s = 0
	eV = m.G1
	if eV == 2 {
		goto w
	}
	cp = s
	a3 = s
	ab = s
	a4 = s
	cq = s
x:
	e5 = m.G1
	if e5 == 2 {
		goto y
	}
	w = s
z:
	fc = m.G1
	if fc == 0 {
		goto A
	}
	a5 = cp
	cu = s
	A = cq
	ac = s
B:
	fe = m.G1
	if fe == 0 {
		goto C
	}
	bX = a5
	bY = a4
D:
	gF = m.G1
	ex = 0
	if base.B2i32(gF == ex)|base.B2i32(w == ex) != 0 {
		goto E
	}
F:
	gH = m.G1
	if gH == 0 {
		goto G
	}
	bZ = bX
	b0 = a3
	aU = bY
H:
	gI = m.G1
	if gI == 0 {
		goto I
	}
J:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(w == 1) != 0 {
		goto K
	}
L:
	gL = m.G1
	if gL == 0 {
		goto M
	}
	b1 = bZ
	aV = b0
	b2 = ab
	aW = aU
N:
	gM = m.G1
	if gM == 0 {
		goto O
	}
P:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(w == 2) != 0 {
		goto Q
	}
R:
	gP = m.G1
	if gP == 0 {
		goto S
	}
	b3 = b1
	aX = aV
	b4 = b2
	b5 = aW
T:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(w == 3) != 0 {
		goto U
	}
V:
	hl = m.G1
	if hl == 0 {
		goto W
	}
	aZ = b3
	b9 = aX
	ca = b4
	cb = b5
X:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(w == 4) != 0 {
		goto Y
	}
Z:
	hR = m.G1
	if hR == 0 {
		goto aa
	}
	cf = aZ
	cg = b9
	ch = ca
	ci = cb
ab:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(w == 5) != 0 {
		goto ac
	}
ad:
	hU = m.G1
	if hU == 0 {
		goto ae
	}
	cj = cf
	ck = cg
	a1 = ch
	cl = ci
af:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(w == 6) != 0 {
		goto ag
	}
ah:
	ir = m.G1
	if ir == 0 {
		goto ai
	}
	eR = cj
	eS = ck
	eT = a1
	eU = cl
aj:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(w == 7) != 0 {
		goto ak
	}
al:
	iu = m.G1
	if iu == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 20
	eZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cp = e0
	a3 = e1
	ab = e2
	a4 = e4
	cq = e3
	goto x
d:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = H
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = D
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = A
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 20
	m.StepsLeft = b
	return 0
y:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	w = fb
	goto z
A:
	fd = m.G0
	cr = fd - 16
	m.G0 = cr
	cs = l0 + 468
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a5 = base.B2i32(ct == 0)
	cu = cs
	A = cr
	ac = ct
	goto B
C:
	if a5 == 0 {
		goto an
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0+548)))
	if fi == 0 {
		bW = s
		goto o
	}
	m.StepsLeft = b - 1
	ad = Fn9751(m, 131100)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto ao
	}
	av = 0
ap:
	f7 = base.B2i32(av == 0)
	if av == 0 {
		dN = 48
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A+12))) = av
	dN = 0
aq:
	if av == 0 {
		ev = dN
		ew = a4
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)+12))
	f8 = base.B2i32(j == 0)
	if j == 0 {
		ev = f8
		ew = j
		goto p
	}
	aD = 1
	bA = base.I32_wrap_i64(base.I64_extend_i32_u(aD) * base.I64_extend_i32_u(int32(2624)))
	m.StepsLeft = b - 1
	n = Fn9751(m, bA)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto h
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	if f9&3 == 0 {
		goto h
	}
	if bA == 0 {
		goto h
	}
	base.MemoryFill(m, n, int32(0), bA)
h:
	ga = base.B2i32(n == 0)
	if n == 0 {
		bZ = ga
		b0 = aD
		aU = j
		goto H
	}
	Z = j + 4
	T = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	if T == 0 {
		bE = s
		U = aD
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE != 0 {
		goto ar
	}
	aI = s
	dO = aD
	dP = ab
as:
	bD = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if uint32(aE) < uint32(bD) {
		goto at
	}
	if bD == 0 {
		bE = aI
		U = 1
		goto q
	}
	aJ = bD << 1
	gc = base.B2i32(1073741824 <= uint32(aJ))
	if 1073741824 <= uint32(aJ) {
		b3 = gc
		aX = aJ
		b4 = dP
		b5 = j
		goto T
	}
	bE = aI
	U = aJ
q:
	bF = U << 2
	aK = bF + 8
	if uint32(aK) < uint32(bF) {
		aZ = bF
		b9 = U
		ca = aK
		cb = j
		goto X
	}
	m.StepsLeft = b - 1
	V = Fn9754(m, T, aK)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		cf = V
		cg = U
		ch = aK
		ci = j
		goto ab
	}
	if T != 0 {
		goto au
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	dR = dQ
av:
	*(*int32)(unsafe.Add(a, uint32(l0+524))) = V
	*(*int32)(unsafe.Add(a, uint32(V+4))) = U
	bG = V
	bH = bE
	dS = U
	dT = dR
aw:
	aL = dT - bH
	if 1073741824 <= uint32(aL) {
		cj = bG
		ck = dS
		a1 = aL
		cl = j
		goto af
	}
	dU = 2
	bI = bH << (uint(dU) % 32)
	dV = aL << (uint(dU) % 32)
	if dV != 0 {
		goto ax
	}
ay:
	aM = j + 65536
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	ge = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dX = 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ge + dX
	*(*int32)(unsafe.Add(a, uint32(bJ+bI+8))) = n
	dY = l0 + 536
	gf = *(*int32)(unsafe.Add(a, uint32(dY)))
	if uint32(Z) <= uint32(gf-dX) {
		goto az
	}
aA:
	dZ = l0 + 540
	gg = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if uint32(gg) < uint32(aM) {
		goto aB
	}
aC:
	d0 = n + 28
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	gi = gh & 223
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(gi)
	*(*int32)(unsafe.Add(a, uint32(n+44))) = j
	*(*int32)(unsafe.Add(a, uint32(n+36))) = l0
	d1 = l0 + 528
	gj = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = gj + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[50]))
	aN = *(*int32)(unsafe.Add(a, _consts[51]))
	gk = *(*int32)(unsafe.Add(a, _consts[52]))
	if aN == gk {
		goto aD
	}
	aP = aN
	bL = d3
aE:
	if aP != 0 {
		goto aF
	}
	bR = d2
aG:
	d4 = 2
	d5 = bR << (uint(d4) % 32)
	d6 = (aP - bR) << (uint(d4) % 32)
	if d6 != 0 {
		goto aH
	}
aI:
	gp = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(gp+d5))) = n
	gq = 18724288
	gr = *(*int32)(unsafe.Add(a, _consts[51]))
	d8 = 1
	*(*int32)(unsafe.Add(a, _consts[51])) = gr + d8
	gs = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(Z) <= uint32(gs-d8) {
		goto aJ
	}
aK:
	gt = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(gt) < uint32(aM) {
		goto aL
	}
aM:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(n+28))))
	bS = gu
	i = n
aN:
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(i+16))) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(i+32))) = l1
	gv = base.I32_div_s(l1-l0-24, int32(11))
	iE = *(*int64)(unsafe.Add(a, uint32(gv)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = iE
	d9 = 4
	ea = *(*int32)(unsafe.Add(a, uint32(i+44)))
	eb = ea + d9
	ec = base.I32_rem_u_s(eb, aR)
	if ec != 0 {
		goto aO
	}
	ed = 0
aP:
	C = ed + eb
	*(*int32)(unsafe.Add(a, uint32(i+d9))) = C
	aS = base.I32_div_u_s(ea-C+65536, aR)
	*(*uint16)(unsafe.Add(a, uint32(i+18))) = uint16(aS)
	bT = 0
	base.MemoryFill(m, i+60, bT, int32(256))
	base.MemoryFill(m, i+2108, bT, int32(512))
	gw = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	bU = gw * aS
	if bS&32 == bT {
		goto aQ
	}
	ee = aS
	ef = bS
aR:
	gz = ef & 223
	*(*uint8)(unsafe.Add(a, uint32(i+28))) = uint8(gz)
	eg = 52
	bV = i + eg
	eh = 56
	*(*int32)(unsafe.Add(a, uint32(bV))) = l1 + eh
	ei = l1 + 60
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(i+eh))) = ej
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*uint16)(unsafe.Add(a, uint32(i+20))) = uint16(aS)
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ek
	el = 4
	*(*int32)(unsafe.Add(a, uint32(C+el))) = C + bU
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	*(*int32)(unsafe.Add(a, uint32(ej))) = bV
	em = l1 + eg
	gA = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = i
	*(*int32)(unsafe.Add(a, uint32(i+40))) = gA
	aT = 1
	en = l1 + el
	gB = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = gB + aT
	*(*int32)(unsafe.Add(a, uint32(ei))) = bV
	eo = l1 + 80
	gC = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = gC + aT
	ep = ee & 65535
	eq = l1 + 84
	gD = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + gD
	if ac != 0 {
		bW = aT
		goto o
	}
	er = l0 + 548
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(i+16))))
	et = es - ep*gE
	if uint32(et) <= uint32(es) {
		goto aS
	}
	eu = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(er))) = eu
	bW = aT
o:
	m.G0 = A + 16
	m.StepsLeft = b
	return bW
p:
	bX = ev
	bY = ew
	goto D
an:
	ff = *(*int32)(unsafe.Add(a, uint32(ac+40)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ff
	cv = l0 + 464
	fg = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = fg - 1
	cw = ac + 28
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	cx = fh & -25
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(cx)
	bS = cx
	i = ac
	goto aN
ao:
	x = ad - 8
	if ad&65535 == 0 {
		goto aU
	}
	a6 = ad - 4
	cy = *(*int32)(unsafe.Add(a, uint32(a6)))
	cz = (ad+65535)&-65536 - 8
	if uint32(cz-x) <= 15 {
		goto aV
	}
	cA = 0
aW:
	B = cz + cA
	W = B - x
	a7 = cy&-8 - W
	if cy&3 == 0 {
		goto aX
	}
	fk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ae = 1
	cB = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a7 | fk&ae | cB
	cC = B + a7
	fl = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = fl | ae
	fm = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = W | fm&ae | cB
	g = x + W
	fn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fn | ae
	cD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cD&ae != 0 {
		c = x
		k = W
		goto a
	}
	if cD&2 == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	t = ay + W
	e = x - ay
	fo = *(*int32)(unsafe.Add(a, _consts[56]))
	if e != fo {
		goto aY
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cM = 3
	if cL&cM != cM {
		c = e
		k = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cL & -2
	*(*int32)(unsafe.Add(a, _consts[57])) = t
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t | 1
e:
	v = B
r:
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bk&3 == 0 {
		goto b
	}
	bl = bk & -8
	if uint32(bl) <= 65568 {
		goto b
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bk&bm | 65554
	dc = 65552
	bn = v + dc
	aA = bl - dc
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58]))) = aA | 3
	dd = v + bl
	fK = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = fK | bm
	h = bn + aA
	de = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	if de&bm != 0 {
		d = bn
		l = aA
		goto c
	}
	if de&2 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	u = aB + aA
	f = bn - aB
	fL = *(*int32)(unsafe.Add(a, _consts[56]))
	if f != fL {
		goto aZ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dn = 3
	if dm&dn != dn {
		d = f
		l = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dm & -2
	*(*int32)(unsafe.Add(a, _consts[57])) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u | 1
b:
	av = v + 8
	goto ap
aU:
	v = x
	goto r
aV:
	cA = 65536
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a7
	fj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(B))) = fj + W
	v = B
	goto r
i:
	goto e
a:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai&2 == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai & -2
	*(*int32)(unsafe.Add(a, uint32(c+k))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | 1
	y = k
a1:
	if uint32(y) <= 255 {
		goto a2
	}
	if uint32(y) <= 16777215 {
		goto a3
	}
	X = 31
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bi = X << 2
	c6 = *(*int32)(unsafe.Add(a, _consts[60]))
	c7 = int32(1) << (uint(X) % 32)
	if c6&c7 == 0 {
		goto a5
	}
	if X != 31 {
		goto a6
	}
	c8 = 0
a7:
	fI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[61])))
	bj = y << (uint(c8) % 32)
	N = fI
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if fJ&-8 == y {
		goto a9
	}
	c9 = N + int32(uint32(bj)>>29)&4
	da = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if da != 0 {
		bj = bj << 1
		N = da
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c9+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto e
k:
	if af == 0 {
		c = e
		k = t
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cO = cN << 2
	fr = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[61])))
	if fr == e {
		goto ba
	}
	fu = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if e == fu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = o
bc:
	if o == 0 {
		c = e
		k = t
		goto a
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = af
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ba != 0 {
		goto be
	}
bf:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bb == 0 {
		c = e
		k = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = o
	c = e
	k = t
	goto a
bg:
	o = 0
	goto k
bh:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = I
	c = e
	k = t
	goto a
aY:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ay) <= 255 {
		goto bi
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != I {
		goto bj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cF != 0 {
		goto bk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cG == 0 {
		goto bg
	}
	cH = cG
	cI = e + 16
bl:
	ag = cH
	ah = cI
	J = ag
	a9 = ah
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if cJ != 0 {
		ag = cJ
		ah = J + 20
		J = ag
		a9 = ah
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if cK != 0 {
		ag = cK
		ah = J + 16
		J = ag
		a9 = ah
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	o = J
	goto k
bi:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I != a8 {
		goto bh
	}
	fp = 18896296
	fq = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = fq & base.I32_rotl(int32(-2), int32(uint32(ay)>>3))
	c = e
	k = t
	goto a
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cE
	o = I
	goto k
bk:
	cH = cF
	cI = e + 20
	goto bl
ba:
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[61]))) = o
	if o != 0 {
		goto bd
	}
	fs = 18896300
	ft = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = ft & base.I32_rotl(int32(-2), cN)
	c = e
	k = t
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = o
	goto bc
be:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = o
	goto bf
f:
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj | 1
	if c != cR {
		y = aj
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = aj
	goto e
l:
	if ak == 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c0 = cZ << 2
	fD = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[61])))
	if fD == g {
		goto bm
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if g == fG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = p
bo:
	if p == 0 {
		goto f
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ak
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if be != 0 {
		goto bq
	}
br:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bf == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = p
	goto f
bs:
	p = 0
	goto l
a0:
	fv = *(*int32)(unsafe.Add(a, _consts[63]))
	if fv == g {
		goto bt
	}
	cR = *(*int32)(unsafe.Add(a, _consts[56]))
	if cR == g {
		goto bu
	}
	aj = ai&-8 + k
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(ai) <= 255 {
		goto bv
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if K != g {
		goto bw
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cT != 0 {
		goto bx
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cU == 0 {
		goto bs
	}
	cV = cU
	cW = g + 16
by:
	al = cV
	am = cW
	L = al
	bd = am
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if cX != 0 {
		al = cX
		am = L + 20
		L = al
		bd = am
		goto t
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cY != 0 {
		al = cY
		am = L + 16
		L = al
		bd = am
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	p = L
	goto l
bt:
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	fw = 18896308
	fx = *(*int32)(unsafe.Add(a, _consts[64]))
	cP = fx + k
	*(*int32)(unsafe.Add(a, _consts[64])) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cP | 1
	fy = *(*int32)(unsafe.Add(a, _consts[56]))
	if c != fy {
		goto i
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = cQ
	*(*int32)(unsafe.Add(a, _consts[56])) = cQ
	goto e
bu:
	*(*int32)(unsafe.Add(a, _consts[56])) = c
	fz = 18896304
	fA = *(*int32)(unsafe.Add(a, _consts[57]))
	az = fA + k
	*(*int32)(unsafe.Add(a, _consts[57])) = az
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az | 1
	*(*int32)(unsafe.Add(a, uint32(c+az))) = az
	goto e
bv:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bc != K {
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = bc
		*(*int32)(unsafe.Add(a, uint32(bc)+12)) = K
		goto f
	}
	fB = 18896296
	fC = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = fC & base.I32_rotl(int32(-2), int32(uint32(ai)>>3))
	goto f
bw:
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cS
	p = K
	goto l
bx:
	cV = cT
	cW = g + 20
	goto by
bm:
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[61]))) = p
	if p != 0 {
		goto bp
	}
	fE = 18896300
	fF = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = fF & base.I32_rotl(int32(-2), cZ)
	goto f
bn:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = p
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = p
	goto br
a2:
	bg = y & 248
	c1 = bg + 18896336
	c2 = *(*int32)(unsafe.Add(a, _consts[62]))
	c3 = int32(1) << (uint(int32(uint32(y)>>3)) % 32)
	if c2&c3 == 0 {
		goto bz
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[65])))
	bh = fH
bA:
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[65]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	goto e
bz:
	*(*int32)(unsafe.Add(a, _consts[62])) = int32(int64(c3) | int64(c2))
	bh = c1
	goto bA
a3:
	c4 = base.I32_clz(int32(uint32(y) >> 8))
	c5 = 1
	X = int32(uint32(y)>>(uint(38-c4)%32))&c5 | c4<<(uint(c5)%32) ^ 62
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[61]))) = c
	*(*int32)(unsafe.Add(a, _consts[60])) = int32(int64(c7) | int64(c6))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi + 18896600
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto e
a6:
	c8 = 25 - int32(uint32(X)>>1)
	goto a7
a9:
	db = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = db
	goto i
j:
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aq&2 == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aq & -2
	*(*int32)(unsafe.Add(a, uint32(d+l))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l | 1
	z = l
bC:
	if uint32(z) <= 255 {
		goto bD
	}
	if uint32(z) <= 16777215 {
		goto bE
	}
	Y = 31
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	by = Y << 2
	dH = *(*int32)(unsafe.Add(a, _consts[60]))
	dI = int32(1) << (uint(Y) % 32)
	if dH&dI == 0 {
		goto bG
	}
	if Y != 31 {
		goto bH
	}
	dJ = 0
bI:
	f5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[61])))
	bz = z << (uint(dJ) % 32)
	S = f5
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if f6&-8 == z {
		goto bK
	}
	dK = S + int32(uint32(bz)>>29)&4
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	if dL != 0 {
		bz = bz << 1
		S = dL
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(dK+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto b
m:
	if an == 0 {
		d = f
		l = u
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dp = do << 2
	fO = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[61])))
	if fO == f {
		goto bL
	}
	fR = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if f == fR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = q
bN:
	if q == 0 {
		d = f
		l = u
		goto c
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = an
	bq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bq != 0 {
		goto bP
	}
bQ:
	br = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if br == 0 {
		d = f
		l = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(br)+24)) = q
	d = f
	l = u
	goto c
bR:
	q = 0
	goto m
bS:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = O
	d = f
	l = u
	goto c
aZ:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aB) <= 255 {
		goto bT
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != O {
		goto bU
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if dg != 0 {
		goto bV
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dh == 0 {
		goto bR
	}
	di = dh
	dj = f + 16
bW:
	ao = di
	ap = dj
	P = ao
	bp = ap
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if dk != 0 {
		ao = dk
		ap = P + 20
		P = ao
		bp = ap
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if dl != 0 {
		ao = dl
		ap = P + 16
		P = ao
		bp = ap
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	q = P
	goto m
bT:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O != bo {
		goto bS
	}
	fM = 18896296
	fN = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = fN & base.I32_rotl(int32(-2), int32(uint32(aB)>>3))
	d = f
	l = u
	goto c
bU:
	df = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = df
	q = O
	goto m
bV:
	di = dg
	dj = f + 20
	goto bW
bL:
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[61]))) = q
	if q != 0 {
		goto bO
	}
	fP = 18896300
	fQ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = fQ & base.I32_rotl(int32(-2), do)
	d = f
	l = u
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = q
	goto bN
bP:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+24)) = q
	goto bQ
g:
	*(*int32)(unsafe.Add(a, uint32(d+ar))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar | 1
	if d != ds {
		z = ar
		goto bC
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = ar
	goto b
n:
	if as == 0 {
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dB = dA << 2
	f0 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[61])))
	if f0 == h {
		goto bX
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if h == f3 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = r
bZ:
	if r == 0 {
		goto g
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = as
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bu != 0 {
		goto b1
	}
b2:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bv == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = r
	goto g
b3:
	r = 0
	goto n
bB:
	fS = *(*int32)(unsafe.Add(a, _consts[63]))
	if fS == h {
		goto b4
	}
	ds = *(*int32)(unsafe.Add(a, _consts[56]))
	if ds == h {
		goto b5
	}
	ar = aq&-8 + l
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aq) <= 255 {
		goto b6
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if Q != h {
		goto b7
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if du != 0 {
		goto b8
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dv == 0 {
		goto b3
	}
	dw = dv
	dx = h + 16
b9:
	at = dw
	au = dx
	R = at
	bt = au
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if dy != 0 {
		at = dy
		au = R + 20
		R = at
		bt = au
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if dz != 0 {
		at = dz
		au = R + 16
		R = at
		bt = au
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	r = R
	goto n
b4:
	*(*int32)(unsafe.Add(a, _consts[63])) = d
	fT = 18896308
	fU = *(*int32)(unsafe.Add(a, _consts[64]))
	dq = fU + l
	*(*int32)(unsafe.Add(a, _consts[64])) = dq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dq | 1
	fV = *(*int32)(unsafe.Add(a, _consts[56]))
	if d != fV {
		goto j
	}
	dr = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = dr
	*(*int32)(unsafe.Add(a, _consts[56])) = dr
	goto b
b5:
	*(*int32)(unsafe.Add(a, _consts[56])) = d
	fW = 18896304
	fX = *(*int32)(unsafe.Add(a, _consts[57]))
	aC = fX + l
	*(*int32)(unsafe.Add(a, _consts[57])) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC | 1
	*(*int32)(unsafe.Add(a, uint32(d+aC))) = aC
	goto b
b6:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bs != Q {
		*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bs
		*(*int32)(unsafe.Add(a, uint32(bs)+12)) = Q
		goto g
	}
	fY = 18896296
	fZ = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = fZ & base.I32_rotl(int32(-2), int32(uint32(aq)>>3))
	goto g
b7:
	dt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = dt
	r = Q
	goto n
b8:
	dw = du
	dx = h + 20
	goto b9
bX:
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[61]))) = r
	if r != 0 {
		goto b0
	}
	f1 = 18896300
	f2 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = f2 & base.I32_rotl(int32(-2), dA)
	goto g
bY:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = r
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = r
	goto b2
bD:
	bw = z & 248
	dC = bw + 18896336
	dD = *(*int32)(unsafe.Add(a, _consts[62]))
	dE = int32(1) << (uint(int32(uint32(z)>>3)) % 32)
	if dD&dE == 0 {
		goto ca
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65])))
	bx = f4
cb:
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx
	goto b
ca:
	*(*int32)(unsafe.Add(a, _consts[62])) = int32(int64(dE) | int64(dD))
	bx = dC
	goto cb
bE:
	dF = base.I32_clz(int32(uint32(z) >> 8))
	dG = 1
	Y = int32(uint32(z)>>(uint(38-dF)%32))&dG | dF<<(uint(dG)%32) ^ 62
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[61]))) = d
	*(*int32)(unsafe.Add(a, _consts[60])) = int32(int64(dI) | int64(dH))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = by + 18896600
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto b
bH:
	dJ = 25 - int32(uint32(Y)>>1)
	goto bI
bK:
	dM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dM
	goto j
ar:
	aF = 0
	bB = aE
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(uint32(aF+bB) >> 1)
	gb = *(*int32)(unsafe.Add(a, uint32(T+8+aw<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(gb+4)))
	if uint32(aG) < uint32(Z) {
		goto cd
	}
	if uint32(aG) <= uint32(Z) {
		b1 = aF
		aV = aw
		b2 = aG
		aW = j
		goto N
	}
	bC = aF
	aH = aw
ce:
	if uint32(bC) < uint32(aH) {
		aF = bC
		bB = aH
		goto cc
	}
	aI = aH
	dO = aw
	dP = aG
	goto as
cd:
	bC = aw + 1
	aH = bB
	goto ce
at:
	bG = T
	bH = aI
	dS = dO
	dT = aE
	goto aw
au:
	gd = *(*int32)(unsafe.Add(a, uint32(V)))
	dR = gd
	goto av
ax:
	dW = bG + bI
	base.MemoryCopy(m, dW+12, dW+8, dV)
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(dY))) = Z
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aM
	goto aC
aD:
	if aN != 0 {
		goto cf
	}
	aO = 128
cg:
	m.StepsLeft = b - 1
	bK = Fn9754(m, d3, aO<<2)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		eR = aO
		eS = bI
		eT = aL
		eU = j
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = aO
	*(*int32)(unsafe.Add(a, _consts[50])) = bK
	gl = *(*int32)(unsafe.Add(a, _consts[51]))
	aP = gl
	bL = bK
	goto aE
cf:
	aO = aN << 1
	goto cg
aF:
	bM = aP
	bN = d2
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(uint32(bM+bN) >> 1)
	gm = *(*int32)(unsafe.Add(a, uint32(bL+bO<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(gm+44)))
	gn = base.B2i32(uint32(bP) < uint32(j))
	if uint32(bP) < uint32(j) {
		goto ci
	}
	bQ = bO
cj:
	if uint32(bP) < uint32(j) {
		goto ck
	}
	aQ = bN
cl:
	if uint32(aQ) < uint32(bQ) {
		bM = bQ
		bN = aQ
		goto ch
	}
	bR = aQ
	goto aG
ci:
	bQ = bM
	goto cj
ck:
	aQ = bO + 1
	goto cl
aH:
	d7 = d5 + bL
	base.MemoryCopy(m, d7+4, d7, d6)
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[53])) = Z
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[54])) = aM
	goto aM
aO:
	ed = aR - ec
	goto aP
aQ:
	if bU != 0 {
		goto cm
	}
cn:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(i+28))))
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(i+18))))
	ee = gy
	ef = gx
	goto aR
cm:
	base.MemoryFill(m, C, int32(0), bU)
	goto cn
aS:
	eu = et
	goto aT
E:
	m.StepsLeft = b - 1
	Fn4346(m)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		D = bX
		E = a3
		F = ab
		G = bY
		H = 0
		goto d
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn9752(m, aU)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn4346(m)
	a = m.M
	b = m.StepsLeft
	ey = 1
	gK = m.G1
	if gK == ey {
		D = bZ
		E = b0
		F = ab
		G = aU
		H = ey
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3907(m, 16784330, A)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		D = b1
		E = aV
		F = b2
		G = aW
		H = 2
		goto d
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ez = 0
	gR = m.G1
	if gR == 2 {
		goto co
	}
	b6 = aX
	eB = ez
cp:
	gY = m.G1
	if gY == 2 {
		goto cq
	}
	eC = ez
cr:
	g5 = m.G1
	if g5 == 0 {
		goto cs
	}
	b7 = b6
	b8 = eB
ct:
	g8 = m.G1
	eD = 0
	if base.B2i32(g8 == eD)|base.B2i32(eC == eD) != 0 {
		goto cu
	}
cv:
	ha = m.G1
	if ha == 0 {
		goto cw
	}
cx:
	hk = m.G1
	if hk == 1 {
		D = b3
		E = aX
		F = b4
		G = b5
		H = 3
		goto d
	}
	goto V
co:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 8
	gV = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(eA)))
	gX = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	b6 = gW
	eB = gX
	goto cp
cy:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = b7
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = b8
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 8
	goto cx
cq:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	eC = g4
	goto cr
cs:
	g6 = m.G0
	aY = g6 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY))) = b6
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = 4
	g7 = *(*int32)(unsafe.Add(a, _consts[11]))
	b7 = g7
	b8 = aY
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn3887(m, b7, 16956367, b8)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto cy
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	eF = 0
	hn = m.G1
	if hn == 2 {
		goto cz
	}
	cc = aZ
	eH = eF
cA:
	hu = m.G1
	if hu == 2 {
		goto cB
	}
	eI = eF
cC:
	hB = m.G1
	if hB == 0 {
		goto cD
	}
	cd = cc
	ce = eH
cE:
	hE = m.G1
	eJ = 0
	if base.B2i32(hE == eJ)|base.B2i32(eI == eJ) != 0 {
		goto cF
	}
cG:
	hG = m.G1
	if hG == 0 {
		goto cH
	}
cI:
	hQ = m.G1
	if hQ == 1 {
		D = aZ
		E = b9
		F = ca
		G = cb
		H = 4
		goto d
	}
	goto Z
cz:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 8
	hr = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(eG)))
	ht = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	cc = hs
	eH = ht
	goto cA
cJ:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = 0
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cd
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = ce
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 8
	goto cI
cB:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	eI = hA
	goto cC
cD:
	hC = m.G0
	a0 = hC - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = cc
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 8
	hD = *(*int32)(unsafe.Add(a, _consts[11]))
	cd = hD
	ce = a0
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn3887(m, cd, 16956323, ce)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto cJ
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn3907(m, 16899415, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		D = cf
		E = cg
		F = ch
		G = ci
		H = 5
		goto d
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	eL = 0
	hW = m.G1
	if hW == 2 {
		goto cK
	}
	cm = 4
	eN = eL
cL:
	h3 = m.G1
	if h3 == 2 {
		goto cM
	}
	eO = eL
cN:
	ia = m.G1
	if ia == 0 {
		goto cO
	}
	cn = cm
	co = eN
cP:
	id = m.G1
	eP = 0
	if base.B2i32(id == eP)|base.B2i32(eO == eP) != 0 {
		goto cQ
	}
cR:
	ig = m.G1
	if ig == 0 {
		goto cS
	}
cT:
	iq = m.G1
	if iq == 1 {
		D = cj
		E = ck
		F = a1
		G = cl
		H = 6
		goto d
	}
	goto ah
cK:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 8
	h0 = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(eM)))
	h2 = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	cm = h1
	eN = h2
	goto cL
cU:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = 0
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = cn
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = co
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 8
	goto cT
cM:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	eO = h9
	goto cN
cO:
	ib = m.G0
	a2 = ib - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2))) = cm
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a1
	ic = *(*int32)(unsafe.Add(a, _consts[11]))
	cn = ic
	co = a2
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn3887(m, cn, 16956367, co)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto cU
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn3907(m, 16899336, 0)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		D = eR
		E = eS
		F = eT
		G = eU
		H = 7
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4572(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, d3, d4, d5, d6, d7, u, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ab, b8, b9, aV, aW, aX, aY, aZ, a0, ca, a1, cb, ek int32
	var el, em, en, eo, ep, eq, B, er, es, cc, cd, ce, ay, a2, ao, a3 int32
	var et, f, cf, h, i, cg, x, ch, ci, z, G, j, eu, H, cj, a4 int32
	var ck, ev, I, ew, a5, ap, ac, cl, a6, a7, cm, cn, J, az, aA, aq int32
	var e, ex, co, cp, cq, a8, ad, ae, af, ey, cr, cs, ez, ct, aB, ar int32
	var eA, cu, eB, eC, a9, aC, eD, cv, ba, eE, cw, eF, eG, b, d, C int32
	var K, cx, as, eH, at, A, g, eI, eJ, cy, au, eK, eL, eM, eN, bb int32
	var cz, bc, eO, aD, cA, eP, eQ, cB, eR, cC, cD, cE, cF, L, D, k int32
	var v, eS, cG, av, eT, eU, cH, eV, eW, ag, aw, cI, eX, cJ, eY, cK int32
	var aE, cL, eZ, cM, e0, e1, cN, bd, cO, cP, be, E, e2, N, cQ, bf int32
	var aF, e3, e4, e5, cR, e6, cS, e7, e8, e9, cT, aG, cU, fa, fb, fc int32
	var cV, fd, cW, cX, fe, ah, cY, ff, fg, fh, aH, ai, bg, aI, fi, fj int32
	var fk, cZ, fl, c0, fm, fn, fo, c1, aJ, c2, fp, fq, fr, c3, fs, c4 int32
	var c5, ft, aj, c6, fu, fv, fw, bh, fx, ak, bi, aK, fy, fz, fA, c7 int32
	var fB, c8, fC, fD, fE, c9, aL, da, fF, fG, fH, db, fI, dc, dd, fJ int32
	var al, de, fK, fL, fM, fN, df, dg, dh, fO, bj, di, aM, fP, aN, dj int32
	var O, am, an, fQ, dk, ax, fR, fS, fT, fU, dl, fV, dm, dn, bk, fW int32
	var do, aO, dp, fX, fY, dq, fZ, dr, ds, f0, dt, f1, P, y, F, du int32
	var aP, f2, bl, f3, f4, f5, bm, bn, bo, bp, bq, br, f6, f7, f8, bs int32
	var bt, bu, bv, aQ, bw, bx, f9, l, n, s, o, p, q, r, ga, dv int32
	var by, dw, dx, bz, dy, dz, dA, dB, dC, dD, dE, dF, dG, gb, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, gc, bK, bL, bM, bN, aR, bO, bP int32
	var bQ, bR, bS, gd, dH, ge, gf, gg, gh, gi, dI, gj, gk, bT, dJ, gl int32
	var gm, gn, gp, gq, gr, gs, dK, gt, gu, aS, gv, bU, bV, gw, dL, gx int32
	var gy, gz, gA, gB, gC, gD, gE, dM, gF, gG, gH, gI, gJ, bW, aT, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, gK, dN, gL, gM, gN, gO, gP, dO, gQ int32
	var gR, b5, dP, gS, gT, gU, gV, gW, gX, gY, dQ, gZ, g0, aU, g1, b6 int32
	var b7, g2, dR, g3, g4, g5, g6, g7, g8, g9, ha, dS, hb, hc, hd, he int32
	var hf, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, hg, hh, hi, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, hj, hk, hl, hm, hn, ho, w int32
	var hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int64
	t = 0
	d3 = m.G1
	if d3 == 2 {
		goto t
	}
	ab = l0
	b8 = t
	b9 = t
	aV = t
	aW = t
	aX = t
	aY = t
	aZ = t
	a0 = t
	ca = t
	a1 = t
	cb = t
u:
	ek = m.G1
	if ek == 2 {
		goto v
	}
	B = t
w:
	er = m.G1
	if er == 0 {
		goto x
	}
	ay = b8
	a2 = b9
	ao = ca
	a3 = cb
y:
	et = m.G1
	if et == 0 {
		goto z
	}
	f = aZ
	cf = a0
	h = a1
A:
	i = ab
	cg = ay
	x = a2
	ch = aV
	ci = aW
	z = aX
	G = aY
	j = cf
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eu = m.G1
	if eu == 0 {
		goto C
	}
	J = cg
	az = x
	aA = ch
	aq = ci
	e = G
D:
	ex = m.G1
	if ex == 0 {
		goto E
	}
	a8 = az
	ad = aA
	ae = aq
	af = z
F:
	ey = m.G1
	if ey == 0 {
		goto G
	}
	aB = J
	ar = a8
H:
	eA = m.G1
	cu = 0
	if base.B2i32(eA == cu)|base.B2i32(B == cu) != 0 {
		goto I
	}
J:
	eC = m.G1
	if eC == 0 {
		l = i
		n = aB
		s = ar
		o = ad
		p = ae
		q = af
		r = e
		goto a
	}
	a9 = aB
	aC = ar
K:
	eD = m.G1
	if eD == 0 {
		goto L
	}
	ba = i
M:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(B == 1) != 0 {
		goto N
	}
O:
	eG = m.G1
	if eG == 0 {
		goto P
	}
	b = ba
	d = a9
	C = aC
	K = ad
	cx = ae
	as = af
Q:
	eH = m.G1
	if eH == 0 {
		goto R
	}
	bl = cx
S:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(B == 2) != 0 {
		goto T
	}
U:
	f5 = m.G1
	if f5 == 0 {
		goto V
	}
	bm = b
	bn = d
	bo = C
	bp = K
	bq = bl
	br = as
W:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(B == 3) != 0 {
		goto X
	}
Y:
	f8 = m.G1
	if f8 == 0 {
		goto Z
	}
	bs = bm
	bt = bn
	bu = bo
	bv = bp
	aQ = bq
	bw = br
	bx = e
i:
	f9 = m.G1
	if f9 == 0 {
		goto aa
	}
ab:
	l = bs
	n = bt
	s = bu
	o = bv
	p = aQ
	q = bw
	r = bx
a:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	dw = s
	dx = j
ad:
	bz = l
	dy = n
	dz = dw
	dA = o
	dB = p
	dC = q
	dD = r
	dE = f
	dF = dx
	dG = h
ae:
	gb = m.G1
	if gb == 0 {
		goto af
	}
ag:
	bA = bz
	bB = dy
	bC = dz
	bD = dA
	bE = dB
	bF = dC
	bG = dD
	bH = dE
	bI = dF
	bJ = dG
j:
	gc = m.G1
	if gc == 0 {
		goto ah
	}
	bK = bA
	bL = bB
	bM = bC
	bN = bD
	aR = bE
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
ai:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(B == 4) != 0 {
		goto aj
	}
ak:
	gJ = m.G1
	if gJ == 0 {
		goto al
	}
	bW = bK
	aT = bL
	bX = bM
	bY = bN
	bZ = aR
	b0 = bO
	b1 = bP
	b2 = bQ
	b3 = bR
	b4 = bS
am:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(B == 5) != 0 {
		goto an
	}
ao:
	hf = m.G1
	if hf == 0 {
		goto ap
	}
	dT = bW
	dU = aT
	dV = bX
	dW = bY
	dX = bZ
	dY = b0
	dZ = b1
	d0 = b2
	d1 = b3
	d2 = b4
aq:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(B == 6) != 0 {
		goto ar
	}
as:
	hi = m.G1
	if hi == 0 {
		goto at
	}
	m.StepsLeft = c
	return
t:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 48
	d7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(u)))
	d9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eg = *(*int32)(unsafe.Add(a, uint32(u)+36))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+40))
	ei = *(*int32)(unsafe.Add(a, uint32(u)+44))
	ej = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ab = d8
	b8 = ej
	b9 = d9
	aV = ea
	aW = eb
	aX = ec
	aY = ed
	aZ = ee
	a0 = ef
	ca = eg
	a1 = eh
	cb = ei
	goto u
b:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = aa
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = a3
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 48
	m.StepsLeft = c
	return
v:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	B = eq
	goto w
x:
	es = m.G0
	cc = es - 16
	m.G0 = cc
	cd = ab + 1328
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ay = base.B2i32(ce == 0)
	a2 = ce
	ao = cc
	a3 = cd
	goto y
z:
	if ay != 0 {
		bz = ab
		dy = ay
		dz = a2
		dA = aV
		dB = aW
		dC = aX
		dD = aY
		dE = aZ
		dF = a0
		dG = a1
		goto ae
	}
	f = ab + 776
	cf = 0
	h = ab + 780
	goto A
C:
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(j) < uint32(H) {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+768))) = H
	a4 = H << 2
	ck = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ev = base.B2i32(uint32(ck) <= uint32(a4))
	if uint32(ck) <= uint32(a4) {
		bA = i
		bB = ev
		bC = x
		bD = H
		bE = a4
		bF = z
		bG = G
		bH = f
		bI = j
		bJ = h
		goto j
	}
	I = H << 1
	ew = base.B2i32(1073741824 <= uint32(I))
	if 1073741824 <= uint32(I) {
		bK = i
		bL = ew
		bM = x
		bN = H
		aR = I
		bO = z
		bP = G
		bQ = f
		bR = j
		bS = h
		goto ai
	}
	a5 = H << 3
	ap = a5 + 8
	if uint32(ap) < uint32(a5) {
		bW = i
		aT = a5
		bX = x
		bY = ap
		bZ = I
		b0 = z
		b1 = G
		b2 = f
		b3 = j
		b4 = h
		goto am
	}
	m.StepsLeft = c - 1
	ac = Fn9754(m, x, ap)
	a = m.M
	c = m.StepsLeft
	cl = base.B2i32(ac == 0)
	if ac == 0 {
		dT = i
		dU = cl
		dV = ac
		dW = ap
		dX = I
		dY = z
		dZ = G
		d0 = f
		d1 = j
		d2 = h
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i+1328))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = I
	bA = i
	bB = cl
	bC = ac
	bD = ap
	bE = I
	bF = z
	bG = G
	bH = f
	bI = j
	bJ = h
	goto j
aw:
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	cm = int32(uint32(a7&224) >> 5)
	cn = cm & 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cn)
	J = a6
	az = cn
	aA = a7
	aq = a7&31 - 12
	e = cm
	goto D
au:
	cj = x + j<<2 + 8
	if cj != 0 {
		goto aw
	}
	goto av
E:
	switch aq {
	case 0:
	default:
		bm = i
		bn = J
		bo = az
		bp = aA
		bq = aq
		br = z
		goto W
	case 14:
		b = i
		d = J
		C = az
		K = aA
		cx = aq
		as = z
		goto Q
	}
	co = *(*int32)(unsafe.Add(a, uint32(J+16)))
	cp = co & -2
	cq = *(*int32)(unsafe.Add(a, uint32(cp+20)))
	a8 = cp
	ad = co
	ae = cq
	af = base.B2i32(cq == 0)
	goto F
G:
	if af != 0 {
		a9 = J
		aC = a8
		goto K
	}
	cr = J + 20
	cs = ad & 1
	if cs != 0 {
		goto ax
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = ez
ay:
	aB = cs
	ar = ct
	goto H
ax:
	ct = cr
	goto ay
I:
	m.StepsLeft = c - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, ar, i)
	a = m.M
	c = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		Q = i
		R = aB
		S = ar
		T = ad
		U = ae
		V = af
		W = e
		X = f
		Y = j
		Z = h
		aa = 0
		goto b
	}
	goto J
L:
	cv = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = cv
	ba = cv
	goto M
N:
	m.StepsLeft = c - 1
	Fn3907(m, 16809826, ao)
	a = m.M
	c = m.StepsLeft
	cw = 1
	eF = m.G1
	if eF == cw {
		Q = ba
		R = a9
		S = aC
		T = ad
		U = ae
		V = af
		W = e
		X = f
		Y = j
		Z = h
		aa = cw
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	at = int32(uint32(K)>>12) & 31
	switch at {
	case 0:
		goto az
	default:
	case 7:
		goto aA
	case 11:
		goto aB
	case 14:
		goto aC
	}
	bl = at
	goto S
aC:
	df = d + 12
	dg = 0
	dh = base.B2i32(K&262144 == dg)
	if dh == dg {
		goto aD
	}
	bj = df
aE:
	di = d + 4
	aM = *(*int32)(unsafe.Add(a, uint32(di)))
	fP = base.B2i32(aM == 0)
	if aM == 0 {
		l = b
		n = fP
		s = bj
		o = dh
		p = at
		q = aM
		r = e
		goto a
	}
	aN = bj
	dj = 0
	O = aM
	am = e
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = *(*int32)(unsafe.Add(a, uint32(aN)))
	fQ = base.B2i32(an == 0)
	if an == 0 {
		P = fQ
		y = O
		F = am
		goto c
	}
	dk = an & 3
	if dk != 0 {
		P = dk
		y = O
		F = am
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(an&-65536)))
	fR = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if fR == 0 {
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ax+36)))
	if fS == b {
		goto k
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if fT&128 == 0 {
		P = ax
		y = O
		F = am
		goto c
	}
k:
	hC = *(*int64)(unsafe.Add(a, uint32(ax+8)))
	fU = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	dl = base.I32_wrap_i64(int64(uint64(hC*base.I64_extend_i32_u(an-fU)) >> 48))
	fV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dl)>>3)&8188+ax+316)))
	dm = 0
	dn = base.B2i32(int32(uint32(fV)>>(uint(dl)%32))&1 == dm)
	if dn == dm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	P = dn
	y = O
	F = am
c:
	du = aN + 4
	aP = dj + 1
	f2 = base.B2i32(uint32(aP) < uint32(y))
	if uint32(aP) < uint32(y) {
		aN = du
		dj = aP
		O = y
		am = F
		goto aF
	}
	l = b
	n = f2
	s = du
	o = aP
	p = P
	q = y
	r = F
	goto a
az:
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ak == 0 {
		goto l
	}
	bi = 1
	if ak == 0 {
		al = bi
		goto d
	}
	if ak&3 != 0 {
		al = bi
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ak&-65536)))
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if fy == 0 {
		goto m
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aK+36)))
	if fz == b {
		goto m
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if fA&128 == 0 {
		al = bi
		goto d
	}
m:
	c7 = 0
	hA = *(*int64)(unsafe.Add(a, uint32(aK+8)))
	fB = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	c8 = base.I32_wrap_i64(int64(uint64(hA*base.I64_extend_i32_u(ak-fB)) >> 48))
	fC = *(*int32)(unsafe.Add(a, uint32(aK+int32(uint32(c8)>>3)&8188+316)))
	if int32(uint32(fC)>>(uint(c8)%32))&1 == c7 {
		al = c7
		goto d
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b+776))))
	if fD != 1 {
		goto aH
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fE&32 != 0 {
		al = 1
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+780)))
	aL = *(*int32)(unsafe.Add(a, uint32(c9&-65536)))
	da = aL + 28
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	fG = fF | 2
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(fG)
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(b+776))) = uint8(fH)
	db = 1
	hB = *(*int64)(unsafe.Add(a, uint32(aL+8)))
	fI = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	dc = base.I32_wrap_i64(int64(uint64(hB*base.I64_extend_i32_u(c9-fI)) >> 48))
	dd = aL + int32(uint32(dc)>>3)&8188 + 1084
	fJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = int32(int64(fJ) | int64(db<<(uint(dc)%32)))
	al = db
d:
	de = al
aI:
	if de == 0 {
		goto aJ
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+3)))
	if fM&2 != 0 {
		goto aK
	}
l:
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fN & -513
aK:
	l = b
	n = d
	s = C
	o = K
	p = at
	q = as
	r = e
	goto a
aA:
	be = 0
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E == be {
		goto n
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(E+86))))
	if e2&32 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(E+108)))
	if N == d {
		aH = 0
		goto h
	}
	cQ = 0
	if N == cQ {
		aH = cQ
		goto h
	}
	bf = 1
	if N == 0 {
		ah = bf
		goto e
	}
	if N&3 != 0 {
		ah = bf
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N&-65536)))
	e3 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if e3 == 0 {
		goto o
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aF+36)))
	if e4 == b {
		goto o
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if e5&128 == 0 {
		ah = bf
		goto e
	}
o:
	cR = 0
	hw = *(*int64)(unsafe.Add(a, uint32(aF+8)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	cS = base.I32_wrap_i64(int64(uint64(hw*base.I64_extend_i32_u(N-e6)) >> 48))
	e7 = *(*int32)(unsafe.Add(a, uint32(aF+int32(uint32(cS)>>3)&8188+316)))
	if int32(uint32(e7)>>(uint(cS)%32))&1 == cR {
		ah = cR
		goto e
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+776))))
	if e8 != 1 {
		goto aL
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if e9&32 != 0 {
		ah = 1
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+780)))
	aG = *(*int32)(unsafe.Add(a, uint32(cT&-65536)))
	cU = aG + 28
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	fb = fa | 2
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(fb)
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(b+776))) = uint8(fc)
	cV = 1
	hx = *(*int64)(unsafe.Add(a, uint32(aG+8)))
	fd = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	cW = base.I32_wrap_i64(int64(uint64(hx*base.I64_extend_i32_u(cT-fd)) >> 48))
	cX = aG + int32(uint32(cW)>>3)&8188 + 1084
	fe = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = int32(int64(fe) | int64(cV<<(uint(cW)%32)))
	ah = cV
e:
	cY = ah
aM:
	if cY == 0 {
		goto aN
	}
	fg = *(*int32)(unsafe.Add(a, uint32(E+108)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+3)))
	aH = int32(uint32(fh&2) >> 1)
h:
	ai = *(*int32)(unsafe.Add(a, uint32(E+104)))
	if ai == 0 {
		bh = be
		goto p
	}
	bg = 1
	if ai == 0 {
		aj = bg
		goto f
	}
	if ai&3 != 0 {
		aj = bg
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ai&-65536)))
	fi = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if fi == 0 {
		goto q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aI+36)))
	if fj == b {
		goto q
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if fk&128 == 0 {
		aj = bg
		goto f
	}
q:
	cZ = 0
	hy = *(*int64)(unsafe.Add(a, uint32(aI+8)))
	fl = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	c0 = base.I32_wrap_i64(int64(uint64(hy*base.I64_extend_i32_u(ai-fl)) >> 48))
	fm = *(*int32)(unsafe.Add(a, uint32(aI+int32(uint32(c0)>>3)&8188+316)))
	if int32(uint32(fm)>>(uint(c0)%32))&1 == cZ {
		aj = cZ
		goto f
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b+776))))
	if fn != 1 {
		goto aO
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if fo&32 != 0 {
		aj = 1
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b+780)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c1&-65536)))
	c2 = aJ + 28
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	fq = fp | 2
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(fq)
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(b+776))) = uint8(fr)
	c3 = 1
	hz = *(*int64)(unsafe.Add(a, uint32(aJ+8)))
	fs = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	c4 = base.I32_wrap_i64(int64(uint64(hz*base.I64_extend_i32_u(c1-fs)) >> 48))
	c5 = aJ + int32(uint32(c4)>>3)&8188 + 1084
	ft = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = int32(int64(ft) | int64(c3<<(uint(c4)%32)))
	aj = c3
f:
	c6 = aj
aP:
	if c6 == 0 {
		goto aQ
	}
	fv = *(*int32)(unsafe.Add(a, uint32(E+104)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+3)))
	bh = int32(uint32(fw&2) >> 1)
p:
	if bh|aH != 0 {
		goto aR
	}
n:
	fx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fx & -513
aR:
	l = b
	n = d
	s = C
	o = K
	p = at
	q = as
	r = e
	goto a
aB:
	A = d + 4
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	eI = base.B2i32(g == 10)
	if g == 10 {
		l = b
		n = d
		s = C
		o = g
		p = A
		q = eI
		r = e
		goto a
	}
	eJ = base.B2i32(g == 0)
	if g == 0 {
		L = g
		D = eJ
		k = e
		goto g
	}
	cy = g & 3
	if cy != 0 {
		L = g
		D = cy
		k = e
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	eK = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if eK == 0 {
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(au+36)))
	if eL == b {
		goto r
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if eM&128 == 0 {
		L = g
		D = au
		k = e
		goto g
	}
r:
	hs = *(*int64)(unsafe.Add(a, uint32(au+8)))
	eN = *(*int32)(unsafe.Add(a, uint32(au+4)))
	bb = base.I32_wrap_i64(int64(uint64(hs*base.I64_extend_i32_u(g-eN)) >> 48))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>3)&8188+au+316)))
	bc = base.B2i32(int32(uint32(cz)>>(uint(bb)%32))&1 == 0)
	if int32(uint32(cz)>>(uint(bb)%32))&1 == 0 {
		bs = b
		bt = d
		bu = C
		bv = g
		aQ = A
		bw = bc
		bx = e
		goto i
	}
	if C == 0 {
		L = g
		D = bc
		k = e
		goto g
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eO&32 != 0 {
		L = g
		D = bc
		k = 1
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	cA = aD + 28
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	eQ = eP | 2
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(eQ)
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cB)
	ht = *(*int64)(unsafe.Add(a, uint32(aD+8)))
	eR = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	cC = base.I32_wrap_i64(int64(uint64(ht*base.I64_extend_i32_u(d-eR)) >> 48))
	cD = int32(uint32(cC)>>3)&8188 + aD + 1084
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = int32(int64(cE) | int64(int32(1)<<(uint(cC)%32)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF
	L = cF
	D = cE
	k = cB
g:
	v = *(*int32)(unsafe.Add(a, uint32(d+8)))
	eS = base.B2i32(v == 0)
	if v == 0 {
		l = b
		n = eS
		s = v
		o = L
		p = A
		q = D
		r = k
		goto a
	}
	cG = v & 3
	if cG != 0 {
		l = b
		n = cG
		s = v
		o = L
		p = A
		q = D
		r = k
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(v&-65536)))
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if eT == 0 {
		goto s
	}
	eU = *(*int32)(unsafe.Add(a, uint32(av+36)))
	if eU == b {
		goto s
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	eV = base.B2i32(cH&128 == 0)
	if cH&128 == 0 {
		l = b
		n = av
		s = v
		o = eV
		p = A
		q = D
		r = k
		goto a
	}
s:
	hu = *(*int64)(unsafe.Add(a, uint32(av+8)))
	eW = *(*int32)(unsafe.Add(a, uint32(av+4)))
	ag = base.I32_wrap_i64(int64(uint64(hu*base.I64_extend_i32_u(v-eW)) >> 48))
	aw = int32(uint32(ag)>>3) & 8188
	cI = *(*int32)(unsafe.Add(a, uint32(aw+av+316)))
	eX = base.B2i32(int32(uint32(cI)>>(uint(ag)%32))&1 == 0)
	if int32(uint32(cI)>>(uint(ag)%32))&1 == 0 {
		bs = b
		bt = eX
		bu = v
		bv = ag
		aQ = A
		bw = aw
		bx = k
		goto i
	}
	cJ = base.B2i32(k&1 == 0)
	if k&1 == 0 {
		l = b
		n = cJ
		s = v
		o = ag
		p = A
		q = aw
		r = k
		goto a
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if eY&32 != 0 {
		l = b
		n = cJ
		s = v
		o = ag
		p = A
		q = aw
		r = k
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(cK&-65536)))
	cL = aE + 28
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	cM = eZ | 2
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(cM)
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e0)
	hv = *(*int64)(unsafe.Add(a, uint32(aE+8)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	cN = base.I32_wrap_i64(int64(uint64(hv*base.I64_extend_i32_u(cK-e1)) >> 48))
	bd = aE + int32(uint32(cN)>>3)&8188 + 1084
	cO = *(*int32)(unsafe.Add(a, uint32(bd)))
	cP = int32(int64(cO) | int64(int32(1)<<(uint(cN)%32)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cP
	l = b
	n = cP
	s = bd
	o = cO
	p = cM
	q = aw
	r = k
	goto a
aL:
	cY = 1
	goto aM
aN:
	ff = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(E+108))) = ff
	aH = 0
	goto h
aO:
	c6 = 1
	goto aP
aQ:
	fu = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(E+104))) = fu
	bh = be
	goto p
aH:
	de = 1
	goto aI
aJ:
	fK = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = fK
	goto l
aD:
	fO = *(*int32)(unsafe.Add(a, uint32(df)))
	bj = fO
	goto aE
aG:
	bk = am & 1
	if bk == 0 {
		goto aS
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fW&32 != 0 {
		goto aT
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(do&-65536)))
	dp = aO + 28
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	fY = fX | 2
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(fY)
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dq)
	hD = *(*int64)(unsafe.Add(a, uint32(aO+8)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	dr = base.I32_wrap_i64(int64(uint64(hD*base.I64_extend_i32_u(do-fZ)) >> 48))
	ds = int32(uint32(dr)>>3)&8188 + aO + 1084
	f0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = int32(int64(f0) | int64(int32(1)<<(uint(dr)%32)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	f1 = *(*int32)(unsafe.Add(a, uint32(di)))
	P = dt
	y = f1
	F = dq
	goto c
aS:
	P = bk
	y = O
	F = 0
	goto c
aT:
	P = bk
	y = O
	F = 1
	goto c
T:
	m.StepsLeft = c - 1
	Fn3907(m, 16873822, 0)
	a = m.M
	c = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		Q = b
		R = d
		S = C
		T = K
		U = bl
		V = as
		W = e
		X = f
		Y = j
		Z = h
		aa = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = c - 1
	Fn3907(m, 17002225, 0)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		Q = bm
		R = bn
		S = bo
		T = bp
		U = bq
		V = br
		W = e
		X = f
		Y = j
		Z = h
		aa = 3
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 10
	goto ab
ac:
	dv = j + 1
	by = *(*int32)(unsafe.Add(a, uint32(a3)))
	if by != 0 {
		i = l
		cg = n
		x = by
		ch = o
		ci = p
		z = q
		G = r
		j = dv
		goto B
	}
	dw = by
	dx = dv
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(bz+768))) = 0
	goto ag
ah:
	m.G0 = ao + 16
	m.StepsLeft = c
	return
aj:
	dH = 0
	ge = m.G1
	if ge == 2 {
		goto aU
	}
	bT = aR
	dJ = dH
aV:
	gl = m.G1
	if gl == 2 {
		goto aW
	}
	dK = dH
aX:
	gt = m.G1
	if gt == 0 {
		goto aY
	}
	bU = bT
	bV = dJ
aZ:
	gw = m.G1
	dL = 0
	if base.B2i32(gw == dL)|base.B2i32(dK == dL) != 0 {
		goto a0
	}
a1:
	gy = m.G1
	if gy == 0 {
		goto a2
	}
a3:
	gI = m.G1
	if gI == 1 {
		Q = bK
		R = bL
		S = bM
		T = bN
		U = aR
		V = bO
		W = bP
		X = bQ
		Y = bR
		Z = bS
		aa = 4
		goto b
	}
	goto ak
aU:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 8
	gi = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(dI)))
	gk = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	bT = gj
	dJ = gk
	goto aV
a4:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bU
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bV
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 8
	goto a3
aW:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	dK = gs
	goto aX
aY:
	gu = m.G0
	aS = gu - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = bT
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 4
	gv = *(*int32)(unsafe.Add(a, _consts[11]))
	bU = gv
	bV = aS
	goto aZ
a0:
	m.StepsLeft = c - 1
	Fn3887(m, bU, 16956367, bV)
	a = m.M
	c = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto a4
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dN = 0
	gL = m.G1
	if gL == 2 {
		goto a5
	}
	b5 = aT
	dP = dN
a6:
	gS = m.G1
	if gS == 2 {
		goto a7
	}
	dQ = dN
a8:
	gZ = m.G1
	if gZ == 0 {
		goto a9
	}
	b6 = b5
	b7 = dP
ba:
	g2 = m.G1
	dR = 0
	if base.B2i32(g2 == dR)|base.B2i32(dQ == dR) != 0 {
		goto bb
	}
bc:
	g4 = m.G1
	if g4 == 0 {
		goto bd
	}
be:
	he = m.G1
	if he == 1 {
		Q = bW
		R = aT
		S = bX
		T = bY
		U = bZ
		V = b0
		W = b1
		X = b2
		Y = b3
		Z = b4
		aa = 5
		goto b
	}
	goto ao
a5:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 8
	gP = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dO)))
	gR = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	b5 = gQ
	dP = gR
	goto a6
bf:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = b6
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = b7
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	goto be
a7:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	dQ = gY
	goto a8
a9:
	g0 = m.G0
	aU = g0 - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU))) = b5
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 8
	g1 = *(*int32)(unsafe.Add(a, _consts[11]))
	b6 = g1
	b7 = aU
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn3887(m, b6, 16956323, b7)
	a = m.M
	c = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto bf
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = c - 1
	Fn3907(m, 16899415, 0)
	a = m.M
	c = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		Q = dT
		R = dU
		S = dV
		T = dW
		U = dX
		V = dY
		W = dZ
		X = d0
		Y = d1
		Z = d2
		aa = 6
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, eH, eI, eJ, eK, eL, C, eM, eN, eO, eP, eQ, eR, eS, eT, c int32
	var h, cw, cx, cy, cz, br, aq, eU, eV, eW, eX, eY, eZ, e0, u, e1 int32
	var e2, cA, e3, bs, e4, e5, e6, e7, bt, cB, e8, bu, cC, e9, fa, cD int32
	var cE, cF, cG, bv, fb, cH, fc, fd, bw, fe, cI, W, aO, X, ar, ff int32
	var bx, cJ, cK, aP, as, cL, by, cM, cN, aQ, bz, bA, at, aR, bB, bC int32
	var fg, fh, au, cO, fi, fj, bD, bE, bF, bG, cP, fk, cQ, fl, fm, cR int32
	var cS, cT, fn, aS, bH, fo, bI, fp, cU, aT, aU, D, fq, cV, fr, fs int32
	var cW, ft, fu, cX, cY, cZ, c0, I, y, c1, bJ, Y, bK, fv, fw, aV int32
	var fx, fy, c2, fz, aW, aX, E, fA, c3, fB, fC, c4, av, aY, fD, bL int32
	var bM, fE, fF, bN, fG, Z, fH, bO, aZ, bP, fI, fJ, aw, ax, ay, fK int32
	var c5, c6, c7, bQ, c8, c9, da, fL, a0, az, aA, aB, aa, aC, aD, fM int32
	var a1, fN, fO, fP, fQ, fR, fS, f, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, db, dc, dd, de, df int32
	var v, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, bR, bS, gc, gd int32
	var ge, gf, gg, gh, gi, a2, gj, dr, ds, dt, du, bT, dv, dw, aE, bU int32
	var gk, dx, gl, dy, ab, ac, dz, ad, dA, aF, bV, F, dB, aG, a3, aH int32
	var aI, aJ, gm, dC, dD, bW, aK, ae, gn, gp, gq, gr, a4, a5, J, gs int32
	var dE, gt, gu, aL, gv, dF, bX, bY, gw, dG, gx, dH, w, z, p, q int32
	var A, x, r, s, t, gy, gz, gA, a6, e, gB, bZ, b0, dI, dJ, gC int32
	var dK, dL, dM, dN, i, l, j, k, dO, n, o, dP, gD, gE, b1, a7 int32
	var gF, dQ, a8, dR, gG, gH, gI, gJ, a9, ba, gK, gL, dS, gM, aM, gN int32
	var dT, gO, dU, gP, dV, dW, dX, dY, dZ, aN, d0, gQ, d1, bb, d2, bc int32
	var d3, d4, d5, b2, b3, gR, bd, G, af, K, gS, gT, d6, b4, be, bf int32
	var bg, bh, bi, bj, gU, gV, gW, ag, gX, gY, gZ, d7, ah, ai, aj, ak int32
	var al, am, an, ao, g0, g1, d8, d9, ea, eb, bk, ec, ed, ee, ef, eg int32
	var eh, g2, b5, g3, ei, g4, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, g5, g6, g7, g8, g9, ha, g, hb, hc, hd, ej, he, ch, ek, el int32
	var em, en, eo, ep, eq, er, hf, bl, ci, es, cj, ck, cl, cm, cn, co int32
	var hg, et, bm, bn, hh, cp, hi, hj, hk, hl, hm, bo, hn, ho, hp, hq int32
	var B, L, eu, ev, hr, hs, ht, hu, hv, hw, hx, ew, hy, cq, hz, cr int32
	var cs, ap, hA, ex, hB, hC, ct, hD, hE, hF, hG, hH, hI, hJ, hK, hL int32
	var bp, hM, hN, hO, hP, bq, ey, ez, eA, eB, eC, eD, eE, eF, hQ, hR int32
	var cu, hS, N, O, P, Q, R, S, T, U, V, hT, hU, hV, hW, hX int32
	var hY, H, hZ, h0, h1, eG int32
	var h2, h3, h4, cv, h5, h6 int64
	d = 0
	eH = m.G1
	if eH == 2 {
		goto p
	}
	c = l0
	h = l1
	cw = d
	cx = d
	cy = d
	cz = d
	br = d
	aq = d
q:
	eU = m.G1
	if eU == 2 {
		goto r
	}
	u = d
s:
	e1 = m.G1
	if e1 == 0 {
		goto t
	}
	W = cw
	aO = cx
	X = cy
	ar = cz
u:
	ff = m.G1
	if ff == 0 {
		goto v
	}
	aT = W
	aU = aO
	D = br
w:
	fq = m.G1
	cV = 0
	if base.B2i32(fq == cV)|base.B2i32(u == cV) != 0 {
		goto x
	}
	cW = aT
y:
	ft = m.G1
	if ft == 0 {
		goto z
	}
	cY = h
	cZ = cW
	c0 = ar
A:
	I = cY
	y = cZ
	c1 = aU
	bJ = X
	Y = c0
	bK = aq
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = m.G1
	if fv == 0 {
		goto C
	}
	aV = c1
D:
	fx = m.G1
	if fx == 0 {
		goto E
	}
	aW = aV
	aX = bJ
	E = bK
F:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(u == 1) != 0 {
		goto G
	}
H:
	fC = m.G1
	if fC == 0 {
		goto I
	}
	av = aW
	aY = aX
J:
	fD = m.G1
	if fD == 0 {
		goto K
	}
	bM = aY
L:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(u == 2) != 0 {
		goto M
	}
N:
	bN = bM
i:
	fG = m.G1
	if fG == 0 {
		goto O
	}
	aZ = av
	bP = bN
P:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(u == 3) != 0 {
		goto Q
	}
R:
	aw = aZ
	ax = bP
	ay = E
e:
	fK = m.G1
	if fK == 0 {
		goto S
	}
	c8 = I
	c9 = y
	da = Y
T:
	fL = m.G1
	if fL == 0 {
		cu = c
		goto j
	}
	a0 = c8
	az = c9
	aA = aw
	aB = ax
	aa = da
	aC = D
	aD = ay
U:
	fM = m.G1
	if fM == 0 {
		goto V
	}
	a1 = a0
W:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(u == 4) != 0 {
		goto X
	}
	ch = c
	ek = a1
	el = az
	em = aA
	en = aB
	eo = aa
	ep = u
	eq = aC
	er = aD
Y:
	hf = m.G1
	if hf == 0 {
		goto Z
	}
	bl = ch
	ci = ek
	es = el
	cj = em
	ck = en
	cl = eo
	cm = ep
	cn = eq
	co = er
aa:
	hg = m.G1
	if hg == 0 {
		goto ab
	}
	bm = ci
	bn = es
ac:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(cm == 5) != 0 {
		goto ad
	}
ae:
	bq = bl
	ey = bm
	ez = bn
	eA = cj
	eB = ck
	eC = cl
	eD = cm
	eE = cn
	eF = co
af:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(eD == 6) != 0 {
		goto ag
	}
ah:
	cu = bq
j:
	hS = m.G1
	if hS == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 32
	eL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(C)))
	eN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+24))
	eS = *(*int32)(unsafe.Add(a, uint32(C)+28))
	eT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = eM
	h = eT
	cw = eN
	cx = eO
	cy = eP
	cz = eQ
	br = eR
	aq = eS
	goto q
b:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = V
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(H))) = N
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = U
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 32
	m.StepsLeft = b
	return 0
r:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	u = e0
	goto s
t:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = e2 & 16777216
	if cA != 0 {
		goto aj
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 & -16777217
ak:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&31 != 26 {
		goto d
	}
	if bt&127002 == 53274 {
		goto d
	}
	if bt&131072 != 0 {
		goto al
	}
	cB = 1610612736
am:
	bu = cB
an:
	cC = 66584576
	if bu&cC != cC {
		goto ao
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(e9+16))))
	cD = fa
ap:
	cE = cD - 20
	cF = 39
	if uint32(cE) < uint32(cF) {
		goto aq
	}
	cG = cF
ar:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if bv&32768 == 0 {
		goto as
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cH = fb
at:
	if uint32(int32(uint32(cG)>>3)) < uint32(cH) {
		goto au
	}
	bw = bv
av:
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = 32768
	W = bw
	aO = bw & cI
	X = cA
	ar = fe & cI
	goto u
aj:
	e3 = m.G0
	bs = e3 - 16
	m.G0 = bs
	e4 = *(*int32)(unsafe.Add(a, _consts[68]))
	if e4 == 0 {
		goto aw
	}
ax:
	m.G0 = bs + 16
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e6 | 16777216
	goto ak
aw:
	e5 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = e5
	goto ax
d:
	e8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bu = e8
	goto an
al:
	cB = 1879048193
	goto am
ao:
	cD = int32(uint32(bu)>>17)&508 + 12
	goto ap
aq:
	cG = cE
	goto ar
as:
	cH = int32(uint32(bv)>>16) & 15
	goto at
au:
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fc | 32768
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = fd
	goto av
v:
	if aO != 0 {
		a0 = h
		az = W
		aA = aO
		aB = X
		aa = ar
		aC = br
		aD = aq
		goto U
	}
	bx = c + 16
	if ar == 0 {
		goto ay
	}
	if X != 0 {
		goto az
	}
	cU = 17959920
aA:
	aT = int32(uint32(W)>>16) & 15
	aU = cU
	D = bx
	goto w
ay:
	cJ = 15
	cK = int32(uint32(W)>>20) & cJ
	aP = int32(uint32(W)>>16) & cJ
	if cK != aP {
		goto aB
	}
	cT = h + 16
	fn = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = fn
	if aP == 0 {
		bH = cK
		goto k
	}
	aS = aP << 3
	if aS == 0 {
		bH = aS
		goto k
	}
	eG = 20
	base.MemoryCopy(m, c+eG, h+eG, aS)
	bH = aS
k:
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = fo&-15728641 | aP<<20
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	fp = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fp&983040 | bI&-983041
	bq = c
	ey = h
	ez = bI
	eA = bH
	eB = X
	eC = cT
	eD = u
	eE = bx
	eF = aq
	goto af
aB:
	as = 0
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	by = int32(uint32(cL) >> 20)
	cM = by & 15
	if cM == as {
		goto f
	}
	cN = 16
	aQ = h + cN
	bz = c + 20
	bA = c + cN
	if cM != 1 {
		goto aC
	}
	bF = as
	bG = as
aD:
	cP = bG + aQ
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if fk == 0 {
		goto f
	}
	cQ = 3
	h4 = *(*int64)(unsafe.Add(a, uint32(h+20+bG<<(uint(cQ)%32))))
	*(*int64)(unsafe.Add(a, uint32(bz+bF<<(uint(cQ)%32)))) = h4
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(bF+bA))) = uint8(fl)
f:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = 16
	cS = int32(uint32(cL)>>(uint(cR)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(c))) = fm&-16711681 | cS<<20 | cS<<(uint(cR)%32)
	m.StepsLeft = b
	return c
aC:
	at = as
	aR = 0
	bB = as
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = bB + aQ
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if fg != 0 {
		goto aF
	}
	au = at
aG:
	cO = bC + 1
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if fi != 0 {
		goto aH
	}
	bD = au
aI:
	bE = bB + 2
	if by&14 != bE {
		at = bD
		aR = aR + 16
		bB = bE
		goto aE
	}
	if by&1 == 0 {
		goto f
	}
	bF = bD
	bG = bE
	goto aD
aF:
	h2 = *(*int64)(unsafe.Add(a, uint32(aR+aQ+4)))
	*(*int64)(unsafe.Add(a, uint32(bz+at<<3))) = h2
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*uint8)(unsafe.Add(a, uint32(at+bA))) = uint8(fh)
	au = at + 1
	goto aG
aH:
	h3 = *(*int64)(unsafe.Add(a, uint32(aR+aQ+12)))
	*(*int64)(unsafe.Add(a, uint32(bz+au<<3))) = h3
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	*(*uint8)(unsafe.Add(a, uint32(au+bA))) = uint8(fj)
	bD = au + 1
	goto aI
az:
	cU = 17959808
	goto aA
x:
	m.StepsLeft = b - 1
	fr = Fn7340(m, D, aU, aT)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		N = c
		O = h
		P = aT
		Q = aU
		R = X
		S = ar
		T = D
		U = aq
		V = 0
		goto b
	}
	cW = fr
	goto y
z:
	fu = *(*int32)(unsafe.Add(a, uint32(h)))
	cX = int32(uint32(fu)>>20) & 15
	if cX == 0 {
		cu = c
		goto j
	}
	cY = h + 16
	cZ = h + 24
	c0 = cX
	goto A
C:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aV = base.B2i32(fw == 0)
	goto D
E:
	if aV != 0 {
		aw = aV
		ax = bJ
		ay = bK
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(y)))
	c2 = y - 4
	fz = *(*int32)(unsafe.Add(a, uint32(c2)))
	aW = c2
	aX = fz
	E = fy
	goto F
G:
	m.StepsLeft = b - 1
	Fn7361(m, D, aX, E)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	fB = m.G1
	if fB == c3 {
		N = c
		O = I
		P = y
		Q = aW
		R = aX
		S = Y
		T = D
		U = E
		V = c3
		goto b
	}
	goto H
I:
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	av = c4
	aY = base.B2i32(c4 == 0)
	goto J
K:
	if aY != 0 {
		bN = aY
		goto i
	}
	bL = av & 3
	if bL != 0 {
		bN = bL
		goto i
	}
	bM = bL
	goto L
M:
	m.StepsLeft = b - 1
	Fn4361(m, c, av)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		N = c
		O = I
		P = y
		Q = av
		R = bM
		S = Y
		T = D
		U = E
		V = 2
		goto b
	}
	goto N
O:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	fH = base.B2i32(Z == 0)
	if Z == 0 {
		aw = Z
		ax = fH
		ay = E
		goto e
	}
	bO = Z & 3
	if bO != 0 {
		aw = Z
		ax = bO
		ay = E
		goto e
	}
	aZ = Z
	bP = bO
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4361(m, c, aZ)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		N = c
		O = I
		P = y
		Q = aZ
		R = bP
		S = Y
		T = D
		U = E
		V = 3
		goto b
	}
	goto R
S:
	c5 = 1
	c6 = I + c5
	c7 = y + 8
	bQ = Y - c5
	if bQ != 0 {
		I = c6
		y = c7
		c1 = aw
		bJ = ax
		Y = bQ
		bK = ay
		goto B
	}
	c8 = c6
	c9 = c7
	da = bQ
	goto T
V:
	if aa != 0 {
		bl = c
		ci = a0
		es = az
		cj = aA
		ck = aB
		cl = aa
		cm = u
		cn = aC
		co = aD
		goto aa
	}
	a1 = a0 + 16
	goto W
X:
	fO = m.G1
	if fO == 2 {
		goto aJ
	}
	db = d
	dc = d
	dd = d
	de = d
	df = d
	v = a1
	dg = d
	dh = d
	di = d
	dj = d
	dk = d
	dl = d
	dm = d
	dn = d
	do = d
	dp = d
	dq = d
	bR = c
	bS = 2537
aK:
	gc = m.G1
	if gc == 2 {
		goto aL
	}
	a2 = d
aM:
	gj = m.G1
	if gj == 0 {
		goto aN
	}
	bT = db
	dv = dc
	dw = df
	aE = dj
	bU = dn
aO:
	gk = m.G1
	if gk == 0 {
		goto aP
	}
	dy = dg
	ab = dh
	ac = di
aQ:
	dz = bT
	ad = dv
	dA = dd
	aF = de
	bV = dw
	F = dy
	dB = dk
	aG = dl
	a3 = dm
	aH = do
	aI = dp
	aJ = dq
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm == 0 {
		goto aS
	}
	bW = dz
	aK = dA
	ae = dB
aT:
	gn = m.G1
	if gn == 0 {
		goto aU
	}
	a4 = bW
	a5 = aK
	J = bV
aV:
	gs = m.G1
	dE = 0
	if base.B2i32(gs == dE)|base.B2i32(a2 == dE) != 0 {
		goto aW
	}
	aL = a3
aX:
	gv = m.G1
	if gv == 0 {
		goto aY
	}
	bX = a4
	bY = a5
aZ:
	gw = m.G1
	if gw|bX == 0 {
		goto a0
	}
	dH = bX
a1:
	w = dH
	z = ad
	p = bY
	q = aF
	A = F
	x = aG
	r = aH
	s = aI
	t = aJ
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = m.G1
	if gy == 0 {
		goto a2
	}
	a6 = z
	e = A
a3:
	gB = m.G1
	if gB == 0 {
		goto a4
	}
	dL = w
	dM = a6
	dN = p
	i = x
	l = r
	j = s
	k = t
a5:
	dO = dL
	n = dM
	o = dN
	dP = q
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto a7
	}
	b1 = dO
	a7 = dP
a8:
	gF = m.G1
	if gF == 0 {
		goto a9
	}
	a9 = b1
	ba = a7
ba:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(a2 == 1) != 0 {
		goto bb
	}
	aM = a9
bc:
	gN = m.G1
	if gN == 0 {
		goto bd
	}
	dY = aM
	dZ = ba
be:
	aN = dY
	d0 = dZ
bf:
	gQ = m.G1
	if gQ == 0 {
		goto bg
	}
	d4 = aN
	d5 = n
	b2 = o
	b3 = d0
bh:
	gR = m.G1
	if gR == 0 {
		goto bi
	}
	bd = d4
	G = d5
	af = b2
	K = b3
l:
	gS = m.G1
	if gS == 0 {
		goto bj
	}
	d6 = bd
	b4 = G
	be = af
	bf = K
	bg = i
	bh = l
	bi = j
	bj = k
bk:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(a2 == 2) != 0 {
		goto bl
	}
	ag = b4
bm:
	gX = m.G1
	if gX == 0 {
		goto bn
	}
bo:
	gZ = m.G1
	if gZ != 0 {
		goto bp
	}
	d7 = ag - 2
bq:
	ah = d7
	ai = be
	aj = bf
	ak = e
	al = bg
	am = bh
	an = bi
	ao = bj
c:
	g0 = m.G1
	if g0 == 0 {
		goto br
	}
	d8 = J
bs:
	d9 = ah
	ea = ai
	eb = aj
	bk = d8
	ec = ak
	ed = al
	ee = aL
	ef = am
	eg = an
	eh = ao
bt:
	g2 = m.G1
	if g2 == 0 {
		goto bu
	}
g:
	ei = 0
	g4 = m.G1
	if g4 == ei {
		ej = ei
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	he = m.G1
	if he == 1 {
		N = c
		O = a1
		P = az
		Q = aA
		R = aB
		S = aa
		T = aC
		U = aD
		V = 4
		goto b
	}
	ch = c
	ek = ej
	el = az
	em = aA
	en = aB
	eo = aa
	ep = u
	eq = aC
	er = aD
	goto Y
aJ:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 76
	fS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	fU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	db = gb
	dc = fU
	dd = fV
	de = fW
	df = fX
	v = fT
	dg = fY
	dh = fZ
	di = f0
	dj = f1
	dk = f2
	dl = f3
	dm = f5
	dn = f4
	do = f6
	dp = f7
	dq = f8
	bR = ga
	bS = f9
	goto aK
h:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = cg
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b9
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ca
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = cb
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = cc
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cd
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ce
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = cf
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 76
	ej = 0
	goto m
aL:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	a2 = gi
	goto aM
aN:
	dr = v + 4
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = v + 16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bT = base.B2i32(uint32(du) <= uint32(ds))
	dv = ds
	dw = du
	aE = dt
	bU = dr
	goto aO
aP:
	if bT != 0 {
		goto g
	}
	dx = v + 20
	gl = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = gl
	ab = v + 3
	ac = dx
	goto aQ
aS:
	dC = F + ad*12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bW = base.B2i32(dD == -1)
	aK = dC
	ae = dD
	goto aT
aU:
	if bW != 0 {
		d9 = ad
		ea = aK
		eb = aF
		bk = bV
		ec = F
		ed = aG
		ee = a3
		ef = aH
		eg = aI
		eh = aJ
		goto bt
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	gq = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a4 = gr
	a5 = gq
	J = gp
	goto aV
aW:
	m.StepsLeft = b - 1
	gt = m.T0[bS].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, a5, ae, bR)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		b6 = a4
		b7 = ad
		b8 = a5
		b9 = aF
		ca = F
		cb = aG
		cc = a3
		cd = aH
		ce = aI
		cf = aJ
		cg = 0
		goto h
	}
	aL = gt
	goto aX
aY:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bX = base.B2i32(dF != a4)
	bY = dF
	goto aZ
a0:
	dG = *(*int32)(unsafe.Add(a, uint32(ac)))
	gx = base.B2i32(F == dG)
	if F == dG {
		ah = ad
		ai = bY
		aj = aF
		ak = F
		al = aG
		am = aH
		an = aI
		ao = aJ
		goto c
	}
	dH = gx
	goto a1
a2:
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	a6 = base.B2i32(4 < uint32(gA))
	e = gz
	goto a3
a4:
	if a6 != 0 {
		d6 = w
		b4 = a6
		be = p
		bf = q
		bg = x
		bh = r
		bi = s
		bj = t
		goto bk
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if !(uint32(b0) <= uint32(bZ)) {
		dI = 12
		dJ = v + dI
		gC = *(*int32)(unsafe.Add(a, uint32(dJ)))
		dK = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
		dL = dK
		dM = bZ
		dN = e + bZ*dI
		i = b0
		l = dJ
		j = gC
		k = dK
		goto a5
	}
	ah = -1
	ai = p
	aj = q
	ak = e
	al = b0
	am = r
	an = s
	ao = t
	goto c
a7:
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	b1 = 0
	a7 = base.B2i32(ae != gE)
	goto a8
a9:
	if a7 != 0 {
		aN = b1
		d0 = a7
		goto bf
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	a8 = base.B2i32(J != dQ)
	if a8 != 0 {
		gI = *(*int32)(unsafe.Add(a, uint32(v+8)))
		gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
		a9 = dQ
		ba = gJ
		goto ba
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	gG = base.B2i32(e != dR)
	if e != dR {
		w = gG
		z = n
		p = o
		q = a8
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	gH = base.B2i32(n == -2)
	if n == -2 {
		w = gH
		z = n
		p = o
		q = a8
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	ah = n
	ai = o
	aj = a8
	ak = e
	al = i
	am = l
	an = j
	ao = k
	goto c
bb:
	m.StepsLeft = b - 1
	gL = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, J, a9)
	a = m.M
	b = m.StepsLeft
	dS = 1
	gM = m.G1
	if gM == dS {
		b6 = a9
		b7 = n
		b8 = o
		b9 = ba
		ca = e
		cb = i
		cc = aL
		cd = l
		ce = j
		cf = k
		cg = dS
		goto h
	}
	aM = gL
	goto bc
bd:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	gO = base.B2i32(k != dT)
	if k != dT {
		w = aM
		z = n
		p = o
		q = gO
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aE)))
	gP = base.B2i32(i != dU)
	if i != dU {
		w = aM
		z = n
		p = o
		q = gP
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	dV = base.B2i32(aM == 0)
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	dX = base.B2i32(j != dW)
	if j != dW {
		w = dV
		z = n
		p = o
		q = dX
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	dY = dV
	dZ = dX
	goto be
bg:
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	bb = base.B2i32(e != d1)
	if e != d1 {
		bd = aN
		G = n
		af = o
		K = bb
		goto l
	}
	if aN != 0 {
		bd = aN
		G = n
		af = o
		K = bb
		goto l
	}
	d2 = o + 12
	bc = n + 1
	d3 = base.B2i32(i != bc)
	if i != bc {
		dO = d3
		n = bc
		o = d2
		dP = bb
		goto a6
	}
	d4 = d3
	d5 = bc
	b2 = d2
	b3 = bb
	goto bh
bi:
	ah = -1
	ai = b2
	aj = b3
	ak = e
	al = i
	am = l
	an = j
	ao = k
	goto c
bj:
	if K != 0 {
		w = bd
		z = G
		p = af
		q = K
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	gT = base.B2i32(G == -2)
	if G == -2 {
		w = gT
		z = G
		p = af
		q = K
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	ah = G
	ai = af
	aj = K
	ak = e
	al = i
	am = l
	an = j
	ao = k
	goto c
bl:
	m.StepsLeft = b - 1
	gV = Fn7355(m, v, ae, J)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		b6 = d6
		b7 = b4
		b8 = be
		b9 = bf
		ca = e
		cb = bg
		cc = aL
		cd = bh
		ce = bi
		cf = bj
		cg = 2
		goto h
	}
	ag = gV
	goto bm
bn:
	gY = base.B2i32(ag == -2)
	if ag == -2 {
		w = gY
		z = ag
		p = be
		q = bf
		A = e
		x = bg
		r = bh
		s = bi
		t = bj
		goto a
	}
	goto bo
bp:
	d7 = ag
	goto bq
br:
	if aL == 1 {
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	d8 = g1
	goto bs
bu:
	b5 = d9 + 1
	g3 = base.B2i32(uint32(b5) < uint32(bk))
	if uint32(b5) < uint32(bk) {
		dz = g3
		ad = b5
		dA = ea
		aF = eb
		bV = bk
		F = ec
		dB = ae
		aG = ed
		a3 = ee
		aH = ef
		aI = eg
		aJ = eh
		goto aR
	}
	goto g
Z:
	m.StepsLeft = b
	return ch
ab:
	et = 16
	bm = ci + et
	bn = bl + et
	goto ac
ad:
	cp = 0
	hi = m.G1
	if hi == 2 {
		goto bv
	}
	B = bn
	L = bm
	eu = cp
	ev = cp
bw:
	hr = m.G1
	if hr == 2 {
		goto bx
	}
	ew = cp
by:
	hy = m.G1
	if hy == 0 {
		goto bz
	}
	cs = eu
	ap = ev
bA:
	hA = m.G1
	ex = 0
	if base.B2i32(hA == ex)|base.B2i32(ew == ex) != 0 {
		goto bB
	}
	ct = cs
bC:
	hD = m.G1
	if hD == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hP = m.G1
	if hP == 1 {
		N = bl
		O = bm
		P = bn
		Q = cj
		R = ck
		S = cl
		T = cn
		U = co
		V = 5
		goto b
	}
	goto ae
bv:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(bo)))
	ho = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	B = hn
	L = ho
	eu = hq
	ev = hp
	goto bw
bE:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = 0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = B
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cs
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 16
	goto n
bx:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	ew = hx
	goto by
bz:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 5 <= uint32(cq) {
		goto bF
	}
	cr = 0
bG:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cv
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(B))) = cv
	cs = cr
	ap = int32(int64(cr) + int64(int32(12)<<(uint(cq)%32)))
	goto bA
bF:
	hz = *(*int32)(unsafe.Add(a, uint32(cq<<3)+uint32(_consts[69])))
	cr = hz << 2
	goto bG
bB:
	m.StepsLeft = b - 1
	hB = Fn4485(m, ap)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto bE
	}
	ct = hB
	goto bC
bD:
	hE = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = hE
	h5 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(B))) = h6
	*(*int32)(unsafe.Add(a, uint32(B+20))) = ct
	if ap == 0 {
		goto o
	}
	if ap == 0 {
		goto o
	}
	hF = *(*int32)(unsafe.Add(a, uint32(L+20)))
	base.MemoryCopy(m, ct, hF, ap)
o:
	goto n
ag:
	m.StepsLeft = b - 1
	Fn4437(m, bq)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		N = bq
		O = ey
		P = ez
		Q = eA
		R = eB
		S = eC
		T = eE
		U = eF
		V = 6
		goto b
	}
	goto ah
ai:
	m.StepsLeft = b
	return cu
}
func Fn5814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, fK, fL, fM, fN, fO, F, fP, fQ, fR, fS, fT, fU, fV, fW, aH int32
	var aI, aJ, c, c2, c3, G, aK, fX, fY, fZ, f0, f1, f2, f3, d, f4 int32
	var f5, c4, ak, e, f6, U, f7, c5, f8, a6, aL, f9, c6, bM, ga, gb int32
	var gc, gd, ge, al, gf, gg, gh, gi, gj, gk, bN, a7, a8, a9, c7, c8 int32
	var gl, gm, gn, gp, gq, gr, gs, bO, gt, gu, bP, c9, gv, gw, gx, ba int32
	var bb, bQ, gy, da, db, gz, gA, X, gB, gC, dc, bc, bd, bR, gD, dd int32
	var de, df, gE, dg, dh, di, dj, gF, dk, gG, gH, dl, dm, dn, do, gI int32
	var gJ, gK, gL, gM, gN, am, gO, gP, gQ, dp, gR, H, gS, gT, dq, bS int32
	var gU, dr, gV, gW, bT, bU, ds, gX, bV, bW, dt, gY, du, dv, dw, bX int32
	var bY, dx, dy, dz, be, bZ, b0, b1, b2, gZ, dA, g0, g1, g2, g3, g4 int32
	var dB, g5, g6, bf, dC, g7, g8, g9, ha, hb, hc, hd, dD, he, hf, bg int32
	var hg, dE, b3, hh, hi, an, hj, dF, hk, dG, hl, hm, hn, ho, hp, hq int32
	var dH, hr, hs, ht, dI, hu, b4, hv, I, x, u, dJ, Y, hw, b5, hx int32
	var dK, hy, dL, hz, hA, dM, dN, dO, b6, ad, hB, dP, hC, hD, hE, hF int32
	var hG, b7, hH, hI, y, dQ, hJ, hK, hL, hM, hN, hO, hP, ao, hQ, b8 int32
	var hR, hS, dR, dS, b9, hT, dT, hU, hV, dU, hW, hX, ap, hY, hZ, dV int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, dW, h9, ia, dX, ib, aM, aN int32
	var ic, id, ie, ig, ih, ii, ca, ij, ik, il, im, in, dY, io, ip, iq int32
	var ir, is, cb, it, iu, z, dZ, iv, iw, ix, iy, iz, iA, iB, aq, iC int32
	var cc, iD, iE, d0, d1, cd, iF, d2, iG, iH, d3, iI, iJ, ar, iK, iL int32
	var d4, iM, iN, iO, iP, iQ, iR, iS, iT, iU, d5, iV, iW, d6, iX, aO int32
	var aP, iY, iZ, i0, i1, i2, i3, ce, i4, i5, i6, i7, i8, i9, d7, ja int32
	var jb, jc, jd, je, cf, jf, jg, A, d8, jh, ji, jj, jk, jl, jm, jn int32
	var as, jo, cg, jp, jq, d9, ea, ch, jr, eb, js, jt, ec, ju, jv, at int32
	var jw, jx, ed, jy, jz, jA, jB, jC, jD, jE, jF, jG, ee, jH, jI, ef int32
	var jJ, aQ, aR, jK, jL, jM, jN, jO, jP, ci, jQ, jR, jS, jT, jU, cj int32
	var jV, eg, eh, ei, bh, aS, ej, ek, el, jW, bi, aT, bj, jX, ck, jY int32
	var jZ, j0, j1, j2, au, j3, j4, j5, j6, j7, j8, cl, bk, bl, bm, em int32
	var en, j9, ka, kb, kc, kd, ke, kf, cm, kg, kh, cn, eo, ki, kj, kk int32
	var bn, bo, co, kl, ep, eq, km, kn, Z, ko, kp, er, bp, bq, cp, kq int32
	var es, et, eu, kr, ev, ew, ex, ey, ks, ez, kt, ku, eA, eB, eC, eD int32
	var kv, kw, kx, ky, kz, kA, av, kB, kC, kD, eE, kE, J, kF, kG, eF int32
	var cq, kH, kI, kJ, eG, cr, cs, ct, kK, eH, eI, eJ, cu, kL, eK, kM int32
	var kN, kO, kP, kQ, eL, kR, cv, kS, kT, kU, kV, kW, kX, kY, cw, kZ int32
	var eM, k0, k1, br, k2, k3, eN, k4, eO, k5, eP, eQ, k6, k7, k8, k9 int32
	var la, lb, eR, lc, ld, le, eS, lf, cx, lg, aa, ab, w, bs, lh, ae int32
	var af, li, eT, lj, lk, bt, ll, eU, lm, ln, cy, lo, aU, lp, eV, lq int32
	var bu, aV, lr, cz, ls, lt, lu, lv, lw, aw, lx, ly, lz, lA, lB, lC int32
	var cA, bv, bw, bx, eW, eX, lD, lE, lF, lG, lH, lI, lJ, cB, lK, lL int32
	var cC, eY, lM, lN, lO, by, bz, cD, lP, eZ, e0, lQ, lR, ac, lS, lT int32
	var e1, bA, bB, cE, lU, e2, e3, e4, lV, e5, e6, e7, e8, lW, e9, lX int32
	var lY, fa, fb, fc, fd, lZ, l4, l5, l6, l7, l8, ax, l9, ma, mb, fe int32
	var mc, K, md, me, ff, cF, mf, mg, mh, fg, fh, fi, mi, fj, O, P int32
	var bC, R, mj, bD, mk, fk, ml, mm, cG, mn, fl, bE, cH, mo, fm, mp int32
	var mq, bF, mr, ag, ms, fn, mt, mu, V, mv, ay, mw, bG, mx, fo, my int32
	var mz, cI, mA, aW, mB, fp, mC, mD, cJ, mE, bH, mF, fq, mG, mH, cK int32
	var mI, fr, fs, mJ, mK, ft, mL, mM, fu, f, mN, g, h, i, j, k int32
	var l, n, o, mO, mP, mQ, mR, mS, mT, L, mU, mV, mW int32
	var bI, mX, mY, mZ, m0, S, T, Q, W, m1, ah, m2, m3, cL, cM, m4 float64
	var cN, cO, fv, m5, aX, az, v, m6, ai, m7, m8, cP, cQ, m9, cR, cS float64
	var fw, na, aY, aA, t, bJ, nb, aj, nc, nd, cT, cU, ne, cV, cW, fx float64
	var nf, aZ, aB, N, fy, fz, fA, fB, cX, a0, fC, a1, cY, a2, fD, fE float64
	var fF, bK, cZ, a3, fG, fH, aC, aD, a4, aE, fI, fJ, a5, bL, aF, c0 float64
	var ng, c1, B, C, D, E, p, q, r, s float64
	aG = 0
	bI = float64(0)
	fK = m.G1
	if fK == 2 {
		goto A
	}
	aH = l0
	aI = l1
	aJ = l2
	c = l3
	c2 = aG
	c3 = aG
	G = aG
	aK = aG
	S = bI
	T = bI
	Q = bI
	W = bI
B:
	fX = m.G1
	if fX == 2 {
		goto C
	}
	d = aG
D:
	f4 = m.G1
	if f4 == 0 {
		goto E
	}
	ak = c2
	e = c3
F:
	f6 = m.G1
	if f6 == 0 {
		goto G
	}
	U = aJ
H:
	f7 = m.G1
	if f7 == 0 {
		goto I
	}
	a6 = aH
	aL = aI
J:
	f9 = m.G1
	c6 = 0
	if base.B2i32(f9 == c6)|base.B2i32(d == c6) != 0 {
		goto K
	}
	H = ak
L:
	gS = m.G1
	if gS == 0 {
		goto M
	}
	bS = a6
N:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(d == 1) != 0 {
		goto O
	}
P:
	gW = m.G1
	if gW == 0 {
		f = H
		goto b
	}
	bT = bS
	bU = aL
	ds = H
Q:
	gX = m.G1
	if gX == 0 {
		goto R
	}
	be = bT
	bZ = bU
	b0 = U
	b1 = ds
	b2 = aK
S:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
	b4 = b1
U:
	hv = m.G1
	if hv == 0 {
		f = b4
		goto b
	}
	I = be
	x = bZ
	u = b0
	dJ = b4
	Y = b2
V:
	hw = m.G1
	if hw != 0 {
		goto W
	}
	b5 = base.B2i32(I == 0)
X:
	hx = m.G1
	if hx == 0 {
		goto Y
	}
	ad = b5
Z:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(d == 3) != 0 {
		goto aa
	}
	v = W
ab:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(d == 4) != 0 {
		goto ac
	}
	t = T
ad:
	i8 = m.G1
	if i8 != 0 {
		goto ae
	}
	bJ = math.Float64frombits(uint64(0x7ff0000000000000))
af:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(d == 5) != 0 {
		goto ag
	}
	N = Q
ah:
	jU = m.G1
	if jU != 0 {
		goto ai
	}
	cj = base.F64_eq(N, float64(0))
aj:
	jV = m.G1
	if jV == 0 {
		goto ak
	}
	bi = cj
	aT = x
	bj = u
	a5 = bJ
	bL = N
al:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(d == 6) != 0 {
		goto am
	}
	J = ad
an:
	kF = m.G1
	if kF == 0 {
		goto ao
	}
	cq = bi
ap:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
ar:
	kJ = m.G1
	if kJ == 0 {
		f = J
		goto b
	}
	eG = cq
	cr = aT
	cs = bj
	ct = J
	aF = a5
	c0 = bL
as:
	kK = m.G1
	if kK == 0 {
		goto at
	}
	cu = eG
au:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(d == 8) != 0 {
		goto av
	}
	cx = ct
aw:
	lg = m.G1
	if lg == 0 {
		f = cx
		goto b
	}
	aa = cu
	ab = cr
	w = cs
	bs = cx
	B = aF
	C = t
	D = c0
	E = v
j:
	lh = m.G1
	if lh == 0 {
		goto ax
	}
	ae = bs
	af = Y
ay:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(d == 9) != 0 {
		goto az
	}
	bt = G
aA:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
	cy = bt
aC:
	lo = m.G1
	if lo != 0 {
		goto aD
	}
	aU = cy + 1
aE:
	lp = m.G1
	if lp == 0 {
		goto aF
	}
	bu = aa
	aV = ab
aG:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(d == 11) != 0 {
		goto aH
	}
	K = ae
aI:
	md = m.G1
	if md == 0 {
		goto aJ
	}
	cF = bu
aK:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(d == 12) != 0 {
		goto aL
	}
aM:
	mh = m.G1
	if mh == 0 {
		f = K
		goto b
	}
	fg = cF
	fh = aV
	fi = K
aN:
	mi = m.G1
	if mi != 0 {
		goto aO
	}
	fj = 60
aP:
	O = fg
	P = fh
	bC = fi
	R = fj
aQ:
	mj = m.G1
	if mj == 0 {
		goto aR
	}
	bD = aU
aS:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(d == 13) != 0 {
		goto aT
	}
	cG = bD
aU:
	mn = m.G1
	if mn == 0 {
		goto aV
	}
	bE = bC
	cH = cG
aW:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(d == 14) != 0 {
		goto aX
	}
	bF = bE
aY:
	mr = m.G1
	if mr == 0 {
		goto aZ
	}
	ag = cH
a0:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(d == 15) != 0 {
		goto a1
	}
	V = bF
a2:
	mv = m.G1
	if mv != 0 {
		goto a3
	}
	ay = base.B2i32(c == 0)
a4:
	mw = m.G1
	if mw == 0 {
		goto a5
	}
	bG = w
a6:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(d == 16) != 0 {
		goto a7
	}
	cI = bG
a8:
	mA = m.G1
	if mA == 0 {
		goto a9
	}
	aW = cI
ba:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d == 17) != 0 {
		goto bb
	}
	cJ = O
bc:
	mE = m.G1
	if mE == 0 {
		goto bd
	}
	bH = cJ
be:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(d == 18) != 0 {
		goto bf
	}
	cK = bH
bg:
	mI = m.G1
	if mI|cK&-3 == 0 {
		f = V
		goto b
	}
	fr = cK
	fs = aW
bh:
	mJ = m.G1
	if mJ == 0 {
		goto bi
	}
bj:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(d == 19) != 0 {
		goto bk
	}
	fu = V
bl:
	f = fu
b:
	mN = m.G1
	if mN == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + -64
	fO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(F)))
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	mX = *(*float64)(unsafe.Add(a, uint32(F)+20))
	fT = *(*int32)(unsafe.Add(a, uint32(F)+28))
	fU = *(*int32)(unsafe.Add(a, uint32(F)+32))
	mY = *(*float64)(unsafe.Add(a, uint32(F)+36))
	mZ = *(*float64)(unsafe.Add(a, uint32(F)+44))
	m0 = *(*float64)(unsafe.Add(a, uint32(F)+52))
	fV = *(*int32)(unsafe.Add(a, uint32(F)+60))
	fW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aH = fP
	aI = fW
	aJ = fQ
	c = fR
	c2 = fS
	c3 = fT
	G = fU
	aK = fV
	S = mX
	T = mY
	Q = mZ
	W = m0
	goto B
a:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = o
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(L)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(L)+36)) = q
	*(*float64)(unsafe.Add(a, uint32(L)+44)) = r
	*(*float64)(unsafe.Add(a, uint32(L)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = n
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - -64
	m.StepsLeft = b
	return 0
C:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	d = f3
	goto D
E:
	f5 = m.G0
	c4 = f5 - 112
	m.G0 = c4
	ak = base.B2i32(aH&aI&aJ&1 == 0)
	e = c4
	goto F
G:
	if ak != 0 {
		I = aH
		x = aI
		u = aJ
		dJ = ak
		Y = aK
		goto V
	}
	U = aJ >> 1
	goto H
I:
	if U != 0 {
		bT = aH
		bU = aI
		ds = ak
		goto Q
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = c5
	f8 = *(*int32)(unsafe.Add(a, _consts[49]))
	a6 = c5
	aL = f8
	goto J
K:
	bM = 0
	ga = m.G1
	if ga == 2 {
		goto bn
	}
	bN = a6
	a7 = aL
	a8 = 4
	a9 = 20
	c7 = bM
	c8 = bM
bo:
	gl = m.G1
	if gl == 2 {
		goto bp
	}
	bO = bM
bq:
	gt = m.G1
	if gt == 0 {
		goto br
	}
	ba = bN
	bb = c7
	bQ = c8
bs:
	gy = m.G1
	da = 0
	if base.B2i32(gy == da)|base.B2i32(bO == da) != 0 {
		goto bt
	}
	X = ba
bu:
	gB = m.G1
	gC = m.G1
	if gC != 0 {
		goto bv
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if X&3 != 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	if bc&31 != 26 {
		goto k
	}
	if bc&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bc & -131078
	de = bc
	df = dc
bw:
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	dg = de
	dh = df
	di = base.B2i32(gE&64 == 0)
bx:
	if di != 0 {
		goto by
	}
	dj = 1
bz:
	if dj != 0 {
		goto bA
	}
bB:
	gH = m.G1
	if gH == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gR = m.G1
	if gR == 1 {
		g = a6
		h = aL
		i = U
		j = c
		k = ak
		l = G
		n = aK
		p = S
		q = T
		r = Q
		s = W
		o = 0
		goto a
	}
	H = dp
	goto L
bn:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 24
	ge = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(al)))
	gg = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(al)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(al)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bN = gf
	a7 = gk
	a8 = gg
	a9 = gh
	c7 = gi
	c8 = gj
	goto bo
p:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = do
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(am))) = dl
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = bQ
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 24
	dp = 0
	goto o
bp:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	bO = gs
	goto bq
br:
	gu = m.G0
	bP = gu - 16
	m.G0 = bP
	c9 = 12
	gv = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+c9)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+328)))
	ba = gx
	bb = bP
	bQ = bP + c9
	goto bs
bt:
	db = 1
	m.StepsLeft = b - 1
	gz = Fn4354(m, ba, a7, a8, db, a9, bQ)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == db {
		dl = ba
		dm = a8
		dn = a9
		do = 0
		goto p
	}
	X = gz
	goto bu
bv:
	dg = a8
	dh = a9
	di = a7
	goto bx
k:
	bd = int32(uint32(dc-12) >> 2)
	bR = 127
	gD = base.B2i32(uint32(bd) < uint32(bR))
	if uint32(bd) < uint32(bR) {
		goto bD
	}
	dd = bR
bE:
	*(*int32)(unsafe.Add(a, uint32(X+8))) = dd<<19 | 1610612736
	de = gD
	df = bd
	goto bw
bD:
	dd = bd
	goto bE
by:
	dj = gB
	goto bz
bA:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bO == 1) != 0 {
		goto bF
	}
bG:
	goto bB
bF:
	m.StepsLeft = b - 1
	Fn4355(m, X)
	a = m.M
	b = m.StepsLeft
	dk = 1
	gG = m.G1
	if gG == dk {
		dl = X
		dm = dg
		dn = dh
		do = dk
		goto p
	}
	goto bG
bC:
	m.G0 = bb + 16
	dp = X
	goto o
M:
	*(*int64)(unsafe.Add(a, uint32(H+12))) = 9218868437227405312
	if H == 0 {
		f = H
		goto b
	}
	if H&3 != 0 {
		f = H
		goto b
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	dq = gT & 8
	if dq != 0 {
		f = H
		goto b
	}
	bS = dq
	goto N
O:
	m.StepsLeft = b - 1
	Fn8322(m, H)
	a = m.M
	b = m.StepsLeft
	dr = 1
	gV = m.G1
	if gV == dr {
		g = bS
		h = aL
		i = U
		j = c
		k = H
		l = G
		n = aK
		p = S
		q = T
		r = Q
		s = W
		o = dr
		goto a
	}
	goto P
R:
	bV = 1
	bW = 0
	dt = bU>>(uint(bV)%32) - bT>>(uint(bV)%32)
	gY = base.B2i32(U < bW)
	if U < bW {
		goto bH
	}
	du = dt
bI:
	dv = 0
	dw = du - base.B2i32(c != dv)
	if dw < dv {
		f = bV
		goto b
	}
	bX = U >> 31
	bY = base.I32_div_u_s(dw, bX^U-bX)
	dx = bY + 1
	dy = base.B2i32(1073741822 < uint32(bY))
	if dy == 0 {
		goto bJ
	}
	be = dx
	bZ = dy
	b0 = bY
	b1 = bX
	b2 = gY
	goto S
bH:
	du = bW - dt
	goto bI
bJ:
	dz = 1
	f = dx<<(uint(dz)%32) | dz
	goto b
T:
	dA = 0
	g0 = m.G1
	if g0 == 2 {
		goto bK
	}
	bf = be
	dC = dA
bL:
	g7 = m.G1
	if g7 == 2 {
		goto bM
	}
	dD = dA
bN:
	he = m.G1
	if he == 0 {
		goto bO
	}
	bg = dC
bP:
	hg = m.G1
	dE = 0
	if base.B2i32(hg == dE)|base.B2i32(dD == dE) != 0 {
		goto bQ
	}
	an = bg
bR:
	hj = m.G1
	if hj == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hu = m.G1
	if hu == 1 {
		g = be
		h = bZ
		i = b0
		j = c
		k = b1
		l = G
		n = b2
		p = S
		q = T
		r = Q
		s = W
		o = 2
		goto a
	}
	b4 = dI
	goto U
bK:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 8
	g4 = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(dB)))
	g6 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bf = g5
	dC = g6
	goto bL
bT:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bf
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = bg
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 8
	dI = 0
	goto q
bM:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	dD = hd
	goto bN
bO:
	hf = *(*int32)(unsafe.Add(a, _consts[5]))
	bg = hf
	goto bP
bQ:
	b3 = 1
	m.StepsLeft = b - 1
	hh = Fn3147(m, bg, b3, b3)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == b3 {
		goto bT
	}
	an = hh
	goto bR
bS:
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if dF&16384 != 0 {
		goto bU
	}
	hk = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = bf
	dG = 1
bV:
	*(*int32)(unsafe.Add(a, uint32(an+12))) = dG
	dI = an
	goto q
bU:
	*(*int32)(unsafe.Add(a, uint32(an))) = dF&-16744449 | 32768
	dG = bf
	goto bV
W:
	b5 = dJ
	goto X
Y:
	if b5 != 0 {
		goto r
	}
	if I&3 != 0 {
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(I)))
	hy = base.B2i32(dK&31 == 4)
	if dK&31 == 4 {
		b6 = hy
		goto s
	}
r:
	if x == 0 {
		goto t
	}
	if x&3 != 0 {
		goto t
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	hz = base.B2i32(dL&31 == 4)
	if dL&31 == 4 {
		b6 = hz
		goto s
	}
t:
	hA = base.B2i32(u == 0)
	if u == 0 {
		aa = I
		ab = x
		w = u
		bs = hA
		B = S
		C = T
		D = Q
		E = W
		goto j
	}
	dM = u & 3
	if dM != 0 {
		aa = I
		ab = x
		w = u
		bs = dM
		B = S
		C = T
		D = Q
		E = W
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	dO = base.B2i32(dN&31 != 4)
	if dN&31 != 4 {
		aa = I
		ab = x
		w = u
		bs = dO
		B = S
		C = T
		D = Q
		E = W
		goto j
	}
	b6 = dO
s:
	ad = b6
	goto Z
aa:
	dP = 0
	hC = m.G1
	if hC == 2 {
		goto bW
	}
	y = I
	dQ = dP
	ah = float64(0)
bX:
	hJ = m.G1
	if hJ == 2 {
		goto bY
	}
	ao = dP
bZ:
	hQ = m.G1
	if hQ != 0 {
		goto b0
	}
	b8 = base.B2i32(y == 0)
b1:
	hR = m.G1
	if hR == 0 {
		goto b2
	}
	b9 = b8
b3:
	hT = m.G1
	dT = 0
	if base.B2i32(hT == dT)|base.B2i32(ao == dT) != 0 {
		goto b4
	}
b5:
	hV = m.G1
	if hV == 0 {
		goto b6
	}
	dU = b9
b7:
	hW = m.G1
	if hW == 0 {
		goto b8
	}
	ap = dU
b9:
	hY = m.G1
	if hY == 0 {
		goto ca
	}
cb:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(ao == 1) != 0 {
		goto cc
	}
	cL = ah
cd:
	h1 = m.G1
	if h1 == 0 {
		goto ce
	}
	cM = cL
cf:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(ao == 2) != 0 {
		goto cg
	}
	cN = cM
ch:
	h4 = m.G1
	if h4 == 0 {
		goto ci
	}
	cO = cN
cj:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(ao == 3) != 0 {
		goto ck
	}
cl:
	h7 = m.G1
	if h7 == 0 {
		goto cm
	}
	fv = cO
cn:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(ao == 4) != 0 {
		goto co
	}
	dX = y
cp:
	ib = m.G1
	if ib == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	im = m.G1
	if im == 1 {
		g = I
		h = x
		i = u
		j = c
		k = ad
		l = G
		n = Y
		p = S
		q = T
		r = Q
		s = W
		o = 3
		goto a
	}
	v = az
	goto ab
bW:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 16
	hG = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(b7)))
	hI = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	m1 = *(*float64)(unsafe.Add(a, uint32(b7)+8))
	y = hH
	dQ = hI
	ah = m1
	goto bX
f:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = aN
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = y
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = aM
	*(*float64)(unsafe.Add(a, uint32(ca)+8)) = aX
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 16
	az = float64(0)
	goto c
bY:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	ao = hP
	goto bZ
b0:
	b8 = dQ
	goto b1
b2:
	if b8 == 0 {
		goto cr
	}
cs:
	dR = 0
	dS = base.B2i32(y&1 == dR)
	if dS == dR {
		goto ct
	}
	b9 = dS
	goto b3
cr:
	hS = base.B2i32(y&3 == 0)
	if y&3 == 0 {
		dU = hS
		goto b7
	}
	goto cs
ct:
	az = base.F64_convert_i32_s(y >> 1)
	goto c
b4:
	m.StepsLeft = b - 1
	Fn3930(m, y, 16798671)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		aM = b9
		aX = ah
		aN = 0
		goto f
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	hX = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = hX&31 - 4
	goto b9
ca:
	switch ap {
	case 0:
		goto cu
	case 1:
		cO = ah
		goto cj
	default:
		fv = ah
		goto cn
	case 6:
	case 11:
		cM = ah
		goto cf
	}
	goto cb
cu:
	m2 = *(*float64)(unsafe.Add(a, uint32(y+12)))
	az = m2
	goto c
cc:
	m.StepsLeft = b - 1
	m3 = Fn3195(m, y)
	a = m.M
	b = m.StepsLeft
	dV = 1
	h0 = m.G1
	if h0 == dV {
		aM = ap
		aX = ah
		aN = dV
		goto f
	}
	cL = m3
	goto cd
ce:
	az = cL
	goto c
cg:
	m.StepsLeft = b - 1
	m4 = Fn6006(m, y)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		aM = ap
		aX = cM
		aN = 2
		goto f
	}
	cN = m4
	goto ch
ci:
	az = cN
	goto c
ck:
	m.StepsLeft = b - 1
	Fn3930(m, y, 16798671)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		aM = ap
		aX = cO
		aN = 3
		goto f
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	dW = 4
	m.StepsLeft = b - 1
	h9 = Fn5985(m, y, dW, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		aM = ap
		aX = fv
		aN = dW
		goto f
	}
	dX = h9
	goto cp
cq:
	m5 = *(*float64)(unsafe.Add(a, uint32(dX+12)))
	az = m5
	goto c
ac:
	dY = 0
	io = m.G1
	if io == 2 {
		goto cv
	}
	z = x
	dZ = dY
	ai = float64(0)
cw:
	iv = m.G1
	if iv == 2 {
		goto cx
	}
	aq = dY
cy:
	iC = m.G1
	if iC != 0 {
		goto cz
	}
	cc = base.B2i32(z == 0)
cA:
	iD = m.G1
	if iD == 0 {
		goto cB
	}
	cd = cc
cC:
	iF = m.G1
	d2 = 0
	if base.B2i32(iF == d2)|base.B2i32(aq == d2) != 0 {
		goto cD
	}
cE:
	iH = m.G1
	if iH == 0 {
		goto cF
	}
	d3 = cd
cG:
	iI = m.G1
	if iI == 0 {
		goto cH
	}
	ar = d3
cI:
	iK = m.G1
	if iK == 0 {
		goto cJ
	}
cK:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(aq == 1) != 0 {
		goto cL
	}
	cP = ai
cM:
	iN = m.G1
	if iN == 0 {
		goto cN
	}
	cQ = cP
cO:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(aq == 2) != 0 {
		goto cP
	}
	cR = cQ
cQ:
	iQ = m.G1
	if iQ == 0 {
		goto cR
	}
	cS = cR
cS:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(aq == 3) != 0 {
		goto cT
	}
cU:
	iT = m.G1
	if iT == 0 {
		goto cV
	}
	fw = cS
cW:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(aq == 4) != 0 {
		goto cX
	}
	d6 = z
cY:
	iX = m.G1
	if iX == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i7 = m.G1
	if i7 == 1 {
		g = I
		h = x
		i = u
		j = c
		k = ad
		l = G
		n = Y
		p = S
		q = T
		r = Q
		s = v
		o = 4
		goto a
	}
	t = aA
	goto ad
cv:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 16
	is = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(cb)))
	iu = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	m6 = *(*float64)(unsafe.Add(a, uint32(cb)+8))
	z = it
	dZ = iu
	ai = m6
	goto cw
g:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = aP
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = z
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aO
	*(*float64)(unsafe.Add(a, uint32(ce)+8)) = aY
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 16
	aA = float64(0)
	goto d
cx:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	aq = iB
	goto cy
cz:
	cc = dZ
	goto cA
cB:
	if cc == 0 {
		goto c0
	}
c1:
	d0 = 0
	d1 = base.B2i32(z&1 == d0)
	if d1 == d0 {
		goto c2
	}
	cd = d1
	goto cC
c0:
	iE = base.B2i32(z&3 == 0)
	if z&3 == 0 {
		d3 = iE
		goto cG
	}
	goto c1
c2:
	aA = base.F64_convert_i32_s(z >> 1)
	goto d
cD:
	m.StepsLeft = b - 1
	Fn3930(m, z, 16798671)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		aO = cd
		aY = ai
		aP = 0
		goto g
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	iJ = *(*int32)(unsafe.Add(a, uint32(z)))
	ar = iJ&31 - 4
	goto cI
cJ:
	switch ar {
	case 0:
		goto c3
	case 1:
		cS = ai
		goto cS
	default:
		fw = ai
		goto cW
	case 6:
	case 11:
		cQ = ai
		goto cO
	}
	goto cK
c3:
	m7 = *(*float64)(unsafe.Add(a, uint32(z+12)))
	aA = m7
	goto d
cL:
	m.StepsLeft = b - 1
	m8 = Fn3195(m, z)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	iM = m.G1
	if iM == d4 {
		aO = ar
		aY = ai
		aP = d4
		goto g
	}
	cP = m8
	goto cM
cN:
	aA = cP
	goto d
cP:
	m.StepsLeft = b - 1
	m9 = Fn6006(m, z)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		aO = ar
		aY = cQ
		aP = 2
		goto g
	}
	cR = m9
	goto cQ
cR:
	aA = cR
	goto d
cT:
	m.StepsLeft = b - 1
	Fn3930(m, z, 16798671)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		aO = ar
		aY = cS
		aP = 3
		goto g
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	d5 = 4
	m.StepsLeft = b - 1
	iV = Fn5985(m, z, d5, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		aO = ar
		aY = fw
		aP = d5
		goto g
	}
	d6 = iV
	goto cY
cZ:
	na = *(*float64)(unsafe.Add(a, uint32(d6+12)))
	aA = na
	goto d
ae:
	bJ = S
	goto af
ag:
	d7 = 0
	ja = m.G1
	if ja == 2 {
		goto c4
	}
	A = u
	d8 = d7
	aj = float64(0)
c5:
	jh = m.G1
	if jh == 2 {
		goto c6
	}
	as = d7
c7:
	jo = m.G1
	if jo != 0 {
		goto c8
	}
	cg = base.B2i32(A == 0)
c9:
	jp = m.G1
	if jp == 0 {
		goto da
	}
	ch = cg
db:
	jr = m.G1
	eb = 0
	if base.B2i32(jr == eb)|base.B2i32(as == eb) != 0 {
		goto dc
	}
dd:
	jt = m.G1
	if jt == 0 {
		goto de
	}
	ec = ch
df:
	ju = m.G1
	if ju == 0 {
		goto dg
	}
	at = ec
dh:
	jw = m.G1
	if jw == 0 {
		goto di
	}
dj:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(as == 1) != 0 {
		goto dk
	}
	cT = aj
dl:
	jz = m.G1
	if jz == 0 {
		goto dm
	}
	cU = cT
dn:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(as == 2) != 0 {
		goto do
	}
	cV = cU
dp:
	jC = m.G1
	if jC == 0 {
		goto dq
	}
	cW = cV
dr:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(as == 3) != 0 {
		goto ds
	}
dt:
	jF = m.G1
	if jF == 0 {
		goto du
	}
	fx = cW
dv:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(as == 4) != 0 {
		goto dw
	}
	ef = A
dx:
	jJ = m.G1
	if jJ == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jT = m.G1
	if jT == 1 {
		g = I
		h = x
		i = u
		j = c
		k = ad
		l = G
		n = Y
		p = bJ
		q = t
		r = Q
		s = v
		o = 5
		goto a
	}
	N = aB
	goto ah
c4:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 16
	je = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(cf)))
	jg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	nb = *(*float64)(unsafe.Add(a, uint32(cf)+8))
	A = jf
	d8 = jg
	aj = nb
	goto c5
h:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = aR
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = A
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = aQ
	*(*float64)(unsafe.Add(a, uint32(ci)+8)) = aZ
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 16
	aB = float64(0)
	goto e
c6:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	as = jn
	goto c7
c8:
	cg = d8
	goto c9
da:
	if cg == 0 {
		goto dz
	}
dA:
	d9 = 0
	ea = base.B2i32(A&1 == d9)
	if ea == d9 {
		goto dB
	}
	ch = ea
	goto db
dz:
	jq = base.B2i32(A&3 == 0)
	if A&3 == 0 {
		ec = jq
		goto df
	}
	goto dA
dB:
	aB = base.F64_convert_i32_s(A >> 1)
	goto e
dc:
	m.StepsLeft = b - 1
	Fn3930(m, A, 16798671)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		aQ = ch
		aZ = aj
		aR = 0
		goto h
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	jv = *(*int32)(unsafe.Add(a, uint32(A)))
	at = jv&31 - 4
	goto dh
di:
	switch at {
	case 0:
		goto dC
	case 1:
		cW = aj
		goto dr
	default:
		fx = aj
		goto dv
	case 6:
	case 11:
		cU = aj
		goto dn
	}
	goto dj
dC:
	nc = *(*float64)(unsafe.Add(a, uint32(A+12)))
	aB = nc
	goto e
dk:
	m.StepsLeft = b - 1
	nd = Fn3195(m, A)
	a = m.M
	b = m.StepsLeft
	ed = 1
	jy = m.G1
	if jy == ed {
		aQ = at
		aZ = aj
		aR = ed
		goto h
	}
	cT = nd
	goto dl
dm:
	aB = cT
	goto e
do:
	m.StepsLeft = b - 1
	ne = Fn6006(m, A)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		aQ = at
		aZ = cU
		aR = 2
		goto h
	}
	cV = ne
	goto dp
dq:
	aB = cV
	goto e
ds:
	m.StepsLeft = b - 1
	Fn3930(m, A, 16798671)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		aQ = at
		aZ = cW
		aR = 3
		goto h
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	ee = 4
	m.StepsLeft = b - 1
	jH = Fn5985(m, A, ee, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		aQ = at
		aZ = fx
		aR = ee
		goto h
	}
	ef = jH
	goto dx
dy:
	nf = *(*float64)(unsafe.Add(a, uint32(ef+12)))
	aB = nf
	goto e
ai:
	cj = I
	goto aj
ak:
	if cj == 0 {
		goto dD
	}
	ek = u
	fI = bJ
	fJ = N
dE:
	el = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = el
	jW = *(*int32)(unsafe.Add(a, _consts[49]))
	bi = el
	aT = jW
	bj = ek
	a5 = fI
	bL = fJ
	goto al
dD:
	fy = base.F64_abs(N)
	if base.F64_eq(fy, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto dF
	}
	fz = base.F64_sub(t, v)
	fA = base.F64_mul(base.F64_div(base.F64_add(base.F64_add(base.F64_abs(v), base.F64_abs(t)), base.F64_abs(fz)), fy), float64(2.220446049250313e-16))
	fB = float64(0.5)
	if base.F64_gt(fA, fB) != 0 {
		goto dG
	}
	cX = fA
dH:
	a0 = base.F64_div(fz, N)
	if c != 0 {
		goto dI
	}
	fF = float64(0)
	if base.F64_lt(a0, fF) != 0 {
		bh = x
		aS = u
		a4 = N
		aE = fF
		goto l
	}
	bK = base.F64_floor(base.F64_add(a0, cX))
	cZ = base.F64_add(bK, float64(1))
	a3 = base.F64_add(base.F64_mul(cZ, N), v)
	if base.F64_gt(t, v) != 0 {
		goto dJ
	}
	if base.F64_le(t, a3) != 0 {
		goto dK
	}
	fG = bK
dL:
	if base.F64_lt(t, v) != 0 {
		goto dM
	}
	fH = bK
dN:
	aC = fH
	aD = a3
i:
	bh = x
	aS = u
	a4 = aD
	aE = base.F64_add(aC, float64(1))
l:
	ej = base.F64_ne(base.F64_abs(aE), math.Float64frombits(uint64(0x7ff0000000000000)))
	if ej != 0 {
		eG = ej
		cr = bh
		cs = aS
		ct = ad
		aF = aE
		c0 = a4
		goto as
	}
	ek = aS
	fI = aE
	fJ = a4
	goto dE
dF:
	eg = base.F64_le(t, v)
	eh = base.F64_gt(N, float64(0))
	if eh != 0 {
		goto dO
	}
	ei = eg
dP:
	bh = eg
	aS = eh
	a4 = N
	aE = base.F64_convert_i32_u(ei)
	goto l
dO:
	ei = base.F64_ge(t, v)
	goto dP
dG:
	cX = fB
	goto dH
dI:
	fC = float64(0)
	if base.F64_le(a0, fC) != 0 {
		bh = x
		aS = u
		a4 = N
		aE = fC
		goto l
	}
	if base.F64_lt(a0, float64(1)) != 0 {
		goto dQ
	}
	a1 = base.F64_floor(base.F64_sub(a0, cX))
dR:
	cY = base.F64_add(a1, float64(1))
	a2 = base.F64_add(base.F64_mul(cY, N), v)
	if base.F64_gt(t, v) != 0 {
		goto dS
	}
	if base.F64_lt(t, a2) != 0 {
		goto dT
	}
	fD = a1
dU:
	if base.F64_lt(t, v) != 0 {
		goto dV
	}
	fE = a1
dW:
	aC = fE
	aD = a2
	goto i
dQ:
	a1 = float64(0)
	goto dR
dS:
	if base.F64_gt(t, a2) == 0 {
		aC = a1
		aD = a2
		goto i
	}
	aC = cY
	aD = a2
	goto i
dT:
	fD = cY
	goto dU
dV:
	fE = fD
	goto dW
dJ:
	if base.F64_ge(t, a3) == 0 {
		aC = bK
		aD = a3
		goto i
	}
	aC = cZ
	aD = a3
	goto i
dK:
	fG = cZ
	goto dL
dM:
	fH = fG
	goto dN
am:
	ck = 0
	jY = m.G1
	if jY == 2 {
		goto dX
	}
	cl = bi
	bk = aT
	bl = 4
	bm = 20
	em = ck
	en = ck
dY:
	j9 = m.G1
	if j9 == 2 {
		goto dZ
	}
	cm = ck
d0:
	kg = m.G1
	if kg == 0 {
		goto d1
	}
	bn = cl
	bo = em
	co = en
d2:
	kl = m.G1
	ep = 0
	if base.B2i32(kl == ep)|base.B2i32(cm == ep) != 0 {
		goto d3
	}
	Z = bn
d4:
	ko = m.G1
	kp = m.G1
	if kp != 0 {
		goto d5
	}
	er = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if Z&3 != 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bp&31 != 26 {
		goto m
	}
	if bp&127002 == 53274 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp & -131078
	et = bp
	eu = er
d6:
	kr = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	ev = et
	ew = eu
	ex = base.B2i32(kr&64 == 0)
d7:
	if ex != 0 {
		goto d8
	}
	ey = 1
d9:
	if ey != 0 {
		goto ea
	}
eb:
	ku = m.G1
	if ku == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kE = m.G1
	if kE == 1 {
		g = bi
		h = aT
		i = bj
		j = c
		k = ad
		l = G
		n = Y
		p = a5
		q = t
		r = bL
		s = v
		o = 6
		goto a
	}
	J = eE
	goto an
dX:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 24
	j2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(au)))
	j4 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	j7 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	j8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cl = j3
	bk = j8
	bl = j4
	bm = j5
	em = j6
	en = j7
	goto dY
v:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = eD
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(av))) = eA
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = co
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 24
	eE = 0
	goto u
dZ:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	cm = kf
	goto d0
d1:
	kh = m.G0
	cn = kh - 16
	m.G0 = cn
	eo = 12
	ki = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki+eo)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj+328)))
	bn = kk
	bo = cn
	co = cn + eo
	goto d2
d3:
	eq = 1
	m.StepsLeft = b - 1
	km = Fn4354(m, bn, bk, bl, eq, bm, co)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == eq {
		eA = bn
		eB = bl
		eC = bm
		eD = 0
		goto v
	}
	Z = km
	goto d4
d5:
	ev = bl
	ew = bm
	ex = bk
	goto d7
m:
	bq = int32(uint32(er-12) >> 2)
	cp = 127
	kq = base.B2i32(uint32(bq) < uint32(cp))
	if uint32(bq) < uint32(cp) {
		goto ed
	}
	es = cp
ee:
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = es<<19 | 1610612736
	et = kq
	eu = bq
	goto d6
ed:
	es = bq
	goto ee
d8:
	ey = ko
	goto d9
ea:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(cm == 1) != 0 {
		goto ef
	}
eg:
	goto eb
ef:
	m.StepsLeft = b - 1
	Fn4355(m, Z)
	a = m.M
	b = m.StepsLeft
	ez = 1
	kt = m.G1
	if kt == ez {
		eA = Z
		eB = ev
		eC = ew
		eD = ez
		goto v
	}
	goto eg
ec:
	m.G0 = bo + 16
	eE = Z
	goto u
ao:
	*(*float64)(unsafe.Add(a, uint32(J+12))) = a5
	if J == 0 {
		f = J
		goto b
	}
	if J&3 != 0 {
		f = J
		goto b
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	eF = kG & 8
	if eF != 0 {
		f = J
		goto b
	}
	cq = eF
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn8322(m, J)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		g = cq
		h = aT
		i = bj
		j = c
		k = J
		l = G
		n = Y
		p = a5
		q = t
		r = bL
		s = v
		o = 7
		goto a
	}
	goto ar
at:
	eH = 0
	eI = base.B2i32(base.F64_lt(aF, float64(1.073741824e+09)) == eH)
	if eI != eH {
		cu = eI
		goto au
	}
	eJ = 1
	f = base.I32_trunc_sat_f64_s(aF)<<(uint(eJ)%32) | eJ
	goto b
av:
	eK = 0
	kM = m.G1
	if kM == 2 {
		goto eh
	}
	c1 = aF
	cv = eK
ei:
	kS = m.G1
	if kS == 2 {
		goto ej
	}
	cw = eK
ek:
	kZ = m.G1
	eM = 0
	if base.B2i32(kZ == eM)|base.B2i32(cw == eM) != 0 {
		goto el
	}
	br = cv
em:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(cw == 1) != 0 {
		goto en
	}
	eO = br
eo:
	k5 = m.G1
	if k5 == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lf = m.G1
	if lf == 1 {
		g = cu
		h = cr
		i = cs
		j = c
		k = ct
		l = G
		n = Y
		p = aF
		q = t
		r = c0
		s = v
		o = 8
		goto a
	}
	cx = eS
	goto aw
eh:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 12
	kQ = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(kQ)))
	ng = *(*float64)(unsafe.Add(a, uint32(eL)))
	kR = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	c1 = ng
	cv = kR
	goto ei
x:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = eQ
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*float64)(unsafe.Add(a, uint32(eR))) = c1
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = eP
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	eS = 0
	goto w
ej:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	cw = kY
	goto ek
el:
	m.StepsLeft = b - 1
	k0 = Fn3194(m, c1)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		eP = cv
		eQ = 0
		goto x
	}
	br = k0
	goto em
en:
	m.StepsLeft = b - 1
	k3 = Fn3162(m, br)
	a = m.M
	b = m.StepsLeft
	eN = 1
	k4 = m.G1
	if k4 == eN {
		eP = br
		eQ = eN
		goto x
	}
	eO = k3
	goto eo
ep:
	eS = eO
	goto w
ax:
	ae = 1
	af = 62
	goto ay
az:
	eT = 1
	m.StepsLeft = b - 1
	lj = Fn5776(m, w, eT, 135)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == eT {
		g = aa
		h = ab
		i = w
		j = c
		k = ae
		l = G
		n = af
		p = B
		q = C
		r = D
		s = E
		o = 9
		goto a
	}
	bt = lj
	goto aA
aB:
	eU = 1
	m.StepsLeft = b - 1
	lm = Fn3158(m, bt, w, eU)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == eU {
		g = aa
		h = ab
		i = w
		j = c
		k = ae
		l = bt
		n = af
		p = B
		q = C
		r = D
		s = E
		o = 10
		goto a
	}
	cy = lm
	goto aC
aD:
	aU = cy
	goto aE
aF:
	switch aU {
	case 0:
		fg = aa
		fh = ab
		fi = ae
		goto aN
	case 1:
	default:
		O = aa
		P = ab
		bC = ae
		R = af
		goto aQ
	}
	eV = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = eV
	lq = *(*int32)(unsafe.Add(a, _consts[49]))
	bu = eV
	aV = lq
	goto aG
aH:
	cz = 0
	ls = m.G1
	if ls == 2 {
		goto eq
	}
	cA = bu
	bv = aV
	bw = 4
	bx = 20
	eW = cz
	eX = cz
er:
	lD = m.G1
	if lD == 2 {
		goto es
	}
	cB = cz
et:
	lK = m.G1
	if lK == 0 {
		goto eu
	}
	by = cA
	bz = eW
	cD = eX
ev:
	lP = m.G1
	eZ = 0
	if base.B2i32(lP == eZ)|base.B2i32(cB == eZ) != 0 {
		goto ew
	}
	ac = by
ex:
	lS = m.G1
	lT = m.G1
	if lT != 0 {
		goto ey
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if ac&3 != 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bA&31 != 26 {
		goto n
	}
	if bA&127002 == 53274 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA & -131078
	e3 = bA
	e4 = e1
ez:
	lV = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	e5 = e3
	e6 = e4
	e7 = base.B2i32(lV&64 == 0)
eA:
	if e7 != 0 {
		goto eB
	}
	e8 = 1
eC:
	if e8 != 0 {
		goto eD
	}
eE:
	lY = m.G1
	if lY == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mc = m.G1
	if mc == 1 {
		g = bu
		h = aV
		i = w
		j = c
		k = ae
		l = aU
		n = af
		p = B
		q = C
		r = D
		s = E
		o = 11
		goto a
	}
	K = fe
	goto aI
eq:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 24
	lw = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(aw)))
	ly = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	lB = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	lC = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cA = lx
	bv = lC
	bw = ly
	bx = lz
	eW = lA
	eX = lB
	goto er
z:
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = fd
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 4
	l8 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fa
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = fb
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = fc
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = cD
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 24
	fe = 0
	goto y
es:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	cB = lJ
	goto et
eu:
	lL = m.G0
	cC = lL - 16
	m.G0 = cC
	eY = 12
	lM = *(*int32)(unsafe.Add(a, uint32(cA+28)))
	lN = *(*int32)(unsafe.Add(a, uint32(lM+eY)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN+328)))
	by = lO
	bz = cC
	cD = cC + eY
	goto ev
ew:
	e0 = 1
	m.StepsLeft = b - 1
	lQ = Fn4354(m, by, bv, bw, e0, bx, cD)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == e0 {
		fa = by
		fb = bw
		fc = bx
		fd = 0
		goto z
	}
	ac = lQ
	goto ex
ey:
	e5 = bw
	e6 = bx
	e7 = bv
	goto eA
n:
	bB = int32(uint32(e1-12) >> 2)
	cE = 127
	lU = base.B2i32(uint32(bB) < uint32(cE))
	if uint32(bB) < uint32(cE) {
		goto eG
	}
	e2 = cE
eH:
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = e2<<19 | 1610612736
	e3 = lU
	e4 = bB
	goto ez
eG:
	e2 = bB
	goto eH
eB:
	e8 = lS
	goto eC
eD:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(cB == 1) != 0 {
		goto eI
	}
eJ:
	goto eE
eI:
	m.StepsLeft = b - 1
	Fn4355(m, ac)
	a = m.M
	b = m.StepsLeft
	e9 = 1
	lX = m.G1
	if lX == e9 {
		fa = ac
		fb = e5
		fc = e6
		fd = e9
		goto z
	}
	goto eJ
eF:
	m.G0 = bz + 16
	fe = ac
	goto y
aJ:
	*(*int64)(unsafe.Add(a, uint32(K+12))) = 9218868437227405312
	if K == 0 {
		f = K
		goto b
	}
	if K&3 != 0 {
		f = K
		goto b
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ff = me & 8
	if ff != 0 {
		f = K
		goto b
	}
	cF = ff
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn8322(m, K)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		g = cF
		h = aV
		i = w
		j = c
		k = K
		l = aU
		n = af
		p = B
		q = C
		r = D
		s = E
		o = 12
		goto a
	}
	goto aM
aO:
	fj = af
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = P
	bD = e + 96
	goto aS
aT:
	fk = 1
	m.StepsLeft = b - 1
	ml = Fn8516(m, O, R, fk, bD)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == fk {
		g = O
		h = P
		i = w
		j = c
		k = bC
		l = bD
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 13
		goto a
	}
	cG = ml
	goto aU
aV:
	fl = cG & -3
	if fl != 0 {
		f = bC
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = O
	bE = e + 80
	cH = fl
	goto aW
aX:
	fm = 1
	m.StepsLeft = b - 1
	mp = Fn8516(m, P, 45, fm, bE)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == fm {
		g = O
		h = P
		i = w
		j = c
		k = bE
		l = cH
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 14
		goto a
	}
	bF = mp
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = w
	ag = e - -64
	goto a0
a1:
	fn = 1
	m.StepsLeft = b - 1
	mt = Fn8516(m, bF, 3697, fn, ag)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == fn {
		g = O
		h = P
		i = w
		j = c
		k = bF
		l = ag
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 15
		goto a
	}
	V = mt
	goto a2
a3:
	ay = c
	goto a4
a5:
	if ay != 0 {
		fr = O
		fs = w
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = w
	bG = e + 48
	goto a6
a7:
	fo = 1
	m.StepsLeft = b - 1
	my = Fn8516(m, V, 42, fo, bG)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == fo {
		g = O
		h = P
		i = bG
		j = ay
		k = V
		l = ag
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 16
		goto a
	}
	cI = my
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cI
	aW = e + 32
	goto ba
bb:
	fp = 1
	m.StepsLeft = b - 1
	mC = Fn8516(m, O, 43, fp, aW)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == fp {
		g = O
		h = P
		i = aW
		j = ay
		k = V
		l = ag
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 17
		goto a
	}
	cJ = mC
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cJ
	bH = e + 16
	goto be
bf:
	fq = 1
	m.StepsLeft = b - 1
	mG = Fn8516(m, P, R, fq, bH)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == fq {
		g = bH
		h = P
		i = aW
		j = ay
		k = V
		l = ag
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 18
		goto a
	}
	cK = mG
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto bj
bk:
	ft = 1
	m.StepsLeft = b - 1
	mL = Fn8516(m, V, 43, ft, e)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == ft {
		g = fr
		h = P
		i = fs
		j = ay
		k = V
		l = ag
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 19
		goto a
	}
	fu = mL
	goto bl
bm:
	m.G0 = e + 112
	m.StepsLeft = b
	return f
}
func Fn6156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, fS, fT, fU, fV, fW, W, fX, fY, fZ, f0, f1, f2, f3, c, f int32
	var g, d, df, dg, dh, f4, f5, f6, f7, f8, f9, ga, h, gb, gc, di int32
	var aQ, z, e, gd, ge, dj, gf, dk, q, dl, S, gg, gh, dm, dn, aR int32
	var gi, do, gj, gk, aS, gl, dp, ap, dq, aq, aT, aU, gm, dr, X, gn int32
	var gp, gq, gr, gs, H, gt, gu, gv, gw, gx, gy, gz, gA, gB, A, ar int32
	var bW, aV, bX, ds, dt, du, bY, gC, gD, gE, gF, gG, gH, gI, bZ, gJ int32
	var gK, dv, gL, gM, gN, dw, dx, gO, gP, aW, aX, b0, b1, gQ, dy, gR int32
	var gS, dz, gT, dA, gU, gV, dB, gW, gX, gY, aY, b2, b3, b4, gZ, g0 int32
	var dC, g1, dD, g2, dE, dF, dG, dH, dI, g3, g4, g5, g6, g7, g8, I int32
	var g9, ha, hb, hc, hd, i, af, D, he, aZ, hf, hg, hh, hi, hj, b5 int32
	var hk, hl, hm, b6, as, dJ, hn, ho, hp, hq, hr, hs, ht, dK, hu, hv int32
	var dL, dM, dN, dO, b7, at, dP, dQ, hw, hx, dR, dS, hy, hz, hA, hB int32
	var hC, hD, hE, hF, b8, hG, hH, hI, dT, dU, hJ, a0, hK, dV, b9, dW int32
	var hL, ca, dX, hM, dY, cb, dZ, hN, cc, d0, hO, d1, cd, a1, hP, d2 int32
	var ce, hQ, a2, au, d3, hR, cf, d4, hS, d5, d6, hT, cg, d7, hU, d8 int32
	var ch, hV, d9, ea, ci, eb, ec, cj, a3, hW, ed, ee, hX, ef, ck, hY int32
	var eg, hZ, cl, cm, a4, eh, ei, ej, cn, co, a5, ek, h0, h1, el, a6 int32
	var a7, em, h2, en, cp, h3, eo, ep, h4, cq, eq, h5, er, ag, cr, h6 int32
	var a8, h7, h8, h9, ia, ib, av, ic, id, ie, ig, ih, Y, T, es, a9 int32
	var et, ii, ij, ik, il, im, in, io, ba, ip, iq, eu, bb, aw, ir, ev int32
	var ax, ew, cs, ct, is, ex, ey, it, bc, bd, iu, ez, iv, iw, be, bf int32
	var ix, eA, iy, iz, iA, eB, cu, cv, iB, iC, cw, iD, iE, iF, cx, cy int32
	var cz, cA, iG, iH, iI, iJ, iK, iL, ay, iM, iN, iO, iP, cB, iQ, iR int32
	var bg, iS, iT, iU, k, iV, eC, eD, iW, iX, J, cC, az, iY, eE, eF int32
	var eG, cD, cE, bh, eH, iZ, i0, eI, bi, bj, eJ, i1, eK, cF, i2, eL int32
	var eM, i3, cG, eN, i4, eO, ah, cH, i5, bk, i6, i7, i8, i9, ja, aA int32
	var jb, jc, jd, je, jf, Z, U, eP, bl, eQ, jg, jh, ji, jj, jk, jl int32
	var jm, bm, jn, jo, eR, bn, aB, jp, eS, aC, eT, cI, cJ, jq, eU, eV int32
	var jr, bo, bp, js, eW, jt, ju, bq, br, jv, eX, jw, jx, jy, eY, cK int32
	var cL, jz, jA, cM, jB, jC, jD, cN, cO, cP, cQ, jE, jF, jG, jH, jI int32
	var jJ, aD, jK, jL, jM, jN, aE, cR, bs, jO, jP, bt, jQ, jR, jS, l int32
	var jT, eZ, e0, jU, jV, bu, e1, e2, jW, bv, jX, aF, bw, bx, jY, by int32
	var jZ, cS, aG, j0, cT, e3, j1, j2, cU, e4, j3, j4, cV, e5, j5, j6 int32
	var e6, bz, j7, cW, cX, bA, j8, aa, j9, ka, kb, kc, kd, K, ke, kf int32
	var kg, kh, ki, kj, kk, kl, km, B, aH, cY, bB, cZ, e7, e8, e9, c0 int32
	var kn, ko, kp, kq, kr, ks, kt, c1, ku, kv, fa, kw, kx, ky, fb, fc int32
	var kz, kA, bC, bD, c2, c3, kB, fd, kC, kD, fe, kE, ff, kF, kG, fg int32
	var kH, kI, kJ, bE, c4, c5, c6, kK, kL, fh, kM, fi, kN, fj, fk, fl int32
	var fm, fn, kO, kP, kQ, kR, kS, kT, L, kU, kV, kW, kX, kY, aI, bF int32
	var bG, ai, fo, c7, bH, c8, kZ, k0, bI, k1, k2, k3, n, k4, fp, fq int32
	var k5, k6, aJ, bJ, bK, aj, fr, c9, bL, da, k7, k8, bM, k9, la, lb int32
	var o, lc, fs, ft, ld, le, aK, bN, bO, ak, fu, bP, bQ, db, lf, lg int32
	var bR, lh, li, lj, j, lk, fv, fw, ll, lm, aL, bS, bT, al, fx, dc int32
	var bU, dd, ln, lo, bV, lp, lq, lr, p, ls, fy, fz, lt, lu, fA, fB int32
	var fC, fD, fE, fF, fG, fH, lv, fI, E, N, O, F, G, P, Q, R int32
	var lw, lx, ab, aM, aN, V, am, aO, an, aP, ly, lz, de, lA, lB, lC int32
	var C, lD, fJ, fK, lE, lF, ac, ad, lG, r, s, t, u, v, w, x int32
	var y, lH, lI, lJ, lK, lL, lM, ae, lN, lO, lP int32
	var fL, lQ, lR, fM, lS, lT, fN, lU, lV, fO, lW, lX, fP, lY, lZ, fQ int64
	var l4, l5, fR, l6, l7 int64
	ao = 0
	fS = m.G1
	if fS == 2 {
		goto R
	}
	c = l0
	f = l1
	g = l2
	d = l3
	df = ao
	dg = ao
	dh = ao
S:
	f4 = m.G1
	if f4 == 2 {
		goto T
	}
	h = ao
U:
	gb = m.G1
	if gb == 0 {
		goto V
	}
	aQ = df
	z = dg
	e = dh
W:
	gd = m.G1
	if gd == 0 {
		goto X
	}
	q = aQ
	dl = ao
	S = z
Y:
	gg = m.G1
	if gg == 0 {
		goto Z
	}
	dn = dl
	aR = S
aa:
	gi = m.G1
	if gi == 0 {
		goto ab
	}
	aS = aR
ac:
	gl = m.G1
	if gl == 0 {
		goto ad
	}
	aq = f
	aT = q
	aU = aS
ae:
	gm = m.G1
	dr = 0
	if base.B2i32(gm == dr)|base.B2i32(h == dr) != 0 {
		goto af
	}
ag:
	hd = m.G1
	if hd == 0 {
		ab = c
		aM = aq
		aN = g
		V = d
		am = aT
		aO = aU
		an = e
		aP = h
		goto d
	}
	i = aq
	af = aT
	D = aU
e:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(h == 1) != 0 {
		goto ah
	}
	a0 = af
ai:
	hK = m.G1
	if hK == 0 {
		goto aj
	}
	a1 = a0
ak:
	hP = m.G1
	if hP == 0 {
		goto al
	}
	cr = a1
am:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(h == 2) != 0 {
		goto an
	}
ao:
	cB = cr
m:
	iQ = m.G1
	if iQ == 0 {
		goto ap
	}
	bg = cB
aq:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 3) != 0 {
		goto ar
	}
	k = bg
as:
	iV = m.G1
	if iV == 0 {
		goto at
	}
	J = i
	cC = k
	az = D
n:
	iY = m.G1
	if iY == 0 {
		goto au
	}
	cH = cC
av:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(h == 4) != 0 {
		goto aw
	}
ax:
	aE = J
	cR = cH
	bs = az
o:
	jO = m.G1
	if jO == 0 {
		goto ay
	}
	bt = cR
az:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(h == 5) != 0 {
		goto aA
	}
	l = bt
aB:
	jT = m.G1
	if jT == 0 {
		goto aC
	}
	bu = aE
	e1 = l
	e2 = bs
aD:
	jW = m.G1
	if jW == 0 {
		goto aE
	}
	aF = bu
	bw = e1
	bx = e2
aF:
	jY = m.G1
	if jY == 0 {
		goto aG
	}
	bA = aF
aH:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(h == 6) != 0 {
		goto aI
	}
aJ:
	kY = m.G1
	if kY == 0 {
		ab = c
		aM = bA
		aN = g
		V = d
		am = bw
		aO = bx
		an = e
		aP = h
		goto d
	}
	aI = c
	bF = bA
	bG = g
	ai = d
	fo = bw
	c7 = bx
	bH = e
	c8 = h
aK:
	kZ = m.G1
	if kZ == 0 {
		goto aL
	}
	bI = fo
aM:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(c8 == 7) != 0 {
		goto aN
	}
	n = bI
aO:
	k4 = m.G1
	if k4 == 0 {
		goto aP
	}
	aJ = aI
	bJ = bF
	bK = bG
	aj = ai
	fr = n
	c9 = c7
	bL = bH
	da = c8
aQ:
	k7 = m.G1
	if k7 == 0 {
		goto aR
	}
	bM = fr
aS:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(da == 8) != 0 {
		goto aT
	}
	o = bM
aU:
	lc = m.G1
	if lc == 0 {
		goto aV
	}
	aK = aJ
	bN = bJ
	bO = bK
	ak = aj
	fu = o
	bP = c9
	bQ = bL
	db = da
aW:
	lf = m.G1
	if lf == 0 {
		goto aX
	}
	bR = fu
aY:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(db == 9) != 0 {
		goto aZ
	}
	j = bR
a0:
	lk = m.G1
	if lk == 0 {
		goto a1
	}
	aL = aK
	bS = bN
	bT = bO
	al = ak
	fx = j
	dc = bP
	bU = bQ
	dd = db
a2:
	ln = m.G1
	if ln == 0 {
		goto a3
	}
	bV = fx
a4:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(dd == 10) != 0 {
		goto a5
	}
	p = bV
a6:
	ls = m.G1
	if ls == 0 {
		goto a7
	}
	fA = aL
	fB = bS
	fC = bT
	fD = al
	fE = p
	fF = dc
	fG = bU
	fH = dd
a8:
	lv = m.G1
	if lv != 0 {
		goto a9
	}
	fI = 16849116
ba:
	E = fA
	N = fB
	O = fC
	F = fD
	G = fI
	P = fF
	Q = fG
	R = fH
b:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(R == 11) != 0 {
		goto bb
	}
bc:
	ab = E
	aM = N
	aN = O
	V = F
	am = G
	aO = P
	an = Q
	aP = R
d:
	ly = m.G1
	if ly == 0 {
		goto bd
	}
	de = aM
be:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(aP == 12) != 0 {
		goto bf
	}
	C = am
bg:
	lD = m.G1
	if lD == 0 {
		goto bh
	}
bi:
	ac = C
	ad = an
c:
	lG = m.G1
	if lG == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 28
	fW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(W)))
	fY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	f3 = *(*int32)(unsafe.Add(a, uint32(W)+24))
	c = fX
	f = fY
	g = fZ
	d = f0
	df = f1
	dg = f2
	dh = f3
	goto S
a:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = y
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = x
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 28
	m.StepsLeft = b
	return 0
T:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	h = ga
	goto U
V:
	gc = m.G0
	di = gc - 32
	m.G0 = di
	aQ = 16862255
	z = f - 288
	e = di
	goto W
X:
	switch z {
	case 0:
		E = c
		N = f
		O = g
		F = d
		G = aQ
		P = z
		Q = e
		R = h
		goto b
	case 1:
		fA = c
		fB = f
		fC = g
		fD = d
		fE = aQ
		fF = z
		fG = e
		fH = h
		goto a8
	case 2:
		goto bk
	case 3:
		goto bl
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto bm
	case 16:
		goto bn
	case 17:
		goto bo
	case 18:
		goto bp
	default:
	}
	ge = base.B2i32(f == 0)
	if f == 0 {
		ab = c
		aM = f
		aN = g
		V = d
		am = ge
		aO = z
		an = e
		aP = h
		goto d
	}
bm:
	dj = f & 14
	gf = base.B2i32(174 < uint32(f))
	if 174 < uint32(f) {
		goto bq
	}
	dk = -1
br:
	q = dj
	dl = gf
	S = dk
	goto Y
bp:
	E = c
	N = f
	O = g
	F = d
	G = 16910812
	P = z
	Q = e
	R = h
	goto b
bn:
	E = c
	N = f
	O = g
	F = d
	G = 16910898
	P = z
	Q = e
	R = h
	goto b
bo:
	E = c
	N = f
	O = g
	F = d
	G = 16910987
	P = z
	Q = e
	R = h
	goto b
bl:
	E = c
	N = f
	O = g
	F = d
	G = 16871412
	P = z
	Q = e
	R = h
	goto b
bk:
	E = c
	N = f
	O = g
	F = d
	G = 16865198
	P = z
	Q = e
	R = h
	goto b
bq:
	dk = int32(uint32(dj) >> 1)
	goto br
Z:
	switch S {
	case 0:
	case 1:
		aJ = c
		bJ = f
		bK = g
		aj = d
		fr = q
		c9 = S
		bL = e
		da = h
		goto aQ
	default:
		aF = f
		bw = q
		bx = S
		goto aF
	case 3:
		aI = c
		bF = f
		bG = g
		ai = d
		fo = q
		c7 = S
		bH = e
		c8 = h
		goto aK
	case 5:
		bu = f
		e1 = q
		e2 = S
		goto aD
	case 6:
		aL = c
		bS = f
		bT = g
		al = d
		fx = q
		dc = S
		bU = e
		dd = h
		goto a2
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+128)))
	dm = *(*int32)(unsafe.Add(a, uint32(gh+4)))
	dn = base.B2i32(uint32(dm) < 2)
	aR = dm
	goto aa
ab:
	if dn != 0 {
		J = f
		cC = q
		az = aR
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	gj = base.B2i32(do == 0)
	if do == 0 {
		J = f
		cC = q
		az = gj
		goto n
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c+216)))
	aS = base.B2i32(gk <= 0)
	goto ac
ad:
	if aS != 0 {
		i = f
		af = q
		D = aS
		goto e
	}
	dp = base.B2i32(uint32(f) < 3904)
	if uint32(f) < 3904 {
		i = f
		af = q
		D = dp
		goto e
	}
	if q != 0 {
		i = f
		af = q
		D = dp
		goto e
	}
	ap = int32(uint32(f)>>4) - 243
	dq = base.B2i32(9 < uint32(ap))
	if 9 < uint32(ap) {
		i = f
		af = ap
		D = dq
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ap
	aq = e + 16
	aT = ap
	aU = dq
	goto ae
af:
	X = 0
	gn = m.G1
	if gn == 2 {
		goto bs
	}
	A = c
	ar = X
	bW = 16902416
	aV = aq
	bX = X
	ds = X
	dt = X
	du = X
	bY = X
bt:
	gC = m.G1
	if gC == 2 {
		goto bu
	}
	bZ = X
bv:
	gJ = m.G1
	if gJ == 0 {
		goto bw
	}
	aW = ar
	aX = ds
	b0 = dt
	b1 = du
bx:
	gQ = m.G1
	dy = 0
	if base.B2i32(gQ == dy)|base.B2i32(bZ == dy) != 0 {
		goto by
	}
	dz = aW
bz:
	gT = m.G1
	if gT == 0 {
		goto bA
	}
	aY = A
	b2 = dz
	b3 = bX
	b4 = bY
bB:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(bZ == 1) != 0 {
		goto bC
	}
	dD = aY
bD:
	g2 = m.G1
	if g2 == 0 {
		goto bE
	}
p:
	hc = m.G1
	if hc == 1 {
		r = c
		s = aq
		t = g
		u = d
		v = aT
		w = aU
		x = e
		y = 0
		goto a
	}
	goto ag
bs:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 36
	gs = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(H)))
	gu = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(H)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(H)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(H)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(H)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	A = gt
	ar = gB
	bW = gu
	aV = gv
	bX = gw
	ds = gx
	dt = gy
	du = gz
	bY = gA
	goto bt
q:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = dI
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = dG
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = b0
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = b1
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = dH
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 36
	goto p
bu:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bZ = gI
	goto bv
bw:
	gK = m.G0
	dv = gK - 16
	m.G0 = dv
	if ar != 0 {
		goto bF
	}
	gM = *(*int32)(unsafe.Add(a, uint32(A+40)))
	gN = *(*int32)(unsafe.Add(a, uint32(A+36)))
	dw = gM - gN
	dx = A + 144
bG:
	gO = *(*int32)(unsafe.Add(a, uint32(dx)))
	gP = *(*int32)(unsafe.Add(a, uint32(A+180)))
	aW = gP
	aX = dv
	b0 = dw
	b1 = gO
	goto bx
bF:
	gL = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	dw = gL
	dx = ar + 8
	goto bG
by:
	m.StepsLeft = b - 1
	gR = Fn4924(m, aW)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		dE = A
		dF = aW
		dG = bX
		dH = bY
		dI = 0
		goto q
	}
	dz = gR
	goto bz
bA:
	dA = A + 240
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(dA))))
	gV = gU | 4096
	*(*uint16)(unsafe.Add(a, uint32(dA))) = uint16(gV)
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aV
	dB = A + 260
	gW = *(*int32)(unsafe.Add(a, uint32(dB)))
	gX = *(*int32)(unsafe.Add(a, uint32(A+152)))
	gY = *(*int32)(unsafe.Add(a, uint32(A+156)))
	aY = gY
	b2 = dB
	b3 = gW
	b4 = gX
	goto bB
bC:
	m.StepsLeft = b - 1
	g0 = Fn3886(m, b3, b4, b1, b0, aY, bW, aV)
	a = m.M
	b = m.StepsLeft
	dC = 1
	g1 = m.G1
	if g1 == dC {
		dE = aY
		dF = b2
		dG = b3
		dH = b4
		dI = dC
		goto q
	}
	dD = g0
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(b2))) = dD
	m.G0 = aX + 16
	goto p
ah:
	aZ = 0
	hf = m.G1
	if hf == 2 {
		goto bH
	}
	b6 = c
	as = i
	dJ = aZ
bI:
	hn = m.G1
	if hn == 2 {
		goto bJ
	}
	dK = aZ
bK:
	hu = m.G1
	if hu == 0 {
		goto bL
	}
	b7 = as
	at = dJ
	dP = aZ
	dQ = aZ
bM:
	hw = m.G1
	if hw == 0 {
		goto bN
	}
bO:
	hx = m.G1
	dR = 0
	if base.B2i32(hx == dR)|base.B2i32(dK == dR) != 0 {
		goto bP
	}
r:
	hz = m.G1
	if hz == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dU = 1
	hJ = m.G1
	if hJ == dU {
		r = c
		s = i
		t = g
		u = d
		v = af
		w = D
		x = e
		y = dU
		goto a
	}
	a0 = dT
	goto ai
bH:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 12
	hj = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(b5)))
	hl = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b6 = hk
	as = hl
	dJ = hm
	goto bI
bR:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = dS
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = at
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 12
	dT = 0
	goto s
bJ:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	dK = ht
	goto bK
bL:
	hv = m.G0
	dL = hv - 16
	m.G0 = dL
	dM = 0
	dN = int32(uint32(as)>>4) - 243
	dO = base.B2i32(as&14 == dM) & base.B2i32(3903 < uint32(as)) & base.B2i32(uint32(dN) < 10)
	b7 = dO
	at = dL
	dP = base.B2i32(dO == dM)
	dQ = dN
	goto bM
bN:
	if dP != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dQ
	goto bO
bP:
	dS = 0
	m.StepsLeft = b - 1
	Fn6129(m, b6, dS, 16827037, at)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto bR
	}
	goto r
bQ:
	m.G0 = at + 16
	dT = b7
	goto s
aj:
	if a0 != 0 {
		ab = c
		aM = i
		aN = g
		V = d
		am = a0
		aO = D
		an = e
		aP = h
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+128)))
	b9 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if uint32(b9) < 2 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	if dW <= 0 {
		goto t
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = hL
	dX = dW
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if i == hM {
		cd = 1
		goto u
	}
	dY = dX - 1
	if dY != 0 {
		ca = ca + 4
		dX = dY
		goto bS
	}
t:
	cb = *(*int32)(unsafe.Add(a, uint32(dV+4)))
	if uint32(cb) < 2 {
		goto v
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	if dZ <= 0 {
		goto v
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = hN
	d0 = dZ
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if i == hO {
		cd = 1
		goto u
	}
	d1 = d0 - 1
	if d1 != 0 {
		cc = cc + 4
		d0 = d1
		goto bT
	}
v:
	cd = 0
u:
	a1 = cd
	goto ak
al:
	if a1 != 0 {
		cB = a1
		goto m
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c+128)))
	ce = *(*int32)(unsafe.Add(a, uint32(d2+4)))
	if 2 <= uint32(ce) {
		goto bU
	}
	d9 = ce
bV:
	ea = 0
	if d9 != 1 {
		cm = ea
		goto f
	}
	if uint32(i) < 3904 {
		goto w
	}
	if i&14 != 0 {
		goto w
	}
	if 4294967285 < uint32(int32(uint32(i)>>4)-253) {
		cm = ea
		goto f
	}
w:
	ci = 0
	eb = *(*int32)(unsafe.Add(a, uint32(c+236)))
	if eb == ci {
		cl = ci
		goto x
	}
	ec = eb
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ec+cj)))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(a3+84))))
	ed = hW & 31
	if base.B2i32(uint32(cj) <= uint32(ed-cj))&base.B2i32(ed != 2) != 0 {
		cl = ci
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if ee == 0 {
		goto y
	}
	hX = *(*int32)(unsafe.Add(a, uint32(a3+24)))
	ef = ee
	ck = hX
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ck)))
	if i != hY {
		goto bY
	}
	cl = 1
x:
	a4 = cl
z:
	if a4 != 0 {
		cB = a4
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+128)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(eh+4)))
	if ej == 0 {
		el = ei
		goto A
	}
	cn = ei
	co = ej
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(co+12)))
	if 2 <= uint32(a5) {
		goto b0
	}
	if a5 != 1 {
		a6 = cn
		a7 = co
		goto B
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	h1 = Fn5322(m, i, h0)
	a = m.M
	b = m.StepsLeft
	ag = h1
g:
	if ag != 0 {
		aE = i
		cR = ag
		bs = D
		goto o
	}
	cr = ag
	goto am
f:
	a4 = cm
	goto z
b1:
	cm = 1
	goto f
bU:
	hQ = *(*int32)(unsafe.Add(a, uint32(d2)))
	a2 = ce
	au = hQ
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au) < 2 {
		goto C
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if d3 <= 0 {
		goto C
	}
	hR = *(*int32)(unsafe.Add(a, uint32(au)))
	cf = hR
	d4 = d3
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if i == hS {
		goto b4
	}
	d5 = d4 - 1
	if d5 != 0 {
		cf = cf + 4
		d4 = d5
		goto b3
	}
C:
	d6 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if 0 < d6 {
		goto b5
	}
b6:
	ch = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	hV = *(*int32)(unsafe.Add(a, uint32(au+12)))
	if 1 < uint32(ch) {
		a2 = ch
		au = hV
		goto b2
	}
	d9 = ch
	goto bV
b4:
	a4 = 1
	goto z
b5:
	hT = *(*int32)(unsafe.Add(a, uint32(a2)))
	cg = 0
	d7 = d6
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cg+hT)))
	if hU == i {
		goto b1
	}
	d8 = d7 - 1
	if d8 != 0 {
		cg = cg + 4
		d7 = d8
		goto b7
	}
	goto b6
y:
	hZ = *(*int32)(unsafe.Add(a, uint32(a3+104)))
	ec = hZ
	goto bW
bY:
	eg = ef - 1
	if eg != 0 {
		ef = eg
		ck = ck + 4
		goto bX
	}
	goto y
B:
	if uint32(a6) < 2 {
		goto D
	}
	em = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if em <= 0 {
		goto D
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	en = em
	cp = h2
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if i == h3 {
		goto b9
	}
	eo = en - 1
	if eo != 0 {
		en = eo
		cp = cp + 4
		goto b8
	}
D:
	if uint32(a7) < 2 {
		goto E
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	if ep <= 0 {
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	cq = h4
	eq = ep
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if i == h5 {
		goto cb
	}
	er = eq - 1
	if er != 0 {
		cq = cq + 4
		eq = er
		goto ca
	}
E:
	ag = 0
	goto g
A:
	a6 = el
	a7 = 0
	goto B
b0:
	ek = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	if a5 != 0 {
		cn = ek
		co = a5
		goto bZ
	}
	el = ek
	goto A
b9:
	ag = 1
	goto g
cb:
	ag = 1
	goto g
an:
	a8 = 0
	h7 = m.G1
	if h7 == 2 {
		goto cc
	}
	Y = c
	T = i
	es = a8
	a9 = a8
	et = a8
cd:
	ii = m.G1
	if ii == 2 {
		goto ce
	}
	ba = a8
cf:
	ip = m.G1
	if ip == 0 {
		goto cg
	}
	bb = es
	aw = et
ch:
	ir = m.G1
	if ir == 0 {
		goto ci
	}
	cs = bb
	ct = a9
cj:
	is = m.G1
	ex = 0
	if base.B2i32(is == ex)|base.B2i32(ba == ex) != 0 {
		goto ck
	}
cl:
	bc = cs
	bd = ct
h:
	iu = m.G1
	if iu == 0 {
		goto cm
	}
	be = bc
	bf = bd
cn:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(ba == 1) != 0 {
		goto co
	}
cp:
	iz = m.G1
	if iz == 0 {
		goto cq
	}
	cu = T
	cv = be
cr:
	iB = m.G1
	if iB == 0 {
		goto cs
	}
	cw = cv
ct:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(ba == 2) != 0 {
		goto cu
	}
F:
	iF = m.G1
	if iF == 0 {
		goto cv
	}
G:
	iP = m.G1
	if iP == 1 {
		r = c
		s = i
		t = g
		u = d
		v = cr
		w = D
		x = e
		y = 2
		goto a
	}
	goto ao
cc:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 20
	ib = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(av)))
	id = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(av)+16))
	Y = ic
	T = id
	es = ie
	a9 = ih
	et = ig
	goto cd
i:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = cA
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = Y
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = cz
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 20
	goto G
ce:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ba = io
	goto cf
cg:
	iq = m.G0
	eu = iq - 16
	m.G0 = eu
	bb = base.B2i32(uint32(T) < 3904)
	aw = eu
	goto ch
ci:
	if bb != 0 {
		bc = bb
		bd = a9
		goto h
	}
	ev = T & 14
	if ev != 0 {
		bc = ev
		bd = a9
		goto h
	}
	ax = int32(uint32(T)>>4) - 243
	ew = base.B2i32(9 < uint32(ax))
	if 9 < uint32(ax) {
		bc = ax
		bd = ew
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	cs = ax
	ct = ew
	goto cj
ck:
	ey = 0
	m.StepsLeft = b - 1
	Fn6129(m, Y, ey, 16827037, aw)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		cx = T
		cy = cs
		cz = ct
		cA = ey
		goto i
	}
	goto cl
cm:
	ez = Y + 128
	iv = *(*int32)(unsafe.Add(a, uint32(ez)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv+4)))
	be = ez
	bf = iw
	goto cn
co:
	m.StepsLeft = b - 1
	Fn6219(m, Y, 15527, 16804986, bf, T)
	a = m.M
	b = m.StepsLeft
	eA = 1
	iy = m.G1
	if iy == eA {
		cx = T
		cy = be
		cz = bf
		cA = eA
		goto i
	}
	goto cp
cq:
	iA = *(*int32)(unsafe.Add(a, uint32(be)))
	eB = *(*int32)(unsafe.Add(a, uint32(iA+8)))
	cu = eB
	cv = base.B2i32(eB == 0)
	goto cr
cs:
	if cv != 0 {
		goto F
	}
	iC = *(*int32)(unsafe.Add(a, uint32(Y+144)))
	cw = iC
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn6219(m, Y, 15529, 16896788, cu, cw)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		cx = cu
		cy = cw
		cz = bf
		cA = 2
		goto i
	}
	goto F
cv:
	m.G0 = aw + 16
	goto G
ap:
	iR = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bg = iR
	goto aq
ar:
	m.StepsLeft = b - 1
	iT = Fn5759(m, bg, 26, 32)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		r = c
		s = i
		t = g
		u = d
		v = bg
		w = D
		x = e
		y = 3
		goto a
	}
	k = iT
	goto as
at:
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = fL
	*(*int64)(unsafe.Add(a, uint32(k+12))) = fL
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 6656
	lQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k+12))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(k+4))) = lR
	*(*int32)(unsafe.Add(a, uint32(k+28))) = g
	*(*int32)(unsafe.Add(a, uint32(k+24))) = i
	eC = c + 208
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(k+20))) = eD
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD + 1
	iW = *(*int32)(unsafe.Add(a, uint32(k)))
	iX = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(k))) = iW&32767 | iX<<15
	ac = k
	ad = e
	goto c
au:
	eE = *(*int32)(unsafe.Add(a, uint32(c+128)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eE+4)))
	if eG == 0 {
		eI = eF
		goto H
	}
	cD = eF
	cE = eG
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(cE+12)))
	if 2 <= uint32(bh) {
		goto cx
	}
	if bh != 1 {
		bi = cD
		bj = cE
		goto I
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c+236)))
	m.StepsLeft = b - 1
	i0 = Fn5322(m, J, iZ)
	a = m.M
	b = m.StepsLeft
	ah = i0
j:
	if ah != 0 {
		aE = J
		cR = ah
		bs = az
		goto o
	}
	cH = ah
	goto av
I:
	if uint32(bi) < 2 {
		goto J
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	if eJ <= 0 {
		goto J
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	eK = eJ
	cF = i1
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if J == i2 {
		goto cz
	}
	eL = eK - 1
	if eL != 0 {
		eK = eL
		cF = cF + 4
		goto cy
	}
J:
	if uint32(bj) < 2 {
		goto K
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	if eM <= 0 {
		goto K
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	cG = i3
	eN = eM
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if J == i4 {
		goto cB
	}
	eO = eN - 1
	if eO != 0 {
		cG = cG + 4
		eN = eO
		goto cA
	}
K:
	ah = 0
	goto j
H:
	bi = eI
	bj = 0
	goto I
cx:
	eH = *(*int32)(unsafe.Add(a, uint32(cD+12)))
	if bh != 0 {
		cD = eH
		cE = bh
		goto cw
	}
	eI = eH
	goto H
cz:
	ah = 1
	goto j
cB:
	ah = 1
	goto j
aw:
	bk = 0
	i6 = m.G1
	if i6 == 2 {
		goto cC
	}
	Z = c
	U = J
	eP = bk
	bl = bk
	eQ = bk
cD:
	jg = m.G1
	if jg == 2 {
		goto cE
	}
	bm = bk
cF:
	jn = m.G1
	if jn == 0 {
		goto cG
	}
	bn = eP
	aB = eQ
cH:
	jp = m.G1
	if jp == 0 {
		goto cI
	}
	cI = bn
	cJ = bl
cJ:
	jq = m.G1
	eU = 0
	if base.B2i32(jq == eU)|base.B2i32(bm == eU) != 0 {
		goto cK
	}
cL:
	bo = cI
	bp = cJ
k:
	js = m.G1
	if js == 0 {
		goto cM
	}
	bq = bo
	br = bp
cN:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(bm == 1) != 0 {
		goto cO
	}
cP:
	jx = m.G1
	if jx == 0 {
		goto cQ
	}
	cK = U
	cL = bq
cR:
	jz = m.G1
	if jz == 0 {
		goto cS
	}
	cM = cL
cT:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(bm == 2) != 0 {
		goto cU
	}
L:
	jD = m.G1
	if jD == 0 {
		goto cV
	}
M:
	jN = m.G1
	if jN == 1 {
		r = c
		s = J
		t = g
		u = d
		v = cH
		w = az
		x = e
		y = 4
		goto a
	}
	goto ax
cC:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 20
	ja = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(aA)))
	jc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	je = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	Z = jb
	U = jc
	eP = jd
	bl = jf
	eQ = je
	goto cD
l:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = cQ
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = Z
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = cP
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 20
	goto M
cE:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	bm = jm
	goto cF
cG:
	jo = m.G0
	eR = jo - 16
	m.G0 = eR
	bn = base.B2i32(uint32(U) < 3904)
	aB = eR
	goto cH
cI:
	if bn != 0 {
		bo = bn
		bp = bl
		goto k
	}
	eS = U & 14
	if eS != 0 {
		bo = eS
		bp = bl
		goto k
	}
	aC = int32(uint32(U)>>4) - 243
	eT = base.B2i32(9 < uint32(aC))
	if 9 < uint32(aC) {
		bo = aC
		bp = eT
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	cI = aC
	cJ = eT
	goto cJ
cK:
	eV = 0
	m.StepsLeft = b - 1
	Fn6129(m, Z, eV, 16827037, aB)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		cN = U
		cO = cI
		cP = cJ
		cQ = eV
		goto l
	}
	goto cL
cM:
	eW = Z + 128
	jt = *(*int32)(unsafe.Add(a, uint32(eW)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt+4)))
	bq = eW
	br = ju
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn6219(m, Z, 15527, 16804986, br, U)
	a = m.M
	b = m.StepsLeft
	eX = 1
	jw = m.G1
	if jw == eX {
		cN = U
		cO = bq
		cP = br
		cQ = eX
		goto l
	}
	goto cP
cQ:
	jy = *(*int32)(unsafe.Add(a, uint32(bq)))
	eY = *(*int32)(unsafe.Add(a, uint32(jy+8)))
	cK = eY
	cL = base.B2i32(eY == 0)
	goto cR
cS:
	if cL != 0 {
		goto L
	}
	jA = *(*int32)(unsafe.Add(a, uint32(Z+144)))
	cM = jA
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn6219(m, Z, 15529, 16896788, cK, cM)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		cN = cK
		cO = cM
		cP = br
		cQ = 2
		goto l
	}
	goto L
cV:
	m.G0 = aB + 16
	goto M
ay:
	jP = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bt = jP
	goto az
aA:
	m.StepsLeft = b - 1
	jR = Fn5759(m, bt, 25, 32)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		r = c
		s = aE
		t = g
		u = d
		v = bt
		w = bs
		x = e
		y = 5
		goto a
	}
	l = jR
	goto aB
aC:
	fM = 0
	*(*int64)(unsafe.Add(a, uint32(l+4))) = fM
	*(*int64)(unsafe.Add(a, uint32(l+12))) = fM
	*(*int32)(unsafe.Add(a, uint32(l+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = 6400
	lS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l+12))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l+4))) = lT
	*(*int32)(unsafe.Add(a, uint32(l+28))) = g
	*(*int32)(unsafe.Add(a, uint32(l+24))) = aE
	eZ = c + 208
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(l+20))) = e0
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0 + 1
	jU = *(*int32)(unsafe.Add(a, uint32(l)))
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l))) = jU&32767 | jV<<15
	ac = l
	ad = e
	goto c
aE:
	bv = *(*int32)(unsafe.Add(a, uint32(c+224)))
	jX = base.B2i32(bv&8 == 0)
	if bv&8 == 0 {
		aK = c
		bN = bu
		bO = g
		ak = d
		fu = jX
		bP = bv
		bQ = e
		db = h
		goto aW
	}
	E = c
	N = bu
	O = g
	F = d
	G = 16791147
	P = bv
	Q = e
	R = h
	goto b
aG:
	by = 0
	jZ = m.G0
	cS = jZ - 16
	if 174 < uint32(aF) {
		goto cW
	}
	aG = aF
cX:
	if aG == 0 {
		cW = by
		goto N
	}
	j0 = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(j0) <= uint32(aG) {
		cW = by
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = cT
	e3 = cT + 20
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(cT+16))))
	if j1&1 == 0 {
		goto cY
	}
	cU = e3
cZ:
	e4 = int32(uint32(aG) >> 9)
	j3 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if uint32(j3) <= uint32(e4) {
		bz = by
		goto O
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(j4+e4<<2)))
	if cV == 0 {
		bz = by
		goto O
	}
	e5 = cV + 20
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(cV+16))))
	if j5&1 != 0 {
		goto c0
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = j6
c1:
	bz = e6 + aG&511<<3 + 8
O:
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = cS + 12
	if bz == 0 {
		goto c2
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	cW = j7
N:
	cX = cW
c3:
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	bA = cX
	goto aH
cW:
	aG = int32(uint32(aF) >> 4)
	goto cX
cY:
	j2 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cU = j2
	goto cZ
c0:
	e6 = e5
	goto c1
c2:
	cX = 0
	goto c3
aI:
	aa = 0
	j9 = m.G1
	if j9 == 2 {
		goto c4
	}
	B = c
	aH = aa
	cY = 16796038
	bB = e
	cZ = aa
	e7 = aa
	e8 = aa
	e9 = aa
	c0 = aa
c5:
	kn = m.G1
	if kn == 2 {
		goto c6
	}
	c1 = aa
c7:
	ku = m.G1
	if ku == 0 {
		goto c8
	}
	bC = aH
	bD = e7
	c2 = e8
	c3 = e9
c9:
	kB = m.G1
	fd = 0
	if base.B2i32(kB == fd)|base.B2i32(c1 == fd) != 0 {
		goto da
	}
	fe = bC
db:
	kE = m.G1
	if kE == 0 {
		goto dc
	}
	bE = B
	c4 = fe
	c5 = cZ
	c6 = c0
dd:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(c1 == 1) != 0 {
		goto de
	}
	fi = bE
df:
	kN = m.G1
	if kN == 0 {
		goto dg
	}
P:
	kX = m.G1
	if kX == 1 {
		r = c
		s = bA
		t = g
		u = d
		v = bw
		w = bx
		x = e
		y = 6
		goto a
	}
	goto aJ
c4:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 36
	kd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(kd)))
	ke = *(*int32)(unsafe.Add(a, uint32(K)))
	kf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ki = *(*int32)(unsafe.Add(a, uint32(K)+20))
	kj = *(*int32)(unsafe.Add(a, uint32(K)+24))
	kk = *(*int32)(unsafe.Add(a, uint32(K)+28))
	kl = *(*int32)(unsafe.Add(a, uint32(K)+32))
	km = *(*int32)(unsafe.Add(a, uint32(K)+4))
	B = ke
	aH = km
	cY = kf
	bB = kg
	cZ = kh
	e7 = ki
	e8 = kj
	e9 = kk
	c0 = kl
	goto c5
Q:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = fn
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = fj
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = fl
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = c2
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = c3
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = fm
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 36
	goto P
c6:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	c1 = kt
	goto c7
c8:
	kv = m.G0
	fa = kv - 16
	m.G0 = fa
	if aH != 0 {
		goto dh
	}
	kx = *(*int32)(unsafe.Add(a, uint32(B+40)))
	ky = *(*int32)(unsafe.Add(a, uint32(B+36)))
	fb = kx - ky
	fc = B + 144
di:
	kz = *(*int32)(unsafe.Add(a, uint32(fc)))
	kA = *(*int32)(unsafe.Add(a, uint32(B+180)))
	bC = kA
	bD = fa
	c2 = fb
	c3 = kz
	goto c9
dh:
	kw = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	fb = kw
	fc = aH + 8
	goto di
da:
	m.StepsLeft = b - 1
	kC = Fn4924(m, bC)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		fj = B
		fk = bC
		fl = cZ
		fm = c0
		fn = 0
		goto Q
	}
	fe = kC
	goto db
dc:
	ff = B + 240
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(ff))))
	kG = kF | 4096
	*(*uint16)(unsafe.Add(a, uint32(ff))) = uint16(kG)
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bB
	fg = B + 260
	kH = *(*int32)(unsafe.Add(a, uint32(fg)))
	kI = *(*int32)(unsafe.Add(a, uint32(B+152)))
	kJ = *(*int32)(unsafe.Add(a, uint32(B+156)))
	bE = kJ
	c4 = fg
	c5 = kH
	c6 = kI
	goto dd
de:
	m.StepsLeft = b - 1
	kL = Fn3886(m, c5, c6, c3, c2, bE, cY, bB)
	a = m.M
	b = m.StepsLeft
	fh = 1
	kM = m.G1
	if kM == fh {
		fj = bE
		fk = c4
		fl = c5
		fm = c6
		fn = fh
		goto Q
	}
	fi = kL
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fi
	m.G0 = bD + 16
	goto P
aL:
	k0 = *(*int32)(unsafe.Add(a, uint32(aI+204)))
	bI = k0
	goto aM
aN:
	m.StepsLeft = b - 1
	k2 = Fn5759(m, bI, 27, 32)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		r = aI
		s = bF
		t = bG
		u = ai
		v = bI
		w = c7
		x = bH
		y = 7
		goto a
	}
	n = k2
	goto aO
aP:
	fN = 0
	*(*int64)(unsafe.Add(a, uint32(n+4))) = fN
	*(*int64)(unsafe.Add(a, uint32(n+12))) = fN
	*(*int32)(unsafe.Add(a, uint32(n+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = 6912
	lU = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(n+12))) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(n+4))) = lV
	*(*int32)(unsafe.Add(a, uint32(n+28))) = bG
	*(*int32)(unsafe.Add(a, uint32(n+24))) = bF
	fp = aI + 208
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(n+20))) = fq
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(n)))
	k6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(n))) = k5&32767 | k6<<15
	ac = n
	ad = bH
	goto c
aR:
	k8 = *(*int32)(unsafe.Add(a, uint32(aJ+204)))
	bM = k8
	goto aS
aT:
	m.StepsLeft = b - 1
	la = Fn5759(m, bM, 28, 32)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		r = aJ
		s = bJ
		t = bK
		u = aj
		v = bM
		w = c9
		x = bL
		y = 8
		goto a
	}
	o = la
	goto aU
aV:
	fO = 0
	*(*int64)(unsafe.Add(a, uint32(o+4))) = fO
	*(*int64)(unsafe.Add(a, uint32(o+12))) = fO
	*(*int32)(unsafe.Add(a, uint32(o+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = 7168
	lW = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(o+12))) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(o+4))) = lX
	*(*int32)(unsafe.Add(a, uint32(o+28))) = bK
	*(*int32)(unsafe.Add(a, uint32(o+24))) = bJ
	fs = aJ + 208
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(o+20))) = ft
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft + 1
	ld = *(*int32)(unsafe.Add(a, uint32(o)))
	le = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ld&32767 | le<<15
	ac = o
	ad = bL
	goto c
aX:
	lg = *(*int32)(unsafe.Add(a, uint32(aK+204)))
	bR = lg
	goto aY
aZ:
	m.StepsLeft = b - 1
	li = Fn5759(m, bR, 29, 40)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		r = aK
		s = bN
		t = bO
		u = ak
		v = bR
		w = bP
		x = bQ
		y = 9
		goto a
	}
	j = li
	goto a0
a1:
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = fP
	*(*int64)(unsafe.Add(a, uint32(j+12))) = fP
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 7424
	lY = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = lZ
	*(*int32)(unsafe.Add(a, uint32(j+36))) = int32(uint32(bP)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(j+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+28))) = bO
	*(*int32)(unsafe.Add(a, uint32(j+24))) = bN
	fv = aK + 208
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = fw
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw + 1
	ll = *(*int32)(unsafe.Add(a, uint32(j)))
	lm = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ll&32767 | lm<<15
	ac = j
	ad = bQ
	goto c
a3:
	lo = *(*int32)(unsafe.Add(a, uint32(aL+204)))
	bV = lo
	goto a4
a5:
	m.StepsLeft = b - 1
	lq = Fn5759(m, bV, 30, 32)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		r = aL
		s = bS
		t = bT
		u = al
		v = bV
		w = dc
		x = bU
		y = 10
		goto a
	}
	p = lq
	goto a6
a7:
	fQ = 0
	*(*int64)(unsafe.Add(a, uint32(p+4))) = fQ
	*(*int64)(unsafe.Add(a, uint32(p+12))) = fQ
	*(*int32)(unsafe.Add(a, uint32(p+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = 7680
	l4 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(p+12))) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(p+4))) = l5
	*(*int32)(unsafe.Add(a, uint32(p+28))) = bT
	*(*int32)(unsafe.Add(a, uint32(p+24))) = bS
	fy = aL + 208
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(p+20))) = fz
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz + 1
	lt = *(*int32)(unsafe.Add(a, uint32(p)))
	lu = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p))) = lt&32767 | lu<<15
	ac = p
	ad = bU
	goto c
a9:
	fI = fE
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn6110(m, E, F, G)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		r = E
		s = N
		t = O
		u = F
		v = G
		w = P
		x = Q
		y = 11
		goto a
	}
	goto bc
bd:
	lz = *(*int32)(unsafe.Add(a, uint32(ab+204)))
	de = lz
	goto be
bf:
	m.StepsLeft = b - 1
	lB = Fn5759(m, de, 108, 24)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		r = ab
		s = de
		t = aN
		u = V
		v = am
		w = aO
		x = an
		y = 12
		goto a
	}
	C = lB
	goto bg
bh:
	fR = 0
	*(*int64)(unsafe.Add(a, uint32(C+4))) = fR
	*(*int64)(unsafe.Add(a, uint32(C+12))) = fR
	*(*int32)(unsafe.Add(a, uint32(C+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = 27648
	l6 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(C+12))) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(C+4))) = l7
	fJ = ab + 208
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(C+20))) = fK
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK + 1
	lE = *(*int32)(unsafe.Add(a, uint32(C)))
	lF = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(C))) = lE&32767 | lF<<15
	goto bi
bj:
	m.G0 = ad + 32
	m.StepsLeft = b
	return ac
}
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, fm, fn, fo, fp, fq, R, fr, fs, ft, fu, fv, fw, k, bO, i int32
	var de, bP, df, fx, fy, fz, fA, fB, fC, fD, J, fE, dg, aO, ai, aj int32
	var d, fF, dh, bQ, fG, fH, fI, fJ, fK, aP, fL, fM, fN, fO, aQ, ak int32
	var bR, bS, fP, fQ, fR, fS, fT, fU, fV, al, fW, di, fX, fY, E, fZ int32
	var f0, bT, am, f1, f2, f3, aR, f4, dj, f5, f6, an, f7, f8, f9, bU int32
	var ga, dk, gb, gc, gd, ge, aS, aT, aU, aV, gf, gg, gh, gi, gj, gk int32
	var aW, gl, gm, gn, dl, gp, S, gq, gr, gs, aX, gt, bV, gu, gv, gw int32
	var gx, gy, bW, gz, gA, gB, bX, dm, bY, gC, gD, gE, gF, gG, gH, gI int32
	var ao, gJ, gK, ap, aY, bZ, gL, dn, do, gM, gN, aq, gO, ar, gP, b0 int32
	var b1, gQ, dp, gR, gS, K, gT, gU, gV, gW, gX, as, gY, gZ, g0, dq int32
	var g1, aZ, a0, a1, g2, g3, g4, g5, g6, g7, b2, g8, g9, ha, dr, ds int32
	var hb, b3, hc, dt, T, hd, a2, he, du, hf, hg, at, hh, dv, hi, b4 int32
	var hj, dw, hk, dx, hl, a3, F, hm, dy, hn, ho, a4, hp, au, hq, hr int32
	var a5, hs, ht, hu, hv, hw, hx, l, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, dz, p, dA, dB, dC, c, dD, e, dE, b5, q, dF int32
	var hK, hL, hM, hN, hO, hP, hQ, n, hR, hS, a6, B, av, b6, dG, a7 int32
	var hT, dH, b7, hU, b8, hV, dI, hW, hX, dJ, a8, a9, ba, dK, dL, b9 int32
	var ca, cb, cc, f, D, aw, cd, ce, hY, bb, dM, hZ, h0, h1, dN, dO int32
	var dP, dQ, ax, r, g, h2, dR, bc, h3, dS, ay, h4, h5, h6, h7, h8 int32
	var L, h9, ia, ib, ic, id, ie, ig, cf, az, cg, dT, dU, bd, be, ih int32
	var ii, ij, ik, il, im, in, bf, io, ip, dV, bg, bh, iq, ir, bi, is int32
	var dW, dX, it, iu, aA, iv, dY, bj, iw, dZ, ix, d0, iy, U, iz, d1 int32
	var iA, d2, ch, ci, iB, iC, iD, cj, iE, ck, cl, cm, cn, co, iF, iG int32
	var iH, iI, iJ, iK, N, iL, iM, iN, d3, iO, d4, O, d5, iP, d6, bk int32
	var C, iQ, d7, iR, iS, iT, iU, iV, d8, iW, iX, cp, cq, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, d9, ea, i6, i7, bl, i8, eb, i9, ja, V, jb int32
	var jc, jd, je, jf, jg, jh, ec, ji, jj, jk, ed, ee, jl, aB, jm, bm int32
	var jn, jo, jp, aC, jq, jr, js, jt, ju, jv, W, jw, jx, jy, jz, jA int32
	var jB, bn, cr, cs, ct, cu, cv, jC, jD, jE, jF, jG, jH, jI, jJ, ef int32
	var cw, jK, jL, eg, jM, jN, jO, jP, jQ, jR, jS, X, jT, jU, jV, eh int32
	var jW, cx, jX, aD, bo, jY, ei, jZ, j0, j1, j2, j3, cy, j4, j5, j6 int32
	var bp, P, ej, j7, j8, j9, ka, kb, kc, kd, bq, ke, kf, cz, j, kg int32
	var ek, cA, kh, el, ki, kj, br, kk, kl, km, bs, kn, ko, em, kp, cB int32
	var kq, bt, cC, kr, ks, kt, en, ku, cD, cE, cF, kv, kw, kx, ky, kz int32
	var kA, cG, kB, kC, kD, eo, kE, Y, kF, aE, kG, kH, kI, kJ, kK, G int32
	var kL, kM, kN, kO, kP, kQ, kR, kS, aF, cH, bu, cI, cJ, cK, cL, cM int32
	var kT, kU, kV, kW, kX, kY, kZ, aG, k0, ep, k1, k2, cN, k3, eq, k4 int32
	var aH, Z, aI, k5, k6, er, bv, k7, k8, es, k9, bw, la, lb, lc, cO int32
	var ld, cP, le, lf, et, lg, bx, by, bz, bA, lh, li, lj, lk, ll, lm int32
	var H, ln, lo, lp, eu, lq, ev, aJ, ew, bB, lr, ex, bC, ls, ey, ez int32
	var eA, lt, cQ, lu, lv, lw, lx, bD, Q, ly, lz, lA, I, lB, cR, aK int32
	var bE, lC, cS, cT, lD, lE, cU, lF, eB, eC, eD, eE, aL, cV, aM, lG int32
	var lH, lI, lJ, eF, lK, lL, eG, cW, bF, bG, bH, lM, lN, bI, lO, lP int32
	var lQ, eH, lR, lS, eI, cX, eJ, eK, eL, eM, eN, eO, eP, lT, eQ, cY int32
	var eR, eS, eT, eU, eV, eW, lU, eX, lV, lW, lX, lY, lZ, eY, l3, l4 int32
	var cZ, eZ, l5, l6, l7, l8, l9, ma, mb, e0, mc, md, bJ, me, c0, c1 int32
	var mf, e1, mg, mh, mi, mj, mk, ml, mm, mn, e2, mo, mp, mq, mr, ms int32
	var s, t, u, v, w, x, y, z, A, mt, mu, mv, mw, mx, my, o int32
	var mz, mA, mB, e3, mC, e4, mD, mE, e5, mF, c2, mG, e6, mH, e7, mI int32
	var e8, e9, fa, bK, bL, mJ, bM, mK, c3, c4, mL, mM, c5, mN, c6, fb int32
	var fc, fd, aN, fe, mO, mP, ff, c7, mQ, mR, mS, mT, mU, mV, c8, mW int32
	var mX, mY, bN, c9, da, mZ, m0, m1, m2, m3, m4, m5, db, m6, fg, m7 int32
	var m8, dc, m9, fh, na, nb, fi, fj, nc, nd, ne, nf, ng, nh, dd, ni int32
	var nj, nk, nl, nm, aa, ab, ac, ad, ae, af, ag, nn, no, np, nq, nr int32
	var ns, ah, nt, nu, nv int32
	var fk, fl int64
	_, _ = lb, lP
	h = 0
	fm = m.G1
	if fm == 2 {
		goto C
	}
	k = l0
	bO = l1
	i = l2
	de = h
	bP = h
	df = h
D:
	fx = m.G1
	if fx == 2 {
		goto E
	}
	J = h
F:
	fE = m.G1
	if fE == 0 {
		goto G
	}
	ai = bO
	aj = de
	d = df
H:
	fF = m.G1
	dh = 0
	if base.B2i32(fF == dh)|base.B2i32(J == dh) != 0 {
		goto I
	}
	S = bP
J:
	gq = m.G1
	if gq == 0 {
		goto K
	}
L:
	gr = m.G1
	if gr == 0 {
		goto M
	}
	aX = ai
N:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(J == 1) != 0 {
		goto O
	}
	b3 = S
P:
	hc = m.G1
	if hc == 0 {
		goto Q
	}
R:
	dt = aX
	T = b3
S:
	hd = m.G1
	if hd != 0 {
		goto T
	}
	a2 = base.B2i32(4294967152 <= uint32(T-4048))
U:
	he = m.G1
	if he == 0 {
		goto V
	}
	a3 = a2
	F = aj
W:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(J == 2) != 0 {
		goto X
	}
	a4 = a3
Y:
	hp = m.G1
	if hp != 0 {
		goto Z
	}
	au = base.B2i32(a4 == 0)
aa:
	hq = m.G1
	if hq == 0 {
		goto ab
	}
	a5 = a4
ac:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(J == 3) != 0 {
		goto ad
	}
	e4 = a5
ae:
	mD = m.G1
	if mD != 0 {
		goto af
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if mE == 3 {
		goto ag
	}
	e6 = F
ah:
	mH = *(*int32)(unsafe.Add(a, uint32(e6+8)))
	e7 = mH + 4
	mI = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = e7
	e9 = mI
ai:
	fa = e8
	bK = e4
	bL = e9
aj:
	mJ = m.G1
	if mJ == 0 {
		goto ak
	}
	bM = fa
al:
	mK = m.G1
	if mK == 0 {
		goto am
	}
	c4 = bM
an:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(J == 4) != 0 {
		goto ao
	}
ap:
	c5 = c4
j:
	mN = m.G1
	if mN == 0 {
		goto aq
	}
	c6 = c5
	fb = bK
	fc = i
	fd = bL
	aN = au
	fe = d
ar:
	mO = m.G1
	if mO == 0 {
		goto as
	}
	c7 = fb
at:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(J == 5) != 0 {
		goto au
	}
av:
	nm = m.G1
	if nm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 24
	fq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	fs = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(R)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(R)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k = fr
	bO = fw
	i = fs
	de = ft
	bP = fv
	df = fu
	goto D
b:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = ag
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aa
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ae
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 24
	m.StepsLeft = b
	return 0
E:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	J = fD
	goto F
G:
	dg = m.G0
	aO = dg - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bO
	ai = aO + 12
	aj = dg
	d = aO
	goto H
I:
	bQ = 0
	fG = m.G1
	if fG == 2 {
		goto ax
	}
	aQ = k
	ak = ai
	bR = bQ
	bS = bQ
ay:
	fP = m.G1
	if fP == 2 {
		goto az
	}
	al = bQ
aA:
	fW = m.G1
	di = 0
	if base.B2i32(fW == di)|base.B2i32(al == di) != 0 {
		goto aB
	}
	E = bR
aC:
	fZ = m.G1
	if fZ == 0 {
		goto aD
	}
	bT = ak
	am = bS
aE:
	f1 = m.G1
	if f1 == 0 {
		goto aF
	}
	aR = bT
aG:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(al == 1) != 0 {
		goto aH
	}
aI:
	f6 = m.G1
	if f6 == 0 {
		goto aJ
	}
	an = aR
aK:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(al == 2) != 0 {
		goto aL
	}
	bU = am
aM:
	ga = m.G1
	if bU != 0 {
		goto aN
	}
	dk = 1
aO:
	if dk == 0 {
		goto k
	}
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(al == 3) != 0 {
		goto aP
	}
aQ:
	gd = m.G1
	if gd == 0 {
		goto aR
	}
k:
	ge = m.G1
	if ge == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gp = m.G1
	if gp == 1 {
		aa = k
		ab = ai
		ac = i
		ad = aj
		ae = bP
		af = d
		ag = 0
		goto b
	}
	S = dl
	goto J
ax:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 16
	fK = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(aP)))
	fM = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = fL
	ak = fO
	bR = fM
	bS = fN
	goto ay
c:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = aV
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aU
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 16
	dl = 0
	goto l
az:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	al = fV
	goto aA
aB:
	m.StepsLeft = b - 1
	fX = Fn7847(m, ak)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		aS = ak
		aT = bR
		aU = bS
		aV = 0
		goto c
	}
	E = fX
	goto aC
aD:
	f0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	bT = f0
	am = base.B2i32(E == 0)
	goto aE
aF:
	if am != 0 {
		an = bT
		goto aK
	}
	m.StepsLeft = b - 1
	f2 = Fn7844(m, E)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	f3 = Fn3904(m, E)
	a = m.M
	b = m.StepsLeft
	aR = f3
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn6054(m, 16819574, aQ, aR)
	a = m.M
	b = m.StepsLeft
	dj = 1
	f5 = m.G1
	if f5 == dj {
		aS = aR
		aT = E
		aU = am
		aV = dj
		goto c
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	f8 = Fn7857(m, an)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		aS = an
		aT = E
		aU = am
		aV = 2
		goto c
	}
	bU = f8
	goto aM
aN:
	dk = ga
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn6054(m, 16819574, aQ, an)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		aS = an
		aT = E
		aU = bU
		aV = 3
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dl = E
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	goto L
M:
	if S != 0 {
		dt = ai
		T = S
		goto S
	}
	gs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = gs
	goto N
O:
	bV = 0
	gu = m.G1
	if gu == 2 {
		goto aT
	}
	bX = aX
	dm = bV
	bY = bV
aU:
	gC = m.G1
	if gC == 2 {
		goto aV
	}
	ao = bV
aW:
	gJ = m.G1
	if gJ == 0 {
		goto aX
	}
	aY = bX
	bZ = dm
aY:
	gL = m.G1
	dn = 0
	if base.B2i32(gL == dn)|base.B2i32(ao == dn) != 0 {
		goto aZ
	}
	aq = aY
a0:
	gO = m.G1
	if gO != 0 {
		goto a1
	}
	ar = base.B2i32(aq&1 == 0)
a2:
	gP = m.G1
	if gP == 0 {
		goto a3
	}
	b1 = aq
a4:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(ao == 1) != 0 {
		goto a5
	}
a6:
	gS = m.G1
	if gS == 0 {
		goto a7
	}
	K = b1
a8:
	gT = m.G1
	if gT == 0 {
		goto a9
	}
ba:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(ao == 2) != 0 {
		goto bb
	}
bc:
	gX = m.G1
	if gX == 0 {
		goto bd
	}
	as = K
m:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(ao == 3) != 0 {
		goto be
	}
	dq = as
bf:
	g1 = m.G1
	if g1 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ds = 1
	hb = m.G1
	if hb == ds {
		aa = k
		ab = aX
		ac = i
		ad = aj
		ae = S
		af = d
		ag = ds
		goto b
	}
	b3 = dr
	goto P
aT:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 12
	gy = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bW)))
	gA = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = gz
	dm = gB
	bY = gA
	goto aU
d:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = a1
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = a0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	dr = 0
	goto n
aV:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	ao = gI
	goto aW
aX:
	gK = m.G0
	ap = gK - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	aY = ap + 8 | 1
	bZ = ap
	goto aY
aZ:
	do = 0
	m.StepsLeft = b - 1
	gM = Fn7403(m, 18695752, aY, do)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		aZ = aY
		a0 = bY
		a1 = do
		goto d
	}
	aq = gM
	goto a0
a1:
	ar = bY
	goto a2
a3:
	if ar != 0 {
		K = aq
		goto a8
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aq&-2)))
	if b0&255 == 14 {
		as = b0
		goto m
	}
	b1 = b0
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3907(m, 16846182, 0)
	a = m.M
	b = m.StepsLeft
	dp = 1
	gR = m.G1
	if gR == dp {
		aZ = b1
		a0 = ar
		a1 = dp
		goto d
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if K == 0 {
		goto o
	}
	if K&2 != 0 {
		goto o
	}
	gU = *(*int32)(unsafe.Add(a, uint32(K)))
	if gU&31 == 20 {
		as = K
		goto m
	}
o:
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3907(m, 16846182, 0)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		aZ = K
		a0 = ar
		a1 = 2
		goto d
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	gZ = Fn7822(m, as)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		aZ = as
		a0 = ar
		a1 = 3
		goto d
	}
	dq = gZ
	goto bf
bg:
	m.G0 = bZ + 16
	dr = dq
	goto n
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b3
	goto R
T:
	a2 = dt
	goto U
V:
	if a2 != 0 {
		c6 = k
		fb = a2
		fc = i
		fd = aj
		aN = T
		fe = d
		goto ar
	}
	du = k + 20
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if hf&1 == 0 {
		goto bh
	}
	at = du
bi:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if hh == 3 {
		goto bj
	}
	dw = at
bk:
	hk = *(*int32)(unsafe.Add(a, uint32(dw+8)))
	dx = 4
	hl = *(*int32)(unsafe.Add(a, uint32(hk+dx)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hl
	a3 = d + dx
	F = at
	goto W
bh:
	hg = *(*int32)(unsafe.Add(a, uint32(du)))
	at = hg
	goto bi
bj:
	dv = at
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(hi+20)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if hj == 3 {
		dv = b4
		goto bl
	}
	dw = b4
	goto bk
X:
	dy = 1
	m.StepsLeft = b - 1
	hn = Fn6419(m, a3, T, dy)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == dy {
		aa = k
		ab = a3
		ac = i
		ad = F
		ae = T
		af = d
		ag = 2
		goto b
	}
	a4 = hn
	goto Y
Z:
	au = T
	goto aa
ab:
	if au != 0 {
		a5 = d + 8
		goto ac
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fa = k
	bK = a4
	bL = hr
	goto aj
ad:
	ht = m.G1
	if ht == 2 {
		goto bm
	}
	dz = h
	p = 1
	dA = h
	dB = h
	dC = h
	c = F
	dD = h
	e = k
	dE = h
	b5 = h
	q = a5
	dF = h
bn:
	hK = m.G1
	if hK == 2 {
		goto bo
	}
	n = h
bp:
	hR = m.G1
	if hR == 0 {
		goto bq
	}
	b9 = 0
	ca = dz
	cb = dA
	cc = dB
	f = dC
	D = dD
	aw = dE
	cd = b5
	ce = dF
br:
	hY = m.G1
	if hY == 0 {
		goto bs
	}
	dQ = b9
	ax = ca
	r = cb
	g = cd
bt:
	h2 = m.G1
	if h2 == 0 {
		goto bu
	}
	bc = aw
bv:
	h3 = m.G1
	dS = 0
	if base.B2i32(h3 == dS)|base.B2i32(n == dS) != 0 {
		goto bw
	}
	d4 = ax
bx:
	O = d4
	d5 = bc
by:
	iP = m.G1
	if iP == 0 {
		goto bz
	}
	bk = p
	C = d5
bA:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(n == 1) != 0 {
		goto bB
	}
	aB = O
bC:
	jm = m.G1
	if jm != 0 {
		goto bD
	}
	bm = base.B2i32(r == 0)
bE:
	jn = m.G1
	if jn == 0 {
		goto bF
	}
	aC = bm
bG:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(n == 2) != 0 {
		goto bH
	}
	cx = aB
bI:
	jX = m.G1
	if jX == 0 {
		aJ = cx
		ew = aC
		bB = r
		goto bJ
	}
	aD = cx
	bo = aC
bK:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(n == 3) != 0 {
		goto bL
	}
	Y = r
bM:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(n == 4) != 0 {
		goto bN
	}
	ev = aD
bO:
	aJ = ev
	ew = bo
	bB = Y
bJ:
	lr = m.G1
	if lr == 0 {
		goto bP
	}
	cQ = ew
bQ:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(n == 5) != 0 {
		goto bR
	}
bS:
	lw = m.G1
	if lw == 0 {
		goto bT
	}
	bD = cQ
	Q = q
bU:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(n == 6) != 0 {
		goto bV
	}
	I = bB
bW:
	lB = m.G1
	if lB == 0 {
		goto bX
	}
	aK = aJ
	bE = bD
bY:
	lC = m.G1
	if lC == 0 {
		goto bZ
	}
	cT = bE
b0:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(n == 7) != 0 {
		goto b1
	}
b2:
	cU = cT
p:
	lF = m.G1
	if lF == 0 {
		goto b3
	}
	aL = aK
	cV = cU
	aM = c
b4:
	lG = m.G1
	if lG == 0 {
		goto b5
	}
b6:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(n == 8) != 0 {
		goto b7
	}
f:
	lJ = m.G1
	if lJ == 0 {
		goto b8
	}
	cW = aL
	bF = cV
	bG = e
	bH = C
b9:
	lM = m.G1
	if lM == 0 {
		goto ca
	}
	bI = bG
cb:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(n == 9) != 0 {
		goto cc
	}
cd:
	eH = bI
ce:
	lR = m.G1
	if lR == 0 {
		goto cf
	}
	eI = cW
cg:
	cX = eI
	eJ = bF
	eK = I
	eL = aM
	eM = eH
	eN = bH
	eO = g
	eP = Q
ch:
	lT = m.G1
	if lT == 0 {
		goto ci
	}
	eQ = cX
	cY = eJ
	eR = eK
	eS = eL
	eT = eM
	eU = eN
	eV = eO
	eW = eP
cj:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(n == 10) != 0 {
		goto ck
	}
cl:
	ms = m.G1
	if ms == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mC = m.G1
	if mC == 1 {
		aa = k
		ab = a5
		ac = i
		ad = F
		ae = au
		af = d
		ag = 3
		goto b
	}
	e4 = e3
	goto ae
bm:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 48
	hx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(l)))
	hz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(l)+24))
	hF = *(*int32)(unsafe.Add(a, uint32(l)+28))
	hG = *(*int32)(unsafe.Add(a, uint32(l)+32))
	hH = *(*int32)(unsafe.Add(a, uint32(l)+36))
	hI = *(*int32)(unsafe.Add(a, uint32(l)+40))
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+44))
	dz = hC
	p = hA
	dA = hD
	dB = hJ
	dC = hE
	c = hz
	dD = hF
	e = hy
	dE = hG
	b5 = hH
	q = hB
	dF = hI
	goto bn
a:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = A
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 4
	my = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = cc
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 48
	e3 = 0
	goto q
bo:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	n = hQ
	goto bp
bq:
	hS = m.G0
	a6 = hS - 48
	m.G0 = a6
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	b6 = 0
	dG = base.B2i32(B&3 == b6) & base.B2i32(B != b6)
	if dG&base.B2i32(av&31 == 5) == b6 {
		goto cn
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if hX != 0 {
		goto co
	}
	dJ = B
cp:
	a8 = b5
	a9 = B
	ba = dJ
g:
	dK = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dK
	dL = 0
	b9 = base.B2i32(p < dL)
	ca = dL
	cb = av
	cc = ba
	f = a6
	D = dK
	aw = a6
	cd = a8
	ce = a9
	goto br
cn:
	a7 = av & 8192
	if a7 != 0 {
		goto cq
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B+20)))
	dH = hT
cr:
	b7 = *(*int32)(unsafe.Add(a, uint32(dH)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if hU != 0 {
		a8 = a7
		a9 = b7
		ba = 2
		goto g
	}
	if dG != 0 {
		goto cs
	}
	b8 = a7
ct:
	if b8 != 0 {
		goto cu
	}
	hV = *(*int32)(unsafe.Add(a, uint32(B+20)))
	dI = hV
cv:
	hW = *(*int32)(unsafe.Add(a, uint32(dI+4)))
	a8 = b8
	a9 = b7
	ba = hW
	goto g
cq:
	dH = B + 12
	goto cr
cs:
	if av&31 == 5 {
		a8 = a7
		a9 = b7
		ba = B
		goto g
	}
	b8 = av & 8192
	goto ct
cu:
	dI = B + 12
	goto cv
co:
	dJ = 2
	goto cp
bs:
	if b9 != 0 {
		cX = ca
		eJ = p
		eK = cb
		eL = c
		eM = e
		eN = aw
		eO = cd
		eP = q
		goto ch
	}
	bb = c
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if dM != 3 {
		goto cx
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0+20)))
	bb = h1
	goto cw
r:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	dO = p << 2
	dP = dO + 4
	dQ = base.B2i32(1023 < uint32(dP))
	ax = dP
	r = dN
	g = dO
	goto bt
cy:
	dN = 0
	goto r
cx:
	switch dM - 1 {
	case 0, 1:
		goto cy
	default:
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	dN = hZ
	goto r
bu:
	if dQ != 0 {
		bc = f + 4
		goto bv
	}
	dR = aw - (ax+15)&-16
	m.G0 = dR
	O = dR
	d5 = aw
	goto by
bw:
	ay = 0
	h4 = m.G1
	if h4 == 2 {
		goto cz
	}
	cf = bc
	az = ax
	cg = 1
	dT = ay
	dU = ay
	bd = ay
	be = ay
cA:
	ih = m.G1
	if ih == 2 {
		goto cB
	}
	bf = ay
cC:
	io = m.G1
	if io == 0 {
		goto cD
	}
	bg = dT
	bh = dU
cE:
	iq = m.G1
	if iq == 0 {
		goto cF
	}
	bi = cf
cG:
	is = m.G1
	dW = 0
	if base.B2i32(is == dW)|base.B2i32(bf == dW) != 0 {
		goto cH
	}
cI:
	iu = m.G1
	if iu == 0 {
		goto cJ
	}
	aA = bi
cK:
	iv = m.G1
	if iv == 0 {
		goto cL
	}
	bj = bg
cM:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(bf == 1) != 0 {
		goto cN
	}
	U = bj
cO:
	iz = m.G1
	if iz == 0 {
		goto cP
	}
	ch = bd
	ci = be
cQ:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(bf == 2) != 0 {
		goto cR
	}
	cj = aA
cS:
	iE = m.G1
	if iE == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iO = m.G1
	if iO == 1 {
		s = ax
		t = p
		u = r
		v = c
		w = e
		x = bc
		y = g
		z = q
		A = 0
		goto a
	}
	d4 = d3
	goto bx
cz:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 28
	h8 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ia = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(L)+16))
	id = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(L)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cf = h9
	az = ig
	cg = ia
	dT = ib
	dU = ic
	bd = id
	be = ie
	goto cA
h:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = co
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = cn
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 28
	d3 = 0
	goto s
cB:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	bf = in
	goto cC
cD:
	ip = m.G0
	dV = ip - 16
	m.G0 = dV
	bg = base.B2i32(0 <= az)
	bh = dV
	goto cE
cF:
	if bg != 0 {
		aA = cf
		goto cK
	}
	ir = *(*int32)(unsafe.Add(a, _consts[11]))
	bi = ir
	goto cG
cH:
	dX = 0
	m.StepsLeft = b - 1
	Fn3887(m, bi, 16963171, dX)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		ck = bi
		cl = bg
		cm = bd
		cn = be
		co = dX
		goto h
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	dY = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = dY
	bj = dY
	goto cM
cN:
	dZ = 0
	m.StepsLeft = b - 1
	ix = Fn4353(m, bj, dZ, 32794, 1610612736, dZ, 16)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	iy = m.G1
	if iy == d0 {
		ck = aA
		cl = bj
		cm = bd
		cn = be
		co = d0
		goto h
	}
	U = ix
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	d1 = U + 12
	iA = 0
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(iA)
	d2 = U + 4
	*(*int64)(unsafe.Add(a, uint32(d2))) = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = U
	ch = d1
	ci = d2
	goto cQ
cR:
	m.StepsLeft = b - 1
	iC = Fn4485(m, az)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		ck = aA
		cl = U
		cm = ch
		cn = ci
		co = 2
		goto h
	}
	cj = iC
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(U+8))) = az
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(cg)
	m.G0 = bh + 16
	d3 = cj
	goto s
bz:
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	d6 = base.B2i32(1073741824 <= uint32(p))
	if 1073741824 <= uint32(p) {
		eQ = O
		cY = p
		eR = r
		eS = c
		eT = e
		eU = d6
		eV = g
		eW = q
		goto cj
	}
	if p == 0 {
		goto t
	}
	if g == 0 {
		goto t
	}
	base.MemoryCopy(m, O+4, q, g)
t:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(f+12))) = fk
	*(*int64)(unsafe.Add(a, uint32(f+20))) = fk
	*(*int32)(unsafe.Add(a, uint32(f+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	bk = f + 8
	C = d6
	goto bA
bB:
	d7 = 0
	iR = m.G1
	if iR == 2 {
		goto cU
	}
	cp = bk
	cq = d7
cV:
	iY = m.G1
	iZ = m.G1
	if iZ == 2 {
		goto cW
	}
	d9 = d7
cX:
	if base.B2i32(iY == 0)|base.B2i32(d9 == 0) != 0 {
		goto cY
	}
	bl = cq
cZ:
	i8 = m.G1
	if i8 == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ee = 1
	jl = m.G1
	if jl == ee {
		s = O
		t = bk
		u = r
		v = c
		w = e
		x = C
		y = g
		z = q
		A = ee
		goto a
	}
	aB = ed
	goto bC
cU:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 8
	iV = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(d8)))
	iX = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	cp = iW
	cq = iX
	goto cV
c1:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = ea
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = cp
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = cq
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 8
	ed = 0
	goto u
cW:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	d9 = i5
	goto cX
cY:
	ea = 0
	m.StepsLeft = b - 1
	i6 = Fn4367(m, ea, 32, 18072204)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto c1
	}
	bl = i6
	goto cZ
c0:
	eb = bl + 20
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+16))))
	if i9&1 == 0 {
		goto c2
	}
	V = eb
c3:
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(V+21))) = fl
	jb = 15
	*(*uint8)(unsafe.Add(a, uint32(V+20))) = uint8(jb)
	*(*int64)(unsafe.Add(a, uint32(V+12))) = fl
	*(*int32)(unsafe.Add(a, uint32(V+8))) = cp
	*(*int32)(unsafe.Add(a, uint32(V+28))) = 0
	ed = bl
	goto u
c2:
	ja = *(*int32)(unsafe.Add(a, uint32(eb)))
	V = ja
	goto c3
bD:
	bm = bk
	goto bE
bF:
	if bm != 0 {
		aD = aB
		bo = bm
		goto bK
	}
	jo = *(*int32)(unsafe.Add(a, uint32(r+4)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+32)))
	aC = jp
	goto bG
bH:
	jr = m.G1
	if jr == 2 {
		goto c4
	}
	bn = aB
	cr = aC
	cs = ce
	ct = cc
	cu = r
	cv = 6
c5:
	jC = m.G1
	jD = m.G1
	if jD == 2 {
		goto c6
	}
	ef = 0
c7:
	if base.B2i32(jC == 0)|base.B2i32(ef == 0) != 0 {
		goto c8
	}
	eg = bn
c9:
	jM = m.G1
	if jM == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jW = m.G1
	if jW == 1 {
		s = aB
		t = aC
		u = r
		v = c
		w = e
		x = C
		y = g
		z = q
		A = 2
		goto a
	}
	cx = eh
	goto bI
c4:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 24
	jv = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(W)))
	jx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(W)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(W)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bn = jw
	cr = jx
	cs = jy
	ct = jz
	cu = jA
	cv = jB
	goto c5
db:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = cw
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = cv
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 24
	eh = 0
	goto v
c6:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	ef = jJ
	goto c7
c8:
	cw = 0
	m.StepsLeft = b - 1
	jK = Fn5547(m, bn, cr, cs, ct, cw, cu, cw, cv, 18695360, 2)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		goto db
	}
	eg = jK
	goto c9
da:
	eh = eg
	goto v
bL:
	ei = 0
	jZ = m.G1
	if jZ == 2 {
		goto dc
	}
	bp = 16938159
	P = 6
	ej = ei
dd:
	j7 = m.G1
	if j7 == 2 {
		goto de
	}
	bq = ei
df:
	ke = m.G1
	if ke == 0 {
		goto dg
	}
	j = ej
dh:
	kg = m.G1
	if kg == 0 {
		goto di
	}
	cA = bp
dj:
	kh = m.G1
	el = 0
	if base.B2i32(kh == el)|base.B2i32(bq == el) != 0 {
		goto dk
	}
dl:
	kj = m.G1
	if kj == 0 {
		goto dm
	}
	br = cA
w:
	kk = m.G1
	if kk == 0 {
		goto dn
	}
	bs = br
do:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(bq == 1) != 0 {
		goto dp
	}
	cB = bs
dq:
	kq = m.G1
	if kq == 0 {
		goto dr
	}
	bt = cB
	cC = P
ds:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(bq == 2) != 0 {
		goto dt
	}
	en = bt
du:
	ku = m.G1
	if ku == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kE = m.G1
	if kE == 1 {
		s = aD
		t = bo
		u = r
		v = c
		w = e
		x = C
		y = g
		z = q
		A = 3
		goto a
	}
	Y = eo
	goto bM
dc:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 12
	j3 = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = *(*int32)(unsafe.Add(a, uint32(cy)))
	j5 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	bp = j4
	P = j6
	ej = j5
	goto dd
i:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = cF
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = j
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 12
	eo = 0
	goto x
de:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	bq = kd
	goto df
dg:
	kf = m.G0
	cz = kf - 32
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = 1610612736
	j = cz
	goto dh
di:
	if bp != 0 {
		br = bp
		goto w
	}
	ek = 17010062
	if P == 0 {
		br = ek
		goto w
	}
	cA = ek
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		cD = cA
		cE = P
		cF = 0
		goto i
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P
	kl = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = kl
	km = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(km)
	bs = j + 4
	goto do
dp:
	m.StepsLeft = b - 1
	ko = Fn7419(m, bs)
	a = m.M
	b = m.StepsLeft
	em = 1
	kp = m.G1
	if kp == em {
		cD = bs
		cE = P
		cF = em
		goto i
	}
	cB = ko
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cB
	bt = j + 4
	cC = j + 30
	goto ds
dt:
	m.StepsLeft = b - 1
	ks = Fn7403(m, 18730032, bt, cC)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		cD = bt
		cE = cC
		cF = 2
		goto i
	}
	en = ks
	goto du
dv:
	m.G0 = j + 32
	eo = en
	goto x
bN:
	aE = 0
	kG = m.G1
	if kG == 2 {
		goto dw
	}
	aF = aD
	cH = Y
	bu = Y
	cI = Y
	cJ = aE
	cK = aE
	cL = aE
	cM = aE
dx:
	kT = m.G1
	if kT == 2 {
		goto dy
	}
	aG = aE
dz:
	k0 = m.G1
	ep = 0
	if base.B2i32(k0 == ep)|base.B2i32(aG == ep) != 0 {
		goto dA
	}
	cN = cJ
dB:
	k3 = m.G1
	if k3 == 0 {
		goto dC
	}
	aH = cN
	Z = cK
	aI = cM
dD:
	k5 = m.G1
	if k5 == 0 {
		goto dE
	}
	bv = aH
dF:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(aG == 1) != 0 {
		goto dG
	}
	bw = bv
dH:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(aG == 2) != 0 {
		goto dI
	}
dJ:
	cO = bw
y:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(aG == 3) != 0 {
		goto dK
	}
	et = aF
dL:
	lg = m.G1
	if lg == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lq = m.G1
	if lq == 1 {
		s = aD
		t = bo
		u = Y
		v = c
		w = e
		x = C
		y = g
		z = q
		A = 4
		goto a
	}
	ev = eu
	goto bO
dw:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 32
	kK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(G)))
	kM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(G)+20))
	kQ = *(*int32)(unsafe.Add(a, uint32(G)+24))
	kR = *(*int32)(unsafe.Add(a, uint32(G)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aF = kL
	cH = kS
	bu = kM
	cI = kN
	cJ = kP
	cK = kQ
	cL = kO
	cM = kR
	goto dx
e:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = bA
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aF
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = bz
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 32
	eu = 0
	goto z
dy:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	aG = kZ
	goto dz
dA:
	m.StepsLeft = b - 1
	k1 = Fn7156(m, aF)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		bx = cJ
		by = cK
		bz = cM
		bA = 0
		goto e
	}
	cN = k1
	goto dB
dC:
	eq = *(*int32)(unsafe.Add(a, uint32(cN+16)))
	m.StepsLeft = b - 1
	k4 = Fn8015(m)
	a = m.M
	b = m.StepsLeft
	aH = eq
	Z = k4
	aI = base.B2i32(eq < 0)
	goto dD
dE:
	if aI != 0 {
		cO = aH
		goto y
	}
	if Z&-3 == 0 {
		cO = aH
		goto y
	}
	m.StepsLeft = b - 1
	k6 = Fn8082(m)
	a = m.M
	b = m.StepsLeft
	if k6&8 != 0 {
		goto dN
	}
	er = aH
dO:
	bv = er
	goto dF
dN:
	er = 0
	goto dO
dG:
	m.StepsLeft = b - 1
	k8 = Fn8083(m, bv)
	a = m.M
	b = m.StepsLeft
	es = 1
	k9 = m.G1
	if k9 == es {
		bx = bv
		by = Z
		bz = aI
		bA = es
		goto e
	}
	bw = k8
	goto dH
dI:
	m.StepsLeft = b - 1
	lb = Fn4667(m, Z, bu, bw)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		bx = bw
		by = Z
		bz = aI
		bA = 2
		goto e
	}
	goto dJ
dK:
	cP = 0
	m.StepsLeft = b - 1
	le = Fn5547(m, aF, cH, bu, cI, cP, cL, cP, cP, 18695360, 2)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		bx = cO
		by = Z
		bz = aI
		bA = 3
		goto e
	}
	et = le
	goto dL
dM:
	eu = et
	goto z
bP:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ex
	bC = f + 4
	ls = *(*int32)(unsafe.Add(a, uint32(bC)))
	if ls == ex {
		goto A
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bC)))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(bC))) = ez
	if ey == ez {
		goto A
	}
	eA = ey + 4
	lt = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(eA))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, lt)
	a = m.M
	b = m.StepsLeft
A:
	cQ = bC
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn8683(m, D, aJ, 0, c)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		s = aJ
		t = cQ
		u = bB
		v = c
		w = e
		x = C
		y = g
		z = q
		A = 5
		goto a
	}
	goto bS
bT:
	lx = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bD = lx
	Q = c + 12
	goto bU
bV:
	m.StepsLeft = b - 1
	lz = Fn8684(m, D, bD, 0)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		s = aJ
		t = bD
		u = bB
		v = c
		w = e
		x = C
		y = g
		z = Q
		A = 6
		goto a
	}
	I = lz
	goto bW
bX:
	cR = *(*int32)(unsafe.Add(a, uint32(I+4)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	aK = cR
	bE = base.B2i32(cR == 0)
	goto bY
bZ:
	if bE != 0 {
		cU = bE
		goto p
	}
	cS = aK & 3
	if cS != 0 {
		cU = cS
		goto p
	}
	cT = cS
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4361(m, e, aK)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		s = aK
		t = cT
		u = I
		v = c
		w = e
		x = C
		y = g
		z = Q
		A = 7
		goto a
	}
	goto b2
b3:
	eB = 8
	eC = c + eB
	eD = *(*int32)(unsafe.Add(a, uint32(I+eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(eD+4)))
	aL = eE
	cV = eC
	aM = base.B2i32(eE == 0)
	goto b4
b5:
	if aM != 0 {
		goto f
	}
	if aL&3 != 0 {
		goto f
	}
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4361(m, e, aL)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		s = aL
		t = cV
		u = I
		v = aM
		w = e
		x = C
		y = g
		z = Q
		A = 8
		goto a
	}
	goto f
b8:
	eF = D + 8
	lK = *(*int32)(unsafe.Add(a, uint32(eF)))
	lL = *(*int32)(unsafe.Add(a, uint32(D+16)))
	eG = *(*int32)(unsafe.Add(a, uint32(D+20)))
	cW = eG
	bF = eF
	bG = base.B2i32(lL&(eG^-1) == 0)
	bH = lK
	goto b9
ca:
	if bG != 0 {
		eH = bG
		goto ce
	}
	lN = *(*int32)(unsafe.Add(a, uint32(D+28)))
	bI = lN
	goto cb
cc:
	m.StepsLeft = b - 1
	lP = Fn7903(m, bI, 0)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		s = cW
		t = bF
		u = I
		v = aM
		w = bI
		x = bH
		y = g
		z = Q
		A = 9
		goto a
	}
	goto cd
cf:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 28
	lS = *(*int32)(unsafe.Add(a, uint32(I+12)))
	eI = lS
	goto cg
ci:
	m.G0 = f + 48
	e3 = cX
	goto q
ck:
	eX = 0
	lV = m.G1
	if lV == 2 {
		goto dP
	}
	cZ = 4
	eZ = eX
dQ:
	l5 = m.G1
	if l5 == 2 {
		goto dR
	}
	e0 = eX
dS:
	mc = m.G1
	if mc == 0 {
		goto dT
	}
	c0 = cZ
	c1 = eZ
dU:
	mf = m.G1
	e1 = 0
	if base.B2i32(mf == e1)|base.B2i32(e0 == e1) != 0 {
		goto dV
	}
dW:
	mh = m.G1
	if mh == 0 {
		goto dX
	}
dY:
	mr = m.G1
	if mr == 1 {
		s = eQ
		t = cY
		u = eR
		v = eS
		w = eT
		x = eU
		y = eV
		z = eW
		A = 10
		goto a
	}
	goto cl
dP:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 8
	lZ = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = *(*int32)(unsafe.Add(a, uint32(eY)))
	l4 = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	cZ = l3
	eZ = l4
	goto dQ
dZ:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = 0
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = c0
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = c1
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 8
	goto dY
dR:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 4
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	e0 = mb
	goto dS
dT:
	md = m.G0
	bJ = md - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cY
	me = *(*int32)(unsafe.Add(a, _consts[11]))
	c0 = me
	c1 = bJ
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn3887(m, c0, 16956367, c1)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		goto dZ
	}
	goto dW
dX:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	e8 = k
	e9 = F
	goto ai
ag:
	e5 = F
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = *(*int32)(unsafe.Add(a, uint32(e5+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(mF+20)))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if mG == 3 {
		e5 = c2
		goto d0
	}
	e6 = c2
	goto ah
ak:
	*(*int32)(unsafe.Add(a, uint32(bK))) = i
	bM = base.B2i32(i == 0)
	goto al
am:
	if bM != 0 {
		c5 = bM
		goto j
	}
	c3 = i & 3
	if c3 != 0 {
		c5 = c3
		goto j
	}
	c4 = c3
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4361(m, bL, i)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		aa = c4
		ab = bK
		ac = i
		ad = bL
		ae = au
		af = d
		ag = 4
		goto b
	}
	goto ap
aq:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
as:
	if aN&1 != 0 {
		goto d1
	}
	m.StepsLeft = b - 1
	mP = Fn7835(m, aN)
	a = m.M
	b = m.StepsLeft
	ff = mP
d2:
	c7 = ff
	goto at
d1:
	ff = aN<<8 | 14
	goto d2
au:
	mR = m.G1
	if mR == 2 {
		goto d3
	}
	bN = 16880455
	c9 = c6
	da = c7
d4:
	mZ = m.G1
	if mZ == 2 {
		goto d5
	}
	db = 0
d6:
	m6 = m.G1
	fg = 0
	if base.B2i32(m6 == fg)|base.B2i32(db == fg) != 0 {
		goto d7
	}
	dc = bN
d8:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(db == 1) != 0 {
		goto d9
	}
ea:
	nb = m.G1
	if nb == 0 {
		goto eb
	}
ec:
	nl = m.G1
	if nl == 1 {
		aa = c6
		ab = c7
		ac = fc
		ad = fd
		ae = aN
		af = fe
		ag = 5
		goto b
	}
	goto av
d3:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 12
	mV = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(c8)))
	mX = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	bN = mW
	c9 = mX
	da = mY
	goto d4
B:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = fj
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = fi
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = da
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 12
	goto ec
d5:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 4
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	db = m5
	goto d6
d7:
	m.StepsLeft = b - 1
	m7 = Fn7428(m, bN)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		fi = bN
		fj = 0
		goto B
	}
	dc = m7
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn4015(m, dc, c9, da)
	a = m.M
	b = m.StepsLeft
	fh = 1
	na = m.G1
	if na == fh {
		fi = dc
		fj = fh
		goto B
	}
	goto ea
eb:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6507(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d6, d7, d8, d9, ea, w, eb, ec, ed, ee, ef, eg, eh, ei, c int32
	var l, cb, E, r, o, cc, n, ej, ek, el, em, en, eo, ep, d, eq int32
	var er, cd, es, an, x, et, ce, eu, ev, ew, ao, ex, cf, ey, ez, eA int32
	var ap, eB, eC, eD, eE, aq, eF, eG, eH, eI, ar, eJ, eK, eL, bk, eM int32
	var bl, cg, bm, ch, eN, as, eO, bn, eP, eQ, ci, cj, eR, eS, y, at int32
	var eT, eU, eV, eW, au, eX, eY, eZ, e0, av, e1, e2, e3, ck, aw, T int32
	var e4, cl, e5, cm, e6, e7, e8, bo, cn, bp, ax, s, F, e9, co, t int32
	var cp, cq, fa, fb, ay, G, fc, fd, U, fe, ff, fg, bq, fh, fi, az int32
	var fj, fk, cr, fl, fm, aA, fn, fo, fp, aB, cs, ct, cu, cv, br, aC int32
	var fq, fr, aD, fs, cw, ft, fu, fv, fw, fx, aE, fy, fz, fA, fB, bs int32
	var bt, aF, cx, fC, fD, fE, fF, fG, fH, fI, cy, fJ, fK, V, bu, bv int32
	var fL, cz, bw, fM, fN, cA, fO, fP, fQ, fR, fS, fT, fU, aG, fV, fW int32
	var fX, cB, fY, cC, fZ, bx, cD, cE, f0, f1, cF, f2, cG, cH, by, cI int32
	var cJ, L, f3, bz, cK, bA, z, aH, f4, cL, u, cM, cN, f5, f6, aI int32
	var H, f7, f8, W, f9, ga, gb, bB, gc, gd, aJ, ge, gf, cO, gg, gh int32
	var aK, gi, gj, gk, aL, cP, cQ, cR, gl, cS, gm, cT, cU, bC, aM, bD int32
	var gn, cV, gp, gq, gr, gs, gt, aN, gu, gv, gw, gx, bE, bF, aO, cW int32
	var gy, gz, gA, gB, gC, gD, gE, cX, gF, gG, X, bG, bH, gH, cY, bI int32
	var gI, gJ, cZ, gK, gL, gM, gN, gO, gP, gQ, aP, gR, gS, gT, c0, gU int32
	var c1, c2, c3, c4, bJ, N, gV, Y, aQ, c5, c6, c7, I, v, c8, c9 int32
	var gW, gX, aR, J, gY, gZ, Z, g0, g1, g2, bK, g3, g4, aS, g5, g6 int32
	var da, g7, g8, aT, g9, ha, hb, aU, db, dc, dd, bL, O, P, p, q int32
	var hc, aV, hd, de, he, hf, hg, hh, hi, df, hj, hk, bM, dg, hl, hm int32
	var hn, ho, hp, hq, hr, dh, hs, bN, ht, di, dj, aW, dk, hu, hv, aX int32
	var hw, dl, hx, hy, dm, hz, hA, hB, hC, hD, hE, dn, hF, hG, hH, hI int32
	var hJ, hK, aY, hL, aZ, hM, bO, hN, hO, hP, hQ, hR, a0, hS, hT, hU int32
	var hV, bP, bQ, a1, do, hW, hX, hY, hZ, h0, h1, h2, dp, h3, h4, aa int32
	var bR, bS, h5, dq, bT, h6, h7, dr, h8, h9, ia, ib, ic, id, ie, a2 int32
	var ig, ih, ii, ds, ij, dt, du, ik, il, a3, im, ab, a4, dv, dw, ac int32
	var dx, ad, bU, in, io, ip, a5, dy, dz, dA, bV, bW, A, iq, dB, a6 int32
	var B, ir, dC, is, it, iu, dD, ae, K, iv, dE, iw, bX, ix, iy, iz int32
	var iA, iB, a7, iC, iD, iE, iF, bY, bZ, a8, dF, iG, iH, iI, iJ, iK int32
	var iL, iM, dG, iN, iO, af, b0, b1, iP, dH, b2, iQ, iR, dI, iS, iT int32
	var iU, iV, iW, iX, iY, a9, iZ, i0, i1, dJ, i2, dK, i3, ag, b3, i4 int32
	var i5, i6, i7, i8, dL, i9, Q, b4, ja, b5, dM, b6, dN, jb, ba, jc int32
	var b7, jd, je, dO, dP, dQ, jf, dR, jg, jh, dS, dT, dU, ah, R, ai int32
	var dV, dW, ji, jj, jk, bb, aj, jl, jm, jn, b8, jo, bc, jp, jq, jr int32
	var bd, js, jt, be, bf, ju, jv, b9, bg, jw, dX, bh, dY, dZ, d0, d1 int32
	var d2, bi, S, ak, al, am, jx, jy, d3, bj, d4, d5, jz, jA, jB, jC int32
	var ca, jD, jE, jF, e, f, g, h, i, j, k, jG, jH, jI, jJ, jK int32
	var jL, C, jM, jN, jO int32
	D = 0
	d6 = m.G1
	if d6 == 2 {
		goto n
	}
	c = l0
	l = l1
	cb = D
	E = D
	r = D
	o = D
	cc = D
	n = D
o:
	ej = m.G1
	if ej == 2 {
		goto p
	}
	d = D
q:
	eq = m.G1
	if eq == 0 {
		goto r
	}
	an = cb
	x = cc
s:
	et = m.G1
	ce = 0
	if base.B2i32(et == ce)|base.B2i32(d == ce) != 0 {
		goto t
	}
u:
	ev = m.G1
	if ev == 0 {
		goto v
	}
	ao = an
w:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	ez = m.G1
	if ez == 0 {
		goto z
	}
	ap = ao
A:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
C:
	eD = m.G1
	if eD == 0 {
		goto D
	}
	aq = ap
E:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	ar = aq
I:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	eL = m.G1
	if eL == 0 {
		goto L
	}
	y = ar
	at = E
M:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	eV = m.G1
	if eV == 0 {
		goto P
	}
	au = at
Q:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
S:
	eZ = m.G1
	if eZ == 0 {
		goto T
	}
	av = au
U:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
W:
	e3 = m.G1
	if e3 == 0 {
		goto X
	}
	aw = av
	T = r
Y:
	e4 = m.G1
	if T != 0 {
		goto Z
	}
	cl = 1
aa:
	if cl == 0 {
		bL = y
		O = aw
		P = T
		p = o
		q = n
		goto e
	}
	e5 = m.G1
	if e5 == 0 {
		goto ab
	}
	bp = y
	ax = aw
	s = T
	F = o
ac:
	e9 = m.G1
	if ax != 0 {
		goto ad
	}
	co = 1
ae:
	if co != 0 {
		goto af
	}
	cv = bp
	br = ax
	aC = n
ag:
	fq = m.G1
	if fq == 0 {
		goto ah
	}
	aD = cv
ai:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 11) != 0 {
		goto aj
	}
	cC = aD
ak:
	fZ = m.G1
	if fZ == 0 {
		goto al
	}
	cH = cC
	by = br
	cI = s
	cJ = F
	L = aC
am:
	f3 = m.G1
	if f3 == 0 {
		goto an
	}
	bA = cH
	z = cI
	aH = cJ
ao:
	f4 = m.G1
	if aH != 0 {
		goto ap
	}
	cL = 1
aq:
	if cL != 0 {
		goto ar
	}
	bC = bA
	aM = by
	bD = aH
as:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 15) != 0 {
		goto at
	}
	c1 = bC
au:
	c2 = c1
	c3 = aM
	c4 = z
	bJ = bD
	N = L
av:
	gV = m.G1
	if gV == 0 {
		goto aw
	}
	c6 = c2
	c7 = c3
	I = c4
ax:
	v = c6
	c8 = c7
	c9 = bJ
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = m.G1
	if gW == 0 {
		goto az
	}
	aR = c8
	J = c9
aA:
	gY = m.G1
	if gY == 0 {
		goto aB
	}
	Z = aR
aC:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 16) != 0 {
		goto aD
	}
aE:
	g2 = m.G1
	if g2 == 0 {
		da = Z
		goto aF
	}
	bK = Z
aG:
	g3 = m.G1
	if g3 == 0 {
		goto aH
	}
	aS = bK
aI:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(d == 17) != 0 {
		goto aJ
	}
aK:
	da = aS
aF:
	g7 = m.G1
	if g7 == 0 {
		goto aL
	}
	aT = da
aM:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(d == 18) != 0 {
		goto aN
	}
aO:
	hb = m.G1
	if hb == 0 {
		goto aP
	}
	dc = v
	dd = aT
aQ:
	bL = dc
	O = dd
	P = I
	p = J
	q = N
e:
	hc = m.G1
	if hc != 0 {
		goto aR
	}
	aV = l + 16
aS:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(d == 19) != 0 {
		goto aT
	}
aU:
	hJ = m.G1
	if hJ == 0 {
		goto aV
	}
	aY = aV
aW:
	hL = m.G1
	if hL == 0 {
		goto aX
	}
	aZ = aY
aY:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 20) != 0 {
		goto aZ
	}
	dt = aZ
a0:
	du = dt
a1:
	ik = m.G1
	if ik == 0 {
		goto a2
	}
	a3 = du
a3:
	im = m.G1
	if im == 0 {
		goto a4
	}
	dw = a3
	ac = O
	dx = P
a5:
	ad = dw
	bU = dx
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(d == 21) != 0 {
		goto a7
	}
a8:
	ip = m.G1
	if ip == 0 {
		goto a9
	}
	dz = ad
	dA = bU
ba:
	bV = dz
	bW = ac
	A = dA
f:
	iq = m.G1
	if iq == 0 {
		goto bb
	}
	a6 = bV
	B = bW
bc:
	ir = m.G1
	if B != 0 {
		goto bd
	}
	dC = 1
be:
	if dC != 0 {
		goto bf
	}
bg:
	iu = m.G1
	if iu == 0 {
		goto bh
	}
	ae = c
	K = a6
bi:
	iv = m.G1
	if K != 0 {
		goto bj
	}
	dE = 1
bk:
	if dE == 0 {
		bi = ae
		S = K
		ak = B
		al = A
		am = p
		goto c
	}
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 23) != 0 {
		goto bl
	}
	dK = ae
bm:
	i3 = m.G1
	if i3 == 0 {
		goto bn
	}
	dT = dK
	dU = K
	ah = B
bo:
	R = dT
	ai = dU
	dV = A
	dW = p
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = m.G1
	if ji == 0 {
		goto bq
	}
	bb = dV
	aj = dW
br:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 24) != 0 {
		goto bs
	}
	b8 = bb
bt:
	jo = m.G1
	if jo != 0 {
		goto bu
	}
	bc = base.B2i32(b8 == 0)
bv:
	jp = m.G1
	if jp == 0 {
		goto bw
	}
	be = bc
	bf = aj
bx:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 25) != 0 {
		goto by
	}
bz:
	b9 = be
	bg = bf
g:
	jw = m.G1
	if jw == 0 {
		goto bA
	}
	d0 = R
	d1 = ai
	d2 = b9
bB:
	bi = d0
	S = d1
	ak = ah
	al = d2
	am = bg
c:
	jx = m.G1
	jy = m.G1
	if jy != 0 {
		goto bC
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l+292)))
	bj = d3
	d4 = base.B2i32(d3 == 0)
bD:
	if d4 != 0 {
		goto bE
	}
	d5 = 1
bF:
	if d5 != 0 {
		goto bG
	}
bH:
	jB = m.G1
	if jB == 0 {
		goto bI
	}
	ca = bj
bJ:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(d == 27) != 0 {
		goto bK
	}
bL:
	jF = m.G1
	if jF == 0 {
		goto bM
	}
bN:
	m.StepsLeft = b
	return
n:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 32
	ea = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	ec = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = eb
	l = ei
	cb = ec
	E = ed
	r = ee
	o = ef
	cc = eg
	n = eh
	goto o
a:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = k
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = j
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 32
	m.StepsLeft = b
	return
p:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	d = ep
	goto q
r:
	er = m.G0
	cd = er - 16
	m.G0 = cd
	es = *(*int32)(unsafe.Add(a, uint32(l+300)))
	an = es
	x = cd
	goto s
t:
	m.StepsLeft = b - 1
	Fn4408(m, c, an)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		e = c
		f = an
		g = E
		h = r
		i = o
		j = n
		k = 0
		goto a
	}
	goto u
v:
	ew = *(*int32)(unsafe.Add(a, uint32(l+304)))
	ao = ew
	goto w
x:
	m.StepsLeft = b - 1
	Fn4408(m, c, ao)
	a = m.M
	b = m.StepsLeft
	cf = 1
	ey = m.G1
	if ey == cf {
		e = c
		f = ao
		g = E
		h = r
		i = o
		j = n
		k = cf
		goto a
	}
	goto y
z:
	eA = *(*int32)(unsafe.Add(a, uint32(l+308)))
	ap = eA
	goto A
B:
	m.StepsLeft = b - 1
	Fn4408(m, c, ap)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		e = c
		f = ap
		g = E
		h = r
		i = o
		j = n
		k = 2
		goto a
	}
	goto C
D:
	eE = *(*int32)(unsafe.Add(a, uint32(l+312)))
	aq = eE
	goto E
F:
	m.StepsLeft = b - 1
	Fn4408(m, c, aq)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		e = c
		f = aq
		g = E
		h = r
		i = o
		j = n
		k = 3
		goto a
	}
	goto G
H:
	eI = *(*int32)(unsafe.Add(a, uint32(l+316)))
	ar = eI
	goto I
J:
	m.StepsLeft = b - 1
	Fn4408(m, c, ar)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		e = c
		f = ar
		g = E
		h = r
		i = o
		j = n
		k = 4
		goto a
	}
	goto K
L:
	bk = 0
	eM = m.G0
	bl = eM - 16
	m.G0 = bl
	cg = *(*int32)(unsafe.Add(a, _consts[68]))
	if cg == bk {
		goto bO
	}
	as = cg
bP:
	if as != 0 {
		goto bQ
	}
bR:
	bn = as
h:
	m.StepsLeft = b - 1
	eP = Fn4342(m, bn)
	a = m.M
	b = m.StepsLeft
	ci = eP
bS:
	cj = 16
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ci+cj))))
	m.G0 = bl + cj
	eS = *(*int32)(unsafe.Add(a, uint32(l+80)))
	y = int32(uint32(eR) >> 7)
	at = eS
	goto M
bT:
	eQ = *(*int32)(unsafe.Add(a, uint32(as+328)))
	ci = eQ
	goto bS
bO:
	bm = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = bm
	if bm == 0 {
		bn = bk
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	if ch == 0 {
		bn = bk
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	as = eN
	goto bP
bQ:
	eO = *(*int32)(unsafe.Add(a, _consts[71]))
	if eO == 0 {
		goto bT
	}
	goto bR
N:
	m.StepsLeft = b - 1
	Fn4408(m, c, at)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		e = c
		f = y
		g = at
		h = r
		i = o
		j = n
		k = 5
		goto a
	}
	goto O
P:
	eW = *(*int32)(unsafe.Add(a, uint32(l+92)))
	au = eW
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4408(m, c, au)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		e = c
		f = y
		g = au
		h = r
		i = o
		j = n
		k = 6
		goto a
	}
	goto S
T:
	e0 = *(*int32)(unsafe.Add(a, uint32(l+120)))
	av = e0
	goto U
V:
	m.StepsLeft = b - 1
	Fn4408(m, c, av)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		e = c
		f = y
		g = av
		h = r
		i = o
		j = n
		k = 7
		goto a
	}
	goto W
X:
	ck = *(*int32)(unsafe.Add(a, uint32(l+84)))
	aw = ck
	T = base.B2i32(ck == 0)
	goto Y
Z:
	cl = e4
	goto aa
ab:
	if y != 0 {
		cH = y
		by = aw
		cI = T
		cJ = o
		L = n
		goto am
	}
	cm = *(*int32)(unsafe.Add(a, _consts[48]))
	if cm != 0 {
		goto bU
	}
bV:
	bo = *(*int32)(unsafe.Add(a, uint32(l+68)))
	cn = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = cn
	ax = base.B2i32(cn == bo)
	s = bo
	F = l - -64
	goto ac
bU:
	e6 = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+12)))
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e7+320))) = uint8(e8)
	goto bV
ad:
	co = e9
	goto ae
af:
	t = bp
	cp = ax
	cq = n
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = m.G1
	if fa == 0 {
		goto bX
	}
	ay = cp
	G = cq
bY:
	fc = m.G1
	if fc == 0 {
		goto bZ
	}
	U = ay
b0:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 8) != 0 {
		goto b1
	}
b2:
	fg = m.G1
	if fg == 0 {
		cr = U
		goto b3
	}
	bq = U
b4:
	fh = m.G1
	if fh == 0 {
		goto b5
	}
	az = bq
b6:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 9) != 0 {
		goto b7
	}
b8:
	cr = az
b3:
	fl = m.G1
	if fl == 0 {
		goto b9
	}
	aA = cr
ca:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 10) != 0 {
		goto cb
	}
cc:
	fp = m.G1
	if fp == 0 {
		goto cd
	}
	ct = t
	cu = aA
ce:
	cv = ct
	br = cu
	aC = G
	goto ag
bX:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(t+9))))
	ay = t - 4
	G = base.B2i32(fb != 1)
	goto bY
bZ:
	if G != 0 {
		bq = ay
		goto b4
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ay)))
	U = fd
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn6508(m, c, U)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		e = c
		f = t
		g = U
		h = s
		i = F
		j = G
		k = 8
		goto a
	}
	goto b2
b5:
	fi = *(*int32)(unsafe.Add(a, uint32(bq)))
	az = fi
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4408(m, c, az)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		e = c
		f = t
		g = az
		h = s
		i = F
		j = G
		k = 9
		goto a
	}
	goto b8
b9:
	fm = *(*int32)(unsafe.Add(a, uint32(t-12)))
	aA = fm
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn4408(m, c, aA)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = c
		f = t
		g = aA
		h = s
		i = F
		j = G
		k = 10
		goto a
	}
	goto cc
cd:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	cs = base.B2i32(s != aB)
	if s != aB {
		t = aB
		cp = cs
		cq = G
		goto bW
	}
	ct = aB
	cu = cs
	goto ce
ah:
	fr = *(*int32)(unsafe.Add(a, uint32(l+84)))
	aD = fr
	goto ai
aj:
	cw = 0
	ft = m.G1
	if ft == 2 {
		goto cf
	}
	bs = aD
	bt = 3621
	aF = c
	cx = cw
cg:
	fC = m.G1
	if fC == 2 {
		goto ch
	}
	cy = cw
ci:
	fJ = m.G1
	if fJ == 0 {
		goto cj
	}
	bu = bt
	bv = cx
ck:
	fL = m.G1
	cz = 0
	if base.B2i32(fL == cz)|base.B2i32(cy == cz) != 0 {
		goto cl
	}
	cA = aF
cm:
	fO = m.G1
	if fO == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fY = m.G1
	if fY == 1 {
		e = c
		f = aD
		g = br
		h = s
		i = F
		j = aC
		k = 11
		goto a
	}
	cC = cB
	goto ak
cf:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(aE)))
	fz = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bs = fy
	bt = fz
	aF = fA
	cx = fB
	goto cg
co:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = bw
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bs
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bv
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	cB = 0
	goto i
ch:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cy = fI
	goto ci
cj:
	fK = m.G0
	V = fK - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bt
	bu = V + 8
	bv = V
	goto ck
cl:
	bw = 0
	m.StepsLeft = b - 1
	fM = Fn7369(m, bs, 4075, bw, bu, bw)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto co
	}
	cA = fM
	goto cm
cn:
	m.G0 = bv + 16
	cB = cA
	goto i
al:
	bx = *(*int32)(unsafe.Add(a, _consts[48]))
	cD = 0
	cE = base.B2i32(bx == cD)
	if cE == cD {
		goto cp
	}
	cG = bx
cq:
	c2 = cG
	c3 = cE
	c4 = s
	bJ = F
	N = aC
	goto av
cp:
	f0 = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+12)))
	cF = f1 + 320
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(f2)
	cG = cF
	goto cq
an:
	bz = *(*int32)(unsafe.Add(a, uint32(l+68)))
	cK = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cK
	z = bz
	aH = base.B2i32(cK == bz)
	goto ao
ap:
	cL = f4
	goto aq
ar:
	u = bA
	cM = by
	cN = aH
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = m.G1
	if f5 == 0 {
		goto cs
	}
	aI = cM
	H = cN
ct:
	f7 = m.G1
	if f7 == 0 {
		goto cu
	}
	W = aI
cv:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 12) != 0 {
		goto cw
	}
cx:
	gb = m.G1
	if gb == 0 {
		cO = W
		goto cy
	}
	bB = W
cz:
	gc = m.G1
	if gc == 0 {
		goto cA
	}
	aJ = bB
cB:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(d == 13) != 0 {
		goto cC
	}
cD:
	cO = aJ
cy:
	gg = m.G1
	if gg == 0 {
		goto cE
	}
	aK = cO
cF:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 14) != 0 {
		goto cG
	}
cH:
	gk = m.G1
	if gk == 0 {
		goto cI
	}
	cQ = u
	cR = aK
cJ:
	gl = m.G1
	if gl != 0 {
		goto cK
	}
	cS = l + 84
	gm = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = cS
	cU = gm
cL:
	bC = cT
	aM = cU
	bD = H
	goto as
cs:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(u+9))))
	aI = u - 4
	H = base.B2i32(f6 != 1)
	goto ct
cu:
	if H != 0 {
		bB = aI
		goto cz
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	W = f8
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn6508(m, c, W)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		e = c
		f = u
		g = W
		h = z
		i = H
		j = L
		k = 12
		goto a
	}
	goto cx
cA:
	gd = *(*int32)(unsafe.Add(a, uint32(bB)))
	aJ = gd
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn4408(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		e = c
		f = u
		g = aJ
		h = z
		i = H
		j = L
		k = 13
		goto a
	}
	goto cD
cE:
	gh = *(*int32)(unsafe.Add(a, uint32(u-12)))
	aK = gh
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn4408(m, c, aK)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		e = c
		f = u
		g = aK
		h = z
		i = H
		j = L
		k = 14
		goto a
	}
	goto cH
cI:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	cP = base.B2i32(z != aL)
	if z != aL {
		u = aL
		cM = cP
		cN = H
		goto cr
	}
	cQ = aL
	cR = cP
	goto cJ
cK:
	cT = cQ
	cU = cR
	goto cL
at:
	cV = 0
	gp = m.G1
	if gp == 2 {
		goto cM
	}
	bE = aM
	bF = 3621
	aO = c
	cW = cV
cN:
	gy = m.G1
	if gy == 2 {
		goto cO
	}
	cX = cV
cP:
	gF = m.G1
	if gF == 0 {
		goto cQ
	}
	bG = bF
	bH = cW
cR:
	gH = m.G1
	cY = 0
	if base.B2i32(gH == cY)|base.B2i32(cX == cY) != 0 {
		goto cS
	}
	cZ = aO
cT:
	gK = m.G1
	if gK == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gU = m.G1
	if gU == 1 {
		e = c
		f = bC
		g = aM
		h = z
		i = bD
		j = L
		k = 15
		goto a
	}
	c1 = c0
	goto au
cM:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 16
	gt = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(aN)))
	gv = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bE = gu
	bF = gv
	aO = gw
	cW = gx
	goto cN
cV:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = bI
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bE
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bH
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 16
	c0 = 0
	goto j
cO:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cX = gE
	goto cP
cQ:
	gG = m.G0
	X = gG - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bF
	bG = X + 8
	bH = X
	goto cR
cS:
	bI = 0
	m.StepsLeft = b - 1
	gI = Fn7369(m, bE, 4075, bI, bG, bI)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto cV
	}
	cZ = gI
	goto cT
cU:
	m.G0 = bH + 16
	c0 = cZ
	goto j
aw:
	Y = l + 100
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	c5 = base.B2i32(aQ == Y)
	if aQ == Y {
		bL = aQ
		O = c5
		P = Y
		p = bJ
		q = N
		goto e
	}
	c6 = aQ
	c7 = c5
	I = Y
	goto ax
az:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(v+9))))
	aR = v - 4
	J = base.B2i32(gX != 1)
	goto aA
aB:
	if J != 0 {
		bK = aR
		goto aG
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	Z = gZ
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn6508(m, c, Z)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		e = c
		f = v
		g = Z
		h = I
		i = J
		j = N
		k = 16
		goto a
	}
	goto aE
aH:
	g4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	aS = g4
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4408(m, c, aS)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		e = c
		f = v
		g = aS
		h = I
		i = J
		j = N
		k = 17
		goto a
	}
	goto aK
aL:
	g8 = *(*int32)(unsafe.Add(a, uint32(v-12)))
	aT = g8
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4408(m, c, aT)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		e = c
		f = v
		g = aT
		h = I
		i = J
		j = N
		k = 18
		goto a
	}
	goto aO
aP:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	db = base.B2i32(I != aU)
	if I != aU {
		v = aU
		c8 = db
		c9 = J
		goto ay
	}
	dc = aU
	dd = db
	goto aQ
aR:
	aV = bL
	goto aS
aT:
	de = 0
	he = m.G1
	if he == 2 {
		goto cW
	}
	bM = aV
	dg = de
cX:
	hl = m.G1
	if hl == 2 {
		goto cY
	}
	dh = de
cZ:
	hs = m.G1
	if hs == 0 {
		goto c0
	}
	di = bM
	dj = dg
c1:
	aW = di
	dk = dj
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = m.G1
	if hu == 0 {
		goto c3
	}
	aX = dk
c4:
	hw = m.G1
	dl = 0
	if base.B2i32(hw == dl)|base.B2i32(dh == dl) != 0 {
		goto c5
	}
c6:
	hy = m.G1
	if hy == 0 {
		goto c7
	}
d:
	hI = m.G1
	if hI == 1 {
		e = c
		f = aV
		g = O
		h = P
		i = p
		j = q
		k = 19
		goto a
	}
	goto aU
cW:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 8
	hi = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(df)))
	hk = *(*int32)(unsafe.Add(a, uint32(df)+4))
	bM = hj
	dg = hk
	goto cX
c8:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aW
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = aX
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 8
	goto d
cY:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	dh = hr
	goto cZ
c0:
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ht = base.B2i32(bN == 0)
	if bN == 0 {
		goto d
	}
	di = bN
	dj = ht
	goto c1
c3:
	hv = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	aX = hv
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn4407(m, aX)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto c8
	}
	goto c6
c7:
	dm = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	if dm != 0 {
		aW = dm
		dk = aX
		goto c2
	}
	goto d
aV:
	hK = *(*int32)(unsafe.Add(a, uint32(l+48)))
	aY = base.B2i32(hK == 0)
	goto aW
aX:
	if aY != 0 {
		du = aY
		goto a1
	}
	aZ = l + 36
	goto aY
aZ:
	bO = 0
	hN = m.G1
	if hN == 2 {
		goto c9
	}
	bP = aZ
	bQ = 3622
	a1 = bO
	do = bO
da:
	hW = m.G1
	if hW == 2 {
		goto db
	}
	dp = bO
dc:
	h3 = m.G1
	if h3 == 0 {
		goto dd
	}
	bR = bQ
	bS = do
de:
	h5 = m.G1
	dq = 0
	if base.B2i32(h5 == dq)|base.B2i32(dp == dq) != 0 {
		goto df
	}
	dr = a1
dg:
	h8 = m.G1
	if h8 == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ij = m.G1
	if ij == 1 {
		e = c
		f = aZ
		g = O
		h = P
		i = p
		j = q
		k = 20
		goto a
	}
	dt = ds
	goto a0
c9:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 16
	hR = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(a0)))
	hT = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	bP = hS
	bQ = hT
	a1 = hU
	do = hV
	goto da
di:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = bT
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bP
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bS
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 16
	ds = 0
	goto k
db:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	dp = h2
	goto dc
dd:
	h4 = m.G0
	aa = h4 - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bQ
	bR = aa + 8
	bS = aa
	goto de
df:
	bT = 0
	m.StepsLeft = b - 1
	h6 = Fn7369(m, bP, 4075, bT, bR, bT)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		goto di
	}
	dr = h6
	goto dg
dh:
	m.G0 = bS + 16
	ds = dr
	goto k
a2:
	il = *(*int32)(unsafe.Add(a, uint32(l+168)))
	a3 = base.B2i32(il == 0)
	goto a3
a4:
	if a3 != 0 {
		bV = a3
		bW = O
		A = P
		goto f
	}
	ab = l + 160
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	dv = base.B2i32(a4 == ab)
	if a4 == ab {
		bV = a4
		bW = ab
		A = dv
		goto f
	}
	dw = a4
	ac = ab
	dx = dv
	goto a5
a7:
	m.StepsLeft = b - 1
	Fn6511(m, c, ad)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		e = c
		f = ad
		g = ac
		h = bU
		i = p
		j = q
		k = 21
		goto a
	}
	goto a8
a9:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	dy = base.B2i32(ac != a5)
	if ac != a5 {
		ad = a5
		bU = dy
		goto a6
	}
	dz = a5
	dA = dy
	goto ba
bb:
	dB = *(*int32)(unsafe.Add(a, uint32(l+236)))
	a6 = dB
	B = base.B2i32(dB == 0)
	goto bc
bd:
	dC = ir
	goto be
bf:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(d == 22) != 0 {
		goto dj
	}
dk:
	goto bg
dj:
	m.StepsLeft = b - 1
	Fn6511(m, c, a6)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = c
		f = a6
		g = B
		h = A
		i = p
		j = q
		k = 22
		goto a
	}
	goto dk
bh:
	dD = *(*int32)(unsafe.Add(a, uint32(l+288)))
	ae = dD
	K = base.B2i32(dD == 0)
	goto bi
bj:
	dE = iv
	goto bk
bl:
	bX = 0
	ix = m.G1
	if ix == 2 {
		goto dl
	}
	bY = ae
	bZ = 3623
	a8 = bX
	dF = bX
dm:
	iG = m.G1
	if iG == 2 {
		goto dn
	}
	dG = bX
do:
	iN = m.G1
	if iN == 0 {
		goto dp
	}
	b0 = bZ
	b1 = dF
dq:
	iP = m.G1
	dH = 0
	if base.B2i32(iP == dH)|base.B2i32(dG == dH) != 0 {
		goto dr
	}
	dI = a8
ds:
	iS = m.G1
	if iS == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i2 = m.G1
	if i2 == 1 {
		e = ae
		f = K
		g = B
		h = A
		i = p
		j = q
		k = 23
		goto a
	}
	dK = dJ
	goto bm
dl:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 16
	iB = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(a7)))
	iD = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	bY = iC
	bZ = iD
	a8 = iE
	dF = iF
	goto dm
du:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = b2
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bY
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = b1
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 16
	dJ = 0
	goto l
dn:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	dG = iM
	goto do
dp:
	iO = m.G0
	af = iO - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bZ
	b0 = af + 8
	b1 = af
	goto dq
dr:
	b2 = 0
	m.StepsLeft = b - 1
	iQ = Fn7369(m, bY, 4075, b2, b0, b2)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		goto du
	}
	dI = iQ
	goto ds
dt:
	m.G0 = b1 + 16
	dJ = dI
	goto l
bn:
	ag = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[72]))
	i4 = *(*int32)(unsafe.Add(a, _consts[68]))
	if i4 == ag {
		goto dv
	}
dw:
	i6 = *(*int32)(unsafe.Add(a, uint32(b3+584)))
	if i6 != 0 {
		Q = ag
		goto b
	}
	i7 = *(*int32)(unsafe.Add(a, _consts[73]))
	if i7 != 0 {
		Q = ag
		goto b
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if i8&1 != 0 {
		Q = ag
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b3+32)))
	if dL == 0 {
		Q = 1
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(dL+332)))
	Q = base.B2i32(i9 == 0)
b:
	if Q == 0 {
		goto dx
	}
dy:
	dR = *(*int32)(unsafe.Add(a, _consts[75]))
	jg = base.B2i32(dR <= 0)
	if dR <= 0 {
		bi = jg
		S = K
		ak = B
		al = A
		am = p
		goto c
	}
	jh = *(*int32)(unsafe.Add(a, uint32(l+288)))
	dS = 0
	dT = dS
	dU = dS
	ah = jh
	goto bo
dv:
	i5 = *(*int32)(unsafe.Add(a, uint32(b3+24)))
	if i5 != 1 {
		Q = ag
		goto b
	}
	goto dw
dx:
	b4 = 0
	ja = m.G0
	b5 = ja - 16
	m.G0 = b5
	dM = *(*int32)(unsafe.Add(a, _consts[68]))
	if dM == b4 {
		goto dz
	}
	ba = dM
dA:
	if ba != 0 {
		goto dB
	}
dC:
	b7 = ba
m:
	m.StepsLeft = b - 1
	jd = Fn4342(m, b7)
	a = m.M
	b = m.StepsLeft
	dO = jd
dD:
	dP = 16
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dO+dP))))
	m.G0 = b5 + dP
	jf = base.B2i32(int32(uint32(dQ)>>7) == 0)
	if int32(uint32(dQ)>>7) == 0 {
		bi = jf
		S = K
		ak = B
		al = A
		am = p
		goto c
	}
	goto dy
dE:
	je = *(*int32)(unsafe.Add(a, uint32(ba+328)))
	dO = je
	goto dD
dz:
	b6 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = b6
	if b6 == 0 {
		b7 = b4
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	if dN == 0 {
		b7 = b4
		goto m
	}
	jb = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	ba = jb
	goto dA
dB:
	jc = *(*int32)(unsafe.Add(a, _consts[71]))
	if jc == 0 {
		goto dE
	}
	goto dC
bq:
	jj = *(*int32)(unsafe.Add(a, _consts[76]))
	jk = *(*int32)(unsafe.Add(a, uint32(jj+R)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = jk
	bb = x + 8
	aj = x + 12
	goto br
bs:
	m.StepsLeft = b - 1
	jm = Fn7365(m, ah, bb, aj)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		e = R
		f = ai
		g = ah
		h = bb
		i = aj
		j = q
		k = 24
		goto a
	}
	b8 = jm
	goto bt
bu:
	bc = b8
	goto bv
bw:
	if bc != 0 {
		b9 = bc
		bg = aj
		goto g
	}
	jq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	bd = *(*int32)(unsafe.Add(a, uint32(jr+4)))
	js = base.B2i32(bd == 0)
	if bd == 0 {
		b9 = bd
		bg = js
		goto g
	}
	jt = *(*int32)(unsafe.Add(a, uint32(x)+12))
	be = bd
	bf = jt
	goto bx
by:
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32))(m, bf)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		e = R
		f = ai
		g = ah
		h = be
		i = bf
		j = q
		k = 25
		goto a
	}
	goto bz
bA:
	dX = R + 4
	bh = ai + 1
	dY = *(*int32)(unsafe.Add(a, _consts[75]))
	dZ = base.B2i32(bh < dY)
	if bh < dY {
		R = dX
		ai = bh
		dV = dZ
		dW = bg
		goto bp
	}
	d0 = dX
	d1 = bh
	d2 = dZ
	goto bB
bC:
	bj = bi
	d4 = S
	goto bD
bE:
	d5 = jx
	goto bF
bG:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(d == 26) != 0 {
		goto dF
	}
dG:
	goto bH
dF:
	m.StepsLeft = b - 1
	Fn7869(m, bj, 3624, 0)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		e = bj
		f = S
		g = ak
		h = al
		i = am
		j = q
		k = 26
		goto a
	}
	goto dG
bI:
	jC = *(*int32)(unsafe.Add(a, uint32(l+296)))
	ca = jC
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn4407(m, ca)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		e = ca
		f = S
		g = ak
		h = al
		i = am
		j = q
		k = 27
		goto a
	}
	goto bL
bM:
	m.G0 = x + 16
	goto bN
}
func Fn6928(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, hs, ht, hu, hv, hw, K, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, T, cz, eR, cA, cB, eS, cC, ad int32
	var cD, O, G, A, B, C, D, E, F, hO, hP, hQ, hR, hS, hT, hU int32
	var g, hV, hW, eT, eU, aK, bd, hX, eV, cE, hY, eW, eX, aj, be, hZ int32
	var eY, bf, h0, h1, h2, h3, h4, bg, h5, h6, h7, h8, bh, eZ, e0, e1 int32
	var h9, ia, ib, ic, id, ie, ig, cF, ih, ii, cG, bi, bj, cH, ij, e2 int32
	var ik, il, bk, im, in, e3, e4, io, ip, e5, iq, e6, e7, ir, e8, e9 int32
	var is, it, iu, iv, iw, ix, bl, iy, iz, iA, fa, iB, H, iC, iD, fb int32
	var fc, iE, an, ae, e, ac, d, iF, aL, iG, bm, iH, iI, iJ, iK, iL int32
	var aM, iM, iN, iO, iP, iQ, cI, bn, fd, cJ, fe, iR, iS, iT, iU, iV int32
	var iW, iX, cK, iY, ff, cL, cM, cN, iZ, fg, i0, i1, aA, i2, fh, i3 int32
	var i4, fi, cO, i5, fj, i6, i7, fk, fl, fm, i8, i9, ja, jb, jc, jd int32
	var aN, je, jf, jg, fn, fo, jh, cP, ji, V, fp, jj, bo, jk, jl, jm int32
	var bp, bq, jn, jo, br, jp, jq, cQ, fq, cR, jr, js, bs, bt, bu, cS int32
	var cT, jt, ju, jv, jw, jx, jy, cU, jz, jA, jB, bv, cV, bw, jC, jD int32
	var jE, jF, jG, jH, jI, cW, jJ, fr, jK, jL, bx, jM, fs, jN, jO, ft int32
	var fu, jP, jQ, jR, jS, jT, jU, cX, jV, jW, jX, fv, jY, fw, aO, ao int32
	var aB, ak, ap, jZ, aP, j0, by, j1, j2, j3, j4, j5, aQ, j6, j7, j8 int32
	var j9, ka, cY, bz, fx, cZ, fy, kb, kc, kd, ke, kf, kg, kh, c0, ki int32
	var fz, c1, c2, c3, kj, fA, kk, kl, aC, km, fB, kn, ko, fC, c4, kp int32
	var fD, kq, kr, fE, fF, fG, ks, kt, ku, kv, kw, kx, aR, ky, kz, kA int32
	var fH, kB, c5, kC, c, fI, aS, bA, U, kD, aT, kE, fJ, fK, fL, bB int32
	var bC, kF, aU, kG, kH, kI, kJ, kK, aq, kL, kM, kN, kO, kP, kQ, kR int32
	var c6, aV, c7, fM, fN, bD, bE, kS, kT, kU, kV, kW, kX, kY, bF, kZ int32
	var k0, fO, bG, bH, k1, k2, bI, k3, fP, fQ, k4, k5, aW, k6, fR, bJ int32
	var k7, fS, k8, fT, k9, aD, la, fU, lb, fV, c8, c9, lc, ld, le, da int32
	var lf, db, dc, dd, de, df, lg, lh, li, lj, lk, ll, ar, lm, ln, lo int32
	var fW, lp, fX, aE, fY, L, P, lq, bK, lr, aX, ls, lt, lu, lv, lw int32
	var bL, lx, ly, lz, lA, aY, fZ, f0, f1, lB, lC, lD, lE, lF, lG, lH int32
	var f2, lI, lJ, dg, dh, f3, af, di, bM, f4, lK, lL, dj, lM, f5, lN int32
	var lO, lP, lQ, f6, f7, lR, lS, lT, lU, lV, lW, lX, bN, lY, lZ, l1 int32
	var f8, l2, dk, l3, f9, aZ, l4, l5, l6, l7, l8, a0, l9, ma, mb, mc int32
	var md, bO, ga, gb, gc, gd, me, mf, mg, mh, mi, mj, mk, bP, ml, mm int32
	var ge, gf, gg, dl, mn, mo, a1, a2, a3, bQ, mp, gh, bR, mq, gi, mr int32
	var ms, a4, mt, gj, aF, gk, mu, gl, bS, mv, mw, gm, mx, aG, my, dm int32
	var mz, gn, mA, mB, dn, mC, mD, gp, mE, do, dp, dq, dr, mF, mG, mH int32
	var mI, mJ, mK, a5, mL, mM, mN, gq, mO, bT, mP, mQ, mR, f, mS, ds int32
	var mT, mU, mV, mW, mX, dt, mY, mZ, m0, du, ag, gr, m1, m2, m3, m4 int32
	var m5, m6, m7, dv, m8, m9, dw, gs, bU, na, nb, nc, gt, nd, ne, dx int32
	var nf, bV, ng, nh, gu, ni, gv, nj, gw, gx, nk, nl, nm, nn, no, np int32
	var dy, nq, nr, ns, gy, nt, gz, nu, nv, a6, gA, nw, gB, nx, ny, gC int32
	var nz, a7, I, nA, nB, aH, nC, nD, nE, bW, nF, nG, bX, nH, dz, dA int32
	var nI, nJ, bY, bZ, as, al, nK, nL, nM, nN, nO, nP, dB, nQ, nR, nS int32
	var b0, dC, b1, nT, nU, nV, nW, nX, nY, nZ, dD, n0, gD, n1, n2, b2 int32
	var n3, gE, n4, n5, gF, gG, n6, n7, n8, n9, oa, ob, dE, oc, od, oe int32
	var gH, of, ah, og, gI, dF, oh, oi, oj, b3, ok, ol, om, dG, on, at int32
	var au, av, aw, oo, op, oq, gJ, gK, dH, dI, dJ, or, gL, gM, gN, gO int32
	var gP, W, X, Y, Z, aa, dK, Q, S, R, dL, ab, ai, os, gQ, ot int32
	var ou, gR, ov, gS, b4, am, ow, ox, b5, oy, oz, oA, dM, oB, dN, oC int32
	var oD, gT, oE, oF, oG, oH, oI, b6, oJ, oK, oL, oM, dO, dP, a8, gU int32
	var oN, oO, oP, oQ, oR, oS, oT, gV, oU, oV, dQ, dR, oW, gW, oX, oY int32
	var gX, oZ, o0, o1, o2, o3, o4, o5, b7, o6, o7, o8, gY, o9, gZ, dS int32
	var pa, g0, pb, pc, b8, pd, pe, aI, pf, pg, b9, ph, pi, ca, pj, pk int32
	var dT, dU, pl, pm, cb, dV, a9, ba, pn, po, pp, pq, pr, ps, dW, pt int32
	var pu, pv, cc, dX, cd, pw, px, py, pz, pA, pB, pC, dY, pD, g1, pE int32
	var pF, ce, pG, g2, pH, pI, g3, g4, pJ, pK, pL, pM, pN, pO, dZ, pP int32
	var pQ, pR, g5, pS, bb, pT, g6, g7, aJ, ax, ay, az, pU, pV, pW, d0 int32
	var pX, d1, bc, cf, cg, pY, pZ, p0, ch, p1, p2, p3, g8, d2, d3, d4 int32
	var p4, g9, ha, ci, hb, hc, hd, he, hf, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, p5, hg, p6, p7, hh, p8, cw, p9, hi, hj int32
	var hk, qa, hl, d5, d6, cx, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, qb, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, qc, hm, qd, qe, qf, qg, qh, hn, qi, qj, ey, ho, qk, ql int32
	var qm, qn, qo, qp, qq, hp, qr, qs, cy, qt, ez, eA, qu, hq, qv, qw int32
	var qx, qy, qz, qA, qB, qC, hr, qD, qE, qF, qG, qH, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, qI, qJ, eQ, qK, qL int32
	var qM, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, qN, qO, qP, qQ, qR, qS, N, qT, qU, qV int32
	_, _ = lN, p2
	J = 0
	hs = m.G1
	if hs == 2 {
		goto F
	}
	T = l0
	cz = J
	eR = J
	cA = J
	cB = J
	eS = J
	cC = J
	ad = J
	cD = J
	O = J
	G = J
	A = J
	B = J
	C = J
	D = J
	E = J
	F = J
G:
	hO = m.G1
	if hO == 2 {
		goto H
	}
	g = J
I:
	hV = m.G1
	if hV == 0 {
		goto J
	}
	aj = eR
	be = eS
K:
	hZ = m.G1
	eY = 0
	if base.B2i32(hZ == eY)|base.B2i32(g == eY) != 0 {
		goto L
	}
	H = cB
M:
	iC = m.G1
	if iC == 0 {
		goto N
	}
	an = cz
	ae = cA
	e = be
	ac = cC
	d = cD
O:
	iF = m.G1
	if iF == 0 {
		goto P
	}
	aL = T
Q:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(g == 1) != 0 {
		goto R
	}
	cP = aj
S:
	ji = m.G1
	if ji == 0 {
		d5 = aL
		d6 = an
		cx = cP
		d7 = ae
		d8 = H
		d9 = ac
		ea = ad
		eb = O
		ec = G
		ed = A
		ee = B
		ef = C
		eg = D
		eh = E
		ei = F
		goto h
	}
	V = aL
	fp = cP
T:
	jj = m.G1
	if jj != 0 {
		goto U
	}
	bo = base.B2i32(V == 2)
V:
	jk = m.G1
	if jk == 0 {
		goto W
	}
	bs = V
	bt = an
	bu = bo
	cS = ae
	cT = ac
X:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
	fw = cS
Z:
	aO = bs
	ao = bt
	aB = bu
	ak = fw
	ap = cT
c:
	jZ = m.G1
	if jZ == 0 {
		goto aa
	}
	aP = aO
ab:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(g == 3) != 0 {
		goto ac
	}
	c5 = aB
ad:
	kC = m.G1
	if kC == 0 {
		d5 = aP
		d6 = ao
		cx = c5
		d7 = ak
		d8 = H
		d9 = ap
		ea = ad
		eb = O
		ec = G
		ed = A
		ee = B
		ef = C
		eg = D
		eh = E
		ei = F
		goto h
	}
	c = aP
	fI = ao
	aS = c5
	bA = ak
	U = ap
ae:
	kD = m.G1
	if kD != 0 {
		goto af
	}
	aT = base.B2i32(127 < uint32(d))
ag:
	kE = m.G1
	if kE == 0 {
		goto ah
	}
	bB = aS
	bC = ad
ai:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(g == 4) != 0 {
		goto aj
	}
	fX = bA
ak:
	aE = aT
	fY = bB
	L = fX
	P = bC
al:
	lq = m.G1
	if lq == 0 {
		goto am
	}
	bK = fY
an:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(g == 5) != 0 {
		goto ao
	}
	dk = bK
ap:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(g == 6) != 0 {
		goto aq
	}
	bT = dk
ar:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	f = bT
at:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
	gz = aE
av:
	nu = m.G1
	nv = m.G1
	if nv != 0 {
		goto aw
	}
	a6 = base.B2i32(d == 0)
ax:
	if a6 != 0 {
		goto ay
	}
	gA = 1
az:
	if gA == 0 {
		cj = a6
		ck = L
		cl = H
		cm = U
		cn = P
		co = O
		cp = G
		cq = A
		cr = B
		cs = C
		ct = D
		cu = E
		cv = F
		goto i
	}
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(g == 9) != 0 {
		goto aA
	}
	gC = a6
aB:
	nz = m.G1
	if nz == 0 {
		goto aC
	}
	a7 = gC
	I = O
aD:
	nA = m.G1
	if nA == 0 {
		goto aE
	}
	bY = a7
	bZ = H
	as = U
	al = G
aF:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(g == 10) != 0 {
		goto aG
	}
	ah = bZ
aH:
	og = m.G1
	if og == 0 {
		goto aI
	}
	dF = bY
aJ:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(g == 11) != 0 {
		goto aK
	}
	b3 = dF
aL:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(g == 12) != 0 {
		goto aM
	}
	dG = b3
aN:
	on = m.G1
	if on == 0 {
		gK = dG
		dH = ah
		dI = as
		dJ = al
		goto aO
	}
	at = dG
	au = ah
	av = as
	aw = al
b:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(g == 13) != 0 {
		goto aP
	}
	gJ = at
aQ:
	gK = gJ
	dH = au
	dI = av
	dJ = aw
aO:
	or = m.G1
	if or == 0 {
		goto aR
	}
	gM = gK
	gN = L
	gO = dH
	gP = dI
	W = B
	X = C
	Y = D
	Z = E
	aa = F
aS:
	dK = gM
	Q = gN
	S = gO
	R = gP
	dL = P
	ab = dJ
	ai = A
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(g == 14) != 0 {
		goto aU
	}
	gR = dK
aV:
	ov = m.G1
	if ov == 0 {
		goto aW
	}
	b4 = gR
	am = dL
aX:
	ow = m.G1
	if ow == 0 {
		goto aY
	}
	b5 = b4
aZ:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(g == 15) != 0 {
		goto a0
	}
	dM = b5
a1:
	oB = m.G1
	if oB == 0 {
		dS = dM
		goto a2
	}
	dN = dM
a3:
	oC = m.G1
	if oC == 0 {
		goto a4
	}
a5:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(g == 16) != 0 {
		goto a6
	}
	gZ = dN
a7:
	dS = gZ
a2:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(g == 17) != 0 {
		goto a8
	}
	b8 = dS
a9:
	pd = m.G1
	if pd == 0 {
		goto ba
	}
	cb = b8
	dV = am
	a9 = ab
	ba = ai
bb:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(g == 18) != 0 {
		goto bc
	}
	bb = dV
bd:
	pT = m.G1
	if pT == 0 {
		goto be
	}
	g7 = cb
bf:
	aJ = g7
	ax = bb
	ay = a9
	az = ba
d:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(g == 19) != 0 {
		goto bg
	}
	d0 = aJ
bh:
	pX = m.G1
	if pX == 0 {
		g8 = d0
		d2 = ax
		d3 = ay
		d4 = az
		goto bi
	}
	d1 = d0
	bc = ax
	cf = ay
	cg = az
bj:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(g == 20) != 0 {
		goto bk
	}
	ch = d1
bl:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(g == 21) != 0 {
		goto bm
	}
bn:
	g8 = ch
	d2 = bc
	d3 = cf
	d4 = cg
bi:
	p4 = m.G1
	if p4 == 0 {
		goto bo
	}
	hc = g8
	hd = Q
	he = S
	hf = R
bp:
	cj = hc
	ck = hd
	cl = he
	cm = hf
	cn = d2
	co = I
	cp = d3
	cq = d4
	cr = W
	cs = X
	ct = Y
	cu = Z
	cv = aa
i:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(g == 22) != 0 {
		goto bq
	}
	hh = c
br:
	p8 = m.G1
	if p8 == 0 {
		goto bs
	}
	hl = hh
bt:
	d5 = hl
	d6 = cj
	cx = f
	d7 = ck
	d8 = cl
	d9 = cm
	ea = cn
	eb = co
	ec = cp
	ed = cq
	ee = cr
	ef = cs
	eg = ct
	eh = cu
	ei = cv
h:
	qb = m.G1
	if qb == 0 {
		goto bu
	}
	ej = d5
	ek = d6
	el = cx
	em = d7
	en = d8
	eo = d9
	ep = ea
	eq = eb
	er = ec
	es = ed
	et = ee
	eu = ef
	ev = eg
	ew = eh
	ex = ei
bv:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(g == 23) != 0 {
		goto bw
	}
bx:
	qH = m.G1
	if qH == 0 {
		goto by
	}
	eB = ej
	eC = ek
	eD = el
	eE = em
	eF = en
	eG = eo
	eH = ep
	eI = eq
	eJ = er
	eK = es
	eL = et
	eM = eu
	eN = ev
	eO = ew
	eP = ex
j:
	qI = m.G1
	if qI == 0 {
		goto bz
	}
	eQ = eB
bA:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(g == 24) != 0 {
		goto bB
	}
bC:
	qM = m.G1
	if qM == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 68
	hw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(K)))
	hy = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(K)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(K)+20))
	hC = *(*int32)(unsafe.Add(a, uint32(K)+24))
	hD = *(*int32)(unsafe.Add(a, uint32(K)+28))
	hE = *(*int32)(unsafe.Add(a, uint32(K)+32))
	hF = *(*int32)(unsafe.Add(a, uint32(K)+36))
	hG = *(*int32)(unsafe.Add(a, uint32(K)+40))
	hH = *(*int32)(unsafe.Add(a, uint32(K)+44))
	hI = *(*int32)(unsafe.Add(a, uint32(K)+48))
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+52))
	hK = *(*int32)(unsafe.Add(a, uint32(K)+56))
	hL = *(*int32)(unsafe.Add(a, uint32(K)+60))
	hM = *(*int32)(unsafe.Add(a, uint32(K)+64))
	hN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	T = hx
	cz = hN
	eR = hy
	cA = hB
	cB = hA
	eS = hz
	cC = hC
	ad = hD
	cD = hE
	O = hF
	G = hG
	A = hH
	B = hI
	C = hJ
	D = hK
	E = hL
	F = hM
	goto G
a:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = z
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 4
	qS = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = y
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 68
	m.StepsLeft = b
	return 0
H:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	g = hU
	goto I
J:
	hW = m.G0
	eT = hW - 48
	m.G0 = eT
	if T == 0 {
		goto k
	}
	if T&3 != 0 {
		goto k
	}
	aK = T + 4
e:
	bd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bd == 0 {
		goto bE
	}
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if hX&8220 != 0 {
		goto bF
	}
	eW = bd
bG:
	eX = eW
bH:
	aj = eT
	be = eX
	goto K
k:
	switch T {
	case 0:
		aK = 18728596
		goto e
	default:
	case 2:
		goto bI
	case 6:
		goto bJ
	}
	if T&1 != 0 {
		goto bK
	}
	eU = 18730076
bL:
	aK = eU
	goto e
bJ:
	aK = 18728592
	goto e
bI:
	aK = 18728588
	goto e
bK:
	eU = 18728524
	goto bL
bE:
	eX = 0
	goto bH
bF:
	eV = bd
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(eV+20)))
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if hY&8220 != 0 {
		eV = cE
		goto bM
	}
	eW = cE
	goto bG
L:
	bf = 0
	h0 = m.G1
	if h0 == 2 {
		goto bN
	}
	bh = be
	eZ = bf
	e0 = bf
	e1 = bf
bO:
	h9 = m.G1
	if h9 == 2 {
		goto bP
	}
	cF = bf
bQ:
	ih = m.G1
	if ih == 0 {
		goto bR
	}
	bi = eZ
	bj = e0
	cH = e1
bS:
	ij = m.G1
	e2 = 0
	if base.B2i32(ij == e2)|base.B2i32(cF == e2) != 0 {
		goto bT
	}
	bk = bh
bU:
	im = m.G1
	in = m.G1
	if in != 0 {
		goto bV
	}
	e3 = base.B2i32(bk == 2)
bW:
	if e3 != 0 {
		goto bX
	}
	e4 = 1
bY:
	if e4 != 0 {
		goto bZ
	}
	e7 = bi
b0:
	ir = m.G1
	if ir == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iB = m.G1
	if iB == 1 {
		h = T
		i = cz
		j = aj
		k = cA
		l = cB
		n = be
		o = cC
		p = ad
		q = cD
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 0
		goto a
	}
	H = fa
	goto M
bN:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 16
	h4 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = h5
	eZ = h8
	e0 = h6
	e1 = h7
	goto bO
m:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = e9
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = e8
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = bi
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 16
	fa = 0
	goto l
bP:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	cF = ig
	goto bQ
bR:
	ii = m.G0
	cG = ii - 16
	m.G0 = cG
	bi = 2
	bj = cG + 15
	cH = cG
	goto bS
bT:
	m.StepsLeft = b - 1
	ik = Fn8321(m, bh, bj, 4561)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		e8 = bh
		e9 = 0
		goto m
	}
	bk = ik
	goto bU
bV:
	e3 = bj
	goto bW
bX:
	e4 = im
	goto bY
bZ:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(cF == 1) != 0 {
		goto b2
	}
	e6 = bi
b3:
	e7 = e6
	goto b0
b2:
	m.StepsLeft = b - 1
	ip = Fn7450(m, bk)
	a = m.M
	b = m.StepsLeft
	e5 = 1
	iq = m.G1
	if iq == e5 {
		e8 = bk
		e9 = e5
		goto m
	}
	e6 = ip
	goto b3
b1:
	m.G0 = cH + 16
	fa = e7
	goto l
N:
	iD = *(*int32)(unsafe.Add(a, uint32(T+28)))
	fb = 2
	*(*int32)(unsafe.Add(a, uint32(aj)+44)) = fb
	fc = T + 16
	iE = *(*int32)(unsafe.Add(a, uint32(fc)))
	an = fc
	ae = fb
	e = aj
	ac = iE
	d = iD
	goto O
P:
	switch ac {
	case 0:
	default:
		c = T
		fI = an
		aS = aj
		bA = ae
		U = ac
		goto ae
	case 2:
		V = T
		fp = aj
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	aL = e + 16
	goto Q
R:
	bm = 0
	iH = m.G1
	if iH == 2 {
		goto b4
	}
	cI = 16938196
	bn = aL
	fd = bm
	cJ = bm
	fe = bm
b5:
	iR = m.G1
	if iR == 2 {
		goto b6
	}
	cK = bm
b7:
	iY = m.G1
	if iY == 0 {
		goto b8
	}
	cM = fd
	cN = fe
b9:
	iZ = m.G1
	fg = 0
	if base.B2i32(iZ == fg)|base.B2i32(cK == fg) != 0 {
		goto ca
	}
	aA = cM
cb:
	i2 = m.G1
	if i2 == 0 {
		goto cc
	}
	cO = cJ
cd:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(cK == 1) != 0 {
		goto ce
	}
cf:
	i7 = m.G1
	if i7 == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fo = 1
	jh = m.G1
	if jh == fo {
		h = aL
		i = an
		j = aj
		k = ae
		l = H
		n = e
		o = ac
		p = ad
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = fo
		goto a
	}
	cP = fn
	goto S
b4:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 20
	iL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(aM)))
	iN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cI = iM
	bn = iQ
	fd = iN
	cJ = iO
	fe = iP
	goto b5
o:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = fm
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cI
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = fl
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = cN
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 20
	fn = 0
	goto n
b6:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	cK = iX
	goto b7
b8:
	ff = m.G0
	cL = ff - 16
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = bn
	cM = ff
	cN = cL
	goto b9
ca:
	m.StepsLeft = b - 1
	i0 = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		fk = cM
		fl = cJ
		fm = 0
		goto o
	}
	aA = i0
	goto cb
cc:
	fh = aA + 16
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if i3&32 != 0 {
		goto ch
	}
	fi = fh
ci:
	cO = fi
	goto cd
ch:
	i4 = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = i4
	goto ci
ce:
	m.StepsLeft = b - 1
	Fn7335(m, aA, cO, cI, bn)
	a = m.M
	b = m.StepsLeft
	fj = 1
	i6 = m.G1
	if i6 == fj {
		fk = aA
		fl = cO
		fm = fj
		goto o
	}
	goto cf
cg:
	m.G0 = cN + 16
	fn = aA
	goto n
U:
	bo = fp
	goto V
W:
	if bo != 0 {
		aO = V
		ao = an
		aB = bo
		ak = ae
		ap = ac
		goto c
	}
	jl = base.B2i32(d <= 0)
	if d <= 0 {
		aO = V
		ao = an
		aB = jl
		ak = ae
		ap = ac
		goto c
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if jm&32 == 0 {
		goto cj
	}
	jo = *(*int32)(unsafe.Add(a, uint32(V+44)))
	br = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = base.B2i32(br == -1)
	if br == -1 {
		aO = V
		ao = jp
		aB = br
		ak = ae
		ap = ac
		goto c
	}
	jq = *(*int32)(unsafe.Add(a, uint32(V+48)))
	cQ = br
	fq = ac
	cR = jq
ck:
	jr = *(*int32)(unsafe.Add(a, uint32(V+12)))
	js = *(*int32)(unsafe.Add(a, uint32(cR)))
	bs = js - cQ
	bt = jr
	bu = cQ
	cS = cR
	cT = fq
	goto X
cj:
	bp = V + 36
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	jn = base.B2i32(bq == -1)
	if bq == -1 {
		aO = V
		ao = jn
		aB = bq
		ak = ae
		ap = bp
		goto c
	}
	cQ = bq
	fq = bp
	cR = bp + d<<2
	goto ck
Y:
	ju = m.G1
	if ju == 2 {
		goto cl
	}
	bv = bt
	cV = bu
	bw = bs
cm:
	jC = m.G1
	if jC == 2 {
		goto cn
	}
	cW = 0
co:
	jJ = m.G1
	fr = 0
	if base.B2i32(jJ == fr)|base.B2i32(cW == fr) != 0 {
		goto cp
	}
	bx = bw
cq:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(cW == 1) != 0 {
		goto cr
	}
cs:
	jO = m.G1
	if jO == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jY = m.G1
	if jY == 1 {
		h = bs
		i = bt
		j = bu
		k = cS
		l = H
		n = e
		o = cT
		p = ad
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 2
		goto a
	}
	fw = fv
	goto Z
cl:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 12
	jy = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(cU)))
	jA = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	bv = jz
	cV = jA
	bw = jB
	goto cm
q:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = fu
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bv
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = ft
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 12
	fv = 0
	goto p
cn:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	cW = jI
	goto co
cp:
	m.StepsLeft = b - 1
	jK = Fn7512(m, bv, cV, bw)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		ft = bw
		fu = 0
		goto q
	}
	bx = jK
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn7498(m, bx, bv)
	a = m.M
	b = m.StepsLeft
	fs = 1
	jN = m.G1
	if jN == fs {
		ft = bx
		fu = fs
		goto q
	}
	goto cs
ct:
	fv = bx
	goto p
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	aP = e + 32
	goto ab
ac:
	by = 0
	j1 = m.G1
	if j1 == 2 {
		goto cu
	}
	cY = 16939051
	bz = aP
	fx = by
	cZ = by
	fy = by
cv:
	kb = m.G1
	if kb == 2 {
		goto cw
	}
	c0 = by
cx:
	ki = m.G1
	if ki == 0 {
		goto cy
	}
	c2 = fx
	c3 = fy
cz:
	kj = m.G1
	fA = 0
	if base.B2i32(kj == fA)|base.B2i32(c0 == fA) != 0 {
		goto cA
	}
	aC = c2
cB:
	km = m.G1
	if km == 0 {
		goto cC
	}
	c4 = cZ
cD:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(c0 == 1) != 0 {
		goto cE
	}
cF:
	kr = m.G1
	if kr == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kB = m.G1
	if kB == 1 {
		h = aP
		i = ao
		j = aB
		k = ak
		l = H
		n = e
		o = ap
		p = ad
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 3
		goto a
	}
	c5 = fH
	goto ad
cu:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 20
	j5 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(j5)))
	j6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cY = j6
	bz = ka
	fx = j7
	cZ = j8
	fy = j9
	goto cv
s:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = fG
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cY
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = c3
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 20
	fH = 0
	goto r
cw:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	c0 = kh
	goto cx
cy:
	fz = m.G0
	c1 = fz - 16
	m.G0 = c1
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = bz
	c2 = fz
	c3 = c1
	goto cz
cA:
	m.StepsLeft = b - 1
	kk = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		fE = c2
		fF = cZ
		fG = 0
		goto s
	}
	aC = kk
	goto cB
cC:
	fB = aC + 16
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if kn&32 != 0 {
		goto cH
	}
	fC = fB
cI:
	c4 = fC
	goto cD
cH:
	ko = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = ko
	goto cI
cE:
	m.StepsLeft = b - 1
	Fn7335(m, aC, c4, cY, bz)
	a = m.M
	b = m.StepsLeft
	fD = 1
	kq = m.G1
	if kq == fD {
		fE = aC
		fF = c4
		fG = fD
		goto s
	}
	goto cF
cG:
	m.G0 = c3 + 16
	fH = aC
	goto r
af:
	aT = fI
	goto ag
ah:
	if aT == 0 {
		goto cJ
	}
	if 536870912 <= uint32(d) {
		ej = c
		ek = aT
		el = aS
		em = bA
		en = H
		eo = U
		ep = ad
		eq = O
		er = G
		es = A
		et = B
		eu = C
		ev = D
		ew = E
		ex = F
		goto bv
	}
	bB = e + 44
	bC = d << 3
	goto ai
cJ:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	fJ = d << 3
	fK = (fJ + 15) & -16
	fL = aS - fK
	m.G0 = fL
	aE = fK
	fY = aS
	L = fL
	P = fJ
	goto al
aj:
	aU = 0
	kG = m.G1
	if kG == 2 {
		goto cK
	}
	c6 = bB
	aV = bC
	c7 = 1
	fM = aU
	fN = aU
	bD = aU
	bE = aU
cL:
	kS = m.G1
	if kS == 2 {
		goto cM
	}
	bF = aU
cN:
	kZ = m.G1
	if kZ == 0 {
		goto cO
	}
	bG = fM
	bH = fN
cP:
	k1 = m.G1
	if k1 == 0 {
		goto cQ
	}
	bI = c6
cR:
	k3 = m.G1
	fP = 0
	if base.B2i32(k3 == fP)|base.B2i32(bF == fP) != 0 {
		goto cS
	}
cT:
	k5 = m.G1
	if k5 == 0 {
		goto cU
	}
	aW = bI
cV:
	k6 = m.G1
	if k6 == 0 {
		goto cW
	}
	bJ = bG
cX:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(bF == 1) != 0 {
		goto cY
	}
	aD = bJ
cZ:
	la = m.G1
	if la == 0 {
		goto c0
	}
	c8 = bD
	c9 = bE
c1:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(bF == 2) != 0 {
		goto c2
	}
	da = aW
c3:
	lf = m.G1
	if lf == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lp = m.G1
	if lp == 1 {
		h = c
		i = aT
		j = bB
		k = bA
		l = H
		n = e
		o = U
		p = bC
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 4
		goto a
	}
	fX = fW
	goto ak
cK:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 28
	kK = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(aq)))
	kM = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	kQ = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	kR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	c6 = kL
	aV = kR
	c7 = kM
	fM = kN
	fN = kO
	bD = kP
	bE = kQ
	goto cL
f:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = df
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = dd
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = de
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 28
	fW = 0
	goto t
cM:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	bF = kY
	goto cN
cO:
	k0 = m.G0
	fO = k0 - 16
	m.G0 = fO
	bG = base.B2i32(0 <= aV)
	bH = fO
	goto cP
cQ:
	if bG != 0 {
		aW = c6
		goto cV
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[11]))
	bI = k2
	goto cR
cS:
	fQ = 0
	m.StepsLeft = b - 1
	Fn3887(m, bI, 16963171, fQ)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		db = bI
		dc = bG
		dd = bD
		de = bE
		df = fQ
		goto f
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	fR = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = fR
	bJ = fR
	goto cX
cY:
	fS = 0
	m.StepsLeft = b - 1
	k8 = Fn4353(m, bJ, fS, 32794, 1610612736, fS, 16)
	a = m.M
	b = m.StepsLeft
	fT = 1
	k9 = m.G1
	if k9 == fT {
		db = aW
		dc = bJ
		dd = bD
		de = bE
		df = fT
		goto f
	}
	aD = k8
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	fU = aD + 12
	lb = 0
	*(*uint8)(unsafe.Add(a, uint32(fU))) = uint8(lb)
	fV = aD + 4
	*(*int64)(unsafe.Add(a, uint32(fV))) = 0
	*(*int32)(unsafe.Add(a, uint32(aW))) = aD
	c8 = fU
	c9 = fV
	goto c1
c2:
	m.StepsLeft = b - 1
	ld = Fn4485(m, aV)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		db = aW
		dc = aD
		dd = c8
		de = c9
		df = 2
		goto f
	}
	da = ld
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c7)
	m.G0 = bH + 16
	fW = da
	goto t
am:
	if P != 0 {
		goto c5
	}
c6:
	bK = U + 20
	goto an
c5:
	base.MemoryFill(m, L, int32(0), P)
	goto c6
ao:
	aX = 0
	ls = m.G1
	if ls == 2 {
		goto c7
	}
	aY = bK
	fZ = aX
	f0 = aX
	f1 = aX
c8:
	lB = m.G1
	if lB == 2 {
		goto c9
	}
	f2 = aX
da:
	lI = m.G1
	if lI == 0 {
		goto db
	}
	af = fZ
	di = f0
	bM = f1
	f4 = aX
dc:
	lK = m.G1
	if lK == 0 {
		goto dd
	}
	dj = aY
de:
	lM = m.G1
	f5 = 0
	if base.B2i32(lM == f5)|base.B2i32(f2 == f5) != 0 {
		goto df
	}
dg:
	lP = m.G1
	if lP == 0 {
		goto dh
	}
	f6 = bM
di:
	f7 = f6
dj:
	lR = m.G1
	if lR == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	l2 = m.G1
	if l2 == 1 {
		h = c
		i = aE
		j = bK
		k = L
		l = H
		n = e
		o = U
		p = P
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 5
		goto a
	}
	dk = f8
	goto ap
c7:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 16
	lw = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(bL)))
	ly = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aY = lx
	fZ = ly
	f0 = lA
	f1 = lz
	goto c8
dl:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = 0
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dj
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = di
	lY = m.G2
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l1 + 16
	f8 = 0
	goto u
c9:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 4
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	f2 = lH
	goto da
db:
	lJ = m.G0
	dg = lJ - 32
	m.G0 = dg
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(dg)+24)) = dh
	f3 = *(*int32)(unsafe.Add(a, uint32(aY+68)))
	af = dg
	di = f3
	bM = dh
	f4 = base.B2i32(f3 == dh)
	goto dc
dd:
	if f4 != 0 {
		f7 = bM
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 3910
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aY
	lL = *(*int32)(unsafe.Add(a, uint32(aY+60)))
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = lL
	dj = af + 12
	goto de
df:
	m.StepsLeft = b - 1
	lN = Fn7370(m, di, 3914, dj)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto dl
	}
	goto dg
dh:
	lQ = *(*int32)(unsafe.Add(a, uint32(af)+24))
	f6 = lQ
	goto di
dk:
	m.G0 = af + 32
	f8 = f7
	goto u
aq:
	f9 = 2
	aZ = 0
	l4 = m.G1
	if l4 == f9 {
		goto dm
	}
	bO = f9
	ga = aZ
	gb = aZ
	gc = aZ
	gd = aZ
dn:
	me = m.G1
	if me == 2 {
		goto do
	}
	bP = aZ
dp:
	ml = m.G1
	if ml == 0 {
		goto dq
	}
	a1 = ga
	a2 = gb
	a3 = gc
	bQ = gd
dr:
	mp = m.G1
	if mp == 0 {
		goto ds
	}
	bR = bO
dt:
	mq = m.G1
	gi = 0
	if base.B2i32(mq == gi)|base.B2i32(bP == gi) != 0 {
		goto du
	}
	a4 = a1
dv:
	mt = m.G1
	if mt == 0 {
		goto dw
	}
	aF = bR
	gk = a4
dx:
	mu = m.G1
	if mu == 0 {
		goto dy
	}
	bS = gk
dz:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(bP == 1) != 0 {
		goto dA
	}
	aG = bS
dB:
	my = m.G1
	if my == 0 {
		goto dC
	}
	dm = a2
dD:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(bP == 2) != 0 {
		goto dE
	}
	dn = aF
dF:
	mC = m.G1
	if mC == 0 {
		goto dG
	}
dH:
	gp = aG
dI:
	mE = m.G1
	if mE == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mO = m.G1
	if mO == 1 {
		h = c
		i = aE
		j = dk
		k = L
		l = H
		n = e
		o = U
		p = P
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 6
		goto a
	}
	bT = gq
	goto ar
dm:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 20
	l8 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ma = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	mb = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	mc = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	md = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	bO = l9
	ga = md
	gb = ma
	gc = mb
	gd = mc
	goto dn
g:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = dr
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = do
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = bQ
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 20
	gq = 0
	goto v
do:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	bP = mk
	goto dp
dq:
	mm = m.G0
	ge = mm - 16
	m.G0 = ge
	gf = bO + 17
	gg = 24
	if uint32(gg) < uint32(gf) {
		goto dK
	}
	dl = gg
dL:
	m.StepsLeft = b - 1
	mn = Fn4472(m, dl)
	a = m.M
	b = m.StepsLeft
	mo = *(*int32)(unsafe.Add(a, _consts[13]))
	a1 = base.B2i32(mn == 0)
	a2 = dl
	a3 = ge
	bQ = mo
	goto dr
dK:
	dl = gf
	goto dL
ds:
	if a1 != 0 {
		aF = bO
		gk = a1
		goto dx
	}
	gh = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = gh
	bR = gh
	goto dt
du:
	m.StepsLeft = b - 1
	mr = Fn4356(m, bR, bQ, 5, a2)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		do = bR
		dp = a1
		dq = a2
		dr = 0
		goto g
	}
	a4 = mr
	goto dv
dw:
	gj = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+16))) = uint8(gj)
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = gj
	gp = a4
	goto dI
dy:
	gl = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = gl
	bS = gl
	goto dz
dA:
	m.StepsLeft = b - 1
	mw = Fn4356(m, bS, bQ, 8197, 24)
	a = m.M
	b = m.StepsLeft
	gm = 1
	mx = m.G1
	if mx == gm {
		do = aF
		dp = bS
		dq = a2
		dr = gm
		goto g
	}
	aG = mw
	goto dB
dC:
	*(*int32)(unsafe.Add(a, uint32(aG+20))) = aF
	*(*int64)(unsafe.Add(a, uint32(aG+12))) = 0
	dm = aG + 16
	goto dD
dE:
	gn = 1
	m.StepsLeft = b - 1
	mA = Fn4508(m, aF, gn)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == gn {
		do = aF
		dp = aG
		dq = dm
		dr = 2
		goto g
	}
	dn = mA
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	mD = 0
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(mD)
	goto dH
dJ:
	m.G0 = a3 + 16
	gq = gp
	goto v
as:
	m.StepsLeft = b - 1
	mQ = Fn7455(m, bT, 16939952, 2)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		h = c
		i = aE
		j = bT
		k = L
		l = H
		n = e
		o = U
		p = P
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 7
		goto a
	}
	f = mQ
	goto at
au:
	ds = 0
	mT = m.G1
	if mT == 2 {
		goto dM
	}
	du = f
	ag = H
	gr = ds
dN:
	m1 = m.G1
	if m1 == 2 {
		goto dO
	}
	dv = ds
dP:
	m8 = m.G1
	if m8 == 0 {
		goto dQ
	}
	gs = ds
	bU = gr
dR:
	na = m.G1
	if na == 0 {
		goto dS
	}
dT:
	nc = m.G1
	gt = 0
	if base.B2i32(nc == gt)|base.B2i32(dv == gt) != 0 {
		goto dU
	}
	dx = ag
dV:
	nf = m.G1
	if nf == 0 {
		goto dW
	}
dX:
	bV = dx
dY:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(dv == 1) != 0 {
		goto dZ
	}
	gv = bV
d0:
	nj = m.G1
	if nj == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nt = m.G1
	if nt == 1 {
		h = c
		i = aE
		j = f
		k = L
		l = H
		n = e
		o = U
		p = P
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 8
		goto a
	}
	gz = gy
	goto av
dM:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 12
	mX = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = *(*int32)(unsafe.Add(a, uint32(dt)))
	mZ = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	du = mY
	ag = mZ
	gr = m0
	goto dN
x:
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = gx
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 4
	np = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = du
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = bU
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 12
	gy = 0
	goto w
dO:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	dv = m7
	goto dP
dQ:
	m9 = m.G0
	dw = m9 - 16
	m.G0 = dw
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = ag
	gs = base.B2i32(ag == 0)
	bU = dw
	goto dR
dS:
	if gs != 0 {
		goto y
	}
	if ag&3 != 0 {
		goto y
	}
	nb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if nb&31 == 5 {
		bV = ag
		goto dY
	}
y:
	goto dT
dU:
	m.StepsLeft = b - 1
	nd = Fn5985(m, ag, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		gw = ag
		gx = 0
		goto x
	}
	dx = nd
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dx
	goto dX
dZ:
	m.StepsLeft = b - 1
	nh = Fn7523(m, du, bV)
	a = m.M
	b = m.StepsLeft
	gu = 1
	ni = m.G1
	if ni == gu {
		gw = bV
		gx = gu
		goto x
	}
	gv = nh
	goto d0
d1:
	m.G0 = bU + 16
	gy = gv
	goto w
aw:
	a6 = gz
	goto ax
ay:
	gA = nu
	goto az
aA:
	gB = 1
	m.StepsLeft = b - 1
	nx = Fn7455(m, f, 16990496, gB)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == gB {
		h = c
		i = a6
		j = f
		k = L
		l = H
		n = e
		o = U
		p = P
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 9
		goto a
	}
	gC = nx
	goto aB
aC:
	a7 = base.B2i32(c == 2)
	I = c + 36
	goto aD
aE:
	if a7 != 0 {
		at = a7
		au = H
		av = U
		aw = G
		goto b
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if nB == 0 {
		eB = c
		eC = a7
		eD = f
		eE = L
		eF = H
		eG = U
		eH = P
		eI = I
		eJ = G
		eK = A
		eL = B
		eM = C
		eN = D
		eO = E
		eP = F
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	nC = base.B2i32(aH <= 0)
	if aH <= 0 {
		at = nC
		au = H
		av = aH
		aw = G
		goto b
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if nD&32 != 0 {
		goto d2
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	nH = base.B2i32(bX == -1)
	if bX == -1 {
		at = nH
		au = bX
		av = aH
		aw = G
		goto b
	}
	dz = bX
	dA = I + aH<<2
d3:
	nI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	nJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	bY = nJ - dz
	bZ = dz
	as = dA
	al = nI
	goto aF
d2:
	nE = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bW = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = base.B2i32(bW == -1)
	if bW == -1 {
		at = nF
		au = bW
		av = aH
		aw = G
		goto b
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	dz = bW
	dA = nG
	goto d3
aG:
	nL = m.G1
	if nL == 2 {
		goto d4
	}
	b0 = al
	dC = bZ
	b1 = bY
d5:
	nT = m.G1
	if nT == 2 {
		goto d6
	}
	dD = 0
d7:
	n0 = m.G1
	gD = 0
	if base.B2i32(n0 == gD)|base.B2i32(dD == gD) != 0 {
		goto d8
	}
	b2 = b1
d9:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(dD == 1) != 0 {
		goto ea
	}
eb:
	n5 = m.G1
	if n5 == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	of = m.G1
	if of == 1 {
		h = c
		i = bY
		j = f
		k = L
		l = bZ
		n = e
		o = as
		p = P
		q = d
		r = I
		s = al
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 10
		goto a
	}
	ah = gH
	goto aH
d4:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 12
	nP = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(dB)))
	nR = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	b0 = nQ
	dC = nR
	b1 = nS
	goto d5
A:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = gG
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = b0
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = gF
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 12
	gH = 0
	goto z
d6:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 4
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	dD = nZ
	goto d7
d8:
	m.StepsLeft = b - 1
	n1 = Fn7512(m, b0, dC, b1)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		gF = b1
		gG = 0
		goto A
	}
	b2 = n1
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn7498(m, b2, b0)
	a = m.M
	b = m.StepsLeft
	gE = 1
	n4 = m.G1
	if n4 == gE {
		gF = b2
		gG = gE
		goto A
	}
	goto eb
ec:
	gH = b2
	goto z
aI:
	gI = base.B2i32(ah == 2)
	if ah == 2 {
		at = gI
		au = ah
		av = as
		aw = al
		goto b
	}
	dF = gI
	goto aJ
aK:
	m.StepsLeft = b - 1
	oi = Fn7550(m, ah)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		h = c
		i = dF
		j = f
		k = L
		l = ah
		n = e
		o = as
		p = P
		q = d
		r = I
		s = al
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 11
		goto a
	}
	b3 = oi
	goto aL
aM:
	m.StepsLeft = b - 1
	ol = Fn7523(m, f, b3)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		h = c
		i = b3
		j = f
		k = L
		l = ah
		n = e
		o = as
		p = P
		q = d
		r = I
		s = al
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 12
		goto a
	}
	dG = ol
	goto aN
aP:
	m.StepsLeft = b - 1
	op = Fn7455(m, f, 16849188, 3)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		h = c
		i = at
		j = f
		k = L
		l = au
		n = e
		o = av
		p = P
		q = d
		r = I
		s = aw
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 13
		goto a
	}
	gJ = op
	goto aQ
aR:
	gL = base.B2i32(d == 1)
	if d == 1 {
		cj = gL
		ck = L
		cl = dH
		cm = dI
		cn = P
		co = I
		cp = dJ
		cq = A
		cr = B
		cs = C
		ct = D
		cu = E
		cv = F
		goto i
	}
	gM = gL
	gN = 1
	gO = L + 12
	gP = 40
	W = base.B2i32(c == 2)
	X = c + 16
	Y = c + 28
	Z = c + 44
	aa = c + 48
	goto aS
aU:
	gQ = 1
	m.StepsLeft = b - 1
	ot = Fn7455(m, f, 16990496, gQ)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == gQ {
		h = c
		i = dK
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = dL
		q = d
		r = I
		s = ab
		t = ai
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 14
		goto a
	}
	gR = ot
	goto aV
aW:
	gS = *(*int32)(unsafe.Add(a, uint32(S-4)))
	b4 = base.B2i32(gS == 0)
	am = gS
	goto aX
aY:
	if b4 != 0 {
		dN = b4
		goto a3
	}
	ox = *(*int32)(unsafe.Add(a, uint32(S)))
	b5 = ox
	goto aZ
a0:
	m.StepsLeft = b - 1
	oz = Fn7455(m, f, am, b5)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		h = c
		i = b5
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = am
		q = d
		r = I
		s = ab
		t = ai
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 15
		goto a
	}
	dM = oz
	goto a1
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	goto a5
a6:
	gT = 0
	oE = m.G1
	if oE == 2 {
		goto ed
	}
	dO = f
	dP = 16905244
	a8 = e
	gU = gT
ee:
	oN = m.G1
	if oN == 2 {
		goto ef
	}
	gV = gT
eg:
	oU = m.G1
	if oU == 0 {
		goto eh
	}
	dR = gU
ei:
	oW = m.G1
	gW = 0
	if base.B2i32(oW == gW)|base.B2i32(gV == gW) != 0 {
		goto ej
	}
	gX = a8
ek:
	oZ = m.G1
	if oZ == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o9 = m.G1
	if o9 == 1 {
		h = c
		i = dN
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = am
		q = d
		r = I
		s = ab
		t = ai
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 16
		goto a
	}
	gZ = gY
	goto a7
ed:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 16
	oI = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(oI)))
	oJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	oK = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	dO = oJ
	dP = oK
	a8 = oL
	gU = oM
	goto ee
em:
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = 0
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 4
	o5 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dO
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = dR
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 16
	gY = 0
	goto B
ef:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 4
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	gV = oT
	goto eg
eh:
	oV = m.G0
	dQ = oV - 16
	m.G0 = dQ
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = a8
	dR = dQ
	goto ei
ej:
	m.StepsLeft = b - 1
	oX = Fn7330(m, dO, dP, a8)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		goto em
	}
	gX = oX
	goto ek
el:
	m.G0 = dR + 16
	gY = gX
	goto B
a8:
	g0 = 1
	m.StepsLeft = b - 1
	pb = Fn7455(m, f, 16942521, g0)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == g0 {
		h = c
		i = dS
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = am
		q = d
		r = I
		s = ab
		t = ai
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 17
		goto a
	}
	b8 = pb
	goto a9
ba:
	if W != 0 {
		aJ = b8
		ax = am
		ay = ab
		az = ai
		goto d
	}
	pe = *(*int32)(unsafe.Add(a, uint32(X)))
	if pe == 0 {
		eB = c
		eC = b8
		eD = f
		eE = Q
		eF = S
		eG = R
		eH = am
		eI = I
		eJ = ab
		eK = ai
		eL = W
		eM = X
		eN = Y
		eO = Z
		eP = aa
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	pf = base.B2i32(aI <= Q)
	if aI <= Q {
		aJ = pf
		ax = aI
		ay = ab
		az = ai
		goto d
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if pg&32 == 0 {
		goto en
	}
	pi = *(*int32)(unsafe.Add(a, uint32(Z)))
	ca = *(*int32)(unsafe.Add(a, uint32(R+pi-36)))
	pj = base.B2i32(ca == -1)
	if ca == -1 {
		aJ = pj
		ax = aI
		ay = ab
		az = ca
		goto d
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aa)))
	dT = ca
	dU = pk
eo:
	pl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	pm = *(*int32)(unsafe.Add(a, uint32(R+dU-36)))
	cb = pm - dT
	dV = dU
	a9 = pl
	ba = dT
	goto bb
en:
	b9 = *(*int32)(unsafe.Add(a, uint32(c+R)))
	ph = base.B2i32(b9 == -1)
	if b9 == -1 {
		aJ = ph
		ax = aI
		ay = ab
		az = b9
		goto d
	}
	dT = b9
	dU = I + aI<<2
	goto eo
bc:
	po = m.G1
	if po == 2 {
		goto ep
	}
	cc = a9
	dX = ba
	cd = cb
eq:
	pw = m.G1
	if pw == 2 {
		goto er
	}
	dY = 0
es:
	pD = m.G1
	g1 = 0
	if base.B2i32(pD == g1)|base.B2i32(dY == g1) != 0 {
		goto et
	}
	ce = cd
eu:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(dY == 1) != 0 {
		goto ev
	}
ew:
	pI = m.G1
	if pI == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	pS = m.G1
	if pS == 1 {
		h = c
		i = cb
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = dV
		q = d
		r = I
		s = a9
		t = ba
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 18
		goto a
	}
	bb = g5
	goto bd
ep:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 12
	ps = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = *(*int32)(unsafe.Add(a, uint32(dW)))
	pu = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	cc = pt
	dX = pu
	cd = pv
	goto eq
D:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = g4
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = cc
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(dZ)+8)) = g3
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 12
	g5 = 0
	goto C
er:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	dY = pC
	goto es
et:
	m.StepsLeft = b - 1
	pE = Fn7512(m, cc, dX, cd)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		g3 = cd
		g4 = 0
		goto D
	}
	ce = pE
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn7498(m, ce, cc)
	a = m.M
	b = m.StepsLeft
	g2 = 1
	pH = m.G1
	if pH == g2 {
		g3 = ce
		g4 = g2
		goto D
	}
	goto ew
ex:
	g5 = ce
	goto C
be:
	g6 = base.B2i32(bb != 2)
	if bb != 2 {
		d1 = g6
		bc = bb
		cf = a9
		cg = ba
		goto bj
	}
	g7 = g6
	goto bf
bg:
	m.StepsLeft = b - 1
	pV = Fn7455(m, f, 16849188, 3)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		h = c
		i = aJ
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = ax
		q = d
		r = I
		s = ay
		t = az
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 19
		goto a
	}
	d0 = pV
	goto bh
bk:
	m.StepsLeft = b - 1
	pZ = Fn7550(m, bc)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		h = c
		i = d1
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = bc
		q = d
		r = I
		s = cf
		t = cg
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 20
		goto a
	}
	ch = pZ
	goto bl
bm:
	m.StepsLeft = b - 1
	p2 = Fn7523(m, f, ch)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		h = c
		i = ch
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = bc
		q = d
		r = I
		s = cf
		t = cg
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 21
		goto a
	}
	goto bn
bo:
	g9 = S + 8
	ha = R + 4
	ci = Q + 1
	hb = base.B2i32(d != ci)
	if d != ci {
		dK = hb
		Q = ci
		S = g9
		R = ha
		dL = d2
		ab = d3
		ai = d4
		goto aT
	}
	hc = hb
	hd = ci
	he = g9
	hf = ha
	goto bp
bq:
	hg = 1
	m.StepsLeft = b - 1
	p6 = Fn7455(m, f, 16939087, hg)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == hg {
		h = c
		i = cj
		j = f
		k = ck
		l = cl
		n = e
		o = cm
		p = cn
		q = d
		r = co
		s = cp
		t = cq
		u = cr
		v = cs
		w = ct
		x = cu
		y = cv
		z = 22
		goto a
	}
	hh = p6
	goto br
bs:
	cw = e + 44
	p9 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if p9 == 0 {
		goto E
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cw)))
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(cw))) = hj
	if hi == hj {
		goto E
	}
	hk = hi + 4
	qa = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, qa)
	a = m.M
	b = m.StepsLeft
E:
	hl = cw
	goto bt
bu:
	m.G0 = e + 48
	m.StepsLeft = b
	return cx
bw:
	hm = 0
	qd = m.G1
	if qd == 2 {
		goto ey
	}
	ey = d
	ho = hm
ez:
	qk = m.G1
	if qk == 2 {
		goto eA
	}
	hp = hm
eB:
	qr = m.G1
	if qr == 0 {
		goto eC
	}
	ez = ey
	eA = ho
eD:
	qu = m.G1
	hq = 0
	if base.B2i32(qu == hq)|base.B2i32(hp == hq) != 0 {
		goto eE
	}
eF:
	qw = m.G1
	if qw == 0 {
		goto eG
	}
eH:
	qG = m.G1
	if qG == 1 {
		h = ej
		i = ek
		j = el
		k = em
		l = en
		n = e
		o = eo
		p = ep
		q = d
		r = eq
		s = er
		t = es
		u = et
		v = eu
		w = ev
		x = ew
		y = ex
		z = 23
		goto a
	}
	goto bx
ey:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 8
	qh = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(qh)))
	qi = *(*int32)(unsafe.Add(a, uint32(hn)))
	qj = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	ey = qi
	ho = qj
	goto ez
eI:
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = 0
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB + 4
	qC = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ez
	*(*int32)(unsafe.Add(a, uint32(hr)+4)) = eA
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 8
	goto eH
eA:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	hp = qq
	goto eB
eC:
	qs = m.G0
	cy = qs - 16
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy))) = ey
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = 8
	qt = *(*int32)(unsafe.Add(a, _consts[11]))
	ez = qt
	eA = cy
	goto eD
eE:
	m.StepsLeft = b - 1
	Fn3887(m, ez, 16956367, eA)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		goto eI
	}
	goto eF
eG:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	qJ = *(*int32)(unsafe.Add(a, _consts[0]))
	eQ = qJ
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn3887(m, eQ, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		h = eQ
		i = eC
		j = eD
		k = eE
		l = eF
		n = e
		o = eG
		p = eH
		q = d
		r = eI
		s = eJ
		t = eK
		u = eL
		v = eM
		w = eN
		x = eO
		y = eP
		z = 24
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, fy, fz, fA, fB, fC, c, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var aG, bL, bM, bm, bN, c8, c9, da, db, cx, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, f2, f3, f4, f5, f6, f7, f8 int32
	var ag, f9, ga, dr, ds, dt, du, dv, gb, cy, dw, ah, aH, a3, gc, dx int32
	var gd, ge, dy, w, dz, ai, n, aj, dA, bO, cz, cA, cB, dB, aI, a4 int32
	var a5, cC, V, a6, a7, H, gf, dC, gg, ak, cD, gh, dD, dE, gi, dF int32
	var gj, bP, a8, o, bn, r, gk, dG, dH, gl, gm, aJ, gn, bQ, gp, gq int32
	var bR, gr, cE, gs, gt, dI, gu, dJ, dK, cF, W, gv, dL, dM, cG, gw int32
	var dN, dO, dP, dQ, X, z, I, Y, J, K, A, B, Z, L, C, gx int32
	var gy, gz, gA, bS, g, f, gB, dR, dS, cH, cI, dT, gC, dU, dV, dW int32
	var aa, x, dX, p, h, q, dY, s, i, dZ, gD, gE, cJ, bT, gF, d0 int32
	var bU, d1, gG, d2, gH, gI, bV, bW, gJ, gK, gL, bo, gM, d3, gN, d4 int32
	var gO, d5, d6, d7, d8, d9, bp, ea, gP, eb, bX, ec, bY, ed, cK, cL int32
	var ee, cM, gQ, bZ, a9, N, aK, gR, ef, cN, b0, cO, b1, b2, b3, b4 int32
	var b5, b6, gS, gT, gU, ba, gV, eg, eh, gW, ei, ej, bq, bb, al, aL int32
	var aM, bc, bd, be, bf, gX, b7, gY, ek, cP, b8, gZ, el, g0, g1, em int32
	var g2, cQ, cR, cS, g3, en, eo, t, cT, br, ep, eq, bg, O, b9, ca int32
	var D, cb, cc, g4, bs, cU, er, g5, es, y, et, am, ab, ac, P, Q int32
	var R, ad, S, T, g6, cd, g7, eu, bt, ce, g8, ev, g9, ew, E, ex int32
	var ey, ez, j, k, u, v, F, G, eA, eB, ha, hb, cV, cf, hc, cg int32
	var cW, eC, eD, hd, he, ch, ci, hf, hg, hh, bu, hi, eE, hj, eF, hk int32
	var eG, eH, eI, eJ, eK, bv, eL, hl, eM, cj, eN, ck, eO, cX, cY, cZ int32
	var c0, hm, cl, cm, cn, bw, hn, eP, bh, eQ, bx, by, ho, co, eR, c1 int32
	var c2, bz, an, ao, ap, aq, ar, hp, bA, hq, hr, hs, l, ht, cp, eS int32
	var hu, eT, aN, eU, hv, bB, bi, eV, hw, eW, hx, eX, hy, eY, hz, cq int32
	var cr, eZ, e0, hA, bC, ae, cs, e1, hB, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, bD, U, bj, bk, bE, bF, bG, bH, bl, bI, bJ, bK, hC int32
	var c3, hD, hE, ct, c4, fc, hF, fd, cu, fe, c5, ff, cv, fg, hG, c6 int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, as, at int32
	var au, av, aw, af, ax, ay, az, aA, aB, aC, aD, aE, aF, hH, c7, fv int32
	var hI, fw, hJ, fx, cw, hK, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, hL, hM, hN, hO, hP, hQ, d, hR, hS, hT int32
	e = 0
	fy = m.G1
	if fy == 2 {
		goto m
	}
	aG = l0
	bL = l1
	bM = l2
	bm = l3
	bN = l4
	c8 = e
	c9 = e
	da = e
	db = e
	cx = e
	dc = e
	dd = e
	de = e
	df = e
	dg = e
	dh = e
	di = e
	dj = e
	dk = e
	dl = e
	dm = e
	dn = e
	do = e
	dp = e
	dq = e
n:
	f2 = m.G1
	if f2 == 2 {
		goto o
	}
	ag = e
p:
	f9 = m.G1
	if f9 == 0 {
		goto q
	}
	cy = c8
	dw = de
	ah = dk
	aH = dm
	a3 = do
r:
	gc = m.G1
	if gc == 0 {
		goto s
	}
	dy = cy
	w = di
	dz = dj
	ai = dl
t:
	n = aG
	aj = dy
	dA = c9
	bO = da
	cz = db
	cA = cx
	cB = dc
	dB = dd
	aI = dw
	a4 = df
	a5 = dg
	cC = dh
	V = dz
	a6 = dn
	a7 = dp
	H = dq
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = m.G1
	if gf == 0 {
		goto v
	}
	ak = dA
	cD = dB
w:
	gh = m.G1
	if gh == 0 {
		goto x
	}
	bP = cz
	a8 = cA
	o = cB
	bn = cD
	r = cC
y:
	gk = m.G1
	dG = 0
	if base.B2i32(gk == dG)|base.B2i32(ag == dG) != 0 {
		goto z
	}
	aJ = bP
A:
	gn = m.G1
	if gn != 0 {
		goto B
	}
	bQ = base.B2i32(bM == 0)
C:
	gp = m.G1
	if gp == 0 {
		goto D
	}
	bR = bQ
E:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(ag == 1) != 0 {
		goto F
	}
	dI = aJ
G:
	gu = m.G1
	if gu == 0 {
		goto H
	}
	dK = bR
I:
	cF = dK
	W = dI
i:
	gv = m.G1
	if gv == 0 {
		goto J
	}
	dM = cF
	cG = bn
K:
	gw = m.G1
	if gw|cG == 0 {
		goto L
	}
	dP = dM
	dQ = cG
M:
	X = aj
	z = ak
	I = dP
	Y = a8
	J = dQ
	K = aI
	A = a4
	B = a5
	Z = V
	L = a6
	C = a7
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = m.G1
	if gx == 0 {
		goto N
	}
	bS = X
	g = Y
	f = Z
O:
	gB = m.G1
	if gB == 0 {
		goto P
	}
	dV = bS
	dW = z
	aa = I
	x = J
	dX = K
	p = B
	h = L
	q = C
Q:
	dY = dV
	s = dW
	i = dX
	dZ = A
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto S
	}
	cJ = dY
	bT = dZ
T:
	gF = m.G1
	if gF == 0 {
		goto U
	}
	bV = cJ
	bW = bT
V:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(ag == 2) != 0 {
		goto W
	}
	bo = bV
X:
	gM = m.G1
	if gM == 0 {
		goto Y
	}
	d8 = bo
	d9 = bW
Z:
	bp = d8
	ea = d9
aa:
	gP = m.G1
	if gP == 0 {
		goto ab
	}
	cK = bp
	cL = s
	ee = i
	cM = ea
ac:
	gQ = m.G1
	if gQ == 0 {
		goto ad
	}
	bZ = cK
	a9 = cL
	N = ee
	aK = cM
j:
	gR = m.G1
	if gR == 0 {
		goto ae
	}
	cN = bZ
	b0 = a9
	cO = aa
	b1 = x
	b2 = N
	b3 = aK
	b4 = p
	b5 = h
	b6 = q
af:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(ag == 3) != 0 {
		goto ag
	}
	ba = cO
ah:
	gV = m.G1
	if gV == 0 {
		goto ai
	}
	eh = cN
aj:
	gW = m.G1
	if gW == 0 {
		goto ak
	}
	ei = b1
	ej = b2
al:
	bq = eh
	bb = b0
	al = ba
	aL = ei
	aM = ej
	bc = b3
	bd = b4
	be = b5
	bf = b6
e:
	gX = m.G1
	if gX != 0 {
		goto am
	}
	b7 = base.B2i32(bN == 0)
an:
	gY = m.G1
	if gY == 0 {
		goto ao
	}
	cP = b7
	b8 = g
ap:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ag == 4) != 0 {
		goto aq
	}
	em = n
ar:
	g2 = m.G1
	if g2 == 0 {
		cw = b8
		goto g
	}
	cQ = em
	cR = cP
	cS = b8
k:
	g3 = m.G1
	if g3 == 0 {
		goto as
	}
	en = cR
	eo = bb
at:
	t = cQ
	cT = en
	br = eo
	ep = al
	eq = cS
	bg = aL
	O = aM
	b9 = bc
	ca = bd
	D = f
	cb = be
	cc = bf
au:
	g4 = m.G1
	if g4 == 0 {
		goto av
	}
	es = cT
	y = ep
	et = eq
aw:
	am = es
	ab = br
	ac = W
	P = et
	Q = b9
	R = ca
	ad = cb
	S = cc
	T = H
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = m.G1
	if g6 != 0 {
		goto ax
	}
	cd = base.B2i32(bg == 0)
ay:
	g7 = m.G1
	if g7 == 0 {
		goto az
	}
	E = cd
	ex = ab
	ey = ac
	ez = P
	j = Q
	k = ad
	u = S
	v = T
aA:
	F = ex
	G = ey
	eA = ez
	eB = R
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = m.G1
	if ha == 0 {
		goto aC
	}
	cV = eA
	cf = eB
aD:
	hc = m.G1
	if hc == 0 {
		goto aE
	}
	ch = cV
	ci = cf
aF:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(ag == 5) != 0 {
		goto aG
	}
	bu = ch
aH:
	hi = m.G1
	if hi == 0 {
		goto aI
	}
	eJ = bu
	eK = ci
aJ:
	bv = eJ
	eL = eK
aK:
	hl = m.G1
	if hl == 0 {
		goto aL
	}
	cX = F
	cY = G
	cZ = bv
	c0 = eL
aM:
	hm = m.G1
	if hm == 0 {
		goto aN
	}
	cl = cX
	cm = cY
	cn = cZ
	bw = c0
l:
	hn = m.G1
	if bw != 0 {
		goto aO
	}
	eP = 1
aP:
	if eP == 0 {
		am = E
		ab = cl
		ac = cm
		P = cn
		Q = j
		R = bw
		ad = k
		S = u
		T = v
		goto b
	}
	bh = cl
	eQ = cm
	bx = cn
	by = bw
aQ:
	ho = m.G1
	if ho == 0 {
		goto aR
	}
	eR = E
	c1 = bh
	c2 = eQ
	bz = bx
	an = j
	ao = by
	ap = k
	aq = u
	ar = v
aS:
	hp = m.G1
	if hp != 0 {
		goto aT
	}
	bA = 0
aU:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(ag == 6) != 0 {
		goto aV
	}
	l = c2
aW:
	ht = m.G1
	if ht == 0 {
		goto aX
	}
	eS = c1
aY:
	hu = m.G1
	if hu == 0 {
		goto aZ
	}
	e6 = bA
	e7 = eS
	e8 = y
	e9 = bz
	fa = o
	fb = r
a0:
	bD = e6
	U = e7
	bj = e8
	bk = l
	bE = e9
	bF = fa
	bG = an
	bH = ao
	bl = fb
	bI = ap
	bJ = aq
	bK = ar
f:
	hC = m.G1
	if hC == 0 {
		goto a1
	}
	fp = bD
	fq = U
	fr = bj
	fs = bk
	ft = bF
	fu = bl
a2:
	as = t
	at = fp
	au = fq
	av = fr
	aw = fs
	af = bE
	ax = ft
	ay = O
	az = bG
	aA = bH
	aB = fu
	aC = D
	aD = bI
	aE = bJ
	aF = bK
c:
	hH = m.G1
	if hH == 0 {
		goto a3
	}
a4:
	fw = af
a5:
	hJ = m.G1
	if hJ != 0 {
		goto a6
	}
	fx = 0
a7:
	cw = fx
g:
	hK = m.G1
	if hK == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 100
	fC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = fD
	bL = f1
	bM = fE
	bm = fF
	bN = fG
	c8 = fH
	c9 = fI
	da = fJ
	db = fK
	cx = fL
	dc = fM
	dd = fN
	de = fO
	df = fQ
	dg = fP
	dh = fR
	di = fS
	dj = fT
	dk = fU
	dl = fV
	dm = fW
	dn = fX
	do = fY
	dp = fZ
	dq = f0
	goto n
d:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = a2
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = a1
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 100
	m.StepsLeft = b
	return 0
o:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ag = f8
	goto p
q:
	ga = m.G0
	dr = 16
	ds = ga - dr
	m.G0 = ds
	dt = aG + 4
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = aG + dr
	gb = *(*int32)(unsafe.Add(a, uint32(dv)))
	cy = base.B2i32(uint32(gb) <= uint32(du))
	dw = du
	ah = dv
	aH = ds
	a3 = dt
	goto r
s:
	if cy != 0 {
		fw = cx
		goto a5
	}
	dx = aG + 20
	gd = *(*int32)(unsafe.Add(a, uint32(dx)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	dy = base.B2i32(uint32(ge) < 5)
	w = dx
	dz = gd
	ai = aG + 12
	goto t
v:
	dC = V + aI<<3
	gg = *(*int32)(unsafe.Add(a, uint32(dC)))
	ak = dC
	cD = base.B2i32(gg == -1)
	goto w
x:
	if cD != 0 {
		as = n
		at = aj
		au = ak
		av = bO
		aw = cz
		af = cA
		ax = cB
		ay = aI
		az = a4
		aA = a5
		aB = cC
		aC = V
		aD = a6
		aE = a7
		aF = H
		goto c
	}
	dD = ak + 4
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = dE
	gi = *(*int32)(unsafe.Add(a, uint32(ak)))
	dF = n + 3
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	bP = dE
	a8 = dD
	o = dF
	bn = gj
	r = gi
	goto y
z:
	dH = 0
	m.StepsLeft = b - 1
	gl = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, bP, bm, dH)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		aO = n
		aP = aj
		aQ = ak
		aR = bO
		aS = bP
		aT = a8
		aU = bn
		aV = aI
		aW = a4
		aX = a5
		aY = V
		aZ = a6
		a0 = a7
		a1 = H
		a2 = dH
		goto d
	}
	aJ = gl
	goto A
B:
	bQ = bO
	goto C
D:
	if bQ != 0 {
		cF = bQ
		W = aJ
		goto i
	}
	gq = base.B2i32(aJ != 4)
	if aJ != 4 {
		cF = gq
		W = aJ
		goto i
	}
	bR = aH + 12
	goto E
F:
	cE = 1
	m.StepsLeft = b - 1
	gs = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, bR, bm, cE)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == cE {
		aO = n
		aP = aj
		aQ = ak
		aR = bR
		aS = aJ
		aT = a8
		aU = bn
		aV = aI
		aW = a4
		aX = a5
		aY = V
		aZ = a6
		a0 = a7
		a1 = H
		a2 = cE
		goto d
	}
	dI = gs
	goto G
H:
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(a8))) = dJ
	dK = dJ
	goto I
J:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dM = dL
	cG = base.B2i32(dL != bn&255)
	goto K
L:
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	dO = base.B2i32(V == dN)
	if V == dN {
		t = n
		cT = aj
		br = ak
		ep = dO
		eq = a8
		bg = aj
		O = aI
		b9 = a4
		ca = a5
		D = V
		cb = a6
		cc = a7
		goto au
	}
	dP = dO
	dQ = aj
	goto M
N:
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	gz = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bS = base.B2i32(4 < uint32(gA))
	g = gz
	f = gy
	goto O
P:
	if bS != 0 {
		cN = bS
		b0 = z
		cO = I
		b1 = J
		b2 = K
		b3 = A
		b4 = B
		b5 = L
		b6 = C
		goto af
	}
	dR = -1
	dS = 1
	cH = *(*int32)(unsafe.Add(a, uint32(a3)))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	dT = base.B2i32(uint32(cH) < uint32(cI))
	if dT != 0 {
		gC = *(*int32)(unsafe.Add(a, uint32(ai)))
		dU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		dV = dU
		dW = f + cH<<3
		aa = dR
		x = dS
		dX = cH
		p = dU
		h = cI
		q = gC
		goto Q
	}
	bq = dT
	bb = z
	al = dR
	aL = dS
	aM = -1
	bc = A
	bd = B
	be = cI
	bf = C
	goto e
S:
	gE = *(*int32)(unsafe.Add(a, uint32(s)))
	cJ = 0
	bT = base.B2i32(r != gE)
	goto T
U:
	if bT != 0 {
		bp = cJ
		ea = bT
		goto aa
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bU = base.B2i32(g != d0)
	if bU != 0 {
		gH = *(*int32)(unsafe.Add(a, uint32(n+8)))
		gI = *(*int32)(unsafe.Add(a, uint32(gH)))
		bV = d0
		bW = gI
		goto V
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	gG = base.B2i32(f != d1)
	if f != d1 {
		X = gG
		z = s
		I = aa
		Y = g
		J = x
		K = i
		A = bU
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	d2 = base.B2i32(i == -2)
	if i == -2 {
		X = d2
		z = s
		I = i
		Y = g
		J = x
		K = i
		A = bU
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	bq = d2
	bb = s
	al = i
	aL = x
	aM = i
	bc = bU
	bd = p
	be = h
	bf = q
	goto e
W:
	m.StepsLeft = b - 1
	gK = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, g, bV)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aO = n
		aP = bV
		aQ = s
		aR = aa
		aS = W
		aT = g
		aU = x
		aV = i
		aW = bW
		aX = p
		aY = f
		aZ = h
		a0 = q
		a1 = H
		a2 = 2
		goto d
	}
	bo = gK
	goto X
Y:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	gN = base.B2i32(p != d3)
	if p != d3 {
		X = bo
		z = s
		I = aa
		Y = g
		J = x
		K = i
		A = gN
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	gO = base.B2i32(h != d4)
	if h != d4 {
		X = bo
		z = s
		I = aa
		Y = g
		J = x
		K = i
		A = gO
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	d5 = base.B2i32(bo == 0)
	d6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	d7 = base.B2i32(q != d6)
	if q != d6 {
		X = d5
		z = s
		I = aa
		Y = g
		J = x
		K = i
		A = d7
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	d8 = d5
	d9 = d7
	goto Z
ab:
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	bX = base.B2i32(f != eb)
	if f != eb {
		bZ = bp
		a9 = s
		N = i
		aK = bX
		goto j
	}
	if bp != 0 {
		bZ = bp
		a9 = s
		N = i
		aK = bX
		goto j
	}
	ec = s + 8
	bY = i + 1
	ed = base.B2i32(h != bY)
	if h != bY {
		dY = ed
		s = ec
		i = bY
		dZ = bX
		goto R
	}
	cK = ed
	cL = ec
	ee = bY
	cM = bX
	goto ac
ad:
	bq = cK
	bb = cL
	al = aa
	aL = 1
	aM = -1
	bc = cM
	bd = p
	be = h
	bf = q
	goto e
ae:
	if aK != 0 {
		X = bZ
		z = a9
		I = aa
		Y = g
		J = x
		K = N
		A = aK
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	ef = base.B2i32(N == -2)
	if N == -2 {
		X = ef
		z = a9
		I = N
		Y = g
		J = x
		K = N
		A = aK
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	bq = ef
	bb = a9
	al = N
	aL = x
	aM = N
	bc = aK
	bd = p
	be = h
	bf = q
	goto e
ag:
	m.StepsLeft = b - 1
	gT = Fn7389(m, n, r, g)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		aO = n
		aP = cN
		aQ = b0
		aR = cO
		aS = W
		aT = g
		aU = b1
		aV = b2
		aW = b3
		aX = b4
		aY = f
		aZ = b5
		a0 = b6
		a1 = H
		a2 = 3
		goto d
	}
	ba = gT
	goto ah
ai:
	eg = base.B2i32(ba == -2)
	if ba == -2 {
		X = eg
		z = b0
		I = ba
		Y = g
		J = b1
		K = b2
		A = b3
		B = b4
		Z = f
		L = b5
		C = b6
		goto a
	}
	eh = eg
	goto aj
ak:
	ei = 0
	ej = ba - 2
	goto al
am:
	b7 = bq
	goto an
ao:
	if b7 != 0 {
		cQ = n
		cR = b7
		cS = g
		goto k
	}
	ek = base.B2i32(al != -1)
	if al != -1 {
		cQ = n
		cR = ek
		cS = g
		goto k
	}
	cP = ek
	b8 = 1
	goto ap
aq:
	el = 1
	m.StepsLeft = b - 1
	g0 = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, 0, bm, el)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == el {
		aO = n
		aP = cP
		aQ = bb
		aR = al
		aS = W
		aT = b8
		aU = aL
		aV = aM
		aW = bc
		aX = bd
		aY = f
		aZ = be
		a0 = bf
		a1 = H
		a2 = 4
		goto d
	}
	em = g0
	goto ar
as:
	en = aL
	eo = f + aM<<3
	goto at
av:
	bs = 0
	cU = W - 1
	switch cU {
	case 0:
		cw = bs
		goto g
	case 1:
	case 2:
		goto a9
	default:
		as = t
		at = cT
		au = br
		av = cU
		aw = W
		af = bs
		ax = o
		ay = O
		az = b9
		aA = ca
		aB = r
		aC = D
		aD = cb
		aE = cc
		aF = H
		goto c
	}
	er = br + 4
	g5 = *(*int32)(unsafe.Add(a, uint32(er)))
	es = er
	y = g5
	et = bs
	goto aw
a9:
	if bN != 0 {
		as = t
		at = bg
		au = br
		av = cU
		aw = W
		af = bs
		ax = o
		ay = O
		az = b9
		aA = ca
		aB = r
		aC = D
		aD = cb
		aE = cc
		aF = H
		goto c
	}
	cw = bs
	goto g
ax:
	cd = am
	goto ay
az:
	if cd != 0 {
		eR = cd
		c1 = ab
		c2 = ac
		bz = P
		an = Q
		ao = R
		ap = ad
		aq = S
		ar = T
		goto aS
	}
	eu = 1
	bt = *(*int32)(unsafe.Add(a, uint32(a3)))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)))
	g8 = base.B2i32(uint32(ce) <= uint32(bt))
	if uint32(ce) <= uint32(bt) {
		as = t
		at = eu
		au = bt
		av = y
		aw = g8
		af = P
		ax = o
		ay = O
		az = Q
		aA = R
		aB = r
		aC = D
		aD = ce
		aE = S
		aF = T
		goto c
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	g9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ew = *(*int32)(unsafe.Add(a, uint32(w)))
	E = eu
	ex = bt
	ey = ew + bt<<3
	ez = ev
	j = ew
	k = ce
	u = ev
	v = g9
	goto aA
aC:
	hb = *(*int32)(unsafe.Add(a, uint32(G)))
	cV = 0
	cf = base.B2i32(r != hb)
	goto aD
aE:
	if cf != 0 {
		bv = cV
		eL = cf
		goto aK
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G+4)))
	cW = base.B2i32(cg != y)
	if cW != 0 {
		hd = *(*int32)(unsafe.Add(a, uint32(t+8)))
		he = *(*int32)(unsafe.Add(a, uint32(hd)))
		ch = cg
		ci = he
		goto aF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(w)))
	eD = base.B2i32(j != eC)
	if j != eC {
		am = E
		ab = F
		ac = eD
		P = cg
		Q = j
		R = cW
		ad = k
		S = u
		T = v
		goto b
	}
	bh = F
	eQ = eD
	bx = cg
	by = cW
	goto aQ
aG:
	m.StepsLeft = b - 1
	hg = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, y, ch)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aO = t
		aP = E
		aQ = F
		aR = y
		aS = G
		aT = ch
		aU = bg
		aV = O
		aW = j
		aX = ci
		aY = D
		aZ = k
		a0 = u
		a1 = v
		a2 = 5
		goto d
	}
	bu = hg
	goto aH
aI:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	hj = base.B2i32(u != eE)
	if u != eE {
		am = E
		ab = F
		ac = G
		P = bu
		Q = j
		R = hj
		ad = k
		S = u
		T = v
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	hk = base.B2i32(k != eF)
	if k != eF {
		am = E
		ab = F
		ac = G
		P = bu
		Q = j
		R = hk
		ad = k
		S = u
		T = v
		goto b
	}
	eG = base.B2i32(bu == 0)
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	eI = base.B2i32(v != eH)
	if v != eH {
		am = E
		ab = F
		ac = G
		P = eG
		Q = j
		R = eI
		ad = k
		S = u
		T = v
		goto b
	}
	eJ = eG
	eK = eI
	goto aJ
aL:
	eM = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = base.B2i32(eM != j)
	if eM != j {
		cl = F
		cm = G
		cn = bv
		bw = cj
		goto l
	}
	if bv != 0 {
		cl = F
		cm = G
		cn = bv
		bw = cj
		goto l
	}
	eN = G + 8
	ck = F + 1
	eO = base.B2i32(k != ck)
	if k != ck {
		F = ck
		G = eN
		eA = eO
		eB = cj
		goto aB
	}
	cX = ck
	cY = eN
	cZ = eO
	c0 = cj
	goto aM
aN:
	as = t
	at = 1
	au = cX
	av = y
	aw = cY
	af = cZ
	ax = o
	ay = O
	az = j
	aA = c0
	aB = r
	aC = D
	aD = k
	aE = u
	aF = v
	goto c
aO:
	eP = hn
	goto aP
aR:
	co = bh + 2
	switch co {
	case 0:
		am = E
		ab = bh
		ac = co
		P = bx
		Q = j
		R = by
		ad = k
		S = u
		T = v
		goto b
	case 1:
		as = t
		at = E
		au = bh
		av = y
		aw = co
		af = bx
		ax = o
		ay = O
		az = j
		aA = by
		aB = r
		aC = D
		aD = k
		aE = u
		aF = v
		goto c
	default:
		bD = E
		U = bh
		bj = y
		bk = co
		bE = bx
		bF = o
		bG = j
		bH = by
		bl = r
		bI = k
		bJ = u
		bK = v
		goto f
	}
aT:
	bA = eR
	goto aU
aV:
	m.StepsLeft = b - 1
	hr = Fn7393(m, t, r, y)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		aO = t
		aP = bA
		aQ = c1
		aR = y
		aS = c2
		aT = bz
		aU = bg
		aV = O
		aW = an
		aX = ao
		aY = D
		aZ = ap
		a0 = aq
		a1 = ar
		a2 = 6
		goto d
	}
	l = hr
	goto aW
aX:
	cp = l + 2
	switch cp {
	case 0:
		am = bA
		ab = cp
		ac = l
		P = bz
		Q = an
		R = ao
		ad = ap
		S = aq
		T = ar
		goto b
	case 1:
		as = t
		at = bA
		au = cp
		av = y
		aw = l
		af = bz
		ax = o
		ay = O
		az = an
		aA = ao
		aB = r
		aC = D
		aD = ap
		aE = aq
		aF = ar
		goto c
	default:
	}
	eS = cp
	goto aY
aZ:
	eT = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	eU = base.B2i32(uint32(aN) < 5)
	if eU == eT {
		goto ba
	}
	bB = eT
bb:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	switch bi {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	default:
	}
	eY = bB + l<<2
	hz = *(*int32)(unsafe.Add(a, uint32(eY)))
	cq = eY
	cr = hz
h:
	eZ = 0
	if eU == eZ {
		goto bf
	}
	bC = cq
	ae = eZ
bg:
	cs = cr - 2
	switch bi {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
	}
	e5 = ae + l<<2
	*(*int32)(unsafe.Add(a, uint32(e5))) = 1
	e6 = e5
	e7 = cs
	e8 = bC
	e9 = bi
	fa = ae
	fb = aN
	goto a0
ba:
	hv = *(*int32)(unsafe.Add(a, uint32(w)))
	bB = int32(int64(hv) + int64(int32(8)<<(uint(aN)%32)))
	goto bb
be:
	eX = bB + l<<2
	hy = *(*int32)(unsafe.Add(a, uint32(eX)))
	cq = eX
	cr = hy
	goto h
bd:
	eW = bB + l<<1
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(eW))))
	cq = eW
	cr = hx
	goto h
bc:
	eV = bB + l
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	cq = eV
	cr = hw
	goto h
bf:
	e0 = int32(8) << (uint(aN) % 32)
	hA = *(*int32)(unsafe.Add(a, uint32(w)))
	bC = e0
	ae = int32(int64(e0) + int64(hA))
	goto bg
bj:
	e4 = ae + l<<2
	*(*int32)(unsafe.Add(a, uint32(e4))) = 1
	bD = e4
	U = cs
	bj = bC
	bk = l
	bE = bi
	bF = ae
	bG = an
	bH = ao
	bl = aN
	bI = ap
	bJ = aq
	bK = ar
	goto f
bi:
	e2 = 1
	e3 = ae + l<<(uint(e2)%32)
	*(*uint16)(unsafe.Add(a, uint32(e3))) = uint16(e2)
	bD = e3
	U = cs
	bj = bC
	bk = l
	bE = bi
	bF = ae
	bG = an
	bH = ao
	bl = aN
	bI = ap
	bJ = aq
	bK = ar
	goto f
bh:
	e1 = l + ae
	hB = 1
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(hB)
	bD = e1
	U = cs
	bj = bC
	bk = l
	bE = bi
	bF = ae
	bG = an
	bH = ao
	bl = aN
	bI = ap
	bJ = aq
	bK = ar
	goto f
a1:
	c3 = U << 3
	*(*int32)(unsafe.Add(a, uint32(D+c3))) = -1
	hD = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = hD - 1
	hE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if hE == U {
		goto bk
	}
	fk = U
	fl = bj
	fm = bk
	fn = c3
	fo = bl
bl:
	fp = bg
	fq = fk
	fr = fl
	fs = fm
	ft = fn
	fu = fo
	goto a2
bk:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	c4 = U + 1
	if uint32(c4) < uint32(ct) {
		goto bm
	}
	fc = c4
bn:
	hF = *(*int32)(unsafe.Add(a, uint32(w)))
	fd = U
	cu = c3 + hF + 8
	fe = c4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = fd + 1
	ff = base.B2i32(uint32(c5) < uint32(ct))
	if ff == 0 {
		goto bp
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	fg = cu + 8
	hG = base.B2i32(cv == -1)
	if cv == -1 {
		fd = c5
		cu = fg
		fe = cv
		goto bo
	}
	c6 = c5
	fh = hG
	fi = fg
	fj = cv
bq:
	*(*int32)(unsafe.Add(a, uint32(a3))) = c6
	fk = c6
	fl = fh
	fm = ct
	fn = fi
	fo = fj
	goto bl
bm:
	fc = ct
	goto bn
bp:
	c6 = fc
	fh = ff
	fi = cu
	fj = fe
	goto bq
a3:
	c7 = ay + 1
	fv = *(*int32)(unsafe.Add(a, uint32(ah)))
	hI = base.B2i32(uint32(c7) < uint32(fv))
	if uint32(c7) < uint32(fv) {
		n = as
		aj = at
		dA = au
		bO = av
		cz = aw
		cA = af
		cB = ax
		dB = hI
		aI = c7
		a4 = az
		a5 = aA
		cC = aB
		V = aC
		a6 = aD
		a7 = aE
		H = aF
		goto u
	}
	goto a4
a6:
	fx = fw
	goto a7
a8:
	m.G0 = aH + 16
	m.StepsLeft = b
	return cw
}
func Fn7614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, et, eu, ev, ew, ex, B, ey, ez, eA, eB, eC, eD, eE, eF, p int32
	var q, n, cR, cS, cT, H, w, eG, eH, eI, eJ, eK, eL, eM, d, eN int32
	var eO, cU, cV, z, c, av, eP, aw, eQ, cW, cX, cY, by, bz, eR, cZ int32
	var eS, S, T, eT, eU, eV, eW, eX, eY, eZ, e0, aa, e1, e2, e3, e4 int32
	var e5, e6, e7, c0, e8, e9, fa, bA, fb, c1, c2, fc, fd, fe, ff, fg int32
	var fh, fi, c3, fj, fk, fl, fm, fn, c4, fo, fp, c5, fq, fr, fs, ft int32
	var fu, fv, fw, I, fx, fy, fz, fA, fB, fC, fD, bB, fE, bC, fF, fG int32
	var c6, c7, c8, bD, fH, c9, fI, fJ, fK, da, fL, fM, db, fN, fO, fP int32
	var fQ, fR, dc, fS, fT, fU, fV, fW, fX, dd, ax, fY, ab, fZ, de, f0 int32
	var s, bE, f1, bF, bG, df, f2, f3, ac, J, t, f4, f5, f6, ay, f7 int32
	var bH, K, az, f8, dg, dh, di, bI, bJ, f9, ga, gb, bK, gc, ad, bL int32
	var gd, ge, gf, dj, gg, ae, aA, L, N, O, gh, gi, gj, U, gk, gl int32
	var gm, aB, af, gn, bM, gp, gq, gr, gs, gt, dk, gu, gv, u, dl, gw int32
	var gx, gy, gz, gA, gB, gC, dm, gD, aC, dn, gE, gF, bN, bO, gG, do int32
	var gH, gI, dp, aD, gJ, gK, gL, gM, gN, gO, gP, dq, gQ, gR, gS, aE int32
	var gT, bP, gU, aF, gV, gW, gX, bQ, bR, bS, bT, aG, bU, bV, gY, dr int32
	var ds, bW, bX, bY, bZ, b0, b1, b2, gZ, aH, aI, aJ, ag, aK, aL, aM int32
	var g0, g1, g2, dt, ah, x, C, du, D, E, b3, g3, dv, ai, aN, g4 int32
	var g5, g6, g7, dw, b4, g8, b5, P, aO, g9, dx, dy, dz, b6, b7, ha int32
	var hb, hc, b8, hd, aP, V, he, hf, dA, aj, W, hg, hh, hi, hj, dB int32
	var b9, hk, ca, dC, cb, aQ, cc, hl, hm, hn, dD, aR, aS, aT, aU, aV int32
	var aW, ak, ho, dE, dF, o, cd, X, A, y, hp, aX, aY, hq, hr, hs int32
	var ht, aZ, al, Y, hu, hv, hw, hx, a0, hy, a1, dG, hz, dH, dI, hA int32
	var dJ, hB, dK, dL, a2, am, a3, an, hC, dM, hD, hE, hF, dN, a4, hG int32
	var dO, dP, hH, hI, ce, hJ, a5, a6, hK, hL, hM, cf, hN, a7, a8, a9 int32
	var Z, hO, ao, hP, hQ, hR, hS, hT, ap, hU, hV, hW, hX, hY, r, dQ int32
	var dR, cg, ch, hZ, h0, h1, h2, h3, h4, h5, ba, h6, dS, bb, bc, h7 int32
	var dT, h8, dU, h9, ia, F, ib, bd, ci, be, bf, ic, dV, dW, bg, bh int32
	var id, dX, ie, ig, dY, ih, dZ, cj, ii, ij, d0, ik, d1, d2, ck, cl int32
	var il, im, in, io, d3, Q, ip, d4, cm, cn, co, cp, cq, iq, ir, is int32
	var it, iu, iv, aq, iw, ix, iy, iz, iA, d5, d6, iB, ar, as, bi, iC int32
	var d7, iD, iE, iF, bj, iG, iH, iI, iJ, iK, iL, d8, iM, iN, at, au int32
	var iO, iP, iQ, iR, iS, iT, iU, cr, iV, d9, iW, ea, eb, iX, iY, cs int32
	var iZ, bk, i0, i1, ct, i2, i3, ec, i4, ed, i5, ee, ef, eg, i6, i7 int32
	var i8, i9, ja, jb, eh, jc, jd, je, cu, jf, ei, jg, jh, ej, bl, ji int32
	var jj, jk, jl, jm, bm, bn, bo, bp, jn, jo, jp, bq, cv, cw, cx, cy int32
	var cz, cA, jq, jr, js, cB, cC, cD, cE, cF, cG, cH, jt, ju, br, jv int32
	var jw, jx, ek, bs, el, cI, cJ, cK, cL, jy, jz, jA, bt, bu, jB, cM int32
	var jC, jD, jE, jF, jG, em, jH, jI, v, en, jJ, jK, jL, jM, jN, jO int32
	var jP, eo, jQ, bv, ep, jR, jS, cN, cO, jT, eq, jU, jV, er, bw, jW int32
	var jX, jY, jZ, j0, j1, j2, es, j3, j4, j5, bx, j6, cP, j7, cQ, j8 int32
	var j9, ka, e, f, g, h, i, j, k, l, kb, kc, kd, ke, kf, kg int32
	var G, kh, ki, kj int32
	R = 0
	et = m.G1
	if et == 2 {
		goto y
	}
	p = l0
	q = l1
	n = l2
	cR = R
	cS = R
	cT = R
	H = R
	w = R
z:
	eG = m.G1
	if eG == 2 {
		goto A
	}
	d = R
B:
	eN = m.G1
	if eN == 0 {
		goto C
	}
	z = cR
	c = cS
	av = cT
D:
	eP = m.G1
	if eP == 0 {
		goto E
	}
	aw = av
F:
	eQ = m.G1
	if eQ == 0 {
		goto G
	}
	by = z
	bz = aw
H:
	eR = m.G1
	cZ = 0
	if base.B2i32(eR == cZ)|base.B2i32(d == cZ) != 0 {
		goto I
	}
J:
	S = by
	T = bz
f:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
L:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 2) != 0 {
		goto M
	}
N:
	dd = S
	ax = T
O:
	fY = m.G1
	if fY != 0 {
		goto P
	}
	ab = base.B2i32(uint32(p-6) <= 4294967291)
Q:
	fZ = m.G1
	if fZ == 0 {
		goto R
	}
	s = ab
	bE = ax
S:
	f1 = m.G1
	if f1 == 0 {
		goto T
	}
	ac = bE
	J = H
	t = w
U:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	ay = s
W:
	f7 = m.G1
	if f7 == 0 {
		goto X
	}
	K = ay
	az = ac
Y:
	f8 = m.G1
	if f8 == 0 {
		goto Z
	}
	bJ = az
aa:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
	bK = K
ac:
	gc = m.G1
	if gc == 0 {
		goto ad
	}
ae:
	ad = bK
	bL = bJ
af:
	gd = m.G1
	if gd == 0 {
		goto ag
	}
	ae = p
	aA = q
	L = ad
	N = bL
	O = J
ah:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(d == 5) != 0 {
		goto ai
	}
	U = aA
aj:
	gk = m.G1
	if gk == 0 {
		goto ak
	}
	aB = ae
	af = n
al:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 6) != 0 {
		goto am
	}
	bP = aB
an:
	gU = m.G1
	if gU == 0 {
		goto ao
	}
	aF = bP
ap:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
ar:
	gX = m.G1
	if gX == 0 {
		goto as
	}
	bQ = aF
	bR = U
	bS = af
	bT = L
	aG = N
	bU = O
	bV = t
at:
	gY = m.G1
	if gY == 0 {
		goto au
	}
	ds = aG
av:
	bW = bQ
	bX = bR
	bY = bS
	bZ = bT
	b0 = ds
	b1 = bU
	b2 = bV
aw:
	gZ = m.G1
	if gZ == 0 {
		ah = bW
		x = bX
		C = bY
		du = b0
		D = b1
		E = b2
		b3 = bZ >> 1
		goto ax
	}
	aH = bW
	aI = bX
	aJ = bY
	ag = bZ
	aK = b0
	aL = b1
	aM = b2
n:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 8) != 0 {
		goto ay
	}
	dt = ag
az:
	ah = aH
	x = aI
	C = aJ
	du = aK
	D = aL
	E = aM
	b3 = dt
ax:
	g3 = m.G1
	if g3 == 0 {
		goto aA
	}
	ai = b3
	aN = du
aB:
	g4 = m.G1
	if g4|aN == 0 {
		b4 = ai >> 1
		goto aC
	}
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
	dw = ai
aE:
	b4 = dw
aC:
	g8 = m.G1
	if g8 == 0 {
		goto aF
	}
	P = b4
	aO = aN
aG:
	g9 = m.G1
	if g9 == 0 {
		goto aH
	}
	b7 = aO
aI:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 10) != 0 {
		goto aJ
	}
	b8 = P
aK:
	hd = m.G1
	if hd == 0 {
		goto aL
	}
aM:
	aP = b8
	V = b7
aN:
	he = m.G1
	if he == 0 {
		goto aO
	}
	aj = ah
	W = aP
aP:
	hg = m.G1
	if hg|W == 0 {
		b9 = aj >> 1
		goto aQ
	}
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(d == 11) != 0 {
		goto aR
	}
	dB = aj
aS:
	b9 = dB
aQ:
	hk = m.G1
	if hk == 0 {
		goto aT
	}
	aQ = b9
	cc = x
aU:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(d == 12) != 0 {
		goto aV
	}
	dD = aQ
aW:
	aR = cc
	aS = C
	aT = W
	aU = V
	aV = D
	aW = E
	ak = dD
g:
	ho = m.G1
	if ho == 0 {
		goto aX
	}
aY:
	dE = ak
	dF = aR
	o = aS
	cd = aT
	X = aU
	A = aV
	y = aW
aZ:
	hp = m.G1
	if hp == 0 {
		goto a0
	}
	aX = dE
	aY = dF
a1:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(d == 13) != 0 {
		goto a2
	}
a3:
	hs = m.G1
	if hs == 0 {
		goto a4
	}
	aZ = aX
	al = aY
	Y = cd
a5:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(d == 14) != 0 {
		goto a6
	}
a7:
	hw = m.G1
	if hw == 0 {
		goto a8
	}
	a0 = aZ
a9:
	hy = m.G1
	if hy == 0 {
		goto ba
	}
	a2 = a0
	am = al
	a3 = Y
	an = X
bb:
	hC = m.G1
	if a3 != 0 {
		goto bc
	}
	dM = 1
bd:
	if dM != 0 {
		goto be
	}
	a4 = a2
bf:
	hG = m.G1
	if hG == 0 {
		goto bg
	}
	a5 = a4
	a6 = a3
bh:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 16) != 0 {
		goto bi
	}
	cf = a5
bj:
	hN = m.G1
	if hN == 0 {
		goto bk
	}
bl:
	a7 = cf
	a8 = am
	a9 = a6
	Z = an
o:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 17) != 0 {
		goto bm
	}
bn:
	iA = m.G1
	if iA == 0 {
		goto bo
	}
	ar = a7
	as = a8
	bi = a9
bp:
	iC = m.G1
	if as != 0 {
		goto bq
	}
	d7 = 1
br:
	if d7 != 0 {
		goto bs
	}
	bl = ar
bt:
	ji = m.G1
	if ji == 0 {
		goto bu
	}
	bm = as
	bn = bi
	bo = Z
	bp = A
bv:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 20) != 0 {
		goto bw
	}
bx:
	jp = m.G1
	if jp == 0 {
		goto by
	}
	bq = bl
	cv = bm
	cw = o
	cx = bn
	cy = bo
	cz = bp
	cA = y
bz:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(d == 21) != 0 {
		goto bA
	}
bB:
	js = m.G1
	if js == 0 {
		goto bC
	}
	cB = bq
	cC = cv
	cD = cw
	cE = cx
	cF = cy
	cG = cz
	cH = cA
bD:
	jt = m.G1
	if jt == 0 {
		goto bE
	}
	br = cB
bF:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(d == 22) != 0 {
		goto bG
	}
bH:
	jx = m.G1
	if jx == 0 {
		goto bI
	}
	ek = br
	bs = cC
	el = cD
	cI = cE
	cJ = cF
	cK = cG
	cL = cH
bJ:
	jy = m.G1
	if jy == 0 {
		goto bK
	}
	bt = ek
	bu = el
bL:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(d == 23) != 0 {
		goto bM
	}
	cP = bt
bN:
	j7 = m.G1
	if j7 == 0 {
		goto bO
	}
	cQ = cP
bP:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(d == 24) != 0 {
		goto bQ
	}
bR:
	ka = m.G1
	if ka == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 32
	ex = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	ez = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(B)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(B)+28))
	eF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = ey
	q = eF
	n = ez
	cR = eA
	cS = eB
	cT = eC
	H = eD
	w = eE
	goto z
a:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = l
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = k
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 32
	m.StepsLeft = b
	return 0
A:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	d = eM
	goto B
C:
	eO = m.G0
	cU = eO + -64
	m.G0 = cU
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	z = cV
	c = cU
	av = base.B2i32(cV&542720 == 0)
	goto D
E:
	if av != 0 {
		dd = z
		ax = av
		goto O
	}
	aw = base.B2i32(n == 0)
	goto F
G:
	if aw != 0 {
		S = z
		T = aw
		goto f
	}
	cW = n & 3
	if cW != 0 {
		S = z
		T = cW
		goto f
	}
	cX = base.B2i32(z&16415 != 16389)
	if z&16415 != 16389 {
		S = z
		T = cX
		goto f
	}
	cY = z & -16411
	*(*int32)(unsafe.Add(a, uint32(n))) = cY
	by = cY
	bz = cX
	goto H
I:
	m.StepsLeft = b - 1
	Fn3999(m, n)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		e = p
		f = q
		g = n
		h = by
		i = bz
		j = H
		k = w
		l = 0
		goto a
	}
	goto J
K:
	eU = m.G1
	if eU == 2 {
		goto bT
	}
	aa = n
bU:
	e1 = m.G1
	if e1 == 2 {
		goto bV
	}
	c0 = 0
bW:
	e8 = m.G1
	if e8 == 0 {
		goto bX
	}
	bA = aa
bY:
	fb = m.G1
	c1 = 0
	if base.B2i32(fb == c1)|base.B2i32(c0 == c1) != 0 {
		goto bZ
	}
b0:
	fd = m.G1
	if fd == 0 {
		goto b1
	}
c:
	c4 = 1
	fo = m.G1
	if fo == c4 {
		e = p
		f = q
		g = n
		h = S
		i = T
		j = H
		k = w
		l = c4
		goto a
	}
	goto L
bT:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aa = e0
	goto bU
b2:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = c2
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + c3
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bA
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + c3
	goto c
bV:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	c0 = e7
	goto bW
bX:
	if aa == 0 {
		goto c
	}
	if aa&3 != 0 {
		goto c
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if e9&8 == 0 {
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, _consts[77]))
	bA = fa
	goto bY
bZ:
	c2 = 0
	m.StepsLeft = b - 1
	Fn3887(m, bA, 16899486, c2)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto b2
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c5 = 0
	fq = m.G1
	if fq == 2 {
		goto b3
	}
	I = n
b4:
	fx = m.G1
	if fx == 2 {
		goto b5
	}
	bB = c5
b6:
	fE = m.G1
	if fE != 0 {
		goto b7
	}
	bC = base.B2i32(I == 0)
b8:
	fF = m.G1
	fG = m.G1
	if fG != 0 {
		goto b9
	}
	if bC != 0 {
		goto h
	}
	if I&3 != 0 {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if c6&2048 != 0 {
		goto h
	}
	c7 = base.B2i32(c6&16415 != 16389)
ca:
	if c7 != 0 {
		goto cb
	}
	c8 = 1
cc:
	bD = 0
	fH = m.G1
	if base.B2i32(fH == bD)|base.B2i32(bB == bD) != 0 {
		goto cd
	}
	c9 = bD
ce:
	if c9 != 0 {
		goto cf
	}
cg:
	fJ = m.G1
	if fJ == 0 {
		goto p
	}
h:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(bB == 1) != 0 {
		goto ch
	}
ci:
	fM = m.G1
	if fM == 0 {
		goto cj
	}
p:
	fX = m.G1
	if fX == 1 {
		e = p
		f = q
		g = n
		h = S
		i = T
		j = H
		k = w
		l = 2
		goto a
	}
	goto N
b3:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	I = fw
	goto b4
q:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = db
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	dc = 4
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + dc
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = I
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + dc
	goto p
b5:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	bB = fD
	goto b6
b7:
	bC = c5
	goto b8
b9:
	c7 = bC
	goto ca
cb:
	c8 = fF
	goto cc
cd:
	c9 = c8
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn7454(m, I)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		db = 0
		goto q
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn3997(m, I)
	a = m.M
	b = m.StepsLeft
	da = 1
	fL = m.G1
	if fL == da {
		db = da
		goto q
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ab = dd
	goto Q
R:
	if ab != 0 {
		bq = p
		cv = q
		cw = n
		cx = ab
		cy = ax
		cz = H
		cA = w
		goto bz
	}
	de = 2
	if base.B2i32(p != 5)&base.B2i32(uint32(de) <= uint32(p-de)) != 0 {
		cB = p
		cC = q
		cD = n
		cE = ab
		cF = ax
		cG = H
		cH = w
		goto bD
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(q)))
	s = f0
	bE = base.B2i32(p == 2)
	goto S
T:
	if bE != 0 {
		goto i
	}
	bF = s & 1
	bG = base.B2i32(p != 3)
	if p != 3 {
		bQ = p
		bR = q
		bS = n
		bT = s
		aG = bF
		bU = bG
		bV = w
		goto at
	}
	if bF != 0 {
		bW = p
		bX = q
		bY = n
		bZ = s
		b0 = bF
		b1 = bG
		b2 = w
		goto aw
	}
	if s == 0 {
		goto i
	}
	if s&2 != 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	f2 = base.B2i32(df&31 == 10)
	if df&31 == 10 {
		aH = p
		aI = q
		aJ = n
		ag = s
		aK = f2
		aL = bG
		aM = w
		goto n
	}
i:
	f3 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ac = c + 60
	J = c + 56
	t = f3
	goto U
V:
	m.StepsLeft = b - 1
	f5 = Fn6710(m, s, ac, J, t, 2)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		e = p
		f = q
		g = n
		h = s
		i = ac
		j = J
		k = t
		l = 3
		goto a
	}
	ay = f5
	goto W
X:
	if ay == 0 {
		ek = p
		bs = q
		el = n
		cI = ay
		cJ = ac
		cK = J
		cL = t
		goto bJ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bH
	K = bH
	az = base.B2i32(bH == 0)
	goto Y
Z:
	if az != 0 {
		bI = az
		goto r
	}
	dg = K & 3
	if dg != 0 {
		bI = dg
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	di = base.B2i32(dh&31 == 5)
	if dh&31 == 5 {
		ad = K
		bL = di
		goto af
	}
	bI = di
r:
	bJ = bI
	goto aa
ab:
	m.StepsLeft = b - 1
	ga = Fn5985(m, K, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = p
		f = q
		g = n
		h = K
		i = bJ
		j = J
		k = t
		l = 4
		goto a
	}
	bK = ga
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bK
	goto ae
ag:
	if p != 2 {
		gf = *(*int32)(unsafe.Add(a, uint32(ad+12)))
		dj = q + 8
		gg = *(*int32)(unsafe.Add(a, uint32(dj)))
		ae = dj
		aA = gg
		L = gf
		N = c + 52
		O = c + 48
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	aR = q
	aS = n
	aT = ad
	aU = bL
	aV = J
	aW = t
	ak = ge
	goto g
ai:
	m.StepsLeft = b - 1
	gi = Fn6710(m, aA, N, O, L, 2)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		e = ae
		f = aA
		g = n
		h = L
		i = N
		j = O
		k = t
		l = 5
		goto a
	}
	U = gi
	goto aj
ak:
	if U != 0 {
		dE = ae
		dF = U
		o = n
		cd = L
		X = N
		A = O
		y = t
		goto aZ
	}
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	gm = *(*int32)(unsafe.Add(a, uint32(ae)))
	aB = gm
	af = gl
	goto al
am:
	bM = 0
	gp = m.G1
	if gp == 2 {
		goto ck
	}
	u = aB
	dl = bM
cl:
	gw = m.G1
	if gw == 2 {
		goto cm
	}
	dm = bM
cn:
	gD = m.G1
	if gD == 0 {
		goto co
	}
	aC = dl
	dn = bM
cp:
	gE = m.G1
	if gE == 0 {
		goto cq
	}
	bO = aC
cr:
	gG = m.G1
	do = 0
	if base.B2i32(gG == do)|base.B2i32(dm == do) != 0 {
		goto cs
	}
	dp = bO
ct:
	aD = dp
j:
	gJ = m.G1
	if gJ == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gT = m.G1
	if gT == 1 {
		e = aB
		f = U
		g = af
		h = L
		i = N
		j = O
		k = t
		l = 6
		goto a
	}
	bP = aE
	goto an
ck:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(dk)))
	gv = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	u = gu
	dl = gv
	goto cl
cv:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = u
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = bO
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	aE = 0
	goto d
cm:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	dm = gC
	goto cn
co:
	if u == 2 {
		goto cw
	}
	if u&1 != 0 {
		goto cx
	}
	aC = 16848188
	dn = base.B2i32(u&254 == 14)
	goto cp
cw:
	aE = 16849188
	goto d
cx:
	aE = 16829187
	goto d
cq:
	if dn != 0 {
		aD = aC
		goto j
	}
	if u == 0 {
		goto s
	}
	if u&2 != 0 {
		goto s
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u)))
	if gF&31 == 20 {
		aD = aC
		goto j
	}
s:
	if u == 6 {
		goto cy
	}
	bN = 16871428
cz:
	switch u {
	case 0, 6:
		aD = bN
		goto j
	default:
	}
	bO = bN
	goto cr
cy:
	bN = 16865314
	goto cz
cs:
	m.StepsLeft = b - 1
	gH = Fn8331(m, u)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto cv
	}
	dp = gH
	goto ct
cu:
	aE = aD
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bP
	aF = c + 32
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3887(m, af, 16964665, aF)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		e = aF
		f = U
		g = af
		h = L
		i = N
		j = O
		k = t
		l = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dr = base.B2i32(aG == 0)
	if aG == 0 {
		aH = bQ
		aI = bR
		aJ = bS
		ag = bT
		aK = dr
		aL = bU
		aM = bV
		goto n
	}
	ds = dr
	goto av
ay:
	m.StepsLeft = b - 1
	g1 = Fn5792(m, ag)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		e = aH
		f = aI
		g = aJ
		h = ag
		i = aK
		j = aL
		k = aM
		l = 8
		goto a
	}
	dt = g1
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b3
	dv = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ai = dv
	aN = base.B2i32(dv&1 == 0)
	goto aB
aD:
	m.StepsLeft = b - 1
	g6 = Fn5792(m, ai)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		e = ah
		f = x
		g = C
		h = ai
		i = aN
		j = D
		k = E
		l = 9
		goto a
	}
	dw = g6
	goto aE
aF:
	b5 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b4
	P = b5
	aO = base.B2i32(b5 == 0)
	goto aG
aH:
	if aO != 0 {
		b6 = aO
		goto t
	}
	dx = P & 3
	if dx != 0 {
		b6 = dx
		goto t
	}
	dy = *(*int32)(unsafe.Add(a, uint32(P)))
	dz = base.B2i32(dy&31 == 5)
	if dy&31 == 5 {
		aP = P
		V = dz
		goto aN
	}
	b6 = dz
t:
	b7 = b6
	goto aI
aJ:
	m.StepsLeft = b - 1
	hb = Fn5985(m, P, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		e = ah
		f = x
		g = C
		h = P
		i = b7
		j = D
		k = E
		l = 10
		goto a
	}
	b8 = hb
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b8
	goto aM
aO:
	if ah != 3 {
		dA = *(*int32)(unsafe.Add(a, uint32(x+12)))
		aj = dA
		W = base.B2i32(dA&1 == 0)
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	aR = x
	aS = C
	aT = aP
	aU = V
	aV = D
	aW = E
	ak = hf
	goto g
aR:
	m.StepsLeft = b - 1
	hi = Fn5792(m, aj)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		e = aj
		f = x
		g = C
		h = W
		i = V
		j = D
		k = E
		l = 11
		goto a
	}
	dB = hi
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dC = 0
	cb = base.B2i32(ca&1 == dC)
	if cb != dC {
		aQ = ca
		cc = cb
		goto aU
	}
	aR = cb
	aS = C
	aT = W
	aU = V
	aV = D
	aW = E
	ak = ca >> 1
	goto g
aV:
	m.StepsLeft = b - 1
	hm = Fn5792(m, aQ)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		e = aQ
		f = cc
		g = C
		h = W
		i = V
		j = D
		k = E
		l = 12
		goto a
	}
	dD = hm
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ak
	goto aY
a0:
	aX = c + 60
	aY = c + 56
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn7719(m, o, aX, aY)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		e = aX
		f = aY
		g = o
		h = cd
		i = X
		j = A
		k = y
		l = 13
		goto a
	}
	goto a3
a4:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = ht
	al = c + 52
	Y = c + 48
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn7719(m, aZ, al, Y)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		e = aZ
		f = al
		g = o
		h = Y
		i = X
		j = A
		k = y
		l = 14
		goto a
	}
	goto a7
a8:
	hx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a0 = base.B2i32(o != hx)
	goto a9
ba:
	if a0 != 0 {
		a7 = a0
		a8 = al
		a9 = Y
		Z = X
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hz = base.B2i32(a1 == dG)
	if a1 == dG {
		a7 = hz
		a8 = a1
		a9 = Y
		Z = X
		goto o
	}
	dH = o + 16
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if dI&8192 != 0 {
		goto cA
	}
	dJ = dH
cB:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dK = 127
	dL = int32(uint32(dI)>>22) & dK
	a2 = dL
	am = a1
	a3 = base.B2i32(dL != dK)
	an = dJ + hB
	goto bb
cA:
	hA = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = hA
	goto cB
bc:
	dM = hC
	goto bd
be:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(d == 15) != 0 {
		goto cC
	}
	dN = a2
cD:
	a4 = dN
	goto bf
cC:
	m.StepsLeft = b - 1
	hE = Fn3462(m, o)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		e = a2
		f = am
		g = o
		h = a3
		i = an
		j = A
		k = y
		l = 15
		goto a
	}
	dN = hE
	goto cD
bg:
	dO = 0
	if a4 < dO {
		ce = dO
		goto u
	}
	dP = a4 & 16777215
	hH = *(*int32)(unsafe.Add(a, _consts[78]))
	if hH <= dP {
		ce = 0
		goto u
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dP<<4)+uint32(_consts[79])))
	ce = hI
u:
	hJ = *(*int32)(unsafe.Add(a, _consts[13]))
	a5 = ce
	a6 = hJ
	goto bh
bi:
	m.StepsLeft = b - 1
	hL = Fn7417(m, a6, an, am, a5)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		e = a5
		f = am
		g = o
		h = a6
		i = an
		j = A
		k = y
		l = 16
		goto a
	}
	cf = hL
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cf
	goto bl
bm:
	ao = 0
	hP = m.G1
	if hP == 2 {
		goto cE
	}
	r = o
	dQ = ao
	dR = ao
	cg = ao
	ch = ao
cF:
	hZ = m.G1
	if hZ == 2 {
		goto cG
	}
	ba = ao
cH:
	h6 = m.G1
	if h6 == 0 {
		goto cI
	}
	bb = dQ
	bc = dR
cJ:
	h7 = m.G1
	if bc != 0 {
		goto cK
	}
	dT = 1
cL:
	if dT == 0 {
		Q = bb
		goto b
	}
	h8 = m.G1
	dU = 0
	if base.B2i32(h8 == dU)|base.B2i32(ba == dU) != 0 {
		goto cM
	}
cN:
	ia = m.G1
	if ia == 0 {
		goto cO
	}
	bd = bb
	ci = bc
	be = cg
	bf = ch
cP:
	ic = m.G1
	if ic == 0 {
		goto cQ
	}
	bg = bd
	bh = ci
cR:
	id = m.G1
	if bh != 0 {
		goto cS
	}
	dX = 1
cT:
	if dX != 0 {
		goto cU
	}
	cj = bg
cV:
	ii = m.G1
	if ii == 0 {
		goto cW
	}
	d1 = cj
	d2 = bh
cX:
	ck = d1
	cl = d2
cY:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(ba == 2) != 0 {
		goto cZ
	}
c0:
	in = m.G1
	if in == 0 {
		goto c1
	}
	d3 = ck
c2:
	Q = d3
b:
	ip = m.G1
	d4 = 3145728
	if base.B2i32(ip == 0)&base.B2i32(Q&d4 == d4) != 0 {
		goto c3
	}
v:
	iz = m.G1
	if iz == 1 {
		e = a7
		f = a8
		g = o
		h = a9
		i = Z
		j = A
		k = y
		l = 17
		goto a
	}
	goto bn
cE:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 20
	hT = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(ap)))
	hV = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	r = hU
	dQ = hY
	dR = hV
	cg = hX
	ch = hW
	goto cF
k:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = cq
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = r
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = co
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 20
	goto v
cG:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	ba = h5
	goto cH
cI:
	dS = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = dS
	bc = base.B2i32(dS&1074288640 == 0)
	goto cJ
cK:
	dT = h7
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn7421(m, r)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		cm = bb
		cn = bc
		co = cg
		cp = ch
		cq = 0
		goto k
	}
	goto cN
cO:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F&8192 == 0 {
		Q = F
		goto b
	}
	if r == 0 {
		Q = F
		goto b
	}
	if r&3 != 0 {
		Q = F
		goto b
	}
	if F&1073745920 == 0 {
		Q = F
		goto b
	}
	ib = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bd = F
	ci = 1
	be = base.B2i32(uint32(F&532676608) < 12582912)
	bf = ib
	goto cP
cQ:
	if be != 0 {
		ck = bd
		cl = ci
		goto cY
	}
	dV = 127
	dW = int32(uint32(bd)>>22) & dV
	bg = dW
	bh = base.B2i32(dW != dV)
	goto cR
cS:
	dX = id
	goto cT
cU:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(ba == 1) != 0 {
		goto c4
	}
	dZ = bg
c5:
	cj = dZ
	goto cV
c4:
	m.StepsLeft = b - 1
	ig = Fn3462(m, r)
	a = m.M
	b = m.StepsLeft
	dY = 1
	ih = m.G1
	if ih == dY {
		cm = bg
		cn = bh
		co = be
		cp = bf
		cq = dY
		goto k
	}
	dZ = ig
	goto c5
cW:
	m.StepsLeft = b - 1
	ij = Fn3469(m, cj)
	a = m.M
	b = m.StepsLeft
	d0 = ij + 12
	ik = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = d0
	d2 = ik
	goto cX
cZ:
	m.StepsLeft = b - 1
	Fn7411(m, r, bf, 0, cl)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		cm = ck
		cn = cl
		co = be
		cp = bf
		cq = 2
		goto k
	}
	goto c0
c1:
	io = *(*int32)(unsafe.Add(a, uint32(r)))
	d3 = io
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(r))) = Q & -3145729
	goto v
bo:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iB = *(*int32)(unsafe.Add(a, uint32(d6)))
	ar = d6
	as = base.B2i32((d5^iB)&532676608 == 0)
	bi = d5
	goto bp
bq:
	d7 = iC
	goto br
bs:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 18) != 0 {
		goto c6
	}
	bj = ar
c7:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 19) != 0 {
		goto c8
	}
	ei = bj
c9:
	jg = m.G1
	if jg != 0 {
		goto da
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ej = jh
db:
	bl = ej
	goto bt
c6:
	m.StepsLeft = b - 1
	iE = Fn3496(m, o, ar)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		e = ar
		f = as
		g = o
		h = bi
		i = Z
		j = A
		k = y
		l = 18
		goto a
	}
	bj = iE
	goto c7
c8:
	iH = m.G1
	if iH == 2 {
		goto dc
	}
	at = o
	au = bj
dd:
	iO = m.G1
	if iO == 2 {
		goto de
	}
	cr = 0
df:
	iV = m.G1
	if au != 0 {
		goto dg
	}
	d9 = 1
dh:
	if d9 != 0 {
		goto di
	}
	bk = at
dj:
	i0 = m.G1
	if i0 == 0 {
		goto dk
	}
	ct = au
dl:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(cr == 1) != 0 {
		goto dm
	}
	ed = bk
dn:
	i5 = m.G1
	if i5 == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jf = m.G1
	if jf == 1 {
		e = bj
		f = as
		g = o
		h = bi
		i = Z
		j = A
		k = y
		l = 19
		goto a
	}
	ei = cu
	goto c9
dc:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 8
	iL = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(d8)))
	iN = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	at = iM
	au = iN
	goto dd
w:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = eg
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ee
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = ef
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 8
	cu = 0
	goto l
de:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	cr = iU
	goto df
dg:
	d9 = iV
	goto dh
di:
	iW = m.G1
	ea = 0
	if base.B2i32(iW == ea)|base.B2i32(cr == ea) != 0 {
		goto dp
	}
	cs = at
dq:
	iZ = m.G1
	if iZ == 0 {
		goto dr
	}
	bk = cs
	goto dj
dp:
	eb = 0
	m.StepsLeft = b - 1
	iX = Fn3491(m, at, eb)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		ee = at
		ef = au
		eg = eb
		goto w
	}
	cs = iX
	goto dq
dr:
	cu = cs
	goto l
dk:
	i1 = *(*int32)(unsafe.Add(a, uint32(au+68)))
	ct = i1 & 16777215
	goto dl
dm:
	m.StepsLeft = b - 1
	i3 = Fn3491(m, bk, ct)
	a = m.M
	b = m.StepsLeft
	ec = 1
	i4 = m.G1
	if i4 == ec {
		ee = bk
		ef = ct
		eg = ec
		goto w
	}
	ed = i3
	goto dn
do:
	cu = ed
	goto l
da:
	ej = ei
	goto db
bu:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bm = jm
	bn = jj
	bo = jk
	bp = jl
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn7543(m, o, bm, bn, bl, bo, bp)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		e = bl
		f = bm
		g = o
		h = bn
		i = bo
		j = bp
		k = y
		l = 20
		goto a
	}
	goto bx
by:
	m.G0 = c - -64
	m.StepsLeft = b
	return o
bA:
	m.StepsLeft = b - 1
	Fn8492(m, bq, 2, 5)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		e = bq
		f = cv
		g = cw
		h = cx
		i = cy
		j = cz
		k = cA
		l = 21
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	ju = *(*int32)(unsafe.Add(a, _consts[11]))
	br = ju
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn3887(m, br, 16968168, c)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		e = br
		f = cC
		g = cD
		h = cE
		i = cF
		j = cG
		k = cH
		l = 22
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	jz = *(*int32)(unsafe.Add(a, _consts[0]))
	jA = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = jA
	bu = jz
	goto bL
bM:
	cM = 0
	jC = m.G1
	if jC == 2 {
		goto ds
	}
	v = bt
	en = cM
dt:
	jJ = m.G1
	if jJ == 2 {
		goto du
	}
	eo = cM
dv:
	jQ = m.G1
	if jQ == 0 {
		goto dw
	}
	bv = en
	ep = cM
dx:
	jR = m.G1
	if jR == 0 {
		goto dy
	}
	cO = bv
dz:
	jT = m.G1
	eq = 0
	if base.B2i32(jT == eq)|base.B2i32(eo == eq) != 0 {
		goto dA
	}
	er = cO
dB:
	bw = er
m:
	jW = m.G1
	if jW == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j6 = m.G1
	if j6 == 1 {
		e = bt
		f = bs
		g = bu
		h = cI
		i = cJ
		j = cK
		k = cL
		l = 23
		goto a
	}
	cP = bx
	goto bN
ds:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 8
	jG = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(em)))
	jI = *(*int32)(unsafe.Add(a, uint32(em)+4))
	v = jH
	en = jI
	goto dt
dD:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(es))) = v
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = cO
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 8
	bx = 0
	goto e
du:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	eo = jP
	goto dv
dw:
	if v == 2 {
		goto dE
	}
	if v&1 != 0 {
		goto dF
	}
	bv = 16848188
	ep = base.B2i32(v&254 == 14)
	goto dx
dE:
	bx = 16849188
	goto e
dF:
	bx = 16829187
	goto e
dy:
	if ep != 0 {
		bw = bv
		goto m
	}
	if v == 0 {
		goto x
	}
	if v&2 != 0 {
		goto x
	}
	jS = *(*int32)(unsafe.Add(a, uint32(v)))
	if jS&31 == 20 {
		bw = bv
		goto m
	}
x:
	if v == 6 {
		goto dG
	}
	cN = 16871428
dH:
	switch v {
	case 0, 6:
		bw = cN
		goto m
	default:
	}
	cO = cN
	goto dz
dG:
	cN = 16865314
	goto dH
dA:
	m.StepsLeft = b - 1
	jU = Fn8331(m, v)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		goto dD
	}
	er = jU
	goto dB
dC:
	bx = bw
	goto e
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	cQ = c + 16
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn3887(m, bu, 16964665, cQ)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		e = cQ
		f = bs
		g = bu
		h = cI
		i = cJ
		j = cK
		k = cL
		l = 24
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8003(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dX, dY, dZ, d0, d1, g, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, k, a7, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, ee int32
	var ef, eg, eh, ei, ej, ek, Q, el, em, cd, ce, en, eo, ep, eq, er int32
	var a8, cf, a9, cg, ch, ci, cj, l, I, R, ah, ck, ba, bb, cl, cm int32
	var bc, bd, ai, aj, es, cn, S, be, et, co, bf, q, eu, cp, cq, ev int32
	var bg, r, ak, ew, cr, bh, bi, J, K, ex, ey, ez, al, eA, cs, bj int32
	var eB, eC, eD, eE, eF, am, eG, eH, eI, eJ, bk, bl, ct, bm, eK, eL int32
	var eM, eN, eO, eP, eQ, cu, eR, eS, bn, eT, cv, bo, eU, eV, eW, eX int32
	var eY, T, eZ, e0, e1, e2, e3, bp, bq, an, cw, cx, e4, e5, e6, e7 int32
	var e8, e9, fa, cy, fb, fc, br, cz, fd, fe, ff, bs, bt, fg, cA, fh int32
	var fi, cB, fj, fk, fl, fm, fn, fo, fp, U, fq, fr, fs, cC, ft, ao int32
	var fu, cD, fv, fw, ap, fx, fy, fz, fA, fB, fC, fD, aq, fE, fF, fG int32
	var cE, fH, ar, fI, fJ, cF, as, fK, fL, V, fM, s, fN, fO, fP, fQ int32
	var fR, i, fS, fT, fU, fV, fW, fX, fY, fZ, f0, bu, cG, cH, cI, bv int32
	var t, cJ, cK, u, f1, f2, f3, f4, f5, f6, f7, n, f8, f9, d, bw int32
	var bx, ga, gb, W, gc, by, cL, cM, cN, bz, cO, gd, cP, ge, bA, bB int32
	var e, X, at, v, Y, w, gf, cQ, gg, gh, x, gi, gj, gk, gl, gm int32
	var gn, gp, cR, gq, gr, c, cS, gs, gt, bC, gu, gv, gw, gx, gy, gz int32
	var gA, gB, cT, gC, cU, gD, bD, gE, cV, gF, gG, gH, gI, gJ, gK, gL int32
	var cW, gM, gN, gO, cX, cY, gP, o, gQ, gR, au, av, aw, gS, cZ, gT int32
	var gU, gV, gW, gX, ax, gY, gZ, g0, g1, ay, bE, bF, bG, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, c0, c1, ha, hb, c2, hc, hd, he, hf, hg, hh int32
	var hi, az, hj, hk, hl, c3, hm, bH, hn, ho, hp, aA, bI, aB, aC, hq int32
	var hr, Z, hs, aa, ht, hu, hv, hw, hx, aD, hy, hz, hA, hB, aE, c4 int32
	var c5, c6, hC, hD, hE, hF, hG, hH, hI, c7, hJ, hK, c8, c9, da, db int32
	var hL, dc, dd, de, hM, hN, hO, bJ, df, bK, bL, bM, dg, dh, bN, hP int32
	var di, hQ, hR, hS, hT, hU, hV, hW, hX, aF, hY, hZ, h0, dj, h1, bO int32
	var h2, h3, h4, aG, aH, h5, ab, h6, h7, h8, h9, ia, L, ib, ic, id int32
	var ie, ig, ih, N, ac, dk, dl, dm, dn, ii, ij, ik, il, im, in, io int32
	var bP, ip, do, dp, bQ, dq, aI, dr, ad, iq, ir, is, aJ, it, iu, iv int32
	var aK, iw, ix, aL, iy, ds, dt, iz, iA, du, iB, dv, dw, iC, dx, iD int32
	var iE, iF, dy, aM, iG, iH, dz, dA, iI, iJ, iK, iL, iM, iN, O, iO int32
	var iP, iQ, iR, P, aN, bR, aO, aP, bS, bT, iS, iT, bU, iU, dB, bV int32
	var bW, dC, iV, ae, iW, iX, aQ, iY, iZ, dD, i0, i1, bX, y, i2, i3 int32
	var i4, aR, i5, i6, aS, i7, i8, i9, dE, ja, dF, jb, jc, jd, je, jf int32
	var jg, jh, ji, bY, jj, jk, jl, jm, jn, jo, jp, dG, jq, dH, jr, bZ int32
	var js, dI, jt, ju, jv, jw, jx, jy, jz, dJ, jA, jB, jC, jD, jE, jF int32
	var jG, z, A, B, C, D, E, F, G, H, jH, jI, jJ, jK, jL, jM int32
	var j, jN, jO, jP, dK, dL, jQ, dM, jR, p, dN, af, ag, jS, jT, aT int32
	var jU, jV, jW, dO, jX, dP, jY, jZ, j0, dQ, j1, aU, dR, j2, b0, aV int32
	var b1, j3, j4, aW, aX, aY, aZ, j5, j6, dS, j7, a0, a1, a2, a3, a4 int32
	var a5, j8, j9, ka, kb, kc, kd, h, ke, kf, kg int32
	var dT, a6, kh, dU, dV, dW, b2, ki, kj int64
	_, _ = iz, i8
	f = 0
	dT = 0
	dX = m.G1
	if dX == 2 {
		goto o
	}
	k = l0
	a7 = f
	b3 = f
	b4 = f
	b5 = f
	b6 = f
	b7 = f
	b8 = f
	b9 = f
	ca = f
	cb = f
	cc = f
p:
	ee = m.G1
	if ee == 2 {
		goto q
	}
	Q = f
r:
	el = m.G1
	if el == 0 {
		goto s
	}
	ci = k
	cj = a7
	l = b4
	I = b5
	R = b8
	ah = b9
	ck = ca
	ba = cc
	dU = dT
	dV = dT
t:
	bb = ci
	cl = cj
	cm = b3
	bc = b6
	bd = b7
	ai = ck
	aj = cb
	dW = dU
	b2 = dV
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = m.G1
	if es == 0 {
		goto v
	}
	S = bb
	be = cl
w:
	et = m.G1
	if et == 0 {
		goto x
	}
	bf = be
	q = cm
y:
	eu = m.G1
	if eu == 0 {
		goto z
	}
	bg = bf
	r = bc
	ak = bd
A:
	ew = m.G1
	if ew == 0 {
		goto B
	}
	bi = bg
	J = ak
	K = aj
C:
	ex = m.G1
	if ex == 0 {
		goto D
	}
	al = bi
E:
	eA = m.G1
	cs = 0
	if base.B2i32(eA == cs)|base.B2i32(Q == cs) != 0 {
		goto F
	}
	ar = al
G:
	fI = m.G1
	if fI == 0 {
		goto H
	}
	cF = ar
I:
	as = cF
J:
	fK = m.G1
	if fK == 0 {
		goto K
	}
	V = q
L:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(Q == 1) != 0 {
		goto M
	}
	dM = as
N:
	jR = m.G1
	if jR == 0 {
		goto O
	}
	p = dM
	dN = V
	af = J
	ag = K
P:
	jS = m.G1
	if jS == 0 {
		goto Q
	}
	aT = dN
R:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(Q == 2) != 0 {
		goto S
	}
	dO = aT
T:
	jX = m.G1
	if jX == 0 {
		goto U
	}
	b0 = p
	aV = dO
	b1 = r
V:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(Q == 3) != 0 {
		goto W
	}
X:
	aW = aV
	aX = b1
	aY = af
	aZ = ag
d:
	j5 = m.G1
	if j5 == 0 {
		goto Y
	}
Z:
	j7 = m.G1
	if j7 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 48
	d1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+36))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = d2
	a7 = ed
	b3 = d3
	b4 = d4
	b5 = d5
	b6 = d6
	b7 = d7
	b8 = d8
	b9 = d9
	ca = ea
	cb = eb
	cc = ec
	goto p
b:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = a5
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ba
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 48
	m.StepsLeft = b
	return 0
q:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	Q = ek
	goto r
s:
	em = m.G0
	cd = 16
	ce = em - cd
	m.G0 = ce
	en = *(*int32)(unsafe.Add(a, uint32(k+140)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+28)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+cd)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+220)))
	er = *(*int32)(unsafe.Add(a, _consts[72]))
	a6 = *(*int64)(unsafe.Add(a, uint32(er+192)))
	a8 = k + 152
	kh = *(*int64)(unsafe.Add(a, uint32(a8)))
	if a6 != kh {
		goto ab
	}
	cg = a7
ac:
	ch = k + 132
	ci = ch
	cj = cg
	l = ce
	I = ch
	R = eq
	ah = a8
	ck = 0
	ba = k + 136
	dU = a6
	dV = a6
	goto t
ab:
	*(*int64)(unsafe.Add(a, uint32(a8))) = a6
	cf = k + 136
	a9 = k + 132
	*(*int32)(unsafe.Add(a, uint32(cf))) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = a9
	cg = cf
	goto ac
v:
	cn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if dW != b2 {
		goto ad
	}
ae:
	S = cn
	be = base.B2i32(cn == I)
	goto w
ad:
	*(*int64)(unsafe.Add(a, uint32(ah))) = b2
	*(*int32)(unsafe.Add(a, uint32(ba))) = I
	*(*int32)(unsafe.Add(a, uint32(I))) = I
	goto ae
x:
	if be != 0 {
		goto Z
	}
	co = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bf = base.B2i32(co == 0)
	q = co
	goto y
z:
	if bf != 0 {
		aW = q
		aX = bc
		aY = bd
		aZ = aj
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q+28)))
	cq = cp + 244
	ev = *(*int32)(unsafe.Add(a, uint32(cq)))
	bg = cp
	r = cq
	ak = base.B2i32(ev == 2)
	goto A
B:
	if ak != 0 {
		p = bg
		dN = q
		af = ak
		ag = aj
		goto P
	}
	cr = S + 12
	bh = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bh
	bi = bh
	J = cr
	K = base.B2i32(bh != 2)
	goto C
D:
	if K != 0 {
		as = bi
		goto J
	}
	ey = *(*int32)(unsafe.Add(a, uint32(q+24)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+12)))
	al = ez
	goto E
F:
	bj = 0
	eB = m.G1
	if eB == 2 {
		goto af
	}
	bk = R
	bl = bj
	ct = bj
	bm = al
ag:
	eK = m.G1
	if eK == 2 {
		goto ah
	}
	cu = bj
ai:
	eR = m.G1
	if eR == 0 {
		goto aj
	}
	bn = ct
ak:
	eT = m.G1
	cv = 0
	if base.B2i32(eT == cv)|base.B2i32(cu == cv) != 0 {
		goto al
	}
	ao = bl
am:
	fu = m.G1
	if fu == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fH = m.G1
	if fH == 1 {
		a0 = al
		a1 = q
		a2 = r
		a3 = J
		a4 = K
		a5 = 0
		goto b
	}
	ar = cE
	goto G
af:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(am)))
	eH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bk = eH
	bl = eJ
	ct = eI
	bm = eG
	goto ag
ao:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bm
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bl
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	cE = 0
	goto h
ah:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cu = eQ
	goto ai
aj:
	eS = *(*int32)(unsafe.Add(a, _consts[80]))
	bn = eS
	goto ak
al:
	bo = 0
	eU = m.G1
	if eU == 2 {
		goto ap
	}
	bp = bn
	bq = 12
	an = 18072268
	cw = bo
	cx = bo
aq:
	e4 = m.G1
	if e4 == 2 {
		goto ar
	}
	cy = bo
as:
	fb = m.G1
	if fb == 0 {
		goto at
	}
	bs = cw
	bt = cx
au:
	fg = m.G1
	cA = 0
	if base.B2i32(fg == cA)|base.B2i32(cy == cA) != 0 {
		goto av
	}
	cB = an
aw:
	fj = m.G1
	if fj == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ft = m.G1
	if ft == 1 {
		goto ao
	}
	ao = cC
	goto am
ap:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 20
	eY = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	e0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bp = eZ
	bq = e0
	an = e1
	cw = e3
	cx = e2
	goto aq
ay:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bp
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bs
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 20
	cC = 0
	goto i
ar:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	cy = fa
	goto as
at:
	fc = m.G0
	br = fc - 16
	m.G0 = br
	cz = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cz
	fd = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+12)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+328)))
	bs = ff
	bt = br
	goto au
av:
	m.StepsLeft = b - 1
	fh = Fn4368(m, bs, bp, bq, an)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto ay
	}
	cB = fh
	goto aw
ax:
	m.G0 = bt + 16
	cC = cB
	goto i
an:
	cD = ao + 20
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if fv&1 == 0 {
		goto az
	}
	ap = cD
aA:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+8))) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = bk
	cE = ao
	goto h
az:
	fw = *(*int32)(unsafe.Add(a, uint32(cD)))
	ap = fw
	goto aA
H:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cF = fJ
	goto I
K:
	fL = *(*int32)(unsafe.Add(a, uint32(r)))
	V = fL
	goto L
M:
	s = 0
	fN = m.G1
	if fN == 2 {
		goto aB
	}
	bu = as
	cG = s
	cH = s
	cI = s
	bv = R
	t = V
	cJ = s
	cK = s
	u = s
aC:
	f1 = m.G1
	if f1 == 2 {
		goto aD
	}
	n = s
aE:
	f8 = m.G1
	if f8 == 0 {
		goto aF
	}
	bB = bu
	e = cG
	X = cH
	at = cI
	v = bv
	Y = cJ
	w = cK
aG:
	gf = m.G1
	cQ = 0
	if base.B2i32(gf == cQ)|base.B2i32(n == cQ) != 0 {
		goto aH
	}
	x = bB
aI:
	gi = m.G1
	if gi == 0 {
		goto aJ
	}
aK:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(n == 1) != 0 {
		goto aL
	}
	o = at
aM:
	gQ = m.G1
	if gQ == 0 {
		goto aN
	}
	au = x
	av = X
	aw = Y
aO:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(n == 2) != 0 {
		goto aP
	}
	bH = t
aQ:
	hn = m.G1
	if hn == 0 {
		goto aR
	}
	aA = au
	bI = av
	aB = bH
	aC = aw
aS:
	hq = m.G1
	if hq == 0 {
		goto aT
	}
	Z = v
aU:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(n == 3) != 0 {
		goto aV
	}
	bO = bI
aW:
	h2 = m.G1
	if h2 == 0 {
		goto aX
	}
	aG = w
	aH = u
aY:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(n == 4) != 0 {
		goto aZ
	}
a0:
	P = aA
	aN = bO
	bR = Z
	aO = aB
	aP = aC
	bS = aG
	bT = aH
a1:
	iS = m.G1
	if iS == 0 {
		goto a2
	}
	bX = P
	y = bR
a3:
	i2 = m.G1
	if i2 == 0 {
		goto a4
	}
	aR = bX
a5:
	i5 = m.G1
	if i5 == 0 {
		goto a6
	}
	aS = aR
a7:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(n == 5) != 0 {
		goto a8
	}
a9:
	dE = aS
ba:
	ja = m.G1
	if ja == 0 {
		goto bb
	}
	dF = dE
bc:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(n == 6) != 0 {
		goto bd
	}
be:
	jG = m.G1
	if jG == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dL = 1
	jQ = m.G1
	if jQ == dL {
		a0 = as
		a1 = V
		a2 = r
		a3 = J
		a4 = K
		a5 = dL
		goto b
	}
	dM = dK
	goto N
aB:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 36
	fR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(i)))
	fT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(i)+24))
	fY = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bu = f0
	cG = fU
	cH = fX
	cI = fV
	bv = fT
	t = fS
	cJ = fW
	cK = fY
	u = fZ
	goto aC
a:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = H
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = G
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 36
	dK = 0
	goto j
aD:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	n = f7
	goto aE
aF:
	f9 = m.G0
	d = f9 - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bu
	bw = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bw
	bx = bw + 20
	ga = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = gb | 2
	W = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gc = *(*int32)(unsafe.Add(a, uint32(W+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = gc
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	by = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	cL = 12
	cM = *(*int32)(unsafe.Add(a, uint32(W+cL)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(W+28)))
	bz = *(*int32)(unsafe.Add(a, uint32(cN+16)))
	cO = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	gd = *(*int32)(unsafe.Add(a, uint32(cN+cL)))
	cP = base.B2i32(cO != gd)
	if cP == by {
		goto bg
	}
	bA = by
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA
	bB = bA
	e = d
	X = bz
	at = cP
	v = W
	Y = cM
	w = cO
	goto aG
bg:
	ge = *(*int32)(unsafe.Add(a, uint32(bz+48)))
	bA = ge
	goto bh
aH:
	m.StepsLeft = b - 1
	gg = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		z = bB
		A = X
		B = at
		C = v
		D = t
		E = Y
		F = w
		G = u
		H = 0
		goto a
	}
	x = gg
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[81]))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	goto aK
aL:
	gk = m.G1
	if gk == 2 {
		goto bi
	}
	c = x
	cS = 0
bj:
	gs = m.G0
	gt = m.G1
	if gt != 0 {
		goto bk
	}
	bC = gs
bl:
	gu = m.G1
	gv = m.G1
	if gv == 2 {
		goto bm
	}
	cT = 0
bn:
	if base.B2i32(gu == 0)|base.B2i32(cT == 0) != 0 {
		goto bo
	}
	cV = c
bp:
	gF = m.G1
	if gF == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cY = 1
	gP = m.G1
	if gP == cY {
		z = x
		A = X
		B = at
		C = v
		D = t
		E = Y
		F = w
		G = u
		H = cY
		goto a
	}
	o = cX
	goto aM
br:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = c
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = bC
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 8
	cX = 0
	goto k
bi:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 8
	gp = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(cR)))
	gr = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	c = gq
	cS = gr
	goto bj
bk:
	bC = cS
	goto bl
bm:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	cT = gB
	goto bn
bo:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	switch gC {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	case 3:
		goto bu
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gE = m.G1
	if gE == 1 {
		goto br
	}
	cV = bD
	goto bp
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 24584
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[85])) = c
	m.StepsLeft = b - 1
	Fn9765(m, c)
	a = m.M
	b = m.StepsLeft
	bD = -1
	goto e
bu:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = 2
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	bD = gD
	goto e
bt:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = 2
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = cU
	bD = cU
	goto e
bq:
	m.G0 = bC
	cX = cV
	goto k
aN:
	if o != 0 {
		aA = x
		bI = X
		aB = t
		aC = Y
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(v+12))) = e
	gR = *(*int32)(unsafe.Add(a, _consts[86]))
	au = gR
	av = 0
	aw = e + 40
	goto aO
aP:
	cZ = 2
	gT = m.G1
	if gT == cZ {
		goto bv
	}
	ay = t
	bE = au
	bF = cZ
	bG = aw
bw:
	g2 = m.G1
	g3 = m.G1
	if g3 == 2 {
		goto bx
	}
	c0 = 0
by:
	if base.B2i32(g2 == 0)|base.B2i32(c0 == 0) != 0 {
		goto bz
	}
	c2 = ay
bA:
	hc = m.G1
	if hc == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hm = m.G1
	if hm == 1 {
		z = au
		A = av
		B = o
		C = v
		D = t
		E = aw
		F = w
		G = u
		H = 2
		goto a
	}
	bH = c3
	goto aQ
bv:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 16
	gX = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(ax)))
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = gY
	bE = gZ
	bF = g0
	bG = g1
	goto bw
bC:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bG
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	c3 = 0
	goto l
bx:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	c0 = g9
	goto by
bz:
	c1 = 1
	m.StepsLeft = b - 1
	ha = Fn8540(m, ay, bE, bF, bG, c1)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == c1 {
		goto bC
	}
	c2 = ha
	goto bA
bB:
	c3 = c2
	goto l
aR:
	ho = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = ho
	aN = av
	bR = v
	aO = bH
	aP = hp
	bS = w
	bT = u
	goto a1
aT:
	hr = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Z = hr
	goto aU
aV:
	aa = 0
	ht = m.G1
	if ht == 2 {
		goto bD
	}
	aE = Z
	c4 = aa
	c5 = aa
	c6 = aa
bE:
	hC = m.G1
	if hC == 2 {
		goto bF
	}
	c7 = aa
bG:
	hJ = m.G1
	hK = m.G1
	if hK != 0 {
		goto bH
	}
	c8 = 12
	c9 = *(*int32)(unsafe.Add(a, uint32(aE+c8)))
	da = 16
	db = c9 + da
	hL = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+da)))
	hM = *(*int32)(unsafe.Add(a, uint32(de+44)))
	hN = *(*int32)(unsafe.Add(a, uint32(dd+c8)))
	if hM == hN {
		goto bI
	}
	bJ = dc
bJ:
	df = *(*int32)(unsafe.Add(a, uint32(c9+20)))
	bK = hL
	bL = df
	bM = bJ
	dg = base.B2i32(bJ == df)
bK:
	if dg != 0 {
		goto bL
	}
	dh = 1
bM:
	bN = 0
	hP = m.G1
	if base.B2i32(hP == bN)|base.B2i32(c7 == bN) != 0 {
		goto bN
	}
	di = bN
bO:
	if di != 0 {
		goto bP
	}
bQ:
	hR = m.G1
	if hR == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h1 = m.G1
	if h1 == 1 {
		z = aA
		A = bI
		B = o
		C = Z
		D = aB
		E = aC
		F = w
		G = u
		H = 3
		goto a
	}
	bO = dj
	goto aW
bD:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 16
	hx = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(aD)))
	hz = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = hy
	c4 = hB
	c5 = hz
	c6 = hA
	goto bE
bS:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bK
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 16
	dj = 0
	goto m
bF:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	c7 = hI
	goto bG
bH:
	bK = c4
	bL = c5
	bM = c6
	dg = aa
	goto bK
bI:
	hO = *(*int32)(unsafe.Add(a, uint32(de+48)))
	bJ = hO
	goto bJ
bL:
	dh = hJ
	goto bM
bN:
	di = dh
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn8982(m, bL, bM)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto bS
	}
	goto bQ
bR:
	dj = bK
	goto m
aX:
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aG = h3
	aH = h4
	goto aY
aZ:
	ab = 0
	h6 = m.G1
	if h6 == 2 {
		goto bT
	}
	N = aG
	ac = aH
	dk = ab
	dl = ab
	dm = ab
	dn = ab
bU:
	ii = m.G1
	if ii == 2 {
		goto bV
	}
	bP = ab
bW:
	ip = m.G1
	if ip == 0 {
		goto bX
	}
	bQ = dk
	dq = dm
	aI = dn
bY:
	dr = dl
	ad = dq
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = m.G1
	if iq == 0 {
		goto b0
	}
	aJ = dr
b1:
	it = m.G1
	if it == 0 {
		goto b2
	}
	aK = aJ
b3:
	iw = m.G1
	if iw == 0 {
		goto b4
	}
	aL = aK
b5:
	iy = m.G1
	ds = 0
	if base.B2i32(iy == ds)|base.B2i32(bP == ds) != 0 {
		goto b6
	}
b7:
	du = aL
b8:
	iB = m.G1
	if iB == 0 {
		goto b9
	}
	dw = du
ca:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(bP == 1) != 0 {
		goto cb
	}
cc:
	iE = m.G1
	if iE == 0 {
		goto cd
	}
	dy = ad
ce:
	aM = dy
cf:
	iG = m.G1
	if iG == 0 {
		goto cg
	}
f:
	iR = m.G1
	if iR == 1 {
		z = aA
		A = bO
		B = o
		C = Z
		D = aB
		E = aC
		F = aG
		G = aH
		H = 4
		goto a
	}
	goto a0
bT:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 24
	ia = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(L)))
	ic = *(*int32)(unsafe.Add(a, uint32(L)+4))
	id = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(L)+20))
	N = ib
	ac = ic
	dk = ih
	dl = id
	dm = ie
	dn = ig
	goto bU
n:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = dA
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bQ
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 24
	goto f
bV:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	bP = io
	goto bW
bX:
	do = N + 8
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp == ac {
		goto f
	}
	bQ = N + 20
	dq = dp
	aI = do
	goto bY
b0:
	ir = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	aJ = base.B2i32(is&2147418113 == 1431633921)
	goto b1
b2:
	if aJ != 0 {
		dw = aJ
		goto ca
	}
	iu = *(*int32)(unsafe.Add(a, uint32(N+16)))
	iv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aK = base.B2i32(iu&(iv^-1) == 0)
	goto b3
b4:
	if aK != 0 {
		du = aK
		goto b8
	}
	ix = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aL = ix
	goto b5
b6:
	dt = 0
	m.StepsLeft = b - 1
	iz = Fn7903(m, aL, dt)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		dz = aL
		dA = dt
		goto n
	}
	goto b7
b9:
	dv = ad + 28
	*(*int32)(unsafe.Add(a, uint32(aI))) = dv
	aM = dv
	goto cf
cb:
	m.StepsLeft = b - 1
	Fn8678(m)
	a = m.M
	b = m.StepsLeft
	dx = 1
	iD = m.G1
	if iD == dx {
		dz = dw
		dA = dx
		goto n
	}
	goto cc
cd:
	iF = *(*int32)(unsafe.Add(a, uint32(aI)))
	dy = iF
	goto ce
cg:
	iH = base.B2i32(ac != aM)
	if ac != aM {
		dr = iH
		ad = aM
		goto bZ
	}
	goto f
a2:
	*(*int32)(unsafe.Add(a, uint32(bR+12))) = aP
	iT = m.G0
	bU = iT - 16
	m.G0 = bU
	if P == 0 {
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, _consts[72]))
	if iU != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn9752(m, P)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = bU + 16
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dD = iZ + 20
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(dD))) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bX = dD
	y = i1
	goto a3
ch:
	dB = *(*int32)(unsafe.Add(a, _consts[68]))
	if dB == 0 {
		goto ci
	}
	ae = dB
cj:
	if ae == 0 {
		aQ = ae
		goto c
	}
	iW = *(*int32)(unsafe.Add(a, _consts[71]))
	if iW != 0 {
		aQ = ae
		goto c
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ae+328)))
	m.StepsLeft = b - 1
	Fn4431(m, iX, P)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	iY = Fn4342(m, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, iY, P)
	a = m.M
	b = m.StepsLeft
	goto g
ci:
	bV = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = bV
	bW = 0
	if bV == bW {
		aQ = bW
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	if dC == 0 {
		aQ = bW
		goto c
	}
	iV = *(*int32)(unsafe.Add(a, uint32(dC+12)))
	ae = iV
	goto cj
a4:
	if o != 0 {
		dF = bX
		goto bc
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	i4 = *(*int32)(unsafe.Add(a, uint32(y+20)))
	aR = base.B2i32(i3&(i4^-1) == 0)
	goto a5
a6:
	if aR != 0 {
		dE = aR
		goto ba
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aS = i6
	goto a7
a8:
	m.StepsLeft = b - 1
	i8 = Fn7903(m, aS, 0)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		z = aS
		A = aN
		B = o
		C = y
		D = aO
		E = aP
		F = bS
		G = bT
		H = 5
		goto a
	}
	goto a9
bb:
	m.G0 = e + 48
	dK = aO
	goto j
bd:
	jc = m.G1
	if jc == 2 {
		goto ck
	}
	bY = y
cl:
	jj = m.G1
	if jj == 2 {
		goto cm
	}
	dG = 0
cn:
	jq = m.G1
	if jq == 0 {
		goto co
	}
	bZ = bY
cp:
	js = m.G1
	dI = 0
	if base.B2i32(js == dI)|base.B2i32(dG == dI) != 0 {
		goto cq
	}
cr:
	ju = m.G1
	if ju == 0 {
		goto cs
	}
ct:
	jF = m.G1
	if jF == 1 {
		z = dF
		A = aN
		B = o
		C = y
		D = aO
		E = aP
		F = bS
		G = bT
		H = 6
		goto a
	}
	goto be
ck:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	bY = ji
	goto cl
cu:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = 0
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	dJ = 4
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + dJ
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = bZ
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + dJ
	goto ct
cm:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	dG = jp
	goto cn
co:
	dH = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	*(*int32)(unsafe.Add(a, uint32(dH+16))) = aN
	jr = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	bZ = jr
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn9548(m, bZ)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		goto cu
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	aW = V
	aX = r
	aY = J
	aZ = K
	goto d
Q:
	jT = *(*int32)(unsafe.Add(a, uint32(p+180)))
	aT = jT
	goto R
S:
	m.StepsLeft = b - 1
	jV = Fn2972(m, aT, R)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		a0 = p
		a1 = aT
		a2 = r
		a3 = af
		a4 = ag
		a5 = 2
		goto b
	}
	dO = jV
	goto T
U:
	dP = p + 160
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	jZ = jY & 127
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(jZ)
	j0 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	dQ = j0 + 16
	j1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = j1 | 2
	aU = *(*int32)(unsafe.Add(a, uint32(p+192)))
	dR = base.B2i32(aU == 0)
	if aU == 0 {
		aW = aU
		aX = dR
		aY = af
		aZ = ag
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(p+196)))
	b0 = j2
	aV = aU
	b1 = dR
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, b0)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		a0 = b0
		a1 = aV
		a2 = b1
		a3 = af
		a4 = ag
		a5 = 3
		goto b
	}
	goto X
Y:
	ki = *(*int64)(unsafe.Add(a, uint32(ah)))
	j6 = *(*int32)(unsafe.Add(a, _consts[72]))
	dS = j6 + 192
	kj = *(*int64)(unsafe.Add(a, uint32(dS)))
	bb = S
	cl = dS
	cm = aW
	bc = aX
	bd = aY
	ai = ai + 1
	aj = aZ
	dW = ki
	b2 = kj
	goto u
aa:
	m.G0 = l + 16
	m.StepsLeft = b
	return ai
}
func Fn8013(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e2, e3, e4, e5, e6, e, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, d, cJ, cK, cL, bd, be, bf, bg, bh, cM, bi int32
	var bj, bk, bl, fl, fm, fn, fo, fp, fq, fr, p, fs, ft, bm, bn, cN int32
	var ab, ax, c, ay, fu, bo, fv, bp, bq, fw, cO, fx, fy, fz, cP, cQ int32
	var cR, cS, f, fA, k, o, q, r, s, br, bs, bt, bu, bv, bw, fB int32
	var cT, bx, cU, fC, by, fD, ac, ad, t, Q, az, fE, fF, cV, cW, cX int32
	var fG, cY, cZ, fH, c0, fI, fJ, c1, fK, fL, bz, aA, bA, aB, fM, fN int32
	var fO, fP, fQ, fR, c2, fS, fT, g, c3, fU, fV, bB, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, c4, f4, c5, f5, bC, f6, c6, f7, f8, f9, ga, gb int32
	var gc, gd, c7, ge, gf, gg, c8, c9, gh, da, gi, gj, gk, gl, gm, db int32
	var gn, dc, gp, aC, bD, bE, gq, gr, gs, gt, gu, gv, dd, aD, ae, af int32
	var ag, aE, ah, gw, bF, gx, gy, gz, gA, gB, V, gC, gD, gE, gF, gG int32
	var gH, aF, aG, aH, aI, W, de, gI, gJ, gK, gL, gM, gN, gO, bG, gP int32
	var gQ, df, R, dg, gR, dh, bH, gS, di, gT, gU, bI, gV, bJ, gW, gX int32
	var dj, gY, dk, bK, gZ, dl, dm, g0, g1, g2, g3, g4, g5, X, g6, g7 int32
	var g8, dn, g9, ai, ha, hb, hc, hd, do, dp, bL, bM, bN, bO, aJ, bP int32
	var he, Y, dq, aK, dr, ds, bQ, hf, hg, hh, dt, hi, du, bR, hj, dv int32
	var hk, aL, aM, hl, hm, dw, dx, dy, dz, dA, dB, dC, bS, bT, bU, bV int32
	var l, bW, hn, ho, dD, dE, dF, bX, dG, dH, hp, dI, u, bY, dJ, n int32
	var v, hq, bZ, hr, b0, dK, hs, ht, b1, hu, dL, dM, dN, b2, Z, hv int32
	var dO, hw, hx, b3, hy, hz, b4, dP, hA, hB, hC, aj, dQ, aN, b5, hD int32
	var aO, hE, hF, hG, hH, hI, aP, hJ, hK, hL, hM, aQ, dR, dS, b6, hN int32
	var hO, hP, hQ, hR, hS, hT, b7, hU, hV, dT, hW, aR, ak, hX, dU, b8 int32
	var hY, hZ, aS, h0, b9, h1, h2, aT, h3, ca, h4, h5, dV, dW, h6, dX int32
	var dY, dZ, h7, h8, h9, ia, ib, ic, aU, id, ie, ig, d0, ih, d1, aV int32
	var aW, O, ii, d2, cb, al, ij, ik, cc, d3, cd, il, im, in, io, aX int32
	var ip, d4, ce, iq, ir, is, d5, d6, d7, it, cf, iu, d8, d9, am, ea int32
	var aY, iv, iw, eb, ec, ed, cg, ee, ef, ix, eg, eh, ei, P, aZ, ch int32
	var S, iy, iz, iA, ej, ek, iB, iC, ci, iD, el, em, en, cj, ck, iE int32
	var eo, iF, iG, cl, iH, iI, iJ, iK, iL, cm, cn, iM, a0, iN, iO, iP int32
	var iQ, iR, a1, iS, iT, iU, iV, a2, ep, eq, co, iW, iX, iY, iZ, i0 int32
	var i1, i2, cp, i3, i4, er, i5, a3, an, i6, es, cq, i7, i8, cr, i9 int32
	var cs, ja, jb, ct, jc, cu, jd, je, jf, et, eu, ev, jg, jh, ji, jj int32
	var jk, jl, a4, jm, jn, jo, jp, jq, jr, js, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, jt, ju, jv, jw, jx, jy, h, jz int32
	var jA, jB int32
	var ew, jC, jD, ex, cv, cw, cx, a5, ey, ao, ez, cy, eA, eB, eC, eD int64
	var cz, a6, eE, ap, eF, cA, eG, eH, eI, eJ, cB, eK, jE, eL, eM, jF int64
	var eN, cC, cD, a7, cE, jG, aq, cF, eO, eP, cG, eQ, T, U, eR, eS int64
	var eT, eU, eV, eW, eX, a8, a9, eY, jH, ba, bb, ar, K, jI, i, jJ int64
	var cH, bc, eZ, as, jK, aa, e0, e1, cI, at, au, av, aw, L, N int64
	_ = jd
	j = 0
	ew = 0
	e2 = m.G1
	if e2 == 2 {
		goto t
	}
	d = l0
	cJ = j
	cK = j
	cL = j
	bd = j
	be = j
	bf = j
	bg = j
	bh = j
	cM = j
	bi = j
	bj = j
	bk = j
	bl = j
	ex = ew
	cv = ew
u:
	fl = m.G1
	if fl == 2 {
		goto v
	}
	p = j
w:
	fs = m.G1
	if fs == 0 {
		goto x
	}
	ab = cJ
	ax = cK
	c = cL
	ay = cM
	cw = ex
y:
	fu = m.G1
	if fu == 0 {
		goto z
	}
	bp = ab
	bq = ax
	a7 = cw
	cE = cv
A:
	fw = m.G1
	cO = 0
	if base.B2i32(fw == cO)|base.B2i32(p == cO) != 0 {
		goto B
	}
	aq = cE
C:
	fy = m.G1
	if fy == 0 {
		goto D
	}
	cP = bp
	cQ = ay
	eP = a7
E:
	cR = cP
	cS = bq
	f = cQ
	cG = eP
	eQ = aq
F:
	fA = m.G1
	if fA == 0 {
		goto G
	}
	k = bg
	o = bi
	q = bj
	r = bk
	s = bl
H:
	br = cR
	bs = cS
	bt = bd
	bu = be
	bv = bf
	bw = bh
	T = cG
	U = eQ
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = m.G1
	if fB == 0 {
		goto I
	}
	ac = br
	ad = bs
	t = bt
	Q = bu
	az = bv
J:
	fE = m.G1
	if fE == 0 {
		goto g
	}
	aA = ac
	bA = ad
	aB = bw
K:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
	da = aA
M:
	gi = m.G1
	if gi == 0 {
		goto N
	}
	aC = da
	bD = bA
	bE = az
O:
	gq = m.G1
	if gq == 0 {
		goto P
	}
	aD = aC
	ae = bD
	af = t
	ag = Q
	aE = bE
	ah = aB
	a8 = T
	a9 = U
Q:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(p == 2) != 0 {
		goto R
	}
	ai = aD
S:
	ha = m.G1
	if ha == 0 {
		goto T
	}
	do = ai
	dp = aE
U:
	bL = do
	bM = ae
	bN = af
	bO = ag
	aJ = dp
	bP = ah
	ba = a8
	bb = a9
h:
	he = m.G1
	if he == 0 {
		goto V
	}
	dy = bL
	dz = bM
	dA = bN
	dB = bO
	dC = bP
W:
	bS = dy
	bT = dz
	bU = dA
	bV = dB
	l = aJ
	bW = dC
	ar = ba
	K = bb
i:
	hn = m.G1
	if hn == 0 {
		goto X
	}
	u = bS
	bY = bT
	dJ = bU
	n = bV
	v = bW
Y:
	hq = m.G1
	if hq == 0 {
		goto Z
	}
	b2 = bY
	Z = dJ
aa:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(p == 3) != 0 {
		goto ab
	}
	b3 = b2
ac:
	hy = m.G1
	if hy == 0 {
		goto ad
	}
	aN = u
	b5 = b3
ae:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(p == 4) != 0 {
		goto af
	}
	d1 = aN
ag:
	aV = d1
	aW = b5
	O = Z
c:
	ii = m.G1
	if ii == 0 {
		goto ah
	}
	cb = aV
	al = aW
	i = ar
ai:
	ij = m.G1
	if ij == 0 {
		goto aj
	}
	cd = cb
ak:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(p == 5) != 0 {
		goto al
	}
	cH = K
am:
	in = m.G1
	if in == 0 {
		goto an
	}
	aX = cd
	as = cH
ao:
	ip = m.G1
	if ip == 0 {
		goto ap
	}
	ce = aX
aq:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(p == 6) != 0 {
		goto ar
	}
	aa = as
as:
	is = m.G1
	if is != 0 {
		goto at
	}
	d5 = base.B2i32(uint64(i) < uint64(aa))
	if uint64(i) < uint64(aa) {
		aY = d5
		av = i
		aw = aa
		goto d
	}
	d6 = d5
	e0 = i - aa
au:
	d7 = d6
	e1 = aa
	cI = e0
av:
	it = m.G1
	if it == 0 {
		goto aw
	}
ax:
	cf = d7
	at = cI
	au = e1
j:
	iu = m.G1
	if iu == 0 {
		goto ay
	}
	aY = cf
	av = at
	aw = au
d:
	iv = m.G1
	if iv == 0 {
		goto az
	}
	ei = d
	P = aY
	aZ = al
	ch = O
	S = k
aA:
	iy = m.G1
	if iy == 0 {
		goto aB
	}
	cj = ei
	ck = aZ
aC:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(p == 7) != 0 {
		goto aD
	}
	cl = cj
aE:
	iH = m.G1
	if iH == 0 {
		goto aF
	}
	cn = P
aG:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(p == 8) != 0 {
		goto aH
	}
b:
	jq = m.G1
	if jq == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 72
	e6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jC = *(*int64)(unsafe.Add(a, uint32(e)+20))
	jD = *(*int64)(unsafe.Add(a, uint32(e)+28))
	fb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ff = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fg = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fh = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fi = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fj = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = e7
	cJ = fk
	cK = e8
	cL = e9
	bd = fa
	be = fb
	bf = fc
	bg = fd
	bh = fe
	cM = ff
	bi = fg
	bj = fh
	bk = fi
	bl = fj
	ex = jC
	cv = jD
	goto u
a:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = J
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = I
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 72
	m.StepsLeft = b
	return 0
v:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	p = fr
	goto w
x:
	ft = m.G0
	bm = ft - 80
	m.G0 = bm
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = bn
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	ab = cN
	ax = base.B2i32(cN == bn)
	c = bm
	ay = bn
	cw = 0
	goto y
z:
	if ax != 0 {
		cR = ab
		cS = ax
		f = ay
		cG = cw
		eQ = cv
		goto F
	}
	cx = *(*int64)(unsafe.Add(a, uint32(ab)))
	a5 = 0
	ey = 1000000000
	ao = 32
	ez = int64(uint64(cx) >> (uint(ao) % 64))
	cy = 4294967295
	eA = cx & cy
	eB = ey * eA
	eC = int64(uint64(eB)>>(uint(ao)%64)) + ey*ez
	eD = eA*a5 + eC&cy
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cx*a5 + a5 + a5*ez + int64(uint64(eC)>>(uint(ao)%64)) + int64(uint64(eD)>>(uint(ao)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = eB&cy | eD<<(uint(ao)%64)
	bo = c + 16
	cz = *(*int64)(unsafe.Add(a, uint32(ab+8)))
	a6 = 0
	eE = 1000
	ap = 32
	eF = int64(uint64(cz) >> (uint(ap) % 64))
	cA = 4294967295
	eG = cz & cA
	eH = eE * eG
	eI = int64(uint64(eH)>>(uint(ap)%64)) + eE*eF
	eJ = eG*a6 + eI&cA
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = cz*a6 + a6 + a6*eF + int64(uint64(eI)>>(uint(ap)%64)) + int64(uint64(eJ)>>(uint(ap)%64))
	*(*int64)(unsafe.Add(a, uint32(bo))) = eH&cA | eJ<<(uint(ap)%64)
	cB = -1
	eK = *(*int64)(unsafe.Add(a, uint32(c)))
	jE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	eL = eK + jE
	if uint64(eL) < uint64(eK) {
		goto aJ
	}
	eM = eL
aK:
	jF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if jF != 0 {
		goto aL
	}
	eN = eM
aM:
	cC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fv = base.B2i32(cC != 0)
	if cC != 0 {
		goto aN
	}
	cD = eN
aO:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cD
	bp = fv
	bq = bo
	a7 = cD
	cE = cC
	goto A
aJ:
	eM = cB
	goto aK
aL:
	eN = cB
	goto aM
aN:
	cD = cB
	goto aO
B:
	m.StepsLeft = b - 1
	jG = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		w = d
		x = bp
		y = bq
		z = bd
		A = be
		B = bf
		C = bg
		D = bh
		E = ay
		F = bi
		G = bj
		H = bk
		I = bl
		L = a7
		N = cE
		J = 0
		goto a
	}
	aq = jG
	goto C
D:
	cF = a7 + aq
	fz = base.B2i32(uint64(cF) < uint64(aq))
	if uint64(cF) < uint64(aq) {
		goto aP
	}
	eO = cF
aQ:
	cP = fz
	cQ = c - -64
	eP = eO
	goto E
aP:
	eO = -1
	goto aQ
G:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cG
	k = d + 4
	o = d + 8
	q = d + 8220
	r = d + 4120
	s = d + 20
	goto H
I:
	cT = -1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cT
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	cU = bx + 160
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fC & 3
	by = *(*int32)(unsafe.Add(a, uint32(bx+24)))
	fD = *(*int32)(unsafe.Add(a, uint32(by+20)))
	ac = fD ^ cT
	ad = by + 16
	t = bx
	Q = cU
	az = by + 84
	goto J
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ad)))
	cV = 0
	cW = base.B2i32(fF&ac == cV)
	if cW == cV {
		goto aR
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cX == 0 {
		goto aS
	}
	cZ = cX
aT:
	*(*int32)(unsafe.Add(a, uint32(t+196))) = t
	*(*int32)(unsafe.Add(a, uint32(t+192))) = 0
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	c0 = 1
	fI = fH&252 | c0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(fI)
	*(*int32)(unsafe.Add(a, uint32(t+168))) = c + 52
	fJ = *(*int32)(unsafe.Add(a, uint32(t+12)))
	c1 = fJ + 172
	fK = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = fK + c0
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(fL+24)))
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[88]))) = 0
	aA = bz + 112
	bA = bz + 24708
	aB = cZ
	goto K
aR:
	bS = ac
	bT = ad
	bU = t
	bV = Q
	l = 27
	bW = cW
	ar = T
	K = U
	goto i
aS:
	fG = *(*int32)(unsafe.Add(a, uint32(ad)))
	cY = fG & ac
	if cY != 0 {
		goto g
	}
	cZ = cY
	goto aT
L:
	fN = m.G1
	if fN == 2 {
		goto aU
	}
	g = aA
	c3 = 0
aV:
	fU = m.G0
	fV = m.G1
	if fV != 0 {
		goto aW
	}
	bB = fU
aX:
	fW = m.G1
	fX = m.G1
	if fX == 2 {
		goto aY
	}
	c4 = 0
aZ:
	if base.B2i32(fW == 0)|base.B2i32(c4 == 0) != 0 {
		goto a0
	}
	c6 = g
a1:
	f7 = m.G1
	if f7 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c9 = 1
	gh = m.G1
	if gh == c9 {
		w = d
		x = aA
		y = bA
		z = t
		A = Q
		B = az
		C = k
		D = aB
		E = f
		F = o
		G = q
		H = r
		I = s
		L = T
		N = U
		J = c9
		goto a
	}
	da = c8
	goto M
a3:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = g
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bB
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	c8 = 0
	goto k
aU:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(c2)))
	fT = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	g = fS
	c3 = fT
	goto aV
aW:
	bB = c3
	goto aX
aY:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	c4 = f3
	goto aZ
a0:
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	switch f4 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	case 3:
		goto a6
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f6 = m.G1
	if f6 == 1 {
		goto a3
	}
	c6 = bC
	goto a1
a4:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))) = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = g
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 24584
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 8
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[84]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[85])) = g
	m.StepsLeft = b - 1
	Fn9765(m, g)
	a = m.M
	b = m.StepsLeft
	bC = -1
	goto e
a6:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = 2
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	bC = f5
	goto e
a5:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = 2
	c5 = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = c5
	bC = c5
	goto e
a2:
	m.G0 = bB
	c8 = c6
	goto k
N:
	gj = *(*int32)(unsafe.Add(a, uint32(k)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+24)))
	gl = m.G0
	*(*int32)(unsafe.Add(a, uint32(gk+104))) = gl - 4
	gm = *(*int32)(unsafe.Add(a, uint32(k)))
	db = *(*int32)(unsafe.Add(a, uint32(gm+24)))
	gn = *(*int32)(unsafe.Add(a, uint32(db+20)))
	dc = gn ^ -1
	gp = *(*int32)(unsafe.Add(a, uint32(db+16)))
	aC = dc & gp & 10
	bD = dc
	bE = 27
	goto O
P:
	if aC != 0 {
		bL = aC
		bM = bD
		bN = t
		bO = Q
		aJ = bE
		bP = aB
		ba = T
		bb = U
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d+16)))
	gs = *(*int32)(unsafe.Add(a, uint32(d+12)))
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto a7
	}
	eW = T
	eX = U
	dd = 0
a8:
	aD = dd
	ae = gr
	af = gs
	ag = gt
	aE = 0
	ah = gu
	a8 = eW
	a9 = eX
	goto Q
a7:
	eR = *(*int64)(unsafe.Add(a, uint32(f)))
	eS = 1000000000
	eT = base.I64_div_u_s(eR, eS)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eT
	eU = eT * eS
	gv = base.I32_div_u_s(base.I32_wrap_i64(eR-eU), int32(1000))
	eV = base.I64_extend_i32_u(gv)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eV
	eW = eV
	eX = eU
	dd = c + 32
	goto a8
R:
	bF = 0
	gx = m.G1
	if gx == 2 {
		goto a9
	}
	aF = ah
	aG = ag
	aH = af
	aI = ae
	W = aD
	de = bF
ba:
	gI = m.G1
	if gI == 2 {
		goto bb
	}
	bG = bF
bc:
	gP = m.G1
	if gP == 0 {
		goto bd
	}
	R = de
	dg = bF
be:
	gR = m.G1
	if gR == 0 {
		goto bf
	}
	bH = W
bg:
	gS = m.G1
	di = 0
	if base.B2i32(gS == di)|base.B2i32(bG == di) != 0 {
		goto bh
	}
	bI = bH
bi:
	gV = m.G1
	if gV == 0 {
		bK = bI
		goto l
	}
	bJ = bI
bj:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(bG == 1) != 0 {
		goto bk
	}
	dk = bJ
bl:
	bK = dk
l:
	gZ = m.G1
	if gZ == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g9 = m.G1
	if g9 == 1 {
		w = d
		x = aD
		y = ae
		z = af
		A = ag
		B = aE
		C = k
		D = ah
		E = f
		F = o
		G = q
		H = r
		I = s
		L = a8
		N = a9
		J = 2
		goto a
	}
	ai = dn
	goto S
a9:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 24
	gB = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(V)))
	gD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(V)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(V)+20))
	aF = gC
	aG = gD
	aH = gE
	aI = gF
	W = gG
	de = gH
	goto ba
n:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = dm
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aF
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = R
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 24
	dn = 0
	goto m
bb:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	bG = gO
	goto bc
bd:
	gQ = m.G0
	df = gQ - 16
	m.G0 = df
	R = df
	dg = base.B2i32(W == 0)
	goto be
bf:
	if dg != 0 {
		bJ = W
		goto bj
	}
	eY = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if !(1000000 <= uint64(eY)) {
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = 0
		jH = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(R))) = jH
		dh = base.I32_wrap_i64(eY) * 1000
		*(*int32)(unsafe.Add(a, uint32(R)+8)) = dh
		bH = dh
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 28
	bK = -1
	goto l
bh:
	m.StepsLeft = b - 1
	gT = Fn9577(m, aF, aG, aH, aI, R)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		dl = bH
		dm = 0
		goto n
	}
	bI = gT
	goto bi
bk:
	m.StepsLeft = b - 1
	gX = Fn9577(m, aF, aG, aH, aI, 0)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gY = m.G1
	if gY == dj {
		dl = bJ
		dm = dj
		goto n
	}
	dk = gX
	goto bl
bm:
	m.G0 = R + 16
	dn = bK
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ai
	hb = base.B2i32(0 <= ai)
	if 0 <= ai {
		bL = hb
		bM = ae
		bN = af
		bO = ag
		aJ = aE
		bP = ah
		ba = a8
		bb = a9
		goto h
	}
	hc = 18893940
	hd = *(*int32)(unsafe.Add(a, _consts[89]))
	do = hc
	dp = hd
	goto U
V:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(Y+192))) = 0
	dq = Y + 24
	aK = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = Y + 12
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bQ = ds + 228
	hf = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if aK != hf {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aK
	hg = *(*int32)(unsafe.Add(a, uint32(ds+244)))
	if hg != 0 {
		goto bp
	}
	bR = bQ
bq:
	*(*int32)(unsafe.Add(a, uint32(Y+168))) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(dr)))
	dv = hj + 172
	hk = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = hk - 1
	aL = Y + 160
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	hl = base.B2i32(aM&3 != 1)
	if aM&3 != 1 {
		bS = aL
		bT = aM
		bU = hl
		bV = bR
		l = aJ
		bW = aK
		ar = ba
		K = bb
		goto i
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	dw = hm & 3
	dx = dw | aM&252
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(dx)
	dy = aL
	dz = dx
	dA = dw
	dB = bR
	dC = aK
	goto W
bn:
	*(*int32)(unsafe.Add(a, uint32(Y+164))) = 0
	goto bo
bp:
	hh = *(*int32)(unsafe.Add(a, uint32(dq)))
	dt = hh + 16
	hi = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = hi | 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	bR = du
	goto bq
X:
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	dD = *(*int32)(unsafe.Add(a, uint32(ho+24)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+28)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+180)))
	bX = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = 0
	dH = base.B2i32(bX&8192 == dG)
	if dH == dG {
		goto br
	}
	hp = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	dI = hp
bs:
	u = dD
	bY = dI
	dJ = bX
	n = dE
	v = dH
	goto Y
br:
	dI = int32(uint32(bX)>>15) & 127
	goto bs
Z:
	if bY == 0 {
		goto bt
	}
	dK = n + 160
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	ht = hs & 127
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(ht)
	b1 = u + 16
	hu = *(*int32)(unsafe.Add(a, uint32(b1)))
	dL = hu | 2
	*(*int32)(unsafe.Add(a, uint32(b1))) = dL
	dM = b1
	dN = dL
bu:
	b2 = dM
	Z = dN
	goto aa
bt:
	bZ = *(*int32)(unsafe.Add(a, uint32(u+16)))
	hr = *(*int32)(unsafe.Add(a, uint32(u+20)))
	b0 = bZ & (hr ^ -1)
	if b0 != 0 {
		dM = b0
		dN = bZ
		goto bu
	}
	aV = u
	aW = b0
	O = bZ
	goto c
ab:
	dO = 1
	m.StepsLeft = b - 1
	hw = Fn7903(m, n, dO)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == dO {
		w = d
		x = u
		y = b2
		z = Z
		A = n
		B = l
		C = k
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = ar
		N = K
		J = 3
		goto a
	}
	b3 = hw
	goto ac
ad:
	if b3 == 0 {
		goto bv
	}
bw:
	hB = *(*int32)(unsafe.Add(a, uint32(n+248)))
	if hB != 0 {
		goto bx
	}
	hC = *(*int32)(unsafe.Add(a, uint32(n+244)))
	aj = hC
by:
	dQ = base.B2i32(aj == 2)
	if aj == 2 {
		aV = aj
		aW = dQ
		O = Z
		goto c
	}
	aN = aj
	b5 = dQ
	goto ae
bv:
	hz = *(*int32)(unsafe.Add(a, uint32(u+20)))
	b4 = hz ^ -1
	dP = *(*int32)(unsafe.Add(a, uint32(u+16)))
	hA = base.B2i32(b4&dP&10 == 0)
	if b4&dP&10 == 0 {
		aV = hA
		aW = b4
		O = Z
		goto c
	}
	goto bw
bx:
	aj = 2
	goto by
af:
	aO = 0
	hE = m.G1
	if hE == 2 {
		goto bz
	}
	aQ = aN
	dR = aO
	dS = aO
	b6 = aO
bA:
	hN = m.G1
	if hN == 2 {
		goto bB
	}
	b7 = aO
bC:
	hU = m.G1
	if hU == 0 {
		goto bD
	}
	aR = dR
	ak = dS
bE:
	hX = m.G1
	dU = 0
	if base.B2i32(hX == dU)|base.B2i32(b7 == dU) != 0 {
		goto bF
	}
	aS = aR
bG:
	h0 = m.G1
	if h0 != 0 {
		goto bH
	}
	b9 = base.B2i32(aS != 10)
bI:
	h1 = m.G1
	if h1 == 0 {
		goto bJ
	}
	aT = aS
bK:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(b7 == 1) != 0 {
		goto bL
	}
	dV = aT
bM:
	dW = dV
bN:
	h6 = m.G1
	if h6 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ih = m.G1
	if ih == 1 {
		w = d
		x = aN
		y = b5
		z = Z
		A = n
		B = l
		C = k
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = ar
		N = K
		J = 4
		goto a
	}
	d1 = d0
	goto ag
bz:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 16
	hI = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	hK = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = hJ
	dR = hM
	dS = hK
	b6 = hL
	goto bA
p:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = dZ
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dY
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 16
	d0 = 0
	goto o
bB:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	b7 = hT
	goto bC
bD:
	hV = m.G0
	dT = hV - 16
	m.G0 = dT
	hW = *(*int32)(unsafe.Add(a, _consts[90]))
	aR = hW
	ak = dT
	goto bE
bF:
	b8 = 0
	m.StepsLeft = b - 1
	hY = Fn8653(m, aQ, aR, b8, b8)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		dX = aR
		dY = b6
		dZ = b8
		goto p
	}
	aS = hY
	goto bG
bH:
	b9 = b6
	goto bI
bJ:
	if b9 != 0 {
		dW = aS
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	h2 = *(*int32)(unsafe.Add(a, _consts[91]))
	aT = h2
	goto bK
bL:
	ca = 1
	m.StepsLeft = b - 1
	h4 = Fn8516(m, aQ, aT, ca, ak)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == ca {
		dX = aT
		dY = b9
		dZ = ca
		goto p
	}
	dV = h4
	goto bM
bO:
	m.G0 = ak + 16
	d0 = dW
	goto o
ah:
	jI = *(*int64)(unsafe.Add(a, uint32(c)+56))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cb = d2
	al = base.B2i32(0 <= d2)
	i = jI
	goto ai
aj:
	if al != 0 {
		aX = cb
		as = K
		goto ao
	}
	ik = base.B2i32(l != 27)
	if l != 27 {
		aY = ik
		av = i
		aw = K
		goto d
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cc
	d3 = base.B2i32(f == cc)
	if f == cc {
		cf = d3
		at = i
		au = K
		goto j
	}
	cd = d3
	goto ak
al:
	m.StepsLeft = b - 1
	jJ = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		w = d
		x = cd
		y = al
		z = O
		A = n
		B = l
		C = k
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = i
		N = K
		J = 5
		goto a
	}
	cH = jJ
	goto am
an:
	bc = i - cH
	io = base.B2i32(uint64(i) < uint64(bc))
	if uint64(i) < uint64(bc) {
		goto bP
	}
	eZ = bc
bQ:
	d7 = io
	e1 = bc
	cI = eZ
	goto av
bP:
	eZ = 0
	goto bQ
ap:
	if aX != 0 {
		aY = aX
		av = i
		aw = as
		goto d
	}
	d4 = base.B2i32(f == 0)
	if f == 0 {
		cf = d4
		at = i
		au = as
		goto j
	}
	ce = d4
	goto aq
ar:
	m.StepsLeft = b - 1
	jK = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		w = d
		x = ce
		y = al
		z = O
		A = n
		B = l
		C = k
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = i
		N = as
		J = 6
		goto a
	}
	aa = jK
	goto as
at:
	d6 = ce
	e0 = i
	goto au
aw:
	*(*int64)(unsafe.Add(a, uint32(f))) = cI
	goto ax
ay:
	d8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d8 != 0 {
		goto bR
	}
bS:
	d9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if d9 != 0 {
		goto bT
	}
bU:
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ea = base.B2i32(am == 0)
	if am == 0 {
		br = am
		bs = ea
		bt = O
		bu = n
		bv = l
		bw = v
		T = at
		U = au
		goto f
	}
	base.MemoryCopy(m, am, q, int32(4100))
	br = am
	bs = ea
	bt = O
	bu = n
	bv = l
	bw = v
	T = at
	U = au
	goto f
bR:
	base.MemoryCopy(m, d8, s, int32(4100))
	goto bS
bT:
	base.MemoryCopy(m, d9, r, int32(4100))
	goto bU
az:
	iw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(iw+24)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+28)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+180)))
	cg = *(*int32)(unsafe.Add(a, uint32(ed)))
	if cg&8192 != 0 {
		goto bV
	}
	ef = ed + 12
	ix = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = ef
	eh = ix
bW:
	ei = eg
	P = eb
	aZ = eh
	ch = cg
	S = ec
	goto aA
bV:
	ee = int32(uint32(cg) >> 15)
	eg = ee
	eh = ee & 127
	goto bW
aB:
	if aZ == 0 {
		goto bX
	}
	ek = S + 160
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	iC = iB & 127
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(iC)
	ci = P + 16
	iD = *(*int32)(unsafe.Add(a, uint32(ci)))
	el = iD | 2
	*(*int32)(unsafe.Add(a, uint32(ci))) = el
	em = el
	en = ci
bY:
	cj = em
	ck = en
	goto aC
bX:
	iz = *(*int32)(unsafe.Add(a, uint32(P+16)))
	iA = *(*int32)(unsafe.Add(a, uint32(P+20)))
	ej = iz & (iA ^ -1)
	if ej != 0 {
		em = ej
		en = aZ
		goto bY
	}
	goto b
aD:
	eo = 1
	m.StepsLeft = b - 1
	iF = Fn7903(m, S, eo)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == eo {
		w = cj
		x = P
		y = ck
		z = ch
		A = n
		B = l
		C = S
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = av
		N = aw
		J = 7
		goto a
	}
	cl = iF
	goto aE
aF:
	if cl == 0 {
		goto bZ
	}
b0:
	iK = *(*int32)(unsafe.Add(a, uint32(S+248)))
	if iK != 0 {
		goto b1
	}
	iL = *(*int32)(unsafe.Add(a, uint32(S+244)))
	cm = iL
b2:
	if cm == 2 {
		goto b
	}
	cn = cm
	goto aG
bZ:
	iI = *(*int32)(unsafe.Add(a, uint32(P+16)))
	iJ = *(*int32)(unsafe.Add(a, uint32(P+20)))
	if iI&(iJ^-1)&10 == 0 {
		goto b
	}
	goto b0
b1:
	cm = 2
	goto b2
aH:
	a0 = 0
	iN = m.G1
	if iN == 2 {
		goto b3
	}
	a2 = cn
	ep = a0
	eq = a0
	co = a0
b4:
	iW = m.G1
	if iW == 2 {
		goto b5
	}
	cp = a0
b6:
	i3 = m.G1
	if i3 == 0 {
		goto b7
	}
	a3 = ep
	an = eq
b8:
	i6 = m.G1
	es = 0
	if base.B2i32(i6 == es)|base.B2i32(cp == es) != 0 {
		goto b9
	}
	cr = a3
ca:
	i9 = m.G1
	if i9 != 0 {
		goto cb
	}
	cs = base.B2i32(cr != 10)
cc:
	ja = m.G1
	if ja == 0 {
		goto cd
	}
	ct = cr
ce:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(cp == 1) != 0 {
		goto cf
	}
q:
	jf = m.G1
	if jf == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jp = m.G1
	if jp == 1 {
		w = cl
		x = cn
		y = ck
		z = ch
		A = n
		B = l
		C = S
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = av
		N = aw
		J = 8
		goto a
	}
	goto b
b3:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 16
	iR = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(a1)))
	iT = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = iS
	ep = iV
	eq = iT
	co = iU
	goto b4
s:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = ev
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = eu
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 16
	goto r
b5:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	cp = i2
	goto b6
b7:
	i4 = m.G0
	er = i4 - 16
	m.G0 = er
	i5 = *(*int32)(unsafe.Add(a, _consts[90]))
	a3 = i5
	an = er
	goto b8
b9:
	cq = 0
	m.StepsLeft = b - 1
	i7 = Fn8653(m, a2, a3, cq, cq)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		et = a3
		eu = co
		ev = cq
		goto s
	}
	cr = i7
	goto ca
cb:
	cs = co
	goto cc
cd:
	if cs != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	jb = *(*int32)(unsafe.Add(a, _consts[91]))
	ct = jb
	goto ce
cf:
	cu = 1
	m.StepsLeft = b - 1
	jd = Fn8516(m, a2, ct, cu, an)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == cu {
		et = ct
		eu = cs
		ev = cu
		goto s
	}
	goto q
cg:
	m.G0 = an + 16
	goto r
aI:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jr < 0 {
		goto ch
	}
ci:
	js = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.G0 = c + 80
	m.StepsLeft = b
	return js
ch:
	*(*int32)(unsafe.Add(a, _consts[89])) = l
	goto ci
}
func Fn8229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var e, q, h, ab, ac, ad, ae, L, N, aS, aT, aU, aV, aW, aX, aY int32
	var k, aZ, af, ag, ah, a0, i, l, n, r, a1, ai, a2, s, o, t int32
	var a3, aj, a4, a5, O, a6, P, u, p, v, a7, a8, ak, a9, g, ba int32
	var bb, al, w, Q, bc, am, an, R, bd, S, ao, x, y, T, U, be int32
	var bf, bg, V, bh, ap, j, aq, z, bi, bj, ar, W, as, bk, bl, bm int32
	var at, au, X, av, aw, bn, ax, bo, bp, bq, br, bs, ay, bt, bu, Y int32
	var az, bv, bw, bx, by, bz, bA, bB, aA, bC, bD, A, bE, Z, aa, bF int32
	var aB, bG, bH, bI, bJ, bK, bL, bM, bN, aC, bO, bP, bQ, bR, bS, B int32
	var C, D, E, F, G, H, bT, bU, bV, bW, bX, bY, d, bZ, b0, b1 int32
	var b2, I, aD, J, K int64
	f = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	e = l0
	q = l1
	h = l2
	ab = f
	ac = f
	ad = f
	ae = f
	L = f
	N = f
	I = 0
d:
	aS = m.G1
	if aS == 2 {
		goto e
	}
	k = f
f:
	aZ = m.G1
	if aZ == 0 {
		goto g
	}
	i = ab
	l = ac
	n = ad
	r = ae
h:
	a1 = m.G1
	if a1 == 0 {
		goto i
	}
	s = r
	o = L
	t = N
j:
	a3 = m.G1
	aj = 0
	if base.B2i32(a3 == aj)|base.B2i32(k == aj) != 0 {
		goto k
	}
	O = i
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
n:
	P = O
	u = s
	p = o
	v = t
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	g = n
q:
	ba = m.G1
	if ba == 0 {
		goto r
	}
	w = P
	Q = l
	J = I
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	x = w
	y = Q
	T = u
	U = p
u:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	V = T
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	au = x
	X = y
	av = V
	aw = U
y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	m.StepsLeft = b
	return
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 44
	aI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aJ
	q = aR
	h = aK
	ab = aL
	ac = aM
	ad = aN
	ae = aO
	L = aP
	N = aQ
	I = b2
	goto d
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = H
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = K
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 44
	m.StepsLeft = b
	return
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	k = aY
	goto f
g:
	af = e + 60
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = e + 56
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = ag
	l = af
	n = ah
	r = base.B2i32(ag != a0)
	goto h
i:
	if r != 0 {
		P = i
		u = r
		p = L
		v = N
		goto o
	}
	ai = e + 48
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	s = ai
	o = i << 1
	t = a2
	goto j
k:
	m.StepsLeft = b - 1
	a4 = Fn4504(m, t, o, 24, i)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		B = i
		C = l
		D = n
		E = s
		F = o
		G = t
		K = I
		H = 0
		goto a
	}
	O = a4
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	goto n
p:
	m.StepsLeft = b - 1
	a8 = Fn4485(m, 4096)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a9 = m.G1
	if a9 == ak {
		B = P
		C = l
		D = n
		E = u
		F = p
		G = v
		K = I
		H = ak
		goto a
	}
	g = a8
	goto q
r:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	al = bb - h
	aD = base.I64_extend_i32_u(al) * 24
	w = base.I32_wrap_i64(int64(uint64(aD) >> 32))
	Q = al
	J = aD
	goto s
t:
	if w != 0 {
		au = w
		X = Q
		av = u
		aw = p
		goto y
	}
	am = h * 24
	an = e + 48
	R = base.I32_wrap_i64(J)
	if R != 0 {
		goto C
	}
	ao = p
D:
	x = an
	y = am
	T = R
	U = ao
	goto u
C:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	S = bd + am
	base.MemoryCopy(m, S+24, S, R)
	ao = S
	goto D
v:
	m.StepsLeft = b - 1
	bf = Fn8237(m, q)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		B = x
		C = y
		D = g
		E = T
		F = U
		G = v
		K = J
		H = 2
		goto a
	}
	V = bf
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	j = ap + y
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	aq = e + 60
	z = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(j+16))) = g + 4096
	*(*int32)(unsafe.Add(a, uint32(j+4))) = g
	*(*int32)(unsafe.Add(a, uint32(j+20))) = 3
	*(*int32)(unsafe.Add(a, uint32(j+12))) = g
	*(*int32)(unsafe.Add(a, uint32(j+8))) = g
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if bj == 0 {
		goto b
	}
	if z < h {
		goto b
	}
	ar = z
	W = ap + z*24
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if bm == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e+68))) = as
b:
	m.StepsLeft = b
	return
F:
	at = ar - 1
	if h <= at {
		ar = at
		W = W - 24
		goto E
	}
	goto b
z:
	ax = 0
	bo = m.G1
	if bo == 2 {
		goto G
	}
	Y = 24
	az = ax
H:
	bv = m.G1
	if bv == 2 {
		goto I
	}
	aA = ax
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	Z = Y
	aa = az
L:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(aA == aB) != 0 {
		goto M
	}
N:
	bH = m.G1
	if bH == 0 {
		goto O
	}
P:
	bR = m.G1
	if bR == 1 {
		B = au
		C = X
		D = g
		E = av
		F = aw
		G = v
		K = J
		H = 3
		goto a
	}
	goto A
G:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	bu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Y = bt
	az = bu
	goto H
Q:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = Z
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aa
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 8
	goto P
I:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aA = bB
	goto J
K:
	bD = m.G0
	A = bD - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = X
	bE = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = bE
	aa = A
	goto L
M:
	m.StepsLeft = b - 1
	Fn3887(m, Z, 16956367, aa)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Q
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cq, cr, cs, ct, cu, n, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, b, e, K, f, bc, bd, be, L, bf, N, cF, cG, cH, cI, cJ int32
	var cK, cL, q, cM, bg, av, bh, cN, cO, bi, aw, bj, cP, bk, O, E int32
	var X, ax, cQ, F, cR, bl, cS, bm, cT, cU, cV, cW, cX, G, cY, cZ int32
	var c0, c1, c2, c3, c4, Y, h, r, bn, bo, bp, bq, c5, c6, c7, c8 int32
	var c9, da, db, Z, dc, br, ay, dd, az, bs, de, bt, df, bu, bv, bw int32
	var bx, aa, ab, aA, aB, aC, aD, dg, by, aE, dh, di, dj, dk, dl, P int32
	var dm, dn, do, dp, dq, dr, aF, ac, ad, ae, bz, bA, ds, dt, du, dv int32
	var dw, dx, dy, aG, dz, dA, aH, H, aI, dB, bB, dC, dD, bC, dE, bD int32
	var bE, aJ, af, aK, dF, aL, dG, dH, T, dI, bF, bG, bH, bI, dJ, dK int32
	var dL, dM, dN, dO, Q, dP, dQ, dR, bJ, dS, t, dT, bK, dU, dV, aM int32
	var dW, dX, dY, dZ, ag, bL, d0, aN, aO, aP, d1, d2, d3, d4, d5, d6 int32
	var I, d7, d8, d9, ea, eb, bM, ec, ed, bN, bO, g, ee, bP, ef, eg int32
	var ah, aQ, eh, aR, ei, ej, ek, el, em, aS, en, eo, ep, l, bQ, bR int32
	var eq, er, es, et, eu, ev, ew, bS, ex, ey, bT, aT, R, ez, eA, aU int32
	var eB, aV, bU, eC, eD, aW, bV, bW, eE, eF, aX, bX, eG, eH, bY, ai int32
	var bZ, aY, eI, b0, eJ, eK, aZ, eL, U, eM, b1, a0, eN, eO, eP, eQ int32
	var eR, eS, eT, a1, eU, eV, eW, b2, b3, eX, b4, aj, b5, b6, eY, V int32
	var eZ, e0, e1, b7, e2, ak, e3, a2, a3, e4, e5, a4, e6, al, b8, e7 int32
	var b9, am, ca, e8, cb, u, v, cc, e9, cd, ce, cf, cg, fa, ch, ci int32
	var cj, fb, S, an, ao, j, fc, ck, a5, fd, fe, ff, d, fg, a6, cl int32
	var cm, W, ap, fh, aq, fi, fj, fk, o, fl, ar, fm, a7, a8, fn, fo int32
	var a9, fp, cn, as, ba, J, fq, bb, fr, fs, ft, fu, at, co, fv, k int32
	var fw, au, cp, fx, s, fy, w, x, y, z, A, B, C, D, fz, fA int32
	var fB, fC, fD, fE, p, fF, fG, fH int32
	var fI, fJ, fK int64
	i = 0
	cq = m.G1
	if cq == 2 {
		goto C
	}
	b = l0
	e = l1
	K = l2
	f = l3
	bc = i
	bd = i
	be = i
	L = i
	bf = i
	N = i
D:
	cF = m.G1
	if cF == 2 {
		goto E
	}
	q = i
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	O = bc
	E = bd
	X = be
	ax = bf
H:
	cQ = m.G1
	if cQ == 0 {
		goto I
	}
	F = X
J:
	cR = m.G1
	if F != 0 {
		goto K
	}
	bl = 1
L:
	if bl != 0 {
		goto M
	}
	g = O
N:
	ee = m.G1
	if ee == 0 {
		goto O
	}
	ah = K
	aQ = E
P:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(q == 1) != 0 {
		goto Q
	}
	b4 = ah
R:
	aj = b4
	b5 = aQ
S:
	if g != 0 {
		goto T
	}
	b6 = 0
U:
	eY = m.G1
	if eY != 0 {
		goto V
	}
	V = b6
W:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(q == 2) != 0 {
		goto X
	}
	b7 = aj
Y:
	e2 = m.G1
	if e2 != 0 {
		goto Z
	}
	ak = base.B2i32(f == 0)
aa:
	e3 = m.G1
	if e3 == 0 {
		goto ab
	}
	a3 = ak
ac:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(q == 3) != 0 {
		goto ad
	}
ae:
	a4 = a3
s:
	e6 = m.G1
	if e6 == 0 {
		goto af
	}
	cb = a4
	u = g
	v = V
	cc = F
ag:
	e9 = m.G1
	if e9 == 0 {
		goto ah
	}
	S = cb
	an = cc
	ao = L
	j = N
ai:
	fc = m.G1
	if fc == 0 {
		goto aj
	}
	a5 = b
ak:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(q == 4) != 0 {
		goto al
	}
am:
	ff = m.G1
	if ff == 0 {
		s = j
		goto a
	}
	d = a5
an:
	fg = m.G1
	if fg == 0 {
		goto ao
	}
	W = an
	ap = ao
ap:
	fh = m.G1
	if fh == 0 {
		goto aq
	}
	aq = S
ar:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(q == 5) != 0 {
		goto as
	}
	o = u
at:
	fl = m.G1
	if fl == 0 {
		goto au
	}
	ar = aq
av:
	fm = m.G1
	if fm == 0 {
		goto aw
	}
	a8 = ar
ax:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(q == 6) != 0 {
		goto ay
	}
az:
	a9 = a8
t:
	fp = m.G1
	if fp == 0 {
		goto aA
	}
	ba = a9
	J = o
aB:
	fq = m.G1
	if fq == 0 {
		goto aC
	}
	bb = ba
aD:
	fr = m.G1
	if fr == 0 {
		goto aE
	}
aF:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(q == 7) != 0 {
		goto aG
	}
j:
	fu = m.G1
	if fu == 0 {
		goto aH
	}
aI:
	k = J
c:
	fw = m.G1
	if fw == 0 {
		goto aJ
	}
aK:
	s = j
a:
	fy = m.G1
	if fy == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 40
	cu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(n)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = cv
	e = cE
	K = cw
	f = cx
	bc = cy
	bd = cz
	be = cA
	L = cB
	bf = cC
	N = cD
	goto D
b:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = D
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = C
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 40
	m.StepsLeft = c
	return 0
E:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	q = cL
	goto F
G:
	bg = 0
	av = base.B2i32(b == bg) | base.B2i32(b&3 != bg)
	if av != 0 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if bh&31 != 26 {
		goto u
	}
	if bh&127002 != 53274 {
		goto aM
	}
u:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if cN&96 == 0 {
		bi = b
		goto aN
	}
aM:
	cO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bi = cO
aN:
	if av != 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw&31 != 26 {
		goto k
	}
	if aw&127002 == 53274 {
		goto k
	}
	if aw&131072 != 0 {
		goto aO
	}
	bj = 1610612736
aP:
	bk = bj
aQ:
	O = bi
	E = bk
	X = base.B2i32(e&67108864 == 0)
	ax = av
	goto H
k:
	cP = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bk = cP
	goto aQ
aO:
	bj = 1879048193
	goto aP
I:
	if X != 0 {
		cb = K
		u = O
		v = E
		cc = X
		goto ag
	}
	F = E & 67108864
	goto J
K:
	bl = cR
	goto L
M:
	cS = m.G1
	bm = 0
	if base.B2i32(cS == bm)|base.B2i32(q == bm) != 0 {
		goto aR
	}
aS:
	eb = m.G1
	if eb != 0 {
		goto aT
	}
	if b == 0 {
		goto l
	}
	if b&3 != 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	if bM&31 != 26 {
		goto l
	}
	if bM&127002 != 53274 {
		goto aU
	}
l:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if ec&96 == 0 {
		bN = b
		goto aV
	}
aU:
	ed = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bN = ed
aV:
	bO = bN
aW:
	g = bO
	goto N
aR:
	cT = m.G1
	if cT == 2 {
		goto aX
	}
	Y = E
	h = b
	r = O
	bn = i
	bo = i
	bp = i
	bq = i
aY:
	c5 = m.G1
	if c5 == 2 {
		goto aZ
	}
	Z = i
a0:
	dc = m.G1
	if dc == 0 {
		goto a1
	}
	ab = Y
	aA = bn
	aB = bo
	aC = bp
	aD = bq
a2:
	dg = m.G1
	by = 0
	if base.B2i32(dg == by)|base.B2i32(Z == by) != 0 {
		goto a3
	}
	t = ab
a4:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(Z == 1) != 0 {
		goto a5
	}
a6:
	dV = m.G1
	if dV == 0 {
		goto a7
	}
	aM = r
a8:
	dW = m.G1
	if dW == 0 {
		goto a9
	}
ba:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(Z == 2) != 0 {
		goto bb
	}
m:
	dZ = m.G1
	if dZ == 0 {
		goto bc
	}
d:
	ea = m.G1
	if ea == 1 {
		w = b
		x = K
		y = O
		z = E
		A = F
		B = L
		C = N
		D = 0
		goto b
	}
	goto aS
aX:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 28
	cX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(G)))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Y = c4
	h = cY
	r = c3
	bn = cZ
	bo = c0
	bp = c1
	bq = c2
	goto aY
n:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aP
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aD
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 28
	goto d
aZ:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	Z = db
	goto a0
a1:
	br = Y & 268435456
	if br != 0 {
		goto bd
	}
	ay = 67108864
be:
	if r != 0 {
		goto bf
	}
	bu = 1
bg:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if bw&256 == bv {
		aa = bv
		goto o
	}
	bx = 1
	if h == 0 {
		aa = bx
		goto o
	}
	if h&3 != 0 {
		aa = bx
		goto o
	}
	aa = base.B2i32(bw&30 != 2)
o:
	ab = aa
	aA = bu
	aB = ay
	aC = br
	aD = Y&1677197312 | ay
	goto a2
bd:
	ay = 335544321
	goto be
bf:
	dd = *(*int32)(unsafe.Add(a, _consts[92]))
	if r&3 != 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az&31 != 26 {
		goto p
	}
	if az&127002 == 53274 {
		goto p
	}
	if az&131072 != 0 {
		goto bh
	}
	bs = 1610612736
bi:
	bt = bs
bj:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(dd+bt&524287*20+16))))
	bu = df + 1
	goto bg
p:
	de = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bt = de
	goto bj
bh:
	bs = 1879048193
	goto bi
a3:
	aE = 0
	dh = m.G1
	if dh == 2 {
		goto bk
	}
	aF = h
	ac = aD
	ad = aA
	ae = ab
	bz = aE
	bA = aE
bl:
	ds = m.G1
	if ds == 2 {
		goto bm
	}
	aG = aE
bn:
	dz = m.G1
	if dz == 0 {
		goto bo
	}
	H = bz
	aI = bA
bp:
	dB = m.G1
	bB = 0
	if base.B2i32(dB == bB)|base.B2i32(aG == bB) != 0 {
		goto bq
	}
	bC = ad
br:
	dE = m.G1
	if dE == 0 {
		goto bs
	}
	aJ = ac
	af = bC
	aK = ae
bt:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(aG == 1) != 0 {
		goto bu
	}
	T = af
bv:
	dI = m.G1
	if dI == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dS = m.G1
	if dS == 1 {
		aN = ab
		aO = r
		aP = 0
		goto n
	}
	t = bJ
	goto a4
bk:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	dn = *(*int32)(unsafe.Add(a, uint32(P)+8))
	do = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aF = dm
	ac = dr
	ad = dn
	ae = do
	bz = dp
	bA = dq
	goto bl
w:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bI
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aI
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 24
	bJ = 0
	goto v
bm:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aG = dy
	goto bn
bo:
	dA = m.G0
	aH = dA - 32
	m.G0 = aH
	H = aH
	aI = aH + 4
	goto bp
bq:
	m.StepsLeft = c - 1
	dC = Fn7341(m, aI, ad)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bF = ac
		bG = ad
		bH = ae
		bI = 0
		goto w
	}
	bC = dC
	goto br
bs:
	bD = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = bD
	if ae != 0 {
		goto bx
	}
	bE = 53274
by:
	aJ = ac & -1610612737
	af = bD
	aK = bE
	goto bt
bx:
	bE = 53530
	goto by
bu:
	aL = 1
	m.StepsLeft = c - 1
	dG = Fn4353(m, af, aF, aK, aJ, aL, 36)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == aL {
		bF = aJ
		bG = af
		bH = aK
		bI = aL
		goto w
	}
	T = dG
	goto bv
bw:
	fI = *(*int64)(unsafe.Add(a, uint32(H)+20))
	*(*int64)(unsafe.Add(a, uint32(T+28))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(H)+12))
	*(*int64)(unsafe.Add(a, uint32(T+20))) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(H)+4))
	*(*int64)(unsafe.Add(a, uint32(T+12))) = fK
	m.G0 = H + 32
	bJ = T
	goto v
a5:
	m.StepsLeft = c - 1
	Fn8384(m, r, 4585, t, 0)
	a = m.M
	c = m.StepsLeft
	bK = 1
	dU = m.G1
	if dU == bK {
		aN = t
		aO = r
		aP = bK
		goto n
	}
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = t
	aM = base.B2i32(t == 0)
	goto a8
a9:
	if aM != 0 {
		goto m
	}
	if t&3 != 0 {
		goto m
	}
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn4361(m, h, t)
	a = m.M
	c = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aN = t
		aO = aM
		aP = 2
		goto n
	}
	goto m
bc:
	if h == 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag&31 != 26 {
		goto e
	}
	if ag&127002 == 53274 {
		goto e
	}
	if aC != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag & -131078
	goto d
e:
	bL = h + 8
	d0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aB | d0&66584576 | 1073741824
	goto d
bz:
	*(*int32)(unsafe.Add(a, uint32(h))) = ag | 131072
	goto d
aT:
	bO = O
	goto aW
O:
	if K != 0 {
		aj = K
		b5 = E
		goto S
	}
	bP = e & 524287 * 20
	ef = *(*int32)(unsafe.Add(a, _consts[92]))
	eg = *(*int32)(unsafe.Add(a, uint32(bP+ef+4)))
	ah = eg
	aQ = bP
	goto P
Q:
	aR = 0
	ei = m.G1
	if ei == 2 {
		goto bA
	}
	l = ah
	bQ = aR
	bR = aR
bB:
	eq = m.G1
	if eq == 2 {
		goto bC
	}
	bS = aR
bD:
	ex = m.G1
	if ex == 0 {
		goto bE
	}
	aT = bQ
	R = bR
bF:
	ez = m.G1
	if ez == 0 {
		goto bG
	}
	aU = aT
bH:
	eB = m.G1
	if eB == 0 {
		goto bI
	}
	aY = aU
bJ:
	eI = m.G1
	b0 = 0
	if base.B2i32(eI == b0)|base.B2i32(bS == b0) != 0 {
		goto bK
	}
	aZ = l
bL:
	eL = m.G1
	if eL == 0 {
		a0 = aZ
		goto x
	}
	U = aZ
q:
	eM = m.G1
	if eM != 0 {
		goto bM
	}
	b1 = U<<4 | 15
bN:
	a0 = b1
x:
	eN = m.G1
	if eN == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b3 = 1
	eX = m.G1
	if eX == b3 {
		w = b
		x = ah
		y = g
		z = aQ
		A = F
		B = L
		C = N
		D = b3
		goto b
	}
	b4 = b2
	goto R
bA:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aS)))
	eo = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	l = en
	bQ = ep
	bR = eo
	goto bB
bP:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = R
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 12
	b2 = 0
	goto y
bC:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bS = ew
	goto bD
bE:
	ey = m.G0
	bT = ey - 16
	m.G0 = bT
	aT = base.B2i32(uint32(l) < 175)
	R = bT
	goto bF
bG:
	if aT != 0 {
		a0 = l
		goto x
	}
	eA = *(*int32)(unsafe.Add(a, _consts[15]))
	aU = base.B2i32(uint32(eA) <= uint32(l))
	goto bH
bI:
	if aU != 0 {
		U = l
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aV
	bU = aV + 20
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aV+16))))
	if eC&1 == 0 {
		goto bQ
	}
	aW = bU
bR:
	bV = 0
	bW = int32(uint32(l) >> 9)
	eE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(eE) <= uint32(bW) {
		ai = bV
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(eF+bW<<2)))
	if aX == 0 {
		ai = bV
		goto z
	}
	bX = aX + 20
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if eG&1 != 0 {
		goto bS
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eH
bT:
	ai = bY + l&511<<3 + 8
z:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = R + 12
	if ai == 0 {
		U = l
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bZ == 0 {
		U = l
		goto q
	}
	aY = bZ
	goto bJ
bQ:
	eD = *(*int32)(unsafe.Add(a, uint32(bU)))
	aW = eD
	goto bR
bS:
	bY = bX
	goto bT
bK:
	m.StepsLeft = c - 1
	eJ = Fn7822(m, aY)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bP
	}
	aZ = eJ
	goto bL
bM:
	b1 = U
	goto bN
bO:
	m.G0 = R + 16
	b2 = a0
	goto y
T:
	b6 = g + 12
	goto U
V:
	V = b5
	goto W
X:
	m.StepsLeft = c - 1
	e0 = Fn7357(m, V, aj, f)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		w = b
		x = aj
		y = g
		z = V
		A = F
		B = L
		C = N
		D = 2
		goto b
	}
	b7 = e0
	goto Y
Z:
	ak = b7
	goto aa
ab:
	if ak != 0 {
		a4 = ak
		goto s
	}
	a2 = f & 3
	if a2 != 0 {
		a4 = a2
		goto s
	}
	a3 = a2
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn4361(m, g, f)
	a = m.M
	c = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		w = b
		x = a3
		y = g
		z = V
		A = F
		B = L
		C = N
		D = 3
		goto b
	}
	goto ae
af:
	if b == 0 {
		goto f
	}
	if b&3 != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al&31 != 26 {
		goto f
	}
	if al&127002 == 53274 {
		goto f
	}
	if e&268435456 != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = al & -131078
A:
	b9 = 255
	if b == g {
		s = b9
		goto a
	}
	if g == 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am&31 != 26 {
		goto g
	}
	if am&127002 == 53274 {
		goto g
	}
	if e&268435456 != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am & -131078
B:
	s = b9
	goto a
f:
	b8 = b + 8
	e7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = e7&1677197312 | e&-1677197313
	goto A
bU:
	*(*int32)(unsafe.Add(a, uint32(b))) = al | 131072
	goto A
g:
	ca = g + 8
	e8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = e8&1677197312 | e&-1677197313
	goto B
bV:
	*(*int32)(unsafe.Add(a, uint32(g))) = am | 131072
	goto B
ah:
	cd = *(*int32)(unsafe.Add(a, _consts[92]))
	ce = 524287
	cf = 20
	cg = 16
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cd+e&ce*cf+cg))))
	ch = fa - 1
	ci = ch & 255
	cj = v&ce*cf + cd
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cj+cg))))
	S = ci
	an = cj
	ao = base.B2i32(uint32(fb) <= uint32(ci))
	j = ch
	goto ai
aj:
	if ao != 0 {
		d = b
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(u+S<<2+12))) = f
	if f == 0 {
		s = j
		goto a
	}
	ck = f & 3
	if ck != 0 {
		s = j
		goto a
	}
	a5 = ck
	goto ak
al:
	m.StepsLeft = c - 1
	Fn4361(m, u, f)
	a = m.M
	c = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		w = a5
		x = S
		y = u
		z = v
		A = an
		B = ao
		C = j
		D = 4
		goto b
	}
	goto am
ao:
	a6 = int32(uint32(v)>>19) & 127
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(an+17))))
	if uint32(cl) < uint32(a6) {
		goto bW
	}
	cm = cl
bX:
	W = base.B2i32(uint32(S) < uint32(cm))
	ap = a6
	goto ap
bW:
	cm = a6
	goto bX
aq:
	if W != 0 {
		ba = S
		J = u
		goto aB
	}
	aq = d + 12
	goto ar
as:
	m.StepsLeft = c - 1
	fj = Fn8397(m, d, u, v, e, f)
	a = m.M
	c = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		w = d
		x = aq
		y = u
		z = v
		A = W
		B = ap
		C = j
		D = 5
		goto b
	}
	o = fj
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(aq))) = o
	ar = base.B2i32(o == 0)
	goto av
aw:
	if ar != 0 {
		a9 = ar
		goto t
	}
	a7 = o & 3
	if a7 != 0 {
		a9 = a7
		goto t
	}
	a8 = a7
	goto ax
ay:
	m.StepsLeft = c - 1
	Fn4361(m, d, o)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		w = d
		x = a8
		y = o
		z = v
		A = W
		B = ap
		C = j
		D = 6
		goto b
	}
	goto az
aA:
	cn = e&-1677721601 | 1073741824
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as&31 != 26 {
		goto h
	}
	if as&127002 == 53274 {
		goto h
	}
	if cn&268435456 != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as & -131078
	k = o
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cn
	k = o
	goto c
bY:
	*(*int32)(unsafe.Add(a, uint32(d))) = as | 131072
	k = o
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(J+ba<<2+12))) = f
	bb = base.B2i32(f == 0)
	goto aD
aE:
	if bb != 0 {
		goto j
	}
	if f&3 != 0 {
		goto j
	}
	goto aF
aG:
	m.StepsLeft = c - 1
	Fn4361(m, J, f)
	a = m.M
	c = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		w = d
		x = bb
		y = J
		z = v
		A = W
		B = ap
		C = j
		D = 7
		goto b
	}
	goto j
aH:
	if ax != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at&31 != 26 {
		goto r
	}
	if at&127002 == 53274 {
		goto r
	}
	if e&268435456 != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at & -131078
	k = J
	goto c
r:
	co = d + 8
	fv = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = fv&1677197312 | e&-1744306177
	goto aI
bZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = at | 131072
	k = J
	goto c
aJ:
	if d == k {
		s = j
		goto a
	}
	if k == 0 {
		goto i
	}
	if k&3 != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if au&31 != 26 {
		goto i
	}
	if au&127002 == 53274 {
		goto i
	}
	if e&268435456 != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au & -131078
	s = j
	goto a
i:
	cp = k + 8
	fx = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = e&-1744306177 | fx&1677197312
	goto aK
b0:
	*(*int32)(unsafe.Add(a, uint32(k))) = au | 131072
	s = j
	goto a
aL:
	m.StepsLeft = c
	return s & 255
}
