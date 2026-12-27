package p70

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p60"
	"unsafe"
)

func Fn439(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, nc, nd, ne, nf, ng, O, nh, ni, nj, nk, nl, nm, nn, no, np int32
	var nq, nr, ns, nt, V, aP, ik, fw, b4, il, W, L, B, A, T, P int32
	var im, nu, nv, nw, nx, ny, nz, nA, d, nB, in, io, nC, aQ, nD, am int32
	var nE, nF, nG, nH, ip, nI, nJ, fx, nK, iq, nL, fy, nM, nN, ir, aR int32
	var nO, nP, is, nQ, nR, it, iu, fz, nS, nT, ai, nU, b5, iv, cS, iw int32
	var fA, Y, fB, nV, ix, iy, nW, nX, nY, nZ, n0, n1, n2, iz, n3, n4 int32
	var n5, n6, n7, n8, n9, iA, oa, ob, cT, oc, iB, od, oe, fC, of, og int32
	var oh, oi, oj, ok, iC, ol, om, on, oo, op, iD, oq, c, or, os, aS int32
	var ot, iE, ou, fD, ov, ow, aj, ox, oy, oz, iF, oA, oB, cU, cV, iG int32
	var fE, fF, oC, oD, oE, oF, oG, oH, oI, oJ, b6, oK, oL, oM, oN, oO int32
	var oP, oQ, iH, oR, oS, iI, oT, oU, oV, oW, oX, oY, iJ, oZ, o0, o1 int32
	var o2, o3, o4, cW, fG, fH, o5, o6, o7, b7, X, o8, iK, o9, pa, pb int32
	var fI, pc, cX, pd, cY, pe, iL, pf, pg, z, ph, pi, Q, iM, pj, fJ int32
	var pk, pl, pm, pn, po, cZ, pp, pq, pr, ps, Z, C, iN, iO, pt, pu int32
	var pv, pw, px, py, pz, fK, pA, iP, aT, an, pB, pC, fL, fM, aU, pD int32
	var iQ, iR, fN, iS, pE, fO, pF, fP, fQ, pG, pH, c0, c1, fR, c2, pI int32
	var iT, pJ, pK, iU, aV, aW, ao, aX, pL, iV, iW, iX, iY, pM, pN, fS int32
	var pO, iZ, pP, pQ, i0, i1, i2, i3, i4, pR, pS, pT, pU, pV, pW, c3 int32
	var pX, pY, pZ, i5, p0, R, p1, i6, fT, p2, p3, p4, p5, p6, c4, p7 int32
	var p8, p9, qa, aa, D, i7, i8, qb, qc, qd, qe, qf, qg, qh, fU, qi int32
	var i9, aY, ap, qj, qk, fV, fW, aZ, ql, ja, jb, fX, jc, qm, fY, qn int32
	var fZ, f0, qo, qp, c5, c6, f1, c7, qq, jd, qr, qs, je, a0, a1, aq int32
	var a2, qt, jf, jg, jh, ji, qu, qv, f2, qw, jj, qx, qy, jk, jl, jm int32
	var jn, jo, qz, qA, qB, qC, qD, qE, c8, qF, qG, qH, jp, qI, U, qJ int32
	var f3, qK, qL, qM, qN, qO, c9, qP, qQ, qR, qS, ab, E, jq, jr, qT int32
	var qU, qV, qW, qX, qY, qZ, f4, q0, js, a3, ar, q1, q2, f5, f6, a4 int32
	var q3, jt, ju, f7, jv, q4, f8, q5, f9, ga, q6, q7, da, db, gb, dc int32
	var q8, jw, q9, ra, jx, a5, a6, as, a7, rb, jy, jz, jA, jB, rc, rd int32
	var gc, re, jC, rf, rg, jD, jE, jF, jG, jH, rh, ri, rj, rk, rl, rm int32
	var dd, rn, ro, rp, jI, rq, r, rr, gd, rs, rt, ru, rv, rw, de, rx int32
	var ry, rz, rA, ac, F, jJ, jK, rB, rC, rD, rE, rF, rG, rH, ge, rI int32
	var jL, a8, at, rJ, rK, gf, gg, a9, rL, jM, jN, gh, jO, rM, gi, rN int32
	var gj, gk, rO, rP, df, dg, gl, dh, rQ, jP, rR, rS, jQ, ba, bb, au int32
	var bc, rT, jR, jS, jT, jU, rU, rV, gm, rW, jV, rX, rY, jW, jX, jY int32
	var jZ, j0, rZ, r0, r1, r2, r3, r4, di, r5, r6, r7, j1, r8, s, r9 int32
	var gn, sa, sb, sc, sd, se, dj, sf, sg, sh, si, ad, G, j2, j3, sj int32
	var sk, sl, sm, sn, so, sp, gp, sq, j4, bd, av, sr, ss, gq, gr, be int32
	var st, j5, j6, gs, j7, su, gt, sv, gu, gv, sw, sx, dk, dl, gw, dm int32
	var sy, j8, sz, sA, j9, bf, bg, aw, bh, sB, ka, kb, kc, kd, sC, sD int32
	var gx, sE, ke, sF, sG, kf, kg, kh, ki, kj, sH, sI, sJ, sK, sL, sM int32
	var dn, sN, sO, sP, kk, sQ, w, sR, gy, sS, sT, sU, sV, sW, do, sX int32
	var sY, sZ, s0, ae, H, kl, km, s1, s2, s3, s4, s5, s6, s7, gz, s8 int32
	var kn, bi, ax, s9, ta, gA, gB, bj, tb, ko, kp, gC, kq, tc, gD, td int32
	var gE, gF, te, tf, dp, dq, gG, dr, tg, kr, th, ti, ks, bk, bl, ay int32
	var bm, tj, kt, ku, kv, kw, tk, tl, gH, tm, kx, tn, to, ky, kz, kA int32
	var kB, kC, tp, tq, tr, ts, tt, tu, ds, tv, tw, tx, kD, ty, t, tz int32
	var gI, tA, tB, tC, tD, tE, dt, tF, tG, tH, tI, af, I, kE, kF, tJ int32
	var tK, tL, tM, tN, tO, tP, gJ, tQ, kG, bn, az, tR, tS, gK, gL, bo int32
	var tT, kH, kI, gM, kJ, tU, gN, tV, gO, gP, tW, tX, du, dv, gQ, dw int32
	var tY, kK, tZ, t0, kL, bp, bq, aA, br, t1, kM, kN, kO, kP, t2, t3 int32
	var gR, t4, kQ, t5, t6, kR, kS, kT, kU, kV, t7, t8, t9, ua, ub, uc int32
	var dx, ud, ue, uf, kW, ug, u, uh, gS, ui, uj, uk, ul, um, dy, un int32
	var uo, up, uq, ag, J, kX, kY, ur, us, ut, uu, uv, uw, ux, gT, uy int32
	var kZ, bs, aB, uz, uA, gU, gV, bt, uB, k0, k1, gW, k2, uC, gX, uD int32
	var gY, gZ, uE, uF, dz, dA, g0, dB, uG, k3, uH, uI, k4, bu, bv, aC int32
	var bw, uJ, k5, k6, k7, k8, uK, uL, g1, uM, k9, uN, uO, la, lb, lc int32
	var ld, le, uP, uQ, uR, uS, uT, uU, dC, uV, uW, uX, lf, uY, v, uZ int32
	var g2, u0, u1, u2, u3, u4, dD, u5, u6, u7, u8, ah, K, lg, lh, u9 int32
	var va, vb, vc, vd, ve, vf, g3, vg, li, bx, aD, vh, vi, g4, g5, by int32
	var vj, lj, lk, g6, ll, vk, g7, vl, g8, g9, vm, vn, dE, dF, ha, dG int32
	var vo, lm, vp, vq, ln, bz, bA, aE, bB, vr, lo, lp, lq, lr, vs, vt int32
	var hb, vu, ls, vv, vw, lt, lu, lv, lw, lx, vx, vy, vz, vA, vB, vC int32
	var dH, vD, vE, vF, ly, vG, x, vH, lz, vI, vJ, lA, vK, bC, vL, bD int32
	var b8, vM, lB, vN, vO, vP, hc, vQ, hd, vR, vS, ak, vT, b9, vU, vV int32
	var vW, vX, vY, bE, vZ, v0, v1, v2, v3, v4, he, bF, dI, lC, dJ, dK int32
	var v5, v6, v7, v8, v9, wa, wb, ca, wc, wd, dL, dM, aF, we, lD, wf int32
	var wg, lE, wh, wi, dN, wj, lF, wk, wl, hf, lG, wm, wn, lH, lI, wo int32
	var dO, dP, dQ, wp, wq, wr, cb, ws, hg, wt, wu, dR, wv, ww, wx, dS int32
	var wy, lJ, dT, dU, dV, dW, dX, wz, wA, wB, wC, wD, wE, bG, wF, wG int32
	var wH, lK, wI, y, wJ, wK, lL, wL, wM, dY, wN, wO, wP, lM, wQ, wR int32
	var cc, wS, lN, wT, wU, wV, hh, wW, hi, wX, wY, cd, wZ, ce, w0, w1 int32
	var w2, w3, w4, bH, w5, w6, w7, w8, w9, xa, hj, bI, dZ, lO, d0, d1 int32
	var xb, xc, xd, xe, xf, xg, xh, cf, xi, xj, d2, d3, aG, xk, lP, xl int32
	var xm, lQ, xn, xo, d4, xp, lR, xq, xr, hk, lS, xs, xt, lT, lU, xu int32
	var d5, d6, d7, xv, xw, xx, cg, xy, hl, xz, xA, d8, xB, xC, xD, d9 int32
	var xE, lV, ea, eb, ec, ed, ee, xF, xG, xH, xI, xJ, xK, bJ, xL, xM int32
	var xN, lW, xO, bK, xP, xQ, xR, lX, xS, xT, ch, xU, lY, xV, xW, xX int32
	var hm, xY, hn, xZ, x0, ci, x1, cj, x2, x3, x4, x5, x6, bL, x7, x8 int32
	var x9, ya, yb, yc, ho, bM, ef, lZ, eg, eh, yd, ye, yf, yg, yh, yi int32
	var yj, ck, yk, yl, ei, ej, aH, ym, l1, yn, yo, l2, yp, yq, ek, yr int32
	var l3, ys, yt, hp, l4, yu, yv, l5, l6, yw, el, em, en, yx, yy, yz int32
	var cl, yA, hq, yB, yC, eo, yD, yE, yF, ep, yG, l7, eq, er, es, et int32
	var eu, yH, yI, yJ, yK, yL, yM, bN, yN, yO, yP, l8, yQ, aI, yR, yS int32
	var yT, l9, yU, ev, yV, yW, cm, yX, ma, yY, yZ, y0, hr, y1, hs, y2 int32
	var y3, cn, y4, co, y5, y6, y7, y8, y9, bO, za, zb, zc, zd, ze, zf int32
	var ht, bP, ew, mb, ex, ey, zg, zh, zi, zj, zk, zl, zm, cp, zn, zo int32
	var ez, eA, aJ, zp, mc, zq, zr, md, zs, zt, eB, zu, me, zv, zw, hu int32
	var mf, zx, zy, mg, mh, zz, eC, eD, eE, zA, zB, zC, cq, zD, hv, zE int32
	var zF, eF, zG, zH, zI, eG, zJ, mi, eH, eI, eJ, eK, eL, zK, zL, zM int32
	var zN, zO, zP, bQ, zQ, zR, zS, mj, zT, aK, zU, zV, zW, mk, zX, eM int32
	var zY, zZ, cr, z0, ml, z1, z2, z3, hw, z4, hx, z5, z6, cs, z7, ct int32
	var z8, z9, Aa, Ab, Ac, bR, Ad, Ae, Af, Ag, Ah, Ai, hy, bS, eN, mm int32
	var eO, eP, Aj, Ak, Al, Am, An, Ao, Ap, cu, Aq, Ar, eQ, eR, aL, As int32
	var mn, At, Au, mo, Av, Aw, eS, Ax, mp, Ay, Az, hz, mq, AA, AB, mr int32
	var ms, AC, eT, eU, eV, AD, AE, AF, cv, AG, hA, AH, AI, eW, AJ, AK int32
	var AL, eX, AM, mt, eY, eZ, e0, e1, e2, AN, AO, AP, AQ, AR, AS, bT int32
	var AT, AU, AV, mu, AW, e3, AX, AY, AZ, mv, mw, cw, A0, A1, A2, cx int32
	var A3, mx, A4, A5, A6, hB, A7, hC, A8, A9, cy, Ba, cz, Bb, Bc, Bd int32
	var Be, Bf, bU, Bg, Bh, Bi, Bj, Bk, Bl, hD, bV, e4, my, e5, e6, Bm int32
	var Bn, Bo, Bp, Bq, Br, Bs, cA, Bt, Bu, e7, e8, aM, Bv, mz, Bw, Bx int32
	var mA, By, Bz, e9, BA, mB, BB, BC, hE, mC, BD, BE, mD, mE, BF, fa int32
	var fb, fc, BG, BH, BI, cB, BJ, hF, BK, BL, fd, BM, BN, BO, fe, BP int32
	var mF, ff, fg, fh, fi, fj, BQ, BR, BS, BT, BU, BV, bW, BW, BX, BY int32
	var mG, BZ, fk, B0, B1, B2, mH, hG, bX, B3, fl, B4, B5, cC, B6, mI int32
	var B7, B8, B9, hH, Ca, hI, Cb, Cc, cD, Cd, cE, Ce, Cf, Cg, Ch, Ci int32
	var cF, Cj, Ck, Cl, Cm, Cn, bY, hJ, mJ, hK, hL, Co, Cp, Cq, Cr, Cs int32
	var Ct, Cu, bZ, Cv, Cw, mK, cG, Cx, mL, mM, Cy, Cz, b0, CA, CB, cH int32
	var CC, mN, CD, CE, mO, CF, hM, CG, cI, CH, mP, cJ, mQ, CI, mR, CJ int32
	var CK, CL, mS, fm, CM, CN, mT, CO, CP, fn, CQ, CR, CS, mU, CT, cK int32
	var cL, cM, cN, CU, CV, CW, CX, CY, CZ, cO, C0, C1, C2, mV, C3, fo int32
	var C4, C5, C6, mW, hN, b1, C7, C8, cP, C9, mX, Da, Db, Dc, hO, Dd int32
	var hP, De, Df, fp, Dg, Dh, Di, mY, Dj, Dk, cQ, Dl, mZ, Dm, Dn, Do int32
	var hQ, Dp, hR, Dq, Dr, b2, al, aN, Ds, Dt, Du, b3, Dv, Dw, Dx, m0 int32
	var m1, Dy, m2, Dz, DA, DB, DC, hS, DD, fq, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, DE, DF, DG, m3, h2, h3, h4, fr, h5, h6, h7, h8, h9 int32
	var ia, ib, DH, fs, DI, DJ, DK, DL, DM, ft, DN, DO, DP, DQ, ic, m4 int32
	var m5, m6, DR, DS, DT, DU, DV, DW, DX, m7, DY, DZ, id, cR, D0, aO int32
	var D1, D2, D3, D4, D5, D6, m8, D7, D8, ie, D9, m9, Ea, ig, Eb, fu int32
	var ih, ii, ij, Ec, na, nb, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, fv, El int32
	var Em, En, Eo, Ep, e, f, g, h, i, j, k, l, n, o, p, q int32
	var Eq, Er, Es, Et, Eu, Ev, S, Ew, Ex, Ey int32
	_ = oB
	N = 0
	nc = m.G1
	if nc == 2 {
		goto ak
	}
	V = l0
	aP = N
	ik = N
	fw = N
	b4 = N
	il = N
	W = N
	L = N
	B = N
	A = N
	T = N
	P = N
	im = N
al:
	nu = m.G1
	if nu == 2 {
		goto am
	}
	d = N
an:
	nB = m.G1
	if nB == 0 {
		goto ao
	}
	fA = ik
	Y = il
	fB = im
ap:
	nV = m.G1
	ix = 0
	if base.B2i32(nV == ix)|base.B2i32(d == ix) != 0 {
		goto aq
	}
	c = fw
ar:
	or = m.G1
	if or == 0 {
		goto as
	}
	aS = fA
at:
	ot = m.G1
	if aS != 0 {
		goto au
	}
	iE = 1
av:
	if iE == 0 {
		cW = aP
		fG = aS
		fH = b4
		goto x
	}
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(d == 1) != 0 {
		goto aw
	}
	aj = b4
ax:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(d == 2) != 0 {
		goto ay
	}
	iF = aS
az:
	oA = m.G1
	if oA == 0 {
		goto aA
	}
	fE = aP
	fF = iF
aB:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
aD:
	cW = fE
	fG = fF
	fH = aj
x:
	o5 = m.G1
	if o5 == 0 {
		goto aE
	}
	b7 = fG
	X = fH
aF:
	o8 = m.G1
	if b7 != 0 {
		goto aG
	}
	iK = 1
aH:
	if iK != 0 {
		goto aI
	}
	cX = b7
aJ:
	pd = m.G1
	if pd == 0 {
		goto aK
	}
	cY = cW
aL:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(d == 5) != 0 {
		goto aM
	}
	z = cX
aN:
	ph = m.G1
	pi = m.G1
	if pi != 0 {
		goto aO
	}
	Q = base.B2i32(z == 2)
aP:
	if Q != 0 {
		goto aQ
	}
	iM = 1
aR:
	if iM != 0 {
		goto aS
	}
	fq = V
	hT = Q
	hU = z
	hV = X
	hW = W
	hX = L
	hY = B
	hZ = A
	h0 = T
	h1 = P
aT:
	DE = m.G1
	if base.B2i32(DE == 0)|base.B2i32(d == 43) != 0 {
		goto aU
	}
	m3 = c
aV:
	h2 = fq
	h3 = hT
	h4 = hU
	fr = m3
	h5 = hV
	h6 = hW
	h7 = hX
	h8 = hY
	h9 = hZ
	ia = h0
	ib = h1
y:
	DH = m.G1
	if base.B2i32(DH == 0)|base.B2i32(d == 44) != 0 {
		goto aW
	}
aX:
	Ep = m.G1
	if Ep == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 52
	ng = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ng)))
	nh = *(*int32)(unsafe.Add(a, uint32(O)))
	ni = *(*int32)(unsafe.Add(a, uint32(O)+8))
	nj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	nk = *(*int32)(unsafe.Add(a, uint32(O)+16))
	nl = *(*int32)(unsafe.Add(a, uint32(O)+20))
	nm = *(*int32)(unsafe.Add(a, uint32(O)+24))
	nn = *(*int32)(unsafe.Add(a, uint32(O)+28))
	no = *(*int32)(unsafe.Add(a, uint32(O)+32))
	np = *(*int32)(unsafe.Add(a, uint32(O)+36))
	nq = *(*int32)(unsafe.Add(a, uint32(O)+40))
	nr = *(*int32)(unsafe.Add(a, uint32(O)+44))
	ns = *(*int32)(unsafe.Add(a, uint32(O)+48))
	nt = *(*int32)(unsafe.Add(a, uint32(O)+4))
	V = nh
	aP = nt
	ik = ni
	fw = nj
	b4 = nk
	il = nl
	W = nm
	L = nn
	B = no
	A = np
	T = nr
	P = ns
	im = nq
	goto al
a:
	Eq = m.G2
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	*(*int32)(unsafe.Add(a, uint32(Er))) = q
	Es = m.G2
	Et = m.G2
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	*(*int32)(unsafe.Add(a, uint32(Es))) = Eu + 4
	Ev = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = fB
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = p
	Ew = m.G2
	Ex = m.G2
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = Ey + 52
	m.StepsLeft = b
	return 0
am:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	d = nA
	goto an
ao:
	in = m.G0
	io = in - 32
	m.G0 = io
	nC = m.G0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(nC-16)+12)) = aQ
	nD = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	am = nD
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = *(*int32)(unsafe.Add(a, uint32(am)))
	if nE != 0 {
		goto a0
	}
a1:
	nG = *(*int32)(unsafe.Add(a, uint32(am+16)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	if nH&2147418113 == 1717960705 {
		goto a2
	}
	ip = am + 28
	nI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	nJ = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if uint32(ip) < uint32(nI+nJ<<2) {
		am = ip
		goto aZ
	}
t:
	it = aQ + 68
a3:
	iu = 2
	fz = *(*int32)(unsafe.Add(a, uint32(it)))
	if fz == 0 {
		ai = iu
		goto z
	}
	nS = *(*int32)(unsafe.Add(a, uint32(fz)))
	if nS&126976 != 8192 {
		ai = iu
		goto z
	}
	nT = *(*int32)(unsafe.Add(a, uint32(fz+12)))
	ai = nT
z:
	if ai == 0 {
		goto u
	}
	if ai&3 != 0 {
		goto u
	}
	nU = *(*int32)(unsafe.Add(a, uint32(ai)))
	b5 = nU
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = b5 | 4096
	if iv == b5 {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b5 == cS {
		goto a5
	}
	iw = cS
a6:
	*(*int32)(unsafe.Add(a, uint32(ai))) = iw
	if b5 != cS {
		b5 = cS
		goto a4
	}
u:
	fA = in
	Y = io
	fB = ai
	goto ap
A:
	it = aR - 8
	goto a3
v:
	nO = *(*int32)(unsafe.Add(a, uint32(aQ - -64)))
	if nO == aR {
		goto t
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aR)))
	is = 5
	if nP&is != is {
		goto A
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(nQ)+1)))
	if nR&1 == 0 {
		goto A
	}
	goto t
a2:
	nN = *(*int32)(unsafe.Add(a, uint32(am+8)))
	ir = *(*int32)(unsafe.Add(a, uint32(nN+4)))
	if ir == 0 {
		goto t
	}
	aR = ir
	goto v
a7:
	fx = *(*int32)(unsafe.Add(a, uint32(am+16)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	if nK&2 != 0 {
		aR = fx
		goto v
	}
	iq = fx
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(iq-4)))
	fy = nL & -4
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if nM&2 == 0 {
		iq = fy
		goto a8
	}
	aR = fy
	goto v
a0:
	nF = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if nF != 0 {
		goto a7
	}
	goto a1
a5:
	iw = iv
	goto a6
aq:
	iy = 0
	nW = m.G1
	if nW == 2 {
		goto a9
	}
	iz = iy
ba:
	n3 = m.G1
	if n3 == 2 {
		goto bb
	}
	iA = iy
bc:
	oa = m.G1
	if oa == 0 {
		goto bd
	}
	cT = iz
be:
	oc = m.G1
	iB = 0
	if base.B2i32(oc == iB)|base.B2i32(iA == iB) != 0 {
		goto bf
	}
	fC = cT
bg:
	of = m.G1
	if of == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oq = m.G1
	if oq == 1 {
		e = V
		f = aP
		g = fA
		h = fw
		i = b4
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 0
		goto a
	}
	c = iD
	goto ar
a9:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 4
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	iz = n2
	goto ba
bi:
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = 0
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	iC = 4
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + iC
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = cT
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + iC
	iD = 0
	goto B
bb:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 4
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	iA = n9
	goto bc
bd:
	ob = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = ob
	goto be
bf:
	m.StepsLeft = b - 1
	od = Fn4357(m, cT, 8, 40)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		goto bi
	}
	fC = od
	goto bg
bh:
	*(*int64)(unsafe.Add(a, uint32(fC+12))) = 2
	iD = fC
	goto B
as:
	os = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = base.B2i32(os != 2)
	goto at
au:
	iE = ot
	goto av
aw:
	fD = 1
	m.StepsLeft = b - 1
	ov = Fn6864(m, 17208368, 124, fD)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == fD {
		e = V
		f = aP
		g = aS
		h = c
		i = b4
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = fD
		goto a
	}
	aj = ov
	goto ax
ay:
	m.StepsLeft = b - 1
	oy = Fn5968(m, aj)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		e = V
		f = aP
		g = aS
		h = c
		i = aj
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 2
		goto a
	}
	iF = oy
	goto az
aA:
	oB = 18688212
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	if cU == 2 {
		goto bj
	}
	cV = cU
bk:
	*(*int32)(unsafe.Add(a, _consts[2])) = cV
	iG = base.B2i32(cU != 2)
	if cU != 2 {
		cW = cV
		fG = iG
		fH = aj
		goto x
	}
	fE = cV
	fF = iG
	goto aB
bj:
	cV = aj
	goto bk
aC:
	oD = m.G1
	if oD == 2 {
		goto bl
	}
	b6 = aj
bm:
	oK = m.G1
	if oK == 2 {
		goto bn
	}
	iH = 0
bo:
	oR = m.G1
	if oR == 0 {
		goto bp
	}
bq:
	oS = m.G1
	iI = 0
	if base.B2i32(oS == iI)|base.B2i32(iH == iI) != 0 {
		goto br
	}
m:
	o4 = m.G1
	if o4 == 1 {
		e = V
		f = fE
		g = fF
		h = c
		i = aj
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 3
		goto a
	}
	goto aD
bl:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	b6 = oJ
	goto bm
bs:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	iJ = 4
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + iJ
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = b6
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + iJ
	goto m
bn:
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN - 4
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	iH = oQ
	goto bo
bp:
	if b6 == 0 {
		goto m
	}
	if b6&3 != 0 {
		goto m
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn8696(m, b6)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		goto bs
	}
	goto m
aE:
	o6 = *(*int32)(unsafe.Add(a, _consts[2]))
	o7 = *(*int32)(unsafe.Add(a, _consts[3]))
	b7 = o7
	X = o6
	goto aF
aG:
	iK = o8
	goto aH
aI:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(d == 4) != 0 {
		goto bt
	}
	fI = b7
bu:
	pc = m.G1
	if pc == 0 {
		goto bv
	}
bw:
	cX = fI
	goto aJ
bt:
	m.StepsLeft = b - 1
	pa = Fn7829(m, 16856898, 5)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		e = V
		f = cW
		g = b7
		h = c
		i = X
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 4
		goto a
	}
	fI = pa
	goto bu
bv:
	*(*int32)(unsafe.Add(a, _consts[3])) = fI
	goto bw
aK:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = V
	cY = Y + 16
	goto aL
aM:
	iL = 1
	m.StepsLeft = b - 1
	pf = Fn8516(m, X, cX, iL, cY)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == iL {
		e = V
		f = cY
		g = cX
		h = c
		i = X
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 5
		goto a
	}
	z = pf
	goto aN
aO:
	Q = cY
	goto aP
aQ:
	iM = ph
	goto aR
aS:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(d == 6) != 0 {
		goto bx
	}
	R = V
by:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(d == 7) != 0 {
		goto bz
	}
	U = W
bA:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(d == 8) != 0 {
		goto bB
	}
	r = T
bC:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(d == 9) != 0 {
		goto bD
	}
	s = P
bE:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(d == 10) != 0 {
		goto bF
	}
	w = X
bG:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(d == 11) != 0 {
		goto bH
	}
	t = L
bI:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(d == 12) != 0 {
		goto bJ
	}
	u = B
bK:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(d == 13) != 0 {
		goto bL
	}
	v = A
bM:
	uZ = m.G1
	if base.B2i32(uZ == 0)|base.B2i32(d == 14) != 0 {
		goto bN
	}
	x = z
bO:
	vH = m.G1
	if vH == 0 {
		goto bP
	}
	bD = R
	b8 = Q
bQ:
	vM = m.G1
	if b8 != 0 {
		goto bR
	}
	lB = 1
bS:
	if lB != 0 {
		goto bT
	}
	hd = b8
bU:
	vR = m.G1
	if vR == 0 {
		goto bV
	}
	ak = hd
bW:
	vT = m.G1
	if base.B2i32(vT == 0)|base.B2i32(d == 16) != 0 {
		goto bX
	}
	y = U
bY:
	wJ = m.G1
	if wJ == 0 {
		goto bZ
	}
b0:
	wK = m.G1
	if base.B2i32(wK == 0)|base.B2i32(d == 17) != 0 {
		goto b1
	}
	dY = bD
b2:
	wN = m.G1
	if base.B2i32(wN == 0)|base.B2i32(d == 18) != 0 {
		goto b3
	}
	lM = dY
b4:
	wQ = m.G1
	if wQ == 0 {
		goto b5
	}
	cc = lM
b6:
	wS = m.G1
	if cc != 0 {
		goto b7
	}
	lN = 1
b8:
	if lN != 0 {
		goto b9
	}
	hi = cc
ca:
	wX = m.G1
	if wX == 0 {
		goto cb
	}
	cd = hi
cc:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(d == 20) != 0 {
		goto cd
	}
	bK = ak
ce:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(d == 21) != 0 {
		goto cf
	}
	lX = cd
cg:
	xS = m.G1
	if xS == 0 {
		goto ch
	}
	ch = lX
ci:
	xU = m.G1
	if ch != 0 {
		goto cj
	}
	lY = 1
ck:
	if lY != 0 {
		goto cl
	}
	hn = ch
cm:
	xZ = m.G1
	if xZ == 0 {
		goto cn
	}
	ci = hn
co:
	x1 = m.G1
	if base.B2i32(x1 == 0)|base.B2i32(d == 23) != 0 {
		goto cp
	}
	aI = bK
cq:
	yR = m.G1
	if base.B2i32(yR == 0)|base.B2i32(d == 24) != 0 {
		goto cr
	}
	l9 = ci
cs:
	yU = m.G1
	if yU != 0 {
		goto ct
	}
	ev = base.B2i32(w == 2)
cu:
	yV = m.G1
	if yV == 0 {
		goto cv
	}
	cm = ev
cw:
	yX = m.G1
	if cm != 0 {
		goto cx
	}
	ma = 1
cy:
	if ma != 0 {
		goto cz
	}
	hs = cm
cA:
	y2 = m.G1
	if y2 == 0 {
		goto cB
	}
	cn = hs
cC:
	y4 = m.G1
	if base.B2i32(y4 == 0)|base.B2i32(d == 26) != 0 {
		goto cD
	}
	aK = aI
cE:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(d == 27) != 0 {
		goto cF
	}
	mk = cn
cG:
	zX = m.G1
	if zX != 0 {
		goto cH
	}
	eM = base.B2i32(t == 2)
cI:
	zY = m.G1
	if zY == 0 {
		goto cJ
	}
	cr = eM
cK:
	z0 = m.G1
	if cr != 0 {
		goto cL
	}
	ml = 1
cM:
	if ml != 0 {
		goto cN
	}
	hx = cr
cO:
	z5 = m.G1
	if z5 == 0 {
		goto cP
	}
	cs = hx
cQ:
	z7 = m.G1
	if base.B2i32(z7 == 0)|base.B2i32(d == 29) != 0 {
		goto cR
	}
	e3 = aK
cS:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(d == 30) != 0 {
		goto cT
	}
	mv = cs
cU:
	mw = mv
	cw = e3
cV:
	A0 = m.G1
	if A0 == 0 {
		goto cW
	}
	cx = mw
cX:
	A3 = m.G1
	if cx != 0 {
		goto cY
	}
	mx = 1
cZ:
	if mx != 0 {
		goto c0
	}
	hC = cx
c1:
	A8 = m.G1
	if A8 == 0 {
		goto c2
	}
	cy = hC
c3:
	Ba = m.G1
	if base.B2i32(Ba == 0)|base.B2i32(d == 32) != 0 {
		goto c4
	}
	fk = cw
c5:
	B0 = m.G1
	if base.B2i32(B0 == 0)|base.B2i32(d == 33) != 0 {
		goto c6
	}
	mH = cy
c7:
	hG = mH
	bX = fk
C:
	B3 = m.G1
	if B3 != 0 {
		goto c8
	}
	fl = base.B2i32(v == 2)
c9:
	B4 = m.G1
	if B4 == 0 {
		goto da
	}
	cC = fl
db:
	B6 = m.G1
	if cC != 0 {
		goto dc
	}
	mI = 1
dd:
	if mI != 0 {
		goto de
	}
	hI = cC
df:
	Cb = m.G1
	if Cb == 0 {
		goto dg
	}
	cD = hI
dh:
	Cd = m.G1
	if base.B2i32(Cd == 0)|base.B2i32(d == 35) != 0 {
		goto di
	}
	fo = bX
dj:
	C4 = m.G1
	if base.B2i32(C4 == 0)|base.B2i32(d == 36) != 0 {
		goto dk
	}
	mW = cD
dl:
	hN = mW
	b1 = fo
dm:
	C7 = m.G1
	if C7 == 0 {
		goto dn
	}
	cP = hN
do:
	C9 = m.G1
	if cP != 0 {
		goto dp
	}
	mX = 1
dq:
	if mX != 0 {
		goto dr
	}
	hP = cP
ds:
	De = m.G1
	if De == 0 {
		goto dt
	}
	fp = hP
du:
	Dg = m.G1
	if base.B2i32(Dg == 0)|base.B2i32(d == 38) != 0 {
		goto dv
	}
	mY = fp
dw:
	Dj = m.G1
	if Dj == 0 {
		goto dx
	}
	cQ = mY
dy:
	Dl = m.G1
	if cQ != 0 {
		goto dz
	}
	mZ = 1
dA:
	if mZ != 0 {
		goto dB
	}
	hR = cQ
dC:
	Dq = m.G1
	if Dq == 0 {
		goto dD
	}
	b2 = hR
	al = b1
	aN = w
dE:
	Ds = m.G1
	if base.B2i32(Ds == 0)|base.B2i32(d == 40) != 0 {
		goto dF
	}
	b3 = x
dG:
	Dv = m.G1
	Dw = m.G1
	if Dw != 0 {
		goto dH
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	m0 = base.B2i32(Dx == 0)
dI:
	if m0 != 0 {
		goto dJ
	}
	m1 = 1
dK:
	if m1 != 0 {
		goto dL
	}
dM:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(d == 42) != 0 {
		goto dN
	}
	hS = b2
dO:
	DD = m.G1
	if DD == 0 {
		h2 = hS
		h3 = al
		h4 = b3
		fr = c
		h5 = aN
		h6 = y
		h7 = t
		h8 = u
		h9 = v
		ia = r
		ib = s
		goto y
	}
	fq = hS
	hT = al
	hU = b3
	hV = aN
	hW = y
	hX = t
	hY = u
	hZ = v
	h0 = r
	h1 = s
	goto aT
bx:
	fJ = 0
	pk = m.G1
	if pk == 2 {
		goto dP
	}
	Z = 1
	C = z
	iN = fJ
	iO = fJ
dQ:
	pt = m.G1
	if pt == 2 {
		goto dR
	}
	fK = fJ
dS:
	pA = m.G1
	if pA == 0 {
		goto dT
	}
	aT = iN
	an = iO
dU:
	pB = m.G1
	if pB == 0 {
		goto dV
	}
	c0 = Z
	c1 = C
	fR = aT
	c2 = an
dW:
	pI = m.G1
	iT = 0
	if base.B2i32(pI == iT)|base.B2i32(fK == iT) != 0 {
		goto dX
	}
	iU = fR
dY:
	aV = c0
	aW = c1
	ao = iU
	aX = c2
b:
	pL = m.G1
	if pL == 0 {
		goto dZ
	}
	iV = aV
	iW = aW
	iX = ao
	iY = aX
d0:
	pM = m.G1
	if pM == 0 {
		goto d1
	}
	fS = iV
d2:
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(fK == 1) != 0 {
		goto d3
	}
d4:
	pQ = m.G1
	if pQ == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	p0 = m.G1
	if p0 == 1 {
		e = V
		f = Q
		g = z
		h = c
		i = X
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 6
		goto a
	}
	R = i5
	goto by
dP:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 16
	po = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	pq = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	Z = pp
	C = ps
	iN = pq
	iO = pr
	goto dQ
E:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = i4
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 4
	pW = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = i0
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = i1
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = i2
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = i3
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 16
	i5 = 0
	goto D
dR:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 4
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	fK = pz
	goto dS
dT:
	iP = 2
	aT = iP
	an = base.B2i32(C == iP)
	goto dU
dV:
	if an != 0 {
		aV = Z
		aW = C
		ao = aT
		aX = an
		goto b
	}
	pC = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if pC == 0 {
		iV = Z
		iW = C
		iX = aT
		iY = an
		goto d0
	}
	fL = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if fL <= Z {
		aV = Z
		aW = C
		ao = aT
		aX = an
		goto b
	}
	if Z < 0 {
		goto d6
	}
	aU = Z
d7:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if pD&32 == 0 {
		goto d8
	}
	iS = 2
	pE = *(*int32)(unsafe.Add(a, uint32(C+44)))
	fO = *(*int32)(unsafe.Add(a, uint32(pE+aU<<(uint(iS)%32))))
	if fO == -1 {
		aV = aU
		aW = C
		ao = iS
		aX = fO
		goto b
	}
	pF = *(*int32)(unsafe.Add(a, uint32(C+48)))
	fP = fO
	fQ = pF
d9:
	pG = *(*int32)(unsafe.Add(a, uint32(C+12)))
	pH = *(*int32)(unsafe.Add(a, uint32(fQ+aU<<2)))
	c0 = pH - fP
	c1 = pG
	fR = fQ
	c2 = fP
	goto dW
d6:
	fM = Z + fL
	if fM <= 0 {
		aV = fM
		aW = C
		ao = aT
		aX = an
		goto b
	}
	aU = fM
	goto d7
d8:
	iQ = 2
	iR = C + 36
	fN = *(*int32)(unsafe.Add(a, uint32(iR+aU<<(uint(iQ)%32))))
	if fN == -1 {
		aV = aU
		aW = C
		ao = iQ
		aX = fN
		goto b
	}
	fP = fN
	fQ = iR + fL<<2
	goto d9
dX:
	m.StepsLeft = b - 1
	pJ = Fn7511(m, c1, c2, c0)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		i0 = c0
		i1 = c1
		i2 = fR
		i3 = c2
		i4 = 0
		goto E
	}
	iU = pJ
	goto dY
dZ:
	i5 = ao
	goto D
d1:
	pN = *(*int32)(unsafe.Add(a, _consts[4]))
	fS = pN
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn3887(m, fS, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	pP = m.G1
	if pP == iZ {
		i0 = fS
		i1 = iW
		i2 = iX
		i3 = iY
		i4 = iZ
		goto E
	}
	goto d4
d5:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	i6 = 2
	fT = 0
	p2 = m.G1
	if p2 == i6 {
		goto ea
	}
	aa = i6
	D = z
	i7 = fT
	i8 = fT
eb:
	qb = m.G1
	if qb == 2 {
		goto ec
	}
	fU = fT
ed:
	qi = m.G1
	if qi == 0 {
		goto ee
	}
	aY = i7
	ap = i8
ef:
	qj = m.G1
	if qj == 0 {
		goto eg
	}
	c5 = aa
	c6 = D
	f1 = aY
	c7 = ap
eh:
	qq = m.G1
	jd = 0
	if base.B2i32(qq == jd)|base.B2i32(fU == jd) != 0 {
		goto ei
	}
	je = f1
ej:
	a0 = c5
	a1 = c6
	aq = je
	a2 = c7
c:
	qt = m.G1
	if qt == 0 {
		goto ek
	}
	jf = a0
	jg = a1
	jh = aq
	ji = a2
el:
	qu = m.G1
	if qu == 0 {
		goto em
	}
	f2 = jf
en:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(fU == 1) != 0 {
		goto eo
	}
ep:
	qy = m.G1
	if qy == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qI = m.G1
	if qI == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = X
		j = W
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 7
		goto a
	}
	U = jp
	goto bA
ea:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 16
	p6 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p7 = *(*int32)(unsafe.Add(a, uint32(c4)))
	p8 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	p9 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	qa = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	aa = p7
	D = qa
	i7 = p8
	i8 = p9
	goto eb
G:
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = jo
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 4
	qE = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = jk
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = jm
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = jn
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 16
	jp = 0
	goto F
ec:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	fU = qh
	goto ed
ee:
	i9 = 2
	aY = i9
	ap = base.B2i32(D == i9)
	goto ef
eg:
	if ap != 0 {
		a0 = aa
		a1 = D
		aq = aY
		a2 = ap
		goto c
	}
	qk = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if qk == 0 {
		jf = aa
		jg = D
		jh = aY
		ji = ap
		goto el
	}
	fV = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if fV <= aa {
		a0 = aa
		a1 = D
		aq = aY
		a2 = ap
		goto c
	}
	if aa < 0 {
		goto er
	}
	aZ = aa
es:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if ql&32 == 0 {
		goto et
	}
	jc = 2
	qm = *(*int32)(unsafe.Add(a, uint32(D+44)))
	fY = *(*int32)(unsafe.Add(a, uint32(qm+aZ<<(uint(jc)%32))))
	if fY == -1 {
		a0 = aZ
		a1 = D
		aq = jc
		a2 = fY
		goto c
	}
	qn = *(*int32)(unsafe.Add(a, uint32(D+48)))
	fZ = fY
	f0 = qn
eu:
	qo = *(*int32)(unsafe.Add(a, uint32(D+12)))
	qp = *(*int32)(unsafe.Add(a, uint32(f0+aZ<<2)))
	c5 = qp - fZ
	c6 = qo
	f1 = f0
	c7 = fZ
	goto eh
er:
	fW = aa + fV
	if fW <= 0 {
		a0 = fW
		a1 = D
		aq = aY
		a2 = ap
		goto c
	}
	aZ = fW
	goto es
et:
	ja = 2
	jb = D + 36
	fX = *(*int32)(unsafe.Add(a, uint32(jb+aZ<<(uint(ja)%32))))
	if fX == -1 {
		a0 = aZ
		a1 = D
		aq = ja
		a2 = fX
		goto c
	}
	fZ = fX
	f0 = jb + fV<<2
	goto eu
ei:
	m.StepsLeft = b - 1
	qr = Fn7511(m, c6, c7, c5)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		jk = c5
		jl = c6
		jm = f1
		jn = c7
		jo = 0
		goto G
	}
	je = qr
	goto ej
ek:
	jp = aq
	goto F
em:
	qv = *(*int32)(unsafe.Add(a, _consts[4]))
	f2 = qv
	goto en
eo:
	m.StepsLeft = b - 1
	Fn3887(m, f2, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	jj = 1
	qx = m.G1
	if qx == jj {
		jk = f2
		jl = jg
		jm = jh
		jn = ji
		jo = jj
		goto G
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	f3 = 0
	qK = m.G1
	if qK == 2 {
		goto ev
	}
	ab = 3
	E = z
	jq = f3
	jr = f3
ew:
	qT = m.G1
	if qT == 2 {
		goto ex
	}
	f4 = f3
ey:
	q0 = m.G1
	if q0 == 0 {
		goto ez
	}
	a3 = jq
	ar = jr
eA:
	q1 = m.G1
	if q1 == 0 {
		goto eB
	}
	da = ab
	db = E
	gb = a3
	dc = ar
eC:
	q8 = m.G1
	jw = 0
	if base.B2i32(q8 == jw)|base.B2i32(f4 == jw) != 0 {
		goto eD
	}
	jx = gb
eE:
	a5 = da
	a6 = db
	as = jx
	a7 = dc
d:
	rb = m.G1
	if rb == 0 {
		goto eF
	}
	jy = a5
	jz = a6
	jA = as
	jB = a7
eG:
	rc = m.G1
	if rc == 0 {
		goto eH
	}
	gc = jy
eI:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(f4 == 1) != 0 {
		goto eJ
	}
eK:
	rg = m.G1
	if rg == 0 {
		goto eL
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	rq = m.G1
	if rq == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = X
		j = U
		k = L
		l = B
		n = A
		o = T
		p = P
		q = 8
		goto a
	}
	r = jI
	goto bC
ev:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 16
	qO = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = *(*int32)(unsafe.Add(a, uint32(c9)))
	qQ = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	qR = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	qS = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	ab = qP
	E = qS
	jq = qQ
	jr = qR
	goto ew
I:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = jH
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 4
	rm = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = jD
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = jE
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = jF
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = jG
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 16
	jI = 0
	goto H
ex:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 4
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	f4 = qZ
	goto ey
ez:
	js = 2
	a3 = js
	ar = base.B2i32(E == js)
	goto eA
eB:
	if ar != 0 {
		a5 = ab
		a6 = E
		as = a3
		a7 = ar
		goto d
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if q2 == 0 {
		jy = ab
		jz = E
		jA = a3
		jB = ar
		goto eG
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	if f5 <= ab {
		a5 = ab
		a6 = E
		as = a3
		a7 = ar
		goto d
	}
	if ab < 0 {
		goto eM
	}
	a4 = ab
eN:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if q3&32 == 0 {
		goto eO
	}
	jv = 2
	q4 = *(*int32)(unsafe.Add(a, uint32(E+44)))
	f8 = *(*int32)(unsafe.Add(a, uint32(q4+a4<<(uint(jv)%32))))
	if f8 == -1 {
		a5 = a4
		a6 = E
		as = jv
		a7 = f8
		goto d
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(E+48)))
	f9 = f8
	ga = q5
eP:
	q6 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	q7 = *(*int32)(unsafe.Add(a, uint32(ga+a4<<2)))
	da = q7 - f9
	db = q6
	gb = ga
	dc = f9
	goto eC
eM:
	f6 = ab + f5
	if f6 <= 0 {
		a5 = f6
		a6 = E
		as = a3
		a7 = ar
		goto d
	}
	a4 = f6
	goto eN
eO:
	jt = 2
	ju = E + 36
	f7 = *(*int32)(unsafe.Add(a, uint32(ju+a4<<(uint(jt)%32))))
	if f7 == -1 {
		a5 = a4
		a6 = E
		as = jt
		a7 = f7
		goto d
	}
	f9 = f7
	ga = ju + f5<<2
	goto eP
eD:
	m.StepsLeft = b - 1
	q9 = Fn7511(m, db, dc, da)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		jD = da
		jE = db
		jF = gb
		jG = dc
		jH = 0
		goto I
	}
	jx = q9
	goto eE
eF:
	jI = as
	goto H
eH:
	rd = *(*int32)(unsafe.Add(a, _consts[4]))
	gc = rd
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn3887(m, gc, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	jC = 1
	rf = m.G1
	if rf == jC {
		jD = gc
		jE = jz
		jF = jA
		jG = jB
		jH = jC
		goto I
	}
	goto eK
eL:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	gd = 0
	rs = m.G1
	if rs == 2 {
		goto eQ
	}
	ac = 4
	F = z
	jJ = gd
	jK = gd
eR:
	rB = m.G1
	if rB == 2 {
		goto eS
	}
	ge = gd
eT:
	rI = m.G1
	if rI == 0 {
		goto eU
	}
	a8 = jJ
	at = jK
eV:
	rJ = m.G1
	if rJ == 0 {
		goto eW
	}
	df = ac
	dg = F
	gl = a8
	dh = at
eX:
	rQ = m.G1
	jP = 0
	if base.B2i32(rQ == jP)|base.B2i32(ge == jP) != 0 {
		goto eY
	}
	jQ = gl
eZ:
	ba = df
	bb = dg
	au = jQ
	bc = dh
e:
	rT = m.G1
	if rT == 0 {
		goto e0
	}
	jR = ba
	jS = bb
	jT = au
	jU = bc
e1:
	rU = m.G1
	if rU == 0 {
		goto e2
	}
	gm = jR
e3:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(ge == 1) != 0 {
		goto e4
	}
e5:
	rY = m.G1
	if rY == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	r8 = m.G1
	if r8 == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = X
		j = U
		k = L
		l = B
		n = A
		o = r
		p = P
		q = 9
		goto a
	}
	s = j1
	goto bE
eQ:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 16
	rw = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(de)))
	ry = *(*int32)(unsafe.Add(a, uint32(de)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(de)+12))
	rA = *(*int32)(unsafe.Add(a, uint32(de)+4))
	ac = rx
	F = rA
	jJ = ry
	jK = rz
	goto eR
K:
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = j0
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 4
	r4 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(di))) = jW
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = jX
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = jY
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = jZ
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 + 16
	j1 = 0
	goto J
eS:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	ge = rH
	goto eT
eU:
	jL = 2
	a8 = jL
	at = base.B2i32(F == jL)
	goto eV
eW:
	if at != 0 {
		ba = ac
		bb = F
		au = a8
		bc = at
		goto e
	}
	rK = *(*int32)(unsafe.Add(a, uint32(F+16)))
	if rK == 0 {
		jR = ac
		jS = F
		jT = a8
		jU = at
		goto e1
	}
	gf = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if gf <= ac {
		ba = ac
		bb = F
		au = a8
		bc = at
		goto e
	}
	if ac < 0 {
		goto e7
	}
	a9 = ac
e8:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if rL&32 == 0 {
		goto e9
	}
	jO = 2
	rM = *(*int32)(unsafe.Add(a, uint32(F+44)))
	gi = *(*int32)(unsafe.Add(a, uint32(rM+a9<<(uint(jO)%32))))
	if gi == -1 {
		ba = a9
		bb = F
		au = jO
		bc = gi
		goto e
	}
	rN = *(*int32)(unsafe.Add(a, uint32(F+48)))
	gj = gi
	gk = rN
fa:
	rO = *(*int32)(unsafe.Add(a, uint32(F+12)))
	rP = *(*int32)(unsafe.Add(a, uint32(gk+a9<<2)))
	df = rP - gj
	dg = rO
	gl = gk
	dh = gj
	goto eX
e7:
	gg = ac + gf
	if gg <= 0 {
		ba = gg
		bb = F
		au = a8
		bc = at
		goto e
	}
	a9 = gg
	goto e8
e9:
	jM = 2
	jN = F + 36
	gh = *(*int32)(unsafe.Add(a, uint32(jN+a9<<(uint(jM)%32))))
	if gh == -1 {
		ba = a9
		bb = F
		au = jM
		bc = gh
		goto e
	}
	gj = gh
	gk = jN + gf<<2
	goto fa
eY:
	m.StepsLeft = b - 1
	rR = Fn7511(m, dg, dh, df)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		jW = df
		jX = dg
		jY = gl
		jZ = dh
		j0 = 0
		goto K
	}
	jQ = rR
	goto eZ
e0:
	j1 = au
	goto J
e2:
	rV = *(*int32)(unsafe.Add(a, _consts[4]))
	gm = rV
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn3887(m, gm, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	jV = 1
	rX = m.G1
	if rX == jV {
		jW = gm
		jX = jS
		jY = jT
		jZ = jU
		j0 = jV
		goto K
	}
	goto e5
e6:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	gn = 0
	sa = m.G1
	if sa == 2 {
		goto fb
	}
	ad = 5
	G = z
	j2 = gn
	j3 = gn
fc:
	sj = m.G1
	if sj == 2 {
		goto fd
	}
	gp = gn
fe:
	sq = m.G1
	if sq == 0 {
		goto ff
	}
	bd = j2
	av = j3
fg:
	sr = m.G1
	if sr == 0 {
		goto fh
	}
	dk = ad
	dl = G
	gw = bd
	dm = av
fi:
	sy = m.G1
	j8 = 0
	if base.B2i32(sy == j8)|base.B2i32(gp == j8) != 0 {
		goto fj
	}
	j9 = gw
fk:
	bf = dk
	bg = dl
	aw = j9
	bh = dm
f:
	sB = m.G1
	if sB == 0 {
		goto fl
	}
	ka = bf
	kb = bg
	kc = aw
	kd = bh
fm:
	sC = m.G1
	if sC == 0 {
		goto fn
	}
	gx = ka
fo:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(gp == 1) != 0 {
		goto fp
	}
fq:
	sG = m.G1
	if sG == 0 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	sQ = m.G1
	if sQ == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = X
		j = U
		k = L
		l = B
		n = A
		o = r
		p = s
		q = 10
		goto a
	}
	w = kk
	goto bG
fb:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 16
	se = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(se)))
	sf = *(*int32)(unsafe.Add(a, uint32(dj)))
	sg = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	sh = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	si = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	ad = sf
	G = si
	j2 = sg
	j3 = sh
	goto fc
M:
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = kj
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 4
	sM = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = kf
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = kg
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = kh
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = ki
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + 16
	kk = 0
	goto L
fd:
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm - 4
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	gp = sp
	goto fe
ff:
	j4 = 2
	bd = j4
	av = base.B2i32(G == j4)
	goto fg
fh:
	if av != 0 {
		bf = ad
		bg = G
		aw = bd
		bh = av
		goto f
	}
	ss = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if ss == 0 {
		ka = ad
		kb = G
		kc = bd
		kd = av
		goto fm
	}
	gq = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if gq <= ad {
		bf = ad
		bg = G
		aw = bd
		bh = av
		goto f
	}
	if ad < 0 {
		goto fs
	}
	be = ad
ft:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if st&32 == 0 {
		goto fu
	}
	j7 = 2
	su = *(*int32)(unsafe.Add(a, uint32(G+44)))
	gt = *(*int32)(unsafe.Add(a, uint32(su+be<<(uint(j7)%32))))
	if gt == -1 {
		bf = be
		bg = G
		aw = j7
		bh = gt
		goto f
	}
	sv = *(*int32)(unsafe.Add(a, uint32(G+48)))
	gu = gt
	gv = sv
fv:
	sw = *(*int32)(unsafe.Add(a, uint32(G+12)))
	sx = *(*int32)(unsafe.Add(a, uint32(gv+be<<2)))
	dk = sx - gu
	dl = sw
	gw = gv
	dm = gu
	goto fi
fs:
	gr = ad + gq
	if gr <= 0 {
		bf = gr
		bg = G
		aw = bd
		bh = av
		goto f
	}
	be = gr
	goto ft
fu:
	j5 = 2
	j6 = G + 36
	gs = *(*int32)(unsafe.Add(a, uint32(j6+be<<(uint(j5)%32))))
	if gs == -1 {
		bf = be
		bg = G
		aw = j5
		bh = gs
		goto f
	}
	gu = gs
	gv = j6 + gq<<2
	goto fv
fj:
	m.StepsLeft = b - 1
	sz = Fn7511(m, dl, dm, dk)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == 1 {
		kf = dk
		kg = dl
		kh = gw
		ki = dm
		kj = 0
		goto M
	}
	j9 = sz
	goto fk
fl:
	kk = aw
	goto L
fn:
	sD = *(*int32)(unsafe.Add(a, _consts[4]))
	gx = sD
	goto fo
fp:
	m.StepsLeft = b - 1
	Fn3887(m, gx, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	ke = 1
	sF = m.G1
	if sF == ke {
		kf = gx
		kg = kb
		kh = kc
		ki = kd
		kj = ke
		goto M
	}
	goto fq
fr:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	gy = 0
	sS = m.G1
	if sS == 2 {
		goto fw
	}
	ae = 6
	H = z
	kl = gy
	km = gy
fx:
	s1 = m.G1
	if s1 == 2 {
		goto fy
	}
	gz = gy
fz:
	s8 = m.G1
	if s8 == 0 {
		goto fA
	}
	bi = kl
	ax = km
fB:
	s9 = m.G1
	if s9 == 0 {
		goto fC
	}
	dp = ae
	dq = H
	gG = bi
	dr = ax
fD:
	tg = m.G1
	kr = 0
	if base.B2i32(tg == kr)|base.B2i32(gz == kr) != 0 {
		goto fE
	}
	ks = gG
fF:
	bk = dp
	bl = dq
	ay = ks
	bm = dr
g:
	tj = m.G1
	if tj == 0 {
		goto fG
	}
	kt = bk
	ku = bl
	kv = ay
	kw = bm
fH:
	tk = m.G1
	if tk == 0 {
		goto fI
	}
	gH = kt
fJ:
	tm = m.G1
	if base.B2i32(tm == 0)|base.B2i32(gz == 1) != 0 {
		goto fK
	}
fL:
	to = m.G1
	if to == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ty = m.G1
	if ty == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = w
		j = U
		k = L
		l = B
		n = A
		o = r
		p = s
		q = 11
		goto a
	}
	t = kD
	goto bI
fw:
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV - 16
	sW = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(sW)))
	sX = *(*int32)(unsafe.Add(a, uint32(do)))
	sY = *(*int32)(unsafe.Add(a, uint32(do)+8))
	sZ = *(*int32)(unsafe.Add(a, uint32(do)+12))
	s0 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	ae = sX
	H = s0
	kl = sY
	km = sZ
	goto fx
O:
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = kC
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt + 4
	tu = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = ky
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = kz
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = kA
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = kB
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx + 16
	kD = 0
	goto N
fy:
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 - 4
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	gz = s7
	goto fz
fA:
	kn = 2
	bi = kn
	ax = base.B2i32(H == kn)
	goto fB
fC:
	if ax != 0 {
		bk = ae
		bl = H
		ay = bi
		bm = ax
		goto g
	}
	ta = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if ta == 0 {
		kt = ae
		ku = H
		kv = bi
		kw = ax
		goto fH
	}
	gA = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if gA <= ae {
		bk = ae
		bl = H
		ay = bi
		bm = ax
		goto g
	}
	if ae < 0 {
		goto fN
	}
	bj = ae
fO:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if tb&32 == 0 {
		goto fP
	}
	kq = 2
	tc = *(*int32)(unsafe.Add(a, uint32(H+44)))
	gD = *(*int32)(unsafe.Add(a, uint32(tc+bj<<(uint(kq)%32))))
	if gD == -1 {
		bk = bj
		bl = H
		ay = kq
		bm = gD
		goto g
	}
	td = *(*int32)(unsafe.Add(a, uint32(H+48)))
	gE = gD
	gF = td
fQ:
	te = *(*int32)(unsafe.Add(a, uint32(H+12)))
	tf = *(*int32)(unsafe.Add(a, uint32(gF+bj<<2)))
	dp = tf - gE
	dq = te
	gG = gF
	dr = gE
	goto fD
fN:
	gB = ae + gA
	if gB <= 0 {
		bk = gB
		bl = H
		ay = bi
		bm = ax
		goto g
	}
	bj = gB
	goto fO
fP:
	ko = 2
	kp = H + 36
	gC = *(*int32)(unsafe.Add(a, uint32(kp+bj<<(uint(ko)%32))))
	if gC == -1 {
		bk = bj
		bl = H
		ay = ko
		bm = gC
		goto g
	}
	gE = gC
	gF = kp + gA<<2
	goto fQ
fE:
	m.StepsLeft = b - 1
	th = Fn7511(m, dq, dr, dp)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		ky = dp
		kz = dq
		kA = gG
		kB = dr
		kC = 0
		goto O
	}
	ks = th
	goto fF
fG:
	kD = ay
	goto N
fI:
	tl = *(*int32)(unsafe.Add(a, _consts[4]))
	gH = tl
	goto fJ
fK:
	m.StepsLeft = b - 1
	Fn3887(m, gH, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	kx = 1
	tn = m.G1
	if tn == kx {
		ky = gH
		kz = ku
		kA = kv
		kB = kw
		kC = kx
		goto O
	}
	goto fL
fM:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	gI = 0
	tA = m.G1
	if tA == 2 {
		goto fR
	}
	af = 7
	I = z
	kE = gI
	kF = gI
fS:
	tJ = m.G1
	if tJ == 2 {
		goto fT
	}
	gJ = gI
fU:
	tQ = m.G1
	if tQ == 0 {
		goto fV
	}
	bn = kE
	az = kF
fW:
	tR = m.G1
	if tR == 0 {
		goto fX
	}
	du = af
	dv = I
	gQ = bn
	dw = az
fY:
	tY = m.G1
	kK = 0
	if base.B2i32(tY == kK)|base.B2i32(gJ == kK) != 0 {
		goto fZ
	}
	kL = gQ
f0:
	bp = du
	bq = dv
	aA = kL
	br = dw
h:
	t1 = m.G1
	if t1 == 0 {
		goto f1
	}
	kM = bp
	kN = bq
	kO = aA
	kP = br
f2:
	t2 = m.G1
	if t2 == 0 {
		goto f3
	}
	gR = kM
f4:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(gJ == 1) != 0 {
		goto f5
	}
f6:
	t6 = m.G1
	if t6 == 0 {
		goto f7
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ug = m.G1
	if ug == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = w
		j = U
		k = t
		l = B
		n = A
		o = r
		p = s
		q = 12
		goto a
	}
	u = kW
	goto bK
fR:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 16
	tE = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(tE)))
	tF = *(*int32)(unsafe.Add(a, uint32(dt)))
	tG = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	tH = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	tI = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	af = tF
	I = tI
	kE = tG
	kF = tH
	goto fS
Q:
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = kV
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub + 4
	uc = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = kR
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = kS
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = kT
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = kU
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf + 16
	kW = 0
	goto P
fT:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	gJ = tP
	goto fU
fV:
	kG = 2
	bn = kG
	az = base.B2i32(I == kG)
	goto fW
fX:
	if az != 0 {
		bp = af
		bq = I
		aA = bn
		br = az
		goto h
	}
	tS = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if tS == 0 {
		kM = af
		kN = I
		kO = bn
		kP = az
		goto f2
	}
	gK = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if gK <= af {
		bp = af
		bq = I
		aA = bn
		br = az
		goto h
	}
	if af < 0 {
		goto f8
	}
	bo = af
f9:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if tT&32 == 0 {
		goto ga
	}
	kJ = 2
	tU = *(*int32)(unsafe.Add(a, uint32(I+44)))
	gN = *(*int32)(unsafe.Add(a, uint32(tU+bo<<(uint(kJ)%32))))
	if gN == -1 {
		bp = bo
		bq = I
		aA = kJ
		br = gN
		goto h
	}
	tV = *(*int32)(unsafe.Add(a, uint32(I+48)))
	gO = gN
	gP = tV
gb:
	tW = *(*int32)(unsafe.Add(a, uint32(I+12)))
	tX = *(*int32)(unsafe.Add(a, uint32(gP+bo<<2)))
	du = tX - gO
	dv = tW
	gQ = gP
	dw = gO
	goto fY
f8:
	gL = af + gK
	if gL <= 0 {
		bp = gL
		bq = I
		aA = bn
		br = az
		goto h
	}
	bo = gL
	goto f9
ga:
	kH = 2
	kI = I + 36
	gM = *(*int32)(unsafe.Add(a, uint32(kI+bo<<(uint(kH)%32))))
	if gM == -1 {
		bp = bo
		bq = I
		aA = kH
		br = gM
		goto h
	}
	gO = gM
	gP = kI + gK<<2
	goto gb
fZ:
	m.StepsLeft = b - 1
	tZ = Fn7511(m, dv, dw, du)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		kR = du
		kS = dv
		kT = gQ
		kU = dw
		kV = 0
		goto Q
	}
	kL = tZ
	goto f0
f1:
	kW = aA
	goto P
f3:
	t3 = *(*int32)(unsafe.Add(a, _consts[4]))
	gR = t3
	goto f4
f5:
	m.StepsLeft = b - 1
	Fn3887(m, gR, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	kQ = 1
	t5 = m.G1
	if t5 == kQ {
		kR = gR
		kS = kN
		kT = kO
		kU = kP
		kV = kQ
		goto Q
	}
	goto f6
f7:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	gS = 0
	ui = m.G1
	if ui == 2 {
		goto gc
	}
	ag = 8
	J = z
	kX = gS
	kY = gS
gd:
	ur = m.G1
	if ur == 2 {
		goto ge
	}
	gT = gS
gf:
	uy = m.G1
	if uy == 0 {
		goto gg
	}
	bs = kX
	aB = kY
gh:
	uz = m.G1
	if uz == 0 {
		goto gi
	}
	dz = ag
	dA = J
	g0 = bs
	dB = aB
gj:
	uG = m.G1
	k3 = 0
	if base.B2i32(uG == k3)|base.B2i32(gT == k3) != 0 {
		goto gk
	}
	k4 = g0
gl:
	bu = dz
	bv = dA
	aC = k4
	bw = dB
i:
	uJ = m.G1
	if uJ == 0 {
		goto gm
	}
	k5 = bu
	k6 = bv
	k7 = aC
	k8 = bw
gn:
	uK = m.G1
	if uK == 0 {
		goto gp
	}
	g1 = k5
gq:
	uM = m.G1
	if base.B2i32(uM == 0)|base.B2i32(gT == 1) != 0 {
		goto gr
	}
gs:
	uO = m.G1
	if uO == 0 {
		goto gt
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	uY = m.G1
	if uY == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = w
		j = U
		k = t
		l = u
		n = A
		o = r
		p = s
		q = 13
		goto a
	}
	v = lf
	goto bM
gc:
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul - 16
	um = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(um)))
	un = *(*int32)(unsafe.Add(a, uint32(dy)))
	uo = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	up = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	uq = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	ag = un
	J = uq
	kX = uo
	kY = up
	goto gd
S:
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = le
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 4
	uU = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = la
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = lb
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = lc
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = ld
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 16
	lf = 0
	goto R
ge:
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu - 4
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	gT = ux
	goto gf
gg:
	kZ = 2
	bs = kZ
	aB = base.B2i32(J == kZ)
	goto gh
gi:
	if aB != 0 {
		bu = ag
		bv = J
		aC = bs
		bw = aB
		goto i
	}
	uA = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if uA == 0 {
		k5 = ag
		k6 = J
		k7 = bs
		k8 = aB
		goto gn
	}
	gU = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if gU <= ag {
		bu = ag
		bv = J
		aC = bs
		bw = aB
		goto i
	}
	if ag < 0 {
		goto gu
	}
	bt = ag
gv:
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if uB&32 == 0 {
		goto gw
	}
	k2 = 2
	uC = *(*int32)(unsafe.Add(a, uint32(J+44)))
	gX = *(*int32)(unsafe.Add(a, uint32(uC+bt<<(uint(k2)%32))))
	if gX == -1 {
		bu = bt
		bv = J
		aC = k2
		bw = gX
		goto i
	}
	uD = *(*int32)(unsafe.Add(a, uint32(J+48)))
	gY = gX
	gZ = uD
gx:
	uE = *(*int32)(unsafe.Add(a, uint32(J+12)))
	uF = *(*int32)(unsafe.Add(a, uint32(gZ+bt<<2)))
	dz = uF - gY
	dA = uE
	g0 = gZ
	dB = gY
	goto gj
gu:
	gV = ag + gU
	if gV <= 0 {
		bu = gV
		bv = J
		aC = bs
		bw = aB
		goto i
	}
	bt = gV
	goto gv
gw:
	k0 = 2
	k1 = J + 36
	gW = *(*int32)(unsafe.Add(a, uint32(k1+bt<<(uint(k0)%32))))
	if gW == -1 {
		bu = bt
		bv = J
		aC = k0
		bw = gW
		goto i
	}
	gY = gW
	gZ = k1 + gU<<2
	goto gx
gk:
	m.StepsLeft = b - 1
	uH = Fn7511(m, dA, dB, dz)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		la = dz
		lb = dA
		lc = g0
		ld = dB
		le = 0
		goto S
	}
	k4 = uH
	goto gl
gm:
	lf = aC
	goto R
gp:
	uL = *(*int32)(unsafe.Add(a, _consts[4]))
	g1 = uL
	goto gq
gr:
	m.StepsLeft = b - 1
	Fn3887(m, g1, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	k9 = 1
	uN = m.G1
	if uN == k9 {
		la = g1
		lb = k6
		lc = k7
		ld = k8
		le = k9
		goto S
	}
	goto gs
gt:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	g2 = 0
	u0 = m.G1
	if u0 == 2 {
		goto gy
	}
	ah = 9
	K = z
	lg = g2
	lh = g2
gz:
	u9 = m.G1
	if u9 == 2 {
		goto gA
	}
	g3 = g2
gB:
	vg = m.G1
	if vg == 0 {
		goto gC
	}
	bx = lg
	aD = lh
gD:
	vh = m.G1
	if vh == 0 {
		goto gE
	}
	dE = ah
	dF = K
	ha = bx
	dG = aD
gF:
	vo = m.G1
	lm = 0
	if base.B2i32(vo == lm)|base.B2i32(g3 == lm) != 0 {
		goto gG
	}
	ln = ha
gH:
	bz = dE
	bA = dF
	aE = ln
	bB = dG
j:
	vr = m.G1
	if vr == 0 {
		goto gI
	}
	lo = bz
	lp = bA
	lq = aE
	lr = bB
gJ:
	vs = m.G1
	if vs == 0 {
		goto gK
	}
	hb = lo
gL:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(g3 == 1) != 0 {
		goto gM
	}
gN:
	vw = m.G1
	if vw == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	vG = m.G1
	if vG == 1 {
		e = R
		f = Q
		g = z
		h = c
		i = w
		j = U
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 14
		goto a
	}
	x = ly
	goto bO
gy:
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 - 16
	u4 = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(u4)))
	u5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	u6 = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	u7 = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	u8 = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	ah = u5
	K = u8
	lg = u6
	lh = u7
	goto gz
U:
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = lx
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB + 4
	vC = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = lt
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = lu
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = lv
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = lw
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF + 16
	ly = 0
	goto T
gA:
	va = m.G2
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(va))) = vc - 4
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	g3 = vf
	goto gB
gC:
	li = 2
	bx = li
	aD = base.B2i32(K == li)
	goto gD
gE:
	if aD != 0 {
		bz = ah
		bA = K
		aE = bx
		bB = aD
		goto j
	}
	vi = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if vi == 0 {
		lo = ah
		lp = K
		lq = bx
		lr = aD
		goto gJ
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if g4 <= ah {
		bz = ah
		bA = K
		aE = bx
		bB = aD
		goto j
	}
	if ah < 0 {
		goto gP
	}
	by = ah
gQ:
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if vj&32 == 0 {
		goto gR
	}
	ll = 2
	vk = *(*int32)(unsafe.Add(a, uint32(K+44)))
	g7 = *(*int32)(unsafe.Add(a, uint32(vk+by<<(uint(ll)%32))))
	if g7 == -1 {
		bz = by
		bA = K
		aE = ll
		bB = g7
		goto j
	}
	vl = *(*int32)(unsafe.Add(a, uint32(K+48)))
	g8 = g7
	g9 = vl
gS:
	vm = *(*int32)(unsafe.Add(a, uint32(K+12)))
	vn = *(*int32)(unsafe.Add(a, uint32(g9+by<<2)))
	dE = vn - g8
	dF = vm
	ha = g9
	dG = g8
	goto gF
gP:
	g5 = ah + g4
	if g5 <= 0 {
		bz = g5
		bA = K
		aE = bx
		bB = aD
		goto j
	}
	by = g5
	goto gQ
gR:
	lj = 2
	lk = K + 36
	g6 = *(*int32)(unsafe.Add(a, uint32(lk+by<<(uint(lj)%32))))
	if g6 == -1 {
		bz = by
		bA = K
		aE = lj
		bB = g6
		goto j
	}
	g8 = g6
	g9 = lk + g4<<2
	goto gS
gG:
	m.StepsLeft = b - 1
	vp = Fn7511(m, dF, dG, dE)
	a = m.M
	b = m.StepsLeft
	vq = m.G1
	if vq == 1 {
		lt = dE
		lu = dF
		lv = ha
		lw = dG
		lx = 0
		goto U
	}
	ln = vp
	goto gH
gI:
	ly = aE
	goto T
gK:
	vt = *(*int32)(unsafe.Add(a, _consts[4]))
	hb = vt
	goto gL
gM:
	m.StepsLeft = b - 1
	Fn3887(m, hb, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	ls = 1
	vv = m.G1
	if vv == ls {
		lt = hb
		lu = lp
		lv = lq
		lw = lr
		lx = ls
		goto U
	}
	goto gN
gO:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	if R == 2 {
		goto V
	}
	lz = R + 16
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if vI&32 != 0 {
		goto gT
	}
	lA = lz
gU:
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	switch vK - 72 {
	case 0, 32:
		goto V
	default:
	case 5, 37:
		bC = 3735
		goto k
	case 10, 42:
		goto gV
	case 11, 43:
		goto gW
	case 12, 44:
		goto gX
	}
	bC = 1
k:
	vL = *(*int32)(unsafe.Add(a, _consts[5]))
	bD = bC
	b8 = vL
	goto bQ
gV:
	bC = 4037
	goto k
V:
	bC = 3977
	goto k
gT:
	vJ = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = vJ
	goto gU
gW:
	bC = 3851
	goto k
gX:
	bC = 3823
	goto k
bR:
	lB = vM
	goto bS
bT:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(d == 15) != 0 {
		goto gY
	}
	hc = b8
gZ:
	vQ = m.G1
	if vQ == 0 {
		goto g0
	}
g1:
	hd = hc
	goto bU
gY:
	m.StepsLeft = b - 1
	vO = Fn7829(m, 16831398, 4)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		e = bD
		f = b8
		g = x
		h = c
		i = w
		j = U
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 15
		goto a
	}
	hc = vO
	goto gZ
g0:
	*(*int32)(unsafe.Add(a, _consts[5])) = hc
	goto g1
bV:
	m.StepsLeft = b - 1
	vS = Fn7835(m, hd)
	a = m.M
	b = m.StepsLeft
	ak = vS
	goto bW
bX:
	b9 = 0
	vU = m.G1
	if vU == 2 {
		goto g2
	}
	he = U
	bF = 10
	dI = b9
	lC = b9
	dJ = b9
	dK = b9
g3:
	v5 = m.G1
	if v5 == 2 {
		goto g4
	}
	ca = b9
g5:
	wc = m.G1
	if wc == 0 {
		goto g6
	}
	dM = he
	aF = lC
g7:
	we = m.G1
	lD = 0
	if base.B2i32(we == lD)|base.B2i32(ca == lD) != 0 {
		goto g8
	}
	lE = dM
g9:
	wh = m.G1
	if wh == 0 {
		goto ha
	}
	dN = lE
hb:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(ca == 1) != 0 {
		goto hc
	}
hd:
	wl = m.G1
	if wl == 0 {
		goto he
	}
	dO = dN
	dP = dJ
	dQ = dK
hf:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(ca == 2) != 0 {
		goto hg
	}
	cb = dO
hh:
	ws = m.G1
	if ws != 0 {
		goto hi
	}
	hg = base.B2i32(dI == 0)
hj:
	wt = m.G1
	if wt == 0 {
		goto hk
	}
	dR = cb
hl:
	wv = m.G1
	if base.B2i32(wv == 0)|base.B2i32(ca == 3) != 0 {
		goto hm
	}
hn:
	wx = m.G1
	if wx == 0 {
		goto ho
	}
	dS = dR
W:
	wy = m.G1
	if wy == 0 {
		goto hp
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	wI = m.G1
	if wI == 1 {
		e = bD
		f = ak
		g = x
		h = c
		i = w
		j = U
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 16
		goto a
	}
	y = lK
	goto bY
g2:
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX - 24
	vY = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(vY)))
	vZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	v0 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	v1 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	v2 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	v3 = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	v4 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	he = vZ
	bF = v4
	dI = v0
	lC = v1
	dJ = v2
	dK = v3
	goto g3
n:
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = dX
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD + 4
	wE = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dT
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = dW
	wF = m.G2
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wH + 24
	lK = 0
	goto X
g4:
	v6 = m.G2
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = v8 - 4
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	ca = wb
	goto g5
g6:
	wd = m.G0
	dL = wd - 16
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = he
	dM = dL + 12
	aF = dL
	goto g7
g8:
	m.StepsLeft = b - 1
	wf = Fn7496(m, dM)
	a = m.M
	b = m.StepsLeft
	wg = m.G1
	if wg == 1 {
		dT = dM
		dU = bF
		dV = dJ
		dW = dK
		dX = 0
		goto n
	}
	lE = wf
	goto g9
ha:
	wi = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	dN = wi
	goto hb
hc:
	m.StepsLeft = b - 1
	Fn7500(m, dN)
	a = m.M
	b = m.StepsLeft
	lF = 1
	wk = m.G1
	if wk == lF {
		dT = dN
		dU = bF
		dV = dJ
		dW = dK
		dX = lF
		goto n
	}
	goto hd
he:
	hf = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	lG = hf + 16
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+1)))
	if wm&32 != 0 {
		goto hq
	}
	lH = lG
hr:
	if dI != 0 {
		goto hs
	}
	lI = aF + 8
ht:
	wo = *(*int32)(unsafe.Add(a, uint32(hf+12)))
	dO = wo
	dP = lH
	dQ = lI
	goto hf
hq:
	wn = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = wn
	goto hr
hs:
	lI = 0
	goto ht
hg:
	m.StepsLeft = b - 1
	wq = Fn3176(m, dP, dO, dQ, 0, bF, 7)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == 1 {
		dT = dO
		dU = bF
		dV = dP
		dW = dQ
		dX = 2
		goto n
	}
	cb = wq
	goto hh
hi:
	hg = bF
	goto hj
hk:
	if hg != 0 {
		dS = cb
		goto W
	}
	if cb != 2 {
		dS = cb
		goto W
	}
	wu = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	dR = wu
	goto hl
hm:
	m.StepsLeft = b - 1
	Fn3181(m, dR)
	a = m.M
	b = m.StepsLeft
	ww = m.G1
	if ww == 1 {
		dT = dR
		dU = hg
		dV = dP
		dW = dQ
		dX = 3
		goto n
	}
	goto hn
ho:
	base.Wasm_trap_unreachable()
	for {
	}
hp:
	m.G0 = aF + 16
	if dS == 2 {
		goto hu
	}
	lJ = dS
hv:
	lK = lJ
	goto X
hu:
	lJ = 1
	goto hv
bZ:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bD
	goto b0
b1:
	lL = 1
	m.StepsLeft = b - 1
	wL = Fn8516(m, y, 43, lL, Y)
	a = m.M
	b = m.StepsLeft
	wM = m.G1
	if wM == lL {
		e = bD
		f = ak
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 17
		goto a
	}
	dY = wL
	goto b2
b3:
	m.StepsLeft = b - 1
	wO = Fn4667(m, c, ak, dY)
	a = m.M
	b = m.StepsLeft
	wP = m.G1
	if wP == 1 {
		e = dY
		f = ak
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 18
		goto a
	}
	lM = wO
	goto b4
b5:
	wR = *(*int32)(unsafe.Add(a, _consts[6]))
	cc = wR
	goto b6
b7:
	lN = wS
	goto b8
b9:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(d == 19) != 0 {
		goto hw
	}
	hh = cc
hx:
	wW = m.G1
	if wW == 0 {
		goto hy
	}
hz:
	hi = hh
	goto ca
hw:
	m.StepsLeft = b - 1
	wU = Fn7829(m, 16837257, 3)
	a = m.M
	b = m.StepsLeft
	wV = m.G1
	if wV == 1 {
		e = cc
		f = ak
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 19
		goto a
	}
	hh = wU
	goto hx
hy:
	*(*int32)(unsafe.Add(a, _consts[6])) = hh
	goto hz
cb:
	m.StepsLeft = b - 1
	wY = Fn7835(m, hi)
	a = m.M
	b = m.StepsLeft
	cd = wY
	goto cc
cd:
	ce = 0
	w0 = m.G1
	if w0 == 2 {
		goto hA
	}
	hj = r
	bI = 10
	dZ = ce
	lO = ce
	d0 = ce
	d1 = ce
hB:
	xb = m.G1
	if xb == 2 {
		goto hC
	}
	cf = ce
hD:
	xi = m.G1
	if xi == 0 {
		goto hE
	}
	d3 = hj
	aG = lO
hF:
	xk = m.G1
	lP = 0
	if base.B2i32(xk == lP)|base.B2i32(cf == lP) != 0 {
		goto hG
	}
	lQ = d3
hH:
	xn = m.G1
	if xn == 0 {
		goto hI
	}
	d4 = lQ
hJ:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(cf == 1) != 0 {
		goto hK
	}
hL:
	xr = m.G1
	if xr == 0 {
		goto hM
	}
	d5 = d4
	d6 = d0
	d7 = d1
hN:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(cf == 2) != 0 {
		goto hO
	}
	cg = d5
hP:
	xy = m.G1
	if xy != 0 {
		goto hQ
	}
	hl = base.B2i32(dZ == 0)
hR:
	xz = m.G1
	if xz == 0 {
		goto hS
	}
	d8 = cg
hT:
	xB = m.G1
	if base.B2i32(xB == 0)|base.B2i32(cf == 3) != 0 {
		goto hU
	}
hV:
	xD = m.G1
	if xD == 0 {
		goto hW
	}
	d9 = d8
Y:
	xE = m.G1
	if xE == 0 {
		goto hX
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	xO = m.G1
	if xO == 1 {
		e = cd
		f = ak
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 20
		goto a
	}
	bK = lW
	goto ce
hA:
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 - 24
	w4 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(w4)))
	w5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	w6 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	w7 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	w8 = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	w9 = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	xa = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hj = w5
	bI = xa
	dZ = w6
	lO = w7
	d0 = w8
	d1 = w9
	goto hB
o:
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = ee
	xH = m.G2
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xH))) = xJ + 4
	xK = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ea
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = ec
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = ed
	xL = m.G2
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(xL))) = xN + 24
	lW = 0
	goto Z
hC:
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe - 4
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	cf = xh
	goto hD
hE:
	xj = m.G0
	d2 = xj - 16
	m.G0 = d2
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = hj
	d3 = d2 + 12
	aG = d2
	goto hF
hG:
	m.StepsLeft = b - 1
	xl = Fn7496(m, d3)
	a = m.M
	b = m.StepsLeft
	xm = m.G1
	if xm == 1 {
		ea = d3
		eb = bI
		ec = d0
		ed = d1
		ee = 0
		goto o
	}
	lQ = xl
	goto hH
hI:
	xo = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	d4 = xo
	goto hJ
hK:
	m.StepsLeft = b - 1
	Fn7500(m, d4)
	a = m.M
	b = m.StepsLeft
	lR = 1
	xq = m.G1
	if xq == lR {
		ea = d4
		eb = bI
		ec = d0
		ed = d1
		ee = lR
		goto o
	}
	goto hL
hM:
	hk = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	lS = hk + 16
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+1)))
	if xs&32 != 0 {
		goto hY
	}
	lT = lS
hZ:
	if dZ != 0 {
		goto h0
	}
	lU = aG + 8
h1:
	xu = *(*int32)(unsafe.Add(a, uint32(hk+12)))
	d5 = xu
	d6 = lT
	d7 = lU
	goto hN
hY:
	xt = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = xt
	goto hZ
h0:
	lU = 0
	goto h1
hO:
	m.StepsLeft = b - 1
	xw = Fn3176(m, d6, d5, d7, 0, bI, 7)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		ea = d5
		eb = bI
		ec = d6
		ed = d7
		ee = 2
		goto o
	}
	cg = xw
	goto hP
hQ:
	hl = bI
	goto hR
hS:
	if hl != 0 {
		d9 = cg
		goto Y
	}
	if cg != 2 {
		d9 = cg
		goto Y
	}
	xA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	d8 = xA
	goto hT
hU:
	m.StepsLeft = b - 1
	Fn3181(m, d8)
	a = m.M
	b = m.StepsLeft
	xC = m.G1
	if xC == 1 {
		ea = d8
		eb = hl
		ec = d6
		ed = d7
		ee = 3
		goto o
	}
	goto hV
hW:
	base.Wasm_trap_unreachable()
	for {
	}
hX:
	m.G0 = aG + 16
	if d9 == 2 {
		goto h2
	}
	lV = d9
h3:
	lW = lV
	goto Z
h2:
	lV = 1
	goto h3
cf:
	m.StepsLeft = b - 1
	xQ = Fn4667(m, c, cd, bK)
	a = m.M
	b = m.StepsLeft
	xR = m.G1
	if xR == 1 {
		e = cd
		f = bK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 21
		goto a
	}
	lX = xQ
	goto cg
ch:
	xT = *(*int32)(unsafe.Add(a, _consts[7]))
	ch = xT
	goto ci
cj:
	lY = xU
	goto ck
cl:
	xV = m.G1
	if base.B2i32(xV == 0)|base.B2i32(d == 22) != 0 {
		goto h4
	}
	hm = ch
h5:
	xY = m.G1
	if xY == 0 {
		goto h6
	}
h7:
	hn = hm
	goto cm
h4:
	m.StepsLeft = b - 1
	xW = Fn7829(m, 16781452, 4)
	a = m.M
	b = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		e = ch
		f = bK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 22
		goto a
	}
	hm = xW
	goto h5
h6:
	*(*int32)(unsafe.Add(a, _consts[7])) = hm
	goto h7
cn:
	m.StepsLeft = b - 1
	x0 = Fn7835(m, hn)
	a = m.M
	b = m.StepsLeft
	ci = x0
	goto co
cp:
	cj = 0
	x2 = m.G1
	if x2 == 2 {
		goto h8
	}
	ho = s
	bM = 10
	ef = cj
	lZ = cj
	eg = cj
	eh = cj
h9:
	yd = m.G1
	if yd == 2 {
		goto ia
	}
	ck = cj
ib:
	yk = m.G1
	if yk == 0 {
		goto ic
	}
	ej = ho
	aH = lZ
id:
	ym = m.G1
	l1 = 0
	if base.B2i32(ym == l1)|base.B2i32(ck == l1) != 0 {
		goto ie
	}
	l2 = ej
ig:
	yp = m.G1
	if yp == 0 {
		goto ih
	}
	ek = l2
ii:
	yr = m.G1
	if base.B2i32(yr == 0)|base.B2i32(ck == 1) != 0 {
		goto ij
	}
ik:
	yt = m.G1
	if yt == 0 {
		goto il
	}
	el = ek
	em = eg
	en = eh
im:
	yx = m.G1
	if base.B2i32(yx == 0)|base.B2i32(ck == 2) != 0 {
		goto in
	}
	cl = el
io:
	yA = m.G1
	if yA != 0 {
		goto ip
	}
	hq = base.B2i32(ef == 0)
iq:
	yB = m.G1
	if yB == 0 {
		goto ir
	}
	eo = cl
is:
	yD = m.G1
	if base.B2i32(yD == 0)|base.B2i32(ck == 3) != 0 {
		goto it
	}
iu:
	yF = m.G1
	if yF == 0 {
		goto iv
	}
	ep = eo
aa:
	yG = m.G1
	if yG == 0 {
		goto iw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	yQ = m.G1
	if yQ == 1 {
		e = ci
		f = bK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 23
		goto a
	}
	aI = l8
	goto cq
h8:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 24
	x6 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(x6)))
	x7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	x8 = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	x9 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ya = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	yb = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	yc = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ho = x7
	bM = yc
	ef = x8
	lZ = x9
	eg = ya
	eh = yb
	goto h9
p:
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = eu
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL + 4
	yM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = eq
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = es
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = et
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP + 24
	l8 = 0
	goto ab
ia:
	ye = m.G2
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(ye))) = yg - 4
	yh = m.G2
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	ck = yj
	goto ib
ic:
	yl = m.G0
	ei = yl - 16
	m.G0 = ei
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = ho
	ej = ei + 12
	aH = ei
	goto id
ie:
	m.StepsLeft = b - 1
	yn = Fn7496(m, ej)
	a = m.M
	b = m.StepsLeft
	yo = m.G1
	if yo == 1 {
		eq = ej
		er = bM
		es = eg
		et = eh
		eu = 0
		goto p
	}
	l2 = yn
	goto ig
ih:
	yq = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ek = yq
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn7500(m, ek)
	a = m.M
	b = m.StepsLeft
	l3 = 1
	ys = m.G1
	if ys == l3 {
		eq = ek
		er = bM
		es = eg
		et = eh
		eu = l3
		goto p
	}
	goto ik
il:
	hp = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	l4 = hp + 16
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+1)))
	if yu&32 != 0 {
		goto ix
	}
	l5 = l4
iy:
	if ef != 0 {
		goto iz
	}
	l6 = aH + 8
iA:
	yw = *(*int32)(unsafe.Add(a, uint32(hp+12)))
	el = yw
	em = l5
	en = l6
	goto im
ix:
	yv = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = yv
	goto iy
iz:
	l6 = 0
	goto iA
in:
	m.StepsLeft = b - 1
	yy = Fn3176(m, em, el, en, 0, bM, 7)
	a = m.M
	b = m.StepsLeft
	yz = m.G1
	if yz == 1 {
		eq = el
		er = bM
		es = em
		et = en
		eu = 2
		goto p
	}
	cl = yy
	goto io
ip:
	hq = bM
	goto iq
ir:
	if hq != 0 {
		ep = cl
		goto aa
	}
	if cl != 2 {
		ep = cl
		goto aa
	}
	yC = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	eo = yC
	goto is
it:
	m.StepsLeft = b - 1
	Fn3181(m, eo)
	a = m.M
	b = m.StepsLeft
	yE = m.G1
	if yE == 1 {
		eq = eo
		er = hq
		es = em
		et = en
		eu = 3
		goto p
	}
	goto iu
iv:
	base.Wasm_trap_unreachable()
	for {
	}
iw:
	m.G0 = aH + 16
	if ep == 2 {
		goto iB
	}
	l7 = ep
iC:
	l8 = l7
	goto ab
iB:
	l7 = 1
	goto iC
cr:
	m.StepsLeft = b - 1
	yS = Fn4667(m, c, ci, aI)
	a = m.M
	b = m.StepsLeft
	yT = m.G1
	if yT == 1 {
		e = ci
		f = aI
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 24
		goto a
	}
	l9 = yS
	goto cs
ct:
	ev = l9
	goto cu
cv:
	if ev != 0 {
		hG = ev
		bX = aI
		goto C
	}
	yW = *(*int32)(unsafe.Add(a, _consts[8]))
	cm = yW
	goto cw
cx:
	ma = yX
	goto cy
cz:
	yY = m.G1
	if base.B2i32(yY == 0)|base.B2i32(d == 25) != 0 {
		goto iD
	}
	hr = cm
iE:
	y1 = m.G1
	if y1 == 0 {
		goto iF
	}
iG:
	hs = hr
	goto cA
iD:
	m.StepsLeft = b - 1
	yZ = Fn7829(m, 16819813, 4)
	a = m.M
	b = m.StepsLeft
	y0 = m.G1
	if y0 == 1 {
		e = cm
		f = aI
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 25
		goto a
	}
	hr = yZ
	goto iE
iF:
	*(*int32)(unsafe.Add(a, _consts[8])) = hr
	goto iG
cB:
	m.StepsLeft = b - 1
	y3 = Fn7835(m, hs)
	a = m.M
	b = m.StepsLeft
	cn = y3
	goto cC
cD:
	co = 0
	y5 = m.G1
	if y5 == 2 {
		goto iH
	}
	ht = w
	bP = 10
	ew = co
	mb = co
	ex = co
	ey = co
iI:
	zg = m.G1
	if zg == 2 {
		goto iJ
	}
	cp = co
iK:
	zn = m.G1
	if zn == 0 {
		goto iL
	}
	eA = ht
	aJ = mb
iM:
	zp = m.G1
	mc = 0
	if base.B2i32(zp == mc)|base.B2i32(cp == mc) != 0 {
		goto iN
	}
	md = eA
iO:
	zs = m.G1
	if zs == 0 {
		goto iP
	}
	eB = md
iQ:
	zu = m.G1
	if base.B2i32(zu == 0)|base.B2i32(cp == 1) != 0 {
		goto iR
	}
iS:
	zw = m.G1
	if zw == 0 {
		goto iT
	}
	eC = eB
	eD = ex
	eE = ey
iU:
	zA = m.G1
	if base.B2i32(zA == 0)|base.B2i32(cp == 2) != 0 {
		goto iV
	}
	cq = eC
iW:
	zD = m.G1
	if zD != 0 {
		goto iX
	}
	hv = base.B2i32(ew == 0)
iY:
	zE = m.G1
	if zE == 0 {
		goto iZ
	}
	eF = cq
i0:
	zG = m.G1
	if base.B2i32(zG == 0)|base.B2i32(cp == 3) != 0 {
		goto i1
	}
i2:
	zI = m.G1
	if zI == 0 {
		goto i3
	}
	eG = eF
ac:
	zJ = m.G1
	if zJ == 0 {
		goto i4
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	zT = m.G1
	if zT == 1 {
		e = cn
		f = aI
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 26
		goto a
	}
	aK = mj
	goto cE
iH:
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 - 24
	y9 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(y9)))
	za = *(*int32)(unsafe.Add(a, uint32(bO)))
	zb = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	zc = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	zd = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	ze = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	zf = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ht = za
	bP = zf
	ew = zb
	mb = zc
	ex = zd
	ey = ze
	goto iI
q:
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = eL
	zM = m.G2
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zO + 4
	zP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eH
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = eJ
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = eK
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS + 24
	mj = 0
	goto ad
iJ:
	zh = m.G2
	zi = m.G2
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = zj - 4
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	cp = zm
	goto iK
iL:
	zo = m.G0
	ez = zo - 16
	m.G0 = ez
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = ht
	eA = ez + 12
	aJ = ez
	goto iM
iN:
	m.StepsLeft = b - 1
	zq = Fn7496(m, eA)
	a = m.M
	b = m.StepsLeft
	zr = m.G1
	if zr == 1 {
		eH = eA
		eI = bP
		eJ = ex
		eK = ey
		eL = 0
		goto q
	}
	md = zq
	goto iO
iP:
	zt = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	eB = zt
	goto iQ
iR:
	m.StepsLeft = b - 1
	Fn7500(m, eB)
	a = m.M
	b = m.StepsLeft
	me = 1
	zv = m.G1
	if zv == me {
		eH = eB
		eI = bP
		eJ = ex
		eK = ey
		eL = me
		goto q
	}
	goto iS
iT:
	hu = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	mf = hu + 16
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+1)))
	if zx&32 != 0 {
		goto i5
	}
	mg = mf
i6:
	if ew != 0 {
		goto i7
	}
	mh = aJ + 8
i8:
	zz = *(*int32)(unsafe.Add(a, uint32(hu+12)))
	eC = zz
	eD = mg
	eE = mh
	goto iU
i5:
	zy = *(*int32)(unsafe.Add(a, uint32(mf)))
	mg = zy
	goto i6
i7:
	mh = 0
	goto i8
iV:
	m.StepsLeft = b - 1
	zB = Fn3176(m, eD, eC, eE, 0, bP, 7)
	a = m.M
	b = m.StepsLeft
	zC = m.G1
	if zC == 1 {
		eH = eC
		eI = bP
		eJ = eD
		eK = eE
		eL = 2
		goto q
	}
	cq = zB
	goto iW
iX:
	hv = bP
	goto iY
iZ:
	if hv != 0 {
		eG = cq
		goto ac
	}
	if cq != 2 {
		eG = cq
		goto ac
	}
	zF = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	eF = zF
	goto i0
i1:
	m.StepsLeft = b - 1
	Fn3181(m, eF)
	a = m.M
	b = m.StepsLeft
	zH = m.G1
	if zH == 1 {
		eH = eF
		eI = hv
		eJ = eD
		eK = eE
		eL = 3
		goto q
	}
	goto i2
i3:
	base.Wasm_trap_unreachable()
	for {
	}
i4:
	m.G0 = aJ + 16
	if eG == 2 {
		goto i9
	}
	mi = eG
ja:
	mj = mi
	goto ad
i9:
	mi = 1
	goto ja
cF:
	m.StepsLeft = b - 1
	zV = Fn4667(m, c, cn, aK)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == 1 {
		e = cn
		f = aK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 27
		goto a
	}
	mk = zV
	goto cG
cH:
	eM = mk
	goto cI
cJ:
	if eM != 0 {
		mw = eM
		cw = aK
		goto cV
	}
	zZ = *(*int32)(unsafe.Add(a, _consts[9]))
	cr = zZ
	goto cK
cL:
	ml = z0
	goto cM
cN:
	z1 = m.G1
	if base.B2i32(z1 == 0)|base.B2i32(d == 28) != 0 {
		goto jb
	}
	hw = cr
jc:
	z4 = m.G1
	if z4 == 0 {
		goto jd
	}
je:
	hx = hw
	goto cO
jb:
	m.StepsLeft = b - 1
	z2 = Fn7829(m, 16843811, 3)
	a = m.M
	b = m.StepsLeft
	z3 = m.G1
	if z3 == 1 {
		e = cr
		f = aK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 28
		goto a
	}
	hw = z2
	goto jc
jd:
	*(*int32)(unsafe.Add(a, _consts[9])) = hw
	goto je
cP:
	m.StepsLeft = b - 1
	z6 = Fn7835(m, hx)
	a = m.M
	b = m.StepsLeft
	cs = z6
	goto cQ
cR:
	ct = 0
	z8 = m.G1
	if z8 == 2 {
		goto jf
	}
	hy = t
	bS = 10
	eN = ct
	mm = ct
	eO = ct
	eP = ct
jg:
	Aj = m.G1
	if Aj == 2 {
		goto jh
	}
	cu = ct
ji:
	Aq = m.G1
	if Aq == 0 {
		goto jj
	}
	eR = hy
	aL = mm
jk:
	As = m.G1
	mn = 0
	if base.B2i32(As == mn)|base.B2i32(cu == mn) != 0 {
		goto jl
	}
	mo = eR
jm:
	Av = m.G1
	if Av == 0 {
		goto jn
	}
	eS = mo
jo:
	Ax = m.G1
	if base.B2i32(Ax == 0)|base.B2i32(cu == 1) != 0 {
		goto jp
	}
jq:
	Az = m.G1
	if Az == 0 {
		goto jr
	}
	eT = eS
	eU = eO
	eV = eP
js:
	AD = m.G1
	if base.B2i32(AD == 0)|base.B2i32(cu == 2) != 0 {
		goto jt
	}
	cv = eT
ju:
	AG = m.G1
	if AG != 0 {
		goto jv
	}
	hA = base.B2i32(eN == 0)
jw:
	AH = m.G1
	if AH == 0 {
		goto jx
	}
	eW = cv
jy:
	AJ = m.G1
	if base.B2i32(AJ == 0)|base.B2i32(cu == 3) != 0 {
		goto jz
	}
jA:
	AL = m.G1
	if AL == 0 {
		goto jB
	}
	eX = eW
ae:
	AM = m.G1
	if AM == 0 {
		goto jC
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	AW = m.G1
	if AW == 1 {
		e = cs
		f = aK
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 29
		goto a
	}
	e3 = mu
	goto cS
jf:
	z9 = m.G2
	Aa = m.G2
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	*(*int32)(unsafe.Add(a, uint32(z9))) = Ab - 24
	Ac = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(Ac)))
	Ad = *(*int32)(unsafe.Add(a, uint32(bR)))
	Ae = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	Af = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	Ag = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	Ah = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	Ai = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	hy = Ad
	bS = Ai
	eN = Ae
	mm = Af
	eO = Ag
	eP = Ah
	goto jg
r:
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = e2
	AP = m.G2
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	*(*int32)(unsafe.Add(a, uint32(AP))) = AR + 4
	AS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = eY
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = e0
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = e1
	AT = m.G2
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(AT))) = AV + 24
	mu = 0
	goto af
jh:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 4
	An = m.G2
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	cu = Ap
	goto ji
jj:
	Ar = m.G0
	eQ = Ar - 16
	m.G0 = eQ
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = hy
	eR = eQ + 12
	aL = eQ
	goto jk
jl:
	m.StepsLeft = b - 1
	At = Fn7496(m, eR)
	a = m.M
	b = m.StepsLeft
	Au = m.G1
	if Au == 1 {
		eY = eR
		eZ = bS
		e0 = eO
		e1 = eP
		e2 = 0
		goto r
	}
	mo = At
	goto jm
jn:
	Aw = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	eS = Aw
	goto jo
jp:
	m.StepsLeft = b - 1
	Fn7500(m, eS)
	a = m.M
	b = m.StepsLeft
	mp = 1
	Ay = m.G1
	if Ay == mp {
		eY = eS
		eZ = bS
		e0 = eO
		e1 = eP
		e2 = mp
		goto r
	}
	goto jq
jr:
	hz = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	mq = hz + 16
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+1)))
	if AA&32 != 0 {
		goto jD
	}
	mr = mq
jE:
	if eN != 0 {
		goto jF
	}
	ms = aL + 8
jG:
	AC = *(*int32)(unsafe.Add(a, uint32(hz+12)))
	eT = AC
	eU = mr
	eV = ms
	goto js
jD:
	AB = *(*int32)(unsafe.Add(a, uint32(mq)))
	mr = AB
	goto jE
jF:
	ms = 0
	goto jG
jt:
	m.StepsLeft = b - 1
	AE = Fn3176(m, eU, eT, eV, 0, bS, 7)
	a = m.M
	b = m.StepsLeft
	AF = m.G1
	if AF == 1 {
		eY = eT
		eZ = bS
		e0 = eU
		e1 = eV
		e2 = 2
		goto r
	}
	cv = AE
	goto ju
jv:
	hA = bS
	goto jw
jx:
	if hA != 0 {
		eX = cv
		goto ae
	}
	if cv != 2 {
		eX = cv
		goto ae
	}
	AI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	eW = AI
	goto jy
jz:
	m.StepsLeft = b - 1
	Fn3181(m, eW)
	a = m.M
	b = m.StepsLeft
	AK = m.G1
	if AK == 1 {
		eY = eW
		eZ = hA
		e0 = eU
		e1 = eV
		e2 = 3
		goto r
	}
	goto jA
jB:
	base.Wasm_trap_unreachable()
	for {
	}
jC:
	m.G0 = aL + 16
	if eX == 2 {
		goto jH
	}
	mt = eX
jI:
	mu = mt
	goto af
jH:
	mt = 1
	goto jI
cT:
	m.StepsLeft = b - 1
	AY = Fn4667(m, c, cs, e3)
	a = m.M
	b = m.StepsLeft
	AZ = m.G1
	if AZ == 1 {
		e = cs
		f = e3
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 30
		goto a
	}
	mv = AY
	goto cU
cW:
	A1 = base.B2i32(u == 2)
	if u == 2 {
		hG = A1
		bX = cw
		goto C
	}
	A2 = *(*int32)(unsafe.Add(a, _consts[10]))
	cx = A2
	goto cX
cY:
	mx = A3
	goto cZ
c0:
	A4 = m.G1
	if base.B2i32(A4 == 0)|base.B2i32(d == 31) != 0 {
		goto jJ
	}
	hB = cx
jK:
	A7 = m.G1
	if A7 == 0 {
		goto jL
	}
jM:
	hC = hB
	goto c1
jJ:
	m.StepsLeft = b - 1
	A5 = Fn7829(m, 16906490, 3)
	a = m.M
	b = m.StepsLeft
	A6 = m.G1
	if A6 == 1 {
		e = cx
		f = cw
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 31
		goto a
	}
	hB = A5
	goto jK
jL:
	*(*int32)(unsafe.Add(a, _consts[10])) = hB
	goto jM
c2:
	m.StepsLeft = b - 1
	A9 = Fn7835(m, hC)
	a = m.M
	b = m.StepsLeft
	cy = A9
	goto c3
c4:
	cz = 0
	Bb = m.G1
	if Bb == 2 {
		goto jN
	}
	hD = u
	bV = 10
	e4 = cz
	my = cz
	e5 = cz
	e6 = cz
jO:
	Bm = m.G1
	if Bm == 2 {
		goto jP
	}
	cA = cz
jQ:
	Bt = m.G1
	if Bt == 0 {
		goto jR
	}
	e8 = hD
	aM = my
jS:
	Bv = m.G1
	mz = 0
	if base.B2i32(Bv == mz)|base.B2i32(cA == mz) != 0 {
		goto jT
	}
	mA = e8
jU:
	By = m.G1
	if By == 0 {
		goto jV
	}
	e9 = mA
jW:
	BA = m.G1
	if base.B2i32(BA == 0)|base.B2i32(cA == 1) != 0 {
		goto jX
	}
jY:
	BC = m.G1
	if BC == 0 {
		goto jZ
	}
	fa = e9
	fb = e5
	fc = e6
j0:
	BG = m.G1
	if base.B2i32(BG == 0)|base.B2i32(cA == 2) != 0 {
		goto j1
	}
	cB = fa
j2:
	BJ = m.G1
	if BJ != 0 {
		goto j3
	}
	hF = base.B2i32(e4 == 0)
j4:
	BK = m.G1
	if BK == 0 {
		goto j5
	}
	fd = cB
j6:
	BM = m.G1
	if base.B2i32(BM == 0)|base.B2i32(cA == 3) != 0 {
		goto j7
	}
j8:
	BO = m.G1
	if BO == 0 {
		goto j9
	}
	fe = fd
ag:
	BP = m.G1
	if BP == 0 {
		goto ka
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	BZ = m.G1
	if BZ == 1 {
		e = cy
		f = cw
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 32
		goto a
	}
	fk = mG
	goto c5
jN:
	Bc = m.G2
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = Be - 24
	Bf = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(Bf)))
	Bg = *(*int32)(unsafe.Add(a, uint32(bU)))
	Bh = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	Bi = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	Bj = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	Bk = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	Bl = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	hD = Bg
	bV = Bl
	e4 = Bh
	my = Bi
	e5 = Bj
	e6 = Bk
	goto jO
s:
	BQ = m.G2
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	*(*int32)(unsafe.Add(a, uint32(BR))) = fj
	BS = m.G2
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BS))) = BU + 4
	BV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(BV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ff
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = fg
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = fh
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = fi
	BW = m.G2
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	*(*int32)(unsafe.Add(a, uint32(BW))) = BY + 24
	mG = 0
	goto ah
jP:
	Bn = m.G2
	Bo = m.G2
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	*(*int32)(unsafe.Add(a, uint32(Bn))) = Bp - 4
	Bq = m.G2
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	cA = Bs
	goto jQ
jR:
	Bu = m.G0
	e7 = Bu - 16
	m.G0 = e7
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = hD
	e8 = e7 + 12
	aM = e7
	goto jS
jT:
	m.StepsLeft = b - 1
	Bw = Fn7496(m, e8)
	a = m.M
	b = m.StepsLeft
	Bx = m.G1
	if Bx == 1 {
		ff = e8
		fg = bV
		fh = e5
		fi = e6
		fj = 0
		goto s
	}
	mA = Bw
	goto jU
jV:
	Bz = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	e9 = Bz
	goto jW
jX:
	m.StepsLeft = b - 1
	Fn7500(m, e9)
	a = m.M
	b = m.StepsLeft
	mB = 1
	BB = m.G1
	if BB == mB {
		ff = e9
		fg = bV
		fh = e5
		fi = e6
		fj = mB
		goto s
	}
	goto jY
jZ:
	hE = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	mC = hE + 16
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+1)))
	if BD&32 != 0 {
		goto kb
	}
	mD = mC
kc:
	if e4 != 0 {
		goto kd
	}
	mE = aM + 8
ke:
	BF = *(*int32)(unsafe.Add(a, uint32(hE+12)))
	fa = BF
	fb = mD
	fc = mE
	goto j0
kb:
	BE = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = BE
	goto kc
kd:
	mE = 0
	goto ke
j1:
	m.StepsLeft = b - 1
	BH = Fn3176(m, fb, fa, fc, 0, bV, 7)
	a = m.M
	b = m.StepsLeft
	BI = m.G1
	if BI == 1 {
		ff = fa
		fg = bV
		fh = fb
		fi = fc
		fj = 2
		goto s
	}
	cB = BH
	goto j2
j3:
	hF = bV
	goto j4
j5:
	if hF != 0 {
		fe = cB
		goto ag
	}
	if cB != 2 {
		fe = cB
		goto ag
	}
	BL = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	fd = BL
	goto j6
j7:
	m.StepsLeft = b - 1
	Fn3181(m, fd)
	a = m.M
	b = m.StepsLeft
	BN = m.G1
	if BN == 1 {
		ff = fd
		fg = hF
		fh = fb
		fi = fc
		fj = 3
		goto s
	}
	goto j8
j9:
	base.Wasm_trap_unreachable()
	for {
	}
ka:
	m.G0 = aM + 16
	if fe == 2 {
		goto kf
	}
	mF = fe
kg:
	mG = mF
	goto ah
kf:
	mF = 1
	goto kg
c6:
	m.StepsLeft = b - 1
	B1 = Fn4667(m, c, cy, fk)
	a = m.M
	b = m.StepsLeft
	B2 = m.G1
	if B2 == 1 {
		e = cy
		f = fk
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 33
		goto a
	}
	mH = B1
	goto c7
c8:
	fl = hG
	goto c9
da:
	if fl != 0 {
		hN = fl
		b1 = bX
		goto dm
	}
	B5 = *(*int32)(unsafe.Add(a, _consts[11]))
	cC = B5
	goto db
dc:
	mI = B6
	goto dd
de:
	B7 = m.G1
	if base.B2i32(B7 == 0)|base.B2i32(d == 34) != 0 {
		goto kh
	}
	hH = cC
ki:
	Ca = m.G1
	if Ca == 0 {
		goto kj
	}
kk:
	hI = hH
	goto df
kh:
	m.StepsLeft = b - 1
	B8 = Fn7829(m, 16840135, 12)
	a = m.M
	b = m.StepsLeft
	B9 = m.G1
	if B9 == 1 {
		e = cC
		f = bX
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 34
		goto a
	}
	hH = B8
	goto ki
kj:
	*(*int32)(unsafe.Add(a, _consts[11])) = hH
	goto kk
dg:
	m.StepsLeft = b - 1
	Cc = Fn7835(m, hI)
	a = m.M
	b = m.StepsLeft
	cD = Cc
	goto dh
di:
	cE = 0
	Ce = m.G1
	if Ce == 2 {
		goto kl
	}
	bY = v
	hJ = cE
	mJ = cE
	hK = cE
	hL = cE
km:
	Co = m.G1
	if Co == 2 {
		goto kn
	}
	bZ = cE
ko:
	Cv = m.G1
	if Cv == 0 {
		goto kp
	}
	cG = mJ
kq:
	Cx = m.G1
	mL = 0
	if base.B2i32(Cx == mL)|base.B2i32(bZ == mL) != 0 {
		goto kr
	}
	b0 = hK
ks:
	CA = m.G1
	if CA == 0 {
		goto kt
	}
	cH = hJ
ku:
	CC = m.G1
	if cH != 0 {
		goto kv
	}
	mN = 1
kw:
	if mN != 0 {
		goto kx
	}
	cI = cH
ky:
	CH = m.G1
	if CH != 0 {
		goto kz
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	cJ = mP
	mQ = base.B2i32(mP+1073741824 < 0)
kA:
	CI = m.G1
	if mQ|CI == 0 {
		goto kB
	}
	CJ = m.G1
	if base.B2i32(CJ == 0)|base.B2i32(bZ == 2) != 0 {
		goto kC
	}
	mS = cJ
kD:
	fm = mS
kE:
	CM = m.G1
	if CM == 0 {
		goto kF
	}
kG:
	CN = m.G1
	if base.B2i32(CN == 0)|base.B2i32(bZ == 3) != 0 {
		goto kH
	}
	fn = fm
kI:
	CQ = m.G1
	if base.B2i32(CQ == 0)|base.B2i32(bZ == 4) != 0 {
		goto kJ
	}
	mU = fn
kK:
	CT = m.G1
	if CT == 0 {
		goto kL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	C3 = m.G1
	if C3 == 1 {
		e = cD
		f = bX
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 35
		goto a
	}
	fo = mV
	goto dj
kl:
	Cf = m.G2
	Cg = m.G2
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = Ch - 20
	Ci = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(Ci)))
	Cj = *(*int32)(unsafe.Add(a, uint32(cF)))
	Ck = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	Cl = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	Cm = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	Cn = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	bY = Cj
	hJ = Cn
	mJ = Ck
	hK = Cl
	hL = Cm
	goto km
l:
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	*(*int32)(unsafe.Add(a, uint32(CV))) = cN
	CW = m.G2
	CX = m.G2
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	*(*int32)(unsafe.Add(a, uint32(CW))) = CY + 4
	CZ = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(CZ)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cK
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(cO)+16)) = hL
	C0 = m.G2
	C1 = m.G2
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(C0))) = C2 + 20
	mV = 0
	goto ai
kn:
	Cp = m.G2
	Cq = m.G2
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	*(*int32)(unsafe.Add(a, uint32(Cp))) = Cr - 4
	Cs = m.G2
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	bZ = Cu
	goto ko
kp:
	Cw = m.G0
	mK = Cw - 16
	m.G0 = mK
	cG = mK
	goto kq
kr:
	mM = 0
	m.StepsLeft = b - 1
	Cy = Fn3182(m, bY, 10, mM)
	a = m.M
	b = m.StepsLeft
	Cz = m.G1
	if Cz == 1 {
		cK = bY
		cL = hJ
		cM = hK
		cN = mM
		goto l
	}
	b0 = Cy
	goto ks
kt:
	CB = *(*int32)(unsafe.Add(a, _consts[12]))
	cH = CB
	goto ku
kv:
	mN = CC
	goto kw
kx:
	CD = m.G1
	if base.B2i32(CD == 0)|base.B2i32(bZ == 1) != 0 {
		goto kM
	}
	hM = cH
kN:
	CG = m.G1
	if CG == 0 {
		goto kO
	}
kP:
	cI = hM
	goto ky
kM:
	m.StepsLeft = b - 1
	CE = Fn7829(m, 16955461, 2)
	a = m.M
	b = m.StepsLeft
	mO = 1
	CF = m.G1
	if CF == mO {
		cK = bY
		cL = cH
		cM = b0
		cN = mO
		goto l
	}
	hM = CE
	goto kN
kO:
	*(*int32)(unsafe.Add(a, _consts[12])) = hM
	goto kP
kz:
	cJ = bY
	mQ = hL
	goto kA
kB:
	mR = 1
	fm = cJ<<(uint(mR)%32) | mR
	goto kE
kC:
	m.StepsLeft = b - 1
	CK = Fn3164(m, cJ)
	a = m.M
	b = m.StepsLeft
	CL = m.G1
	if CL == 1 {
		cK = cJ
		cL = cI
		cM = b0
		cN = 2
		goto l
	}
	mS = CK
	goto kD
kF:
	*(*int32)(unsafe.Add(a, uint32(cG))) = fm
	goto kG
kH:
	mT = 1
	m.StepsLeft = b - 1
	CO = Fn8516(m, 21, cI, mT, cG)
	a = m.M
	b = m.StepsLeft
	CP = m.G1
	if CP == mT {
		cK = fm
		cL = cI
		cM = b0
		cN = 3
		goto l
	}
	fn = CO
	goto kI
kJ:
	m.StepsLeft = b - 1
	CR = Fn6794(m, b0, fn)
	a = m.M
	b = m.StepsLeft
	CS = m.G1
	if CS == 1 {
		cK = fn
		cL = cI
		cM = b0
		cN = 4
		goto l
	}
	mU = CR
	goto kK
kL:
	m.G0 = cG + 16
	mV = mU
	goto ai
dk:
	m.StepsLeft = b - 1
	C5 = Fn4667(m, c, cD, fo)
	a = m.M
	b = m.StepsLeft
	C6 = m.G1
	if C6 == 1 {
		e = cD
		f = fo
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 36
		goto a
	}
	mW = C5
	goto dl
dn:
	if x == 2 {
		h2 = hN
		h3 = b1
		h4 = x
		fr = c
		h5 = w
		h6 = y
		h7 = t
		h8 = u
		h9 = v
		ia = r
		ib = s
		goto y
	}
	C8 = *(*int32)(unsafe.Add(a, _consts[13]))
	cP = C8
	goto do
dp:
	mX = C9
	goto dq
dr:
	Da = m.G1
	if base.B2i32(Da == 0)|base.B2i32(d == 37) != 0 {
		goto kQ
	}
	hO = cP
kR:
	Dd = m.G1
	if Dd == 0 {
		goto kS
	}
kT:
	hP = hO
	goto ds
kQ:
	m.StepsLeft = b - 1
	Db = Fn7829(m, 16874517, 4)
	a = m.M
	b = m.StepsLeft
	Dc = m.G1
	if Dc == 1 {
		e = cP
		f = b1
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 37
		goto a
	}
	hO = Db
	goto kR
kS:
	*(*int32)(unsafe.Add(a, _consts[13])) = hO
	goto kT
dt:
	m.StepsLeft = b - 1
	Df = Fn7835(m, hP)
	a = m.M
	b = m.StepsLeft
	fp = Df
	goto du
dv:
	m.StepsLeft = b - 1
	Dh = Fn4667(m, c, fp, x)
	a = m.M
	b = m.StepsLeft
	Di = m.G1
	if Di == 1 {
		e = fp
		f = b1
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 38
		goto a
	}
	mY = Dh
	goto dw
dx:
	Dk = *(*int32)(unsafe.Add(a, _consts[14]))
	cQ = Dk
	goto dy
dz:
	mZ = Dl
	goto dA
dB:
	Dm = m.G1
	if base.B2i32(Dm == 0)|base.B2i32(d == 39) != 0 {
		goto kU
	}
	hQ = cQ
kV:
	Dp = m.G1
	if Dp == 0 {
		goto kW
	}
kX:
	hR = hQ
	goto dC
kU:
	m.StepsLeft = b - 1
	Dn = Fn7829(m, 16795408, 6)
	a = m.M
	b = m.StepsLeft
	Do = m.G1
	if Do == 1 {
		e = cQ
		f = b1
		g = x
		h = c
		i = w
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 39
		goto a
	}
	hQ = Dn
	goto kV
kW:
	*(*int32)(unsafe.Add(a, _consts[14])) = hQ
	goto kX
dD:
	m.StepsLeft = b - 1
	Dr = Fn7835(m, hR)
	a = m.M
	b = m.StepsLeft
	b2 = Dr
	al = Y + 28
	aN = Y + 24
	goto dE
dF:
	m.StepsLeft = b - 1
	Dt = Fn410(m, x, al, aN)
	a = m.M
	b = m.StepsLeft
	Du = m.G1
	if Du == 1 {
		e = b2
		f = al
		g = x
		h = c
		i = aN
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 40
		goto a
	}
	b3 = Dt
	goto dG
dH:
	m0 = al
	goto dI
dJ:
	m1 = Dv
	goto dK
dL:
	Dy = m.G1
	if base.B2i32(Dy == 0)|base.B2i32(d == 41) != 0 {
		goto kY
	}
kZ:
	goto dM
kY:
	m2 = 1
	m.StepsLeft = b - 1
	Fn3898(m, m2, 16842953, 0)
	a = m.M
	b = m.StepsLeft
	Dz = m.G1
	if Dz == m2 {
		e = b2
		f = al
		g = b3
		h = c
		i = aN
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 41
		goto a
	}
	goto kZ
dN:
	m.StepsLeft = b - 1
	DB = Fn4667(m, c, b2, b3)
	a = m.M
	b = m.StepsLeft
	DC = m.G1
	if DC == 1 {
		e = b2
		f = al
		g = b3
		h = c
		i = aN
		j = y
		k = t
		l = u
		n = v
		o = r
		p = s
		q = 42
		goto a
	}
	hS = DB
	goto dO
aU:
	m.StepsLeft = b - 1
	DF = Fn430(m, fq)
	a = m.M
	b = m.StepsLeft
	DG = m.G1
	if DG == 1 {
		e = fq
		f = hT
		g = hU
		h = c
		i = hV
		j = hW
		k = hX
		l = hY
		n = hZ
		o = h0
		p = h1
		q = 43
		goto a
	}
	m3 = DF
	goto aV
aW:
	fs = 0
	DI = m.G1
	if DI == 2 {
		goto k0
	}
	ic = fB
	m4 = fs
	m5 = fs
	m6 = fs
k1:
	DR = m.G1
	if DR == 2 {
		goto k2
	}
	m7 = fs
k3:
	DY = m.G1
	if DY == 0 {
		goto k4
	}
	ih = m4
	ii = m5
	ij = m6
k5:
	Ec = m.G1
	na = 0
	if base.B2i32(Ec == na)|base.B2i32(m7 == na) != 0 {
		goto k6
	}
k7:
	Ee = m.G1
	if Ee == 0 {
		goto k8
	}
aj:
	Eo = m.G1
	if Eo == 1 {
		e = h2
		f = h3
		g = h4
		h = fr
		i = h5
		j = h6
		k = h7
		l = h8
		n = h9
		o = ia
		p = ib
		q = 44
		goto a
	}
	goto aX
k0:
	DJ = m.G2
	DK = m.G2
	DL = *(*int32)(unsafe.Add(a, uint32(DK)))
	*(*int32)(unsafe.Add(a, uint32(DJ))) = DL - 16
	DM = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(DM)))
	DN = *(*int32)(unsafe.Add(a, uint32(ft)))
	DO = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	DP = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	DQ = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	ic = DN
	m4 = DO
	m5 = DQ
	m6 = DP
	goto k1
k9:
	Ef = m.G2
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)))
	*(*int32)(unsafe.Add(a, uint32(Eg))) = 0
	Eh = m.G2
	Ei = m.G2
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	*(*int32)(unsafe.Add(a, uint32(Eh))) = Ej + 4
	Ek = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = ic
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = ih
	*(*int32)(unsafe.Add(a, uint32(fv)+8)) = ij
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = ii
	El = m.G2
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	*(*int32)(unsafe.Add(a, uint32(El))) = En + 16
	goto aj
k2:
	DS = m.G2
	DT = m.G2
	DU = *(*int32)(unsafe.Add(a, uint32(DT)))
	*(*int32)(unsafe.Add(a, uint32(DS))) = DU - 4
	DV = m.G2
	DW = *(*int32)(unsafe.Add(a, uint32(DV)))
	DX = *(*int32)(unsafe.Add(a, uint32(DW)))
	m7 = DX
	goto k3
k4:
	DZ = m.G0
	id = DZ - 16
	m.G0 = id
	cR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(id)+12)) = cR
	D0 = *(*int32)(unsafe.Add(a, uint32(cR+8)))
	aO = D0
la:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if D1 != 0 {
		goto lb
	}
lc:
	D3 = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	if D4&2147418113 == 1717960705 {
		goto ld
	}
	m8 = aO + 28
	D7 = *(*int32)(unsafe.Add(a, uint32(cR)))
	D8 = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	if uint32(m8) < uint32(D7+D8<<2) {
		aO = m8
		goto la
	}
	fu = 0
w:
	ih = fu
	ii = cR
	ij = id
	goto k5
le:
	ie = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	if D9&2 != 0 {
		fu = ie
		goto w
	}
	m9 = ie
lf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(m9-4)))
	ig = Ea & -4
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	if Eb&2 == 0 {
		m9 = ig
		goto lf
	}
	fu = ig
	goto w
lb:
	D2 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if D2 != 0 {
		goto le
	}
	goto lc
ld:
	D5 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	D6 = *(*int32)(unsafe.Add(a, uint32(D5+4)))
	fu = D6
	goto w
k6:
	nb = 1
	m.StepsLeft = b - 1
	Fn8544(m, ii, ih, nb, ic)
	a = m.M
	b = m.StepsLeft
	Ed = m.G1
	if Ed == nb {
		goto k9
	}
	goto k7
k8:
	m.G0 = ij + 16
	goto aj
aY:
	m.G0 = Y + 32
	m.StepsLeft = b
	return fr
}
func Fn1516(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aT, bo, bp, bq, br, bs, aU, bt, bu, aV, X, bv, bw, bx, by, bz int32
	var bA, bB, aW, bC, bD, N, Y, O, bE, aX, Z, bF, bG, bH, bI, bJ int32
	var aa, bK, bL, bM, P, aY, aZ, bN, bO, bP, bQ, bR, bS, bT, a0, bU int32
	var a1, Q, n, bV, a2, ab, ac, ad, bW, a3, bX, bY, R, bZ, b0, a4 int32
	var a5, a6, b1, a7, b2, a8, b3, b4, b5, b6, b7, b8, ae, b9, ca, cb int32
	var a9, cc, ba, cd, b, A, f, bb, e, ce, J, bc, cf, cg, af, bd int32
	var K, ch, ci, g, B, ag, ah, ai, aj, ak, C, D, cj, E, F, ck int32
	var cl, o, al, am, an, ao, ap, aq, p, q, cm, r, s, cn, co, S int32
	var ar, as, at, T, U, cp, V, W, cq, cr, h, au, av, aw, ax, ay int32
	var az, aA, aB, i, j, cs, k, l, ct, cu, aC, aD, aE, aF, aG, cv int32
	var aH, aI, cw, cx, t, aJ, aK, aL, aM, aN, aO, u, v, cy, w, x int32
	var cz, cA, d, be, aP, aQ, bf, bg, aR, bh, cB, aS, bi, bj, cC, y int32
	var z, G, H, I, cD, L, bk, cE, cF, cG, cH, cI, cJ, bl, cK, cL int32
	var cM int32
	var bm, cN, bn int64
	aT = 0
	bo = m.G1
	if bo == 2 {
		goto w
	}
	aV = l0
	X = l1
x:
	bv = m.G1
	if bv == 2 {
		goto y
	}
	aW = aT
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	Y = aV
	O = X
B:
	bE = m.G1
	aX = 0
	if base.B2i32(bE == aX)|base.B2i32(aW == aX) != 0 {
		goto C
	}
	ba = O
D:
	cd = m.G1
	if cd == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(aU)))
	bu = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = bt
	X = bu
	goto x
F:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Y
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = O
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	m.StepsLeft = c
	return 0
y:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aW = bB
	goto z
A:
	bD = m.G0
	N = bD - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = X
	Y = N
	O = N + 12
	goto B
C:
	Z = 0
	bF = m.G1
	if bF == 2 {
		goto G
	}
	P = O
	aY = Z
	aZ = Z
H:
	bN = m.G1
	if bN == 2 {
		goto I
	}
	a0 = Z
J:
	bU = m.G1
	if bU == 0 {
		goto K
	}
	Q = aY
	n = aZ
L:
	bV = m.G1
	if bV == 0 {
		goto M
	}
	ad = Q
N:
	bW = m.G1
	a3 = 0
	if base.B2i32(bW == a3)|base.B2i32(a0 == a3) != 0 {
		goto O
	}
	R = n
P:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	a4 = ad
R:
	a5 = a4
	a6 = R
S:
	b1 = m.G1
	if b1 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cc = m.G1
	if cc == 1 {
		goto F
	}
	ba = a9
	goto D
G:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	P = bK
	aY = bM
	aZ = bL
	goto H
U:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = P
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	a9 = 0
	goto o
I:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	a0 = bT
	goto J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = base.B2i32(a1 == 0)
	n = a1
	goto L
M:
	if Q != 0 {
		ac = Q
		goto p
	}
	a2 = n & 3
	if a2 != 0 {
		ac = a2
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if ab&31 == 5 {
		a5 = ab
		a6 = n
		goto S
	}
	ac = ab
p:
	ad = ac
	goto N
O:
	m.StepsLeft = c - 1
	bX = Fn5985(m, n, 5, 16859653, 3377)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto U
	}
	R = bX
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(P))) = R
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	a4 = b0
	goto R
T:
	a7 = a6 + 16
	if a5&8192 != 0 {
		goto V
	}
	a8 = a7
W:
	a9 = a8
	goto o
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = b2
	goto W
E:
	b = ba
	A = 0
	f = aT
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bb = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch e {
	case 0:
		goto q
	default:
	case 9, 10, 12, 13, 32:
		goto Y
	case 34, 39, 96:
		goto Z
	case 40:
		goto aa
	case 41:
		goto ab
	case 45:
		goto ac
	case 47:
		goto ad
	case 59:
		G = b
		H = bb
		I = f
		goto i
	case 91:
		goto ae
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))))
	if cg&70 == 0 {
		y = b
		z = f
		goto d
	}
	af = bb
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = 1
	K = af + bd
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b+af+bd))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[15]))))
	if ci&70 != 0 {
		af = K
		goto af
	}
	g = 2
	switch e - 67 {
	case 0, 32:
		goto ag
	default:
		d = g
	case 2, 34:
		goto ah
	case 17, 49:
		goto ai
	}
a:
	G = b + K - 1
	H = d
	I = f
i:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(A<<3|H)+uint32(_consts[16]))))
	b = G + 1
	A = cD
	f = I
	goto X
r:
	m.G0 = Y + 16
	if bn == 0 {
		goto aj
	}
	bk = 0
ak:
	m.StepsLeft = c
	return bk
l:
	if A != 1 {
		goto al
	}
	bm = 0
am:
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[17]))))
	bn = base.I64_extend_i32_u(L)<<16 | bm | cN<<8 | base.I64_extend_i32_u(base.B2i32(L != 0)|base.B2i32(1 < uint32(A)))
	goto r
an:
	L = 45
	goto l
d:
	G = y
	H = 2
	I = z
	goto i
ac:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cB != 45 {
		y = b
		z = f
		goto d
	}
	aS = b
	bi = 45
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch bi & 255 {
	case 0:
		goto an
	default:
	case 10:
		goto ap
	}
	bj = aS + 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	aS = bj
	bi = cC
	goto ao
ae:
	bg = b
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = bg + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bh != 0 {
		goto ar
	}
	L = 93
	goto l
q:
	if (e|A)&255 != 0 {
		L = e
		goto l
	}
	bn = 16
	goto r
Z:
	be = b
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = be + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if e != aQ {
		goto at
	}
	bf = 0
au:
	if bf != 0 {
		be = aP
		goto as
	}
	if aQ != 0 {
		y = aP
		z = f
		goto d
	}
	goto q
ab:
	y = b
	z = f - 1
	goto d
aa:
	y = b
	z = f + 1
	goto d
ad:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ce != 42 {
		y = b
		z = f
		goto d
	}
	J = b + 3
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J-1))))
	if bc != 42 {
		goto aw
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cf != 47 {
		goto s
	}
	G = J
	H = 1
	I = f
	goto i
Y:
	G = b
	H = 1
	I = f
	goto i
s:
	J = J + 1
	goto av
ax:
	L = 47
	goto l
aw:
	if bc == 0 {
		goto ax
	}
	goto s
ay:
	d = 7
	goto a
t:
	d = 5
	goto a
az:
	d = 6
	goto a
ah:
	switch K - 3 {
	case 0:
		goto aA
	default:
		d = g
		goto a
	case 4:
		goto aB
	}
ai:
	switch K - 4 {
	case 0:
		goto aC
	default:
		d = g
		goto a
	case 3:
		goto aD
	case 5:
		goto aE
	}
ag:
	if K != 6 {
		d = g
		goto a
	}
	if e&223 != 67 {
		goto aF
	}
	B = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ag == B {
		goto aG
	}
	if ag&223 != 82 {
		goto aH
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ah == 0 {
		goto aI
	}
	if ah&223 != 69 {
		goto aJ
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ai == 0 {
		goto aK
	}
	if ai&223 != 65 {
		goto aL
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj == 0 {
		goto aM
	}
	if aj&223 != 84 {
		goto aN
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ak == 0 {
		goto aO
	}
	if ak&223 == 69 {
		goto aP
	}
	C = ak + 17921408
	D = 16869616
j:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = D
	F = cj
k:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[18]))))
	if F != cl {
		d = g
		goto a
	}
	d = 4
	goto a
aF:
	C = e + 17921408
	D = 16869611
	goto j
aG:
	E = 16869612
	F = B
	goto k
aH:
	C = ag + 17921408
	D = 16869612
	goto j
aI:
	E = 16869613
	F = B
	goto k
aJ:
	C = ah + 17921408
	D = 16869613
	goto j
aK:
	E = 16869614
	F = B
	goto k
aL:
	C = ai + 17921408
	D = 16869614
	goto j
aM:
	E = 16869615
	F = B
	goto k
aN:
	C = aj + 17921408
	D = 16869615
	goto j
aO:
	E = 16869616
	F = B
	goto k
aP:
	d = 4
	goto a
aE:
	if e&223 != 84 {
		goto aQ
	}
	h = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if au == h {
		goto aR
	}
	if au&223 != 69 {
		goto aS
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if av == 0 {
		goto aT
	}
	if av&223 != 77 {
		goto aU
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aw == 0 {
		goto aV
	}
	if aw&223 != 80 {
		goto aW
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ax == 0 {
		goto aX
	}
	if ax&223 != 79 {
		goto aY
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ay == 0 {
		goto aZ
	}
	if ay&223 != 82 {
		goto a0
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if az == 0 {
		goto a1
	}
	if az&223 != 65 {
		goto a2
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aA == 0 {
		goto a3
	}
	if aA&223 != 82 {
		goto a4
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aB == 0 {
		goto a5
	}
	if aB&223 == 89 {
		goto t
	}
	i = aB + 17921408
	j = 16779266
b:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = j
	l = cs
c:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[18]))))
	if l != cu {
		d = g
		goto a
	}
	d = 5
	goto a
aC:
	if e&223 != 84 {
		goto a6
	}
	S = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ar == S {
		goto a7
	}
	if ar&223 != 69 {
		goto a8
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if as == 0 {
		goto a9
	}
	if as&223 != 77 {
		goto ba
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if at == 0 {
		goto bb
	}
	if at&223 == 80 {
		goto t
	}
	T = at + 17921408
	U = 16832984
m:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = U
	W = cp
n:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[18]))))
	if W != cr {
		d = g
		goto a
	}
	d = 5
	goto a
aD:
	if e&223 != 84 {
		goto bc
	}
	o = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if al == o {
		goto bd
	}
	if al&223 != 82 {
		goto be
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if am == 0 {
		goto bf
	}
	if am&223 != 73 {
		goto bg
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if an == 0 {
		goto bh
	}
	if an&223 != 71 {
		goto bi
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ao == 0 {
		goto bj
	}
	if ao&223 != 71 {
		goto bk
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ap == 0 {
		goto bl
	}
	if ap&223 != 69 {
		goto bm
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if aq == 0 {
		goto bn
	}
	if aq&223 == 82 {
		goto az
	}
	p = aq + 17921408
	q = 16828564
e:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = q
	s = cm
f:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[18]))))
	if s != co {
		d = g
		goto a
	}
	d = 6
	goto a
bc:
	p = e + 17921408
	q = 16828558
	goto e
bd:
	r = 16828559
	s = o
	goto f
be:
	p = al + 17921408
	q = 16828559
	goto e
bf:
	r = 16828560
	s = o
	goto f
bg:
	p = am + 17921408
	q = 16828560
	goto e
bh:
	r = 16828561
	s = o
	goto f
bi:
	p = an + 17921408
	q = 16828561
	goto e
bj:
	r = 16828562
	s = o
	goto f
bk:
	p = ao + 17921408
	q = 16828562
	goto e
bl:
	r = 16828563
	s = o
	goto f
bm:
	p = ap + 17921408
	q = 16828563
	goto e
bn:
	r = 16828564
	s = o
	goto f
a6:
	T = e + 17921408
	U = 16832981
	goto m
a7:
	V = 16832982
	W = S
	goto n
a8:
	T = ar + 17921408
	U = 16832982
	goto m
a9:
	V = 16832983
	W = S
	goto n
ba:
	T = as + 17921408
	U = 16832983
	goto m
bb:
	V = 16832984
	W = S
	goto n
aQ:
	i = e + 17921408
	j = 16779258
	goto b
aR:
	k = 16779259
	l = h
	goto c
aS:
	i = au + 17921408
	j = 16779259
	goto b
aT:
	k = 16779260
	l = h
	goto c
aU:
	i = av + 17921408
	j = 16779260
	goto b
aV:
	k = 16779261
	l = h
	goto c
aW:
	i = aw + 17921408
	j = 16779261
	goto b
aX:
	k = 16779262
	l = h
	goto c
aY:
	i = ax + 17921408
	j = 16779262
	goto b
aZ:
	k = 16779263
	l = h
	goto c
a0:
	i = ay + 17921408
	j = 16779263
	goto b
a1:
	k = 16779264
	l = h
	goto c
a2:
	i = az + 17921408
	j = 16779264
	goto b
a3:
	k = 16779265
	l = h
	goto c
a4:
	i = aA + 17921408
	j = 16779265
	goto b
a5:
	k = 16779266
	l = h
	goto c
aB:
	if e&223 != 69 {
		goto bo
	}
	t = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aJ == t {
		goto bp
	}
	if aJ&223 != 88 {
		goto bq
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aK == 0 {
		goto br
	}
	if aK&223 != 80 {
		goto bs
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aL == 0 {
		goto bt
	}
	if aL&223 != 76 {
		goto bu
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aM == 0 {
		goto bv
	}
	if aM&223 != 65 {
		goto bw
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if aN == 0 {
		goto bx
	}
	if aN&223 != 73 {
		goto by
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if aO == 0 {
		goto bz
	}
	if aO&223 == 78 {
		goto bA
	}
	u = aO + 17921408
	v = 16844089
g:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = v
	x = cy
h:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[18]))))
	if x != cA {
		d = g
		goto a
	}
bA:
	d = 3
	goto a
aA:
	if e&223 != 69 {
		goto bB
	}
	aC = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aD == aC {
		goto bC
	}
	if aD&223 != 78 {
		goto bD
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aE == 0 {
		goto bE
	}
	if aE&223 == 68 {
		goto ay
	}
	aF = aE + 17921408
	aG = 16891555
u:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aH = aG
	aI = cv
v:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[18]))))
	if aI != cx {
		d = g
		goto a
	}
	d = 7
	goto a
bB:
	aF = e + 17921408
	aG = 16891553
	goto u
bC:
	aH = 16891554
	aI = aC
	goto v
bD:
	aF = aD + 17921408
	aG = 16891554
	goto u
bE:
	aH = 16891555
	aI = aC
	goto v
bo:
	u = e + 17921408
	v = 16844083
	goto g
bp:
	w = 16844084
	x = t
	goto h
bq:
	u = aJ + 17921408
	v = 16844084
	goto g
br:
	w = 16844085
	x = t
	goto h
bs:
	u = aK + 17921408
	v = 16844085
	goto g
bt:
	w = 16844086
	x = t
	goto h
bu:
	u = aL + 17921408
	v = 16844086
	goto g
bv:
	w = 16844087
	x = t
	goto h
bw:
	u = aM + 17921408
	v = 16844087
	goto g
bx:
	w = 16844088
	x = t
	goto h
by:
	u = aN + 17921408
	v = 16844088
	goto g
bz:
	w = 16844089
	x = t
	goto h
at:
	bf = aQ
	goto au
ar:
	if bh != 93 {
		bg = aR
		goto aq
	}
	y = aR
	z = f
	goto d
ap:
	G = aS
	H = 1
	I = f
	goto i
al:
	bm = base.I64_extend_i32_u(f) << 32
	goto am
aj:
	bk = 6
	goto ak
}
func Fn1751(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, kn, ko, kp, kq, kr, B, ks, kt, ku, kv, kw, kx, ky, kz, kA int32
	var kB, kC, kD, bT, a4, aa, fW, bU, bV, fX, dL, ab, ac, fY, ad, kE int32
	var kF, kG, kH, kI, kJ, kK, j, kL, kM, ae, bW, dM, kN, kO, c, a5 int32
	var bX, kP, bY, fZ, f0, f1, f2, bZ, f3, f4, f5, dN, kQ, b0, f6, f7 int32
	var f8, f9, ga, kR, b1, ap, af, b2, O, a6, kS, a7, kT, gb, kU, kV int32
	var kW, kX, kY, b3, kZ, k0, k1, aq, dO, b4, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, gc, lb, lc, a8, ld, gd, le, lf, lg, lh, li, lj, lk int32
	var ll, lm, b5, ln, lo, lp, lq, lr, ge, ls, lt, dP, lu, gf, gg, gh int32
	var gi, gj, lv, gk, gl, lw, b6, aR, b7, lx, a9, ly, lz, lA, lB, lC int32
	var lD, b8, lE, lF, lG, ar, dQ, b9, lH, lI, lJ, lK, lL, lM, lN, lO int32
	var lP, gm, lQ, lR, ba, lS, gn, lT, lU, lV, lW, lX, lY, lZ, l2, l3 int32
	var ca, l4, l5, l6, gp, l7, l8, gq, l9, ma, mb, gr, gs, bb, mc, dR int32
	var dS, md, h, bc, cb, cc, gt, cd, me, mf, ce, mg, gu, gv, gw, gx int32
	var ag, gy, cf, gz, gA, gB, aS, i, as, mh, e, d, bd, mi, gC, dT int32
	var mj, gD, mk, ml, dU, mm, mn, mo, gE, cg, gF, mp, gG, mq, mr, ms int32
	var mt, mu, gH, mv, gI, mw, gJ, gK, mx, my, mz, dV, dW, mA, dX, gL int32
	var dY, mB, gM, gN, dZ, mC, d0, ch, gO, mD, mE, gP, mF, mG, d1, gQ int32
	var mH, mI, mJ, gR, gS, gT, ci, d2, mK, mL, mM, d3, d4, mN, mO, gU int32
	var gV, mP, mQ, gW, d5, gX, mR, d6, d7, mS, mT, d8, mU, mV, cj, ck int32
	var be, gY, gZ, g0, mW, g1, d9, bf, ea, eb, g2, ec, ed, g3, ee, g4 int32
	var bg, g5, g6, g7, mX, ef, eg, bh, mY, eh, mZ, m0, m1, g8, m2, g9 int32
	var ha, hb, m3, cl, bi, P, bj, m4, bk, m5, m6, m7, m8, m9, na, cm int32
	var nb, nc, nd, at, ei, cn, ne, nf, ng, nh, ni, nj, nk, nl, nm, hc int32
	var nn, no, bl, np, hd, nq, nr, ns, nt, nu, nv, nw, nx, ny, co, nz int32
	var nA, nB, nC, nD, he, nE, nF, nG, nH, hf, hg, bm, nI, au, nJ, av int32
	var cp, nK, nL, nM, T, hh, cq, hi, nN, hj, hk, ej, nO, hl, hm, ek int32
	var nP, hn, el, nQ, ho, hp, em, nR, hq, hr, en, nS, hs, eo, nT, ht int32
	var hu, hv, ep, nU, hw, V, W, nV, nW, bn, nX, eq, cr, hx, er, hy int32
	var Q, es, hz, hA, hB, hC, hD, hE, hF, hG, hH, nY, hI, nZ, et, cs int32
	var eu, n0, ev, ct, hJ, hK, ew, aT, ex, bo, hL, ey, hM, hN, cu, cv int32
	var hO, hP, n1, cw, n2, n3, n4, hQ, cx, ez, cy, eA, eB, hR, hS, n5 int32
	var hT, hU, y, cz, eC, eD, A, z, bp, R, n6, hV, hW, n7, cA, aU int32
	var aV, n8, bq, n9, oa, ob, oc, od, oe, cB, of, og, oh, aw, eE, cC int32
	var oi, oj, ok, ol, om, on, oo, op, oq, hX, or, os, br, ot, hY, ou int32
	var ov, ow, ox, oy, oz, oA, oB, oC, cD, oD, oE, oF, oG, oH, hZ, oI int32
	var oJ, h0, h1, cE, U, oK, cF, X, oL, bs, bt, oM, h2, oN, oO, oP int32
	var oQ, oR, cG, oS, oT, oU, oV, eF, eG, cH, h3, oW, oX, oY, oZ, o0 int32
	var o1, o2, h4, o3, o4, eH, eI, o5, h5, o6, o7, o8, o9, pa, pb, pc int32
	var pd, cI, pe, pf, pg, ph, pi, h6, eJ, pj, cJ, pk, bu, bv, pl, h7 int32
	var pm, pn, po, pp, pq, cK, pr, ps, pt, pu, eK, eL, cL, h8, pv, pw int32
	var px, py, pz, pA, pB, h9, pC, pD, eM, eN, pE, ia, pF, pG, pH, pI int32
	var pJ, pK, pL, pM, cM, pN, pO, pP, pQ, pR, ib, ah, pS, cN, pT, ic int32
	var cO, cP, S, pU, id, pV, eO, Y, Z, pW, pX, pY, ie, pZ, p0, cQ int32
	var p1, p2, ig, p3, cR, p4, ih, p5, p6, cS, p7, ii, p8, ij, cT, p9 int32
	var cU, ax, qa, ik, qb, qc, qd, qe, qf, cV, qg, qh, qi, qj, eP, eQ int32
	var cW, il, qk, ql, qm, qn, qo, qp, qq, im, qr, qs, eR, eS, qt, in int32
	var qu, qv, qw, qx, qy, qz, qA, qB, cX, qC, qD, qE, qF, qG, qH, io int32
	var qI, bw, qJ, qK, qL, ip, eT, bx, cY, qM, qN, qO, by, bz, qP, iq int32
	var qQ, qR, qS, qT, qU, cZ, qV, qW, qX, qY, eU, eV, c0, ir, qZ, q0 int32
	var q1, q2, q3, q4, q5, is, q6, q7, eW, eX, q8, it, q9, ra, rb, rc int32
	var rd, re, rf, rg, c1, rh, ri, rj, rk, rl, iu, eY, bA, bB, ai, rm int32
	var c2, rn, ro, bC, bD, rp, iv, rq, rr, rs, rt, ru, c3, rv, rw, rx int32
	var ry, eZ, e0, c4, iw, rz, rA, rB, rC, rD, rE, rF, ix, rG, rH, e1 int32
	var e2, rI, iy, rJ, rK, rL, rM, rN, rO, rP, rQ, c5, rR, rS, rT, rU int32
	var rV, iz, aW, rW, iA, iB, rX, c6, bE, c7, rY, bF, rZ, iC, r0, r1 int32
	var r2, r3, r4, c8, r5, r6, r7, ay, e3, c9, r8, r9, sa, sb, sc, sd int32
	var se, sf, sg, iD, sh, si, bG, sj, iE, sk, sl, sm, sn, so, sp, sq int32
	var sr, ss, da, st, su, sv, sw, sx, iF, sy, sz, iG, sA, iH, iI, sB int32
	var iJ, db, az, sC, dc, iK, iL, bH, sD, sE, sF, dd, sG, iM, sH, sI int32
	var sJ, sK, sL, de, sM, sN, sO, sP, e4, e5, df, iN, sQ, sR, sS, sT int32
	var sU, sV, sW, iO, sX, sY, e6, e7, sZ, iP, s0, s1, s2, s3, s4, s5 int32
	var s6, s7, dg, s8, s9, ta, tb, tc, dh, iQ, iR, iS, iT, iU, iV, td int32
	var iW, iX, te, di, bI, bJ, tf, bK, tg, th, ti, tj, tk, tl, dj, tm int32
	var tn, to, aA, e8, dk, tp, tq, tr, ts, tt, tu, tv, tw, tx, iY, ty int32
	var tz, bL, tA, iZ, tB, tC, tD, tE, tF, tG, tH, tI, tJ, dl, tK, tL int32
	var tM, tN, tO, i0, tP, tQ, i1, tR, i2, F, G, H, I, J, tS, e9 int32
	var fa, fb, fc, tT, K, fd, fe, ff, i3, fg, fh, fi, fj, tU, tV, dm int32
	var tW, dn, tX, i4, do, tY, fk, aX, i5, i6, i7, i8, fl, i9, ja, jb int32
	var fm, jc, jd, tZ, bM, je, dp, dq, t0, t1, t2, t3, t4, t5, dr, t6 int32
	var t7, t8, aB, fn, ds, t9, ua, ub, uc, ud, ue, uf, ug, uh, jf, ui int32
	var uj, bN, uk, jg, ul, um, un, uo, up, uq, ur, us, ut, dt, uu, uv int32
	var uw, ux, aY, aC, aD, aE, aF, aG, aH, aI, aJ, aK, uy, uz, du, uA int32
	var dv, uB, uC, jh, uD, ji, fo, aL, uE, uF, jj, uG, uH, fp, uI, fq int32
	var uJ, uK, uL, uM, uN, dw, uO, uP, uQ, D, jk, jl, uR, uS, uT, uU int32
	var uV, uW, uX, dx, uY, jm, bO, dy, uZ, jn, u0, jo, u1, u2, fr, u3 int32
	var fs, u4, u5, jp, u6, jq, aj, u7, u8, u9, jr, va, vb, vc, vd, ve int32
	var js, jt, vf, vg, vh, ft, fu, vi, vj, vk, vl, vm, vn, dz, vo, vp int32
	var vq, fv, vr, fw, vs, dA, vt, vu, ju, jv, vv, k, l, n, o, p int32
	var q, r, s, t, u, v, vw, vx, vy, vz, vA, vB, C, vC, vD, vE int32
	var jw int32
	var jx, vF, vG, ak, al, vH, jy, fx, vI, jz, fy, jA, jB, fz, dB, bP int64
	var jC, jD, fA, jE, dC, jF, jG, fB, dD, jH, fC, jI, fD, fE, jJ, jK int64
	var jL, aM, aZ, fF, jM, jN, jO, fG, fH, dE, fI, jP, jQ, am, vJ, vK int64
	var vL, vM, jR, jS, jT, dF, jU, fJ, jV, jW, aN, jX, jY, dG, fK, fL int64
	var jZ, fM, a0, fN, aO, j0, j1, a1, f, j2, fO, j3, an, g, vN, j4 int64
	var fP, bQ, dH, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, E, kf, vO int64
	var kg, fQ, kh, dI, a2, bR, vP, bS, vQ, ki, a3, dJ, ao, vR, kj, fR int64
	var vS, kk, fS, L, fT, fU, vT, kl, fV, aP, aQ, vU, km, vV, dK, w int64
	var x int64
	var vW float64
	N = 0
	jx = 0
	kn = m.G1
	if kn == 2 {
		goto ac
	}
	bT = l0
	a4 = l1
	aa = N
	fW = N
	bU = N
	bV = N
	fX = N
	dL = N
	ab = N
	ac = N
	fY = N
	ad = N
	ak = jx
	al = jx
ad:
	kE = m.G1
	if kE == 2 {
		goto ae
	}
	j = N
af:
	kL = m.G1
	if kL == 0 {
		goto ag
	}
	c = fW
	a5 = fX
	bX = fY
ah:
	kP = m.G1
	if kP == 0 {
		goto ai
	}
	f0 = bT
	f1 = dL
aj:
	f2 = f0
	bZ = a4
	f3 = bU
	f4 = bV
	f5 = a5
	dN = f1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = m.G1
	if kQ == 0 {
		goto al
	}
	b1 = f2
	ap = bZ
	af = f3
	b2 = f4
	O = f5
	a6 = dN
am:
	kS = m.G1
	if kS == 0 {
		goto an
	}
	a7 = b1
ao:
	kT = m.G1
	gb = 0
	if base.B2i32(kT == gb)|base.B2i32(j == gb) != 0 {
		goto ap
	}
aq:
	lr = m.G1
	if lr == 0 {
		gi = a7
		gj = a6
		goto ar
	}
	ge = a7
as:
	ls = m.G1
	if ls == 0 {
		goto at
	}
	gg = ge
	gh = a6
au:
	gi = gg
	gj = gh
ar:
	lv = m.G1
	if lv == 0 {
		goto av
	}
	b6 = gi
	aR = b2
	b7 = gj
aw:
	lx = m.G1
	if lx == 0 {
		goto ax
	}
	a9 = b6
ay:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(j == 1) != 0 {
		goto az
	}
aA:
	l8 = m.G1
	if l8 == 0 {
		bb = a9
		goto x
	}
	gq = a9
aB:
	l9 = m.G1
	if l9 == 0 {
		goto aC
	}
	gs = gq
aD:
	bb = gs
x:
	mc = m.G1
	if mc == 0 {
		goto aE
	}
	dS = b7
aF:
	md = m.G1
	if md == 0 {
		aY = bb
		aC = ap
		aD = aa
		aE = af
		aF = aR
		aG = O
		aH = dS
		aI = ab
		aJ = ac
		aK = ad
		aP = ak
		aQ = al
		goto h
	}
	h = bb
	bc = ap
	cb = af
	cc = aR
	gt = O
	cd = dS
aG:
	me = m.G1
	if me == 0 {
		goto aH
	}
	ce = gt
aI:
	mg = m.G1
	if mg == 0 {
		goto aJ
	}
	gw = ce
	gx = ac
aK:
	ag = bc
	gy = aa
	cf = cb
	gz = cc
	gA = gw
	gB = cd
	aS = ab
	i = gx
	as = ad
	jA = ak
	jB = al
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mh = m.G1
	if mh == 0 {
		goto aM
	}
	cl = gy
	bi = gz
	P = gA
	bj = gB
	an = jA
	g = jB
aN:
	m4 = m.G1
	if m4 == 0 {
		goto aO
	}
	bk = cl
aP:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(j == 2) != 0 {
		goto aQ
	}
aR:
	nD = m.G1
	if nD == 0 {
		bm = bk
		goto p
	}
	he = bk
aS:
	nE = m.G1
	if nE == 0 {
		goto aT
	}
	hg = he
aU:
	bm = hg
p:
	nI = m.G1
	if nI == 0 {
		goto aV
	}
	y = ag
	cz = bm
	eC = cf
	eD = bi
	A = P
	z = bj
	bp = aS
	R = as
aW:
	n6 = m.G1
	if n6 == 0 {
		goto aX
	}
	cA = cz
	aU = eC
	aV = eD
aY:
	n8 = m.G1
	if n8 == 0 {
		goto aZ
	}
	bq = cA
a0:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(j == 3) != 0 {
		goto a1
	}
a2:
	oH = m.G1
	if oH == 0 {
		F = bq
		G = aU
		H = aV
		I = bp
		J = R
		L = an
		goto e
	}
	hZ = bq
a3:
	oI = m.G1
	if oI == 0 {
		goto a4
	}
	h1 = hZ
	cE = aU
	U = aV
a5:
	oK = m.G1
	if oK == 0 {
		goto a6
	}
	cF = h1
	X = bp
a7:
	oL = m.G1
	if oL == 0 {
		goto a8
	}
	bs = cF
	bt = cE
	dI = an
a9:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(j == 4) != 0 {
		goto ba
	}
bb:
	pi = m.G1
	if pi == 0 {
		F = bs
		G = bt
		H = U
		I = X
		J = R
		L = dI
		goto e
	}
	h6 = bs
	eJ = bt
	a2 = dI
bc:
	pj = m.G1
	if pj != 0 {
		goto bd
	}
	cJ = base.B2i32(U&8 == 0)
be:
	pk = m.G1
	if pk == 0 {
		goto bf
	}
	bu = cJ
	bv = eJ
bg:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(j == 5) != 0 {
		goto bh
	}
bi:
	pR = m.G1
	if pR == 0 {
		F = bu
		G = bv
		H = U
		I = X
		J = R
		L = a2
		goto e
	}
	ib = bu
	ah = bv
bj:
	pS = m.G1
	if pS != 0 {
		goto bk
	}
	cN = base.B2i32(U&2 == 0)
bl:
	pT = m.G1
	if pT == 0 {
		goto bm
	}
	cO = cN
	cP = U
	S = X
bn:
	pU = m.G1
	if pU == 0 {
		goto bo
	}
	eO = cO
	Y = cP
	Z = R
	bS = a2
bp:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(j == 6) != 0 {
		goto bq
	}
	ie = eO
br:
	pZ = m.G1
	if pZ == 0 {
		goto bs
	}
	cQ = ie
bt:
	p1 = m.G1
	if p1 == 0 {
		goto bu
	}
	cR = cQ
bv:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(j == 7) != 0 {
		goto bw
	}
	cS = cR
bx:
	p7 = m.G1
	if p7 == 0 {
		goto by
	}
	ij = cS
bz:
	cT = ij
q:
	p9 = m.G1
	if p9 == 0 {
		goto bA
	}
	cU = cT
	ax = ah
	a3 = bS
bB:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(j == 8) != 0 {
		goto bC
	}
bD:
	qG = m.G1
	if qG == 0 {
		goto bE
	}
	bw = cU
bF:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(j == 9) != 0 {
		goto bG
	}
bH:
	qL = m.G1
	if qL == 0 {
		F = bw
		G = ax
		H = Y
		I = S
		J = Z
		L = a3
		goto e
	}
	ip = bw
	eT = ax
	bx = Y
	cY = Z
	dJ = a3
bI:
	qM = m.G1
	if qM == 0 {
		goto bJ
	}
	by = ip
	bz = eT
bK:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(j == 10) != 0 {
		goto bL
	}
bM:
	rl = m.G1
	if rl == 0 {
		F = by
		G = bz
		H = bx
		I = S
		J = cY
		L = dJ
		goto e
	}
	iu = by
	eY = bz
	bA = bx
	bB = S
	ai = cY
	ao = dJ
bN:
	rm = m.G1
	if rm != 0 {
		goto bO
	}
	c2 = base.B2i32(bA&1024 == 0)
bP:
	rn = m.G1
	if rn == 0 {
		goto bQ
	}
	bC = c2
	bD = eY
bR:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(j == 11) != 0 {
		goto bS
	}
bT:
	rV = m.G1
	if rV == 0 {
		F = bC
		G = bD
		H = bA
		I = bB
		J = ai
		L = ao
		goto e
	}
	iz = bC
	aW = bD
bU:
	rW = m.G1
	if rW == 0 {
		goto bV
	}
	c6 = iz
	bE = bA
	c7 = bB
bW:
	rY = m.G1
	if rY == 0 {
		goto bX
	}
	bF = c6
bY:
	rZ = m.G1
	if base.B2i32(rZ == 0)|base.B2i32(j == 12) != 0 {
		goto bZ
	}
b0:
	sx = m.G1
	if sx == 0 {
		iI = bF
		goto b1
	}
	iF = bF
b2:
	sy = m.G1
	if sy == 0 {
		goto b3
	}
	iH = iF
b4:
	iI = iH
b1:
	sB = m.G1
	if sB == 0 {
		goto b5
	}
	db = iI
	az = c7
b6:
	sC = m.G1
	if sC == 0 {
		goto b7
	}
	dc = aW
	iK = bE
b8:
	iL = db
	bH = iK
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sD = m.G1
	if sD == 0 {
		goto ca
	}
	dd = iL
cb:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(j == 13) != 0 {
		goto cc
	}
cd:
	tc = m.G1
	if tc == 0 {
		goto ce
	}
	iR = dd
	iS = bH
cf:
	iT = iR
	iU = dc
	iV = iS
cg:
	td = m.G1
	if td == 0 {
		goto ch
	}
	di = iT
	bI = iU
	bJ = iV
ci:
	tf = m.G1
	if tf == 0 {
		goto cj
	}
	bK = di
ck:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(j == 14) != 0 {
		goto cl
	}
cm:
	tO = m.G1
	if tO == 0 {
		F = bK
		G = bI
		H = bJ
		I = az
		J = ai
		L = ao
		goto e
	}
	i0 = bK
cn:
	tP = m.G1
	if tP == 0 {
		goto co
	}
	i2 = i0
cp:
	F = i2
	G = bI
	H = bJ
	I = az
	J = ai
	L = ao
e:
	tS = m.G1
	if tS == 0 {
		goto cq
	}
	fb = A
	fc = i
cr:
	tT = m.G1
	if tT == 0 {
		aY = h
		aC = y
		aD = F
		aE = G
		aF = H
		aG = fb
		aH = z
		aI = I
		aJ = fc
		aK = J
		aP = L
		aQ = g
		goto h
	}
	K = y
	fd = F
	fe = G
	ff = H
	i3 = fb
	fg = z
	fh = I
	fi = fc
	fj = J
	fT = L
	fU = g
cs:
	tU = m.G1
	if tU == 0 {
		goto ct
	}
	dp = h
	dq = i3
cu:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(j == 15) != 0 {
		goto cv
	}
cw:
	aY = dp
	aC = K
	aD = fd
	aE = fe
	aF = ff
	aG = dq
	aH = fg
	aI = fh
	aJ = fi
	aK = fj
	aP = fT
	aQ = fU
h:
	uy = m.G1
	if uy == 0 {
		goto cx
	}
	du = aY
cy:
	uA = m.G1
	if uA == 0 {
		goto cz
	}
	dv = du
cA:
	uB = m.G1
	if base.B2i32(uB == 0)|base.B2i32(j == 16) != 0 {
		goto cB
	}
cC:
	jh = dv
cD:
	uD = m.G1
	if uD == 0 {
		goto cE
	}
	fo = jh
	aL = aC
cF:
	uE = m.G1
	if uE == 0 {
		goto cG
	}
	fp = fo
cH:
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(j == 17) != 0 {
		goto cI
	}
	fw = aL
cJ:
	vs = m.G1
	if vs == 0 {
		jv = fw
		goto cK
	}
	dA = fw
r:
	vt = m.G1
	if vt == 0 {
		goto cL
	}
	ju = dA
cM:
	jv = ju
cK:
	vv = m.G1
	if vv == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + -64
	kr = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(B)))
	kt = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(B)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(B)+16))
	kw = *(*int32)(unsafe.Add(a, uint32(B)+20))
	kx = *(*int32)(unsafe.Add(a, uint32(B)+24))
	ky = *(*int32)(unsafe.Add(a, uint32(B)+28))
	kz = *(*int32)(unsafe.Add(a, uint32(B)+32))
	vF = *(*int64)(unsafe.Add(a, uint32(B)+36))
	vG = *(*int64)(unsafe.Add(a, uint32(B)+44))
	kA = *(*int32)(unsafe.Add(a, uint32(B)+52))
	kB = *(*int32)(unsafe.Add(a, uint32(B)+56))
	kC = *(*int32)(unsafe.Add(a, uint32(B)+60))
	kD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bT = ks
	a4 = kD
	aa = ku
	fW = kt
	bU = kv
	bV = kw
	fX = kx
	dL = ky
	ab = kz
	ac = kA
	fY = kB
	ad = kC
	ak = vF
	al = vG
	goto ad
b:
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = v
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA + 4
	vB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(C)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(C)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = bX
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = u
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - -64
	m.StepsLeft = b
	return 0
ae:
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH - 4
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	j = kK
	goto af
ag:
	kM = m.G0
	ae = kM - 160
	m.G0 = ae
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+152)) = bW
	*(*uint16)(unsafe.Add(a, uint32(ae)+148)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(ae)+144)) = bW
	*(*int32)(unsafe.Add(a, uint32(ae)+136)) = bW
	*(*int64)(unsafe.Add(a, uint32(ae)+128)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(bT)))
	kN = *(*int32)(unsafe.Add(a, uint32(dM)+128))
	*(*int32)(unsafe.Add(a, uint32(ae)+140)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(dM)+220))
	c = ae
	a5 = base.B2i32(kO < 2)
	bX = dM
	goto ah
ai:
	if a5 != 0 {
		h = bT
		bc = a4
		cb = bU
		cc = bV
		gt = a5
		cd = dL
		goto aG
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	fZ = base.B2i32(bY == 0)
	if bY == 0 {
		aY = fZ
		aC = a4
		aD = aa
		aE = bU
		aF = bV
		aG = a5
		aH = bY
		aI = ab
		aJ = ac
		aK = ad
		aP = ak
		aQ = al
		goto h
	}
	f0 = fZ
	f1 = bY
	goto aj
al:
	b0 = 1
	f6 = dN
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = bZ + b0
	if f6&255 == 10 {
		goto cP
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	if f8 != 0 {
		b0 = b0 + 1
		f6 = f8
		goto cO
	}
cP:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ga = f9 + 3
	kR = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b1 = base.B2i32(uint32(ga) < uint32(kR))
	ap = f7
	af = bZ
	b2 = ga
	O = b0
	a6 = f9
	goto am
an:
	if b1 != 0 {
		ge = b1
		goto as
	}
	a7 = c + 128
	goto ao
ap:
	kU = m.G1
	if kU == 2 {
		goto cQ
	}
	aq = a7
	dO = 16990320
	b4 = 3
	jy = 0
cR:
	k2 = m.G1
	if k2 != 0 {
		goto cS
	}
	fx = base.I64_extend_i32_s(b4)
cT:
	k3 = m.G1
	k4 = m.G1
	if k4 == 2 {
		goto cU
	}
	gc = 0
cV:
	if base.B2i32(k3 == 0)|base.B2i32(gc == 0) != 0 {
		goto cW
	}
	a8 = b4
cX:
	ld = m.G1
	gd = 0
	if base.B2i32(ld == gd)&base.B2i32(gd < a8) != 0 {
		goto cY
	}
y:
	lq = m.G1
	if lq == 1 {
		k = a7
		l = ap
		n = aa
		o = af
		p = b2
		q = O
		r = a6
		s = ab
		t = ac
		u = ad
		w = ak
		x = al
		v = 0
		goto b
	}
	goto aq
cQ:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 20
	kY = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(kY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	k0 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	vH = *(*int64)(unsafe.Add(a, uint32(b3)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aq = kZ
	dO = k1
	b4 = k0
	jy = vH
	goto cR
cZ:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = 0
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aq
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(b5)+12)) = fx
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 20
	goto y
cS:
	fx = jy
	goto cT
cU:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	gc = la
	goto cV
cW:
	m.StepsLeft = b - 1
	lb = Fn1597(m, aq, fx)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto cZ
	}
	a8 = lb
	goto cX
cY:
	if a8 != 0 {
		goto c0
	}
c1:
	lg = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = a8 + lg
	goto y
c0:
	le = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	base.MemoryCopy(m, le+lf, dO, a8)
	goto c1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = b2
	lt = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dP = a6 + lt
	lu = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(dP)+2)) = uint8(lu)
	gf = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(dP))) = uint16(gf)
	gg = gf
	gh = dP
	goto au
av:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+144))
	gl = gk + O
	lw = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b6 = base.B2i32(uint32(gl) < uint32(lw))
	aR = gk
	b7 = gl
	goto aw
ax:
	if b6 != 0 {
		gq = b6
		goto aB
	}
	a9 = c + 128
	goto ay
az:
	lz = m.G1
	if lz == 2 {
		goto c2
	}
	ar = a9
	dQ = af
	b9 = O
	jz = 0
c3:
	lH = m.G1
	if lH != 0 {
		goto c4
	}
	fy = base.I64_extend_i32_s(b9)
c5:
	lI = m.G1
	lJ = m.G1
	if lJ == 2 {
		goto c6
	}
	gm = 0
c7:
	if base.B2i32(lI == 0)|base.B2i32(gm == 0) != 0 {
		goto c8
	}
	ba = b9
c9:
	lS = m.G1
	gn = 0
	if base.B2i32(lS == gn)&base.B2i32(gn < ba) != 0 {
		goto da
	}
z:
	gp = 1
	l7 = m.G1
	if l7 == gp {
		k = a9
		l = ap
		n = aa
		o = af
		p = aR
		q = O
		r = b7
		s = ab
		t = ac
		u = ad
		w = ak
		x = al
		v = gp
		goto b
	}
	goto aA
c2:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 20
	lD = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(b8)))
	lF = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	vI = *(*int64)(unsafe.Add(a, uint32(b8)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	ar = lE
	dQ = lG
	b9 = lF
	jz = vI
	goto c3
db:
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = 0
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 + 4
	l3 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ar
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(ca)+12)) = fy
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 20
	goto z
c4:
	fy = jz
	goto c5
c6:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 4
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	gm = lP
	goto c7
c8:
	m.StepsLeft = b - 1
	lQ = Fn1597(m, ar, fy)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		goto db
	}
	ba = lQ
	goto c9
da:
	if ba != 0 {
		goto dc
	}
dd:
	lV = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = ba + lV
	goto z
dc:
	lT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	base.MemoryCopy(m, lT+lU, dQ, ba)
	goto dd
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = b7
	ma = base.B2i32(O == 0)
	if O == 0 {
		bb = ma
		goto x
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+132))
	gr = aR + mb
	base.MemoryCopy(m, gr, af, O)
	gs = gr
	goto aD
aE:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dR != 0 {
		f2 = bb
		bZ = ap
		f3 = af
		f4 = aR
		f5 = O
		dN = dR
		goto ak
	}
	dS = dR
	goto aF
aH:
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	ce = base.B2i32(mf == 0)
	goto aI
aJ:
	if ce != 0 {
		K = bc
		fd = aa
		fe = cb
		ff = cc
		i3 = ce
		fg = cd
		fh = ab
		fi = ac
		fj = ad
		fT = ak
		fU = al
		goto cs
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	gv = base.B2i32(gu == 0)
	if gu == 0 {
		aY = h
		aC = bc
		aD = aa
		aE = cb
		aF = cc
		aG = gv
		aH = cd
		aI = ab
		aJ = ac
		aK = ad
		aP = ak
		aQ = al
		goto h
	}
	gw = gv
	gx = 1
	goto aK
aM:
	e = ag
	fz = 0
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = c + 156
	dB = 0
	bP = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[21]))))
	switch mi {
	case 0:
		goto df
	case 1:
		goto dg
	case 2, 27:
		aN = bP
		goto g
	case 3:
		goto A
	case 4, 5:
		goto dh
	case 6:
		goto di
	case 7:
		goto dj
	case 8:
		goto dk
	case 9:
		goto dl
	case 10:
		goto dm
	case 11:
		goto dn
	case 12:
		goto do
	case 13:
		goto dp
	case 14:
		goto dq
	case 15:
		goto dr
	case 16:
		goto ds
	case 17:
		goto dt
	case 18:
		goto du
	case 19:
		goto dv
	case 20:
		goto dw
	case 21:
		goto dx
	case 22:
		goto dy
	case 23:
		goto dz
	case 24:
		goto dA
	case 25:
		goto dB
	case 26:
		goto dC
	default:
	case 29:
		goto dD
	case 30:
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
c:
	a1 = 1
i:
	f = a1
a:
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if m1 == 157 {
		fO = fz
		j3 = f
		goto dF
	}
	j2 = fz + f
	g8 = e + base.I32_wrap_i64(f)
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(g8))))
	if m2 != 0 {
		e = g8
		fz = j2
		goto de
	}
	fO = j2
	j3 = 0
dF:
	g9 = base.I32_wrap_i64(fO)
	ha = *(*int32)(unsafe.Add(a, uint32(c)+144))
	hb = g9 + ha
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cl = base.B2i32(uint32(hb) < uint32(m3))
	bi = ha
	P = g9
	bj = hb
	an = fO
	g = j3
	goto aN
j:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(bh&255)+uint32(_consts[15]))))
	if mY&70 == 0 {
		a1 = aO
		goto i
	}
	eh = base.I32_wrap_i64(aO) + e + 1
	j0 = aO
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	j1 = j0 + 1
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ)+uint32(_consts[15]))))
	if m0&70 != 0 {
		eh = eh + 1
		j0 = j1
		goto dG
	}
	a1 = j1
	goto i
s:
	cj = 0
	ck = gK
	be = gJ
	dG = dB
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ck-58)&255) <= 245 {
		goto dI
	}
	g0 = be
dJ:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(cj+(e+1)))))
	cj = cj + 1
	ck = mW
	be = g0
	dG = dG + 1
	goto dH
g:
	d8 = e + base.I32_wrap_i64(aN)
	jX = aN - 1
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = jX + 1
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU)+uint32(_consts[15]))))
	if mV&70 != 0 {
		d8 = d8 + 1
		jX = jY
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	f = jY
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto c
dD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	f = 0
	goto a
dE:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mS != 187 {
		aN = bP
		goto g
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if mT != 191 {
		aN = bP
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	f = 3
	goto a
df:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mQ != 39 {
		aN = bP
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	gW = e + 1
	jT = 1
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = jT + 1
	d5 = gW + 1
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+uint32(_consts[15]))))
	if mR&8 != 0 {
		gW = d5
		jT = dF
		goto dL
	}
	if gX == 39 {
		goto dM
	}
dN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	d6 = d5
	fJ = dF
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if d7 == 0 {
		goto C
	}
	if d7 == 39 {
		goto C
	}
	d6 = d6 + 1
	fJ = fJ + 1
	goto dO
dg:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[21]))))
	if 2 < uint32(mG) {
		aN = bP
		goto g
	}
	d1 = e + 2
	jQ = 1
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = jQ + 1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+uint32(_consts[21]))))
	if uint32(mH) < 3 {
		d1 = d1 + 1
		jQ = am
		goto dP
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+uint32(_consts[15]))))
	if mI&70 != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(am)-1))))
	vJ = int64(*(*uint8)(unsafe.Add(a, uint32(mJ)+uint32(_consts[18]))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	vK = int64(*(*uint8)(unsafe.Add(a, uint32(gR)+uint32(_consts[18]))))
	vL = base.I64_rem_s(am^(vJ*3^vK<<2), int64(127))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(vL))+uint32(_consts[22]))))
	if gS != 0 {
		goto dR
	}
D:
	f = am
	goto a
dh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gM == 0 {
		goto dS
	}
	gN = gM
	aM = 1
	aZ = dB
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = gN & 255
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[15]))))
	if mC&70 != 0 {
		goto dU
	}
	if dZ != 40 {
		goto E
	}
	if aZ <= 0 {
		goto E
	}
	d0 = e + base.I32_wrap_i64(aM) + 1
	fF = aM + 1
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if ch == 0 {
		goto dW
	}
	jM = fF + 1
	if ch != 41 {
		goto dX
	}
dY:
	if ch == 41 {
		a1 = jM
		goto i
	}
dW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	f = fF
	goto a
di:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dY = e + 1
	jK = dB
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = jK + 1
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if 246 <= uint32((mB-58)&255) {
		dY = dY + 1
		jK = jL
		goto dZ
	}
	a1 = jL
	goto i
d0:
	dX = e + 1
	fE = 1
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if gL == 0 {
		goto d2
	}
	jJ = fE + 1
	if gL != 93 {
		dX = dX + 1
		fE = jJ
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	f = jJ
	goto a
A:
	gJ = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = gJ
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gK != 48 {
		goto s
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mx|32 != 120 {
		goto s
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(my)+uint32(_consts[15]))))
	if mz&8 == 0 {
		goto s
	}
	dV = e + 3
	fD = 3
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[15]))))
	if mA&8 == 0 {
		goto d4
	}
d5:
	dV = dV + 1
	fD = fD + 1
	goto d3
dC:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 245 < uint32((mw-58)&255) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto c
d6:
	if bd == 39 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	f = dD
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	f = jI
	goto a
d8:
	gH = gC
	fB = 1
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd == gH&255 {
		goto ea
	}
	jH = fB
eb:
	fC = jH + 1
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(fC)))))
	if gI != 0 {
		gH = gI
		fB = fC
		goto d9
	}
	jI = fC
	goto F
dB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto c
dA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto c
dz:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto c
dm:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mu != 124 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	f = 2
	goto a
dr:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mt != 61 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	f = 2
	goto a
dp:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch ms - 61 {
	case 0:
		goto ee
	case 1:
		goto ef
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto c
do:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch mr - 60 {
	case 0:
		goto eg
	case 1:
		goto eh
	case 2:
		goto ei
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto c
dq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mq == 61 {
		goto ej
	}
	jG = 1
ek:
	f = jG
	goto a
dy:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto c
ds:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mo != 42 {
		goto B
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gE == 0 {
		goto B
	}
	cg = e + 3
	gF = gE
	dC = 3
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gF&255 == 42 {
		goto em
	}
en:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if gG == 0 {
		jF = dC
		goto G
	}
	cg = cg + 1
	gF = gG
	dC = dC + 1
	goto el
dx:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto c
dw:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto c
dv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto c
du:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto c
dt:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto c
dn:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch ml - 45 {
	case 0:
		goto eo
	default:
	case 17:
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto c
dj:
	dT = e + 1
	jC = dB
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = jC + 1
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	gD = 1
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(mj)+uint32(_consts[15]))))
	if mk&gD != 0 {
		dT = dT + gD
		jC = jD
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	f = jD
	goto a
dk:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gC != 0 {
		goto d8
	}
	jI = 1
	goto F
dl:
	if bd != 93 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	f = 1
	goto a
ep:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if mn == 62 {
		goto er
	}
	jE = 2
es:
	f = jE
	goto a
eo:
	dU = e + 2
	fA = 2
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	switch mm {
	case 0, 10:
		goto eu
	default:
	}
	dU = dU + 1
	fA = fA + 1
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	f = fA
	goto a
er:
	jE = 3
	goto es
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	f = jF
	goto a
ev:
	jF = dC + 1
	goto G
em:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if mp == 47 {
		goto ev
	}
	goto en
ej:
	jG = 2
	goto ek
eg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	f = 2
	goto a
ei:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	f = 2
	goto a
eh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	f = 2
	goto a
ef:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	f = 2
	goto a
ee:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	f = 2
	goto a
ed:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto c
ec:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto c
ea:
	dD = fB + 1
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(dD)))))
	if mv != bd {
		goto d6
	}
	jH = dD
	goto eb
d7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	f = dD
	goto a
d4:
	if dW != 95 {
		bh = dW
		aO = fD
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto d5
d2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	f = fE
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	f = jP
	goto a
dS:
	jP = 1
	goto H
ew:
	if fI != 0 {
		a1 = dE
		goto i
	}
	jP = dE
	goto H
t:
	goto ew
I:
	fH = jO + 1
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(fH)))))
	if gP != 0 {
		gN = gP
		aM = fH
		aZ = fG
		goto dT
	}
	dE = fH
	fI = fG
	goto t
dU:
	jO = aM
	fG = aZ + 1
	goto I
E:
	if dZ != 58 {
		dE = aM
		fI = aZ
		goto t
	}
	jN = aM + 1
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(jN)))))
	if mE != 58 {
		dE = aM
		fI = aZ
		goto t
	}
	jO = jN
	fG = aZ
	goto I
dX:
	gO = 1
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[15]))))
	if mD&gO == 0 {
		d0 = d0 + gO
		fF = jM
		goto dV
	}
	goto dY
dQ:
	aN = am + 1
	goto g
J:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[23]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = mP
	goto D
dR:
	gT = gS
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = gT & 255
	vM = int64(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[24]))))
	if am != vM {
		goto l
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[25]))))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[26]))))
	if gR&223 != mK {
		goto l
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[27]))))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mL != mM&223 {
		goto l
	}
	if am < 3 {
		goto J
	}
	d3 = e + 2
	d4 = d2 + 17922050
	jR = am - 2
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if mN != mO&223 {
		goto l
	}
	gU = 1
	jS = jR - 1
	if jS != 0 {
		d3 = d3 + gU
		d4 = d4 + gU
		jR = jS
		goto ey
	}
	goto J
l:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[28]))))
	if gV != 0 {
		gT = gV
		goto ex
	}
	goto D
K:
	f = jW + jV
	goto a
dM:
	jU = 1
	if dF&jU == 0 {
		jV = dF
		jW = jU
		goto K
	}
	goto dN
ez:
	jV = fJ
	jW = base.I64_extend_i32_u(base.B2i32(d7 != 0))
	goto K
C:
	goto ez
L:
	if (bg|32)&255 != 101 {
		bh = bg
		aO = a0
		goto j
	}
	g6 = e + g4
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6+1))))
	if uint32((g7-58)&255) <= 245 {
		goto eA
	}
eB:
	if g5 == 156 {
		goto eC
	}
eD:
	ef = base.I32_wrap_i64(a0) + e + 2
	fN = a0 + 2
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if uint32((eg-58)&255) <= 245 {
		goto eF
	}
eG:
	ef = ef + 1
	fN = fN + 1
	goto eE
M:
	bf = g1
	eb = 154
	ec = be
	fL = dG
	d9 = bf
	ea = eb
	g2 = ec
	fK = fL
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d9 == 0 {
		goto eH
	}
	ed = base.I32_wrap_i64(fK)
	jZ = fK
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = ed + 1
	fM = jZ + 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+(e+1)))))
	if 245 < uint32((ee-58)&255) {
		ed = g3
		jZ = fM
		goto eI
	}
	if ee&255 != 95 {
		g4 = g3
		bg = ee
		g5 = g2
		a0 = fM
		goto L
	}
	bf = 0
	eb = 183
	fL = fM
	d9 = bf
	ea = eb
	fK = fL
	goto N
eJ:
	g1 = 1
	goto M
dI:
	gY = ck & 255
	if gY == 95 {
		gZ = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = gZ
		g0 = gZ
		goto dJ
	}
	if gY != 46 {
		g4 = cj
		bg = ck
		g5 = be
		a0 = dG
		goto L
	}
	if be != 156 {
		goto eJ
	}
	g1 = 0
	goto M
eH:
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	bf = 1
	ec = ea
	d9 = bf
	g2 = ec
	goto N
eA:
	switch g7 - 43 {
	case 0, 2:
	default:
		bh = bg
		aO = a0
		goto j
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(g6+2))))
	if uint32((mX-58)&255) < 246 {
		bh = bg
		aO = a0
		goto j
	}
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto eD
eF:
	if eg&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto eG
	}
	bh = eg
	aO = fN
	goto j
aO:
	if cl != 0 {
		he = cl
		goto aS
	}
	bk = c + 128
	goto aP
aQ:
	m6 = m.G1
	if m6 == 2 {
		goto eK
	}
	at = bk
	ei = ag
	cn = P
	j4 = 0
eL:
	ne = m.G1
	if ne != 0 {
		goto eM
	}
	fP = base.I64_extend_i32_s(cn)
eN:
	nf = m.G1
	ng = m.G1
	if ng == 2 {
		goto eO
	}
	hc = 0
eP:
	if base.B2i32(nf == 0)|base.B2i32(hc == 0) != 0 {
		goto eQ
	}
	bl = cn
eR:
	np = m.G1
	hd = 0
	if base.B2i32(np == hd)&base.B2i32(hd < bl) != 0 {
		goto eS
	}
O:
	nC = m.G1
	if nC == 1 {
		k = h
		l = ag
		n = bk
		o = cf
		p = bi
		q = P
		r = bj
		s = aS
		t = i
		u = as
		w = an
		x = g
		v = 2
		goto b
	}
	goto aR
eK:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 20
	na = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(cm)))
	nc = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	vN = *(*int64)(unsafe.Add(a, uint32(cm)+12))
	nd = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	at = nb
	ei = nd
	cn = nc
	j4 = vN
	goto eL
eT:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = 0
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 4
	ny = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(co))) = at
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = cn
	*(*int64)(unsafe.Add(a, uint32(co)+12)) = fP
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 20
	goto O
eM:
	fP = j4
	goto eN
eO:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	hc = nm
	goto eP
eQ:
	m.StepsLeft = b - 1
	nn = Fn1597(m, at, fP)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		goto eT
	}
	bl = nn
	goto eR
eS:
	if bl != 0 {
		goto eU
	}
eV:
	ns = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bl + ns
	goto O
eU:
	nq = *(*int32)(unsafe.Add(a, uint32(at)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(at)+16))
	base.MemoryCopy(m, nq+nr, ei, bl)
	goto eV
aT:
	nF = base.B2i32(P == 0)
	if P == 0 {
		bm = nF
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bj
	nG = base.B2i32(P == 0)
	if P == 0 {
		bm = nG
		goto p
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+132))
	hf = bi + nH
	base.MemoryCopy(m, hf, ag, P)
	hg = hf
	goto aU
aV:
	if g == 0 {
		aY = h
		aC = ag
		aD = bm
		aE = cf
		aF = bi
		aG = P
		aH = bj
		aI = aS
		aJ = i
		aK = as
		aP = an
		aQ = g
		goto h
	}
	au = ag + P
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if nJ == 63 {
		goto eW
	}
	et = 0
	cs = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if cs == et {
		cx = et
		ez = as
		goto P
	}
	eu = base.I32_wrap_i64(g)
	n0 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ev = 2
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = cs + ev<<2
	hJ = ct + 8
	if eu == 0 {
		goto eY
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if hK == 0 {
		goto eZ
	}
	ew = ct + 9
	aT = au
	ex = eu - 1
	bo = hK
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if bo != hL {
		cu = aT
		cv = bo
		goto u
	}
	if hL == 0 {
		cu = aT
		cv = bo
		goto u
	}
	if ex == 0 {
		cu = aT
		cv = bo
		goto u
	}
	ey = 1
	hM = aT + ey
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if hN != 0 {
		ew = ew + ey
		aT = hM
		ex = ex - ey
		bo = hN
		goto e0
	}
	cu = hM
	cv = 0
u:
	hO = cu
	hP = cv
e1:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	cw = hP - n1
e2:
	if cw != 0 {
		goto Q
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(hJ+eu))))
	if n2 != 0 {
		goto Q
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cx = n3
	ez = cw
P:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cx
	cy = cx
	eA = cs
	eB = ez
R:
	hR = 1
	hS = cy + hR
	n5 = *(*int32)(unsafe.Add(a, uint32(h)+100))
	hT = n5 + cy*40
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(hT-24))))
	y = au + base.I32_wrap_i64(g)
	cz = base.B2i32(hU&hR == 0)
	eC = hT
	eD = hU
	A = hS
	z = base.B2i32(i < hS)
	bp = eA
	R = eB
	goto aW
eW:
	if !(2 <= g) {
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = i
		cy = i
		eA = aS
		eB = as
		goto R
	}
	av = au + 1
	bQ = 0
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cp == 45 {
		goto e3
	}
	switch cp - 43 {
	case 0:
		goto e4
	default:
		eq = av
		cr = cp
		j5 = bQ
	case 5:
		goto e5
	}
e6:
	if uint32((cr-58)&255) < 246 {
		goto k
	}
	if cr&255 == 48 {
		goto e7
	}
	Q = eq
	es = cr
e8:
	if 10 <= uint32((es-48)&255) {
		E = bQ
		goto d
	}
	j6 = base.I64_extend_i32_u(es) & 15
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if 9 < uint32((hz-48)&255) {
		E = j6
		goto d
	}
	j7 = j6*10 + base.I64_extend_i32_u(hz)&15
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if 9 < uint32((hA-48)&255) {
		E = j7
		goto d
	}
	j8 = j7*10 + base.I64_extend_i32_u(hA)&15
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	if 9 < uint32((hB-48)&255) {
		E = j8
		goto d
	}
	j9 = j8*10 + base.I64_extend_i32_u(hB)&15
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if 9 < uint32((hC-48)&255) {
		E = j9
		goto d
	}
	ka = j9*10 + base.I64_extend_i32_u(hC)&15
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+5)))
	if 9 < uint32((hD-48)&255) {
		E = ka
		goto d
	}
	kb = ka*10 + base.I64_extend_i32_u(hD)&15
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+6)))
	if 9 < uint32((hE-48)&255) {
		E = kb
		goto d
	}
	kc = kb*10 + base.I64_extend_i32_u(hE)&15
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+7)))
	if 9 < uint32((hF-48)&255) {
		E = kc
		goto d
	}
	kd = kc*10 + base.I64_extend_i32_u(hF)&15
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if 9 < uint32((hG-48)&255) {
		E = kd
		goto d
	}
	ke = kd*10 + base.I64_extend_i32_u(hG)&15
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if 9 < uint32((hH-48)&255) {
		E = ke
		goto d
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+10)))
	if uint32((nY-48)&255) < 10 {
		goto k
	}
	E = ke*10 + base.I64_extend_i32_u(hH)&15
d:
	if 2147483647 < E+j5 {
		goto k
	}
	if cp == 45 {
		goto e9
	}
	kf = E
fa:
	hI = base.I32_wrap_i64(kf)
fb:
	*(*int32)(unsafe.Add(a, uint32(c+152))) = hI
k:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cy = nZ
	eA = aS
	eB = as
	goto R
m:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	eq = bn
	cr = nX
	j5 = dH
	goto e6
e3:
	bn = au + 2
	dH = -1
	goto m
e4:
	bn = au + 2
	dH = bQ
	goto m
e5:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if nK|32 != 120 {
		bn = av
		dH = bQ
		goto m
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(nL)+uint32(_consts[15]))))
	if nM&8 == 0 {
		bn = av
		dH = bQ
		goto m
	}
	T = av
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = T + 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(T+2))))
	if cq == 48 {
		T = hh
		goto fc
	}
	hi = 0
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[15]))))
	if nN&8 == hi {
		V = hi
		W = 0
		goto f
	}
	hj = 1
	hk = (int32(uint32(base.I32_extend8_s(cq<<(uint(hj)%32)))>>7)&9 + cq) & 15
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(T+3))))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[15]))))
	if nO&8 == 0 {
		V = hk
		W = hj
		goto f
	}
	hl = 4
	hm = (int32(uint32(base.I32_extend8_s(ej<<1))>>7)&9+ej)&15 | hk<<(uint(hl)%32)
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(T+hl))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[15]))))
	if nP&8 == 0 {
		goto fd
	}
	hn = (int32(uint32(base.I32_extend8_s(ek<<1))>>7)&9+ek)&15 | hm<<4
	el = int32(*(*uint8)(unsafe.Add(a, uint32(T+5))))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[15]))))
	if nQ&8 == 0 {
		V = hn
		W = 3
		goto f
	}
	ho = 4
	hp = (int32(uint32(base.I32_extend8_s(el<<1))>>7)&9+el)&15 | hn<<(uint(ho)%32)
	em = int32(*(*uint8)(unsafe.Add(a, uint32(T+6))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[15]))))
	if nR&8 == 0 {
		V = hp
		W = ho
		goto f
	}
	hq = 7
	hr = (int32(uint32(base.I32_extend8_s(em<<1))>>(uint(hq)%32))&9+em)&15 | hp<<4
	en = int32(*(*uint8)(unsafe.Add(a, uint32(T+hq))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[15]))))
	if nS&8 == 0 {
		goto fe
	}
	hs = (int32(uint32(base.I32_extend8_s(en<<1))>>7)&9+en)&15 | hr<<4
	jw = 8
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(T+jw))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[15]))))
	if nT&jw == 0 {
		V = hs
		W = 6
		goto f
	}
	ht = 7
	hu = 9
	hv = (int32(uint32(base.I32_extend8_s(eo<<1))>>(uint(ht)%32))&hu+eo)&15 | hs<<4
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(T+hu))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[15]))))
	if nU&8 == 0 {
		V = hv
		W = ht
		goto f
	}
	hw = hv << 4
	if hw < 0 {
		goto k
	}
	V = hw | (int32(uint32(base.I32_extend8_s(ep<<1))>>7)&9+ep)&15
	W = 8
f:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(hh+W+1))))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(nV)+uint32(_consts[15]))))
	if nW&8 == 0 {
		hI = V
		goto fb
	}
	goto k
fd:
	V = hm
	W = 2
	goto f
fe:
	V = hr
	W = 5
	goto f
e7:
	hx = eq
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = hx + 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if hy == 48 {
		hx = er
		goto ff
	}
	Q = er
	es = hy
	goto e8
e9:
	kf = 0 - E
	goto fa
fg:
	cx = et
	ez = cw
	goto P
Q:
	n4 = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	hQ = n4 + ev
	if hQ < n0 {
		ev = hQ
		goto eX
	}
	goto fg
eY:
	cw = 0
	goto e2
eZ:
	hO = au
	hP = 0
	goto e1
aX:
	if cz != 0 {
		h1 = cz
		cE = eC
		U = eD
		goto a5
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c)+144))
	hW = hV + 4
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cA = base.B2i32(uint32(hW) < uint32(n7))
	aU = hW
	aV = hV
	goto aY
aZ:
	if cA != 0 {
		hZ = cA
		goto a3
	}
	bq = c + 128
	goto a0
a1:
	oa = m.G1
	if oa == 2 {
		goto fh
	}
	aw = bq
	eE = 16923114
	cC = 4
	kg = 0
fi:
	oi = m.G1
	if oi != 0 {
		goto fj
	}
	fQ = base.I64_extend_i32_s(cC)
fk:
	oj = m.G1
	ok = m.G1
	if ok == 2 {
		goto fl
	}
	hX = 0
fm:
	if base.B2i32(oj == 0)|base.B2i32(hX == 0) != 0 {
		goto fn
	}
	br = cC
fo:
	ot = m.G1
	hY = 0
	if base.B2i32(ot == hY)&base.B2i32(hY < br) != 0 {
		goto fp
	}
S:
	oG = m.G1
	if oG == 1 {
		k = h
		l = y
		n = bq
		o = aU
		p = aV
		q = A
		r = z
		s = bp
		t = i
		u = R
		w = an
		x = g
		v = 3
		goto b
	}
	goto a2
fh:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 20
	oe = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(oe)))
	of = *(*int32)(unsafe.Add(a, uint32(cB)))
	og = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	vO = *(*int64)(unsafe.Add(a, uint32(cB)+12))
	oh = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	aw = of
	eE = oh
	cC = og
	kg = vO
	goto fi
fq:
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = 0
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 4
	oC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aw
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(cD)+12)) = fQ
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 20
	goto S
fj:
	fQ = kg
	goto fk
fl:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	hX = oq
	goto fm
fn:
	m.StepsLeft = b - 1
	or = Fn1597(m, aw, fQ)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		goto fq
	}
	br = or
	goto fo
fp:
	if br != 0 {
		goto fr
	}
fs:
	ow = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = br + ow
	goto S
fr:
	ou = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	base.MemoryCopy(m, ou+ov, eE, br)
	goto fs
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aU
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	h0 = aV + oJ
	*(*int32)(unsafe.Add(a, uint32(h0))) = 1280070990
	F = h0
	G = aU
	H = aV
	I = bp
	J = R
	L = an
	goto e
a6:
	cF = base.B2i32(U&36 == 0)
	X = cE - 40
	goto a7
a8:
	if cF != 0 {
		h6 = cF
		eJ = cE
		a2 = an
		goto bc
	}
	kh = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = kh
	bs = c + 80
	bt = c + 128
	dI = kh
	goto a9
ba:
	h2 = 0
	oN = m.G1
	if oN == 2 {
		goto ft
	}
	eF = bt
	eG = 16891901
	cH = bs
	h3 = h2
fu:
	oW = m.G1
	if oW == 2 {
		goto fv
	}
	h4 = h2
fw:
	o3 = m.G1
	if o3 == 0 {
		goto fx
	}
	eI = h3
fy:
	o5 = m.G1
	h5 = 0
	if base.B2i32(o5 == h5)|base.B2i32(h4 == h5) != 0 {
		goto fz
	}
fA:
	o7 = m.G1
	if o7 == 0 {
		goto fB
	}
T:
	ph = m.G1
	if ph == 1 {
		k = h
		l = y
		n = bs
		o = bt
		p = U
		q = A
		r = z
		s = X
		t = i
		u = R
		w = dI
		x = g
		v = 4
		goto b
	}
	goto bb
ft:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 16
	oR = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(cG)))
	oT = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	eF = oS
	eG = oT
	cH = oU
	h3 = oV
	goto fu
fC:
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = 0
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 4
	pd = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = eF
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = eI
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + 16
	goto T
fv:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 4
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	h4 = o2
	goto fw
fx:
	o4 = m.G0
	eH = o4 - 16
	m.G0 = eH
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = cH
	eI = eH
	goto fy
fz:
	m.StepsLeft = b - 1
	Fn1592(m, eF, eG, cH)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		goto fC
	}
	goto fA
fB:
	m.G0 = eI + 16
	goto T
bd:
	cJ = h6
	goto be
bf:
	if cJ != 0 {
		ib = cJ
		ah = eJ
		goto bj
	}
	vW = *(*float64)(unsafe.Add(a, uint32(X)))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = vW
	bu = c - -64
	bv = c + 128
	goto bg
bh:
	h7 = 0
	pm = m.G1
	if pm == 2 {
		goto fD
	}
	eK = bv
	eL = 16861922
	cL = bu
	h8 = h7
fE:
	pv = m.G1
	if pv == 2 {
		goto fF
	}
	h9 = h7
fG:
	pC = m.G1
	if pC == 0 {
		goto fH
	}
	eN = h8
fI:
	pE = m.G1
	ia = 0
	if base.B2i32(pE == ia)|base.B2i32(h9 == ia) != 0 {
		goto fJ
	}
fK:
	pG = m.G1
	if pG == 0 {
		goto fL
	}
U:
	pQ = m.G1
	if pQ == 1 {
		k = h
		l = y
		n = bu
		o = bv
		p = U
		q = A
		r = z
		s = X
		t = i
		u = R
		w = a2
		x = g
		v = 5
		goto b
	}
	goto bi
fD:
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp - 16
	pq = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(pq)))
	pr = *(*int32)(unsafe.Add(a, uint32(cK)))
	ps = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	pu = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	eK = pr
	eL = ps
	cL = pt
	h8 = pu
	goto fE
fM:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = 0
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 4
	pM = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = eK
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = eN
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 16
	goto U
fF:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 4
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	h9 = pB
	goto fG
fH:
	pD = m.G0
	eM = pD - 16
	m.G0 = eM
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = cL
	eN = eM
	goto fI
fJ:
	m.StepsLeft = b - 1
	Fn1592(m, eK, eL, cL)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		goto fM
	}
	goto fK
fL:
	m.G0 = eN + 16
	goto U
bk:
	cN = ib
	goto bl
bm:
	if cN != 0 {
		iu = cN
		eY = ah
		bA = U
		bB = X
		ai = R
		ao = a2
		goto bN
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+80)))
	cO = base.B2i32(ic == 1)
	cP = ah - 32
	S = ic
	goto bn
bo:
	if cO != 0 {
		ip = cO
		eT = ah
		bx = cP
		cY = R
		dJ = a2
		goto bI
	}
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = bR
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bR
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bR
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bR
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bX
	id = ah - 28
	vP = int64(*(*int32)(unsafe.Add(a, uint32(id))))
	pV = *(*int32)(unsafe.Add(a, uint32(cP)))
	eO = id
	Y = pV
	Z = c + 88
	bS = vP
	goto bp
bq:
	m.StepsLeft = b - 1
	pX = Fn1648(m, Z, Y, bS, S, 0)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == 1 {
		k = h
		l = y
		n = eO
		o = ah
		p = Y
		q = A
		r = z
		s = S
		t = i
		u = Z
		w = bS
		x = g
		v = 6
		goto b
	}
	ie = pX
	goto br
bs:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	cQ = p0 & 2
	goto bt
bu:
	if cQ == 0 {
		goto fN
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c)+106)))
	p3 = base.B2i32(ig == 1)
	if ig == 1 {
		cT = p3
		goto q
	}
	cR = c + 88
	goto bv
fN:
	p2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(p2)
	cT = cQ
	goto q
bw:
	ih = 1
	m.StepsLeft = b - 1
	p5 = Fn1722(m, cR, ih)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == ih {
		k = h
		l = y
		n = cR
		o = ah
		p = Y
		q = A
		r = z
		s = S
		t = i
		u = Z
		w = bS
		x = g
		v = 7
		goto b
	}
	cS = p5
	goto bx
by:
	ii = base.B2i32(cS != 7)
	if cS != 7 {
		cT = ii
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	p8 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(p8)
	ij = ii
	goto bz
bA:
	vQ = *(*int64)(unsafe.Add(a, uint32(c)+96))
	ki = base.I64_rotl(vQ, int64(32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ki
	cU = c + 48
	ax = c + 128
	a3 = ki
	goto bB
bC:
	ik = 0
	qb = m.G1
	if qb == 2 {
		goto fO
	}
	eP = ax
	eQ = 16974977
	cW = cU
	il = ik
fP:
	qk = m.G1
	if qk == 2 {
		goto fQ
	}
	im = ik
fR:
	qr = m.G1
	if qr == 0 {
		goto fS
	}
	eS = il
fT:
	qt = m.G1
	in = 0
	if base.B2i32(qt == in)|base.B2i32(im == in) != 0 {
		goto fU
	}
fV:
	qv = m.G1
	if qv == 0 {
		goto fW
	}
V:
	qF = m.G1
	if qF == 1 {
		k = h
		l = y
		n = cU
		o = ax
		p = Y
		q = A
		r = z
		s = S
		t = i
		u = Z
		w = a3
		x = g
		v = 8
		goto b
	}
	goto bD
fO:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 16
	qf = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = *(*int32)(unsafe.Add(a, uint32(cV)))
	qh = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	eP = qg
	eQ = qh
	cW = qi
	il = qj
	goto fP
fX:
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = 0
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 4
	qB = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = eP
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = eS
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 16
	goto V
fQ:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	im = qq
	goto fR
fS:
	qs = m.G0
	eR = qs - 16
	m.G0 = eR
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = cW
	eS = eR
	goto fT
fU:
	m.StepsLeft = b - 1
	Fn1592(m, eP, eQ, cW)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		goto fX
	}
	goto fV
fW:
	m.G0 = eS + 16
	goto V
bE:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+105)))
	if qH&144 == 0 {
		goto fY
	}
fZ:
	bw = c + 88
	goto bF
fY:
	io = *(*int32)(unsafe.Add(a, uint32(c)+112))
	qI = base.B2i32(io == 0)
	if io == 0 {
		F = qI
		G = ax
		H = Y
		I = S
		J = Z
		L = a3
		goto e
	}
	goto fZ
bG:
	m.StepsLeft = b - 1
	Fn1708(m, bw)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		k = h
		l = y
		n = bw
		o = ax
		p = Y
		q = A
		r = z
		s = S
		t = i
		u = Z
		w = a3
		x = g
		v = 9
		goto b
	}
	goto bH
bJ:
	qN = *(*int32)(unsafe.Add(a, uint32(eT-28)))
	qO = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = qO
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = qN
	by = c + 32
	bz = c + 128
	goto bK
bL:
	iq = 0
	qQ = m.G1
	if qQ == 2 {
		goto f0
	}
	eU = bz
	eV = 16974977
	c0 = by
	ir = iq
f1:
	qZ = m.G1
	if qZ == 2 {
		goto f2
	}
	is = iq
f3:
	q6 = m.G1
	if q6 == 0 {
		goto f4
	}
	eX = ir
f5:
	q8 = m.G1
	it = 0
	if base.B2i32(q8 == it)|base.B2i32(is == it) != 0 {
		goto f6
	}
f7:
	ra = m.G1
	if ra == 0 {
		goto f8
	}
W:
	rk = m.G1
	if rk == 1 {
		k = h
		l = y
		n = by
		o = bz
		p = bx
		q = A
		r = z
		s = S
		t = i
		u = cY
		w = dJ
		x = g
		v = 10
		goto b
	}
	goto bM
f0:
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT - 16
	qU = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(qU)))
	qV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	qW = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	eU = qV
	eV = qW
	c0 = qX
	ir = qY
	goto f1
f9:
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = 0
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 4
	rg = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = eU
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = eX
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 16
	goto W
f2:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 4
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	is = q5
	goto f3
f4:
	q7 = m.G0
	eW = q7 - 16
	m.G0 = eW
	*(*int32)(unsafe.Add(a, uint32(eW)+12)) = c0
	eX = eW
	goto f5
f6:
	m.StepsLeft = b - 1
	Fn1592(m, eU, eV, c0)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		goto f9
	}
	goto f7
f8:
	m.G0 = eX + 16
	goto W
bO:
	c2 = iu
	goto bP
bQ:
	if c2 != 0 {
		iz = c2
		aW = eY
		goto bU
	}
	ro = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ro
	bC = c + 16
	bD = c + 128
	goto bR
bS:
	iv = 0
	rq = m.G1
	if rq == 2 {
		goto ga
	}
	eZ = bD
	e0 = 16965803
	c4 = bC
	iw = iv
gb:
	rz = m.G1
	if rz == 2 {
		goto gc
	}
	ix = iv
gd:
	rG = m.G1
	if rG == 0 {
		goto ge
	}
	e2 = iw
gf:
	rI = m.G1
	iy = 0
	if base.B2i32(rI == iy)|base.B2i32(ix == iy) != 0 {
		goto gg
	}
gh:
	rK = m.G1
	if rK == 0 {
		goto gi
	}
X:
	rU = m.G1
	if rU == 1 {
		k = h
		l = y
		n = bC
		o = bD
		p = bA
		q = A
		r = z
		s = bB
		t = i
		u = ai
		w = ao
		x = g
		v = 11
		goto b
	}
	goto bT
ga:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 16
	ru = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(ru)))
	rv = *(*int32)(unsafe.Add(a, uint32(c3)))
	rw = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	rx = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	ry = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	eZ = rv
	e0 = rw
	c4 = rx
	iw = ry
	goto gb
gj:
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = 0
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 4
	rQ = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = eZ
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = e2
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 16
	goto X
gc:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 4
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	ix = rF
	goto gd
ge:
	rH = m.G0
	e1 = rH - 16
	m.G0 = e1
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = c4
	e2 = e1
	goto gf
gg:
	m.StepsLeft = b - 1
	Fn1592(m, eZ, e0, c4)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		goto gj
	}
	goto gh
gi:
	m.G0 = e2 + 16
	goto X
bV:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+144))
	iB = iA + 2
	rX = *(*int32)(unsafe.Add(a, uint32(c)+136))
	c6 = base.B2i32(uint32(iB) < uint32(rX))
	bE = iA
	c7 = iB
	goto bW
bX:
	if c6 != 0 {
		iF = c6
		goto b2
	}
	bF = c + 128
	goto bY
bZ:
	iC = 2
	r0 = m.G1
	if r0 == iC {
		goto gk
	}
	ay = bF
	e3 = 16973815
	c9 = iC
	kj = 0
gl:
	r8 = m.G1
	if r8 != 0 {
		goto gm
	}
	fR = base.I64_extend_i32_s(c9)
gn:
	r9 = m.G1
	sa = m.G1
	if sa == 2 {
		goto gp
	}
	iD = 0
gq:
	if base.B2i32(r9 == 0)|base.B2i32(iD == 0) != 0 {
		goto gr
	}
	bG = c9
gs:
	sj = m.G1
	iE = 0
	if base.B2i32(sj == iE)&base.B2i32(iE < bG) != 0 {
		goto gt
	}
Y:
	sw = m.G1
	if sw == 1 {
		k = h
		l = y
		n = bF
		o = aW
		p = bE
		q = A
		r = z
		s = c7
		t = i
		u = ai
		w = ao
		x = g
		v = 12
		goto b
	}
	goto b0
gk:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 20
	r4 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r5 = *(*int32)(unsafe.Add(a, uint32(c8)))
	r6 = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	vR = *(*int64)(unsafe.Add(a, uint32(c8)+12))
	r7 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	ay = r5
	e3 = r7
	c9 = r6
	kj = vR
	goto gl
gu:
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(so))) = 0
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 4
	ss = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(da))) = ay
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = e3
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(da)+12)) = fR
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 20
	goto Y
gm:
	fR = kj
	goto gn
gp:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 4
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	iD = sg
	goto gq
gr:
	m.StepsLeft = b - 1
	sh = Fn1597(m, ay, fR)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		goto gu
	}
	bG = sh
	goto gs
gt:
	if bG != 0 {
		goto gv
	}
gw:
	sm = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = bG + sm
	goto Y
gv:
	sk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	base.MemoryCopy(m, sk+sl, e3, bG)
	goto gw
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c7
	sz = *(*int32)(unsafe.Add(a, uint32(c)+132))
	iG = bE + sz
	sA = 10104
	*(*uint16)(unsafe.Add(a, uint32(iG))) = uint16(sA)
	iH = iG
	goto b4
b5:
	iJ = *(*int32)(unsafe.Add(a, uint32(aW-28)))
	db = base.B2i32(iJ <= 0)
	az = iJ
	goto b6
b7:
	if db != 0 {
		iT = db
		iU = aW
		iV = bE
		goto cg
	}
	dc = aW - 32
	iK = 0
	goto b8
ca:
	sE = *(*int32)(unsafe.Add(a, uint32(dc)))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(bH+sE))))
	*(*int32)(unsafe.Add(a, uint32(c))) = sF
	dd = c + 128
	goto cb
cc:
	iM = 0
	sH = m.G1
	if sH == 2 {
		goto gx
	}
	e4 = dd
	e5 = 16782969
	df = c
	iN = iM
gy:
	sQ = m.G1
	if sQ == 2 {
		goto gz
	}
	iO = iM
gA:
	sX = m.G1
	if sX == 0 {
		goto gB
	}
	e7 = iN
gC:
	sZ = m.G1
	iP = 0
	if base.B2i32(sZ == iP)|base.B2i32(iO == iP) != 0 {
		goto gD
	}
gE:
	s1 = m.G1
	if s1 == 0 {
		goto gF
	}
Z:
	tb = m.G1
	if tb == 1 {
		k = h
		l = y
		n = dd
		o = dc
		p = bH
		q = A
		r = z
		s = az
		t = i
		u = ai
		w = ao
		x = g
		v = 13
		goto b
	}
	goto cd
gx:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 16
	sL = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(sL)))
	sM = *(*int32)(unsafe.Add(a, uint32(de)))
	sN = *(*int32)(unsafe.Add(a, uint32(de)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(de)+8))
	sP = *(*int32)(unsafe.Add(a, uint32(de)+12))
	e4 = sM
	e5 = sN
	df = sO
	iN = sP
	goto gy
gG:
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = 0
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 + 4
	s7 = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = e4
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = e7
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 16
	goto Z
gz:
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT - 4
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	iO = sW
	goto gA
gB:
	sY = m.G0
	e6 = sY - 16
	m.G0 = e6
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = df
	e7 = e6
	goto gC
gD:
	m.StepsLeft = b - 1
	Fn1592(m, e4, e5, df)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		goto gG
	}
	goto gE
gF:
	m.G0 = e7 + 16
	goto Z
ce:
	dh = bH + 1
	iQ = base.B2i32(az != dh)
	if az != dh {
		iL = iQ
		bH = dh
		goto b9
	}
	iR = iQ
	iS = dh
	goto cf
ch:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+144))
	iX = iW + 1
	te = *(*int32)(unsafe.Add(a, uint32(c)+136))
	di = base.B2i32(uint32(iX) < uint32(te))
	bI = iX
	bJ = iW
	goto ci
cj:
	if di != 0 {
		i0 = di
		goto cn
	}
	bK = c + 128
	goto ck
cl:
	th = m.G1
	if th == 2 {
		goto gH
	}
	aA = bK
	e8 = 16977378
	dk = 1
	kk = 0
gI:
	tp = m.G1
	if tp != 0 {
		goto gJ
	}
	fS = base.I64_extend_i32_s(dk)
gK:
	tq = m.G1
	tr = m.G1
	if tr == 2 {
		goto gL
	}
	iY = 0
gM:
	if base.B2i32(tq == 0)|base.B2i32(iY == 0) != 0 {
		goto gN
	}
	bL = dk
gO:
	tA = m.G1
	iZ = 0
	if base.B2i32(tA == iZ)&base.B2i32(iZ < bL) != 0 {
		goto gP
	}
aa:
	tN = m.G1
	if tN == 1 {
		k = h
		l = y
		n = bK
		o = bI
		p = bJ
		q = A
		r = z
		s = az
		t = i
		u = ai
		w = ao
		x = g
		v = 14
		goto b
	}
	goto cm
gH:
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk - 20
	tl = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(tl)))
	tm = *(*int32)(unsafe.Add(a, uint32(dj)))
	tn = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	vS = *(*int64)(unsafe.Add(a, uint32(dj)+12))
	to = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	aA = tm
	e8 = to
	dk = tn
	kk = vS
	goto gI
gQ:
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = 0
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI + 4
	tJ = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aA
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(dl)+12)) = fS
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM + 20
	goto aa
gJ:
	fS = kk
	goto gK
gL:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 4
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	iY = tx
	goto gM
gN:
	m.StepsLeft = b - 1
	ty = Fn1597(m, aA, fS)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		goto gQ
	}
	bL = ty
	goto gO
gP:
	if bL != 0 {
		goto gR
	}
gS:
	tD = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bL + tD
	goto aa
gR:
	tB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	base.MemoryCopy(m, tB+tC, e8, bL)
	goto gS
co:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bI
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	i1 = bJ + tQ
	tR = 39
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(tR)
	i2 = i1
	goto cp
cq:
	if z != 0 {
		goto gT
	}
	e9 = i
gU:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if fa != 0 {
		ag = y
		gy = F
		cf = G
		gz = H
		gA = fa
		gB = z
		aS = I
		i = e9
		as = J
		jA = L
		jB = g
		goto aL
	}
	fb = fa
	fc = e9
	goto cr
gT:
	e9 = A
	goto gU
ct:
	if K&3 == 0 {
		aX = K
		goto n
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if tV == 0 {
		goto gV
	}
	dm = K + 1
	if dm&3 == 0 {
		aX = dm
		goto n
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if tW == 0 {
		bM = dm
		goto o
	}
	dn = K + 2
	if dn&3 == 0 {
		aX = dn
		goto n
	}
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if tX == 0 {
		bM = dn
		goto o
	}
	i4 = 3
	do = K + i4
	if do&i4 == 0 {
		aX = do
		goto n
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if tY == 0 {
		bM = do
		goto o
	}
	fk = K + 4
	if fk&3 != 0 {
		bM = fk
		goto o
	}
	aX = fk
n:
	i5 = aX - 5
	i6 = aX - 4
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = 4
	i8 = i5 + i7
	fl = i6 + i7
	i9 = *(*int32)(unsafe.Add(a, uint32(fl)))
	ja = -2139062144
	if (16843008-i9|i9)&ja == ja {
		i5 = i8
		i6 = fl
		goto gW
	}
	jb = i8
	fm = fl
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = 1
	jd = jb + jc
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if tZ != 0 {
		jb = jd
		fm = fm + jc
		goto gX
	}
	bM = jd
o:
	je = bM - K
gY:
	dp = je & 1073741823
	dq = c + 128
	goto cu
gV:
	je = 0
	goto gY
cv:
	t1 = m.G1
	if t1 == 2 {
		goto gZ
	}
	aB = dq
	fn = K
	ds = dp
	kl = 0
g0:
	t9 = m.G1
	if t9 != 0 {
		goto g1
	}
	fV = base.I64_extend_i32_s(ds)
g2:
	ua = m.G1
	ub = m.G1
	if ub == 2 {
		goto g3
	}
	jf = 0
g4:
	if base.B2i32(ua == 0)|base.B2i32(jf == 0) != 0 {
		goto g5
	}
	bN = ds
g6:
	uk = m.G1
	jg = 0
	if base.B2i32(uk == jg)&base.B2i32(jg < bN) != 0 {
		goto g7
	}
ab:
	ux = m.G1
	if ux == 1 {
		k = dp
		l = K
		n = fd
		o = fe
		p = ff
		q = dq
		r = fg
		s = fh
		t = fi
		u = fj
		w = fT
		x = fU
		v = 15
		goto b
	}
	goto cw
gZ:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 20
	t5 = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(t5)))
	t6 = *(*int32)(unsafe.Add(a, uint32(dr)))
	t7 = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	vT = *(*int64)(unsafe.Add(a, uint32(dr)+12))
	t8 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	aB = t6
	fn = t8
	ds = t7
	kl = vT
	goto g0
g8:
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(up))) = 0
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us + 4
	ut = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aB
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(dt)+12)) = fV
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw + 20
	goto ab
g1:
	fV = kl
	goto g2
g3:
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue - 4
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	jf = uh
	goto g4
g5:
	m.StepsLeft = b - 1
	ui = Fn1597(m, aB, fV)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == 1 {
		goto g8
	}
	bN = ui
	goto g6
g7:
	if bN != 0 {
		goto g9
	}
ha:
	un = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = bN + un
	goto ab
g9:
	ul = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	um = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	base.MemoryCopy(m, ul+um, fn, bN)
	goto ha
cx:
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	du = base.B2i32(uz == 0)
	goto cy
cz:
	if du != 0 {
		jh = du
		goto cD
	}
	dv = c + 128
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn1599(m, dv)
	a = m.M
	b = m.StepsLeft
	uC = m.G1
	if uC == 1 {
		k = dv
		l = aC
		n = aD
		o = aE
		p = aF
		q = aG
		r = aH
		s = aI
		t = aJ
		u = aK
		w = aP
		x = aQ
		v = 16
		goto b
	}
	goto cC
cE:
	ji = *(*int32)(unsafe.Add(a, uint32(c)+132))
	fo = base.B2i32(ji == 0)
	aL = ji
	goto cF
cG:
	if fo != 0 {
		dA = aL
		goto r
	}
	uF = *(*int32)(unsafe.Add(a, uint32(c)+144))
	jj = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+uF))) = uint8(jj)
	uG = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uG == jj {
		dA = aL
		goto r
	}
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+149)))
	if uH&4 != 0 {
		dA = aL
		goto r
	}
	fp = c + 128
	goto cH
cI:
	fq = 0
	uJ = m.G1
	if uJ == 2 {
		goto hb
	}
	D = fp
	jk = fq
	jl = fq
	km = 0
hc:
	uR = m.G1
	if uR == 2 {
		goto hd
	}
	dx = fq
he:
	uY = m.G1
	if uY == 0 {
		goto hf
	}
	bO = jk
	dy = jl
	dK = km
hg:
	uZ = m.G1
	if dy != 0 {
		goto hh
	}
	jn = 1
hi:
	if jn != 0 {
		goto hj
	}
	fs = bO
hk:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(dx == 1) != 0 {
		goto hl
	}
	jq = fs
hm:
	aj = jq
hn:
	u7 = m.G1
	u8 = m.G1
	if u8 != 0 {
		goto ho
	}
	if aj != 0 {
		goto hp
	}
	vd = 7
	*(*uint8)(unsafe.Add(a, uint32(D)+20)) = uint8(vd)
	ve = *(*int32)(unsafe.Add(a, uint32(D)+12))
	js = base.B2i32(ve == 0)
hq:
	if js != 0 {
		goto hr
	}
	jt = 1
hs:
	if jt != 0 {
		goto ht
	}
hu:
	vh = m.G1
	if vh == 0 {
		goto hv
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	vr = m.G1
	if vr == 1 {
		k = fp
		l = aL
		n = aD
		o = aE
		p = aF
		q = aG
		r = aH
		s = aI
		t = aJ
		u = aK
		w = aP
		x = aQ
		v = 17
		goto b
	}
	fw = fv
	goto cJ
hb:
	uK = m.G2
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = uM - 20
	uN = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(uN)))
	uO = *(*int32)(unsafe.Add(a, uint32(dw)))
	uP = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	vU = *(*int64)(unsafe.Add(a, uint32(dw)+12))
	uQ = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	D = uO
	jk = uQ
	jl = uP
	km = vU
	goto hc
w:
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = fu
	vk = m.G2
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(vk))) = vm + 4
	vn = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = D
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = dy
	*(*int64)(unsafe.Add(a, uint32(dz)+12)) = dK
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq + 20
	fv = 0
	goto v
hd:
	uS = m.G2
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uU - 4
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	dx = uX
	goto he
hf:
	jm = *(*int32)(unsafe.Add(a, uint32(D)))
	vV = int64(*(*uint32)(unsafe.Add(a, uint32(D)+16)))
	bO = jm
	dy = base.B2i32(jm == 0)
	dK = vV + 1
	goto hg
hh:
	jn = uZ
	goto hi
hj:
	u0 = m.G1
	jo = 0
	if base.B2i32(u0 == jo)|base.B2i32(dx == jo) != 0 {
		goto hw
	}
	fr = bO
hx:
	u3 = m.G1
	if u3 == 0 {
		aj = fr
		goto hn
	}
	fs = fr
	goto hk
hw:
	m.StepsLeft = b - 1
	u1 = Fn1603(m, bO, dK)
	a = m.M
	b = m.StepsLeft
	u2 = m.G1
	if u2 == 1 {
		ft = bO
		fu = 0
		goto w
	}
	fr = u1
	goto hx
hl:
	m.StepsLeft = b - 1
	u5 = Fn1588(m, dK)
	a = m.M
	b = m.StepsLeft
	jp = 1
	u6 = m.G1
	if u6 == jp {
		ft = fs
		fu = jp
		goto w
	}
	jq = u5
	goto hm
ho:
	js = dy
	goto hq
hp:
	u9 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	jr = u9 + 1
	if jr != 0 {
		goto hy
	}
hz:
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(D)+21)))
	vc = vb | 4
	*(*uint8)(unsafe.Add(a, uint32(D)+21)) = uint8(vc)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aj
	fv = aj
	goto v
hy:
	va = *(*int32)(unsafe.Add(a, uint32(D)+4))
	base.MemoryCopy(m, aj, va, jr)
	goto hz
hr:
	jt = u7
	goto hs
ht:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(dx == 2) != 0 {
		goto hA
	}
hB:
	goto hu
hA:
	m.StepsLeft = b - 1
	Fn1599(m, D)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		ft = aj
		fu = 2
		goto w
	}
	goto hB
hv:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aj
	fv = aj
	goto v
cL:
	vu = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ju = vu
	goto cM
cN:
	m.G0 = c + 160
	m.StepsLeft = b
	return jv
}
func Fn1781(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bv, bw, bx, by, bz, J, bA, bB, bC, bD, g, al, c, n, bE int32
	var bF, bG, bH, bI, bJ, bK, f, bL, r, bM, bN, aG, bO, bP, bQ, bR int32
	var bS, K, bT, bU, bV, bW, e, aH, aI, o, bX, bY, bZ, b0, b1, b2 int32
	var b3, t, b4, aJ, b5, v, p, b6, b7, b8, b9, ca, cb, cc, G, cd int32
	var aK, ce, aL, cf, cg, ch, ci, L, cj, ck, N, cl, cm, aM, cn, am int32
	var co, cp, cq, cr, cs, aN, aO, aP, ct, cu, O, cv, cw, u, cx, cy int32
	var cz, cA, cB, cC, cD, cE, aQ, aR, cF, cG, cH, cI, cJ, P, cK, cL int32
	var Q, cM, cN, cO, an, cP, cQ, cR, cS, cT, aS, aT, aU, cU, cV, ao int32
	var cW, cX, w, x, y, cY, cZ, c0, c1, c2, c3, R, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, z, dg, aV, dh, aW, di, dj, dk int32
	var dl, S, dm, dn, T, do, dp, dq, ap, dr, ds, aX, dt, du, aY, aZ int32
	var a0, a1, aq, dv, dw, U, dx, dy, dz, ar, a2, dA, dB, dC, a3, s int32
	var dD, dE, dF, dG, dH, dI, V, A, dJ, a4, dK, dL, dM, dN, dO, W int32
	var dP, dQ, X, dR, dS, dT, as, dU, dV, a5, dW, dX, a6, a7, a8, a9 int32
	var at, dY, dZ, Y, d0, d1, d2, q, ba, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, B, eb, bb, ec, ed, ee, ef, eg, Z, eh, ei, aa, ej, ek, el int32
	var au, em, en, bc, eo, ep, bd, be, bf, bg, av, eq, er, ab, es, et int32
	var eu, C, bh, ev, ew, H, ex, bi, ey, ez, eA, eB, eC, eD, aw, ax int32
	var eE, bj, ay, eF, eG, eH, I, bk, eI, eJ, eK, az, aA, eL, eM, eN int32
	var d, bl, eO, bm, l, ac, eP, D, eQ, eR, eS, eT, eU, eV, bn, bo int32
	var ad, eW, eX, eY, aB, eZ, e0, ae, e1, e2, af, e3, e4, e5, aC, e6 int32
	var e7, e8, e9, fa, bp, bq, br, fb, fc, ag, fd, fe, aD, ff, E, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, ah, fq, fr, ai, fs, ft, aj int32
	var fu, fv, fw, aE, fx, fy, fz, fA, fB, bs, bt, bu, fC, fD, aF, fE int32
	var fF, h, i, j, k, fG, fH, fI, fJ, fK, fL, ak, fM, fN, fO int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cp, cr, cQ, cS, ds, dt, dV, dW, en, eo, e7, e9, fy, fA
	F = 0
	bv = m.G1
	if bv == 2 {
		goto j
	}
	g = l0
	al = l1
	c = l2
	n = F
k:
	bE = m.G1
	if bE == 2 {
		goto l
	}
	f = F
m:
	bL = m.G1
	if bL != 0 {
		goto n
	}
	r = al + 16
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
q:
	bN = m.G1
	aG = 0
	if base.B2i32(bN == aG)|base.B2i32(f == aG) != 0 {
		goto r
	}
s:
	c8 = m.G1
	if c8 == 0 {
		goto t
	}
u:
	c9 = m.G1
	if c9 == 0 {
		goto v
	}
	z = r
w:
	dg = m.G1
	if z != 0 {
		goto x
	}
	aV = 1
y:
	if aV != 0 {
		goto z
	}
A:
	dk = m.G1
	if dk == 0 {
		goto B
	}
	S = g
C:
	dm = m.G1
	if dm == 0 {
		goto D
	}
	T = S
E:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	ap = T
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	aZ = ap
	a0 = z
I:
	a1 = aZ
	aq = a0
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	U = a1
L:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	dz = m.G1
	if dz == 0 {
		goto O
	}
	ar = U
	a2 = aq
P:
	dA = m.G1
	if dA == 0 {
		goto Q
	}
	V = ar
	A = a2
R:
	dJ = m.G1
	if A != 0 {
		goto S
	}
	a4 = 1
T:
	if a4 != 0 {
		goto U
	}
V:
	dN = m.G1
	if dN == 0 {
		goto W
	}
	W = V
X:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	X = W
Z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
	as = X
ab:
	dU = m.G1
	if dU == 0 {
		goto ac
	}
	a7 = as
	a8 = A
ad:
	a9 = a7
	at = a8
ae:
	dY = m.G1
	if dY == 0 {
		goto af
	}
	Y = a9
ag:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	d2 = m.G1
	if d2 == 0 {
		goto aj
	}
	q = Y
	ba = at
ak:
	d3 = m.G1
	if d3 == 0 {
		goto al
	}
	B = ba
am:
	eb = m.G1
	if B != 0 {
		goto an
	}
	bb = 1
ao:
	if bb != 0 {
		goto ap
	}
aq:
	ef = m.G1
	if ef == 0 {
		goto ar
	}
	Z = q
as:
	eh = m.G1
	if eh == 0 {
		goto at
	}
	aa = Z
au:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
	au = aa
aw:
	em = m.G1
	if em == 0 {
		goto ax
	}
	be = au
	bf = B
ay:
	bg = be
	av = bf
az:
	eq = m.G1
	if eq == 0 {
		goto aA
	}
	ab = bg
aB:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 9) != 0 {
		goto aC
	}
aD:
	eu = m.G1
	if eu == 0 {
		goto aE
	}
	C = ab
	bh = av
aF:
	ev = m.G1
	if ev == 0 {
		goto aG
	}
	H = bh
aH:
	ex = m.G1
	if H != 0 {
		goto aI
	}
	bi = 1
aJ:
	if bi != 0 {
		goto aK
	}
aL:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 11) != 0 {
		goto aM
	}
aN:
	eD = m.G1
	if eD == 0 {
		goto aO
	}
	aw = C
	ax = H
aP:
	eE = m.G1
	if eE == 0 {
		goto aQ
	}
	ay = aw
aR:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 12) != 0 {
		goto aS
	}
aT:
	eH = m.G1
	if eH == 0 {
		goto aU
	}
	I = ay
	bk = ax
aV:
	eI = m.G1
	if eI == 0 {
		goto aW
	}
	aA = bk
aX:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 13) != 0 {
		goto aY
	}
aZ:
	eN = m.G1
	if eN == 0 {
		goto a0
	}
	d = I
	bl = aA
a1:
	eO = m.G1
	if eO == 0 {
		goto a2
	}
	l = bl
	ac = n
a3:
	eP = m.G1
	if eP == 0 {
		goto a4
	}
	D = ac
a5:
	eQ = m.G1
	if eQ == 0 {
		goto a6
	}
	ad = D
a7:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(f == 14) != 0 {
		goto a8
	}
a9:
	eY = m.G1
	if eY == 0 {
		E = ad
		goto f
	}
	aB = ad
g:
	eZ = m.G1
	if eZ == 0 {
		goto ba
	}
	ae = aB
bb:
	e1 = m.G1
	if e1 == 0 {
		goto bc
	}
	af = ae
bd:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 15) != 0 {
		goto be
	}
	aC = af
bf:
	e6 = m.G1
	if e6 == 0 {
		goto bg
	}
	bq = aC
bh:
	br = bq
bi:
	fb = m.G1
	if fb == 0 {
		goto bj
	}
	ag = br
bk:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 16) != 0 {
		goto bl
	}
bm:
	aD = ag
bn:
	ff = m.G1
	if ff|d == 0 {
		ah = aD
		goto h
	}
	E = aD
f:
	fg = m.G1
	if fg == 0 {
		goto bo
	}
bp:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 17) != 0 {
		goto bq
	}
br:
	fp = m.G1
	if fp == 0 {
		goto bs
	}
	ah = E
h:
	fq = m.G1
	if fq == 0 {
		goto bt
	}
	ai = d
bu:
	fs = m.G1
	if fs == 0 {
		goto bv
	}
	aj = ai
bw:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 18) != 0 {
		goto bx
	}
	aE = aj
by:
	fx = m.G1
	if fx == 0 {
		goto bz
	}
	bt = aE
bA:
	bu = bt
bB:
	fC = m.G1
	if fC == 0 {
		goto bC
	}
	aF = bu
bD:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 19) != 0 {
		goto bE
	}
b:
	m.StepsLeft = b
	return
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	bB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g = bA
	al = bD
	c = bB
	n = bC
	goto k
a:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = k
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = j
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 16
	m.StepsLeft = b
	return
l:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f = bK
	goto m
n:
	r = al
	goto o
p:
	switch r {
	case 0:
		d = g
		bl = r
		goto a1
	case 1:
		I = g
		bk = r
		goto aV
	case 2:
	case 3, 9:
		goto u
	case 4:
		aw = g
		ax = r
		goto aP
	case 5:
		C = g
		bh = r
		goto aF
	default:
		goto b
	case 7:
		ar = g
		a2 = r
		goto P
	case 8:
		q = g
		ba = r
		goto ak
	}
	goto q
r:
	bO = m.G1
	if bO == 2 {
		goto bF
	}
	e = g
	aH = F
	aI = F
	o = c
bG:
	bX = m.G1
	if bX == 2 {
		goto bH
	}
	t = F
bI:
	b4 = m.G1
	if b4 == 0 {
		goto bJ
	}
	v = aH
	p = aI
bK:
	b6 = m.G1
	if b6 == 0 {
		goto bL
	}
	G = v
bM:
	cd = m.G1
	if G != 0 {
		goto bN
	}
	aK = 1
bO:
	if aK != 0 {
		goto bP
	}
bQ:
	ch = m.G1
	if ch == 0 {
		goto bR
	}
	L = G
bS:
	cj = m.G1
	if cj == 0 {
		goto bT
	}
	N = L
bU:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(t == 1) != 0 {
		goto bV
	}
	am = N
bW:
	co = m.G1
	if co == 0 {
		goto bX
	}
	aO = am
bY:
	aP = aO
bZ:
	ct = m.G1
	if ct == 0 {
		goto b0
	}
	O = aP
b1:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(t == 2) != 0 {
		goto b2
	}
b3:
	u = O
d:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto b4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(cz) <= uint32(o) {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(cA) <= uint32(o) {
		goto b5
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if uint32(o) < uint32(cC) {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+360))
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = o
e:
	c7 = m.G1
	if c7 == 1 {
		h = g
		i = r
		j = n
		k = 0
		goto a
	}
	goto s
bF:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	bU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	e = bT
	aH = bW
	aI = bU
	o = bV
	goto bG
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = y
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = p
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	goto e
bH:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	t = b3
	goto bI
bJ:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	v = base.B2i32(b5&16 == 0)
	p = aJ
	goto bK
bL:
	if v != 0 {
		u = v
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(b7) <= uint32(p) {
		goto b6
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(b8) <= uint32(p) {
		goto b7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(p) < uint32(ca)) {
		cb = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(p))) = cb
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = p
		u = v
		goto d
	}
b6:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+552))
	G = base.B2i32(cc == 0)
	goto bM
b7:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = p
	u = v
	goto d
bN:
	aK = cd
	goto bO
bP:
	ce = m.G1
	aL = 0
	if base.B2i32(ce == aL)|base.B2i32(t == aL) != 0 {
		goto b8
	}
b9:
	cg = m.G1
	if cg == 0 {
		u = G
		goto d
	}
	goto bQ
b8:
	m.StepsLeft = b - 1
	Fn1582(m, e, p)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		w = e
		x = G
		y = 0
		goto c
	}
	goto b9
bR:
	ci = *(*int32)(unsafe.Add(a, _consts[29]))
	L = base.B2i32(ci == 0)
	goto bS
bT:
	if L != 0 {
		aP = L
		goto bZ
	}
	ck = *(*int32)(unsafe.Add(a, _consts[31]))
	N = ck
	goto bU
bV:
	m.StepsLeft = b - 1
	cm = m.T0[N].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cn = m.G1
	if cn == aM {
		w = e
		x = N
		y = aM
		goto c
	}
	am = cm
	goto bW
bX:
	cp = 18703064
	cq = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cq - am
	cr = 18703100
	cs = *(*int32)(unsafe.Add(a, _consts[33]))
	aN = cs - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = aN
	aO = aN
	goto bY
b0:
	cu = *(*int32)(unsafe.Add(a, _consts[30]))
	O = cu
	goto b1
b2:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		w = e
		x = O
		y = 2
		goto c
	}
	goto b3
b4:
	aQ = p
ca:
	if aQ != 0 {
		goto cb
	}
	aR = 1
cc:
	if aR != 0 {
		goto cd
	}
ce:
	cI = m.G1
	if cI == 0 {
		goto cf
	}
	P = e
cg:
	cK = m.G1
	if cK == 0 {
		goto ch
	}
	Q = P
ci:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(t == 4) != 0 {
		goto cj
	}
	an = Q
ck:
	cP = m.G1
	if cP == 0 {
		goto cl
	}
	aT = an
cm:
	aU = aT
cn:
	cU = m.G1
	if cU == 0 {
		goto co
	}
	ao = aU
cp:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(t == 5) != 0 {
		goto cq
	}
cr:
	goto e
i:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+552))
	aQ = base.B2i32(cE == 0)
	goto ca
b5:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = o
	goto e
cb:
	aR = cx
	goto cc
cd:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(t == 3) != 0 {
		goto cs
	}
ct:
	cH = m.G1
	if cH == 0 {
		goto e
	}
	goto ce
cs:
	m.StepsLeft = b - 1
	Fn1582(m, e, o)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		w = e
		x = u
		y = 3
		goto c
	}
	goto ct
cf:
	cJ = *(*int32)(unsafe.Add(a, _consts[29]))
	P = base.B2i32(cJ == 0)
	goto cg
ch:
	if P != 0 {
		aU = P
		goto cn
	}
	cL = *(*int32)(unsafe.Add(a, _consts[31]))
	Q = cL
	goto ci
cj:
	m.StepsLeft = b - 1
	cN = m.T0[Q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		w = Q
		x = u
		y = 4
		goto c
	}
	an = cN
	goto ck
cl:
	cQ = 18703064
	cR = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cR - an
	cS = 18703100
	cT = *(*int32)(unsafe.Add(a, _consts[33]))
	aS = cT - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = aS
	aT = aS
	goto cm
co:
	cV = *(*int32)(unsafe.Add(a, _consts[30]))
	ao = cV
	goto cp
cq:
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		w = ao
		x = u
		y = 5
		goto c
	}
	goto cr
t:
	m.StepsLeft = b
	return
v:
	if c == 0 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(da) <= uint32(c) {
		goto cu
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(db) <= uint32(c) {
		goto cv
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(c) < uint32(dd)) {
		de = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = de
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = c
		m.StepsLeft = b
		return
	}
cu:
	df = *(*int32)(unsafe.Add(a, uint32(g)+552))
	z = base.B2i32(df == 0)
	goto w
cv:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = c
	m.StepsLeft = b
	return
x:
	aV = dg
	goto y
z:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 1) != 0 {
		goto cw
	}
cx:
	dj = m.G1
	if dj == 0 {
		goto cy
	}
	goto A
cw:
	m.StepsLeft = b - 1
	Fn1582(m, g, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	di = m.G1
	if di == aW {
		h = g
		i = z
		j = n
		k = aW
		goto a
	}
	goto cx
cy:
	m.StepsLeft = b
	return
B:
	dl = *(*int32)(unsafe.Add(a, _consts[29]))
	S = base.B2i32(dl == 0)
	goto C
D:
	if S != 0 {
		a1 = S
		aq = z
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, _consts[31]))
	T = dn
	goto E
F:
	m.StepsLeft = b - 1
	dp = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		h = T
		i = z
		j = n
		k = 2
		goto a
	}
	ap = dp
	goto G
H:
	ds = 18703064
	aX = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = aX - ap
	dt = 18703100
	du = *(*int32)(unsafe.Add(a, _consts[33]))
	aY = du - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = aY
	aZ = aY
	a0 = aX
	goto I
K:
	dw = *(*int32)(unsafe.Add(a, _consts[30]))
	U = dw
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		h = U
		i = aq
		j = n
		k = 3
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return
Q:
	if c == 0 {
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ar)+552))
	if dB != 0 {
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = dC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(s)+380))
	if uint32(dD) <= uint32(c) {
		goto cz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)+372))
	if uint32(dE) <= uint32(c) {
		goto cA
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)+376))
	if !(uint32(c) < uint32(dG)) {
		dH = *(*int32)(unsafe.Add(a, uint32(s)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = dH
		*(*int32)(unsafe.Add(a, uint32(s)+360)) = c
		m.StepsLeft = b
		return
	}
cz:
	dI = *(*int32)(unsafe.Add(a, uint32(s)+552))
	V = s
	A = base.B2i32(dI == 0)
	goto R
cA:
	dF = *(*int32)(unsafe.Add(a, uint32(s)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	*(*int32)(unsafe.Add(a, uint32(s)+368)) = c
	m.StepsLeft = b
	return
S:
	a4 = dJ
	goto T
U:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 4) != 0 {
		goto cB
	}
cC:
	dM = m.G1
	if dM == 0 {
		goto cD
	}
	goto V
cB:
	m.StepsLeft = b - 1
	Fn1582(m, V, c)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		h = V
		i = A
		j = n
		k = 4
		goto a
	}
	goto cC
cD:
	m.StepsLeft = b
	return
W:
	dO = *(*int32)(unsafe.Add(a, _consts[29]))
	W = base.B2i32(dO == 0)
	goto X
Y:
	if W != 0 {
		a9 = W
		at = A
		goto ae
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[31]))
	X = dQ
	goto Z
aa:
	m.StepsLeft = b - 1
	dS = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = X
		i = A
		j = n
		k = 5
		goto a
	}
	as = dS
	goto ab
ac:
	dV = 18703064
	a5 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = a5 - as
	dW = 18703100
	dX = *(*int32)(unsafe.Add(a, _consts[33]))
	a6 = dX - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = a6
	a7 = a6
	a8 = a5
	goto ad
af:
	dZ = *(*int32)(unsafe.Add(a, _consts[30]))
	Y = dZ
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = Y
		i = at
		j = n
		k = 6
		goto a
	}
	goto ai
aj:
	m.StepsLeft = b
	return
al:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if d4&16 == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+380))
	if uint32(d5) <= uint32(c) {
		goto cE
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+372))
	if uint32(d6) <= uint32(c) {
		goto cF
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+376))
	if !(uint32(c) < uint32(d8)) {
		d9 = *(*int32)(unsafe.Add(a, uint32(q)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = d9
		*(*int32)(unsafe.Add(a, uint32(q)+360)) = c
		m.StepsLeft = b
		return
	}
cE:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+552))
	B = base.B2i32(ea == 0)
	goto am
cF:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	*(*int32)(unsafe.Add(a, uint32(q)+368)) = c
	m.StepsLeft = b
	return
an:
	bb = eb
	goto ao
ap:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 7) != 0 {
		goto cG
	}
cH:
	ee = m.G1
	if ee == 0 {
		goto cI
	}
	goto aq
cG:
	m.StepsLeft = b - 1
	Fn1582(m, q, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = q
		i = B
		j = n
		k = 7
		goto a
	}
	goto cH
cI:
	m.StepsLeft = b
	return
ar:
	eg = *(*int32)(unsafe.Add(a, _consts[29]))
	Z = base.B2i32(eg == 0)
	goto as
at:
	if Z != 0 {
		bg = Z
		av = B
		goto az
	}
	ei = *(*int32)(unsafe.Add(a, _consts[31]))
	aa = ei
	goto au
av:
	m.StepsLeft = b - 1
	ek = m.T0[aa].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		h = aa
		i = B
		j = n
		k = 8
		goto a
	}
	au = ek
	goto aw
ax:
	en = 18703064
	bc = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bc - au
	eo = 18703100
	ep = *(*int32)(unsafe.Add(a, _consts[33]))
	bd = ep - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = bd
	be = bd
	bf = bc
	goto ay
aA:
	er = *(*int32)(unsafe.Add(a, _consts[30]))
	ab = er
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		h = ab
		i = av
		j = n
		k = 9
		goto a
	}
	goto aD
aE:
	m.StepsLeft = b
	return
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(C)+552))
	H = ew
	goto aH
aI:
	bi = ex
	goto aJ
aK:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 10) != 0 {
		goto cJ
	}
cK:
	eA = m.G1
	if eA == 0 {
		goto cL
	}
	goto aL
cJ:
	m.StepsLeft = b - 1
	Fn1706(m, c)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		h = C
		i = H
		j = n
		k = 10
		goto a
	}
	goto cK
cL:
	m.StepsLeft = b
	return
aM:
	m.StepsLeft = b - 1
	Fn1940(m, C, c)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		h = C
		i = H
		j = n
		k = 11
		goto a
	}
	goto aN
aO:
	m.StepsLeft = b
	return
aQ:
	bj = *(*int32)(unsafe.Add(a, uint32(aw)+552))
	if bj != 0 {
		goto b
	}
	ay = bj
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1680(m, c)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		h = ay
		i = ax
		j = n
		k = 12
		goto a
	}
	goto aT
aU:
	m.StepsLeft = b
	return
aW:
	if c == 0 {
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+552))
	if eJ != 0 {
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = eK - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	if az != 0 {
		goto b
	}
	aA = az
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1579(m, I, c)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = I
		i = aA
		j = n
		k = 13
		goto a
	}
	goto aZ
a0:
	m.StepsLeft = b
	return
a2:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = bm
	ac = base.B2i32(bm == 0)
	goto a3
a4:
	if ac != 0 {
		aD = ac
		goto bn
	}
	D = base.B2i32(d == 0)
	goto a5
a6:
	if D != 0 {
		aB = D
		goto g
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(eR) <= uint32(l) {
		goto cM
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(eS) <= uint32(l) {
		goto cN
	}
	eU = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(l) < uint32(eU)) {
		eV = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(l))) = eV
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = l
		E = D
		goto f
	}
cM:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+552))
	bo = base.B2i32(bn == 0)
	if bn == 0 {
		aB = bo
		goto g
	}
	ad = bo
	goto a7
cN:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(l))) = eT
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = l
	E = D
	goto f
a8:
	m.StepsLeft = b - 1
	Fn1582(m, d, l)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		h = d
		i = l
		j = ad
		k = 14
		goto a
	}
	goto a9
ba:
	e0 = *(*int32)(unsafe.Add(a, _consts[29]))
	ae = base.B2i32(e0 == 0)
	goto bb
bc:
	if ae != 0 {
		br = ae
		goto bi
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[31]))
	af = e2
	goto bd
be:
	m.StepsLeft = b - 1
	e4 = m.T0[af].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		h = d
		i = l
		j = af
		k = 15
		goto a
	}
	aC = e4
	goto bf
bg:
	e7 = 18703064
	e8 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = e8 - aC
	e9 = 18703100
	fa = *(*int32)(unsafe.Add(a, _consts[33]))
	bp = fa - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = bp
	bq = bp
	goto bh
bj:
	fc = *(*int32)(unsafe.Add(a, _consts[30]))
	ag = fc
	goto bk
bl:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		h = d
		i = l
		j = ag
		k = 16
		goto a
	}
	goto bm
bo:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(fh) <= uint32(c) {
		goto cO
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(fi) <= uint32(c) {
		goto cP
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(fk)) {
		fl = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = fl
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
cO:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if fm == 0 {
		ah = E
		goto h
	}
	goto bp
cP:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = fj
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
bq:
	m.StepsLeft = b - 1
	Fn1582(m, d, c)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = d
		i = l
		j = E
		k = 17
		goto a
	}
	goto br
bs:
	m.StepsLeft = b
	return
bt:
	fr = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = base.B2i32(fr == 0)
	goto bu
bv:
	if ai != 0 {
		bu = ai
		goto bB
	}
	ft = *(*int32)(unsafe.Add(a, _consts[31]))
	aj = ft
	goto bw
bx:
	m.StepsLeft = b - 1
	fv = m.T0[aj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		h = aj
		i = l
		j = ah
		k = 18
		goto a
	}
	aE = fv
	goto by
bz:
	fy = 18703064
	fz = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = fz - aE
	fA = 18703100
	fB = *(*int32)(unsafe.Add(a, _consts[33]))
	bs = fB - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = bs
	bt = bs
	goto bA
bC:
	fD = *(*int32)(unsafe.Add(a, _consts[30]))
	aF = fD
	goto bD
bE:
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = aF
		i = l
		j = ah
		k = 19
		goto a
	}
	goto b
	goto b
}
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, gQ, gR, gS, gT, gU, f, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, g9, ha, s, c, h, i, k, n, ed, ee, ef int32
	var bc, eg, af, aa, ag, ab, A, hb, hc, hd, he, hf, hg, hh, t, hi int32
	var hj, eh, hk, b4, hl, b5, hm, ei, b6, hn, cY, aP, ej, ek, el, em int32
	var cZ, en, eo, ep, c0, eq, er, ho, bd, c1, es, B, C, c2, d, hp int32
	var et, hq, hr, hs, ht, c3, hu, eu, aQ, hv, b7, hw, hx, hy, hz, c4 int32
	var hA, hB, ev, hC, be, b8, aR, hD, ew, hE, ex, hF, hG, b9, hH, hI int32
	var ca, hJ, hK, ey, hL, bf, hM, ez, hN, cb, bg, e, bh, hO, eA, hP int32
	var cc, av, c5, c6, eB, hQ, eC, cd, c7, ce, cf, cg, hR, hS, hT, c8 int32
	var hU, aS, bi, bj, bk, aT, hV, eD, eE, eF, ah, c9, hW, p, l, D int32
	var u, v, hX, hY, eG, eH, ac, eI, hZ, E, h0, eJ, eK, eL, eM, da int32
	var w, aU, ch, h1, ci, cj, bl, h2, eN, eO, eP, eQ, bm, bn, bo, eR int32
	var eS, eT, eU, eV, db, h3, ck, eW, h4, cl, h5, cm, h6, eX, cn, h7 int32
	var dc, aV, eY, eZ, e0, e1, dd, e2, e3, e4, de, e5, e6, h8, bp, e7 int32
	var df, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aw, fi, j, fj, fk int32
	var ax, ay, q, az, aA, h9, ia, co, ib, cp, ic, fl, cq, id, dg, aW int32
	var fm, fn, fo, fp, dh, fq, fr, fs, di, ft, fu, ie, bq, dj, br, bs int32
	var ig, cr, ih, cs, ii, ct, ij, dk, aX, fv, fw, fx, fy, dl, fz, fA int32
	var fB, dm, fC, fD, ik, bt, fE, F, bu, x, il, im, dn, in, do, io int32
	var fF, ip, fG, fH, iq, fI, fJ, fK, dp, fL, cu, dq, ai, cv, aB, aC int32
	var ir, cw, ad, is, cx, it, cy, iu, fM, cz, iv, dr, aY, fN, fO, fP int32
	var fQ, ds, fR, fS, fT, dt, fU, fV, iw, bv, fW, cA, du, dv, fX, ix int32
	var iy, fY, dw, fZ, dx, iz, f0, f1, dy, dz, dA, bw, dB, cB, cC, iA int32
	var iB, iC, dC, iD, dD, bx, f2, cD, iE, cE, iF, by, cF, iG, iH, iI int32
	var dE, iJ, f3, dF, f4, iK, f5, f6, f7, aj, aZ, ak, al, am, an, ao int32
	var ap, iL, dG, dH, dI, dJ, iM, aD, aq, r, ar, bz, aE, aF, aG, aH int32
	var aI, aJ, iN, iO, bA, iP, f8, iQ, iR, iS, cG, iT, iU, cH, iV, iW int32
	var iX, iY, bB, iZ, dK, dL, i0, f9, dM, ga, gb, gc, gd, ge, as, dN int32
	var bC, bD, bE, bF, aK, bG, aL, bH, bI, i1, i2, bJ, i3, gf, i4, i5 int32
	var i6, cI, i7, gg, cJ, i8, cK, cL, gh, dO, cM, gi, dP, dQ, dR, cN int32
	var gj, cO, cP, dS, gk, dT, dU, i9, dV, bK, ja, gl, gm, dW, dX, gn int32
	var jb, cQ, dY, jc, jd, je, gp, cR, bL, a0, bM, a1, a2, bN, a3, a4 int32
	var bO, a5, bP, bQ, a6, bR, bS, jf, aM, jg, jh, ji, jj, gq, jk, cS int32
	var bT, cT, jl, jm, cU, jn, jo, jp, dZ, jq, jr, js, jt, ju, gr, gs int32
	var gt, gu, jv, jw, d0, jx, jy, d1, d2, d3, d4, d5, d6, jz, bU, bV int32
	var jA, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, jB, jC, jD, jE, jF, jG, g, jH, jI, jJ, gv int32
	var gw, jK, jL, a7, gx, ae, gy, gz, gA, gB, d7, bW, gC, gD, gE, gF int64
	var gG, gH, d8, gI, gJ, bX, a8, cV, a9, gK, jM, jN, d9, ea, cW, ba int64
	var eb, y, o, ec, gL, at, bY, gM, gN, bZ, gO, gP, aN, aO, bb, au int64
	var cX, b0, b1, b2, b3, Y, Z int64
	_, _ = jr, jt
	z = 0
	gw = 0
	gQ = m.G1
	if gQ == 2 {
		goto J
	}
	s = l0
	c = l1
	h = l2
	i = l3
	k = l4
	n = l5
	ed = z
	ee = z
	ef = z
	bc = z
	eg = z
	af = z
	aa = z
	ag = z
	ab = z
	A = z
	a7 = gw
	gx = gw
K:
	hb = m.G1
	if hb == 2 {
		goto L
	}
	t = z
M:
	hi = m.G1
	if hi == 0 {
		goto N
	}
	B = ed
	C = ee
	c2 = ef
	d = eg
	ae = gx
O:
	hp = m.G1
	if hp == 0 {
		goto P
	}
	be = B
	b8 = c2
	aR = bc
	bX = a7
	a8 = ae
Q:
	hD = m.G1
	if be != 0 {
		goto R
	}
	ew = 1
S:
	if ew == 0 {
		ca = be
		goto w
	}
	hE = m.G1
	ex = 0
	if base.B2i32(hE == ex)|base.B2i32(t == ex) != 0 {
		goto T
	}
	b9 = be
U:
	hH = m.G1
	if hH == 0 {
		goto V
	}
	ca = b9
w:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(t == 1) != 0 {
		goto W
	}
	bf = ca
X:
	hM = m.G1
	if hM == 0 {
		goto Y
	}
	cb = bf
	bg = b8
	e = af
	bh = ag
	cV = bX
Z:
	hO = m.G1
	if hO == 0 {
		goto aa
	}
	cd = s
	c7 = cb
	ce = C
	cf = aR
	cg = ab
	cW = cV
ab:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(t == 2) != 0 {
		goto ac
	}
	c8 = c7
ad:
	hU = m.G1
	if hU == 0 {
		cR = cd
		bL = c
		a0 = h
		bM = i
		a1 = k
		a2 = n
		bN = c8
		a3 = ce
		a4 = bg
		bO = cf
		a5 = d
		bP = e
		bQ = aa
		a6 = bh
		bR = cg
		bS = A
		b2 = cW
		b3 = a8
		goto r
	}
	aS = cd
	bi = c8
	bj = ce
	bk = cf
	aT = cg
	ba = cW
e:
	hV = m.G1
	if hV == 0 {
		goto ae
	}
	fa = c
	fb = bi
	fc = bj
	fd = bg
	fe = bk
	ff = aa
	fg = aT
	fh = A
	aN = ba
	aO = a8
af:
	aw = aS
	fi = fa
	j = fb
	fj = fc
	fk = fd
	ax = fe
	ay = ff
	q = bh
	az = fg
	aA = fh
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = m.G1
	if h9 == 0 {
		goto ah
	}
	F = fi
	bu = fj
	x = fk
ai:
	il = m.G1
	if il == 0 {
		goto aj
	}
	cu = j
	dq = bu
	ai = ax
	cv = ay
	aB = az
	aC = aA
ak:
	ir = m.G1
	if ir == 0 {
		goto al
	}
	bw = aw
	dB = cu
	cB = dq
	cC = cv
am:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(t == 3) != 0 {
		goto an
	}
	dC = dB
ao:
	iD = m.G1
	if iD == 0 {
		cR = bw
		bL = F
		a0 = h
		bM = i
		a1 = k
		a2 = n
		bN = dC
		a3 = cB
		a4 = x
		bO = ai
		a5 = d
		bP = e
		bQ = cC
		a6 = q
		bR = aB
		bS = aC
		b2 = aN
		b3 = aO
		goto r
	}
	dD = bw
	bx = dC
	f2 = cB
	cD = cC
ap:
	iE = m.G1
	if iE != 0 {
		goto aq
	}
	cE = base.B2i32(bx&-129 <= aB)
ar:
	iF = m.G1
	if iF == 0 {
		goto as
	}
	by = dD
	cF = cE
at:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(t == 4) != 0 {
		goto au
	}
	dE = bx
av:
	iJ = m.G1
	if iJ == 0 {
		cR = by
		bL = F
		a0 = h
		bM = i
		a1 = k
		a2 = n
		bN = dE
		a3 = cF
		a4 = x
		bO = ai
		a5 = d
		bP = e
		bQ = cD
		a6 = q
		bR = aB
		bS = aC
		b2 = aN
		b3 = aO
		goto r
	}
	f3 = by
	dF = dE
	f4 = cF
aw:
	iK = m.G1
	if iK == 0 {
		goto ax
	}
	f6 = f4
	f7 = q
ay:
	aj = f3
	aZ = dF
	ak = f6
	al = ai
	am = cD
	an = f7
	ao = aB
	ap = aC
c:
	iL = m.G1
	if iL == 0 {
		goto az
	}
	dI = F
	dJ = aZ
aA:
	iM = m.G1
	if iM == 0 {
		as = aj
		dN = dI
		bC = dJ
		bD = ak
		bE = x
		bF = al
		aK = e
		bG = am
		aL = an
		bH = ao
		bI = ap
		b0 = aN
		b1 = aO
		goto x
	}
	aD = aj
	aq = dI
	r = dJ
	ar = ak
	bz = x
	aE = al
	aF = e
	aG = am
	aH = an
	aI = ao
	aJ = ap
	bb = aN
	au = aO
f:
	iN = m.G1
	if iN == 0 {
		goto aB
	}
	bA = bz
aC:
	iP = m.G1
	if bA != 0 {
		goto aD
	}
	f8 = 1
aE:
	if f8 == 0 {
		cH = bA
		goto y
	}
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(t == 5) != 0 {
		goto aF
	}
	cG = bA
aG:
	iT = m.G1
	if iT == 0 {
		goto aH
	}
	cH = cG
y:
	iV = m.G1
	if iV != 0 {
		goto aI
	}
	cX = au + 8
aJ:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(t == 6) != 0 {
		goto aK
	}
	bB = cH
aL:
	iZ = m.G1
	if iZ == 0 {
		goto aM
	}
	gb = aq
	gc = bB
	gd = aF
	ge = aH
aN:
	as = aD
	dN = gb
	bC = r
	bD = ar
	bE = gc
	bF = aE
	aK = gd
	bG = aG
	aL = ge
	bH = aI
	bI = aJ
	b0 = cX
	b1 = au
x:
	i1 = m.G1
	if i1 == 0 {
		goto aO
	}
	bJ = dN
aP:
	i3 = m.G1
	if bJ != 0 {
		goto aQ
	}
	gf = 1
aR:
	if gf != 0 {
		goto aS
	}
	cJ = bJ
aT:
	i8 = m.G1
	if i8 == 0 {
		goto aU
	}
	gk = bC
aV:
	dT = cJ
	dU = gk
aW:
	i9 = m.G1
	if i9 == 0 {
		goto aX
	}
	dV = dT
	bK = dU
z:
	ja = m.G1
	if ja == 0 {
		goto aY
	}
	gm = bD
aZ:
	dW = dV
	dX = bK
	gn = gm
a0:
	jb = m.G1
	if jb == 0 {
		goto a1
	}
	cQ = as
	dY = gn
a2:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(t == 8) != 0 {
		goto a3
	}
	gp = dX
a4:
	cR = cQ
	bL = dW
	a0 = h
	bM = i
	a1 = k
	a2 = n
	bN = gp
	a3 = dY
	a4 = bE
	bO = bF
	a5 = d
	bP = aK
	bQ = bG
	a6 = aL
	bR = bH
	bS = bI
	b2 = b0
	b3 = b1
r:
	jf = m.G1
	if jf == 0 {
		goto a5
	}
	cS = cR
	bT = bN
	cT = bP
a6:
	jl = m.G1
	if jl == 0 {
		goto a7
	}
	cU = cS
a8:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(t == 9) != 0 {
		goto a9
	}
	dZ = a4
ba:
	jq = m.G1
	if jq == 0 {
		goto bb
	}
	gs = cU
bc:
	gt = gs
	gu = dZ
bd:
	jv = m.G1
	if jv == 0 {
		goto be
	}
	d0 = gt
bf:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(t == 10) != 0 {
		goto bg
	}
bh:
	d1 = a0
	d2 = a1
	d3 = a3
	d4 = a5
	d5 = cT
	d6 = a6
A:
	jz = m.G1
	if jz == 0 {
		goto bi
	}
bj:
	bU = d3
	bV = d4
g:
	jA = m.G1
	if jA == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 80
	gU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(f)))
	gW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	jK = *(*int64)(unsafe.Add(a, uint32(f)+36))
	jL = *(*int64)(unsafe.Add(a, uint32(f)+44))
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	ha = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = gV
	c = ha
	h = gW
	i = gX
	k = gY
	n = gZ
	ed = g0
	ee = g1
	ef = g2
	bc = g3
	eg = g4
	af = g5
	aa = g6
	ag = g7
	ab = g8
	A = g9
	a7 = jK
	gx = jL
	goto K
a:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = X
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	jG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = W
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 80
	m.StepsLeft = b
	return 0
L:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	t = hh
	goto M
N:
	hj = m.G0
	eh = hj + -64
	m.G0 = eh
	if c&3 == 0 {
		aP = c
		goto h
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hk == 0 {
		goto bl
	}
	b4 = c + 1
	if b4&3 == 0 {
		aP = b4
		goto h
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if hl == 0 {
		bd = b4
		goto i
	}
	b5 = c + 2
	if b5&3 == 0 {
		aP = b5
		goto h
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if hm == 0 {
		bd = b5
		goto i
	}
	ei = 3
	b6 = c + ei
	if b6&ei == 0 {
		aP = b6
		goto h
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if hn == 0 {
		bd = b6
		goto i
	}
	cY = c + 4
	if cY&3 != 0 {
		bd = cY
		goto i
	}
	aP = cY
h:
	ej = aP - 5
	ek = aP - 4
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = 4
	em = ej + el
	cZ = ek + el
	en = *(*int32)(unsafe.Add(a, uint32(cZ)))
	eo = -2139062144
	if (16843008-en|en)&eo == eo {
		ej = em
		ek = cZ
		goto bm
	}
	ep = em
	c0 = cZ
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = 1
	er = ep + eq
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if ho != 0 {
		ep = er
		c0 = c0 + eq
		goto bn
	}
	bd = er
i:
	c1 = bd - c
bo:
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	B = c1
	C = es
	c2 = es & 64
	d = eh
	ae = base.I64_extend_i32_u(c1)
	goto O
bl:
	c1 = 0
	goto bo
P:
	if c2 == 0 {
		goto bp
	}
	hs = base.B2i32(uint32(B) < 5)
	if uint32(B) < 5 {
		aD = s
		aq = c
		r = B
		ar = C
		bz = hs
		aE = bc
		aF = af
		aG = aa
		aH = ag
		aI = ab
		aJ = A
		bb = a7
		au = ae
		goto f
	}
bq:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	c3 = ht ^ 58
	hu = *(*int32)(unsafe.Add(a, uint32(c)))
	eu = c3 | (hu ^ 1701603686)
	if eu != 0 {
		aD = s
		aq = c
		r = B
		ar = C
		bz = eu
		aE = c3
		aF = af
		aG = aa
		aH = ag
		aI = ab
		aJ = A
		bb = a7
		au = ae
		goto f
	}
	gy = ae & 3
	gz = ae + 8
	if uint32(B-1) < 3 {
		goto br
	}
	aQ = c
	gA = gz
	gB = 0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+3))))
	b7 = 38
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+2))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+1))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	d7 = base.I64_extend_i32_u(base.B2i32(hv == b7)) + (base.I64_extend_i32_u(base.B2i32(hw == b7)) + (base.I64_extend_i32_u(base.B2i32(hx == b7)) + (base.I64_extend_i32_u(base.B2i32(hy == b7)) + gA)))
	bW = gB + 4
	hz = base.B2i32(ae&4294967292 != bW)
	if ae&4294967292 != bW {
		aQ = aQ + 4
		gA = d7
		gB = bW
		goto bs
	}
	if gy == 0 {
		ev = hz
		gI = d7
		gJ = bW
		goto bt
	}
	gC = d7
	gD = bW
bu:
	c4 = base.I32_wrap_i64(gD) + c
	gE = gC
	gF = gy
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	gG = base.I64_extend_i32_u(base.B2i32(hA == 38))
	gH = gG + gE
	d8 = gF - 1
	hB = base.B2i32(d8 != 0)
	if d8 != 0 {
		c4 = c4 + 1
		gE = gH
		gF = d8
		goto bv
	}
	ev = hB
	gI = gH
	gJ = gG
bt:
	hC = *(*int32)(unsafe.Add(a, _consts[34]))
	be = hC
	b8 = ev
	aR = c3
	bX = gI
	a8 = gJ
	goto Q
bp:
	et = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	hq = base.B2i32(et == 0)
	if et == 0 {
		aD = s
		aq = c
		r = B
		ar = C
		bz = hq
		aE = bc
		aF = af
		aG = aa
		aH = ag
		aI = ab
		aJ = A
		bb = a7
		au = ae
		goto f
	}
	hr = base.B2i32(4 < uint32(B))
	if 4 < uint32(B) {
		goto bq
	}
	aD = s
	aq = c
	r = B
	ar = C
	bz = hr
	aE = bc
	aF = af
	aG = aa
	aH = ag
	aI = ab
	aJ = A
	bb = a7
	au = ae
	goto f
br:
	gC = gz
	gD = 0
	goto bu
R:
	ew = hD
	goto S
T:
	m.StepsLeft = b - 1
	hF = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		G = s
		H = c
		I = h
		J = i
		K = k
		L = n
		N = be
		O = C
		P = b8
		Q = aR
		R = d
		S = af
		T = aa
		U = ag
		V = ab
		W = A
		Y = bX
		Z = a8
		X = 0
		goto a
	}
	b9 = hF
	goto U
V:
	hI = base.B2i32(b9 == 0)
	if b9 == 0 {
		ca = hI
		goto w
	}
	bU = 7
	bV = d
	goto g
W:
	m.StepsLeft = b - 1
	hK = Fn1588(m, bX)
	a = m.M
	b = m.StepsLeft
	ey = 1
	hL = m.G1
	if hL == ey {
		G = s
		H = c
		I = h
		J = i
		K = k
		L = n
		N = ca
		O = C
		P = b8
		Q = aR
		R = d
		S = af
		T = aa
		U = ag
		V = ab
		W = A
		Y = bX
		Z = a8
		X = ey
		goto a
	}
	bf = hK
	goto X
Y:
	if bf != 0 {
		ez = 0
		*(*int32)(unsafe.Add(a, uint32(bf))) = ez
		hN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		cb = base.B2i32(hN != 47)
		bg = ez
		e = bf + 4
		bh = C | 64
		cV = 5
		goto Z
	}
	bU = 7
	bV = d
	goto g
aa:
	if cb != 0 {
		aS = s
		bi = cb
		bj = C
		bk = aR
		aT = ab
		ba = cV
		goto e
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	hP = base.B2i32(eA != 47)
	if eA != 47 {
		aS = s
		bi = hP
		bj = C
		bk = aR
		aT = ab
		ba = cV
		goto e
	}
	cc = c + 7
	av = 0
	a9 = 7
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(av+cc))))
	c6 = base.B2i32(c5 == 0)
	if c5 == 0 {
		goto B
	}
	if c5 == 47 {
		goto B
	}
	av = av + 1
	a9 = a9 + 1
	goto bw
bx:
	gK = a9 - 7
	if 9 < uint64(gK) {
		ea = a9
		goto s
	}
	eB = base.I32_wrap_i64(gK)
	switch eB - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		ea = a9
		goto s
	case 8:
		goto by
	default:
		aS = s
		bi = av
		bj = eB
		bk = cc
		aT = c6
		ba = a9
		goto e
	}
B:
	goto bx
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	eC = c + 7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eC
	cd = eC
	c7 = av
	ce = 1
	cf = cc
	cg = c6
	cW = ea
	goto ab
by:
	jM = *(*int64)(unsafe.Add(a, uint32(c)+7))
	jN = int64(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	d9 = jM ^ 8317981851476258668 | (jN ^ 116)
	hQ = base.B2i32(d9 != 0)
	if d9 != 0 {
		ea = d9
		goto s
	}
	aS = s
	bi = av
	bj = hQ
	bk = cc
	aT = c6
	ba = 16
	goto e
ac:
	m.StepsLeft = b - 1
	hS = Fn1608(m, 16810885, d)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		G = cd
		H = c
		I = h
		J = i
		K = k
		L = n
		N = c7
		O = ce
		P = bg
		Q = cf
		R = d
		S = e
		T = aa
		U = bh
		V = cg
		W = A
		Y = cW
		Z = a8
		X = 2
		goto a
	}
	c8 = hS
	goto ad
ae:
	eD = bg
	eE = aT
	eF = A
	eb = ba
	y = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = base.I32_wrap_i64(y)
	c9 = ah + e
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(eb)+c))))
	p = hW
	l = eD
	D = eE
	u = eF
	o = eb
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = p & 255
	hX = base.B2i32(v == 0)
	if v == 0 {
		db = hX
		goto C
	}
	hY = base.B2i32(v == 35)
	if v == 35 {
		db = hY
		goto C
	}
	eG = base.I32_wrap_i64(o)
	eH = eG + c
	ec = o + 1
	if v != 37 {
		aU = u
		goto t
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ec)+c))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[15]))))
	hZ = base.B2i32(eI&8 == 0)
	if eI&8 == 0 {
		aU = hZ
		goto t
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(eH+2))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[15]))))
	if h0&8 == 0 {
		aU = E
		goto t
	}
	gL = o + 3
	eJ = 1
	eK = 7
	eL = 9
	eM = (E+int32(uint32(base.I32_extend8_s(E<<(uint(eJ)%32)))>>(uint(eK)%32))&eL)&15 | (ac+int32(uint32(base.I32_extend8_s(ac<<(uint(eJ)%32)))>>(uint(eK)%32))&eL)<<4
	if eM&255 != 0 {
		eR = eM
		eS = l
		eT = ah
		eU = ac
		eV = E
		gO = y
		gP = gL
		goto D
	}
	da = c + 3 + eG
	at = gL
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if w == 0 {
		p = w
		D = ac
		u = E
		o = at
		goto b
	}
	if w == 35 {
		p = w
		D = ac
		u = E
		o = at
		goto b
	}
	if base.B2i32(l == 0)&base.B2i32(w == 63) != 0 {
		p = w
		D = ac
		u = E
		o = at
		goto b
	}
	if l == 1 {
		goto bB
	}
	if l != 2 {
		goto E
	}
	if w == 38 {
		p = w
		D = ac
		u = E
		o = at
		goto b
	}
E:
	da = da + 1
	at = at + 1
	goto bA
bC:
	if l == 1 {
		goto bD
	}
	ck = ah
bE:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(e+ck))) = eW
	if e&3 == eW {
		aV = e
		goto j
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h4 == 0 {
		goto bF
	}
	cl = e + 1
	if cl&3 == 0 {
		aV = cl
		goto j
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if h5 == 0 {
		bp = cl
		goto k
	}
	cm = e + 2
	if cm&3 == 0 {
		aV = cm
		goto j
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if h6 == 0 {
		bp = cm
		goto k
	}
	eX = 3
	cn = e + eX
	if cn&eX == 0 {
		aV = cn
		goto j
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if h7 == 0 {
		bp = cn
		goto k
	}
	dc = e + 4
	if dc&3 != 0 {
		bp = dc
		goto k
	}
	aV = dc
j:
	eY = aV - 5
	eZ = aV - 4
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = 4
	e1 = eY + e0
	dd = eZ + e0
	e2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	e3 = -2139062144
	if (16843008-e2|e2)&e3 == e3 {
		eY = e1
		eZ = dd
		goto bG
	}
	e4 = e1
	de = dd
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = 1
	e6 = e4 + e5
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if h8 != 0 {
		e4 = e6
		de = de + e5
		goto bH
	}
	bp = e6
k:
	e7 = bp - e
bI:
	df = e7 + e + 1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	e9 = base.B2i32(e8 == 0)
	if e8 == 0 {
		as = aS
		dN = e9
		bC = df
		bD = db
		bE = l
		bF = v
		aK = e
		bG = ck
		aL = bh
		bH = D
		bI = u
		b0 = o
		b1 = y
		goto x
	}
	fa = e9
	fb = df
	fc = db
	fd = l
	fe = v
	ff = ck
	fg = D
	fh = u
	aN = o
	aO = y
	goto af
C:
	goto bC
D:
	*(*uint8)(unsafe.Add(a, uint32(e+eT))) = uint8(eR)
	eD = eS
	eE = eU
	eF = eV
	eb = gP
	y = gO + 1
	goto bz
d:
	eR = bm
	eS = bn
	eT = bo
	eU = ch
	eV = aU
	gO = bZ
	gP = ec
	goto D
F:
	bm = eP
	bn = 1
	bo = eQ
	bZ = gN
	goto d
bJ:
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(eO)
	gM = y + 1
	eP = eO
	eQ = base.I32_wrap_i64(gM)
	gN = gM
	goto F
bK:
	eN = 0
	if base.B2i32(l == eN)&base.B2i32(v == 63) == eN {
		goto bL
	}
bM:
	bm = 0
	bn = 1
	bo = ah
	bZ = y
	goto d
bN:
	if v == 38 {
		goto bJ
	}
	bm = 0
	bn = 2
	bo = ah
	bZ = y
	goto d
t:
	ch = base.B2i32(l != 1)
	if l != 1 {
		goto bK
	}
	if base.B2i32(v != 61)&base.B2i32(v != 38) != 0 {
		eP = p
		eQ = ah
		gN = y
		goto F
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c9-1))))
	if h1 == 0 {
		goto bO
	}
	goto bN
bB:
	if w == 38 {
		p = w
		D = ac
		u = E
		o = at
		goto b
	}
	if w == 61 {
		p = w
		D = ac
		u = E
		o = at
		goto b
	}
	goto E
bO:
	ci = eH
	bY = ec
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ci+cj))))
	if bl == 0 {
		goto bQ
	}
	if bl == 35 {
		goto bR
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if h2 == 38 {
		goto bS
	}
	ci = ci + 1
	bY = bY + 1
	goto bP
bQ:
	p = bl
	l = cj
	D = ch
	u = aU
	o = bY
	goto b
bR:
	p = bl
	l = cj
	D = ch
	u = aU
	o = bY
	goto b
bS:
	p = bl
	l = cj
	D = ch
	u = aU
	o = bY
	goto b
bL:
	if l != 2 {
		bm = p
		bn = l
		bo = ah
		bZ = y
		goto d
	}
	if v != 38 {
		bm = p
		bn = l
		bo = ah
		bZ = y
		goto d
	}
	goto bM
bD:
	h3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(h3)
	ck = base.I32_wrap_i64(y) + 1
	goto bE
bF:
	e7 = 0
	goto bI
ah:
	if j&3 == 0 {
		aW = j
		goto l
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ia == 0 {
		goto bT
	}
	co = j + 1
	if co&3 == 0 {
		aW = co
		goto l
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if ib == 0 {
		bq = co
		goto m
	}
	cp = j + 2
	if cp&3 == 0 {
		aW = cp
		goto l
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if ic == 0 {
		bq = cp
		goto m
	}
	fl = 3
	cq = j + fl
	if cq&fl == 0 {
		aW = cq
		goto l
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if id == 0 {
		bq = cq
		goto m
	}
	dg = j + 4
	if dg&3 != 0 {
		bq = dg
		goto m
	}
	aW = dg
l:
	fm = aW - 5
	fn = aW - 4
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = 4
	fp = fm + fo
	dh = fn + fo
	fq = *(*int32)(unsafe.Add(a, uint32(dh)))
	fr = -2139062144
	if (16843008-fq|fq)&fr == fr {
		fm = fp
		fn = dh
		goto bU
	}
	fs = fp
	di = dh
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 1
	fu = fs + ft
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if ie != 0 {
		fs = fu
		di = di + ft
		goto bV
	}
	bq = fu
m:
	dj = bq - j
bW:
	br = dj + j
	bs = br + 1
	if bs&3 == 0 {
		aX = bs
		goto n
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if ig == 0 {
		goto bX
	}
	cr = br + 2
	if cr&3 == 0 {
		aX = cr
		goto n
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if ih == 0 {
		bt = cr
		goto o
	}
	gv = 3
	cs = br + gv
	if cs&gv == 0 {
		aX = cs
		goto n
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if ii == 0 {
		bt = cs
		goto o
	}
	ct = br + 4
	if ct&3 == 0 {
		aX = ct
		goto n
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if ij == 0 {
		bt = ct
		goto o
	}
	dk = br + 5
	if dk&3 != 0 {
		bt = dk
		goto o
	}
	aX = dk
n:
	fv = aX - 5
	fw = aX - 4
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 4
	fy = fv + fx
	dl = fw + fx
	fz = *(*int32)(unsafe.Add(a, uint32(dl)))
	fA = -2139062144
	if (16843008-fz|fz)&fA == fA {
		fv = fy
		fw = dl
		goto bY
	}
	fB = fy
	dm = dl
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = 1
	fD = fB + fC
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if ik != 0 {
		fB = fD
		dm = dm + fC
		goto bZ
	}
	bt = fD
o:
	fE = bt - bs
b0:
	F = bs
	bu = dj - 3
	x = fE
	goto ai
bT:
	dj = 0
	goto bW
bX:
	fE = 0
	goto b0
aj:
	switch bu {
	case 0:
		goto b1
	case 1:
		goto b2
	case 2:
		goto b3
	default:
		aj = aw
		aZ = j
		ak = bu
		al = ax
		am = ay
		an = q
		ao = az
		ap = aA
		goto c
	}
G:
	fL = *(*int32)(unsafe.Add(a, uint32(dp)))
	cu = dp
	dq = fL
	ai = fI
	cv = base.B2i32(fL == 0)
	aB = fJ
	aC = fK
	goto ak
b2:
	fH = *(*int32)(unsafe.Add(a, uint32(j)))
	iq = base.B2i32(fH != 1701080941)
	if fH != 1701080941 {
		aj = aw
		aZ = iq
		ak = bu
		al = ax
		am = ay
		an = q
		ao = az
		ap = aA
		goto c
	}
	fI = 16802662
	fJ = q & 135
	fK = -136
	dp = 17944336
	goto G
b3:
	io = *(*int32)(unsafe.Add(a, uint32(j)))
	fF = io ^ 1751343459
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	fG = fF | (ip ^ 101)
	if fG != 0 {
		aj = aw
		aZ = fG
		ak = fF
		al = ax
		am = ay
		an = q
		ao = az
		ap = aA
		goto c
	}
	fI = 16881699
	fJ = 393216
	fK = -393217
	dp = 17944304
	goto G
b1:
	im = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	dn = im ^ 26230
	in = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	do = dn | (in ^ 115)
	if do != 0 {
		aj = aw
		aZ = do
		ak = dn
		al = ax
		am = ay
		an = q
		ao = az
		ap = aA
		goto c
	}
	aj = F
	aZ = do
	ak = dn
	al = ax
	am = ay
	an = q
	ao = az
	ap = aA
	goto c
al:
	if cv != 0 {
		dz = cu
		dA = cv
		goto H
	}
	cw = cu + 4
	ad = dq
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad&3 == 0 {
		aY = ad
		goto p
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if is == 0 {
		goto b5
	}
	cx = ad + 1
	if cx&3 == 0 {
		aY = cx
		goto p
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if it == 0 {
		bv = cx
		goto q
	}
	cy = ad + 2
	if cy&3 == 0 {
		aY = cy
		goto p
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if iu == 0 {
		bv = cy
		goto q
	}
	fM = 3
	cz = ad + fM
	if cz&fM == 0 {
		aY = cz
		goto p
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if iv == 0 {
		bv = cz
		goto q
	}
	dr = ad + 4
	if dr&3 != 0 {
		bv = dr
		goto q
	}
	aY = dr
p:
	fN = aY - 5
	fO = aY - 4
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = 4
	fQ = fN + fP
	ds = fO + fP
	fR = *(*int32)(unsafe.Add(a, uint32(ds)))
	fS = -2139062144
	if (16843008-fR|fR)&fS == fS {
		fN = fQ
		fO = ds
		goto b6
	}
	fT = fQ
	dt = ds
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = 1
	fV = fT + fU
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if iw != 0 {
		fT = fV
		dt = dt + fU
		goto b7
	}
	bv = fV
q:
	fW = bv - ad
b8:
	cA = base.B2i32(fW != x)
	if cA == 0 {
		goto b9
	}
ca:
	f0 = cw + 8
	f1 = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	if f1 != 0 {
		cw = f0
		ad = f1
		goto b4
	}
	dz = f0
	dA = cA
H:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	bw = d + 32
	dB = dz
	cB = 1
	cC = dA
	goto am
cb:
	dy = *(*int32)(unsafe.Add(a, uint32(cw)))
	if dy != 0 {
		dD = aw
		bx = dy
		f2 = iz
		cD = cA
		goto ap
	}
	dz = dy
	dA = cA
	goto H
b5:
	fW = 0
	goto b8
b9:
	if x != 0 {
		goto cc
	}
cd:
	dx = 0
ce:
	iz = base.B2i32(dx == 0)
	if dx == 0 {
		goto cb
	}
	goto ca
cc:
	du = F
	dv = ad
	fX = x
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	fY = ix - iy
	if fY != 0 {
		dx = fY
		goto ce
	}
	dw = 1
	fZ = fX - dw
	if fZ != 0 {
		du = du + dw
		dv = dv + dw
		fX = fZ
		goto cf
	}
	goto cd
an:
	m.StepsLeft = b - 1
	iB = Fn1608(m, 16817781, bw)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		G = bw
		H = F
		I = h
		J = i
		K = k
		L = n
		N = dB
		O = cB
		P = x
		Q = ai
		R = d
		S = e
		T = cC
		U = q
		V = aB
		W = aC
		Y = aN
		Z = aO
		X = 3
		goto a
	}
	dC = iB
	goto ao
aq:
	cE = f2
	goto ar
as:
	if cE != 0 {
		f3 = dD
		dF = bx
		f4 = cE
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai
	by = d + 48
	cF = 3
	goto at
au:
	m.StepsLeft = b - 1
	iH = Fn1608(m, 16817968, by)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		G = by
		H = F
		I = h
		J = i
		K = k
		L = n
		N = bx
		O = cF
		P = x
		Q = ai
		R = d
		S = e
		T = cD
		U = q
		V = aB
		W = aC
		Y = aN
		Z = aO
		X = 4
		goto a
	}
	dE = iH
	goto av
ax:
	f5 = q & aC
	f6 = f5
	f7 = f5 | dF
	goto ay
az:
	dG = F + x + 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if dH != 0 {
		aw = aj
		fi = dH
		j = dG
		fj = ak
		fk = x
		ax = al
		ay = am
		q = an
		az = ao
		aA = ap
		goto ag
	}
	dI = dH
	dJ = dG
	goto aA
aB:
	iO = *(*int32)(unsafe.Add(a, _consts[34]))
	bA = iO
	goto aC
aD:
	f8 = iP
	goto aE
aF:
	m.StepsLeft = b - 1
	iR = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		G = aD
		H = aq
		I = h
		J = i
		K = k
		L = n
		N = r
		O = ar
		P = bA
		Q = aE
		R = d
		S = aF
		T = aG
		U = aH
		V = aI
		W = aJ
		Y = bb
		Z = au
		X = 5
		goto a
	}
	cG = iR
	goto aG
aH:
	iU = base.B2i32(cG == 0)
	if cG == 0 {
		cH = iU
		goto y
	}
	bU = 7
	bV = d
	goto g
aI:
	cX = bb
	goto aJ
aK:
	m.StepsLeft = b - 1
	iX = Fn1588(m, cX)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		G = aD
		H = aq
		I = h
		J = i
		K = k
		L = n
		N = r
		O = ar
		P = cH
		Q = aE
		R = d
		S = aF
		T = aG
		U = aH
		V = aI
		W = aJ
		Y = cX
		Z = au
		X = 6
		goto a
	}
	bB = iX
	goto aL
aM:
	if bB == 0 {
		goto cg
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = dK
	dL = bB + 4
	i0 = base.B2i32(r == dK)
	if r == dK {
		dM = i0
		goto I
	}
	f9 = base.B2i32(r == 0)
	if r == 0 {
		dM = f9
		goto I
	}
	base.MemoryCopy(m, dL, aq, r)
	dM = f9
I:
	ga = r + dL
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = ga
	gc = dM
	gd = dL
	ge = ar & -65
	goto aN
cg:
	bU = 7
	bV = d
	goto g
aO:
	i2 = *(*int32)(unsafe.Add(a, _consts[34]))
	bJ = i2
	goto aP
aQ:
	gf = i3
	goto aR
aS:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(t == 7) != 0 {
		goto ch
	}
	cI = bJ
ci:
	i7 = m.G1
	if cI != 0 {
		goto cj
	}
	gg = 1
ck:
	if gg == 0 {
		dT = cI
		dU = bC
		goto aW
	}
	cJ = cI
	goto aT
ch:
	m.StepsLeft = b - 1
	i5 = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		G = as
		H = bJ
		I = h
		J = i
		K = k
		L = n
		N = bC
		O = bD
		P = bE
		Q = bF
		R = d
		S = aK
		T = bG
		U = aL
		V = bH
		W = bI
		Y = b0
		Z = b1
		X = 7
		goto a
	}
	cI = i5
	goto ci
cj:
	gg = i7
	goto ck
aU:
	cK = *(*int32)(unsafe.Add(a, _consts[36]))
	if as == 0 {
		dV = cJ
		bK = cK
		goto z
	}
	if cK == 0 {
		dV = cJ
		bK = cK
		goto z
	}
	cL = cK
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cM == 0 {
		cO = dO
		cP = cM
		goto u
	}
	if dO != cM {
		cO = dO
		cP = cM
		goto u
	}
	gi = 1
	dP = as + gi
	dQ = gh + gi
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if cN == 0 {
		cO = dR
		cP = cN
		goto u
	}
	gj = 1
	if dR == cN {
		dP = dP + gj
		dQ = dQ + gj
		goto cm
	}
	cO = dR
	cP = cN
u:
	if cP-cO == 0 {
		goto cn
	}
	dS = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if dS != 0 {
		cL = dS
		goto cl
	}
	gk = dS
	goto aV
cn:
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	d1 = h
	d2 = k
	d3 = 0
	d4 = d
	d5 = aK
	d6 = aL
	goto A
aX:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	dW = dT
	dX = dU
	gn = bD
	goto a0
aY:
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	gl = 0
	if bK != 0 {
		d1 = h
		d2 = k
		d3 = gl
		d4 = d
		d5 = aK
		d6 = aL
		goto A
	}
	gm = gl
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	cQ = d + 16
	dY = 1
	goto a2
a3:
	m.StepsLeft = b - 1
	jd = Fn1608(m, 16815162, cQ)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		G = cQ
		H = dW
		I = h
		J = i
		K = k
		L = n
		N = dX
		O = dY
		P = bE
		Q = bF
		R = d
		S = aK
		T = bG
		U = aL
		V = bH
		W = bI
		Y = b0
		Z = b1
		X = 8
		goto a
	}
	gp = jd
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN
	aM = bP - 4
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(aM+3))))
	if jg != 0 {
		goto v
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2))))
	if jh != 0 {
		goto v
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	if ji != 0 {
		goto v
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if jj == 0 {
		goto cp
	}
v:
	aM = aM - 1
	goto co
cp:
	gq = 0
	jk = *(*int32)(unsafe.Add(a, _consts[29]))
	cS = base.B2i32(jk == gq)
	bT = aM
	cT = gq
	goto a6
a7:
	if cS != 0 {
		gt = cS
		gu = a4
		goto bd
	}
	jm = *(*int32)(unsafe.Add(a, _consts[31]))
	cU = jm
	goto a8
a9:
	m.StepsLeft = b - 1
	jo = m.T0[cU].(func(*base.Module, int32) int32)(m, bT)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		G = cU
		H = bL
		I = a0
		J = bM
		K = a1
		L = a2
		N = bT
		O = a3
		P = a4
		Q = bO
		R = a5
		S = cT
		T = bQ
		U = a6
		V = bR
		W = bS
		Y = b2
		Z = b3
		X = 9
		goto a
	}
	dZ = jo
	goto ba
bb:
	jr = 18703064
	js = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = js - dZ
	jt = 18703100
	ju = *(*int32)(unsafe.Add(a, _consts[33]))
	gr = ju - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = gr
	gs = gr
	goto bc
be:
	jw = *(*int32)(unsafe.Add(a, _consts[30]))
	d0 = jw
	goto bf
bg:
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int32))(m, bT)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		G = d0
		H = bL
		I = a0
		J = bM
		K = a1
		L = a2
		N = bT
		O = a3
		P = gu
		Q = bO
		R = a5
		S = cT
		T = bQ
		U = a6
		V = bR
		W = bS
		Y = b2
		Z = b3
		X = 10
		goto a
	}
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(d2))) = d5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d6
	goto bj
bk:
	m.G0 = bV - -64
	m.StepsLeft = b
	return bU
}
func Fn1907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, g3, g4, g5, g6, g7, i, g8, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, hi, hj, c, cD, aX, el, em, en, eo, F, aY, ep, j, g, hk int32
	var hl, hm, hn, ho, hp, hq, n, hr, eq, er, hs, bA, es, d, ht, et int32
	var cE, eu, ev, bB, aZ, P, cF, Q, hu, ew, ex, bC, a0, ey, hv, hw int32
	var hx, bD, hy, ez, hz, hA, eA, bE, eB, eC, eD, eE, eF, cG, cH, cI int32
	var hB, hC, hD, eG, hE, bF, eH, cJ, hF, bG, a1, bH, bI, cK, hG, hH int32
	var hI, eI, hJ, eJ, cL, hK, hL, eK, cM, a2, I, eL, hM, eM, hN, hO int32
	var bJ, e, hP, hQ, eN, bK, bL, hR, eO, hS, a3, bM, bN, bO, hT, hU int32
	var hV, bP, hW, cN, a4, bQ, bR, R, hX, hY, hZ, eP, h0, bS, h1, h2 int32
	var ap, eQ, eR, a5, bT, cO, S, h3, eS, eT, a6, T, eU, eV, h4, eW int32
	var eX, h5, eY, h6, cP, h7, cQ, bU, h8, h9, ia, bV, ib, eZ, e0, e1 int32
	var e2, e3, e4, ic, id, e5, J, e6, cR, bW, ie, bX, ig, ih, e7, e8 int32
	var ii, H, aq, bY, ij, e9, ik, bZ, fa, fb, fc, fd, fe, b0, cS, a7 int32
	var cT, il, im, in, a8, io, a9, cU, ff, ip, fg, fh, fi, fj, cV, fk int32
	var b1, ba, iq, fl, bb, cW, U, ir, is, it, iu, iv, cX, iw, ix, cY int32
	var iy, fm, cZ, bc, fn, fo, fp, fq, fr, fs, ft, ar, as, at, au, av int32
	var aw, ax, iz, fu, fv, bd, c0, c1, c2, c3, c4, iA, iB, iC, h, c5 int32
	var c6, c7, b2, fw, fx, c8, c9, da, fy, ab, db, fz, dc, fA, dd, iD int32
	var de, df, V, dg, iE, fB, fC, fD, fE, fF, fG, iF, ac, dh, fH, di int32
	var fI, dj, iG, dk, dl, W, dm, iH, fJ, fK, fL, fM, iI, iJ, fN, fO int32
	var b3, dn, do, ad, dp, fP, dq, fQ, dr, iK, ds, dt, X, du, iL, fR int32
	var fS, fT, fU, iM, ay, fV, iN, fW, fX, fY, b4, dv, iO, iP, iQ, az int32
	var b5, iR, iS, iT, ae, iU, fZ, f0, f1, iV, f2, b6, b7, f3, af, f4 int32
	var ag, aA, iW, iX, iY, dw, f5, dx, iZ, ah, f6, be, b8, f7, b9, i0 int32
	var dy, dz, i1, dA, i2, i3, aB, i4, f8, dB, i5, ca, dC, dD, dE, dF int32
	var dG, dH, dI, i6, Y, f9, ga, gb, aC, aD, bf, bg, gc, dJ, dK, cb int32
	var i7, gd, bh, ai, i8, i9, ja, aE, jb, jc, bi, jd, ge, gf, aF, je int32
	var gg, aj, Z, dL, gh, jf, dM, cc, jg, dN, jh, ji, bj, jj, gi, gj int32
	var gk, gl, aG, K, ak, al, jk, gm, gn, dO, dP, dQ, dR, jl, gp, aH int32
	var gq, bk, dS, aa, am, gr, k, bl, jm, gs, cd, f, jn, jo, jp, gt int32
	var jq, jr, aI, gu, js, jt, gv, bm, dT, ju, gw, gx, jv, aJ, ce, L int32
	var jw, jx, dU, dV, gy, gz, cf, dW, dX, jy, jz, jA, bn, jB, dY, cg int32
	var gA, gB, dZ, gC, ch, jC, gD, bo, d0, N, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, gE, gF, gG, d1, gH, gI, jL, gJ, gK, gL, gM, aK, aL, ci int32
	var aM, aN, aO, jM, cj, gN, d2, ck, d3, d4, d5, d6, jN, gO, cl, cm int32
	var cn, aP, aQ, aR, jO, jP, gP, d7, d8, d9, jQ, ea, jR, co, cp, jS int32
	var gQ, jT, jU, bp, jV, gR, gS, cq, bq, cr, an, cs, ct, br, cu, cv int32
	var aS, cw, cx, jW, jX, jY, gT, o, p, jZ, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, j0, j1, j2, j3, j4, j5, l, j6, j7 int32
	var j8 int32
	var gU, j9, ka, bs, bt, gV, kb, cy, eb, gW, gX, bu, aT, kc, kd, ke int64
	var ec, kf, kg, gY, cz, cA, ed, ee, gZ, ef, eg, kh, eh, g0, bv, aU int64
	var ki, ei, ej, O, g1, bw, kj, kk, kl, bx, g2, km, kn, cB, by, ko int64
	var ao, ek, aV, aW, kp, kq, bz, cC, D, E int64
	G = 0
	gU = 0
	g3 = m.G1
	if g3 == 2 {
		goto l
	}
	c = l0
	cD = l1
	aX = l2
	el = G
	em = G
	en = G
	eo = G
	F = G
	aY = G
	ep = G
	j = G
	g = G
	bs = gU
	bt = gU
m:
	hk = m.G1
	if hk == 2 {
		goto n
	}
	n = G
o:
	hr = m.G1
	if hr == 0 {
		goto p
	}
	bA = el
	es = em
	d = ep
q:
	ht = m.G1
	if ht == 0 {
		goto r
	}
	bB = cD
	aZ = bA
	P = es
	cF = en
	Q = eo
s:
	hu = m.G1
	if hu == 0 {
		goto t
	}
	ew = bB
	ex = aX
u:
	bC = ew
	a0 = ex
	ey = cF
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = m.G1
	if hv == 0 {
		goto w
	}
	bD = ey
x:
	hy = m.G1
	ez = 0
	if base.B2i32(hy == ez)|base.B2i32(n == ez) != 0 {
		goto y
	}
z:
	hA = m.G1
	if hA == 0 {
		goto A
	}
	eD = bC
	eE = a0
	eF = bD
B:
	cG = eD
	cH = eE
	cI = eF
C:
	hB = m.G1
	if hB == 0 {
		goto D
	}
E:
	hC = m.G1
	if hC == 0 {
		goto F
	}
	bG = cG
	a1 = cH
	bH = aZ
	bI = P
	cK = cI
G:
	hG = m.G1
	if hG == 0 {
		goto H
	}
	cy = bs
	eb = bt
I:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(n == 1) != 0 {
		goto J
	}
	eJ = bH
K:
	cL = eJ
	gW = cy
	gX = eb
L:
	hK = m.G1
	if hK == 0 {
		goto M
	}
	eK = bG
	cM = a1
	a2 = cL
	I = bI
	eL = cK
	bu = gW
	aT = gX
N:
	hM = m.G1
	if hM == 0 {
		goto O
	}
	bJ = eK
	e = eL
P:
	hP = m.G1
	if hP == 0 {
		goto Q
	}
	a3 = bJ
	bM = cM
	bN = a2
	bO = aY
R:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	bP = Q
T:
	hW = m.G1
	if hW == 0 {
		goto U
	}
	cN = a3
	a4 = bM
	bQ = bN
	bR = bP
	R = bO
h:
	hX = m.G1
	if hX == 0 {
		goto V
	}
	bS = cN
W:
	h1 = m.G1
	if h1 == 0 {
		goto X
	}
	a5 = bS
	bT = a4
	cO = bQ
	S = bR
	cz = bu
	cA = aT
Y:
	h3 = m.G1
	if h3 == 0 {
		goto Z
	}
	eS = a5
	eT = bT
aa:
	a6 = eS
	T = eT
	eU = cO
	eV = I
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = m.G1
	if h4 == 0 {
		goto ac
	}
	cQ = eU
	bU = eV
ad:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(n == 3) != 0 {
		goto ae
	}
	bV = cQ
af:
	ib = m.G1
	if ib|bV == 0 {
		goto ag
	}
	e2 = a6
	e3 = T
	e4 = bU
ah:
	ic = m.G1
	if ic == 0 {
		goto ai
	}
	e5 = e2
aj:
	J = e5
	e6 = e3
	cR = bV
	bW = e4
ak:
	ie = m.G1
	if ie != 0 {
		goto al
	}
	bX = base.B2i32(J == S)
am:
	ig = m.G1
	if ig == 0 {
		goto an
	}
	H = bX
	aq = bW
	bY = S
ao:
	ij = m.G1
	if ij == 0 {
		goto ap
	}
	b0 = J
	cS = bY
	a7 = F
	cT = R
aq:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(n == 4) != 0 {
		goto ar
	}
	a8 = b0
as:
	io = m.G1
	if io == 0 {
		goto at
	}
	fg = a8
	fh = cS
	fi = a7
	fj = cT
au:
	cV = fg
	fk = fh
	b1 = fi
	ba = fj
av:
	iq = m.G1
	if iq == 0 {
		goto aw
	}
	fp = cV
	fq = H
	fr = aq
	fs = fk
	ft = j
ax:
	ar = fp
	as = fq
	at = fr
	au = fs
	av = b1
	aw = ba
	ax = ft
c:
	iz = m.G1
	if iz == 0 {
		goto ay
	}
az:
	fu = ar
	fv = as
	bd = cR
	c0 = at
	c1 = au
	c2 = av
	c3 = aw
	c4 = ax
	ed = cz
	ee = cA
aA:
	iA = m.G1
	if iA == 0 {
		goto aB
	}
	fW = fu
	fX = fv
aC:
	fY = fW
	b4 = fX
	dv = bd
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = m.G1
	if iO == 0 {
		goto aE
	}
	az = fY
	b5 = b4
aF:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(n == 5) != 0 {
		goto aG
	}
	ae = dv
aH:
	iU = m.G1
	if iU == 0 {
		goto aI
	}
	f0 = az
	f1 = b5
aJ:
	iV = m.G1
	if iV == 0 {
		o = ae
		p = d
		goto a
	}
	f2 = f0
	b6 = f1
	b7 = ae
	f3 = c0
	af = c1
	f4 = c2
	ag = c3
	aA = c4
	gZ = ed
	ef = ee
aK:
	iW = m.G1
	if iW == 0 {
		goto aL
	}
	ah = f2
	f6 = b6
	be = f3
	b8 = f4
	bv = gZ
	aU = ef
aM:
	f7 = f6
	b9 = b7
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = m.G1
	if i0 == 0 {
		goto aO
	}
	dz = f7
aP:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(n == 6) != 0 {
		goto aQ
	}
	aB = b9
aR:
	i4 = m.G1
	if i4 == 0 {
		goto aS
	}
	dB = dz
aT:
	i5 = m.G1
	if i5 == 0 {
		aH = ah
		gq = dB
		bk = aB
		dS = be
		aa = e
		am = af
		gr = b8
		k = ag
		bl = aA
		aV = bv
		aW = aU
		goto aU
	}
	ca = ah
	dC = dB
	dD = aB
	dE = be
	dF = af
	dG = b8
	dH = ag
	dI = aA
	ei = bv
	ej = aU
i:
	i6 = m.G1
	if i6 == 0 {
		goto aV
	}
aW:
	Y = ca
	f9 = dC
	ga = dD
	gb = dE
	aC = dF
	aD = dG
	bf = dH
	bg = dI
	O = ei
	g1 = ej
aX:
	gc = f9
	dJ = ga
	dK = gb
	cb = e
	bw = g1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = m.G1
	if i7 == 0 {
		goto aZ
	}
	bh = gc
	ai = dK
a0:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(n == 7) != 0 {
		goto a1
	}
	aE = dJ
a2:
	jb = m.G1
	if jb == 0 {
		goto a3
	}
	bi = cb
a4:
	jd = m.G1
	if jd == 0 {
		goto a5
	}
	gg = bh
	aj = bi
	by = bw
a6:
	Z = gg
	dL = aE
	gh = ai
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = m.G1
	if jf == 0 {
		goto a8
	}
	cc = gh
a9:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(n == 8) != 0 {
		goto ba
	}
	bj = dL
bb:
	jj = m.G1
	if jj == 0 {
		goto bc
	}
	gk = Z
	gl = cc
bd:
	aG = gk
	K = bj
	ak = gl
	al = aj
	ao = by
d:
	jk = m.G1
	if jk == 0 {
		goto be
	}
	gn = aG
bf:
	dO = gn
	dP = K
	dQ = ak
	dR = al
	ek = ao
bg:
	jl = m.G1
	if aD != 0 {
		goto bh
	}
	gp = 1
bi:
	if gp == 0 {
		cq = c
		bq = Y
		cr = dO
		an = dP
		cs = dQ
		ct = dR
		br = aC
		cu = aD
		cv = bf
		aS = d
		cw = bg
		cx = g
		bz = O
		cC = ek
		goto e
	}
	aH = Y
	gq = dO
	bk = dP
	dS = dQ
	aa = dR
	am = aC
	gr = aD
	k = bf
	bl = bg
	aV = O
	aW = ek
aU:
	jm = m.G1
	if jm == 0 {
		goto bj
	}
	cd = gq
	f = gr
bk:
	jn = m.G1
	if jn == 0 {
		goto bl
	}
	bm = cd
	dT = dS
bm:
	ju = m.G1
	if ju == 0 {
		goto bn
	}
	aJ = bk
	ce = dT
	L = bl
bo:
	jw = m.G1
	if jw == 0 {
		goto bp
	}
	cf = bm
	dW = ce
	dX = g
bq:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(n == 9) != 0 {
		goto br
	}
	bn = dW
bs:
	jB = m.G1
	if jB == 0 {
		goto bt
	}
	gA = cf
	gB = dX
bu:
	dZ = gA
	gC = bn
	ch = gB
bv:
	jC = m.G1
	if jC == 0 {
		goto bw
	}
	gJ = dZ
	gK = aJ
	gL = gC
	gM = aa
bx:
	aK = gJ
	aL = gK
	ci = gL
	aM = gM
	aN = L
	aO = ch
f:
	jM = m.G1
	if jM == 0 {
		goto by
	}
	d2 = aK
	ck = aL
	d3 = ci
	d4 = aM
	d5 = aN
	d6 = aO
bz:
	jN = m.G1
	if ck != 0 {
		goto bA
	}
	gO = 1
bB:
	if gO == 0 {
		cq = c
		bq = aH
		cr = d2
		an = ck
		cs = d3
		ct = d4
		br = am
		cu = f
		cv = k
		aS = d
		cw = d5
		cx = d6
		bz = aV
		cC = aW
		goto e
	}
	cl = d2
	cm = ck
	cn = d3
	aP = d4
	aQ = d5
	aR = d6
g:
	jO = m.G1
	if jO == 0 {
		goto bC
	}
	gP = cl
bD:
	d7 = gP
	d8 = cm
	d9 = cn
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = m.G1
	if jQ == 0 {
		goto bF
	}
	co = d7
	cp = d9
bG:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(n == 10) != 0 {
		goto bH
	}
	bp = d8
bI:
	jV = m.G1
	if jV == 0 {
		goto bJ
	}
	gS = cp
bK:
	cq = c
	bq = aH
	cr = co
	an = bp
	cs = gS
	ct = aP
	br = am
	cu = f
	cv = k
	aS = d
	cw = aQ
	cx = aR
	bz = aV
	cC = aW
e:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(n == 11) != 0 {
		goto bL
	}
bM:
	jY = m.G1
	if jY == 0 {
		goto bN
	}
	gT = an
bO:
	o = gT
	p = aS
a:
	jZ = m.G1
	if jZ == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + -64
	g7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(i)))
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hd = *(*int32)(unsafe.Add(a, uint32(i)+24))
	he = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hf = *(*int32)(unsafe.Add(a, uint32(i)+32))
	j9 = *(*int64)(unsafe.Add(a, uint32(i)+36))
	hg = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ka = *(*int64)(unsafe.Add(a, uint32(i)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(i)+56))
	hi = *(*int32)(unsafe.Add(a, uint32(i)+60))
	hj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = g8
	cD = hj
	aX = g9
	el = hb
	em = ha
	en = hc
	eo = hd
	F = he
	aY = hf
	ep = hg
	j = hh
	g = hi
	bs = j9
	bt = ka
	goto m
b:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = C
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = z
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = B
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - -64
	m.StepsLeft = b
	return 0
n:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	n = hq
	goto o
p:
	eq = m.G0
	er = eq - 32
	m.G0 = er
	hs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bA = hs
	es = eq
	d = er
	goto q
r:
	if bA != 0 {
		o = bA
		p = d
		goto a
	}
	et = 0
	cE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cE <= aX {
		o = et
		p = d
		goto a
	}
	eu = base.B2i32(cD != 1)
	ev = eu + aX
	bB = base.B2i32(cE <= ev)
	aZ = et
	P = ev
	cF = cE
	Q = eu
	goto s
t:
	if bB != 0 {
		cG = bB
		cH = aX
		cI = cF
		goto C
	}
	ew = P
	ex = P*48 + 16
	goto u
w:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hx = *(*int32)(unsafe.Add(a, uint32(hw+a0)))
	bD = hx
	goto x
y:
	m.StepsLeft = b - 1
	Fn1692(m, bD)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		q = c
		r = bC
		s = a0
		t = aZ
		u = P
		v = bD
		w = Q
		x = F
		y = aY
		z = d
		A = j
		B = g
		D = bs
		E = bt
		C = 0
		goto b
	}
	goto z
A:
	eA = a0 + 48
	bE = bC + 1
	eB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eC = base.B2i32(bE < eB)
	if bE < eB {
		bC = bE
		a0 = eA
		ey = eC
		goto v
	}
	eD = bE
	eE = eA
	eF = eC
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = P
	goto E
F:
	if Q != 0 {
		eK = cG
		cM = cH
		a2 = aZ
		I = P
		eL = cI
		bu = bs
		aT = bt
		goto N
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)+100))
	eG = hD + P*48
	hE = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	if hE == 0 {
		o = aZ
		p = d
		goto a
	}
	bF = 0
	eH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cJ = *(*int32)(unsafe.Add(a, uint32(eH)))
	hF = base.B2i32(cJ == bF)
	if cJ == bF {
		o = bF
		p = d
		goto a
	}
	bG = base.B2i32(cJ != 17924776)
	a1 = eG
	bH = bF
	bI = eH
	cK = hF
	goto G
H:
	if bG != 0 {
		cL = bH
		gW = bs
		gX = bt
		goto L
	}
	gV = int64(*(*uint32)(unsafe.Add(a, uint32(a1)+24)))
	kb = *(*int64)(unsafe.Add(a, uint32(c)+168))
	cy = gV * (kb + 4)
	eb = gV
	goto I
J:
	m.StepsLeft = b - 1
	hI = Fn1902(m, bI, cy)
	a = m.M
	b = m.StepsLeft
	eI = 1
	hJ = m.G1
	if hJ == eI {
		q = c
		r = bG
		s = a1
		t = bH
		u = bI
		v = cK
		w = Q
		x = F
		y = aY
		z = d
		A = j
		B = g
		D = cy
		E = eb
		C = eI
		goto b
	}
	eJ = hI
	goto K
M:
	hL = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hL
	o = cL
	p = d
	goto a
O:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if eM == 0 {
		goto bQ
	}
bR:
	bJ = base.B2i32(I == 0)
	e = eM
	goto P
bQ:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if hO == 0 {
		o = a2
		p = d
		goto a
	}
	goto bR
Q:
	if bJ != 0 {
		cN = bJ
		a4 = cM
		bQ = a2
		bR = Q
		R = aY
		goto h
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	eN = 48
	bK = hQ + I*eN
	bL = bK - eN
	hR = base.B2i32(bL == 0)
	if bL == 0 {
		cN = hR
		a4 = bK
		bQ = a2
		bR = Q
		R = bL
		goto h
	}
	eO = bK - 28
	hS = *(*int32)(unsafe.Add(a, uint32(eO)))
	a3 = hS
	bM = bK
	bN = eO
	bO = bL
	goto R
S:
	m.StepsLeft = b - 1
	hU = Fn1836(m, a3)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		q = c
		r = a3
		s = bM
		t = bN
		u = I
		v = e
		w = Q
		x = F
		y = bO
		z = d
		A = j
		B = g
		D = bu
		E = aT
		C = 2
		goto b
	}
	bP = hU
	goto T
U:
	if bP != 0 {
		f2 = a3
		b6 = bM
		b7 = bN
		f3 = I
		af = bP
		f4 = F
		ag = bO
		aA = j
		gZ = bu
		ef = aT
		goto aK
	}
	o = 7
	p = d
	goto a
V:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hY
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(hZ)
	if e != 0 {
		h0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
		bS = h0
		goto W
	}
	kc = *(*int64)(unsafe.Add(a, uint32(c)+80))
	eP = 0
	ca = c + 80
	dC = a4
	dD = bQ
	dE = I
	dF = eP
	dG = 1
	dH = eP
	dI = j
	ei = kc
	ej = aT
	goto i
X:
	if bS != 0 {
		h2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
		ap = *(*int32)(unsafe.Add(a, uint32(h2)))
		kd = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(e)+52)) = kd
		ke = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+60)) = ke
		eQ = *(*int32)(unsafe.Add(a, uint32(e)+68))
		ec = *(*int64)(unsafe.Add(a, uint32(ap)+16))
		*(*int64)(unsafe.Add(a, uint32(e)+68)) = ec
		kf = *(*int64)(unsafe.Add(a, uint32(ap)+24))
		*(*int64)(unsafe.Add(a, uint32(e)+76)) = kf
		kg = *(*int64)(unsafe.Add(a, uint32(ap)+32))
		*(*int64)(unsafe.Add(a, uint32(e)+84)) = kg
		gY = *(*int64)(unsafe.Add(a, uint32(ap)+40))
		*(*int64)(unsafe.Add(a, uint32(e)+92)) = gY
		eR = base.I32_wrap_i64(ec)
		a5 = eR
		bT = base.B2i32(uint32(eQ) < uint32(eR+1))
		cO = 0
		S = eQ
		cz = ec
		cA = gY
		goto Y
	}
	fu = bS
	fv = a4
	bd = 0
	c0 = I
	c1 = bR
	c2 = F
	c3 = R
	c4 = j
	ed = bu
	ee = aT
	goto aA
Z:
	if bT != 0 {
		J = a5
		e6 = bT
		cR = cO
		bW = I
		goto ak
	}
	eS = a5<<2 + 136
	eT = a5 + 34
	goto aa
ac:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eX = int32(uint32(T) >> 12)
	if eX == 0 {
		goto bS
	}
	eY = 2
	h6 = *(*int32)(unsafe.Add(a, uint32(eW+eX<<(uint(eY)%32))))
	cP = h6 + T&4095<<(uint(eY)%32)
bT:
	h7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = cP
	bU = h7
	goto ad
bS:
	h5 = *(*int32)(unsafe.Add(a, uint32(eW)))
	cP = h5 + a6
	goto bT
ae:
	m.StepsLeft = b - 1
	h9 = Fn1908(m, c, bU)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		q = c
		r = a6
		s = T
		t = cQ
		u = bU
		v = e
		w = S
		x = F
		y = R
		z = d
		A = j
		B = g
		D = cz
		E = cA
		C = 3
		goto b
	}
	bV = h9
	goto af
ag:
	eZ = a6 + 4
	e0 = T + 1
	e1 = base.B2i32(uint32(T-32) <= uint32(S))
	if uint32(T-32) <= uint32(S) {
		a6 = eZ
		T = e0
		eU = bV
		eV = e1
		goto ab
	}
	e2 = eZ
	e3 = e0
	e4 = e1
	goto ah
ai:
	id = *(*int32)(unsafe.Add(a, uint32(e)+68))
	e5 = id
	goto aj
al:
	bX = e6
	goto am
an:
	if bX != 0 {
		ar = J
		as = bX
		at = bW
		au = S
		av = F
		aw = R
		ax = j
		goto c
	}
	ih = base.B2i32(J == 0)
	if J == 0 {
		ar = J
		as = ih
		at = bW
		au = S
		av = F
		aw = R
		ax = j
		goto c
	}
	e7 = J + 33
	e8 = int32(uint32(e7) >> 12)
	ii = *(*int32)(unsafe.Add(a, uint32(e)+24))
	H = e8
	aq = e7
	bY = base.B2i32(ii <= e8)
	goto ao
ap:
	if bY != 0 {
		fc = bY
		fd = F
		fe = R
		goto j
	}
	e9 = H << 2
	ik = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(e9+ik)))
	fa = base.B2i32(bZ == 0)
	if bZ == 0 {
		fc = fa
		fd = e9
		fe = bZ
		goto j
	}
	if H != 0 {
		goto bU
	}
	fb = 136
bV:
	cV = J
	fk = fa
	b1 = fb
	ba = bZ
	goto av
j:
	b0 = d + 24
	cS = fc
	a7 = fd
	cT = fe
	goto aq
bU:
	fb = 0
	goto bV
ar:
	m.StepsLeft = b - 1
	im = Fn1906(m, e, H, b0)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		q = c
		r = b0
		s = H
		t = cR
		u = aq
		v = e
		w = cS
		x = a7
		y = cT
		z = d
		A = j
		B = g
		D = cz
		E = cA
		C = 4
		goto b
	}
	a8 = im
	goto as
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cU = base.B2i32(a9 == 0)
	if a9 == 0 {
		ar = a8
		as = H
		at = aq
		au = cU
		av = a7
		aw = a9
		ax = j
		goto c
	}
	if a8 != 0 {
		ar = a8
		as = H
		at = aq
		au = cU
		av = a7
		aw = a9
		ax = j
		goto c
	}
	if H != 0 {
		goto bW
	}
	ff = 136
bX:
	ip = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fg = ip
	fh = cU
	fi = ff
	fj = a9
	goto au
bW:
	ff = 0
	goto bX
aw:
	if H != 0 {
		goto bY
	}
	fl = 0
bZ:
	bb = cV - fl
	cW = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = cW + ba
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[37]))))
	if bb < ir {
		goto b1
	}
b2:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[38]))))
	if bb < it {
		goto b3
	}
b4:
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[39]))))
	cX = base.B2i32(iv <= bb)
	if cX == 0 {
		goto b5
	}
b6:
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[40]))))
	cY = base.B2i32(ix <= bb)
	if cY == 0 {
		goto b7
	}
b8:
	fm = cW + 8
	if fm != 16384 {
		cW = fm
		goto b0
	}
	cZ = b1 + bb<<2
	bc = 16384 - cZ
	fn = base.B2i32(bc == 0)
	if bc == 0 {
		ar = bc
		as = cZ
		at = fn
		au = cY
		av = b1
		aw = ba
		ax = cX
		goto c
	}
	fo = cZ + ba
	base.MemoryFill(m, fo, int32(0), bc)
	fp = bc
	fq = fo
	fr = fn
	fs = cY
	ft = cX
	goto ax
bY:
	fl = aq&-4096 - 34
	goto bZ
b1:
	is = 0
	*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[37]))) = uint16(is)
	goto b2
b3:
	iu = 0
	*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[38]))) = uint16(iu)
	goto b4
b5:
	iw = 0
	*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[39]))) = uint16(iw)
	goto b6
b7:
	iy = 0
	*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[40]))) = uint16(iy)
	goto b8
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	goto az
aB:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+228))
	iC = m.G0
	h = iC - 176
	m.G0 = h
	c5 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if c5 != 0 {
		goto b9
	}
	fN = 0
	base.MemoryFill(m, h, fN, int32(128))
	fO = fN
ca:
	b3 = fO
	dn = 1
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(h+dn<<2)))
	if do == 0 {
		ay = b3
		goto k
	}
	if b3 == 0 {
		goto cc
	}
	dp = b3
	dq = h + 128
	dr = do
	ad = dp
	fP = dq
	fQ = dr
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	dt = fP
	du = fQ
	ds = dt
	X = du
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if uint32(iK) < uint32(iL) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+16)) = X
	fS = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if fS != 0 {
		dt = X
		du = fS
		ds = dt
		X = du
		goto ce
	}
	fT = ad
	fU = X
cg:
	*(*int32)(unsafe.Add(a, uint32(fU)+16)) = fT
	iM = *(*int32)(unsafe.Add(a, uint32(h)+144))
	ay = iM
k:
	fV = dn + 1
	if fV != 32 {
		b3 = ay
		dn = fV
		goto cb
	}
	m.G0 = h + 176
	if bd != 0 {
		o = bd
		p = d
		goto a
	}
	iN = base.B2i32(ay == 0)
	if ay == 0 {
		o = bd
		p = d
		goto a
	}
	fW = iN
	fX = ay
	goto aC
b9:
	c6 = c5
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+40))
	*(*int32)(unsafe.Add(a, uint32(c6)+16)) = c7
	if c7 != 0 {
		c6 = c7
		goto ch
	}
	base.MemoryFill(m, h, int32(0), int32(128))
	b2 = c5
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = fx
	c8 = b2
	c9 = fx
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = h + c9<<2
	fy = *(*int32)(unsafe.Add(a, uint32(da)))
	if fy == 0 {
		goto ck
	}
	db = fy
	dc = h + 128
	dd = c8
	ab = db
	fz = dc
	fA = dd
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	df = fz
	dg = fA
	de = df
	V = dg
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if uint32(iD) < uint32(iE) {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(de)+16)) = V
	fC = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if fC != 0 {
		df = V
		dg = fC
		de = df
		V = dg
		goto cm
	}
	fD = ab
	fE = V
co:
	*(*int32)(unsafe.Add(a, uint32(fE)+16)) = fD
	fF = *(*int32)(unsafe.Add(a, uint32(h)+144))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	fG = c9 + 1
	if fG != 31 {
		c8 = fF
		c9 = fG
		goto cj
	}
	iF = *(*int32)(unsafe.Add(a, uint32(h)+124))
	dh = iF
	di = h + 128
	dj = fF
	ac = dh
	fH = di
	fI = dj
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	dl = fH
	dm = fI
	dk = dl
	W = dm
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if uint32(iG) < uint32(iH) {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = W
	fK = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if fK != 0 {
		dl = W
		dm = fK
		dk = dl
		W = dm
		goto cq
	}
	fL = ac
	fM = W
cs:
	*(*int32)(unsafe.Add(a, uint32(fM)+16)) = fL
	iI = *(*int32)(unsafe.Add(a, uint32(h)+144))
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = iI
ct:
	if fw != 0 {
		b2 = fw
		goto ci
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(h)))
	fO = iJ
	goto ca
ck:
	*(*int32)(unsafe.Add(a, uint32(da))) = c8
	goto ct
cn:
	*(*int32)(unsafe.Add(a, uint32(de)+16)) = ab
	fB = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if fB != 0 {
		db = fB
		dc = ab
		dd = V
		ab = db
		fz = dc
		fA = dd
		goto cl
	}
	fD = V
	fE = ab
	goto co
cr:
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = ac
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if fJ != 0 {
		dh = fJ
		di = ac
		dj = W
		ac = dh
		fH = di
		fI = dj
		goto cp
	}
	fL = W
	fM = ac
	goto cs
cc:
	ay = do
	goto k
cf:
	*(*int32)(unsafe.Add(a, uint32(ds)+16)) = ad
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if fR != 0 {
		dp = fR
		dq = ad
		dr = X
		ad = dp
		fP = dq
		fQ = dr
		goto cd
	}
	fT = X
	fU = ad
	goto cg
aE:
	iP = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(b4)+24))
	az = iP
	b5 = iQ
	goto aF
aG:
	m.StepsLeft = b - 1
	iS = Fn1908(m, c, b5)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		q = c
		r = az
		s = b5
		t = dv
		u = c0
		v = e
		w = c1
		x = c2
		y = c3
		z = d
		A = c4
		B = g
		D = ed
		E = ee
		C = 5
		goto b
	}
	ae = iS
	goto aH
aI:
	if az == 0 {
		o = ae
		p = d
		goto a
	}
	fZ = base.B2i32(ae == 0)
	if ae == 0 {
		fY = fZ
		b4 = az
		dv = ae
		goto aD
	}
	f0 = fZ
	f1 = az
	goto aJ
aL:
	iX = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = iX
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(iY)
	dw = c + 80
	eg = *(*int64)(unsafe.Add(a, uint32(c)+80))
	f5 = 0
	dx = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if dx != 0 {
		ca = dw
		dC = b6
		dD = b7
		dE = dx
		dF = af
		dG = f5
		dH = ag
		dI = aA
		ei = eg
		ej = ef
		goto i
	}
	kh = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(dw))) = kh
	eh = *(*int64)(unsafe.Add(a, uint32(b6-40)))
	iZ = base.B2i32(eh == 0)
	if eh == 0 {
		goto cu
	}
	g0 = eh
cv:
	ah = dw
	f6 = iZ
	be = dx
	b8 = f5
	bv = eg
	aU = g0
	goto aM
cu:
	g0 = eg
	goto cv
aO:
	ki = *(*int64)(unsafe.Add(a, uint32(ah)))
	dy = base.B2i32(ki < aU)
	if dy != 0 {
		dz = dy
		goto aP
	}
	Y = ah
	f9 = dy
	ga = b9
	gb = be
	aC = af
	aD = 0
	bf = ag
	bg = aA
	O = bv
	g1 = aU
	goto aX
aQ:
	dA = 1
	m.StepsLeft = b - 1
	i2 = Fn1894(m, c, ah, af, dA, dA)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == dA {
		q = c
		r = ah
		s = dz
		t = b9
		u = be
		v = e
		w = af
		x = b8
		y = ag
		z = d
		A = aA
		B = g
		D = bv
		E = aU
		C = 6
		goto b
	}
	aB = i2
	goto aR
aS:
	f8 = base.B2i32(aB == 0)
	if aB == 0 {
		f7 = f8
		b9 = aB
		goto aN
	}
	dB = f8
	goto aT
aV:
	*(*int64)(unsafe.Add(a, uint32(ca))) = 0
	goto aW
aZ:
	kj = *(*int64)(unsafe.Add(a, uint32(Y)))
	gd = base.B2i32(kj < O)
	if gd != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
		bh = d + 20
		ai = d + 8
		goto a0
	}
	dO = gd
	dP = 0
	dQ = dK
	dR = cb
	ek = bw
	goto bg
a1:
	m.StepsLeft = b - 1
	i9 = Fn1893(m, c, 0, O, bh, ai)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		q = c
		r = Y
		s = bh
		t = dJ
		u = ai
		v = cb
		w = aC
		x = aD
		y = bf
		z = d
		A = bg
		B = g
		D = O
		E = bw
		C = 7
		goto b
	}
	aE = i9
	goto a2
a3:
	jc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = jc
	goto a4
a5:
	if bi == 0 {
		goto cw
	}
	gf = bh
	aF = bi
	cB = bw
cx:
	if aE != 0 {
		aG = gf
		K = aE
		ak = ai
		al = aF
		ao = cB
		goto d
	}
	je = base.B2i32(aF == 0)
	if aF == 0 {
		aG = je
		K = aE
		ak = ai
		al = aF
		ao = cB
		goto d
	}
	gg = 1
	aj = aF
	by = cB
	goto a6
cw:
	kk = *(*int64)(unsafe.Add(a, uint32(c)+88))
	kl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+156)))
	bx = kk + kl
	g2 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	ge = base.B2i32(bx != g2)
	if bx != g2 {
		aG = ge
		K = aE
		ak = ai
		al = bi
		ao = bx
		goto d
	}
	km = *(*int64)(unsafe.Add(a, uint32(c)+168))
	kn = base.I64_div_s(O-bx, km+8)
	gf = ge
	aF = base.I32_wrap_i64(kn)
	cB = bx
	goto cx
a8:
	ko = *(*int64)(unsafe.Add(a, uint32(Y)))
	dM = base.B2i32(ko < O)
	if dM != 0 {
		cc = dM
		goto a9
	}
	aG = Z
	K = 0
	ak = dM
	al = aj
	ao = by
	goto d
ba:
	dN = 1
	m.StepsLeft = b - 1
	jh = Fn1894(m, c, Y, aC, dN, dN)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == dN {
		q = c
		r = Y
		s = Z
		t = dL
		u = cc
		v = aj
		w = aC
		x = aD
		y = bf
		z = d
		A = bg
		B = g
		D = O
		E = by
		C = 8
		goto b
	}
	bj = jh
	goto bb
bc:
	if bj != 0 {
		aG = Z
		K = bj
		ak = cc
		al = aj
		ao = by
		goto d
	}
	gi = base.B2i32(uint32(Z) < uint32(aj))
	gj = Z + 1
	if uint32(Z) < uint32(aj) {
		Z = gj
		dL = bj
		gh = gi
		goto a7
	}
	gk = gj
	gl = gi
	goto bd
be:
	gm = base.B2i32(K == 0)
	if K == 0 {
		gc = gm
		dJ = K
		dK = ak
		cb = al
		bw = ao
		goto aY
	}
	gn = gm
	goto bf
bh:
	gp = jl
	goto bi
bj:
	kp = int64(*(*uint32)(unsafe.Add(a, uint32(k)+24)))
	kq = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = kp * (kq + 4)
	gs = *(*int32)(unsafe.Add(a, uint32(c)+232))
	cd = base.B2i32(gs == 0)
	f = gs
	goto bk
bl:
	if cd != 0 {
		d2 = cd
		ck = bk
		d3 = dS
		d4 = aa
		d5 = bl
		d6 = g
		goto bz
	}
	jo = *(*int32)(unsafe.Add(a, uint32(k)+44))
	jp = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if jo != jp {
		goto cy
	}
	jr = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aI = jr
cz:
	gu = *(*int32)(unsafe.Add(a, uint32(f)+68))
	js = base.B2i32(uint32(gu) <= uint32(aI))
	if uint32(gu) <= uint32(aI) {
		cl = aI
		cm = bk
		cn = js
		aP = aa
		aQ = bl
		aR = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aI
	jt = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = jt
	gv = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = gv
	bm = aI
	dT = gv
	goto bm
cy:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = gt
	jq = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = jq
	aI = gt
	goto cz
bn:
	if bm != 0 {
		gw = bm + 33
		gx = int32(uint32(gw) >> 12)
		jv = *(*int32)(unsafe.Add(a, uint32(f)+24))
		aJ = gw
		ce = base.B2i32(jv <= gx)
		L = gx
		goto bo
	}
	aK = 0
	aL = bk
	ci = dT
	aM = aa
	aN = bl
	aO = g
	goto f
bp:
	if ce == 0 {
		goto cA
	}
	gy = ce
	gz = g
cB:
	cf = d + 24
	dW = gy
	dX = gz
	goto bq
cA:
	jx = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dU = jx + L<<2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if dV != 0 {
		dZ = bm
		gC = dU
		ch = dV
		goto bv
	}
	gy = dU
	gz = dV
	goto cB
br:
	m.StepsLeft = b - 1
	jz = Fn1906(m, f, L, cf)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		q = c
		r = aH
		s = cf
		t = aJ
		u = dW
		v = aa
		w = am
		x = f
		y = k
		z = d
		A = L
		B = dX
		D = aV
		E = aW
		C = 9
		goto b
	}
	bn = jz
	goto bs
bt:
	dY = *(*int32)(unsafe.Add(a, uint32(f)+68))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cg == 0 {
		aK = dY
		aL = aJ
		ci = bn
		aM = aa
		aN = L
		aO = cg
		goto f
	}
	if bn != 0 {
		aK = dY
		aL = aJ
		ci = bn
		aM = aa
		aN = L
		aO = cg
		goto f
	}
	gA = dY
	gB = cg
	goto bu
bw:
	if L != 0 {
		goto cC
	}
	gD = 0
cD:
	bo = dZ - gD
	d0 = 0
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = d0 + ch
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[37]))))
	if bo < jD {
		goto cF
	}
cG:
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[38]))))
	if bo < jF {
		goto cH
	}
cI:
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[39]))))
	if bo < jH {
		goto cJ
	}
cK:
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[40]))))
	if bo < jJ {
		goto cL
	}
cM:
	gE = d0 + 8
	if gE != 16384 {
		d0 = gE
		goto cE
	}
	if L != 0 {
		goto cN
	}
	gF = 136
cO:
	gG = bo<<2 + gF
	d1 = 16384 - gG
	gH = 0
	gI = base.B2i32(d1 == gH)
	if gI == gH {
		goto cP
	}
cQ:
	jL = *(*int32)(unsafe.Add(a, uint32(f)+68))
	gJ = jL
	gK = d1
	gL = gI
	gM = N + 16388
	goto bx
cC:
	gD = aJ&-4096 - 34
	goto cD
cF:
	jE = 0
	*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[37]))) = uint16(jE)
	goto cG
cH:
	jG = 0
	*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[38]))) = uint16(jG)
	goto cI
cJ:
	jI = 0
	*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[39]))) = uint16(jI)
	goto cK
cL:
	jK = 0
	*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[40]))) = uint16(jK)
	goto cM
cN:
	gF = 0
	goto cO
cP:
	base.MemoryFill(m, gG+ch, int32(0), d1)
	goto cQ
by:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+104))
	gN = base.B2i32(uint32(cj) <= uint32(aK))
	if uint32(cj) <= uint32(aK) {
		cl = gN
		cm = aL
		cn = cj
		aP = aM
		aQ = aN
		aR = aO
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	cl = gN
	cm = aL
	cn = cj
	aP = aM
	aQ = aN
	aR = aO
	goto g
bA:
	gO = jN
	goto bB
bC:
	jP = *(*int32)(unsafe.Add(a, uint32(k)+24))
	gP = jP - 1
	goto bD
bF:
	ea = d7 + 1
	jR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if !(uint32(jR) <= uint32(ea)) {
		co = ea
		cp = d + 8
		goto bG
	}
	cq = c
	bq = aH
	cr = ea
	an = 0
	cs = d9
	ct = aP
	br = am
	cu = f
	cv = k
	aS = d
	cw = aQ
	cx = aR
	bz = aV
	cC = aW
	goto e
bH:
	gQ = 1
	m.StepsLeft = b - 1
	jT = Fn1894(m, c, cp, am, 0, gQ)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == gQ {
		q = c
		r = aH
		s = co
		t = d8
		u = cp
		v = aP
		w = am
		x = f
		y = k
		z = d
		A = aQ
		B = aR
		D = aV
		E = aW
		C = 10
		goto b
	}
	bp = jT
	goto bI
bJ:
	gR = base.B2i32(bp == 0)
	if bp == 0 {
		d7 = co
		d8 = bp
		d9 = gR
		goto bE
	}
	gS = gR
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn1692(m, br)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		q = cq
		r = bq
		s = cr
		t = an
		u = cs
		v = ct
		w = br
		x = cu
		y = cv
		z = aS
		A = cw
		B = cx
		D = bz
		E = cC
		C = 11
		goto b
	}
	goto bM
bN:
	if an != 0 {
		o = an
		p = aS
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bq))) = bz
	gT = 0
	goto bO
bP:
	m.G0 = p + 32
	m.StepsLeft = b
	return o
}
func Fn2025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, e7, e8, e9, fa, fb, Q, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, f, an, c, cb, do, dp, aA, aX, bl, A, cc, fn, fo, fp int32
	var fq, fr, fs, ft, g, fu, fv, cd, bm, d, fw, dq, dr, ds, bn, ce int32
	var fx, dt, fy, fz, du, dv, fA, fB, bo, e, fC, cf, cg, dw, fD, fE int32
	var fF, aY, aZ, bp, bq, fG, fH, dx, fI, X, fJ, fK, ac, br, fL, fM int32
	var w, fN, fO, ad, fP, fQ, aB, ae, dy, fR, fS, dz, a0, bs, bt, bu int32
	var dA, dB, dC, dD, T, ch, dE, dF, dG, ao, fT, ci, fU, fV, bv, u int32
	var B, fW, a1, dH, fX, cj, ck, bw, fY, fZ, f0, cl, f1, cm, bx, f2 int32
	var dI, dJ, f3, by, aC, f4, dK, f5, f6, f7, cn, f8, co, f9, ga, gb int32
	var dL, aD, bz, gc, dM, dN, gd, dO, dP, bA, dQ, dR, dS, dT, dU, dV int32
	var ge, a2, aE, C, D, gf, dW, gg, bB, gh, gi, gj, bC, gk, dX, dY int32
	var R, cp, gl, cq, gm, gn, bD, x, E, gp, a3, dZ, gq, cr, cs, bE int32
	var gr, gs, gt, ct, gu, cu, bF, gv, d0, d1, gw, bG, aF, gx, d2, gy int32
	var gz, gA, cv, gB, cw, gC, gD, gE, d3, aG, bH, gF, d4, d5, gG, gH int32
	var a4, gI, d6, d7, d8, h, a5, cx, U, V, gJ, gK, bI, gL, a6, gM int32
	var gN, gO, cy, d9, cz, cA, gP, gQ, cB, ea, eb, ec, gR, cC, a7, v int32
	var aH, gS, a8, bJ, gT, gU, gV, ap, cD, gW, a9, gX, gY, gZ, bK, g0 int32
	var ed, g1, ee, ef, eg, eh, g2, ei, ej, cE, aI, y, aq, F, g3, ba int32
	var bL, g4, g5, g6, Y, bb, g7, g8, ar, g9, cF, ha, hb, hc, hd, he int32
	var cG, hf, hg, hh, Z, ek, el, hi, hj, hk, hl, hm, hn, ho, bM, hp int32
	var hq, hr, bN, aJ, hs, em, en, eo, ep, cH, cI, ht, eq, hu, hv, cJ int32
	var hw, aK, cK, af, hx, hy, bO, hz, hA, er, hB, bP, es, et, hC, hD int32
	var eu, hE, cL, hF, cM, hG, hH, hI, ev, ew, hJ, cN, cO, cP, cQ, hK int32
	var hL, hM, hN, hO, hP, cR, hQ, hR, hS, bc, hT, bQ, hU, ex, bR, cS int32
	var ey, ez, eA, hV, cT, hW, as, aL, hX, bd, hY, hZ, aM, aN, aO, cU int32
	var bS, bT, bU, bV, h0, h1, h2, h3, h4, h5, cV, h6, h7, h8, eB, aP int32
	var bW, h9, ia, ib, ic, id, ie, ig, cW, ih, ii, bX, ij, ik, bY, il int32
	var eC, im, in, be, io, bf, ip, eD, iq, eE, cX, ir, is, eF, it, eG int32
	var iu, eH, eI, eJ, iv, iw, ix, iy, iz, iA, cY, iB, iC, iD, bZ, iE int32
	var cZ, iF, aQ, bg, ag, ah, W, ai, aj, aa, iG, b0, iH, iI, iJ, b1 int32
	var iK, eK, eL, ak, c0, iL, iM, aR, iN, c1, iO, iP, iQ, iR, iS, c2 int32
	var iT, iU, iV, ab, eM, eN, iW, iX, iY, iZ, i0, i1, i2, b2, i3, i4 int32
	var i5, b3, aS, i6, eO, eP, eQ, eR, c3, c4, i7, eS, i8, i9, c5, ja int32
	var aT, c6, al, jb, jc, b4, jd, je, eT, jf, b5, eU, eV, jg, jh, eW int32
	var ji, c7, jj, c8, jk, jl, jm, eX, eY, jn, c9, da, db, dc, jo, jp int32
	var jq, jr, js, jt, dd, ju, jv, jw, bh, jx, b6, jy, jz, eZ, b7, e0 int32
	var e1, jA, jB, G, z, H, I, J, K, L, N, O, jC, aU, am, at int32
	var au, av, aw, ax, ay, az, jD, jE, aV, jF, bi, e2, jG, b8, jH, jI int32
	var de, df, dg, aW, dh, di, dj, dk, dl, dm, jJ, e3, bj, jK, b9, jL int32
	var jM, dn, jN, jO, ca, jP, i, j, k, l, n, o, p, q, r, s int32
	var t, jQ, jR, jS, jT, jU, jV, S, jW, jX, jY int32
	var jZ, e4, j0, j1, e5, j2, bk, j3, e6, j4 int64
	P = 0
	e7 = m.G1
	if e7 == 2 {
		goto w
	}
	f = l0
	an = l1
	c = l2
	cb = P
	do = P
	dp = P
	aA = P
	aX = P
	bl = P
	A = P
	cc = P
x:
	fn = m.G1
	if fn == 2 {
		goto y
	}
	g = P
z:
	fu = m.G1
	if fu == 0 {
		goto A
	}
	bm = do
	d = dp
B:
	fw = m.G1
	if fw == 0 {
		goto C
	}
	bn = cb
	ce = bm
D:
	fx = m.G1
	dt = 0
	if base.B2i32(fx == dt)|base.B2i32(g == dt) != 0 {
		goto E
	}
F:
	fz = m.G1
	if fz == 0 {
		ca = bn
		goto h
	}
	du = bn
	dv = ce
G:
	fA = m.G1
	if fA == 0 {
		goto H
	}
	bo = dv
	e = cc
I:
	fC = m.G1
	if fC == 0 {
		goto J
	}
	aY = an
	aZ = du
	bp = bo
	bq = bl
K:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 1) != 0 {
		goto L
	}
	X = aX
M:
	fJ = m.G1
	if fJ == 0 {
		goto N
	}
	dA = aY
	dB = aZ
	dC = bp
	dD = aA
O:
	T = dA
	ch = dB
	dE = dC
	dF = dD
	dG = X
	ao = bq
P:
	fT = m.G1
	if fT == 0 {
		goto Q
	}
	bv = dE
	u = dF
	B = dG
R:
	fW = m.G1
	if fW == 0 {
		goto S
	}
	ck = ch
	bw = bv
T:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(g == 2) != 0 {
		goto U
	}
	cl = ck
V:
	f1 = m.G1
	if f1 == 0 {
		aD = cl
		bz = bw
		goto l
	}
	cm = cl
	bx = bw
m:
	f2 = m.G1
	if f2 == 0 {
		goto W
	}
	by = cm
	aC = bx
X:
	f4 = m.G1
	if aC != 0 {
		goto Y
	}
	dK = 1
Z:
	if dK != 0 {
		goto aa
	}
	co = by
ab:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(g == 4) != 0 {
		goto ac
	}
	dL = co
ad:
	aD = dL
	bz = aC
l:
	gc = m.G1
	if gc == 0 {
		goto ae
	}
af:
	dM = aD
	dN = bz
ag:
	gd = m.G1
	if gd == 0 {
		goto ah
	}
	a2 = dM
	aE = dN
	C = B
	D = ao
ai:
	gf = m.G1
	if aE != 0 {
		goto aj
	}
	dW = 1
ak:
	if dW == 0 {
		h = T
		a5 = a2
		cx = aE
		U = u
		V = A
		goto n
	}
	gg = m.G1
	if gg == 0 {
		goto al
	}
	bB = T
am:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(g == 5) != 0 {
		goto an
	}
	bC = a2
ao:
	gk = m.G1
	if gk == 0 {
		goto ap
	}
	dY = bB
aq:
	R = dY
	cp = bC
ar:
	gl = m.G1
	if gl == 0 {
		goto as
	}
	bD = aE
	x = u
	E = A
at:
	gp = m.G1
	if gp == 0 {
		goto au
	}
	cs = cp
	bE = bD
av:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 6) != 0 {
		goto aw
	}
	ct = cs
ax:
	gu = m.G1
	if gu == 0 {
		aG = ct
		bH = bE
		goto o
	}
	cu = ct
	bF = bE
p:
	gv = m.G1
	if gv == 0 {
		goto ay
	}
	bG = cu
	aF = bF
az:
	gx = m.G1
	if aF != 0 {
		goto aA
	}
	d2 = 1
aB:
	if d2 != 0 {
		goto aC
	}
	cw = bG
aD:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 8) != 0 {
		goto aE
	}
	d3 = cw
aF:
	aG = d3
	bH = aF
o:
	gF = m.G1
	if gF == 0 {
		goto aG
	}
aH:
	d4 = aG
	d5 = bH
aI:
	gG = m.G1
	if gG == 0 {
		goto aJ
	}
	d7 = d4
	d8 = d5
aK:
	h = R
	a5 = d7
	cx = d8
	U = x
	V = E
n:
	gJ = m.G1
	if gJ == 0 {
		goto aL
	}
	bI = cx
aM:
	gL = m.G1
	if gL == 0 {
		goto aN
	}
	a6 = bI
aO:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 9) != 0 {
		goto aP
	}
aQ:
	gO = m.G1
	if gO == 0 {
		goto aR
	}
	d9 = a5
aS:
	cz = d9
	cA = a6
aT:
	gP = m.G1
	if gP == 0 {
		goto aU
	}
	cC = cz
	a7 = cA
	v = C
	aH = D
aV:
	gS = m.G1
	if gS == 0 {
		goto aW
	}
	a8 = f
	bJ = cC
aX:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(g == 10) != 0 {
		goto aY
	}
aZ:
	gV = m.G1
	if gV == 0 {
		G = a8
		z = h
		H = bJ
		I = a7
		J = U
		K = v
		L = aH
		N = V
		O = e
		goto b
	}
	ap = a8
	cD = bJ
a0:
	gW = m.G1
	if gW != 0 {
		goto a1
	}
	a9 = d + 60
a2:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(g == 11) != 0 {
		goto a3
	}
	bK = cD
a4:
	g0 = m.G1
	if g0 == 0 {
		goto a5
	}
	cE = bK
	aI = a9
	y = U
	aq = aH
	F = V
a6:
	g3 = m.G1
	if g3 == 0 {
		goto a7
	}
	ba = ap
	bL = cE
a8:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(g == 12) != 0 {
		goto a9
	}
ba:
	g6 = m.G1
	if g6 == 0 {
		G = ba
		z = h
		H = bL
		I = aI
		J = y
		K = v
		L = aq
		N = F
		O = e
		goto b
	}
	Y = ba
	bb = bL
bb:
	g7 = m.G1
	if g7 == 0 {
		goto bc
	}
	ar = aI
bd:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(g == 13) != 0 {
		goto be
	}
	bQ = bb
bf:
	hU = m.G1
	if hU == 0 {
		goto bg
	}
	cU = bQ
	bS = y
	bT = v
	bU = aq
	bV = e
bh:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(g == 14) != 0 {
		goto bi
	}
	cZ = cU
bj:
	iF = m.G1
	if iF == 0 {
		G = Y
		z = h
		H = cZ
		I = ar
		J = bS
		K = bT
		L = bU
		N = F
		O = bV
		goto b
	}
	aQ = Y
	bg = cZ
	ag = ar
	ah = bS
	W = bT
	ai = bU
	aj = F
	aa = bV
q:
	iG = m.G1
	if iG == 0 {
		goto bk
	}
	b0 = h
bl:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(g == 15) != 0 {
		goto bm
	}
	b1 = bg
bn:
	iK = m.G1
	if iK == 0 {
		goto bo
	}
	eL = b0
bp:
	ak = eL
	c0 = b1
bq:
	iL = m.G1
	if iL == 0 {
		goto br
	}
	aR = aQ
bs:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(g == 16) != 0 {
		goto bt
	}
	b6 = c0
bu:
	jy = m.G1
	if jy == 0 {
		goto bv
	}
	G = aR
	z = ak
	H = b6
	I = ag
	J = ah
	K = W
	L = ai
	N = aj
	O = aa
b:
	jC = m.G1
	if jC|z == 0 {
		de = G
		df = z
		dg = c
		aW = H
		dh = I
		di = J
		dj = K
		dk = L
		dl = N
		dm = O
		goto r
	}
	aU = G
	am = z
	at = H
	au = I
	av = J
	aw = K
	ax = L
	ay = N
	az = O
f:
	jD = m.G1
	if jD == 0 {
		goto bw
	}
	b8 = c
bx:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(g == 17) != 0 {
		goto by
	}
bz:
	de = aU
	df = am
	dg = b8
	aW = at
	dh = au
	di = av
	dj = aw
	dk = ax
	dl = ay
	dm = az
r:
	jJ = m.G1
	if jJ == 0 {
		goto bA
	}
	dn = dg
bB:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(g == 18) != 0 {
		goto bC
	}
bD:
	ca = aW
h:
	jP = m.G1
	if jP == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 44
	fb = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	fd = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	fj = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	fk = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f = fc
	an = fm
	c = fd
	cb = fe
	do = ff
	dp = fg
	aA = fh
	aX = fi
	bl = fj
	A = fk
	cc = fl
	goto x
a:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = t
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = s
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 44
	m.StepsLeft = b
	return 0
y:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	g = ft
	goto z
A:
	fv = m.G0
	cd = fv + -64
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+60)) = 0
	bm = base.B2i32(uint32(c) < 2)
	d = cd
	goto B
C:
	if bm == 0 {
		goto bF
	}
	ds = bm
bG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 81024
	*(*int32)(unsafe.Add(a, uint32(d))) = 16837379
	bn = 11
	ce = ds
	goto D
bF:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dr = base.B2i32(uint32(c) <= uint32(dq))
	if uint32(c) <= uint32(dq) {
		du = cb
		dv = dr
		goto G
	}
	ds = dr
	goto bG
E:
	m.StepsLeft = b - 1
	Fn1577(m, 11, 16911088, d)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = f
		j = an
		k = c
		l = bn
		n = ce
		o = aA
		p = aX
		q = bl
		r = A
		s = cc
		t = 0
		goto a
	}
	goto F
H:
	fB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = base.B2i32(an == 0)
	e = fB
	goto I
J:
	if bo != 0 {
		dw = *(*int32)(unsafe.Add(a, uint32(f)))
		fD = *(*int32)(unsafe.Add(a, uint32(dw)+228))
		fE = *(*int32)(unsafe.Add(a, uint32(fD)+52))
		fF = *(*int32)(unsafe.Add(a, _consts[41]))
		aY = 0
		aZ = dw
		bp = fF
		bq = fE
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = an
	cf = *(*int32)(unsafe.Add(a, uint32(an)+72))
	jZ = *(*int64)(unsafe.Add(a, uint32(cf)+32))
	e4 = 1
	*(*int64)(unsafe.Add(a, uint32(cf)+32)) = jZ + e4
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	j0 = *(*int64)(unsafe.Add(a, uint32(cg)+16))
	*(*int64)(unsafe.Add(a, uint32(cg)+16)) = j0 + e4
	T = an
	ch = cg
	dE = bo
	dF = aA
	dG = aX
	ao = bl
	goto P
L:
	m.StepsLeft = b - 1
	fH = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, bq, c, 0)
	a = m.M
	b = m.StepsLeft
	dx = 1
	fI = m.G1
	if fI == dx {
		i = f
		j = aY
		k = c
		l = aZ
		n = bp
		o = aA
		p = aX
		q = bq
		r = A
		s = e
		t = dx
		goto a
	}
	X = fH
	goto M
N:
	fK = base.B2i32(X == 0)
	if X == 0 {
		a0 = aY
		bs = aZ
		bt = fK
		bu = aA
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+228))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(br)))
	if fL != 0 {
		goto bH
	}
	fM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	w = fM
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bk
	fN = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = bk
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = w + 48
	fO = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(fO)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = fN
	ad = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if fP == 0 {
		w = ad
		goto bI
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = j3 + e6
	j4 = *(*int64)(unsafe.Add(a, uint32(ad)+32))
	*(*int64)(unsafe.Add(a, uint32(ad)+32)) = j4 + e6
	fQ = base.B2i32(ad == 0)
	if ad == 0 {
		a0 = aY
		bs = ad
		bt = fQ
		bu = ac
		goto i
	}
	aB = ad
bJ:
	ae = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fR = base.B2i32(dy == c)
	if dy == c {
		a0 = ae
		bs = aB
		bt = fR
		bu = ac
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = f
	fS = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+9)) = uint8(fS)
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c
	dz = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = dz
	a0 = ae
	bs = aB
	bt = dz
	bu = ac
i:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a0
	dA = a0
	dB = bs
	dC = bt
	dD = bu
	goto O
bH:
	j1 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = j1 + e5
	j2 = *(*int64)(unsafe.Add(a, uint32(br)+32))
	*(*int64)(unsafe.Add(a, uint32(br)+32)) = j2 + e5
	aB = br
	goto bJ
Q:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fU = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+28)))
	bv = base.B2i32(fV&4 == 0)
	u = ci
	B = fU
	goto R
S:
	if bv != 0 {
		cm = ch
		bx = bv
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+24))
	fX = base.B2i32(uint32(a1) < uint32(dH))
	if uint32(a1) < uint32(dH) {
		cm = a1
		bx = fX
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(B)+104))
	if cj != 0 {
		ck = a1
		bw = cj
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	dM = a1
	dN = cj
	goto ag
U:
	m.StepsLeft = b - 1
	fZ = Fn1672(m, u)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = f
		j = T
		k = c
		l = ck
		n = bw
		o = u
		p = B
		q = ao
		r = A
		s = e
		t = 2
		goto a
	}
	cl = fZ
	goto V
W:
	dI = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if dI != 0 {
		G = f
		z = T
		H = dI
		I = bx
		J = u
		K = B
		L = ao
		N = A
		O = e
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+156))
	f3 = *(*int32)(unsafe.Add(a, uint32(B)+168))
	by = dJ
	aC = base.B2i32(uint32(dJ) <= uint32(f3))
	goto X
Y:
	dK = f4
	goto Z
aa:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 3) != 0 {
		goto bK
	}
	cn = by
bL:
	f8 = m.G1
	if f8 == 0 {
		aD = cn
		bz = aC
		goto l
	}
	co = cn
	goto ab
bK:
	m.StepsLeft = b - 1
	f6 = Fn1673(m, u)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		i = f
		j = T
		k = c
		l = by
		n = aC
		o = u
		p = B
		q = ao
		r = A
		s = e
		t = 3
		goto a
	}
	cn = f6
	goto bL
ac:
	m.StepsLeft = b - 1
	ga = Fn1674(m, u)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		i = f
		j = T
		k = c
		l = co
		n = aC
		o = u
		p = B
		q = ao
		r = A
		s = e
		t = 4
		goto a
	}
	dL = ga
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aD
	if aD != 0 {
		G = f
		z = T
		H = aD
		I = bz
		J = u
		K = B
		L = ao
		N = A
		O = e
		goto b
	}
	goto af
ah:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+36))
	bA = 16711935
	dQ = 8
	dR = 24
	dS = base.I32_rotr(dP&bA, dQ) | base.I32_rotr(dP, dR)&bA
	dT = dS + 1
	dU = base.I32_rotr(dT&bA, dQ)
	dV = dU | base.I32_rotr(dT, dR)&bA
	*(*int32)(unsafe.Add(a, uint32(dO)+36)) = dV
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	a2 = dV
	aE = base.B2i32(ge&4 == 0)
	C = dS
	D = dU
	goto ai
aj:
	dW = gf
	goto ak
al:
	if T != 0 {
		R = T
		cp = a2
		goto ar
	}
	bB = d + 56
	goto am
an:
	m.StepsLeft = b - 1
	gi = Fn1890(m, f, c, bB)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		i = f
		j = bB
		k = c
		l = a2
		n = aE
		o = u
		p = C
		q = D
		r = A
		s = e
		t = 5
		goto a
	}
	bC = gi
	goto ao
ap:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if bC != 0 {
		G = f
		z = dX
		H = bC
		I = aE
		J = u
		K = C
		L = D
		N = A
		O = e
		goto b
	}
	dY = dX
	goto aq
as:
	cq = *(*int32)(unsafe.Add(a, uint32(R)+72))
	gm = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+28)))
	bD = base.B2i32(gn&4 == 0)
	x = gm
	E = cq
	goto at
au:
	if bD != 0 {
		cu = cp
		bF = bD
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gq = base.B2i32(uint32(a3) < uint32(dZ))
	if uint32(a3) < uint32(dZ) {
		cu = a3
		bF = gq
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(x)+104))
	if cr != 0 {
		cs = a3
		bE = cr
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	d4 = a3
	d5 = cr
	goto aI
aw:
	m.StepsLeft = b - 1
	gs = Fn1672(m, E)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		i = f
		j = R
		k = c
		l = cs
		n = bE
		o = x
		p = C
		q = D
		r = E
		s = e
		t = 6
		goto a
	}
	ct = gs
	goto ax
ay:
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if d0 != 0 {
		aU = f
		am = R
		at = d0
		au = bF
		av = x
		aw = C
		ax = D
		ay = E
		az = e
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	gw = *(*int32)(unsafe.Add(a, uint32(x)+168))
	bG = d1
	aF = base.B2i32(uint32(d1) <= uint32(gw))
	goto az
aA:
	d2 = gx
	goto aB
aC:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(g == 7) != 0 {
		goto bM
	}
	cv = bG
bN:
	gB = m.G1
	if gB == 0 {
		aG = cv
		bH = aF
		goto o
	}
	cw = cv
	goto aD
bM:
	m.StepsLeft = b - 1
	gz = Fn1673(m, E)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		i = f
		j = R
		k = c
		l = bG
		n = aF
		o = x
		p = C
		q = D
		r = E
		s = e
		t = 7
		goto a
	}
	cv = gz
	goto bN
aE:
	m.StepsLeft = b - 1
	gD = Fn1674(m, E)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		i = f
		j = R
		k = c
		l = cw
		n = aF
		o = x
		p = C
		q = D
		r = E
		s = e
		t = 8
		goto a
	}
	d3 = gD
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aG
	if aG != 0 {
		aU = f
		am = R
		at = aG
		au = bH
		av = x
		aw = C
		ax = D
		ay = E
		az = e
		goto f
	}
	goto aH
aJ:
	gH = *(*int32)(unsafe.Add(a, uint32(R)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(gH)+36))
	gI = base.B2i32(a4 == 0)
	if a4 == 0 {
		h = R
		a5 = a4
		cx = gI
		U = x
		V = E
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+56))
	base.MemoryFill(m, d6, int32(0), a4)
	d7 = a4
	d8 = d6
	goto aK
aL:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	bI = base.B2i32(gK == 0)
	goto aM
aN:
	if bI != 0 {
		cz = a5
		cA = bI
		goto aT
	}
	a6 = d + 52
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1935(m, f, c, 2, 0, a6)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		i = f
		j = h
		k = c
		l = a5
		n = a6
		o = U
		p = C
		q = D
		r = V
		s = e
		t = 9
		goto a
	}
	goto aQ
aR:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if cy != 0 {
		G = f
		z = h
		H = cy
		I = a6
		J = U
		K = C
		L = D
		N = V
		O = e
		goto b
	}
	d9 = cy
	goto aS
aU:
	if C != 0 {
		gQ = *(*int32)(unsafe.Add(a, uint32(e)+56))
		cB = *(*int32)(unsafe.Add(a, uint32(gQ)+32))
		ea = 16711935
		eb = base.I32_rotr(cB&ea, int32(8))
		ec = eb | base.I32_rotr(cB, int32(24))&ea
		gR = *(*int32)(unsafe.Add(a, uint32(f)+48))
		cC = cB
		a7 = base.B2i32(uint32(ec) <= uint32(gR))
		v = ec
		aH = eb
		goto aV
	}
	aQ = f
	bg = cz
	ag = cA
	ah = U
	W = 0
	ai = D
	aj = V
	aa = e
	goto q
aW:
	if a7 != 0 {
		ap = f
		cD = cC
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 81071
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16837379
	a8 = d + 16
	bJ = 11
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1577(m, 11, 16911088, a8)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		i = a8
		j = h
		k = c
		l = bJ
		n = a7
		o = U
		p = v
		q = aH
		r = V
		s = e
		t = 10
		goto a
	}
	goto aZ
a1:
	a9 = a7
	goto a2
a3:
	m.StepsLeft = b - 1
	gY = Fn1890(m, ap, v, a9)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		i = ap
		j = h
		k = c
		l = cD
		n = a9
		o = U
		p = v
		q = aH
		r = V
		s = e
		t = 11
		goto a
	}
	bK = gY
	goto a4
a5:
	if bK != 0 {
		G = ap
		z = h
		H = bK
		I = a9
		J = U
		K = v
		L = aH
		N = V
		O = e
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+60))
	g1 = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	ee = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	ef = 16711935
	eg = base.I32_rotr(ee&ef, int32(8))
	eh = eg | base.I32_rotr(ee, int32(24))&ef
	g2 = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	ei = 2
	ej = int32(uint32(g2) >> (uint(ei) % 32))
	cE = ej
	aI = base.B2i32(uint32(eh) <= uint32(ej-ei))
	y = eh
	aq = eg
	F = ed
	goto a6
a7:
	if aI != 0 {
		Y = ap
		bb = cE
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 81082
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16837379
	ba = d + 32
	bL = 11
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn1577(m, 11, 16911088, ba)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		i = ba
		j = h
		k = c
		l = bL
		n = aI
		o = y
		p = v
		q = aq
		r = F
		s = e
		t = 12
		goto a
	}
	goto ba
bc:
	if uint32(bb-8) <= uint32(y) {
		aQ = Y
		bg = bb
		ag = aI
		ah = y
		W = v
		ai = aq
		aj = F
		aa = e
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(F)+72))
	ar = g8
	goto bd
be:
	cF = 0
	ha = m.G1
	if ha == 2 {
		goto bO
	}
	Z = ar
	ek = cF
	el = cF
bP:
	hi = m.G1
	if hi == 2 {
		goto bQ
	}
	bM = cF
bR:
	hp = m.G1
	if hp == 0 {
		goto bS
	}
	bN = ek
	aJ = el
bT:
	hs = m.G1
	if hs == 0 {
		goto bU
	}
	cH = bN
	cI = aJ
bV:
	ht = m.G1
	eq = 0
	if base.B2i32(ht == eq)|base.B2i32(bM == eq) != 0 {
		goto bW
	}
	cJ = Z
bX:
	hw = m.G1
	if hw == 0 {
		goto bY
	}
	aK = cJ
	cK = cH
	af = cI
s:
	hx = m.G1
	if hx == 0 {
		goto bZ
	}
	bO = cK
b0:
	hz = m.G1
	hA = m.G1
	if hA != 0 {
		goto b1
	}
	if bO != 0 {
		ew = bO
		goto b2
	}
	er = *(*int32)(unsafe.Add(a, uint32(af)+156))
	hB = *(*int32)(unsafe.Add(a, uint32(af)+168))
	bP = er
	es = base.B2i32(uint32(er) <= uint32(hB))
b3:
	if es != 0 {
		goto b4
	}
	et = 1
b5:
	if et != 0 {
		goto b6
	}
	cM = aK
b7:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(bM == 2) != 0 {
		goto b8
	}
	ev = bP
b9:
	ew = ev
b2:
	hJ = m.G1
	if hJ == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hT = m.G1
	if hT == 1 {
		i = Y
		j = h
		k = c
		l = bb
		n = ar
		o = y
		p = v
		q = aq
		r = F
		s = e
		t = 13
		goto a
	}
	bQ = bc
	goto bf
bO:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 12
	he = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(cG)))
	hg = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	Z = hf
	ek = hh
	el = hg
	goto bP
j:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = cQ
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cN
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = cP
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 12
	bc = 0
	goto c
bQ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	bM = ho
	goto bR
bS:
	hq = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+28)))
	bN = base.B2i32(hr&4 == 0)
	aJ = hq
	goto bT
bU:
	if bN != 0 {
		aK = Z
		cK = bN
		af = aJ
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	en = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	eo = base.B2i32(uint32(em) < uint32(en))
	if uint32(em) < uint32(en) {
		aK = Z
		cK = eo
		af = aJ
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)+104))
	if ep != 0 {
		cH = eo
		cI = ep
		goto bV
	}
	bc = 0
	goto c
bW:
	m.StepsLeft = b - 1
	hu = Fn1672(m, Z)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		cN = Z
		cO = cH
		cP = cI
		cQ = 0
		goto j
	}
	cJ = hu
	goto bX
bY:
	bc = cJ
	goto c
bZ:
	hy = *(*int32)(unsafe.Add(a, uint32(af)+44))
	bO = hy
	goto b0
b1:
	bP = bO
	es = af
	goto b3
b4:
	et = hz
	goto b5
b6:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bM == 1) != 0 {
		goto cb
	}
	cL = aK
cc:
	hF = m.G1
	if hF == 0 {
		goto cd
	}
	cM = cL
	goto b7
cb:
	m.StepsLeft = b - 1
	hD = Fn1673(m, aK)
	a = m.M
	b = m.StepsLeft
	eu = 1
	hE = m.G1
	if hE == eu {
		cN = aK
		cO = bP
		cP = af
		cQ = eu
		goto j
	}
	cL = hD
	goto cc
cd:
	bc = cL
	goto c
b8:
	m.StepsLeft = b - 1
	hH = Fn1674(m, cM)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		cN = cM
		cO = bP
		cP = af
		cQ = 2
		goto j
	}
	ev = hH
	goto b9
ca:
	bc = ew
	goto c
bg:
	if bQ != 0 {
		G = Y
		z = h
		H = bQ
		I = ar
		J = y
		K = v
		L = aq
		N = F
		O = e
		goto b
	}
	ex = y + 1
	bR = 16711935
	cS = 8
	ey = base.I32_rotr(ex&bR, cS)
	ez = *(*int32)(unsafe.Add(a, uint32(F)+56))
	eA = 24
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = ey | base.I32_rotr(ex, eA)&bR
	hV = *(*int32)(unsafe.Add(a, uint32(F)+56))
	cT = base.I32_rotr(c&bR, cS)
	*(*int32)(unsafe.Add(a, uint32(hV+y<<2+cS))) = cT | base.I32_rotr(c, eA)&bR
	if h == 0 {
		aM = cT
		aN = y
		aO = v
		goto d
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if hW&4 != 0 {
		aM = cT
		aN = y
		aO = v
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(as)+20))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+12)))
	if hX != 0 {
		aM = as
		aN = y
		aO = aL
		goto d
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(as)+28)))
	if bd&2 == 0 {
		aM = as
		aN = bd
		aO = aL
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aL)+104))
	if hY != 0 {
		aM = as
		aN = bd
		aO = aL
		goto d
	}
	hZ = bd&65515 | 16
	*(*uint16)(unsafe.Add(a, uint32(as)+28)) = uint16(hZ)
	aM = as
	aN = bd
	aO = aL
d:
	cU = aM
	bS = aN
	bT = aO
	bU = ey
	bV = ez
	goto bh
bi:
	h1 = m.G1
	if h1 == 2 {
		goto ce
	}
	eB = P
	aP = Y
	bW = c
cf:
	h9 = m.G1
	if h9 == 2 {
		goto cg
	}
	cW = P
ch:
	ih = m.G1
	if ih == 0 {
		goto ci
	}
	bX = eB
cj:
	ij = m.G1
	if ij == 0 {
		goto ck
	}
	bY = bX
cl:
	il = m.G1
	eC = 0
	if base.B2i32(il == eC)|base.B2i32(cW == eC) != 0 {
		goto cm
	}
	be = bY
cn:
	io = m.G1
	if io == 0 {
		goto co
	}
	bf = be
t:
	ip = m.G1
	if ip == 0 {
		goto cp
	}
	cX = aP
cq:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(cW == 1) != 0 {
		goto cr
	}
	eG = cX
cs:
	iu = m.G1
	if iu == 0 {
		bZ = eG
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iE = m.G1
	if iE == 1 {
		i = Y
		j = h
		k = c
		l = cU
		n = ar
		o = bS
		p = bT
		q = bU
		r = F
		s = bV
		t = 14
		goto a
	}
	cZ = bZ
	goto bj
ce:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 12
	h5 = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	eB = h8
	aP = h6
	bW = h7
	goto cf
u:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = eJ
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = eI
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = eH
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 12
	bZ = 0
	goto g
cg:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	cW = ig
	goto ch
ci:
	ii = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	bX = ii
	goto cj
ck:
	if bX != 0 {
		bf = bX
		goto t
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	bY = ik
	goto cl
cm:
	m.StepsLeft = b - 1
	im = Fn1836(m, bY)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		eH = bY
		eI = aP
		eJ = 0
		goto u
	}
	be = im
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = be
	if be != 0 {
		bf = be
		goto t
	}
	bZ = 7
	goto g
cp:
	eD = 0
	iq = *(*int32)(unsafe.Add(a, uint32(bf)))
	eE = base.B2i32(uint32(bW) <= uint32(iq))
	if eE == eD {
		bZ = eD
		goto g
	}
	cX = eE
	goto cq
cr:
	m.StepsLeft = b - 1
	is = Fn1837(m, bf, bW)
	a = m.M
	b = m.StepsLeft
	eF = 1
	it = m.G1
	if it == eF {
		eH = bf
		eI = cX
		eJ = eF
		goto u
	}
	eG = is
	goto cs
bk:
	if h != 0 {
		ak = h
		c0 = bg
		goto bq
	}
	b0 = d + 56
	goto bl
bm:
	m.StepsLeft = b - 1
	iI = Fn1890(m, aQ, c, b0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		i = aQ
		j = b0
		k = c
		l = bg
		n = ag
		o = ah
		p = W
		q = ai
		r = aj
		s = aa
		t = 15
		goto a
	}
	b1 = iI
	goto bn
bo:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if b1 != 0 {
		G = aQ
		z = eK
		H = b1
		I = ag
		J = ah
		K = W
		L = ai
		N = aj
		O = aa
		goto b
	}
	eL = eK
	goto bp
br:
	iM = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	aR = iM
	goto bs
bt:
	c1 = 0
	iO = m.G1
	if iO == 2 {
		goto ct
	}
	ab = aR
	eM = c1
	eN = c1
cu:
	iW = m.G1
	if iW == 2 {
		goto cv
	}
	b2 = c1
cw:
	i3 = m.G1
	if i3 == 0 {
		goto cx
	}
	b3 = eM
	aS = eN
cy:
	i6 = m.G1
	if i6 == 0 {
		goto cz
	}
	c3 = b3
	c4 = aS
cA:
	i7 = m.G1
	eS = 0
	if base.B2i32(i7 == eS)|base.B2i32(b2 == eS) != 0 {
		goto cB
	}
	c5 = ab
cC:
	ja = m.G1
	if ja == 0 {
		goto cD
	}
	aT = c5
	c6 = c3
	al = c4
v:
	jb = m.G1
	if jb == 0 {
		goto cE
	}
	b4 = c6
cF:
	jd = m.G1
	je = m.G1
	if je != 0 {
		goto cG
	}
	if b4 != 0 {
		eY = b4
		goto cH
	}
	eT = *(*int32)(unsafe.Add(a, uint32(al)+156))
	jf = *(*int32)(unsafe.Add(a, uint32(al)+168))
	b5 = eT
	eU = base.B2i32(uint32(eT) <= uint32(jf))
cI:
	if eU != 0 {
		goto cJ
	}
	eV = 1
cK:
	if eV != 0 {
		goto cL
	}
	c8 = aT
cM:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(b2 == 2) != 0 {
		goto cN
	}
	eX = b5
cO:
	eY = eX
cH:
	jn = m.G1
	if jn == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jx = m.G1
	if jx == 1 {
		i = aR
		j = ak
		k = c
		l = c0
		n = ag
		o = ah
		p = W
		q = ai
		r = aj
		s = aa
		t = 16
		goto a
	}
	b6 = bh
	goto bu
ct:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 12
	iS = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(c2)))
	iU = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ab = iT
	eM = iV
	eN = iU
	goto cu
k:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dc
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = c9
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = db
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	bh = 0
	goto e
cv:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	b2 = i2
	goto cw
cx:
	i4 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+28)))
	b3 = base.B2i32(i5&4 == 0)
	aS = i4
	goto cy
cz:
	if b3 != 0 {
		aT = ab
		c6 = b3
		al = aS
		goto v
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	eQ = base.B2i32(uint32(eO) < uint32(eP))
	if uint32(eO) < uint32(eP) {
		aT = ab
		c6 = eQ
		al = aS
		goto v
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)+104))
	if eR != 0 {
		c3 = eQ
		c4 = eR
		goto cA
	}
	bh = 0
	goto e
cB:
	m.StepsLeft = b - 1
	i8 = Fn1672(m, ab)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		c9 = ab
		da = c3
		db = c4
		dc = 0
		goto k
	}
	c5 = i8
	goto cC
cD:
	bh = c5
	goto e
cE:
	jc = *(*int32)(unsafe.Add(a, uint32(al)+44))
	b4 = jc
	goto cF
cG:
	b5 = b4
	eU = al
	goto cI
cJ:
	eV = jd
	goto cK
cL:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(b2 == 1) != 0 {
		goto cQ
	}
	c7 = aT
cR:
	jj = m.G1
	if jj == 0 {
		goto cS
	}
	c8 = c7
	goto cM
cQ:
	m.StepsLeft = b - 1
	jh = Fn1673(m, aT)
	a = m.M
	b = m.StepsLeft
	eW = 1
	ji = m.G1
	if ji == eW {
		c9 = aT
		da = b5
		db = al
		dc = eW
		goto k
	}
	c7 = jh
	goto cR
cS:
	bh = c7
	goto e
cN:
	m.StepsLeft = b - 1
	jl = Fn1674(m, c8)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		c9 = c8
		da = b5
		db = al
		dc = 2
		goto k
	}
	eX = jl
	goto cO
cP:
	bh = eY
	goto e
bv:
	if b6 != 0 {
		aU = aR
		am = ak
		at = b6
		au = ag
		av = ah
		aw = W
		ax = ai
		ay = aj
		az = aa
		goto f
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	eZ = 24
	b7 = 16711935
	e0 = 8
	*(*int32)(unsafe.Add(a, uint32(jz))) = base.I32_rotr(W, eZ)&b7 | base.I32_rotr(W&b7, e0)
	e1 = 0
	jA = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(jA)+4)) = e1
	jB = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	*(*int32)(unsafe.Add(a, uint32(jB)+32)) = base.I32_rotr(c, eZ)&b7 | base.I32_rotr(c&b7, e0)
	aU = aR
	am = ak
	at = e1
	au = ag
	av = ah
	aw = W
	ax = ai
	ay = aj
	az = aa
	goto f
bw:
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(jE)
	aV = *(*int32)(unsafe.Add(a, uint32(am)+72))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+28)))
	if jF&32 == 0 {
		b8 = aV
		goto bx
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(bi)+144))
	*(*int32)(unsafe.Add(a, uint32(bi)+144)) = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = e2
	jG = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	*(*int32)(unsafe.Add(a, uint32(bi)+128)) = jG - 1
	de = e2
	df = bi
	dg = aV
	aW = at
	dh = au
	di = av
	dj = aw
	dk = ax
	dl = ay
	dm = az
	goto r
by:
	m.StepsLeft = b - 1
	Fn1638(m, b8)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		i = aU
		j = am
		k = b8
		l = at
		n = au
		o = av
		p = aw
		q = ax
		r = ay
		s = az
		t = 17
		goto a
	}
	goto bz
bA:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if e3 == 0 {
		ca = aW
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+28)))
	if jK&32 == 0 {
		dn = bj
		goto bB
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	jL = *(*int32)(unsafe.Add(a, uint32(b9)+144))
	*(*int32)(unsafe.Add(a, uint32(b9)+144)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	*(*int32)(unsafe.Add(a, uint32(b9)+128)) = jM - 1
	ca = aW
	goto h
bC:
	m.StepsLeft = b - 1
	Fn1638(m, dn)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		i = de
		j = df
		k = dn
		l = aW
		n = dh
		o = di
		p = dj
		q = dk
		r = dl
		s = dm
		t = 18
		goto a
	}
	goto bD
bE:
	m.G0 = d - -64
	m.StepsLeft = b
	return ca
}
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var am, en, eo, ep, eq, er, D, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var b, C, cr, an, f, ao, ap, cs, bB, eB, eC, eD, eE, eF, eG, eH int32
	var g, eI, ct, cu, bC, G, eJ, cv, eK, eL, eM, eN, aO, d, eO, eP int32
	var cw, eQ, aP, eR, cx, cy, cz, L, bD, aQ, eS, cA, eT, eU, cB, bE int32
	var bF, bG, eV, cC, eW, eX, cD, eY, eZ, cE, A, bH, H, e0, cF, y int32
	var bI, e1, e2, e3, cG, cH, cI, bJ, e4, e5, e6, e7, e8, e9, cJ, fa int32
	var fb, aR, aS, fc, fd, fe, ff, fg, fh, fi, fj, cK, fk, fl, cL, fm int32
	var fn, fo, fp, fq, fr, fs, ft, cM, fu, fv, fw, bK, fx, cN, fy, fz int32
	var cO, X, w, I, fA, fB, fC, fD, Y, fE, fF, bL, cP, aT, Z, fG int32
	var bM, u, B, cQ, fH, fI, aU, cR, cS, fJ, fK, fL, fM, fN, fO, cT int32
	var cU, cV, fP, fQ, fR, fS, aq, bN, aV, fT, cW, cX, cY, ar, fU, fV int32
	var cZ, aW, aX, bO, aa, fW, fX, fY, fZ, f0, c0, aY, P, f1, f2, aZ int32
	var f3, f4, a0, f5, f6, f7, bP, f8, f9, ga, gb, gc, c1, c2, c3, bQ int32
	var gd, ge, a1, gf, gg, bR, a2, gh, gi, gj, a3, gk, c4, bS, gl, gm int32
	var gn, gp, gq, c5, as, at, x, au, av, gr, a4, gs, bT, bU, c6, c7 int32
	var bV, ab, a5, F, gt, c8, gu, gv, c9, bW, gw, da, gx, gy, db, dc int32
	var e, gz, gA, a6, gB, gC, dd, a7, Q, gD, gE, a8, gF, gG, a9, gH int32
	var gI, gJ, bX, gK, gL, gM, gN, gO, de, df, dg, bY, gP, gQ, ba, gR int32
	var gS, dh, bb, gT, bc, gU, gV, gW, bd, gX, di, bZ, gY, gZ, g0, g1 int32
	var g2, dj, dk, R, b0, g3, g4, be, g5, bf, g6, dl, bg, g7, b1, ac int32
	var dm, dn, do, dp, b2, dq, dr, ds, b3, dt, du, g8, aw, dv, g9, bh int32
	var ha, b4, bi, hb, dw, hc, hd, J, he, bj, hf, dx, hg, hh, ax, hi int32
	var hj, hk, hl, hm, hn, bk, ho, dy, b5, hp, hq, hr, hs, ht, dz, dA int32
	var dB, hu, bl, dC, dD, hv, hw, dE, dF, dG, b6, b7, S, hx, ay, hy int32
	var bm, N, hz, az, hA, dH, hB, hC, hD, hE, hF, bn, hG, hH, hI, hJ int32
	var T, b8, ad, b9, hK, hL, hM, hN, hO, hP, hQ, hR, dI, hS, hT, dJ int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, bo, h3, h4, h5, h6, h7, dK int32
	var h8, dL, dM, h9, dN, dO, dP, bp, bq, dQ, ia, ca, br, bs, ib, aA int32
	var ic, dR, id, ie, ig, ih, ii, bt, ij, ik, il, im, U, cb, ae, cc int32
	var in, io, ip, iq, ir, is, it, iu, dS, iv, iw, dT, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, bu, iG, iH, iI, iJ, iK, dU, iL, dV, iM, dW int32
	var iN, dX, dY, aB, aC, aD, v, iO, bv, bw, iP, af, dZ, aE, d0, ag int32
	var aF, d1, d2, iQ, d3, d4, cd, iR, iS, iT, d5, d6, d7, V, iU, d8 int32
	var iV, d9, iW, ea, iX, iY, iZ, i0, ce, cf, aG, i1, cg, i2, ch, ci int32
	var eb, ah, i3, i4, cj, aH, i5, aI, ai, aJ, aK, ec, ck, ed, i6, i7 int32
	var i8, i9, ee, bx, by, cl, cm, aL, ja, ef, jb, jc, jd, cn, je, co int32
	var jf, jg, jh, eg, K, ji, jj, jk, z, jl, h, i, j, k, l, n int32
	var o, p, jm, jn, jo, jp, jq, jr, E, js, jt, ju int32
	var eh, jv, jw, q, r, W, jx, ei, ej, aj, ak, jy, jz, ek, bz, jA int64
	var el, aM, jB, jC, O, al, em, bA, aN, cp, cq, s, t int64
	_, _, _, _ = f9, gb, gL, gN
	am = 0
	eh = 0
	en = m.G1
	if en == 2 {
		goto x
	}
	b = l0
	C = l1
	cr = l2
	an = l3
	f = l4
	ao = am
	ap = am
	cs = am
	bB = am
	q = eh
	r = eh
y:
	eB = m.G1
	if eB == 2 {
		goto z
	}
	g = am
A:
	eI = m.G1
	if eI == 0 {
		goto B
	}
	bC = cr
	G = cs
C:
	eJ = m.G1
	cv = 0
	if base.B2i32(eJ == cv)|base.B2i32(g == cv) != 0 {
		goto D
	}
E:
	eL = m.G1
	if eL == 0 {
		goto F
	}
	aO = bC
	d = bB
G:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	aP = aO
I:
	eR = m.G1
	if eR == 0 {
		goto J
	}
	L = aP
	bD = an
	aQ = ap
K:
	eS = m.G1
	if eS == 0 {
		goto L
	}
	bF = bD
	bG = ao
M:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	cD = bG
O:
	eY = m.G1
	if eY == 0 {
		goto P
	}
	cE = L
Q:
	A = cE
	bH = bF
	H = cD
p:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	y = bH
	bI = aQ
S:
	e1 = m.G1
	if e1 == 0 {
		goto T
	}
	bJ = bI
U:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
	cN = bJ
W:
	fy = m.G1
	if fy == 0 {
		goto X
	}
	cO = H
Y:
	X = A
	w = cO
	I = cN
f:
	fA = m.G1
	if fA == 0 {
		goto Z
	}
aa:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	Y = X
ac:
	fE = m.G1
	if fE == 0 {
		goto ad
	}
	bO = Y
	aa = I
ae:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	fY = m.G1
	if fY == 0 {
		goto ah
	}
	aY = C
	P = bO
ai:
	f1 = m.G1
	if f1 == 0 {
		goto aj
	}
	aZ = aY
ak:
	f3 = m.G1
	if f3 == 0 {
		goto al
	}
	a0 = aZ
am:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	bP = aa
ao:
	f8 = m.G1
	if f8 == 0 {
		goto ap
	}
	c2 = a0
aq:
	c3 = c2
	bQ = bP
ar:
	gd = m.G1
	if gd == 0 {
		goto as
	}
	a1 = c3
at:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
av:
	bR = a1
	a2 = bQ
aw:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(g == 8) != 0 {
		goto ax
	}
	a3 = P
ay:
	gk = m.G1
	if gk == 0 {
		goto az
	}
	bS = bR
aA:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(g == 9) != 0 {
		goto aB
	}
aC:
	gn = m.G1
	if gn == 0 {
		goto aD
	}
	as = bS
	at = a3
	x = y
	au = w
	av = a2
k:
	gr = m.G1
	if gr != 0 {
		goto aE
	}
	a4 = base.B2i32(as != 3)
aF:
	gs = m.G1
	if gs == 0 {
		goto aG
	}
	bV = a4
	ab = at
	a5 = au
	F = av
aH:
	gt = m.G1
	if gt == 0 {
		goto aI
	}
	bW = bV
aJ:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(g == 10) != 0 {
		goto aK
	}
	db = a5
aL:
	dc = bW
	e = db
aM:
	gz = m.G1
	if gz == 0 {
		goto aN
	}
	a6 = dc
aO:
	gB = m.G1
	if gB == 0 {
		goto aP
	}
	a7 = a6
	Q = ab
aQ:
	gD = m.G1
	if gD == 0 {
		goto aR
	}
	a8 = a7
aS:
	gF = m.G1
	if gF == 0 {
		goto aT
	}
	a9 = a8
aU:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 11) != 0 {
		goto aV
	}
	bX = F
aW:
	gK = m.G1
	if gK == 0 {
		goto aX
	}
	df = a9
aY:
	dg = df
	bY = bX
aZ:
	gP = m.G1
	if gP == 0 {
		goto a0
	}
	ba = dg
a1:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(g == 12) != 0 {
		goto a2
	}
a3:
	dh = ba
	bb = bY
a4:
	gT = m.G1
	if gT == 0 {
		goto a5
	}
	bc = dh
a6:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(g == 13) != 0 {
		goto a7
	}
	bd = Q
a8:
	gX = m.G1
	if gX == 0 {
		goto a9
	}
	bZ = bc
ba:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(g == 14) != 0 {
		goto bb
	}
bc:
	g0 = m.G1
	if g0 == 0 {
		goto bd
	}
	dk = bZ
	R = bd
	b0 = bb
be:
	g3 = m.G1
	if g3 == 0 {
		goto bf
	}
	bh = dk
bg:
	ha = m.G1
	if ha == 0 {
		goto bh
	}
	bi = bh
bi:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(g == 15) != 0 {
		goto bj
	}
	J = b0
bk:
	he = m.G1
	if he != 0 {
		goto bl
	}
	bj = base.B2i32(uint32(J) < 4294967291)
bm:
	hf = m.G1
	if hf == 0 {
		goto bn
	}
	ax = bj
bo:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(g == 16) != 0 {
		goto bp
	}
bq:
	hk = m.G1
	if hk == 0 {
		goto br
	}
bs:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(g == 17) != 0 {
		goto bt
	}
	bk = R
bu:
	ho = m.G1
	if ho == 0 {
		goto bv
	}
	b5 = ax
bw:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(g == 18) != 0 {
		goto bx
	}
by:
	hr = m.G1
	if hr == 0 {
		goto bz
	}
	dA = b5
	dB = bk
bA:
	hu = m.G1
	if hu == 0 {
		goto bB
	}
	dF = dA
	dG = dB
bC:
	b6 = dF
	b7 = dG
	S = J
q:
	hx = m.G1
	if hx == 0 {
		goto bD
	}
	bm = b6
	N = b7
	aj = q
	ak = r
bE:
	hz = m.G1
	if hz == 0 {
		goto bF
	}
	az = bm
bG:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(g == 19) != 0 {
		goto bH
	}
bI:
	h7 = m.G1
	if h7 == 0 {
		aB = az
		aC = N
		aD = e
		v = S
		O = aj
		al = ak
		goto g
	}
	dK = az
bJ:
	h8 = m.G1
	if h8 == 0 {
		goto bK
	}
	dP = dK
	bp = N
	bq = e
	dQ = S
	ek = aj
	bz = ak
bL:
	ia = m.G1
	if ia == 0 {
		goto bM
	}
	br = dP
	bs = dQ
	aM = ek
bN:
	ib = m.G1
	if ib == 0 {
		goto bO
	}
	aA = br
bP:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 20) != 0 {
		goto bQ
	}
bR:
	iK = m.G1
	if iK == 0 {
		aB = aA
		aC = bp
		aD = bq
		v = bs
		O = aM
		al = bz
		goto g
	}
	dU = aA
bS:
	iL = m.G1
	if iL == 0 {
		goto bT
	}
	dX = dU
	dY = bp
bU:
	aB = dX
	aC = dY
	aD = bq
	v = bs
	O = aM
	al = bz
g:
	iO = m.G1
	if iO == 0 {
		goto bV
	}
	bx = aB
	by = aC
	cl = x
	cm = f
	aL = aD
	cp = O
bW:
	ja = m.G1
	if bx != 0 {
		goto bX
	}
	ef = 1
bY:
	if ef != 0 {
		goto bZ
	}
	co = aL
b0:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(g == 22) != 0 {
		goto b1
	}
	eg = co
b2:
	K = eg
b3:
	ji = m.G1
	if ji == 0 {
		goto b4
	}
b5:
	z = by
c:
	jl = m.G1
	if jl == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 52
	er = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	et = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(D)+32))
	jv = *(*int64)(unsafe.Add(a, uint32(D)+36))
	jw = *(*int64)(unsafe.Add(a, uint32(D)+44))
	eA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = es
	C = eA
	cr = et
	an = eu
	f = ev
	ao = ew
	ap = ex
	cs = ey
	bB = ez
	q = jv
	r = jw
	goto y
a:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = p
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(E)+36)) = s
	*(*int64)(unsafe.Add(a, uint32(E)+44)) = t
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 52
	m.StepsLeft = c
	return 0
z:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	g = eH
	goto A
B:
	ct = m.G0
	cu = ct - 32
	m.G0 = cu
	bC = ct
	G = cu
	goto C
D:
	m.StepsLeft = c - 1
	Fn2099(m, b)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		h = C
		i = bC
		j = an
		k = f
		l = ao
		n = ap
		o = bB
		s = q
		t = r
		p = 0
		goto a
	}
	goto E
F:
	if C != 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
		*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
		*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
		eM = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
		eN = *(*int32)(unsafe.Add(a, uint32(f)))
		aO = eN
		d = b + 176
		goto G
	}
	z = 0
	goto c
H:
	m.StepsLeft = c - 1
	eP = Fn2101(m, aO, d)
	a = m.M
	c = m.StepsLeft
	cw = 1
	eQ = m.G1
	if eQ == cw {
		h = C
		i = aO
		j = an
		k = f
		l = ao
		n = ap
		o = d
		s = q
		t = r
		p = cw
		goto a
	}
	aP = eP
	goto I
J:
	if aP != 0 {
		as = C
		at = aP
		x = an
		au = ao
		av = ap
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+16)))
	cz = 514
	L = cx
	bD = base.B2i32(cy&cz != cz)
	aQ = cy
	goto K
L:
	if bD != 0 {
		goto b7
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+18)))
	eT = base.B2i32(cA != 1)
	if cA == 1 {
		eU = *(*int32)(unsafe.Add(a, uint32(L)+8))
		A = L
		bH = eT
		H = eU
		goto p
	}
b7:
	cB = 0
	bE = aQ & 1
	if bE != 0 {
		A = L
		bH = bE
		H = cB
		goto p
	}
	bF = bE
	bG = cB
	goto M
N:
	cC = 1
	m.StepsLeft = c - 1
	eW = Fn1596(m, L, cC)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == cC {
		h = C
		i = L
		j = bF
		k = f
		l = bG
		n = aQ
		o = d
		s = q
		t = r
		p = 2
		goto a
	}
	cD = eW
	goto O
P:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = eZ
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	y = cF
	bI = base.B2i32(cF&2 == 0)
	goto S
T:
	if bI != 0 {
		goto b8
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	if e2 == 1 {
		e3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
		X = A
		w = H
		I = e3
		goto f
	}
b8:
	if y&16 != 0 {
		goto b9
	}
	cI = 0
	if y&1 != 0 {
		X = A
		w = H
		I = cI
		goto f
	}
	bJ = cI
	goto U
b9:
	cG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if y&1024 == 0 {
		X = A
		w = H
		I = cG
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	X = cH
	w = H
	I = cG + cH
	goto f
V:
	e5 = m.G1
	if e5 == 2 {
		goto ca
	}
	aR = A
	aS = 1
cb:
	fc = m.G1
	fd = m.G1
	if fd == 2 {
		goto cc
	}
	cK = 0
cd:
	if base.B2i32(fc == 0)|base.B2i32(cK == 0) != 0 {
		goto ce
	}
	cL = aS
cf:
	fm = m.G1
	if fm == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fx = m.G1
	if fx == 1 {
		h = C
		i = A
		j = y
		k = f
		l = H
		n = bJ
		o = d
		s = q
		t = r
		p = 3
		goto a
	}
	cN = bK
	goto W
ca:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fb = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aR = fa
	aS = fb
	goto cb
ch:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aR
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = aS
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 8
	bK = 0
	goto l
cc:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cK = fj
	goto cd
ce:
	m.StepsLeft = c - 1
	fk = Fn1596(m, aR, aS)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto ch
	}
	cL = fk
	goto cf
cg:
	if cL != 0 {
		fn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
		bK = fn
		goto l
	}
	bK = 0
	goto l
X:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cO = fz
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = I
	if w != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	z = 0
	goto c
ab:
	m.StepsLeft = c - 1
	fC = Fn2102(m, d, 0)
	a = m.M
	c = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		h = C
		i = X
		j = y
		k = f
		l = w
		n = I
		o = d
		s = q
		t = r
		p = 4
		goto a
	}
	Y = fC
	goto ac
ad:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+211)))
	if fF != 0 {
		aW = Y
		aX = I
		goto m
	}
	if Y <= 0 {
		aW = Y
		aX = I
		goto m
	}
	bL = Y - 1
ci:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cP = 1
	aT = bL + cP
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bL+w+cP))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[42]))))
	if fG != 0 {
		bL = aT
		goto ci
	}
	if Z == 0 {
		as = C
		at = aT
		x = y
		au = w
		av = Z
		goto k
	}
	bM = aT + w
	u = 0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = bM + u
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch cQ - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto cj
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto b
	case 38:
		goto ck
	default:
	}
	switch cQ - 194 {
	case 0:
		goto cl
	default:
	case 31:
		goto cm
	case 32:
		goto cn
	case 33:
		goto co
	case 45:
		goto cp
	}
b:
	ar = u + aT
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(w+ar))))
	if fU != 0 {
		goto cq
	}
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+213)) = uint8(fV)
	cZ = base.B2i32(0 < ar)
	if 0 < ar {
		as = C
		at = cZ
		x = y
		au = w
		av = Z
		goto k
	}
	aW = cZ
	aX = Z
m:
	bO = aW
	aa = aX
	goto ae
cr:
	aq = u + 2
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bN = bM + aq
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if aV != 226 {
		goto ct
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bN+1))))
	if fT != 128 {
		goto n
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bN+2))))
	if cW&254 == 168 {
		goto cu
	}
n:
	aq = aq + 1
	goto cs
cl:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	if fS != 160 {
		goto b
	}
	u = u + 2
	goto d
cm:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	if fQ != 154 {
		goto b
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if fR != 128 {
		goto b
	}
	u = u + 3
	goto d
cn:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	switch fO - 128 {
	case 0:
		goto cv
	case 1:
		goto cw
	default:
		goto b
	}
co:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	if fM != 128 {
		goto b
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if fN != 128 {
		goto b
	}
	u = u + 3
	goto d
cp:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	if fK != 187 {
		goto b
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if fL != 191 {
		goto b
	}
	u = u + 3
	goto d
ck:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	switch fH - 42 {
	case 0:
		goto cx
	default:
		goto b
	case 5:
		goto cr
	}
cj:
	u = u + 1
	goto d
cx:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if fI == 0 {
		goto b
	}
	aU = u + 4
cy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cR = bM + aU
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR-1))))
	if cS != 47 {
		goto cz
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cR-2))))
	if fJ == 42 {
		u = aU
		goto d
	}
cA:
	aU = aU + 1
	goto cy
cz:
	if cS == 0 {
		goto b
	}
	goto cA
cw:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if fP != 159 {
		goto b
	}
	u = u + 3
	goto d
cv:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if 0 <= base.I32_extend8_s(cT) {
		goto b
	}
	cU = cT & 255
	if 139 <= uint32(cU) {
		goto cB
	}
cC:
	u = u + 3
	goto d
cB:
	cV = cU - 168
	if 7 < uint32(cV) {
		goto b
	}
	if int32(1)<<(uint(cV)%32)&131 == 0 {
		goto b
	}
	goto cC
r:
	u = cX + base.B2i32(cY != 0)
	goto d
cu:
	cX = aq + 2
	cY = cW
	goto r
ct:
	if 13 < uint32(aV) {
		goto n
	}
	if int32(1)<<(uint(aV)%32)&9217 == 0 {
		goto n
	}
	cX = aq
	cY = aV
	goto r
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ar
	aW = ar
	aX = Z
	goto m
af:
	m.StepsLeft = c - 1
	Fn2104(m, d)
	a = m.M
	c = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		h = C
		i = bO
		j = y
		k = f
		l = w
		n = aa
		o = d
		s = q
		t = r
		p = 5
		goto a
	}
	goto ag
ah:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+211)))
	if fZ == 0 {
		f0 = *(*int32)(unsafe.Add(a, uint32(b)))
		c0 = *(*int32)(unsafe.Add(a, uint32(f0)+8))
		aY = base.B2i32(c0 == 0)
		P = c0
		goto ai
	}
	z = 7
	goto c
aj:
	if aY != 0 {
		bR = aY
		a2 = aa
		goto aw
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[29]))
	aZ = base.B2i32(f2 == 0)
	goto ak
al:
	if aZ != 0 {
		c3 = aZ
		bQ = aa
		goto ar
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[31]))
	a0 = f4
	goto am
an:
	m.StepsLeft = c - 1
	f6 = m.T0[a0].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		h = a0
		i = P
		j = y
		k = f
		l = w
		n = aa
		o = d
		s = q
		t = r
		p = 6
		goto a
	}
	bP = f6
	goto ao
ap:
	f9 = 18703064
	ga = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = ga - bP
	gb = 18703100
	gc = *(*int32)(unsafe.Add(a, _consts[33]))
	c1 = gc - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = c1
	c2 = c1
	goto aq
as:
	ge = *(*int32)(unsafe.Add(a, _consts[30]))
	a1 = ge
	goto at
au:
	m.StepsLeft = c - 1
	m.T0[a1].(func(*base.Module, int32))(m, P)
	a = m.M
	c = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		h = a1
		i = P
		j = y
		k = f
		l = w
		n = bQ
		o = d
		s = q
		t = r
		p = 7
		goto a
	}
	goto av
ax:
	m.StepsLeft = c - 1
	gi = Fn1608(m, 16921507, 0)
	a = m.M
	c = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		h = bR
		i = P
		j = y
		k = f
		l = w
		n = a2
		o = d
		s = q
		t = r
		p = 8
		goto a
	}
	a3 = gi
	goto ay
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = a3
	bS = c4
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn2099(m, b)
	a = m.M
	c = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = bS
		i = a3
		j = y
		k = f
		l = w
		n = a2
		o = d
		s = q
		t = r
		p = 9
		goto a
	}
	goto aC
aD:
	gp = *(*int32)(unsafe.Add(a, uint32(b)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	if gq != 0 {
		goto cD
	}
	c5 = 7
cE:
	z = c5
	goto c
cD:
	c5 = 1
	goto cE
aE:
	a4 = as
	goto aF
aG:
	if a4 != 0 {
		dP = a4
		bp = at
		bq = au
		dQ = av
		ek = q
		bz = r
		goto bL
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bU == bT {
		z = bT
		goto c
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+16)))
	c7 = 514
	bV = base.B2i32(c6&c7 != c7)
	ab = bT
	a5 = c6
	F = bU
	goto aH
aI:
	if bV != 0 {
		goto cF
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	gu = base.B2i32(c8 != 1)
	if c8 == 1 {
		gv = *(*int32)(unsafe.Add(a, uint32(F)+8))
		dc = gu
		e = gv
		goto aM
	}
cF:
	c9 = a5 & 1
	if c9 != 0 {
		z = ab
		goto c
	}
	bW = c9
	goto aJ
aK:
	da = 1
	m.StepsLeft = c - 1
	gx = Fn1596(m, F, da)
	a = m.M
	c = m.StepsLeft
	gy = m.G1
	if gy == da {
		h = bW
		i = ab
		j = x
		k = f
		l = a5
		n = F
		o = d
		s = q
		t = r
		p = 10
		goto a
	}
	db = gx
	goto aL
aN:
	if e == 0 {
		z = ab
		goto c
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a6 = base.B2i32(gA == 36)
	goto aO
aP:
	if a6 != 0 {
		dk = a6
		R = ab
		b0 = F
		goto be
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)))
	dd = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	a7 = base.B2i32(dd == 0)
	Q = dd
	goto aQ
aR:
	if a7 != 0 {
		dh = a7
		bb = F
		goto a4
	}
	gE = *(*int32)(unsafe.Add(a, _consts[29]))
	a8 = base.B2i32(gE == 0)
	goto aS
aT:
	if a8 != 0 {
		dg = a8
		bY = F
		goto aZ
	}
	gG = *(*int32)(unsafe.Add(a, _consts[31]))
	a9 = gG
	goto aU
aV:
	m.StepsLeft = c - 1
	gI = m.T0[a9].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	c = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		h = a9
		i = Q
		j = x
		k = f
		l = e
		n = F
		o = d
		s = q
		t = r
		p = 11
		goto a
	}
	bX = gI
	goto aW
aX:
	gL = 18703064
	gM = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = gM - bX
	gN = 18703100
	gO = *(*int32)(unsafe.Add(a, _consts[33]))
	de = gO - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = de
	df = de
	goto aY
a0:
	gQ = *(*int32)(unsafe.Add(a, _consts[30]))
	ba = gQ
	goto a1
a2:
	m.StepsLeft = c - 1
	m.T0[ba].(func(*base.Module, int32))(m, Q)
	a = m.M
	c = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		h = ba
		i = Q
		j = x
		k = f
		l = e
		n = bY
		o = d
		s = q
		t = r
		p = 12
		goto a
	}
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = e
	bc = G + 16
	goto a6
a7:
	m.StepsLeft = c - 1
	gV = Fn1608(m, 16920137, bc)
	a = m.M
	c = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		h = bc
		i = Q
		j = x
		k = f
		l = e
		n = bb
		o = d
		s = q
		t = r
		p = 13
		goto a
	}
	bd = gV
	goto a8
a9:
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = bd
	bZ = di
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn2099(m, b)
	a = m.M
	c = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		h = bZ
		i = bd
		j = x
		k = f
		l = e
		n = bb
		o = d
		s = q
		t = r
		p = 14
		goto a
	}
	goto bc
bd:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+8))
	if g2 != 0 {
		goto cG
	}
	dj = 7
cH:
	z = dj
	goto c
cG:
	dj = 1
	goto cH
bf:
	if e&3 == 0 {
		ac = e
		goto h
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g4 == 0 {
		goto cI
	}
	be = e + 1
	if be&3 == 0 {
		ac = be
		goto h
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if g5 == 0 {
		aw = be
		goto i
	}
	bf = e + 2
	if bf&3 == 0 {
		ac = bf
		goto h
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if g6 == 0 {
		aw = bf
		goto i
	}
	dl = 3
	bg = e + dl
	if bg&dl == 0 {
		ac = bg
		goto h
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if g7 == 0 {
		aw = bg
		goto i
	}
	b1 = e + 4
	if b1&3 != 0 {
		aw = b1
		goto i
	}
	ac = b1
h:
	dm = ac - 5
	dn = ac - 4
cJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	do = 4
	dp = dm + do
	b2 = dn + do
	dq = *(*int32)(unsafe.Add(a, uint32(b2)))
	dr = -2139062144
	if (16843008-dq|dq)&dr == dr {
		dm = dp
		dn = b2
		goto cJ
	}
	ds = dp
	b3 = b2
cK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dt = 1
	du = ds + dt
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if g8 != 0 {
		ds = du
		b3 = b3 + dt
		goto cK
	}
	aw = du
i:
	dv = aw - e
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dv & 1073741823
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bh = g9
	goto bg
cI:
	dv = 0
	goto cL
bh:
	if bh != 0 {
		bi = e + 1
		goto bi
	}
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	b6 = bh
	b7 = R
	S = b4
	goto q
bj:
	dw = 0
	m.StepsLeft = c - 1
	hc = Fn2105(m, d, dw, bi, dw)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		h = bi
		i = R
		j = x
		k = f
		l = e
		n = b0
		o = d
		s = q
		t = r
		p = 15
		goto a
	}
	J = hc
	goto bk
bl:
	bj = bi
	goto bm
bn:
	if bj != 0 {
		dA = bj
		dB = R
		goto bA
	}
	if J != -2 {
		hg = *(*int32)(unsafe.Add(a, uint32(b)))
		hh = *(*int32)(unsafe.Add(a, uint32(hg)+8))
		ax = hh
		goto bo
	}
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dx)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	z = dx
	goto c
bp:
	m.StepsLeft = c - 1
	Fn1590(m, ax)
	a = m.M
	c = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		h = ax
		i = R
		j = x
		k = f
		l = e
		n = J
		o = d
		s = q
		t = r
		p = 16
		goto a
	}
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	goto bs
bt:
	m.StepsLeft = c - 1
	hm = Fn1608(m, 16920137, G)
	a = m.M
	c = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		h = ax
		i = R
		j = x
		k = f
		l = e
		n = J
		o = d
		s = q
		t = r
		p = 17
		goto a
	}
	bk = hm
	goto bu
bv:
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = bk
	b5 = dy
	goto bw
bx:
	m.StepsLeft = c - 1
	Fn2099(m, b)
	a = m.M
	c = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		h = b5
		i = bk
		j = x
		k = f
		l = e
		n = J
		o = d
		s = q
		t = r
		p = 18
		goto a
	}
	goto by
bz:
	hs = *(*int32)(unsafe.Add(a, uint32(b)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+8))
	if ht != 0 {
		goto cM
	}
	dz = 7
cN:
	z = dz
	goto c
cM:
	dz = 1
	goto cN
bB:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dC = 0
	dD = base.B2i32(bl == dC)
	if dD != dC {
		hw = 11
		*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(hw)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
		dE = *(*int32)(unsafe.Add(a, uint32(b)+228))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = dE
		dF = dE
		dG = bl
		goto bC
	}
	hv = 12
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(hv)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	b6 = dD
	b7 = bl
	S = J
	goto q
bD:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hy = base.B2i32(ay == 0)
	if ay == 0 {
		aB = hy
		aC = ay
		aD = e
		v = S
		O = q
		al = r
		goto g
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ei = base.I64_extend_i32_u(ay)
	ej = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bm = base.B2i32(uint64(ei+ej) < uint64(jx))
	N = ay
	aj = ei
	ak = ej
	goto bE
bF:
	if bm != 0 {
		dK = bm
		goto bJ
	}
	az = b + 48
	goto bG
bH:
	dH = 0
	hB = m.G1
	if hB == 2 {
		goto cO
	}
	T = az
	b8 = e
	ad = N
	b9 = dH
cP:
	hK = m.G1
	hL = m.G1
	if hL == 2 {
		goto cQ
	}
	dI = dH
cR:
	if base.B2i32(hK == 0)|base.B2i32(dI == 0) != 0 {
		goto cS
	}
	dJ = b9
cT:
	hU = m.G1
	if dJ|hU == 0 {
		goto cU
	}
s:
	h6 = m.G1
	if h6 == 1 {
		h = az
		i = N
		j = x
		k = f
		l = e
		n = S
		o = d
		s = aj
		t = ak
		p = 19
		goto a
	}
	goto bI
cO:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 16
	hF = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bn)))
	hH = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	T = hG
	b8 = hH
	ad = hI
	b9 = hJ
	goto cP
cV:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = T
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = b9
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 16
	goto s
cQ:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	dI = hR
	goto cR
cS:
	m.StepsLeft = c - 1
	hS = Fn2129(m, T, ad)
	a = m.M
	c = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		goto cV
	}
	dJ = hS
	goto cT
cU:
	if ad != 0 {
		goto cW
	}
cX:
	jy = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = jy + base.I64_extend_i32_u(ad)
	goto s
cW:
	hV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(T)+16))
	base.MemoryCopy(m, hV+hW, b8, ad)
	goto cX
bK:
	dL = 0
	dM = base.B2i32(N == dL)
	if dM == dL {
		goto cY
	}
	dO = dM
cZ:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jz + aj
	aB = dO
	aC = N
	aD = e
	v = S
	O = aj
	al = ak
	goto g
cY:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dN = h9 + base.I32_wrap_i64(ak)
	base.MemoryCopy(m, dN, e, N)
	dO = dN
	goto cZ
bM:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	jA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	el = *(*int64)(unsafe.Add(a, uint32(b)+64))
	br = base.B2i32(uint64(el+1) < uint64(jA))
	bs = ca
	aM = el
	goto bN
bO:
	if br != 0 {
		dU = br
		goto bS
	}
	aA = b + 48
	goto bP
bQ:
	dR = 0
	id = m.G1
	if id == 2 {
		goto c0
	}
	U = aA
	cb = 16977501
	ae = 1
	cc = dR
c1:
	in = m.G1
	io = m.G1
	if io == 2 {
		goto c2
	}
	dS = dR
c3:
	if base.B2i32(in == 0)|base.B2i32(dS == 0) != 0 {
		goto c4
	}
	dT = cc
c5:
	ix = m.G1
	if dT|ix == 0 {
		goto c6
	}
t:
	iJ = m.G1
	if iJ == 1 {
		h = aA
		i = bp
		j = x
		k = f
		l = bq
		n = bs
		o = d
		s = aM
		t = bz
		p = 20
		goto a
	}
	goto bR
c0:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 16
	ii = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(bt)))
	ik = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	il = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	im = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	U = ij
	cb = ik
	ae = il
	cc = im
	goto c1
c7:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = 0
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = U
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cc
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 16
	goto t
c2:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	dS = iu
	goto c3
c4:
	m.StepsLeft = c - 1
	iv = Fn2129(m, U, ae)
	a = m.M
	c = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		goto c7
	}
	dT = iv
	goto c5
c6:
	if ae != 0 {
		goto c8
	}
c9:
	jB = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = jB + base.I64_extend_i32_u(ae)
	goto t
c8:
	iy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(U)+16))
	base.MemoryCopy(m, iy+iz, cb, ae)
	goto c9
bT:
	dV = base.I32_wrap_i64(aM)
	iM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dW = dV + iM
	iN = 36
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(iN)
	jC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jC + 1
	dX = dW
	dY = dV
	goto bU
bV:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(bw) <= uint32(v) {
		goto da
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+af))))
	aE = int32(uint32(dZ) >> 4)
	if 192 <= uint32(dZ) {
		goto db
	}
	cj = 1
	aH = aE
dc:
	bA = base.I64_extend_i32_u(cj) + (base.I64_extend_i32_u(v) + base.I64_extend_i32_u(aH)&255)
	if uint64(bA) <= uint64(base.I64_extend_i32_u(bw)) {
		goto u
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint64(bA) <= uint64(base.I64_extend_i32_u(bw-i5)) {
		goto u
	}
	aI = 0
	ai = af
	aJ = aH
	aK = bv
	aN = bA
j:
	ec = aI + v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + ec
	ck = 0
	ed = ai + v
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if uint32(i6&15) < 11 {
		z = ck
		goto c
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if i7 != 0 {
		z = ck
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	i9 = i8 & 15
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(i9)
	ee = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bx = base.B2i32(ee == 0)
	by = ck
	cl = ai
	cm = aJ
	aL = ee
	cp = aN
	goto bW
da:
	iP = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = 0
	ai = iP
	aJ = f
	aK = bv
	aN = O
	goto j
db:
	if aE == 12 {
		goto dd
	}
	ag = G + 28
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch aE - 13 {
	case 0:
		goto de
	case 1:
		goto df
	default:
	}
	d5 = v + 8
	if uint32(aF) <= uint32(d5) {
		goto dg
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	V = d7 + v
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(V+1))))
	if iU != 0 {
		goto dh
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(V+2))))
	if iV != 0 {
		goto di
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(V+3))))
	if iW != 0 {
		goto dj
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(V+4))))
	if iX != 0 {
		ch = 0
		ci = 0
		goto v
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(V+6))))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(V+5))))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(V+7))))
	ce = iY<<16 | iZ<<24 | i0<<8
	cf = d5 + d7
	aG = 9
w:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	cg = ce | i1
	em = base.I64_extend_i32_u(aG) + (base.I64_extend_i32_u(cg) + base.I64_extend_i32_u(v))
	if uint64(em) <= uint64(base.I64_extend_i32_u(aF)) {
		ch = aG
		ci = cg
		goto v
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint64(base.I64_extend_i32_u(aF-i2)) < uint64(em) {
		goto o
	}
	ch = aG
	ci = cg
v:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci
	ah = ch
e:
	i3 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aI = ah
	ai = af
	aJ = aE
	aK = i3
	aN = O
	goto j
dk:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+af))))
	cj = 2
	aH = i4
	goto dc
dd:
	d0 = v + 1
	if uint32(d0) < uint32(bw) {
		goto dk
	}
	aI = 0
	ai = af
	aJ = aE
	aK = bv
	aN = O
	goto j
o:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = eb
	ah = eb
	goto e
df:
	d3 = v + 4
	if uint32(aF) <= uint32(d3) {
		goto o
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = d4 + v
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(cd+2))))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(cd+1))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(cd+3))))
	ce = iR<<16 | iS<<24 | iT<<8
	cf = d3 + d4
	aG = 5
	goto w
de:
	d1 = v + 2
	if uint32(aF) <= uint32(d1) {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+d2+1))))
	ce = iQ << 8
	cf = d2 + d1
	aG = 3
	goto w
dg:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6
	ah = d6
	goto e
dh:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = d8
	ah = d8
	goto e
di:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = d9
	ah = d9
	goto e
dj:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = ea
	ah = ea
	goto e
u:
	aI = cj
	ai = af
	aJ = aH
	aK = aH & 255
	aN = bA
	goto j
bX:
	ef = ja
	goto bY
bZ:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(g == 21) != 0 {
		goto dl
	}
	cn = aL
dm:
	je = m.G1
	if je == 0 {
		K = cn
		goto b3
	}
	co = cn
	goto b0
dl:
	m.StepsLeft = c - 1
	jc = Fn1603(m, aL, 24)
	a = m.M
	c = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		h = bx
		i = by
		j = cl
		k = cm
		l = aL
		n = v
		o = d
		s = cp
		t = al
		p = 21
		goto a
	}
	cn = jc
	goto dm
b1:
	m.StepsLeft = c - 1
	jg = Fn1588(m, 24)
	a = m.M
	c = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		h = bx
		i = by
		j = cl
		k = cm
		l = co
		n = v
		o = d
		s = cp
		t = al
		p = 22
		goto a
	}
	eg = jg
	goto b2
b4:
	if K != 0 {
		cq = 0
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = cq
		*(*int64)(unsafe.Add(a, uint32(K))) = cq
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = cq
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967297
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
		*(*int32)(unsafe.Add(a, uint32(K)+4)) = v
		jj = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = jj
		jk = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(K))) = jk
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	z = 7
	goto c
b6:
	m.G0 = G + 32
	m.StepsLeft = c
	return z
}
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, fP, fQ, fR, fS, fT, t, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, b, g, h, x, ca, T, cb, U, cc, ai, f4, f5, f6, f7, f8 int32
	var f9, ga, f, gb, aS, gc, db, dc, gd, aj, ak, al, ge, dd, gf, de int32
	var gg, gh, gi, gj, gk, aT, gl, gm, gn, B, cd, aU, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, df, gy, gz, am, gA, dg, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, aV, gK, gL, gM, gN, gO, gP, gQ, ce, gR, dh, di int32
	var dj, cf, aW, aX, gS, aY, gT, cg, aZ, dk, dl, a0, a1, a2, gU, gV int32
	var gW, gX, gY, gZ, a3, g0, g1, g2, C, ch, a4, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, dm, hc, hd, an, he, dn, hf, hg, hh, hi, hj, hk int32
	var hl, hm, hn, a5, ho, hp, hq, do, hr, hs, a6, a7, a8, ht, ci, cj int32
	var dp, hu, dq, dr, hv, ds, dt, ck, cl, cm, hw, hx, du, cn, co, cp int32
	var hy, hz, hA, dv, d, V, hB, a9, hC, ba, hD, dw, bb, hE, cq, W int32
	var dx, dy, dz, dA, cr, dB, dC, dD, cs, dE, dF, hF, ao, dG, u, ap int32
	var dH, hG, ct, hH, hI, dI, bc, bd, dJ, dK, dL, dM, dN, dO, dP, be int32
	var bf, cu, cv, cw, hJ, hK, hL, hM, hN, hO, bg, hP, hQ, hR, D, cx int32
	var bh, hS, hT, hU, hV, hW, hX, hY, hZ, h0, dQ, h1, h2, aq, h3, dR int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, bi, id, ie, ig, ih, ar, X int32
	var as, Y, Z, ii, dS, dT, dU, dV, dW, v, dX, aa, dY, dZ, at, d0 int32
	var ij, d1, d2, ik, au, av, bj, il, d3, im, in, io, ip, iq, ir, bk int32
	var is, it, iu, E, cy, bl, iv, iw, ix, iy, iz, iA, iB, iC, iD, d4 int32
	var iE, iF, aw, iG, d5, iH, iI, iJ, iK, iL, iM, iN, iO, iP, bm, iQ int32
	var iR, iS, iT, iU, iV, d6, d7, iW, d8, d9, ea, eb, iX, iY, ec, cz int32
	var cA, cB, iZ, i0, i1, ed, e, ee, i2, bn, i3, bo, i4, ef, bp, i5 int32
	var cC, ab, eg, eh, ei, ej, cD, ek, el, em, cE, en, eo, i6, ax, ep int32
	var y, bq, i7, i8, i9, eq, br, er, es, et, eu, ev, ew, bs, bt, cF int32
	var ja, jb, jc, jd, je, jf, bu, jg, jh, ji, F, cG, bv, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, ex, js, jt, ay, ju, ey, jv, jw, jx, jy int32
	var jz, jA, jB, jC, jD, bw, jE, jF, jG, jH, G, r, s, jI, ez, cH int32
	var cI, A, jJ, jK, eA, eB, jL, az, bx, by, jM, eC, jN, jO, jP, jQ int32
	var jR, jS, bz, jT, jU, jV, H, cJ, bA, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, eD, j5, j6, aA, j7, eE, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, bB, kh, ki, kj, kk, kl, km, kn, eF, ko, eG, eH, kp, eI, eJ int32
	var kq, aB, aC, bC, kr, eK, ks, kt, ku, kv, kw, kx, bD, ky, kz, kA int32
	var I, cK, bE, kB, kC, kD, kE, kF, kG, kH, kI, kJ, eL, kK, kL, aD int32
	var kM, eM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, bF, kW, kX, kY, kZ int32
	var k0, k1, k2, eN, eO, eP, eQ, eR, eS, k3, eT, eU, k4, aE, ac, ad int32
	var k5, eV, k6, k7, k8, k9, la, lb, bG, lc, ld, le, J, cL, bH, lf int32
	var lg, lh, li, lj, lk, ll, lm, ln, eW, lo, lp, aF, lq, eX, lr, ls int32
	var lt, lu, lv, lw, lx, ly, lz, bI, lA, lB, lC, lD, lE, lF, lG, eY int32
	var lH, bJ, bK, bL, ae, z, af, ag, lI, bM, cM, lJ, eZ, lK, e0, lL int32
	var cN, cO, cP, lM, lN, lO, lP, lQ, lR, bN, lS, lT, lU, K, cQ, bO int32
	var lV, lW, lX, lY, lZ, l6, l7, l8, l9, e1, ma, mb, aG, mc, e2, md int32
	var me, mf, mg, mh, mi, mj, mk, ml, bP, mm, mn, mo, mp, mq, bQ, bR int32
	var bS, aH, L, N, O, mr, e3, e4, ms, aI, bT, bU, mt, e5, mu, mv int32
	var mw, mx, my, mz, bV, mA, mB, mC, P, cR, bW, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, mL, e6, mM, mN, aJ, mO, e7, mP, mQ, mR, mS, mT, mU int32
	var mV, mW, mX, bX, mY, mZ, m0, m1, m2, m3, m4, e8, m5, e9, fa, m6 int32
	var m7, fb, fc, fd, fe, aK, ff, m8, fg, fh, m9, aL, bY, bZ, na, fi int32
	var nb, nc, nd, ne, nf, ng, b0, nh, ni, nj, Q, cS, b1, nk, nl, nm int32
	var nn, no, np, nq, nr, ns, fj, nt, nu, aM, nv, fk, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, b2, nF, nG, nH, nI, nJ, nK, nL, fl, nM, fm int32
	var fn, nN, fo, fp, nO, aN, aO, aP, nP, fq, nQ, nR, nS, nT, nU, nV int32
	var b3, nW, nX, nY, R, cT, b4, nZ, n0, n1, n2, n3, n4, n5, n6, n7 int32
	var fr, n8, n9, aQ, oa, fs, ob, oc, od, oe, of, og, oh, oi, oj, b5 int32
	var ok, ol, om, on, oo, op, oq, ft, or, fu, b6, os, cU, fv, ot, ou int32
	var fw, fx, ov, cV, cW, fy, fz, ow, ox, oy, oz, oA, oB, b7, oC, oD int32
	var oE, S, cX, b8, oF, oG, oH, oI, oJ, oK, oL, oM, oN, fA, oO, oP int32
	var aR, oQ, fB, oR, oS, oT, oU, oV, oW, oX, oY, oZ, b9, o0, o1, o2 int32
	var o3, o4, o5, o6, o7, i, j, k, l, n, o, p, q, o8, o9, pa int32
	var pb, pc, pd, w, pe, pf, pg int32
	var ph, fC, cY, pi, fD, cZ, pj, fE, c0, pk, fF, c1, pl, fG, c2, pm int64
	var fH, c3, pn, fI, c4, po, fJ, c5, pp, fK, c6, pq, fL, c7, pr, fM int64
	var c8, ps, fN, c9, pt, fO, da int64
	ah = 0
	fP = m.G1
	if fP == 2 {
		goto D
	}
	b = l0
	g = l1
	h = l2
	x = l3
	ca = l4
	T = l5
	cb = ah
	U = ah
	cc = ah
	ai = ah
E:
	f4 = m.G1
	if f4 == 2 {
		goto F
	}
	f = ah
G:
	gb = m.G1
	if gb != 0 {
		goto H
	}
	aS = base.B2i32(ca == 0)
I:
	gc = m.G1
	if gc == 0 {
		goto J
	}
	aj = aS
	ak = cb
	al = cc
K:
	ge = m.G1
	if al != 0 {
		goto L
	}
	dd = 1
M:
	if dd != 0 {
		goto N
	}
O:
	gP = m.G1
	if gP == 0 {
		goto P
	}
	di = aj
	dj = ak
Q:
	cf = di
	aW = dj
	aX = al
k:
	gS = m.G1
	if gS != 0 {
		goto R
	}
	aY = base.B2i32(uint32(h) < 2)
S:
	gT = m.G1
	if gT == 0 {
		goto T
	}
	a0 = aY
	a1 = aW
	a2 = aX
U:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
W:
	hs = m.G1
	if hs == 0 {
		ck = a0
		cl = a1
		cm = a2
		goto l
	}
	a6 = a0
	a7 = a1
	a8 = a2
X:
	ht = m.G1
	if ht == 0 {
		goto Y
	}
	ci = a6
	cj = a7
	dp = a8
Z:
	hu = m.G1
	if hu == 0 {
		goto aa
	}
	ds = ci
	dt = cj
ab:
	ck = ds
	cl = dt
	cm = dp
l:
	hw = m.G1
	if hw == 0 {
		goto ac
	}
	cn = ck
	co = cl
	cp = cm
ad:
	hy = m.G1
	if hy == 0 {
		goto ae
	}
	be = cn
	bf = co
	cu = U
	cv = cp
	cw = ai
af:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 2) != 0 {
		goto ag
	}
ah:
	ar = be
	X = bf
	as = cu
	Y = cv
	Z = cw
c:
	ii = m.G1
	if ii == 0 {
		goto ai
	}
	dV = x
	dW = ar
	v = as
	dX = Y
aj:
	aa = dV
	dY = dW
	dZ = X
	at = dX
	d0 = Z
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ij = m.G1
	if ij == 0 {
		goto al
	}
	au = dY
	av = dZ
	bj = d0
am:
	il = m.G1
	if bj != 0 {
		goto an
	}
	d3 = 1
ao:
	if d3 != 0 {
		goto ap
	}
aq:
	iV = m.G1
	if iV == 0 {
		goto ar
	}
	d8 = au
	d9 = av
as:
	ea = d8
	eb = d9
at:
	iX = m.G1
	if iX == 0 {
		goto au
	}
	cz = ea
	cA = eb
	cB = bj
av:
	iZ = m.G1
	if iZ == 0 {
		goto aw
	}
	bs = cz
	bt = cA
	cF = cB
ax:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(f == 4) != 0 {
		goto ay
	}
az:
	G = bs
	r = bt
	s = cF
d:
	jI = m.G1
	if jI == 0 {
		goto aA
	}
	cI = aa
	A = at
aB:
	jJ = m.G1
	if jJ == 0 {
		goto aC
	}
	az = g
	bx = cI
	by = G
aD:
	jM = m.G1
	if az != 0 {
		goto aE
	}
	eC = 1
aF:
	if eC != 0 {
		goto aG
	}
aH:
	km = m.G1
	if km == 0 {
		goto aI
	}
	eG = az
aJ:
	eH = eG
aK:
	kp = m.G1
	if kp == 0 {
		goto aL
	}
	aB = eH
	aC = bx
	bC = by
aM:
	kr = m.G1
	if aB != 0 {
		goto aN
	}
	eK = 1
aO:
	if eK != 0 {
		goto aP
	}
aQ:
	k1 = m.G1
	if k1 == 0 {
		goto aR
	}
	eP = aB
	eQ = aC
aS:
	eR = eP
	eS = eQ
aT:
	k3 = m.G1
	if k3 == 0 {
		goto aU
	}
	aE = eR
	ac = eS
	ad = bC
aV:
	k5 = m.G1
	if aE != 0 {
		goto aW
	}
	eV = 1
aX:
	if eV != 0 {
		goto aY
	}
aZ:
	lF = m.G1
	if lF == 0 {
		goto a0
	}
	bJ = aE
	bK = ac
	bL = ad
	ae = r
	z = v
	af = A
	ag = s
i:
	lI = m.G1
	if lI == 0 {
		goto a1
	}
	cN = bJ
	cO = bK
	cP = bL
a2:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(f == 8) != 0 {
		goto a3
	}
a4:
	mq = m.G1
	if z&base.B2i32(mq == 0) != 0 {
		goto b
	}
	bQ = cN
	bR = cO
	bS = cP
	aH = ae
	L = z
	N = af
	O = ag
j:
	mr = m.G1
	if mr == 0 {
		goto a5
	}
	aI = bQ
	bT = bR
	bU = bS
a6:
	mt = m.G1
	if aI != 0 {
		goto a7
	}
	e5 = 1
a8:
	if e5 != 0 {
		goto a9
	}
ba:
	m3 = m.G1
	if m3 == 0 {
		goto bb
	}
	e9 = aI
bc:
	fa = e9
bd:
	m6 = m.G1
	if m6 == 0 {
		goto be
	}
	fb = fa
	fc = bU
bf:
	fd = fb
	fe = bT
	aK = fc
	ff = aH
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m8 = m.G1
	if m8 == 0 {
		goto bh
	}
	aL = fd
	bY = fe
	bZ = ff
bi:
	na = m.G1
	if aL != 0 {
		goto bj
	}
	fi = 1
bk:
	if fi != 0 {
		goto bl
	}
bm:
	nK = m.G1
	if nK == 0 {
		goto bn
	}
	fm = aL
bo:
	fn = fm
bp:
	nN = m.G1
	if nN == 0 {
		goto bq
	}
	aN = fn
	aO = bY
	aP = bZ
br:
	nP = m.G1
	if aN != 0 {
		goto bs
	}
	fq = 1
bt:
	if fq != 0 {
		goto bu
	}
bv:
	op = m.G1
	if op == 0 {
		goto bw
	}
	fu = aN
bx:
	b6 = fu
by:
	os = m.G1
	if os == 0 {
		goto bz
	}
	fv = aK
bA:
	ot = m.G1
	ou = m.G1
	if ou != 0 {
		goto bB
	}
	if uint32(h) < 2 {
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fx = fw + 1
	ov = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cV = fx
	cW = fw
	fy = base.B2i32(uint32(fx) < uint32(ov))
bC:
	if fy != 0 {
		goto bD
	}
	fz = 1
bE:
	if fz != 0 {
		goto bF
	}
bG:
	o5 = m.G1
	if o5 == 0 {
		goto bH
	}
b:
	m.StepsLeft = c
	return
D:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 40
	fT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(t)))
	fV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	f2 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	b = fU
	g = fV
	h = fW
	x = fX
	ca = fY
	T = fZ
	cb = f0
	U = f3
	cc = f1
	ai = f2
	goto E
a:
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = q
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 4
	pd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = n
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + 40
	m.StepsLeft = c
	return
F:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	f = ga
	goto G
H:
	aS = ca
	goto I
J:
	if aS != 0 {
		cf = aS
		aW = cb
		aX = cc
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dc = db + 5
	gd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = db
	ak = dc
	al = base.B2i32(uint32(dc) < uint32(gd))
	goto K
L:
	dd = ge
	goto M
N:
	gf = m.G1
	de = 0
	if base.B2i32(gf == de)|base.B2i32(f == de) != 0 {
		goto bI
	}
bJ:
	gO = m.G1
	if gO == 0 {
		cf = aj
		aW = ak
		aX = al
		goto k
	}
	goto O
bI:
	gg = m.G1
	if gg == 2 {
		goto bK
	}
	B = b
	cd = 16984949
	aU = 5
	fC = 0
bL:
	gp = m.G1
	if gp != 0 {
		goto bM
	}
	cY = base.I64_extend_i32_s(aU)
bN:
	gq = m.G1
	gr = m.G1
	if gr == 2 {
		goto bO
	}
	df = 0
bP:
	if base.B2i32(gq == 0)|base.B2i32(df == 0) != 0 {
		goto bQ
	}
	am = aU
bR:
	gA = m.G1
	dg = 0
	if base.B2i32(gA == dg)&base.B2i32(dg < am) != 0 {
		goto bS
	}
m:
	gN = m.G1
	if gN == 1 {
		i = g
		j = x
		k = aj
		l = ak
		n = U
		o = al
		p = ai
		q = 0
		goto a
	}
	goto bJ
bK:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 20
	gk = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	gm = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ph = *(*int64)(unsafe.Add(a, uint32(aT)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	B = gl
	cd = gn
	aU = gm
	fC = ph
	goto bL
bT:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(aV)+12)) = cY
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 20
	goto m
bM:
	cY = fC
	goto bN
bO:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	df = gx
	goto bP
bQ:
	m.StepsLeft = c - 1
	gy = Fn1597(m, B, cY)
	a = m.M
	c = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		goto bT
	}
	am = gy
	goto bR
bS:
	if am != 0 {
		goto bU
	}
bV:
	gD = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = am + gD
	goto m
bU:
	gB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, gB+gC, cd, am)
	goto bV
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = gQ + aj
	gR = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint8)(unsafe.Add(a, uint32(ce)+4)) = uint8(gR)
	dh = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(ce))) = dh
	di = ce
	dj = dh
	goto Q
R:
	aY = cf
	goto S
T:
	if aY != 0 {
		a6 = aY
		a7 = aW
		a8 = aX
		goto X
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aZ = cg + 1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dl = base.B2i32(uint32(aZ) < uint32(dk))
	if uint32(aZ) < uint32(dk) {
		ci = cg
		cj = aZ
		dp = dl
		goto Z
	}
	a0 = cg
	a1 = aZ
	a2 = dl
	goto U
V:
	gV = m.G1
	if gV == 2 {
		goto bW
	}
	C = b
	ch = 16973448
	a4 = 1
	fD = 0
bX:
	g3 = m.G1
	if g3 != 0 {
		goto bY
	}
	cZ = base.I64_extend_i32_s(a4)
bZ:
	g4 = m.G1
	g5 = m.G1
	if g5 == 2 {
		goto b0
	}
	dm = 0
b1:
	if base.B2i32(g4 == 0)|base.B2i32(dm == 0) != 0 {
		goto b2
	}
	an = a4
b3:
	he = m.G1
	dn = 0
	if base.B2i32(he == dn)&base.B2i32(dn < an) != 0 {
		goto b4
	}
n:
	do = 1
	hr = m.G1
	if hr == do {
		i = g
		j = x
		k = a0
		l = a1
		n = U
		o = a2
		p = ai
		q = do
		goto a
	}
	goto W
bW:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 20
	gZ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	pi = *(*int64)(unsafe.Add(a, uint32(a3)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	C = g0
	ch = g2
	a4 = g1
	fD = pi
	goto bX
b5:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(a5)+12)) = cZ
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 20
	goto n
bY:
	cZ = fD
	goto bZ
b0:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	dm = hb
	goto b1
b2:
	m.StepsLeft = c - 1
	hc = Fn1597(m, C, cZ)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto b5
	}
	an = hc
	goto b3
b4:
	if an != 0 {
		goto b6
	}
b7:
	hh = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = an + hh
	goto n
b6:
	hf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	base.MemoryCopy(m, hf+hg, ch, an)
	goto b7
Y:
	if h != 0 {
		ck = a6
		cl = a7
		cm = a8
		goto l
	}
	bJ = g
	bK = x
	bL = a6
	ae = a7
	z = 1
	af = a8
	ag = ai
	goto i
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cj
	dq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dr = dq + ci
	hv = 40
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(hv)
	ds = dr
	dt = dq
	goto ab
ac:
	hx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(hx+x<<1))))
	cn = 16938119
	co = du
	cp = du - 65534
	goto ad
ae:
	switch cp {
	case 0:
		d = cn
		goto o
	case 1:
		goto b8
	default:
	}
	hz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hA+base.I32_extend16_s(co)*12)))
	if dv == 0 {
		goto b9
	}
	d = dv
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d&3 == 0 {
		W = d
		goto e
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hB == 0 {
		goto ca
	}
	a9 = d + 1
	if a9&3 == 0 {
		W = a9
		goto e
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if hC == 0 {
		ao = a9
		goto f
	}
	ba = d + 2
	if ba&3 == 0 {
		W = ba
		goto e
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if hD == 0 {
		ao = ba
		goto f
	}
	dw = 3
	bb = d + dw
	if bb&dw == 0 {
		W = bb
		goto e
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if hE == 0 {
		ao = bb
		goto f
	}
	cq = d + 4
	if cq&3 != 0 {
		ao = cq
		goto f
	}
	W = cq
e:
	dx = W - 5
	dy = W - 4
cb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dz = 4
	dA = dx + dz
	cr = dy + dz
	dB = *(*int32)(unsafe.Add(a, uint32(cr)))
	dC = -2139062144
	if (16843008-dB|dB)&dC == dC {
		dx = dA
		dy = cr
		goto cb
	}
	dD = dA
	cs = cr
cc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dE = 1
	dF = dD + dE
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if hF != 0 {
		dD = dF
		cs = cs + dE
		goto cc
	}
	ao = dF
f:
	dG = ao - d
cd:
	u = dG & 1073741823
	ap = V + u
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hG = base.B2i32(uint32(dH) <= uint32(ap))
	if uint32(dH) <= uint32(ap) {
		dL = d
		dM = u
		dN = hG
		dO = ap
		dP = V
		goto p
	}
	ct = base.B2i32(u == 0)
	if u == 0 {
		ar = d
		X = u
		as = ct
		Y = ap
		Z = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	hH = base.B2i32(u == 0)
	if u == 0 {
		ar = d
		X = u
		as = ct
		Y = hH
		Z = V
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dI = V + hI
	base.MemoryCopy(m, dI, d, u)
	ar = d
	X = u
	as = ct
	Y = dI
	Z = V
	goto c
p:
	be = dL
	bf = dM
	cu = dN
	cv = dO
	cw = dP
	goto af
b9:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dK = base.B2i32(uint32(dJ) < uint32(bd))
	if uint32(dJ) < uint32(bd) {
		ar = bc
		X = bc
		as = U
		Y = dK
		Z = bd
		goto c
	}
	dL = bc
	dM = bc
	dN = U
	dO = dK
	dP = bd
	goto p
b8:
	d = 16893109
	goto o
ca:
	dG = 0
	goto cd
ag:
	hK = m.G1
	if hK == 2 {
		goto ce
	}
	D = b
	cx = be
	bh = bf
	fE = 0
cf:
	hS = m.G1
	if hS != 0 {
		goto cg
	}
	c0 = base.I64_extend_i32_s(bh)
ch:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto ci
	}
	dQ = 0
cj:
	if base.B2i32(hT == 0)|base.B2i32(dQ == 0) != 0 {
		goto ck
	}
	aq = bh
cl:
	h3 = m.G1
	dR = 0
	if base.B2i32(h3 == dR)&base.B2i32(dR < aq) != 0 {
		goto cm
	}
q:
	ih = m.G1
	if ih == 1 {
		i = g
		j = x
		k = be
		l = bf
		n = cu
		o = cv
		p = cw
		q = 2
		goto a
	}
	goto ah
ce:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 20
	hO = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(bg)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	pj = *(*int64)(unsafe.Add(a, uint32(bg)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	D = hP
	cx = hR
	bh = hQ
	fE = pj
	goto cf
cn:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = D
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(bi)+12)) = c0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 20
	goto q
cg:
	c0 = fE
	goto ch
ci:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dQ = h0
	goto cj
ck:
	m.StepsLeft = c - 1
	h1 = Fn1597(m, D, c0)
	a = m.M
	c = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cn
	}
	aq = h1
	goto cl
cm:
	if aq != 0 {
		goto co
	}
cp:
	h6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aq + h6
	goto q
co:
	h4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	base.MemoryCopy(m, h4+h5, cx, aq)
	goto cp
ai:
	dS = 0
	dT = base.B2i32(h == 1)
	if h == 1 {
		bJ = g
		bK = x
		bL = dT
		ae = X
		z = dS
		af = Y
		ag = Z
		goto i
	}
	dU = 1
	dV = x<<(uint(dU)%32) + 2
	dW = dT
	v = dS
	dX = h - dU
	goto aj
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d2 = d1 + 1
	ik = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = d1
	av = d2
	bj = base.B2i32(uint32(d2) < uint32(ik))
	goto am
an:
	d3 = il
	goto ao
ap:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(f == 3) != 0 {
		goto cq
	}
cr:
	iU = m.G1
	if iU == 0 {
		ea = au
		eb = av
		goto at
	}
	goto aq
cq:
	in = m.G1
	if in == 2 {
		goto cs
	}
	E = b
	cy = 16955375
	bl = 1
	fF = 0
ct:
	iv = m.G1
	if iv != 0 {
		goto cu
	}
	c1 = base.I64_extend_i32_s(bl)
cv:
	iw = m.G1
	ix = m.G1
	if ix == 2 {
		goto cw
	}
	d4 = 0
cx:
	if base.B2i32(iw == 0)|base.B2i32(d4 == 0) != 0 {
		goto cy
	}
	aw = bl
cz:
	iG = m.G1
	d5 = 0
	if base.B2i32(iG == d5)&base.B2i32(d5 < aw) != 0 {
		goto cA
	}
r:
	iT = m.G1
	if iT == 1 {
		i = g
		j = aa
		k = au
		l = av
		n = v
		o = at
		p = bj
		q = 3
		goto a
	}
	goto cr
cs:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 20
	ir = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(bk)))
	it = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	pk = *(*int64)(unsafe.Add(a, uint32(bk)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	E = is
	cy = iu
	bl = it
	fF = pk
	goto ct
cB:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = E
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(bm)+12)) = c1
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 20
	goto r
cu:
	c1 = fF
	goto cv
cw:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	d4 = iD
	goto cx
cy:
	m.StepsLeft = c - 1
	iE = Fn1597(m, E, c1)
	a = m.M
	c = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto cB
	}
	aw = iE
	goto cz
cA:
	if aw != 0 {
		goto cC
	}
cD:
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aw + iJ
	goto r
cC:
	iH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	base.MemoryCopy(m, iH+iI, cy, aw)
	goto cD
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d7 = d6 + au
	iW = 44
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(iW)
	d8 = d7
	d9 = d6
	goto as
au:
	iY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(iY+aa))))
	cz = 16938119
	cA = ec
	cB = ec - 65534
	goto av
aw:
	switch cB {
	case 0:
		e = cz
		goto s
	case 1:
		goto cE
	default:
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(i1+base.I32_extend16_s(cA)*12)))
	if ed == 0 {
		goto cF
	}
	e = ed
s:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e&3 == 0 {
		ab = e
		goto g
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i2 == 0 {
		goto cG
	}
	bn = e + 1
	if bn&3 == 0 {
		ab = bn
		goto g
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if i3 == 0 {
		ax = bn
		goto h
	}
	bo = e + 2
	if bo&3 == 0 {
		ab = bo
		goto g
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if i4 == 0 {
		ax = bo
		goto h
	}
	ef = 3
	bp = e + ef
	if bp&ef == 0 {
		ab = bp
		goto g
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if i5 == 0 {
		ax = bp
		goto h
	}
	cC = e + 4
	if cC&3 != 0 {
		ax = cC
		goto h
	}
	ab = cC
g:
	eg = ab - 5
	eh = ab - 4
cH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ei = 4
	ej = eg + ei
	cD = eh + ei
	ek = *(*int32)(unsafe.Add(a, uint32(cD)))
	el = -2139062144
	if (16843008-ek|ek)&el == el {
		eg = ej
		eh = cD
		goto cH
	}
	em = ej
	cE = cD
cI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	en = 1
	eo = em + en
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if i6 != 0 {
		em = eo
		cE = cE + en
		goto cI
	}
	ax = eo
h:
	ep = ax - e
cJ:
	y = ep & 1073741823
	bq = ee + y
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(i7) <= uint32(bq) {
		eu = e
		ev = y
		ew = bq
		goto t
	}
	if y == 0 {
		G = e
		r = y
		s = bq
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq
	i8 = base.B2i32(y == 0)
	if y == 0 {
		G = e
		r = y
		s = i8
		goto d
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = ee + i9
	base.MemoryCopy(m, eq, e, y)
	G = e
	r = y
	s = eq
	goto d
t:
	bs = eu
	bt = ev
	cF = ew
	goto ax
cF:
	br = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+16))
	es = *(*int32)(unsafe.Add(a, uint32(b)+8))
	et = base.B2i32(uint32(er) < uint32(es))
	if uint32(er) < uint32(es) {
		G = br
		r = br
		s = et
		goto d
	}
	eu = br
	ev = br
	ew = et
	goto t
cE:
	e = 16893109
	goto s
cG:
	ep = 0
	goto cJ
ay:
	jb = m.G1
	if jb == 2 {
		goto cK
	}
	F = b
	cG = bs
	bv = bt
	fG = 0
cL:
	jj = m.G1
	if jj != 0 {
		goto cM
	}
	c2 = base.I64_extend_i32_s(bv)
cN:
	jk = m.G1
	jl = m.G1
	if jl == 2 {
		goto cO
	}
	ex = 0
cP:
	if base.B2i32(jk == 0)|base.B2i32(ex == 0) != 0 {
		goto cQ
	}
	ay = bv
cR:
	ju = m.G1
	ey = 0
	if base.B2i32(ju == ey)&base.B2i32(ey < ay) != 0 {
		goto cS
	}
u:
	jH = m.G1
	if jH == 1 {
		i = g
		j = aa
		k = bs
		l = bt
		n = v
		o = at
		p = cF
		q = 4
		goto a
	}
	goto az
cK:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 20
	jf = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(bu)))
	jh = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	pl = *(*int64)(unsafe.Add(a, uint32(bu)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	F = jg
	cG = ji
	bv = jh
	fG = pl
	goto cL
cT:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = 0
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = F
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(bw)+12)) = c2
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 20
	goto u
cM:
	c2 = fG
	goto cN
cO:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	ex = jr
	goto cP
cQ:
	m.StepsLeft = c - 1
	js = Fn1597(m, F, c2)
	a = m.M
	c = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		goto cT
	}
	ay = js
	goto cR
cS:
	if ay != 0 {
		goto cU
	}
cV:
	jx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ay + jx
	goto u
cU:
	jv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(F)+16))
	base.MemoryCopy(m, jv+jw, cG, ay)
	goto cV
aA:
	ez = aa + 2
	cH = at - 1
	if cH != 0 {
		aa = ez
		dY = G
		dZ = r
		at = cH
		d0 = s
		goto ak
	}
	cI = ez
	A = cH
	goto aB
aC:
	jK = base.B2i32(uint32(h) < 2)
	if uint32(h) < 2 {
		bJ = jK
		bK = cI
		bL = G
		ae = r
		z = v
		af = A
		ag = s
		goto i
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eB = eA + 1
	jL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = base.B2i32(uint32(eB) < uint32(jL))
	bx = eB
	by = eA
	goto aD
aE:
	eC = jM
	goto aF
aG:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(f == 5) != 0 {
		goto cW
	}
cX:
	kl = m.G1
	if kl == 0 {
		eH = az
		goto aK
	}
	goto aH
cW:
	jO = m.G1
	if jO == 2 {
		goto cY
	}
	H = b
	cJ = 16973376
	bA = 1
	fH = 0
cZ:
	jW = m.G1
	if jW != 0 {
		goto c0
	}
	c3 = base.I64_extend_i32_s(bA)
c1:
	jX = m.G1
	jY = m.G1
	if jY == 2 {
		goto c2
	}
	eD = 0
c3:
	if base.B2i32(jX == 0)|base.B2i32(eD == 0) != 0 {
		goto c4
	}
	aA = bA
c5:
	j7 = m.G1
	eE = 0
	if base.B2i32(j7 == eE)&base.B2i32(eE < aA) != 0 {
		goto c6
	}
v:
	kk = m.G1
	if kk == 1 {
		i = az
		j = bx
		k = by
		l = r
		n = v
		o = A
		p = s
		q = 5
		goto a
	}
	goto cX
cY:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 20
	jS = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(bz)))
	jU = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	pm = *(*int64)(unsafe.Add(a, uint32(bz)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	H = jT
	cJ = jV
	bA = jU
	fH = pm
	goto cZ
c7:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = 0
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = H
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(bB)+12)) = c3
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 20
	goto v
c0:
	c3 = fH
	goto c1
c2:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	eD = j4
	goto c3
c4:
	m.StepsLeft = c - 1
	j5 = Fn1597(m, H, c3)
	a = m.M
	c = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto c7
	}
	aA = j5
	goto c5
c6:
	if aA != 0 {
		goto c8
	}
c9:
	ka = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aA + ka
	goto v
c8:
	j8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	base.MemoryCopy(m, j8+j9, cJ, aA)
	goto c9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eF = by + kn
	ko = 41
	*(*uint8)(unsafe.Add(a, uint32(eF))) = uint8(ko)
	eG = eF
	goto aJ
aL:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eJ = eI + 1
	kq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = base.B2i32(uint32(eJ) < uint32(kq))
	aC = eJ
	bC = eI
	goto aM
aN:
	eK = kr
	goto aO
aP:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(f == 6) != 0 {
		goto da
	}
db:
	k0 = m.G1
	if k0 == 0 {
		eR = aB
		eS = aC
		goto aT
	}
	goto aQ
da:
	kt = m.G1
	if kt == 2 {
		goto dc
	}
	I = b
	cK = T
	bE = 1
	fI = 0
dd:
	kB = m.G1
	if kB != 0 {
		goto de
	}
	c4 = base.I64_extend_i32_s(bE)
df:
	kC = m.G1
	kD = m.G1
	if kD == 2 {
		goto dg
	}
	eL = 0
dh:
	if base.B2i32(kC == 0)|base.B2i32(eL == 0) != 0 {
		goto di
	}
	aD = bE
dj:
	kM = m.G1
	eM = 0
	if base.B2i32(kM == eM)&base.B2i32(eM < aD) != 0 {
		goto dk
	}
w:
	kZ = m.G1
	if kZ == 1 {
		i = aB
		j = aC
		k = bC
		l = r
		n = v
		o = A
		p = s
		q = 6
		goto a
	}
	goto db
dc:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 20
	kx = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(bD)))
	kz = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	pn = *(*int64)(unsafe.Add(a, uint32(bD)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	I = ky
	cK = kA
	bE = kz
	fI = pn
	goto dd
dl:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = I
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(bF)+12)) = c4
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 20
	goto w
de:
	c4 = fI
	goto df
dg:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	eL = kJ
	goto dh
di:
	m.StepsLeft = c - 1
	kK = Fn1597(m, I, c4)
	a = m.M
	c = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dl
	}
	aD = kK
	goto dj
dk:
	if aD != 0 {
		goto dm
	}
dn:
	kP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aD + kP
	goto w
dm:
	kN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, kN+kO, cK, aD)
	goto dn
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eN = bC + k2
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(eN))) = uint8(eO)
	eP = eN
	eQ = eO
	goto aS
aU:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eU = eT + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = base.B2i32(uint32(eU) < uint32(k4))
	ac = eU
	ad = eT
	goto aV
aW:
	eV = k5
	goto aX
aY:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(f == 7) != 0 {
		goto do
	}
dp:
	lE = m.G1
	if lE == 0 {
		bQ = aE
		bR = ac
		bS = ad
		aH = r
		L = v
		N = A
		O = s
		goto j
	}
	goto aZ
do:
	k7 = m.G1
	if k7 == 2 {
		goto dq
	}
	J = b
	cL = 16973448
	bH = 1
	fJ = 0
dr:
	lf = m.G1
	if lf != 0 {
		goto ds
	}
	c5 = base.I64_extend_i32_s(bH)
dt:
	lg = m.G1
	lh = m.G1
	if lh == 2 {
		goto du
	}
	eW = 0
dv:
	if base.B2i32(lg == 0)|base.B2i32(eW == 0) != 0 {
		goto dw
	}
	aF = bH
dx:
	lq = m.G1
	eX = 0
	if base.B2i32(lq == eX)&base.B2i32(eX < aF) != 0 {
		goto dy
	}
x:
	lD = m.G1
	if lD == 1 {
		i = aE
		j = ac
		k = ad
		l = r
		n = v
		o = A
		p = s
		q = 7
		goto a
	}
	goto dp
dq:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 20
	lb = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(bG)))
	ld = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	po = *(*int64)(unsafe.Add(a, uint32(bG)+12))
	le = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	J = lc
	cL = le
	bH = ld
	fJ = po
	goto dr
dz:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = J
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(bI)+12)) = c5
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 20
	goto x
ds:
	c5 = fJ
	goto dt
du:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	eW = ln
	goto dv
dw:
	m.StepsLeft = c - 1
	lo = Fn1597(m, J, c5)
	a = m.M
	c = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto dz
	}
	aF = lo
	goto dx
dy:
	if aF != 0 {
		goto dA
	}
dB:
	lt = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aF + lt
	goto x
dA:
	lr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(J)+16))
	base.MemoryCopy(m, lr+ls, cL, aF)
	goto dB
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	lG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eY = ad + lG
	lH = 40
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(lH)
	bQ = eY
	bR = ac
	bS = ad
	aH = r
	L = v
	N = A
	O = s
	goto j
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cM = bM + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eZ = base.B2i32(uint32(lJ) <= uint32(cM))
	if eZ != 0 {
		cN = eZ
		cO = cM
		cP = bM
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	lK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(bM+lK))) = uint8(e0)
	lL = base.B2i32(z == 0)
	if z == 0 {
		bQ = lL
		bR = e0
		bS = bM
		aH = ae
		L = z
		N = af
		O = ag
		goto j
	}
	goto b
a3:
	lN = m.G1
	if lN == 2 {
		goto dC
	}
	K = b
	cQ = T
	bO = 1
	fK = 0
dD:
	lV = m.G1
	if lV != 0 {
		goto dE
	}
	c6 = base.I64_extend_i32_s(bO)
dF:
	lW = m.G1
	lX = m.G1
	if lX == 2 {
		goto dG
	}
	e1 = 0
dH:
	if base.B2i32(lW == 0)|base.B2i32(e1 == 0) != 0 {
		goto dI
	}
	aG = bO
dJ:
	mc = m.G1
	e2 = 0
	if base.B2i32(mc == e2)&base.B2i32(e2 < aG) != 0 {
		goto dK
	}
y:
	mp = m.G1
	if mp == 1 {
		i = cN
		j = cO
		k = cP
		l = ae
		n = z
		o = af
		p = ag
		q = 8
		goto a
	}
	goto a4
dC:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 20
	lR = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bN)))
	lT = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	pp = *(*int64)(unsafe.Add(a, uint32(bN)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	K = lS
	cQ = lU
	bO = lT
	fK = pp
	goto dD
dL:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = 0
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = K
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(bP)+12)) = c6
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 20
	goto y
dE:
	c6 = fK
	goto dF
dG:
	lY = m.G2
	lZ = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	e1 = l9
	goto dH
dI:
	m.StepsLeft = c - 1
	ma = Fn1597(m, K, c6)
	a = m.M
	c = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		goto dL
	}
	aG = ma
	goto dJ
dK:
	if aG != 0 {
		goto dM
	}
dN:
	mf = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aG + mf
	goto y
dM:
	md = *(*int32)(unsafe.Add(a, uint32(K)+4))
	me = *(*int32)(unsafe.Add(a, uint32(K)+16))
	base.MemoryCopy(m, md+me, cQ, aG)
	goto dN
a5:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e4 = e3 + 1
	ms = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = base.B2i32(uint32(e4) < uint32(ms))
	bT = e4
	bU = e3
	goto a6
a7:
	e5 = mt
	goto a8
a9:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(f == 9) != 0 {
		goto dO
	}
dP:
	m2 = m.G1
	if m2 == 0 {
		fa = aI
		goto bd
	}
	goto ba
dO:
	mv = m.G1
	if mv == 2 {
		goto dQ
	}
	P = b
	cR = 16937945
	bW = 1
	fL = 0
dR:
	mD = m.G1
	if mD != 0 {
		goto dS
	}
	c7 = base.I64_extend_i32_s(bW)
dT:
	mE = m.G1
	mF = m.G1
	if mF == 2 {
		goto dU
	}
	e6 = 0
dV:
	if base.B2i32(mE == 0)|base.B2i32(e6 == 0) != 0 {
		goto dW
	}
	aJ = bW
dX:
	mO = m.G1
	e7 = 0
	if base.B2i32(mO == e7)&base.B2i32(e7 < aJ) != 0 {
		goto dY
	}
z:
	m1 = m.G1
	if m1 == 1 {
		i = aI
		j = bT
		k = bU
		l = aH
		n = L
		o = N
		p = O
		q = 9
		goto a
	}
	goto dP
dQ:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 20
	mz = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(mz)))
	mA = *(*int32)(unsafe.Add(a, uint32(bV)))
	mB = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	pq = *(*int64)(unsafe.Add(a, uint32(bV)+12))
	mC = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	P = mA
	cR = mC
	bW = mB
	fL = pq
	goto dR
dZ:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = 0
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = P
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(bX)+12)) = c7
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 20
	goto z
dS:
	c7 = fL
	goto dT
dU:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 4
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	e6 = mL
	goto dV
dW:
	m.StepsLeft = c - 1
	mM = Fn1597(m, P, c7)
	a = m.M
	c = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		goto dZ
	}
	aJ = mM
	goto dX
dY:
	if aJ != 0 {
		goto d0
	}
d1:
	mR = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aJ + mR
	goto z
d0:
	mP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	base.MemoryCopy(m, mP+mQ, cR, aJ)
	goto d1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e8 = bU + m4
	m5 = 63
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(m5)
	e9 = e8
	goto bc
be:
	m7 = base.B2i32(h == 1)
	if h == 1 {
		goto b
	}
	fb = m7
	fc = h - 1
	goto bf
bh:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fh = fg + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = base.B2i32(uint32(fh) < uint32(m9))
	bY = fg
	bZ = fh
	goto bi
bj:
	fi = na
	goto bk
bl:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(f == 10) != 0 {
		goto d2
	}
d3:
	nJ = m.G1
	if nJ == 0 {
		fn = aL
		goto bp
	}
	goto bm
d2:
	nc = m.G1
	if nc == 2 {
		goto d4
	}
	Q = b
	cS = 16955375
	b1 = 1
	fM = 0
d5:
	nk = m.G1
	if nk != 0 {
		goto d6
	}
	c8 = base.I64_extend_i32_s(b1)
d7:
	nl = m.G1
	nm = m.G1
	if nm == 2 {
		goto d8
	}
	fj = 0
d9:
	if base.B2i32(nl == 0)|base.B2i32(fj == 0) != 0 {
		goto ea
	}
	aM = b1
eb:
	nv = m.G1
	fk = 0
	if base.B2i32(nv == fk)&base.B2i32(fk < aM) != 0 {
		goto ec
	}
A:
	nI = m.G1
	if nI == 1 {
		i = aL
		j = bY
		k = aK
		l = bZ
		n = L
		o = N
		p = O
		q = 10
		goto a
	}
	goto d3
d4:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 20
	ng = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ng)))
	nh = *(*int32)(unsafe.Add(a, uint32(b0)))
	ni = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	pr = *(*int64)(unsafe.Add(a, uint32(b0)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	Q = nh
	cS = nj
	b1 = ni
	fM = pr
	goto d5
ed:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = 0
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = Q
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(b2)+12)) = c8
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 20
	goto A
d6:
	c8 = fM
	goto d7
d8:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	fj = ns
	goto d9
ea:
	m.StepsLeft = c - 1
	nt = Fn1597(m, Q, c8)
	a = m.M
	c = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		goto ed
	}
	aM = nt
	goto eb
ec:
	if aM != 0 {
		goto ee
	}
ef:
	ny = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aM + ny
	goto A
ee:
	nw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	base.MemoryCopy(m, nw+nx, cS, aM)
	goto ef
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	nL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fl = bY + nL
	nM = 44
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(nM)
	fm = fl
	goto bo
bq:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fp = fo + 1
	nO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = base.B2i32(uint32(fp) < uint32(nO))
	aO = fo
	aP = fp
	goto br
bs:
	fq = nP
	goto bt
bu:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(f == 11) != 0 {
		goto eg
	}
eh:
	oo = m.G1
	if oo == 0 {
		b6 = aN
		goto by
	}
	goto bv
eg:
	nR = m.G1
	if nR == 2 {
		goto ei
	}
	R = b
	cT = 16937945
	b4 = 1
	fN = 0
ej:
	nZ = m.G1
	if nZ != 0 {
		goto ek
	}
	c9 = base.I64_extend_i32_s(b4)
el:
	n0 = m.G1
	n1 = m.G1
	if n1 == 2 {
		goto em
	}
	fr = 0
en:
	if base.B2i32(n0 == 0)|base.B2i32(fr == 0) != 0 {
		goto eo
	}
	aQ = b4
ep:
	oa = m.G1
	fs = 0
	if base.B2i32(oa == fs)&base.B2i32(fs < aQ) != 0 {
		goto eq
	}
B:
	on = m.G1
	if on == 1 {
		i = aN
		j = aO
		k = aK
		l = aP
		n = L
		o = N
		p = O
		q = 11
		goto a
	}
	goto eh
ei:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 20
	nV = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(b3)))
	nX = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	ps = *(*int64)(unsafe.Add(a, uint32(b3)+12))
	nY = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	R = nW
	cT = nY
	b4 = nX
	fN = ps
	goto ej
er:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = 0
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = R
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(b5)+12)) = c9
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 20
	goto B
ek:
	c9 = fN
	goto el
em:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	fr = n7
	goto en
eo:
	m.StepsLeft = c - 1
	n8 = Fn1597(m, R, c9)
	a = m.M
	c = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		goto er
	}
	aQ = n8
	goto ep
eq:
	if aQ != 0 {
		goto es
	}
et:
	od = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aQ + od
	goto B
es:
	ob = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(R)+16))
	base.MemoryCopy(m, ob+oc, cT, aQ)
	goto et
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	oq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ft = aO + oq
	or = 63
	*(*uint8)(unsafe.Add(a, uint32(ft))) = uint8(or)
	fu = ft
	goto bx
bz:
	cU = aK - 1
	if cU != 0 {
		fd = b6
		fe = aO
		aK = cU
		ff = aP
		goto bg
	}
	fv = cU
	goto bA
bB:
	cV = aO
	cW = fv
	fy = b6
	goto bC
bD:
	fz = ot
	goto bE
bF:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(f == 12) != 0 {
		goto eu
	}
ev:
	o4 = m.G1
	if o4 == 0 {
		goto ew
	}
	goto bG
eu:
	ox = m.G1
	if ox == 2 {
		goto ex
	}
	S = b
	cX = 16973376
	b8 = 1
	fO = 0
ey:
	oF = m.G1
	if oF != 0 {
		goto ez
	}
	da = base.I64_extend_i32_s(b8)
eA:
	oG = m.G1
	oH = m.G1
	if oH == 2 {
		goto eB
	}
	fA = 0
eC:
	if base.B2i32(oG == 0)|base.B2i32(fA == 0) != 0 {
		goto eD
	}
	aR = b8
eE:
	oQ = m.G1
	fB = 0
	if base.B2i32(oQ == fB)&base.B2i32(fB < aR) != 0 {
		goto eF
	}
C:
	o3 = m.G1
	if o3 == 1 {
		i = b6
		j = cV
		k = cW
		l = aP
		n = L
		o = N
		p = O
		q = 12
		goto a
	}
	goto ev
ex:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 20
	oB = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(b7)))
	oD = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	pt = *(*int64)(unsafe.Add(a, uint32(b7)+12))
	oE = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	S = oC
	cX = oE
	b8 = oD
	fO = pt
	goto ey
eG:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = S
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(b9)+12)) = da
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 20
	goto C
ez:
	da = fO
	goto eA
eB:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	fA = oN
	goto eC
eD:
	m.StepsLeft = c - 1
	oO = Fn1597(m, S, da)
	a = m.M
	c = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		goto eG
	}
	aR = oO
	goto eE
eF:
	if aR != 0 {
		goto eH
	}
eI:
	oT = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aR + oT
	goto C
eH:
	oR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(S)+16))
	base.MemoryCopy(m, oR+oS, cX, aR)
	goto eI
ew:
	m.StepsLeft = c
	return
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o7 = 41
	*(*uint8)(unsafe.Add(a, uint32(cW+o6))) = uint8(o7)
	goto b
}
func Fn2513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, eT, eU, eV, eW, eX, h, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, c, aO int32
	var g, P, e, T, bm, aP, bK, aQ, c8, c9, bn, ck, da, cl, bo, bp int32
	var bq, db, br, bs, bt, fl, fm, fn, fo, fp, fq, fr, j, fs, dc, dd int32
	var ft, fu, cm, bu, R, aR, fv, de, fw, df, dg, cn, fx, dh, fy, fz int32
	var di, dj, d, fA, co, bL, bM, cp, fB, dk, fC, fD, aS, bv, bN, fE int32
	var dl, fF, dm, fG, dn, fH, cq, fI, bO, fJ, do, bw, dp, dq, bP, bQ int32
	var cr, f, fK, fL, bR, fM, cs, dr, ds, dt, du, ao, dv, dw, aT, aU int32
	var ap, dx, aq, ct, cu, cv, fN, dy, dz, fO, fP, cw, cx, cy, X, fQ int32
	var fR, fS, ar, fT, fU, fV, dA, dB, U, fW, bS, fX, bT, fY, dC, bU int32
	var fZ, cz, aV, dD, dE, dF, dG, cA, dH, dI, dJ, cB, dK, dL, f0, bx int32
	var dM, cC, dN, cD, as, at, bV, f1, f2, f3, J, f4, dO, f5, f6, cE int32
	var f7, f8, f9, aW, by, bz, aX, ga, gb, gc, bW, gd, ge, gf, cF, gg int32
	var bX, dP, dQ, dR, dS, ad, au, av, ae, O, Y, Z, aa, ab, K, L int32
	var gh, bA, gi, gj, gk, aw, gl, cG, gm, bY, gn, gp, gq, F, gr, dT int32
	var dU, dV, gs, dW, gt, dX, gu, cH, aY, gv, gw, gx, G, gy, dY, dZ int32
	var d0, gz, d1, d2, bZ, gA, gB, gC, cI, gD, af, d3, d4, d5, d6, gE int32
	var cJ, d7, d8, d9, ea, eb, cK, aZ, ax, cL, ay, cM, bB, gF, gG, ec int32
	var gH, cN, bC, gI, gJ, gK, az, gL, ed, gM, V, gN, b0, gO, b1, gP int32
	var ee, b2, gQ, cO, a0, ef, eg, eh, ei, cP, ej, ek, el, cQ, em, en int32
	var gR, bD, eo, cR, ep, cS, cT, W, aA, gS, gT, gU, H, gV, eq, er int32
	var es, gW, gX, b3, et, gY, eu, ev, cU, bE, bF, gZ, g0, g1, b4, g2 int32
	var g3, g4, cV, g5, b5, ew, ex, ey, ez, ag, ah, cW, b6, b7, Q, ai int32
	var aj, ak, al, g6, g7, b8, g8, g9, ha, I, hb, b9, hc, eA, hd, he int32
	var cX, hf, eB, eC, a1, hg, bG, eD, ca, cb, cc, hh, hi, hj, eE, cd int32
	var ce, hk, cf, hl, hm, cg, cY, hn, ho, a2, a3, a4, aB, a5, a6, a7 int32
	var a8, a9, ba, bb, hp, hq, hr, eF, cZ, aC, aD, bc, aE, aF, aG, S int32
	var aH, aI, aJ, aK, hs, ch, ht, hu, hv, bd, hw, hx, hy, eG, eH, hz int32
	var bH, hA, hB, am, hC, hD, hE, eI, hF, bI, be, eJ, eK, hG, hH, hI int32
	var c0, hJ, c1, hK, hL, bf, eL, eM, eN, ci, hM, eO, c2, hN, hO, cj int32
	var c3, c4, hP, hQ, eP, eQ, hR, hS, hT, eR, hU, hV, hW, eS, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, hX, hY, hZ, h0, h1, h2, i, h3, h4, h5 int32
	var h6, bJ, c5, aL, bg, ac, bh, bi, c6, aM, bj, an, bk, bl, aN, c7 int64
	var E int64
	N = 0
	eT = m.G1
	if eT == 2 {
		goto n
	}
	c = l0
	aO = l1
	g = l2
	P = l3
	e = l4
	T = l5
	bm = l6
	aP = l7
	bK = N
	aQ = N
	c8 = N
	c9 = N
	bn = N
	ck = N
	da = N
	cl = N
	bo = N
	bp = N
	bq = N
	db = N
	br = N
	bs = N
	bt = N
	bJ = 0
o:
	fl = m.G1
	if fl == 2 {
		goto p
	}
	j = N
q:
	fs = m.G1
	if fs == 0 {
		goto r
	}
	cm = c8
	bu = c9
	R = da
	aR = db
s:
	fv = m.G1
	if fv == 0 {
		goto t
	}
	cn = cm
u:
	fx = m.G1
	dh = 0
	if base.B2i32(fx == dh)|base.B2i32(j == dh) != 0 {
		goto v
	}
	di = bu
w:
	dj = cn
	d = di
x:
	fA = m.G1
	if fA == 0 {
		goto y
	}
	bL = dj
	bM = ck
	cp = cl
z:
	fB = m.G1
	if fB == 0 {
		goto A
	}
	aS = bK
	bv = bL
	bN = cp
B:
	fE = m.G1
	if bv != 0 {
		goto C
	}
	dl = 1
D:
	if dl != 0 {
		goto E
	}
	bO = bN
F:
	fJ = m.G1
	if fJ == 0 {
		goto G
	}
	dp = aQ
	dq = bv
H:
	bP = aS
	bQ = dp
	cr = dq
	f = bO
g:
	fK = m.G1
	if fK == 0 {
		goto I
	}
	bR = cr
J:
	fM = m.G1
	if fM == 0 {
		goto K
	}
	dr = bR
	ds = bn
	dt = bM
	du = bp
	ao = bt
L:
	dv = bP
	dw = bQ
	aT = dr
	aU = ds
	ap = dt
	dx = bo
	aq = du
	ct = bq
	cu = br
	cv = bs
	c5 = bJ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = m.G1
	if fN == 0 {
		goto N
	}
	cx = dv
	cy = dw
	X = dx
O:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(j == 2) != 0 {
		goto P
	}
	ar = ct
Q:
	fT = m.G1
	if fT == 0 {
		goto R
	}
	cD = cx
	as = cy
	at = cu
	bV = cv
	aL = c5
S:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
	J = cD
U:
	f4 = m.G1
	if f4 == 0 {
		goto V
	}
	aW = as
	by = aT
	bz = aU
	aX = bV
W:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
	bW = J
Y:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(j == 5) != 0 {
		goto Z
	}
	cF = ap
aa:
	gg = m.G1
	if gg == 0 {
		goto ab
	}
	dR = bW
	dS = aq
ac:
	ad = dR
	au = aW
	av = by
	ae = bz
	O = cF
	Y = X
	Z = dS
	aa = ar
	ab = at
	K = aX
	L = ao
	ac = aL
ad:
	gh = m.G1
	if gh != 0 {
		goto ae
	}
	bA = base.B2i32(aP <= 0)
af:
	gi = m.G1
	if gi == 0 {
		goto ag
	}
	aw = bA
ah:
	gl = m.G1
	if gl == 0 {
		goto ai
	}
	bY = P
aj:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(j == 6) != 0 {
		goto ak
	}
	F = au
al:
	gr = m.G1
	if gr == 0 {
		goto am
	}
	cH = bY
	aY = av
an:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(j == 7) != 0 {
		goto ao
	}
	G = ad
ap:
	gy = m.G1
	if gy == 0 {
		goto aq
	}
	bZ = cH
ar:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(j == 8) != 0 {
		goto as
	}
	cI = G
at:
	gD = m.G1
	if gD == 0 {
		a2 = g
		a3 = bZ
		a4 = aw
		aB = cI
		a5 = F
		a6 = aY
		a7 = ae
		a8 = Y
		a9 = Z
		ba = aa
		bb = ab
		bl = ac
		goto b
	}
	af = bZ
	d3 = aw
	d4 = cI
	d5 = F
	d6 = aY
au:
	gE = m.G1
	if gE == 0 {
		goto av
	}
	d7 = d6
	d8 = ae
	d9 = Z
aw:
	ea = d3
	eb = d4
	cK = d5
	aZ = d7
	ax = d8
	cL = Y
	ay = d9
	cM = aa
	bB = ab
	c6 = ac
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = m.G1
	if gF == 0 {
		goto ay
	}
	cN = ea
	bC = eb
az:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 9) != 0 {
		goto aA
	}
	az = cL
aB:
	gL = m.G1
	if gL == 0 {
		goto aC
	}
	cS = cN
	cT = bC
	W = cK
	aA = cM
	aM = c6
aD:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(j == 10) != 0 {
		goto aE
	}
	H = cT
aF:
	gV = m.G1
	if gV == 0 {
		goto aG
	}
	cU = cS
	bE = aZ
	bF = bB
aH:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(j == 11) != 0 {
		goto aI
	}
	b4 = cU
aJ:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(j == 12) != 0 {
		goto aK
	}
	cV = ax
aL:
	g5 = m.G1
	if g5 == 0 {
		goto aM
	}
	ey = b4
	ez = ay
aN:
	ag = af
	ah = ey
	cW = H
	b6 = W
	b7 = bE
	Q = cV
	ai = az
	aj = ez
	ak = aA
	al = bF
	an = aM
aO:
	g6 = m.G1
	if g6 == 0 {
		goto aP
	}
	b8 = g
aQ:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(j == 13) != 0 {
		goto aR
	}
	I = cW
aS:
	hb = m.G1
	if hb != 0 {
		goto aT
	}
	b9 = base.B2i32(I == 0)
aU:
	hc = m.G1
	if hc == 0 {
		goto aV
	}
	ca = b9
	cb = b6
	cc = b7
aW:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(j == 14) != 0 {
		goto aX
	}
aY:
	hj = m.G1
	if hj == 0 {
		a2 = ca
		a3 = ag
		a4 = ah
		aB = I
		a5 = cb
		a6 = cc
		a7 = Q
		a8 = ai
		a9 = aj
		ba = ak
		bb = al
		bl = an
		goto b
	}
	eE = ca
	cd = cb
	ce = cc
aZ:
	hk = m.G1
	if hk == 0 {
		goto a0
	}
	cg = eE
	cY = I
a1:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(j == 15) != 0 {
		goto a2
	}
a3:
	a2 = cg
	a3 = ag
	a4 = ah
	aB = cY
	a5 = cd
	a6 = ce
	a7 = Q
	a8 = ai
	a9 = aj
	ba = ak
	bb = al
	bl = an
b:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(j == 16) != 0 {
		goto a4
	}
	eF = O
a5:
	cZ = a2
	aC = a3
	aD = a4
	bc = aB
	aE = a5
	aF = a6
	aG = a7
	S = eF
	aH = a8
	aI = a9
	aJ = ba
	aK = bb
	aN = bl
h:
	hs = m.G1
	if hs == 0 {
		goto a6
	}
	ch = cZ
a7:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(j == 17) != 0 {
		goto a8
	}
	bd = ch
a9:
	hw = m.G1
	hx = m.G1
	if hx != 0 {
		goto ba
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eG = hy
bb:
	if eG != 0 {
		goto bc
	}
	eH = 1
bd:
	if eH == 0 {
		cj = c
		c3 = e
		c4 = bc
		goto i
	}
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(j == 18) != 0 {
		goto be
	}
	am = bc
bf:
	hC = m.G1
	hD = m.G1
	if hD != 0 {
		goto bg
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+112))
	bI = hE
	be = eI
	eJ = base.B2i32(eI < hF)
bh:
	if eJ != 0 {
		goto bi
	}
	eK = 1
bj:
	if eK != 0 {
		goto bk
	}
	c1 = bI
bl:
	hK = m.G1
	if hK == 0 {
		goto bm
	}
	eM = be
bn:
	eN = c1
	ci = eM
bo:
	hM = m.G1
	if hM == 0 {
		goto bp
	}
	c2 = eN
bq:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(j == 20) != 0 {
		goto br
	}
bs:
	cj = c2
	c3 = ci
	c4 = am
i:
	hP = m.G1
	hQ = m.G1
	if hQ != 0 {
		goto bt
	}
	eP = base.B2i32(S == 0)
bu:
	if eP != 0 {
		goto bv
	}
	eQ = 1
bw:
	if eQ != 0 {
		goto bx
	}
by:
	hT = m.G1
	if hT == 0 {
		goto bz
	}
bA:
	m.StepsLeft = b
	return
n:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 100
	eX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	fa = *(*int32)(unsafe.Add(a, uint32(h)+52))
	fb = *(*int32)(unsafe.Add(a, uint32(h)+56))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+60))
	fd = *(*int32)(unsafe.Add(a, uint32(h)+64))
	fe = *(*int32)(unsafe.Add(a, uint32(h)+68))
	h6 = *(*int64)(unsafe.Add(a, uint32(h)+72))
	ff = *(*int32)(unsafe.Add(a, uint32(h)+80))
	fg = *(*int32)(unsafe.Add(a, uint32(h)+84))
	fh = *(*int32)(unsafe.Add(a, uint32(h)+88))
	fi = *(*int32)(unsafe.Add(a, uint32(h)+92))
	fj = *(*int32)(unsafe.Add(a, uint32(h)+96))
	fk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = eY
	aO = fk
	g = eZ
	P = e0
	e = e1
	T = e2
	bm = e3
	aP = e4
	bK = e5
	aQ = e6
	c8 = e7
	c9 = e8
	bn = e9
	ck = fb
	da = fa
	cl = fc
	bo = fe
	bp = fd
	bq = fg
	db = ff
	br = fh
	bs = fi
	bt = fj
	bJ = h6
	goto o
a:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = D
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bm
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = C
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 100
	m.StepsLeft = b
	return
p:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	j = fr
	goto q
r:
	dc = m.G0
	dd = dc - 48
	m.G0 = dd
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = dc
	bu = fu
	R = dd
	aR = ft
	goto s
t:
	if bu != 0 {
		dj = cm
		d = bu
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if de == 0 {
		goto bB
	}
	dg = de
bC:
	cn = dg
	goto u
bB:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	df = fw | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(df)
	dg = df
	goto bC
v:
	m.StepsLeft = b - 1
	fy = Fn1764(m, c)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = bK
		r = aQ
		s = cn
		t = bu
		u = bn
		v = ck
		w = cl
		x = bo
		y = bp
		z = bq
		A = br
		B = bs
		C = bt
		E = bJ
		D = 0
		goto a
	}
	di = fy
	goto w
y:
	co = 0
	bL = base.B2i32(co <= aP)
	bM = co
	cp = co
	goto z
A:
	if bL != 0 {
		bP = bK
		bQ = aQ
		cr = bL
		f = cp
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+108))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+112))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	aS = fD
	bv = base.B2i32(dk < fC)
	bN = dk
	goto B
C:
	dl = fE
	goto D
E:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(j == 1) != 0 {
		goto bD
	}
	cq = bN
bE:
	fI = m.G1
	if fI == 0 {
		bP = aS
		bQ = aQ
		cr = bv
		f = cq
		goto g
	}
	bO = cq
	goto F
bD:
	dm = 0
	m.StepsLeft = b - 1
	fG = Fn1777(m, d, 50, aS, dm, dm)
	a = m.M
	b = m.StepsLeft
	dn = 1
	fH = m.G1
	if fH == dn {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = aS
		r = aQ
		s = bv
		t = d
		u = bn
		v = bM
		w = bN
		x = bo
		y = bp
		z = bq
		A = br
		B = bs
		C = bt
		E = bJ
		D = dn
		goto a
	}
	cq = fG
	goto bE
G:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bO + 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bw = do + bO*20
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bw))) = 50
	dp = bw
	dq = do
	goto H
I:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bR = base.B2i32(fL <= 0)
	goto J
K:
	if bR != 0 {
		ad = bP
		au = bQ
		av = bR
		ae = bn
		O = bM
		Y = bo
		Z = bp
		aa = bq
		ab = br
		K = bs
		L = bt
		ac = bJ
		goto ad
	}
	cs = 0
	dr = T
	ds = cs
	dt = cs
	du = cs
	ao = e + 36
	goto L
N:
	dy = 0
	dz = base.B2i32(P == dy)
	if dz == dy {
		goto bF
	}
	cw = 65535
bG:
	cx = cw
	cy = dz
	X = base.I32_extend16_s(cw)
	goto O
bF:
	fO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(aU+fO))))
	cw = fP
	goto bG
P:
	m.StepsLeft = b - 1
	fR = Fn2518(m, c, g, bm, X)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = cx
		r = cy
		s = aT
		t = d
		u = aU
		v = ap
		w = f
		x = X
		y = aq
		z = ct
		A = cu
		B = cv
		C = ao
		E = c5
		D = 2
		goto a
	}
	ar = fR
	goto Q
R:
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	if T != 0 {
		goto bH
	}
	dA = ao
bI:
	dB = int32(*(*int16)(unsafe.Add(a, uint32(dA))))
	U = *(*int32)(unsafe.Add(a, uint32(fV+dB*12)))
	if U != 0 {
		goto bJ
	}
	cC = 0
bK:
	dN = cC + 53
	cD = dN
	as = cC
	at = dB
	bV = U
	aL = base.I64_extend_i32_u(dN)
	goto S
bH:
	dA = aT
	goto bI
bJ:
	if U&3 == 0 {
		aV = U
		goto c
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if fW == 0 {
		goto bL
	}
	bS = U + 1
	if bS&3 == 0 {
		aV = bS
		goto c
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fX == 0 {
		bx = bS
		goto d
	}
	bT = U + 2
	if bT&3 == 0 {
		aV = bT
		goto c
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if fY == 0 {
		bx = bT
		goto d
	}
	dC = 3
	bU = U + dC
	if bU&dC == 0 {
		aV = bU
		goto c
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if fZ == 0 {
		bx = bU
		goto d
	}
	cz = U + 4
	if cz&3 != 0 {
		bx = cz
		goto d
	}
	aV = cz
c:
	dD = aV - 5
	dE = aV - 4
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = 4
	dG = dD + dF
	cA = dE + dF
	dH = *(*int32)(unsafe.Add(a, uint32(cA)))
	dI = -2139062144
	if (16843008-dH|dH)&dI == dI {
		dD = dG
		dE = cA
		goto bM
	}
	dJ = dG
	cB = cA
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 1
	dL = dJ + dK
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if f0 != 0 {
		dJ = dL
		cB = cB + dK
		goto bN
	}
	bx = dL
d:
	dM = bx - U
bO:
	cC = dM & 1073741823
	goto bK
bL:
	dM = 0
	goto bO
T:
	m.StepsLeft = b - 1
	f2 = Fn1603(m, aR, aL)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = cD
		r = as
		s = aT
		t = d
		u = aU
		v = ap
		w = f
		x = X
		y = aq
		z = ar
		A = at
		B = bV
		C = ao
		E = aL
		D = 3
		goto a
	}
	J = f2
	goto U
V:
	if J != 0 {
		goto bP
	}
bQ:
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = f9
	by = aT + 4
	bz = aU + 2
	aX = base.B2i32(1 < f8)
	goto W
bP:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(J))) = bg
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bg
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = dO
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = bg
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bg
	f5 = 65535
	*(*uint16)(unsafe.Add(a, uint32(J)+34)) = uint16(f5)
	f6 = 60
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(f6)
	cE = J + 52
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cE
	if as == dO {
		goto j
	}
	if as == 0 {
		goto j
	}
	base.MemoryCopy(m, cE, bV, as)
j:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 1
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(cE+as))) = uint8(f7)
	goto bQ
X:
	m.StepsLeft = b - 1
	gb = Fn2519(m, c, ar, J, g, X, aW, at, aX)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = J
		r = aW
		s = by
		t = d
		u = bz
		v = ap
		w = f
		x = X
		y = aq
		z = ar
		A = at
		B = aX
		C = ao
		E = aL
		D = 4
		goto a
	}
	bW = gb
	goto Y
Z:
	m.StepsLeft = b - 1
	ge = Fn2187(m, c, ap, bW)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		k = c
		l = g
		n = P
		o = e
		p = T
		q = bW
		r = aW
		s = by
		t = d
		u = bz
		v = ap
		w = f
		x = X
		y = aq
		z = ar
		A = at
		B = aX
		C = ao
		E = aL
		D = 5
		goto a
	}
	cF = ge
	goto aa
ab:
	bX = aq + 1
	dP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dQ = base.B2i32(bX < dP)
	if bX < dP {
		dv = dQ
		dw = aW
		aT = by
		aU = bz
		ap = cF
		dx = X
		aq = bX
		ct = ar
		cu = at
		cv = aX
		c5 = aL
		goto M
	}
	dR = dQ
	dS = bX
	goto ac
ae:
	bA = T
	goto af
ag:
	if bA != 0 {
		cZ = g
		aC = P
		aD = bA
		bc = ad
		aE = au
		aF = av
		aG = ae
		S = O
		aH = Y
		aI = Z
		aJ = aa
		aK = ab
		aN = ac
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(e)))
	if gj != g {
		cZ = g
		aC = P
		aD = bA
		bc = ad
		aE = au
		aF = av
		aG = ae
		S = O
		aH = Y
		aI = Z
		aJ = aa
		aK = ab
		aN = ac
		goto h
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	aw = base.B2i32(gk&128 == 0)
	goto ah
ai:
	if aw != 0 {
		gm = *(*int32)(unsafe.Add(a, uint32(c)))
		bY = gm
		goto aj
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(P)+50)))
	if cG != 0 {
		af = P
		d3 = cG
		d4 = ad
		d5 = au
		d6 = av
		goto au
	}
	ag = P
	ah = cG
	cW = ad
	b6 = au
	b7 = av
	Q = 0
	ai = Y
	aj = Z
	ak = aa
	al = ab
	an = ac
	goto aO
ak:
	m.StepsLeft = b - 1
	gp = Fn1603(m, bY, 53)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		k = c
		l = g
		n = bY
		o = e
		p = aw
		q = ad
		r = au
		s = av
		t = d
		u = ae
		v = O
		w = f
		x = Y
		y = Z
		z = aa
		A = ab
		B = K
		C = L
		E = ac
		D = 6
		goto a
	}
	F = gp
	goto al
am:
	dT = 0
	dU = base.B2i32(F == dT)
	if dU == dT {
		goto bR
	}
	dX = dU
bS:
	gu = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	cH = dX
	aY = gu
	goto an
bR:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(F))) = bh
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = dV
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bh
	*(*uint8)(unsafe.Add(a, uint32(F)+52)) = uint8(dV)
	gs = 65535
	*(*uint16)(unsafe.Add(a, uint32(F)+34)) = uint16(gs)
	dW = F + 52
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 1
	gt = 17584
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(gt)
	dX = dW
	goto bS
ao:
	m.StepsLeft = b - 1
	gw = Fn1603(m, aR, 53)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		k = c
		l = g
		n = cH
		o = e
		p = aw
		q = ad
		r = F
		s = aY
		t = d
		u = ae
		v = O
		w = f
		x = Y
		y = Z
		z = aa
		A = ab
		B = K
		C = L
		E = ac
		D = 7
		goto a
	}
	G = gw
	goto ap
aq:
	dY = 0
	dZ = base.B2i32(G == dY)
	if dZ == dY {
		goto bT
	}
	d2 = dZ
bU:
	bZ = d2
	goto ar
bT:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = bi
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = d0
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bi
	*(*uint8)(unsafe.Add(a, uint32(G)+52)) = uint8(d0)
	gz = 168
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(gz)
	d1 = G + 52
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = aY
	d2 = d1
	goto bU
as:
	m.StepsLeft = b - 1
	gB = Fn2150(m, c, 53, F, G)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		k = c
		l = g
		n = bZ
		o = e
		p = aw
		q = G
		r = F
		s = aY
		t = d
		u = ae
		v = O
		w = f
		x = Y
		y = Z
		z = aa
		A = ab
		B = K
		C = L
		E = ac
		D = 8
		goto a
	}
	cI = gB
	goto at
av:
	cJ = 0
	d7 = cJ
	d8 = cJ
	d9 = cJ
	goto aw
ay:
	gG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ec = aZ + gG
	gH = int32(*(*int16)(unsafe.Add(a, uint32(ec))))
	cN = ec
	bC = gH
	goto az
aA:
	m.StepsLeft = b - 1
	gJ = Fn2518(m, c, g, bm, bC)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		k = c
		l = g
		n = af
		o = e
		p = cN
		q = bC
		r = cK
		s = aZ
		t = d
		u = ax
		v = O
		w = f
		x = cL
		y = ay
		z = cM
		A = bB
		B = K
		C = L
		E = c6
		D = 9
		goto a
	}
	az = gJ
	goto aB
aC:
	ed = bC * 12
	gM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(ed+gM)))
	if V != 0 {
		goto bV
	}
	cR = 0
bW:
	ep = cR + 53
	cS = ep
	cT = ed
	W = cR
	aA = V
	aM = base.I64_extend_i32_u(ep)
	goto aD
bV:
	if V&3 == 0 {
		a0 = V
		goto e
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if gN == 0 {
		goto bX
	}
	b0 = V + 1
	if b0&3 == 0 {
		a0 = b0
		goto e
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if gO == 0 {
		bD = b0
		goto f
	}
	b1 = V + 2
	if b1&3 == 0 {
		a0 = b1
		goto e
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if gP == 0 {
		bD = b1
		goto f
	}
	ee = 3
	b2 = V + ee
	if b2&ee == 0 {
		a0 = b2
		goto e
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if gQ == 0 {
		bD = b2
		goto f
	}
	cO = V + 4
	if cO&3 != 0 {
		bD = cO
		goto f
	}
	a0 = cO
e:
	ef = a0 - 5
	eg = a0 - 4
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 4
	ei = ef + eh
	cP = eg + eh
	ej = *(*int32)(unsafe.Add(a, uint32(cP)))
	ek = -2139062144
	if (16843008-ej|ej)&ek == ek {
		ef = ei
		eg = cP
		goto bY
	}
	el = ei
	cQ = cP
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = 1
	en = el + em
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if gR != 0 {
		el = en
		cQ = cQ + em
		goto bZ
	}
	bD = en
f:
	eo = bD - V
b0:
	cR = eo & 1073741823
	goto bW
bX:
	eo = 0
	goto b0
aE:
	m.StepsLeft = b - 1
	gT = Fn1603(m, aR, aM)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		k = c
		l = g
		n = af
		o = e
		p = cS
		q = cT
		r = W
		s = aZ
		t = d
		u = ax
		v = O
		w = f
		x = az
		y = ay
		z = aA
		A = bB
		B = K
		C = L
		E = aM
		D = 10
		goto a
	}
	H = gT
	goto aF
aG:
	eq = 0
	er = base.B2i32(H == eq)
	if er == eq {
		goto b1
	}
	eu = er
	ev = bB
b2:
	cU = eu
	bE = aZ + 2
	bF = ev
	goto aH
b1:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = bj
	*(*int64)(unsafe.Add(a, uint32(H))) = bj
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bj
	es = 0
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = es
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = bj
	gW = 65535
	*(*uint16)(unsafe.Add(a, uint32(H)+34)) = uint16(gW)
	gX = 60
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(gX)
	b3 = H + 52
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b3
	if W == es {
		goto k
	}
	if W == 0 {
		goto k
	}
	base.MemoryCopy(m, b3, aA, W)
k:
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 1
	et = W + b3
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(gY)
	eu = et
	ev = b3
	goto b2
aI:
	m.StepsLeft = b - 1
	g0 = Fn2150(m, c, 45, az, H)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		k = c
		l = g
		n = af
		o = e
		p = cU
		q = H
		r = W
		s = bE
		t = d
		u = ax
		v = O
		w = f
		x = az
		y = ay
		z = aA
		A = bF
		B = K
		C = L
		E = aM
		D = 11
		goto a
	}
	b4 = g0
	goto aJ
aK:
	m.StepsLeft = b - 1
	g3 = Fn2187(m, c, ax, b4)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		k = c
		l = g
		n = af
		o = e
		p = b4
		q = H
		r = W
		s = bE
		t = d
		u = ax
		v = O
		w = f
		x = az
		y = ay
		z = aA
		A = bF
		B = K
		C = L
		E = aM
		D = 12
		goto a
	}
	cV = g3
	goto aL
aM:
	b5 = ay + 1
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(af)+50)))
	ex = base.B2i32(uint32(b5) < uint32(ew))
	if uint32(b5) < uint32(ew) {
		ea = ex
		eb = H
		cK = W
		aZ = bE
		ax = cV
		cL = az
		ay = b5
		cM = aA
		bB = bF
		c6 = aM
		goto ax
	}
	ey = ex
	ez = b5
	goto aN
aP:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = g7
	goto aQ
aR:
	m.StepsLeft = b - 1
	g9 = Fn1603(m, b8, 52)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		k = c
		l = b8
		n = ag
		o = e
		p = ah
		q = cW
		r = b6
		s = b7
		t = d
		u = Q
		v = O
		w = f
		x = ai
		y = aj
		z = ak
		A = al
		B = K
		C = L
		E = an
		D = 13
		goto a
	}
	I = g9
	goto aS
aT:
	b9 = b8
	goto aU
aV:
	if b9 != 0 {
		eE = b9
		cd = b6
		ce = b7
		goto aZ
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(I))) = bk
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = bk
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = eA
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bk
	hd = 65535
	*(*uint16)(unsafe.Add(a, uint32(I)+34)) = uint16(hd)
	he = 19
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(he)
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = cX
	if Q == eA {
		a1 = cX
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Q
	hf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = hf & 4194824
	eB = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if eB <= 0 {
		a1 = cX
		goto l
	}
	eC = eB + 1
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = eC
	a1 = eC
l:
	hg = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = *(*int32)(unsafe.Add(a, uint32(hg)+140))
	eD = base.B2i32(a1 <= bG)
	if a1 <= bG {
		a2 = eD
		a3 = ag
		a4 = ah
		aB = I
		a5 = a1
		a6 = bG
		a7 = Q
		a8 = ai
		a9 = aj
		ba = ak
		bb = al
		bl = an
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	ca = eD
	cb = a1
	cc = bG
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16966677, R)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		k = c
		l = ca
		n = ag
		o = e
		p = ah
		q = I
		r = cb
		s = cc
		t = d
		u = Q
		v = O
		w = f
		x = ai
		y = aj
		z = ak
		A = al
		B = K
		C = L
		E = an
		D = 14
		goto a
	}
	goto aY
a0:
	cf = 0
	hl = base.B2i32(Q == cf)
	if Q == cf {
		a2 = hl
		a3 = ag
		a4 = ah
		aB = cf
		a5 = cd
		a6 = ce
		a7 = Q
		a8 = ai
		a9 = aj
		ba = ak
		bb = al
		bl = an
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = hm
	cY = cf
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1583(m, cg, Q)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		k = c
		l = cg
		n = ag
		o = e
		p = ah
		q = cY
		r = cd
		s = ce
		t = d
		u = Q
		v = O
		w = f
		x = ai
		y = aj
		z = ak
		A = al
		B = K
		C = L
		E = an
		D = 15
		goto a
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	hq = Fn2187(m, c, O, aB)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		k = c
		l = a2
		n = a3
		o = e
		p = a4
		q = aB
		r = a5
		s = a6
		t = d
		u = a7
		v = O
		w = f
		x = a8
		y = a9
		z = ba
		A = bb
		B = K
		C = L
		E = bl
		D = 16
		goto a
	}
	eF = hq
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = 0
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(R)+36)) = c7
	*(*int64)(unsafe.Add(a, uint32(R)+28)) = c7
	*(*int64)(unsafe.Add(a, uint32(R)+20)) = c7
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = c
	ch = R + 12
	goto a7
a8:
	m.StepsLeft = b - 1
	hu = Fn2221(m, ch, S)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		k = c
		l = ch
		n = aC
		o = e
		p = aD
		q = bc
		r = aE
		s = aF
		t = d
		u = aG
		v = S
		w = f
		x = aH
		y = aI
		z = aJ
		A = aK
		B = K
		C = L
		E = aN
		D = 17
		goto a
	}
	bd = hu
	goto a9
ba:
	eG = bd
	goto bb
bc:
	eH = hw
	goto bd
be:
	bH = 0
	m.StepsLeft = b - 1
	hA = Fn2277(m, c, aO, S, bH, bH, bH, bH, bH)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		k = c
		l = bd
		n = aC
		o = e
		p = aD
		q = bc
		r = aE
		s = aF
		t = d
		u = aG
		v = S
		w = f
		x = aH
		y = aI
		z = aJ
		A = aK
		B = K
		C = L
		E = aN
		D = 18
		goto a
	}
	am = hA
	goto bf
bg:
	bI = c
	be = e
	eJ = aO
	goto bh
bi:
	eK = hC
	goto bj
bk:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(j == 19) != 0 {
		goto b3
	}
	c0 = bI
b4:
	hJ = m.G1
	if hJ == 0 {
		eN = c0
		ci = be
		goto bo
	}
	c1 = c0
	goto bl
b3:
	m.StepsLeft = b - 1
	hH = Fn1777(m, d, 162, bI, aP, 0)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		k = bI
		l = bd
		n = aC
		o = be
		p = aD
		q = am
		r = aE
		s = aF
		t = d
		u = aG
		v = S
		w = f
		x = aH
		y = aI
		z = aJ
		A = aK
		B = K
		C = L
		E = aN
		D = 19
		goto a
	}
	c0 = hH
	goto b4
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = be + 1
	hL = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bf = hL + be*20
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = eL
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(bf))) = 162
	eM = bf
	goto bn
bp:
	eO = base.B2i32(am == 0)
	if am == 0 {
		cj = eO
		c3 = ci
		c4 = am
		goto i
	}
	c2 = eO
	goto bq
br:
	m.StepsLeft = b - 1
	Fn2288(m, am)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		k = c2
		l = bd
		n = aC
		o = ci
		p = aD
		q = am
		r = aE
		s = aF
		t = d
		u = aG
		v = S
		w = f
		x = aH
		y = aI
		z = aJ
		A = aK
		B = K
		C = L
		E = aN
		D = 20
		goto a
	}
	goto bs
bt:
	eP = cj
	goto bu
bv:
	eQ = hP
	goto bw
bx:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(j == 21) != 0 {
		goto b5
	}
b6:
	goto by
b5:
	m.StepsLeft = b - 1
	Fn1583(m, aR, S)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		k = cj
		l = bd
		n = aC
		o = c3
		p = aD
		q = c4
		r = aE
		s = aF
		t = d
		u = aG
		v = S
		w = f
		x = aH
		y = aI
		z = aJ
		A = aK
		B = K
		C = L
		E = aN
		D = 21
		goto a
	}
	goto b6
bz:
	if f == 0 {
		goto m
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if eR-1 == f {
		goto b7
	}
	hU = *(*int32)(unsafe.Add(a, uint32(d)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+83)))
	if hV != 0 {
		goto b8
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d)+104))
	eS = hW + f*20
b9:
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = eR
m:
	m.G0 = R + 48
	goto bA
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = f
	goto m
b8:
	eS = 18703480
	goto b9
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, hG, hH, hI, hJ, hK, w, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, c, ar, A, es, et, cF, eu int32
	var cG, ev, cH, cI, ew, P, F, G, H, I, d, h3, h4, h5, h6, h7 int32
	var h8, h9, e, ia, ib, cJ, ex, ey, ez, ic, eA, bk, cK, J, B, E int32
	var id, eB, eC, K, eD, eE, bl, U, Q, ie, eF, bm, z, ig, eG, eH int32
	var eI, cL, cM, cN, cO, ih, eJ, cP, ii, ij, ik, il, im, as, in, io int32
	var ip, iq, ir, is, bn, bo, cQ, bp, cR, eK, it, aD, iu, iv, iw, ix int32
	var iy, iz, iA, cS, iB, eL, cT, iC, iD, L, iE, iF, eM, aE, iG, cU int32
	var cV, eN, iH, cW, eO, iI, eP, iJ, iK, eQ, eR, eS, eT, iL, iM, iN int32
	var iO, iP, iQ, at, iR, iS, iT, eU, iU, eV, aa, eW, iV, bq, iW, V int32
	var iX, eX, iY, iZ, eY, i0, cX, i1, eZ, i2, i3, br, i4, i5, i6, au int32
	var i7, e0, e1, i8, i9, ja, jb, jc, bs, jd, je, jf, jg, cY, cZ, c0 int32
	var c1, jh, ji, jj, jk, jl, jm, jn, jo, e2, e3, jp, jq, aF, jr, js int32
	var jt, ju, jv, jw, jx, bt, jy, jz, jA, e4, jB, av, jC, jD, c2, jE int32
	var jF, jG, jH, jI, aw, jJ, jK, jL, jM, jN, jO, e5, c3, c4, aG, bu int32
	var c5, jP, jQ, jR, jS, jT, jU, jV, c6, jW, jX, ab, bv, aH, bw, c7 int32
	var jY, e6, c8, jZ, e7, e8, j0, j1, c9, j2, e9, da, db, j3, j4, fa int32
	var j5, fb, j6, fc, fd, fe, ff, j7, j8, j9, ka, kb, kc, ax, kd, ke int32
	var kf, fg, kg, bx, kh, fh, fi, ki, fj, fk, aI, by, bz, bA, kj, fl int32
	var dc, fm, fn, fo, aJ, aK, aL, aM, aN, kk, kl, fp, dd, fq, km, kn int32
	var aO, ko, R, kp, kq, kr, bB, ks, fr, fs, ft, fu, S, ac, ad, fv int32
	var fw, de, C, aP, bC, aQ, aR, df, kt, fx, fy, fz, ku, fA, kv, bD int32
	var dg, kw, kx, ky, aS, kz, kA, fB, kB, fC, fD, kC, aT, bE, ae, kD int32
	var kE, kF, af, kG, fE, fF, aU, bF, fG, fH, fI, fJ, kH, aV, fK, fL int32
	var ag, kI, fM, kJ, fN, ah, kK, fO, fP, fQ, fR, kL, aW, aX, aY, bG int32
	var bH, bI, bJ, kM, kN, kO, dh, kP, fS, di, fT, fU, dj, bK, bL, bM int32
	var bN, bO, kQ, kR, kS, dk, kT, fV, dl, dm, dn, do, bP, dp, dq, fW int32
	var dr, fX, ds, dt, kU, kV, bQ, T, W, kW, kX, kY, X, kZ, fY, ai int32
	var fZ, f0, du, D, aZ, bR, a0, a1, dv, k0, f1, f2, f3, k1, f4, k2 int32
	var bS, dw, k3, k4, k5, a2, k6, k7, f5, k8, f6, f7, k9, bT, bU, aj int32
	var la, lb, lc, ak, ld, bV, le, f8, f9, a3, bW, ga, gb, gc, gd, lf int32
	var a4, ge, gf, al, lg, gg, lh, gh, am, li, gi, gj, gk, gl, lj, a5 int32
	var a6, a7, bX, bY, bZ, b0, lk, ll, lm, dx, ln, gm, dy, gn, gp, dz int32
	var b1, b2, b3, b4, b5, lo, lp, lq, dA, lr, gq, dB, Y, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, ls, lt, gr, a8, b6, lu, gs, dM, lv int32
	var gt, dN, dO, b7, lw, lx, ly, ay, gu, b8, b9, a9, ca, cb, cc, cd int32
	var N, ce, cf, cg, ch, lz, ba, lA, gv, ci, cj, lB, bb, lC, lD, lE int32
	var lF, lG, an, lH, lI, lJ, lK, lL, lM, lN, dP, bc, dQ, gw, gx, ck int32
	var cl, lO, lP, lQ, lR, lS, lT, lU, cm, lV, lW, gy, cn, co, lX, lY int32
	var cp, lZ, gz, gA, l3, l4, bd, l5, gB, cq, l6, gC, l7, gD, l8, az int32
	var l9, gE, ma, gF, dR, dS, mb, mc, md, dT, me, dU, dV, dW, dX, dY int32
	var mf, mg, mh, mi, mj, mk, ao, ml, mm, mn, gG, mo, gH, gI, gJ, Z int32
	var mp, gK, gL, cr, be, cs, ct, gM, dZ, gN, O, d0, d1, d2, gO, mq int32
	var d3, mr, ms, mt, d4, mu, gP, gQ, gR, mv, d5, d6, mw, d7, d8, gS int32
	var bf, gT, d9, aA, mx, gU, bg, gV, gW, my, ap, aB, gX, gY, gZ, ea int32
	var g0, g1, g2, g3, g4, g5, cu, cv, cw, cx, cy, cz, cA, mz, aq, mA int32
	var mB, mC, mD, mE, bh, mF, mG, mH, mI, mJ, eb, ec, g6, g7, g8, mK int32
	var mL, mM, mN, mO, mP, mQ, ed, mR, mS, g9, ee, ef, mT, ha, hb, hc int32
	var hd, aC, eg, eh, ei, he, mU, hf, mV, ej, hg, cB, ek, el, bi, em int32
	var mW, hh, hi, mX, mY, en, mZ, cC, m0, hj, m1, m2, hk, hl, m3, m4 int32
	var m5, m6, m7, m8, bj, m9, na, nb, nc, nd, hm, hn, ho, hp, eo, hq int32
	var hr, hs, ht, hu, hv, hw, hx, ne, hy, nf, ng, nh, ni, nj, hz, nk int32
	var nl, ep, hA, nm, nn, no, np, nq, nr, ns, hB, nt, nu, cD, nv, eq int32
	var er, nw, hC, nx, ny, nz, nA, nB, nC, nD, nE, hD, nF, nG, nH, nI int32
	var nJ, cE, nK, hE, hF, nL, f, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, nM, nN, nO, nP, nQ, nR, x, nS, nT, nU int32
	_ = m0
	y = 0
	hG = m.G1
	if hG == 2 {
		goto x
	}
	c = l0
	ar = l1
	A = l2
	es = y
	et = y
	cF = y
	eu = y
	cG = y
	ev = y
	cH = y
	cI = y
	ew = y
	P = y
	F = y
	G = y
	H = y
	I = y
	d = y
y:
	h3 = m.G1
	if h3 == 2 {
		goto z
	}
	e = y
A:
	ia = m.G1
	if ia == 0 {
		goto B
	}
	bk = es
	cK = et
	J = eu
	B = ev
	E = ew
C:
	id = m.G1
	if id == 0 {
		goto D
	}
	eB = bk
	eC = cI
E:
	K = eB
	eD = cK
	eE = cF
	bl = cG
	U = cH
	Q = eC
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = m.G1
	if ie == 0 {
		goto G
	}
	bm = eD
	z = eE
H:
	ig = m.G1
	if ig == 0 {
		goto I
	}
	cN = bm
	cO = bl
J:
	ih = m.G1
	eJ = 0
	if base.B2i32(ih == eJ)|base.B2i32(e == eJ) != 0 {
		goto K
	}
	eV = cN
L:
	aa = eV
	eW = cO
M:
	iV = m.G1
	if iV != 0 {
		goto N
	}
	bq = base.B2i32(B == 0)
O:
	iW = m.G1
	if iW == 0 {
		goto P
	}
	V = bq
Q:
	iX = m.G1
	if V != 0 {
		goto R
	}
	eX = 1
S:
	if eX != 0 {
		goto T
	}
	eZ = aa
U:
	i2 = m.G1
	if i2 == 0 {
		goto V
	}
	br = eZ
W:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
	au = br
Y:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	av = U
aa:
	jC = m.G1
	if jC == 0 {
		goto ab
	}
ac:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	bx = V
ae:
	kh = m.G1
	if kh == 0 {
		goto af
	}
	fj = z
	fk = bx
ag:
	aI = au
	by = fj
	bz = fk
	bA = av
i:
	kj = m.G1
	if kj == 0 {
		goto ah
	}
	fm = K
	fn = Q
ai:
	fo = fm
	aJ = aI
	aK = by
	aL = bz
	aM = bA
	aN = fn
aj:
	kk = m.G1
	if kk == 0 {
		goto ak
	}
	aO = fo
al:
	ko = m.G1
	if ko == 0 {
		goto am
	}
	R = P
an:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(e == 5) != 0 {
		goto ao
	}
	bB = aO
ap:
	ks = m.G1
	if ks == 0 {
		goto aq
	}
	ft = bB
	fu = J
	S = aL
	ac = G
	ad = H
ar:
	fv = ft
	fw = aJ
	de = aK
	C = fu
	aP = B
	bC = aM
	aQ = aN
	aR = F
	df = I
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = m.G1
	if kt == 0 {
		goto at
	}
	bD = fv
	dg = fw
au:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(e == 6) != 0 {
		goto av
	}
	aS = de
aw:
	kz = m.G1
	if kz == 0 {
		goto ax
	}
	aT = bD
	bE = dg
	ae = df
ay:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(e == 7) != 0 {
		goto az
	}
	af = bC
aA:
	kG = m.G1
	if kG == 0 {
		goto aB
	}
	fE = aT
	fF = bE
aC:
	aU = fE
	bF = fF
	fG = aS
	fH = aP
	fI = aQ
	fJ = aR
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = m.G1
	if kH == 0 {
		goto aE
	}
	bG = fG
	bH = fH
	bI = fI
	bJ = fJ
aF:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(e == 8) != 0 {
		goto aG
	}
	dh = bG
aH:
	kP = m.G1
	if kP == 0 {
		goto aI
	}
	fT = aU
	fU = bF
aJ:
	dj = fT
	bK = fU
	bL = dh
	bM = bH
	bN = bI
	bO = bJ
aK:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(e == 9) != 0 {
		goto aL
	}
	dk = dj
aM:
	kT = m.G1
	if kT == 0 {
		goto aN
	}
	fV = dk
	dl = bK
	dm = bL
	dn = C
	do = S
	bP = bM
	dp = af
	dq = bN
	fW = R
	dr = bO
	fX = ac
	ds = ad
	dt = ae
aO:
	kU = m.G1
	if kU == 0 {
		goto aP
	}
	bQ = fV
	T = fW
	W = fX
aQ:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(e == 10) != 0 {
		goto aR
	}
	X = do
aS:
	kZ = m.G1
	if kZ == 0 {
		goto aT
	}
	fY = dn
	ai = ds
aU:
	fZ = bQ
	f0 = dl
	du = dm
	D = fY
	aZ = bP
	bR = dp
	a0 = dq
	a1 = dr
	dv = dt
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = m.G1
	if k0 == 0 {
		goto aW
	}
	bS = fZ
	dw = f0
aX:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(e == 11) != 0 {
		goto aY
	}
	a2 = du
aZ:
	k6 = m.G1
	if k6 == 0 {
		goto a0
	}
	bT = bS
	bU = dw
	aj = dv
a1:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(e == 12) != 0 {
		goto a2
	}
	ak = bR
a3:
	ld = m.G1
	if ld != 0 {
		goto a4
	}
	bV = base.B2i32(c <= 0)
a5:
	le = m.G1
	if le == 0 {
		goto a6
	}
	f8 = bV
	f9 = bU
a7:
	a3 = f8
	bW = f9
	ga = a2
	gb = aZ
	gc = a0
	gd = a1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = m.G1
	if lf == 0 {
		goto a9
	}
	bX = ga
	bY = gb
	bZ = gc
	b0 = gd
ba:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(e == 13) != 0 {
		goto bb
	}
	dx = bX
bc:
	ln = m.G1
	if ln == 0 {
		goto bd
	}
	gn = a3
	gp = bW
be:
	dz = gn
	b1 = gp
	b2 = dx
	b3 = bY
	b4 = bZ
	b5 = b0
bf:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(e == 14) != 0 {
		goto bg
	}
	dA = dz
bh:
	lr = m.G1
	if lr == 0 {
		goto bi
	}
	gq = dA
	dB = b1
	Y = b2
	dC = D
	dD = X
	dE = b3
	dF = ak
	dG = b4
	dH = T
	dI = b5
	dJ = W
	dK = ai
	dL = aj
bj:
	ls = m.G1
	if ls == 0 {
		goto bk
	}
	dO = c
	b7 = gq
bl:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(e == 15) != 0 {
		goto bm
	}
bn:
	ly = m.G1
	if ly == 0 {
		goto bo
	}
	ay = dO
	gu = b7
	b8 = dB
	b9 = Y
	a9 = dC
	ca = dD
	cb = dE
	cc = dF
	cd = dG
	N = dH
	ce = dI
	cf = dJ
	cg = dK
	ch = dL
bp:
	lz = m.G1
	if lz != 0 {
		goto bq
	}
	ba = base.B2i32(255 < uint32(N))
br:
	lA = m.G1
	if lA == 0 {
		goto bs
	}
	ci = ba
	cj = b8
bt:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(e == 16) != 0 {
		goto bu
	}
	gH = ca
bv:
	gI = ci
	gJ = cj
	Z = gH
bw:
	mp = m.G1
	if mp == 0 {
		goto bx
	}
	gL = a9
	cr = ce
	be = cf
	cs = cg
	ct = d
by:
	gM = gI
	dZ = gJ
	gN = b9
	O = gL
	d0 = cb
	d1 = cc
	d2 = cd
	gO = ch
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = m.G1
	if mq == 0 {
		goto bA
	}
	cu = gM
	cv = dZ
	cw = gN
	cx = d0
	cy = d1
	cz = d2
	cA = gO
bB:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(e == 17) != 0 {
		goto bC
	}
bD:
	nd = m.G1
	if nd == 0 {
		goto bE
	}
	hm = cu
	hn = cv
	ho = cw
	hp = O
	eo = Z
	hq = cx
	hr = cy
	hs = cz
	ht = cr
	hu = be
	hv = cs
	hw = cA
	hx = ct
bF:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(e == 18) != 0 {
		goto bG
	}
bH:
	nJ = m.G1
	if nJ == 0 {
		goto bI
	}
	cE = eo
g:
	nK = m.G1
	if nK != 0 {
		goto bJ
	}
	hE = 2
bK:
	hF = hE
bL:
	nL = m.G1
	if nL == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 72
	hK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(w)))
	hM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	hR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	hS = *(*int32)(unsafe.Add(a, uint32(w)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(w)+36))
	hU = *(*int32)(unsafe.Add(a, uint32(w)+40))
	hV = *(*int32)(unsafe.Add(a, uint32(w)+44))
	hW = *(*int32)(unsafe.Add(a, uint32(w)+48))
	hX = *(*int32)(unsafe.Add(a, uint32(w)+52))
	hY = *(*int32)(unsafe.Add(a, uint32(w)+56))
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+60))
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+64))
	h1 = *(*int32)(unsafe.Add(a, uint32(w)+68))
	h2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = hL
	ar = h2
	A = hM
	es = hN
	et = hO
	cF = hP
	eu = hQ
	cG = hR
	ev = hS
	cH = hT
	cI = hU
	ew = hV
	P = hW
	F = hX
	G = hY
	H = hZ
	I = h0
	d = h1
	goto y
a:
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = v
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 4
	nR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = u
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 72
	m.StepsLeft = b
	return 0
z:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	e = h9
	goto A
B:
	ib = m.G0
	cJ = ib - 16
	m.G0 = cJ
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	ey = 0
	ez = base.B2i32(ex&8192 == ey)
	if ez == ey {
		goto bN
	}
	ic = *(*int32)(unsafe.Add(a, uint32(A+12)))
	eA = ic
bO:
	bk = base.B2i32(c <= 0)
	cK = ez
	J = cJ
	B = eA
	E = cJ
	goto C
bN:
	eA = int32(uint32(ex)>>15) & 127
	goto bO
D:
	if bk != 0 {
		fo = bk
		aJ = cK
		aK = cF
		aL = cG
		aM = cH
		aN = cI
		goto aj
	}
	eB = ar
	eC = c
	goto E
G:
	eF = *(*int32)(unsafe.Add(a, uint32(K)))
	bm = base.B2i32(eF == 0)
	z = eF
	goto H
I:
	if bm != 0 {
		cL = bm
		cM = bl
		goto j
	}
	eG = z & 3
	if eG != 0 {
		cL = eG
		cM = bl
		goto j
	}
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	eI = base.B2i32(eH&31 == 7)
	if eH&31 == 7 {
		aa = z
		eW = eI
		goto M
	}
	cL = z
	cM = eI
j:
	cN = cL
	cO = cM
	goto J
K:
	cP = 0
	ii = m.G1
	if ii == 2 {
		goto bP
	}
	bn = z
	bo = 7
	cQ = 16781361
	bp = 3361
	cR = cP
	eK = cP
bQ:
	it = m.G1
	if it != 0 {
		goto bR
	}
	aD = 2
bS:
	iu = m.G1
	if iu == 2 {
		goto bT
	}
	cS = cP
bU:
	iB = m.G1
	eL = 0
	if base.B2i32(iB == eL)|base.B2i32(cS == eL) != 0 {
		goto bV
	}
	L = cR
bW:
	iE = m.G1
	if iE == 0 {
		goto bX
	}
	cW = bo
	eO = aD
bY:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(cS == 1) != 0 {
		goto bZ
	}
b0:
	iK = m.G1
	if iK == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iU = m.G1
	if iU == 1 {
		f = c
		g = K
		h = cN
		i = z
		j = J
		k = cO
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 0
		goto a
	}
	eV = eU
	goto L
l:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = eT
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bn
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = eS
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = eR
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 24
	eU = 0
	goto k
bP:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 24
	im = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(as)))
	io = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(as)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(as)+16))
	is = *(*int32)(unsafe.Add(a, uint32(as)+20))
	bn = in
	bo = io
	cQ = ip
	bp = iq
	cR = ir
	eK = is
	goto bQ
bR:
	aD = eK
	goto bS
bT:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	cS = iA
	goto bU
bV:
	cT = 0
	m.StepsLeft = b - 1
	iC = Fn8653(m, bn, bp, cT, cT)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		eQ = bo
		eR = aD
		eS = cR
		eT = cT
		goto l
	}
	L = iC
	goto bW
bX:
	switch L - 2 {
	case 0, 8:
		eN = aD
		goto b2
	default:
	}
	if L == 0 {
		goto m
	}
	if L&3 != 0 {
		goto m
	}
	iF = *(*int32)(unsafe.Add(a, uint32(L)))
	cU = aD
	cV = iF & 31
n:
	if cV != bo {
		goto b3
	}
	eN = L
b2:
	eU = eN
	goto k
b3:
	m.StepsLeft = b - 1
	iH = Fn7837(m, bp)
	a = m.M
	b = m.StepsLeft
	cW = iH
	eO = cU
	goto bY
m:
	eM = 1
	aE = base.I32_rotl(L, int32(31))
	if base.B2i32(uint32(aE) <= 5)&(int32(base.Ui32(int32(43))>>(uint(aE)%32))&eM) == 0 {
		cU = aE
		cV = L&eM | 20
		goto n
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[45])))
	cU = aE
	cV = iG
	goto n
bZ:
	m.StepsLeft = b - 1
	Fn3934(m, bn, cQ, cW, L)
	a = m.M
	b = m.StepsLeft
	eP = 1
	iJ = m.G1
	if iJ == eP {
		eQ = cW
		eR = eO
		eS = L
		eT = eP
		goto l
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bq = eW
	goto O
P:
	if bq != 0 {
		aI = aa
		by = z
		bz = bq
		bA = U
		goto i
	}
	V = base.B2i32(aa == 2)
	goto Q
R:
	eX = iX
	goto S
T:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(e == 1) != 0 {
		goto b4
	}
	cX = aa
b5:
	i1 = m.G1
	if i1 == 0 {
		aI = cX
		by = z
		bz = V
		bA = U
		goto i
	}
	eZ = cX
	goto U
b4:
	m.StepsLeft = b - 1
	iZ = Fn2983(m, aa, 0, B)
	a = m.M
	b = m.StepsLeft
	eY = 1
	i0 = m.G1
	if i0 == eY {
		f = c
		g = K
		h = aa
		i = z
		j = J
		k = V
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = eY
		goto a
	}
	cX = iZ
	goto b5
V:
	i3 = *(*int32)(unsafe.Add(a, _consts[46]))
	br = i3
	goto W
X:
	m.StepsLeft = b - 1
	i5 = Fn2958(m, br, B)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		f = c
		g = K
		h = br
		i = z
		j = J
		k = V
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 2
		goto a
	}
	au = i5
	goto Y
Z:
	e0 = 2
	e1 = 0
	i8 = m.G1
	if i8 == e0 {
		goto b6
	}
	cY = au
	cZ = e0
	c0 = B
	c1 = e1
b7:
	jh = m.G1
	ji = m.G1
	if ji == 2 {
		goto b8
	}
	e2 = e1
b9:
	if base.B2i32(jh == 0)|base.B2i32(e2 == 0) != 0 {
		goto ca
	}
	aF = c1
cb:
	jr = m.G1
	if jr == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jB = m.G1
	if jB == 1 {
		f = c
		g = K
		h = au
		i = z
		j = J
		k = V
		l = B
		n = U
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 3
		goto a
	}
	av = e4
	goto aa
b6:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 16
	jc = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(bs)))
	je = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	cY = jd
	cZ = je
	c0 = jf
	c1 = jg
	goto b7
cd:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = e3
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cY
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = c1
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 16
	e4 = 0
	goto o
b8:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	e2 = jo
	goto b9
ca:
	e3 = 0
	m.StepsLeft = b - 1
	jp = Fn4357(m, e3, 20506, 16)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto cd
	}
	aF = jp
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = c0
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = cZ
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = cY
	e4 = aF
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = av
	goto ac
ad:
	c2 = 0
	jE = m.G1
	if jE == 2 {
		goto ce
	}
	e5 = c2
	c3 = z
	c4 = c2
	aG = 1666
	bu = 3169
	c5 = av
cf:
	jP = m.G1
	if jP == 2 {
		goto cg
	}
	c6 = c2
ch:
	jW = m.G1
	if jW == 0 {
		goto ci
	}
	aH = e5
	bw = c3
	c7 = c4
cj:
	jY = m.G1
	if bw != 0 {
		goto ck
	}
	e6 = 1
cl:
	c8 = 0
	jZ = m.G1
	if base.B2i32(jZ == c8)|base.B2i32(c6 == c8) != 0 {
		goto cm
	}
	e7 = c8
cn:
	if e7 != 0 {
		goto co
	}
	c9 = c7
cp:
	j2 = m.G1
	if j2 == 0 {
		goto cq
	}
	da = bw
	db = bu
cr:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(c6 == 1) != 0 {
		goto cs
	}
	fb = aG
ct:
	j6 = m.G1
	if j6 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kg = m.G1
	if kg == 1 {
		f = c
		g = K
		h = au
		i = z
		j = J
		k = V
		l = B
		n = av
		o = Q
		p = P
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 4
		goto a
	}
	bx = fg
	goto ae
ce:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 24
	jI = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	jK = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	e5 = jO
	c3 = jJ
	c4 = jL
	aG = jM
	bu = jK
	c5 = jN
	goto cf
q:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ff
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fc
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = aH
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 24
	fg = 0
	goto p
cg:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	c6 = jV
	goto ch
ci:
	jX = m.G0
	ab = jX - 32
	m.G0 = ab
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = c4
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = c3
	aH = ab
	bw = base.B2i32(aG == bv)
	c7 = bv
	goto cj
ck:
	e6 = jY
	goto cl
cm:
	e7 = e6
	goto cn
co:
	e8 = 0
	m.StepsLeft = b - 1
	j0 = Fn6304(m, aG, c5, e8, -1)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		fc = bw
		fd = c7
		fe = bu
		ff = e8
		goto q
	}
	c9 = j0
	goto cp
cq:
	e9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = e9
	da = aH + 8
	db = e9
	goto cr
cs:
	m.StepsLeft = b - 1
	j4 = Fn8675(m, 4661, da, c9, db)
	a = m.M
	b = m.StepsLeft
	fa = 1
	j5 = m.G1
	if j5 == fa {
		fc = da
		fd = c9
		fe = db
		ff = fa
		goto q
	}
	fb = j4
	goto ct
cu:
	m.G0 = aH + 32
	fg = fb
	goto p
af:
	fh = base.B2i32(bx == 10)
	if bx == 10 {
		gq = K
		dB = au
		Y = z
		dC = J
		dD = fh
		dE = B
		dF = av
		dG = Q
		dH = P
		dI = F
		dJ = G
		dK = H
		dL = I
		goto bj
	}
	fi = E + 12
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fi
	ki = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = ki
	fk = fh
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	fl = K + 4
	dc = Q - 1
	if dc != 0 {
		K = fl
		eD = aI
		eE = by
		bl = bz
		U = bA
		Q = dc
		goto F
	}
	fm = fl
	fn = dc
	goto ai
ak:
	kl = m.G0
	fp = 16
	dd = kl - fp
	m.G0 = dd
	fq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = fq
	km = *(*int32)(unsafe.Add(a, uint32(fq+8)))
	m.StepsLeft = b - 1
	kn = Fn8479(m, km)
	a = m.M
	b = m.StepsLeft
	m.G0 = dd + fp
	aO = base.B2i32(base.B2i32(kn != 0) == 0)
	goto al
am:
	if aO != 0 {
		fV = aO
		dl = aJ
		dm = aK
		dn = J
		do = aL
		bP = B
		dp = aM
		dq = aN
		fW = P
		dr = F
		fX = G
		ds = H
		dt = I
		goto aO
	}
	R = c + 1
	goto an
ao:
	m.StepsLeft = b - 1
	kq = Fn6319(m)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		f = c
		g = aO
		h = aJ
		i = aK
		j = J
		k = aL
		l = B
		n = aM
		o = aN
		p = R
		q = F
		r = G
		s = H
		t = I
		u = d
		v = 5
		goto a
	}
	bB = kq
	goto ap
aq:
	fr = base.B2i32(1 < bB)
	if 1 < bB {
		ay = c
		gu = fr
		b8 = aJ
		b9 = aK
		a9 = J
		ca = aL
		cb = B
		cc = aM
		cd = aN
		N = R
		ce = F
		cf = G
		cg = H
		ch = I
		goto bp
	}
	fs = 0
	ft = fr
	fu = fs
	S = A + 12
	ac = base.B2i32(c <= fs)
	ad = A + 20
	goto ar
at:
	fx = *(*int32)(unsafe.Add(a, uint32(A)))
	fy = 0
	fz = base.B2i32(fx&8192 == fy)
	if fz == fy {
		goto cv
	}
	ku = *(*int32)(unsafe.Add(a, uint32(S)))
	fA = ku
cw:
	if fA <= C {
		cE = S
		goto g
	}
	kv = *(*int32)(unsafe.Add(a, _consts[46]))
	bD = kv
	dg = fz
	goto au
cv:
	fA = int32(uint32(fx)>>15) & 127
	goto cw
av:
	m.StepsLeft = b - 1
	kx = Fn2958(m, bD, R)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		f = c
		g = bD
		h = dg
		i = de
		j = C
		k = S
		l = aP
		n = bC
		o = aQ
		p = R
		q = aR
		r = ac
		s = ad
		t = df
		u = d
		v = 6
		goto a
	}
	aS = kx
	goto aw
ax:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	fB = kA & 32
	if fB != 0 {
		goto cx
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ad)))
	fC = kB
cy:
	fD = C << 2
	kC = *(*int32)(unsafe.Add(a, uint32(fC+fD)))
	aT = kC
	bE = fB
	ae = fD
	goto ay
cx:
	fC = S
	goto cy
az:
	m.StepsLeft = b - 1
	kE = Fn2972(m, aS, aT)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		f = c
		g = aT
		h = bE
		i = aS
		j = C
		k = S
		l = aP
		n = bC
		o = aQ
		p = R
		q = aR
		r = ac
		s = ad
		t = ae
		u = d
		v = 7
		goto a
	}
	af = kE
	goto aA
aB:
	if ac != 0 {
		dj = aT
		bK = bE
		bL = aS
		bM = aP
		bN = aQ
		bO = aR
		goto aK
	}
	fE = ar
	fF = c
	goto aC
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	fK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fK&8192 == 0 {
		goto cz
	}
	fN = 2
	ah = int32(uint32(fK)>>15) & 127
	kK = base.B2i32(ah == 0)
	if ah == 0 {
		aW = fN
		aX = ah
		aY = kK
		goto c
	}
	fO = base.B2i32(ah <= C)
	if ah <= C {
		aW = fN
		aX = ah
		aY = fO
		goto c
	}
	fP = ah
	fQ = fO
	fR = aV + 12
cA:
	kL = *(*int32)(unsafe.Add(a, uint32(fR+ae)))
	aW = kL
	aX = fP
	aY = fQ
c:
	bG = aW
	bH = aX
	bI = aV
	bJ = aY
	goto aF
cz:
	fL = 2
	ag = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	kI = base.B2i32(ag == 0)
	if ag == 0 {
		aW = fL
		aX = ag
		aY = kI
		goto c
	}
	fM = base.B2i32(ag <= C)
	if ag <= C {
		aW = fL
		aX = ag
		aY = fM
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	fP = ag
	fQ = fM
	fR = kJ
	goto cA
aG:
	m.StepsLeft = b - 1
	kN = Fn2972(m, af, bG)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		f = c
		g = aU
		h = bF
		i = bG
		j = C
		k = S
		l = bH
		n = af
		o = bI
		p = R
		q = bJ
		r = ac
		s = ad
		t = ae
		u = d
		v = 8
		goto a
	}
	dh = kN
	goto aH
aI:
	fS = aU + 4
	di = bF - 1
	if di != 0 {
		aU = fS
		bF = di
		fG = dh
		fH = bH
		fI = bI
		fJ = bJ
		goto aD
	}
	fT = fS
	fU = di
	goto aJ
aL:
	m.StepsLeft = b - 1
	kR = Fn8668(m, af)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		f = c
		g = dj
		h = bK
		i = bL
		j = C
		k = S
		l = bM
		n = af
		o = bN
		p = R
		q = bO
		r = ac
		s = ad
		t = ae
		u = d
		v = 9
		goto a
	}
	dk = kR
	goto aM
aN:
	fv = dk
	fw = bK
	de = bL
	C = C + 1
	aP = bM
	bC = af
	aQ = bN
	aR = bO
	df = ae
	goto as
aP:
	kV = *(*int32)(unsafe.Add(a, _consts[46]))
	bQ = kV
	T = A + 12
	W = c + 1
	goto aQ
aR:
	m.StepsLeft = b - 1
	kX = Fn2958(m, bQ, bP)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		f = c
		g = bQ
		h = dl
		i = dm
		j = dn
		k = do
		l = bP
		n = dp
		o = dq
		p = T
		q = dr
		r = W
		s = ds
		t = dt
		u = d
		v = 10
		goto a
	}
	X = kX
	goto aS
aT:
	fY = 0
	ai = A + 20
	goto aU
aW:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	f2 = 0
	f3 = base.B2i32(f1&8192 == f2)
	if f3 == f2 {
		goto cB
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(T)))
	f4 = k1
cC:
	if f4 <= D {
		hF = X
		goto bL
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[46]))
	bS = k2
	dw = f3
	goto aX
cB:
	f4 = int32(uint32(f1)>>15) & 127
	goto cC
aY:
	m.StepsLeft = b - 1
	k4 = Fn2958(m, bS, W)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		f = c
		g = bS
		h = dw
		i = du
		j = D
		k = X
		l = aZ
		n = bR
		o = a0
		p = T
		q = a1
		r = W
		s = ai
		t = dv
		u = d
		v = 11
		goto a
	}
	a2 = k4
	goto aZ
a0:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	f5 = k7 & 32
	if f5 != 0 {
		goto cD
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	f6 = k8
cE:
	f7 = D << 2
	k9 = *(*int32)(unsafe.Add(a, uint32(f6+f7)))
	bT = k9
	bU = f5
	aj = f7
	goto a1
cD:
	f6 = T
	goto cE
a2:
	m.StepsLeft = b - 1
	lb = Fn2972(m, a2, bT)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		f = c
		g = bT
		h = bU
		i = a2
		j = D
		k = X
		l = aZ
		n = bR
		o = a0
		p = T
		q = a1
		r = W
		s = ai
		t = aj
		u = d
		v = 12
		goto a
	}
	ak = lb
	goto a3
a4:
	bV = bT
	goto a5
a6:
	if bV != 0 {
		dz = bV
		b1 = bU
		b2 = a2
		b3 = aZ
		b4 = a0
		b5 = a1
		goto bf
	}
	f8 = ar
	f9 = c
	goto a7
a9:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ge = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ge&8192 == 0 {
		goto cF
	}
	gh = 2
	am = int32(uint32(ge)>>15) & 127
	li = base.B2i32(am == 0)
	if am == 0 {
		a5 = gh
		a6 = am
		a7 = li
		goto d
	}
	gi = base.B2i32(am <= D)
	if am <= D {
		a5 = gh
		a6 = am
		a7 = gi
		goto d
	}
	gj = am
	gk = gi
	gl = a4 + 12
cG:
	lj = *(*int32)(unsafe.Add(a, uint32(gl+aj)))
	a5 = lj
	a6 = gj
	a7 = gk
d:
	bX = a5
	bY = a6
	bZ = a4
	b0 = a7
	goto ba
cF:
	gf = 2
	al = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	lg = base.B2i32(al == 0)
	if al == 0 {
		a5 = gf
		a6 = al
		a7 = lg
		goto d
	}
	gg = base.B2i32(al <= D)
	if al <= D {
		a5 = gf
		a6 = al
		a7 = gg
		goto d
	}
	lh = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	gj = al
	gk = gg
	gl = lh
	goto cG
bb:
	m.StepsLeft = b - 1
	ll = Fn2972(m, ak, bX)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		f = c
		g = a3
		h = bW
		i = bX
		j = D
		k = X
		l = bY
		n = ak
		o = bZ
		p = T
		q = b0
		r = W
		s = ai
		t = aj
		u = d
		v = 13
		goto a
	}
	dx = ll
	goto bc
bd:
	gm = a3 + 4
	dy = bW - 1
	if dy != 0 {
		a3 = gm
		bW = dy
		ga = dx
		gb = bY
		gc = bZ
		gd = b0
		goto a8
	}
	gn = gm
	gp = dy
	goto be
bg:
	m.StepsLeft = b - 1
	lp = Fn2972(m, X, ak)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		f = c
		g = dz
		h = b1
		i = b2
		j = D
		k = X
		l = b3
		n = ak
		o = b4
		p = T
		q = b5
		r = W
		s = ai
		t = aj
		u = d
		v = 14
		goto a
	}
	dA = lp
	goto bh
bi:
	fZ = dA
	f0 = b1
	du = b2
	D = D + 1
	aZ = b3
	bR = ak
	a0 = b4
	a1 = b5
	dv = aj
	goto aV
bk:
	lt = *(*int32)(unsafe.Add(a, _consts[4]))
	if Y == 0 {
		goto r
	}
	if Y&3 != 0 {
		goto r
	}
	a8 = Y + 4
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if b6 == 0 {
		goto cH
	}
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if lu&8220 != 0 {
		goto cI
	}
	gt = b6
cJ:
	dN = gt
cK:
	*(*int32)(unsafe.Add(a, uint32(E))) = dN
	dO = dN
	b7 = lt
	goto bl
r:
	switch Y {
	case 0:
		a8 = 18728596
		goto e
	default:
	case 2:
		goto cL
	case 6:
		goto cM
	}
	if Y&1 != 0 {
		goto cN
	}
	gr = 18730076
cO:
	a8 = gr
	goto e
cM:
	a8 = 18728592
	goto e
cL:
	a8 = 18728588
	goto e
cN:
	gr = 18728524
	goto cO
cH:
	dN = 0
	goto cK
cI:
	gs = b6
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(gs+20)))
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if lv&8220 != 0 {
		gs = dM
		goto cP
	}
	gt = dM
	goto cJ
bm:
	m.StepsLeft = b - 1
	Fn3887(m, b7, 16962671, E)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		f = dO
		g = b7
		h = dB
		i = Y
		j = dC
		k = dD
		l = dE
		n = dF
		o = dG
		p = dH
		q = dI
		r = dJ
		s = dK
		t = dL
		u = d
		v = 15
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	ba = gu
	goto br
bs:
	if ba == 0 {
		goto cQ
	}
	if 1073741824 <= uint32(N) {
		hm = ba
		hn = b8
		ho = b9
		hp = a9
		eo = ca
		hq = cb
		hr = cc
		hs = cd
		ht = ce
		hu = cf
		hv = cg
		hw = ch
		hx = d
		goto bF
	}
	ci = E + 12
	cj = N << 2
	goto bt
cQ:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	gv = a9 - (N<<2+15)&-16
	m.G0 = gv
	gI = ba
	gJ = b8
	Z = gv
	goto bw
bu:
	bb = 0
	lC = m.G1
	if lC == 2 {
		goto cR
	}
	dP = ci
	bc = cj
	dQ = 1
	gw = bb
	gx = bb
	ck = bb
	cl = bb
cS:
	lO = m.G1
	if lO == 2 {
		goto cT
	}
	cm = bb
cU:
	lV = m.G1
	if lV == 0 {
		goto cV
	}
	cn = gw
	co = gx
cW:
	lX = m.G1
	if lX == 0 {
		goto cX
	}
	cp = dP
cY:
	lZ = m.G1
	gz = 0
	if base.B2i32(lZ == gz)|base.B2i32(cm == gz) != 0 {
		goto cZ
	}
c0:
	l4 = m.G1
	if l4 == 0 {
		goto c1
	}
	bd = cp
c2:
	l5 = m.G1
	if l5 == 0 {
		goto c3
	}
	cq = cn
c4:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(cm == 1) != 0 {
		goto c5
	}
	az = cq
c6:
	l9 = m.G1
	if l9 == 0 {
		goto c7
	}
	dR = ck
	dS = cl
c8:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(cm == 2) != 0 {
		goto c9
	}
	dT = bd
da:
	me = m.G1
	if me == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mo = m.G1
	if mo == 1 {
		f = ay
		g = ci
		h = cj
		i = b9
		j = a9
		k = ca
		l = cb
		n = cc
		o = cd
		p = N
		q = ce
		r = cf
		s = cg
		t = ch
		u = d
		v = 16
		goto a
	}
	gH = gG
	goto bv
cR:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 28
	lG = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(an)))
	lI = *(*int32)(unsafe.Add(a, uint32(an)+8))
	lJ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	lK = *(*int32)(unsafe.Add(a, uint32(an)+16))
	lL = *(*int32)(unsafe.Add(a, uint32(an)+20))
	lM = *(*int32)(unsafe.Add(a, uint32(an)+24))
	lN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dP = lH
	bc = lN
	dQ = lI
	gw = lJ
	gx = lK
	ck = lL
	cl = lM
	goto cS
h:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = dY
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dU
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = dX
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 28
	gG = 0
	goto s
cT:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 4
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	cm = lU
	goto cU
cV:
	lW = m.G0
	gy = lW - 16
	m.G0 = gy
	cn = base.B2i32(0 <= bc)
	co = gy
	goto cW
cX:
	if cn != 0 {
		bd = dP
		goto c2
	}
	lY = *(*int32)(unsafe.Add(a, _consts[47]))
	cp = lY
	goto cY
cZ:
	gA = 0
	m.StepsLeft = b - 1
	Fn3887(m, cp, 16963171, gA)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		dU = cp
		dV = cn
		dW = ck
		dX = cl
		dY = gA
		goto h
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	gB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = gB
	cq = gB
	goto c4
c5:
	gC = 0
	m.StepsLeft = b - 1
	l7 = Fn4353(m, cq, gC, 32794, 1610612736, gC, 16)
	a = m.M
	b = m.StepsLeft
	gD = 1
	l8 = m.G1
	if l8 == gD {
		dU = bd
		dV = cq
		dW = ck
		dX = cl
		dY = gD
		goto h
	}
	az = l7
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	gE = az + 12
	ma = 0
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(ma)
	gF = az + 4
	*(*int64)(unsafe.Add(a, uint32(gF))) = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = az
	dR = gE
	dS = gF
	goto c8
c9:
	m.StepsLeft = b - 1
	mc = Fn4485(m, bc)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		dU = bd
		dV = az
		dW = dR
		dX = dS
		dY = 2
		goto h
	}
	dT = mc
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(az+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(dQ)
	m.G0 = co + 16
	gG = dT
	goto s
bx:
	gK = 0
	gL = gK
	cr = Z + 4
	be = A + 12
	cs = base.B2i32(ay <= gK)
	ct = A + 20
	goto by
bA:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d3&8192 == 0 {
		goto dc
	}
	if O < int32(uint32(d3)>>15)&127 {
		d5 = be
		goto t
	}
dd:
	mt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if mt == 0 {
		cE = Z
		goto g
	}
	d4 = E + 12
	mu = *(*int32)(unsafe.Add(a, uint32(d4)))
	if mu == 0 {
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d4)))
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(d4))) = gQ
	if gP == gQ {
		goto u
	}
	gR = gP + 4
	mv = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int64)(unsafe.Add(a, uint32(gR))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, mv)
	a = m.M
	b = m.StepsLeft
u:
	cE = Z
	goto g
t:
	d6 = O << 2
	mw = *(*int32)(unsafe.Add(a, uint32(d6+d5)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = mw
	if cs == 0 {
		goto de
	}
	g0 = d5
	g1 = dZ
	g2 = d3
	g3 = d0
	g4 = d1
	g5 = d2
df:
	cu = g0
	cv = g1
	cw = g2
	cx = g3
	cy = g4
	cz = g5
	cA = d6
	goto bB
dc:
	mr = *(*int32)(unsafe.Add(a, uint32(be)))
	if mr <= O {
		goto dd
	}
	ms = *(*int32)(unsafe.Add(a, uint32(ct)))
	d5 = ms
	goto t
de:
	d7 = ar
	d8 = cr
	gS = ay
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d7)))
	gT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gT&8192 == 0 {
		goto dh
	}
	gU = 2
	bg = int32(uint32(gT)>>15) & 127
	if bg == 0 {
		ap = gU
		aB = bg
		goto b
	}
	if uint32(bg) <= uint32(O) {
		ap = gU
		aB = bg
		goto b
	}
	gV = bg
	gW = bf + 12
di:
	my = *(*int32)(unsafe.Add(a, uint32(gW+d6)))
	ap = my
	aB = gV
b:
	*(*int32)(unsafe.Add(a, uint32(d8))) = ap
	gX = 4
	gY = d7 + gX
	gZ = d8 + gX
	ea = gS - 1
	if ea != 0 {
		d7 = gY
		d8 = gZ
		gS = ea
		goto dg
	}
	g0 = gY
	g1 = ap
	g2 = gZ
	g3 = bf
	g4 = aB
	g5 = ea
	goto df
dh:
	d9 = 2
	aA = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	if aA == 0 {
		ap = d9
		aB = aA
		goto b
	}
	if O < 0 {
		ap = d9
		aB = aA
		goto b
	}
	if aA <= O {
		ap = d9
		aB = aA
		goto b
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bf+20)))
	gV = aA
	gW = mx
	goto di
bC:
	aq = 0
	mA = m.G1
	if mA == 2 {
		goto dj
	}
	eb = N
	ec = Z
	g6 = aq
	g7 = aq
	g8 = aq
dk:
	mK = m.G1
	if mK == 2 {
		goto dl
	}
	ed = aq
dm:
	mR = m.G1
	if mR == 0 {
		goto dn
	}
	hd = aq
	aC = g6
	eg = g7
	eh = aq
	ei = g8
	he = aq
do:
	mU = m.G1
	if mU == 0 {
		goto dp
	}
	em = aC
dq:
	mW = m.G1
	hh = 0
	if base.B2i32(mW == hh)|base.B2i32(ed == hh) != 0 {
		goto dr
	}
ds:
	mY = m.G1
	if mY == 0 {
		goto dt
	}
	en = em
du:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(ed == 1) != 0 {
		goto dv
	}
dw:
	m2 = m.G1
	if m2 == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nc = m.G1
	if nc == 1 {
		f = ay
		g = cu
		h = cv
		i = cw
		j = O
		k = Z
		l = cx
		n = cy
		o = cz
		p = N
		q = cr
		r = be
		s = cs
		t = cA
		u = ct
		v = 17
		goto a
	}
	goto bD
dj:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 20
	mE = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(bh)))
	mG = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	eb = mF
	ec = mG
	g6 = mH
	g7 = mJ
	g8 = mI
	goto dk
w:
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = hl
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 4
	m8 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = eb
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = hk
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ei
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = eg
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 20
	goto v
dl:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	ed = mQ
	goto dm
dn:
	mS = m.G0
	g9 = 16
	ee = mS - g9
	m.G0 = ee
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = ef
	mT = *(*int32)(unsafe.Add(a, uint32(ef+8)))
	ha = *(*int32)(unsafe.Add(a, uint32(mT+g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = hb & 2147418113
	hd = base.B2i32(hc == 858980353)
	aC = ha
	eg = ef
	eh = hc
	ei = ee
	he = hb
	goto do
dp:
	if hd != 0 {
		bi = aC
		goto f
	}
	if eh == 1145307137 {
		bi = aC
		goto f
	}
	if he&2 == 0 {
		goto dy
	}
	cB = aC
	ek = eh
dz:
	if ek == 858980353 {
		bi = cB
		goto f
	}
	if ek == 1145307137 {
		bi = cB
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(cB-4)))
	if el != 0 {
		en = el
		goto du
	}
	bi = el
f:
	em = bi
	goto dq
dy:
	hf = aC
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = *(*int32)(unsafe.Add(a, uint32(hf-4)))
	ej = mV & -4
	hg = *(*int32)(unsafe.Add(a, uint32(ej)))
	if hg&2 == 0 {
		hf = ej
		goto dA
	}
	cB = ej
	ek = hg & 2147418113
	goto dz
dr:
	hi = 0
	m.StepsLeft = b - 1
	Fn8505(m, 16844658, 2, hi)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		hk = em
		hl = hi
		goto w
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	cC = 0
	m.StepsLeft = b - 1
	m0 = Fn8667(m, eg, en, eb, ec, cC, cC, cC, cC)
	a = m.M
	b = m.StepsLeft
	hj = 1
	m1 = m.G1
	if m1 == hj {
		hk = en
		hl = hj
		goto w
	}
	goto dw
dx:
	m.G0 = ei + 16
	goto v
bE:
	gM = cu
	dZ = cv
	gN = cw
	O = O + 1
	d0 = cx
	d1 = cy
	d2 = cz
	gO = cA
	goto bz
bG:
	hy = 0
	nf = m.G1
	if nf == 2 {
		goto dB
	}
	ep = N
	hA = hy
dC:
	nm = m.G1
	if nm == 2 {
		goto dD
	}
	hB = hy
dE:
	nt = m.G1
	if nt == 0 {
		goto dF
	}
	eq = ep
	er = hA
dG:
	nw = m.G1
	hC = 0
	if base.B2i32(nw == hC)|base.B2i32(hB == hC) != 0 {
		goto dH
	}
dI:
	ny = m.G1
	if ny == 0 {
		goto dJ
	}
dK:
	nI = m.G1
	if nI == 1 {
		f = ay
		g = hm
		h = hn
		i = ho
		j = hp
		k = eo
		l = hq
		n = hr
		o = hs
		p = N
		q = ht
		r = hu
		s = hv
		t = hw
		u = hx
		v = 18
		goto a
	}
	goto bH
dB:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 8
	nj = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(hz)))
	nl = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	ep = nk
	hA = nl
	goto dC
dL:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = 0
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = eq
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = er
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 8
	goto dK
dD:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	hB = ns
	goto dE
dF:
	nu = m.G0
	cD = nu - 16
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD))) = ep
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = 4
	nv = *(*int32)(unsafe.Add(a, _consts[47]))
	eq = nv
	er = cD
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn3887(m, eq, 16956367, er)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		goto dL
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	hE = cE
	goto bK
bM:
	m.G0 = E + 16
	m.StepsLeft = b
	return hF
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, fg, fh, fi, fj, fk, f, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, aM, a8, c, r, ag, av int32
	var c5, c6, aN, aw, ax, bR, c7, a9, ay, aO, az, aA, aB, fE, fF, fG int32
	var fH, fI, fJ, fK, s, fL, fM, c8, ba, k, fN, bb, bS, bT, bU, c9 int32
	var da, db, fO, fP, bc, bd, aC, bV, bW, fQ, dc, fR, fS, dd, fT, bX int32
	var fU, fV, h, d, be, bY, bf, fW, de, fX, df, fY, fZ, f0, f1, bg int32
	var bh, i, f2, f3, f4, ah, f5, dg, f6, f7, dh, di, f8, bi, bZ, b0 int32
	var x, f9, b1, dj, dk, dl, dm, t, u, v, w, dn, b2, aD, n, ai int32
	var bj, o, ga, gb, b3, b4, gc, do, W, b5, b6, b7, dp, X, dq, dr int32
	var b8, bk, b9, gd, ge, ds, dt, du, ca, bl, aE, dv, cb, cc, dw, dx int32
	var gf, cd, ce, gg, Y, bm, bn, aP, cf, gh, gi, gj, aF, gk, dy, dz int32
	var cg, gl, gm, ch, ci, dA, cj, ck, cl, cm, cn, gn, aj, ak, al, am int32
	var an, ao, Z, ap, aq, ar, as, gp, dB, dC, aQ, aG, aa, aR, aS, co int32
	var aT, aU, aV, aW, gq, dD, cp, gr, bo, cq, cr, gs, dE, y, cs, ct int32
	var gt, dF, aH, cu, dG, dH, cv, cw, cx, gu, gv, dI, dJ, cy, dK, cz int32
	var dL, gw, gx, dM, dN, aX, dO, dP, dQ, cA, dR, dS, dT, bp, cB, gy int32
	var dU, dV, dW, dX, dY, cC, cD, cE, cF, cG, gz, gA, gB, ab, aY, aZ int32
	var e, l, z, at, p, a0, ac, ad, ae, gC, dZ, gD, bq, d0, d1, cH int32
	var d2, cI, aI, br, A, gE, d3, bs, gF, gG, gH, d4, gI, cJ, d5, aJ int32
	var aK, d6, cK, d7, d8, d9, ea, cL, bt, eb, ec, ed, ee, cM, cN, ef int32
	var eg, eh, cO, cP, ei, ej, au, ek, el, em, en, bu, cQ, bv, eo, ep int32
	var eq, er, bw, es, et, eu, ev, ew, ex, cR, bx, a1, by, aL, gJ, gK int32
	var gL, gM, bz, bA, bB, cS, bC, ey, ez, a2, eA, gN, eB, eC, eD, eE int32
	var eF, cT, eG, eH, eI, eJ, eK, eL, bD, bE, bF, bG, a3, a4, gO, cU int32
	var eM, cV, cW, gP, eN, bH, eO, gQ, bI, bJ, bK, a5, a6, bL, gR, gS int32
	var gT, bM, bN, gU, eP, cX, cY, cZ, bO, c0, eQ, eR, c1, gV, gW, gX int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, gY, gZ, g0, g1, g2, g3, g, g4, g5, g6 int32
	var c2, g7, U, q, eS, g8, eT, g9, ha, eU, bP, hb, hc, eV, hd, he int64
	var eW, hf, eX, eY, eZ, hg, e0, hh, e1, e2, hi, e3, hj, hk, e4, bQ int64
	var hl, hm, e5, hn, ho, e6, hp, c3, e7, e8, hq, e9, hr, fa, fb, af int64
	var fc, fd, fe, hs, c4, ht, ff, hu, hv, a7, V int64
	j = 0
	c2 = 0
	fg = m.G1
	if fg == 2 {
		goto p
	}
	aM = l0
	a8 = l1
	c = l2
	r = l3
	ag = l4
	av = l5
	c5 = j
	c6 = j
	aN = j
	aw = j
	ax = j
	bR = j
	c7 = j
	a9 = j
	ay = j
	aO = j
	az = j
	aA = j
	aB = j
	U = c2
q:
	fE = m.G1
	if fE == 2 {
		goto r
	}
	s = j
s:
	fL = m.G1
	if fL == 0 {
		goto t
	}
	ba = c6
	k = c7
u:
	fN = m.G1
	if fN == 0 {
		goto v
	}
	bc = aM
	bd = a8
	aC = c5
	bV = ba
	bW = bR
w:
	fQ = m.G1
	dc = 0
	if base.B2i32(fQ == dc)|base.B2i32(s == dc) != 0 {
		goto x
	}
	dd = bc
y:
	fT = m.G1
	if fT == 0 {
		goto z
	}
	h = dd
	d = bd
	be = aC
	bY = bV
	bf = bW
A:
	fW = m.G1
	if ag != 0 {
		goto B
	}
	de = 1
C:
	if de != 0 {
		goto D
	}
E:
	f0 = m.G1
	if f0 == 0 {
		goto F
	}
	bg = ag
	bh = bY
	i = a9
G:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
	ah = be
I:
	f5 = m.G1
	if f5 == 0 {
		goto J
	}
	bi = bg
	bZ = bh
	b0 = aN
	x = aO
K:
	f9 = m.G1
	if f9 == 0 {
		goto L
	}
	dl = bi
	dm = bf
	t = ay
	u = az
	v = aA
	w = aB
M:
	dn = dl
	b2 = ah
	aD = bZ
	n = b0
	ai = aw
	bj = ax
	o = dm
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = m.G1
	if ga == 0 {
		goto O
	}
	Y = dn
	bm = b2
	bn = aD
	aP = ai
	cf = bj
P:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(s == 3) != 0 {
		goto Q
	}
	aF = bm
R:
	gk = m.G1
	if gk == 0 {
		goto S
	}
	cj = aF
	ck = bn
	cl = n
	cm = cf
	cn = o
T:
	gn = m.G1
	if gn == 0 {
		dC = Y
		aQ = cj
		aG = ck
		aa = cl
		aR = aP
		aS = cm
		co = cn
		aT = t
		aU = u
		aV = v
		aW = w
		goto U
	}
	aj = Y
	ak = cj
	al = ck
	am = cl
	an = aP
	ao = cm
	Z = cn
	ap = t
	aq = u
	ar = v
	as = w
b:
	gp = m.G1
	if Z != 0 {
		goto V
	}
	dB = 1
W:
	if dB == 0 {
		ab = r
		aY = aj
		aZ = ak
		e = al
		l = am
		z = an
		at = ao
		p = Z
		a0 = ap
		ac = aq
		ad = ar
		ae = as
		goto d
	}
	dC = aj
	aQ = ak
	aG = al
	aa = am
	aR = an
	aS = ao
	co = Z
	aT = ap
	aU = aq
	aV = ar
	aW = as
U:
	gq = m.G1
	if gq == 0 {
		goto X
	}
	cC = r
	cD = dC
	cE = aQ
	cF = aG
	cG = co
Y:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(s == 4) != 0 {
		goto Z
	}
aa:
	gB = m.G1
	if gB == 0 {
		goto c
	}
	ab = cC
	aY = cD
	aZ = cE
	e = cF
	l = aa
	z = aR
	at = aS
	p = cG
	a0 = aT
	ac = aU
	ad = aV
	ae = aW
d:
	gC = m.G1
	if gC == 0 {
		goto ab
	}
	cI = aY
	aI = aZ
	br = at
	A = a0
ac:
	gE = m.G1
	if gE == 0 {
		goto ad
	}
	bs = cI
ae:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(s == 5) != 0 {
		goto af
	}
ag:
	gH = m.G1
	if gH == 0 {
		bD = bs
		bE = aI
		bF = l
		bG = z
		a3 = br
		a4 = i
		a7 = U
		goto e
	}
	d4 = bs
ah:
	gI = m.G1
	if gI == 0 {
		goto ai
	}
	cR = d4
	bx = aI
	a1 = l
	by = z
	aL = br
	af = U
aj:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(s == 6) != 0 {
		goto ak
	}
al:
	gL = m.G1
	if gL == 0 {
		goto am
	}
	eG = cR
	eH = bx
	eI = a1
	eJ = by
	eK = aL
	eL = i
an:
	bD = eG
	bE = eH
	bF = eI
	bG = eJ
	a3 = eK
	a4 = eL
	a7 = af
e:
	gO = m.G1
	if gO == 0 {
		goto ao
	}
	bI = c
	bJ = ab
	bK = bD
	a5 = bE
	a6 = bF
	bL = bG
ap:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(s == 7) != 0 {
		goto aq
	}
ar:
	gT = m.G1
	if gT == 0 {
		goto as
	}
	c0 = bI
	eQ = a5
	eR = e
	c1 = a6
at:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(s == 8) != 0 {
		goto au
	}
c:
	gX = m.G1
	if gX == 0 {
		goto av
	}
aw:
	m.StepsLeft = b
	return
p:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 84
	fk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	fm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ft = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+40))
	g7 = *(*int64)(unsafe.Add(a, uint32(f)+44))
	fv = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	fx = *(*int32)(unsafe.Add(a, uint32(f)+60))
	fy = *(*int32)(unsafe.Add(a, uint32(f)+64))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+68))
	fA = *(*int32)(unsafe.Add(a, uint32(f)+72))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+76))
	fC = *(*int32)(unsafe.Add(a, uint32(f)+80))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = fl
	a8 = fD
	c = fm
	r = fn
	ag = fo
	av = fp
	c5 = fq
	c6 = fr
	aN = fs
	aw = ft
	ax = fu
	bR = fv
	c7 = fw
	a9 = fx
	ay = fy
	aO = fz
	az = fA
	aA = fB
	aB = fC
	U = g7
	goto q
a:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = T
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = S
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 84
	m.StepsLeft = b
	return
r:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	s = fK
	goto s
t:
	fM = m.G0
	c8 = fM - 16
	m.G0 = c8
	ba = base.B2i32(c == 0)
	k = c8
	goto u
v:
	if ba == 0 {
		goto ax
	}
	c9 = ba
	da = bR
ay:
	db = aM + 24
	fO = *(*int32)(unsafe.Add(a, uint32(db)))
	if fO == 0 {
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	bc = fP
	bd = k + 8
	aC = db
	bV = c9
	bW = da
	goto w
ax:
	bb = c<<2 + a8 - 4
	bS = c
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bT != 0 {
		h = aM
		d = a8
		be = bb
		bY = bS
		bf = bT
		goto A
	}
	bU = bS - 1
	if bU != 0 {
		bb = bb - 4
		bS = bU
		goto az
	}
	c9 = bU
	da = bT
	goto ay
x:
	m.StepsLeft = b - 1
	fR = Fn3179(m, bc, ag, bd)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		B = bc
		C = bd
		D = c
		E = r
		F = ag
		G = aC
		H = bV
		I = aN
		J = aw
		K = ax
		L = bW
		N = a9
		O = ay
		P = aO
		Q = az
		R = aA
		S = aB
		V = U
		T = 0
		goto a
	}
	dd = fR
	goto y
z:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bX != 0 {
		goto aA
	}
aB:
	fV = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bX + fV
	goto c
aA:
	fU = *(*int32)(unsafe.Add(a, uint32(aC)))
	base.MemoryFill(m, fU, int32(48), bX)
	goto aB
B:
	de = fW
	goto C
D:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(s == 1) != 0 {
		goto aC
	}
aD:
	fZ = m.G1
	if fZ == 0 {
		goto c
	}
	goto E
aC:
	m.StepsLeft = b - 1
	Fn3247(m, h, d, c, av)
	a = m.M
	b = m.StepsLeft
	df = 1
	fY = m.G1
	if fY == df {
		B = h
		C = d
		D = c
		E = r
		F = ag
		G = be
		H = bY
		I = aN
		J = aw
		K = ax
		L = bf
		N = a9
		O = ay
		P = aO
		Q = az
		R = aA
		S = aB
		V = U
		T = df
		goto a
	}
	goto aD
F:
	f1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bg = k + 12
	bh = f1
	i = ag - 1
	goto G
H:
	m.StepsLeft = b - 1
	f3 = Fn3179(m, bh, i, bg)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		B = h
		C = d
		D = c
		E = r
		F = bg
		G = be
		H = bh
		I = aN
		J = aw
		K = ax
		L = bf
		N = i
		O = ay
		P = aO
		Q = az
		R = aA
		S = aB
		V = U
		T = 2
		goto a
	}
	ah = f3
	goto I
J:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dg&16384 != 0 {
		goto aE
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	dh = f6
	di = f7
aF:
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = base.B2i32(0 < i)
	bZ = di
	b0 = dh
	x = f8
	goto K
aE:
	dh = ah + 12
	di = int32(uint32(dg)>>15) & 511
	goto aF
L:
	if bi != 0 {
		b1 = 4
		dj = c << 2
		dk = dj - b1
		dl = dj
		dm = i
		t = h + b1
		u = d - b1
		v = dk
		w = dk + d
		goto M
	}
	aj = bi
	ak = ah
	al = bZ
	am = b0
	an = aw
	ao = ax
	Z = i
	ap = ay
	aq = az
	ar = aA
	as = aB
	goto b
O:
	if uint32(c) < uint32(aD) {
		cd = ai
		ce = bj
		goto f
	}
	gb = base.B2i32(c != aD)
	if c != aD {
		ab = r
		aY = gb
		aZ = b2
		e = aD
		l = n
		z = ai
		at = bj
		p = o
		a0 = t
		ac = u
		ad = v
		ae = w
		goto d
	}
	b3 = w
	b4 = c
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b3)))
	if gc != 0 {
		W = b4
		goto aH
	}
	do = b4 - 1
	if do != 0 {
		b3 = b3 - 4
		b4 = do
		goto aG
	}
	W = 0
aH:
	b5 = c
	b6 = n + v
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != 0 {
		X = b5
		goto aJ
	}
	dp = b5 - 1
	if dp != 0 {
		b5 = dp
		b6 = b6 - 4
		goto aI
	}
	X = 0
aJ:
	if uint32(W) < uint32(X) {
		cd = ai
		ce = b7
		goto f
	}
	dq = base.B2i32(uint32(W) <= uint32(X))
	if dq == 0 {
		goto aK
	}
	if W == 0 {
		goto aL
	}
	dr = 2
	b8 = u + W<<(uint(dr)%32)
	bk = X<<(uint(dr)%32) + n - 4
	b9 = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b8)))
	ge = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gd != ge {
		bl = bk
		aE = b9
		goto h
	}
	ds = 4
	dt = b8 - ds
	du = bk - ds
	ca = b9 + 1
	if ca != W {
		b8 = dt
		bk = du
		b9 = ca
		goto aM
	}
	aj = X
	ak = dt
	al = c
	am = n
	an = du
	ao = ca
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
f:
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = o - 1
	bm = k + 12
	bn = gg
	aP = cd
	cf = ce
	goto P
aK:
	aj = X
	ak = dq
	al = c
	am = n
	an = ai
	ao = b7
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
h:
	dv = base.B2i32(W != aE)
	if dv == 0 {
		goto aN
	}
	cb = 2
	cc = (aE ^ -1) << (uint(cb) % 32)
	dw = *(*int32)(unsafe.Add(a, uint32(cc+(W<<(uint(cb)%32)+d))))
	dx = *(*int32)(unsafe.Add(a, uint32(cc+(n+X<<(uint(cb)%32)))))
	gf = base.B2i32(uint32(dw) < uint32(dx))
	if uint32(dw) < uint32(dx) {
		cd = bl
		ce = aE
		goto f
	}
	aj = gf
	ak = cc
	al = c
	am = n
	an = bl
	ao = aE
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
aL:
	bl = ai
	aE = 0
	goto h
aN:
	aj = X
	ak = dv
	al = c
	am = n
	an = bl
	ao = aE
	Z = o
	ap = t
	aq = u
	ar = v
	as = w
	goto b
Q:
	m.StepsLeft = b - 1
	gi = Fn3179(m, bn, Y, bm)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		B = h
		C = d
		D = c
		E = r
		F = Y
		G = bm
		H = bn
		I = n
		J = aP
		K = cf
		L = o
		N = i
		O = t
		P = x
		Q = u
		R = v
		S = w
		V = U
		T = 3
		goto a
	}
	aF = gi
	goto R
S:
	dy = *(*int32)(unsafe.Add(a, uint32(aF)))
	dz = 0
	cg = base.B2i32(dy&16384 == dz)
	if cg == dz {
		goto aO
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	gm = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ch = gl
	ci = gm
aP:
	dA = base.B2i32(1 < o)
	if 1 < o {
		dn = Y
		b2 = dA
		aD = ci
		n = ch
		ai = aP
		bj = cg
		o = Y
		goto N
	}
	cj = dA
	ck = ci
	cl = ch
	cm = cg
	cn = Y
	goto T
aO:
	ch = aF + 12
	ci = int32(uint32(dy)>>15) & 511
	goto aP
V:
	dB = gp
	goto W
X:
	dD = base.B2i32(uint32(c) < uint32(aG))
	if dD == 0 {
		goto aQ
	}
	dP = dD
	dQ = co
aR:
	cA = *(*int32)(unsafe.Add(a, uint32(h+24)))
	dR = 0
	dS = base.B2i32(cA == dR)
	if dS == dR {
		goto aS
	}
	dV = dS
	dW = dP
	dX = aQ
	dY = cA
aT:
	cC = dV
	cD = dW
	cE = dX
	cF = dY
	cG = dQ
	goto Y
aQ:
	cp = 0
	gr = base.B2i32(c != aG)
	if c != aG {
		ab = r
		aY = gr
		aZ = aQ
		e = aG
		l = aa
		z = aR
		at = aS
		p = cp
		a0 = aT
		ac = aU
		ad = aV
		ae = aW
		goto d
	}
	bo = 0
	if c == bo {
		y = bo
		goto i
	}
	cq = c<<2 + d - 4
	cr = c
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cq)))
	if gs != 0 {
		y = cr
		goto i
	}
	dE = cr - 1
	if dE != 0 {
		cq = cq - 4
		cr = dE
		goto aU
	}
	y = 0
i:
	if c == 0 {
		aH = bo
		goto j
	}
	cs = c
	ct = c<<2 + aa - 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ct)))
	if gt != 0 {
		goto aW
	}
	dF = cs - 1
	if dF != 0 {
		cs = dF
		ct = ct - 4
		goto aV
	}
	aH = bo
j:
	if uint32(y) < uint32(aH) {
		aX = -1
		goto g
	}
	if uint32(aH) < uint32(y) {
		aX = 1
		goto g
	}
	cu = 0
	if y == cu {
		cy = cu
		goto k
	}
	dG = 2
	dH = 4
	cv = aH<<(uint(dG)%32) + aa - dH
	cw = y<<(uint(dG)%32) + d - dH
	cx = cu
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cw)))
	gv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if gu != gv {
		cy = cx
		goto k
	}
	dI = 4
	dJ = cx + 1
	if y != dJ {
		cv = cv - dI
		cw = cw - dI
		cx = dJ
		goto aX
	}
	aX = 0
g:
	dO = base.B2i32(0 <= aX)
	if 0 <= aX {
		ab = r
		aY = dO
		aZ = aQ
		e = c
		l = aa
		z = aR
		at = aS
		p = cp
		a0 = aT
		ac = aU
		ad = aV
		ae = aW
		goto d
	}
	dP = dO
	dQ = cp
	goto aR
aW:
	aH = cs
	goto j
k:
	if cy != y {
		goto aY
	}
	dN = 0
aZ:
	aX = dN
	goto g
aY:
	dK = -1
	cz = 2
	dL = (cy ^ dK) << (uint(cz) % 32)
	gw = *(*int32)(unsafe.Add(a, uint32(dL+(d+y<<(uint(cz)%32)))))
	gx = *(*int32)(unsafe.Add(a, uint32(aa+aH<<(uint(cz)%32)+dL)))
	if uint32(gw) < uint32(gx) {
		goto a0
	}
	dM = 1
a1:
	dN = dM
	goto aZ
a0:
	dM = dK
	goto a1
aS:
	dT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bp = x<<1 - dT
	if bp != 0 {
		goto a2
	}
a3:
	cB = h + 24
	gy = *(*int32)(unsafe.Add(a, uint32(cB)))
	dU = bp + gy
	*(*int32)(unsafe.Add(a, uint32(cB))) = dU
	dV = dU
	dW = dT
	dX = bp
	dY = cB
	goto aT
a2:
	base.MemoryFill(m, cA, int32(48), bp)
	goto a3
Z:
	m.StepsLeft = b - 1
	Fn3247(m, h, d, c, av)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		B = h
		C = d
		D = c
		E = cC
		F = cD
		G = cE
		H = cF
		I = aa
		J = aR
		K = aS
		L = cG
		N = i
		O = aT
		P = x
		Q = aU
		R = aV
		S = aW
		V = U
		T = 4
		goto a
	}
	goto aa
ab:
	if p == i {
		cH = at
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if dZ == 0 {
		cH = at
		goto l
	}
	gD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bq = (x - gD) << 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bq
	if bq != 0 {
		goto a4
	}
a5:
	d0 = h + 24
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1 + bq
	cH = d1
l:
	d2 = *(*int32)(unsafe.Add(a, uint32(l+e<<2-4)))
	cI = d2
	aI = base.I32_clz(d2)
	br = cH
	A = c + 1
	goto ac
a4:
	base.MemoryFill(m, dZ, int32(48), bq)
	goto a5
ad:
	if aI != 0 {
		d4 = cI
		goto ah
	}
	d3 = c<<2 + d
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	bs = d3
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3156(m, d, A, l, e)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		B = h
		C = d
		D = c
		E = ab
		F = bs
		G = aI
		H = e
		I = l
		J = z
		K = br
		L = p
		N = i
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		V = U
		T = 5
		goto a
	}
	goto ag
ai:
	cJ = A<<2 + d
	q = base.I64_extend_i32_u(aI)
	if e == 0 {
		cO = l
		cP = z
		goto m
	}
	d5 = e & 3
	if uint32(e) < 4 {
		goto a6
	}
	aJ = cJ
	aK = l
	d6 = e & -4
	eS = c2
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(aK))))
	eT = g8 << (uint(q) % 64)
	g9 = eT | eS
	*(*uint32)(unsafe.Add(a, uint32(aJ))) = uint32(g9)
	cK = 4
	ha = int64(*(*uint32)(unsafe.Add(a, uint32(aK+cK))))
	eU = ha << (uint(q) % 64)
	bP = 32
	hb = eU | int64(uint64(eT)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(aJ+cK))) = uint32(hb)
	d7 = 8
	hc = int64(*(*uint32)(unsafe.Add(a, uint32(aK+d7))))
	eV = hc << (uint(q) % 64)
	hd = eV | int64(uint64(eU)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(aJ+d7))) = uint32(hd)
	d8 = 12
	he = int64(*(*uint32)(unsafe.Add(a, uint32(aK+d8))))
	eW = he << (uint(q) % 64)
	hf = eW | int64(uint64(eV)>>(uint(bP)%64))
	*(*uint32)(unsafe.Add(a, uint32(aJ+d8))) = uint32(hf)
	d9 = 16
	ea = aJ + d9
	cL = aK + d9
	eX = int64(uint64(eW) >> (uint(bP) % 64))
	bt = d6 - cK
	if bt != 0 {
		aJ = ea
		aK = cL
		d6 = bt
		eS = eX
		goto a7
	}
	if d5 == 0 {
		cO = cL
		cP = bt
		goto m
	}
	eb = ea
	ec = cL
	ed = bt
	eY = eX
a8:
	ee = d5
	cM = eb
	cN = ec
	eZ = eY
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(cN))))
	e0 = hg << (uint(q) % 64)
	hh = e0 | eZ
	*(*uint32)(unsafe.Add(a, uint32(cM))) = uint32(hh)
	ef = 4
	eg = cN + ef
	eh = ee - 1
	if eh != 0 {
		ee = eh
		cM = cM + ef
		cN = eg
		eZ = int64(uint64(e0) >> 32)
		goto a9
	}
	cO = eg
	cP = ed
m:
	ei = 3
	ej = c & ei
	e1 = 0
	if uint32(ei) <= uint32(c-1) {
		goto ba
	}
	eo = d
	ep = cO
	eq = cP
	e7 = e1
bb:
	er = ej
	bw = eo
	e8 = e7
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int64(*(*uint32)(unsafe.Add(a, uint32(bw))))
	e9 = hq << (uint(q) % 64)
	hr = e9 | e8
	*(*uint32)(unsafe.Add(a, uint32(bw))) = uint32(hr)
	es = bw + 4
	fa = int64(uint64(e9) >> 32)
	et = er - 1
	if et != 0 {
		er = et
		bw = es
		e8 = fa
		goto bc
	}
	eu = es
	ev = ep
	ew = eq
	fb = fa
bd:
	ex = c<<2 + d
	*(*uint32)(unsafe.Add(a, uint32(ex))) = uint32(fb)
	cR = ex
	bx = eu
	a1 = ev
	by = ew
	aL = cJ
	af = q
	goto aj
a6:
	eb = cJ
	ec = l
	ed = z
	eY = c2
	goto a8
ba:
	au = d
	ek = c & -4
	e2 = e1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	e3 = hi << (uint(q) % 64)
	hj = e3 | e2
	*(*uint32)(unsafe.Add(a, uint32(au))) = uint32(hj)
	el = 4
	em = au + el
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(em))))
	e4 = hk << (uint(q) % 64)
	bQ = 32
	hl = e4 | int64(uint64(e3)>>(uint(bQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(em))) = uint32(hl)
	en = au + 8
	hm = int64(*(*uint32)(unsafe.Add(a, uint32(en))))
	e5 = hm << (uint(q) % 64)
	hn = e5 | int64(uint64(e4)>>(uint(bQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(en))) = uint32(hn)
	bu = au + 12
	ho = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	e6 = ho << (uint(q) % 64)
	hp = e6 | int64(uint64(e5)>>(uint(bQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(bu))) = uint32(hp)
	cQ = au + 16
	c3 = int64(uint64(e6) >> (uint(bQ) % 64))
	bv = ek - el
	if bv != 0 {
		au = cQ
		ek = bv
		e2 = c3
		goto be
	}
	if ej == 0 {
		eu = cQ
		ev = bv
		ew = bu
		fb = c3
		goto bd
	}
	eo = cQ
	ep = bv
	eq = bu
	e7 = c3
	goto bb
ak:
	m.StepsLeft = b - 1
	Fn3156(m, d, A, aL, e)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		B = h
		C = d
		D = c
		E = ab
		F = cR
		G = bx
		H = e
		I = a1
		J = by
		K = aL
		L = p
		N = i
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		V = af
		T = 6
		goto a
	}
	goto al
am:
	gM = base.B2i32(e == 0)
	if e == 0 {
		bD = gM
		bE = bx
		bF = a1
		bG = by
		a3 = aL
		a4 = i
		a7 = af
		goto e
	}
	bz = e<<2 + d
	if e == 1 {
		goto bf
	}
	bA = e & 1
	bB = e & -2
	cS = 0
	bC = e<<2 + d - 4
	fc = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = 32
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(bC))))
	hs = int64(uint64(fc<<(uint(fd)%64)|fe) >> (uint(af) % 64))
	*(*uint32)(unsafe.Add(a, uint32(bC))) = uint32(hs)
	ey = 2
	ez = bz + (cS^1073741822)<<(uint(ey)%32)
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(ez))))
	ht = int64(uint64(fe<<(uint(fd)%64)|c4) >> (uint(af) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ez))) = uint32(ht)
	a2 = cS + ey
	eA = base.B2i32(bB != a2)
	if bB != a2 {
		cS = a2
		bC = bC - 8
		fc = c4
		goto bg
	}
	gN = base.B2i32(bA == 0)
	if bA == 0 {
		bD = a2
		bE = gN
		bF = eA
		bG = bz
		a3 = bB
		a4 = bA
		a7 = af
		goto e
	}
	eB = a2
	eC = eA
	eD = bB
	eE = bA
	ff = c4
bh:
	eF = (eB ^ -1) << 2
	cT = bz + eF
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(cT))))
	hv = int64(uint64(hu|ff<<32) >> (uint(af) % 64))
	*(*uint32)(unsafe.Add(a, uint32(cT))) = uint32(hv)
	eG = eF
	eH = cT
	eI = eC
	eJ = bz
	eK = eD
	eL = eE
	goto an
bf:
	eB = 0
	eC = a1
	eD = aL
	eE = i
	ff = 0
	goto bh
ao:
	cU = 0
	eM = A - e
	if eM == cU {
		bH = cU
		goto n
	}
	cV = eM
	cW = c<<2 + d
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cW)))
	if gP != 0 {
		bH = cV
		goto n
	}
	eN = cV - 1
	if eN != 0 {
		cV = eN
		cW = cW - 4
		goto bi
	}
	bH = 0
n:
	eO = c + ab
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = eO - (bH + e)
	bJ = av + gQ
	bK = eO
	a5 = bH
	a6 = cU
	bL = e<<2 + d
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3186(m, h, bL, a5, bI, p, bJ)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		B = h
		C = d
		D = bI
		E = bJ
		F = bK
		G = a5
		H = e
		I = a6
		J = bL
		K = a3
		L = p
		N = a4
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		V = a7
		T = 7
		goto a
	}
	goto ar
as:
	if e == 0 {
		cY = a5
		cZ = e
		bO = a6
		goto o
	}
	bM = e<<2 + d - 4
	bN = e
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if gU != 0 {
		goto bk
	}
	eP = bM - 4
	cX = bN - 1
	if cX != 0 {
		bM = eP
		bN = cX
		goto bj
	}
	cY = eP
	cZ = cX
	bO = a6
o:
	c0 = bK - bO
	eQ = cY
	eR = cZ
	c1 = bO
	goto at
bk:
	cY = bM
	cZ = bN
	bO = bN
	goto o
au:
	m.StepsLeft = b - 1
	Fn3186(m, h, d, c1, c0, p, av)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		B = h
		C = d
		D = c0
		E = bJ
		F = bK
		G = eQ
		H = eR
		I = c1
		J = bL
		K = a3
		L = p
		N = a4
		O = A
		P = x
		Q = ac
		R = ad
		S = ae
		V = a7
		T = 8
		goto a
	}
	goto c
av:
	m.G0 = k + 16
	goto aw
}
func Fn5548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, do, dp, dq, dr, ds, r, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, c, S, N, O, bc, w, bd int32
	var u, be, A, az, aA, bX, bY, bZ, b0, b1, b2, dL, dM, dN, dO, dP int32
	var dQ, dR, d, dS, dT, b3, b4, b5, b6, b7, dU, b8, aB, bf, bg, F int32
	var bh, ag, dV, dW, bi, b9, ah, aC, aa, ca, cb, bj, dX, cc, dY, dZ int32
	var aD, d0, d1, cd, ce, cf, d2, cg, ab, ai, ch, bk, bl, aE, bm, d3 int32
	var ci, d4, aF, aG, P, d5, cj, ck, d6, Q, d7, bn, cl, cm, bo, bp int32
	var d8, d9, ac, ad, e, ea, eb, ec, B, ed, ee, C, t, ef, eg, eh int32
	var T, ei, cn, aH, aj, ej, bq, br, ek, el, em, co, en, cp, cq, bs int32
	var U, eo, bt, ep, eq, er, V, bu, es, et, eu, ev, aI, ew, ex, ey int32
	var cr, ez, eA, ak, bv, eB, cs, aJ, aK, ct, al, aL, aM, aN, cu, eC int32
	var eD, eE, cv, bw, bx, by, cw, aO, cx, aP, am, bz, x, W, y, bA int32
	var z, eF, cy, eG, cz, eH, aQ, an, ao, eI, cA, eJ, eK, eL, H, eM int32
	var eN, aR, aS, aT, cB, cC, cD, bB, X, Y, ap, eO, aU, eP, eQ, eR int32
	var G, eS, eT, bC, bD, eU, eV, aq, D, E, aV, eW, v, eX, cE, eY int32
	var eZ, ar, e0, e1, cF, bE, as, e2, cG, e3, e4, Z, e5, e6, e7, e8 int32
	var cH, e9, fa, ae, fb, bF, fc, fd, fe, ff, fg, fh, fi, fj, fk, bG int32
	var fl, fm, cI, fn, af, bH, fo, fp, fq, fr, bI, aW, bJ, aX, fs, bK int32
	var ft, fu, fv, fw, fx, aY, fy, fz, fA, fB, bL, aZ, cJ, cK, fC, fD int32
	var fE, fF, fG, fH, fI, cL, fJ, fK, bM, bN, a0, fL, cM, fM, fN, cN int32
	var fO, fP, cO, fQ, fR, fS, fT, fU, fV, a1, fW, fX, fY, cP, fZ, at int32
	var f0, cQ, a2, cR, cS, a3, au, cT, f1, f2, cU, bO, a4, I, f3, f4 int32
	var av, f5, cV, f6, f7, f8, J, f9, ga, cW, a5, cX, cY, a6, a7, gb int32
	var cZ, c0, c1, c2, c3, c4, c5, aw, bP, gc, gd, bQ, bR, a8, ge, gf int32
	var c6, ax, c7, gg, gh, gi, bS, gj, gk, bT, c8, gl, bU, bV, gm, c9 int32
	var gn, gp, gq, gr, gs, gt, gu, a9, gv, gw, gx, gy, gz, gA, gB, gC int32
	var da, db, gD, gE, dc, gF, gG, gH, gI, gJ, gK, dd, gL, gM, gN, gO int32
	var gP, de, gQ, R, gR, df, gS, gT, ay, gU, dg, gV, gW, gX, K, gY int32
	var gZ, dh, ba, di, dj, bb, bW, g0, g1, g2, g3, f, g, h, i, j int32
	var k, l, n, o, p, q, g4, g5, g6, g7, g8, g9, s, ha, hb, hc int32
	var hd, he, dk, hf, hg, dl, dm, dn int64
	L = 0
	do = m.G1
	if do == 2 {
		goto r
	}
	c = l0
	S = l1
	N = l2
	O = l3
	bc = l4
	w = l5
	bd = l6
	u = l7
	be = l8
	A = l9
	az = l10
	aA = l11
	bX = L
	bY = L
	bZ = L
	b0 = L
	b1 = L
	b2 = L
s:
	dL = m.G1
	if dL == 2 {
		goto t
	}
	d = L
u:
	dS = m.G1
	if dS == 0 {
		goto v
	}
	aB = bX
	bf = bY
	bg = bZ
	F = b0
	bh = b1
	ag = b2
w:
	dV = m.G1
	dW = m.G1
	if dW != 0 {
		goto x
	}
	if aB != 0 {
		ac = aB
		ad = bg
		e = bh
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(bi+104))) = u
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+84))))
	ah = bi
	aC = b9 & 30
	aa = b9
	ca = u & 3
y:
	if ca != 0 {
		goto z
	}
	cb = 1
A:
	bj = 0
	dX = m.G1
	if base.B2i32(dX == bj)|base.B2i32(d == bj) != 0 {
		goto B
	}
	cc = bj
C:
	if cc != 0 {
		goto D
	}
E:
	dZ = m.G1
	if dZ != 0 {
		goto F
	}
	aD = base.B2i32(aC == 0)
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	bl = ah
	aE = aD
	bm = aa
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
K:
	aF = bl
	aG = aE
	P = bm
d:
	d5 = m.G1
	if d5 == 0 {
		goto L
	}
	bo = aF
	bp = aG
M:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
O:
	ac = bo
	ad = bp
	e = P
c:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
	B = ac
Q:
	ed = m.G1
	if ed == 0 {
		goto R
	}
	C = S
	t = ad
S:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(d == 4) != 0 {
		goto T
	}
	T = O
U:
	ei = m.G1
	if ei == 0 {
		goto V
	}
	aH = N
	aj = F
W:
	ej = m.G1
	if ej == 0 {
		goto X
	}
	br = aH
Y:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 5) != 0 {
		goto Z
	}
aa:
	em = m.G1
	if em == 0 {
		goto ab
	}
	cp = br
	cq = aj
ac:
	bs = cp
	U = cq
h:
	eo = m.G1
	if eo == 0 {
		goto ad
	}
	V = bs
	bu = T
ae:
	es = m.G1
	if es == 0 {
		goto af
	}
ag:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
e:
	ev = m.G1
	if ev == 0 {
		goto ai
	}
	aP = C
	am = V
	bz = bu
	x = w
	W = u
	y = A
	bA = B
	z = U
aj:
	eF = m.G1
	if eF == 0 {
		goto ak
	}
	aQ = aP
	an = bz
	ao = bA
al:
	eI = m.G1
	if ao != 0 {
		goto am
	}
	cA = 1
an:
	if cA == 0 {
		bB = aQ
		X = am
		Y = an
		ap = ao
		goto i
	}
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 7) != 0 {
		goto ao
	}
	H = aQ
ap:
	eM = m.G1
	if eM == 0 {
		goto aq
	}
	cB = am
	cC = an
	cD = ao
ar:
	bB = H
	X = cB
	Y = cC
	ap = cD
i:
	eO = m.G1
	if eO != 0 {
		goto as
	}
	aU = ap + 4
at:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
	G = ap
av:
	eS = m.G1
	if eS == 0 {
		goto aw
	}
	bD = aU
ax:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(d == 9) != 0 {
		goto ay
	}
az:
	aq = bD
	D = X
	E = Y
	aV = G
f:
	eW = m.G1
	if eW != 0 {
		goto aA
	}
	v = c + 8
aB:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 10) != 0 {
		goto aC
	}
	ar = aq
aD:
	e0 = m.G1
	if e0 == 0 {
		goto aE
	}
	bE = ar
	as = W
aF:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 11) != 0 {
		goto aG
	}
	Z = bE
aH:
	e5 = m.G1
	if e5 == 0 {
		goto aI
	}
aJ:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 12) != 0 {
		goto aK
	}
	ae = Z
aL:
	fb = m.G1
	if fb == 0 {
		goto aM
	}
	bG = ae
aN:
	fl = m.G1
	if fl == 0 {
		goto aO
	}
	aW = bG
	bJ = as
	aX = v
aP:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 13) != 0 {
		goto aQ
	}
	at = aX
aR:
	f0 = m.G1
	if f0 == 0 {
		goto aS
	}
	cR = aW
	cS = bJ
aT:
	a3 = cR
	au = cS
	cT = at
aU:
	f1 = m.G1
	if f1 == 0 {
		goto aV
	}
	cU = cT
aW:
	bO = a3
	a4 = au
	I = cU
aX:
	f3 = m.G1
	if f3 == 0 {
		goto aY
	}
	av = bO
aZ:
	f5 = m.G1
	if av != 0 {
		goto a0
	}
	cV = 1
a1:
	if cV == 0 {
		a6 = av
		a7 = a4
		goto j
	}
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 14) != 0 {
		goto a2
	}
	J = a4
a3:
	f9 = m.G1
	if f9 == 0 {
		goto a4
	}
	cY = av
a5:
	a6 = cY
	a7 = J
j:
	gb = m.G1
	if gb == 0 {
		goto a6
	}
	c3 = a6
	c4 = a7
a7:
	c5 = c3
	aw = c4
	bP = I
a8:
	gc = m.G1
	if gc == 0 {
		goto a9
	}
	bQ = c5
	bR = aw
	a8 = bP
ba:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(d == 15) != 0 {
		goto bb
	}
bc:
	c6 = bQ
	ax = bR
	c7 = a8
bd:
	gg = m.G1
	if gg == 0 {
		goto be
	}
	bU = c6
	bV = c7
bf:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(d == 16) != 0 {
		goto bg
	}
	R = bV
bh:
	gR = m.G1
	if gR == 0 {
		goto bi
	}
	ay = bU
bj:
	gU = m.G1
	if ay != 0 {
		goto bk
	}
	dg = 1
bl:
	if dg == 0 {
		bb = ay
		bW = ax
		goto k
	}
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(d == 17) != 0 {
		goto bm
	}
	K = ax
bn:
	gY = m.G1
	if gY == 0 {
		goto bo
	}
	dj = ay
bp:
	bb = dj
	bW = K
k:
	g0 = m.G1
	if g0 == 0 {
		goto bq
	}
br:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(d == 18) != 0 {
		goto bs
	}
b:
	g3 = m.G1
	if g3 == 0 {
		goto bt
	}
bu:
	m.StepsLeft = b
	return
r:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 72
	ds = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	du = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(r)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(r)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+40))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+44))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+48))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+52))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+56))
	dI = *(*int32)(unsafe.Add(a, uint32(r)+60))
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+64))
	dK = *(*int32)(unsafe.Add(a, uint32(r)+68))
	c = dt
	S = du
	N = dv
	O = dw
	bc = dx
	w = dy
	bd = dz
	u = dA
	be = dB
	A = dC
	az = dD
	aA = dE
	bX = dF
	bY = dK
	bZ = dG
	b0 = dH
	b1 = dI
	b2 = dJ
	goto s
a:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = q
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bd
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = bf
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 72
	m.StepsLeft = b
	return
t:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	d = dR
	goto u
v:
	dT = m.G0
	b3 = dT - 16
	m.G0 = b3
	b4 = A & 31
	b5 = c + 4
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = b6 + 84
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	b8 = b4 | dU&224
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(b8)
	aB = base.B2i32(u == 0)
	bf = b6
	bg = b8
	F = b5
	bh = b4
	ag = b3
	goto w
x:
	ah = aB
	aC = bg
	aa = bh
	ca = L
	goto y
z:
	cb = dV
	goto A
B:
	cc = cb
	goto C
D:
	m.StepsLeft = b - 1
	Fn4361(m, c, u)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = S
		g = N
		h = O
		i = w
		j = u
		k = A
		l = ah
		n = aC
		o = F
		p = aa
		q = 0
		goto a
	}
	goto E
F:
	aD = aC
	goto G
H:
	if aD == 0 {
		goto bv
	}
	cd = aD
bw:
	ce = ah + 108
	*(*int32)(unsafe.Add(a, uint32(ce))) = c
	aF = ce
	aG = cd
	P = aa
	goto d
bx:
	cf = *(*int32)(unsafe.Add(a, uint32(u+4)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(cf+86))))
	if d2&32 == 0 {
		goto by
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf+108)))
	ab = cg
	ai = base.B2i32(cg == 0)
bz:
	ch = ah + 108
	*(*int32)(unsafe.Add(a, uint32(ch))) = ab
	if ai != 0 {
		aF = ch
		aG = ab
		P = ai
		goto d
	}
	bk = ab & 3
	if bk != 0 {
		aF = bk
		aG = ab
		P = ai
		goto d
	}
	bl = bk
	aE = ab
	bm = ai
	goto I
bv:
	d1 = base.B2i32(aa&27 != 3)
	if aa&27 != 3 {
		goto bx
	}
	cd = d1
	goto bw
by:
	ab = u
	ai = 0
	goto bz
J:
	m.StepsLeft = b - 1
	Fn4361(m, c, aE)
	a = m.M
	b = m.StepsLeft
	ci = 1
	d4 = m.G1
	if d4 == ci {
		f = S
		g = N
		h = O
		i = w
		j = u
		k = A
		l = bl
		n = aE
		o = F
		p = bm
		q = ci
		goto a
	}
	goto K
L:
	cj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+108)))
	if c == ck {
		goto bA
	}
	Q = ck
bB:
	d7 = base.B2i32(Q == 0)
	if Q == 0 {
		ac = Q
		ad = d7
		e = P
		goto c
	}
	bn = base.B2i32(c == Q)
	if c == Q {
		ac = Q
		ad = bn
		e = P
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	cm = base.B2i32(cl&2 == 0)
	if cl&2 == 0 {
		ac = cm
		ad = bn
		e = P
		goto c
	}
	bo = cm
	bp = bn
	goto M
bA:
	d6 = *(*int32)(unsafe.Add(a, uint32(cj+104)))
	Q = d6
	goto bB
N:
	m.StepsLeft = b - 1
	Fn4371(m, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = S
		g = N
		h = O
		i = w
		j = u
		k = A
		l = bo
		n = bp
		o = F
		p = P
		q = 2
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	eb = Fn7416(m, S)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		f = S
		g = N
		h = O
		i = w
		j = u
		k = A
		l = ac
		n = ad
		o = F
		p = e
		q = 3
		goto a
	}
	B = eb
	goto Q
R:
	ee = *(*int32)(unsafe.Add(a, uint32(F)))
	C = ee
	t = ag + 15
	goto S
T:
	m.StepsLeft = b - 1
	eg = Fn5539(m, N, O, t)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		f = C
		g = N
		h = O
		i = w
		j = u
		k = A
		l = B
		n = t
		o = F
		p = e
		q = 4
		goto a
	}
	T = eg
	goto U
V:
	cn = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(cn+28))) = T
	aH = base.B2i32(T == 0)
	aj = cn
	goto W
X:
	if aH != 0 {
		bs = aH
		U = aj
		goto h
	}
	bq = T & 3
	if bq != 0 {
		bs = bq
		U = aj
		goto h
	}
	br = bq
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4361(m, c, T)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		f = C
		g = br
		h = T
		i = w
		j = u
		k = A
		l = B
		n = t
		o = aj
		p = e
		q = 5
		goto a
	}
	goto aa
ab:
	co = c + 4
	en = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = co
	cq = en
	goto ac
ad:
	bt = U + 84
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+15)))
	er = ep&191 | eq<<6
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(er)
	*(*int32)(unsafe.Add(a, uint32(C+32))) = B
	V = base.B2i32(B == 0)
	bu = bt
	goto ae
af:
	if V != 0 {
		goto e
	}
	if B&3 != 0 {
		goto e
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4361(m, c, B)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		f = C
		g = V
		h = bu
		i = w
		j = u
		k = A
		l = B
		n = t
		o = U
		p = e
		q = 6
		goto a
	}
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(C+36))) = bc
	aI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aI+86))))
	if ew&32 != 0 {
		goto bC
	}
bD:
	ey = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if ey != 10 {
		aJ = V
		aK = U
		goto g
	}
	cr = B + 16
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if ez&32 != 0 {
		goto bE
	}
	ak = cr
bF:
	hd = *(*int64)(unsafe.Add(a, uint32(ak)))
	he = int64(*(*uint16)(unsafe.Add(a, uint32(ak+8))))
	if hd^7596553777019711081|(he^25978) != 0 {
		aJ = V
		aK = ak
		goto g
	}
	dk = *(*int64)(unsafe.Add(a, uint32(aI+16)))
	if dk&1 == 0 {
		goto bG
	}
	bv = aI + 17
bH:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	cs = eB | 4096
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(cs)
	aJ = cs
	aK = ak
g:
	if w != 0 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(C+52))) = -1
	*(*int64)(unsafe.Add(a, uint32(C+44))) = 0
bJ:
	if A != 0 {
		goto bK
	}
	ct = 0
bL:
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(al+80)))
	if aL == 0 {
		bw = al
		bx = w
		by = aK
		goto l
	}
	aM = aL + 16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		bw = al
		bx = aN
		by = aM
		goto l
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = cu
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(al+86))))
	if eC&128 == cu {
		goto bM
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aL+24)))
	cv = eE
bN:
	m.StepsLeft = b - 1
	Fn4506(m, aN)
	a = m.M
	b = m.StepsLeft
	bw = cv
	bx = aN
	by = aM
l:
	if A == 7 {
		goto bO
	}
	cw = ct
bP:
	aO = *(*int32)(unsafe.Add(a, uint32(bf+80)))
	if aO != 0 {
		goto bQ
	}
bR:
	if u != 0 {
		goto bS
	}
	cx = 2
bT:
	aP = base.B2i32(az == 2)
	am = aJ
	bz = bw
	x = bx
	W = cx
	y = aL
	bA = aO
	z = by
	goto aj
bC:
	ex = *(*int32)(unsafe.Add(a, uint32(aI+108)))
	if ex != c {
		aJ = V
		aK = U
		goto g
	}
	goto bD
bE:
	eA = *(*int32)(unsafe.Add(a, uint32(cr)))
	ak = eA
	goto bF
bG:
	bv = base.I32_wrap_i64(dk)
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(C+40))) = bd
	hf = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(C+44))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(C+52))) = hg
	goto bJ
bK:
	ct = 2
	goto bL
bM:
	eD = *(*int32)(unsafe.Add(a, uint32(al+88)))
	cv = eD & 8191
	goto bN
bO:
	cw = 0
	goto bP
bQ:
	*(*int64)(unsafe.Add(a, uint32(aO))) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = 2
	goto bR
bS:
	cx = cw
	goto bT
ak:
	if aP != 0 {
		aq = aP
		D = am
		E = bz
		aV = bA
		goto f
	}
	cy = c + 4
	eG = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = eG + 80
	eH = *(*int32)(unsafe.Add(a, uint32(cz)))
	aQ = cz
	an = cy
	ao = eH
	goto al
am:
	cA = eI
	goto an
ao:
	m.StepsLeft = b - 1
	eK = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = aQ
		g = am
		h = an
		i = x
		j = W
		k = y
		l = ao
		n = t
		o = z
		p = e
		q = 7
		goto a
	}
	H = eK
	goto ap
aq:
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = dl
	*(*int64)(unsafe.Add(a, uint32(H))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = dl
	eN = *(*int32)(unsafe.Add(a, uint32(an)))
	aR = eN + 80
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != 0 {
		goto bU
	}
	aT = H
bV:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT
	if aS == 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	Fn4506(m, H)
	a = m.M
	b = m.StepsLeft
	cB = aR
	cC = aT
	cD = aS
	goto ar
bU:
	aT = aS
	goto bV
bW:
	bB = H
	X = aR
	Y = aT
	ap = H
	goto i
as:
	aU = bB
	goto at
au:
	m.StepsLeft = b - 1
	eQ = Fn6549(m, az)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = aU
		g = X
		h = Y
		i = x
		j = W
		k = y
		l = ap
		n = t
		o = z
		p = e
		q = 8
		goto a
	}
	G = eQ
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(aU))) = G
	eT = base.B2i32(G == 0)
	if G == 0 {
		aq = eT
		D = X
		E = Y
		aV = G
		goto f
	}
	bC = G & 3
	if bC != 0 {
		aq = bC
		D = X
		E = Y
		aV = G
		goto f
	}
	bD = bC
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4361(m, c, G)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		f = bD
		g = X
		h = Y
		i = x
		j = W
		k = y
		l = G
		n = t
		o = z
		p = e
		q = 9
		goto a
	}
	goto az
aA:
	v = aV
	goto aB
aC:
	cE = 1
	m.StepsLeft = b - 1
	eY = Fn4369(m, cE, 120)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == cE {
		f = aq
		g = D
		h = E
		i = x
		j = W
		k = y
		l = v
		n = t
		o = z
		p = e
		q = 10
		goto a
	}
	ar = eY
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ar))) = W
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = e1 | 1048576
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	bE = cF
	as = 0
	goto aF
aG:
	cG = 1
	m.StepsLeft = b - 1
	e3 = Fn4430(m, 524, cG)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == cG {
		f = bE
		g = D
		h = E
		i = x
		j = as
		k = y
		l = v
		n = t
		o = z
		p = e
		q = 11
		goto a
	}
	Z = e3
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 2199023255552
	e6 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e6+44))) = Z
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e7+40))) = Z
	goto aJ
aK:
	cH = 1
	m.StepsLeft = b - 1
	e9 = Fn4430(m, 524, cH)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cH {
		f = Z
		g = D
		h = E
		i = x
		j = as
		k = y
		l = v
		n = t
		o = z
		p = e
		q = 12
		goto a
	}
	ae = e9
	goto aL
aM:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = bF
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = 2199023255552
	fc = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(fc+52))) = ae
	fd = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(fd+48))) = ae
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(fe+76))) = be
	ff = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(ff+100))) = aA
	fg = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(fg+104))) = bF
	fh = *(*int32)(unsafe.Add(a, uint32(v)))
	fi = *(*int32)(unsafe.Add(a, _consts[48]))
	fj = *(*int32)(unsafe.Add(a, uint32(fi+624)))
	*(*int32)(unsafe.Add(a, uint32(fh+108))) = fj
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	bG = base.B2i32(fk&2 == bF)
	goto aN
aO:
	if bG != 0 {
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, _consts[48]))
	cI = *(*int32)(unsafe.Add(a, uint32(fm+560)))
	if cI&-3 == 0 {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c+4)))
	af = *(*int32)(unsafe.Add(a, uint32(fn+28)))
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	if af == 0 {
		goto n
	}
	if af&3 != 0 {
		goto n
	}
	if bH&31 == 5 {
		bI = af
		goto o
	}
n:
	if bH&8192 == 0 {
		goto bX
	}
	fo = *(*int32)(unsafe.Add(a, uint32(af+12)))
	bI = fo
o:
	aW = cI
	bJ = bH
	aX = bI
	goto aP
bX:
	fq = *(*int32)(unsafe.Add(a, uint32(af+20)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bI = fr
	goto o
m:
	fp = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a3 = fp
	au = as
	cT = v
	goto aU
aQ:
	bK = 0
	ft = m.G1
	if ft == 2 {
		goto bY
	}
	bL = aW
	aZ = aX
	cJ = bK
	cK = bK
bZ:
	fC = m.G1
	if fC == 2 {
		goto b0
	}
	cL = bK
b1:
	fJ = m.G1
	if fJ == 0 {
		goto b2
	}
	bN = cJ
	a0 = cK
b3:
	fL = m.G1
	cM = 0
	if base.B2i32(fL == cM)|base.B2i32(cL == cM) != 0 {
		goto b4
	}
	cN = aZ
b5:
	fO = m.G1
	if fO == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fZ = m.G1
	if fZ == 1 {
		f = aW
		g = D
		h = E
		i = x
		j = bJ
		k = y
		l = aX
		n = t
		o = z
		p = e
		q = 13
		goto a
	}
	at = cP
	goto aR
bY:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(aY)))
	fz = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	bL = fy
	aZ = fz
	cJ = fB
	cK = fA
	goto bZ
b7:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = bN
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 16
	cP = 0
	goto p
b0:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cL = fI
	goto b1
b2:
	fK = m.G0
	bM = fK - 16
	m.G0 = bM
	bN = bM + 12
	a0 = bM
	goto b3
b4:
	m.StepsLeft = b - 1
	fM = Fn4651(m, bL, aZ, bN)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto b7
	}
	cN = fM
	goto b5
b6:
	fP = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	m.G0 = a0 + 16
	if cN != 0 {
		goto b8
	}
	cO = 2
b9:
	cP = cO
	goto p
b8:
	cO = fP
	goto b9
aS:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if at != 2 {
		goto ca
	}
	a2 = 0
cb:
	if a2&-3 != 0 {
		bO = cQ
		a4 = a2
		I = at
		goto aX
	}
	cR = cQ
	cS = a2
	goto aT
ca:
	a2 = at
	goto cb
aV:
	f2 = *(*int32)(unsafe.Add(a, uint32(a3+80)))
	if f2 == 0 {
		c5 = a3
		aw = au
		bP = au
		goto a8
	}
	cU = au
	goto aW
aY:
	f4 = *(*int32)(unsafe.Add(a, uint32(bO+80)))
	av = f4
	goto aZ
a0:
	cV = f5
	goto a1
a2:
	m.StepsLeft = b - 1
	f7 = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		f = av
		g = D
		h = E
		i = x
		j = a4
		k = y
		l = I
		n = t
		o = z
		p = e
		q = 14
		goto a
	}
	J = f7
	goto a3
a4:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(J))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = dm
	ga = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cW = ga + 80
	a5 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if a5 != 0 {
		goto cc
	}
	cX = J
cd:
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	if a5 == 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	Fn4506(m, J)
	a = m.M
	b = m.StepsLeft
	cY = a5
	goto a5
cc:
	cX = a5
	goto cd
ce:
	a6 = J
	a7 = J
	goto j
a6:
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = I
	cZ = 0
	c0 = base.B2i32(I == cZ)
	if c0 == cZ {
		goto cf
	}
	c2 = c0
cg:
	c3 = c2
	c4 = I
	goto a7
cf:
	c1 = base.B2i32(I&3 == 0)
	if I&3 == 0 {
		bQ = c1
		bR = a7
		a8 = I
		goto ba
	}
	c2 = c1
	goto cg
a9:
	gd = base.B2i32(aw == 0)
	if aw == 0 {
		goto b
	}
	c6 = gd
	ax = aw
	c7 = bP
	goto bd
bb:
	m.StepsLeft = b - 1
	Fn4361(m, c, a8)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		f = bQ
		g = D
		h = E
		i = x
		j = bR
		k = y
		l = a8
		n = t
		o = z
		p = e
		q = 15
		goto a
	}
	goto bc
be:
	gh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh+80)))
	bS = *(*int32)(unsafe.Add(a, uint32(gi+8)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+1)))
	if gj&32 != 0 {
		goto ch
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bS+20)))
	bT = gk
ci:
	c8 = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	gl = base.B2i32(c8 == 0)
	if c8 == 0 {
		goto b
	}
	bU = gl
	bV = bT
	goto bf
ch:
	bT = bS + 12
	goto ci
bg:
	c9 = 0
	gn = m.G1
	if gn == 2 {
		goto cj
	}
	a9 = c9
ck:
	gv = m.G1
	gw = m.G1
	if gw == 2 {
		goto cl
	}
	da = c9
cm:
	if base.B2i32(gv == 0)|base.B2i32(da == 0) != 0 {
		goto cn
	}
	dc = a9
co:
	gF = m.G1
	if gF == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gQ = m.G1
	if gQ == 1 {
		f = bU
		g = D
		h = E
		i = x
		j = ax
		k = y
		l = bV
		n = t
		o = z
		p = e
		q = 16
		goto a
	}
	R = de
	goto bh
cj:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	a9 = gu
	goto ck
cq:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = db
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dd = 4
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + dd
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = a9
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + dd
	de = 0
	goto q
cl:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	da = gC
	goto cm
cn:
	db = 0
	m.StepsLeft = b - 1
	gD = Fn2958(m, db, a9)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto cq
	}
	dc = gD
	goto co
cp:
	de = dc
	goto q
bi:
	df = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if R&-3 == 0 {
		goto cr
	}
cs:
	gT = *(*int32)(unsafe.Add(a, uint32(df+80)))
	ay = gT
	goto bj
cr:
	gS = *(*int32)(unsafe.Add(a, uint32(df+80)))
	if gS == 0 {
		goto b
	}
	goto cs
bk:
	dg = gU
	goto bl
bm:
	m.StepsLeft = b - 1
	gW = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		f = ay
		g = D
		h = E
		i = x
		j = ax
		k = y
		l = R
		n = t
		o = z
		p = e
		q = 17
		goto a
	}
	K = gW
	goto bn
bo:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = dn
	*(*int64)(unsafe.Add(a, uint32(K))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = dn
	gZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dh = gZ + 80
	ba = *(*int32)(unsafe.Add(a, uint32(dh)))
	if ba != 0 {
		goto ct
	}
	di = K
cu:
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	if ba == 0 {
		goto cv
	}
	m.StepsLeft = b - 1
	Fn4506(m, K)
	a = m.M
	b = m.StepsLeft
	dj = ba
	goto bp
ct:
	di = ba
	goto cu
cv:
	bb = K
	bW = K
	goto k
bq:
	*(*int32)(unsafe.Add(a, uint32(bb+12))) = R
	if R == 0 {
		goto b
	}
	if R&3 != 0 {
		goto b
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn4361(m, c, R)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		f = bb
		g = D
		h = E
		i = x
		j = bW
		k = y
		l = R
		n = t
		o = z
		p = e
		q = 18
		goto a
	}
	goto b
bt:
	m.G0 = ag + 16
	goto bu
}
func Fn5907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, gN, gO, gP, gQ, gR, N, gS, gT, gU, gV, gW, gX, gY, F, aj int32
	var G, dD, dE, dF, cn, gZ, g0, g1, g2, g3, g4, g5, n, g6, g7, dG int32
	var a7, ak, z, g8, co, dH, g9, dI, cp, dJ, ha, hb, cq, aA, hc, dK int32
	var cr, hd, he, hf, hg, hh, dL, hi, hj, al, dM, hk, hl, hm, hn, ho int32
	var hp, hq, cs, hr, dN, a8, dO, hs, a9, ht, dP, hu, hv, ct, hw, aB int32
	var dQ, hx, hy, cu, hz, hA, dR, hB, dS, hC, dT, dU, dV, hD, hE, hF int32
	var hG, hH, hI, dW, hJ, hK, hL, cv, hM, ba, hN, dX, cw, cx, hO, dY int32
	var bb, cy, cz, hP, hQ, dZ, d0, d1, bc, e, Z, k, H, hR, cA, hS int32
	var d2, d3, cB, hT, hU, d4, hV, d5, aa, hW, hX, hY, l, hZ, aC, h0 int32
	var d6, h1, d7, h2, bd, I, cC, h3, cD, h4, h5, h6, h7, h8, am, h9 int32
	var ia, ib, ic, id, ie, cE, be, bf, bg, d8, d9, ig, ih, ii, ij, ik int32
	var il, im, cF, in, io, cG, ea, ip, iq, ir, bh, bi, cH, is, eb, ec int32
	var it, iu, O, iv, iw, ed, bj, bk, cI, ix, ee, ef, eg, iy, eh, ei int32
	var ej, ek, iz, el, iA, iB, em, en, eo, ep, iC, iD, iE, iF, iG, iH int32
	var an, iI, iJ, iK, eq, iL, x, iM, iN, er, iO, cJ, bl, iP, iQ, iR int32
	var A, es, ao, iS, bm, iT, bn, iU, iV, et, aD, iW, iX, iY, cK, iZ int32
	var bo, aE, i0, eu, i1, i2, i3, i4, i5, ev, i6, cL, i7, i8, i9, ja int32
	var jb, jc, jd, cM, je, ew, jf, jg, bp, jh, ji, ex, jj, ey, jk, ez int32
	var eA, jl, jm, jn, jo, jp, jq, eB, jr, js, jt, eC, ju, aF, jv, jw int32
	var jx, cN, jy, P, Q, jz, cO, eD, eE, eF, cP, eG, eH, eI, ab, ap int32
	var jA, jB, eJ, eK, eL, bq, br, cQ, jC, eM, jD, jE, jF, jG, jH, eN int32
	var jI, cR, jJ, jK, jL, jM, jN, jO, jP, cS, jQ, eO, jR, jS, bs, jT int32
	var jU, eP, jV, eQ, jW, eR, eS, jX, jY, jZ, j0, j1, j2, eT, j3, j4 int32
	var j5, eU, j6, cT, j7, J, aG, ac, j8, aH, eV, cU, j9, aq, ka, bt int32
	var kb, eW, eX, bu, D, kc, eY, kd, bv, K, ke, cV, kf, kg, kh, ki int32
	var kj, ar, kk, kl, km, kn, ko, kp, cW, bw, bx, by, eZ, e0, kq, kr int32
	var ks, kt, ku, kv, kw, cX, kx, ky, cY, e1, kz, kA, kB, bz, bA, cZ int32
	var kC, e2, e3, kD, kE, R, kF, kG, e4, bB, bC, c0, kH, e5, e6, e7 int32
	var kI, e8, e9, fa, fb, kJ, fc, kK, kL, fd, fe, ff, fg, kM, kN, kO int32
	var kP, kQ, kR, as, kS, kT, kU, fh, kV, y, kW, kX, fi, kY, c1, bD int32
	var kZ, k0, k1, S, at, aI, k2, k3, fj, fk, k4, k5, k6, k7, k8, k9 int32
	var bE, la, lb, lc, ld, bF, ad, au, c2, le, lf, lg, lh, li, lj, lk int32
	var aJ, ll, fl, lm, ln, aK, lo, lp, fm, lq, c3, lr, ls, lt, lu, lv int32
	var c4, lw, lx, ly, aL, fn, fo, lz, lA, lB, lC, lD, lE, lF, fp, lG int32
	var fq, lH, bG, bH, lI, fr, c5, lJ, lK, ae, lL, c6, fs, lM, ft, fu int32
	var lN, lO, lP, lQ, lR, lS, c7, lT, lU, lV, fv, fw, lW, fx, fy, bI int32
	var lX, fz, fA, bJ, lY, lZ, l3, bK, l4, c8, l5, l6, l7, l8, l9, aM int32
	var ma, mb, mc, T, fB, fC, md, me, mf, mg, mh, mi, mj, av, mk, fD int32
	var c9, U, ml, mm, fE, fF, mn, L, mo, aw, aN, mp, fG, mq, mr, ms int32
	var aO, mt, fH, mu, mv, mw, mx, my, da, mz, aP, aQ, mA, mB, mC, mD int32
	var mE, fI, mF, aR, aS, aT, mG, mH, mI, mJ, mK, mL, aU, mM, mN, mO int32
	var db, mP, fJ, mQ, bL, bM, bN, bO, mR, mS, mT, mU, mV, mW, bP, mX int32
	var mY, mZ, fK, m0, dc, m1, ax, m2, m3, bQ, bR, dd, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, de, aV, aW, df, dg, m4, bS, m5, m6, m7, m8 int32
	var m9, bT, na, nb, nc, fU, fV, fW, nd, ne, nf, ng, nh, ni, nj, dh int32
	var nk, nl, di, fX, nm, bU, bV, dj, nn, fY, no, np, V, nq, dk, nr int32
	var ns, nt, fZ, nu, nv, f0, f1, f2, nw, nx, ny, nz, nA, nB, bW, nC int32
	var nD, nE, f3, nF, f4, g, h, f, i, nG, bX, dl, dm, dn, do, dp int32
	var nH, f5, nI, nJ, o, p, q, r, s, t, u, nK, nL, nM, nN, nO int32
	var nP, W, nQ, nR, nS int32
	var nT, af, f6, v, bY, dq, E, nU, dr, d, f7, ag, ay, aX, f8, bZ float64
	var f9, ds, ga, dt, gb, gc, du, gd, b0, b1, ge, b2, gf, gg, gh, b3 float64
	var b4, gi, b5, gj, gk, aY, gl, gm, B, aZ, nV, dv, c, nW, gn, nX float64
	var nY, a0, az, nZ, b6, n0, b7, b8, b9, ca, n1, dw, a1, a2, C, gp float64
	var cb, cc, n2, dx, a3, gq, cd, gr, dy, gs, dz, gt, gu, dA, a4, ce float64
	var cf, cg, gv, ch, gw, gx, X, gy, gz, ci, cj, ck, gA, cl, gB, gC float64
	var a5, gD, gE, a6, cm, n3, dB, j, dC, w float64
	var ah, gF, gG, gH, gI, ai, gJ, gK, gL, gM int64
	_ = nW
	Y = 0
	gN = m.G1
	if gN == 2 {
		goto U
	}
	F = l0
	aj = l1
	G = l2
	af = float64(0)
	dD = Y
	dE = Y
	dF = Y
	cn = Y
V:
	gZ = m.G1
	if gZ == 2 {
		goto W
	}
	n = Y
X:
	g6 = m.G1
	if g6 == 0 {
		goto Y
	}
	a7 = dD
	ak = dE
	z = dF
Z:
	g8 = m.G1
	if g8 == 0 {
		goto aa
	}
	cq = a7
	aA = cn
ab:
	hc = m.G1
	dK = 0
	if base.B2i32(hc == dK)|base.B2i32(n == dK) != 0 {
		goto ac
	}
	ba = cq
ad:
	hN = m.G1
	if hN == 0 {
		goto ae
	}
	cw = ba
	cx = aA
af:
	hO = m.G1
	if hO == 0 {
		goto ag
	}
	bb = F
	cy = cw
	cz = cx
q:
	hP = m.G1
	if hP != 0 {
		goto ah
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	dZ = 0
	d0 = base.B2i32(bb == 1)
	d1 = hQ
ai:
	bc = bb
	e = cy
	Z = dZ
	k = d0
	H = d1
r:
	hR = m.G1
	if hR == 0 {
		goto aj
	}
	cA = bc
ak:
	hS = m.G1
	if hS == 0 {
		goto al
	}
	cB = cA
am:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(n == 1) != 0 {
		goto an
	}
	d5 = cB
ao:
	aa = d5
s:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(n == 2) != 0 {
		goto ap
	}
	l = Z
aq:
	hZ = m.G1
	if hZ == 0 {
		goto ar
	}
	aC = H
	v = af
as:
	h0 = m.G1
	if h0 == 0 {
		goto at
	}
	bd = aa
	I = aC
	cC = G
au:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(n == 3) != 0 {
		goto av
	}
	x = cC
aw:
	iM = m.G1
	if iM == 0 {
		goto ax
	}
	bl = bd
ay:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(n == 4) != 0 {
		goto az
	}
aA:
	iR = m.G1
	if iR == 0 {
		g = bl
		h = I
		f = x
		j = v
		i = e
		goto a
	}
	A = bl
	es = I
	ao = x
aB:
	iS = m.G1
	if iS != 0 {
		goto aC
	}
	bm = base.B2i32(0 <= A)
aD:
	iT = m.G1
	if iT == 0 {
		goto aE
	}
	bn = bm
	E = v
aF:
	iU = m.G1
	if iU == 0 {
		goto aG
	}
	aD = bn
aH:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(n == 5) != 0 {
		goto aI
	}
	cK = ao
aJ:
	iZ = m.G1
	if iZ == 0 {
		g = A
		h = aD
		f = cK
		j = E
		i = e
		goto a
	}
	bo = aD
	aE = cK
t:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(n == 6) != 0 {
		goto aK
	}
	aF = bo
aL:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(n == 7) != 0 {
		goto aM
	}
	cN = aE
aN:
	jy = m.G1
	if jy == 0 {
		g = A
		h = aF
		f = cN
		j = E
		i = e
		goto a
	}
	P = aF
	Q = cN
	d = E
aO:
	jz = m.G1
	if jz == 0 {
		goto aP
	}
	bq = A
	br = P
	cQ = Q
	aZ = d
aQ:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(n == 8) != 0 {
		goto aR
	}
	cT = cQ
aS:
	j7 = m.G1
	if j7 == 0 {
		g = bq
		h = br
		f = cT
		j = aZ
		i = e
		goto a
	}
	J = bq
	aG = br
	ac = cT
	c = aZ
aT:
	j8 = m.G1
	if j8 == 0 {
		goto aU
	}
	bu = aG
	D = e
aV:
	kc = m.G1
	if kc == 0 {
		goto aW
	}
	bv = J
	K = bu
aX:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(n == 9) != 0 {
		goto aY
	}
	y = ac
aZ:
	kW = m.G1
	if kW == 0 {
		goto a0
	}
	bD = bv
a1:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(n == 10) != 0 {
		goto a2
	}
a3:
	k1 = m.G1
	if k1 == 0 {
		g = bD
		h = K
		f = y
		j = c
		i = D
		goto a
	}
	S = bD
	at = K
	aI = y
a4:
	k2 = m.G1
	k3 = m.G1
	if k3 != 0 {
		goto a5
	}
	fj = base.B2i32(uint32(S) < 15)
a6:
	if fj != 0 {
		goto a7
	}
	fk = 1
a8:
	if fk != 0 {
		goto a9
	}
	ax = aI
ba:
	m2 = m.G1
	if m2 == 0 {
		goto bb
	}
	df = S
	dg = ax
	cm = c
bc:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(n == 12) != 0 {
		goto bd
	}
	f4 = dg
be:
	g = df
	h = at
	f = f4
	j = cm
	i = D
a:
	nG = m.G1
	if nG == 0 {
		goto bf
	}
	bX = g
	dl = h
	dm = f
	dC = j
	dn = i
	do = l
	dp = k
u:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(n == 13) != 0 {
		goto bg
	}
bh:
	nJ = m.G1
	if nJ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 36
	gR = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(N)))
	gT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	nT = *(*float64)(unsafe.Add(a, uint32(N)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(N)+20))
	gV = *(*int32)(unsafe.Add(a, uint32(N)+24))
	gW = *(*int32)(unsafe.Add(a, uint32(N)+28))
	gX = *(*int32)(unsafe.Add(a, uint32(N)+32))
	gY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	F = gS
	aj = gY
	G = gT
	af = nT
	dD = gU
	dE = gW
	dF = gV
	cn = gX
	goto V
b:
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = u
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 4
	nP = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(W))) = o
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(W)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = t
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 36
	m.StepsLeft = b
	return 0
W:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	n = g5
	goto X
Y:
	g7 = m.G0
	dG = g7 - 16
	m.G0 = dG
	a7 = base.B2i32(F <= 0)
	ak = 1
	z = dG
	goto Z
aa:
	if a7 != 0 {
		cw = a7
		cx = cn
		goto af
	}
	co = 2
	dH = *(*int32)(unsafe.Add(a, uint32(F<<(uint(co)%32)+aj-4)))
	g9 = m.G0
	dI = 16
	cp = g9 - dI
	m.G0 = cp
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = dJ
	ha = *(*int32)(unsafe.Add(a, uint32(dJ+8)))
	m.StepsLeft = b - 1
	hb = Fn8478(m, ha)
	a = m.M
	b = m.StepsLeft
	m.G0 = cp + dI
	if hb == 0 {
		bb = F
		cy = co
		cz = dH
		goto q
	}
	cq = co
	aA = dH
	goto ab
ac:
	cr = 0
	hd = m.G1
	if hd == 2 {
		goto bj
	}
	al = aA
	dM = cr
bk:
	hk = m.G1
	if hk == 2 {
		goto bl
	}
	cs = cr
bm:
	hr = m.G1
	if hr == 0 {
		goto bn
	}
	a8 = dM
	dO = cr
bo:
	hs = m.G1
	if hs == 0 {
		goto bp
	}
	a9 = a8
bq:
	ht = m.G1
	dP = 0
	if base.B2i32(ht == dP)|base.B2i32(cs == dP) != 0 {
		goto br
	}
	ct = al
bs:
	hw = m.G1
	if hw == 0 {
		goto bt
	}
	aB = ct
	dQ = a9
bu:
	hx = m.G1
	if hx == 0 {
		goto bv
	}
	cu = dQ
bw:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(cs == 1) != 0 {
		goto bx
	}
	dS = aB
by:
	hC = m.G1
	if hC == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hM = m.G1
	if hM == 1 {
		o = F
		p = aj
		q = G
		w = af
		r = cq
		s = ak
		t = aA
		u = 0
		goto b
	}
	ba = cv
	goto ad
bj:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 8
	hh = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(dL)))
	hj = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	al = hi
	dM = hj
	goto bk
v:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = dV
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dT
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = dU
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 8
	cv = 0
	goto j
bl:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	cs = hq
	goto bm
bn:
	dN = *(*int32)(unsafe.Add(a, uint32(al)))
	a8 = dN
	dO = dN & 32768
	goto bo
bp:
	if dO != 0 {
		aB = al
		dQ = a8
		goto bu
	}
	a9 = int32(uint32(a8)>>16) & 15
	goto bq
br:
	m.StepsLeft = b - 1
	hu = Fn4637(m, al, a9)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		dT = al
		dU = a9
		dV = 0
		goto v
	}
	ct = hu
	goto bs
bt:
	cv = ct
	goto j
bv:
	hy = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	cu = hy
	goto bw
bx:
	m.StepsLeft = b - 1
	hA = Fn4637(m, aB, cu)
	a = m.M
	b = m.StepsLeft
	dR = 1
	hB = m.G1
	if hB == dR {
		dT = aB
		dU = cu
		dV = dR
		goto v
	}
	dS = hA
	goto by
bz:
	cv = dS
	goto j
ae:
	dX = F - 1
	if dX != 0 {
		bb = dX
		cy = ba
		cz = aA
		goto q
	}
	bc = 0
	e = ba
	Z = ak
	k = 1
	H = 2
	goto r
ag:
	if F < 0 {
		bX = F
		dl = aj
		dm = G
		dC = af
		dn = cw
		do = ak
		dp = cx
		goto u
	}
	dY = 2
	bc = 0
	e = dY
	Z = ak
	k = 1
	H = dY
	goto r
ah:
	dZ = ak
	d0 = cz
	d1 = aj
	goto ai
aj:
	if k == 0 {
		bX = bc
		dl = H
		dm = G
		dC = af
		dn = e
		do = Z
		dp = k
		goto u
	}
	cA = 0
	goto ak
al:
	if Z != 0 {
		aa = cA
		goto s
	}
	d2 = 0
	d3 = base.B2i32(H&1 == d2)
	if d3 != d2 {
		cB = d3
		goto am
	}
	aa = H >> 1
	goto s
an:
	m.StepsLeft = b - 1
	hU = Fn5792(m, H)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	hV = m.G1
	if hV == d4 {
		o = cB
		p = H
		q = G
		w = af
		r = e
		s = Z
		t = k
		u = d4
		goto b
	}
	d5 = hU
	goto ao
ap:
	m.StepsLeft = b - 1
	hX = Fn5768(m, e)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		o = aa
		p = H
		q = G
		w = af
		r = e
		s = Z
		t = k
		u = 2
		goto b
	}
	l = hX
	goto aq
ar:
	f6 = *(*float64)(unsafe.Add(a, uint32(G+12)))
	aC = base.F64_ne(f6, float64(0))
	v = f6
	goto as
at:
	if aC != 0 {
		A = aa
		es = aC
		ao = G
		goto aB
	}
	d6 = 1
	h1 = base.B2i32(aa <= 0)
	if aa <= 0 {
		g = h1
		h = aC
		f = d6
		j = v
		i = e
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d7
	h2 = *(*int32)(unsafe.Add(a, _consts[49]))
	bd = d7
	I = h2
	cC = d6
	goto au
av:
	cD = 0
	h4 = m.G1
	if h4 == 2 {
		goto bA
	}
	cE = bd
	be = I
	bf = 4
	bg = 20
	d8 = cD
	d9 = cD
bB:
	ig = m.G1
	if ig == 2 {
		goto bC
	}
	cF = cD
bD:
	in = m.G1
	if in == 0 {
		goto bE
	}
	bh = cE
	bi = d8
	cH = d9
bF:
	is = m.G1
	eb = 0
	if base.B2i32(is == eb)|base.B2i32(cF == eb) != 0 {
		goto bG
	}
	O = bh
bH:
	iv = m.G1
	iw = m.G1
	if iw != 0 {
		goto bI
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if O&3 != 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if bj&31 != 26 {
		goto k
	}
	if bj&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bj & -131078
	ef = bj
	eg = ed
bJ:
	iy = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	eh = ef
	ei = eg
	ej = base.B2i32(iy&64 == 0)
bK:
	if ej != 0 {
		goto bL
	}
	ek = 1
bM:
	if ek != 0 {
		goto bN
	}
bO:
	iB = m.G1
	if iB == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iL = m.G1
	if iL == 1 {
		o = bd
		p = I
		q = cC
		w = v
		r = e
		s = l
		t = k
		u = 3
		goto b
	}
	x = eq
	goto aw
bA:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 24
	h8 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(am)))
	ia = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(am)+16))
	id = *(*int32)(unsafe.Add(a, uint32(am)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cE = h9
	be = ie
	bf = ia
	bg = ib
	d8 = ic
	d9 = id
	goto bB
x:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = ep
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(an))) = em
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = en
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = cH
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 24
	eq = 0
	goto w
bC:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	cF = im
	goto bD
bE:
	io = m.G0
	cG = io - 16
	m.G0 = cG
	ea = 12
	ip = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip+ea)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq+328)))
	bh = ir
	bi = cG
	cH = cG + ea
	goto bF
bG:
	ec = 1
	m.StepsLeft = b - 1
	it = Fn4354(m, bh, be, bf, ec, bg, cH)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == ec {
		em = bh
		en = bf
		eo = bg
		ep = 0
		goto x
	}
	O = it
	goto bH
bI:
	eh = bf
	ei = bg
	ej = be
	goto bK
k:
	bk = int32(uint32(ed-12) >> 2)
	cI = 127
	ix = base.B2i32(uint32(bk) < uint32(cI))
	if uint32(bk) < uint32(cI) {
		goto bQ
	}
	ee = cI
bR:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = ee<<19 | 1610612736
	ef = ix
	eg = bk
	goto bJ
bQ:
	ee = bk
	goto bR
bL:
	ek = iv
	goto bM
bN:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(cF == 1) != 0 {
		goto bS
	}
bT:
	goto bO
bS:
	m.StepsLeft = b - 1
	Fn4355(m, O)
	a = m.M
	b = m.StepsLeft
	el = 1
	iA = m.G1
	if iA == el {
		em = O
		en = eh
		eo = ei
		ep = el
		goto x
	}
	goto bT
bP:
	m.G0 = bi + 16
	eq = O
	goto w
ax:
	*(*float64)(unsafe.Add(a, uint32(x+12))) = v
	iN = base.B2i32(x == 0)
	if x == 0 {
		g = iN
		h = I
		f = x
		j = v
		i = e
		goto a
	}
	er = x & 3
	if er != 0 {
		g = er
		h = I
		f = x
		j = v
		i = e
		goto a
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	cJ = iO & 8
	if cJ != 0 {
		g = cJ
		h = I
		f = x
		j = v
		i = e
		goto a
	}
	bl = cJ
	goto ay
az:
	m.StepsLeft = b - 1
	Fn8322(m, x)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		o = bl
		p = I
		q = x
		w = v
		r = e
		s = l
		t = k
		u = 4
		goto b
	}
	goto aA
aC:
	bm = es
	goto aD
aE:
	if bm != 0 {
		P = bm
		Q = ao
		d = v
		goto aO
	}
	if base.F64_gt(v, float64(0)) != 0 {
		goto bU
	}
	bY = v
bV:
	if base.F64_lt(bY, float64(0)) != 0 {
		goto bW
	}
	dq = bY
bX:
	bn = base.B2i32(base.F64_lt(dq, float64(1.073741824e+09)) == 0)
	E = dq
	goto aF
bU:
	bY = base.F64_floor(v)
	goto bV
bW:
	dq = base.F64_ceil(bY)
	goto bX
aG:
	if bn != 0 {
		bo = bn
		aE = ao
		goto t
	}
	iV = base.B2i32(base.F64_ge(E, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(E, float64(-1.073741824e+09)) == 0 {
		bo = iV
		aE = ao
		goto t
	}
	et = 1
	aD = base.I32_trunc_sat_f64_s(E)<<(uint(et)%32) | et
	goto aH
aI:
	m.StepsLeft = b - 1
	iX = Fn5917(m, aD, A, l)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		o = A
		p = aD
		q = ao
		w = E
		r = e
		s = l
		t = k
		u = 5
		goto b
	}
	cK = iX
	goto aJ
aK:
	eu = 0
	i1 = m.G1
	if i1 == 2 {
		goto bY
	}
	dr = E
	cL = eu
bZ:
	i7 = m.G1
	if i7 == 2 {
		goto b0
	}
	cM = eu
b1:
	je = m.G1
	ew = 0
	if base.B2i32(je == ew)|base.B2i32(cM == ew) != 0 {
		goto b2
	}
	bp = cL
b3:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(cM == 1) != 0 {
		goto b4
	}
	ey = bp
b5:
	jk = m.G1
	if jk == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ju = m.G1
	if ju == 1 {
		o = A
		p = bo
		q = aE
		w = E
		r = e
		s = l
		t = k
		u = 6
		goto b
	}
	aF = eC
	goto aL
bY:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 12
	i5 = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(i5)))
	nU = *(*float64)(unsafe.Add(a, uint32(ev)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	dr = nU
	cL = i6
	goto bZ
z:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = eA
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*float64)(unsafe.Add(a, uint32(eB))) = dr
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = ez
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 12
	eC = 0
	goto y
b0:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	cM = jd
	goto b1
b2:
	m.StepsLeft = b - 1
	jf = Fn3194(m, dr)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		ez = cL
		eA = 0
		goto z
	}
	bp = jf
	goto b3
b4:
	m.StepsLeft = b - 1
	ji = Fn3162(m, bp)
	a = m.M
	b = m.StepsLeft
	ex = 1
	jj = m.G1
	if jj == ex {
		ez = bp
		eA = ex
		goto z
	}
	ey = ji
	goto b5
b6:
	eC = ey
	goto y
aM:
	m.StepsLeft = b - 1
	jw = Fn5917(m, aF, A, l)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		o = A
		p = aF
		q = aE
		w = E
		r = e
		s = l
		t = k
		u = 7
		goto b
	}
	cN = jw
	goto aN
aP:
	if A != 0 {
		J = A
		aG = P
		ac = Q
		c = d
		goto aT
	}
	switch l {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
	gI = base.I64_reinterpret_f64(d)
	eF = base.I32_wrap_i64(int64(uint64(gI)>>52)) & 2047
	if uint32(eF) <= 1074 {
		goto b9
	}
	gk = d
ca:
	aY = gk
cb:
	cP = base.F64_gt(d, float64(0))
	if cP != 0 {
		goto cc
	}
	gl = float64(1)
cd:
	eG = 0
	eH = base.B2i32(base.F64_le(base.F64_add(aY, float64(0.5)), d) == eG)
	if cP != 0 {
		goto ce
	}
	eI = eH
cf:
	if eI != 0 {
		goto cg
	}
	gm = base.F64_add(aY, gl)
ch:
	ab = eH
	ap = cP
	B = gm
c:
	jA = base.B2i32(base.F64_lt(B, float64(1.073741824e+09)) == 0)
	if base.F64_lt(B, float64(1.073741824e+09)) == 0 {
		eL = jA
		goto A
	}
	jB = base.B2i32(base.F64_ge(B, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(B, float64(-1.073741824e+09)) == 0 {
		eL = jB
		goto A
	}
	eJ = 1
	eK = base.I32_trunc_sat_f64_s(B) << (uint(eJ) % 32)
	g = eK
	h = ab
	f = eK | eJ
	j = B
	i = e
	goto a
A:
	bq = eL
	br = ab
	cQ = ap
	aZ = B
	goto aQ
b7:
	gH = base.I64_reinterpret_f64(d)
	eE = base.I32_wrap_i64(int64(uint64(gH)>>52)) & 2047
	if uint32(eE) <= 1074 {
		goto ci
	}
	gg = d
cj:
	gh = gg
ck:
	ab = P
	ap = Q
	B = gh
	goto c
b8:
	ah = base.I64_reinterpret_f64(d)
	cO = base.I32_wrap_i64(int64(uint64(ah)>>52)) & 2047
	eD = cO - 1023
	if 1075 <= uint32(cO) {
		goto cl
	}
	if uint32(cO) <= 1022 {
		goto cm
	}
	gF = base.I64_extend_i32_u(eD)
	if ah<<(uint(gF)%64)&4503599627370495 == 0 {
		goto cn
	}
	gG = int64(-4503599627370496) >> (uint(gF) % 64) & ah
	*(*int64)(unsafe.Add(a, uint32(z))) = gG
	f7 = base.F64_sub(d, base.F64_reinterpret_i64(gG))
co:
	ag = f7
l:
	ay = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_gt(d, float64(0)) != 0 {
		goto cp
	}
	if base.F64_lt(d, float64(0)) != 0 {
		goto cq
	}
	gd = d
cr:
	ab = P
	ap = Q
	B = base.F64_add(ay, gd)
	goto c
cl:
	*(*float64)(unsafe.Add(a, uint32(z))) = d
	if base.B2i32(eD == 1024)&base.B2i32(ah&4503599627370495 != 0) != 0 {
		f7 = d
		goto co
	}
	ag = base.F64_reinterpret_i64(ah & int64(-9223372036854775807-1))
	goto l
cm:
	*(*int64)(unsafe.Add(a, uint32(z))) = ah & int64(-9223372036854775807-1)
	ag = d
	goto l
cn:
	*(*float64)(unsafe.Add(a, uint32(z))) = d
	ag = base.F64_reinterpret_i64(ah & int64(-9223372036854775807-1))
	goto l
cp:
	aX = base.F64_floor(ag)
	f8 = base.F64_sub(ag, aX)
	if base.F64_gt(f8, float64(0.5)) != 0 {
		goto cs
	}
	bZ = base.F64_add(ay, aX)
	if base.F64_eq(f8, float64(0.5)) != 0 {
		goto B
	}
	if base.F64_le(base.F64_add(bZ, float64(0.5)), d) != 0 {
		goto B
	}
	ab = P
	ap = Q
	B = base.F64_add(ay, base.F64_add(aX, float64(0)))
	goto c
cs:
	ab = P
	ap = Q
	B = base.F64_add(ay, base.F64_add(aX, float64(1)))
	goto c
B:
	f9 = base.F64_trunc(base.F64_mul(bZ, float64(0.5)))
	ab = P
	ap = Q
	B = base.F64_add(ay, base.F64_add(aX, base.F64_copysign(base.F64_sub(bZ, base.F64_add(f9, f9)), bZ)))
	goto c
cq:
	ds = base.F64_ceil(ag)
	ga = base.F64_sub(ds, ag)
	if base.F64_gt(ga, float64(0.5)) != 0 {
		du = float64(1)
		goto C
	}
	dt = base.F64_add(ay, ds)
	if base.F64_eq(ga, float64(0.5)) != 0 {
		goto D
	}
	if base.F64_ge(base.F64_add(dt, float64(-0.5)), d) != 0 {
		goto D
	}
	du = float64(0)
C:
	gd = base.F64_sub(ds, du)
	goto cr
D:
	gb = base.F64_neg(dt)
	gc = base.F64_trunc(base.F64_mul(dt, float64(-0.5)))
	du = base.F64_copysign(base.F64_sub(gb, base.F64_add(gc, gc)), gb)
	goto C
ci:
	if uint32(eE) <= 1021 {
		goto ct
	}
	b0 = base.F64_abs(d)
	b1 = base.F64_sub(base.F64_add(base.F64_add(b0, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), b0)
	if base.F64_gt(b1, float64(0.5)) != 0 {
		goto cu
	}
	ge = base.F64_add(b0, b1)
	if base.F64_le(b1, float64(-0.5)) == 0 {
		b2 = ge
		goto E
	}
	b2 = base.F64_add(ge, float64(1))
E:
	if gH < 0 {
		goto cv
	}
	gf = b2
cw:
	gg = gf
	goto cj
ct:
	gh = base.F64_mul(d, float64(0))
	goto ck
cu:
	b2 = base.F64_add(base.F64_add(b0, b1), float64(-1))
	goto E
cv:
	gf = base.F64_neg(b2)
	goto cw
b9:
	if uint32(eF) <= 1021 {
		goto cx
	}
	b3 = base.F64_abs(d)
	b4 = base.F64_sub(base.F64_add(base.F64_add(b3, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), b3)
	if base.F64_gt(b4, float64(0.5)) != 0 {
		goto cy
	}
	gi = base.F64_add(b3, b4)
	if base.F64_le(b4, float64(-0.5)) == 0 {
		b5 = gi
		goto F
	}
	b5 = base.F64_add(gi, float64(1))
F:
	if gI < 0 {
		goto cz
	}
	gj = b5
cA:
	gk = gj
	goto ca
cx:
	aY = base.F64_mul(d, float64(0))
	goto cb
cy:
	b5 = base.F64_add(base.F64_add(b3, b4), float64(-1))
	goto F
cz:
	gj = base.F64_neg(b5)
	goto cA
cc:
	gl = float64(-1)
	goto cd
ce:
	eI = base.B2i32(base.F64_ge(base.F64_add(aY, float64(-0.5)), d) == eG)
	goto cf
cg:
	gm = aY
	goto ch
aR:
	eM = 0
	jD = m.G1
	if jD == 2 {
		goto cB
	}
	dv = aZ
	cR = eM
cC:
	jJ = m.G1
	if jJ == 2 {
		goto cD
	}
	cS = eM
cE:
	jQ = m.G1
	eO = 0
	if base.B2i32(jQ == eO)|base.B2i32(cS == eO) != 0 {
		goto cF
	}
	bs = cR
cG:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(cS == 1) != 0 {
		goto cH
	}
	eQ = bs
cI:
	jW = m.G1
	if jW == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	j6 = m.G1
	if j6 == 1 {
		o = bq
		p = br
		q = cQ
		w = aZ
		r = e
		s = l
		t = k
		u = 8
		goto b
	}
	cT = eU
	goto aS
cB:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 12
	jH = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(jH)))
	nV = *(*float64)(unsafe.Add(a, uint32(eN)))
	jI = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	dv = nV
	cR = jI
	goto cC
H:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = eS
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*float64)(unsafe.Add(a, uint32(eT))) = dv
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = eR
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 12
	eU = 0
	goto G
cD:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	cS = jP
	goto cE
cF:
	m.StepsLeft = b - 1
	jR = Fn3194(m, dv)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		eR = cR
		eS = 0
		goto H
	}
	bs = jR
	goto cG
cH:
	m.StepsLeft = b - 1
	jU = Fn3162(m, bs)
	a = m.M
	b = m.StepsLeft
	eP = 1
	jV = m.G1
	if jV == eP {
		eR = bs
		eS = eP
		goto H
	}
	eQ = jU
	goto cI
cJ:
	eU = eQ
	goto G
aU:
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		g = J
		h = aG
		f = ac
		j = c
		i = e
		goto a
	}
	aH = z + 8
	eV = 2047
	cU = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>52)) & eV
	if cU != eV {
		goto cK
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 0 < aq {
		goto cL
	}
	bt = 0 - aq
	kb = base.I32_div_u_s(bt, int32(3))
	if uint32(kb+18) <= uint32(J) {
		g = J
		h = aG
		f = ac
		j = c
		i = bt
		goto a
	}
	eW = bt
	eX = int32(uint32(bt) >> 2)
cM:
	bu = base.B2i32(eX <= J)
	D = eW
	goto aV
cK:
	if cU != 0 {
		*(*int32)(unsafe.Add(a, uint32(aH))) = cU - 1022
		goto m
	}
	if base.F64_eq(c, float64(0)) == 0 {
		m.StepsLeft = b - 1
		nW = Fn9682(m, base.F64_mul(c, float64(1.8446744073709552e+19)), aH)
		a = m.M
		b = m.StepsLeft
		j9 = *(*int32)(unsafe.Add(a, uint32(aH)))
		*(*int32)(unsafe.Add(a, uint32(aH))) = j9 + -64
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	goto m
cL:
	if 17-int32(uint32(aq)>>2) <= J {
		g = J
		h = aG
		f = ac
		j = c
		i = aq
		goto a
	}
	ka = base.I32_div_u_s(aq, int32(3))
	eW = aq
	eX = ka ^ -1
	goto cM
aW:
	if bu != 0 {
		S = J
		at = bu
		aI = ac
		goto a4
	}
	eY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = eY
	kd = *(*int32)(unsafe.Add(a, _consts[49]))
	bv = eY
	K = kd
	goto aX
aY:
	cV = 0
	kf = m.G1
	if kf == 2 {
		goto cN
	}
	cW = bv
	bw = K
	bx = 4
	by = 20
	eZ = cV
	e0 = cV
cO:
	kq = m.G1
	if kq == 2 {
		goto cP
	}
	cX = cV
cQ:
	kx = m.G1
	if kx == 0 {
		goto cR
	}
	bz = cW
	bA = eZ
	cZ = e0
cS:
	kC = m.G1
	e2 = 0
	if base.B2i32(kC == e2)|base.B2i32(cX == e2) != 0 {
		goto cT
	}
	R = bz
cU:
	kF = m.G1
	kG = m.G1
	if kG != 0 {
		goto cV
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if R&3 != 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if bB&31 != 26 {
		goto n
	}
	if bB&127002 == 53274 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bB & -131078
	e6 = bB
	e7 = e4
cW:
	kI = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	e8 = e6
	e9 = e7
	fa = base.B2i32(kI&64 == 0)
cX:
	if fa != 0 {
		goto cY
	}
	fb = 1
cZ:
	if fb != 0 {
		goto c0
	}
c1:
	kL = m.G1
	if kL == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kV = m.G1
	if kV == 1 {
		o = bv
		p = K
		q = ac
		w = c
		r = D
		s = l
		t = k
		u = 9
		goto b
	}
	y = fh
	goto aZ
cN:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 24
	kj = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(ar)))
	kl = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	km = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	kp = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cW = kk
	bw = kp
	bx = kl
	by = km
	eZ = kn
	e0 = ko
	goto cO
J:
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = fg
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 4
	kR = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(as))) = fd
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = fe
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = cZ
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 24
	fh = 0
	goto I
cP:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	cX = kw
	goto cQ
cR:
	ky = m.G0
	cY = ky - 16
	m.G0 = cY
	e1 = 12
	kz = *(*int32)(unsafe.Add(a, uint32(cW+28)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz+e1)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA+328)))
	bz = kB
	bA = cY
	cZ = cY + e1
	goto cS
cT:
	e3 = 1
	m.StepsLeft = b - 1
	kD = Fn4354(m, bz, bw, bx, e3, by, cZ)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == e3 {
		fd = bz
		fe = bx
		ff = by
		fg = 0
		goto J
	}
	R = kD
	goto cU
cV:
	e8 = bx
	e9 = by
	fa = bw
	goto cX
n:
	bC = int32(uint32(e4-12) >> 2)
	c0 = 127
	kH = base.B2i32(uint32(bC) < uint32(c0))
	if uint32(bC) < uint32(c0) {
		goto c3
	}
	e5 = c0
c4:
	*(*int32)(unsafe.Add(a, uint32(R+8))) = e5<<19 | 1610612736
	e6 = kH
	e7 = bC
	goto cW
c3:
	e5 = bC
	goto c4
cY:
	fb = kF
	goto cZ
c0:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(cX == 1) != 0 {
		goto c5
	}
c6:
	goto c1
c5:
	m.StepsLeft = b - 1
	Fn4355(m, R)
	a = m.M
	b = m.StepsLeft
	fc = 1
	kK = m.G1
	if kK == fc {
		fd = R
		fe = e8
		ff = e9
		fg = fc
		goto J
	}
	goto c6
c2:
	m.G0 = bA + 16
	fh = R
	goto I
a0:
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 0
	kX = base.B2i32(y == 0)
	if y == 0 {
		g = kX
		h = K
		f = y
		j = c
		i = D
		goto a
	}
	fi = y & 3
	if fi != 0 {
		g = fi
		h = K
		f = y
		j = c
		i = D
		goto a
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	c1 = kY & 8
	if c1 != 0 {
		g = c1
		h = K
		f = y
		j = c
		i = D
		goto a
	}
	bD = c1
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn8322(m, y)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		o = bD
		p = K
		q = y
		w = c
		r = D
		s = l
		t = k
		u = 10
		goto b
	}
	goto a3
a5:
	fj = at
	goto a6
a7:
	fk = k2
	goto a8
a9:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(n == 11) != 0 {
		goto c7
	}
	dc = aI
c8:
	m1 = m.G1
	if m1 == 0 {
		g = S
		h = at
		f = dc
		j = c
		i = D
		goto a
	}
	ax = dc
	goto ba
c7:
	k5 = m.G1
	if k5 == 2 {
		goto c9
	}
	bF = aI
	ad = S
	au = l
	c2 = Y
da:
	le = m.G1
	if le == 2 {
		goto db
	}
	aJ = Y
dc:
	ll = m.G1
	fl = 0
	if base.B2i32(ll == fl)|base.B2i32(aJ == fl) != 0 {
		goto dd
	}
	aK = bF
de:
	lo = m.G1
	lp = m.G1
	if lp != 0 {
		goto df
	}
	fm = base.B2i32(ad+1073741824 < 0)
dg:
	if lo|fm != 0 {
		goto dh
	}
	fy = 1
	bI = ad<<(uint(fy)%32) | fy
di:
	lX = m.G1
	if lX == 0 {
		goto dj
	}
	bJ = au
dk:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(aJ == 2) != 0 {
		goto dl
	}
	bK = aK
dm:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(aJ == 3) != 0 {
		goto dn
	}
	fJ = bK
do:
	mQ = m.G1
	if mQ == 0 {
		fK = fJ
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m0 = m.G1
	if m0 == 1 {
		o = S
		p = at
		q = aI
		w = c
		r = D
		s = l
		t = k
		u = 11
		goto b
	}
	dc = fK
	goto c8
c9:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 16
	k9 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(bE)))
	lb = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = la
	ad = ld
	au = lb
	c2 = lc
	goto da
f:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = bO
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bL
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = c2
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 16
	fK = 0
	goto K
db:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	aJ = lk
	goto dc
dd:
	m.StepsLeft = b - 1
	lm = Fn6779(m, bF)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		bL = bF
		bM = ad
		bN = au
		bO = 0
		goto f
	}
	aK = lm
	goto de
df:
	fm = c2
	goto dg
dh:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(aJ == 1) != 0 {
		goto dp
	}
	fx = ad
dq:
	bI = fx
	goto di
dp:
	c3 = 0
	lr = m.G1
	if lr == 2 {
		goto dr
	}
	aL = ad
	fn = c3
	fo = c3
ds:
	lz = m.G1
	if lz == 2 {
		goto dt
	}
	fp = c3
du:
	lG = m.G1
	if lG == 0 {
		goto dv
	}
	bG = fn
	bH = fo
dw:
	lI = m.G1
	fr = 0
	if base.B2i32(lI == fr)|base.B2i32(fp == fr) != 0 {
		goto dx
	}
	ae = bG
dy:
	lL = m.G1
	if lL == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fw = 1
	lW = m.G1
	if lW == fw {
		bL = aK
		bM = ad
		bN = au
		bO = fw
		goto f
	}
	fx = fv
	goto dq
dr:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 12
	lv = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(c4)))
	lx = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	aL = lw
	fn = lx
	fo = ly
	goto ds
dA:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = 0
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aL
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = bH
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 12
	fv = 0
	goto L
dt:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	fp = lF
	goto du
dv:
	fq = aL >> 31
	lH = *(*int32)(unsafe.Add(a, _consts[51]))
	bG = lH
	bH = fq ^ aL - fq
	goto dw
dx:
	c5 = 1
	m.StepsLeft = b - 1
	lJ = Fn3147(m, bG, c5, c5)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == c5 {
		goto dA
	}
	ae = lJ
	goto dy
dz:
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if c6&16384 != 0 {
		goto dB
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = bH
	ft = c6
	fu = 1
dC:
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = fu
	if aL < 0 {
		goto dD
	}
dE:
	fv = ae
	goto L
dB:
	fs = c6&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ae))) = fs
	ft = fs
	fu = bH
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ft & -8193
	goto dE
dj:
	if au != 0 {
		goto dF
	}
	fz = 3787
dG:
	if au == 1 {
		goto dH
	}
	fA = fz
dI:
	bJ = fA
	goto dk
dF:
	fz = 3786
	goto dG
dH:
	fA = 3785
	goto dI
dl:
	m.StepsLeft = b - 1
	lZ = Fn6778(m, aK, bI, bJ)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		bL = aK
		bM = bI
		bN = bJ
		bO = 2
		goto f
	}
	bK = lZ
	goto dm
dn:
	c8 = 0
	gn = float64(0)
	l5 = m.G1
	if l5 == 2 {
		goto dJ
	}
	T = bK
	fB = c8
	fC = c8
	a0 = gn
	az = gn
dK:
	md = m.G1
	if md == 2 {
		goto dL
	}
	av = c8
dM:
	mk = m.G1
	if mk == 0 {
		goto dN
	}
	c9 = fB
	U = fC
dO:
	ml = m.G1
	if ml == 0 {
		goto dP
	}
	aN = c9
dQ:
	mp = m.G1
	fG = 0
	if base.B2i32(mp == fG)|base.B2i32(av == fG) != 0 {
		goto dR
	}
	b6 = a0
dS:
	mr = m.G1
	if mr == 0 {
		goto dT
	}
	aO = T
dU:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(av == 1) != 0 {
		goto dV
	}
	b7 = az
dW:
	mv = m.G1
	if mv != 0 {
		goto dX
	}
	b8 = base.F64_div(b6, b7)
dY:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(av == 2) != 0 {
		goto dZ
	}
	da = aO
d0:
	mz = m.G1
	if mz == 0 {
		goto d1
	}
	aP = da
	aQ = aN
	b9 = b8
	ca = b7
M:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(av == 3) != 0 {
		goto d2
	}
	dw = b9
d3:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(av == 4) != 0 {
		goto d4
	}
	fI = aP
d5:
	mF = m.G1
	if mF == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	mP = m.G1
	if mP == 1 {
		bL = bK
		bM = bI
		bN = bJ
		bO = 3
		goto f
	}
	fJ = db
	goto do
dJ:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 28
	l9 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(l9)))
	ma = *(*int32)(unsafe.Add(a, uint32(aM)))
	mb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	nX = *(*float64)(unsafe.Add(a, uint32(aM)+20))
	nY = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	T = ma
	fB = mb
	fC = mc
	a0 = nY
	az = nX
	goto dK
d:
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = aT
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 4
	mL = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	*(*float64)(unsafe.Add(a, uint32(aU)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = U
	*(*float64)(unsafe.Add(a, uint32(aU)+20)) = a2
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 28
	db = 0
	goto o
dL:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	av = mj
	goto dM
dN:
	fD = *(*int32)(unsafe.Add(a, uint32(T+12)))
	c9 = fD & 1
	U = fD
	goto dO
dP:
	if c9 == 0 {
		goto d7
	}
d8:
	L = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if L&1 != 0 {
		aP = T
		aQ = L
		b9 = a0
		ca = az
		goto M
	}
	if L == 0 {
		aw = L
		goto e
	}
	if L&2 != 0 {
		aw = L
		goto e
	}
	mo = *(*int32)(unsafe.Add(a, uint32(L)))
	if mo&31 == 10 {
		aP = T
		aQ = L
		b9 = a0
		ca = az
		goto M
	}
	aw = L
e:
	aN = aw
	goto dQ
d7:
	mm = base.B2i32(U == 0)
	if U == 0 {
		aw = mm
		goto e
	}
	fE = U & 2
	if fE != 0 {
		aw = fE
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(U)))
	mn = base.B2i32(fF&31 != 10)
	if fF&31 != 10 {
		aw = mn
		goto e
	}
	goto d8
dR:
	m.StepsLeft = b - 1
	nZ = Fn6009(m, U)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		aR = T
		aS = aN
		a1 = a0
		a2 = az
		aT = 0
		goto d
	}
	b6 = nZ
	goto dS
dT:
	ms = *(*int32)(unsafe.Add(a, uint32(T+16)))
	aO = ms
	goto dU
dV:
	m.StepsLeft = b - 1
	n0 = Fn6009(m, aO)
	a = m.M
	b = m.StepsLeft
	fH = 1
	mu = m.G1
	if mu == fH {
		aR = aO
		aS = aN
		a1 = b6
		a2 = az
		aT = fH
		goto d
	}
	b7 = n0
	goto dW
dX:
	b8 = b6
	goto dY
dZ:
	m.StepsLeft = b - 1
	mx = Fn5779(m, b8)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		aR = aO
		aS = aN
		a1 = b8
		a2 = b7
		aT = 2
		goto d
	}
	da = mx
	goto d0
d1:
	db = da
	goto o
d2:
	m.StepsLeft = b - 1
	n1 = Fn5833(m, U, aQ)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		aR = aP
		aS = aQ
		a1 = b9
		a2 = ca
		aT = 3
		goto d
	}
	dw = n1
	goto d3
d4:
	m.StepsLeft = b - 1
	mD = Fn5779(m, dw)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		aR = aP
		aS = aQ
		a1 = dw
		a2 = ca
		aT = 4
		goto d
	}
	fI = mD
	goto d5
d6:
	db = fI
	goto o
bb:
	m.StepsLeft = b - 1
	C = Fn9692(m, float64(10), base.F64_convert_i32_u(S))
	a = m.M
	b = m.StepsLeft
	switch l {
	case 0:
		goto d9
	case 1:
		goto ea
	default:
	}
	ci = base.F64_mul(C, c)
	gM = base.I64_reinterpret_f64(ci)
	fQ = base.I32_wrap_i64(int64(uint64(gM)>>52)) & 2047
	if uint32(fQ) <= 1074 {
		goto eb
	}
	gC = ci
ec:
	a5 = gC
ed:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ee
	}
	fS = base.F64_le(base.F64_div(base.F64_add(a5, float64(0.5)), C), c)
	fT = fS
	de = base.B2i32(fS == 0)
	gD = float64(1)
ef:
	if de != 0 {
		goto eg
	}
	gE = base.F64_add(a5, gD)
eh:
	aV = fT
	aW = de
	a6 = gE
g:
	df = aV
	dg = aW
	cm = base.F64_div(a6, C)
	goto bc
d9:
	ce = base.F64_mul(C, c)
	gL = base.I64_reinterpret_f64(ce)
	fM = base.I32_wrap_i64(int64(uint64(gL)>>52)) & 2047
	if uint32(fM) <= 1074 {
		goto ei
	}
	gx = ce
ej:
	X = gx
ek:
	fN = base.F64_eq(C, float64(1))
	if fN != 0 {
		aV = fN
		aW = ax
		a6 = X
		goto g
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto el
	}
	fP = base.F64_ge(base.F64_div(base.F64_add(X, float64(-0.5)), C), c)
	if fP != 0 {
		goto em
	}
	gz = X
en:
	aV = fP
	aW = ax
	a6 = gz
	goto g
ea:
	m3 = m.G0
	bQ = m3 - 16
	m.G0 = bQ
	bR = bQ + 8
	ai = base.I64_reinterpret_f64(c)
	dd = base.I32_wrap_i64(int64(uint64(ai)>>52)) & 2047
	fL = dd - 1023
	if 1075 <= uint32(dd) {
		goto eo
	}
	if uint32(dd) <= 1022 {
		goto ep
	}
	gJ = base.I64_extend_i32_u(fL)
	if ai<<(uint(gJ)%64)&4503599627370495 == 0 {
		goto eq
	}
	gK = int64(-4503599627370496) >> (uint(gJ) % 64) & ai
	*(*int64)(unsafe.Add(a, uint32(bR))) = gK
	gp = base.F64_sub(c, base.F64_reinterpret_i64(gK))
er:
	cb = gp
p:
	cc = base.F64_mul(C, cb)
	n2 = *(*float64)(unsafe.Add(a, uint32(bQ)+8))
	dx = base.F64_mul(C, n2)
	if base.F64_gt(c, float64(0)) != 0 {
		goto es
	}
	if base.F64_lt(c, float64(0)) == 0 {
		a4 = c
		goto h
	}
	dy = base.F64_ceil(cc)
	gs = base.F64_sub(dy, cc)
	if base.F64_gt(gs, float64(0.5)) != 0 {
		dA = float64(1)
		goto N
	}
	dz = base.F64_add(dx, dy)
	if base.F64_eq(gs, float64(0.5)) != 0 {
		goto O
	}
	if base.F64_ge(base.F64_div(base.F64_add(dz, float64(-0.5)), C), c) != 0 {
		goto O
	}
	dA = float64(0)
N:
	a4 = base.F64_sub(dy, dA)
h:
	m.G0 = bQ + 16
	aV = S
	aW = ax
	a6 = base.F64_add(dx, a4)
	goto g
eo:
	*(*float64)(unsafe.Add(a, uint32(bR))) = c
	if base.B2i32(fL == 1024)&base.B2i32(ai&4503599627370495 != 0) != 0 {
		gp = c
		goto er
	}
	cb = base.F64_reinterpret_i64(ai & int64(-9223372036854775807-1))
	goto p
ep:
	*(*int64)(unsafe.Add(a, uint32(bR))) = ai & int64(-9223372036854775807-1)
	cb = c
	goto p
eq:
	*(*float64)(unsafe.Add(a, uint32(bR))) = c
	cb = base.F64_reinterpret_i64(ai & int64(-9223372036854775807-1))
	goto p
es:
	a3 = base.F64_floor(cc)
	gq = base.F64_sub(cc, a3)
	if base.F64_gt(gq, float64(0.5)) != 0 {
		goto et
	}
	cd = base.F64_add(dx, a3)
	if base.F64_eq(gq, float64(0.5)) != 0 {
		goto P
	}
	if base.F64_le(base.F64_div(base.F64_add(cd, float64(0.5)), C), c) != 0 {
		goto P
	}
	a4 = base.F64_add(a3, float64(0))
	goto h
et:
	a4 = base.F64_add(a3, float64(1))
	goto h
P:
	gr = base.F64_trunc(base.F64_mul(cd, float64(0.5)))
	a4 = base.F64_add(a3, base.F64_copysign(base.F64_sub(cd, base.F64_add(gr, gr)), cd))
	goto h
O:
	gt = base.F64_neg(dz)
	gu = base.F64_trunc(base.F64_mul(dz, float64(-0.5)))
	dA = base.F64_copysign(base.F64_sub(gt, base.F64_add(gu, gu)), gt)
	goto N
ei:
	if uint32(fM) <= 1021 {
		goto eu
	}
	cf = base.F64_abs(ce)
	cg = base.F64_sub(base.F64_add(base.F64_add(cf, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), cf)
	if base.F64_gt(cg, float64(0.5)) != 0 {
		goto ev
	}
	gv = base.F64_add(cf, cg)
	if base.F64_le(cg, float64(-0.5)) == 0 {
		ch = gv
		goto Q
	}
	ch = base.F64_add(gv, float64(1))
Q:
	if gL < 0 {
		goto ew
	}
	gw = ch
ex:
	gx = gw
	goto ej
eu:
	X = base.F64_mul(ce, float64(0))
	goto ek
ev:
	ch = base.F64_add(base.F64_add(cf, cg), float64(-1))
	goto Q
ew:
	gw = base.F64_neg(ch)
	goto ex
el:
	fO = base.F64_le(base.F64_div(base.F64_add(X, float64(0.5)), C), c)
	if fO != 0 {
		goto ey
	}
	gy = X
ez:
	aV = fO
	aW = ax
	a6 = gy
	goto g
ey:
	gy = base.F64_add(X, float64(1))
	goto ez
em:
	gz = base.F64_add(X, float64(-1))
	goto en
eb:
	if uint32(fQ) <= 1021 {
		goto eA
	}
	cj = base.F64_abs(ci)
	ck = base.F64_sub(base.F64_add(base.F64_add(cj, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), cj)
	if base.F64_gt(ck, float64(0.5)) != 0 {
		goto eB
	}
	gA = base.F64_add(cj, ck)
	if base.F64_le(ck, float64(-0.5)) == 0 {
		cl = gA
		goto R
	}
	cl = base.F64_add(gA, float64(1))
R:
	if gM < 0 {
		goto eC
	}
	gB = cl
eD:
	gC = gB
	goto ec
eA:
	a5 = base.F64_mul(ci, float64(0))
	goto ed
eB:
	cl = base.F64_add(base.F64_add(cj, ck), float64(-1))
	goto R
eC:
	gB = base.F64_neg(cl)
	goto eD
ee:
	fR = base.F64_ge(base.F64_div(base.F64_add(a5, float64(-0.5)), C), c)
	fT = fR
	de = base.B2i32(fR == 0)
	gD = float64(-1)
	goto ef
eg:
	gE = a5
	goto eh
bd:
	bS = 0
	m5 = m.G1
	if m5 == 2 {
		goto eE
	}
	dB = cm
	fU = bS
	fV = bS
	fW = bS
eF:
	nd = m.G1
	if nd == 2 {
		goto eG
	}
	dh = bS
eH:
	nk = m.G1
	if nk == 0 {
		goto eI
	}
	bU = fU
	bV = fV
	dj = fW
eJ:
	nn = m.G1
	fY = 0
	if base.B2i32(nn == fY)|base.B2i32(dh == fY) != 0 {
		goto eK
	}
	V = bU
eL:
	nq = m.G1
	if nq == 0 {
		goto eM
	}
	dk = bV
eN:
	nr = m.G1
	if nr == 0 {
		goto eO
	}
eP:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(dh == 1) != 0 {
		goto eQ
	}
i:
	nv = m.G1
	if nv == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	nF = m.G1
	if nF == 1 {
		o = df
		p = at
		q = dg
		w = cm
		r = D
		s = l
		t = k
		u = 12
		goto b
	}
	f4 = f3
	goto be
eE:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 20
	m9 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(m9)))
	n3 = *(*float64)(unsafe.Add(a, uint32(bT)))
	na = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	nb = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	nc = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	dB = n3
	fU = nc
	fV = na
	fW = nb
	goto eF
T:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = f2
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*float64)(unsafe.Add(a, uint32(bW))) = dB
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = f0
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = f1
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = dj
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 20
	f3 = 0
	goto S
eG:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	dh = nj
	goto eH
eI:
	nl = m.G0
	di = nl - 16
	m.G0 = di
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = fX
	nm = *(*int32)(unsafe.Add(a, _consts[49]))
	bU = fX
	bV = nm
	dj = di
	goto eJ
eK:
	m.StepsLeft = b - 1
	no = Fn4356(m, bU, bV, 4, 20)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		f0 = bU
		f1 = bV
		f2 = 0
		goto T
	}
	V = no
	goto eL
eM:
	*(*float64)(unsafe.Add(a, uint32(V+12))) = dB
	dk = base.B2i32(V == 0)
	goto eN
eO:
	if dk != 0 {
		goto i
	}
	if V&3 != 0 {
		goto i
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if ns&8 != 0 {
		goto i
	}
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn8322(m, V)
	a = m.M
	b = m.StepsLeft
	fZ = 1
	nu = m.G1
	if nu == fZ {
		f0 = V
		f1 = dk
		f2 = fZ
		goto T
	}
	goto i
eR:
	m.G0 = dj + 16
	f3 = V
	goto S
bf:
	m.G0 = z + 16
	m.StepsLeft = b
	return f
bg:
	f5 = 1
	m.StepsLeft = b - 1
	Fn8492(m, bX, 0, f5)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == f5 {
		o = bX
		p = dl
		q = dm
		w = dC
		r = dn
		s = do
		t = dp
		u = 13
		goto b
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, hh, hi, hj, hk, hl, x, hm, hn, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, d, D, E, aD, ak, dJ, b9, ca, dK, cb int32
	var cc, ar, a4, aE, S, hB, hC, hD, hE, hF, hG, hH, h, hI, hJ, dL int32
	var hK, a5, e, hL, dM, hM, hN, c, hO, dN, dO, dP, dQ, hP, dR, hQ int32
	var cd, ce, cf, cg, hR, hS, ch, dS, aF, a6, ci, hT, cj, dT, dU, dV int32
	var hU, ck, a7, hV, hW, dW, a8, a9, ba, cl, cm, hX, bb, hY, hZ, h0 int32
	var h1, h2, cn, h3, h4, h5, bc, dX, dY, h6, h7, h8, h9, ia, ib, ic int32
	var dZ, id, ie, d0, d1, ig, co, aG, d2, ih, ii, cp, ij, d3, ik, il int32
	var im, in, io, ip, iq, ir, is, cq, it, iu, iv, d4, d5, iw, g, ix int32
	var iy, cr, d6, iz, iA, d7, iB, iC, cs, d8, as, bd, at, f, iD, be int32
	var iE, iF, d9, iG, ea, eb, aH, aI, bf, iH, bg, iI, iJ, iK, iL, ct int32
	var iM, ec, ed, cu, iN, iO, ee, ef, eg, eh, aJ, aB, ei, ej, aK, ek int32
	var iP, el, em, iQ, en, T, A, P, iR, eo, bh, iS, iT, iU, iV, iW int32
	var iX, iY, cv, cw, iZ, cx, i0, i1, i2, i3, i4, ep, i5, i6, eq, er int32
	var i7, i8, i9, ja, jb, jc, jd, es, je, jf, et, jg, eu, bi, aL, jh int32
	var ji, ev, jj, jk, jl, jm, jn, jo, jp, jq, jr, ew, js, jt, ju, ex int32
	var jv, ey, bj, bk, jw, cy, bl, jx, au, jy, jz, jA, jB, jC, U, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, H, aM, cz, bm, cA, ez, eA, eB int32
	var cB, jM, jN, jO, jP, jQ, jR, jS, cC, jT, jU, eC, jV, jW, jX, eD int32
	var eE, jY, jZ, bn, bo, cD, cE, j0, eF, j1, j2, eG, j3, eH, j4, j5 int32
	var eI, j6, j7, j8, bp, cF, cG, cH, j9, ka, eJ, kb, eK, kc, eL, eM int32
	var eN, eO, eP, kd, ke, kf, kg, kh, ki, V, kj, kk, kl, km, W, X int32
	var Y, kn, eQ, bq, eR, cI, eS, eT, eU, eV, al, Z, eW, eX, eY, am int32
	var eZ, e0, ko, e1, e2, kp, e3, e4, B, an, av, aN, y, kq, e5, br int32
	var kr, ks, kt, ku, kv, kw, cJ, cK, kx, cL, ky, kz, kA, kB, kC, e6 int32
	var kD, kE, e7, e8, kF, kG, kH, kI, kJ, kK, kL, e9, kM, kN, fa, kO int32
	var fb, bs, aO, kP, kQ, fc, kR, kS, kT, kU, kV, kW, kX, kY, kZ, fd int32
	var k0, k1, k2, fe, k3, ff, bt, bu, k4, bv, cM, k5, aw, k6, k7, k8 int32
	var k9, la, aa, lb, lc, ld, le, lf, lg, lh, li, lj, I, aP, cN, bw int32
	var cO, fg, fh, fi, cP, lk, ll, lm, ln, lo, lp, lq, cQ, lr, ls, fj int32
	var lt, lu, lv, fk, fl, lw, lx, bx, by, cR, cS, ly, fm, lz, lA, fn int32
	var lB, fo, lC, lD, fp, lE, lF, lG, bz, cT, cU, cV, lH, lI, fq, lJ int32
	var fr, lK, fs, ft, fu, fv, fw, lL, lM, lN, lO, lP, lQ, ab, lR, lS int32
	var lT, lU, lV, fx, lW, fy, fz, ao, ap, i, lX, fA, w, bA, lY, bB int32
	var aC, lZ, l5, cW, l6, l7, l8, l9, ma, fB, mb, mc, fC, fD, md, me int32
	var mf, mg, mh, mi, mj, fE, mk, ml, fF, mm, fG, bC, aQ, mn, mo, fH int32
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, fI, my, mz, mA, fJ, mB, fK int32
	var bD, mC, aR, mD, ax, mE, mF, mG, mH, mI, ac, mJ, mK, mL, mM, mN int32
	var mO, mP, mQ, mR, J, aS, cX, bE, cY, fL, fM, fN, cZ, mS, mT, mU int32
	var mV, mW, mX, mY, c0, mZ, m0, fO, m1, m2, m3, fP, fQ, m4, m5, bF int32
	var bG, c1, c2, m6, fR, m7, m8, fS, m9, fT, na, nb, fU, nc, nd, ne int32
	var bH, c3, c4, c5, nf, ng, fV, nh, fW, ni, fX, fY, fZ, f0, f1, nj int32
	var nk, nl, nm, nn, no, ad, np, nq, nr, ns, nt, c6, bI, nu, f2, nv int32
	var c7, c8, nw, f3, f4, aT, K, Q, R, nx, c9, f5, ny, bJ, nz, f6 int32
	var aU, nA, bK, da, nB, ay, nC, nD, nE, nF, nG, ae, nH, nI, nJ, nK int32
	var nL, nM, nN, nO, nP, L, aV, db, bL, dc, f7, f8, f9, dd, nQ, nR int32
	var nS, nT, nU, nV, nW, de, nX, nY, ga, nZ, n0, n1, gb, gc, n2, n3 int32
	var bM, bN, df, dg, n4, gd, n5, n6, ge, n7, gf, n8, n9, gg, oa, ob int32
	var oc, bO, dh, di, dj, od, oe, gh, of, gi, og, gj, gk, gl, gm, gn int32
	var oh, oi, oj, ok, ol, om, af, on, oo, op, oq, bP, aq, or, os, ot int32
	var bQ, ou, ov, ow, bR, ox, bS, oy, gp, aW, oz, bT, dk, oA, az, oB int32
	var oC, oD, oE, oF, ag, oG, oH, oI, oJ, oK, oL, oM, oN, oO, N, aX int32
	var dl, bU, dm, gq, gr, gs, dn, oP, oQ, oR, oS, oT, oU, oV, do, oW int32
	var oX, gt, oY, oZ, o0, gu, gv, o1, o2, bV, bW, dp, dq, o3, gw, o4 int32
	var o5, gx, o6, gy, o7, o8, gz, o9, pa, pb, bX, dr, ds, dt, pc, pd int32
	var gA, pe, gB, pf, gC, gD, gE, gF, gG, pg, ph, pi, pj, pk, pl, ah int32
	var pm, pn, po, pp, bY, aY, pq, pr, ps, bZ, pt, pu, gH, aZ, pv, b0 int32
	var pw, b1, px, gI, a0, gJ, du, dv, py, aA, pz, pA, pB, pC, pD, ai int32
	var pE, pF, pG, pH, pI, pJ, pK, pL, pM, O, a1, dw, b2, dx, gK, gL int32
	var gM, dy, pN, pO, pP, pQ, pR, pS, pT, dz, pU, pV, gN, pW, pX, pY int32
	var gO, gP, pZ, p0, b3, b4, dA, dB, p1, gQ, p2, p3, gR, p4, gS, p5 int32
	var p6, gT, p7, p8, p9, b5, dC, dD, dE, qa, qb, gU, qc, gV, qd, gW int32
	var gX, gY, gZ, g0, qe, qf, qg, qh, qi, qj, aj, qk, ql, qm, qn, b6 int32
	var a2, qo, qp, qq, b7, qr, qs, g1, dF, qt, qu, b8, qv, qw, qx, C int32
	var qy, g2, g3, qz, qA, g4, dG, g5, g6, g7, dH, g8, g9, ha, hb, qB int32
	var qC, dI, qD, qE, qF, F, qG, hc, hd, qH, qI, qJ, j, k, l, n int32
	var o, p, q, r, s, t, u, v, qK, qL, qM, qN, qO, qP, z, qQ int32
	var qR, qS int32
	var he, qT, qU, a3, hf, qV, qW, hg, qX, qY int64
	G = 0
	hh = m.G1
	if hh == 2 {
		goto B
	}
	d = l0
	D = l1
	E = l2
	aD = l3
	ak = l4
	dJ = G
	b9 = G
	ca = G
	dK = G
	cb = G
	cc = G
	ar = G
	a4 = G
	aE = G
	S = G
C:
	hB = m.G1
	if hB == 2 {
		goto D
	}
	h = G
E:
	hI = m.G1
	if hI == 0 {
		goto F
	}
	a5 = dJ
	e = dK
G:
	hL = m.G1
	dM = 0
	if base.B2i32(hL == dM)|base.B2i32(h == dM) != 0 {
		goto H
	}
	c = cb
I:
	hO = m.G1
	if hO == 0 {
		goto J
	}
	cd = a5
	ce = b9
	cf = ca
	cg = cc
K:
	hR = m.G1
	if hR == 0 {
		goto L
	}
	aF = aD
	a6 = cd
	ci = cg
M:
	hT = m.G1
	if hT == 0 {
		goto N
	}
	a8 = a6
	a9 = ce
	ba = cf
	cl = ci
	cm = a4
O:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	g = aE
Q:
	ix = m.G1
	if ix == 0 {
		goto R
	}
	as = aF
	bd = a8
	at = cl
	f = cm
S:
	iD = m.G1
	if iD == 0 {
		goto T
	}
	be = bd
U:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(h == 2) != 0 {
		goto V
	}
W:
	d9 = be
X:
	iG = m.G1
	if iG == 0 {
		goto Y
	}
	aH = d9
	aI = a9
	bf = ba
Z:
	iH = m.G1
	if iH == 0 {
		goto aa
	}
	bg = as
ab:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(h == 3) != 0 {
		goto ac
	}
ad:
	iK = m.G1
	if iK == 0 {
		goto ae
	}
	ct = bg
af:
	iM = m.G1
	if iM == 0 {
		goto ag
	}
	ed = ct
ah:
	cu = ed
ai:
	iN = m.G1
	if iN == 0 {
		goto aj
	}
	ef = cu
	eg = aH
	eh = at
ak:
	aJ = ef
	aB = eg
	ei = aI
	ej = bf
	aK = eh
	ek = ar
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = m.G1
	if iP == 0 {
		goto am
	}
	T = ei
	A = ej
	P = ek
an:
	iR = m.G1
	if iR == 0 {
		goto ao
	}
	cv = T
	cw = P
ap:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(h == 4) != 0 {
		goto aq
	}
	ey = cv
ar:
	bj = ey
	bk = cw
h:
	jw = m.G1
	if jw == 0 {
		goto as
	}
	cy = bj
	bl = A
at:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(h == 5) != 0 {
		goto au
	}
av:
	W = cy
	X = bl
	Y = bk
b:
	kn = m.G1
	if kn == 0 {
		goto aw
	}
	eS = aJ
	eT = aB
	eU = W
	eV = aK
ax:
	al = D
	Z = eS
	eW = eT
	eX = eU
	eY = X
	am = eV
	eZ = Y
	e0 = S
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = m.G1
	if ko == 0 {
		goto az
	}
	B = eW
	an = eX
	av = eY
	aN = eZ
	y = e0
aA:
	kq = m.G1
	if kq == 0 {
		goto aB
	}
	cJ = B
	cK = an
aC:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(h == 6) != 0 {
		goto aD
	}
	ff = cJ
aE:
	bt = ff
	bu = cK
i:
	k4 = m.G1
	if k4 == 0 {
		goto aF
	}
	bv = bt
	cM = av
aG:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(h == 7) != 0 {
		goto aH
	}
aI:
	lV = m.G1
	if lV == 0 {
		goto aJ
	}
	fy = bv
	fz = bu
aK:
	ao = fy
	ap = fz
	i = cM
c:
	lX = m.G1
	if lX == 0 {
		goto aL
	}
	w = ap
	bA = aN
aM:
	lY = m.G1
	if lY == 0 {
		goto aN
	}
	bB = ao
	aC = bA
aO:
	lZ = m.G1
	if lZ == 0 {
		goto aP
	}
aQ:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(h == 8) != 0 {
		goto aR
	}
	fK = bB
aS:
	bD = fK
j:
	mC = m.G1
	if mC == 0 {
		goto aT
	}
	aR = bD
aU:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(h == 9) != 0 {
		goto aV
	}
aW:
	nt = m.G1
	if nt == 0 {
		c7 = aR
		c8 = aC
		goto k
	}
	c6 = aR
	bI = aC
aX:
	nu = m.G1
	if nu == 0 {
		goto aY
	}
	c7 = c6
	c8 = bI
k:
	nw = m.G1
	if nw == 0 {
		goto aZ
	}
	f3 = Z
	f4 = c7
a0:
	aT = f3
	K = f4
	Q = am
	R = c8
a1:
	nx = m.G1
	if nx == 0 {
		goto a2
	}
	f5 = al
a3:
	ny = m.G1
	if ny != 0 {
		goto a4
	}
	bJ = base.B2i32(uint32(g) < 3904)
a5:
	nz = m.G1
	if nz == 0 {
		goto a6
	}
	bK = bJ
	da = aT
a7:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(h == 10) != 0 {
		goto a8
	}
a9:
	bP = bK
	aq = da
e:
	or = m.G1
	if or == 0 {
		goto ba
	}
	bQ = bP
bb:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(h == 11) != 0 {
		goto bc
	}
bd:
	ow = m.G1
	if ow != 0 {
		goto be
	}
	bR = base.B2i32(E == 0)
bf:
	ox = m.G1
	if ox == 0 {
		goto bg
	}
	bS = bR
bh:
	oy = m.G1
	if oy == 0 {
		goto bi
	}
	bT = bS
	dk = aq
bj:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(h == 12) != 0 {
		goto bk
	}
bl:
	bY = bT
	aY = dk
f:
	pq = m.G1
	if pq == 0 {
		goto bm
	}
	bZ = bY
bn:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(h == 13) != 0 {
		goto bo
	}
bp:
	gH = bZ
	aZ = aY
bq:
	pv = m.G1
	if pv != 0 {
		goto br
	}
	b0 = base.B2i32(f == 0)
bs:
	pw = m.G1
	if pw == 0 {
		goto bt
	}
	b1 = b0
bu:
	px = m.G1
	if px == 0 {
		goto bv
	}
	du = b1
	dv = aZ
bw:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(h == 14) != 0 {
		goto bx
	}
by:
	b6 = du
	a2 = dv
g:
	qo = m.G1
	if qo == 0 {
		goto bz
	}
	b7 = b6
bA:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(h == 15) != 0 {
		goto bB
	}
bC:
	g1 = b7
	dF = a2
bD:
	qt = m.G1
	if qt == 0 {
		goto bE
	}
	b8 = g1
bF:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(h == 16) != 0 {
		goto bG
	}
	C = dF
bH:
	qy = m.G1
	if qy == 0 {
		goto bI
	}
	g4 = b8
	dG = C
	g5 = K
	g6 = w
	g7 = i
	dH = Q
	g8 = R
	g9 = f
	ha = g
	hb = y
bJ:
	qB = m.G1
	if qB == 0 {
		goto bK
	}
	dI = g4
bL:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(h == 17) != 0 {
		goto bM
	}
	F = dG
bN:
	qG = m.G1
	if qG == 0 {
		goto bO
	}
d:
	qJ = m.G1
	if qJ == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 60
	hl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(x)))
	hn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(x)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(x)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(x)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ht = *(*int32)(unsafe.Add(a, uint32(x)+32))
	hu = *(*int32)(unsafe.Add(a, uint32(x)+36))
	hv = *(*int32)(unsafe.Add(a, uint32(x)+40))
	hw = *(*int32)(unsafe.Add(a, uint32(x)+44))
	hx = *(*int32)(unsafe.Add(a, uint32(x)+48))
	hy = *(*int32)(unsafe.Add(a, uint32(x)+52))
	hz = *(*int32)(unsafe.Add(a, uint32(x)+56))
	hA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = hm
	D = hA
	E = hn
	aD = ho
	ak = hp
	dJ = hq
	b9 = hr
	ca = hs
	dK = ht
	cb = hu
	cc = hv
	ar = hw
	a4 = hx
	aE = hy
	S = hz
	goto C
a:
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = v
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 4
	qP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = u
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 60
	m.StepsLeft = b
	return 0
D:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	h = hH
	goto E
F:
	hJ = m.G0
	dL = hJ - 128
	m.G0 = dL
	hK = *(*int32)(unsafe.Add(a, uint32(d+204)))
	a5 = hK
	e = dL
	goto G
H:
	m.StepsLeft = b - 1
	hM = Fn5759(m, a5, 71, 68)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		j = D
		k = aD
		l = a5
		n = b9
		o = ca
		p = cb
		q = cc
		r = ar
		s = a4
		t = aE
		u = S
		v = 0
		goto a
	}
	c = hM
	goto I
J:
	he = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = he
	*(*int64)(unsafe.Add(a, uint32(c+12))) = he
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 18176
	qT = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = qT
	qU = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = qU
	dN = 1
	dO = d + 208
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = dP + dN
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hP & 32767
	dR = c + 20
	*(*int32)(unsafe.Add(a, uint32(dR))) = dP
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c+24))) = a3
	*(*int64)(unsafe.Add(a, uint32(c+32))) = a3
	*(*int64)(unsafe.Add(a, uint32(c+40))) = a3
	*(*int64)(unsafe.Add(a, uint32(c+48))) = a3
	*(*int64)(unsafe.Add(a, uint32(c+56))) = a3
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = 0
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	cd = hQ & 16
	ce = dR
	cf = dQ
	cg = dN
	goto K
L:
	if cd != 0 {
		goto d
	}
	if aD == 3777 {
		goto bQ
	}
	ch = aD
	dS = cg
bR:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = D
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ch
	aF = ch
	a6 = base.B2i32(D == 0)
	ci = dS
	goto M
bQ:
	hS = 2
	*(*uint8)(unsafe.Add(a, uint32(c - -64))) = uint8(hS)
	ch = 0
	dS = 3
	goto bR
N:
	if a6 != 0 {
		g4 = D
		dG = aF
		g5 = a6
		g6 = ce
		g7 = cf
		dH = ci
		g8 = ar
		g9 = a4
		ha = aE
		hb = S
		goto bJ
	}
	cj = 0
	dT = *(*int32)(unsafe.Add(a, uint32(d+128)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = base.B2i32(uint32(dU) < 2)
	if dV == cj {
		goto bS
	}
	ck = cj
bT:
	a7 = *(*int32)(unsafe.Add(a, uint32(dT+4)))
	hV = base.B2i32(uint32(a7) < 2)
	if uint32(a7) < 2 {
		goto bU
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	dW = hW
bV:
	a8 = dW + ck
	a9 = a7
	ba = hV
	cl = ck
	cm = dV
	goto O
bS:
	hU = *(*int32)(unsafe.Add(a, uint32(dU+4)))
	ck = hU
	goto bT
bU:
	dW = cj
	goto bV
P:
	bb = 0
	hY = m.G1
	if hY == 2 {
		goto bW
	}
	bc = a8
	dX = bb
	dY = bb
bX:
	h6 = m.G1
	if h6 == 2 {
		goto bY
	}
	dZ = bb
bZ:
	id = m.G1
	if id == 0 {
		goto b0
	}
	co = dX
	aG = dY
	d2 = bb
b1:
	ih = m.G1
	if ih == 0 {
		goto b2
	}
	cp = bc
b3:
	ij = m.G1
	d3 = 0
	if base.B2i32(ij == d3)|base.B2i32(dZ == d3) != 0 {
		goto b4
	}
b5:
	il = m.G1
	if il == 0 {
		goto b6
	}
b7:
	im = m.G1
	if im == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d5 = 1
	iw = m.G1
	if iw == d5 {
		j = D
		k = aF
		l = a8
		n = a9
		o = ba
		p = c
		q = cl
		r = ar
		s = cm
		t = aE
		u = S
		v = d5
		goto a
	}
	g = d4
	goto Q
bW:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(cn)))
	h4 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	bc = h3
	dX = h5
	dY = h4
	goto bX
b9:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = 0
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = co
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 12
	d4 = 0
	goto l
bY:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	dZ = ic
	goto bZ
b0:
	ie = m.G0
	d0 = ie - 16
	m.G0 = d0
	d1 = 268369920 - bc
	ig = *(*int32)(unsafe.Add(a, _consts[54]))
	co = d1
	aG = d0
	d2 = base.B2i32(uint32(ig) <= uint32(d1))
	goto b1
b2:
	if d2 != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bc
	ii = *(*int32)(unsafe.Add(a, _consts[55]))
	cp = ii
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn3887(m, cp, 16889549, aG)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto b9
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	m.G0 = aG + 16
	d4 = co<<4 | 15
	goto l
R:
	iy = *(*int32)(unsafe.Add(a, uint32(d+128)))
	cr = *(*int32)(unsafe.Add(a, uint32(iy)))
	d6 = 0
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	if aF != 0 {
		goto ca
	}
	cs = d6
cb:
	d8 = 0
	as = base.B2i32(cs != d8) + base.B2i32(E != d8)
	bd = base.B2i32(iz&1 == d6)
	at = cr
	f = cs
	goto S
ca:
	iA = *(*int32)(unsafe.Add(a, uint32(cr)))
	d7 = 4
	iB = *(*int32)(unsafe.Add(a, uint32(cr+d7)))
	iC = *(*int32)(unsafe.Add(a, uint32(iA+iB<<2-d7)))
	cs = iC
	goto cb
T:
	if bd != 0 {
		d9 = bd
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = 16807454
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 14964
	be = e + 112
	goto U
V:
	m.StepsLeft = b - 1
	Fn6095(m, d, 17002605, be)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		j = D
		k = as
		l = be
		n = a9
		o = ba
		p = c
		q = at
		r = ar
		s = f
		t = g
		u = S
		v = 2
		goto a
	}
	goto W
Y:
	ea = at + 4
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aH = ea
	aI = eb
	bf = base.B2i32(as <= eb)
	goto Z
aa:
	if bf != 0 {
		ct = as
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = aI
	bg = e + 96
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn6234(m, d, 16966795, bg)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		j = D
		k = bg
		l = aH
		n = aI
		o = bf
		p = c
		q = at
		r = ar
		s = f
		t = g
		u = S
		v = 3
		goto a
	}
	goto ad
ae:
	iL = *(*int32)(unsafe.Add(a, uint32(aH)))
	cu = iL
	goto ai
ag:
	ec = aI - ct
	*(*int32)(unsafe.Add(a, uint32(aH))) = ec
	ed = ec
	goto ah
aj:
	iO = *(*int32)(unsafe.Add(a, uint32(at)))
	ee = iO + cu<<2
	ef = ee
	eg = D
	eh = ee
	goto ak
am:
	el = 24
	em = *(*int32)(unsafe.Add(a, uint32(aB+el)))
	iQ = *(*int32)(unsafe.Add(a, uint32(em)))
	en = int32(uint32(iQ)>>8) & 127
	T = em
	A = en
	P = en - el
	goto an
ao:
	switch P {
	case 0:
		goto cc
	case 1:
		goto cd
	case 2:
		goto ce
	case 3:
		goto cf
	case 4:
		goto cg
	case 5:
		goto ch
	case 6:
		goto ci
	default:
	}
	eo = 16920361
	bh = A - 113
	switch bh {
	case 0:
		bj = eo
		bk = bh
		goto h
	case 1:
		goto cj
	default:
	}
	cv = eo
	cw = bh
	goto ap
cj:
	bj = 16915915
	bk = bh
	goto h
ch:
	iY = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iY
	X = A
	Y = P
	goto b
ci:
	iX = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iX
	X = A
	Y = P
	goto b
cc:
	iW = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iW
	X = A
	Y = P
	goto b
ce:
	iV = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iV
	X = A
	Y = P
	goto b
cd:
	iU = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iU
	X = A
	Y = P
	goto b
cg:
	iT = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iT
	X = A
	Y = P
	goto b
cf:
	iS = *(*int32)(unsafe.Add(a, uint32(T+28)))
	W = iS
	X = A
	Y = P
	goto b
aq:
	cx = 0
	i0 = m.G1
	if i0 == 2 {
		goto ck
	}
	eq = cx
	er = cx
cl:
	i7 = m.G1
	if i7 == 2 {
		goto cm
	}
	es = cx
cn:
	je = m.G1
	if je == 0 {
		goto co
	}
	bi = eq
	aL = er
cp:
	jh = m.G1
	if jh == 0 {
		goto cq
	}
cr:
	ji = m.G1
	ev = 0
	if base.B2i32(ji == ev)|base.B2i32(es == ev) != 0 {
		goto cs
	}
ct:
	jk = m.G1
	if jk == 0 {
		goto cu
	}
cv:
	jl = m.G1
	if jl == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jv = m.G1
	if jv == 1 {
		j = D
		k = aJ
		l = aB
		n = cv
		o = A
		p = c
		q = aK
		r = cw
		s = f
		t = g
		u = S
		v = 4
		goto a
	}
	ey = ex
	goto ar
ck:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 8
	i4 = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	eq = i6
	er = i5
	goto cl
cx:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = 0
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = aL
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = bi
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 8
	ex = 0
	goto m
cm:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	es = jd
	goto cn
co:
	jf = m.G0
	et = jf - 16
	m.G0 = et
	if uint32(A) <= 111 {
		goto cy
	}
	eu = 0
cz:
	bi = eu
	aL = et
	goto cp
cy:
	jg = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[56])))
	eu = jg
	goto cz
cq:
	if bi != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = A
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn3907(m, 16905166, aL)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto cx
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.G0 = aL + 16
	ex = bi
	goto m
as:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bj
	cy = 0
	bl = e + 80
	goto at
au:
	au = 0
	jy = m.G1
	if jy == 2 {
		goto cA
	}
	H = d
	aM = au
	cz = 16817715
	bm = bl
	cA = au
	ez = au
	eA = au
	eB = au
	cB = au
cB:
	jM = m.G1
	if jM == 2 {
		goto cC
	}
	cC = au
cD:
	jT = m.G1
	if jT == 0 {
		goto cE
	}
	bn = aM
	bo = ez
	cD = eA
	cE = eB
cF:
	j0 = m.G1
	eF = 0
	if base.B2i32(j0 == eF)|base.B2i32(cC == eF) != 0 {
		goto cG
	}
	eG = bn
cH:
	j3 = m.G1
	if j3 == 0 {
		goto cI
	}
	bp = H
	cF = eG
	cG = cA
	cH = cB
cJ:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(cC == 1) != 0 {
		goto cK
	}
	eK = bp
cL:
	kc = m.G1
	if kc == 0 {
		goto cM
	}
n:
	km = m.G1
	if km == 1 {
		j = D
		k = aJ
		l = aB
		n = cy
		o = bl
		p = c
		q = aK
		r = bk
		s = f
		t = g
		u = S
		v = 5
		goto a
	}
	goto av
cA:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 36
	jC = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(U)))
	jE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(U)+16))
	jH = *(*int32)(unsafe.Add(a, uint32(U)+20))
	jI = *(*int32)(unsafe.Add(a, uint32(U)+24))
	jJ = *(*int32)(unsafe.Add(a, uint32(U)+28))
	jK = *(*int32)(unsafe.Add(a, uint32(U)+32))
	jL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	H = jD
	aM = jL
	cz = jE
	bm = jF
	cA = jG
	ez = jH
	eA = jI
	eB = jJ
	cB = jK
	goto cB
o:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = eP
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(V))) = eL
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = eN
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = cD
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = cE
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = eO
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 36
	goto n
cC:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	cC = jS
	goto cD
cE:
	jU = m.G0
	eC = jU - 16
	m.G0 = eC
	if aM != 0 {
		goto cN
	}
	jW = *(*int32)(unsafe.Add(a, uint32(H+40)))
	jX = *(*int32)(unsafe.Add(a, uint32(H+36)))
	eD = jW - jX
	eE = H + 144
cO:
	jY = *(*int32)(unsafe.Add(a, uint32(eE)))
	jZ = *(*int32)(unsafe.Add(a, uint32(H+180)))
	bn = jZ
	bo = eC
	cD = eD
	cE = jY
	goto cF
cN:
	jV = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	eD = jV
	eE = aM + 8
	goto cO
cG:
	m.StepsLeft = b - 1
	j1 = Fn4924(m, bn)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		eL = H
		eM = bn
		eN = cA
		eO = cB
		eP = 0
		goto o
	}
	eG = j1
	goto cH
cI:
	eH = H + 240
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(eH))))
	j5 = j4 | 4096
	*(*uint16)(unsafe.Add(a, uint32(eH))) = uint16(j5)
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bm
	eI = H + 260
	j6 = *(*int32)(unsafe.Add(a, uint32(eI)))
	j7 = *(*int32)(unsafe.Add(a, uint32(H+152)))
	j8 = *(*int32)(unsafe.Add(a, uint32(H+156)))
	bp = j8
	cF = eI
	cG = j6
	cH = j7
	goto cJ
cK:
	m.StepsLeft = b - 1
	ka = Fn3886(m, cG, cH, cE, cD, bp, cz, bm)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	kb = m.G1
	if kb == eJ {
		eL = bp
		eM = cF
		eN = cG
		eO = cH
		eP = eJ
		goto o
	}
	eK = ka
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(cF))) = eK
	m.G0 = bo + 16
	goto n
aw:
	eQ = aK - 4
	if W != -1 {
		goto cP
	}
	bq = 0
cQ:
	eR = bq + aJ
	cI = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if cI != 0 {
		aJ = eR
		aB = cI
		ei = bq
		ej = X
		aK = eQ
		ek = Y
		goto al
	}
	eS = eR
	eT = cI
	eU = bq
	eV = eQ
	goto ax
cP:
	bq = -4
	goto cQ
az:
	e1 = al + 24
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	kp = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = int32(uint32(kp) >> 8)
	e4 = e3 & 127
	B = e2
	an = e3
	av = e4
	aN = e1
	y = e4 - 25
	goto aA
aB:
	switch y {
	case 0:
		goto cR
	case 1:
		goto cS
	case 2:
		goto cT
	case 3:
		goto cU
	case 4:
		goto cV
	case 5:
		goto cW
	default:
	}
	e5 = 16920361
	br = av - 113
	switch br {
	case 0:
		bt = e5
		bu = br
		goto i
	case 1:
		goto cX
	default:
	}
	cJ = e5
	cK = br
	goto aC
cX:
	bt = 16915915
	bu = br
	goto i
cW:
	kw = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = kw
	goto c
cS:
	kv = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = kv
	goto c
cR:
	ku = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = ku
	goto c
cU:
	kt = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = kt
	goto c
cT:
	ks = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = ks
	goto c
cV:
	kr = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ao = B
	ap = an
	i = kr
	goto c
aD:
	cL = 0
	ky = m.G1
	if ky == 2 {
		goto cY
	}
	e7 = cL
	e8 = cL
cZ:
	kF = m.G1
	if kF == 2 {
		goto c0
	}
	e9 = cL
c1:
	kM = m.G1
	if kM == 0 {
		goto c2
	}
	bs = e7
	aO = e8
c3:
	kP = m.G1
	if kP == 0 {
		goto c4
	}
c5:
	kQ = m.G1
	fc = 0
	if base.B2i32(kQ == fc)|base.B2i32(e9 == fc) != 0 {
		goto c6
	}
c7:
	kS = m.G1
	if kS == 0 {
		goto c8
	}
c9:
	kT = m.G1
	if kT == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k3 = m.G1
	if k3 == 1 {
		j = al
		k = Z
		l = cJ
		n = cK
		o = av
		p = c
		q = am
		r = aN
		s = f
		t = g
		u = y
		v = 6
		goto a
	}
	ff = fe
	goto aE
cY:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 8
	kC = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(e6)))
	kE = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	e7 = kE
	e8 = kD
	goto cZ
db:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = aO
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = bs
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 8
	fe = 0
	goto p
c0:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	e9 = kL
	goto c1
c2:
	kN = m.G0
	fa = kN - 16
	m.G0 = fa
	if uint32(av) <= 111 {
		goto dc
	}
	fb = 0
dd:
	bs = fb
	aO = fa
	goto c3
dc:
	kO = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[56])))
	fb = kO
	goto dd
c4:
	if bs != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = av
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn3907(m, 16905166, aO)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		goto db
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	m.G0 = aO + 16
	fe = bs
	goto p
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bt
	bv = e - -64
	cM = 0
	goto aG
aH:
	aw = 0
	k6 = m.G1
	if k6 == 2 {
		goto de
	}
	I = d
	aP = aw
	cN = 16817749
	bw = bv
	cO = aw
	fg = aw
	fh = aw
	fi = aw
	cP = aw
df:
	lk = m.G1
	if lk == 2 {
		goto dg
	}
	cQ = aw
dh:
	lr = m.G1
	if lr == 0 {
		goto di
	}
	bx = aP
	by = fg
	cR = fh
	cS = fi
dj:
	ly = m.G1
	fm = 0
	if base.B2i32(ly == fm)|base.B2i32(cQ == fm) != 0 {
		goto dk
	}
	fn = bx
dl:
	lB = m.G1
	if lB == 0 {
		goto dm
	}
	bz = I
	cT = fn
	cU = cO
	cV = cP
dn:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(cQ == 1) != 0 {
		goto do
	}
	fr = bz
dp:
	lK = m.G1
	if lK == 0 {
		goto dq
	}
q:
	lU = m.G1
	if lU == 1 {
		j = al
		k = Z
		l = bv
		n = bu
		o = cM
		p = c
		q = am
		r = aN
		s = f
		t = g
		u = y
		v = 7
		goto a
	}
	goto aI
de:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 36
	la = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = *(*int32)(unsafe.Add(a, uint32(aa)))
	lc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	le = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	lf = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	lg = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	lh = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	li = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	lj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	I = lb
	aP = lj
	cN = lc
	bw = ld
	cO = le
	fg = lf
	fh = lg
	fi = lh
	cP = li
	goto df
r:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = fw
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	lQ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = fs
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = cR
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = cS
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = fv
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 36
	goto q
dg:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	cQ = lq
	goto dh
di:
	ls = m.G0
	fj = ls - 16
	m.G0 = fj
	if aP != 0 {
		goto dr
	}
	lu = *(*int32)(unsafe.Add(a, uint32(I+40)))
	lv = *(*int32)(unsafe.Add(a, uint32(I+36)))
	fk = lu - lv
	fl = I + 144
ds:
	lw = *(*int32)(unsafe.Add(a, uint32(fl)))
	lx = *(*int32)(unsafe.Add(a, uint32(I+180)))
	bx = lx
	by = fj
	cR = fk
	cS = lw
	goto dj
dr:
	lt = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	fk = lt
	fl = aP + 8
	goto ds
dk:
	m.StepsLeft = b - 1
	lz = Fn4924(m, bx)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		fs = I
		ft = bx
		fu = cO
		fv = cP
		fw = 0
		goto r
	}
	fn = lz
	goto dl
dm:
	fo = I + 240
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
	lD = lC | 4096
	*(*uint16)(unsafe.Add(a, uint32(fo))) = uint16(lD)
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = bw
	fp = I + 260
	lE = *(*int32)(unsafe.Add(a, uint32(fp)))
	lF = *(*int32)(unsafe.Add(a, uint32(I+152)))
	lG = *(*int32)(unsafe.Add(a, uint32(I+156)))
	bz = lG
	cT = fp
	cU = lE
	cV = lF
	goto dn
do:
	m.StepsLeft = b - 1
	lI = Fn3886(m, cU, cV, cS, cR, bz, cN, bw)
	a = m.M
	b = m.StepsLeft
	fq = 1
	lJ = m.G1
	if lJ == fq {
		fs = bz
		ft = cT
		fu = cU
		fv = cV
		fw = fq
		goto r
	}
	fr = lI
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(cT))) = fr
	m.G0 = by + 16
	goto q
aJ:
	fx = *(*int32)(unsafe.Add(a, uint32(aN)))
	lW = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = fx
	fz = int32(uint32(lW) >> 8)
	goto aK
aL:
	fA = ap & 127
	w = fA
	bA = base.B2i32(uint32(fA-24) < 7)
	goto aM
aN:
	if bA != 0 {
		c6 = ao
		bI = bA
		goto aX
	}
	bB = 16920361
	aC = w - 113
	goto aO
aP:
	switch aC {
	case 0:
		bD = bB
		goto j
	case 1:
		goto dt
	default:
	}
	goto aQ
dt:
	bD = 16915915
	goto j
aR:
	cW = 0
	l6 = m.G1
	if l6 == 2 {
		goto du
	}
	fC = cW
	fD = cW
dv:
	md = m.G1
	if md == 2 {
		goto dw
	}
	fE = cW
dx:
	mk = m.G1
	if mk == 0 {
		goto dy
	}
	bC = fC
	aQ = fD
dz:
	mn = m.G1
	if mn == 0 {
		goto dA
	}
dB:
	mo = m.G1
	fH = 0
	if base.B2i32(mo == fH)|base.B2i32(fE == fH) != 0 {
		goto dC
	}
dD:
	mq = m.G1
	if mq == 0 {
		goto dE
	}
dF:
	mr = m.G1
	if mr == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mB = m.G1
	if mB == 1 {
		j = al
		k = Z
		l = bB
		n = w
		o = i
		p = c
		q = am
		r = aC
		s = f
		t = g
		u = y
		v = 8
		goto a
	}
	fK = fJ
	goto aS
du:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 8
	ma = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(fB)))
	mc = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	fC = mc
	fD = mb
	goto dv
dH:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = 0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = aQ
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = bC
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 8
	fJ = 0
	goto s
dw:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	fE = mj
	goto dx
dy:
	ml = m.G0
	fF = ml - 16
	m.G0 = fF
	if uint32(w) <= 111 {
		goto dI
	}
	fG = 0
dJ:
	bC = fG
	aQ = fF
	goto dz
dI:
	mm = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[56])))
	fG = mm
	goto dJ
dA:
	if bC != 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = w
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn3907(m, 16905166, aQ)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		goto dH
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	m.G0 = aQ + 16
	fJ = bC
	goto s
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bD
	aR = e + 48
	goto aU
aV:
	ax = 0
	mE = m.G1
	if mE == 2 {
		goto dK
	}
	J = d
	aS = ax
	cX = 16817715
	bE = aR
	cY = ax
	fL = ax
	fM = ax
	fN = ax
	cZ = ax
dL:
	mS = m.G1
	if mS == 2 {
		goto dM
	}
	c0 = ax
dN:
	mZ = m.G1
	if mZ == 0 {
		goto dO
	}
	bF = aS
	bG = fL
	c1 = fM
	c2 = fN
dP:
	m6 = m.G1
	fR = 0
	if base.B2i32(m6 == fR)|base.B2i32(c0 == fR) != 0 {
		goto dQ
	}
	fS = bF
dR:
	m9 = m.G1
	if m9 == 0 {
		goto dS
	}
	bH = J
	c3 = fS
	c4 = cY
	c5 = cZ
dT:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(c0 == 1) != 0 {
		goto dU
	}
	fW = bH
dV:
	ni = m.G1
	if ni == 0 {
		goto dW
	}
t:
	ns = m.G1
	if ns == 1 {
		j = al
		k = Z
		l = aR
		n = w
		o = i
		p = c
		q = am
		r = aC
		s = f
		t = g
		u = y
		v = 9
		goto a
	}
	goto aW
dK:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 36
	mI = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	mK = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	mL = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	mM = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	mN = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	mO = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	mP = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	mQ = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	J = mJ
	aS = mR
	cX = mK
	bE = mL
	cY = mM
	fL = mN
	fM = mO
	fN = mP
	cZ = mQ
	goto dL
u:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = f1
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = fX
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = fZ
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = c1
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = c2
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = f0
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 36
	goto t
dM:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 4
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	c0 = mY
	goto dN
dO:
	m0 = m.G0
	fO = m0 - 16
	m.G0 = fO
	if aS != 0 {
		goto dX
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(J+40)))
	m3 = *(*int32)(unsafe.Add(a, uint32(J+36)))
	fP = m2 - m3
	fQ = J + 144
dY:
	m4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	m5 = *(*int32)(unsafe.Add(a, uint32(J+180)))
	bF = m5
	bG = fO
	c1 = fP
	c2 = m4
	goto dP
dX:
	m1 = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	fP = m1
	fQ = aS + 8
	goto dY
dQ:
	m.StepsLeft = b - 1
	m7 = Fn4924(m, bF)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		fX = J
		fY = bF
		fZ = cY
		f0 = cZ
		f1 = 0
		goto u
	}
	fS = m7
	goto dR
dS:
	fT = J + 240
	na = int32(*(*uint16)(unsafe.Add(a, uint32(fT))))
	nb = na | 4096
	*(*uint16)(unsafe.Add(a, uint32(fT))) = uint16(nb)
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = bE
	fU = J + 260
	nc = *(*int32)(unsafe.Add(a, uint32(fU)))
	nd = *(*int32)(unsafe.Add(a, uint32(J+152)))
	ne = *(*int32)(unsafe.Add(a, uint32(J+156)))
	bH = ne
	c3 = fU
	c4 = nc
	c5 = nd
	goto dT
dU:
	m.StepsLeft = b - 1
	ng = Fn3886(m, c4, c5, c2, c1, bH, cX, bE)
	a = m.M
	b = m.StepsLeft
	fV = 1
	nh = m.G1
	if nh == fV {
		fX = bH
		fY = c3
		fZ = c4
		f0 = c5
		f1 = fV
		goto u
	}
	fW = ng
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(c3))) = fW
	m.G0 = bG + 16
	goto t
aY:
	f2 = *(*int32)(unsafe.Add(a, uint32(c6+28)))
	nv = base.B2i32(f2 != -1)
	if f2 != -1 {
		c7 = nv
		c8 = bI
		goto k
	}
	aT = Z
	K = am
	Q = am + 4
	R = bI
	goto a1
aZ:
	f3 = Z + 4
	f4 = Z
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	c9 = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if c9 != 0 {
		al = c9
		Z = aT
		eW = K
		eX = w
		eY = i
		am = Q
		eZ = R
		e0 = y
		goto ay
	}
	f5 = c9
	goto a3
a4:
	bJ = f5
	goto a5
a6:
	if bJ != 0 {
		bP = bJ
		aq = aT
		goto e
	}
	f6 = g & 14
	if f6 != 0 {
		bP = f6
		aq = aT
		goto e
	}
	aU = int32(uint32(g)>>4) - 243
	nA = base.B2i32(9 < uint32(aU))
	if 9 < uint32(aU) {
		bP = nA
		aq = aU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	bK = e + 32
	da = aU
	goto a7
a8:
	ay = 0
	nC = m.G1
	if nC == 2 {
		goto dZ
	}
	L = d
	aV = ay
	db = 16827037
	bL = bK
	dc = ay
	f7 = ay
	f8 = ay
	f9 = ay
	dd = ay
d0:
	nQ = m.G1
	if nQ == 2 {
		goto d1
	}
	de = ay
d2:
	nX = m.G1
	if nX == 0 {
		goto d3
	}
	bM = aV
	bN = f7
	df = f8
	dg = f9
d4:
	n4 = m.G1
	gd = 0
	if base.B2i32(n4 == gd)|base.B2i32(de == gd) != 0 {
		goto d5
	}
	ge = bM
d6:
	n7 = m.G1
	if n7 == 0 {
		goto d7
	}
	bO = L
	dh = ge
	di = dc
	dj = dd
d8:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(de == 1) != 0 {
		goto d9
	}
	gi = bO
ea:
	og = m.G1
	if og == 0 {
		goto eb
	}
v:
	oq = m.G1
	if oq == 1 {
		j = bK
		k = da
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 10
		goto a
	}
	goto a9
dZ:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 36
	nG = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(ae)))
	nI = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	nL = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	nM = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	nN = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	nO = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	nP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	L = nH
	aV = nP
	db = nI
	bL = nJ
	dc = nK
	f7 = nL
	f8 = nM
	f9 = nN
	dd = nO
	goto d0
w:
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = gn
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 4
	om = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(af))) = gj
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = gl
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = df
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = dg
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = gm
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 36
	goto v
d1:
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT - 4
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	de = nW
	goto d2
d3:
	nY = m.G0
	ga = nY - 16
	m.G0 = ga
	if aV != 0 {
		goto ec
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(L+40)))
	n1 = *(*int32)(unsafe.Add(a, uint32(L+36)))
	gb = n0 - n1
	gc = L + 144
ed:
	n2 = *(*int32)(unsafe.Add(a, uint32(gc)))
	n3 = *(*int32)(unsafe.Add(a, uint32(L+180)))
	bM = n3
	bN = ga
	df = gb
	dg = n2
	goto d4
ec:
	nZ = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	gb = nZ
	gc = aV + 8
	goto ed
d5:
	m.StepsLeft = b - 1
	n5 = Fn4924(m, bM)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		gj = L
		gk = bM
		gl = dc
		gm = dd
		gn = 0
		goto w
	}
	ge = n5
	goto d6
d7:
	gf = L + 240
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	n9 = n8 | 4096
	*(*uint16)(unsafe.Add(a, uint32(gf))) = uint16(n9)
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = bL
	gg = L + 260
	oa = *(*int32)(unsafe.Add(a, uint32(gg)))
	ob = *(*int32)(unsafe.Add(a, uint32(L+152)))
	oc = *(*int32)(unsafe.Add(a, uint32(L+156)))
	bO = oc
	dh = gg
	di = oa
	dj = ob
	goto d8
d9:
	m.StepsLeft = b - 1
	oe = Fn3886(m, di, dj, dg, df, bO, db, bL)
	a = m.M
	b = m.StepsLeft
	gh = 1
	of = m.G1
	if of == gh {
		gj = bO
		gk = dh
		gl = di
		gm = dj
		gn = gh
		goto w
	}
	gi = oe
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(dh))) = gi
	m.G0 = bN + 16
	goto v
ba:
	os = *(*int32)(unsafe.Add(a, uint32(d+128)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	bQ = ot
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn6219(m, d, 15520, 16807636, bQ, g)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		j = bQ
		k = aq
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 11
		goto a
	}
	goto bd
be:
	bR = bQ
	goto bf
bg:
	if bR != 0 {
		gH = bR
		aZ = aq
		goto bq
	}
	bS = base.B2i32(uint32(E) < 3904)
	goto bh
bi:
	if bS != 0 {
		bY = bS
		aY = aq
		goto f
	}
	gp = E & 14
	if gp != 0 {
		bY = gp
		aY = aq
		goto f
	}
	aW = int32(uint32(E)>>4) - 243
	oz = base.B2i32(9 < uint32(aW))
	if 9 < uint32(aW) {
		bY = oz
		aY = aW
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aW
	bT = e + 16
	dk = aW
	goto bj
bk:
	az = 0
	oB = m.G1
	if oB == 2 {
		goto ee
	}
	N = d
	aX = az
	dl = 16827037
	bU = bT
	dm = az
	gq = az
	gr = az
	gs = az
	dn = az
ef:
	oP = m.G1
	if oP == 2 {
		goto eg
	}
	do = az
eh:
	oW = m.G1
	if oW == 0 {
		goto ei
	}
	bV = aX
	bW = gq
	dp = gr
	dq = gs
ej:
	o3 = m.G1
	gw = 0
	if base.B2i32(o3 == gw)|base.B2i32(do == gw) != 0 {
		goto ek
	}
	gx = bV
el:
	o6 = m.G1
	if o6 == 0 {
		goto em
	}
	bX = N
	dr = gx
	ds = dm
	dt = dn
en:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(do == 1) != 0 {
		goto eo
	}
	gB = bX
ep:
	pf = m.G1
	if pf == 0 {
		goto eq
	}
x:
	pp = m.G1
	if pp == 1 {
		j = bT
		k = dk
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 12
		goto a
	}
	goto bl
ee:
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE - 36
	oF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(oF)))
	oG = *(*int32)(unsafe.Add(a, uint32(ag)))
	oH = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	oJ = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	oK = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	oL = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	oM = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	oN = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	oO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	N = oG
	aX = oO
	dl = oH
	bU = oI
	dm = oJ
	gq = oK
	gr = oL
	gs = oM
	dn = oN
	goto ef
y:
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = gG
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk + 4
	pl = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = gC
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = gE
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = bW
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = dq
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = gF
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 36
	goto x
eg:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	do = oV
	goto eh
ei:
	oX = m.G0
	gt = oX - 16
	m.G0 = gt
	if aX != 0 {
		goto er
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(N+40)))
	o0 = *(*int32)(unsafe.Add(a, uint32(N+36)))
	gu = oZ - o0
	gv = N + 144
es:
	o1 = *(*int32)(unsafe.Add(a, uint32(gv)))
	o2 = *(*int32)(unsafe.Add(a, uint32(N+180)))
	bV = o2
	bW = gt
	dp = gu
	dq = o1
	goto ej
er:
	oY = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	gu = oY
	gv = aX + 8
	goto es
ek:
	m.StepsLeft = b - 1
	o4 = Fn4924(m, bV)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		gC = N
		gD = bV
		gE = dm
		gF = dn
		gG = 0
		goto y
	}
	gx = o4
	goto el
em:
	gy = N + 240
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(gy))))
	o8 = o7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(gy))) = uint16(o8)
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = bU
	gz = N + 260
	o9 = *(*int32)(unsafe.Add(a, uint32(gz)))
	pa = *(*int32)(unsafe.Add(a, uint32(N+152)))
	pb = *(*int32)(unsafe.Add(a, uint32(N+156)))
	bX = pb
	dr = gz
	ds = o9
	dt = pa
	goto en
eo:
	m.StepsLeft = b - 1
	pd = Fn3886(m, ds, dt, dq, dp, bX, dl, bU)
	a = m.M
	b = m.StepsLeft
	gA = 1
	pe = m.G1
	if pe == gA {
		gC = bX
		gD = dr
		gE = ds
		gF = dt
		gG = gA
		goto y
	}
	gB = pd
	goto ep
eq:
	*(*int32)(unsafe.Add(a, uint32(dr))) = gB
	m.G0 = bW + 16
	goto x
bm:
	pr = *(*int32)(unsafe.Add(a, uint32(d+128)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	bZ = ps
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn6219(m, d, 15520, 16807636, bZ, E)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		j = bZ
		k = aY
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 13
		goto a
	}
	goto bp
br:
	b0 = gH
	goto bs
bt:
	if b0 != 0 {
		g1 = b0
		dF = aZ
		goto bD
	}
	b1 = base.B2i32(uint32(f) < 3904)
	goto bu
bv:
	if b1 != 0 {
		b6 = b1
		a2 = aZ
		goto g
	}
	gI = f & 14
	if gI != 0 {
		b6 = gI
		a2 = aZ
		goto g
	}
	a0 = int32(uint32(f)>>4) - 243
	gJ = base.B2i32(9 < uint32(a0))
	if 9 < uint32(a0) {
		b6 = gJ
		a2 = a0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	du = gJ
	dv = a0
	goto bw
bx:
	aA = 0
	pz = m.G1
	if pz == 2 {
		goto et
	}
	O = d
	a1 = aA
	dw = 16827037
	b2 = e
	dx = aA
	gK = aA
	gL = aA
	gM = aA
	dy = aA
eu:
	pN = m.G1
	if pN == 2 {
		goto ev
	}
	dz = aA
ew:
	pU = m.G1
	if pU == 0 {
		goto ex
	}
	b3 = a1
	b4 = gK
	dA = gL
	dB = gM
ey:
	p1 = m.G1
	gQ = 0
	if base.B2i32(p1 == gQ)|base.B2i32(dz == gQ) != 0 {
		goto ez
	}
	gR = b3
eA:
	p4 = m.G1
	if p4 == 0 {
		goto eB
	}
	b5 = O
	dC = gR
	dD = dx
	dE = dy
eC:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(dz == 1) != 0 {
		goto eD
	}
	gV = b5
eE:
	qd = m.G1
	if qd == 0 {
		goto eF
	}
z:
	qn = m.G1
	if qn == 1 {
		j = du
		k = dv
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 14
		goto a
	}
	goto by
et:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 36
	pD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(ai)))
	pF = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	pH = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	pI = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	pJ = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	pK = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	pL = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	pM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	O = pE
	a1 = pM
	dw = pF
	b2 = pG
	dx = pH
	gK = pI
	gL = pJ
	gM = pK
	dy = pL
	goto eu
A:
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = g0
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + 4
	qj = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = gW
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = gY
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = dA
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = dB
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = gZ
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm + 36
	goto z
ev:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 4
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	dz = pT
	goto ew
ex:
	pV = m.G0
	gN = pV - 16
	m.G0 = gN
	if a1 != 0 {
		goto eG
	}
	pX = *(*int32)(unsafe.Add(a, uint32(O+40)))
	pY = *(*int32)(unsafe.Add(a, uint32(O+36)))
	gO = pX - pY
	gP = O + 144
eH:
	pZ = *(*int32)(unsafe.Add(a, uint32(gP)))
	p0 = *(*int32)(unsafe.Add(a, uint32(O+180)))
	b3 = p0
	b4 = gN
	dA = gO
	dB = pZ
	goto ey
eG:
	pW = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	gO = pW
	gP = a1 + 8
	goto eH
ez:
	m.StepsLeft = b - 1
	p2 = Fn4924(m, b3)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		gW = O
		gX = b3
		gY = dx
		gZ = dy
		g0 = 0
		goto A
	}
	gR = p2
	goto eA
eB:
	gS = O + 240
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(gS))))
	p6 = p5 | 4096
	*(*uint16)(unsafe.Add(a, uint32(gS))) = uint16(p6)
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = b2
	gT = O + 260
	p7 = *(*int32)(unsafe.Add(a, uint32(gT)))
	p8 = *(*int32)(unsafe.Add(a, uint32(O+152)))
	p9 = *(*int32)(unsafe.Add(a, uint32(O+156)))
	b5 = p9
	dC = gT
	dD = p7
	dE = p8
	goto eC
eD:
	m.StepsLeft = b - 1
	qb = Fn3886(m, dD, dE, dB, dA, b5, dw, b2)
	a = m.M
	b = m.StepsLeft
	gU = 1
	qc = m.G1
	if qc == gU {
		gW = b5
		gX = dC
		gY = dD
		gZ = dE
		g0 = gU
		goto A
	}
	gV = qb
	goto eE
eF:
	*(*int32)(unsafe.Add(a, uint32(dC))) = gV
	m.G0 = b4 + 16
	goto z
bz:
	qp = *(*int32)(unsafe.Add(a, uint32(d+128)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	b7 = qq
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn6219(m, d, 15520, 16807636, b7, f)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		j = b7
		k = a2
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 15
		goto a
	}
	goto bC
bE:
	qu = *(*int32)(unsafe.Add(a, uint32(d+204)))
	b8 = qu
	goto bF
bG:
	m.StepsLeft = b - 1
	qw = Fn5759(m, b8, 49, 28)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		j = b8
		k = dF
		l = K
		n = w
		o = i
		p = c
		q = Q
		r = R
		s = f
		t = g
		u = y
		v = 16
		goto a
	}
	C = qw
	goto bH
bI:
	hf = 0
	*(*int64)(unsafe.Add(a, uint32(C+4))) = hf
	*(*int64)(unsafe.Add(a, uint32(C+12))) = hf
	*(*int32)(unsafe.Add(a, uint32(C+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(C))) = 12544
	qV = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(C+12))) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(C+4))) = qW
	*(*int32)(unsafe.Add(a, uint32(C+24))) = E
	*(*int32)(unsafe.Add(a, uint32(c+56))) = C
	g2 = d + 208
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(C+20))) = g3
	*(*int32)(unsafe.Add(a, uint32(g2))) = g3 + 1
	qz = *(*int32)(unsafe.Add(a, uint32(C)))
	qA = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(C))) = qz&32767 | qA<<15
	goto d
bK:
	if E == 0 {
		goto d
	}
	if E != 3777 {
		qC = *(*int32)(unsafe.Add(a, uint32(d+204)))
		dI = qC
		goto bL
	}
	*(*uint8)(unsafe.Add(a, uint32(c - -64))) = uint8(dH)
	goto d
bM:
	m.StepsLeft = b - 1
	qE = Fn5759(m, dI, 49, 28)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		j = dI
		k = dG
		l = g5
		n = g6
		o = g7
		p = c
		q = dH
		r = g8
		s = g9
		t = ha
		u = hb
		v = 17
		goto a
	}
	F = qE
	goto bN
bO:
	hg = 0
	*(*int64)(unsafe.Add(a, uint32(F+4))) = hg
	*(*int64)(unsafe.Add(a, uint32(F+12))) = hg
	*(*int32)(unsafe.Add(a, uint32(F+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(F))) = 12544
	qX = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(F+12))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(F+4))) = qY
	*(*int32)(unsafe.Add(a, uint32(F+24))) = E
	*(*int32)(unsafe.Add(a, uint32(c+56))) = F
	hc = d + 208
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(F+20))) = hd
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd + 1
	qH = *(*int32)(unsafe.Add(a, uint32(F)))
	qI = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(F))) = qH&32767 | qI<<15
	goto d
bP:
	m.G0 = e + 128
	m.StepsLeft = b
	return c
}
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	hU = Fn4504(m, bO, c8, c9, eG)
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
	iv = Fn4504(m, bT, dg, dh, eO)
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
	jb = Fn4504(m, b1, dp, dq, e3)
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
	jP = Fn4504(m, b9, dA, dB, fn)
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
	ku = Fn4504(m, cg, dG, dH, fx)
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
	kM = Fn6271(m, b, bn)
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
	kU = Fn6256(m, b, fO)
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
	k2 = Fn6279(m, b, bt, bu, cq)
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
	lx = Fn4504(m, cC, d5, d6, gb)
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
	lM = Fn6279(m, b, P, D, 0)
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
	if ad == 18064464 {
		goto cV
	}
	cH = ad
cW:
	if cH != 0 {
		goto cX
	}
	cI = 18064464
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
	gf = base.B2i32(T == 18064464)
	if T == 18064464 {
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
	Fn6098(m, b, 321, 8304)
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
	ef = 18064464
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
	Fn6110(m, aI, cL, ef)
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
	mW = Fn4505(m, cO, em, gE)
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
	nw = Fn6256(m, U, cQ)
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
	nQ = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn6261(m, d, aJ, bJ, bI, bg, gZ, gZ)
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
	Fn6097(m, d, 321, 8863)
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
	Fn6098(m, d, 321, 8866)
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
	Fn6110(m, d, an, 16874416)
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
	Fn6098(m, d, 321, 8298)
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
func Fn6333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, hc, hd, he, hf, hg, v, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var hq, hr, hs, ht, hu, aH, cQ, cR, cS, cT, bj, aI, bk, eB, cU, cV int32
	var eC, cW, cX, hv, hw, hx, hy, hz, hA, hB, d, hC, eD, cY, bl, cZ int32
	var t, hD, eE, eF, s, e, B, f, ab, c0, bm, bn, c1, ac, hE, bo int32
	var aJ, hF, bp, eG, aK, J, c2, w, hG, hH, aL, hI, eH, c3, bq, hJ int32
	var eI, eJ, hK, hL, hM, hN, hO, br, hP, hQ, hR, hS, c4, ag, ah, eK int32
	var hT, hU, hV, hW, hX, hY, hZ, c5, h0, c6, h1, bs, bt, eL, h2, eM int32
	var h3, bu, c7, h4, eN, eO, h5, h6, h7, h8, h9, c8, ia, ib, ic, bv int32
	var ad, eP, id, ie, ig, ih, ii, ij, ik, bw, il, im, c9, y, in, eQ int32
	var da, io, eR, ip, iq, bx, ir, is, it, by, iu, iv, eS, iw, db, ix int32
	var bz, dc, iy, iz, iA, eT, iB, dd, de, df, iC, iD, iE, iF, iG, iH int32
	var dg, iI, iJ, iK, eU, iL, dh, iM, iN, eV, di, iO, iP, iQ, iR, iS int32
	var iT, dj, iU, iV, iW, bA, dk, dl, iX, iY, iZ, i0, i1, i2, i3, dm int32
	var i4, eW, i5, i6, dn, i7, eX, i8, i9, eY, eZ, ja, jb, jc, jd, je int32
	var jf, do, jg, jh, ji, e0, jj, jk, e1, e2, e3, jl, jm, jn, jo, jp int32
	var jq, bB, jr, js, jt, ju, jv, G, c, jw, aM, jx, aN, e4, jy, dp int32
	var dq, H, jz, dr, e5, e6, ds, ai, jA, dt, jB, jC, jD, jE, jF, e7 int32
	var jG, jH, e8, e9, jI, jJ, jK, jL, jM, jN, jO, fa, jP, jQ, fb, jR int32
	var bC, bD, jS, jT, fc, bE, jU, fd, jV, jW, fe, du, jX, jY, jZ, j0 int32
	var j1, j2, j3, ff, j4, j5, j6, fg, fh, j7, K, j8, j9, ka, kb, fi int32
	var aj, bF, kc, bG, kd, ke, bH, aO, aP, kf, kg, kh, bI, ki, fj, kj int32
	var fk, fl, ak, bJ, bK, bL, kk, fm, fn, fo, fp, dv, aQ, al, bM, kl int32
	var fq, km, L, bN, kn, dw, dx, fr, fs, am, dy, ko, dz, kp, kq, kr int32
	var ks, kt, ft, ku, kv, fu, fv, kw, kx, ky, kz, kA, kB, kC, fw, kD int32
	var kE, fx, kF, bO, bP, kG, kH, fy, bQ, kI, fz, kJ, kK, fA, dA, kL int32
	var kM, kN, kO, kP, kQ, kR, fB, kS, kT, kU, fC, kV, N, kW, kX, fD int32
	var kY, fE, an, bR, kZ, bS, k0, k1, bT, aR, aS, k2, k3, k4, bU, k5 int32
	var fF, k6, fG, fH, bV, ao, bW, bX, fI, k7, fJ, dB, dC, ap, aq, bY int32
	var k8, k9, la, lb, bZ, ar, as, lc, ld, le, lf, lg, lh, dD, li, lj int32
	var lk, b0, dE, dF, ll, lm, ln, lo, lp, lq, lr, ls, fK, fL, lt, lu int32
	var fM, lv, lw, lx, ly, lz, lA, lB, dG, lC, lD, lE, fN, lF, aT, lG int32
	var dH, fO, b1, dI, dJ, lH, fP, fQ, fR, C, dK, dL, aU, V, lI, dM int32
	var lJ, lK, lL, lM, lN, aV, lO, lP, lQ, lR, lS, dN, dO, b2, fS, fT int32
	var lT, lU, lV, lW, lX, lY, lZ, fU, l8, l9, dP, fV, ma, mb, mc, dQ int32
	var dR, md, fW, me, mf, fX, mg, mh, mi, mj, mk, ml, mm, aW, mn, mo int32
	var mp, fY, mq, u, mr, fZ, ms, mt, f0, b3, z, mu, b4, mv, dS, dT int32
	var mw, mx, at, my, mz, dU, dV, mA, mB, ae, af, mC, dW, b5, aX, mD int32
	var dX, dY, mE, mF, dZ, mG, f1, d0, b6, b7, au, mH, d1, d2, mI, mJ int32
	var d3, mK, f2, d4, mL, mM, mN, O, P, b8, Q, d5, b9, aY, av, I int32
	var mO, f3, mP, R, ca, mQ, d6, d7, f4, f5, aw, d8, mR, d9, mS, mT int32
	var mU, mV, mW, f6, mX, mY, f7, f8, mZ, m0, m1, m2, m3, m4, m5, f9 int32
	var m6, m7, ga, m8, cb, cc, m9, na, gb, cd, nb, gc, nc, nd, gd, ea int32
	var ne, nf, ng, nh, ni, nj, nk, ge, nl, nm, nn, gf, no, S, np, nq int32
	var gg, nr, gh, ax, ce, ns, cf, nt, nu, cg, aZ, a0, nv, nw, nx, ch int32
	var ny, gi, nz, gj, gk, ci, ay, cj, ck, gl, nA, gm, eb, cl, a1, az int32
	var cm, nB, gn, nC, T, cn, nD, ec, ed, gp, gq, aA, ee, nE, ef, nF int32
	var nG, nH, nI, nJ, gr, nK, nL, gs, gt, nM, nN, nO, nP, nQ, nR, nS int32
	var gu, nT, nU, gv, nV, co, cp, nW, nX, gw, cq, nY, gx, nZ, n0, gy int32
	var eg, n1, n2, n3, n4, n5, n6, n7, gz, n8, n9, oa, gA, ob, U, oc int32
	var od, gB, oe, gC, aB, cr, of, cs, og, oh, ct, a2, a3, oi, oj, ok int32
	var cu, ol, gD, om, gE, gF, cv, aC, cw, cx, gG, on, gH, eh, ei, a4 int32
	var a5, cy, oo, op, oq, or, cz, a6, a7, os, gI, ot, ou, ov, ow, ox int32
	var cA, oy, oz, oA, oB, cB, cC, cD, gJ, oC, a8, oD, oE, oF, oG, oH int32
	var oI, oJ, ej, oK, gK, gL, oL, oM, aD, oN, ek, oO, gM, oP, el, a9 int32
	var oQ, oR, oS, gN, oT, ba, oU, gO, oV, gP, oW, gQ, bb, oX, gR, gS int32
	var gT, gU, oY, oZ, o0, o1, o2, o3, cE, o4, o5, o6, em, o7, cF, o8 int32
	var gV, bc, D, bd, E, A, F, W, X, Y, Z, o9, pa, gW, be, aE int32
	var pb, gX, pc, gY, pd, pe, pf, pg, ph, en, pi, pj, pk, bf, eo, gZ int32
	var pl, pm, pn, po, pp, pq, pr, g0, ps, bg, pt, g1, g2, pu, pv, cG int32
	var pw, g3, px, py, cH, pz, pA, pB, pC, pD, pE, ep, pF, pG, pH, eq int32
	var pI, cI, pJ, er, es, pK, pL, pM, bh, pN, pO, pP, pQ, et, pR, cJ int32
	var bi, pS, pT, eu, pU, pV, pW, pX, pY, cK, pZ, p0, p1, p2, aF, cL int32
	var ev, g4, p3, p4, p5, p6, p7, p8, p9, ew, qa, ex, qb, cM, cN, g5 int32
	var qc, g6, qd, cO, ey, qe, g7, qf, qg, ez, qh, qi, eA, qj, g8, qk int32
	var ql, g9, ha, hb, qm, qn, qo, qp, qq, qr, cP, qs, qt, qu, qv, qw int32
	var aG, qx, g, h, i, j, k, l, n, o, p, q, r, qy, qz, qA int32
	var qB, qC, qD, x, qE, qF, qG int32
	aa = 0
	hc = m.G1
	if hc == 2 {
		goto V
	}
	aH = l0
	cQ = l1
	cR = l2
	cS = l3
	cT = l4
	bj = l5
	aI = l6
	bk = l7
	eB = aa
	cU = aa
	cV = aa
	eC = aa
	cW = aa
	cX = aa
W:
	hv = m.G1
	if hv == 2 {
		goto X
	}
	d = aa
Y:
	hC = m.G1
	if hC == 0 {
		goto Z
	}
	bl = cR
	cZ = eB
	t = eC
aa:
	hD = m.G1
	if hD == 0 {
		goto ab
	}
	eE = bl
	eF = cX
ac:
	s = aH
	e = cQ
	B = eE
	f = cS
	ab = cT
	c0 = cZ
	bm = cU
	bn = cV
	c1 = cW
	ac = eF
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = m.G1
	if hE == 0 {
		goto ad
	}
	aK = c0
	J = bm
	c2 = bn
	w = c1
ae:
	hG = m.G1
	if hG == 0 {
		goto af
	}
	c3 = c2
	bq = ac
ag:
	hJ = m.G1
	eI = 0
	if base.B2i32(hJ == eI)|base.B2i32(d == eI) != 0 {
		goto ah
	}
ai:
	jv = m.G1
	if jv == 0 {
		goto aj
	}
	G = c3
	c = bq
e:
	jw = m.G1
	if jw != 0 {
		goto ak
	}
	aM = J - 1
al:
	jx = m.G1
	if jx == 0 {
		goto am
	}
	dp = B
	dq = aM
	H = aK
an:
	jz = m.G1
	if jz == 0 {
		goto ao
	}
	ds = dp
	ai = dq
ap:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(d == 1) != 0 {
		goto aq
	}
	K = J
ar:
	j8 = m.G1
	if j8 == 0 {
		goto as
	}
	aj = ds
	bF = G
at:
	kc = m.G1
	if kc == 0 {
		goto au
	}
	bH = ai
	aO = K
	aP = bF
av:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 2) != 0 {
		goto aw
	}
	bI = bH
ax:
	ki = m.G1
	if ki == 0 {
		goto ay
	}
	fk = aj
	fl = bI
az:
	ak = fk
	bJ = fl
	bK = aO
	bL = aP
f:
	kk = m.G1
	if kk != 0 {
		goto aA
	}
	fm = H + 16
	if ak != 0 {
		goto aB
	}
	fn = fm
aC:
	fo = fm
	fp = fn
aD:
	dv = fo
	aQ = bK
	al = bL
	bM = fp
q:
	kl = m.G1
	if kl == 0 {
		goto aE
	}
	L = bM
	bN = dv
aF:
	kn = m.G1
	if kn == 0 {
		goto aG
	}
	am = bN
	dy = H
aH:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(d == 3) != 0 {
		goto aI
	}
	N = aQ
aJ:
	kW = m.G1
	if kW == 0 {
		goto aK
	}
	an = dy
	bR = al
aL:
	kZ = m.G1
	if kZ == 0 {
		goto aM
	}
	bT = am
	aR = N
	aS = bR
aN:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(d == 4) != 0 {
		goto aO
	}
	bU = bT
aP:
	k5 = m.G1
	if k5 == 0 {
		goto aQ
	}
	fG = bU
	fH = an
aR:
	bV = fG
	ao = fH
	bW = aR
	bX = aS
g:
	if ao != 0 {
		goto aS
	}
	fI = L + 16
aT:
	k7 = m.G1
	if k7 != 0 {
		goto aU
	}
	fJ = fI
aV:
	dB = bV
	dC = ao
	ap = bW
	aq = bX
	bY = fJ
r:
	k8 = m.G1
	if k8 == 0 {
		goto aW
	}
	bZ = bY
	ar = dB
	as = dC
aX:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(d == 5) != 0 {
		goto aY
	}
	aT = bZ
aZ:
	lG = m.G1
	if lG == 0 {
		goto a0
	}
	dH = aT
	fO = ar
	b1 = as
	dI = ap
	dJ = aq
a1:
	lH = m.G1
	if lH == 0 {
		goto a2
	}
	fR = fO
a3:
	C = dH
	dK = fR
	dL = b1
	aU = dI
	V = dJ
a4:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(d == 6) != 0 {
		goto a5
	}
	u = dL
a6:
	mr = m.G1
	if mr == 0 {
		goto a7
	}
	b3 = dK
	z = w
a8:
	mu = m.G1
	if mu == 0 {
		goto a9
	}
	b4 = b3
ba:
	mv = m.G1
	if mv == 0 {
		goto bb
	}
	dT = b4
bc:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 7) != 0 {
		goto bd
	}
be:
	at = dT
s:
	my = m.G1
	if my == 0 {
		goto bf
	}
	dV = f
bg:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(d == 8) != 0 {
		goto bh
	}
bi:
	ae = dV
	af = at
h:
	mC = m.G1
	if mC == 0 {
		goto bj
	}
	b5 = e
	aX = aU
bk:
	mD = m.G1
	if mD == 0 {
		goto bl
	}
	dY = b5
bm:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(d == 9) != 0 {
		goto bn
	}
bo:
	dZ = dY
t:
	mG = m.G1
	if mG == 0 {
		goto bp
	}
	b6 = s
	b7 = dZ
	au = aX
bq:
	mH = m.G1
	if mH == 0 {
		goto br
	}
	d2 = b6
bs:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(d == 10) != 0 {
		goto bt
	}
bu:
	d3 = d2
u:
	mK = m.G1
	if mK == 0 {
		goto bv
	}
	d4 = d3
bw:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(d == 11) != 0 {
		goto bx
	}
by:
	mN = m.G1
	if mN == 0 {
		aG = u
		goto b
	}
	O = d4
	P = b7
	b8 = C
	Q = ae
	d5 = af
	b9 = u
	aY = au
	av = V
	I = z
v:
	mO = m.G1
	if mO == 0 {
		goto bz
	}
	R = b8
	ca = d5
bA:
	mQ = m.G1
	if mQ == 0 {
		goto bB
	}
	aw = ca
	d8 = b9
bC:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(d == 12) != 0 {
		goto bD
	}
	S = aY
bE:
	np = m.G1
	if np == 0 {
		goto bF
	}
	ax = d8
	ce = av
bG:
	ns = m.G1
	if ns == 0 {
		goto bH
	}
	cg = aw
	aZ = S
	a0 = ce
bI:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(d == 13) != 0 {
		goto bJ
	}
	ch = cg
bK:
	ny = m.G1
	if ny == 0 {
		goto bL
	}
	gj = ch
	gk = ax
bM:
	ci = gj
	ay = gk
	cj = aZ
	ck = a0
i:
	if ay != 0 {
		goto bN
	}
	gl = R + 16
bO:
	nA = m.G1
	if nA != 0 {
		goto bP
	}
	gm = gl
bQ:
	eb = ci
	cl = ay
	a1 = cj
	az = ck
	cm = gm
w:
	nB = m.G1
	if nB == 0 {
		goto bR
	}
	T = cm
	cn = eb
bS:
	nD = m.G1
	if nD == 0 {
		goto bT
	}
	aA = cn
	ee = cl
bU:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(d == 14) != 0 {
		goto bV
	}
	U = a1
bW:
	oc = m.G1
	if oc == 0 {
		goto bX
	}
	aB = ee
	cr = az
bY:
	of = m.G1
	if of == 0 {
		goto bZ
	}
	ct = aA
	a2 = U
	a3 = cr
b0:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(d == 15) != 0 {
		goto b1
	}
	cu = ct
b2:
	ol = m.G1
	if ol == 0 {
		goto b3
	}
	gE = cu
	gF = aB
b4:
	cv = gE
	aC = gF
	cw = a2
	cx = a3
j:
	if aC != 0 {
		goto b5
	}
	gG = T + 16
b6:
	on = m.G1
	if on != 0 {
		goto b7
	}
	gH = gG
b8:
	eh = cv
	ei = aC
	a4 = cw
	a5 = cx
	cy = gH
x:
	oo = m.G1
	if oo == 0 {
		goto b9
	}
	cz = cy
	a6 = eh
	a7 = ei
ca:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(d == 16) != 0 {
		goto cb
	}
	cF = cz
cc:
	o8 = m.G1
	if cF != 0 {
		goto cd
	}
	gV = 1
ce:
	if gV == 0 {
		s = O
		e = P
		B = cF
		f = Q
		ab = a6
		c0 = a7
		bm = a4
		bn = a5
		c1 = I
		ac = c
		goto p
	}
	bc = O
	D = P
	bd = cF
	E = Q
	A = a6
	F = a7
	W = a4
	X = a5
	Y = I
	Z = c
c:
	o9 = m.G1
	if o9 == 0 {
		goto cf
	}
	be = bc
	aE = bd
cg:
	pb = m.G1
	if be != 0 {
		goto ch
	}
	gX = 1
ci:
	if gX == 0 {
		cJ = be
		bi = F
		goto k
	}
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(d == 17) != 0 {
		goto cj
	}
	cI = be
ck:
	pJ = m.G1
	if pJ == 0 {
		goto cl
	}
	es = cI
cm:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(d == 18) != 0 {
		goto cn
	}
	bh = es
co:
	pN = m.G1
	if pN|bh&-3 == 0 {
		cJ = bh
		bi = F
		goto k
	}
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(d == 19) != 0 {
		goto cp
	}
	et = F
cq:
	pR = m.G1
	if pR == 0 {
		aG = et
		goto b
	}
	cJ = bh
	bi = et
k:
	pS = m.G1
	if pS|bk == 0 {
		goto cr
	}
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(d == 20) != 0 {
		goto cs
	}
ct:
	qw = m.G1
	if qw == 0 {
		goto cu
	}
	aG = bi
b:
	qx = m.G1
	if qx == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 56
	hg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(v)))
	hi = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(v)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(v)+20))
	hm = *(*int32)(unsafe.Add(a, uint32(v)+24))
	hn = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ho = *(*int32)(unsafe.Add(a, uint32(v)+32))
	hp = *(*int32)(unsafe.Add(a, uint32(v)+36))
	hq = *(*int32)(unsafe.Add(a, uint32(v)+40))
	hr = *(*int32)(unsafe.Add(a, uint32(v)+44))
	hs = *(*int32)(unsafe.Add(a, uint32(v)+48))
	ht = *(*int32)(unsafe.Add(a, uint32(v)+52))
	hu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = hh
	cQ = hu
	cR = hi
	cS = hj
	cT = hk
	bj = hl
	aI = hm
	bk = hn
	eB = ho
	cU = hp
	cV = hq
	eC = hr
	cW = hs
	cX = ht
	goto W
a:
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = r
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 4
	qD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = q
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 56
	m.StepsLeft = b
	return 0
X:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	d = hB
	goto Y
Z:
	eD = m.G0
	cY = eD - 16
	m.G0 = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = cR
	bl = base.B2i32(aH == 0)
	cZ = eD
	t = cY
	goto aa
ab:
	if bl != 0 {
		bc = aH
		D = cQ
		bd = bl
		E = cS
		A = cT
		F = cZ
		W = cU
		X = cV
		Y = cW
		Z = cX
		goto c
	}
	eE = aH
	eF = 0
	goto ac
ad:
	bo = B + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if aJ == 0 {
		bc = s
		D = e
		bd = B
		E = f
		A = ab
		F = aJ
		W = bm
		X = bn
		Y = bo
		Z = ac
		goto c
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bp = hF & 15
	eG = base.B2i32(bp == 7)
	if bp == 7 {
		bc = s
		D = e
		bd = B
		E = f
		A = ab
		F = aJ
		W = bp
		X = eG
		Y = bo
		Z = ac
		goto c
	}
	aK = aJ
	J = bp
	c2 = eG
	w = bo
	goto ae
af:
	if ac != 0 {
		G = c2
		c = ac
		goto e
	}
	hH = *(*int32)(unsafe.Add(a, uint32(B)))
	aL = int32(uint32(hH)>>18) & 3
	hI = base.B2i32(aI == 0)
	if aI == 0 {
		G = hI
		c = aL
		goto e
	}
	eH = base.B2i32(aL == 1)
	if aL == 1 {
		G = eH
		c = aL
		goto e
	}
	if bk != 0 {
		c3 = eH
		bq = aL
		goto ag
	}
	aG = 2
	goto b
ah:
	eJ = 0
	hK = m.G1
	if hK == 2 {
		goto cw
	}
	c4 = bq
	ag = e
	ah = ab
	eK = eJ
cx:
	hT = m.G1
	if hT == 2 {
		goto cy
	}
	c5 = eJ
cz:
	h0 = m.G1
	if h0 == 0 {
		goto cA
	}
	bu = c4
	c7 = eK
cB:
	h4 = m.G1
	eN = 0
	if base.B2i32(h4 == eN)|base.B2i32(c5 == eN) != 0 {
		goto cC
	}
	dh = bu
cD:
	iM = m.G1
	if iM == 0 {
		goto cE
	}
	di = ah
cF:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(c5 == 1) != 0 {
		goto cG
	}
cH:
	jk = m.G1
	if jk == 0 {
		goto cI
	}
cJ:
	ju = m.G1
	if ju == 1 {
		g = s
		h = e
		i = B
		j = f
		k = ab
		l = aK
		n = J
		o = c3
		p = w
		q = bq
		r = 0
		goto a
	}
	goto ai
cw:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(br)))
	hQ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(br)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(br)+8))
	c4 = hS
	ag = hP
	ah = hR
	eK = hQ
	goto cx
y:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = e3
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ag
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c7
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 16
	goto cJ
cy:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	c5 = hZ
	goto cz
cA:
	c6 = 0
	if ag == c6 {
		bs = c6
		goto z
	}
	if ag&3 != 0 {
		bs = c6
		goto z
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	bs = base.B2i32(h1&31 == 3)
z:
	bt = c4 << 2 & 12
	if bs != 0 {
		goto cK
	}
	eL = bt + 17958900
cL:
	h2 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if bs != 0 {
		goto cM
	}
	eM = bt + 17958868
cN:
	h3 = *(*int32)(unsafe.Add(a, uint32(eM)))
	bu = h3
	c7 = h2
	goto cB
cK:
	eL = bt + 17958916
	goto cL
cM:
	eM = bt + 17958884
	goto cN
cC:
	eO = 0
	h5 = m.G1
	if h5 == 2 {
		goto cO
	}
	bv = c7
	ad = bu
	eP = eO
cP:
	id = m.G1
	if id == 2 {
		goto cQ
	}
	bw = eO
cR:
	il = m.G1
	if il == 0 {
		goto cS
	}
	y = eP
cT:
	in = m.G1
	if in == 0 {
		goto cU
	}
	da = bv
cV:
	io = m.G1
	eR = 0
	if base.B2i32(io == eR)|base.B2i32(bw == eR) != 0 {
		goto cW
	}
cX:
	iq = m.G1
	if iq == 0 {
		goto cY
	}
	bx = da
A:
	ir = m.G1
	if ir == 0 {
		goto cZ
	}
	by = bx
c0:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(bw == 1) != 0 {
		goto c1
	}
	db = by
c2:
	ix = m.G1
	if ix == 0 {
		goto c3
	}
	bz = db
	dc = ad
c4:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(bw == 2) != 0 {
		goto c5
	}
	eT = bz
c6:
	iB = m.G1
	if iB == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	iL = m.G1
	if iL == 1 {
		e1 = bu
		e2 = ah
		e3 = 0
		goto y
	}
	dh = eU
	goto cD
cO:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 12
	h9 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(c8)))
	ib = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bv = ia
	ad = ic
	eP = ib
	goto cP
l:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = df
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dd
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = y
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	eU = 0
	goto B
cQ:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	bw = ik
	goto cR
cS:
	im = m.G0
	c9 = im - 32
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = 1610612736
	y = c9
	goto cT
cU:
	if bv != 0 {
		bx = bv
		goto A
	}
	eQ = 17010062
	if ad == 0 {
		bx = eQ
		goto A
	}
	da = eQ
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		dd = da
		de = ad
		df = 0
		goto l
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ad
	is = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = is
	it = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+30)) = uint16(it)
	by = y + 4
	goto c0
c1:
	m.StepsLeft = b - 1
	iv = Fn7419(m, by)
	a = m.M
	b = m.StepsLeft
	eS = 1
	iw = m.G1
	if iw == eS {
		dd = by
		de = ad
		df = eS
		goto l
	}
	db = iv
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = db
	bz = y + 4
	dc = y + 30
	goto c4
c5:
	m.StepsLeft = b - 1
	iz = Fn7403(m, 18730032, bz, dc)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		dd = bz
		de = dc
		df = 2
		goto l
	}
	eT = iz
	goto c6
c7:
	m.G0 = y + 32
	eU = eT
	goto B
cE:
	if ah&1 != 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	iN = Fn7835(m, ah)
	a = m.M
	b = m.StepsLeft
	eV = iN
c9:
	di = eV
	goto cF
c8:
	eV = ah<<8 | 14
	goto c9
cG:
	iP = m.G1
	if iP == 2 {
		goto da
	}
	bA = dh
	dk = ag
	dl = di
db:
	iX = m.G1
	if iX == 2 {
		goto dc
	}
	dm = 0
dd:
	i4 = m.G1
	eW = 0
	if base.B2i32(i4 == eW)|base.B2i32(dm == eW) != 0 {
		goto de
	}
	dn = bA
df:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(dm == 1) != 0 {
		goto dg
	}
dh:
	i9 = m.G1
	if i9 == 0 {
		goto di
	}
dj:
	e0 = 1
	jj = m.G1
	if jj == e0 {
		e1 = dh
		e2 = di
		e3 = e0
		goto y
	}
	goto cH
da:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 12
	iT = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(dj)))
	iV = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	bA = iU
	dk = iV
	dl = iW
	goto db
C:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = eZ
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(do))) = eY
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = dl
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 12
	goto dj
dc:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	dm = i3
	goto dd
de:
	m.StepsLeft = b - 1
	i5 = Fn3926(m, bA, dk, dl)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		eY = bA
		eZ = 0
		goto C
	}
	dn = i5
	goto df
dg:
	m.StepsLeft = b - 1
	Fn4016(m, dn)
	a = m.M
	b = m.StepsLeft
	eX = 1
	i8 = m.G1
	if i8 == eX {
		eY = dn
		eZ = eX
		goto C
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aM = ab
	goto al
am:
	switch aM {
	case 0:
		dH = B
		fO = aM
		b1 = aK
		dI = J
		dJ = G
		goto a1
	default:
		C = B
		dK = aM
		dL = aK
		aU = J
		V = G
		goto a4
	case 4:
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B+4)))
	e4 = base.B2i32(aN == 0)
	if aN == 0 {
		O = s
		P = e
		b8 = B
		Q = f
		d5 = e4
		b9 = aN
		aY = J
		av = G
		I = w
		goto v
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	dp = base.B2i32(jy&1 == 0)
	dq = e4
	H = aN
	goto an
ao:
	if dp == 0 {
		goto dk
	}
	e6 = dq
dl:
	dv = e6
	aQ = J
	al = G
	bM = H + 16
	goto q
dm:
	ds = e5
	ai = dr
	goto ap
dk:
	dr = H + 96
	e5 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if e5 != 0 {
		goto dm
	}
	e6 = dr
	goto dl
aq:
	dt = 0
	jB = m.G1
	if jB == 2 {
		goto dn
	}
	e8 = dt
	e9 = dt
do:
	jI = m.G1
	if jI == 2 {
		goto dp
	}
	fa = dt
dq:
	jP = m.G1
	if jP == 0 {
		goto dr
	}
	bC = e8
	bD = e9
ds:
	jS = m.G1
	if jS == 0 {
		goto dt
	}
	bE = bC
du:
	jU = m.G1
	fd = 0
	if base.B2i32(jU == fd)|base.B2i32(fa == fd) != 0 {
		goto dv
	}
	fe = bE
dw:
	du = fe
D:
	jX = m.G1
	if jX == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	fh = 1
	j7 = m.G1
	if j7 == fh {
		g = s
		h = e
		i = ds
		j = f
		k = ai
		l = H
		n = J
		o = G
		p = w
		q = c
		r = fh
		goto a
	}
	K = fg
	goto ar
dn:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 8
	jF = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(e7)))
	jH = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	e8 = jG
	e9 = jH
	goto do
dy:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 0
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bE
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = bD
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 8
	fg = 0
	goto E
dp:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	fa = jO
	goto dq
dr:
	jQ = m.G0
	fb = jQ - 16
	m.G0 = fb
	jR = *(*int32)(unsafe.Add(a, _consts[59]))
	bC = jR
	bD = fb
	goto ds
dt:
	if bC == 0 {
		goto dz
	}
	jT = *(*int32)(unsafe.Add(a, _consts[60]))
	if jT == 0 {
		du = bC
		goto D
	}
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = fc
	bE = fc
	goto du
dz:
	du = 18712896
	goto D
dv:
	m.StepsLeft = b - 1
	jV = Fn8755(m, bE)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto dy
	}
	fe = jV
	goto dw
dx:
	m.G0 = bD + 16
	fg = du
	goto E
as:
	if K == 0 {
		goto F
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(K+72))))
	if j9 != 0 {
		goto F
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(K+73))))
	if ka == 0 {
		dv = ai
		aQ = K
		al = G
		bM = H + 16
		goto q
	}
F:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	fi = 0
	aj = fi
	bF = base.B2i32(kb&1 == fi)
	goto at
au:
	if bF != 0 {
		ak = aj
		bJ = ai
		bK = K
		bL = bF
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	kd = base.B2i32(bG == 0)
	if bG == 0 {
		ak = aj
		bJ = bG
		bK = K
		bL = kd
		goto f
	}
	ke = *(*int32)(unsafe.Add(a, uint32(K)))
	bH = bG
	aO = ke
	aP = t + 12
	goto av
aw:
	m.StepsLeft = b - 1
	kg = Fn7354(m, bH, aO, aP)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		g = s
		h = e
		i = aj
		j = f
		k = bH
		l = H
		n = aO
		o = aP
		p = w
		q = c
		r = 2
		goto a
	}
	bI = kg
	goto ax
ay:
	fj = base.B2i32(bI == 0)
	if bI == 0 {
		ak = aj
		bJ = fj
		bK = aO
		bL = aP
		goto f
	}
	kj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fk = kj
	fl = fj
	goto az
aA:
	fo = bJ
	fp = ak
	goto aD
aB:
	fn = ak
	goto aC
aE:
	fq = *(*int32)(unsafe.Add(a, uint32(bM+44)))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+2)))
	L = fq
	bN = base.B2i32(km&1 == 0)
	goto aF
aG:
	if bN == 0 {
		goto dA
	}
	fr = bN
	fs = H
dB:
	dB = fr
	dC = fs
	ap = aQ
	aq = al
	bY = L + 16
	goto r
dC:
	am = dw
	dy = dx
	goto aH
dA:
	dw = L + 96
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx != 0 {
		goto dC
	}
	fr = dw
	fs = dx
	goto dB
aI:
	dz = 0
	kp = m.G1
	if kp == 2 {
		goto dD
	}
	fu = dz
	fv = dz
dE:
	kw = m.G1
	if kw == 2 {
		goto dF
	}
	fw = dz
dG:
	kD = m.G1
	if kD == 0 {
		goto dH
	}
	bO = fu
	bP = fv
dI:
	kG = m.G1
	if kG == 0 {
		goto dJ
	}
	bQ = bO
dK:
	kI = m.G1
	fz = 0
	if base.B2i32(kI == fz)|base.B2i32(fw == fz) != 0 {
		goto dL
	}
	fA = bQ
dM:
	dA = fA
G:
	kL = m.G1
	if kL == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	kV = m.G1
	if kV == 1 {
		g = s
		h = e
		i = L
		j = f
		k = am
		l = dy
		n = aQ
		o = al
		p = w
		q = c
		r = 3
		goto a
	}
	N = fC
	goto aJ
dD:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 8
	kt = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(ft)))
	kv = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	fu = ku
	fv = kv
	goto dE
dO:
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = 0
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 4
	kR = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bQ
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = bP
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 8
	fC = 0
	goto H
dF:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	fw = kC
	goto dG
dH:
	kE = m.G0
	fx = kE - 16
	m.G0 = fx
	kF = *(*int32)(unsafe.Add(a, _consts[59]))
	bO = kF
	bP = fx
	goto dI
dJ:
	if bO == 0 {
		goto dP
	}
	kH = *(*int32)(unsafe.Add(a, _consts[60]))
	if kH == 0 {
		dA = bO
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = fy
	bQ = fy
	goto dK
dP:
	dA = 18712896
	goto G
dL:
	m.StepsLeft = b - 1
	kJ = Fn8755(m, bQ)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		goto dO
	}
	fA = kJ
	goto dM
dN:
	m.G0 = bP + 16
	fC = dA
	goto H
aK:
	if N == 0 {
		goto I
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(N+72))))
	if kX != 0 {
		goto I
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(N+73))))
	if fD == 0 {
		dB = am
		dC = fD
		ap = N
		aq = al
		bY = L + 16
		goto r
	}
I:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	fE = 0
	an = fE
	bR = base.B2i32(kY&1 == fE)
	goto aL
aM:
	if bR != 0 {
		bV = am
		ao = an
		bW = N
		bX = bR
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(am)))
	k0 = base.B2i32(bS == 0)
	if bS == 0 {
		bV = bS
		ao = an
		bW = N
		bX = k0
		goto g
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(N)))
	bT = bS
	aR = k1
	aS = t + 12
	goto aN
aO:
	m.StepsLeft = b - 1
	k3 = Fn7354(m, bT, aR, aS)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		g = s
		h = e
		i = L
		j = f
		k = bT
		l = an
		n = aR
		o = aS
		p = w
		q = c
		r = 4
		goto a
	}
	bU = k3
	goto aP
aQ:
	fF = base.B2i32(bU == 0)
	if bU == 0 {
		bV = fF
		ao = an
		bW = aR
		bX = aS
		goto g
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fG = fF
	fH = k6
	goto aR
aS:
	fI = ao
	goto aT
aU:
	fJ = L
	goto aV
aW:
	k9 = *(*int32)(unsafe.Add(a, uint32(w)))
	la = *(*int32)(unsafe.Add(a, uint32(k9+32)))
	lb = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	bZ = lb
	ar = la
	as = t + 8
	goto aX
aY:
	ld = m.G1
	if ld == 2 {
		goto dQ
	}
	b0 = bZ
	dE = ar
	dF = as
dR:
	ll = m.G1
	lm = m.G1
	if lm == 2 {
		goto dS
	}
	fK = 0
dT:
	if base.B2i32(ll == 0)|base.B2i32(fK == 0) != 0 {
		goto dU
	}
	fM = b0
dV:
	lv = m.G1
	if lv == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	lF = m.G1
	if lF == 1 {
		g = s
		h = e
		i = bZ
		j = f
		k = ar
		l = as
		n = ap
		o = aq
		p = w
		q = c
		r = 5
		goto a
	}
	aT = fN
	goto aZ
dQ:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 12
	lh = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(dD)))
	lj = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	b0 = li
	dE = lj
	dF = lk
	goto dR
dX:
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = 0
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 4
	lB = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = b0
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = dF
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 12
	fN = 0
	goto J
dS:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	fK = ls
	goto dT
dU:
	fL = 1
	m.StepsLeft = b - 1
	lt = Fn8527(m, b0, dE, dF, fL)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == fL {
		goto dX
	}
	fM = lt
	goto dV
dW:
	fN = fM
	goto J
a0:
	if aT != 0 {
		B = aT
		ab = ar
		c0 = as
		bm = ap
		bn = aq
		c1 = w
		ac = c
		goto p
	}
	bc = s
	D = e
	bd = aT
	E = f
	A = ar
	F = as
	W = ap
	X = aq
	Y = w
	Z = c
	goto c
a2:
	fP = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	fQ = base.B2i32(fP == 3463)
	if fP == 3463 {
		O = s
		P = e
		b8 = dH
		Q = f
		d5 = fQ
		b9 = b1
		aY = dI
		av = dJ
		I = w
		goto v
	}
	fR = fQ
	goto a3
a5:
	dM = 0
	lJ = m.G1
	if lJ == 2 {
		goto dY
	}
	dN = bj
	dO = 20
	b2 = 18065840
	fS = dM
	fT = dM
dZ:
	lT = m.G1
	if lT == 2 {
		goto d0
	}
	fU = dM
d1:
	l8 = m.G1
	if l8 == 0 {
		goto d2
	}
	dQ = fS
	dR = fT
d3:
	md = m.G1
	fW = 0
	if base.B2i32(md == fW)|base.B2i32(fU == fW) != 0 {
		goto d4
	}
	fX = b2
d5:
	mg = m.G1
	if mg == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	mq = m.G1
	if mq == 1 {
		g = s
		h = e
		i = C
		j = f
		k = dK
		l = dL
		n = aU
		o = V
		p = w
		q = c
		r = 6
		goto a
	}
	u = fY
	goto a6
dY:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 20
	lN = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(aV)))
	lP = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	lS = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	dN = lO
	dO = lP
	b2 = lQ
	fS = lS
	fT = lR
	goto dZ
d7:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = 0
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = dN
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = dQ
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 20
	fY = 0
	goto K
d0:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 4
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	fU = lZ
	goto d1
d2:
	l9 = m.G0
	dP = l9 - 16
	m.G0 = dP
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = fV
	ma = *(*int32)(unsafe.Add(a, uint32(fV+28)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma+12)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb+328)))
	dQ = mc
	dR = dP
	goto d3
d4:
	m.StepsLeft = b - 1
	me = Fn4368(m, dQ, dN, dO, b2)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		goto d7
	}
	fX = me
	goto d5
d6:
	m.G0 = dR + 16
	fY = fX
	goto K
a7:
	fZ = u + 20
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if ms&1 == 0 {
		goto d8
	}
	f0 = fZ
d9:
	b3 = base.B2i32(f != 10)
	z = f0
	goto a8
d8:
	mt = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = mt
	goto d9
a9:
	if b3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(z))) = f
		b4 = base.B2i32(f == 0)
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = 42949672970
	ae = f
	af = b3
	goto h
bb:
	if b4 != 0 {
		at = b4
		goto s
	}
	dS = f & 3
	if dS != 0 {
		at = dS
		goto s
	}
	dT = dS
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4361(m, u, f)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		g = s
		h = e
		i = C
		j = f
		k = dT
		l = u
		n = aU
		o = V
		p = z
		q = c
		r = 7
		goto a
	}
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(z+4))) = e
	mz = base.B2i32(e == 0)
	if e == 0 {
		ae = mz
		af = at
		goto h
	}
	dU = e & 3
	if dU != 0 {
		ae = dU
		af = at
		goto h
	}
	dV = dU
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4361(m, u, e)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		g = s
		h = e
		i = C
		j = dV
		k = at
		l = u
		n = aU
		o = V
		p = z
		q = c
		r = 8
		goto a
	}
	goto bi
bj:
	dW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = dW
	b5 = base.B2i32(dW == 0)
	aX = dW
	goto bk
bl:
	if b5 != 0 {
		dZ = b5
		goto t
	}
	dX = aX & 3
	if dX != 0 {
		dZ = dX
		goto t
	}
	dY = dX
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4361(m, u, aX)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		g = s
		h = dY
		i = C
		j = ae
		k = af
		l = u
		n = aX
		o = V
		p = z
		q = c
		r = 9
		goto a
	}
	goto bo
bp:
	f1 = z + 12
	d0 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = d0
	b6 = base.B2i32(d0 == 0)
	b7 = f1
	au = d0
	goto bq
br:
	if b6 != 0 {
		d3 = b6
		goto u
	}
	d1 = au & 3
	if d1 != 0 {
		d3 = d1
		goto u
	}
	d2 = d1
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4361(m, u, au)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		g = d2
		h = b7
		i = C
		j = ae
		k = af
		l = u
		n = au
		o = V
		p = z
		q = c
		r = 10
		goto a
	}
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(z+16))) = C
	f2 = C & 3
	if f2 != 0 {
		aG = u
		goto b
	}
	d4 = f2
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn4361(m, u, C)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		g = d4
		h = b7
		i = C
		j = ae
		k = af
		l = u
		n = au
		o = V
		p = z
		q = c
		r = 11
		goto a
	}
	goto by
bz:
	f3 = *(*int32)(unsafe.Add(a, uint32(b8+16)))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+2)))
	R = f3
	ca = base.B2i32(mP&1 == 0)
	goto bA
bB:
	if ca == 0 {
		goto ea
	}
	f4 = ca
	f5 = b9
eb:
	eb = f4
	cl = f5
	a1 = aY
	az = av
	cm = R + 16
	goto w
ec:
	aw = d6
	d8 = d7
	goto bC
ea:
	d6 = R + 96
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if d7 != 0 {
		goto ec
	}
	f4 = d6
	f5 = d7
	goto eb
bD:
	d9 = 0
	mS = m.G1
	if mS == 2 {
		goto ed
	}
	f7 = d9
	f8 = d9
ee:
	mZ = m.G1
	if mZ == 2 {
		goto ef
	}
	f9 = d9
eg:
	m6 = m.G1
	if m6 == 0 {
		goto eh
	}
	cb = f7
	cc = f8
ei:
	m9 = m.G1
	if m9 == 0 {
		goto ej
	}
	cd = cb
ek:
	nb = m.G1
	gc = 0
	if base.B2i32(nb == gc)|base.B2i32(f9 == gc) != 0 {
		goto el
	}
	gd = cd
em:
	ea = gd
L:
	ne = m.G1
	if ne == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	no = m.G1
	if no == 1 {
		g = O
		h = P
		i = R
		j = Q
		k = aw
		l = d8
		n = aY
		o = av
		p = I
		q = c
		r = 12
		goto a
	}
	S = gf
	goto bE
ed:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 8
	mW = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(f6)))
	mY = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	f7 = mX
	f8 = mY
	goto ee
eo:
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = 0
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 4
	nk = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = cd
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = cc
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 8
	gf = 0
	goto M
ef:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 4
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	f9 = m5
	goto eg
eh:
	m7 = m.G0
	ga = m7 - 16
	m.G0 = ga
	m8 = *(*int32)(unsafe.Add(a, _consts[59]))
	cb = m8
	cc = ga
	goto ei
ej:
	if cb == 0 {
		goto ep
	}
	na = *(*int32)(unsafe.Add(a, _consts[60]))
	if na == 0 {
		ea = cb
		goto L
	}
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = gb
	cd = gb
	goto ek
ep:
	ea = 18712896
	goto L
el:
	m.StepsLeft = b - 1
	nc = Fn8755(m, cd)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		goto eo
	}
	gd = nc
	goto em
en:
	m.G0 = cc + 16
	gf = ea
	goto M
bF:
	if S == 0 {
		goto N
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(S+72))))
	if nq != 0 {
		goto N
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(S+73))))
	if gg == 0 {
		eb = aw
		cl = gg
		a1 = S
		az = av
		cm = R + 16
		goto w
	}
N:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	gh = 0
	ax = gh
	ce = base.B2i32(nr&1 == gh)
	goto bG
bH:
	if ce != 0 {
		ci = aw
		ay = ax
		cj = S
		ck = ce
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aw)))
	nt = base.B2i32(cf == 0)
	if cf == 0 {
		ci = cf
		ay = ax
		cj = S
		ck = nt
		goto i
	}
	nu = *(*int32)(unsafe.Add(a, uint32(S)))
	cg = cf
	aZ = nu
	a0 = t + 12
	goto bI
bJ:
	m.StepsLeft = b - 1
	nw = Fn7354(m, cg, aZ, a0)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		g = O
		h = P
		i = R
		j = Q
		k = cg
		l = ax
		n = aZ
		o = a0
		p = I
		q = c
		r = 13
		goto a
	}
	ch = nw
	goto bK
bL:
	gi = base.B2i32(ch == 0)
	if ch == 0 {
		ci = gi
		ay = ax
		cj = aZ
		ck = a0
		goto i
	}
	nz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gj = gi
	gk = nz
	goto bM
bN:
	gl = ay
	goto bO
bP:
	gm = R
	goto bQ
bR:
	gn = *(*int32)(unsafe.Add(a, uint32(cm+44)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+2)))
	T = gn
	cn = base.B2i32(nC&1 == 0)
	goto bS
bT:
	if cn == 0 {
		goto eq
	}
	gp = cn
	gq = cl
er:
	eh = gp
	ei = gq
	a4 = a1
	a5 = az
	cy = T + 16
	goto x
es:
	aA = ec
	ee = ed
	goto bU
eq:
	ec = T + 96
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ed != 0 {
		goto es
	}
	gp = ec
	gq = ed
	goto er
bV:
	ef = 0
	nF = m.G1
	if nF == 2 {
		goto et
	}
	gs = ef
	gt = ef
eu:
	nM = m.G1
	if nM == 2 {
		goto ev
	}
	gu = ef
ew:
	nT = m.G1
	if nT == 0 {
		goto ex
	}
	co = gs
	cp = gt
ey:
	nW = m.G1
	if nW == 0 {
		goto ez
	}
	cq = co
eA:
	nY = m.G1
	gx = 0
	if base.B2i32(nY == gx)|base.B2i32(gu == gx) != 0 {
		goto eB
	}
	gy = cq
eC:
	eg = gy
O:
	n1 = m.G1
	if n1 == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ob = m.G1
	if ob == 1 {
		g = O
		h = P
		i = T
		j = Q
		k = aA
		l = ee
		n = a1
		o = az
		p = I
		q = c
		r = 14
		goto a
	}
	U = gA
	goto bW
et:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 8
	nJ = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(gr)))
	nL = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	gs = nK
	gt = nL
	goto eu
eE:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = 0
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = cq
	*(*int32)(unsafe.Add(a, uint32(gz)+4)) = cp
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 8
	gA = 0
	goto P
ev:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	gu = nS
	goto ew
ex:
	nU = m.G0
	gv = nU - 16
	m.G0 = gv
	nV = *(*int32)(unsafe.Add(a, _consts[59]))
	co = nV
	cp = gv
	goto ey
ez:
	if co == 0 {
		goto eF
	}
	nX = *(*int32)(unsafe.Add(a, _consts[60]))
	if nX == 0 {
		eg = co
		goto O
	}
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = gw
	cq = gw
	goto eA
eF:
	eg = 18712896
	goto O
eB:
	m.StepsLeft = b - 1
	nZ = Fn8755(m, cq)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		goto eE
	}
	gy = nZ
	goto eC
eD:
	m.G0 = cp + 16
	gA = eg
	goto P
bX:
	if U == 0 {
		goto Q
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(U+72))))
	if od != 0 {
		goto Q
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(U+73))))
	if gB == 0 {
		eh = aA
		ei = gB
		a4 = U
		a5 = az
		cy = T + 16
		goto x
	}
Q:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	gC = 0
	aB = gC
	cr = base.B2i32(oe&1 == gC)
	goto bY
bZ:
	if cr != 0 {
		cv = aA
		aC = aB
		cw = U
		cx = cr
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aA)))
	og = base.B2i32(cs == 0)
	if cs == 0 {
		cv = cs
		aC = aB
		cw = U
		cx = og
		goto j
	}
	oh = *(*int32)(unsafe.Add(a, uint32(U)))
	ct = cs
	a2 = oh
	a3 = t + 12
	goto b0
b1:
	m.StepsLeft = b - 1
	oj = Fn7354(m, ct, a2, a3)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		g = O
		h = P
		i = T
		j = Q
		k = ct
		l = aB
		n = a2
		o = a3
		p = I
		q = c
		r = 15
		goto a
	}
	cu = oj
	goto b2
b3:
	gD = base.B2i32(cu == 0)
	if cu == 0 {
		cv = gD
		aC = aB
		cw = a2
		cx = a3
		goto j
	}
	om = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gE = gD
	gF = om
	goto b4
b5:
	gG = aC
	goto b6
b7:
	gH = T
	goto b8
b9:
	op = *(*int32)(unsafe.Add(a, uint32(I)))
	oq = *(*int32)(unsafe.Add(a, uint32(op+32)))
	or = *(*int32)(unsafe.Add(a, uint32(cy+4)))
	cz = or
	a6 = oq
	a7 = t + 8
	goto ca
cb:
	gI = 0
	ot = m.G1
	if ot == 2 {
		goto eG
	}
	cB = cz
	cC = a6
	cD = a7
	gJ = gI
eH:
	oC = m.G1
	if oC != 0 {
		goto eI
	}
	a8 = 0
eJ:
	oD = m.G1
	if oD == 2 {
		goto eK
	}
	ej = gI
eL:
	oK = m.G1
	gK = 0
	if base.B2i32(oK == gK)|base.B2i32(ej == gK) != 0 {
		goto eM
	}
	aD = cC
eN:
	oN = m.G1
	if oN != 0 {
		goto eO
	}
	ek = base.B2i32(aD == 0)
eP:
	oO = m.G1
	if oO == 0 {
		goto eQ
	}
	el = ek
	a9 = a8
eR:
	oQ = m.G1
	if oQ == 0 {
		goto eS
	}
eT:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(ej == 1) != 0 {
		goto eU
	}
	ba = a9
eV:
	oU = m.G1
	if oU == 0 {
		goto eW
	}
	gP = ba
eX:
	oW = m.G1
	if oW != 0 {
		goto eY
	}
	gQ = aD
eZ:
	bb = gQ
d:
	oX = m.G1
	if oX == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	o7 = m.G1
	if o7 == 1 {
		g = O
		h = P
		i = cz
		j = Q
		k = a6
		l = a7
		n = a4
		o = a5
		p = I
		q = c
		r = 16
		goto a
	}
	cF = em
	goto cc
eG:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 16
	ox = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(ox)))
	oy = *(*int32)(unsafe.Add(a, uint32(cA)))
	oz = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	oA = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	oB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	cB = oy
	cC = oB
	cD = oz
	gJ = oA
	goto eH
R:
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = gU
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 4
	o3 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = gR
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = gT
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 16
	em = 0
	goto m
eI:
	a8 = gJ
	goto eJ
eK:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	ej = oJ
	goto eL
eM:
	gL = 0
	m.StepsLeft = b - 1
	oL = Fn8560(m, cB, cC, cD, gL)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		gR = cB
		gS = cC
		gT = a8
		gU = gL
		goto R
	}
	aD = oL
	goto eN
eO:
	ek = cB
	goto eP
eQ:
	if ek != 0 {
		bb = a8
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if gM == 0 {
		bb = a8
		goto d
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	el = oP&15 - 7
	a9 = 0
	goto eR
eS:
	switch el {
	case 0:
		bb = a9
		goto d
	default:
		gP = a9
		goto eX
	case 4:
	}
	goto eT
eU:
	m.StepsLeft = b - 1
	oS = Fn8607(m, 2, aD, cD)
	a = m.M
	b = m.StepsLeft
	gN = 1
	oT = m.G1
	if oT == gN {
		gR = el
		gS = aD
		gT = a9
		gU = gN
		goto R
	}
	ba = oS
	goto eV
eW:
	if ba == 0 {
		goto S
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	if gO == 0 {
		goto S
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if oV&15 != 7 {
		bb = ba
		goto d
	}
S:
	em = 0
	goto m
eY:
	gQ = gP
	goto eZ
e0:
	em = bb
	goto m
cd:
	gV = o8
	goto ce
cf:
	if A&1 != 0 {
		goto e1
	}
	m.StepsLeft = b - 1
	pa = Fn7835(m, A)
	a = m.M
	b = m.StepsLeft
	gW = pa
e2:
	be = base.B2i32(E == 10)
	aE = gW
	goto cg
e1:
	gW = A<<8 | 14
	goto e2
ch:
	gX = pb
	goto ci
cj:
	gY = 0
	pd = m.G1
	if pd == 2 {
		goto e3
	}
	bf = D
	eo = 158
	gZ = gY
e4:
	pl = m.G1
	if pl == 2 {
		goto e5
	}
	g0 = gY
e6:
	ps = m.G1
	if ps == 0 {
		goto e7
	}
	bg = gZ
e8:
	pt = m.G1
	g1 = 0
	if base.B2i32(pt == g1)|base.B2i32(g0 == g1) != 0 {
		goto e9
	}
	cG = bf
fa:
	pw = m.G1
	if pw == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	pI = m.G1
	if pI == 1 {
		g = be
		h = D
		i = aE
		j = E
		k = A
		l = F
		n = W
		o = X
		p = Y
		q = Z
		r = 17
		goto a
	}
	cI = eq
	goto ck
e3:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 12
	ph = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(ph)))
	pi = *(*int32)(unsafe.Add(a, uint32(en)))
	pj = *(*int32)(unsafe.Add(a, uint32(en)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(en)+8))
	bf = pi
	eo = pj
	gZ = pk
	goto e4
fc:
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = g2
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 4
	pE = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bf
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = bg
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 12
	eq = 0
	goto n
e5:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 4
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	g0 = pr
	goto e6
e7:
	if bf != 0 {
		bg = 0
		goto e8
	}
	eq = 1
	goto n
e9:
	g2 = 0
	m.StepsLeft = b - 1
	pu = Fn8509(m, bf, eo, g2)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		goto fc
	}
	cG = pu
	goto fa
fb:
	if cG == 0 {
		cH = bg
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	if g3 == 0 {
		cH = bg
		goto o
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	if px&15 == 7 {
		cH = bg
		goto o
	}
	py = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = int32(uint32(py)>>20) & 1
o:
	eq = cH
	goto n
cl:
	if cI != 0 {
		cJ = cI
		bi = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aI != 0 {
		goto fd
	}
	er = 6
fe:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = er
	es = er
	goto cm
fd:
	er = 0
	goto fe
cn:
	m.StepsLeft = b - 1
	pL = Fn8516(m, E, 158, 2, t)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		g = es
		h = D
		i = aE
		j = E
		k = A
		l = F
		n = W
		o = X
		p = Y
		q = Z
		r = 18
		goto a
	}
	bh = pL
	goto co
cp:
	m.StepsLeft = b - 1
	pP = Fn6332(m, D, E, A, bj)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		g = bh
		h = D
		i = aE
		j = E
		k = A
		l = F
		n = W
		o = X
		p = Y
		q = Z
		r = 19
		goto a
	}
	et = pP
	goto cq
cr:
	aG = 2
	goto b
cs:
	eu = 0
	pU = m.G1
	if pU == 2 {
		goto ff
	}
	aF = D
	cL = A
	ev = eu
	g4 = eu
fg:
	p3 = m.G1
	if p3 == 2 {
		goto fh
	}
	ew = eu
fi:
	qa = m.G1
	if qa == 0 {
		goto fj
	}
	cO = ev
	ey = g4
fk:
	qe = m.G1
	g7 = 0
	if base.B2i32(qe == g7)|base.B2i32(ew == g7) != 0 {
		goto fl
	}
	ez = cO
fm:
	qh = m.G1
	if qh == 0 {
		goto fn
	}
	eA = cL
fo:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(ew == 1) != 0 {
		goto fp
	}
fq:
	ql = m.G1
	if ql == 0 {
		goto fr
	}
fs:
	qv = m.G1
	if qv == 1 {
		g = cJ
		h = D
		i = aE
		j = E
		k = A
		l = bi
		n = W
		o = X
		p = Y
		q = Z
		r = 20
		goto a
	}
	goto ct
ff:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 16
	pY = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(pY)))
	pZ = *(*int32)(unsafe.Add(a, uint32(cK)))
	p0 = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	p1 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	p2 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	aF = pZ
	cL = p2
	ev = p0
	g4 = p1
	goto fg
T:
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = hb
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq + 4
	qr = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aF
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = ey
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu + 16
	goto fs
fh:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 4
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	ew = p9
	goto fi
fj:
	ex = 0
	if aF == ex {
		cM = ex
		goto U
	}
	if aF&3 != 0 {
		cM = ex
		goto U
	}
	qb = *(*int32)(unsafe.Add(a, uint32(aF)))
	cM = base.B2i32(qb&31 == 3)
U:
	cN = ev << 2 & 12
	if cM != 0 {
		goto ft
	}
	g5 = cN + 17958836
fu:
	qc = *(*int32)(unsafe.Add(a, uint32(g5)))
	if cM != 0 {
		goto fv
	}
	g6 = cN + 17958804
fw:
	qd = *(*int32)(unsafe.Add(a, uint32(g6)))
	cO = qd
	ey = qc
	goto fk
ft:
	g5 = cN + 17958852
	goto fu
fv:
	g6 = cN + 17958820
	goto fw
fl:
	m.StepsLeft = b - 1
	qf = Fn7426(m, ey, cO)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		g9 = cL
		ha = cO
		hb = 0
		goto T
	}
	ez = qf
	goto fm
fn:
	m.StepsLeft = b - 1
	qi = Fn3904(m, cL)
	a = m.M
	b = m.StepsLeft
	eA = qi
	goto fo
fp:
	m.StepsLeft = b - 1
	Fn4015(m, ez, aF, eA)
	a = m.M
	b = m.StepsLeft
	g8 = 1
	qk = m.G1
	if qk == g8 {
		g9 = eA
		ha = ez
		hb = g8
		goto T
	}
	goto fq
fr:
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.G0 = t + 16
	m.StepsLeft = b
	return aG
}
func Fn6736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, eR, eS, eT, eU, eV, K, eW, eX, eY, eZ, e0, e1, e2, e3, c int32
	var ac, cD, cE, bH, L, cF, cG, e4, e5, e6, e7, e8, e9, fa, n, fb int32
	var fc, bI, fd, fe, bJ, cH, cI, aP, e, i, aQ, ff, cJ, g, bK, fg int32
	var fh, cK, fi, aR, fj, cL, fk, fl, aS, fm, fn, aT, fo, fp, cM, fq int32
	var aU, fr, cN, cO, fs, cP, o, aV, ft, fu, fv, aW, fw, fx, fy, aX int32
	var fz, fA, aY, fB, fC, fD, aZ, fE, cQ, bL, fF, fG, fH, fI, fJ, fK int32
	var cR, fL, fM, D, av, fN, fO, fP, fQ, fR, fS, fT, bM, fU, bN, fV int32
	var fW, cS, cT, cU, fX, fY, fZ, cV, f0, f1, cW, a0, f2, cX, f3, cY int32
	var f4, N, f5, bO, f6, cZ, c0, ai, f7, c1, c2, f8, f9, ga, gb, gc int32
	var gd, c3, ge, gf, gg, bP, gh, a1, gi, c4, bQ, gj, gk, gl, gm, gn int32
	var gp, c5, gq, gr, E, aw, gs, gt, gu, gv, gw, gx, gy, bR, gz, bS int32
	var gA, gB, c6, c7, c8, gC, gD, gE, c9, gF, gG, da, a2, gH, db, gI int32
	var dc, gJ, O, gK, bT, gL, dd, de, aj, gM, df, dg, gN, gO, gP, gQ int32
	var gR, gS, dh, gT, gU, gV, bU, gW, a3, gX, H, t, u, gY, a4, gZ int32
	var a5, g0, g1, g2, a6, g3, g4, di, bV, dj, g5, a7, g6, a8, g7, bW int32
	var dk, bX, bY, bZ, b0, a9, ax, b1, g8, g9, ha, ba, hb, hc, dl, dm int32
	var dn, do, dp, hd, ak, bb, ad, ay, bc, he, hf, dq, dr, hg, ds, dt int32
	var du, az, b2, hh, hi, hj, hk, hl, hm, P, hn, ho, hp, hq, hr, hs int32
	var ht, hu, dv, b3, p, v, al, aA, dw, w, hv, hw, hx, hy, hz, hA int32
	var hB, I, hC, dx, b4, hD, b5, bd, J, hE, dy, aB, be, hF, dz, b6 int32
	var hG, dA, dB, bf, hH, dC, dD, hI, hJ, dE, dF, h, hK, dG, bg, ae int32
	var hL, dH, bh, dI, b7, b8, b9, ca, hM, hN, dJ, hO, bi, hP, hQ, dK int32
	var dL, F, bj, hR, bk, hS, dM, aC, bl, hT, dN, cb, hU, dO, dP, bm int32
	var hV, dQ, hW, hX, dR, dS, j, hY, cc, f, hZ, bn, h0, dT, dU, dV int32
	var cd, ce, h1, cf, h2, h3, h4, h5, h6, am, h7, h8, h9, ia, ib, ic int32
	var bo, bp, cg, bq, ch, dW, id, aD, ie, ig, ih, ii, ij, ik, il, ci int32
	var im, dX, cj, in, io, G, ip, iq, dY, aE, ir, ck, cl, dZ, is, cm int32
	var d0, it, d1, iu, iv, d2, d3, d4, d5, iw, ix, iy, iz, iA, iB, an int32
	var iC, iD, iE, d6, iF, d7, d8, d, iG, iH, d9, ea, br, bs, iI, eb int32
	var iJ, iK, iL, ec, bt, iM, ed, ee, iN, iO, bu, iP, aF, aG, iQ, iR int32
	var iS, ef, eg, bv, ao, iT, eh, iU, iV, iW, ei, bw, iX, ej, ek, iY int32
	var iZ, ap, i0, i1, i2, el, em, bx, aq, i3, en, i4, i5, i6, eo, by int32
	var i7, ep, eq, i8, i9, ar, ja, jb, er, jc, jd, aH, es, je, jf, af int32
	var et, jg, jh, eu, ji, jj, ev, as, at, jk, cn, co, bz, jl, cp, ew int32
	var ex, ey, q, r, s, k, jm, cq, cr, jn, jo, jp, jq, jr, ez, eA int32
	var ag, js, Q, R, S, T, U, V, W, X, jt, ju, jv, jw, jx, jy int32
	var Y, jz, jA, jB, eB, jC, cs, jD, aI, aJ, jE, jF, jG, jH, jI, jJ int32
	var ct, jK, jL, jM, Z, cu, aa, jN, jO, jP, jQ, jR, jS, jT, bA, jU int32
	var bB, jV, jW, aK, jX, jY, bC, ah, jZ, eC, j0, j1, cv, j2, j3, bD int32
	var j4, j5, eD, j6, bE, j7, cw, eE, j8, eF, eG, aL, aM, j9, ka, bF int32
	var kb, kc, kd, au, ke, cx, cy, cz, kf, kg, kh, ki, kj, kk, cA, kl int32
	var km, kn, eH, ko, eI, eJ, aN, kp, cB, kq, kr, ks, kt, ku, kv, eK int32
	var kw, kx, bG, cC, ky, kz, kA, kB, kC, kD, kE, kF, eL, eM, kG, kH int32
	var eN, kI, kJ, kK, kL, kM, kN, kO, eO, kP, kQ, kR, eP, kS, eQ, aO int32
	var kT, x, y, z, A, B, C, kU, kV, kW, kX, kY, kZ, ab, k0, k1 int32
	var k2 int32
	_ = jo
	l = 0
	eR = m.G1
	if eR == 2 {
		goto J
	}
	c = l0
	ac = l1
	cD = l
	cE = l
	bH = l
	L = l
	cF = l
	cG = l
K:
	e4 = m.G1
	if e4 == 2 {
		goto L
	}
	n = l
M:
	fb = m.G1
	if fb == 0 {
		goto N
	}
	aP = cD
	e = cE
	i = cF
	aQ = cG
O:
	ff = m.G1
	if ff == 0 {
		goto P
	}
	g = aP
	bK = bH
Q:
	fg = m.G1
	if fg == 0 {
		goto R
	}
	aR = bK
S:
	fj = m.G1
	cL = 0
	if base.B2i32(fj == cL)|base.B2i32(n == cL) != 0 {
		goto T
	}
	aS = aR
U:
	fm = m.G1
	if fm == 0 {
		goto V
	}
	aT = aS
W:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(n == 1) != 0 {
		goto X
	}
	aU = aT
Y:
	fr = m.G1
	if aU != 0 {
		goto Z
	}
	cN = 1
aa:
	if cN == 0 {
		H = g
		t = aU
		u = L
		goto c
	}
	cO = aU
ab:
	fs = m.G1
	if fs == 0 {
		goto ac
	}
	o = cO
	aV = L
ad:
	ft = m.G1
	if ft == 0 {
		goto ae
	}
	aW = aV
af:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(n == 2) != 0 {
		goto ag
	}
	aX = aW
ah:
	fz = m.G1
	if fz == 0 {
		goto ai
	}
	aY = aX
aj:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 3) != 0 {
		goto ak
	}
	aZ = aY
al:
	fE = m.G1
	if aZ != 0 {
		goto am
	}
	cQ = 1
an:
	if cQ == 0 {
		H = g
		t = o
		u = aZ
		goto c
	}
	bL = aZ
ao:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(n == 4) != 0 {
		goto ap
	}
	a1 = bL
aq:
	gi = m.G1
	if gi == 0 {
		goto ar
	}
	bQ = a1
as:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(n == 5) != 0 {
		goto at
	}
	a3 = bQ
au:
	gX = m.G1
	if base.B2i32(gX == 0)&base.B2i32(a3 == 2) != 0 {
		ak = c
		bb = g
		ad = e
		ay = o
		bc = a3
		goto av
	}
	H = g
	t = o
	u = a3
c:
	gY = m.G1
	if gY != 0 {
		goto aw
	}
	a4 = base.B2i32(e == 2)
ax:
	gZ = m.G1
	if gZ == 0 {
		goto ay
	}
	a5 = a4
az:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(n == 6) != 0 {
		goto aA
	}
	a6 = e
aB:
	g3 = m.G1
	if g3 == 0 {
		goto aC
	}
	di = a6
aD:
	bV = a5
	dj = di
aE:
	g5 = m.G1
	if g5 != 0 {
		goto aF
	}
	a7 = base.B2i32(i == 2)
aG:
	g6 = m.G1
	if g6 == 0 {
		goto aH
	}
	b0 = c
	a9 = bV
	ax = a7
	b1 = t
aI:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(n == 7) != 0 {
		goto aJ
	}
	ba = b0
aK:
	hb = m.G1
	if hb == 0 {
		goto aL
	}
	dl = ba
aM:
	dm = dl
	dn = a9
	do = ax
	dp = b1
aN:
	hd = m.G1
	if hd == 0 {
		goto aO
	}
	ak = dm
	bb = dn
	ad = do
	ay = dp
	bc = u
av:
	he = m.G1
	if he == 0 {
		goto aP
	}
	az = ak
	b2 = bb
aQ:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(n == 8) != 0 {
		goto aR
	}
	cs = b2
aS:
	jD = m.G1
	if jD == 0 {
		eJ = az
		aN = cs
		goto aT
	}
	aI = az
	aJ = cs
m:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(n == 9) != 0 {
		goto aU
	}
	eI = aJ
aV:
	eJ = aI
	aN = eI
aT:
	kp = m.G1
	if kp == 0 {
		goto aW
	}
	cB = eJ
aX:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(n == 10) != 0 {
		goto aY
	}
	eQ = aN
aZ:
	aO = eQ
i:
	kT = m.G1
	if kT == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 32
	eV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(K)))
	eX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(K)+28))
	e3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = eW
	ac = e3
	cD = eY
	cE = eX
	bH = eZ
	L = e0
	cF = e1
	cG = e2
	goto K
a:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = C
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = x
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aQ
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 32
	m.StepsLeft = b
	return 0
L:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	n = fa
	goto M
N:
	fc = m.G0
	bI = fc - 16
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = ac
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if fd&4064 != 0 {
		goto a1
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bJ = fe
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cI = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	aP = (cH | cI) & 1
	e = cH
	i = cI
	aQ = bI
	goto O
a1:
	bJ = c + 16
	goto a2
P:
	if aP != 0 {
		H = aP
		t = bH
		u = L
		goto c
	}
	cJ = int32(uint32(e&2) >> 1)
	g = cJ | base.B2i32(e == 0)
	bK = cJ
	goto Q
R:
	if g != 0 {
		cO = bK
		goto ab
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = fh&31 - 4
	switch cK {
	case 0, 6:
		H = g
		t = cK
		u = L
		goto c
	default:
	}
	fi = *(*int32)(unsafe.Add(a, _consts[61]))
	aR = fi
	goto S
T:
	m.StepsLeft = b - 1
	fk = Fn5966(m, e, aR)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		x = c
		y = g
		z = e
		A = aR
		B = L
		C = 0
		goto a
	}
	aS = fk
	goto U
V:
	if aS != 0 {
		H = g
		t = aS
		u = L
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, _consts[62]))
	aT = fn
	goto W
X:
	m.StepsLeft = b - 1
	fp = Fn5966(m, e, aT)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fq = m.G1
	if fq == cM {
		x = c
		y = g
		z = e
		A = aT
		B = L
		C = cM
		goto a
	}
	aU = fp
	goto Y
Z:
	cN = fr
	goto aa
ac:
	cP = int32(uint32(i&2) >> 1)
	o = cP | base.B2i32(i == 0)
	aV = cP
	goto ad
ae:
	if o != 0 {
		bL = aV
		goto ao
	}
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	switch fu&31 - 4 {
	case 0, 6:
		H = g
		t = o
		u = aV
		goto c
	default:
	}
	fv = *(*int32)(unsafe.Add(a, _consts[61]))
	aW = fv
	goto af
ag:
	m.StepsLeft = b - 1
	fx = Fn5966(m, i, aW)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		x = c
		y = g
		z = e
		A = o
		B = aW
		C = 2
		goto a
	}
	aX = fx
	goto ah
ai:
	if aX != 0 {
		H = g
		t = o
		u = aX
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, _consts[62]))
	aY = fA
	goto aj
ak:
	m.StepsLeft = b - 1
	fC = Fn5966(m, i, aY)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		x = c
		y = g
		z = e
		A = o
		B = aY
		C = 3
		goto a
	}
	aZ = fC
	goto al
am:
	cQ = fE
	goto an
ap:
	fG = m.G1
	if fG == 2 {
		goto a3
	}
	D = e
	av = 16789211
a4:
	fN = m.G1
	if fN == 2 {
		goto a5
	}
	bM = 0
a6:
	fU = m.G1
	if fU != 0 {
		goto a7
	}
	bN = D & 1
a8:
	fV = m.G1
	if fV != 0 {
		goto a9
	}
	if bN != 0 {
		ai = D
		goto f
	}
	if D == 0 {
		goto q
	}
	if D&2 != 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(D)))
	if fW&31 == 10 {
		ai = D
		goto f
	}
q:
	m.StepsLeft = b - 1
	cS = Fn5984(m, av)
	a = m.M
	b = m.StepsLeft
	cT = cS
	cU = base.B2i32(11 < uint32(cS))
ba:
	fX = m.G1
	if cU|fX == 0 {
		goto bb
	}
	fZ = m.G1
	cV = 0
	if base.B2i32(fZ == cV)|base.B2i32(bM == cV) != 0 {
		goto bc
	}
	cW = av
bd:
	a0 = cW
be:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(bM == 1) != 0 {
		goto bf
	}
	N = a0
bg:
	f5 = m.G1
	if f5 == 0 {
		goto bh
	}
	c0 = D
bi:
	ai = c0
f:
	f7 = m.G1
	if f7 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gh = m.G1
	if gh == 1 {
		x = c
		y = g
		z = e
		A = o
		B = bL
		C = 4
		goto a
	}
	a1 = bP
	goto aq
a3:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 8
	fK = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(cR)))
	fM = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	D = fL
	av = fM
	goto a4
r:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = c2
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = D
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = c1
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	bP = 0
	goto n
a5:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	bM = fT
	goto a6
a7:
	bN = 0
	goto a8
a9:
	cT = bN
	cU = 0
	goto ba
bb:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<3)+uint32(_consts[63]))))
	a0 = fY
	goto be
bc:
	m.StepsLeft = b - 1
	f0 = Fn7830(m, av)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		c1 = av
		c2 = 0
		goto r
	}
	cW = f0
	goto bd
bf:
	cX = 0
	m.StepsLeft = b - 1
	f3 = Fn8653(m, D, a0, cX, cX)
	a = m.M
	b = m.StepsLeft
	cY = 1
	f4 = m.G1
	if f4 == cY {
		c1 = a0
		c2 = cY
		goto r
	}
	N = f3
	goto bg
bh:
	bO = 2
	if N == 10 {
		ai = bO
		goto f
	}
	if N&1 != 0 {
		goto bk
	}
	if N == 0 {
		ai = bO
		goto f
	}
	if N&2 != 0 {
		ai = bO
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if f6&31 != 10 {
		goto bl
	}
	cZ = N
bm:
	c0 = cZ
	goto bi
bk:
	bP = N
	goto n
bl:
	cZ = 2
	goto bm
bj:
	bP = ai
	goto n
ar:
	c4 = base.B2i32(a1 != 2)
	if a1 != 2 {
		H = g
		t = o
		u = c4
		goto c
	}
	bQ = c4
	goto as
at:
	gk = m.G1
	if gk == 2 {
		goto bn
	}
	E = i
	aw = 16789211
bo:
	gs = m.G1
	if gs == 2 {
		goto bp
	}
	bR = 0
bq:
	gz = m.G1
	if gz != 0 {
		goto br
	}
	bS = E & 1
bs:
	gA = m.G1
	if gA != 0 {
		goto bt
	}
	if bS != 0 {
		aj = E
		goto g
	}
	if E == 0 {
		goto s
	}
	if E&2 != 0 {
		goto s
	}
	gB = *(*int32)(unsafe.Add(a, uint32(E)))
	if gB&31 == 10 {
		aj = E
		goto g
	}
s:
	m.StepsLeft = b - 1
	c6 = Fn5984(m, aw)
	a = m.M
	b = m.StepsLeft
	c7 = c6
	c8 = base.B2i32(11 < uint32(c6))
bu:
	gC = m.G1
	if c8|gC == 0 {
		goto bv
	}
	gE = m.G1
	c9 = 0
	if base.B2i32(gE == c9)|base.B2i32(bR == c9) != 0 {
		goto bw
	}
	da = aw
bx:
	a2 = da
by:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(bR == 1) != 0 {
		goto bz
	}
	O = a2
bA:
	gK = m.G1
	if gK == 0 {
		goto bB
	}
	de = E
bC:
	aj = de
g:
	gM = m.G1
	if gM == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gW = m.G1
	if gW == 1 {
		x = c
		y = g
		z = e
		A = o
		B = bQ
		C = 5
		goto a
	}
	a3 = bU
	goto au
bn:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 8
	gp = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(c5)))
	gr = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	E = gq
	aw = gr
	goto bo
t:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = dg
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = E
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = df
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 8
	bU = 0
	goto o
bp:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bR = gy
	goto bq
br:
	bS = 0
	goto bs
bt:
	c7 = bS
	c8 = 0
	goto bu
bv:
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<3)+uint32(_consts[63]))))
	a2 = gD
	goto by
bw:
	m.StepsLeft = b - 1
	gF = Fn7830(m, aw)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		df = aw
		dg = 0
		goto t
	}
	da = gF
	goto bx
bz:
	db = 0
	m.StepsLeft = b - 1
	gI = Fn8653(m, E, a2, db, db)
	a = m.M
	b = m.StepsLeft
	dc = 1
	gJ = m.G1
	if gJ == dc {
		df = a2
		dg = dc
		goto t
	}
	O = gI
	goto bA
bB:
	bT = 2
	if O == 10 {
		aj = bT
		goto g
	}
	if O&1 != 0 {
		goto bE
	}
	if O == 0 {
		aj = bT
		goto g
	}
	if O&2 != 0 {
		aj = bT
		goto g
	}
	gL = *(*int32)(unsafe.Add(a, uint32(O)))
	if gL&31 != 10 {
		goto bF
	}
	dd = O
bG:
	de = dd
	goto bC
bE:
	bU = O
	goto o
bF:
	dd = 2
	goto bG
bD:
	bU = aj
	goto o
aw:
	a4 = H
	goto ax
ay:
	if a4 != 0 {
		bV = a4
		dj = e
		goto aE
	}
	a5 = 0
	goto az
aA:
	m.StepsLeft = b - 1
	g1 = Fn6743(m, e, ac)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		x = c
		y = a5
		z = e
		A = t
		B = u
		C = 6
		goto a
	}
	a6 = g1
	goto aB
aC:
	g4 = base.B2i32(0 < a6)
	if 0 < a6 {
		aO = a5
		goto i
	}
	di = g4
	goto aD
aF:
	a7 = dj
	goto aG
aH:
	if a7 != 0 {
		dm = c
		dn = bV
		do = a7
		dp = t
		goto aN
	}
	a8 = 0
	g7 = base.B2i32(c == a8)
	if c == a8 {
		bX = c
		bY = g7
		bZ = a8
		goto u
	}
	bW = c & 3
	if bW != 0 {
		bX = c
		bY = bW
		bZ = 0
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = dk
	bY = bW
	bZ = dk >> 31
u:
	b0 = bX
	a9 = a8
	ax = bZ
	b1 = bY
	goto aI
aJ:
	m.StepsLeft = b - 1
	g9 = Fn6743(m, ac, i)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		x = b0
		y = a9
		z = ax
		A = b1
		B = u
		C = 7
		goto a
	}
	ba = g9
	goto aK
aL:
	hc = base.B2i32(ax < ba)
	if ax < ba {
		aO = a9
		goto i
	}
	dl = hc
	goto aM
aO:
	aO = 6
	goto i
aP:
	if bb != 0 {
		aI = ak
		aJ = bb
		goto m
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ad)))
	dq = ay | base.B2i32(hf&31 != 5)
	if dq != 0 {
		aI = ak
		aJ = dq
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	hg = base.B2i32(dr&31 != 5)
	if dr&31 != 5 {
		aI = ak
		aJ = hg
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	dt = ds >> 31 & 6
	if ds&1073741824 != 0 {
		goto bH
	}
	du = 2
bI:
	az = du
	b2 = dt
	goto aQ
bH:
	du = dt
	goto bI
aR:
	hi = m.G1
	if hi == 2 {
		goto bJ
	}
	dv = l
	b3 = i
	p = ac
	v = ad
	al = l
	aA = l
	dw = l
	w = az
bK:
	hv = m.G1
	if hv == 2 {
		goto bL
	}
	I = l
bM:
	hC = m.G1
	if hC == 0 {
		goto bN
	}
	b5 = dv
	bd = b3
	J = dw
bO:
	hE = m.G1
	if hE == 0 {
		goto bP
	}
	bf = bd
bQ:
	hH = m.G1
	dC = 0
	if base.B2i32(hH == dC)|base.B2i32(I == dC) != 0 {
		goto bR
	}
	dE = v
bS:
	dF = bf
	h = dE
bT:
	hK = m.G1
	if hK == 0 {
		goto bU
	}
	bg = b5
	ae = dF
bV:
	hL = m.G1
	if hL == 0 {
		goto bW
	}
	b9 = bg
	ca = aA
bX:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(I == 1) != 0 {
		goto bY
	}
	bi = ae
bZ:
	hP = m.G1
	if hP == 0 {
		goto b0
	}
	dK = ca
b1:
	dL = b9
	F = bi
	bj = dK
b2:
	hR = m.G1
	if hR != 0 {
		goto b3
	}
	bk = base.B2i32(bj&18432 == 2048)
b4:
	hS = m.G1
	if hS == 0 {
		goto b5
	}
	bm = bk
b6:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(I == 2) != 0 {
		goto b7
	}
	dR = F
b8:
	dS = bm
	j = dR
b9:
	hY = m.G1
	if hY == 0 {
		goto ca
	}
	cc = dS
	f = bj
cb:
	hZ = m.G1
	if hZ == 0 {
		goto cc
	}
	bn = cc
cd:
	h0 = m.G1
	if h0 == 0 {
		goto ce
	}
	ce = bn
cf:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(I == 3) != 0 {
		goto cg
	}
	d7 = p
ch:
	d8 = ce
	d = d7
ci:
	iG = m.G1
	if iG == 0 {
		goto cj
	}
	br = d8
	bs = al
ck:
	iI = m.G1
	if bs != 0 {
		goto cl
	}
	eb = 1
cm:
	if eb != 0 {
		goto cn
	}
	bt = br
co:
	iM = m.G1
	if iM == 0 {
		goto cp
	}
	aF = bt
	aG = bs
cq:
	iQ = m.G1
	if iQ == 0 {
		goto cr
	}
	bv = aF
	ao = aG
cs:
	iT = m.G1
	if ao != 0 {
		goto ct
	}
	eh = 1
cu:
	if eh != 0 {
		goto cv
	}
	bw = bv
cw:
	iX = m.G1
	if iX == 0 {
		goto cx
	}
	bx = bw
	aq = ao
cy:
	i3 = m.G1
	if aq != 0 {
		goto cz
	}
	en = 1
cA:
	if en != 0 {
		goto cB
	}
	by = bx
cC:
	i7 = m.G1
	if i7 == 0 {
		goto cD
	}
	q = by
	r = d
	s = aq
	k = f
b:
	jm = m.G1
	if jm == 0 {
		goto cE
	}
	cq = r
	cr = w
cF:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(I == 7) != 0 {
		goto cG
	}
cH:
	jq = m.G1
	if jq == 0 {
		goto cI
	}
	eA = k
cJ:
	ag = eA
e:
	js = m.G1
	if js == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jC = m.G1
	if jC == 1 {
		x = az
		y = b2
		z = ad
		A = ay
		B = bc
		C = 8
		goto a
	}
	cs = eB
	goto aS
bJ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 32
	hm = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(P)))
	ho = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(P)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(P)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(P)+28))
	ht = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dv = hu
	b3 = ht
	p = ho
	v = hn
	al = hq
	aA = hr
	dw = hs
	w = hp
	goto bK
d:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = X
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = T
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = J
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 32
	eB = 0
	goto v
bL:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	I = hB
	goto bM
bN:
	dx = m.G0
	b4 = dx - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = b3
	hD = *(*int32)(unsafe.Add(a, uint32(v)))
	b5 = dx
	bd = base.B2i32(hD&18432 == 2048)
	J = b4
	goto bO
bP:
	if bd != 0 {
		dF = bd
		h = v
		goto bT
	}
	if v == 0 {
		goto w
	}
	if v&3 != 0 {
		goto w
	}
	aB = v + 4
j:
	be = *(*int32)(unsafe.Add(a, uint32(aB)))
	if be == 0 {
		goto cL
	}
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if hF&8220 != 0 {
		goto cM
	}
	dA = be
cN:
	dB = dA
cO:
	bf = dB
	goto bQ
w:
	switch v {
	case 0:
		aB = 18728596
		goto j
	default:
	case 2:
		goto cP
	case 6:
		goto cQ
	}
	if v&1 != 0 {
		goto cR
	}
	dy = 18730076
cS:
	aB = dy
	goto j
cQ:
	aB = 18728592
	goto j
cP:
	aB = 18728588
	goto j
cR:
	dy = 18728524
	goto cS
cL:
	dB = 0
	goto cO
cM:
	dz = be
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(dz+20)))
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if hG&8220 != 0 {
		dz = b6
		goto cT
	}
	dA = b6
	goto cN
bR:
	dD = 1
	m.StepsLeft = b - 1
	hI = Fn7422(m, bf, v, dD)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == dD {
		Q = b5
		R = bf
		S = p
		T = v
		U = al
		V = aA
		W = w
		X = 0
		goto d
	}
	dE = hI
	goto bS
bU:
	dG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bg = base.B2i32(dG == 0)
	ae = dG
	goto bV
bW:
	if bg != 0 {
		b7 = bg
		b8 = aA
		goto x
	}
	dH = ae & 3
	if dH != 0 {
		b7 = dH
		b8 = aA
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	dI = base.B2i32(bh&31 == 5)
	if bh&31 == 5 {
		dL = dI
		F = ae
		bj = bh
		goto b2
	}
	b7 = dI
	b8 = bh
x:
	b9 = b7
	ca = b8
	goto bX
bY:
	m.StepsLeft = b - 1
	hN = Fn5985(m, ae, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	hO = m.G1
	if hO == dJ {
		Q = b9
		R = ae
		S = p
		T = h
		U = al
		V = ca
		W = w
		X = dJ
		goto d
	}
	bi = hN
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bi
	hQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	dK = hQ
	goto b1
b3:
	bk = dL
	goto b4
b5:
	if bk != 0 {
		dS = bk
		j = F
		goto b9
	}
	if F == 0 {
		goto y
	}
	if F&3 != 0 {
		goto y
	}
	aC = F + 4
k:
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bl == 0 {
		goto cU
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if hT&8220 != 0 {
		goto cV
	}
	dO = bl
cW:
	dP = dO
cX:
	bm = dP
	goto b6
y:
	switch F {
	case 0:
		aC = 18728596
		goto k
	default:
	case 2:
		goto cY
	case 6:
		goto cZ
	}
	if F&1 != 0 {
		goto c0
	}
	dM = 18730076
c1:
	aC = dM
	goto k
cZ:
	aC = 18728592
	goto k
cY:
	aC = 18728588
	goto k
c0:
	dM = 18728524
	goto c1
cU:
	dP = 0
	goto cX
cV:
	dN = bl
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(dN+20)))
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if hU&8220 != 0 {
		dN = cb
		goto c2
	}
	dO = cb
	goto cW
b7:
	dQ = 1
	m.StepsLeft = b - 1
	hW = Fn7422(m, bm, F, dQ)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == dQ {
		Q = bm
		R = F
		S = p
		T = h
		U = al
		V = bj
		W = w
		X = 2
		goto d
	}
	dR = hW
	goto b8
ca:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = j
	cc = base.B2i32(p == 2)
	f = 0
	goto cb
cc:
	if cc != 0 {
		ag = f
		goto e
	}
	bn = base.B2i32(p == 0)
	goto cd
ce:
	if bn != 0 {
		cd = bn
		goto z
	}
	dT = p & 3
	if dT != 0 {
		cd = dT
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	dV = base.B2i32(dU&31 == 5)
	if dU&31 == 5 {
		d8 = dV
		d = p
		goto ci
	}
	cd = dV
z:
	ce = cd
	goto cf
cg:
	cf = 0
	h2 = m.G1
	if h2 == 2 {
		goto c3
	}
	bo = p
	bp = 5
	cg = 16859653
	bq = 3377
	ch = cf
	dW = cf
c4:
	id = m.G1
	if id != 0 {
		goto c5
	}
	aD = 2
c6:
	ie = m.G1
	if ie == 2 {
		goto c7
	}
	ci = cf
c8:
	im = m.G1
	dX = 0
	if base.B2i32(im == dX)|base.B2i32(ci == dX) != 0 {
		goto c9
	}
	G = ch
da:
	ip = m.G1
	if ip == 0 {
		goto db
	}
	cm = bp
	d0 = aD
dc:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(ci == 1) != 0 {
		goto dd
	}
de:
	iv = m.G1
	if iv == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	iF = m.G1
	if iF == 1 {
		Q = ce
		R = j
		S = p
		T = h
		U = al
		V = f
		W = w
		X = 3
		goto d
	}
	d7 = d6
	goto ch
B:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = d5
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bo
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = d4
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = d3
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 24
	d6 = 0
	goto A
c3:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 24
	h6 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(am)))
	h8 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(am)+20))
	bo = h7
	bp = h8
	cg = h9
	bq = ia
	ch = ib
	dW = ic
	goto c4
c5:
	aD = dW
	goto c6
c7:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	ci = il
	goto c8
c9:
	cj = 0
	m.StepsLeft = b - 1
	in = Fn8653(m, bo, bq, cj, cj)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		d2 = bp
		d3 = aD
		d4 = ch
		d5 = cj
		goto B
	}
	G = in
	goto da
db:
	switch G - 2 {
	case 0, 8:
		dZ = aD
		goto dg
	default:
	}
	if G == 0 {
		goto C
	}
	if G&3 != 0 {
		goto C
	}
	iq = *(*int32)(unsafe.Add(a, uint32(G)))
	ck = aD
	cl = iq & 31
D:
	if cl != bp {
		goto dh
	}
	dZ = G
dg:
	d6 = dZ
	goto A
dh:
	m.StepsLeft = b - 1
	is = Fn7837(m, bq)
	a = m.M
	b = m.StepsLeft
	cm = is
	d0 = ck
	goto dc
C:
	dY = 1
	aE = base.I32_rotl(G, int32(31))
	if base.B2i32(uint32(aE) <= 5)&(int32(base.Ui32(int32(43))>>(uint(aE)%32))&dY) == 0 {
		ck = aE
		cl = G&dY | 20
		goto D
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[45])))
	ck = aE
	cl = ir
	goto D
dd:
	m.StepsLeft = b - 1
	Fn3934(m, bo, cg, cm, G)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	iu = m.G1
	if iu == d1 {
		d2 = cm
		d3 = d0
		d4 = G
		d5 = d1
		goto B
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = d
	if d == 2 {
		ag = f
		goto e
	}
	iH = *(*int32)(unsafe.Add(a, uint32(h)))
	d9 = 127
	ea = int32(uint32(iH)>>22) & d9
	br = ea
	bs = base.B2i32(ea != d9)
	goto ck
cl:
	eb = iI
	goto cm
cn:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(I == 4) != 0 {
		goto di
	}
	ec = br
dj:
	bt = ec
	goto co
di:
	m.StepsLeft = b - 1
	iK = Fn3462(m, h)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		Q = br
		R = j
		S = d
		T = h
		U = bs
		V = f
		W = w
		X = 4
		goto d
	}
	ec = iK
	goto dj
cp:
	ed = 0
	if bt < ed {
		bu = ed
		goto E
	}
	ee = bt & 16777215
	iN = *(*int32)(unsafe.Add(a, _consts[64]))
	if iN <= ee {
		bu = 0
		goto E
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ee<<4)+uint32(_consts[65])))
	bu = iO
E:
	iP = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	aF = bu
	aG = base.B2i32(iP != 1)
	goto cq
cr:
	if aG != 0 {
		q = aF
		r = d
		s = aG
		k = f
		goto b
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(aF+71))))
	if iR&1 != 0 {
		q = aF
		r = d
		s = aG
		k = f
		goto b
	}
	iS = *(*int32)(unsafe.Add(a, uint32(j)))
	ef = 127
	eg = int32(uint32(iS)>>22) & ef
	bv = eg
	ao = base.B2i32(eg != ef)
	goto cs
ct:
	eh = iT
	goto cu
cv:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(I == 5) != 0 {
		goto dk
	}
	ei = bv
dl:
	bw = ei
	goto cw
dk:
	m.StepsLeft = b - 1
	iV = Fn3462(m, j)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		Q = bv
		R = j
		S = d
		T = h
		U = ao
		V = f
		W = w
		X = 5
		goto d
	}
	ei = iV
	goto dl
cx:
	ej = 0
	if bw < ej {
		ap = ej
		goto F
	}
	ek = bw & 16777215
	iY = *(*int32)(unsafe.Add(a, _consts[64]))
	if iY <= ek {
		ap = 0
		goto F
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ek<<4)+uint32(_consts[65])))
	ap = iZ
F:
	i0 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	if i0 != 1 {
		q = ap
		r = d
		s = ao
		k = f
		goto b
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+71))))
	if i1&1 != 0 {
		q = ap
		r = d
		s = ao
		k = f
		goto b
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	el = 127
	em = int32(uint32(i2)>>22) & el
	bx = em
	aq = base.B2i32(em != el)
	goto cy
cz:
	en = i3
	goto cA
cB:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(I == 6) != 0 {
		goto dm
	}
	eo = bx
dn:
	by = eo
	goto cC
dm:
	m.StepsLeft = b - 1
	i5 = Fn3462(m, d)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		Q = bx
		R = j
		S = d
		T = h
		U = aq
		V = f
		W = w
		X = 6
		goto d
	}
	eo = i5
	goto dn
cD:
	ep = 0
	if by < ep {
		ar = ep
		goto G
	}
	eq = by & 16777215
	i8 = *(*int32)(unsafe.Add(a, _consts[64]))
	if i8 <= eq {
		ar = 0
		goto G
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(eq<<4)+uint32(_consts[65])))
	ar = i9
G:
	ja = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if ja != 1 {
		q = ar
		r = d
		s = aq
		k = f
		goto b
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ar+71))))
	if jb&1 != 0 {
		q = ar
		r = d
		s = aq
		k = f
		goto b
	}
	er = h + 16
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if jc&32 != 0 {
		goto do
	}
	aH = er
dp:
	es = j + 16
	je = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if je&32 != 0 {
		goto dq
	}
	af = es
dr:
	et = d + 16
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if jg&32 != 0 {
		goto ds
	}
	eu = et
dt:
	ji = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if ji != 1 {
		q = aH
		r = d
		s = af
		k = f
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if jj != 1 {
		q = aH
		r = d
		s = af
		k = f
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ev == 0 {
		ag = f
		goto e
	}
	if 1 < ev {
		ag = f
		goto e
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if as < 0 {
		q = aH
		r = as
		s = af
		k = f
		goto b
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	jk = base.B2i32(at < 0)
	if at < 0 {
		q = at
		r = as
		s = af
		k = jk
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if base.I32_extend8_s(cn) < 0 {
		q = at
		r = as
		s = af
		k = cn
		goto b
	}
	co = 255
	bz = cn & co
	jl = base.B2i32(uint32(bz) < uint32(as&co))
	if jl == 0 {
		goto du
	}
dv:
	cp = 0
	if bz == at&255 {
		goto dw
	}
	ew = cp
dx:
	if uint32(bz) < uint32(as&co) {
		goto dy
	}
	ex = ew
dz:
	if w&-3 != 0 {
		goto dA
	}
	ey = ex
dB:
	ag = ey
	goto e
do:
	jd = *(*int32)(unsafe.Add(a, uint32(er)))
	aH = jd
	goto dp
dq:
	jf = *(*int32)(unsafe.Add(a, uint32(es)))
	af = jf
	goto dr
ds:
	jh = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = jh
	goto dt
du:
	if uint32(bz) < uint32(at&255) {
		ag = 6
		goto e
	}
	goto dv
dw:
	ew = 6
	goto dx
dy:
	ex = cp
	goto dz
dA:
	ey = cp
	goto dB
cE:
	cq = base.B2i32(w&-3 != 0)
	cr = J + 8
	goto cF
cG:
	m.StepsLeft = b - 1
	jo = Fn7538(m, h, j, cq, 4086, cr)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		Q = q
		R = j
		S = cq
		T = h
		U = s
		V = k
		W = cr
		X = 7
		goto d
	}
	goto cH
cI:
	jr = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if jr == 2 {
		goto dC
	}
	ez = 0
dD:
	eA = ez
	goto cJ
dC:
	ez = 6
	goto dD
cK:
	m.G0 = J + 16
	eB = ag
	goto v
aU:
	jF = m.G1
	if jF == 2 {
		goto dE
	}
	Z = i
	cu = ad
	aa = ac
dF:
	jN = m.G1
	if jN == 2 {
		goto dG
	}
	bA = 0
dH:
	jU = m.G1
	if jU != 0 {
		goto dI
	}
	bB = base.B2i32(cu != 2)
dJ:
	jV = m.G1
	if jV == 0 {
		goto dK
	}
	bC = Z
	ah = bB
dL:
	jZ = m.G1
	eC = 0
	if base.B2i32(jZ == eC)|base.B2i32(bA == eC) != 0 {
		goto dM
	}
	cv = bC
dN:
	j2 = m.G1
	if j2 == 0 {
		goto dO
	}
	bD = cv
dP:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(bA == 1) != 0 {
		goto dQ
	}
	bE = bD
dR:
	j7 = m.G1
	if j7 == 0 {
		goto dS
	}
	cw = bE
	eE = ah
dT:
	j8 = m.G1
	if j8 == 0 {
		goto dU
	}
	eG = eE
dV:
	aL = cw
	aM = eG
l:
	j9 = m.G1
	if j9 == 0 {
		goto dW
	}
	bF = aM
dX:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(bA == 2) != 0 {
		goto dY
	}
dZ:
	kd = m.G1
	if kd == 0 {
		goto d0
	}
	au = bF
h:
	ke = m.G1
	if ke == 0 {
		eH = au
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ko = m.G1
	if ko == 1 {
		x = aI
		y = aJ
		z = ad
		A = ay
		B = bc
		C = 9
		goto a
	}
	eI = eH
	goto aV
dE:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 12
	jJ = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(ct)))
	jL = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	Z = jL
	cu = jK
	aa = jM
	goto dF
p:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = cz
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cy
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = aa
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 12
	eH = 0
	goto H
dG:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	bA = jT
	goto dH
dI:
	bB = cu
	goto dJ
dK:
	if bB != 0 {
		cw = Z
		eE = bB
		goto dT
	}
	jW = base.B2i32(Z != 2)
	if Z != 2 {
		aL = Z
		aM = jW
		goto l
	}
	aK = 6
	if aa&1 != 0 {
		au = aK
		goto h
	}
	if aa == 0 {
		aL = Z
		aM = aK
		goto l
	}
	if aa&2 != 0 {
		aL = Z
		aM = aK
		goto l
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch jX&31 - 4 {
	case 0, 6:
		au = aK
		goto h
	default:
	}
	jY = *(*int32)(unsafe.Add(a, _consts[61]))
	bC = jY
	ah = aK
	goto dL
dM:
	m.StepsLeft = b - 1
	j0 = Fn5966(m, aa, bC)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		cx = bC
		cy = ah
		cz = 0
		goto p
	}
	cv = j0
	goto dN
dO:
	if cv != 0 {
		au = ah
		goto h
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[62]))
	bD = j3
	goto dP
dQ:
	m.StepsLeft = b - 1
	j5 = Fn5966(m, aa, bD)
	a = m.M
	b = m.StepsLeft
	eD = 1
	j6 = m.G1
	if j6 == eD {
		cx = bD
		cy = ah
		cz = eD
		goto p
	}
	bE = j5
	goto dR
dS:
	if bE == 0 {
		aL = bE
		aM = ah
		goto l
	}
	au = ah
	goto h
dU:
	eF = 10
	if cw != 2 {
		au = eF
		goto h
	}
	eG = eF
	goto dV
dW:
	ka = *(*int32)(unsafe.Add(a, _consts[4]))
	bF = ka
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn3887(m, bF, 16809532, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		cx = aL
		cy = bF
		cz = 2
		goto p
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if aN != 10 {
		aO = aN
		goto i
	}
	cB = aQ + 12
	goto aX
aY:
	kr = m.G1
	if kr == 2 {
		goto d1
	}
	bG = 1
	cC = cB
d2:
	ky = m.G1
	kz = m.G1
	if kz == 2 {
		goto d3
	}
	eL = 0
d4:
	if base.B2i32(ky == 0)|base.B2i32(eL == 0) != 0 {
		goto d5
	}
	eN = bG
d6:
	kI = m.G1
	if kI == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kS = m.G1
	if kS == 1 {
		x = cB
		y = aN
		z = ad
		A = ay
		B = bc
		C = 10
		goto a
	}
	eQ = eP
	goto aZ
d1:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 8
	kv = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(eK)))
	kx = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	bG = kw
	cC = kx
	goto d2
d8:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = eM
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bG
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = cC
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 8
	eP = 0
	goto I
d3:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	eL = kF
	goto d4
d5:
	eM = 0
	m.StepsLeft = b - 1
	kG = Fn8588(m, bG, cC, eM)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto d8
	}
	eN = kG
	goto d6
d7:
	eP = eN
	goto I
a0:
	m.G0 = aQ + 16
	m.StepsLeft = b
	return aO
}
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bP, eE, l, aS, aT, bQ, eF, eG, bR, aU, bS, bT, bU, z, bV, eH int32
	var bW, P, bX, bY, Q, eI, bZ, R, b0, b1, S, eJ, aV, T, b2, b3 int32
	var U, eK, b4, b5, g, h, p, eL, as, aW, eM, b6, b7, b8, b9, aX int32
	var aY, at, C, D, au, ca, eN, cb, cc, aZ, cd, ce, a0, A, cf, eO int32
	var cg, V, ch, ci, W, eP, cj, X, ck, cl, Y, eQ, a1, Z, cm, cn int32
	var aa, eR, co, cp, i, j, q, eS, av, a2, eT, cq, cr, cs, ct, a3 int32
	var a4, aw, E, F, ax, cu, eU, cv, cw, c, r, cx, ay, cy, cz, cA int32
	var cB, az, cC, a5, cD, eV, cE, cF, cG, cH, cI, cJ, cK, eW, cL, eX int32
	var cM, eY, cN, cO, eZ, e0, e1, cP, cQ, aA, cR, a6, e2, cS, cT, cU int32
	var cV, cW, cX, cY, aB, cZ, c0, c1, c2, c3, c4, aC, c5, a7, e3, c6 int32
	var c7, c8, c9, da, db, dc, e4, d, ab, dd, a8, a9, aD, de, df, dg int32
	var dh, e5, ba, aE, di, e6, bb, dj, e7, bc, ac, aF, G, aG, ad, dk int32
	var dl, bd, ae, s, af, ag, dm, be, ah, aH, H, aI, ai, dn, do, bf int32
	var aj, t, ak, al, dp, I, e8, aJ, J, am, bg, bh, dq, e9, fa, dr int32
	var bi, ds, dt, du, dv, dw, dx, K, B, dy, dz, dA, bj, fb, dB, dC int32
	var dD, an, bk, aK, dE, fc, fd, bl, dF, ao, fe, ff, dG, aL, bm, dH int32
	var bn, u, dI, fg, fh, ap, v, bo, w, dJ, aM, n, e, dK, dL, fi int32
	var fj, fk, dM, fl, fm, fn, bp, bq, aN, dN, dO, dP, dQ, br, fo, aq int32
	var o, fp, bs, bt, dR, fq, fr, dS, bu, dT, dU, f, dV, dW, fs, ft int32
	var fu, dX, fv, fw, fx, bv, bw, aO, fy, dY, dZ, bx, d0, d1, d2, fz int32
	var aP, by, fA, bz, bA, d3, fB, fC, d4, bB, d5, d6, d7, d8, d9, ea int32
	var eb, ec, fD, aQ, bC, fE, bD, bE, ed, fF, fG, ee, bF, ef, eg, eh int32
	var ei, ej, x, bG, y, ek, bH, el, bI, bJ, em, fH, bK, en, eo, bL int32
	var L, N, fI, O, ep, fJ, fK, eq, fL, er, es, et, eu, ev, fM, ar int32
	var ew, fN, bM, bN, ex, fO, fP, ey, bO, ez, eA, fQ, fR, eB, eC, k int32
	var eD int32
	var aR int64
	_ = e8
	bP = 0
	eE = m.G0
	l = eE - 1024
	m.G0 = l
	if l3 < l1 {
		goto B
	}
	if l1 == l3 {
		goto C
	}
	if l1 <= 0 {
		goto D
	}
	if l1 == 1 {
		goto E
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if ce != 1 {
		goto F
	}
	if uint32(l1) <= 4 {
		goto G
	}
	fg = *(*int32)(unsafe.Add(a, _consts[57]))
	if l4 != fg {
		goto k
	}
	fh = m.G0
	ap = fh - 2048
	m.G0 = ap
	v = l1 + 1
	bo = -2048
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = bo + ap
	*(*int32)(unsafe.Add(a, uint32(w+2076))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2072))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2068))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2064))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2060))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2056))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2052))) = v
	*(*int32)(unsafe.Add(a, uint32(w+2048))) = v
	dJ = bo + 32
	if dJ != 0 {
		bo = dJ
		goto H
	}
	if uint32(l0) < uint32(l0+l1) {
		goto I
	}
J:
	dP = -1
	dQ = l1 + l2
	br = l2 + l3
	if uint32(br) < uint32(dQ) {
		bx = dP
		goto l
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aq = l2
	o = dQ
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fo != fp {
		goto m
	}
	if l1 != 0 {
		goto L
	}
M:
	dU = 0
N:
	if dU != 0 {
		goto m
	}
	bx = aq - l2
l:
	m.G0 = ap + 2048
	k = bx
a:
	m.G0 = l + 1024
	m.StepsLeft = b
	return k
B:
	k = -1
	goto a
C:
	if l1 != 0 {
		goto O
	}
P:
	bT = 0
Q:
	if bT != 0 {
		goto R
	}
	bU = 0
S:
	k = bU
	goto a
O:
	aS = l0
	aT = l2
	bQ = l1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bR = eF - eG
	if bR != 0 {
		bT = bR
		goto Q
	}
	aU = 1
	bS = bQ - aU
	if bS != 0 {
		aS = aS + aU
		aT = aT + aU
		bQ = bS
		goto T
	}
	goto P
R:
	bU = -1
	goto S
D:
	k = 0
	goto a
E:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bV = 0
	if l2&3 == bV {
		goto n
	}
	if l3 == 0 {
		goto n
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eH == z&255 {
		goto U
	}
	bW = 1
	P = l3 - bW
	bX = 0
	bY = base.B2i32(P != bX)
	Q = l2 + bW
	if Q&3 == bX {
		g = Q
		h = P
		p = bY
		goto b
	}
	if P == 0 {
		g = Q
		h = P
		p = bY
		goto b
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if eI == z&255 {
		C = Q
		D = P
		goto e
	}
	bZ = 2
	R = l3 - bZ
	b0 = 0
	b1 = base.B2i32(R != b0)
	S = l2 + bZ
	if S&3 == b0 {
		g = S
		h = R
		p = b1
		goto b
	}
	if R == 0 {
		g = S
		h = R
		p = b1
		goto b
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if eJ == z&255 {
		C = S
		D = R
		goto e
	}
	aV = 3
	T = l3 - aV
	b2 = 0
	b3 = base.B2i32(T != b2)
	U = l2 + aV
	if U&aV == b2 {
		g = U
		h = T
		p = b3
		goto b
	}
	if T == 0 {
		g = U
		h = T
		p = b3
		goto b
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if eK == z&255 {
		C = U
		D = T
		goto e
	}
	b4 = 4
	b5 = l3 - b4
	g = l2 + b4
	h = b5
	p = base.B2i32(b5 != 0)
b:
	if p == 0 {
		goto o
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eL == z&255 {
		aY = g
		at = h
		goto p
	}
	if uint32(h) < 4 {
		aY = g
		at = h
		goto p
	}
	as = g
	aW = h
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(as)))
	b6 = eM ^ z&255*16843009
	b7 = -2139062144
	if (16843008-b6|b6)&b7 != b7 {
		C = as
		D = aW
		goto e
	}
	b8 = 4
	b9 = as + b8
	aX = aW - b8
	if 3 < uint32(aX) {
		as = b9
		aW = aX
		goto V
	}
	aY = b9
	at = aX
p:
	if at == 0 {
		goto o
	}
	C = aY
	D = at
e:
	au = C
	ca = D
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if z&255 == eN {
		goto X
	}
	cb = 1
	cc = ca - cb
	if cc != 0 {
		au = au + cb
		ca = cc
		goto W
	}
o:
	aZ = 0
Y:
	if aZ != 0 {
		goto Z
	}
	cd = -1
aa:
	k = cd
	goto a
n:
	g = l2
	h = l3
	p = base.B2i32(l3 != bV)
	goto b
U:
	C = l2
	D = l3
	goto e
X:
	aZ = au
	goto Y
Z:
	cd = aZ - l2
	goto aa
k:
	x = l1 + 1
	bG = -1024
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = bG + l
	*(*int32)(unsafe.Add(a, uint32(y+1052))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1048))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1044))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1040))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1036))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1032))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1028))) = x
	*(*int32)(unsafe.Add(a, uint32(y+1024))) = x
	ek = bG + 32
	if ek != 0 {
		bG = ek
		goto ab
	}
	bH = l0 + l1
	if uint32(bH) <= uint32(l0) {
		goto q
	}
	el = l1 & 3
	if el != 0 {
		goto ac
	}
	bL = l0
ad:
	if uint32(l1) < 4 {
		goto q
	}
	L = bL
	N = bH - bL
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	O = 2
	*(*int32)(unsafe.Add(a, uint32(l+fI<<(uint(O)%32)))) = N
	ep = 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+ep))))
	*(*int32)(unsafe.Add(a, uint32(l+fJ<<(uint(O)%32)))) = N - ep
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	*(*int32)(unsafe.Add(a, uint32(l+fK<<(uint(O)%32)))) = N - O
	eq = 3
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(L+eq))))
	*(*int32)(unsafe.Add(a, uint32(l+fL<<(uint(O)%32)))) = N - eq
	er = 4
	es = L + er
	if es != bH {
		L = es
		N = N - er
		goto ae
	}
q:
	et = -1
	eu = l1 + l2
	ev = l2 + l3
	if uint32(ev) < uint32(eu) {
		k = et
		goto a
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ar = l2
	ew = eu
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fM != fN {
		goto r
	}
	if l1 != 0 {
		goto ag
	}
s:
	eA = 0
ah:
	if eA != 0 {
		goto r
	}
	k = ar - l2
	goto a
ai:
	ea = l3 - l1
	if 0 <= ea {
		goto aj
	}
ak:
	ej = -1
al:
	k = ej
	goto a
am:
	d0 = l3 - l1
	if 0 <= d0 {
		goto an
	}
ao:
	d9 = -1
ap:
	k = d9
	goto a
F:
	switch ce - 2 {
	case 0:
		goto am
	default:
		goto k
	case 2:
		goto ai
	}
G:
	a0 = 0
	if l1 == a0 {
		u = l2
		goto d
	}
	if uint32(l3) < uint32(l1) {
		bn = a0
		goto t
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cf = 0
	if l2&3 == cf {
		goto u
	}
	if l3 == 0 {
		goto u
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eO == A&255 {
		goto aq
	}
	cg = 1
	V = l3 - cg
	ch = 0
	ci = base.B2i32(V != ch)
	W = l2 + cg
	if W&3 == ch {
		i = W
		j = V
		q = ci
		goto c
	}
	if V == 0 {
		i = W
		j = V
		q = ci
		goto c
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if eP == A&255 {
		E = W
		F = V
		goto f
	}
	cj = 2
	X = l3 - cj
	ck = 0
	cl = base.B2i32(X != ck)
	Y = l2 + cj
	if Y&3 == ck {
		i = Y
		j = X
		q = cl
		goto c
	}
	if X == 0 {
		i = Y
		j = X
		q = cl
		goto c
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if eQ == A&255 {
		E = Y
		F = X
		goto f
	}
	a1 = 3
	Z = l3 - a1
	cm = 0
	cn = base.B2i32(Z != cm)
	aa = l2 + a1
	if aa&a1 == cm {
		i = aa
		j = Z
		q = cn
		goto c
	}
	if Z == 0 {
		i = aa
		j = Z
		q = cn
		goto c
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if eR == A&255 {
		E = aa
		F = Z
		goto f
	}
	co = 4
	cp = l3 - co
	i = l2 + co
	j = cp
	q = base.B2i32(cp != 0)
c:
	if q == 0 {
		goto v
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eS == A&255 {
		a4 = i
		aw = j
		goto w
	}
	if uint32(j) < 4 {
		a4 = i
		aw = j
		goto w
	}
	av = i
	a2 = j
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(av)))
	cq = eT ^ A&255*16843009
	cr = -2139062144
	if (16843008-cq|cq)&cr != cr {
		E = av
		F = a2
		goto f
	}
	cs = 4
	ct = av + cs
	a3 = a2 - cs
	if 3 < uint32(a3) {
		av = ct
		a2 = a3
		goto ar
	}
	a4 = ct
	aw = a3
w:
	if aw == 0 {
		goto v
	}
	E = a4
	F = aw
f:
	ax = E
	cu = F
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if A&255 == eU {
		goto at
	}
	cv = 1
	cw = cu - cv
	if cw != 0 {
		ax = ax + cv
		cu = cw
		goto as
	}
v:
	c = 0
au:
	if l1 == 1 {
		u = c
		goto d
	}
	if c == 0 {
		u = c
		goto d
	}
	r = l2 - c + l3
	if uint32(r) < uint32(l1) {
		bn = a0
		goto t
	}
	switch l1 - 2 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	}
	dc = r + c
	e4 = m.G0
	d = e4 - 1056
	m.G0 = d
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(d)+1048)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+1040)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+1032)) = aR
	*(*int64)(unsafe.Add(a, uint32(d)+1024)) = aR
	ab = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = ab + l0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	a9 = 2
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(d+a8<<(uint(a9)%32)))) = ab + aD
	de = d + 1024
	df = 3
	dg = 28
	dh = de + int32(uint32(a8)>>(uint(df)%32))&dg
	e5 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = int32(int64(e5) | int64(aD<<(uint(a8)%32)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dd+aD))))
	aE = ab + a9
	*(*int32)(unsafe.Add(a, uint32(d+ba<<(uint(a9)%32)))) = aE
	di = de + int32(uint32(ba)>>(uint(df)%32))&dg
	e6 = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = int32(int64(e6) | int64(aD<<(uint(ba)%32)))
	if aE != l1&-2 {
		ab = aE
		goto ay
	}
	if l1&1 != 0 {
		goto az
	}
aA:
	bc = 1
	ac = 0
	aF = bc
	G = -1
	aG = bc
	ad = bc
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(G+l0+aF))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aG))))
	if dk == dl {
		goto aC
	}
	if uint32(dl) < uint32(dk) {
		goto aD
	}
	bd = 1
	ae = ac + bd
	s = ac
	af = bd
	ag = bd
g:
	dm = ag + ae
	if uint32(dm) < uint32(l1) {
		ac = ae
		aF = ag
		G = s
		aG = dm
		ad = af
		goto aB
	}
	be = 1
	ah = 0
	aH = be
	H = -1
	aI = be
	ai = be
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(H+l0+aH))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aI))))
	if dn == do {
		goto aF
	}
	if uint32(dn) < uint32(do) {
		goto aG
	}
	bf = 1
	aj = ah + bf
	t = ah
	ak = bf
	al = bf
h:
	dp = al + aj
	if uint32(dp) < uint32(l1) {
		ah = aj
		aH = al
		H = t
		aI = dp
		ai = ak
		goto aE
	}
	I = 1
	e8 = base.B2i32(uint32(s+I) < uint32(t+I))
	if uint32(s+I) < uint32(t+I) {
		goto aH
	}
	aJ = af
aI:
	if uint32(s+I) < uint32(t+I) {
		goto aJ
	}
	J = s
aK:
	am = J + 1
	if am != 0 {
		goto aL
	}
aM:
	dt = 0
aN:
	if dt != 0 {
		goto aO
	}
	dw = aJ
	dx = l1 - aJ
aP:
	if uint32(l1) <= uint32(dc-c) {
		goto aQ
	}
aR:
	dH = 0
aS:
	m.G0 = d + 1056
	bn = dH
t:
	u = bn
d:
	if u != 0 {
		goto aT
	}
	dI = -1
aU:
	k = dI
	goto a
u:
	i = l2
	j = l3
	q = base.B2i32(l3 != cf)
	goto c
aq:
	E = l2
	F = l3
	goto f
at:
	c = ax
	goto au
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 16711935
	cZ = 8
	c0 = 24
	c1 = base.I32_rotr(cY&aB, cZ) | base.I32_rotr(cY, c0)&aB
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c3 = base.I32_rotr(c2&aB, cZ) | base.I32_rotr(c2, c0)&aB
	c4 = r - 4
	if c4 != 0 {
		goto aV
	}
	c9 = c1
aW:
	if c3 == c9 {
		goto aX
	}
	da = 0
aY:
	db = da
aZ:
	u = db
	goto d
aw:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cL = 16
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cM = 24
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cN = 8
	cO = eW<<(uint(cL)%32) | eX<<(uint(cM)%32) | eY<<(uint(cN)%32)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	cP = eZ<<(uint(cL)%32) | e0<<(uint(cM)%32) | e1<<(uint(cN)%32)
	cQ = r - 3
	if cQ != 0 {
		goto a0
	}
	cV = cO
a1:
	if cP == cV {
		goto a2
	}
	cW = 0
a3:
	cX = cW
a4:
	u = cX
	goto d
av:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ay = 8
	cy = cx<<(uint(ay)%32) | int32(uint32(cx)>>(uint(ay)%32))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	cA = cz<<(uint(ay)%32) | int32(uint32(cz)>>(uint(ay)%32))
	cB = r - 2
	if cB != 0 {
		goto a5
	}
	cH = cy
a6:
	cI = 65535
	if cH&cI == cA&cI {
		goto a7
	}
	cJ = 0
a8:
	cK = cJ
a9:
	u = cK
	goto d
a5:
	az = c
	cC = cB
	a5 = cy
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 65535
	if a5&cD == cA&cD {
		cK = az
		goto a9
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(az+2))))
	cE = eV | a5<<8
	cF = 1
	cG = cC - cF
	if cG != 0 {
		az = az + cF
		cC = cG
		a5 = cE
		goto ba
	}
	cH = cE
	goto a6
a7:
	cJ = r + c - 2
	goto a8
a0:
	aA = c
	cR = cQ
	a6 = cO
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cP == a6 {
		cX = aA
		goto a4
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+3))))
	cS = (a6 | e2) << 8
	cT = 1
	cU = cR - cT
	if cU != 0 {
		aA = aA + cT
		cR = cU
		a6 = cS
		goto bb
	}
	cV = cS
	goto a1
a2:
	cW = r + c - 3
	goto a3
aV:
	aC = c
	c5 = c4
	a7 = c1
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c3 == a7 {
		db = aC
		goto aZ
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+4))))
	c6 = e3 | a7<<8
	c7 = 1
	c8 = c5 - c7
	if c8 != 0 {
		aC = aC + c7
		c5 = c8
		a7 = c6
		goto bc
	}
	c9 = c6
	goto aW
aX:
	da = r + c - 4
	goto aY
az:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aE+l0))))
	eD = 3
	*(*int32)(unsafe.Add(a, uint32(d+bb<<2))) = ab + eD
	dj = d + 1024 + int32(uint32(bb)>>(uint(eD)%32))&28
	e7 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = int32(int64(e7) | int64(int32(1)<<(uint(bb)%32)))
	goto aA
aC:
	if aF != ad {
		ae = ac
		s = G
		af = ad
		ag = aF + 1
		goto g
	}
	ae = ac + ad
	s = G
	af = ad
	ag = 1
	goto g
aD:
	ae = aG
	s = G
	af = aG - G
	ag = 1
	goto g
aF:
	if aH != ai {
		aj = ah
		t = H
		ak = ai
		al = aH + 1
		goto h
	}
	aj = ah + ai
	t = H
	ak = ai
	al = 1
	goto h
aG:
	aj = aI
	t = H
	ak = aI - H
	al = 1
	goto h
aH:
	aJ = ak
	goto aI
aJ:
	J = t
	goto aK
aL:
	bg = l0
	bh = l0 + aJ
	dq = am
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	dr = e9 - fa
	if dr != 0 {
		dt = dr
		goto aN
	}
	bi = 1
	ds = dq - bi
	if ds != 0 {
		bg = bg + bi
		bh = bh + bi
		dq = ds
		goto bd
	}
	goto aM
aO:
	du = l1 + (J ^ -1)
	if uint32(du) < uint32(J) {
		goto be
	}
	dv = du
bf:
	dw = dv + 1
	dx = 0
	goto aP
be:
	dv = J
	goto bf
aQ:
	K = 0
	B = c
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 0
	dz = B + l1
	dA = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(dz-dA))))
	fb = *(*int32)(unsafe.Add(a, uint32(d+1024+int32(uint32(bj)>>3)&28)))
	if int32(uint32(fb)>>(uint(bj)%32))&dA == dy {
		aL = dz
		bm = dy
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d+bj<<2)))
	if dB != l1 {
		goto bh
	}
	if uint32(K) < uint32(am) {
		goto bi
	}
	an = K
bj:
	if uint32(an) < uint32(l1) {
		goto bk
	}
bl:
	ao = J
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ao+1) <= uint32(K) {
		dH = B
		goto aS
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(ao+l0))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ao+B))))
	if fe == ff {
		ao = ao - 1
		goto bm
	}
	aL = B + dw
	bm = dx
x:
	if uint32(l1) <= uint32(dc-aL) {
		K = bm
		B = aL
		goto bg
	}
	goto aR
y:
	aL = dG
	bm = 0
	goto x
bh:
	dC = l1 - dB
	if uint32(K) < uint32(dC) {
		goto bn
	}
	dD = K
bo:
	dG = B + dD
	goto y
bn:
	dD = dC
	goto bo
bp:
	dG = aK + (1 - am)
	goto y
bi:
	an = am
	goto bj
bk:
	bk = l0 + an
	aK = B + an
	dE = l1 - an
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fc != fd {
		goto bp
	}
	bl = 1
	dF = dE - bl
	if dF != 0 {
		bk = bk + bl
		aK = aK + bl
		dE = dF
		goto bq
	}
	goto bl
aT:
	dI = u - l2
	goto aU
I:
	aM = l1
	n = l0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(e) <= 191 {
		goto bs
	}
	if uint32(e) < 240 {
		goto bt
	}
	dK = 4
bu:
	if uint32(e) < 224 {
		goto bv
	}
	dL = dK
bw:
	if aM < dL {
		aN = e | 256
		goto i
	}
	if uint32(e) <= 223 {
		goto bx
	}
	if uint32(e) <= 239 {
		goto by
	}
	if 244 < uint32(e) {
		goto bz
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	bp = -95
	bq = fl + (fm+(fn+e*bp)*bp)*bp
z:
	aN = bq & 255
i:
	*(*int32)(unsafe.Add(a, uint32(ap+aN<<2))) = aM
	dN = 1
	dO = aM - dN
	if dO != 0 {
		aM = dO
		n = n + dN
		goto br
	}
	goto J
bs:
	aN = e | 256
	goto i
bt:
	dK = 3
	goto bu
bv:
	dL = 2
	goto bw
bz:
	aN = e | 256
	goto i
bx:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	bq = fi + e*-95
	goto z
by:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	dM = -95
	bq = fj + (fk+e*dM)*dM
	goto z
bA:
	bx = dP
	goto l
m:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(f) <= 191 {
		goto bB
	}
	if uint32(f) < 240 {
		goto bC
	}
	dV = 4
bD:
	if uint32(f) < 224 {
		goto bE
	}
	dW = dV
bF:
	if br-o < dW {
		aO = f | 256
		goto j
	}
	if uint32(f) <= 223 {
		goto bG
	}
	if uint32(f) <= 239 {
		goto bH
	}
	if 244 < uint32(f) {
		goto bI
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	bv = -95
	bw = fv + (fw+(fx+f*bv)*bv)*bv
A:
	aO = bw & 255
j:
	fy = *(*int32)(unsafe.Add(a, uint32(ap+aO<<2)))
	dY = aq + fy
	dZ = dY + l1
	if uint32(dZ) <= uint32(br) {
		aq = dY
		o = dZ
		goto K
	}
	goto bA
L:
	bs = l0
	bt = aq
	dR = l1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dS = fq - fr
	if dS != 0 {
		dU = dS
		goto N
	}
	bu = 1
	dT = dR - bu
	if dT != 0 {
		bs = bs + bu
		bt = bt + bu
		dR = dT
		goto bJ
	}
	goto M
bB:
	aO = f | 256
	goto j
bC:
	dV = 3
	goto bD
bE:
	dW = 2
	goto bF
bI:
	aO = f | 256
	goto j
bG:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	bw = fs + f*-95
	goto A
bH:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	dX = -95
	bw = ft + (fu+f*dX)*dX
	goto A
an:
	d1 = 1
	d2 = l1 - d1
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aP = l2
	by = bP
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if fz != fA {
		goto bL
	}
	if d2 != 0 {
		goto bM
	}
bN:
	d6 = 0
bO:
	if d6 == 0 {
		d9 = 0 - by
		goto ap
	}
bL:
	d7 = 2
	d8 = by - d7
	if 1 < d0+2+d8 {
		aP = aP + d7
		by = d8
		goto bK
	}
	goto ao
bM:
	bz = l0 + d1
	bA = aP + 1
	d3 = d2
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	d4 = fB - fC
	if d4 != 0 {
		d6 = d4
		goto bO
	}
	bB = 1
	d5 = d3 - bB
	if d5 != 0 {
		bz = bz + bB
		bA = bA + bB
		d3 = d5
		goto bP
	}
	goto bN
aj:
	eb = 1
	ec = l1 - eb
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aQ = l2
	bC = bP
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if fD != fE {
		goto bR
	}
	if ec != 0 {
		goto bS
	}
bT:
	eg = 0
bU:
	if eg == 0 {
		ej = 0 - bC
		goto al
	}
bR:
	eh = 4
	ei = bC - eh
	if 3 < ea+4+ei {
		aQ = aQ + eh
		bC = ei
		goto bQ
	}
	goto ak
bS:
	bD = l0 + eb
	bE = aQ + 1
	ed = ec
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	ee = fF - fG
	if ee != 0 {
		eg = ee
		goto bU
	}
	bF = 1
	ef = ed - bF
	if ef != 0 {
		bD = bD + bF
		bE = bE + bF
		ed = ef
		goto bV
	}
	goto bT
ac:
	bI = l0
	bJ = l1
	em = el
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	*(*int32)(unsafe.Add(a, uint32(l+fH<<2))) = bJ
	bK = 1
	en = bI + bK
	eo = em - bK
	if eo != 0 {
		bI = en
		bJ = bJ - bK
		em = eo
		goto bW
	}
	bL = en
	goto ad
bX:
	k = et
	goto a
r:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	fR = *(*int32)(unsafe.Add(a, uint32(l+fQ<<2)))
	eB = ar + fR
	eC = eB + l1
	if uint32(eC) <= uint32(ev) {
		ar = eB
		ew = eC
		goto af
	}
	goto bX
ag:
	bM = l0
	bN = ar
	ex = l1
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	ey = fO - fP
	if ey != 0 {
		eA = ey
		goto ah
	}
	bO = 1
	ez = ex - bO
	if ez != 0 {
		bM = bM + bO
		bN = bN + bO
		ex = ez
		goto bY
	}
	goto s
	goto s
}
func Fn7083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	hT = Fn7090(m, u, n, cn, q, cn, bi, l)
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
	cq = Fn9751(m, 12)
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
	J = Fn9751(m, 12)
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
	ev = Fn9751(m, cr)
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
	iF = Fn7078(m, v, aw, i, bp, eX)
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
	iO = Fn7078(m, v, aw, N, O, cP)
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
	fl = Fn9751(m, bx)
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
	i8 = Fn7078(m, v, aw, bG, bH, fW)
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
	jz = Fn7078(m, bT, a1, ak, am, gi)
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
	jI = Fn7078(m, dL, a1, bV, -1, gz)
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
	Fn9752(m, jL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, T)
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
	Fn9752(m, jO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, dP)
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
func Fn7118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aH, fs, ft, fu, fv, fw, cx, fx, fy, d, cy, fz, fA, fB, fC, fD int32
	var fE, fF, aI, fG, fH, cz, cA, e, fI, cB, aJ, s, aK, t, cC, cD int32
	var cE, aL, cF, aM, cG, aN, u, aO, fJ, cH, aP, cI, cJ, cK, v, w int32
	var aQ, cL, cM, cN, cO, cP, cQ, aR, x, aS, y, cR, cS, cT, aT, aU int32
	var cU, aV, z, aW, fK, cV, aX, cW, cX, cY, A, B, aY, cZ, c0, c1 int32
	var c2, c3, c4, aZ, C, a0, D, c5, c6, c7, a1, a2, c8, a3, E, a4 int32
	var fL, c9, a5, da, db, dc, F, G, a6, dd, de, df, dg, dh, di, a7 int32
	var H, a8, I, dj, dk, dl, a9, ba, dm, bb, J, bc, fM, dn, bd, do int32
	var dp, dq, K, L, be, dr, ds, dt, du, dv, dw, bf, N, bg, O, dx int32
	var dy, dz, bh, bi, dA, bj, P, bk, fN, dB, bl, dC, dD, dE, Q, R int32
	var bm, dF, dG, dH, dI, dJ, dK, bn, S, bo, T, dL, dM, dN, bp, bq int32
	var dO, br, U, bs, fO, dP, bt, dQ, dR, dS, V, W, bu, dT, dU, dV int32
	var dW, dX, dY, bv, X, bw, Y, dZ, d0, d1, bx, by, d2, bz, Z, bA int32
	var fP, d3, bB, d4, d5, d6, aa, ab, bC, d7, d8, d9, ea, eb, fQ, fR int32
	var bD, ac, bE, ec, ad, ed, ee, ef, bF, eg, bG, eh, bH, fS, bI, ae int32
	var ei, ej, ek, el, bJ, af, ag, bK, em, en, eo, ep, eq, bL, ah, er int32
	var bM, ai, bN, aj, es, et, eu, bO, bP, ev, bQ, ak, bR, fT, ew, bS int32
	var ex, ey, ez, al, am, bT, eA, eB, eC, eD, eE, eF, bU, an, bV, ao int32
	var eG, eH, eI, bW, bX, eJ, bY, ap, bZ, fU, eK, b0, eL, eM, eN, aq int32
	var ar, b1, eO, eP, eQ, eR, eS, c, fV, eT, eU, eV, eW, as, b2, eX int32
	var b3, at, eY, eZ, b4, e0, b5, e1, b6, au, b7, fW, e2, e3, e4, b8 int32
	var e5, av, aw, b9, e6, e7, e8, e9, fa, fb, ca, h, fX, fc, ax, fY int32
	var fZ, f0, f1, f2, l, f3, f4, f5, f6, f7, n, i, fd, fe, cb, f8 int32
	var f9, ga, gb, gc, gd, ge, ay, gf, gg, ff, gh, gi, cc, f, gj, az int32
	var gk, fg, gl, gm, aA, gn, gp, aB, gq, gr, fh, gs, cd, gt, gu, gv int32
	var ce, cf, cg, gw, fi, gx, gy, gz, ch, ci, cj, ck, cl, gA, gB, gC int32
	var gD, gE, gF, o, gG, gH, gI, gJ, gK, gL, aC, gM, gN, gO, gP, gQ int32
	var p, gR, gS, gT, gU, gV, q, j, fj, fk, cm, gW, gX, gY, gZ, g0 int32
	var g1, g2, aD, g3, g4, fl, g5, g6, cn, g, g7, aE, g8, fm, g9, ha int32
	var aF, hb, hc, aG, hd, he, fn, hf, co, hg, hh, hi, cp, cq, cr, hj int32
	var fo, hk, hl, hm, cs, ct, cu, cv, cw, hn, ho, hp, hq, hr, hs, r int32
	var ht, hu, hv, fp, hw, k, hx, fq, hy, hz, hA, hB, hC, hD, fr, hE int32
	var hF, hG int32
	_, _ = gx, hk
	aH = 0
	fs = m.G1
	if fs == 2 {
		goto I
	}
	d = l0
	cy = aH
J:
	fz = m.G1
	if fz == 2 {
		goto K
	}
	aI = aH
L:
	fG = m.G1
	if fG == 0 {
		goto M
	}
	cA = aH
	e = cy
N:
	fI = m.G1
	if fI == 0 {
		goto O
	}
	ca = d
	h = e
P:
	fX = m.G1
	fc = 0
	if base.B2i32(fX == fc)|base.B2i32(aI == fc) != 0 {
		goto Q
	}
R:
	gK = m.G1
	if gK == 0 {
		goto S
	}
T:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(aI == 1) != 0 {
		goto U
	}
V:
	k = h
c:
	hx = m.G1
	if hx == 0 {
		goto W
	}
X:
	m.StepsLeft = a
	return
I:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(b, uint32(fu)))
	*(*int32)(unsafe.Add(b, uint32(ft))) = fv - 8
	fw = m.G2
	cx = *(*int32)(unsafe.Add(b, uint32(fw)))
	fx = *(*int32)(unsafe.Add(b, uint32(cx)))
	fy = *(*int32)(unsafe.Add(b, uint32(cx)+4))
	d = fx
	cy = fy
	goto J
l:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(b, uint32(hy)))
	*(*int32)(unsafe.Add(b, uint32(hz))) = fq
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(b, uint32(hB)))
	*(*int32)(unsafe.Add(b, uint32(hA))) = hC + 4
	hD = m.G2
	fr = *(*int32)(unsafe.Add(b, uint32(hD)))
	*(*int32)(unsafe.Add(b, uint32(fr))) = ca
	*(*int32)(unsafe.Add(b, uint32(fr)+4)) = h
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(b, uint32(hF)))
	*(*int32)(unsafe.Add(b, uint32(hE))) = hG + 8
	m.StepsLeft = a
	return
K:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(b, uint32(fB)))
	*(*int32)(unsafe.Add(b, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(b, uint32(fD)))
	fF = *(*int32)(unsafe.Add(b, uint32(fE)))
	aI = fF
	goto L
M:
	fH = m.G0
	cz = fH - 32
	m.G0 = cz
	cA = base.B2i32(4 < l1)
	e = cz
	goto N
O:
	if cA != 0 {
		goto f
	}
	if l1 == 0 {
		goto d
	}
	cB = 103
	aJ = 16806753
	s = d
	aK = l1
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(s))))
	if uint32(t-91) < 4294967270 {
		goto Z
	}
	cC = t | 32
aa:
	if base.I32_extend8_s(cB) == cC {
		goto ab
	}
	aP = t
	cI = aJ
	cJ = s
	cK = aK
ac:
	if base.B2i32(aP != 95)&base.B2i32(aP&255 != 45) != 0 {
		goto f
	}
	v = cI
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = v + 1
	aQ = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	if 4294967269 < uint32(aQ&-33-91) {
		v = w
		goto m
	}
	if 4294967285 < uint32(aQ-58) {
		v = w
		goto m
	}
	cL = aQ & 255
	if base.B2i32(cL != 95)&base.B2i32(cL != 45) != 0 {
		goto f
	}
	cM = 1
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if cN == 0 {
		c = cM
		goto a
	}
	cO = 1
	cP = cK - cO
	if cP != 0 {
		cB = cN
		aJ = w
		s = cJ + cO
		aK = cP
		goto Y
	}
	c = cM
a:
	fV = *(*int32)(unsafe.Add(b, uint32(l2)))
	eT = fV | c
	*(*int32)(unsafe.Add(b, uint32(l2))) = eT
	eU = l2 + 4
	eV = *(*int32)(unsafe.Add(b, uint32(eU)))
	eW = c&(eV^l3) ^ eV
	*(*int32)(unsafe.Add(b, uint32(eU))) = eW
	if 21 < l1 {
		k = e
		goto c
	}
	if l1 == 0 {
		k = e
		goto c
	}
	as = d
	b2 = l1
	eX = 102
	b3 = 18071616
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = int32(*(*int8)(unsafe.Add(b, uint32(as))))
	if uint32(at-91) < 4294967270 {
		goto ae
	}
	eY = at | 32
af:
	if base.I32_extend8_s(eX) == eY {
		goto ag
	}
	e3 = as
	e4 = b2
	b8 = at
	e5 = b3
ah:
	if base.B2i32(b8 != 95)&base.B2i32(b8&255 != 45) != 0 {
		k = e
		goto c
	}
	av = e5
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = av + 1
	b9 = int32(*(*int8)(unsafe.Add(b, uint32(av))))
	if 4294967269 < uint32(b9&-33-91) {
		av = aw
		goto n
	}
	if 4294967285 < uint32(b9-58) {
		av = aw
		goto n
	}
	e6 = b9 & 255
	if base.B2i32(e6 != 95)&base.B2i32(e6 != 45) != 0 {
		k = e
		goto c
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if e7 == 0 {
		goto o
	}
	e8 = 1
	e9 = e4 - e8
	if e9 != 0 {
		as = e3 + e8
		b2 = e9
		eX = e7
		b3 = aw
		goto ad
	}
o:
	fa = 256
	*(*int32)(unsafe.Add(b, uint32(l2+4))) = eW | fa
	*(*int32)(unsafe.Add(b, uint32(l2))) = eT | fa
	k = e
	goto c
b:
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = l1
	if l3 != 0 {
		goto ai
	}
	fb = 16879712
aj:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = fb
	ca = e + 16
	h = e
	goto P
d:
	fQ = 16794404
	if l1 == 0 {
		goto ak
	}
	fR = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	bD = fQ
	ac = d
	bE = l1
	ec = fR
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*int8)(unsafe.Add(b, uint32(ac))))
	if uint32(ad-91) < 4294967270 {
		goto am
	}
	ed = ad | 32
an:
	if base.I32_extend8_s(ec) == ed {
		goto ao
	}
	ej = bD
	ek = ac
	el = bE
	bJ = ad
ap:
	if bJ == 95 {
		goto p
	}
	if bJ&255 == 45 {
		goto p
	}
	ah = 0
g:
	if ah != 0 {
		goto aq
	}
	if 3 < l1 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	er = 106
	bM = 16794410
	ai = d
	bN = l1
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*int8)(unsafe.Add(b, uint32(ai))))
	if uint32(aj-91) < 4294967270 {
		goto as
	}
	es = aj | 32
at:
	if base.I32_extend8_s(er) == es {
		goto au
	}
	bS = aj
	ex = bM
	ey = ai
	ez = bN
av:
	if base.B2i32(bS != 95)&base.B2i32(bS&255 != 45) != 0 {
		goto q
	}
	al = ex
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = al + 1
	bT = int32(*(*int8)(unsafe.Add(b, uint32(al))))
	if 4294967269 < uint32(bT&-33-91) {
		al = am
		goto r
	}
	if 4294967285 < uint32(bT-58) {
		al = am
		goto r
	}
	eA = bT & 255
	if base.B2i32(eA != 95)&base.B2i32(eA != 45) != 0 {
		goto q
	}
	eB = 64
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if eC == 0 {
		c = eB
		goto a
	}
	eD = 1
	eE = ez - eD
	if eE != 0 {
		er = eC
		bM = am
		ai = ey + eD
		bN = eE
		goto ar
	}
	c = eB
	goto a
f:
	if 15 < l1 {
		goto e
	}
	if l1 == 0 {
		goto d
	}
	cQ = 101
	aR = 16794774
	x = d
	aS = l1
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	if uint32(y-91) < 4294967270 {
		goto ax
	}
	cR = y | 32
ay:
	if base.I32_extend8_s(cQ) == cR {
		goto az
	}
	aX = y
	cW = aR
	cX = x
	cY = aS
aA:
	if base.B2i32(aX != 95)&base.B2i32(aX&255 != 45) != 0 {
		goto s
	}
	A = cW
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A + 1
	aY = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	if 4294967269 < uint32(aY&-33-91) {
		A = B
		goto t
	}
	if 4294967285 < uint32(aY-58) {
		A = B
		goto t
	}
	cZ = aY & 255
	if base.B2i32(cZ != 95)&base.B2i32(cZ != 45) != 0 {
		goto s
	}
	c0 = 2
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if c1 == 0 {
		c = c0
		goto a
	}
	c2 = 1
	c3 = cY - c2
	if c3 != 0 {
		cQ = c1
		aR = B
		x = cX + c2
		aS = c3
		goto aw
	}
	c = c0
	goto a
Z:
	cC = t
	goto aa
ab:
	cD = aJ
	cE = s
	aL = aK
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cF = 1
	if aL == cF {
		c = cF
		goto a
	}
	aM = 1
	cG = aL - aM
	aN = cE + aM
	u = int32(*(*int8)(unsafe.Add(b, uint32(aN))))
	aO = cD + aM
	fJ = int32(*(*int8)(unsafe.Add(b, uint32(aO))))
	if uint32(u-91) < 4294967270 {
		goto aC
	}
	cH = u | 32
aD:
	if fJ == cH {
		cD = aO
		cE = aN
		aL = cG
		goto aB
	}
	aP = u
	cI = aO
	cJ = aN
	cK = cG
	goto ac
aC:
	cH = u
	goto aD
u:
	dK = 102
	bn = 18071616
	S = d
	bo = l1
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*int8)(unsafe.Add(b, uint32(S))))
	if uint32(T-91) < 4294967270 {
		goto aF
	}
	dL = T | 32
aG:
	if base.I32_extend8_s(dK) == dL {
		goto aH
	}
	bt = T
	dQ = bn
	dR = S
	dS = bo
aI:
	if base.B2i32(bt != 95)&base.B2i32(bt&255 != 45) != 0 {
		goto v
	}
	V = dQ
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = V + 1
	bu = int32(*(*int8)(unsafe.Add(b, uint32(V))))
	if 4294967269 < uint32(bu&-33-91) {
		V = W
		goto w
	}
	if 4294967285 < uint32(bu-58) {
		V = W
		goto w
	}
	dT = bu & 255
	if base.B2i32(dT != 95)&base.B2i32(dT != 45) != 0 {
		goto v
	}
	dU = 32
	dV = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if dV == 0 {
		c = dU
		goto a
	}
	dW = 1
	dX = dS - dW
	if dX != 0 {
		dK = dV
		bn = W
		S = dR + dW
		bo = dX
		goto aE
	}
	c = dU
	goto a
e:
	if 21 < l1 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	goto u
aJ:
	if 12 < l1 {
		goto h
	}
	c4 = 100
	aZ = 16846103
	C = d
	a0 = l1
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*int8)(unsafe.Add(b, uint32(C))))
	if uint32(D-91) < 4294967270 {
		goto aL
	}
	c5 = D | 32
aM:
	if base.I32_extend8_s(c4) == c5 {
		goto aN
	}
	a5 = D
	da = aZ
	db = C
	dc = a0
aO:
	if base.B2i32(a5 != 95)&base.B2i32(a5&255 != 45) != 0 {
		goto h
	}
	F = da
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = F + 1
	a6 = int32(*(*int8)(unsafe.Add(b, uint32(F))))
	if 4294967269 < uint32(a6&-33-91) {
		F = G
		goto x
	}
	if 4294967285 < uint32(a6-58) {
		F = G
		goto x
	}
	dd = a6 & 255
	if base.B2i32(dd != 95)&base.B2i32(dd != 45) != 0 {
		goto h
	}
	de = 4
	df = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if df == 0 {
		c = de
		goto a
	}
	dg = 1
	dh = dc - dg
	if dh != 0 {
		c4 = df
		aZ = G
		C = db + dg
		a0 = dh
		goto aK
	}
	c = de
	goto a
ax:
	cR = y
	goto ay
az:
	cS = aR
	cT = x
	aT = aS
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aT == 1 {
		goto aQ
	}
	aU = 1
	cU = aT - aU
	aV = cT + aU
	z = int32(*(*int8)(unsafe.Add(b, uint32(aV))))
	aW = cS + aU
	fK = int32(*(*int8)(unsafe.Add(b, uint32(aW))))
	if uint32(z-91) < 4294967270 {
		goto aR
	}
	cV = z | 32
aS:
	if fK == cV {
		cS = aW
		cT = aV
		aT = cU
		goto aP
	}
	aX = z
	cW = aW
	cX = aV
	cY = cU
	goto aA
aQ:
	c = 2
	goto a
aR:
	cV = z
	goto aS
s:
	goto aJ
h:
	if l1 == 15 {
		goto u
	}
	di = 115
	a7 = 16787275
	H = d
	a8 = l1
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	if uint32(I-91) < 4294967270 {
		goto aU
	}
	dj = I | 32
aV:
	if base.I32_extend8_s(di) == dj {
		goto aW
	}
	bd = I
	do = a7
	dp = H
	dq = a8
aX:
	if base.B2i32(bd != 95)&base.B2i32(bd&255 != 45) != 0 {
		goto y
	}
	K = do
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = K + 1
	be = int32(*(*int8)(unsafe.Add(b, uint32(K))))
	if 4294967269 < uint32(be&-33-91) {
		K = L
		goto z
	}
	if 4294967285 < uint32(be-58) {
		K = L
		goto z
	}
	dr = be & 255
	if base.B2i32(dr != 95)&base.B2i32(dr != 45) != 0 {
		goto y
	}
	ds = 8
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if dt == 0 {
		c = ds
		goto a
	}
	du = 1
	dv = dq - du
	if dv != 0 {
		di = dt
		a7 = L
		H = dp + du
		a8 = dv
		goto aT
	}
	c = ds
	goto a
aL:
	c5 = D
	goto aM
aN:
	c6 = aZ
	c7 = C
	a1 = a0
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a1 == 1 {
		goto aZ
	}
	a2 = 1
	c8 = a1 - a2
	a3 = c7 + a2
	E = int32(*(*int8)(unsafe.Add(b, uint32(a3))))
	a4 = c6 + a2
	fL = int32(*(*int8)(unsafe.Add(b, uint32(a4))))
	if uint32(E-91) < 4294967270 {
		goto a0
	}
	c9 = E | 32
a1:
	if fL == c9 {
		c6 = a4
		c7 = a3
		a1 = c8
		goto aY
	}
	a5 = E
	da = a4
	db = a3
	dc = c8
	goto aO
aZ:
	c = 4
	goto a
a0:
	c9 = E
	goto a1
a2:
	if 7 < l1 {
		goto e
	}
	dw = 114
	bf = 16788156
	N = d
	bg = l1
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*int8)(unsafe.Add(b, uint32(N))))
	if uint32(O-91) < 4294967270 {
		goto a4
	}
	dx = O | 32
a5:
	if base.I32_extend8_s(dw) == dx {
		goto a6
	}
	bl = O
	dC = bf
	dD = N
	dE = bg
a7:
	if base.B2i32(bl != 95)&base.B2i32(bl&255 != 45) != 0 {
		goto e
	}
	Q = dC
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = Q + 1
	bm = int32(*(*int8)(unsafe.Add(b, uint32(Q))))
	if 4294967269 < uint32(bm&-33-91) {
		Q = R
		goto A
	}
	if 4294967285 < uint32(bm-58) {
		Q = R
		goto A
	}
	dF = bm & 255
	if base.B2i32(dF != 95)&base.B2i32(dF != 45) != 0 {
		goto e
	}
	dG = 16
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if dH == 0 {
		c = dG
		goto a
	}
	dI = 1
	dJ = dE - dI
	if dJ != 0 {
		dw = dH
		bf = R
		N = dD + dI
		bg = dJ
		goto a3
	}
	c = dG
	goto a
aU:
	dj = I
	goto aV
aW:
	dk = a7
	dl = H
	a9 = a8
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a9 == 1 {
		goto a9
	}
	ba = 1
	dm = a9 - ba
	bb = dl + ba
	J = int32(*(*int8)(unsafe.Add(b, uint32(bb))))
	bc = dk + ba
	fM = int32(*(*int8)(unsafe.Add(b, uint32(bc))))
	if uint32(J-91) < 4294967270 {
		goto ba
	}
	dn = J | 32
bb:
	if fM == dn {
		dk = bc
		dl = bb
		a9 = dm
		goto a8
	}
	bd = J
	do = bc
	dp = bb
	dq = dm
	goto aX
a9:
	c = 8
	goto a
ba:
	dn = J
	goto bb
y:
	goto a2
a4:
	dx = O
	goto a5
a6:
	dy = bf
	dz = N
	bh = bg
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bh == 1 {
		goto bd
	}
	bi = 1
	dA = bh - bi
	bj = dz + bi
	P = int32(*(*int8)(unsafe.Add(b, uint32(bj))))
	bk = dy + bi
	fN = int32(*(*int8)(unsafe.Add(b, uint32(bk))))
	if uint32(P-91) < 4294967270 {
		goto be
	}
	dB = P | 32
bf:
	if fN == dB {
		dy = bk
		dz = bj
		bh = dA
		goto bc
	}
	bl = P
	dC = bk
	dD = bj
	dE = dA
	goto a7
bd:
	c = 16
	goto a
be:
	dB = P
	goto bf
bg:
	if 4 < l1 {
		goto b
	}
	dY = 121
	bv = 16794409
	X = d
	bw = l1
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*int8)(unsafe.Add(b, uint32(X))))
	if uint32(Y-91) < 4294967270 {
		goto bi
	}
	dZ = Y | 32
bj:
	if base.I32_extend8_s(dY) == dZ {
		goto bk
	}
	bB = Y
	d4 = bv
	d5 = X
	d6 = bw
bl:
	if base.B2i32(bB != 95)&base.B2i32(bB&255 != 45) != 0 {
		goto d
	}
	aa = d4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = aa + 1
	bC = int32(*(*int8)(unsafe.Add(b, uint32(aa))))
	if 4294967269 < uint32(bC&-33-91) {
		aa = ab
		goto B
	}
	if 4294967285 < uint32(bC-58) {
		aa = ab
		goto B
	}
	d7 = bC & 255
	if base.B2i32(d7 != 95)&base.B2i32(d7 != 45) != 0 {
		goto d
	}
	d8 = 64
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if d9 == 0 {
		c = d8
		goto a
	}
	ea = 1
	eb = d6 - ea
	if eb != 0 {
		dY = d9
		bv = ab
		X = d5 + ea
		bw = eb
		goto bh
	}
	c = d8
	goto a
aF:
	dL = T
	goto aG
aH:
	dM = bn
	dN = S
	bp = bo
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bp == 1 {
		goto bn
	}
	bq = 1
	dO = bp - bq
	br = dN + bq
	U = int32(*(*int8)(unsafe.Add(b, uint32(br))))
	bs = dM + bq
	fO = int32(*(*int8)(unsafe.Add(b, uint32(bs))))
	if uint32(U-91) < 4294967270 {
		goto bo
	}
	dP = U | 32
bp:
	if fO == dP {
		dM = bs
		dN = br
		bp = dO
		goto bm
	}
	bt = U
	dQ = bs
	dR = br
	dS = dO
	goto aI
bn:
	c = 32
	goto a
bo:
	dP = U
	goto bp
v:
	goto bg
bi:
	dZ = Y
	goto bj
bk:
	d0 = bv
	d1 = X
	bx = bw
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bx == 1 {
		goto br
	}
	by = 1
	d2 = bx - by
	bz = d1 + by
	Z = int32(*(*int8)(unsafe.Add(b, uint32(bz))))
	bA = d0 + by
	fP = int32(*(*int8)(unsafe.Add(b, uint32(bA))))
	if uint32(Z-91) < 4294967270 {
		goto bs
	}
	d3 = Z | 32
bt:
	if fP == d3 {
		d0 = bA
		d1 = bz
		bx = d2
		goto bq
	}
	bB = Z
	d4 = bA
	d5 = bz
	d6 = d2
	goto bl
br:
	c = 64
	goto a
bs:
	d3 = Z
	goto bt
ak:
	ah = 0
	goto g
bu:
	ah = bL
	goto g
i:
	goto bu
am:
	ed = ad
	goto an
ao:
	ee = bD
	ef = ac
	bF = bE
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eg = 1
	if bF == eg {
		bL = eg
		goto i
	}
	bG = 1
	eh = bF - bG
	bH = ee + bG
	fS = int32(*(*int8)(unsafe.Add(b, uint32(bH))))
	bI = ef + bG
	ae = int32(*(*int8)(unsafe.Add(b, uint32(bI))))
	if uint32(ae-91) < 4294967270 {
		goto bw
	}
	ei = ae | 32
bx:
	if fS == ei {
		ee = bH
		ef = bI
		bF = eh
		goto bv
	}
	ej = bH
	ek = bI
	el = eh
	bJ = ae
	goto ap
bw:
	ei = ae
	goto bx
p:
	af = ej
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = af + 1
	bK = int32(*(*int8)(unsafe.Add(b, uint32(af))))
	if 4294967269 < uint32(bK&-33-91) {
		af = ag
		goto C
	}
	if 4294967285 < uint32(bK-58) {
		af = ag
		goto C
	}
	em = bK & 255
	if em == 95 {
		goto by
	}
	if em != 45 {
		ah = 0
		goto g
	}
by:
	en = 1
	eo = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if eo == 0 {
		bL = en
		goto i
	}
	ep = 1
	eq = el - ep
	if eq != 0 {
		bD = ag
		ac = ek + ep
		bE = eq
		ec = eo
		goto al
	}
	bL = en
	goto i
aq:
	c = 128
	goto a
bz:
	eF = 97
	bU = 16848781
	an = d
	bV = l1
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = int32(*(*int8)(unsafe.Add(b, uint32(an))))
	if uint32(ao-91) < 4294967270 {
		goto bB
	}
	eG = ao | 32
bC:
	if base.I32_extend8_s(eF) == eG {
		goto bD
	}
	b0 = ao
	eL = bU
	eM = an
	eN = bV
bE:
	if base.B2i32(b0 != 95)&base.B2i32(b0&255 != 45) != 0 {
		goto b
	}
	aq = eL
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = aq + 1
	b1 = int32(*(*int8)(unsafe.Add(b, uint32(aq))))
	if 4294967269 < uint32(b1&-33-91) {
		aq = ar
		goto D
	}
	if 4294967285 < uint32(b1-58) {
		aq = ar
		goto D
	}
	eO = b1 & 255
	if base.B2i32(eO != 95)&base.B2i32(eO != 45) != 0 {
		goto b
	}
	eP = -129
	eQ = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if eQ == 0 {
		c = eP
		goto a
	}
	eR = 1
	eS = eN - eR
	if eS != 0 {
		eF = eQ
		bU = ar
		an = eM + eR
		bV = eS
		goto bA
	}
	c = eP
	goto a
as:
	es = aj
	goto at
au:
	et = bM
	eu = ai
	bO = bN
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bO == 1 {
		goto bG
	}
	bP = 1
	ev = bO - bP
	bQ = eu + bP
	ak = int32(*(*int8)(unsafe.Add(b, uint32(bQ))))
	bR = et + bP
	fT = int32(*(*int8)(unsafe.Add(b, uint32(bR))))
	if uint32(ak-91) < 4294967270 {
		goto bH
	}
	ew = ak | 32
bI:
	if fT == ew {
		et = bR
		eu = bQ
		bO = ev
		goto bF
	}
	bS = ak
	ex = bR
	ey = bQ
	ez = ev
	goto av
bG:
	c = 64
	goto a
bH:
	ew = ak
	goto bI
q:
	goto bz
bB:
	eG = ao
	goto bC
bD:
	eH = bU
	eI = an
	bW = bV
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bW == 1 {
		goto bK
	}
	bX = 1
	eJ = bW - bX
	bY = eI + bX
	ap = int32(*(*int8)(unsafe.Add(b, uint32(bY))))
	bZ = eH + bX
	fU = int32(*(*int8)(unsafe.Add(b, uint32(bZ))))
	if uint32(ap-91) < 4294967270 {
		goto bL
	}
	eK = ap | 32
bM:
	if fU == eK {
		eH = bZ
		eI = bY
		bW = eJ
		goto bJ
	}
	b0 = ap
	eL = bZ
	eM = bY
	eN = eJ
	goto bE
bK:
	c = -129
	goto a
bL:
	eK = ap
	goto bM
ae:
	eY = at
	goto af
ag:
	eZ = as
	b4 = b2
	e0 = b3
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b4 == 1 {
		goto o
	}
	b5 = 1
	e1 = b4 - b5
	b6 = eZ + b5
	au = int32(*(*int8)(unsafe.Add(b, uint32(b6))))
	b7 = e0 + b5
	fW = int32(*(*int8)(unsafe.Add(b, uint32(b7))))
	if uint32(au-91) < 4294967270 {
		goto bO
	}
	e2 = au | 32
bP:
	if fW == e2 {
		eZ = b6
		b4 = e1
		e0 = b7
		goto bN
	}
	e3 = b6
	e4 = e1
	b8 = au
	e5 = b7
	goto ah
bO:
	e2 = au
	goto bP
ai:
	fb = 16879864
	goto aj
Q:
	ax = 0
	fY = m.G1
	if fY == 2 {
		goto bQ
	}
	n = 16973959
	i = ca
	fd = ax
	fe = ax
	cb = ax
bR:
	f8 = m.G1
	if f8 == 2 {
		goto bS
	}
	ay = ax
bT:
	gf = m.G1
	if gf == 0 {
		goto bU
	}
	cc = fd
	f = fe
bV:
	gj = m.G1
	if gj == 0 {
		goto bW
	}
	az = cc
bX:
	gk = m.G1
	fg = 0
	if base.B2i32(gk == fg)|base.B2i32(ay == fg) != 0 {
		goto bY
	}
	aA = az
bZ:
	gn = m.G1
	if gn == 0 {
		goto b0
	}
	aB = cb
b1:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(ay == 1) != 0 {
		goto b2
	}
	cd = i
b3:
	gt = m.G1
	if gt == 0 {
		goto b4
	}
	ce = n
	cf = cd
	cg = aA
b5:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(ay == 2) != 0 {
		goto b6
	}
E:
	gz = m.G1
	if gz == 0 {
		goto b7
	}
F:
	gJ = m.G1
	if gJ == 1 {
		fq = 0
		goto l
	}
	goto R
bQ:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(b, uint32(f0)))
	*(*int32)(unsafe.Add(b, uint32(fZ))) = f1 - 20
	f2 = m.G2
	l = *(*int32)(unsafe.Add(b, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(b, uint32(l)))
	f4 = *(*int32)(unsafe.Add(b, uint32(l)+8))
	f5 = *(*int32)(unsafe.Add(b, uint32(l)+12))
	f6 = *(*int32)(unsafe.Add(b, uint32(l)+16))
	f7 = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = f3
	i = f7
	fd = f4
	fe = f5
	cb = f6
	goto bR
j:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(b, uint32(gA)))
	*(*int32)(unsafe.Add(b, uint32(gB))) = cl
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(b, uint32(gD)))
	*(*int32)(unsafe.Add(b, uint32(gC))) = gE + 4
	gF = m.G2
	o = *(*int32)(unsafe.Add(b, uint32(gF)))
	*(*int32)(unsafe.Add(b, uint32(o))) = ch
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = ci
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = cj
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = ck
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(b, uint32(gH)))
	*(*int32)(unsafe.Add(b, uint32(gG))) = gI + 20
	goto F
bS:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(b, uint32(ga)))
	*(*int32)(unsafe.Add(b, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(b, uint32(gc)))
	ge = *(*int32)(unsafe.Add(b, uint32(gd)))
	ay = ge
	goto bT
bU:
	gg = m.G0
	ff = gg - 16
	m.G0 = ff
	m.StepsLeft = a - 1
	gh = Fn8619(m)
	b = m.M
	a = m.StepsLeft
	gi = *(*int32)(unsafe.Add(b, uint32(gh)))
	cc = base.B2i32(gi == 2)
	f = ff
	goto bV
bW:
	if cc != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = i
	az = f + 8
	goto bX
bY:
	m.StepsLeft = a - 1
	gl = Fn8720(m, az)
	b = m.M
	a = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		ch = n
		ci = i
		cj = az
		ck = cb
		cl = 0
		goto j
	}
	aA = gl
	goto bZ
b0:
	gp = *(*int32)(unsafe.Add(b, uint32(f)+8))
	aB = gp
	goto b1
b2:
	m.StepsLeft = a - 1
	gr = Fn3894(m, 0, aA, aB, n, i)
	b = m.M
	a = m.StepsLeft
	fh = 1
	gs = m.G1
	if gs == fh {
		ch = n
		ci = i
		cj = aA
		ck = aB
		cl = fh
		goto j
	}
	cd = gr
	goto b3
b4:
	gu = *(*int32)(unsafe.Add(b, _consts[67]))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = cd
	gv = *(*int32)(unsafe.Add(b, _consts[68]))
	ce = gu
	cf = gv
	cg = f + 12
	goto b5
b6:
	fi = 1
	m.StepsLeft = a - 1
	gx = Fn8603(m, ce, cf, fi, cg)
	b = m.M
	a = m.StepsLeft
	gy = m.G1
	if gy == fi {
		ch = ce
		ci = cf
		cj = cg
		ck = aB
		cl = 2
		goto j
	}
	goto E
b7:
	m.G0 = f + 16
	goto F
S:
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = 18071648
	*(*int32)(unsafe.Add(b, uint32(h))) = 95
	goto T
U:
	aC = 0
	gM = m.G1
	if gM == 2 {
		goto b8
	}
	q = 16953991
	j = h
	fj = aC
	fk = aC
	cm = aC
b9:
	gW = m.G1
	if gW == 2 {
		goto ca
	}
	aD = aC
cb:
	g3 = m.G1
	if g3 == 0 {
		goto cc
	}
	cn = fj
	g = fk
cd:
	g7 = m.G1
	if g7 == 0 {
		goto ce
	}
	aE = cn
cf:
	g8 = m.G1
	fm = 0
	if base.B2i32(g8 == fm)|base.B2i32(aD == fm) != 0 {
		goto cg
	}
	aF = aE
ch:
	hb = m.G1
	if hb == 0 {
		goto ci
	}
	aG = cm
cj:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(aD == 1) != 0 {
		goto ck
	}
	co = j
cl:
	hg = m.G1
	if hg == 0 {
		goto cm
	}
	cp = q
	cq = co
	cr = aF
cn:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(aD == 2) != 0 {
		goto co
	}
G:
	hm = m.G1
	if hm == 0 {
		goto cp
	}
H:
	fp = 1
	hw = m.G1
	if hw == fp {
		fq = fp
		goto l
	}
	goto V
b8:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(b, uint32(gO)))
	*(*int32)(unsafe.Add(b, uint32(gN))) = gP - 20
	gQ = m.G2
	p = *(*int32)(unsafe.Add(b, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(b, uint32(p)))
	gS = *(*int32)(unsafe.Add(b, uint32(p)+8))
	gT = *(*int32)(unsafe.Add(b, uint32(p)+12))
	gU = *(*int32)(unsafe.Add(b, uint32(p)+16))
	gV = *(*int32)(unsafe.Add(b, uint32(p)+4))
	q = gR
	j = gV
	fj = gS
	fk = gT
	cm = gU
	goto b9
k:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(b, uint32(hn)))
	*(*int32)(unsafe.Add(b, uint32(ho))) = cw
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(b, uint32(hq)))
	*(*int32)(unsafe.Add(b, uint32(hp))) = hr + 4
	hs = m.G2
	r = *(*int32)(unsafe.Add(b, uint32(hs)))
	*(*int32)(unsafe.Add(b, uint32(r))) = cs
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = ct
	*(*int32)(unsafe.Add(b, uint32(r)+8)) = cu
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(r)+16)) = cv
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(b, uint32(hu)))
	*(*int32)(unsafe.Add(b, uint32(ht))) = hv + 20
	goto H
ca:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(b, uint32(gY)))
	*(*int32)(unsafe.Add(b, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(b, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(b, uint32(g1)))
	aD = g2
	goto cb
cc:
	g4 = m.G0
	fl = g4 - 16
	m.G0 = fl
	m.StepsLeft = a - 1
	g5 = Fn8619(m)
	b = m.M
	a = m.StepsLeft
	g6 = *(*int32)(unsafe.Add(b, uint32(g5)))
	cn = base.B2i32(g6 == 2)
	g = fl
	goto cd
ce:
	if cn != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = j
	aE = g + 8
	goto cf
cg:
	m.StepsLeft = a - 1
	g9 = Fn8720(m, aE)
	b = m.M
	a = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		cs = q
		ct = j
		cu = aE
		cv = cm
		cw = 0
		goto k
	}
	aF = g9
	goto ch
ci:
	hc = *(*int32)(unsafe.Add(b, uint32(g)+8))
	aG = hc
	goto cj
ck:
	m.StepsLeft = a - 1
	he = Fn3894(m, 0, aF, aG, q, j)
	b = m.M
	a = m.StepsLeft
	fn = 1
	hf = m.G1
	if hf == fn {
		cs = q
		ct = j
		cu = aF
		cv = aG
		cw = fn
		goto k
	}
	co = he
	goto cl
cm:
	hh = *(*int32)(unsafe.Add(b, _consts[67]))
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = co
	hi = *(*int32)(unsafe.Add(b, _consts[68]))
	cp = hh
	cq = hi
	cr = g + 12
	goto cn
co:
	fo = 1
	m.StepsLeft = a - 1
	hk = Fn8603(m, cp, cq, fo, cr)
	b = m.M
	a = m.StepsLeft
	hl = m.G1
	if hl == fo {
		cs = cp
		ct = cq
		cu = cr
		cv = aG
		cw = 2
		goto k
	}
	goto G
cp:
	m.G0 = g + 16
	goto H
W:
	m.G0 = k + 32
	goto X
}
func Fn7825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af-32)>>3)&536870908)+uint32(_consts[69])))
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
	fI = Fn3502(m, aG, K, aX)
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
	gI = Fn3503(m, x, z, h)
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
	g3 = *(*int32)(unsafe.Add(a, _consts[70]))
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
	g7 = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, h, 18075648, 18075663)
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
	*(*int32)(unsafe.Add(a, _consts[70])) = ck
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
	hJ = Fn7825(m, r, aS, w, E)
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
	hQ = Fn3502(m, ad, f, aT)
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
func Fn8499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, ig, ih, ii, ij, ik, J, il, im, in, io, ip, iq, ir, is, it int32
	var j, a6, c, a7, e, aF, fL, fM, av, iu, iv, iw, ix, iy, iz, iA int32
	var g, iB, iC, fN, T, d, iD, iE, dZ, iF, d0, cs, iG, fO, iH, fP int32
	var iI, d1, iJ, fQ, aw, a8, iK, fR, iL, iM, ct, iN, fS, iO, iP, P int32
	var ax, fT, d2, fU, iQ, a9, fV, iR, d3, fW, i, cu, d4, iS, fX, cv int32
	var d5, fY, fZ, iT, f0, z, cw, cx, U, iU, f1, ba, f2, aG, cy, iV int32
	var cz, f, iW, f3, iX, iY, cA, iZ, i0, i1, bb, i2, A, i3, cB, i4 int32
	var f4, i5, i6, i7, i8, i9, cC, ja, jb, jc, jd, d6, V, cD, f5, je int32
	var jf, jg, jh, ji, jj, jk, aH, jl, jm, f6, jn, d7, W, jo, jp, jq int32
	var bc, jr, f7, js, f8, jt, ju, cE, jv, jw, d8, jx, jy, d9, jz, jA int32
	var jB, cF, jC, jD, jE, ea, jF, eb, jG, f9, jH, jI, bd, be, bf, jJ int32
	var jK, jL, jM, jN, jO, cG, jP, jQ, jR, ga, jS, jT, jU, cH, jV, jW int32
	var jX, jY, jZ, j0, cI, j1, j2, j3, j4, cJ, ec, cK, cL, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, gb, gc, kd, ke, kf, kg, kh, ed, ki, kj, kk int32
	var cM, cN, gd, kl, Q, km, kn, ko, kp, kq, kr, ks, bg, kt, ge, ku int32
	var kv, bh, kw, ee, kx, ky, ef, kz, eg, cO, kA, kB, gf, kC, ay, kD int32
	var kE, cP, kF, kG, kH, az, kI, kJ, cQ, kK, cR, kL, eh, bi, kM, kN int32
	var kO, gg, kP, kQ, gh, cS, kR, gi, aI, kS, cT, cU, cV, cW, kT, kU int32
	var kV, kW, kX, kY, ei, kZ, k0, k1, gj, k2, cX, k3, gk, k4, k5, k6 int32
	var k7, k8, k9, la, lb, cY, lc, ld, le, ej, lf, bj, lg, gl, lh, li int32
	var lj, gm, lk, cZ, ll, lm, ln, c0, lo, lp, c1, gn, gp, gq, aJ, aK int32
	var lq, lr, gr, ls, ek, el, gs, gt, gu, lt, gv, gw, gx, bk, aL, lu int32
	var c2, lv, gy, lw, lx, ly, lz, lA, c3, lB, lC, lD, lE, em, X, c4 int32
	var gz, lF, lG, lH, lI, lJ, lK, lL, aM, lM, lN, gA, lO, en, Y, lP int32
	var lQ, lR, bl, lS, gB, lT, gC, lU, lV, c5, lW, lX, eo, lY, lZ, ep int32
	var l5, l6, l7, c6, l8, l9, ma, eq, mb, er, mc, gD, md, me, bm, bn int32
	var bo, mf, mg, mh, mi, mj, mk, c7, ml, mm, mn, mo, mp, mq, es, gE int32
	var aN, aO, aP, mr, ms, gF, mt, et, eu, gG, gH, gI, mu, gJ, gK, Z int32
	var bp, bq, aA, mv, ev, ew, ex, ey, mw, gL, ez, c8, eA, mx, c9, my int32
	var gM, mz, mA, mB, mC, mD, da, mE, mF, mG, mH, eB, aa, db, gN, mI int32
	var mJ, mK, mL, mM, mN, mO, aQ, mP, mQ, gO, mR, eC, ab, mS, mT, mU int32
	var br, mV, gP, mW, gQ, mX, mY, dc, mZ, m0, eD, m1, m2, eE, m3, m4 int32
	var m5, dd, m6, m7, m8, eF, m9, eG, na, gR, nb, nc, bs, bt, bu, nd int32
	var ne, nf, ng, nh, ni, de, nj, nk, nl, nm, bv, D, bw, E, nn, df int32
	var w, no, gS, gT, dg, gU, bx, gV, gW, gX, eH, gY, gZ, g0, g1, g2 int32
	var dh, di, ac, ad, ae, np, nq, G, nr, eI, dj, g3, g4, g5, g6, g7 int32
	var H, I, x, F, B, C, ns, nt, aB, af, nu, g8, nv, nw, nx, ny int32
	var nz, nA, g9, nB, nC, dk, eJ, nD, nE, nF, nG, nH, nI, nJ, nK, ha int32
	var eK, nL, nM, hb, nN, nO, nP, nQ, nR, nS, nT, hc, nU, nV, nW, hd int32
	var nX, eL, nY, eM, nZ, n0, n1, n2, n3, n4, he, n5, n6, dl, eN, n7 int32
	var n8, n9, oa, ob, oc, od, oe, hf, eO, hg, of, og, hh, oh, oi, oj int32
	var ok, ol, om, on, hi, oo, op, oq, hj, or, eP, os, eQ, y, K, ag int32
	var L, N, ot, ou, hk, hl, ov, aC, ow, hm, ox, oy, oz, oA, oB, oC int32
	var hn, oD, oE, dm, eR, oF, oG, oH, oI, oJ, oK, oL, oM, ho, eS, oN int32
	var oO, hp, oP, oQ, oR, oS, oT, oU, oV, hq, oW, oX, oY, hr, oZ, eT int32
	var o0, eU, o1, o2, o3, o4, o5, o6, hs, o7, o8, dn, eV, o9, pa, pb int32
	var pc, pd, pe, pf, pg, ht, do, ph, pi, hu, pj, pk, pl, pm, pn, po int32
	var pp, hv, pq, pr, ps, hw, pt, eW, pu, eX, eY, eZ, e0, e1, e2, pv int32
	var pw, px, hx, dp, dq, dr, ds, dt, py, pz, e3, hy, hz, pA, pB, hA int32
	var hB, hC, du, dv, dw, dx, dy, pC, pD, e4, hD, hE, pE, pF, hF, hG int32
	var dz, aR, by, bz, bA, bB, bC, aD, bD, bE, pG, pH, dA, pI, pJ, pK int32
	var e5, e6, bF, bG, bH, bI, aS, ah, bJ, bK, pL, pM, dB, bL, pN, pO int32
	var pP, dC, pQ, hH, hI, bM, bN, bO, bP, bQ, dD, bR, aT, bS, bT, pR int32
	var pS, hJ, e7, dE, e8, e9, fa, dF, dG, fb, fc, pT, pU, dH, pV, fd int32
	var pW, pX, pY, pZ, p0, bU, p1, p2, p3, p4, p5, dI, fe, ff, hK, hL int32
	var p6, p7, p8, p9, qa, qb, qc, fg, qd, qe, hM, qf, bV, fh, qg, hN int32
	var qh, qi, fi, qj, qk, ql, hO, qm, qn, hP, hQ, qo, qp, qq, qr, qs int32
	var qt, bW, qu, qv, qw, qx, qy, fj, bX, bY, bZ, b0, aU, aV, aE, b1 int32
	var b2, qz, dJ, qA, qB, qC, dK, qD, hR, hS, dL, b3, aW, b4, b5, b6 int32
	var aX, aY, b7, b8, qE, dM, qF, hT, qG, qH, qI, qJ, qK, dN, qL, qM int32
	var qN, qO, fk, ai, dO, hU, qP, qQ, qR, qS, qT, qU, qV, aZ, qW, qX int32
	var hV, qY, fl, aj, qZ, q0, q1, b9, q2, hW, q3, hX, q4, q5, dP, q6 int32
	var q7, fm, q8, q9, fn, ra, rb, rc, dQ, rd, re, rf, fo, rg, fp, rh int32
	var hY, ri, rj, ca, cb, cc, rk, rl, rm, rn, ro, rp, dR, rq, rr, rs int32
	var rt, ak, al, am, an, ao, R, ap, S, aq, ar, ru, hZ, fq, cd, fr int32
	var fs, ft, ce, cf, fu, fv, rv, dS, rw, h0, rx, ry, rz, rA, rB, dT int32
	var rC, rD, rE, rF, fw, as, dU, h1, rG, rH, rI, rJ, rK, rL, rM, a0 int32
	var rN, rO, h2, rP, fx, at, rQ, rR, rS, cg, rT, h3, rU, h4, rV, rW int32
	var dV, rX, rY, fy, rZ, r0, fz, r1, r2, r3, dW, r4, r5, r6, fA, r7 int32
	var fB, r8, h5, r9, sa, ch, ci, cj, sb, sc, sd, se, sf, sg, dX, sh int32
	var si, sj, sk, sl, sm, fC, sn, fD, so, sp, sq, sr, ss, ck, st, su int32
	var sv, sw, sx, dY, fE, fF, h6, h7, sy, sz, sA, sB, sC, sD, sE, fG int32
	var sF, sG, h8, sH, cl, fH, sI, h9, sJ, sK, fI, sL, sM, sN, ia, sO int32
	var sP, ib, ic, sQ, sR, sS, sT, sU, sV, cm, sW, sX, sY, sZ, s0, k int32
	var l, n, o, p, q, r, s, t, u, s1, s2, s3, s4, s5, s6, O int32
	var s7, s8, s9 int32
	var ta, h, tb, tc, a1, a2, a3, id, a4, ie, cn, co, cp, fJ, cq, cr int64
	var au, fK, v int64
	a5 = 0
	ig = m.G1
	if ig == 2 {
		goto T
	}
	j = l0
	a6 = l1
	c = l2
	a7 = l3
	e = l4
	aF = a5
	fL = a5
	fM = a5
	av = a5
	h = 0
U:
	iu = m.G1
	if iu == 2 {
		goto V
	}
	g = a5
W:
	iB = m.G1
	if iB == 0 {
		goto X
	}
	T = fL
	d = fM
Y:
	iD = m.G1
	if iD == 0 {
		goto Z
	}
	d2 = a6
	fU = a7
aa:
	iQ = m.G1
	if iQ == 0 {
		goto ab
	}
	i = d2
	cu = fU
	d4 = aF
ac:
	iS = m.G1
	if iS == 0 {
		goto ad
	}
	fX = cu
ae:
	cv = fX
	d5 = d4
	fY = T
	fZ = av
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = m.G1
	if iT == 0 {
		goto ag
	}
	z = cv
	cw = d5
	cx = fY
	U = fZ
ah:
	iU = m.G1
	if iU == 0 {
		goto ai
	}
	cz = cw
	f = cx
aj:
	iW = m.G1
	f3 = 0
	if base.B2i32(iW == f3)|base.B2i32(g == f3) != 0 {
		goto ak
	}
	cA = cz
al:
	iZ = m.G1
	if iZ == 0 {
		goto am
	}
	bb = cA
an:
	i2 = m.G1
	if i2 == 0 {
		goto ao
	}
	A = U
ap:
	i3 = m.G1
	if i3 == 0 {
		goto aq
	}
	cB = bb
ar:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(g == 1) != 0 {
		goto as
	}
at:
	jT = m.G1
	if jT == 0 {
		goto au
	}
	cH = cB
av:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(g == 2) != 0 {
		goto aw
	}
	bj = cH
ax:
	lg = m.G1
	if bj != 0 {
		goto ay
	}
	gl = 1
az:
	if gl == 0 {
		aN = z
		aO = bj
		aP = A
		goto aA
	}
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(g == 3) != 0 {
		goto aB
	}
	gm = bj
aC:
	lk = m.G1
	if lk != 0 {
		goto aD
	}
	cZ = d + 12
aE:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(g == 4) != 0 {
		goto aF
	}
	c0 = cZ
aG:
	lo = m.G1
	if lo == 0 {
		goto aH
	}
	gp = z
	gq = c0
aI:
	aJ = gp
	aK = gq
aJ:
	lq = m.G1
	if lq == 0 {
		goto aK
	}
	gx = aJ
	bk = aK
	aL = A
aL:
	lu = m.G1
	if lu != 0 {
		goto aM
	}
	c2 = d + 12
aN:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(g == 5) != 0 {
		goto aO
	}
aP:
	mp = m.G1
	if mp == 0 {
		goto aQ
	}
	aN = c2
	aO = bk
	aP = aL
aA:
	mr = m.G1
	if mr == 0 {
		goto aR
	}
	Z = aN
	bp = aO
	bq = f
	aA = aP
l:
	mv = m.G1
	if mv == 0 {
		goto aS
	}
	ex = bp
	ey = bq
aT:
	mw = m.G1
	if mw == 0 {
		bv = Z
		D = ex
		bw = ey
		E = aA
		goto m
	}
	gL = Z
	ez = ex
	c8 = ey
	eA = aA
aU:
	mx = m.G1
	if mx != 0 {
		goto aV
	}
	c9 = d + 12
aW:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(g == 6) != 0 {
		goto aX
	}
aY:
	bv = c9
	D = ez
	bw = c8
	E = eA
m:
	nn = m.G1
	if nn == 0 {
		goto aZ
	}
	g0 = i
	g1 = bv
	g2 = bw
a0:
	dh = g0
	di = g1
	ac = D
	ad = g2
	ae = E
t:
	np = m.G1
	if np == 0 {
		goto a1
	}
	g5 = j
	g6 = dh
	g7 = di
a2:
	H = g5
	I = g6
	x = g7
	F = ac
	B = ad
	C = ae
b:
	ns = m.G1
	if ns == 0 {
		goto a3
	}
	aB = H
	af = I
a4:
	nu = m.G1
	if aB != 0 {
		goto a5
	}
	g8 = 1
a6:
	if g8 != 0 {
		goto a7
	}
	eM = F
a8:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(g == 8) != 0 {
		goto a9
	}
	eP = eM
ba:
	os = m.G1
	if os == 0 {
		ak = aB
		al = af
		am = c
		an = x
		ao = e
		R = eP
		ap = B
		S = d
		aq = g
		ar = C
		au = h
		goto d
	}
	eQ = aB
	y = af
	K = x
	ag = eP
	L = B
	N = C
C:
	ot = m.G1
	if ot == 0 {
		goto bb
	}
	aC = eQ
bc:
	ow = m.G1
	if aC != 0 {
		goto bd
	}
	hm = 1
be:
	if hm != 0 {
		goto bf
	}
	eU = ag
bg:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(g == 10) != 0 {
		goto bh
	}
	eW = eU
bi:
	pu = m.G1
	if pu == 0 {
		ak = aC
		al = y
		am = c
		an = K
		ao = e
		R = eW
		ap = L
		S = d
		aq = g
		ar = N
		au = h
		goto d
	}
	eX = aC
	eY = y
	eZ = K
	e0 = eW
	e1 = L
	e2 = N
bj:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(g == 11) != 0 {
		goto bk
	}
bl:
	px = m.G1
	if px == 0 {
		goto bm
	}
	hx = eX
	dp = eY
	dq = eZ
	dr = e0
	ds = e1
	dt = e2
	a3 = h
bn:
	py = m.G1
	if py == 0 {
		goto bo
	}
	hC = hx
	du = dp
	dv = dq
	dw = dr
	dx = ds
	dy = dt
	a4 = a3
bp:
	pC = m.G1
	if pC == 0 {
		goto bq
	}
	dz = hC
	aR = du
	by = c
	bz = dv
	bA = e
	bB = dw
	bC = dx
	aD = d
	bD = g
	bE = dy
	cn = a4
u:
	pG = m.G1
	if pG == 0 {
		goto br
	}
	dA = dz
bs:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(bD == 12) != 0 {
		goto bt
	}
bu:
	pK = m.G1
	if pK == 0 {
		goto bv
	}
	e5 = dA
	e6 = aR
	bF = by
	bG = bz
	bH = bA
	bI = bB
	aS = bC
	ah = aD
	bJ = bD
	bK = bE
	co = cn
D:
	pL = m.G1
	if pL == 0 {
		goto bw
	}
	dB = e5
	bL = e6
bx:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(bJ == 13) != 0 {
		goto by
	}
	dC = dB
bz:
	pQ = m.G1
	if pQ == 0 {
		goto bA
	}
	hI = dC
bB:
	bM = hI
	bN = bL
	bO = bF
	bP = bG
	bQ = bH
	dD = bI
	bR = aS
	aT = ah
	bS = bJ
	bT = bK
	cp = co
v:
	pR = m.G1
	if pR == 0 {
		goto bC
	}
	hJ = bM
	e7 = bN
	dE = bO
	e8 = bP
	e9 = bQ
	fa = dD
	dF = bR
	dG = aT
	fb = bS
	fc = bT
	fJ = cp
bD:
	pT = m.G1
	if pT == 0 {
		goto bE
	}
	dH = hJ
bF:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(fb == 14) != 0 {
		goto bG
	}
bH:
	qy = m.G1
	if qy == 0 {
		goto bI
	}
	fj = dH
	bX = e7
	bY = dE
	bZ = e8
	b0 = e9
	aU = fa
	aV = dF
	aE = dG
	b1 = fb
	b2 = fc
	cq = fJ
E:
	qz = m.G1
	if qz == 0 {
		goto bJ
	}
	dJ = fj
bK:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(b1 == 15) != 0 {
		goto bL
	}
	dK = dJ
bM:
	qD = m.G1
	if qD == 0 {
		goto bN
	}
	hS = dK
bO:
	dL = hS
	b3 = bX
	aW = bY
	b4 = bZ
	b5 = b0
	b6 = aU
	aX = aV
	aY = aE
	b7 = b1
	b8 = b2
	cr = cq
w:
	qE = m.G1
	if qE != 0 {
		goto bP
	}
	dM = aY + 12
bQ:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(b7 == 16) != 0 {
		goto bR
	}
bS:
	ak = dM
	al = b3
	am = aW
	an = b4
	ao = b5
	R = b6
	ap = aX
	S = aY
	aq = b7
	ar = b8
	au = cr
d:
	ru = m.G1
	if ru == 0 {
		goto bT
	}
	hZ = ak
	fq = al
	cd = am
	fr = an
	fs = ao
	ft = R
	ce = ap
	cf = S
	fu = aq
	fv = ar
	fK = au
bU:
	rv = m.G1
	if rv != 0 {
		goto bV
	}
	dS = cf + 12
bW:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(fu == 17) != 0 {
		goto bX
	}
bY:
	sl = m.G1
	if sl == 0 {
		goto bZ
	}
	fC = dS
b0:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(fu == 18) != 0 {
		goto b1
	}
b2:
	s0 = m.G1
	if s0 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 44
	ik = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(J)))
	im = *(*int32)(unsafe.Add(a, uint32(J)+8))
	in = *(*int32)(unsafe.Add(a, uint32(J)+12))
	io = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(J)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(J)+24))
	ir = *(*int32)(unsafe.Add(a, uint32(J)+28))
	is = *(*int32)(unsafe.Add(a, uint32(J)+32))
	ta = *(*int64)(unsafe.Add(a, uint32(J)+36))
	it = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = il
	a6 = it
	c = im
	a7 = in
	e = io
	aF = ip
	fL = iq
	fM = ir
	av = is
	h = ta
	goto U
a:
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = u
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 4
	s6 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(O)+36)) = v
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 44
	m.StepsLeft = b
	return 0
V:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	g = iA
	goto W
X:
	iC = m.G0
	fN = iC - 32
	m.G0 = fN
	T = base.B2i32(a6 != 2)
	d = fN
	goto Y
Z:
	if T != 0 {
		eQ = j
		y = a6
		K = a7
		ag = aF
		L = T
		N = av
		goto C
	}
	if a7 == 0 {
		eQ = j
		y = a6
		K = a7
		ag = aF
		L = T
		N = av
		goto C
	}
	iE = *(*int32)(unsafe.Add(a, uint32(j+8)))
	dZ = *(*int32)(unsafe.Add(a, uint32(iE+16)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if iF&2 == 0 {
		goto b4
	}
	fQ = dZ
b5:
	aw = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(fQ-8)))
	if a8 == aw {
		P = aw
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(a8)))
	switch int32(uint32(iK)>>12)&31 - 1 {
	case 0:
		goto b6
	case 1:
		goto b7
	default:
		P = aw
	case 5:
		goto b8
	}
c:
	ax = P
x:
	fT = base.B2i32(ax == 0)
	if ax == 0 {
		eX = j
		eY = ax
		eZ = fT
		e0 = aF
		e1 = T
		e2 = av
		goto bj
	}
	d2 = ax
	fU = fT
	goto aa
b4:
	d0 = dZ
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d0-8)))
	if cs == 0 {
		goto y
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cs)))
	switch int32(uint32(iG)>>12)&31 - 1 {
	case 0:
		P = cs
		goto c
	default:
	case 5:
		goto ca
	}
y:
	iI = *(*int32)(unsafe.Add(a, uint32(d0-4)))
	d1 = iI & -4
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if iJ&2 == 0 {
		d0 = d1
		goto b9
	}
	fQ = d1
	goto b5
ca:
	fO = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if iH&15 != 0 {
		goto y
	}
	fP = *(*int32)(unsafe.Add(a, uint32(fO+12)))
	if fP != 0 {
		P = fP
		goto c
	}
	goto y
b7:
	ct = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	if ct == 0 {
		P = aw
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ct)))
	switch int32(uint32(iN)>>12)&31 - 1 {
	case 0:
		goto cb
	default:
		P = aw
		goto c
	case 5:
		goto cc
	}
b6:
	ax = a8
	goto x
b8:
	fR = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if iL&15 != 0 {
		P = aw
		goto c
	}
	iM = *(*int32)(unsafe.Add(a, uint32(fR+12)))
	ax = iM
	goto x
cb:
	P = ct
	goto c
cc:
	fS = *(*int32)(unsafe.Add(a, uint32(ct+8)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	if iO&15 != 0 {
		P = aw
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(fS+12)))
	ax = iP
	goto x
ab:
	a9 = d2
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+2)))
	iR = base.B2i32(fV&8 == 0)
	if fV&8 == 0 {
		goto ce
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	if d3 != 0 {
		a9 = d3
		goto cd
	}
	dh = d3
	di = iR
	ac = aF
	ad = T
	ae = av
	goto t
ce:
	fW = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	i = a9
	cu = base.B2i32(fW == 0)
	d4 = fW
	goto ac
ad:
	if cu != 0 {
		bv = cu
		D = d4
		bw = T
		E = av
		goto m
	}
	fX = i
	goto ae
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	z = d5
	cw = f0
	cx = cv
	U = f0 & 524288
	goto ah
ai:
	if U != 0 {
		Z = z
		bp = cw
		bq = cx
		aA = U
		goto l
	}
	f1 = cx + 8
	if cw&2097152 == 0 {
		aG = f1
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f1)))
	if ba == 0 {
		goto F
	}
	if ba&3 != 0 {
		goto F
	}
	aG = ba + 4
e:
	cy = *(*int32)(unsafe.Add(a, uint32(aG)))
	iV = base.B2i32(cy == 2)
	if cy == 2 {
		Z = z
		bp = iV
		bq = cy
		aA = U
		goto l
	}
	cz = d + 12
	f = cy
	goto aj
F:
	switch ba {
	case 0:
		aG = 18728596
		goto e
	default:
	case 2:
		goto cf
	case 6:
		goto cg
	}
	if ba&1 != 0 {
		goto ch
	}
	f2 = 18730076
ci:
	aG = f2
	goto e
cg:
	aG = 18728592
	goto e
cf:
	aG = 18728588
	goto e
ch:
	f2 = 18728524
	goto ci
ak:
	m.StepsLeft = b - 1
	iX = Fn8439(m, f, c, cz)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		k = j
		l = i
		n = c
		o = z
		p = e
		q = cz
		r = f
		s = d
		t = U
		v = h
		u = 0
		goto a
	}
	cA = iX
	goto al
am:
	i0 = base.B2i32(cA == 0)
	if cA == 0 {
		Z = z
		bp = i0
		bq = f
		aA = U
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = i1
	goto an
ao:
	if e != 0 {
		gx = z
		bk = bb
		aL = U
		goto aL
	}
	A = base.B2i32(bb != 10)
	goto ap
aq:
	if A != 0 {
		aJ = z
		aK = bb
		goto aJ
	}
	cB = d + 12
	goto ar
as:
	f4 = 0
	i5 = m.G1
	if i5 == 2 {
		goto cj
	}
	d6 = cB
	V = f
	cD = c
	f5 = f4
ck:
	je = m.G1
	if je == 2 {
		goto cl
	}
	aH = f4
cm:
	jl = m.G1
	if jl == 0 {
		goto cn
	}
	d7 = d6
	W = f5
co:
	jo = m.G1
	if jo == 0 {
		goto cp
	}
	bc = d7
cq:
	jr = m.G1
	if bc != 0 {
		goto cr
	}
	f7 = 1
cs:
	if f7 != 0 {
		goto ct
	}
	d9 = bc
cu:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(aH == 2) != 0 {
		goto cv
	}
	cF = d9
cw:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(aH == 3) != 0 {
		goto cx
	}
	ea = V
cy:
	jF = m.G1
	if jF == 0 {
		goto cz
	}
	eb = cF
cA:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(aH == 4) != 0 {
		goto cB
	}
n:
	jI = m.G1
	if jI == 0 {
		goto cC
	}
G:
	ga = 1
	jS = m.G1
	if jS == ga {
		k = j
		l = i
		n = c
		o = z
		p = e
		q = cB
		r = f
		s = d
		t = A
		v = h
		u = ga
		goto a
	}
	goto at
cj:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 16
	i9 = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(cC)))
	jb = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	d6 = ja
	V = jd
	cD = jb
	f5 = jc
	goto ck
f:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = bf
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = bd
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = W
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 16
	goto G
cl:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	aH = jk
	goto cm
cn:
	jm = m.G0
	f6 = jm - 32
	m.G0 = f6
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+1)))
	d7 = base.B2i32(jn&1 == 0)
	W = f6
	goto co
cp:
	if d7 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	jp = Fn3892(m, 1)
	a = m.M
	b = m.StepsLeft
	if jp == 0 {
		goto n
	}
	jq = *(*int32)(unsafe.Add(a, _consts[71]))
	bc = base.B2i32(V != jq)
	goto cq
cr:
	f7 = jr
	goto cs
ct:
	js = m.G1
	f8 = 0
	if base.B2i32(js == f8)|base.B2i32(aH == f8) != 0 {
		goto cD
	}
	cE = bc
cE:
	jv = m.G1
	if jv == 0 {
		goto cF
	}
cG:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(aH == 1) != 0 {
		goto cH
	}
cI:
	jy = m.G1
	if jy == 0 {
		goto n
	}
	d9 = cE
	goto cu
cD:
	m.StepsLeft = b - 1
	jt = Fn7564(m, cD)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		bd = bc
		be = V
		bf = 0
		goto f
	}
	cE = jt
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	goto cG
cH:
	d8 = 1
	m.StepsLeft = b - 1
	Fn3898(m, d8, 16896657, W)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == d8 {
		bd = cE
		be = V
		bf = d8
		goto f
	}
	goto cI
cv:
	m.StepsLeft = b - 1
	jA = Fn8329(m, V)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		bd = d9
		be = V
		bf = 2
		goto f
	}
	cF = jA
	goto cw
cx:
	m.StepsLeft = b - 1
	jD = Fn7564(m, cD)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		bd = cF
		be = V
		bf = 3
		goto f
	}
	ea = jD
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = ea
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cF
	eb = W + 16
	goto cA
cB:
	f9 = 1
	m.StepsLeft = b - 1
	Fn3898(m, f9, 16896687, eb)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == f9 {
		bd = eb
		be = ea
		bf = 4
		goto f
	}
	goto n
cC:
	m.G0 = W + 32
	goto G
au:
	jU = base.B2i32(f == 0)
	if f == 0 {
		bv = z
		D = jU
		bw = f
		E = A
		goto m
	}
	cH = d + 28
	goto av
aw:
	jW = m.G1
	if jW == 2 {
		goto cJ
	}
	cJ = c
	ec = f
	cK = cH
	cL = 0
cK:
	j5 = m.G1
	j6 = m.G1
	if j6 == 2 {
		goto cL
	}
	gb = 0
cM:
	if base.B2i32(j5 == 0)|base.B2i32(gb == 0) != 0 {
		goto cN
	}
	cX = cJ
cO:
	k3 = m.G1
	if k3 == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lf = m.G1
	if lf == 1 {
		k = j
		l = i
		n = c
		o = z
		p = e
		q = cH
		r = f
		s = d
		t = A
		v = h
		u = 2
		goto a
	}
	bj = ej
	goto ax
cJ:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 16
	j0 = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(cI)))
	j2 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cJ = j2
	ec = j1
	cK = j3
	cL = j4
	goto cK
cQ:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ec
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = cL
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 16
	ej = 0
	goto z
cL:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 4
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	gb = kc
	goto cM
cN:
	gc = 0
	kd = m.G1
	if kd == 2 {
		goto cR
	}
	cM = ec
	cN = cJ
	gd = gc
cS:
	kl = m.G1
	if kl != 0 {
		goto cT
	}
	Q = 0
cU:
	km = m.G1
	if km == 2 {
		goto cV
	}
	bg = gc
cW:
	kt = m.G1
	ge = 0
	if base.B2i32(kt == ge)|base.B2i32(bg == ge) != 0 {
		goto cX
	}
	bh = cN
cY:
	kw = m.G1
	if kw != 0 {
		goto cZ
	}
	ee = base.B2i32(bh == 0)
c0:
	kx = m.G1
	if kx == 0 {
		goto c1
	}
	eg = ee
	cO = bh
c2:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(bg == 1) != 0 {
		goto c3
	}
	ay = eg
c4:
	kD = m.G1
	if kD == 0 {
		goto c5
	}
	cP = cO
c6:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(bg == 2) != 0 {
		goto c7
	}
	az = cP
c8:
	kI = m.G1
	if kI == 0 {
		goto c9
	}
	cQ = Q
da:
	kK = m.G1
	if kK == 0 {
		goto db
	}
	eh = az
	bi = cQ
dc:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(bg == 3) != 0 {
		goto dd
	}
	gg = eh
de:
	kP = m.G1
	if kP == 0 {
		goto df
	}
	gh = bi
dg:
	cS = gh
A:
	kR = m.G1
	if kR != 0 {
		goto dh
	}
	gi = 0
di:
	aI = gi
g:
	kS = m.G1
	if kS == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	k2 = m.G1
	if k2 == 1 {
		goto cQ
	}
	cX = gj
	goto cO
cR:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 12
	kh = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(ed)))
	kj = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	cM = ki
	cN = kk
	gd = kj
	goto cS
o:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = cW
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = cT
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = cV
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 12
	gj = 0
	goto H
cT:
	Q = gd
	goto cU
cV:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	bg = ks
	goto cW
cX:
	m.StepsLeft = b - 1
	ku = Fn8413(m, cM, cN)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		cT = cM
		cU = cN
		cV = Q
		cW = 0
		goto o
	}
	bh = ku
	goto cY
cZ:
	ee = cM
	goto c0
c1:
	if ee != 0 {
		aI = Q
		goto g
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	if ky != 10 {
		aI = Q
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	kz = base.B2i32(ef == 0)
	if ef == 0 {
		aI = Q
		goto g
	}
	eg = kz
	cO = ef
	goto c2
c3:
	m.StepsLeft = b - 1
	kB = Fn3915(m, cO, 18079864)
	a = m.M
	b = m.StepsLeft
	gf = 1
	kC = m.G1
	if kC == gf {
		cT = eg
		cU = cO
		cV = Q
		cW = gf
		goto o
	}
	ay = kB
	goto c4
c5:
	kE = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	cP = kE
	goto c6
c7:
	m.StepsLeft = b - 1
	kG = Fn3915(m, cP, 18079928)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		cT = ay
		cU = cP
		cV = Q
		cW = 2
		goto o
	}
	az = kG
	goto c8
c9:
	if az == 0 {
		aI = Q
		goto g
	}
	tb = *(*int64)(unsafe.Add(a, uint32(az+8)))
	kJ = *(*int32)(unsafe.Add(a, _consts[48]))
	tc = *(*int64)(unsafe.Add(a, uint32(kJ+192)))
	cQ = base.B2i32(tb == tc)
	goto da
db:
	if cQ == 0 {
		goto dk
	}
	cR = *(*int32)(unsafe.Add(a, uint32(az+4)))
	kL = base.B2i32(cR == 2)
	if cR == 2 {
		cS = cR
		goto A
	}
	eh = kL
	bi = cR
	goto dc
dk:
	*(*int64)(unsafe.Add(a, uint32(az+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(az+4))) = 2
	cS = cQ
	goto A
dd:
	m.StepsLeft = b - 1
	kN = Fn7915(m, bi)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		cT = ay
		cU = eh
		cV = bi
		cW = 3
		goto o
	}
	gg = kN
	goto de
df:
	if gg == 0 {
		cS = bi
		goto A
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if kQ != 10 {
		aI = ay
		goto g
	}
	gh = ay
	goto dg
dh:
	gi = cS
	goto di
dj:
	gj = aI
	goto H
cP:
	gk = 0
	if cX == gk {
		ej = gk
		goto z
	}
	if cK != 0 {
		goto dl
	}
dm:
	if cL != 0 {
		goto dn
	}
do:
	ej = 1
	goto z
dl:
	k4 = *(*int32)(unsafe.Add(a, uint32(cX+28)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = k4
	goto dm
dn:
	k5 = *(*int32)(unsafe.Add(a, uint32(cX+32)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = k5
	goto do
ay:
	gl = lg
	goto az
aB:
	m.StepsLeft = b - 1
	li = Fn8419(m, f, c)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		k = j
		l = i
		n = c
		o = z
		p = e
		q = bj
		r = f
		s = d
		t = A
		v = h
		u = 3
		goto a
	}
	gm = li
	goto aC
aD:
	cZ = gm
	goto aE
aF:
	m.StepsLeft = b - 1
	lm = Fn8439(m, f, c, cZ)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		k = j
		l = i
		n = c
		o = z
		p = e
		q = cZ
		r = f
		s = d
		t = A
		v = h
		u = 4
		goto a
	}
	c0 = lm
	goto aG
aH:
	lp = base.B2i32(c0 == 0)
	if c0 == 0 {
		Z = z
		bp = lp
		bq = f
		aA = A
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gn = base.B2i32(c1 == 10)
	if c1 == 10 {
		gL = gn
		ez = c1
		c8 = f
		eA = A
		goto aU
	}
	gp = gn
	gq = c1
	goto aI
aK:
	a1 = *(*int64)(unsafe.Add(a, uint32(f+80)))
	lr = base.B2i32(a1 != 0)
	if a1 != 0 {
		hx = lr
		dp = i
		dq = aJ
		dr = aK
		ds = f
		dt = A
		a3 = a1
		goto bn
	}
	gr = *(*int32)(unsafe.Add(a, _consts[72]))
	if gr != 0 {
		dL = gr
		b3 = i
		aW = c
		b4 = aJ
		b5 = e
		b6 = aK
		aX = f
		aY = d
		b7 = g
		b8 = A
		cr = a1
		goto w
	}
	ls = m.G0
	ek = 16
	el = ls - ek
	m.G0 = el
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(gs+28)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+12)))
	lt = *(*int32)(unsafe.Add(a, uint32(gt+ek)))
	gv = *(*int32)(unsafe.Add(a, uint32(lt+32)))
	m.G0 = el + ek
	gw = base.B2i32(gv == gu)
	if gv == gu {
		dL = gw
		b3 = i
		aW = c
		b4 = aJ
		b5 = e
		b6 = aK
		aX = f
		aY = d
		b7 = g
		b8 = A
		cr = a1
		goto w
	}
	fj = gw
	bX = i
	bY = c
	bZ = aJ
	b0 = e
	aU = aK
	aV = f
	aE = d
	b1 = g
	b2 = A
	cq = a1
	goto E
aM:
	c2 = gx
	goto aN
aO:
	gy = 0
	lw = m.G1
	if lw == 2 {
		goto dp
	}
	em = c2
	X = f
	c4 = c
	gz = gy
dq:
	lF = m.G1
	if lF == 2 {
		goto dr
	}
	aM = gy
ds:
	lM = m.G1
	if lM == 0 {
		goto dt
	}
	en = em
	Y = gz
du:
	lP = m.G1
	if lP == 0 {
		goto dv
	}
	bl = en
dw:
	lS = m.G1
	if bl != 0 {
		goto dx
	}
	gB = 1
dy:
	if gB != 0 {
		goto dz
	}
	ep = bl
dA:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(aM == 2) != 0 {
		goto dB
	}
	c6 = ep
dC:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(aM == 3) != 0 {
		goto dD
	}
	eq = X
dE:
	mb = m.G1
	if mb == 0 {
		goto dF
	}
	er = c6
dG:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(aM == 4) != 0 {
		goto dH
	}
p:
	me = m.G1
	if me == 0 {
		goto dI
	}
I:
	mo = m.G1
	if mo == 1 {
		k = j
		l = i
		n = c
		o = c2
		p = e
		q = bk
		r = f
		s = d
		t = aL
		v = h
		u = 5
		goto a
	}
	goto aP
dp:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 16
	lA = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = *(*int32)(unsafe.Add(a, uint32(c3)))
	lC = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	em = lB
	X = lE
	c4 = lC
	gz = lD
	goto dq
h:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = bo
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bm
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = Y
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 16
	goto I
dr:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 4
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	aM = lL
	goto ds
dt:
	lN = m.G0
	gA = lN - 32
	m.G0 = gA
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(em)+1)))
	en = base.B2i32(lO&1 == 0)
	Y = gA
	goto du
dv:
	if en != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	lQ = Fn3892(m, 1)
	a = m.M
	b = m.StepsLeft
	if lQ == 0 {
		goto p
	}
	lR = *(*int32)(unsafe.Add(a, _consts[71]))
	bl = base.B2i32(X != lR)
	goto dw
dx:
	gB = lS
	goto dy
dz:
	lT = m.G1
	gC = 0
	if base.B2i32(lT == gC)|base.B2i32(aM == gC) != 0 {
		goto dJ
	}
	c5 = bl
dK:
	lW = m.G1
	if lW == 0 {
		goto dL
	}
dM:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(aM == 1) != 0 {
		goto dN
	}
dO:
	lZ = m.G1
	if lZ == 0 {
		goto p
	}
	ep = c5
	goto dA
dJ:
	m.StepsLeft = b - 1
	lU = Fn7564(m, c4)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		bm = bl
		bn = X
		bo = 0
		goto h
	}
	c5 = lU
	goto dK
dL:
	*(*int32)(unsafe.Add(a, uint32(Y))) = c5
	goto dM
dN:
	eo = 1
	m.StepsLeft = b - 1
	Fn3898(m, eo, 16896657, Y)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == eo {
		bm = c5
		bn = X
		bo = eo
		goto h
	}
	goto dO
dB:
	m.StepsLeft = b - 1
	l6 = Fn8329(m, X)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		bm = ep
		bn = X
		bo = 2
		goto h
	}
	c6 = l6
	goto dC
dD:
	m.StepsLeft = b - 1
	l9 = Fn7564(m, c4)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		bm = c6
		bn = X
		bo = 3
		goto h
	}
	eq = l9
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = eq
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = c6
	er = Y + 16
	goto dG
dH:
	gD = 1
	m.StepsLeft = b - 1
	Fn3898(m, gD, 16896687, er)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == gD {
		bm = er
		bn = eq
		bo = 4
		goto h
	}
	goto p
dI:
	m.G0 = Y + 32
	goto I
aQ:
	mq = base.B2i32(bk != 10)
	es = 1
	if bk != 10 {
		ak = j
		al = i
		am = c
		an = mq
		ao = e
		R = es
		ap = f
		S = d
		aq = g
		ar = aL
		au = h
		goto d
	}
	gE = base.B2i32(f == 0)
	if f == 0 {
		bv = gE
		D = es
		bw = f
		E = aL
		goto m
	}
	ak = j
	al = i
	am = c
	an = gE
	ao = e
	R = es
	ap = f
	S = d
	aq = g
	ar = aL
	au = h
	goto d
aR:
	a2 = *(*int64)(unsafe.Add(a, uint32(f+80)))
	ms = base.B2i32(a2 != 0)
	if a2 != 0 {
		hC = ms
		du = i
		dv = aN
		dw = aO
		dx = f
		dy = aP
		a4 = a2
		goto bp
	}
	gF = *(*int32)(unsafe.Add(a, _consts[72]))
	if gF != 0 {
		bM = gF
		bN = i
		bO = c
		bP = aN
		bQ = e
		dD = aO
		bR = f
		aT = d
		bS = g
		bT = aP
		cp = a2
		goto v
	}
	mt = m.G0
	et = 16
	eu = mt - et
	m.G0 = eu
	gG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(gG+28)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH+12)))
	mu = *(*int32)(unsafe.Add(a, uint32(gH+et)))
	gJ = *(*int32)(unsafe.Add(a, uint32(mu+32)))
	m.G0 = eu + et
	gK = base.B2i32(gJ == gI)
	if gJ == gI {
		bM = gK
		bN = i
		bO = c
		bP = aN
		bQ = e
		dD = aO
		bR = f
		aT = d
		bS = g
		bT = aP
		cp = a2
		goto v
	}
	e5 = gK
	e6 = i
	bF = c
	bG = aN
	bH = e
	bI = aO
	aS = f
	ah = d
	bJ = g
	bK = aP
	co = a2
	goto D
aS:
	ev = Z + 12
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew != 0 {
		cv = Z
		d5 = ew
		fY = ev
		fZ = aA
		goto af
	}
	ex = ew
	ey = ev
	goto aT
aV:
	c9 = gL
	goto aW
aX:
	gM = 0
	mz = m.G1
	if mz == 2 {
		goto dP
	}
	eB = c9
	aa = c8
	db = c
	gN = gM
dQ:
	mI = m.G1
	if mI == 2 {
		goto dR
	}
	aQ = gM
dS:
	mP = m.G1
	if mP == 0 {
		goto dT
	}
	eC = eB
	ab = gN
dU:
	mS = m.G1
	if mS == 0 {
		goto dV
	}
	br = eC
dW:
	mV = m.G1
	if br != 0 {
		goto dX
	}
	gP = 1
dY:
	if gP != 0 {
		goto dZ
	}
	eE = br
d0:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(aQ == 2) != 0 {
		goto d1
	}
	dd = eE
d2:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(aQ == 3) != 0 {
		goto d3
	}
	eF = aa
d4:
	m9 = m.G1
	if m9 == 0 {
		goto d5
	}
	eG = dd
d6:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(aQ == 4) != 0 {
		goto d7
	}
q:
	nc = m.G1
	if nc == 0 {
		goto d8
	}
J:
	nm = m.G1
	if nm == 1 {
		k = j
		l = i
		n = c
		o = c9
		p = e
		q = ez
		r = c8
		s = d
		t = eA
		v = h
		u = 6
		goto a
	}
	goto aY
dP:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 16
	mD = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = *(*int32)(unsafe.Add(a, uint32(da)))
	mF = *(*int32)(unsafe.Add(a, uint32(da)+8))
	mG = *(*int32)(unsafe.Add(a, uint32(da)+12))
	mH = *(*int32)(unsafe.Add(a, uint32(da)+4))
	eB = mE
	aa = mH
	db = mF
	gN = mG
	goto dQ
i:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = bu
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bs
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = ab
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 16
	goto J
dR:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 4
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	aQ = mO
	goto dS
dT:
	mQ = m.G0
	gO = mQ - 32
	m.G0 = gO
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+1)))
	eC = base.B2i32(mR&1 == 0)
	ab = gO
	goto dU
dV:
	if eC != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	mT = Fn3892(m, 1)
	a = m.M
	b = m.StepsLeft
	if mT == 0 {
		goto q
	}
	mU = *(*int32)(unsafe.Add(a, _consts[71]))
	br = base.B2i32(aa != mU)
	goto dW
dX:
	gP = mV
	goto dY
dZ:
	mW = m.G1
	gQ = 0
	if base.B2i32(mW == gQ)|base.B2i32(aQ == gQ) != 0 {
		goto d9
	}
	dc = br
ea:
	mZ = m.G1
	if mZ == 0 {
		goto eb
	}
ec:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(aQ == 1) != 0 {
		goto ed
	}
ee:
	m2 = m.G1
	if m2 == 0 {
		goto q
	}
	eE = dc
	goto d0
d9:
	m.StepsLeft = b - 1
	mX = Fn7564(m, db)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		bs = br
		bt = aa
		bu = 0
		goto i
	}
	dc = mX
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(ab))) = dc
	goto ec
ed:
	eD = 1
	m.StepsLeft = b - 1
	Fn3898(m, eD, 16896657, ab)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == eD {
		bs = dc
		bt = aa
		bu = eD
		goto i
	}
	goto ee
d1:
	m.StepsLeft = b - 1
	m4 = Fn8329(m, aa)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		bs = eE
		bt = aa
		bu = 2
		goto i
	}
	dd = m4
	goto d2
d3:
	m.StepsLeft = b - 1
	m7 = Fn7564(m, db)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		bs = dd
		bt = aa
		bu = 3
		goto i
	}
	eF = m7
	goto d4
d5:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = eF
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = dd
	eG = ab + 16
	goto d6
d7:
	gR = 1
	m.StepsLeft = b - 1
	Fn3898(m, gR, 16896687, eG)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == gR {
		bs = eG
		bt = eF
		bu = 4
		goto i
	}
	goto q
d8:
	m.G0 = ab + 32
	goto J
aZ:
	df = i + 8
	w = *(*int32)(unsafe.Add(a, uint32(df)))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if no&32 != 0 {
		goto ef
	}
	gV = base.B2i32(w == 2)
	if w == 2 {
		dh = gV
		di = df
		ac = D
		ad = w
		ae = E
		goto t
	}
	H = j
	I = gV
	x = df
	F = D
	B = w
	C = E
	goto b
eg:
	eH = w + 4
	gY = *(*int32)(unsafe.Add(a, uint32(eH)))
	gZ = base.B2i32(gY != 2)
	if gY != 2 {
		H = j
		I = gZ
		x = eH
		F = D
		B = w
		C = E
		goto b
	}
	g0 = gZ
	g1 = eH
	g2 = w
	goto a0
eh:
	gW = w & 1
	if gW != 0 {
		goto ei
	}
	gX = 18730076
ej:
	H = gW
	I = bx
	x = gX
	F = D
	B = w
	C = E
	goto b
ek:
	H = j
	I = bx
	x = 18728592
	F = D
	B = w
	C = E
	goto b
el:
	H = j
	I = bx
	x = 18728588
	F = D
	B = w
	C = E
	goto b
ef:
	gS = 0
	if base.B2i32(w&3 == gS)&base.B2i32(w != gS) != 0 {
		goto eg
	}
	switch w {
	case 0:
		dg = 18728596
		goto B
	default:
	case 2:
		goto em
	case 6:
		goto en
	}
	if w&1 != 0 {
		goto eo
	}
	gT = 18730076
ep:
	dg = gT
B:
	gU = *(*int32)(unsafe.Add(a, uint32(dg)))
	bx = base.B2i32(gU == 2)
	if gU == 2 {
		dh = bx
		di = df
		ac = D
		ad = w
		ae = E
		goto t
	}
	switch w {
	case 0:
		H = j
		I = bx
		x = 18728596
		F = D
		B = w
		C = E
		goto b
	default:
		goto eh
	case 2:
		goto el
	case 6:
		goto ek
	}
en:
	dg = 18728592
	goto B
em:
	dg = 18728588
	goto B
eo:
	gT = 18728524
	goto ep
ei:
	gX = 18728524
	goto ej
a1:
	nq = *(*int32)(unsafe.Add(a, uint32(j+8)))
	G = *(*int32)(unsafe.Add(a, uint32(nq+12)))
	nr = base.B2i32(G == 0)
	if G == 0 {
		dj = nr
		goto K
	}
	eI = G & 3
	if eI != 0 {
		dj = eI
		goto K
	}
	H = eI
	I = G
	x = G + 4
	F = ac
	B = ad
	C = ae
	goto b
K:
	switch G {
	case 0:
		H = dj
		I = G
		x = 18728596
		F = ac
		B = ad
		C = ae
		goto b
	default:
	case 2:
		goto eq
	case 6:
		goto er
	}
	g3 = G & 1
	if g3 != 0 {
		goto es
	}
	g4 = 18730076
et:
	g5 = g3
	g6 = G
	g7 = g4
	goto a2
er:
	H = dj
	I = G
	x = 18728592
	F = ac
	B = ad
	C = ae
	goto b
eq:
	H = dj
	I = G
	x = 18728588
	F = ac
	B = ad
	C = ae
	goto b
es:
	g4 = 18728524
	goto et
a3:
	nt = *(*int32)(unsafe.Add(a, uint32(x)))
	aB = base.B2i32(e == 0)
	af = nt
	goto a4
a5:
	g8 = nu
	goto a6
a7:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(g == 7) != 0 {
		goto eu
	}
	eL = F
ev:
	nY = m.G1
	if nY == 0 {
		ak = aB
		al = af
		am = c
		an = x
		ao = e
		R = eL
		ap = B
		S = d
		aq = g
		ar = C
		au = h
		goto d
	}
	eM = eL
	goto a8
eu:
	nw = m.G1
	if nw == 2 {
		goto ew
	}
	dk = af
	eJ = c
ex:
	nD = m.G1
	nE = m.G1
	if nE == 2 {
		goto ey
	}
	ha = 0
ez:
	if base.B2i32(nD == 0)|base.B2i32(ha == 0) != 0 {
		goto eA
	}
	hb = dk
eB:
	nN = m.G1
	if nN == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	nX = m.G1
	if nX == 1 {
		k = aB
		l = af
		n = c
		o = x
		p = e
		q = F
		r = B
		s = d
		t = C
		v = h
		u = 7
		goto a
	}
	eL = hd
	goto ev
ew:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 8
	nA = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(nA)))
	nB = *(*int32)(unsafe.Add(a, uint32(g9)))
	nC = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	dk = nB
	eJ = nC
	goto ex
eD:
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = eK
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 4
	nT = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = dk
	*(*int32)(unsafe.Add(a, uint32(hc)+4)) = eJ
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 8
	hd = 0
	goto L
ey:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 4
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	ha = nK
	goto ez
eA:
	eK = 0
	m.StepsLeft = b - 1
	nL = Fn8446(m, dk, eJ, eK, eK)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		goto eD
	}
	hb = nL
	goto eB
eC:
	hd = hb
	goto L
a9:
	n0 = m.G1
	if n0 == 2 {
		goto eE
	}
	dl = af
	eN = c
eF:
	n7 = m.G1
	n8 = m.G1
	if n8 == 2 {
		goto eG
	}
	hf = 0
eH:
	if base.B2i32(n7 == 0)|base.B2i32(hf == 0) != 0 {
		goto eI
	}
	hh = dl
eJ:
	oh = m.G1
	if oh == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	or = m.G1
	if or == 1 {
		k = aB
		l = af
		n = c
		o = x
		p = e
		q = eM
		r = B
		s = d
		t = C
		v = h
		u = 8
		goto a
	}
	eP = hj
	goto ba
eE:
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 - 8
	n4 = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(n4)))
	n5 = *(*int32)(unsafe.Add(a, uint32(he)))
	n6 = *(*int32)(unsafe.Add(a, uint32(he)+4))
	dl = n5
	eN = n6
	goto eF
eL:
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = eO
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 4
	on = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = dl
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = eN
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 8
	hj = 0
	goto M
eG:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	hf = oe
	goto eH
eI:
	eO = 0
	hg = 1
	m.StepsLeft = b - 1
	of = Fn8429(m, dl, eN, eO, hg, eO)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == hg {
		goto eL
	}
	hh = of
	goto eJ
eK:
	hj = hh
	goto M
bb:
	ou = base.B2i32(y == 0)
	if y == 0 {
		dz = ou
		aR = y
		by = c
		bz = K
		bA = e
		bB = ag
		bC = L
		aD = d
		bD = g
		bE = N
		cn = h
		goto u
	}
	hk = y & 3
	if hk != 0 {
		dz = hk
		aR = y
		by = c
		bz = K
		bA = e
		bB = ag
		bC = L
		aD = d
		bD = g
		bE = N
		cn = h
		goto u
	}
	hl = *(*int32)(unsafe.Add(a, uint32(y)))
	ov = base.B2i32(hl&30 != 2)
	if hl&30 != 2 {
		dz = ov
		aR = y
		by = c
		bz = K
		bA = e
		bB = ag
		bC = L
		aD = d
		bD = g
		bE = N
		cn = h
		goto u
	}
	aC = base.B2i32(e == 0)
	goto bc
bd:
	hm = ow
	goto be
bf:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(g == 9) != 0 {
		goto eM
	}
	eT = ag
eN:
	o0 = m.G1
	if o0 == 0 {
		ak = aC
		al = y
		am = c
		an = K
		ao = e
		R = eT
		ap = L
		S = d
		aq = g
		ar = N
		au = h
		goto d
	}
	eU = eT
	goto bg
eM:
	oy = m.G1
	if oy == 2 {
		goto eO
	}
	dm = y
	eR = c
eP:
	oF = m.G1
	oG = m.G1
	if oG == 2 {
		goto eQ
	}
	ho = 0
eR:
	if base.B2i32(oF == 0)|base.B2i32(ho == 0) != 0 {
		goto eS
	}
	hp = dm
eT:
	oP = m.G1
	if oP == 0 {
		hr = hp
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	oZ = m.G1
	if oZ == 1 {
		k = aC
		l = y
		n = c
		o = K
		p = e
		q = ag
		r = L
		s = d
		t = N
		v = h
		u = 9
		goto a
	}
	eT = hr
	goto eN
eO:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 8
	oC = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(hn)))
	oE = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	dm = oD
	eR = oE
	goto eP
eU:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = 0
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 4
	oV = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = dm
	*(*int32)(unsafe.Add(a, uint32(hq)+4)) = eR
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 8
	hr = 0
	goto N
eQ:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 4
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	ho = oM
	goto eR
eS:
	eS = 1
	m.StepsLeft = b - 1
	oN = Fn8446(m, dm, eR, eS, eS)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == eS {
		goto eU
	}
	hp = oN
	goto eT
bh:
	o2 = m.G1
	if o2 == 2 {
		goto eV
	}
	dn = y
	eV = c
eW:
	o9 = m.G1
	pa = m.G1
	if pa == 2 {
		goto eX
	}
	ht = 0
eY:
	if base.B2i32(o9 == 0)|base.B2i32(ht == 0) != 0 {
		goto eZ
	}
	hu = dn
e0:
	pj = m.G1
	if pj == 0 {
		hw = hu
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	pt = m.G1
	if pt == 1 {
		k = aC
		l = y
		n = c
		o = K
		p = e
		q = eU
		r = L
		s = d
		t = N
		v = h
		u = 10
		goto a
	}
	eW = hw
	goto bi
eV:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 8
	o6 = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = *(*int32)(unsafe.Add(a, uint32(hs)))
	o8 = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	dn = o7
	eV = o8
	goto eW
e1:
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = 0
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 4
	pp = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = dn
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = eV
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 8
	hw = 0
	goto O
eX:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ht = pg
	goto eY
eZ:
	do = 1
	m.StepsLeft = b - 1
	ph = Fn8429(m, dn, eV, do, do, do)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == do {
		goto e1
	}
	hu = ph
	goto e0
bk:
	m.StepsLeft = b - 1
	Fn3907(m, 16881001, 0)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		k = eX
		l = eY
		n = c
		o = eZ
		p = e
		q = e0
		r = e1
		s = d
		t = e2
		v = h
		u = 11
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	pz = m.G0
	e3 = pz - 16
	m.G0 = e3
	hy = *(*int32)(unsafe.Add(a, _consts[72]))
	if hy != 0 {
		goto e2
	}
	hz = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = hz
	pA = *(*int32)(unsafe.Add(a, uint32(hz+28)))
	pB = *(*int32)(unsafe.Add(a, uint32(pA+12)))
	hA = pB
e3:
	id = *(*int64)(unsafe.Add(a, uint32(hA+8)))
	m.G0 = e3 + 16
	hB = base.B2i32(base.B2i32(a3 == id) == 0)
	if base.B2i32(a3 == id) == 0 {
		fj = hB
		bX = dp
		bY = c
		bZ = dq
		b0 = e
		aU = dr
		aV = ds
		aE = d
		b1 = g
		b2 = dt
		cq = a3
		goto E
	}
	dL = hB
	b3 = dp
	aW = c
	b4 = dq
	b5 = e
	b6 = dr
	aX = ds
	aY = d
	b7 = g
	b8 = dt
	cr = a3
	goto w
e2:
	hA = hy
	goto e3
bq:
	pD = m.G0
	e4 = pD - 16
	m.G0 = e4
	hD = *(*int32)(unsafe.Add(a, _consts[72]))
	if hD != 0 {
		goto e4
	}
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = hE
	pE = *(*int32)(unsafe.Add(a, uint32(hE+28)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE+12)))
	hF = pF
e5:
	ie = *(*int64)(unsafe.Add(a, uint32(hF+8)))
	m.G0 = e4 + 16
	hG = base.B2i32(base.B2i32(a4 == ie) == 0)
	if base.B2i32(a4 == ie) == 0 {
		e5 = hG
		e6 = du
		bF = c
		bG = dv
		bH = e
		bI = dw
		aS = dx
		ah = d
		bJ = g
		bK = dy
		co = a4
		goto D
	}
	bM = hG
	bN = du
	bO = c
	bP = dv
	bQ = e
	dD = dw
	bR = dx
	aT = d
	bS = g
	bT = dy
	cp = a4
	goto v
e4:
	hF = hD
	goto e5
br:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aR
	pH = *(*int32)(unsafe.Add(a, _consts[4]))
	dA = pH
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3887(m, dA, 16877523, aD)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		k = dA
		l = aR
		n = by
		o = bz
		p = bA
		q = bB
		r = bC
		s = aD
		t = bE
		v = cn
		u = 12
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 2
	pM = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	dB = pM
	bL = ah + 8
	goto bx
by:
	m.StepsLeft = b - 1
	pO = Fn6593(m, aS, dB, bL)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		k = dB
		l = bL
		n = bF
		o = bG
		p = bH
		q = bI
		r = aS
		s = ah
		t = bK
		v = co
		u = 13
		goto a
	}
	dC = pO
	goto bz
bA:
	hH = base.B2i32(dC == 0)
	if dC == 0 {
		hJ = hH
		e7 = bL
		dE = bF
		e8 = bG
		e9 = bH
		fa = bI
		dF = aS
		dG = ah
		fb = bJ
		fc = bK
		fJ = co
		goto bD
	}
	hI = hH
	goto bB
bC:
	pS = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	ak = bM
	al = bN
	am = bO
	an = bP
	ao = bQ
	R = pS
	ap = bR
	S = aT
	aq = bS
	ar = bT
	au = cp
	goto d
bE:
	pU = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	dH = pU
	goto bF
bG:
	fd = 0
	pW = m.G1
	if pW == 2 {
		goto e6
	}
	dI = dF
	fe = dE
	ff = dH
	hK = fd
	hL = fd
e7:
	p6 = m.G1
	if p6 == 2 {
		goto e8
	}
	fg = fd
e9:
	qd = m.G1
	if qd == 0 {
		goto fa
	}
	bV = hK
	fh = hL
fb:
	qg = m.G1
	hN = 0
	if base.B2i32(qg == hN)|base.B2i32(fg == hN) != 0 {
		goto fc
	}
	fi = dI
fd:
	qj = m.G1
	if qj == 0 {
		goto fe
	}
ff:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(fg == 1) != 0 {
		goto fg
	}
fh:
	qn = m.G1
	if qn == 0 {
		goto fi
	}
fj:
	qx = m.G1
	if qx == 1 {
		k = dH
		l = e7
		n = dE
		o = e8
		p = e9
		q = fa
		r = dF
		s = dG
		t = fc
		v = fJ
		u = 14
		goto a
	}
	goto bH
e6:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 20
	p0 = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(p0)))
	p1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	p2 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	p3 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	p4 = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	p5 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dI = p1
	fe = p5
	ff = p2
	hK = p3
	hL = p4
	goto e7
P:
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = hQ
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 4
	qt = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = hP
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = fh
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 20
	goto fj
e8:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 4
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	fg = qc
	goto e9
fa:
	qe = m.G0
	hM = qe - 16
	m.G0 = hM
	qf = *(*int32)(unsafe.Add(a, _consts[73]))
	bV = hM
	fh = qf
	goto fb
fc:
	m.StepsLeft = b - 1
	qh = Fn8319(m, dI)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == 1 {
		hP = dI
		hQ = 0
		goto P
	}
	fi = qh
	goto fd
fe:
	m.StepsLeft = b - 1
	qk = Fn7820(m, fe)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = qk
	*(*int32)(unsafe.Add(a, uint32(bV))) = fi
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn6564(m, fh, ff, 16951145, bV)
	a = m.M
	b = m.StepsLeft
	hO = 1
	qm = m.G1
	if qm == hO {
		hP = fi
		hQ = hO
		goto P
	}
	goto fh
fi:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 2
	dJ = aE + 8
	goto bK
bL:
	m.StepsLeft = b - 1
	qB = Fn6593(m, aV, aU, dJ)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		k = dJ
		l = bX
		n = bY
		o = bZ
		p = b0
		q = aU
		r = aV
		s = aE
		t = b2
		v = cq
		u = 15
		goto a
	}
	dK = qB
	goto bM
bN:
	hR = base.B2i32(dK == 0)
	if dK == 0 {
		hZ = hR
		fq = bX
		cd = bY
		fr = bZ
		fs = b0
		ft = aU
		ce = aV
		cf = aE
		fu = b1
		fv = b2
		fK = cq
		goto bU
	}
	hS = hR
	goto bO
bP:
	dM = dL
	goto bQ
bR:
	hT = 0
	qG = m.G1
	if qG == 2 {
		goto fk
	}
	fk = dM
	ai = aX
	dO = aW
	hU = hT
fl:
	qP = m.G1
	if qP == 2 {
		goto fm
	}
	aZ = hT
fn:
	qW = m.G1
	if qW == 0 {
		goto fo
	}
	fl = fk
	aj = hU
fp:
	qZ = m.G1
	if qZ == 0 {
		goto fq
	}
	b9 = fl
fr:
	q2 = m.G1
	if b9 != 0 {
		goto fs
	}
	hW = 1
ft:
	if hW != 0 {
		goto fu
	}
	fn = b9
fv:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(aZ == 2) != 0 {
		goto fw
	}
	dQ = fn
fx:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(aZ == 3) != 0 {
		goto fy
	}
	fo = ai
fz:
	rg = m.G1
	if rg == 0 {
		goto fA
	}
	fp = dQ
fB:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(aZ == 4) != 0 {
		goto fC
	}
r:
	rj = m.G1
	if rj == 0 {
		goto fD
	}
Q:
	rt = m.G1
	if rt == 1 {
		k = dM
		l = b3
		n = aW
		o = b4
		p = b5
		q = b6
		r = aX
		s = aY
		t = b8
		v = cr
		u = 16
		goto a
	}
	goto bS
fk:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 16
	qK = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(qK)))
	qL = *(*int32)(unsafe.Add(a, uint32(dN)))
	qM = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	qN = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	qO = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	fk = qL
	ai = qO
	dO = qM
	hU = qN
	goto fl
j:
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = cc
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 4
	rp = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = ca
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = aj
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs + 16
	goto Q
fm:
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS - 4
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	aZ = qV
	goto fn
fo:
	qX = m.G0
	hV = qX - 32
	m.G0 = hV
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+1)))
	fl = base.B2i32(qY&1 == 0)
	aj = hV
	goto fp
fq:
	if fl != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	q0 = Fn3892(m, 1)
	a = m.M
	b = m.StepsLeft
	if q0 == 0 {
		goto r
	}
	q1 = *(*int32)(unsafe.Add(a, _consts[71]))
	b9 = base.B2i32(ai != q1)
	goto fr
fs:
	hW = q2
	goto ft
fu:
	q3 = m.G1
	hX = 0
	if base.B2i32(q3 == hX)|base.B2i32(aZ == hX) != 0 {
		goto fE
	}
	dP = b9
fF:
	q6 = m.G1
	if q6 == 0 {
		goto fG
	}
fH:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(aZ == 1) != 0 {
		goto fI
	}
fJ:
	q9 = m.G1
	if q9 == 0 {
		goto r
	}
	fn = dP
	goto fv
fE:
	m.StepsLeft = b - 1
	q4 = Fn7564(m, dO)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		ca = b9
		cb = ai
		cc = 0
		goto j
	}
	dP = q4
	goto fF
fG:
	*(*int32)(unsafe.Add(a, uint32(aj))) = dP
	goto fH
fI:
	fm = 1
	m.StepsLeft = b - 1
	Fn3898(m, fm, 16896657, aj)
	a = m.M
	b = m.StepsLeft
	q8 = m.G1
	if q8 == fm {
		ca = dP
		cb = ai
		cc = fm
		goto j
	}
	goto fJ
fw:
	m.StepsLeft = b - 1
	rb = Fn8329(m, ai)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		ca = fn
		cb = ai
		cc = 2
		goto j
	}
	dQ = rb
	goto fx
fy:
	m.StepsLeft = b - 1
	re = Fn7564(m, dO)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		ca = dQ
		cb = ai
		cc = 3
		goto j
	}
	fo = re
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = fo
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = dQ
	fp = aj + 16
	goto fB
fC:
	hY = 1
	m.StepsLeft = b - 1
	Fn3898(m, hY, 16896687, fp)
	a = m.M
	b = m.StepsLeft
	ri = m.G1
	if ri == hY {
		ca = fp
		cb = fo
		cc = 4
		goto j
	}
	goto r
fD:
	m.G0 = aj + 32
	goto Q
bT:
	m.G0 = S + 32
	m.StepsLeft = b
	return R
bV:
	dS = hZ
	goto bW
bX:
	h0 = 0
	rx = m.G1
	if rx == 2 {
		goto fK
	}
	fw = dS
	as = ce
	dU = cd
	h1 = h0
fL:
	rG = m.G1
	if rG == 2 {
		goto fM
	}
	a0 = h0
fN:
	rN = m.G1
	if rN == 0 {
		goto fO
	}
	fx = fw
	at = h1
fP:
	rQ = m.G1
	if rQ == 0 {
		goto fQ
	}
	cg = fx
fR:
	rT = m.G1
	if cg != 0 {
		goto fS
	}
	h3 = 1
fT:
	if h3 != 0 {
		goto fU
	}
	fz = cg
fV:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(a0 == 2) != 0 {
		goto fW
	}
	dW = fz
fX:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(a0 == 3) != 0 {
		goto fY
	}
	fA = as
fZ:
	r7 = m.G1
	if r7 == 0 {
		goto f0
	}
	fB = dW
f1:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(a0 == 4) != 0 {
		goto f2
	}
s:
	sa = m.G1
	if sa == 0 {
		goto f3
	}
R:
	sk = m.G1
	if sk == 1 {
		k = dS
		l = fq
		n = cd
		o = fr
		p = fs
		q = ft
		r = ce
		s = cf
		t = fv
		v = fK
		u = 17
		goto a
	}
	goto bY
fK:
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 16
	rB = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(rB)))
	rC = *(*int32)(unsafe.Add(a, uint32(dT)))
	rD = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	rE = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	rF = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	fw = rC
	as = rF
	dU = rD
	h1 = rE
	goto fL
k:
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = cj
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 4
	sg = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ch
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = at
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 16
	goto R
fM:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 4
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	a0 = rM
	goto fN
fO:
	rO = m.G0
	h2 = rO - 32
	m.G0 = h2
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+1)))
	fx = base.B2i32(rP&1 == 0)
	at = h2
	goto fP
fQ:
	if fx != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	rR = Fn3892(m, 1)
	a = m.M
	b = m.StepsLeft
	if rR == 0 {
		goto s
	}
	rS = *(*int32)(unsafe.Add(a, _consts[71]))
	cg = base.B2i32(as != rS)
	goto fR
fS:
	h3 = rT
	goto fT
fU:
	rU = m.G1
	h4 = 0
	if base.B2i32(rU == h4)|base.B2i32(a0 == h4) != 0 {
		goto f4
	}
	dV = cg
f5:
	rX = m.G1
	if rX == 0 {
		goto f6
	}
f7:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(a0 == 1) != 0 {
		goto f8
	}
f9:
	r0 = m.G1
	if r0 == 0 {
		goto s
	}
	fz = dV
	goto fV
f4:
	m.StepsLeft = b - 1
	rV = Fn7564(m, dU)
	a = m.M
	b = m.StepsLeft
	rW = m.G1
	if rW == 1 {
		ch = cg
		ci = as
		cj = 0
		goto k
	}
	dV = rV
	goto f5
f6:
	*(*int32)(unsafe.Add(a, uint32(at))) = dV
	goto f7
f8:
	fy = 1
	m.StepsLeft = b - 1
	Fn3898(m, fy, 16896657, at)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == fy {
		ch = dV
		ci = as
		cj = fy
		goto k
	}
	goto f9
fW:
	m.StepsLeft = b - 1
	r2 = Fn8329(m, as)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		ch = fz
		ci = as
		cj = 2
		goto k
	}
	dW = r2
	goto fX
fY:
	m.StepsLeft = b - 1
	r5 = Fn7564(m, dU)
	a = m.M
	b = m.StepsLeft
	r6 = m.G1
	if r6 == 1 {
		ch = dW
		ci = as
		cj = 3
		goto k
	}
	fA = r5
	goto fZ
f0:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = fA
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = dW
	fB = at + 16
	goto f1
f2:
	h5 = 1
	m.StepsLeft = b - 1
	Fn3898(m, h5, 16896687, fB)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == h5 {
		ch = fB
		ci = fA
		cj = 4
		goto k
	}
	goto s
f3:
	m.G0 = at + 32
	goto R
bZ:
	sm = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	fC = sm
	goto b0
b1:
	fD = 0
	so = m.G1
	if so == 2 {
		goto ga
	}
	dY = ce
	fE = cd
	fF = fC
	h6 = fD
	h7 = fD
gb:
	sy = m.G1
	if sy == 2 {
		goto gc
	}
	fG = fD
gd:
	sF = m.G1
	if sF == 0 {
		goto ge
	}
	cl = h6
	fH = h7
gf:
	sI = m.G1
	h9 = 0
	if base.B2i32(sI == h9)|base.B2i32(fG == h9) != 0 {
		goto gg
	}
	fI = dY
gh:
	sL = m.G1
	if sL == 0 {
		goto gi
	}
gj:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(fG == 1) != 0 {
		goto gk
	}
gl:
	sP = m.G1
	if sP == 0 {
		goto gm
	}
gn:
	sZ = m.G1
	if sZ == 1 {
		k = fC
		l = fq
		n = cd
		o = fr
		p = fs
		q = ft
		r = ce
		s = cf
		t = fv
		v = fK
		u = 18
		goto a
	}
	goto b2
ga:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 20
	ss = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(ck)))
	su = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	sv = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	sw = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	sx = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	dY = st
	fE = sx
	fF = su
	h6 = sv
	h7 = sw
	goto gb
S:
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = ic
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU + 4
	sV = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ib
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = fE
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = fF
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = fH
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY + 20
	goto gn
gc:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 4
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	fG = sE
	goto gd
ge:
	sG = m.G0
	h8 = sG - 16
	m.G0 = h8
	sH = *(*int32)(unsafe.Add(a, _consts[73]))
	cl = h8
	fH = sH
	goto gf
gg:
	m.StepsLeft = b - 1
	sJ = Fn8319(m, dY)
	a = m.M
	b = m.StepsLeft
	sK = m.G1
	if sK == 1 {
		ib = dY
		ic = 0
		goto S
	}
	fI = sJ
	goto gh
gi:
	m.StepsLeft = b - 1
	sM = Fn7820(m, fE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = sM
	*(*int32)(unsafe.Add(a, uint32(cl))) = fI
	goto gj
gk:
	m.StepsLeft = b - 1
	Fn6564(m, fH, fF, 16951145, cl)
	a = m.M
	b = m.StepsLeft
	ia = 1
	sO = m.G1
	if sO == ia {
		ib = fI
		ic = ia
		goto S
	}
	goto gl
gm:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	base.Wasm_trap_unreachable()
	for {
	}
}
