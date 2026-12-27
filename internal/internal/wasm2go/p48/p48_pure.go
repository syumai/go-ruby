package p48

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p38"
	"unsafe"
)

func Fn2134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, pO, pP, pQ, pR, pS, U, pT, pU, pV, pW, pX, pY, pZ, p0, p1 int32
	var p2, D, e, b, hR, hS, hT, hU, hV, hW, hX, p3, p4, p5, p6, p7 int32
	var p8, p9, g, qa, Y, a0, P, eQ, hY, hZ, qb, h0, qc, qd, h1, qe int32
	var qf, qg, qh, h2, qi, qj, qk, ql, qm, qn, qo, qp, a1, a2, qq, h3 int32
	var qr, qs, qt, h4, J, E, K, d, y, f, x, qu, bR, qv, h5, qw int32
	var h6, h7, qx, qy, qz, qA, qB, db, qC, qD, qE, qF, az, eR, a3, eS int32
	var qG, qH, qI, qJ, qK, qL, qM, qN, h8, qO, qP, h9, qQ, qR, qS, qT int32
	var qU, qV, qW, qX, qY, dc, qZ, q0, q1, q2, q3, q4, ia, q5, ib, ic int32
	var id, ie, ig, q6, ih, dd, q7, bS, q8, ii, q9, ij, ra, rb, rc, rd int32
	var re, de, rf, rg, rh, ri, aA, eT, a4, eU, rj, rk, rl, rm, rn, ro int32
	var rp, rq, ik, rr, rs, il, rt, ru, rv, rw, rx, ry, rz, rA, rB, df int32
	var rC, rD, rE, im, rF, rG, rH, in, rI, io, ip, iq, ir, is, rJ, it int32
	var dg, rK, bT, rL, iu, rM, iv, rN, rO, rP, rQ, rR, dh, rS, rT, rU int32
	var rV, aB, eV, a5, eW, rW, rX, rY, rZ, r0, r1, r2, r3, iw, r4, r5 int32
	var ix, r6, r7, r8, r9, sa, sb, sc, sd, se, di, sf, sg, sh, si, sj int32
	var sk, sl, eX, sm, iy, iz, iA, iB, iC, sn, iD, dj, so, sp, bU, dk int32
	var sq, iE, sr, iF, ss, st, su, sv, sw, dl, sx, sy, sz, sA, aC, eY int32
	var a6, eZ, sB, sC, sD, sE, sF, sG, sH, sI, iG, sJ, sK, iH, sL, sM int32
	var sN, sO, sP, sQ, sR, sS, sT, dm, sU, sV, sW, sX, sY, sZ, s0, dn int32
	var e0, s1, s2, s3, s4, s5, s6, bV, s7, s8, s9, ta, tb, iI, e1, a7 int32
	var e2, ar, tc, td, te, tf, tg, th, ti, e3, tj, tk, do, iJ, tl, dp int32
	var dq, bW, bX, iK, iL, tm, tn, e4, e5, to, iM, iN, e6, iO, tp, iP int32
	var iQ, tq, dr, e7, ai, ds, e8, tr, ts, iR, e9, tt, tu, tv, tw, tx int32
	var a8, ty, tz, tA, tB, tC, tD, aD, af, fa, dt, iS, iT, tE, tF, tG int32
	var tH, tI, tJ, tK, fb, tL, tM, iU, bY, Z, tN, iV, tO, iW, tP, tQ int32
	var fc, tR, iX, iY, tS, fd, tT, tU, iZ, i0, fe, ff, tV, i1, tW, tX int32
	var tY, tZ, t0, t1, t2, t3, i2, i3, i4, t4, t5, t6, t7, t8, t9, a9 int32
	var ua, ub, uc, ud, ue, uf, fg, ug, fh, uh, ui, uj, uk, ul, ba, um int32
	var un, uo, up, uq, ur, aE, ag, fi, du, i5, i6, us, ut, uu, uv, uw int32
	var ux, uy, fj, uz, uA, i7, bZ, aa, uB, i8, uC, i9, uD, uE, fk, uF int32
	var ja, jb, uG, fl, uH, uI, jc, jd, fm, fn, uJ, je, uK, uL, uM, uN int32
	var uO, uP, uQ, uR, jf, jg, jh, uS, uT, uU, uV, uW, uX, bb, uY, uZ int32
	var u0, ji, u1, u2, u3, u4, u5, u6, jj, jk, u7, u8, u9, va, vb, vc int32
	var b0, vd, ve, vf, jl, vg, fo, vh, jm, dv, vi, vj, jn, jo, dw, b1 int32
	var bc, b2, vk, jp, vl, jq, vm, vn, vo, vp, vq, fp, vr, vs, aF, dx int32
	var vt, vu, vv, vw, vx, vy, vz, jr, vA, vB, js, jt, vC, ju, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL, vM, fq, vN, vO, vP, vQ, vR, dy, jv int32
	var vS, jw, jx, jy, aG, jz, dz, vT, vU, dA, jA, vV, jB, vW, vX, vY int32
	var vZ, v0, fr, v1, v2, aH, dB, v3, v4, v5, v6, v7, v8, v9, jC, wa int32
	var wb, jD, jE, wc, jF, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, fs int32
	var wn, wo, wp, wq, wr, ws, jG, jH, jI, as, jJ, jK, bd, dC, wt, wu int32
	var b3, aj, wv, jL, ww, jM, wx, wy, wz, wA, wB, ft, wC, wD, wE, be int32
	var fu, fv, wF, wG, wH, wI, wJ, wK, wL, wM, jN, jO, wN, wO, jP, wP int32
	var wQ, wR, wS, wT, wU, wV, wW, fw, wX, wY, wZ, w0, w1, w2, jQ, w3 int32
	var jR, jS, jT, jU, dD, w4, w5, dE, w6, jV, w7, b4, w8, jW, w9, jX int32
	var xa, xb, xc, xd, xe, fx, xf, xg, xh, bf, fy, fz, xi, xj, xk, xl int32
	var xm, xn, xo, xp, jY, jZ, xq, xr, j0, xs, xt, xu, xv, xw, xx, xy int32
	var xz, fA, xA, xB, xC, xD, xE, xF, j1, xG, j2, xH, j3, j4, b5, b6 int32
	var xI, j5, j6, fB, j7, j8, xJ, dF, j9, fC, ka, fD, xK, b7, b8, xL int32
	var kb, xM, xN, xO, fE, xP, kc, xQ, xR, xS, xT, xU, xV, xW, xX, xY int32
	var kd, b9, dG, dH, dI, xZ, ca, x0, ke, x1, kf, x2, x3, x4, x5, x6 int32
	var fF, x7, x8, x9, bg, fG, fH, ya, yb, yc, yd, ye, yf, yg, yh, kg int32
	var kh, yi, yj, ki, yk, yl, ym, yn, yo, yp, yq, yr, fI, ys, yt, yu int32
	var yv, yw, yx, kj, yy, kk, yz, kl, km, kn, fJ, yA, dJ, yB, ko, kp int32
	var fK, ak, ah, fL, fM, aI, yC, fN, yD, aJ, kq, yE, fO, kr, yF, fP int32
	var al, cb, cc, yG, ks, yH, kt, yI, yJ, yK, yL, yM, dK, yN, yO, yP int32
	var yQ, aK, fQ, bh, fR, yR, yS, yT, yU, yV, yW, yX, yY, ku, yZ, y0 int32
	var kv, y1, y2, y3, y4, y5, y6, y7, y8, y9, dL, za, zb, zc, zd, ze int32
	var zf, kw, kx, ky, zg, kz, kA, kB, kC, kD, fS, fT, zh, kE, kF, kG int32
	var kH, kI, v, w, kJ, F, G, zi, kK, fU, cd, zj, ce, zk, kL, zl int32
	var kM, kN, zm, zn, zo, zp, zq, dM, zr, zs, zt, zu, aL, fV, bi, fW int32
	var zv, zw, zx, zy, zz, zA, zB, zC, kO, zD, zE, kP, zF, zG, zH, zI int32
	var zJ, zK, zL, zM, zN, dN, zO, zP, zQ, zR, zS, zT, kQ, zU, kR, zV int32
	var bj, zW, dO, zX, cf, zY, kS, zZ, z0, z1, dP, z2, z3, kT, fX, z4 int32
	var dQ, z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, kU, Ag, Ah, Ai int32
	var Aj, kV, Ak, kW, kX, kY, Al, kZ, k0, k1, k2, fY, Am, An, k3, k4 int32
	var ab, am, Ao, cg, ch, Ap, k5, Aq, k6, Ar, As, At, Au, Av, fZ, Aw int32
	var Ax, Ay, bk, f0, f1, Az, AA, AB, AC, AD, AE, AF, AG, k7, k8, AH int32
	var AI, k9, AJ, AK, AL, AM, AN, AO, AP, AQ, f2, AR, AS, AT, AU, AV int32
	var AW, la, AX, lb, AY, lc, dR, AZ, ci, A0, ld, A1, le, A2, A3, A4 int32
	var A5, A6, dS, A7, A8, A9, Ba, aM, f3, bl, f4, Bb, Bc, Bd, Be, Bf int32
	var Bg, Bh, Bi, lf, Bj, Bk, lg, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt int32
	var dT, Bu, Bv, Bw, Bx, By, Bz, BA, f5, BB, lh, li, bm, BC, lj, lk int32
	var BD, ll, cj, BE, lm, BF, BG, BH, BI, BJ, ck, BK, BL, BM, at, dU int32
	var bn, BN, BO, BP, BQ, BR, BS, BT, ln, BU, BV, lo, lp, BW, lq, BX int32
	var BY, BZ, B0, B1, B2, B3, B4, B5, B6, cl, B7, B8, B9, Ca, Cb, cm int32
	var Cc, lr, ls, Cd, Ce, Cf, Cg, Ch, cn, Ci, Cj, Ck, au, dV, bo, Cl int32
	var Cm, Cn, Co, Cp, Cq, Cr, lt, Cs, Ct, lu, lv, Cu, lw, Cv, Cw, Cx int32
	var Cy, Cz, CA, CB, CC, CD, CE, co, CF, CG, CH, CI, CJ, lx, cp, dW int32
	var CK, cq, CL, ly, CM, lz, CN, CO, CP, CQ, CR, dX, CS, CT, CU, CV int32
	var aN, f6, bp, f7, CW, CX, CY, CZ, C0, C1, C2, C3, lA, C4, C5, lB int32
	var C6, C7, C8, C9, Da, Db, Dc, Dd, De, dY, Df, Dg, Dh, Di, Dj, Dk int32
	var Dl, f8, Dm, lC, lD, bq, f9, Dn, lE, lF, lG, lH, lI, dZ, ga, gb int32
	var Do, lJ, lK, gc, av, cr, Dp, cs, Dq, lL, Dr, lM, lN, Ds, Dt, Du int32
	var Dv, Dw, d0, Dx, Dy, Dz, DA, aO, gd, br, ge, DB, DC, DD, DE, DF int32
	var DG, DH, DI, lO, DJ, DK, lP, DL, DM, DN, DO, DP, DQ, DR, DS, DT int32
	var d1, DU, DV, DW, DX, DY, DZ, D0, lQ, lR, lS, bs, gf, D1, D2, lT int32
	var D3, lU, D4, lV, lW, lX, lY, lZ, z, H, I, A, D5, l3, l4, gg int32
	var ct, cu, cv, cw, cx, cy, D6, l5, l6, gh, l7, l8, bt, aP, aQ, aR int32
	var aS, aT, D7, d2, D8, l9, D9, ma, Ea, Eb, Ec, Ed, Ee, gi, Ef, Eg int32
	var Eh, bu, gj, gk, Ei, Ej, Ek, El, Em, En, Eo, Ep, mb, mc, Eq, Er int32
	var md, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, gl, EA, EB, EC, ED, EE, EF int32
	var EG, EH, cz, cA, cB, cC, cD, cE, EI, EJ, EK, Q, me, d3, gm, gn int32
	var an, EL, cF, EM, mf, EN, mg, EO, EP, EQ, ER, ES, gp, ET, EU, EV int32
	var bv, gq, gr, EW, EX, EY, EZ, E0, E1, E2, E3, mh, mi, E4, E5, mj int32
	var E6, E7, E8, E9, Fa, Fb, Fc, Fd, gs, Fe, Ff, Fg, Fh, Fi, Fj, mk int32
	var Fk, ml, Fl, mm, mn, mo, mp, Fm, Fn, gt, mq, d4, gu, aU, V, Fo int32
	var gv, Fp, Fq, Fr, d5, d6, Fs, mr, Ft, Fu, ms, Fv, Fw, d7, Fx, Fy int32
	var d8, mt, Fz, d9, bw, FA, FB, ea, FC, FD, FE, gw, FF, FG, mu, FH int32
	var FI, mv, mw, mx, my, gx, FJ, FK, eb, FL, FM, gy, gz, gA, FN, FO int32
	var mz, mA, mB, mC, gB, FP, ec, gC, FQ, mD, mE, aV, cG, ed, FR, mF int32
	var mG, bx, FS, FT, FU, by, FV, cH, FW, mH, FX, mI, FY, FZ, F0, F1 int32
	var F2, gD, F3, F4, F5, bz, gE, gF, F6, F7, F8, F9, Ga, Gb, Gc, Gd int32
	var mJ, mK, Ge, Gf, mL, Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, gG, Go, Gp int32
	var Gq, Gr, Gs, Gt, Gu, mM, mN, gH, Gv, mO, mP, mQ, mR, mS, gI, mT int32
	var mU, Gw, mV, mW, ee, ef, gJ, Gx, Gy, mX, mY, Gz, GA, GB, eg, gK int32
	var GC, mZ, GD, m0, GE, GF, GG, GH, GI, gL, GJ, GK, GL, bA, gM, gN int32
	var GM, GN, GO, GP, GQ, GR, GS, GT, m1, m2, GU, GV, m3, GW, GX, GY int32
	var GZ, G3, G4, G5, G6, gO, G7, G8, G9, Ha, Hb, Hc, Hd, He, R, m4 int32
	var eh, gP, ei, ao, Hf, cI, Hg, m5, Hh, m6, Hi, Hj, Hk, Hl, Hm, gQ int32
	var Hn, Ho, Hp, bB, gR, gS, Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx, m7, m8 int32
	var Hy, Hz, m9, HA, HB, HC, HD, HE, HF, HG, HH, gT, HI, HJ, HK, HL int32
	var HM, HN, na, HO, nb, HP, nc, nd, ne, nf, HQ, HR, ng, nh, ej, W int32
	var aW, HS, ni, HT, nj, HU, ek, cJ, HV, nk, HW, HX, nl, HY, HZ, el int32
	var H0, H1, em, H2, bC, en, H3, H4, eo, H5, H6, H7, gU, H8, H9, Ia int32
	var Ib, Ic, nm, nn, no, Id, Ie, ep, If, Ig, gV, gW, Ih, Ii, np, nq int32
	var nr, cK, Ij, Ik, eq, ns, nt, cL, Il, gX, gY, Im, In, Io, bD, Ip int32
	var cM, Iq, nu, Ir, nv, Is, It, Iu, Iv, Iw, gZ, Ix, Iy, Iz, bE, g0 int32
	var g1, IA, IB, IC, ID, IE, IF, IG, IH, nw, nx, II, IJ, ny, IK, IL int32
	var IM, IN, IO, IP, IQ, IR, g2, IS, IT, IU, IV, IW, IX, IY, nz, IZ int32
	var nA, nB, I0, nC, nD, g3, cN, I1, I2, nE, I3, I4, I5, er, g4, I6 int32
	var nF, I7, nG, I8, I9, Ja, Jb, Jc, g5, Jd, Je, Jf, bF, g6, g7, Jg int32
	var Jh, Ji, Jj, Jk, Jl, Jm, Jn, nH, nI, Jo, Jp, nJ, Jq, Jr, Js, Jt int32
	var Ju, Jv, Jw, Jx, g8, Jy, Jz, JA, JB, JC, JD, JE, JF, nK, g9, ha int32
	var hb, nL, nM, es, nN, et, nO, JG, hc, JH, JI, L, N, O, JJ, h int32
	var i, j, k, l, n, o, p, q, r, s, JK, JL, JM, JN, JO, JP int32
	var X, JQ, JR, JS int32
	var nP, JT, JU, nQ, nR, nS, cO, S, T, nT, nU, JV, cP, hd, JW, JX int64
	var nV, nW, nX, nY, nZ, n0, n1, JY, cQ, he, JZ, J0, n2, n3, n4, n5 int64
	var n6, n7, n8, J1, cR, hf, J2, J3, n9, oa, ob, hg, bG, J4, oc, eu int64
	var J5, J6, hh, hi, od, ev, hj, bH, hk, aw, oe, of, J7, J8, J9, Ka int64
	var og, Kb, Kc, Kd, oh, bI, bJ, Ke, oi, oj, Kf, ew, Kg, ok, ol, Kh int64
	var ex, om, on, oo, op, aX, ey, oq, or, os, ez, ot, ou, bK, eA, ov int64
	var ow, ox, cS, cT, oy, hl, oz, oA, Ki, eB, hm, Kj, oB, hn, Kk, oC int64
	var oD, oE, oF, bL, eC, oG, oH, oI, ho, eD, eE, Kl, oJ, oK, cU, cV int64
	var Km, oL, oM, oN, oO, hp, hq, hr, hs, oP, oQ, Kn, cW, cX, Ko, Kp int64
	var oR, ht, hu, Kq, oS, oT, eF, eG, oU, oV, oW, ac, ad, oX, oY, aY int64
	var eH, oZ, o0, o1, o2, o3, o4, Kr, cY, cZ, Ks, Kt, o5, bM, bN, o6 int64
	var Ku, Kv, o7, o8, Kw, o9, pa, hv, hw, Kx, pb, Ky, Kz, pc, pd, KA int64
	var pe, pf, hx, hy, KB, pg, ph, pi, pj, KC, c0, c1, KD, KE, pk, eI int64
	var eJ, hz, hA, hB, hC, pl, pm, KF, c2, c3, KG, KH, pn, hD, hE, B int64
	var C, c4, c5, bO, aZ, po, KI, c6, pp, c7, c8, pq, ap, pr, KJ, ax int64
	var ps, hF, pt, eK, hG, hH, eL, pu, KK, bP, pv, pw, px, KL, py, pz int64
	var eM, KM, c9, pA, pB, aq, pC, KN, ay, pD, hI, pE, eN, hJ, hK, eO int64
	var pF, KO, bQ, pG, hL, KP, pH, pI, eP, KQ, da, pJ, pK, pL, t, u int64
	var hM, hN, hO, hP, hQ, pM, pN, KR float64
	_, _, _, _, _ = tp, FG, FH, H9, Ib
	ae = 0
	nP = 0
	pO = m.G1
	if pO == 2 {
		goto af
	}
	D = l0
	e = l1
	b = l2
	hR = ae
	hS = ae
	hT = ae
	hU = ae
	hV = ae
	hW = ae
	hX = ae
	nQ = nP
	nR = nP
ag:
	p3 = m.G1
	if p3 == 2 {
		goto ah
	}
	g = ae
ai:
	qa = m.G1
	if qa == 0 {
		goto aj
	}
	J = hR
	E = hS
	K = hT
	d = hU
	y = hV
	f = hW
	x = hX
	S = nQ
	T = nR
ak:
	qu = m.G1
	if qu == 0 {
		goto al
	}
	bR = D
	cP = S
	hd = T
am:
	qv = m.G1
	if bR != 0 {
		goto an
	}
	h5 = 1
ao:
	if h5 != 0 {
		goto ap
	}
aq:
	q4 = m.G1
	if q4 == 0 {
		goto ar
	}
	ic = bR
	id = J
	nW = cP
as:
	ie = ic
	ig = id
	nX = nW
at:
	q6 = m.G1
	if q6 == 0 {
		goto au
	}
	ih = ie
	dd = ig
	nY = nX
	nZ = hd
av:
	q7 = m.G1
	if q7 == 0 {
		goto aw
	}
	bS = ih
	cQ = nY
	he = nZ
ax:
	q8 = m.G1
	if bS != 0 {
		goto ay
	}
	ii = 1
az:
	if ii != 0 {
		goto aA
	}
aB:
	rH = m.G1
	if rH == 0 {
		goto aC
	}
	ip = bS
	iq = dd
	n3 = cQ
aD:
	ir = ip
	is = iq
	n4 = n3
aE:
	rJ = m.G1
	if rJ == 0 {
		goto aF
	}
	it = ir
	dg = is
	n5 = n4
	n6 = he
aG:
	rK = m.G1
	if rK == 0 {
		goto aH
	}
	bT = it
	cR = n5
	hf = n6
aI:
	rL = m.G1
	if bT != 0 {
		goto aJ
	}
	iu = 1
aK:
	if iu != 0 {
		goto aL
	}
aM:
	sk = m.G1
	if sk == 0 {
		goto aN
	}
	iz = bT
	iA = dg
	oa = cR
aO:
	iB = iz
	iC = iA
	ob = oa
aP:
	sn = m.G1
	if sn == 0 {
		goto aQ
	}
	iD = iB
	dj = iC
	hg = ob
	bG = hf
aR:
	so = m.G1
	if so == 0 {
		goto aS
	}
	bU = iD
	dk = dj
	eu = hg
aT:
	sq = m.G1
	if dk != 0 {
		goto aU
	}
	iE = 1
aV:
	if iE != 0 {
		goto aW
	}
aX:
	sZ = m.G1
	if sZ == 0 {
		goto aY
	}
	dn = bU
	e0 = dk
	hh = eu
	hi = bG
aZ:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(g == 4) != 0 {
		goto a0
	}
	fo = dn
a1:
	vh = m.G1
	if vh == 0 {
		goto a2
	}
	jm = fo
	dv = e0
	bI = hh
	bJ = hi
a3:
	vi = m.G1
	if vi == 0 {
		goto a4
	}
	dw = jm
	b1 = dv
	bc = E
	b2 = K
a5:
	vk = m.G1
	if b1 != 0 {
		goto a6
	}
	jp = 1
a7:
	if jp != 0 {
		goto a8
	}
	aG = dw
	jz = b1
	dz = b2
a9:
	vT = m.G1
	vU = m.G1
	if vU != 0 {
		goto ba
	}
	dA = base.B2i32(dz&255 != 46)
bb:
	if dA != 0 {
		goto bc
	}
	jA = 1
bd:
	if jA != 0 {
		goto be
	}
bf:
	wr = m.G1
	if wr == 0 {
		goto bg
	}
	jG = aG
	jH = dA
	jI = dz
bh:
	as = jG
	jJ = jH
	jK = bc
	bd = jI
	dC = y
	om = bI
	on = bJ
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wt = m.G1
	if wt == 0 {
		goto bj
	}
	b3 = jJ
	aj = jK
	aX = om
	ey = on
bk:
	wv = m.G1
	if b3 != 0 {
		goto bl
	}
	jL = 1
bm:
	if jL != 0 {
		goto bn
	}
bo:
	w2 = m.G1
	if w2 == 0 {
		goto bp
	}
	jS = b3
	jT = dC
	os = ey
bq:
	jU = jS
	dD = jT
	ez = os
br:
	w4 = m.G1
	if w4 == 0 {
		goto bs
	}
	dE = jU
bt:
	w6 = m.G1
	if w6 == 0 {
		goto bu
	}
	b4 = dE
	bK = aX
	eA = ez
bv:
	w8 = m.G1
	if b4 != 0 {
		goto bw
	}
	jW = 1
bx:
	if jW != 0 {
		goto by
	}
bz:
	xF = m.G1
	if xF == 0 {
		goto bA
	}
	j3 = b4
	j4 = aj
	ox = eA
bB:
	b5 = j3
	b6 = j4
	cS = bK
	cT = ox
i:
	xI = m.G1
	if xI == 0 {
		goto bC
	}
	j7 = as
	j8 = bd
bD:
	xJ = m.G1
	if xJ == 0 {
		L = e
		N = d
		O = f
		goto c
	}
	dF = j7
	j9 = b5
	fC = b6
	ka = j8
	fD = dD
	oy = cS
	hl = cT
bE:
	xK = m.G1
	if xK == 0 {
		goto bF
	}
	b7 = j9
	b8 = ka
	eB = oy
	hm = hl
bG:
	xL = m.G1
	if b7 != 0 {
		goto bH
	}
	kb = 1
bI:
	if kb != 0 {
		goto bJ
	}
	kc = b7
	hn = eB
bK:
	xQ = m.G1
	if xQ == 0 {
		goto bL
	}
	kd = dF
	b9 = kc
	dG = fC
	dH = b8
	dI = fD
	oC = hn
	oD = hm
bM:
	xZ = m.G1
	if xZ == 0 {
		goto bN
	}
	ca = kd
	bL = oC
	eC = oD
bO:
	x0 = m.G1
	if ca != 0 {
		goto bP
	}
	ke = 1
bQ:
	if ke != 0 {
		goto bR
	}
bS:
	yx = m.G1
	if yx == 0 {
		goto bT
	}
	kl = ca
	km = dG
	oI = eC
bU:
	kn = kl
	fJ = km
	ho = oI
bV:
	yA = m.G1
	if yA != 0 {
		goto bW
	}
	dJ = base.B2i32(d == 0)
bX:
	yB = m.G1
	if yB == 0 {
		goto bY
	}
	ko = b9
	kp = fJ
bZ:
	fK = dJ
	ak = ko
	ah = kp
	fL = dH
	fM = dI
	aI = x
	eD = bL
	eE = ho
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yC = m.G1
	if yC != 0 {
		goto b0
	}
	fN = 0
b1:
	yD = m.G1
	if yD == 0 {
		goto b2
	}
	al = fN
	cb = fL
	cc = fM
	cU = eD
	cV = eE
b3:
	yG = m.G1
	if cc != 0 {
		goto b4
	}
	ks = 1
b5:
	if ks != 0 {
		goto b6
	}
b7:
	zf = m.G1
	if zf == 0 {
		goto b8
	}
	kC = cc
	kD = aI
	oN = cU
	oO = cV
b9:
	fS = kC
	fT = kD
	hp = oN
	hq = oO
ca:
	zh = m.G1
	if zh == 0 {
		goto cb
	}
	kF = ak
	kG = ah
	kH = cb
cc:
	kI = al
	v = kF
	w = kG
	kJ = kH
	F = fS
	G = fT
	hr = hp
	hs = hq
cd:
	zi = m.G1
	if zi == 0 {
		goto ce
	}
	fU = kI
	cd = kJ
cf:
	zj = m.G1
	if zj == 0 {
		goto cg
	}
	ce = fU
	cW = hr
	cX = hs
ch:
	zk = m.G1
	if ce != 0 {
		goto ci
	}
	kL = 1
cj:
	if kL != 0 {
		goto ck
	}
cl:
	zT = m.G1
	if zT == 0 {
		goto cm
	}
	bj = ce
	ht = cW
	hu = cX
cn:
	zW = m.G1
	if zW != 0 {
		goto co
	}
	dO = base.B2i32(31 < bj)
cp:
	zX = m.G1
	if zX == 0 {
		goto cq
	}
	cf = dO
	eF = ht
	eG = hu
cr:
	zY = m.G1
	if cf != 0 {
		goto cs
	}
	kS = 1
ct:
	if kS != 0 {
		goto cu
	}
	fX = bj
cv:
	z4 = m.G1
	if z4 == 0 {
		goto cw
	}
	k2 = fX
	fY = cf
	ac = eF
	ad = eG
cx:
	Am = m.G1
	if Am == 0 {
		goto cy
	}
	ab = k2
	am = fY
cz:
	Ao = m.G1
	if Ao == 0 {
		goto cA
	}
	ch = ab
	aY = ac
	eH = ad
cB:
	Ap = m.G1
	if ch != 0 {
		goto cC
	}
	k5 = 1
cD:
	if k5 != 0 {
		goto cE
	}
cF:
	AW = m.G1
	if AW == 0 {
		goto cG
	}
	lc = ch
	dR = am
	o1 = aY
	o2 = eH
cH:
	AZ = m.G1
	if AZ == 0 {
		goto cI
	}
	ci = lc
	cY = o1
	cZ = o2
cJ:
	A0 = m.G1
	if ci != 0 {
		goto cK
	}
	ld = 1
cL:
	if ld != 0 {
		goto cM
	}
cN:
	Bz = m.G1
	if Bz == 0 {
		goto cO
	}
	li = ci
	bm = dR
	bM = cY
	bN = cZ
cP:
	BC = m.G1
	if BC == 0 {
		goto cQ
	}
	cj = li
cR:
	BE = m.G1
	if base.B2i32(BE == 0)|base.B2i32(g == 16) != 0 {
		goto cS
	}
cT:
	Cb = m.G1
	if Cb != 0 {
		goto cU
	}
	cm = w + 2
cV:
	Cc = m.G1
	if base.B2i32(Cc == 0)|base.B2i32(g == 17) != 0 {
		goto cW
	}
cX:
	CJ = m.G1
	if CJ == 0 {
		goto cY
	}
	lx = cj
	cp = cm
	dW = bm
	pg = bM
	ph = bN
cZ:
	CK = m.G1
	if CK == 0 {
		goto c0
	}
	cq = lx
	c0 = pg
	c1 = ph
c1:
	CL = m.G1
	if cq != 0 {
		goto c2
	}
	ly = 1
c3:
	if ly != 0 {
		goto c4
	}
c5:
	Dk = m.G1
	if Dk == 0 {
		goto c6
	}
	lD = cq
	bq = cp
	f9 = dW
	eI = c0
	eJ = c1
c7:
	Dn = m.G1
	if Dn == 0 {
		goto c8
	}
	dZ = lD
	ga = bq
	gb = f9
	hz = eI
	hA = eJ
c9:
	Do = m.G1
	if Do == 0 {
		goto da
	}
	lK = dZ
db:
	gc = lK
	av = ga
	cr = gb
	hB = hz
	hC = hA
r:
	Dp = m.G1
	if Dp == 0 {
		goto dc
	}
	cs = gc
	c2 = hB
	c3 = hC
dd:
	Dq = m.G1
	if cs != 0 {
		goto de
	}
	lL = 1
df:
	if lL != 0 {
		goto dg
	}
dh:
	DZ = m.G1
	if DZ == 0 {
		goto di
	}
	lS = cs
	bs = av
	gf = cr
	hD = c2
	hE = c3
dj:
	D1 = m.G1
	if D1 == 0 {
		goto dk
	}
	lX = lS
	lY = v
	lZ = bs
dl:
	z = lX
	H = lY
	I = lZ
	A = gf
	B = hD
	C = hE
b:
	D5 = m.G1
	if D5 == 0 {
		goto dm
	}
	ct = z
	cu = H
	cv = I
	cw = A
	cx = F
	cy = G
	c4 = B
	c5 = C
j:
	D6 = m.G1
	if D6 == 0 {
		goto dn
	}
	l7 = cu
	l8 = cv
do:
	bt = ct
	aP = l7
	aQ = l8
	aR = cw
	aS = cx
	aT = cy
	bO = c4
	aZ = c5
e:
	D7 = m.G1
	if D7 == 0 {
		goto dp
	}
	d2 = bt
	c6 = bO
dq:
	D8 = m.G1
	if d2 != 0 {
		goto dr
	}
	l9 = 1
ds:
	if l9 != 0 {
		goto dt
	}
du:
	EF = m.G1
	if EF == 0 {
		goto dv
	}
	cz = d2
	cA = aP
	cB = aQ
	cC = aR
	cD = aS
	cE = aT
	c7 = c6
	c8 = aZ
f:
	EI = m.G1
	if EI == 0 {
		goto dw
	}
	Q = cz
	me = cA
	d3 = cB
	gm = cC
	gn = cD
	an = cE
	pq = c7
	ap = c8
dx:
	EL = m.G1
	if EL == 0 {
		goto dy
	}
	cF = me
	ax = pq
dz:
	EM = m.G1
	if cF != 0 {
		goto dA
	}
	mf = 1
dB:
	if mf != 0 {
		goto dC
	}
dD:
	Fj = m.G1
	if Fj == 0 {
		goto dE
	}
	mm = cF
	mn = d3
dF:
	mo = mm
	mp = mn
dG:
	Fm = m.G1
	if Fm == 0 {
		goto dH
	}
	d4 = mo
	gu = mp
	aU = gm
	V = gn
dI:
	Fo = m.G1
	if Fo == 0 {
		goto dJ
	}
	d5 = d4
	d6 = gu
dK:
	Fs = m.G1
	if base.B2i32(Fs == 0)|base.B2i32(g == 22) != 0 {
		goto dL
	}
	ms = d5
dM:
	Fv = m.G1
	if Fv == 0 {
		goto dN
	}
	d7 = ms
dO:
	Fx = m.G1
	if Fx == 0 {
		goto dP
	}
	d9 = d7
	bw = d6
	eK = ax
dQ:
	FA = m.G1
	if FA == 0 {
		goto dR
	}
	ea = d9
dS:
	FC = m.G1
	if base.B2i32(FC == 0)|base.B2i32(g == 23) != 0 {
		goto dT
	}
	gw = ea
dU:
	FF = m.G1
	if FF == 0 {
		goto dV
	}
	mw = gw
	mx = an
dW:
	my = mw
	gx = mx
dX:
	FJ = m.G1
	if FJ == 0 {
		goto dY
	}
	eb = my
dZ:
	FL = m.G1
	if base.B2i32(FL == 0)|base.B2i32(g == 24) != 0 {
		goto d0
	}
d1:
	gy = eb
	gz = bw
	gA = gx
	hG = eK
s:
	FN = m.G1
	if FN == 0 {
		goto d2
	}
	mA = gy
d3:
	mB = mA
	mC = gz
	gB = gA
	hH = hG
d4:
	FP = m.G1
	if FP == 0 {
		goto d5
	}
	ec = mB
	gC = mC
d6:
	FQ = m.G1
	if FQ == 0 {
		goto d7
	}
	mD = gC
d8:
	mE = ec
	aV = mD
	cG = aU
	ed = gB
	eL = hH
d9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	FR = m.G1
	if FR == 0 {
		goto ea
	}
	bx = mE
eb:
	FS = m.G1
	if base.B2i32(FS == 0)|base.B2i32(g == 25) != 0 {
		goto ec
	}
	by = cG
ed:
	FV = m.G1
	if FV == 0 {
		goto ee
	}
	cH = ed
	bP = eL
ef:
	FW = m.G1
	if cH != 0 {
		goto eg
	}
	mH = 1
eh:
	if mH != 0 {
		goto ei
	}
ej:
	Gt = m.G1
	if Gt == 0 {
		goto ek
	}
	mN = cH
el:
	gH = mN
em:
	Gv = m.G1
	if Gv == 0 {
		goto en
	}
	mQ = bx
	mR = aV
eo:
	mS = mQ
	gI = mR
	mT = by
	mU = gH
	pw = bP
ep:
	Gw = m.G1
	if Gw != 0 {
		goto eq
	}
	mV = gI & 1
er:
	mW = mS
	ee = mV
	ef = mT
	gJ = mU
	px = pw
es:
	Gx = m.G1
	if Gx == 0 {
		goto et
	}
	eg = Q
	gK = mW
	c9 = px
eu:
	GC = m.G1
	if eg != 0 {
		goto ev
	}
	mZ = 1
ew:
	if mZ != 0 {
		goto ex
	}
ey:
	Hc = m.G1
	if Hc == 0 {
		goto ez
	}
	R = eg
	m4 = gK
	eh = ee
	gP = ef
	ei = V
	ao = gJ
	pB = c9
	aq = ap
eA:
	Hf = m.G1
	if Hf == 0 {
		goto eB
	}
	cI = m4
	ay = pB
eC:
	Hg = m.G1
	if cI != 0 {
		goto eD
	}
	m5 = 1
eE:
	if m5 != 0 {
		goto eF
	}
eG:
	HN = m.G1
	if HN == 0 {
		goto eH
	}
	nc = cI
	nd = eh
eI:
	ne = nc
	nf = nd
eJ:
	HQ = m.G1
	if HQ == 0 {
		goto eK
	}
	ej = ne
	W = nf
	aW = gP
eL:
	HS = m.G1
	if HS == 0 {
		goto eM
	}
	ek = ej
	cJ = ei
eN:
	HV = m.G1
	if base.B2i32(HV == 0)|base.B2i32(g == 29) != 0 {
		goto eO
	}
	nl = ek
eP:
	HY = m.G1
	if HY == 0 {
		goto eQ
	}
	el = nl
eR:
	H0 = m.G1
	if H0 == 0 {
		goto eS
	}
	bC = el
	en = cJ
	eN = ay
eT:
	H3 = m.G1
	if H3 == 0 {
		goto eU
	}
	eo = en
eV:
	H5 = m.G1
	if base.B2i32(H5 == 0)|base.B2i32(g == 30) != 0 {
		goto eW
	}
	gU = eo
eX:
	H8 = m.G1
	if H8 == 0 {
		goto eY
	}
	nn = gU
eZ:
	no = nn
e0:
	Id = m.G1
	if Id == 0 {
		goto e1
	}
	ep = no
e2:
	If = m.G1
	if base.B2i32(If == 0)|base.B2i32(g == 31) != 0 {
		goto e3
	}
e4:
	gV = bC
	gW = ep
	hJ = eN
t:
	Ih = m.G1
	if Ih == 0 {
		goto e5
	}
	nq = gV
e6:
	nr = nq
	cK = gW
	hK = hJ
e7:
	Ij = m.G1
	Ik = m.G1
	if Ik != 0 {
		goto e8
	}
	eq = base.B2i32(uint32(W) <= uint32(aW))
e9:
	if eq != 0 {
		goto fa
	}
	ns = 1
fb:
	if ns == 0 {
		g3 = eq
		cN = aW
		hL = hK
		goto u
	}
	nt = eq
	cL = aW
	eO = hK
fc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Il = m.G1
	if Il == 0 {
		goto fd
	}
	gY = nt
fe:
	Im = m.G1
	if base.B2i32(Im == 0)|base.B2i32(g == 32) != 0 {
		goto ff
	}
	bD = cL
fg:
	Ip = m.G1
	if Ip == 0 {
		goto fh
	}
	cM = gY
	bQ = eO
fi:
	Iq = m.G1
	if cM != 0 {
		goto fj
	}
	nu = 1
fk:
	if nu != 0 {
		goto fl
	}
fm:
	IX = m.G1
	if IX == 0 {
		goto fn
	}
	nA = cM
fo:
	nB = nA
fp:
	I0 = m.G1
	if I0 == 0 {
		goto fq
	}
	nD = nB
fr:
	g3 = nD
	cN = bD
	hL = bQ
u:
	I1 = m.G1
	if I1 == 0 {
		goto fs
	}
	er = R
	g4 = g3
	da = hL
ft:
	I6 = m.G1
	if er != 0 {
		goto fu
	}
	nF = 1
fv:
	if nF != 0 {
		goto fw
	}
fx:
	JD = m.G1
	if JD == 0 {
		goto fy
	}
	nK = er
	g9 = e
	ha = b
	hb = g4
	nL = W
	nM = cN
	es = d
	nN = cK
	et = f
	nO = ao
	pK = da
	pL = aq
fz:
	JG = m.G1
	if JG != 0 {
		goto fA
	}
	hc = hb + et
fB:
	JH = m.G1
	if base.B2i32(JH == 0)|base.B2i32(g == 35) != 0 {
		goto fC
	}
fD:
	L = g9
	N = es
	O = et
c:
	JJ = m.G1
	if JJ == 0 {
		goto fE
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 56
	pS = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(pS)))
	pT = *(*int32)(unsafe.Add(a, uint32(U)))
	pU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(U)+12))
	JT = *(*int64)(unsafe.Add(a, uint32(U)+16))
	pW = *(*int32)(unsafe.Add(a, uint32(U)+24))
	pX = *(*int32)(unsafe.Add(a, uint32(U)+28))
	pY = *(*int32)(unsafe.Add(a, uint32(U)+32))
	pZ = *(*int32)(unsafe.Add(a, uint32(U)+36))
	JU = *(*int64)(unsafe.Add(a, uint32(U)+40))
	p0 = *(*int32)(unsafe.Add(a, uint32(U)+48))
	p1 = *(*int32)(unsafe.Add(a, uint32(U)+52))
	p2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	D = pT
	e = p2
	b = pU
	hR = pV
	hS = pW
	hT = pX
	hU = pY
	hV = pZ
	hW = p0
	hX = p1
	nQ = JT
	nR = JU
	goto ag
a:
	JK = m.G2
	JL = *(*int32)(unsafe.Add(a, uint32(JK)))
	*(*int32)(unsafe.Add(a, uint32(JL))) = s
	JM = m.G2
	JN = m.G2
	JO = *(*int32)(unsafe.Add(a, uint32(JN)))
	*(*int32)(unsafe.Add(a, uint32(JM))) = JO + 4
	JP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(JP)))
	*(*int32)(unsafe.Add(a, uint32(X))) = h
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = r
	JQ = m.G2
	JR = m.G2
	JS = *(*int32)(unsafe.Add(a, uint32(JR)))
	*(*int32)(unsafe.Add(a, uint32(JQ))) = JS + 56
	m.StepsLeft = c
	return 0
ah:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 4
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	g = p9
	goto ai
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(Y) <= uint32(e) {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	P = a0 + e
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	hY = int32(uint32(eQ) >> 4)
	if uint32(eQ) <= 191 {
		a1 = hY
		a2 = 1
		goto g
	}
	switch hY - 12 {
	case 0:
		goto fF
	case 1:
		goto fG
	case 2:
		goto fH
	default:
	}
	h2 = e + 8
	if uint32(Y) <= uint32(h2) {
		goto d
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	if qi != 0 {
		goto d
	}
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	if qj != 0 {
		goto d
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	if qk != 0 {
		goto d
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(P+4))))
	if ql != 0 {
		goto d
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(h2+a0))))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(P+6))))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(P+5))))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(P+7))))
	a1 = qm | (qn<<16 | qo<<24 | qp<<8)
	a2 = 9
g:
	nS = base.I64_extend_i32_u(a1)
	cO = base.I64_extend_i32_u(a2) + (nS + base.I64_extend_i32_u(e))
	qq = base.B2i32(uint64(cO) <= uint64(base.I64_extend_i32_u(Y)))
	if uint64(cO) <= uint64(base.I64_extend_i32_u(Y)) {
		h4 = qq
		goto v
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(D)+40))
	qr = base.B2i32(uint64(cO) <= uint64(base.I64_extend_i32_u(Y-h3)))
	if uint64(cO) <= uint64(base.I64_extend_i32_u(Y-h3)) {
		h4 = qr
		goto v
	}
d:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	qt = qs | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(qt)
	m.StepsLeft = c
	return Y + 1
v:
	J = P
	E = eQ & 15
	K = Y
	d = a1
	y = a0
	f = a2
	x = h4
	S = cO
	T = nS
	goto ak
fH:
	h1 = e + 4
	if uint32(Y) <= uint32(h1) {
		goto d
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(h1+a0))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	a1 = qe | (qf<<16 | qg<<24 | qh<<8)
	a2 = 5
	goto g
fG:
	h0 = e + 2
	if uint32(Y) <= uint32(h0) {
		goto d
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(h0+a0))))
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	a1 = qc | qd<<8
	a2 = 3
	goto g
fF:
	hZ = e + 1
	if uint32(Y) <= uint32(hZ) {
		goto d
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+a0))))
	a1 = qb
	a2 = 2
	goto g
al:
	switch E {
	case 0:
	case 1:
		ih = D
		dd = J
		nY = S
		nZ = T
		goto av
	case 2:
		it = D
		dg = J
		n5 = S
		n6 = T
		goto aG
	case 3, 5:
		iD = D
		dj = J
		hg = S
		bG = T
		goto aR
	case 4:
		dn = D
		e0 = J
		hh = S
		hi = T
		goto aZ
	case 6:
		jm = D
		dv = J
		bI = S
		bJ = T
		goto a3
	case 7, 8:
		dF = D
		j9 = J
		fC = E
		ka = K
		fD = y
		oy = S
		hl = T
		goto bE
	case 9:
		kd = D
		b9 = J
		dG = E
		dH = K
		dI = y
		oC = S
		oD = T
		goto bM
	case 10:
		nK = D
		g9 = e
		ha = b
		hb = J
		nL = E
		nM = K
		es = d
		nN = y
		et = f
		nO = x
		pK = S
		pL = T
		goto fz
	case 11:
		R = D
		m4 = J
		eh = E
		gP = K
		ei = y
		ao = x
		pB = S
		aq = T
		goto eA
	case 12:
		Q = D
		me = J
		d3 = E
		gm = K
		gn = y
		an = x
		pq = S
		ap = T
		goto dx
	default:
		cz = D
		cA = J
		cB = E
		cC = K
		cD = y
		cE = x
		c7 = S
		c8 = T
		goto f
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	nU = nT + 4
	JV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bR = base.B2i32(uint64(nU) < uint64(JV))
	cP = nT
	hd = nU
	goto am
an:
	h5 = qv
	goto ao
ap:
	qw = m.G1
	h6 = 0
	if base.B2i32(qw == h6)|base.B2i32(g == h6) != 0 {
		goto fI
	}
fJ:
	q3 = m.G1
	if q3 == 0 {
		ie = bR
		ig = J
		nX = cP
		goto at
	}
	goto aq
fI:
	h7 = 0
	qx = m.G1
	if qx == 2 {
		goto fK
	}
	az = b
	eR = 16848266
	a3 = 4
	eS = h7
fL:
	qG = m.G1
	qH = m.G1
	if qH == 2 {
		goto fM
	}
	h8 = h7
fN:
	if base.B2i32(qG == 0)|base.B2i32(h8 == 0) != 0 {
		goto fO
	}
	h9 = eS
fP:
	qQ = m.G1
	if h9|qQ == 0 {
		goto fQ
	}
w:
	q2 = m.G1
	if q2 == 1 {
		h = bR
		i = e
		j = b
		k = J
		l = E
		n = K
		o = d
		p = y
		q = f
		r = x
		t = cP
		u = hd
		s = 0
		goto a
	}
	goto fJ
fK:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 16
	qB = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(qB)))
	qC = *(*int32)(unsafe.Add(a, uint32(db)))
	qD = *(*int32)(unsafe.Add(a, uint32(db)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(db)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(db)+12))
	az = qC
	eR = qD
	a3 = qE
	eS = qF
	goto fL
fR:
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = 0
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 4
	qY = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = az
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = eS
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 16
	goto w
fM:
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK - 4
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	h8 = qN
	goto fN
fO:
	m.StepsLeft = c - 1
	qO = Fn2129(m, az, a3)
	a = m.M
	c = m.StepsLeft
	qP = m.G1
	if qP == 1 {
		goto fR
	}
	h9 = qO
	goto fP
fQ:
	if a3 != 0 {
		goto fS
	}
fT:
	JW = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = JW + base.I64_extend_i32_u(a3)
	goto w
fS:
	qR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(az)+16))
	base.MemoryCopy(m, qR+qS, eR, a3)
	goto fT
ar:
	ia = base.I32_wrap_i64(cP)
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ib = ia + q5
	*(*int32)(unsafe.Add(a, uint32(ib))) = 1819047278
	JX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	nV = JX + 4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nV
	ic = ib
	id = ia
	nW = nV
	goto as
au:
	m.StepsLeft = c
	return e + 1
aw:
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	n1 = n0 + 4
	JY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bS = base.B2i32(uint64(n1) < uint64(JY))
	cQ = n0
	he = n1
	goto ax
ay:
	ii = q8
	goto az
aA:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(g == 1) != 0 {
		goto fU
	}
fV:
	rG = m.G1
	if rG == 0 {
		ir = bS
		is = dd
		n4 = cQ
		goto aE
	}
	goto aB
fU:
	ij = 0
	ra = m.G1
	if ra == 2 {
		goto fW
	}
	aA = b
	eT = 16865314
	a4 = 4
	eU = ij
fX:
	rj = m.G1
	rk = m.G1
	if rk == 2 {
		goto fY
	}
	ik = ij
fZ:
	if base.B2i32(rj == 0)|base.B2i32(ik == 0) != 0 {
		goto f0
	}
	il = eU
f1:
	rt = m.G1
	if il|rt == 0 {
		goto f2
	}
x:
	im = 1
	rF = m.G1
	if rF == im {
		h = bS
		i = e
		j = b
		k = dd
		l = E
		n = K
		o = d
		p = y
		q = f
		r = x
		t = cQ
		u = he
		s = im
		goto a
	}
	goto fV
fW:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 16
	re = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(re)))
	rf = *(*int32)(unsafe.Add(a, uint32(de)))
	rg = *(*int32)(unsafe.Add(a, uint32(de)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(de)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(de)+12))
	aA = rf
	eT = rg
	a4 = rh
	eU = ri
	goto fX
f3:
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = 0
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA + 4
	rB = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aA
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = eU
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE + 16
	goto x
fY:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 4
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	ik = rq
	goto fZ
f0:
	m.StepsLeft = c - 1
	rr = Fn2129(m, aA, a4)
	a = m.M
	c = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		goto f3
	}
	il = rr
	goto f1
f2:
	if a4 != 0 {
		goto f4
	}
f5:
	JZ = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = JZ + base.I64_extend_i32_u(a4)
	goto x
f4:
	ru = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	base.MemoryCopy(m, ru+rv, eT, a4)
	goto f5
aC:
	in = base.I32_wrap_i64(cQ)
	rI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	io = in + rI
	*(*int32)(unsafe.Add(a, uint32(io))) = 1702195828
	J0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	n2 = J0 + 4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n2
	ip = io
	iq = in
	n3 = n2
	goto aD
aF:
	m.StepsLeft = c
	return e + 1
aH:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	n8 = n7 + 5
	J1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bT = base.B2i32(uint64(n8) < uint64(J1))
	cR = n7
	hf = n8
	goto aI
aJ:
	iu = rL
	goto aK
aL:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(g == 2) != 0 {
		goto f6
	}
f7:
	sj = m.G1
	if sj == 0 {
		iB = bT
		iC = dg
		ob = cR
		goto aP
	}
	goto aM
f6:
	iv = 0
	rN = m.G1
	if rN == 2 {
		goto f8
	}
	aB = b
	eV = 16871428
	a5 = 5
	eW = iv
f9:
	rW = m.G1
	rX = m.G1
	if rX == 2 {
		goto ga
	}
	iw = iv
gb:
	if base.B2i32(rW == 0)|base.B2i32(iw == 0) != 0 {
		goto gc
	}
	ix = eW
gd:
	r6 = m.G1
	if ix|r6 == 0 {
		goto ge
	}
y:
	si = m.G1
	if si == 1 {
		h = bT
		i = e
		j = b
		k = dg
		l = E
		n = K
		o = d
		p = y
		q = f
		r = x
		t = cR
		u = hf
		s = 2
		goto a
	}
	goto f7
f8:
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ - 16
	rR = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(rR)))
	rS = *(*int32)(unsafe.Add(a, uint32(dh)))
	rT = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	rU = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	rV = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	aB = rS
	eV = rT
	a5 = rU
	eW = rV
	goto f9
gf:
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = 0
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 4
	se = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aB
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = eW
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + 16
	goto y
ga:
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 - 4
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	iw = r3
	goto gb
gc:
	m.StepsLeft = c - 1
	r4 = Fn2129(m, aB, a5)
	a = m.M
	c = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		goto gf
	}
	ix = r4
	goto gd
ge:
	if a5 != 0 {
		goto gg
	}
gh:
	J2 = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = J2 + base.I64_extend_i32_u(a5)
	goto y
gg:
	r7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	r8 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	base.MemoryCopy(m, r7+r8, eV, a5)
	goto gh
aN:
	sl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eX = sl + base.I32_wrap_i64(cR)
	sm = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(eX)+4)) = uint8(sm)
	iy = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(eX))) = iy
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	n9 = J3 + 5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n9
	iz = eX
	iA = iy
	oa = n9
	goto aO
aQ:
	m.StepsLeft = c
	return e + 1
aS:
	sp = base.B2i32(d == 0)
	if d == 0 {
		cz = sp
		cA = dj
		cB = E
		cC = K
		cD = y
		cE = x
		c7 = hg
		c8 = bG
		goto f
	}
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	oc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bU = dj + f
	dk = base.B2i32(uint64(bG+oc) < uint64(J4))
	eu = oc
	goto aT
aU:
	iE = sq
	goto aV
aW:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(g == 3) != 0 {
		goto gi
	}
gj:
	sY = m.G1
	if sY == 0 {
		L = e
		N = d
		O = f
		goto c
	}
	goto aX
gi:
	iF = 0
	ss = m.G1
	if ss == 2 {
		goto gk
	}
	aC = b
	eY = bU
	a6 = d
	eZ = iF
gl:
	sB = m.G1
	sC = m.G1
	if sC == 2 {
		goto gm
	}
	iG = iF
gn:
	if base.B2i32(sB == 0)|base.B2i32(iG == 0) != 0 {
		goto gp
	}
	iH = eZ
gq:
	sL = m.G1
	if iH|sL == 0 {
		goto gr
	}
z:
	sX = m.G1
	if sX == 1 {
		h = bU
		i = e
		j = b
		k = dk
		l = E
		n = K
		o = d
		p = y
		q = f
		r = x
		t = eu
		u = bG
		s = 3
		goto a
	}
	goto gj
gk:
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv - 16
	sw = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(sw)))
	sx = *(*int32)(unsafe.Add(a, uint32(dl)))
	sy = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	sz = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	aC = sx
	eY = sy
	a6 = sz
	eZ = sA
	goto gl
gs:
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = 0
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS + 4
	sT = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aC
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = eZ
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 16
	goto z
gm:
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF - 4
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	iG = sI
	goto gn
gp:
	m.StepsLeft = c - 1
	sJ = Fn2129(m, aC, a6)
	a = m.M
	c = m.StepsLeft
	sK = m.G1
	if sK == 1 {
		goto gs
	}
	iH = sJ
	goto gq
gr:
	if a6 != 0 {
		goto gt
	}
gu:
	J5 = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = J5 + base.I64_extend_i32_u(a6)
	goto z
gt:
	sM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	base.MemoryCopy(m, sM+sN, eY, a6)
	goto gu
aY:
	if d != 0 {
		goto gv
	}
gw:
	J6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG + J6
	L = e
	N = d
	O = f
	goto c
gv:
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, s0+base.I32_wrap_i64(eu), bU, d)
	goto gw
a0:
	s2 = m.G1
	if s2 == 2 {
		goto gx
	}
	iI = ae
	e1 = dn
	a7 = b
	e2 = e
	ar = d
gy:
	tc = m.G1
	if tc == 2 {
		goto gz
	}
	e3 = ae
gA:
	tj = m.G1
	if tj == 0 {
		goto gB
	}
	ai = iI
	ds = e1
	e8 = e2
gC:
	tr = m.G1
	if tr == 0 {
		goto gD
	}
gE:
	ts = m.G1
	iR = 0
	if base.B2i32(ts == iR)|base.B2i32(e3 == iR) != 0 {
		goto gF
	}
gG:
	ue = m.G1
	if ue == 0 {
		goto k
	}
gH:
	uf = m.G1
	if uf == 0 {
		goto gI
	}
	fg = ds
gJ:
	ug = m.G1
	if base.B2i32(ug == 0)|base.B2i32(e3 == 1) != 0 {
		goto gK
	}
gL:
	u2 = m.G1
	if u2 == 0 {
		goto k
	}
gM:
	u3 = m.G1
	if u3 == 0 {
		goto gN
	}
k:
	u6 = m.G1
	if u6 == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	vg = m.G1
	if vg == 1 {
		h = dn
		i = e
		j = b
		k = e0
		l = E
		n = K
		o = d
		p = y
		q = f
		r = x
		t = hh
		u = hi
		s = 4
		goto a
	}
	fo = jl
	goto a1
gx:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 20
	s6 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(s6)))
	s7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	s8 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	s9 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	ta = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	tb = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	iI = tb
	e1 = s7
	a7 = s9
	e2 = s8
	ar = ta
	goto gy
B:
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = jk
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb + 4
	vc = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = jj
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = ai
	vd = m.G2
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = vf + 20
	jl = 0
	goto A
gz:
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf - 4
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	e3 = ti
	goto gA
gB:
	tk = m.G0
	do = tk - 48
	m.G0 = do
	iJ = f + e2
	tl = *(*int32)(unsafe.Add(a, uint32(e1)))
	dp = iJ + tl
	od = 0
	if ar == 0 {
		goto gP
	}
	dq = 2
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	bX = base.B2i32(bW == 43) | base.B2i32(bW == 45)
	iK = bX | dq
	if uint32(ar) <= uint32(iK) {
		goto l
	}
	iL = dp + bX
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	if tm != 48 {
		goto l
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	if tn|32 != 120 {
		goto l
	}
	ev = od
	e4 = iK
	hM = float64(1)
gQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(dp+e4))))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[2]))))
	if to&8 == 0 {
		dr = dq
		goto h
	}
	if 1152921504606846976 <= uint64(ev) {
		goto gR
	}
	hj = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(e5<<1))>>7)&9+e5)&15) | ev<<4
	hN = hM
gS:
	iM = e4 + 1
	if uint32(iM) < uint32(ar) {
		ev = hj
		e4 = iM
		hM = hN
		goto gQ
	}
	aw = hj
	hQ = hN
gT:
	if base.F64_gt(hQ, float64(1)) == 0 {
		goto gU
	}
gV:
	pM = base.F64_mul(hQ, base.F64_convert_i64_u(aw))
	if bW != 45 {
		goto gW
	}
	pN = base.F64_neg(pM)
gX:
	*(*float64)(unsafe.Add(a, uint32(do+32))) = pN
	e7 = 1
C:
	ai = do
	ds = e7
	e8 = iJ
	goto gC
gP:
	e7 = 2
	goto C
h:
	e7 = dr
	goto C
l:
	if uint32(ar) <= uint32(bX) {
		dr = dq
		goto h
	}
	iN = ar - bX
	bH = od
	e6 = dp + bX
	hO = float64(1)
gY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if uint32((iO-58)&255) < 246 {
		dr = dq
		goto h
	}
	tp = base.B2i32(uint64(bH) < 1152921504606846976)
	if uint64(bH) < 1152921504606846976 {
		goto gZ
	}
	hP = base.F64_mul(hO, float64(10))
g0:
	if uint64(bH) < 1152921504606846976 {
		goto g1
	}
	hk = bH
g2:
	iP = 1
	iQ = iN - iP
	if iQ != 0 {
		iN = iQ
		bH = hk
		e6 = e6 + iP
		hO = hP
		goto gY
	}
	aw = hk
	hQ = hP
	goto gT
gR:
	hj = ev
	hN = base.F64_mul(hM, float64(16))
	goto gS
gZ:
	hP = hO
	goto g0
g1:
	hk = bH*10 + base.I64_extend_i32_u(iO)&255 - 48
	goto g2
D:
	if aw == int64(-9223372036854775807-1) {
		goto g3
	}
	oe = 0 - aw
g4:
	if bW != 45 {
		goto g5
	}
	of = oe
g6:
	*(*int64)(unsafe.Add(a, uint32(do+40))) = of
	dr = 0
	goto h
gU:
	tq = base.B2i32(bW != 45)
	if 0 <= aw {
		goto D
	}
	if tq|base.B2i32(aw != int64(-9223372036854775807-1)) == 0 {
		goto D
	}
	goto gV
gW:
	pN = pM
	goto gX
g3:
	oe = aw
	goto g4
g5:
	of = aw
	goto g6
gD:
	switch ds {
	case 0:
	case 1:
		goto gH
	default:
		goto gM
	}
	J7 = *(*int64)(unsafe.Add(a, uint32(ai)+40))
	*(*int64)(unsafe.Add(a, uint32(ai))) = J7
	goto gE
gF:
	e9 = 0
	tt = m.G1
	if tt == 2 {
		goto g7
	}
	aD = 100
	af = a7
	fa = 16891901
	dt = ai
	iS = e9
	iT = e9
g8:
	tE = m.G1
	if tE == 2 {
		goto g9
	}
	fb = e9
ha:
	tL = m.G1
	if tL == 0 {
		goto hb
	}
	bY = iS
	Z = iT
hc:
	tN = m.G1
	if bY != 0 {
		goto hd
	}
	iV = 1
he:
	if iV != 0 {
		goto hf
	}
	iY = bY
hg:
	tS = m.G1
	if tS == 0 {
		goto hh
	}
	fd = iY
hi:
	tT = m.G1
	if tT == 0 {
		goto hj
	}
	fe = aD
	ff = fd
hk:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(fb == 1) != 0 {
		goto hl
	}
hm:
	tX = m.G1
	if tX == 0 {
		goto hn
	}
E:
	t0 = m.G1
	if t0 == 0 {
		goto ho
	}
F:
	t3 = m.G1
	if t3 == 0 {
		goto hp
	}
G:
	ud = m.G1
	if ud == 1 {
		jj = ds
		jk = 0
		goto B
	}
	goto gG
g7:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 24
	tx = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(tx)))
	ty = *(*int32)(unsafe.Add(a, uint32(a8)))
	tz = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	tA = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	tB = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	tC = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	tD = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aD = ty
	af = tD
	fa = tz
	dt = tA
	iS = tB
	iT = tC
	goto g8
H:
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = i4
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 + 4
	t9 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = i2
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = i3
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = Z
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc + 24
	goto G
g9:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 4
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	fb = tK
	goto ha
hb:
	tM = m.G0
	iU = tM - 32
	m.G0 = iU
	J8 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	J9 = *(*int64)(unsafe.Add(a, uint32(af)+16))
	bY = base.B2i32(uint64(J9+base.I64_extend_i32_s(aD)) < uint64(J8))
	Z = iU
	goto hc
hd:
	iV = tN
	goto he
hf:
	tO = m.G1
	iW = 0
	if base.B2i32(tO == iW)|base.B2i32(fb == iW) != 0 {
		goto hq
	}
	fc = bY
hr:
	tR = m.G1
	if fc != 0 {
		goto hs
	}
	iX = 1
ht:
	if iX == 0 {
		goto F
	}
	iY = fc
	goto hg
hq:
	m.StepsLeft = c - 1
	tP = Fn2129(m, af, aD)
	a = m.M
	c = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		i2 = aD
		i3 = bY
		i4 = 0
		goto H
	}
	fc = tP
	goto hr
hs:
	iX = tR
	goto ht
hh:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dt
	fd = base.B2i32(aD <= 0)
	goto hi
hj:
	if fd != 0 {
		goto E
	}
	Ka = *(*int64)(unsafe.Add(a, uint32(af)+16))
	tU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int64)(unsafe.Add(a, uint32(Z)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = aD
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = iZ
	*(*uint16)(unsafe.Add(a, uint32(Z)+28)) = uint16(iZ)
	i0 = tU + base.I32_wrap_i64(Ka)
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = i0
	fe = i0
	ff = Z + 8
	goto hk
hl:
	m.StepsLeft = c - 1
	Fn1592(m, ff, fa, dt)
	a = m.M
	c = m.StepsLeft
	i1 = 1
	tW = m.G1
	if tW == i1 {
		i2 = fe
		i3 = ff
		i4 = i1
		goto H
	}
	goto hm
hn:
	tY = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	tZ = 0
	*(*uint8)(unsafe.Add(a, uint32(tY+fe))) = uint8(tZ)
	goto E
ho:
	t1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	og = *(*int64)(unsafe.Add(a, uint32(af)+16))
	m.StepsLeft = c - 1
	t2 = Fn9743(m, t1+base.I32_wrap_i64(og))
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = og + base.I64_extend_i32_s(t2)
	goto F
hp:
	m.G0 = Z + 32
	goto G
gI:
	KR = *(*float64)(unsafe.Add(a, uint32(ai)+32))
	*(*float64)(unsafe.Add(a, uint32(ai)+16)) = KR
	fg = ai + 16
	goto gJ
gK:
	fh = 0
	uh = m.G1
	if uh == 2 {
		goto hu
	}
	aE = 100
	ag = a7
	fi = 16861908
	du = fg
	i5 = fh
	i6 = fh
hv:
	us = m.G1
	if us == 2 {
		goto hw
	}
	fj = fh
hx:
	uz = m.G1
	if uz == 0 {
		goto hy
	}
	bZ = i5
	aa = i6
hz:
	uB = m.G1
	if bZ != 0 {
		goto hA
	}
	i8 = 1
hB:
	if i8 != 0 {
		goto hC
	}
	jb = bZ
hD:
	uG = m.G1
	if uG == 0 {
		goto hE
	}
	fl = jb
hF:
	uH = m.G1
	if uH == 0 {
		goto hG
	}
	fm = aE
	fn = fl
hH:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(fj == 1) != 0 {
		goto hI
	}
hJ:
	uL = m.G1
	if uL == 0 {
		goto hK
	}
I:
	uO = m.G1
	if uO == 0 {
		goto hL
	}
J:
	uR = m.G1
	if uR == 0 {
		goto hM
	}
K:
	ji = 1
	u1 = m.G1
	if u1 == ji {
		jj = fg
		jk = ji
		goto B
	}
	goto gL
hu:
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk - 24
	ul = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ul)))
	um = *(*int32)(unsafe.Add(a, uint32(ba)))
	un = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	uo = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	up = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	uq = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	ur = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	aE = um
	ag = ur
	fi = un
	du = uo
	i5 = up
	i6 = uq
	goto hv
L:
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = jh
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 4
	uX = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = jf
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = jg
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = aa
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 + 24
	goto K
hw:
	ut = m.G2
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uv - 4
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	fj = uy
	goto hx
hy:
	uA = m.G0
	i7 = uA - 32
	m.G0 = i7
	Kb = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	Kc = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	bZ = base.B2i32(uint64(Kc+base.I64_extend_i32_s(aE)) < uint64(Kb))
	aa = i7
	goto hz
hA:
	i8 = uB
	goto hB
hC:
	uC = m.G1
	i9 = 0
	if base.B2i32(uC == i9)|base.B2i32(fj == i9) != 0 {
		goto hN
	}
	fk = bZ
hO:
	uF = m.G1
	if fk != 0 {
		goto hP
	}
	ja = 1
hQ:
	if ja == 0 {
		goto J
	}
	jb = fk
	goto hD
hN:
	m.StepsLeft = c - 1
	uD = Fn2129(m, ag, aE)
	a = m.M
	c = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		jf = aE
		jg = bZ
		jh = 0
		goto L
	}
	fk = uD
	goto hO
hP:
	ja = uF
	goto hQ
hE:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = du
	fl = base.B2i32(aE <= 0)
	goto hF
hG:
	if fl != 0 {
		goto I
	}
	Kd = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	uI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int64)(unsafe.Add(a, uint32(aa)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = aE
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = jc
	*(*uint16)(unsafe.Add(a, uint32(aa)+28)) = uint16(jc)
	jd = uI + base.I32_wrap_i64(Kd)
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = jd
	fm = jd
	fn = aa + 8
	goto hH
hI:
	m.StepsLeft = c - 1
	Fn1592(m, fn, fi, du)
	a = m.M
	c = m.StepsLeft
	je = 1
	uK = m.G1
	if uK == je {
		jf = fm
		jg = fn
		jh = je
		goto L
	}
	goto hJ
hK:
	uM = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	uN = 0
	*(*uint8)(unsafe.Add(a, uint32(uM+fm))) = uint8(uN)
	goto I
hL:
	uP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	oh = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	m.StepsLeft = c - 1
	uQ = Fn9743(m, uP+base.I32_wrap_i64(oh))
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = oh + base.I64_extend_i32_s(uQ)
	goto J
hM:
	m.G0 = aa + 32
	goto K
gN:
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+25)))
	u5 = u4 | 2
	*(*uint8)(unsafe.Add(a, uint32(a7)+25)) = uint8(u5)
	goto k
gO:
	m.G0 = ai + 48
	jl = e8 + ar
	goto A
a2:
	m.StepsLeft = c
	return fo
a4:
	vj = base.B2i32(d == 0)
	if d == 0 {
		cz = vj
		cA = dv
		cB = E
		cC = K
		cD = y
		cE = x
		c7 = bI
		c8 = bJ
		goto f
	}
	jn = dv + f
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	dw = 0
	b1 = base.B2i32(jo != 45)
	bc = jn
	b2 = jo
	goto a5
a6:
	jp = vk
	goto a7
a8:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(g == 5) != 0 {
		goto hR
	}
hS:
	vR = m.G1
	if vR != 0 {
		goto hT
	}
	dy = 1
	jv = base.B2i32(d == dy)
	if d == dy {
		cz = dy
		cA = jv
		cB = bc
		cC = b2
		cD = y
		cE = x
		c7 = bI
		c8 = bJ
		goto f
	}
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+1)))
	jw = dy
	jx = jv
	jy = vS
hU:
	aG = jw
	jz = jx
	dz = jy
	goto a9
hR:
	jq = 0
	vm = m.G1
	if vm == 2 {
		goto hV
	}
	aF = b
	dx = 45
	oi = 0
hW:
	vt = m.G1
	if vt == 2 {
		goto hX
	}
	jr = jq
hY:
	vA = m.G1
	vB = m.G1
	if vB != 0 {
		goto hZ
	}
	oj = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	Kf = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	ew = oj
	js = base.B2i32(uint64(oj) < uint64(Kf))
h0:
	if js != 0 {
		goto h1
	}
	jt = 1
h2:
	if jt != 0 {
		goto h3
	}
h4:
	vF = m.G1
	if vF == 0 {
		goto h5
	}
m:
	vQ = m.G1
	if vQ == 1 {
		h = dw
		i = e
		j = b
		k = b1
		l = bc
		n = b2
		o = d
		p = y
		q = f
		r = x
		t = bI
		u = bJ
		s = 5
		goto a
	}
	goto hS
hV:
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp - 16
	vq = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(vq)))
	vr = *(*int32)(unsafe.Add(a, uint32(fp)))
	Ke = *(*int64)(unsafe.Add(a, uint32(fp)+8))
	vs = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	aF = vr
	dx = vs
	oi = Ke
	goto hW
h6:
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = 0
	vJ = m.G2
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vL + 4
	vM = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = aF
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = dx
	*(*int64)(unsafe.Add(a, uint32(fq)+8)) = ew
	vN = m.G2
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = vP + 16
	goto m
hX:
	vu = m.G2
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = vw - 4
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	jr = vz
	goto hY
hZ:
	ew = oi
	js = jq
	goto h0
h1:
	jt = vA
	goto h2
h3:
	vC = m.G1
	ju = 0
	if base.B2i32(vC == ju)|base.B2i32(jr == ju) != 0 {
		goto h7
	}
h8:
	vE = m.G1
	if vE == 0 {
		goto m
	}
	goto h4
h7:
	m.StepsLeft = c - 1
	Fn2131(m, aF, dx)
	a = m.M
	c = m.StepsLeft
	vD = m.G1
	if vD == 1 {
		goto h6
	}
	goto h8
h5:
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = ew + 1
	vG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*uint8)(unsafe.Add(a, uint32(vG+base.I32_wrap_i64(ew)))) = uint8(dx)
	goto m
hT:
	jw = dw
	jx = b1
	jy = b2
	goto hU
ba:
	dA = jz
	goto bb
bc:
	jA = vT
	goto bd
be:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(g == 6) != 0 {
		goto h9
	}
ia:
	goto bf
h9:
	jB = 0
	vW = m.G1
	if vW == 2 {
		goto ib
	}
	aH = b
	dB = 48
	ok = 0
ic:
	v3 = m.G1
	if v3 == 2 {
		goto id
	}
	jC = jB
ie:
	wa = m.G1
	wb = m.G1
	if wb != 0 {
		goto ig
	}
	ol = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	Kh = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	ex = ol
	jD = base.B2i32(uint64(ol) < uint64(Kh))
ih:
	if jD != 0 {
		goto ii
	}
	jE = 1
ij:
	if jE != 0 {
		goto ik
	}
il:
	wf = m.G1
	if wf == 0 {
		goto im
	}
n:
	wq = m.G1
	if wq == 1 {
		h = aG
		i = e
		j = b
		k = dA
		l = bc
		n = dz
		o = d
		p = y
		q = f
		r = x
		t = bI
		u = bJ
		s = 6
		goto a
	}
	goto ia
ib:
	vX = m.G2
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = vZ - 16
	v0 = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(v0)))
	v1 = *(*int32)(unsafe.Add(a, uint32(fr)))
	Kg = *(*int64)(unsafe.Add(a, uint32(fr)+8))
	v2 = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	aH = v1
	dB = v2
	ok = Kg
	goto ic
in:
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wi))) = 0
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl + 4
	wm = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = aH
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = dB
	*(*int64)(unsafe.Add(a, uint32(fs)+8)) = ex
	wn = m.G2
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = wp + 16
	goto n
id:
	v4 = m.G2
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = v6 - 4
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	jC = v9
	goto ie
ig:
	ex = ok
	jD = jB
	goto ih
ii:
	jE = wa
	goto ij
ik:
	wc = m.G1
	jF = 0
	if base.B2i32(wc == jF)|base.B2i32(jC == jF) != 0 {
		goto io
	}
ip:
	we = m.G1
	if we == 0 {
		goto n
	}
	goto il
io:
	m.StepsLeft = c - 1
	Fn2131(m, aH, dB)
	a = m.M
	c = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		goto in
	}
	goto ip
im:
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = ex + 1
	wg = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*uint8)(unsafe.Add(a, uint32(wg+base.I32_wrap_i64(ex)))) = uint8(dB)
	goto n
bg:
	ws = base.B2i32(uint32(d) <= uint32(aG))
	if uint32(d) <= uint32(aG) {
		L = e
		N = d
		O = f
		goto c
	}
	jG = y + (e + (aG + f))
	jH = ws
	jI = d - aG
	goto bh
bj:
	wu = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	oo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	op = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b3 = base.B2i32(uint64(oo) < uint64(op))
	aj = wu
	aX = oo
	ey = op
	goto bk
bl:
	jL = wv
	goto bm
bn:
	ww = m.G1
	if base.B2i32(ww == 0)|base.B2i32(g == 7) != 0 {
		goto iq
	}
ir:
	w1 = m.G1
	if w1 == 0 {
		jU = b3
		dD = dC
		ez = ey
		goto br
	}
	goto bo
iq:
	jM = 0
	wx = m.G1
	if wx == 2 {
		goto is
	}
	be = b
	fu = aj
	fv = jM
it:
	wF = m.G1
	wG = m.G1
	if wG == 2 {
		goto iu
	}
	jN = jM
iv:
	if base.B2i32(wF == 0)|base.B2i32(jN == 0) != 0 {
		goto iw
	}
	jP = fv
ix:
	wP = m.G1
	if jP|wP == 0 {
		goto iy
	}
M:
	w0 = m.G1
	if w0 == 1 {
		h = as
		i = e
		j = b
		k = b3
		l = aj
		n = bd
		o = d
		p = dC
		q = f
		r = x
		t = aX
		u = ey
		s = 7
		goto a
	}
	goto ir
is:
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA - 12
	wB = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(wB)))
	wC = *(*int32)(unsafe.Add(a, uint32(ft)))
	wD = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	be = wC
	fu = wD
	fv = wE
	goto it
iz:
	wR = m.G2
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = 0
	wT = m.G2
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wT))) = wV + 4
	wW = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = be
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(fw)+8)) = fv
	wX = m.G2
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = wZ + 12
	goto M
iu:
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ - 4
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	jN = wM
	goto iv
iw:
	jO = 1
	m.StepsLeft = c - 1
	wN = Fn2129(m, be, jO)
	a = m.M
	c = m.StepsLeft
	wO = m.G1
	if wO == jO {
		goto iz
	}
	jP = wN
	goto ix
iy:
	oq = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = oq + 1
	wQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*uint8)(unsafe.Add(a, uint32(wQ+base.I32_wrap_i64(oq)))) = uint8(fu)
	goto M
bp:
	or = aX + 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = or
	jQ = base.I32_wrap_i64(aX)
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jR = jQ + w3
	*(*uint8)(unsafe.Add(a, uint32(jR))) = uint8(aj)
	jS = jR
	jT = jQ
	os = or
	goto bq
bs:
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	dE = base.B2i32(w5 != 46)
	goto bt
bu:
	if dE != 0 {
		b5 = dE
		b6 = aj
		cS = aX
		cT = ez
		goto i
	}
	if bd != 1 {
		goto iA
	}
iB:
	ot = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ou = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b4 = base.B2i32(uint64(ot) < uint64(ou))
	bK = ot
	eA = ou
	goto bv
iA:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(as+1))))
	w7 = base.B2i32(245 < uint32((jV-58)&255))
	if 245 < uint32((jV-58)&255) {
		b5 = w7
		b6 = aj
		cS = aX
		cT = ez
		goto i
	}
	goto iB
bw:
	jW = w8
	goto bx
by:
	w9 = m.G1
	if base.B2i32(w9 == 0)|base.B2i32(g == 8) != 0 {
		goto iC
	}
iD:
	xE = m.G1
	if xE == 0 {
		b5 = b4
		b6 = aj
		cS = bK
		cT = eA
		goto i
	}
	goto bz
iC:
	jX = 0
	xa = m.G1
	if xa == 2 {
		goto iE
	}
	bf = b
	fy = 48
	fz = jX
iF:
	xi = m.G1
	xj = m.G1
	if xj == 2 {
		goto iG
	}
	jY = jX
iH:
	if base.B2i32(xi == 0)|base.B2i32(jY == 0) != 0 {
		goto iI
	}
	j0 = fz
iJ:
	xs = m.G1
	if j0|xs == 0 {
		goto iK
	}
N:
	xD = m.G1
	if xD == 1 {
		h = as
		i = e
		j = b
		k = b4
		l = aj
		n = bd
		o = d
		p = dD
		q = f
		r = x
		t = bK
		u = eA
		s = 8
		goto a
	}
	goto iD
iE:
	xb = m.G2
	xc = m.G2
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xd - 12
	xe = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(xe)))
	xf = *(*int32)(unsafe.Add(a, uint32(fx)))
	xg = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	xh = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	bf = xf
	fy = xg
	fz = xh
	goto iF
iL:
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = 0
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy + 4
	xz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = bf
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(fA)+8)) = fz
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC + 12
	goto N
iG:
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm - 4
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	jY = xp
	goto iH
iI:
	jZ = 1
	m.StepsLeft = c - 1
	xq = Fn2129(m, bf, jZ)
	a = m.M
	c = m.StepsLeft
	xr = m.G1
	if xr == jZ {
		goto iL
	}
	j0 = xq
	goto iJ
iK:
	ov = *(*int64)(unsafe.Add(a, uint32(bf)+16))
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = ov + 1
	xt = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*uint8)(unsafe.Add(a, uint32(xt+base.I32_wrap_i64(ov)))) = uint8(fy)
	goto N
bA:
	ow = bK + 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ow
	j1 = base.I32_wrap_i64(bK)
	xG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j2 = j1 + xG
	xH = 48
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(xH)
	j3 = j2
	j4 = j1
	ox = ow
	goto bB
bC:
	j5 = 1
	j6 = as + j5
	fB = bd - j5
	if fB != 0 {
		as = j6
		jJ = b5
		jK = b6
		bd = fB
		dC = dD
		om = cS
		on = cT
		goto bi
	}
	j7 = j6
	j8 = fB
	goto bD
bF:
	oz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	oA = hl + oz + 2
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b7 = base.B2i32(uint64(oA) <= uint64(Ki))
	b8 = d + 2
	eB = oz
	hm = oA
	goto bG
bH:
	kb = xL
	goto bI
bJ:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(g == 9) != 0 {
		goto iM
	}
	fE = b7
iN:
	xP = m.G1
	if xP != 0 {
		goto iO
	}
	if fE != 0 {
		L = e
		N = d
		O = f
		goto c
	}
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	oB = Kj
iP:
	kc = fE
	hn = oB
	goto bK
iM:
	m.StepsLeft = c - 1
	xN = Fn2129(m, b, b8)
	a = m.M
	c = m.StepsLeft
	xO = m.G1
	if xO == 1 {
		h = dF
		i = e
		j = b
		k = b7
		l = fC
		n = b8
		o = d
		p = fD
		q = f
		r = x
		t = eB
		u = hm
		s = 9
		goto a
	}
	fE = xN
	goto iN
iO:
	oB = eB
	goto iP
bL:
	xR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xS = 34
	*(*uint8)(unsafe.Add(a, uint32(xR+base.I32_wrap_i64(hn)))) = uint8(xS)
	if d != 0 {
		goto iQ
	}
iR:
	xW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xY = 34
	*(*uint8)(unsafe.Add(a, uint32(xW+(d+xX)+1))) = uint8(xY)
	Kk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Kk + base.I64_extend_i32_u(b8)
	L = e
	N = d
	O = f
	goto c
iQ:
	xT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xV = *(*int32)(unsafe.Add(a, uint32(dF)))
	base.MemoryCopy(m, xT+xU+1, f+(e+xV), d)
	goto iR
bN:
	oE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	oF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ca = base.B2i32(uint64(oE) < uint64(oF))
	bL = oE
	eC = oF
	goto bO
bP:
	ke = x0
	goto bQ
bR:
	x1 = m.G1
	if base.B2i32(x1 == 0)|base.B2i32(g == 10) != 0 {
		goto iS
	}
iT:
	yw = m.G1
	if yw == 0 {
		kn = ca
		fJ = dG
		ho = eC
		goto bV
	}
	goto bS
iS:
	kf = 0
	x2 = m.G1
	if x2 == 2 {
		goto iU
	}
	bg = b
	fG = 34
	fH = kf
iV:
	ya = m.G1
	yb = m.G1
	if yb == 2 {
		goto iW
	}
	kg = kf
iX:
	if base.B2i32(ya == 0)|base.B2i32(kg == 0) != 0 {
		goto iY
	}
	ki = fH
iZ:
	yk = m.G1
	if ki|yk == 0 {
		goto i0
	}
O:
	yv = m.G1
	if yv == 1 {
		h = ca
		i = e
		j = b
		k = b9
		l = dG
		n = dH
		o = d
		p = dI
		q = f
		r = x
		t = bL
		u = eC
		s = 10
		goto a
	}
	goto iT
iU:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 12
	x6 = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(x6)))
	x7 = *(*int32)(unsafe.Add(a, uint32(fF)))
	x8 = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	x9 = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	bg = x7
	fG = x8
	fH = x9
	goto iV
i1:
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = 0
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq + 4
	yr = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(yr)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bg
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = fH
	ys = m.G2
	yt = m.G2
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(ys))) = yu + 12
	goto O
iW:
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye - 4
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	kg = yh
	goto iX
iY:
	kh = 1
	m.StepsLeft = c - 1
	yi = Fn2129(m, bg, kh)
	a = m.M
	c = m.StepsLeft
	yj = m.G1
	if yj == kh {
		goto i1
	}
	ki = yi
	goto iZ
i0:
	oG = *(*int64)(unsafe.Add(a, uint32(bg)+16))
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = oG + 1
	yl = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*uint8)(unsafe.Add(a, uint32(yl+base.I32_wrap_i64(oG)))) = uint8(fG)
	goto O
bT:
	oH = bL + 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oH
	kj = base.I32_wrap_i64(bL)
	yy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kk = kj + yy
	yz = 34
	*(*uint8)(unsafe.Add(a, uint32(kk))) = uint8(yz)
	kl = kk
	km = kj
	oI = oH
	goto bU
bW:
	dJ = kn
	goto bX
bY:
	if dJ != 0 {
		bt = dJ
		aP = b9
		aQ = fJ
		aR = dH
		aS = dI
		aT = x
		bO = bL
		aZ = ho
		goto e
	}
	ko = d
	kp = b9 + f
	goto bZ
b0:
	fN = fK
	goto b1
b2:
	aJ = fN
i2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+ah))))
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[3]))))
	fO = base.B2i32(kq != 39) & base.B2i32(yE == 0)
	if fO != 0 {
		goto i3
	}
	kr = aJ + 1
	if ak != kr {
		aJ = kr
		goto i2
	}
	fP = ak
i4:
	Kl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	oJ = base.I64_extend_i32_u(fP)
	oK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	al = fP
	cb = fO
	cc = base.B2i32(uint64(oJ+oK) < uint64(Kl))
	cU = oJ
	cV = oK
	goto b3
i3:
	yF = base.B2i32(aJ == 0)
	if aJ == 0 {
		kI = aJ
		v = ak
		w = ah
		kJ = fO
		F = yF
		G = aI
		hr = eD
		hs = eE
		goto cd
	}
	fP = aJ
	goto i4
b4:
	ks = yG
	goto b5
b6:
	yH = m.G1
	if base.B2i32(yH == 0)|base.B2i32(g == 11) != 0 {
		goto i5
	}
i6:
	ze = m.G1
	if ze == 0 {
		fS = cc
		fT = aI
		hp = cU
		hq = cV
		goto ca
	}
	goto b7
i5:
	kt = 0
	yI = m.G1
	if yI == 2 {
		goto i7
	}
	aK = b
	fQ = ah
	bh = al
	fR = kt
i8:
	yR = m.G1
	yS = m.G1
	if yS == 2 {
		goto i9
	}
	ku = kt
ja:
	if base.B2i32(yR == 0)|base.B2i32(ku == 0) != 0 {
		goto jb
	}
	kv = fR
jc:
	y1 = m.G1
	if kv|y1 == 0 {
		goto jd
	}
P:
	zd = m.G1
	if zd == 1 {
		h = al
		i = e
		j = b
		k = ak
		l = ah
		n = cb
		o = d
		p = cc
		q = f
		r = aI
		t = cU
		u = cV
		s = 11
		goto a
	}
	goto i6
i7:
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL - 16
	yM = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(yM)))
	yN = *(*int32)(unsafe.Add(a, uint32(dK)))
	yO = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	yP = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	yQ = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	aK = yN
	fQ = yO
	bh = yP
	fR = yQ
	goto i8
je:
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = 0
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 + 4
	y9 = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(y9)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = aK
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = fR
	za = m.G2
	zb = m.G2
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	*(*int32)(unsafe.Add(a, uint32(za))) = zc + 16
	goto P
i9:
	yT = m.G2
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = yV - 4
	yW = m.G2
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	ku = yY
	goto ja
jb:
	m.StepsLeft = c - 1
	yZ = Fn2129(m, aK, bh)
	a = m.M
	c = m.StepsLeft
	y0 = m.G1
	if y0 == 1 {
		goto je
	}
	kv = yZ
	goto jc
jd:
	if bh != 0 {
		goto jf
	}
jg:
	Km = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = Km + base.I64_extend_i32_u(bh)
	goto P
jf:
	y2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	y3 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	base.MemoryCopy(m, y2+y3, fQ, bh)
	goto jg
b8:
	kw = 0
	kx = base.B2i32(al == kw)
	if kx == kw {
		goto jh
	}
	kA = kx
	kB = aI
ji:
	oL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	oM = oL + cU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oM
	kC = kA
	kD = kB
	oN = oM
	oO = oL
	goto b9
jh:
	ky = base.I32_wrap_i64(cV)
	zg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kz = ky + zg
	base.MemoryCopy(m, kz, ah, al)
	kA = kz
	kB = ky
	goto ji
cb:
	kE = base.B2i32(cb == 0)
	if cb == 0 {
		bt = al
		aP = ak
		aQ = ah
		aR = kE
		aS = fS
		aT = fT
		bO = hp
		aZ = hq
		goto e
	}
	kF = ak - al
	kG = al + ah
	kH = kE
	goto cc
ce:
	kK = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	fU = kK
	cd = base.B2i32(kK != 34)
	goto cf
cg:
	if cd != 0 {
		bj = fU
		ht = hr
		hu = hs
		goto cn
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	oQ = oP + 2
	Kn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ce = base.B2i32(uint64(oQ) < uint64(Kn))
	cW = oP
	cX = oQ
	goto ch
ci:
	kL = zk
	goto cj
ck:
	zl = m.G1
	if base.B2i32(zl == 0)|base.B2i32(g == 12) != 0 {
		goto jj
	}
jk:
	zS = m.G1
	if zS == 0 {
		ct = ce
		cu = v
		cv = w
		cw = cd
		cx = F
		cy = G
		c4 = cW
		c5 = cX
		goto j
	}
	goto cl
jj:
	kM = 2
	kN = 0
	zm = m.G1
	if zm == kM {
		goto jl
	}
	aL = b
	fV = 16979792
	bi = kM
	fW = kN
jm:
	zv = m.G1
	zw = m.G1
	if zw == 2 {
		goto jn
	}
	kO = kN
jo:
	if base.B2i32(zv == 0)|base.B2i32(kO == 0) != 0 {
		goto jp
	}
	kP = fW
jq:
	zF = m.G1
	if kP|zF == 0 {
		goto jr
	}
Q:
	zR = m.G1
	if zR == 1 {
		h = ce
		i = e
		j = b
		k = v
		l = w
		n = cd
		o = d
		p = F
		q = f
		r = G
		t = cW
		u = cX
		s = 12
		goto a
	}
	goto jk
jl:
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp - 16
	zq = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(zq)))
	zr = *(*int32)(unsafe.Add(a, uint32(dM)))
	zs = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	zt = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	zu = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	aL = zr
	fV = zs
	bi = zt
	fW = zu
	goto jm
js:
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = 0
	zK = m.G2
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	*(*int32)(unsafe.Add(a, uint32(zK))) = zM + 4
	zN = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aL
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = fW
	zO = m.G2
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(zO))) = zQ + 16
	goto Q
jn:
	zx = m.G2
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = zz - 4
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	kO = zC
	goto jo
jp:
	m.StepsLeft = c - 1
	zD = Fn2129(m, aL, bi)
	a = m.M
	c = m.StepsLeft
	zE = m.G1
	if zE == 1 {
		goto js
	}
	kP = zD
	goto jq
jr:
	if bi != 0 {
		goto jt
	}
ju:
	Ko = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = Ko + base.I64_extend_i32_u(bi)
	goto Q
jt:
	zG = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	zH = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	base.MemoryCopy(m, zG+zH, fV, bi)
	goto ju
cm:
	kQ = base.I32_wrap_i64(cW)
	zU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kR = kQ + zU
	zV = 8796
	*(*uint16)(unsafe.Add(a, uint32(kR))) = uint16(zV)
	Kp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	oR = Kp + 2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oR
	ct = kR
	cu = v
	cv = w
	cw = kQ
	cx = F
	cy = G
	c4 = oR
	c5 = cX
	goto j
co:
	dO = cd
	goto cp
cq:
	if dO != 0 {
		k2 = bj
		fY = dO
		ac = ht
		ad = hu
		goto cx
	}
	Kq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	oS = Kq + 7
	oT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cf = base.B2i32(uint64(oS) <= uint64(oT))
	eF = oS
	eG = oT
	goto cr
cs:
	kS = zY
	goto ct
cu:
	zZ = m.G1
	if base.B2i32(zZ == 0)|base.B2i32(g == 13) != 0 {
		goto jv
	}
	dP = bj
jw:
	z2 = m.G1
	if z2 != 0 {
		goto jx
	}
	if dP != 0 {
		bt = dP
		aP = v
		aQ = w
		aR = cf
		aS = F
		aT = G
		bO = eF
		aZ = eG
		goto e
	}
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	kT = z3
jy:
	fX = kT
	goto cv
jv:
	m.StepsLeft = c - 1
	z0 = Fn2129(m, b, 7)
	a = m.M
	c = m.StepsLeft
	z1 = m.G1
	if z1 == 1 {
		h = bj
		i = e
		j = b
		k = v
		l = w
		n = cf
		o = d
		p = F
		q = f
		r = G
		t = eF
		u = eG
		s = 13
		goto a
	}
	dP = z0
	goto jw
jx:
	kT = dP
	goto jy
cw:
	dQ = fX & 255
	if int32(1)<<(uint(dQ)%32)&-14081 == 0 {
		goto jz
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Aa = 92
	*(*uint8)(unsafe.Add(a, uint32(z8+z9))) = uint8(Aa)
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ad = 117
	*(*uint8)(unsafe.Add(a, uint32(Ab+Ac+1))) = uint8(Ad)
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kU = 48
	*(*uint8)(unsafe.Add(a, uint32(Ae+Af+2))) = uint8(kU)
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(Ag+Ah+3))) = uint8(kU)
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kV = 4
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(kV)%32)))+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(Ai+Aj+kV))) = uint8(Ak)
	kW = 5
	oU = 6
	kX = dQ&15 + 17928624
jA:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kZ = kY + Al
	k0 = kZ + kW
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(kX))))
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(k1)
	oV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	oW = oV + oU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oW
	ct = k1
	cu = v
	cv = w
	cw = k0
	cx = kZ
	cy = kY
	c4 = oW
	c5 = oV
	goto j
jz:
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z7 = 92
	*(*uint8)(unsafe.Add(a, uint32(z5+z6))) = uint8(z7)
	kW = 1
	oU = 2
	kX = dQ + 17928592
	goto jA
cy:
	if !(uint32(v) <= 1) {
		k4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
		ab = k4
		am = k4 - 10
		goto cz
	}
	An = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	k3 = An | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(k3)
	bt = k3
	aP = v
	aQ = w
	aR = fY
	aS = F
	aT = G
	bO = ac
	aZ = ad
	goto e
cA:
	switch am {
	case 0:
		z = ab
		H = v
		I = w
		A = am
		B = ac
		C = ad
		goto b
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37:
		gc = ab
		av = w
		cr = am
		hB = ac
		hC = ad
		goto r
	case 3:
		lD = ab
		bq = w
		f9 = am
		eI = ac
		eJ = ad
		goto c7
	case 29:
		goto jB
	case 38:
		lx = ab
		cp = w
		dW = am
		pg = ac
		ph = ad
		goto cZ
	default:
	}
	cg = ab - 118
	switch cg {
	case 0:
		lc = ab
		dR = cg
		o1 = ac
		o2 = ad
		goto cH
	case 1:
		gc = ab
		av = w
		cr = cg
		hB = ac
		hC = ad
		goto r
	case 2:
		li = ab
		bm = cg
		bM = ac
		bN = ad
		goto cP
	default:
		dZ = ab
		ga = w
		gb = cg
		hz = ac
		hA = ad
		goto c9
	}
jB:
	oX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	oY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ch = base.B2i32(uint64(oX) < uint64(oY))
	aY = oX
	eH = oY
	goto cB
cC:
	k5 = Ap
	goto cD
cE:
	Aq = m.G1
	if base.B2i32(Aq == 0)|base.B2i32(g == 14) != 0 {
		goto jC
	}
jD:
	AV = m.G1
	if AV == 0 {
		z = ch
		H = v
		I = w
		A = am
		B = aY
		C = eH
		goto b
	}
	goto cF
jC:
	k6 = 0
	Ar = m.G1
	if Ar == 2 {
		goto jE
	}
	bk = b
	f0 = 39
	f1 = k6
jF:
	Az = m.G1
	AA = m.G1
	if AA == 2 {
		goto jG
	}
	k7 = k6
jH:
	if base.B2i32(Az == 0)|base.B2i32(k7 == 0) != 0 {
		goto jI
	}
	k9 = f1
jJ:
	AJ = m.G1
	if k9|AJ == 0 {
		goto jK
	}
R:
	AU = m.G1
	if AU == 1 {
		h = ch
		i = e
		j = b
		k = v
		l = w
		n = am
		o = d
		p = F
		q = f
		r = G
		t = aY
		u = eH
		s = 14
		goto a
	}
	goto jD
jE:
	As = m.G2
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(As))) = Au - 12
	Av = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(Av)))
	Aw = *(*int32)(unsafe.Add(a, uint32(fZ)))
	Ax = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	Ay = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	bk = Aw
	f0 = Ax
	f1 = Ay
	goto jF
jL:
	AL = m.G2
	AM = *(*int32)(unsafe.Add(a, uint32(AL)))
	*(*int32)(unsafe.Add(a, uint32(AM))) = 0
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP + 4
	AQ = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(AQ)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = bk
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = f0
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = f1
	AR = m.G2
	AS = m.G2
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(AR))) = AT + 12
	goto R
jG:
	AB = m.G2
	AC = m.G2
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	*(*int32)(unsafe.Add(a, uint32(AB))) = AD - 4
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	k7 = AG
	goto jH
jI:
	k8 = 1
	m.StepsLeft = c - 1
	AH = Fn2129(m, bk, k8)
	a = m.M
	c = m.StepsLeft
	AI = m.G1
	if AI == k8 {
		goto jL
	}
	k9 = AH
	goto jJ
jK:
	oZ = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = oZ + 1
	AK = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*uint8)(unsafe.Add(a, uint32(AK+base.I32_wrap_i64(oZ)))) = uint8(f0)
	goto R
cG:
	o0 = aY + 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o0
	la = base.I32_wrap_i64(aY)
	AX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lb = la + AX
	AY = 39
	*(*uint8)(unsafe.Add(a, uint32(lb))) = uint8(AY)
	z = lb
	H = v
	I = w
	A = la
	B = aY
	C = o0
	goto b
cI:
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	o4 = o3 + 6
	Kr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ci = base.B2i32(uint64(o4) < uint64(Kr))
	cY = o3
	cZ = o4
	goto cJ
cK:
	ld = A0
	goto cL
cM:
	A1 = m.G1
	if base.B2i32(A1 == 0)|base.B2i32(g == 15) != 0 {
		goto jM
	}
jN:
	By = m.G1
	if By == 0 {
		z = ci
		H = v
		I = w
		A = dR
		B = cY
		C = cZ
		goto b
	}
	goto cN
jM:
	le = 0
	A2 = m.G1
	if A2 == 2 {
		goto jO
	}
	aM = b
	f3 = 16907893
	bl = 6
	f4 = le
jP:
	Bb = m.G1
	Bc = m.G1
	if Bc == 2 {
		goto jQ
	}
	lf = le
jR:
	if base.B2i32(Bb == 0)|base.B2i32(lf == 0) != 0 {
		goto jS
	}
	lg = f4
jT:
	Bl = m.G1
	if lg|Bl == 0 {
		goto jU
	}
S:
	Bx = m.G1
	if Bx == 1 {
		h = ci
		i = e
		j = b
		k = v
		l = w
		n = dR
		o = d
		p = F
		q = f
		r = G
		t = cY
		u = cZ
		s = 15
		goto a
	}
	goto jN
jO:
	A3 = m.G2
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A3))) = A5 - 16
	A6 = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(A6)))
	A7 = *(*int32)(unsafe.Add(a, uint32(dS)))
	A8 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	A9 = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	Ba = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	aM = A7
	f3 = A8
	bl = A9
	f4 = Ba
	goto jP
jV:
	Bo = m.G2
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	*(*int32)(unsafe.Add(a, uint32(Bp))) = 0
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs + 4
	Bt = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(Bt)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aM
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(dT)+12)) = f4
	Bu = m.G2
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	*(*int32)(unsafe.Add(a, uint32(Bu))) = Bw + 16
	goto S
jQ:
	Bd = m.G2
	Be = m.G2
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	*(*int32)(unsafe.Add(a, uint32(Bd))) = Bf - 4
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	lf = Bi
	goto jR
jS:
	m.StepsLeft = c - 1
	Bj = Fn2129(m, aM, bl)
	a = m.M
	c = m.StepsLeft
	Bk = m.G1
	if Bk == 1 {
		goto jV
	}
	lg = Bj
	goto jT
jU:
	if bl != 0 {
		goto jW
	}
jX:
	Ks = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = Ks + base.I64_extend_i32_u(bl)
	goto S
jW:
	Bm = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	Bn = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	base.MemoryCopy(m, Bm+Bn, f3, bl)
	goto jX
cO:
	BA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f5 = BA + base.I32_wrap_i64(cY)
	BB = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(f5)+4)) = uint16(BB)
	lh = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(f5))) = lh
	Kt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	o5 = Kt + 6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o5
	z = f5
	H = v
	I = w
	A = lh
	B = o5
	C = cZ
	goto b
cQ:
	lj = base.B2i32(3 < uint32(v))
	if lj != 0 {
		cj = lj
		goto cR
	}
	lk = 2
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	ll = BD | lk
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ll)
	z = ll
	H = lk
	I = w
	A = bm
	B = bM
	C = bN
	goto b
cS:
	lm = 0
	o6 = 0
	BF = m.G1
	if BF == 2 {
		goto jY
	}
	at = b
	dU = 16947825
	bn = 4
	o7 = o6
	o8 = o6
jZ:
	BN = m.G1
	if BN == 2 {
		goto j0
	}
	ln = lm
j1:
	BU = m.G1
	BV = m.G1
	if BV != 0 {
		goto j2
	}
	Kw = *(*int64)(unsafe.Add(a, uint32(at)+8))
	o9 = *(*int64)(unsafe.Add(a, uint32(at)+16))
	pa = base.I64_extend_i32_u(bn)
	hv = o9
	hw = pa
	lo = base.B2i32(uint64(o9+pa) < uint64(Kw))
j3:
	if lo != 0 {
		goto j4
	}
	lp = 1
j5:
	if lp != 0 {
		goto j6
	}
j7:
	BZ = m.G1
	if BZ == 0 {
		goto j8
	}
o:
	Ca = m.G1
	if Ca == 1 {
		h = cj
		i = e
		j = b
		k = v
		l = w
		n = bm
		o = d
		p = F
		q = f
		r = G
		t = bM
		u = bN
		s = 16
		goto a
	}
	goto cT
jY:
	BG = m.G2
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = BI - 28
	BJ = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(BJ)))
	BK = *(*int32)(unsafe.Add(a, uint32(ck)))
	BL = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	Ku = *(*int64)(unsafe.Add(a, uint32(ck)+12))
	Kv = *(*int64)(unsafe.Add(a, uint32(ck)+20))
	BM = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	at = BK
	dU = BM
	bn = BL
	o7 = Ku
	o8 = Kv
	goto jZ
j9:
	B1 = m.G2
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(B2))) = 0
	B3 = m.G2
	B4 = m.G2
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	*(*int32)(unsafe.Add(a, uint32(B3))) = B5 + 4
	B6 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(B6)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = at
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(cl)+12)) = hv
	*(*int64)(unsafe.Add(a, uint32(cl)+20)) = hw
	B7 = m.G2
	B8 = m.G2
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	*(*int32)(unsafe.Add(a, uint32(B7))) = B9 + 28
	goto o
j0:
	BO = m.G2
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ - 4
	BR = m.G2
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)))
	ln = BT
	goto j1
j2:
	hv = o7
	hw = o8
	lo = lm
	goto j3
j4:
	lp = BU
	goto j5
j6:
	BW = m.G1
	lq = 0
	if base.B2i32(BW == lq)|base.B2i32(ln == lq) != 0 {
		goto ka
	}
kb:
	BY = m.G1
	if BY == 0 {
		goto o
	}
	goto j7
ka:
	m.StepsLeft = c - 1
	Fn2106(m, at, dU, bn)
	a = m.M
	c = m.StepsLeft
	BX = m.G1
	if BX == 1 {
		goto j9
	}
	goto kb
j8:
	if bn != 0 {
		goto kc
	}
kd:
	Kx = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = hw + Kx
	goto o
kc:
	B0 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	base.MemoryCopy(m, B0+base.I32_wrap_i64(hv), dU, bn)
	goto kd
cU:
	cm = w
	goto cV
cW:
	lr = 2
	ls = 0
	pb = 0
	Cd = m.G1
	if Cd == lr {
		goto ke
	}
	au = b
	dV = cm
	bo = lr
	pc = pb
	pd = pb
kf:
	Cl = m.G1
	if Cl == 2 {
		goto kg
	}
	lt = ls
kh:
	Cs = m.G1
	Ct = m.G1
	if Ct != 0 {
		goto ki
	}
	KA = *(*int64)(unsafe.Add(a, uint32(au)+8))
	pe = *(*int64)(unsafe.Add(a, uint32(au)+16))
	pf = base.I64_extend_i32_u(bo)
	hx = pe
	hy = pf
	lu = base.B2i32(uint64(pe+pf) < uint64(KA))
kj:
	if lu != 0 {
		goto kk
	}
	lv = 1
kl:
	if lv != 0 {
		goto km
	}
kn:
	Cx = m.G1
	if Cx == 0 {
		goto ko
	}
p:
	CI = m.G1
	if CI == 1 {
		h = cj
		i = e
		j = b
		k = v
		l = cm
		n = bm
		o = d
		p = F
		q = f
		r = G
		t = bM
		u = bN
		s = 17
		goto a
	}
	goto cX
ke:
	Ce = m.G2
	Cf = m.G2
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)))
	*(*int32)(unsafe.Add(a, uint32(Ce))) = Cg - 28
	Ch = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(Ch)))
	Ci = *(*int32)(unsafe.Add(a, uint32(cn)))
	Cj = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	Ky = *(*int64)(unsafe.Add(a, uint32(cn)+12))
	Kz = *(*int64)(unsafe.Add(a, uint32(cn)+20))
	Ck = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	au = Ci
	dV = Ck
	bo = Cj
	pc = Ky
	pd = Kz
	goto kf
kp:
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(CA))) = 0
	CB = m.G2
	CC = m.G2
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	*(*int32)(unsafe.Add(a, uint32(CB))) = CD + 4
	CE = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(CE)))
	*(*int32)(unsafe.Add(a, uint32(co))) = au
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(co)+12)) = hx
	*(*int64)(unsafe.Add(a, uint32(co)+20)) = hy
	CF = m.G2
	CG = m.G2
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	*(*int32)(unsafe.Add(a, uint32(CF))) = CH + 28
	goto p
kg:
	Cm = m.G2
	Cn = m.G2
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = Co - 4
	Cp = m.G2
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	lt = Cr
	goto kh
ki:
	hx = pc
	hy = pd
	lu = ls
	goto kj
kk:
	lv = Cs
	goto kl
km:
	Cu = m.G1
	lw = 0
	if base.B2i32(Cu == lw)|base.B2i32(lt == lw) != 0 {
		goto kq
	}
kr:
	Cw = m.G1
	if Cw == 0 {
		goto p
	}
	goto kn
kq:
	m.StepsLeft = c - 1
	Fn2106(m, au, dV, bo)
	a = m.M
	c = m.StepsLeft
	Cv = m.G1
	if Cv == 1 {
		goto kp
	}
	goto kr
ko:
	if bo != 0 {
		goto ks
	}
kt:
	KB = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = hy + KB
	goto p
ks:
	Cy = *(*int32)(unsafe.Add(a, uint32(au)+4))
	base.MemoryCopy(m, Cy+base.I32_wrap_i64(hx), dV, bo)
	goto kt
cY:
	z = cj
	H = v - 2
	I = cm
	A = bm
	B = bM
	C = bN
	goto b
c0:
	pi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	pj = pi + 6
	KC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cq = base.B2i32(uint64(pj) < uint64(KC))
	c0 = pi
	c1 = pj
	goto c1
c2:
	ly = CL
	goto c3
c4:
	CM = m.G1
	if base.B2i32(CM == 0)|base.B2i32(g == 18) != 0 {
		goto ku
	}
kv:
	Dj = m.G1
	if Dj == 0 {
		z = cq
		H = v
		I = cp
		A = dW
		B = c0
		C = c1
		goto b
	}
	goto c5
ku:
	lz = 0
	CN = m.G1
	if CN == 2 {
		goto kw
	}
	aN = b
	f6 = 16948034
	bp = 6
	f7 = lz
kx:
	CW = m.G1
	CX = m.G1
	if CX == 2 {
		goto ky
	}
	lA = lz
kz:
	if base.B2i32(CW == 0)|base.B2i32(lA == 0) != 0 {
		goto kA
	}
	lB = f7
kB:
	C6 = m.G1
	if lB|C6 == 0 {
		goto kC
	}
T:
	Di = m.G1
	if Di == 1 {
		h = cq
		i = e
		j = b
		k = v
		l = cp
		n = dW
		o = d
		p = F
		q = f
		r = G
		t = c0
		u = c1
		s = 18
		goto a
	}
	goto kv
kw:
	CO = m.G2
	CP = m.G2
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	*(*int32)(unsafe.Add(a, uint32(CO))) = CQ - 16
	CR = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(CR)))
	CS = *(*int32)(unsafe.Add(a, uint32(dX)))
	CT = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	CU = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	CV = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	aN = CS
	f6 = CT
	bp = CU
	f7 = CV
	goto kx
kD:
	C9 = m.G2
	Da = *(*int32)(unsafe.Add(a, uint32(C9)))
	*(*int32)(unsafe.Add(a, uint32(Da))) = 0
	Db = m.G2
	Dc = m.G2
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)))
	*(*int32)(unsafe.Add(a, uint32(Db))) = Dd + 4
	De = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(De)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aN
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = f6
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = f7
	Df = m.G2
	Dg = m.G2
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	*(*int32)(unsafe.Add(a, uint32(Df))) = Dh + 16
	goto T
ky:
	CY = m.G2
	CZ = m.G2
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)))
	*(*int32)(unsafe.Add(a, uint32(CY))) = C0 - 4
	C1 = m.G2
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	lA = C3
	goto kz
kA:
	m.StepsLeft = c - 1
	C4 = Fn2129(m, aN, bp)
	a = m.M
	c = m.StepsLeft
	C5 = m.G1
	if C5 == 1 {
		goto kD
	}
	lB = C4
	goto kB
kC:
	if bp != 0 {
		goto kE
	}
kF:
	KD = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = KD + base.I64_extend_i32_u(bp)
	goto T
kE:
	C7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	C8 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	base.MemoryCopy(m, C7+C8, f6, bp)
	goto kF
c6:
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f8 = Dl + base.I32_wrap_i64(c0)
	Dm = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(f8)+4)) = uint16(Dm)
	lC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(f8))) = lC
	KE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	pk = KE + 6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = pk
	z = f8
	H = v
	I = cp
	A = lC
	B = pk
	C = c1
	goto b
c8:
	lE = base.B2i32(v != 2)
	if lE == 0 {
		goto kG
	}
	lF = bq + 1
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+2)))
	lH = base.B2i32(lG == 10)
	if lG == 10 {
		goto kH
	}
	lI = bq
kI:
	z = lH
	H = v - lH
	I = lI
	A = lF
	B = eI
	C = eJ
	goto b
kG:
	z = lE
	H = 2
	I = bq
	A = f9
	B = eI
	C = eJ
	goto b
kH:
	lI = lF
	goto kI
da:
	lJ = base.B2i32(dZ == 226)
	if dZ == 226 {
		lS = lJ
		bs = ga
		gf = gb
		hD = hz
		hE = hA
		goto dj
	}
	lK = lJ
	goto db
dc:
	pl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	pm = pl + 2
	KF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cs = base.B2i32(uint64(pm) < uint64(KF))
	c2 = pl
	c3 = pm
	goto dd
de:
	lL = Dq
	goto df
dg:
	Dr = m.G1
	if base.B2i32(Dr == 0)|base.B2i32(g == 19) != 0 {
		goto kJ
	}
kK:
	DY = m.G1
	if DY == 0 {
		z = cs
		H = v
		I = av
		A = cr
		B = c2
		C = c3
		goto b
	}
	goto dh
kJ:
	lM = 2
	lN = 0
	Ds = m.G1
	if Ds == lM {
		goto kL
	}
	aO = b
	gd = av
	br = lM
	ge = lN
kM:
	DB = m.G1
	DC = m.G1
	if DC == 2 {
		goto kN
	}
	lO = lN
kO:
	if base.B2i32(DB == 0)|base.B2i32(lO == 0) != 0 {
		goto kP
	}
	lP = ge
kQ:
	DL = m.G1
	if lP|DL == 0 {
		goto kR
	}
U:
	DX = m.G1
	if DX == 1 {
		h = cs
		i = e
		j = b
		k = v
		l = av
		n = cr
		o = d
		p = F
		q = f
		r = G
		t = c2
		u = c3
		s = 19
		goto a
	}
	goto kK
kL:
	Dt = m.G2
	Du = m.G2
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)))
	*(*int32)(unsafe.Add(a, uint32(Dt))) = Dv - 16
	Dw = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(Dw)))
	Dx = *(*int32)(unsafe.Add(a, uint32(d0)))
	Dy = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	Dz = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	DA = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	aO = Dx
	gd = Dy
	br = Dz
	ge = DA
	goto kM
kS:
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	*(*int32)(unsafe.Add(a, uint32(DP))) = 0
	DQ = m.G2
	DR = m.G2
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	*(*int32)(unsafe.Add(a, uint32(DQ))) = DS + 4
	DT = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(DT)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = aO
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(d1)+12)) = ge
	DU = m.G2
	DV = m.G2
	DW = *(*int32)(unsafe.Add(a, uint32(DV)))
	*(*int32)(unsafe.Add(a, uint32(DU))) = DW + 16
	goto U
kN:
	DD = m.G2
	DE = m.G2
	DF = *(*int32)(unsafe.Add(a, uint32(DE)))
	*(*int32)(unsafe.Add(a, uint32(DD))) = DF - 4
	DG = m.G2
	DH = *(*int32)(unsafe.Add(a, uint32(DG)))
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	lO = DI
	goto kO
kP:
	m.StepsLeft = c - 1
	DJ = Fn2129(m, aO, br)
	a = m.M
	c = m.StepsLeft
	DK = m.G1
	if DK == 1 {
		goto kS
	}
	lP = DJ
	goto kQ
kR:
	if br != 0 {
		goto kT
	}
kU:
	KG = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = KG + base.I64_extend_i32_u(br)
	goto U
kT:
	DM = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	DN = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	base.MemoryCopy(m, DM+DN, gd, br)
	goto kU
di:
	D0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lQ = D0 + base.I32_wrap_i64(c2)
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	*(*uint16)(unsafe.Add(a, uint32(lQ))) = uint16(lR)
	KH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	pn = KH + 2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = pn
	z = lQ
	H = v
	I = av
	A = lR
	B = pn
	C = c3
	goto b
dk:
	if uint32(v) < 4 {
		goto V
	}
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+2)))
	if D2 != 128 {
		goto V
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	D3 = base.B2i32(lT&254 == 168)
	if lT&254 == 168 {
		goto kV
	}
V:
	lU = 2
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	lV = D4 | lU
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(lV)
	z = lV
	H = lU
	I = bs
	A = gf
	B = hD
	C = hE
	goto b
kV:
	lW = 2
	lX = D3
	lY = v - lW
	lZ = bs + lW
	goto dl
dm:
	l3 = 2
	l4 = I + l3
	gg = H - l3
	if gg != 0 {
		fK = z
		ak = gg
		ah = l4
		fL = A
		fM = F
		aI = G
		eD = B
		eE = C
		goto q
	}
	bt = z
	aP = gg
	aQ = l4
	aR = A
	aS = F
	aT = G
	bO = B
	aZ = C
	goto e
dn:
	l5 = 1
	l6 = cv + l5
	gh = cu - l5
	if gh != 0 {
		fK = ct
		ak = gh
		ah = l6
		fL = cw
		fM = cx
		aI = cy
		eD = c4
		eE = c5
		goto q
	}
	l7 = gh
	l8 = l6
	goto do
dp:
	po = *(*int64)(unsafe.Add(a, uint32(b)+16))
	KI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	d2 = base.B2i32(uint64(po) < uint64(KI))
	c6 = po
	goto dq
dr:
	l9 = D8
	goto ds
dt:
	D9 = m.G1
	if base.B2i32(D9 == 0)|base.B2i32(g == 20) != 0 {
		goto kW
	}
kX:
	EE = m.G1
	if EE == 0 {
		L = e
		N = d
		O = f
		goto c
	}
	goto du
kW:
	ma = 0
	Ea = m.G1
	if Ea == 2 {
		goto kY
	}
	bu = b
	gj = 34
	gk = ma
kZ:
	Ei = m.G1
	Ej = m.G1
	if Ej == 2 {
		goto k0
	}
	mb = ma
k1:
	if base.B2i32(Ei == 0)|base.B2i32(mb == 0) != 0 {
		goto k2
	}
	md = gk
k3:
	Es = m.G1
	if md|Es == 0 {
		goto k4
	}
W:
	ED = m.G1
	if ED == 1 {
		h = d2
		i = e
		j = b
		k = aP
		l = aQ
		n = aR
		o = d
		p = aS
		q = f
		r = aT
		t = c6
		u = aZ
		s = 20
		goto a
	}
	goto kX
kY:
	Eb = m.G2
	Ec = m.G2
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
	*(*int32)(unsafe.Add(a, uint32(Eb))) = Ed - 12
	Ee = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(Ee)))
	Ef = *(*int32)(unsafe.Add(a, uint32(gi)))
	Eg = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	Eh = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	bu = Ef
	gj = Eg
	gk = Eh
	goto kZ
k5:
	Eu = m.G2
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)))
	*(*int32)(unsafe.Add(a, uint32(Ev))) = 0
	Ew = m.G2
	Ex = m.G2
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = Ey + 4
	Ez = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(Ez)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bu
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = gj
	*(*int32)(unsafe.Add(a, uint32(gl)+8)) = gk
	EA = m.G2
	EB = m.G2
	EC = *(*int32)(unsafe.Add(a, uint32(EB)))
	*(*int32)(unsafe.Add(a, uint32(EA))) = EC + 12
	goto W
k0:
	Ek = m.G2
	El = m.G2
	Em = *(*int32)(unsafe.Add(a, uint32(El)))
	*(*int32)(unsafe.Add(a, uint32(Ek))) = Em - 4
	En = m.G2
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)))
	mb = Ep
	goto k1
k2:
	mc = 1
	m.StepsLeft = c - 1
	Eq = Fn2129(m, bu, mc)
	a = m.M
	c = m.StepsLeft
	Er = m.G1
	if Er == mc {
		goto k5
	}
	md = Eq
	goto k3
k4:
	pp = *(*int64)(unsafe.Add(a, uint32(bu)+16))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = pp + 1
	Et = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*uint8)(unsafe.Add(a, uint32(Et+base.I32_wrap_i64(pp)))) = uint8(gj)
	goto W
dv:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6 + 1
	EG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	EH = 34
	*(*uint8)(unsafe.Add(a, uint32(EG+base.I32_wrap_i64(c6)))) = uint8(EH)
	L = e
	N = d
	O = f
	goto c
dw:
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	EK = EJ | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(EK)
	L = e
	N = d
	O = f
	goto c
dy:
	pr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	KJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cF = base.B2i32(uint64(pr) < uint64(KJ))
	ax = pr
	goto dz
dA:
	mf = EM
	goto dB
dC:
	EN = m.G1
	if base.B2i32(EN == 0)|base.B2i32(g == 21) != 0 {
		goto k6
	}
k7:
	Fi = m.G1
	if Fi == 0 {
		mo = cF
		mp = d3
		goto dG
	}
	goto dD
k6:
	mg = 0
	EO = m.G1
	if EO == 2 {
		goto k8
	}
	bv = b
	gq = 123
	gr = mg
k9:
	EW = m.G1
	EX = m.G1
	if EX == 2 {
		goto la
	}
	mh = mg
lb:
	if base.B2i32(EW == 0)|base.B2i32(mh == 0) != 0 {
		goto lc
	}
	mj = gr
ld:
	E6 = m.G1
	if mj|E6 == 0 {
		goto le
	}
X:
	Fh = m.G1
	if Fh == 1 {
		h = Q
		i = e
		j = b
		k = cF
		l = d3
		n = gm
		o = d
		p = gn
		q = f
		r = an
		t = ax
		u = ap
		s = 21
		goto a
	}
	goto k7
k8:
	EP = m.G2
	EQ = m.G2
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)))
	*(*int32)(unsafe.Add(a, uint32(EP))) = ER - 12
	ES = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(ES)))
	ET = *(*int32)(unsafe.Add(a, uint32(gp)))
	EU = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	EV = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	bv = ET
	gq = EU
	gr = EV
	goto k9
lf:
	E8 = m.G2
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)))
	*(*int32)(unsafe.Add(a, uint32(E9))) = 0
	Fa = m.G2
	Fb = m.G2
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)))
	*(*int32)(unsafe.Add(a, uint32(Fa))) = Fc + 4
	Fd = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(Fd)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = bv
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(gs)+8)) = gr
	Fe = m.G2
	Ff = m.G2
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	*(*int32)(unsafe.Add(a, uint32(Fe))) = Fg + 12
	goto X
la:
	EY = m.G2
	EZ = m.G2
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	*(*int32)(unsafe.Add(a, uint32(EY))) = E0 - 4
	E1 = m.G2
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)))
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)))
	mh = E3
	goto lb
lc:
	mi = 1
	m.StepsLeft = c - 1
	E4 = Fn2129(m, bv, mi)
	a = m.M
	c = m.StepsLeft
	E5 = m.G1
	if E5 == mi {
		goto lf
	}
	mj = E4
	goto ld
le:
	ps = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = ps + 1
	E7 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	*(*uint8)(unsafe.Add(a, uint32(E7+base.I32_wrap_i64(ps)))) = uint8(gq)
	goto X
dE:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax + 1
	mk = base.I32_wrap_i64(ax)
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ml = mk + Fk
	Fl = 123
	*(*uint8)(unsafe.Add(a, uint32(ml))) = uint8(Fl)
	mm = ml
	mn = mk
	goto dF
dH:
	Fn = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+32)))
	gt = Fn + 1
	*(*uint16)(unsafe.Add(a, uint32(Q)+32)) = uint16(gt)
	mq = e + f
	d4 = base.B2i32(uint32(gt&65535) < 1001)
	gu = gt
	aU = mq
	V = d + mq
	goto dI
dJ:
	if d4 != 0 {
		mB = d4
		mC = gu
		gB = an
		hH = ax
		goto d4
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(gv)+20)) = 1
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	Fq = Fp | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(Fq)
	Fr = *(*int32)(unsafe.Add(a, uint32(gv)))
	d5 = Fr
	d6 = gv
	goto dK
dL:
	mr = 1
	m.StepsLeft = c - 1
	Ft = Fn1648(m, d5, 16833517, -1, mr, -1)
	a = m.M
	c = m.StepsLeft
	Fu = m.G1
	if Fu == mr {
		h = Q
		i = e
		j = b
		k = d5
		l = d6
		n = aU
		o = d
		p = V
		q = f
		r = an
		t = ax
		u = ap
		s = 22
		goto a
	}
	ms = Ft
	goto dM
dN:
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	d7 = Fw
	goto dO
dP:
	if d7 != 0 {
		gy = d7
		gz = d6
		gA = an
		hG = ax
		goto s
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d8 = Fy - 8
	hF = *(*int64)(unsafe.Add(a, uint32(d8)))
	mt = base.B2i32(uint64(hF) < 2)
	if mt != 0 {
		Fz = *(*int32)(unsafe.Add(a, _consts[9]))
		d9 = base.B2i32(Fz == 0)
		bw = d8
		eK = hF
		goto dQ
	}
	pt = hF - 1
	*(*int64)(unsafe.Add(a, uint32(d8))) = pt
	gy = mt
	gz = d8
	gA = an
	hG = pt
	goto s
dR:
	if d9 != 0 {
		my = d9
		gx = an
		goto dX
	}
	FB = *(*int32)(unsafe.Add(a, _consts[10]))
	ea = FB
	goto dS
dT:
	m.StepsLeft = c - 1
	FD = m.T0[ea].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	c = m.StepsLeft
	FE = m.G1
	if FE == 1 {
		h = Q
		i = e
		j = b
		k = ea
		l = bw
		n = aU
		o = d
		p = V
		q = f
		r = an
		t = eK
		u = ap
		s = 23
		goto a
	}
	gw = FD
	goto dU
dV:
	FG = 18703064
	mu = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = mu - gw
	FH = 18703100
	FI = *(*int32)(unsafe.Add(a, _consts[12]))
	mv = FI - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = mv
	mw = mv
	mx = mu
	goto dW
dY:
	FK = *(*int32)(unsafe.Add(a, _consts[13]))
	eb = FK
	goto dZ
d0:
	m.StepsLeft = c - 1
	m.T0[eb].(func(*base.Module, int32))(m, bw)
	a = m.M
	c = m.StepsLeft
	FM = m.G1
	if FM == 1 {
		h = Q
		i = e
		j = b
		k = eb
		l = bw
		n = aU
		o = d
		p = V
		q = f
		r = gx
		t = eK
		u = ap
		s = 24
		goto a
	}
	goto d1
d2:
	FO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(FO)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	mz = b + 26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mz
	mA = mz
	goto d3
d5:
	ec = base.B2i32(uint32(V) <= uint32(aU))
	gC = 0
	goto d6
d7:
	if ec != 0 {
		mW = ec
		ee = gC
		ef = aU
		gJ = gB
		px = hH
		goto es
	}
	mD = 0
	goto d8
ea:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if mF != 0 {
		mS = mF
		gI = aV
		mT = cG
		mU = ed
		pw = eL
		goto ep
	}
	if aV&1 != 0 {
		goto lg
	}
	mG = 58
lh:
	bx = mG
	goto eb
lg:
	mG = 44
	goto lh
ec:
	m.StepsLeft = c - 1
	FT = Fn2134(m, Q, cG, b)
	a = m.M
	c = m.StepsLeft
	FU = m.G1
	if FU == 1 {
		h = Q
		i = e
		j = b
		k = bx
		l = aV
		n = cG
		o = d
		p = V
		q = f
		r = ed
		t = eL
		u = ap
		s = 25
		goto a
	}
	by = FT
	goto ed
ee:
	pu = *(*int64)(unsafe.Add(a, uint32(b)+16))
	KK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cH = base.B2i32(uint64(pu) < uint64(KK))
	bP = pu
	goto ef
eg:
	mH = FW
	goto eh
ei:
	FX = m.G1
	if base.B2i32(FX == 0)|base.B2i32(g == 26) != 0 {
		goto li
	}
lj:
	Gs = m.G1
	if Gs == 0 {
		gH = cH
		goto em
	}
	goto ej
li:
	mI = 0
	FY = m.G1
	if FY == 2 {
		goto lk
	}
	bz = b
	gE = bx
	gF = mI
ll:
	F6 = m.G1
	F7 = m.G1
	if F7 == 2 {
		goto lm
	}
	mJ = mI
ln:
	if base.B2i32(F6 == 0)|base.B2i32(mJ == 0) != 0 {
		goto lo
	}
	mL = gF
lp:
	Gg = m.G1
	if mL|Gg == 0 {
		goto lq
	}
Y:
	Gr = m.G1
	if Gr == 1 {
		h = Q
		i = e
		j = b
		k = bx
		l = aV
		n = by
		o = d
		p = V
		q = f
		r = cH
		t = bP
		u = ap
		s = 26
		goto a
	}
	goto lj
lk:
	FZ = m.G2
	F0 = m.G2
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	*(*int32)(unsafe.Add(a, uint32(FZ))) = F1 - 12
	F2 = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(F2)))
	F3 = *(*int32)(unsafe.Add(a, uint32(gD)))
	F4 = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	F5 = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	bz = F3
	gE = F4
	gF = F5
	goto ll
lr:
	Gi = m.G2
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)))
	*(*int32)(unsafe.Add(a, uint32(Gj))) = 0
	Gk = m.G2
	Gl = m.G2
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)))
	*(*int32)(unsafe.Add(a, uint32(Gk))) = Gm + 4
	Gn = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(Gn)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bz
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(gG)+8)) = gF
	Go = m.G2
	Gp = m.G2
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gq + 12
	goto Y
lm:
	F8 = m.G2
	F9 = m.G2
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(F8))) = Ga - 4
	Gb = m.G2
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)))
	mJ = Gd
	goto ln
lo:
	mK = 1
	m.StepsLeft = c - 1
	Ge = Fn2129(m, bz, mK)
	a = m.M
	c = m.StepsLeft
	Gf = m.G1
	if Gf == mK {
		goto lr
	}
	mL = Ge
	goto lp
lq:
	pv = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(bz)+16)) = pv + 1
	Gh = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	*(*uint8)(unsafe.Add(a, uint32(Gh+base.I32_wrap_i64(pv)))) = uint8(gE)
	goto Y
ek:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP + 1
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mM = Gu + base.I32_wrap_i64(bP)
	*(*uint8)(unsafe.Add(a, uint32(mM))) = uint8(bx)
	mN = mM
	goto el
en:
	mO = aV + 1
	mP = base.B2i32(uint32(by) < uint32(V))
	if uint32(by) < uint32(V) {
		mE = mP
		aV = mO
		cG = by
		ed = gH
		eL = bP
		goto d9
	}
	mQ = mP
	mR = mO
	goto eo
eq:
	mV = gI
	goto er
et:
	Gy = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+32)))
	mX = Gy - 1
	*(*uint16)(unsafe.Add(a, uint32(Q)+32)) = uint16(mX)
	mY = 0
	if base.B2i32(ee == mY)&base.B2i32(uint32(ef) <= uint32(V)) == mY {
		goto ls
	}
lt:
	if d == 0 {
		goto lu
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+16))
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if GB != 0 {
		eM = py
		goto Z
	}
	pz = py - 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = pz
	eM = pz
Z:
	KM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eg = base.B2i32(uint64(eM) < uint64(KM))
	gK = mX
	c9 = eM
	goto eu
ls:
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	GA = Gz | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(GA)
	goto lt
lu:
	KL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	eM = KL
	goto Z
ev:
	mZ = GC
	goto ew
ex:
	GD = m.G1
	if base.B2i32(GD == 0)|base.B2i32(g == 27) != 0 {
		goto lv
	}
lw:
	Hb = m.G1
	if Hb == 0 {
		L = e
		N = d
		O = f
		goto c
	}
	goto ey
lv:
	m0 = 0
	GE = m.G1
	if GE == 2 {
		goto lx
	}
	bA = b
	gM = 125
	gN = m0
ly:
	GM = m.G1
	GN = m.G1
	if GN == 2 {
		goto lz
	}
	m1 = m0
lA:
	if base.B2i32(GM == 0)|base.B2i32(m1 == 0) != 0 {
		goto lB
	}
	m3 = gN
lC:
	GW = m.G1
	if m3|GW == 0 {
		goto lD
	}
aa:
	Ha = m.G1
	if Ha == 1 {
		h = eg
		i = e
		j = b
		k = gK
		l = ee
		n = ef
		o = d
		p = V
		q = f
		r = gJ
		t = c9
		u = ap
		s = 27
		goto a
	}
	goto lw
lx:
	GF = m.G2
	GG = m.G2
	GH = *(*int32)(unsafe.Add(a, uint32(GG)))
	*(*int32)(unsafe.Add(a, uint32(GF))) = GH - 12
	GI = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(GI)))
	GJ = *(*int32)(unsafe.Add(a, uint32(gL)))
	GK = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	GL = *(*int32)(unsafe.Add(a, uint32(gL)+8))
	bA = GJ
	gM = GK
	gN = GL
	goto ly
lE:
	GY = m.G2
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)))
	*(*int32)(unsafe.Add(a, uint32(GZ))) = 0
	G3 = m.G2
	G4 = m.G2
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)))
	*(*int32)(unsafe.Add(a, uint32(G3))) = G5 + 4
	G6 = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(G6)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bA
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = gM
	*(*int32)(unsafe.Add(a, uint32(gO)+8)) = gN
	G7 = m.G2
	G8 = m.G2
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)))
	*(*int32)(unsafe.Add(a, uint32(G7))) = G9 + 12
	goto aa
lz:
	GO = m.G2
	GP = m.G2
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)))
	*(*int32)(unsafe.Add(a, uint32(GO))) = GQ - 4
	GR = m.G2
	GS = *(*int32)(unsafe.Add(a, uint32(GR)))
	GT = *(*int32)(unsafe.Add(a, uint32(GS)))
	m1 = GT
	goto lA
lB:
	m2 = 1
	m.StepsLeft = c - 1
	GU = Fn2129(m, bA, m2)
	a = m.M
	c = m.StepsLeft
	GV = m.G1
	if GV == m2 {
		goto lE
	}
	m3 = GU
	goto lC
lD:
	pA = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = pA + 1
	GX = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*uint8)(unsafe.Add(a, uint32(GX+base.I32_wrap_i64(pA)))) = uint8(gM)
	goto aa
ez:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c9 + 1
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	He = 125
	*(*uint8)(unsafe.Add(a, uint32(Hd+base.I32_wrap_i64(c9)))) = uint8(He)
	L = e
	N = d
	O = f
	goto c
eB:
	pC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	KN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cI = base.B2i32(uint64(pC) < uint64(KN))
	ay = pC
	goto eC
eD:
	m5 = Hg
	goto eE
eF:
	Hh = m.G1
	if base.B2i32(Hh == 0)|base.B2i32(g == 28) != 0 {
		goto lF
	}
lG:
	HM = m.G1
	if HM == 0 {
		ne = cI
		nf = eh
		goto eJ
	}
	goto eG
lF:
	m6 = 0
	Hi = m.G1
	if Hi == 2 {
		goto lH
	}
	bB = b
	gR = 91
	gS = m6
lI:
	Hq = m.G1
	Hr = m.G1
	if Hr == 2 {
		goto lJ
	}
	m7 = m6
lK:
	if base.B2i32(Hq == 0)|base.B2i32(m7 == 0) != 0 {
		goto lL
	}
	m9 = gS
lM:
	HA = m.G1
	if m9|HA == 0 {
		goto lN
	}
ab:
	HL = m.G1
	if HL == 1 {
		h = R
		i = e
		j = b
		k = cI
		l = eh
		n = gP
		o = d
		p = ei
		q = f
		r = ao
		t = ay
		u = aq
		s = 28
		goto a
	}
	goto lG
lH:
	Hj = m.G2
	Hk = m.G2
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)))
	*(*int32)(unsafe.Add(a, uint32(Hj))) = Hl - 12
	Hm = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(Hm)))
	Hn = *(*int32)(unsafe.Add(a, uint32(gQ)))
	Ho = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	Hp = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	bB = Hn
	gR = Ho
	gS = Hp
	goto lI
lO:
	HC = m.G2
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	*(*int32)(unsafe.Add(a, uint32(HD))) = 0
	HE = m.G2
	HF = m.G2
	HG = *(*int32)(unsafe.Add(a, uint32(HF)))
	*(*int32)(unsafe.Add(a, uint32(HE))) = HG + 4
	HH = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(HH)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = bB
	*(*int32)(unsafe.Add(a, uint32(gT)+4)) = gR
	*(*int32)(unsafe.Add(a, uint32(gT)+8)) = gS
	HI = m.G2
	HJ = m.G2
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)))
	*(*int32)(unsafe.Add(a, uint32(HI))) = HK + 12
	goto ab
lJ:
	Hs = m.G2
	Ht = m.G2
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)))
	*(*int32)(unsafe.Add(a, uint32(Hs))) = Hu - 4
	Hv = m.G2
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)))
	m7 = Hx
	goto lK
lL:
	m8 = 1
	m.StepsLeft = c - 1
	Hy = Fn2129(m, bB, m8)
	a = m.M
	c = m.StepsLeft
	Hz = m.G1
	if Hz == m8 {
		goto lO
	}
	m9 = Hy
	goto lM
lN:
	pD = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	*(*int64)(unsafe.Add(a, uint32(bB)+16)) = pD + 1
	HB = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*uint8)(unsafe.Add(a, uint32(HB+base.I32_wrap_i64(pD)))) = uint8(gR)
	goto ab
eH:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay + 1
	na = base.I32_wrap_i64(ay)
	HO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nb = na + HO
	HP = 91
	*(*uint8)(unsafe.Add(a, uint32(nb))) = uint8(HP)
	nc = nb
	nd = na
	goto eI
eK:
	HR = int32(*(*uint16)(unsafe.Add(a, uint32(R)+32)))
	ng = HR + 1
	*(*uint16)(unsafe.Add(a, uint32(R)+32)) = uint16(ng)
	nh = e + f
	ej = base.B2i32(uint32(ng&65535) < 1001)
	W = d + nh
	aW = nh
	goto eL
eM:
	if ej != 0 {
		nr = ej
		cK = ei
		hK = ay
		goto e7
	}
	ni = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ni)+20)) = 1
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	nj = HT | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(nj)
	HU = *(*int32)(unsafe.Add(a, uint32(ni)))
	ek = HU
	cJ = nj
	goto eN
eO:
	nk = 1
	m.StepsLeft = c - 1
	HW = Fn1648(m, ek, 16833517, -1, nk, -1)
	a = m.M
	c = m.StepsLeft
	HX = m.G1
	if HX == nk {
		h = R
		i = e
		j = b
		k = ek
		l = W
		n = aW
		o = d
		p = cJ
		q = f
		r = ao
		t = ay
		u = aq
		s = 29
		goto a
	}
	nl = HW
	goto eP
eQ:
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	el = HZ
	goto eR
eS:
	if el != 0 {
		gV = el
		gW = cJ
		hJ = ay
		goto t
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	em = H1 - 8
	hI = *(*int64)(unsafe.Add(a, uint32(em)))
	if !(2 <= uint64(hI)) {
		H2 = *(*int32)(unsafe.Add(a, _consts[9]))
		bC = em
		en = base.B2i32(H2 == 0)
		eN = hI
		goto eT
	}
	pE = hI - 1
	*(*int64)(unsafe.Add(a, uint32(em))) = pE
	gV = em
	gW = cJ
	hJ = pE
	goto t
eU:
	if en != 0 {
		no = en
		goto e0
	}
	H4 = *(*int32)(unsafe.Add(a, _consts[10]))
	eo = H4
	goto eV
eW:
	m.StepsLeft = c - 1
	H6 = m.T0[eo].(func(*base.Module, int32) int32)(m, bC)
	a = m.M
	c = m.StepsLeft
	H7 = m.G1
	if H7 == 1 {
		h = R
		i = e
		j = b
		k = bC
		l = W
		n = aW
		o = d
		p = eo
		q = f
		r = ao
		t = eN
		u = aq
		s = 30
		goto a
	}
	gU = H6
	goto eX
eY:
	H9 = 18703064
	Ia = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = Ia - gU
	Ib = 18703100
	Ic = *(*int32)(unsafe.Add(a, _consts[12]))
	nm = Ic - 1
	*(*int32)(unsafe.Add(a, _consts[12])) = nm
	nn = nm
	goto eZ
e1:
	Ie = *(*int32)(unsafe.Add(a, _consts[13]))
	ep = Ie
	goto e2
e3:
	m.StepsLeft = c - 1
	m.T0[ep].(func(*base.Module, int32))(m, bC)
	a = m.M
	c = m.StepsLeft
	Ig = m.G1
	if Ig == 1 {
		h = R
		i = e
		j = b
		k = bC
		l = W
		n = aW
		o = d
		p = ep
		q = f
		r = ao
		t = eN
		u = aq
		s = 31
		goto a
	}
	goto e4
e5:
	Ii = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(Ii)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	np = b + 26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = np
	nq = np
	goto e6
e8:
	eq = nr
	goto e9
fa:
	ns = Ij
	goto fb
fd:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if gX != 0 {
		g3 = gX
		cN = cL
		hL = eO
		goto u
	}
	gY = gX
	goto fe
ff:
	m.StepsLeft = c - 1
	In = Fn2134(m, R, cL, b)
	a = m.M
	c = m.StepsLeft
	Io = m.G1
	if Io == 1 {
		h = R
		i = e
		j = b
		k = gY
		l = W
		n = cL
		o = d
		p = cK
		q = f
		r = ao
		t = eO
		u = aq
		s = 32
		goto a
	}
	bD = In
	goto fg
fh:
	pF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	KO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cM = base.B2i32(uint64(pF) < uint64(KO))
	bQ = pF
	goto fi
fj:
	nu = Iq
	goto fk
fl:
	Ir = m.G1
	if base.B2i32(Ir == 0)|base.B2i32(g == 33) != 0 {
		goto lP
	}
lQ:
	IW = m.G1
	if IW == 0 {
		nB = cM
		goto fp
	}
	goto fm
lP:
	nv = 0
	Is = m.G1
	if Is == 2 {
		goto lR
	}
	bE = b
	g0 = 44
	g1 = nv
lS:
	IA = m.G1
	IB = m.G1
	if IB == 2 {
		goto lT
	}
	nw = nv
lU:
	if base.B2i32(IA == 0)|base.B2i32(nw == 0) != 0 {
		goto lV
	}
	ny = g1
lW:
	IK = m.G1
	if ny|IK == 0 {
		goto lX
	}
ac:
	IV = m.G1
	if IV == 1 {
		h = R
		i = e
		j = b
		k = cM
		l = W
		n = bD
		o = d
		p = cK
		q = f
		r = ao
		t = bQ
		u = aq
		s = 33
		goto a
	}
	goto lQ
lR:
	It = m.G2
	Iu = m.G2
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)))
	*(*int32)(unsafe.Add(a, uint32(It))) = Iv - 12
	Iw = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(Iw)))
	Ix = *(*int32)(unsafe.Add(a, uint32(gZ)))
	Iy = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	Iz = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	bE = Ix
	g0 = Iy
	g1 = Iz
	goto lS
lY:
	IM = m.G2
	IN = *(*int32)(unsafe.Add(a, uint32(IM)))
	*(*int32)(unsafe.Add(a, uint32(IN))) = 0
	IO = m.G2
	IP = m.G2
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)))
	*(*int32)(unsafe.Add(a, uint32(IO))) = IQ + 4
	IR = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(IR)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = bE
	*(*int32)(unsafe.Add(a, uint32(g2)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(g2)+8)) = g1
	IS = m.G2
	IT = m.G2
	IU = *(*int32)(unsafe.Add(a, uint32(IT)))
	*(*int32)(unsafe.Add(a, uint32(IS))) = IU + 12
	goto ac
lT:
	IC = m.G2
	ID = m.G2
	IE = *(*int32)(unsafe.Add(a, uint32(ID)))
	*(*int32)(unsafe.Add(a, uint32(IC))) = IE - 4
	IF = m.G2
	IG = *(*int32)(unsafe.Add(a, uint32(IF)))
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	nw = IH
	goto lU
lV:
	nx = 1
	m.StepsLeft = c - 1
	II = Fn2129(m, bE, nx)
	a = m.M
	c = m.StepsLeft
	IJ = m.G1
	if IJ == nx {
		goto lY
	}
	ny = II
	goto lW
lX:
	pG = *(*int64)(unsafe.Add(a, uint32(bE)+16))
	*(*int64)(unsafe.Add(a, uint32(bE)+16)) = pG + 1
	IL = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*uint8)(unsafe.Add(a, uint32(IL+base.I32_wrap_i64(pG)))) = uint8(g0)
	goto ac
fn:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ + 1
	IY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nz = IY + base.I32_wrap_i64(bQ)
	IZ = 44
	*(*uint8)(unsafe.Add(a, uint32(nz))) = uint8(IZ)
	nA = nz
	goto fo
fq:
	nC = base.B2i32(uint32(bD) < uint32(W))
	if uint32(bD) < uint32(W) {
		nt = nC
		cL = bD
		eO = bQ
		goto fc
	}
	nD = nC
	goto fr
fs:
	I2 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+32)))
	nE = I2 - 1
	*(*uint16)(unsafe.Add(a, uint32(R)+32)) = uint16(nE)
	if uint32(W) < uint32(cN) {
		goto lZ
	}
l0:
	if d == 0 {
		goto l1
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	I5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if I5 != 0 {
		eP = pH
		goto ad
	}
	pI = pH - 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = pI
	eP = pI
ad:
	KQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	er = base.B2i32(uint64(eP) < uint64(KQ))
	g4 = nE
	da = eP
	goto ft
lZ:
	I3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	I4 = I3 | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(I4)
	goto l0
l1:
	KP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	eP = KP
	goto ad
fu:
	nF = I6
	goto fv
fw:
	I7 = m.G1
	if base.B2i32(I7 == 0)|base.B2i32(g == 34) != 0 {
		goto l2
	}
l3:
	JC = m.G1
	if JC == 0 {
		L = e
		N = d
		O = f
		goto c
	}
	goto fx
l2:
	nG = 0
	I8 = m.G1
	if I8 == 2 {
		goto l4
	}
	bF = b
	g6 = 93
	g7 = nG
l5:
	Jg = m.G1
	Jh = m.G1
	if Jh == 2 {
		goto l6
	}
	nH = nG
l7:
	if base.B2i32(Jg == 0)|base.B2i32(nH == 0) != 0 {
		goto l8
	}
	nJ = g7
l9:
	Jq = m.G1
	if nJ|Jq == 0 {
		goto ma
	}
ae:
	JB = m.G1
	if JB == 1 {
		h = er
		i = e
		j = b
		k = g4
		l = W
		n = cN
		o = d
		p = cK
		q = f
		r = ao
		t = da
		u = aq
		s = 34
		goto a
	}
	goto l3
l4:
	I9 = m.G2
	Ja = m.G2
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)))
	*(*int32)(unsafe.Add(a, uint32(I9))) = Jb - 12
	Jc = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(Jc)))
	Jd = *(*int32)(unsafe.Add(a, uint32(g5)))
	Je = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	Jf = *(*int32)(unsafe.Add(a, uint32(g5)+8))
	bF = Jd
	g6 = Je
	g7 = Jf
	goto l5
mb:
	Js = m.G2
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)))
	*(*int32)(unsafe.Add(a, uint32(Jt))) = 0
	Ju = m.G2
	Jv = m.G2
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	*(*int32)(unsafe.Add(a, uint32(Ju))) = Jw + 4
	Jx = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(Jx)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = bF
	*(*int32)(unsafe.Add(a, uint32(g8)+4)) = g6
	*(*int32)(unsafe.Add(a, uint32(g8)+8)) = g7
	Jy = m.G2
	Jz = m.G2
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)))
	*(*int32)(unsafe.Add(a, uint32(Jy))) = JA + 12
	goto ae
l6:
	Ji = m.G2
	Jj = m.G2
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)))
	*(*int32)(unsafe.Add(a, uint32(Ji))) = Jk - 4
	Jl = m.G2
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)))
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)))
	nH = Jn
	goto l7
l8:
	nI = 1
	m.StepsLeft = c - 1
	Jo = Fn2129(m, bF, nI)
	a = m.M
	c = m.StepsLeft
	Jp = m.G1
	if Jp == nI {
		goto mb
	}
	nJ = Jo
	goto l9
ma:
	pJ = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	*(*int64)(unsafe.Add(a, uint32(bF)+16)) = pJ + 1
	Jr = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	*(*uint8)(unsafe.Add(a, uint32(Jr+base.I32_wrap_i64(pJ)))) = uint8(g6)
	goto ae
fy:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = da + 1
	JE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	JF = 93
	*(*uint8)(unsafe.Add(a, uint32(JE+base.I32_wrap_i64(da)))) = uint8(JF)
	L = e
	N = d
	O = f
	goto c
fA:
	hc = nK
	goto fB
fC:
	m.StepsLeft = c - 1
	Fn2137(m, ha, hc, es)
	a = m.M
	c = m.StepsLeft
	JI = m.G1
	if JI == 1 {
		h = hc
		i = g9
		j = ha
		k = hb
		l = nL
		n = nM
		o = es
		p = nN
		q = et
		r = nO
		t = pK
		u = pL
		s = 35
		goto a
	}
	goto fD
fE:
	m.StepsLeft = c
	return N + (L + O)
}
func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, kY, kZ, k0, k1, k2, ai, k3, k4, k5, k6, k7, k8, k9, la, lb int32
	var lc, ld, le, lf, c, g, am, aw, cJ, gO, bp, cK, cL, a8, an, gP int32
	var gQ, lg, lh, li, lj, lk, ll, lm, l, ln, lo, gR, gS, lp, cM, d int32
	var h, lq, lr, cN, ls, lt, eB, lu, lv, lw, cO, aM, bQ, aN, lx, gT int32
	var ly, gU, eC, lz, lA, cP, lB, gV, eD, lC, gW, bR, cQ, lD, gX, gY int32
	var gZ, g0, g1, bq, cR, br, g2, lE, lF, lG, lH, cS, lI, bS, lJ, lK int32
	var g3, lL, cT, lM, g4, eE, g5, lN, g6, cU, g7, g8, g9, ha, eF, eG int32
	var eH, eI, lO, lP, hb, lQ, lR, hc, hd, eJ, eK, cV, eL, cW, aO, lS int32
	var lT, lU, lV, lW, eM, eN, eO, he, hf, lX, hg, hh, hi, eP, lY, lZ int32
	var a9, aP, ba, aQ, eQ, l4, l5, l6, aR, l7, hj, l8, hk, hl, hm, bb int32
	var cX, eR, l9, ma, hn, bT, aS, ho, hp, eS, hq, bc, cY, mb, hr, mc int32
	var hs, md, cZ, c0, eT, me, mf, c1, c2, eU, ht, eV, eW, hu, mg, hv int32
	var c3, eX, hw, bs, bU, c4, hx, c5, eY, eZ, e0, e1, mh, mi, mj, hy int32
	var mk, ml, hz, bt, bV, bu, bv, aT, bw, mm, c6, hA, hB, hC, c7, c8 int32
	var c9, da, db, dc, dd, de, mn, df, mo, mp, mq, mr, ms, dg, mt, mu int32
	var mv, mw, at, hD, hE, e2, mx, my, mz, mA, mB, mC, mD, e3, mE, mF int32
	var hF, mG, dh, di, mH, hG, mI, hH, hI, e4, mJ, hJ, mK, mL, dj, mM int32
	var mN, hK, hL, ao, mO, mP, hM, mQ, dk, hN, hO, mR, mS, hP, mT, hQ int32
	var mU, e5, mV, mW, dl, mX, mY, mZ, m0, m1, m2, m3, hR, hS, hT, m4 int32
	var m5, m6, m7, m8, m9, dm, na, nb, nc, nd, ne, dn, do, dp, dq, bW int32
	var dr, ds, dt, du, nf, ng, H, e6, dv, dw, e7, e8, j, bd, be, nh int32
	var e9, ni, fa, hU, hV, hW, hX, hY, hZ, h0, nj, bX, dx, dy, dz, n int32
	var nk, h1, nl, nm, nn, dA, no, h2, h3, np, h4, nq, nr, h5, ns, dB int32
	var bY, dC, ap, nt, h6, h7, dD, nu, nv, nw, dE, nx, h8, fb, ny, h9 int32
	var nz, ia, fc, nA, nB, nC, ib, ic, id, ie, ig, nD, nE, bx, bf, dF int32
	var S, T, nF, fd, dG, nG, nH, nI, dH, nJ, fe, bZ, ih, nK, ff, fg int32
	var b0, dI, nL, nM, nN, dJ, nO, nP, ii, b1, i, b2, nQ, fh, nR, aU int32
	var fi, fj, fk, fl, fm, fn, fo, bg, bh, nS, aV, aH, nT, nU, U, fp int32
	var dK, O, dL, fq, fr, b3, nV, dM, dN, nW, b4, dO, nX, V, nY, fs int32
	var ft, fu, fv, fw, fx, fy, fz, b5, nZ, ax, ay, n0, aj, W, aq, ar int32
	var n1, ij, ik, bi, az, n2, n3, n4, il, n5, im, in, io, ip, b6, b7 int32
	var b8, b9, ca, cb, dP, dQ, dR, dS, dT, n6, n7, n8, aA, bj, bk, ak int32
	var I, J, n9, oa, dU, as, ob, iq, cc, dV, oc, od, oe, cd, ir, of int32
	var is, dW, og, oh, oi, aB, fA, oj, ok, dX, ol, it, om, iu, iv, fB int32
	var on, oo, op, dY, oq, iw, ix, iy, or, iz, iA, fC, iB, dZ, au, aW int32
	var by, os, iC, fD, ot, ou, ov, iD, fE, ow, ox, oy, iE, fF, oz, oA int32
	var ce, oB, oC, oD, oE, oF, oG, oH, oI, aX, oJ, oK, oL, oM, oN, oO int32
	var oP, oQ, iF, C, fG, fH, iG, bz, bl, iH, oR, oS, oT, oU, oV, oW int32
	var oX, aI, oY, iI, oZ, iJ, o0, fI, cf, cg, o1, iK, o2, iL, iM, fJ int32
	var o3, iN, o4, o5, iO, iP, F, o6, bA, fK, iQ, fL, iR, iS, iT, iU int32
	var fM, iV, o7, o8, iW, iX, iY, iZ, i0, i1, i2, i3, d0, o9, pa, fN int32
	var fO, d1, i4, i5, i6, pb, i7, fP, i8, fQ, fR, pc, d2, fS, bB, pd int32
	var pe, i9, fT, pf, pg, ja, ph, jb, jc, pi, bC, bD, jd, je, pj, fU int32
	var pk, pl, pm, pn, po, ch, jf, jg, bE, aC, pp, pq, pr, ps, pt, pu int32
	var d3, pv, pw, px, py, pz, pA, bm, pB, pC, fV, pD, bF, bG, jh, ji int32
	var pE, jj, pF, pG, pH, pI, pJ, ci, jk, jl, jm, pK, pL, cj, pM, pN int32
	var pO, pP, pQ, pR, pS, jn, bn, pT, jo, d4, pU, jp, fW, fX, pV, jq int32
	var pW, pX, jr, pY, ck, pZ, p0, js, p1, jt, ju, fY, d5, fZ, p2, p3 int32
	var f0, p4, p5, d6, d7, jv, jw, p6, p7, p8, p9, qa, qb, aY, aZ, a0 int32
	var a1, a2, a3, a4, qc, qd, qe, qf, qg, qh, a5, qi, qj, qk, ql, e int32
	var K, aD, jx, aE, D, k, f1, L, N, E, qm, jy, qn, qo, qp, d8 int32
	var cl, av, cm, qq, qr, jz, jA, f2, qs, qt, qu, jB, qv, qw, jC, jD int32
	var d9, f, qx, f3, jE, ea, aF, aG, qy, jF, f4, qz, qA, qB, jG, f5 int32
	var qC, qD, qE, jH, qF, qG, eb, qH, jI, qI, cn, bH, qJ, jJ, qK, f6 int32
	var qL, qM, f7, qN, jK, qO, jL, jM, co, qP, jN, jO, jP, f8, f9, ga int32
	var qQ, jQ, gb, qR, jR, jS, aJ, jT, qS, qT, gc, jU, aK, gd, cp, qU int32
	var ge, qV, gf, jV, gg, gh, gi, jW, qW, qX, jX, aL, jY, cq, qY, qZ int32
	var q0, q1, q2, q3, q4, gj, gk, gl, jZ, q5, q6, j0, cr, ec, gm, cs int32
	var q7, j1, ct, q8, q9, ra, gn, j2, j3, rb, rc, ed, cu, rd, j4, re int32
	var ee, gp, rf, rg, j5, cv, rh, j6, ri, bI, gq, rj, rk, rl, rm, bJ int32
	var rn, j7, ro, j8, j9, bK, gr, gs, ef, gt, eg, rp, eh, gu, gv, ei int32
	var gw, ej, ka, rq, gx, gy, gz, kb, kc, ek, cw, a6, cx, cy, rr, rs int32
	var a7, rt, kd, ru, rv, rw, rx, ry, rz, gA, ke, kf, kg, kh, el, em int32
	var cz, rA, rB, rC, ki, kj, kk, kl, rD, rE, km, kn, gB, cA, gC, gD int32
	var gE, rF, ko, kp, kq, en, kr, eo, ks, ep, rG, rH, kt, rI, cB, eq int32
	var cC, rJ, ku, rK, kv, rL, rM, gF, rN, er, rO, kw, cD, kx, ky, kz int32
	var cE, gG, rP, rQ, rR, es, rS, rT, gH, rU, et, gI, rV, rW, kA, kB int32
	var rX, kC, eu, rY, kD, kE, kF, kG, bL, kH, ev, kI, bM, rZ, r0, kJ int32
	var r1, cF, ew, cG, r2, kK, r3, kL, r4, r5, gJ, r6, ex, r7, kM, cH int32
	var kN, kO, kP, cI, gK, r8, r9, sa, ey, sb, sc, gL, sd, ez, gM, se int32
	var sf, eA, kQ, sg, sh, si, sj, sk, sl, gN, sm, kR, bo, bN, bO, kS int32
	var kT, sn, kU, so, sp, sq, sr, kV, ss, bP, kW, X, P, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, Q, R, st, su, sv, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, sw, sx, sy, sz, sA, sB int32
	var al, sC, sD, sE int32
	var kX int64
	_, _, _ = pk, pF, so
	G = 0
	kY = m.G1
	if kY == 2 {
		goto M
	}
	c = l0
	g = l1
	am = l2
	aw = l3
	cJ = G
	gO = G
	bp = G
	cK = G
	cL = G
	a8 = G
	an = G
	gP = G
	gQ = G
N:
	lg = m.G1
	if lg == 2 {
		goto O
	}
	l = G
P:
	ln = m.G1
	if ln == 0 {
		goto Q
	}
	cM = gO
	d = gP
	h = gQ
R:
	lq = m.G1
	if lq == 0 {
		goto S
	}
	cN = cM
T:
	ls = m.G1
	if ls == 0 {
		goto U
	}
	cO = cJ
	aM = cN
	bQ = cK
	aN = cL
V:
	lx = m.G1
	if bQ != 0 {
		goto W
	}
	gT = 1
X:
	if gT != 0 {
		goto Y
	}
	eD = bp
Z:
	lC = m.G1
	if lC == 0 {
		goto aa
	}
	bR = cO
	cQ = bQ
ab:
	lD = m.G1
	if lD == 0 {
		goto ac
	}
	gZ = bR
	g0 = cQ
	g1 = a8
ad:
	bq = gZ
	cR = eD
	br = g0
	g2 = g1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = m.G1
	if lE == 0 {
		goto af
	}
	cS = g2
ag:
	lI = m.G1
	if lI == 0 {
		goto ah
	}
	bS = cS
ai:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(l == 1) != 0 {
		goto aj
	}
	cT = cR
ak:
	lM = m.G1
	if cT != 0 {
		goto al
	}
	g4 = 1
am:
	if g4 == 0 {
		dn = am
		do = aw
		dp = bq
		dq = aM
		bW = cT
		dr = br
		ds = aN
		dt = bS
		du = an
		goto u
	}
	eE = cT
	g5 = bS
an:
	lN = m.G1
	if lN == 0 {
		goto ao
	}
	g8 = bq
	g9 = br
	ha = g5
ap:
	eF = g8
	eG = eE
	eH = g9
	eI = ha
aq:
	lO = m.G1
	if lO == 0 {
		goto ar
	}
	hd = aM
as:
	eJ = eF
	eK = hd
	cV = eG
	eL = eH
	cW = aN
	aO = eI
v:
	lS = m.G1
	if lS == 0 {
		goto at
	}
	a9 = eJ
	aP = eK
	ba = cV
	aQ = eL
	eQ = cW
au:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(l == 2) != 0 {
		goto av
	}
	aR = eQ
aw:
	l7 = m.G1
	if l7 == 0 {
		goto ax
	}
	bb = am
	cX = aw
	eR = aR
ay:
	l9 = m.G1
	if l9 == 0 {
		goto az
	}
	hn = cX
	bT = aO
aA:
	aS = hn
	ho = a9
	hp = aP
	eS = ba
	hq = aQ
	bc = eR
	cY = an
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = m.G1
	if mb == 0 {
		goto aC
	}
	cZ = ho
	c0 = hp
	eT = hq
aD:
	me = m.G1
	if me == 0 {
		goto aE
	}
	c5 = cZ
	eY = c0
	eZ = eS
	e0 = eT
	e1 = cY
aF:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(l == 3) != 0 {
		goto aG
	}
	hy = eY
aH:
	mk = m.G1
	if mk == 0 {
		goto aI
	}
	hz = bc
aJ:
	bt = c5
	bV = hy
	bu = eZ
	bv = e0
	aT = hz
	bw = e1
l:
	mm = m.G1
	if mm == 0 {
		goto aK
	}
	hB = aS
	hC = bV
aL:
	c7 = hB
	c8 = bt
	c9 = hC
	da = bu
	db = bv
	dc = aT
	dd = bT
	de = bw
aM:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(l == 4) != 0 {
		goto aN
	}
aO:
	ne = m.G1
	if ne == 0 {
		X = c
		P = g
		Y = bb
		Z = c7
		aa = c8
		ab = c9
		ac = da
		ad = db
		ae = dc
		af = dd
		ag = de
		ah = l
		Q = d
		R = h
		goto b
	}
	dn = bb
	do = c7
	dp = c8
	dq = c9
	bW = da
	dr = db
	ds = dc
	dt = dd
	du = de
u:
	nf = m.G1
	if nf == 0 {
		goto aP
	}
	H = dn
	e6 = do
	dv = dp
	dw = dq
	e7 = bW
	e8 = dr
	j = ds
	bd = dt
	be = du
w:
	nh = m.G1
	if nh == 0 {
		goto aQ
	}
	bX = e6
	dx = dv
	dy = dw
	dz = e7
	n = e8
aR:
	nk = m.G1
	if bX != 0 {
		goto aS
	}
	h1 = 1
aT:
	if h1 != 0 {
		goto aU
	}
	h3 = bX
aV:
	np = m.G1
	if np == 0 {
		goto aW
	}
	dB = h3
	bY = dx
	dC = dy
	ap = dz
aX:
	nt = m.G1
	if nt == 0 {
		goto aY
	}
	dD = dB
aZ:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(l == 6) != 0 {
		goto a0
	}
	dE = dD
a1:
	nx = m.G1
	if dE != 0 {
		goto a2
	}
	h8 = 1
a3:
	if h8 == 0 {
		X = c
		P = g
		Y = H
		Z = dE
		aa = bY
		ab = dC
		ac = ap
		ad = n
		ae = j
		af = bd
		ag = be
		ah = l
		Q = d
		R = h
		goto b
	}
	fb = dE
x:
	ny = m.G1
	if ny == 0 {
		goto a4
	}
	bx = fb
	bf = bY
	dF = dC
	S = bd
	T = be
a5:
	nF = m.G1
	if nF == 0 {
		goto a6
	}
	dG = dF
a7:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(l == 7) != 0 {
		goto a8
	}
	dH = bx
a9:
	nJ = m.G1
	if nJ == 0 {
		goto ba
	}
	fg = dH
	b0 = bf
	dI = dG
bb:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(l == 8) != 0 {
		goto bc
	}
	dJ = fg
bd:
	nO = m.G1
	if nO == 0 {
		goto be
	}
	ii = b0
bf:
	b1 = dJ
	i = ii
	b2 = dI
m:
	nQ = m.G1
	if nQ != 0 {
		goto bg
	}
	fh = base.B2i32(i == 0)
bh:
	nR = m.G1
	if nR == 0 {
		goto bi
	}
	cb = H
	dP = fh
	dQ = b2
	dR = ap
	dS = S
	dT = T
bj:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(l == 9) != 0 {
		goto bk
	}
bl:
	n8 = m.G1
	if n8 == 0 {
		X = c
		P = g
		Y = cb
		Z = dP
		aa = i
		ab = dQ
		ac = dR
		ad = n
		ae = j
		af = dS
		ag = dT
		ah = l
		Q = d
		R = h
		goto b
	}
	aA = cb
	bj = dP
	bk = dQ
	ak = dR
	I = dS
	J = dT
i:
	n9 = m.G1
	if n9 == 0 {
		goto bm
	}
	dU = bj
	as = bk
bn:
	ob = m.G1
	if ob == 0 {
		goto bo
	}
	cc = aA
	dV = dU
bp:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(l == 10) != 0 {
		goto bq
	}
br:
	oe = m.G1
	if oe == 0 {
		X = c
		P = g
		Y = cc
		Z = dV
		aa = i
		ab = as
		ac = ak
		ad = n
		ae = j
		af = I
		ag = J
		ah = l
		Q = d
		R = h
		goto b
	}
	cd = cc
	ir = dV
bs:
	of = m.G1
	if of == 0 {
		goto bt
	}
	dW = ir
bu:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(l == 11) != 0 {
		goto bv
	}
bw:
	oi = m.G1
	if oi == 0 {
		X = c
		P = g
		Y = cd
		Z = dW
		aa = i
		ab = as
		ac = ak
		ad = n
		ae = j
		af = I
		ag = J
		ah = l
		Q = d
		R = h
		goto b
	}
	aB = cd
	fA = dW
y:
	oj = m.G1
	if oj == 0 {
		goto bx
	}
	dX = fA
by:
	ol = m.G1
	if ol == 0 {
		goto bz
	}
	fB = dX
bA:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(l == 12) != 0 {
		goto bB
	}
	dY = fB
bC:
	oq = m.G1
	if oq == 0 {
		goto bD
	}
	ix = dY
bE:
	iy = ix
bF:
	or = m.G1
	if or == 0 {
		goto bG
	}
	dZ = iy
	au = i
	aW = as
	by = ak
bH:
	os = m.G1
	if os == 0 {
		goto bI
	}
	fD = dZ
bJ:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(l == 13) != 0 {
		goto bK
	}
	iD = fD
bL:
	fE = iD
z:
	ow = m.G1
	if ow == 0 {
		goto bM
	}
	fF = fE
bN:
	oz = m.G1
	if oz == 0 {
		goto bO
	}
	ce = fF
bP:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(l == 14) != 0 {
		goto bQ
	}
bR:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(l == 15) != 0 {
		goto bS
	}
bT:
	e = c
	K = g
	aD = aB
	jx = ce
	aE = aW
	D = n
	k = j
	f1 = I
	L = l
	N = d
	E = h
bU:
	qm = m.G1
	if qm == 0 {
		goto bV
	}
	d8 = jx
	cl = au
	av = by
	cm = J
bW:
	qq = m.G1
	if qq == 0 {
		goto bX
	}
	f2 = d8
bY:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(L == 16) != 0 {
		goto bZ
	}
	jB = cm
b0:
	qv = m.G1
	if qv == 0 {
		goto b1
	}
	jC = cl
b2:
	jD = f2
	d9 = jC
	f = jB
b3:
	qx = m.G1
	if qx == 0 {
		goto b4
	}
	ea = jD
	aF = d9
	aG = f1
b5:
	qy = m.G1
	if qy == 0 {
		goto b6
	}
	f4 = ea
b7:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(L == 17) != 0 {
		goto b8
	}
	jG = f4
b9:
	f5 = jG
A:
	qC = m.G1
	if qC == 0 {
		goto ca
	}
	eb = f5
cb:
	qH = m.G1
	if qH == 0 {
		goto cc
	}
	cn = eb
	bH = aF
cd:
	qJ = m.G1
	if cn != 0 {
		goto ce
	}
	jJ = 1
cf:
	if jJ != 0 {
		goto cg
	}
	jK = cn
ch:
	qO = m.G1
	if qO == 0 {
		goto ci
	}
	jN = jK
	jO = bH
	jP = aE
cj:
	f8 = jN
	f9 = jO
	ga = jP
B:
	qQ = m.G1
	if qQ == 0 {
		goto ck
	}
	ec = f8
	gm = f9
	cs = ga
cl:
	q7 = m.G1
	if ec != 0 {
		goto cm
	}
	j1 = 1
cn:
	if j1 != 0 {
		goto co
	}
	j3 = gm
cp:
	rb = m.G1
	if rb == 0 {
		goto cq
	}
	ed = ec
	cu = j3
cr:
	rd = m.G1
	if rd == 0 {
		goto cs
	}
	ee = ed
	gp = cs
ct:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(L == 20) != 0 {
		goto cu
	}
cv:
	j5 = ee
	cv = gp
cw:
	rh = m.G1
	if rh == 0 {
		goto cx
	}
	bI = j5
	gq = cu
cy:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(L == 21) != 0 {
		goto cz
	}
cA:
	rl = m.G1
	if rl == 0 {
		goto cB
	}
	bJ = gq
cC:
	rn = m.G1
	if rn == 0 {
		goto cD
	}
	j8 = aD
	j9 = bJ
	bK = aG
cE:
	gr = j8
	gs = bI
	ef = j9
	gt = cv
	eg = av
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = m.G1
	if rp == 0 {
		goto cF
	}
	ek = gr
	cw = gs
	a6 = ef
	cx = gt
	cy = eg
cG:
	rr = m.G1
	if rr == 0 {
		goto cH
	}
	a7 = ek
cI:
	rt = m.G1
	if a7 != 0 {
		goto cJ
	}
	kd = 1
cK:
	if kd != 0 {
		goto cL
	}
cM:
	rx = m.G1
	if rx == 0 {
		goto cN
	}
	el = cw
	em = cx
	cz = cy
cO:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(L == 23) != 0 {
		goto cP
	}
cQ:
	rC = m.G1
	if rC == 0 {
		gr = a7
		gs = el
		ef = a6
		gt = em
		eg = cz
		goto C
	}
	ki = a7
	kj = el
	kk = em
	kl = cz
cR:
	rD = m.G1
	if rD == 0 {
		goto cS
	}
	km = a6
cT:
	kn = ki
	gB = kj
	cA = km
	gC = kk
	gD = kl
	gE = bK
cU:
	rF = m.G1
	if rF == 0 {
		goto cV
	}
	kp = kn
cW:
	kq = kp
	en = gB
	kr = cA
	eo = gC
	ks = gD
	ep = gE
cX:
	rG = m.G1
	if rG == 0 {
		goto cY
	}
	cB = kq
	eq = kr
	cC = ks
cZ:
	rJ = m.G1
	if cB != 0 {
		goto c0
	}
	ku = 1
c1:
	if ku != 0 {
		goto c2
	}
	er = eq
c3:
	rO = m.G1
	if rO == 0 {
		goto c4
	}
	kx = cB
	ky = eo
c5:
	kz = kx
	cE = er
	gG = ky
c6:
	rP = m.G1
	if rP == 0 {
		goto c7
	}
	es = kz
c8:
	rS = m.G1
	if rS == 0 {
		goto c9
	}
	et = es
	gI = cE
da:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(L == 25) != 0 {
		goto db
	}
dc:
	kA = et
	kB = gI
dd:
	rX = m.G1
	if rX == 0 {
		goto de
	}
	kE = kA
	kF = kB
df:
	kG = kE
	bL = en
	kH = kF
	ev = gG
	kI = cC
	bM = ep
dg:
	rZ = m.G1
	if rZ == 0 {
		goto dh
	}
	cF = kG
	ew = kH
	cG = kI
di:
	r2 = m.G1
	if cF != 0 {
		goto dj
	}
	kK = 1
dk:
	if kK != 0 {
		goto dl
	}
	ex = ew
dm:
	r7 = m.G1
	if r7 == 0 {
		goto dn
	}
	kN = cF
	kO = ev
do:
	kP = kN
	cI = ex
	gK = kO
dp:
	r8 = m.G1
	if r8 == 0 {
		goto dq
	}
	ey = kP
dr:
	sb = m.G1
	if sb == 0 {
		goto ds
	}
	ez = ey
	gM = cI
dt:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(L == 27) != 0 {
		goto du
	}
dv:
	eA = ez
	kQ = gM
dw:
	sg = m.G1
	sh = m.G1
	if sh != 0 {
		goto dx
	}
	si = *(*int32)(unsafe.Add(a, uint32(e)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+16))
	sk = *(*int32)(unsafe.Add(a, uint32(sj+D<<4)+12))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	gN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	sm = *(*int32)(unsafe.Add(a, uint32(gN)+112))
	kR = *(*int32)(unsafe.Add(a, uint32(gN)+108))
	bo = gN
	bN = sl + 1
	bO = kR
	kS = base.B2i32(kR < sm)
dy:
	if kS != 0 {
		goto dz
	}
	kT = 1
dA:
	if kT != 0 {
		goto dB
	}
dC:
	sr = m.G1
	if sr == 0 {
		goto dD
	}
	kW = bo
dE:
	X = e
	P = K
	Y = eA
	Z = bL
	aa = kW
	ab = bN
	ac = bO
	ad = D
	ae = k
	af = bM
	ag = f
	ah = L
	Q = N
	R = E
b:
	st = m.G1
	if base.B2i32(st == 0)|base.B2i32(ah == 29) != 0 {
		goto dF
	}
dG:
	sv = m.G1
	if sv == 0 {
		goto dH
	}
dI:
	m.StepsLeft = b
	return
M:
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 - 52
	k2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(k2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	k4 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	k5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	k7 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	k8 = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	k9 = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	la = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	lb = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	lc = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	ld = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	le = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	lf = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c = k3
	g = lf
	am = k4
	aw = k5
	cJ = k6
	gO = k7
	bp = k8
	cK = k9
	cL = la
	a8 = lb
	an = lc
	gP = ld
	gQ = le
	goto N
a:
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = B
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA + 4
	sB = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(al))) = o
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(al)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(al)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(al)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(al)+48)) = A
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE + 52
	m.StepsLeft = b
	return
O:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	l = lm
	goto P
Q:
	lo = m.G0
	gR = lo - 80
	m.G0 = gR
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+83)))
	cM = lp
	d = gS
	h = gR
	goto R
S:
	if cM != 0 {
		X = c
		P = g
		Y = am
		Z = aw
		aa = cJ
		ab = cM
		ac = bp
		ad = cK
		ae = cL
		af = a8
		ag = an
		ah = l
		Q = d
		R = h
		goto b
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	cN = lr
	goto T
U:
	if cN != 0 {
		eJ = cJ
		eK = cN
		cV = bp
		eL = cK
		cW = cL
		aO = a8
		goto v
	}
	lt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(lt)+12))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+77)))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(lu)
	lv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+78)))
	cO = eB
	aM = c + 4
	bQ = lw & 1
	aN = lv
	goto V
W:
	gT = lx
	goto X
Y:
	ly = m.G1
	gU = 0
	if base.B2i32(ly == gU)|base.B2i32(l == gU) != 0 {
		goto dJ
	}
	cP = bp
dK:
	lB = m.G1
	if cP != 0 {
		goto dL
	}
	gV = 1
dM:
	if gV == 0 {
		dn = am
		do = aw
		dp = cO
		dq = aM
		bW = cP
		dr = bQ
		ds = aN
		dt = a8
		du = an
		goto u
	}
	eD = cP
	goto Z
dJ:
	eC = 0
	m.StepsLeft = b - 1
	lz = Fn1770(m, d, eC, aM, eC)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		o = c
		p = g
		q = am
		r = aw
		s = cO
		t = aM
		u = bp
		v = bQ
		w = aN
		x = a8
		y = an
		z = d
		A = h
		B = eC
		goto a
	}
	cP = lz
	goto dK
dL:
	gV = lB
	goto dM
aa:
	gW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bR = gW
	cQ = base.B2i32(gW < 2)
	goto ab
ac:
	if cQ != 0 {
		eF = bR
		eG = eD
		eH = cQ
		eI = a8
		goto aq
	}
	gX = 4
	gY = bR << (uint(gX) % 32)
	gZ = gY - gX
	g0 = bR + 1
	g1 = gY
	goto ad
af:
	lF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lG = *(*int32)(unsafe.Add(a, uint32(lF+bq)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lG)+78)))
	cS = lH & 1
	goto ag
ah:
	if cS != 0 {
		eE = cR
		g5 = cS
		goto an
	}
	bS = br - 2
	goto ai
aj:
	m.StepsLeft = b - 1
	lK = Fn1770(m, d, bS, aM, 0)
	a = m.M
	b = m.StepsLeft
	g3 = 1
	lL = m.G1
	if lL == g3 {
		o = c
		p = g
		q = am
		r = aw
		s = bq
		t = aM
		u = cR
		v = br
		w = aN
		x = bS
		y = an
		z = d
		A = h
		B = g3
		goto a
	}
	cT = lK
	goto ak
al:
	g4 = lM
	goto am
ao:
	g6 = bq - 16
	cU = br - 1
	g7 = base.B2i32(2 < uint32(cU))
	if 2 < uint32(cU) {
		bq = g6
		cR = eE
		br = cU
		g2 = g7
		goto ae
	}
	g8 = g6
	g9 = cU
	ha = g7
	goto ap
ar:
	if aN&1 == 0 {
		goto dN
	}
dO:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+91)))
	lQ = base.B2i32(hb == 0)
	if hb == 0 {
		eJ = eF
		eK = lQ
		cV = eG
		eL = eH
		cW = aN
		aO = eI
		goto v
	}
	lR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hc = lR | 16
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = hc
	hd = hc
	goto as
dN:
	lP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = lP & -2
	goto dO
at:
	if aw != 0 {
		goto dP
	}
dQ:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	if lV&1 != 0 {
		goto dR
	}
	hh = cV
	hi = cW
	eP = g + 52
dS:
	lY = *(*int32)(unsafe.Add(a, uint32(eP)))
	lZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = eP
	aP = lZ
	ba = hh
	aQ = lY
	eQ = hi
	goto au
dP:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	lU = lT + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+87)) = uint8(lU)
	goto dQ
dR:
	lW = *(*int32)(unsafe.Add(a, uint32(c)))
	eM = *(*int32)(unsafe.Add(a, uint32(lW)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if eN == 0 {
		goto dT
	}
	eO = eM + 12
	he = -1
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = he + 1
	lX = *(*int32)(unsafe.Add(a, uint32(eO)))
	if lX != eN {
		eO = eO + 16
		he = hf
		goto dU
	}
	hg = hf
dV:
	hh = eN
	hi = eM
	eP = eM + hg<<4
	goto dS
dT:
	hg = -32768
	goto dV
av:
	m.StepsLeft = b - 1
	l5 = Fn1759(m, c, am, aP, aQ)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		o = c
		p = g
		q = am
		r = aw
		s = a9
		t = aP
		u = ba
		v = aQ
		w = eQ
		x = aO
		y = an
		z = d
		A = h
		B = 2
		goto a
	}
	aR = l5
	goto aw
ax:
	if aw == 0 {
		goto dW
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	hk = l8 - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+87)) = uint8(hk)
	if aR != 0 {
		H = am
		e6 = hk
		dv = a9
		dw = aP
		e7 = ba
		e8 = aQ
		j = aR
		bd = aO
		be = an
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+20))
	bb = hl
	cX = base.B2i32(hm <= 0)
	eR = hm
	goto ay
dW:
	hj = base.B2i32(aR == 0)
	if aR == 0 {
		X = c
		P = g
		Y = am
		Z = hj
		aa = a9
		ab = aP
		ac = ba
		ad = aQ
		ae = aR
		af = aO
		ag = an
		ah = l
		Q = d
		R = h
		goto b
	}
	H = am
	e6 = hj
	dv = a9
	dw = aP
	e7 = ba
	e8 = aQ
	j = aR
	bd = aO
	be = an
	goto w
az:
	if cX != 0 {
		c7 = cX
		c8 = a9
		c9 = aP
		da = ba
		db = aQ
		dc = eR
		dd = aO
		de = an
		goto aM
	}
	ma = *(*int32)(unsafe.Add(a, uint32(g)+52))
	hn = 0
	bT = ma
	goto aA
aC:
	hr = aS << 4
	mc = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	hs = hr + mc
	md = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	cZ = hs
	c0 = base.B2i32(md == 0)
	eT = hr
	goto aD
aE:
	if c0 != 0 {
		bt = cZ
		bV = c0
		bu = eS
		bv = eT
		aT = bc
		bw = cY
		goto l
	}
	if bT == 0 {
		c3 = cY
		goto D
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = mf
	c2 = bT
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	eV = base.B2i32(eU != ht)
	if eV == 0 {
		goto dY
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+uint32(_consts[14]))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[14]))))
	mg = base.B2i32(eW != hu)
	if eW != hu {
		bt = c1
		bV = mg
		bu = eW
		bv = c2
		aT = bc
		bw = eV
		goto l
	}
dZ:
	hv = 1
	c1 = c1 + hv
	c2 = c2 + hv
	goto dX
D:
	eX = int32(1) << (uint(aS) % 32)
	hw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hw != 0 {
		goto d0
	}
	bs = c
d1:
	bU = *(*int32)(unsafe.Add(a, uint32(bs)+92))
	c4 = eX & bU
	if c4 != 0 {
		bt = bs
		bV = eX
		bu = c4
		bv = bU
		aT = bc
		bw = c3
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+92)) = int32(int64(eX) | int64(bU))
	hx = base.B2i32(aS != 1)
	if aS != 1 {
		bt = bs
		bV = hx
		bu = c4
		bv = bU
		aT = bc
		bw = c3
		goto l
	}
	c5 = bs
	eY = hx
	eZ = c4
	e0 = bU
	e1 = c3
	goto aF
dY:
	if eU != 0 {
		goto dZ
	}
	c3 = eV
	goto D
d0:
	bs = hw
	goto d1
aG:
	m.StepsLeft = b - 1
	mi = Fn1661(m, c5)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		o = c
		p = g
		q = bb
		r = aS
		s = c5
		t = eY
		u = eZ
		v = e0
		w = bc
		x = bT
		y = e1
		z = d
		A = h
		B = 3
		goto a
	}
	hy = mi
	goto aH
aI:
	ml = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	hz = ml
	goto aJ
aK:
	c6 = aS + 1
	hA = base.B2i32(c6 < aT)
	if c6 < aT {
		aS = c6
		ho = bt
		hp = hA
		eS = bu
		hq = bv
		bc = aT
		cY = bw
		goto aB
	}
	hB = c6
	hC = hA
	goto aL
aN:
	df = 0
	mo = m.G1
	if mo == 2 {
		goto d2
	}
	at = c
	hD = df
	hE = df
	e2 = df
d3:
	mx = m.G1
	if mx == 2 {
		goto d4
	}
	e3 = df
d5:
	mE = m.G1
	if mE == 0 {
		goto d6
	}
	dh = hD
	di = hE
d7:
	mH = m.G1
	if mH == 0 {
		goto d8
	}
	e4 = dh
d9:
	mJ = m.G1
	hJ = 0
	if base.B2i32(mJ == hJ)|base.B2i32(e3 == hJ) != 0 {
		goto ea
	}
	dj = e4
eb:
	mM = m.G1
	if mM == 0 {
		goto ec
	}
	hK = at
ed:
	hL = hK
	ao = dj
ee:
	mO = m.G1
	mP = m.G1
	if mP != 0 {
		goto ef
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ao)+108))
	mQ = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	dk = hM
	hN = base.B2i32(hM < mQ)
eg:
	if hN != 0 {
		goto eh
	}
	hO = 1
ei:
	if hO != 0 {
		goto ej
	}
	e5 = dk
ek:
	mV = m.G1
	if mV == 0 {
		goto el
	}
E:
	mX = m.G1
	if mX == 0 {
		goto em
	}
n:
	nd = m.G1
	if nd == 1 {
		o = c
		p = g
		q = bb
		r = c7
		s = c8
		t = c9
		u = da
		v = db
		w = dc
		x = dd
		y = de
		z = d
		A = h
		B = 4
		goto a
	}
	goto aO
d2:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 16
	ms = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(ms)))
	mt = *(*int32)(unsafe.Add(a, uint32(dg)))
	mu = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	mv = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	at = mt
	hD = mw
	hE = mu
	e2 = mv
	goto d3
F:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = hT
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = hR
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = hS
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = e2
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 16
	goto n
d4:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 4
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	e3 = mD
	goto d5
d6:
	mF = *(*int32)(unsafe.Add(a, uint32(at)+48))
	hF = mF + 1
	*(*int32)(unsafe.Add(a, uint32(at)+48)) = hF
	mG = *(*int32)(unsafe.Add(a, uint32(at)+8))
	dh = mG
	di = hF
	goto d7
d8:
	if dh != 0 {
		hL = at
		ao = dh
		goto ee
	}
	hG = *(*int32)(unsafe.Add(a, uint32(at)+112))
	if hG == 0 {
		goto en
	}
	hI = hG
eo:
	e4 = hI
	goto d9
en:
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(at)+27)))
	hH = mI | 128
	*(*uint16)(unsafe.Add(a, uint32(at)+27)) = uint16(hH)
	hI = hH
	goto eo
ea:
	m.StepsLeft = b - 1
	mK = Fn1764(m, at)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		hR = at
		hS = e4
		hT = 0
		goto F
	}
	dj = mK
	goto eb
ec:
	mN = base.B2i32(dj == 0)
	if dj == 0 {
		goto n
	}
	hK = mN
	goto ed
ef:
	dk = hL
	hN = e2
	goto eg
eh:
	hO = mO
	goto ei
ej:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(e3 == 1) != 0 {
		goto ep
	}
	hQ = dk
eq:
	mU = m.G1
	if mU == 0 {
		goto E
	}
	e5 = hQ
	goto ek
ep:
	m.StepsLeft = b - 1
	mS = Fn1777(m, ao, 4, 0, di, -1)
	a = m.M
	b = m.StepsLeft
	hP = 1
	mT = m.G1
	if mT == hP {
		hR = dk
		hS = ao
		hT = hP
		goto F
	}
	hQ = mS
	goto eq
el:
	*(*int32)(unsafe.Add(a, uint32(ao)+108)) = e5 + 1
	mW = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	dl = mW + e5*20
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = di
	*(*int64)(unsafe.Add(a, uint32(dl))) = 4
	goto E
em:
	mY = *(*int32)(unsafe.Add(a, uint32(ao)+156))
	*(*int32)(unsafe.Add(a, uint32(ao)+156)) = mY | 1
	mZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+16))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+4))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(m1)+9)))
	if m2 == 0 {
		goto n
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(ao)+160))
	*(*int32)(unsafe.Add(a, uint32(ao)+160)) = m3 | 1
	goto n
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	ng = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ng + 1
	X = c
	P = g
	Y = dn
	Z = do
	aa = dp
	ab = dq
	ac = bW
	ad = dr
	ae = ds
	af = dt
	ag = du
	ah = l
	Q = d
	R = h
	goto b
aQ:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if e9 == 0 {
		goto er
	}
	ni = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fa = ni + 12
	hU = -1
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = hU + 1
	hW = *(*int32)(unsafe.Add(a, uint32(fa)))
	hX = fa + 16
	if hW != e9 {
		fa = hX
		hU = hV
		goto es
	}
	hY = hX
	hZ = hW
	h0 = hV
et:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	bX = base.B2i32(nj != 1)
	dx = hY
	dy = hZ
	dz = e9
	n = h0
	goto aR
er:
	hY = dv
	hZ = dw
	h0 = -32768
	goto et
aS:
	h1 = nk
	goto aT
aU:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(l == 5) != 0 {
		goto eu
	}
	dA = bX
ev:
	no = m.G1
	if dA != 0 {
		goto ew
	}
	h2 = 1
ex:
	if h2 == 0 {
		X = c
		P = g
		Y = H
		Z = dA
		aa = dx
		ab = dy
		ac = dz
		ad = n
		ae = j
		af = bd
		ag = be
		ah = l
		Q = d
		R = h
		goto b
	}
	h3 = dA
	goto aV
eu:
	m.StepsLeft = b - 1
	nm = Fn2243(m, c, j)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		o = c
		p = g
		q = H
		r = bX
		s = dx
		t = dy
		u = dz
		v = n
		w = j
		x = bd
		y = be
		z = d
		A = h
		B = 5
		goto a
	}
	dA = nm
	goto ev
ew:
	h2 = no
	goto ex
aW:
	h4 = n << 4
	nq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nr = *(*int32)(unsafe.Add(a, uint32(h4+nq)))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ns = *(*int32)(unsafe.Add(a, uint32(h5)+388))
	dB = base.B2i32(ns == 0)
	bY = h5
	dC = h4
	ap = nr
	goto aX
aY:
	if dB != 0 {
		fb = dB
		goto x
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+201)))
	if h6 != 0 {
		fb = h6
		goto x
	}
	if n == 1 {
		goto ey
	}
	h7 = 16825689
ez:
	dD = h7
	goto aZ
ey:
	h7 = 16825670
	goto ez
a0:
	m.StepsLeft = b - 1
	nv = Fn2211(m, c, 9, dD, 0, ap)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		o = c
		p = g
		q = H
		r = dD
		s = bY
		t = dC
		u = ap
		v = n
		w = j
		x = bd
		y = be
		z = d
		A = h
		B = 6
		goto a
	}
	dE = nv
	goto a1
a2:
	h8 = nx
	goto a3
a4:
	if H != 0 {
		goto eA
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if nz == 1 {
		goto eB
	}
	if n == 1 {
		goto eC
	}
	ib = 11
eD:
	ic = ib
eE:
	id = ic
	ie = 0
eF:
	ig = *(*int32)(unsafe.Add(a, uint32(c)))
	nD = *(*int32)(unsafe.Add(a, uint32(ig)+388))
	nE = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = id
	bf = nE
	dF = ig
	S = ie
	T = base.B2i32(nD == 0)
	goto a5
eA:
	if n == 1 {
		goto eG
	}
	h9 = 17
eH:
	ic = h9
	goto eE
eG:
	h9 = 15
	goto eH
eB:
	ia = j + 52
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ia)))
	nA = *(*int32)(unsafe.Add(a, uint32(fc)))
	if d != nA {
		ia = fc + 24
		goto eI
	}
	nB = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+4))
	id = 30
	ie = nC
	goto eF
eC:
	ib = 13
	goto eD
a6:
	if T != 0 {
		b1 = bx
		i = bf
		b2 = dF
		goto m
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+201)))
	if fd != 0 {
		b1 = bx
		i = bf
		b2 = fd
		goto m
	}
	dG = fd
	goto a7
a8:
	m.StepsLeft = b - 1
	nH = Fn2211(m, c, bx, bf, S, ap)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		o = c
		p = g
		q = H
		r = bx
		s = bf
		t = dG
		u = ap
		v = n
		w = j
		x = S
		y = T
		z = d
		A = h
		B = 7
		goto a
	}
	dH = nH
	goto a9
ba:
	if dH != 0 {
		X = c
		P = g
		Y = H
		Z = dH
		aa = bf
		ab = dG
		ac = ap
		ad = n
		ae = j
		af = S
		ag = T
		ah = l
		Q = d
		R = h
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)+388))
	nK = base.B2i32(ih == 0)
	if ih == 0 {
		b1 = nK
		i = fe
		b2 = bZ
		goto m
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+201)))
	if ff != 0 {
		b1 = ff
		i = fe
		b2 = bZ
		goto m
	}
	fg = ff
	b0 = fe
	dI = bZ
	goto bb
bc:
	m.StepsLeft = b - 1
	nM = Fn2211(m, c, 9, b0, 0, ap)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		o = c
		p = g
		q = H
		r = fg
		s = b0
		t = dI
		u = ap
		v = n
		w = j
		x = S
		y = T
		z = d
		A = h
		B = 8
		goto a
	}
	dJ = nM
	goto bd
be:
	if dJ != 0 {
		X = c
		P = g
		Y = H
		Z = dJ
		aa = b0
		ab = dI
		ac = ap
		ad = n
		ae = j
		af = S
		ag = T
		ah = l
		Q = d
		R = h
		goto b
	}
	nP = *(*int32)(unsafe.Add(a, uint32(j)))
	ii = nP
	goto bf
bg:
	fh = b1
	goto bh
bi:
	if fh != 0 {
		bi = ap
		goto G
	}
	aU = 0
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fi == aU {
		goto eJ
	}
	if fi&223 != 83 {
		goto eK
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if fj == 0 {
		goto eL
	}
	if fj&223 != 81 {
		goto eM
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if fk == 0 {
		goto eN
	}
	if fk&223 != 76 {
		goto eO
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if fl == 0 {
		goto eP
	}
	if fl&223 != 73 {
		goto eQ
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if fm == 0 {
		goto eR
	}
	if fm&223 != 84 {
		goto eS
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if fn == 0 {
		goto eT
	}
	if fn&223 != 69 {
		goto eU
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if fo == 0 {
		goto eV
	}
	if fo == 95 {
		goto eW
	}
	bg = fo + 17921408
	bh = 16910462
j:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	aV = nS
	aH = bh
f:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(nT)+uint32(_consts[14]))))
	if aV != nU {
		bi = aH
		goto G
	}
eW:
	U = 0
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	if fp == U {
		goto eX
	}
	dK = fp + 17921408
	O = fp & 223
	if O != 83 {
		goto eY
	}
	dL = 0
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if fq == dL {
		goto eZ
	}
	if fq&223 != 84 {
		goto e0
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if fr == 0 {
		goto e1
	}
	if fr&223 != 65 {
		goto e2
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if b3 == 0 {
		goto e3
	}
	nV = base.B2i32(b3&223 == 84)
	if b3&223 == 84 {
		aA = H
		bj = dK
		bk = nV
		ak = U
		I = b3
		J = O
		goto i
	}
	dM = b3 + 17921408
	dN = 16798531
p:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	b4 = nW
	dO = dN
q:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(nX)+uint32(_consts[14]))))
	nY = base.B2i32(V == b4)
	if V == b4 {
		aA = H
		bj = dK
		bk = nY
		ak = U
		I = V
		J = O
		goto i
	}
	if O != 80 {
		ax = dK
		ay = 16804411
		goto d
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if fs == 0 {
		goto e4
	}
	if fs&223 != 65 {
		goto e5
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ft == 0 {
		goto e6
	}
	if ft&223 != 82 {
		goto e7
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if fu == 0 {
		goto e8
	}
	if fu&223 != 65 {
		goto e9
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	if fv == 0 {
		goto fa
	}
	if fv&223 != 77 {
		goto fb
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if fw == 0 {
		goto fc
	}
	if fw&223 != 69 {
		goto fd
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	if fx == 0 {
		goto fe
	}
	if fx&223 != 84 {
		goto ff
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	if fy == 0 {
		goto fg
	}
	if fy&223 != 69 {
		goto fh
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	if fz == 0 {
		goto fi
	}
	if fz&223 != 82 {
		goto fj
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if b5 == 0 {
		goto fk
	}
	nZ = base.B2i32(b5&223 == 83)
	if b5&223 == 83 {
		aA = H
		bj = nZ
		bk = b5
		ak = U
		I = V
		J = O
		goto i
	}
	ax = b5 + 17921408
	ay = 16804420
d:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	aj = ay
	W = n0
	aq = V
	ar = O
c:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(n1)+uint32(_consts[14]))))
	ik = base.B2i32(W != ij)
	if W != ij {
		b6 = ik
		b7 = aj
		b8 = W
		b9 = aq
		ca = ar
		goto k
	}
	aA = H
	bj = ik
	bk = aj
	ak = W
	I = aq
	J = ar
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = i
	cb = h - -64
	dP = b6
	dQ = b7
	dR = b8
	dS = b9
	dT = ca
	goto bj
G:
	az = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if az&4096 == 0 {
		goto o
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	if n2&16 == 0 {
		goto o
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(d)+428))
	if n3 != 0 {
		goto o
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if n4 != 0 {
		goto o
	}
	il = *(*int32)(unsafe.Add(a, uint32(d)+408))
	n5 = base.B2i32(il <= 0)
	if il <= 0 {
		b6 = n5
		b7 = az
		b8 = bi
		b9 = S
		ca = T
		goto k
	}
	im = az & 32768
	if im != 0 {
		b6 = im
		b7 = az
		b8 = bi
		b9 = S
		ca = T
		goto k
	}
	in = *(*int32)(unsafe.Add(a, uint32(d)+432))
	io = base.B2i32(in == 0)
	if in == 0 {
		aA = H
		bj = io
		bk = az
		ak = bi
		I = S
		J = T
		goto i
	}
	b6 = io
	b7 = az
	b8 = bi
	b9 = S
	ca = T
	goto k
eJ:
	aV = aU
	aH = 16910456
	goto f
eK:
	bg = fi + 17921408
	bh = 16910456
	goto j
eL:
	aV = aU
	aH = 16910457
	goto f
eM:
	bg = fj + 17921408
	bh = 16910457
	goto j
eN:
	aV = aU
	aH = 16910458
	goto f
eO:
	bg = fk + 17921408
	bh = 16910458
	goto j
eP:
	aV = aU
	aH = 16910459
	goto f
eQ:
	bg = fl + 17921408
	bh = 16910459
	goto j
eR:
	aV = aU
	aH = 16910460
	goto f
eS:
	bg = fm + 17921408
	bh = 16910460
	goto j
eT:
	aV = aU
	aH = 16910461
	goto f
eU:
	bg = fn + 17921408
	bh = 16910461
	goto j
eV:
	aV = aU
	aH = 16910462
	goto f
eX:
	aj = 16804411
	W = U
	aq = S
	ar = T
	goto c
eY:
	dM = dK
	dN = 16798528
	goto p
eZ:
	b4 = dL
	dO = 16798529
	goto q
e0:
	dM = fq + 17921408
	dN = 16798529
	goto p
e1:
	b4 = dL
	dO = 16798530
	goto q
e2:
	dM = fr + 17921408
	dN = 16798530
	goto p
e3:
	b4 = dL
	dO = 16798531
	goto q
e4:
	aj = 16804412
	W = U
	aq = V
	ar = O
	goto c
e5:
	ax = fs + 17921408
	ay = 16804412
	goto d
e6:
	aj = 16804413
	W = U
	aq = V
	ar = O
	goto c
e7:
	ax = ft + 17921408
	ay = 16804413
	goto d
e8:
	aj = 16804414
	W = U
	aq = V
	ar = O
	goto c
e9:
	ax = fu + 17921408
	ay = 16804414
	goto d
fa:
	aj = 16804415
	W = U
	aq = V
	ar = O
	goto c
fb:
	ax = fv + 17921408
	ay = 16804415
	goto d
fc:
	aj = 16804416
	W = U
	aq = V
	ar = O
	goto c
fd:
	ax = fw + 17921408
	ay = 16804416
	goto d
fe:
	aj = 16804417
	W = U
	aq = V
	ar = O
	goto c
ff:
	ax = fx + 17921408
	ay = 16804417
	goto d
fg:
	aj = 16804418
	W = U
	aq = V
	ar = O
	goto c
fh:
	ax = fy + 17921408
	ay = 16804418
	goto d
fi:
	aj = 16804419
	W = U
	aq = V
	ar = O
	goto c
fj:
	ax = fz + 17921408
	ay = 16804419
	goto d
fk:
	aj = 16804420
	W = U
	aq = V
	ar = O
	goto c
o:
	ip = base.B2i32(az&32768 == 0)
	if az&32768 == 0 {
		aA = H
		bj = ip
		bk = az
		ak = bi
		I = S
		J = T
		goto i
	}
	b6 = ip
	b7 = az
	b8 = bi
	b9 = S
	ca = T
	goto k
bk:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16898498, cb)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		o = c
		p = g
		q = cb
		r = dP
		s = i
		t = dQ
		u = dR
		v = n
		w = j
		x = dS
		y = dT
		z = d
		A = h
		B = 9
		goto a
	}
	goto bl
bm:
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	dU = base.B2i32(aA == 0)
	as = oa
	goto bn
bo:
	if dU != 0 {
		cd = aA
		ir = dU
		goto bs
	}
	iq = base.B2i32(as&255 == 2)
	if as&255 == 2 {
		aB = aA
		fA = iq
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = i
	cc = h + 48
	dV = iq
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16814127, cc)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		o = c
		p = g
		q = cc
		r = dV
		s = i
		t = as
		u = ak
		v = n
		w = j
		x = I
		y = J
		z = d
		A = h
		B = 10
		goto a
	}
	goto br
bt:
	is = base.B2i32(as&255 != 2)
	if as&255 != 2 {
		aB = cd
		fA = is
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	dW = is
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16811936, h)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		o = c
		p = g
		q = cd
		r = dW
		s = i
		t = as
		u = ak
		v = n
		w = j
		x = I
		y = J
		z = d
		A = h
		B = 11
		goto a
	}
	goto bw
bx:
	ok = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dX = ok
	goto by
bz:
	if dX != 0 {
		iy = dX
		goto bF
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if it == 0 {
		goto fl
	}
	iv = it
fm:
	fB = iv
	goto bA
fl:
	om = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	iu = om | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(iu)
	iv = iu
	goto fm
bB:
	m.StepsLeft = b - 1
	oo = Fn1764(m, c)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		o = c
		p = g
		q = aB
		r = fB
		s = i
		t = as
		u = ak
		v = n
		w = j
		x = I
		y = J
		z = d
		A = h
		B = 12
		goto a
	}
	dY = oo
	goto bC
bD:
	iw = base.B2i32(dY == 0)
	if dY == 0 {
		X = c
		P = g
		Y = aB
		Z = iw
		aa = i
		ab = as
		ac = ak
		ad = n
		ae = j
		af = I
		ag = J
		ah = l
		Q = d
		R = h
		goto b
	}
	ix = iw
	goto bE
bG:
	iz = int32(1) << (uint(n) % 32)
	iA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if iA != 0 {
		goto fn
	}
	fC = c
fo:
	iB = *(*int32)(unsafe.Add(a, uint32(fC)+92))
	dZ = iz & iB
	au = fC
	aW = iz
	by = iB
	goto bH
fn:
	fC = iA
	goto fo
bI:
	if dZ != 0 {
		fE = dZ
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(au)+92)) = aW | by
	iC = base.B2i32(n != 1)
	if n != 1 {
		fE = iC
		goto z
	}
	fD = iC
	goto bJ
bK:
	m.StepsLeft = b - 1
	ou = Fn1661(m, au)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		o = c
		p = g
		q = aB
		r = fD
		s = au
		t = aW
		u = by
		v = n
		w = j
		x = I
		y = J
		z = d
		A = h
		B = 13
		goto a
	}
	iD = ou
	goto bL
bM:
	ox = *(*int32)(unsafe.Add(a, uint32(au)+88))
	*(*int32)(unsafe.Add(a, uint32(au)+88)) = aW | ox
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(au)+20)))
	iE = oy | 1
	*(*uint8)(unsafe.Add(a, uint32(au)+20)) = uint8(iE)
	fF = iE
	goto bN
bO:
	if aB != 0 {
		e = c
		K = g
		aD = aB
		jx = fF
		aE = aW
		D = n
		k = j
		f1 = I
		L = l
		N = d
		E = h
		goto bU
	}
	oA = *(*int32)(unsafe.Add(a, uint32(j)))
	ce = oA
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn2244(m, c, n, 16849694, ce)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		o = c
		p = g
		q = aB
		r = ce
		s = au
		t = aW
		u = by
		v = n
		w = j
		x = I
		y = J
		z = d
		A = h
		B = 14
		goto a
	}
	goto bR
bS:
	oE = m.G1
	if oE == 2 {
		goto fp
	}
	iF = G
	C = c
	fG = G
	fH = G
	iG = G
	bz = g
	bl = j
	iH = G
fq:
	oR = m.G1
	if oR == 2 {
		goto fr
	}
	aI = G
fs:
	oY = m.G1
	if oY == 0 {
		goto ft
	}
	fI = iF
	cf = iG
	cg = iH
fu:
	o1 = m.G1
	if o1 == 0 {
		goto fv
	}
	fJ = fI
fw:
	o3 = m.G1
	iN = 0
	if base.B2i32(o3 == iN)|base.B2i32(aI == iN) != 0 {
		goto fx
	}
	iO = cf
fy:
	iP = fJ
	F = iO
fz:
	o6 = m.G1
	if o6 == 0 {
		goto fA
	}
	d2 = iP
	fS = fG
	bB = fH
fB:
	pd = m.G1
	pe = m.G1
	if pe != 0 {
		goto fC
	}
	if d2 != 0 {
		bE = d2
		aC = fS
		goto r
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bl)+48))
	if i9 == 0 {
		goto g
	}
	fT = i9
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+24)))
	if pf != 0 {
		goto H
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+34)))
	if pg&8 != 0 {
		goto H
	}
	ja = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if ja != 0 {
		fT = ja
		goto fD
	}
g:
	ql = m.G1
	if ql == 1 {
		o = c
		p = g
		q = aB
		r = ce
		s = au
		t = aW
		u = by
		v = n
		w = j
		x = I
		y = J
		z = d
		A = h
		B = 15
		goto a
	}
	goto bT
fp:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 32
	oI = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(oI)))
	oJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	oK = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	oN = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	oO = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	oP = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	iF = oQ
	C = oJ
	fG = oL
	fH = oM
	iG = oN
	bz = oP
	bl = oK
	iH = oO
	goto fq
e:
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = a4
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 4
	qh = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(a5)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(a5)+28)) = cg
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 32
	goto g
fr:
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU - 4
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	aI = oX
	goto fs
ft:
	iI = *(*int32)(unsafe.Add(a, uint32(C)))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+33)))
	if oZ&64 == 0 {
		goto g
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+43)))
	if iJ != 0 {
		goto g
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fI = iJ
	cf = o0
	cg = iI
	goto fu
fv:
	if cf != 0 {
		iP = fI
		F = cf
		goto fz
	}
	iK = *(*int32)(unsafe.Add(a, uint32(C)+112))
	if iK == 0 {
		goto fE
	}
	iM = iK
fF:
	fJ = iM
	goto fw
fE:
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(C)+27)))
	iL = o2 | 128
	*(*uint16)(unsafe.Add(a, uint32(C)+27)) = uint16(iL)
	iM = iL
	goto fF
fx:
	m.StepsLeft = b - 1
	o4 = Fn1764(m, C)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		aY = fJ
		aZ = C
		a0 = fG
		a1 = fH
		a2 = cf
		a3 = bz
		a4 = 0
		goto e
	}
	iO = o4
	goto fy
fA:
	bA = *(*int32)(unsafe.Add(a, uint32(bl)+60))
	fK = *(*int32)(unsafe.Add(a, uint32(bl)))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	if iQ != 0 {
		goto fG
	}
	fM = G
fH:
	iV = *(*int32)(unsafe.Add(a, uint32(bA)+68))
	if iV != 0 {
		goto fI
	}
	iX = bA + 60
	iY = bA - -64
fJ:
	iZ = 18703460
	i0 = *(*int32)(unsafe.Add(a, uint32(iX)))
	if i0 == 0 {
		fQ = iZ
		fR = bA
		goto s
	}
	i1 = bA
	i2 = iY
	i3 = i0
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(i2)))
	o9 = *(*int32)(unsafe.Add(a, uint32(d0)+16))
	if fM != o9 {
		fP = i1
		goto I
	}
	pa = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	fN = fK
	fO = pa
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	if d1 == i4 {
		goto fM
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[14]))))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[14]))))
	pb = base.B2i32(i5 != i6)
	if i5 != i6 {
		fP = pb
		goto I
	}
fN:
	i7 = 1
	fN = fN + i7
	fO = fO + i7
	goto fL
fG:
	fL = fK + 1
	iR = iQ
	iS = G
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = (iS + iR&223) * -1640531535
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if iU != 0 {
		fL = fL + 1
		iR = iU
		iS = iT
		goto fO
	}
	fM = iT
	goto fH
fI:
	o7 = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	o8 = base.I32_rem_u_s(fM, o7)
	iW = iV + o8<<3
	iX = iW
	iY = iW + 4
	goto fJ
s:
	pc = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	d2 = pc
	fS = 0
	bB = fR
	goto fB
fP:
	fQ = iZ
	fR = fP
	goto s
I:
	i8 = i3 - 1
	if i8 != 0 {
		i1 = fP
		i2 = d0
		i3 = i8
		goto fK
	}
	goto fP
fM:
	if d1 != 0 {
		goto fN
	}
	fQ = d0
	fR = d1
	goto s
r:
	pp = m.G1
	if pp == 0 {
		goto fQ
	}
fR:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(aI == 2) != 0 {
		goto fS
	}
	d3 = bz
fT:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(aI == 3) != 0 {
		goto fU
	}
fV:
	px = m.G1
	if px == 0 {
		goto fW
	}
	bm = d3
fX:
	pB = m.G1
	pC = m.G1
	if pC != 0 {
		goto fY
	}
	if bm != 0 {
		fY = bE
		d5 = C
		fZ = bB
		goto J
	}
	fV = *(*int32)(unsafe.Add(a, uint32(F)+108))
	pD = *(*int32)(unsafe.Add(a, uint32(F)+112))
	bF = fV
	bG = fV + 2
	jh = base.B2i32(fV < pD)
fZ:
	if jh != 0 {
		goto f0
	}
	ji = 1
f1:
	if ji != 0 {
		goto f2
	}
f3:
	pI = m.G1
	if pI == 0 {
		goto f4
	}
	jl = bF
f5:
	jm = jl
f6:
	pK = m.G1
	if pK == 0 {
		goto f7
	}
	cj = jm
f8:
	pM = m.G1
	if pM == 0 {
		goto f9
	}
ga:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(aI == 5) != 0 {
		goto gb
	}
	jn = cj
gc:
	bn = jn
gd:
	pT = m.G1
	if pT == 0 {
		goto ge
	}
	fW = C
	fX = bG
gf:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(aI == 6) != 0 {
		goto gg
	}
	jr = fW
gh:
	pY = m.G1
	if pY == 0 {
		goto gi
	}
	jt = jr
	ju = fX
gj:
	fY = bn
	d5 = jt
	fZ = ju
J:
	p2 = m.G1
	p3 = m.G1
	if p3 != 0 {
		goto gk
	}
	if aC == 0 {
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p4 = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	p5 = *(*int32)(unsafe.Add(a, uint32(f0)+68))
	d6 = aC ^ -1
	d7 = f0
	jv = base.B2i32(0 <= p4+p5)
gl:
	if jv != 0 {
		goto gm
	}
	jw = 1
gn:
	if jw != 0 {
		goto gp
	}
gq:
	p9 = m.G1
	if p9 == 0 {
		goto gr
	}
gs:
	goto g
fC:
	bC = d2
	bD = fS
	jd = bl
gt:
	if jd != 0 {
		goto gu
	}
	je = 1
gv:
	if je != 0 {
		goto gw
	}
gx:
	pn = m.G1
	if pn == 0 {
		goto gy
	}
	jg = bC
gz:
	bE = jg
	aC = bD
	goto r
gA:
	ph = *(*int32)(unsafe.Add(a, uint32(C)+64))
	jb = ph - 1
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(F)+108))
	pi = *(*int32)(unsafe.Add(a, uint32(F)+112))
	bC = jc
	bD = jb
	jd = base.B2i32(jc < pi)
	goto gt
H:
	goto gA
gu:
	je = pd
	goto gv
gw:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(aI == 1) != 0 {
		goto gB
	}
gC:
	pm = m.G1
	if pm == 0 {
		bE = bC
		aC = bD
		goto r
	}
	goto gx
gB:
	fU = 1
	m.StepsLeft = b - 1
	pk = Fn1777(m, F, 50, fU, bD, 0)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == fU {
		aY = bC
		aZ = C
		a0 = bD
		a1 = bB
		a2 = F
		a3 = bz
		a4 = fU
		goto e
	}
	goto gC
gy:
	*(*int32)(unsafe.Add(a, uint32(F)+108)) = bC + 1
	po = *(*int32)(unsafe.Add(a, uint32(F)+104))
	ch = po + bC*20
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = jf
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = jf
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(ch))) = 4294967346
	jg = ch
	goto gz
fQ:
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(C)+27)))
	pr = pq | 1
	*(*uint16)(unsafe.Add(a, uint32(C)+27)) = uint16(pr)
	goto fR
fS:
	m.StepsLeft = b - 1
	pt = Fn2361(m, cg, bz, 0)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		aY = bE
		aZ = C
		a0 = aC
		a1 = bB
		a2 = F
		a3 = bz
		a4 = 2
		goto e
	}
	d3 = pt
	goto fT
fU:
	m.StepsLeft = b - 1
	Fn2173(m, C, d3, 0)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		aY = bE
		aZ = C
		a0 = aC
		a1 = bB
		a2 = F
		a3 = d3
		a4 = 3
		goto e
	}
	goto fV
fW:
	py = int32(*(*uint16)(unsafe.Add(a, uint32(C)+27)))
	pz = py & 65534
	*(*uint16)(unsafe.Add(a, uint32(C)+27)) = uint16(pz)
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+34)))
	bm = pA & 8
	goto fX
fY:
	bF = bE
	bG = bB
	jh = bm
	goto fZ
f0:
	ji = pB
	goto f1
f2:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(aI == 4) != 0 {
		goto gD
	}
gE:
	pH = m.G1
	if pH == 0 {
		jm = bF
		goto f6
	}
	goto f3
gD:
	jj = 0
	m.StepsLeft = b - 1
	pF = Fn1777(m, F, 50, jj, bG, jj)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		aY = bF
		aZ = C
		a0 = aC
		a1 = bG
		a2 = F
		a3 = bm
		a4 = 4
		goto e
	}
	goto gE
f4:
	*(*int32)(unsafe.Add(a, uint32(F)+108)) = bF + 1
	pJ = *(*int32)(unsafe.Add(a, uint32(F)+104))
	ci = pJ + bF*20
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = jk
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = jk
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(ci))) = 50
	jl = ci
	goto f5
f7:
	pL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cj = pL
	goto f8
f9:
	if cj != 0 {
		bn = cj
		goto gd
	}
	pN = *(*int32)(unsafe.Add(a, uint32(C)+112))
	if pN == 0 {
		goto gF
	}
gG:
	goto ga
gF:
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(C)+27)))
	pP = pO | 128
	*(*uint16)(unsafe.Add(a, uint32(C)+27)) = uint16(pP)
	goto gG
gb:
	m.StepsLeft = b - 1
	pR = Fn1764(m, C)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		aY = cj
		aZ = C
		a0 = aC
		a1 = bG
		a2 = F
		a3 = bm
		a4 = 5
		goto e
	}
	jn = pR
	goto gc
ge:
	jo = *(*int32)(unsafe.Add(a, uint32(C)+112))
	if jo != 0 {
		goto gH
	}
	d4 = C
gI:
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(d4)+27)))
	jp = pU | 2
	*(*uint16)(unsafe.Add(a, uint32(d4)+27)) = uint16(jp)
	fW = jp
	fX = d4
	goto gf
gH:
	d4 = jo
	goto gI
gg:
	jq = 0
	m.StepsLeft = b - 1
	pW = Fn2208(m, bn, 71, 787, 2, jq, jq, -1)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		aY = bn
		aZ = fW
		a0 = aC
		a1 = fX
		a2 = F
		a3 = bm
		a4 = 6
		goto e
	}
	jr = pW
	goto gh
gi:
	ck = *(*int32)(unsafe.Add(a, uint32(bn)+108))
	pZ = base.B2i32(ck <= 0)
	if ck <= 0 {
		fY = bn
		d5 = pZ
		fZ = ck
		goto J
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bn)+104))
	js = p0 + ck*20 - 18
	p1 = 4
	*(*uint16)(unsafe.Add(a, uint32(js))) = uint16(p1)
	jt = js
	ju = ck
	goto gj
gk:
	d6 = fY
	d7 = aC
	jv = d5
	goto gl
gm:
	jw = p2
	goto gn
gp:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(aI == 7) != 0 {
		goto gJ
	}
gK:
	p8 = m.G1
	if p8 == 0 {
		goto g
	}
	goto gq
gJ:
	m.StepsLeft = b - 1
	Fn2356(m, d7, F, d6)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		aY = d6
		aZ = d5
		a0 = d7
		a1 = fZ
		a2 = F
		a3 = bm
		a4 = 7
		goto e
	}
	goto gK
gr:
	qa = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	qb = *(*int32)(unsafe.Add(a, uint32(F)+108))
	*(*int32)(unsafe.Add(a, uint32(qa+d6<<2))) = qb
	goto gs
bV:
	jy = *(*int32)(unsafe.Add(a, uint32(e)))
	qn = *(*int32)(unsafe.Add(a, uint32(jy)+16))
	qo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(e)+112))
	d8 = jy
	cl = qp
	av = qn
	cm = qo
	goto bW
bX:
	if cm != 0 {
		jD = d8
		d9 = cl
		f = cm
		goto b3
	}
	if cl == 0 {
		goto gL
	}
	jA = d8
gM:
	f2 = jA
	goto bY
gL:
	qr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+27)))
	jz = qr | 128
	*(*uint16)(unsafe.Add(a, uint32(e)+27)) = uint16(jz)
	jA = jz
	goto gM
bZ:
	m.StepsLeft = b - 1
	qt = Fn1764(m, e)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		o = e
		p = K
		q = aD
		r = f2
		s = cl
		t = aE
		u = av
		v = D
		w = k
		x = f1
		y = cm
		z = N
		A = E
		B = 16
		goto a
	}
	jB = qt
	goto b0
b1:
	qw = *(*int32)(unsafe.Add(a, uint32(e)+112))
	jC = qw
	goto b2
b4:
	if d9 != 0 {
		goto gN
	}
	f3 = e
gO:
	jE = *(*int32)(unsafe.Add(a, uint32(f3)+92))
	ea = jE
	aF = f3
	aG = aE & jE
	goto b5
gN:
	f3 = d9
	goto gO
b6:
	if aG != 0 {
		f5 = ea
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+92)) = ea | aE
	jF = base.B2i32(D != 1)
	if D != 1 {
		f5 = jF
		goto A
	}
	f4 = jF
	goto b7
b8:
	m.StepsLeft = b - 1
	qA = Fn1661(m, aF)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		o = e
		p = K
		q = aD
		r = f4
		s = aF
		t = aE
		u = av
		v = D
		w = k
		x = aG
		y = f
		z = N
		A = E
		B = 17
		goto a
	}
	jG = qA
	goto b9
ca:
	qD = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = aE | qD
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+20)))
	jH = 1
	qF = qE | jH
	*(*uint8)(unsafe.Add(a, uint32(aF)+20)) = uint8(qF)
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	eb = base.B2i32(qG != jH)
	goto cb
cc:
	if eb != 0 {
		f8 = eb
		f9 = aF
		ga = aE
		goto B
	}
	jI = *(*int32)(unsafe.Add(a, uint32(f)+108))
	qI = *(*int32)(unsafe.Add(a, uint32(f)+112))
	cn = base.B2i32(jI < qI)
	bH = jI
	goto cd
ce:
	jJ = qJ
	goto cf
cg:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(L == 18) != 0 {
		goto gP
	}
	f7 = cn
gQ:
	qN = m.G1
	if qN == 0 {
		f8 = f7
		f9 = bH
		ga = aE
		goto B
	}
	jK = f7
	goto ch
gP:
	f6 = 0
	m.StepsLeft = b - 1
	qL = Fn1777(m, f, 174, f6, f6, f6)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		o = e
		p = K
		q = aD
		r = cn
		s = bH
		t = aE
		u = av
		v = D
		w = k
		x = aG
		y = f
		z = N
		A = E
		B = 18
		goto a
	}
	f7 = qL
	goto gQ
ci:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = bH + 1
	jL = *(*int32)(unsafe.Add(a, uint32(f)+104))
	jM = bH * 20
	co = jL + jM
	kX = 0
	*(*int64)(unsafe.Add(a, uint32(co)+1)) = kX
	qP = 174
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(qP)
	*(*int64)(unsafe.Add(a, uint32(co)+9)) = kX
	*(*int32)(unsafe.Add(a, uint32(co)+16)) = 0
	jN = jL
	jO = co
	jP = jM
	goto cj
ck:
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if jQ != 0 {
		goto gR
	}
	gb = e
gS:
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+27)))
	if qR&8 != 0 {
		goto gT
	}
	aJ = 0
gU:
	jT = *(*int32)(unsafe.Add(a, uint32(k)+56))
	qS = *(*int32)(unsafe.Add(a, uint32(e)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(qT)+28))
	jU = *(*int32)(unsafe.Add(a, uint32(gc)+48))
	if jU != 0 {
		goto gV
	}
	cq = jT
gW:
	if aJ == 0 {
		goto gX
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if qY == 151 {
		goto gY
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	q2 = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if q1 == q2 {
		goto K
	}
	cr = cq
t:
	ec = base.B2i32(cr == 0)
	gm = cr
	cs = D << 4
	goto cl
gR:
	gb = jQ
	goto gS
gT:
	jR = *(*int32)(unsafe.Add(a, uint32(gb)+176))
	if jR != 0 {
		goto gZ
	}
	jS = 0
g0:
	aJ = jS
	goto gU
gZ:
	jS = jR + 8
	goto g0
gV:
	aK = jT
	gd = jU
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+10)))
	if qU != 0 {
		aL = aK
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	qV = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if ge != qV {
		aL = aK
		goto h
	}
	gf = *(*int32)(unsafe.Add(a, uint32(k)))
	jV = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if jV != 0 {
		goto g2
	}
	if gf != 0 {
		aL = aK
		goto h
	}
	if gc == ge {
		aL = aK
		goto h
	}
g3:
	*(*int32)(unsafe.Add(a, uint32(cp)+36)) = aK
	aL = cp
h:
	jY = *(*int32)(unsafe.Add(a, uint32(gd)))
	if jY != 0 {
		aK = aL
		gd = jY
		goto g1
	}
	cq = aL
	goto gW
g2:
	if gf == 0 {
		aL = aK
		goto h
	}
	gg = gf
	gh = jV
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	if gi == jW {
		goto g5
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+uint32(_consts[14]))))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+uint32(_consts[14]))))
	if qW != qX {
		aL = aK
		goto h
	}
g6:
	jX = 1
	gg = gg + jX
	gh = gh + jX
	goto g4
g5:
	if gi != 0 {
		goto g6
	}
	if gc != ge {
		goto g3
	}
	aL = aK
	goto h
gX:
	cr = cq
	goto t
K:
	q3 = *(*int32)(unsafe.Add(a, uint32(k)))
	q4 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gj = q3
	gk = q4
g7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if gl == jZ {
		goto g8
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[14]))))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+uint32(_consts[14]))))
	if q5 == q6 {
		goto L
	}
	cr = cq
	goto t
gY:
	qZ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(k)+60))
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = q0
	goto K
L:
	j0 = 1
	gj = gj + j0
	gk = gk + j0
	goto g7
g9:
	*(*int32)(unsafe.Add(a, uint32(aJ)+36)) = cq
	cr = aJ
	goto t
g8:
	if gl == 0 {
		goto g9
	}
	goto L
cm:
	j1 = q7
	goto cn
co:
	ct = gm
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(L == 19) != 0 {
		goto hb
	}
hc:
	ra = m.G1
	if ra == 0 {
		goto hd
	}
	j2 = ct
he:
	j3 = j2
	goto cp
hb:
	m.StepsLeft = b - 1
	Fn2246(m, e, ct)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		o = e
		p = K
		q = aD
		r = ec
		s = ct
		t = cs
		u = av
		v = D
		w = k
		x = aG
		y = f
		z = N
		A = E
		B = 19
		goto a
	}
	goto hc
hd:
	gn = *(*int32)(unsafe.Add(a, uint32(ct)+36))
	if gn != 0 {
		ct = gn
		goto ha
	}
	j2 = gn
	goto he
cq:
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	ed = base.B2i32(rc&8 == 0)
	cu = cs + av
	goto cr
cs:
	if ed != 0 {
		j5 = ed
		cv = cs
		goto cw
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	re = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = re
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = j4
	ee = E + 32
	gp = j4
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn2227(m, e, 16919835, ee)
	a = m.M
	b = m.StepsLeft
	rg = m.G1
	if rg == 1 {
		o = e
		p = K
		q = aD
		r = ee
		s = cu
		t = gp
		u = av
		v = D
		w = k
		x = aG
		y = f
		z = N
		A = E
		B = 20
		goto a
	}
	goto cv
cx:
	j6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	ri = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ri
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = j6
	bI = E + 16
	gq = j6
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn2227(m, e, 16974666, bI)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		o = e
		p = K
		q = aD
		r = bI
		s = gq
		t = cv
		u = av
		v = D
		w = k
		x = aG
		y = f
		z = N
		A = E
		B = 21
		goto a
	}
	goto cA
cB:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	bJ = rm
	goto cC
cD:
	if aD != 0 {
		kn = aD
		gB = bI
		cA = bJ
		gC = cv
		gD = av
		gE = aG
		goto cU
	}
	j7 = base.B2i32(bJ&255 == 1)
	if bJ&255 == 1 {
		kq = j7
		en = bI
		kr = bJ
		eo = cv
		ks = av
		ep = aG
		goto cX
	}
	ro = *(*int32)(unsafe.Add(a, uint32(k)+20))
	j8 = j7
	j9 = 0
	bK = ro
	goto cE
cF:
	eh = ef - 1
	if uint32(bK) <= uint32(eh) {
		goto hf
	}
	gu = 0
hg:
	gv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gv != 0 {
		goto hh
	}
	gz = gu
	kb = gv
	kc = eg
hi:
	ek = base.B2i32(gz == 0)
	cw = eh
	a6 = gz
	cx = kb
	cy = kc
	goto cG
hf:
	gu = bK
	goto hg
hh:
	ei = gu
	gw = gv
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(gw)+44))
	if uint32(ei) < uint32(ej) {
		goto hk
	}
	ka = ei
hl:
	rq = base.B2i32(uint32(eh) < uint32(ej))
	if uint32(eh) < uint32(ej) {
		goto hm
	}
	gx = ka
hn:
	gy = *(*int32)(unsafe.Add(a, uint32(gw)+20))
	if gy != 0 {
		ei = gx
		gw = gy
		goto hj
	}
	gz = gx
	kb = gy
	kc = rq
	goto hi
hk:
	ka = ej
	goto hl
hm:
	gx = ei
	goto hn
cH:
	if ek != 0 {
		ki = ek
		kj = cw
		kk = cx
		kl = cy
		goto cR
	}
	rs = *(*int32)(unsafe.Add(a, uint32(k)+60))
	a7 = rs
	goto cI
cJ:
	kd = rt
	goto cK
cL:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(L == 22) != 0 {
		goto ho
	}
hp:
	rw = m.G1
	if rw == 0 {
		gr = a7
		gs = cw
		ef = a6
		gt = cx
		eg = cy
		goto C
	}
	goto cM
ho:
	m.StepsLeft = b - 1
	Fn2247(m, e, a6, -32768)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == 1 {
		o = e
		p = K
		q = a7
		r = cw
		s = a6
		t = cx
		u = cy
		v = D
		w = k
		x = bK
		y = f
		z = N
		A = E
		B = 22
		goto a
	}
	goto hp
cN:
	ry = *(*int32)(unsafe.Add(a, uint32(e)))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+16))
	gA = rz + 12
	ke = -1
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = ke + 1
	kg = *(*int32)(unsafe.Add(a, uint32(gA)))
	kh = gA + 16
	if a7 != kg {
		gA = kh
		ke = kf
		goto hq
	}
	el = kg
	em = kh
	cz = kf
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn2247(m, e, a6, cz)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		o = e
		p = K
		q = a7
		r = el
		s = a6
		t = em
		u = cz
		v = D
		w = k
		x = bK
		y = f
		z = N
		A = E
		B = 23
		goto a
	}
	goto cQ
cS:
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	km = rE
	goto cT
cV:
	ko = base.B2i32(cA&255 != 1)
	if cA&255 != 1 {
		kG = ko
		bL = gB
		kH = cA
		ev = gC
		kI = gD
		bM = gE
		goto dg
	}
	kp = ko
	goto cW
cY:
	rH = *(*int32)(unsafe.Add(a, uint32(k)))
	kt = *(*int32)(unsafe.Add(a, uint32(f)+108))
	rI = *(*int32)(unsafe.Add(a, uint32(f)+112))
	cB = base.B2i32(kt < rI)
	eq = kt
	cC = rH
	goto cZ
c0:
	ku = rJ
	goto c1
c2:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(L == 24) != 0 {
		goto hr
	}
	gF = eq
hs:
	rN = m.G1
	if rN == 0 {
		kz = cB
		cE = gF
		gG = eo
		goto c6
	}
	er = gF
	goto c3
hr:
	kv = 0
	m.StepsLeft = b - 1
	rL = Fn1777(m, f, 176, D, kv, kv)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		o = e
		p = K
		q = cB
		r = en
		s = eq
		t = eo
		u = cC
		v = D
		w = k
		x = ep
		y = f
		z = N
		A = E
		B = 24
		goto a
	}
	gF = rL
	goto hs
c4:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = er + 1
	kw = *(*int32)(unsafe.Add(a, uint32(f)+104))
	cD = kw + er*20
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(cD))) = 176
	kx = kw
	ky = cD
	goto c5
c7:
	rQ = *(*int32)(unsafe.Add(a, uint32(f)))
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(rQ)+83)))
	es = rR
	goto c8
c9:
	if es != 0 {
		kA = es
		kB = cE
		goto dd
	}
	if cE < 0 {
		goto ht
	}
	gH = cE
hu:
	rU = *(*int32)(unsafe.Add(a, uint32(f)+104))
	et = rU + gH*20
	gI = gH
	goto da
ht:
	rT = *(*int32)(unsafe.Add(a, uint32(f)+108))
	gH = rT - 1
	goto hu
db:
	m.StepsLeft = b - 1
	Fn1767(m, f, et, cC, 0)
	a = m.M
	b = m.StepsLeft
	rW = m.G1
	if rW == 1 {
		o = e
		p = K
		q = et
		r = en
		s = gI
		t = gG
		u = cC
		v = D
		w = k
		x = ep
		y = f
		z = N
		A = E
		B = 25
		goto a
	}
	goto dc
de:
	kC = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if kC != 0 {
		goto hv
	}
	eu = e
hw:
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(eu)+27)))
	kD = rY | 2
	*(*uint16)(unsafe.Add(a, uint32(eu)+27)) = uint16(kD)
	kE = kD
	kF = eu
	goto df
hv:
	eu = kC
	goto hw
dh:
	r0 = *(*int32)(unsafe.Add(a, uint32(k)))
	kJ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	r1 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	cF = base.B2i32(kJ < r1)
	ew = kJ
	cG = r0
	goto di
dj:
	kK = r2
	goto dk
dl:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(L == 26) != 0 {
		goto hx
	}
	gJ = ew
hy:
	r6 = m.G1
	if r6 == 0 {
		kP = cF
		cI = gJ
		gK = ev
		goto dp
	}
	ex = gJ
	goto dm
hx:
	kL = 0
	m.StepsLeft = b - 1
	r4 = Fn1777(m, f, 156, D, kL, kL)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		o = e
		p = K
		q = cF
		r = bL
		s = ew
		t = ev
		u = cG
		v = D
		w = k
		x = bM
		y = f
		z = N
		A = E
		B = 26
		goto a
	}
	gJ = r4
	goto hy
dn:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = ex + 1
	kM = *(*int32)(unsafe.Add(a, uint32(f)+104))
	cH = kM + ex*20
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(cH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(cH))) = 156
	kN = kM
	kO = cH
	goto do
dq:
	r9 = *(*int32)(unsafe.Add(a, uint32(f)))
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(r9)+83)))
	ey = sa
	goto dr
ds:
	if ey != 0 {
		eA = ey
		kQ = cI
		goto dw
	}
	if cI < 0 {
		goto hz
	}
	gL = cI
hA:
	sd = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ez = sd + gL*20
	gM = gL
	goto dt
hz:
	sc = *(*int32)(unsafe.Add(a, uint32(f)+108))
	gL = sc - 1
	goto hA
du:
	m.StepsLeft = b - 1
	Fn1767(m, f, ez, cG, 0)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		o = e
		p = K
		q = ez
		r = bL
		s = gM
		t = gK
		u = cG
		v = D
		w = k
		x = bM
		y = f
		z = N
		A = E
		B = 27
		goto a
	}
	goto dv
dx:
	bo = kQ
	bN = gK
	bO = cG
	kS = e
	goto dy
dz:
	kT = sg
	goto dA
dB:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(L == 28) != 0 {
		goto hB
	}
hC:
	sq = m.G1
	if sq == 0 {
		X = e
		P = K
		Y = eA
		Z = bL
		aa = bo
		ab = bN
		ac = bO
		ad = D
		ae = k
		af = bM
		ag = f
		ah = L
		Q = N
		R = E
		goto b
	}
	goto dC
hB:
	kU = 1
	m.StepsLeft = b - 1
	so = Fn1777(m, bo, 101, D, kU, bN)
	a = m.M
	b = m.StepsLeft
	sp = m.G1
	if sp == kU {
		o = e
		p = K
		q = eA
		r = bL
		s = bo
		t = bN
		u = bO
		v = D
		w = k
		x = bM
		y = f
		z = N
		A = E
		B = 28
		goto a
	}
	goto hC
dD:
	kV = 1
	*(*int32)(unsafe.Add(a, uint32(bo)+108)) = bO + kV
	ss = *(*int32)(unsafe.Add(a, uint32(bo)+104))
	bP = ss + bO*20
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = kV
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(bP))) = 101
	kW = bP
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn2038(m, Q, P)
	a = m.M
	b = m.StepsLeft
	su = m.G1
	if su == 1 {
		o = X
		p = P
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = Q
		A = R
		B = 29
		goto a
	}
	goto dG
dH:
	m.G0 = R + 80
	goto dI
}
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aj, pz, pA, pB, pC, pD, U, pE, pF, pG, pH, pI, pJ, pK, pL, pM int32
	var pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, f, h, bz int32
	var ef, ae, X, S, n, e8, eg, eh, je, g1, jf, cd, g2, jg, jh, ji int32
	var aY, g3, jj, p0, p1, p2, p3, p4, p5, p6, o, p7, p8, jk, jl, p9 int32
	var jm, jn, jo, jp, jq, jr, js, qa, qb, qc, b, e9, e, g, T, j int32
	var k, qd, fa, qe, jt, qf, cZ, c0, ei, qg, ju, qh, jv, jw, qi, qj int32
	var g4, qk, jx, ql, jy, jz, jA, c1, jB, jC, jD, ej, c2, ek, ce, qm int32
	var jE, c3, el, qn, qo, qp, qq, jF, qr, jG, g5, jH, jI, g6, jJ, g7 int32
	var g8, g9, fb, fc, d, ag, i, bm, qs, jK, cf, jL, jM, jN, qt, jO int32
	var qu, fd, cg, em, qv, jP, qw, qx, jQ, qy, ha, qz, fe, qA, jR, c4 int32
	var jS, jT, jU, ff, qB, fg, jV, jW, hb, qC, hc, hd, ch, b1, qD, qE int32
	var jX, en, c5, he, hf, jY, fh, jZ, hg, hh, hi, hj, qF, j0, qG, qH int32
	var j1, qI, fi, hk, fj, qJ, qK, j2, j3, hl, hm, ci, eo, fk, j4, j5 int32
	var c6, j6, fl, j7, j8, j9, fm, fn, hn, fo, ka, qL, kb, kc, kd, ke int32
	var kf, kg, ho, kh, ki, kj, hp, kk, kl, hq, cj, b2, bA, b3, b4, b5 int32
	var b6, b7, qM, km, fp, hr, hs, ht, hu, hv, hw, fq, qN, qO, fr, Z int32
	var ep, bB, R, eq, p, q, qP, fs, qQ, qR, qS, qT, ft, ck, fu, qU int32
	var qV, qW, b8, qX, qY, er, qZ, q0, q1, fv, q2, kn, q3, es, c7, c8 int32
	var q4, ko, q5, kp, q6, q7, hx, q8, kq, q9, kr, ks, kt, c9, ku, kv int32
	var kw, et, aZ, a0, a1, r, ra, br, rb, fw, kx, rc, ky, kz, rd, kA int32
	var kB, kC, eu, kD, re, fx, ev, an, V, bs, rf, kE, rg, rh, ri, hy int32
	var rj, fy, rk, kF, da, kG, kH, kI, hz, rl, fz, rm, hA, rn, b9, fA int32
	var ew, cl, ro, kJ, rp, fB, rq, rr, rs, rt, ru, cm, rv, rw, rx, ry int32
	var rz, rA, rB, bC, fC, fD, fE, fF, hB, kK, rC, rD, rE, rF, rG, rH int32
	var rI, kL, rJ, rK, kM, rL, fG, kN, kO, rM, kP, rN, rO, hC, rP, fH int32
	var rQ, rR, cn, hD, hE, rS, rT, rU, rV, kQ, rW, rX, rY, rZ, r0, r1 int32
	var r2, co, r3, r4, r5, kR, r6, hF, r7, fI, r8, kS, db, kT, kU, kV int32
	var kW, r9, kX, sa, dc, ex, sb, kY, sc, hG, sd, se, sf, sg, sh, cp int32
	var si, sj, sk, sl, sm, sn, so, bD, fJ, fK, fL, fM, hH, kZ, sp, sq int32
	var sr, ss, st, su, sv, k0, sw, sx, k1, sy, fN, k2, k3, sz, k4, sA int32
	var sB, hI, sC, fO, sD, sE, cq, hJ, hK, sF, sG, sH, sI, k5, sJ, sK int32
	var sL, sM, sN, sO, sP, cr, sQ, sR, sS, k6, sT, hL, sU, hM, sV, k7 int32
	var dd, k8, k9, hN, cs, bn, bo, sW, sX, ey, la, sY, lb, sZ, s0, s1 int32
	var lc, s2, ld, le, s3, lf, lg, s4, ez, at, de, s5, lh, s6, s7, s8 int32
	var hO, s9, li, ta, lj, lk, df, ll, lm, ln, lo, lp, fP, lq, tb, lr int32
	var tc, eA, dg, td, ls, te, tf, tg, hP, th, lt, ti, lu, lv, dh, lw int32
	var lx, ly, lz, hQ, lA, tj, hR, lB, tk, fQ, tl, di, tm, tn, lC, lD int32
	var lE, lF, bE, bF, ct, bG, to, eB, tp, lG, tq, lH, dj, bt, bH, fR int32
	var hS, hT, bI, tr, ts, fS, lI, tt, tu, tv, tw, tx, lJ, lK, lL, lM int32
	var lN, ty, lO, lP, lQ, tz, eC, fT, bp, a2, dk, tA, lR, tB, tC, tD int32
	var hU, tE, lS, tF, lT, lU, dl, lV, lW, lX, lY, lZ, l8, l9, tG, ma int32
	var mb, tH, eD, bJ, dm, bK, tI, mc, tJ, tK, tL, hV, tM, md, tN, me int32
	var mf, dn, mg, mh, mi, mj, do, dp, tO, tP, eE, mk, tQ, ml, tR, tS int32
	var tT, tU, tV, dq, tW, tX, tY, tZ, t0, t1, cu, fU, fV, fW, fX, hW int32
	var t2, t3, t4, t5, t6, t7, t8, mm, t9, ua, mn, ub, eF, mo, mp, uc int32
	var mq, ud, ue, hX, uf, hY, ug, uh, cv, hZ, ui, uj, uk, ul, um, un int32
	var dr, uo, up, uq, h0, ur, h1, us, h2, ut, mr, uu, uv, uw, ux, uy int32
	var cw, uz, uA, uB, uC, uD, uE, uF, cx, fY, fZ, f0, f1, f2, h3, uG int32
	var uH, uI, uJ, uK, uL, uM, ms, uN, uO, mt, uP, eG, mu, mv, uQ, mw int32
	var uR, uS, h4, uT, h5, uU, uV, cy, uW, uX, uY, uZ, u0, u1, u2, u3 int32
	var cz, u4, u5, u6, h6, u7, h7, u8, aa, mx, ds, au, bu, f3, f4, bv int32
	var ah, bw, u9, va, f5, my, vb, vc, vd, ve, mz, vf, mA, mB, vg, mC int32
	var vh, f6, ao, vi, vj, vk, mD, vl, mE, vm, eH, dt, vn, mF, vo, h8 int32
	var vp, vq, vr, vs, vt, cA, vu, vv, vw, vx, vy, vz, vA, bL, f7, f8 int32
	var f9, ga, h9, mG, vB, vC, vD, vE, vF, vG, vH, mH, vI, vJ, mI, vK int32
	var gb, mJ, mK, vL, mL, vM, vN, ia, vO, gc, vP, vQ, cB, ib, ic, vR int32
	var vS, vT, vU, mM, vV, vW, vX, vY, vZ, v0, v1, cC, v2, v3, v4, mN int32
	var v5, id, v6, mO, v7, mP, mQ, du, mR, mS, mT, mU, cD, mV, v8, mW int32
	var eI, dv, v9, mX, wa, ie, wb, wc, wd, we, wf, cE, wg, wh, wi, wj int32
	var wk, wl, wm, cF, gd, ge, gf, gg, gh, ig, wn, wo, wp, wq, wr, ws int32
	var wt, mY, wu, wv, mZ, ww, eJ, m0, m1, wx, m2, wy, wz, ih, wA, ii int32
	var wB, wC, cG, wD, wE, wF, wG, wH, wI, wJ, wK, cH, wL, wM, wN, ij int32
	var wO, ik, wP, dw, wQ, wR, wS, wT, wU, cI, wV, wW, wX, wY, wZ, w0 int32
	var w1, cJ, il, gi, eK, m3, m4, im, w2, w3, w4, w5, w6, w7, w8, in int32
	var w9, xa, m5, xb, io, gj, xc, xd, gk, xe, m6, xf, xg, ip, xh, xi int32
	var m7, xj, gl, iq, ir, xk, xl, m8, xm, xn, xo, m9, na, nb, nc, nd int32
	var xp, xq, xr, xs, xt, xu, cK, xv, xw, xx, xy, eL, xz, eM, xA, ne int32
	var is, dx, dy, dz, dA, it, dB, dC, dD, dE, dF, dG, dH, xB, nf, xC int32
	var eN, dI, xD, ng, xE, nh, xF, xG, iu, xH, ni, xI, nj, xJ, eO, nk int32
	var gm, nl, dJ, cL, dK, cM, dL, dM, ca, dN, dO, dP, dQ, xK, xL, cN int32
	var nm, xM, xN, xO, xP, xQ, gn, xR, nn, xS, xT, xU, xV, xW, dR, xX int32
	var xY, xZ, x0, x1, x2, cO, gp, gq, gr, gs, iv, x3, x4, x5, x6, x7 int32
	var x8, x9, no, ya, yb, np, yc, eP, nq, nr, yd, ns, ye, yf, iw, yg int32
	var ix, yh, yi, cP, iy, yj, yk, yl, ym, yn, yo, dS, yp, yq, yr, iz int32
	var ys, iA, yt, gt, nt, bM, bx, bN, eQ, gu, bO, a3, bP, bQ, bR, bS int32
	var yu, yv, by, nu, yw, yx, yy, yz, gv, yA, yB, nv, yC, eR, cQ, dT int32
	var yD, nw, yE, nx, yF, yG, iB, yH, ny, yI, nz, yJ, eS, nA, nB, eT int32
	var yK, nC, yL, eU, dU, yM, nD, yN, yO, yP, iC, yQ, nE, yR, nF, yS int32
	var dV, nG, s, av, nH, l, nI, iD, nJ, aw, nK, gw, nL, bq, bT, ax int32
	var ay, eV, ab, nM, ak, nN, az, aA, yT, nO, gx, iE, nP, nQ, eW, nR int32
	var iF, nS, nT, nU, yU, nV, yV, nW, iG, nX, dW, nY, nZ, n0, n1, n2 int32
	var n3, n4, n5, yW, iH, n6, iI, gy, iJ, iK, iL, cR, ac, Y, ap, gz int32
	var iM, cS, iN, ad, ai, yX, n7, yY, eX, dX, gA, yZ, n8, y0, gB, y1 int32
	var y2, y3, y4, y5, cT, y6, y7, y8, y9, za, zb, zc, bU, gC, gD, gE int32
	var gF, iO, n9, zd, ze, zf, zg, zh, zi, zj, oa, zk, zl, ob, zm, gG int32
	var oc, od, zn, oe, zo, zp, iP, zq, gH, zr, zs, cU, iQ, iR, zt, zu int32
	var zv, zw, of, zx, zy, zz, zA, zB, zC, zD, cV, zE, zF, zG, og, zH int32
	var iS, zI, gI, zJ, oh, dY, oi, oj, iT, iU, iV, al, zK, ok, zL, bV int32
	var gJ, eY, zM, ol, zN, zO, zP, iW, zQ, gK, zR, om, dZ, on, oo, op int32
	var iX, zS, gL, zT, oq, zU, d0, d1, eZ, zV, or, zW, zX, zY, iY, zZ int32
	var iZ, z0, os, d2, ot, ou, ov, ow, ox, i0, z1, gM, z2, oy, oz, z3 int32
	var oA, oB, i1, gN, gO, gP, z4, gQ, z5, oC, oD, gR, gS, e0, d3, oE int32
	var oF, oG, z6, z7, oH, z8, d4, d5, e1, z9, oI, Aa, Ab, Ac, i2, Ad int32
	var oJ, Ae, oK, Af, d6, oL, oM, oN, i3, i4, Ag, oO, oP, oQ, i5, oR int32
	var oS, oT, oU, oV, d7, bW, bX, bY, bZ, Ah, oW, Ai, e2, d8, Aj, oX int32
	var Ak, Al, Am, i6, An, oY, Ao, oZ, Ap, d9, o0, o1, o2, o3, o4, Aq int32
	var o5, Ar, e3, ea, As, o6, At, Au, Av, i7, Aw, o7, Ax, o8, Ay, eb int32
	var o9, pa, cb, pb, Az, AA, pc, AB, ec, pd, pe, AC, i8, AD, AE, AF int32
	var AG, AH, cW, AI, AJ, AK, AL, AM, AN, AO, b0, gT, gU, gV, gW, i9 int32
	var pf, AP, AQ, AR, AS, AT, AU, AV, pg, AW, AX, ph, AY, gX, pi, pj int32
	var AZ, pk, A0, A1, ja, A2, gY, A3, A4, cX, jb, pl, A5, A6, A7, A8 int32
	var pm, A9, Ba, Bb, Bc, Bd, Be, Bf, cY, Bg, Bh, Bi, Bj, Bk, Bl, Bm int32
	var ed, pn, jc, Bn, po, Bo, Bp, Bq, jd, pp, ee, e4, Br, e5, e6, Bs int32
	var pq, Bt, pr, ps, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aq, aP, aQ, aR, aS, aT, aU, aV, ar, Bu, pt, aW, aX, a4 int32
	var af, a5, a6, a7, as, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, am, Bv, Bw, pu, pv, Bx, gZ, g0, pw, px, By, Bz, BA int32
	var BB, BC, BD, e7, py, cc, BE, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, BF, BG int32
	var BH, BI, BJ, BK, W, BL, BM, BN int32
	_, _ = xl, Bz
	aj = 0
	pz = m.G1
	if pz == 2 {
		goto F
	}
	f = l0
	h = l1
	bz = l2
	ef = l3
	ae = l4
	X = l5
	S = l6
	n = l7
	e8 = aj
	eg = aj
	eh = aj
	je = aj
	g1 = aj
	jf = aj
	cd = aj
	g2 = aj
	jg = aj
	jh = aj
	ji = aj
	aY = aj
	g3 = aj
	jj = aj
G:
	p0 = m.G1
	if p0 == 2 {
		goto H
	}
	o = aj
I:
	p7 = m.G1
	if p7 == 0 {
		goto J
	}
	b = ef
	e9 = je
	e = jf
	g = jg
	T = jh
	j = ji
	k = jj
K:
	qd = m.G1
	if qd == 0 {
		goto L
	}
	cZ = e8
	c0 = eg
	ei = e9
M:
	qg = m.G1
	if ei != 0 {
		goto N
	}
	ju = 1
O:
	if ju != 0 {
		goto P
	}
	jx = ei
Q:
	ql = m.G1
	if ql == 0 {
		goto R
	}
	jB = c0
	jC = jx
	jD = cd
S:
	ej = cZ
	c2 = jB
	ek = jC
	ce = jD
f:
	qm = m.G1
	if qm == 0 {
		goto T
	}
	fb = ej
	fc = c2
	d = ek
	ag = g1
	i = g2
	bm = g3
U:
	qs = m.G1
	if qs == 0 {
		goto V
	}
	jK = fb
W:
	cf = jK
	jL = fc
	jM = eh
	jN = ce
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qt = m.G1
	if qt == 0 {
		goto Y
	}
	fd = jL
	cg = jM
	em = jN
Z:
	qv = m.G1
	if em != 0 {
		goto aa
	}
	jP = 1
ab:
	if jP != 0 {
		goto ac
	}
	fe = fd
ad:
	qA = m.G1
	if qA == 0 {
		goto ae
	}
	jS = fe
	jT = em
af:
	jU = jS
	ff = jT
ag:
	qB = m.G1
	if qB == 0 {
		goto ah
	}
	jW = cf
	hb = jU
ai:
	qC = m.G1
	if qC == 0 {
		goto aj
	}
	hc = jW
	hd = hb
	ch = cg
	b1 = ff
ak:
	qD = m.G1
	if qD == 0 {
		goto al
	}
	fp = bz
	hr = hc
	hs = hd
	ht = ch
	hu = ag
	hv = b1
	hw = aY
	fq = bm
am:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(o == 2) != 0 {
		goto an
	}
ao:
	fr = fp
	Z = hr
	ep = hs
	bB = ht
	R = hu
	eq = hv
	p = hw
	q = fq
h:
	qP = m.G1
	if qP != 0 {
		goto ap
	}
	fs = base.B2i32(T == 0)
aq:
	qQ = m.G1
	if qQ == 0 {
		goto ar
	}
	ft = fs
	ck = ep
	fu = eq
as:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(o == 3) != 0 {
		goto at
	}
	b8 = fu
au:
	qX = m.G1
	if qX == 0 {
		goto av
	}
	er = ft
aw:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(o == 4) != 0 {
		goto ax
	}
ay:
	q1 = m.G1
	if q1 == 0 {
		goto az
	}
	es = er
	c7 = ck
	c8 = bB
aA:
	q4 = m.G1
	if es != 0 {
		goto aB
	}
	ko = 1
aC:
	if ko != 0 {
		goto aD
	}
	kq = es
aE:
	q9 = m.G1
	if q9 == 0 {
		goto aF
	}
	ku = kq
	kv = ae
	kw = c8
aG:
	et = ku
	aZ = kv
	a0 = c7
	a1 = kw
	r = b8
g:
	ra = m.G1
	if ra != 0 {
		goto aH
	}
	br = j - 1
aI:
	rb = m.G1
	if rb == 0 {
		goto aJ
	}
	fx = br
	ev = aZ
	an = X
	V = a0
	bs = a1
aK:
	rf = m.G1
	if ev != 0 {
		goto aL
	}
	kE = 1
aM:
	if kE != 0 {
		goto aN
	}
	fy = fx
aO:
	rk = m.G1
	if rk == 0 {
		goto aP
	}
	kG = fy
	kH = ev
aQ:
	kI = kG
	hz = kH
aR:
	rl = m.G1
	if rl != 0 {
		goto aS
	}
	fz = base.B2i32(j != 3)
aT:
	rm = m.G1
	if rm == 0 {
		goto aU
	}
	b9 = fz
	fA = hz
	ew = S
	cl = T
aV:
	ro = m.G1
	if ew != 0 {
		goto aW
	}
	kJ = 1
aX:
	if kJ != 0 {
		goto aY
	}
	fI = fA
aZ:
	r8 = m.G1
	if r8 == 0 {
		goto a0
	}
	kT = fI
	kU = ew
a1:
	kV = kT
	kW = kU
a2:
	r9 = m.G1
	if r9 == 0 {
		goto a3
	}
	dc = kV
	ex = kW
a4:
	sb = m.G1
	if ex != 0 {
		goto a5
	}
	kY = 1
a6:
	if kY != 0 {
		goto a7
	}
	hM = b9
a8:
	sV = m.G1
	if sV == 0 {
		goto a9
	}
	k8 = dc
	k9 = ex
ba:
	hN = hM
	cs = k8
	bn = k9
	bo = cl
q:
	sW = m.G1
	sX = m.G1
	if sX != 0 {
		goto bb
	}
	ey = base.B2i32(e == 0)
bc:
	if ey != 0 {
		goto bd
	}
	la = 1
be:
	if la != 0 {
		goto bf
	}
bg:
	s1 = m.G1
	if s1 == 0 {
		goto bh
	}
	ez = ey
	at = Z
	de = bs
bi:
	s5 = m.G1
	if ez != 0 {
		goto bj
	}
	lh = 1
bk:
	if lh != 0 {
		goto bl
	}
	li = ez
bm:
	ta = m.G1
	if ta == 0 {
		goto bn
	}
	lm = li
	ln = cs
	lo = de
bo:
	lp = lm
	fP = ln
	lq = lo
bp:
	tb = m.G1
	if tb == 0 {
		goto bq
	}
	eA = lp
	dg = lq
br:
	td = m.G1
	if eA != 0 {
		goto bs
	}
	ls = 1
bt:
	if ls != 0 {
		goto bu
	}
	lt = eA
bv:
	ti = m.G1
	if ti == 0 {
		goto bw
	}
	lw = lt
	lx = fP
	ly = dg
bx:
	lz = lw
	hQ = lx
	lA = ly
by:
	tj = m.G1
	if tj == 0 {
		goto bz
	}
	lD = lz
	lE = hQ
	lF = lA
bA:
	bE = lD
	bF = lE
	ct = at
	bG = lF
i:
	to = m.G1
	if to == 0 {
		goto bB
	}
	lH = bE
	dj = bF
	bt = an
	bH = bn
	fR = ct
	hS = V
	hT = bG
	bI = bo
bC:
	tr = m.G1
	ts = m.G1
	if ts != 0 {
		goto bD
	}
	fS = base.B2i32(e == 0)
bE:
	if fS != 0 {
		goto bF
	}
	lI = 1
bG:
	if lI != 0 {
		goto bH
	}
bI:
	tw = m.G1
	if tw == 0 {
		goto bJ
	}
	eC = f
	fT = fS
	bp = fR
	a2 = hS
	dk = hT
bK:
	tA = m.G1
	if eC != 0 {
		goto bL
	}
	lR = 1
bM:
	if lR != 0 {
		goto bN
	}
	lS = eC
bO:
	tF = m.G1
	if tF == 0 {
		goto bP
	}
	lW = lS
	lX = fT
	lY = dk
bQ:
	lZ = lW
	l8 = lX
	l9 = lY
bR:
	tG = m.G1
	if tG == 0 {
		goto bS
	}
	eD = lZ
	bJ = l8
	dm = l9
	bK = R
bT:
	tI = m.G1
	if eD != 0 {
		goto bU
	}
	mc = 1
bV:
	if mc != 0 {
		goto bW
	}
	md = eD
bX:
	tN = m.G1
	if tN == 0 {
		goto bY
	}
	mg = md
	mh = dj
	mi = dm
bZ:
	mj = mg
	do = mh
	dp = mi
b0:
	tO = m.G1
	tP = m.G1
	if tP != 0 {
		goto b1
	}
	eE = base.B2i32(0 <= bp)
b2:
	if eE != 0 {
		goto b3
	}
	mk = 1
b4:
	if mk != 0 {
		goto b5
	}
	h2 = eE
b6:
	ut = m.G1
	if base.B2i32(ut == 0)|base.B2i32(o == 16) != 0 {
		goto b7
	}
	h7 = h2
b8:
	u8 = m.G1
	if u8 == 0 {
		aW = h7
		aX = h
		a4 = bJ
		af = b
		a5 = do
		a6 = bt
		a7 = bH
		as = n
		a8 = bp
		a9 = a2
		ba = dp
		bb = d
		bc = bK
		bd = o
		be = e
		bf = r
		bg = i
		bh = g
		bi = bI
		bj = j
		bk = p
		bl = q
		am = k
		goto c
	}
	aa = h7
	mx = bJ
	ds = do
	au = bt
	bu = bH
	f3 = bp
	f4 = a2
	bv = dp
	ah = bK
	bw = bI
b9:
	u9 = m.G1
	va = m.G1
	if va != 0 {
		goto ca
	}
	f5 = base.B2i32(e == 0)
cb:
	if f5 != 0 {
		goto cc
	}
	my = 1
cd:
	if my != 0 {
		goto ce
	}
cf:
	ve = m.G1
	if ve == 0 {
		goto cg
	}
	f6 = f5
	ao = f3
ch:
	vi = m.G1
	if base.B2i32(vi == 0)|base.B2i32(o == 18) != 0 {
		goto ci
	}
	mD = f6
cj:
	vl = m.G1
	if vl == 0 {
		goto ck
	}
	eH = mD
	dt = f4
cl:
	vn = m.G1
	if eH != 0 {
		goto cm
	}
	mF = 1
cn:
	if mF != 0 {
		goto co
	}
	mO = eH
cp:
	v7 = m.G1
	if v7 == 0 {
		goto cq
	}
	mR = mO
	mS = ds
	mT = dt
cr:
	mU = mR
	cD = mS
	mV = mT
cs:
	v8 = m.G1
	if v8 == 0 {
		goto ct
	}
	eI = mU
	dv = mV
cu:
	v9 = m.G1
	if eI != 0 {
		goto cv
	}
	mX = 1
cw:
	if mX != 0 {
		goto cx
	}
	eL = eI
cy:
	xz = m.G1
	if xz == 0 {
		goto cz
	}
	is = aa
	dx = eL
	dy = cD
	dz = au
	dA = bu
	it = ao
	dB = dv
	dC = bv
	dD = ah
	dE = r
	dF = bw
	dG = p
	dH = q
r:
	xB = m.G1
	if xB == 0 {
		goto cA
	}
	eN = is
	dI = it
cB:
	xD = m.G1
	if eN != 0 {
		goto cC
	}
	ng = 1
cD:
	if ng != 0 {
		goto cE
	}
	ni = eN
cF:
	xI = m.G1
	if xI == 0 {
		goto cG
	}
	gm = ni
	nl = dx
	dJ = dy
	cL = dz
	dK = dA
	cM = dI
	dL = dB
	dM = dC
	ca = dD
	dN = dE
	dO = dF
	dP = dG
	dQ = dH
cH:
	xK = m.G1
	xL = m.G1
	if xL != 0 {
		goto cI
	}
	cN = base.B2i32(e == 0)
cJ:
	if cN != 0 {
		goto cK
	}
	nm = 1
cL:
	if nm != 0 {
		goto cM
	}
cN:
	xP = m.G1
	if xP == 0 {
		goto cO
	}
	gn = gm
cP:
	xR = m.G1
	if base.B2i32(xR == 0)|base.B2i32(o == 24) != 0 {
		goto cQ
	}
	iA = gn
cR:
	yt = m.G1
	if yt == 0 {
		aW = iA
		aX = h
		a4 = cN
		af = b
		a5 = dJ
		a6 = cL
		a7 = dK
		as = n
		a8 = cM
		a9 = dL
		ba = dM
		bb = d
		bc = ca
		bd = o
		be = e
		bf = dN
		bg = i
		bh = g
		bi = dO
		bj = j
		bk = dP
		bl = dQ
		am = k
		goto c
	}
	gt = iA
	nt = cN
	bM = dJ
	bx = cL
	bN = dK
	eQ = cM
	gu = dL
	bO = dM
	a3 = ca
	bP = dN
	bQ = dO
	bR = dP
	bS = dQ
cS:
	yu = m.G1
	yv = m.G1
	if yv != 0 {
		goto cT
	}
	by = base.B2i32(e == 0)
cU:
	if by != 0 {
		goto cV
	}
	nu = 1
cW:
	if nu != 0 {
		goto cX
	}
cY:
	yz = m.G1
	if yz != 0 {
		goto cZ
	}
	gv = base.B2i32(j != 11)
c0:
	yA = m.G1
	if yA == 0 {
		goto c1
	}
	eR = gv
	cQ = eQ
	dT = gu
c2:
	yD = m.G1
	if eR != 0 {
		goto c3
	}
	nw = 1
c4:
	if nw != 0 {
		goto c5
	}
	ny = eR
c6:
	yI = m.G1
	if yI == 0 {
		goto c7
	}
	nA = ny
	nB = cQ
	eT = dT
c8:
	yK = m.G1
	if yK == 0 {
		goto c9
	}
	eU = nA
	dU = nB
da:
	yM = m.G1
	if eU != 0 {
		goto db
	}
	nD = 1
dc:
	if nD != 0 {
		goto dd
	}
	nE = eU
de:
	yR = m.G1
	if yR == 0 {
		goto df
	}
	s = nE
	av = h
	nH = by
	l = b
	nI = bM
	iD = bx
	nJ = bN
	aw = n
	nK = dU
	gw = eT
	nL = bO
	bq = d
	bT = a3
	ax = o
	ay = e
	eV = bP
	ab = g
	nM = bQ
	ak = j
	nN = bR
	az = bS
	aA = k
dg:
	yT = m.G1
	if yT == 0 {
		goto dh
	}
	cR = nH
	ac = nI
	Y = iD
	ap = nJ
	gz = nK
	iM = gw
	cS = nL
	iN = i
	ad = nM
	ai = nN
di:
	yX = m.G1
	if yX == 0 {
		goto dj
	}
	eX = gz
	dX = iM
	gA = iN
dk:
	yZ = m.G1
	if eX != 0 {
		goto dl
	}
	n8 = 1
dm:
	if n8 != 0 {
		goto dn
	}
	gI = gA
do:
	zJ = m.G1
	if zJ == 0 {
		goto dp
	}
	oi = eX
	oj = eV
dq:
	iT = oi
	iU = dX
	iV = oj
	al = gI
s:
	zK = m.G1
	if zK == 0 {
		goto dr
	}
	bV = iT
	gJ = iU
	eY = iV
ds:
	zM = m.G1
	if eY != 0 {
		goto dt
	}
	ol = 1
du:
	if ol != 0 {
		goto dv
	}
	gK = gJ
dw:
	zR = m.G1
	if zR == 0 {
		goto dx
	}
	on = gK
	oo = eY
dy:
	op = on
	iX = oo
dz:
	zS = m.G1
	if zS != 0 {
		goto dA
	}
	gL = base.B2i32(ak != 4)
dB:
	zT = m.G1
	if zT == 0 {
		goto dC
	}
	d0 = gL
	d1 = bT
	eZ = iX
dD:
	zV = m.G1
	if eZ != 0 {
		goto dE
	}
	or = 1
dF:
	if or != 0 {
		goto dG
	}
	iZ = bV
dH:
	z0 = m.G1
	if z0 == 0 {
		goto dI
	}
	ou = d0
	ov = eZ
dJ:
	ow = iZ
	ox = ou
	i0 = ov
dK:
	z1 = m.G1
	if z1 == 0 {
		goto dL
	}
	oA = ow
	oB = ox
dM:
	i1 = oA
	gN = oB
	gO = d1
	gP = i0
t:
	z4 = m.G1
	if z4 != 0 {
		goto dN
	}
	gQ = base.B2i32(cR <= 0)
dO:
	z5 = m.G1
	if z5 == 0 {
		goto dP
	}
	oC = gQ
	oD = gN
	gR = bq
dQ:
	gS = cR
	e0 = oC
	d3 = oD
	oE = cS
	oF = gO
	oG = gP
dR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z6 = m.G1
	if z6 == 0 {
		goto dS
	}
	d4 = oE
	d5 = oF
	e1 = oG
dT:
	z9 = m.G1
	if e1 != 0 {
		goto dU
	}
	oI = 1
dV:
	if oI != 0 {
		goto dW
	}
	oJ = e1
dX:
	Ae = m.G1
	if Ae == 0 {
		goto dY
	}
	oM = d4
	oN = oJ
dZ:
	i3 = oM
	i4 = oN
d0:
	Ag = m.G1
	if Ag == 0 {
		goto d1
	}
	oR = gS
	oS = e0
	oT = d3
d2:
	oU = oR
	oV = oS
	d7 = oT
	bW = i3
	bX = gR
	bY = d5
	bZ = i4
d3:
	Ah = m.G1
	if Ah == 0 {
		goto d4
	}
	e2 = oU
	d8 = oV
d5:
	Aj = m.G1
	if e2 != 0 {
		goto d6
	}
	oX = 1
d7:
	if oX != 0 {
		goto d8
	}
	oY = e2
d9:
	Ao = m.G1
	if Ao == 0 {
		goto ea
	}
	o1 = oY
	o2 = d8
eb:
	o3 = o1
	o4 = o2
ec:
	Aq = m.G1
	if Aq == 0 {
		goto ed
	}
	e3 = o3
	ea = o4
ee:
	As = m.G1
	if e3 != 0 {
		goto ef
	}
	o6 = 1
eg:
	if o6 != 0 {
		goto eh
	}
	o7 = e3
ei:
	Ax = m.G1
	if Ax == 0 {
		goto ej
	}
	o9 = o7
	pa = ea
ek:
	cb = o9
	pb = pa
el:
	Az = m.G1
	AA = m.G1
	if AA != 0 {
		goto em
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l)+108))
	AB = *(*int32)(unsafe.Add(a, uint32(l)+112))
	ec = pc
	pd = base.B2i32(pc < AB)
en:
	if pd != 0 {
		goto eo
	}
	pe = 1
ep:
	if pe != 0 {
		goto eq
	}
er:
	Bl = m.G1
	if Bl == 0 {
		goto es
	}
	pn = ec
et:
	jc = pn
eu:
	Bn = m.G1
	if Bn == 0 {
		goto ev
	}
	pr = jc
	ps = d7
ew:
	aB = s
	aC = av
	aD = cb
	aE = l
	aF = ac
	aG = Y
	aH = ap
	aI = aw
	aJ = pr
	aK = ps
	aL = bW
	aM = bX
	aN = bY
	aO = ax
	aq = ay
	aP = bZ
	aQ = al
	aR = ab
	aS = ad
	aT = ak
	aU = ai
	aV = az
	ar = aA
b:
	Bu = m.G1
	if aq != 0 {
		goto ex
	}
	pt = 1
ey:
	if pt == 0 {
		cc = ar
		goto d
	}
	aW = aB
	aX = aC
	a4 = aD
	af = aE
	a5 = aF
	a6 = aG
	a7 = aH
	as = aI
	a8 = aJ
	a9 = aK
	ba = aL
	bb = aM
	bc = aN
	bd = aO
	be = aq
	bf = aP
	bg = aQ
	bh = aR
	bi = aS
	bj = aT
	bk = aU
	bl = aV
	am = ar
c:
	Bv = m.G1
	Bw = m.G1
	if Bw != 0 {
		goto ez
	}
	pu = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if pu == 0 {
		cc = am
		goto d
	}
	pv = *(*int32)(unsafe.Add(a, uint32(af)+108))
	Bx = *(*int32)(unsafe.Add(a, uint32(af)+112))
	gZ = pu
	g0 = pv
	pw = base.B2i32(pv < Bx)
eA:
	if pw != 0 {
		goto eB
	}
	px = 1
eC:
	if px != 0 {
		goto eD
	}
eE:
	BC = m.G1
	if BC == 0 {
		goto eF
	}
eG:
	cc = am
d:
	BE = m.G1
	if BE == 0 {
		goto eH
	}
eI:
	m.StepsLeft = c
	return
F:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 88
	pD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(U)))
	pF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	pH = *(*int32)(unsafe.Add(a, uint32(U)+16))
	pI = *(*int32)(unsafe.Add(a, uint32(U)+20))
	pJ = *(*int32)(unsafe.Add(a, uint32(U)+24))
	pK = *(*int32)(unsafe.Add(a, uint32(U)+28))
	pL = *(*int32)(unsafe.Add(a, uint32(U)+32))
	pM = *(*int32)(unsafe.Add(a, uint32(U)+36))
	pN = *(*int32)(unsafe.Add(a, uint32(U)+40))
	pO = *(*int32)(unsafe.Add(a, uint32(U)+44))
	pP = *(*int32)(unsafe.Add(a, uint32(U)+48))
	pQ = *(*int32)(unsafe.Add(a, uint32(U)+52))
	pR = *(*int32)(unsafe.Add(a, uint32(U)+56))
	pS = *(*int32)(unsafe.Add(a, uint32(U)+60))
	pT = *(*int32)(unsafe.Add(a, uint32(U)+64))
	pU = *(*int32)(unsafe.Add(a, uint32(U)+68))
	pV = *(*int32)(unsafe.Add(a, uint32(U)+72))
	pW = *(*int32)(unsafe.Add(a, uint32(U)+76))
	pX = *(*int32)(unsafe.Add(a, uint32(U)+80))
	pY = *(*int32)(unsafe.Add(a, uint32(U)+84))
	pZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	f = pE
	h = pZ
	bz = pF
	ef = pG
	ae = pH
	X = pI
	S = pJ
	n = pK
	e8 = pL
	eg = pM
	eh = pN
	je = pO
	g1 = pP
	jf = pQ
	cd = pR
	g2 = pS
	jg = pT
	jh = pU
	ji = pV
	aY = pW
	g3 = pX
	jj = pY
	goto G
a:
	BF = m.G2
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = Q
	BH = m.G2
	BI = m.G2
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(BH))) = BJ + 4
	BK = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(W)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(W)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(W)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(W)+84)) = P
	BL = m.G2
	BM = m.G2
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	*(*int32)(unsafe.Add(a, uint32(BL))) = BN + 88
	m.StepsLeft = c
	return
H:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 4
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	o = p6
	goto I
J:
	p8 = m.G0
	jk = p8 - 16
	m.G0 = jk
	jl = 0
	if ae != 0 {
		goto eJ
	}
	jm = jl
eK:
	jn = 0
	jo = base.B2i32(ef == jn)
	if jo == jn {
		goto eL
	}
	jr = jo
	js = jl
eM:
	qa = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	qc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = qc
	e9 = jr
	e = js
	g = qa
	T = jm
	j = qb
	k = jk
	goto K
eJ:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	jm = p9
	goto eK
eL:
	jp = *(*int32)(unsafe.Add(a, uint32(ef)))
	if jp != 0 {
		goto eN
	}
	jq = 0
eO:
	jr = jp
	js = jq
	goto eM
eN:
	jq = ef
	goto eO
L:
	if e != 0 {
		ej = e8
		c2 = eg
		ek = e9
		ce = cd
		goto f
	}
	if T != 0 {
		ej = e8
		c2 = eg
		ek = e9
		ce = cd
		goto f
	}
	fa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	qe = base.B2i32(fa <= 0)
	if fa <= 0 {
		ej = fa
		c2 = eg
		ek = qe
		ce = cd
		goto f
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cZ = fa
	c0 = jt
	ei = base.B2i32(jt < qf)
	goto M
N:
	ju = qg
	goto O
P:
	qh = m.G1
	jv = 0
	if base.B2i32(qh == jv)|base.B2i32(o == jv) != 0 {
		goto eP
	}
	g4 = ei
eQ:
	qk = m.G1
	if qk == 0 {
		ej = cZ
		c2 = c0
		ek = g4
		ce = cd
		goto f
	}
	jx = g4
	goto Q
eP:
	jw = 1
	m.StepsLeft = c - 1
	qi = Fn1777(m, b, 60, cZ, S, jw)
	a = m.M
	c = m.StepsLeft
	qj = m.G1
	if qj == jw {
		t = f
		u = h
		v = bz
		w = b
		x = ae
		y = X
		z = S
		A = n
		B = cZ
		C = c0
		D = eh
		E = ei
		F = g1
		G = e
		H = cd
		I = g2
		J = g
		K = T
		L = j
		N = aY
		O = g3
		P = k
		Q = 0
		goto a
	}
	g4 = qi
	goto eQ
R:
	jy = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0 + jy
	jz = c0 * 20
	jA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c1 = jz + jA
	*(*int32)(unsafe.Add(a, uint32(c1)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = jy
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c1))) = 60
	jB = c1
	jC = jz
	jD = jA
	goto S
T:
	jE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(jE)))
	el = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if el == 0 {
		goto eR
	}
	jI = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	jJ = base.B2i32(el+c3 <= g6)
	if el+c3 <= g6 {
		g7 = jJ
		g8 = el
		g9 = jI
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = g6 + c3
	g7 = jJ
	g8 = el
	g9 = jI
u:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = c3
	fb = base.B2i32(bz < 0)
	fc = g7
	d = g8
	ag = c3
	i = g9
	bm = jE
	goto U
eR:
	if e == 0 {
		goto eS
	}
	qo = *(*int32)(unsafe.Add(a, uint32(e)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	jF = qp + (qq^-1)&1
	qr = *(*int32)(unsafe.Add(a, uint32(f)+48))
	jG = jF
	g5 = jF + qr
eT:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = c3 + g5
	jH = g5 + 1
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = jH
	g7 = c2
	g8 = jH
	g9 = jG
	goto u
eS:
	qn = *(*int32)(unsafe.Add(a, uint32(f)+48))
	jG = 0
	g5 = qn
	goto eT
V:
	if fb != 0 {
		hc = fb
		hd = fc
		ch = eh
		b1 = ce
		goto ak
	}
	if !(ag <= 0) {
		jK = 0
		goto W
	}
	fr = bz
	Z = d
	ep = fc
	bB = eh
	R = ag
	eq = ce
	p = aY
	q = bm
	goto h
Y:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fd = jO
	cg = cf + d
	em = base.B2i32(jO < qu)
	goto Z
aa:
	jP = qv
	goto ab
ac:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(o == 1) != 0 {
		goto eU
	}
	ha = fd
eV:
	qz = m.G1
	if qz == 0 {
		jU = ha
		ff = em
		goto ag
	}
	fe = ha
	goto ad
eU:
	m.StepsLeft = c - 1
	qx = Fn1777(m, b, 95, bz, cf, cg)
	a = m.M
	c = m.StepsLeft
	jQ = 1
	qy = m.G1
	if qy == jQ {
		t = f
		u = h
		v = bz
		w = b
		x = ae
		y = X
		z = S
		A = n
		B = cf
		C = fd
		D = cg
		E = d
		F = ag
		G = e
		H = em
		I = i
		J = g
		K = T
		L = j
		N = aY
		O = bm
		P = k
		Q = jQ
		goto a
	}
	ha = qx
	goto eV
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fe + 1
	jR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c4 = jR + fe*20
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(c4))) = 95
	jS = c4
	jT = jR
	goto af
ah:
	fg = cf + 1
	jV = base.B2i32(ag != fg)
	if ag != fg {
		cf = fg
		jL = jV
		jM = cg
		jN = ff
		goto X
	}
	jW = fg
	hb = jV
	goto ai
aj:
	fr = bz
	Z = d
	ep = hb
	bB = cg
	R = ag
	eq = ff
	p = aY
	q = bm
	goto h
al:
	if j == 1 {
		goto eW
	}
eX:
	jX = j - 7
	en = base.I32_wrap_i64(int64(base.Ui64(int64(4294967553)) >> (uint(base.I64_extend_i32_u(jX)&255<<3) % 64)))
	if uint32(jX&255) < 5 {
		goto eY
	}
	c5 = 0
eZ:
	if e == 0 {
		goto e0
	}
	if T != 0 {
		goto e1
	}
	if j == 10 {
		goto e2
	}
	if j == 12 {
		goto e3
	}
	he = c5 | 12
	hf = *(*int32)(unsafe.Add(a, uint32(e)))
	jY = *(*int32)(unsafe.Add(a, uint32(hf)))
	fh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if fh < jY {
		goto e4
	}
	j2 = fh
	j3 = hf
	hl = b1
	hm = aY
	ci = bm
e5:
	eo = *(*int32)(unsafe.Add(a, uint32(ci)))
	if eo <= 0 {
		goto e6
	}
	fk = eo & 3
	if uint32(eo) < 4 {
		goto e7
	}
	j4 = 0
	j5 = d
	c6 = ci + 68
	j6 = ag
e8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(c6-16))))
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(c6-48))))
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(c6-32))))
	if fl|(j7|(j8|j9)) != 0 {
		goto e9
	}
	fm = j5
fa:
	fn = 0
	hn = j6 - base.B2i32(j8 != fn) - base.B2i32(j9 != fn) - base.B2i32(j7 != fn) - base.B2i32(fl != fn)
	fo = j4 + 4
	ka = base.B2i32(eo&2147483644 != fo)
	if eo&2147483644 != fo {
		j4 = fo
		j5 = fm
		c6 = c6 - -64
		j6 = hn
		goto e8
	}
	qL = base.B2i32(fk == 0)
	if fk == 0 {
		cj = fm
		b2 = qL
		bA = he
		b3 = fk
		b4 = hn
		b5 = ka
		b6 = fl
		b7 = ci
		goto e
	}
	kb = fo
	kc = fm
	kd = hn
	ke = ka
	kf = fl
fb:
	kg = kc
	ho = ci + kb<<4 + 20
	kh = fk
	ki = kd
fc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(ho))))
	if kj != 0 {
		goto fd
	}
	hp = kg
fe:
	kk = ho + 16
	kl = ki - base.B2i32(kj != 0)
	hq = kh - 1
	if hq != 0 {
		kg = hp
		ho = kk
		kh = hq
		ki = kl
		goto fc
	}
	cj = hp
	b2 = kk
	bA = he
	b3 = hq
	b4 = kl
	b5 = ke
	b6 = kf
	b7 = ci
e:
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	qM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if qM == 0 {
		goto j
	}
	if bA&8 == 0 {
		goto j
	}
	if i <= 0 {
		goto j
	}
	km = k + 8
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = km
	fr = km
	Z = 0
	ep = b2
	bB = b3
	R = b4
	eq = b5
	p = b6
	q = b7
	goto h
eW:
	qE = base.B2i32(T == 0)
	if T == 0 {
		is = f
		dx = qE
		dy = ae
		dz = X
		dA = S
		it = hc
		dB = hd
		dC = ch
		dD = ag
		dE = b1
		dF = T
		dG = aY
		dH = bm
		goto r
	}
	goto eX
eY:
	c5 = en
	goto eZ
e0:
	cj = d
	b2 = en
	bA = c5
	b3 = ch
	b4 = ag
	b5 = b1
	b6 = aY
	b7 = bm
	goto e
e1:
	cj = d
	b2 = en
	bA = c5
	b3 = ch
	b4 = ag
	b5 = b1
	b6 = aY
	b7 = bm
	goto e
e2:
	cj = d
	b2 = en
	bA = c5
	b3 = ch
	b4 = ag
	b5 = b1
	b6 = aY
	b7 = bm
	goto e
e3:
	cj = d
	b2 = en
	bA = c5
	b3 = ch
	b4 = ag
	b5 = b1
	b6 = aY
	b7 = bm
	goto e
e4:
	jZ = jY
	hg = fh<<4 + 20
	hh = fh
	hi = hf
ff:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(hg+hi))))
	if hj != 0 {
		goto fg
	}
	fi = jZ
	hk = hi
fh:
	fj = hh + 1
	qJ = base.B2i32(fj < fi)
	if fj < fi {
		jZ = fi
		hg = hg + 16
		hh = fj
		hi = hk
		goto ff
	}
	qK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j2 = fj
	j3 = hk
	hl = qJ
	hm = hj
	ci = qK
	goto e5
fg:
	qF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j0 = 4
	qG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qH = hh - qG + 1
	*(*uint16)(unsafe.Add(a, uint32(qF+hj<<(uint(j0)%32)+j0))) = uint16(qH)
	j1 = *(*int32)(unsafe.Add(a, uint32(e)))
	qI = *(*int32)(unsafe.Add(a, uint32(j1)))
	fi = qI
	hk = j1
	goto fh
e6:
	cj = d
	b2 = j2
	bA = he
	b3 = j3
	b4 = ag
	b5 = hl
	b6 = hm
	b7 = ci
	goto e
e7:
	kb = 0
	kc = d
	kd = ag
	ke = hl
	kf = hm
	goto fb
e9:
	fm = 0
	goto fa
fd:
	hp = 0
	goto fe
j:
	fp = bA & 255
	hr = cj
	hs = b2
	ht = b3
	hu = b4
	hv = b5
	hw = b6
	fq = b7
	goto am
an:
	m.StepsLeft = c - 1
	Fn2287(m, f, fq, d, 0, fp)
	a = m.M
	c = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		t = f
		u = h
		v = fp
		w = b
		x = ae
		y = X
		z = S
		A = n
		B = hr
		C = hs
		D = ht
		E = d
		F = hu
		G = e
		H = hv
		I = i
		J = g
		K = T
		L = j
		N = hw
		O = fq
		P = k
		Q = 2
		goto a
	}
	goto ao
ap:
	fs = fr
	goto aq
ar:
	if fs != 0 {
		et = fs
		aZ = ae
		a0 = ep
		a1 = bB
		r = eq
		goto g
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	qS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ft = qT
	ck = qR
	fu = qS
	goto as
at:
	m.StepsLeft = c - 1
	qV = Fn2461(m, f, ck, fu, S, ft, d)
	a = m.M
	c = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		t = f
		u = h
		v = ft
		w = b
		x = ae
		y = X
		z = S
		A = n
		B = Z
		C = ck
		D = bB
		E = d
		F = R
		G = e
		H = fu
		I = i
		J = g
		K = T
		L = j
		N = p
		O = q
		P = k
		Q = 3
		goto a
	}
	b8 = qV
	goto au
av:
	qY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	er = qY
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn2294(m, f, ck, b8, er)
	a = m.M
	c = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		t = f
		u = h
		v = er
		w = b
		x = ae
		y = X
		z = S
		A = n
		B = Z
		C = ck
		D = bB
		E = d
		F = R
		G = e
		H = b8
		I = i
		J = g
		K = T
		L = j
		N = p
		O = q
		P = k
		Q = 4
		goto a
	}
	goto ay
az:
	if e != 0 {
		et = er
		aZ = ae
		a0 = ck
		a1 = bB
		r = b8
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q2 = base.B2i32(fv <= 0)
	if fv <= 0 {
		et = q2
		aZ = ae
		a0 = fv
		a1 = bB
		r = b8
		goto g
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	es = base.B2i32(kn < q3)
	c7 = fv
	c8 = kn
	goto aA
aB:
	ko = q4
	goto aC
aD:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(o == 5) != 0 {
		goto fi
	}
	hx = es
fj:
	q8 = m.G1
	if q8 == 0 {
		et = hx
		aZ = ae
		a0 = c7
		a1 = c8
		r = b8
		goto g
	}
	kq = hx
	goto aE
fi:
	kp = 1
	m.StepsLeft = c - 1
	q6 = Fn1777(m, b, 60, c7, S, kp)
	a = m.M
	c = m.StepsLeft
	q7 = m.G1
	if q7 == kp {
		t = f
		u = h
		v = es
		w = b
		x = ae
		y = X
		z = S
		A = n
		B = Z
		C = c7
		D = c8
		E = d
		F = R
		G = e
		H = b8
		I = i
		J = g
		K = T
		L = j
		N = p
		O = q
		P = k
		Q = 5
		goto a
	}
	hx = q6
	goto fj
aF:
	kr = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8 + kr
	ks = c8 * 20
	kt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c9 = ks + kt
	*(*int32)(unsafe.Add(a, uint32(c9)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = kr
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(c9))) = 60
	ku = ks
	kv = kt
	kw = c9
	goto aG
aH:
	br = et
	goto aI
aJ:
	switch br {
	case 0:
		is = f
		dx = br
		dy = aZ
		dz = X
		dA = S
		it = Z
		dB = a0
		dC = a1
		dD = R
		dE = r
		dF = T
		dG = p
		dH = q
		goto r
	default:
		aB = f
		aC = h
		aD = br
		aE = b
		aF = aZ
		aG = X
		aH = S
		aI = n
		aJ = Z
		aK = a0
		aL = a1
		aM = d
		aN = R
		aO = o
		aq = e
		aP = r
		aQ = i
		aR = g
		aS = T
		aT = j
		aU = p
		aV = q
		ar = k
		goto b
	case 2, 5, 9, 11:
	case 3, 4:
		s = f
		av = h
		nH = br
		l = b
		nI = aZ
		iD = X
		nJ = S
		aw = n
		nK = Z
		gw = a0
		nL = a1
		bq = d
		bT = R
		ax = o
		ay = e
		eV = r
		ab = g
		nM = T
		ak = j
		nN = p
		az = q
		aA = k
		goto dg
	case 6, 10:
		gt = f
		nt = br
		bM = aZ
		bx = X
		bN = S
		eQ = Z
		gu = a0
		bO = a1
		a3 = R
		bP = r
		bQ = T
		bR = p
		bS = q
		goto cS
	case 7:
		gm = f
		nl = br
		dJ = aZ
		cL = X
		dK = S
		cM = Z
		dL = a0
		dM = a1
		ca = R
		dN = r
		dO = T
		dP = p
		dQ = q
		goto cH
	case 8:
		aa = f
		mx = br
		ds = aZ
		au = X
		bu = S
		f3 = Z
		f4 = a0
		bv = a1
		ah = R
		bw = T
		goto b9
	case 12:
		lH = br
		dj = aZ
		bt = X
		bH = S
		fR = Z
		hS = a0
		hT = a1
		bI = T
		goto bC
	}
	fw = i + 1
	if i == 0 {
		goto fk
	}
	kA = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if i < kA {
		goto fl
	}
	kC = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = kC + fw
	eu = kC + 1
k:
	kD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	re = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fx = kD
	ev = base.B2i32(kD < re)
	an = fw
	V = eu
	bs = eu + i
	goto aK
fk:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if kx != 0 {
		kz = kx - 1
		*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(kz)
		rd = *(*int32)(unsafe.Add(a, uint32(kz&255<<2+f)+132))
		eu = rd
		goto k
	}
	rc = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ky = rc + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ky
	eu = ky
	goto k
fl:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = kA - fw
	kB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = kB + fw
	eu = kB
	goto k
aL:
	kE = rf
	goto aM
aN:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(o == 6) != 0 {
		goto fm
	}
	hy = fx
fn:
	rj = m.G1
	if rj == 0 {
		kI = hy
		hz = ev
		goto aR
	}
	fy = hy
	goto aO
fm:
	m.StepsLeft = c - 1
	rh = Fn1777(m, b, 98, d, R, bs)
	a = m.M
	c = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		t = f
		u = h
		v = fx
		w = b
		x = ev
		y = an
		z = S
		A = n
		B = Z
		C = V
		D = bs
		E = d
		F = R
		G = e
		H = r
		I = i
		J = g
		K = T
		L = j
		N = p
		O = q
		P = k
		Q = 6
		goto a
	}
	hy = rh
	goto fn
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fy + 1
	kF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	da = kF + fy*20
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(da))) = 98
	kG = da
	kH = kF
	goto aQ
aS:
	fz = kI
	goto aT
aU:
	if fz != 0 {
		hN = fz
		cs = hz
		bn = S
		bo = T
		goto q
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b9 = g + 1
	fA = hA
	ew = base.B2i32(hA < rn)
	cl = hA + 4
	goto aV
aW:
	kJ = ro
	goto aX
aY:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(o == 7) != 0 {
		goto fo
	}
	hF = fA
fp:
	r7 = m.G1
	if r7 == 0 {
		kV = hF
		kW = ew
		goto a2
	}
	fI = hF
	goto aZ
fo:
	fB = 0
	rq = m.G1
	if rq == 2 {
		goto fq
	}
	bC = b
	fC = 28
	fD = b9
	fE = cl
	fF = V
	hB = fB
	kK = fB
fr:
	rC = m.G1
	if rC == 2 {
		goto fs
	}
	kL = fB
ft:
	rJ = m.G1
	rK = m.G1
	if rK != 0 {
		goto fu
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bC)+108))
	rL = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	fG = kM
	kN = base.B2i32(kM < rL)
fv:
	if kN != 0 {
		goto fw
	}
	kO = 1
fx:
	if kO != 0 {
		goto fy
	}
	fH = fG
fz:
	rQ = m.G1
	if rQ == 0 {
		goto fA
	}
fB:
	hE = fH
fC:
	rS = m.G1
	if rS == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	r6 = m.G1
	if r6 == 1 {
		t = f
		u = h
		v = b9
		w = b
		x = fA
		y = an
		z = ew
		A = n
		B = Z
		C = V
		D = bs
		E = d
		F = R
		G = e
		H = r
		I = i
		J = g
		K = cl
		L = j
		N = p
		O = q
		P = k
		Q = 7
		goto a
	}
	hF = kR
	goto fp
fq:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 28
	ru = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(ru)))
	rv = *(*int32)(unsafe.Add(a, uint32(cm)))
	rw = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	rx = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	ry = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	rz = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	rA = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	rB = *(*int32)(unsafe.Add(a, uint32(cm)+24))
	bC = rv
	fC = rw
	fD = rx
	fE = ry
	fF = rz
	hB = rA
	kK = rB
	goto fr
fE:
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = 0
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 + 4
	r2 = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(co))) = bC
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = fD
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(co)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(co)+20)) = hB
	*(*int32)(unsafe.Add(a, uint32(co)+24)) = fG
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 + 28
	kR = 0
	goto v
fs:
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF - 4
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	kL = rI
	goto ft
fu:
	fG = kK
	kN = fB
	goto fv
fw:
	kO = rJ
	goto fx
fy:
	rM = m.G1
	kP = 0
	if base.B2i32(rM == kP)|base.B2i32(kL == kP) != 0 {
		goto fF
	}
	hC = fG
fG:
	rP = m.G1
	if rP == 0 {
		hE = hC
		goto fC
	}
	fH = hC
	goto fz
fF:
	m.StepsLeft = c - 1
	rN = Fn1777(m, bC, fC, fD, fE, fF)
	a = m.M
	c = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		goto fE
	}
	hC = rN
	goto fG
fA:
	*(*int32)(unsafe.Add(a, uint32(bC)+108)) = fH + 1
	rR = *(*int32)(unsafe.Add(a, uint32(bC)+104))
	cn = rR + fH*20
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = hD
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = fD
	*(*uint16)(unsafe.Add(a, uint32(cn)+2)) = uint16(hD)
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(fC)
	*(*uint8)(unsafe.Add(a, uint32(cn)+1)) = uint8(hD)
	goto fB
fD:
	rT = *(*int32)(unsafe.Add(a, uint32(bC)))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(rT)+83)))
	if rU == 0 {
		goto fH
	}
fI:
	kR = hE
	goto v
fH:
	rV = *(*int32)(unsafe.Add(a, uint32(bC)+104))
	kQ = rV + hE*20
	*(*int32)(unsafe.Add(a, uint32(kQ)+16)) = hB
	rW = 253
	*(*uint8)(unsafe.Add(a, uint32(kQ)+1)) = uint8(rW)
	goto fI
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fI + 1
	kS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	db = kS + fI*20
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(db))) = 64796
	kT = db
	kU = kS
	goto a1
a3:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dc = kX
	ex = base.B2i32(kX < sa)
	goto a4
a5:
	kY = sb
	goto a6
a7:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(o == 8) != 0 {
		goto fJ
	}
	hL = b9
fK:
	sU = m.G1
	if sU == 0 {
		hN = hL
		cs = dc
		bn = ex
		bo = cl
		goto q
	}
	hM = hL
	goto a8
fJ:
	hG = 0
	sd = m.G1
	if sd == 2 {
		goto fL
	}
	bD = b
	fJ = 140
	fK = b9
	fL = V
	fM = d
	hH = R
	kZ = hG
fM:
	sp = m.G1
	if sp == 2 {
		goto fN
	}
	k0 = hG
fO:
	sw = m.G1
	sx = m.G1
	if sx != 0 {
		goto fP
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bD)+108))
	sy = *(*int32)(unsafe.Add(a, uint32(bD)+112))
	fN = k1
	k2 = base.B2i32(k1 < sy)
fQ:
	if k2 != 0 {
		goto fR
	}
	k3 = 1
fS:
	if k3 != 0 {
		goto fT
	}
	fO = fN
fU:
	sD = m.G1
	if sD == 0 {
		goto fV
	}
fW:
	hK = fO
fX:
	sF = m.G1
	if sF == 0 {
		goto fY
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	sT = m.G1
	if sT == 1 {
		t = f
		u = h
		v = b9
		w = b
		x = dc
		y = an
		z = ex
		A = n
		B = Z
		C = V
		D = bs
		E = d
		F = R
		G = e
		H = r
		I = i
		J = g
		K = cl
		L = j
		N = p
		O = q
		P = k
		Q = 8
		goto a
	}
	hL = k6
	goto fK
fL:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 28
	sh = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(sh)))
	si = *(*int32)(unsafe.Add(a, uint32(cp)))
	sj = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	sl = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	sm = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	sn = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	so = *(*int32)(unsafe.Add(a, uint32(cp)+24))
	bD = si
	fJ = sj
	fK = sk
	fL = sl
	fM = sm
	hH = sn
	kZ = so
	goto fM
fZ:
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = 0
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO + 4
	sP = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = bD
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = fJ
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = fK
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = fL
	*(*int32)(unsafe.Add(a, uint32(cr)+16)) = fM
	*(*int32)(unsafe.Add(a, uint32(cr)+20)) = hH
	*(*int32)(unsafe.Add(a, uint32(cr)+24)) = fN
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS + 28
	k6 = 0
	goto w
fN:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 4
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	k0 = sv
	goto fO
fP:
	fN = kZ
	k2 = hG
	goto fQ
fR:
	k3 = sw
	goto fS
fT:
	sz = m.G1
	k4 = 0
	if base.B2i32(sz == k4)|base.B2i32(k0 == k4) != 0 {
		goto f0
	}
	hI = fN
f1:
	sC = m.G1
	if sC == 0 {
		hK = hI
		goto fX
	}
	fO = hI
	goto fU
f0:
	m.StepsLeft = c - 1
	sA = Fn1777(m, bD, fJ, fK, fL, fM)
	a = m.M
	c = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		goto fZ
	}
	hI = sA
	goto f1
fV:
	*(*int32)(unsafe.Add(a, uint32(bD)+108)) = fO + 1
	sE = *(*int32)(unsafe.Add(a, uint32(bD)+104))
	cq = sE + fO*20
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = hJ
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = fM
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = fK
	*(*uint16)(unsafe.Add(a, uint32(cq)+2)) = uint16(hJ)
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(fJ)
	*(*uint8)(unsafe.Add(a, uint32(cq)+1)) = uint8(hJ)
	goto fW
fY:
	sG = *(*int32)(unsafe.Add(a, uint32(bD)))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(sG)+83)))
	if sH == 0 {
		goto f2
	}
f3:
	k6 = hK
	goto w
f2:
	sI = *(*int32)(unsafe.Add(a, uint32(bD)+104))
	k5 = sI + hK*20
	*(*int32)(unsafe.Add(a, uint32(k5)+16)) = hH
	sJ = 253
	*(*uint8)(unsafe.Add(a, uint32(k5)+1)) = uint8(sJ)
	goto f3
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dd = k7 + dc*20
	*(*int32)(unsafe.Add(a, uint32(dd)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = hM
	*(*int32)(unsafe.Add(a, uint32(dd))) = 64908
	k8 = dd
	k9 = k7
	goto ba
bb:
	ey = hN
	goto bc
bd:
	la = sW
	goto be
bf:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(o == 9) != 0 {
		goto f4
	}
f5:
	s0 = m.G1
	if s0 == 0 {
		bE = ey
		bF = cs
		ct = Z
		bG = bs
		goto i
	}
	goto bg
f4:
	lb = 1
	m.StepsLeft = c - 1
	Fn2462(m, f, e, h, bs, Z, lb, i)
	a = m.M
	c = m.StepsLeft
	sZ = m.G1
	if sZ == lb {
		t = f
		u = h
		v = ey
		w = b
		x = cs
		y = an
		z = bn
		A = n
		B = Z
		C = V
		D = bs
		E = d
		F = R
		G = e
		H = r
		I = i
		J = g
		K = bo
		L = j
		N = p
		O = q
		P = k
		Q = 9
		goto a
	}
	goto f5
bh:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if lc == 0 {
		goto f6
	}
	le = lc - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(le)
	s3 = *(*int32)(unsafe.Add(a, uint32(le&255<<2+f)+132))
	lf = s3
f7:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ez = base.B2i32(lg < s4)
	at = lf
	de = lg
	goto bi
f6:
	s2 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ld = s2 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ld
	lf = ld
	goto f7
bj:
	lh = s5
	goto bk
bl:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(o == 10) != 0 {
		goto f8
	}
	hO = ez
f9:
	s9 = m.G1
	if s9 == 0 {
		lp = hO
		fP = cs
		lq = de
		goto bp
	}
	li = hO
	goto bm
f8:
	m.StepsLeft = c - 1
	s7 = Fn1777(m, b, 128, g, at, 0)
	a = m.M
	c = m.StepsLeft
	s8 = m.G1
	if s8 == 1 {
		t = f
		u = h
		v = ez
		w = b
		x = cs
		y = an
		z = bn
		A = n
		B = at
		C = V
		D = de
		E = d
		F = R
		G = e
		H = r
		I = i
		J = g
		K = bo
		L = j
		N = p
		O = q
		P = k
		Q = 10
		goto a
	}
	hO = s7
	goto f9
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = de + 1
	lj = de * 20
	lk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	df = lj + lk
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(df)+16)) = ll
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = ll
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(df))) = 128
	lm = lj
	ln = lk
	lo = df
	goto bo
bq:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eA = base.B2i32(lr < tc)
	dg = lr
	goto br
bs:
	ls = td
	goto bt
bu:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(o == 11) != 0 {
		goto ga
	}
	hP = eA
gb:
	th = m.G1
	if th == 0 {
		lz = hP
		hQ = fP
		lA = dg
		goto by
	}
	lt = hP
	goto bv
ga:
	m.StepsLeft = c - 1
	tf = Fn1777(m, b, 129, g, V, at)
	a = m.M
	c = m.StepsLeft
	tg = m.G1
	if tg == 1 {
		t = f
		u = h
		v = eA
		w = b
		x = fP
		y = an
		z = bn
		A = n
		B = at
		C = V
		D = dg
		E = d
		F = R
		G = e
		H = r
		I = i
		J = g
		K = bo
		L = j
		N = p
		O = q
		P = k
		Q = 11
		goto a
	}
	hP = tf
	goto gb
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dg + 1
	lu = dg * 20
	lv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dh = lu + lv
	*(*int32)(unsafe.Add(a, uint32(dh)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(dh))) = 129
	lw = lu
	lx = lv
	ly = dh
	goto bx
bz:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < hR {
		goto gc
	}
	fQ = hQ
gd:
	tl = base.B2i32(at == 0)
	if at == 0 {
		bE = tl
		bF = fQ
		ct = at
		bG = hR
		goto i
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	tm = base.B2i32(7 < uint32(di))
	if 7 < uint32(di) {
		bE = tm
		bF = fQ
		ct = at
		bG = di
		goto i
	}
	tn = di + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(tn)
	lC = di<<2 + f
	*(*int32)(unsafe.Add(a, uint32(lC)+132)) = at
	lD = lC
	lE = fQ
	lF = di
	goto bA
gc:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	tk = 8
	*(*uint16)(unsafe.Add(a, uint32(lB+hR*20-18))) = uint16(tk)
	fQ = lB
	goto gd
bB:
	if i == 0 {
		goto ge
	}
	tq = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if i < tq {
		aB = f
		aC = h
		aD = bE
		aE = b
		aF = bF
		aG = an
		aH = bn
		aI = n
		aJ = ct
		aK = V
		aL = bG
		aM = d
		aN = R
		aO = o
		aq = e
		aP = r
		aQ = i
		aR = g
		aS = bo
		aT = j
		aU = p
		aV = q
		ar = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = an
	aB = f
	aC = h
	aD = bE
	aE = b
	aF = bF
	aG = an
	aH = bn
	aI = n
	aJ = ct
	aK = V
	aL = bG
	aM = d
	aN = R
	aO = o
	aq = e
	aP = r
	aQ = i
	aR = g
	aS = bo
	aT = j
	aU = p
	aV = q
	ar = k
	goto b
ge:
	if V == 0 {
		aB = f
		aC = h
		aD = bE
		aE = b
		aF = bF
		aG = an
		aH = bn
		aI = n
		aJ = ct
		aK = V
		aL = bG
		aM = d
		aN = R
		aO = o
		aq = e
		aP = r
		aQ = i
		aR = g
		aS = bo
		aT = j
		aU = p
		aV = q
		ar = k
		goto b
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if 7 < uint32(eB) {
		aB = f
		aC = h
		aD = bE
		aE = b
		aF = bF
		aG = an
		aH = bn
		aI = n
		aJ = eB
		aK = V
		aL = bG
		aM = d
		aN = R
		aO = o
		aq = e
		aP = r
		aQ = i
		aR = g
		aS = bo
		aT = j
		aU = p
		aV = q
		ar = k
		goto b
	}
	tp = eB + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(tp)
	lG = eB<<2 + f
	*(*int32)(unsafe.Add(a, uint32(lG)+132)) = V
	aB = lG
	aC = h
	aD = bE
	aE = b
	aF = bF
	aG = an
	aH = bn
	aI = n
	aJ = eB
	aK = V
	aL = bG
	aM = d
	aN = R
	aO = o
	aq = e
	aP = r
	aQ = i
	aR = g
	aS = bo
	aT = j
	aU = p
	aV = q
	ar = k
	goto b
bD:
	fS = lH
	goto bE
bF:
	lI = tr
	goto bG
bH:
	tt = m.G1
	if base.B2i32(tt == 0)|base.B2i32(o == 12) != 0 {
		goto gf
	}
gg:
	tv = m.G1
	if tv == 0 {
		cc = k
		goto d
	}
	goto bI
gf:
	m.StepsLeft = c - 1
	Fn2462(m, f, e, h, d, fR, R, i)
	a = m.M
	c = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		t = f
		u = h
		v = fS
		w = b
		x = dj
		y = bt
		z = bH
		A = n
		B = fR
		C = hS
		D = hT
		E = d
		F = R
		G = e
		H = r
		I = i
		J = g
		K = bI
		L = j
		N = p
		O = q
		P = k
		Q = 12
		goto a
	}
	goto gg
bJ:
	tx = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if lJ == 0 {
		goto gh
	}
	lM = lJ - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(lM)
	lN = lM & 255 << 2
	ty = *(*int32)(unsafe.Add(a, uint32(lN+f)+132))
	lO = lN
	lP = ty
gi:
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eC = base.B2i32(lQ < tz)
	fT = lO
	bp = tx
	a2 = lP
	dk = lQ
	goto bK
gh:
	lK = *(*int32)(unsafe.Add(a, uint32(f)+48))
	lL = lK + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = lL
	lO = lK
	lP = lL
	goto gi
bL:
	lR = tA
	goto bM
bN:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(o == 13) != 0 {
		goto gj
	}
	hU = eC
gk:
	tE = m.G1
	if tE == 0 {
		lZ = hU
		l8 = fT
		l9 = dk
		goto bR
	}
	lS = hU
	goto bO
gj:
	m.StepsLeft = c - 1
	tC = Fn1777(m, b, 51, d, n, 0)
	a = m.M
	c = m.StepsLeft
	tD = m.G1
	if tD == 1 {
		t = eC
		u = h
		v = fT
		w = b
		x = dj
		y = bt
		z = bH
		A = n
		B = bp
		C = a2
		D = dk
		E = d
		F = R
		G = e
		H = r
		I = i
		J = g
		K = bI
		L = j
		N = p
		O = q
		P = k
		Q = 13
		goto a
	}
	hU = tC
	goto gk
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dk + 1
	lT = dk * 20
	lU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dl = lT + lU
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = lV
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = lV
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(dl))) = 51
	lW = lT
	lX = lU
	lY = dl
	goto bQ
bS:
	ma = int32(uint32(bp) >> 31)
	mb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eD = base.B2i32(mb < tH)
	bJ = ma + d
	dm = mb
	bK = R - ma
	goto bT
bU:
	mc = tI
	goto bV
bW:
	tJ = m.G1
	if base.B2i32(tJ == 0)|base.B2i32(o == 14) != 0 {
		goto gl
	}
	hV = eD
gm:
	tM = m.G1
	if tM == 0 {
		mj = hV
		do = dj
		dp = dm
		goto b0
	}
	md = hV
	goto bX
gl:
	m.StepsLeft = c - 1
	tK = Fn1777(m, b, 98, bJ, bK, a2)
	a = m.M
	c = m.StepsLeft
	tL = m.G1
	if tL == 1 {
		t = eD
		u = h
		v = bJ
		w = b
		x = dj
		y = bt
		z = bH
		A = n
		B = bp
		C = a2
		D = dm
		E = d
		F = bK
		G = e
		H = r
		I = i
		J = g
		K = bI
		L = j
		N = p
		O = q
		P = k
		Q = 14
		goto a
	}
	hV = tK
	goto gm
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dm + 1
	me = dm * 20
	mf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dn = me + mf
	*(*int32)(unsafe.Add(a, uint32(dn)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(dn))) = 98
	mg = me
	mh = mf
	mi = dn
	goto bZ
b1:
	eE = mj
	goto b2
b3:
	mk = tO
	goto b4
b5:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(o == 15) != 0 {
		goto gn
	}
	h1 = eE
gp:
	us = m.G1
	if us == 0 {
		aW = h1
		aX = h
		a4 = bJ
		af = b
		a5 = do
		a6 = bt
		a7 = bH
		as = n
		a8 = bp
		a9 = a2
		ba = dp
		bb = d
		bc = bK
		bd = o
		be = e
		bf = r
		bg = i
		bh = g
		bi = bI
		bj = j
		bk = p
		bl = q
		am = k
		goto c
	}
	h2 = h1
	goto b6
gn:
	ml = 0
	tR = m.G1
	if tR == 2 {
		goto gq
	}
	cu = b
	fU = 129
	fV = g
	fW = a2
	fX = d
	hW = ml
gr:
	t2 = m.G1
	if t2 == 2 {
		goto gs
	}
	mm = ml
gt:
	t9 = m.G1
	ua = m.G1
	if ua != 0 {
		goto gu
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cu)+108))
	ub = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	eF = mn
	mo = base.B2i32(mn < ub)
gv:
	if mo != 0 {
		goto gw
	}
	mp = 1
gx:
	if mp != 0 {
		goto gy
	}
	hY = cu
gz:
	ug = m.G1
	if ug == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ur = m.G1
	if ur == 1 {
		t = eE
		u = h
		v = bJ
		w = b
		x = do
		y = bt
		z = bH
		A = n
		B = bp
		C = a2
		D = dp
		E = d
		F = bK
		G = e
		H = r
		I = i
		J = g
		K = bI
		L = j
		N = p
		O = q
		P = k
		Q = 15
		goto a
	}
	h1 = h0
	goto gp
gq:
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU - 24
	tV = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(tV)))
	tW = *(*int32)(unsafe.Add(a, uint32(dq)))
	tX = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	tZ = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	t0 = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	t1 = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	cu = tW
	fU = tX
	fV = tY
	fW = tZ
	fX = t0
	hW = t1
	goto gr
gB:
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = 0
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um + 4
	un = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = cu
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = fW
	*(*int32)(unsafe.Add(a, uint32(dr)+16)) = fX
	*(*int32)(unsafe.Add(a, uint32(dr)+20)) = eF
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + 24
	h0 = 0
	goto l
gs:
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 - 4
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	mm = t8
	goto gt
gu:
	eF = hW
	mo = hW
	goto gv
gw:
	mp = t9
	goto gx
gy:
	uc = m.G1
	mq = 0
	if base.B2i32(uc == mq)|base.B2i32(mm == mq) != 0 {
		goto gC
	}
	hX = cu
gD:
	uf = m.G1
	if uf == 0 {
		goto gE
	}
	hY = hX
	goto gz
gC:
	m.StepsLeft = c - 1
	ud = Fn1777(m, cu, fU, fV, fW, fX)
	a = m.M
	c = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		goto gB
	}
	hX = ud
	goto gD
gE:
	h0 = hX
	goto l
gA:
	*(*int32)(unsafe.Add(a, uint32(hY)+108)) = eF + 1
	uh = *(*int32)(unsafe.Add(a, uint32(hY)+104))
	cv = uh + eF*20
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = hZ
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = fX
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = fV
	*(*uint16)(unsafe.Add(a, uint32(cv)+2)) = uint16(hZ)
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(fU)
	*(*uint8)(unsafe.Add(a, uint32(cv)+1)) = uint8(hZ)
	h0 = eF
	goto l
b7:
	mr = 0
	uu = m.G1
	if uu == 2 {
		goto gF
	}
	cx = b
	fY = 140
	fZ = g
	f0 = a2
	f1 = d
	f2 = bp
	h3 = mr
gG:
	uG = m.G1
	if uG == 2 {
		goto gH
	}
	ms = mr
gI:
	uN = m.G1
	uO = m.G1
	if uO != 0 {
		goto gJ
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cx)+108))
	uP = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	eG = mt
	mu = base.B2i32(mt < uP)
gK:
	if mu != 0 {
		goto gL
	}
	mv = 1
gM:
	if mv != 0 {
		goto gN
	}
	h5 = cx
gO:
	uU = m.G1
	if uU == 0 {
		goto gP
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	u7 = m.G1
	if u7 == 1 {
		t = h2
		u = h
		v = bJ
		w = b
		x = do
		y = bt
		z = bH
		A = n
		B = bp
		C = a2
		D = dp
		E = d
		F = bK
		G = e
		H = r
		I = i
		J = g
		K = bI
		L = j
		N = p
		O = q
		P = k
		Q = 16
		goto a
	}
	h7 = h6
	goto b8
gF:
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux - 28
	uy = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(uy)))
	uz = *(*int32)(unsafe.Add(a, uint32(cw)))
	uA = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	uC = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	uD = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	uE = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	uF = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	cx = uz
	fY = uA
	fZ = uB
	f0 = uC
	f1 = uD
	f2 = uE
	h3 = uF
	goto gG
gQ:
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = 0
	u0 = m.G2
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u2 + 4
	u3 = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cx
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = fZ
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = f0
	*(*int32)(unsafe.Add(a, uint32(cz)+16)) = f1
	*(*int32)(unsafe.Add(a, uint32(cz)+20)) = f2
	*(*int32)(unsafe.Add(a, uint32(cz)+24)) = eG
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 28
	h6 = 0
	goto m
gH:
	uH = m.G2
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uJ - 4
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	ms = uM
	goto gI
gJ:
	eG = h3
	mu = h3
	goto gK
gL:
	mv = uN
	goto gM
gN:
	uQ = m.G1
	mw = 0
	if base.B2i32(uQ == mw)|base.B2i32(ms == mw) != 0 {
		goto gR
	}
	h4 = cx
gS:
	uT = m.G1
	if uT == 0 {
		goto gT
	}
	h5 = h4
	goto gO
gR:
	m.StepsLeft = c - 1
	uR = Fn1765(m, cx, fY, fZ, f0, f1, f2)
	a = m.M
	c = m.StepsLeft
	uS = m.G1
	if uS == 1 {
		goto gQ
	}
	h4 = uR
	goto gS
gT:
	h6 = h4
	goto m
gP:
	*(*int32)(unsafe.Add(a, uint32(h5)+108)) = eG + 1
	uV = *(*int32)(unsafe.Add(a, uint32(h5)+104))
	cy = uV + eG*20
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = f2
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = f1
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = f0
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = fZ
	uW = 0
	*(*uint16)(unsafe.Add(a, uint32(cy)+2)) = uint16(uW)
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(fY)
	uX = 253
	*(*uint8)(unsafe.Add(a, uint32(cy)+1)) = uint8(uX)
	h6 = eG
	goto m
ca:
	f5 = mx
	goto cb
cc:
	my = u9
	goto cd
ce:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(o == 17) != 0 {
		goto gU
	}
gV:
	vd = m.G1
	if vd == 0 {
		goto gW
	}
	goto cf
gU:
	m.StepsLeft = c - 1
	Fn2462(m, aa, e, h, d, f3, ah, i)
	a = m.M
	c = m.StepsLeft
	vc = m.G1
	if vc == 1 {
		t = aa
		u = h
		v = f5
		w = b
		x = ds
		y = au
		z = bu
		A = n
		B = f3
		C = f4
		D = bv
		E = d
		F = ah
		G = e
		H = r
		I = i
		J = g
		K = bw
		L = j
		N = p
		O = q
		P = k
		Q = 17
		goto a
	}
	goto gV
gW:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 0
	cc = k
	goto d
cg:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+19)))
	if mz == 0 {
		goto gX
	}
	mB = mz - 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+19)) = uint8(mB)
	vg = *(*int32)(unsafe.Add(a, uint32(mB&255<<2+aa)+132))
	mC = vg
gY:
	vh = *(*int32)(unsafe.Add(a, uint32(au)+20))
	f6 = vh
	ao = mC
	goto ch
gX:
	vf = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	mA = vf + 1
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = mA
	mC = mA
	goto gY
ci:
	m.StepsLeft = c - 1
	vj = Fn2208(m, b, 98, d, ah, ao, f6, ah)
	a = m.M
	c = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		t = aa
		u = h
		v = f6
		w = b
		x = ds
		y = au
		z = bu
		A = n
		B = ao
		C = f4
		D = bv
		E = d
		F = ah
		G = e
		H = r
		I = i
		J = g
		K = bw
		L = j
		N = p
		O = q
		P = k
		Q = 18
		goto a
	}
	mD = vj
	goto cj
ck:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	vm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eH = base.B2i32(mE < vm)
	dt = mE
	goto cl
cm:
	mF = vn
	goto cn
co:
	vo = m.G1
	if base.B2i32(vo == 0)|base.B2i32(o == 19) != 0 {
		goto gZ
	}
	id = eH
g0:
	v6 = m.G1
	if v6 == 0 {
		mU = id
		cD = ds
		mV = dt
		goto cs
	}
	mO = id
	goto cp
gZ:
	h8 = 0
	vp = m.G1
	if vp == 2 {
		goto g1
	}
	bL = b
	f7 = 140
	f8 = g
	f9 = ao
	ga = d
	h9 = ah
	mG = h8
g2:
	vB = m.G1
	if vB == 2 {
		goto g3
	}
	mH = h8
g4:
	vI = m.G1
	vJ = m.G1
	if vJ != 0 {
		goto g5
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bL)+108))
	vK = *(*int32)(unsafe.Add(a, uint32(bL)+112))
	gb = mI
	mJ = base.B2i32(mI < vK)
g6:
	if mJ != 0 {
		goto g7
	}
	mK = 1
g8:
	if mK != 0 {
		goto g9
	}
	gc = gb
ha:
	vP = m.G1
	if vP == 0 {
		goto hb
	}
hc:
	ic = gc
hd:
	vR = m.G1
	if vR == 0 {
		goto he
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	v5 = m.G1
	if v5 == 1 {
		t = aa
		u = h
		v = eH
		w = b
		x = ds
		y = au
		z = bu
		A = n
		B = ao
		C = dt
		D = bv
		E = d
		F = ah
		G = e
		H = r
		I = i
		J = g
		K = bw
		L = j
		N = p
		O = q
		P = k
		Q = 19
		goto a
	}
	id = mN
	goto g0
g1:
	vq = m.G2
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = vs - 28
	vt = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(vt)))
	vu = *(*int32)(unsafe.Add(a, uint32(cA)))
	vv = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	vw = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	vx = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	vy = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	vz = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	vA = *(*int32)(unsafe.Add(a, uint32(cA)+24))
	bL = vu
	f7 = vv
	f8 = vw
	f9 = vx
	ga = vy
	h9 = vz
	mG = vA
	goto g2
hf:
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = 0
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 + 4
	v1 = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = bL
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = f8
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = f9
	*(*int32)(unsafe.Add(a, uint32(cC)+16)) = ga
	*(*int32)(unsafe.Add(a, uint32(cC)+20)) = h9
	*(*int32)(unsafe.Add(a, uint32(cC)+24)) = gb
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 + 28
	mN = 0
	goto x
g3:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 4
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	mH = vH
	goto g4
g5:
	gb = mG
	mJ = h8
	goto g6
g7:
	mK = vI
	goto g8
g9:
	vL = m.G1
	mL = 0
	if base.B2i32(vL == mL)|base.B2i32(mH == mL) != 0 {
		goto hg
	}
	ia = gb
hh:
	vO = m.G1
	if vO == 0 {
		ic = ia
		goto hd
	}
	gc = ia
	goto ha
hg:
	m.StepsLeft = c - 1
	vM = Fn1777(m, bL, f7, f8, f9, ga)
	a = m.M
	c = m.StepsLeft
	vN = m.G1
	if vN == 1 {
		goto hf
	}
	ia = vM
	goto hh
hb:
	*(*int32)(unsafe.Add(a, uint32(bL)+108)) = gc + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(bL)+104))
	cB = vQ + gc*20
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = ib
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = ga
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = f9
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = f8
	*(*uint16)(unsafe.Add(a, uint32(cB)+2)) = uint16(ib)
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(f7)
	*(*uint8)(unsafe.Add(a, uint32(cB)+1)) = uint8(ib)
	goto hc
he:
	vS = *(*int32)(unsafe.Add(a, uint32(bL)))
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(vS)+83)))
	if vT == 0 {
		goto hi
	}
hj:
	mN = ic
	goto x
hi:
	vU = *(*int32)(unsafe.Add(a, uint32(bL)+104))
	mM = vU + ic*20
	*(*int32)(unsafe.Add(a, uint32(mM)+16)) = h9
	vV = 253
	*(*uint8)(unsafe.Add(a, uint32(mM)+1)) = uint8(vV)
	goto hj
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dt + 1
	mP = dt * 20
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	du = mP + mQ
	*(*int32)(unsafe.Add(a, uint32(du)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(du))) = 64908
	mR = mP
	mS = mQ
	mT = du
	goto cr
ct:
	mW = *(*int32)(unsafe.Add(a, uint32(au)+8))
	eI = base.B2i32(mW == 0)
	dv = mW
	goto cu
cv:
	mX = v9
	goto cw
cx:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(o == 20) != 0 {
		goto hk
	}
	ik = eI
hl:
	wP = m.G1
	if base.B2i32(wP == 0)|base.B2i32(o == 21) != 0 {
		goto hm
	}
hn:
	eL = ik
	goto cy
hk:
	ie = 0
	wb = m.G1
	if wb == 2 {
		goto ho
	}
	cF = b
	gd = 187
	ge = dv
	gf = ie
	gg = d
	gh = ah
	ig = ie
hp:
	wn = m.G1
	if wn == 2 {
		goto hq
	}
	mY = ie
hr:
	wu = m.G1
	wv = m.G1
	if wv != 0 {
		goto hs
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(cF)+108))
	ww = *(*int32)(unsafe.Add(a, uint32(cF)+112))
	eJ = mZ
	m0 = base.B2i32(mZ < ww)
ht:
	if m0 != 0 {
		goto hu
	}
	m1 = 1
hv:
	if m1 != 0 {
		goto hw
	}
	ii = cF
hx:
	wB = m.G1
	if wB == 0 {
		goto hy
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	wO = m.G1
	if wO == 1 {
		t = aa
		u = h
		v = eI
		w = b
		x = cD
		y = au
		z = bu
		A = n
		B = ao
		C = dv
		D = bv
		E = d
		F = ah
		G = e
		H = r
		I = i
		J = g
		K = bw
		L = j
		N = p
		O = q
		P = k
		Q = 20
		goto a
	}
	ik = ij
	goto hl
ho:
	wc = m.G2
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = we - 28
	wf = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(wf)))
	wg = *(*int32)(unsafe.Add(a, uint32(cE)))
	wh = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	wi = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	wj = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	wk = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	wl = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	wm = *(*int32)(unsafe.Add(a, uint32(cE)+24))
	cF = wg
	gd = wh
	ge = wi
	gf = wj
	gg = wk
	gh = wl
	ig = wm
	goto hp
hz:
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = 0
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 4
	wK = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cF
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = gf
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = gg
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = gh
	*(*int32)(unsafe.Add(a, uint32(cH)+24)) = eJ
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 28
	ij = 0
	goto n
hq:
	wo = m.G2
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = wq - 4
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	mY = wt
	goto hr
hs:
	eJ = ig
	m0 = ig
	goto ht
hu:
	m1 = wu
	goto hv
hw:
	wx = m.G1
	m2 = 0
	if base.B2i32(wx == m2)|base.B2i32(mY == m2) != 0 {
		goto hA
	}
	ih = cF
hB:
	wA = m.G1
	if wA == 0 {
		goto hC
	}
	ii = ih
	goto hx
hA:
	m.StepsLeft = c - 1
	wy = Fn1765(m, cF, gd, ge, gf, gg, gh)
	a = m.M
	c = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		goto hz
	}
	ih = wy
	goto hB
hC:
	ij = ih
	goto n
hy:
	*(*int32)(unsafe.Add(a, uint32(ii)+108)) = eJ + 1
	wC = *(*int32)(unsafe.Add(a, uint32(ii)+104))
	cG = wC + eJ*20
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = gh
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = gg
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = ge
	wD = 0
	*(*uint16)(unsafe.Add(a, uint32(cG)+2)) = uint16(wD)
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(gd)
	wE = 253
	*(*uint8)(unsafe.Add(a, uint32(cG)+1)) = uint8(wE)
	ij = eJ
	goto n
hm:
	dw = 0
	wQ = m.G1
	if wQ == 2 {
		goto hD
	}
	cJ = aa
	il = dw
	gi = 16918888
	eK = dw
	m3 = dw
	m4 = dw
	im = dw
hE:
	w2 = m.G1
	if w2 == 2 {
		goto hF
	}
	in = dw
hG:
	w9 = m.G1
	if w9 == 0 {
		goto hH
	}
	io = m3
	gj = m4
hI:
	xc = m.G1
	if xc == 0 {
		goto hJ
	}
	gk = io
hK:
	xe = m.G1
	m6 = 0
	if base.B2i32(xe == m6)|base.B2i32(in == m6) != 0 {
		goto hL
	}
	ip = eK
hM:
	xh = m.G1
	if xh == 0 {
		goto hN
	}
	gl = gi
	iq = gk
	ir = im
hO:
	xk = m.G1
	if base.B2i32(xk == 0)|base.B2i32(in == 1) != 0 {
		goto hP
	}
hQ:
	xn = m.G1
	if xn == 0 {
		goto hR
	}
o:
	xo = m.G1
	if xo == 0 {
		goto hS
	}
y:
	xy = m.G1
	if xy == 1 {
		t = aa
		u = h
		v = ik
		w = b
		x = cD
		y = au
		z = bu
		A = n
		B = ao
		C = dv
		D = bv
		E = d
		F = ah
		G = e
		H = r
		I = i
		J = g
		K = bw
		L = j
		N = p
		O = q
		P = k
		Q = 21
		goto a
	}
	goto hn
hD:
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT - 28
	wU = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(wU)))
	wV = *(*int32)(unsafe.Add(a, uint32(cI)))
	wW = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	wX = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	wY = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	wZ = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	w0 = *(*int32)(unsafe.Add(a, uint32(cI)+24))
	w1 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = wV
	il = w1
	gi = wW
	eK = wX
	m3 = wY
	m4 = wZ
	im = w0
	goto hE
z:
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = nd
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 4
	xu = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cJ
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = il
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = m9
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = na
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = nb
	*(*int32)(unsafe.Add(a, uint32(cK)+20)) = gj
	*(*int32)(unsafe.Add(a, uint32(cK)+24)) = nc
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 28
	goto y
hF:
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 - 4
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	in = w8
	goto hG
hH:
	xa = m.G0
	m5 = xa - 16
	m.G0 = m5
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+241)))
	io = base.B2i32(xb != 2)
	gj = m5
	goto hI
hJ:
	if io != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = eK
	xd = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gk = xd
	goto hK
hL:
	m.StepsLeft = c - 1
	xf = Fn1659(m, gk, gi, eK)
	a = m.M
	c = m.StepsLeft
	xg = m.G1
	if xg == 1 {
		m9 = gi
		na = eK
		nb = gk
		nc = im
		nd = 0
		goto z
	}
	ip = xf
	goto hM
hN:
	xi = *(*int32)(unsafe.Add(a, uint32(cJ)+252))
	m7 = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	xj = *(*int32)(unsafe.Add(a, uint32(m7)+108))
	gl = xj
	iq = m7
	ir = xi
	goto hO
hP:
	m.StepsLeft = c - 1
	xl = Fn2208(m, iq, 192, gl, ir, 0, ip, -7)
	a = m.M
	c = m.StepsLeft
	m8 = 1
	xm = m.G1
	if xm == m8 {
		m9 = gl
		na = ip
		nb = iq
		nc = ir
		nd = m8
		goto z
	}
	goto hQ
hR:
	if il == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(cJ)+252)) = gl
	goto o
hS:
	m.G0 = gj + 16
	goto y
cz:
	if ao == 0 {
		aW = aa
		aX = h
		a4 = eL
		af = b
		a5 = cD
		a6 = au
		a7 = bu
		as = n
		a8 = ao
		a9 = dv
		ba = bv
		bb = d
		bc = ah
		bd = o
		be = e
		bf = r
		bg = i
		bh = g
		bi = bw
		bj = j
		bk = p
		bl = q
		am = k
		goto c
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+19)))
	if 7 < uint32(eM) {
		aW = aa
		aX = h
		a4 = eL
		af = b
		a5 = cD
		a6 = au
		a7 = bu
		as = n
		a8 = ao
		a9 = eM
		ba = bv
		bb = d
		bc = ah
		bd = o
		be = e
		bf = r
		bg = i
		bh = g
		bi = bw
		bj = j
		bk = p
		bl = q
		am = k
		goto c
	}
	xA = eM + 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+19)) = uint8(xA)
	ne = eM<<2 + aa
	*(*int32)(unsafe.Add(a, uint32(ne)+132)) = ao
	aW = ne
	aX = h
	a4 = eL
	af = b
	a5 = cD
	a6 = au
	a7 = bu
	as = n
	a8 = ao
	a9 = eM
	ba = bv
	bb = d
	bc = ah
	bd = o
	be = e
	bf = r
	bg = i
	bh = g
	bi = bw
	bj = j
	bk = p
	bl = q
	am = k
	goto c
cA:
	nf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	xC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eN = base.B2i32(nf < xC)
	dI = nf
	goto cB
cC:
	ng = xD
	goto cD
cE:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(o == 22) != 0 {
		goto hT
	}
	iu = eN
hU:
	xH = m.G1
	if xH == 0 {
		aB = iu
		aC = h
		aD = dx
		aE = b
		aF = dy
		aG = dz
		aH = dA
		aI = n
		aJ = dI
		aK = dB
		aL = dC
		aM = d
		aN = dD
		aO = o
		aq = e
		aP = dE
		aQ = i
		aR = g
		aS = dF
		aT = j
		aU = dG
		aV = dH
		ar = k
		goto b
	}
	ni = iu
	goto cF
hT:
	nh = 1
	m.StepsLeft = c - 1
	xF = Fn1777(m, b, 72, nh, g, 0)
	a = m.M
	c = m.StepsLeft
	xG = m.G1
	if xG == nh {
		t = eN
		u = h
		v = dx
		w = b
		x = dy
		y = dz
		z = dA
		A = n
		B = dI
		C = dB
		D = dC
		E = d
		F = dD
		G = e
		H = dE
		I = i
		J = g
		K = dF
		L = j
		N = dG
		O = dH
		P = k
		Q = 22
		goto a
	}
	iu = xF
	goto hU
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dI + 1
	nj = dI * 20
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eO = nj + xJ
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(eO)+16)) = nk
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = nk
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(eO))) = 4294967368
	aB = nj
	aC = h
	aD = dx
	aE = b
	aF = dy
	aG = dz
	aH = dA
	aI = n
	aJ = eO
	aK = dB
	aL = dC
	aM = d
	aN = dD
	aO = o
	aq = e
	aP = dE
	aQ = i
	aR = g
	aS = dF
	aT = j
	aU = dG
	aV = dH
	ar = k
	goto b
cI:
	cN = nl
	goto cJ
cK:
	nm = xK
	goto cL
cM:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(o == 23) != 0 {
		goto hV
	}
hW:
	xO = m.G1
	if xO == 0 {
		goto hX
	}
	goto cN
hV:
	m.StepsLeft = c - 1
	Fn2462(m, gm, e, h, d, cM, ca, i)
	a = m.M
	c = m.StepsLeft
	xN = m.G1
	if xN == 1 {
		t = gm
		u = h
		v = cN
		w = b
		x = dJ
		y = cL
		z = dK
		A = n
		B = cM
		C = dL
		D = dM
		E = d
		F = ca
		G = e
		H = dN
		I = i
		J = g
		K = dO
		L = j
		N = dP
		O = dQ
		P = k
		Q = 23
		goto a
	}
	goto hW
hX:
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = d
	cc = k
	goto d
cO:
	xQ = base.B2i32(d == g)
	if d == g {
		aW = xQ
		aX = h
		a4 = cN
		af = b
		a5 = dJ
		a6 = cL
		a7 = dK
		as = n
		a8 = cM
		a9 = dL
		ba = dM
		bb = d
		bc = ca
		bd = o
		be = e
		bf = dN
		bg = i
		bh = g
		bi = dO
		bj = j
		bk = dP
		bl = dQ
		am = k
		goto c
	}
	gn = ca - 1
	goto cP
cQ:
	nn = 0
	xS = m.G1
	if xS == 2 {
		goto hY
	}
	cO = b
	gp = 81
	gq = d
	gr = g
	gs = gn
	iv = nn
hZ:
	x3 = m.G1
	if x3 == 2 {
		goto h0
	}
	no = nn
h1:
	ya = m.G1
	yb = m.G1
	if yb != 0 {
		goto h2
	}
	np = *(*int32)(unsafe.Add(a, uint32(cO)+108))
	yc = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	eP = np
	nq = base.B2i32(np < yc)
h3:
	if nq != 0 {
		goto h4
	}
	nr = 1
h5:
	if nr != 0 {
		goto h6
	}
	ix = cO
h7:
	yh = m.G1
	if yh == 0 {
		goto h8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ys = m.G1
	if ys == 1 {
		t = gn
		u = h
		v = cN
		w = b
		x = dJ
		y = cL
		z = dK
		A = n
		B = cM
		C = dL
		D = dM
		E = d
		F = ca
		G = e
		H = dN
		I = i
		J = g
		K = dO
		L = j
		N = dP
		O = dQ
		P = k
		Q = 24
		goto a
	}
	iA = iz
	goto cR
hY:
	xT = m.G2
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = xV - 24
	xW = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(xW)))
	xX = *(*int32)(unsafe.Add(a, uint32(dR)))
	xY = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	xZ = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	x0 = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	x1 = *(*int32)(unsafe.Add(a, uint32(dR)+16))
	x2 = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	cO = xX
	gp = xY
	gq = xZ
	gr = x0
	gs = x1
	iv = x2
	goto hZ
h9:
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = 0
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn + 4
	yo = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = cO
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(dS)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = gr
	*(*int32)(unsafe.Add(a, uint32(dS)+16)) = gs
	*(*int32)(unsafe.Add(a, uint32(dS)+20)) = eP
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr + 24
	iz = 0
	goto p
h0:
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 - 4
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	no = x9
	goto h1
h2:
	eP = iv
	nq = iv
	goto h3
h4:
	nr = ya
	goto h5
h6:
	yd = m.G1
	ns = 0
	if base.B2i32(yd == ns)|base.B2i32(no == ns) != 0 {
		goto ia
	}
	iw = cO
ib:
	yg = m.G1
	if yg == 0 {
		goto ic
	}
	ix = iw
	goto h7
ia:
	m.StepsLeft = c - 1
	ye = Fn1777(m, cO, gp, gq, gr, gs)
	a = m.M
	c = m.StepsLeft
	yf = m.G1
	if yf == 1 {
		goto h9
	}
	iw = ye
	goto ib
ic:
	iz = iw
	goto p
h8:
	*(*int32)(unsafe.Add(a, uint32(ix)+108)) = eP + 1
	yi = *(*int32)(unsafe.Add(a, uint32(ix)+104))
	cP = yi + eP*20
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = iy
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = gs
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = gq
	*(*uint16)(unsafe.Add(a, uint32(cP)+2)) = uint16(iy)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(gp)
	*(*uint8)(unsafe.Add(a, uint32(cP)+1)) = uint8(iy)
	iz = eP
	goto p
cT:
	by = nt
	goto cU
cV:
	nu = yu
	goto cW
cX:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(o == 25) != 0 {
		goto id
	}
ie:
	yy = m.G1
	if yy == 0 {
		cc = k
		goto d
	}
	goto cY
id:
	m.StepsLeft = c - 1
	Fn2462(m, gt, e, h, d, eQ, a3, i)
	a = m.M
	c = m.StepsLeft
	yx = m.G1
	if yx == 1 {
		t = gt
		u = h
		v = by
		w = b
		x = bM
		y = bx
		z = bN
		A = n
		B = eQ
		C = gu
		D = bO
		E = d
		F = a3
		G = e
		H = bP
		I = i
		J = g
		K = bQ
		L = j
		N = bR
		O = bS
		P = k
		Q = 25
		goto a
	}
	goto ie
cZ:
	gv = gt
	goto c0
c1:
	if gv != 0 {
		nA = gv
		nB = eQ
		eT = gu
		goto c8
	}
	yB = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	yC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eR = base.B2i32(nv < yC)
	cQ = yB
	dT = nv
	goto c2
c3:
	nw = yD
	goto c4
c5:
	yE = m.G1
	if base.B2i32(yE == 0)|base.B2i32(o == 26) != 0 {
		goto ig
	}
	iB = eR
ih:
	yH = m.G1
	if yH == 0 {
		aW = iB
		aX = h
		a4 = by
		af = b
		a5 = bM
		a6 = bx
		a7 = bN
		as = n
		a8 = cQ
		a9 = dT
		ba = bO
		bb = d
		bc = a3
		bd = o
		be = e
		bf = bP
		bg = i
		bh = g
		bi = bQ
		bj = j
		bk = bR
		bl = bS
		am = k
		goto c
	}
	ny = iB
	goto c6
ig:
	nx = 0
	m.StepsLeft = c - 1
	yF = Fn1777(m, b, 12, cQ, nx, nx)
	a = m.M
	c = m.StepsLeft
	yG = m.G1
	if yG == 1 {
		t = eR
		u = h
		v = by
		w = b
		x = bM
		y = bx
		z = bN
		A = n
		B = cQ
		C = dT
		D = bO
		E = d
		F = a3
		G = e
		H = bP
		I = i
		J = g
		K = bQ
		L = j
		N = bR
		O = bS
		P = k
		Q = 26
		goto a
	}
	iB = yF
	goto ih
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dT + 1
	nz = dT * 20
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eS = nz + yJ
	*(*int32)(unsafe.Add(a, uint32(eS)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(eS)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(eS))) = 12
	aW = nz
	aX = h
	a4 = by
	af = b
	a5 = bM
	a6 = bx
	a7 = bN
	as = n
	a8 = cQ
	a9 = eS
	ba = bO
	bb = d
	bc = a3
	bd = o
	be = e
	bf = bP
	bg = i
	bh = g
	bi = bQ
	bj = j
	bk = bR
	bl = bS
	am = k
	goto c
c9:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	yL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eU = base.B2i32(nC < yL)
	dU = nC
	goto da
db:
	nD = yM
	goto dc
dd:
	yN = m.G1
	if base.B2i32(yN == 0)|base.B2i32(o == 27) != 0 {
		goto ii
	}
	iC = eU
ij:
	yQ = m.G1
	if yQ == 0 {
		aW = iC
		aX = h
		a4 = by
		af = b
		a5 = bM
		a6 = bx
		a7 = bN
		as = n
		a8 = dU
		a9 = eT
		ba = bO
		bb = d
		bc = a3
		bd = o
		be = e
		bf = bP
		bg = i
		bh = g
		bi = bQ
		bj = j
		bk = bR
		bl = bS
		am = k
		goto c
	}
	nE = iC
	goto de
ii:
	m.StepsLeft = c - 1
	yO = Fn1777(m, b, 85, d, a3, 0)
	a = m.M
	c = m.StepsLeft
	yP = m.G1
	if yP == 1 {
		t = eU
		u = h
		v = by
		w = b
		x = bM
		y = bx
		z = bN
		A = n
		B = dU
		C = eT
		D = bO
		E = d
		F = a3
		G = e
		H = bP
		I = i
		J = g
		K = bQ
		L = j
		N = bR
		O = bS
		P = k
		Q = 27
		goto a
	}
	iC = yO
	goto ij
df:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dU + 1
	nF = dU * 20
	yS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dV = nF + yS
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(dV)+16)) = nG
	*(*int32)(unsafe.Add(a, uint32(dV)+12)) = nG
	*(*int32)(unsafe.Add(a, uint32(dV)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(dV))) = 85
	aW = nF
	aX = h
	a4 = by
	af = b
	a5 = bM
	a6 = bx
	a7 = bN
	as = n
	a8 = dV
	a9 = eT
	ba = bO
	bb = d
	bc = a3
	bd = o
	be = e
	bf = bP
	bg = i
	bh = g
	bi = bQ
	bj = j
	bk = bR
	bl = bS
	am = k
	goto c
dh:
	nO = *(*int32)(unsafe.Add(a, uint32(iD)+24))
	gx = *(*int32)(unsafe.Add(a, uint32(nO)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+19)))
	if iE != 0 {
		goto ik
	}
	yV = *(*int32)(unsafe.Add(a, uint32(s)+48))
	nW = 1
	iG = yV + nW
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = iG
	nX = gx + 2
	if nX == nW {
		n4 = gw
		n5 = iG
		goto A
	}
	dW = nX
	nY = gw
	nZ = iG
il:
	n0 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if dW <= n0 {
		goto im
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = n2 + dW
	n3 = n2 + 1
in:
	iI = dW
	gy = n3
	iJ = nY
	iK = nZ
	iL = 0
B:
	cR = gx
	ac = iI
	Y = gy
	ap = iL
	gz = base.B2i32(ak != 4)
	iM = iJ
	cS = nO
	iN = 0
	ad = iK
	ai = gx + gy
	goto di
A:
	yW = *(*int32)(unsafe.Add(a, uint32(s)+48))
	iH = 1
	n6 = yW + iH
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = n6
	iI = iH
	gy = n6
	iJ = n4
	iK = n5
	iL = iH
	goto B
ik:
	nP = 1
	nQ = iE - nP
	*(*uint8)(unsafe.Add(a, uint32(s)+19)) = uint8(nQ)
	eW = nQ & 255
	nR = 2
	iF = *(*int32)(unsafe.Add(a, uint32(eW<<(uint(nR)%32)+s)+132))
	nS = gx + nR
	if nS != nP {
		dW = nS
		nY = eW
		nZ = iF
		goto il
	}
	if eW == 0 {
		n4 = eW
		n5 = iF
		goto A
	}
	nT = 2
	nU = iE - nT
	*(*uint8)(unsafe.Add(a, uint32(s)+19)) = uint8(nU)
	yU = *(*int32)(unsafe.Add(a, uint32(nU&255<<(uint(nT)%32)+s)+132))
	nV = 1
	iI = nV
	gy = yU
	iJ = eW
	iK = iF
	iL = nV
	goto B
im:
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = n0 - dW
	n1 = *(*int32)(unsafe.Add(a, uint32(s)+36))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = n1 + dW
	n3 = n1
	goto in
dj:
	if gz != 0 {
		iT = gz
		iU = iM
		iV = eV
		al = iN
		goto s
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l)+108))
	yY = *(*int32)(unsafe.Add(a, uint32(l)+112))
	eX = base.B2i32(n7 < yY)
	dX = ab + 1
	gA = n7
	goto dk
dl:
	n8 = yZ
	goto dm
dn:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(ax == 28) != 0 {
		goto io
	}
	iS = gA
ip:
	zI = m.G1
	if zI == 0 {
		iT = eX
		iU = dX
		iV = eV
		al = iS
		goto s
	}
	gI = iS
	goto do
io:
	gB = 0
	y1 = m.G1
	if y1 == 2 {
		goto iq
	}
	bU = l
	gC = 28
	gD = dX
	gE = gB
	gF = bq
	iO = bT
	n9 = gB
ir:
	zd = m.G1
	if zd == 2 {
		goto is
	}
	oa = gB
it:
	zk = m.G1
	zl = m.G1
	if zl != 0 {
		goto iu
	}
	ob = *(*int32)(unsafe.Add(a, uint32(bU)+108))
	zm = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	gG = ob
	oc = base.B2i32(ob < zm)
iv:
	if oc != 0 {
		goto iw
	}
	od = 1
ix:
	if od != 0 {
		goto iy
	}
	gH = gG
iz:
	zr = m.G1
	if zr == 0 {
		goto iA
	}
iB:
	iR = gH
iC:
	zt = m.G1
	if zt == 0 {
		goto iD
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	zH = m.G1
	if zH == 1 {
		t = s
		u = av
		v = cR
		w = l
		x = ac
		y = Y
		z = ap
		A = aw
		B = eX
		C = dX
		D = cS
		E = bq
		F = bT
		G = ay
		H = eV
		I = gA
		J = ab
		K = ad
		L = ak
		N = ai
		O = az
		P = aA
		Q = 28
		goto a
	}
	iS = og
	goto ip
iq:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 28
	y5 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(y5)))
	y6 = *(*int32)(unsafe.Add(a, uint32(cT)))
	y7 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	y9 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	za = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	zb = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	zc = *(*int32)(unsafe.Add(a, uint32(cT)+24))
	bU = y6
	gC = y7
	gD = y8
	gE = y9
	gF = za
	iO = zb
	n9 = zc
	goto ir
iE:
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = 0
	zA = m.G2
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = zC + 4
	zD = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bU
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = gC
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = gD
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = gE
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = gF
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = iO
	*(*int32)(unsafe.Add(a, uint32(cV)+24)) = gG
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG + 28
	og = 0
	goto C
is:
	ze = m.G2
	zf = m.G2
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	*(*int32)(unsafe.Add(a, uint32(ze))) = zg - 4
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	oa = zj
	goto it
iu:
	gG = n9
	oc = gB
	goto iv
iw:
	od = zk
	goto ix
iy:
	zn = m.G1
	oe = 0
	if base.B2i32(zn == oe)|base.B2i32(oa == oe) != 0 {
		goto iF
	}
	iP = gG
iG:
	zq = m.G1
	if zq == 0 {
		iR = iP
		goto iC
	}
	gH = iP
	goto iz
iF:
	m.StepsLeft = c - 1
	zo = Fn1777(m, bU, gC, gD, gE, gF)
	a = m.M
	c = m.StepsLeft
	zp = m.G1
	if zp == 1 {
		goto iE
	}
	iP = zo
	goto iG
iA:
	*(*int32)(unsafe.Add(a, uint32(bU)+108)) = gH + 1
	zs = *(*int32)(unsafe.Add(a, uint32(bU)+104))
	cU = zs + gH*20
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = iQ
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = gE
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = gD
	*(*uint16)(unsafe.Add(a, uint32(cU)+2)) = uint16(iQ)
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(gC)
	*(*uint8)(unsafe.Add(a, uint32(cU)+1)) = uint8(iQ)
	goto iB
iD:
	zu = *(*int32)(unsafe.Add(a, uint32(bU)))
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(zu)+83)))
	if zv == 0 {
		goto iH
	}
iI:
	og = iR
	goto C
iH:
	zw = *(*int32)(unsafe.Add(a, uint32(bU)+104))
	of = zw + iR*20
	*(*int32)(unsafe.Add(a, uint32(of)+16)) = iO
	zx = 253
	*(*uint8)(unsafe.Add(a, uint32(of)+1)) = uint8(zx)
	goto iI
dp:
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = gI + 1
	oh = *(*int32)(unsafe.Add(a, uint32(l)+104))
	dY = oh + gI*20
	*(*int32)(unsafe.Add(a, uint32(dY)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(dY))) = 64796
	oi = dY
	oj = oh
	goto dq
dr:
	ok = *(*int32)(unsafe.Add(a, uint32(l)+108))
	zL = *(*int32)(unsafe.Add(a, uint32(l)+112))
	bV = ai + 1
	gJ = ok
	eY = base.B2i32(ok < zL)
	goto ds
dt:
	ol = zM
	goto du
dv:
	zN = m.G1
	if base.B2i32(zN == 0)|base.B2i32(ax == 29) != 0 {
		goto iJ
	}
	iW = gJ
iK:
	zQ = m.G1
	if zQ == 0 {
		op = iW
		iX = eY
		goto dz
	}
	gK = iW
	goto dw
iJ:
	m.StepsLeft = c - 1
	zO = Fn1777(m, l, 98, bq, bT, bV)
	a = m.M
	c = m.StepsLeft
	zP = m.G1
	if zP == 1 {
		t = s
		u = av
		v = cR
		w = l
		x = ac
		y = Y
		z = ap
		A = aw
		B = bV
		C = gJ
		D = cS
		E = bq
		F = bT
		G = ay
		H = eY
		I = al
		J = ab
		K = ad
		L = ak
		N = ai
		O = az
		P = aA
		Q = 29
		goto a
	}
	iW = zO
	goto iK
dx:
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = gK + 1
	om = *(*int32)(unsafe.Add(a, uint32(l)+104))
	dZ = om + gK*20
	*(*int32)(unsafe.Add(a, uint32(dZ)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(dZ)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 98
	on = dZ
	oo = om
	goto dy
dA:
	gL = op
	goto dB
dC:
	if gL != 0 {
		i1 = bV
		gN = gL
		gO = bT
		gP = iX
		goto t
	}
	oq = *(*int32)(unsafe.Add(a, uint32(l)+108))
	zU = *(*int32)(unsafe.Add(a, uint32(l)+112))
	d0 = oq
	d1 = ab + 1
	eZ = base.B2i32(oq < zU)
	goto dD
dE:
	or = zV
	goto dF
dG:
	zW = m.G1
	if base.B2i32(zW == 0)|base.B2i32(ax == 30) != 0 {
		goto iL
	}
	iY = bV
iM:
	zZ = m.G1
	if zZ == 0 {
		ow = iY
		ox = d0
		i0 = eZ
		goto dK
	}
	iZ = iY
	goto dH
iL:
	m.StepsLeft = c - 1
	zX = Fn1777(m, l, 140, d1, bV, 0)
	a = m.M
	c = m.StepsLeft
	zY = m.G1
	if zY == 1 {
		t = s
		u = av
		v = cR
		w = l
		x = ac
		y = Y
		z = ap
		A = aw
		B = bV
		C = d0
		D = cS
		E = bq
		F = d1
		G = ay
		H = eZ
		I = al
		J = ab
		K = ad
		L = ak
		N = ai
		O = az
		P = aA
		Q = 30
		goto a
	}
	iY = zX
	goto iM
dI:
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = d0 + 1
	os = *(*int32)(unsafe.Add(a, uint32(l)+104))
	d2 = os + d0*20
	ot = 0
	*(*int32)(unsafe.Add(a, uint32(d2)+16)) = ot
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = ot
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = iZ
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(d2))) = 140
	ou = d2
	ov = os
	goto dJ
dL:
	gM = *(*int32)(unsafe.Add(a, uint32(l)+108))
	z2 = base.B2i32(gM <= 0)
	if gM <= 0 {
		i1 = gM
		gN = z2
		gO = d1
		gP = i0
		goto t
	}
	oy = *(*int32)(unsafe.Add(a, uint32(l)+104))
	oz = oy + gM*20 - 18
	z3 = 16
	*(*uint16)(unsafe.Add(a, uint32(oz))) = uint16(z3)
	oA = oz
	oB = oy
	goto dM
dN:
	gQ = i1
	goto dO
dP:
	if gQ != 0 {
		oU = cR
		oV = gQ
		d7 = gN
		bW = cS
		bX = bq
		bY = gO
		bZ = gP
		goto d3
	}
	oC = cS + 20
	oD = Y
	gR = bq - 1
	goto dQ
dS:
	z7 = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	oH = *(*int32)(unsafe.Add(a, uint32(l)+108))
	z8 = *(*int32)(unsafe.Add(a, uint32(l)+112))
	d4 = oH
	d5 = z7 + gR
	e1 = base.B2i32(oH < z8)
	goto dT
dU:
	oI = z9
	goto dV
dW:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(ax == 31) != 0 {
		goto iN
	}
	i2 = e1
iO:
	Ad = m.G1
	if Ad == 0 {
		i3 = d4
		i4 = i2
		goto d0
	}
	oJ = i2
	goto dX
iN:
	m.StepsLeft = c - 1
	Ab = Fn1777(m, l, 82, d5, d3, 0)
	a = m.M
	c = m.StepsLeft
	Ac = m.G1
	if Ac == 1 {
		t = s
		u = av
		v = gS
		w = l
		x = ac
		y = Y
		z = ap
		A = aw
		B = e0
		C = d3
		D = d4
		E = gR
		F = d5
		G = ay
		H = e1
		I = al
		J = ab
		K = ad
		L = ak
		N = ai
		O = az
		P = aA
		Q = 31
		goto a
	}
	i2 = Ab
	goto iO
dY:
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = d4 + 1
	oK = d4 * 20
	Af = *(*int32)(unsafe.Add(a, uint32(l)+104))
	d6 = oK + Af
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(d6)+16)) = oL
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = oL
	*(*int32)(unsafe.Add(a, uint32(d6)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(d6))) = 82
	oM = d6
	oN = oK
	goto dZ
d1:
	oO = e0 + 16
	oP = 1
	oQ = d3 + oP
	i5 = gS - oP
	if i5 != 0 {
		gS = i5
		e0 = oO
		d3 = oQ
		oE = i3
		oF = d5
		oG = i4
		goto dR
	}
	oR = i5
	oS = oO
	oT = oQ
	goto d2
d4:
	oW = *(*int32)(unsafe.Add(a, uint32(l)+108))
	Ai = *(*int32)(unsafe.Add(a, uint32(l)+112))
	e2 = base.B2i32(oW < Ai)
	d8 = oW
	goto d5
d6:
	oX = Aj
	goto d7
d8:
	Ak = m.G1
	if base.B2i32(Ak == 0)|base.B2i32(ax == 32) != 0 {
		goto iP
	}
	i6 = e2
iQ:
	An = m.G1
	if An == 0 {
		o3 = i6
		o4 = d8
		goto ec
	}
	oY = i6
	goto d9
iP:
	m.StepsLeft = c - 1
	Al = Fn1777(m, l, 127, ab, ai, 0)
	a = m.M
	c = m.StepsLeft
	Am = m.G1
	if Am == 1 {
		t = s
		u = av
		v = e2
		w = l
		x = ac
		y = Y
		z = ap
		A = aw
		B = d8
		C = d7
		D = bW
		E = bX
		F = bY
		G = ay
		H = bZ
		I = al
		J = ab
		K = ad
		L = ak
		N = ai
		O = az
		P = aA
		Q = 32
		goto a
	}
	i6 = Al
	goto iQ
ea:
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = d8 + 1
	oZ = d8 * 20
	Ap = *(*int32)(unsafe.Add(a, uint32(l)+104))
	d9 = oZ + Ap
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(d9)+16)) = o0
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = o0
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d9))) = 127
	o1 = oZ
	o2 = d9
	goto eb
ed:
	o5 = *(*int32)(unsafe.Add(a, uint32(l)+108))
	Ar = *(*int32)(unsafe.Add(a, uint32(l)+112))
	e3 = base.B2i32(o5 < Ar)
	ea = o5
	goto ee
ef:
	o6 = As
	goto eg
eh:
	At = m.G1
	if base.B2i32(At == 0)|base.B2i32(ax == 33) != 0 {
		goto iR
	}
	i7 = e3
iS:
	Aw = m.G1
	if Aw == 0 {
		cb = i7
		pb = ea
		goto el
	}
	o7 = i7
	goto ei
iR:
	m.StepsLeft = c - 1
	Au = Fn1777(m, l, 98, Y, ac, ad)
	a = m.M
	c = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		t = s
		u = av
		v = e3
		w = l
		x = ac
		y = Y
		z = ap
		A = aw
		B = ea
		C = d7
		D = bW
		E = bX
		F = bY
		G = ay
		H = bZ
		I = al
		J = ab
		K = ad
		L = ak
		N = ai
		O = az
		P = aA
		Q = 33
		goto a
	}
	i7 = Au
	goto iS
ej:
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = ea + 1
	o8 = ea * 20
	Ay = *(*int32)(unsafe.Add(a, uint32(l)+104))
	eb = o8 + Ay
	*(*int32)(unsafe.Add(a, uint32(eb)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(eb))) = 98
	o9 = o8
	pa = eb
	goto ek
em:
	ec = pb
	pd = cb
	goto en
eo:
	pe = Az
	goto ep
eq:
	AC = m.G1
	if base.B2i32(AC == 0)|base.B2i32(ax == 34) != 0 {
		goto iT
	}
iU:
	Bk = m.G1
	if Bk == 0 {
		jc = ec
		goto eu
	}
	goto er
iT:
	i8 = 0
	AD = m.G1
	if AD == 2 {
		goto iV
	}
	b0 = l
	gT = 140
	gU = ab
	gV = ad
	gW = Y
	i9 = ac
	pf = i8
iW:
	AP = m.G1
	if AP == 2 {
		goto iX
	}
	pg = i8
iY:
	AW = m.G1
	AX = m.G1
	if AX != 0 {
		goto iZ
	}
	ph = *(*int32)(unsafe.Add(a, uint32(b0)+108))
	AY = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	gX = ph
	pi = base.B2i32(ph < AY)
i0:
	if pi != 0 {
		goto i1
	}
	pj = 1
i2:
	if pj != 0 {
		goto i3
	}
	gY = gX
i4:
	A3 = m.G1
	if A3 == 0 {
		goto i5
	}
i6:
	pl = gY
i7:
	A5 = m.G1
	if A5 == 0 {
		goto i8
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Bj = m.G1
	if Bj == 1 {
		t = s
		u = av
		v = cb
		w = l
		x = ac
		y = Y
		z = ap
		A = aw
		B = ec
		C = d7
		D = bW
		E = bX
		F = bY
		G = ay
		H = bZ
		I = al
		J = ab
		K = ad
		L = ak
		N = ai
		O = az
		P = aA
		Q = 34
		goto a
	}
	goto iU
iV:
	AE = m.G2
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = AG - 28
	AH = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(AH)))
	AI = *(*int32)(unsafe.Add(a, uint32(cW)))
	AJ = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	AK = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	AL = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	AM = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	AN = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	AO = *(*int32)(unsafe.Add(a, uint32(cW)+24))
	b0 = AI
	gT = AJ
	gU = AK
	gV = AL
	gW = AM
	i9 = AN
	pf = AO
	goto iW
i9:
	Ba = m.G2
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = 0
	Bc = m.G2
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = Be + 4
	Bf = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(Bf)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = b0
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = gU
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = gV
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = gW
	*(*int32)(unsafe.Add(a, uint32(cY)+20)) = i9
	*(*int32)(unsafe.Add(a, uint32(cY)+24)) = gX
	Bg = m.G2
	Bh = m.G2
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	*(*int32)(unsafe.Add(a, uint32(Bg))) = Bi + 28
	goto D
iX:
	AQ = m.G2
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = AS - 4
	AT = m.G2
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	pg = AV
	goto iY
iZ:
	gX = pf
	pi = i8
	goto i0
i1:
	pj = AW
	goto i2
i3:
	AZ = m.G1
	pk = 0
	if base.B2i32(AZ == pk)|base.B2i32(pg == pk) != 0 {
		goto ja
	}
	ja = gX
jb:
	A2 = m.G1
	if A2 == 0 {
		pl = ja
		goto i7
	}
	gY = ja
	goto i4
ja:
	m.StepsLeft = c - 1
	A0 = Fn1777(m, b0, gT, gU, gV, gW)
	a = m.M
	c = m.StepsLeft
	A1 = m.G1
	if A1 == 1 {
		goto i9
	}
	ja = A0
	goto jb
i5:
	*(*int32)(unsafe.Add(a, uint32(b0)+108)) = gY + 1
	A4 = *(*int32)(unsafe.Add(a, uint32(b0)+104))
	cX = A4 + gY*20
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(cX)+16)) = jb
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = gW
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = gV
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = gU
	*(*uint16)(unsafe.Add(a, uint32(cX)+2)) = uint16(jb)
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(gT)
	*(*uint8)(unsafe.Add(a, uint32(cX)+1)) = uint8(jb)
	goto i6
i8:
	A6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(A6)+83)))
	if A7 == 0 {
		goto jc
	}
jd:
	goto D
jc:
	A8 = *(*int32)(unsafe.Add(a, uint32(b0)+104))
	pm = A8 + pl*20
	*(*int32)(unsafe.Add(a, uint32(pm)+16)) = i9
	A9 = 253
	*(*uint8)(unsafe.Add(a, uint32(pm)+1)) = uint8(A9)
	goto jd
es:
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = ec + 1
	Bm = *(*int32)(unsafe.Add(a, uint32(l)+104))
	ed = Bm + ec*20
	*(*int32)(unsafe.Add(a, uint32(ed)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ed))) = 64908
	pn = ed
	goto et
ev:
	if al != 0 {
		goto je
	}
	pp = jc
	ee = d7
jf:
	if ad == 0 {
		e5 = pp
		goto E
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+19)))
	if 7 < uint32(e4) {
		e5 = e4
		goto E
	}
	Br = e4 + 1
	*(*uint8)(unsafe.Add(a, uint32(s)+19)) = uint8(Br)
	*(*int32)(unsafe.Add(a, uint32(e4<<2+s)+132)) = ad
	e5 = e4
E:
	if ap != 0 {
		goto jg
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if ac <= Bt {
		aB = s
		aC = av
		aD = cb
		aE = l
		aF = ac
		aG = Y
		aH = ap
		aI = aw
		aJ = e5
		aK = ee
		aL = bW
		aM = bX
		aN = bY
		aO = ax
		aq = ay
		aP = bZ
		aQ = al
		aR = ab
		aS = ad
		aT = ak
		aU = ai
		aV = az
		ar = aA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = ac
	pr = e5
	ps = ee
	goto ew
je:
	po = *(*int32)(unsafe.Add(a, uint32(l)+108))
	Bo = *(*int32)(unsafe.Add(a, uint32(l)))
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(Bo)+83)))
	if Bp == 0 {
		goto jh
	}
	jd = 18703480
ji:
	*(*int32)(unsafe.Add(a, uint32(jd)+8)) = po
	pp = jd
	ee = po
	goto jf
jh:
	Bq = *(*int32)(unsafe.Add(a, uint32(l)+104))
	jd = Bq + al*20
	goto ji
jg:
	if Y == 0 {
		aB = s
		aC = av
		aD = cb
		aE = l
		aF = ac
		aG = Y
		aH = ap
		aI = aw
		aJ = e5
		aK = ee
		aL = bW
		aM = bX
		aN = bY
		aO = ax
		aq = ay
		aP = bZ
		aQ = al
		aR = ab
		aS = ad
		aT = ak
		aU = ai
		aV = az
		ar = aA
		goto b
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+19)))
	if 7 < uint32(e6) {
		aB = s
		aC = av
		aD = cb
		aE = l
		aF = ac
		aG = Y
		aH = ap
		aI = aw
		aJ = e6
		aK = ee
		aL = bW
		aM = bX
		aN = bY
		aO = ax
		aq = ay
		aP = bZ
		aQ = al
		aR = ab
		aS = ad
		aT = ak
		aU = ai
		aV = az
		ar = aA
		goto b
	}
	Bs = e6 + 1
	*(*uint8)(unsafe.Add(a, uint32(s)+19)) = uint8(Bs)
	pq = e6<<2 + s
	*(*int32)(unsafe.Add(a, uint32(pq)+132)) = Y
	aB = pq
	aC = av
	aD = cb
	aE = l
	aF = ac
	aG = Y
	aH = ap
	aI = aw
	aJ = e6
	aK = ee
	aL = bW
	aM = bX
	aN = bY
	aO = ax
	aq = ay
	aP = bZ
	aQ = al
	aR = ab
	aS = ad
	aT = ak
	aU = ai
	aV = az
	ar = aA
	goto b
ex:
	pt = Bu
	goto ey
ez:
	gZ = a8
	g0 = a9
	pw = aW
	goto eA
eB:
	px = Bv
	goto eC
eD:
	By = m.G1
	if base.B2i32(By == 0)|base.B2i32(bd == 35) != 0 {
		goto jj
	}
jk:
	BB = m.G1
	if BB == 0 {
		cc = am
		goto d
	}
	goto eE
jj:
	m.StepsLeft = c - 1
	Bz = Fn1777(m, af, 62, gZ, as, 0)
	a = m.M
	c = m.StepsLeft
	BA = m.G1
	if BA == 1 {
		t = aW
		u = aX
		v = a4
		w = af
		x = a5
		y = a6
		z = a7
		A = as
		B = gZ
		C = g0
		D = ba
		E = bb
		F = bc
		G = be
		H = bf
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = am
		Q = 35
		goto a
	}
	goto jk
eF:
	*(*int32)(unsafe.Add(a, uint32(af)+108)) = g0 + 1
	BD = *(*int32)(unsafe.Add(a, uint32(af)+104))
	e7 = BD + g0*20
	py = 0
	*(*int32)(unsafe.Add(a, uint32(e7)+16)) = py
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = py
	*(*int32)(unsafe.Add(a, uint32(e7)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = gZ
	*(*int32)(unsafe.Add(a, uint32(e7))) = 62
	goto eG
eH:
	m.G0 = cc + 16
	goto eI
}
func Fn5361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, mX, mY, mZ, m0, m1, aa, m2, m3, m4, m5, m6, m7, m8, m9, na int32
	var nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, hZ, dG int32
	var dH, h0, h1, h2, h3, aU, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, np, nq, nr, ns, nt, nu, nv, ik, nw, nx, bc int32
	var bd, il, cP, aK, dI, cQ, aL, im, ny, cR, dJ, nz, in, dK, dL, cS int32
	var cc, cT, fA, io, fB, fC, dM, dN, dO, ip, dP, fD, iq, fE, fF, fG int32
	var fH, dQ, nA, ir, dR, fI, dS, dT, nB, dU, fJ, is, nC, it, iu, cU int32
	var cV, cW, cX, cY, cZ, nD, iv, iw, ix, iy, iz, fK, fL, iA, iB, iC int32
	var iD, iE, iF, iG, nE, dV, iH, iI, iJ, iK, iL, iM, d, e, K, H int32
	var I, J, g, h, iN, ae, aE, c, aq, av, c0, O, iO, f, aF, iP int32
	var T, L, iQ, cd, nF, iR, iS, iT, nG, aP, aQ, ce, aV, nH, nI, iU int32
	var nJ, iV, dW, dX, nK, iW, fM, iX, nL, c1, iY, dY, dZ, nM, iZ, nN int32
	var i0, i1, d0, d1, c2, fN, fO, be, aW, bf, aX, nO, i2, nP, nQ, nR int32
	var nS, nT, nU, nV, d2, nW, nX, nY, nZ, n0, n1, n2, n3, i3, i4, n4 int32
	var n5, i5, n6, n7, n8, n9, oa, ob, i6, oc, od, oe, of, og, i7, oh int32
	var d3, oi, fP, i8, i9, ja, cf, jb, bS, oj, ok, jc, ol, c3, d4, om int32
	var on, jd, oo, fQ, op, oq, d5, or, os, ot, fR, ou, ov, cg, d6, ow int32
	var je, fS, ox, oy, oz, oA, oB, c4, oC, oD, oE, oF, oG, aM, fT, c5 int32
	var jf, jg, oH, oI, oJ, oK, oL, oM, oN, fU, oO, jh, ji, jj, oP, jk int32
	var fV, d7, oQ, jl, oR, oS, fW, oT, jm, oU, oV, jn, jo, jp, jq, oW int32
	var oX, oY, oZ, o0, o1, c6, o2, o3, o4, fX, o5, d8, o6, jr, fY, fZ int32
	var f0, o7, bT, ch, ci, cj, ck, cl, cm, cn, o8, c7, o9, pa, pb, co int32
	var d9, js, jt, ea, eb, ju, ec, ed, pc, pd, ee, ef, eg, pe, pf, pg int32
	var ph, eh, ei, pi, pj, jv, aY, jw, aN, c8, aZ, a0, a1, a2, pk, ej int32
	var c9, ek, pl, f1, f2, f3, pm, pn, jx, jy, jz, da, el, em, en, po int32
	var jA, pp, pq, f4, pr, f5, jB, f6, bg, f7, ps, eo, pt, jC, pu, pv int32
	var cp, pw, f8, f9, jD, ga, a3, gb, px, jE, py, pz, bU, pA, jF, gc int32
	var pB, pC, db, cq, dc, pD, jG, pE, jH, jI, pF, pG, gd, pH, ep, pI int32
	var jJ, jK, pJ, pK, jL, bV, ge, gf, gg, eq, pL, gh, jM, jN, ay, S int32
	var jO, dd, bW, U, de, df, V, at, W, pM, er, pN, es, pO, gi, gj int32
	var gk, pP, pQ, jP, jQ, jR, dg, et, eu, ev, pR, jS, pS, pT, gl, pU int32
	var jT, gm, dh, gn, gp, pV, ew, pW, jU, pX, pY, cr, pZ, gq, gr, jV int32
	var gs, a4, gt, p0, jW, p1, p2, aR, p3, jX, gu, p4, p5, cs, di, dj int32
	var p6, jY, p7, jZ, j0, p8, p9, gv, qa, ex, qb, j1, j2, qc, qd, j3 int32
	var gw, gx, ct, gy, gz, qe, j4, gA, j5, j6, j7, j8, j9, ka, kb, X int32
	var kc, gB, gC, bX, qf, kd, ey, az, qg, a5, qh, ez, qi, ke, gD, qj int32
	var kf, bY, qk, kg, eA, eB, eC, eD, ql, kh, qm, qn, cu, qo, gE, gF int32
	var eE, ki, kj, eF, eG, qp, dk, qq, kk, kl, km, kn, bh, gG, cv, cw int32
	var cx, qr, eH, qs, qt, qu, ko, qv, eI, qw, qx, qy, eJ, kp, cy, eK int32
	var dl, qz, qA, a6, eL, aG, dm, aH, qB, eM, qC, kq, qD, qE, bZ, qF int32
	var gH, gI, eN, ah, eO, qG, dn, qH, kr, qI, qJ, gJ, qK, gK, gL, qL int32
	var ks, qM, qN, kt, ku, aI, qO, gM, b0, a7, qP, kv, qQ, kw, qR, qS int32
	var cz, qT, gN, kx, b1, qU, ky, qV, qW, qX, qY, qZ, do, gO, b2, q0 int32
	var eP, q1, eQ, eR, q2, kz, kA, q3, q4, cA, q5, gP, gQ, kB, kC, q6 int32
	var eS, eT, q7, kD, kE, q8, q9, cB, ra, gR, eU, gS, eV, dp, dq, dr int32
	var ds, rb, eW, rc, kF, rd, re, cC, rf, gT, gU, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, kR, rg, rh, kS, P, Q, af, ai, aj, ak int32
	var Y, al, dt, kT, am, N, ax, ar, kU, an, gV, R, gW, ag, aw, ao int32
	var ap, ad, ri, kV, rj, gX, rk, gY, eX, rl, eY, rm, rn, ro, rp, rq int32
	var eZ, rr, rs, rt, ru, e0, cD, kW, kX, rv, rw, rx, ry, rz, rA, rB int32
	var gZ, rC, rD, kY, e1, e2, rE, kZ, rF, rG, bi, rH, k0, k1, rI, rJ int32
	var k2, g0, g1, rK, rL, k3, rM, rN, rO, rP, k4, k5, k6, k7, rQ, rR int32
	var rS, rT, rU, rV, e3, rW, rX, rY, k8, rZ, Z, r0, e4, g2, k9, r1 int32
	var la, r2, lb, lc, ld, aS, g3, aJ, as, r3, r4, r5, e5, r6, le, r7 int32
	var g4, g5, r8, r9, du, sa, sb, sc, sd, se, sf, sg, sh, e6, si, sj int32
	var sk, sl, sm, sn, so, sp, lf, sq, sr, ss, st, su, sv, sw, lg, sx int32
	var sy, sz, sA, sB, lh, sC, g6, sD, sE, li, sF, dv, sG, lj, sH, sI int32
	var g7, sJ, g8, lk, sK, e7, sL, g9, ha, hb, sM, sN, ll, lm, ln, hc int32
	var e8, dw, e9, sO, lo, sP, sQ, hd, sR, he, hf, lp, hg, sS, fa, sT int32
	var lq, sU, sV, cE, sW, hh, hi, lr, a8, hj, hk, sX, ls, sY, sZ, b3 int32
	var s0, lt, hl, s1, s2, dx, cF, dy, s3, lu, s4, lv, lw, s5, s6, hm int32
	var s7, fb, s8, lx, ly, s9, ta, lz, cG, hn, ho, hp, tb, hq, hr, lA int32
	var lB, lC, lD, lE, hs, ht, hu, lF, a9, b4, tc, fc, td, lG, te, tf int32
	var cH, tg, hv, hw, lH, aT, hx, hy, th, lI, ti, tj, cI, tk, hz, b5 int32
	var fd, tl, lJ, tm, tn, ba, to, hA, cJ, b6, tp, fe, tq, lK, lL, tr int32
	var ts, hB, tt, hC, lM, tu, ff, tv, lN, lO, tw, tx, hD, ty, fg, dz int32
	var fh, fi, lP, fj, fk, tz, tA, fl, tB, lQ, tC, tD, tE, tF, tG, lR int32
	var tH, tI, b7, cK, tJ, tK, tL, tM, tN, tO, tP, lS, tQ, lT, tR, tS int32
	var lU, tT, tU, tV, tW, tX, tY, tZ, t0, lV, t1, t2, t3, lW, t4, hE int32
	var t5, fm, t6, lX, t7, t8, lY, b8, fn, fo, fp, fq, fr, fs, t9, hF int32
	var hG, lZ, l8, l9, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, ua, ma, mb, mc int32
	var md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, mu, mv, mw, mx, my, ub, mz, aA, aB, dA, bH, bI, bJ, aC, bK int32
	var cL, ft, bL, ac, b9, aO, bM, bN, bO, aD, hH, hI, bb, bP, bQ, bR int32
	var uc, fu, fv, mA, hJ, cM, cN, ud, fw, ue, hK, hL, hM, uf, ug, mB int32
	var mC, mD, mE, hN, hO, hP, hQ, uh, mF, ui, uj, dB, uk, mG, mH, mI int32
	var hR, hS, hT, ul, fx, um, mJ, un, uo, cO, up, hU, hV, mK, dC, ca int32
	var hW, uq, mL, ur, us, cb, ut, uu, mM, hX, uv, uw, dD, hY, mN, mO int32
	var ux, mP, mQ, uy, uz, dE, uA, mR, mS, fy, uB, mT, mU, uC, uD, fz int32
	var uE, mV, mW, dF, uF, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, uG, uH, uI int32
	var uJ, uK, uL, ab, uM, uN, uO int32
	_, _ = nB, rL
	au = 0
	mX = m.G1
	if mX == 2 {
		goto A
	}
	hZ = l0
	dG = l1
	dH = l2
	h0 = l3
	h1 = l4
	h2 = l5
	h3 = l6
	aU = l7
	h4 = au
	h5 = au
	h6 = au
	h7 = au
	h8 = au
	h9 = au
	ia = au
	ib = au
	ic = au
	id = au
	ie = au
	ig = au
	ih = au
	ii = au
	ij = au
B:
	np = m.G1
	if np == 2 {
		goto C
	}
	ik = au
D:
	nw = m.G1
	if nw == 0 {
		goto E
	}
	ix = dG
	iy = h4
	iz = h5
	fK = h6
	fL = h7
	iA = h8
	iB = h9
	iC = ib
	iD = ic
	iE = id
	iF = ie
	iG = ih
F:
	nE = m.G1
	if nE == 0 {
		goto G
	}
	iH = iz
	iI = fK
	iJ = iA
	iK = iB
	iL = ig
	iM = iG
H:
	d = hZ
	e = ix
	K = dH
	H = h0
	I = h1
	J = h2
	g = h3
	h = aU
	iN = iy
	ae = iH
	aE = iI
	c = fL
	aq = iJ
	av = iK
	c0 = ia
	O = ik
	iO = iC
	f = iD
	aF = iE
	iP = iF
	T = iL
	L = iM
	iQ = ii
	cd = ij
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = m.G1
	if nF == 0 {
		goto J
	}
	aP = iN
	aQ = iO
	ce = iP
	aV = iQ
K:
	nH = m.G1
	if nH == 0 {
		goto L
	}
M:
	nI = m.G1
	if nI == 0 {
		goto N
	}
	dW = c0
	dX = ce
O:
	nK = m.G1
	if nK == 0 {
		goto P
	}
	fO = dW
	be = aF
	aW = dX
	bf = aV
	aX = cd
Q:
	nO = m.G1
	i2 = 0
	if base.B2i32(nO == i2)|base.B2i32(O == i2) != 0 {
		goto R
	}
	d3 = aP
S:
	oi = m.G1
	if oi == 0 {
		goto T
	}
	i8 = ae
	i9 = fO
U:
	ja = d3
	cf = i8
	jb = i9
	bS = aQ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = m.G1
	if oj == 0 {
		goto W
	}
	c3 = ja
	d4 = jb
X:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(O == 1) != 0 {
		goto Y
	}
	fQ = d4
Z:
	op = m.G1
	if op == 0 {
		goto aa
	}
	d5 = fQ
ab:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(O == 2) != 0 {
		goto ac
	}
	fR = d5
ad:
	ou = m.G1
	if ou == 0 {
		goto ae
	}
	cg = c3
	d6 = fR
af:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(O == 3) != 0 {
		goto ag
	}
	d8 = d6
ah:
	o6 = m.G1
	if o6 == 0 {
		goto ai
	}
	fZ = cf
	f0 = bS
aj:
	o7 = m.G1
	if o7 == 0 {
		kG = cg
		kH = fZ
		kI = aE
		kJ = aq
		kK = av
		kL = d8
		kM = f0
		kN = be
		kO = aW
		kP = T
		kQ = bf
		kR = aX
		goto ak
	}
	bT = cg
	ch = fZ
	ci = d8
	cj = f0
	ck = be
	cl = aW
	cm = bf
	cn = aX
g:
	o8 = m.G1
	if o8 != 0 {
		goto al
	}
	c7 = c + 240
am:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(O == 4) != 0 {
		goto an
	}
ao:
	pb = m.G1
	if pb == 0 {
		jv = bT
		aY = ch
		jw = c7
		aN = ci
		c8 = cj
		aZ = ck
		a0 = cl
		a1 = cm
		a2 = cn
		goto ap
	}
	co = bT
	d9 = ch
	js = c7
	jt = ci
	ea = cj
	eb = ck
	ju = cl
	ec = cm
	ed = cn
aq:
	pc = m.G1
	if pc == 0 {
		goto ar
	}
	ee = js
	ef = jt
	eg = ju
as:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(O == 5) != 0 {
		goto at
	}
au:
	pg = m.G1
	if pg == 0 {
		goto av
	}
	eh = ee
	ei = eg
aw:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(O == 6) != 0 {
		goto ax
	}
ay:
	jv = co
	aY = d9
	jw = eh
	aN = ef
	c8 = ea
	aZ = eb
	a0 = ei
	a1 = ec
	a2 = ed
ap:
	pk = m.G1
	if pk == 0 {
		goto az
	}
	c9 = jv
	ek = jw
aA:
	pl = m.G1
	if pl == 0 {
		goto aB
	}
	da = ek
	el = aq
	em = av
	en = c8
aC:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(O == 7) != 0 {
		goto aD
	}
	f4 = c9
aE:
	pr = m.G1
	if pr == 0 {
		bV = f4
		ge = da
		gf = el
		gg = em
		eq = en
		goto m
	}
	f5 = f4
	jB = da
	f6 = el
	bg = em
	f7 = en
aF:
	ps = m.G1
	if ps == 0 {
		goto aG
	}
	eo = jB
aH:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(O == 8) != 0 {
		goto aI
	}
	cp = f5
aJ:
	pw = m.G1
	if pw == 0 {
		goto aK
	}
	ga = eo
	a3 = f6
	gb = f7
aL:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(O == 9) != 0 {
		goto aM
	}
	bU = cp
aN:
	pA = m.G1
	if pA == 0 {
		goto aO
	}
	db = bU
	cq = ga
	dc = gb
aP:
	pD = m.G1
	if cq != 0 {
		goto aQ
	}
	jG = 1
aR:
	if jG != 0 {
		goto aS
	}
	ep = db
aT:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(O == 11) != 0 {
		goto aU
	}
	jL = ep
aV:
	bV = jL
	ge = cq
	gf = a3
	gg = bg
	eq = dc
m:
	pL = m.G1
	if pL == 0 {
		goto aW
	}
	ay = bV
	S = aY
	jO = ge
	dd = gf
	bW = gg
	U = aN
	de = eq
	df = aZ
	V = a0
	at = a1
	W = a2
aX:
	pM = m.G1
	if pM != 0 {
		goto aY
	}
	er = base.B2i32(bW == 0)
aZ:
	pN = m.G1
	if pN == 0 {
		goto a0
	}
	es = er
a1:
	pO = m.G1
	if pO == 0 {
		goto a2
	}
	dg = es
	et = dd
	eu = de
	ev = df
a3:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(O == 12) != 0 {
		goto a4
	}
	gl = bW
a5:
	pU = m.G1
	if pU == 0 {
		gw = dg
		gx = et
		ct = gl
		gy = eu
		gz = ev
		goto n
	}
	jT = dg
	gm = et
	dh = gl
	gn = eu
	gp = ev
a6:
	pV = m.G1
	if pV == 0 {
		goto a7
	}
	ew = jT
a8:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(O == 13) != 0 {
		goto a9
	}
	cr = gm
ba:
	pZ = m.G1
	if pZ == 0 {
		goto bb
	}
	gs = ew
	a4 = gn
	gt = gp
bc:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(O == 14) != 0 {
		goto bd
	}
	aR = cr
be:
	p3 = m.G1
	if p3 == 0 {
		goto bf
	}
	cs = gs
	di = dh
	dj = gt
bg:
	p6 = m.G1
	if cs != 0 {
		goto bh
	}
	jY = 1
bi:
	if jY != 0 {
		goto bj
	}
	ex = di
bk:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(O == 16) != 0 {
		goto bl
	}
	j3 = ex
bm:
	gw = cs
	gx = aR
	ct = j3
	gy = a4
	gz = dj
n:
	qe = m.G1
	if qe == 0 {
		goto bn
	}
	j7 = gw
	j8 = gx
	j9 = gy
	ka = T
bo:
	kb = j7
	X = j8
	kc = ct
	gB = j9
	gC = gz
	bX = ka
bp:
	qf = m.G1
	if qf == 0 {
		goto bq
	}
	ey = kb
	az = kc
br:
	qg = m.G1
	if qg == 0 {
		goto bs
	}
	eA = ey
	eB = gB
	eC = gC
	eD = bX
bt:
	ql = m.G1
	if base.B2i32(ql == 0)|base.B2i32(O == 17) != 0 {
		goto bu
	}
	cu = ay
bv:
	qo = m.G1
	if qo == 0 {
		goto bw
	}
	eE = cu
	ki = eA
	kj = eB
	eF = eC
	eG = eD
bx:
	qp = m.G1
	if qp == 0 {
		goto by
	}
	km = ki
	kn = kj
bz:
	bh = eE
	gG = km
	cv = kn
	cw = eF
	cx = eG
bA:
	qr = m.G1
	if qr == 0 {
		goto bB
	}
	eH = gG
bC:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(O == 18) != 0 {
		goto bD
	}
bE:
	qu = m.G1
	if qu == 0 {
		bj = d
		bk = e
		bl = K
		bm = H
		bn = I
		bo = J
		bp = g
		bq = h
		br = bh
		bs = S
		bt = eH
		bu = c
		bv = X
		bw = az
		bx = U
		by = O
		bz = cv
		bA = f
		bB = cw
		bC = V
		bD = cx
		bE = L
		bF = at
		bG = W
		goto b
	}
	ko = eH
bF:
	qv = m.G1
	if qv != 0 {
		goto bG
	}
	eI = 0
bH:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(O == 19) != 0 {
		goto bI
	}
bJ:
	qy = m.G1
	if qy == 0 {
		bj = d
		bk = e
		bl = K
		bm = H
		bn = I
		bo = J
		bp = g
		bq = h
		br = bh
		bs = S
		bt = eI
		bu = c
		bv = X
		bw = az
		bx = U
		by = O
		bz = cv
		bA = f
		bB = cw
		bC = V
		bD = cx
		bE = L
		bF = at
		bG = W
		goto b
	}
	eJ = bh
	kp = eI
	cy = cv
	eK = cw
	dl = cx
bK:
	qz = m.G1
	if qz == 0 {
		goto bL
	}
	a6 = eJ
	eL = kp
	aG = cy
	dm = eK
	aH = dl
h:
	qB = m.G1
	if qB == 0 {
		goto bM
	}
	eM = eL
bN:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(O == 20) != 0 {
		goto bO
	}
	bZ = dm
bP:
	qF = m.G1
	if qF == 0 {
		goto bQ
	}
	eN = eM
	ah = az
	eO = at
bR:
	qG = m.G1
	if qG == 0 {
		goto bS
	}
	dn = eN
bT:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(O == 21) != 0 {
		goto bU
	}
	gJ = bZ
bV:
	qK = m.G1
	if qK == 0 {
		ku = dn
		aI = gJ
		goto bW
	}
	gK = dn
	gL = gJ
bX:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(O == 22) != 0 {
		goto bY
	}
	kt = gL
bZ:
	ku = gK
	aI = kt
bW:
	qO = m.G1
	if qO == 0 {
		goto b0
	}
	b0 = ku
	a7 = eO
b1:
	qP = m.G1
	if b0 != 0 {
		goto b2
	}
	kv = 1
b3:
	if kv != 0 {
		goto b4
	}
	b1 = a6
b5:
	qU = m.G1
	if H != 0 {
		goto b6
	}
	ky = 1
b7:
	if ky != 0 {
		goto b8
	}
b9:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(O == 25) != 0 {
		goto ca
	}
cb:
	do = b1
	gO = b0
	b2 = aG
o:
	q0 = m.G1
	if q0 != 0 {
		goto cc
	}
	eP = base.B2i32((X|aH)&1 == 0)
cd:
	q1 = m.G1
	if q1 == 0 {
		goto ce
	}
	eQ = eP
	eR = aH
cf:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(O == 26) != 0 {
		goto cg
	}
	cA = do
ch:
	q5 = m.G1
	if q5 == 0 {
		goto ci
	}
	gQ = cA
	kB = eQ
	kC = eR
cj:
	q6 = m.G1
	if q6 == 0 {
		goto ck
	}
	eS = kB
	eT = kC
cl:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(O == 27) != 0 {
		goto cm
	}
	cB = gQ
cn:
	ra = m.G1
	if ra == 0 {
		goto co
	}
	eU = cB
	gS = eS
	eV = ah
	dp = b2
	dq = aI
	dr = eT
	ds = a7
p:
	rb = m.G1
	if rb != 0 {
		goto cp
	}
	eW = 0
cq:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(O == 28) != 0 {
		goto cr
	}
	cC = eU
cs:
	rf = m.G1
	if rf == 0 {
		goto ct
	}
	kG = cC
	kH = S
	kI = eW
	kJ = X
	kK = eV
	kL = U
	kM = dp
	kN = dq
	kO = V
	kP = dr
	kQ = ds
	kR = W
ak:
	rg = m.G1
	if rg == 0 {
		goto cu
	}
	kS = kG
cv:
	P = d
	Q = e
	af = K
	ai = H
	aj = I
	ak = J
	Y = g
	al = h
	dt = kS
	kT = kH
	am = kI
	N = c
	ax = kJ
	ar = kK
	kU = kL
	an = O
	gV = kM
	R = f
	gW = kN
	ag = kO
	aw = kP
	ao = L
	ap = kQ
	ad = kR
cw:
	ri = m.G1
	if ri == 0 {
		goto cx
	}
	gY = kT
	eX = kU
cy:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(an == 29) != 0 {
		goto cz
	}
	Z = gY
cA:
	r0 = m.G1
	if r0 == 0 {
		goto cB
	}
	aS = dt
	g3 = eX
	aJ = gV
	as = gW
cC:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(an == 30) != 0 {
		goto cD
	}
cE:
	r5 = m.G1
	if r5 == 0 {
		goto cF
	}
	e5 = g3
cG:
	r6 = m.G1
	if r6 == 0 {
		goto cH
	}
	g5 = e5
cI:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(an == 31) != 0 {
		goto cJ
	}
cK:
	du = g5
i:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(an == 32) != 0 {
		goto cL
	}
	g6 = du
cM:
	sD = m.G1
	if sD == 0 {
		goto cN
	}
	dv = g6
cO:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(an == 33) != 0 {
		goto cP
	}
	g7 = aS
cQ:
	sJ = m.G1
	if sJ == 0 {
		b8 = g7
		fn = Z
		fo = ax
		fp = ar
		fq = dv
		fr = aJ
		fs = aw
		goto j
	}
	g8 = g7
	lk = dv
cR:
	sK = m.G1
	if sK != 0 {
		goto cS
	}
	e7 = base.B2i32(ax&1 == 0)
cT:
	sL = m.G1
	if sL == 0 {
		goto cU
	}
	hc = g8
	e8 = ax
	dw = e7
	e9 = aJ
cV:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(an == 34) != 0 {
		goto cW
	}
	hd = hc
cX:
	sR = m.G1
	if sR == 0 {
		cG = hd
		hn = e8
		ho = dw
		hp = e9
		goto q
	}
	he = hd
	hf = e8
	lp = dw
	hg = e9
cY:
	sS = m.G1
	if sS == 0 {
		goto cZ
	}
	fa = lp
c0:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(an == 35) != 0 {
		goto c1
	}
	cE = he
c2:
	sW = m.G1
	if sW == 0 {
		goto c3
	}
	a8 = hf
	hj = fa
	hk = hg
c4:
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(an == 36) != 0 {
		goto c5
	}
	b3 = cE
c6:
	s0 = m.G1
	if s0 == 0 {
		goto c7
	}
	dx = b3
	cF = hj
	dy = hk
c8:
	s3 = m.G1
	if cF != 0 {
		goto c9
	}
	lu = 1
da:
	if lu != 0 {
		goto db
	}
	fb = dx
dc:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(an == 38) != 0 {
		goto dd
	}
	lz = fb
de:
	cG = lz
	hn = a8
	ho = cF
	hp = dy
q:
	tb = m.G1
	if tb == 0 {
		goto df
	}
	lB = hn
	lC = ar
	lD = ho
	lE = aw
dg:
	hs = cG
	ht = lB
	hu = lC
	lF = lD
	a9 = hp
	b4 = lE
dh:
	tc = m.G1
	if tc == 0 {
		goto di
	}
	fc = lF
dj:
	td = m.G1
	if base.B2i32(td == 0)|base.B2i32(an == 39) != 0 {
		goto dk
	}
	cH = hu
dl:
	tg = m.G1
	if tg == 0 {
		goto dm
	}
	aT = hs
	hx = ht
	hy = fc
dn:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(an == 40) != 0 {
		goto do
	}
	cI = cH
dp:
	tk = m.G1
	if tk == 0 {
		goto dq
	}
	b5 = hx
	fd = hy
dr:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(an == 41) != 0 {
		goto ds
	}
	ba = Z
dt:
	to = m.G1
	if to == 0 {
		goto du
	}
	cJ = cI
	b6 = fd
dv:
	tp = m.G1
	if tp == 0 {
		goto dw
	}
	fe = b4
dx:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(an == 42) != 0 {
		goto dy
	}
	hB = aT
dz:
	tt = m.G1
	if tt == 0 {
		b8 = hB
		fn = ba
		fo = b5
		fp = cJ
		fq = b6
		fr = a9
		fs = fe
		goto j
	}
	hC = hB
	lM = fe
dA:
	tu = m.G1
	if tu != 0 {
		goto dB
	}
	ff = 1
dC:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(an == 43) != 0 {
		goto dD
	}
	hD = hC
dE:
	ty = m.G1
	if ty == 0 {
		b8 = hD
		fn = ba
		fo = b5
		fp = cJ
		fq = b6
		fr = a9
		fs = ff
		goto j
	}
	fg = hD
	dz = ba
	fh = b5
	fi = cJ
	lP = b6
	fj = a9
	fk = ff
dF:
	tz = m.G1
	if tz == 0 {
		goto dG
	}
	fl = lP
dH:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(an == 44) != 0 {
		goto dI
	}
	hE = fl
dJ:
	t5 = m.G1
	if t5 == 0 {
		goto dK
	}
	fm = hE
dL:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(an == 45) != 0 {
		goto dM
	}
	lY = fg
dN:
	b8 = lY
	fn = dz
	fo = fh
	fp = fi
	fq = fm
	fr = fj
	fs = fk
j:
	t9 = m.G1
	if t9 == 0 {
		goto dO
	}
	lZ = fn
	l8 = fo
	l9 = fp
dP:
	bj = P
	bk = Q
	bl = af
	bm = ai
	bn = aj
	bo = ak
	bp = Y
	bq = al
	br = b8
	bs = lZ
	bt = am
	bu = N
	bv = l8
	bw = l9
	bx = fq
	by = an
	bz = fr
	bA = R
	bB = as
	bC = ag
	bD = fs
	bE = ao
	bF = ap
	bG = ad
b:
	ua = m.G1
	if ua != 0 {
		goto dQ
	}
	ma = 0
dR:
	mb = bj
	mc = bk
	md = bl
	me = bm
	mf = bn
	mg = bo
	mh = bp
	mi = bq
	mj = br
	mk = bs
	ml = bt
	mm = bu
	mn = bw
	mo = bx
	mp = by
	mq = bz
	mr = bA
	ms = bB
	mt = bC
	mu = bD
	mv = bE
	mw = bF
	mx = bG
	my = ma
dS:
	ub = m.G1
	if ub != 0 {
		goto dT
	}
	mz = 0
dU:
	aA = mb
	aB = mc
	dA = md
	bH = me
	bI = mf
	bJ = mg
	aC = mh
	bK = mi
	cL = mj
	ft = mk
	bL = ml
	ac = mm
	b9 = my
	aO = mz
	bM = mo
	bN = mp
	bO = mq
	aD = mr
	hH = ms
	hI = mt
	bb = mu
	bP = mv
	bQ = mw
	bR = mx
r:
	uc = m.G1
	if uc == 0 {
		goto dV
	}
	hJ = ft
	cM = hH
	cN = hI
dW:
	ud = m.G1
	if ud == 0 {
		goto dX
	}
	fw = dA
dY:
	ue = m.G1
	if ue == 0 {
		goto dZ
	}
	hN = fw
	hO = cL
	hP = hJ
	hQ = b9
d0:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(bN == 46) != 0 {
		goto d1
	}
	dB = hP
d2:
	uk = m.G1
	if uk == 0 {
		goto d3
	}
	mI = hN
	hR = hO
	hS = dB
	hT = hQ
d4:
	ul = m.G1
	if ul == 0 {
		goto d5
	}
	fx = mI
d6:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(bN == 47) != 0 {
		goto d7
	}
	cO = hS
d8:
	up = m.G1
	if up == 0 {
		goto d9
	}
	dC = fx
	ca = hR
	hW = hT
ea:
	uq = m.G1
	if base.B2i32(uq == 0)|base.B2i32(bN == 48) != 0 {
		goto eb
	}
	cb = cO
ec:
	ut = m.G1
	uu = m.G1
	if uu != 0 {
		goto ed
	}
	mM = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(mM+4))) = cb
	*(*int32)(unsafe.Add(a, uint32(cb+8))) = mM
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	hX = *(*int32)(unsafe.Add(a, uint32(ac)+244))
	if hX != 0 {
		goto ee
	}
ef:
	dD = aO<<1 + 3
	hY = hX
	mN = base.B2i32(bb == 0)
eg:
	if mN != 0 {
		goto eh
	}
	mO = 1
ei:
	if mO != 0 {
		goto ej
	}
	fy = dD
ek:
	uB = m.G1
	if base.B2i32(uB == 0)|base.B2i32(bN == 50) != 0 {
		goto el
	}
	fz = fy
em:
	uE = m.G1
	if uE == 0 {
		goto en
	}
eo:
	dF = ac
d:
	uF = m.G1
	if uF == 0 {
		goto ep
	}
eq:
	m.StepsLeft = b
	return
A:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 92
	m1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	m3 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	m7 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	m8 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	m9 = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	na = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	nb = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	nc = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	nd = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	ne = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	nf = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	ng = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	nh = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	ni = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	nj = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	nk = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	nl = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	nm = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	nn = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	no = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hZ = m2
	dG = no
	dH = m3
	h0 = m4
	h1 = m5
	h2 = m6
	h3 = m7
	aU = m8
	h4 = m9
	h5 = na
	h6 = nc
	h7 = nb
	h8 = nd
	h9 = ne
	ia = nf
	ib = ng
	ic = nh
	id = ni
	ie = nk
	ig = nj
	ih = nl
	ii = nm
	ij = nn
	goto B
a:
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = G
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK + 4
	uL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(ab)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(ab)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = F
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO + 92
	m.StepsLeft = b
	return
C:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 4
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	ik = nv
	goto D
E:
	nx = m.G0
	bc = nx - 256
	m.G0 = bc
	bd = *(*int32)(unsafe.Add(a, uint32(aU - -64)))
	il = 8
	cP = dG + il
	aK = *(*int32)(unsafe.Add(a, uint32(cP)))
	dI = *(*int32)(unsafe.Add(a, uint32(aU+60)))
	cQ = *(*int32)(unsafe.Add(a, uint32(dI+il)))
	aL = *(*int32)(unsafe.Add(a, uint32(aU+112)))
	im = cQ + aL<<2
	ny = *(*int32)(unsafe.Add(a, uint32(im)))
	if uint32(ny) <= uint32(aK) {
		goto er
	}
	fC = aL - 8
	if uint32(aL) < uint32(fC) {
		goto es
	}
	dM = fC
et:
	dN = im - 4
	dO = aL
	ip = fC
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dO) <= uint32(dM) {
		fE = dN
		fF = dO
		fG = ip
		fH = dM
		goto k
	}
	dP = dO - 1
	fD = *(*int32)(unsafe.Add(a, uint32(dN)))
	iq = dN - 4
	if uint32(aK) < uint32(fD) {
		dN = iq
		dO = dP
		ip = fD
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(aU+112))) = dP
	cU = iq
	cV = dP
	cW = fD
	cX = dM
	cY = dP + bd
	cZ = cP
e:
	nD = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+248)) = iv
	*(*int64)(unsafe.Add(a, uint32(bc)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+252)) = bc + 240
	iw = *(*int32)(unsafe.Add(a, uint32(dH)))
	ix = nD
	iy = cU
	iz = cV
	fK = base.B2i32(iw == iv)
	fL = bc
	iA = aK
	iB = cW
	iC = cX
	iD = cY
	iE = iw
	iF = cZ
	iG = bd
	goto F
k:
	dQ = bc + 240
	nA = *(*int32)(unsafe.Add(a, uint32(dI)))
	ir = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	dR = 0
	fI = nA - 1
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(uint32(fI-dR)>>1) + dR
	dT = *(*int32)(unsafe.Add(a, uint32(ir+dS<<2)))
	if aK == dT {
		goto ew
	}
	nB = base.B2i32(uint32(dT) < uint32(aK))
	if uint32(dT) < uint32(aK) {
		goto ex
	}
	dU = dR
ey:
	if uint32(dT) < uint32(aK) {
		goto ez
	}
	fJ = dS - 1
eA:
	if uint32(dU) <= uint32(fJ) {
		dR = dU
		fI = fJ
		goto ev
	}
	is = dU - 1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = is + bd
	nC = *(*int32)(unsafe.Add(a, uint32(ir+is<<2)))
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = aK - nC
eB:
	it = *(*int32)(unsafe.Add(a, uint32(bc)+240))
	iu = it - bd
	*(*int32)(unsafe.Add(a, uint32(aU+112))) = iu
	cU = fE
	cV = fF
	cW = fG
	cX = fH
	cY = it
	cZ = iu
	goto e
er:
	cR = aL + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if uint32(cR) < uint32(dJ) {
		goto eC
	}
eD:
	cU = cR
	cV = aL
	cW = cQ
	cX = dJ
	cY = aL + bd
	cZ = cP
	goto e
eE:
	in = aL + 9
	if uint32(in) < uint32(dJ) {
		goto eF
	}
	dK = dJ
eG:
	if uint32(dK) <= uint32(cR) {
		fE = cR
		fF = aL
		fG = cQ
		fH = dK
		goto k
	}
	dL = dK - 1
	cS = cQ + aL<<2 + 4
	cc = aL
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if uint32(aK) < uint32(cT) {
		goto eI
	}
	if aK == cT {
		goto eJ
	}
	io = cS + 4
	fB = cc + 1
	if dL != fB {
		cS = io
		cc = fB
		goto eH
	}
	fE = io
	fF = fB
	fG = cT
	fH = dL
	goto k
eC:
	nz = *(*int32)(unsafe.Add(a, uint32(cQ+cR<<2)))
	if uint32(nz) <= uint32(aK) {
		goto eE
	}
	goto eD
eF:
	dK = in
	goto eG
eI:
	*(*int32)(unsafe.Add(a, uint32(aU+112))) = cc
	cU = cS
	cV = cc
	cW = cT
	cX = dL
	cY = cc + bd
	cZ = cP
	goto e
eJ:
	fA = cc + 1
	*(*int32)(unsafe.Add(a, uint32(aU+112))) = fA
	cU = cS
	cV = fA
	cW = cT
	cX = dL
	cY = fA + bd
	cZ = cP
	goto e
es:
	dM = 0
	goto et
ew:
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bd + dS
	goto eB
ex:
	dU = dS + 1
	goto ey
ez:
	fJ = fI
	goto eA
G:
	if fK != 0 {
		dF = fL
		goto d
	}
	dV = 0
	iH = dV
	iI = dV
	iJ = 1
	iK = dV
	iL = dV
	iM = dH + 4
	goto H
J:
	iR = ae << 2
	iS = *(*int32)(unsafe.Add(a, uint32(L)))
	iT = *(*int32)(unsafe.Add(a, uint32(iR+iS)))
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(iT))))
	aP = iT
	aQ = iR
	ce = nG - 8
	aV = iS
	goto K
L:
	switch ce {
	case 0:
	case 1:
		ay = aP
		S = ae
		jO = aE
		dd = aq
		bW = av
		U = c0
		de = aQ
		df = aF
		V = ce
		at = aV
		W = cd
		goto aX
	default:
		aA = d
		aB = e
		dA = K
		bH = H
		bI = I
		bJ = J
		aC = g
		bK = h
		cL = aP
		ft = ae
		bL = aE
		ac = c
		b9 = aq
		aO = av
		bM = c0
		bN = O
		bO = aQ
		aD = f
		hH = aF
		hI = ce
		bb = T
		bP = L
		bQ = aV
		bR = cd
		goto r
	}
	goto M
N:
	if H != 0 {
		co = aP
		d9 = ae
		js = aE
		jt = c0
		ea = aQ
		eb = aF
		ju = ce
		ec = aV
		ed = cd
		goto aq
	}
	iU = 2
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+iU))))
	iV = 0
	dW = iV
	dX = base.B2i32(nJ&iU == iV)
	goto O
P:
	if dX != 0 {
		bT = aP
		ch = ae
		ci = dW
		cj = aQ
		ck = aF
		cl = dX
		cm = aV
		cn = cd
		goto g
	}
	iW = 0
	fM = base.B2i32(av == iW) & aq
	iX = aE ^ 1
	if iX&base.B2i32(uint32(ae+2048) < uint32(aF)) == iW {
		goto eK
	}
eL:
	c1 = 1
	iY = ae + c1
	if uint32(aF) <= uint32(iY) {
		d0 = iY
		d1 = aV
		c2 = c1
		goto s
	}
	dY = aV + ae<<2 + 4
	dZ = c1
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dY)))
	iZ = 2
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(nM+iZ))))
	if nN&iZ == 0 {
		goto eN
	}
	i0 = dY + 4
	i1 = dZ + 1
	if i1+(ae-aF) != 0 {
		dY = i0
		dZ = i1
		goto eM
	}
	d0 = aF
	d1 = i0
	c2 = aF - ae
s:
	fN = (fM ^ -1) & base.B2i32(uint32(c2) < 2048)
	if fN != 0 {
		bT = aP
		ch = ae
		ci = c1
		cj = aQ
		ck = fN
		cl = d0
		cm = d1
		cn = c2
		goto g
	}
	fO = c1
	be = fN
	aW = d0
	bf = d1
	aX = c2
	goto Q
eK:
	nL = base.B2i32(fM == 0)
	if fM == 0 {
		bT = aP
		ch = ae
		ci = dW
		cj = aQ
		ck = aF
		cl = nL
		cm = aV
		cn = iX
		goto g
	}
	goto eL
eN:
	d0 = ae + dZ
	d1 = dY
	c2 = dZ
	goto s
R:
	nP = m.G1
	if nP == 2 {
		goto eO
	}
	d2 = aX
eP:
	nW = m.G1
	nX = m.G1
	if nX == 2 {
		goto eQ
	}
	i3 = 0
eR:
	if base.B2i32(nW == 0)|base.B2i32(i3 == 0) != 0 {
		goto eS
	}
	i5 = d2
eT:
	n6 = m.G1
	if n6 == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oh = m.G1
	if oh == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = aP
		s = ae
		t = aE
		u = c
		v = aq
		w = av
		x = fO
		y = aQ
		z = f
		A = be
		B = aW
		C = T
		D = L
		E = bf
		F = aX
		G = 0
		goto a
	}
	d3 = i7
	goto S
eO:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	d2 = nV
	goto eP
eV:
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = i4
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	i6 = 4
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + i6
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(od))) = d2
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + i6
	i7 = 0
	goto t
eQ:
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 - 4
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	i3 = n3
	goto eR
eS:
	i4 = 0
	m.StepsLeft = b - 1
	n4 = Fn2958(m, i4, d2)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		goto eV
	}
	i5 = n4
	goto eT
eU:
	i7 = i5
	goto t
T:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = d3
	fP = base.B2i32(uint32(ae) < uint32(aW))
	if fP != 0 {
		i8 = aW - ae
		i9 = fP
		goto U
	}
	P = d
	Q = e
	af = K
	ai = H
	aj = I
	ak = J
	Y = g
	al = h
	dt = d3
	kT = ae
	am = aE
	N = c
	ax = aq
	ar = av
	kU = fP
	an = O
	gV = aQ
	R = f
	gW = be
	ag = ae
	aw = T
	ao = L
	ap = bf
	ad = aX
	goto cw
W:
	ok = *(*int32)(unsafe.Add(a, uint32(L)))
	jc = *(*int32)(unsafe.Add(a, uint32(bS+ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(jc+16)))
	c3 = jc
	d4 = ol
	goto X
Y:
	m.StepsLeft = b - 1
	on = Fn5360(m, d, d4, h)
	a = m.M
	b = m.StepsLeft
	jd = 1
	oo = m.G1
	if oo == jd {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = c3
		s = cf
		t = aE
		u = c
		v = aq
		w = av
		x = d4
		y = bS
		z = f
		A = be
		B = aW
		C = T
		D = L
		E = bf
		F = aX
		G = jd
		goto a
	}
	fQ = on
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = fQ
	oq = *(*int32)(unsafe.Add(a, uint32(c3+20)))
	d5 = oq
	goto ab
ac:
	m.StepsLeft = b - 1
	os = Fn5360(m, d, d5, h)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = c3
		s = cf
		t = aE
		u = c
		v = aq
		w = av
		x = d5
		y = bS
		z = f
		A = be
		B = aW
		C = T
		D = L
		E = bf
		F = aX
		G = 2
		goto a
	}
	fR = os
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = fR
	ov = *(*int32)(unsafe.Add(a, uint32(c)+236))
	cg = c + 228
	d6 = ov
	goto af
ag:
	je = 2
	fS = 0
	ox = m.G1
	if ox == je {
		goto eW
	}
	aM = d6
	fT = cg
	c5 = je
	jf = fS
	jg = fS
eX:
	oH = m.G1
	if oH == 2 {
		goto eY
	}
	fU = fS
eZ:
	oO = m.G1
	if oO == 0 {
		goto e0
	}
	fV = jf
	d7 = jg
e1:
	oQ = m.G1
	jl = 0
	if base.B2i32(oQ == jl)|base.B2i32(fU == jl) != 0 {
		goto e2
	}
	fW = fV
e3:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(fU == 1) != 0 {
		goto e4
	}
e5:
	oV = m.G1
	if oV == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	o5 = m.G1
	if o5 == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = cg
		s = cf
		t = aE
		u = c
		v = aq
		w = av
		x = d6
		y = bS
		z = f
		A = be
		B = aW
		C = T
		D = L
		E = bf
		F = aX
		G = 3
		goto a
	}
	d8 = fX
	goto ah
eW:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 20
	oB = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(c4)))
	oD = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	oF = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	oG = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	aM = oC
	fT = oD
	c5 = oE
	jf = oG
	jg = oF
	goto eX
u:
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = jq
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 4
	o1 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aM
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(c6)+16)) = jp
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 20
	fX = 0
	goto l
eY:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	fU = oN
	goto eZ
e0:
	jh = *(*int32)(unsafe.Add(a, uint32(aM)))
	ji = 0
	jj = base.B2i32(jh&8192 == ji)
	if jj == ji {
		goto e7
	}
	oP = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	jk = oP
e8:
	fV = jj
	d7 = jk
	goto e1
e7:
	jk = int32(uint32(jh)>>15) & 127
	goto e8
e2:
	m.StepsLeft = b - 1
	oR = Fn2973(m, aM, c5)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		jp = fV
		jq = 0
		goto u
	}
	fW = oR
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn2962(m, aM, d7, c5, fT, fW)
	a = m.M
	b = m.StepsLeft
	jm = 1
	oU = m.G1
	if oU == jm {
		jp = fW
		jq = jm
		goto u
	}
	goto e5
e6:
	jn = c5 + d7
	jo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if jo&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(aM+12))) = jn
		fX = aM
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jo&-4161537 | jn<<15
	fX = aM
	goto l
ai:
	jr = bS + 4
	fY = cf - 1
	if fY != 0 {
		ja = cg
		cf = fY
		jb = d8
		bS = jr
		goto V
	}
	fZ = fY
	f0 = jr
	goto aj
al:
	c7 = aE
	goto am
an:
	m.StepsLeft = b - 1
	Fn5335(m, d, bT, c7, 0, h)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = bT
		s = ch
		t = c7
		u = c
		v = aq
		w = av
		x = ci
		y = cj
		z = f
		A = ck
		B = cl
		C = T
		D = L
		E = cm
		F = cn
		G = 4
		goto a
	}
	goto ao
ar:
	pd = *(*int32)(unsafe.Add(a, uint32(co+16)))
	ee = pd
	ef = 0
	eg = c + 240
	goto as
at:
	m.StepsLeft = b - 1
	Fn5495(m, d, ee, H, I, eg, h, 0)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = co
		s = d9
		t = ee
		u = c
		v = aq
		w = av
		x = ef
		y = ea
		z = f
		A = eb
		B = eg
		C = T
		D = L
		E = ec
		F = ed
		G = 5
		goto a
	}
	goto au
av:
	ph = *(*int32)(unsafe.Add(a, uint32(co+20)))
	eh = ph
	ei = c + 240
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5495(m, d, eh, H, I, ei, h, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = co
		s = d9
		t = eh
		u = c
		v = aq
		w = av
		x = ef
		y = ea
		z = f
		A = eb
		B = ei
		C = T
		D = L
		E = ec
		F = ed
		G = 6
		goto a
	}
	goto ay
az:
	ej = av + 2
	if !(ej < 256) {
		c9 = ej
		ek = base.B2i32(aq&1 == 0)
		goto aA
	}
	aA = d
	aB = e
	dA = K
	bH = H
	bI = I
	bJ = J
	aC = g
	bK = h
	cL = ej
	ft = aY
	bL = aN
	ac = c
	b9 = aq
	aO = ej
	bM = aN
	bN = O
	bO = c8
	aD = f
	hH = aZ
	hI = a0
	bb = T
	bP = L
	bQ = a1
	bR = a2
	goto r
aB:
	if ek != 0 {
		f5 = c9
		jB = ek
		f6 = aq
		bg = av
		f7 = c8
		goto aF
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if f1 != 0 {
		goto e9
	}
	jx = aq
	jy = c8
fa:
	jz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c9<<(uint(jz)%32) | jz
	da = c + 32
	el = jx
	em = f1
	en = jy
	goto aC
e9:
	f2 = g + 12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3+4))) = f1
	pm = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(f2))) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(pn+8))) = f3
	jx = f2
	jy = f3
	goto fa
aD:
	jA = 1
	m.StepsLeft = b - 1
	pp = Fn5308(m, d, f, e, 26, jA, da)
	a = m.M
	b = m.StepsLeft
	pq = m.G1
	if pq == jA {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = c9
		s = aY
		t = da
		u = c
		v = el
		w = em
		x = aN
		y = en
		z = f
		A = aZ
		B = a0
		C = T
		D = L
		E = a1
		F = a2
		G = 7
		goto a
	}
	f4 = pp
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 3
	eo = c + 48
	goto aH
aI:
	jC = 1
	m.StepsLeft = b - 1
	pu = Fn5308(m, d, f, e, 16, jC, eo)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == jC {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = f5
		s = aY
		t = eo
		u = c
		v = f6
		w = bg
		x = aN
		y = f7
		z = f
		A = aZ
		B = a0
		C = T
		D = L
		E = a1
		F = a2
		G = 8
		goto a
	}
	cp = pu
	goto aJ
aK:
	f8 = g + 12
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cp+8))) = f9
	*(*int32)(unsafe.Add(a, uint32(f8))) = cp
	jD = f9 + 4
	*(*int32)(unsafe.Add(a, uint32(jD))) = cp
	ga = jD
	a3 = f8
	gb = f9
	goto aL
aM:
	jE = 0
	m.StepsLeft = b - 1
	py = Fn5305(m, d, f, e, 57, jE, jE)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = cp
		s = aY
		t = ga
		u = c
		v = a3
		w = bg
		x = aN
		y = gb
		z = f
		A = aZ
		B = a0
		C = T
		D = L
		E = a1
		F = a2
		G = 9
		goto a
	}
	bU = py
	goto aN
aO:
	jF = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(jF+4))) = bU
	*(*int32)(unsafe.Add(a, uint32(bU+8))) = jF
	*(*int32)(unsafe.Add(a, uint32(a3))) = bU
	gc = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if gc != 0 {
		goto fb
	}
fc:
	db = bg<<1 + 7
	cq = base.B2i32(T == 0)
	dc = gc
	goto aP
fb:
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = gc
	pB = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(a3))) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(pC+8))) = bU
	goto fc
aQ:
	jG = pD
	goto aR
aS:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(O == 10) != 0 {
		goto fd
	}
	gd = db
fe:
	pH = m.G1
	if pH == 0 {
		bV = gd
		ge = cq
		gf = a3
		gg = bg
		eq = dc
		goto m
	}
	ep = gd
	goto aT
fd:
	jH = 0
	jI = 1
	m.StepsLeft = b - 1
	pF = Fn5346(m, d, f, e, 169, db, jH, jI, jH)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == jI {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = db
		s = aY
		t = cq
		u = c
		v = a3
		w = bg
		x = aN
		y = dc
		z = f
		A = aZ
		B = a0
		C = T
		D = L
		E = a1
		F = a2
		G = 10
		goto a
	}
	gd = pF
	goto fe
aU:
	jJ = 0
	jK = 1
	m.StepsLeft = b - 1
	pJ = Fn5346(m, d, f, e, 168, ep, jJ, jK, jJ)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == jK {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ep
		s = aY
		t = cq
		u = c
		v = a3
		w = bg
		x = aN
		y = dc
		z = f
		A = aZ
		B = a0
		C = T
		D = L
		E = a1
		F = a2
		G = 11
		goto a
	}
	jL = pJ
	goto aV
aW:
	gh = g + 12
	jM = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(jM+4))) = bV
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = jM
	*(*int32)(unsafe.Add(a, uint32(gh))) = bV
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = jN
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = c + 240
	mb = d
	mc = e
	md = K
	me = H
	mf = I
	mg = J
	mh = g
	mi = h
	mj = bV
	mk = aY
	ml = aN
	mm = c
	mn = gh
	mo = aN
	mp = O
	mq = eq
	mr = f
	ms = aZ
	mt = a0
	mu = 1
	mv = L
	mw = a1
	mx = a2
	my = jN
	goto dS
aY:
	er = jO
	goto aZ
a0:
	if er != 0 {
		kb = er
		X = dd
		kc = bW
		gB = de
		gC = df
		bX = T
		goto bp
	}
	es = base.B2i32(dd&1 == 0)
	goto a1
a2:
	if es != 0 {
		jT = es
		gm = dd
		dh = bW
		gn = de
		gp = df
		goto a6
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if gi != 0 {
		goto ff
	}
	jP = de
	jQ = df
fg:
	jR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bW<<(uint(jR)%32) | jR
	dg = c + 208
	et = gi
	eu = jP
	ev = jQ
	goto a3
ff:
	gj = g + 12
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk+4))) = gi
	pP = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(gj))) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(pQ+8))) = gk
	jP = gj
	jQ = gk
	goto fg
a4:
	jS = 1
	m.StepsLeft = b - 1
	pS = Fn5308(m, d, f, e, 26, jS, dg)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == jS {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = dg
		u = c
		v = et
		w = bW
		x = U
		y = eu
		z = f
		A = ev
		B = V
		C = T
		D = L
		E = at
		F = W
		G = 12
		goto a
	}
	gl = pS
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 3
	ew = c + 224
	goto a8
a9:
	jU = 1
	m.StepsLeft = b - 1
	pX = Fn5308(m, d, f, e, 16, jU, ew)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == jU {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = ew
		u = c
		v = gm
		w = dh
		x = U
		y = gn
		z = f
		A = gp
		B = V
		C = T
		D = L
		E = at
		F = W
		G = 13
		goto a
	}
	cr = pX
	goto ba
bb:
	gq = g + 12
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cr+8))) = gr
	*(*int32)(unsafe.Add(a, uint32(gq))) = cr
	jV = gr + 4
	*(*int32)(unsafe.Add(a, uint32(jV))) = cr
	gs = jV
	a4 = gq
	gt = gr
	goto bc
bd:
	jW = 0
	m.StepsLeft = b - 1
	p1 = Fn5305(m, d, f, e, 57, jW, jW)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = gs
		u = c
		v = cr
		w = dh
		x = U
		y = a4
		z = f
		A = gt
		B = V
		C = T
		D = L
		E = at
		F = W
		G = 14
		goto a
	}
	aR = p1
	goto be
bf:
	jX = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(jX+4))) = aR
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = jX
	*(*int32)(unsafe.Add(a, uint32(a4))) = aR
	gu = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if gu != 0 {
		goto fh
	}
fi:
	cs = base.B2i32(T == 0)
	di = dh<<1 + 3
	dj = gu
	goto bg
fh:
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = gu
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(a4))) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(p5+8))) = aR
	goto fi
bh:
	jY = p6
	goto bi
bj:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(O == 15) != 0 {
		goto fj
	}
	gv = di
fk:
	qa = m.G1
	if qa == 0 {
		gw = cs
		gx = aR
		ct = gv
		gy = a4
		gz = dj
		goto n
	}
	ex = gv
	goto bk
fj:
	jZ = 0
	j0 = 1
	m.StepsLeft = b - 1
	p8 = Fn5346(m, d, f, e, 169, di, jZ, j0, jZ)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == j0 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = cs
		u = c
		v = aR
		w = di
		x = U
		y = a4
		z = f
		A = dj
		B = V
		C = T
		D = L
		E = at
		F = W
		G = 15
		goto a
	}
	gv = p8
	goto fk
bl:
	j1 = 0
	j2 = 1
	m.StepsLeft = b - 1
	qc = Fn5346(m, d, f, e, 168, ex, j1, j2, j1)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == j2 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = cs
		u = c
		v = aR
		w = ex
		x = U
		y = a4
		z = f
		A = dj
		B = V
		C = T
		D = L
		E = at
		F = W
		G = 16
		goto a
	}
	j3 = qc
	goto bm
bn:
	j4 = g + 12
	gA = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(gA+4))) = ct
	*(*int32)(unsafe.Add(a, uint32(ct+8))) = gA
	*(*int32)(unsafe.Add(a, uint32(j4))) = ct
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = j5
	j6 = c + 240
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = j6
	j7 = j6
	j8 = j5
	j9 = gA
	ka = 1
	goto bo
bq:
	kd = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	ey = base.B2i32(kd == 0)
	az = kd
	goto br
bs:
	if ey != 0 {
		eE = ay
		ki = ey
		kj = gB
		eF = gC
		eG = bX
		goto bx
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if a5 == 66 {
		goto fl
	}
fm:
	ez = base.B2i32(a5 == 108)
	if J == 0 {
		bY = ez
		goto f
	}
	qi = *(*int32)(unsafe.Add(a, uint32(K)))
	if X&base.B2i32(S == qi-1) == 0 {
		bY = ez
		goto f
	}
	ke = base.B2i32(a5 != 108)
	if a5 != 108 {
		bh = ay
		gG = ke
		cv = ez
		cw = a5
		cx = bX
		goto bA
	}
	eU = ay
	gS = ke
	eV = az
	dp = ez
	dq = a5
	dr = bX
	ds = at
	goto p
f:
	qk = base.B2i32(X&bY != 1)
	if X&bY != 1 {
		eJ = ay
		kp = qk
		cy = bY
		eK = a5
		dl = bX
		goto bK
	}
	kg = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = kg
	eA = c + 192
	eB = bY
	eC = a5
	eD = kg
	goto bt
fn:
	gD = 1
	if J == 0 {
		bY = gD
		goto f
	}
	qj = *(*int32)(unsafe.Add(a, uint32(K)))
	kf = X & base.B2i32(S == qj-1)
	if kf != 0 {
		eU = ay
		gS = kf
		eV = az
		dp = gD
		dq = a5
		dr = bX
		ds = at
		goto p
	}
	bY = gD
	goto f
fl:
	qh = *(*int32)(unsafe.Add(a, uint32(az+24)))
	if qh == 0 {
		goto fn
	}
	goto fm
bu:
	kh = 1
	m.StepsLeft = b - 1
	qm = Fn5308(m, d, f, e, 26, kh, eA)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == kh {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = ay
		s = S
		t = eA
		u = c
		v = X
		w = az
		x = U
		y = eB
		z = f
		A = eC
		B = V
		C = eD
		D = L
		E = at
		F = W
		G = 17
		goto a
	}
	cu = qm
	goto bv
bw:
	gE = g + 12
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = gF
	*(*int32)(unsafe.Add(a, uint32(gE))) = cu
	*(*int32)(unsafe.Add(a, uint32(gF+4))) = cu
	bj = d
	bk = e
	bl = K
	bm = H
	bn = I
	bo = J
	bp = g
	bq = h
	br = cu
	bs = S
	bt = 0
	bu = c
	bv = gF
	bw = gE
	bx = U
	by = O
	bz = eB
	bA = f
	bB = eC
	bC = V
	bD = eD
	bE = L
	bF = at
	bG = W
	goto b
by:
	dk = 0
	qq = base.B2i32(J == dk)
	if J == dk {
		a6 = eE
		eL = qq
		aG = dk
		dm = eF
		aH = eG
		goto h
	}
	kk = *(*int32)(unsafe.Add(a, uint32(K)))
	kl = base.B2i32(X&base.B2i32(S == kk-1) == 0)
	if X&base.B2i32(S == kk-1) == 0 {
		a6 = eE
		eL = kl
		aG = dk
		dm = eF
		aH = eG
		goto h
	}
	km = kl
	kn = dk
	goto bz
bB:
	if H != 0 {
		ko = gG
		goto bF
	}
	eH = 0
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5335(m, d, bh, g, 0, h)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = bh
		s = S
		t = eH
		u = c
		v = X
		w = az
		x = U
		y = cv
		z = f
		A = cw
		B = V
		C = cx
		D = L
		E = at
		F = W
		G = 18
		goto a
	}
	goto bE
bG:
	eI = ko
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5495(m, d, bh, H, I, g, h, 0)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = bh
		s = S
		t = eI
		u = c
		v = X
		w = az
		x = U
		y = cv
		z = f
		A = cw
		B = V
		C = cx
		D = L
		E = at
		F = W
		G = 19
		goto a
	}
	goto bJ
bL:
	qA = base.B2i32(cy&dl == 0)
	if cy&dl == 0 {
		a6 = eJ
		eL = qA
		aG = cy
		dm = eK
		aH = dl
		goto h
	}
	bj = d
	bk = e
	bl = K
	bm = H
	bn = I
	bo = J
	bp = g
	bq = h
	br = eJ
	bs = S
	bt = 0
	bu = c
	bv = X
	bw = az
	bx = U
	by = O
	bz = cy
	bA = f
	bB = eK
	bC = V
	bD = 1
	bE = L
	bF = at
	bG = W
	goto b
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 3
	eM = c + 176
	goto bN
bO:
	kq = 1
	m.StepsLeft = b - 1
	qD = Fn5308(m, d, f, e, 16, kq, eM)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == kq {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = a6
		s = S
		t = eM
		u = c
		v = X
		w = az
		x = U
		y = aG
		z = f
		A = dm
		B = V
		C = aH
		D = L
		E = at
		F = W
		G = 20
		goto a
	}
	bZ = qD
	goto bP
bQ:
	gH = g + 12
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(bZ+8))) = gI
	*(*int32)(unsafe.Add(a, uint32(gH))) = bZ
	*(*int32)(unsafe.Add(a, uint32(gI+4))) = bZ
	eN = base.B2i32(X&1 == 0)
	ah = gH
	eO = gI
	goto bR
bS:
	if eN != 0 {
		gK = eN
		gL = bZ
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 1
	dn = c + 160
	goto bT
bU:
	kr = 1
	m.StepsLeft = b - 1
	qI = Fn5308(m, d, f, e, 26, kr, dn)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == kr {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = a6
		s = S
		t = dn
		u = c
		v = X
		w = ah
		x = U
		y = aG
		z = f
		A = bZ
		B = V
		C = aH
		D = L
		E = eO
		F = W
		G = 21
		goto a
	}
	gJ = qI
	goto bV
bY:
	ks = 0
	m.StepsLeft = b - 1
	qM = Fn5305(m, d, f, e, 57, ks, ks)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = a6
		s = S
		t = gK
		u = c
		v = X
		w = ah
		x = U
		y = aG
		z = f
		A = gL
		B = V
		C = aH
		D = L
		E = eO
		F = W
		G = 22
		goto a
	}
	kt = qM
	goto bZ
b0:
	gM = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = gM
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI
	*(*int32)(unsafe.Add(a, uint32(gM+4))) = aI
	b0 = base.B2i32(aG == 0)
	a7 = gM
	goto b1
b2:
	kv = qP
	goto b3
b4:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(O == 23) != 0 {
		goto fo
	}
	cz = a6
fp:
	qT = m.G1
	if qT == 0 {
		goto fq
	}
	b1 = cz
	goto b5
fo:
	kw = 0
	m.StepsLeft = b - 1
	qR = Fn5305(m, d, f, e, 14, kw, kw)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = a6
		s = S
		t = b0
		u = c
		v = X
		w = ah
		x = U
		y = aG
		z = f
		A = aI
		B = V
		C = aH
		D = L
		E = a7
		F = W
		G = 23
		goto a
	}
	cz = qR
	goto fp
fq:
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(cz+8))) = gN
	*(*int32)(unsafe.Add(a, uint32(ah))) = cz
	kx = gN + 4
	*(*int32)(unsafe.Add(a, uint32(kx))) = cz
	do = cz
	gO = kx
	b2 = gN
	goto o
b6:
	ky = qU
	goto b7
b8:
	qV = m.G1
	if base.B2i32(qV == 0)|base.B2i32(O == 24) != 0 {
		goto fr
	}
fs:
	qX = m.G1
	if qX == 0 {
		do = b1
		gO = b0
		b2 = aG
		goto o
	}
	goto b9
fr:
	m.StepsLeft = b - 1
	Fn5335(m, d, b1, g, 0, h)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = b1
		s = S
		t = b0
		u = c
		v = X
		w = ah
		x = U
		y = aG
		z = f
		A = aI
		B = V
		C = aH
		D = L
		E = a7
		F = W
		G = 24
		goto a
	}
	goto fs
ca:
	m.StepsLeft = b - 1
	Fn5495(m, d, b1, H, I, g, h, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = b1
		s = S
		t = b0
		u = c
		v = X
		w = ah
		x = U
		y = aG
		z = f
		A = aI
		B = V
		C = aH
		D = L
		E = a7
		F = W
		G = 25
		goto a
	}
	goto cb
cc:
	eP = gO
	goto cd
ce:
	if eP != 0 {
		gQ = do
		kB = eP
		kC = aH
		goto cj
	}
	eQ = 0
	eR = 1
	goto cf
cg:
	kz = 0
	kA = 1
	m.StepsLeft = b - 1
	q3 = Fn5346(m, d, f, e, 171, 5, kz, kA, kz)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == kA {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = do
		s = S
		t = eQ
		u = c
		v = X
		w = ah
		x = U
		y = b2
		z = f
		A = aI
		B = V
		C = eR
		D = L
		E = a7
		F = W
		G = 26
		goto a
	}
	cA = q3
	goto ch
ci:
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(cA+8))) = gP
	*(*int32)(unsafe.Add(a, uint32(ah))) = cA
	*(*int32)(unsafe.Add(a, uint32(gP+4))) = cA
	bj = d
	bk = e
	bl = K
	bm = H
	bn = I
	bo = J
	bp = g
	bq = h
	br = cA
	bs = S
	bt = eQ
	bu = c
	bv = gP
	bw = ah
	bx = U
	by = O
	bz = b2
	bA = f
	bB = aI
	bC = V
	bD = eR
	bE = L
	bF = a7
	bG = W
	goto b
ck:
	eS = 0
	eT = 1
	goto cl
cm:
	kD = 0
	kE = 1
	m.StepsLeft = b - 1
	q8 = Fn5346(m, d, f, e, 170, 5, kD, kE, kD)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == kE {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = gQ
		s = S
		t = eS
		u = c
		v = X
		w = ah
		x = U
		y = b2
		z = f
		A = aI
		B = V
		C = eT
		D = L
		E = a7
		F = W
		G = 27
		goto a
	}
	cB = q8
	goto cn
co:
	gR = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(cB+8))) = gR
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	*(*int32)(unsafe.Add(a, uint32(gR+4))) = cB
	bj = d
	bk = e
	bl = K
	bm = H
	bn = I
	bo = J
	bp = g
	bq = h
	br = cB
	bs = S
	bt = eS
	bu = c
	bv = gR
	bw = ah
	bx = U
	by = O
	bz = b2
	bA = f
	bB = aI
	bC = V
	bD = eT
	bE = L
	bF = a7
	bG = W
	goto b
cp:
	eW = gS
	goto cq
cr:
	kF = 0
	m.StepsLeft = b - 1
	rd = Fn5305(m, d, f, e, 14, kF, kF)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		i = d
		j = e
		k = K
		l = H
		n = I
		o = J
		p = g
		q = h
		r = eU
		s = S
		t = eW
		u = c
		v = X
		w = eV
		x = U
		y = dp
		z = f
		A = dq
		B = V
		C = dr
		D = L
		E = ds
		F = W
		G = 28
		goto a
	}
	cC = rd
	goto cs
ct:
	gT = g + 12
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(cC+8))) = gU
	*(*int32)(unsafe.Add(a, uint32(gT))) = cC
	*(*int32)(unsafe.Add(a, uint32(gU+4))) = cC
	bj = d
	bk = e
	bl = K
	bm = H
	bn = I
	bo = J
	bp = g
	bq = h
	br = cC
	bs = S
	bt = eW
	bu = c
	bv = gU
	bw = gT
	bx = U
	by = O
	bz = dp
	bA = f
	bB = dq
	bC = V
	bD = dr
	bE = L
	bF = ds
	bG = W
	goto b
cu:
	rh = *(*int32)(unsafe.Add(a, uint32(c)+236))
	kS = rh
	goto cv
cx:
	kV = *(*int32)(unsafe.Add(a, uint32(dt)))
	if kV&8192 != 0 {
		goto ft
	}
	rj = *(*int32)(unsafe.Add(a, uint32(dt+12)))
	gX = rj
fu:
	rk = base.I32_div_s(gX, int32(2))
	gY = gX
	eX = rk
	goto cy
ft:
	gX = int32(uint32(kV)>>15) & 127
	goto fu
cz:
	eY = 0
	rm = m.G1
	if rm == 2 {
		goto fv
	}
	e0 = eY
	cD = eX
	kW = eY
	kX = eY
fw:
	rv = m.G1
	if rv == 2 {
		goto fx
	}
	gZ = eY
fy:
	rC = m.G1
	if rC == 0 {
		goto fz
	}
	e1 = kW
	e2 = kX
fA:
	rE = m.G1
	kZ = 0
	if base.B2i32(rE == kZ)|base.B2i32(gZ == kZ) != 0 {
		goto fB
	}
	bi = e0
fC:
	rH = m.G1
	if rH == 0 {
		goto fD
	}
	k1 = e1
fE:
	rI = m.G1
	if rI == 0 {
		goto fF
	}
	g0 = k1
	g1 = e2
fG:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(gZ == 1) != 0 {
		goto fH
	}
fI:
	rN = m.G1
	if rN == 0 {
		goto fJ
	}
v:
	rP = m.G1
	if rP == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	rZ = m.G1
	if rZ == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = dt
		s = gY
		t = am
		u = N
		v = ax
		w = ar
		x = eX
		y = gV
		z = R
		A = gW
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 29
		goto a
	}
	Z = k8
	goto cA
fv:
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp - 16
	rq = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(rq)))
	rr = *(*int32)(unsafe.Add(a, uint32(eZ)))
	rs = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	rt = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	ru = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	e0 = rr
	cD = ru
	kW = rs
	kX = rt
	goto fw
x:
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = k7
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU + 4
	rV = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = k4
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = k5
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = k6
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY + 16
	k8 = 0
	goto w
fx:
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry - 4
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	gZ = rB
	goto fy
fz:
	rD = base.B2i32(uint32(cD) < 5)
	if uint32(cD) < 5 {
		goto fL
	}
	kY = 40
fM:
	e1 = kY
	e2 = rD
	goto fA
fL:
	kY = cD<<3 + 20
	goto fM
fB:
	m.StepsLeft = b - 1
	rF = Fn4357(m, e0, 8, e1)
	a = m.M
	b = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		k4 = e0
		k5 = e1
		k6 = e2
		k7 = 0
		goto x
	}
	bi = rF
	goto fC
fD:
	k0 = bi + 12
	*(*int64)(unsafe.Add(a, uint32(k0))) = 2
	k1 = k0
	goto fE
fF:
	if e2 != 0 {
		goto v
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if rJ&16777216 != 0 {
		goto fN
	}
	k2 = 17959920
fO:
	g0 = k2
	g1 = bi + 16
	goto fG
fN:
	k2 = 17959808
	goto fO
fH:
	m.StepsLeft = b - 1
	rL = Fn7340(m, g1, g0, cD)
	a = m.M
	b = m.StepsLeft
	k3 = 1
	rM = m.G1
	if rM == k3 {
		k4 = bi
		k5 = g0
		k6 = g1
		k7 = k3
		goto x
	}
	goto fI
fJ:
	rO = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = rO | 32768
	goto v
fK:
	k8 = bi
	goto w
cB:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)+236))
	g2 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if g2&8192 != 0 {
		goto fP
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(e4+20)))
	la = e4 + 12
	r2 = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = la
	lc = r1
	ld = r2
fQ:
	aS = ld
	g3 = lb
	aJ = lc
	as = g2
	goto cC
fP:
	k9 = int32(uint32(g2) >> 15)
	lb = k9
	lc = e4 + 12
	ld = k9 & 127
	goto fQ
cD:
	m.StepsLeft = b - 1
	Fn4692(m, aS, aJ, Z)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aS
		s = Z
		t = am
		u = N
		v = ax
		w = ar
		x = g3
		y = aJ
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 30
		goto a
	}
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(N)+228)) = N + 236
	e5 = base.B2i32(Z == 0)
	goto cG
cH:
	if e5 != 0 {
		du = e5
		goto i
	}
	le = Z & 3
	if le != 0 {
		du = le
		goto i
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	g4 = r7 & 8
	if g4 != 0 {
		du = g4
		goto i
	}
	g5 = g4
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn8322(m, Z)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aS
		s = Z
		t = am
		u = N
		v = ax
		w = ar
		x = g5
		y = aJ
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 31
		goto a
	}
	goto cK
cL:
	sb = m.G1
	if sb == 2 {
		goto fR
	}
	e6 = Z
fS:
	si = m.G1
	sj = m.G1
	if sj == 2 {
		goto fT
	}
	lf = 0
fU:
	if base.B2i32(si == 0)|base.B2i32(lf == 0) != 0 {
		goto fV
	}
fW:
	sr = m.G1
	if sr == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	sC = m.G1
	if sC == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aS
		s = Z
		t = am
		u = N
		v = ax
		w = ar
		x = du
		y = aJ
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 32
		goto a
	}
	g6 = lh
	goto cM
fR:
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se - 4
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	e6 = sh
	goto fS
fY:
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(st))) = 0
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	lg = 4
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + lg
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = e6
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB + lg
	lh = 0
	goto y
fT:
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm - 4
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	lf = sp
	goto fU
fV:
	m.StepsLeft = b - 1
	Fn6521(m, e6)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		goto fY
	}
	goto fW
fX:
	lh = e6
	goto y
cN:
	if ar != 0 {
		g8 = aS
		lk = g6
		goto cR
	}
	sE = base.B2i32(ax&1 == 0)
	if ax&1 == 0 {
		hs = aS
		ht = ax
		hu = ar
		lF = sE
		a9 = aJ
		b4 = aw
		goto dh
	}
	li = *(*int32)(unsafe.Add(a, uint32(af)))
	sF = base.B2i32(ad != li)
	if ad != li {
		fg = aS
		dz = Z
		fh = ax
		fi = ar
		lP = sF
		fj = aJ
		fk = aw
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = Z
	dv = N - -64
	goto cO
cP:
	lj = 1
	m.StepsLeft = b - 1
	sH = Fn5308(m, P, R, Q, 48, lj, dv)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == lj {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aS
		s = Z
		t = am
		u = N
		v = ax
		w = ar
		x = dv
		y = aJ
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 33
		goto a
	}
	g7 = sH
	goto cQ
cS:
	e7 = lk
	goto cT
cU:
	if e7 != 0 {
		he = g8
		hf = ax
		lp = e7
		hg = aJ
		goto cY
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(N)+244))
	if g9 != 0 {
		goto fZ
	}
	ll = ax
	lm = aJ
f0:
	ln = 1
	*(*int32)(unsafe.Add(a, uint32(N)+128)) = ar<<(uint(ln)%32) | ln
	hc = g9
	e8 = ll
	dw = N + 128
	e9 = lm
	goto cV
fZ:
	ha = Y + 12
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb+4))) = g9
	sM = *(*int32)(unsafe.Add(a, uint32(N)+252))
	*(*int32)(unsafe.Add(a, uint32(ha))) = sM
	sN = *(*int32)(unsafe.Add(a, uint32(N)+244))
	*(*int32)(unsafe.Add(a, uint32(sN+8))) = hb
	ll = ha
	lm = hb
	goto f0
cW:
	lo = 1
	m.StepsLeft = b - 1
	sP = Fn5308(m, P, R, Q, 26, lo, dw)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == lo {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = hc
		s = Z
		t = am
		u = N
		v = e8
		w = ar
		x = dw
		y = e9
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 34
		goto a
	}
	hd = sP
	goto cX
cZ:
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = 3
	fa = N + 144
	goto c0
c1:
	lq = 1
	m.StepsLeft = b - 1
	sU = Fn5308(m, P, R, Q, 16, lq, fa)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == lq {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = he
		s = Z
		t = am
		u = N
		v = hf
		w = ar
		x = fa
		y = hg
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 35
		goto a
	}
	cE = sU
	goto c2
c3:
	hh = Y + 12
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(cE+8))) = hi
	*(*int32)(unsafe.Add(a, uint32(hh))) = cE
	lr = hi + 4
	*(*int32)(unsafe.Add(a, uint32(lr))) = cE
	a8 = hh
	hj = lr
	hk = hi
	goto c4
c5:
	ls = 0
	m.StepsLeft = b - 1
	sY = Fn5305(m, P, R, Q, 57, ls, ls)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = cE
		s = Z
		t = am
		u = N
		v = a8
		w = ar
		x = hj
		y = hk
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 36
		goto a
	}
	b3 = sY
	goto c6
c7:
	lt = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(lt+4))) = b3
	*(*int32)(unsafe.Add(a, uint32(b3+8))) = lt
	*(*int32)(unsafe.Add(a, uint32(a8))) = b3
	hl = *(*int32)(unsafe.Add(a, uint32(N)+244))
	if hl != 0 {
		goto f1
	}
f2:
	dx = ar<<1 + 3
	cF = base.B2i32(aw == 0)
	dy = hl
	goto c8
f1:
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = hl
	s1 = *(*int32)(unsafe.Add(a, uint32(N)+252))
	*(*int32)(unsafe.Add(a, uint32(a8))) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(N)+244))
	*(*int32)(unsafe.Add(a, uint32(s2+8))) = b3
	goto f2
c9:
	lu = s3
	goto da
db:
	s4 = m.G1
	if base.B2i32(s4 == 0)|base.B2i32(an == 37) != 0 {
		goto f3
	}
	hm = dx
f4:
	s7 = m.G1
	if s7 == 0 {
		cG = hm
		hn = a8
		ho = cF
		hp = dy
		goto q
	}
	fb = hm
	goto dc
f3:
	lv = 0
	lw = 1
	m.StepsLeft = b - 1
	s5 = Fn5346(m, P, R, Q, 169, dx, lv, lw, lv)
	a = m.M
	b = m.StepsLeft
	s6 = m.G1
	if s6 == lw {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = dx
		s = Z
		t = am
		u = N
		v = a8
		w = ar
		x = cF
		y = dy
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 37
		goto a
	}
	hm = s5
	goto f4
dd:
	lx = 0
	ly = 1
	m.StepsLeft = b - 1
	s9 = Fn5346(m, P, R, Q, 168, fb, lx, ly, lx)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == ly {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = fb
		s = Z
		t = am
		u = N
		v = a8
		w = ar
		x = cF
		y = dy
		z = R
		A = as
		B = ag
		C = aw
		D = ao
		E = ap
		F = ad
		G = 38
		goto a
	}
	lz = s9
	goto de
df:
	hq = Y + 12
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr+4))) = cG
	*(*int32)(unsafe.Add(a, uint32(cG+8))) = hr
	*(*int32)(unsafe.Add(a, uint32(hq))) = cG
	*(*int32)(unsafe.Add(a, uint32(N)+244)) = 0
	lA = N + 240
	*(*int32)(unsafe.Add(a, uint32(N)+252)) = lA
	lB = hr
	lC = hq
	lD = lA
	lE = 1
	goto dg
di:
	*(*int32)(unsafe.Add(a, uint32(N)+112)) = 3
	fc = N + 112
	goto dj
dk:
	lG = 1
	m.StepsLeft = b - 1
	te = Fn5308(m, P, R, Q, 16, lG, fc)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == lG {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = hs
		s = Z
		t = am
		u = N
		v = ht
		w = hu
		x = fc
		y = a9
		z = R
		A = as
		B = ag
		C = b4
		D = ao
		E = ap
		F = ad
		G = 39
		goto a
	}
	cH = te
	goto dl
dm:
	hv = Y + 12
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(cH+8))) = hw
	*(*int32)(unsafe.Add(a, uint32(hv))) = cH
	lH = hw + 4
	*(*int32)(unsafe.Add(a, uint32(lH))) = cH
	aT = hv
	hx = hw
	hy = lH
	goto dn
do:
	lI = 0
	m.StepsLeft = b - 1
	ti = Fn5305(m, P, R, Q, 57, lI, lI)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aT
		s = Z
		t = am
		u = N
		v = hx
		w = cH
		x = hy
		y = a9
		z = R
		A = as
		B = ag
		C = b4
		D = ao
		E = ap
		F = ad
		G = 40
		goto a
	}
	cI = ti
	goto dp
dq:
	hz = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(cI+8))) = hz
	*(*int32)(unsafe.Add(a, uint32(aT))) = cI
	*(*int32)(unsafe.Add(a, uint32(hz+4))) = cI
	*(*int32)(unsafe.Add(a, uint32(N)+96)) = Z
	b5 = hz
	fd = N + 96
	goto dr
ds:
	lJ = 1
	m.StepsLeft = b - 1
	tm = Fn5308(m, P, R, Q, 7, lJ, fd)
	a = m.M
	b = m.StepsLeft
	tn = m.G1
	if tn == lJ {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aT
		s = Z
		t = am
		u = N
		v = b5
		w = cI
		x = fd
		y = a9
		z = R
		A = as
		B = ag
		C = b4
		D = ao
		E = ap
		F = ad
		G = 41
		goto a
	}
	ba = tm
	goto dt
du:
	hA = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = hA
	*(*int32)(unsafe.Add(a, uint32(aT))) = ba
	*(*int32)(unsafe.Add(a, uint32(hA+4))) = ba
	cJ = hA
	b6 = base.B2i32(b4 == 0)
	goto dv
dw:
	if b6 != 0 {
		hC = aT
		lM = b4
		goto dA
	}
	fe = 1
	goto dx
dy:
	lK = 0
	lL = 1
	m.StepsLeft = b - 1
	tr = Fn5346(m, P, R, Q, 171, 5, lK, lL, lK)
	a = m.M
	b = m.StepsLeft
	ts = m.G1
	if ts == lL {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = aT
		s = ba
		t = am
		u = N
		v = b5
		w = cJ
		x = b6
		y = a9
		z = R
		A = as
		B = ag
		C = fe
		D = ao
		E = ap
		F = ad
		G = 42
		goto a
	}
	hB = tr
	goto dz
dB:
	ff = lM
	goto dC
dD:
	lN = 0
	lO = 1
	m.StepsLeft = b - 1
	tw = Fn5346(m, P, R, Q, 170, 5, lN, lO, lN)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == lO {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = hC
		s = ba
		t = am
		u = N
		v = b5
		w = cJ
		x = b6
		y = a9
		z = R
		A = as
		B = ag
		C = ff
		D = ao
		E = ap
		F = ad
		G = 43
		goto a
	}
	hD = tw
	goto dE
dG:
	tA = *(*int32)(unsafe.Add(a, _consts[15]))
	fl = tA
	goto dH
dI:
	lQ = 0
	tC = m.G1
	if tC == 2 {
		goto f5
	}
	b7 = dz
	cK = fl
f6:
	tJ = m.G1
	if tJ == 2 {
		goto f7
	}
	lS = lQ
f8:
	tQ = m.G1
	if tQ != 0 {
		goto f9
	}
	lT = base.B2i32(b7 == 0)
ga:
	tR = m.G1
	if tR == 0 {
		goto gb
	}
gc:
	tS = m.G1
	lU = 0
	if base.B2i32(tS == lU)|base.B2i32(lS == lU) != 0 {
		goto gd
	}
c:
	tU = m.G1
	if tU == 0 {
		goto ge
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	t4 = m.G1
	if t4 == 1 {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = fg
		s = dz
		t = am
		u = N
		v = fh
		w = fi
		x = fl
		y = fj
		z = R
		A = as
		B = ag
		C = fk
		D = ao
		E = ap
		F = ad
		G = 44
		goto a
	}
	hE = lW
	goto dJ
f5:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 8
	tG = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(tG)))
	tH = *(*int32)(unsafe.Add(a, uint32(lR)))
	tI = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	b7 = tH
	cK = tI
	goto f6
gf:
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tW))) = 0
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 4
	t0 = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = b7
	*(*int32)(unsafe.Add(a, uint32(lV)+4)) = cK
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + 8
	lW = 0
	goto z
f7:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	lS = tP
	goto f8
f9:
	lT = lQ
	goto ga
gb:
	if lT != 0 {
		goto c
	}
	if b7&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = cK
	if cK == 0 {
		goto c
	}
	if cK&3 != 0 {
		goto c
	}
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn4361(m, b7, cK)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		goto gf
	}
	goto c
ge:
	lW = b7
	goto z
dK:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = hE
	fm = N + 80
	goto dL
dM:
	lX = 1
	m.StepsLeft = b - 1
	t7 = Fn5308(m, P, R, Q, 7, lX, fm)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == lX {
		i = P
		j = Q
		k = af
		l = ai
		n = aj
		o = ak
		p = Y
		q = al
		r = fg
		s = dz
		t = am
		u = N
		v = fh
		w = fi
		x = fm
		y = fj
		z = R
		A = as
		B = ag
		C = fk
		D = ao
		E = ap
		F = ad
		G = 45
		goto a
	}
	lY = t7
	goto dN
dO:
	hF = Y + 12
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(b8+8))) = hG
	*(*int32)(unsafe.Add(a, uint32(hF))) = b8
	*(*int32)(unsafe.Add(a, uint32(hG+4))) = b8
	lZ = ag - 1
	l8 = hG
	l9 = hF
	goto dP
dQ:
	ma = bv
	goto dR
dT:
	mz = mn
	goto dU
dV:
	fu = ft + 1
	fv = *(*int32)(unsafe.Add(a, uint32(dA)))
	mA = base.B2i32(uint32(fu) < uint32(fv))
	if uint32(fu) < uint32(fv) {
		d = aA
		e = aB
		K = dA
		H = bH
		I = bI
		J = bJ
		g = aC
		h = bK
		iN = cL
		ae = fu
		aE = bL
		c = ac
		aq = b9
		av = aO
		c0 = bM
		O = bN
		iO = bO
		f = aD
		aF = fv
		iP = mA
		T = bb
		L = bP
		iQ = bQ
		cd = bR
		goto I
	}
	hJ = fu
	cM = fv
	cN = mA
	goto dW
dX:
	if aO == 0 {
		dF = ac
		goto d
	}
	fw = base.B2i32(b9&1 == 0)
	goto dY
dZ:
	if fw != 0 {
		mI = fw
		hR = cL
		hS = hJ
		hT = b9
		goto d4
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+244))
	if hK != 0 {
		goto gg
	}
	mB = cL
	mC = b9
gh:
	mD = 1
	mE = aO<<(uint(mD)%32) | mD
	*(*int32)(unsafe.Add(a, uint32(ac))) = mE
	hN = mE
	hO = mB
	hP = hK
	hQ = mC
	goto d0
gg:
	hL = aC + 12
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM+4))) = hK
	uf = *(*int32)(unsafe.Add(a, uint32(ac)+252))
	*(*int32)(unsafe.Add(a, uint32(hL))) = uf
	ug = *(*int32)(unsafe.Add(a, uint32(ac)+244))
	*(*int32)(unsafe.Add(a, uint32(ug+8))) = hM
	mB = hL
	mC = hM
	goto gh
d1:
	mF = 1
	m.StepsLeft = b - 1
	ui = Fn5308(m, aA, aD, aB, 26, mF, ac)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == mF {
		i = aA
		j = aB
		k = hN
		l = bH
		n = bI
		o = bJ
		p = aC
		q = bK
		r = hO
		s = hP
		t = bL
		u = ac
		v = hQ
		w = aO
		x = bM
		y = bO
		z = aD
		A = cM
		B = cN
		C = bb
		D = bP
		E = bQ
		F = bR
		G = 46
		goto a
	}
	dB = ui
	goto d2
d3:
	mG = aC + 12
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(dB+8))) = mH
	*(*int32)(unsafe.Add(a, uint32(mG))) = dB
	*(*int32)(unsafe.Add(a, uint32(mH+4))) = dB
	dF = ac
	goto d
d5:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 3
	fx = ac + 16
	goto d6
d7:
	mJ = 1
	m.StepsLeft = b - 1
	un = Fn5308(m, aA, aD, aB, 16, mJ, fx)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == mJ {
		i = aA
		j = aB
		k = fx
		l = bH
		n = bI
		o = bJ
		p = aC
		q = bK
		r = hR
		s = hS
		t = bL
		u = ac
		v = hT
		w = aO
		x = bM
		y = bO
		z = aD
		A = cM
		B = cN
		C = bb
		D = bP
		E = bQ
		F = bR
		G = 47
		goto a
	}
	cO = un
	goto d8
d9:
	hU = aC + 12
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(cO+8))) = hV
	*(*int32)(unsafe.Add(a, uint32(hU))) = cO
	mK = hV + 4
	*(*int32)(unsafe.Add(a, uint32(mK))) = cO
	dC = mK
	ca = hU
	hW = hV
	goto ea
eb:
	mL = 0
	m.StepsLeft = b - 1
	ur = Fn5305(m, aA, aD, aB, 57, mL, mL)
	a = m.M
	b = m.StepsLeft
	us = m.G1
	if us == 1 {
		i = aA
		j = aB
		k = dC
		l = bH
		n = bI
		o = bJ
		p = aC
		q = bK
		r = ca
		s = cO
		t = bL
		u = ac
		v = hW
		w = aO
		x = bM
		y = bO
		z = aD
		A = cM
		B = cN
		C = bb
		D = bP
		E = bQ
		F = bR
		G = 48
		goto a
	}
	cb = ur
	goto ec
ed:
	dD = cb
	hY = hW
	mN = dC
	goto eg
ee:
	*(*int32)(unsafe.Add(a, uint32(cb+4))) = hX
	uv = *(*int32)(unsafe.Add(a, uint32(ac)+252))
	*(*int32)(unsafe.Add(a, uint32(ca))) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(ac)+244))
	*(*int32)(unsafe.Add(a, uint32(uw+8))) = cb
	goto ef
eh:
	mO = ut
	goto ei
ej:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(bN == 49) != 0 {
		goto gi
	}
	dE = dD
gj:
	uA = m.G1
	if uA == 0 {
		goto gk
	}
	fy = dE
	goto ek
gi:
	mP = 0
	mQ = 1
	m.StepsLeft = b - 1
	uy = Fn5346(m, aA, aD, aB, 169, dD, mP, mQ, mP)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == mQ {
		i = aA
		j = aB
		k = dC
		l = bH
		n = bI
		o = bJ
		p = aC
		q = bK
		r = ca
		s = dD
		t = bL
		u = ac
		v = hY
		w = aO
		x = bM
		y = bO
		z = aD
		A = cM
		B = cN
		C = bb
		D = bP
		E = bQ
		F = bR
		G = 49
		goto a
	}
	dE = uy
	goto gj
gk:
	mR = aC + 12
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(dE+8))) = mS
	*(*int32)(unsafe.Add(a, uint32(mR))) = dE
	*(*int32)(unsafe.Add(a, uint32(mS+4))) = dE
	dF = ac
	goto d
el:
	mT = 0
	mU = 1
	m.StepsLeft = b - 1
	uC = Fn5346(m, aA, aD, aB, 168, fy, mT, mU, mT)
	a = m.M
	b = m.StepsLeft
	uD = m.G1
	if uD == mU {
		i = aA
		j = aB
		k = dC
		l = bH
		n = bI
		o = bJ
		p = aC
		q = bK
		r = ca
		s = fy
		t = bL
		u = ac
		v = hY
		w = aO
		x = bM
		y = bO
		z = aD
		A = cM
		B = cN
		C = bb
		D = bP
		E = bQ
		F = bR
		G = 50
		goto a
	}
	fz = uC
	goto em
en:
	mV = aC + 12
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(fz+8))) = mW
	*(*int32)(unsafe.Add(a, uint32(mV))) = fz
	*(*int32)(unsafe.Add(a, uint32(mW+4))) = fz
	goto eo
ep:
	m.G0 = dF + 256
	goto eq
}
func Fn5512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, lT, lU, lV, lW, lX, W, lY, lZ, l7, l8, l9, ma, mb, mc, md int32
	var me, mf, mg, mh, mi, mj, ab, L, ag, G, ah, B, ai, hx, hy, hz int32
	var hA, hB, hC, hD, hE, mk, ml, mm, mn, mo, mp, mq, N, mr, ms, a0 int32
	var aG, hF, av, bu, dI, ay, hG, mt, dJ, b8, mu, hH, b9, ca, bv, dK int32
	var hI, hJ, hK, hL, cb, dL, dM, dN, mv, dO, cc, mw, hM, cd, dP, ce int32
	var cf, mx, cg, dQ, hN, my, hO, bw, a1, hP, hQ, aj, ac, ak, t, C int32
	var D, O, P, mz, a2, a3, hR, hS, hT, aH, mA, mB, mC, mD, mE, mF int32
	var mG, dR, hU, hV, hW, hX, hY, hZ, dS, dT, dU, dV, bx, ch, mH, h0 int32
	var dW, mI, ci, mJ, dX, h1, h2, cj, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var mK, h3, mL, mM, aI, d6, h4, by, d7, bz, h5, h6, h7, mN, h8, mO int32
	var ck, mP, h9, ia, mQ, ib, cl, cm, a4, az, aN, bA, mR, d8, d9, cn int32
	var ic, id, ie, ig, ih, ea, ii, ij, eb, ik, il, ec, im, in, mS, co int32
	var io, mT, ed, mU, mV, mW, mX, mY, ee, mZ, m0, m1, aO, ef, eg, m2 int32
	var m3, m4, m5, m6, m7, m8, eh, m9, ip, na, nb, aP, nc, ei, nd, ej int32
	var iq, ir, is, it, iu, iv, iw, ix, cp, iy, ne, ek, nf, ng, iz, nh int32
	var ni, iA, iB, iC, iD, nj, nk, nl, nm, nn, no, el, np, nq, nr, iE int32
	var iF, ns, em, nt, nu, iG, iH, iI, cq, nv, nw, iJ, iK, en, iL, iM int32
	var iN, eo, ep, cr, nx, ny, nz, nA, nB, nC, eq, nD, nE, nF, er, bB int32
	var es, nG, nH, nI, nJ, nK, nL, nM, iO, nN, iP, et, nO, iQ, nP, nQ int32
	var nR, nS, nT, nU, nV, nW, eu, nX, nY, nZ, iR, n0, iS, iT, ev, ew int32
	var ex, n1, n2, cs, n3, n4, n5, bC, n6, iU, iV, a5, ey, iW, ct, ez int32
	var cu, iX, eA, eB, n7, iY, n8, cv, n9, iZ, cw, cx, bD, eC, oa, i0 int32
	var ob, oc, a6, od, eD, eE, cy, bE, eF, oe, i1, of, og, bF, oh, i2 int32
	var cz, eG, i3, eH, cA, eI, i4, eJ, eK, oi, i5, oj, eL, ok, eM, cB int32
	var eN, eO, ol, i6, om, on, bG, oo, i7, i8, bH, eP, i9, eQ, cC, eR int32
	var ja, jb, eS, op, oq, or, eT, os, eU, ot, jc, eV, eW, jd, cD, eX int32
	var eY, eZ, ou, ov, ow, bI, ox, je, jf, X, cE, ao, al, aw, aQ, J int32
	var jg, jh, bJ, Q, aA, Z, aa, aB, aC, oy, oz, oA, oB, ji, bK, a7 int32
	var ap, oC, jj, oD, oE, oF, oG, oH, cF, oI, jk, oJ, oK, bL, oL, e0 int32
	var e1, jl, jm, jn, jo, e2, cG, cH, cI, oM, jp, oN, jq, oO, oP, a8 int32
	var oQ, e3, e4, jr, e5, oR, cJ, oS, js, oT, oU, aR, oV, e6, e7, jt int32
	var e8, e9, fa, oW, oX, oY, aq, oZ, ju, jv, o0, o1, fb, fc, o2, jw int32
	var fd, o3, jx, jy, jz, jA, jB, jC, jD, fe, jE, cK, o4, o5, ff, cL int32
	var fg, o6, jF, o7, o8, a9, o9, fh, fi, pa, fj, fk, fl, pb, jG, pc int32
	var pd, bM, pe, jH, jI, z, ad, aJ, R, ae, bN, A, jJ, jK, jL, K int32
	var am, H, I, ba, bO, pf, pg, ph, pi, pj, cM, bb, ar, pk, pl, pm int32
	var pn, cN, po, pp, pq, fm, cO, fn, pr, ps, pt, as, pu, pv, jM, jN int32
	var jO, fo, pw, jP, fp, fq, fr, px, jQ, py, pz, bc, pA, jR, fs, ft int32
	var cP, bP, fu, fv, pB, jS, pC, pD, bQ, pE, fw, fx, pF, jT, jU, jV int32
	var jW, jX, cQ, S, cR, cS, bd, pG, cT, pH, cU, pI, jY, pJ, pK, aS int32
	var pL, fy, fz, jZ, fA, fB, fC, pM, j0, pN, pO, an, pP, j1, j2, pQ int32
	var pR, fD, fE, pS, j3, fF, j4, j5, j6, j7, j8, fG, fH, fI, fJ, pT int32
	var j9, pU, pV, bR, pW, fK, fL, ka, kb, kc, kd, bS, fM, fN, bT, bU int32
	var pX, pY, ke, cV, pZ, kf, p0, p1, aK, p2, fO, fP, kg, p3, kh, fQ int32
	var fR, be, fS, p4, ki, p5, p6, aL, p7, fT, kj, p8, kk, fU, fV, p9 int32
	var kl, qa, qb, bV, qc, km, kn, v, bf, at, E, T, aM, y, fW, ko int32
	var fX, u, U, w, x, bW, fY, qd, qe, cW, qf, qg, qh, kp, qi, qj int32
	var cX, bg, cY, bh, cZ, qk, ql, qm, F, qn, c0, au, qo, kq, kr, c1 int32
	var aD, qp, ks, qq, qr, aT, qs, fZ, f0, kt, f1, f2, f3, qt, qu, qv int32
	var af, qw, ku, qx, f4, f5, qy, f6, qz, kv, c2, c3, c4, qA, c5, qB int32
	var bX, kw, kx, f7, f8, c6, qC, c7, qD, ky, qE, qF, bi, qG, f9, kz int32
	var ga, gb, kA, kB, kC, kD, c8, c9, gc, da, qH, bY, qI, kE, qJ, qK int32
	var gd, qL, ge, gf, gg, gh, gi, qM, gj, qN, kF, qO, qP, kG, kH, kI int32
	var kJ, bZ, kK, kL, qQ, gk, gl, kM, kN, kO, kP, kQ, db, kR, kS, aE int32
	var dc, aF, qR, kT, dd, aU, de, qS, df, qT, kU, qU, qV, bj, qW, kV int32
	var gm, kW, kX, gn, gp, b0, qX, kY, qY, qZ, b1, q0, kZ, k0, k1, k2 int32
	var k3, k4, k5, gq, bk, dg, q1, dh, q2, k6, k7, q3, gr, q4, q5, q6 int32
	var q7, q8, gs, q9, ra, rb, b2, k8, k9, rc, rd, re, rf, rg, rh, ri int32
	var la, rj, lb, rk, di, dj, rl, lc, gt, rm, rn, aV, ro, gu, ld, rp int32
	var le, lf, rq, rr, rs, rt, ru, rv, gv, rw, rx, ry, lg, rz, lh, li int32
	var dk, rA, rB, lj, dl, aW, rC, rD, rE, bl, rF, gw, gx, lk, gy, aX int32
	var gz, rG, ll, rH, rI, aY, rJ, gA, b3, dm, rK, lm, rL, ln, rM, rN int32
	var b4, rO, gB, gC, rP, lo, lp, lq, lr, ls, lt, lu, rQ, b5, gD, gE int32
	var dn, gF, rR, lv, rS, rT, bm, rU, do, gG, gH, lw, lx, ly, rV, bn int32
	var bo, bp, bq, br, bs, aZ, gI, lz, gJ, bt, dp, dq, dr, ds, dt, rW int32
	var du, rX, gK, lA, lB, dv, dw, gL, rY, rZ, r0, gM, gN, gO, r1, r2 int32
	var r3, gP, gQ, gR, gS, gT, gU, gV, b6, lC, gW, gX, gY, gZ, g0, g1 int32
	var g2, r4, lD, lE, lF, g3, g4, g5, g6, g7, g8, dx, g9, ha, b7, hb int32
	var hc, hd, he, hf, r5, lG, r6, hg, hh, r7, r8, r9, dy, lH, hi, dz int32
	var hj, dA, hk, dB, dC, hl, dD, hm, dE, dF, hn, ho, sa, sb, dG, sc int32
	var sd, se, hp, hq, hr, hs, ht, hu, hv, lI, lJ, lK, dH, lL, lM, lN int32
	var lO, lP, sf, lQ, hw, sg, sh, V, si, c, d, e, f, g, h, i int32
	var j, k, l, n, o, p, q, r, s, sj, sk, sl, sm, sn, so, Y int32
	var sp, sq, sr int32
	var lR, lS int64
	_ = mx
	ax = 0
	lT = m.G1
	if lT == 2 {
		goto n
	}
	ab = l0
	L = l1
	ag = l2
	G = l3
	ah = l4
	B = l5
	ai = l6
	hx = ax
	hy = ax
	hz = ax
	hA = ax
	hB = ax
	hC = ax
	hD = ax
	hE = ax
o:
	mk = m.G1
	if mk == 2 {
		goto p
	}
	N = ax
q:
	mr = m.G1
	if mr == 0 {
		goto r
	}
	aj = hx
	ac = hy
	ak = hz
	t = hA
	C = hB
	D = hC
	O = hD
	P = hE
s:
	mz = m.G1
	if mz == 0 {
		goto t
	}
	cj = ab
	dY = L
	dZ = ag
	d0 = ah
	d1 = B
	d2 = ai
	d3 = aj
	d4 = ac
	d5 = ak
u:
	mK = m.G1
	h3 = 0
	if base.B2i32(mK == h3)|base.B2i32(N == h3) != 0 {
		goto v
	}
w:
	mM = m.G1
	if mM == 0 {
		goto x
	}
	aI = cj
	d6 = dY
	h4 = dZ
	by = d0
	d7 = d1
	bz = d2
	h5 = d3
	h6 = d4
	h7 = d5
y:
	mN = m.G1
	if mN == 0 {
		goto z
	}
	cl = d6
	cm = h4
	a4 = d7
	az = h5
	aN = h6
	bA = h7
A:
	mR = m.G1
	if mR|cl == 0 {
		goto B
	}
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(N == 1) != 0 {
		goto C
	}
	em = aN
D:
	nt = m.G1
	if nt == 0 {
		goto E
	}
	iH = cl
F:
	iI = iH
	cq = em
G:
	nv = m.G1
	if nv == 0 {
		goto H
	}
	eo = iI
	ep = cm
	cr = bA
I:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(N == 2) != 0 {
		goto J
	}
	iS = eo
K:
	iT = iS
	ev = ep
	ew = cq
	ex = cr
L:
	n1 = m.G1
	if n1 == 0 {
		goto M
	}
	cs = iT
N:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(N == 3) != 0 {
		goto O
	}
	bC = az
P:
	n6 = m.G1
	if n6 == 0 {
		goto Q
	}
	a5 = aI
	ey = cs
	iW = ev
	ct = by
	ez = a4
	cu = bz
	iX = bC
	eA = ew
	eB = ex
R:
	n7 = m.G1
	if n7 == 0 {
		goto S
	}
	cw = ey
	cx = iW
	bD = ez
	eC = iX
T:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(N == 4) != 0 {
		goto U
	}
	a6 = eA
V:
	od = m.G1
	if od == 0 {
		goto W
	}
	cy = cw
	bE = eC
	eF = eB
X:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(N == 5) != 0 {
		goto Y
	}
	bF = a6
Z:
	oh = m.G1
	if oh == 0 {
		goto aa
	}
	cz = a5
	eG = cy
	i3 = cx
	eH = ct
	cA = bD
	eI = cu
	i4 = bE
	eJ = bF
	eK = eF
ab:
	oi = m.G1
	if oi == 0 {
		goto ac
	}
	cB = eG
	eN = i3
	eO = i4
ad:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(N == 6) != 0 {
		goto ae
	}
	bG = eO
af:
	oo = m.G1
	if oo == 0 {
		goto ag
	}
	bH = cz
	eP = cB
	i9 = eN
	eQ = eH
	cC = cA
	eR = eI
	ja = bG
	jb = eJ
	eS = eK
ah:
	op = m.G1
	if op == 0 {
		goto ai
	}
	cD = eP
	eX = i9
	eY = ja
	eZ = jb
aj:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(N == 7) != 0 {
		goto ak
	}
	bI = eY
al:
	ox = m.G1
	if ox == 0 {
		goto am
	}
	X = bH
	cE = cD
	ao = eX
	al = G
	aw = eQ
	aQ = cC
	J = eR
	jg = bI
	jh = eZ
	bJ = eS
	Q = t
	aA = N
	Z = C
	aa = D
	aB = O
	aC = P
an:
	oy = m.G1
	if oy == 0 {
		goto ao
	}
	bK = cE
	a7 = jg
	ap = jh
ap:
	oC = m.G1
	if bK != 0 {
		goto aq
	}
	jj = 1
ar:
	if jj != 0 {
		goto as
	}
at:
	oG = m.G1
	if oG == 0 {
		goto au
	}
	cF = bK
av:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(aA == 9) != 0 {
		goto aw
	}
	bL = a7
ax:
	oL = m.G1
	if oL == 0 {
		goto ay
	}
	jm = cF
	jn = aQ
	jo = bJ
az:
	e2 = jm
	cG = jn
	cH = bL
	cI = jo
aA:
	oM = m.G1
	if J != 0 {
		goto aB
	}
	jp = 1
aC:
	if jp != 0 {
		goto aD
	}
	e5 = cH
aE:
	oR = m.G1
	if oR == 0 {
		goto aF
	}
	cJ = e2
aG:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(aA == 11) != 0 {
		goto aH
	}
	aR = cG
aI:
	oV = m.G1
	if oV == 0 {
		goto aJ
	}
	e8 = cJ
	e9 = e5
	fa = cI
aK:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(aA == 12) != 0 {
		goto aL
	}
	aq = e9
aM:
	oZ = m.G1
	if oZ == 0 {
		goto aN
	}
	jA = e8
	jB = aR
	jC = fa
aO:
	jD = jA
	fe = jB
	jE = aq
	cK = jC
aP:
	o4 = m.G1
	if o4 == 0 {
		goto aQ
	}
	cL = jD
	fg = jE
aR:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(aA == 13) != 0 {
		goto aS
	}
	a9 = fg
aT:
	o9 = m.G1
	if o9 == 0 {
		goto aU
	}
	fj = cL
	fk = fe
	fl = ap
aV:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(aA == 14) != 0 {
		goto aW
	}
	bM = a9
aX:
	pe = m.G1
	if pe == 0 {
		goto aY
	}
	z = X
	ad = fj
	aJ = ao
	R = al
	ae = aw
	bN = fk
	A = J
	jJ = bM
	jK = fl
	jL = cK
	K = Q
	am = aA
	H = Z
	I = aa
	ba = aB
	bO = aC
aZ:
	pf = m.G1
	if pf == 0 {
		goto a0
	}
	cM = jJ
	bb = jK
	ar = jL
a1:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(am == 15) != 0 {
		goto a2
	}
a3:
	pm = m.G1
	if pm == 0 {
		goto a4
	}
	cN = bN
a5:
	po = m.G1
	if po == 0 {
		goto a6
	}
	cO = cN
	fn = cM
a7:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(am == 16) != 0 {
		goto a8
	}
	as = fn
a9:
	pu = m.G1
	if pu == 0 {
		goto ba
	}
	fp = cO
	fq = bb
	fr = bO
bb:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(am == 17) != 0 {
		goto bc
	}
	bc = fp
bd:
	pA = m.G1
	if pA == 0 {
		goto be
	}
	cP = aJ
	bP = fq
	fu = ba
	fv = fr
bf:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(am == 18) != 0 {
		goto bg
	}
	bQ = bc
bh:
	pE = m.G1
	if pE == 0 {
		goto bi
	}
	jU = cP
	jV = bP
	jW = fu
bj:
	jX = jU
	cQ = bQ
	S = as
	cR = jV
	cS = jW
	bd = fv
bk:
	pG = m.G1
	if pG != 0 {
		goto bl
	}
	cT = base.B2i32(A == 0)
bm:
	pH = m.G1
	if pH == 0 {
		goto bn
	}
	cU = cT
bo:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(am == 19) != 0 {
		goto bp
	}
	aS = cQ
bq:
	pL = m.G1
	if pL == 0 {
		goto br
	}
	fA = cU
	fB = cR
	fC = cS
bs:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(am == 20) != 0 {
		goto bt
	}
	an = fB
bu:
	pP = m.G1
	if pP == 0 {
		goto bv
	}
	fG = fA
	fH = aS
	fI = fC
	fJ = bd
bw:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(am == 21) != 0 {
		goto bx
	}
	bR = an
by:
	pW = m.G1
	if pW == 0 {
		goto bz
	}
	kb = fG
	kc = fH
	kd = fI
bA:
	bS = kb
	fM = kc
	fN = bR
	bT = kd
	bU = fJ
bB:
	pX = m.G1
	if pX == 0 {
		goto bC
	}
	cV = ad
bD:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(am == 22) != 0 {
		goto bE
	}
	aK = fN
bF:
	p2 = m.G1
	if p2 == 0 {
		goto bG
	}
	fR = cV
	be = fM
	fS = ar
bH:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(am == 23) != 0 {
		goto bI
	}
	aL = aK
bJ:
	p7 = m.G1
	if p7 == 0 {
		goto bK
	}
	fU = fR
	fV = fS
bL:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(am == 24) != 0 {
		goto bM
	}
	bV = S
bN:
	qc = m.G1
	if qc == 0 {
		goto bO
	}
	v = z
	bf = fU
	at = bS
	E = R
	T = ae
	aM = be
	y = A
	fW = bV
	ko = aL
	fX = fV
	u = K
	U = am
	w = H
	x = I
	bW = bT
	fY = bU
bP:
	qd = m.G1
	if qd == 0 {
		goto bQ
	}
	cW = ko
bR:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(U == 25) != 0 {
		goto bS
	}
bT:
	qh = m.G1
	if qh == 0 {
		goto bU
	}
	cX = bf
	bg = fW
	cY = cW
	bh = fX
	cZ = fY
bV:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(U == 26) != 0 {
		goto bW
	}
	F = cZ
bX:
	qn = m.G1
	if qn == 0 {
		goto bY
	}
	c0 = cX
	au = cY
bZ:
	qo = m.G1
	if qo == 0 {
		goto b0
	}
	c1 = c0
	aD = bW
b1:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(U == 27) != 0 {
		goto b2
	}
	aT = aM
b3:
	qs = m.G1
	if qs == 0 {
		goto b4
	}
	f1 = c1
	f2 = bg
	f3 = bh
b5:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(U == 28) != 0 {
		goto b6
	}
	af = f2
b7:
	qw = m.G1
	if qw == 0 {
		goto b8
	}
	c2 = f1
	c3 = aT
	c4 = f3
b9:
	qA = m.G1
	if qA == 0 {
		goto ca
	}
	c5 = c2
cb:
	qB = m.G1
	if qB == 0 {
		goto cc
	}
	bX = c3
	kw = c4
cd:
	kx = c5
	f7 = at
	f8 = af
	c6 = kw
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qC = m.G1
	if qC == 0 {
		goto cf
	}
	c7 = kx
cg:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(U == 29) != 0 {
		goto ch
	}
	bi = f8
ci:
	qG = m.G1
	if qG == 0 {
		goto cj
	}
	kA = c7
	kB = f7
	kC = c6
ck:
	kD = kA
	c8 = kB
	c9 = bX
	gc = bi
	da = kC
cl:
	qH = m.G1
	if qH == 0 {
		goto cm
	}
	bY = kD
cn:
	qI = m.G1
	if base.B2i32(qI == 0)|base.B2i32(U == 30) != 0 {
		goto co
	}
	gd = gc
cp:
	qL = m.G1
	if qL == 0 {
		kH = bY
		kI = c8
		kJ = c9
		bZ = gd
		kK = au
		kL = da
		goto cq
	}
	ge = bY
	gf = c8
	gg = c9
	gh = gd
	gi = da
cr:
	qM = m.G1
	if qM != 0 {
		goto cs
	}
	gj = 1
ct:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(U == 31) != 0 {
		goto cu
	}
	kG = gh
cv:
	kH = ge
	kI = gf
	kJ = gg
	bZ = kG
	kK = gj
	kL = gi
cq:
	qQ = m.G1
	if qQ == 0 {
		goto cw
	}
	kN = kH
	kO = kJ
	kP = kL
cx:
	kQ = kN
	db = kI
	kR = kO
	kS = bZ
	aE = kK
	dc = kP
	aF = aD
cy:
	qR = m.G1
	if qR == 0 {
		goto cz
	}
	dd = kQ
	aU = kR
	de = kS
cA:
	qS = m.G1
	if qS == 0 {
		goto cB
	}
	df = dd
cC:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(U == 32) != 0 {
		goto cD
	}
	bj = dc
cE:
	qW = m.G1
	if qW == 0 {
		goto cF
	}
	gn = df
	gp = db
	b0 = de
cG:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(U == 33) != 0 {
		goto cH
	}
	b1 = bj
cI:
	q0 = m.G1
	if q0 == 0 {
		goto cJ
	}
	k2 = gn
	k3 = gp
	k4 = b0
cK:
	k5 = k2
	gq = k3
	bk = k4
	dg = b1
cL:
	q1 = m.G1
	if q1 != 0 {
		goto cM
	}
	dh = base.B2i32(bk+1073741824 < 0)
cN:
	q2 = m.G1
	if dh|q2 == 0 {
		goto cO
	}
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(U == 34) != 0 {
		goto cP
	}
	lh = bk
cQ:
	li = dh
	dk = lh
cR:
	rA = m.G1
	if rA == 0 {
		goto cS
	}
	dl = li
	aW = gq
cT:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(U == 35) != 0 {
		goto cU
	}
	bl = aU
cV:
	rF = m.G1
	if rF == 0 {
		goto cW
	}
	gy = dl
	aX = dk
	gz = dg
cX:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(U == 36) != 0 {
		goto cY
	}
	aY = bl
cZ:
	rJ = m.G1
	if rJ == 0 {
		goto c0
	}
	b3 = gy
	dm = gz
c1:
	rK = m.G1
	if b3 != 0 {
		goto c2
	}
	lm = 1
c3:
	if lm != 0 {
		goto c4
	}
	lr = b3
	ls = aY
	lt = aX
	lu = dm
c5:
	rQ = m.G1
	if rQ != 0 {
		goto c6
	}
	b5 = T + 12
c7:
	gD = lr
	gE = lt
	dn = aE
	gF = lu
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(U == 38) != 0 {
		goto c9
	}
	bm = gE
da:
	rU = m.G1
	if rU == 0 {
		goto db
	}
	lw = gD
	lx = dn
	ly = gF
dc:
	rV = m.G1
	if rV == 0 {
		V = u
		goto b
	}
	bn = v
	bo = lw
	bp = aW
	bq = E
	br = T
	bs = b5
	aZ = y
	gI = bm
	lz = lx
	gJ = ly
	bt = u
	dp = U
	dq = w
	dr = x
	ds = aF
	dt = F
dd:
	rW = m.G1
	if rW != 0 {
		goto de
	}
	du = base.B2i32(aZ == 0)
df:
	rX = m.G1
	if rX == 0 {
		goto dg
	}
	dv = gI
	dw = du
	gL = gJ
dh:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(dp == 39) != 0 {
		goto di
	}
dj:
	r0 = m.G1
	if r0 == 0 {
		goto dk
	}
	gM = dv
	gN = dw
	gO = gL
dl:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(dp == 40) != 0 {
		goto dm
	}
dn:
	r3 = m.G1
	if r3 == 0 {
		V = bt
		goto b
	}
	gP = bn
	gQ = bo
	gR = bp
	gS = bq
	gT = br
	gU = bs
	gV = aZ
	b6 = gM
	lC = gN
	gW = gO
	gX = bt
	gY = dp
	gZ = dq
	g0 = dr
	g1 = ds
	g2 = dt
do:
	r4 = m.G1
	if r4 == 0 {
		goto dp
	}
	lE = lC
dq:
	lF = gP
	g3 = gQ
	g4 = gR
	g5 = gS
	g6 = gT
	g7 = gU
	g8 = gV
	dx = b6
	g9 = lE
	ha = gW
	b7 = gX
	hb = gY
	hc = gZ
	hd = g0
	he = g1
	hf = g2
dr:
	r5 = m.G1
	if r5 == 0 {
		goto ds
	}
	hh = lF
dt:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(hb == 41) != 0 {
		goto du
	}
dv:
	r9 = m.G1
	if r9 == 0 {
		goto dw
	}
	dy = hh
	lH = g3
	hi = g4
	dz = g5
	hj = g6
	dA = g7
	hk = g8
	dB = dx
	dC = g9
	hl = ha
	dD = b7
	hm = hb
	dE = hc
	dF = hd
	hn = he
	ho = hf
dx:
	sa = m.G1
	if sa == 0 {
		goto dy
	}
	dG = lH
dz:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(hm == 42) != 0 {
		goto dA
	}
dB:
	se = m.G1
	if se == 0 {
		V = dD
		goto b
	}
	hp = dy
	hq = dG
	hr = hi
	hs = dz
	ht = hj
	hu = dA
	hv = hk
	lI = dB
	lJ = dC
	lK = hl
	dH = dD
	lL = hm
	lM = dE
	lN = dF
	lO = hn
	lP = ho
dC:
	sf = m.G1
	if sf == 0 {
		goto dD
	}
	hw = lI
dE:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(lL == 43) != 0 {
		goto dF
	}
dG:
	V = dH
b:
	si = m.G1
	if si == 0 {
		goto dH
	}
dI:
	m.StepsLeft = b
	return
n:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 60
	lX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(W)))
	lZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	l8 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	l9 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	ma = *(*int32)(unsafe.Add(a, uint32(W)+24))
	mb = *(*int32)(unsafe.Add(a, uint32(W)+28))
	mc = *(*int32)(unsafe.Add(a, uint32(W)+32))
	md = *(*int32)(unsafe.Add(a, uint32(W)+36))
	me = *(*int32)(unsafe.Add(a, uint32(W)+40))
	mf = *(*int32)(unsafe.Add(a, uint32(W)+44))
	mg = *(*int32)(unsafe.Add(a, uint32(W)+48))
	mh = *(*int32)(unsafe.Add(a, uint32(W)+52))
	mi = *(*int32)(unsafe.Add(a, uint32(W)+56))
	mj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ab = lY
	L = mj
	ag = lZ
	G = l7
	ah = l8
	B = l9
	ai = ma
	hx = mb
	hy = mc
	hz = md
	hA = me
	hB = mf
	hC = mg
	hD = mh
	hE = mi
	goto o
a:
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = s
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 4
	so = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = r
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 60
	m.StepsLeft = b
	return
p:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	N = mq
	goto q
r:
	ms = m.G0
	a0 = ms - 272
	m.G0 = a0
	aG = *(*int32)(unsafe.Add(a, uint32(B - -64)))
	hF = 8
	av = *(*int32)(unsafe.Add(a, uint32(L+hF)))
	bu = *(*int32)(unsafe.Add(a, uint32(B+60)))
	dI = *(*int32)(unsafe.Add(a, uint32(bu+hF)))
	ay = *(*int32)(unsafe.Add(a, uint32(B+112)))
	hG = dI + ay<<2
	mt = *(*int32)(unsafe.Add(a, uint32(hG)))
	if uint32(mt) <= uint32(av) {
		goto dJ
	}
	hL = ay - 8
	if uint32(ay) < uint32(hL) {
		goto dK
	}
	cb = hL
dL:
	dL = ay
	dM = hG - 4
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dL) <= uint32(cb) {
		dO = cb
		goto d
	}
	dN = dL - 1
	mv = *(*int32)(unsafe.Add(a, uint32(dM)))
	if uint32(av) < uint32(mv) {
		dL = dN
		dM = dM - 4
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(B+112))) = dN
	bw = cb
	a1 = dN + aG
c:
	*(*int32)(unsafe.Add(a, uint32(a0)+256)) = a1
	hP = *(*int32)(unsafe.Add(a, uint32(L+4)))
	*(*int32)(unsafe.Add(a, uint32(a0)+260)) = hP
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	aj = hQ
	ac = hQ - 22
	ak = bw
	t = a0
	C = a1
	D = hP
	O = aG
	P = bu
	goto s
d:
	cc = a0 + 264
	mw = *(*int32)(unsafe.Add(a, uint32(bu)))
	hM = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	cd = 0
	dP = mw - 1
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(uint32(dP-cd)>>1) + cd
	cf = *(*int32)(unsafe.Add(a, uint32(hM+ce<<2)))
	if av == cf {
		goto dO
	}
	mx = base.B2i32(uint32(cf) < uint32(av))
	if uint32(cf) < uint32(av) {
		goto dP
	}
	cg = cd
dQ:
	if uint32(cf) < uint32(av) {
		goto dR
	}
	dQ = ce - 1
dS:
	if uint32(cg) <= uint32(dQ) {
		cd = cg
		dP = dQ
		goto dN
	}
	hN = cg - 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hN + aG
	my = *(*int32)(unsafe.Add(a, uint32(hM+hN<<2)))
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = av - my
dT:
	hO = *(*int32)(unsafe.Add(a, uint32(a0)+264))
	*(*int32)(unsafe.Add(a, uint32(B+112))) = hO - aG
	bw = dO
	a1 = hO
	goto c
dJ:
	dJ = ay + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(dJ) < uint32(b8) {
		goto dU
	}
dV:
	bw = b8
	a1 = ay + aG
	goto c
dW:
	hH = ay + 9
	if uint32(hH) < uint32(b8) {
		goto dX
	}
	b9 = b8
dY:
	if uint32(b9) <= uint32(dJ) {
		dO = b9
		goto d
	}
	ca = b9 - 1
	bv = ay
	dK = dI + ay<<2 + 4
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dK)))
	if uint32(av) < uint32(hI) {
		goto d0
	}
	if hI == av {
		goto d1
	}
	hK = bv + 1
	if ca != hK {
		bv = hK
		dK = dK + 4
		goto dZ
	}
	dO = ca
	goto d
dU:
	mu = *(*int32)(unsafe.Add(a, uint32(dJ<<2+dI)))
	if uint32(mu) <= uint32(av) {
		goto dW
	}
	goto dV
dX:
	b9 = hH
	goto dY
d0:
	*(*int32)(unsafe.Add(a, uint32(B+112))) = bv
	bw = ca
	a1 = bv + aG
	goto c
d1:
	hJ = bv + 1
	*(*int32)(unsafe.Add(a, uint32(B+112))) = hJ
	bw = ca
	a1 = hJ + aG
	goto c
dK:
	cb = 0
	goto dL
dO:
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(cc))) = aG + ce
	goto dT
dP:
	cg = ce + 1
	goto dQ
dR:
	dQ = dP
	goto dS
t:
	switch ac {
	case 0:
		z = ab
		ad = L
		aJ = ag
		R = G
		ae = ah
		bN = B
		A = ai
		jJ = aj
		jK = ac
		jL = ak
		K = t
		am = N
		H = C
		I = D
		ba = O
		bO = P
		goto aZ
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 77, 78, 79, 80, 81, 82:
		lF = ab
		g3 = L
		g4 = ag
		g5 = G
		g6 = ah
		g7 = B
		g8 = ai
		dx = aj
		g9 = ac
		ha = ak
		b7 = t
		hb = N
		hc = C
		hd = D
		he = O
		hf = P
		goto dr
	case 9:
		aI = ab
		d6 = L
		h4 = ag
		by = ah
		d7 = B
		bz = ai
		h5 = aj
		h6 = ac
		h7 = ak
		goto y
	case 18:
		X = ab
		cE = L
		ao = ag
		al = G
		aw = ah
		aQ = B
		J = ai
		jg = aj
		jh = ac
		bJ = ak
		Q = t
		aA = N
		Z = C
		aa = D
		aB = O
		aC = P
		goto an
	case 21:
		a5 = ab
		ey = L
		iW = ag
		ct = ah
		ez = B
		cu = ai
		iX = aj
		eA = ac
		eB = ak
		goto R
	case 42:
		cz = ab
		eG = L
		i3 = ag
		eH = ah
		cA = B
		eI = ai
		i4 = aj
		eJ = ac
		eK = ak
		goto ab
	case 54:
		v = ab
		bf = L
		at = ag
		E = G
		T = ah
		aM = B
		y = ai
		fW = aj
		ko = ac
		fX = ak
		u = t
		U = N
		w = C
		x = D
		bW = O
		fY = P
		goto bP
	case 59:
		bH = ab
		eP = L
		i9 = ag
		eQ = ah
		cC = B
		eR = ai
		ja = aj
		jb = ac
		eS = ak
		goto ah
	case 76:
	case 83:
		bn = ab
		bo = L
		bp = ag
		bq = G
		br = ah
		bs = B
		aZ = ai
		gI = aj
		lz = ac
		gJ = ak
		bt = t
		dp = N
		dq = C
		dr = D
		ds = O
		dt = P
		goto dd
	default:
		gP = ab
		gQ = L
		gR = ag
		gS = G
		gT = ah
		gU = B
		gV = ai
		b6 = aj
		lC = ac
		gW = ak
		gX = t
		gY = N
		gZ = C
		g0 = D
		g1 = O
		g2 = P
		goto do
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(L+20)))
	if a3 <= 0 {
		goto d2
	}
	hR = a3 & 7
	if 8 <= uint32(a3) {
		goto d3
	}
	hV = B
d4:
	hW = hV
	hX = hR
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = *(*int32)(unsafe.Add(a, uint32(hW+16)))
	hZ = hX - 1
	if hZ != 0 {
		hW = hY
		hX = hZ
		goto d5
	}
	dS = hY
	dT = a3
e:
	dU = a2 - 1
	dV = a2&2147483647 - 4
	bx = dS
	ch = dT
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 < 0 {
		goto d7
	}
	h0 = dU
d8:
	dW = h0 << 2
	mI = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	ci = *(*int32)(unsafe.Add(a, uint32(dW+mI)))
	mJ = base.B2i32(ci != -1)
	if ci != -1 {
		dy = ab
		lH = dU
		hi = mJ
		dz = G
		hj = dW
		dA = bx
		hk = dV
		dB = ch
		dC = ci
		hl = a2
		dD = t
		hm = N
		dE = C
		dF = D
		hn = O
		ho = P
		goto dx
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	h1 = 0
	h2 = base.B2i32(dX == h1)
	if h2 == h1 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a2
	cj = t + 16
	dY = dU
	dZ = h2
	d0 = dW
	d1 = dX
	d2 = dV
	d3 = ch
	d4 = ci
	d5 = a2
	goto u
d2:
	dS = B
	dT = 0
	goto e
d3:
	hS = a3 & 2147483640
	hT = B
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 16
	mA = *(*int32)(unsafe.Add(a, uint32(hT+aH)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA+aH)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB+aH)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC+aH)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD+aH)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE+aH)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF+aH)))
	dR = *(*int32)(unsafe.Add(a, uint32(mG+aH)))
	hU = hS - 8
	if hU != 0 {
		hS = hU
		hT = dR
		goto ea
	}
	if hR == 0 {
		dS = dR
		dT = a3
		goto e
	}
	hV = dR
	goto d4
d7:
	mH = *(*int32)(unsafe.Add(a, uint32(bx+92)))
	h0 = dV + mH
	goto d8
d9:
	bx = dX
	ch = ch + 1
	goto d6
v:
	m.StepsLeft = b - 1
	Fn3907(m, 16786152, cj)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		c = cj
		d = dY
		e = dZ
		f = G
		g = d0
		h = d1
		i = d2
		j = d3
		k = d4
		l = d5
		n = t
		o = C
		p = D
		q = O
		r = P
		s = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	h8 = *(*int32)(unsafe.Add(a, uint32(d7+84)))
	mO = *(*int32)(unsafe.Add(a, uint32(d6+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(h8+mO<<2-4)))
	if ck&1 != 0 {
		goto eb
	}
	m.StepsLeft = b - 1
	mP = Fn7835(m, ck)
	a = m.M
	b = m.StepsLeft
	h9 = mP
ec:
	ia = aI + 8
	mQ = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(mQ+104)))
	cl = base.B2i32(ib == 0)
	cm = h8
	a4 = h9
	az = ck
	aN = ib
	bA = ia
	goto A
eb:
	h9 = ck<<8 | 14
	goto ec
B:
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d9 <= d8 {
		co = d8
		goto f
	}
	if 174 < uint32(az) {
		goto ed
	}
	cn = az
ee:
	ic = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	id = 2
	ie = ic + d9<<(uint(id)%32)
	ig = 1
	ih = d9 - ig
	ea = cn & ih
	ii = *(*int32)(unsafe.Add(a, uint32(ie+ea<<(uint(id)%32))))
	if cn != int32(uint32(ii)>>(uint(ig)%32)) {
		goto ef
	}
	in = ea
eg:
	mS = *(*int32)(unsafe.Add(a, uint32(ic+in<<2)))
	*(*int32)(unsafe.Add(a, uint32(t+264))) = mS
	co = 1
f:
	io = base.B2i32(co == 0)
	if co == 0 {
		iI = io
		cq = aN
		goto G
	}
	iT = io
	ev = cm
	ew = aN
	ex = bA
	goto L
ed:
	cn = int32(uint32(az) >> 4)
	goto ee
ef:
	ij = ea
	eb = 1
	ik = ii
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ik&1 == 0 {
		co = d8
		goto f
	}
	il = 1
	ec = (ij + eb) & ih
	im = *(*int32)(unsafe.Add(a, uint32(ie+ec<<2)))
	if cn != int32(uint32(im)>>(uint(il)%32)) {
		ij = ec
		eb = eb + il
		ik = im
		goto eh
	}
	in = ec
	goto eg
C:
	ed = 0
	mU = m.G1
	if mU == 2 {
		goto ei
	}
	aO = 1
	ef = ed
	eg = ed
ej:
	m2 = m.G1
	if m2 == 2 {
		goto ek
	}
	eh = ed
el:
	m9 = m.G1
	ip = 0
	if base.B2i32(m9 == ip)|base.B2i32(eh == ip) != 0 {
		goto em
	}
	aP = eg
en:
	nc = m.G1
	if nc == 0 {
		goto eo
	}
	ei = ef
ep:
	nd = m.G1
	if nd == 0 {
		goto eq
	}
	cp = aO
	iy = ei
er:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(eh == 1) != 0 {
		goto es
	}
	iz = cp
et:
	nh = m.G1
	if nh == 0 {
		goto eu
	}
g:
	ni = m.G1
	if ni == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	iF = 1
	ns = m.G1
	if ns == iF {
		c = aI
		d = cl
		e = cm
		f = G
		g = by
		h = a4
		i = bz
		j = az
		k = aN
		l = bA
		n = t
		o = C
		p = D
		q = O
		r = P
		s = iF
		goto a
	}
	em = iE
	goto D
ei:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 12
	mY = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(mY)))
	mZ = *(*int32)(unsafe.Add(a, uint32(ee)))
	m0 = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	aO = mZ
	ef = m0
	eg = m1
	goto ej
i:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = iD
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(el))) = iA
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = iB
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = iC
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 12
	iE = 0
	goto h
ek:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	eh = m8
	goto el
em:
	m.StepsLeft = b - 1
	na = Fn4485(m, 16)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		iA = aO
		iB = ef
		iC = eg
		iD = 0
		goto i
	}
	aP = na
	goto en
eo:
	lR = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = lR
	*(*int64)(unsafe.Add(a, uint32(aP))) = lR
	ei = base.B2i32(aO <= 0)
	goto ep
eq:
	if ei != 0 {
		goto g
	}
	ej = 2
	iq = 3
	ir = int32(uint32(aO) >> (uint(iq) % 32))
	is = ir | int32(uint32(int32(uint32(aO)>>(uint(ej)%32))|aO|ir)>>(uint(ej)%32))
	it = 4
	iu = is | int32(uint32(is)>>(uint(it)%32))
	iv = iu | int32(uint32(iu)>>8)
	iw = int32(uint32(iv) >> 16)
	ix = (iv|iw)<<(uint(ej)%32) + it
	*(*int32)(unsafe.Add(a, uint32(aP))) = ix
	cp = ix << (uint(iq) % 32)
	iy = iw
	goto er
es:
	ek = 1
	m.StepsLeft = b - 1
	nf = Fn4369(m, ek, cp)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == ek {
		iA = cp
		iB = iy
		iC = aP
		iD = ek
		goto i
	}
	iz = nf
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = iz
	goto g
ev:
	iE = aP
	goto h
E:
	nu = *(*int32)(unsafe.Add(a, uint32(bA)))
	iG = nu + 104
	*(*int32)(unsafe.Add(a, uint32(iG))) = em
	iH = iG
	goto F
H:
	nw = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	iJ = nw + 92
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	en = 1
	iL = iK + en
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL
	iM = iK << (uint(en) % 32)
	iN = iM | en
	*(*int32)(unsafe.Add(a, uint32(t)+264)) = iN
	eo = iM
	ep = iL
	cr = iN
	goto I
J:
	ny = m.G1
	if ny == 2 {
		goto ew
	}
	er = cq
	bB = az
	es = cr
ex:
	nG = m.G1
	if nG == 2 {
		goto ey
	}
	iO = 0
ez:
	nN = m.G1
	if nN == 0 {
		goto eA
	}
	et = bB
eB:
	nO = m.G1
	iQ = 0
	if base.B2i32(nO == iQ)|base.B2i32(iO == iQ) != 0 {
		goto eC
	}
eD:
	nQ = m.G1
	if nQ == 0 {
		goto eE
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	n0 = m.G1
	if n0 == 1 {
		c = aI
		d = eo
		e = ep
		f = G
		g = by
		h = a4
		i = bz
		j = az
		k = cq
		l = cr
		n = t
		o = C
		p = D
		q = O
		r = P
		s = 2
		goto a
	}
	iS = iR
	goto K
ew:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 12
	nC = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(nC)))
	nD = *(*int32)(unsafe.Add(a, uint32(eq)))
	nE = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	er = nD
	bB = nE
	es = nF
	goto ex
eF:
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = 0
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 4
	nW = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = er
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = es
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 12
	iR = 0
	goto j
ey:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	iO = nM
	goto ez
eA:
	if 174 < uint32(bB) {
		goto eG
	}
	iP = bB
eH:
	et = iP
	goto eB
eG:
	iP = int32(uint32(bB) >> 4)
	goto eH
eC:
	m.StepsLeft = b - 1
	Fn7866(m, er, et, es)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == 1 {
		goto eF
	}
	goto eD
eE:
	iR = 1
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = a4
	n2 = *(*int32)(unsafe.Add(a, uint32(t)+264))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = n2
	cs = t + 32
	goto N
O:
	m.StepsLeft = b - 1
	n4 = Fn5308(m, aI, C, D, 36, 2, cs)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		c = aI
		d = cs
		e = ev
		f = G
		g = by
		h = a4
		i = bz
		j = az
		k = ew
		l = ex
		n = t
		o = C
		p = D
		q = O
		r = P
		s = 3
		goto a
	}
	bC = n4
	goto P
Q:
	iU = G + 12
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(bC+8))) = iV
	*(*int32)(unsafe.Add(a, uint32(iU))) = bC
	*(*int32)(unsafe.Add(a, uint32(iV+4))) = bC
	V = t
	goto b
S:
	iY = *(*int32)(unsafe.Add(a, uint32(ez+84)))
	n8 = *(*int32)(unsafe.Add(a, uint32(ey+16)))
	cv = *(*int32)(unsafe.Add(a, uint32(iY+n8<<2-4)))
	if cv&1 != 0 {
		goto eI
	}
	m.StepsLeft = b - 1
	n9 = Fn7835(m, cv)
	a = m.M
	b = m.StepsLeft
	iZ = n9
eJ:
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = 7
	cw = t - -64
	cx = iY
	bD = iZ
	eC = cv
	goto T
eI:
	iZ = cv<<8 | 14
	goto eJ
U:
	i0 = 1
	m.StepsLeft = b - 1
	ob = Fn5308(m, a5, C, D, 16, i0, cw)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == i0 {
		c = a5
		d = cw
		e = cx
		f = G
		g = ct
		h = bD
		i = cu
		j = eC
		k = eA
		l = eB
		n = t
		o = C
		p = D
		q = O
		r = P
		s = 4
		goto a
	}
	a6 = ob
	goto V
W:
	eD = G + 12
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = eE
	*(*int32)(unsafe.Add(a, uint32(eD))) = a6
	*(*int32)(unsafe.Add(a, uint32(eE+4))) = a6
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = bD
	cy = t + 48
	bE = eD
	eF = eE
	goto X
Y:
	i1 = 1
	m.StepsLeft = b - 1
	of = Fn5308(m, a5, C, D, 38, i1, cy)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == i1 {
		c = a5
		d = cy
		e = cx
		f = G
		g = ct
		h = bD
		i = cu
		j = bE
		k = a6
		l = eF
		n = t
		o = C
		p = D
		q = O
		r = P
		s = 5
		goto a
	}
	bF = of
	goto Z
aa:
	i2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF+8))) = i2
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	*(*int32)(unsafe.Add(a, uint32(i2+4))) = bF
	V = t
	goto b
ac:
	i5 = *(*int32)(unsafe.Add(a, uint32(cA+84)))
	oj = *(*int32)(unsafe.Add(a, uint32(eG+16)))
	eL = *(*int32)(unsafe.Add(a, uint32(i5+oj<<2-4)))
	if eL&1 != 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	ok = Fn7835(m, eL)
	a = m.M
	b = m.StepsLeft
	eM = ok
eL:
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = eM
	cB = t + 80
	eN = i5
	eO = eM
	goto ad
eK:
	eM = eL<<8 | 14
	goto eL
ae:
	i6 = 1
	m.StepsLeft = b - 1
	om = Fn5308(m, cz, C, D, 40, i6, cB)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == i6 {
		c = cz
		d = cB
		e = eN
		f = G
		g = eH
		h = cA
		i = eI
		j = eO
		k = eJ
		l = eK
		n = t
		o = C
		p = D
		q = O
		r = P
		s = 6
		goto a
	}
	bG = om
	goto af
ag:
	i7 = G + 12
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(bG+8))) = i8
	*(*int32)(unsafe.Add(a, uint32(i7))) = bG
	*(*int32)(unsafe.Add(a, uint32(i8+4))) = bG
	V = t
	goto b
ai:
	oq = *(*int32)(unsafe.Add(a, uint32(cC+84)))
	or = *(*int32)(unsafe.Add(a, uint32(eP+16)))
	eT = *(*int32)(unsafe.Add(a, uint32(oq+or<<2-4)))
	if eT&1 != 0 {
		goto eM
	}
	m.StepsLeft = b - 1
	os = Fn7835(m, eT)
	a = m.M
	b = m.StepsLeft
	eU = os
eN:
	ot = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	jc = ot + 88
	eV = *(*int32)(unsafe.Add(a, uint32(jc)))
	eW = 1
	jd = eV + eW
	*(*int32)(unsafe.Add(a, uint32(jc))) = jd
	*(*int32)(unsafe.Add(a, uint32(t)+100)) = eV<<(uint(eW)%32) | eW
	*(*int32)(unsafe.Add(a, uint32(t)+96)) = eU
	cD = t + 96
	eX = jd
	eY = eU
	eZ = eV
	goto aj
eM:
	eU = eT<<8 | 14
	goto eN
ak:
	m.StepsLeft = b - 1
	ov = Fn5308(m, bH, C, D, 24, 2, cD)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		c = bH
		d = cD
		e = eX
		f = G
		g = eQ
		h = cC
		i = eR
		j = eY
		k = eZ
		l = eS
		n = t
		o = C
		p = D
		q = O
		r = P
		s = 7
		goto a
	}
	bI = ov
	goto al
am:
	je = G + 12
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(bI+8))) = jf
	*(*int32)(unsafe.Add(a, uint32(je))) = bI
	*(*int32)(unsafe.Add(a, uint32(jf+4))) = bI
	V = t
	goto b
ao:
	oz = *(*int32)(unsafe.Add(a, uint32(aQ+84)))
	oA = *(*int32)(unsafe.Add(a, uint32(cE+20)))
	oB = *(*int32)(unsafe.Add(a, uint32(oz+oA<<2-4)))
	ji = *(*int32)(unsafe.Add(a, uint32(cE+16)))
	bK = base.B2i32(ji == 0)
	a7 = ji
	ap = oB
	goto ap
aq:
	jj = oC
	goto ar
as:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(aA == 8) != 0 {
		goto eO
	}
eP:
	oF = m.G1
	if oF == 0 {
		e2 = bK
		cG = aQ
		cH = a7
		cI = bJ
		goto aA
	}
	goto at
eO:
	m.StepsLeft = b - 1
	Fn5335(m, X, a7, ao, 0, aQ)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		c = X
		d = bK
		e = ao
		f = al
		g = aw
		h = aQ
		i = J
		j = a7
		k = ap
		l = bJ
		n = Q
		o = Z
		p = aa
		q = aB
		r = aC
		s = 8
		goto a
	}
	goto eP
au:
	oH = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(Q)+144)) = oH
	cF = Q + 144
	goto av
aw:
	jk = 1
	m.StepsLeft = b - 1
	oJ = Fn5308(m, X, Z, aa, 7, jk, cF)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == jk {
		c = X
		d = cF
		e = ao
		f = al
		g = aw
		h = aQ
		i = J
		j = a7
		k = ap
		l = bJ
		n = Q
		o = Z
		p = aa
		q = aB
		r = aC
		s = 9
		goto a
	}
	bL = oJ
	goto ax
ay:
	e0 = ao + 12
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(bL+8))) = e1
	*(*int32)(unsafe.Add(a, uint32(e0))) = bL
	jl = e1 + 4
	*(*int32)(unsafe.Add(a, uint32(jl))) = bL
	jm = jl
	jn = e0
	jo = e1
	goto az
aB:
	jp = oM
	goto aC
aD:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(aA == 10) != 0 {
		goto eQ
	}
	a8 = cH
eR:
	oQ = m.G1
	if oQ == 0 {
		goto eS
	}
	e5 = a8
	goto aE
eQ:
	jq = 0
	m.StepsLeft = b - 1
	oO = Fn5305(m, X, Z, aa, 57, jq, jq)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		c = X
		d = e2
		e = ao
		f = al
		g = aw
		h = cG
		i = J
		j = cH
		k = ap
		l = cI
		n = Q
		o = Z
		p = aa
		q = aB
		r = aC
		s = 10
		goto a
	}
	a8 = oO
	goto eR
eS:
	e3 = al + 12
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = e4
	*(*int32)(unsafe.Add(a, uint32(e3))) = a8
	jr = e4 + 4
	*(*int32)(unsafe.Add(a, uint32(jr))) = a8
	jD = jr
	fe = e3
	jE = a8
	cK = e4
	goto aP
aF:
	*(*int32)(unsafe.Add(a, uint32(Q)+128)) = 3
	cJ = Q + 128
	goto aG
aH:
	js = 1
	m.StepsLeft = b - 1
	oT = Fn5308(m, X, Z, aa, 59, js, cJ)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == js {
		c = X
		d = cJ
		e = ao
		f = al
		g = aw
		h = cG
		i = J
		j = e5
		k = ap
		l = cI
		n = Q
		o = Z
		p = aa
		q = aB
		r = aC
		s = 11
		goto a
	}
	aR = oT
	goto aI
aJ:
	e6 = al + 12
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = e7
	*(*int32)(unsafe.Add(a, uint32(e6))) = aR
	jt = e7 + 4
	*(*int32)(unsafe.Add(a, uint32(jt))) = aR
	e8 = jt
	e9 = e6
	fa = e7
	goto aK
aL:
	m.StepsLeft = b - 1
	oX = Fn4485(m, 20)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		c = X
		d = e8
		e = ao
		f = al
		g = aw
		h = aR
		i = J
		j = e9
		k = ap
		l = fa
		n = Q
		o = Z
		p = aa
		q = aB
		r = aC
		s = 12
		goto a
	}
	aq = oX
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR
	ju = 1
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ju
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = jv
	o0 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(J)))
	fb = o1 + ju
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fb
	fc = J + 8
	o2 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if o2 == jv {
		goto eT
	}
	fd = J + 12
	o3 = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = aq
	jx = o3 + 16
	*(*int32)(unsafe.Add(a, uint32(jx))) = aq
	jy = jx
	jz = fd
eU:
	*(*int32)(unsafe.Add(a, uint32(J))) = fb
	jA = jy
	jB = fb
	jC = jz
	goto aO
eT:
	jw = J + 12
	*(*int32)(unsafe.Add(a, uint32(jw))) = aq
	*(*int32)(unsafe.Add(a, uint32(fc))) = aq
	jy = jw
	jz = fc
	goto eU
aQ:
	if ap&1 != 0 {
		goto eV
	}
	m.StepsLeft = b - 1
	o5 = Fn7835(m, ap)
	a = m.M
	b = m.StepsLeft
	ff = o5
eW:
	*(*int32)(unsafe.Add(a, uint32(Q)+112)) = ff
	cL = Q + 112
	fg = ff
	goto aR
eV:
	ff = ap<<8 | 14
	goto eW
aS:
	jF = 1
	m.StepsLeft = b - 1
	o7 = Fn5308(m, X, Z, aa, 38, jF, cL)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == jF {
		c = X
		d = cL
		e = ao
		f = al
		g = aw
		h = fe
		i = J
		j = fg
		k = ap
		l = cK
		n = Q
		o = Z
		p = aa
		q = aB
		r = aC
		s = 13
		goto a
	}
	a9 = o7
	goto aT
aU:
	fh = al + 12
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(a9+8))) = fi
	*(*int32)(unsafe.Add(a, uint32(fh))) = a9
	*(*int32)(unsafe.Add(a, uint32(fi+4))) = a9
	pa = base.B2i32(J == 0)
	if J == 0 {
		V = Q
		goto b
	}
	fj = pa
	fk = fi
	fl = fh
	goto aV
aW:
	jG = 0
	m.StepsLeft = b - 1
	pc = Fn5305(m, X, Z, aa, 9, jG, jG)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		c = X
		d = fj
		e = ao
		f = al
		g = aw
		h = fk
		i = J
		j = a9
		k = fl
		l = cK
		n = Q
		o = Z
		p = aa
		q = aB
		r = aC
		s = 14
		goto a
	}
	bM = pc
	goto aX
aY:
	jH = aw + 12
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(bM+8))) = jI
	*(*int32)(unsafe.Add(a, uint32(jH))) = bM
	*(*int32)(unsafe.Add(a, uint32(jI+4))) = bM
	V = Q
	goto b
a0:
	pg = *(*int32)(unsafe.Add(a, uint32(bN+84)))
	ph = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	pi = *(*int32)(unsafe.Add(a, uint32(pg+ph<<2-4)))
	pj = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	cM = 0
	bb = pj
	ar = pi
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5335(m, z, bb, aJ, 0, bN)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		c = z
		d = ad
		e = aJ
		f = R
		g = ae
		h = bN
		i = A
		j = cM
		k = bb
		l = ar
		n = K
		o = H
		p = I
		q = ba
		r = bO
		s = 15
		goto a
	}
	goto a3
a4:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(ad+2))))
	cN = base.B2i32(pn&4 == 0)
	goto a5
a6:
	if cN != 0 {
		jX = aJ
		cQ = cN
		S = cM
		cR = bb
		cS = ba
		bd = bO
		goto bk
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if pp&16 != 0 {
		goto eX
	}
	fm = 0
eY:
	cO = fm + 44
	fn = fm
	goto a7
eX:
	pq = *(*int32)(unsafe.Add(a, uint32(z+8)))
	fm = pq
	goto eY
a8:
	m.StepsLeft = b - 1
	ps = Fn5309(m, cO, 36)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		c = z
		d = ad
		e = aJ
		f = R
		g = ae
		h = cO
		i = A
		j = fn
		k = bb
		l = ar
		n = K
		o = H
		p = I
		q = ba
		r = bO
		s = 16
		goto a
	}
	as = ps
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint32(as))) = 1
	pv = *(*int32)(unsafe.Add(a, uint32(z+8)))
	jM = pv + 68
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = jN + 1
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO
	lS = 4294967295
	*(*int64)(unsafe.Add(a, uint32(as+24))) = lS
	*(*int64)(unsafe.Add(a, uint32(as+16))) = lS
	*(*int32)(unsafe.Add(a, uint32(as+12))) = jN
	fo = as + 32
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	jP = pw & 192
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(jP)
	fp = jP
	fq = fo
	fr = jO
	goto bb
bc:
	jQ = 0
	m.StepsLeft = b - 1
	py = Fn5305(m, z, H, I, 18, jQ, jQ)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		c = z
		d = ad
		e = aJ
		f = R
		g = ae
		h = fp
		i = A
		j = as
		k = fq
		l = ar
		n = K
		o = H
		p = I
		q = ba
		r = fr
		s = 17
		goto a
	}
	bc = py
	goto bd
be:
	jR = bc + 8
	fs = aJ + 12
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = ft
	*(*int32)(unsafe.Add(a, uint32(fs))) = bc
	*(*int32)(unsafe.Add(a, uint32(ft+4))) = bc
	*(*int32)(unsafe.Add(a, uint32(K)+176)) = as
	cP = K + 176
	bP = fs
	fu = ft
	fv = jR
	goto bf
bg:
	jS = 1
	m.StepsLeft = b - 1
	pC = Fn5308(m, z, H, I, 82, jS, cP)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == jS {
		c = z
		d = ad
		e = cP
		f = R
		g = ae
		h = bc
		i = A
		j = as
		k = bP
		l = ar
		n = K
		o = H
		p = I
		q = fu
		r = fv
		s = 18
		goto a
	}
	bQ = pC
	goto bh
bi:
	fw = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ+8))) = fw
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	*(*int32)(unsafe.Add(a, uint32(fw+4))) = bQ
	fx = as + 28
	pF = *(*int32)(unsafe.Add(a, uint32(fx)))
	jT = pF + 1
	*(*int32)(unsafe.Add(a, uint32(fx))) = jT
	jU = jT
	jV = fx
	jW = fw
	goto bj
bl:
	cT = jX
	goto bm
bn:
	if cT != 0 {
		bS = cT
		fM = cQ
		fN = cR
		bT = cS
		bU = bd
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(K)+160)) = 3
	cU = K + 160
	goto bo
bp:
	jY = 1
	m.StepsLeft = b - 1
	pJ = Fn5308(m, z, H, I, 59, jY, cU)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == jY {
		c = z
		d = ad
		e = cU
		f = R
		g = ae
		h = cQ
		i = A
		j = S
		k = cR
		l = ar
		n = K
		o = H
		p = I
		q = cS
		r = bd
		s = 19
		goto a
	}
	aS = pJ
	goto bq
br:
	fy = R + 12
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = fz
	*(*int32)(unsafe.Add(a, uint32(fy))) = aS
	jZ = fz + 4
	*(*int32)(unsafe.Add(a, uint32(jZ))) = aS
	fA = jZ
	fB = fy
	fC = fz
	goto bs
bt:
	j0 = 20
	m.StepsLeft = b - 1
	pN = Fn4485(m, j0)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		c = z
		d = ad
		e = fA
		f = R
		g = ae
		h = aS
		i = A
		j = S
		k = fB
		l = ar
		n = K
		o = H
		p = I
		q = fC
		r = bd
		s = j0
		goto a
	}
	an = pN
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(an))) = aS
	j1 = 1
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = j1
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = j2
	pQ = *(*int32)(unsafe.Add(a, uint32(A+4)))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(A)))
	fD = pR + j1
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fD
	fE = A + 8
	pS = *(*int32)(unsafe.Add(a, uint32(fE)))
	if pS == j2 {
		goto eZ
	}
	fF = A + 12
	j4 = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = an
	j5 = j4 + 16
	*(*int32)(unsafe.Add(a, uint32(j5))) = an
	j6 = j5
	j7 = fF
	j8 = j4
e0:
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	fG = j6
	fH = fD
	fI = j7
	fJ = j8
	goto bw
eZ:
	j3 = A + 12
	*(*int32)(unsafe.Add(a, uint32(j3))) = an
	*(*int32)(unsafe.Add(a, uint32(fE))) = an
	j6 = j3
	j7 = fE
	j8 = bd
	goto e0
bx:
	j9 = 0
	m.StepsLeft = b - 1
	pU = Fn5305(m, z, H, I, 57, j9, j9)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		c = z
		d = ad
		e = fG
		f = R
		g = ae
		h = fH
		i = A
		j = S
		k = an
		l = ar
		n = K
		o = H
		p = I
		q = fI
		r = fJ
		s = 21
		goto a
	}
	bR = pU
	goto by
bz:
	fK = R + 12
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(bR+8))) = fL
	*(*int32)(unsafe.Add(a, uint32(fK))) = bR
	ka = fL + 4
	*(*int32)(unsafe.Add(a, uint32(ka))) = bR
	kb = ka
	kc = fK
	kd = fL
	goto bA
bC:
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(ad+2))))
	if pY&32 != 0 {
		goto e1
	}
	ke = 33
e2:
	cV = ke
	goto bD
e1:
	ke = 41
	goto e2
bE:
	kf = 0
	m.StepsLeft = b - 1
	p0 = Fn5346(m, z, H, I, ar, 3, kf, cV, kf)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		c = z
		d = cV
		e = bS
		f = R
		g = ae
		h = fM
		i = A
		j = S
		k = fN
		l = ar
		n = K
		o = H
		p = I
		q = bT
		r = bU
		s = 22
		goto a
	}
	aK = p0
	goto bF
bG:
	fO = R + 12
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aK+8))) = fP
	*(*int32)(unsafe.Add(a, uint32(fO))) = aK
	kg = fP + 4
	*(*int32)(unsafe.Add(a, uint32(kg))) = aK
	if A != 0 {
		fQ = kg
		goto k
	}
	p3 = base.B2i32(S == 0)
	if S == 0 {
		fQ = p3
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = S
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aK
	kh = R + 12
	*(*int32)(unsafe.Add(a, uint32(kh))) = S
	fQ = kh
k:
	fR = fQ
	be = fO
	fS = fP
	goto bH
bI:
	ki = 0
	m.StepsLeft = b - 1
	p5 = Fn5305(m, z, H, I, 9, ki, ki)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == 1 {
		c = z
		d = fR
		e = bS
		f = R
		g = ae
		h = be
		i = A
		j = S
		k = aK
		l = fS
		n = K
		o = H
		p = I
		q = bT
		r = bU
		s = 23
		goto a
	}
	aL = p5
	goto bJ
bK:
	fT = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = fT
	*(*int32)(unsafe.Add(a, uint32(be))) = aL
	*(*int32)(unsafe.Add(a, uint32(fT+4))) = aL
	if A == 0 {
		goto l
	}
	if S == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = S
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aL
	kj = R + 12
	*(*int32)(unsafe.Add(a, uint32(kj))) = S
	kk = kj
e3:
	fU = kk
	fV = fT
	goto bL
l:
	p8 = base.B2i32(A == 0)
	if A == 0 {
		V = K
		goto b
	}
	kk = p8
	goto e3
bM:
	kl = 0
	m.StepsLeft = b - 1
	qa = Fn5305(m, z, H, I, 9, kl, kl)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		c = z
		d = fU
		e = bS
		f = R
		g = ae
		h = be
		i = A
		j = S
		k = aL
		l = fV
		n = K
		o = H
		p = I
		q = bT
		r = bU
		s = 24
		goto a
	}
	bV = qa
	goto bN
bO:
	km = ae + 12
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = kn
	*(*int32)(unsafe.Add(a, uint32(km))) = bV
	*(*int32)(unsafe.Add(a, uint32(kn+4))) = bV
	V = K
	goto b
bQ:
	qe = *(*int32)(unsafe.Add(a, uint32(bf+16)))
	cW = qe
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5335(m, v, cW, at, 0, aM)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		c = v
		d = bf
		e = at
		f = E
		g = T
		h = aM
		i = y
		j = fW
		k = cW
		l = fX
		n = u
		o = w
		p = x
		q = bW
		r = fY
		s = 25
		goto a
	}
	goto bT
bU:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(u)+264)) = kp
	*(*int32)(unsafe.Add(a, uint32(u)+252)) = kp
	qi = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	qj = *(*int32)(unsafe.Add(a, uint32(bf+40)))
	cX = qj
	bg = u + 264
	cY = qi
	bh = u + 252
	cZ = u + 256
	goto bV
bW:
	m.StepsLeft = b - 1
	ql = Fn5501(m, cY, cX, bg, bh, v, at, aM, cZ)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		c = v
		d = cX
		e = at
		f = E
		g = T
		h = aM
		i = y
		j = bg
		k = cY
		l = bh
		n = u
		o = w
		p = x
		q = bW
		r = cZ
		s = 26
		goto a
	}
	F = ql
	goto bX
bY:
	c0 = base.B2i32(y == 0)
	au = F + 1
	goto bZ
b0:
	if c0 != 0 {
		kQ = c0
		db = at
		kR = aM
		kS = bg
		aE = au
		dc = bh
		aF = bW
		goto cy
	}
	kq = 1
	kr = au<<(uint(kq)%32) | kq
	*(*int32)(unsafe.Add(a, uint32(u)+240)) = kr
	c1 = u + 240
	aD = kr
	goto b1
b2:
	ks = 1
	m.StepsLeft = b - 1
	qq = Fn5308(m, v, w, x, 59, ks, c1)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == ks {
		c = v
		d = c1
		e = at
		f = E
		g = T
		h = aM
		i = y
		j = bg
		k = au
		l = bh
		n = u
		o = w
		p = x
		q = aD
		r = F
		s = 27
		goto a
	}
	aT = qq
	goto b3
b4:
	fZ = E + 12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = f0
	*(*int32)(unsafe.Add(a, uint32(fZ))) = aT
	kt = f0 + 4
	*(*int32)(unsafe.Add(a, uint32(kt))) = aT
	f1 = kt
	f2 = fZ
	f3 = f0
	goto b5
b6:
	m.StepsLeft = b - 1
	qu = Fn4485(m, 20)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		c = v
		d = f1
		e = at
		f = E
		g = T
		h = aT
		i = y
		j = f2
		k = au
		l = f3
		n = u
		o = w
		p = x
		q = aD
		r = F
		s = 28
		goto a
	}
	af = qu
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(af))) = aT
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = au
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ku
	qx = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = qx
	f4 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = f4 + 1
	f5 = y + 8
	qy = *(*int32)(unsafe.Add(a, uint32(f5)))
	if qy == ku {
		goto e4
	}
	f6 = y + 12
	qz = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = af
	*(*int32)(unsafe.Add(a, uint32(qz+16))) = af
	kv = f6
e5:
	*(*int32)(unsafe.Add(a, uint32(y))) = f4 + au
	c2 = base.B2i32(F == 0)
	c3 = f4
	c4 = kv
	goto b9
e4:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = af
	*(*int32)(unsafe.Add(a, uint32(f5))) = af
	kv = f5
	goto e5
ca:
	if c2 != 0 {
		ge = c2
		gf = at
		gg = c3
		gh = af
		gi = c4
		goto cr
	}
	c5 = base.B2i32(F <= 0)
	goto cb
cc:
	if c5 != 0 {
		kD = c5
		c8 = at
		c9 = c3
		gc = af
		da = c4
		goto cl
	}
	bX = E + 12
	kw = F
	goto cd
cf:
	*(*int32)(unsafe.Add(a, uint32(u)+224)) = aD
	c7 = u + 224
	goto cg
ch:
	ky = 1
	m.StepsLeft = b - 1
	qE = Fn5308(m, v, w, x, 59, ky, c7)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == ky {
		c = v
		d = c7
		e = f7
		f = E
		g = T
		h = bX
		i = y
		j = f8
		k = au
		l = c6
		n = u
		o = w
		p = x
		q = aD
		r = F
		s = 29
		goto a
	}
	bi = qE
	goto ci
cj:
	f9 = bi + 8
	kz = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = kz
	*(*int32)(unsafe.Add(a, uint32(bX))) = bi
	ga = kz + 4
	*(*int32)(unsafe.Add(a, uint32(ga))) = bi
	gb = c6 - 1
	if gb != 0 {
		kx = ga
		f7 = f9
		f8 = bi
		c6 = gb
		goto ce
	}
	kA = ga
	kB = f9
	kC = gb
	goto ck
cm:
	*(*int32)(unsafe.Add(a, uint32(u)+208)) = aD
	bY = u + 208
	goto cn
co:
	kE = 1
	m.StepsLeft = b - 1
	qJ = Fn5308(m, v, w, x, 59, kE, bY)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == kE {
		c = v
		d = bY
		e = c8
		f = E
		g = T
		h = c9
		i = y
		j = gc
		k = au
		l = da
		n = u
		o = w
		p = x
		q = aD
		r = F
		s = 30
		goto a
	}
	gd = qJ
	goto cp
cs:
	gj = au
	goto ct
cu:
	kF = 0
	m.StepsLeft = b - 1
	qO = Fn5305(m, v, w, x, 57, kF, kF)
	a = m.M
	b = m.StepsLeft
	qP = m.G1
	if qP == 1 {
		c = v
		d = ge
		e = gf
		f = E
		g = T
		h = gg
		i = y
		j = gh
		k = gj
		l = gi
		n = u
		o = w
		p = x
		q = aD
		r = F
		s = 31
		goto a
	}
	kG = qO
	goto cv
cw:
	gk = E + 12
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(bZ+8))) = gl
	*(*int32)(unsafe.Add(a, uint32(gk))) = bZ
	kM = gl + 4
	*(*int32)(unsafe.Add(a, uint32(kM))) = bZ
	kN = kM
	kO = gk
	kP = gl
	goto cx
cz:
	kT = *(*int32)(unsafe.Add(a, uint32(u)+264))
	dd = base.B2i32(kT&1 == 0)
	aU = kT
	de = aE
	goto cA
cB:
	if dd != 0 {
		k5 = dd
		gq = db
		bk = de
		dg = dc
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(u)+192)) = 3
	df = u + 192
	goto cC
cD:
	kU = 1
	m.StepsLeft = b - 1
	qU = Fn5308(m, v, w, x, 45, kU, df)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == kU {
		c = v
		d = df
		e = db
		f = E
		g = T
		h = aU
		i = y
		j = de
		k = aE
		l = dc
		n = u
		o = w
		p = x
		q = aF
		r = F
		s = 32
		goto a
	}
	bj = qU
	goto cE
cF:
	kV = bj + 8
	gm = E + 12
	kW = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kW
	*(*int32)(unsafe.Add(a, uint32(gm))) = bj
	kX = kW + 4
	*(*int32)(unsafe.Add(a, uint32(kX))) = bj
	gn = kX
	gp = kV
	b0 = gm
	goto cG
cH:
	kY = 0
	m.StepsLeft = b - 1
	qY = Fn5305(m, v, w, x, 50, kY, kY)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		c = v
		d = gn
		e = gp
		f = E
		g = T
		h = aU
		i = y
		j = b0
		k = aE
		l = bj
		n = u
		o = w
		p = x
		q = aF
		r = F
		s = 33
		goto a
	}
	b1 = qY
	goto cI
cJ:
	kZ = b1 + 8
	k0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k0
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	k1 = k0 + 4
	*(*int32)(unsafe.Add(a, uint32(k1))) = b1
	k2 = k1
	k3 = kZ
	k4 = F
	goto cK
cM:
	dh = k5
	goto cN
cO:
	k6 = 1
	k7 = bk << (uint(k6) % 32)
	li = k7
	dk = k7 | k6
	goto cR
cP:
	gr = 0
	q4 = m.G1
	if q4 == 2 {
		goto e6
	}
	b2 = bk
	k8 = gr
	k9 = gr
e7:
	rc = m.G1
	if rc == 2 {
		goto e8
	}
	la = gr
e9:
	rj = m.G1
	if rj == 0 {
		goto fa
	}
	di = k8
	dj = k9
fb:
	rl = m.G1
	lc = 0
	if base.B2i32(rl == lc)|base.B2i32(la == lc) != 0 {
		goto fc
	}
	aV = di
fd:
	ro = m.G1
	if ro == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	rz = m.G1
	if rz == 1 {
		c = v
		d = dh
		e = gq
		f = E
		g = T
		h = aU
		i = y
		j = bk
		k = aE
		l = dg
		n = u
		o = w
		p = x
		q = aF
		r = F
		s = 34
		goto a
	}
	lh = lg
	goto cQ
e6:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 12
	q8 = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(gs)))
	ra = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	b2 = q9
	k8 = ra
	k9 = rb
	goto e7
ff:
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = 0
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 4
	rv = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = b2
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(gv)+8)) = dj
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + 12
	lg = 0
	goto m
e8:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 4
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	la = ri
	goto e9
fa:
	lb = b2 >> 31
	rk = *(*int32)(unsafe.Add(a, _consts[17]))
	di = rk
	dj = lb ^ b2 - lb
	goto fb
fc:
	gt = 1
	m.StepsLeft = b - 1
	rm = Fn3147(m, di, gt, gt)
	a = m.M
	b = m.StepsLeft
	rn = m.G1
	if rn == gt {
		goto ff
	}
	aV = rm
	goto fd
fe:
	gu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if gu&16384 != 0 {
		goto fg
	}
	rp = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = dj
	le = gu
	lf = 1
fh:
	*(*int32)(unsafe.Add(a, uint32(aV+12))) = lf
	if b2 < 0 {
		goto fi
	}
fj:
	lg = aV
	goto m
fg:
	ld = gu&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aV))) = ld
	le = ld
	lf = dj
	goto fh
fi:
	*(*int32)(unsafe.Add(a, uint32(aV))) = le & -8193
	goto fj
cS:
	rB = *(*int32)(unsafe.Add(a, uint32(u)+252))
	lj = 1
	dl = aU<<(uint(lj)%32) | lj
	aW = rB
	goto cT
cU:
	m.StepsLeft = b - 1
	rD = Fn5346(m, v, w, x, 146, dk, 0, dl, aW)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		c = v
		d = dl
		e = aW
		f = E
		g = T
		h = aU
		i = y
		j = dk
		k = aE
		l = dg
		n = u
		o = w
		p = x
		q = aF
		r = F
		s = 35
		goto a
	}
	bl = rD
	goto cV
cW:
	gw = E + 12
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bl+8))) = gx
	*(*int32)(unsafe.Add(a, uint32(gw))) = bl
	lk = gx + 4
	*(*int32)(unsafe.Add(a, uint32(lk))) = bl
	gy = lk
	aX = gw
	gz = gx
	goto cX
cY:
	ll = 0
	m.StepsLeft = b - 1
	rH = Fn5305(m, v, w, x, 9, ll, ll)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		c = v
		d = gy
		e = aW
		f = E
		g = T
		h = bl
		i = y
		j = aX
		k = aE
		l = gz
		n = u
		o = w
		p = x
		q = aF
		r = F
		s = 36
		goto a
	}
	aY = rH
	goto cZ
c0:
	gA = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY+8))) = gA
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	*(*int32)(unsafe.Add(a, uint32(gA+4))) = aY
	if y == 0 {
		V = u
		goto b
	}
	b3 = base.B2i32(F == 0)
	dm = gA
	goto c1
c2:
	lm = rK
	goto c3
c4:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(U == 37) != 0 {
		goto fk
	}
	b4 = aX
fl:
	rO = m.G1
	if rO == 0 {
		goto fm
	}
	lo = b3
	lp = aY
	lq = dm
fn:
	lr = lo
	ls = lp
	lt = b4
	lu = lq
	goto c5
fk:
	ln = 0
	m.StepsLeft = b - 1
	rM = Fn5305(m, v, w, x, 9, ln, ln)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		c = v
		d = b3
		e = aW
		f = E
		g = T
		h = aY
		i = y
		j = aX
		k = aE
		l = dm
		n = u
		o = w
		p = x
		q = aF
		r = F
		s = 37
		goto a
	}
	b4 = rM
	goto fl
fm:
	gB = E + 12
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(b4+8))) = gC
	*(*int32)(unsafe.Add(a, uint32(gB))) = b4
	*(*int32)(unsafe.Add(a, uint32(gC+4))) = b4
	rP = base.B2i32(2147483646 < uint32(F))
	if 2147483646 < uint32(F) {
		V = u
		goto b
	}
	lo = rP
	lp = gB
	lq = gC
	goto fn
c6:
	b5 = ls
	goto c7
c9:
	lv = 0
	m.StepsLeft = b - 1
	rS = Fn5305(m, v, w, x, 9, lv, lv)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		c = v
		d = gD
		e = aW
		f = E
		g = T
		h = b5
		i = y
		j = gE
		k = dn
		l = gF
		n = u
		o = w
		p = x
		q = aF
		r = F
		s = 38
		goto a
	}
	bm = rS
	goto da
db:
	do = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(bm+8))) = do
	*(*int32)(unsafe.Add(a, uint32(b5))) = bm
	gG = do + 4
	*(*int32)(unsafe.Add(a, uint32(gG))) = bm
	gH = dn - 1
	if gH != 0 {
		gD = gG
		gE = bm
		dn = gH
		gF = do
		goto c8
	}
	lw = gG
	lx = gH
	ly = do
	goto dc
de:
	du = lz
	goto df
dg:
	if du != 0 {
		gM = gI
		gN = du
		gO = gJ
		goto dl
	}
	gK = aZ + 4
	lA = *(*int32)(unsafe.Add(a, uint32(gK)))
	lB = lA - 1
	*(*int32)(unsafe.Add(a, uint32(gK))) = lB
	dv = gK
	dw = lA
	gL = lB
	goto dh
di:
	m.StepsLeft = b - 1
	Fn5372(m, bn, bo, bp, bq, br, bs, aZ)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		c = bn
		d = bo
		e = bp
		f = bq
		g = br
		h = bs
		i = aZ
		j = dv
		k = dw
		l = gL
		n = bt
		o = dq
		p = dr
		q = ds
		r = dt
		s = 39
		goto a
	}
	goto dj
dk:
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	V = bt
	goto b
dm:
	m.StepsLeft = b - 1
	Fn5372(m, bn, bo, bp, bq, br, bs, 0)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		c = bn
		d = bo
		e = bp
		f = bq
		g = br
		h = bs
		i = aZ
		j = gM
		k = gN
		l = gO
		n = bt
		o = dq
		p = dr
		q = ds
		r = dt
		s = 40
		goto a
	}
	goto dn
dp:
	lD = base.B2i32(b6 == 140)
	if b6 == 140 {
		hp = gP
		hq = gQ
		hr = gR
		hs = gS
		ht = gT
		hu = gU
		hv = gV
		lI = b6
		lJ = lD
		lK = gW
		dH = gX
		lL = gY
		lM = gZ
		lN = g0
		lO = g1
		lP = g2
		goto dC
	}
	lE = lD
	goto dq
ds:
	lG = (dx - 1) & 65535
	if uint32(lG) <= 151 {
		goto fo
	}
	hg = 17010062
fp:
	*(*int32)(unsafe.Add(a, uint32(b7))) = hg
	hh = hg
	goto dt
fo:
	r6 = *(*int32)(unsafe.Add(a, uint32(lG<<2)+uint32(_consts[18])))
	hg = r6
	goto fp
du:
	m.StepsLeft = b - 1
	Fn3907(m, 16816832, b7)
	a = m.M
	b = m.StepsLeft
	r8 = m.G1
	if r8 == 1 {
		c = hh
		d = g3
		e = g4
		f = g5
		g = g6
		h = g7
		i = g8
		j = dx
		k = g9
		l = ha
		n = b7
		o = hc
		p = hd
		q = he
		r = hf
		s = 41
		goto a
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	sb = *(*int32)(unsafe.Add(a, uint32(dA+80)))
	dG = sb - dC
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn5370(m, dy, dz, dE, dF, dG, dB)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		c = dy
		d = dG
		e = hi
		f = dz
		g = hj
		h = dA
		i = hk
		j = dB
		k = dC
		l = hl
		n = dD
		o = dE
		p = dF
		q = hn
		r = ho
		s = 42
		goto a
	}
	goto dB
dD:
	lQ = *(*int32)(unsafe.Add(a, uint32(hq+24)))
	if lQ == 0 {
		V = dH
		goto b
	}
	hw = lQ
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn5512(m, hp, hw, hr, hs, ht, hu, hv)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		c = hp
		d = hq
		e = hr
		f = hs
		g = ht
		h = hu
		i = hv
		j = hw
		k = lJ
		l = lK
		n = dH
		o = lM
		p = lN
		q = lO
		r = lP
		s = 43
		goto a
	}
	goto dG
dH:
	m.G0 = V + 272
	goto dI
}
func Fn5573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, o0, o1, o2, o3, o4, z, o5, o6, o7, o8, o9, pa, pb, pc, pd int32
	var pe, pf, pg, ph, pi, pj, pk, pl, e5, x, a9, iA, aI, dj, iB, H int32
	var I, iC, J, K, iD, e6, iE, L, iF, pm, pn, po, pp, pq, pr, ps int32
	var e, pt, pu, iG, e7, e8, iH, e9, pv, iI, pw, iJ, bC, ap, y, fa int32
	var P, O, b8, px, iK, iL, py, pz, pA, pB, pC, iM, pD, pE, dk, iN int32
	var pF, pG, pH, pI, pJ, pK, pL, iO, pM, pN, fb, pO, iP, pP, pQ, iQ int32
	var pR, pS, pT, pU, pV, pW, pX, iR, pY, pZ, p0, iS, p1, c, p2, p3 int32
	var b9, p4, iT, p5, p6, iU, p7, fc, p8, d, p9, qa, ca, qb, iV, qc int32
	var qd, qe, fd, qf, v, qg, dl, qh, qi, cb, qj, iW, qk, ql, qm, fe int32
	var qn, ba, qo, qp, cc, qq, iX, qr, qs, qt, ff, qu, Q, qv, qw, cd int32
	var qx, iY, qy, iZ, qz, qA, fg, qB, V, qC, qD, i0, i1, dm, dn, qE int32
	var qF, qG, do, qH, qI, qJ, i2, qK, qL, i3, i4, dp, dq, qM, qN, qO int32
	var dr, qP, qQ, qR, i5, qS, qT, fh, i6, fi, ds, qU, qV, qW, dt, qX int32
	var qY, qZ, i7, i8, fj, fk, fl, q0, du, q1, i9, ja, jb, aJ, aq, aK int32
	var aL, Z, jc, jd, aa, ce, q2, cf, q3, fm, je, fn, fo, q4, jf, jg int32
	var q5, q6, q7, q8, q9, jh, ra, rb, dv, ji, rc, rd, re, rf, rg, rh int32
	var ri, jj, rj, rk, fp, rl, jk, rm, rn, jl, ro, rp, rq, rr, rs, rt int32
	var ru, jm, rv, rw, rx, jn, ry, aM, rz, rA, jo, dw, rB, rC, rD, jp int32
	var rE, rF, jq, bD, cg, rG, dx, rH, fq, ch, rI, fr, jr, rJ, rK, fs int32
	var js, rL, rM, ft, jt, rN, rO, ju, dy, rP, fu, fv, rQ, rR, fw, jv int32
	var jw, rS, jx, dz, fx, rT, rU, rV, jy, bE, dA, ci, rW, rX, rY, fy int32
	var rZ, jz, jA, jB, jC, jD, jE, jF, jG, jH, r0, jI, jJ, jK, aN, ar int32
	var aO, aP, ab, jL, jM, ac, cj, r1, ck, r2, fz, jN, fA, fB, r3, jO int32
	var jP, r4, r5, r6, r7, r8, jQ, r9, sa, dB, jR, sb, sc, sd, se, sf int32
	var sg, sh, jS, si, sj, fC, sk, jT, sl, sm, jU, sn, so, sp, sq, sr int32
	var ss, st, jV, su, sv, sw, jW, sx, aQ, sy, sz, jX, dC, sA, sB, sC int32
	var jY, sD, sE, jZ, bF, cl, sF, dD, sG, fD, cm, sH, fE, j0, sI, sJ int32
	var fF, j1, sK, sL, fG, j2, sM, sN, j3, dE, sO, fH, fI, sP, sQ, fJ int32
	var j4, j5, sR, j6, dF, fK, sS, sT, sU, j7, bG, dG, cn, sV, sW, sX int32
	var fL, sY, bb, bH, fM, fN, dH, dI, dJ, dK, w, sZ, s0, s1, j8, fO int32
	var j9, fP, dL, dM, s2, ka, kb, kc, kd, aR, bc, bd, fQ, as, fR, be int32
	var dN, s3, ke, kf, s4, s5, s6, s7, s8, kg, s9, ta, dO, kh, tb, tc int32
	var td, te, tf, tg, th, ki, ti, tj, fS, tk, kj, tl, tm, kk, tn, to int32
	var tp, tq, tr, ts, tt, kl, tu, tv, tw, km, tx, aS, ty, tz, kn, dP int32
	var tA, tB, tC, ko, tD, tE, kp, bI, co, tF, dQ, tG, fT, cp, tH, fU int32
	var kq, tI, tJ, fV, kr, tK, tL, fW, ks, tM, tN, kt, dR, tO, fX, fY int32
	var tP, tQ, fZ, ku, kv, tR, kw, dS, f0, tS, tT, tU, kx, cq, cr, cs int32
	var tV, tW, tX, f1, tY, ky, f2, kz, kA, kB, f3, ct, bJ, bK, bf, at int32
	var ad, tZ, bL, t0, t1, cu, t2, kC, t3, t4, t5, f4, t6, bM, t7, kD int32
	var kE, t8, t9, ua, ub, uc, kF, ud, ue, dT, kG, uf, ug, uh, ui, uj int32
	var uk, ul, kH, um, un, f5, uo, kI, up, uq, kJ, ur, us, ut, uu, uv int32
	var uw, ux, kK, uy, uz, uA, kL, uB, au, uC, kM, kN, kO, uD, kP, kQ int32
	var dU, f6, uE, uF, uG, kR, uH, uI, kS, cv, f7, bg, uJ, uK, kT, f8 int32
	var uL, dV, uM, f9, dW, uN, cw, kU, dX, uO, ga, cx, uP, gb, kV, uQ int32
	var uR, gc, kW, uS, uT, gd, kX, uU, uV, kY, dY, uW, ge, gf, uX, kZ int32
	var dZ, uY, uZ, k0, k1, k2, k3, gg, k4, k5, k6, u0, k7, k8, d0, gh int32
	var gi, gj, u1, u2, u3, k9, bN, cy, cz, cA, cB, u4, u5, u6, la, lb int32
	var lc, ld, le, d1, u7, lf, av, gk, u8, gl, u9, gm, gn, gp, gq, lg int32
	var gr, gs, va, gt, lh, vb, li, gu, gv, lj, lk, cC, ll, gw, vc, cD int32
	var vd, lm, ln, lo, lp, lq, lr, aT, aw, aU, ax, gx, d2, ay, gy, bh int32
	var ve, ls, lt, vf, vg, vh, vi, vj, lu, vk, vl, d3, lv, vm, vn, vo int32
	var vp, vq, vr, vs, lw, vt, vu, gz, vv, lx, vw, vx, ly, vy, vz, vA int32
	var vB, vC, vD, vE, lz, vF, vG, vH, lA, vI, aV, vJ, vK, lB, d4, vL int32
	var vM, vN, lC, vO, vP, lD, d5, bi, vQ, d6, vR, gA, cE, vS, gB, lE int32
	var vT, vU, gC, lF, vV, vW, gD, lG, vX, vY, lH, d7, vZ, gE, gF, v0 int32
	var v1, gG, lI, lJ, lK, v2, lL, lM, gH, d8, v3, v4, v5, lN, cF, bO int32
	var bP, v6, v7, v8, lO, v9, lP, d9, lQ, gI, gJ, gK, wa, ea, gL, cG int32
	var eb, ec, ed, R, ee, ef, wb, gM, wc, cH, wd, lR, lS, lT, lU, lV int32
	var bj, bk, aW, gN, eg, az, gO, bl, we, lW, lX, wf, wg, wh, wi, wj int32
	var lY, wk, wl, eh, lZ, wm, wn, wo, wp, wq, wr, ws, l2, wt, wu, gP int32
	var wv, l3, ww, wx, l4, wy, wz, wA, wB, wC, wD, wE, l5, wF, wG, wH int32
	var l6, wI, aX, wJ, wK, l7, ei, wL, wM, wN, l8, wO, wP, l9, ej, bm int32
	var wQ, ek, wR, gQ, cI, wS, gR, ma, wT, wU, gS, mb, wV, wW, gT, mc int32
	var wX, wY, md, el, wZ, gU, gV, w0, w1, gW, me, mf, mg, w2, mh, mi int32
	var gX, em, w3, w4, w5, mj, cJ, cK, cL, w6, w7, w8, mk, w9, ml, en int32
	var mm, mn, mo, mp, eo, bn, bo, W, ae, aA, S, T, U, xa, ep, xb int32
	var xc, cM, xd, mq, xe, xf, xg, gY, xh, bp, xi, mr, ms, xj, xk, xl int32
	var xm, xn, mt, xo, xp, eq, mu, xq, xr, xs, xt, xu, xv, xw, mv, xx int32
	var xy, gZ, xz, mw, xA, xB, mx, xC, xD, xE, xF, xG, xH, xI, my, xJ int32
	var xK, xL, mz, xM, bQ, xN, xO, xP, mA, er, es, xQ, xR, xS, g0, xT int32
	var xU, xV, mB, mC, g1, g2, xW, et, xX, xY, mD, af, g3, bR, xZ, eu int32
	var mE, x0, mF, mG, mH, mI, x1, x2, g4, g5, g6, cN, ev, mJ, x3, g7 int32
	var g8, g9, ha, hb, cO, aB, x4, mK, x5, x6, x7, hc, x8, ag, x9, mL int32
	var mM, mN, aY, aZ, a0, ah, mO, ai, mP, mQ, ya, bS, mR, yb, yc, bq int32
	var mS, ew, hd, he, yd, mT, mU, ye, yf, yg, yh, yi, mV, yj, yk, ex int32
	var mW, yl, ym, yn, yo, yp, yq, yr, mX, ys, yt, hf, yu, mY, yv, yw int32
	var mZ, yx, yy, yz, yA, yB, yC, yD, m0, yE, yF, yG, m1, yH, aC, yI int32
	var yJ, m2, cP, yK, yL, yM, m3, yN, hg, ey, yO, hh, cQ, yP, hi, m4 int32
	var yQ, yR, hj, m5, yS, yT, hk, m6, yU, yV, m7, ez, yW, hl, m8, eA int32
	var yX, hm, m9, na, nb, yY, nc, nd, hn, eB, yZ, y0, y1, ne, ho, eC int32
	var y2, y3, y4, hp, y5, bT, cR, cS, cT, cU, eD, bU, cV, cW, cX, y6 int32
	var y7, cY, y8, nf, y9, za, zb, hq, zc, aj, zd, ng, nh, ni, a1, a2 int32
	var a3, ak, nj, al, hr, nk, hs, ze, ht, cZ, c0, zf, zg, c1, br, c2 int32
	var nl, eE, hu, hv, bs, zh, nm, nn, zi, zj, zk, zl, zm, no, zn, zo int32
	var eF, np, zp, zq, zr, zs, zt, zu, zv, nq, zw, zx, hw, zy, nr, zz int32
	var zA, ns, zB, zC, zD, zE, zF, zG, zH, nt, zI, zJ, zK, nu, zL, aD int32
	var zM, zN, nv, c3, zO, zP, zQ, nw, zR, hx, eG, zS, hy, c4, zT, hz int32
	var nx, zU, zV, hA, ny, zW, zX, hB, nz, zY, zZ, nA, eH, z0, hC, nB int32
	var eI, z1, hD, nC, nD, nE, z2, nF, nG, hE, eJ, z3, z4, z5, nH, hF int32
	var eK, z6, z7, z8, hG, z9, hH, bV, eL, aE, c5, C, D, E, F, G int32
	var Aa, bW, Ab, Ac, c6, Ad, nI, Ae, Af, Ag, hI, Ah, bX, Ai, bY, Aj int32
	var nJ, nK, Ak, Al, Am, An, Ao, nL, Ap, Aq, eM, nM, Ar, As, At, Au int32
	var Av, Aw, Ax, nN, Ay, Az, hJ, AA, nO, AB, AC, nP, AD, AE, AF, AG int32
	var AH, AI, AJ, nQ, AK, AL, AM, nR, AN, a4, AO, nS, nT, nU, AP, nV int32
	var nW, hK, c7, AQ, AR, AS, nX, AT, hL, AU, eN, hM, AV, eO, nY, hN int32
	var c8, bt, eP, AW, hO, c9, AX, hP, nZ, AY, AZ, hQ, n0, A0, A1, hR int32
	var n1, A2, A3, n2, eQ, A4, hS, n3, n4, n5, n6, A5, n7, hT, hU, n8 int32
	var A6, hV, hW, hX, hY, hZ, eR, h0, h1, A7, A8, A9, n9, h2, h3, h4 int32
	var h5, Ba, Bb, Bc, oa, ob, da, h6, am, X, Bd, bZ, Be, Bf, db, Bg int32
	var oc, Bh, Bi, Bj, h7, Bk, an, Bl, od, oe, Bm, Bn, Bo, Bp, Bq, of int32
	var Br, Bs, eS, og, Bt, Bu, Bv, Bw, Bx, By, Bz, oh, BA, BB, h8, BC int32
	var oi, BD, BE, oj, BF, BG, BH, BI, BJ, BK, BL, ok, BM, BN, BO, ol int32
	var BP, a5, BQ, eT, BR, eU, BS, BT, BU, h9, BV, om, BW, BX, dc, BY int32
	var BZ, B0, B1, on, aF, oo, B2, B3, B4, eV, dd, B5, op, B6, B7, B8 int32
	var ia, B9, b0, Ca, oq, or, Cb, Cc, Cd, Ce, Cf, os, Cg, Ch, eW, ot int32
	var Ci, Cj, Ck, Cl, Cm, Cn, Co, ou, Cp, Cq, ib, Cr, ov, Cs, Ct, ow int32
	var Cu, Cv, Cw, Cx, Cy, Cz, CA, ox, CB, CC, CD, oy, CE, aG, CF, CG int32
	var oz, eX, CH, CI, CJ, CK, b1, eY, CL, ic, CM, id, ie, eZ, CN, ig int32
	var de, CO, ih, oA, CP, CQ, ii, oB, CR, CS, ij, oC, CT, CU, oD, e0 int32
	var CV, ik, oE, oF, oG, CW, il, im, CX, oH, e1, in, CY, CZ, C0, oI int32
	var bu, b2, b3, b4, C1, C2, C3, C4, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s, t, C5, C6, C7, C8, C9, Da, A, Db, Dc, Dd int32
	var De, oJ, e2, oK, oL, N, oM, io, bv, oN, oO, ip, bw, b5, oP, oQ int64
	var ao, oR, df, iq, oS, ir, oT, oU, is, dg, oV, oW, b6, it, iu, bx int64
	var a6, aH, oX, by, oY, e3, bz, dh, oZ, di, bA, a7, a8, iv, iw, ix int64
	var iy, Y, bB, e4, iz, b7, u int64
	_, _, _ = BZ, CI, C2
	B = 0
	o0 = m.G1
	if o0 == 2 {
		goto ab
	}
	e5 = l0
	x = l1
	a9 = B
	iA = B
	aI = B
	dj = B
	iB = B
	H = B
	I = B
	iC = B
	J = B
	K = B
	iD = B
	e6 = B
	iE = B
	L = B
	iF = B
	oJ = 0
ac:
	pm = m.G1
	if pm == 2 {
		goto ad
	}
	e = B
ae:
	pt = m.G1
	if pt == 0 {
		goto af
	}
	bC = e5
	ap = iA
	y = iB
	fa = iC
	P = iD
	O = iE
	b8 = iF
	N = oJ
ag:
	px = m.G1
	iK = 0
	if base.B2i32(px == iK)|base.B2i32(e == iK) != 0 {
		goto ah
	}
	c = fa
ai:
	p2 = m.G1
	if p2 == 0 {
		goto aj
	}
	b9 = e6
ak:
	p4 = m.G1
	if b9 != 0 {
		goto al
	}
	iT = 1
am:
	if iT != 0 {
		goto an
	}
	d = b9
ao:
	p9 = m.G1
	if p9 == 0 {
		goto ap
	}
	ca = dj
aq:
	qb = m.G1
	if ca != 0 {
		goto ar
	}
	iV = 1
as:
	if iV != 0 {
		goto at
	}
	v = ca
au:
	qg = m.G1
	if qg != 0 {
		goto av
	}
	dl = base.B2i32(O&8192 == 0)
aw:
	qh = m.G1
	if qh == 0 {
		goto ax
	}
	cb = dl
ay:
	qj = m.G1
	if cb != 0 {
		goto az
	}
	iW = 1
aA:
	if iW != 0 {
		goto aB
	}
	ba = cb
aC:
	qo = m.G1
	if qo == 0 {
		goto aD
	}
	cc = a9
aE:
	qq = m.G1
	if cc != 0 {
		goto aF
	}
	iX = 1
aG:
	if iX != 0 {
		goto aH
	}
	Q = cc
aI:
	qv = m.G1
	if qv == 0 {
		goto aJ
	}
	cd = aI
aK:
	qx = m.G1
	if cd != 0 {
		goto aL
	}
	iY = 1
aM:
	if iY != 0 {
		goto aN
	}
	V = cd
aO:
	qC = m.G1
	if qC == 0 {
		goto aP
	}
	dm = ba
	dn = ap
aQ:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(e == 6) != 0 {
		goto aR
	}
	do = dm
aS:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(e == 7) != 0 {
		goto aT
	}
	i2 = do
aU:
	qK = m.G1
	if qK == 0 {
		goto aV
	}
	dp = i2
	dq = dn
aW:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(e == 8) != 0 {
		goto aX
	}
	dr = dp
aY:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(e == 9) != 0 {
		goto aZ
	}
	i5 = dr
a0:
	qS = m.G1
	if qS == 0 {
		goto a1
	}
	fi = i5
	ds = dq
a2:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(e == 10) != 0 {
		goto a3
	}
	dt = fi
a4:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(e == 11) != 0 {
		goto a5
	}
	i7 = dt
a6:
	i8 = i7
	fj = Q
	fk = ds
	fl = V
a7:
	q0 = m.G1
	if q0 != 0 {
		goto a8
	}
	du = base.B2i32(x == 0)
a9:
	q1 = m.G1
	if q1 == 0 {
		goto ba
	}
	ja = du
	jb = fl
	aJ = H
	aq = I
	aK = J
	aL = K
bb:
	Z = ja
	jc = fj
	jd = fk
	aa = jb
	ce = L
	oM = N
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = m.G1
	if q2 == 0 {
		goto bd
	}
	fn = jc
	fo = jd
	bv = oM
be:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(e == 12) != 0 {
		goto bf
	}
	aM = fn
bg:
	rz = m.G1
	if rz == 0 {
		goto bh
	}
	dw = fo
bi:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(e == 13) != 0 {
		goto bj
	}
	jp = dw
bk:
	rE = m.G1
	if rE == 0 {
		goto bl
	}
	bD = jp
	cg = ce
bm:
	rG = m.G1
	if rG == 0 {
		goto bn
	}
	dz = bD
	fx = cg
bo:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(e == 14) != 0 {
		goto bp
	}
	jy = aM
bq:
	bE = jy
	dA = dz
	ci = fx
h:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(e == 15) != 0 {
		goto br
	}
	fy = dA
bs:
	rZ = m.G1
	if rZ == 0 {
		goto bt
	}
	jz = Z
	jA = bE
	jB = fy
	jC = aa
	jD = aJ
	jE = aq
	jF = aK
	jG = aL
	jH = ci
	oN = bv
bu:
	r0 = m.G1
	if r0 == 0 {
		goto bv
	}
	jJ = jz
	jK = jC
	aN = jD
	ar = jE
	aO = jF
	aP = jG
bw:
	ab = jJ
	jL = jA
	jM = jB
	ac = jK
	cj = jH
	oO = oN
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r1 = m.G1
	if r1 == 0 {
		goto by
	}
	fA = jL
	fB = jM
	bw = oO
bz:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(e == 16) != 0 {
		goto bA
	}
	aQ = fA
bB:
	sy = m.G1
	if sy == 0 {
		goto bC
	}
	dC = fB
bD:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(e == 17) != 0 {
		goto bE
	}
	jY = dC
bF:
	sD = m.G1
	if sD == 0 {
		goto bG
	}
	bF = jY
	cl = cj
bH:
	sF = m.G1
	if sF == 0 {
		goto bI
	}
	dF = bF
	fK = cl
bJ:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(e == 18) != 0 {
		goto bK
	}
	j7 = aQ
bL:
	bG = j7
	dG = dF
	cn = fK
i:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(e == 19) != 0 {
		goto bM
	}
	fL = dG
bN:
	sY = m.G1
	if sY == 0 {
		goto bO
	}
	bb = ab
	bH = bG
	fM = fL
	fN = ac
	dH = aN
	dI = ar
	dJ = aO
	dK = aP
	w = cn
	b5 = bw
j:
	sZ = m.G1
	if sZ == 0 {
		goto bP
	}
	fP = bH
	dL = fM
	dM = fN
	ao = b5
bQ:
	s2 = m.G1
	if s2 == 0 {
		goto bR
	}
	kb = bb
	kc = fP
	kd = dM
	aR = dI
	bc = dJ
	bd = dK
bS:
	fQ = kb
	as = kc
	fR = dL
	be = kd
	dN = dH
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(e == 20) != 0 {
		goto bU
	}
	aS = fQ
bV:
	ty = m.G1
	if ty == 0 {
		goto bW
	}
	dP = fR
bX:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(e == 21) != 0 {
		goto bY
	}
	ko = dP
bZ:
	tD = m.G1
	if tD == 0 {
		goto b0
	}
	bI = ko
	co = dN
b1:
	tF = m.G1
	if tF == 0 {
		goto b2
	}
	dS = bI
	f0 = co
b3:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(e == 22) != 0 {
		goto b4
	}
	kx = aS
b5:
	cq = kx
	cr = dS
	cs = f0
k:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(e == 23) != 0 {
		goto b6
	}
	f1 = cq
b7:
	tY = m.G1
	if tY == 0 {
		goto b8
	}
	kz = as
	kA = be
b9:
	kB = f1
	f3 = kz
	ct = cr
	bJ = kA
	bK = cs
	bf = aR
	at = bc
	ad = bd
ca:
	tZ = m.G1
	if tZ != 0 {
		goto cb
	}
	bL = base.B2i32(O&4 == 0)
cc:
	t0 = m.G1
	if t0 == 0 {
		goto cd
	}
	cu = f3
ce:
	t2 = m.G1
	if cu != 0 {
		goto cf
	}
	kC = 1
cg:
	if kC != 0 {
		goto ch
	}
	bM = cu
ci:
	t7 = m.G1
	if base.B2i32(t7 == 0)|base.B2i32(e == 25) != 0 {
		goto cj
	}
	au = bL
ck:
	uC = m.G1
	if uC == 0 {
		goto cl
	}
	dU = bM
	f6 = ct
cm:
	uE = m.G1
	if base.B2i32(uE == 0)|base.B2i32(e == 26) != 0 {
		goto cn
	}
	kR = f6
co:
	uH = m.G1
	if uH == 0 {
		goto cp
	}
	cv = dU
	f7 = kR
	bg = bJ
	df = ao
cq:
	uJ = m.G1
	if uJ == 0 {
		goto cr
	}
	d0 = cv
	gh = f7
	gi = bg
	gj = bK
	is = df
cs:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(e == 27) != 0 {
		goto ct
	}
	k9 = au
cu:
	bN = k9
	cy = d0
	cz = gh
	cA = gi
	cB = gj
	dg = is
c:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(e == 28) != 0 {
		goto cv
	}
	la = bN
cw:
	lb = la
	lc = cy
	ld = cz
	le = cA
	d1 = cB
	oV = dg
cx:
	u7 = m.G1
	if u7 == 0 {
		goto cy
	}
	av = lb
	gk = ld
	b6 = oV
cz:
	u8 = m.G1
	if u8 == 0 {
		goto cA
	}
	ln = av
	lo = x
	lp = lc
	lq = gk
	lr = le
	aT = d1
	aw = bf
	aU = at
	ax = ad
	bx = b6
cB:
	gx = ln
	d2 = lo
	ay = lp
	gy = lq
	bh = lr
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ve = m.G1
	if base.B2i32(ve == 0)|base.B2i32(e == 29) != 0 {
		goto cD
	}
	aV = gx
cE:
	vJ = m.G1
	if vJ == 0 {
		goto cF
	}
	d4 = gy
cG:
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(e == 30) != 0 {
		goto cH
	}
	lC = d2
cI:
	vO = m.G1
	if vO == 0 {
		goto cJ
	}
	d5 = lC
	bi = d4
cK:
	vQ = m.G1
	if vQ == 0 {
		goto cL
	}
	gH = d5
	d8 = bi
cM:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(e == 31) != 0 {
		goto cN
	}
	lN = aV
cO:
	cF = lN
	bO = gH
	bP = d8
l:
	v6 = m.G1
	if base.B2i32(v6 == 0)|base.B2i32(e == 32) != 0 {
		goto cP
	}
	lO = cF
cQ:
	v9 = m.G1
	if v9 == 0 {
		goto cR
	}
	gI = lO
	gJ = ay
	gK = bh
cS:
	wa = m.G1
	if wa == 0 {
		eo = gI
		bn = bO
		bo = gJ
		W = bP
		ae = gK
		aA = aT
		S = aw
		T = aU
		U = ax
		aH = bx
		goto d
	}
	ea = gI
	gL = bO
	cG = gJ
	eb = bP
	ec = gK
	ed = aT
	R = aw
	ee = aU
	ef = ax
	a6 = bx
m:
	wb = m.G1
	if wb == 0 {
		goto cT
	}
	lS = ea
	lT = gL
	lU = cG
	lV = ec
	bj = ed
	bk = ee
	aW = ef
cU:
	gN = lS
	eg = lT
	az = lU
	gO = eb
	bl = lV
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	we = m.G1
	if base.B2i32(we == 0)|base.B2i32(e == 33) != 0 {
		goto cW
	}
	aX = gN
cX:
	wJ = m.G1
	if wJ == 0 {
		goto cY
	}
	ei = gO
cZ:
	wL = m.G1
	if base.B2i32(wL == 0)|base.B2i32(e == 34) != 0 {
		goto c0
	}
	l8 = eg
c1:
	wO = m.G1
	if wO == 0 {
		goto c2
	}
	ej = l8
	bm = ei
c3:
	wQ = m.G1
	if wQ == 0 {
		goto c4
	}
	gX = ej
	em = bm
c5:
	w3 = m.G1
	if base.B2i32(w3 == 0)|base.B2i32(e == 35) != 0 {
		goto c6
	}
	mj = aX
c7:
	cJ = mj
	cK = gX
	cL = em
n:
	w6 = m.G1
	if base.B2i32(w6 == 0)|base.B2i32(e == 36) != 0 {
		goto c8
	}
	mk = cJ
c9:
	w9 = m.G1
	if w9 == 0 {
		goto da
	}
	mn = mk
	mo = az
	mp = bl
db:
	eo = mn
	bn = cK
	bo = mo
	W = cL
	ae = mp
	aA = bj
	S = R
	T = bk
	U = aW
	aH = a6
d:
	xa = m.G1
	if xa != 0 {
		goto dc
	}
	ep = base.B2i32(O&256 == 0)
dd:
	xb = m.G1
	if xb == 0 {
		goto de
	}
	cM = ep
df:
	xd = m.G1
	if cM != 0 {
		goto dg
	}
	mq = 1
dh:
	if mq != 0 {
		goto di
	}
	bp = cM
dj:
	xi = m.G1
	if base.B2i32(xi == 0)|base.B2i32(e == 38) != 0 {
		goto dk
	}
	bQ = bo
dl:
	xN = m.G1
	if xN == 0 {
		goto dm
	}
	er = bp
	es = bn
dn:
	xQ = m.G1
	if base.B2i32(xQ == 0)|base.B2i32(e == 39) != 0 {
		goto do
	}
	g0 = er
dp:
	xT = m.G1
	if base.B2i32(xT == 0)|base.B2i32(e == 40) != 0 {
		goto dq
	}
	mB = g0
dr:
	mC = mB
	g1 = es
	g2 = bQ
ds:
	xW = m.G1
	if xW != 0 {
		goto dt
	}
	et = base.B2i32(O&16 == 0)
du:
	xX = m.G1
	if xX == 0 {
		goto dv
	}
	af = et
	g3 = g1
	bR = g2
	by = aH
dw:
	xZ = m.G1
	if xZ == 0 {
		goto dx
	}
	g7 = af
	g8 = g3
	g9 = bR
	ha = W
	hb = ae
	cO = v
	aB = aA
dy:
	x4 = m.G1
	if cO != 0 {
		goto dz
	}
	mK = 1
dA:
	if mK != 0 {
		goto dB
	}
	ag = cO
dC:
	x9 = m.G1
	if x9 == 0 {
		goto dD
	}
	mM = g8
	mN = g9
	aY = S
	aZ = T
	a0 = U
dE:
	ah = g7
	mO = mM
	ai = mN
	mP = ha
	mQ = hb
	oY = by
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ya = m.G1
	if ya == 0 {
		goto dG
	}
	ew = mO
	hd = mP
	he = mQ
	bz = oY
dH:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(e == 42) != 0 {
		goto dI
	}
	aC = he
dJ:
	yI = m.G1
	if yI == 0 {
		goto dK
	}
	cP = hd
dL:
	yK = m.G1
	if base.B2i32(yK == 0)|base.B2i32(e == 43) != 0 {
		goto dM
	}
	m3 = ew
dN:
	yN = m.G1
	if yN == 0 {
		goto dO
	}
	eA = m3
dP:
	yX = m.G1
	if yX == 0 {
		goto dQ
	}
	hn = eA
	eB = cP
dR:
	yZ = m.G1
	if base.B2i32(yZ == 0)|base.B2i32(e == 44) != 0 {
		goto dS
	}
	ne = hn
dT:
	ho = ne
	eC = eB
dU:
	y2 = m.G1
	if base.B2i32(y2 == 0)|base.B2i32(e == 45) != 0 {
		goto dV
	}
	hp = ho
dW:
	y5 = m.G1
	if y5 == 0 {
		goto dX
	}
	bT = ah
	cR = hp
	cS = ai
	cT = eC
	cU = aC
	eD = ag
	bU = aB
	cV = aY
	cW = aZ
	cX = a0
	dh = bz
e:
	y6 = m.G1
	if y6 == 0 {
		goto dY
	}
	cY = eD
dZ:
	y8 = m.G1
	if cY != 0 {
		goto d0
	}
	nf = 1
d1:
	if nf != 0 {
		goto d2
	}
	aj = cY
d3:
	zd = m.G1
	if zd == 0 {
		goto d4
	}
	nh = cR
	ni = cS
	a1 = cV
	a2 = cW
	a3 = cX
d5:
	ak = bT
	nj = nh
	al = ni
	hr = cT
	nk = cU
	hs = bU
	oZ = dh
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ze = m.G1
	if ze == 0 {
		goto d7
	}
	eE = nj
	hu = hr
	hv = nk
	bs = hs
	bA = oZ
d8:
	zh = m.G1
	if base.B2i32(zh == 0)|base.B2i32(e == 47) != 0 {
		goto d9
	}
	aD = hv
ea:
	zM = m.G1
	if zM == 0 {
		goto eb
	}
	c3 = hu
ec:
	zO = m.G1
	if base.B2i32(zO == 0)|base.B2i32(e == 48) != 0 {
		goto ed
	}
	nw = eE
ee:
	zR = m.G1
	if zR == 0 {
		goto ef
	}
	eI = nw
eg:
	z1 = m.G1
	if z1 == 0 {
		goto eh
	}
	hE = eI
	eJ = c3
ei:
	z3 = m.G1
	if base.B2i32(z3 == 0)|base.B2i32(e == 49) != 0 {
		goto ej
	}
	nH = hE
ek:
	hF = nH
	eK = eJ
el:
	z6 = m.G1
	if base.B2i32(z6 == 0)|base.B2i32(e == 50) != 0 {
		goto em
	}
	hG = hF
en:
	z9 = m.G1
	if z9 == 0 {
		goto eo
	}
	hH = ak
	bV = hG
	eL = al
	aE = eK
	c5 = aD
	C = aj
	D = bs
	E = a1
	F = a2
	G = a3
	a7 = bA
o:
	Aa = m.G1
	if Aa != 0 {
		goto ep
	}
	bW = base.B2i32(O&544 == 0)
eq:
	Ab = m.G1
	if Ab == 0 {
		goto er
	}
	c6 = eL
es:
	Ad = m.G1
	if c6 != 0 {
		goto et
	}
	nI = 1
eu:
	if nI != 0 {
		goto ev
	}
	bX = c6
ew:
	Ai = m.G1
	if Ai != 0 {
		goto ex
	}
	bY = O & 32
ey:
	Aj = m.G1
	if base.B2i32(Aj == 0)|base.B2i32(e == 52) != 0 {
		goto ez
	}
	a4 = bW
eA:
	AO = m.G1
	if AO == 0 {
		goto eB
	}
	hK = bV
	c7 = bX
eC:
	AQ = m.G1
	if base.B2i32(AQ == 0)|base.B2i32(e == 53) != 0 {
		goto eD
	}
	nX = hK
eE:
	AT = m.G1
	if AT != 0 {
		goto eF
	}
	hL = base.B2i32(bY == 0)
eG:
	AU = m.G1
	if AU == 0 {
		goto eH
	}
	hZ = hL
	eR = c7
	h0 = aE
	h1 = bY
	ix = a7
eI:
	A7 = m.G1
	if base.B2i32(A7 == 0)|base.B2i32(e == 54) != 0 {
		goto eJ
	}
	n9 = hZ
eK:
	h2 = n9
	h3 = eR
	h4 = h0
	h5 = h1
	iy = ix
eL:
	Ba = m.G1
	if base.B2i32(Ba == 0)|base.B2i32(e == 55) != 0 {
		goto eM
	}
	oa = a4
eN:
	ob = oa
	da = h2
	h6 = h3
	am = h4
	X = h5
	Y = iy
eO:
	Bd = m.G1
	if Bd != 0 {
		goto eP
	}
	bZ = base.B2i32(O&16384 == 0)
eQ:
	Be = m.G1
	if Be == 0 {
		goto eR
	}
	db = h6
eS:
	Bg = m.G1
	if db != 0 {
		goto eT
	}
	oc = 1
eU:
	if oc != 0 {
		goto eV
	}
	an = db
eW:
	Bl = m.G1
	if base.B2i32(Bl == 0)|base.B2i32(e == 57) != 0 {
		goto eX
	}
	a5 = bZ
eY:
	BQ = m.G1
	if BQ != 0 {
		goto eZ
	}
	eT = base.B2i32(an&1 == 0)
e0:
	BR = m.G1
	if BR == 0 {
		goto e1
	}
	eU = eT
e2:
	BS = m.G1
	if base.B2i32(BS == 0)|base.B2i32(e == 58) != 0 {
		goto e3
	}
	h9 = eU
e4:
	BV = m.G1
	if BV == 0 {
		bu = a5
		b2 = h9
		b3 = an
		b4 = X
		b7 = Y
		goto b
	}
	om = h9
e5:
	BW = m.G1
	if BW == 0 {
		goto e6
	}
	dc = om
e7:
	BY = m.G1
	if base.B2i32(BY == 0)|base.B2i32(e == 59) != 0 {
		goto e8
	}
e9:
	B1 = m.G1
	if B1 == 0 {
		bu = a5
		b2 = dc
		b3 = an
		b4 = X
		b7 = Y
		goto b
	}
	on = a5
	aF = dc
	oo = an
fa:
	B2 = m.G1
	if B2 == 0 {
		goto fb
	}
	eV = on
	dd = oo
fc:
	B5 = m.G1
	if dd != 0 {
		goto fd
	}
	op = 1
fe:
	if op != 0 {
		goto ff
	}
	b0 = dd
fg:
	Ca = m.G1
	if base.B2i32(Ca == 0)|base.B2i32(e == 61) != 0 {
		goto fh
	}
	aG = eV
fi:
	CF = m.G1
	if CF == 0 {
		goto fj
	}
	eX = b0
fk:
	CH = m.G1
	if base.B2i32(CH == 0)|base.B2i32(e == 62) != 0 {
		goto fl
	}
fm:
	CK = m.G1
	if CK == 0 {
		goto fn
	}
	e1 = eX
	in = X
	iz = Y
fo:
	CY = m.G1
	if base.B2i32(CY == 0)|base.B2i32(e == 63) != 0 {
		goto fp
	}
	oI = aG
fq:
	bu = oI
	b2 = aF
	b3 = e1
	b4 = in
	b7 = iz
b:
	C1 = m.G1
	if base.B2i32(C1 == 0)|base.B2i32(e == 64) != 0 {
		goto fr
	}
p:
	C4 = m.G1
	if C4 == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 76
	o4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(o4)))
	o5 = *(*int32)(unsafe.Add(a, uint32(z)))
	o6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	o7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	o8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	De = *(*int64)(unsafe.Add(a, uint32(z)+20))
	o9 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	pa = *(*int32)(unsafe.Add(a, uint32(z)+32))
	pb = *(*int32)(unsafe.Add(a, uint32(z)+36))
	pc = *(*int32)(unsafe.Add(a, uint32(z)+40))
	pd = *(*int32)(unsafe.Add(a, uint32(z)+44))
	pe = *(*int32)(unsafe.Add(a, uint32(z)+48))
	pf = *(*int32)(unsafe.Add(a, uint32(z)+52))
	pg = *(*int32)(unsafe.Add(a, uint32(z)+56))
	ph = *(*int32)(unsafe.Add(a, uint32(z)+60))
	pi = *(*int32)(unsafe.Add(a, uint32(z)+64))
	pj = *(*int32)(unsafe.Add(a, uint32(z)+68))
	pk = *(*int32)(unsafe.Add(a, uint32(z)+72))
	pl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e5 = o5
	x = pl
	a9 = o6
	iA = o7
	aI = o8
	dj = o9
	iB = pb
	H = pa
	I = pc
	iC = pe
	J = pd
	K = pf
	iD = pg
	e6 = pi
	iE = ph
	L = pj
	iF = pk
	oJ = De
	goto ac
a:
	C5 = m.G2
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(C6))) = t
	C7 = m.G2
	C8 = m.G2
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)))
	*(*int32)(unsafe.Add(a, uint32(C7))) = C9 + 4
	Da = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(Da)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(A)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = b8
	Db = m.G2
	Dc = m.G2
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)))
	*(*int32)(unsafe.Add(a, uint32(Db))) = Dd + 76
	m.StepsLeft = b
	return 0
ad:
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp - 4
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	e = ps
	goto ae
af:
	pu = m.G0
	iG = pu - 48
	m.G0 = iG
	e7 = *(*int32)(unsafe.Add(a, uint32(e5+4)))
	e2 = *(*int64)(unsafe.Add(a, uint32(e7+16)))
	e8 = base.I32_wrap_i64(e2)
	iH = e7 + 17
	if e2&1 == 0 {
		goto ft
	}
	e9 = iH
fu:
	pv = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	iI = e8 & 1
	if iI == 0 {
		goto fv
	}
	oK = int64(uint64(e2) >> 40)
	oL = oK
	iJ = base.I32_wrap_i64(oK) & 255
fw:
	bC = iJ
	ap = iI
	y = e7
	fa = e9
	P = iG
	O = pv
	b8 = iH
	N = oL
	goto ag
ft:
	e9 = e8
	goto fu
fv:
	pw = *(*int32)(unsafe.Add(a, uint32(e8+4)))
	oL = e2
	iJ = pw
	goto fw
ah:
	iL = 0
	py = m.G1
	if py == 2 {
		goto fx
	}
	dk = bC
	iN = iL
fy:
	pF = m.G1
	if pF == 2 {
		goto fz
	}
	iO = iL
fA:
	pM = m.G1
	if pM == 0 {
		goto fB
	}
	fb = iN
fC:
	pO = m.G1
	iP = 0
	if base.B2i32(pO == iP)|base.B2i32(iO == iP) != 0 {
		goto fD
	}
	iQ = dk
fE:
	pR = m.G1
	if pR == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	p1 = m.G1
	if p1 == 1 {
		f = bC
		g = x
		h = a9
		i = ap
		j = aI
		k = dj
		l = H
		n = I
		o = fa
		p = J
		q = K
		r = e6
		s = L
		u = N
		t = 0
		goto a
	}
	c = iS
	goto ai
fx:
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB - 8
	pC = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(iM)))
	pE = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	dk = pD
	iN = pE
	goto fy
fG:
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = 0
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW + 4
	pX = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = dk
	*(*int32)(unsafe.Add(a, uint32(iR)+4)) = fb
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + 8
	iS = 0
	goto q
fz:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 4
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	iO = pL
	goto fA
fB:
	pN = *(*int32)(unsafe.Add(a, _consts[19]))
	fb = pN
	goto fC
fD:
	m.StepsLeft = b - 1
	pP = Fn2958(m, fb, dk)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		goto fG
	}
	iQ = pP
	goto fE
fF:
	iS = iQ
	goto q
aj:
	p3 = *(*int32)(unsafe.Add(a, _consts[20]))
	b9 = p3
	goto ak
al:
	iT = p4
	goto am
an:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(e == 1) != 0 {
		goto fH
	}
	fc = b9
fI:
	p8 = m.G1
	if p8 == 0 {
		goto fJ
	}
fK:
	d = fc
	goto ao
fH:
	m.StepsLeft = b - 1
	p6 = Fn7829(m, 16831541, 3)
	a = m.M
	b = m.StepsLeft
	iU = 1
	p7 = m.G1
	if p7 == iU {
		f = bC
		g = x
		h = a9
		i = ap
		j = aI
		k = dj
		l = H
		n = I
		o = c
		p = J
		q = K
		r = b9
		s = L
		u = N
		t = iU
		goto a
	}
	fc = p6
	goto fI
fJ:
	*(*int32)(unsafe.Add(a, _consts[20])) = fc
	goto fK
ap:
	qa = *(*int32)(unsafe.Add(a, _consts[21]))
	ca = qa
	goto aq
ar:
	iV = qb
	goto as
at:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(e == 2) != 0 {
		goto fL
	}
	fd = ca
fM:
	qf = m.G1
	if qf == 0 {
		goto fN
	}
fO:
	v = fd
	goto au
fL:
	m.StepsLeft = b - 1
	qd = Fn7829(m, 16788160, 3)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		f = bC
		g = x
		h = a9
		i = ap
		j = aI
		k = ca
		l = H
		n = I
		o = c
		p = J
		q = K
		r = d
		s = L
		u = N
		t = 2
		goto a
	}
	fd = qd
	goto fM
fN:
	*(*int32)(unsafe.Add(a, _consts[21])) = fd
	goto fO
av:
	dl = bC
	goto aw
ax:
	if dl != 0 {
		i8 = dl
		fj = a9
		fk = ap
		fl = aI
		goto a7
	}
	qi = *(*int32)(unsafe.Add(a, _consts[22]))
	cb = qi
	goto ay
az:
	iW = qj
	goto aA
aB:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(e == 3) != 0 {
		goto fP
	}
	fe = cb
fQ:
	qn = m.G1
	if qn == 0 {
		goto fR
	}
fS:
	ba = fe
	goto aC
fP:
	m.StepsLeft = b - 1
	ql = Fn7829(m, 16787253, 4)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		f = cb
		g = x
		h = a9
		i = ap
		j = aI
		k = v
		l = H
		n = I
		o = c
		p = J
		q = K
		r = d
		s = L
		u = N
		t = 3
		goto a
	}
	fe = ql
	goto fQ
fR:
	*(*int32)(unsafe.Add(a, _consts[22])) = fe
	goto fS
aD:
	qp = *(*int32)(unsafe.Add(a, _consts[23]))
	cc = qp
	goto aE
aF:
	iX = qq
	goto aG
aH:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(e == 4) != 0 {
		goto fT
	}
	ff = cc
fU:
	qu = m.G1
	if qu == 0 {
		goto fV
	}
fW:
	Q = ff
	goto aI
fT:
	m.StepsLeft = b - 1
	qs = Fn7829(m, 16786967, 7)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		f = ba
		g = x
		h = cc
		i = ap
		j = aI
		k = v
		l = H
		n = I
		o = c
		p = J
		q = K
		r = d
		s = L
		u = N
		t = 4
		goto a
	}
	ff = qs
	goto fU
fV:
	*(*int32)(unsafe.Add(a, _consts[23])) = ff
	goto fW
aJ:
	qw = *(*int32)(unsafe.Add(a, _consts[24]))
	cd = qw
	goto aK
aL:
	iY = qx
	goto aM
aN:
	qy = m.G1
	if base.B2i32(qy == 0)|base.B2i32(e == 5) != 0 {
		goto fX
	}
	fg = cd
fY:
	qB = m.G1
	if qB == 0 {
		goto fZ
	}
f0:
	V = fg
	goto aO
fX:
	iZ = 5
	m.StepsLeft = b - 1
	qz = Fn7829(m, 16853747, iZ)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		f = ba
		g = x
		h = Q
		i = ap
		j = cd
		k = v
		l = H
		n = I
		o = c
		p = J
		q = K
		r = d
		s = L
		u = N
		t = iZ
		goto a
	}
	fg = qz
	goto fY
fZ:
	*(*int32)(unsafe.Add(a, _consts[24])) = fg
	goto f0
aP:
	if ba&1 != 0 {
		goto f1
	}
	m.StepsLeft = b - 1
	qD = Fn7835(m, ba)
	a = m.M
	b = m.StepsLeft
	i0 = qD
f2:
	m.StepsLeft = b - 1
	i1 = Fn7835(m, 42)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = i1
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = i0
	dm = P + 32
	dn = i1
	goto aQ
f1:
	i0 = ba<<8 | 14
	goto f2
aR:
	m.StepsLeft = b - 1
	qF = Fn2960(m, 2, dm)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		f = dm
		g = x
		h = Q
		i = dn
		j = V
		k = v
		l = H
		n = I
		o = c
		p = J
		q = K
		r = d
		s = L
		u = N
		t = 6
		goto a
	}
	do = qF
	goto aS
aT:
	m.StepsLeft = b - 1
	qI = Fn2972(m, c, do)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		f = do
		g = x
		h = Q
		i = dn
		j = V
		k = v
		l = H
		n = I
		o = c
		p = J
		q = K
		r = d
		s = L
		u = N
		t = 7
		goto a
	}
	i2 = qI
	goto aU
aV:
	if Q&1 != 0 {
		goto f3
	}
	m.StepsLeft = b - 1
	qL = Fn7835(m, Q)
	a = m.M
	b = m.StepsLeft
	i3 = qL
f4:
	m.StepsLeft = b - 1
	i4 = Fn7835(m, 134)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = i4
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = i3
	dp = P + 16
	dq = i4
	goto aW
f3:
	i3 = Q<<8 | 14
	goto f4
aX:
	m.StepsLeft = b - 1
	qN = Fn2960(m, 2, dp)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
		f = dp
		g = x
		h = Q
		i = dq
		j = V
		k = v
		l = H
		n = I
		o = c
		p = J
		q = K
		r = d
		s = L
		u = N
		t = 8
		goto a
	}
	dr = qN
	goto aY
aZ:
	m.StepsLeft = b - 1
	qQ = Fn2972(m, c, dr)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		f = dr
		g = x
		h = Q
		i = dq
		j = V
		k = v
		l = H
		n = I
		o = c
		p = J
		q = K
		r = d
		s = L
		u = N
		t = 9
		goto a
	}
	i5 = qQ
	goto a0
a1:
	if V&1 != 0 {
		goto f5
	}
	m.StepsLeft = b - 1
	qT = Fn7835(m, V)
	a = m.M
	b = m.StepsLeft
	fh = qT
f6:
	m.StepsLeft = b - 1
	i6 = Fn7835(m, 38)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = i6
	*(*int32)(unsafe.Add(a, uint32(P))) = fh
	fi = fh
	ds = i6
	goto a2
f5:
	fh = V<<8 | 14
	goto f6
a3:
	m.StepsLeft = b - 1
	qV = Fn2960(m, 2, P)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		f = fi
		g = x
		h = Q
		i = ds
		j = V
		k = v
		l = H
		n = I
		o = c
		p = J
		q = K
		r = d
		s = L
		u = N
		t = 10
		goto a
	}
	dt = qV
	goto a4
a5:
	m.StepsLeft = b - 1
	qY = Fn2972(m, c, dt)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		f = dt
		g = x
		h = Q
		i = ds
		j = V
		k = v
		l = H
		n = I
		o = c
		p = J
		q = K
		r = d
		s = L
		u = N
		t = 11
		goto a
	}
	i7 = qY
	goto a6
a8:
	du = i8
	goto a9
ba:
	if du != 0 {
		jz = du
		jA = fj
		jB = fk
		jC = fl
		jD = H
		jE = I
		jF = J
		jG = K
		jH = L
		oN = N
		goto bu
	}
	i9 = 0
	ja = i9
	jb = i9
	aJ = v<<8 | 14
	aq = y + 24
	aK = v & 1
	aL = y + 16
	goto bb
bd:
	io = *(*int64)(unsafe.Add(a, uint32(aL)))
	cf = base.I32_wrap_i64(io)
	if cf&1 == 0 {
		goto f7
	}
	fm = int32(uint32(cf) >> 24)
f8:
	je = base.B2i32(fm <= Z)
	if fm <= Z {
		bb = Z
		bH = cf
		fM = je
		fN = aa
		dH = aJ
		dI = aq
		dJ = aK
		dK = aL
		w = ce
		b5 = io
		goto j
	}
	fn = cf
	fo = je
	bv = io
	goto be
f7:
	q3 = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	fm = q3
	goto f8
bf:
	jf = 2
	jg = 0
	q5 = m.G1
	if q5 == jf {
		goto f9
	}
	dv = jf
	ji = jg
ga:
	rc = m.G1
	if rc == 2 {
		goto gb
	}
	jj = jg
gc:
	rj = m.G1
	if rj == 0 {
		goto gd
	}
	fp = ji
ge:
	rl = m.G1
	jk = 0
	if base.B2i32(rl == jk)|base.B2i32(jj == jk) != 0 {
		goto gf
	}
	jl = dv
gg:
	ro = m.G1
	if ro == 0 {
		goto gh
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ry = m.G1
	if ry == 1 {
		f = Z
		g = x
		h = fn
		i = fo
		j = aa
		k = v
		l = aJ
		n = aq
		o = c
		p = aK
		q = aL
		r = d
		s = ce
		u = bv
		t = 12
		goto a
	}
	aM = jn
	goto bg
f9:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 8
	q9 = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = *(*int32)(unsafe.Add(a, uint32(jh)))
	rb = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	dv = ra
	ji = rb
	goto ga
gi:
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = 0
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 4
	ru = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = dv
	*(*int32)(unsafe.Add(a, uint32(jm)+4)) = fp
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx + 8
	jn = 0
	goto r
gb:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 4
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	jj = ri
	goto gc
gd:
	rk = *(*int32)(unsafe.Add(a, _consts[19]))
	fp = rk
	goto ge
gf:
	m.StepsLeft = b - 1
	rm = Fn2958(m, fp, dv)
	a = m.M
	b = m.StepsLeft
	rn = m.G1
	if rn == 1 {
		goto gi
	}
	jl = rm
	goto gg
gh:
	jn = jl
	goto r
bh:
	if aK != 0 {
		goto gj
	}
	m.StepsLeft = b - 1
	rA = Fn7835(m, v)
	a = m.M
	b = m.StepsLeft
	jo = rA
gk:
	dw = jo
	goto bi
gj:
	jo = aJ
	goto gk
bj:
	m.StepsLeft = b - 1
	rC = Fn2972(m, aM, dw)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		f = Z
		g = x
		h = aM
		i = dw
		j = aa
		k = v
		l = aJ
		n = aq
		o = c
		p = aK
		q = aL
		r = d
		s = ce
		u = bv
		t = 13
		goto a
	}
	jp = rC
	goto bk
bl:
	rF = *(*int32)(unsafe.Add(a, uint32(aq)))
	jq = *(*int32)(unsafe.Add(a, uint32(aa+rF)))
	bD = jq
	cg = base.B2i32(jq == 153)
	goto bm
bn:
	if cg != 0 {
		bE = aM
		dA = bD
		ci = cg
		goto h
	}
	dx = 0
	rH = m.G0
	fq = rH - 16
	if 174 < uint32(bD) {
		goto gl
	}
	ch = bD
gm:
	if ch == 0 {
		fu = dx
		goto s
	}
	rI = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(rI) <= uint32(ch) {
		fu = dx
		goto s
	}
	fr = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(fq)+12)) = fr
	jr = fr + 20
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(fr+16))))
	if rJ&1 == 0 {
		goto gn
	}
	fs = jr
gp:
	js = int32(uint32(ch) >> 9)
	rL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if uint32(rL) <= uint32(js) {
		dy = dx
		goto t
	}
	rM = *(*int32)(unsafe.Add(a, uint32(fs+4)))
	ft = *(*int32)(unsafe.Add(a, uint32(rM+js<<2)))
	if ft == 0 {
		dy = dx
		goto t
	}
	jt = ft + 20
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(ft+16))))
	if rN&1 != 0 {
		goto gq
	}
	rO = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = rO
gr:
	dy = ju + ch&511<<3 + 8
t:
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = fq + 12
	if dy == 0 {
		goto gs
	}
	rP = *(*int32)(unsafe.Add(a, uint32(dy+4)))
	fu = rP
s:
	fv = fu
gt:
	rQ = base.B2i32(fv == 0)
	if fv == 0 {
		bE = aM
		dA = rQ
		ci = cg
		goto h
	}
	rR = *(*int32)(unsafe.Add(a, uint32(aq)))
	fw = *(*int32)(unsafe.Add(a, uint32(aa+rR)))
	jv = 0
	jw = base.B2i32(fw&1 == jv)
	if jw == jv {
		goto gu
	}
	m.StepsLeft = b - 1
	rS = Fn7835(m, fw)
	a = m.M
	b = m.StepsLeft
	jx = rS
gv:
	dz = jx
	fx = jw
	goto bo
gl:
	ch = int32(uint32(bD) >> 4)
	goto gm
gn:
	rK = *(*int32)(unsafe.Add(a, uint32(jr)))
	fs = rK
	goto gp
gq:
	ju = jt
	goto gr
gs:
	fv = 0
	goto gt
gu:
	jx = fw<<8 | 14
	goto gv
bp:
	m.StepsLeft = b - 1
	rU = Fn2972(m, aM, dz)
	a = m.M
	b = m.StepsLeft
	rV = m.G1
	if rV == 1 {
		f = Z
		g = x
		h = aM
		i = dz
		j = aa
		k = v
		l = aJ
		n = aq
		o = c
		p = aK
		q = aL
		r = d
		s = fx
		u = bv
		t = 14
		goto a
	}
	jy = rU
	goto bq
br:
	m.StepsLeft = b - 1
	rX = Fn2972(m, c, bE)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		f = Z
		g = x
		h = bE
		i = dA
		j = aa
		k = v
		l = aJ
		n = aq
		o = c
		p = aK
		q = aL
		r = d
		s = ci
		u = bv
		t = 15
		goto a
	}
	fy = rX
	goto bs
bt:
	Z = Z + 1
	jc = bE
	jd = fy
	aa = aa + 4
	ce = ci
	oM = bv
	goto bc
bv:
	jI = 0
	jJ = jI
	jK = jI
	aN = d<<8 | 14
	ar = y + 24
	aO = d & 1
	aP = y + 16
	goto bw
by:
	ip = *(*int64)(unsafe.Add(a, uint32(aP)))
	ck = base.I32_wrap_i64(ip)
	if ck&1 == 0 {
		goto gw
	}
	fz = int32(uint32(ck) >> 24)
gx:
	jN = base.B2i32(fz <= ab)
	if fz <= ab {
		bb = ab
		bH = ck
		fM = jN
		fN = ac
		dH = aN
		dI = ar
		dJ = aO
		dK = aP
		w = cj
		b5 = ip
		goto j
	}
	fA = ck
	fB = jN
	bw = ip
	goto bz
gw:
	r2 = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	fz = r2
	goto gx
bA:
	jO = 2
	jP = 0
	r4 = m.G1
	if r4 == jO {
		goto gy
	}
	dB = jO
	jR = jP
gz:
	sb = m.G1
	if sb == 2 {
		goto gA
	}
	jS = jP
gB:
	si = m.G1
	if si == 0 {
		goto gC
	}
	fC = jR
gD:
	sk = m.G1
	jT = 0
	if base.B2i32(sk == jT)|base.B2i32(jS == jT) != 0 {
		goto gE
	}
	jU = dB
gF:
	sn = m.G1
	if sn == 0 {
		goto gG
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	sx = m.G1
	if sx == 1 {
		f = ab
		g = x
		h = fA
		i = fB
		j = ac
		k = v
		l = aN
		n = ar
		o = c
		p = aO
		q = aP
		r = d
		s = cj
		u = bw
		t = 16
		goto a
	}
	aQ = jW
	goto bB
gy:
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 - 8
	r8 = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(r8)))
	r9 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	sa = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	dB = r9
	jR = sa
	goto gz
gH:
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = 0
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss + 4
	st = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = dB
	*(*int32)(unsafe.Add(a, uint32(jV)+4)) = fC
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 8
	jW = 0
	goto u
gA:
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se - 4
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	jS = sh
	goto gB
gC:
	sj = *(*int32)(unsafe.Add(a, _consts[19]))
	fC = sj
	goto gD
gE:
	m.StepsLeft = b - 1
	sl = Fn2958(m, fC, dB)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		goto gH
	}
	jU = sl
	goto gF
gG:
	jW = jU
	goto u
bC:
	if aO != 0 {
		goto gI
	}
	m.StepsLeft = b - 1
	sz = Fn7835(m, d)
	a = m.M
	b = m.StepsLeft
	jX = sz
gJ:
	dC = jX
	goto bD
gI:
	jX = aN
	goto gJ
bE:
	m.StepsLeft = b - 1
	sB = Fn2972(m, aQ, dC)
	a = m.M
	b = m.StepsLeft
	sC = m.G1
	if sC == 1 {
		f = ab
		g = x
		h = aQ
		i = dC
		j = ac
		k = v
		l = aN
		n = ar
		o = c
		p = aO
		q = aP
		r = d
		s = cj
		u = bw
		t = 17
		goto a
	}
	jY = sB
	goto bF
bG:
	sE = *(*int32)(unsafe.Add(a, uint32(ar)))
	jZ = *(*int32)(unsafe.Add(a, uint32(ac+sE)))
	bF = jZ
	cl = base.B2i32(jZ == 153)
	goto bH
bI:
	if cl != 0 {
		bG = aQ
		dG = bF
		cn = cl
		goto i
	}
	dD = 0
	sG = m.G0
	fD = sG - 16
	if 174 < uint32(bF) {
		goto gK
	}
	cm = bF
gL:
	if cm == 0 {
		fH = dD
		goto v
	}
	sH = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(sH) <= uint32(cm) {
		fH = dD
		goto v
	}
	fE = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = fE
	j0 = fE + 20
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(fE+16))))
	if sI&1 == 0 {
		goto gM
	}
	fF = j0
gN:
	j1 = int32(uint32(cm) >> 9)
	sK = *(*int32)(unsafe.Add(a, uint32(fF)))
	if uint32(sK) <= uint32(j1) {
		dE = dD
		goto w
	}
	sL = *(*int32)(unsafe.Add(a, uint32(fF+4)))
	fG = *(*int32)(unsafe.Add(a, uint32(sL+j1<<2)))
	if fG == 0 {
		dE = dD
		goto w
	}
	j2 = fG + 20
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(fG+16))))
	if sM&1 != 0 {
		goto gO
	}
	sN = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = sN
gP:
	dE = j3 + cm&511<<3 + 8
w:
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = fD + 12
	if dE == 0 {
		goto gQ
	}
	sO = *(*int32)(unsafe.Add(a, uint32(dE+4)))
	fH = sO
v:
	fI = fH
gR:
	sP = base.B2i32(fI == 0)
	if fI == 0 {
		bG = aQ
		dG = sP
		cn = cl
		goto i
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ac+sQ)))
	j4 = 0
	j5 = base.B2i32(fJ&1 == j4)
	if j5 == j4 {
		goto gS
	}
	m.StepsLeft = b - 1
	sR = Fn7835(m, fJ)
	a = m.M
	b = m.StepsLeft
	j6 = sR
gT:
	dF = j6
	fK = j5
	goto bJ
gK:
	cm = int32(uint32(bF) >> 4)
	goto gL
gM:
	sJ = *(*int32)(unsafe.Add(a, uint32(j0)))
	fF = sJ
	goto gN
gO:
	j3 = j2
	goto gP
gQ:
	fI = 0
	goto gR
gS:
	j6 = fJ<<8 | 14
	goto gT
bK:
	m.StepsLeft = b - 1
	sT = Fn2972(m, aQ, dF)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == 1 {
		f = ab
		g = x
		h = aQ
		i = dF
		j = ac
		k = v
		l = aN
		n = ar
		o = c
		p = aO
		q = aP
		r = d
		s = fK
		u = bw
		t = 18
		goto a
	}
	j7 = sT
	goto bL
bM:
	m.StepsLeft = b - 1
	sW = Fn2972(m, c, bG)
	a = m.M
	b = m.StepsLeft
	sX = m.G1
	if sX == 1 {
		f = ab
		g = x
		h = bG
		i = dG
		j = ac
		k = v
		l = aN
		n = ar
		o = c
		p = aO
		q = aP
		r = d
		s = cn
		u = bw
		t = 19
		goto a
	}
	fL = sW
	goto bN
bO:
	ab = ab + 1
	jL = bG
	jM = fL
	ac = ac + 4
	cj = cn
	oO = bw
	goto bx
bP:
	if base.I32_wrap_i64(b5)&1 == 0 {
		goto gU
	}
	oP = int64(uint64(b5) >> 56)
	j8 = base.I32_wrap_i64(oP)
	oQ = oP
	fO = int32(uint32(bH) >> 24)
gV:
	j9 = fO + j8
	fP = fO
	dL = base.B2i32(j9 <= bb)
	dM = j9
	ao = oQ
	goto bQ
gU:
	s0 = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	s1 = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	j8 = s0
	oQ = b5
	fO = s1
	goto gV
bR:
	if dL != 0 {
		kB = bb
		f3 = fP
		ct = dL
		bJ = dM
		bK = dH
		bf = dI
		at = dJ
		ad = dK
		goto ca
	}
	ka = v << 8
	kb = ka
	kc = bb << 2
	kd = dM - bb
	aR = y + 24
	bc = ka | 14
	bd = v & 1
	goto bS
bU:
	ke = 2
	kf = 0
	s4 = m.G1
	if s4 == ke {
		goto gW
	}
	dO = ke
	kh = kf
gX:
	tb = m.G1
	if tb == 2 {
		goto gY
	}
	ki = kf
gZ:
	ti = m.G1
	if ti == 0 {
		goto g0
	}
	fS = kh
g1:
	tk = m.G1
	kj = 0
	if base.B2i32(tk == kj)|base.B2i32(ki == kj) != 0 {
		goto g2
	}
	kk = dO
g3:
	tn = m.G1
	if tn == 0 {
		goto g4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	tx = m.G1
	if tx == 1 {
		f = fQ
		g = x
		h = as
		i = fR
		j = be
		k = v
		l = dN
		n = aR
		o = c
		p = bc
		q = bd
		r = d
		s = w
		u = ao
		t = 20
		goto a
	}
	aS = km
	goto bV
gW:
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 - 8
	s8 = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(s8)))
	s9 = *(*int32)(unsafe.Add(a, uint32(kg)))
	ta = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	dO = s9
	kh = ta
	goto gX
g5:
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = 0
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts + 4
	tt = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = dO
	*(*int32)(unsafe.Add(a, uint32(kl)+4)) = fS
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw + 8
	km = 0
	goto x
gY:
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te - 4
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ki = th
	goto gZ
g0:
	tj = *(*int32)(unsafe.Add(a, _consts[19]))
	fS = tj
	goto g1
g2:
	m.StepsLeft = b - 1
	tl = Fn2958(m, fS, dO)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		goto g5
	}
	kk = tl
	goto g3
g4:
	km = kk
	goto x
bW:
	if bd != 0 {
		goto g6
	}
	m.StepsLeft = b - 1
	tz = Fn7835(m, v)
	a = m.M
	b = m.StepsLeft
	kn = tz
g7:
	dP = kn
	goto bX
g6:
	kn = bc
	goto g7
bY:
	m.StepsLeft = b - 1
	tB = Fn2972(m, aS, dP)
	a = m.M
	b = m.StepsLeft
	tC = m.G1
	if tC == 1 {
		f = aS
		g = x
		h = as
		i = dP
		j = be
		k = v
		l = dN
		n = aR
		o = c
		p = bc
		q = bd
		r = d
		s = w
		u = ao
		t = 21
		goto a
	}
	ko = tB
	goto bZ
b0:
	tE = *(*int32)(unsafe.Add(a, uint32(aR)))
	kp = *(*int32)(unsafe.Add(a, uint32(as+tE)))
	bI = kp
	co = base.B2i32(kp == 153)
	goto b1
b2:
	if co != 0 {
		cq = aS
		cr = bI
		cs = co
		goto k
	}
	dQ = 0
	tG = m.G0
	fT = tG - 16
	if 174 < uint32(bI) {
		goto g8
	}
	cp = bI
g9:
	if cp == 0 {
		fX = dQ
		goto y
	}
	tH = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(tH) <= uint32(cp) {
		fX = dQ
		goto y
	}
	fU = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(fT)+12)) = fU
	kq = fU + 20
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(fU+16))))
	if tI&1 == 0 {
		goto ha
	}
	fV = kq
hb:
	kr = int32(uint32(cp) >> 9)
	tK = *(*int32)(unsafe.Add(a, uint32(fV)))
	if uint32(tK) <= uint32(kr) {
		dR = dQ
		goto z
	}
	tL = *(*int32)(unsafe.Add(a, uint32(fV+4)))
	fW = *(*int32)(unsafe.Add(a, uint32(tL+kr<<2)))
	if fW == 0 {
		dR = dQ
		goto z
	}
	ks = fW + 20
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(fW+16))))
	if tM&1 != 0 {
		goto hc
	}
	tN = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = tN
hd:
	dR = kt + cp&511<<3 + 8
z:
	*(*int32)(unsafe.Add(a, uint32(fT)+8)) = fT + 12
	if dR == 0 {
		goto he
	}
	tO = *(*int32)(unsafe.Add(a, uint32(dR+4)))
	fX = tO
y:
	fY = fX
hf:
	tP = base.B2i32(fY == 0)
	if fY == 0 {
		cq = aS
		cr = tP
		cs = co
		goto k
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	fZ = *(*int32)(unsafe.Add(a, uint32(as+tQ)))
	ku = 0
	kv = base.B2i32(fZ&1 == ku)
	if kv == ku {
		goto hg
	}
	m.StepsLeft = b - 1
	tR = Fn7835(m, fZ)
	a = m.M
	b = m.StepsLeft
	kw = tR
hh:
	dS = kw
	f0 = kv
	goto b3
g8:
	cp = int32(uint32(bI) >> 4)
	goto g9
ha:
	tJ = *(*int32)(unsafe.Add(a, uint32(kq)))
	fV = tJ
	goto hb
hc:
	kt = ks
	goto hd
he:
	fY = 0
	goto hf
hg:
	kw = fZ<<8 | 14
	goto hh
b4:
	m.StepsLeft = b - 1
	tT = Fn2972(m, aS, dS)
	a = m.M
	b = m.StepsLeft
	tU = m.G1
	if tU == 1 {
		f = aS
		g = x
		h = as
		i = dS
		j = be
		k = v
		l = f0
		n = aR
		o = c
		p = bc
		q = bd
		r = d
		s = w
		u = ao
		t = 22
		goto a
	}
	kx = tT
	goto b5
b6:
	m.StepsLeft = b - 1
	tW = Fn2972(m, c, cq)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		f = cq
		g = x
		h = as
		i = cr
		j = be
		k = v
		l = cs
		n = aR
		o = c
		p = bc
		q = bd
		r = d
		s = w
		u = ao
		t = 23
		goto a
	}
	f1 = tW
	goto b7
b8:
	ky = as + 4
	f2 = be - 1
	if f2 != 0 {
		fQ = f1
		as = ky
		fR = cr
		be = f2
		dN = cs
		goto bT
	}
	kz = ky
	kA = f2
	goto b9
cb:
	bL = kB
	goto cc
cd:
	if bL != 0 {
		lb = bL
		lc = f3
		ld = ct
		le = bJ
		d1 = bK
		oV = ao
		goto cx
	}
	t1 = *(*int32)(unsafe.Add(a, _consts[27]))
	cu = t1
	goto ce
cf:
	kC = t2
	goto cg
ch:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(e == 24) != 0 {
		goto hi
	}
	f4 = cu
hj:
	t6 = m.G1
	if t6 == 0 {
		goto hk
	}
hl:
	bM = f4
	goto ci
hi:
	m.StepsLeft = b - 1
	t4 = Fn7829(m, 16787253, 4)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		f = bL
		g = x
		h = cu
		i = ct
		j = bJ
		k = v
		l = bK
		n = bf
		o = c
		p = at
		q = ad
		r = d
		s = w
		u = ao
		t = 24
		goto a
	}
	f4 = t4
	goto hj
hk:
	*(*int32)(unsafe.Add(a, _consts[27])) = f4
	goto hl
cj:
	kD = 2
	kE = 0
	t8 = m.G1
	if t8 == kD {
		goto hm
	}
	dT = kD
	kG = kE
hn:
	uf = m.G1
	if uf == 2 {
		goto ho
	}
	kH = kE
hp:
	um = m.G1
	if um == 0 {
		goto hq
	}
	f5 = kG
hr:
	uo = m.G1
	kI = 0
	if base.B2i32(uo == kI)|base.B2i32(kH == kI) != 0 {
		goto hs
	}
	kJ = dT
ht:
	ur = m.G1
	if ur == 0 {
		goto hu
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	uB = m.G1
	if uB == 1 {
		f = bL
		g = x
		h = bM
		i = ct
		j = bJ
		k = v
		l = bK
		n = bf
		o = c
		p = at
		q = ad
		r = d
		s = w
		u = ao
		t = 25
		goto a
	}
	au = kL
	goto ck
hm:
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub - 8
	uc = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(uc)))
	ud = *(*int32)(unsafe.Add(a, uint32(kF)))
	ue = *(*int32)(unsafe.Add(a, uint32(kF)+4))
	dT = ud
	kG = ue
	goto hn
hv:
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = 0
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw + 4
	ux = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = dT
	*(*int32)(unsafe.Add(a, uint32(kK)+4)) = f5
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA + 8
	kL = 0
	goto A
ho:
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui - 4
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	kH = ul
	goto hp
hq:
	un = *(*int32)(unsafe.Add(a, _consts[19]))
	f5 = un
	goto hr
hs:
	m.StepsLeft = b - 1
	up = Fn2958(m, f5, dT)
	a = m.M
	b = m.StepsLeft
	uq = m.G1
	if uq == 1 {
		goto hv
	}
	kJ = up
	goto ht
hu:
	kL = kJ
	goto A
cl:
	kM = 0
	kN = base.B2i32(bM&1 == kM)
	if kN == kM {
		goto hw
	}
	m.StepsLeft = b - 1
	uD = Fn7835(m, bM)
	a = m.M
	b = m.StepsLeft
	kP = kN
	kQ = uD
hx:
	dU = kQ
	f6 = kP
	goto cm
hw:
	kO = bM << 8
	kP = kO
	kQ = kO | 14
	goto hx
cn:
	m.StepsLeft = b - 1
	uF = Fn2972(m, au, dU)
	a = m.M
	b = m.StepsLeft
	uG = m.G1
	if uG == 1 {
		f = au
		g = x
		h = dU
		i = f6
		j = bJ
		k = v
		l = bK
		n = bf
		o = c
		p = at
		q = ad
		r = d
		s = w
		u = ao
		t = 26
		goto a
	}
	kR = uF
	goto co
cp:
	uI = *(*int32)(unsafe.Add(a, uint32(y+24)))
	oR = *(*int64)(unsafe.Add(a, uint32(y+16)))
	kS = base.I32_wrap_i64(oR)
	cv = kS
	f7 = kS & 1
	bg = uI
	df = oR
	goto cq
cr:
	if f7 == 0 {
		goto hy
	}
	iq = int64(uint64(df) >> 56)
	f9 = base.I32_wrap_i64(iq) << 2
	dW = *(*int32)(unsafe.Add(a, uint32(f9+(bg+int32(uint32(cv)>>22)&1020))))
	uN = base.B2i32(dW == 153)
	if dW == 153 {
		bN = au
		cy = dW
		cz = uN
		cA = bg
		cB = f9
		dg = iq
		goto c
	}
	cw = dW
	kU = f9
	oS = iq
hz:
	dX = 0
	uO = m.G0
	ga = uO - 16
	if 174 < uint32(cw) {
		goto hA
	}
	cx = cw
hB:
	if cx == 0 {
		ge = dX
		goto B
	}
	uP = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(uP) <= uint32(cx) {
		ge = dX
		goto B
	}
	gb = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = gb
	kV = gb + 20
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(gb+16))))
	if uQ&1 == 0 {
		goto hC
	}
	gc = kV
hD:
	kW = int32(uint32(cx) >> 9)
	uS = *(*int32)(unsafe.Add(a, uint32(gc)))
	if uint32(uS) <= uint32(kW) {
		dY = dX
		goto C
	}
	uT = *(*int32)(unsafe.Add(a, uint32(gc+4)))
	gd = *(*int32)(unsafe.Add(a, uint32(uT+kW<<2)))
	if gd == 0 {
		dY = dX
		goto C
	}
	kX = gd + 20
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(gd+16))))
	if uU&1 != 0 {
		goto hE
	}
	uV = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = uV
hF:
	dY = kY + cx&511<<3 + 8
C:
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = ga + 12
	if dY == 0 {
		goto hG
	}
	uW = *(*int32)(unsafe.Add(a, uint32(dY+4)))
	ge = uW
B:
	gf = ge
hH:
	uX = base.B2i32(gf == 0)
	if gf == 0 {
		bN = au
		cy = cw
		cz = uX
		cA = bg
		cB = kU
		dg = oS
		goto c
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(y+24)))
	ir = *(*int64)(unsafe.Add(a, uint32(y+16)))
	dZ = base.I32_wrap_i64(ir)
	if dZ&1 == 0 {
		goto hI
	}
	oT = int64(uint64(ir) >> 56)
	k0 = base.I32_wrap_i64(oT)
	oU = oT
	k1 = int32(uint32(dZ) >> 24)
hJ:
	k2 = 2
	k3 = k1 << (uint(k2) % 32)
	gg = *(*int32)(unsafe.Add(a, uint32(k3+(kZ+k0<<(uint(k2)%32)))))
	k4 = 0
	k5 = base.B2i32(gg&1 == k4)
	if k5 == k4 {
		goto hK
	}
	m.StepsLeft = b - 1
	u0 = Fn7835(m, gg)
	a = m.M
	b = m.StepsLeft
	k7 = k5
	k8 = u0
hL:
	d0 = k8
	gh = k7
	gi = kZ
	gj = k3
	is = oU
	goto cs
hy:
	uK = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	kT = 2
	f8 = uK << (uint(kT) % 32)
	uL = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	dV = *(*int32)(unsafe.Add(a, uint32(f8+(bg+uL<<(uint(kT)%32)))))
	uM = base.B2i32(dV != 153)
	if dV != 153 {
		cw = dV
		kU = f8
		oS = df
		goto hz
	}
	bN = au
	cy = dV
	cz = uM
	cA = bg
	cB = f8
	dg = df
	goto c
hA:
	cx = int32(uint32(cw) >> 4)
	goto hB
hC:
	uR = *(*int32)(unsafe.Add(a, uint32(kV)))
	gc = uR
	goto hD
hE:
	kY = kX
	goto hF
hG:
	gf = 0
	goto hH
hI:
	uY = *(*int32)(unsafe.Add(a, uint32(dZ+12)))
	uZ = *(*int32)(unsafe.Add(a, uint32(dZ+8)))
	k0 = uY
	oU = ir
	k1 = uZ
	goto hJ
hK:
	k6 = gg << 8
	k7 = k6
	k8 = k6 | 14
	goto hL
ct:
	m.StepsLeft = b - 1
	u2 = Fn2972(m, au, d0)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		f = au
		g = x
		h = d0
		i = gh
		j = gi
		k = v
		l = gj
		n = bf
		o = c
		p = at
		q = ad
		r = d
		s = w
		u = is
		t = 27
		goto a
	}
	k9 = u2
	goto cu
cv:
	m.StepsLeft = b - 1
	u5 = Fn2972(m, c, bN)
	a = m.M
	b = m.StepsLeft
	u6 = m.G1
	if u6 == 1 {
		f = bN
		g = x
		h = cy
		i = cz
		j = cA
		k = v
		l = cB
		n = bf
		o = c
		p = at
		q = ad
		r = d
		s = w
		u = dg
		t = 28
		goto a
	}
	la = u5
	goto cw
cy:
	oW = *(*int64)(unsafe.Add(a, uint32(y+16)))
	lf = base.I32_wrap_i64(oW)
	av = lf
	gk = lf & 1
	b6 = oW
	goto cz
cA:
	if gk == 0 {
		goto hM
	}
	gr = base.I32_wrap_i64(int64(uint64(b6) >> 56))
	gs = int32(uint32(av) >> 24)
	va = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	it = int64(uint64(b6) >> 32)
	gt = base.I32_wrap_i64(it) & 255
	lh = gr + gs + int32(uint32(va)>>2)&1 + gt
	vb = base.B2i32(x == 0)
	if x == 0 {
		ea = b8
		gL = vb
		cG = gr
		eb = gt
		ec = gs
		ed = d1
		R = lh
		ee = at
		ef = ad
		a6 = it
		goto m
	}
	li = b8
	gu = gr
	gv = gt
	lj = gs
	lk = d1
	cC = lh
	ll = at
	iu = it
hN:
	gw = gu + lj
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(li))))
	cD = gw + int32(uint32(vc)>>2)&1
	vd = base.B2i32(cC <= cD)
	if cC <= cD {
		eo = vd
		bn = gw
		bo = gu
		W = gv
		ae = cD
		aA = lk
		S = cC
		T = ll
		U = ad
		aH = iu
		goto d
	}
	lm = v << 8
	ln = lm
	lo = gw
	lp = cD << 2
	lq = gv
	lr = cD
	aT = lm | 14
	aw = cC
	aU = v & 1
	ax = y + 24
	bx = iu
	goto cB
hM:
	gl = *(*int32)(unsafe.Add(a, uint32(av+16)))
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	gm = int32(uint32(u9)>>2) & 1
	gn = *(*int32)(unsafe.Add(a, uint32(av+12)))
	gp = *(*int32)(unsafe.Add(a, uint32(av+8)))
	gq = gm + (gn + gp)
	lg = gl + gq
	if x != 0 {
		li = av
		gu = gn
		gv = gl
		lj = gp
		lk = gq
		cC = lg
		ll = gm
		iu = b6
		goto hN
	}
	ea = av
	gL = x
	cG = gn
	eb = gl
	ec = gp
	ed = gq
	R = lg
	ee = gm
	ef = ad
	a6 = b6
	goto m
cD:
	ls = 2
	lt = 0
	vf = m.G1
	if vf == ls {
		goto hO
	}
	d3 = ls
	lv = lt
hP:
	vm = m.G1
	if vm == 2 {
		goto hQ
	}
	lw = lt
hR:
	vt = m.G1
	if vt == 0 {
		goto hS
	}
	gz = lv
hT:
	vv = m.G1
	lx = 0
	if base.B2i32(vv == lx)|base.B2i32(lw == lx) != 0 {
		goto hU
	}
	ly = d3
hV:
	vy = m.G1
	if vy == 0 {
		goto hW
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	vI = m.G1
	if vI == 1 {
		f = gx
		g = d2
		h = ay
		i = gy
		j = bh
		k = v
		l = aT
		n = aw
		o = c
		p = aU
		q = ax
		r = d
		s = w
		u = bx
		t = 29
		goto a
	}
	aV = lA
	goto cE
hO:
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi - 8
	vj = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(vj)))
	vk = *(*int32)(unsafe.Add(a, uint32(lu)))
	vl = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	d3 = vk
	lv = vl
	goto hP
hX:
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = 0
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD + 4
	vE = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = d3
	*(*int32)(unsafe.Add(a, uint32(lz)+4)) = gz
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH + 8
	lA = 0
	goto D
hQ:
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp - 4
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	lw = vs
	goto hR
hS:
	vu = *(*int32)(unsafe.Add(a, _consts[19]))
	gz = vu
	goto hT
hU:
	m.StepsLeft = b - 1
	vw = Fn2958(m, gz, d3)
	a = m.M
	b = m.StepsLeft
	vx = m.G1
	if vx == 1 {
		goto hX
	}
	ly = vw
	goto hV
hW:
	lA = ly
	goto D
cF:
	if aU != 0 {
		goto hY
	}
	m.StepsLeft = b - 1
	vK = Fn7835(m, v)
	a = m.M
	b = m.StepsLeft
	lB = vK
hZ:
	d4 = lB
	goto cG
hY:
	lB = aT
	goto hZ
cH:
	m.StepsLeft = b - 1
	vM = Fn2972(m, aV, d4)
	a = m.M
	b = m.StepsLeft
	vN = m.G1
	if vN == 1 {
		f = aV
		g = d2
		h = ay
		i = d4
		j = bh
		k = v
		l = aT
		n = aw
		o = c
		p = aU
		q = ax
		r = d
		s = w
		u = bx
		t = 30
		goto a
	}
	lC = vM
	goto cI
cJ:
	vP = *(*int32)(unsafe.Add(a, uint32(ax)))
	lD = *(*int32)(unsafe.Add(a, uint32(ay+vP)))
	d5 = base.B2i32(lD == 153)
	bi = lD
	goto cK
cL:
	if d5 != 0 {
		cF = aV
		bO = d5
		bP = bi
		goto l
	}
	d6 = 0
	vR = m.G0
	gA = vR - 16
	if 174 < uint32(bi) {
		goto h0
	}
	cE = bi
h1:
	if cE == 0 {
		gE = d6
		goto E
	}
	vS = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(vS) <= uint32(cE) {
		gE = d6
		goto E
	}
	gB = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(gA)+12)) = gB
	lE = gB + 20
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(gB+16))))
	if vT&1 == 0 {
		goto h2
	}
	gC = lE
h3:
	lF = int32(uint32(cE) >> 9)
	vV = *(*int32)(unsafe.Add(a, uint32(gC)))
	if uint32(vV) <= uint32(lF) {
		d7 = d6
		goto F
	}
	vW = *(*int32)(unsafe.Add(a, uint32(gC+4)))
	gD = *(*int32)(unsafe.Add(a, uint32(vW+lF<<2)))
	if gD == 0 {
		d7 = d6
		goto F
	}
	lG = gD + 20
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(gD+16))))
	if vX&1 != 0 {
		goto h4
	}
	vY = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = vY
h5:
	d7 = lH + cE&511<<3 + 8
F:
	*(*int32)(unsafe.Add(a, uint32(gA)+8)) = gA + 12
	if d7 == 0 {
		goto h6
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(d7+4)))
	gE = vZ
E:
	gF = gE
h7:
	v0 = base.B2i32(gF == 0)
	if gF == 0 {
		cF = aV
		bO = v0
		bP = bi
		goto l
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	gG = *(*int32)(unsafe.Add(a, uint32(ay+v1)))
	lI = 0
	lJ = base.B2i32(gG&1 == lI)
	if lJ == lI {
		goto h8
	}
	m.StepsLeft = b - 1
	v2 = Fn7835(m, gG)
	a = m.M
	b = m.StepsLeft
	lL = lJ
	lM = v2
h9:
	gH = lL
	d8 = lM
	goto cM
h0:
	cE = int32(uint32(bi) >> 4)
	goto h1
h2:
	vU = *(*int32)(unsafe.Add(a, uint32(lE)))
	gC = vU
	goto h3
h4:
	lH = lG
	goto h5
h6:
	gF = 0
	goto h7
h8:
	lK = gG << 8
	lL = lK
	lM = lK | 14
	goto h9
cN:
	m.StepsLeft = b - 1
	v4 = Fn2972(m, aV, d8)
	a = m.M
	b = m.StepsLeft
	v5 = m.G1
	if v5 == 1 {
		f = aV
		g = gH
		h = ay
		i = d8
		j = bh
		k = v
		l = aT
		n = aw
		o = c
		p = aU
		q = ax
		r = d
		s = w
		u = bx
		t = 31
		goto a
	}
	lN = v4
	goto cO
cP:
	m.StepsLeft = b - 1
	v7 = Fn2972(m, c, cF)
	a = m.M
	b = m.StepsLeft
	v8 = m.G1
	if v8 == 1 {
		f = cF
		g = bO
		h = ay
		i = bP
		j = bh
		k = v
		l = aT
		n = aw
		o = c
		p = aU
		q = ax
		r = d
		s = w
		u = bx
		t = 32
		goto a
	}
	lO = v7
	goto cQ
cR:
	lP = ay + 4
	d9 = bh + 1
	lQ = base.B2i32(d9 < aw)
	if d9 < aw {
		gx = lQ
		d2 = bO
		ay = lP
		gy = bP
		bh = d9
		goto cC
	}
	gI = lQ
	gJ = lP
	gK = d9
	goto cS
cT:
	gM = cG + ec
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	cH = gM + int32(uint32(wc)>>2)&1
	wd = base.B2i32(R <= cH)
	if R <= cH {
		eo = wd
		bn = gM
		bo = cG
		W = eb
		ae = cH
		aA = ed
		S = R
		T = ee
		U = ef
		aH = a6
		goto d
	}
	lR = d << 8
	lS = lR
	lT = gM
	lU = cH << 2
	lV = cH
	bj = lR | 14
	bk = d & 1
	aW = y + 24
	goto cU
cW:
	lW = 2
	lX = 0
	wf = m.G1
	if wf == lW {
		goto ia
	}
	eh = lW
	lZ = lX
ib:
	wm = m.G1
	if wm == 2 {
		goto ic
	}
	l2 = lX
id:
	wt = m.G1
	if wt == 0 {
		goto ie
	}
	gP = lZ
ig:
	wv = m.G1
	l3 = 0
	if base.B2i32(wv == l3)|base.B2i32(l2 == l3) != 0 {
		goto ih
	}
	l4 = eh
ii:
	wy = m.G1
	if wy == 0 {
		goto ij
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	wI = m.G1
	if wI == 1 {
		f = gN
		g = eg
		h = az
		i = gO
		j = bl
		k = v
		l = bj
		n = R
		o = c
		p = bk
		q = aW
		r = d
		s = w
		u = a6
		t = 33
		goto a
	}
	aX = l6
	goto cX
ia:
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi - 8
	wj = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(wj)))
	wk = *(*int32)(unsafe.Add(a, uint32(lY)))
	wl = *(*int32)(unsafe.Add(a, uint32(lY)+4))
	eh = wk
	lZ = wl
	goto ib
ik:
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = 0
	wB = m.G2
	wC = m.G2
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = wD + 4
	wE = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = eh
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = gP
	wF = m.G2
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wH + 8
	l6 = 0
	goto G
ic:
	wn = m.G2
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = wp - 4
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	l2 = ws
	goto id
ie:
	wu = *(*int32)(unsafe.Add(a, _consts[19]))
	gP = wu
	goto ig
ih:
	m.StepsLeft = b - 1
	ww = Fn2958(m, gP, eh)
	a = m.M
	b = m.StepsLeft
	wx = m.G1
	if wx == 1 {
		goto ik
	}
	l4 = ww
	goto ii
ij:
	l6 = l4
	goto G
cY:
	if bk != 0 {
		goto il
	}
	m.StepsLeft = b - 1
	wK = Fn7835(m, d)
	a = m.M
	b = m.StepsLeft
	l7 = wK
im:
	ei = l7
	goto cZ
il:
	l7 = bj
	goto im
c0:
	m.StepsLeft = b - 1
	wM = Fn2972(m, aX, ei)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		f = aX
		g = eg
		h = az
		i = ei
		j = bl
		k = v
		l = bj
		n = R
		o = c
		p = bk
		q = aW
		r = d
		s = w
		u = a6
		t = 34
		goto a
	}
	l8 = wM
	goto c1
c2:
	wP = *(*int32)(unsafe.Add(a, uint32(aW)))
	l9 = *(*int32)(unsafe.Add(a, uint32(az+wP)))
	ej = base.B2i32(l9 == 153)
	bm = l9
	goto c3
c4:
	if ej != 0 {
		cJ = aX
		cK = ej
		cL = bm
		goto n
	}
	ek = 0
	wR = m.G0
	gQ = wR - 16
	if 174 < uint32(bm) {
		goto in
	}
	cI = bm
io:
	if cI == 0 {
		gU = ek
		goto H
	}
	wS = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(wS) <= uint32(cI) {
		gU = ek
		goto H
	}
	gR = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(gQ)+12)) = gR
	ma = gR + 20
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(gR+16))))
	if wT&1 == 0 {
		goto ip
	}
	gS = ma
iq:
	mb = int32(uint32(cI) >> 9)
	wV = *(*int32)(unsafe.Add(a, uint32(gS)))
	if uint32(wV) <= uint32(mb) {
		el = ek
		goto I
	}
	wW = *(*int32)(unsafe.Add(a, uint32(gS+4)))
	gT = *(*int32)(unsafe.Add(a, uint32(wW+mb<<2)))
	if gT == 0 {
		el = ek
		goto I
	}
	mc = gT + 20
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(gT+16))))
	if wX&1 != 0 {
		goto ir
	}
	wY = *(*int32)(unsafe.Add(a, uint32(mc)))
	md = wY
is:
	el = md + cI&511<<3 + 8
I:
	*(*int32)(unsafe.Add(a, uint32(gQ)+8)) = gQ + 12
	if el == 0 {
		goto it
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(el+4)))
	gU = wZ
H:
	gV = gU
iu:
	w0 = base.B2i32(gV == 0)
	if gV == 0 {
		cJ = aX
		cK = w0
		cL = bm
		goto n
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	gW = *(*int32)(unsafe.Add(a, uint32(az+w1)))
	me = 0
	mf = base.B2i32(gW&1 == me)
	if mf == me {
		goto iv
	}
	m.StepsLeft = b - 1
	w2 = Fn7835(m, gW)
	a = m.M
	b = m.StepsLeft
	mh = mf
	mi = w2
iw:
	gX = mh
	em = mi
	goto c5
in:
	cI = int32(uint32(bm) >> 4)
	goto io
ip:
	wU = *(*int32)(unsafe.Add(a, uint32(ma)))
	gS = wU
	goto iq
ir:
	md = mc
	goto is
it:
	gV = 0
	goto iu
iv:
	mg = gW << 8
	mh = mg
	mi = mg | 14
	goto iw
c6:
	m.StepsLeft = b - 1
	w4 = Fn2972(m, aX, em)
	a = m.M
	b = m.StepsLeft
	w5 = m.G1
	if w5 == 1 {
		f = aX
		g = gX
		h = az
		i = em
		j = bl
		k = v
		l = bj
		n = R
		o = c
		p = bk
		q = aW
		r = d
		s = w
		u = a6
		t = 35
		goto a
	}
	mj = w4
	goto c7
c8:
	m.StepsLeft = b - 1
	w7 = Fn2972(m, c, cJ)
	a = m.M
	b = m.StepsLeft
	w8 = m.G1
	if w8 == 1 {
		f = cJ
		g = cK
		h = az
		i = cL
		j = bl
		k = v
		l = bj
		n = R
		o = c
		p = bk
		q = aW
		r = d
		s = w
		u = a6
		t = 36
		goto a
	}
	mk = w7
	goto c9
da:
	ml = az + 4
	en = bl + 1
	mm = base.B2i32(en < R)
	if en < R {
		gN = mm
		eg = cK
		az = ml
		gO = cL
		bl = en
		goto cV
	}
	mn = mm
	mo = ml
	mp = en
	goto db
dc:
	ep = eo
	goto dd
de:
	if ep != 0 {
		mC = ep
		g1 = bn
		g2 = bo
		goto ds
	}
	xc = *(*int32)(unsafe.Add(a, _consts[28]))
	cM = xc
	goto df
dg:
	mq = xd
	goto dh
di:
	xe = m.G1
	if base.B2i32(xe == 0)|base.B2i32(e == 37) != 0 {
		goto ix
	}
	gY = cM
iy:
	xh = m.G1
	if xh == 0 {
		goto iz
	}
iA:
	bp = gY
	goto dj
ix:
	m.StepsLeft = b - 1
	xf = Fn7829(m, 16780316, 5)
	a = m.M
	b = m.StepsLeft
	xg = m.G1
	if xg == 1 {
		f = cM
		g = bn
		h = bo
		i = W
		j = ae
		k = v
		l = aA
		n = S
		o = c
		p = T
		q = U
		r = d
		s = w
		u = aH
		t = 37
		goto a
	}
	gY = xf
	goto iy
iz:
	*(*int32)(unsafe.Add(a, _consts[28])) = gY
	goto iA
dk:
	mr = 2
	ms = 0
	xj = m.G1
	if xj == mr {
		goto iB
	}
	eq = mr
	mu = ms
iC:
	xq = m.G1
	if xq == 2 {
		goto iD
	}
	mv = ms
iE:
	xx = m.G1
	if xx == 0 {
		goto iF
	}
	gZ = mu
iG:
	xz = m.G1
	mw = 0
	if base.B2i32(xz == mw)|base.B2i32(mv == mw) != 0 {
		goto iH
	}
	mx = eq
iI:
	xC = m.G1
	if xC == 0 {
		goto iJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	xM = m.G1
	if xM == 1 {
		f = bp
		g = bn
		h = bo
		i = W
		j = ae
		k = v
		l = aA
		n = S
		o = c
		p = T
		q = U
		r = d
		s = w
		u = aH
		t = 38
		goto a
	}
	bQ = mz
	goto dl
iB:
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm - 8
	xn = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(xn)))
	xo = *(*int32)(unsafe.Add(a, uint32(mt)))
	xp = *(*int32)(unsafe.Add(a, uint32(mt)+4))
	eq = xo
	mu = xp
	goto iC
iK:
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = 0
	xF = m.G2
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	*(*int32)(unsafe.Add(a, uint32(xF))) = xH + 4
	xI = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(my))) = eq
	*(*int32)(unsafe.Add(a, uint32(my)+4)) = gZ
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL + 8
	mz = 0
	goto J
iD:
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt - 4
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	mv = xw
	goto iE
iF:
	xy = *(*int32)(unsafe.Add(a, _consts[19]))
	gZ = xy
	goto iG
iH:
	m.StepsLeft = b - 1
	xA = Fn2958(m, gZ, eq)
	a = m.M
	b = m.StepsLeft
	xB = m.G1
	if xB == 1 {
		goto iK
	}
	mx = xA
	goto iI
iJ:
	mz = mx
	goto J
dm:
	xO = base.B2i32(bp&1 == 0)
	if bp&1 == 0 {
		goto iL
	}
	mA = bp<<8 | 14
iM:
	er = mA
	es = xO
	goto dn
iL:
	m.StepsLeft = b - 1
	xP = Fn7835(m, bp)
	a = m.M
	b = m.StepsLeft
	mA = xP
	goto iM
do:
	m.StepsLeft = b - 1
	xR = Fn2972(m, bQ, er)
	a = m.M
	b = m.StepsLeft
	xS = m.G1
	if xS == 1 {
		f = er
		g = es
		h = bQ
		i = W
		j = ae
		k = v
		l = aA
		n = S
		o = c
		p = T
		q = U
		r = d
		s = w
		u = aH
		t = 39
		goto a
	}
	g0 = xR
	goto dp
dq:
	m.StepsLeft = b - 1
	xU = Fn2972(m, c, bQ)
	a = m.M
	b = m.StepsLeft
	xV = m.G1
	if xV == 1 {
		f = g0
		g = es
		h = bQ
		i = W
		j = ae
		k = v
		l = aA
		n = S
		o = c
		p = T
		q = U
		r = d
		s = w
		u = aH
		t = 40
		goto a
	}
	mB = xU
	goto dr
dt:
	et = mC
	goto du
dv:
	if et != 0 {
		hH = et
		bV = g1
		eL = g2
		aE = W
		c5 = ae
		C = v
		D = aA
		E = S
		F = T
		G = U
		a7 = aH
		goto o
	}
	xY = *(*int32)(unsafe.Add(a, uint32(y+24)))
	oX = *(*int64)(unsafe.Add(a, uint32(y+16)))
	mD = base.I32_wrap_i64(oX)
	af = mD
	g3 = mD & 1
	bR = xY
	by = oX
	goto dw
dx:
	if g3 == 0 {
		goto iN
	}
	mH = int32(uint32(af)>>8) & 4
	mI = 2
	g4 = mH
	g5 = ae
	g6 = mH + (bR + int32(uint32(af)>>22)&1020 + base.I32_wrap_i64(int64(uint64(by)>>56))<<(uint(mI)%32) + base.I32_wrap_i64(int64(uint64(by)>>32))&255<<(uint(mI)%32))
	cN = int32(uint32(af)>>1) & 127
iO:
	ev = 0
	mJ = base.B2i32(cN <= ev)
	if cN <= ev {
		bT = ev
		cR = mJ
		cS = cN
		cT = g4
		cU = g5
		eD = v
		bU = g6
		cV = S
		cW = T
		cX = U
		dh = by
		goto e
	}
	x3 = *(*int32)(unsafe.Add(a, _consts[29]))
	g7 = ev
	g8 = mJ
	g9 = cN
	ha = g4
	hb = g5
	cO = x3
	aB = g6
	goto dy
iP:
	x1 = *(*int32)(unsafe.Add(a, uint32(af+24)))
	x2 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	g4 = W
	g5 = eu
	g6 = bR + (eu-x1)<<2
	cN = x2
	goto iO
iN:
	eu = *(*int32)(unsafe.Add(a, uint32(af+32)))
	mE = base.B2i32(af == -24)
	if mE == 0 {
		goto iQ
	}
	mG = mE
iR:
	bT = 0
	cR = mG
	cS = bR
	cT = W
	cU = eu
	eD = v
	bU = bR + eu<<2
	cV = S
	cW = T
	cX = U
	dh = by
	goto e
iQ:
	x0 = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	mF = x0 & 48
	if mF != 0 {
		goto iP
	}
	mG = mF
	goto iR
dz:
	mK = x4
	goto dA
dB:
	x5 = m.G1
	if base.B2i32(x5 == 0)|base.B2i32(e == 41) != 0 {
		goto iS
	}
	hc = cO
iT:
	x8 = m.G1
	if x8 == 0 {
		goto iU
	}
iV:
	ag = hc
	goto dC
iS:
	m.StepsLeft = b - 1
	x6 = Fn7829(m, 16831538, 6)
	a = m.M
	b = m.StepsLeft
	x7 = m.G1
	if x7 == 1 {
		f = g7
		g = g8
		h = g9
		i = ha
		j = hb
		k = cO
		l = aB
		n = S
		o = c
		p = T
		q = U
		r = d
		s = w
		u = by
		t = 41
		goto a
	}
	hc = x6
	goto iT
iU:
	*(*int32)(unsafe.Add(a, _consts[29])) = hc
	goto iV
dD:
	mL = ag << 8
	mM = mL
	mN = aB
	aY = y + 16
	aZ = mL | 14
	a0 = ag & 1
	goto dE
dG:
	e3 = *(*int64)(unsafe.Add(a, uint32(aY)))
	bS = base.I32_wrap_i64(e3)
	if base.I32_wrap_i64(e3&1) != 0 {
		goto iW
	}
	mR = 0
	if bS == -24 {
		bq = mR
		goto f
	}
	yb = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	if yb&48 == 0 {
		bq = mR
		goto f
	}
	yc = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	bq = yc
f:
	mS = base.B2i32(bq <= ah)
	if bq <= ah {
		bT = ah
		cR = mS
		cS = ai
		cT = bq
		cU = bS
		eD = ag
		bU = aB
		cV = aY
		cW = aZ
		cX = a0
		dh = e3
		goto e
	}
	ew = mS
	hd = bq
	he = bS
	bz = e3
	goto dH
iW:
	bq = int32(uint32(bS)>>1) & 127
	goto f
dI:
	mT = 2
	mU = 0
	ye = m.G1
	if ye == mT {
		goto iX
	}
	ex = mT
	mW = mU
iY:
	yl = m.G1
	if yl == 2 {
		goto iZ
	}
	mX = mU
i0:
	ys = m.G1
	if ys == 0 {
		goto i1
	}
	hf = mW
i2:
	yu = m.G1
	mY = 0
	if base.B2i32(yu == mY)|base.B2i32(mX == mY) != 0 {
		goto i3
	}
	mZ = ex
i4:
	yx = m.G1
	if yx == 0 {
		goto i5
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	yH = m.G1
	if yH == 1 {
		f = ah
		g = ew
		h = ai
		i = hd
		j = he
		k = ag
		l = aB
		n = aY
		o = c
		p = aZ
		q = a0
		r = d
		s = w
		u = bz
		t = 42
		goto a
	}
	aC = m1
	goto dJ
iX:
	yf = m.G2
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yf))) = yh - 8
	yi = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(yi)))
	yj = *(*int32)(unsafe.Add(a, uint32(mV)))
	yk = *(*int32)(unsafe.Add(a, uint32(mV)+4))
	ex = yj
	mW = yk
	goto iY
i6:
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yz))) = 0
	yA = m.G2
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	*(*int32)(unsafe.Add(a, uint32(yA))) = yC + 4
	yD = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(yD)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = ex
	*(*int32)(unsafe.Add(a, uint32(m0)+4)) = hf
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG + 8
	m1 = 0
	goto K
iZ:
	ym = m.G2
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = yo - 4
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	mX = yr
	goto i0
i1:
	yt = *(*int32)(unsafe.Add(a, _consts[19]))
	hf = yt
	goto i2
i3:
	m.StepsLeft = b - 1
	yv = Fn2958(m, hf, ex)
	a = m.M
	b = m.StepsLeft
	yw = m.G1
	if yw == 1 {
		goto i6
	}
	mZ = yv
	goto i4
i5:
	m1 = mZ
	goto K
dK:
	if a0 != 0 {
		goto i7
	}
	m.StepsLeft = b - 1
	yJ = Fn7835(m, ag)
	a = m.M
	b = m.StepsLeft
	m2 = yJ
i8:
	cP = m2
	goto dL
i7:
	m2 = aZ
	goto i8
dM:
	m.StepsLeft = b - 1
	yL = Fn2972(m, aC, cP)
	a = m.M
	b = m.StepsLeft
	yM = m.G1
	if yM == 1 {
		f = ah
		g = ew
		h = ai
		i = cP
		j = aC
		k = ag
		l = aB
		n = aY
		o = c
		p = aZ
		q = a0
		r = d
		s = w
		u = bz
		t = 43
		goto a
	}
	m3 = yL
	goto dN
dO:
	hg = *(*int32)(unsafe.Add(a, uint32(ai)))
	ey = 0
	yO = m.G0
	hh = yO - 16
	if 174 < uint32(hg) {
		goto i9
	}
	cQ = hg
ja:
	if cQ == 0 {
		hl = ey
		goto L
	}
	yP = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(yP) <= uint32(cQ) {
		hl = ey
		goto L
	}
	hi = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(hh)+12)) = hi
	m4 = hi + 20
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(hi+16))))
	if yQ&1 == 0 {
		goto jb
	}
	hj = m4
jc:
	m5 = int32(uint32(cQ) >> 9)
	yS = *(*int32)(unsafe.Add(a, uint32(hj)))
	if uint32(yS) <= uint32(m5) {
		ez = ey
		goto M
	}
	yT = *(*int32)(unsafe.Add(a, uint32(hj+4)))
	hk = *(*int32)(unsafe.Add(a, uint32(yT+m5<<2)))
	if hk == 0 {
		ez = ey
		goto M
	}
	m6 = hk + 20
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(hk+16))))
	if yU&1 != 0 {
		goto jd
	}
	yV = *(*int32)(unsafe.Add(a, uint32(m6)))
	m7 = yV
je:
	ez = m7 + cQ&511<<3 + 8
M:
	*(*int32)(unsafe.Add(a, uint32(hh)+8)) = hh + 12
	if ez == 0 {
		goto jf
	}
	yW = *(*int32)(unsafe.Add(a, uint32(ez+4)))
	hl = yW
L:
	m8 = hl
jg:
	eA = base.B2i32(m8 == 0)
	goto dP
i9:
	cQ = int32(uint32(hg) >> 4)
	goto ja
jb:
	yR = *(*int32)(unsafe.Add(a, uint32(m4)))
	hj = yR
	goto jc
jd:
	m7 = m6
	goto je
jf:
	m8 = 0
	goto jg
dQ:
	if eA != 0 {
		ho = eA
		eC = cP
		goto dU
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ai)))
	m9 = 0
	na = base.B2i32(hm&1 == m9)
	if na == m9 {
		goto jh
	}
	m.StepsLeft = b - 1
	yY = Fn7835(m, hm)
	a = m.M
	b = m.StepsLeft
	nc = na
	nd = yY
ji:
	hn = nc
	eB = nd
	goto dR
jh:
	nb = hm << 8
	nc = nb
	nd = nb | 14
	goto ji
dS:
	m.StepsLeft = b - 1
	y0 = Fn2972(m, aC, eB)
	a = m.M
	b = m.StepsLeft
	y1 = m.G1
	if y1 == 1 {
		f = ah
		g = hn
		h = ai
		i = eB
		j = aC
		k = ag
		l = aB
		n = aY
		o = c
		p = aZ
		q = a0
		r = d
		s = w
		u = bz
		t = 44
		goto a
	}
	ne = y0
	goto dT
dV:
	m.StepsLeft = b - 1
	y3 = Fn2972(m, c, aC)
	a = m.M
	b = m.StepsLeft
	y4 = m.G1
	if y4 == 1 {
		f = ah
		g = ho
		h = ai
		i = eC
		j = aC
		k = ag
		l = aB
		n = aY
		o = c
		p = aZ
		q = a0
		r = d
		s = w
		u = bz
		t = 45
		goto a
	}
	hp = y3
	goto dW
dX:
	ah = ah + 1
	mO = hp
	ai = ai + 4
	mP = eC
	mQ = aC
	oY = bz
	goto dF
dY:
	y7 = *(*int32)(unsafe.Add(a, _consts[30]))
	cY = y7
	goto dZ
d0:
	nf = y8
	goto d1
d2:
	y9 = m.G1
	if base.B2i32(y9 == 0)|base.B2i32(e == 46) != 0 {
		goto jj
	}
	hq = cY
jk:
	zc = m.G1
	if zc == 0 {
		goto jl
	}
jm:
	aj = hq
	goto d3
jj:
	m.StepsLeft = b - 1
	za = Fn7829(m, 16780594, 3)
	a = m.M
	b = m.StepsLeft
	zb = m.G1
	if zb == 1 {
		f = bT
		g = cR
		h = cS
		i = cT
		j = cU
		k = cY
		l = bU
		n = cV
		o = c
		p = cW
		q = cX
		r = d
		s = w
		u = dh
		t = 46
		goto a
	}
	hq = za
	goto jk
jl:
	*(*int32)(unsafe.Add(a, _consts[30])) = hq
	goto jm
d4:
	ng = aj << 8
	nh = ng
	ni = bU + bT<<2
	a1 = y + 16
	a2 = ng | 14
	a3 = aj & 1
	goto d5
d7:
	di = *(*int64)(unsafe.Add(a, uint32(a1)))
	if base.I32_wrap_i64(di&1) != 0 {
		goto jn
	}
	ht = 0
	cZ = base.I32_wrap_i64(di)
	c0 = cZ + 24
	if c0 == ht {
		c1 = cZ
		br = ht
		c2 = c0
		goto g
	}
	zf = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	if zf&48 == 0 {
		c1 = cZ
		br = ht
		c2 = c0
		goto g
	}
	zg = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = cZ
	br = zg
	c2 = c0
g:
	nl = base.B2i32(br <= ak)
	if br <= ak {
		hH = ak
		bV = nl
		eL = al
		aE = c1
		c5 = br
		C = aj
		D = c2
		E = a1
		F = a2
		G = a3
		a7 = di
		goto o
	}
	eE = nl
	hu = c1
	hv = br
	bs = c2
	bA = di
	goto d8
jn:
	c1 = hr
	br = base.I32_wrap_i64(int64(uint64(di)>>48)) & 255
	c2 = hs
	goto g
d9:
	nm = 2
	nn = 0
	zi = m.G1
	if zi == nm {
		goto jo
	}
	eF = nm
	np = nn
jp:
	zp = m.G1
	if zp == 2 {
		goto jq
	}
	nq = nn
jr:
	zw = m.G1
	if zw == 0 {
		goto js
	}
	hw = np
jt:
	zy = m.G1
	nr = 0
	if base.B2i32(zy == nr)|base.B2i32(nq == nr) != 0 {
		goto ju
	}
	ns = eF
jv:
	zB = m.G1
	if zB == 0 {
		goto jw
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	zL = m.G1
	if zL == 1 {
		f = ak
		g = eE
		h = al
		i = hu
		j = hv
		k = aj
		l = bs
		n = a1
		o = c
		p = a2
		q = a3
		r = d
		s = w
		u = bA
		t = 47
		goto a
	}
	aD = nu
	goto ea
jo:
	zj = m.G2
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = zl - 8
	zm = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(zm)))
	zn = *(*int32)(unsafe.Add(a, uint32(no)))
	zo = *(*int32)(unsafe.Add(a, uint32(no)+4))
	eF = zn
	np = zo
	goto jp
jx:
	zC = m.G2
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = 0
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG + 4
	zH = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(zH)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = eF
	*(*int32)(unsafe.Add(a, uint32(nt)+4)) = hw
	zI = m.G2
	zJ = m.G2
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = zK + 8
	nu = 0
	goto N
jq:
	zq = m.G2
	zr = m.G2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(zq))) = zs - 4
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	nq = zv
	goto jr
js:
	zx = *(*int32)(unsafe.Add(a, _consts[19]))
	hw = zx
	goto jt
ju:
	m.StepsLeft = b - 1
	zz = Fn2958(m, hw, eF)
	a = m.M
	b = m.StepsLeft
	zA = m.G1
	if zA == 1 {
		goto jx
	}
	ns = zz
	goto jv
jw:
	nu = ns
	goto N
eb:
	if a3 != 0 {
		goto jy
	}
	m.StepsLeft = b - 1
	zN = Fn7835(m, aj)
	a = m.M
	b = m.StepsLeft
	nv = zN
jz:
	c3 = nv
	goto ec
jy:
	nv = a2
	goto jz
ed:
	m.StepsLeft = b - 1
	zP = Fn2972(m, aD, c3)
	a = m.M
	b = m.StepsLeft
	zQ = m.G1
	if zQ == 1 {
		f = ak
		g = eE
		h = al
		i = c3
		j = aD
		k = aj
		l = bs
		n = a1
		o = c
		p = a2
		q = a3
		r = d
		s = w
		u = bA
		t = 48
		goto a
	}
	nw = zP
	goto ee
ef:
	hx = *(*int32)(unsafe.Add(a, uint32(al)))
	eG = 0
	zS = m.G0
	hy = zS - 16
	if 174 < uint32(hx) {
		goto jA
	}
	c4 = hx
jB:
	if c4 == 0 {
		hC = eG
		goto O
	}
	zT = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(zT) <= uint32(c4) {
		hC = eG
		goto O
	}
	hz = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(hy)+12)) = hz
	nx = hz + 20
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(hz+16))))
	if zU&1 == 0 {
		goto jC
	}
	hA = nx
jD:
	ny = int32(uint32(c4) >> 9)
	zW = *(*int32)(unsafe.Add(a, uint32(hA)))
	if uint32(zW) <= uint32(ny) {
		eH = eG
		goto P
	}
	zX = *(*int32)(unsafe.Add(a, uint32(hA+4)))
	hB = *(*int32)(unsafe.Add(a, uint32(zX+ny<<2)))
	if hB == 0 {
		eH = eG
		goto P
	}
	nz = hB + 20
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(hB+16))))
	if zY&1 != 0 {
		goto jE
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = zZ
jF:
	eH = nA + c4&511<<3 + 8
P:
	*(*int32)(unsafe.Add(a, uint32(hy)+8)) = hy + 12
	if eH == 0 {
		goto jG
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(eH+4)))
	hC = z0
O:
	nB = hC
jH:
	eI = base.B2i32(nB == 0)
	goto eg
jA:
	c4 = int32(uint32(hx) >> 4)
	goto jB
jC:
	zV = *(*int32)(unsafe.Add(a, uint32(nx)))
	hA = zV
	goto jD
jE:
	nA = nz
	goto jF
jG:
	nB = 0
	goto jH
eh:
	if eI != 0 {
		hF = eI
		eK = c3
		goto el
	}
	hD = *(*int32)(unsafe.Add(a, uint32(al)))
	nC = 0
	nD = base.B2i32(hD&1 == nC)
	if nD == nC {
		goto jI
	}
	m.StepsLeft = b - 1
	z2 = Fn7835(m, hD)
	a = m.M
	b = m.StepsLeft
	nF = nD
	nG = z2
jJ:
	hE = nF
	eJ = nG
	goto ei
jI:
	nE = hD << 8
	nF = nE
	nG = nE | 14
	goto jJ
ej:
	m.StepsLeft = b - 1
	z4 = Fn2972(m, aD, eJ)
	a = m.M
	b = m.StepsLeft
	z5 = m.G1
	if z5 == 1 {
		f = ak
		g = hE
		h = al
		i = eJ
		j = aD
		k = aj
		l = bs
		n = a1
		o = c
		p = a2
		q = a3
		r = d
		s = w
		u = bA
		t = 49
		goto a
	}
	nH = z4
	goto ek
em:
	m.StepsLeft = b - 1
	z7 = Fn2972(m, c, aD)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		f = ak
		g = hF
		h = al
		i = eK
		j = aD
		k = aj
		l = bs
		n = a1
		o = c
		p = a2
		q = a3
		r = d
		s = w
		u = bA
		t = 50
		goto a
	}
	hG = z7
	goto en
eo:
	ak = ak + 1
	nj = hG
	al = al + 4
	hr = eK
	nk = aD
	hs = bs
	oZ = bA
	goto d6
ep:
	bW = hH
	goto eq
er:
	if bW != 0 {
		ob = bW
		da = bV
		h6 = eL
		am = aE
		X = c5
		Y = a7
		goto eO
	}
	Ac = *(*int32)(unsafe.Add(a, _consts[31]))
	c6 = Ac
	goto es
et:
	nI = Ad
	goto eu
ev:
	Ae = m.G1
	if base.B2i32(Ae == 0)|base.B2i32(e == 51) != 0 {
		goto jK
	}
	hI = c6
jL:
	Ah = m.G1
	if Ah == 0 {
		goto jM
	}
jN:
	bX = hI
	goto ew
jK:
	m.StepsLeft = b - 1
	Af = Fn7829(m, 16786967, 7)
	a = m.M
	b = m.StepsLeft
	Ag = m.G1
	if Ag == 1 {
		f = bW
		g = bV
		h = c6
		i = aE
		j = c5
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = a7
		t = 51
		goto a
	}
	hI = Af
	goto jL
jM:
	*(*int32)(unsafe.Add(a, _consts[31])) = hI
	goto jN
ex:
	bY = c5
	goto ey
ez:
	nJ = 2
	nK = 0
	Ak = m.G1
	if Ak == nJ {
		goto jO
	}
	eM = nJ
	nM = nK
jP:
	Ar = m.G1
	if Ar == 2 {
		goto jQ
	}
	nN = nK
jR:
	Ay = m.G1
	if Ay == 0 {
		goto jS
	}
	hJ = nM
jT:
	AA = m.G1
	nO = 0
	if base.B2i32(AA == nO)|base.B2i32(nN == nO) != 0 {
		goto jU
	}
	nP = eM
jV:
	AD = m.G1
	if AD == 0 {
		goto jW
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	AN = m.G1
	if AN == 1 {
		f = bW
		g = bV
		h = bX
		i = aE
		j = bY
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = a7
		t = 52
		goto a
	}
	a4 = nR
	goto eA
jO:
	Al = m.G2
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(Al))) = An - 8
	Ao = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(Ao)))
	Ap = *(*int32)(unsafe.Add(a, uint32(nL)))
	Aq = *(*int32)(unsafe.Add(a, uint32(nL)+4))
	eM = Ap
	nM = Aq
	goto jP
jX:
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AF))) = 0
	AG = m.G2
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = AI + 4
	AJ = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(AJ)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = eM
	*(*int32)(unsafe.Add(a, uint32(nQ)+4)) = hJ
	AK = m.G2
	AL = m.G2
	AM = *(*int32)(unsafe.Add(a, uint32(AL)))
	*(*int32)(unsafe.Add(a, uint32(AK))) = AM + 8
	nR = 0
	goto Q
jQ:
	As = m.G2
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(As))) = Au - 4
	Av = m.G2
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	nN = Ax
	goto jR
jS:
	Az = *(*int32)(unsafe.Add(a, _consts[19]))
	hJ = Az
	goto jT
jU:
	m.StepsLeft = b - 1
	AB = Fn2958(m, hJ, eM)
	a = m.M
	b = m.StepsLeft
	AC = m.G1
	if AC == 1 {
		goto jX
	}
	nP = AB
	goto jV
jW:
	nR = nP
	goto Q
eB:
	nS = 0
	nT = base.B2i32(bX&1 == nS)
	if nT == nS {
		goto jY
	}
	m.StepsLeft = b - 1
	AP = Fn7835(m, bX)
	a = m.M
	b = m.StepsLeft
	nV = nT
	nW = AP
jZ:
	hK = nV
	c7 = nW
	goto eC
jY:
	nU = bX << 8
	nV = nU
	nW = nU | 14
	goto jZ
eD:
	m.StepsLeft = b - 1
	AR = Fn2972(m, a4, c7)
	a = m.M
	b = m.StepsLeft
	AS = m.G1
	if AS == 1 {
		f = a4
		g = hK
		h = c7
		i = aE
		j = bY
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = a7
		t = 53
		goto a
	}
	nX = AR
	goto eE
eF:
	hL = nX
	goto eG
eH:
	if hL != 0 {
		n7 = c7
		hT = aE
		hU = bY
		iv = a7
		goto R
	}
	eN = *(*int32)(unsafe.Add(a, uint32(y+24)))
	a8 = *(*int64)(unsafe.Add(a, uint32(y+16)))
	hM = base.I32_wrap_i64(a8)
	if hM&1 == 0 {
		goto j0
	}
	eO = base.I32_wrap_i64(int64(uint64(a8) >> 8))
	nY = base.I32_wrap_i64(int64(uint64(a8)>>56)) + int32(uint32(hM)>>24) + base.I32_wrap_i64(int64(uint64(a8)>>32))&255 + int32(uint32(eO)>>2)&1
	if eO&16 == 0 {
		hN = nY
		c8 = eO
		goto S
	}
	hN = nY + base.I32_wrap_i64(int64(uint64(a8)>>48))&255 + 1
	c8 = eO
S:
	bt = *(*int32)(unsafe.Add(a, uint32(eN+hN<<2)))
	eP = 0
	AW = m.G0
	hO = AW - 16
	if 174 < uint32(bt) {
		goto j1
	}
	c9 = bt
j2:
	if c9 == 0 {
		hS = eP
		goto T
	}
	AX = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(AX) <= uint32(c9) {
		hS = eP
		goto T
	}
	hP = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(hO)+12)) = hP
	nZ = hP + 20
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(hP+16))))
	if AY&1 == 0 {
		goto j3
	}
	hQ = nZ
j4:
	n0 = int32(uint32(c9) >> 9)
	A0 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if uint32(A0) <= uint32(n0) {
		eQ = eP
		goto U
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(hQ+4)))
	hR = *(*int32)(unsafe.Add(a, uint32(A1+n0<<2)))
	if hR == 0 {
		eQ = eP
		goto U
	}
	n1 = hR + 20
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(hR+16))))
	if A2&1 != 0 {
		goto j5
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n2 = A3
j6:
	eQ = n2 + c9&511<<3 + 8
U:
	*(*int32)(unsafe.Add(a, uint32(hO)+8)) = hO + 12
	if eQ == 0 {
		goto j7
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(eQ+4)))
	hS = A4
T:
	n3 = hS
j8:
	if n3 == 0 {
		n7 = bt
		hT = c8
		hU = eN
		iv = a8
		goto R
	}
	n4 = 0
	n5 = base.B2i32(bt&1 == n4)
	if n5 == n4 {
		goto j9
	}
	m.StepsLeft = b - 1
	A5 = Fn7835(m, bt)
	a = m.M
	b = m.StepsLeft
	hV = n5
	hW = c8
	hX = eN
	iw = a8
	hY = A5
V:
	hZ = hV
	eR = hY
	h0 = hW
	h1 = hX
	ix = iw
	goto eI
R:
	n8 = base.B2i32(O&512 == 0)
	if O&512 == 0 {
		h2 = n8
		h3 = n7
		h4 = hT
		h5 = hU
		iy = iv
		goto eL
	}
	m.StepsLeft = b - 1
	A6 = Fn7835(m, 134)
	a = m.M
	b = m.StepsLeft
	hV = n8
	hW = hT
	hX = hU
	iw = iv
	hY = A6
	goto V
j0:
	AV = *(*int32)(unsafe.Add(a, uint32(hM+36)))
	hN = AV
	c8 = aE
	goto S
j1:
	c9 = int32(uint32(bt) >> 4)
	goto j2
j3:
	AZ = *(*int32)(unsafe.Add(a, uint32(nZ)))
	hQ = AZ
	goto j4
j5:
	n2 = n1
	goto j6
j7:
	n3 = 0
	goto j8
j9:
	n6 = bt << 8
	hV = n6
	hW = c8
	hX = eN
	iw = a8
	hY = n6 | 14
	goto V
eJ:
	m.StepsLeft = b - 1
	A8 = Fn2972(m, a4, eR)
	a = m.M
	b = m.StepsLeft
	A9 = m.G1
	if A9 == 1 {
		f = a4
		g = hZ
		h = eR
		i = h0
		j = h1
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = ix
		t = 54
		goto a
	}
	n9 = A8
	goto eK
eM:
	m.StepsLeft = b - 1
	Bb = Fn2972(m, c, a4)
	a = m.M
	b = m.StepsLeft
	Bc = m.G1
	if Bc == 1 {
		f = a4
		g = h2
		h = h3
		i = h4
		j = h5
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = iy
		t = 55
		goto a
	}
	oa = Bb
	goto eN
eP:
	bZ = ob
	goto eQ
eR:
	if bZ != 0 {
		on = bZ
		aF = da
		oo = h6
		goto fa
	}
	Bf = *(*int32)(unsafe.Add(a, _consts[32]))
	db = Bf
	goto eS
eT:
	oc = Bg
	goto eU
eV:
	Bh = m.G1
	if base.B2i32(Bh == 0)|base.B2i32(e == 56) != 0 {
		goto ka
	}
	h7 = db
kb:
	Bk = m.G1
	if Bk == 0 {
		goto kc
	}
kd:
	an = h7
	goto eW
ka:
	m.StepsLeft = b - 1
	Bi = Fn7829(m, 16851936, 7)
	a = m.M
	b = m.StepsLeft
	Bj = m.G1
	if Bj == 1 {
		f = bZ
		g = da
		h = db
		i = am
		j = X
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = Y
		t = 56
		goto a
	}
	h7 = Bi
	goto kb
kc:
	*(*int32)(unsafe.Add(a, _consts[32])) = h7
	goto kd
eX:
	od = 2
	oe = 0
	Bm = m.G1
	if Bm == od {
		goto ke
	}
	eS = od
	og = oe
kf:
	Bt = m.G1
	if Bt == 2 {
		goto kg
	}
	oh = oe
kh:
	BA = m.G1
	if BA == 0 {
		goto ki
	}
	h8 = og
kj:
	BC = m.G1
	oi = 0
	if base.B2i32(BC == oi)|base.B2i32(oh == oi) != 0 {
		goto kk
	}
	oj = eS
kl:
	BF = m.G1
	if BF == 0 {
		goto km
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	BP = m.G1
	if BP == 1 {
		f = bZ
		g = da
		h = an
		i = am
		j = X
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = Y
		t = 57
		goto a
	}
	a5 = ol
	goto eY
ke:
	Bn = m.G2
	Bo = m.G2
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	*(*int32)(unsafe.Add(a, uint32(Bn))) = Bp - 8
	Bq = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(Bq)))
	Br = *(*int32)(unsafe.Add(a, uint32(of)))
	Bs = *(*int32)(unsafe.Add(a, uint32(of)+4))
	eS = Br
	og = Bs
	goto kf
kn:
	BG = m.G2
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BH))) = 0
	BI = m.G2
	BJ = m.G2
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = BK + 4
	BL = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = eS
	*(*int32)(unsafe.Add(a, uint32(ok)+4)) = h8
	BM = m.G2
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BO + 8
	ol = 0
	goto W
kg:
	Bu = m.G2
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	*(*int32)(unsafe.Add(a, uint32(Bu))) = Bw - 4
	Bx = m.G2
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	oh = Bz
	goto kh
ki:
	BB = *(*int32)(unsafe.Add(a, _consts[19]))
	h8 = BB
	goto kj
kk:
	m.StepsLeft = b - 1
	BD = Fn2958(m, h8, eS)
	a = m.M
	b = m.StepsLeft
	BE = m.G1
	if BE == 1 {
		goto kn
	}
	oj = BD
	goto kl
km:
	ol = oj
	goto W
eZ:
	eT = da
	goto e0
e1:
	if eT != 0 {
		om = eT
		goto e5
	}
	eU = an<<8 | 14
	goto e2
e3:
	m.StepsLeft = b - 1
	BT = Fn2972(m, a5, eU)
	a = m.M
	b = m.StepsLeft
	BU = m.G1
	if BU == 1 {
		f = a5
		g = eU
		h = an
		i = am
		j = X
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = Y
		t = 58
		goto a
	}
	h9 = BT
	goto e4
e6:
	m.StepsLeft = b - 1
	BX = Fn7835(m, an)
	a = m.M
	b = m.StepsLeft
	dc = BX
	goto e7
e8:
	m.StepsLeft = b - 1
	BZ = Fn2972(m, a5, dc)
	a = m.M
	b = m.StepsLeft
	B0 = m.G1
	if B0 == 1 {
		f = a5
		g = dc
		h = an
		i = am
		j = X
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = Y
		t = 59
		goto a
	}
	goto e9
fb:
	B3 = base.B2i32(O&64 == 0)
	if O&64 == 0 {
		goto p
	}
	B4 = *(*int32)(unsafe.Add(a, _consts[33]))
	eV = B3
	dd = B4
	goto fc
fd:
	op = B5
	goto fe
ff:
	B6 = m.G1
	if base.B2i32(B6 == 0)|base.B2i32(e == 60) != 0 {
		goto ko
	}
	ia = dd
kp:
	B9 = m.G1
	if B9 == 0 {
		goto kq
	}
kr:
	b0 = ia
	goto fg
ko:
	m.StepsLeft = b - 1
	B7 = Fn7829(m, 16853747, 5)
	a = m.M
	b = m.StepsLeft
	B8 = m.G1
	if B8 == 1 {
		f = eV
		g = aF
		h = dd
		i = am
		j = X
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = Y
		t = 60
		goto a
	}
	ia = B7
	goto kp
kq:
	*(*int32)(unsafe.Add(a, _consts[33])) = ia
	goto kr
fh:
	oq = 2
	or = 0
	Cb = m.G1
	if Cb == oq {
		goto ks
	}
	eW = oq
	ot = or
kt:
	Ci = m.G1
	if Ci == 2 {
		goto ku
	}
	ou = or
kv:
	Cp = m.G1
	if Cp == 0 {
		goto kw
	}
	ib = ot
kx:
	Cr = m.G1
	ov = 0
	if base.B2i32(Cr == ov)|base.B2i32(ou == ov) != 0 {
		goto ky
	}
	ow = eW
kz:
	Cu = m.G1
	if Cu == 0 {
		goto kA
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	CE = m.G1
	if CE == 1 {
		f = eV
		g = aF
		h = b0
		i = am
		j = X
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = Y
		t = 61
		goto a
	}
	aG = oy
	goto fi
ks:
	Cc = m.G2
	Cd = m.G2
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = Ce - 8
	Cf = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(Cf)))
	Cg = *(*int32)(unsafe.Add(a, uint32(os)))
	Ch = *(*int32)(unsafe.Add(a, uint32(os)+4))
	eW = Cg
	ot = Ch
	goto kt
kB:
	Cv = m.G2
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)))
	*(*int32)(unsafe.Add(a, uint32(Cw))) = 0
	Cx = m.G2
	Cy = m.G2
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	*(*int32)(unsafe.Add(a, uint32(Cx))) = Cz + 4
	CA = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(CA)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = eW
	*(*int32)(unsafe.Add(a, uint32(ox)+4)) = ib
	CB = m.G2
	CC = m.G2
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	*(*int32)(unsafe.Add(a, uint32(CB))) = CD + 8
	oy = 0
	goto X
ku:
	Cj = m.G2
	Ck = m.G2
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = Cl - 4
	Cm = m.G2
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	ou = Co
	goto kv
kw:
	Cq = *(*int32)(unsafe.Add(a, _consts[19]))
	ib = Cq
	goto kx
ky:
	m.StepsLeft = b - 1
	Cs = Fn2958(m, ib, eW)
	a = m.M
	b = m.StepsLeft
	Ct = m.G1
	if Ct == 1 {
		goto kB
	}
	ow = Cs
	goto kz
kA:
	oy = ow
	goto X
fj:
	if b0&1 != 0 {
		goto kC
	}
	m.StepsLeft = b - 1
	CG = Fn7835(m, b0)
	a = m.M
	b = m.StepsLeft
	oz = CG
kD:
	eX = oz
	goto fk
kC:
	oz = b0<<8 | 14
	goto kD
fl:
	m.StepsLeft = b - 1
	CI = Fn2972(m, aG, eX)
	a = m.M
	b = m.StepsLeft
	CJ = m.G1
	if CJ == 1 {
		f = aG
		g = aF
		h = eX
		i = am
		j = X
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = Y
		t = 62
		goto a
	}
	goto fm
fn:
	b1 = *(*int32)(unsafe.Add(a, uint32(y+24)))
	bB = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if base.I32_wrap_i64(bB&1) != 0 {
		goto kE
	}
	ic = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bB)+20)))
	CM = *(*int32)(unsafe.Add(a, uint32(b1+ic<<2)))
	if CM == 153 {
		bu = aG
		b2 = aF
		b3 = b1
		b4 = ic
		b7 = bB
		goto b
	}
	id = ic
kF:
	ie = *(*int32)(unsafe.Add(a, uint32(b1+id<<2)))
	eZ = 0
	CN = m.G0
	ig = CN - 16
	if 174 < uint32(ie) {
		goto kG
	}
	de = ie
kH:
	if de == 0 {
		ik = eZ
		goto Y
	}
	CO = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(CO) <= uint32(de) {
		ik = eZ
		goto Y
	}
	ih = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(ig)+12)) = ih
	oA = ih + 20
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(ih+16))))
	if CP&1 == 0 {
		goto kI
	}
	ii = oA
kJ:
	oB = int32(uint32(de) >> 9)
	CR = *(*int32)(unsafe.Add(a, uint32(ii)))
	if uint32(CR) <= uint32(oB) {
		e0 = eZ
		goto Z
	}
	CS = *(*int32)(unsafe.Add(a, uint32(ii+4)))
	ij = *(*int32)(unsafe.Add(a, uint32(CS+oB<<2)))
	if ij == 0 {
		e0 = eZ
		goto Z
	}
	oC = ij + 20
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(ij+16))))
	if CT&1 != 0 {
		goto kK
	}
	CU = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = CU
kL:
	e0 = oD + de&511<<3 + 8
Z:
	*(*int32)(unsafe.Add(a, uint32(ig)+8)) = ig + 12
	if e0 == 0 {
		goto kM
	}
	CV = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	ik = CV
Y:
	oE = ik
kN:
	if oE == 0 {
		bu = aG
		b2 = aF
		b3 = b1
		b4 = id
		b7 = bB
		goto b
	}
	oF = *(*int32)(unsafe.Add(a, uint32(y+24)))
	e4 = *(*int64)(unsafe.Add(a, uint32(y+16)))
	oG = base.I32_wrap_i64(e4)
	if oG&1 == 0 {
		goto kO
	}
	if e4&16384 == 0 {
		il = 0
		goto aa
	}
	il = base.I32_wrap_i64(int64(uint64(e4)>>40))&255 - 1
aa:
	im = *(*int32)(unsafe.Add(a, uint32(oF+il<<2)))
	if im&1 != 0 {
		goto kP
	}
	m.StepsLeft = b - 1
	CX = Fn7835(m, im)
	a = m.M
	b = m.StepsLeft
	oH = CX
kQ:
	e1 = oH
	in = oF
	iz = e4
	goto fo
kE:
	if bB&16384 == 0 {
		goto kR
	}
	eY = base.I32_wrap_i64(int64(uint64(bB)>>40))&255 - 1
kS:
	CL = *(*int32)(unsafe.Add(a, uint32(b1+eY<<2)))
	if CL != 153 {
		id = eY
		goto kF
	}
	bu = aG
	b2 = aF
	b3 = b1
	b4 = eY
	b7 = bB
	goto b
kR:
	eY = 0
	goto kS
kG:
	de = int32(uint32(ie) >> 4)
	goto kH
kI:
	CQ = *(*int32)(unsafe.Add(a, uint32(oA)))
	ii = CQ
	goto kJ
kK:
	oD = oC
	goto kL
kM:
	oE = 0
	goto kN
kO:
	CW = *(*int32)(unsafe.Add(a, uint32(oG+20)))
	il = CW
	goto aa
kP:
	oH = im<<8 | 14
	goto kQ
fp:
	m.StepsLeft = b - 1
	CZ = Fn2972(m, aG, e1)
	a = m.M
	b = m.StepsLeft
	C0 = m.G1
	if C0 == 1 {
		f = aG
		g = aF
		h = e1
		i = am
		j = in
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = iz
		t = 63
		goto a
	}
	oI = CZ
	goto fq
fr:
	m.StepsLeft = b - 1
	C2 = Fn2972(m, c, bu)
	a = m.M
	b = m.StepsLeft
	C3 = m.G1
	if C3 == 1 {
		f = bu
		g = b2
		h = b3
		i = am
		j = b4
		k = C
		l = D
		n = E
		o = c
		p = F
		q = G
		r = d
		s = w
		u = b7
		t = 64
		goto a
	}
	goto p
fs:
	m.G0 = P + 48
	m.StepsLeft = b
	return c
}
func Fn6233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, aQ, aR, aS, aT, aU, q, aV, aW, aX, aY, aZ, a0, g, b, h int32
	var i, V, o, a1, a2, a3, a4, a5, a6, a7, w, a8, a9, r, ba, bb int32
	var W, x, X, Y, bc, Z, bd, be, P, bf, aa, bg, bh, B, bi, bj int32
	var ab, bk, e, bl, ac, ad, ae, bm, af, bn, ag, ah, ai, aj, ak, Q int32
	var bo, s, j, al, bp, am, bq, br, an, bs, t, C, D, bt, bu, bv int32
	var d, bw, ao, ap, aq, ar, as, at, R, au, av, bx, by, aw, ax, ay int32
	var bz, az, bA, aA, aB, aC, bB, E, k, F, aD, G, bC, aE, bD, l int32
	var bE, aF, bF, aG, S, aH, bG, bH, T, bI, aI, bJ, aJ, U, aK, p int32
	var u, n, y, z, bK, bL, H, bM, bN, bO, f, bP, aL, aM, bQ, bR int32
	var I, J, K, L, N, O, bS, bT, bU, bV, bW, bX, v, bY, bZ, b0 int32
	var aN, b1, b2, aO, b3, b4, b5, b6, b7, b8, aP, b9, ca int64
	A = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	g = l0
	b = l1
	h = l2
	i = l3
	V = A
	o = A
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	w = A
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	r = V
k:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto l
	}
	switch r {
	case 0:
		E = g
		k = h
		F = i
		aD = r
		G = o
		goto c
	case 1:
		s = g
		j = h
		al = r
		goto d
	default:
		p = g
		u = h
		n = i
		y = r
		z = o
	case 3:
		goto m
	}
a:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	H = y
o:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(w == 3) != 0 {
		goto p
	}
	f = H
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = aV
	b = a0
	h = aW
	i = aX
	V = aY
	o = aZ
	goto g
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = O
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = N
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	m.StepsLeft = c
	return 0
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	w = a7
	goto i
j:
	if h != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(b)))
		r = int32(uint32(a9)>>8)&127 - 76
		goto k
	}
	m.StepsLeft = c
	return b
c:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	p = E
	u = k
	n = F
	y = aD
	z = G
	goto a
d:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	t = i
	C = al
	D = o
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(w == 2) != 0 {
		goto v
	}
	d = C
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	E = s
	k = j
	F = t
	aD = d
	G = D
	goto c
e:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	s = aj
	j = ak
	al = Q
	goto d
l:
	x = r
	X = A
z:
	if X != 0 {
		goto A
	}
	Y = 1
B:
	if Y != 0 {
		goto C
	}
	aa = x
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	B = aa
F:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(w == 1) != 0 {
		goto G
	}
	e = B
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	ah = g
	ai = h
J:
	aj = ah
	ak = ai
	Q = e
	goto e
m:
	W = *(*int32)(unsafe.Add(a, uint32(b+24)))
	x = W
	X = base.B2i32(W == 0)
	goto z
A:
	Y = ba
	goto B
C:
	bc = m.G1
	Z = 0
	if base.B2i32(bc == Z)|base.B2i32(w == Z) != 0 {
		goto K
	}
	P = x
L:
	bf = m.G1
	if bf == 0 {
		aj = g
		ak = h
		Q = P
		goto e
	}
	aa = P
	goto D
K:
	m.StepsLeft = c - 1
	bd = Fn6233(m, g, x, h, i)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		I = g
		J = h
		K = i
		L = x
		N = o
		O = 0
		goto b
	}
	P = bd
	goto L
E:
	bh = *(*int32)(unsafe.Add(a, uint32(g+204)))
	B = bh
	goto F
G:
	m.StepsLeft = c - 1
	bj = Fn5759(m, B, 43, 36)
	a = m.M
	c = m.StepsLeft
	ab = 1
	bk = m.G1
	if bk == ab {
		I = g
		J = h
		K = i
		L = B
		N = o
		O = ab
		goto b
	}
	e = bj
	goto H
I:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = aN
	*(*int64)(unsafe.Add(a, uint32(e+12))) = aN
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b2
	ac = g + 208
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + ae
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = h
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ad
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	af = bm << 15
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af | bn&32767
	ag = e + 28
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	ah = ag
	ai = af
	goto J
y:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Q
	m.StepsLeft = c
	return b
t:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = base.B2i32(am&32512 != 11008)
	if am&32512 != 11008 {
		p = s
		u = j
		n = i
		y = bq
		z = o
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(s+204)))
	an = b + 28
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	t = bs
	C = br
	D = an
	goto u
v:
	m.StepsLeft = c - 1
	bu = Fn5759(m, C, 43, 36)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		I = s
		J = j
		K = t
		L = C
		N = D
		O = 2
		goto b
	}
	d = bu
	goto w
x:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aO
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aO
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	ao = 12
	ap = d + ao
	b3 = *(*int64)(unsafe.Add(a, uint32(t+ao)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = b3
	aq = 4
	ar = t + aq
	b4 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(d+aq))) = b4
	as = s + 208
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at + R
	au = 32
	av = d + au
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = t
	*(*int32)(unsafe.Add(a, uint32(d+20))) = at
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx&32767 | by<<15
	aw = 28
	ax = d + aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = R
	ay = j + aw
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(av))) = j
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz + R
	az = *(*int32)(unsafe.Add(a, uint32(j+au)))
	if az != 0 {
		goto M
	}
	aA = j
N:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA
	aB = 12
	aC = j + aB
	b5 = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = b5
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	b6 = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(b+aB))) = b6
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB&-32513 | 19456
	m.StepsLeft = c
	return b
M:
	bA = *(*int32)(unsafe.Add(a, uint32(az+28)))
	aA = bA
	goto N
s:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = base.B2i32(aE&32512 != 11008)
	if aE&32512 != 11008 {
		p = E
		u = k
		n = F
		y = bD
		z = G
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if bE&32512 != 11008 {
		p = E
		u = k
		n = F
		y = l
		z = G
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if aF != 0 {
		goto O
	}
	aG = l
P:
	S = 28
	aH = l + S
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	bH = *(*int32)(unsafe.Add(a, uint32(k+S)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG + bH
	T = 32
	*(*int32)(unsafe.Add(a, uint32(aG+T))) = k
	bI = *(*int32)(unsafe.Add(a, uint32(l+T)))
	aI = *(*int32)(unsafe.Add(a, uint32(k+T)))
	if aI != 0 {
		goto Q
	}
	aJ = k
R:
	*(*int32)(unsafe.Add(a, uint32(bI+S))) = aJ
	U = 12
	aK = k + U
	b7 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l+U))) = b7
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	b8 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(b+U))) = b8
	m.StepsLeft = c
	return b
O:
	bF = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = bF
	goto P
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	aJ = bJ
	goto R
n:
	bL = *(*int32)(unsafe.Add(a, uint32(p+204)))
	H = bL
	goto o
p:
	m.StepsLeft = c - 1
	bN = Fn5759(m, H, 76, 32)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		I = p
		J = u
		K = n
		L = H
		N = z
		O = 3
		goto b
	}
	f = bN
	goto q
r:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = aP
	*(*int64)(unsafe.Add(a, uint32(f+12))) = aP
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 19456
	b9 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = ca
	*(*int32)(unsafe.Add(a, uint32(f+28))) = u
	*(*int32)(unsafe.Add(a, uint32(f+24))) = b
	aL = p + 208
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aM
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ&32767 | bR<<15
	m.StepsLeft = c
	return f
}
func Fn6260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, lI, lJ, lK, lL, lM, ah, lN, lO, lP, lQ, lR, lS, lT, lU, lV int32
	var lW, T, ai, be, an, eb, gn, gp, ec, bf, bK, lX, lY, lZ, l4, l5 int32
	var l6, l7, aS, l8, gq, gr, ed, r, l9, gs, gt, ma, mb, K, mc, md int32
	var cD, cE, me, mf, gu, mg, mh, mi, gv, b, mj, gw, gx, gy, W, bL int32
	var cF, mk, gz, ml, aT, bM, mm, gA, bg, gB, mn, bN, cG, aj, bO, mo int32
	var mp, mq, mr, ms, mt, gC, mu, mv, cH, cI, mw, mx, my, mz, mA, mB int32
	var mC, mD, gD, mE, mF, gE, mG, mH, mI, mJ, mK, mL, mM, gF, mN, mO int32
	var mP, gG, mQ, ee, mR, ak, ef, eg, gH, gI, mS, gJ, bP, mT, bh, gK int32
	var eh, cJ, mU, cK, mV, mW, mX, gL, ei, gM, gN, gO, gP, bQ, ao, aU int32
	var aV, mY, ej, mZ, ek, m0, m1, bR, cL, m2, gQ, m3, m4, m5, m6, m7 int32
	var m8, L, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm int32
	var nn, no, cM, gR, gS, cN, el, cO, cP, cQ, cR, cS, gT, f, cT, gU int32
	var cU, cV, np, nq, nr, ns, nt, nu, nv, p, nw, nx, cW, ny, nz, nA int32
	var nB, gV, aW, bS, cX, aX, bi, nC, gW, gX, nD, nE, d, nF, cY, nG int32
	var nH, cZ, nI, gY, gZ, em, g, nJ, g0, s, t, bT, U, en, X, aY int32
	var eo, aZ, aD, a0, nK, nL, nM, bU, nN, c0, nO, c1, nP, g1, g2, bV int32
	var aE, aF, nQ, g3, nR, aG, nS, nT, nU, nV, nW, ap, nX, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, aa, bW, ep, c2, eq, g4, g5, g6, er, n6, n7 int32
	var n8, n9, oa, ob, oc, es, od, oe, g7, of, og, oh, g8, g9, oi, oj int32
	var c3, c4, et, eu, ok, ha, ol, om, hb, on, hc, oo, op, hd, oq, or int32
	var os, c5, ev, ew, ex, ot, ou, he, ov, hf, ow, hg, hh, hi, hj, hk int32
	var ox, oy, oz, oA, oB, oC, aq, oD, oE, oF, oG, oH, oI, oJ, hl, c6 int32
	var bj, a1, oK, oL, oM, oN, oO, oP, ey, oQ, oR, oS, c7, ez, eA, oT int32
	var oU, oV, oW, oX, oY, oZ, o0, hm, hn, o1, o2, ho, o3, o4, o5, o6 int32
	var o7, o8, o9, eB, pa, pb, pc, hp, pd, bk, pe, hq, hr, hs, ht, eC int32
	var hu, hv, hw, hx, pf, hy, hz, eD, eE, c8, eF, a2, eG, pg, eH, hA int32
	var bX, hB, eI, ph, hC, pi, hD, hE, hF, hG, hH, hI, hJ, al, a3, hK int32
	var bY, hL, bZ, pj, hM, eJ, hN, pk, eK, hO, hP, hQ, c9, b0, b1, b2 int32
	var pl, hR, pm, aH, pn, po, pp, pq, pr, ar, ps, pt, pu, pv, pw, px int32
	var py, pz, pA, ab, b3, eL, da, eM, hS, hT, hU, eN, pB, pC, pD, pE int32
	var pF, pG, pH, eO, pI, pJ, hV, pK, pL, pM, hW, hX, pN, pO, db, dc int32
	var eP, eQ, pP, hY, pQ, pR, hZ, pS, h0, pT, pU, h1, pV, pW, pX, dd int32
	var eR, eS, eT, pY, pZ, h2, p0, h3, p1, h4, h5, h6, h7, h8, p2, p3 int32
	var p4, p5, p6, p7, as, p8, p9, qa, qb, qc, qd, qe, de, a4, qf, qg int32
	var qh, qi, qj, qk, eU, ql, qm, qn, df, eV, eW, qo, qp, qq, qr, qs int32
	var qt, qu, qv, h9, ia, qw, qx, ib, qy, qz, qA, qB, qC, qD, qE, eX int32
	var qF, qG, qH, ic, qI, bl, qJ, dg, id, eY, ie, ig, eZ, ih, ii, qK int32
	var ij, qL, ik, il, im, in, io, dh, ip, di, dj, dk, dl, qM, iq, dm int32
	var e0, e1, e2, e3, qN, ir, i, e4, e, e5, is, u, n, o, qO, qP int32
	var q, dn, P, qQ, qR, qS, j, qT, qU, qV, do, qW, it, iu, b4, aI int32
	var at, qX, iv, qY, aJ, qZ, q0, q1, q2, q3, au, q4, q5, q6, q7, q8 int32
	var q9, ra, rb, rc, ac, b5, e6, dp, e7, iw, ix, iy, e8, rd, re, rf int32
	var rg, rh, ri, rj, e9, rk, rl, iz, rm, rn, ro, iA, iB, rp, rq, dq int32
	var dr, fa, fb, rr, iC, rs, rt, iD, ru, iE, rv, rw, iF, rx, ry, rz int32
	var ds, fc, fd, fe, rA, rB, iG, rC, iH, rD, iI, iJ, iK, iL, iM, rE int32
	var rF, rG, rH, rI, rJ, av, rK, rL, rM, rN, rO, rP, rQ, iN, dt, bm int32
	var a5, rR, rS, rT, rU, rV, rW, ff, rX, rY, rZ, du, fg, fh, r0, r1 int32
	var r2, r3, r4, r5, r6, r7, iO, iP, r8, r9, iQ, sa, sb, sc, sd, se int32
	var sf, sg, fi, sh, si, sj, iR, sk, bn, sl, iS, iT, iU, iV, b6, sm int32
	var iW, iX, iY, iZ, sn, i0, i1, i2, dv, V, dw, fj, b7, b8, bo, a6 int32
	var so, sp, b9, ca, sq, sr, i3, dx, bp, cb, a7, aK, ss, st, su, sv int32
	var sw, sx, fk, sy, sz, sA, dy, fl, fm, sB, sC, sD, sE, sF, sG, sH int32
	var sI, i4, i5, sJ, sK, i6, sL, sM, sN, sO, sP, sQ, sR, fn, sS, sT int32
	var sU, i7, sV, a8, sW, i8, i9, ja, jb, dz, jc, sX, fo, jd, je, jf int32
	var jg, sY, jh, ji, jj, jk, jl, jm, jn, jo, sZ, jp, Z, Q, h, l int32
	var Y, N, R, S, s0, dA, s1, jq, jr, cc, aL, aw, s2, js, s3, aM int32
	var s4, s5, s6, s7, s8, ax, s9, ta, tb, tc, td, te, tf, tg, th, ad int32
	var cd, fp, dB, fq, jt, ju, jv, fr, ti, tj, tk, tl, tm, tn, to, fs int32
	var tp, tq, jw, tr, ts, tt, jx, jy, tu, tv, dC, dD, ft, fu, tw, jz int32
	var tx, ty, jA, tz, jB, tA, tB, jC, tC, tD, tE, dE, fv, fw, fx, tF int32
	var tG, jD, tH, jE, tI, jF, jG, jH, jI, jJ, tJ, tK, tL, tM, tN, tO int32
	var ay, tP, tQ, tR, tS, tT, tU, jK, tV, bq, dF, a9, tW, tX, tY, tZ int32
	var t0, t1, fy, t2, t3, t4, dG, fz, fA, t5, t6, t7, t8, t9, ua, ub int32
	var uc, jL, jM, ud, ue, jN, uf, ug, uh, ui, uj, uk, ul, fB, um, un int32
	var uo, jO, up, br, uq, jP, jQ, jR, jS, ce, ur, jT, jU, jV, jW, us int32
	var jX, jY, jZ, dH, fC, fD, cf, cg, ch, ci, ut, uu, dI, uv, dJ, uw int32
	var j0, dK, ux, fE, bs, j1, j2, j3, j4, fF, j5, j6, j7, fG, j8, j9 int32
	var uy, cj, aN, fH, uz, dL, ka, kb, kc, kd, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, uA, aO, uB, uC, uD, uE, uF, az, uG, uH, uI, uJ, uK, uL int32
	var uM, uN, uO, ae, ck, fI, dU, fJ, ke, kf, kg, fK, uP, uQ, uR, uS int32
	var uT, uU, uV, fL, uW, uX, kh, uY, uZ, u0, ki, kj, u1, u2, dV, dW int32
	var fM, fN, u3, kk, u4, u5, kl, u6, km, u7, u8, kn, u9, va, vb, dX int32
	var fO, fP, fQ, vc, vd, ko, ve, kp, vf, kq, kr, ks, kt, ku, vg, vh int32
	var vi, vj, vk, vl, aA, vm, vn, vo, vp, vq, kv, ba, bb, bt, kw, kx int32
	var fR, fS, vr, vs, ky, dY, cl, bc, vt, vu, vv, vw, vx, vy, fT, vz int32
	var vA, vB, dZ, fU, fV, vC, vD, vE, vF, vG, vH, vI, vJ, kz, kA, vK int32
	var vL, kB, vM, vN, vO, vP, vQ, vR, vS, fW, vT, vU, vV, kC, vW, bu int32
	var vX, kD, kE, kF, kG, fX, kH, fY, kI, kJ, kK, vY, kL, kM, kN, cm int32
	var cn, co, cp, cq, cr, cs, ct, vZ, kO, kP, kQ, kR, kS, kT, kU, kV int32
	var kW, v0, kX, cu, aP, d0, af, bv, fZ, cv, cw, cx, v1, kY, kZ, v2 int32
	var k0, k1, d1, bw, bx, v3, k2, v4, aQ, v5, v6, v7, v8, v9, aB, wa int32
	var wb, wc, wd, we, wf, wg, wh, wi, ag, cy, f0, d2, f1, k3, k4, k5 int32
	var f2, wj, wk, wl, wm, wn, wo, wp, f3, wq, wr, k6, ws, wt, wu, k7 int32
	var k8, wv, ww, d3, d4, f4, f5, wx, k9, wy, wz, la, wA, lb, wB, wC int32
	var lc, wD, wE, wF, d5, f6, f7, f8, wG, wH, ld, wI, le, wJ, lf, lg int32
	var lh, li, lj, wK, wL, wM, wN, wO, wP, aC, wQ, wR, wS, wT, wU, wV int32
	var lk, wW, by, cz, f9, wX, wY, wZ, w0, w1, w2, ga, w3, w4, w5, d6 int32
	var gb, gc, w6, w7, w8, w9, xa, xb, xc, xd, ll, lm, xe, xf, ln, xg int32
	var xh, xi, xj, xk, xl, xm, gd, xn, xo, xp, lo, xq, cA, xr, lp, lq int32
	var ge, lr, xs, xt, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, xu, xv, xw, xx, xy, xz, O, xA, xB, xC, ls, xD, aR int32
	var xE, lt, d7, bd, xF, xG, xH, xI, gf, xJ, lu, gg, gh, lv, xK, cB int32
	var xL, xM, d8, xN, xO, gi, xP, lw, gj, gk, lx, xQ, cC, xR, xS, d9 int32
	var xT, ly, lz, lA, xU, lB, lC, lD, gl, lE, ea, lF, lG, lH, xV, gm int32
	var xW, xX, xY, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, xZ, x0 int32
	var x1, x2, x3, x4, am, x5, x6, x7 int32
	var x8, x9, ya, yb, yc int64
	k = 0
	lI = m.G1
	if lI == 2 {
		goto M
	}
	T = l0
	ai = l1
	be = l2
	an = l3
	eb = k
	gn = k
	gp = k
	ec = k
	bf = k
	bK = k
N:
	lX = m.G1
	if lX == 2 {
		goto O
	}
	aS = k
P:
	l8 = m.G1
	if l8 == 0 {
		goto Q
	}
	ed = gn
	r = gp
R:
	l9 = m.G1
	gs = 0
	if base.B2i32(l9 == gs)|base.B2i32(aS == gs) != 0 {
		goto S
	}
	K = ec
T:
	mc = m.G1
	if mc == 0 {
		goto U
	}
	cD = eb
	cE = ed
V:
	me = m.G1
	if me == 0 {
		goto W
	}
X:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(aS == 1) != 0 {
		goto Y
	}
Z:
	mh = m.G1
	if mh == 0 {
		goto aa
	}
ab:
	mi = m.G1
	if mi != 0 {
		goto ac
	}
	gv = 16983337
ad:
	b = gv
a:
	mj = m.G1
	if mj == 0 {
		goto ae
	}
	W = be
	bL = b
	cF = cE
af:
	mk = m.G1
	if mk == 0 {
		goto ag
	}
	aT = cF
	bM = bK
ah:
	mm = m.G1
	if mm == 0 {
		goto ai
	}
	bN = bL
	cG = aT
	aj = bf
	bO = bM
aj:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(aS == 2) != 0 {
		goto ak
	}
	ee = cG
al:
	mR = m.G1
	if mR == 0 {
		goto am
	}
	gM = bN
	gN = ee
	gO = aj
	gP = bO
an:
	bQ = gM
	ao = gN
	aU = gO
	aV = gP
e:
	mY = m.G1
	if mY == 0 {
		goto ao
	}
	bR = W
	cL = bQ
ap:
	m2 = m.G1
	if bR != 0 {
		goto aq
	}
	gQ = 1
ar:
	if gQ != 0 {
		goto as
	}
	ly = ai
	lz = bR
	lA = cL
at:
	xU = m.G1
	if xU == 0 {
		goto au
	}
	lB = ly
	lC = lz
	lD = an
	gl = lA
	lE = ao
	ea = r
	lF = K
	lG = aU
	lH = aV
av:
	xV = m.G1
	if xV == 0 {
		goto aw
	}
	gm = T
ax:
	xW = m.G1
	if base.B2i32(xW == 0)|base.B2i32(aS == 5) != 0 {
		goto ay
	}
az:
	xY = m.G1
	if xY == 0 {
		goto aA
	}
	m.StepsLeft = c
	return
M:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 40
	lM = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(ah)))
	lO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	lQ = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	lS = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	lT = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	lU = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	lV = *(*int32)(unsafe.Add(a, uint32(ah)+36))
	lW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	T = lN
	ai = lW
	be = lO
	an = lP
	eb = lQ
	gn = lR
	gp = lS
	ec = lT
	bf = lU
	bK = lV
	goto N
d:
	xZ = m.G2
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = bJ
	x1 = m.G2
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x1))) = x3 + 4
	x4 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bz
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = bD
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = bF
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(am)+32)) = bH
	*(*int32)(unsafe.Add(a, uint32(am)+36)) = bI
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 + 40
	m.StepsLeft = c
	return
O:
	lY = m.G2
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l4 - 4
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	aS = l7
	goto P
Q:
	gq = m.G0
	gr = gq + -64
	m.G0 = gr
	ed = gq
	r = gr
	goto R
S:
	gt = 1
	m.StepsLeft = c - 1
	ma = Fn4369(m, gt, 28)
	a = m.M
	c = m.StepsLeft
	mb = m.G1
	if mb == gt {
		bz = T
		bA = ai
		bB = be
		bC = an
		bD = eb
		bE = ed
		bF = r
		bG = ec
		bH = bf
		bI = bK
		bJ = 0
		goto d
	}
	K = ma
	goto T
U:
	md = *(*int32)(unsafe.Add(a, uint32(T+272)))
	*(*int32)(unsafe.Add(a, uint32(K))) = md
	cD = 16833223
	cE = be - 10
	goto V
W:
	switch cE {
	case 0:
		goto aB
	default:
	case 22:
		b = cD
		goto a
	case 23:
		goto ab
	case 27:
		goto aC
	case 28:
		goto aD
	case 30:
		goto aE
	case 31:
		goto aF
	case 32:
		goto aG
	case 33:
		goto aH
	case 34:
		goto aI
	case 35:
		goto aJ
	case 36:
		goto aK
	case 37:
		goto aL
	case 48:
		goto aM
	case 49:
		goto aN
	case 50:
		goto aO
	case 51:
		goto aP
	case 52:
		goto aQ
	case 53:
		goto aR
	case 81:
		goto aS
	case 82:
		goto aT
	case 83:
		goto aU
	case 84:
		goto aV
	case 86:
		goto aW
	case 113:
		goto aX
	case 114:
		goto aY
	case 115:
		goto aZ
	case 116:
		goto a0
	case 118:
		goto a1
	case 119:
		goto a2
	case 120:
		goto a3
	case 121:
		goto a4
	case 122:
		goto a5
	case 123:
		goto a6
	case 124:
		goto a7
	case 125:
		goto a8
	case 126:
		goto a9
	case 127:
		goto ba
	case 128:
		goto bb
	case 129:
		goto bc
	case 130:
		goto bd
	case 131:
		goto be
	case 132:
		goto bf
	case 133:
		goto bg
	case 134:
		goto bh
	case 135:
		goto bi
	case 136:
		goto bj
	case 137:
		goto bk
	case 138:
		goto bl
	case 139:
		goto bm
	case 140:
		goto bn
	case 248:
		goto bo
	case 249:
		goto bp
	case 250:
		goto bq
	case 251:
		goto br
	case 252:
		goto bs
	case 253:
		goto bt
	case 254:
		goto bu
	case 255:
		goto bv
	case 256:
		goto bw
	case 257:
		goto bx
	case 258:
		goto by
	case 259:
		goto bz
	case 260:
		goto bA
	case 261:
		goto bB
	case 262:
		goto bC
	case 263:
		goto bD
	case 264:
		goto bE
	case 265:
		goto bF
	case 266:
		goto bG
	case 267:
		goto bH
	case 268:
		goto bI
	case 269:
		goto bJ
	case 270:
		goto bK
	case 271:
		goto bL
	case 272:
		goto bM
	case 273:
		goto bN
	case 274:
		goto bO
	case 275:
		goto bP
	case 276:
		goto bQ
	case 277:
		goto bR
	case 278:
		goto bS
	case 279:
		goto bT
	case 280:
		goto bU
	case 281:
		goto bV
	case 282:
		goto bW
	case 283:
		goto bX
	case 284:
		goto bY
	case 285:
		goto bZ
	case 286:
		goto b0
	case 287:
		goto b1
	case 288:
		goto b2
	case 289:
		goto b3
	case 290:
		goto b4
	case 291:
		goto b5
	case 292:
		goto b6
	case 293:
		goto b7
	case 294:
		goto b8
	case 295:
		goto b9
	case 296:
		goto ca
	case 297:
		goto cb
	case 298:
		goto cc
	case 299:
		goto cd
	case 300:
		goto ce
	case 301:
		goto cf
	case 302:
		goto cg
	case 303:
		goto ch
	case 304:
		goto ci
	case 305:
		goto cj
	case 306:
		goto ck
	case 307:
		goto cl
	case 308:
		goto cm
	case 309:
		goto cn
	case 310:
		goto co
	case 311:
		goto cp
	case 312:
		goto cq
	case 313:
		goto cr
	case 314:
		goto cs
	case 315:
		goto ct
	case 316:
		goto cu
	case 317:
		goto cv
	case 318:
		goto cw
	case 319:
		goto cx
	case 320:
		goto cy
	case 321:
		goto cz
	case 322:
		goto cA
	case 323:
		goto cB
	case 324:
		goto cC
	case 325:
		goto cD
	case 326:
		goto cE
	case 327:
		goto cF
	case 328:
		goto cG
	case 329:
		goto cH
	case 330:
		goto cI
	case 331:
		goto cJ
	case 332:
		goto cK
	case 333:
		goto cL
	case 334:
		goto cM
	case 335:
		goto cN
	case 336:
		goto cO
	case 337:
		goto cP
	case 338:
		goto cQ
	case 339:
		goto cR
	case 340:
		goto cS
	case 341:
		goto cT
	case 342:
		goto cU
	case 343:
		goto cV
	case 344:
		goto cW
	case 345:
		goto cX
	case 346:
		goto cY
	case 347:
		goto cZ
	case 348:
		goto c0
	case 349:
		goto c1
	case 350:
		goto c2
	case 351:
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	goto X
c3:
	b = 16922462
	goto a
c2:
	b = 16922728
	goto a
c1:
	b = 16913929
	goto a
c0:
	b = 16911012
	goto a
cZ:
	b = 16932750
	goto a
cY:
	b = 16925535
	goto a
cX:
	b = 16932763
	goto a
cW:
	b = 16934340
	goto a
cV:
	b = 16925548
	goto a
cU:
	b = 16914427
	goto a
cT:
	b = 16922942
	goto a
cS:
	b = 16932706
	goto a
cR:
	b = 16925568
	goto a
cQ:
	b = 16919441
	goto a
cP:
	b = 16925576
	goto a
cO:
	b = 16932799
	goto a
cN:
	b = 16932726
	goto a
cM:
	b = 16925452
	goto a
cL:
	b = 16925439
	goto a
cK:
	b = 16925477
	goto a
cJ:
	b = 16925466
	goto a
cI:
	b = 16925498
	goto a
cH:
	b = 16925522
	goto a
cG:
	b = 16925510
	goto a
cF:
	b = 16925560
	goto a
cE:
	b = 16935170
	goto a
cD:
	b = 16919079
	goto a
cC:
	b = 16919693
	goto a
cB:
	b = 16919487
	goto a
cA:
	b = 16924959
	goto a
cz:
	b = 16932449
	goto a
cy:
	b = 16924367
	goto a
cx:
	b = 16924947
	goto a
cw:
	b = 16922454
	goto a
cv:
	b = 16934243
	goto a
cu:
	b = 16922294
	goto a
ct:
	b = 16945089
	goto a
bk:
	b = 16945531
	goto a
bn:
	b = 16914238
	goto a
ba:
	b = 16915000
	goto a
a9:
	b = 16915007
	goto a
bj:
	b = 16915140
	goto a
bi:
	b = 16925895
	goto a
a4:
	b = 16945071
	goto a
a3:
	b = 16945494
	goto a
a2:
	b = 16945055
	goto a
a1:
	b = 16945478
	goto a
bh:
	b = 16924824
	goto a
bg:
	b = 16924758
	goto a
bm:
	b = 16920312
	goto a
bl:
	b = 16920350
	goto a
bb:
	b = 16919769
	goto a
bc:
	b = 16919774
	goto a
bf:
	b = 16919764
	goto a
be:
	b = 16919726
	goto a
bd:
	b = 16919740
	goto a
a8:
	b = 16920375
	goto a
a7:
	b = 16913420
	goto a
a6:
	b = 16915781
	goto a
a5:
	b = 16915789
	goto a
cs:
	b = 16920293
	goto a
cr:
	b = 16932656
	goto a
cq:
	b = 16932694
	goto a
cp:
	b = 16914370
	goto a
co:
	b = 16925831
	goto a
cn:
	b = 16925855
	goto a
cm:
	b = 16919700
	goto a
cl:
	b = 16911606
	goto a
ck:
	b = 16923967
	goto a
cj:
	b = 16915292
	goto a
ci:
	b = 16919227
	goto a
ch:
	b = 16923478
	goto a
cg:
	b = 16919464
	goto a
cf:
	b = 16914444
	goto a
ce:
	b = 16919409
	goto a
cd:
	b = 16919425
	goto a
cc:
	b = 16933569
	goto a
cb:
	b = 16919086
	goto a
ca:
	b = 16910747
	goto a
b9:
	b = 16910923
	goto a
b8:
	b = 16910841
	goto a
b7:
	b = 16932644
	goto a
b6:
	b = 16922111
	goto a
b5:
	b = 16898726
	goto a
b4:
	b = 16810593
	goto a
b3:
	b = 16866468
	goto a
b2:
	b = 16848791
	goto a
b1:
	b = 16877736
	goto a
b0:
	b = 16802316
	goto a
bZ:
	b = 16862333
	goto a
bY:
	b = 16788372
	goto a
bX:
	b = 16825132
	goto a
bW:
	b = 16891772
	goto a
bV:
	b = 16871360
	goto a
bU:
	b = 16865185
	goto a
bT:
	b = 16848916
	goto a
bS:
	b = 16862207
	goto a
bR:
	b = 16827795
	goto a
bQ:
	b = 16891942
	goto a
bP:
	b = 16836576
	goto a
bO:
	b = 16935178
	goto a
bN:
	b = 16852201
	goto a
bM:
	b = 16890825
	goto a
bL:
	b = 16836312
	goto a
bK:
	b = 16844232
	goto a
bJ:
	b = 16778425
	goto a
bI:
	b = 16836218
	goto a
bH:
	b = 16785488
	goto a
bG:
	b = 16854348
	goto a
bF:
	b = 16825109
	goto a
bE:
	b = 16848849
	goto a
bD:
	b = 16877818
	goto a
bC:
	b = 16845960
	goto a
bB:
	b = 16872047
	goto a
bA:
	b = 16871255
	goto a
bz:
	b = 16862308
	goto a
by:
	b = 16845973
	goto a
bx:
	b = 16802351
	goto a
bw:
	b = 16862374
	goto a
bv:
	b = 16891340
	goto a
bu:
	b = 16872721
	goto a
bt:
	b = 16866503
	goto a
bs:
	b = 16843987
	goto a
br:
	b = 16862593
	goto a
bq:
	b = 16862657
	goto a
bp:
	b = 16877380
	goto a
bo:
	b = 16802826
	goto a
aT:
	b = 16855921
	goto a
aF:
	b = 16980006
	goto a
aE:
	b = 16980010
	goto a
aU:
	b = 16979788
	goto a
aS:
	b = 16979795
	goto a
aZ:
	b = 16977555
	goto a
aX:
	b = 16977564
	goto a
aB:
	b = 16848231
	goto a
aW:
	b = 16910437
	goto a
aN:
	b = 16940493
	goto a
aK:
	b = 16955226
	goto a
aI:
	b = 16955375
	goto a
aM:
	b = 16942521
	goto a
a0:
	b = 16777239
	goto a
aY:
	b = 16777336
	goto a
aV:
	b = 16911053
	goto a
aR:
	b = 16937945
	goto a
aQ:
	b = 16939087
	goto a
aP:
	b = 16939944
	goto a
aO:
	b = 16940069
	goto a
aL:
	b = 16949661
	goto a
aJ:
	b = 16955341
	goto a
aH:
	b = 16955411
	goto a
aG:
	b = 16955465
	goto a
aD:
	b = 16977381
	goto a
aC:
	b = 16977421
	goto a
Y:
	m.StepsLeft = c - 1
	Fn3907(m, 16903621, r)
	a = m.M
	c = m.StepsLeft
	gu = 1
	mg = m.G1
	if mg == gu {
		bz = T
		bA = ai
		bB = be
		bC = an
		bD = cD
		bE = cE
		bF = r
		bG = K
		bH = bf
		bI = bK
		bJ = gu
		goto d
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gv = cD
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b
	gw = *(*int32)(unsafe.Add(a, uint32(T+4)))
	x8 = *(*int64)(unsafe.Add(a, uint32(gw)))
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(gw+8)))
	*(*int64)(unsafe.Add(a, uint32(K)+20)) = x9
	gx = *(*int32)(unsafe.Add(a, uint32(T+276)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	W = gx
	bL = gy
	cF = base.B2i32(gy != 1)
	goto af
ag:
	if cF != 0 {
		lB = ai
		lC = W
		lD = an
		gl = bL
		lE = cF
		ea = r
		lF = K
		lG = bf
		lH = bK
		goto av
	}
	gz = *(*int32)(unsafe.Add(a, uint32(W+8)))
	ml = *(*int32)(unsafe.Add(a, uint32(W+12)))
	aT = gz
	bM = base.B2i32(gz != ml)
	goto ah
ai:
	if bM != 0 {
		bQ = bL
		ao = aT
		aU = bf
		aV = bM
		goto e
	}
	gA = 1
	if aT != 0 {
		goto c4
	}
	bg = gA
c5:
	if bg <= aT {
		bQ = bL
		ao = aT
		aU = bg
		aV = bM
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(W+12))) = bg
	gB = W + 4
	mn = *(*int32)(unsafe.Add(a, uint32(gB)))
	bN = gB
	cG = mn
	aj = bg
	bO = bg << 2
	goto aj
c4:
	bg = aT << (uint(gA) % 32)
	goto c5
ak:
	mp = m.G1
	if mp == 2 {
		goto c6
	}
	cH = cG
	cI = bO
c7:
	mw = m.G1
	mx = m.G1
	if mx == 2 {
		goto c8
	}
	gD = 0
c9:
	if base.B2i32(mw == 0)|base.B2i32(gD == 0) != 0 {
		goto da
	}
	gE = cH
db:
	mG = m.G1
	if mG == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mQ = m.G1
	if mQ == 1 {
		bz = T
		bA = ai
		bB = W
		bC = an
		bD = bN
		bE = cG
		bF = r
		bG = K
		bH = aj
		bI = bO
		bJ = 2
		goto d
	}
	ee = gG
	goto al
c6:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 8
	mt = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(gC)))
	mv = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	cH = mu
	cI = mv
	goto c7
dd:
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = 0
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 4
	mM = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = cH
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = cI
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 8
	gG = 0
	goto n
c8:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 4
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	gD = mD
	goto c9
da:
	m.StepsLeft = c - 1
	mE = Fn4501(m, cH, cI, cI)
	a = m.M
	c = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		goto dd
	}
	gE = mE
	goto db
dc:
	gG = gE
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(bN))) = ee
	ak = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if aj <= ak {
		bQ = bN
		ao = ak
		aU = aj
		aV = bO
		goto e
	}
	ef = (aj - ak) & 3
	if ef != 0 {
		goto de
	}
	bP = ak
df:
	mT = base.B2i32(4294967292 < uint32(ak-aj))
	if 4294967292 < uint32(ak-aj) {
		bQ = mT
		ao = ak
		aU = aj
		aV = bP
		goto e
	}
	bh = bP << 2
	gK = aj - bP
dg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eh = 4
	cJ = W + eh
	mU = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(mU+bh))) = cK
	mV = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(mV+bh+eh))) = cK
	mW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(mW+bh+8))) = cK
	mX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(mX+bh+12))) = cK
	gL = bh + 16
	ei = gK - eh
	if ei != 0 {
		bh = gL
		gK = ei
		goto dg
	}
	gM = gL
	gN = ak
	gO = ei
	gP = bP
	goto an
de:
	eg = ak << 2
	gH = ef
dh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gI = 4
	mS = *(*int32)(unsafe.Add(a, uint32(W+gI)))
	*(*int32)(unsafe.Add(a, uint32(mS+eg))) = 0
	gJ = gH - 1
	if gJ != 0 {
		eg = eg + gI
		gH = gJ
		goto dh
	}
	bP = ef + ak
	goto df
ao:
	ej = 1
	*(*int32)(unsafe.Add(a, uint32(W+8))) = ao + ej
	mZ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	*(*int32)(unsafe.Add(a, uint32(mZ+ao<<2))) = K
	ek = T + 272
	m0 = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = m0 + ej
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(T+241))))
	bR = base.B2i32(m1&ej == 0)
	cL = ek
	goto ap
aq:
	gQ = m2
	goto ar
as:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(aS == 3) != 0 {
		goto di
	}
	aR = bR
dj:
	xE = m.G1
	if xE == 0 {
		goto dk
	}
	d7 = ai
	bd = cL
dl:
	xF = m.G1
	if base.B2i32(xF == 0)|base.B2i32(aS == 4) != 0 {
		goto dm
	}
dn:
	xH = m.G1
	if xH == 0 {
		goto do
	}
dp:
	ly = d7
	lz = aR
	lA = bd
	goto at
di:
	m4 = m.G1
	if m4 == 2 {
		goto dq
	}
	cM = k
	gR = k
	gS = k
	cN = ai
	el = k
	cO = k
	cP = k
	cQ = k
	cR = k
	cS = k
	gT = k
	f = T
	cT = k
	gU = k
	cU = k
	cV = k
dr:
	np = m.G1
	if np == 2 {
		goto ds
	}
	p = k
dt:
	nw = m.G1
	if nw == 0 {
		goto du
	}
	aW = gR
	bS = gS
	cX = cN
	aX = gT
	bi = gU
dv:
	nC = m.G1
	gW = 0
	if base.B2i32(nC == gW)|base.B2i32(p == gW) != 0 {
		goto dw
	}
	d = el
dx:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(p == 1) != 0 {
		goto dy
	}
	cZ = cX
dz:
	nI = m.G1
	if nI == 0 {
		goto dA
	}
	em = cZ
	g = cT
dB:
	nJ = m.G1
	if nJ == 0 {
		goto dC
	}
	g0 = em
	s = cU
	t = cV
dD:
	bT = cM
	U = aW
	en = bS
	X = g0
	aY = cO
	eo = cP
	aZ = cQ
	aD = cR
	a0 = cS
dE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(p == 2) != 0 {
		goto dF
	}
	bU = en
dG:
	nN = m.G1
	if nN != 0 {
		goto dH
	}
	c0 = base.B2i32(0 < bU)
dI:
	nO = m.G1
	if nO == 0 {
		goto dJ
	}
	c1 = c0
dK:
	nP = m.G1
	if nP == 0 {
		goto dL
	}
	bV = bT
	aE = bU
	aF = c1
dM:
	nQ = m.G1
	if bV != 0 {
		goto dN
	}
	g3 = 1
dO:
	if g3 != 0 {
		goto dP
	}
dQ:
	oI = m.G1
	if oI == 0 {
		goto dR
	}
	c6 = bV
	bj = aY
	a1 = aZ
dS:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(p == 4) != 0 {
		goto dT
	}
	bk = c6
dU:
	pe = m.G1
	if pe == 0 {
		goto dV
	}
	hy = aF
	hz = aD
dW:
	eD = bk
	eE = aE
	c8 = bj
	eF = hy
	a2 = a1
	eG = hz
o:
	pg = m.G1
	if pg == 0 {
		goto dX
	}
	hD = eD
	hE = eE
	hF = X
	hG = eF
	hH = eG
dY:
	hI = hD
	hJ = U
	al = hE
	a3 = hF
	hK = c8
	bY = hG
	hL = hH
	bZ = a0
dZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	pj = m.G1
	if pj == 0 {
		goto d0
	}
	c9 = hI
	b0 = hJ
	b1 = hK
	b2 = hL
d1:
	pl = m.G1
	if b0 != 0 {
		goto d2
	}
	hR = 1
d3:
	if hR != 0 {
		goto d4
	}
d5:
	qd = m.G1
	if qd == 0 {
		goto d6
	}
	de = c9
	a4 = b0
d7:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(p == 6) != 0 {
		goto d8
	}
	bl = b1
d9:
	qJ = m.G1
	if qJ == 0 {
		goto ea
	}
	ik = de
	il = a4
	im = al
	in = b2
	io = bZ
eb:
	dh = ik
	ip = il
	di = im
	dj = bl
	dk = in
	dl = io
ec:
	qM = m.G1
	if qM == 0 {
		goto ed
	}
	e1 = ip
	e2 = a3
	e3 = bY
ee:
	qN = m.G1
	if qN == 0 {
		cu = dh
		aP = e1
		d0 = di
		af = e2
		bv = dj
		fZ = e3
		cv = a2
		cw = dk
		cx = dl
		goto p
	}
	ir = dh
	i = e1
	e4 = di
	e = e2
	e5 = dj
	is = e3
	u = a2
	n = dk
	o = dl
ef:
	qO = m.G1
	if qO == 0 {
		goto eg
	}
	q = ir
	dn = e4
	P = is
eh:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(p == 7) != 0 {
		goto ei
	}
	j = e5
ej:
	qT = m.G1
	if qT == 0 {
		goto ek
	}
	do = dn
el:
	qW = m.G1
	if qW == 0 {
		goto em
	}
	b4 = q
	aI = do
	at = u
en:
	qX = m.G1
	if b4 != 0 {
		goto eo
	}
	iv = 1
ep:
	if iv != 0 {
		goto eq
	}
er:
	rP = m.G1
	if rP == 0 {
		goto es
	}
	dt = b4
	bm = j
	a5 = o
et:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(p == 9) != 0 {
		goto eu
	}
	bn = dt
ev:
	sl = m.G1
	if sl == 0 {
		goto ew
	}
	i0 = e
	i1 = at
	i2 = n
ex:
	dv = bn
	V = i
	dw = aI
	fj = i0
	b7 = bm
	b8 = i1
	bo = i2
	a6 = a5
q:
	so = m.G1
	if so == 0 {
		goto ey
	}
	dx = dv
	bp = dw
	cb = fj
	a7 = b7
	aK = b8
ez:
	ss = m.G1
	if base.B2i32(ss == 0)|base.B2i32(p == 10) != 0 {
		goto eA
	}
	a8 = dx
eB:
	sW = m.G1
	if sW == 0 {
		goto eC
	}
	jh = a8
	ji = V
	jj = bp
	jk = cb
	jl = a7
	jm = aK
	jn = bo
	jo = a6
eD:
	sZ = m.G1
	if sZ != 0 {
		goto eE
	}
	jp = 16937630
eF:
	Z = jh
	Q = ji
	h = jp
	l = jk
	Y = jl
	N = jm
	R = jn
	S = jo
c:
	s0 = m.G1
	if s0 != 0 {
		goto eG
	}
	dA = base.B2i32(uint32(Q) <= uint32(l))
eH:
	s1 = m.G1
	if s1 == 0 {
		goto eI
	}
	cc = dA
	aL = Q
	aw = Y
eJ:
	s2 = m.G1
	if cc != 0 {
		goto eK
	}
	js = 1
eL:
	if js != 0 {
		goto eM
	}
eN:
	tU = m.G1
	if tU == 0 {
		goto eO
	}
	bq = cc
	dF = R
	a9 = S
eP:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(p == 12) != 0 {
		goto eQ
	}
	br = N
eR:
	uq = m.G1
	if uq == 0 {
		goto eS
	}
	jX = l
	jY = aw
	jZ = dF
eT:
	dH = bq
	fC = aL
	fD = jX
	cf = jY
	cg = br
	ch = jZ
	ci = a9
r:
	ut = m.G1
	if ut == 0 {
		goto eU
	}
	kb = dH
	kc = fC
	kd = fD
eV:
	dM = kb
	dN = kc
	dO = h
	dP = kd
	dQ = cf
	dR = cg
	dS = ch
	dT = ci
eW:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(p == 13) != 0 {
		goto eX
	}
eY:
	vq = m.G1
	if vq == 0 {
		cm = dM
		cn = dN
		co = dO
		cp = dP
		cq = dQ
		cr = dR
		cs = dS
		ct = dT
		goto f
	}
	kv = dM
	ba = dN
	bb = dO
	bt = dP
	kw = dQ
	kx = dR
	fR = dS
	fS = dT
eZ:
	vr = m.G1
	if vr == 0 {
		goto e0
	}
	dY = kv
	cl = kw
	bc = kx
e1:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(p == 14) != 0 {
		goto e2
	}
	bu = dY
e3:
	vX = m.G1
	if vX == 0 {
		goto e4
	}
	kL = ba
	kM = bt
	kN = fR
e5:
	cm = bu
	cn = kL
	co = bb
	cp = kM
	cq = cl
	cr = bc
	cs = kN
	ct = fS
f:
	vZ = m.G1
	if vZ != 0 {
		goto e6
	}
	kO = P
e7:
	kP = cm
	kQ = cn
	kR = co
	kS = kO
	kT = cq
	kU = cr
	kV = cs
	kW = ct
e8:
	v0 = m.G1
	if v0 != 0 {
		goto e9
	}
	kX = P
fa:
	cu = kP
	aP = kX
	d0 = kR
	af = kS
	bv = kT
	fZ = P
	cv = kU
	cw = kV
	cx = kW
p:
	v1 = m.G1
	if v1 == 0 {
		goto fb
	}
	kZ = fZ
fc:
	v2 = m.G1
	if v2 == 0 {
		goto fd
	}
	d1 = aP
	bw = d0
	bx = kZ
fe:
	v3 = m.G1
	if d1 != 0 {
		goto ff
	}
	k2 = 1
fg:
	if k2 != 0 {
		goto fh
	}
fi:
	wV = m.G1
	if wV == 0 {
		goto fj
	}
	by = cu
	cz = d1
	f9 = f
fk:
	wX = m.G1
	if base.B2i32(wX == 0)|base.B2i32(p == 16) != 0 {
		goto fl
	}
	cA = bv
fm:
	xr = m.G1
	if xr == 0 {
		goto fn
	}
g:
	xt = m.G1
	if xt == 0 {
		goto fo
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	xD = m.G1
	if xD == 1 {
		bz = T
		bA = ai
		bB = bR
		bC = an
		bD = cL
		bE = ao
		bF = r
		bG = K
		bH = aU
		bI = aV
		bJ = 3
		goto d
	}
	aR = ls
	goto dj
dq:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + -64
	m8 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(L)))
	na = *(*int32)(unsafe.Add(a, uint32(L)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	nc = *(*int32)(unsafe.Add(a, uint32(L)+16))
	nd = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ne = *(*int32)(unsafe.Add(a, uint32(L)+24))
	nf = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ng = *(*int32)(unsafe.Add(a, uint32(L)+32))
	nh = *(*int32)(unsafe.Add(a, uint32(L)+36))
	ni = *(*int32)(unsafe.Add(a, uint32(L)+40))
	nj = *(*int32)(unsafe.Add(a, uint32(L)+44))
	nk = *(*int32)(unsafe.Add(a, uint32(L)+48))
	nl = *(*int32)(unsafe.Add(a, uint32(L)+52))
	nm = *(*int32)(unsafe.Add(a, uint32(L)+56))
	nn = *(*int32)(unsafe.Add(a, uint32(L)+60))
	no = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cM = nc
	gR = na
	gS = nb
	cN = no
	el = nd
	cO = ne
	cP = nf
	cQ = ng
	cR = nh
	cS = ni
	gT = nj
	f = m9
	cT = nk
	gU = nl
	cU = nm
	cV = nn
	goto dr
b:
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = J
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy + 4
	xz = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(O))) = F
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = aX
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(O)+52)) = bi
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = I
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC - -64
	ls = 0
	goto s
ds:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 4
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	p = nv
	goto dt
du:
	nx = m.G0
	cW = nx - 16
	m.G0 = cW
	ny = *(*int32)(unsafe.Add(a, uint32(f+156)))
	nz = *(*int32)(unsafe.Add(a, uint32(cN+8)))
	nA = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	nB = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(cW)+12)) = uint8(nB)
	gV = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = gV
	aW = nA
	bS = nz
	cX = gV
	aX = cW
	bi = ny
	goto dv
dw:
	gX = 1
	m.StepsLeft = c - 1
	nD = Fn4369(m, gX, 16)
	a = m.M
	c = m.StepsLeft
	nE = m.G1
	if nE == gX {
		v = cM
		w = aW
		x = bS
		y = cX
		z = el
		A = cO
		B = cP
		C = cQ
		D = cR
		E = cS
		F = f
		G = cT
		H = cU
		I = cV
		J = 0
		goto b
	}
	d = nD
	goto dx
dy:
	cY = 1
	m.StepsLeft = c - 1
	nG = Fn4369(m, cY, cY)
	a = m.M
	c = m.StepsLeft
	nH = m.G1
	if nH == cY {
		v = cM
		w = aW
		x = bS
		y = cX
		z = d
		A = cO
		B = cP
		C = cQ
		D = cR
		E = cS
		F = f
		G = cT
		H = cU
		I = cV
		J = cY
		goto b
	}
	cZ = nG
	goto dz
dA:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gY
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(gY)
	gZ = aW + bS
	em = base.B2i32(uint32(gZ) <= uint32(aW))
	g = gZ
	goto dB
dC:
	if em != 0 {
		goto g
	}
	g0 = aW
	s = bi + 20
	t = bi + 12
	goto dD
dF:
	m.StepsLeft = c - 1
	nL = Fn3503(m, U, g, bi)
	a = m.M
	c = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		v = bT
		w = U
		x = en
		y = X
		z = d
		A = aY
		B = eo
		C = aZ
		D = aD
		E = a0
		F = f
		G = g
		H = s
		I = t
		J = 2
		goto b
	}
	bU = nL
	goto dG
dH:
	c0 = eo
	goto dI
dJ:
	if c0 != 0 {
		ir = bT
		i = U
		e4 = bU
		e = X
		e5 = aY
		is = c0
		u = aZ
		n = aD
		o = a0
		goto ef
	}
	c1 = base.B2i32(uint32(U) <= uint32(X))
	goto dK
dL:
	if c1 != 0 {
		eD = bT
		eE = bU
		c8 = aY
		eF = c1
		a2 = aZ
		eG = aD
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g2 = U - X
	bV = base.B2i32(g1 <= g2^2147483647)
	aE = g2
	aF = g1
	goto dM
dN:
	g3 = nQ
	goto dO
dP:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(p == 3) != 0 {
		goto fp
	}
fq:
	oH = m.G1
	if oH == 0 {
		eD = bV
		eE = aE
		c8 = aY
		eF = aF
		a2 = aZ
		eG = aD
		goto o
	}
	goto dQ
fp:
	aG = 0
	nS = m.G1
	if nS == 2 {
		goto fr
	}
	aa = f
	bW = aG
	ep = 16861403
	c2 = aG
	eq = aG
	g4 = aG
	g5 = aG
	g6 = aG
	er = aG
fs:
	n6 = m.G1
	if n6 == 2 {
		goto ft
	}
	es = aG
fu:
	od = m.G1
	if od == 0 {
		goto fv
	}
	c3 = bW
	c4 = g4
	et = g5
	eu = g6
fw:
	ok = m.G1
	ha = 0
	if base.B2i32(ok == ha)|base.B2i32(es == ha) != 0 {
		goto fx
	}
	hb = c3
fy:
	on = m.G1
	if on == 0 {
		goto fz
	}
	c5 = aa
	ev = hb
	ew = eq
	ex = er
fA:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(es == 1) != 0 {
		goto fB
	}
	hf = c5
fC:
	ow = m.G1
	if ow == 0 {
		goto fD
	}
t:
	oG = m.G1
	if oG == 1 {
		v = bV
		w = U
		x = aE
		y = X
		z = d
		A = aY
		B = aF
		C = aZ
		D = aD
		E = a0
		F = f
		G = g
		H = s
		I = t
		J = 3
		goto b
	}
	goto fq
fr:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 36
	nW = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = *(*int32)(unsafe.Add(a, uint32(ap)))
	nY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	n0 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	n1 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	n2 = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	n3 = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	n4 = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	n5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aa = nX
	bW = n5
	ep = nY
	c2 = nZ
	eq = n0
	g4 = n1
	g5 = n2
	g6 = n3
	er = n4
	goto fs
u:
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = hk
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 4
	oC = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = hg
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = hh
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = hi
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = c4
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = et
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = eu
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = hj
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 36
	goto t
ft:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 4
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	es = oc
	goto fu
fv:
	oe = m.G0
	g7 = oe - 16
	m.G0 = g7
	if bW != 0 {
		goto fE
	}
	og = *(*int32)(unsafe.Add(a, uint32(aa+40)))
	oh = *(*int32)(unsafe.Add(a, uint32(aa+36)))
	g8 = og - oh
	g9 = aa + 144
fF:
	oi = *(*int32)(unsafe.Add(a, uint32(g9)))
	oj = *(*int32)(unsafe.Add(a, uint32(aa+180)))
	c3 = oj
	c4 = g7
	et = g8
	eu = oi
	goto fw
fE:
	of = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	g8 = of
	g9 = bW + 8
	goto fF
fx:
	m.StepsLeft = c - 1
	ol = Fn4924(m, c3)
	a = m.M
	c = m.StepsLeft
	om = m.G1
	if om == 1 {
		hg = aa
		hh = c3
		hi = eq
		hj = er
		hk = 0
		goto u
	}
	hb = ol
	goto fy
fz:
	hc = aa + 240
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(hc))))
	op = oo | 4096
	*(*uint16)(unsafe.Add(a, uint32(hc))) = uint16(op)
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = c2
	hd = aa + 260
	oq = *(*int32)(unsafe.Add(a, uint32(hd)))
	or = *(*int32)(unsafe.Add(a, uint32(aa+152)))
	os = *(*int32)(unsafe.Add(a, uint32(aa+156)))
	c5 = os
	ev = hd
	ew = oq
	ex = or
	goto fA
fB:
	m.StepsLeft = c - 1
	ou = Fn3886(m, ew, ex, eu, et, c5, ep, c2)
	a = m.M
	c = m.StepsLeft
	he = 1
	ov = m.G1
	if ov == he {
		hg = c5
		hh = ev
		hi = ew
		hj = ex
		hk = he
		goto u
	}
	hf = ou
	goto fC
fD:
	*(*int32)(unsafe.Add(a, uint32(ev))) = hf
	m.G0 = c4 + 16
	goto t
dR:
	oJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hl = aE + aF
	c6 = hl + 1
	bj = hl
	a1 = oJ
	goto dS
dT:
	oL = m.G1
	if oL == 2 {
		goto fG
	}
	c7 = a1
	ez = c6
	eA = 1
fH:
	oT = m.G1
	oU = m.G1
	if oU == 2 {
		goto fI
	}
	hm = 0
fJ:
	if base.B2i32(oT == 0)|base.B2i32(hm == 0) != 0 {
		goto fK
	}
	ho = c7
fL:
	o3 = m.G1
	if o3 == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pd = m.G1
	if pd == 1 {
		v = c6
		w = U
		x = aE
		y = X
		z = d
		A = bj
		B = aF
		C = a1
		D = aD
		E = a0
		F = f
		G = g
		H = s
		I = t
		J = 4
		goto b
	}
	bk = hp
	goto dU
fG:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 12
	oP = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(oP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	oR = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	c7 = oQ
	ez = oR
	eA = oS
	goto fH
fN:
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = hn
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 4
	o9 = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = c7
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = eA
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 12
	hp = 0
	goto v
fI:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	hm = o0
	goto fJ
fK:
	hn = 0
	m.StepsLeft = c - 1
	o1 = Fn4504(m, c7, ez, eA, hn)
	a = m.M
	c = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		goto fN
	}
	ho = o1
	goto fL
fM:
	hp = ho
	goto v
dV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bk
	hq = 0
	hr = base.B2i32(aE == hq)
	if hr == hq {
		goto fO
	}
	hw = hr
fP:
	hx = bk + bj
	pf = 0
	*(*uint8)(unsafe.Add(a, uint32(hx))) = uint8(pf)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bj
	hy = hx
	hz = hw
	goto dW
fO:
	hs = -1
	if uint32(aF+a1) < uint32(X) {
		goto fQ
	}
	ht = X - a1
fR:
	if uint32(X) < uint32(a1) {
		goto fS
	}
	eC = ht
fT:
	hu = eC + bk
	if eC == -1 {
		goto fU
	}
	hv = hu
fV:
	base.MemoryCopy(m, bk+aF, hv, aE)
	hw = hu
	goto fP
fQ:
	ht = hs
	goto fR
fS:
	eC = hs
	goto fT
fU:
	hv = X
	goto fV
dX:
	eH = g - U
	hA = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = U + hA
	hB = base.B2i32(uint32(g) < uint32(bX))
	if uint32(g) < uint32(bX) {
		goto fW
	}
	eI = hA
fX:
	ph = base.B2i32(eI == 0)
	if eI == 0 {
		cu = hB
		aP = U
		d0 = bX
		af = X
		bv = c8
		fZ = ph
		cv = a2
		cw = eH
		cx = a0
		goto p
	}
	if uint32(bX) < uint32(g) {
		goto fY
	}
	hC = g
fZ:
	pi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hD = hB
	hE = pi
	hF = U
	hG = U - hC
	hH = eH
	goto dY
fW:
	eI = eH
	goto fX
fY:
	hC = bX
	goto fZ
d0:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	eJ = int32(uint32(hM) >> 4)
	if uint32(hM) < 160 {
		goto f0
	}
	hN = eJ + 55
f1:
	*(*uint8)(unsafe.Add(a, uint32(aX)+10)) = uint8(hN)
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	eK = pk & 15
	hO = eK | 48
	hP = eK + 55
	if uint32(eK) < 10 {
		goto f2
	}
	hQ = hP
f3:
	*(*uint8)(unsafe.Add(a, uint32(aX)+11)) = uint8(hQ)
	c9 = hP
	b0 = base.B2i32(al < 2147483644)
	b1 = eJ
	b2 = hO
	goto d1
f0:
	hN = eJ | 48
	goto f1
f2:
	hQ = hO
	goto f3
d2:
	hR = pl
	goto d3
d4:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(p == 5) != 0 {
		goto f4
	}
f5:
	qc = m.G1
	if qc == 0 {
		dh = c9
		ip = b0
		di = al
		dj = b1
		dk = b2
		dl = bZ
		goto ec
	}
	goto d5
f4:
	aH = 0
	pn = m.G1
	if pn == 2 {
		goto f6
	}
	ab = f
	b3 = aH
	eL = 16861403
	da = aH
	eM = aH
	hS = aH
	hT = aH
	hU = aH
	eN = aH
f7:
	pB = m.G1
	if pB == 2 {
		goto f8
	}
	eO = aH
f9:
	pI = m.G1
	if pI == 0 {
		goto ga
	}
	db = b3
	dc = hS
	eP = hT
	eQ = hU
gb:
	pP = m.G1
	hY = 0
	if base.B2i32(pP == hY)|base.B2i32(eO == hY) != 0 {
		goto gc
	}
	hZ = db
gd:
	pS = m.G1
	if pS == 0 {
		goto ge
	}
	dd = ab
	eR = hZ
	eS = eM
	eT = eN
gf:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(eO == 1) != 0 {
		goto gg
	}
	h3 = dd
gh:
	p1 = m.G1
	if p1 == 0 {
		goto gi
	}
w:
	qb = m.G1
	if qb == 1 {
		v = c9
		w = b0
		x = al
		y = a3
		z = d
		A = b1
		B = bY
		C = a2
		D = b2
		E = bZ
		F = f
		G = g
		H = s
		I = t
		J = 5
		goto b
	}
	goto f5
f6:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 36
	pr = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(pr)))
	ps = *(*int32)(unsafe.Add(a, uint32(ar)))
	pt = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	pu = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	pv = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	pw = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	px = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	py = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	pz = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	pA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ab = ps
	b3 = pA
	eL = pt
	da = pu
	eM = pv
	hS = pw
	hT = px
	hU = py
	eN = pz
	goto f7
x:
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = h8
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 4
	p7 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(as))) = h4
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = h6
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = dc
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = eP
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = eQ
	*(*int32)(unsafe.Add(a, uint32(as)+32)) = h7
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 36
	goto w
f8:
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE - 4
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	eO = pH
	goto f9
ga:
	pJ = m.G0
	hV = pJ - 16
	m.G0 = hV
	if b3 != 0 {
		goto gj
	}
	pL = *(*int32)(unsafe.Add(a, uint32(ab+40)))
	pM = *(*int32)(unsafe.Add(a, uint32(ab+36)))
	hW = pL - pM
	hX = ab + 144
gk:
	pN = *(*int32)(unsafe.Add(a, uint32(hX)))
	pO = *(*int32)(unsafe.Add(a, uint32(ab+180)))
	db = pO
	dc = hV
	eP = hW
	eQ = pN
	goto gb
gj:
	pK = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	hW = pK
	hX = b3 + 8
	goto gk
gc:
	m.StepsLeft = c - 1
	pQ = Fn4924(m, db)
	a = m.M
	c = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		h4 = ab
		h5 = db
		h6 = eM
		h7 = eN
		h8 = 0
		goto x
	}
	hZ = pQ
	goto gd
ge:
	h0 = ab + 240
	pT = int32(*(*uint16)(unsafe.Add(a, uint32(h0))))
	pU = pT | 4096
	*(*uint16)(unsafe.Add(a, uint32(h0))) = uint16(pU)
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = da
	h1 = ab + 260
	pV = *(*int32)(unsafe.Add(a, uint32(h1)))
	pW = *(*int32)(unsafe.Add(a, uint32(ab+152)))
	pX = *(*int32)(unsafe.Add(a, uint32(ab+156)))
	dd = pX
	eR = h1
	eS = pV
	eT = pW
	goto gf
gg:
	m.StepsLeft = c - 1
	pZ = Fn3886(m, eS, eT, eQ, eP, dd, eL, da)
	a = m.M
	c = m.StepsLeft
	h2 = 1
	p0 = m.G1
	if p0 == h2 {
		h4 = dd
		h5 = eR
		h6 = eS
		h7 = eT
		h8 = h2
		goto x
	}
	h3 = pZ
	goto gh
gi:
	*(*int32)(unsafe.Add(a, uint32(eR))) = h3
	m.G0 = dc + 16
	goto w
d6:
	qe = *(*int32)(unsafe.Add(a, uint32(d)+12))
	de = al + 5
	a4 = qe
	goto d7
d8:
	qg = m.G1
	if qg == 2 {
		goto gl
	}
	df = a4
	eV = de
	eW = 1
gm:
	qo = m.G1
	qp = m.G1
	if qp == 2 {
		goto gn
	}
	h9 = 0
gp:
	if base.B2i32(qo == 0)|base.B2i32(h9 == 0) != 0 {
		goto gq
	}
	ib = df
gr:
	qy = m.G1
	if qy == 0 {
		goto gs
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	qI = m.G1
	if qI == 1 {
		v = de
		w = a4
		x = al
		y = a3
		z = d
		A = b1
		B = bY
		C = a2
		D = b2
		E = bZ
		F = f
		G = g
		H = s
		I = t
		J = 6
		goto b
	}
	bl = ic
	goto d9
gl:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 12
	qk = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(qk)))
	ql = *(*int32)(unsafe.Add(a, uint32(eU)))
	qm = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	qn = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	df = ql
	eV = qm
	eW = qn
	goto gm
gt:
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = ia
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 4
	qE = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = df
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = eW
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 12
	ic = 0
	goto y
gn:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 4
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	h9 = qv
	goto gp
gq:
	ia = 0
	m.StepsLeft = c - 1
	qw = Fn4504(m, df, eV, eW, ia)
	a = m.M
	c = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		goto gt
	}
	ib = qw
	goto gr
gs:
	ic = ib
	goto y
ea:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	dg = al + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dg
	id = al + bl
	eY = aX + 8
	ie = -1
	if uint32(a4+al) < uint32(eY) {
		goto gu
	}
	ig = eY - a4
gv:
	if uint32(aX+8) < uint32(a4) {
		goto gw
	}
	eZ = ig
gx:
	ih = bl + eZ
	if eZ == -1 {
		goto gy
	}
	ii = ih
gz:
	qK = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(id))) = qK
	ij = dg + bl
	qL = 0
	*(*uint8)(unsafe.Add(a, uint32(ij))) = uint8(qL)
	ik = dg
	il = ij
	im = dg
	in = ih
	io = id
	goto eb
gu:
	ig = ie
	goto gv
gw:
	eZ = ie
	goto gx
gy:
	ii = eY
	goto gz
ed:
	iq = 1
	dm = a3 + iq
	e0 = bY + iq
	if e0 != 0 {
		hI = dh
		hJ = dm
		al = di
		a3 = dm
		hK = dj
		bY = e0
		hL = dk
		bZ = dl
		goto dZ
	}
	e1 = dm
	e2 = dm
	e3 = e0
	goto ee
eg:
	qP = *(*int32)(unsafe.Add(a, uint32(s)))
	q = qP
	dn = 16979792
	P = i + e4
	goto eh
ei:
	m.StepsLeft = c - 1
	qR = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, i, g, bi)
	a = m.M
	c = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		v = q
		w = i
		x = dn
		y = e
		z = d
		A = e5
		B = P
		C = u
		D = n
		E = o
		F = f
		G = g
		H = s
		I = t
		J = 7
		goto b
	}
	j = qR
	goto ej
ek:
	switch j {
	case 0:
		goto gA
	case 1, 2, 3, 4, 5, 6, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91:
		goto gB
	case 7:
		goto gC
	case 8:
		goto gD
	case 9:
		goto gE
	case 10:
		goto gF
	case 11:
		goto gG
	case 12:
		goto gH
	case 13:
		goto gI
	case 27:
		goto gJ
	case 34:
		Z = q
		Q = i
		h = dn
		l = e
		Y = j
		N = u
		R = n
		S = o
		goto c
	case 92:
		goto gK
	default:
	}
	qU = base.B2i32(j == 127)
	if j == 127 {
		jh = q
		ji = i
		jj = qU
		jk = e
		jl = j
		jm = u
		jn = n
		jo = o
		goto eD
	}
gB:
	qV = base.B2i32(4294967200 < uint32(j-127))
	if 4294967200 < uint32(j-127) {
		kP = q
		kQ = i
		kR = qV
		kS = e
		kT = j
		kU = u
		kV = n
		kW = o
		goto e8
	}
	do = base.B2i32(uint32(e) < uint32(i))
	goto el
gJ:
	Z = q
	Q = i
	h = 16889346
	l = e
	Y = j
	N = u
	R = n
	S = o
	goto c
gC:
	Z = q
	Q = i
	h = 16908864
	l = e
	Y = j
	N = u
	R = n
	S = o
	goto c
gD:
	Z = q
	Q = i
	h = 16907890
	l = e
	Y = j
	N = u
	R = n
	S = o
	goto c
gG:
	Z = q
	Q = i
	h = 16783919
	l = e
	Y = j
	N = u
	R = n
	S = o
	goto c
gH:
	Z = q
	Q = i
	h = 16862674
	l = e
	Y = j
	N = u
	R = n
	S = o
	goto c
gE:
	Z = q
	Q = i
	h = 16799341
	l = e
	Y = j
	N = u
	R = n
	S = o
	goto c
gI:
	Z = q
	Q = i
	h = 16831428
	l = e
	Y = j
	N = u
	R = n
	S = o
	goto c
gF:
	Z = q
	Q = i
	h = 16846151
	l = e
	Y = j
	N = u
	R = n
	S = o
	goto c
gA:
	Z = q
	Q = i
	h = 16947105
	l = e
	Y = j
	N = u
	R = n
	S = o
	goto c
gK:
	Z = q
	Q = i
	h = 16911372
	l = e
	Y = j
	N = u
	R = n
	S = o
	goto c
em:
	if do != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		it = *(*int32)(unsafe.Add(a, uint32(d)+8))
		iu = i - e
		b4 = base.B2i32(it <= iu^2147483647)
		aI = iu
		at = it
		goto en
	}
	dv = q
	V = e
	dw = do
	fj = e
	b7 = j
	b8 = u
	bo = n
	a6 = o
	goto q
eo:
	iv = qX
	goto ep
eq:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(p == 8) != 0 {
		goto gL
	}
gM:
	rO = m.G1
	if rO == 0 {
		dv = b4
		V = i
		dw = aI
		fj = e
		b7 = j
		b8 = at
		bo = n
		a6 = o
		goto q
	}
	goto er
gL:
	aJ = 0
	qZ = m.G1
	if qZ == 2 {
		goto gN
	}
	ac = f
	b5 = aJ
	e6 = 16861403
	dp = aJ
	e7 = aJ
	iw = aJ
	ix = aJ
	iy = aJ
	e8 = aJ
gO:
	rd = m.G1
	if rd == 2 {
		goto gP
	}
	e9 = aJ
gQ:
	rk = m.G1
	if rk == 0 {
		goto gR
	}
	dq = b5
	dr = iw
	fa = ix
	fb = iy
gS:
	rr = m.G1
	iC = 0
	if base.B2i32(rr == iC)|base.B2i32(e9 == iC) != 0 {
		goto gT
	}
	iD = dq
gU:
	ru = m.G1
	if ru == 0 {
		goto gV
	}
	ds = ac
	fc = iD
	fd = e7
	fe = e8
gW:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(e9 == 1) != 0 {
		goto gX
	}
	iH = ds
gY:
	rD = m.G1
	if rD == 0 {
		goto gZ
	}
z:
	rN = m.G1
	if rN == 1 {
		v = b4
		w = i
		x = aI
		y = e
		z = d
		A = j
		B = P
		C = at
		D = n
		E = o
		F = f
		G = g
		H = s
		I = t
		J = 8
		goto b
	}
	goto gM
gN:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 36
	q3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = *(*int32)(unsafe.Add(a, uint32(au)))
	q5 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	q6 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	q7 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	q8 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	q9 = *(*int32)(unsafe.Add(a, uint32(au)+24))
	ra = *(*int32)(unsafe.Add(a, uint32(au)+28))
	rb = *(*int32)(unsafe.Add(a, uint32(au)+32))
	rc = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ac = q4
	b5 = rc
	e6 = q5
	dp = q6
	e7 = q7
	iw = q8
	ix = q9
	iy = ra
	e8 = rb
	goto gO
A:
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = iM
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI + 4
	rJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = iI
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = iJ
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = iK
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = dr
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = fa
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = fb
	*(*int32)(unsafe.Add(a, uint32(av)+32)) = iL
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM + 36
	goto z
gP:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	e9 = rj
	goto gQ
gR:
	rl = m.G0
	iz = rl - 16
	m.G0 = iz
	if b5 != 0 {
		goto g0
	}
	rn = *(*int32)(unsafe.Add(a, uint32(ac+40)))
	ro = *(*int32)(unsafe.Add(a, uint32(ac+36)))
	iA = rn - ro
	iB = ac + 144
g1:
	rp = *(*int32)(unsafe.Add(a, uint32(iB)))
	rq = *(*int32)(unsafe.Add(a, uint32(ac+180)))
	dq = rq
	dr = iz
	fa = iA
	fb = rp
	goto gS
g0:
	rm = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	iA = rm
	iB = b5 + 8
	goto g1
gT:
	m.StepsLeft = c - 1
	rs = Fn4924(m, dq)
	a = m.M
	c = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		iI = ac
		iJ = dq
		iK = e7
		iL = e8
		iM = 0
		goto A
	}
	iD = rs
	goto gU
gV:
	iE = ac + 240
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(iE))))
	rw = rv | 4096
	*(*uint16)(unsafe.Add(a, uint32(iE))) = uint16(rw)
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = dp
	iF = ac + 260
	rx = *(*int32)(unsafe.Add(a, uint32(iF)))
	ry = *(*int32)(unsafe.Add(a, uint32(ac+152)))
	rz = *(*int32)(unsafe.Add(a, uint32(ac+156)))
	ds = rz
	fc = iF
	fd = rx
	fe = ry
	goto gW
gX:
	m.StepsLeft = c - 1
	rB = Fn3886(m, fd, fe, fb, fa, ds, e6, dp)
	a = m.M
	c = m.StepsLeft
	iG = 1
	rC = m.G1
	if rC == iG {
		iI = ds
		iJ = fc
		iK = fd
		iL = fe
		iM = iG
		goto A
	}
	iH = rB
	goto gY
gZ:
	*(*int32)(unsafe.Add(a, uint32(fc))) = iH
	m.G0 = dr + 16
	goto z
es:
	rQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iN = aI + at
	dt = iN + 1
	bm = iN
	a5 = rQ
	goto et
eu:
	rS = m.G1
	if rS == 2 {
		goto g2
	}
	du = a5
	fg = dt
	fh = 1
g3:
	r0 = m.G1
	r1 = m.G1
	if r1 == 2 {
		goto g4
	}
	iO = 0
g5:
	if base.B2i32(r0 == 0)|base.B2i32(iO == 0) != 0 {
		goto g6
	}
	iQ = du
g7:
	sa = m.G1
	if sa == 0 {
		goto g8
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	sk = m.G1
	if sk == 1 {
		v = dt
		w = i
		x = aI
		y = e
		z = d
		A = bm
		B = P
		C = at
		D = n
		E = a5
		F = f
		G = g
		H = s
		I = t
		J = 9
		goto b
	}
	bn = iR
	goto ev
g2:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 12
	rW = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(rW)))
	rX = *(*int32)(unsafe.Add(a, uint32(ff)))
	rY = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	du = rX
	fg = rY
	fh = rZ
	goto g3
g9:
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = iP
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 4
	sg = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = du
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = fg
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = fh
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 12
	iR = 0
	goto B
g4:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 4
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	iO = r7
	goto g5
g6:
	iP = 0
	m.StepsLeft = c - 1
	r8 = Fn4504(m, du, fg, fh, iP)
	a = m.M
	c = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		goto g9
	}
	iQ = r8
	goto g7
g8:
	iR = iQ
	goto B
ew:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bn
	iS = 0
	iT = base.B2i32(aI == iS)
	if iT == iS {
		goto ha
	}
	iX = at
	iY = iT
hb:
	iZ = bn + bm
	sn = 0
	*(*uint8)(unsafe.Add(a, uint32(iZ))) = uint8(sn)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bm
	i0 = iZ
	i1 = iX
	i2 = iY
	goto ex
ha:
	iU = -1
	if uint32(at+a5) < uint32(e) {
		goto hc
	}
	iV = e - a5
hd:
	if uint32(e) < uint32(a5) {
		goto he
	}
	b6 = iV
hf:
	sm = base.B2i32(b6 == -1)
	if b6 == -1 {
		goto hg
	}
	iW = b6 + bn
hh:
	base.MemoryCopy(m, bn+at, iW, aI)
	iX = b6
	iY = sm
	goto hb
hc:
	iV = iU
	goto hd
he:
	b6 = iU
	goto hf
hg:
	iW = e
	goto hh
ey:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	sp = base.B2i32(V == P)
	if V == P {
		cm = dv
		cn = V
		co = dw
		cp = sp
		cq = b7
		cr = b8
		cs = bo
		ct = a6
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ca = P - V
	sq = base.B2i32(ca^2147483647 < b9)
	if ca^2147483647 < b9 {
		dM = sq
		dN = V
		dO = b9
		dP = ca
		dQ = b7
		dR = b8
		dS = bo
		dT = a6
		goto eW
	}
	sr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i3 = b9 + ca
	dx = i3 + 1
	bp = b9
	cb = ca
	a7 = i3
	aK = sr
	goto ez
eA:
	st = m.G1
	if st == 2 {
		goto hi
	}
	dy = aK
	fl = dx
	fm = 1
hj:
	sB = m.G1
	sC = m.G1
	if sC == 2 {
		goto hk
	}
	i4 = 0
hl:
	if base.B2i32(sB == 0)|base.B2i32(i4 == 0) != 0 {
		goto hm
	}
	i6 = dy
hn:
	sL = m.G1
	if sL == 0 {
		goto ho
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sV = m.G1
	if sV == 1 {
		v = dx
		w = V
		x = bp
		y = cb
		z = d
		A = a7
		B = P
		C = aK
		D = bo
		E = a6
		F = f
		G = g
		H = s
		I = t
		J = 10
		goto b
	}
	a8 = i7
	goto eB
hi:
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw - 12
	sx = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(sx)))
	sy = *(*int32)(unsafe.Add(a, uint32(fk)))
	sz = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	sA = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	dy = sy
	fl = sz
	fm = sA
	goto hj
hp:
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = i5
	sO = m.G2
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sQ + 4
	sR = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = dy
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(fn)+8)) = fm
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU + 12
	i7 = 0
	goto C
hk:
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF - 4
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	i4 = sI
	goto hl
hm:
	i5 = 0
	m.StepsLeft = c - 1
	sJ = Fn4504(m, dy, fl, fm, i5)
	a = m.M
	c = m.StepsLeft
	sK = m.G1
	if sK == 1 {
		goto hp
	}
	i6 = sJ
	goto hn
ho:
	i7 = i6
	goto C
eC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	i8 = 0
	i9 = base.B2i32(cb == i8)
	if i9 == i8 {
		goto hq
	}
	jd = V
	je = bp
	jf = i9
hr:
	jg = a8 + a7
	sY = 0
	*(*uint8)(unsafe.Add(a, uint32(jg))) = uint8(sY)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	cm = a8
	cn = jd
	co = je
	cp = jg
	cq = a7
	cr = aK
	cs = jf
	ct = a6
	goto f
hq:
	ja = -1
	if uint32(bp+aK) < uint32(V) {
		goto hs
	}
	jb = V - aK
ht:
	if uint32(V) < uint32(aK) {
		goto hu
	}
	dz = jb
hv:
	jc = a8 + dz
	sX = base.B2i32(dz == -1)
	if dz == -1 {
		goto hw
	}
	fo = jc
hx:
	base.MemoryCopy(m, a8+bp, fo, cb)
	jd = fo
	je = sX
	jf = jc
	goto hr
hs:
	jb = ja
	goto ht
hu:
	dz = ja
	goto hv
hw:
	fo = V
	goto hx
eE:
	jp = jj
	goto eF
eG:
	dA = Z
	goto eH
eI:
	if dA != 0 {
		dH = dA
		fC = Q
		fD = l
		cf = Y
		cg = N
		ch = R
		ci = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jr = Q - l
	cc = base.B2i32(jq <= jr^2147483647)
	aL = jr
	aw = jq
	goto eJ
eK:
	js = s2
	goto eL
eM:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(p == 11) != 0 {
		goto hy
	}
hz:
	tT = m.G1
	if tT == 0 {
		dH = cc
		fC = aL
		fD = l
		cf = aw
		cg = N
		ch = R
		ci = S
		goto r
	}
	goto eN
hy:
	aM = 0
	s4 = m.G1
	if s4 == 2 {
		goto hA
	}
	ad = f
	cd = aM
	fp = 16861403
	dB = aM
	fq = aM
	jt = aM
	ju = aM
	jv = aM
	fr = aM
hB:
	ti = m.G1
	if ti == 2 {
		goto hC
	}
	fs = aM
hD:
	tp = m.G1
	if tp == 0 {
		goto hE
	}
	dC = cd
	dD = jt
	ft = ju
	fu = jv
hF:
	tw = m.G1
	jz = 0
	if base.B2i32(tw == jz)|base.B2i32(fs == jz) != 0 {
		goto hG
	}
	jA = dC
hH:
	tz = m.G1
	if tz == 0 {
		goto hI
	}
	dE = ad
	fv = jA
	fw = fq
	fx = fr
hJ:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(fs == 1) != 0 {
		goto hK
	}
	jE = dE
hL:
	tI = m.G1
	if tI == 0 {
		goto hM
	}
D:
	tS = m.G1
	if tS == 1 {
		v = cc
		w = aL
		x = h
		y = l
		z = d
		A = aw
		B = P
		C = N
		D = R
		E = S
		F = f
		G = g
		H = s
		I = t
		J = 11
		goto b
	}
	goto hz
hA:
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 - 36
	s8 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(s8)))
	s9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ta = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	tb = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	tc = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	td = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	te = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	tf = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	tg = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	th = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ad = s9
	cd = th
	fp = ta
	dB = tb
	fq = tc
	jt = td
	ju = te
	jv = tf
	fr = tg
	goto hB
E:
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = jJ
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN + 4
	tO = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = jF
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = jG
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = jH
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = dD
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = ft
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = fu
	*(*int32)(unsafe.Add(a, uint32(ay)+32)) = jI
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR + 36
	goto D
hC:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 4
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	fs = to
	goto hD
hE:
	tq = m.G0
	jw = tq - 16
	m.G0 = jw
	if cd != 0 {
		goto hN
	}
	ts = *(*int32)(unsafe.Add(a, uint32(ad+40)))
	tt = *(*int32)(unsafe.Add(a, uint32(ad+36)))
	jx = ts - tt
	jy = ad + 144
hO:
	tu = *(*int32)(unsafe.Add(a, uint32(jy)))
	tv = *(*int32)(unsafe.Add(a, uint32(ad+180)))
	dC = tv
	dD = jw
	ft = jx
	fu = tu
	goto hF
hN:
	tr = *(*int32)(unsafe.Add(a, uint32(cd+12)))
	jx = tr
	jy = cd + 8
	goto hO
hG:
	m.StepsLeft = c - 1
	tx = Fn4924(m, dC)
	a = m.M
	c = m.StepsLeft
	ty = m.G1
	if ty == 1 {
		jF = ad
		jG = dC
		jH = fq
		jI = fr
		jJ = 0
		goto E
	}
	jA = tx
	goto hH
hI:
	jB = ad + 240
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(jB))))
	tB = tA | 4096
	*(*uint16)(unsafe.Add(a, uint32(jB))) = uint16(tB)
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = dB
	jC = ad + 260
	tC = *(*int32)(unsafe.Add(a, uint32(jC)))
	tD = *(*int32)(unsafe.Add(a, uint32(ad+152)))
	tE = *(*int32)(unsafe.Add(a, uint32(ad+156)))
	dE = tE
	fv = jC
	fw = tC
	fx = tD
	goto hJ
hK:
	m.StepsLeft = c - 1
	tG = Fn3886(m, fw, fx, fu, ft, dE, fp, dB)
	a = m.M
	c = m.StepsLeft
	jD = 1
	tH = m.G1
	if tH == jD {
		jF = dE
		jG = fv
		jH = fw
		jI = fx
		jJ = jD
		goto E
	}
	jE = tG
	goto hL
hM:
	*(*int32)(unsafe.Add(a, uint32(fv))) = jE
	m.G0 = dD + 16
	goto D
eO:
	jK = aL + aw
	tV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = jK
	dF = jK + 1
	a9 = tV
	goto eP
eQ:
	tX = m.G1
	if tX == 2 {
		goto hP
	}
	dG = a9
	fz = dF
	fA = 1
hQ:
	t5 = m.G1
	t6 = m.G1
	if t6 == 2 {
		goto hR
	}
	jL = 0
hS:
	if base.B2i32(t5 == 0)|base.B2i32(jL == 0) != 0 {
		goto hT
	}
	jN = dG
hU:
	uf = m.G1
	if uf == 0 {
		goto hV
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	up = m.G1
	if up == 1 {
		v = bq
		w = aL
		x = h
		y = l
		z = d
		A = aw
		B = P
		C = N
		D = dF
		E = a9
		F = f
		G = g
		H = s
		I = t
		J = 12
		goto b
	}
	br = jO
	goto eR
hP:
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 - 12
	t1 = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(t1)))
	t2 = *(*int32)(unsafe.Add(a, uint32(fy)))
	t3 = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	t4 = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	dG = t2
	fz = t3
	fA = t4
	goto hQ
hW:
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = jM
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk + 4
	ul = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = dG
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = fz
	*(*int32)(unsafe.Add(a, uint32(fB)+8)) = fA
	um = m.G2
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(um))) = uo + 12
	jO = 0
	goto F
hR:
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 - 4
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	jL = uc
	goto hS
hT:
	jM = 0
	m.StepsLeft = c - 1
	ud = Fn4504(m, dG, fz, fA, jM)
	a = m.M
	c = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		goto hW
	}
	jN = ud
	goto hU
hV:
	jO = jN
	goto F
eS:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = br
	jP = 0
	jQ = base.B2i32(aL == jP)
	if jQ == jP {
		goto hX
	}
	jU = aw
	jV = jQ
hY:
	jW = bq + br
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(jW))) = uint8(us)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	jX = jW
	jY = jU
	jZ = jV
	goto eT
hX:
	jR = -1
	if uint32(aw+a9) < uint32(l) {
		goto hZ
	}
	jS = l - a9
h0:
	if uint32(l) < uint32(a9) {
		goto h1
	}
	ce = jS
h2:
	ur = base.B2i32(ce == -1)
	if ce == -1 {
		goto h3
	}
	jT = br + ce
h4:
	base.MemoryCopy(m, aw+br, jT, aL)
	jU = ce
	jV = ur
	goto hY
hZ:
	jS = jR
	goto h0
h1:
	ce = jR
	goto h2
h3:
	jT = l
	goto h4
eU:
	if h&3 == 0 {
		bs = h
		goto h
	}
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uu == 0 {
		goto h5
	}
	dI = h + 1
	if dI&3 == 0 {
		bs = dI
		goto h
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if uv == 0 {
		cj = dI
		goto i
	}
	dJ = h + 2
	if dJ&3 == 0 {
		bs = dJ
		goto h
	}
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if uw == 0 {
		cj = dJ
		goto i
	}
	j0 = 3
	dK = h + j0
	if dK&j0 == 0 {
		bs = dK
		goto h
	}
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if ux == 0 {
		cj = dK
		goto i
	}
	fE = h + 4
	if fE&3 != 0 {
		cj = fE
		goto i
	}
	bs = fE
h:
	j1 = bs - 5
	j2 = bs - 4
h6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j3 = 4
	j4 = j1 + j3
	fF = j2 + j3
	j5 = *(*int32)(unsafe.Add(a, uint32(fF)))
	j6 = -2139062144
	if (16843008-j5|j5)&j6 == j6 {
		j1 = j4
		j2 = fF
		goto h6
	}
	j7 = j4
	fG = fF
h7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j8 = 1
	j9 = j7 + j8
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if uy != 0 {
		j7 = j9
		fG = fG + j8
		goto h7
	}
	cj = j9
i:
	aN = cj - h
h8:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = fH
	uz = base.B2i32(aN == fH)
	if aN == fH {
		cm = dH
		cn = uz
		co = h
		cp = aN
		cq = cf
		cr = cg
		cs = ch
		ct = ci
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ka = base.B2i32(dL <= aN^2147483647)
	if dL <= aN^2147483647 {
		kv = ka
		ba = dL
		bb = h
		bt = aN
		kw = cf
		kx = cg
		fR = ch
		fS = ci
		goto eZ
	}
	kb = ka
	kc = dL
	kd = aN
	goto eV
h5:
	aN = 0
	goto h8
eX:
	aO = 0
	uB = m.G1
	if uB == 2 {
		goto h9
	}
	ae = f
	ck = aO
	fI = 16861403
	dU = aO
	fJ = aO
	ke = aO
	kf = aO
	kg = aO
	fK = aO
ia:
	uP = m.G1
	if uP == 2 {
		goto ib
	}
	fL = aO
ic:
	uW = m.G1
	if uW == 0 {
		goto id
	}
	dV = ck
	dW = ke
	fM = kf
	fN = kg
ie:
	u3 = m.G1
	kk = 0
	if base.B2i32(u3 == kk)|base.B2i32(fL == kk) != 0 {
		goto ig
	}
	kl = dV
ih:
	u6 = m.G1
	if u6 == 0 {
		goto ii
	}
	dX = ae
	fO = kl
	fP = fJ
	fQ = fK
ij:
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(fL == 1) != 0 {
		goto ik
	}
	kp = dX
il:
	vf = m.G1
	if vf == 0 {
		goto im
	}
G:
	vp = m.G1
	if vp == 1 {
		v = dM
		w = dN
		x = dO
		y = dP
		z = d
		A = dQ
		B = P
		C = dR
		D = dS
		E = dT
		F = f
		G = g
		H = s
		I = t
		J = 13
		goto b
	}
	goto eY
h9:
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE - 36
	uF = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(uF)))
	uG = *(*int32)(unsafe.Add(a, uint32(az)))
	uH = *(*int32)(unsafe.Add(a, uint32(az)+8))
	uI = *(*int32)(unsafe.Add(a, uint32(az)+12))
	uJ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	uK = *(*int32)(unsafe.Add(a, uint32(az)+20))
	uL = *(*int32)(unsafe.Add(a, uint32(az)+24))
	uM = *(*int32)(unsafe.Add(a, uint32(az)+28))
	uN = *(*int32)(unsafe.Add(a, uint32(az)+32))
	uO = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ae = uG
	ck = uO
	fI = uH
	dU = uI
	fJ = uJ
	ke = uK
	kf = uL
	kg = uM
	fK = uN
	goto ia
H:
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = ku
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk + 4
	vl = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = kq
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = kr
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = fI
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = ks
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = fM
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = fN
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = kt
	vm = m.G2
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vo + 36
	goto G
ib:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 4
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	fL = uV
	goto ic
id:
	uX = m.G0
	kh = uX - 16
	m.G0 = kh
	if ck != 0 {
		goto in
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(ae+40)))
	u0 = *(*int32)(unsafe.Add(a, uint32(ae+36)))
	ki = uZ - u0
	kj = ae + 144
io:
	u1 = *(*int32)(unsafe.Add(a, uint32(kj)))
	u2 = *(*int32)(unsafe.Add(a, uint32(ae+180)))
	dV = u2
	dW = kh
	fM = ki
	fN = u1
	goto ie
in:
	uY = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	ki = uY
	kj = ck + 8
	goto io
ig:
	m.StepsLeft = c - 1
	u4 = Fn4924(m, dV)
	a = m.M
	c = m.StepsLeft
	u5 = m.G1
	if u5 == 1 {
		kq = ae
		kr = dV
		ks = fJ
		kt = fK
		ku = 0
		goto H
	}
	kl = u4
	goto ih
ii:
	km = ae + 240
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(km))))
	u8 = u7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(km))) = uint16(u8)
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = dU
	kn = ae + 260
	u9 = *(*int32)(unsafe.Add(a, uint32(kn)))
	va = *(*int32)(unsafe.Add(a, uint32(ae+152)))
	vb = *(*int32)(unsafe.Add(a, uint32(ae+156)))
	dX = vb
	fO = kn
	fP = u9
	fQ = va
	goto ij
ik:
	m.StepsLeft = c - 1
	vd = Fn3886(m, fP, fQ, fN, fM, dX, fI, dU)
	a = m.M
	c = m.StepsLeft
	ko = 1
	ve = m.G1
	if ve == ko {
		kq = dX
		kr = fO
		ks = fP
		kt = fQ
		ku = ko
		goto H
	}
	kp = vd
	goto il
im:
	*(*int32)(unsafe.Add(a, uint32(fO))) = kp
	m.G0 = dW + 16
	goto G
e0:
	vs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ky = ba + bt
	dY = ky + 1
	cl = ky
	bc = vs
	goto e1
e2:
	vu = m.G1
	if vu == 2 {
		goto ip
	}
	dZ = bc
	fU = dY
	fV = 1
iq:
	vC = m.G1
	vD = m.G1
	if vD == 2 {
		goto ir
	}
	kz = 0
is:
	if base.B2i32(vC == 0)|base.B2i32(kz == 0) != 0 {
		goto it
	}
	kB = dZ
iu:
	vM = m.G1
	if vM == 0 {
		goto iv
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	vW = m.G1
	if vW == 1 {
		v = dY
		w = ba
		x = bb
		y = bt
		z = d
		A = cl
		B = P
		C = bc
		D = fR
		E = fS
		F = f
		G = g
		H = s
		I = t
		J = 14
		goto b
	}
	bu = kC
	goto e3
ip:
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx - 12
	vy = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(vy)))
	vz = *(*int32)(unsafe.Add(a, uint32(fT)))
	vA = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	dZ = vz
	fU = vA
	fV = vB
	goto iq
iw:
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = kA
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR + 4
	vS = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = dZ
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = fV
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV + 12
	kC = 0
	goto I
ir:
	vE = m.G2
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vG - 4
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	kz = vJ
	goto is
it:
	kA = 0
	m.StepsLeft = c - 1
	vK = Fn4504(m, dZ, fU, fV, kA)
	a = m.M
	c = m.StepsLeft
	vL = m.G1
	if vL == 1 {
		goto iw
	}
	kB = vK
	goto iu
iv:
	kC = kB
	goto I
e4:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bu
	kD = 0
	kE = base.B2i32(bt == kD)
	if kE == kD {
		goto ix
	}
	kI = ba
	kJ = kE
iy:
	kK = bu + cl
	vY = 0
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(vY)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cl
	kL = kI
	kM = kK
	kN = kJ
	goto e5
ix:
	kF = -1
	if uint32(ba+bc) < uint32(bb) {
		goto iz
	}
	kG = bb - bc
iA:
	if uint32(bb) < uint32(bc) {
		goto iB
	}
	fX = kG
iC:
	kH = bu + fX
	if fX == -1 {
		goto iD
	}
	fY = kH
iE:
	base.MemoryCopy(m, bu+ba, fY, bt)
	kI = fY
	kJ = kH
	goto iy
iz:
	kG = kF
	goto iA
iB:
	fX = kF
	goto iC
iD:
	fY = bb
	goto iE
e6:
	kO = cp
	goto e7
e9:
	kX = kQ
	goto fa
fb:
	kY = base.B2i32(uint32(aP) < uint32(g))
	if uint32(aP) < uint32(g) {
		bT = cu
		U = aP
		en = d0
		X = af
		aY = bv
		eo = kY
		aZ = cv
		aD = cw
		a0 = cx
		goto dE
	}
	kZ = kY
	goto fc
fd:
	if uint32(aP) <= uint32(af) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k1 = aP - af
	d1 = base.B2i32(k0 <= k1^2147483647)
	bw = k1
	bx = k0
	goto fe
ff:
	k2 = v3
	goto fg
fh:
	v4 = m.G1
	if base.B2i32(v4 == 0)|base.B2i32(p == 15) != 0 {
		goto iF
	}
iG:
	wU = m.G1
	if wU == 0 {
		goto g
	}
	goto fi
iF:
	aQ = 0
	v5 = m.G1
	if v5 == 2 {
		goto iH
	}
	ag = f
	cy = aQ
	f0 = 16861403
	d2 = aQ
	f1 = aQ
	k3 = aQ
	k4 = aQ
	k5 = aQ
	f2 = aQ
iI:
	wj = m.G1
	if wj == 2 {
		goto iJ
	}
	f3 = aQ
iK:
	wq = m.G1
	if wq == 0 {
		goto iL
	}
	d3 = cy
	d4 = k3
	f4 = k4
	f5 = k5
iM:
	wx = m.G1
	k9 = 0
	if base.B2i32(wx == k9)|base.B2i32(f3 == k9) != 0 {
		goto iN
	}
	la = d3
iO:
	wA = m.G1
	if wA == 0 {
		goto iP
	}
	d5 = ag
	f6 = la
	f7 = f1
	f8 = f2
iQ:
	wG = m.G1
	if base.B2i32(wG == 0)|base.B2i32(f3 == 1) != 0 {
		goto iR
	}
	le = d5
iS:
	wJ = m.G1
	if wJ == 0 {
		goto iT
	}
J:
	wT = m.G1
	if wT == 1 {
		v = cu
		w = d1
		x = bw
		y = af
		z = d
		A = bv
		B = bx
		C = cv
		D = cw
		E = cx
		F = f
		G = g
		H = s
		I = t
		J = 15
		goto b
	}
	goto iG
iH:
	v6 = m.G2
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = v8 - 36
	v9 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(v9)))
	wa = *(*int32)(unsafe.Add(a, uint32(aB)))
	wb = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	wc = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	wd = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	we = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	wf = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	wg = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	wh = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	wi = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ag = wa
	cy = wi
	f0 = wb
	d2 = wc
	f1 = wd
	k3 = we
	k4 = wf
	k5 = wg
	f2 = wh
	goto iI
K:
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = lj
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 4
	wP = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = lf
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = lg
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = f0
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = d2
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = lh
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = f4
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = f5
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = li
	wQ = m.G2
	wR = m.G2
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = wS + 36
	goto J
iJ:
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm - 4
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	f3 = wp
	goto iK
iL:
	wr = m.G0
	k6 = wr - 16
	m.G0 = k6
	if cy != 0 {
		goto iU
	}
	wt = *(*int32)(unsafe.Add(a, uint32(ag+40)))
	wu = *(*int32)(unsafe.Add(a, uint32(ag+36)))
	k7 = wt - wu
	k8 = ag + 144
iV:
	wv = *(*int32)(unsafe.Add(a, uint32(k8)))
	ww = *(*int32)(unsafe.Add(a, uint32(ag+180)))
	d3 = ww
	d4 = k6
	f4 = k7
	f5 = wv
	goto iM
iU:
	ws = *(*int32)(unsafe.Add(a, uint32(cy+12)))
	k7 = ws
	k8 = cy + 8
	goto iV
iN:
	m.StepsLeft = c - 1
	wy = Fn4924(m, d3)
	a = m.M
	c = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		lf = ag
		lg = d3
		lh = f1
		li = f2
		lj = 0
		goto K
	}
	la = wy
	goto iO
iP:
	lb = ag + 240
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(lb))))
	wC = wB | 4096
	*(*uint16)(unsafe.Add(a, uint32(lb))) = uint16(wC)
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = d2
	lc = ag + 260
	wD = *(*int32)(unsafe.Add(a, uint32(lc)))
	wE = *(*int32)(unsafe.Add(a, uint32(ag+152)))
	wF = *(*int32)(unsafe.Add(a, uint32(ag+156)))
	d5 = wF
	f6 = lc
	f7 = wD
	f8 = wE
	goto iQ
iR:
	m.StepsLeft = c - 1
	wH = Fn3886(m, f7, f8, f5, f4, d5, f0, d2)
	a = m.M
	c = m.StepsLeft
	ld = 1
	wI = m.G1
	if wI == ld {
		lf = d5
		lg = f6
		lh = f7
		li = f8
		lj = ld
		goto K
	}
	le = wH
	goto iS
iT:
	*(*int32)(unsafe.Add(a, uint32(f6))) = le
	m.G0 = d4 + 16
	goto J
fj:
	lk = bw + bx
	wW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = wW
	cz = lk
	f9 = lk + 1
	goto fk
fl:
	wY = m.G1
	if wY == 2 {
		goto iW
	}
	d6 = by
	gb = f9
	gc = 1
iX:
	w6 = m.G1
	w7 = m.G1
	if w7 == 2 {
		goto iY
	}
	ll = 0
iZ:
	if base.B2i32(w6 == 0)|base.B2i32(ll == 0) != 0 {
		goto i0
	}
	ln = d6
i1:
	xg = m.G1
	if xg == 0 {
		goto i2
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	xq = m.G1
	if xq == 1 {
		v = by
		w = cz
		x = bw
		y = af
		z = d
		A = bv
		B = bx
		C = cv
		D = cw
		E = cx
		F = f9
		G = g
		H = s
		I = t
		J = 16
		goto b
	}
	cA = lo
	goto fm
iW:
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 - 12
	w2 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(w2)))
	w3 = *(*int32)(unsafe.Add(a, uint32(ga)))
	w4 = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	w5 = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	d6 = w3
	gb = w4
	gc = w5
	goto iX
i3:
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = lm
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl + 4
	xm = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = d6
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = gb
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = gc
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp + 12
	lo = 0
	goto L
iY:
	w8 = m.G2
	w9 = m.G2
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(w8))) = xa - 4
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	ll = xd
	goto iZ
i0:
	lm = 0
	m.StepsLeft = c - 1
	xe = Fn4504(m, d6, gb, gc, lm)
	a = m.M
	c = m.StepsLeft
	xf = m.G1
	if xf == 1 {
		goto i3
	}
	ln = xe
	goto i1
i2:
	lo = ln
	goto L
fn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cA
	if bw != 0 {
		goto i4
	}
i5:
	xs = 0
	*(*uint8)(unsafe.Add(a, uint32(cz+cA))) = uint8(xs)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cz
	goto g
i4:
	lp = -1
	if uint32(by+bx) < uint32(af) {
		goto i6
	}
	lq = af - by
i7:
	if uint32(af) < uint32(by) {
		goto i8
	}
	ge = lq
i9:
	if ge == -1 {
		goto ja
	}
	lr = cA + ge
jb:
	base.MemoryCopy(m, cA+bx, lr, bw)
	goto i5
i6:
	lq = lp
	goto i7
i8:
	ge = lp
	goto i9
ja:
	lr = af
	goto jb
fo:
	m.G0 = aX + 16
	ls = d
	goto s
dk:
	lt = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	ya = *(*int64)(unsafe.Add(a, uint32(K)))
	yb = *(*int64)(unsafe.Add(a, uint32(K)+12))
	yc = *(*int64)(unsafe.Add(a, uint32(K)+20))
	*(*int64)(unsafe.Add(a, uint32(r+40))) = yc
	*(*int64)(unsafe.Add(a, uint32(r+32))) = yb
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = lt
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = ya
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = an
	d7 = r + 16
	bd = lt
	goto dl
dm:
	m.StepsLeft = c - 1
	Fn6095(m, T, 17004418, d7)
	a = m.M
	c = m.StepsLeft
	xG = m.G1
	if xG == 1 {
		bz = T
		bA = d7
		bB = aR
		bC = an
		bD = bd
		bE = ao
		bF = r
		bG = K
		bH = aU
		bI = aV
		bJ = 4
		goto d
	}
	goto dn
do:
	xI = m.G0
	gf = xI - 16
	m.G0 = gf
	if bd == 0 {
		goto l
	}
	xJ = *(*int32)(unsafe.Add(a, _consts[36]))
	if xJ != 0 {
		goto jc
	}
	m.StepsLeft = c - 1
	Fn9752(m, bd)
	a = m.M
	c = m.StepsLeft
l:
	m.G0 = gf + 16
	xO = m.G0
	gi = xO - 16
	m.G0 = gi
	if aR == 0 {
		goto m
	}
	xP = *(*int32)(unsafe.Add(a, _consts[36]))
	if xP != 0 {
		goto jd
	}
	m.StepsLeft = c - 1
	Fn9752(m, aR)
	a = m.M
	c = m.StepsLeft
m:
	m.G0 = gi + 16
	goto dp
jc:
	lu = *(*int32)(unsafe.Add(a, _consts[37]))
	if lu == 0 {
		goto je
	}
	cB = lu
jf:
	if cB == 0 {
		d8 = cB
		goto j
	}
	xL = *(*int32)(unsafe.Add(a, _consts[38]))
	if xL != 0 {
		d8 = cB
		goto j
	}
	xM = *(*int32)(unsafe.Add(a, uint32(cB+328)))
	m.StepsLeft = c - 1
	Fn4431(m, xM, bd)
	a = m.M
	c = m.StepsLeft
	goto l
j:
	m.StepsLeft = c - 1
	xN = Fn4342(m, d8)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4431(m, xN, bd)
	a = m.M
	c = m.StepsLeft
	goto l
je:
	gg = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = gg
	gh = 0
	if gg == gh {
		d8 = gh
		goto j
	}
	lv = *(*int32)(unsafe.Add(a, uint32(gg+28)))
	if lv == 0 {
		d8 = gh
		goto j
	}
	xK = *(*int32)(unsafe.Add(a, uint32(lv+12)))
	cB = xK
	goto jf
jd:
	lw = *(*int32)(unsafe.Add(a, _consts[37]))
	if lw == 0 {
		goto jg
	}
	cC = lw
jh:
	if cC == 0 {
		d9 = cC
		goto k
	}
	xR = *(*int32)(unsafe.Add(a, _consts[38]))
	if xR != 0 {
		d9 = cC
		goto k
	}
	xS = *(*int32)(unsafe.Add(a, uint32(cC+328)))
	m.StepsLeft = c - 1
	Fn4431(m, xS, aR)
	a = m.M
	c = m.StepsLeft
	goto m
k:
	m.StepsLeft = c - 1
	xT = Fn4342(m, d9)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4431(m, xT, aR)
	a = m.M
	c = m.StepsLeft
	goto m
jg:
	gj = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(gi)+12)) = gj
	gk = 0
	if gj == gk {
		d9 = gk
		goto k
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gj+28)))
	if lx == 0 {
		d9 = gk
		goto k
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(lx+12)))
	cC = xQ
	goto jh
au:
	m.G0 = r - -64
	m.StepsLeft = c
	return
aw:
	*(*int32)(unsafe.Add(a, uint32(ea)+48)) = gl
	gm = ea + 48
	goto ax
ay:
	m.StepsLeft = c - 1
	Fn3907(m, 16904790, gm)
	a = m.M
	c = m.StepsLeft
	xX = m.G1
	if xX == 1 {
		bz = gm
		bA = lB
		bB = lC
		bC = lD
		bD = gl
		bE = lE
		bF = ea
		bG = lF
		bH = lG
		bI = lH
		bJ = 5
		goto d
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, vI, vJ, vK, vL, vM, Z, vN, vO, vP, vQ, vR, vS, vT, vU, vV int32
	var vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb int32
	var wc, bo, dt, ba, o1, k6, aA, o2, k7, ac, Y, ad, S, o3, k8, du int32
	var ae, af, dv, V, W, o4, X, o, aU, k, l, wd, we, wf, wg, wh int32
	var wi, wj, j, wk, wl, k9, o5, wm, la, o6, wn, wo, o7, e3, U, e4 int32
	var h, wp, o8, wq, bN, e5, o9, pa, wr, e6, dw, cN, lb, pb, pc, e7 int32
	var bB, aV, aW, aX, aY, aP, ws, wt, pd, wu, wv, pe, aN, ww, lc, pf int32
	var pg, wx, wy, cO, bp, wz, wA, ld, wB, wC, wD, wE, wF, ph, wG, wH int32
	var e8, pi, wI, wJ, wK, wL, wM, wN, wO, pj, wP, wQ, le, wR, pk, wS int32
	var wT, pl, wU, wV, wW, wX, wY, wZ, w0, pm, w1, w2, w3, pn, po, w4 int32
	var lf, w5, ck, w6, w7, e9, w8, w9, xa, dx, xb, xc, cl, pp, xd, xe int32
	var xf, lg, xg, dy, xh, xi, pq, xj, xk, lh, xl, dz, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, xm, xn, xo, fj, fk, c, dA, ak, av, aw, f int32
	var aa, e, xp, xq, pr, ps, fl, bh, xr, pt, xs, xt, xu, pu, fm, xv int32
	var pv, pw, xw, xx, li, fn, bi, p, xy, fo, xz, px, py, pz, pA, lj int32
	var xA, lk, xB, xC, xD, xE, xF, cP, xG, xH, xI, xJ, xK, xL, fp, fq int32
	var ll, fr, lm, pB, xM, dB, xN, xO, xP, xQ, xR, xS, xT, ln, xU, pC int32
	var lo, xV, xW, bq, xX, xY, pD, dC, xZ, lp, lq, pE, x0, lr, pF, x1 int32
	var pG, x2, x3, pH, pI, pJ, pK, x4, x5, x6, x7, x8, x9, cQ, ya, yb int32
	var yc, pL, yd, cR, ye, pM, ls, lt, yf, lu, yg, yh, yi, yj, yk, cS int32
	var yl, ym, yn, yo, yp, yq, fs, ft, lv, fu, lw, pN, yr, dD, ys, yt int32
	var yu, yv, yw, yx, yy, lx, yz, pO, ly, yA, yB, br, yC, yD, pP, dE int32
	var yE, lz, lA, pQ, yF, lB, pR, yG, pS, yH, yI, pT, pU, pV, pW, yJ int32
	var yK, yL, yM, yN, yO, cT, yP, yQ, yR, pX, yS, dF, yT, yU, pY, pZ int32
	var p0, p1, p2, lC, lD, yV, yW, yX, p3, p4, yY, p5, dG, yZ, fv, dH int32
	var cm, y0, p6, p7, p8, lE, fw, y1, lF, y2, y3, y4, y5, y6, cU, y7 int32
	var y8, y9, za, zb, zc, fx, fy, lG, fz, lH, p9, zd, dI, ze, zf, zg int32
	var zh, zi, zj, zk, lI, zl, qa, lJ, zm, zn, bs, zo, zp, qb, dJ, zq int32
	var lK, lL, qc, zr, lM, qd, zs, qe, zt, zu, qf, qg, qh, qi, zv, zw int32
	var zx, zy, zz, zA, cV, zB, zC, zD, qj, zE, dK, zF, zG, fA, zH, zI int32
	var zJ, fB, fC, zK, qk, zL, dL, bO, ah, zM, ql, fD, bC, zN, qm, zO int32
	var lN, zP, zQ, zR, zS, zT, qn, zU, zV, dM, qo, zW, zX, zY, zZ, z0 int32
	var z1, z2, qp, z3, qq, qr, fE, z4, lO, qs, z5, z6, qt, z7, fF, z8 int32
	var qu, qv, z9, Aa, qw, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, qx, Aj, Ak int32
	var Al, qy, Am, qz, An, Ao, bP, fG, Ap, Aq, Ar, fH, As, dN, qA, cW int32
	var At, fI, Au, qB, qC, fJ, fK, Av, qD, Aw, Ax, Ay, qE, fL, Az, qF int32
	var qG, qH, AA, AB, lP, AC, AD, AE, qI, fM, fN, fO, AF, AG, AH, lQ int32
	var AI, AJ, qJ, qK, qL, fP, cX, AK, qM, lR, AL, qN, AM, AN, qO, AO int32
	var qP, fQ, fR, bQ, aQ, ax, AP, lS, fS, qQ, qR, AQ, lT, qS, qT, cn int32
	var co, bj, d, bk, g, i, n, AR, fT, AS, qU, AT, cY, AU, AV, AW int32
	var AX, AY, dO, AZ, A0, A1, A2, A3, qV, qW, qX, lU, fU, A4, A5, A6 int32
	var A7, A8, A9, Ba, fV, Bb, Bc, qY, Bd, Be, dP, fW, fX, Bf, qZ, Bg int32
	var q0, Bh, Bi, lV, Bj, fY, Bk, q1, fZ, Bl, Bm, q2, Bn, dQ, Bo, q3 int32
	var q4, lW, lX, Bp, Bq, Br, q5, Bs, q6, Bt, lY, lZ, l3, l4, Bu, Bv int32
	var Bw, Bx, By, Bz, dR, BA, BB, BC, q7, BD, q8, BE, BF, q9, dS, an int32
	var BG, dT, BH, ra, rb, f0, f1, BI, rc, BJ, BK, BL, rd, f2, BM, re int32
	var rf, BN, BO, l5, BP, BQ, BR, rg, f3, f4, f5, BS, BT, BU, l6, BV int32
	var BW, rh, ri, rj, dU, cZ, BX, l7, BY, BZ, l8, rk, rl, rm, rn, ro int32
	var bR, bS, bT, l9, bt, ma, rp, rq, bD, bb, bU, B0, rr, B1, mb, bE int32
	var c0, bV, B2, c1, rs, rt, f6, f7, ru, f8, B3, c2, B4, B5, B6, dV int32
	var B7, B8, B9, mc, Ca, rv, Cb, rw, rx, ry, Cc, rz, rA, cp, cq, dW int32
	var cr, cs, ct, cu, Cd, f9, rB, md, me, Ce, rC, rD, rE, rF, rG, rH int32
	var rI, rJ, rK, rL, bW, Cf, rM, rN, rO, rP, rQ, bF, bG, bH, ga, dX int32
	var mf, cv, bl, rR, bm, aZ, Cg, gb, Ch, Ci, Cj, a0, Ck, rS, mg, a1 int32
	var c3, Cl, bI, rT, rU, dY, mh, mi, Cm, Cn, c4, Co, Cp, Cq, dZ, Cr int32
	var Cs, Ct, mj, Cu, rV, Cv, rW, rX, Cw, rY, rZ, bX, bY, bZ, b0, c5 int32
	var b1, b2, Cx, r0, mk, Cy, gc, r1, bc, ml, ar, d0, r2, r3, b3, b4 int32
	var b5, b6, b7, Cz, r4, CA, CB, r5, CC, ao, as, gd, CD, r6, CE, c6 int32
	var CF, CG, CH, CI, CJ, d1, CK, CL, CM, CN, CO, r7, r8, r9, mm, ge int32
	var CP, CQ, CR, CS, CT, CU, CV, gf, CW, CX, sa, CY, CZ, d2, gg, gh int32
	var C0, sb, C1, sc, C2, C3, mn, C4, gi, C5, sd, gj, C6, C7, se, C8 int32
	var d3, C9, sf, sg, mo, mp, Da, Db, Dc, sh, Dd, si, De, mq, mr, ms int32
	var mt, Df, Dg, Dh, Di, Dj, Dk, d4, Dl, Dm, Dn, sj, Do, sk, Dp, Dq int32
	var sl, d5, aO, Dr, d6, Ds, sm, sn, gk, gl, Dt, so, Du, Dv, Dw, sp int32
	var gm, Dx, sq, sr, Dy, Dz, mu, DA, DB, DC, ss, gn, gp, gq, DD, DE int32
	var DF, mv, DG, DH, st, su, sv, c7, d7, DI, sw, mw, DJ, DK, DL, bd int32
	var DM, sx, sy, bn, bu, bv, b8, sz, cw, cx, sA, be, DN, gr, sB, a2 int32
	var mx, DO, DP, DQ, gs, DR, bw, DS, gt, b9, DT, DU, DV, ca, DW, DX int32
	var DY, my, DZ, sC, D0, D1, D2, mz, D3, sD, D4, c8, sE, sF, gu, sG int32
	var sH, sI, sJ, sK, c9, mA, gv, gw, gx, D5, sL, sM, mB, gy, d8, gz int32
	var gA, gB, D6, mC, mD, mE, cb, cc, bJ, cd, sN, ce, a3, cf, a4, a5 int32
	var a6, D7, gC, D8, sO, D9, sP, gD, mF, Ea, sQ, Eb, Ec, Ed, Ee, Ef int32
	var sR, Eg, Eh, gE, sS, Ei, Ej, Ek, El, Em, En, Eo, sT, Ep, Eq, mG int32
	var Er, sU, Es, Et, sV, Eu, Ev, Ew, Ex, Ey, Ez, EA, sW, EB, EC, ED int32
	var sX, EE, sY, EF, EG, sZ, d9, mH, a7, EH, ea, EI, s0, s1, gF, gG int32
	var EJ, s2, EK, EL, EM, s3, gH, EN, s4, s5, EO, EP, mI, EQ, ER, ES int32
	var s6, gI, gJ, gK, ET, EU, EV, mJ, EW, EX, s7, s8, s9, gL, cy, EY int32
	var ta, mK, EZ, tb, E0, E1, E2, E3, E4, tc, E5, E6, gM, td, E7, mL int32
	var E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, te, Fg, Fh, mM, Fi, tf, Fj, Fk int32
	var mN, Fl, Fm, Fn, Fo, Fp, Fq, tg, Fr, Fs, Ft, th, Fu, bK, Fv, ti int32
	var cg, ch, bx, mO, eb, mP, da, bL, Fw, Fx, Fy, by, Fz, FA, ec, FB int32
	var FC, FD, db, FE, FF, FG, cz, tj, gN, ed, gO, FH, mQ, tk, tl, tm int32
	var tn, to, tp, gP, gQ, gR, gS, gT, gU, FI, tq, gV, dc, ee, al, dd int32
	var ef, tr, eg, eh, ei, ej, ek, el, FJ, ts, em, gW, gX, FK, tt, FL int32
	var de, FM, FN, FO, FP, FQ, en, FR, FS, FT, FU, FV, tu, tv, tw, mR int32
	var gY, FW, FX, FY, FZ, F0, F1, F2, gZ, F3, F4, tx, F5, F6, eo, g0 int32
	var g1, F7, ty, F8, tz, F9, Ga, mS, Gb, g2, Gc, tA, g3, Gd, Ge, tB int32
	var Gf, ep, Gg, tC, tD, mT, mU, Gh, Gi, Gj, tE, Gk, tF, Gl, mV, mW int32
	var mX, mY, Gm, Gn, Go, Gp, Gq, Gr, eq, Gs, Gt, Gu, tG, Gv, tH, Gw int32
	var tI, Gx, tJ, tK, mZ, ai, am, Gy, m0, Gz, GA, GB, GC, GD, g4, GE int32
	var GF, GG, GH, g5, m1, m2, m3, GI, GJ, GK, GL, GM, GN, GO, GP, tL int32
	var tM, tN, GQ, GR, tO, GS, GT, GU, GV, GW, GX, GY, g6, GZ, G3, G4 int32
	var tP, G5, g7, G6, G7, m4, tQ, tR, tS, ay, df, m5, tT, tU, tV, g8 int32
	var er, aj, at, aR, aS, aT, tW, G8, G9, dg, Ha, cA, Hb, Hc, Hd, He int32
	var tX, Hf, Hg, m6, Hh, tY, Hi, m7, Hj, Hk, tZ, dh, Hl, Hm, t0, Hn int32
	var Ho, t1, t2, m8, Hp, Hq, bz, Hr, Hs, es, t3, g9, t4, Ht, m9, T int32
	var au, Hu, ha, na, t5, Hv, Hw, nb, t6, Hx, nc, nd, t7, t8, Hy, hb int32
	var ne, nf, hc, et, eu, ev, Hz, HA, HB, hd, HC, t9, ua, HD, ub, uc int32
	var HE, HF, he, ng, HG, HH, HI, ew, hf, hg, bf, bg, ex, HJ, ud, HK int32
	var ue, HL, HM, hh, HN, HO, uf, ug, HP, hi, uh, ui, uj, HQ, hj, nh int32
	var ni, HR, HS, HT, cB, nj, di, dj, HU, hk, HV, hl, HW, HX, HY, HZ int32
	var H0, H1, nk, H2, H3, H4, hm, nl, nm, H5, H6, H7, H8, H9, Ia, Ib int32
	var Ic, uk, Id, Ie, ul, If, Ig, Ih, Ii, Ij, Ik, Il, nn, Im, In, Io int32
	var um, Ip, hn, Iq, Ir, Is, ho, It, un, uo, Iu, up, uq, Iv, Iw, hp int32
	var no, Ix, Iy, Iz, ey, ur, ez, IA, us, ut, hq, hr, IB, IC, ID, IE int32
	var IF, IG, np, IH, II, IJ, hs, nq, nr, IK, IL, IM, IN, IO, IP, IQ int32
	var IR, uu, IS, IT, uv, IU, IV, IW, IX, IY, IZ, I0, ns, I1, I2, I3 int32
	var uw, I4, ht, I5, ux, uy, uz, uA, uB, uC, I6, I7, I8, I9, nt, Ja int32
	var uD, uE, uF, nu, nv, uG, uH, nw, bA, Jb, uI, uJ, hu, ci, nx, Jc int32
	var uK, uL, dk, dl, dm, bM, dn, uM, eA, do, Jd, Je, ny, Jf, nz, Jg int32
	var nA, Jh, nB, uN, Ji, hv, dp, Jj, Jk, Jl, hw, Jm, Jn, Jo, uO, uP int32
	var uQ, Jp, uR, uS, nC, dq, hx, Jq, uT, hy, uU, uV, uW, uX, uY, uZ int32
	var nD, hz, hA, hB, hC, hD, Jr, nE, hE, u0, u1, u2, u3, u4, cC, cD int32
	var hF, cE, cF, cG, cj, cH, cI, cJ, cK, Js, eB, Jt, Ju, Jv, hG, Jw int32
	var Jx, Jy, Jz, JA, hH, JB, JC, JD, JE, nF, u5, u6, u7, JF, JG, JH int32
	var JI, JJ, JK, JL, u8, JM, JN, nG, eC, JO, cL, JP, JQ, JR, JS, JT int32
	var JU, u9, JV, JW, nH, JX, va, JY, nI, JZ, hI, nJ, nK, nL, J0, vb int32
	var vc, J1, J2, J3, J4, J5, J6, J7, J8, hJ, J9, Ka, Kb, Kc, Kd, vd int32
	var Ke, Kf, Kg, Kh, Ki, hK, Kj, Kk, Kl, Km, hL, nM, nN, nO, Kn, Ko int32
	var Kp, Kq, Kr, Ks, Kt, Ku, ve, vf, vg, Kv, Kw, vh, Kx, Ky, Kz, KA int32
	var KB, KC, KD, hM, KE, KF, KG, vi, KH, hN, KI, vj, vk, hO, nP, hP int32
	var hQ, hR, hS, hT, hU, hV, hW, hX, KJ, vl, KK, vm, ap, a8, a9, aB int32
	var aC, aD, aE, aq, az, aF, aG, aH, aI, aJ, aK, aL, aM, KL, vn, eD int32
	var cM, KM, dr, KN, KO, KP, vo, KQ, KR, KS, nQ, KT, vp, vq, vr, nR int32
	var nS, vs, KU, vt, eE, eF, ds, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, KV, nT, nU int32
	var nV, nW, nX, hY, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9 int32
	var oa, ob, oc, od, oe, of, og, KW, oh, KX, KY, KZ, K0, K1, oi, K2 int32
	var K3, K4, hZ, vu, vv, K5, K6, K7, K8, K9, La, Lb, oj, Lc, Ld, vw int32
	var Le, h0, ok, Lf, vx, Lg, Lh, ol, Li, Lj, Lk, vy, Ll, Lm, vz, vA int32
	var Ln, Lo, Lp, Lq, Lr, Ls, om, Lt, Lu, Lv, Lw, Lx, on, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int32
	var il, im, in, io, ip, iq, ir, Ly, Lz, is, LA, LB, LC, oo, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, LD, LE, iT, LF, LG, LH, iU, iV int32
	var e2, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, LI, op, LJ, LK, LL, LM, LN int32
	var oq, LO, LP, LQ, jk, vB, vC, LR, LS, LT, LU, LV, LW, LX, or, LY int32
	var LZ, vD, L0, jl, os, L2, vE, L6, L9, ot, Ma, Mb, Mc, vF, Md, Me int32
	var vG, vH, Mf, Mg, Mh, Mi, Mj, Mk, ou, Ml, Mm, Mn, Mo, Mp, ov, jm int32
	var jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, Mq, Mr, jM, Ms, Mt, Mu, ow int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, Mv, Mw, kd, Mx, My, Mz int32
	var ox, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, MA, MB, kE, MC, MD int32
	var ME, oy, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, MF, MG, k5, MH int32
	var MI, MJ, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM int32
	var oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, MK, ML, o0 int32
	var MM, MN, MO, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, MP, MQ int32
	var MR, MS, MT, MU, ab, MV, MW, MX int32
	ag = 0
	vI = m.G1
	if vI == 2 {
		goto aw
	}
	bo = l0
	dt = l1
	ba = l2
	o1 = ag
	k6 = ag
	aA = ag
	o2 = ag
	k7 = ag
	ac = ag
	Y = ag
	ad = ag
	S = ag
	o3 = ag
	k8 = ag
	du = ag
	ae = ag
	af = ag
	dv = ag
	V = ag
	W = ag
	o4 = ag
	X = ag
	o = ag
	aU = ag
	k = ag
	l = ag
ax:
	wd = m.G1
	if wd == 2 {
		goto ay
	}
	j = ag
az:
	wk = m.G1
	if wk == 0 {
		goto aA
	}
	e3 = o1
	U = o2
	e4 = o3
	h = o4
aB:
	wp = m.G1
	if wp == 0 {
		goto aC
	}
	e7 = bo
	bB = dt
	aV = e3
	aW = k6
	aX = k7
	aY = e4
	aP = k8
aD:
	ws = m.G1
	if ws|e7 == 0 {
		aN = aP >> 1
		goto aE
	}
	wt = m.G1
	pd = 0
	if base.B2i32(wt == pd)|base.B2i32(j == pd) != 0 {
		goto aF
	}
	pe = dv
aG:
	aN = pe
aE:
	ww = m.G1
	if ww == 0 {
		goto aH
	}
	cO = e7
	bp = du
aI:
	wz = m.G1
	if wz == 0 {
		goto aJ
	}
aK:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(j == 1) != 0 {
		goto aL
	}
	lf = ba
aM:
	w5 = m.G1
	if w5 == 0 {
		eE = cO
		eF = bB
		ds = lf
		eG = aV
		eH = aW
		eI = aA
		eJ = U
		eK = aX
		eL = ac
		eM = Y
		eN = ad
		eO = S
		eP = aY
		eQ = aP
		eR = bp
		eS = ae
		eT = af
		eU = aN
		eV = V
		eW = W
		eX = X
		eY = o
		eZ = aU
		e0 = k
		e1 = l
		goto d
	}
	ck = lf
aN:
	w6 = m.G1
	if w6 == 0 {
		goto aO
	}
	e9 = cO
aP:
	w8 = m.G1
	if base.B2i32(w8 == 0)|base.B2i32(j == 2) != 0 {
		goto aQ
	}
	dx = e9
aR:
	xb = m.G1
	xc = m.G1
	if xc != 0 {
		goto aS
	}
	cl = base.B2i32(U == 0)
aT:
	if cl != 0 {
		goto aU
	}
	pp = 1
aV:
	if pp != 0 {
		goto aW
	}
	dy = dx
aX:
	xh = m.G1
	if xh == 0 {
		goto aY
	}
aZ:
	xi = m.G1
	if base.B2i32(xi == 0)|base.B2i32(j == 4) != 0 {
		goto a0
	}
	lh = ck
a1:
	xl = m.G1
	if xl == 0 {
		eE = dy
		eF = cl
		ds = lh
		eG = aV
		eH = aW
		eI = aA
		eJ = U
		eK = aX
		eL = ac
		eM = Y
		eN = ad
		eO = S
		eP = aY
		eQ = aP
		eR = bp
		eS = ae
		eT = af
		eU = aN
		eV = V
		eW = W
		eX = X
		eY = o
		eZ = aU
		e0 = k
		e1 = l
		goto d
	}
	dz = dy
	fa = cl
	fb = lh
	fc = aV
	fd = aW
	fe = aX
	ff = aY
	fg = aP
	fh = bp
	fi = aN
q:
	xm = m.G1
	if base.B2i32(xm == 0)|base.B2i32(j == 5) != 0 {
		goto a2
	}
a3:
	xo = m.G1
	if xo == 0 {
		goto a4
	}
	fj = dz
	fk = fa
	c = fb
	dA = fc
	ak = fd
	av = fe
	aw = ff
	f = fg
	aa = fh
	e = fi
g:
	xp = m.G1
	if xp == 0 {
		goto a5
	}
	fl = fj
	bh = fk
a6:
	xr = m.G1
	if bh != 0 {
		goto a7
	}
	pt = 1
a8:
	if pt != 0 {
		goto a9
	}
	fm = fl
ba:
	xv = m.G1
	if xv == 0 {
		goto bb
	}
	fn = fm
	bi = dA
	p = aU
bc:
	xy = m.G1
	if xy == 0 {
		goto bd
	}
	fo = fn
be:
	xz = m.G1
	if xz == 0 {
		goto bf
	}
	lj = fo
bg:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(j == 7) != 0 {
		goto bh
	}
	cR = aA
bi:
	ye = m.G1
	if ye == 0 {
		goto bj
	}
	ls = lj
	lt = cR
bk:
	yf = m.G1
	if base.B2i32(yf == 0)|base.B2i32(j == 8) != 0 {
		goto bl
	}
	dF = lt
bm:
	yT = m.G1
	if yT == 0 {
		goto bn
	}
	p1 = ls
	p2 = dF
bo:
	lC = p1
	lD = p2
bp:
	yV = m.G1
	if base.B2i32(yV == 0)|base.B2i32(j == 9) != 0 {
		goto bq
	}
br:
	yX = m.G1
	if yX == 0 {
		goto bs
	}
	p3 = lC
	p4 = lD
bt:
	yY = m.G1
	if yY == 0 {
		goto bu
	}
	fv = p3
	dH = ak
	cm = p4
bv:
	y0 = m.G1
	if y0 == 0 {
		goto bw
	}
	fw = fv
bx:
	y1 = m.G1
	if base.B2i32(y1 == 0)|base.B2i32(j == 10) != 0 {
		goto by
	}
	dK = cm
bz:
	zF = m.G1
	if zF == 0 {
		goto bA
	}
	fA = fw
bB:
	zH = m.G1
	if base.B2i32(zH == 0)|base.B2i32(j == 11) != 0 {
		goto bC
	}
bD:
	zJ = m.G1
	if zJ == 0 {
		goto bE
	}
	fB = fA
	fC = dK
r:
	zK = m.G1
	if base.B2i32(zK == 0)|base.B2i32(j == 12) != 0 {
		goto bF
	}
bG:
	dL = fB
	bO = dH
	ah = fC
e:
	zM = m.G1
	if zM == 0 {
		goto bH
	}
	fD = dL
	bC = bh
bI:
	zN = m.G1
	if bC != 0 {
		goto bJ
	}
	qm = 1
bK:
	if qm != 0 {
		goto bL
	}
	dN = fD
	qA = bi
	cW = bO
bM:
	At = m.G1
	if At != 0 {
		goto bN
	}
	fI = dN & 3145728
bO:
	Au = m.G1
	if Au == 0 {
		goto bP
	}
	fJ = dN
	fK = fI
bQ:
	Av = m.G1
	if fJ != 0 {
		goto bR
	}
	qD = 1
bS:
	if qD != 0 {
		goto bT
	}
	fL = fK
bU:
	Az = m.G1
	if Az == 0 {
		goto bV
	}
	fM = fJ
	fN = bC
	fO = fL
bW:
	AF = m.G1
	if base.B2i32(AF == 0)|base.B2i32(j == 16) != 0 {
		goto bX
	}
	lQ = fO
bY:
	AI = m.G1
	if AI == 0 {
		goto bZ
	}
	qK = fM
b0:
	qL = qK
	fP = fN
	cX = lQ
b1:
	AK = m.G1
	if AK == 0 {
		goto b2
	}
	lR = qL
b3:
	AL = m.G1
	if base.B2i32(AL == 0)|base.B2i32(j == 17) != 0 {
		goto b4
	}
	qO = cW
b5:
	AO = m.G1
	if AO != 0 {
		goto b6
	}
	qP = ah
b7:
	fQ = lR
	fR = fP
	bQ = qP
	aQ = qO
	ax = ah
h:
	AP = m.G1
	if AP == 0 {
		goto b8
	}
	cn = fQ
	co = fR
	bj = av
	d = ac
	bk = ad
	g = aw
	i = ae
	n = af
b9:
	AR = m.G1
	if AR == 0 {
		goto ca
	}
	fT = Y
cb:
	AS = m.G1
	if U != 0 {
		goto cc
	}
	qU = 1
cd:
	if qU != 0 {
		goto ce
	}
	dS = cn
	an = fT
cf:
	BG = m.G1
	if BG != 0 {
		goto cg
	}
	dT = dS & 3145728
ch:
	BH = m.G1
	if BH == 0 {
		goto ci
	}
	f0 = dS
	f1 = co
cj:
	BI = m.G1
	if f1 != 0 {
		goto ck
	}
	rc = 1
cl:
	if rc != 0 {
		goto cm
	}
	f2 = f0
cn:
	BM = m.G1
	if BM == 0 {
		goto co
	}
	f3 = f2
	f4 = f1
	f5 = dT
cp:
	BS = m.G1
	if base.B2i32(BS == 0)|base.B2i32(j == 20) != 0 {
		goto cq
	}
	l6 = f5
cr:
	BV = m.G1
	if BV == 0 {
		goto cs
	}
	ri = f3
ct:
	rj = ri
	dU = f4
	cZ = l6
cu:
	BX = m.G1
	if BX != 0 {
		goto cv
	}
	l7 = base.B2i32(cZ == 1048576)
cw:
	BY = m.G1
	if BY == 0 {
		goto cx
	}
	rk = l7
	rl = dU
	rm = cZ
	rn = aQ
	ro = V
	bR = W
	bS = X
cy:
	bT = rk
	l9 = rl
	bt = rm
	ma = rn
	rp = U
	rq = bj
	bD = bk
	bb = aa
	bU = ro
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B0 = m.G1
	if B0 == 0 {
		goto cA
	}
	mb = l9
	bE = ma
	c0 = rp
	bV = rq
cB:
	B2 = m.G1
	if B2 == 0 {
		goto cC
	}
	f8 = mb
cD:
	B3 = m.G1
	if B3 == 0 {
		goto cE
	}
	c2 = f8
cF:
	B4 = m.G1
	if base.B2i32(B4 == 0)|base.B2i32(j == 21) != 0 {
		goto cG
	}
	dV = bD
cH:
	B7 = m.G1
	if B7 == 0 {
		goto cI
	}
	rx = c2
	ry = dV
cJ:
	Cc = m.G1
	if Cc == 0 {
		goto cK
	}
	rz = rx
	rA = bU
cL:
	cp = bT
	cq = rz
	dW = c0
	cr = bV
	cs = ry
	ct = bb
	cu = rA
f:
	Cd = m.G1
	if Cd == 0 {
		goto cM
	}
	md = bt
	me = dW
cN:
	Ce = m.G1
	if Ce == 0 {
		ap = cp
		a8 = cq
		a9 = md
		aB = bE
		aC = ax
		aD = me
		aE = cr
		aq = an
		az = cs
		aF = S
		aG = ct
		aH = cu
		aI = bR
		aJ = bS
		aK = o
		aL = k
		aM = l
		goto b
	}
	rC = cp
	rD = cq
	rE = md
	rF = bE
	rG = me
	rH = cr
	rI = cs
	rJ = ct
	rK = cu
	rL = bR
	bW = bS
cO:
	Cf = m.G1
	if Cf == 0 {
		goto cP
	}
	rN = rC
	rO = rD
	rP = rE
	rQ = rG
	bF = rK
	bG = rL
cQ:
	bH = rN
	ga = rO
	dX = rP
	mf = rF
	cv = ax
	bl = rQ
	rR = rH
	bm = rI
	aZ = rJ
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cg = m.G1
	if Cg != 0 {
		goto cS
	}
	gb = h + 12
cT:
	Ch = m.G1
	if base.B2i32(Ch == 0)|base.B2i32(j == 22) != 0 {
		goto cU
	}
	a0 = mf
cV:
	Ck = m.G1
	if Ck == 0 {
		goto cW
	}
	mg = ga
	a1 = dX
	c3 = gb
cX:
	Cl = m.G1
	if Cl == 0 {
		goto cY
	}
	mi = mg
cZ:
	Cm = m.G1
	if Cm == 0 {
		goto c0
	}
	c4 = mi
c1:
	Co = m.G1
	if base.B2i32(Co == 0)|base.B2i32(j == 23) != 0 {
		goto c2
	}
	dZ = bm
c3:
	Cr = m.G1
	if Cr == 0 {
		goto c4
	}
	rW = c4
	rX = dZ
c5:
	Cw = m.G1
	if Cw == 0 {
		goto c6
	}
	rY = rW
	rZ = bl
c7:
	bX = bH
	bY = rY
	bZ = cv
	b0 = rZ
	c5 = c3
	b1 = rX
	b2 = aZ
c:
	Cx = m.G1
	if Cx == 0 {
		goto c8
	}
	mk = c5
c9:
	Cy = m.G1
	if Cy == 0 {
		ap = bX
		a8 = bY
		a9 = a1
		aB = a0
		aC = bZ
		aD = b0
		aE = mk
		aq = an
		az = b1
		aF = S
		aG = b2
		aH = bF
		aI = bG
		aJ = bW
		aK = o
		aL = k
		aM = l
		goto b
	}
	gc = bX
	r1 = bY
	bc = a1
	ml = a0
	ar = bZ
	d0 = b0
	r2 = mk
	r3 = an
	b3 = b1
	b4 = b2
	b5 = bF
	b6 = bG
	b7 = bW
da:
	Cz = m.G1
	if Cz == 0 {
		goto db
	}
	ao = r1
	as = r2
	gd = r3
dc:
	CD = m.G1
	if d0 != 0 {
		goto dd
	}
	r6 = 1
de:
	if r6 != 0 {
		goto df
	}
	d5 = gc
	aO = gd
dg:
	Dr = m.G1
	if Dr != 0 {
		goto dh
	}
	d6 = d5 & 3145728
di:
	Ds = m.G1
	if Ds == 0 {
		goto dj
	}
	gk = d5
	gl = d0
dk:
	Dt = m.G1
	if gl != 0 {
		goto dl
	}
	so = 1
dm:
	if so != 0 {
		goto dn
	}
	gm = gk
do:
	Dx = m.G1
	if Dx == 0 {
		goto dp
	}
	gn = gm
	gp = d6
	gq = gl
dq:
	DD = m.G1
	if base.B2i32(DD == 0)|base.B2i32(j == 26) != 0 {
		goto dr
	}
	mv = gp
ds:
	DG = m.G1
	if DG == 0 {
		goto dt
	}
	su = gn
du:
	sv = su
	c7 = mv
	d7 = gq
dv:
	DI = m.G1
	if DI == 0 {
		goto dw
	}
	mw = sv
dx:
	DJ = m.G1
	if base.B2i32(DJ == 0)|base.B2i32(j == 27) != 0 {
		goto dy
	}
	bd = c7
dz:
	DM = m.G1
	if DM == 0 {
		goto dA
	}
	sx = mw
	sy = d7
	bn = b5
	bu = b6
	bv = b7
dB:
	b8 = sx
	sz = bc
	cw = sy
	cx = b3
	sA = S
	be = b4
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DN = m.G1
	if DN == 0 {
		goto dD
	}
	a2 = sz
	mx = sA
dE:
	DO = m.G1
	if base.B2i32(DO == 0)|base.B2i32(j == 28) != 0 {
		goto dF
	}
	gs = b8
dG:
	DR = m.G1
	if DR != 0 {
		goto dH
	}
	bw = base.B2i32(gs != a2)
dI:
	DS = m.G1
	if DS == 0 {
		goto dJ
	}
	gt = gs
	b9 = cw
dK:
	DT = m.G1
	if base.B2i32(DT == 0)|base.B2i32(j == 29) != 0 {
		goto dL
	}
	ca = cx
dM:
	DW = m.G1
	if DW == 0 {
		goto dN
	}
	sH = gt
	sI = a2
	sJ = b9
	sK = be
dO:
	c9 = sH
	mA = sI
	gv = sJ
	gw = ca
	gx = sK
s:
	D5 = m.G1
	if D5 == 0 {
		goto dP
	}
	sM = mA
dQ:
	mB = c9
	gy = sM
	d8 = gv
	gz = gw
	gA = bw
	gB = gx
t:
	D6 = m.G1
	if D6 == 0 {
		goto dR
	}
	mC = mB
	mD = ao
	mE = gy
	cb = bd
	cc = ar
	bJ = d8
	cd = as
	sN = aO
	ce = gz
	a3 = gA
	cf = gB
	a4 = bn
	a5 = bu
	a6 = bv
dS:
	D7 = m.G1
	if D7 != 0 {
		goto dT
	}
	gC = 0
dU:
	D8 = m.G1
	if D8 == 0 {
		goto dV
	}
	gD = mC
	mF = mD
dW:
	Ea = m.G1
	if base.B2i32(Ea == 0)|base.B2i32(j == 30) != 0 {
		goto dX
	}
	sY = gC
dY:
	EF = m.G1
	if EF == 0 {
		goto dZ
	}
	sZ = gD
d0:
	d9 = sZ
	mH = mF
	a7 = sY
d1:
	EH = m.G1
	if EH != 0 {
		goto d2
	}
	ea = d9 & 3145728
d3:
	EI = m.G1
	if EI == 0 {
		goto d4
	}
	gF = d9
	gG = mH
d5:
	EJ = m.G1
	if gG != 0 {
		goto d6
	}
	s2 = 1
d7:
	if s2 != 0 {
		goto d8
	}
	gH = gF
d9:
	EN = m.G1
	if EN == 0 {
		goto ea
	}
	gI = gH
	gJ = gG
	gK = ea
eb:
	ET = m.G1
	if base.B2i32(ET == 0)|base.B2i32(j == 32) != 0 {
		goto ec
	}
	mJ = gK
ed:
	EW = m.G1
	if EW == 0 {
		goto ee
	}
	s8 = gI
ef:
	s9 = s8
	gL = gJ
	cy = mJ
eg:
	EY = m.G1
	if EY == 0 {
		goto eh
	}
	mK = s9
ei:
	EZ = m.G1
	if base.B2i32(EZ == 0)|base.B2i32(j == 33) != 0 {
		goto ej
	}
	bK = gL
ek:
	Fv = m.G1
	if Fv == 0 {
		goto el
	}
	ti = mK
	cg = bJ
	ch = cd
em:
	bx = ti
	mO = cy
	eb = cb
	mP = cc
	da = ce
	bL = cf
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fw = m.G1
	if base.B2i32(Fw == 0)|base.B2i32(j == 34) != 0 {
		goto eo
	}
	by = mO
ep:
	Fz = m.G1
	if Fz == 0 {
		goto eq
	}
	ec = mP
er:
	FB = m.G1
	if base.B2i32(FB == 0)|base.B2i32(j == 35) != 0 {
		goto es
	}
	db = da
et:
	FE = m.G1
	if FE == 0 {
		goto eu
	}
	tl = bx
	tm = by
	tn = eb
	to = ec
	tp = bL
ev:
	gP = tl
	gQ = tm
	gR = tn
	gS = to
	gT = db
	gU = tp
u:
	FI = m.G1
	if FI == 0 {
		goto ew
	}
	tq = gP
	gV = bK
	dc = gQ
	ee = gR
	al = gS
	dd = cg
	ef = ch
	tr = a7
	eg = gT
	eh = a3
	ei = gU
	ej = a4
	ek = a5
	el = a6
ex:
	FJ = m.G1
	if FJ == 0 {
		goto ey
	}
	em = tq
	gW = tr
	gX = o
ez:
	FK = m.G1
	if dd != 0 {
		goto eA
	}
	tt = 1
eB:
	if tt != 0 {
		goto eC
	}
	mZ = gV
	ai = gW
	am = gX
eD:
	Gy = m.G1
	if base.B2i32(Gy == 0)|base.B2i32(j == 37) != 0 {
		goto eE
	}
	g7 = mZ
eF:
	G6 = m.G1
	if G6 == 0 {
		goto eG
	}
	tQ = em
	tR = g7
	tS = eh
	ay = k
eH:
	df = tQ
	m5 = tR
	tT = dc
	tU = ee
	tV = dd
	g8 = ef
	er = eg
	aj = tS
	at = ei
	aR = ej
	aS = ek
	aT = el
	tW = l
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G8 = m.G1
	if G8 == 0 {
		goto eJ
	}
	m9 = tT
	T = tU
	au = tW
eK:
	Hu = m.G1
	if Hu == 0 {
		goto eL
	}
	hc = m5
	et = m9
	eu = tV
	ev = g8
eM:
	Hz = m.G1
	if base.B2i32(Hz == 0)|base.B2i32(j == 38) != 0 {
		goto eN
	}
	hd = er
eO:
	HC = m.G1
	if HC == 0 {
		goto eP
	}
	he = df
	ng = hc
eQ:
	HG = m.G1
	if base.B2i32(HG == 0)|base.B2i32(j == 39) != 0 {
		goto eR
	}
eS:
	HI = m.G1
	if HI == 0 {
		goto eT
	}
	ew = he
	hf = ng
	hg = et
	bf = eu
	bg = ev
	ex = hd
eU:
	HJ = m.G1
	if d != 0 {
		goto eV
	}
	ud = 1
eW:
	if ud != 0 {
		goto eX
	}
	cB = ew
	nj = hf
	di = hg
	dj = ex
eY:
	HU = m.G1
	if HU != 0 {
		goto eZ
	}
	hk = base.B2i32(nj != 1)
e0:
	HV = m.G1
	if HV == 0 {
		goto e1
	}
	hl = hk
e2:
	HW = m.G1
	if base.B2i32(HW == 0)|base.B2i32(j == 42) != 0 {
		goto e3
	}
	hn = hl
e4:
	Iq = m.G1
	if base.B2i32(Iq == 0)|base.B2i32(j == 43) != 0 {
		goto e5
	}
	ho = dj
e6:
	It = m.G1
	if It == 0 {
		goto e7
	}
	hp = cB
	no = hn
e8:
	Ix = m.G1
	if base.B2i32(Ix == 0)|base.B2i32(j == 44) != 0 {
		goto e9
	}
fa:
	Iz = m.G1
	if Iz == 0 {
		goto fb
	}
	ey = hp
	ur = no
	ez = ho
fc:
	IA = m.G1
	if IA == 0 {
		goto fd
	}
	hq = ur
	hr = di
fe:
	IB = m.G1
	if base.B2i32(IB == 0)|base.B2i32(j == 45) != 0 {
		goto ff
	}
	ht = hr
fg:
	I5 = m.G1
	if I5 == 0 {
		goto fh
	}
	ux = ey
	uy = hq
	uz = ht
	uA = bf
	uB = bg
	uC = ez
fi:
	I6 = m.G1
	if I6 == 0 {
		goto fj
	}
	uD = ux
	uE = aj
fk:
	uF = uD
	nu = uy
	nv = uz
	uG = uA
	uH = uB
	nw = uC
	bA = uE
fl:
	Jb = m.G1
	if Jb == 0 {
		goto fm
	}
	hu = uF
	ci = uG
	nx = uH
fn:
	Jc = m.G1
	if Jc == 0 {
		goto fo
	}
	uK = hu
	uL = nu
	dk = aR
	dl = aS
	dm = aT
fp:
	bM = uK
	dn = uL
	uM = nv
	eA = nx
	do = nw
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jd = m.G1
	if Jd == 0 {
		goto fr
	}
	ny = uM
fs:
	Jf = m.G1
	if Jf == 0 {
		goto ft
	}
	hv = ny
	dp = eA
fu:
	Jj = m.G1
	if base.B2i32(Jj == 0)|base.B2i32(j == 46) != 0 {
		goto fv
	}
	hw = do
fw:
	Jm = m.G1
	if Jm == 0 {
		goto fx
	}
	uR = hv
	uS = dp
fy:
	nC = uR
	dq = uS
	hx = hw
v:
	Jq = m.G1
	if Jq == 0 {
		goto fz
	}
	uV = bM
	uW = dn
	uX = nC
fA:
	uY = uV
	uZ = uW
	nD = uX
	hz = dq
	hA = hx
	hB = dk
	hC = dl
	hD = dm
fB:
	Jr = m.G1
	if Jr == 0 {
		goto fC
	}
	u1 = uY
	u2 = uZ
	u3 = nD
	u4 = at
fD:
	cC = u1
	cD = u2
	hF = u3
	cE = ci
	cF = hz
	cG = hA
	cj = bA
	cH = u4
	cI = hB
	cJ = hC
	cK = hD
i:
	Js = m.G1
	if Js != 0 {
		goto fE
	}
	eB = base.B2i32(T == 0)
fF:
	Jt = m.G1
	if Jt == 0 {
		goto fG
	}
fH:
	Jv = m.G1
	if base.B2i32(Jv == 0)|base.B2i32(j == 47) != 0 {
		goto fI
	}
w:
	Kd = m.G1
	if base.B2i32(Kd == 0)|base.B2i32(j == 48) != 0 {
		goto fJ
	}
	hN = eB
fK:
	KI = m.G1
	if KI == 0 {
		goto fL
	}
	vk = hN
fM:
	hO = cC
	nP = cD
	hP = vk
	hQ = cE
	hR = cF
	hS = cG
	hT = cj
	hU = cH
	hV = cI
	hW = cJ
	hX = cK
x:
	KJ = m.G1
	if KJ == 0 {
		goto fN
	}
	vm = nP
fO:
	ap = hO
	a8 = vm
	a9 = hP
	aB = T
	aC = al
	aD = hQ
	aE = hR
	aq = ai
	az = hS
	aF = hT
	aG = hU
	aH = hV
	aI = hW
	aJ = hX
	aK = am
	aL = ay
	aM = au
b:
	KL = m.G1
	if KL == 0 {
		goto fP
	}
	eD = a8
	cM = a9
fQ:
	KM = m.G1
	if KM == 0 {
		goto fR
	}
	dr = eD
fS:
	KN = m.G1
	if base.B2i32(KN == 0)|base.B2i32(j == 49) != 0 {
		goto fT
	}
	vo = ap
fU:
	KQ = m.G1
	if KQ == 0 {
		goto fV
	}
	vr = vo
fW:
	nR = vr
	nS = dr
y:
	if aq != 0 {
		goto fX
	}
	vs = c
fY:
	KU = m.G1
	if KU != 0 {
		goto fZ
	}
	vt = vs
f0:
	eE = nR
	eF = nS
	ds = vt
	eG = cM
	eH = aB
	eI = aC
	eJ = aD
	eK = aE
	eL = d
	eM = aq
	eN = az
	eO = aF
	eP = g
	eQ = f
	eR = aG
	eS = i
	eT = n
	eU = e
	eV = aH
	eW = aI
	eX = aJ
	eY = aK
	eZ = p
	e0 = aL
	e1 = aM
d:
	KV = m.G1
	if KV == 0 {
		goto f1
	}
	nT = eE
	nU = eF
	nV = ds
	nW = eG
	nX = eH
	hY = eI
	nY = eJ
	nZ = eK
	n0 = eL
	n1 = eM
	n2 = eN
	n3 = eO
	n4 = eP
	n5 = eQ
	n6 = eR
	n7 = eS
	n8 = eT
	n9 = eU
	oa = eV
	ob = eW
	oc = eX
	od = eY
	oe = eZ
	of = e0
	og = e1
f2:
	KW = m.G1
	if base.B2i32(KW == 0)|base.B2i32(j == 50) != 0 {
		goto f3
	}
f4:
	Lx = m.G1
	if Lx == 0 {
		goto f5
	}
	on = nT
	h1 = nU
	h2 = nV
	h3 = nW
	h4 = nX
	h5 = j
	h6 = hY
	h7 = nY
	h8 = nZ
	h9 = n0
	ia = n1
	ib = n2
	ic = n3
	id = n4
	ie = n5
	ig = n6
	ih = n7
	ii = n8
	ij = n9
	ik = oa
	il = ob
	im = h
	in = oc
	io = od
	ip = oe
	iq = of
	ir = og
z:
	Ly = m.G1
	if Ly == 0 {
		goto f6
	}
	is = on
f7:
	LA = m.G1
	if base.B2i32(LA == 0)|base.B2i32(h5 == 51) != 0 {
		goto f8
	}
f9:
	LC = m.G1
	if LC == 0 {
		goto ga
	}
	oo = is
	it = h1
	iu = h2
	iv = h3
	iw = h4
	ix = h5
	iy = h6
	iz = h7
	iA = h8
	iB = h9
	iC = ia
	iD = ib
	iE = ic
	iF = id
	iG = ie
	iH = ig
	iI = ih
	iJ = ii
	iK = ij
	iL = ik
	iM = il
	iN = im
	iO = in
	iP = io
	iQ = ip
	iR = iq
	iS = ir
A:
	LD = m.G1
	if LD == 0 {
		goto gb
	}
	iT = oo
gc:
	LF = m.G1
	if base.B2i32(LF == 0)|base.B2i32(ix == 52) != 0 {
		goto gd
	}
ge:
	LH = m.G1
	if LH == 0 {
		goto gf
	}
	iU = iT
	iV = it
	e2 = iu
	iW = iv
	iX = iw
	iY = ix
	iZ = iy
	i0 = iz
	i1 = iA
	i2 = iB
	i3 = iC
	i4 = iD
	i5 = iE
	i6 = iF
	i7 = iG
	i8 = iH
	i9 = iI
	ja = iJ
	jb = iK
	jc = iL
	jd = iM
	je = iN
	jf = iO
	jg = iP
	jh = iQ
	ji = iR
	jj = iS
B:
	LI = m.G1
	if base.B2i32(LI == 0)|base.B2i32(iY == 53) != 0 {
		goto gg
	}
gh:
	Mp = m.G1
	if Mp == 0 {
		goto gi
	}
	ov = iU
	jm = iV
	jn = e2
	jo = iW
	jp = iX
	jq = iY
	jr = iZ
	js = i0
	jt = i1
	ju = i2
	jv = i3
	jw = i4
	jx = i5
	jy = i6
	jz = i7
	jA = i8
	jB = i9
	jC = ja
	jD = jb
	jE = jc
	jF = jd
	jG = je
	jH = jf
	jI = jg
	jJ = jh
	jK = ji
	jL = jj
C:
	Mq = m.G1
	if Mq == 0 {
		goto gj
	}
	jM = ov
gk:
	Ms = m.G1
	if base.B2i32(Ms == 0)|base.B2i32(jq == 54) != 0 {
		goto gl
	}
gm:
	Mu = m.G1
	if Mu == 0 {
		goto gn
	}
	ow = jM
	jN = jm
	jO = jn
	jP = jo
	jQ = jp
	jR = jq
	jS = jr
	jT = js
	jU = jt
	jV = ju
	jW = jv
	jX = jw
	jY = jx
	jZ = jy
	j0 = jz
	j1 = jA
	j2 = jB
	j3 = jC
	j4 = jD
	j5 = jE
	j6 = jF
	j7 = jG
	j8 = jH
	j9 = jI
	ka = jJ
	kb = jK
	kc = jL
D:
	Mv = m.G1
	if Mv == 0 {
		goto gp
	}
	kd = ow
gq:
	Mx = m.G1
	if base.B2i32(Mx == 0)|base.B2i32(jR == 55) != 0 {
		goto gr
	}
gs:
	Mz = m.G1
	if Mz == 0 {
		goto gt
	}
	ox = kd
	ke = jN
	kf = jO
	kg = jP
	kh = jQ
	ki = jR
	kj = jS
	kk = jT
	kl = jU
	km = jV
	kn = jW
	ko = jX
	kp = jY
	kq = jZ
	kr = j0
	ks = j1
	kt = j2
	ku = j3
	kv = j4
	kw = j5
	kx = j6
	ky = j7
	kz = j8
	kA = j9
	kB = ka
	kC = kb
	kD = kc
E:
	MA = m.G1
	if MA == 0 {
		goto gu
	}
	kE = ox
gv:
	MC = m.G1
	if base.B2i32(MC == 0)|base.B2i32(ki == 56) != 0 {
		goto gw
	}
gx:
	ME = m.G1
	if ME == 0 {
		goto gy
	}
	oy = kE
	kF = ke
	kG = kf
	kH = kg
	kI = kh
	kJ = ki
	kK = kj
	kL = kk
	kM = kl
	kN = km
	kO = kn
	kP = ko
	kQ = kp
	kR = kq
	kS = kr
	kT = ks
	kU = kt
	kV = ku
	kW = kv
	kX = kw
	kY = kx
	kZ = ky
	k0 = kz
	k1 = kA
	k2 = kB
	k3 = kC
	k4 = kD
F:
	MF = m.G1
	if MF == 0 {
		goto gz
	}
	k5 = oy
gA:
	MH = m.G1
	if base.B2i32(MH == 0)|base.B2i32(kJ == 57) != 0 {
		goto gB
	}
gC:
	MJ = m.G1
	if MJ == 0 {
		goto gD
	}
	oz = k5
	oA = kF
	oB = kG
	oC = kH
	oD = kI
	oE = kJ
	oF = kK
	oG = kL
	oH = kM
	oI = kN
	oJ = kO
	oK = kP
	oL = kQ
	oM = kR
	oN = kS
	oO = kT
	oP = kU
	oQ = kV
	oR = kW
	oS = kX
	oT = kY
	oU = kZ
	oV = k0
	oW = k1
	oX = k2
	oY = k3
	oZ = k4
G:
	MK = m.G1
	if MK == 0 {
		goto gE
	}
	o0 = oz
gF:
	MM = m.G1
	if base.B2i32(MM == 0)|base.B2i32(oE == 58) != 0 {
		goto gG
	}
gH:
	MO = m.G1
	if MO == 0 {
		goto gI
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	vJ = m.G2
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vL - 104
	vM = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(vM)))
	vN = *(*int32)(unsafe.Add(a, uint32(Z)))
	vO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	vP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	vQ = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	vR = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	vS = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	vT = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	vU = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	vV = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	vW = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	vX = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	vY = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	vZ = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	v0 = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	v1 = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	v2 = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	v3 = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	v4 = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	v5 = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	v6 = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	v7 = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	v8 = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	v9 = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	wa = *(*int32)(unsafe.Add(a, uint32(Z)+96))
	wb = *(*int32)(unsafe.Add(a, uint32(Z)+100))
	wc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bo = vN
	dt = wc
	ba = vO
	o1 = vP
	k6 = vQ
	aA = vS
	o2 = vR
	k7 = vT
	ac = vU
	Y = vV
	ad = vY
	S = vX
	o3 = vW
	k8 = vZ
	du = v0
	ae = v1
	af = v2
	dv = v3
	V = v4
	W = v5
	o4 = v6
	X = v7
	o = v8
	aU = v9
	k = wa
	l = wb
	goto ax
a:
	MP = m.G2
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)))
	*(*int32)(unsafe.Add(a, uint32(MQ))) = R
	MR = m.G2
	MS = m.G2
	MT = *(*int32)(unsafe.Add(a, uint32(MS)))
	*(*int32)(unsafe.Add(a, uint32(MR))) = MT + 4
	MU = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(MU)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = q
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(ab)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(ab)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(ab)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(ab)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(ab)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(ab)+100)) = Q
	MV = m.G2
	MW = m.G2
	MX = *(*int32)(unsafe.Add(a, uint32(MW)))
	*(*int32)(unsafe.Add(a, uint32(MV))) = MX + 104
	m.StepsLeft = b
	return 0
ay:
	we = m.G2
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(we))) = wg - 4
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	j = wj
	goto az
aA:
	wl = m.G0
	k9 = 16
	o5 = wl - k9
	m.G0 = o5
	wm = m.G0
	la = wm - k9
	m.G0 = la
	o6 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(la)+12)) = o6
	wn = *(*int32)(unsafe.Add(a, uint32(o6+8)))
	m.StepsLeft = b - 1
	wo = Fn8479(m, wn)
	a = m.M
	b = m.StepsLeft
	m.G0 = la + k9
	o7 = 0
	e3 = o7
	U = base.B2i32(wo != 0)
	e4 = base.B2i32(bo < o7)
	h = o5
	goto aB
aC:
	if e4 != 0 {
		dz = bo
		fa = dt
		fb = ba
		fc = e3
		fd = k6
		fe = k7
		ff = e4
		fg = k8
		fh = du
		fi = dv
		goto q
	}
	o8 = 2
	if bo != 0 {
		goto gJ
	}
	bN = e3
	e5 = o8
gK:
	o9 = base.B2i32(uint32(bN) < uint32(bo))
	if o9 == 0 {
		e6 = o9
		dw = o8
		cN = bN
		goto gL
	}
	pa = bN << 2
	wr = *(*int32)(unsafe.Add(a, uint32(pa+dt)))
	e6 = pa
	dw = wr
	cN = bN + 1
gL:
	lb = base.B2i32(cN != bo)
	if cN != bo {
		dz = bo
		fa = lb
		fb = ba
		fc = bN
		fd = e5
		fe = cN
		ff = e6
		fg = dw
		fh = du
		fi = dv
		goto q
	}
	pb = base.B2i32(bo == 2)
	if pb == 0 {
		goto gM
	}
	e7 = base.B2i32(dw&1 == 0)
	bB = lb
	aV = bN
	aW = e5
	aX = cN
	aY = e6
	aP = dw
	goto aD
gJ:
	wq = *(*int32)(unsafe.Add(a, uint32(dt)))
	bN = 1
	e5 = wq
	goto gK
gM:
	pc = 0
	fj = pb
	fk = lb
	c = ba
	dA = bN
	ak = e5
	av = cN
	aw = e6
	f = dw
	aa = pc
	e = pc
	goto g
aF:
	m.StepsLeft = b - 1
	wu = Fn5792(m, aP)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		q = e7
		r = bB
		s = ba
		t = aV
		u = aW
		v = aA
		w = U
		x = aX
		y = ac
		z = Y
		A = ad
		B = S
		C = aY
		D = aP
		E = du
		F = ae
		G = af
		H = dv
		I = V
		J = W
		K = h
		L = X
		N = o
		O = aU
		P = k
		Q = l
		R = 0
		goto a
	}
	pe = wu
	goto aG
aH:
	lc = 1
	pf = 0
	pg = base.B2i32(pf < aN)
	if pg == pf {
		goto gN
	}
	wx = base.B2i32(aN != 1)
	if aN != 1 {
		fj = wx
		fk = bB
		c = ba
		dA = aV
		ak = aW
		av = aX
		aw = aY
		f = aP
		aa = lc
		e = aN
		goto g
	}
	wy = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	cO = wy
	bp = lc
	goto aI
gN:
	fj = pg
	fk = bB
	c = ba
	dA = aV
	ak = aW
	av = aX
	aw = aY
	f = 2
	aa = lc
	e = aN
	goto g
aJ:
	if cO != 0 {
		ck = ba
		goto aN
	}
	if U != 0 {
		eE = cO
		eF = bB
		ds = ba
		eG = aV
		eH = aW
		eI = aA
		eJ = U
		eK = aX
		eL = ac
		eM = Y
		eN = ad
		eO = S
		eP = aY
		eQ = aP
		eR = bp
		eS = ae
		eT = af
		eU = aN
		eV = V
		eW = W
		eX = X
		eY = o
		eZ = aU
		e0 = k
		e1 = l
		goto d
	}
	goto aK
aL:
	ld = 0
	wB = m.G1
	if wB == 2 {
		goto gO
	}
	e8 = ld
	pi = ld
gP:
	wI = m.G1
	if wI == 2 {
		goto gQ
	}
	pj = ld
gR:
	wP = m.G1
	if wP == 0 {
		goto gS
	}
	le = pi
gT:
	wR = m.G1
	pk = 0
	if base.B2i32(wR == pk)|base.B2i32(pj == pk) != 0 {
		goto gU
	}
	pl = e8
gV:
	wU = m.G1
	if wU == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	po = 1
	w4 = m.G1
	if w4 == po {
		q = cO
		r = bB
		s = ba
		t = aV
		u = aW
		v = aA
		w = U
		x = aX
		y = ac
		z = Y
		A = ad
		B = S
		C = aY
		D = aP
		E = bp
		F = ae
		G = af
		H = aN
		I = V
		J = W
		K = h
		L = X
		N = o
		O = aU
		P = k
		Q = l
		R = po
		goto a
	}
	lf = pn
	goto aM
gO:
	wC = m.G2
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = wE - 8
	wF = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(wF)))
	wG = *(*int32)(unsafe.Add(a, uint32(ph)))
	wH = *(*int32)(unsafe.Add(a, uint32(ph)+4))
	e8 = wG
	pi = wH
	goto gP
gX:
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = 0
	wX = m.G2
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = wZ + 4
	w0 = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = e8
	*(*int32)(unsafe.Add(a, uint32(pm)+4)) = le
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 + 8
	pn = 0
	goto H
gQ:
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL - 4
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	pj = wO
	goto gR
gS:
	wQ = *(*int32)(unsafe.Add(a, _consts[19]))
	le = wQ
	goto gT
gU:
	m.StepsLeft = b - 1
	wS = Fn2958(m, le, e8)
	a = m.M
	b = m.StepsLeft
	wT = m.G1
	if wT == 1 {
		goto gX
	}
	pl = wS
	goto gV
gW:
	pn = pl
	goto H
aO:
	w7 = *(*int32)(unsafe.Add(a, _consts[40]))
	e9 = w7
	goto aP
aQ:
	m.StepsLeft = b - 1
	w9 = Fn7447(m, e9, ck)
	a = m.M
	b = m.StepsLeft
	xa = m.G1
	if xa == 1 {
		q = e9
		r = bB
		s = ck
		t = aV
		u = aW
		v = aA
		w = U
		x = aX
		y = ac
		z = Y
		A = ad
		B = S
		C = aY
		D = aP
		E = bp
		F = ae
		G = af
		H = aN
		I = V
		J = W
		K = h
		L = X
		N = o
		O = aU
		P = k
		Q = l
		R = 2
		goto a
	}
	dx = w9
	goto aR
aS:
	cl = bB
	goto aT
aU:
	pp = xb
	goto aV
aW:
	xd = m.G1
	if base.B2i32(xd == 0)|base.B2i32(j == 3) != 0 {
		goto gY
	}
	lg = dx
gZ:
	xg = m.G1
	if xg == 0 {
		eE = lg
		eF = cl
		ds = ck
		eG = aV
		eH = aW
		eI = aA
		eJ = U
		eK = aX
		eL = ac
		eM = Y
		eN = ad
		eO = S
		eP = aY
		eQ = aP
		eR = bp
		eS = ae
		eT = af
		eU = aN
		eV = V
		eW = W
		eX = X
		eY = o
		eZ = aU
		e0 = k
		e1 = l
		goto d
	}
	dy = lg
	goto aX
gY:
	m.StepsLeft = b - 1
	xe = Fn8668(m, dx)
	a = m.M
	b = m.StepsLeft
	xf = m.G1
	if xf == 1 {
		q = dx
		r = cl
		s = ck
		t = aV
		u = aW
		v = aA
		w = U
		x = aX
		y = ac
		z = Y
		A = ad
		B = S
		C = aY
		D = aP
		E = bp
		F = ae
		G = af
		H = aN
		I = V
		J = W
		K = h
		L = X
		N = o
		O = aU
		P = k
		Q = l
		R = 3
		goto a
	}
	lg = xe
	goto gZ
aY:
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	goto aZ
a0:
	pq = 1
	m.StepsLeft = b - 1
	xj = Fn2960(m, pq, h)
	a = m.M
	b = m.StepsLeft
	xk = m.G1
	if xk == pq {
		q = dy
		r = cl
		s = ck
		t = aV
		u = aW
		v = aA
		w = U
		x = aX
		y = ac
		z = Y
		A = ad
		B = S
		C = aY
		D = aP
		E = bp
		F = ae
		G = af
		H = aN
		I = V
		J = W
		K = h
		L = X
		N = o
		O = aU
		P = k
		Q = l
		R = 4
		goto a
	}
	lh = xj
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn8492(m, dz, 0, 2)
	a = m.M
	b = m.StepsLeft
	xn = m.G1
	if xn == 1 {
		q = dz
		r = fa
		s = fb
		t = fc
		u = fd
		v = aA
		w = U
		x = fe
		y = ac
		z = Y
		A = ad
		B = S
		C = ff
		D = fg
		E = fh
		F = ae
		G = af
		H = fi
		I = V
		J = W
		K = h
		L = X
		N = o
		O = aU
		P = k
		Q = l
		R = 5
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	xq = *(*int32)(unsafe.Add(a, uint32(c)))
	pr = 127
	ps = int32(uint32(xq)>>22) & pr
	fl = ps
	bh = base.B2i32(ps != pr)
	goto a6
a7:
	pt = xr
	goto a8
a9:
	xs = m.G1
	if base.B2i32(xs == 0)|base.B2i32(j == 6) != 0 {
		goto g0
	}
	pu = fl
g1:
	fm = pu
	goto ba
g0:
	m.StepsLeft = b - 1
	xt = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	xu = m.G1
	if xu == 1 {
		q = fl
		r = bh
		s = c
		t = dA
		u = ak
		v = aA
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = aU
		P = k
		Q = l
		R = 6
		goto a
	}
	pu = xt
	goto g1
bb:
	pv = 0
	if fm < pv {
		li = pv
		goto I
	}
	pw = fm & 16777215
	xw = *(*int32)(unsafe.Add(a, _consts[41]))
	if xw <= pw {
		li = 0
		goto I
	}
	xx = *(*int32)(unsafe.Add(a, uint32(pw<<4)+uint32(_consts[42])))
	li = xx
I:
	fn = base.B2i32(ak == 2)
	bi = 2
	p = li
	goto bc
bd:
	if fn != 0 {
		p3 = fn
		p4 = aA
		goto bt
	}
	fo = base.B2i32(ak == 0)
	goto be
bf:
	if fo != 0 {
		pA = fo
		goto J
	}
	px = ak & 3
	if px != 0 {
		pA = px
		goto J
	}
	py = *(*int32)(unsafe.Add(a, uint32(ak)))
	pz = base.B2i32(2 <= uint32(py&31-5))
	if 2 <= uint32(py&31-5) {
		ls = pz
		lt = aA
		goto bk
	}
	dL = pz
	bO = ak
	ah = ak
	goto e
J:
	lj = pA
	goto bg
bh:
	lk = 0
	xB = m.G1
	if xB == 2 {
		goto g2
	}
	fp = ak
	fq = 5
	ll = 16859653
	fr = 3377
	lm = lk
	pB = lk
g3:
	xM = m.G1
	if xM != 0 {
		goto g4
	}
	dB = 2
g5:
	xN = m.G1
	if xN == 2 {
		goto g6
	}
	ln = lk
g7:
	xU = m.G1
	pC = 0
	if base.B2i32(xU == pC)|base.B2i32(ln == pC) != 0 {
		goto g8
	}
	bq = lm
g9:
	xX = m.G1
	if xX == 0 {
		goto ha
	}
	lr = fq
	pF = dB
hb:
	x1 = m.G1
	if base.B2i32(x1 == 0)|base.B2i32(ln == 1) != 0 {
		goto hc
	}
hd:
	x3 = m.G1
	if x3 == 0 {
		goto he
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	yd = m.G1
	if yd == 1 {
		q = lj
		r = bh
		s = c
		t = bi
		u = ak
		v = aA
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 7
		goto a
	}
	cR = pL
	goto bi
L:
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = pK
	x6 = m.G2
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(x6))) = x8 + 4
	x9 = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fp
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = pH
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = ll
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = fr
	*(*int32)(unsafe.Add(a, uint32(cQ)+16)) = pJ
	*(*int32)(unsafe.Add(a, uint32(cQ)+20)) = pI
	ya = m.G2
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = yc + 24
	pL = 0
	goto K
g2:
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE - 24
	xF = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(xF)))
	xG = *(*int32)(unsafe.Add(a, uint32(cP)))
	xH = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	xI = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	xJ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	xK = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	xL = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	fp = xG
	fq = xH
	ll = xI
	fr = xJ
	lm = xK
	pB = xL
	goto g3
g4:
	dB = pB
	goto g5
g6:
	xO = m.G2
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = xQ - 4
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	ln = xT
	goto g7
g8:
	lo = 0
	m.StepsLeft = b - 1
	xV = Fn8653(m, fp, fr, lo, lo)
	a = m.M
	b = m.StepsLeft
	xW = m.G1
	if xW == 1 {
		pH = fq
		pI = dB
		pJ = lm
		pK = lo
		goto L
	}
	bq = xV
	goto g9
ha:
	switch bq - 2 {
	case 0, 8:
		pE = dB
		goto hf
	default:
	}
	if bq == 0 {
		goto M
	}
	if bq&3 != 0 {
		goto M
	}
	xY = *(*int32)(unsafe.Add(a, uint32(bq)))
	lp = dB
	lq = xY & 31
N:
	if lq != fq {
		goto hg
	}
	pE = bq
hf:
	pL = pE
	goto K
hg:
	m.StepsLeft = b - 1
	x0 = Fn7837(m, fr)
	a = m.M
	b = m.StepsLeft
	lr = x0
	pF = lp
	goto hb
M:
	pD = 1
	dC = base.I32_rotl(bq, int32(31))
	if base.B2i32(uint32(dC) <= 5)&(int32(base.Ui32(int32(43))>>(uint(dC)%32))&pD) == 0 {
		lp = dC
		lq = bq&pD | 20
		goto N
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(dC<<2)+uint32(_consts[43])))
	lp = dC
	lq = xZ
	goto N
hc:
	m.StepsLeft = b - 1
	Fn3934(m, fp, ll, lr, bq)
	a = m.M
	b = m.StepsLeft
	pG = 1
	x2 = m.G1
	if x2 == pG {
		pH = lr
		pI = pF
		pJ = bq
		pK = pG
		goto L
	}
	goto hd
he:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	pM = base.B2i32(cR == 2)
	if cR == 2 {
		lC = pM
		lD = cR
		goto bp
	}
	dL = pM
	bO = ak
	ah = cR
	goto e
bl:
	lu = 0
	yg = m.G1
	if yg == 2 {
		goto hh
	}
	fs = ak
	ft = 5
	lv = 16859653
	fu = 3377
	lw = lu
	pN = lu
hi:
	yr = m.G1
	if yr != 0 {
		goto hj
	}
	dD = 2
hk:
	ys = m.G1
	if ys == 2 {
		goto hl
	}
	lx = lu
hm:
	yz = m.G1
	pO = 0
	if base.B2i32(yz == pO)|base.B2i32(lx == pO) != 0 {
		goto hn
	}
	br = lw
ho:
	yC = m.G1
	if yC == 0 {
		goto hp
	}
	lB = ft
	pR = dD
hq:
	yG = m.G1
	if base.B2i32(yG == 0)|base.B2i32(lx == 1) != 0 {
		goto hr
	}
hs:
	yI = m.G1
	if yI == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	yS = m.G1
	if yS == 1 {
		q = ls
		r = bh
		s = c
		t = bi
		u = ak
		v = lt
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 8
		goto a
	}
	dF = pX
	goto bm
P:
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = pW
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN + 4
	yO = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = fs
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = pT
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = lv
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = pV
	*(*int32)(unsafe.Add(a, uint32(cT)+20)) = pU
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR + 24
	pX = 0
	goto O
hh:
	yh = m.G2
	yi = m.G2
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = yj - 24
	yk = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(yk)))
	yl = *(*int32)(unsafe.Add(a, uint32(cS)))
	ym = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	yo = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	yp = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	yq = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	fs = yl
	ft = ym
	lv = yn
	fu = yo
	lw = yp
	pN = yq
	goto hi
hj:
	dD = pN
	goto hk
hl:
	yt = m.G2
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = yv - 4
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	lx = yy
	goto hm
hn:
	ly = 0
	m.StepsLeft = b - 1
	yA = Fn8653(m, fs, fu, ly, ly)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		pT = ft
		pU = dD
		pV = lw
		pW = ly
		goto P
	}
	br = yA
	goto ho
hp:
	switch br - 2 {
	case 0, 8:
		pQ = dD
		goto hu
	default:
	}
	if br == 0 {
		goto Q
	}
	if br&3 != 0 {
		goto Q
	}
	yD = *(*int32)(unsafe.Add(a, uint32(br)))
	lz = dD
	lA = yD & 31
R:
	if lA != ft {
		goto hv
	}
	pQ = br
hu:
	pX = pQ
	goto O
hv:
	m.StepsLeft = b - 1
	yF = Fn7837(m, fu)
	a = m.M
	b = m.StepsLeft
	lB = yF
	pR = lz
	goto hq
Q:
	pP = 1
	dE = base.I32_rotl(br, int32(31))
	if base.B2i32(uint32(dE) <= 5)&(int32(base.Ui32(int32(43))>>(uint(dE)%32))&pP) == 0 {
		lz = dE
		lA = br&pP | 20
		goto R
	}
	yE = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[43])))
	lz = dE
	lA = yE
	goto R
hr:
	m.StepsLeft = b - 1
	Fn3934(m, fs, lv, lB, br)
	a = m.M
	b = m.StepsLeft
	pS = 1
	yH = m.G1
	if yH == pS {
		pT = lB
		pU = pR
		pV = br
		pW = pS
		goto P
	}
	goto hs
ht:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	yU = base.B2i32(dF != 2)
	if dF != 2 {
		dL = yU
		bO = ak
		ah = dF
		goto e
	}
	pY = 2
	pZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	p0 = base.B2i32(pZ&31 == 6)
	if pZ&31 == 6 {
		dL = p0
		bO = ak
		ah = pY
		goto e
	}
	p1 = p0
	p2 = pY
	goto bo
bq:
	m.StepsLeft = b - 1
	Fn3890(m, ak, 6)
	a = m.M
	b = m.StepsLeft
	yW = m.G1
	if yW == 1 {
		q = lC
		r = bh
		s = c
		t = bi
		u = ak
		v = lD
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 9
		goto a
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	p5 = 0
	dG = *(*int32)(unsafe.Add(a, _consts[44]))
	yZ = base.B2i32(dG == 2)
	if dG == 2 {
		fQ = yZ
		fR = bh
		bQ = bi
		aQ = p5
		ax = dG
		goto h
	}
	fv = base.B2i32(dG == 0)
	dH = p5
	cm = dG
	goto bv
bw:
	if fv != 0 {
		lE = fv
		goto S
	}
	p6 = cm & 3
	if p6 != 0 {
		lE = p6
		goto S
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	p8 = base.B2i32(uint32(p7&31-5) < 2)
	if uint32(p7&31-5) < 2 {
		fB = p8
		fC = cm
		goto r
	}
	lE = p8
S:
	fw = lE
	goto bx
by:
	lF = 0
	y2 = m.G1
	if y2 == 2 {
		goto hw
	}
	fx = cm
	fy = 5
	lG = 16859653
	fz = 3377
	lH = lF
	p9 = lF
hx:
	zd = m.G1
	if zd != 0 {
		goto hy
	}
	dI = 2
hz:
	ze = m.G1
	if ze == 2 {
		goto hA
	}
	lI = lF
hB:
	zl = m.G1
	qa = 0
	if base.B2i32(zl == qa)|base.B2i32(lI == qa) != 0 {
		goto hC
	}
	bs = lH
hD:
	zo = m.G1
	if zo == 0 {
		goto hE
	}
	lM = fy
	qd = dI
hF:
	zs = m.G1
	if base.B2i32(zs == 0)|base.B2i32(lI == 1) != 0 {
		goto hG
	}
hH:
	zu = m.G1
	if zu == 0 {
		goto hI
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	zE = m.G1
	if zE == 1 {
		q = fw
		r = bh
		s = c
		t = bi
		u = dH
		v = cm
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 10
		goto a
	}
	dK = qj
	goto bz
U:
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zw))) = qi
	zx = m.G2
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = zz + 4
	zA = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(zA)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = fx
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = qf
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = lG
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = fz
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = qh
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = qg
	zB = m.G2
	zC = m.G2
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(zB))) = zD + 24
	qj = 0
	goto T
hw:
	y3 = m.G2
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	*(*int32)(unsafe.Add(a, uint32(y3))) = y5 - 24
	y6 = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(y6)))
	y7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	y8 = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	y9 = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	za = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	zb = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	zc = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	fx = y7
	fy = y8
	lG = y9
	fz = za
	lH = zb
	p9 = zc
	goto hx
hy:
	dI = p9
	goto hz
hA:
	zf = m.G2
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = zh - 4
	zi = m.G2
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	lI = zk
	goto hB
hC:
	lJ = 0
	m.StepsLeft = b - 1
	zm = Fn8653(m, fx, fz, lJ, lJ)
	a = m.M
	b = m.StepsLeft
	zn = m.G1
	if zn == 1 {
		qf = fy
		qg = dI
		qh = lH
		qi = lJ
		goto U
	}
	bs = zm
	goto hD
hE:
	switch bs - 2 {
	case 0, 8:
		qc = dI
		goto hJ
	default:
	}
	if bs == 0 {
		goto V
	}
	if bs&3 != 0 {
		goto V
	}
	zp = *(*int32)(unsafe.Add(a, uint32(bs)))
	lK = dI
	lL = zp & 31
W:
	if lL != fy {
		goto hK
	}
	qc = bs
hJ:
	qj = qc
	goto T
hK:
	m.StepsLeft = b - 1
	zr = Fn7837(m, fz)
	a = m.M
	b = m.StepsLeft
	lM = zr
	qd = lK
	goto hF
V:
	qb = 1
	dJ = base.I32_rotl(bs, int32(31))
	if base.B2i32(uint32(dJ) <= 5)&(int32(base.Ui32(int32(43))>>(uint(dJ)%32))&qb) == 0 {
		lK = dJ
		lL = bs&qb | 20
		goto W
	}
	zq = *(*int32)(unsafe.Add(a, uint32(dJ<<2)+uint32(_consts[43])))
	lK = dJ
	lL = zq
	goto W
hG:
	m.StepsLeft = b - 1
	Fn3934(m, fx, lG, lM, bs)
	a = m.M
	b = m.StepsLeft
	qe = 1
	zt = m.G1
	if zt == qe {
		qf = lM
		qg = qd
		qh = bs
		qi = qe
		goto U
	}
	goto hH
hI:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	switch dK {
	case 0, 2:
	default:
		fB = fw
		fC = dK
		goto r
	}
	zG = *(*int32)(unsafe.Add(a, _consts[45]))
	fA = zG
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3887(m, fA, 16831812, 0)
	a = m.M
	b = m.StepsLeft
	zI = m.G1
	if zI == 1 {
		q = fA
		r = bh
		s = c
		t = bi
		u = dH
		v = dK
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 11
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	qk = 1
	m.StepsLeft = b - 1
	Fn3898(m, qk, 16866129, 0)
	a = m.M
	b = m.StepsLeft
	zL = m.G1
	if zL == qk {
		q = fB
		r = bh
		s = c
		t = bi
		u = dH
		v = fC
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 12
		goto a
	}
	goto bG
bH:
	ql = *(*int32)(unsafe.Add(a, uint32(ah)))
	fD = ql
	bC = base.B2i32(ql&31 != 6)
	goto bI
bJ:
	qm = zN
	goto bK
bL:
	zO = m.G1
	if base.B2i32(zO == 0)|base.B2i32(j == 13) != 0 {
		goto hL
	}
	qz = fD
hM:
	An = m.G1
	if An == 0 {
		goto hN
	}
	bP = qz
	fG = bi
hO:
	Ap = m.G1
	if base.B2i32(Ap == 0)|base.B2i32(j == 14) != 0 {
		goto hP
	}
	fH = bO
hQ:
	As = m.G1
	if As == 0 {
		goto hR
	}
	dN = bP
	qA = fG
	cW = fH
	goto bM
hL:
	lN = 0
	zP = m.G1
	if zP == 2 {
		goto hS
	}
	dM = ah
	qo = lN
hT:
	zW = m.G1
	if zW == 2 {
		goto hU
	}
	qp = lN
hV:
	z3 = m.G1
	if z3 == 0 {
		goto hW
	}
	qr = lN
	fE = qo
hX:
	z4 = m.G1
	if z4 == 0 {
		goto hY
	}
	fF = dM
hZ:
	z8 = m.G1
	qu = 0
	if base.B2i32(z8 == qu)|base.B2i32(qp == qu) != 0 {
		goto h0
	}
h1:
	Aa = m.G1
	if Aa == 0 {
		goto h2
	}
	qw = fF
h3:
	Ab = m.G1
	if Ab == 0 {
		goto h4
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Am = m.G1
	if Am == 1 {
		q = fD
		r = bC
		s = c
		t = bi
		u = bO
		v = ah
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 13
		goto a
	}
	qz = qy
	goto hM
hS:
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS - 8
	zT = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(zT)))
	zU = *(*int32)(unsafe.Add(a, uint32(qn)))
	zV = *(*int32)(unsafe.Add(a, uint32(qn)+4))
	dM = zU
	qo = zV
	goto hT
h5:
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ae))) = qv
	Af = m.G2
	Ag = m.G2
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)))
	*(*int32)(unsafe.Add(a, uint32(Af))) = Ah + 4
	Ai = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = fF
	*(*int32)(unsafe.Add(a, uint32(qx)+4)) = fE
	Aj = m.G2
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Al + 8
	qy = 0
	goto X
hU:
	zX = m.G2
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zZ - 4
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	qp = z2
	goto hV
hW:
	qq = *(*int32)(unsafe.Add(a, uint32(dM)))
	qr = base.B2i32(qq&131072 == 0)
	fE = qq
	goto hX
hY:
	if qr != 0 {
		goto Y
	}
	lO = *(*int32)(unsafe.Add(a, uint32(dM+12)))
	if lO == 0 {
		goto Y
	}
	qs = lO + 16
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(lO)+1)))
	if z5&32 != 0 {
		goto h6
	}
	qt = qs
h7:
	if qt != 0 {
		qw = dM
		goto h3
	}
Y:
	z7 = *(*int32)(unsafe.Add(a, _consts[45]))
	fF = z7
	goto hZ
h6:
	z6 = *(*int32)(unsafe.Add(a, uint32(qs)))
	qt = z6
	goto h7
h0:
	qv = 0
	m.StepsLeft = b - 1
	Fn3887(m, fF, 16831888, qv)
	a = m.M
	b = m.StepsLeft
	z9 = m.G1
	if z9 == 1 {
		goto h5
	}
	goto h1
h2:
	base.Wasm_trap_unreachable()
	for {
	}
h4:
	Ac = *(*int32)(unsafe.Add(a, uint32(qw+72)))
	qy = Ac&7 | (int32(uint32(fE)>>13)&32 | int32(uint32(fE)>>12)&16)
	goto X
hN:
	Ao = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	bP = Ao
	fG = ah
	goto hO
hP:
	m.StepsLeft = b - 1
	Aq = Fn7553(m, bP, 2)
	a = m.M
	b = m.StepsLeft
	Ar = m.G1
	if Ar == 1 {
		q = bP
		r = bC
		s = c
		t = fG
		u = bO
		v = ah
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 14
		goto a
	}
	fH = Aq
	goto hQ
hR:
	if fH != 0 {
		fQ = bP
		fR = bC
		bQ = fG
		aQ = fH
		ax = ah
		goto h
	}
	fQ = bP
	fR = bC
	bQ = bP
	aQ = 1
	ax = bP
	goto h
bN:
	fI = qA
	goto bO
bP:
	if fI != 0 {
		qL = dN
		fP = bC
		cX = fI
		goto b1
	}
	qB = 127
	qC = int32(uint32(dN)>>22) & qB
	fJ = base.B2i32(qC != qB)
	fK = qC
	goto bQ
bR:
	qD = Av
	goto bS
bT:
	Aw = m.G1
	if base.B2i32(Aw == 0)|base.B2i32(j == 15) != 0 {
		goto h8
	}
	qE = fK
h9:
	fL = qE
	goto bU
h8:
	m.StepsLeft = b - 1
	Ax = Fn3462(m, ah)
	a = m.M
	b = m.StepsLeft
	Ay = m.G1
	if Ay == 1 {
		q = fJ
		r = bC
		s = c
		t = fK
		u = cW
		v = ah
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 15
		goto a
	}
	qE = Ax
	goto h9
bV:
	qF = ah + 16
	qG = 0
	if fL < qG {
		lP = qG
		goto Z
	}
	qH = fL & 16777215
	AA = *(*int32)(unsafe.Add(a, _consts[41]))
	if AA <= qH {
		lP = 0
		goto Z
	}
	AB = *(*int32)(unsafe.Add(a, uint32(qH<<4)+uint32(_consts[42])))
	lP = AB
Z:
	AC = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if AD&32 != 0 {
		goto ia
	}
	qI = qF
ib:
	fM = qI
	fN = AC
	fO = lP
	goto bW
ia:
	AE = *(*int32)(unsafe.Add(a, uint32(qF)))
	qI = AE
	goto ib
bX:
	m.StepsLeft = b - 1
	AG = Fn7430(m, fM, fN, fO)
	a = m.M
	b = m.StepsLeft
	AH = m.G1
	if AH == 1 {
		q = fM
		r = fN
		s = c
		t = fO
		u = cW
		v = ah
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 16
		goto a
	}
	lQ = AG
	goto bY
bZ:
	AJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	qJ = lQ | AJ&-3145729
	*(*int32)(unsafe.Add(a, uint32(ah))) = qJ
	qK = qJ
	goto b0
b2:
	qM = base.B2i32(cX == 3145728)
	if cX == 3145728 {
		nT = qM
		nU = fP
		nV = c
		nW = cX
		nX = cW
		hY = ah
		nY = U
		nZ = av
		n0 = ac
		n1 = Y
		n2 = ad
		n3 = S
		n4 = aw
		n5 = f
		n6 = aa
		n7 = ae
		n8 = af
		n9 = e
		oa = V
		ob = W
		oc = X
		od = o
		oe = p
		of = k
		og = l
		goto f2
	}
	lR = qM
	goto b3
b4:
	qN = 1
	m.StepsLeft = b - 1
	AM = Fn7553(m, ah, qN)
	a = m.M
	b = m.StepsLeft
	AN = m.G1
	if AN == qN {
		q = lR
		r = fP
		s = c
		t = cX
		u = cW
		v = ah
		w = U
		x = av
		y = ac
		z = Y
		A = ad
		B = S
		C = aw
		D = f
		E = aa
		F = ae
		G = af
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 17
		goto a
	}
	qO = AM
	goto b5
b6:
	qP = cX
	goto b7
b8:
	lS = c + 16
	fS = 0
	qQ = *(*int32)(unsafe.Add(a, uint32(c)))
	qR = base.B2i32(qQ&8192 == fS)
	if qR == fS {
		goto ic
	}
	lT = lS
id:
	qS = c + 12
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	cn = qQ
	co = qS
	bj = qR
	d = lT
	bk = fS - (base.B2i32(e != fS) | base.B2i32(f != 2))
	g = lS
	i = qT
	n = qT + lT
	goto b9
ic:
	AQ = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = AQ
	goto id
ca:
	switch aQ - 1 {
	case 0:
		gc = cn
		r1 = co
		bc = bQ
		ml = aQ
		ar = ax
		d0 = U
		r2 = bj
		r3 = Y
		b3 = bk
		b4 = aa
		b5 = V
		b6 = W
		b7 = X
		goto da
	case 1:
		tq = cn
		gV = co
		dc = bQ
		ee = aQ
		al = ax
		dd = U
		ef = bj
		tr = Y
		eg = bk
		eh = S
		ei = aa
		ej = V
		ek = W
		el = X
		goto ex
	case 2:
		mC = cn
		mD = co
		mE = bQ
		cb = aQ
		cc = ax
		bJ = U
		cd = bj
		sN = Y
		ce = bk
		a3 = S
		cf = aa
		a4 = V
		a5 = W
		a6 = X
		goto dS
	default:
	}
	fT = 0
	goto cb
cc:
	qU = AS
	goto cd
ce:
	AT = m.G1
	if base.B2i32(AT == 0)|base.B2i32(j == 18) != 0 {
		goto ie
	}
	q8 = fT
ig:
	BE = m.G1
	if BE != 0 {
		goto ih
	}
	BF = *(*int32)(unsafe.Add(a, uint32(c)))
	q9 = BF
ii:
	dS = q9
	an = q8
	goto cf
ie:
	cY = 0
	AU = m.G1
	if AU == 2 {
		goto ij
	}
	qV = cY
	qW = cY
	qX = cY
	lU = cY
	fU = cY
ik:
	A4 = m.G1
	if A4 == 2 {
		goto il
	}
	fV = cY
im:
	Bb = m.G1
	if Bb == 0 {
		goto in
	}
	dP = qV
	fW = qW
	fX = qX
io:
	Bf = m.G1
	if fW != 0 {
		goto ip
	}
	qZ = 1
iq:
	if qZ != 0 {
		goto ir
	}
	fY = dP
is:
	Bk = m.G1
	if Bk == 0 {
		goto it
	}
	fZ = fW
iu:
	Bl = m.G1
	if base.B2i32(Bl == 0)|base.B2i32(fV == 1) != 0 {
		goto iv
	}
	dQ = fY
iw:
	Bo = m.G1
	if Bo == 0 {
		goto ix
	}
	lW = fZ
	lX = fU
iy:
	Bp = m.G1
	if base.B2i32(Bp == 0)|base.B2i32(fV == 2) != 0 {
		goto iz
	}
	q5 = lU
iA:
	Bs = m.G1
	if Bs == 0 {
		goto iB
	}
iC:
	q6 = dQ
iD:
	Bt = m.G1
	if Bt == 0 {
		goto iE
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	BD = m.G1
	if BD == 1 {
		q = cn
		r = co
		s = c
		t = bQ
		u = aQ
		v = ax
		w = U
		x = bj
		y = d
		z = fT
		A = bk
		B = S
		C = g
		D = f
		E = aa
		F = i
		G = n
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 18
		goto a
	}
	q8 = q7
	goto ig
ij:
	AV = m.G2
	AW = m.G2
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	*(*int32)(unsafe.Add(a, uint32(AV))) = AX - 20
	AY = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(AY)))
	AZ = *(*int32)(unsafe.Add(a, uint32(dO)))
	A0 = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	A1 = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	A2 = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	A3 = *(*int32)(unsafe.Add(a, uint32(dO)+16))
	qV = AZ
	qW = A0
	qX = A1
	lU = A3
	fU = A2
	goto ik
j:
	Bu = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	*(*int32)(unsafe.Add(a, uint32(Bv))) = l4
	Bw = m.G2
	Bx = m.G2
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	*(*int32)(unsafe.Add(a, uint32(Bw))) = By + 4
	Bz = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = lY
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = lZ
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(dR)+16)) = lU
	BA = m.G2
	BB = m.G2
	BC = *(*int32)(unsafe.Add(a, uint32(BB)))
	*(*int32)(unsafe.Add(a, uint32(BA))) = BC + 20
	q7 = 0
	goto aa
il:
	A5 = m.G2
	A6 = m.G2
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	*(*int32)(unsafe.Add(a, uint32(A5))) = A7 - 4
	A8 = m.G2
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	fV = Ba
	goto im
in:
	Bc = m.G0
	qY = Bc - 16
	m.G0 = qY
	Bd = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Be = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	dP = Bd
	fW = base.B2i32(Be == 0)
	fX = qY
	goto io
ip:
	qZ = Bf
	goto iq
ir:
	Bg = m.G1
	q0 = 0
	if base.B2i32(Bg == q0)|base.B2i32(fV == q0) != 0 {
		goto iF
	}
	lV = dP
iG:
	Bj = m.G1
	if Bj == 0 {
		q6 = lV
		goto iD
	}
	fY = lV
	goto is
iF:
	m.StepsLeft = b - 1
	Bh = Fn4357(m, dP, 8199, 24)
	a = m.M
	b = m.StepsLeft
	Bi = m.G1
	if Bi == 1 {
		lY = dP
		lZ = fW
		l3 = fU
		l4 = 0
		goto j
	}
	lV = Bh
	goto iG
it:
	q1 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(fX)+12)) = q1
	fZ = q1
	goto iu
iv:
	m.StepsLeft = b - 1
	Bm = Fn4356(m, fZ, fY, 7, 24)
	a = m.M
	b = m.StepsLeft
	q2 = 1
	Bn = m.G1
	if Bn == q2 {
		lY = fY
		lZ = fZ
		l3 = fU
		l4 = q2
		goto j
	}
	dQ = Bm
	goto iw
ix:
	q3 = dQ + 20
	*(*int32)(unsafe.Add(a, uint32(q3))) = 0
	q4 = dQ + 12
	*(*int64)(unsafe.Add(a, uint32(q4))) = 0
	lW = q3
	lX = q4
	goto iy
iz:
	m.StepsLeft = b - 1
	Bq = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	Br = m.G1
	if Br == 1 {
		lY = dQ
		lZ = lW
		l3 = lX
		l4 = 2
		goto j
	}
	q5 = Bq
	goto iA
iB:
	*(*int32)(unsafe.Add(a, uint32(lX))) = 0
	*(*int32)(unsafe.Add(a, uint32(lW))) = q5
	goto iC
iE:
	m.G0 = fX + 16
	q7 = q6
	goto aa
ih:
	q9 = cn
	goto ii
cg:
	dT = bQ
	goto ch
ci:
	if dT != 0 {
		rj = dS
		dU = co
		cZ = dT
		goto cu
	}
	ra = 127
	rb = int32(uint32(dS)>>22) & ra
	f0 = rb
	f1 = base.B2i32(rb != ra)
	goto cj
ck:
	rc = BI
	goto cl
cm:
	BJ = m.G1
	if base.B2i32(BJ == 0)|base.B2i32(j == 19) != 0 {
		goto iH
	}
	rd = f0
iI:
	f2 = rd
	goto cn
iH:
	m.StepsLeft = b - 1
	BK = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	BL = m.G1
	if BL == 1 {
		q = f0
		r = f1
		s = c
		t = dT
		u = aQ
		v = ax
		w = U
		x = bj
		y = d
		z = an
		A = bk
		B = S
		C = g
		D = f
		E = aa
		F = i
		G = n
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 19
		goto a
	}
	rd = BK
	goto iI
co:
	re = 0
	if f2 < re {
		l5 = re
		goto ab
	}
	rf = f2 & 16777215
	BN = *(*int32)(unsafe.Add(a, _consts[41]))
	if BN <= rf {
		l5 = 0
		goto ab
	}
	BO = *(*int32)(unsafe.Add(a, uint32(rf<<4)+uint32(_consts[42])))
	l5 = BO
ab:
	BP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if BQ&32 != 0 {
		goto iJ
	}
	rg = g
iK:
	f3 = rg
	f4 = BP
	f5 = l5
	goto cp
iJ:
	BR = *(*int32)(unsafe.Add(a, uint32(g)))
	rg = BR
	goto iK
cq:
	m.StepsLeft = b - 1
	BT = Fn7430(m, f3, f4, f5)
	a = m.M
	b = m.StepsLeft
	BU = m.G1
	if BU == 1 {
		q = f3
		r = f4
		s = c
		t = f5
		u = aQ
		v = ax
		w = U
		x = bj
		y = d
		z = an
		A = bk
		B = S
		C = g
		D = f
		E = aa
		F = i
		G = n
		H = e
		I = V
		J = W
		K = h
		L = X
		N = o
		O = p
		P = k
		Q = l
		R = 20
		goto a
	}
	l6 = BT
	goto cr
cs:
	BW = *(*int32)(unsafe.Add(a, uint32(c)))
	rh = l6 | BW&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = rh
	ri = rh
	goto ct
cv:
	l7 = rj
	goto cw
cx:
	if l7 == 0 {
		goto iL
	}
	if uint32(n) <= uint32(d) {
		goto iM
	}
	l8 = 0
	rk = l8
	rl = 1
	rm = l8
	rn = d
	ro = l8
	bR = c + 12
	bS = base.B2i32(f != 2)
	goto cy
iL:
	BZ = base.B2i32(uint32(d) < uint32(n))
	if uint32(d) < uint32(n) {
		rC = BZ
		rD = dU
		rE = cZ
		rF = aQ
		rG = U
		rH = bj
		rI = bk
		rJ = aa
		rK = V
		rL = W
		bW = X
		goto cO
	}
	ap = 0
	a8 = dU
	a9 = cZ
	aB = aQ
	aC = ax
	aD = U
	aE = bj
	aq = an
	az = bk
	aF = S
	aG = aa
	aH = V
	aI = W
	aJ = X
	aK = o
	aL = k
	aM = l
	goto b
iM:
	ap = 0
	a8 = dU
	a9 = cZ
	aB = aQ
	aC = ax
	aD = U
	aE = bj
	aq = an
	az = bk
	aF = S
	aG = aa
	aH = V
	aI = W
	aJ = X
	aK = o
	aL = k
	aM = l
	goto b
cA:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(bt+d))))
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(rr)+uint32(_consts[46]))))
	mb = base.B2i32(l9 == 0)
	bE = ma + 1
	c0 = rr + 18074656
	bV = B1
	goto cB
cC:
	if mb != 0 {
		f8 = base.B2i32(bV&255 == 0)
		goto cD
	}
	c1 = bE - d
	rs = 0
	rt = base.B2i32(bV&255 == rs)
	if rt == rs {
		goto iN
	}
	f6 = 0
	f7 = base.B2i32(f != 2)
	if f7 == f6 {
		goto iO
	}
	ru = base.B2i32(bb < e)
	if bb < e {
		cp = bT
		cq = f6
		dW = ru
		cr = f7
		cs = bD
		ct = bb
		cu = c1
		goto f
	}
	ap = bT
	a8 = f6
	a9 = bt
	aB = bE
	aC = ax
	aD = ru
	aE = f7
	aq = an
	az = bD
	aF = S
	aG = bb
	aH = c1
	aI = bR
	aJ = bS
	aK = o
	aL = k
	aM = l
	goto b
iN:
	cp = c1
	cq = 1
	dW = c1
	cr = rt
	cs = bD
	ct = bb
	cu = bU
	goto f
iO:
	cp = bT
	cq = f6
	dW = c1
	cr = f7
	cs = bD
	ct = bb
	cu = c1
	goto f
cE:
	if f8 != 0 {
		rx = f8
		ry = bD
		goto cJ
	}
	c2 = bU - bT
	goto cF
cG:
	m.StepsLeft = b - 1
	B5 = Fn7554(m, an, c, bT, c2, bD)
	a = m.M
	b = m.StepsLeft
	B6 = m.G1
	if B6 == 1 {
		q = bT
		r = c2
		s = c
		t = bt
		u = bE
		v = ax
		w = c0
		x = bV
		y = d
		z = an
		A = bD
		B = S
		C = g
		D = f
		E = bb
		F = i
		G = n
		H = e
		I = bU
		J = bR
		K = h
		L = bS
		N = o
		O = p
		P = k
		Q = l
		R = 21
		goto a
	}
	dV = B5
	goto cH
cI:
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if B8&32 != 0 {
		goto iP
	}
	mc = g
iQ:
	Ca = base.B2i32(mc != d)
	if mc != d {
		on = Ca
		h1 = c2
		h2 = c
		h3 = bt
		h4 = bE
		h5 = j
		h6 = ax
		h7 = c0
		h8 = bV
		h9 = d
		ia = an
		ib = dV
		ic = S
		id = g
		ie = f
		ig = bb
		ih = i
		ii = n
		ij = e
		ik = bU
		il = bR
		im = h
		in = bS
		io = o
		ip = p
		iq = k
		ir = l
		goto z
	}
	rv = *(*int32)(unsafe.Add(a, uint32(bR)))
	Cb = base.B2i32(i != rv)
	if i != rv {
		on = Cb
		h1 = c2
		h2 = c
		h3 = bt
		h4 = bE
		h5 = j
		h6 = ax
		h7 = c0
		h8 = bV
		h9 = d
		ia = an
		ib = dV
		ic = S
		id = g
		ie = f
		ig = bb
		ih = i
		ii = n
		ij = e
		ik = bU
		il = bR
		im = h
		in = bS
		io = o
		ip = p
		iq = k
		ir = l
		goto z
	}
	rw = 1
	cp = bt + rw
	cq = rw
	dW = c0
	cr = bV
	cs = dV
	ct = bb + bS
	cu = bU
	goto f
iP:
	B9 = *(*int32)(unsafe.Add(a, uint32(g)))
	mc = B9
	goto iQ
cK:
	rz = 0
	rA = bt + 1
	goto cL
cM:
	f9 = bt + 1
	rB = base.B2i32(i != f9)
	if i != f9 {
		bT = cp
		l9 = cq
		bt = f9
		ma = bE
		rp = rB
		rq = cr
		bD = cs
		bb = ct
		bU = cu
		goto cz
	}
	md = f9
	me = rB
	goto cN
cP:
	rM = 0
	rN = rM
	rO = 1
	rP = d
	rQ = rM
	bF = c + 12
	bG = base.B2i32(f != 2)
	goto cQ
cS:
	gb = rR
	goto cT
cU:
	m.StepsLeft = b - 1
	Ci = Fn3505(m, dX, n, gb, p)
	a = m.M
	b = m.StepsLeft
	Cj = m.G1
	if Cj == 1 {
		q = bH
		r = ga
		s = c
		t = dX
		u = mf
		v = cv
		w = bl
		x = gb
		y = d
		z = an
		A = bm
		B = S
		C = g
		D = f
		E = aZ
		F = i
		G = n
		H = e
		I = bF
		J = bG
		K = h
		L = bW
		N = o
		O = p
		P = k
		Q = l
		R = 22
		goto a
	}
	a0 = Ci
	goto cV
cW:
	rS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	mg = base.B2i32(ga == 0)
	a1 = rS + dX
	c3 = rS
	goto cX
cY:
	if mg != 0 {
		mi = base.B2i32(uint32(a0-9) < 5)
		goto cZ
	}
	bI = a1 - d
	rT = 1
	rU = base.B2i32(5 <= uint32(a0-9))
	if rU == 0 {
		goto iR
	}
	dY = base.B2i32(a0 != 32)
	if dY == 0 {
		goto iS
	}
	mh = 0
	if f == 2 {
		goto iT
	}
	if e <= aZ {
		ap = bH
		a8 = mh
		a9 = a1
		aB = a0
		aC = dY
		aD = bl
		aE = bI
		aq = an
		az = bm
		aF = S
		aG = aZ
		aH = bF
		aI = bG
		aJ = bW
		aK = o
		aL = k
		aM = l
		goto b
	}
	bX = bH
	bY = mh
	bZ = dY
	b0 = bI
	c5 = bI
	b1 = bm
	b2 = aZ
	goto c
iR:
	bX = bI
	bY = rT
	bZ = rU
	b0 = bl
	c5 = bI
	b1 = bm
	b2 = aZ
	goto c
iS:
	bX = bI
	bY = rT
	bZ = dY
	b0 = bl
	c5 = bI
	b1 = bm
	b2 = aZ
	goto c
iT:
	bX = bH
	bY = mh
	bZ = dY
	b0 = bI
	c5 = bI
	b1 = bm
	b2 = aZ
	goto c
c0:
	if mi == 0 {
		goto iU
	}
iV:
	c4 = bl - bH
	goto c1
iU:
	Cn = base.B2i32(a0 != 32)
	if a0 != 32 {
		rW = Cn
		rX = bm
		goto c5
	}
	goto iV
c2:
	m.StepsLeft = b - 1
	Cp = Fn7554(m, an, c, bH, c4, bm)
	a = m.M
	b = m.StepsLeft
	Cq = m.G1
	if Cq == 1 {
		q = bH
		r = c4
		s = c
		t = a1
		u = a0
		v = cv
		w = bl
		x = c3
		y = d
		z = an
		A = bm
		B = S
		C = g
		D = f
		E = aZ
		F = i
		G = n
		H = e
		I = bF
		J = bG
		K = h
		L = bW
		N = o
		O = p
		P = k
		Q = l
		R = 23
		goto a
	}
	dZ = Cp
	goto c3
c4:
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Cs&32 != 0 {
		goto iW
	}
	mj = g
iX:
	Cu = base.B2i32(mj != d)
	if mj != d {
		oo = Cu
		it = c4
		iu = c
		iv = a1
		iw = a0
		ix = j
		iy = cv
		iz = bl
		iA = c3
		iB = d
		iC = an
		iD = dZ
		iE = S
		iF = g
		iG = f
		iH = aZ
		iI = i
		iJ = n
		iK = e
		iL = bF
		iM = bG
		iN = h
		iO = bW
		iP = o
		iQ = p
		iR = k
		iS = l
		goto A
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bF)))
	Cv = base.B2i32(i != rV)
	if i != rV {
		oo = Cv
		it = c4
		iu = c
		iv = a1
		iw = a0
		ix = j
		iy = cv
		iz = bl
		iA = c3
		iB = d
		iC = an
		iD = dZ
		iE = S
		iF = g
		iG = f
		iH = aZ
		iI = i
		iJ = n
		iK = e
		iL = bF
		iM = bG
		iN = h
		iO = bW
		iP = o
		iQ = p
		iR = k
		iS = l
		goto A
	}
	bX = a1 - d
	bY = 1
	bZ = cv
	b0 = bl
	c5 = c3
	b1 = dZ
	b2 = aZ + bG
	goto c
iW:
	Ct = *(*int32)(unsafe.Add(a, uint32(g)))
	mj = Ct
	goto iX
c6:
	rY = 0
	rZ = a1 - d
	goto c7
c8:
	r0 = base.B2i32(uint32(a1) < uint32(n))
	if uint32(a1) < uint32(n) {
		bH = bX
		ga = bY
		dX = a1
		mf = a0
		cv = bZ
		bl = b0
		rR = r0
		bm = b1
		aZ = b2
		goto cR
	}
	mk = r0
	goto c9
db:
	r4 = bc + 16
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+1)))
	if CA&32 != 0 {
		goto iY
	}
	r5 = r4
iZ:
	CC = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	ao = CC
	as = r5
	gd = 0
	goto dc
iY:
	CB = *(*int32)(unsafe.Add(a, uint32(r4)))
	r5 = CB
	goto iZ
dd:
	r6 = CD
	goto de
df:
	CE = m.G1
	if base.B2i32(CE == 0)|base.B2i32(j == 24) != 0 {
		goto i0
	}
	sk = gd
i1:
	Dp = m.G1
	if Dp != 0 {
		goto i2
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(c)))
	sl = Dq
i3:
	d5 = sl
	aO = sk
	goto dg
i0:
	c6 = 0
	CF = m.G1
	if CF == 2 {
		goto i4
	}
	r7 = c6
	r8 = c6
	r9 = c6
	mm = c6
	ge = c6
i5:
	CP = m.G1
	if CP == 2 {
		goto i6
	}
	gf = c6
i7:
	CW = m.G1
	if CW == 0 {
		goto i8
	}
	d2 = r7
	gg = r8
	gh = r9
i9:
	C0 = m.G1
	if gg != 0 {
		goto ja
	}
	sb = 1
jb:
	if sb != 0 {
		goto jc
	}
	gi = d2
jd:
	C5 = m.G1
	if C5 == 0 {
		goto je
	}
	gj = gg
jf:
	C6 = m.G1
	if base.B2i32(C6 == 0)|base.B2i32(gf == 1) != 0 {
		goto jg
	}
	d3 = gi
jh:
	C9 = m.G1
	if C9 == 0 {
		goto ji
	}
	mo = gj
	mp = ge
jj:
	Da = m.G1
	if base.B2i32(Da == 0)|base.B2i32(gf == 2) != 0 {
		goto jk
	}
	sh = mm
jl:
	Dd = m.G1
	if Dd == 0 {
		goto jm
	}
jn:
	si = d3
jo:
	De = m.G1
	if De == 0 {
		goto jp
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Do = m.G1
	if Do == 1 {
		q = gc
		r = ao
		s = c
		t = bc
		u = ml
		v = ar
		w = d0
		x = as
		y = d
		z = gd
		A = b3
		B = S
		C = g
		D = f
		E = b4
		F = i
		G = n
		H = e
		I = b5
		J = b6
		K = h
		L = b7
		N = o
		O = p
		P = k
		Q = l
		R = 24
		goto a
	}
	sk = sj
	goto i1
i4:
	CG = m.G2
	CH = m.G2
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	*(*int32)(unsafe.Add(a, uint32(CG))) = CI - 20
	CJ = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(CJ)))
	CK = *(*int32)(unsafe.Add(a, uint32(d1)))
	CL = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	CM = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	CN = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	CO = *(*int32)(unsafe.Add(a, uint32(d1)+16))
	r7 = CK
	r8 = CL
	r9 = CM
	mm = CO
	ge = CN
	goto i5
k:
	Df = m.G2
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)))
	*(*int32)(unsafe.Add(a, uint32(Dg))) = mt
	Dh = m.G2
	Di = m.G2
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	*(*int32)(unsafe.Add(a, uint32(Dh))) = Dj + 4
	Dk = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(Dk)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = mq
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = mr
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = ms
	*(*int32)(unsafe.Add(a, uint32(d4)+16)) = mm
	Dl = m.G2
	Dm = m.G2
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	*(*int32)(unsafe.Add(a, uint32(Dl))) = Dn + 20
	sj = 0
	goto ac
i6:
	CQ = m.G2
	CR = m.G2
	CS = *(*int32)(unsafe.Add(a, uint32(CR)))
	*(*int32)(unsafe.Add(a, uint32(CQ))) = CS - 4
	CT = m.G2
	CU = *(*int32)(unsafe.Add(a, uint32(CT)))
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	gf = CV
	goto i7
i8:
	CX = m.G0
	sa = CX - 16
	m.G0 = sa
	CY = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	CZ = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	d2 = CY
	gg = base.B2i32(CZ == 0)
	gh = sa
	goto i9
ja:
	sb = C0
	goto jb
jc:
	C1 = m.G1
	sc = 0
	if base.B2i32(C1 == sc)|base.B2i32(gf == sc) != 0 {
		goto jq
	}
	mn = d2
jr:
	C4 = m.G1
	if C4 == 0 {
		si = mn
		goto jo
	}
	gi = mn
	goto jd
jq:
	m.StepsLeft = b - 1
	C2 = Fn4357(m, d2, 8199, 24)
	a = m.M
	b = m.StepsLeft
	C3 = m.G1
	if C3 == 1 {
		mq = d2
		mr = gg
		ms = ge
		mt = 0
		goto k
	}
	mn = C2
	goto jr
je:
	sd = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = sd
	gj = sd
	goto jf
jg:
	m.StepsLeft = b - 1
	C7 = Fn4356(m, gj, gi, 7, 24)
	a = m.M
	b = m.StepsLeft
	se = 1
	C8 = m.G1
	if C8 == se {
		mq = gi
		mr = gj
		ms = ge
		mt = se
		goto k
	}
	d3 = C7
	goto jh
ji:
	sf = d3 + 20
	*(*int32)(unsafe.Add(a, uint32(sf))) = 0
	sg = d3 + 12
	*(*int64)(unsafe.Add(a, uint32(sg))) = 0
	mo = sf
	mp = sg
	goto jj
jk:
	m.StepsLeft = b - 1
	Db = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	Dc = m.G1
	if Dc == 1 {
		mq = d3
		mr = mo
		ms = mp
		mt = 2
		goto k
	}
	sh = Db
	goto jl
jm:
	*(*int32)(unsafe.Add(a, uint32(mp))) = 0
	*(*int32)(unsafe.Add(a, uint32(mo))) = sh
	goto jn
jp:
	m.G0 = gh + 16
	sj = si
	goto ac
i2:
	sl = gc
	goto i3
dh:
	d6 = ml
	goto di
dj:
	if d6 != 0 {
		sv = d5
		c7 = d6
		d7 = d0
		goto dv
	}
	sm = 127
	sn = int32(uint32(d5)>>22) & sm
	gk = sn
	gl = base.B2i32(sn != sm)
	goto dk
dl:
	so = Dt
	goto dm
dn:
	Du = m.G1
	if base.B2i32(Du == 0)|base.B2i32(j == 25) != 0 {
		goto js
	}
	sp = gk
jt:
	gm = sp
	goto do
js:
	m.StepsLeft = b - 1
	Dv = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	Dw = m.G1
	if Dw == 1 {
		q = gk
		r = ao
		s = c
		t = bc
		u = d6
		v = ar
		w = gl
		x = as
		y = d
		z = aO
		A = b3
		B = S
		C = g
		D = f
		E = b4
		F = i
		G = n
		H = e
		I = b5
		J = b6
		K = h
		L = b7
		N = o
		O = p
		P = k
		Q = l
		R = 25
		goto a
	}
	sp = Dv
	goto jt
dp:
	sq = 0
	if gm < sq {
		mu = sq
		goto ad
	}
	sr = gm & 16777215
	Dy = *(*int32)(unsafe.Add(a, _consts[41]))
	if Dy <= sr {
		mu = 0
		goto ad
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(sr<<4)+uint32(_consts[42])))
	mu = Dz
ad:
	DA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	DB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if DB&32 != 0 {
		goto ju
	}
	ss = g
jv:
	gn = ss
	gp = mu
	gq = DA
	goto dq
ju:
	DC = *(*int32)(unsafe.Add(a, uint32(g)))
	ss = DC
	goto jv
dr:
	m.StepsLeft = b - 1
	DE = Fn7430(m, gn, gq, gp)
	a = m.M
	b = m.StepsLeft
	DF = m.G1
	if DF == 1 {
		q = gn
		r = ao
		s = c
		t = bc
		u = gp
		v = ar
		w = gq
		x = as
		y = d
		z = aO
		A = b3
		B = S
		C = g
		D = f
		E = b4
		F = i
		G = n
		H = e
		I = b5
		J = b6
		K = h
		L = b7
		N = o
		O = p
		P = k
		Q = l
		R = 26
		goto a
	}
	mv = DE
	goto ds
dt:
	DH = *(*int32)(unsafe.Add(a, uint32(c)))
	st = mv | DH&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = st
	su = st
	goto du
dw:
	sw = base.B2i32(c7 == 3145728)
	if c7 == 3145728 {
		iU = sw
		iV = ao
		e2 = c
		iW = bc
		iX = c7
		iY = j
		iZ = ar
		i0 = d7
		i1 = as
		i2 = d
		i3 = aO
		i4 = b3
		i5 = S
		i6 = g
		i7 = f
		i8 = b4
		i9 = i
		ja = n
		jb = e
		jc = b5
		jd = b6
		je = h
		jf = b7
		jg = o
		jh = p
		ji = k
		jj = l
		goto B
	}
	mw = sw
	goto dx
dy:
	m.StepsLeft = b - 1
	DK = Fn3496(m, c, bc)
	a = m.M
	b = m.StepsLeft
	DL = m.G1
	if DL == 1 {
		q = mw
		r = ao
		s = c
		t = bc
		u = c7
		v = ar
		w = d7
		x = as
		y = d
		z = aO
		A = b3
		B = S
		C = g
		D = f
		E = b4
		F = i
		G = n
		H = e
		I = b5
		J = b6
		K = h
		L = b7
		N = o
		O = p
		P = k
		Q = l
		R = 27
		goto a
	}
	bd = DK
	goto dz
dA:
	if !(uint32(n) <= uint32(d)) {
		sx = d
		sy = d
		bn = ar + 16
		bu = c + 12
		bv = base.B2i32(f == 2)
		goto dB
	}
	ap = 0
	a8 = ao
	a9 = bc
	aB = bd
	aC = ar
	aD = d7
	aE = as
	aq = aO
	az = b3
	aF = S
	aG = b4
	aH = b5
	aI = b6
	aJ = b7
	aK = o
	aL = k
	aM = l
	goto b
dD:
	m.StepsLeft = b - 1
	gr = Fn6828(m, as, ao, b8, n-b8, bd)
	a = m.M
	b = m.StepsLeft
	sB = base.B2i32(gr < 0)
	if gr < 0 {
		mB = b8
		gy = gr
		d8 = cw
		gz = cx
		gA = sB
		gB = be
		goto t
	}
	a2 = b8 + gr
	mx = sB
	goto dE
dF:
	m.StepsLeft = b - 1
	DP = Fn6995(m, bd, b8, a2, n)
	a = m.M
	b = m.StepsLeft
	DQ = m.G1
	if DQ == 1 {
		q = b8
		r = ao
		s = c
		t = a2
		u = bd
		v = ar
		w = cw
		x = as
		y = d
		z = aO
		A = cx
		B = mx
		C = g
		D = f
		E = be
		F = i
		G = n
		H = e
		I = bn
		J = bu
		K = h
		L = bv
		N = o
		O = p
		P = k
		Q = l
		R = 28
		goto a
	}
	gs = DP
	goto dG
dH:
	bw = mx
	goto dI
dJ:
	if bw != 0 {
		c9 = gs
		mA = a2
		gv = cw
		gw = cx
		gx = be
		goto s
	}
	gt = cw - d
	b9 = a2 - cw
	goto dK
dL:
	m.StepsLeft = b - 1
	DU = Fn7554(m, aO, c, gt, b9, cx)
	a = m.M
	b = m.StepsLeft
	DV = m.G1
	if DV == 1 {
		q = gt
		r = ao
		s = c
		t = a2
		u = bd
		v = ar
		w = b9
		x = as
		y = d
		z = aO
		A = cx
		B = bw
		C = g
		D = f
		E = be
		F = i
		G = n
		H = e
		I = bn
		J = bu
		K = h
		L = bv
		N = o
		O = p
		P = k
		Q = l
		R = 29
		goto a
	}
	ca = DU
	goto dM
dN:
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if DX&32 != 0 {
		goto jw
	}
	my = g
jx:
	DZ = base.B2i32(my != d)
	if my != d {
		ov = DZ
		jm = ao
		jn = c
		jo = a2
		jp = bd
		jq = j
		jr = ar
		js = b9
		jt = as
		ju = d
		jv = aO
		jw = ca
		jx = bw
		jy = g
		jz = f
		jA = be
		jB = i
		jC = n
		jD = e
		jE = bn
		jF = bu
		jG = h
		jH = bv
		jI = o
		jJ = p
		jK = k
		jL = l
		goto C
	}
	sC = *(*int32)(unsafe.Add(a, uint32(bu)))
	D0 = base.B2i32(i != sC)
	if i != sC {
		ov = D0
		jm = ao
		jn = c
		jo = a2
		jp = bd
		jq = j
		jr = ar
		js = b9
		jt = as
		ju = d
		jv = aO
		jw = ca
		jx = bw
		jy = g
		jz = f
		jA = be
		jB = i
		jC = n
		jD = e
		jE = bn
		jF = bu
		jG = h
		jH = bv
		jI = o
		jJ = p
		jK = k
		jL = l
		goto C
	}
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if D1&32 != 0 {
		goto jy
	}
	mz = bn
jz:
	D3 = base.B2i32(mz != as)
	if mz != as {
		ow = D3
		jN = ao
		jO = c
		jP = a2
		jQ = bd
		jR = j
		jS = ar
		jT = b9
		jU = as
		jV = d
		jW = aO
		jX = ca
		jY = bw
		jZ = g
		j0 = f
		j1 = be
		j2 = i
		j3 = n
		j4 = e
		j5 = bn
		j6 = bu
		j7 = h
		j8 = bv
		j9 = o
		ka = p
		kb = k
		kc = l
		goto D
	}
	sD = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	D4 = base.B2i32(ao != sD)
	if ao != sD {
		ow = D4
		jN = ao
		jO = c
		jP = a2
		jQ = bd
		jR = j
		jS = ar
		jT = b9
		jU = as
		jV = d
		jW = aO
		jX = ca
		jY = bw
		jZ = g
		j0 = f
		j1 = be
		j2 = i
		j3 = n
		j4 = e
		j5 = bn
		j6 = bu
		j7 = h
		j8 = bv
		j9 = o
		ka = p
		kb = k
		kc = l
		goto D
	}
	c8 = ao + a2
	sE = 0
	sF = base.B2i32(bv == sE)
	if sF == sE {
		goto jA
	}
	gu = be + 1
	sG = base.B2i32(e <= gu)
	if e <= gu {
		mB = c8
		gy = sG
		d8 = c8
		gz = ca
		gA = bw
		gB = gu
		goto t
	}
	sH = c8
	sI = sG
	sJ = c8
	sK = gu
	goto dO
jw:
	DY = *(*int32)(unsafe.Add(a, uint32(g)))
	my = DY
	goto jx
jy:
	D2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	mz = D2
	goto jz
jA:
	c9 = c8
	mA = sF
	gv = c8
	gw = ca
	gx = be
	goto s
dP:
	sL = base.B2i32(uint32(c9) < uint32(n))
	if uint32(c9) < uint32(n) {
		b8 = c9
		sz = sL
		cw = gv
		cx = gw
		sA = bw
		be = gx
		goto dC
	}
	sM = sL
	goto dQ
dR:
	ap = d8 - d
	a8 = ao
	a9 = gy
	aB = bd
	aC = ar
	aD = d8
	aE = as
	aq = aO
	az = gz
	aF = gA
	aG = gB
	aH = bn
	aI = bu
	aJ = bv
	aK = o
	aL = k
	aM = l
	goto b
dT:
	gC = sN
	goto dU
dV:
	if bJ != 0 {
		d9 = mC
		mH = mD
		a7 = gC
		goto d1
	}
	if e < i {
		goto jB
	}
	sO = i
jC:
	D9 = base.B2i32(f == 2)
	if f == 2 {
		goto jD
	}
	sP = sO
jE:
	gD = sP
	mF = D9
	goto dW
jB:
	sO = e
	goto jC
jD:
	sP = i
	goto jE
dX:
	sQ = 0
	Eb = m.G1
	if Eb == 2 {
		goto jF
	}
	gE = gD
	sS = sQ
jG:
	Ei = m.G1
	if Ei == 2 {
		goto jH
	}
	sT = sQ
jI:
	Ep = m.G1
	if Ep == 0 {
		goto jJ
	}
	mG = sS
jK:
	Er = m.G1
	sU = 0
	if base.B2i32(Er == sU)|base.B2i32(sT == sU) != 0 {
		goto jL
	}
	sV = gE
jM:
	Eu = m.G1
	if Eu == 0 {
		goto jN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	EE = m.G1
	if EE == 1 {
		q = gD
		r = mF
		s = c
		t = mE
		u = cb
		v = cc
		w = bJ
		x = cd
		y = d
		z = gC
		A = ce
		B = a3
		C = g
		D = f
		E = cf
		F = i
		G = n
		H = e
		I = a4
		J = a5
		K = h
		L = a6
		N = o
		O = p
		P = k
		Q = l
		R = 30
		goto a
	}
	sY = sX
	goto dY
jF:
	Ec = m.G2
	Ed = m.G2
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	*(*int32)(unsafe.Add(a, uint32(Ec))) = Ee - 8
	Ef = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(Ef)))
	Eg = *(*int32)(unsafe.Add(a, uint32(sR)))
	Eh = *(*int32)(unsafe.Add(a, uint32(sR)+4))
	gE = Eg
	sS = Eh
	goto jG
jO:
	Ev = m.G2
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = 0
	Ex = m.G2
	Ey = m.G2
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)))
	*(*int32)(unsafe.Add(a, uint32(Ex))) = Ez + 4
	EA = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(EA)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = gE
	*(*int32)(unsafe.Add(a, uint32(sW)+4)) = mG
	EB = m.G2
	EC = m.G2
	ED = *(*int32)(unsafe.Add(a, uint32(EC)))
	*(*int32)(unsafe.Add(a, uint32(EB))) = ED + 8
	sX = 0
	goto ae
jH:
	Ej = m.G2
	Ek = m.G2
	El = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(Ej))) = El - 4
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	sT = Eo
	goto jI
jJ:
	Eq = *(*int32)(unsafe.Add(a, _consts[19]))
	mG = Eq
	goto jK
jL:
	m.StepsLeft = b - 1
	Es = Fn2958(m, mG, gE)
	a = m.M
	b = m.StepsLeft
	Et = m.G1
	if Et == 1 {
		goto jO
	}
	sV = Es
	goto jM
jN:
	sX = sV
	goto ae
dZ:
	EG = *(*int32)(unsafe.Add(a, uint32(c)))
	sZ = EG
	goto d0
d2:
	ea = mE
	goto d3
d4:
	if ea != 0 {
		s9 = d9
		gL = mH
		cy = ea
		goto eg
	}
	s0 = 127
	s1 = int32(uint32(d9)>>22) & s0
	gF = s1
	gG = base.B2i32(s1 != s0)
	goto d5
d6:
	s2 = EJ
	goto d7
d8:
	EK = m.G1
	if base.B2i32(EK == 0)|base.B2i32(j == 31) != 0 {
		goto jP
	}
	s3 = gF
jQ:
	gH = s3
	goto d9
jP:
	m.StepsLeft = b - 1
	EL = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	EM = m.G1
	if EM == 1 {
		q = gF
		r = gG
		s = c
		t = ea
		u = cb
		v = cc
		w = bJ
		x = cd
		y = d
		z = a7
		A = ce
		B = a3
		C = g
		D = f
		E = cf
		F = i
		G = n
		H = e
		I = a4
		J = a5
		K = h
		L = a6
		N = o
		O = p
		P = k
		Q = l
		R = 31
		goto a
	}
	s3 = EL
	goto jQ
ea:
	s4 = 0
	if gH < s4 {
		mI = s4
		goto af
	}
	s5 = gH & 16777215
	EO = *(*int32)(unsafe.Add(a, _consts[41]))
	if EO <= s5 {
		mI = 0
		goto af
	}
	EP = *(*int32)(unsafe.Add(a, uint32(s5<<4)+uint32(_consts[42])))
	mI = EP
af:
	EQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ER&32 != 0 {
		goto jR
	}
	s6 = g
jS:
	gI = s6
	gJ = EQ
	gK = mI
	goto eb
jR:
	ES = *(*int32)(unsafe.Add(a, uint32(g)))
	s6 = ES
	goto jS
ec:
	m.StepsLeft = b - 1
	EU = Fn7430(m, gI, gJ, gK)
	a = m.M
	b = m.StepsLeft
	EV = m.G1
	if EV == 1 {
		q = gI
		r = gJ
		s = c
		t = gK
		u = cb
		v = cc
		w = bJ
		x = cd
		y = d
		z = a7
		A = ce
		B = a3
		C = g
		D = f
		E = cf
		F = i
		G = n
		H = e
		I = a4
		J = a5
		K = h
		L = a6
		N = o
		O = p
		P = k
		Q = l
		R = 32
		goto a
	}
	mJ = EU
	goto ed
ee:
	EX = *(*int32)(unsafe.Add(a, uint32(c)))
	s7 = mJ | EX&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = s7
	s8 = s7
	goto ef
eh:
	ta = base.B2i32(cy == 3145728)
	if cy == 3145728 {
		iU = ta
		iV = gL
		e2 = c
		iW = cy
		iX = cb
		iY = j
		iZ = cc
		i0 = bJ
		i1 = cd
		i2 = d
		i3 = a7
		i4 = ce
		i5 = a3
		i6 = g
		i7 = f
		i8 = cf
		i9 = i
		ja = n
		jb = e
		jc = a4
		jd = a5
		je = h
		jf = a6
		jg = o
		jh = p
		ji = k
		jj = l
		goto B
	}
	mK = ta
	goto ei
ej:
	tb = 0
	E0 = m.G1
	if E0 == 2 {
		goto jT
	}
	gM = c
	td = tb
jU:
	E7 = m.G1
	if E7 != 0 {
		goto jV
	}
	mL = 0
jW:
	E8 = m.G1
	E9 = m.G1
	if E9 == 2 {
		goto jX
	}
	te = tb
jY:
	if base.B2i32(E8 == 0)|base.B2i32(te == 0) != 0 {
		goto jZ
	}
	mM = gM
j0:
	Fi = m.G1
	if Fi == 0 {
		goto j1
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fu = m.G1
	if Fu == 1 {
		q = mK
		r = gL
		s = c
		t = cy
		u = cb
		v = cc
		w = bJ
		x = cd
		y = d
		z = a7
		A = ce
		B = a3
		C = g
		D = f
		E = cf
		F = i
		G = n
		H = e
		I = a4
		J = a5
		K = h
		L = a6
		N = o
		O = p
		P = k
		Q = l
		R = 33
		goto a
	}
	bK = th
	goto ek
j2:
	Fl = m.G2
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)))
	*(*int32)(unsafe.Add(a, uint32(Fm))) = 0
	Fn = m.G2
	Fo = m.G2
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	*(*int32)(unsafe.Add(a, uint32(Fn))) = Fp + 4
	Fq = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(Fq)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = gM
	*(*int32)(unsafe.Add(a, uint32(tg)+4)) = mL
	Fr = m.G2
	Fs = m.G2
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)))
	*(*int32)(unsafe.Add(a, uint32(Fr))) = Ft + 8
	th = 0
	goto ag
jT:
	E1 = m.G2
	E2 = m.G2
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)))
	*(*int32)(unsafe.Add(a, uint32(E1))) = E3 - 8
	E4 = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(E4)))
	E5 = *(*int32)(unsafe.Add(a, uint32(tc)))
	E6 = *(*int32)(unsafe.Add(a, uint32(tc)+4))
	gM = E5
	td = E6
	goto jU
jV:
	mL = td
	goto jW
jX:
	Fa = m.G2
	Fb = m.G2
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)))
	*(*int32)(unsafe.Add(a, uint32(Fa))) = Fc - 4
	Fd = m.G2
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	te = Ff
	goto jY
jZ:
	m.StepsLeft = b - 1
	Fg = Fn3462(m, gM)
	a = m.M
	b = m.StepsLeft
	Fh = m.G1
	if Fh == 1 {
		goto j2
	}
	mM = Fg
	goto j0
j1:
	if mM < 0 {
		mN = mL
		goto ah
	}
	tf = mM & 16777215
	Fj = *(*int32)(unsafe.Add(a, _consts[41]))
	if Fj <= tf {
		mN = 0
		goto ah
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(tf<<4)+uint32(_consts[42])))
	mN = Fk
ah:
	th = mN
	goto ag
el:
	if !(uint32(n) <= uint32(d)) {
		ti = d
		cg = base.B2i32(f == 2)
		ch = c + 12
		goto em
	}
	ap = 0
	a8 = bK
	a9 = cy
	aB = cb
	aC = cc
	aD = bJ
	aE = cd
	aq = a7
	az = ce
	aF = a3
	aG = cf
	aH = a4
	aI = a5
	aJ = a6
	aK = o
	aL = k
	aM = l
	goto b
eo:
	m.StepsLeft = b - 1
	Fx = Fn3503(m, bx, n, bK)
	a = m.M
	b = m.StepsLeft
	Fy = m.G1
	if Fy == 1 {
		q = bx
		r = bK
		s = c
		t = mO
		u = eb
		v = mP
		w = cg
		x = ch
		y = d
		z = a7
		A = da
		B = a3
		C = g
		D = f
		E = bL
		F = i
		G = n
		H = e
		I = a4
		J = a5
		K = h
		L = a6
		N = o
		O = p
		P = k
		Q = l
		R = 34
		goto a
	}
	by = Fx
	goto ep
eq:
	FA = base.B2i32(by <= 0)
	if by <= 0 {
		gP = bx
		gQ = by
		gR = eb
		gS = FA
		gT = da
		gU = bL
		goto u
	}
	ec = bx - d
	goto er
es:
	m.StepsLeft = b - 1
	FC = Fn7554(m, a7, c, ec, by, da)
	a = m.M
	b = m.StepsLeft
	FD = m.G1
	if FD == 1 {
		q = bx
		r = bK
		s = c
		t = by
		u = eb
		v = ec
		w = cg
		x = ch
		y = d
		z = a7
		A = da
		B = a3
		C = g
		D = f
		E = bL
		F = i
		G = n
		H = e
		I = a4
		J = a5
		K = h
		L = a6
		N = o
		O = p
		P = k
		Q = l
		R = 35
		goto a
	}
	db = FC
	goto et
eu:
	FF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if FF&32 != 0 {
		goto j3
	}
	cz = g
j4:
	if cz != d {
		ox = bx
		ke = bK
		kf = c
		kg = by
		kh = cz
		ki = j
		kj = ec
		kk = cg
		kl = ch
		km = d
		kn = a7
		ko = db
		kp = a3
		kq = g
		kr = f
		ks = bL
		kt = i
		ku = n
		kv = e
		kw = a4
		kx = a5
		ky = h
		kz = a6
		kA = o
		kB = p
		kC = k
		kD = l
		goto E
	}
	tj = *(*int32)(unsafe.Add(a, uint32(ch)))
	gN = base.B2i32(i != tj)
	if i != tj {
		ox = bx
		ke = bK
		kf = c
		kg = by
		kh = cz
		ki = j
		kj = gN
		kk = cg
		kl = ch
		km = d
		kn = a7
		ko = db
		kp = a3
		kq = g
		kr = f
		ks = bL
		kt = i
		ku = n
		kv = e
		kw = a4
		kx = a5
		ky = h
		kz = a6
		kA = o
		kB = p
		kC = k
		kD = l
		goto E
	}
	ed = bx + by
	if cg == 0 {
		goto j5
	}
	mQ = bL
j6:
	tk = base.B2i32(uint32(ed) < uint32(n))
	if uint32(ed) < uint32(n) {
		bx = ed
		mO = tk
		eb = cz
		mP = gN
		da = db
		bL = mQ
		goto en
	}
	tl = ed
	tm = tk
	tn = cz
	to = gN
	tp = mQ
	goto ev
j3:
	FG = *(*int32)(unsafe.Add(a, uint32(g)))
	cz = FG
	goto j4
j5:
	gO = bL + 1
	FH = base.B2i32(e <= gO)
	if e <= gO {
		gP = ed
		gQ = FH
		gR = cz
		gS = gN
		gT = db
		gU = gO
		goto u
	}
	mQ = gO
	goto j6
ew:
	ap = gP - d
	a8 = bK
	a9 = gQ
	aB = gR
	aC = gS
	aD = cg
	aE = ch
	aq = a7
	az = gT
	aF = a3
	aG = gU
	aH = a4
	aI = a5
	aJ = a6
	aK = o
	aL = k
	aM = l
	goto b
ey:
	ts = 0
	em = ts
	gW = ts
	gX = i
	goto ez
eA:
	tt = FK
	goto eB
eC:
	FL = m.G1
	if base.B2i32(FL == 0)|base.B2i32(j == 36) != 0 {
		goto j7
	}
	tH = gW
j8:
	Gw = m.G1
	if Gw != 0 {
		goto j9
	}
	tI = c + 12
	Gx = *(*int32)(unsafe.Add(a, uint32(tI)))
	tJ = tI
	tK = Gx
ka:
	mZ = tJ
	ai = tH
	am = tK
	goto eD
j7:
	de = 0
	FM = m.G1
	if FM == 2 {
		goto kb
	}
	tu = de
	tv = de
	tw = de
	mR = de
	gY = de
kc:
	FW = m.G1
	if FW == 2 {
		goto kd
	}
	gZ = de
ke:
	F3 = m.G1
	if F3 == 0 {
		goto kf
	}
	eo = tu
	g0 = tv
	g1 = tw
kg:
	F7 = m.G1
	if g0 != 0 {
		goto kh
	}
	ty = 1
ki:
	if ty != 0 {
		goto kj
	}
	g2 = eo
kk:
	Gc = m.G1
	if Gc == 0 {
		goto kl
	}
	g3 = g0
km:
	Gd = m.G1
	if base.B2i32(Gd == 0)|base.B2i32(gZ == 1) != 0 {
		goto kn
	}
	ep = g2
ko:
	Gg = m.G1
	if Gg == 0 {
		goto kp
	}
	mT = g3
	mU = gY
kq:
	Gh = m.G1
	if base.B2i32(Gh == 0)|base.B2i32(gZ == 2) != 0 {
		goto kr
	}
	tE = mR
ks:
	Gk = m.G1
	if Gk == 0 {
		goto kt
	}
ku:
	tF = ep
kv:
	Gl = m.G1
	if Gl == 0 {
		goto kw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Gv = m.G1
	if Gv == 1 {
		q = em
		r = gV
		s = c
		t = dc
		u = ee
		v = al
		w = dd
		x = ef
		y = d
		z = gW
		A = eg
		B = eh
		C = g
		D = f
		E = ei
		F = i
		G = n
		H = e
		I = ej
		J = ek
		K = h
		L = el
		N = gX
		O = p
		P = k
		Q = l
		R = 36
		goto a
	}
	tH = tG
	goto j8
kb:
	FN = m.G2
	FO = m.G2
	FP = *(*int32)(unsafe.Add(a, uint32(FO)))
	*(*int32)(unsafe.Add(a, uint32(FN))) = FP - 20
	FQ = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(FQ)))
	FR = *(*int32)(unsafe.Add(a, uint32(en)))
	FS = *(*int32)(unsafe.Add(a, uint32(en)+4))
	FT = *(*int32)(unsafe.Add(a, uint32(en)+8))
	FU = *(*int32)(unsafe.Add(a, uint32(en)+12))
	FV = *(*int32)(unsafe.Add(a, uint32(en)+16))
	tu = FR
	tv = FS
	tw = FT
	mR = FV
	gY = FU
	goto kc
l:
	Gm = m.G2
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)))
	*(*int32)(unsafe.Add(a, uint32(Gn))) = mY
	Go = m.G2
	Gp = m.G2
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gq + 4
	Gr = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(Gr)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = mV
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = mW
	*(*int32)(unsafe.Add(a, uint32(eq)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(eq)+12)) = mX
	*(*int32)(unsafe.Add(a, uint32(eq)+16)) = mR
	Gs = m.G2
	Gt = m.G2
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)))
	*(*int32)(unsafe.Add(a, uint32(Gs))) = Gu + 20
	tG = 0
	goto ai
kd:
	FX = m.G2
	FY = m.G2
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)))
	*(*int32)(unsafe.Add(a, uint32(FX))) = FZ - 4
	F0 = m.G2
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)))
	gZ = F2
	goto ke
kf:
	F4 = m.G0
	tx = F4 - 16
	m.G0 = tx
	F5 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	F6 = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	eo = F5
	g0 = base.B2i32(F6 == 0)
	g1 = tx
	goto kg
kh:
	ty = F7
	goto ki
kj:
	F8 = m.G1
	tz = 0
	if base.B2i32(F8 == tz)|base.B2i32(gZ == tz) != 0 {
		goto kx
	}
	mS = eo
ky:
	Gb = m.G1
	if Gb == 0 {
		tF = mS
		goto kv
	}
	g2 = mS
	goto kk
kx:
	m.StepsLeft = b - 1
	F9 = Fn4357(m, eo, 8199, 24)
	a = m.M
	b = m.StepsLeft
	Ga = m.G1
	if Ga == 1 {
		mV = eo
		mW = g0
		mX = gY
		mY = 0
		goto l
	}
	mS = F9
	goto ky
kl:
	tA = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(g1)+12)) = tA
	g3 = tA
	goto km
kn:
	m.StepsLeft = b - 1
	Ge = Fn4356(m, g3, g2, 7, 24)
	a = m.M
	b = m.StepsLeft
	tB = 1
	Gf = m.G1
	if Gf == tB {
		mV = g2
		mW = g3
		mX = gY
		mY = tB
		goto l
	}
	ep = Ge
	goto ko
kp:
	tC = ep + 20
	*(*int32)(unsafe.Add(a, uint32(tC))) = 0
	tD = ep + 12
	*(*int64)(unsafe.Add(a, uint32(tD))) = 0
	mT = tC
	mU = tD
	goto kq
kr:
	m.StepsLeft = b - 1
	Gi = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	Gj = m.G1
	if Gj == 1 {
		mV = ep
		mW = mT
		mX = mU
		mY = 2
		goto l
	}
	tE = Gi
	goto ks
kt:
	*(*int32)(unsafe.Add(a, uint32(mU))) = 0
	*(*int32)(unsafe.Add(a, uint32(mT))) = tE
	goto ku
kw:
	m.G0 = g1 + 16
	tG = tF
	goto ai
j9:
	tJ = gV
	tK = gX
	goto ka
eE:
	m0 = 0
	Gz = m.G1
	if Gz == 2 {
		goto kz
	}
	g5 = dc
	m1 = c
	m2 = m0
	m3 = m0
kA:
	GI = m.G1
	GJ = m.G1
	if GJ == 2 {
		goto kB
	}
	tL = m0
kC:
	if base.B2i32(GI == 0)|base.B2i32(tL == 0) != 0 {
		goto kD
	}
	tO = g5
kE:
	GS = m.G1
	if GS == 0 {
		goto kF
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	G5 = m.G1
	if G5 == 1 {
		q = em
		r = mZ
		s = c
		t = dc
		u = ee
		v = al
		w = dd
		x = ef
		y = d
		z = ai
		A = eg
		B = eh
		C = g
		D = f
		E = ei
		F = i
		G = n
		H = e
		I = ej
		J = ek
		K = h
		L = el
		N = am
		O = p
		P = k
		Q = l
		R = 37
		goto a
	}
	g7 = tP
	goto eF
kz:
	GA = m.G2
	GB = m.G2
	GC = *(*int32)(unsafe.Add(a, uint32(GB)))
	*(*int32)(unsafe.Add(a, uint32(GA))) = GC - 16
	GD = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(GD)))
	GE = *(*int32)(unsafe.Add(a, uint32(g4)))
	GF = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	GG = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	GH = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	g5 = GE
	m1 = GF
	m2 = GG
	m3 = GH
	goto kA
kG:
	GT = m.G2
	GU = *(*int32)(unsafe.Add(a, uint32(GT)))
	*(*int32)(unsafe.Add(a, uint32(GU))) = tN
	GV = m.G2
	GW = m.G2
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	*(*int32)(unsafe.Add(a, uint32(GV))) = GX + 4
	GY = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(GY)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g5
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = m1
	*(*int32)(unsafe.Add(a, uint32(g6)+8)) = m2
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = m3
	GZ = m.G2
	G3 = m.G2
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	*(*int32)(unsafe.Add(a, uint32(GZ))) = G4 + 16
	tP = 0
	goto aj
kB:
	GK = m.G2
	GL = m.G2
	GM = *(*int32)(unsafe.Add(a, uint32(GL)))
	*(*int32)(unsafe.Add(a, uint32(GK))) = GM - 4
	GN = m.G2
	GO = *(*int32)(unsafe.Add(a, uint32(GN)))
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	tL = GP
	goto kC
kD:
	tM = 1
	tN = 0
	m.StepsLeft = b - 1
	GQ = Fn6847(m, g5, m1, m2, m3, tM, tN)
	a = m.M
	b = m.StepsLeft
	GR = m.G1
	if GR == tM {
		goto kG
	}
	tO = GQ
	goto kE
kF:
	tP = tO
	goto aj
eG:
	G7 = base.B2i32(g7 < 0)
	if g7 < 0 {
		ap = em
		a8 = G7
		a9 = dc
		aB = ee
		aC = al
		aD = dd
		aE = ef
		aq = ai
		az = eg
		aF = eh
		aG = ei
		aH = ej
		aI = ek
		aJ = el
		aK = am
		aL = k
		aM = l
		goto b
	}
	m4 = 0
	tQ = m4
	tR = m4
	tS = m4
	ay = am + 1
	goto eH
eJ:
	G9 = m.G0
	dg = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(G9-16)+12)) = dg
	Ha = *(*int32)(unsafe.Add(a, uint32(dg+8)))
	cA = Ha
kH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(cA)))
	if Hb != 0 {
		goto kI
	}
kJ:
	Hd = *(*int32)(unsafe.Add(a, uint32(cA+16)))
	He = *(*int32)(unsafe.Add(a, uint32(Hd)))
	if He&2147418113 == 1717960705 {
		goto kK
	}
	tX = cA + 28
	Hf = *(*int32)(unsafe.Add(a, uint32(dg)))
	Hg = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	if uint32(tX) < uint32(Hf+Hg<<2) {
		cA = tX
		goto kH
	}
m:
	t1 = dg + 68
kL:
	t2 = 2
	m8 = *(*int32)(unsafe.Add(a, uint32(t1)))
	if m8 == 0 {
		bz = t2
		goto ak
	}
	Hp = *(*int32)(unsafe.Add(a, uint32(m8)))
	if Hp&126976 != 8192 {
		bz = t2
		goto ak
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(m8+12)))
	bz = Hq
ak:
	Hr = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	if ai == 0 {
		goto kM
	}
kN:
	Ht = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	m9 = Ht & 32
	T = bz
	au = Hr
	goto eK
al:
	t1 = dh - 8
	goto kL
n:
	Hl = *(*int32)(unsafe.Add(a, uint32(dg - -64)))
	if Hl == dh {
		goto m
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(dh)))
	t0 = 5
	if Hm&t0 != t0 {
		goto al
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(Hn)+1)))
	if Ho&1 == 0 {
		goto al
	}
	goto m
kK:
	Hk = *(*int32)(unsafe.Add(a, uint32(cA+8)))
	tZ = *(*int32)(unsafe.Add(a, uint32(Hk+4)))
	if tZ == 0 {
		goto m
	}
	dh = tZ
	goto n
kO:
	m6 = *(*int32)(unsafe.Add(a, uint32(cA+16)))
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(m6))))
	if Hh&2 != 0 {
		dh = m6
		goto n
	}
	tY = m6
kP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(tY-4)))
	m7 = Hi & -4
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(m7))))
	if Hj&2 == 0 {
		tY = m7
		goto kP
	}
	dh = m7
	goto n
kI:
	Hc = *(*int32)(unsafe.Add(a, uint32(cA+8)))
	if Hc != 0 {
		goto kO
	}
	goto kJ
kM:
	if bz == 0 {
		goto o
	}
	if bz&3 != 0 {
		goto o
	}
	Hs = *(*int32)(unsafe.Add(a, uint32(bz)))
	es = Hs
kQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t3 = es | 4096
	if t3 == es {
		goto o
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if es == g9 {
		goto kR
	}
	t4 = g9
kS:
	*(*int32)(unsafe.Add(a, uint32(bz))) = t4
	if es != g9 {
		es = g9
		goto kQ
	}
o:
	goto kN
kR:
	t4 = t3
	goto kS
eL:
	if m9 == 0 {
		goto kT
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(T+44)))
	nb = *(*int32)(unsafe.Add(a, uint32(Hw)))
	t6 = base.B2i32(aj != nb)
	if aj != nb {
		hb = nb
		ne = t6
		nf = g8
		goto am
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(T+48)))
	nc = t6
	nd = g8
	t7 = Hx
kU:
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	Hy = base.B2i32(aj == t8)
	if aj == t8 {
		ew = df
		hf = m5
		hg = Hy
		bf = nc
		bg = nd
		ex = er
		goto eU
	}
	hb = aj
	ne = nc
	nf = nd
am:
	hc = hb - df
	et = hb
	eu = ne
	ev = nf
	goto eM
kT:
	ha = T + 36
	na = *(*int32)(unsafe.Add(a, uint32(ha)))
	t5 = base.B2i32(aj != na)
	if aj != na {
		hb = na
		ne = t5
		nf = ha
		goto am
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(T+28)))
	nc = t5
	nd = ha
	t7 = ha + Hv<<2
	goto kU
eN:
	m.StepsLeft = b - 1
	HA = Fn7554(m, ai, c, df, hc, er)
	a = m.M
	b = m.StepsLeft
	HB = m.G1
	if HB == 1 {
		q = df
		r = hc
		s = c
		t = et
		u = T
		v = al
		w = eu
		x = ev
		y = d
		z = ai
		A = er
		B = aj
		C = g
		D = f
		E = at
		F = i
		G = n
		H = e
		I = aR
		J = aS
		K = h
		L = aT
		N = am
		O = p
		P = ay
		Q = au
		R = 38
		goto a
	}
	hd = HA
	goto eO
eP:
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ua = base.B2i32(t9&32 == 0)
	if t9&32 == 0 {
		goto kV
	}
	HD = *(*int32)(unsafe.Add(a, uint32(g)))
	ub = HD
kW:
	if ub == d {
		goto kX
	}
kY:
	HF = *(*int32)(unsafe.Add(a, _consts[47]))
	he = HF
	ng = ua
	goto eQ
kV:
	ub = g
	goto kW
kX:
	uc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	HE = base.B2i32(i == uc)
	if i == uc {
		ux = HE
		uy = ua
		uz = et
		uA = eu
		uB = ev
		uC = hd
		goto fi
	}
	goto kY
eR:
	m.StepsLeft = b - 1
	Fn3887(m, he, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	HH = m.G1
	if HH == 1 {
		q = he
		r = ng
		s = c
		t = et
		u = T
		v = al
		w = eu
		x = ev
		y = d
		z = ai
		A = hd
		B = aj
		C = g
		D = f
		E = at
		F = i
		G = n
		H = e
		I = aR
		J = aS
		K = h
		L = aT
		N = am
		O = p
		P = ay
		Q = au
		R = 39
		goto a
	}
	goto eS
eT:
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	ud = HJ
	goto eW
eX:
	HK = m.G1
	if base.B2i32(HK == 0)|base.B2i32(j == 40) != 0 {
		goto kZ
	}
	hh = ex
k0:
	HN = m.G1
	if HN == 0 {
		goto k1
	}
	hj = ew
	nh = hf
	ni = hg
k2:
	HR = m.G1
	if base.B2i32(HR == 0)|base.B2i32(j == 41) != 0 {
		goto k3
	}
k4:
	HT = m.G1
	if HT == 0 {
		goto k5
	}
	cB = hj
	nj = nh
	di = ni
	dj = hh
	goto eY
kZ:
	ue = 0
	m.StepsLeft = b - 1
	HL = Fn7554(m, ai, c, ue, ue, ex)
	a = m.M
	b = m.StepsLeft
	HM = m.G1
	if HM == 1 {
		q = ew
		r = hf
		s = c
		t = hg
		u = T
		v = al
		w = bf
		x = bg
		y = d
		z = ai
		A = ex
		B = aj
		C = g
		D = f
		E = at
		F = i
		G = n
		H = e
		I = aR
		J = aS
		K = h
		L = aT
		N = am
		O = p
		P = ay
		Q = au
		R = 40
		goto a
	}
	hh = HL
	goto k0
k1:
	HO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	uf = 0
	ug = base.B2i32(HO&32 == uf)
	if ug == uf {
		goto k6
	}
	hi = g
k7:
	if hi == 0 {
		goto k8
	}
	uj = ug
k9:
	HQ = *(*int32)(unsafe.Add(a, _consts[47]))
	hj = HQ
	nh = uj
	ni = hi
	goto k2
k6:
	HP = *(*int32)(unsafe.Add(a, uint32(g)))
	hi = HP
	goto k7
k8:
	uh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ui = base.B2i32(i == uh)
	if i == uh {
		hO = ew
		nP = ui
		hP = hi
		hQ = bf
		hR = bg
		hS = hh
		hT = aj
		hU = at
		hV = aR
		hW = aS
		hX = aT
		goto x
	}
	uj = ui
	goto k9
k3:
	m.StepsLeft = b - 1
	Fn3887(m, hj, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	HS = m.G1
	if HS == 1 {
		q = hj
		r = nh
		s = c
		t = ni
		u = T
		v = al
		w = bf
		x = bg
		y = d
		z = ai
		A = hh
		B = aj
		C = g
		D = f
		E = at
		F = i
		G = n
		H = e
		I = aR
		J = aS
		K = h
		L = aT
		N = am
		O = p
		P = ay
		Q = au
		R = 41
		goto a
	}
	goto k4
k5:
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	hk = nj
	goto e0
e1:
	if hk != 0 {
		ey = cB
		ur = hk
		ez = dj
		goto fc
	}
	hl = cB + d
	goto e2
e3:
	HX = m.G1
	if HX == 2 {
		goto la
	}
	hm = hl
	nl = n
	nm = p
lb:
	H5 = m.G1
	H6 = m.G1
	if H6 == 2 {
		goto lc
	}
	uk = 0
ld:
	if base.B2i32(H5 == 0)|base.B2i32(uk == 0) != 0 {
		goto le
	}
	ul = hm
lf:
	If = m.G1
	if If == 0 {
		goto lg
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Ip = m.G1
	if Ip == 1 {
		q = cB
		r = hl
		s = c
		t = di
		u = T
		v = al
		w = bf
		x = bg
		y = d
		z = ai
		A = dj
		B = aj
		C = g
		D = f
		E = at
		F = i
		G = n
		H = e
		I = aR
		J = aS
		K = h
		L = aT
		N = am
		O = p
		P = ay
		Q = au
		R = 42
		goto a
	}
	hn = um
	goto e4
la:
	HY = m.G2
	HZ = m.G2
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)))
	*(*int32)(unsafe.Add(a, uint32(HY))) = H0 - 12
	H1 = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(H1)))
	H2 = *(*int32)(unsafe.Add(a, uint32(nk)))
	H3 = *(*int32)(unsafe.Add(a, uint32(nk)+4))
	H4 = *(*int32)(unsafe.Add(a, uint32(nk)+8))
	hm = H2
	nl = H3
	nm = H4
	goto lb
lh:
	Ig = m.G2
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)))
	*(*int32)(unsafe.Add(a, uint32(Ih))) = 0
	Ii = m.G2
	Ij = m.G2
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)))
	*(*int32)(unsafe.Add(a, uint32(Ii))) = Ik + 4
	Il = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(Il)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = hm
	*(*int32)(unsafe.Add(a, uint32(nn)+4)) = nl
	*(*int32)(unsafe.Add(a, uint32(nn)+8)) = nm
	Im = m.G2
	In = m.G2
	Io = *(*int32)(unsafe.Add(a, uint32(In)))
	*(*int32)(unsafe.Add(a, uint32(Im))) = Io + 12
	um = 0
	goto an
lc:
	H7 = m.G2
	H8 = m.G2
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	*(*int32)(unsafe.Add(a, uint32(H7))) = H9 - 4
	Ia = m.G2
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)))
	uk = Ic
	goto ld
le:
	m.StepsLeft = b - 1
	Id = Fn6993(m, hm, nl, nm)
	a = m.M
	b = m.StepsLeft
	Ie = m.G1
	if Ie == 1 {
		goto lh
	}
	ul = Id
	goto lf
lg:
	um = ul
	goto an
e5:
	m.StepsLeft = b - 1
	Ir = Fn7554(m, ai, c, cB, hn, dj)
	a = m.M
	b = m.StepsLeft
	Is = m.G1
	if Is == 1 {
		q = cB
		r = hn
		s = c
		t = di
		u = T
		v = al
		w = bf
		x = bg
		y = d
		z = ai
		A = dj
		B = aj
		C = g
		D = f
		E = at
		F = i
		G = n
		H = e
		I = aR
		J = aS
		K = h
		L = aT
		N = am
		O = p
		P = ay
		Q = au
		R = 43
		goto a
	}
	ho = Ir
	goto e6
e7:
	un = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	uo = base.B2i32(un&32 == 0)
	if un&32 == 0 {
		goto li
	}
	Iu = *(*int32)(unsafe.Add(a, uint32(g)))
	up = Iu
lj:
	if up == d {
		goto lk
	}
ll:
	Iw = *(*int32)(unsafe.Add(a, _consts[47]))
	hp = Iw
	no = uo
	goto e8
li:
	up = g
	goto lj
lk:
	uq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Iv = base.B2i32(i == uq)
	if i == uq {
		uF = Iv
		nu = uo
		nv = di
		uG = bf
		uH = bg
		nw = ho
		bA = aj
		goto fl
	}
	goto ll
e9:
	m.StepsLeft = b - 1
	Fn3887(m, hp, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	Iy = m.G1
	if Iy == 1 {
		q = hp
		r = no
		s = c
		t = di
		u = T
		v = al
		w = bf
		x = bg
		y = d
		z = ai
		A = ho
		B = aj
		C = g
		D = f
		E = at
		F = i
		G = n
		H = e
		I = aR
		J = aS
		K = h
		L = aT
		N = am
		O = p
		P = ay
		Q = au
		R = 44
		goto a
	}
	goto fa
fb:
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	us = 1
	ut = base.B2i32(aj != am)
	if ut != 0 {
		hq = us
		hr = d + aj
		goto fe
	}
	cC = ey
	cD = us
	hF = ut
	cE = bf
	cF = bg
	cG = ez
	cj = ay
	cH = at
	cI = aR
	cJ = aS
	cK = aT
	goto i
ff:
	IC = m.G1
	if IC == 2 {
		goto lm
	}
	hs = hr
	nq = n
	nr = p
ln:
	IK = m.G1
	IL = m.G1
	if IL == 2 {
		goto lo
	}
	uu = 0
lp:
	if base.B2i32(IK == 0)|base.B2i32(uu == 0) != 0 {
		goto lq
	}
	uv = hs
lr:
	IU = m.G1
	if IU == 0 {
		goto ls
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	I4 = m.G1
	if I4 == 1 {
		q = ey
		r = hq
		s = c
		t = hr
		u = T
		v = al
		w = bf
		x = bg
		y = d
		z = ai
		A = ez
		B = aj
		C = g
		D = f
		E = at
		F = i
		G = n
		H = e
		I = aR
		J = aS
		K = h
		L = aT
		N = am
		O = p
		P = ay
		Q = au
		R = 45
		goto a
	}
	ht = uw
	goto fg
lm:
	ID = m.G2
	IE = m.G2
	IF = *(*int32)(unsafe.Add(a, uint32(IE)))
	*(*int32)(unsafe.Add(a, uint32(ID))) = IF - 12
	IG = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(IG)))
	IH = *(*int32)(unsafe.Add(a, uint32(np)))
	II = *(*int32)(unsafe.Add(a, uint32(np)+4))
	IJ = *(*int32)(unsafe.Add(a, uint32(np)+8))
	hs = IH
	nq = II
	nr = IJ
	goto ln
lt:
	IV = m.G2
	IW = *(*int32)(unsafe.Add(a, uint32(IV)))
	*(*int32)(unsafe.Add(a, uint32(IW))) = 0
	IX = m.G2
	IY = m.G2
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)))
	*(*int32)(unsafe.Add(a, uint32(IX))) = IZ + 4
	I0 = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(I0)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = hs
	*(*int32)(unsafe.Add(a, uint32(ns)+4)) = nq
	*(*int32)(unsafe.Add(a, uint32(ns)+8)) = nr
	I1 = m.G2
	I2 = m.G2
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)))
	*(*int32)(unsafe.Add(a, uint32(I1))) = I3 + 12
	uw = 0
	goto ao
lo:
	IM = m.G2
	IN = m.G2
	IO = *(*int32)(unsafe.Add(a, uint32(IN)))
	*(*int32)(unsafe.Add(a, uint32(IM))) = IO - 4
	IP = m.G2
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)))
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)))
	uu = IR
	goto lp
lq:
	m.StepsLeft = b - 1
	IS = Fn6993(m, hs, nq, nr)
	a = m.M
	b = m.StepsLeft
	IT = m.G1
	if IT == 1 {
		goto lt
	}
	uv = IS
	goto lr
ls:
	uw = uv
	goto ao
fh:
	cC = ey
	cD = hq
	hF = ht
	cE = bf
	cF = bg
	cG = ez
	cj = ht + aj
	cH = at
	cI = aR
	cJ = aS
	cK = aT
	goto i
fj:
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if I7&32 != 0 {
		goto lu
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(T+28)))
	nt = T + I9<<2 + 36
lv:
	Ja = *(*int32)(unsafe.Add(a, uint32(nt)))
	uD = nt
	uE = Ja
	goto fk
lu:
	I8 = *(*int32)(unsafe.Add(a, uint32(T+48)))
	nt = I8
	goto lv
fm:
	uI = T + 28
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	hu = base.B2i32(uJ < 2)
	ci = uI
	nx = uJ
	goto fn
fo:
	if hu != 0 {
		uY = hu
		uZ = nu
		nD = nv
		hz = nx
		hA = nw
		hB = aR
		hC = aS
		hD = aT
		goto fB
	}
	uK = 40
	uL = 1
	dk = T + 44
	dl = T + 36
	dm = T + 48
	goto fp
fr:
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	ny = Je & 32
	goto fs
ft:
	if ny == 0 {
		goto lw
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(dk)))
	nA = *(*int32)(unsafe.Add(a, uint32(Jg+bM-36)))
	if nA == -1 {
		nC = nA
		dq = eA
		hx = do
		goto v
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(dm)))
	nB = nA
	uN = Jh
lx:
	Ji = *(*int32)(unsafe.Add(a, uint32(uN+bM-36)))
	hv = nB
	dp = Ji - nB
	goto fu
lw:
	nz = *(*int32)(unsafe.Add(a, uint32(bM+T)))
	if nz == -1 {
		nC = nz
		dq = eA
		hx = do
		goto v
	}
	nB = nz
	uN = dl + eA<<2
	goto lx
fv:
	m.StepsLeft = b - 1
	Jk = Fn7554(m, ai, c, hv, dp, do)
	a = m.M
	b = m.StepsLeft
	Jl = m.G1
	if Jl == 1 {
		q = bM
		r = dn
		s = c
		t = hv
		u = T
		v = al
		w = ci
		x = dp
		y = d
		z = ai
		A = do
		B = bA
		C = g
		D = f
		E = at
		F = i
		G = n
		H = e
		I = dk
		J = dl
		K = h
		L = dm
		N = am
		O = p
		P = ay
		Q = au
		R = 46
		goto a
	}
	hw = Jk
	goto fw
fx:
	Jn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Jn&32 != 0 {
		goto ly
	}
	uO = g
lz:
	if uO != d {
		oy = bM
		kF = dn
		kG = c
		kH = g
		kI = T
		kJ = j
		kK = al
		kL = ci
		kM = dp
		kN = d
		kO = ai
		kP = hw
		kQ = bA
		kR = g
		kS = f
		kT = at
		kU = i
		kV = n
		kW = e
		kX = dk
		kY = dl
		kZ = h
		k0 = dm
		k1 = am
		k2 = p
		k3 = ay
		k4 = au
		goto F
	}
	uP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	uQ = base.B2i32(i != uP)
	if i != uP {
		oy = bM
		kF = dn
		kG = c
		kH = uQ
		kI = T
		kJ = j
		kK = al
		kL = ci
		kM = dp
		kN = d
		kO = ai
		kP = hw
		kQ = bA
		kR = g
		kS = f
		kT = at
		kU = i
		kV = n
		kW = e
		kX = dk
		kY = dl
		kZ = h
		k0 = dm
		k1 = am
		k2 = p
		k3 = ay
		k4 = au
		goto F
	}
	Jp = *(*int32)(unsafe.Add(a, uint32(ci)))
	uR = uQ
	uS = Jp
	goto fy
ly:
	Jo = *(*int32)(unsafe.Add(a, uint32(g)))
	uO = Jo
	goto lz
fz:
	uT = bM + 4
	hy = dn + 1
	uU = base.B2i32(hy < dq)
	if hy < dq {
		bM = uT
		dn = hy
		uM = uU
		eA = dq
		do = hx
		goto fq
	}
	uV = uT
	uW = hy
	uX = uU
	goto fA
fC:
	nE = 0
	if f == 2 {
		goto lA
	}
	hE = at + 1
	u0 = base.B2i32(e <= hE)
	if e <= hE {
		hO = bA
		nP = nE
		hP = u0
		hQ = ci
		hR = hz
		hS = hA
		hT = bA
		hU = hE
		hV = hB
		hW = hC
		hX = hD
		goto x
	}
	u1 = bA
	u2 = nE
	u3 = u0
	u4 = hE
	goto fD
lA:
	cC = bA
	cD = nE
	hF = nD
	cE = ci
	cF = hz
	cG = hA
	cj = bA
	cH = at
	cI = hB
	cJ = hC
	cK = hD
	goto i
fE:
	eB = hF
	goto fF
fG:
	if eB != 0 {
		goto w
	}
	if T == 0 {
		goto ap
	}
	if T&3 != 0 {
		goto ap
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Ju & -4097
ap:
	goto fH
fI:
	hG = 0
	Jw = m.G1
	if Jw == 2 {
		goto lB
	}
	nF = T
	u5 = hG
	u6 = hG
	u7 = hG
lC:
	JF = m.G1
	if JF == 2 {
		goto lD
	}
	u8 = hG
lE:
	JM = m.G1
	if JM == 0 {
		goto lF
	}
	nJ = u5
	nK = u6
	nL = u7
lG:
	J0 = m.G1
	vb = 0
	if base.B2i32(J0 == vb)|base.B2i32(u8 == vb) != 0 {
		goto lH
	}
lI:
	J2 = m.G1
	if J2 == 0 {
		goto lJ
	}
aq:
	Kc = m.G1
	if Kc == 1 {
		q = cC
		r = cD
		s = c
		t = eB
		u = T
		v = al
		w = cE
		x = cF
		y = d
		z = ai
		A = cG
		B = cj
		C = g
		D = f
		E = cH
		F = i
		G = n
		H = e
		I = cI
		J = cJ
		K = h
		L = cK
		N = am
		O = p
		P = ay
		Q = au
		R = 47
		goto a
	}
	goto w
lB:
	Jx = m.G2
	Jy = m.G2
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)))
	*(*int32)(unsafe.Add(a, uint32(Jx))) = Jz - 16
	JA = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(JA)))
	JB = *(*int32)(unsafe.Add(a, uint32(hH)))
	JC = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	JD = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	JE = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	nF = JB
	u5 = JC
	u6 = JE
	u7 = JD
	goto lC
lK:
	J3 = m.G2
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)))
	*(*int32)(unsafe.Add(a, uint32(J4))) = 0
	J5 = m.G2
	J6 = m.G2
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)))
	*(*int32)(unsafe.Add(a, uint32(J5))) = J7 + 4
	J8 = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(J8)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = nF
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = nJ
	*(*int32)(unsafe.Add(a, uint32(hJ)+8)) = nL
	*(*int32)(unsafe.Add(a, uint32(hJ)+12)) = nK
	J9 = m.G2
	Ka = m.G2
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)))
	*(*int32)(unsafe.Add(a, uint32(J9))) = Kb + 16
	goto aq
lD:
	JG = m.G2
	JH = m.G2
	JI = *(*int32)(unsafe.Add(a, uint32(JH)))
	*(*int32)(unsafe.Add(a, uint32(JG))) = JI - 4
	JJ = m.G2
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)))
	JL = *(*int32)(unsafe.Add(a, uint32(JK)))
	u8 = JL
	goto lE
lF:
	JN = m.G0
	nG = JN - 16
	m.G0 = nG
	eC = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(nG)+12)) = eC
	JO = *(*int32)(unsafe.Add(a, uint32(eC+8)))
	cL = JO
lL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JP = *(*int32)(unsafe.Add(a, uint32(cL)))
	if JP != 0 {
		goto lM
	}
lN:
	JR = *(*int32)(unsafe.Add(a, uint32(cL+16)))
	JS = *(*int32)(unsafe.Add(a, uint32(JR)))
	if JS&2147418113 == 1717960705 {
		goto lO
	}
	u9 = cL + 28
	JV = *(*int32)(unsafe.Add(a, uint32(eC)))
	JW = *(*int32)(unsafe.Add(a, uint32(eC+4)))
	if uint32(u9) < uint32(JV+JW<<2) {
		cL = u9
		goto lL
	}
	hI = 0
p:
	nJ = hI
	nK = eC
	nL = nG
	goto lG
lP:
	nH = *(*int32)(unsafe.Add(a, uint32(cL+16)))
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	if JX&2 != 0 {
		hI = nH
		goto p
	}
	va = nH
lQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JY = *(*int32)(unsafe.Add(a, uint32(va-4)))
	nI = JY & -4
	JZ = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	if JZ&2 == 0 {
		va = nI
		goto lQ
	}
	hI = nI
	goto p
lM:
	JQ = *(*int32)(unsafe.Add(a, uint32(cL+8)))
	if JQ != 0 {
		goto lP
	}
	goto lN
lO:
	JT = *(*int32)(unsafe.Add(a, uint32(cL+8)))
	JU = *(*int32)(unsafe.Add(a, uint32(JT+4)))
	hI = JU
	goto p
lH:
	vc = 1
	m.StepsLeft = b - 1
	Fn8544(m, nK, nJ, vc, nF)
	a = m.M
	b = m.StepsLeft
	J1 = m.G1
	if J1 == vc {
		goto lK
	}
	goto lI
lJ:
	m.G0 = nL + 16
	goto aq
fJ:
	vd = 0
	Ke = m.G1
	if Ke == 2 {
		goto lR
	}
	hL = al
	nM = au
	nN = cj
	nO = vd
lS:
	Kn = m.G1
	Ko = m.G1
	if Ko == 2 {
		goto lT
	}
	ve = vd
lU:
	if base.B2i32(Kn == 0)|base.B2i32(ve == 0) != 0 {
		goto lV
	}
	vh = hL
lW:
	Kx = m.G1
	if Kx == 0 {
		goto lX
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	KH = m.G1
	if KH == 1 {
		q = cC
		r = cD
		s = c
		t = eB
		u = T
		v = al
		w = cE
		x = cF
		y = d
		z = ai
		A = cG
		B = cj
		C = g
		D = f
		E = cH
		F = i
		G = n
		H = e
		I = cI
		J = cJ
		K = h
		L = cK
		N = am
		O = p
		P = ay
		Q = au
		R = 48
		goto a
	}
	hN = vi
	goto fK
lR:
	Kf = m.G2
	Kg = m.G2
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)))
	*(*int32)(unsafe.Add(a, uint32(Kf))) = Kh - 16
	Ki = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(Ki)))
	Kj = *(*int32)(unsafe.Add(a, uint32(hK)))
	Kk = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	Kl = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	Km = *(*int32)(unsafe.Add(a, uint32(hK)+12))
	hL = Kj
	nM = Kk
	nN = Kl
	nO = Km
	goto lS
lY:
	Ky = m.G2
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)))
	*(*int32)(unsafe.Add(a, uint32(Kz))) = vg
	KA = m.G2
	KB = m.G2
	KC = *(*int32)(unsafe.Add(a, uint32(KB)))
	*(*int32)(unsafe.Add(a, uint32(KA))) = KC + 4
	KD = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(KD)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hL
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = nM
	*(*int32)(unsafe.Add(a, uint32(hM)+8)) = nN
	*(*int32)(unsafe.Add(a, uint32(hM)+12)) = nO
	KE = m.G2
	KF = m.G2
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	*(*int32)(unsafe.Add(a, uint32(KE))) = KG + 16
	vi = 0
	goto ar
lT:
	Kp = m.G2
	Kq = m.G2
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)))
	*(*int32)(unsafe.Add(a, uint32(Kp))) = Kr - 4
	Ks = m.G2
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)))
	Ku = *(*int32)(unsafe.Add(a, uint32(Kt)))
	ve = Ku
	goto lU
lV:
	vf = 1
	vg = 0
	m.StepsLeft = b - 1
	Kv = Fn6847(m, hL, nM, nN, nO, vf, vg)
	a = m.M
	b = m.StepsLeft
	Kw = m.G1
	if Kw == vf {
		goto lY
	}
	vh = Kv
	goto lW
lX:
	vi = vh
	goto ar
fL:
	vj = base.B2i32(0 <= hN)
	if 0 <= hN {
		df = cC
		m5 = cD
		tT = vj
		tU = T
		tV = cE
		g8 = cF
		er = cG
		aj = cj
		at = cH
		aR = cI
		aS = cJ
		aT = cK
		tW = au
		goto eI
	}
	vk = vj
	goto fM
fN:
	vl = base.B2i32(T == 0)
	if T == 0 {
		ap = hO
		a8 = vl
		a9 = hP
		aB = T
		aC = al
		aD = hQ
		aE = hR
		aq = ai
		az = hS
		aF = hT
		aG = hU
		aH = hV
		aI = hW
		aJ = hX
		aK = am
		aL = ay
		aM = au
		goto b
	}
	if T == 0 {
		goto as
	}
	if T&3 != 0 {
		goto as
	}
	KK = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = KK & -4097
as:
	vm = vl
	goto fO
fP:
	vn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eD = base.B2i32(vn <= 0)
	cM = vn
	goto fQ
fR:
	if eD != 0 {
		nR = ap
		nS = eD
		goto y
	}
	if f != 2 {
		goto at
	}
	if e < 0 {
		goto at
	}
	if cM <= ap {
		nR = ap
		nS = eD
		goto y
	}
at:
	dr = cM - ap
	goto fS
fT:
	m.StepsLeft = b - 1
	KO = Fn7554(m, aq, c, ap, dr, az)
	a = m.M
	b = m.StepsLeft
	KP = m.G1
	if KP == 1 {
		q = ap
		r = dr
		s = c
		t = cM
		u = aB
		v = aC
		w = aD
		x = aE
		y = d
		z = aq
		A = az
		B = aF
		C = g
		D = f
		E = aG
		F = i
		G = n
		H = e
		I = aH
		J = aI
		K = h
		L = aJ
		N = aK
		O = p
		P = aL
		Q = aM
		R = 49
		goto a
	}
	vo = KO
	goto fU
fV:
	KR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if KR&32 != 0 {
		goto lZ
	}
	nQ = g
l0:
	KT = base.B2i32(nQ != d)
	if nQ != d {
		oz = KT
		oA = dr
		oB = c
		oC = cM
		oD = aB
		oE = j
		oF = aC
		oG = aD
		oH = aE
		oI = d
		oJ = aq
		oK = az
		oL = aF
		oM = g
		oN = f
		oO = aG
		oP = i
		oQ = n
		oR = e
		oS = aH
		oT = aI
		oU = h
		oV = aJ
		oW = aK
		oX = p
		oY = aL
		oZ = aM
		goto G
	}
	vp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	vq = base.B2i32(i != vp)
	if i != vp {
		oz = vq
		oA = dr
		oB = c
		oC = cM
		oD = aB
		oE = j
		oF = aC
		oG = aD
		oH = aE
		oI = d
		oJ = aq
		oK = az
		oL = aF
		oM = g
		oN = f
		oO = aG
		oP = i
		oQ = n
		oR = e
		oS = aH
		oT = aI
		oU = h
		oV = aJ
		oW = aK
		oX = p
		oY = aL
		oZ = aM
		goto G
	}
	vr = vq
	goto fW
lZ:
	KS = *(*int32)(unsafe.Add(a, uint32(g)))
	nQ = KS
	goto l0
fX:
	vs = aq
	goto fY
fZ:
	vt = c
	goto f0
f1:
	m.G0 = h + 16
	m.StepsLeft = b
	return ds
f3:
	oh = 0
	KX = m.G1
	if KX == 2 {
		goto l1
	}
	hZ = hY
	vu = oh
	vv = oh
l2:
	K5 = m.G1
	if K5 == 2 {
		goto l3
	}
	oj = oh
l4:
	Lc = m.G1
	if Lc == 0 {
		goto l5
	}
	h0 = vu
	ok = vv
l6:
	Lf = m.G1
	vx = 0
	if base.B2i32(Lf == vx)|base.B2i32(oj == vx) != 0 {
		goto l7
	}
	ol = hZ
l8:
	Li = m.G1
	if Li == 0 {
		goto l9
	}
ma:
	Lk = m.G1
	if base.B2i32(Lk == 0)|base.B2i32(oj == 1) != 0 {
		goto mb
	}
mc:
	Lm = m.G1
	if Lm == 0 {
		goto md
	}
me:
	Lw = m.G1
	if Lw == 1 {
		q = nT
		r = nU
		s = nV
		t = nW
		u = nX
		v = hY
		w = nY
		x = nZ
		y = n0
		z = n1
		A = n2
		B = n3
		C = n4
		D = n5
		E = n6
		F = n7
		G = n8
		H = n9
		I = oa
		J = ob
		K = h
		L = oc
		N = od
		O = oe
		P = of
		Q = og
		R = 50
		goto a
	}
	goto f4
l1:
	KY = m.G2
	KZ = m.G2
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	*(*int32)(unsafe.Add(a, uint32(KY))) = K0 - 12
	K1 = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(K1)))
	K2 = *(*int32)(unsafe.Add(a, uint32(oi)))
	K3 = *(*int32)(unsafe.Add(a, uint32(oi)+8))
	K4 = *(*int32)(unsafe.Add(a, uint32(oi)+4))
	hZ = K2
	vu = K4
	vv = K3
	goto l2
au:
	Ln = m.G2
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)))
	*(*int32)(unsafe.Add(a, uint32(Lo))) = vA
	Lp = m.G2
	Lq = m.G2
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	*(*int32)(unsafe.Add(a, uint32(Lp))) = Lr + 4
	Ls = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(Ls)))
	*(*int32)(unsafe.Add(a, uint32(om))) = vz
	*(*int32)(unsafe.Add(a, uint32(om)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(om)+8)) = ok
	Lt = m.G2
	Lu = m.G2
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu)))
	*(*int32)(unsafe.Add(a, uint32(Lt))) = Lv + 12
	goto me
l3:
	K6 = m.G2
	K7 = m.G2
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)))
	*(*int32)(unsafe.Add(a, uint32(K6))) = K8 - 4
	K9 = m.G2
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	Lb = *(*int32)(unsafe.Add(a, uint32(La)))
	oj = Lb
	goto l4
l5:
	Ld = m.G0
	vw = Ld - 16
	m.G0 = vw
	Le = *(*int32)(unsafe.Add(a, _consts[48]))
	h0 = vw
	ok = Le
	goto l6
l7:
	m.StepsLeft = b - 1
	Lg = Fn4179(m, hZ)
	a = m.M
	b = m.StepsLeft
	Lh = m.G1
	if Lh == 1 {
		vz = hZ
		vA = 0
		goto au
	}
	ol = Lg
	goto l8
l9:
	Lj = *(*int32)(unsafe.Add(a, uint32(ol+4)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = Lj
	goto ma
mb:
	m.StepsLeft = b - 1
	Fn3887(m, ok, 16813307, h0)
	a = m.M
	b = m.StepsLeft
	vy = 1
	Ll = m.G1
	if Ll == vy {
		vz = ol
		vA = vy
		goto au
	}
	goto mc
md:
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	Lz = *(*int32)(unsafe.Add(a, _consts[47]))
	is = Lz
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn3887(m, is, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	LB = m.G1
	if LB == 1 {
		q = is
		r = h1
		s = h2
		t = h3
		u = h4
		v = h6
		w = h7
		x = h8
		y = h9
		z = ia
		A = ib
		B = ic
		C = id
		D = ie
		E = ig
		F = ih
		G = ii
		H = ij
		I = ik
		J = il
		K = im
		L = in
		N = io
		O = ip
		P = iq
		Q = ir
		R = 51
		goto a
	}
	goto f9
ga:
	base.Wasm_trap_unreachable()
	for {
	}
gb:
	LE = *(*int32)(unsafe.Add(a, _consts[47]))
	iT = LE
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn3887(m, iT, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	LG = m.G1
	if LG == 1 {
		q = iT
		r = it
		s = iu
		t = iv
		u = iw
		v = iy
		w = iz
		x = iA
		y = iB
		z = iC
		A = iD
		B = iE
		C = iF
		D = iG
		E = iH
		F = iI
		G = iJ
		H = iK
		I = iL
		J = iM
		K = iN
		L = iO
		N = iP
		O = iQ
		P = iR
		Q = iS
		R = 52
		goto a
	}
	goto ge
gf:
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	op = 0
	LJ = m.G1
	if LJ == 2 {
		goto mf
	}
	jk = e2
	vB = op
	vC = op
mg:
	LR = m.G1
	if LR == 2 {
		goto mh
	}
	or = op
mi:
	LY = m.G1
	if LY == 0 {
		goto mj
	}
	jl = vB
	os = vC
mk:
	L2 = m.G1
	vE = 0
	if base.B2i32(L2 == vE)|base.B2i32(or == vE) != 0 {
		goto ml
	}
	ot = jk
mm:
	Ma = m.G1
	if Ma == 0 {
		goto mn
	}
mo:
	Mc = m.G1
	if base.B2i32(Mc == 0)|base.B2i32(or == 1) != 0 {
		goto mp
	}
mq:
	Me = m.G1
	if Me == 0 {
		goto mr
	}
ms:
	Mo = m.G1
	if Mo == 1 {
		q = iU
		r = iV
		s = e2
		t = iW
		u = iX
		v = iZ
		w = i0
		x = i1
		y = i2
		z = i3
		A = i4
		B = i5
		C = i6
		D = i7
		E = i8
		F = i9
		G = ja
		H = jb
		I = jc
		J = jd
		K = je
		L = jf
		N = jg
		O = jh
		P = ji
		Q = jj
		R = 53
		goto a
	}
	goto gh
mf:
	LK = m.G2
	LL = m.G2
	LM = *(*int32)(unsafe.Add(a, uint32(LL)))
	*(*int32)(unsafe.Add(a, uint32(LK))) = LM - 12
	LN = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(LN)))
	LO = *(*int32)(unsafe.Add(a, uint32(oq)))
	LP = *(*int32)(unsafe.Add(a, uint32(oq)+8))
	LQ = *(*int32)(unsafe.Add(a, uint32(oq)+4))
	jk = LO
	vB = LQ
	vC = LP
	goto mg
av:
	Mf = m.G2
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)))
	*(*int32)(unsafe.Add(a, uint32(Mg))) = vH
	Mh = m.G2
	Mi = m.G2
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)))
	*(*int32)(unsafe.Add(a, uint32(Mh))) = Mj + 4
	Mk = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(Mk)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = vG
	*(*int32)(unsafe.Add(a, uint32(ou)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(ou)+8)) = os
	Ml = m.G2
	Mm = m.G2
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)))
	*(*int32)(unsafe.Add(a, uint32(Ml))) = Mn + 12
	goto ms
mh:
	LS = m.G2
	LT = m.G2
	LU = *(*int32)(unsafe.Add(a, uint32(LT)))
	*(*int32)(unsafe.Add(a, uint32(LS))) = LU - 4
	LV = m.G2
	LW = *(*int32)(unsafe.Add(a, uint32(LV)))
	LX = *(*int32)(unsafe.Add(a, uint32(LW)))
	or = LX
	goto mi
mj:
	LZ = m.G0
	vD = LZ - 16
	m.G0 = vD
	L0 = *(*int32)(unsafe.Add(a, _consts[48]))
	jl = vD
	os = L0
	goto mk
ml:
	m.StepsLeft = b - 1
	L6 = Fn4179(m, jk)
	a = m.M
	b = m.StepsLeft
	L9 = m.G1
	if L9 == 1 {
		vG = jk
		vH = 0
		goto av
	}
	ot = L6
	goto mm
mn:
	Mb = *(*int32)(unsafe.Add(a, uint32(ot+4)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = Mb
	goto mo
mp:
	m.StepsLeft = b - 1
	Fn3887(m, os, 16813307, jl)
	a = m.M
	b = m.StepsLeft
	vF = 1
	Md = m.G1
	if Md == vF {
		vG = ot
		vH = vF
		goto av
	}
	goto mq
mr:
	base.Wasm_trap_unreachable()
	for {
	}
gi:
	base.Wasm_trap_unreachable()
	for {
	}
gj:
	Mr = *(*int32)(unsafe.Add(a, _consts[47]))
	jM = Mr
	goto gk
gl:
	m.StepsLeft = b - 1
	Fn3887(m, jM, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	Mt = m.G1
	if Mt == 1 {
		q = jM
		r = jm
		s = jn
		t = jo
		u = jp
		v = jr
		w = js
		x = jt
		y = ju
		z = jv
		A = jw
		B = jx
		C = jy
		D = jz
		E = jA
		F = jB
		G = jC
		H = jD
		I = jE
		J = jF
		K = jG
		L = jH
		N = jI
		O = jJ
		P = jK
		Q = jL
		R = 54
		goto a
	}
	goto gm
gn:
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	Mw = *(*int32)(unsafe.Add(a, _consts[47]))
	kd = Mw
	goto gq
gr:
	m.StepsLeft = b - 1
	Fn3887(m, kd, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	My = m.G1
	if My == 1 {
		q = kd
		r = jN
		s = jO
		t = jP
		u = jQ
		v = jS
		w = jT
		x = jU
		y = jV
		z = jW
		A = jX
		B = jY
		C = jZ
		D = j0
		E = j1
		F = j2
		G = j3
		H = j4
		I = j5
		J = j6
		K = j7
		L = j8
		N = j9
		O = ka
		P = kb
		Q = kc
		R = 55
		goto a
	}
	goto gs
gt:
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	MB = *(*int32)(unsafe.Add(a, _consts[47]))
	kE = MB
	goto gv
gw:
	m.StepsLeft = b - 1
	Fn3887(m, kE, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	MD = m.G1
	if MD == 1 {
		q = kE
		r = ke
		s = kf
		t = kg
		u = kh
		v = kj
		w = kk
		x = kl
		y = km
		z = kn
		A = ko
		B = kp
		C = kq
		D = kr
		E = ks
		F = kt
		G = ku
		H = kv
		I = kw
		J = kx
		K = ky
		L = kz
		N = kA
		O = kB
		P = kC
		Q = kD
		R = 56
		goto a
	}
	goto gx
gy:
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	MG = *(*int32)(unsafe.Add(a, _consts[47]))
	k5 = MG
	goto gA
gB:
	m.StepsLeft = b - 1
	Fn3887(m, k5, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	MI = m.G1
	if MI == 1 {
		q = k5
		r = kF
		s = kG
		t = kH
		u = kI
		v = kK
		w = kL
		x = kM
		y = kN
		z = kO
		A = kP
		B = kQ
		C = kR
		D = kS
		E = kT
		F = kU
		G = kV
		H = kW
		I = kX
		J = kY
		K = kZ
		L = k0
		N = k1
		O = k2
		P = k3
		Q = k4
		R = 57
		goto a
	}
	goto gC
gD:
	base.Wasm_trap_unreachable()
	for {
	}
gE:
	ML = *(*int32)(unsafe.Add(a, _consts[47]))
	o0 = ML
	goto gF
gG:
	m.StepsLeft = b - 1
	Fn3887(m, o0, 16899821, 0)
	a = m.M
	b = m.StepsLeft
	MN = m.G1
	if MN == 1 {
		q = o0
		r = oA
		s = oB
		t = oC
		u = oD
		v = oF
		w = oG
		x = oH
		y = oI
		z = oJ
		A = oK
		B = oL
		C = oM
		D = oN
		E = oO
		F = oP
		G = oQ
		H = oR
		I = oS
		J = oT
		K = oU
		L = oV
		N = oW
		O = oX
		P = oY
		Q = oZ
		R = 58
		goto a
	}
	goto gH
gI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8180(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aw, ov, ow, ox, oy, oz, ai, oA, oB, oC, oD, oE, oF, oG, s, x int32
	var i0, i1, i2, cj, bH, oH, oI, oJ, oK, oL, oM, oN, e, oO, oP, i3 int32
	var i4, ab, dn, b, oQ, do, oR, i5, i6, i7, dp, oS, i8, oT, oU, fq int32
	var oV, bI, dq, oW, dr, oX, fr, oY, oZ, i9, t, fs, o0, B, o1, ft int32
	var o2, o3, o4, o5, o6, fu, o7, o8, o9, ck, ja, jb, pa, pb, pc, pd int32
	var pe, pf, pg, jc, ph, jd, pi, ds, dt, pj, je, fv, pk, pl, bn, pm int32
	var fw, jf, pn, jg, jh, po, pp, pq, pr, ps, pt, fx, pu, pv, pw, ji int32
	var px, aj, py, cl, pz, jj, du, pA, jk, jl, jm, dv, pB, pC, pD, fy int32
	var pE, aZ, dw, pF, dx, pG, jn, pH, pI, dy, pJ, pK, pL, jo, fz, dz int32
	var pM, jp, jq, fA, fB, pN, fC, pO, pP, pQ, pR, pS, fD, pT, pU, pV int32
	var cm, jr, js, pW, pX, pY, pZ, p0, p1, p2, jt, p3, ju, p4, dA, dB int32
	var p5, jv, fE, p6, p7, bo, p8, fF, jw, p9, jx, jy, qa, qb, qc, qd int32
	var qe, qf, fG, qg, qh, qi, jz, qj, L, qk, cn, ql, jA, dC, qm, jB int32
	var jC, jD, dD, qn, qo, qp, fH, qq, a0, dE, qr, dF, qs, jE, qt, qu int32
	var dG, qv, qw, qx, jF, fI, dH, qy, jG, jH, jI, dI, qz, jJ, fJ, fK int32
	var qA, qB, qC, jK, fL, fM, Y, dJ, qD, jL, jM, dK, jN, fN, jO, jP int32
	var jQ, jR, fO, jS, co, dL, Z, qE, qF, jT, qG, qH, qI, qJ, qK, fP int32
	var qL, jU, qM, qN, qO, qP, qQ, qR, qS, jV, qT, jW, qU, dM, qV, jX int32
	var jY, qW, qX, ax, qY, jZ, j0, j1, qZ, j2, q0, q1, q2, q3, q4, q5 int32
	var q6, fQ, q7, q8, q9, fR, ra, ac, rb, fS, rc, rd, j3, re, rf, H int32
	var j4, j5, rg, j6, j7, j8, N, fT, rh, fU, ri, rj, rk, rl, rm, fV int32
	var rn, ro, rp, dN, bJ, j9, rq, rr, rs, rt, ru, rv, rw, ka, rx, ry int32
	var kb, bK, rz, kc, rA, rB, a1, rC, kd, ke, rD, rE, fW, kf, dO, fX int32
	var cp, fY, kg, kh, rF, fZ, rG, ki, f0, rH, rI, rJ, rK, rL, rM, f1 int32
	var rN, rO, rP, kj, rQ, dP, rR, rS, dQ, rT, cq, rU, rV, rW, rX, rY int32
	var ay, rZ, r0, r1, r2, r3, r4, r5, r6, r7, cr, f2, f3, f4, f5, f6 int32
	var kk, f7, f8, r8, r9, sa, sb, sc, sd, se, f9, sf, sg, ga, a2, sh int32
	var kl, si, sj, gb, sk, km, kn, bp, ko, gc, gd, ge, sl, sm, gf, gg int32
	var gh, dR, gi, gj, sn, so, kp, sp, kq, sq, kr, ks, kt, ku, sr, ss int32
	var st, su, sv, sw, az, sx, sy, sz, kv, sA, bL, sB, bq, kw, sC, kx int32
	var ak, aA, aB, sD, bM, bN, bO, sE, dS, a3, a4, sF, sG, sH, ky, ad int32
	var gk, sI, sJ, sK, kz, sL, a5, kA, kB, O, dT, sM, kC, kD, kE, gl int32
	var sN, gm, sO, sP, sQ, sR, sS, gn, sT, sU, sV, dU, bP, kF, sW, sX int32
	var sY, sZ, s0, s1, s2, kG, s3, s4, kH, bQ, s5, kI, s6, s7, a6, s8 int32
	var kJ, kK, s9, ta, gp, kL, dV, gq, cs, gr, kM, kN, tb, gs, tc, kO int32
	var gt, td, te, tf, tg, th, ti, gu, tj, tk, tl, kP, tm, dW, tn, to int32
	var dX, tp, ct, tq, tr, ts, tt, tu, aC, tv, tw, tx, ty, tz, tA, tB int32
	var tC, tD, cu, gv, gw, gx, gy, gz, kQ, gA, gB, tE, tF, tG, tH, tI int32
	var tJ, tK, gC, tL, tM, gD, a7, tN, kR, tO, tP, gE, tQ, kS, kT, br int32
	var kU, gF, gG, gH, tR, tS, gI, gJ, gK, dY, gL, gM, tT, tU, kV, tV int32
	var kW, tW, kX, kY, kZ, k0, tX, tY, tZ, t0, t1, t2, aD, t3, t4, t5 int32
	var k1, t6, bR, t7, dZ, k2, t8, k3, gN, k4, cv, t9, bS, bT, a8, ua int32
	var cw, cx, ub, uc, ud, d, bU, bs, aE, aF, ue, d0, uf, ug, uh, d1 int32
	var cy, ui, uj, uk, gO, ul, d2, um, k5, k6, k7, bt, C, bV, cz, un int32
	var cA, uo, k8, up, uq, gP, ur, k9, us, la, P, aG, ut, lb, gQ, lc int32
	var d3, uu, ld, le, lf, d4, uv, uw, ux, gR, uy, a9, d5, uz, d6, uA int32
	var lg, uB, uC, d7, uD, uE, uF, lh, d8, d9, uG, li, gS, gT, gU, gV int32
	var uH, uI, ea, uJ, uK, uL, A, gW, gX, gY, gZ, uM, eb, lj, lk, cB int32
	var al, cC, ll, lm, ln, cD, cE, lo, lp, lq, cF, am, lr, ls, lt, g0 int32
	var cG, g1, lu, uN, lv, g2, uO, cH, g3, lw, lx, uP, uQ, cI, ba, ec int32
	var ae, uR, uS, uT, uU, uV, uW, g4, uX, uY, uZ, bW, ly, bX, u0, u1 int32
	var u2, u3, u4, u5, u6, lz, u7, u8, lA, cJ, lB, u9, va, lC, lD, vb int32
	var vc, lE, vd, lF, lG, ve, vf, vg, vh, vi, vj, vk, g5, vl, vm, vn int32
	var lH, vo, bY, vp, vq, ed, vr, g6, vs, vt, vu, vv, vw, ee, vx, vy int32
	var vz, vA, Q, bb, lI, lJ, vB, vC, vD, vE, vF, vG, vH, ef, vI, vJ int32
	var lK, g7, cK, vK, eg, vL, lL, lM, lN, g8, vM, lO, vN, vO, g9, vP int32
	var bu, cL, vQ, vR, ha, vS, vT, eh, vU, vV, vW, lP, ei, vX, hb, hc int32
	var hd, vY, vZ, v0, v1, v2, v3, ej, v4, v5, v6, lQ, v7, ek, v8, lR int32
	var lS, v9, el, em, en, wa, wb, wc, eo, ep, bv, wd, we, wf, eq, bZ int32
	var wg, wh, wi, cM, wj, wk, er, wl, wm, wn, I, an, ao, ap, G, wo int32
	var es, et, eu, wp, wq, wr, ev, ew, bw, ws, wt, wu, ex, b0, wv, ww int32
	var wx, cN, wy, wz, ey, wA, wB, wC, R, aH, aI, aJ, J, wD, ez, eA int32
	var eB, wE, wF, wG, eC, eD, bx, wH, wI, wJ, eE, b1, wK, wL, wM, cO int32
	var wN, wO, eF, wP, wQ, wR, u, he, eG, aa, y, wS, eH, wT, wU, wV int32
	var aK, wW, hf, wX, wY, lT, wZ, w0, S, lU, lV, w1, lW, lX, lY, T int32
	var hg, w2, hh, w3, w4, w5, w6, w7, hi, w8, w9, xa, eI, b2, lZ, xb int32
	var xc, xd, xe, xf, xg, xh, l2, xi, xj, l3, b3, xk, l4, xl, xm, bc int32
	var xn, l5, l6, xo, xp, hj, l7, eJ, hk, cP, hl, l8, l9, xq, hm, xr int32
	var ma, hn, xs, xt, xu, xv, xw, xx, ho, xy, xz, xA, mb, xB, eK, xC int32
	var xD, eL, xE, cQ, xF, xG, xH, xI, xJ, aL, xK, xL, xM, xN, xO, xP int32
	var xQ, xR, xS, cR, hp, hq, hr, hs, ht, mc, hu, hv, xT, xU, xV, xW int32
	var xX, xY, xZ, hw, x0, x1, hx, bd, x2, md, x3, x4, hy, x5, me, mf int32
	var by, mg, hz, hA, hB, x6, x7, hC, hD, hE, eM, hF, hG, x8, x9, mh int32
	var ya, mi, yb, mj, mk, ml, mm, yc, yd, ye, yf, yg, yh, aM, yi, yj int32
	var yk, mn, yl, b4, ym, bz, mo, yn, mp, aq, aN, aO, yo, cS, cT, cU int32
	var yp, eN, eO, eP, yq, yr, ys, eQ, cV, U, yt, yu, yv, eR, yw, yx int32
	var yy, aP, yz, hH, yA, yB, mq, yC, yD, V, mr, ms, yE, mt, mu, mv int32
	var W, hI, yF, hJ, yG, yH, yI, yJ, yK, hK, yL, yM, yN, eS, b5, mw int32
	var yO, yP, yQ, yR, yS, yT, yU, mx, yV, yW, my, b6, yX, mz, yY, yZ int32
	var be, y0, mA, mB, y1, y2, hL, mC, eT, hM, cW, hN, mD, mE, y3, hO int32
	var y4, mF, hP, y5, y6, y7, y8, y9, za, hQ, zb, zc, zd, mG, ze, eU int32
	var zf, zg, eV, zh, cX, zi, zj, zk, zl, zm, aQ, zn, zo, zp, zq, zr int32
	var zs, zt, zu, zv, cY, hR, hS, hT, hU, hV, mH, hW, hX, zw, zx, zy int32
	var zz, zA, zB, zC, hY, zD, zE, hZ, bf, zF, mI, zG, zH, h0, zI, mJ int32
	var mK, bA, mL, h1, h2, h3, zJ, zK, h4, h5, h6, eW, h7, h8, zL, zM int32
	var mM, zN, mN, zO, mO, mP, mQ, mR, zP, zQ, zR, zS, zT, zU, aR, zV int32
	var zW, zX, mS, zY, b7, zZ, bB, mT, z0, mU, ar, aS, aT, z1, cZ, c0 int32
	var c1, z2, eX, eY, eZ, z3, z4, z5, e0, bg, F, z6, z7, z8, h9, z9 int32
	var mV, Aa, mW, ia, Ab, mX, mY, e1, ib, Ac, mZ, Ad, Ae, Af, Ag, Ah int32
	var ic, Ai, m0, Aj, Ak, Al, Am, An, Ao, Ap, m1, Aq, m2, Ar, e2, As int32
	var m3, m4, At, Au, aU, Av, m5, m6, m7, Aw, m8, Ax, Ay, Az, AA, AB int32
	var AC, AD, id, AE, AF, AG, ie, AH, ig, AI, ih, ii, AJ, m9, AK, AL int32
	var AM, AN, AO, ij, AP, na, AQ, AR, AS, AT, AU, AV, AW, nb, AX, nc int32
	var AY, e3, AZ, nd, ne, A0, A1, aV, A2, nf, ng, nh, A3, ni, A4, A5 int32
	var A6, A7, A8, A9, Ba, ik, Bb, Bc, Bd, il, Be, nj, im, in, Bf, nk int32
	var c2, e4, Bg, c3, Bh, nl, Bi, Bj, e5, Bk, nm, nn, io, ip, Bl, iq int32
	var ir, Bm, e6, b8, Bn, Bo, Bp, c4, Bq, Br, Bs, is, Bt, no, e7, c5 int32
	var Bu, Bv, Bw, c6, Bx, By, Bz, it, BA, np, BB, BC, c7, e8, c8, BD int32
	var iu, BE, BF, BG, BH, BI, e9, BJ, BK, BL, BM, X, bh, nq, nr, BN int32
	var BO, BP, BQ, BR, BS, BT, fa, BU, BV, ns, iv, c9, BW, fb, BX, nt int32
	var nu, nv, iw, BY, nw, BZ, B0, ix, B1, bC, da, B2, B3, iy, B4, B5 int32
	var fc, B6, B7, B8, nx, fd, B9, iz, iA, iB, Ca, Cb, Cc, Cd, Ce, Cf int32
	var fe, Cg, Ch, Ci, ny, Cj, db, Ck, b9, ca, cb, cc, cd, ce, Cl, nz int32
	var iC, iD, iE, iF, iG, Cm, Cn, ff, Co, Cp, Cq, nA, nB, nC, nD, nE int32
	var nF, Cr, Cs, iH, Ct, Cu, Cv, f, g, h, i, j, k, l, Cw, Cx int32
	var Cy, Cz, CA, CB, as, CC, CD, CE int32
	var iI, CF, CG, CH, D, E, q, nG, nH, af, at, nI, CI, CJ, bD, nJ int64
	var nK, bi, dc, fg, nL, fh, nM, aW, nN, K, nO, nP, nQ, fi, iJ, nR int64
	var nS, iK, nT, nU, iL, dd, nV, nW, cf, CK, nX, fj, bE, r, iM, w int64
	var nY, nZ, CL, n0, iN, iO, de, ag, n1, n2, CM, n3, iP, n4, df, au int64
	var CN, CO, n5, n6, n7, iQ, CP, n8, iR, iS, dg, av, dh, fk, n9, fl int64
	var oa, aX, ob, bj, oc, CQ, od, iT, oe, v, di, fm, of, fn, og, aY int64
	var oh, bk, oi, CR, oj, iU, ok, ol, z, dj, dk, fo, dl, CS, CT, bF int64
	var om, on, bl, fp, CU, CV, bG, oo, op, bm, iV, dm, iW, ah, CW, CX int64
	var oq, or, cg, ch, ci, iX, iY, iZ, os, ot, ou, n, o, p int64
	aw = 0
	iI = 0
	ov = m.G1
	if ov == 2 {
		goto al
	}
	s = l0
	x = l1
	i0 = aw
	i1 = aw
	i2 = aw
	cj = aw
	bH = aw
	D = iI
	E = iI
	q = iI
am:
	oH = m.G1
	if oH == 2 {
		goto an
	}
	e = aw
ao:
	oO = m.G1
	if oO == 0 {
		goto ap
	}
	ab = i0
	dn = i1
	b = i2
aq:
	oQ = m.G1
	if oQ == 0 {
		goto ar
	}
	do = dn
as:
	oR = m.G1
	if oR == 0 {
		goto at
	}
	dp = do
au:
	oS = m.G1
	i8 = 0
	if base.B2i32(oS == i8)|base.B2i32(e == i8) != 0 {
		goto av
	}
	fq = ab
aw:
	oV = m.G1
	if oV == 0 {
		t = fq
		fs = dp
		goto ax
	}
	bI = fq
	dq = dp
n:
	oW = m.G1
	if oW == 0 {
		goto ay
	}
	dr = dq
az:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(e == 1) != 0 {
		goto aA
	}
	i9 = bI
aB:
	t = i9
	fs = dr
ax:
	o0 = m.G1
	if o0 != 0 {
		goto aC
	}
	B = t & 1
aD:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(e == 2) != 0 {
		goto aE
	}
	aj = fs
aF:
	py = m.G1
	if py != 0 {
		goto aG
	}
	cl = base.B2i32(aj&B == 0)
aH:
	pz = m.G1
	if pz == 0 {
		goto aI
	}
	du = cl
aJ:
	pA = m.G1
	if pA == 0 {
		goto aK
	}
	dv = du
aL:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(e == 3) != 0 {
		goto aM
	}
	fy = aj
aN:
	pE = m.G1
	if pE == 0 {
		fz = dv
		dz = fy >> 1
		goto aO
	}
	aZ = fy
	dw = dv
o:
	pF = m.G1
	if pF == 0 {
		goto aP
	}
	dx = dw
aQ:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(e == 4) != 0 {
		goto aR
	}
	dy = dx
aS:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(e == 5) != 0 {
		goto aT
	}
	jo = aZ
aU:
	fz = dy
	dz = jo
aO:
	pM = m.G1
	if pM == 0 {
		goto aV
	}
	jq = dz
aW:
	fA = jq
	fB = fz
aX:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(e == 6) != 0 {
		goto aY
	}
	L = fA
aZ:
	qk = m.G1
	if qk != 0 {
		goto a0
	}
	cn = base.B2i32(L&B == 0)
a1:
	ql = m.G1
	if ql == 0 {
		goto a2
	}
	dC = cn
a3:
	qm = m.G1
	if qm == 0 {
		goto a4
	}
	dD = dC
a5:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(e == 7) != 0 {
		goto a6
	}
	fH = L
a7:
	qq = m.G1
	if qq == 0 {
		fI = dD
		dH = fH >> 1
		goto a8
	}
	a0 = fH
	dE = dD
p:
	qr = m.G1
	if qr == 0 {
		goto a9
	}
	dF = dE
ba:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(e == 8) != 0 {
		goto bb
	}
	dG = dF
bc:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(e == 9) != 0 {
		goto bd
	}
	jF = a0
be:
	fI = dG
	dH = jF
a8:
	qy = m.G1
	if qy == 0 {
		goto bf
	}
	jH = dH
bg:
	jI = jH
	dI = fI
bh:
	qz = m.G1
	if qz == 0 {
		goto bi
	}
	fK = jI
bj:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(e == 10) != 0 {
		goto bk
	}
	jK = t
bl:
	fL = fK
	fM = B
	Y = dI
	dJ = jK
D:
	qD = m.G1
	if qD == 0 {
		goto bm
	}
	co = dJ
	dL = fL
	Z = fM
	af = D
	at = E
bn:
	qE = m.G1
	if qE|co == 0 {
		goto bo
	}
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(e == 11) != 0 {
		goto bp
	}
	ac = co
bq:
	rb = m.G1
	if rb != 0 {
		goto br
	}
	fS = base.B2i32(ac == 0)
bs:
	rc = m.G1
	if rc == 0 {
		goto bt
	}
	N = ac
	fT = fS
bu:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(e == 12) != 0 {
		goto bv
	}
	dP = fT
bw:
	rR = m.G1
	if rR == 0 {
		goto bx
	}
	dQ = dP
	dc = af
by:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(e == 13) != 0 {
		goto bz
	}
	bL = dQ
bA:
	sB = m.G1
	if sB == 0 {
		goto bB
	}
	ak = N
	aA = bL
	aB = Z
	aW = dc
c:
	sD = m.G1
	if sD != 0 {
		goto bC
	}
	nN = base.I64_extend_i32_u(ak)
bD:
	bM = ak
	bN = aA
	bO = aB
	K = nN
g:
	sE = m.G1
	if sE == 0 {
		goto bE
	}
	dS = bM
	a3 = bN
	a4 = bO
bF:
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(e == 14) != 0 {
		goto bG
	}
bH:
	sH = m.G1
	if sH == 0 {
		goto bI
	}
	ad = x
	gk = dS
bJ:
	sI = m.G1
	if sI == 0 {
		goto bK
	}
	O = ad
	dT = gk
bL:
	sM = m.G1
	if sM == 0 {
		goto bM
	}
	gl = dT
bN:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(e == 15) != 0 {
		goto bO
	}
	dW = gl
bP:
	tn = m.G1
	if tn == 0 {
		goto bQ
	}
	dX = dW
	fi = K
bR:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(e == 16) != 0 {
		goto bS
	}
	bR = dX
bT:
	t7 = m.G1
	if t7 == 0 {
		goto bU
	}
	cv = bR
	dd = fi
k:
	t9 = m.G1
	if t9 == 0 {
		goto bV
	}
	nW = dd
bW:
	bS = O
	bT = cv
	a8 = a3
	cf = nW
h:
	ua = m.G1
	if ua == 0 {
		goto bX
	}
	cw = bS
	cx = bT
	fj = cf
bY:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(e == 17) != 0 {
		goto bZ
	}
b0:
	ud = m.G1
	if ud == 0 {
		b9 = s
		ca = cw
		cb = cx
		cc = a8
		cd = a4
		ce = Y
		cg = fj
		ch = at
		ci = q
		goto i
	}
	d = cw
	bU = cx
	bs = a8
	aE = a4
	aF = Y
	bE = fj
	r = at
j:
	ue = m.G1
	if ue != 0 {
		goto b1
	}
	d0 = b + 400
b2:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(e == 18) != 0 {
		goto b3
	}
b4:
	uh = m.G1
	if uh == 0 {
		goto b5
	}
	d1 = d0
	cy = bs
	w = bE
b6:
	ui = m.G1
	if base.B2i32(ui == 0)|base.B2i32(e == 19) != 0 {
		goto b7
	}
	gO = d1
b8:
	ul = m.G1
	if ul != 0 {
		goto b9
	}
	d2 = base.B2i32(gO == 0)
ca:
	um = m.G1
	if um == 0 {
		goto cb
	}
	bt = d2
	C = cy
	bV = aE
	cz = aF
cc:
	un = m.G1
	if un == 0 {
		goto cd
	}
	cA = cz
ce:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(e == 20) != 0 {
		goto cf
	}
	gP = bt
cg:
	ur = m.G1
	if ur == 0 {
		goto ch
	}
	la = gP
ci:
	P = la
	aG = cA
cj:
	ut = m.G1
	if ut == 0 {
		goto ck
	}
	d3 = bV
cl:
	uu = m.G1
	if uu == 0 {
		goto cm
	}
	d4 = d3
cn:
	uv = m.G1
	if base.B2i32(uv == 0)|base.B2i32(e == 21) != 0 {
		goto co
	}
	gR = P
cp:
	uy = m.G1
	if uy == 0 {
		d8 = d4
		d9 = gR >> 1
		goto cq
	}
	a9 = gR
	d5 = d4
q:
	uz = m.G1
	if uz == 0 {
		goto cr
	}
	d6 = d5
cs:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(e == 22) != 0 {
		goto ct
	}
	d7 = d6
cu:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(e == 23) != 0 {
		goto cv
	}
	lh = a9
cw:
	d8 = d7
	d9 = lh
cq:
	uG = m.G1
	if uG == 0 {
		goto cx
	}
	gS = d9
	gT = C
	gU = d8
	gV = aG
cy:
	uH = m.G1
	if uH == 0 {
		goto cz
	}
	ea = s
cA:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(e == 24) != 0 {
		goto cB
	}
cC:
	uL = m.G1
	if uL == 0 {
		goto cD
	}
	A = ea
	gW = gS
	gX = gT
	gY = gU
	gZ = gV
E:
	uM = m.G1
	if uM == 0 {
		goto cE
	}
	cI = gW
	ba = gX
	ec = gY
	ae = gZ
cF:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(e == 25) != 0 {
		goto cG
	}
	bY = ec
cH:
	vp = m.G1
	if vp == 0 {
		goto cI
	}
	ed = cI
cJ:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(e == 26) != 0 {
		goto cK
	}
	ek = ed
cL:
	v8 = m.G1
	if v8 == 0 {
		goto cM
	}
	lS = ek
cN:
	v9 = m.G1
	if v9 == 0 {
		goto cO
	}
	el = lS
	em = ba
	en = bY
cP:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(e == 27) != 0 {
		goto cQ
	}
cR:
	wc = m.G1
	if wc == 0 {
		goto cS
	}
	eo = el
	ep = em
	bv = en
	iN = w
cT:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(e == 28) != 0 {
		goto cU
	}
cV:
	wf = m.G1
	if wf == 0 {
		goto cW
	}
	eq = eo
	bZ = ep
	de = iN
cX:
	wg = m.G1
	if base.B2i32(wg == 0)|base.B2i32(e == 29) != 0 {
		goto cY
	}
	cM = eq
cZ:
	wj = m.G1
	if wj == 0 {
		goto c0
	}
	er = A
c1:
	wl = m.G1
	if base.B2i32(wl == 0)|base.B2i32(e == 30) != 0 {
		goto c2
	}
c3:
	wn = m.G1
	if wn == 0 {
		goto c4
	}
	I = er
	an = cM
	ao = bZ
	ap = bv
	G = ae
	ag = de
b:
	wo = m.G1
	if wo == 0 {
		goto c5
	}
	es = an
	et = ao
	eu = ap
c6:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(e == 31) != 0 {
		goto c7
	}
c8:
	wr = m.G1
	if wr == 0 {
		goto c9
	}
	ev = es
	ew = et
	bw = eu
	iP = ag
da:
	ws = m.G1
	if base.B2i32(ws == 0)|base.B2i32(e == 32) != 0 {
		goto db
	}
dc:
	wu = m.G1
	if wu == 0 {
		goto dd
	}
	ex = ev
	b0 = ew
	df = iP
de:
	wv = m.G1
	if base.B2i32(wv == 0)|base.B2i32(e == 33) != 0 {
		goto df
	}
	cN = ex
dg:
	wy = m.G1
	if wy == 0 {
		goto dh
	}
	ey = I
di:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(e == 34) != 0 {
		goto dj
	}
dk:
	wC = m.G1
	if wC == 0 {
		goto dl
	}
	R = ey
	aH = cN
	aI = b0
	aJ = bw
	J = G
	au = df
d:
	wD = m.G1
	if wD == 0 {
		goto dm
	}
	ez = aH
	eA = aI
	eB = aJ
	iQ = au
dn:
	wE = m.G1
	if base.B2i32(wE == 0)|base.B2i32(e == 35) != 0 {
		goto do
	}
dp:
	wG = m.G1
	if wG == 0 {
		goto dq
	}
	eC = ez
	eD = eA
	bx = eB
	iR = iQ
dr:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(e == 36) != 0 {
		goto ds
	}
dt:
	wJ = m.G1
	if wJ == 0 {
		goto du
	}
	eE = eC
	b1 = eD
	dg = iR
dv:
	wK = m.G1
	if base.B2i32(wK == 0)|base.B2i32(e == 37) != 0 {
		goto dw
	}
	cO = eE
dx:
	wN = m.G1
	if wN == 0 {
		goto dy
	}
	eF = R
dz:
	wP = m.G1
	if base.B2i32(wP == 0)|base.B2i32(e == 38) != 0 {
		goto dA
	}
dB:
	wR = m.G1
	if wR == 0 {
		goto dC
	}
	u = eF
	he = cO
	eG = b1
	aa = bx
	y = J
	av = dg
F:
	wS = m.G1
	if wS != 0 {
		goto dD
	}
	eH = b + 400
dE:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(e == 39) != 0 {
		goto dF
	}
	aK = eH
dG:
	wW = m.G1
	if wW != 0 {
		goto dH
	}
	hf = aK & 3
dI:
	wX = m.G1
	if wX == 0 {
		goto dJ
	}
	T = aK
	hg = hf
dK:
	w2 = m.G1
	if base.B2i32(w2 == 0)|base.B2i32(e == 40) != 0 {
		goto dL
	}
	eK = hg
dM:
	xC = m.G1
	if xC == 0 {
		goto dN
	}
	eL = eK
	dh = av
dO:
	xE = m.G1
	if base.B2i32(xE == 0)|base.B2i32(e == 41) != 0 {
		goto dP
	}
	b4 = eL
dQ:
	ym = m.G1
	if ym == 0 {
		goto dR
	}
	aq = T
	aN = b4
	aO = aa
	aX = dh
e:
	yo = m.G1
	if yo != 0 {
		goto dS
	}
	ob = base.I64_extend_i32_u(aq)
dT:
	cS = aq
	cT = aN
	cU = aO
	bj = ob
l:
	yp = m.G1
	if yp == 0 {
		goto dU
	}
	eN = cS
	eO = cT
	eP = cU
dV:
	yq = m.G1
	if base.B2i32(yq == 0)|base.B2i32(e == 42) != 0 {
		goto dW
	}
dX:
	ys = m.G1
	if ys == 0 {
		goto dY
	}
	eQ = eN
	cV = eO
	U = eP
	iT = bj
dZ:
	yt = m.G1
	if base.B2i32(yt == 0)|base.B2i32(e == 43) != 0 {
		goto d0
	}
d1:
	yv = m.G1
	if yv == 0 {
		goto d2
	}
	eR = eQ
	v = iT
d3:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(e == 44) != 0 {
		goto d4
	}
	aP = eR
d5:
	yz = m.G1
	if yz != 0 {
		goto d6
	}
	hH = aP & 3
d7:
	yA = m.G1
	if yA == 0 {
		goto d8
	}
	W = aP
	hI = hH
d9:
	yF = m.G1
	if base.B2i32(yF == 0)|base.B2i32(e == 45) != 0 {
		goto ea
	}
	eU = hI
eb:
	zf = m.G1
	if zf == 0 {
		goto ec
	}
	eV = eU
	di = r
ed:
	zh = m.G1
	if base.B2i32(zh == 0)|base.B2i32(e == 46) != 0 {
		goto ee
	}
	b7 = eV
ef:
	zZ = m.G1
	if zZ == 0 {
		goto eg
	}
	ar = W
	aS = b7
	aT = U
	aY = di
f:
	z1 = m.G1
	if z1 != 0 {
		goto eh
	}
	oh = base.I64_extend_i32_u(ar)
ei:
	cZ = ar
	c0 = aS
	c1 = aT
	bk = oh
m:
	z2 = m.G1
	if z2 == 0 {
		goto ej
	}
	eX = cZ
	eY = c0
	eZ = c1
ek:
	z3 = m.G1
	if base.B2i32(z3 == 0)|base.B2i32(e == 47) != 0 {
		goto el
	}
em:
	z5 = m.G1
	if z5 == 0 {
		goto en
	}
	e0 = eX
	bg = eY
	F = eZ
	iU = bk
eo:
	z6 = m.G1
	if base.B2i32(z6 == 0)|base.B2i32(e == 48) != 0 {
		goto ep
	}
eq:
	z8 = m.G1
	if z8 == 0 {
		goto er
	}
	h9 = e0
	z = iU
	dj = q
es:
	z9 = m.G1
	if z9 == 0 {
		goto et
	}
	e1 = h9
	ib = bg
	dl = dj
eu:
	Ac = m.G1
	if base.B2i32(Ac == 0)|base.B2i32(e == 49) != 0 {
		goto ev
	}
	ig = ib
ew:
	AI = m.G1
	if AI == 0 {
		c2 = e1
		e4 = ig
		dm = dl
		goto G
	}
	ih = e1
	ii = ig
	fp = dl
ex:
	AJ = m.G1
	if base.B2i32(AJ == 0)|base.B2i32(e == 50) != 0 {
		goto ey
	}
	nj = ih
ez:
	im = ii
	iV = fp
	in = nj
H:
	Bf = m.G1
	if Bf != 0 {
		goto eA
	}
	nk = base.I32_wrap_i64(z)
eB:
	c2 = in
	e4 = nk
	dm = iV
G:
	Bg = m.G1
	if Bg == 0 {
		goto eC
	}
	c3 = e4
eD:
	Bh = m.G1
	if base.B2i32(Bh == 0)|base.B2i32(e == 51) != 0 {
		goto eE
	}
	e5 = c2
eF:
	Bk = m.G1
	if Bk == 0 {
		goto eG
	}
	nn = e5
eH:
	io = nn
	ip = c3
	iW = dm
eI:
	Bl = m.G1
	if Bl == 0 {
		goto eJ
	}
	iq = io
	ir = ip
	ah = iW
I:
	Bm = m.G1
	if Bm == 0 {
		goto eK
	}
	e6 = iq
	b8 = ir
eL:
	Bn = m.G1
	if base.B2i32(Bn == 0)|base.B2i32(e == 52) != 0 {
		goto eM
	}
	c4 = e6
eN:
	Bq = m.G1
	if Bq == 0 {
		goto eO
	}
	e7 = c4
	c5 = b8
eP:
	Bu = m.G1
	if base.B2i32(Bu == 0)|base.B2i32(e == 53) != 0 {
		goto eQ
	}
	c6 = e7
eR:
	Bx = m.G1
	if Bx == 0 {
		goto eS
	}
	c7 = d
	e8 = c6
	c8 = c5
eT:
	BD = m.G1
	if base.B2i32(BD == 0)|base.B2i32(e == 54) != 0 {
		goto eU
	}
	db = e8
eV:
	Ck = m.G1
	if Ck == 0 {
		goto eW
	}
eX:
	b9 = u
	ca = c7
	cb = db
	cc = c8
	cd = F
	ce = y
	cg = v
	ch = z
	ci = ah
i:
	Cl = m.G1
	if Cl == 0 {
		goto eY
	}
	nz = b9
	iC = ca
	iD = cb
	iE = cc
	iF = cd
	iG = ce
	iX = cg
	iY = ch
	iZ = ci
eZ:
	Cm = m.G1
	if Cm == 0 {
		goto e0
	}
	ff = nz
e1:
	Co = m.G1
	if base.B2i32(Co == 0)|base.B2i32(e == 55) != 0 {
		goto e2
	}
e3:
	Cq = m.G1
	if Cq == 0 {
		goto e4
	}
	nA = ff
	nB = iC
	nC = iD
	nD = iE
	nE = iF
	nF = iG
	os = iX
	ot = iY
	ou = iZ
e5:
	Cr = m.G1
	if Cr == 0 {
		goto e6
	}
	iH = nA
e7:
	Ct = m.G1
	if base.B2i32(Ct == 0)|base.B2i32(e == 56) != 0 {
		goto e8
	}
e9:
	Cv = m.G1
	if Cv == 0 {
		goto fa
	}
	m.StepsLeft = c
	return
al:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 52
	oz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(oz)))
	oA = *(*int32)(unsafe.Add(a, uint32(ai)))
	oB = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	CF = *(*int64)(unsafe.Add(a, uint32(ai)+20))
	oE = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	oF = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	CG = *(*int64)(unsafe.Add(a, uint32(ai)+36))
	CH = *(*int64)(unsafe.Add(a, uint32(ai)+44))
	oG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	s = oA
	x = oG
	i0 = oB
	i1 = oD
	i2 = oC
	cj = oE
	bH = oF
	D = CF
	E = CG
	q = CH
	goto am
a:
	Cw = m.G2
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	*(*int32)(unsafe.Add(a, uint32(Cx))) = l
	Cy = m.G2
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(Cy))) = CA + 4
	CB = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(CB)))
	*(*int32)(unsafe.Add(a, uint32(as))) = f
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(as)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(as)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(as)+36)) = o
	*(*int64)(unsafe.Add(a, uint32(as)+44)) = p
	CC = m.G2
	CD = m.G2
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	*(*int32)(unsafe.Add(a, uint32(CC))) = CE + 52
	m.StepsLeft = c
	return
an:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	e = oN
	goto ao
ap:
	oP = m.G0
	i3 = oP - 512
	m.G0 = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(x)))
	ab = i4
	dn = base.B2i32(i4&1 == 0)
	b = i3
	goto aq
ar:
	if dn == 0 {
		fL = dn
		fM = cj
		Y = bH
		dJ = ab>>1 - 1900
		goto D
	}
	do = base.B2i32(ab == 0)
	goto as
at:
	if do != 0 {
		bI = ab
		dq = do
		goto n
	}
	i5 = ab & 2
	if i5 != 0 {
		bI = ab
		dq = i5
		goto n
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	i7 = base.B2i32(i6&31 != 10)
	if i6&31 != 10 {
		bI = ab
		dq = i7
		goto n
	}
	dp = i7
	goto au
av:
	m.StepsLeft = c - 1
	oT = Fn3209(m, ab, 3801)
	a = m.M
	c = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		f = s
		g = x
		h = ab
		i = dp
		j = cj
		k = bH
		n = D
		o = E
		p = q
		l = 0
		goto a
	}
	fq = oT
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 3801
	dr = b + 304
	goto az
aA:
	fr = 1
	m.StepsLeft = c - 1
	oY = Fn8516(m, bI, 45, fr, dr)
	a = m.M
	c = m.StepsLeft
	oZ = m.G1
	if oZ == fr {
		f = s
		g = x
		h = bI
		i = dr
		j = cj
		k = bH
		n = D
		o = E
		p = q
		l = fr
		goto a
	}
	i9 = oY
	goto aB
aC:
	B = cj
	goto aD
aE:
	ft = 0
	o2 = m.G1
	if o2 == 2 {
		goto fb
	}
	ck = -2147483648
	ja = ft
	jb = ft
fc:
	pa = m.G1
	if pa == 2 {
		goto fd
	}
	jc = ft
fe:
	ph = m.G1
	if ph == 0 {
		goto ff
	}
	ds = ja
	dt = jb
fg:
	pj = m.G1
	je = 0
	if base.B2i32(pj == je)|base.B2i32(jc == je) != 0 {
		goto fh
	}
	bn = ds
fi:
	pm = m.G1
	if pm == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	px = m.G1
	if px == 1 {
		f = s
		g = x
		h = t
		i = fs
		j = B
		k = bH
		n = D
		o = E
		p = q
		l = 2
		goto a
	}
	aj = ji
	goto aF
fb:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 12
	o6 = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = *(*int32)(unsafe.Add(a, uint32(fu)))
	o8 = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	ck = o7
	ja = o8
	jb = o9
	goto fc
fk:
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = 0
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 4
	pt = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = ck
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = dt
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + 12
	ji = 0
	goto J
fd:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	jc = pg
	goto fe
ff:
	jd = ck >> 31
	pi = *(*int32)(unsafe.Add(a, _consts[17]))
	ds = pi
	dt = jd ^ ck - jd
	goto fg
fh:
	fv = 1
	m.StepsLeft = c - 1
	pk = Fn3147(m, ds, fv, fv)
	a = m.M
	c = m.StepsLeft
	pl = m.G1
	if pl == fv {
		goto fk
	}
	bn = pk
	goto fi
fj:
	fw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if fw&16384 != 0 {
		goto fl
	}
	pn = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = dt
	jg = fw
	jh = 1
fm:
	*(*int32)(unsafe.Add(a, uint32(bn+12))) = jh
	if ck < 0 {
		goto fn
	}
fo:
	ji = bn
	goto J
fl:
	jf = fw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(bn))) = jf
	jg = jf
	jh = dt
	goto fm
fn:
	*(*int32)(unsafe.Add(a, uint32(bn))) = jg & -8193
	goto fo
aG:
	cl = bH
	goto aH
aI:
	if cl != 0 {
		du = base.B2i32(t == 0)
		goto aJ
	}
	jj = base.B2i32(aj <= t)
	if aj <= t {
		fA = jj
		fB = cl
		goto aX
	}
	d = x
	bU = t
	bs = jj
	aE = B
	aF = cl
	bE = D
	r = E
	goto j
aK:
	if du != 0 {
		aZ = aj
		dw = du
		goto o
	}
	jk = t & 3
	if jk != 0 {
		aZ = aj
		dw = jk
		goto o
	}
	jl = *(*int32)(unsafe.Add(a, uint32(t)))
	jm = base.B2i32(jl&31 != 10)
	if jl&31 != 10 {
		aZ = aj
		dw = jm
		goto o
	}
	dv = jm
	goto aL
aM:
	m.StepsLeft = c - 1
	pC = Fn3198(m, t, aj)
	a = m.M
	c = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		f = s
		g = x
		h = t
		i = aj
		j = B
		k = dv
		n = D
		o = E
		p = q
		l = 3
		goto a
	}
	fy = pC
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aZ
	dx = b + 288
	goto aQ
aR:
	jn = 1
	m.StepsLeft = c - 1
	pH = Fn8516(m, t, 135, jn, dx)
	a = m.M
	c = m.StepsLeft
	pI = m.G1
	if pI == jn {
		f = s
		g = x
		h = t
		i = aZ
		j = B
		k = dx
		n = D
		o = E
		p = q
		l = 4
		goto a
	}
	dy = pH
	goto aS
aT:
	m.StepsLeft = c - 1
	pK = Fn3158(m, dy, t, aZ)
	a = m.M
	c = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		f = s
		g = x
		h = t
		i = aZ
		j = B
		k = dy
		n = D
		o = E
		p = q
		l = 5
		goto a
	}
	jo = pK
	goto aU
aV:
	jp = base.B2i32(dz < 0)
	if dz < 0 {
		d = x
		bU = t
		bs = jp
		aE = B
		aF = fz
		bE = D
		r = E
		goto j
	}
	jq = jp
	goto aW
aY:
	fC = 0
	pO = m.G1
	if pO == 2 {
		goto fp
	}
	cm = 2147483647
	jr = fC
	js = fC
fq:
	pW = m.G1
	if pW == 2 {
		goto fr
	}
	jt = fC
fs:
	p3 = m.G1
	if p3 == 0 {
		goto ft
	}
	dA = jr
	dB = js
fu:
	p5 = m.G1
	jv = 0
	if base.B2i32(p5 == jv)|base.B2i32(jt == jv) != 0 {
		goto fv
	}
	bo = dA
fw:
	p8 = m.G1
	if p8 == 0 {
		goto fx
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	qj = m.G1
	if qj == 1 {
		f = s
		g = x
		h = t
		i = fA
		j = B
		k = fB
		n = D
		o = E
		p = q
		l = 6
		goto a
	}
	L = jz
	goto aZ
fp:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 12
	pS = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(pS)))
	pT = *(*int32)(unsafe.Add(a, uint32(fD)))
	pU = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	cm = pT
	jr = pU
	js = pV
	goto fq
fy:
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = 0
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 4
	qf = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = cm
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(fG)+8)) = dB
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + 12
	jz = 0
	goto K
fr:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 4
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	jt = p2
	goto fs
ft:
	ju = cm >> 31
	p4 = *(*int32)(unsafe.Add(a, _consts[17]))
	dA = p4
	dB = ju ^ cm - ju
	goto fu
fv:
	fE = 1
	m.StepsLeft = c - 1
	p6 = Fn3147(m, dA, fE, fE)
	a = m.M
	c = m.StepsLeft
	p7 = m.G1
	if p7 == fE {
		goto fy
	}
	bo = p6
	goto fw
fx:
	fF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if fF&16384 != 0 {
		goto fz
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bo+16)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = dB
	jx = fF
	jy = 1
fA:
	*(*int32)(unsafe.Add(a, uint32(bo+12))) = jy
	if cm < 0 {
		goto fB
	}
fC:
	jz = bo
	goto K
fz:
	jw = fF&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(bo))) = jw
	jx = jw
	jy = dB
	goto fA
fB:
	*(*int32)(unsafe.Add(a, uint32(bo))) = jx & -8193
	goto fC
a0:
	cn = fB
	goto a1
a2:
	if cn != 0 {
		dC = base.B2i32(L == 0)
		goto a3
	}
	jA = base.B2i32(L < t)
	if L < t {
		d = x
		bU = t
		bs = jA
		aE = B
		aF = cn
		bE = D
		r = E
		goto j
	}
	jI = jA
	dI = cn
	goto bh
a4:
	if dC != 0 {
		a0 = L
		dE = dC
		goto p
	}
	jB = L & 3
	if jB != 0 {
		a0 = L
		dE = jB
		goto p
	}
	jC = *(*int32)(unsafe.Add(a, uint32(L)))
	jD = base.B2i32(jC&31 != 10)
	if jC&31 != 10 {
		a0 = L
		dE = jD
		goto p
	}
	dD = jD
	goto a5
a6:
	m.StepsLeft = c - 1
	qo = Fn3198(m, L, t)
	a = m.M
	c = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		f = s
		g = x
		h = t
		i = L
		j = B
		k = dD
		n = D
		o = E
		p = q
		l = 7
		goto a
	}
	fH = qo
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = t
	dF = b + 272
	goto ba
bb:
	jE = 1
	m.StepsLeft = c - 1
	qt = Fn8516(m, a0, 135, jE, dF)
	a = m.M
	c = m.StepsLeft
	qu = m.G1
	if qu == jE {
		f = s
		g = x
		h = t
		i = a0
		j = B
		k = dF
		n = D
		o = E
		p = q
		l = 8
		goto a
	}
	dG = qt
	goto bc
bd:
	m.StepsLeft = c - 1
	qw = Fn3158(m, dG, a0, t)
	a = m.M
	c = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		f = s
		g = x
		h = t
		i = a0
		j = B
		k = dG
		n = D
		o = E
		p = q
		l = 9
		goto a
	}
	jF = qw
	goto be
bf:
	jG = base.B2i32(dH < 0)
	if dH < 0 {
		d = x
		bU = t
		bs = jG
		aE = B
		aF = fI
		bE = D
		r = E
		goto j
	}
	jH = jG
	goto bg
bi:
	jJ = 0
	fJ = base.B2i32(B == jJ)
	if fJ == jJ {
		fL = fJ
		fM = B
		Y = dI
		dJ = t >> 1
		goto D
	}
	fK = fJ
	goto bj
bk:
	m.StepsLeft = c - 1
	qB = Fn5792(m, t)
	a = m.M
	c = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		f = s
		g = x
		h = t
		i = fK
		j = B
		k = dI
		n = D
		o = E
		p = q
		l = 10
		goto a
	}
	jK = qB
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dJ
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(x+20))))
	jM = 63
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = jL & jM
	dK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	jN = 31
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = int32(uint32(dK)>>13) & jN
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = int32(uint32(dK)>>18) & jN
	fN = int32(uint32(dK)>>23) & jM
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fN
	jO = 9
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = int32(uint32(dK)>>(uint(jO)%32))&15 - 1
	jP = 3
	jQ = int32(uint32(jL)>>(uint(jO)%32)) & jP
	if jQ == jP {
		goto fD
	}
	jR = jQ
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = jR
	fO = b + 488
	m.StepsLeft = c - 1
	jS = Fn8215(m, b+440, 0, fO)
	a = m.M
	c = m.StepsLeft
	if jS != 0 {
		d = x
		bU = jS
		bs = fO
		aE = fN
		aF = Y
		bE = D
		r = E
		goto j
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	nH = nG - -4611686018427387904
	co = base.B2i32(nH < 0)
	dL = fO
	Z = fN
	af = nG
	at = nH
	goto bn
fD:
	jR = -1
	goto fE
bo:
	nI = 1
	bM = co
	bN = dL
	bO = Z
	K = af<<(uint(nI)%64) | nI
	goto g
bp:
	jT = 0
	qG = m.G1
	if qG == 2 {
		goto fF
	}
	bD = af
	jU = jT
	nJ = 0
fG:
	qM = m.G1
	if qM == 2 {
		goto fH
	}
	jV = jT
fI:
	qT = m.G1
	if qT == 0 {
		goto fJ
	}
	dM = jU
	bi = nJ
fK:
	qV = m.G1
	jX = 0
	if base.B2i32(qV == jX)|base.B2i32(jV == jX) != 0 {
		goto fL
	}
	ax = dM
fM:
	qY = m.G1
	if qY == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ra = m.G1
	if ra == 1 {
		f = s
		g = x
		h = co
		i = dL
		j = Z
		k = Y
		n = af
		o = at
		p = q
		l = 11
		goto a
	}
	ac = fR
	goto bq
fF:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 20
	qK = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(qK)))
	CI = *(*int64)(unsafe.Add(a, uint32(fP)))
	CJ = *(*int64)(unsafe.Add(a, uint32(fP)+12))
	qL = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	bD = CI
	jU = qL
	nJ = CJ
	goto fG
fO:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = 0
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int64)(unsafe.Add(a, uint32(fQ))) = bD
	*(*int32)(unsafe.Add(a, uint32(fQ)+8)) = dM
	*(*int64)(unsafe.Add(a, uint32(fQ)+12)) = bi
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 20
	fR = 0
	goto r
fH:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 4
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	jV = qS
	goto fI
fJ:
	if !(uint64(bD+1073741824) <= 2147483647) {
		nK = bD >> 63
		qU = *(*int32)(unsafe.Add(a, _consts[17]))
		dM = qU
		bi = nK ^ bD - nK
		goto fK
	}
	jW = 1
	fR = base.I32_wrap_i64(bD)<<(uint(jW)%32) | jW
	goto r
fL:
	jY = 1
	m.StepsLeft = c - 1
	qW = Fn3147(m, dM, 2, jY)
	a = m.M
	c = m.StepsLeft
	qX = m.G1
	if qX == jY {
		goto fO
	}
	ax = qW
	goto fM
fN:
	jZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if jZ&16384 != 0 {
		goto fP
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	*(*int64)(unsafe.Add(a, uint32(qZ))) = bi
	if 4294967296 <= uint64(bi) {
		goto fQ
	}
	j2 = base.B2i32(base.I32_wrap_i64(bi) != 0)
fR:
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = j2
fS:
	if bD < 0 {
		goto fT
	}
fU:
	fR = ax
	goto r
fP:
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = bi
	if base.I32_wrap_i64(bi) != 0 {
		goto fV
	}
	j0 = 0
fW:
	if 4294967296 <= uint64(bi) {
		goto fX
	}
	j1 = j0
fY:
	*(*int32)(unsafe.Add(a, uint32(ax))) = jZ&-16744449 | j1
	goto fS
fV:
	j0 = 32768
	goto fW
fX:
	j1 = 65536
	goto fY
fQ:
	j2 = 2
	goto fR
fT:
	q0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = q0 & -8193
	goto fU
br:
	fS = dL
	goto bs
bt:
	if fS != 0 {
		H = ac
		goto s
	}
	if ac&3 != 0 {
		H = ac
		goto s
	}
	rd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if rd&31 != 15 {
		H = ac
		goto s
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	re = base.B2i32(j3 != 3)
	if j3 != 3 {
		ak = ac
		aA = re
		aB = Z
		aW = af
		goto c
	}
	rf = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	H = rf
s:
	j4 = 0
	j5 = base.B2i32(H&1 == j4)
	if j5 == j4 {
		goto fZ
	}
	rg = base.B2i32(H == 0)
	if H == 0 {
		ak = H
		aA = rg
		aB = Z
		aW = af
		goto c
	}
	j6 = H & 2
	if j6 != 0 {
		ak = H
		aA = j6
		aB = Z
		aW = af
		goto c
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(H)))
	j8 = base.B2i32(j7&31 != 10)
	if j7&31 != 10 {
		ak = H
		aA = j8
		aB = Z
		aW = af
		goto c
	}
	N = H
	fT = j8
	goto bu
fZ:
	bM = H
	bN = j5
	bO = Z
	K = base.I64_extend_i32_s(H)
	goto g
bv:
	fU = 0
	ri = m.G1
	if ri == 2 {
		goto f0
	}
	dN = N
	bJ = fU
	j9 = fU
f1:
	rq = m.G1
	if rq == 2 {
		goto f2
	}
	ka = fU
f3:
	rx = m.G1
	if rx == 0 {
		goto f4
	}
	bK = j9
f5:
	rz = m.G1
	kc = 0
	if base.B2i32(rz == kc)|base.B2i32(ka == kc) != 0 {
		goto f6
	}
	a1 = dN
f7:
	rC = m.G1
	if rC == 0 {
		goto f8
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	rQ = m.G1
	if rQ == 1 {
		f = s
		g = x
		h = N
		i = fT
		j = Z
		k = Y
		n = af
		o = at
		p = q
		l = 12
		goto a
	}
	dP = kj
	goto bw
f0:
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl - 12
	rm = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(rm)))
	rn = *(*int32)(unsafe.Add(a, uint32(fV)))
	ro = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	rp = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	dN = rn
	bJ = rp
	j9 = ro
	goto f1
f9:
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = 0
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 4
	rM = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = dN
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = bK
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 12
	kj = 0
	goto L
f2:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 4
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	ka = rw
	goto f3
f4:
	ry = m.G0
	kb = ry - 16
	m.G0 = kb
	bK = kb
	goto f5
f6:
	m.StepsLeft = c - 1
	rA = Fn5989(m, dN)
	a = m.M
	c = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		goto f9
	}
	a1 = rA
	goto f7
f8:
	if a1&1 != 0 {
		goto ga
	}
	ke = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ke&16384 == 0 {
		goto gb
	}
	fW = a1 + 12
	kf = int32(uint32(ke)>>15) & 511
gc:
	dO = fW
	fX = kf<<2 + fW
gd:
	cp = fX
	fY = dO - fX
ge:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cp) <= uint32(dO) {
		goto gf
	}
	kg = 4
	kh = cp - kg
	rF = *(*int32)(unsafe.Add(a, uint32(kh)))
	if rF == 0 {
		cp = kh
		fY = fY + kg
		goto ge
	}
gf:
	if cp == dO {
		goto gg
	}
	rG = *(*int32)(unsafe.Add(a, uint32(cp-4)))
	ki = base.I32_clz(rG)
	if bJ != 0 {
		goto gh
	}
gi:
	f0 = 0 - (fY + int32(uint32(ki)>>3))
M:
	m.G0 = bK + 16
	kj = f0
	goto L
ga:
	kd = a1 >> 31
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = a1>>1 ^ kd - kd
	dO = bK + 12
	fX = bK + 16
	goto gd
gb:
	rD = *(*int32)(unsafe.Add(a, uint32(a1+16)))
	rE = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	fW = rD
	kf = rE
	goto gc
gg:
	fZ = 0
	if bJ == fZ {
		f0 = fZ
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	f0 = fZ
	goto M
gh:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ki & 7
	goto gi
bx:
	rS = base.B2i32(8 < uint32(dP))
	if 8 < uint32(dP) {
		ak = N
		aA = rS
		aB = Z
		aW = af
		goto c
	}
	dQ = b + 400
	dc = 1
	goto by
bz:
	cq = 0
	rU = m.G1
	if rU == 2 {
		goto gj
	}
	cr = N
	f2 = dQ
	f3 = 1
	f4 = 8
	f5 = cq
	f6 = 64
	kk = cq
	f7 = cq
	f8 = cq
gk:
	r8 = m.G1
	if r8 == 2 {
		goto gl
	}
	f9 = cq
gm:
	sf = m.G1
	if sf == 0 {
		goto gn
	}
	a2 = kk
gp:
	sh = m.G1
	kl = 0
	if base.B2i32(sh == kl)|base.B2i32(f9 == kl) != 0 {
		goto gq
	}
	gb = cr
gr:
	sk = m.G1
	if sk == 0 {
		goto gs
	}
	dR = gb
	gi = f7
	gj = f8
gt:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(f9 == 1) != 0 {
		goto gu
	}
	kq = dR
gv:
	sq = m.G1
	if sq == 0 {
		goto gw
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sA = m.G1
	if sA == 1 {
		f = s
		g = x
		h = N
		i = dQ
		j = Z
		k = Y
		n = dc
		o = at
		p = q
		l = 13
		goto a
	}
	bL = kv
	goto bA
gj:
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX - 36
	rY = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(rY)))
	rZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	r0 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	r1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	r2 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	r3 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	r4 = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	r5 = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	r6 = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	r7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cr = rZ
	f2 = r7
	f3 = r0
	f4 = r1
	f5 = r2
	f6 = r3
	kk = r4
	f7 = r5
	f8 = r6
	goto gk
O:
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = ku
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 4
	sw = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(az))) = kr
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = f2
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = f6
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = ks
	*(*int32)(unsafe.Add(a, uint32(az)+32)) = kt
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 36
	kv = 0
	goto N
gl:
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb - 4
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	f9 = se
	goto gm
gn:
	sg = m.G0
	ga = sg - 16
	m.G0 = ga
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = cr
	a2 = ga
	goto gp
gq:
	m.StepsLeft = c - 1
	si = Fn5989(m, cr)
	a = m.M
	c = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		kr = cr
		ks = f7
		kt = f8
		ku = 0
		goto O
	}
	gb = si
	goto gr
gs:
	km = a2 + 12
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = km
	*(*int32)(unsafe.Add(a, uint32(km))) = gb
	kn = 1
	bp = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if bp&kn != 0 {
		goto gx
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if gd&8192 != 0 {
		goto gy
	}
	ge = -1
gz:
	if gd&16384 == 0 {
		goto gA
	}
	gf = int32(uint32(gd)>>15) & 511
	gg = ge
	gh = bp + 12
P:
	dR = gh
	gi = gf
	gj = gg
	goto gt
gx:
	ko = 1
	gc = bp >> 31
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bp>>(uint(ko)%32) ^ gc - gc
	gf = kn
	gg = gc | ko
	gh = a2 + 8
	goto P
gy:
	ge = 1
	goto gz
gA:
	sl = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	sm = *(*int32)(unsafe.Add(a, uint32(bp+16)))
	gf = sl
	gg = ge
	gh = sm
	goto P
gu:
	m.StepsLeft = c - 1
	so = Fn3167(m, gj, dR, gi, f2, f3, f4, f5, f6)
	a = m.M
	c = m.StepsLeft
	kp = 1
	sp = m.G1
	if sp == kp {
		kr = dR
		ks = gi
		kt = gj
		ku = kp
		goto O
	}
	kq = so
	goto gv
gw:
	m.G0 = a2 + 16
	kv = kq
	goto N
bB:
	bq = bL + 1
	switch bq {
	case 0:
		goto gB
	case 1:
		bM = N
		bN = bL
		bO = bq
		K = dc
		goto g
	default:
	}
	sC = base.B2i32(bL != 1)
	if bL != 1 {
		ak = N
		aA = sC
		aB = bq
		aW = dc
		goto c
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	kx = base.B2i32(4611686018427387903 < uint64(fh))
	if 4611686018427387903 < uint64(fh) {
		ak = N
		aA = kx
		aB = bq
		aW = fh
		goto c
	}
	nM = 1
	bM = N
	bN = kx
	bO = bq
	K = fh<<(uint(nM)%64) | nM
	goto g
gB:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	kw = base.B2i32(4611686018427387904 < uint64(fg))
	if 4611686018427387904 < uint64(fg) {
		ak = N
		aA = kw
		aB = bq
		aW = fg
		goto c
	}
	nL = 1
	bM = N
	bN = kw
	bO = bq
	K = nL - fg<<(uint(nL)%64)
	goto g
bC:
	nN = aW
	goto bD
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	nO = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nO
	dS = b + 368
	a3 = b + 264
	a4 = b + 256
	goto bF
bG:
	m.StepsLeft = c - 1
	Fn8102(m, dS, a3, a4)
	a = m.M
	c = m.StepsLeft
	sG = m.G1
	if sG == 1 {
		f = s
		g = x
		h = dS
		i = a3
		j = a4
		k = Y
		n = K
		o = at
		p = q
		l = 14
		goto a
	}
	goto bH
bI:
	ky = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ad = ky
	gk = base.B2i32(ky == 0)
	goto bJ
bK:
	if gk != 0 {
		a5 = ad
		goto t
	}
	if ad&3 != 0 {
		a5 = ad
		goto t
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if sJ&31 != 15 {
		a5 = ad
		goto t
	}
	sK = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	kz = base.B2i32(sK == 3)
	if kz == 0 {
		goto gC
	}
	sL = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	a5 = sL
t:
	kA = 0
	kB = base.B2i32(a5&1 == kA)
	if kB == kA {
		goto gD
	}
	O = a5
	dT = base.B2i32(a5 == 0)
	goto bL
gC:
	nP = base.I64_extend_i32_u(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nP
	bS = ad
	bT = kz
	a8 = a3
	cf = nP
	goto h
gD:
	nQ = base.I64_extend_i32_s(a5)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nQ
	bS = a5
	bT = kB
	a8 = a3
	cf = nQ
	goto h
bM:
	if dT != 0 {
		cv = dT
		dd = K
		goto k
	}
	kC = O & 2
	if kC != 0 {
		cv = kC
		dd = K
		goto k
	}
	kD = *(*int32)(unsafe.Add(a, uint32(O)))
	kE = base.B2i32(kD&31 != 10)
	if kD&31 != 10 {
		cv = kE
		dd = K
		goto k
	}
	gl = kE
	goto bN
bO:
	gm = 0
	sO = m.G1
	if sO == 2 {
		goto gE
	}
	dU = O
	bP = gm
	kF = gm
gF:
	sW = m.G1
	if sW == 2 {
		goto gG
	}
	kG = gm
gH:
	s3 = m.G1
	if s3 == 0 {
		goto gI
	}
	bQ = kF
gJ:
	s5 = m.G1
	kI = 0
	if base.B2i32(s5 == kI)|base.B2i32(kG == kI) != 0 {
		goto gK
	}
	a6 = dU
gL:
	s8 = m.G1
	if s8 == 0 {
		goto gM
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	tm = m.G1
	if tm == 1 {
		f = s
		g = O
		h = gl
		i = a3
		j = a4
		k = Y
		n = K
		o = at
		p = q
		l = 15
		goto a
	}
	dW = kP
	goto bP
gE:
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR - 12
	sS = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(sS)))
	sT = *(*int32)(unsafe.Add(a, uint32(gn)))
	sU = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	dU = sT
	bP = sV
	kF = sU
	goto gF
gN:
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(te))) = 0
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th + 4
	ti = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = dU
	*(*int32)(unsafe.Add(a, uint32(gu)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(gu)+8)) = bQ
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl + 12
	kP = 0
	goto Q
gG:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 4
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	kG = s2
	goto gH
gI:
	s4 = m.G0
	kH = s4 - 16
	m.G0 = kH
	bQ = kH
	goto gJ
gK:
	m.StepsLeft = c - 1
	s6 = Fn5989(m, dU)
	a = m.M
	c = m.StepsLeft
	s7 = m.G1
	if s7 == 1 {
		goto gN
	}
	a6 = s6
	goto gL
gM:
	if a6&1 != 0 {
		goto gO
	}
	kK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if kK&16384 == 0 {
		goto gP
	}
	gp = a6 + 12
	kL = int32(uint32(kK)>>15) & 511
gQ:
	dV = gp
	gq = kL<<2 + gp
gR:
	cs = gq
	gr = dV - gq
gS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cs) <= uint32(dV) {
		goto gT
	}
	kM = 4
	kN = cs - kM
	tb = *(*int32)(unsafe.Add(a, uint32(kN)))
	if tb == 0 {
		cs = kN
		gr = gr + kM
		goto gS
	}
gT:
	if cs == dV {
		goto gU
	}
	tc = *(*int32)(unsafe.Add(a, uint32(cs-4)))
	kO = base.I32_clz(tc)
	if bP != 0 {
		goto gV
	}
gW:
	gt = 0 - (gr + int32(uint32(kO)>>3))
R:
	m.G0 = bQ + 16
	kP = gt
	goto Q
gO:
	kJ = a6 >> 31
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = a6>>1 ^ kJ - kJ
	dV = bQ + 12
	gq = bQ + 16
	goto gR
gP:
	s9 = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	ta = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	gp = s9
	kL = ta
	goto gQ
gU:
	gs = 0
	if bP == gs {
		gt = gs
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	gt = gs
	goto R
gV:
	*(*int32)(unsafe.Add(a, uint32(bP))) = kO & 7
	goto gW
bQ:
	to = base.B2i32(8 < uint32(dW))
	if 8 < uint32(dW) {
		cv = to
		dd = K
		goto k
	}
	dX = b + 400
	fi = 1
	goto bR
bS:
	ct = 0
	tq = m.G1
	if tq == 2 {
		goto gX
	}
	cu = O
	gv = dX
	gw = 1
	gx = 8
	gy = ct
	gz = 64
	kQ = ct
	gA = ct
	gB = ct
gY:
	tE = m.G1
	if tE == 2 {
		goto gZ
	}
	gC = ct
g0:
	tL = m.G1
	if tL == 0 {
		goto g1
	}
	a7 = kQ
g2:
	tN = m.G1
	kR = 0
	if base.B2i32(tN == kR)|base.B2i32(gC == kR) != 0 {
		goto g3
	}
	gE = cu
g4:
	tQ = m.G1
	if tQ == 0 {
		goto g5
	}
	dY = gE
	gL = gA
	gM = gB
g6:
	tT = m.G1
	if base.B2i32(tT == 0)|base.B2i32(gC == 1) != 0 {
		goto g7
	}
	kW = dY
g8:
	tW = m.G1
	if tW == 0 {
		goto g9
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	t6 = m.G1
	if t6 == 1 {
		f = s
		g = O
		h = dX
		i = a3
		j = a4
		k = Y
		n = fi
		o = at
		p = q
		l = 16
		goto a
	}
	bR = k1
	goto bT
gX:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 36
	tu = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(aC)))
	tw = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	tx = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	ty = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	tz = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	tA = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	tB = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	tC = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	tD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cu = tv
	gv = tD
	gw = tw
	gx = tx
	gy = ty
	gz = tz
	kQ = tA
	gA = tB
	gB = tC
	goto gY
T:
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = k0
	tZ = m.G2
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = t1 + 4
	t2 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = kX
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = gy
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = gz
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = kY
	*(*int32)(unsafe.Add(a, uint32(aD)+32)) = kZ
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 36
	k1 = 0
	goto S
gZ:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 4
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	gC = tK
	goto g0
g1:
	tM = m.G0
	gD = tM - 16
	m.G0 = gD
	*(*int32)(unsafe.Add(a, uint32(gD)+12)) = cu
	a7 = gD
	goto g2
g3:
	m.StepsLeft = c - 1
	tO = Fn5989(m, cu)
	a = m.M
	c = m.StepsLeft
	tP = m.G1
	if tP == 1 {
		kX = cu
		kY = gA
		kZ = gB
		k0 = 0
		goto T
	}
	gE = tO
	goto g4
g5:
	kS = a7 + 12
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = kS
	*(*int32)(unsafe.Add(a, uint32(kS))) = gE
	kT = 1
	br = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if br&kT != 0 {
		goto ha
	}
	gG = *(*int32)(unsafe.Add(a, uint32(br)))
	if gG&8192 != 0 {
		goto hb
	}
	gH = -1
hc:
	if gG&16384 == 0 {
		goto hd
	}
	gI = int32(uint32(gG)>>15) & 511
	gJ = gH
	gK = br + 12
U:
	dY = gK
	gL = gI
	gM = gJ
	goto g6
ha:
	kU = 1
	gF = br >> 31
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = br>>(uint(kU)%32) ^ gF - gF
	gI = kT
	gJ = gF | kU
	gK = a7 + 8
	goto U
hb:
	gH = 1
	goto hc
hd:
	tR = *(*int32)(unsafe.Add(a, uint32(br+12)))
	tS = *(*int32)(unsafe.Add(a, uint32(br+16)))
	gI = tR
	gJ = gH
	gK = tS
	goto U
g7:
	m.StepsLeft = c - 1
	tU = Fn3167(m, gM, dY, gL, gv, gw, gx, gy, gz)
	a = m.M
	c = m.StepsLeft
	kV = 1
	tV = m.G1
	if tV == kV {
		kX = dY
		kY = gL
		kZ = gM
		k0 = kV
		goto T
	}
	kW = tU
	goto g8
g9:
	m.G0 = a7 + 16
	k1 = kW
	goto S
bU:
	dZ = bR + 1
	switch dZ {
	case 0:
		goto he
	case 1:
		k4 = bR
		iL = fi
		goto V
	default:
	}
	t8 = base.B2i32(bR != 1)
	if bR != 1 {
		gN = t8
		goto u
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	k3 = base.B2i32(4611686018427387903 < uint64(iK))
	if 4611686018427387903 < uint64(iK) {
		gN = k3
		goto u
	}
	nT = 1
	nU = iK<<(uint(nT)%64) | nT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nU
	bS = O
	bT = k3
	a8 = dZ
	cf = nU
	goto h
V:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iL
	bS = O
	bT = k4
	a8 = dZ
	cf = iL
	goto h
u:
	k4 = gN
	iL = base.I64_extend_i32_u(O)
	goto V
he:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	k2 = base.B2i32(4611686018427387904 < uint64(iJ))
	if 4611686018427387904 < uint64(iJ) {
		gN = k2
		goto u
	}
	nR = 1
	nS = nR - iJ<<(uint(nR)%64)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nS
	bS = O
	bT = k2
	a8 = dZ
	cf = nS
	goto h
bV:
	nV = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nV
	nW = nV
	goto bW
bX:
	CK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = CK
	nX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nX
	cw = b + 248
	cx = b + 240
	fj = nX
	goto bY
bZ:
	m.StepsLeft = c - 1
	Fn8103(m, s, cw, cx)
	a = m.M
	c = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		f = s
		g = cw
		h = cx
		i = a8
		j = a4
		k = Y
		n = fj
		o = at
		p = q
		l = 17
		goto a
	}
	goto b0
b1:
	d0 = bU
	goto b2
b3:
	m.StepsLeft = c - 1
	Fn8179(m, d0, d)
	a = m.M
	c = m.StepsLeft
	ug = m.G1
	if ug == 1 {
		f = s
		g = d
		h = d0
		i = bs
		j = aE
		k = aF
		n = bE
		o = r
		p = q
		l = 18
		goto a
	}
	goto b4
b5:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iM
	d1 = b + 232
	cy = b + 400
	w = iM
	goto b6
b7:
	m.StepsLeft = c - 1
	uj = Fn8211(m, d1, cy)
	a = m.M
	c = m.StepsLeft
	uk = m.G1
	if uk == 1 {
		f = s
		g = d
		h = d1
		i = cy
		j = aE
		k = aF
		n = w
		o = r
		p = q
		l = 19
		goto a
	}
	gO = uj
	goto b8
b9:
	d2 = gO
	goto ca
cb:
	if d2 != 0 {
		gS = d2
		gT = cy
		gU = aE
		gV = aF
		goto cy
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(d)))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	k7 = k6 & 1
	bt = k5
	C = k6
	bV = k7
	cz = base.B2i32(k5&k7 == 0)
	goto cc
cd:
	if cz != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = C
		cA = b + 224
		goto ce
	}
	if bt != C {
		P = bt
		aG = cz
		goto cj
	}
	A = s
	gW = bt
	gX = C
	gY = bV
	gZ = cz
	goto E
cf:
	k8 = 1
	m.StepsLeft = c - 1
	up = Fn8516(m, bt, 140, k8, cA)
	a = m.M
	c = m.StepsLeft
	uq = m.G1
	if uq == k8 {
		f = s
		g = d
		h = bt
		i = C
		j = bV
		k = cA
		n = w
		o = r
		p = q
		l = 20
		goto a
	}
	gP = up
	goto cg
ch:
	k9 = gP & -3
	if k9 != 0 {
		A = s
		gW = k9
		gX = C
		gY = bV
		gZ = cA
		goto E
	}
	us = *(*int32)(unsafe.Add(a, uint32(d)))
	la = us
	goto ci
ck:
	lb = 0
	gQ = base.B2i32(P&bV == lb)
	if gQ != lb {
		d3 = base.B2i32(P == 0)
		goto cl
	}
	lc = base.B2i32(P < C)
	if P < C {
		R = s
		aH = lc
		aI = C
		aJ = gQ
		J = aG
		au = w
		goto d
	}
	I = s
	an = lc
	ao = C
	ap = gQ
	G = aG
	ag = w
	goto b
cm:
	if d3 != 0 {
		a9 = P
		d5 = d3
		goto q
	}
	ld = P & 3
	if ld != 0 {
		a9 = P
		d5 = ld
		goto q
	}
	le = *(*int32)(unsafe.Add(a, uint32(P)))
	lf = base.B2i32(le&31 != 10)
	if le&31 != 10 {
		a9 = P
		d5 = lf
		goto q
	}
	d4 = lf
	goto cn
co:
	m.StepsLeft = c - 1
	uw = Fn3198(m, P, C)
	a = m.M
	c = m.StepsLeft
	ux = m.G1
	if ux == 1 {
		f = s
		g = d
		h = P
		i = C
		j = d4
		k = aG
		n = w
		o = r
		p = q
		l = 21
		goto a
	}
	gR = uw
	goto cp
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	d6 = b + 176
	goto cs
ct:
	lg = 1
	m.StepsLeft = c - 1
	uB = Fn8516(m, a9, 135, lg, d6)
	a = m.M
	c = m.StepsLeft
	uC = m.G1
	if uC == lg {
		f = s
		g = d
		h = a9
		i = C
		j = d6
		k = aG
		n = w
		o = r
		p = q
		l = 22
		goto a
	}
	d7 = uB
	goto cu
cv:
	m.StepsLeft = c - 1
	uE = Fn3158(m, d7, a9, C)
	a = m.M
	c = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		f = s
		g = d
		h = a9
		i = C
		j = d7
		k = aG
		n = w
		o = r
		p = q
		l = 23
		goto a
	}
	lh = uE
	goto cw
cx:
	li = base.B2i32(0 <= d9)
	if 0 <= d9 {
		I = s
		an = li
		ao = C
		ap = d8
		G = aG
		ag = w
		goto b
	}
	R = s
	aH = li
	aI = C
	aJ = d8
	J = aG
	au = w
	goto d
cz:
	uI = *(*int32)(unsafe.Add(a, _consts[48]))
	ea = uI
	goto cA
cB:
	m.StepsLeft = c - 1
	Fn3887(m, ea, 16823642, 0)
	a = m.M
	c = m.StepsLeft
	uK = m.G1
	if uK == 1 {
		f = ea
		g = d
		h = gS
		i = gT
		j = gU
		k = gV
		n = w
		o = r
		p = q
		l = 24
		goto a
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	eb = *(*int32)(unsafe.Add(a, uint32(d+16)))
	lj = 9
	lk = 15
	cB = int32(uint32(eb)>>(uint(lj)%32)) & lk
	al = *(*int32)(unsafe.Add(a, uint32(b)+416))
	cC = int32(uint32(al)>>(uint(lj)%32)) & lk
	if cB != cC {
		goto hf
	}
	lm = 13
	ln = 31
	cD = int32(uint32(eb)>>(uint(lm)%32)) & ln
	cE = int32(uint32(al)>>(uint(lm)%32)) & ln
	if cD != cE {
		goto hg
	}
	lp = 18
	lq = 31
	cF = int32(uint32(eb)>>(uint(lp)%32)) & lq
	am = int32(uint32(al)>>(uint(lp)%32)) & lq
	if cF != am {
		goto hh
	}
	ls = 23
	lt = 63
	g0 = int32(uint32(eb)>>(uint(ls)%32)) & lt
	cG = int32(uint32(al)>>(uint(ls)%32)) & lt
	g1 = base.B2i32(g0 == cG)
	if g1 == 0 {
		goto hi
	}
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(d+20))))
	lv = 63
	g2 = uN & lv
	uO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+420)))
	cH = uO & lv
	g3 = base.B2i32(g2 == cH)
	if g3 == 0 {
		goto hj
	}
	lx = d + 4
	uP = *(*int32)(unsafe.Add(a, uint32(lx)))
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	cI = lx
	ba = uQ
	ec = uP
	ae = am
	goto cF
hf:
	ll = base.B2i32(uint32(cB) < uint32(cC))
	if uint32(cB) < uint32(cC) {
		R = A
		aH = ll
		aI = al
		aJ = cB
		J = cC
		au = w
		goto d
	}
	I = A
	an = ll
	ao = al
	ap = cB
	G = cC
	ag = w
	goto b
hg:
	lo = base.B2i32(uint32(cD) < uint32(cE))
	if uint32(cD) < uint32(cE) {
		R = A
		aH = lo
		aI = al
		aJ = cD
		J = cE
		au = w
		goto d
	}
	I = A
	an = lo
	ao = al
	ap = cD
	G = cE
	ag = w
	goto b
hh:
	lr = base.B2i32(uint32(cF) < uint32(am))
	if uint32(cF) < uint32(am) {
		R = A
		aH = lr
		aI = al
		aJ = cF
		J = am
		au = w
		goto d
	}
	I = A
	an = lr
	ao = al
	ap = cF
	G = am
	ag = w
	goto b
hi:
	lu = base.B2i32(uint32(g0) < uint32(cG))
	if uint32(g0) < uint32(cG) {
		R = A
		aH = lu
		aI = cG
		aJ = g1
		J = am
		au = w
		goto d
	}
	I = A
	an = lu
	ao = cG
	ap = g1
	G = am
	ag = w
	goto b
hj:
	lw = base.B2i32(uint32(g2) < uint32(cH))
	if uint32(g2) < uint32(cH) {
		R = A
		aH = lw
		aI = cH
		aJ = g3
		J = am
		au = w
		goto d
	}
	I = A
	an = lw
	ao = cH
	ap = g3
	G = am
	ag = w
	goto b
cG:
	uS = m.G1
	if uS == 2 {
		goto hk
	}
	bW = ba
	ly = aw
	bX = ec
hl:
	u0 = m.G1
	if u0 == 2 {
		goto hm
	}
	lz = aw
hn:
	u7 = m.G1
	if u7 == 0 {
		goto ho
	}
	cJ = ly
	lB = aw
hp:
	u9 = m.G1
	if u9 == 0 {
		goto hq
	}
hr:
	va = m.G1
	lC = 0
	if base.B2i32(va == lC)|base.B2i32(lz == lC) != 0 {
		goto hs
	}
	lE = bX
ht:
	vd = m.G1
	if vd != 0 {
		goto hu
	}
	lF = base.B2i32(lE&-3 != 0)
hv:
	lG = lF
hw:
	ve = m.G1
	if ve == 0 {
		goto hx
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	vo = m.G1
	if vo == 1 {
		f = A
		g = d
		h = cI
		i = ba
		j = ec
		k = ae
		n = w
		o = r
		p = q
		l = 25
		goto a
	}
	bY = lH
	goto cH
hk:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 12
	uW = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(uW)))
	uX = *(*int32)(unsafe.Add(a, uint32(g4)))
	uY = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	uZ = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	bW = uY
	ly = uZ
	bX = uX
	goto hl
hy:
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = 0
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + 4
	vk = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = bX
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(g5)+8)) = cJ
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn + 12
	lH = 0
	goto W
hm:
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 - 4
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	lz = u6
	goto hn
ho:
	u8 = m.G0
	lA = u8 - 16
	m.G0 = lA
	cJ = lA
	lB = base.B2i32(bW&bX&1 == 0)
	goto hp
hq:
	if lB == 0 {
		lG = base.B2i32(bW == bX)
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bW
	goto hr
hs:
	lD = 1
	m.StepsLeft = c - 1
	vb = Fn8516(m, bX, 140, lD, cJ)
	a = m.M
	c = m.StepsLeft
	vc = m.G1
	if vc == lD {
		goto hy
	}
	lE = vb
	goto ht
hu:
	lF = bW
	goto hv
hx:
	m.G0 = cJ + 16
	lH = lG
	goto W
cI:
	if bY != 0 {
		lS = cI
		goto cN
	}
	vq = *(*int32)(unsafe.Add(a, uint32(cI)))
	ed = vq
	goto cJ
cK:
	g6 = 0
	vs = m.G1
	if vs == 2 {
		goto hz
	}
	Q = ed
	bb = ba
	lI = g6
	lJ = g6
hA:
	vB = m.G1
	if vB == 2 {
		goto hB
	}
	ef = g6
hC:
	vI = m.G1
	if vI == 0 {
		goto hD
	}
	g7 = lI
	cK = lJ
hE:
	vK = m.G1
	if vK == 0 {
		goto hF
	}
	eg = g7
hG:
	vL = m.G1
	if vL == 0 {
		goto hH
	}
	g8 = eg
hI:
	vM = m.G1
	lO = 0
	if base.B2i32(vM == lO)|base.B2i32(ef == lO) != 0 {
		goto hJ
	}
	g9 = Q
hK:
	vP = m.G1
	if vP == 0 {
		ei = g9 >> 1
		goto v
	}
	bu = g9
	cL = g8
w:
	vQ = m.G1
	if vQ == 0 {
		goto hL
	}
hM:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(ef == 1) != 0 {
		goto hN
	}
	eh = cL
hO:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(ef == 2) != 0 {
		goto hP
	}
	lP = eh
hQ:
	ei = lP
v:
	vX = m.G1
	if vX == 0 {
		goto hR
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	v7 = m.G1
	if v7 == 1 {
		f = A
		g = d
		h = ed
		i = ba
		j = bY
		k = ae
		n = w
		o = r
		p = q
		l = 26
		goto a
	}
	ek = lQ
	goto cL
hz:
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv - 16
	vw = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(vw)))
	vx = *(*int32)(unsafe.Add(a, uint32(ee)))
	vy = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	vz = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	vA = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	Q = vx
	bb = vA
	lI = vy
	lJ = vz
	goto hA
x:
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = hd
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 + 4
	v3 = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = hb
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = hc
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = cK
	v4 = m.G2
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = v6 + 16
	lQ = 0
	goto X
hB:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 4
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	ef = vH
	goto hC
hD:
	vJ = m.G0
	lK = vJ - 16
	m.G0 = lK
	g7 = base.B2i32(Q&bb&1 == 0)
	cK = lK
	goto hE
hF:
	if g7 != 0 {
		eg = base.B2i32(Q == 0)
		goto hG
	}
	if Q < bb {
		ei = -1
		goto v
	}
	ei = base.B2i32(bb < Q)
	goto v
hH:
	if eg != 0 {
		bu = Q
		cL = eg
		goto w
	}
	lL = Q & 3
	if lL != 0 {
		bu = Q
		cL = lL
		goto w
	}
	lM = *(*int32)(unsafe.Add(a, uint32(Q)))
	lN = base.B2i32(lM&31 != 10)
	if lM&31 != 10 {
		bu = Q
		cL = lN
		goto w
	}
	g8 = lN
	goto hI
hJ:
	m.StepsLeft = c - 1
	vN = Fn3198(m, Q, bb)
	a = m.M
	c = m.StepsLeft
	vO = m.G1
	if vO == 1 {
		hb = Q
		hc = g8
		hd = 0
		goto x
	}
	g9 = vN
	goto hK
hL:
	*(*int32)(unsafe.Add(a, uint32(cK))) = bb
	goto hM
hN:
	ha = 1
	m.StepsLeft = c - 1
	vS = Fn8516(m, bu, 135, ha, cK)
	a = m.M
	c = m.StepsLeft
	vT = m.G1
	if vT == ha {
		hb = bu
		hc = cL
		hd = ha
		goto x
	}
	eh = vS
	goto hO
hP:
	m.StepsLeft = c - 1
	vV = Fn3158(m, eh, bu, bb)
	a = m.M
	c = m.StepsLeft
	vW = m.G1
	if vW == 1 {
		hb = bu
		hc = eh
		hd = 2
		goto x
	}
	lP = vV
	goto hQ
hR:
	m.G0 = cK + 16
	lQ = ei
	goto X
cM:
	lR = base.B2i32(ek < 0)
	if ek < 0 {
		R = A
		aH = lR
		aI = ba
		aJ = bY
		J = ae
		au = w
		goto d
	}
	I = A
	an = lR
	ao = ba
	ap = bY
	G = ae
	ag = w
	goto b
cO:
	nY = 86401
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nY
	nZ = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nY
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nZ
	el = b + 352
	em = b + 216
	en = b + 208
	goto cP
cQ:
	m.StepsLeft = c - 1
	Fn8102(m, el, em, en)
	a = m.M
	c = m.StepsLeft
	wb = m.G1
	if wb == 1 {
		f = A
		g = d
		h = el
		i = em
		j = en
		k = ae
		n = w
		o = r
		p = q
		l = 27
		goto a
	}
	goto cR
cS:
	CL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = CL
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n0
	eo = b + 376
	ep = b + 200
	bv = b + 192
	iN = n0
	goto cT
cU:
	m.StepsLeft = c - 1
	Fn8125(m, eo, ep, bv)
	a = m.M
	c = m.StepsLeft
	we = m.G1
	if we == 1 {
		f = A
		g = d
		h = eo
		i = ep
		j = bv
		k = ae
		n = iN
		o = r
		p = q
		l = 28
		goto a
	}
	goto cV
cW:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iO
	eq = b + 184
	bZ = b + 400
	de = iO
	goto cX
cY:
	m.StepsLeft = c - 1
	wh = Fn8211(m, eq, bZ)
	a = m.M
	c = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		f = A
		g = d
		h = eq
		i = bZ
		j = bv
		k = ae
		n = de
		o = r
		p = q
		l = 29
		goto a
	}
	cM = wh
	goto cZ
c0:
	if cM != 0 {
		I = A
		an = cM
		ao = bZ
		ap = bv
		G = ae
		ag = de
		goto b
	}
	wk = *(*int32)(unsafe.Add(a, _consts[48]))
	er = wk
	goto c1
c2:
	m.StepsLeft = c - 1
	Fn3887(m, er, 16823642, 0)
	a = m.M
	c = m.StepsLeft
	wm = m.G1
	if wm == 1 {
		f = er
		g = d
		h = cM
		i = bZ
		j = bv
		k = ae
		n = de
		o = r
		p = q
		l = 30
		goto a
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	n1 = 172801
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n1
	n2 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n2
	es = b + 336
	et = b + 128
	eu = b + 120
	goto c6
c7:
	m.StepsLeft = c - 1
	Fn8102(m, es, et, eu)
	a = m.M
	c = m.StepsLeft
	wq = m.G1
	if wq == 1 {
		f = I
		g = d
		h = es
		i = et
		j = eu
		k = G
		n = ag
		o = r
		p = q
		l = 31
		goto a
	}
	goto c8
c9:
	CM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = CM
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n3
	ev = b + 424
	ew = b + 112
	bw = b + 104
	iP = n3
	goto da
db:
	m.StepsLeft = c - 1
	Fn8103(m, ev, ew, bw)
	a = m.M
	c = m.StepsLeft
	wt = m.G1
	if wt == 1 {
		f = I
		g = d
		h = ev
		i = ew
		j = bw
		k = G
		n = iP
		o = r
		p = q
		l = 32
		goto a
	}
	goto dc
dd:
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n4
	ex = b + 96
	b0 = b + 376
	df = n4
	goto de
df:
	m.StepsLeft = c - 1
	ww = Fn8211(m, ex, b0)
	a = m.M
	c = m.StepsLeft
	wx = m.G1
	if wx == 1 {
		f = I
		g = d
		h = ex
		i = b0
		j = bw
		k = G
		n = df
		o = r
		p = q
		l = 33
		goto a
	}
	cN = ww
	goto dg
dh:
	if cN != 0 {
		u = I
		he = cN
		eG = b0
		aa = bw
		y = G
		av = df
		goto F
	}
	wz = *(*int32)(unsafe.Add(a, _consts[48]))
	ey = wz
	goto di
dj:
	m.StepsLeft = c - 1
	Fn3887(m, ey, 16823642, 0)
	a = m.M
	c = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		f = ey
		g = d
		h = cN
		i = b0
		j = bw
		k = G
		n = df
		o = r
		p = q
		l = 34
		goto a
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	CN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = CO
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n5
	n6 = 172801
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n6
	n7 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n7
	ez = b + 344
	eA = b + 168
	eB = b + 160
	iQ = n5
	goto dn
do:
	m.StepsLeft = c - 1
	Fn8102(m, ez, eA, eB)
	a = m.M
	c = m.StepsLeft
	wF = m.G1
	if wF == 1 {
		f = R
		g = d
		h = ez
		i = eA
		j = eB
		k = J
		n = iQ
		o = r
		p = q
		l = 35
		goto a
	}
	goto dp
dq:
	CP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = CP
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n8
	eC = b + 504
	eD = b + 152
	bx = b + 144
	iR = n8
	goto dr
ds:
	m.StepsLeft = c - 1
	Fn8125(m, eC, eD, bx)
	a = m.M
	c = m.StepsLeft
	wI = m.G1
	if wI == 1 {
		f = R
		g = d
		h = eC
		i = eD
		j = bx
		k = J
		n = iR
		o = r
		p = q
		l = 36
		goto a
	}
	goto dt
du:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iS
	eE = b + 136
	b1 = b + 400
	dg = iS
	goto dv
dw:
	m.StepsLeft = c - 1
	wL = Fn8211(m, eE, b1)
	a = m.M
	c = m.StepsLeft
	wM = m.G1
	if wM == 1 {
		f = R
		g = d
		h = eE
		i = b1
		j = bx
		k = J
		n = dg
		o = r
		p = q
		l = 37
		goto a
	}
	cO = wL
	goto dx
dy:
	if cO != 0 {
		u = R
		he = cO
		eG = b1
		aa = bx
		y = J
		av = dg
		goto F
	}
	wO = *(*int32)(unsafe.Add(a, _consts[48]))
	eF = wO
	goto dz
dA:
	m.StepsLeft = c - 1
	Fn3887(m, eF, 16823642, 0)
	a = m.M
	c = m.StepsLeft
	wQ = m.G1
	if wQ == 1 {
		f = eF
		g = d
		h = cO
		i = b1
		j = bx
		k = J
		n = dg
		o = r
		p = q
		l = 38
		goto a
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	eH = he
	goto dE
dF:
	m.StepsLeft = c - 1
	wU = Fn8219(m, d, eH)
	a = m.M
	c = m.StepsLeft
	wV = m.G1
	if wV == 1 {
		f = u
		g = d
		h = eH
		i = eG
		j = aa
		k = y
		n = av
		o = r
		p = q
		l = 39
		goto a
	}
	aK = wU
	goto dG
dH:
	hf = eG
	goto dI
dJ:
	if hf != 0 {
		S = aK
		goto Y
	}
	wY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if wY&31 != 15 {
		S = aK
		goto Y
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aK+16)))
	wZ = base.B2i32(lT != 3)
	if lT != 3 {
		aq = aK
		aN = wZ
		aO = aa
		aX = av
		goto e
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	S = w0
Y:
	lU = 0
	lV = base.B2i32(S&1 == lU)
	if lV == lU {
		goto hS
	}
	w1 = base.B2i32(S == 0)
	if S == 0 {
		aq = S
		aN = w1
		aO = aa
		aX = av
		goto e
	}
	lW = S & 2
	if lW != 0 {
		aq = S
		aN = lW
		aO = aa
		aX = av
		goto e
	}
	lX = *(*int32)(unsafe.Add(a, uint32(S)))
	lY = base.B2i32(lX&31 != 10)
	if lX&31 != 10 {
		aq = S
		aN = lY
		aO = aa
		aX = av
		goto e
	}
	T = S
	hg = lY
	goto dK
hS:
	cS = S
	cT = lV
	cU = aa
	bj = base.I64_extend_i32_s(S)
	goto l
dL:
	hh = 0
	w3 = m.G1
	if w3 == 2 {
		goto hT
	}
	eI = T
	b2 = hh
	lZ = hh
hU:
	xb = m.G1
	if xb == 2 {
		goto hV
	}
	l2 = hh
hW:
	xi = m.G1
	if xi == 0 {
		goto hX
	}
	b3 = lZ
hY:
	xk = m.G1
	l4 = 0
	if base.B2i32(xk == l4)|base.B2i32(l2 == l4) != 0 {
		goto hZ
	}
	bc = eI
h0:
	xn = m.G1
	if xn == 0 {
		goto h1
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	xB = m.G1
	if xB == 1 {
		f = u
		g = d
		h = T
		i = hg
		j = aa
		k = y
		n = av
		o = r
		p = q
		l = 40
		goto a
	}
	eK = mb
	goto dM
hT:
	w4 = m.G2
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = w6 - 12
	w7 = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(w7)))
	w8 = *(*int32)(unsafe.Add(a, uint32(hi)))
	w9 = *(*int32)(unsafe.Add(a, uint32(hi)+8))
	xa = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	eI = w8
	b2 = xa
	lZ = w9
	goto hU
h2:
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = 0
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw + 4
	xx = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = eI
	*(*int32)(unsafe.Add(a, uint32(ho)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ho)+8)) = b3
	xy = m.G2
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = xA + 12
	mb = 0
	goto Z
hV:
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe - 4
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	l2 = xh
	goto hW
hX:
	xj = m.G0
	l3 = xj - 16
	m.G0 = l3
	b3 = l3
	goto hY
hZ:
	m.StepsLeft = c - 1
	xl = Fn5989(m, eI)
	a = m.M
	c = m.StepsLeft
	xm = m.G1
	if xm == 1 {
		goto h2
	}
	bc = xl
	goto h0
h1:
	if bc&1 != 0 {
		goto h3
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if l6&16384 == 0 {
		goto h4
	}
	hj = bc + 12
	l7 = int32(uint32(l6)>>15) & 511
h5:
	eJ = hj
	hk = l7<<2 + hj
h6:
	cP = hk
	hl = eJ - hk
h7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cP) <= uint32(eJ) {
		goto h8
	}
	l8 = 4
	l9 = cP - l8
	xq = *(*int32)(unsafe.Add(a, uint32(l9)))
	if xq == 0 {
		cP = l9
		hl = hl + l8
		goto h7
	}
h8:
	if cP == eJ {
		goto h9
	}
	xr = *(*int32)(unsafe.Add(a, uint32(cP-4)))
	ma = base.I32_clz(xr)
	if b2 != 0 {
		goto ia
	}
ib:
	hn = 0 - (hl + int32(uint32(ma)>>3))
aa:
	m.G0 = b3 + 16
	mb = hn
	goto Z
h3:
	l5 = bc >> 31
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = bc>>1 ^ l5 - l5
	eJ = b3 + 12
	hk = b3 + 16
	goto h6
h4:
	xo = *(*int32)(unsafe.Add(a, uint32(bc+16)))
	xp = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	hj = xo
	l7 = xp
	goto h5
h9:
	hm = 0
	if b2 == hm {
		hn = hm
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	hn = hm
	goto aa
ia:
	*(*int32)(unsafe.Add(a, uint32(b2))) = ma & 7
	goto ib
dN:
	xD = base.B2i32(8 < uint32(eK))
	if 8 < uint32(eK) {
		aq = T
		aN = xD
		aO = aa
		aX = av
		goto e
	}
	eL = b + 504
	dh = 1
	goto dO
dP:
	cQ = 0
	xF = m.G1
	if xF == 2 {
		goto ic
	}
	cR = T
	hp = eL
	hq = 1
	hr = 8
	hs = cQ
	ht = 64
	mc = cQ
	hu = cQ
	hv = cQ
id:
	xT = m.G1
	if xT == 2 {
		goto ie
	}
	hw = cQ
ig:
	x0 = m.G1
	if x0 == 0 {
		goto ih
	}
	bd = mc
ii:
	x2 = m.G1
	md = 0
	if base.B2i32(x2 == md)|base.B2i32(hw == md) != 0 {
		goto ij
	}
	hy = cR
ik:
	x5 = m.G1
	if x5 == 0 {
		goto il
	}
	eM = hy
	hF = hu
	hG = hv
im:
	x8 = m.G1
	if base.B2i32(x8 == 0)|base.B2i32(hw == 1) != 0 {
		goto in
	}
	mi = eM
io:
	yb = m.G1
	if yb == 0 {
		goto ip
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	yl = m.G1
	if yl == 1 {
		f = u
		g = d
		h = T
		i = eL
		j = aa
		k = y
		n = dh
		o = r
		p = q
		l = 41
		goto a
	}
	b4 = mn
	goto dQ
ic:
	xG = m.G2
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xI - 36
	xJ = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(xJ)))
	xK = *(*int32)(unsafe.Add(a, uint32(aL)))
	xL = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	xM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	xN = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	xO = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	xP = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	xQ = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	xR = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	xS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cR = xK
	hp = xS
	hq = xL
	hr = xM
	hs = xN
	ht = xO
	mc = xP
	hu = xQ
	hv = xR
	goto id
ac:
	yc = m.G2
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	*(*int32)(unsafe.Add(a, uint32(yd))) = mm
	ye = m.G2
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(ye))) = yg + 4
	yh = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(yh)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = mj
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = hp
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = hq
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = hr
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = hs
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = ht
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = bd
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = mk
	*(*int32)(unsafe.Add(a, uint32(aM)+32)) = ml
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk + 36
	mn = 0
	goto ab
ie:
	xU = m.G2
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = xW - 4
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	hw = xZ
	goto ig
ih:
	x1 = m.G0
	hx = x1 - 16
	m.G0 = hx
	*(*int32)(unsafe.Add(a, uint32(hx)+12)) = cR
	bd = hx
	goto ii
ij:
	m.StepsLeft = c - 1
	x3 = Fn5989(m, cR)
	a = m.M
	c = m.StepsLeft
	x4 = m.G1
	if x4 == 1 {
		mj = cR
		mk = hu
		ml = hv
		mm = 0
		goto ac
	}
	hy = x3
	goto ik
il:
	me = bd + 12
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = me
	*(*int32)(unsafe.Add(a, uint32(me))) = hy
	mf = 1
	by = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if by&mf != 0 {
		goto iq
	}
	hA = *(*int32)(unsafe.Add(a, uint32(by)))
	if hA&8192 != 0 {
		goto ir
	}
	hB = -1
is:
	if hA&16384 == 0 {
		goto it
	}
	hC = int32(uint32(hA)>>15) & 511
	hD = hB
	hE = by + 12
ad:
	eM = hE
	hF = hC
	hG = hD
	goto im
iq:
	mg = 1
	hz = by >> 31
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = by>>(uint(mg)%32) ^ hz - hz
	hC = mf
	hD = hz | mg
	hE = bd + 8
	goto ad
ir:
	hB = 1
	goto is
it:
	x6 = *(*int32)(unsafe.Add(a, uint32(by+12)))
	x7 = *(*int32)(unsafe.Add(a, uint32(by+16)))
	hC = x6
	hD = hB
	hE = x7
	goto ad
in:
	m.StepsLeft = c - 1
	x9 = Fn3167(m, hG, eM, hF, hp, hq, hr, hs, ht)
	a = m.M
	c = m.StepsLeft
	mh = 1
	ya = m.G1
	if ya == mh {
		mj = eM
		mk = hF
		ml = hG
		mm = mh
		goto ac
	}
	mi = x9
	goto io
ip:
	m.G0 = bd + 16
	mn = mi
	goto ab
dR:
	bz = b4 + 1
	switch bz {
	case 0:
		goto iu
	case 1:
		cS = T
		cT = b4
		cU = bz
		bj = dh
		goto l
	default:
	}
	yn = base.B2i32(b4 != 1)
	if b4 != 1 {
		aq = T
		aN = yn
		aO = bz
		aX = dh
		goto e
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	mp = base.B2i32(4611686018427387903 < uint64(fl))
	if 4611686018427387903 < uint64(fl) {
		aq = T
		aN = mp
		aO = bz
		aX = fl
		goto e
	}
	oa = 1
	cS = T
	cT = mp
	cU = bz
	bj = fl<<(uint(oa)%64) | oa
	goto l
iu:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+504))
	mo = base.B2i32(4611686018427387904 < uint64(fk))
	if 4611686018427387904 < uint64(fk) {
		aq = T
		aN = mo
		aO = bz
		aX = fk
		goto e
	}
	n9 = 1
	cS = T
	cT = mo
	cU = bz
	bj = n9 - fk<<(uint(n9)%64)
	goto l
dS:
	ob = aX
	goto dT
dU:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	oc = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = oc
	eN = b + 328
	eO = b + 88
	eP = b + 80
	goto dV
dW:
	m.StepsLeft = c - 1
	Fn8102(m, eN, eO, eP)
	a = m.M
	c = m.StepsLeft
	yr = m.G1
	if yr == 1 {
		f = u
		g = d
		h = eN
		i = eO
		j = eP
		k = y
		n = bj
		o = r
		p = q
		l = 42
		goto a
	}
	goto dX
dY:
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = CQ
	od = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = od
	eQ = b + 504
	cV = b + 72
	U = b - -64
	iT = od
	goto dZ
d0:
	m.StepsLeft = c - 1
	Fn8103(m, eQ, cV, U)
	a = m.M
	c = m.StepsLeft
	yu = m.G1
	if yu == 1 {
		f = u
		g = d
		h = eQ
		i = cV
		j = U
		k = y
		n = iT
		o = r
		p = q
		l = 43
		goto a
	}
	goto d1
d2:
	oe = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = oe
	eR = b + 376
	v = oe
	goto d3
d4:
	m.StepsLeft = c - 1
	yx = Fn8219(m, d, eR)
	a = m.M
	c = m.StepsLeft
	yy = m.G1
	if yy == 1 {
		f = u
		g = d
		h = eR
		i = cV
		j = U
		k = y
		n = v
		o = r
		p = q
		l = 44
		goto a
	}
	aP = yx
	goto d5
d6:
	hH = cV
	goto d7
d8:
	if hH != 0 {
		V = aP
		goto ae
	}
	yB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if yB&31 != 15 {
		V = aP
		goto ae
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	yC = base.B2i32(mq != 3)
	if mq != 3 {
		ar = aP
		aS = yC
		aT = U
		aY = r
		goto f
	}
	yD = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	V = yD
ae:
	mr = 0
	ms = base.B2i32(V&1 == mr)
	if ms == mr {
		goto iv
	}
	yE = base.B2i32(V == 0)
	if V == 0 {
		ar = V
		aS = yE
		aT = U
		aY = r
		goto f
	}
	mt = V & 2
	if mt != 0 {
		ar = V
		aS = mt
		aT = U
		aY = r
		goto f
	}
	mu = *(*int32)(unsafe.Add(a, uint32(V)))
	mv = base.B2i32(mu&31 != 10)
	if mu&31 != 10 {
		ar = V
		aS = mv
		aT = U
		aY = r
		goto f
	}
	W = V
	hI = mv
	goto d9
iv:
	cZ = V
	c0 = ms
	c1 = U
	bk = base.I64_extend_i32_s(V)
	goto m
ea:
	hJ = 0
	yG = m.G1
	if yG == 2 {
		goto iw
	}
	eS = W
	b5 = hJ
	mw = hJ
ix:
	yO = m.G1
	if yO == 2 {
		goto iy
	}
	mx = hJ
iz:
	yV = m.G1
	if yV == 0 {
		goto iA
	}
	b6 = mw
iB:
	yX = m.G1
	mz = 0
	if base.B2i32(yX == mz)|base.B2i32(mx == mz) != 0 {
		goto iC
	}
	be = eS
iD:
	y0 = m.G1
	if y0 == 0 {
		goto iE
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ze = m.G1
	if ze == 1 {
		f = u
		g = d
		h = W
		i = hI
		j = U
		k = y
		n = v
		o = r
		p = q
		l = 45
		goto a
	}
	eU = mG
	goto eb
iw:
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ - 12
	yK = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(yK)))
	yL = *(*int32)(unsafe.Add(a, uint32(hK)))
	yM = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	yN = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	eS = yL
	b5 = yN
	mw = yM
	goto ix
iF:
	y5 = m.G2
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = 0
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 + 4
	za = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = eS
	*(*int32)(unsafe.Add(a, uint32(hQ)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(hQ)+8)) = b6
	zb = m.G2
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = zd + 12
	mG = 0
	goto af
iy:
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR - 4
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	mx = yU
	goto iz
iA:
	yW = m.G0
	my = yW - 16
	m.G0 = my
	b6 = my
	goto iB
iC:
	m.StepsLeft = c - 1
	yY = Fn5989(m, eS)
	a = m.M
	c = m.StepsLeft
	yZ = m.G1
	if yZ == 1 {
		goto iF
	}
	be = yY
	goto iD
iE:
	if be&1 != 0 {
		goto iG
	}
	mB = *(*int32)(unsafe.Add(a, uint32(be)))
	if mB&16384 == 0 {
		goto iH
	}
	hL = be + 12
	mC = int32(uint32(mB)>>15) & 511
iI:
	eT = hL
	hM = mC<<2 + hL
iJ:
	cW = hM
	hN = eT - hM
iK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cW) <= uint32(eT) {
		goto iL
	}
	mD = 4
	mE = cW - mD
	y3 = *(*int32)(unsafe.Add(a, uint32(mE)))
	if y3 == 0 {
		cW = mE
		hN = hN + mD
		goto iK
	}
iL:
	if cW == eT {
		goto iM
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(cW-4)))
	mF = base.I32_clz(y4)
	if b5 != 0 {
		goto iN
	}
iO:
	hP = 0 - (hN + int32(uint32(mF)>>3))
ag:
	m.G0 = b6 + 16
	mG = hP
	goto af
iG:
	mA = be >> 31
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = be>>1 ^ mA - mA
	eT = b6 + 12
	hM = b6 + 16
	goto iJ
iH:
	y1 = *(*int32)(unsafe.Add(a, uint32(be+16)))
	y2 = *(*int32)(unsafe.Add(a, uint32(be+12)))
	hL = y1
	mC = y2
	goto iI
iM:
	hO = 0
	if b5 == hO {
		hP = hO
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	hP = hO
	goto ag
iN:
	*(*int32)(unsafe.Add(a, uint32(b5))) = mF & 7
	goto iO
ec:
	zg = base.B2i32(8 < uint32(eU))
	if 8 < uint32(eU) {
		ar = W
		aS = zg
		aT = U
		aY = r
		goto f
	}
	eV = b + 504
	di = 1
	goto ed
ee:
	cX = 0
	zi = m.G1
	if zi == 2 {
		goto iP
	}
	cY = W
	hR = eV
	hS = 1
	hT = 8
	hU = cX
	hV = 64
	mH = cX
	hW = cX
	hX = cX
iQ:
	zw = m.G1
	if zw == 2 {
		goto iR
	}
	hY = cX
iS:
	zD = m.G1
	if zD == 0 {
		goto iT
	}
	bf = mH
iU:
	zF = m.G1
	mI = 0
	if base.B2i32(zF == mI)|base.B2i32(hY == mI) != 0 {
		goto iV
	}
	h0 = cY
iW:
	zI = m.G1
	if zI == 0 {
		goto iX
	}
	eW = h0
	h7 = hW
	h8 = hX
iY:
	zL = m.G1
	if base.B2i32(zL == 0)|base.B2i32(hY == 1) != 0 {
		goto iZ
	}
	mN = eW
i0:
	zO = m.G1
	if zO == 0 {
		goto i1
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	zY = m.G1
	if zY == 1 {
		f = u
		g = d
		h = W
		i = eV
		j = U
		k = y
		n = v
		o = di
		p = q
		l = 46
		goto a
	}
	b7 = mS
	goto ef
iP:
	zj = m.G2
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = zl - 36
	zm = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(zm)))
	zn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	zo = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	zp = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	zq = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	zr = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	zs = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	zt = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	zu = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	zv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cY = zn
	hR = zv
	hS = zo
	hT = zp
	hU = zq
	hV = zr
	mH = zs
	hW = zt
	hX = zu
	goto iQ
ai:
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = mR
	zR = m.G2
	zS = m.G2
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	*(*int32)(unsafe.Add(a, uint32(zR))) = zT + 4
	zU = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(zU)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = mO
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = hR
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = hS
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = hT
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = hU
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = hV
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(aR)+28)) = mP
	*(*int32)(unsafe.Add(a, uint32(aR)+32)) = mQ
	zV = m.G2
	zW = m.G2
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	*(*int32)(unsafe.Add(a, uint32(zV))) = zX + 36
	mS = 0
	goto ah
iR:
	zx = m.G2
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = zz - 4
	zA = m.G2
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	hY = zC
	goto iS
iT:
	zE = m.G0
	hZ = zE - 16
	m.G0 = hZ
	*(*int32)(unsafe.Add(a, uint32(hZ)+12)) = cY
	bf = hZ
	goto iU
iV:
	m.StepsLeft = c - 1
	zG = Fn5989(m, cY)
	a = m.M
	c = m.StepsLeft
	zH = m.G1
	if zH == 1 {
		mO = cY
		mP = hW
		mQ = hX
		mR = 0
		goto ai
	}
	h0 = zG
	goto iW
iX:
	mJ = bf + 12
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = mJ
	*(*int32)(unsafe.Add(a, uint32(mJ))) = h0
	mK = 1
	bA = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if bA&mK != 0 {
		goto i2
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if h2&8192 != 0 {
		goto i3
	}
	h3 = -1
i4:
	if h2&16384 == 0 {
		goto i5
	}
	h4 = int32(uint32(h2)>>15) & 511
	h5 = h3
	h6 = bA + 12
aj:
	eW = h6
	h7 = h4
	h8 = h5
	goto iY
i2:
	mL = 1
	h1 = bA >> 31
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bA>>(uint(mL)%32) ^ h1 - h1
	h4 = mK
	h5 = h1 | mL
	h6 = bf + 8
	goto aj
i3:
	h3 = 1
	goto i4
i5:
	zJ = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	zK = *(*int32)(unsafe.Add(a, uint32(bA+16)))
	h4 = zJ
	h5 = h3
	h6 = zK
	goto aj
iZ:
	m.StepsLeft = c - 1
	zM = Fn3167(m, h8, eW, h7, hR, hS, hT, hU, hV)
	a = m.M
	c = m.StepsLeft
	mM = 1
	zN = m.G1
	if zN == mM {
		mO = eW
		mP = h7
		mQ = h8
		mR = mM
		goto ai
	}
	mN = zM
	goto i0
i1:
	m.G0 = bf + 16
	mS = mN
	goto ah
eg:
	bB = b7 + 1
	switch bB {
	case 0:
		goto i6
	case 1:
		cZ = W
		c0 = b7
		c1 = bB
		bk = di
		goto m
	default:
	}
	z0 = base.B2i32(b7 != 1)
	if b7 != 1 {
		ar = W
		aS = z0
		aT = bB
		aY = di
		goto f
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	mU = base.B2i32(4611686018427387903 < uint64(fn))
	if 4611686018427387903 < uint64(fn) {
		ar = W
		aS = mU
		aT = bB
		aY = fn
		goto f
	}
	og = 1
	cZ = W
	c0 = mU
	c1 = bB
	bk = fn<<(uint(og)%64) | og
	goto m
i6:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	mT = base.B2i32(4611686018427387904 < uint64(fm))
	if 4611686018427387904 < uint64(fm) {
		ar = W
		aS = mT
		aT = bB
		aY = fm
		goto f
	}
	of = 1
	cZ = W
	c0 = mT
	c1 = bB
	bk = of - fm<<(uint(of)%64)
	goto m
eh:
	oh = aY
	goto ei
ej:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	oi = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = oi
	eX = b + 320
	eY = b + 56
	eZ = b + 48
	goto ek
el:
	m.StepsLeft = c - 1
	Fn8102(m, eX, eY, eZ)
	a = m.M
	c = m.StepsLeft
	z4 = m.G1
	if z4 == 1 {
		f = u
		g = d
		h = eX
		i = eY
		j = eZ
		k = y
		n = v
		o = bk
		p = q
		l = 47
		goto a
	}
	goto em
en:
	CR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = CR
	oj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oj
	e0 = b + 504
	bg = b + 40
	F = b + 32
	iU = oj
	goto eo
ep:
	m.StepsLeft = c - 1
	Fn8103(m, e0, bg, F)
	a = m.M
	c = m.StepsLeft
	z7 = m.G1
	if z7 == 1 {
		f = u
		g = d
		h = e0
		i = bg
		j = F
		k = y
		n = v
		o = iU
		p = q
		l = 48
		goto a
	}
	goto eq
er:
	ok = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ok
	ol = v & 1
	h9 = base.B2i32(ol == 0)
	z = ok
	dj = ol
	goto es
et:
	if h9 == 0 {
		goto i7
	}
	ia = base.I32_wrap_i64(v)
	Ab = base.B2i32(z&1 == 0)
	if z&1 == 0 {
		im = Ab
		iV = dj
		in = ia
		goto H
	}
	fo = z >> 1
	mX = base.B2i32(2147483647 < uint64(fo+1073741824))
	if mX == 0 {
		goto i8
	}
	e1 = ia
	ib = mX
	dl = fo
	goto eu
i7:
	if base.I32_wrap_i64(z&1) != 0 {
		goto i9
	}
	dk = v >> 1
	Aa = base.B2i32(2147483647 < uint64(dk+1073741824))
	if 2147483647 < uint64(dk+1073741824) {
		ih = Aa
		ii = bg
		fp = dk
		goto ex
	}
	mW = 1
	im = bg
	iV = dk
	in = base.I32_wrap_i64(dk)<<(uint(mW)%32) | mW
	goto H
i9:
	mV = base.B2i32(v == z)
	if v == z {
		io = mV
		ip = bg
		iW = dj
		goto eI
	}
	iq = mV
	ir = bg
	ah = dj
	goto I
i8:
	mY = 1
	c2 = ia
	e4 = base.I32_wrap_i64(fo)<<(uint(mY)%32) | mY
	dm = fo
	goto G
ev:
	mZ = 0
	Ad = m.G1
	if Ad == 2 {
		goto ja
	}
	bF = dl
	m0 = mZ
	om = 0
jb:
	Aj = m.G1
	if Aj == 2 {
		goto jc
	}
	m1 = mZ
jd:
	Aq = m.G1
	if Aq == 0 {
		goto je
	}
	e2 = m0
	bl = om
jf:
	As = m.G1
	m3 = 0
	if base.B2i32(As == m3)|base.B2i32(m1 == m3) != 0 {
		goto jg
	}
	aU = e2
jh:
	Av = m.G1
	if Av == 0 {
		goto ji
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	AH = m.G1
	if AH == 1 {
		f = u
		g = d
		h = e1
		i = ib
		j = F
		k = y
		n = v
		o = z
		p = dl
		l = 49
		goto a
	}
	ig = ie
	goto ew
ja:
	Ae = m.G2
	Af = m.G2
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	*(*int32)(unsafe.Add(a, uint32(Ae))) = Ag - 20
	Ah = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(Ah)))
	CS = *(*int64)(unsafe.Add(a, uint32(ic)))
	CT = *(*int64)(unsafe.Add(a, uint32(ic)+12))
	Ai = *(*int32)(unsafe.Add(a, uint32(ic)+8))
	bF = CS
	m0 = Ai
	om = CT
	goto jb
jj:
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = 0
	AA = m.G2
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AA))) = AC + 4
	AD = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(AD)))
	*(*int64)(unsafe.Add(a, uint32(id))) = bF
	*(*int32)(unsafe.Add(a, uint32(id)+8)) = e2
	*(*int64)(unsafe.Add(a, uint32(id)+12)) = bl
	AE = m.G2
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = AG + 20
	ie = 0
	goto y
jc:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 4
	An = m.G2
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	m1 = Ap
	goto jd
je:
	if !(uint64(bF+1073741824) <= 2147483647) {
		on = bF >> 63
		Ar = *(*int32)(unsafe.Add(a, _consts[17]))
		e2 = Ar
		bl = on ^ bF - on
		goto jf
	}
	m2 = 1
	ie = base.I32_wrap_i64(bF)<<(uint(m2)%32) | m2
	goto y
jg:
	m4 = 1
	m.StepsLeft = c - 1
	At = Fn3147(m, e2, 2, m4)
	a = m.M
	c = m.StepsLeft
	Au = m.G1
	if Au == m4 {
		goto jj
	}
	aU = At
	goto jh
ji:
	m5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if m5&16384 != 0 {
		goto jk
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	*(*int64)(unsafe.Add(a, uint32(Aw))) = bl
	if 4294967296 <= uint64(bl) {
		goto jl
	}
	m8 = base.B2i32(base.I32_wrap_i64(bl) != 0)
jm:
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = m8
jn:
	if bF < 0 {
		goto jo
	}
jp:
	ie = aU
	goto y
jk:
	*(*int64)(unsafe.Add(a, uint32(aU+12))) = bl
	if base.I32_wrap_i64(bl) != 0 {
		goto jq
	}
	m6 = 0
jr:
	if 4294967296 <= uint64(bl) {
		goto js
	}
	m7 = m6
jt:
	*(*int32)(unsafe.Add(a, uint32(aU))) = m5&-16744449 | m7
	goto jn
jq:
	m6 = 32768
	goto jr
js:
	m7 = 65536
	goto jt
jl:
	m8 = 2
	goto jm
jo:
	Ax = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = Ax & -8193
	goto jp
ey:
	m9 = 0
	AK = m.G1
	if AK == 2 {
		goto ju
	}
	bG = fp
	na = m9
	oo = 0
jv:
	AQ = m.G1
	if AQ == 2 {
		goto jw
	}
	nb = m9
jx:
	AX = m.G1
	if AX == 0 {
		goto jy
	}
	e3 = na
	bm = oo
jz:
	AZ = m.G1
	nd = 0
	if base.B2i32(AZ == nd)|base.B2i32(nb == nd) != 0 {
		goto jA
	}
	aV = e3
jB:
	A2 = m.G1
	if A2 == 0 {
		goto jC
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Be = m.G1
	if Be == 1 {
		f = u
		g = d
		h = ih
		i = ii
		j = F
		k = y
		n = v
		o = z
		p = fp
		l = 50
		goto a
	}
	nj = il
	goto ez
ju:
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN - 20
	AO = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(AO)))
	CU = *(*int64)(unsafe.Add(a, uint32(ij)))
	CV = *(*int64)(unsafe.Add(a, uint32(ij)+12))
	AP = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	bG = CU
	na = AP
	oo = CV
	goto jv
jD:
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(A6))) = 0
	A7 = m.G2
	A8 = m.G2
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A7))) = A9 + 4
	Ba = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(Ba)))
	*(*int64)(unsafe.Add(a, uint32(ik))) = bG
	*(*int32)(unsafe.Add(a, uint32(ik)+8)) = e3
	*(*int64)(unsafe.Add(a, uint32(ik)+12)) = bm
	Bb = m.G2
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = Bd + 20
	il = 0
	goto z
jw:
	AR = m.G2
	AS = m.G2
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(AR))) = AT - 4
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	nb = AW
	goto jx
jy:
	if !(uint64(bG+1073741824) <= 2147483647) {
		op = bG >> 63
		AY = *(*int32)(unsafe.Add(a, _consts[17]))
		e3 = AY
		bm = op ^ bG - op
		goto jz
	}
	nc = 1
	il = base.I32_wrap_i64(bG)<<(uint(nc)%32) | nc
	goto z
jA:
	ne = 1
	m.StepsLeft = c - 1
	A0 = Fn3147(m, e3, 2, ne)
	a = m.M
	c = m.StepsLeft
	A1 = m.G1
	if A1 == ne {
		goto jD
	}
	aV = A0
	goto jB
jC:
	nf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if nf&16384 != 0 {
		goto jE
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	*(*int64)(unsafe.Add(a, uint32(A3))) = bm
	if 4294967296 <= uint64(bm) {
		goto jF
	}
	ni = base.B2i32(base.I32_wrap_i64(bm) != 0)
jG:
	*(*int32)(unsafe.Add(a, uint32(aV+12))) = ni
jH:
	if bG < 0 {
		goto jI
	}
jJ:
	il = aV
	goto z
jE:
	*(*int64)(unsafe.Add(a, uint32(aV+12))) = bm
	if base.I32_wrap_i64(bm) != 0 {
		goto jK
	}
	ng = 0
jL:
	if 4294967296 <= uint64(bm) {
		goto jM
	}
	nh = ng
jN:
	*(*int32)(unsafe.Add(a, uint32(aV))) = nf&-16744449 | nh
	goto jH
jK:
	ng = 32768
	goto jL
jM:
	nh = 65536
	goto jN
jF:
	ni = 2
	goto jG
jI:
	A4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = A4 & -8193
	goto jJ
eA:
	nk = im
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e4
	c3 = b + 16
	goto eD
eE:
	nl = 1
	m.StepsLeft = c - 1
	Bi = Fn8516(m, c2, 140, nl, c3)
	a = m.M
	c = m.StepsLeft
	Bj = m.G1
	if Bj == nl {
		f = u
		g = d
		h = c2
		i = c3
		j = F
		k = y
		n = v
		o = z
		p = dm
		l = 51
		goto a
	}
	e5 = Bi
	goto eF
eG:
	nm = base.B2i32(e5&-3 == 0)
	if e5&-3 == 0 {
		iq = nm
		ir = c3
		ah = dm
		goto I
	}
	nn = nm
	goto eH
eJ:
	*(*int64)(unsafe.Add(a, uint32(u))) = v
	b9 = u
	ca = d
	cb = io
	cc = ip
	cd = F
	ce = y
	cg = v
	ch = z
	ci = iW
	goto i
eK:
	CW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = CW
	e6 = b + 8
	b8 = b + 400
	goto eL
eM:
	m.StepsLeft = c - 1
	Bo = Fn8211(m, e6, b8)
	a = m.M
	c = m.StepsLeft
	Bp = m.G1
	if Bp == 1 {
		f = u
		g = d
		h = e6
		i = b8
		j = F
		k = y
		n = v
		o = z
		p = ah
		l = 52
		goto a
	}
	c4 = Bo
	goto eN
eO:
	if c4 == 0 {
		nz = u
		iC = d
		iD = c4
		iE = b8
		iF = F
		iG = y
		iX = v
		iY = z
		iZ = ah
		goto eZ
	}
	Br = *(*int32)(unsafe.Add(a, uint32(b)+416))
	Bs = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if (Br^Bs)&536608768 == 0 {
		goto jO
	}
	no = b8
jP:
	*(*int64)(unsafe.Add(a, uint32(u))) = z
	b9 = u
	ca = d
	cb = c4
	cc = no
	cd = F
	ce = y
	cg = v
	ch = z
	ci = ah
	goto i
jQ:
	CX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b))) = CX
	e7 = b + 376
	c5 = is
	goto eP
jO:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(d+20))))
	Bt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+420)))
	if (is^Bt)&63 == 0 {
		goto jQ
	}
	no = is
	goto jP
eQ:
	m.StepsLeft = c - 1
	Bv = Fn8211(m, b, e7)
	a = m.M
	c = m.StepsLeft
	Bw = m.G1
	if Bw == 1 {
		f = u
		g = d
		h = e7
		i = c5
		j = F
		k = y
		n = v
		o = z
		p = ah
		l = 53
		goto a
	}
	c6 = Bv
	goto eR
eS:
	if c6 == 0 {
		nA = u
		nB = d
		nC = c6
		nD = c5
		nE = F
		nF = y
		os = v
		ot = z
		ou = ah
		goto e5
	}
	By = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Bz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if (By^Bz)&536608768 == 0 {
		goto jR
	}
	np = d
jS:
	*(*int64)(unsafe.Add(a, uint32(u))) = v
	b9 = u
	ca = np
	cb = c6
	cc = c5
	cd = F
	ce = y
	cg = v
	ch = z
	ci = ah
	goto i
jT:
	BB = *(*int32)(unsafe.Add(a, uint32(b)+384))
	BC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	c7 = it
	e8 = BC
	c8 = BB
	goto eT
jR:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(d+20))))
	BA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+396)))
	if (it^BA)&63 == 0 {
		goto jT
	}
	np = it
	goto jS
eU:
	iu = 0
	BE = m.G1
	if BE == 2 {
		goto jU
	}
	X = e8
	bh = c8
	nq = iu
	nr = iu
jV:
	BN = m.G1
	if BN == 2 {
		goto jW
	}
	fa = iu
jX:
	BU = m.G1
	if BU == 0 {
		goto jY
	}
	iv = nq
	c9 = nr
jZ:
	BW = m.G1
	if BW == 0 {
		goto j0
	}
	fb = iv
j1:
	BX = m.G1
	if BX == 0 {
		goto j2
	}
	iw = fb
j3:
	BY = m.G1
	nw = 0
	if base.B2i32(BY == nw)|base.B2i32(fa == nw) != 0 {
		goto j4
	}
	ix = X
j5:
	B1 = m.G1
	if B1 == 0 {
		fd = ix >> 1
		goto A
	}
	bC = ix
	da = iw
B:
	B2 = m.G1
	if B2 == 0 {
		goto j6
	}
j7:
	B3 = m.G1
	if base.B2i32(B3 == 0)|base.B2i32(fa == 1) != 0 {
		goto j8
	}
	fc = da
j9:
	B6 = m.G1
	if base.B2i32(B6 == 0)|base.B2i32(fa == 2) != 0 {
		goto ka
	}
	nx = fc
kb:
	fd = nx
A:
	B9 = m.G1
	if B9 == 0 {
		goto kc
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Cj = m.G1
	if Cj == 1 {
		f = u
		g = c7
		h = e8
		i = c8
		j = F
		k = y
		n = v
		o = z
		p = ah
		l = 54
		goto a
	}
	db = ny
	goto eV
jU:
	BF = m.G2
	BG = m.G2
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = BH - 16
	BI = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(BI)))
	BJ = *(*int32)(unsafe.Add(a, uint32(e9)))
	BK = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	BL = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	BM = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	X = BJ
	bh = BM
	nq = BK
	nr = BL
	goto jV
C:
	Ca = m.G2
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	*(*int32)(unsafe.Add(a, uint32(Cb))) = iB
	Cc = m.G2
	Cd = m.G2
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = Ce + 4
	Cf = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(Cf)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = iz
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = iA
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = c9
	Cg = m.G2
	Ch = m.G2
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	*(*int32)(unsafe.Add(a, uint32(Cg))) = Ci + 16
	ny = 0
	goto ak
jW:
	BO = m.G2
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ - 4
	BR = m.G2
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)))
	fa = BT
	goto jX
jY:
	BV = m.G0
	ns = BV - 16
	m.G0 = ns
	iv = base.B2i32(X&bh&1 == 0)
	c9 = ns
	goto jZ
j0:
	if iv != 0 {
		fb = base.B2i32(X == 0)
		goto j1
	}
	if X < bh {
		fd = -1
		goto A
	}
	fd = base.B2i32(bh < X)
	goto A
j2:
	if fb != 0 {
		bC = X
		da = fb
		goto B
	}
	nt = X & 3
	if nt != 0 {
		bC = X
		da = nt
		goto B
	}
	nu = *(*int32)(unsafe.Add(a, uint32(X)))
	nv = base.B2i32(nu&31 != 10)
	if nu&31 != 10 {
		bC = X
		da = nv
		goto B
	}
	iw = nv
	goto j3
j4:
	m.StepsLeft = c - 1
	BZ = Fn3198(m, X, bh)
	a = m.M
	c = m.StepsLeft
	B0 = m.G1
	if B0 == 1 {
		iz = X
		iA = iw
		iB = 0
		goto C
	}
	ix = BZ
	goto j5
j6:
	*(*int32)(unsafe.Add(a, uint32(c9))) = bh
	goto j7
j8:
	iy = 1
	m.StepsLeft = c - 1
	B4 = Fn8516(m, bC, 135, iy, c9)
	a = m.M
	c = m.StepsLeft
	B5 = m.G1
	if B5 == iy {
		iz = bC
		iA = da
		iB = iy
		goto C
	}
	fc = B4
	goto j9
ka:
	m.StepsLeft = c - 1
	B7 = Fn3158(m, fc, bC, bh)
	a = m.M
	c = m.StepsLeft
	B8 = m.G1
	if B8 == 1 {
		iz = bC
		iA = fc
		iB = 2
		goto C
	}
	nx = B7
	goto kb
kc:
	m.G0 = c9 + 16
	ny = fd
	goto ak
eW:
	if c7&1536 != 0 {
		goto kd
	}
	if db < 0 {
		goto ke
	}
	or = z
kf:
	*(*int64)(unsafe.Add(a, uint32(u))) = or
	goto eX
kd:
	if db < 0 {
		goto kg
	}
	oq = v
kh:
	*(*int64)(unsafe.Add(a, uint32(u))) = oq
	b9 = u
	ca = c7
	cb = db
	cc = c8
	cd = F
	ce = y
	cg = v
	ch = z
	ci = ah
	goto i
kg:
	oq = z
	goto kh
ke:
	or = v
	goto kf
eY:
	m.G0 = b + 512
	m.StepsLeft = c
	return
e0:
	Cn = *(*int32)(unsafe.Add(a, _consts[48]))
	ff = Cn
	goto e1
e2:
	m.StepsLeft = c - 1
	Fn3887(m, ff, 16823642, 0)
	a = m.M
	c = m.StepsLeft
	Cp = m.G1
	if Cp == 1 {
		f = ff
		g = iC
		h = iD
		i = iE
		j = iF
		k = iG
		n = iX
		o = iY
		p = iZ
		l = 55
		goto a
	}
	goto e3
e4:
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	Cs = *(*int32)(unsafe.Add(a, _consts[48]))
	iH = Cs
	goto e7
e8:
	m.StepsLeft = c - 1
	Fn3887(m, iH, 16823642, 0)
	a = m.M
	c = m.StepsLeft
	Cu = m.G1
	if Cu == 1 {
		f = iH
		g = nB
		h = nC
		i = nD
		j = nE
		k = nF
		n = os
		o = ot
		p = ou
		l = 56
		goto a
	}
	goto e9
fa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, w9, xa, xb, xc, xd, S, xe, xf, xg, xh, xi, xj, xk, xl, xm int32
	var j, P, bI, lU, lV, lW, lX, lY, lZ, xn, xo, xp, xq, xr, xs, xt int32
	var dQ, xu, xv, bU, c, fX, xw, ag, dR, xx, xy, xz, xA, dS, dT, xB int32
	var xC, xD, l3, l4, l5, fY, bJ, fZ, bV, l6, f0, l7, l8, dU, dV, l9 int32
	var ma, xE, dW, bg, f, dX, dY, xF, xG, dZ, d0, xH, mb, mc, xI, xJ int32
	var xK, xL, xM, bW, xN, xO, xP, xQ, bX, d1, md, f1, xR, xS, xT, xU int32
	var xV, xW, xX, me, xY, xZ, bK, bh, x0, mf, x1, x2, x3, x4, x5, x6 int32
	var x7, x8, x9, ya, yb, bY, yc, yd, ye, mg, yf, bZ, yg, mh, yh, mi int32
	var f2, d2, d3, f3, f4, yi, yj, mj, yk, mk, ml, i, f5, yl, h, f6 int32
	var mm, f7, mn, f8, mo, f9, mp, ga, mq, gb, mr, gc, ms, gd, mt, ge int32
	var mu, gf, mv, gg, mw, gh, mx, gi, my, gj, mz, gk, mA, gl, e, gm int32
	var mB, k, ym, b0, d4, mC, gn, b1, mD, mE, d5, gp, mF, mG, mH, gq int32
	var mI, gr, d, gs, mJ, b2, l, yn, b3, d6, mK, gt, b4, mL, mM, d7 int32
	var gu, mN, gv, mO, gw, mP, b5, n, yo, b6, d8, mQ, gx, b7, mR, mS int32
	var d9, gy, mT, gz, ea, gA, mU, o, yp, b8, eb, mV, gB, b9, mW, mX int32
	var ec, gC, mY, mZ, m0, gD, m1, gE, H, ca, ed, yq, m2, m3, gF, m4 int32
	var ee, ah, ai, m5, gG, m6, p, yr, cb, ef, m7, gH, cc, m8, m9, eg int32
	var gI, na, nb, nc, gJ, nd, gK, gL, ne, cd, q, ys, ce, eh, nf, gM int32
	var cf, ng, nh, ei, gN, ni, gO, nj, nk, cg, T, gP, r, yt, ch, ej int32
	var nl, gQ, ci, nm, nn, ek, gR, no, gS, np, gT, bL, gU, nq, cj, s int32
	var yu, ck, el, nr, gV, cl, ns, nt, em, gW, nu, gX, nv, gY, aj, U int32
	var gZ, t, yv, cm, en, nw, g0, cn, nx, ny, eo, g1, nz, nA, g2, nB int32
	var co, u, yw, cp, ep, nC, g3, cq, nD, nE, eq, g4, nF, g5, er, g6 int32
	var nG, v, yx, cr, es, nH, g7, cs, nI, nJ, et, g8, nK, nL, nM, g9 int32
	var nN, ha, nO, I, ct, eu, yy, nP, nQ, hb, nR, ev, ak, al, nS, nT int32
	var hc, nU, cu, w, yz, cv, ew, nV, hd, cw, nW, nX, ex, he, nY, hf int32
	var ey, hg, nZ, x, yA, cx, ez, n0, hh, cy, n1, n2, eA, hi, n3, n4 int32
	var n5, hj, n6, hk, n7, J, cz, eB, yB, n8, n9, hl, oa, eC, am, an int32
	var ob, K, oc, cA, eD, od, oe, hm, of, eE, ao, ap, og, yC, oh, eF int32
	var oi, cB, y, yD, cC, eG, oj, hn, cD, ok, ol, eH, ho, om, hp, on int32
	var hq, oo, L, cE, eI, yE, op, oq, hr, or, eJ, aq, ar, os, ot, ou int32
	var hs, cF, ov, ow, bM, V, ht, z, yF, cG, eK, ox, hu, cH, oy, oz int32
	var eL, hv, oA, hw, eM, hx, W, eN, oB, bi, A, yG, cI, eO, oC, hy int32
	var cJ, oD, oE, eP, hz, oF, oG, bN, eQ, hA, bO, cK, yH, hB, cL, bj int32
	var B, yI, cM, eR, oH, hC, cN, oI, oJ, eS, hD, oK, hE, hF, eT, cO int32
	var bP, yJ, oL, bQ, X, hG, C, yK, cP, eU, oM, hH, cQ, oN, oO, eV int32
	var hI, oP, hJ, eW, hK, hL, as, oQ, hM, cR, cS, D, yL, cT, eX, oR int32
	var hN, cU, oS, oT, eY, hO, oU, cV, hP, oV, bR, cW, bS, Q, eZ, E int32
	var yM, cX, e0, oW, hQ, cY, oX, oY, e1, hR, oZ, hS, cZ, e2, o0, bT int32
	var Y, hT, F, yN, c0, e3, o1, hU, c1, o2, o3, e4, hV, o4, hW, e5 int32
	var hX, hY, at, o5, hZ, c2, bk, G, yO, c3, e6, o6, h0, c4, o7, o8 int32
	var e7, h1, o9, c5, h2, e8, au, bl, av, N, c6, e9, yP, pa, pb, h3 int32
	var pc, fa, aw, ax, pd, pe, pf, pg, ph, fb, yQ, yR, yS, pi, yT, c7 int32
	var h4, fc, pj, yU, h5, pk, pl, yV, yW, pm, h6, yX, yY, yZ, pn, y0 int32
	var y1, po, pp, h7, y2, pq, y3, y4, pr, g, y5, h8, h9, ia, ib, ic int32
	var id, ie, y6, y7, y8, y9, za, zb, Z, zc, zd, ze int32
	var ps, zf, ig, zg, pt, O, ay, pu, pv, pw, px, py, pz, pA, zh, zi int64
	var ih, ii, pB, pC, pD, pE, pF, pG, pH, pI, c8, ij, bm, ik, pJ, il int64
	var fd, im, c9, in, az, io, fe, ip, pK, iq, zj, zk, pL, pM, pN, zl int64
	var ir, ff, is, aA, pO, pP, pQ, pR, pS, pT, pU, zm, zn, it, iu, pV int64
	var pW, pX, pY, pZ, p0, p1, p2, da, iv, bn, iw, p3, ix, fg, iy, db int64
	var iz, aB, iA, fh, iB, p4, iC, zo, zp, p5, p6, p7, zq, fi, aC, p8 int64
	var p9, qa, qb, qc, qd, qe, zr, zs, iD, iE, qf, qg, qh, qi, qj, qk int64
	var ql, qm, dc, iF, bo, iG, qn, iH, fj, iI, dd, iJ, aD, iK, fk, iL int64
	var qo, iM, zt, zu, qp, qq, qr, aE, qs, qt, qu, qv, qw, qx, qy, zv int64
	var zw, iN, iO, qz, qA, qB, qC, qD, qE, qF, qG, de, iP, bp, iQ, qH int64
	var iR, fl, iS, df, iT, aF, iU, fm, iV, qI, iW, zx, zy, qJ, qK, qL int64
	var qM, zz, aa, qN, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL int64
	var zM, zN, zO, zP, zQ, zR, zS, aG, qO, qP, qQ, qR, qS, qT, qU, zT int64
	var zU, iX, iY, qV, qW, qX, qY, qZ, q0, q1, q2, dg, iZ, bq, i0, q3 int64
	var i1, fn, i2, dh, i3, aH, i4, fo, i5, q4, i6, zV, zW, q5, q6, q7 int64
	var zX, i7, aI, q8, q9, ra, rb, rc, rd, re, zY, zZ, i8, i9, rf, rg int64
	var rh, ri, rj, rk, rl, rm, di, ja, br, jb, rn, jc, fp, jd, dj, je int64
	var aJ, jf, fq, jg, ro, jh, z0, z1, rp, rq, rr, rs, rt, z2, z3, z4 int64
	var z5, z6, z7, z8, z9, aK, ru, rv, rw, rx, ry, rz, rA, Aa, Ab, ji int64
	var jj, rB, rC, rD, rE, rF, rG, rH, rI, dk, jk, bs, jl, rJ, jm, fr int64
	var jn, dl, jo, aL, jp, fs, jq, rK, jr, Ac, Ad, rL, rM, rN, rO, rP int64
	var rQ, aM, rR, rS, rT, rU, rV, rW, rX, Ae, Af, js, jt, rY, rZ, r0 int64
	var r1, r2, r3, r4, r5, dm, ju, bt, jv, r6, jw, ft, jx, dn, jy, aN int64
	var jz, fu, jA, r7, jB, Ag, Ah, r8, r9, sa, jC, Ai, Aj, Ak, Al, Am int64
	var An, Ao, Ap, aO, sb, sc, sd, se, sf, sg, sh, Aq, Ar, jD, jE, si int64
	var sj, sk, sl, sm, sn, so, sp, do, jF, bu, jG, sq, jH, fv, jI, dp int64
	var jJ, aP, jK, fw, jL, sr, jM, As, At, ss, st, su, aQ, sv, sw, sx int64
	var sy, sz, sA, sB, Au, Av, jN, jO, sC, sD, sE, sF, sG, sH, sI, sJ int64
	var dq, jP, bv, jQ, sK, jR, fx, jS, dr, jT, aR, jU, fy, jV, sL, jW int64
	var Aw, Ax, sM, sN, sO, aS, sP, sQ, sR, sS, sT, sU, sV, Ay, Az, jX int64
	var jY, sW, sX, sY, sZ, s0, s1, s2, s3, ds, jZ, bw, j0, s4, j1, fz int64
	var j2, dt, j3, aT, j4, fA, j5, s5, j6, AA, AB, s6, s7, s8, s9, AC int64
	var ab, ta, AD, AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ int64
	var AR, AS, AT, AU, AV, tb, aU, tc, td, te, tf, tg, th, ti, AW, AX int64
	var j7, j8, tj, tk, tl, tm, tn, to, tp, tq, du, j9, bx, ka, tr, kb int64
	var fB, kc, dv, kd, aV, ke, fC, kf, ts, kg, AY, AZ, tt, tu, tv, aW int64
	var tw, tx, ty, tz, tA, tB, tC, A0, A1, kh, ki, tD, tE, tF, tG, tH int64
	var tI, tJ, tK, dw, kj, by, kk, tL, kl, fD, km, dx, kn, aX, ko, fE int64
	var kp, tM, kq, A2, A3, tN, tO, tP, tQ, A4, ac, tR, A5, A6, A7, A8 int64
	var A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, Bi, Bj, Bk, Bl, Bm, Bn, tS int64
	var Bo, ad, tT, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB int64
	var BC, BD, BE, BF, BG, BH, tU, aY, tV, tW, tX, tY, tZ, t0, t1, BI int64
	var BJ, kr, ks, t2, t3, t4, t5, t6, t7, t8, t9, dy, kt, bz, ku, ua int64
	var kv, fF, kw, dz, kx, aZ, ky, fG, kz, ub, kA, BK, BL, uc, ud, ue int64
	var kB, uf, BM, ae, ug, BN, BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX int64
	var BY, BZ, B0, B1, B2, B3, B4, B5, uh, ui, B6, B7, B8, B9, Ca, Cb int64
	var Cc, Cd, a0, uj, uk, ul, um, un, uo, up, Ce, Cf, kC, kD, uq, ur int64
	var us, ut, uu, uv, uw, ux, dA, kE, bA, kF, uy, kG, fH, kH, dB, kI int64
	var a1, kJ, fI, kK, uz, kL, Cg, Ch, uA, uB, uC, uD, uE, a2, uF, uG int64
	var uH, uI, uJ, uK, uL, Ci, Cj, kM, kN, uM, uN, uO, uP, uQ, uR, uS int64
	var uT, dC, kO, bB, kP, uU, kQ, fJ, kR, dD, kS, a3, kT, fK, kU, uV int64
	var kV, Ck, Cl, uW, uX, uY, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, uZ, a4 int64
	var u0, u1, u2, u3, u4, u5, u6, Cu, Cv, kW, kX, u7, u8, u9, va, vb int64
	var vc, vd, ve, dE, kY, bC, kZ, vf, k0, fL, k1, dF, k2, a5, k3, fM int64
	var k4, vg, k5, Cw, Cx, vh, vi, vj, vk, vl, Cy, Cz, CA, CB, CC, CD int64
	var CE, CF, a6, vm, vn, vo, vp, vq, vr, vs, CG, CH, k6, k7, vt, vu int64
	var vv, vw, vx, vy, vz, vA, dG, k8, bD, k9, vB, la, fN, lb, dH, lc int64
	var a7, ld, fO, le, vC, lf, CI, CJ, vD, vE, vF, vG, vH, vI, a8, vJ int64
	var vK, vL, vM, vN, vO, vP, CK, CL, lg, lh, vQ, vR, vS, vT, vU, vV int64
	var vW, vX, dI, li, bE, lj, vY, lk, fP, ll, dJ, lm, a9, ln, fQ, lo int64
	var vZ, lp, CM, CN, v0, v1, v2, v3, CO, CP, CQ, CR, CS, CT, CU, CV int64
	var ba, v4, v5, v6, v7, v8, v9, wa, CW, CX, lq, lr, wb, wc, wd, we int64
	var wf, wg, wh, wi, dK, ls, bF, lt, wj, lu, fR, lv, dL, lw, bb, lx int64
	var fS, ly, wk, lz, CY, CZ, wl, wm, wn, wo, wp, C0, C1, C2, C3, C4 int64
	var C5, C6, C7, bc, wq, wr, ws, wt, wu, wv, ww, C8, C9, lA, lB, wx int64
	var wy, wz, wA, wB, wC, wD, wE, dM, lC, bG, lD, wF, lE, fT, lF, dN int64
	var lG, bd, lH, fU, lI, wG, lJ, Da, Db, wH, wI, wJ, wK, wL, wM, be int64
	var wN, wO, wP, wQ, wR, wS, wT, Dc, Dd, lK, lL, wU, wV, wW, wX, wY int64
	var wZ, w0, w1, dO, lM, bH, lN, w2, lO, fV, lP, dP, lQ, bf, lR, fW int64
	var lS, w3, lT, De, Df, w4, w5, w6, w7, Dg, af, w8, Dh, Di, Dj, Dk int64
	var Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz int64
	_ = yj
	R = 0
	w9 = m.G1
	if w9 == 2 {
		goto w
	}
	j = l0
	P = l1
	bI = l2
	lU = R
	lV = R
	lW = R
	lX = R
	lY = R
	lZ = R
x:
	xn = m.G1
	if xn == 2 {
		goto y
	}
	dQ = R
z:
	xu = m.G1
	if xu == 0 {
		goto A
	}
	c = lU
	fX = lX
B:
	xw = m.G1
	if xw == 0 {
		goto C
	}
	dW = lV
	bg = lW
	f = fX
	dX = lY
	dY = lZ
D:
	xF = m.G1
	if xF == 0 {
		goto E
	}
	dZ = P
	d0 = dW
F:
	xH = m.G1
	mb = 0
	if base.B2i32(xH == mb)|base.B2i32(dQ == mb) != 0 {
		goto G
	}
	bZ = dZ
H:
	yg = m.G1
	if yg == 0 {
		goto I
	}
	d2 = bZ
	d3 = d0
	f3 = dX
	f4 = dY
J:
	yi = m.G1
	if base.B2i32(yi == 0)|base.B2i32(dQ == 1) != 0 {
		goto K
	}
L:
	mk = d2
	ml = d3
	i = f3
	f5 = f4
M:
	yl = m.G1
	if yl == 0 {
		goto N
	}
	pf = j
	pg = mk
	ph = ml
	fb = bg
O:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(dQ == 2) != 0 {
		goto P
	}
	pi = f
Q:
	yT = m.G1
	if yT == 0 {
		goto R
	}
	pr = fb
S:
	g = pr
a:
	y5 = m.G1
	if y5 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc - 36
	xd = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(xd)))
	xe = *(*int32)(unsafe.Add(a, uint32(S)))
	xf = *(*int32)(unsafe.Add(a, uint32(S)+8))
	xg = *(*int32)(unsafe.Add(a, uint32(S)+12))
	xh = *(*int32)(unsafe.Add(a, uint32(S)+16))
	xi = *(*int32)(unsafe.Add(a, uint32(S)+20))
	xj = *(*int32)(unsafe.Add(a, uint32(S)+24))
	xk = *(*int32)(unsafe.Add(a, uint32(S)+28))
	xl = *(*int32)(unsafe.Add(a, uint32(S)+32))
	xm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	j = xe
	P = xm
	bI = xf
	lU = xg
	lV = xh
	lW = xi
	lX = xj
	lY = xk
	lZ = xl
	goto x
h:
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = ie
	y8 = m.G2
	y9 = m.G2
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	*(*int32)(unsafe.Add(a, uint32(y8))) = za + 4
	zb = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(zb)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = h8
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = h9
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = ia
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = ib
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = ic
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = id
	zc = m.G2
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(zc))) = ze + 36
	m.StepsLeft = b
	return 0
y:
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq - 4
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	dQ = xt
	goto z
A:
	xv = m.G0
	bU = xv - 464
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+48)) = 0
	ps = 0
	*(*int64)(unsafe.Add(a, uint32(bU)+40)) = ps
	*(*int64)(unsafe.Add(a, uint32(bU)+32)) = ps
	c = bU
	fX = 3
	goto B
C:
	ag = fX
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = j + ag
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(dR-3))))
	if xx != 0 {
		goto V
	}
	dS = ag - 3
i:
	dT = 0
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if xB != 36 {
		g = dT
		goto a
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if xC != 54 {
		g = dT
		goto a
	}
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	if xD != 36 {
		g = dT
		goto a
	}
	l3 = P + 3
	l4 = 16939308
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if l5 == 0 {
		goto W
	}
	fY = P + 4
	bJ = l4
	fZ = 6
	bV = l5
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bV != l6 {
		dU = bJ
		dV = bV
		goto j
	}
	if l6 == 0 {
		dU = bJ
		dV = bV
		goto j
	}
	if fZ == 0 {
		dU = bJ
		dV = bV
		goto j
	}
	f0 = 1
	l7 = bJ + f0
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if l8 != 0 {
		fY = fY + f0
		bJ = l7
		fZ = fZ - f0
		bV = l8
		goto X
	}
	dU = l7
	dV = 0
j:
	l9 = dU
	ma = dV
Y:
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	dW = ma - xE
	bg = dT
	f = dS
	dX = l3
	dY = 5000
	goto D
Z:
	dS = ag - 1
	goto i
aa:
	dS = ag - 2
	goto i
V:
	if ag == 259 {
		goto ab
	}
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(dR-2))))
	if xy == 0 {
		goto aa
	}
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(dR-1))))
	if xz == 0 {
		goto Z
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if xA == 0 {
		dS = ag
		goto i
	}
	ag = ag + 4
	goto U
ab:
	g = 0
	goto a
W:
	l9 = l4
	ma = 0
	goto Y
E:
	if dW != 0 {
		mk = P
		ml = dW
		i = dX
		f5 = dY
		goto M
	}
	xG = int32(*(*int8)(unsafe.Add(a, uint32(P)+10)))
	if 9 < uint32(xG-48) {
		g = bg
		goto a
	}
	dZ = c + 264
	d0 = P + 10
	goto F
G:
	mc = 0
	xI = m.G1
	if xI == 2 {
		goto ac
	}
	bX = d0
	d1 = dZ
	md = mc
	f1 = 10
	ig = 0
ad:
	xR = m.G1
	if xR == 2 {
		goto ae
	}
	me = mc
af:
	xY = m.G1
	if xY == 0 {
		goto ag
	}
	bh = md
ah:
	x0 = m.G1
	mf = 0
	if base.B2i32(x0 == mf)|base.B2i32(me == mf) != 0 {
		goto ai
	}
	pt = ig
aj:
	x2 = m.G1
	if x2 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	yf = m.G1
	if yf == 1 {
		h8 = j
		h9 = dZ
		ia = d0
		ib = bg
		ic = dX
		id = dY
		ie = 0
		goto h
	}
	bZ = mg
	goto H
ac:
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL - 24
	xM = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(xM)))
	xN = *(*int32)(unsafe.Add(a, uint32(bW)))
	xO = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	xP = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	zf = *(*int64)(unsafe.Add(a, uint32(bW)+16))
	xQ = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = xN
	d1 = xQ
	md = xP
	f1 = xO
	ig = zf
	goto ad
al:
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x7))) = 0
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya + 4
	yb = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bh
	*(*int64)(unsafe.Add(a, uint32(bY)+16)) = ig
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye + 24
	mg = 0
	goto p
ae:
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU - 4
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	me = xX
	goto af
ag:
	xZ = m.G0
	bK = xZ - 112
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+40)) = bX
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = -1
	m.StepsLeft = b - 1
	Fn9642(m, bK)
	a = m.M
	b = m.StepsLeft
	bh = bK
	goto ah
ai:
	m.StepsLeft = b - 1
	zg = Fn9729(m, bh, f1, 4294967295)
	a = m.M
	b = m.StepsLeft
	x1 = m.G1
	if x1 == 1 {
		goto al
	}
	pt = zg
	goto aj
ak:
	if d1 != 0 {
		goto am
	}
an:
	m.G0 = bh + 112
	mg = base.I32_wrap_i64(pt)
	goto p
am:
	x3 = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	x4 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	x5 = *(*int32)(unsafe.Add(a, uint32(bh)+40))
	*(*int32)(unsafe.Add(a, uint32(d1))) = x3 + (x4 - x5 + bX)
	goto an
I:
	mh = *(*int32)(unsafe.Add(a, uint32(c)+264))
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	if yh != 36 {
		g = bg
		goto a
	}
	mi = 1000
	if uint32(mi) <= uint32(bZ) {
		goto ao
	}
	f2 = mi
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f2
	d2 = c + 16
	d3 = c + 32
	f3 = mh + 1
	f4 = f2
	goto J
ao:
	if 9999999 < uint32(bZ) {
		g = bg
		goto a
	}
	f2 = bZ
	goto ap
K:
	m.StepsLeft = b - 1
	yj = Fn9720(m, d3, 16977423, d2)
	a = m.M
	b = m.StepsLeft
	mj = 1
	yk = m.G1
	if yk == mj {
		h8 = j
		h9 = d2
		ia = d3
		ib = bg
		ic = f3
		id = f4
		ie = mj
		goto h
	}
	goto L
N:
	h = 0
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch f6 {
	case 0:
		e = R
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aq
	case 10:
		g = h
		goto a
	default:
	}
	if f6 == 36 {
		e = R
		goto b
	}
	if f6 == 58 {
		g = h
		goto a
	}
aq:
	mm = 1
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch f7 {
	case 0:
		e = mm
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto ar
	case 10:
		g = h
		goto a
	default:
	}
	if f7 == 36 {
		e = mm
		goto b
	}
	if f7 == 58 {
		g = h
		goto a
	}
ar:
	mn = 2
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	switch f8 {
	case 0:
		e = mn
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto as
	case 10:
		g = h
		goto a
	default:
	}
	if f8 == 36 {
		e = mn
		goto b
	}
	if f8 == 58 {
		g = h
		goto a
	}
as:
	mo = 3
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	switch f9 {
	case 0:
		e = mo
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto at
	case 10:
		g = h
		goto a
	default:
	}
	if f9 == 36 {
		e = mo
		goto b
	}
	if f9 == 58 {
		g = h
		goto a
	}
at:
	mp = 4
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch ga {
	case 0:
		e = mp
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto au
	case 10:
		g = h
		goto a
	default:
	}
	if ga == 36 {
		e = mp
		goto b
	}
	if ga == 58 {
		g = h
		goto a
	}
au:
	mq = 5
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	switch gb {
	case 0:
		e = mq
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto av
	case 10:
		g = h
		goto a
	default:
	}
	if gb == 36 {
		e = mq
		goto b
	}
	if gb == 58 {
		g = h
		goto a
	}
av:
	mr = 6
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	switch gc {
	case 0:
		e = mr
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aw
	case 10:
		g = h
		goto a
	default:
	}
	if gc == 36 {
		e = mr
		goto b
	}
	if gc == 58 {
		g = h
		goto a
	}
aw:
	ms = 7
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	switch gd {
	case 0:
		e = ms
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto ax
	case 10:
		g = h
		goto a
	default:
	}
	if gd == 36 {
		e = ms
		goto b
	}
	if gd == 58 {
		g = h
		goto a
	}
ax:
	mt = 8
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch ge {
	case 0:
		e = mt
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto ay
	case 10:
		g = h
		goto a
	default:
	}
	if ge == 36 {
		e = mt
		goto b
	}
	if ge == 58 {
		g = h
		goto a
	}
ay:
	mu = 9
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	switch gf {
	case 0:
		e = mu
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto az
	case 10:
		g = h
		goto a
	default:
	}
	if gf == 36 {
		e = mu
		goto b
	}
	if gf == 58 {
		g = h
		goto a
	}
az:
	mv = 10
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	switch gg {
	case 0:
		e = mv
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aA
	case 10:
		g = h
		goto a
	default:
	}
	if gg == 36 {
		e = mv
		goto b
	}
	if gg == 58 {
		g = h
		goto a
	}
aA:
	mw = 11
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	switch gh {
	case 0:
		e = mw
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aB
	case 10:
		g = h
		goto a
	default:
	}
	if gh == 36 {
		e = mw
		goto b
	}
	if gh == 58 {
		g = h
		goto a
	}
aB:
	mx = 12
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	switch gi {
	case 0:
		e = mx
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aC
	case 10:
		g = h
		goto a
	default:
	}
	if gi == 36 {
		e = mx
		goto b
	}
	if gi == 58 {
		g = h
		goto a
	}
aC:
	my = 13
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	switch gj {
	case 0:
		e = my
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aD
	case 10:
		g = h
		goto a
	default:
	}
	if gj == 36 {
		e = my
		goto b
	}
	if gj == 58 {
		g = h
		goto a
	}
aD:
	mz = 14
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	switch gk {
	case 0:
		e = mz
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aE
	case 10:
		g = h
		goto a
	default:
	}
	if gk == 36 {
		e = mz
		goto b
	}
	if gk == 58 {
		g = h
		goto a
	}
aE:
	mA = 15
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	switch gl {
	case 0:
		e = mA
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aF
	case 10:
		g = h
		goto a
	default:
	}
	if gl == 36 {
		e = mA
		goto b
	}
	if gl == 58 {
		g = h
		goto a
	}
aF:
	e = 16
b:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = 7640891576956012808
	O = base.I64_extend_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = O
	if 128 <= uint32(f) {
		goto aG
	}
	mI = j
	gr = f
	ir = O
aH:
	d = c + 336
	if gr != 0 {
		goto aI
	}
aJ:
	ff = base.I64_extend_i32_u(e)
	is = ff + ir
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = is
	gs = base.I32_wrap_i64(ir) & 127
	if gs != 0 {
		goto aK
	}
	gv = e
	mO = i
aL:
	if gv != 0 {
		goto aM
	}
aN:
	zq = *(*int64)(unsafe.Add(a, uint32(c)+264))
	fi = zq
q:
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = fi + O
	gw = base.I32_wrap_i64(fi) & 127
	if gw != 0 {
		goto aO
	}
	gz = j
	ea = f
aP:
	if 128 <= uint32(ea) {
		goto aQ
	}
	m1 = gz
	gE = ea
aR:
	if gE == 0 {
		goto k
	}
	base.MemoryCopy(m, d, m1, gE)
k:
	H = c + 264
	ca = c + 336
	qM = *(*int64)(unsafe.Add(a, uint32(H)))
	ed = base.I32_wrap_i64(qM) & 127
	yq = 128
	*(*uint8)(unsafe.Add(a, uint32(ca+ed))) = uint8(yq)
	m2 = ed + 1
	if uint32(ed) < 112 {
		goto aS
	}
	m3 = ed ^ 127
	if m3 != 0 {
		goto aT
	}
aU:
	m.StepsLeft = b - 1
	Fn9664(m, H, ca)
	a = m.M
	b = m.StepsLeft
	zz = *(*int64)(unsafe.Add(a, uint32(H)))
	gF = 0
	aa = zz
aV:
	m4 = 120 - gF
	if m4 != 0 {
		goto aW
	}
aX:
	qN = aa << 3
	*(*uint8)(unsafe.Add(a, uint32(H)+199)) = uint8(qN)
	zA = int64(uint64(aa) >> 5)
	*(*uint8)(unsafe.Add(a, uint32(H)+198)) = uint8(zA)
	zB = int64(uint64(aa) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(H)+197)) = uint8(zB)
	zC = int64(uint64(aa) >> 21)
	*(*uint8)(unsafe.Add(a, uint32(H)+196)) = uint8(zC)
	zD = int64(uint64(aa) >> 29)
	*(*uint8)(unsafe.Add(a, uint32(H)+195)) = uint8(zD)
	zE = int64(uint64(aa) >> 37)
	*(*uint8)(unsafe.Add(a, uint32(H)+194)) = uint8(zE)
	zF = int64(uint64(aa) >> 45)
	*(*uint8)(unsafe.Add(a, uint32(H)+193)) = uint8(zF)
	zG = int64(uint64(aa) >> 53)
	*(*uint8)(unsafe.Add(a, uint32(H)+192)) = uint8(zG)
	*(*int64)(unsafe.Add(a, uint32(H))) = qN
	m.StepsLeft = b - 1
	Fn9664(m, H, ca)
	a = m.M
	b = m.StepsLeft
	ee = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = c + 192 + ee
	ai = ee + (c + 272)
	zH = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+7)))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(zH)
	zI = int64(*(*uint16)(unsafe.Add(a, uint32(ai)+6)))
	*(*uint8)(unsafe.Add(a, uint32(ah+1))) = uint8(zI)
	zJ = *(*int64)(unsafe.Add(a, uint32(ai)))
	zK = int64(uint64(zJ) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(ah+2))) = uint8(zK)
	zL = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ah+3))) = uint8(zL)
	zM = *(*int64)(unsafe.Add(a, uint32(ai)))
	zN = int64(uint64(zM) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ah+4))) = uint8(zN)
	zO = *(*int64)(unsafe.Add(a, uint32(ai)))
	zP = int64(uint64(zO) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ah+5))) = uint8(zP)
	zQ = *(*int64)(unsafe.Add(a, uint32(ai)))
	zR = int64(uint64(zQ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ah+6))) = uint8(zR)
	zS = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*uint8)(unsafe.Add(a, uint32(ah+7))) = uint8(zS)
	m5 = ee + 8
	if m5 != 64 {
		ee = m5
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = O
	if 128 <= uint32(f) {
		goto aZ
	}
	nd = j
	gK = f
	i7 = O
a0:
	if gK != 0 {
		goto a1
	}
a2:
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = i7 + ff
	gL = base.I32_wrap_i64(i7) & 127
	if gL != 0 {
		goto a3
	}
	gO = e
	nj = i
a4:
	if gO == 0 {
		goto l
	}
	base.MemoryCopy(m, d, nj, gO)
l:
	if 65 <= uint32(f) {
		goto a5
	}
	bL = f
	rP = O
a6:
	rQ = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = rQ + rP
	gU = base.I32_wrap_i64(rQ) & 127
	if gU != 0 {
		goto a7
	}
	gX = bL
	nv = c + 192
a8:
	if gX == 0 {
		goto m
	}
	base.MemoryCopy(m, d, nv, gX)
m:
	if f != 0 {
		goto a9
	}
	J = c + 264
	cz = c + 336
	tQ = *(*int64)(unsafe.Add(a, uint32(J)))
	eB = base.I32_wrap_i64(tQ) & 127
	yB = 128
	*(*uint8)(unsafe.Add(a, uint32(cz+eB))) = uint8(yB)
	n8 = eB + 1
	if uint32(eB) < 112 {
		goto ba
	}
	n9 = eB ^ 127
	if n9 != 0 {
		goto bb
	}
bc:
	m.StepsLeft = b - 1
	Fn9664(m, J, cz)
	a = m.M
	b = m.StepsLeft
	A4 = *(*int64)(unsafe.Add(a, uint32(J)))
	hl = 0
	ac = A4
bd:
	oa = 120 - hl
	if oa != 0 {
		goto be
	}
bf:
	tR = ac << 3
	*(*uint8)(unsafe.Add(a, uint32(J)+199)) = uint8(tR)
	A5 = int64(uint64(ac) >> 5)
	*(*uint8)(unsafe.Add(a, uint32(J)+198)) = uint8(A5)
	A6 = int64(uint64(ac) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(J)+197)) = uint8(A6)
	A7 = int64(uint64(ac) >> 21)
	*(*uint8)(unsafe.Add(a, uint32(J)+196)) = uint8(A7)
	A8 = int64(uint64(ac) >> 29)
	*(*uint8)(unsafe.Add(a, uint32(J)+195)) = uint8(A8)
	A9 = int64(uint64(ac) >> 37)
	*(*uint8)(unsafe.Add(a, uint32(J)+194)) = uint8(A9)
	Ba = int64(uint64(ac) >> 45)
	*(*uint8)(unsafe.Add(a, uint32(J)+193)) = uint8(Ba)
	Bb = int64(uint64(ac) >> 53)
	*(*uint8)(unsafe.Add(a, uint32(J)+192)) = uint8(Bb)
	*(*int64)(unsafe.Add(a, uint32(J))) = tR
	m.StepsLeft = b - 1
	Fn9664(m, J, cz)
	a = m.M
	b = m.StepsLeft
	eC = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = c + 192 + eC
	an = eC + (c + 272)
	Bc = int64(*(*uint8)(unsafe.Add(a, uint32(an)+7)))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(Bc)
	Bd = int64(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	*(*uint8)(unsafe.Add(a, uint32(am+1))) = uint8(Bd)
	Be = *(*int64)(unsafe.Add(a, uint32(an)))
	Bf = int64(uint64(Be) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(am+2))) = uint8(Bf)
	Bg = int64(*(*uint32)(unsafe.Add(a, uint32(an)+4)))
	*(*uint8)(unsafe.Add(a, uint32(am+3))) = uint8(Bg)
	Bh = *(*int64)(unsafe.Add(a, uint32(an)))
	Bi = int64(uint64(Bh) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(am+4))) = uint8(Bi)
	Bj = *(*int64)(unsafe.Add(a, uint32(an)))
	Bk = int64(uint64(Bj) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(am+5))) = uint8(Bk)
	Bl = *(*int64)(unsafe.Add(a, uint32(an)))
	Bm = int64(uint64(Bl) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(am+6))) = uint8(Bm)
	Bn = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*uint8)(unsafe.Add(a, uint32(am+7))) = uint8(Bn)
	ob = eC + 8
	if ob != 64 {
		eC = ob
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 0
bh:
	K = c + 264
	oc = 128
	cA = c + 336
	tS = *(*int64)(unsafe.Add(a, uint32(K)))
	eD = base.I32_wrap_i64(tS) & 127
	*(*uint8)(unsafe.Add(a, uint32(cA+eD))) = uint8(oc)
	od = eD + 1
	if uint32(eD) < 112 {
		goto bi
	}
	oe = eD ^ 127
	if oe != 0 {
		goto bj
	}
bk:
	m.StepsLeft = b - 1
	Fn9664(m, K, cA)
	a = m.M
	b = m.StepsLeft
	Bo = *(*int64)(unsafe.Add(a, uint32(K)))
	hm = 0
	ad = Bo
bl:
	of = 120 - hm
	if of != 0 {
		goto bm
	}
bn:
	tT = ad << 3
	*(*uint8)(unsafe.Add(a, uint32(K)+199)) = uint8(tT)
	Bp = int64(uint64(ad) >> 5)
	*(*uint8)(unsafe.Add(a, uint32(K)+198)) = uint8(Bp)
	Bq = int64(uint64(ad) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(K)+197)) = uint8(Bq)
	Br = int64(uint64(ad) >> 21)
	*(*uint8)(unsafe.Add(a, uint32(K)+196)) = uint8(Br)
	Bs = int64(uint64(ad) >> 29)
	*(*uint8)(unsafe.Add(a, uint32(K)+195)) = uint8(Bs)
	Bt = int64(uint64(ad) >> 37)
	*(*uint8)(unsafe.Add(a, uint32(K)+194)) = uint8(Bt)
	Bu = int64(uint64(ad) >> 45)
	*(*uint8)(unsafe.Add(a, uint32(K)+193)) = uint8(Bu)
	Bv = int64(uint64(ad) >> 53)
	*(*uint8)(unsafe.Add(a, uint32(K)+192)) = uint8(Bv)
	*(*int64)(unsafe.Add(a, uint32(K))) = tT
	m.StepsLeft = b - 1
	Fn9664(m, K, cA)
	a = m.M
	b = m.StepsLeft
	eE = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = c + oc + eE
	ap = eE + (c + 272)
	Bw = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+7)))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(Bw)
	Bx = int64(*(*uint16)(unsafe.Add(a, uint32(ap)+6)))
	*(*uint8)(unsafe.Add(a, uint32(ao+1))) = uint8(Bx)
	By = *(*int64)(unsafe.Add(a, uint32(ap)))
	Bz = int64(uint64(By) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(ao+2))) = uint8(Bz)
	BA = int64(*(*uint32)(unsafe.Add(a, uint32(ap)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ao+3))) = uint8(BA)
	BB = *(*int64)(unsafe.Add(a, uint32(ap)))
	BC = int64(uint64(BB) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ao+4))) = uint8(BC)
	BD = *(*int64)(unsafe.Add(a, uint32(ap)))
	BE = int64(uint64(BD) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ao+5))) = uint8(BE)
	BF = *(*int64)(unsafe.Add(a, uint32(ap)))
	BG = int64(uint64(BF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ao+6))) = uint8(BG)
	BH = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*uint8)(unsafe.Add(a, uint32(ao+7))) = uint8(BH)
	og = eE + 8
	if og != 64 {
		eE = og
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 0
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	oh = yC + 16
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tU = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ff + tU
	eF = base.I32_wrap_i64(tU) & 127
	if eF != 0 {
		goto bq
	}
	hp = e
	on = i
br:
	if hp == 0 {
		goto n
	}
	base.MemoryCopy(m, d, on, hp)
n:
	hq = oh - 1
	if hq != 0 {
		oh = hq
		goto bp
	}
	oo = -64
	kB = base.I64_extend_i32_u(f+oo) - -64
	L = c + 264
	cE = c + 336
	uf = *(*int64)(unsafe.Add(a, uint32(L)))
	eI = base.I32_wrap_i64(uf) & 127
	yE = 128
	*(*uint8)(unsafe.Add(a, uint32(cE+eI))) = uint8(yE)
	op = eI + 1
	if uint32(eI) < 112 {
		goto bs
	}
	oq = eI ^ 127
	if oq != 0 {
		goto bt
	}
bu:
	m.StepsLeft = b - 1
	Fn9664(m, L, cE)
	a = m.M
	b = m.StepsLeft
	BM = *(*int64)(unsafe.Add(a, uint32(L)))
	hr = 0
	ae = BM
bv:
	or = 120 - hr
	if or != 0 {
		goto bw
	}
bx:
	ug = ae << 3
	*(*uint8)(unsafe.Add(a, uint32(L)+199)) = uint8(ug)
	BN = int64(uint64(ae) >> 5)
	*(*uint8)(unsafe.Add(a, uint32(L)+198)) = uint8(BN)
	BO = int64(uint64(ae) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(L)+197)) = uint8(BO)
	BP = int64(uint64(ae) >> 21)
	*(*uint8)(unsafe.Add(a, uint32(L)+196)) = uint8(BP)
	BQ = int64(uint64(ae) >> 29)
	*(*uint8)(unsafe.Add(a, uint32(L)+195)) = uint8(BQ)
	BR = int64(uint64(ae) >> 37)
	*(*uint8)(unsafe.Add(a, uint32(L)+194)) = uint8(BR)
	BS = int64(uint64(ae) >> 45)
	*(*uint8)(unsafe.Add(a, uint32(L)+193)) = uint8(BS)
	BT = int64(uint64(ae) >> 53)
	*(*uint8)(unsafe.Add(a, uint32(L)+192)) = uint8(BT)
	*(*int64)(unsafe.Add(a, uint32(L))) = ug
	m.StepsLeft = b - 1
	Fn9664(m, L, cE)
	a = m.M
	b = m.StepsLeft
	eJ = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = c - oo + eJ
	ar = eJ + (c + 272)
	BU = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+7)))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(BU)
	BV = int64(*(*uint16)(unsafe.Add(a, uint32(ar)+6)))
	*(*uint8)(unsafe.Add(a, uint32(aq+1))) = uint8(BV)
	BW = *(*int64)(unsafe.Add(a, uint32(ar)))
	BX = int64(uint64(BW) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(aq+2))) = uint8(BX)
	BY = int64(*(*uint32)(unsafe.Add(a, uint32(ar)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aq+3))) = uint8(BY)
	BZ = *(*int64)(unsafe.Add(a, uint32(ar)))
	B0 = int64(uint64(BZ) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aq+4))) = uint8(B0)
	B1 = *(*int64)(unsafe.Add(a, uint32(ar)))
	B2 = int64(uint64(B1) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aq+5))) = uint8(B2)
	B3 = *(*int64)(unsafe.Add(a, uint32(ar)))
	B4 = int64(uint64(B3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aq+6))) = uint8(B4)
	B5 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*uint8)(unsafe.Add(a, uint32(aq+7))) = uint8(B5)
	os = eJ + 8
	if os != 64 {
		eJ = os
		goto by
	}
	ot = base.B2i32(uint32(f) < 65)
	ou = hq
	hs = eF
	cF = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 0
	ov = cF & 1
	if ov != 0 {
		goto bA
	}
	Cm = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(d))) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Cq
	Cr = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Ct
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 64
	bO = ou
	cK = hs
e:
	yH = base.I32_rem_u_s(cF, int32(3))
	if yH == 0 {
		cO = bO
		bP = cK
		goto f
	}
	uZ = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ff + uZ
	hB = base.I32_wrap_i64(uZ) & 127
	if hB == 0 {
		goto bB
	}
	cL = hB + d
	bj = 128 - hB
	if uint32(e) < uint32(bj) {
		goto bC
	}
	if bj != 0 {
		goto bD
	}
bE:
	B = c + 264
	yI = m.G0
	cM = yI - 640
	m.G0 = cM
	eR = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(d+eR)))
	u0 = 56
	u1 = 65280
	u2 = 40
	u3 = 16711680
	u4 = 24
	u5 = 4278190080
	u6 = 8
	*(*int64)(unsafe.Add(a, uint32(eR+cM))) = a4<<(uint(u0)%64) | a4&u1<<(uint(u2)%64) | (a4&u3<<(uint(u4)%64) | a4&u5<<(uint(u6)%64)) | (int64(uint64(a4)>>(uint(u6)%64))&u5 | int64(uint64(a4)>>(uint(u4)%64))&u3 | (int64(uint64(a4)>>(uint(u2)%64))&u1 | int64(uint64(a4)>>(uint(u0)%64))))
	oH = eR + 8
	if oH != 128 {
		eR = oH
		goto bF
	}
	hC = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = hC + cM
	Cu = *(*int64)(unsafe.Add(a, uint32(cN)))
	Cv = *(*int64)(unsafe.Add(a, uint32(cN+72)))
	kW = *(*int64)(unsafe.Add(a, uint32(cN+112)))
	oI = 8
	kX = *(*int64)(unsafe.Add(a, uint32(cN+oI)))
	*(*int64)(unsafe.Add(a, uint32(cN+128))) = Cu + (Cv + (base.I64_rotl(kW, int64(45)) ^ base.I64_rotl(kW, int64(3)) ^ int64(uint64(kW)>>6))) + (base.I64_rotl(kX, int64(63)) ^ base.I64_rotl(kX, int64(56)) ^ int64(uint64(kX)>>7))
	oJ = hC + oI
	if oJ != 512 {
		hC = oJ
		goto bG
	}
	u7 = *(*int64)(unsafe.Add(a, uint32(B)+64))
	u8 = *(*int64)(unsafe.Add(a, uint32(B)+56))
	u9 = *(*int64)(unsafe.Add(a, uint32(B)+48))
	va = *(*int64)(unsafe.Add(a, uint32(B)+40))
	vb = *(*int64)(unsafe.Add(a, uint32(B)+32))
	vc = *(*int64)(unsafe.Add(a, uint32(B)+24))
	vd = *(*int64)(unsafe.Add(a, uint32(B)+16))
	ve = *(*int64)(unsafe.Add(a, uint32(B)+8))
	kY = vd
	kZ = va
	k0 = u7
	k1 = vc
	k2 = u8
	k3 = ve
	k4 = u9
	k5 = vb
	hD = 0
	dE = kY
	bC = kZ
	vf = k0
	fL = k1
	dF = k2
	a5 = k3
	fM = k4
	vg = k5
	eS = hD
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cw = *(*int64)(unsafe.Add(a, uint32(eS+cM)))
	Cx = *(*int64)(unsafe.Add(a, uint32(eS)+uint32(_consts[49])))
	vh = Cw + (Cx + (vf + (base.I64_rotl(bC, int64(50)) ^ base.I64_rotl(bC, int64(46)) ^ base.I64_rotl(bC, int64(23))) + ((dF^fM)&bC ^ dF)))
	vi = vh + (fL&(dE|a5) | a5&dE + (base.I64_rotl(a5, int64(36)) ^ base.I64_rotl(a5, int64(30)) ^ base.I64_rotl(a5, int64(25))))
	vj = vh + vg
	oK = eS + 8
	if oK != 640 {
		kY = a5
		kZ = vj
		k0 = dF
		k1 = dE
		k2 = fM
		k3 = vi
		k4 = bC
		k5 = fL
		hD = oK
		dE = kY
		bC = kZ
		vf = k0
		fL = k1
		dF = k2
		a5 = k3
		fM = k4
		vg = k5
		eS = hD
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(B)+64)) = dF + u7
	*(*int64)(unsafe.Add(a, uint32(B)+56)) = fM + u8
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = bC + u9
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = vj + va
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = fL + vb
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dE + vc
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = a5 + vd
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = vi + ve
	m.G0 = cM + 640
	hE = cL
	hF = e - bj
	eT = bj + (c - -64)
bI:
	if hF == 0 {
		cO = hE
		bP = eT
		goto f
	}
	base.MemoryCopy(m, d, eT, hF)
	cO = hE
	bP = eT
f:
	yJ = base.I32_rem_u_s(cF, int32(7))
	if yJ == 0 {
		bR = cO
		cW = bP
		goto g
	}
	if ot == 0 {
		goto bJ
	}
	as = f
	oQ = bP
	vH = O
bK:
	vI = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = vI + vH
	hM = base.I32_wrap_i64(vI) & 127
	if hM != 0 {
		goto bL
	}
	cV = as
	hP = oQ
	oV = c + 128
bM:
	if cV == 0 {
		bR = cV
		cW = hP
		goto g
	}
	base.MemoryCopy(m, d, oV, cV)
	bR = cV
	cW = hP
g:
	if ov != 0 {
		goto bN
	}
	if ot == 0 {
		goto bO
	}
	at = f
	o5 = cW
	wL = O
bP:
	wM = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = wM + wL
	hZ = base.I32_wrap_i64(wM) & 127
	if hZ != 0 {
		goto bQ
	}
	c5 = at
	h2 = o5
	e8 = c + 128
bR:
	if c5 == 0 {
		au = c5
		bl = e8
		av = h2
		goto c
	}
	base.MemoryCopy(m, d, e8, c5)
	au = c5
	bl = e8
	av = h2
c:
	N = c + 264
	c6 = c + 336
	w7 = *(*int64)(unsafe.Add(a, uint32(N)))
	e9 = base.I32_wrap_i64(w7) & 127
	yP = 128
	*(*uint8)(unsafe.Add(a, uint32(c6+e9))) = uint8(yP)
	pa = e9 + 1
	if uint32(e9) < 112 {
		goto bS
	}
	pb = e9 ^ 127
	if pb != 0 {
		goto bT
	}
bU:
	m.StepsLeft = b - 1
	Fn9664(m, N, c6)
	a = m.M
	b = m.StepsLeft
	Dg = *(*int64)(unsafe.Add(a, uint32(N)))
	h3 = 0
	af = Dg
bV:
	pc = 120 - h3
	if pc != 0 {
		goto bW
	}
bX:
	w8 = af << 3
	*(*uint8)(unsafe.Add(a, uint32(N)+199)) = uint8(w8)
	Dh = int64(uint64(af) >> 5)
	*(*uint8)(unsafe.Add(a, uint32(N)+198)) = uint8(Dh)
	Di = int64(uint64(af) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(N)+197)) = uint8(Di)
	Dj = int64(uint64(af) >> 21)
	*(*uint8)(unsafe.Add(a, uint32(N)+196)) = uint8(Dj)
	Dk = int64(uint64(af) >> 29)
	*(*uint8)(unsafe.Add(a, uint32(N)+195)) = uint8(Dk)
	Dl = int64(uint64(af) >> 37)
	*(*uint8)(unsafe.Add(a, uint32(N)+194)) = uint8(Dl)
	Dm = int64(uint64(af) >> 45)
	*(*uint8)(unsafe.Add(a, uint32(N)+193)) = uint8(Dm)
	Dn = int64(uint64(af) >> 53)
	*(*uint8)(unsafe.Add(a, uint32(N)+192)) = uint8(Dn)
	*(*int64)(unsafe.Add(a, uint32(N))) = w8
	m.StepsLeft = b - 1
	Fn9664(m, N, c6)
	a = m.M
	b = m.StepsLeft
	fa = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = c + 192 + fa
	ax = fa + (c + 272)
	Do = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+7)))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(Do)
	Dp = int64(*(*uint16)(unsafe.Add(a, uint32(ax)+6)))
	*(*uint8)(unsafe.Add(a, uint32(aw+1))) = uint8(Dp)
	Dq = *(*int64)(unsafe.Add(a, uint32(ax)))
	Dr = int64(uint64(Dq) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(aw+2))) = uint8(Dr)
	Ds = int64(*(*uint32)(unsafe.Add(a, uint32(ax)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aw+3))) = uint8(Ds)
	Dt = *(*int64)(unsafe.Add(a, uint32(ax)))
	Du = int64(uint64(Dt) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aw+4))) = uint8(Du)
	Dv = *(*int64)(unsafe.Add(a, uint32(ax)))
	Dw = int64(uint64(Dv) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aw+5))) = uint8(Dw)
	Dx = *(*int64)(unsafe.Add(a, uint32(ax)))
	Dy = int64(uint64(Dx) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aw+6))) = uint8(Dy)
	Dz = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*uint8)(unsafe.Add(a, uint32(aw+7))) = uint8(Dz)
	pd = fa + 8
	if pd != 64 {
		fa = pd
		goto bY
	}
	pe = cF + 1
	if f5 != pe {
		ou = au
		hs = av
		cF = pe
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 32
	pf = au
	pg = bl
	ph = av
	fb = -63
	goto O
aG:
	gm = j
	mB = f
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = c + 264
	ym = m.G0
	b0 = ym - 640
	m.G0 = b0
	d4 = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int64)(unsafe.Add(a, uint32(gm+d4)))
	pu = 56
	pv = 65280
	pw = 40
	px = 16711680
	py = 24
	pz = 4278190080
	pA = 8
	*(*int64)(unsafe.Add(a, uint32(d4+b0))) = ay<<(uint(pu)%64) | ay&pv<<(uint(pw)%64) | (ay&px<<(uint(py)%64) | ay&pz<<(uint(pA)%64)) | (int64(uint64(ay)>>(uint(pA)%64))&pz | int64(uint64(ay)>>(uint(py)%64))&px | (int64(uint64(ay)>>(uint(pw)%64))&pv | int64(uint64(ay)>>(uint(pu)%64))))
	mC = d4 + 8
	if mC != 128 {
		d4 = mC
		goto b0
	}
	gn = 0
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = gn + b0
	zh = *(*int64)(unsafe.Add(a, uint32(b1)))
	zi = *(*int64)(unsafe.Add(a, uint32(b1+72)))
	ih = *(*int64)(unsafe.Add(a, uint32(b1+112)))
	mD = 8
	ii = *(*int64)(unsafe.Add(a, uint32(b1+mD)))
	*(*int64)(unsafe.Add(a, uint32(b1+128))) = zh + (zi + (base.I64_rotl(ih, int64(45)) ^ base.I64_rotl(ih, int64(3)) ^ int64(uint64(ih)>>6))) + (base.I64_rotl(ii, int64(63)) ^ base.I64_rotl(ii, int64(56)) ^ int64(uint64(ii)>>7))
	mE = gn + mD
	if mE != 512 {
		gn = mE
		goto b1
	}
	pB = *(*int64)(unsafe.Add(a, uint32(k)+64))
	pC = *(*int64)(unsafe.Add(a, uint32(k)+56))
	pD = *(*int64)(unsafe.Add(a, uint32(k)+48))
	pE = *(*int64)(unsafe.Add(a, uint32(k)+40))
	pF = *(*int64)(unsafe.Add(a, uint32(k)+32))
	pG = *(*int64)(unsafe.Add(a, uint32(k)+24))
	pH = *(*int64)(unsafe.Add(a, uint32(k)+16))
	pI = *(*int64)(unsafe.Add(a, uint32(k)+8))
	ij = pH
	ik = pE
	il = pB
	im = pG
	in = pC
	io = pI
	ip = pD
	iq = pF
	gp = 0
	c8 = ij
	bm = ik
	pJ = il
	fd = im
	c9 = in
	az = io
	fe = ip
	pK = iq
	d5 = gp
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zj = *(*int64)(unsafe.Add(a, uint32(d5+b0)))
	zk = *(*int64)(unsafe.Add(a, uint32(d5)+uint32(_consts[49])))
	pL = zj + (zk + (pJ + (base.I64_rotl(bm, int64(50)) ^ base.I64_rotl(bm, int64(46)) ^ base.I64_rotl(bm, int64(23))) + ((c9^fe)&bm ^ c9)))
	pM = pL + (fd&(c8|az) | az&c8 + (base.I64_rotl(az, int64(36)) ^ base.I64_rotl(az, int64(30)) ^ base.I64_rotl(az, int64(25))))
	pN = pL + pK
	mF = d5 + 8
	if mF != 640 {
		ij = az
		ik = pN
		il = c9
		im = c8
		in = fe
		io = pM
		ip = bm
		iq = fd
		gp = mF
		c8 = ij
		bm = ik
		pJ = il
		fd = im
		c9 = in
		az = io
		fe = ip
		pK = iq
		d5 = gp
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = c9 + pB
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = fe + pC
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = bm + pD
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = pN + pE
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = fd + pF
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = c8 + pG
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = az + pH
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = pM + pI
	m.G0 = b0 + 640
	mG = 128
	mH = gm + mG
	gq = mB - mG
	if 127 < uint32(gq) {
		gm = mH
		mB = gq
		goto bZ
	}
	zl = *(*int64)(unsafe.Add(a, uint32(c)+264))
	mI = mH
	gr = gq
	ir = zl
	goto aH
aI:
	base.MemoryCopy(m, d, mI, gr)
	goto aJ
aK:
	mJ = gs + d
	b2 = 128 - gs
	if uint32(e) < uint32(b2) {
		goto b3
	}
	if b2 != 0 {
		goto b4
	}
b5:
	l = c + 264
	yn = m.G0
	b3 = yn - 640
	m.G0 = b3
	d6 = 0
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int64)(unsafe.Add(a, uint32(d+d6)))
	pO = 56
	pP = 65280
	pQ = 40
	pR = 16711680
	pS = 24
	pT = 4278190080
	pU = 8
	*(*int64)(unsafe.Add(a, uint32(d6+b3))) = aA<<(uint(pO)%64) | aA&pP<<(uint(pQ)%64) | (aA&pR<<(uint(pS)%64) | aA&pT<<(uint(pU)%64)) | (int64(uint64(aA)>>(uint(pU)%64))&pT | int64(uint64(aA)>>(uint(pS)%64))&pR | (int64(uint64(aA)>>(uint(pQ)%64))&pP | int64(uint64(aA)>>(uint(pO)%64))))
	mK = d6 + 8
	if mK != 128 {
		d6 = mK
		goto b6
	}
	gt = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = gt + b3
	zm = *(*int64)(unsafe.Add(a, uint32(b4)))
	zn = *(*int64)(unsafe.Add(a, uint32(b4+72)))
	it = *(*int64)(unsafe.Add(a, uint32(b4+112)))
	mL = 8
	iu = *(*int64)(unsafe.Add(a, uint32(b4+mL)))
	*(*int64)(unsafe.Add(a, uint32(b4+128))) = zm + (zn + (base.I64_rotl(it, int64(45)) ^ base.I64_rotl(it, int64(3)) ^ int64(uint64(it)>>6))) + (base.I64_rotl(iu, int64(63)) ^ base.I64_rotl(iu, int64(56)) ^ int64(uint64(iu)>>7))
	mM = gt + mL
	if mM != 512 {
		gt = mM
		goto b7
	}
	pV = *(*int64)(unsafe.Add(a, uint32(l)+64))
	pW = *(*int64)(unsafe.Add(a, uint32(l)+56))
	pX = *(*int64)(unsafe.Add(a, uint32(l)+48))
	pY = *(*int64)(unsafe.Add(a, uint32(l)+40))
	pZ = *(*int64)(unsafe.Add(a, uint32(l)+32))
	p0 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	p1 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	p2 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	iv = p1
	iw = pY
	ix = pV
	iy = p0
	iz = pW
	iA = p2
	iB = pX
	iC = pZ
	gu = 0
	da = iv
	bn = iw
	p3 = ix
	fg = iy
	db = iz
	aB = iA
	fh = iB
	p4 = iC
	d7 = gu
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zo = *(*int64)(unsafe.Add(a, uint32(d7+b3)))
	zp = *(*int64)(unsafe.Add(a, uint32(d7)+uint32(_consts[49])))
	p5 = zo + (zp + (p3 + (base.I64_rotl(bn, int64(50)) ^ base.I64_rotl(bn, int64(46)) ^ base.I64_rotl(bn, int64(23))) + ((db^fh)&bn ^ db)))
	p6 = p5 + (fg&(da|aB) | aB&da + (base.I64_rotl(aB, int64(36)) ^ base.I64_rotl(aB, int64(30)) ^ base.I64_rotl(aB, int64(25))))
	p7 = p5 + p4
	mN = d7 + 8
	if mN != 640 {
		iv = aB
		iw = p7
		ix = db
		iy = da
		iz = fh
		iA = p6
		iB = bn
		iC = fg
		gu = mN
		da = iv
		bn = iw
		p3 = ix
		fg = iy
		db = iz
		aB = iA
		fh = iB
		p4 = iC
		d7 = gu
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = db + pV
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = fh + pW
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = bn + pX
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = p7 + pY
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = fg + pZ
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = da + p0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aB + p1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = p6 + p2
	m.G0 = b3 + 640
	gv = e - b2
	mO = b2 + i
	goto aL
b3:
	if e == 0 {
		fi = is
		goto q
	}
	base.MemoryCopy(m, mJ, i, e)
	fi = is
	goto q
b4:
	base.MemoryCopy(m, mJ, i, b2)
	goto b5
aM:
	base.MemoryCopy(m, d, mO, gv)
	goto aN
aO:
	mP = d + gw
	b5 = 128 - gw
	if uint32(f) < uint32(b5) {
		goto b9
	}
	if b5 != 0 {
		goto ca
	}
cb:
	n = c + 264
	yo = m.G0
	b6 = yo - 640
	m.G0 = b6
	d8 = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int64)(unsafe.Add(a, uint32(d+d8)))
	p8 = 56
	p9 = 65280
	qa = 40
	qb = 16711680
	qc = 24
	qd = 4278190080
	qe = 8
	*(*int64)(unsafe.Add(a, uint32(d8+b6))) = aC<<(uint(p8)%64) | aC&p9<<(uint(qa)%64) | (aC&qb<<(uint(qc)%64) | aC&qd<<(uint(qe)%64)) | (int64(uint64(aC)>>(uint(qe)%64))&qd | int64(uint64(aC)>>(uint(qc)%64))&qb | (int64(uint64(aC)>>(uint(qa)%64))&p9 | int64(uint64(aC)>>(uint(p8)%64))))
	mQ = d8 + 8
	if mQ != 128 {
		d8 = mQ
		goto cc
	}
	gx = 0
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = gx + b6
	zr = *(*int64)(unsafe.Add(a, uint32(b7)))
	zs = *(*int64)(unsafe.Add(a, uint32(b7+72)))
	iD = *(*int64)(unsafe.Add(a, uint32(b7+112)))
	mR = 8
	iE = *(*int64)(unsafe.Add(a, uint32(b7+mR)))
	*(*int64)(unsafe.Add(a, uint32(b7+128))) = zr + (zs + (base.I64_rotl(iD, int64(45)) ^ base.I64_rotl(iD, int64(3)) ^ int64(uint64(iD)>>6))) + (base.I64_rotl(iE, int64(63)) ^ base.I64_rotl(iE, int64(56)) ^ int64(uint64(iE)>>7))
	mS = gx + mR
	if mS != 512 {
		gx = mS
		goto cd
	}
	qf = *(*int64)(unsafe.Add(a, uint32(n)+64))
	qg = *(*int64)(unsafe.Add(a, uint32(n)+56))
	qh = *(*int64)(unsafe.Add(a, uint32(n)+48))
	qi = *(*int64)(unsafe.Add(a, uint32(n)+40))
	qj = *(*int64)(unsafe.Add(a, uint32(n)+32))
	qk = *(*int64)(unsafe.Add(a, uint32(n)+24))
	ql = *(*int64)(unsafe.Add(a, uint32(n)+16))
	qm = *(*int64)(unsafe.Add(a, uint32(n)+8))
	iF = ql
	iG = qi
	iH = qf
	iI = qk
	iJ = qg
	iK = qm
	iL = qh
	iM = qj
	gy = 0
	dc = iF
	bo = iG
	qn = iH
	fj = iI
	dd = iJ
	aD = iK
	fk = iL
	qo = iM
	d9 = gy
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zt = *(*int64)(unsafe.Add(a, uint32(d9+b6)))
	zu = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[49])))
	qp = zt + (zu + (qn + (base.I64_rotl(bo, int64(50)) ^ base.I64_rotl(bo, int64(46)) ^ base.I64_rotl(bo, int64(23))) + ((dd^fk)&bo ^ dd)))
	qq = qp + (fj&(dc|aD) | aD&dc + (base.I64_rotl(aD, int64(36)) ^ base.I64_rotl(aD, int64(30)) ^ base.I64_rotl(aD, int64(25))))
	qr = qp + qo
	mT = d9 + 8
	if mT != 640 {
		iF = aD
		iG = qr
		iH = dd
		iI = dc
		iJ = fk
		iK = qq
		iL = bo
		iM = fj
		gy = mT
		dc = iF
		bo = iG
		qn = iH
		fj = iI
		dd = iJ
		aD = iK
		fk = iL
		qo = iM
		d9 = gy
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = dd + qf
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = fk + qg
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = bo + qh
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = qr + qi
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = fj + qj
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dc + qk
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aD + ql
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = qq + qm
	m.G0 = b6 + 640
	gz = j + b5
	ea = f - b5
	goto aP
b9:
	if f == 0 {
		goto k
	}
	base.MemoryCopy(m, mP, j, f)
	goto k
ca:
	base.MemoryCopy(m, mP, j, b5)
	goto cb
aQ:
	gA = gz
	mU = ea
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = c + 264
	yp = m.G0
	b8 = yp - 640
	m.G0 = b8
	eb = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int64)(unsafe.Add(a, uint32(gA+eb)))
	qs = 56
	qt = 65280
	qu = 40
	qv = 16711680
	qw = 24
	qx = 4278190080
	qy = 8
	*(*int64)(unsafe.Add(a, uint32(eb+b8))) = aE<<(uint(qs)%64) | aE&qt<<(uint(qu)%64) | (aE&qv<<(uint(qw)%64) | aE&qx<<(uint(qy)%64)) | (int64(uint64(aE)>>(uint(qy)%64))&qx | int64(uint64(aE)>>(uint(qw)%64))&qv | (int64(uint64(aE)>>(uint(qu)%64))&qt | int64(uint64(aE)>>(uint(qs)%64))))
	mV = eb + 8
	if mV != 128 {
		eb = mV
		goto cg
	}
	gB = 0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = gB + b8
	zv = *(*int64)(unsafe.Add(a, uint32(b9)))
	zw = *(*int64)(unsafe.Add(a, uint32(b9+72)))
	iN = *(*int64)(unsafe.Add(a, uint32(b9+112)))
	mW = 8
	iO = *(*int64)(unsafe.Add(a, uint32(b9+mW)))
	*(*int64)(unsafe.Add(a, uint32(b9+128))) = zv + (zw + (base.I64_rotl(iN, int64(45)) ^ base.I64_rotl(iN, int64(3)) ^ int64(uint64(iN)>>6))) + (base.I64_rotl(iO, int64(63)) ^ base.I64_rotl(iO, int64(56)) ^ int64(uint64(iO)>>7))
	mX = gB + mW
	if mX != 512 {
		gB = mX
		goto ch
	}
	qz = *(*int64)(unsafe.Add(a, uint32(o)+64))
	qA = *(*int64)(unsafe.Add(a, uint32(o)+56))
	qB = *(*int64)(unsafe.Add(a, uint32(o)+48))
	qC = *(*int64)(unsafe.Add(a, uint32(o)+40))
	qD = *(*int64)(unsafe.Add(a, uint32(o)+32))
	qE = *(*int64)(unsafe.Add(a, uint32(o)+24))
	qF = *(*int64)(unsafe.Add(a, uint32(o)+16))
	qG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	iP = qF
	iQ = qC
	iR = qz
	iS = qE
	iT = qA
	iU = qG
	iV = qB
	iW = qD
	gC = 0
	de = iP
	bp = iQ
	qH = iR
	fl = iS
	df = iT
	aF = iU
	fm = iV
	qI = iW
	ec = gC
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zx = *(*int64)(unsafe.Add(a, uint32(ec+b8)))
	zy = *(*int64)(unsafe.Add(a, uint32(ec)+uint32(_consts[49])))
	qJ = zx + (zy + (qH + (base.I64_rotl(bp, int64(50)) ^ base.I64_rotl(bp, int64(46)) ^ base.I64_rotl(bp, int64(23))) + ((df^fm)&bp ^ df)))
	qK = qJ + (fl&(de|aF) | aF&de + (base.I64_rotl(aF, int64(36)) ^ base.I64_rotl(aF, int64(30)) ^ base.I64_rotl(aF, int64(25))))
	qL = qJ + qI
	mY = ec + 8
	if mY != 640 {
		iP = aF
		iQ = qL
		iR = df
		iS = de
		iT = fm
		iU = qK
		iV = bp
		iW = fl
		gC = mY
		de = iP
		bp = iQ
		qH = iR
		fl = iS
		df = iT
		aF = iU
		fm = iV
		qI = iW
		ec = gC
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(o)+64)) = df + qz
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = fm + qA
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = bp + qB
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = qL + qC
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = fl + qD
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = de + qE
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aF + qF
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = qK + qG
	m.G0 = b8 + 640
	mZ = 128
	m0 = gA + mZ
	gD = mU - mZ
	if 127 < uint32(gD) {
		gA = m0
		mU = gD
		goto cf
	}
	m1 = m0
	gE = gD
	goto aR
aS:
	gF = m2
	aa = qM
	goto aV
aT:
	base.MemoryFill(m, m2+ca, int32(0), m3)
	goto aU
aW:
	base.MemoryFill(m, ca+gF, int32(0), m4)
	goto aX
aZ:
	gG = j
	m6 = f
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = c + 264
	yr = m.G0
	cb = yr - 640
	m.G0 = cb
	ef = 0
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int64)(unsafe.Add(a, uint32(gG+ef)))
	qO = 56
	qP = 65280
	qQ = 40
	qR = 16711680
	qS = 24
	qT = 4278190080
	qU = 8
	*(*int64)(unsafe.Add(a, uint32(ef+cb))) = aG<<(uint(qO)%64) | aG&qP<<(uint(qQ)%64) | (aG&qR<<(uint(qS)%64) | aG&qT<<(uint(qU)%64)) | (int64(uint64(aG)>>(uint(qU)%64))&qT | int64(uint64(aG)>>(uint(qS)%64))&qR | (int64(uint64(aG)>>(uint(qQ)%64))&qP | int64(uint64(aG)>>(uint(qO)%64))))
	m7 = ef + 8
	if m7 != 128 {
		ef = m7
		goto ck
	}
	gH = 0
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = gH + cb
	zT = *(*int64)(unsafe.Add(a, uint32(cc)))
	zU = *(*int64)(unsafe.Add(a, uint32(cc+72)))
	iX = *(*int64)(unsafe.Add(a, uint32(cc+112)))
	m8 = 8
	iY = *(*int64)(unsafe.Add(a, uint32(cc+m8)))
	*(*int64)(unsafe.Add(a, uint32(cc+128))) = zT + (zU + (base.I64_rotl(iX, int64(45)) ^ base.I64_rotl(iX, int64(3)) ^ int64(uint64(iX)>>6))) + (base.I64_rotl(iY, int64(63)) ^ base.I64_rotl(iY, int64(56)) ^ int64(uint64(iY)>>7))
	m9 = gH + m8
	if m9 != 512 {
		gH = m9
		goto cl
	}
	qV = *(*int64)(unsafe.Add(a, uint32(p)+64))
	qW = *(*int64)(unsafe.Add(a, uint32(p)+56))
	qX = *(*int64)(unsafe.Add(a, uint32(p)+48))
	qY = *(*int64)(unsafe.Add(a, uint32(p)+40))
	qZ = *(*int64)(unsafe.Add(a, uint32(p)+32))
	q0 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	q1 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	q2 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	iZ = q1
	i0 = qY
	i1 = qV
	i2 = q0
	i3 = qW
	i4 = q2
	i5 = qX
	i6 = qZ
	gI = 0
	dg = iZ
	bq = i0
	q3 = i1
	fn = i2
	dh = i3
	aH = i4
	fo = i5
	q4 = i6
	eg = gI
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zV = *(*int64)(unsafe.Add(a, uint32(eg+cb)))
	zW = *(*int64)(unsafe.Add(a, uint32(eg)+uint32(_consts[49])))
	q5 = zV + (zW + (q3 + (base.I64_rotl(bq, int64(50)) ^ base.I64_rotl(bq, int64(46)) ^ base.I64_rotl(bq, int64(23))) + ((dh^fo)&bq ^ dh)))
	q6 = q5 + (fn&(dg|aH) | aH&dg + (base.I64_rotl(aH, int64(36)) ^ base.I64_rotl(aH, int64(30)) ^ base.I64_rotl(aH, int64(25))))
	q7 = q5 + q4
	na = eg + 8
	if na != 640 {
		iZ = aH
		i0 = q7
		i1 = dh
		i2 = dg
		i3 = fo
		i4 = q6
		i5 = bq
		i6 = fn
		gI = na
		dg = iZ
		bq = i0
		q3 = i1
		fn = i2
		dh = i3
		aH = i4
		fo = i5
		q4 = i6
		eg = gI
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(p)+64)) = dh + qV
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = fo + qW
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = bq + qX
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = q7 + qY
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = fn + qZ
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dg + q0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aH + q1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = q6 + q2
	m.G0 = cb + 640
	nb = 128
	nc = gG + nb
	gJ = m6 - nb
	if 127 < uint32(gJ) {
		gG = nc
		m6 = gJ
		goto cj
	}
	zX = *(*int64)(unsafe.Add(a, uint32(c)+264))
	nd = nc
	gK = gJ
	i7 = zX
	goto a0
a1:
	base.MemoryCopy(m, d, nd, gK)
	goto a2
a3:
	ne = gL + d
	cd = 128 - gL
	if uint32(e) < uint32(cd) {
		goto cn
	}
	if cd != 0 {
		goto co
	}
cp:
	q = c + 264
	ys = m.G0
	ce = ys - 640
	m.G0 = ce
	eh = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int64)(unsafe.Add(a, uint32(d+eh)))
	q8 = 56
	q9 = 65280
	ra = 40
	rb = 16711680
	rc = 24
	rd = 4278190080
	re = 8
	*(*int64)(unsafe.Add(a, uint32(eh+ce))) = aI<<(uint(q8)%64) | aI&q9<<(uint(ra)%64) | (aI&rb<<(uint(rc)%64) | aI&rd<<(uint(re)%64)) | (int64(uint64(aI)>>(uint(re)%64))&rd | int64(uint64(aI)>>(uint(rc)%64))&rb | (int64(uint64(aI)>>(uint(ra)%64))&q9 | int64(uint64(aI)>>(uint(q8)%64))))
	nf = eh + 8
	if nf != 128 {
		eh = nf
		goto cq
	}
	gM = 0
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = gM + ce
	zY = *(*int64)(unsafe.Add(a, uint32(cf)))
	zZ = *(*int64)(unsafe.Add(a, uint32(cf+72)))
	i8 = *(*int64)(unsafe.Add(a, uint32(cf+112)))
	ng = 8
	i9 = *(*int64)(unsafe.Add(a, uint32(cf+ng)))
	*(*int64)(unsafe.Add(a, uint32(cf+128))) = zY + (zZ + (base.I64_rotl(i8, int64(45)) ^ base.I64_rotl(i8, int64(3)) ^ int64(uint64(i8)>>6))) + (base.I64_rotl(i9, int64(63)) ^ base.I64_rotl(i9, int64(56)) ^ int64(uint64(i9)>>7))
	nh = gM + ng
	if nh != 512 {
		gM = nh
		goto cr
	}
	rf = *(*int64)(unsafe.Add(a, uint32(q)+64))
	rg = *(*int64)(unsafe.Add(a, uint32(q)+56))
	rh = *(*int64)(unsafe.Add(a, uint32(q)+48))
	ri = *(*int64)(unsafe.Add(a, uint32(q)+40))
	rj = *(*int64)(unsafe.Add(a, uint32(q)+32))
	rk = *(*int64)(unsafe.Add(a, uint32(q)+24))
	rl = *(*int64)(unsafe.Add(a, uint32(q)+16))
	rm = *(*int64)(unsafe.Add(a, uint32(q)+8))
	ja = rl
	jb = ri
	jc = rf
	jd = rk
	je = rg
	jf = rm
	jg = rh
	jh = rj
	gN = 0
	di = ja
	br = jb
	rn = jc
	fp = jd
	dj = je
	aJ = jf
	fq = jg
	ro = jh
	ei = gN
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z0 = *(*int64)(unsafe.Add(a, uint32(ei+ce)))
	z1 = *(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[49])))
	rp = z0 + (z1 + (rn + (base.I64_rotl(br, int64(50)) ^ base.I64_rotl(br, int64(46)) ^ base.I64_rotl(br, int64(23))) + ((dj^fq)&br ^ dj)))
	rq = rp + (fp&(di|aJ) | aJ&di + (base.I64_rotl(aJ, int64(36)) ^ base.I64_rotl(aJ, int64(30)) ^ base.I64_rotl(aJ, int64(25))))
	rr = rp + ro
	ni = ei + 8
	if ni != 640 {
		ja = aJ
		jb = rr
		jc = dj
		jd = di
		je = fq
		jf = rq
		jg = br
		jh = fp
		gN = ni
		di = ja
		br = jb
		rn = jc
		fp = jd
		dj = je
		aJ = jf
		fq = jg
		ro = jh
		ei = gN
		goto cs
	}
	*(*int64)(unsafe.Add(a, uint32(q)+64)) = dj + rf
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = fq + rg
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = br + rh
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = rr + ri
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = fp + rj
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = di + rk
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aJ + rl
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = rq + rm
	m.G0 = ce + 640
	gO = e - cd
	nj = cd + i
	goto a4
cn:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, ne, i, e)
	goto l
co:
	base.MemoryCopy(m, ne, i, cd)
	goto cp
a5:
	nk = f
	rs = base.I64_extend_i32_u(f+-64) - -64
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = rt - -64
	cg = base.I32_wrap_i64(rt) & 127
	if cg == 0 {
		goto cu
	}
	T = cg + d
	if uint32(cg) <= 63 {
		goto cv
	}
	gP = 128 - cg
	if gP != 0 {
		goto cw
	}
cx:
	r = c + 264
	yt = m.G0
	ch = yt - 640
	m.G0 = ch
	ej = 0
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int64)(unsafe.Add(a, uint32(d+ej)))
	ru = 56
	rv = 65280
	rw = 40
	rx = 16711680
	ry = 24
	rz = 4278190080
	rA = 8
	*(*int64)(unsafe.Add(a, uint32(ej+ch))) = aK<<(uint(ru)%64) | aK&rv<<(uint(rw)%64) | (aK&rx<<(uint(ry)%64) | aK&rz<<(uint(rA)%64)) | (int64(uint64(aK)>>(uint(rA)%64))&rz | int64(uint64(aK)>>(uint(ry)%64))&rx | (int64(uint64(aK)>>(uint(rw)%64))&rv | int64(uint64(aK)>>(uint(ru)%64))))
	nl = ej + 8
	if nl != 128 {
		ej = nl
		goto cy
	}
	gQ = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = gQ + ch
	Aa = *(*int64)(unsafe.Add(a, uint32(ci)))
	Ab = *(*int64)(unsafe.Add(a, uint32(ci+72)))
	ji = *(*int64)(unsafe.Add(a, uint32(ci+112)))
	nm = 8
	jj = *(*int64)(unsafe.Add(a, uint32(ci+nm)))
	*(*int64)(unsafe.Add(a, uint32(ci+128))) = Aa + (Ab + (base.I64_rotl(ji, int64(45)) ^ base.I64_rotl(ji, int64(3)) ^ int64(uint64(ji)>>6))) + (base.I64_rotl(jj, int64(63)) ^ base.I64_rotl(jj, int64(56)) ^ int64(uint64(jj)>>7))
	nn = gQ + nm
	if nn != 512 {
		gQ = nn
		goto cz
	}
	rB = *(*int64)(unsafe.Add(a, uint32(r)+64))
	rC = *(*int64)(unsafe.Add(a, uint32(r)+56))
	rD = *(*int64)(unsafe.Add(a, uint32(r)+48))
	rE = *(*int64)(unsafe.Add(a, uint32(r)+40))
	rF = *(*int64)(unsafe.Add(a, uint32(r)+32))
	rG = *(*int64)(unsafe.Add(a, uint32(r)+24))
	rH = *(*int64)(unsafe.Add(a, uint32(r)+16))
	rI = *(*int64)(unsafe.Add(a, uint32(r)+8))
	jk = rH
	jl = rE
	jm = rB
	jn = rG
	jo = rC
	jp = rI
	jq = rD
	jr = rF
	gR = 0
	dk = jk
	bs = jl
	rJ = jm
	fr = jn
	dl = jo
	aL = jp
	fs = jq
	rK = jr
	ek = gR
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ac = *(*int64)(unsafe.Add(a, uint32(ek+ch)))
	Ad = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[49])))
	rL = Ac + (Ad + (rJ + (base.I64_rotl(bs, int64(50)) ^ base.I64_rotl(bs, int64(46)) ^ base.I64_rotl(bs, int64(23))) + ((dl^fs)&bs ^ dl)))
	rM = rL + (fr&(dk|aL) | aL&dk + (base.I64_rotl(aL, int64(36)) ^ base.I64_rotl(aL, int64(30)) ^ base.I64_rotl(aL, int64(25))))
	rN = rL + rK
	no = ek + 8
	if no != 640 {
		jk = aL
		jl = rN
		jm = dl
		jn = dk
		jo = fs
		jp = rM
		jq = bs
		jr = fr
		gR = no
		dk = jk
		bs = jl
		rJ = jm
		fr = jn
		dl = jo
		aL = jp
		fs = jq
		rK = jr
		ek = gR
		goto cA
	}
	*(*int64)(unsafe.Add(a, uint32(r)+64)) = dl + rB
	*(*int64)(unsafe.Add(a, uint32(r)+56)) = fs + rC
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = bs + rD
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = rN + rE
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = fr + rF
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dk + rG
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aL + rH
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = rM + rI
	m.G0 = ch + 640
	gS = cg + -64
	np = gP + (c + 192)
cB:
	if gS == 0 {
		goto r
	}
	base.MemoryCopy(m, d, np, gS)
r:
	rO = rs + -64
	gT = nk + -64
	if 64 < uint32(gT) {
		nk = gT
		rs = rO
		goto ct
	}
	bL = gT
	rP = rO
	goto a6
cu:
	gS = 64
	np = c + 192
	goto cB
cv:
	z2 = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(T)+56)) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(T)+48)) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(T)+40)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(T))) = z9
	goto r
cw:
	base.MemoryCopy(m, T, c+192, gP)
	goto cx
a7:
	nq = gU + d
	cj = 128 - gU
	if uint32(bL) < uint32(cj) {
		goto cC
	}
	if cj != 0 {
		goto cD
	}
cE:
	s = c + 264
	yu = m.G0
	ck = yu - 640
	m.G0 = ck
	el = 0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int64)(unsafe.Add(a, uint32(d+el)))
	rR = 56
	rS = 65280
	rT = 40
	rU = 16711680
	rV = 24
	rW = 4278190080
	rX = 8
	*(*int64)(unsafe.Add(a, uint32(el+ck))) = aM<<(uint(rR)%64) | aM&rS<<(uint(rT)%64) | (aM&rU<<(uint(rV)%64) | aM&rW<<(uint(rX)%64)) | (int64(uint64(aM)>>(uint(rX)%64))&rW | int64(uint64(aM)>>(uint(rV)%64))&rU | (int64(uint64(aM)>>(uint(rT)%64))&rS | int64(uint64(aM)>>(uint(rR)%64))))
	nr = el + 8
	if nr != 128 {
		el = nr
		goto cF
	}
	gV = 0
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = gV + ck
	Ae = *(*int64)(unsafe.Add(a, uint32(cl)))
	Af = *(*int64)(unsafe.Add(a, uint32(cl+72)))
	js = *(*int64)(unsafe.Add(a, uint32(cl+112)))
	ns = 8
	jt = *(*int64)(unsafe.Add(a, uint32(cl+ns)))
	*(*int64)(unsafe.Add(a, uint32(cl+128))) = Ae + (Af + (base.I64_rotl(js, int64(45)) ^ base.I64_rotl(js, int64(3)) ^ int64(uint64(js)>>6))) + (base.I64_rotl(jt, int64(63)) ^ base.I64_rotl(jt, int64(56)) ^ int64(uint64(jt)>>7))
	nt = gV + ns
	if nt != 512 {
		gV = nt
		goto cG
	}
	rY = *(*int64)(unsafe.Add(a, uint32(s)+64))
	rZ = *(*int64)(unsafe.Add(a, uint32(s)+56))
	r0 = *(*int64)(unsafe.Add(a, uint32(s)+48))
	r1 = *(*int64)(unsafe.Add(a, uint32(s)+40))
	r2 = *(*int64)(unsafe.Add(a, uint32(s)+32))
	r3 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	r4 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	r5 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ju = r4
	jv = r1
	jw = rY
	jx = r3
	jy = rZ
	jz = r5
	jA = r0
	jB = r2
	gW = 0
	dm = ju
	bt = jv
	r6 = jw
	ft = jx
	dn = jy
	aN = jz
	fu = jA
	r7 = jB
	em = gW
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ag = *(*int64)(unsafe.Add(a, uint32(em+ck)))
	Ah = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[49])))
	r8 = Ag + (Ah + (r6 + (base.I64_rotl(bt, int64(50)) ^ base.I64_rotl(bt, int64(46)) ^ base.I64_rotl(bt, int64(23))) + ((dn^fu)&bt ^ dn)))
	r9 = r8 + (ft&(dm|aN) | aN&dm + (base.I64_rotl(aN, int64(36)) ^ base.I64_rotl(aN, int64(30)) ^ base.I64_rotl(aN, int64(25))))
	sa = r8 + r7
	nu = em + 8
	if nu != 640 {
		ju = aN
		jv = sa
		jw = dn
		jx = dm
		jy = fu
		jz = r9
		jA = bt
		jB = ft
		gW = nu
		dm = ju
		bt = jv
		r6 = jw
		ft = jx
		dn = jy
		aN = jz
		fu = jA
		r7 = jB
		em = gW
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(s)+64)) = dn + rY
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = fu + rZ
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = bt + r0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = sa + r1
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = ft + r2
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dm + r3
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aN + r4
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = r9 + r5
	m.G0 = ck + 640
	gX = bL - cj
	nv = c + 192 + cj
	goto a8
cC:
	if bL == 0 {
		goto m
	}
	base.MemoryCopy(m, nq, c+192, bL)
	goto m
cD:
	base.MemoryCopy(m, nq, c+192, cj)
	goto cE
a9:
	gY = f
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = *(*int64)(unsafe.Add(a, uint32(c)+264))
	aj = base.I32_wrap_i64(jC) & 127
	if gY&1 != 0 {
		goto cJ
	}
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = jC + O
	if aj != 0 {
		goto cK
	}
	g5 = j
	er = f
cL:
	if 128 <= uint32(er) {
		goto cM
	}
	nN = g5
	ha = er
cN:
	if ha == 0 {
		goto d
	}
	base.MemoryCopy(m, d, nN, ha)
d:
	nO = int32(uint32(gY) >> 1)
	if nO != 0 {
		gY = nO
		goto cI
	}
	I = c + 264
	ct = c + 336
	s9 = *(*int64)(unsafe.Add(a, uint32(I)))
	eu = base.I32_wrap_i64(s9) & 127
	yy = 128
	*(*uint8)(unsafe.Add(a, uint32(ct+eu))) = uint8(yy)
	nP = eu + 1
	if uint32(eu) < 112 {
		goto cO
	}
	nQ = eu ^ 127
	if nQ != 0 {
		goto cP
	}
cQ:
	m.StepsLeft = b - 1
	Fn9664(m, I, ct)
	a = m.M
	b = m.StepsLeft
	AC = *(*int64)(unsafe.Add(a, uint32(I)))
	hb = 0
	ab = AC
cR:
	nR = 120 - hb
	if nR != 0 {
		goto cS
	}
cT:
	ta = ab << 3
	*(*uint8)(unsafe.Add(a, uint32(I)+199)) = uint8(ta)
	AD = int64(uint64(ab) >> 5)
	*(*uint8)(unsafe.Add(a, uint32(I)+198)) = uint8(AD)
	AE = int64(uint64(ab) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(I)+197)) = uint8(AE)
	AF = int64(uint64(ab) >> 21)
	*(*uint8)(unsafe.Add(a, uint32(I)+196)) = uint8(AF)
	AG = int64(uint64(ab) >> 29)
	*(*uint8)(unsafe.Add(a, uint32(I)+195)) = uint8(AG)
	AH = int64(uint64(ab) >> 37)
	*(*uint8)(unsafe.Add(a, uint32(I)+194)) = uint8(AH)
	AI = int64(uint64(ab) >> 45)
	*(*uint8)(unsafe.Add(a, uint32(I)+193)) = uint8(AI)
	AJ = int64(uint64(ab) >> 53)
	*(*uint8)(unsafe.Add(a, uint32(I)+192)) = uint8(AJ)
	*(*int64)(unsafe.Add(a, uint32(I))) = ta
	m.StepsLeft = b - 1
	Fn9664(m, I, ct)
	a = m.M
	b = m.StepsLeft
	ev = 0
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = c + 192 + ev
	al = ev + (c + 272)
	AK = int64(*(*uint8)(unsafe.Add(a, uint32(al)+7)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(AK)
	AL = int64(*(*uint16)(unsafe.Add(a, uint32(al)+6)))
	*(*uint8)(unsafe.Add(a, uint32(ak+1))) = uint8(AL)
	AM = *(*int64)(unsafe.Add(a, uint32(al)))
	AN = int64(uint64(AM) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(ak+2))) = uint8(AN)
	AO = int64(*(*uint32)(unsafe.Add(a, uint32(al)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ak+3))) = uint8(AO)
	AP = *(*int64)(unsafe.Add(a, uint32(al)))
	AQ = int64(uint64(AP) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ak+4))) = uint8(AQ)
	AR = *(*int64)(unsafe.Add(a, uint32(al)))
	AS = int64(uint64(AR) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ak+5))) = uint8(AS)
	AT = *(*int64)(unsafe.Add(a, uint32(al)))
	AU = int64(uint64(AT) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ak+6))) = uint8(AU)
	AV = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*uint8)(unsafe.Add(a, uint32(ak+7))) = uint8(AV)
	nS = ev + 8
	if nS != 64 {
		ev = nS
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 0
	nT = 0
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tb = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = O + tb
	hc = base.I32_wrap_i64(tb) & 127
	if hc != 0 {
		goto cW
	}
	hf = j
	ey = f
cX:
	if 128 <= uint32(ey) {
		goto cY
	}
	n6 = hf
	hk = ey
cZ:
	if hk == 0 {
		goto o
	}
	base.MemoryCopy(m, d, n6, hk)
o:
	n7 = nT + 1
	if n7 != f {
		nT = n7
		goto cV
	}
	goto bh
cJ:
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = jC - -64
	if aj == 0 {
		goto c0
	}
	U = d + aj
	if uint32(aj) <= 63 {
		goto c1
	}
	gZ = 128 - aj
	if gZ != 0 {
		goto c2
	}
c3:
	t = c + 264
	yv = m.G0
	cm = yv - 640
	m.G0 = cm
	en = 0
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int64)(unsafe.Add(a, uint32(d+en)))
	sb = 56
	sc = 65280
	sd = 40
	se = 16711680
	sf = 24
	sg = 4278190080
	sh = 8
	*(*int64)(unsafe.Add(a, uint32(en+cm))) = aO<<(uint(sb)%64) | aO&sc<<(uint(sd)%64) | (aO&se<<(uint(sf)%64) | aO&sg<<(uint(sh)%64)) | (int64(uint64(aO)>>(uint(sh)%64))&sg | int64(uint64(aO)>>(uint(sf)%64))&se | (int64(uint64(aO)>>(uint(sd)%64))&sc | int64(uint64(aO)>>(uint(sb)%64))))
	nw = en + 8
	if nw != 128 {
		en = nw
		goto c4
	}
	g0 = 0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = g0 + cm
	Aq = *(*int64)(unsafe.Add(a, uint32(cn)))
	Ar = *(*int64)(unsafe.Add(a, uint32(cn+72)))
	jD = *(*int64)(unsafe.Add(a, uint32(cn+112)))
	nx = 8
	jE = *(*int64)(unsafe.Add(a, uint32(cn+nx)))
	*(*int64)(unsafe.Add(a, uint32(cn+128))) = Aq + (Ar + (base.I64_rotl(jD, int64(45)) ^ base.I64_rotl(jD, int64(3)) ^ int64(uint64(jD)>>6))) + (base.I64_rotl(jE, int64(63)) ^ base.I64_rotl(jE, int64(56)) ^ int64(uint64(jE)>>7))
	ny = g0 + nx
	if ny != 512 {
		g0 = ny
		goto c5
	}
	si = *(*int64)(unsafe.Add(a, uint32(t)+64))
	sj = *(*int64)(unsafe.Add(a, uint32(t)+56))
	sk = *(*int64)(unsafe.Add(a, uint32(t)+48))
	sl = *(*int64)(unsafe.Add(a, uint32(t)+40))
	sm = *(*int64)(unsafe.Add(a, uint32(t)+32))
	sn = *(*int64)(unsafe.Add(a, uint32(t)+24))
	so = *(*int64)(unsafe.Add(a, uint32(t)+16))
	sp = *(*int64)(unsafe.Add(a, uint32(t)+8))
	jF = so
	jG = sl
	jH = si
	jI = sn
	jJ = sj
	jK = sp
	jL = sk
	jM = sm
	g1 = 0
	do = jF
	bu = jG
	sq = jH
	fv = jI
	dp = jJ
	aP = jK
	fw = jL
	sr = jM
	eo = g1
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	As = *(*int64)(unsafe.Add(a, uint32(eo+cm)))
	At = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[49])))
	ss = As + (At + (sq + (base.I64_rotl(bu, int64(50)) ^ base.I64_rotl(bu, int64(46)) ^ base.I64_rotl(bu, int64(23))) + ((dp^fw)&bu ^ dp)))
	st = ss + (fv&(do|aP) | aP&do + (base.I64_rotl(aP, int64(36)) ^ base.I64_rotl(aP, int64(30)) ^ base.I64_rotl(aP, int64(25))))
	su = ss + sr
	nz = eo + 8
	if nz != 640 {
		jF = aP
		jG = su
		jH = dp
		jI = do
		jJ = fw
		jK = st
		jL = bu
		jM = fv
		g1 = nz
		do = jF
		bu = jG
		sq = jH
		fv = jI
		dp = jJ
		aP = jK
		fw = jL
		sr = jM
		eo = g1
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(t)+64)) = dp + si
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = fw + sj
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = bu + sk
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = su + sl
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = fv + sm
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = do + sn
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aP + so
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = st + sp
	m.G0 = cm + 640
	nA = c + 192 + gZ
	g2 = aj + -64
c7:
	if g2 == 0 {
		goto d
	}
	base.MemoryCopy(m, d, nA, g2)
	goto d
c0:
	nA = c + 192
	g2 = 64
	goto c7
c1:
	Ai = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(U)+56)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(U)+48)) = Aj
	Ak = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(U)+40)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = Am
	An = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(U))) = Ap
	goto d
c2:
	base.MemoryCopy(m, U, c+192, gZ)
	goto c3
cK:
	nB = d + aj
	co = 128 - aj
	if uint32(f) < uint32(co) {
		goto c8
	}
	if co != 0 {
		goto c9
	}
da:
	u = c + 264
	yw = m.G0
	cp = yw - 640
	m.G0 = cp
	ep = 0
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(d+ep)))
	sv = 56
	sw = 65280
	sx = 40
	sy = 16711680
	sz = 24
	sA = 4278190080
	sB = 8
	*(*int64)(unsafe.Add(a, uint32(ep+cp))) = aQ<<(uint(sv)%64) | aQ&sw<<(uint(sx)%64) | (aQ&sy<<(uint(sz)%64) | aQ&sA<<(uint(sB)%64)) | (int64(uint64(aQ)>>(uint(sB)%64))&sA | int64(uint64(aQ)>>(uint(sz)%64))&sy | (int64(uint64(aQ)>>(uint(sx)%64))&sw | int64(uint64(aQ)>>(uint(sv)%64))))
	nC = ep + 8
	if nC != 128 {
		ep = nC
		goto db
	}
	g3 = 0
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = g3 + cp
	Au = *(*int64)(unsafe.Add(a, uint32(cq)))
	Av = *(*int64)(unsafe.Add(a, uint32(cq+72)))
	jN = *(*int64)(unsafe.Add(a, uint32(cq+112)))
	nD = 8
	jO = *(*int64)(unsafe.Add(a, uint32(cq+nD)))
	*(*int64)(unsafe.Add(a, uint32(cq+128))) = Au + (Av + (base.I64_rotl(jN, int64(45)) ^ base.I64_rotl(jN, int64(3)) ^ int64(uint64(jN)>>6))) + (base.I64_rotl(jO, int64(63)) ^ base.I64_rotl(jO, int64(56)) ^ int64(uint64(jO)>>7))
	nE = g3 + nD
	if nE != 512 {
		g3 = nE
		goto dc
	}
	sC = *(*int64)(unsafe.Add(a, uint32(u)+64))
	sD = *(*int64)(unsafe.Add(a, uint32(u)+56))
	sE = *(*int64)(unsafe.Add(a, uint32(u)+48))
	sF = *(*int64)(unsafe.Add(a, uint32(u)+40))
	sG = *(*int64)(unsafe.Add(a, uint32(u)+32))
	sH = *(*int64)(unsafe.Add(a, uint32(u)+24))
	sI = *(*int64)(unsafe.Add(a, uint32(u)+16))
	sJ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	jP = sI
	jQ = sF
	jR = sC
	jS = sH
	jT = sD
	jU = sJ
	jV = sE
	jW = sG
	g4 = 0
	dq = jP
	bv = jQ
	sK = jR
	fx = jS
	dr = jT
	aR = jU
	fy = jV
	sL = jW
	eq = g4
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Aw = *(*int64)(unsafe.Add(a, uint32(eq+cp)))
	Ax = *(*int64)(unsafe.Add(a, uint32(eq)+uint32(_consts[49])))
	sM = Aw + (Ax + (sK + (base.I64_rotl(bv, int64(50)) ^ base.I64_rotl(bv, int64(46)) ^ base.I64_rotl(bv, int64(23))) + ((dr^fy)&bv ^ dr)))
	sN = sM + (fx&(dq|aR) | aR&dq + (base.I64_rotl(aR, int64(36)) ^ base.I64_rotl(aR, int64(30)) ^ base.I64_rotl(aR, int64(25))))
	sO = sM + sL
	nF = eq + 8
	if nF != 640 {
		jP = aR
		jQ = sO
		jR = dr
		jS = dq
		jT = fy
		jU = sN
		jV = bv
		jW = fx
		g4 = nF
		dq = jP
		bv = jQ
		sK = jR
		fx = jS
		dr = jT
		aR = jU
		fy = jV
		sL = jW
		eq = g4
		goto dd
	}
	*(*int64)(unsafe.Add(a, uint32(u)+64)) = dr + sC
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = fy + sD
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = bv + sE
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = sO + sF
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = fx + sG
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dq + sH
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aR + sI
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = sN + sJ
	m.G0 = cp + 640
	g5 = j + co
	er = f - co
	goto cL
c8:
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, nB, j, f)
	goto d
c9:
	base.MemoryCopy(m, nB, j, co)
	goto da
cM:
	g6 = g5
	nG = er
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = c + 264
	yx = m.G0
	cr = yx - 640
	m.G0 = cr
	es = 0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int64)(unsafe.Add(a, uint32(g6+es)))
	sP = 56
	sQ = 65280
	sR = 40
	sS = 16711680
	sT = 24
	sU = 4278190080
	sV = 8
	*(*int64)(unsafe.Add(a, uint32(es+cr))) = aS<<(uint(sP)%64) | aS&sQ<<(uint(sR)%64) | (aS&sS<<(uint(sT)%64) | aS&sU<<(uint(sV)%64)) | (int64(uint64(aS)>>(uint(sV)%64))&sU | int64(uint64(aS)>>(uint(sT)%64))&sS | (int64(uint64(aS)>>(uint(sR)%64))&sQ | int64(uint64(aS)>>(uint(sP)%64))))
	nH = es + 8
	if nH != 128 {
		es = nH
		goto df
	}
	g7 = 0
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = g7 + cr
	Ay = *(*int64)(unsafe.Add(a, uint32(cs)))
	Az = *(*int64)(unsafe.Add(a, uint32(cs+72)))
	jX = *(*int64)(unsafe.Add(a, uint32(cs+112)))
	nI = 8
	jY = *(*int64)(unsafe.Add(a, uint32(cs+nI)))
	*(*int64)(unsafe.Add(a, uint32(cs+128))) = Ay + (Az + (base.I64_rotl(jX, int64(45)) ^ base.I64_rotl(jX, int64(3)) ^ int64(uint64(jX)>>6))) + (base.I64_rotl(jY, int64(63)) ^ base.I64_rotl(jY, int64(56)) ^ int64(uint64(jY)>>7))
	nJ = g7 + nI
	if nJ != 512 {
		g7 = nJ
		goto dg
	}
	sW = *(*int64)(unsafe.Add(a, uint32(v)+64))
	sX = *(*int64)(unsafe.Add(a, uint32(v)+56))
	sY = *(*int64)(unsafe.Add(a, uint32(v)+48))
	sZ = *(*int64)(unsafe.Add(a, uint32(v)+40))
	s0 = *(*int64)(unsafe.Add(a, uint32(v)+32))
	s1 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	s2 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	s3 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	jZ = s2
	j0 = sZ
	j1 = sW
	j2 = s1
	j3 = sX
	j4 = s3
	j5 = sY
	j6 = s0
	g8 = 0
	ds = jZ
	bw = j0
	s4 = j1
	fz = j2
	dt = j3
	aT = j4
	fA = j5
	s5 = j6
	et = g8
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AA = *(*int64)(unsafe.Add(a, uint32(et+cr)))
	AB = *(*int64)(unsafe.Add(a, uint32(et)+uint32(_consts[49])))
	s6 = AA + (AB + (s4 + (base.I64_rotl(bw, int64(50)) ^ base.I64_rotl(bw, int64(46)) ^ base.I64_rotl(bw, int64(23))) + ((dt^fA)&bw ^ dt)))
	s7 = s6 + (fz&(ds|aT) | aT&ds + (base.I64_rotl(aT, int64(36)) ^ base.I64_rotl(aT, int64(30)) ^ base.I64_rotl(aT, int64(25))))
	s8 = s6 + s5
	nK = et + 8
	if nK != 640 {
		jZ = aT
		j0 = s8
		j1 = dt
		j2 = ds
		j3 = fA
		j4 = s7
		j5 = bw
		j6 = fz
		g8 = nK
		ds = jZ
		bw = j0
		s4 = j1
		fz = j2
		dt = j3
		aT = j4
		fA = j5
		s5 = j6
		et = g8
		goto dh
	}
	*(*int64)(unsafe.Add(a, uint32(v)+64)) = dt + sW
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = fA + sX
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = bw + sY
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = s8 + sZ
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = fz + s0
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ds + s1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aT + s2
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = s7 + s3
	m.G0 = cr + 640
	nL = 128
	nM = g6 + nL
	g9 = nG - nL
	if 127 < uint32(g9) {
		g6 = nM
		nG = g9
		goto de
	}
	nN = nM
	ha = g9
	goto cN
cO:
	hb = nP
	ab = s9
	goto cR
cP:
	base.MemoryFill(m, nP+ct, int32(0), nQ)
	goto cQ
cS:
	base.MemoryFill(m, ct+hb, int32(0), nR)
	goto cT
cW:
	nU = d + hc
	cu = 128 - hc
	if uint32(f) < uint32(cu) {
		goto di
	}
	if cu != 0 {
		goto dj
	}
dk:
	w = c + 264
	yz = m.G0
	cv = yz - 640
	m.G0 = cv
	ew = 0
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int64)(unsafe.Add(a, uint32(d+ew)))
	tc = 56
	td = 65280
	te = 40
	tf = 16711680
	tg = 24
	th = 4278190080
	ti = 8
	*(*int64)(unsafe.Add(a, uint32(ew+cv))) = aU<<(uint(tc)%64) | aU&td<<(uint(te)%64) | (aU&tf<<(uint(tg)%64) | aU&th<<(uint(ti)%64)) | (int64(uint64(aU)>>(uint(ti)%64))&th | int64(uint64(aU)>>(uint(tg)%64))&tf | (int64(uint64(aU)>>(uint(te)%64))&td | int64(uint64(aU)>>(uint(tc)%64))))
	nV = ew + 8
	if nV != 128 {
		ew = nV
		goto dl
	}
	hd = 0
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = hd + cv
	AW = *(*int64)(unsafe.Add(a, uint32(cw)))
	AX = *(*int64)(unsafe.Add(a, uint32(cw+72)))
	j7 = *(*int64)(unsafe.Add(a, uint32(cw+112)))
	nW = 8
	j8 = *(*int64)(unsafe.Add(a, uint32(cw+nW)))
	*(*int64)(unsafe.Add(a, uint32(cw+128))) = AW + (AX + (base.I64_rotl(j7, int64(45)) ^ base.I64_rotl(j7, int64(3)) ^ int64(uint64(j7)>>6))) + (base.I64_rotl(j8, int64(63)) ^ base.I64_rotl(j8, int64(56)) ^ int64(uint64(j8)>>7))
	nX = hd + nW
	if nX != 512 {
		hd = nX
		goto dm
	}
	tj = *(*int64)(unsafe.Add(a, uint32(w)+64))
	tk = *(*int64)(unsafe.Add(a, uint32(w)+56))
	tl = *(*int64)(unsafe.Add(a, uint32(w)+48))
	tm = *(*int64)(unsafe.Add(a, uint32(w)+40))
	tn = *(*int64)(unsafe.Add(a, uint32(w)+32))
	to = *(*int64)(unsafe.Add(a, uint32(w)+24))
	tp = *(*int64)(unsafe.Add(a, uint32(w)+16))
	tq = *(*int64)(unsafe.Add(a, uint32(w)+8))
	j9 = tp
	ka = tm
	kb = tj
	kc = to
	kd = tk
	ke = tq
	kf = tl
	kg = tn
	he = 0
	du = j9
	bx = ka
	tr = kb
	fB = kc
	dv = kd
	aV = ke
	fC = kf
	ts = kg
	ex = he
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AY = *(*int64)(unsafe.Add(a, uint32(ex+cv)))
	AZ = *(*int64)(unsafe.Add(a, uint32(ex)+uint32(_consts[49])))
	tt = AY + (AZ + (tr + (base.I64_rotl(bx, int64(50)) ^ base.I64_rotl(bx, int64(46)) ^ base.I64_rotl(bx, int64(23))) + ((dv^fC)&bx ^ dv)))
	tu = tt + (fB&(du|aV) | aV&du + (base.I64_rotl(aV, int64(36)) ^ base.I64_rotl(aV, int64(30)) ^ base.I64_rotl(aV, int64(25))))
	tv = tt + ts
	nY = ex + 8
	if nY != 640 {
		j9 = aV
		ka = tv
		kb = dv
		kc = du
		kd = fC
		ke = tu
		kf = bx
		kg = fB
		he = nY
		du = j9
		bx = ka
		tr = kb
		fB = kc
		dv = kd
		aV = ke
		fC = kf
		ts = kg
		ex = he
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(w)+64)) = dv + tj
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = fC + tk
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = bx + tl
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = tv + tm
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = fB + tn
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = du + to
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aV + tp
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = tu + tq
	m.G0 = cv + 640
	hf = j + cu
	ey = f - cu
	goto cX
di:
	if f == 0 {
		goto o
	}
	base.MemoryCopy(m, nU, j, f)
	goto o
dj:
	base.MemoryCopy(m, nU, j, cu)
	goto dk
cY:
	hg = hf
	nZ = ey
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = c + 264
	yA = m.G0
	cx = yA - 640
	m.G0 = cx
	ez = 0
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int64)(unsafe.Add(a, uint32(hg+ez)))
	tw = 56
	tx = 65280
	ty = 40
	tz = 16711680
	tA = 24
	tB = 4278190080
	tC = 8
	*(*int64)(unsafe.Add(a, uint32(ez+cx))) = aW<<(uint(tw)%64) | aW&tx<<(uint(ty)%64) | (aW&tz<<(uint(tA)%64) | aW&tB<<(uint(tC)%64)) | (int64(uint64(aW)>>(uint(tC)%64))&tB | int64(uint64(aW)>>(uint(tA)%64))&tz | (int64(uint64(aW)>>(uint(ty)%64))&tx | int64(uint64(aW)>>(uint(tw)%64))))
	n0 = ez + 8
	if n0 != 128 {
		ez = n0
		goto dp
	}
	hh = 0
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = hh + cx
	A0 = *(*int64)(unsafe.Add(a, uint32(cy)))
	A1 = *(*int64)(unsafe.Add(a, uint32(cy+72)))
	kh = *(*int64)(unsafe.Add(a, uint32(cy+112)))
	n1 = 8
	ki = *(*int64)(unsafe.Add(a, uint32(cy+n1)))
	*(*int64)(unsafe.Add(a, uint32(cy+128))) = A0 + (A1 + (base.I64_rotl(kh, int64(45)) ^ base.I64_rotl(kh, int64(3)) ^ int64(uint64(kh)>>6))) + (base.I64_rotl(ki, int64(63)) ^ base.I64_rotl(ki, int64(56)) ^ int64(uint64(ki)>>7))
	n2 = hh + n1
	if n2 != 512 {
		hh = n2
		goto dq
	}
	tD = *(*int64)(unsafe.Add(a, uint32(x)+64))
	tE = *(*int64)(unsafe.Add(a, uint32(x)+56))
	tF = *(*int64)(unsafe.Add(a, uint32(x)+48))
	tG = *(*int64)(unsafe.Add(a, uint32(x)+40))
	tH = *(*int64)(unsafe.Add(a, uint32(x)+32))
	tI = *(*int64)(unsafe.Add(a, uint32(x)+24))
	tJ = *(*int64)(unsafe.Add(a, uint32(x)+16))
	tK = *(*int64)(unsafe.Add(a, uint32(x)+8))
	kj = tJ
	kk = tG
	kl = tD
	km = tI
	kn = tE
	ko = tK
	kp = tF
	kq = tH
	hi = 0
	dw = kj
	by = kk
	tL = kl
	fD = km
	dx = kn
	aX = ko
	fE = kp
	tM = kq
	eA = hi
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A2 = *(*int64)(unsafe.Add(a, uint32(eA+cx)))
	A3 = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[49])))
	tN = A2 + (A3 + (tL + (base.I64_rotl(by, int64(50)) ^ base.I64_rotl(by, int64(46)) ^ base.I64_rotl(by, int64(23))) + ((dx^fE)&by ^ dx)))
	tO = tN + (fD&(dw|aX) | aX&dw + (base.I64_rotl(aX, int64(36)) ^ base.I64_rotl(aX, int64(30)) ^ base.I64_rotl(aX, int64(25))))
	tP = tN + tM
	n3 = eA + 8
	if n3 != 640 {
		kj = aX
		kk = tP
		kl = dx
		km = dw
		kn = fE
		ko = tO
		kp = by
		kq = fD
		hi = n3
		dw = kj
		by = kk
		tL = kl
		fD = km
		dx = kn
		aX = ko
		fE = kp
		tM = kq
		eA = hi
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(x)+64)) = dx + tD
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = fE + tE
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = by + tF
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = tP + tG
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = fD + tH
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dw + tI
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = aX + tJ
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = tO + tK
	m.G0 = cx + 640
	n4 = 128
	n5 = hg + n4
	hj = nZ - n4
	if 127 < uint32(hj) {
		hg = n5
		nZ = hj
		goto do
	}
	n6 = n5
	hk = hj
	goto cZ
ba:
	hl = n8
	ac = tQ
	goto bd
bb:
	base.MemoryFill(m, n8+cz, int32(0), n9)
	goto bc
be:
	base.MemoryFill(m, cz+hl, int32(0), oa)
	goto bf
bi:
	hm = od
	ad = tS
	goto bl
bj:
	base.MemoryFill(m, od+cA, int32(0), oe)
	goto bk
bm:
	base.MemoryFill(m, cA+hm, int32(0), of)
	goto bn
bq:
	oi = eF + d
	cB = 128 - eF
	if uint32(e) < uint32(cB) {
		goto ds
	}
	if cB != 0 {
		goto dt
	}
du:
	y = c + 264
	yD = m.G0
	cC = yD - 640
	m.G0 = cC
	eG = 0
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int64)(unsafe.Add(a, uint32(d+eG)))
	tV = 56
	tW = 65280
	tX = 40
	tY = 16711680
	tZ = 24
	t0 = 4278190080
	t1 = 8
	*(*int64)(unsafe.Add(a, uint32(eG+cC))) = aY<<(uint(tV)%64) | aY&tW<<(uint(tX)%64) | (aY&tY<<(uint(tZ)%64) | aY&t0<<(uint(t1)%64)) | (int64(uint64(aY)>>(uint(t1)%64))&t0 | int64(uint64(aY)>>(uint(tZ)%64))&tY | (int64(uint64(aY)>>(uint(tX)%64))&tW | int64(uint64(aY)>>(uint(tV)%64))))
	oj = eG + 8
	if oj != 128 {
		eG = oj
		goto dv
	}
	hn = 0
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = hn + cC
	BI = *(*int64)(unsafe.Add(a, uint32(cD)))
	BJ = *(*int64)(unsafe.Add(a, uint32(cD+72)))
	kr = *(*int64)(unsafe.Add(a, uint32(cD+112)))
	ok = 8
	ks = *(*int64)(unsafe.Add(a, uint32(cD+ok)))
	*(*int64)(unsafe.Add(a, uint32(cD+128))) = BI + (BJ + (base.I64_rotl(kr, int64(45)) ^ base.I64_rotl(kr, int64(3)) ^ int64(uint64(kr)>>6))) + (base.I64_rotl(ks, int64(63)) ^ base.I64_rotl(ks, int64(56)) ^ int64(uint64(ks)>>7))
	ol = hn + ok
	if ol != 512 {
		hn = ol
		goto dw
	}
	t2 = *(*int64)(unsafe.Add(a, uint32(y)+64))
	t3 = *(*int64)(unsafe.Add(a, uint32(y)+56))
	t4 = *(*int64)(unsafe.Add(a, uint32(y)+48))
	t5 = *(*int64)(unsafe.Add(a, uint32(y)+40))
	t6 = *(*int64)(unsafe.Add(a, uint32(y)+32))
	t7 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	t8 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	t9 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	kt = t8
	ku = t5
	kv = t2
	kw = t7
	kx = t3
	ky = t9
	kz = t4
	kA = t6
	ho = 0
	dy = kt
	bz = ku
	ua = kv
	fF = kw
	dz = kx
	aZ = ky
	fG = kz
	ub = kA
	eH = ho
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BK = *(*int64)(unsafe.Add(a, uint32(eH+cC)))
	BL = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[49])))
	uc = BK + (BL + (ua + (base.I64_rotl(bz, int64(50)) ^ base.I64_rotl(bz, int64(46)) ^ base.I64_rotl(bz, int64(23))) + ((dz^fG)&bz ^ dz)))
	ud = uc + (fF&(dy|aZ) | aZ&dy + (base.I64_rotl(aZ, int64(36)) ^ base.I64_rotl(aZ, int64(30)) ^ base.I64_rotl(aZ, int64(25))))
	ue = uc + ub
	om = eH + 8
	if om != 640 {
		kt = aZ
		ku = ue
		kv = dz
		kw = dy
		kx = fG
		ky = ud
		kz = bz
		kA = fF
		ho = om
		dy = kt
		bz = ku
		ua = kv
		fF = kw
		dz = kx
		aZ = ky
		fG = kz
		ub = kA
		eH = ho
		goto dx
	}
	*(*int64)(unsafe.Add(a, uint32(y)+64)) = dz + t2
	*(*int64)(unsafe.Add(a, uint32(y)+56)) = fG + t3
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = bz + t4
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = ue + t5
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = fF + t6
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dy + t7
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aZ + t8
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ud + t9
	m.G0 = cC + 640
	hp = e - cB
	on = cB + i
	goto br
ds:
	if e == 0 {
		goto n
	}
	base.MemoryCopy(m, oi, i, e)
	goto n
dt:
	base.MemoryCopy(m, oi, i, cB)
	goto du
bs:
	hr = op
	ae = uf
	goto bv
bt:
	base.MemoryFill(m, op+cE, int32(0), oq)
	goto bu
bw:
	base.MemoryFill(m, cE+hr, int32(0), or)
	goto bx
bA:
	if uint32(f) < 65 {
		goto dy
	}
	ow = f
	uh = kB
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ui = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ui - -64
	bM = base.I32_wrap_i64(ui) & 127
	if bM == 0 {
		goto dA
	}
	V = bM + d
	if uint32(bM) <= 63 {
		goto dB
	}
	ht = 128 - bM
	if ht != 0 {
		goto dC
	}
dD:
	z = c + 264
	yF = m.G0
	cG = yF - 640
	m.G0 = cG
	eK = 0
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(d+eK)))
	uj = 56
	uk = 65280
	ul = 40
	um = 16711680
	un = 24
	uo = 4278190080
	up = 8
	*(*int64)(unsafe.Add(a, uint32(eK+cG))) = a0<<(uint(uj)%64) | a0&uk<<(uint(ul)%64) | (a0&um<<(uint(un)%64) | a0&uo<<(uint(up)%64)) | (int64(uint64(a0)>>(uint(up)%64))&uo | int64(uint64(a0)>>(uint(un)%64))&um | (int64(uint64(a0)>>(uint(ul)%64))&uk | int64(uint64(a0)>>(uint(uj)%64))))
	ox = eK + 8
	if ox != 128 {
		eK = ox
		goto dE
	}
	hu = 0
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = hu + cG
	Ce = *(*int64)(unsafe.Add(a, uint32(cH)))
	Cf = *(*int64)(unsafe.Add(a, uint32(cH+72)))
	kC = *(*int64)(unsafe.Add(a, uint32(cH+112)))
	oy = 8
	kD = *(*int64)(unsafe.Add(a, uint32(cH+oy)))
	*(*int64)(unsafe.Add(a, uint32(cH+128))) = Ce + (Cf + (base.I64_rotl(kC, int64(45)) ^ base.I64_rotl(kC, int64(3)) ^ int64(uint64(kC)>>6))) + (base.I64_rotl(kD, int64(63)) ^ base.I64_rotl(kD, int64(56)) ^ int64(uint64(kD)>>7))
	oz = hu + oy
	if oz != 512 {
		hu = oz
		goto dF
	}
	uq = *(*int64)(unsafe.Add(a, uint32(z)+64))
	ur = *(*int64)(unsafe.Add(a, uint32(z)+56))
	us = *(*int64)(unsafe.Add(a, uint32(z)+48))
	ut = *(*int64)(unsafe.Add(a, uint32(z)+40))
	uu = *(*int64)(unsafe.Add(a, uint32(z)+32))
	uv = *(*int64)(unsafe.Add(a, uint32(z)+24))
	uw = *(*int64)(unsafe.Add(a, uint32(z)+16))
	ux = *(*int64)(unsafe.Add(a, uint32(z)+8))
	kE = uw
	kF = ut
	kG = uq
	kH = uv
	kI = ur
	kJ = ux
	kK = us
	kL = uu
	hv = 0
	dA = kE
	bA = kF
	uy = kG
	fH = kH
	dB = kI
	a1 = kJ
	fI = kK
	uz = kL
	eL = hv
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cg = *(*int64)(unsafe.Add(a, uint32(eL+cG)))
	Ch = *(*int64)(unsafe.Add(a, uint32(eL)+uint32(_consts[49])))
	uA = Cg + (Ch + (uy + (base.I64_rotl(bA, int64(50)) ^ base.I64_rotl(bA, int64(46)) ^ base.I64_rotl(bA, int64(23))) + ((dB^fI)&bA ^ dB)))
	uB = uA + (fH&(dA|a1) | a1&dA + (base.I64_rotl(a1, int64(36)) ^ base.I64_rotl(a1, int64(30)) ^ base.I64_rotl(a1, int64(25))))
	uC = uA + uz
	oA = eL + 8
	if oA != 640 {
		kE = a1
		kF = uC
		kG = dB
		kH = dA
		kI = fI
		kJ = uB
		kK = bA
		kL = fH
		hv = oA
		dA = kE
		bA = kF
		uy = kG
		fH = kH
		dB = kI
		a1 = kJ
		fI = kK
		uz = kL
		eL = hv
		goto dG
	}
	*(*int64)(unsafe.Add(a, uint32(z)+64)) = dB + uq
	*(*int64)(unsafe.Add(a, uint32(z)+56)) = fI + ur
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = bA + us
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = uC + ut
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = fH + uu
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dA + uv
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = a1 + uw
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = uB + ux
	m.G0 = cG + 640
	hw = bM + -64
	eM = ht + (c + 128)
dH:
	if hw == 0 {
		hx = eM
		goto s
	}
	base.MemoryCopy(m, d, eM, hw)
	hx = eM
s:
	uD = uh + -64
	W = ow + -64
	if 64 < uint32(W) {
		ow = W
		uh = uD
		goto dz
	}
	uE = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = uE + uD
	eN = base.I32_wrap_i64(uE) & 127
	if eN == 0 {
		bN = W
		eQ = hx
		hA = c + 128
		goto t
	}
	oB = eN + d
	bi = 128 - eN
	if uint32(W) < uint32(bi) {
		goto dI
	}
	if bi != 0 {
		goto dJ
	}
dK:
	A = c + 264
	yG = m.G0
	cI = yG - 640
	m.G0 = cI
	eO = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(d+eO)))
	uF = 56
	uG = 65280
	uH = 40
	uI = 16711680
	uJ = 24
	uK = 4278190080
	uL = 8
	*(*int64)(unsafe.Add(a, uint32(eO+cI))) = a2<<(uint(uF)%64) | a2&uG<<(uint(uH)%64) | (a2&uI<<(uint(uJ)%64) | a2&uK<<(uint(uL)%64)) | (int64(uint64(a2)>>(uint(uL)%64))&uK | int64(uint64(a2)>>(uint(uJ)%64))&uI | (int64(uint64(a2)>>(uint(uH)%64))&uG | int64(uint64(a2)>>(uint(uF)%64))))
	oC = eO + 8
	if oC != 128 {
		eO = oC
		goto dL
	}
	hy = 0
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = hy + cI
	Ci = *(*int64)(unsafe.Add(a, uint32(cJ)))
	Cj = *(*int64)(unsafe.Add(a, uint32(cJ+72)))
	kM = *(*int64)(unsafe.Add(a, uint32(cJ+112)))
	oD = 8
	kN = *(*int64)(unsafe.Add(a, uint32(cJ+oD)))
	*(*int64)(unsafe.Add(a, uint32(cJ+128))) = Ci + (Cj + (base.I64_rotl(kM, int64(45)) ^ base.I64_rotl(kM, int64(3)) ^ int64(uint64(kM)>>6))) + (base.I64_rotl(kN, int64(63)) ^ base.I64_rotl(kN, int64(56)) ^ int64(uint64(kN)>>7))
	oE = hy + oD
	if oE != 512 {
		hy = oE
		goto dM
	}
	uM = *(*int64)(unsafe.Add(a, uint32(A)+64))
	uN = *(*int64)(unsafe.Add(a, uint32(A)+56))
	uO = *(*int64)(unsafe.Add(a, uint32(A)+48))
	uP = *(*int64)(unsafe.Add(a, uint32(A)+40))
	uQ = *(*int64)(unsafe.Add(a, uint32(A)+32))
	uR = *(*int64)(unsafe.Add(a, uint32(A)+24))
	uS = *(*int64)(unsafe.Add(a, uint32(A)+16))
	uT = *(*int64)(unsafe.Add(a, uint32(A)+8))
	kO = uS
	kP = uP
	kQ = uM
	kR = uR
	kS = uN
	kT = uT
	kU = uO
	kV = uQ
	hz = 0
	dC = kO
	bB = kP
	uU = kQ
	fJ = kR
	dD = kS
	a3 = kT
	fK = kU
	uV = kV
	eP = hz
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ck = *(*int64)(unsafe.Add(a, uint32(eP+cI)))
	Cl = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[49])))
	uW = Ck + (Cl + (uU + (base.I64_rotl(bB, int64(50)) ^ base.I64_rotl(bB, int64(46)) ^ base.I64_rotl(bB, int64(23))) + ((dD^fK)&bB ^ dD)))
	uX = uW + (fJ&(dC|a3) | a3&dC + (base.I64_rotl(a3, int64(36)) ^ base.I64_rotl(a3, int64(30)) ^ base.I64_rotl(a3, int64(25))))
	uY = uW + uV
	oF = eP + 8
	if oF != 640 {
		kO = a3
		kP = uY
		kQ = dD
		kR = dC
		kS = fK
		kT = uX
		kU = bB
		kV = fJ
		hz = oF
		dC = kO
		bB = kP
		uU = kQ
		fJ = kR
		dD = kS
		a3 = kT
		fK = kU
		uV = kV
		eP = hz
		goto dN
	}
	*(*int64)(unsafe.Add(a, uint32(A)+64)) = dD + uM
	*(*int64)(unsafe.Add(a, uint32(A)+56)) = fK + uN
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = bB + uO
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = uY + uP
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = fJ + uQ
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dC + uR
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = a3 + uS
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = uX + uT
	m.G0 = cI + 640
	oG = 128
	bN = W + eN - oG
	eQ = bi
	hA = bi + (c + oG)
t:
	if bN == 0 {
		bO = bN
		cK = eQ
		goto e
	}
	base.MemoryCopy(m, d, hA, bN)
	bO = bN
	cK = eQ
	goto e
dy:
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = O
	bN = f
	eQ = hs
	hA = c + 128
	goto t
dA:
	hw = 64
	eM = c + 128
	goto dH
dB:
	B6 = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(V)+56)) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(V)+48)) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(V))) = Cd
	hx = bM
	goto s
dC:
	base.MemoryCopy(m, V, c+128, ht)
	goto dD
dI:
	if W == 0 {
		bO = W
		cK = bi
		goto e
	}
	base.MemoryCopy(m, oB, c+128, W)
	bO = W
	cK = bi
	goto e
dJ:
	base.MemoryCopy(m, oB, c+128, bi)
	goto dK
bB:
	hE = bO
	hF = e
	eT = c - -64
	goto bI
bC:
	if e == 0 {
		cO = cL
		bP = bj
		goto f
	}
	base.MemoryCopy(m, cL, c - -64, e)
	cO = cL
	bP = bj
	goto f
bD:
	base.MemoryCopy(m, cL, c - -64, bj)
	goto bE
bJ:
	oL = f
	vk = kB
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vl = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = vl - -64
	bQ = base.I32_wrap_i64(vl) & 127
	if bQ == 0 {
		goto dP
	}
	X = bQ + d
	if uint32(bQ) <= 63 {
		goto dQ
	}
	hG = 128 - bQ
	if hG != 0 {
		goto dR
	}
dS:
	C = c + 264
	yK = m.G0
	cP = yK - 640
	m.G0 = cP
	eU = 0
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(d+eU)))
	vm = 56
	vn = 65280
	vo = 40
	vp = 16711680
	vq = 24
	vr = 4278190080
	vs = 8
	*(*int64)(unsafe.Add(a, uint32(eU+cP))) = a6<<(uint(vm)%64) | a6&vn<<(uint(vo)%64) | (a6&vp<<(uint(vq)%64) | a6&vr<<(uint(vs)%64)) | (int64(uint64(a6)>>(uint(vs)%64))&vr | int64(uint64(a6)>>(uint(vq)%64))&vp | (int64(uint64(a6)>>(uint(vo)%64))&vn | int64(uint64(a6)>>(uint(vm)%64))))
	oM = eU + 8
	if oM != 128 {
		eU = oM
		goto dT
	}
	hH = 0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = hH + cP
	CG = *(*int64)(unsafe.Add(a, uint32(cQ)))
	CH = *(*int64)(unsafe.Add(a, uint32(cQ+72)))
	k6 = *(*int64)(unsafe.Add(a, uint32(cQ+112)))
	oN = 8
	k7 = *(*int64)(unsafe.Add(a, uint32(cQ+oN)))
	*(*int64)(unsafe.Add(a, uint32(cQ+128))) = CG + (CH + (base.I64_rotl(k6, int64(45)) ^ base.I64_rotl(k6, int64(3)) ^ int64(uint64(k6)>>6))) + (base.I64_rotl(k7, int64(63)) ^ base.I64_rotl(k7, int64(56)) ^ int64(uint64(k7)>>7))
	oO = hH + oN
	if oO != 512 {
		hH = oO
		goto dU
	}
	vt = *(*int64)(unsafe.Add(a, uint32(C)+64))
	vu = *(*int64)(unsafe.Add(a, uint32(C)+56))
	vv = *(*int64)(unsafe.Add(a, uint32(C)+48))
	vw = *(*int64)(unsafe.Add(a, uint32(C)+40))
	vx = *(*int64)(unsafe.Add(a, uint32(C)+32))
	vy = *(*int64)(unsafe.Add(a, uint32(C)+24))
	vz = *(*int64)(unsafe.Add(a, uint32(C)+16))
	vA = *(*int64)(unsafe.Add(a, uint32(C)+8))
	k8 = vz
	k9 = vw
	la = vt
	lb = vy
	lc = vu
	ld = vA
	le = vv
	lf = vx
	hI = 0
	dG = k8
	bD = k9
	vB = la
	fN = lb
	dH = lc
	a7 = ld
	fO = le
	vC = lf
	eV = hI
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CI = *(*int64)(unsafe.Add(a, uint32(eV+cP)))
	CJ = *(*int64)(unsafe.Add(a, uint32(eV)+uint32(_consts[49])))
	vD = CI + (CJ + (vB + (base.I64_rotl(bD, int64(50)) ^ base.I64_rotl(bD, int64(46)) ^ base.I64_rotl(bD, int64(23))) + ((dH^fO)&bD ^ dH)))
	vE = vD + (fN&(dG|a7) | a7&dG + (base.I64_rotl(a7, int64(36)) ^ base.I64_rotl(a7, int64(30)) ^ base.I64_rotl(a7, int64(25))))
	vF = vD + vC
	oP = eV + 8
	if oP != 640 {
		k8 = a7
		k9 = vF
		la = dH
		lb = dG
		lc = fO
		ld = vE
		le = bD
		lf = fN
		hI = oP
		dG = k8
		bD = k9
		vB = la
		fN = lb
		dH = lc
		a7 = ld
		fO = le
		vC = lf
		eV = hI
		goto dV
	}
	*(*int64)(unsafe.Add(a, uint32(C)+64)) = dH + vt
	*(*int64)(unsafe.Add(a, uint32(C)+56)) = fO + vu
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = bD + vv
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = vF + vw
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = fN + vx
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = dG + vy
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = a7 + vz
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = vE + vA
	m.G0 = cP + 640
	hJ = bQ + -64
	eW = hG + (c + 128)
dW:
	if hJ == 0 {
		hK = eW
		goto u
	}
	base.MemoryCopy(m, d, eW, hJ)
	hK = eW
u:
	vG = vk + -64
	hL = oL + -64
	if 64 < uint32(hL) {
		oL = hL
		vk = vG
		goto dO
	}
	as = hL
	oQ = hK
	vH = vG
	goto bK
dP:
	hJ = 64
	eW = c + 128
	goto dW
dQ:
	Cy = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(X)+56)) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(X)+48)) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(X))) = CF
	hK = bQ
	goto u
dR:
	base.MemoryCopy(m, X, c+128, hG)
	goto dS
bL:
	cR = hM + d
	cS = 128 - hM
	if uint32(as) < uint32(cS) {
		goto dX
	}
	if cS != 0 {
		goto dY
	}
dZ:
	D = c + 264
	yL = m.G0
	cT = yL - 640
	m.G0 = cT
	eX = 0
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(d+eX)))
	vJ = 56
	vK = 65280
	vL = 40
	vM = 16711680
	vN = 24
	vO = 4278190080
	vP = 8
	*(*int64)(unsafe.Add(a, uint32(eX+cT))) = a8<<(uint(vJ)%64) | a8&vK<<(uint(vL)%64) | (a8&vM<<(uint(vN)%64) | a8&vO<<(uint(vP)%64)) | (int64(uint64(a8)>>(uint(vP)%64))&vO | int64(uint64(a8)>>(uint(vN)%64))&vM | (int64(uint64(a8)>>(uint(vL)%64))&vK | int64(uint64(a8)>>(uint(vJ)%64))))
	oR = eX + 8
	if oR != 128 {
		eX = oR
		goto d0
	}
	hN = 0
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = hN + cT
	CK = *(*int64)(unsafe.Add(a, uint32(cU)))
	CL = *(*int64)(unsafe.Add(a, uint32(cU+72)))
	lg = *(*int64)(unsafe.Add(a, uint32(cU+112)))
	oS = 8
	lh = *(*int64)(unsafe.Add(a, uint32(cU+oS)))
	*(*int64)(unsafe.Add(a, uint32(cU+128))) = CK + (CL + (base.I64_rotl(lg, int64(45)) ^ base.I64_rotl(lg, int64(3)) ^ int64(uint64(lg)>>6))) + (base.I64_rotl(lh, int64(63)) ^ base.I64_rotl(lh, int64(56)) ^ int64(uint64(lh)>>7))
	oT = hN + oS
	if oT != 512 {
		hN = oT
		goto d1
	}
	vQ = *(*int64)(unsafe.Add(a, uint32(D)+64))
	vR = *(*int64)(unsafe.Add(a, uint32(D)+56))
	vS = *(*int64)(unsafe.Add(a, uint32(D)+48))
	vT = *(*int64)(unsafe.Add(a, uint32(D)+40))
	vU = *(*int64)(unsafe.Add(a, uint32(D)+32))
	vV = *(*int64)(unsafe.Add(a, uint32(D)+24))
	vW = *(*int64)(unsafe.Add(a, uint32(D)+16))
	vX = *(*int64)(unsafe.Add(a, uint32(D)+8))
	li = vW
	lj = vT
	lk = vQ
	ll = vV
	lm = vR
	ln = vX
	lo = vS
	lp = vU
	hO = 0
	dI = li
	bE = lj
	vY = lk
	fP = ll
	dJ = lm
	a9 = ln
	fQ = lo
	vZ = lp
	eY = hO
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CM = *(*int64)(unsafe.Add(a, uint32(eY+cT)))
	CN = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[49])))
	v0 = CM + (CN + (vY + (base.I64_rotl(bE, int64(50)) ^ base.I64_rotl(bE, int64(46)) ^ base.I64_rotl(bE, int64(23))) + ((dJ^fQ)&bE ^ dJ)))
	v1 = v0 + (fP&(dI|a9) | a9&dI + (base.I64_rotl(a9, int64(36)) ^ base.I64_rotl(a9, int64(30)) ^ base.I64_rotl(a9, int64(25))))
	v2 = v0 + vZ
	oU = eY + 8
	if oU != 640 {
		li = a9
		lj = v2
		lk = dJ
		ll = dI
		lm = fQ
		ln = v1
		lo = bE
		lp = fP
		hO = oU
		dI = li
		bE = lj
		vY = lk
		fP = ll
		dJ = lm
		a9 = ln
		fQ = lo
		vZ = lp
		eY = hO
		goto d2
	}
	*(*int64)(unsafe.Add(a, uint32(D)+64)) = dJ + vQ
	*(*int64)(unsafe.Add(a, uint32(D)+56)) = fQ + vR
	*(*int64)(unsafe.Add(a, uint32(D)+48)) = bE + vS
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = v2 + vT
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = fP + vU
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = dI + vV
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = a9 + vW
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = v1 + vX
	m.G0 = cT + 640
	cV = as - cS
	hP = cR
	oV = c + 128 + cS
	goto bM
dX:
	if as == 0 {
		bR = as
		cW = cR
		goto g
	}
	base.MemoryCopy(m, cR, c+128, as)
	bR = as
	cW = cR
	goto g
dY:
	base.MemoryCopy(m, cR, c+128, cS)
	goto dZ
bN:
	v3 = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = v3 - -64
	bS = base.I32_wrap_i64(v3) & 127
	if bS == 0 {
		goto d3
	}
	Q = bS + d
	if uint32(bS) <= 63 {
		goto d4
	}
	eZ = 128 - bS
	if eZ != 0 {
		goto d5
	}
d6:
	E = c + 264
	yM = m.G0
	cX = yM - 640
	m.G0 = cX
	e0 = 0
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int64)(unsafe.Add(a, uint32(d+e0)))
	v4 = 56
	v5 = 65280
	v6 = 40
	v7 = 16711680
	v8 = 24
	v9 = 4278190080
	wa = 8
	*(*int64)(unsafe.Add(a, uint32(e0+cX))) = ba<<(uint(v4)%64) | ba&v5<<(uint(v6)%64) | (ba&v7<<(uint(v8)%64) | ba&v9<<(uint(wa)%64)) | (int64(uint64(ba)>>(uint(wa)%64))&v9 | int64(uint64(ba)>>(uint(v8)%64))&v7 | (int64(uint64(ba)>>(uint(v6)%64))&v5 | int64(uint64(ba)>>(uint(v4)%64))))
	oW = e0 + 8
	if oW != 128 {
		e0 = oW
		goto d7
	}
	hQ = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = hQ + cX
	CW = *(*int64)(unsafe.Add(a, uint32(cY)))
	CX = *(*int64)(unsafe.Add(a, uint32(cY+72)))
	lq = *(*int64)(unsafe.Add(a, uint32(cY+112)))
	oX = 8
	lr = *(*int64)(unsafe.Add(a, uint32(cY+oX)))
	*(*int64)(unsafe.Add(a, uint32(cY+128))) = CW + (CX + (base.I64_rotl(lq, int64(45)) ^ base.I64_rotl(lq, int64(3)) ^ int64(uint64(lq)>>6))) + (base.I64_rotl(lr, int64(63)) ^ base.I64_rotl(lr, int64(56)) ^ int64(uint64(lr)>>7))
	oY = hQ + oX
	if oY != 512 {
		hQ = oY
		goto d8
	}
	wb = *(*int64)(unsafe.Add(a, uint32(E)+64))
	wc = *(*int64)(unsafe.Add(a, uint32(E)+56))
	wd = *(*int64)(unsafe.Add(a, uint32(E)+48))
	we = *(*int64)(unsafe.Add(a, uint32(E)+40))
	wf = *(*int64)(unsafe.Add(a, uint32(E)+32))
	wg = *(*int64)(unsafe.Add(a, uint32(E)+24))
	wh = *(*int64)(unsafe.Add(a, uint32(E)+16))
	wi = *(*int64)(unsafe.Add(a, uint32(E)+8))
	ls = wh
	lt = we
	lu = wb
	lv = wg
	lw = wc
	lx = wi
	ly = wd
	lz = wf
	hR = 0
	dK = ls
	bF = lt
	wj = lu
	fR = lv
	dL = lw
	bb = lx
	fS = ly
	wk = lz
	e1 = hR
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CY = *(*int64)(unsafe.Add(a, uint32(e1+cX)))
	CZ = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[49])))
	wl = CY + (CZ + (wj + (base.I64_rotl(bF, int64(50)) ^ base.I64_rotl(bF, int64(46)) ^ base.I64_rotl(bF, int64(23))) + ((dL^fS)&bF ^ dL)))
	wm = wl + (fR&(dK|bb) | bb&dK + (base.I64_rotl(bb, int64(36)) ^ base.I64_rotl(bb, int64(30)) ^ base.I64_rotl(bb, int64(25))))
	wn = wl + wk
	oZ = e1 + 8
	if oZ != 640 {
		ls = bb
		lt = wn
		lu = dL
		lv = dK
		lw = fS
		lx = wm
		ly = bF
		lz = fR
		hR = oZ
		dK = ls
		bF = lt
		wj = lu
		fR = lv
		dL = lw
		bb = lx
		fS = ly
		wk = lz
		e1 = hR
		goto d9
	}
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = dL + wb
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = fS + wc
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = bF + wd
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = wn + we
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = fR + wf
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = dK + wg
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = bb + wh
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = wm + wi
	m.G0 = cX + 640
	hS = eZ
	cZ = bS + -64
	e2 = c + 192 + eZ
ea:
	if cZ == 0 {
		au = hS
		bl = cZ
		av = e2
		goto c
	}
	base.MemoryCopy(m, d, e2, cZ)
	au = hS
	bl = cZ
	av = e2
	goto c
d3:
	hS = bR
	cZ = 64
	e2 = c + 192
	goto ea
d4:
	CO = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(Q)+56)) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = CU
	CV = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(Q))) = CV
	au = bR
	bl = Q
	av = bS
	goto c
d5:
	base.MemoryCopy(m, Q, c+192, eZ)
	goto d6
bO:
	o0 = f
	wo = kB
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wp = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = wp - -64
	bT = base.I32_wrap_i64(wp) & 127
	if bT == 0 {
		goto ec
	}
	Y = bT + d
	if uint32(bT) <= 63 {
		goto ed
	}
	hT = 128 - bT
	if hT != 0 {
		goto ee
	}
ef:
	F = c + 264
	yN = m.G0
	c0 = yN - 640
	m.G0 = c0
	e3 = 0
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int64)(unsafe.Add(a, uint32(d+e3)))
	wq = 56
	wr = 65280
	ws = 40
	wt = 16711680
	wu = 24
	wv = 4278190080
	ww = 8
	*(*int64)(unsafe.Add(a, uint32(e3+c0))) = bc<<(uint(wq)%64) | bc&wr<<(uint(ws)%64) | (bc&wt<<(uint(wu)%64) | bc&wv<<(uint(ww)%64)) | (int64(uint64(bc)>>(uint(ww)%64))&wv | int64(uint64(bc)>>(uint(wu)%64))&wt | (int64(uint64(bc)>>(uint(ws)%64))&wr | int64(uint64(bc)>>(uint(wq)%64))))
	o1 = e3 + 8
	if o1 != 128 {
		e3 = o1
		goto eg
	}
	hU = 0
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = hU + c0
	C8 = *(*int64)(unsafe.Add(a, uint32(c1)))
	C9 = *(*int64)(unsafe.Add(a, uint32(c1+72)))
	lA = *(*int64)(unsafe.Add(a, uint32(c1+112)))
	o2 = 8
	lB = *(*int64)(unsafe.Add(a, uint32(c1+o2)))
	*(*int64)(unsafe.Add(a, uint32(c1+128))) = C8 + (C9 + (base.I64_rotl(lA, int64(45)) ^ base.I64_rotl(lA, int64(3)) ^ int64(uint64(lA)>>6))) + (base.I64_rotl(lB, int64(63)) ^ base.I64_rotl(lB, int64(56)) ^ int64(uint64(lB)>>7))
	o3 = hU + o2
	if o3 != 512 {
		hU = o3
		goto eh
	}
	wx = *(*int64)(unsafe.Add(a, uint32(F)+64))
	wy = *(*int64)(unsafe.Add(a, uint32(F)+56))
	wz = *(*int64)(unsafe.Add(a, uint32(F)+48))
	wA = *(*int64)(unsafe.Add(a, uint32(F)+40))
	wB = *(*int64)(unsafe.Add(a, uint32(F)+32))
	wC = *(*int64)(unsafe.Add(a, uint32(F)+24))
	wD = *(*int64)(unsafe.Add(a, uint32(F)+16))
	wE = *(*int64)(unsafe.Add(a, uint32(F)+8))
	lC = wD
	lD = wA
	lE = wx
	lF = wC
	lG = wy
	lH = wE
	lI = wz
	lJ = wB
	hV = 0
	dM = lC
	bG = lD
	wF = lE
	fT = lF
	dN = lG
	bd = lH
	fU = lI
	wG = lJ
	e4 = hV
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Da = *(*int64)(unsafe.Add(a, uint32(e4+c0)))
	Db = *(*int64)(unsafe.Add(a, uint32(e4)+uint32(_consts[49])))
	wH = Da + (Db + (wF + (base.I64_rotl(bG, int64(50)) ^ base.I64_rotl(bG, int64(46)) ^ base.I64_rotl(bG, int64(23))) + ((dN^fU)&bG ^ dN)))
	wI = wH + (fT&(dM|bd) | bd&dM + (base.I64_rotl(bd, int64(36)) ^ base.I64_rotl(bd, int64(30)) ^ base.I64_rotl(bd, int64(25))))
	wJ = wH + wG
	o4 = e4 + 8
	if o4 != 640 {
		lC = bd
		lD = wJ
		lE = dN
		lF = dM
		lG = fU
		lH = wI
		lI = bG
		lJ = fT
		hV = o4
		dM = lC
		bG = lD
		wF = lE
		fT = lF
		dN = lG
		bd = lH
		fU = lI
		wG = lJ
		e4 = hV
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(F)+64)) = dN + wx
	*(*int64)(unsafe.Add(a, uint32(F)+56)) = fU + wy
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = bG + wz
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = wJ + wA
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = fT + wB
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dM + wC
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bd + wD
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = wI + wE
	m.G0 = c0 + 640
	hW = bT + -64
	e5 = hT + (c + 128)
ej:
	if hW == 0 {
		hX = e5
		goto v
	}
	base.MemoryCopy(m, d, e5, hW)
	hX = e5
v:
	wK = wo + -64
	hY = o0 + -64
	if 64 < uint32(hY) {
		o0 = hY
		wo = wK
		goto eb
	}
	at = hY
	o5 = hX
	wL = wK
	goto bP
ec:
	hW = 64
	e5 = c + 128
	goto ej
ed:
	C0 = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(Y)+56)) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(Y)+48)) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(Y)+40)) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(Y))) = C7
	hX = bT
	goto v
ee:
	base.MemoryCopy(m, Y, c+128, hT)
	goto ef
bQ:
	c2 = hZ + d
	bk = 128 - hZ
	if uint32(at) < uint32(bk) {
		goto ek
	}
	if bk != 0 {
		goto el
	}
em:
	G = c + 264
	yO = m.G0
	c3 = yO - 640
	m.G0 = c3
	e6 = 0
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int64)(unsafe.Add(a, uint32(d+e6)))
	wN = 56
	wO = 65280
	wP = 40
	wQ = 16711680
	wR = 24
	wS = 4278190080
	wT = 8
	*(*int64)(unsafe.Add(a, uint32(e6+c3))) = be<<(uint(wN)%64) | be&wO<<(uint(wP)%64) | (be&wQ<<(uint(wR)%64) | be&wS<<(uint(wT)%64)) | (int64(uint64(be)>>(uint(wT)%64))&wS | int64(uint64(be)>>(uint(wR)%64))&wQ | (int64(uint64(be)>>(uint(wP)%64))&wO | int64(uint64(be)>>(uint(wN)%64))))
	o6 = e6 + 8
	if o6 != 128 {
		e6 = o6
		goto en
	}
	h0 = 0
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = h0 + c3
	Dc = *(*int64)(unsafe.Add(a, uint32(c4)))
	Dd = *(*int64)(unsafe.Add(a, uint32(c4+72)))
	lK = *(*int64)(unsafe.Add(a, uint32(c4+112)))
	o7 = 8
	lL = *(*int64)(unsafe.Add(a, uint32(c4+o7)))
	*(*int64)(unsafe.Add(a, uint32(c4+128))) = Dc + (Dd + (base.I64_rotl(lK, int64(45)) ^ base.I64_rotl(lK, int64(3)) ^ int64(uint64(lK)>>6))) + (base.I64_rotl(lL, int64(63)) ^ base.I64_rotl(lL, int64(56)) ^ int64(uint64(lL)>>7))
	o8 = h0 + o7
	if o8 != 512 {
		h0 = o8
		goto eo
	}
	wU = *(*int64)(unsafe.Add(a, uint32(G)+64))
	wV = *(*int64)(unsafe.Add(a, uint32(G)+56))
	wW = *(*int64)(unsafe.Add(a, uint32(G)+48))
	wX = *(*int64)(unsafe.Add(a, uint32(G)+40))
	wY = *(*int64)(unsafe.Add(a, uint32(G)+32))
	wZ = *(*int64)(unsafe.Add(a, uint32(G)+24))
	w0 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	w1 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	lM = w0
	lN = wX
	lO = wU
	lP = wZ
	lQ = wV
	lR = w1
	lS = wW
	lT = wY
	h1 = 0
	dO = lM
	bH = lN
	w2 = lO
	fV = lP
	dP = lQ
	bf = lR
	fW = lS
	w3 = lT
	e7 = h1
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	De = *(*int64)(unsafe.Add(a, uint32(e7+c3)))
	Df = *(*int64)(unsafe.Add(a, uint32(e7)+uint32(_consts[49])))
	w4 = De + (Df + (w2 + (base.I64_rotl(bH, int64(50)) ^ base.I64_rotl(bH, int64(46)) ^ base.I64_rotl(bH, int64(23))) + ((dP^fW)&bH ^ dP)))
	w5 = w4 + (fV&(dO|bf) | bf&dO + (base.I64_rotl(bf, int64(36)) ^ base.I64_rotl(bf, int64(30)) ^ base.I64_rotl(bf, int64(25))))
	w6 = w4 + w3
	o9 = e7 + 8
	if o9 != 640 {
		lM = bf
		lN = w6
		lO = dP
		lP = dO
		lQ = fW
		lR = w5
		lS = bH
		lT = fV
		h1 = o9
		dO = lM
		bH = lN
		w2 = lO
		fV = lP
		dP = lQ
		bf = lR
		fW = lS
		w3 = lT
		e7 = h1
		goto ep
	}
	*(*int64)(unsafe.Add(a, uint32(G)+64)) = dP + wU
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = fW + wV
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = bH + wW
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = w6 + wX
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = fV + wY
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = dO + wZ
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bf + w0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = w5 + w1
	m.G0 = c3 + 640
	c5 = at - bk
	h2 = c2
	e8 = c + 128 + bk
	goto bR
ek:
	if at == 0 {
		au = at
		bl = bk
		av = c2
		goto c
	}
	base.MemoryCopy(m, c2, c+128, at)
	au = at
	bl = bk
	av = c2
	goto c
el:
	base.MemoryCopy(m, c2, c+128, bk)
	goto em
bS:
	h3 = pa
	af = w7
	goto bV
bT:
	base.MemoryFill(m, pa+c6, int32(0), pb)
	goto bU
bW:
	base.MemoryFill(m, c6+h3, int32(0), pc)
	goto bX
P:
	m.StepsLeft = b - 1
	yR = Fn9720(m, bI, 16977434, c)
	a = m.M
	b = m.StepsLeft
	yS = m.G1
	if yS == 1 {
		h8 = pf
		h9 = pg
		ia = ph
		ib = fb
		ic = i
		id = f5
		ie = 2
		goto h
	}
	pi = yR
	goto Q
R:
	c7 = fb
	h4 = pi
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = bI + h4
	pj = 3
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[50]))))
	h5 = c + 192
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(yU+h5))))
	pl = 2
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(pk)>>(uint(pl)%32)))+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(fc+pj))) = uint8(yV)
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[52]))))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(yW+h5))))
	h6 = 63
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(pm&h6)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(fc))) = uint8(yX)
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[49]))))
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(yY+h5))))
	pn = yZ << 8
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(pn|pk<<16)>>12)&h6)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(fc+pl))) = uint8(y0)
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(pm|pn)>>6)&h6)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(fc+1))) = uint8(y1)
	po = h4 + 4
	pp = c7 + pj
	if pp != 0 {
		c7 = pp
		h4 = po
		goto eq
	}
	h7 = bI + po
	y2 = 0
	*(*uint8)(unsafe.Add(a, uint32(h7+2))) = uint8(y2)
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+255)))
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(pq)>>6))+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(h7+1))) = uint8(y3)
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(pq&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(h7))) = uint8(y4)
	pr = bI
	goto S
T:
	m.G0 = c + 464
	m.StepsLeft = b
	return g
}
