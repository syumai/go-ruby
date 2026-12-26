package p27

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p17"
	"unsafe"
)

func Fn93(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cE, kd, ke, kf, kg, kh, fW, ki, kj, l, cF, kk, kl, km, kn, ko int32
	var kp, kq, c, kr, ks, kt, ku, kv, fX, aq, kw, kx, ky, kz, kA, ar int32
	var kB, kC, kD, kE, w, fY, fZ, f0, kF, kG, kH, kI, kJ, kK, kL, cG int32
	var kM, kN, o, kO, cH, cI, cJ, kP, f1, f2, kQ, kR, as, kS, cK, kT int32
	var kU, f3, kV, f4, f5, kW, kX, kY, kZ, k0, k1, at, k2, k3, k4, f6 int32
	var k5, cL, k6, k7, f7, k8, x, k9, la, lb, lc, au, ld, le, lf, g int32
	var lg, av, lh, li, lj, lk, ll, aw, lm, ln, lo, lp, ax, f8, f9, ga int32
	var lq, lr, ls, lt, lu, lv, lw, cM, lx, ly, cN, gb, lz, lA, ay, y int32
	var cO, lB, gc, lC, lD, p, lE, gd, lF, ge, lG, lH, lI, gf, lJ, gg int32
	var gh, lK, lL, lM, lN, lO, lP, az, lQ, lR, lS, lT, lU, lV, lW, lX int32
	var lY, lZ, l0, l1, aA, l2, l3, l4, l5, l6, l7, l8, cP, l9, gi, ma int32
	var mb, aB, mc, md, gj, me, gk, mf, gl, gm, mg, mh, mi, mj, mk, gn int32
	var ml, mm, mn, mo, mp, gp, mq, z, mr, ms, aC, mt, mu, mv, mw, mx int32
	var aD, my, mz, mA, mB, aE, gq, gr, gs, mC, mD, mE, mF, mG, mH, mI int32
	var cQ, mJ, mK, cR, gt, mL, mM, aF, A, cS, mN, gu, mO, mP, q, mQ int32
	var gv, mR, gw, mS, mT, mU, gx, mV, gy, gz, mW, mX, mY, mZ, m0, m1 int32
	var aG, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, aH, ne, nf int32
	var ng, nh, ni, nj, nk, cT, nl, gA, nm, nn, aI, no, np, gB, nq, gC int32
	var nr, gD, gE, ns, nt, nu, nv, nw, gF, nx, ny, nz, nA, nB, gG, nC int32
	var cU, nD, nE, aJ, nF, nG, nH, nI, nJ, nK, cV, nL, nM, nN, cW, aK int32
	var B, nO, nP, nQ, nR, nS, nT, nU, aL, nV, gH, nW, nX, aM, nY, nZ int32
	var gI, n0, aN, n1, n2, n3, cX, cY, cZ, n4, n5, n6, n7, n8, n9, c0 int32
	var oa, ob, oc, gJ, od, C, oe, of, gK, og, oh, oi, oj, ok, ol, om int32
	var n, on, oo, op, oq, or, os, ot, c1, ou, gL, ov, gM, ow, gN, ox int32
	var oy, oz, oA, c2, oB, gO, oC, oD, gP, gQ, oE, oF, oG, oH, oI, gR int32
	var oJ, oK, oL, oM, oN, oO, oP, oQ, aO, oR, oS, oT, oU, oV, oW, aP int32
	var oX, oY, oZ, o0, aQ, D, c3, c4, o1, o2, o3, o4, o5, o6, o7, aR int32
	var o8, gS, o9, pa, aS, pb, pc, gT, pd, c5, pe, gU, pf, c6, c7, c8 int32
	var pg, ph, pi, pj, pk, pl, aT, pm, pn, po, pp, pq, pr, aU, ps, pt int32
	var pu, pv, aV, pw, gV, px, py, pz, pA, pB, c9, pC, pD, pE, da, aW int32
	var E, pF, pG, pH, pI, pJ, pK, pL, aX, pM, gW, pN, pO, aY, pP, pQ int32
	var gX, pR, db, pS, pT, dc, dd, de, pU, pV, pW, pX, pY, pZ, df, p0 int32
	var p1, p2, p3, p4, p5, aZ, p6, p7, p8, p9, qa, qb, a0, qc, qd, qe int32
	var qf, dg, a1, dh, di, qg, qh, qi, qj, qk, ql, qm, dj, qn, gY, qo int32
	var qp, dk, qq, gZ, qr, g0, g1, qs, qt, qu, qv, qw, qx, a2, qy, qz int32
	var qA, qB, qC, qD, a3, qE, g2, qF, qG, qH, a4, qI, qJ, qK, qL, a5 int32
	var qM, g3, qN, qO, qP, a6, qQ, qR, qS, qT, a7, qU, g4, qV, qW, qX int32
	var a8, qY, qZ, q0, q1, a9, q2, g5, q3, q4, q5, ba, q6, q7, q8, q9 int32
	var bb, ra, g6, rb, rc, rd, bc, re, rf, rg, rh, bd, ri, g7, rj, rk int32
	var rl, be, rm, rn, ro, rp, bf, rq, g8, rr, rs, rt, bg, ru, rv, rw int32
	var rx, bh, ry, rz, rA, rB, bi, rC, g9, rD, rE, rF, bj, rG, rH, rI int32
	var rJ, rK, rL, dl, rM, rN, rO, dm, bk, F, rP, rQ, rR, rS, rT, rU int32
	var rV, bl, rW, ha, rX, rY, bm, rZ, r0, hb, r1, dn, r2, r3, do, dp int32
	var dq, r4, r5, r6, r7, r8, r9, dr, sa, sb, sc, sd, se, sf, bn, sg int32
	var sh, si, sj, sk, sl, ds, sm, sn, so, dt, bo, G, sp, sq, sr, ss int32
	var st, su, sv, bp, sw, hc, sx, sy, bq, sz, sA, hd, sB, du, sC, sD int32
	var dv, dw, dx, sE, sF, sG, sH, sI, sJ, dy, sK, sL, sM, sN, sO, sP int32
	var br, sQ, sR, sS, sT, sU, sV, dz, sW, sX, sY, dA, bs, H, sZ, s0 int32
	var s1, s2, s3, s4, s5, bt, s6, he, s7, s8, bu, s9, ta, hf, tb, dB int32
	var tc, td, dC, dD, dE, te, tf, tg, th, ti, tj, dF, tk, tl, tm, tn int32
	var to, tp, bv, tq, tr, ts, tt, bw, tu, tv, tw, tx, bx, ty, hg, tz int32
	var tA, tB, by, tC, tD, tE, tF, bz, tG, tH, tI, tJ, bA, tK, hh, tL int32
	var tM, tN, bB, tO, tP, tQ, tR, bC, tS, hi, tT, tU, tV, bD, tW, tX int32
	var tY, tZ, bE, t0, hj, t1, t2, t3, bF, t4, t5, t6, t7, bG, t8, hk int32
	var t9, ua, ub, bH, uc, hl, ud, ue, uf, ug, uh, bI, ui, uj, uk, ul int32
	var dG, bJ, dH, dI, um, un, uo, up, uq, ur, us, dJ, ut, hm, uu, uv int32
	var dK, uw, hn, ux, ho, hp, uy, uz, uA, uB, uC, uD, bK, uE, uF, uG int32
	var uH, uI, uJ, r, uK, uL, uM, uN, uO, uP, bL, uQ, uR, uS, uT, bM int32
	var I, dL, dM, uU, uV, uW, uX, uY, uZ, u0, bN, u1, hq, u2, u3, bO int32
	var u4, u5, hr, u6, dN, u7, hs, u8, dO, dP, dQ, u9, va, vb, vc, vd int32
	var ve, bP, vf, vg, vh, vi, vj, vk, vl, i, vm, vn, vo, J, vp, vq int32
	var vr, vs, vt, K, vu, vv, vw, vx, vy, L, vz, vA, vB, vC, vD, N int32
	var vE, vF, vG, vH, vI, O, vJ, vK, vL, vM, vN, j, vO, vP, vQ, vR int32
	var vS, vT, bQ, vU, vV, vW, vX, bR, P, dR, dS, vY, vZ, v0, v1, v2 int32
	var v3, v4, bS, v5, ht, v6, v7, bT, v8, v9, hu, wa, dT, wb, hv, wc int32
	var dU, dV, dW, wd, we, wf, wg, wh, wi, bU, wj, wk, wl, wm, wn, wo int32
	var wp, wq, wr, ws, wt, wu, wv, s, ww, wx, hw, wy, wz, wA, wB, Q int32
	var wC, wD, wE, wF, wG, k, wH, wI, wJ, wK, wL, t, wM, wN, wO, bV int32
	var wP, wQ, wR, wS, wT, bW, wU, wV, wW, wX, bX, hx, hy, hz, wY, wZ int32
	var w0, w1, w2, w3, w4, dX, w5, w6, dY, hA, w7, w8, bY, R, dZ, w9 int32
	var hB, xa, xb, u, xc, hC, xd, hD, xe, xf, xg, hE, xh, hF, hG, xi int32
	var xj, xk, xl, xm, xn, bZ, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx int32
	var xy, xz, b0, xA, xB, xC, xD, xE, xF, xG, d0, xH, hH, xI, xJ, b1 int32
	var xK, xL, hI, xM, hJ, xN, hK, hL, xO, xP, xQ, xR, xS, hM, xT, xU int32
	var xV, xW, xX, hN, xY, S, xZ, d1, x0, x1, x2, x3, x4, d2, x5, x6 int32
	var x7, T, hO, hP, x8, x9, ya, yb, yc, yd, ye, hQ, yf, yg, yh, d3 int32
	var d4, yi, hR, yj, yk, hS, yl, ym, yn, yo, yp, yq, yr, d5, ys, yt int32
	var yu, hT, yv, h, yw, yx, yy, yz, yA, yB, hU, yC, yD, b2, d6, yE int32
	var yF, yG, yH, yI, yJ, yK, yL, hV, d7, hW, yM, yN, hX, yO, yP, yQ int32
	var yR, yS, yT, yU, hY, yV, yW, yX, hZ, yY, b3, yZ, y0, d8, y1, y2 int32
	var y3, y4, y5, d9, y6, y7, y8, U, h0, h1, y9, za, zb, zc, zd, ze int32
	var zf, h2, zg, zh, zi, ea, eb, zj, h3, zk, zl, h4, zm, zn, zo, zp int32
	var zq, zr, zs, ec, zt, zu, zv, h5, zw, b4, zx, zy, ed, zz, zA, zB int32
	var zC, zD, ee, zE, zF, zG, V, h6, h7, zH, zI, zJ, zK, zL, zM, zN int32
	var h8, zO, zP, zQ, ef, eg, zR, h9, zS, zT, ia, zU, zV, zW, zX, zY int32
	var zZ, z0, eh, z1, z2, z3, ib, z4, b5, z5, z6, ei, z7, z8, z9, Aa int32
	var Ab, ej, Ac, Ad, Ae, W, ic, id, Af, Ag, Ah, Ai, Aj, Ak, Al, ie int32
	var Am, An, Ao, ek, el, Ap, ig, Aq, Ar, ih, As, At, Au, Av, Aw, Ax int32
	var Ay, em, Az, AA, AB, ii, AC, b6, AD, AE, en, AF, AG, AH, AI, AJ int32
	var eo, AK, AL, AM, X, ij, ik, AN, AO, AP, AQ, AR, AS, AT, il, AU int32
	var AV, AW, ep, eq, AX, im, AY, AZ, in, A0, A1, A2, A3, A4, A5, A6 int32
	var er, A7, A8, A9, io, Ba, b7, Bb, Bc, es, Bd, Be, Bf, Bg, Bh, et int32
	var Bi, Bj, Bk, Y, ip, iq, Bl, Bm, Bn, Bo, Bp, Bq, Br, ir, Bs, Bt int32
	var Bu, eu, ev, Bv, is, Bw, Bx, it, By, Bz, BA, BB, BC, BD, BE, ew int32
	var BF, BG, BH, iu, BI, b8, BJ, BK, ex, BL, BM, BN, BO, BP, ey, BQ int32
	var BR, BS, Z, iv, iw, BT, BU, BV, BW, BX, BY, BZ, ix, B0, B1, B2 int32
	var ez, eA, B3, iy, B4, B5, iz, B6, B7, B8, B9, Ca, Cb, Cc, eB, Cd int32
	var Ce, Cf, iA, Cg, b9, Ch, Ci, eC, Cj, Ck, Cl, Cm, Cn, eD, Co, Cp int32
	var Cq, aa, iB, iC, Cr, Cs, Ct, Cu, Cv, Cw, Cx, iD, Cy, Cz, CA, eE int32
	var eF, CB, iE, CC, CD, iF, CE, CF, CG, CH, CI, CJ, CK, eG, CL, CM int32
	var CN, iG, CO, ca, CP, CQ, eH, CR, CS, CT, CU, CV, eI, CW, CX, CY int32
	var ab, iH, iI, CZ, C0, C1, C2, C3, C4, C5, iJ, C6, C7, C8, eJ, eK int32
	var C9, iK, Da, Db, iL, Dc, Dd, De, Df, Dg, Dh, Di, eL, Dj, Dk, Dl int32
	var iM, Dm, cb, Dn, Do, eM, Dp, Dq, Dr, Ds, Dt, eN, Du, Dv, Dw, ac int32
	var iN, iO, Dx, Dy, Dz, DA, DB, DC, DD, iP, DE, DF, DG, eO, eP, DH int32
	var iQ, DI, DJ, iR, DK, DL, DM, DN, DO, DP, DQ, eQ, DR, DS, DT, iS int32
	var DU, cc, DV, DW, DX, cd, DY, DZ, eR, D0, D1, D2, D3, D4, eS, D5 int32
	var D6, D7, ad, iT, iU, D8, D9, Ea, Eb, Ec, Ed, Ee, iV, Ef, Eg, Eh int32
	var eT, eU, Ei, iW, Ej, Ek, iX, El, Em, En, Eo, Ep, Eq, Er, eV, Es int32
	var Et, Eu, iY, Ev, ce, Ew, Ex, Ey, cf, Ez, EA, eW, EB, EC, ED, EE int32
	var EF, eX, EG, EH, EI, ae, iZ, i0, EJ, EK, EL, EM, EN, EO, EP, i1 int32
	var EQ, ER, ES, eY, eZ, ET, i2, EU, EV, i3, EW, EX, EY, EZ, E0, E1 int32
	var E2, e0, E3, E4, E5, i4, E6, cg, E7, E8, E9, ch, Fa, Fb, e1, Fc int32
	var Fd, Fe, Ff, Fg, e2, Fh, Fi, Fj, af, i5, i6, Fk, Fl, Fm, Fn, Fo int32
	var Fp, Fq, i7, Fr, Fs, Ft, e3, e4, Fu, i8, Fv, Fw, i9, Fx, Fy, Fz int32
	var FA, FB, FC, FD, e5, FE, FF, FG, ja, FH, ci, FI, FJ, FK, cj, FL int32
	var FM, e6, FN, FO, FP, FQ, FR, e7, FS, FT, FU, ag, jb, jc, FV, FW int32
	var FX, FY, FZ, F0, F1, jd, F2, F3, F4, e8, e9, F5, je, F6, F7, jf int32
	var F8, F9, Ga, Gb, Gc, Gd, Ge, fa, Gf, Gg, Gh, jg, Gi, ck, Gj, Gk int32
	var Gl, cl, Gm, Gn, fb, Go, Gp, Gq, Gr, Gs, fc, Gt, Gu, Gv, ah, jh int32
	var ji, Gw, Gx, Gy, Gz, GA, GB, GC, jj, GD, GE, GF, fd, fe, GG, jk int32
	var GH, GI, jl, GJ, GK, GL, GM, GN, GO, GP, ff, GQ, GR, GS, jm, GT int32
	var cm, GU, GV, GW, cn, GX, GY, fg, GZ, G3, G4, G5, G6, fh, G7, G8 int32
	var G9, ai, jn, jo, Ha, Hb, Hc, Hd, He, Hf, Hg, jp, Hh, Hi, Hj, fi int32
	var fj, Hk, jq, Hl, Hm, jr, Hn, Ho, Hp, Hq, Hr, Hs, Ht, fk, Hu, Hv int32
	var Hw, js, Hx, co, Hy, Hz, HA, cp, HB, HC, fl, HD, HE, HF, HG, HH int32
	var fm, HI, HJ, HK, aj, jt, ju, HL, HM, HN, HO, HP, HQ, HR, jv, HS int32
	var HT, HU, fn, fo, HV, jw, HW, HX, jx, HY, HZ, H0, H1, H2, H3, H4 int32
	var fp, H5, H6, H7, jy, H8, cq, H9, Ia, Ib, cr, Ic, Id, fq, Ie, If int32
	var Ig, Ih, Ii, fr, Ij, Ik, Il, ak, jz, jA, Im, In, Io, Ip, Iq, Ir int32
	var Is, jB, It, Iu, Iv, fs, ft, Iw, jC, Ix, Iy, jD, Iz, IA, IB, IC int32
	var ID, IE, IF, fu, IG, IH, II, jE, IJ, cs, IK, IL, IM, ct, IN, IO int32
	var fv, IP, IQ, IR, IS, IT, fw, IU, IV, IW, al, jF, jG, IX, IY, IZ int32
	var I0, I1, I2, I3, jH, I4, I5, I6, fx, fy, I7, jI, I8, I9, jJ, Ja int32
	var Jb, Jc, Jd, Je, Jf, Jg, fz, Jh, Ji, Jj, jK, Jk, cu, Jl, Jm, Jn int32
	var cv, Jo, Jp, fA, Jq, Jr, Js, Jt, Ju, fB, Jv, Jw, Jx, am, jL, jM int32
	var Jy, Jz, JA, JB, JC, JD, JE, jN, JF, JG, JH, fC, fD, JI, jO, JJ int32
	var JK, jP, JL, JM, JN, JO, JP, JQ, JR, fE, JS, JT, JU, jQ, JV, cw int32
	var JW, JX, JY, cx, JZ, J0, fF, J1, J2, J3, J4, J5, fG, J6, J7, J8 int32
	var an, jR, jS, J9, Ka, Kb, Kc, Kd, Ke, Kf, jT, Kg, Kh, Ki, fH, fI int32
	var Kj, jU, Kk, Kl, jV, Km, Kn, Ko, Kp, Kq, Kr, Ks, fJ, Kt, Ku, Kv int32
	var jW, Kw, cy, Kx, Ky, Kz, cz, KA, KB, fK, KC, KD, KE, KF, KG, fL int32
	var KH, KI, KJ, ao, jX, jY, KK, KL, KM, KN, KO, KP, KQ, jZ, KR, KS int32
	var KT, fM, fN, KU, j0, KV, KW, j1, KX, KY, KZ, K0, K1, K2, K3, fO int32
	var K4, K5, K6, j2, K7, cA, K8, K9, La, fP, Lb, Lc, cB, Ld, Le, Lf int32
	var Lg, Lh, cC, Li, Lj, Lk, Ll, ap, j3, j4, j5, Lm, Ln, Lo, Lp, Lq int32
	var Lr, Ls, fQ, Lt, Lu, v, Lv, fR, fS, fT, Lw, j6, j7, Lx, Ly, fU int32
	var Lz, fV, LA, LB, LC, j8, j9, LD, LE, LF, LG, LH, LI, cD, LJ, LK int32
	var LL, LM, d, e, f, LN, LO, LP, LQ, LR, LS, ka, LT, LU, LV int32
	var kb, kc int64
	_ = LA
	cE = 0
	kd = m.G1
	if kd == 2 {
		goto al
	}
	l = cE
	cF = cE
am:
	kk = m.G1
	if kk == 2 {
		goto an
	}
	c = cE
ao:
	kr = m.G1
	if kr == 0 {
		goto ap
	}
aq:
	kv = m.G1
	fX = 0
	if base.B2i32(kv == fX)|base.B2i32(c == fX) != 0 {
		goto ar
	}
	cL = cF
as:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(c == 1) != 0 {
		goto at
	}
	x = cL
au:
	k9 = m.G1
	if k9 == 0 {
		goto av
	}
aw:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(c == 2) != 0 {
		goto ax
	}
	au = x
ay:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(c == 3) != 0 {
		goto az
	}
	g = au
aA:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(c == 4) != 0 {
		goto aB
	}
aC:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(c == 5) != 0 {
		goto aD
	}
	z = l
aE:
	mr = m.G1
	if mr == 0 {
		goto aF
	}
aG:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(c == 6) != 0 {
		goto aH
	}
aI:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(c == 7) != 0 {
		goto aJ
	}
	cU = z
aK:
	nD = m.G1
	if nD == 0 {
		goto aL
	}
	aJ = cU
aM:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(c == 8) != 0 {
		goto aN
	}
	C = aJ
aO:
	oe = m.G1
	if oe == 0 {
		goto aP
	}
aQ:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(c == 9) != 0 {
		goto aR
	}
aS:
	oP = m.G1
	if oP == 0 {
		goto aT
	}
	aO = C
aU:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(c == 10) != 0 {
		goto aV
	}
aW:
	pq = m.G1
	if pq == 0 {
		goto aX
	}
	aU = aO
aY:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(c == 11) != 0 {
		goto aZ
	}
a0:
	pu = m.G1
	if pu == 0 {
		goto a1
	}
	aV = aU
a2:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(c == 12) != 0 {
		goto a3
	}
a4:
	p4 = m.G1
	if p4 == 0 {
		goto a5
	}
	aZ = aV
a6:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(c == 13) != 0 {
		goto a7
	}
a8:
	qC = m.G1
	if qC == 0 {
		goto a9
	}
	a3 = aZ
ba:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(c == 14) != 0 {
		goto bb
	}
bc:
	qG = m.G1
	if qG == 0 {
		goto bd
	}
	a4 = a3
be:
	qI = m.G1
	if base.B2i32(qI == 0)|base.B2i32(c == 15) != 0 {
		goto bf
	}
bg:
	qK = m.G1
	if qK == 0 {
		goto bh
	}
	a5 = a4
bi:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(c == 16) != 0 {
		goto bj
	}
bk:
	qO = m.G1
	if qO == 0 {
		goto bl
	}
	a6 = a5
bm:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(c == 17) != 0 {
		goto bn
	}
bo:
	qS = m.G1
	if qS == 0 {
		goto bp
	}
	a7 = a6
bq:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(c == 18) != 0 {
		goto br
	}
bs:
	qW = m.G1
	if qW == 0 {
		goto bt
	}
	a8 = a7
bu:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(c == 19) != 0 {
		goto bv
	}
bw:
	q0 = m.G1
	if q0 == 0 {
		goto bx
	}
	a9 = a8
by:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(c == 20) != 0 {
		goto bz
	}
bA:
	q4 = m.G1
	if q4 == 0 {
		goto bB
	}
	ba = a9
bC:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(c == 21) != 0 {
		goto bD
	}
bE:
	q8 = m.G1
	if q8 == 0 {
		goto bF
	}
	bb = ba
bG:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(c == 22) != 0 {
		goto bH
	}
bI:
	rc = m.G1
	if rc == 0 {
		goto bJ
	}
	bc = bb
bK:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(c == 23) != 0 {
		goto bL
	}
bM:
	rg = m.G1
	if rg == 0 {
		goto bN
	}
	bd = bc
bO:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(c == 24) != 0 {
		goto bP
	}
bQ:
	rk = m.G1
	if rk == 0 {
		goto bR
	}
	be = bd
bS:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(c == 25) != 0 {
		goto bT
	}
bU:
	ro = m.G1
	if ro == 0 {
		goto bV
	}
	bf = be
bW:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(c == 26) != 0 {
		goto bX
	}
bY:
	rs = m.G1
	if rs == 0 {
		goto bZ
	}
	bg = bf
b0:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(c == 27) != 0 {
		goto b1
	}
b2:
	rw = m.G1
	if rw == 0 {
		goto b3
	}
	bh = bg
b4:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(c == 28) != 0 {
		goto b5
	}
b6:
	rA = m.G1
	if rA == 0 {
		goto b7
	}
	bi = bh
b8:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(c == 29) != 0 {
		goto b9
	}
ca:
	rE = m.G1
	if rE == 0 {
		goto cb
	}
	bj = bi
cc:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(c == 30) != 0 {
		goto cd
	}
ce:
	se = m.G1
	if se == 0 {
		goto cf
	}
	bn = bj
cg:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(c == 31) != 0 {
		goto ch
	}
ci:
	sO = m.G1
	if sO == 0 {
		goto cj
	}
	br = bn
ck:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(c == 32) != 0 {
		goto cl
	}
cm:
	to = m.G1
	if to == 0 {
		goto cn
	}
	bv = br
co:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(c == 33) != 0 {
		goto cp
	}
cq:
	ts = m.G1
	if ts == 0 {
		goto cr
	}
	bw = bv
cs:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(c == 34) != 0 {
		goto ct
	}
cu:
	tw = m.G1
	if tw == 0 {
		goto cv
	}
	bx = bw
cw:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(c == 35) != 0 {
		goto cx
	}
cy:
	tA = m.G1
	if tA == 0 {
		goto cz
	}
	by = bx
cA:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(c == 36) != 0 {
		goto cB
	}
cC:
	tE = m.G1
	if tE == 0 {
		goto cD
	}
	bz = by
cE:
	tG = m.G1
	if base.B2i32(tG == 0)|base.B2i32(c == 37) != 0 {
		goto cF
	}
cG:
	tI = m.G1
	if tI == 0 {
		goto cH
	}
	bA = bz
cI:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(c == 38) != 0 {
		goto cJ
	}
cK:
	tM = m.G1
	if tM == 0 {
		goto cL
	}
	bB = bA
cM:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(c == 39) != 0 {
		goto cN
	}
cO:
	tQ = m.G1
	if tQ == 0 {
		goto cP
	}
	bC = bB
cQ:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(c == 40) != 0 {
		goto cR
	}
cS:
	tU = m.G1
	if tU == 0 {
		goto cT
	}
	bD = bC
cU:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(c == 41) != 0 {
		goto cV
	}
cW:
	tY = m.G1
	if tY == 0 {
		goto cX
	}
	bE = bD
cY:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(c == 42) != 0 {
		goto cZ
	}
c0:
	t2 = m.G1
	if t2 == 0 {
		goto c1
	}
	bF = bE
c2:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(c == 43) != 0 {
		goto c3
	}
c4:
	t6 = m.G1
	if t6 == 0 {
		goto c5
	}
	bG = bF
c6:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(c == 44) != 0 {
		goto c7
	}
c8:
	ua = m.G1
	if ua == 0 {
		goto c9
	}
	bH = bG
da:
	uc = m.G1
	if base.B2i32(uc == 0)|base.B2i32(c == 45) != 0 {
		goto db
	}
dc:
	uI = m.G1
	if uI == 0 {
		goto dd
	}
	r = bH
de:
	uK = m.G1
	if base.B2i32(uK == 0)|base.B2i32(c == 46) != 0 {
		goto df
	}
dg:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(c == 47) != 0 {
		goto dh
	}
	i = g
di:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(c == 48) != 0 {
		goto dj
	}
	J = r
dk:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(c == 49) != 0 {
		goto dl
	}
dm:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(c == 50) != 0 {
		goto dn
	}
	K = J
do:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(c == 51) != 0 {
		goto dp
	}
dq:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(c == 52) != 0 {
		goto dr
	}
	L = K
ds:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(c == 53) != 0 {
		goto dt
	}
du:
	vB = m.G1
	if base.B2i32(vB == 0)|base.B2i32(c == 54) != 0 {
		goto dv
	}
	N = L
dw:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(c == 55) != 0 {
		goto dx
	}
dy:
	vG = m.G1
	if base.B2i32(vG == 0)|base.B2i32(c == 56) != 0 {
		goto dz
	}
	O = N
dA:
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(c == 57) != 0 {
		goto dB
	}
dC:
	vL = m.G1
	if base.B2i32(vL == 0)|base.B2i32(c == 58) != 0 {
		goto dD
	}
	j = O
dE:
	vO = m.G1
	if base.B2i32(vO == 0)|base.B2i32(c == 59) != 0 {
		goto dF
	}
dG:
	wn = m.G1
	if base.B2i32(wn == 0)|base.B2i32(c == 60) != 0 {
		goto dH
	}
dI:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(c == 61) != 0 {
		goto dJ
	}
dK:
	wr = m.G1
	if base.B2i32(wr == 0)|base.B2i32(c == 62) != 0 {
		goto dL
	}
dM:
	wt = m.G1
	if base.B2i32(wt == 0)|base.B2i32(c == 63) != 0 {
		goto dN
	}
	s = j
dO:
	ww = m.G1
	if ww == 0 {
		goto dP
	}
dQ:
	wx = m.G1
	if base.B2i32(wx == 0)|base.B2i32(c == 64) != 0 {
		goto dR
	}
dS:
	wz = m.G1
	if base.B2i32(wz == 0)|base.B2i32(c == 65) != 0 {
		goto dT
	}
	Q = s
dU:
	wC = m.G1
	if base.B2i32(wC == 0)|base.B2i32(c == 66) != 0 {
		goto dV
	}
dW:
	wE = m.G1
	if base.B2i32(wE == 0)|base.B2i32(c == 67) != 0 {
		goto dX
	}
	k = Q
dY:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(c == 68) != 0 {
		goto dZ
	}
d0:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(c == 69) != 0 {
		goto d1
	}
	t = i
d2:
	wM = m.G1
	if base.B2i32(wM == 0)|base.B2i32(c == 70) != 0 {
		goto d3
	}
d4:
	wO = m.G1
	if base.B2i32(wO == 0)|base.B2i32(c == 71) != 0 {
		goto d5
	}
d6:
	xs = m.G1
	if base.B2i32(xs == 0)|base.B2i32(c == 72) != 0 {
		goto d7
	}
	S = t
d8:
	xZ = m.G1
	if base.B2i32(xZ == 0)|base.B2i32(c == 73) != 0 {
		goto d9
	}
	h = k
ea:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(c == 74) != 0 {
		goto eb
	}
	b3 = S
ec:
	yZ = m.G1
	if yZ == 0 {
		goto ed
	}
ee:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(c == 75) != 0 {
		goto ef
	}
	b4 = b3
eg:
	zx = m.G1
	if zx == 0 {
		goto eh
	}
ei:
	zy = m.G1
	if base.B2i32(zy == 0)|base.B2i32(c == 76) != 0 {
		goto ej
	}
	b5 = b4
ek:
	z5 = m.G1
	if z5 == 0 {
		goto el
	}
em:
	z6 = m.G1
	if base.B2i32(z6 == 0)|base.B2i32(c == 77) != 0 {
		goto en
	}
	b6 = b5
eo:
	AD = m.G1
	if AD == 0 {
		goto ep
	}
eq:
	AE = m.G1
	if base.B2i32(AE == 0)|base.B2i32(c == 78) != 0 {
		goto er
	}
	b7 = b6
es:
	Bb = m.G1
	if Bb == 0 {
		goto et
	}
eu:
	Bc = m.G1
	if base.B2i32(Bc == 0)|base.B2i32(c == 79) != 0 {
		goto ev
	}
	b8 = b7
ew:
	BJ = m.G1
	if BJ == 0 {
		goto ex
	}
ey:
	BK = m.G1
	if base.B2i32(BK == 0)|base.B2i32(c == 80) != 0 {
		goto ez
	}
	b9 = b8
eA:
	Ch = m.G1
	if Ch == 0 {
		goto eB
	}
eC:
	Ci = m.G1
	if base.B2i32(Ci == 0)|base.B2i32(c == 81) != 0 {
		goto eD
	}
	ca = b9
eE:
	CP = m.G1
	if CP == 0 {
		goto eF
	}
eG:
	CQ = m.G1
	if base.B2i32(CQ == 0)|base.B2i32(c == 82) != 0 {
		goto eH
	}
	cb = ca
eI:
	Dn = m.G1
	if Dn == 0 {
		goto eJ
	}
eK:
	Do = m.G1
	if base.B2i32(Do == 0)|base.B2i32(c == 83) != 0 {
		goto eL
	}
	cc = cb
eM:
	DV = m.G1
	if base.B2i32(DV == 0)|base.B2i32(c == 84) != 0 {
		goto eN
	}
	cd = cc
eO:
	DY = m.G1
	if DY == 0 {
		goto eP
	}
eQ:
	DZ = m.G1
	if base.B2i32(DZ == 0)|base.B2i32(c == 85) != 0 {
		goto eR
	}
	ce = cd
eS:
	Ew = m.G1
	if base.B2i32(Ew == 0)|base.B2i32(c == 86) != 0 {
		goto eT
	}
	cf = ce
eU:
	Ez = m.G1
	if Ez == 0 {
		goto eV
	}
eW:
	EA = m.G1
	if base.B2i32(EA == 0)|base.B2i32(c == 87) != 0 {
		goto eX
	}
	cg = cf
eY:
	E7 = m.G1
	if base.B2i32(E7 == 0)|base.B2i32(c == 88) != 0 {
		goto eZ
	}
	ch = cg
e0:
	Fa = m.G1
	if Fa == 0 {
		goto e1
	}
e2:
	Fb = m.G1
	if base.B2i32(Fb == 0)|base.B2i32(c == 89) != 0 {
		goto e3
	}
	ci = ch
e4:
	FI = m.G1
	if base.B2i32(FI == 0)|base.B2i32(c == 90) != 0 {
		goto e5
	}
	cj = ci
e6:
	FL = m.G1
	if FL == 0 {
		goto e7
	}
e8:
	FM = m.G1
	if base.B2i32(FM == 0)|base.B2i32(c == 91) != 0 {
		goto e9
	}
	ck = cj
fa:
	Gj = m.G1
	if base.B2i32(Gj == 0)|base.B2i32(c == 92) != 0 {
		goto fb
	}
	cl = ck
fc:
	Gm = m.G1
	if Gm == 0 {
		goto fd
	}
fe:
	Gn = m.G1
	if base.B2i32(Gn == 0)|base.B2i32(c == 93) != 0 {
		goto ff
	}
	cm = cl
fg:
	GU = m.G1
	if base.B2i32(GU == 0)|base.B2i32(c == 94) != 0 {
		goto fh
	}
	cn = cm
fi:
	GX = m.G1
	if GX == 0 {
		goto fj
	}
fk:
	GY = m.G1
	if base.B2i32(GY == 0)|base.B2i32(c == 95) != 0 {
		goto fl
	}
	co = cn
fm:
	Hy = m.G1
	if base.B2i32(Hy == 0)|base.B2i32(c == 96) != 0 {
		goto fn
	}
	cp = co
fo:
	HB = m.G1
	if HB == 0 {
		goto fp
	}
fq:
	HC = m.G1
	if base.B2i32(HC == 0)|base.B2i32(c == 97) != 0 {
		goto fr
	}
	cq = cp
fs:
	H9 = m.G1
	if base.B2i32(H9 == 0)|base.B2i32(c == 98) != 0 {
		goto ft
	}
	cr = cq
fu:
	Ic = m.G1
	if Ic == 0 {
		goto fv
	}
fw:
	Id = m.G1
	if base.B2i32(Id == 0)|base.B2i32(c == 99) != 0 {
		goto fx
	}
	cs = cr
fy:
	IK = m.G1
	if base.B2i32(IK == 0)|base.B2i32(c == 100) != 0 {
		goto fz
	}
	ct = cs
fA:
	IN = m.G1
	if IN == 0 {
		goto fB
	}
fC:
	IO = m.G1
	if base.B2i32(IO == 0)|base.B2i32(c == 101) != 0 {
		goto fD
	}
	cu = ct
fE:
	Jl = m.G1
	if base.B2i32(Jl == 0)|base.B2i32(c == 102) != 0 {
		goto fF
	}
	cv = cu
fG:
	Jo = m.G1
	if Jo == 0 {
		goto fH
	}
fI:
	Jp = m.G1
	if base.B2i32(Jp == 0)|base.B2i32(c == 103) != 0 {
		goto fJ
	}
	cw = cv
fK:
	JW = m.G1
	if base.B2i32(JW == 0)|base.B2i32(c == 104) != 0 {
		goto fL
	}
	cx = cw
fM:
	JZ = m.G1
	if JZ == 0 {
		goto fN
	}
fO:
	J0 = m.G1
	if base.B2i32(J0 == 0)|base.B2i32(c == 105) != 0 {
		goto fP
	}
	cy = cx
fQ:
	Kx = m.G1
	if base.B2i32(Kx == 0)|base.B2i32(c == 106) != 0 {
		goto fR
	}
	cz = cy
fS:
	KA = m.G1
	if KA == 0 {
		goto fT
	}
fU:
	KB = m.G1
	if base.B2i32(KB == 0)|base.B2i32(c == 107) != 0 {
		goto fV
	}
	cA = cz
fW:
	K8 = m.G1
	if base.B2i32(K8 == 0)|base.B2i32(c == 108) != 0 {
		goto fX
	}
	fP = cA
fY:
	Lb = m.G1
	if Lb == 0 {
		goto fZ
	}
f0:
	Lc = m.G1
	if base.B2i32(Lc == 0)|base.B2i32(c == 109) != 0 {
		goto f1
	}
f2:
	m.StepsLeft = b
	return
al:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 8
	kh = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(fW)))
	kj = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	l = ki
	cF = kj
	goto am
a:
	LN = m.G2
	LO = *(*int32)(unsafe.Add(a, uint32(LN)))
	*(*int32)(unsafe.Add(a, uint32(LO))) = f
	LP = m.G2
	LQ = m.G2
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)))
	*(*int32)(unsafe.Add(a, uint32(LP))) = LR + 4
	LS = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(LS)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = d
	*(*int32)(unsafe.Add(a, uint32(ka)+4)) = e
	LT = m.G2
	LU = m.G2
	LV = *(*int32)(unsafe.Add(a, uint32(LU)))
	*(*int32)(unsafe.Add(a, uint32(LT))) = LV + 8
	m.StepsLeft = b
	return
an:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	c = kq
	goto ao
ap:
	ks = *(*int32)(unsafe.Add(a, _consts[0]))
	kt = *(*int32)(unsafe.Add(a, uint32(ks+28)))
	ku = 1
	*(*uint8)(unsafe.Add(a, uint32(kt+152))) = uint8(ku)
	goto aq
ar:
	aq = 0
	kw = m.G1
	if kw == 2 {
		goto f3
	}
	w = 16816425
	fY = aq
	fZ = aq
	f0 = aq
f4:
	kF = m.G1
	if kF == 2 {
		goto f5
	}
	cG = aq
f6:
	kM = m.G1
	if kM == 0 {
		goto f7
	}
	cH = fY
	cI = fZ
	cJ = f0
f8:
	kP = m.G1
	f1 = 0
	if base.B2i32(kP == f1)|base.B2i32(cG == f1) != 0 {
		goto f9
	}
	as = w
ga:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(cG == 1) != 0 {
		goto gb
	}
	f3 = as
gc:
	kV = m.G1
	if kV == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	k5 = m.G1
	if k5 == 1 {
		d = l
		e = cF
		f = 0
		goto a
	}
	cL = f6
	goto as
f3:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 16
	kA = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(ar)))
	kC = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	w = kB
	fY = kE
	fZ = kC
	f0 = kD
	goto f4
l:
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = f5
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + 4
	k1 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(at))) = f4
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cJ
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 16
	f6 = 0
	goto k
f5:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	cG = kL
	goto f6
f7:
	kN = m.G0
	o = kN - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	kb = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = kb
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = kb
	m.StepsLeft = b - 1
	kO = Fn6046(m, w)
	a = m.M
	b = m.StepsLeft
	cH = o
	cI = o + 8
	cJ = kO
	goto f8
f9:
	f2 = 0
	m.StepsLeft = b - 1
	kQ = Fn3986(m, cI, w, cJ, f2)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		f4 = w
		f5 = f2
		goto l
	}
	as = kQ
	goto ga
gb:
	cK = 1
	m.StepsLeft = b - 1
	kT = Fn2508(m, as, cK)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == cK {
		f4 = as
		f5 = cK
		goto l
	}
	f3 = kT
	goto gc
gd:
	m.G0 = cH + 32
	f6 = f3
	goto k
at:
	m.StepsLeft = b - 1
	k7 = Fn469(m, 16873320)
	a = m.M
	b = m.StepsLeft
	f7 = 1
	k8 = m.G1
	if k8 == f7 {
		d = l
		e = cL
		f = f7
		goto a
	}
	x = k7
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[1])) = x
	goto aw
ax:
	m.StepsLeft = b - 1
	lb = Fn470(m, x, 16782151)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		d = l
		e = x
		f = 2
		goto a
	}
	au = lb
	goto ay
az:
	m.StepsLeft = b - 1
	le = Fn470(m, au, 16807147)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		d = l
		e = au
		f = 3
		goto a
	}
	g = le
	goto aA
aB:
	av = 0
	lh = m.G1
	if lh == 2 {
		goto ge
	}
	ax = 17844604
	f8 = av
	f9 = av
	ga = av
gf:
	lq = m.G1
	if lq == 2 {
		goto gg
	}
	cM = av
gh:
	lx = m.G1
	if lx == 0 {
		goto gi
	}
	ay = f8
	y = f9
	cO = ga
gj:
	lB = m.G1
	gc = 0
	if base.B2i32(lB == gc)|base.B2i32(cM == gc) != 0 {
		goto gk
	}
	p = ay
gl:
	lE = m.G1
	if p != 0 {
		goto gm
	}
	gd = 1
gn:
	if gd != 0 {
		goto gp
	}
gq:
	lI = m.G1
	if lI == 0 {
		goto gr
	}
m:
	lT = m.G1
	if lT == 1 {
		d = l
		e = g
		f = 4
		goto a
	}
	goto aC
ge:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 16
	ll = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(aw)))
	ln = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = lm
	f8 = lp
	f9 = ln
	ga = lo
	goto gf
n:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = gh
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cO
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 16
	goto m
gg:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	cM = lw
	goto gh
gi:
	ly = m.G0
	cN = ly - 16
	m.G0 = cN
	gb = *(*int32)(unsafe.Add(a, _consts[2]))
	lz = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(gb+552)))
	ay = lA
	y = cN
	cO = gb
	goto gj
gk:
	m.StepsLeft = b - 1
	lC = Fn1430(m, ay, 8)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		gg = ay
		gh = 0
		goto n
	}
	p = lC
	goto gl
gm:
	gd = lE
	goto gn
gp:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(cM == 1) != 0 {
		goto gs
	}
gt:
	lH = m.G1
	if lH == 0 {
		goto gu
	}
	goto gq
gs:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	ge = 1
	lG = m.G1
	if lG == ge {
		gg = p
		gh = ge
		goto n
	}
	goto gt
gu:
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	gf = cO + 180
	lJ = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = lJ
	*(*int32)(unsafe.Add(a, uint32(gf))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = y + 12
	m.G0 = y + 16
	goto m
aD:
	lV = m.G1
	if lV == 2 {
		goto gv
	}
	aA = 16807735
gw:
	l2 = m.G1
	if l2 == 2 {
		goto gx
	}
	cP = 0
gy:
	l9 = m.G1
	gi = 0
	if base.B2i32(l9 == gi)|base.B2i32(cP == gi) != 0 {
		goto gz
	}
	aB = aA
gA:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(cP == 1) != 0 {
		goto gB
	}
	gk = aB
gC:
	mf = m.G1
	if mf == 0 {
		goto gD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	mq = m.G1
	if mq == 1 {
		d = l
		e = g
		f = 5
		goto a
	}
	z = gp
	goto aE
gv:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l0 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = l1
	goto gw
p:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = gm
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	gn = 4
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + gn
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = gl
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + gn
	gp = 0
	goto o
gx:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	cP = l8
	goto gy
gz:
	m.StepsLeft = b - 1
	ma = Fn4002(m, aA)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		gl = aA
		gm = 0
		goto p
	}
	aB = ma
	goto gA
gB:
	m.StepsLeft = b - 1
	md = Fn4773(m, aB)
	a = m.M
	b = m.StepsLeft
	gj = 1
	me = m.G1
	if me == gj {
		gl = aB
		gm = gj
		goto p
	}
	gk = md
	goto gC
gD:
	gp = gk
	goto o
aF:
	*(*int32)(unsafe.Add(a, _consts[3])) = z
	goto aG
aH:
	aC = 0
	mt = m.G1
	if mt == 2 {
		goto gE
	}
	aE = 17844608
	gq = aC
	gr = aC
	gs = aC
gF:
	mC = m.G1
	if mC == 2 {
		goto gG
	}
	cQ = aC
gH:
	mJ = m.G1
	if mJ == 0 {
		goto gI
	}
	aF = gq
	A = gr
	cS = gs
gJ:
	mN = m.G1
	gu = 0
	if base.B2i32(mN == gu)|base.B2i32(cQ == gu) != 0 {
		goto gK
	}
	q = aF
gL:
	mQ = m.G1
	if q != 0 {
		goto gM
	}
	gv = 1
gN:
	if gv != 0 {
		goto gO
	}
gP:
	mU = m.G1
	if mU == 0 {
		goto gQ
	}
q:
	m5 = m.G1
	if m5 == 1 {
		d = z
		e = g
		f = 6
		goto a
	}
	goto aI
gE:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 16
	mx = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = *(*int32)(unsafe.Add(a, uint32(aD)))
	mz = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	mA = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	mB = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = my
	gq = mB
	gr = mz
	gs = mA
	goto gF
r:
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = gz
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 4
	m1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cS
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 16
	goto q
gG:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 4
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	cQ = mI
	goto gH
gI:
	mK = m.G0
	cR = mK - 16
	m.G0 = cR
	gt = *(*int32)(unsafe.Add(a, _consts[2]))
	mL = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(gt+552)))
	aF = mM
	A = cR
	cS = gt
	goto gJ
gK:
	m.StepsLeft = b - 1
	mO = Fn1430(m, aF, 8)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		gy = aF
		gz = 0
		goto r
	}
	q = mO
	goto gL
gM:
	gv = mQ
	goto gN
gO:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(cQ == 1) != 0 {
		goto gR
	}
gS:
	mT = m.G1
	if mT == 0 {
		goto gT
	}
	goto gP
gR:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	gw = 1
	mS = m.G1
	if mS == gw {
		gy = q
		gz = gw
		goto r
	}
	goto gS
gT:
	base.Wasm_trap_unreachable()
	for {
	}
gQ:
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	gx = cS + 180
	mV = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = mV
	*(*int32)(unsafe.Add(a, uint32(gx))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	m.G0 = A + 16
	goto q
aJ:
	m7 = m.G1
	if m7 == 2 {
		goto gU
	}
	aH = 16807981
gV:
	ne = m.G1
	if ne == 2 {
		goto gW
	}
	cT = 0
gX:
	nl = m.G1
	gA = 0
	if base.B2i32(nl == gA)|base.B2i32(cT == gA) != 0 {
		goto gY
	}
	aI = aH
gZ:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(cT == 1) != 0 {
		goto g0
	}
	gC = aI
g1:
	nr = m.G1
	if nr == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	nC = m.G1
	if nC == 1 {
		d = z
		e = g
		f = 7
		goto a
	}
	cU = gG
	goto aK
gU:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	aH = nd
	goto gV
t:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = gE
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	gF = 4
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + gF
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = gD
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + gF
	gG = 0
	goto s
gW:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	cT = nk
	goto gX
gY:
	m.StepsLeft = b - 1
	nm = Fn4002(m, aH)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		gD = aH
		gE = 0
		goto t
	}
	aI = nm
	goto gZ
g0:
	m.StepsLeft = b - 1
	np = Fn4773(m, aI)
	a = m.M
	b = m.StepsLeft
	gB = 1
	nq = m.G1
	if nq == gB {
		gD = aI
		gE = gB
		goto t
	}
	gC = np
	goto g1
g2:
	gG = gC
	goto s
aL:
	*(*int32)(unsafe.Add(a, _consts[4])) = cU
	nE = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = nE
	goto aM
aN:
	nG = m.G1
	if nG == 2 {
		goto g3
	}
	cW = g
	aK = 16836382
	B = aJ
g4:
	nO = m.G1
	if nO == 2 {
		goto g5
	}
	aL = 0
g6:
	nV = m.G1
	gH = 0
	if base.B2i32(nV == gH)|base.B2i32(aL == gH) != 0 {
		goto g7
	}
	aM = aK
g8:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(aL == 1) != 0 {
		goto g9
	}
	aN = B
ha:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(aL == 2) != 0 {
		goto hb
	}
hc:
	n3 = m.G1
	if n3 == 0 {
		goto hd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	od = m.G1
	if od == 1 {
		d = aJ
		e = g
		f = 8
		goto a
	}
	C = gJ
	goto aO
g3:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 12
	nK = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, uint32(cV)))
	nM = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	cW = nL
	aK = nM
	B = nN
	goto g4
b:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = cZ
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cW
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = cY
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 12
	gJ = 0
	goto u
g5:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	aL = nU
	goto g6
g7:
	m.StepsLeft = b - 1
	nW = Fn4343(m, aK)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		cX = aK
		cY = B
		cZ = 0
		goto b
	}
	aM = nW
	goto g8
g9:
	m.StepsLeft = b - 1
	nZ = Fn464(m, cW, aM, B)
	a = m.M
	b = m.StepsLeft
	gI = 1
	n0 = m.G1
	if n0 == gI {
		cX = aM
		cY = B
		cZ = gI
		goto b
	}
	aN = nZ
	goto ha
hb:
	m.StepsLeft = b - 1
	Fn5141(m, aN)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		cX = aM
		cY = aN
		cZ = 2
		goto b
	}
	goto hc
hd:
	gJ = aN
	goto u
aP:
	*(*int32)(unsafe.Add(a, _consts[6])) = C
	goto aQ
aR:
	gK = 0
	og = m.G1
	if og == 2 {
		goto he
	}
	n = C
hf:
	on = m.G1
	if on == 2 {
		goto hg
	}
	c1 = gK
hh:
	ou = m.G1
	if ou != 0 {
		goto hi
	}
	gL = base.B2i32(n == 0)
hj:
	ov = m.G1
	if ov == 0 {
		goto hk
	}
hl:
	ow = m.G1
	gN = 0
	if base.B2i32(ow == gN)|base.B2i32(c1 == gN) != 0 {
		goto hm
	}
hn:
	oy = m.G1
	if oy == 0 {
		goto ho
	}
hp:
	oz = m.G1
	if oz == 0 {
		goto hq
	}
	c2 = n
hr:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(c1 == 1) != 0 {
		goto hs
	}
ht:
	oD = m.G1
	if oD == 0 {
		goto hu
	}
v:
	oO = m.G1
	if oO == 1 {
		d = C
		e = g
		f = 9
		goto a
	}
	goto aS
he:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	n = om
	goto hf
w:
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = gQ
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	gR = 4
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + gR
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = gP
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + gR
	goto v
hg:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	c1 = ot
	goto hh
hi:
	gL = gK
	goto hj
hk:
	if gL != 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(n)))
	if gM&31 != 2 {
		goto c
	}
	if gM&8192 != 0 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(n - -64))) = 37
	goto v
c:
	goto hl
hm:
	m.StepsLeft = b - 1
	Fn1019(m, n, 2)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		gP = n
		gQ = 0
		goto w
	}
	goto hn
ho:
	base.Wasm_trap_unreachable()
	for {
	}
hq:
	oA = *(*int32)(unsafe.Add(a, _consts[7]))
	c2 = oA
	goto hr
hs:
	m.StepsLeft = b - 1
	Fn1016(m, c2, 16794282, 0)
	a = m.M
	b = m.StepsLeft
	gO = 1
	oC = m.G1
	if oC == gO {
		gP = c2
		gQ = gO
		goto w
	}
	goto ht
hu:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	oQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = oQ
	goto aU
aV:
	oS = m.G1
	if oS == 2 {
		goto hv
	}
	aQ = aO
	D = 16836300
	c3 = 38
	c4 = 1
hw:
	o1 = m.G1
	if o1 == 2 {
		goto hx
	}
	aR = 0
hy:
	o8 = m.G1
	gS = 0
	if base.B2i32(o8 == gS)|base.B2i32(aR == gS) != 0 {
		goto hz
	}
	aS = aQ
hA:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(aR == 1) != 0 {
		goto hB
	}
	c5 = D
hC:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(aR == 2) != 0 {
		goto hD
	}
x:
	pp = m.G1
	if pp == 1 {
		d = aO
		e = g
		f = 10
		goto a
	}
	goto aW
hv:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 16
	oW = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(aP)))
	oY = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	o0 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = oX
	D = oY
	c3 = oZ
	c4 = o0
	goto hw
d:
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = c8
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk + 4
	pl = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = c6
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = c4
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 16
	goto x
hx:
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 - 4
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	aR = o7
	goto hy
hz:
	m.StepsLeft = b - 1
	o9 = Fn498(m, aQ)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		c6 = aQ
		c7 = D
		c8 = 0
		goto d
	}
	aS = o9
	goto hA
hB:
	m.StepsLeft = b - 1
	pc = Fn4343(m, D)
	a = m.M
	b = m.StepsLeft
	gT = 1
	pd = m.G1
	if pd == gT {
		c6 = aS
		c7 = D
		c8 = gT
		goto d
	}
	c5 = pc
	goto hC
hD:
	gU = 1
	m.StepsLeft = b - 1
	Fn4972(m, aS, c5, c3, c4, gU)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == gU {
		c6 = aS
		c7 = c5
		c8 = 2
		goto d
	}
	goto x
aX:
	pr = *(*int32)(unsafe.Add(a, _consts[6]))
	aU = pr
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn504(m, aU, 16834368, 39, -1)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		d = aU
		e = g
		f = 11
		goto a
	}
	goto a0
a1:
	pv = *(*int32)(unsafe.Add(a, _consts[6]))
	aV = pv
	goto a2
a3:
	gV = 16834368
	px = m.G1
	if px == 2 {
		goto hE
	}
	da = aV
	aW = gV
	E = gV
hF:
	pF = m.G1
	if pF == 2 {
		goto hG
	}
	aX = 0
hH:
	pM = m.G1
	gW = 0
	if base.B2i32(pM == gW)|base.B2i32(aX == gW) != 0 {
		goto hI
	}
	aY = aW
hJ:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(aX == 1) != 0 {
		goto hK
	}
	db = E
hL:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(aX == 2) != 0 {
		goto hM
	}
y:
	p3 = m.G1
	if p3 == 1 {
		d = aV
		e = g
		f = 12
		goto a
	}
	goto a4
hE:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 12
	pB = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = *(*int32)(unsafe.Add(a, uint32(c9)))
	pD = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	da = pC
	aW = pD
	E = pE
	goto hF
e:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = de
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(df))) = da
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = dd
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 12
	goto y
hG:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 4
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	aX = pL
	goto hH
hI:
	m.StepsLeft = b - 1
	pN = Fn4343(m, aW)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		dc = aW
		dd = E
		de = 0
		goto e
	}
	aY = pN
	goto hJ
hK:
	m.StepsLeft = b - 1
	pQ = Fn4343(m, E)
	a = m.M
	b = m.StepsLeft
	gX = 1
	pR = m.G1
	if pR == gX {
		dc = aY
		dd = E
		de = gX
		goto e
	}
	db = pQ
	goto hL
hM:
	m.StepsLeft = b - 1
	Fn5005(m, da, aY, db)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		dc = aY
		dd = db
		de = 2
		goto e
	}
	goto y
a5:
	p5 = *(*int32)(unsafe.Add(a, _consts[6]))
	aZ = p5
	goto a6
a7:
	p7 = m.G1
	if p7 == 2 {
		goto hN
	}
	dg = aZ
	a1 = 16840137
	dh = 40
	di = 1
hO:
	qg = m.G1
	if qg == 2 {
		goto hP
	}
	dj = 0
hQ:
	qn = m.G1
	gY = 0
	if base.B2i32(qn == gY)|base.B2i32(dj == gY) != 0 {
		goto hR
	}
	dk = a1
hS:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(dj == 1) != 0 {
		goto hT
	}
z:
	qB = m.G1
	if qB == 1 {
		d = aZ
		e = g
		f = 13
		goto a
	}
	goto a8
hN:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 16
	qb = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(qb)))
	qc = *(*int32)(unsafe.Add(a, uint32(a0)))
	qd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	qf = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	dg = qc
	a1 = qd
	dh = qe
	di = qf
	goto hO
A:
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = g1
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 4
	qx = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = dg
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = di
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 16
	goto z
hP:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	dj = qm
	goto hQ
hR:
	m.StepsLeft = b - 1
	qo = Fn4343(m, a1)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		g0 = a1
		g1 = 0
		goto A
	}
	dk = qo
	goto hS
hT:
	m.StepsLeft = b - 1
	Fn4972(m, dg, dk, dh, di, 2)
	a = m.M
	b = m.StepsLeft
	gZ = 1
	qr = m.G1
	if qr == gZ {
		g0 = dk
		g1 = gZ
		goto A
	}
	goto z
a9:
	qD = *(*int32)(unsafe.Add(a, _consts[6]))
	a3 = qD
	goto ba
bb:
	g2 = 1
	m.StepsLeft = b - 1
	Fn504(m, a3, 16778292, 41, g2)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == g2 {
		d = a3
		e = g
		f = 14
		goto a
	}
	goto bc
bd:
	qH = *(*int32)(unsafe.Add(a, _consts[6]))
	a4 = qH
	goto be
bf:
	m.StepsLeft = b - 1
	Fn504(m, a4, 16787381, 42, 0)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		d = a4
		e = g
		f = 15
		goto a
	}
	goto bg
bh:
	qL = *(*int32)(unsafe.Add(a, _consts[6]))
	a5 = qL
	goto bi
bj:
	g3 = 1
	m.StepsLeft = b - 1
	Fn504(m, a5, 16886885, 43, g3)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == g3 {
		d = a5
		e = g
		f = 16
		goto a
	}
	goto bk
bl:
	qP = *(*int32)(unsafe.Add(a, _consts[6]))
	a6 = qP
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn504(m, a6, 16852414, 44, 0)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		d = a6
		e = g
		f = 17
		goto a
	}
	goto bo
bp:
	qT = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = qT
	goto bq
br:
	g4 = 1
	m.StepsLeft = b - 1
	Fn504(m, a7, 16887241, 45, g4)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == g4 {
		d = a7
		e = g
		f = 18
		goto a
	}
	goto bs
bt:
	qX = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = qX
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn504(m, a8, 16840191, 46, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		d = a8
		e = g
		f = 19
		goto a
	}
	goto bw
bx:
	q1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = q1
	goto by
bz:
	g5 = 1
	m.StepsLeft = b - 1
	Fn504(m, a9, 16887185, 47, g5)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == g5 {
		d = a9
		e = g
		f = 20
		goto a
	}
	goto bA
bB:
	q5 = *(*int32)(unsafe.Add(a, _consts[6]))
	ba = q5
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn504(m, ba, 16823598, 48, 0)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		d = ba
		e = g
		f = 21
		goto a
	}
	goto bE
bF:
	q9 = *(*int32)(unsafe.Add(a, _consts[6]))
	bb = q9
	goto bG
bH:
	g6 = 1
	m.StepsLeft = b - 1
	Fn504(m, bb, 16887053, 49, g6)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == g6 {
		d = bb
		e = g
		f = 22
		goto a
	}
	goto bI
bJ:
	rd = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = rd
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn504(m, bc, 16823589, 50, 0)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		d = bc
		e = g
		f = 23
		goto a
	}
	goto bM
bN:
	rh = *(*int32)(unsafe.Add(a, _consts[6]))
	bd = rh
	goto bO
bP:
	g7 = 1
	m.StepsLeft = b - 1
	Fn504(m, bd, 16887043, 51, g7)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == g7 {
		d = bd
		e = g
		f = 24
		goto a
	}
	goto bQ
bR:
	rl = *(*int32)(unsafe.Add(a, _consts[6]))
	be = rl
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn504(m, be, 16830251, 52, 0)
	a = m.M
	b = m.StepsLeft
	rn = m.G1
	if rn == 1 {
		d = be
		e = g
		f = 25
		goto a
	}
	goto bU
bV:
	rp = *(*int32)(unsafe.Add(a, _consts[6]))
	bf = rp
	goto bW
bX:
	g8 = 1
	m.StepsLeft = b - 1
	Fn504(m, bf, 16887161, 53, g8)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == g8 {
		d = bf
		e = g
		f = 26
		goto a
	}
	goto bY
bZ:
	rt = *(*int32)(unsafe.Add(a, _consts[6]))
	bg = rt
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn504(m, bg, 16847702, 54, 0)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == 1 {
		d = bg
		e = g
		f = 27
		goto a
	}
	goto b2
b3:
	rx = *(*int32)(unsafe.Add(a, _consts[6]))
	bh = rx
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn504(m, bh, 16885524, 54, 0)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		d = bh
		e = g
		f = 28
		goto a
	}
	goto b6
b7:
	rB = *(*int32)(unsafe.Add(a, _consts[6]))
	bi = rB
	goto b8
b9:
	g9 = 1
	m.StepsLeft = b - 1
	Fn504(m, bi, 16887214, 55, g9)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == g9 {
		d = bi
		e = g
		f = 29
		goto a
	}
	goto ca
cb:
	rF = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = rF
	goto cc
cd:
	rH = m.G1
	if rH == 2 {
		goto hU
	}
	dm = bj
	bk = 16828923
	F = 16847702
hV:
	rP = m.G1
	if rP == 2 {
		goto hW
	}
	bl = 0
hX:
	rW = m.G1
	ha = 0
	if base.B2i32(rW == ha)|base.B2i32(bl == ha) != 0 {
		goto hY
	}
	bm = bk
hZ:
	rZ = m.G1
	if base.B2i32(rZ == 0)|base.B2i32(bl == 1) != 0 {
		goto h0
	}
	dn = F
h1:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(bl == 2) != 0 {
		goto h2
	}
B:
	sd = m.G1
	if sd == 1 {
		d = bj
		e = g
		f = 30
		goto a
	}
	goto ce
hU:
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK - 12
	rL = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(rL)))
	rM = *(*int32)(unsafe.Add(a, uint32(dl)))
	rN = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	rO = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	dm = rM
	bk = rN
	F = rO
	goto hV
f:
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = dq
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 4
	r9 = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dm
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = dp
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc + 12
	goto B
hW:
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS - 4
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	bl = rV
	goto hX
hY:
	m.StepsLeft = b - 1
	rX = Fn4343(m, bk)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		do = bk
		dp = F
		dq = 0
		goto f
	}
	bm = rX
	goto hZ
h0:
	m.StepsLeft = b - 1
	r0 = Fn4343(m, F)
	a = m.M
	b = m.StepsLeft
	hb = 1
	r1 = m.G1
	if r1 == hb {
		do = bm
		dp = F
		dq = hb
		goto f
	}
	dn = r0
	goto h1
h2:
	m.StepsLeft = b - 1
	Fn5005(m, dm, bm, dn)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		do = bm
		dp = dn
		dq = 2
		goto f
	}
	goto B
cf:
	sf = *(*int32)(unsafe.Add(a, _consts[6]))
	bn = sf
	goto cg
ch:
	sh = m.G1
	if sh == 2 {
		goto h3
	}
	dt = bn
	bo = 16885098
	G = 16885524
h4:
	sp = m.G1
	if sp == 2 {
		goto h5
	}
	bp = 0
h6:
	sw = m.G1
	hc = 0
	if base.B2i32(sw == hc)|base.B2i32(bp == hc) != 0 {
		goto h7
	}
	bq = bo
h8:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(bp == 1) != 0 {
		goto h9
	}
	du = G
ia:
	sC = m.G1
	if base.B2i32(sC == 0)|base.B2i32(bp == 2) != 0 {
		goto ib
	}
C:
	sN = m.G1
	if sN == 1 {
		d = bn
		e = g
		f = 31
		goto a
	}
	goto ci
h3:
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk - 12
	sl = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(sl)))
	sm = *(*int32)(unsafe.Add(a, uint32(ds)))
	sn = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	so = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	dt = sm
	bo = sn
	G = so
	goto h4
g:
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = dx
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI + 4
	sJ = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dt
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = dw
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM + 12
	goto C
h5:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 4
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	bp = sv
	goto h6
h7:
	m.StepsLeft = b - 1
	sx = Fn4343(m, bo)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		dv = bo
		dw = G
		dx = 0
		goto g
	}
	bq = sx
	goto h8
h9:
	m.StepsLeft = b - 1
	sA = Fn4343(m, G)
	a = m.M
	b = m.StepsLeft
	hd = 1
	sB = m.G1
	if sB == hd {
		dv = bq
		dw = G
		dx = hd
		goto g
	}
	du = sA
	goto ia
ib:
	m.StepsLeft = b - 1
	Fn5005(m, dt, bq, du)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		dv = bq
		dw = du
		dx = 2
		goto g
	}
	goto C
cj:
	sP = *(*int32)(unsafe.Add(a, _consts[6]))
	br = sP
	goto ck
cl:
	sR = m.G1
	if sR == 2 {
		goto ic
	}
	dA = br
	bs = 16887147
	H = 16887214
id:
	sZ = m.G1
	if sZ == 2 {
		goto ie
	}
	bt = 0
ig:
	s6 = m.G1
	he = 0
	if base.B2i32(s6 == he)|base.B2i32(bt == he) != 0 {
		goto ih
	}
	bu = bs
ii:
	s9 = m.G1
	if base.B2i32(s9 == 0)|base.B2i32(bt == 1) != 0 {
		goto ij
	}
	dB = H
ik:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(bt == 2) != 0 {
		goto il
	}
D:
	tn = m.G1
	if tn == 1 {
		d = br
		e = g
		f = 32
		goto a
	}
	goto cm
ic:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 12
	sV = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(sV)))
	sW = *(*int32)(unsafe.Add(a, uint32(dz)))
	sX = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	sY = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	dA = sW
	bs = sX
	H = sY
	goto id
h:
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = dE
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti + 4
	tj = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dA
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = dD
	tk = m.G2
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = tm + 12
	goto D
ie:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 4
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	bt = s5
	goto ig
ih:
	m.StepsLeft = b - 1
	s7 = Fn4343(m, bs)
	a = m.M
	b = m.StepsLeft
	s8 = m.G1
	if s8 == 1 {
		dC = bs
		dD = H
		dE = 0
		goto h
	}
	bu = s7
	goto ii
ij:
	m.StepsLeft = b - 1
	ta = Fn4343(m, H)
	a = m.M
	b = m.StepsLeft
	hf = 1
	tb = m.G1
	if tb == hf {
		dC = bu
		dD = H
		dE = hf
		goto h
	}
	dB = ta
	goto ik
il:
	m.StepsLeft = b - 1
	Fn5005(m, dA, bu, dB)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		dC = bu
		dD = dB
		dE = 2
		goto h
	}
	goto D
cn:
	tp = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = tp
	goto co
cp:
	m.StepsLeft = b - 1
	Fn504(m, bv, 16790083, 56, 0)
	a = m.M
	b = m.StepsLeft
	tr = m.G1
	if tr == 1 {
		d = bv
		e = g
		f = 33
		goto a
	}
	goto cq
cr:
	tt = *(*int32)(unsafe.Add(a, _consts[6]))
	bw = tt
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn504(m, bw, 16884515, 56, 0)
	a = m.M
	b = m.StepsLeft
	tv = m.G1
	if tv == 1 {
		d = bw
		e = g
		f = 34
		goto a
	}
	goto cu
cv:
	tx = *(*int32)(unsafe.Add(a, _consts[6]))
	bx = tx
	goto cw
cx:
	hg = 1
	m.StepsLeft = b - 1
	Fn504(m, bx, 16886902, 57, hg)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == hg {
		d = bx
		e = g
		f = 35
		goto a
	}
	goto cy
cz:
	tB = *(*int32)(unsafe.Add(a, _consts[6]))
	by = tB
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn504(m, by, 16884646, 58, 0)
	a = m.M
	b = m.StepsLeft
	tD = m.G1
	if tD == 1 {
		d = by
		e = g
		f = 36
		goto a
	}
	goto cC
cD:
	tF = *(*int32)(unsafe.Add(a, _consts[6]))
	bz = tF
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn504(m, bz, 16884866, 59, 0)
	a = m.M
	b = m.StepsLeft
	tH = m.G1
	if tH == 1 {
		d = bz
		e = g
		f = 37
		goto a
	}
	goto cG
cH:
	tJ = *(*int32)(unsafe.Add(a, _consts[6]))
	bA = tJ
	goto cI
cJ:
	hh = 1
	m.StepsLeft = b - 1
	Fn504(m, bA, 16887032, 60, hh)
	a = m.M
	b = m.StepsLeft
	tL = m.G1
	if tL == hh {
		d = bA
		e = g
		f = 38
		goto a
	}
	goto cK
cL:
	tN = *(*int32)(unsafe.Add(a, _consts[6]))
	bB = tN
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn504(m, bB, 16884317, 61, 0)
	a = m.M
	b = m.StepsLeft
	tP = m.G1
	if tP == 1 {
		d = bB
		e = g
		f = 39
		goto a
	}
	goto cO
cP:
	tR = *(*int32)(unsafe.Add(a, _consts[6]))
	bC = tR
	goto cQ
cR:
	hi = 1
	m.StepsLeft = b - 1
	Fn504(m, bC, 16886846, 62, hi)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == hi {
		d = bC
		e = g
		f = 40
		goto a
	}
	goto cS
cT:
	tV = *(*int32)(unsafe.Add(a, _consts[6]))
	bD = tV
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn504(m, bD, 16828423, 63, 0)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		d = bD
		e = g
		f = 41
		goto a
	}
	goto cW
cX:
	tZ = *(*int32)(unsafe.Add(a, _consts[6]))
	bE = tZ
	goto cY
cZ:
	hj = 1
	m.StepsLeft = b - 1
	Fn504(m, bE, 16887117, 64, hj)
	a = m.M
	b = m.StepsLeft
	t1 = m.G1
	if t1 == hj {
		d = bE
		e = g
		f = 42
		goto a
	}
	goto c0
c1:
	t3 = *(*int32)(unsafe.Add(a, _consts[6]))
	bF = t3
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn504(m, bF, 16828455, 65, 0)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		d = bF
		e = g
		f = 43
		goto a
	}
	goto c4
c5:
	t7 = *(*int32)(unsafe.Add(a, _consts[6]))
	bG = t7
	goto c6
c7:
	hk = 1
	m.StepsLeft = b - 1
	Fn504(m, bG, 16887124, 66, hk)
	a = m.M
	b = m.StepsLeft
	t9 = m.G1
	if t9 == hk {
		d = bG
		e = g
		f = 44
		goto a
	}
	goto c8
c9:
	ub = *(*int32)(unsafe.Add(a, _consts[6]))
	bH = ub
	goto da
db:
	hl = 2
	ud = m.G1
	if ud == hl {
		goto im
	}
	dG = bH
	bJ = 16836388
	dH = 67
	dI = hl
in:
	um = m.G1
	if um == 2 {
		goto io
	}
	dJ = 0
ip:
	ut = m.G1
	hm = 0
	if base.B2i32(ut == hm)|base.B2i32(dJ == hm) != 0 {
		goto iq
	}
	dK = bJ
ir:
	uw = m.G1
	if base.B2i32(uw == 0)|base.B2i32(dJ == 1) != 0 {
		goto is
	}
E:
	uH = m.G1
	if uH == 1 {
		d = bH
		e = g
		f = 45
		goto a
	}
	goto dc
im:
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug - 16
	uh = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(uh)))
	ui = *(*int32)(unsafe.Add(a, uint32(bI)))
	uj = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	dG = ui
	bJ = uj
	dH = uk
	dI = ul
	goto in
F:
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = hp
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC + 4
	uD = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = dG
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ho
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = dI
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG + 16
	goto E
io:
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up - 4
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	dJ = us
	goto ip
iq:
	m.StepsLeft = b - 1
	uu = Fn4343(m, bJ)
	a = m.M
	b = m.StepsLeft
	uv = m.G1
	if uv == 1 {
		ho = bJ
		hp = 0
		goto F
	}
	dK = uu
	goto ir
is:
	m.StepsLeft = b - 1
	Fn4972(m, dG, dK, dH, dI, 2)
	a = m.M
	b = m.StepsLeft
	hn = 1
	ux = m.G1
	if ux == hn {
		ho = dK
		hp = hn
		goto F
	}
	goto E
dd:
	uJ = *(*int32)(unsafe.Add(a, _consts[6]))
	r = uJ
	goto de
df:
	uL = m.G1
	if uL == 2 {
		goto it
	}
	bM = r
	I = 16836389
	dL = 68
	dM = 3
iu:
	uU = m.G1
	if uU == 2 {
		goto iv
	}
	bN = 0
iw:
	u1 = m.G1
	hq = 0
	if base.B2i32(u1 == hq)|base.B2i32(bN == hq) != 0 {
		goto ix
	}
	bO = bM
iy:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(bN == 1) != 0 {
		goto iz
	}
	dN = I
iA:
	u7 = m.G1
	if base.B2i32(u7 == 0)|base.B2i32(bN == 2) != 0 {
		goto iB
	}
G:
	vi = m.G1
	if vi == 1 {
		d = r
		e = g
		f = 46
		goto a
	}
	goto dg
it:
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO - 16
	uP = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(uP)))
	uQ = *(*int32)(unsafe.Add(a, uint32(bL)))
	uR = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	uS = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	uT = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bM = uQ
	I = uR
	dL = uS
	dM = uT
	goto iu
i:
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(va))) = dQ
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd + 4
	ve = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = dO
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = dM
	vf = m.G2
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = vh + 16
	goto G
iv:
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX - 4
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	bN = u0
	goto iw
ix:
	m.StepsLeft = b - 1
	u2 = Fn498(m, bM)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		dO = bM
		dP = I
		dQ = 0
		goto i
	}
	bO = u2
	goto iy
iz:
	m.StepsLeft = b - 1
	u5 = Fn4343(m, I)
	a = m.M
	b = m.StepsLeft
	hr = 1
	u6 = m.G1
	if u6 == hr {
		dO = bO
		dP = I
		dQ = hr
		goto i
	}
	dN = u5
	goto iA
iB:
	hs = 1
	m.StepsLeft = b - 1
	Fn4972(m, bO, dN, dL, dM, hs)
	a = m.M
	b = m.StepsLeft
	u8 = m.G1
	if u8 == hs {
		dO = bO
		dP = dN
		dQ = 2
		goto i
	}
	goto G
dh:
	m.StepsLeft = b - 1
	vk = Fn470(m, g, 16799320)
	a = m.M
	b = m.StepsLeft
	vl = m.G1
	if vl == 1 {
		d = r
		e = g
		f = 47
		goto a
	}
	i = vk
	goto di
dj:
	m.StepsLeft = b - 1
	vn = Fn470(m, i, 16790930)
	a = m.M
	b = m.StepsLeft
	vo = m.G1
	if vo == 1 {
		d = r
		e = i
		f = 48
		goto a
	}
	J = vn
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn504(m, J, 16816304, 69, -1)
	a = m.M
	b = m.StepsLeft
	vq = m.G1
	if vq == 1 {
		d = J
		e = i
		f = 49
		goto a
	}
	goto dm
dn:
	m.StepsLeft = b - 1
	vs = Fn470(m, i, 16829482)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == 1 {
		d = J
		e = i
		f = 50
		goto a
	}
	K = vs
	goto do
dp:
	m.StepsLeft = b - 1
	Fn504(m, K, 16816304, 70, -1)
	a = m.M
	b = m.StepsLeft
	vv = m.G1
	if vv == 1 {
		d = K
		e = i
		f = 51
		goto a
	}
	goto dq
dr:
	m.StepsLeft = b - 1
	vx = Fn470(m, i, 16779354)
	a = m.M
	b = m.StepsLeft
	vy = m.G1
	if vy == 1 {
		d = K
		e = i
		f = 52
		goto a
	}
	L = vx
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn504(m, L, 16816304, 71, -1)
	a = m.M
	b = m.StepsLeft
	vA = m.G1
	if vA == 1 {
		d = L
		e = i
		f = 53
		goto a
	}
	goto du
dv:
	m.StepsLeft = b - 1
	vC = Fn470(m, i, 16811085)
	a = m.M
	b = m.StepsLeft
	vD = m.G1
	if vD == 1 {
		d = L
		e = i
		f = 54
		goto a
	}
	N = vC
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn504(m, N, 16816304, 72, -1)
	a = m.M
	b = m.StepsLeft
	vF = m.G1
	if vF == 1 {
		d = N
		e = i
		f = 55
		goto a
	}
	goto dy
dz:
	m.StepsLeft = b - 1
	vH = Fn470(m, i, 16791325)
	a = m.M
	b = m.StepsLeft
	vI = m.G1
	if vI == 1 {
		d = N
		e = i
		f = 56
		goto a
	}
	O = vH
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn504(m, O, 16816304, 73, -1)
	a = m.M
	b = m.StepsLeft
	vK = m.G1
	if vK == 1 {
		d = O
		e = i
		f = 57
		goto a
	}
	goto dC
dD:
	m.StepsLeft = b - 1
	vM = Fn470(m, i, 16831442)
	a = m.M
	b = m.StepsLeft
	vN = m.G1
	if vN == 1 {
		d = O
		e = i
		f = 58
		goto a
	}
	j = vM
	goto dE
dF:
	vP = m.G1
	if vP == 2 {
		goto iC
	}
	bR = j
	P = 16860540
	dR = 74
	dS = 1
iD:
	vY = m.G1
	if vY == 2 {
		goto iE
	}
	bS = 0
iF:
	v5 = m.G1
	ht = 0
	if base.B2i32(v5 == ht)|base.B2i32(bS == ht) != 0 {
		goto iG
	}
	bT = bR
iH:
	v8 = m.G1
	if base.B2i32(v8 == 0)|base.B2i32(bS == 1) != 0 {
		goto iI
	}
	dT = P
iJ:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(bS == 2) != 0 {
		goto iK
	}
H:
	wm = m.G1
	if wm == 1 {
		d = j
		e = i
		f = 59
		goto a
	}
	goto dG
iC:
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS - 16
	vT = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(vT)))
	vU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	vV = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	vX = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bR = vU
	P = vV
	dR = vW
	dS = vX
	goto iD
j:
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(we))) = dW
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 4
	wi = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dU
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dS
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl + 16
	goto H
iE:
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 - 4
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	bS = v4
	goto iF
iG:
	m.StepsLeft = b - 1
	v6 = Fn498(m, bR)
	a = m.M
	b = m.StepsLeft
	v7 = m.G1
	if v7 == 1 {
		dU = bR
		dV = P
		dW = 0
		goto j
	}
	bT = v6
	goto iH
iI:
	m.StepsLeft = b - 1
	v9 = Fn4343(m, P)
	a = m.M
	b = m.StepsLeft
	hu = 1
	wa = m.G1
	if wa == hu {
		dU = bT
		dV = P
		dW = hu
		goto j
	}
	dT = v9
	goto iJ
iK:
	hv = 1
	m.StepsLeft = b - 1
	Fn4972(m, bT, dT, dR, dS, hv)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == hv {
		dU = bT
		dV = dT
		dW = 2
		goto j
	}
	goto H
dH:
	m.StepsLeft = b - 1
	Fn504(m, j, 16816304, 75, -1)
	a = m.M
	b = m.StepsLeft
	wo = m.G1
	if wo == 1 {
		d = j
		e = i
		f = 60
		goto a
	}
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn504(m, j, 16780968, 76, -1)
	a = m.M
	b = m.StepsLeft
	wq = m.G1
	if wq == 1 {
		d = j
		e = i
		f = 61
		goto a
	}
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn504(m, j, 16790249, 77, 0)
	a = m.M
	b = m.StepsLeft
	ws = m.G1
	if ws == 1 {
		d = j
		e = i
		f = 62
		goto a
	}
	goto dM
dN:
	m.StepsLeft = b - 1
	wu = Fn470(m, j, 16853807)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		d = j
		e = i
		f = 63
		goto a
	}
	s = wu
	goto dO
dP:
	*(*int32)(unsafe.Add(a, _consts[8])) = s
	goto dQ
dR:
	hw = 1
	m.StepsLeft = b - 1
	Fn504(m, s, 16836660, 78, hw)
	a = m.M
	b = m.StepsLeft
	wy = m.G1
	if wy == hw {
		d = s
		e = i
		f = 64
		goto a
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	wA = Fn470(m, i, 16794455)
	a = m.M
	b = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		d = s
		e = i
		f = 65
		goto a
	}
	Q = wA
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn504(m, Q, 16816304, 79, -1)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == 1 {
		d = Q
		e = i
		f = 66
		goto a
	}
	goto dW
dX:
	m.StepsLeft = b - 1
	wF = Fn470(m, i, 16794465)
	a = m.M
	b = m.StepsLeft
	wG = m.G1
	if wG == 1 {
		d = Q
		e = i
		f = 67
		goto a
	}
	k = wF
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn504(m, k, 16816304, 80, -1)
	a = m.M
	b = m.StepsLeft
	wI = m.G1
	if wI == 1 {
		d = k
		e = i
		f = 68
		goto a
	}
	goto d0
d1:
	m.StepsLeft = b - 1
	wK = Fn470(m, i, 16794446)
	a = m.M
	b = m.StepsLeft
	wL = m.G1
	if wL == 1 {
		d = k
		e = i
		f = 69
		goto a
	}
	t = wK
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn504(m, t, 16816304, 81, -1)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		d = k
		e = t
		f = 70
		goto a
	}
	goto d4
d5:
	bV = 0
	wP = m.G1
	if wP == 2 {
		goto iL
	}
	bX = 17844620
	hx = bV
	hy = bV
	hz = bV
iM:
	wY = m.G1
	if wY == 2 {
		goto iN
	}
	dX = bV
iO:
	w5 = m.G1
	if w5 == 0 {
		goto iP
	}
	bY = hx
	R = hy
	dZ = hz
iQ:
	w9 = m.G1
	hB = 0
	if base.B2i32(w9 == hB)|base.B2i32(dX == hB) != 0 {
		goto iR
	}
	u = bY
iS:
	xc = m.G1
	if u != 0 {
		goto iT
	}
	hC = 1
iU:
	if hC != 0 {
		goto iV
	}
iW:
	xg = m.G1
	if xg == 0 {
		goto iX
	}
I:
	xr = m.G1
	if xr == 1 {
		d = k
		e = t
		f = 71
		goto a
	}
	goto d6
iL:
	wQ = m.G2
	wR = m.G2
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = wS - 16
	wT = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(wT)))
	wU = *(*int32)(unsafe.Add(a, uint32(bW)))
	wV = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	wW = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	wX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = wU
	hx = wX
	hy = wV
	hz = wW
	goto iM
J:
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = hG
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm + 4
	xn = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = dZ
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq + 16
	goto I
iN:
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 - 4
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	dX = w4
	goto iO
iP:
	w6 = m.G0
	dY = w6 - 16
	m.G0 = dY
	hA = *(*int32)(unsafe.Add(a, _consts[2]))
	w7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = w7
	w8 = *(*int32)(unsafe.Add(a, uint32(hA+552)))
	bY = w8
	R = dY
	dZ = hA
	goto iQ
iR:
	m.StepsLeft = b - 1
	xa = Fn1430(m, bY, 8)
	a = m.M
	b = m.StepsLeft
	xb = m.G1
	if xb == 1 {
		hF = bY
		hG = 0
		goto J
	}
	u = xa
	goto iS
iT:
	hC = xc
	goto iU
iV:
	xd = m.G1
	if base.B2i32(xd == 0)|base.B2i32(dX == 1) != 0 {
		goto iY
	}
iZ:
	xf = m.G1
	if xf == 0 {
		goto i0
	}
	goto iW
iY:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	hD = 1
	xe = m.G1
	if xe == hD {
		hF = u
		hG = hD
		goto J
	}
	goto iZ
i0:
	base.Wasm_trap_unreachable()
	for {
	}
iX:
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	hE = dZ + 180
	xh = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = xh
	*(*int32)(unsafe.Add(a, uint32(hE))) = u
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = R + 12
	m.G0 = R + 16
	goto I
d7:
	xt = m.G1
	if xt == 2 {
		goto i1
	}
	b0 = 16832622
i2:
	xA = m.G1
	if xA == 2 {
		goto i3
	}
	d0 = 0
i4:
	xH = m.G1
	hH = 0
	if base.B2i32(xH == hH)|base.B2i32(d0 == hH) != 0 {
		goto i5
	}
	b1 = b0
i6:
	xK = m.G1
	if base.B2i32(xK == 0)|base.B2i32(d0 == 1) != 0 {
		goto i7
	}
	hJ = b1
i8:
	xN = m.G1
	if xN == 0 {
		goto i9
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	xY = m.G1
	if xY == 1 {
		d = k
		e = t
		f = 72
		goto a
	}
	S = hN
	goto d8
i1:
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw - 4
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	b0 = xz
	goto i2
L:
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = hL
	xQ = m.G2
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	hM = 4
	*(*int32)(unsafe.Add(a, uint32(xQ))) = xS + hM
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = hK
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX + hM
	hN = 0
	goto K
i3:
	xB = m.G2
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = xD - 4
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	d0 = xG
	goto i4
i5:
	m.StepsLeft = b - 1
	xI = Fn4002(m, b0)
	a = m.M
	b = m.StepsLeft
	xJ = m.G1
	if xJ == 1 {
		hK = b0
		hL = 0
		goto L
	}
	b1 = xI
	goto i6
i7:
	m.StepsLeft = b - 1
	xL = Fn4773(m, b1)
	a = m.M
	b = m.StepsLeft
	hI = 1
	xM = m.G1
	if xM == hI {
		hK = b1
		hL = hI
		goto L
	}
	hJ = xL
	goto i8
i9:
	hN = hJ
	goto K
d9:
	d1 = 0
	x0 = m.G1
	if x0 == 2 {
		goto ja
	}
	T = 16889364
	hO = d1
	hP = d1
jb:
	x8 = m.G1
	if x8 == 2 {
		goto jc
	}
	hQ = d1
jd:
	yf = m.G1
	if yf == 0 {
		goto je
	}
	d3 = hO
	d4 = hP
jf:
	yi = m.G1
	hR = 0
	if base.B2i32(yi == hR)|base.B2i32(hQ == hR) != 0 {
		goto jg
	}
	hS = T
jh:
	yl = m.G1
	if yl == 0 {
		goto ji
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	yv = m.G1
	if yv == 1 {
		d = k
		e = S
		f = 73
		goto a
	}
	h = hT
	goto ea
ja:
	x1 = m.G2
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x1))) = x3 - 12
	x4 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(x4)))
	x5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	x6 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	x7 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	T = x5
	hO = x7
	hP = x6
	goto jb
jj:
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = 0
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq + 4
	yr = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(yr)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = T
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(d5)+8)) = d3
	ys = m.G2
	yt = m.G2
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(ys))) = yu + 12
	hT = 0
	goto M
jc:
	x9 = m.G2
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = yb - 4
	yc = m.G2
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	hQ = ye
	goto jd
je:
	m.StepsLeft = b - 1
	yg = Fn6046(m, T)
	a = m.M
	b = m.StepsLeft
	yh = *(*int32)(unsafe.Add(a, _consts[9]))
	d3 = yg
	d4 = yh
	goto jf
jg:
	m.StepsLeft = b - 1
	yj = Fn4341(m, T, d3, d4)
	a = m.M
	b = m.StepsLeft
	yk = m.G1
	if yk == 1 {
		goto jj
	}
	hS = yj
	goto jh
ji:
	hT = hS
	goto M
eb:
	yx = m.G1
	if yx == 2 {
		goto jk
	}
	b2 = S
	d6 = h
jl:
	yE = m.G1
	yF = m.G1
	if yF == 2 {
		goto jm
	}
	hV = 0
jn:
	if base.B2i32(yE == 0)|base.B2i32(hV == 0) != 0 {
		goto jo
	}
	hX = b2
jp:
	yO = m.G1
	if yO == 0 {
		goto jq
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	yY = m.G1
	if yY == 1 {
		d = h
		e = S
		f = 74
		goto a
	}
	b3 = hZ
	goto ec
jk:
	yy = m.G2
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = yA - 8
	yB = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(yB)))
	yC = *(*int32)(unsafe.Add(a, uint32(hU)))
	yD = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	b2 = yC
	d6 = yD
	goto jl
jr:
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = d7
	yR = m.G2
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = yT + 4
	yU = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = b2
	*(*int32)(unsafe.Add(a, uint32(hY)+4)) = d6
	yV = m.G2
	yW = m.G2
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	*(*int32)(unsafe.Add(a, uint32(yV))) = yX + 8
	hZ = 0
	goto N
jm:
	yG = m.G2
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = yI - 4
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	hV = yL
	goto jn
jo:
	d7 = 0
	hW = 1
	m.StepsLeft = b - 1
	yM = Fn4841(m, b2, d6, d7, hW, d7)
	a = m.M
	b = m.StepsLeft
	yN = m.G1
	if yN == hW {
		goto jr
	}
	hX = yM
	goto jp
jq:
	hZ = hX
	goto N
ed:
	*(*int32)(unsafe.Add(a, _consts[10])) = b3
	goto ee
ef:
	d8 = 0
	y1 = m.G1
	if y1 == 2 {
		goto js
	}
	U = 16799551
	h0 = d8
	h1 = d8
jt:
	y9 = m.G1
	if y9 == 2 {
		goto ju
	}
	h2 = d8
jv:
	zg = m.G1
	if zg == 0 {
		goto jw
	}
	ea = h0
	eb = h1
jx:
	zj = m.G1
	h3 = 0
	if base.B2i32(zj == h3)|base.B2i32(h2 == h3) != 0 {
		goto jy
	}
	h4 = U
jz:
	zm = m.G1
	if zm == 0 {
		goto jA
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	zw = m.G1
	if zw == 1 {
		d = h
		e = b3
		f = 75
		goto a
	}
	b4 = h5
	goto eg
js:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 12
	y5 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y6 = *(*int32)(unsafe.Add(a, uint32(d9)))
	y7 = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	U = y6
	h0 = y8
	h1 = y7
	goto jt
jB:
	zn = m.G2
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = 0
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr + 4
	zs = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = U
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = ea
	zt = m.G2
	zu = m.G2
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = zv + 12
	h5 = 0
	goto O
ju:
	za = m.G2
	zb = m.G2
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	*(*int32)(unsafe.Add(a, uint32(za))) = zc - 4
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	h2 = zf
	goto jv
jw:
	m.StepsLeft = b - 1
	zh = Fn6046(m, U)
	a = m.M
	b = m.StepsLeft
	zi = *(*int32)(unsafe.Add(a, _consts[9]))
	ea = zh
	eb = zi
	goto jx
jy:
	m.StepsLeft = b - 1
	zk = Fn4341(m, U, ea, eb)
	a = m.M
	b = m.StepsLeft
	zl = m.G1
	if zl == 1 {
		goto jB
	}
	h4 = zk
	goto jz
jA:
	h5 = h4
	goto O
eh:
	*(*int32)(unsafe.Add(a, _consts[11])) = b4
	goto ei
ej:
	ed = 0
	zz = m.G1
	if zz == 2 {
		goto jC
	}
	V = 16816304
	h6 = ed
	h7 = ed
jD:
	zH = m.G1
	if zH == 2 {
		goto jE
	}
	h8 = ed
jF:
	zO = m.G1
	if zO == 0 {
		goto jG
	}
	ef = h6
	eg = h7
jH:
	zR = m.G1
	h9 = 0
	if base.B2i32(zR == h9)|base.B2i32(h8 == h9) != 0 {
		goto jI
	}
	ia = V
jJ:
	zU = m.G1
	if zU == 0 {
		goto jK
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	z4 = m.G1
	if z4 == 1 {
		d = h
		e = b4
		f = 76
		goto a
	}
	b5 = ib
	goto ek
jC:
	zA = m.G2
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = zC - 12
	zD = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(zD)))
	zE = *(*int32)(unsafe.Add(a, uint32(ee)))
	zF = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	V = zE
	h6 = zG
	h7 = zF
	goto jD
jL:
	zV = m.G2
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = 0
	zX = m.G2
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zZ + 4
	z0 = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = V
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(eh)+8)) = ef
	z1 = m.G2
	z2 = m.G2
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	*(*int32)(unsafe.Add(a, uint32(z1))) = z3 + 12
	ib = 0
	goto P
jE:
	zI = m.G2
	zJ = m.G2
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = zK - 4
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	h8 = zN
	goto jF
jG:
	m.StepsLeft = b - 1
	zP = Fn6046(m, V)
	a = m.M
	b = m.StepsLeft
	zQ = *(*int32)(unsafe.Add(a, _consts[9]))
	ef = zP
	eg = zQ
	goto jH
jI:
	m.StepsLeft = b - 1
	zS = Fn4341(m, V, ef, eg)
	a = m.M
	b = m.StepsLeft
	zT = m.G1
	if zT == 1 {
		goto jL
	}
	ia = zS
	goto jJ
jK:
	ib = ia
	goto P
el:
	*(*int32)(unsafe.Add(a, _consts[12])) = b5
	goto em
en:
	ei = 0
	z7 = m.G1
	if z7 == 2 {
		goto jM
	}
	W = 16780964
	ic = ei
	id = ei
jN:
	Af = m.G1
	if Af == 2 {
		goto jO
	}
	ie = ei
jP:
	Am = m.G1
	if Am == 0 {
		goto jQ
	}
	ek = ic
	el = id
jR:
	Ap = m.G1
	ig = 0
	if base.B2i32(Ap == ig)|base.B2i32(ie == ig) != 0 {
		goto jS
	}
	ih = W
jT:
	As = m.G1
	if As == 0 {
		goto jU
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	AC = m.G1
	if AC == 1 {
		d = h
		e = b5
		f = 77
		goto a
	}
	b6 = ii
	goto eo
jM:
	z8 = m.G2
	z9 = m.G2
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	*(*int32)(unsafe.Add(a, uint32(z8))) = Aa - 12
	Ab = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(Ab)))
	Ac = *(*int32)(unsafe.Add(a, uint32(ej)))
	Ad = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	Ae = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	W = Ac
	ic = Ae
	id = Ad
	goto jN
jV:
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(Au))) = 0
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax + 4
	Ay = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(Ay)))
	*(*int32)(unsafe.Add(a, uint32(em))) = W
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = ek
	Az = m.G2
	AA = m.G2
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = AB + 12
	ii = 0
	goto Q
jO:
	Ag = m.G2
	Ah = m.G2
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = Ai - 4
	Aj = m.G2
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	ie = Al
	goto jP
jQ:
	m.StepsLeft = b - 1
	An = Fn6046(m, W)
	a = m.M
	b = m.StepsLeft
	Ao = *(*int32)(unsafe.Add(a, _consts[9]))
	ek = An
	el = Ao
	goto jR
jS:
	m.StepsLeft = b - 1
	Aq = Fn4341(m, W, ek, el)
	a = m.M
	b = m.StepsLeft
	Ar = m.G1
	if Ar == 1 {
		goto jV
	}
	ih = Aq
	goto jT
jU:
	ii = ih
	goto Q
ep:
	*(*int32)(unsafe.Add(a, _consts[13])) = b6
	goto eq
er:
	en = 0
	AF = m.G1
	if AF == 2 {
		goto jW
	}
	X = 16827994
	ij = en
	ik = en
jX:
	AN = m.G1
	if AN == 2 {
		goto jY
	}
	il = en
jZ:
	AU = m.G1
	if AU == 0 {
		goto j0
	}
	ep = ij
	eq = ik
j1:
	AX = m.G1
	im = 0
	if base.B2i32(AX == im)|base.B2i32(il == im) != 0 {
		goto j2
	}
	in = X
j3:
	A0 = m.G1
	if A0 == 0 {
		goto j4
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Ba = m.G1
	if Ba == 1 {
		d = h
		e = b6
		f = 78
		goto a
	}
	b7 = io
	goto es
jW:
	AG = m.G2
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = AI - 12
	AJ = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(AJ)))
	AK = *(*int32)(unsafe.Add(a, uint32(eo)))
	AL = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	AM = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	X = AK
	ij = AM
	ik = AL
	goto jX
j5:
	A1 = m.G2
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = 0
	A3 = m.G2
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A3))) = A5 + 4
	A6 = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(A6)))
	*(*int32)(unsafe.Add(a, uint32(er))) = X
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(er)+8)) = ep
	A7 = m.G2
	A8 = m.G2
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A7))) = A9 + 12
	io = 0
	goto R
jY:
	AO = m.G2
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = AQ - 4
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	il = AT
	goto jZ
j0:
	m.StepsLeft = b - 1
	AV = Fn6046(m, X)
	a = m.M
	b = m.StepsLeft
	AW = *(*int32)(unsafe.Add(a, _consts[9]))
	ep = AV
	eq = AW
	goto j1
j2:
	m.StepsLeft = b - 1
	AY = Fn4341(m, X, ep, eq)
	a = m.M
	b = m.StepsLeft
	AZ = m.G1
	if AZ == 1 {
		goto j5
	}
	in = AY
	goto j3
j4:
	io = in
	goto R
et:
	*(*int32)(unsafe.Add(a, _consts[14])) = b7
	goto eu
ev:
	es = 0
	Bd = m.G1
	if Bd == 2 {
		goto j6
	}
	Y = 16827982
	ip = es
	iq = es
j7:
	Bl = m.G1
	if Bl == 2 {
		goto j8
	}
	ir = es
j9:
	Bs = m.G1
	if Bs == 0 {
		goto ka
	}
	eu = ip
	ev = iq
kb:
	Bv = m.G1
	is = 0
	if base.B2i32(Bv == is)|base.B2i32(ir == is) != 0 {
		goto kc
	}
	it = Y
kd:
	By = m.G1
	if By == 0 {
		goto ke
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	BI = m.G1
	if BI == 1 {
		d = h
		e = b7
		f = 79
		goto a
	}
	b8 = iu
	goto ew
j6:
	Be = m.G2
	Bf = m.G2
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	*(*int32)(unsafe.Add(a, uint32(Be))) = Bg - 12
	Bh = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(Bh)))
	Bi = *(*int32)(unsafe.Add(a, uint32(et)))
	Bj = *(*int32)(unsafe.Add(a, uint32(et)+4))
	Bk = *(*int32)(unsafe.Add(a, uint32(et)+8))
	Y = Bi
	ip = Bk
	iq = Bj
	goto j7
kf:
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	*(*int32)(unsafe.Add(a, uint32(BA))) = 0
	BB = m.G2
	BC = m.G2
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = BD + 4
	BE = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = Y
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = eu
	BF = m.G2
	BG = m.G2
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = BH + 12
	iu = 0
	goto S
j8:
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo - 4
	Bp = m.G2
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	ir = Br
	goto j9
ka:
	m.StepsLeft = b - 1
	Bt = Fn6046(m, Y)
	a = m.M
	b = m.StepsLeft
	Bu = *(*int32)(unsafe.Add(a, _consts[9]))
	eu = Bt
	ev = Bu
	goto kb
kc:
	m.StepsLeft = b - 1
	Bw = Fn4341(m, Y, eu, ev)
	a = m.M
	b = m.StepsLeft
	Bx = m.G1
	if Bx == 1 {
		goto kf
	}
	it = Bw
	goto kd
ke:
	iu = it
	goto S
ex:
	*(*int32)(unsafe.Add(a, _consts[15])) = b8
	goto ey
ez:
	ex = 0
	BL = m.G1
	if BL == 2 {
		goto kg
	}
	Z = 16855505
	iv = ex
	iw = ex
kh:
	BT = m.G1
	if BT == 2 {
		goto ki
	}
	ix = ex
kj:
	B0 = m.G1
	if B0 == 0 {
		goto kk
	}
	ez = iv
	eA = iw
kl:
	B3 = m.G1
	iy = 0
	if base.B2i32(B3 == iy)|base.B2i32(ix == iy) != 0 {
		goto km
	}
	iz = Z
kn:
	B6 = m.G1
	if B6 == 0 {
		goto ko
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Cg = m.G1
	if Cg == 1 {
		d = h
		e = b8
		f = 80
		goto a
	}
	b9 = iA
	goto eA
kg:
	BM = m.G2
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BO - 12
	BP = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(BP)))
	BQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	BR = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	BS = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	Z = BQ
	iv = BS
	iw = BR
	goto kh
kp:
	B7 = m.G2
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	*(*int32)(unsafe.Add(a, uint32(B8))) = 0
	B9 = m.G2
	Ca = m.G2
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	*(*int32)(unsafe.Add(a, uint32(B9))) = Cb + 4
	Cc = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(Cc)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = Z
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = ez
	Cd = m.G2
	Ce = m.G2
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)))
	*(*int32)(unsafe.Add(a, uint32(Cd))) = Cf + 12
	iA = 0
	goto T
ki:
	BU = m.G2
	BV = m.G2
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	*(*int32)(unsafe.Add(a, uint32(BU))) = BW - 4
	BX = m.G2
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	ix = BZ
	goto kj
kk:
	m.StepsLeft = b - 1
	B1 = Fn6046(m, Z)
	a = m.M
	b = m.StepsLeft
	B2 = *(*int32)(unsafe.Add(a, _consts[9]))
	ez = B1
	eA = B2
	goto kl
km:
	m.StepsLeft = b - 1
	B4 = Fn4341(m, Z, ez, eA)
	a = m.M
	b = m.StepsLeft
	B5 = m.G1
	if B5 == 1 {
		goto kp
	}
	iz = B4
	goto kn
ko:
	iA = iz
	goto T
eB:
	*(*int32)(unsafe.Add(a, _consts[16])) = b9
	goto eC
eD:
	eC = 0
	Cj = m.G1
	if Cj == 2 {
		goto kq
	}
	aa = 16853777
	iB = eC
	iC = eC
kr:
	Cr = m.G1
	if Cr == 2 {
		goto ks
	}
	iD = eC
kt:
	Cy = m.G1
	if Cy == 0 {
		goto ku
	}
	eE = iB
	eF = iC
kv:
	CB = m.G1
	iE = 0
	if base.B2i32(CB == iE)|base.B2i32(iD == iE) != 0 {
		goto kw
	}
	iF = aa
kx:
	CE = m.G1
	if CE == 0 {
		goto ky
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	CO = m.G1
	if CO == 1 {
		d = h
		e = b9
		f = 81
		goto a
	}
	ca = iG
	goto eE
kq:
	Ck = m.G2
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Ck))) = Cm - 12
	Cn = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(Cn)))
	Co = *(*int32)(unsafe.Add(a, uint32(eD)))
	Cp = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	Cq = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	aa = Co
	iB = Cq
	iC = Cp
	goto kr
kz:
	CF = m.G2
	CG = *(*int32)(unsafe.Add(a, uint32(CF)))
	*(*int32)(unsafe.Add(a, uint32(CG))) = 0
	CH = m.G2
	CI = m.G2
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	*(*int32)(unsafe.Add(a, uint32(CH))) = CJ + 4
	CK = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(CK)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = aa
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = eE
	CL = m.G2
	CM = m.G2
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	*(*int32)(unsafe.Add(a, uint32(CL))) = CN + 12
	iG = 0
	goto U
ks:
	Cs = m.G2
	Ct = m.G2
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	*(*int32)(unsafe.Add(a, uint32(Cs))) = Cu - 4
	Cv = m.G2
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)))
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	iD = Cx
	goto kt
ku:
	m.StepsLeft = b - 1
	Cz = Fn6046(m, aa)
	a = m.M
	b = m.StepsLeft
	CA = *(*int32)(unsafe.Add(a, _consts[9]))
	eE = Cz
	eF = CA
	goto kv
kw:
	m.StepsLeft = b - 1
	CC = Fn4341(m, aa, eE, eF)
	a = m.M
	b = m.StepsLeft
	CD = m.G1
	if CD == 1 {
		goto kz
	}
	iF = CC
	goto kx
ky:
	iG = iF
	goto U
eF:
	*(*int32)(unsafe.Add(a, _consts[17])) = ca
	goto eG
eH:
	eH = 0
	CR = m.G1
	if CR == 2 {
		goto kA
	}
	ab = 16848094
	iH = eH
	iI = eH
kB:
	CZ = m.G1
	if CZ == 2 {
		goto kC
	}
	iJ = eH
kD:
	C6 = m.G1
	if C6 == 0 {
		goto kE
	}
	eJ = iH
	eK = iI
kF:
	C9 = m.G1
	iK = 0
	if base.B2i32(C9 == iK)|base.B2i32(iJ == iK) != 0 {
		goto kG
	}
	iL = ab
kH:
	Dc = m.G1
	if Dc == 0 {
		goto kI
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Dm = m.G1
	if Dm == 1 {
		d = h
		e = ca
		f = 82
		goto a
	}
	cb = iM
	goto eI
kA:
	CS = m.G2
	CT = m.G2
	CU = *(*int32)(unsafe.Add(a, uint32(CT)))
	*(*int32)(unsafe.Add(a, uint32(CS))) = CU - 12
	CV = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(CV)))
	CW = *(*int32)(unsafe.Add(a, uint32(eI)))
	CX = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	CY = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	ab = CW
	iH = CY
	iI = CX
	goto kB
kJ:
	Dd = m.G2
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	*(*int32)(unsafe.Add(a, uint32(De))) = 0
	Df = m.G2
	Dg = m.G2
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	*(*int32)(unsafe.Add(a, uint32(Df))) = Dh + 4
	Di = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(Di)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = ab
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = eJ
	Dj = m.G2
	Dk = m.G2
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)))
	*(*int32)(unsafe.Add(a, uint32(Dj))) = Dl + 12
	iM = 0
	goto V
kC:
	C0 = m.G2
	C1 = m.G2
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(C0))) = C2 - 4
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)))
	iJ = C5
	goto kD
kE:
	m.StepsLeft = b - 1
	C7 = Fn6046(m, ab)
	a = m.M
	b = m.StepsLeft
	C8 = *(*int32)(unsafe.Add(a, _consts[9]))
	eJ = C7
	eK = C8
	goto kF
kG:
	m.StepsLeft = b - 1
	Da = Fn4341(m, ab, eJ, eK)
	a = m.M
	b = m.StepsLeft
	Db = m.G1
	if Db == 1 {
		goto kJ
	}
	iL = Da
	goto kH
kI:
	iM = iL
	goto V
eJ:
	*(*int32)(unsafe.Add(a, _consts[18])) = cb
	goto eK
eL:
	eM = 0
	Dp = m.G1
	if Dp == 2 {
		goto kK
	}
	ac = 16787381
	iN = eM
	iO = eM
kL:
	Dx = m.G1
	if Dx == 2 {
		goto kM
	}
	iP = eM
kN:
	DE = m.G1
	if DE == 0 {
		goto kO
	}
	eO = iN
	eP = iO
kP:
	DH = m.G1
	iQ = 0
	if base.B2i32(DH == iQ)|base.B2i32(iP == iQ) != 0 {
		goto kQ
	}
	iR = ac
kR:
	DK = m.G1
	if DK == 0 {
		goto kS
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	DU = m.G1
	if DU == 1 {
		d = h
		e = cb
		f = 83
		goto a
	}
	cc = iS
	goto eM
kK:
	Dq = m.G2
	Dr = m.G2
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(Dq))) = Ds - 12
	Dt = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(Dt)))
	Du = *(*int32)(unsafe.Add(a, uint32(eN)))
	Dv = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	Dw = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	ac = Du
	iN = Dw
	iO = Dv
	goto kL
kT:
	DL = m.G2
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	*(*int32)(unsafe.Add(a, uint32(DM))) = 0
	DN = m.G2
	DO = m.G2
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	*(*int32)(unsafe.Add(a, uint32(DN))) = DP + 4
	DQ = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(DQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ac
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = eO
	DR = m.G2
	DS = m.G2
	DT = *(*int32)(unsafe.Add(a, uint32(DS)))
	*(*int32)(unsafe.Add(a, uint32(DR))) = DT + 12
	iS = 0
	goto W
kM:
	Dy = m.G2
	Dz = m.G2
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)))
	*(*int32)(unsafe.Add(a, uint32(Dy))) = DA - 4
	DB = m.G2
	DC = *(*int32)(unsafe.Add(a, uint32(DB)))
	DD = *(*int32)(unsafe.Add(a, uint32(DC)))
	iP = DD
	goto kN
kO:
	m.StepsLeft = b - 1
	DF = Fn6046(m, ac)
	a = m.M
	b = m.StepsLeft
	DG = *(*int32)(unsafe.Add(a, _consts[9]))
	eO = DF
	eP = DG
	goto kP
kQ:
	m.StepsLeft = b - 1
	DI = Fn4341(m, ac, eO, eP)
	a = m.M
	b = m.StepsLeft
	DJ = m.G1
	if DJ == 1 {
		goto kT
	}
	iR = DI
	goto kR
kS:
	iS = iR
	goto W
eN:
	m.StepsLeft = b - 1
	DW = Fn4347(m, cc)
	a = m.M
	b = m.StepsLeft
	DX = m.G1
	if DX == 1 {
		d = h
		e = cc
		f = 84
		goto a
	}
	cd = DW
	goto eO
eP:
	*(*int32)(unsafe.Add(a, _consts[19])) = cd
	goto eQ
eR:
	eR = 0
	D0 = m.G1
	if D0 == 2 {
		goto kU
	}
	ad = 16852414
	iT = eR
	iU = eR
kV:
	D8 = m.G1
	if D8 == 2 {
		goto kW
	}
	iV = eR
kX:
	Ef = m.G1
	if Ef == 0 {
		goto kY
	}
	eT = iT
	eU = iU
kZ:
	Ei = m.G1
	iW = 0
	if base.B2i32(Ei == iW)|base.B2i32(iV == iW) != 0 {
		goto k0
	}
	iX = ad
k1:
	El = m.G1
	if El == 0 {
		goto k2
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Ev = m.G1
	if Ev == 1 {
		d = h
		e = cd
		f = 85
		goto a
	}
	ce = iY
	goto eS
kU:
	D1 = m.G2
	D2 = m.G2
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)))
	*(*int32)(unsafe.Add(a, uint32(D1))) = D3 - 12
	D4 = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(D4)))
	D5 = *(*int32)(unsafe.Add(a, uint32(eS)))
	D6 = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	D7 = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	ad = D5
	iT = D7
	iU = D6
	goto kV
k3:
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	*(*int32)(unsafe.Add(a, uint32(En))) = 0
	Eo = m.G2
	Ep = m.G2
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)))
	*(*int32)(unsafe.Add(a, uint32(Eo))) = Eq + 4
	Er = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(Er)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ad
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = eU
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = eT
	Es = m.G2
	Et = m.G2
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	*(*int32)(unsafe.Add(a, uint32(Es))) = Eu + 12
	iY = 0
	goto X
kW:
	D9 = m.G2
	Ea = m.G2
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	*(*int32)(unsafe.Add(a, uint32(D9))) = Eb - 4
	Ec = m.G2
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	iV = Ee
	goto kX
kY:
	m.StepsLeft = b - 1
	Eg = Fn6046(m, ad)
	a = m.M
	b = m.StepsLeft
	Eh = *(*int32)(unsafe.Add(a, _consts[9]))
	eT = Eg
	eU = Eh
	goto kZ
k0:
	m.StepsLeft = b - 1
	Ej = Fn4341(m, ad, eT, eU)
	a = m.M
	b = m.StepsLeft
	Ek = m.G1
	if Ek == 1 {
		goto k3
	}
	iX = Ej
	goto k1
k2:
	iY = iX
	goto X
eT:
	m.StepsLeft = b - 1
	Ex = Fn4347(m, ce)
	a = m.M
	b = m.StepsLeft
	Ey = m.G1
	if Ey == 1 {
		d = h
		e = ce
		f = 86
		goto a
	}
	cf = Ex
	goto eU
eV:
	*(*int32)(unsafe.Add(a, _consts[20])) = cf
	goto eW
eX:
	eW = 0
	EB = m.G1
	if EB == 2 {
		goto k4
	}
	ae = 16840191
	iZ = eW
	i0 = eW
k5:
	EJ = m.G1
	if EJ == 2 {
		goto k6
	}
	i1 = eW
k7:
	EQ = m.G1
	if EQ == 0 {
		goto k8
	}
	eY = iZ
	eZ = i0
k9:
	ET = m.G1
	i2 = 0
	if base.B2i32(ET == i2)|base.B2i32(i1 == i2) != 0 {
		goto la
	}
	i3 = ae
lb:
	EW = m.G1
	if EW == 0 {
		goto lc
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	E6 = m.G1
	if E6 == 1 {
		d = h
		e = cf
		f = 87
		goto a
	}
	cg = i4
	goto eY
k4:
	EC = m.G2
	ED = m.G2
	EE = *(*int32)(unsafe.Add(a, uint32(ED)))
	*(*int32)(unsafe.Add(a, uint32(EC))) = EE - 12
	EF = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(EF)))
	EG = *(*int32)(unsafe.Add(a, uint32(eX)))
	EH = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	EI = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	ae = EG
	iZ = EI
	i0 = EH
	goto k5
ld:
	EX = m.G2
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	*(*int32)(unsafe.Add(a, uint32(EY))) = 0
	EZ = m.G2
	E0 = m.G2
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)))
	*(*int32)(unsafe.Add(a, uint32(EZ))) = E1 + 4
	E2 = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(E2)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = ae
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(e0)+8)) = eY
	E3 = m.G2
	E4 = m.G2
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)))
	*(*int32)(unsafe.Add(a, uint32(E3))) = E5 + 12
	i4 = 0
	goto Y
k6:
	EK = m.G2
	EL = m.G2
	EM = *(*int32)(unsafe.Add(a, uint32(EL)))
	*(*int32)(unsafe.Add(a, uint32(EK))) = EM - 4
	EN = m.G2
	EO = *(*int32)(unsafe.Add(a, uint32(EN)))
	EP = *(*int32)(unsafe.Add(a, uint32(EO)))
	i1 = EP
	goto k7
k8:
	m.StepsLeft = b - 1
	ER = Fn6046(m, ae)
	a = m.M
	b = m.StepsLeft
	ES = *(*int32)(unsafe.Add(a, _consts[9]))
	eY = ER
	eZ = ES
	goto k9
la:
	m.StepsLeft = b - 1
	EU = Fn4341(m, ae, eY, eZ)
	a = m.M
	b = m.StepsLeft
	EV = m.G1
	if EV == 1 {
		goto ld
	}
	i3 = EU
	goto lb
lc:
	i4 = i3
	goto Y
eZ:
	m.StepsLeft = b - 1
	E8 = Fn4347(m, cg)
	a = m.M
	b = m.StepsLeft
	E9 = m.G1
	if E9 == 1 {
		d = h
		e = cg
		f = 88
		goto a
	}
	ch = E8
	goto e0
e1:
	*(*int32)(unsafe.Add(a, _consts[21])) = ch
	goto e2
e3:
	e1 = 0
	Fc = m.G1
	if Fc == 2 {
		goto le
	}
	af = 16823598
	i5 = e1
	i6 = e1
lf:
	Fk = m.G1
	if Fk == 2 {
		goto lg
	}
	i7 = e1
lh:
	Fr = m.G1
	if Fr == 0 {
		goto li
	}
	e3 = i5
	e4 = i6
lj:
	Fu = m.G1
	i8 = 0
	if base.B2i32(Fu == i8)|base.B2i32(i7 == i8) != 0 {
		goto lk
	}
	i9 = af
ll:
	Fx = m.G1
	if Fx == 0 {
		goto lm
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	FH = m.G1
	if FH == 1 {
		d = h
		e = ch
		f = 89
		goto a
	}
	ci = ja
	goto e4
le:
	Fd = m.G2
	Fe = m.G2
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	*(*int32)(unsafe.Add(a, uint32(Fd))) = Ff - 12
	Fg = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(Fg)))
	Fh = *(*int32)(unsafe.Add(a, uint32(e2)))
	Fi = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	Fj = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	af = Fh
	i5 = Fj
	i6 = Fi
	goto lf
ln:
	Fy = m.G2
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)))
	*(*int32)(unsafe.Add(a, uint32(Fz))) = 0
	FA = m.G2
	FB = m.G2
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	*(*int32)(unsafe.Add(a, uint32(FA))) = FC + 4
	FD = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(FD)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = af
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = e3
	FE = m.G2
	FF = m.G2
	FG = *(*int32)(unsafe.Add(a, uint32(FF)))
	*(*int32)(unsafe.Add(a, uint32(FE))) = FG + 12
	ja = 0
	goto Z
lg:
	Fl = m.G2
	Fm = m.G2
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)))
	*(*int32)(unsafe.Add(a, uint32(Fl))) = Fn - 4
	Fo = m.G2
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)))
	i7 = Fq
	goto lh
li:
	m.StepsLeft = b - 1
	Fs = Fn6046(m, af)
	a = m.M
	b = m.StepsLeft
	Ft = *(*int32)(unsafe.Add(a, _consts[9]))
	e3 = Fs
	e4 = Ft
	goto lj
lk:
	m.StepsLeft = b - 1
	Fv = Fn4341(m, af, e3, e4)
	a = m.M
	b = m.StepsLeft
	Fw = m.G1
	if Fw == 1 {
		goto ln
	}
	i9 = Fv
	goto ll
lm:
	ja = i9
	goto Z
e5:
	m.StepsLeft = b - 1
	FJ = Fn4347(m, ci)
	a = m.M
	b = m.StepsLeft
	FK = m.G1
	if FK == 1 {
		d = h
		e = ci
		f = 90
		goto a
	}
	cj = FJ
	goto e6
e7:
	*(*int32)(unsafe.Add(a, _consts[22])) = cj
	goto e8
e9:
	e6 = 0
	FN = m.G1
	if FN == 2 {
		goto lo
	}
	ag = 16823589
	jb = e6
	jc = e6
lp:
	FV = m.G1
	if FV == 2 {
		goto lq
	}
	jd = e6
lr:
	F2 = m.G1
	if F2 == 0 {
		goto ls
	}
	e8 = jb
	e9 = jc
lt:
	F5 = m.G1
	je = 0
	if base.B2i32(F5 == je)|base.B2i32(jd == je) != 0 {
		goto lu
	}
	jf = ag
lv:
	F8 = m.G1
	if F8 == 0 {
		goto lw
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Gi = m.G1
	if Gi == 1 {
		d = h
		e = cj
		f = 91
		goto a
	}
	ck = jg
	goto fa
lo:
	FO = m.G2
	FP = m.G2
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	*(*int32)(unsafe.Add(a, uint32(FO))) = FQ - 12
	FR = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(FR)))
	FS = *(*int32)(unsafe.Add(a, uint32(e7)))
	FT = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	FU = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	ag = FS
	jb = FU
	jc = FT
	goto lp
lx:
	F9 = m.G2
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(Ga))) = 0
	Gb = m.G2
	Gc = m.G2
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)))
	*(*int32)(unsafe.Add(a, uint32(Gb))) = Gd + 4
	Ge = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(Ge)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = ag
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = e8
	Gf = m.G2
	Gg = m.G2
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)))
	*(*int32)(unsafe.Add(a, uint32(Gf))) = Gh + 12
	jg = 0
	goto aa
lq:
	FW = m.G2
	FX = m.G2
	FY = *(*int32)(unsafe.Add(a, uint32(FX)))
	*(*int32)(unsafe.Add(a, uint32(FW))) = FY - 4
	FZ = m.G2
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	jd = F1
	goto lr
ls:
	m.StepsLeft = b - 1
	F3 = Fn6046(m, ag)
	a = m.M
	b = m.StepsLeft
	F4 = *(*int32)(unsafe.Add(a, _consts[9]))
	e8 = F3
	e9 = F4
	goto lt
lu:
	m.StepsLeft = b - 1
	F6 = Fn4341(m, ag, e8, e9)
	a = m.M
	b = m.StepsLeft
	F7 = m.G1
	if F7 == 1 {
		goto lx
	}
	jf = F6
	goto lv
lw:
	jg = jf
	goto aa
fb:
	m.StepsLeft = b - 1
	Gk = Fn4347(m, ck)
	a = m.M
	b = m.StepsLeft
	Gl = m.G1
	if Gl == 1 {
		d = h
		e = ck
		f = 92
		goto a
	}
	cl = Gk
	goto fc
fd:
	*(*int32)(unsafe.Add(a, _consts[23])) = cl
	goto fe
ff:
	fb = 0
	Go = m.G1
	if Go == 2 {
		goto ly
	}
	ah = 16830251
	jh = fb
	ji = fb
lz:
	Gw = m.G1
	if Gw == 2 {
		goto lA
	}
	jj = fb
lB:
	GD = m.G1
	if GD == 0 {
		goto lC
	}
	fd = jh
	fe = ji
lD:
	GG = m.G1
	jk = 0
	if base.B2i32(GG == jk)|base.B2i32(jj == jk) != 0 {
		goto lE
	}
	jl = ah
lF:
	GJ = m.G1
	if GJ == 0 {
		goto lG
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	GT = m.G1
	if GT == 1 {
		d = h
		e = cl
		f = 93
		goto a
	}
	cm = jm
	goto fg
ly:
	Gp = m.G2
	Gq = m.G2
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	*(*int32)(unsafe.Add(a, uint32(Gp))) = Gr - 12
	Gs = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(Gs)))
	Gt = *(*int32)(unsafe.Add(a, uint32(fc)))
	Gu = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	Gv = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	ah = Gt
	jh = Gv
	ji = Gu
	goto lz
lH:
	GK = m.G2
	GL = *(*int32)(unsafe.Add(a, uint32(GK)))
	*(*int32)(unsafe.Add(a, uint32(GL))) = 0
	GM = m.G2
	GN = m.G2
	GO = *(*int32)(unsafe.Add(a, uint32(GN)))
	*(*int32)(unsafe.Add(a, uint32(GM))) = GO + 4
	GP = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(GP)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = ah
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(ff)+8)) = fd
	GQ = m.G2
	GR = m.G2
	GS = *(*int32)(unsafe.Add(a, uint32(GR)))
	*(*int32)(unsafe.Add(a, uint32(GQ))) = GS + 12
	jm = 0
	goto ab
lA:
	Gx = m.G2
	Gy = m.G2
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)))
	*(*int32)(unsafe.Add(a, uint32(Gx))) = Gz - 4
	GA = m.G2
	GB = *(*int32)(unsafe.Add(a, uint32(GA)))
	GC = *(*int32)(unsafe.Add(a, uint32(GB)))
	jj = GC
	goto lB
lC:
	m.StepsLeft = b - 1
	GE = Fn6046(m, ah)
	a = m.M
	b = m.StepsLeft
	GF = *(*int32)(unsafe.Add(a, _consts[9]))
	fd = GE
	fe = GF
	goto lD
lE:
	m.StepsLeft = b - 1
	GH = Fn4341(m, ah, fd, fe)
	a = m.M
	b = m.StepsLeft
	GI = m.G1
	if GI == 1 {
		goto lH
	}
	jl = GH
	goto lF
lG:
	jm = jl
	goto ab
fh:
	m.StepsLeft = b - 1
	GV = Fn4347(m, cm)
	a = m.M
	b = m.StepsLeft
	GW = m.G1
	if GW == 1 {
		d = h
		e = cm
		f = 94
		goto a
	}
	cn = GV
	goto fi
fj:
	*(*int32)(unsafe.Add(a, _consts[24])) = cn
	goto fk
fl:
	fg = 0
	GZ = m.G1
	if GZ == 2 {
		goto lI
	}
	ai = 16821844
	jn = fg
	jo = fg
lJ:
	Ha = m.G1
	if Ha == 2 {
		goto lK
	}
	jp = fg
lL:
	Hh = m.G1
	if Hh == 0 {
		goto lM
	}
	fi = jn
	fj = jo
lN:
	Hk = m.G1
	jq = 0
	if base.B2i32(Hk == jq)|base.B2i32(jp == jq) != 0 {
		goto lO
	}
	jr = ai
lP:
	Hn = m.G1
	if Hn == 0 {
		goto lQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Hx = m.G1
	if Hx == 1 {
		d = h
		e = cn
		f = 95
		goto a
	}
	co = js
	goto fm
lI:
	G3 = m.G2
	G4 = m.G2
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)))
	*(*int32)(unsafe.Add(a, uint32(G3))) = G5 - 12
	G6 = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(G6)))
	G7 = *(*int32)(unsafe.Add(a, uint32(fh)))
	G8 = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	G9 = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	ai = G7
	jn = G9
	jo = G8
	goto lJ
lR:
	Ho = m.G2
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)))
	*(*int32)(unsafe.Add(a, uint32(Hp))) = 0
	Hq = m.G2
	Hr = m.G2
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)))
	*(*int32)(unsafe.Add(a, uint32(Hq))) = Hs + 4
	Ht = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(Ht)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = ai
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(fk)+8)) = fi
	Hu = m.G2
	Hv = m.G2
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	*(*int32)(unsafe.Add(a, uint32(Hu))) = Hw + 12
	js = 0
	goto ac
lK:
	Hb = m.G2
	Hc = m.G2
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)))
	*(*int32)(unsafe.Add(a, uint32(Hb))) = Hd - 4
	He = m.G2
	Hf = *(*int32)(unsafe.Add(a, uint32(He)))
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)))
	jp = Hg
	goto lL
lM:
	m.StepsLeft = b - 1
	Hi = Fn6046(m, ai)
	a = m.M
	b = m.StepsLeft
	Hj = *(*int32)(unsafe.Add(a, _consts[9]))
	fi = Hi
	fj = Hj
	goto lN
lO:
	m.StepsLeft = b - 1
	Hl = Fn4341(m, ai, fi, fj)
	a = m.M
	b = m.StepsLeft
	Hm = m.G1
	if Hm == 1 {
		goto lR
	}
	jr = Hl
	goto lP
lQ:
	js = jr
	goto ac
fn:
	m.StepsLeft = b - 1
	Hz = Fn4347(m, co)
	a = m.M
	b = m.StepsLeft
	HA = m.G1
	if HA == 1 {
		d = h
		e = co
		f = 96
		goto a
	}
	cp = Hz
	goto fo
fp:
	*(*int32)(unsafe.Add(a, _consts[25])) = cp
	goto fq
fr:
	fl = 0
	HD = m.G1
	if HD == 2 {
		goto lS
	}
	aj = 16778519
	jt = fl
	ju = fl
lT:
	HL = m.G1
	if HL == 2 {
		goto lU
	}
	jv = fl
lV:
	HS = m.G1
	if HS == 0 {
		goto lW
	}
	fn = jt
	fo = ju
lX:
	HV = m.G1
	jw = 0
	if base.B2i32(HV == jw)|base.B2i32(jv == jw) != 0 {
		goto lY
	}
	jx = aj
lZ:
	HY = m.G1
	if HY == 0 {
		goto l0
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	H8 = m.G1
	if H8 == 1 {
		d = h
		e = cp
		f = 97
		goto a
	}
	cq = jy
	goto fs
lS:
	HE = m.G2
	HF = m.G2
	HG = *(*int32)(unsafe.Add(a, uint32(HF)))
	*(*int32)(unsafe.Add(a, uint32(HE))) = HG - 12
	HH = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(HH)))
	HI = *(*int32)(unsafe.Add(a, uint32(fm)))
	HJ = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	HK = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	aj = HI
	jt = HK
	ju = HJ
	goto lT
l1:
	HZ = m.G2
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)))
	*(*int32)(unsafe.Add(a, uint32(H0))) = 0
	H1 = m.G2
	H2 = m.G2
	H3 = *(*int32)(unsafe.Add(a, uint32(H2)))
	*(*int32)(unsafe.Add(a, uint32(H1))) = H3 + 4
	H4 = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(H4)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = aj
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = fn
	H5 = m.G2
	H6 = m.G2
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)))
	*(*int32)(unsafe.Add(a, uint32(H5))) = H7 + 12
	jy = 0
	goto ad
lU:
	HM = m.G2
	HN = m.G2
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	*(*int32)(unsafe.Add(a, uint32(HM))) = HO - 4
	HP = m.G2
	HQ = *(*int32)(unsafe.Add(a, uint32(HP)))
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)))
	jv = HR
	goto lV
lW:
	m.StepsLeft = b - 1
	HT = Fn6046(m, aj)
	a = m.M
	b = m.StepsLeft
	HU = *(*int32)(unsafe.Add(a, _consts[9]))
	fn = HT
	fo = HU
	goto lX
lY:
	m.StepsLeft = b - 1
	HW = Fn4341(m, aj, fn, fo)
	a = m.M
	b = m.StepsLeft
	HX = m.G1
	if HX == 1 {
		goto l1
	}
	jx = HW
	goto lZ
l0:
	jy = jx
	goto ad
ft:
	m.StepsLeft = b - 1
	Ia = Fn4347(m, cq)
	a = m.M
	b = m.StepsLeft
	Ib = m.G1
	if Ib == 1 {
		d = h
		e = cq
		f = 98
		goto a
	}
	cr = Ia
	goto fu
fv:
	*(*int32)(unsafe.Add(a, _consts[26])) = cr
	goto fw
fx:
	fq = 0
	Ie = m.G1
	if Ie == 2 {
		goto l2
	}
	ak = 16828423
	jz = fq
	jA = fq
l3:
	Im = m.G1
	if Im == 2 {
		goto l4
	}
	jB = fq
l5:
	It = m.G1
	if It == 0 {
		goto l6
	}
	fs = jz
	ft = jA
l7:
	Iw = m.G1
	jC = 0
	if base.B2i32(Iw == jC)|base.B2i32(jB == jC) != 0 {
		goto l8
	}
	jD = ak
l9:
	Iz = m.G1
	if Iz == 0 {
		goto ma
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	IJ = m.G1
	if IJ == 1 {
		d = h
		e = cr
		f = 99
		goto a
	}
	cs = jE
	goto fy
l2:
	If = m.G2
	Ig = m.G2
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)))
	*(*int32)(unsafe.Add(a, uint32(If))) = Ih - 12
	Ii = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(Ii)))
	Ij = *(*int32)(unsafe.Add(a, uint32(fr)))
	Ik = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	Il = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	ak = Ij
	jz = Il
	jA = Ik
	goto l3
mb:
	IA = m.G2
	IB = *(*int32)(unsafe.Add(a, uint32(IA)))
	*(*int32)(unsafe.Add(a, uint32(IB))) = 0
	IC = m.G2
	ID = m.G2
	IE = *(*int32)(unsafe.Add(a, uint32(ID)))
	*(*int32)(unsafe.Add(a, uint32(IC))) = IE + 4
	IF = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(IF)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = ak
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = fs
	IG = m.G2
	IH = m.G2
	II = *(*int32)(unsafe.Add(a, uint32(IH)))
	*(*int32)(unsafe.Add(a, uint32(IG))) = II + 12
	jE = 0
	goto ae
l4:
	In = m.G2
	Io = m.G2
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
	*(*int32)(unsafe.Add(a, uint32(In))) = Ip - 4
	Iq = m.G2
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)))
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)))
	jB = Is
	goto l5
l6:
	m.StepsLeft = b - 1
	Iu = Fn6046(m, ak)
	a = m.M
	b = m.StepsLeft
	Iv = *(*int32)(unsafe.Add(a, _consts[9]))
	fs = Iu
	ft = Iv
	goto l7
l8:
	m.StepsLeft = b - 1
	Ix = Fn4341(m, ak, fs, ft)
	a = m.M
	b = m.StepsLeft
	Iy = m.G1
	if Iy == 1 {
		goto mb
	}
	jD = Ix
	goto l9
ma:
	jE = jD
	goto ae
fz:
	m.StepsLeft = b - 1
	IL = Fn4347(m, cs)
	a = m.M
	b = m.StepsLeft
	IM = m.G1
	if IM == 1 {
		d = h
		e = cs
		f = 100
		goto a
	}
	ct = IL
	goto fA
fB:
	*(*int32)(unsafe.Add(a, _consts[27])) = ct
	goto fC
fD:
	fv = 0
	IP = m.G1
	if IP == 2 {
		goto mc
	}
	al = 16828455
	jF = fv
	jG = fv
md:
	IX = m.G1
	if IX == 2 {
		goto me
	}
	jH = fv
mf:
	I4 = m.G1
	if I4 == 0 {
		goto mg
	}
	fx = jF
	fy = jG
mh:
	I7 = m.G1
	jI = 0
	if base.B2i32(I7 == jI)|base.B2i32(jH == jI) != 0 {
		goto mi
	}
	jJ = al
mj:
	Ja = m.G1
	if Ja == 0 {
		goto mk
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Jk = m.G1
	if Jk == 1 {
		d = h
		e = ct
		f = 101
		goto a
	}
	cu = jK
	goto fE
mc:
	IQ = m.G2
	IR = m.G2
	IS = *(*int32)(unsafe.Add(a, uint32(IR)))
	*(*int32)(unsafe.Add(a, uint32(IQ))) = IS - 12
	IT = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(IT)))
	IU = *(*int32)(unsafe.Add(a, uint32(fw)))
	IV = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	IW = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	al = IU
	jF = IW
	jG = IV
	goto md
ml:
	Jb = m.G2
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	*(*int32)(unsafe.Add(a, uint32(Jc))) = 0
	Jd = m.G2
	Je = m.G2
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)))
	*(*int32)(unsafe.Add(a, uint32(Jd))) = Jf + 4
	Jg = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(Jg)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = al
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = fx
	Jh = m.G2
	Ji = m.G2
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)))
	*(*int32)(unsafe.Add(a, uint32(Jh))) = Jj + 12
	jK = 0
	goto af
me:
	IY = m.G2
	IZ = m.G2
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)))
	*(*int32)(unsafe.Add(a, uint32(IY))) = I0 - 4
	I1 = m.G2
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)))
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)))
	jH = I3
	goto mf
mg:
	m.StepsLeft = b - 1
	I5 = Fn6046(m, al)
	a = m.M
	b = m.StepsLeft
	I6 = *(*int32)(unsafe.Add(a, _consts[9]))
	fx = I5
	fy = I6
	goto mh
mi:
	m.StepsLeft = b - 1
	I8 = Fn4341(m, al, fx, fy)
	a = m.M
	b = m.StepsLeft
	I9 = m.G1
	if I9 == 1 {
		goto ml
	}
	jJ = I8
	goto mj
mk:
	jK = jJ
	goto af
fF:
	m.StepsLeft = b - 1
	Jm = Fn4347(m, cu)
	a = m.M
	b = m.StepsLeft
	Jn = m.G1
	if Jn == 1 {
		d = h
		e = cu
		f = 102
		goto a
	}
	cv = Jm
	goto fG
fH:
	*(*int32)(unsafe.Add(a, _consts[28])) = cv
	goto fI
fJ:
	fA = 0
	Jq = m.G1
	if Jq == 2 {
		goto mm
	}
	am = 16847702
	jL = fA
	jM = fA
mn:
	Jy = m.G1
	if Jy == 2 {
		goto mo
	}
	jN = fA
mp:
	JF = m.G1
	if JF == 0 {
		goto mq
	}
	fC = jL
	fD = jM
mr:
	JI = m.G1
	jO = 0
	if base.B2i32(JI == jO)|base.B2i32(jN == jO) != 0 {
		goto ms
	}
	jP = am
mt:
	JL = m.G1
	if JL == 0 {
		goto mu
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	JV = m.G1
	if JV == 1 {
		d = h
		e = cv
		f = 103
		goto a
	}
	cw = jQ
	goto fK
mm:
	Jr = m.G2
	Js = m.G2
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)))
	*(*int32)(unsafe.Add(a, uint32(Jr))) = Jt - 12
	Ju = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(Ju)))
	Jv = *(*int32)(unsafe.Add(a, uint32(fB)))
	Jw = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	Jx = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	am = Jv
	jL = Jx
	jM = Jw
	goto mn
mv:
	JM = m.G2
	JN = *(*int32)(unsafe.Add(a, uint32(JM)))
	*(*int32)(unsafe.Add(a, uint32(JN))) = 0
	JO = m.G2
	JP = m.G2
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)))
	*(*int32)(unsafe.Add(a, uint32(JO))) = JQ + 4
	JR = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(JR)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = am
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(fE)+8)) = fC
	JS = m.G2
	JT = m.G2
	JU = *(*int32)(unsafe.Add(a, uint32(JT)))
	*(*int32)(unsafe.Add(a, uint32(JS))) = JU + 12
	jQ = 0
	goto ag
mo:
	Jz = m.G2
	JA = m.G2
	JB = *(*int32)(unsafe.Add(a, uint32(JA)))
	*(*int32)(unsafe.Add(a, uint32(Jz))) = JB - 4
	JC = m.G2
	JD = *(*int32)(unsafe.Add(a, uint32(JC)))
	JE = *(*int32)(unsafe.Add(a, uint32(JD)))
	jN = JE
	goto mp
mq:
	m.StepsLeft = b - 1
	JG = Fn6046(m, am)
	a = m.M
	b = m.StepsLeft
	JH = *(*int32)(unsafe.Add(a, _consts[9]))
	fC = JG
	fD = JH
	goto mr
ms:
	m.StepsLeft = b - 1
	JJ = Fn4341(m, am, fC, fD)
	a = m.M
	b = m.StepsLeft
	JK = m.G1
	if JK == 1 {
		goto mv
	}
	jP = JJ
	goto mt
mu:
	jQ = jP
	goto ag
fL:
	m.StepsLeft = b - 1
	JX = Fn4347(m, cw)
	a = m.M
	b = m.StepsLeft
	JY = m.G1
	if JY == 1 {
		d = h
		e = cw
		f = 104
		goto a
	}
	cx = JX
	goto fM
fN:
	*(*int32)(unsafe.Add(a, _consts[29])) = cx
	goto fO
fP:
	fF = 0
	J1 = m.G1
	if J1 == 2 {
		goto mw
	}
	an = 16828923
	jR = fF
	jS = fF
mx:
	J9 = m.G1
	if J9 == 2 {
		goto my
	}
	jT = fF
mz:
	Kg = m.G1
	if Kg == 0 {
		goto mA
	}
	fH = jR
	fI = jS
mB:
	Kj = m.G1
	jU = 0
	if base.B2i32(Kj == jU)|base.B2i32(jT == jU) != 0 {
		goto mC
	}
	jV = an
mD:
	Km = m.G1
	if Km == 0 {
		goto mE
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Kw = m.G1
	if Kw == 1 {
		d = h
		e = cx
		f = 105
		goto a
	}
	cy = jW
	goto fQ
mw:
	J2 = m.G2
	J3 = m.G2
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)))
	*(*int32)(unsafe.Add(a, uint32(J2))) = J4 - 12
	J5 = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(J5)))
	J6 = *(*int32)(unsafe.Add(a, uint32(fG)))
	J7 = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	J8 = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	an = J6
	jR = J8
	jS = J7
	goto mx
mF:
	Kn = m.G2
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)))
	*(*int32)(unsafe.Add(a, uint32(Ko))) = 0
	Kp = m.G2
	Kq = m.G2
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)))
	*(*int32)(unsafe.Add(a, uint32(Kp))) = Kr + 4
	Ks = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(Ks)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = an
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(fJ)+8)) = fH
	Kt = m.G2
	Ku = m.G2
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	*(*int32)(unsafe.Add(a, uint32(Kt))) = Kv + 12
	jW = 0
	goto ah
my:
	Ka = m.G2
	Kb = m.G2
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)))
	*(*int32)(unsafe.Add(a, uint32(Ka))) = Kc - 4
	Kd = m.G2
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)))
	jT = Kf
	goto mz
mA:
	m.StepsLeft = b - 1
	Kh = Fn6046(m, an)
	a = m.M
	b = m.StepsLeft
	Ki = *(*int32)(unsafe.Add(a, _consts[9]))
	fH = Kh
	fI = Ki
	goto mB
mC:
	m.StepsLeft = b - 1
	Kk = Fn4341(m, an, fH, fI)
	a = m.M
	b = m.StepsLeft
	Kl = m.G1
	if Kl == 1 {
		goto mF
	}
	jV = Kk
	goto mD
mE:
	jW = jV
	goto ah
fR:
	m.StepsLeft = b - 1
	Ky = Fn4347(m, cy)
	a = m.M
	b = m.StepsLeft
	Kz = m.G1
	if Kz == 1 {
		d = h
		e = cy
		f = 106
		goto a
	}
	cz = Ky
	goto fS
fT:
	*(*int32)(unsafe.Add(a, _consts[30])) = cz
	goto fU
fV:
	fK = 0
	KC = m.G1
	if KC == 2 {
		goto mG
	}
	ao = 16790083
	jX = fK
	jY = fK
mH:
	KK = m.G1
	if KK == 2 {
		goto mI
	}
	jZ = fK
mJ:
	KR = m.G1
	if KR == 0 {
		goto mK
	}
	fM = jX
	fN = jY
mL:
	KU = m.G1
	j0 = 0
	if base.B2i32(KU == j0)|base.B2i32(jZ == j0) != 0 {
		goto mM
	}
	j1 = ao
mN:
	KX = m.G1
	if KX == 0 {
		goto mO
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	K7 = m.G1
	if K7 == 1 {
		d = h
		e = cz
		f = 107
		goto a
	}
	cA = j2
	goto fW
mG:
	KD = m.G2
	KE = m.G2
	KF = *(*int32)(unsafe.Add(a, uint32(KE)))
	*(*int32)(unsafe.Add(a, uint32(KD))) = KF - 12
	KG = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(KG)))
	KH = *(*int32)(unsafe.Add(a, uint32(fL)))
	KI = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	KJ = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	ao = KH
	jX = KJ
	jY = KI
	goto mH
mP:
	KY = m.G2
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)))
	*(*int32)(unsafe.Add(a, uint32(KZ))) = 0
	K0 = m.G2
	K1 = m.G2
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)))
	*(*int32)(unsafe.Add(a, uint32(K0))) = K2 + 4
	K3 = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(K3)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = ao
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = fN
	*(*int32)(unsafe.Add(a, uint32(fO)+8)) = fM
	K4 = m.G2
	K5 = m.G2
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)))
	*(*int32)(unsafe.Add(a, uint32(K4))) = K6 + 12
	j2 = 0
	goto ai
mI:
	KL = m.G2
	KM = m.G2
	KN = *(*int32)(unsafe.Add(a, uint32(KM)))
	*(*int32)(unsafe.Add(a, uint32(KL))) = KN - 4
	KO = m.G2
	KP = *(*int32)(unsafe.Add(a, uint32(KO)))
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)))
	jZ = KQ
	goto mJ
mK:
	m.StepsLeft = b - 1
	KS = Fn6046(m, ao)
	a = m.M
	b = m.StepsLeft
	KT = *(*int32)(unsafe.Add(a, _consts[9]))
	fM = KS
	fN = KT
	goto mL
mM:
	m.StepsLeft = b - 1
	KV = Fn4341(m, ao, fM, fN)
	a = m.M
	b = m.StepsLeft
	KW = m.G1
	if KW == 1 {
		goto mP
	}
	j1 = KV
	goto mN
mO:
	j2 = j1
	goto ai
fX:
	m.StepsLeft = b - 1
	K9 = Fn4347(m, cA)
	a = m.M
	b = m.StepsLeft
	La = m.G1
	if La == 1 {
		d = h
		e = cA
		f = 108
		goto a
	}
	fP = K9
	goto fY
fZ:
	*(*int32)(unsafe.Add(a, _consts[31])) = fP
	*(*int32)(unsafe.Add(a, _consts[32])) = 2
	*(*int32)(unsafe.Add(a, _consts[33])) = 1
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	goto f0
f1:
	cB = 0
	Ld = m.G1
	if Ld == 2 {
		goto mQ
	}
	ap = 16836311
	j3 = cB
	j4 = cB
	j5 = cB
mR:
	Lm = m.G1
	if Lm == 2 {
		goto mS
	}
	fQ = cB
mT:
	Lt = m.G1
	if Lt == 0 {
		goto mU
	}
	fR = j3
	fS = j4
	fT = j5
mV:
	Lw = m.G1
	j6 = 0
	if base.B2i32(Lw == j6)|base.B2i32(fQ == j6) != 0 {
		goto mW
	}
	fU = ap
mX:
	Lz = m.G1
	if base.B2i32(Lz == 0)|base.B2i32(fQ == 1) != 0 {
		goto mY
	}
mZ:
	LC = m.G1
	if LC == 0 {
		goto m0
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	LM = m.G1
	if LM == 1 {
		d = h
		e = fP
		f = 109
		goto a
	}
	goto f2
mQ:
	Le = m.G2
	Lf = m.G2
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)))
	*(*int32)(unsafe.Add(a, uint32(Le))) = Lg - 16
	Lh = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(Lh)))
	Li = *(*int32)(unsafe.Add(a, uint32(cC)))
	Lj = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	Lk = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	Ll = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ap = Li
	j3 = Ll
	j4 = Lj
	j5 = Lk
	goto mR
ak:
	LD = m.G2
	LE = *(*int32)(unsafe.Add(a, uint32(LD)))
	*(*int32)(unsafe.Add(a, uint32(LE))) = j9
	LF = m.G2
	LG = m.G2
	LH = *(*int32)(unsafe.Add(a, uint32(LG)))
	*(*int32)(unsafe.Add(a, uint32(LF))) = LH + 4
	LI = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(LI)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = j8
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = fR
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = fS
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = fT
	LJ = m.G2
	LK = m.G2
	LL = *(*int32)(unsafe.Add(a, uint32(LK)))
	*(*int32)(unsafe.Add(a, uint32(LJ))) = LL + 16
	goto aj
mS:
	Ln = m.G2
	Lo = m.G2
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)))
	*(*int32)(unsafe.Add(a, uint32(Ln))) = Lp - 4
	Lq = m.G2
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)))
	fQ = Ls
	goto mT
mU:
	Lu = m.G0
	v = Lu - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	kc = 0
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = kc
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = kc
	m.StepsLeft = b - 1
	Lv = Fn6046(m, ap)
	a = m.M
	b = m.StepsLeft
	fR = v
	fS = v + 8
	fT = Lv
	goto mV
mW:
	j7 = 0
	m.StepsLeft = b - 1
	Lx = Fn3986(m, fS, ap, fT, j7)
	a = m.M
	b = m.StepsLeft
	Ly = m.G1
	if Ly == 1 {
		j8 = ap
		j9 = j7
		goto ak
	}
	fU = Lx
	goto mX
mY:
	fV = 1
	m.StepsLeft = b - 1
	LA = Fn2508(m, fU, fV)
	a = m.M
	b = m.StepsLeft
	LB = m.G1
	if LB == fV {
		j8 = fU
		j9 = fV
		goto ak
	}
	goto mZ
m0:
	m.G0 = fR + 32
	goto aj
}
func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, x7, x8, x9, ya, yb, be, yc, yd, ye, yf, yg, yh, yi, yj, yk int32
	var o, p, j, i, k, l, s, t, nt, yl, ym, yn, yo, yp, yq, yr int32
	var w, ys, dD, yt, nu, nv, nw, yu, nx, ny, yv, cS, yw, yx, nz, nA int32
	var yy, nB, nC, nD, yz, gQ, nE, nF, A, yA, yB, yC, yD, nG, yE, yF int32
	var yG, yH, nH, nI, yI, nJ, yJ, yK, yL, yM, yN, yO, yP, yQ, q, yR int32
	var yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7 int32
	var y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi, zj, aU, nK, nL, bf int32
	var nM, ck, gR, dE, nN, nO, nP, cl, e, nQ, dF, D, dG, dH, u, dI int32
	var v, aV, bg, bh, dJ, dK, ad, nR, nS, zk, zl, zm, zn, zo, zp, zq int32
	var P, zr, zs, dL, nT, nU, gS, nV, dM, nW, nX, c, d, bP, cT, n int32
	var x, z, E, F, zt, gT, zu, nY, zv, dN, dO, zw, nZ, n0, zx, zy int32
	var zz, zA, zB, dP, zC, zD, zE, zF, dQ, gU, gV, gW, zG, zH, zI, zJ int32
	var zK, zL, zM, gX, zN, n1, n2, zO, zP, cU, zQ, zR, zS, n3, zT, gY int32
	var zU, n4, n5, zV, zW, zX, zY, zZ, z0, dR, z1, z2, z3, n6, z4, n7 int32
	var n8, n9, z5, oa, f, aW, z6, ob, by, dS, cV, bi, K, dT, dU, dV int32
	var oc, gZ, g0, g1, od, g2, oe, of, og, g3, g4, oh, oi, oj, ok, ol int32
	var g5, om, g6, on, g7, dW, dX, g8, oo, op, oq, or, os, g9, ha, hb int32
	var ot, ou, cm, ov, ow, bz, dY, hc, ox, hd, he, oy, z7, oz, oA, hf int32
	var oB, hg, oC, hh, dZ, d0, z8, hi, z9, oD, Aa, oE, Ab, oF, oG, d1 int32
	var oH, cn, hj, bQ, cW, cX, hk, oI, oJ, oK, hl, oL, oM, oN, d2, oO int32
	var Ac, oP, hm, oQ, oR, cY, bR, oS, Ad, d3, oT, oU, Ae, oV, Af, hn int32
	var Ag, oW, oX, co, cp, cq, cr, ho, d4, hp, hq, hr, h, cZ, G, hs int32
	var bA, aX, aY, Ah, c0, d5, c1, c2, c3, c4, Ai, Aj, oY, Ak, d6, Al int32
	var Am, An, Ao, Ap, Aq, Ar, d7, d8, d9, ea, eb, ec, As, At, ed, ee int32
	var ef, eg, eh, ei, Au, oZ, o0, o1, o2, ht, hu, Av, hv, ej, ek, el int32
	var o3, hw, hx, hy, o4, hz, o5, o6, o7, hA, hB, o8, o9, pa, pb, pc int32
	var hC, pd, hD, pe, hE, em, en, hF, pf, pg, ph, pi, pj, hG, hH, hI int32
	var pk, pl, pm, pn, bB, eo, hJ, po, hK, hL, pp, Aw, pq, pr, hM, ps int32
	var hN, pt, hO, ep, eq, Ax, hP, Ay, pu, Az, pv, AA, pw, px, er, py int32
	var cs, pz, c5, c6, hQ, pA, pB, pC, pD, pE, es, pF, AB, hR, hS, bS int32
	var pG, AC, et, pH, pI, AD, pJ, AE, pK, AF, pL, pM, c7, eu, c8, c9 int32
	var bC, da, db, AG, AH, AI, ev, AJ, AK, AL, AM, AN, AO, AP, ew, ex int32
	var ey, ez, eA, eB, eC, eD, AQ, AR, eE, pN, eF, eG, pO, eH, eI, eJ int32
	var AS, dc, AT, pP, pQ, pR, pS, pT, pU, pV, pW, pX, dd, eK, de, AU int32
	var bT, ct, df, hT, pY, pZ, eL, AV, eM, eN, AW, p0, eO, p1, p2, p3 int32
	var hU, eP, p4, AX, p5, eQ, AY, p6, p7, dg, p8, AZ, p9, bU, qa, A0 int32
	var eR, qb, qc, A1, qd, A2, hV, A3, qe, qf, hW, qg, qh, qi, qj, qk int32
	var ql, qm, bD, bV, bE, bF, bG, H, bH, bI, bJ, A4, A5, qn, eS, g int32
	var bj, dh, bK, di, eT, bL, bM, dj, dk, dl, A6, A7, A8, eU, A9, Ba int32
	var Bb, Bc, Bd, Be, Bf, eV, eW, eX, eY, eZ, e0, Bg, Bh, qo, qp, qq int32
	var qr, qs, qt, Bi, hX, hY, bW, e1, e2, e3, qu, hZ, h0, h1, qv, h2 int32
	var qw, h3, h4, h5, qx, qy, qz, qA, bk, h6, h7, qB, qC, h8, h9, Bj int32
	var qD, qE, ia, qF, ib, qG, ic, e4, e5, Bk, id, Bl, qH, Bm, qI, Bn int32
	var qJ, qK, e6, qL, qM, e7, qN, qO, ie, bX, e8, e9, fa, qP, ig, ih int32
	var ii, qQ, ij, qR, ik, il, im, qS, qT, qU, qV, bl, in, io, qW, qX int32
	var ip, iq, Bo, qY, qZ, ir, q0, is, q1, it, fb, fc, Bp, iu, Bq, q2 int32
	var Br, q3, Bs, q4, q5, fd, q6, q7, fe, q8, iv, iw, bY, ff, fg, fh int32
	var q9, ix, iy, iz, ra, iA, rb, iB, iC, iD, rc, rd, re, rf, bm, iE int32
	var iF, rg, rh, iG, iH, Bt, ri, rj, iI, rk, iJ, rl, iK, fi, fj, Bu int32
	var iL, Bv, rm, Bw, rn, Bx, ro, rp, fk, rq, rr, fl, rs, rt, y, dm int32
	var Q, fm, dn, do, dp, dq, dr, ds, By, Bz, BA, fn, BB, BC, BD, BE int32
	var BF, BG, BH, fo, fp, fq, fr, fs, ft, BI, BJ, ru, rv, rw, rx, ry int32
	var rz, BK, C, fu, iM, iN, bZ, fv, fw, fx, rA, iO, iP, iQ, rB, iR int32
	var rC, iS, iT, iU, rD, rE, rF, rG, bn, iV, iW, rH, rI, iX, iY, BL int32
	var rJ, rK, iZ, rL, i0, rM, i1, fy, fz, BM, i2, BN, rN, BO, rO, BP int32
	var rP, rQ, fA, rR, rS, fB, rT, rU, aZ, i3, bo, b0, fC, fD, fE, rV int32
	var i4, i5, i6, rW, i7, rX, i8, i9, ja, rY, rZ, dt, r0, r1, bp, jb int32
	var jc, r2, r3, jd, je, BQ, r4, r5, jf, r6, jg, r7, jh, fF, fG, BR int32
	var ji, BS, r8, BT, r9, BU, sa, sb, fH, sc, sd, fI, jj, jk, a0, jl int32
	var bq, b1, fJ, fK, fL, se, jm, jn, jo, sf, jp, sg, jq, jr, js, sh int32
	var si, du, sj, sk, br, jt, sl, sm, ju, jv, BV, sn, so, jw, sp, jx int32
	var sq, jy, fM, fN, BW, jz, BX, sr, BY, ss, BZ, st, su, fO, sv, fP int32
	var jA, B0, sw, sx, sy, I, L, fQ, fR, fS, sz, jB, jC, jD, sA, sB int32
	var sC, sD, sE, sF, jE, jF, sG, sH, sI, sJ, sK, jG, sL, jH, sM, jI int32
	var fT, fU, jJ, sN, sO, sP, sQ, sR, jK, jL, jM, sS, sT, cu, sU, bN int32
	var jN, sV, jO, jP, sW, B1, sX, sY, jQ, sZ, jR, s0, jS, fV, fW, B2 int32
	var jT, B3, s1, B4, s2, B5, s3, s4, fX, s5, s6, jU, jV, a1, jW, bs int32
	var b2, fY, fZ, f0, s7, jX, jY, jZ, s8, j0, s9, j1, j2, j3, ta, tb int32
	var dv, tc, td, bt, j4, te, tf, j5, j6, B6, tg, th, j7, ti, j8, tj int32
	var j9, f1, f2, B7, ka, B8, tk, B9, tl, Ca, tm, tn, f3, to, tp, tq int32
	var tr, kb, ts, f4, dw, tt, tu, tv, kc, tw, tx, ty, kd, tz, Cb, f5 int32
	var dx, tA, tB, tC, ke, tD, kf, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, kr, ks, kt, ku, kv, kw, Cc, tE, Cd, Ce, Cf, Cg, Ch, tF int32
	var Ci, Cj, kx, tG, Ck, Cl, Cm, Cn, Co, Cp, Cq, tH, Cr, Cs, f6, Ct int32
	var ky, kz, Cu, tI, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, tJ, CD, CE, CF int32
	var CG, CH, kA, kB, kC, kD, kE, kF, kG, kH, tK, kI, kJ, kK, tL, tM int32
	var kL, tN, kM, kN, kO, kP, tO, kQ, kR, tP, kS, tQ, tR, kT, tS, kU int32
	var tT, tU, tV, tW, tX, tY, kV, tZ, t0, CI, t1, CJ, CK, CL, CM, CN int32
	var t2, CO, CP, kW, t3, CQ, CR, CS, CT, CU, CV, CW, t4, CX, CY, f7 int32
	var CZ, kX, kY, C0, t5, C1, C2, C3, C4, C5, C6, C7, C8, t6, C9, Da int32
	var Db, Dc, Dd, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, dy, la int32
	var lb, lc, ld, le, t7, lf, lg, lh, De, t8, t9, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, f8, f9, lr, ls, lt, lu, lv, lw, ua, ga, lx, ly int32
	var Df, ub, uc, ud, ue, b3, b4, b5, b6, b7, b8, b9, ca, cb, lz, lA int32
	var lB, dz, cc, cv, gb, gc, lC, lD, lE, cd, Dg, uf, gd, lF, lG, lH int32
	var lI, lJ, lK, lL, lM, lN, lO, ug, uh, ui, lP, lQ, lR, lS, lT, lU int32
	var lV, lW, lX, Dh, lY, lZ, l8, l9, ma, mb, mc, md, me, uj, uk, mf int32
	var mg, mh, mi, mj, mk, ge, ml, mm, Di, ul, um, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, gf, cF, bu, ce, cf, cG, cH, cI, cJ, Dj, un, gg int32
	var mn, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bO, cg, bv, cK, cL int32
	var ch, bc, Dk, uo, up, mo, uq, ur, gh, dA, us, ut, uu, mp, uv, uw int32
	var ux, mq, gi, mr, R, S, T, U, V, W, X, Y, J, Z, aa, Dl int32
	var Dm, uy, ms, uz, uA, Dn, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, Do, Dp int32
	var Dq, Dr, Ds, Dt, r, Du, Dv, Dw, mt, mu, mv, mw, mx, my, mz, mA int32
	var mB, uB, Dx, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, Dy, ab, ci int32
	var bd, ac, cM, cN, gj, gk, gl, gm, Dz, uM, uN, cO, uO, bw, mC, mD int32
	var cj, uP, mE, dB, uQ, uR, mF, gn, uS, mG, uT, uU, DA, uV, mH, uW int32
	var DB, gp, uX, uY, uZ, u0, DC, DD, DE, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, DF, DG, DH, DI, DJ, DK, bx, DL, DM, DN int32
	var u1, DO, DP, N, O, mI, u2, DQ, DR, u3, DS, DT, u4, u5, mJ, u6 int64
	var DU, DV, u7, cP, u8, DW, u9, va, mK, vb, DX, vc, gA, DY, vd, DZ int64
	var ve, D0, vf, vg, vh, vi, D1, vj, vk, mL, mM, vl, D2, D3, vm, D4 int64
	var D5, vn, vo, mN, vp, D6, D7, vq, cQ, vr, D8, vs, vt, mO, vu, D9 int64
	var vv, gB, Ea, vw, Eb, vx, Ec, vy, vz, vA, vB, Ed, vC, vD, mP, mQ int64
	var vE, Ee, Ef, vF, Eg, Eh, vG, vH, mR, vI, Ei, Ej, vJ, gC, vK, Ek int64
	var vL, vM, mS, vN, mT, vO, El, Em, vP, En, Eo, vQ, vR, mU, vS, Ep int64
	var Eq, vT, gD, vU, Er, vV, vW, mV, vX, mW, vY, Es, Et, vZ, Eu, Ev int64
	var v0, v1, mX, v2, Ew, Ex, v3, gE, v4, Ey, v5, v6, mY, v7, mZ, v8 int64
	var Ez, EA, v9, EB, EC, wa, wb, m0, wc, ED, EE, wd, gF, we, EF, wf int64
	var wg, m1, wh, m2, wi, EG, EH, wj, EI, EJ, wk, wl, m3, wm, EK, EL int64
	var wn, gG, wo, EM, wp, wq, m4, wr, m5, ws, EN, EO, wt, EP, EQ, wu int64
	var wv, m6, ww, ER, ES, wx, gH, wy, ET, wz, wA, wB, m7, wC, EU, EV int64
	var wD, EW, EX, wE, wF, m8, wG, EY, EZ, wH, cR, wI, E0, wJ, wK, m9 int64
	var wL, E1, wM, gI, E2, wN, E3, wO, E4, wP, wQ, wR, wS, E5, wT, wU int64
	var na, nb, wV, E6, E7, wW, E8, E9, wX, wY, nc, wZ, Fa, Fb, w0, gJ int64
	var w1, Fc, w2, w3, w4, gK, w5, w6, w7, Fd, w8, Fe, w9, xa, Ff, xb int64
	var Fg, xc, nd, gL, xd, xe, xf, Fh, xg, Fi, xh, xi, Fj, xj, Fk, xk int64
	var ne, nf, ng, nh, ni, nj, gM, Fl, nk, nl, Fm, xl, xm, dC, nm, xn int64
	var Fn, xo, xp, nn, xq, no, xr, Fo, xs, xt, Fp, xu, xv, gN, xw, Fq int64
	var xx, xy, np, xz, xA, xB, Fr, xC, Fs, xD, xE, Ft, xF, Fu, xG, gO int64
	var xH, Fv, xI, xJ, Fw, xK, gP, xL, Fx, xM, xN, aS, aT, Fy, xO, xP int64
	var xQ, nq, Fz, xR, xS, xT, nr, xU, FA, xV, xW, FB, xX, xY, xZ, x0 int64
	var x1, ns, FC, x2, x3, FD, x4, x5, x6 int64
	_ = DA
	B = 0
	u1 = 0
	x7 = m.G1
	if x7 == 2 {
		goto ad
	}
	o = l0
	p = l1
	j = l2
	i = l3
	k = l4
	l = l5
	s = l6
	t = l7
	nt = B
ae:
	yl = m.G1
	if yl == 2 {
		goto af
	}
	w = B
ag:
	ys = m.G1
	if ys != 0 {
		goto ah
	}
	dD = base.B2i32(uint32(i) < 70)
ai:
	yt = m.G1
	if yt == 0 {
		goto aj
	}
	nE = B
	nF = B
	A = dD
ak:
	yA = m.G1
	if yA == 0 {
		goto al
	}
am:
	yD = m.G1
	nG = 0
	if base.B2i32(yD == nG)|base.B2i32(w == nG) != 0 {
		goto an
	}
ao:
	yF = m.G1
	if yF == 0 {
		goto ap
	}
C:
	yG = m.G1
	yH = m.G1
	if yH != 0 {
		goto aq
	}
	nH = base.B2i32(uint32(A) < uint32(i))
ar:
	if nH != 0 {
		goto as
	}
	nI = 1
at:
	if nI != 0 {
		goto au
	}
av:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(w == 2) != 0 {
		goto aw
	}
	uC = o
	uD = p
	uE = j
	uF = i
	uG = k
	uH = l
	uI = s
	uJ = t
	uK = A
	uL = w
ax:
	Dy = m.G1
	if Dy == 0 {
		goto ay
	}
	ab = uC
	ci = uD
	bd = uE
	ac = uF
	cM = uG
	cN = uH
	gj = uI
	gk = uJ
	gl = uK
	gm = uL
m:
	Dz = m.G1
	if Dz == 0 {
		goto az
	}
aA:
	DD = m.G1
	if base.B2i32(DD == 0)|base.B2i32(gm == 3) != 0 {
		goto aB
	}
D:
	m.StepsLeft = b
	return
ad:
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya - 36
	yb = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(yb)))
	yc = *(*int32)(unsafe.Add(a, uint32(be)))
	yd = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ye = *(*int32)(unsafe.Add(a, uint32(be)+8))
	yf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	yg = *(*int32)(unsafe.Add(a, uint32(be)+16))
	yh = *(*int32)(unsafe.Add(a, uint32(be)+20))
	yi = *(*int32)(unsafe.Add(a, uint32(be)+24))
	yj = *(*int32)(unsafe.Add(a, uint32(be)+28))
	yk = *(*int32)(unsafe.Add(a, uint32(be)+32))
	o = yc
	p = yd
	j = ye
	i = yf
	k = yg
	l = yh
	s = yi
	t = yj
	nt = yk
	goto ae
k:
	DF = m.G2
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	*(*int32)(unsafe.Add(a, uint32(DG))) = gz
	DH = m.G2
	DI = m.G2
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	*(*int32)(unsafe.Add(a, uint32(DH))) = DJ + 4
	DK = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(DK)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = gq
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = gv
	*(*int32)(unsafe.Add(a, uint32(bx)+24)) = gw
	*(*int32)(unsafe.Add(a, uint32(bx)+28)) = gx
	*(*int32)(unsafe.Add(a, uint32(bx)+32)) = gy
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN + 36
	m.StepsLeft = b
	return
af:
	ym = m.G2
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = yo - 4
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	w = yr
	goto ag
ah:
	dD = nt
	goto ai
aj:
	if dD != 0 {
		ab = o
		ci = p
		bd = j
		ac = i
		cM = k
		cN = l
		gj = s
		gk = t
		gl = dD
		gm = w
		goto m
	}
	nu = 2
	nv = 1
	nw = i << (uint(nv) % 32)
	yu = base.I32_div_u_s(nw, int32(5))
	nx = *(*int32)(unsafe.Add(a, uint32(yu<<(uint(nu)%32)+j)))
	if nx != 0 {
		goto aC
	}
	ny = nv
aD:
	yv = *(*int32)(unsafe.Add(a, uint32(nw&-4+j)))
	if yv != 0 {
		goto aE
	}
	cS = base.B2i32(nx != 0)
aF:
	if uint32(cS) <= 1 {
		goto aG
	}
aH:
	nz = 2
	nA = 1
	yy = base.I32_div_u_s(l<<(uint(nA)%32), int32(5))
	nB = *(*int32)(unsafe.Add(a, uint32(yy<<(uint(nz)%32)+k)))
	if nB != 0 {
		goto aI
	}
	nC = nA
aJ:
	nD = int32(uint32(l) >> 1)
	yz = *(*int32)(unsafe.Add(a, uint32(nD<<2+k)))
	if yz != 0 {
		goto aK
	}
	gQ = base.B2i32(nB != 0)
aL:
	nE = base.B2i32(1 < uint32(gQ))
	nF = gQ
	A = nD
	goto ak
aC:
	ny = nu
	goto aD
aE:
	cS = ny
	goto aF
aG:
	yw = base.I32_div_u_s(i*3, int32(5))
	if cS != 1 {
		ab = o
		ci = p
		bd = j
		ac = i
		cM = k
		cN = l
		gj = s
		gk = t
		gl = cS
		gm = w
		goto m
	}
	yx = *(*int32)(unsafe.Add(a, uint32(yw<<2+j)))
	if yx == 0 {
		ab = o
		ci = p
		bd = j
		ac = i
		cM = k
		cN = l
		gj = s
		gk = t
		gl = cS
		gm = w
		goto m
	}
	goto aH
aI:
	nC = nz
	goto aJ
aK:
	gQ = nC
	goto aL
al:
	if nE != 0 {
		goto C
	}
	yB = base.I32_div_u_s(l*3, int32(5))
	if nF == 1 {
		goto aM
	}
aN:
	goto am
aM:
	yC = *(*int32)(unsafe.Add(a, uint32(yB<<2+k)))
	if yC != 0 {
		goto C
	}
	goto aN
an:
	m.StepsLeft = b - 1
	Fn429(m, o, p, k, l, j, i)
	a = m.M
	b = m.StepsLeft
	yE = m.G1
	if yE == 1 {
		gq = o
		gr = p
		gs = j
		gt = i
		gu = k
		gv = l
		gw = s
		gx = t
		gy = A
		gz = 0
		goto k
	}
	goto ao
ap:
	m.StepsLeft = b
	return
aq:
	nH = A
	goto ar
as:
	nI = yG
	goto at
au:
	yI = m.G1
	if base.B2i32(yI == 0)|base.B2i32(w == 1) != 0 {
		goto aO
	}
aP:
	yK = m.G1
	if yK == 0 {
		goto aQ
	}
	goto av
aO:
	m.StepsLeft = b - 1
	Fn347(m, o, p, j, i, k, l, s, t, 237)
	a = m.M
	b = m.StepsLeft
	nJ = 1
	yJ = m.G1
	if yJ == nJ {
		gq = o
		gr = p
		gs = j
		gt = i
		gu = k
		gv = l
		gw = s
		gx = t
		gy = A
		gz = nJ
		goto k
	}
	goto aP
aQ:
	m.StepsLeft = b
	return
aw:
	yM = m.G1
	if yM == 2 {
		goto aR
	}
	aU = l
	nK = B
	nL = B
	bf = i
	nM = B
	ck = B
	gR = s
	dE = B
	nN = B
	nO = B
	nP = B
	cl = t
	e = o
	nQ = B
	dF = B
	D = p
	dG = B
	dH = B
	u = j
	dI = B
	v = k
	aV = B
	bg = B
	bh = B
	dJ = B
	dK = B
	ad = B
	nR = B
	nS = B
	N = u1
	O = u1
aS:
	zk = m.G1
	if zk == 2 {
		goto aT
	}
	P = B
aU:
	zr = m.G1
	if zr == 0 {
		goto aV
	}
	c = nK
	d = nL
	bP = nM
	cT = nN
	n = nO
	x = nP
	z = nQ
	E = nR
	F = nS
aW:
	zt = m.G1
	if zt == 0 {
		goto aX
	}
	gT = gR
aY:
	zu = m.G1
	if zu == 0 {
		goto aZ
	}
	dN = gT
	dO = cl
a0:
	zw = m.G1
	nZ = 0
	if base.B2i32(zw == nZ)|base.B2i32(P == nZ) != 0 {
		goto a1
	}
	n7 = dN
a2:
	n8 = n7
	n9 = dO
a3:
	z5 = m.G1
	if z5 != 0 {
		goto a4
	}
	oa = n
a5:
	f = n8
	aW = oa
a6:
	z6 = m.G1
	if z6 == 0 {
		goto a7
	}
	ho = aU
	d4 = bf
	hp = bP
	hq = ck
	hr = dE
	h = cT
	cZ = dF
	G = dG
	hs = dH
	bA = dI
	aX = dJ
	aY = dK
a8:
	Ah = m.G1
	if Ah == 0 {
		goto a9
	}
	c0 = ho
	d5 = d4
	c1 = hp
	c2 = hq
	c3 = hr
	c4 = hs
ba:
	Ai = m.G1
	if base.B2i32(Ai == 0)|base.B2i32(P == 1) != 0 {
		goto bb
	}
	d6 = d5
bc:
	Al = m.G1
	if Al == 0 {
		goto bd
	}
	d7 = c0
	d8 = d6
	d9 = c1
	ea = c2
	eb = c3
	ec = c4
be:
	As = m.G1
	if base.B2i32(As == 0)|base.B2i32(P == 2) != 0 {
		goto bf
	}
bg:
	ed = d7
	ee = d8
	ef = d9
	eg = ea
	eh = eb
	ei = ec
bh:
	Au = m.G1
	if Au == 0 {
		goto bi
	}
	oZ = ed
	o0 = ee
	o1 = ef
	o2 = eg
	ht = eh
	hu = ei
bj:
	Av = m.G1
	if Av == 0 {
		goto bk
	}
	c7 = oZ
	eu = o0
	c8 = o1
	c9 = o2
	bC = ht
	da = cZ
	db = hu
bl:
	AG = m.G1
	if base.B2i32(AG == 0)|base.B2i32(P == 3) != 0 {
		goto bm
	}
	ev = eu
bn:
	AJ = m.G1
	if AJ == 0 {
		goto bo
	}
	ew = c7
	ex = ev
	ey = c8
	ez = c9
	eA = da
	eB = db
	eC = bA
	eD = aV
bp:
	AQ = m.G1
	if base.B2i32(AQ == 0)|base.B2i32(P == 4) != 0 {
		goto bq
	}
br:
	eE = ew
	pN = ex
	eF = ey
	eG = ez
	pO = eA
	eH = eB
	eI = eC
	eJ = eD
bs:
	AS = m.G1
	if AS == 0 {
		goto bt
	}
	pQ = pN
	pR = pO
bu:
	pS = eE
	pT = pQ
	pU = eF
	pV = eG
	pW = bC
	pX = pR
	dd = eH
	eK = eI
	de = eJ
bv:
	AU = m.G1
	if AU == 0 {
		goto bw
	}
	qg = pS
	qh = pT
	qi = pU
	qj = pV
	qk = pW
	ql = pX
	qm = eK
bx:
	bD = qg
	bV = qh
	bE = qi
	bF = qj
	bG = qk
	H = ql
	bH = dd
	bI = qm
	bJ = de
d:
	A4 = m.G1
	if A4 == 0 {
		goto by
	}
	g = bD
	bj = bV
	dh = bE
	bK = bF
	di = bG
	eT = aW
	bL = bH
	bM = bI
	dj = bJ
	dk = bg
	dl = bh
bz:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(P == 5) != 0 {
		goto bA
	}
	eU = eT
bB:
	A9 = m.G1
	if A9 == 0 {
		goto bC
	}
	eV = dh
	eW = di
	eX = eU
	eY = dj
	eZ = dk
	e0 = dl
bD:
	Bg = m.G1
	if base.B2i32(Bg == 0)|base.B2i32(P == 6) != 0 {
		goto bE
	}
bF:
	qo = eV
	qp = eW
	qq = eX
	qr = eY
	qs = eZ
	qt = e0
bG:
	Bi = m.G1
	if Bi == 0 {
		goto bH
	}
	y = qo
	dm = qp
	Q = qq
	fm = G
	dn = qr
	do = qs
	dp = qt
	dq = aX
	dr = aY
	ds = ad
bI:
	By = m.G1
	if base.B2i32(By == 0)|base.B2i32(P == 7) != 0 {
		goto bJ
	}
	fn = fm
bK:
	BB = m.G1
	if BB == 0 {
		goto bL
	}
	fo = fn
	fp = do
	fq = dp
	fr = dq
	fs = dr
	ft = ds
bM:
	BI = m.G1
	if base.B2i32(BI == 0)|base.B2i32(P == 8) != 0 {
		goto bN
	}
bO:
	ru = fo
	rv = fp
	rw = fq
	rx = fr
	ry = fs
	rz = ft
bP:
	BK = m.G1
	if BK == 0 {
		goto bQ
	}
	kf = g
	kg = bj
	kh = y
	ki = bK
	kj = f
	kk = dm
	kl = h
	km = Q
	kn = H
	ko = ru
	kp = bL
	kq = bM
	kr = dn
	ks = rv
	kt = rw
	ku = rx
	kv = ry
	kw = rz
bR:
	Cc = m.G1
	if base.B2i32(Cc == 0)|base.B2i32(P == 9) != 0 {
		goto bS
	}
bT:
	CH = m.G1
	if CH == 0 {
		goto bU
	}
	kA = o
	kB = p
	kC = j
	kD = i
	kE = k
	kF = l
	kG = s
	kH = t
	tK = kf
	kI = c
	kJ = d
	kK = kg
	tL = kh
	tM = ki
	kL = kj
	tN = kk
	kM = kl
	kN = n
	kO = A
	kP = x
	tO = km
	kQ = e
	kR = z
	tP = kn
	kS = D
	tQ = ko
	tR = kp
	kT = u
	tS = kq
	kU = v
	tT = kr
	tU = ks
	tV = kt
	tW = ku
	tX = kv
	tY = kw
	kV = w
	tZ = E
	t0 = F
	nf = N
	ng = O
bV:
	CI = m.G1
	if base.B2i32(CI == 0)|base.B2i32(P == 10) != 0 {
		goto bW
	}
bX:
	Dd = m.G1
	if Dd == 0 {
		goto bY
	}
	kZ = kA
	k0 = kB
	k1 = kC
	k2 = kD
	k3 = kE
	k4 = kF
	k5 = kG
	k6 = kH
	k7 = kJ
	k8 = kK
	k9 = kL
	dy = kM
	la = kN
	lb = kO
	lc = kP
	ld = kQ
	le = kR
	t7 = kS
	lf = kT
	lg = kU
	lh = kV
	nh = nf
	ni = ng
bZ:
	De = m.G1
	if De == 0 {
		goto b0
	}
	t9 = t7
b1:
	li = kZ
	lj = k0
	lk = k1
	ll = k2
	lm = k3
	ln = k4
	lo = k5
	lp = k6
	lq = k7
	f8 = k8
	f9 = k9
	lr = dy
	ls = la
	lt = lb
	lu = lc
	lv = ld
	lw = le
	ua = t9
	ga = lf
	lx = lg
	ly = lh
	nj = nh
	gM = ni
b2:
	Df = m.G1
	if Df == 0 {
		goto b3
	}
	ue = ua
	xm = nj
b4:
	b3 = li
	b4 = lj
	b5 = lk
	b6 = ll
	b7 = lm
	b8 = ln
	b9 = lo
	ca = lp
	cb = lq
	lz = f8
	lA = f9
	lB = lr
	dz = ls
	cc = lt
	cv = lu
	gb = lv
	gc = lw
	lC = ue
	lD = ga
	lE = lx
	cd = ly
	dC = xm
	nm = gM
E:
	Dg = m.G1
	if Dg == 0 {
		goto b5
	}
	lG = b3
	lH = b4
	lI = b5
	lJ = b6
	lK = b7
	lL = b8
	lM = b9
	lN = ca
	lO = cb
	ug = lz
	uh = lA
	ui = lB
	lP = dz
	lQ = cc
	lR = cv
	lS = gb
	lT = gc
	lU = lC
	lV = lD
	lW = lE
	lX = cd
	nn = dC
	xq = nm
b6:
	Dh = m.G1
	if Dh|ui == 0 {
		cw = lG
		cx = lH
		cy = lI
		cz = lJ
		cA = lK
		cB = lL
		cC = lM
		cD = lN
		cE = lO
		gf = lP
		cF = lQ
		bu = lR
		ce = lS
		cf = lT
		cG = lU
		cH = lV
		cI = lW
		cJ = lX
		gN = nn
		goto F
	}
	lY = lG
	lZ = lH
	l8 = lI
	l9 = lJ
	ma = lK
	mb = lL
	mc = lM
	md = lN
	me = lO
	uj = ug
	uk = uh
	mf = lP
	mg = lQ
	mh = lR
	mi = lS
	mj = lT
	mk = lU
	ge = lV
	ml = lW
	mm = lX
	no = nn
	xr = xq
b7:
	Di = m.G1
	if Di == 0 {
		goto b8
	}
	xv = no
b9:
	cw = lY
	cx = lZ
	cy = l8
	cz = l9
	cA = ma
	cB = mb
	cC = mc
	cD = md
	cE = me
	gf = mf
	cF = mg
	bu = mh
	ce = mi
	cf = mj
	cG = mk
	cH = ge
	cI = ml
	cJ = mm
	gN = xv
F:
	Dj = m.G1
	if Dj == 0 {
		goto ca
	}
cb:
	a2 = cw
	a3 = cx
	a4 = cy
	a5 = cz
	a6 = cA
	a7 = cB
	a8 = cC
	a9 = cD
	ba = cE
	bb = cF
	bO = bu
	cg = ce
	bv = cf
	cK = cG
	cL = cH
	ch = cI
	bc = cJ
h:
	Dk = m.G1
	if Dk == 0 {
		goto cc
	}
cd:
	R = a2
	S = a3
	T = a4
	U = a5
	V = a6
	W = a7
	X = a8
	Y = a9
	J = ba
	Z = bb
	aa = bc
a:
	Dl = m.G1
	if Dl == 0 {
		goto ce
	}
cf:
	mt = R
	mu = S
	mv = T
	mw = U
	mx = V
	my = W
	mz = X
	mA = Y
	mB = Z
	uB = aa
cg:
	Dx = m.G1
	if Dx == 1 {
		gq = mt
		gr = mu
		gs = mv
		gt = mw
		gu = mx
		gv = my
		gw = mz
		gx = mA
		gy = mB
		gz = 2
		goto k
	}
	uC = mt
	uD = mu
	uE = mv
	uF = mw
	uG = mx
	uH = my
	uI = mz
	uJ = mA
	uK = mB
	uL = uB
	goto ax
aR:
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP - 132
	yQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(yQ)))
	yR = *(*int32)(unsafe.Add(a, uint32(q)))
	yS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	yT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	yU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	yV = *(*int32)(unsafe.Add(a, uint32(q)+24))
	yW = *(*int32)(unsafe.Add(a, uint32(q)+28))
	yX = *(*int32)(unsafe.Add(a, uint32(q)+32))
	yY = *(*int32)(unsafe.Add(a, uint32(q)+36))
	DO = *(*int64)(unsafe.Add(a, uint32(q)+40))
	yZ = *(*int32)(unsafe.Add(a, uint32(q)+48))
	y0 = *(*int32)(unsafe.Add(a, uint32(q)+52))
	y1 = *(*int32)(unsafe.Add(a, uint32(q)+56))
	y2 = *(*int32)(unsafe.Add(a, uint32(q)+60))
	y3 = *(*int32)(unsafe.Add(a, uint32(q)+64))
	y4 = *(*int32)(unsafe.Add(a, uint32(q)+68))
	y5 = *(*int32)(unsafe.Add(a, uint32(q)+72))
	y6 = *(*int32)(unsafe.Add(a, uint32(q)+76))
	y7 = *(*int32)(unsafe.Add(a, uint32(q)+80))
	y8 = *(*int32)(unsafe.Add(a, uint32(q)+84))
	DP = *(*int64)(unsafe.Add(a, uint32(q)+88))
	y9 = *(*int32)(unsafe.Add(a, uint32(q)+96))
	za = *(*int32)(unsafe.Add(a, uint32(q)+100))
	zb = *(*int32)(unsafe.Add(a, uint32(q)+104))
	zc = *(*int32)(unsafe.Add(a, uint32(q)+108))
	zd = *(*int32)(unsafe.Add(a, uint32(q)+112))
	ze = *(*int32)(unsafe.Add(a, uint32(q)+116))
	zf = *(*int32)(unsafe.Add(a, uint32(q)+120))
	zg = *(*int32)(unsafe.Add(a, uint32(q)+124))
	zh = *(*int32)(unsafe.Add(a, uint32(q)+128))
	zi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	zj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aU = zj
	nK = yX
	nL = yY
	bf = yT
	nM = yZ
	ck = y0
	gR = yV
	dE = y1
	nN = y2
	nO = y3
	nP = y4
	cl = yW
	e = yR
	nQ = y5
	dF = y6
	D = zi
	dG = y8
	dH = y7
	u = yS
	dI = y9
	v = yU
	aV = za
	bg = zb
	bh = zc
	dJ = zd
	dK = ze
	ad = zf
	nR = zg
	nS = zh
	N = DO
	O = DP
	goto aS
b:
	Do = m.G2
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)))
	*(*int32)(unsafe.Add(a, uint32(Dp))) = aR
	Dq = m.G2
	Dr = m.G2
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(Dq))) = Ds + 4
	Dt = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = ao
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = av
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = aA
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = aE
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = aD
	*(*int64)(unsafe.Add(a, uint32(r)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = aG
	*(*int32)(unsafe.Add(a, uint32(r)+100)) = aI
	*(*int32)(unsafe.Add(a, uint32(r)+104)) = aJ
	*(*int32)(unsafe.Add(a, uint32(r)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = aL
	*(*int32)(unsafe.Add(a, uint32(r)+116)) = aM
	*(*int32)(unsafe.Add(a, uint32(r)+120)) = aN
	*(*int32)(unsafe.Add(a, uint32(r)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = aQ
	Du = m.G2
	Dv = m.G2
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)))
	*(*int32)(unsafe.Add(a, uint32(Du))) = Dw + 132
	mt = ae
	mu = af
	mv = ag
	mw = ah
	mx = ai
	my = aj
	mz = ak
	mA = al
	mB = aw
	uB = aO
	goto cg
aT:
	zl = m.G2
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = zn - 4
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	P = zq
	goto aU
aV:
	zs = m.G0
	dL = zs - 32
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = 0
	nT = 1
	nU = aU & nT
	if nU != 0 {
		goto ch
	}
	nV = bf
	dM = aU
	nW = nT
ci:
	nX = int32(uint32(dM) >> 1)
	c = nX
	d = dL
	bP = dL
	cT = base.B2i32(uint32(nX) <= uint32(cl))
	n = dM & -2
	x = nV
	z = dM
	E = nW
	F = nU
	goto aW
ch:
	gS = aU - 1
	nV = bf - base.B2i32(uint32(gS) < uint32(bf))
	dM = gS
	nW = base.B2i32(uint32(bf) <= uint32(gS))
	goto ci
aX:
	if cT != 0 {
		f = gR
		aW = cl
		goto a6
	}
	gT = base.B2i32(255 < uint32(z))
	goto aY
aZ:
	if gT == 0 {
		goto cj
	}
	zv = base.B2i32(1073741824 <= uint32(z))
	if 1073741824 <= uint32(z) {
		kf = aU
		kg = bf
		kh = bP
		ki = ck
		kj = zv
		kk = dE
		kl = cT
		km = cl
		kn = dF
		ko = dG
		kp = dH
		kq = dI
		kr = aV
		ks = bg
		kt = bh
		ku = dJ
		kv = dK
		kw = ad
		goto bR
	}
	dN = d + 4
	dO = n << 2
	goto a0
cj:
	nY = bP - (n<<2+15)&-16
	m.G0 = nY
	n8 = nY
	n9 = cl
	goto a3
a1:
	n0 = 0
	zx = m.G1
	if zx == 2 {
		goto ck
	}
	dQ = dN
	gU = dO
	gV = n
	gW = n0
cl:
	zG = m.G1
	if zG == 2 {
		goto cm
	}
	gX = n0
cn:
	zN = m.G1
	n1 = 0
	if base.B2i32(zN == n1)|base.B2i32(gX == n1) != 0 {
		goto co
	}
	cU = gW
cp:
	zQ = m.G1
	if zQ == 0 {
		goto cq
	}
cr:
	zR = m.G1
	if base.B2i32(zR == 0)|base.B2i32(gX == 1) != 0 {
		goto cs
	}
	gY = dQ
ct:
	zU = m.G1
	if zU == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	z4 = m.G1
	if z4 == 1 {
		ae = o
		af = p
		ag = j
		ah = i
		ai = k
		aj = l
		ak = s
		al = t
		am = aU
		an = c
		ao = d
		ap = bf
		aq = bP
		ar = ck
		as = dN
		at = dE
		au = cT
		av = n
		aw = A
		ax = x
		ay = dO
		az = e
		aA = z
		aB = dF
		aC = D
		aD = dG
		aE = dH
		aF = u
		aG = dI
		aH = v
		aI = aV
		aJ = bg
		aK = bh
		aL = dJ
		aM = dK
		aN = ad
		aO = w
		aP = E
		aQ = F
		aS = N
		aT = O
		aR = 0
		goto b
	}
	n7 = n6
	goto a2
ck:
	zy = m.G2
	zz = m.G2
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	*(*int32)(unsafe.Add(a, uint32(zy))) = zA - 16
	zB = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(zB)))
	zC = *(*int32)(unsafe.Add(a, uint32(dP)))
	zD = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	zE = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	zF = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dQ = zC
	gU = zF
	gV = zD
	gW = zE
	goto cl
H:
	zV = m.G2
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = n5
	zX = m.G2
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zZ + 4
	z0 = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = gU
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = gV
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = n4
	z1 = m.G2
	z2 = m.G2
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	*(*int32)(unsafe.Add(a, uint32(z1))) = z3 + 16
	n6 = 0
	goto G
cm:
	zH = m.G2
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zH))) = zJ - 4
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	gX = zM
	goto cn
co:
	n2 = 0
	m.StepsLeft = b - 1
	zO = Fn1437(m, n2, 32794, 20)
	a = m.M
	b = m.StepsLeft
	zP = m.G1
	if zP == 1 {
		n4 = gW
		n5 = n2
		goto H
	}
	cU = zO
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = cU
	goto cr
cs:
	m.StepsLeft = b - 1
	zS = Fn1509(m, gU)
	a = m.M
	b = m.StepsLeft
	n3 = 1
	zT = m.G1
	if zT == n3 {
		n4 = cU
		n5 = n3
		goto H
	}
	gY = zS
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(cU+16))) = gV
	*(*int32)(unsafe.Add(a, uint32(cU+8))) = gY
	n6 = gY
	goto G
a4:
	oa = n9
	goto a5
a7:
	ob = base.B2i32(aU == bf) & base.B2i32(u == v)
	by = 0
	dS = c << 2
	cV = dS + u
	bi = x - c
	mI = base.I64_extend_i32_s(by)
	if uint32(c) < uint32(bi) {
		goto cv
	}
	K = bi
cw:
	if K == 0 {
		cP = mI
		goto I
	}
	if K != 1 {
		goto cx
	}
	u6 = mI
	od = by
cy:
	g2 = od << 2
	DU = int64(*(*uint32)(unsafe.Add(a, uint32(u+g2))))
	DV = int64(*(*uint32)(unsafe.Add(a, uint32(cV+g2))))
	u7 = DU - DV + u6
	*(*uint32)(unsafe.Add(a, uint32(e+g2))) = uint32(u7)
	cP = u7 >> 32
I:
	if uint32(c) < uint32(bi) {
		goto cz
	}
	if uint32(c) <= uint32(bi) {
		mL = cP
		cm = K
		goto J
	}
	os = K << 2
	g9 = u + os
	vi = cP
	ha = K
	hb = e + os
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if vi == 0 {
		bz = ha
		goto K
	}
	D1 = int64(*(*uint32)(unsafe.Add(a, uint32(g9))))
	vj = D1 - 1
	*(*uint32)(unsafe.Add(a, uint32(hb))) = uint32(vj)
	ot = 4
	vk = vj >> 32
	ou = ha + 1
	if c != ou {
		g9 = g9 + ot
		vi = vk
		ha = ou
		hb = hb + ot
		goto cA
	}
	mL = vk
	cm = c
J:
	if mL == 0 {
		bz = cm
		goto K
	}
	ov = 1
	if uint32(c) <= uint32(cm) {
		cn = ov
		goto e
	}
	ow = (c - cm) << 2
	if ow == 0 {
		cn = ov
		goto e
	}
	base.MemoryFill(m, e+cm<<2, int32(255), ow)
	hj = 1
cB:
	if hj == 0 {
		goto cC
	}
	if c == 0 {
		co = aU
		cp = bP
		cq = ck
		cr = by
		goto i
	}
	bQ = e
	cW = 0
	cX = c + 3
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hk != 0 {
		goto cE
	}
	oI = bQ + 4
	oJ = cX + 3
	oK = cW + 1
	if c != oK {
		bQ = oI
		cW = oK
		cX = oJ
		goto cD
	}
	co = oI
	cp = oJ
	cq = hk
	cr = by
i:
	ho = co
	d4 = base.B2i32(ob == 0)
	hp = cp
	hq = cq
	hr = cr
	h = e + dS
	cZ = dS
	G = dS + v
	hs = hj
	bA = ob
	aX = cV
	aY = bi
	goto a8
cv:
	K = c
	goto cw
cx:
	dT = e
	u2 = mI
	dU = cV
	dV = u
	oc = by
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DQ = int64(*(*uint32)(unsafe.Add(a, uint32(dV))))
	DR = int64(*(*uint32)(unsafe.Add(a, uint32(dU))))
	u3 = DQ - DR + u2
	*(*uint32)(unsafe.Add(a, uint32(dT))) = uint32(u3)
	gZ = 4
	DS = int64(*(*uint32)(unsafe.Add(a, uint32(dV+gZ))))
	DT = int64(*(*uint32)(unsafe.Add(a, uint32(dU+gZ))))
	u4 = 32
	u5 = DS - DT + u3>>(uint(u4)%64)
	*(*uint32)(unsafe.Add(a, uint32(dT+gZ))) = uint32(u5)
	mJ = u5 >> (uint(u4) % 64)
	g0 = 8
	g1 = oc + 2
	if K&-2 != g1 {
		dT = dT + g0
		u2 = mJ
		dU = dU + g0
		dV = dV + g0
		oc = g1
		goto cF
	}
	if K&1 == 0 {
		cP = mJ
		goto I
	}
	u6 = mJ
	od = g1
	goto cy
e:
	hj = cn
	goto cB
K:
	dY = 0
	if base.B2i32(e == u)&base.B2i32(c == c) != 0 {
		cn = dY
		goto e
	}
	if uint32(bz) < uint32(c) {
		goto cG
	}
	d1 = bz
cH:
	if uint32(c) <= uint32(d1) {
		cn = dY
		goto e
	}
	oH = (c - d1) << 2
	if oH == 0 {
		cn = dY
		goto e
	}
	base.MemoryFill(m, e+d1<<2, int32(0), oH)
	cn = dY
	goto e
cz:
	oe = (bi - K) & 3
	if oe == 0 {
		goto cI
	}
	of = K << 2
	og = K
	u8 = cP
	g3 = cV + of
	g4 = e + of
	oh = oe
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DW = int64(*(*uint32)(unsafe.Add(a, uint32(g3))))
	u9 = u8 - DW
	*(*uint32)(unsafe.Add(a, uint32(g4))) = uint32(u9)
	oi = 4
	oj = 1
	ok = og + oj
	va = u9 >> 32
	ol = oh - oj
	if ol != 0 {
		og = ok
		u8 = va
		g3 = g3 + oi
		g4 = g4 + oi
		oh = ol
		goto cJ
	}
	g5 = ok
	mK = va
cK:
	if uint32(K-bi) <= 4294967292 {
		goto cL
	}
	vh = mK
cM:
	mL = vh
	cm = bi
	goto J
cI:
	g5 = K
	mK = cP
	goto cK
cL:
	om = g5 << 2
	g6 = cV
	on = g5
	vb = mK
	g7 = e
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = om + g7
	dX = g6 + om
	DX = int64(*(*uint32)(unsafe.Add(a, uint32(dX))))
	vc = vb - DX
	*(*uint32)(unsafe.Add(a, uint32(dW))) = uint32(vc)
	g8 = 4
	gA = 32
	DY = int64(*(*uint32)(unsafe.Add(a, uint32(dX+g8))))
	vd = vc>>(uint(gA)%64) - DY
	*(*uint32)(unsafe.Add(a, uint32(dW+g8))) = uint32(vd)
	oo = 8
	DZ = int64(*(*uint32)(unsafe.Add(a, uint32(dX+oo))))
	ve = vd>>(uint(gA)%64) - DZ
	*(*uint32)(unsafe.Add(a, uint32(dW+oo))) = uint32(ve)
	op = 12
	D0 = int64(*(*uint32)(unsafe.Add(a, uint32(dX+op))))
	vf = ve>>(uint(gA)%64) - D0
	*(*uint32)(unsafe.Add(a, uint32(dW+op))) = uint32(vf)
	vg = vf >> (uint(gA) % 64)
	oq = 16
	or = on + g8
	if bi != or {
		g6 = g6 + oq
		on = or
		vb = vg
		g7 = g7 + oq
		goto cN
	}
	vh = vg
	goto cM
cG:
	hc = (c - bz) & 3
	if hc != 0 {
		goto cO
	}
	hf = bz
cP:
	if uint32(bz-c) <= 4294967292 {
		goto cQ
	}
cR:
	d1 = c
	goto cH
cO:
	ox = bz << 2
	hd = u + ox
	he = e + ox
	oy = hc
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = z7
	oz = 4
	oA = oy - 1
	if oA != 0 {
		hd = hd + oz
		he = he + oz
		oy = oA
		goto cS
	}
	hf = bz + hc
	goto cP
cQ:
	oB = hf << 2
	hg = u
	oC = hf
	hh = e
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = hh + oB
	d0 = hg + oB
	z8 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = z8
	hi = 4
	z9 = *(*int32)(unsafe.Add(a, uint32(d0+hi)))
	*(*int32)(unsafe.Add(a, uint32(dZ+hi))) = z9
	oD = 8
	Aa = *(*int32)(unsafe.Add(a, uint32(d0+oD)))
	*(*int32)(unsafe.Add(a, uint32(dZ+oD))) = Aa
	oE = 12
	Ab = *(*int32)(unsafe.Add(a, uint32(d0+oE)))
	*(*int32)(unsafe.Add(a, uint32(dZ+oE))) = Ab
	oF = 16
	oG = oC + hi
	if c != oG {
		hg = hg + oF
		oC = oG
		hh = hh + oF
		goto cT
	}
	goto cR
cC:
	co = aU
	cp = bP
	cq = ck
	cr = 1
	goto i
cE:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0 - hk
	hl = cW + 1
	if uint32(c) <= uint32(hl) {
		co = bQ
		cp = cX
		cq = hl
		cr = by
		goto i
	}
	oL = c - cW
	if (oL-1)&3 != 0 {
		goto cU
	}
	oQ = bQ
	oR = cX
	cY = hl
cV:
	if uint32(oL-2) < 3 {
		co = oQ
		cp = oR
		cq = cY
		cr = by
		goto i
	}
	bR = cY<<2 + e
	oS = c - cY
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(bR)))
	d3 = -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Ad ^ d3
	oT = 4
	oU = bR + oT
	Ae = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = Ae ^ d3
	oV = bR + 8
	Af = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = Af ^ d3
	hn = bR + 12
	Ag = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = Ag ^ d3
	oW = bR + 16
	oX = oS - oT
	if oX != 0 {
		bR = oW
		oS = oX
		goto cW
	}
	co = oW
	cp = hn
	cq = cY
	cr = by
	goto i
cU:
	oM = 0
	oN = oM - cX&3
	d2 = bQ + 4
	oO = oM
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = Ac ^ -1
	oP = d2 + 4
	hm = oO - 1
	if hm != oN {
		d2 = oP
		oO = hm
		goto cX
	}
	oQ = oP
	oR = oN
	cY = cW - hm + 1
	goto cV
a9:
	if d4 != 0 {
		oZ = ho
		o0 = d4
		o1 = hp
		o2 = hq
		ht = hr
		hu = hs
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	c0 = d + 24
	d5 = d + 28
	c1 = d + 20
	c2 = d + 8
	c3 = d + 16
	c4 = d + 12
	goto ba
bb:
	m.StepsLeft = b - 1
	Aj = Fn349(m, d5, c0, c1, c3, c4, c2)
	a = m.M
	b = m.StepsLeft
	oY = 1
	Ak = m.G1
	if Ak == oY {
		ae = o
		af = p
		ag = j
		ah = i
		ai = k
		aj = l
		ak = s
		al = t
		am = c0
		an = c
		ao = d
		ap = d5
		aq = c1
		ar = c2
		as = f
		at = c3
		au = h
		av = n
		aw = A
		ax = x
		ay = aW
		az = e
		aA = z
		aB = cZ
		aC = D
		aD = G
		aE = c4
		aF = u
		aG = bA
		aH = v
		aI = aV
		aJ = bg
		aK = bh
		aL = aX
		aM = aY
		aN = ad
		aO = w
		aP = E
		aQ = F
		aS = N
		aT = O
		aR = oY
		goto b
	}
	d6 = Aj
	goto bc
bd:
	if d6 != 0 {
		ed = c0
		ee = d6
		ef = c1
		eg = c2
		eh = c3
		ei = c4
		goto bh
	}
	Am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	An = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Aq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d7 = Ar
	d8 = Aq
	d9 = Am
	ea = Ap
	eb = An
	ec = Ao
	goto be
bf:
	m.StepsLeft = b - 1
	Fn350(m, d8, d7, d9, eb, ec, ea, f, aW)
	a = m.M
	b = m.StepsLeft
	At = m.G1
	if At == 1 {
		ae = o
		af = p
		ag = j
		ah = i
		ai = k
		aj = l
		ak = s
		al = t
		am = d7
		an = c
		ao = d
		ap = d8
		aq = d9
		ar = ea
		as = f
		at = eb
		au = h
		av = n
		aw = A
		ax = x
		ay = aW
		az = e
		aA = z
		aB = cZ
		aC = D
		aD = G
		aE = ec
		aF = u
		aG = bA
		aH = v
		aI = aV
		aJ = bg
		aK = bh
		aL = aX
		aM = aY
		aN = ad
		aO = w
		aP = E
		aQ = F
		aS = N
		aT = O
		aR = 2
		goto b
	}
	goto bg
bi:
	if n != 0 {
		pS = ed
		pT = ee
		pU = ef
		pV = eg
		pW = eh
		pX = cZ
		dd = ei
		eK = bA
		de = aV
		goto bv
	}
	bD = ed
	bV = ee
	bE = ef
	bF = eg
	bG = eh
	H = 0
	bH = ei
	bI = bA
	bJ = aV
	goto d
bk:
	hv = 0
	mM = base.I64_extend_i32_s(hv)
	if c == 0 {
		cQ = mM
		goto L
	}
	if c != 1 {
		goto cY
	}
	vp = mM
	o4 = hv
cZ:
	hz = o4 << 2
	D6 = int64(*(*uint32)(unsafe.Add(a, uint32(v+hz))))
	D7 = int64(*(*uint32)(unsafe.Add(a, uint32(G+hz))))
	vq = D6 - D7 + vp
	*(*uint32)(unsafe.Add(a, uint32(f+hz))) = uint32(vq)
	cQ = vq >> 32
L:
	if uint32(c) < uint32(c) {
		goto c0
	}
	if uint32(c) <= uint32(c) {
		mP = cQ
		goto M
	}
	pj = c << 2
	hG = v + pj
	vB = cQ
	hH = c
	hI = f + pj
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if vB == 0 {
		bB = hH
		goto N
	}
	Ed = int64(*(*uint32)(unsafe.Add(a, uint32(hG))))
	vC = Ed - 1
	*(*uint32)(unsafe.Add(a, uint32(hI))) = uint32(vC)
	pk = 4
	vD = vC >> 32
	pl = hH + 1
	if c != pl {
		hG = hG + pk
		vB = vD
		hH = pl
		hI = hI + pk
		goto c1
	}
	mP = vD
M:
	if mP == 0 {
		bB = c
		goto N
	}
	pm = 1
	if uint32(c) <= uint32(c) {
		cs = pm
		goto f
	}
	pn = (c - c) << 2
	if pn == 0 {
		cs = pm
		goto f
	}
	base.MemoryFill(m, f+c<<2, int32(255), pn)
	pz = 1
c2:
	if pz != 0 {
		goto c3
	}
	pM = ht
c4:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	c7 = d + 24
	eu = d + 28
	c8 = d + 20
	c9 = d + 12
	bC = pM
	da = d + 8
	db = d + 16
	goto bl
cY:
	ej = f
	vl = mM
	ek = G
	el = v
	o3 = hv
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D2 = int64(*(*uint32)(unsafe.Add(a, uint32(el))))
	D3 = int64(*(*uint32)(unsafe.Add(a, uint32(ek))))
	vm = D2 - D3 + vl
	*(*uint32)(unsafe.Add(a, uint32(ej))) = uint32(vm)
	hw = 4
	D4 = int64(*(*uint32)(unsafe.Add(a, uint32(el+hw))))
	D5 = int64(*(*uint32)(unsafe.Add(a, uint32(ek+hw))))
	vn = 32
	vo = D4 - D5 + vm>>(uint(vn)%64)
	*(*uint32)(unsafe.Add(a, uint32(ej+hw))) = uint32(vo)
	mN = vo >> (uint(vn) % 64)
	hx = 8
	hy = o3 + 2
	if c&-2 != hy {
		ej = ej + hx
		vl = mN
		ek = ek + hx
		el = el + hx
		o3 = hy
		goto c5
	}
	if c&1 == 0 {
		cQ = mN
		goto L
	}
	vp = mN
	o4 = hy
	goto cZ
f:
	pz = cs
	goto c2
N:
	eo = 0
	if base.B2i32(f == v)&base.B2i32(c == c) != 0 {
		cs = eo
		goto f
	}
	if uint32(bB) < uint32(c) {
		goto c6
	}
	er = bB
c7:
	if uint32(c) <= uint32(er) {
		cs = eo
		goto f
	}
	py = (c - er) << 2
	if py == 0 {
		cs = eo
		goto f
	}
	base.MemoryFill(m, f+er<<2, int32(0), py)
	cs = eo
	goto f
c0:
	o5 = (c - c) & 3
	if o5 == 0 {
		goto c8
	}
	o6 = c << 2
	o7 = c
	vr = cQ
	hA = G + o6
	hB = f + o6
	o8 = o5
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D8 = int64(*(*uint32)(unsafe.Add(a, uint32(hA))))
	vs = vr - D8
	*(*uint32)(unsafe.Add(a, uint32(hB))) = uint32(vs)
	o9 = 4
	pa = 1
	pb = o7 + pa
	vt = vs >> 32
	pc = o8 - pa
	if pc != 0 {
		o7 = pb
		vr = vt
		hA = hA + o9
		hB = hB + o9
		o8 = pc
		goto c9
	}
	hC = pb
	mO = vt
da:
	if uint32(c-c) <= 4294967292 {
		goto db
	}
	vA = mO
dc:
	mP = vA
	goto M
c8:
	hC = c
	mO = cQ
	goto da
db:
	pd = hC << 2
	hD = G
	pe = hC
	vu = mO
	hE = f
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = pd + hE
	en = hD + pd
	D9 = int64(*(*uint32)(unsafe.Add(a, uint32(en))))
	vv = vu - D9
	*(*uint32)(unsafe.Add(a, uint32(em))) = uint32(vv)
	hF = 4
	gB = 32
	Ea = int64(*(*uint32)(unsafe.Add(a, uint32(en+hF))))
	vw = vv>>(uint(gB)%64) - Ea
	*(*uint32)(unsafe.Add(a, uint32(em+hF))) = uint32(vw)
	pf = 8
	Eb = int64(*(*uint32)(unsafe.Add(a, uint32(en+pf))))
	vx = vw>>(uint(gB)%64) - Eb
	*(*uint32)(unsafe.Add(a, uint32(em+pf))) = uint32(vx)
	pg = 12
	Ec = int64(*(*uint32)(unsafe.Add(a, uint32(en+pg))))
	vy = vx>>(uint(gB)%64) - Ec
	*(*uint32)(unsafe.Add(a, uint32(em+pg))) = uint32(vy)
	vz = vy >> (uint(gB) % 64)
	ph = 16
	pi = pe + hF
	if c != pi {
		hD = hD + ph
		pe = pi
		vu = vz
		hE = hE + ph
		goto dd
	}
	vA = vz
	goto dc
c6:
	hJ = (c - bB) & 3
	if hJ != 0 {
		goto de
	}
	hM = bB
df:
	if uint32(bB-c) <= 4294967292 {
		goto dg
	}
dh:
	er = c
	goto c7
de:
	po = bB << 2
	hK = v + po
	hL = f + po
	pp = hJ
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = Aw
	pq = 4
	pr = pp - 1
	if pr != 0 {
		hK = hK + pq
		hL = hL + pq
		pp = pr
		goto di
	}
	hM = bB + hJ
	goto df
dg:
	ps = hM << 2
	hN = v
	pt = hM
	hO = f
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = hO + ps
	eq = hN + ps
	Ax = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = Ax
	hP = 4
	Ay = *(*int32)(unsafe.Add(a, uint32(eq+hP)))
	*(*int32)(unsafe.Add(a, uint32(ep+hP))) = Ay
	pu = 8
	Az = *(*int32)(unsafe.Add(a, uint32(eq+pu)))
	*(*int32)(unsafe.Add(a, uint32(ep+pu))) = Az
	pv = 12
	AA = *(*int32)(unsafe.Add(a, uint32(eq+pv)))
	*(*int32)(unsafe.Add(a, uint32(ep+pv))) = AA
	pw = 16
	px = pt + hP
	if c != px {
		hN = hN + pw
		pt = px
		hO = hO + pw
		goto dj
	}
	goto dh
c3:
	if c == 0 {
		goto l
	}
	c5 = f
	c6 = 0
	hQ = c + 3
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = *(*int32)(unsafe.Add(a, uint32(c5)))
	if pA != 0 {
		goto dl
	}
	pB = c6 + 1
	if c != pB {
		c5 = c5 + 4
		c6 = pB
		hQ = hQ + 3
		goto dk
	}
l:
	pM = hu
	goto c4
dl:
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0 - pA
	pC = c6 + 1
	if uint32(c) <= uint32(pC) {
		goto l
	}
	pD = c - c6
	if (pD-1)&3 != 0 {
		goto dm
	}
	hS = pC
dn:
	if uint32(pD-2) < 3 {
		goto l
	}
	bS = f + hS<<2
	pG = c - hS
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AC = *(*int32)(unsafe.Add(a, uint32(bS)))
	et = -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = AC ^ et
	pH = 4
	pI = bS + pH
	AD = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = AD ^ et
	pJ = bS + 8
	AE = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = AE ^ et
	pK = bS + 12
	AF = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = AF ^ et
	pL = pG - pH
	if pL != 0 {
		bS = bS + 16
		pG = pL
		goto do
	}
	goto l
dm:
	pE = 0
	es = c5 + 4
	pF = pE
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AB = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = AB ^ -1
	hR = pF - 1
	if hR != pE-hQ&3 {
		es = es + 4
		pF = hR
		goto dp
	}
	hS = c6 - hR + 1
	goto dn
bm:
	m.StepsLeft = b - 1
	AH = Fn349(m, eu, c7, c8, db, c9, da)
	a = m.M
	b = m.StepsLeft
	AI = m.G1
	if AI == 1 {
		ae = o
		af = p
		ag = j
		ah = i
		ai = k
		aj = l
		ak = s
		al = t
		am = c7
		an = c
		ao = d
		ap = eu
		aq = c8
		ar = c9
		as = f
		at = bC
		au = h
		av = n
		aw = A
		ax = x
		ay = aW
		az = e
		aA = z
		aB = da
		aC = D
		aD = G
		aE = db
		aF = u
		aG = bA
		aH = v
		aI = aV
		aJ = bg
		aK = bh
		aL = aX
		aM = aY
		aN = ad
		aO = w
		aP = E
		aQ = F
		aS = N
		aT = O
		aR = 3
		goto b
	}
	ev = AH
	goto bn
bo:
	if ev != 0 {
		eE = c7
		pN = ev
		eF = c8
		eG = c9
		pO = da
		eH = db
		eI = bA
		eJ = aV
		goto bs
	}
	AK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	AL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	AM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	AN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	AO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	AP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ew = AP
	ex = AO
	ey = AK
	ez = AM
	eA = AN
	eB = AL
	eC = c<<2 + f
	eD = aW - c
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn350(m, ex, ew, ey, eB, ez, eA, eC, eD)
	a = m.M
	b = m.StepsLeft
	AR = m.G1
	if AR == 1 {
		ae = o
		af = p
		ag = j
		ah = i
		ai = k
		aj = l
		ak = s
		al = t
		am = ew
		an = c
		ao = d
		ap = ex
		aq = ey
		ar = ez
		as = f
		at = bC
		au = h
		av = n
		aw = A
		ax = x
		ay = aW
		az = e
		aA = z
		aB = eA
		aC = D
		aD = G
		aE = eB
		aF = u
		aG = eC
		aH = v
		aI = eD
		aJ = bg
		aK = bh
		aL = aX
		aM = aY
		aN = ad
		aO = w
		aP = E
		aQ = F
		aS = N
		aT = O
		aR = 4
		goto b
	}
	goto br
bt:
	dc = 0
	AT = base.B2i32(n == dc)
	if n == dc {
		bD = eE
		bV = AT
		bE = eF
		bF = eG
		bG = bC
		H = dc
		bH = eH
		bI = eI
		bJ = eJ
		goto d
	}
	pP = base.B2i32(bC == 0)
	if bC == 0 {
		bD = eE
		bV = pP
		bE = eF
		bF = eG
		bG = bC
		H = dc
		bH = eH
		bI = eI
		bJ = eJ
		goto d
	}
	pQ = pP
	pR = dc
	goto bu
bw:
	bT = h
	ct = 0
	df = c<<1 ^ 3
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bT)))
	if hT != 0 {
		goto dr
	}
	pY = bT + 4
	pZ = df + 3
	eL = ct + 1
	AV = base.B2i32(n != eL)
	if n != eL {
		bT = pY
		ct = eL
		df = pZ
		goto dq
	}
	bD = pY
	bV = eL
	bE = pZ
	bF = hT
	bG = AV
	H = 0
	bH = dd
	bI = eK
	bJ = de
	goto d
dr:
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0 - hT
	eM = 1
	eN = ct + eM
	AW = base.B2i32(uint32(n) <= uint32(eN))
	if uint32(n) <= uint32(eN) {
		bD = bT
		bV = ct
		bE = df
		bF = eN
		bG = AW
		H = eM
		bH = dd
		bI = eK
		bJ = de
		goto d
	}
	p0 = n - ct
	eO = p0 - 2
	p1 = 0
	p2 = base.B2i32((p0-1)&3 == p1)
	if p2 == p1 {
		goto ds
	}
	p6 = bT
	p7 = df
	dg = eN
	p8 = p2
dt:
	AZ = base.B2i32(uint32(eO) < 3)
	if uint32(eO) < 3 {
		bD = p6
		bV = AZ
		bE = p7
		bF = dg
		bG = p8
		H = eM
		bH = dd
		bI = eO
		bJ = de
		goto d
	}
	p9 = 2
	bU = dg<<(uint(p9)%32) + c<<(uint(p9)%32) + e
	qa = dg - n
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	eR = -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = A0 ^ eR
	qb = 4
	qc = bU + qb
	A1 = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = A1 ^ eR
	qd = bU + 8
	A2 = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = A2 ^ eR
	hV = bU + 12
	A3 = *(*int32)(unsafe.Add(a, uint32(hV)))
	qe = A3 ^ eR
	*(*int32)(unsafe.Add(a, uint32(hV))) = qe
	qf = bU + 16
	hW = qa + qb
	if hW != 0 {
		bU = qf
		qa = hW
		goto du
	}
	qg = qf
	qh = hW
	qi = hV
	qj = dg
	qk = qe
	ql = eM
	qm = eO
	goto bx
ds:
	p3 = 0
	hU = p3 - df&3
	eP = bT + 4
	p4 = p3
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AX = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = AX ^ -1
	p5 = eP + 4
	eQ = p4 - 1
	AY = base.B2i32(eQ != hU)
	if eQ != hU {
		eP = p5
		p4 = eQ
		goto dv
	}
	p6 = p5
	p7 = hU
	dg = ct - eQ + 1
	p8 = AY
	goto dt
by:
	A5 = base.B2i32(z < 0)
	if z < 0 {
		kA = o
		kB = p
		kC = j
		kD = i
		kE = k
		kF = l
		kG = s
		kH = t
		tK = bD
		kI = c
		kJ = d
		kK = A5
		tL = bE
		tM = bF
		kL = f
		tN = bG
		kM = h
		kN = n
		kO = A
		kP = x
		tO = aW
		kQ = e
		kR = z
		tP = H
		kS = D
		tQ = G
		tR = bH
		kT = u
		tS = bI
		kU = v
		tT = bJ
		tU = bg
		tV = bh
		tW = aX
		tX = aY
		tY = ad
		kV = w
		tZ = E
		t0 = F
		nf = N
		ng = O
		goto bV
	}
	qn = 2
	eS = c << (uint(qn) % 32)
	if c == 0 {
		goto O
	}
	if eS == 0 {
		goto O
	}
	base.MemoryCopy(m, f, h, eS)
O:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	g = n<<(uint(qn)%32) + e
	bj = eS
	dh = d + 24
	bK = c * 3
	di = d + 20
	eT = d + 28
	bL = eS + f
	bM = aW - c
	dj = d + 16
	dk = d + 12
	dl = d + 8
	goto bz
bA:
	m.StepsLeft = b - 1
	A7 = Fn349(m, eT, dh, di, dj, dk, dl)
	a = m.M
	b = m.StepsLeft
	A8 = m.G1
	if A8 == 1 {
		ae = o
		af = p
		ag = j
		ah = i
		ai = k
		aj = l
		ak = s
		al = t
		am = g
		an = c
		ao = d
		ap = bj
		aq = dh
		ar = bK
		as = f
		at = di
		au = h
		av = n
		aw = A
		ax = x
		ay = eT
		az = e
		aA = z
		aB = H
		aC = D
		aD = G
		aE = bL
		aF = u
		aG = bM
		aH = v
		aI = dj
		aJ = dk
		aK = dl
		aL = aX
		aM = aY
		aN = ad
		aO = w
		aP = E
		aQ = F
		aS = N
		aT = O
		aR = 5
		goto b
	}
	eU = A7
	goto bB
bC:
	if eU != 0 {
		qo = dh
		qp = di
		qq = eU
		qr = dj
		qs = dk
		qt = dl
		goto bG
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eV = Ba
	eW = Bb
	eX = Bf
	eY = Bc
	eZ = Bd
	e0 = Be
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn350(m, eX, eV, eW, eY, eZ, e0, bL, bM)
	a = m.M
	b = m.StepsLeft
	Bh = m.G1
	if Bh == 1 {
		ae = o
		af = p
		ag = j
		ah = i
		ai = k
		aj = l
		ak = s
		al = t
		am = g
		an = c
		ao = d
		ap = bj
		aq = eV
		ar = bK
		as = f
		at = eW
		au = h
		av = n
		aw = A
		ax = x
		ay = eX
		az = e
		aA = z
		aB = H
		aC = D
		aD = G
		aE = bL
		aF = u
		aG = bM
		aH = v
		aI = eY
		aJ = eZ
		aK = e0
		aL = aX
		aM = aY
		aN = ad
		aO = w
		aP = E
		aQ = F
		aS = N
		aT = O
		aR = 6
		goto b
	}
	goto bF
bH:
	hX = 0
	if uint32(c) <= uint32(c) {
		goto dw
	}
	hY = e
	bW = f
dx:
	mQ = base.I64_extend_i32_u(hX)
	if c == 0 {
		gC = mQ
		goto P
	}
	if c != 1 {
		goto dy
	}
	qv = hX
	vI = mQ
dz:
	h2 = qv << 2
	Ei = int64(*(*uint32)(unsafe.Add(a, uint32(h2+bW))))
	Ej = int64(*(*uint32)(unsafe.Add(a, uint32(hY+h2))))
	vJ = Ei + (vI + Ej)
	*(*uint32)(unsafe.Add(a, uint32(f+h2))) = uint32(vJ)
	gC = int64(uint64(vJ) >> 32)
P:
	if uint32(c) < uint32(c) {
		goto dA
	}
	mS = gC
dB:
	if uint32(c) < uint32(c) {
		goto dC
	}
	vN = mS
dD:
	e7 = base.B2i32(vN != 0)
n:
	qN = e7
dE:
	qO = 0
	if uint32(c) <= uint32(c) {
		goto dF
	}
	ie = h
	bX = g
dG:
	mT = base.I64_extend_i32_u(qN)
	if c == 0 {
		gD = mT
		goto Q
	}
	if c != 1 {
		goto dH
	}
	qQ = qO
	vS = mT
dI:
	ij = qQ << 2
	Ep = int64(*(*uint32)(unsafe.Add(a, uint32(ij+bX))))
	Eq = int64(*(*uint32)(unsafe.Add(a, uint32(ie+ij))))
	vT = Ep + (vS + Eq)
	*(*uint32)(unsafe.Add(a, uint32(g+ij))) = uint32(vT)
	gD = int64(uint64(vT) >> 32)
Q:
	if uint32(c) < uint32(c) {
		goto dJ
	}
	mV = gD
dK:
	if uint32(c) < uint32(c) {
		goto dL
	}
	vX = mV
dM:
	fe = base.B2i32(vX != 0)
o:
	q8 = fe
dN:
	iv = 0
	if uint32(c) <= uint32(c) {
		goto dO
	}
	iw = f
	bY = h
dP:
	mW = base.I64_extend_i32_u(iv)
	if c == 0 {
		gE = mW
		goto R
	}
	if c != 1 {
		goto dQ
	}
	ra = iv
	v2 = mW
dR:
	iA = ra << 2
	Ew = int64(*(*uint32)(unsafe.Add(a, uint32(iA+bY))))
	Ex = int64(*(*uint32)(unsafe.Add(a, uint32(iw+iA))))
	v3 = Ew + (v2 + Ex)
	*(*uint32)(unsafe.Add(a, uint32(h+iA))) = uint32(v3)
	gE = int64(uint64(v3) >> 32)
R:
	if uint32(c) < uint32(c) {
		goto dS
	}
	mY = gE
dT:
	if uint32(c) < uint32(c) {
		goto dU
	}
	v7 = mY
dV:
	fl = base.B2i32(v7 != 0)
p:
	rs = fl
dW:
	if c == 0 {
		goto S
	}
	if bj == 0 {
		goto S
	}
	base.MemoryCopy(m, f, g, bj)
S:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	rt = D - n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = rt
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	y = bK<<2 + e
	dm = q8
	Q = rt
	fm = d + 28
	dn = rs
	do = d + 16
	dp = d + 12
	dq = d + 24
	dr = d + 20
	ds = d + 8
	goto bI
dw:
	hY = f
	bW = e
	goto dx
dy:
	e1 = hY
	e2 = f
	e3 = bW
	qu = hX
	vE = mQ
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ee = int64(*(*uint32)(unsafe.Add(a, uint32(e3))))
	Ef = int64(*(*uint32)(unsafe.Add(a, uint32(e1))))
	vF = Ee + (vE + Ef)
	*(*uint32)(unsafe.Add(a, uint32(e2))) = uint32(vF)
	hZ = 4
	Eg = int64(*(*uint32)(unsafe.Add(a, uint32(e3+hZ))))
	Eh = int64(*(*uint32)(unsafe.Add(a, uint32(e1+hZ))))
	vG = 32
	vH = Eg + (Eh + int64(uint64(vF)>>(uint(vG)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e2+hZ))) = uint32(vH)
	mR = int64(uint64(vH) >> (uint(vG) % 64))
	h0 = 8
	h1 = qu + 2
	if c&-2 != h1 {
		e1 = e1 + h0
		e2 = e2 + h0
		e3 = e3 + h0
		qu = h1
		vE = mR
		goto dX
	}
	if c&1 == 0 {
		gC = mR
		goto P
	}
	qv = h1
	vI = mR
	goto dz
q:
	h6 = 0
	if base.B2i32(f == bW)&base.B2i32(c == c) != 0 {
		e7 = h6
		goto n
	}
	if uint32(bk) < uint32(c) {
		goto dY
	}
	e6 = bk
dZ:
	if uint32(c) <= uint32(e6) {
		e7 = h6
		goto n
	}
	qL = (c - e6) << 2
	if qL == 0 {
		e7 = h6
		goto n
	}
	qM = 0
	base.MemoryFill(m, f+e6<<2, qM, qL)
	qN = qM
	goto dE
dA:
	qw = c << 2
	h3 = bW + qw
	h4 = f + qw
	h5 = c
	vK = gC
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if vK == 0 {
		bk = h5
		goto q
	}
	Ek = int64(*(*uint32)(unsafe.Add(a, uint32(h3))))
	vL = Ek + 1
	*(*uint32)(unsafe.Add(a, uint32(h4))) = uint32(vL)
	qx = 4
	vM = int64(uint64(vL) >> 32)
	qy = h5 + 1
	if c != qy {
		h3 = h3 + qx
		h4 = h4 + qx
		h5 = qy
		vK = vM
		goto d0
	}
	mS = vM
	goto dB
dC:
	if mS == 0 {
		bk = c
		goto q
	}
	qz = 1
	*(*int32)(unsafe.Add(a, uint32(f+c<<2))) = qz
	qA = c + qz
	if qA != c {
		bk = qA
		goto q
	}
	vN = 0
	goto dD
dY:
	h7 = (c - bk) & 3
	if h7 != 0 {
		goto d1
	}
	ia = bk
d2:
	if uint32(bk-c) <= 4294967292 {
		goto d3
	}
d4:
	e6 = c
	goto dZ
d1:
	qB = bk << 2
	qC = h7
	h8 = bW + qB
	h9 = f + qB
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = Bj
	qD = 4
	qE = qC - 1
	if qE != 0 {
		qC = qE
		h8 = h8 + qD
		h9 = h9 + qD
		goto d5
	}
	ia = h7 + bk
	goto d2
d3:
	qF = ia << 2
	ib = f
	qG = c - ia
	ic = bW
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = ib + qF
	e5 = qF + ic
	Bk = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = Bk
	id = 4
	Bl = *(*int32)(unsafe.Add(a, uint32(e5+id)))
	*(*int32)(unsafe.Add(a, uint32(e4+id))) = Bl
	qH = 8
	Bm = *(*int32)(unsafe.Add(a, uint32(e5+qH)))
	*(*int32)(unsafe.Add(a, uint32(e4+qH))) = Bm
	qI = 12
	Bn = *(*int32)(unsafe.Add(a, uint32(e5+qI)))
	*(*int32)(unsafe.Add(a, uint32(e4+qI))) = Bn
	qJ = 16
	qK = qG - id
	if qK != 0 {
		ib = ib + qJ
		qG = qK
		ic = ic + qJ
		goto d6
	}
	goto d4
dF:
	ie = g
	bX = h
	goto dG
dH:
	e8 = ie
	e9 = g
	fa = bX
	qP = qO
	vO = mT
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	El = int64(*(*uint32)(unsafe.Add(a, uint32(fa))))
	Em = int64(*(*uint32)(unsafe.Add(a, uint32(e8))))
	vP = El + (vO + Em)
	*(*uint32)(unsafe.Add(a, uint32(e9))) = uint32(vP)
	ig = 4
	En = int64(*(*uint32)(unsafe.Add(a, uint32(fa+ig))))
	Eo = int64(*(*uint32)(unsafe.Add(a, uint32(e8+ig))))
	vQ = 32
	vR = En + (Eo + int64(uint64(vP)>>(uint(vQ)%64)))
	*(*uint32)(unsafe.Add(a, uint32(e9+ig))) = uint32(vR)
	mU = int64(uint64(vR) >> (uint(vQ) % 64))
	ih = 8
	ii = qP + 2
	if c&-2 != ii {
		e8 = e8 + ih
		e9 = e9 + ih
		fa = fa + ih
		qP = ii
		vO = mU
		goto d7
	}
	if c&1 == 0 {
		gD = mU
		goto Q
	}
	qQ = ii
	vS = mU
	goto dI
r:
	in = 0
	if base.B2i32(g == bX)&base.B2i32(c == c) != 0 {
		fe = in
		goto o
	}
	if uint32(bl) < uint32(c) {
		goto d8
	}
	fd = bl
d9:
	if uint32(c) <= uint32(fd) {
		fe = in
		goto o
	}
	q6 = (c - fd) << 2
	if q6 == 0 {
		fe = in
		goto o
	}
	q7 = 0
	base.MemoryFill(m, g+fd<<2, q7, q6)
	q8 = q7
	goto dN
dJ:
	qR = c << 2
	ik = bX + qR
	il = g + qR
	im = c
	vU = gD
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if vU == 0 {
		bl = im
		goto r
	}
	Er = int64(*(*uint32)(unsafe.Add(a, uint32(ik))))
	vV = Er + 1
	*(*uint32)(unsafe.Add(a, uint32(il))) = uint32(vV)
	qS = 4
	vW = int64(uint64(vV) >> 32)
	qT = im + 1
	if c != qT {
		ik = ik + qS
		il = il + qS
		im = qT
		vU = vW
		goto ea
	}
	mV = vW
	goto dK
dL:
	if mV == 0 {
		bl = c
		goto r
	}
	qU = 1
	*(*int32)(unsafe.Add(a, uint32(g+c<<2))) = qU
	qV = c + qU
	if qV != c {
		bl = qV
		goto r
	}
	vX = 0
	goto dM
d8:
	io = (c - bl) & 3
	if io != 0 {
		goto eb
	}
	ir = bl
ec:
	if uint32(bl-c) <= 4294967292 {
		goto ed
	}
ee:
	fd = c
	goto d9
eb:
	qW = bl << 2
	qX = io
	ip = bX + qW
	iq = g + qW
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = Bo
	qY = 4
	qZ = qX - 1
	if qZ != 0 {
		qX = qZ
		ip = ip + qY
		iq = iq + qY
		goto ef
	}
	ir = io + bl
	goto ec
ed:
	q0 = ir << 2
	is = g
	q1 = c - ir
	it = bX
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = is + q0
	fc = q0 + it
	Bp = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = Bp
	iu = 4
	Bq = *(*int32)(unsafe.Add(a, uint32(fc+iu)))
	*(*int32)(unsafe.Add(a, uint32(fb+iu))) = Bq
	q2 = 8
	Br = *(*int32)(unsafe.Add(a, uint32(fc+q2)))
	*(*int32)(unsafe.Add(a, uint32(fb+q2))) = Br
	q3 = 12
	Bs = *(*int32)(unsafe.Add(a, uint32(fc+q3)))
	*(*int32)(unsafe.Add(a, uint32(fb+q3))) = Bs
	q4 = 16
	q5 = q1 - iu
	if q5 != 0 {
		is = is + q4
		q1 = q5
		it = it + q4
		goto eg
	}
	goto ee
dO:
	iw = h
	bY = f
	goto dP
dQ:
	ff = iw
	fg = h
	fh = bY
	q9 = iv
	vY = mW
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Es = int64(*(*uint32)(unsafe.Add(a, uint32(fh))))
	Et = int64(*(*uint32)(unsafe.Add(a, uint32(ff))))
	vZ = Es + (vY + Et)
	*(*uint32)(unsafe.Add(a, uint32(fg))) = uint32(vZ)
	ix = 4
	Eu = int64(*(*uint32)(unsafe.Add(a, uint32(fh+ix))))
	Ev = int64(*(*uint32)(unsafe.Add(a, uint32(ff+ix))))
	v0 = 32
	v1 = Eu + (Ev + int64(uint64(vZ)>>(uint(v0)%64)))
	*(*uint32)(unsafe.Add(a, uint32(fg+ix))) = uint32(v1)
	mX = int64(uint64(v1) >> (uint(v0) % 64))
	iy = 8
	iz = q9 + 2
	if c&-2 != iz {
		ff = ff + iy
		fg = fg + iy
		fh = fh + iy
		q9 = iz
		vY = mX
		goto eh
	}
	if c&1 == 0 {
		gE = mX
		goto R
	}
	ra = iz
	v2 = mX
	goto dR
s:
	iE = 0
	if base.B2i32(h == bY)&base.B2i32(c == c) != 0 {
		fl = iE
		goto p
	}
	if uint32(bm) < uint32(c) {
		goto ei
	}
	fk = bm
ej:
	if uint32(c) <= uint32(fk) {
		fl = iE
		goto p
	}
	rq = (c - fk) << 2
	if rq == 0 {
		fl = iE
		goto p
	}
	rr = 0
	base.MemoryFill(m, h+fk<<2, rr, rq)
	rs = rr
	goto dW
dS:
	rb = c << 2
	iB = bY + rb
	iC = h + rb
	iD = c
	v4 = gE
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v4 == 0 {
		bm = iD
		goto s
	}
	Ey = int64(*(*uint32)(unsafe.Add(a, uint32(iB))))
	v5 = Ey + 1
	*(*uint32)(unsafe.Add(a, uint32(iC))) = uint32(v5)
	rc = 4
	v6 = int64(uint64(v5) >> 32)
	rd = iD + 1
	if c != rd {
		iB = iB + rc
		iC = iC + rc
		iD = rd
		v4 = v6
		goto ek
	}
	mY = v6
	goto dT
dU:
	if mY == 0 {
		bm = c
		goto s
	}
	re = 1
	*(*int32)(unsafe.Add(a, uint32(h+c<<2))) = re
	rf = c + re
	if rf != c {
		bm = rf
		goto s
	}
	v7 = 0
	goto dV
ei:
	iF = (c - bm) & 3
	if iF != 0 {
		goto el
	}
	iI = bm
em:
	if uint32(bm-c) <= 4294967292 {
		goto en
	}
eo:
	fk = c
	goto ej
el:
	rg = bm << 2
	rh = iF
	iG = bY + rg
	iH = h + rg
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = Bt
	ri = 4
	rj = rh - 1
	if rj != 0 {
		rh = rj
		iG = iG + ri
		iH = iH + ri
		goto ep
	}
	iI = iF + bm
	goto em
en:
	rk = iI << 2
	iJ = h
	rl = c - iI
	iK = bY
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = iJ + rk
	fj = rk + iK
	Bu = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = Bu
	iL = 4
	Bv = *(*int32)(unsafe.Add(a, uint32(fj+iL)))
	*(*int32)(unsafe.Add(a, uint32(fi+iL))) = Bv
	rm = 8
	Bw = *(*int32)(unsafe.Add(a, uint32(fj+rm)))
	*(*int32)(unsafe.Add(a, uint32(fi+rm))) = Bw
	rn = 12
	Bx = *(*int32)(unsafe.Add(a, uint32(fj+rn)))
	*(*int32)(unsafe.Add(a, uint32(fi+rn))) = Bx
	ro = 16
	rp = rl - iL
	if rp != 0 {
		iJ = iJ + ro
		rl = rp
		iK = iK + ro
		goto eq
	}
	goto eo
bJ:
	m.StepsLeft = b - 1
	Bz = Fn349(m, fm, dq, dr, do, dp, ds)
	a = m.M
	b = m.StepsLeft
	BA = m.G1
	if BA == 1 {
		ae = o
		af = p
		ag = j
		ah = i
		ai = k
		aj = l
		ak = s
		al = t
		am = g
		an = c
		ao = d
		ap = bj
		aq = y
		ar = bK
		as = f
		at = dm
		au = h
		av = n
		aw = A
		ax = x
		ay = Q
		az = e
		aA = z
		aB = H
		aC = D
		aD = fm
		aE = bL
		aF = u
		aG = bM
		aH = v
		aI = dn
		aJ = do
		aK = dp
		aL = dq
		aM = dr
		aN = ds
		aO = w
		aP = E
		aQ = F
		aS = N
		aT = O
		aR = 7
		goto b
	}
	fn = Bz
	goto bK
bL:
	if fn != 0 {
		ru = fn
		rv = do
		rw = dp
		rx = dq
		ry = dr
		rz = ds
		goto bP
	}
	BC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	BD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	BE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	BF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	BG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	BH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fo = BH
	fp = BE
	fq = BF
	fr = BC
	fs = BD
	ft = BG
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn350(m, fo, fr, fs, fp, fq, ft, bL, bM)
	a = m.M
	b = m.StepsLeft
	BJ = m.G1
	if BJ == 1 {
		ae = o
		af = p
		ag = j
		ah = i
		ai = k
		aj = l
		ak = s
		al = t
		am = g
		an = c
		ao = d
		ap = bj
		aq = y
		ar = bK
		as = f
		at = dm
		au = h
		av = n
		aw = A
		ax = x
		ay = Q
		az = e
		aA = z
		aB = H
		aC = D
		aD = fo
		aE = bL
		aF = u
		aG = bM
		aH = v
		aI = dn
		aJ = fp
		aK = fq
		aL = fr
		aM = fs
		aN = ft
		aO = w
		aP = E
		aQ = F
		aS = N
		aT = O
		aR = 8
		goto b
	}
	goto bO
bQ:
	C = D - bK
	if uint32(bj) < uint32(D) {
		goto er
	}
	fu = C
es:
	iM = 0
	if uint32(c) <= uint32(c) {
		goto et
	}
	iN = g
	bZ = h
eu:
	mZ = base.I64_extend_i32_u(iM)
	if c == 0 {
		gF = mZ
		goto T
	}
	if c != 1 {
		goto ev
	}
	rB = iM
	wc = mZ
ew:
	iR = rB << 2
	ED = int64(*(*uint32)(unsafe.Add(a, uint32(iR+bZ))))
	EE = int64(*(*uint32)(unsafe.Add(a, uint32(iN+iR))))
	wd = ED + (wc + EE)
	*(*uint32)(unsafe.Add(a, uint32(h+iR))) = uint32(wd)
	gF = int64(uint64(wd) >> 32)
T:
	if uint32(c) < uint32(c) {
		goto ex
	}
	m1 = gF
ey:
	if uint32(c) < uint32(c) {
		goto ez
	}
	wh = m1
eA:
	fB = base.B2i32(wh != 0)
t:
	rT = fB
eB:
	rU = 0
	if uint32(c) <= uint32(fu) {
		goto eC
	}
	aZ = c
	i3 = y
	bo = fu
	b0 = g
eD:
	m2 = base.I64_extend_i32_u(rT)
	if bo == 0 {
		gG = m2
		goto U
	}
	if bo != 1 {
		goto eE
	}
	rW = rU
	wm = m2
eF:
	i7 = rW << 2
	EK = int64(*(*uint32)(unsafe.Add(a, uint32(i7+b0))))
	EL = int64(*(*uint32)(unsafe.Add(a, uint32(i3+i7))))
	wn = EK + (wm + EL)
	*(*uint32)(unsafe.Add(a, uint32(g+i7))) = uint32(wn)
	gG = int64(uint64(wn) >> 32)
U:
	if uint32(bo) < uint32(aZ) {
		goto eG
	}
	dt = bo
	m4 = gG
eH:
	if uint32(dt) < uint32(c) {
		goto eI
	}
	wr = m4
eJ:
	fI = base.B2i32(wr != 0)
u:
	jj = fI
eK:
	jk = 0
	if uint32(Q) <= uint32(c) {
		goto eL
	}
	a0 = Q
	jl = f
	bq = c
	b1 = g
eM:
	m5 = base.I64_extend_i32_u(jk)
	if bq == 0 {
		gH = m5
		goto V
	}
	if bq != 1 {
		goto eN
	}
	sf = jk
	ww = m5
eO:
	jp = sf << 2
	ER = int64(*(*uint32)(unsafe.Add(a, uint32(jp+b1))))
	ES = int64(*(*uint32)(unsafe.Add(a, uint32(jl+jp))))
	wx = ER + (ww + ES)
	*(*uint32)(unsafe.Add(a, uint32(g+jp))) = uint32(wx)
	gH = int64(uint64(wx) >> 32)
V:
	if uint32(bq) < uint32(a0) {
		goto eP
	}
	du = bq
	wB = gH
eQ:
	if uint32(du) < uint32(Q) {
		goto eR
	}
j:
	if n == D {
		goto v
	}
	if dn == 0 {
		goto v
	}
	fP = g
	jA = n ^ -1 + D
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(fP)))
	sw = B0 + 1
	*(*int32)(unsafe.Add(a, uint32(fP))) = sw
	if sw != 0 {
		goto v
	}
	if jA != 0 {
		fP = fP + 4
		jA = jA - 1
		goto eS
	}
v:
	sx = dm + jj
	sy = sx - H
	if sy < 0 {
		goto eT
	}
	if sx == H {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = sy
	s6 = d + 28
	jU = 1
	jV = 0
	if uint32(C) <= uint32(jU) {
		goto eU
	}
	a1 = C
	jW = s6
	bs = jU
	b2 = y
eV:
	nb = base.I64_extend_i32_u(jV)
	if bs == 0 {
		gJ = nb
		goto W
	}
	if bs != 1 {
		goto eW
	}
	s8 = jV
	wZ = nb
eX:
	j0 = s8 << 2
	Fa = int64(*(*uint32)(unsafe.Add(a, uint32(j0+b2))))
	Fb = int64(*(*uint32)(unsafe.Add(a, uint32(jW+j0))))
	w0 = Fa + (wZ + Fb)
	*(*uint32)(unsafe.Add(a, uint32(y+j0))) = uint32(w0)
	gJ = int64(uint64(w0) >> 32)
W:
	if uint32(bs) < uint32(a1) {
		goto eY
	}
	dv = bs
	w4 = gJ
eZ:
	if uint32(dv) < uint32(C) {
		goto e0
	}
c:
	if E == 0 {
		goto e1
	}
	if F == 0 {
		R = o
		S = p
		T = j
		U = i
		V = k
		W = l
		X = s
		Y = t
		J = d
		Z = A
		aa = w
		goto a
	}
	tw = z << 2
	tx = *(*int32)(unsafe.Add(a, uint32(tw+v)))
	if tx == 0 {
		R = o
		S = p
		T = j
		U = i
		V = k
		W = l
		X = s
		Y = t
		J = d
		Z = A
		aa = w
		goto a
	}
	if x == 0 {
		R = o
		S = p
		T = j
		U = i
		V = k
		W = l
		X = s
		Y = t
		J = d
		Z = A
		aa = w
		goto a
	}
	ty = D - z
	kd = tw + e
	gL = base.I64_extend_i32_u(tx)
	xd = 0
	tz = 0
	Cb = base.B2i32(x == 1)
	if x == 1 {
		li = o
		lj = p
		lk = j
		ll = i
		lm = k
		ln = l
		lo = s
		lp = t
		lq = d
		f8 = tz
		f9 = kd
		lr = jj
		ls = ty
		lt = A
		lu = x
		lv = e
		lw = z
		ua = Cb
		ga = u
		lx = v
		ly = w
		nj = xd
		gM = gL
		goto b2
	}
	f5 = u
	dx = kd
	tA = tz
	xe = xd
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xf = 0
	Fh = int64(*(*uint32)(unsafe.Add(a, uint32(f5))))
	xg = Fh*gL + xe
	if xg != xf {
		goto e3
	}
	xi = xf
e4:
	Fj = int64(*(*uint32)(unsafe.Add(a, uint32(f5+4))))
	xj = xi + gL*Fj
	if xj == 0 {
		goto e5
	}
	tB = dx + 4
	Fk = int64(*(*uint32)(unsafe.Add(a, uint32(tB))))
	xk = Fk + xj
	*(*uint32)(unsafe.Add(a, uint32(tB))) = uint32(xk)
	ne = int64(uint64(xk) >> 32)
e6:
	tC = 8
	ke = tA + 2
	tD = base.B2i32(x&-2 == ke)
	if tD == 0 {
		f5 = f5 + tC
		dx = dx + tC
		tA = ke
		xe = ne
		goto e2
	}
	kZ = o
	k0 = p
	k1 = j
	k2 = i
	k3 = k
	k4 = l
	k5 = s
	k6 = t
	k7 = d
	k8 = ke
	k9 = kd
	dy = x & 1
	la = ty
	lb = A
	lc = x
	ld = e
	le = z
	t7 = tD
	lf = u
	lg = v
	lh = w
	nh = ne
	ni = gL
	goto bZ
er:
	fu = c
	goto es
et:
	iN = h
	bZ = g
	goto eu
ev:
	fv = iN
	fw = h
	fx = bZ
	rA = iM
	v8 = mZ
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ez = int64(*(*uint32)(unsafe.Add(a, uint32(fx))))
	EA = int64(*(*uint32)(unsafe.Add(a, uint32(fv))))
	v9 = Ez + (v8 + EA)
	*(*uint32)(unsafe.Add(a, uint32(fw))) = uint32(v9)
	iO = 4
	EB = int64(*(*uint32)(unsafe.Add(a, uint32(fx+iO))))
	EC = int64(*(*uint32)(unsafe.Add(a, uint32(fv+iO))))
	wa = 32
	wb = EB + (EC + int64(uint64(v9)>>(uint(wa)%64)))
	*(*uint32)(unsafe.Add(a, uint32(fw+iO))) = uint32(wb)
	m0 = int64(uint64(wb) >> (uint(wa) % 64))
	iP = 8
	iQ = rA + 2
	if c&-2 != iQ {
		fv = fv + iP
		fw = fw + iP
		fx = fx + iP
		rA = iQ
		v8 = m0
		goto e7
	}
	if c&1 == 0 {
		gF = m0
		goto T
	}
	rB = iQ
	wc = m0
	goto ew
w:
	iV = 0
	if base.B2i32(h == bZ)&base.B2i32(c == c) != 0 {
		fB = iV
		goto t
	}
	if uint32(bn) < uint32(c) {
		goto e8
	}
	fA = bn
e9:
	if uint32(c) <= uint32(fA) {
		fB = iV
		goto t
	}
	rR = (c - fA) << 2
	if rR == 0 {
		fB = iV
		goto t
	}
	rS = 0
	base.MemoryFill(m, h+fA<<2, rS, rR)
	rT = rS
	goto eB
ex:
	rC = c << 2
	iS = bZ + rC
	iT = h + rC
	iU = c
	we = gF
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if we == 0 {
		bn = iU
		goto w
	}
	EF = int64(*(*uint32)(unsafe.Add(a, uint32(iS))))
	wf = EF + 1
	*(*uint32)(unsafe.Add(a, uint32(iT))) = uint32(wf)
	rD = 4
	wg = int64(uint64(wf) >> 32)
	rE = iU + 1
	if c != rE {
		iS = iS + rD
		iT = iT + rD
		iU = rE
		we = wg
		goto fa
	}
	m1 = wg
	goto ey
ez:
	if m1 == 0 {
		bn = c
		goto w
	}
	rF = 1
	*(*int32)(unsafe.Add(a, uint32(h+c<<2))) = rF
	rG = c + rF
	if rG != c {
		bn = rG
		goto w
	}
	wh = 0
	goto eA
e8:
	iW = (c - bn) & 3
	if iW != 0 {
		goto fb
	}
	iZ = bn
fc:
	if uint32(bn-c) <= 4294967292 {
		goto fd
	}
fe:
	fA = c
	goto e9
fb:
	rH = bn << 2
	rI = iW
	iX = bZ + rH
	iY = h + rH
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BL = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = BL
	rJ = 4
	rK = rI - 1
	if rK != 0 {
		rI = rK
		iX = iX + rJ
		iY = iY + rJ
		goto ff
	}
	iZ = iW + bn
	goto fc
fd:
	rL = iZ << 2
	i0 = h
	rM = c - iZ
	i1 = bZ
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = i0 + rL
	fz = rL + i1
	BM = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = BM
	i2 = 4
	BN = *(*int32)(unsafe.Add(a, uint32(fz+i2)))
	*(*int32)(unsafe.Add(a, uint32(fy+i2))) = BN
	rN = 8
	BO = *(*int32)(unsafe.Add(a, uint32(fz+rN)))
	*(*int32)(unsafe.Add(a, uint32(fy+rN))) = BO
	rO = 12
	BP = *(*int32)(unsafe.Add(a, uint32(fz+rO)))
	*(*int32)(unsafe.Add(a, uint32(fy+rO))) = BP
	rP = 16
	rQ = rM - i2
	if rQ != 0 {
		i0 = i0 + rP
		rM = rQ
		i1 = i1 + rP
		goto fg
	}
	goto fe
eC:
	aZ = fu
	i3 = g
	bo = c
	b0 = y
	goto eD
eE:
	fC = i3
	fD = g
	fE = b0
	rV = rU
	wi = m2
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EG = int64(*(*uint32)(unsafe.Add(a, uint32(fE))))
	EH = int64(*(*uint32)(unsafe.Add(a, uint32(fC))))
	wj = EG + (wi + EH)
	*(*uint32)(unsafe.Add(a, uint32(fD))) = uint32(wj)
	i4 = 4
	EI = int64(*(*uint32)(unsafe.Add(a, uint32(fE+i4))))
	EJ = int64(*(*uint32)(unsafe.Add(a, uint32(fC+i4))))
	wk = 32
	wl = EI + (EJ + int64(uint64(wj)>>(uint(wk)%64)))
	*(*uint32)(unsafe.Add(a, uint32(fD+i4))) = uint32(wl)
	m3 = int64(uint64(wl) >> (uint(wk) % 64))
	i5 = 8
	i6 = rV + 2
	if bo&-2 != i6 {
		fC = fC + i5
		fD = fD + i5
		fE = fE + i5
		rV = i6
		wi = m3
		goto fh
	}
	if bo&1 == 0 {
		gG = m3
		goto U
	}
	rW = i6
	wm = m3
	goto eF
x:
	jb = 0
	if base.B2i32(g == b0)&base.B2i32(c == aZ) != 0 {
		fI = jb
		goto u
	}
	if uint32(bp) < uint32(aZ) {
		goto fi
	}
	fH = bp
fj:
	if uint32(c) <= uint32(fH) {
		fI = jb
		goto u
	}
	sc = (c - fH) << 2
	if sc == 0 {
		fI = jb
		goto u
	}
	sd = 0
	base.MemoryFill(m, g+fH<<2, sd, sc)
	jj = sd
	goto eK
eG:
	rX = bo << 2
	i8 = b0 + rX
	i9 = g + rX
	ja = bo
	wo = gG
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wo == 0 {
		bp = ja
		goto x
	}
	EM = int64(*(*uint32)(unsafe.Add(a, uint32(i8))))
	wp = EM + 1
	*(*uint32)(unsafe.Add(a, uint32(i9))) = uint32(wp)
	rY = 4
	wq = int64(uint64(wp) >> 32)
	rZ = ja + 1
	if aZ != rZ {
		i8 = i8 + rY
		i9 = i9 + rY
		ja = rZ
		wo = wq
		goto fk
	}
	dt = aZ
	m4 = wq
	goto eH
eI:
	if m4 == 0 {
		bp = dt
		goto x
	}
	r0 = 1
	*(*int32)(unsafe.Add(a, uint32(g+dt<<2))) = r0
	r1 = dt + r0
	if r1 != c {
		bp = r1
		goto x
	}
	wr = 0
	goto eJ
fi:
	jc = (aZ - bp) & 3
	if jc != 0 {
		goto fl
	}
	jf = bp
fm:
	if uint32(bp-aZ) <= 4294967292 {
		goto fn
	}
fo:
	fH = aZ
	goto fj
fl:
	r2 = bp << 2
	r3 = jc
	jd = b0 + r2
	je = g + r2
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = BQ
	r4 = 4
	r5 = r3 - 1
	if r5 != 0 {
		r3 = r5
		jd = jd + r4
		je = je + r4
		goto fp
	}
	jf = jc + bp
	goto fm
fn:
	r6 = jf << 2
	jg = g
	r7 = aZ - jf
	jh = b0
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = jg + r6
	fG = r6 + jh
	BR = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = BR
	ji = 4
	BS = *(*int32)(unsafe.Add(a, uint32(fG+ji)))
	*(*int32)(unsafe.Add(a, uint32(fF+ji))) = BS
	r8 = 8
	BT = *(*int32)(unsafe.Add(a, uint32(fG+r8)))
	*(*int32)(unsafe.Add(a, uint32(fF+r8))) = BT
	r9 = 12
	BU = *(*int32)(unsafe.Add(a, uint32(fG+r9)))
	*(*int32)(unsafe.Add(a, uint32(fF+r9))) = BU
	sa = 16
	sb = r7 - ji
	if sb != 0 {
		jg = jg + sa
		r7 = sb
		jh = jh + sa
		goto fq
	}
	goto fo
eL:
	a0 = c
	jl = g
	bq = Q
	b1 = f
	goto eM
eN:
	fJ = jl
	fK = g
	fL = b1
	se = jk
	ws = m5
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EN = int64(*(*uint32)(unsafe.Add(a, uint32(fL))))
	EO = int64(*(*uint32)(unsafe.Add(a, uint32(fJ))))
	wt = EN + (ws + EO)
	*(*uint32)(unsafe.Add(a, uint32(fK))) = uint32(wt)
	jm = 4
	EP = int64(*(*uint32)(unsafe.Add(a, uint32(fL+jm))))
	EQ = int64(*(*uint32)(unsafe.Add(a, uint32(fJ+jm))))
	wu = 32
	wv = EP + (EQ + int64(uint64(wt)>>(uint(wu)%64)))
	*(*uint32)(unsafe.Add(a, uint32(fK+jm))) = uint32(wv)
	m6 = int64(uint64(wv) >> (uint(wu) % 64))
	jn = 8
	jo = se + 2
	if bq&-2 != jo {
		fJ = fJ + jn
		fK = fK + jn
		fL = fL + jn
		se = jo
		ws = m6
		goto fr
	}
	if bq&1 == 0 {
		gH = m6
		goto V
	}
	sf = jo
	ww = m6
	goto eO
y:
	if base.B2i32(g == b1)&base.B2i32(Q == a0) != 0 {
		goto j
	}
	if uint32(br) < uint32(a0) {
		goto fs
	}
	fO = br
ft:
	if uint32(Q) <= uint32(fO) {
		goto j
	}
	sv = (Q - fO) << 2
	if sv == 0 {
		goto j
	}
	base.MemoryFill(m, g+fO<<2, int32(0), sv)
	goto j
eP:
	sg = bq << 2
	jq = b1 + sg
	jr = g + sg
	js = bq
	wy = gH
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wy == 0 {
		br = js
		goto y
	}
	ET = int64(*(*uint32)(unsafe.Add(a, uint32(jq))))
	wz = ET + 1
	*(*uint32)(unsafe.Add(a, uint32(jr))) = uint32(wz)
	sh = 4
	wA = int64(uint64(wz) >> 32)
	si = js + 1
	if a0 != si {
		jq = jq + sh
		jr = jr + sh
		js = si
		wy = wA
		goto fu
	}
	du = a0
	wB = wA
	goto eQ
eR:
	if wB == 0 {
		br = du
		goto y
	}
	sj = 1
	*(*int32)(unsafe.Add(a, uint32(g+du<<2))) = sj
	sk = du + sj
	if sk != Q {
		br = sk
		goto y
	}
	goto j
fs:
	jt = (a0 - br) & 3
	if jt != 0 {
		goto fv
	}
	jw = br
fw:
	if uint32(br-a0) <= 4294967292 {
		goto fx
	}
fy:
	fO = a0
	goto ft
fv:
	sl = br << 2
	sm = jt
	ju = b1 + sl
	jv = g + sl
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BV = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = BV
	sn = 4
	so = sm - 1
	if so != 0 {
		sm = so
		ju = ju + sn
		jv = jv + sn
		goto fz
	}
	jw = jt + br
	goto fw
fx:
	sp = jw << 2
	jx = g
	sq = a0 - jw
	jy = b1
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = jx + sp
	fN = sp + jy
	BW = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = BW
	jz = 4
	BX = *(*int32)(unsafe.Add(a, uint32(fN+jz)))
	*(*int32)(unsafe.Add(a, uint32(fM+jz))) = BX
	sr = 8
	BY = *(*int32)(unsafe.Add(a, uint32(fN+sr)))
	*(*int32)(unsafe.Add(a, uint32(fM+sr))) = BY
	ss = 12
	BZ = *(*int32)(unsafe.Add(a, uint32(fN+ss)))
	*(*int32)(unsafe.Add(a, uint32(fM+ss))) = BZ
	st = 16
	su = sq - jz
	if su != 0 {
		jx = jx + st
		sq = su
		jy = jy + st
		goto fA
	}
	goto fy
eT:
	I = 0
	m7 = base.I64_extend_i32_s(int32(-1))
	if uint32(C) < uint32(I) {
		goto fB
	}
	L = I
fC:
	if L == 0 {
		cR = m7
		goto X
	}
	if L != 1 {
		goto fD
	}
	wG = m7
	sA = I
fE:
	sB = sA << 2
	sC = y + sB
	EY = int64(*(*uint32)(unsafe.Add(a, uint32(sC))))
	EZ = int64(*(*uint32)(unsafe.Add(a, uint32(I+sB))))
	wH = EY - EZ + wG
	*(*uint32)(unsafe.Add(a, uint32(sC))) = uint32(wH)
	cR = wH >> 32
X:
	if uint32(C) < uint32(I) {
		goto fF
	}
	if uint32(C) <= uint32(I) {
		na = cR
		cu = L
		goto Y
	}
	sR = y + L<<2
	jK = sR
	wS = cR
	jL = L
	jM = sR
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wS == 0 {
		bN = jL
		goto Z
	}
	E5 = int64(*(*uint32)(unsafe.Add(a, uint32(jK))))
	wT = E5 - 1
	*(*uint32)(unsafe.Add(a, uint32(jM))) = uint32(wT)
	sS = 4
	wU = wT >> 32
	sT = jL + 1
	if C != sT {
		jK = jK + sS
		wS = wU
		jL = sT
		jM = jM + sS
		goto fG
	}
	na = wU
	cu = C
Y:
	if na == 0 {
		bN = cu
		goto Z
	}
	if uint32(C) <= uint32(cu) {
		goto g
	}
	sU = (C - cu) << 2
	if sU == 0 {
		goto g
	}
	base.MemoryFill(m, y+cu<<2, int32(255), sU)
fH:
	goto c
fB:
	L = C
	goto fC
fD:
	fQ = y
	wC = m7
	fR = I
	fS = y
	sz = I
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EU = int64(*(*uint32)(unsafe.Add(a, uint32(fS))))
	EV = int64(*(*uint32)(unsafe.Add(a, uint32(fR))))
	wD = EU - EV + wC
	*(*uint32)(unsafe.Add(a, uint32(fQ))) = uint32(wD)
	jB = 4
	EW = int64(*(*uint32)(unsafe.Add(a, uint32(fS+jB))))
	EX = int64(*(*uint32)(unsafe.Add(a, uint32(fR+jB))))
	wE = 32
	wF = EW - EX + wD>>(uint(wE)%64)
	*(*uint32)(unsafe.Add(a, uint32(fQ+jB))) = uint32(wF)
	m8 = wF >> (uint(wE) % 64)
	jC = 8
	jD = sz + 2
	if L&-2 != jD {
		fQ = fQ + jC
		wC = m8
		fR = fR + jC
		fS = fS + jC
		sz = jD
		goto fI
	}
	if L&1 == 0 {
		cR = m8
		goto X
	}
	wG = m8
	sA = jD
	goto fE
g:
	goto fH
Z:
	if base.B2i32(y == y)&base.B2i32(C == C) != 0 {
		goto g
	}
	if uint32(bN) < uint32(C) {
		goto fJ
	}
	fX = bN
fK:
	if uint32(C) <= uint32(fX) {
		goto g
	}
	s5 = (C - fX) << 2
	if s5 == 0 {
		goto g
	}
	base.MemoryFill(m, y+fX<<2, int32(0), s5)
	goto g
fF:
	sD = (I - L) & 3
	if sD == 0 {
		goto fL
	}
	sE = L << 2
	sF = L
	wI = cR
	jE = I + sE
	jF = y + sE
	sG = sD
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E0 = int64(*(*uint32)(unsafe.Add(a, uint32(jE))))
	wJ = wI - E0
	*(*uint32)(unsafe.Add(a, uint32(jF))) = uint32(wJ)
	sH = 4
	sI = 1
	sJ = sF + sI
	wK = wJ >> 32
	sK = sG - sI
	if sK != 0 {
		sF = sJ
		wI = wK
		jE = jE + sH
		jF = jF + sH
		sG = sK
		goto fM
	}
	jG = sJ
	m9 = wK
fN:
	if uint32(L-I) <= 4294967292 {
		goto fO
	}
	wR = m9
fP:
	na = wR
	cu = I
	goto Y
fL:
	jG = L
	m9 = cR
	goto fN
fO:
	sL = jG << 2
	jH = I
	sM = jG
	wL = m9
	jI = y
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = sL + jI
	fU = jH + sL
	E1 = int64(*(*uint32)(unsafe.Add(a, uint32(fU))))
	wM = wL - E1
	*(*uint32)(unsafe.Add(a, uint32(fT))) = uint32(wM)
	jJ = 4
	gI = 32
	E2 = int64(*(*uint32)(unsafe.Add(a, uint32(fU+jJ))))
	wN = wM>>(uint(gI)%64) - E2
	*(*uint32)(unsafe.Add(a, uint32(fT+jJ))) = uint32(wN)
	sN = 8
	E3 = int64(*(*uint32)(unsafe.Add(a, uint32(fU+sN))))
	wO = wN>>(uint(gI)%64) - E3
	*(*uint32)(unsafe.Add(a, uint32(fT+sN))) = uint32(wO)
	sO = 12
	E4 = int64(*(*uint32)(unsafe.Add(a, uint32(fU+sO))))
	wP = wO>>(uint(gI)%64) - E4
	*(*uint32)(unsafe.Add(a, uint32(fT+sO))) = uint32(wP)
	wQ = wP >> (uint(gI) % 64)
	sP = 16
	sQ = sM + jJ
	if I != sQ {
		jH = jH + sP
		sM = sQ
		wL = wQ
		jI = jI + sP
		goto fQ
	}
	wR = wQ
	goto fP
fJ:
	jN = (C - bN) & 3
	if jN != 0 {
		goto fR
	}
	jQ = bN
fS:
	if uint32(bN-C) <= 4294967292 {
		goto fT
	}
fU:
	fX = C
	goto fK
fR:
	sV = y + bN<<2
	jO = sV
	jP = sV
	sW = jN
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = B1
	sX = 4
	sY = sW - 1
	if sY != 0 {
		jO = jO + sX
		jP = jP + sX
		sW = sY
		goto fV
	}
	jQ = bN + jN
	goto fS
fT:
	sZ = jQ << 2
	jR = y
	s0 = jQ
	jS = y
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = jS + sZ
	fW = jR + sZ
	B2 = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = B2
	jT = 4
	B3 = *(*int32)(unsafe.Add(a, uint32(fW+jT)))
	*(*int32)(unsafe.Add(a, uint32(fV+jT))) = B3
	s1 = 8
	B4 = *(*int32)(unsafe.Add(a, uint32(fW+s1)))
	*(*int32)(unsafe.Add(a, uint32(fV+s1))) = B4
	s2 = 12
	B5 = *(*int32)(unsafe.Add(a, uint32(fW+s2)))
	*(*int32)(unsafe.Add(a, uint32(fV+s2))) = B5
	s3 = 16
	s4 = s0 + jT
	if C != s4 {
		jR = jR + s3
		s0 = s4
		jS = jS + s3
		goto fW
	}
	goto fU
eU:
	a1 = jU
	jW = y
	bs = C
	b2 = s6
	goto eV
eW:
	fY = jW
	fZ = y
	f0 = b2
	s7 = jV
	wV = nb
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E6 = int64(*(*uint32)(unsafe.Add(a, uint32(f0))))
	E7 = int64(*(*uint32)(unsafe.Add(a, uint32(fY))))
	wW = E6 + (wV + E7)
	*(*uint32)(unsafe.Add(a, uint32(fZ))) = uint32(wW)
	jX = 4
	E8 = int64(*(*uint32)(unsafe.Add(a, uint32(f0+jX))))
	E9 = int64(*(*uint32)(unsafe.Add(a, uint32(fY+jX))))
	wX = 32
	wY = E8 + (E9 + int64(uint64(wW)>>(uint(wX)%64)))
	*(*uint32)(unsafe.Add(a, uint32(fZ+jX))) = uint32(wY)
	nc = int64(uint64(wY) >> (uint(wX) % 64))
	jY = 8
	jZ = s7 + 2
	if bs&-2 != jZ {
		fY = fY + jY
		fZ = fZ + jY
		f0 = f0 + jY
		s7 = jZ
		wV = nc
		goto fX
	}
	if bs&1 == 0 {
		gJ = nc
		goto W
	}
	s8 = jZ
	wZ = nc
	goto eX
z:
	if base.B2i32(y == b2)&base.B2i32(C == a1) != 0 {
		goto c
	}
	if uint32(bt) < uint32(a1) {
		goto fY
	}
	f3 = bt
fZ:
	if uint32(C) <= uint32(f3) {
		goto c
	}
	to = (C - f3) << 2
	if to == 0 {
		goto c
	}
	base.MemoryFill(m, y+f3<<2, int32(0), to)
	goto c
eY:
	s9 = bs << 2
	j1 = b2 + s9
	j2 = y + s9
	j3 = bs
	w1 = gJ
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w1 == 0 {
		bt = j3
		goto z
	}
	Fc = int64(*(*uint32)(unsafe.Add(a, uint32(j1))))
	w2 = Fc + 1
	*(*uint32)(unsafe.Add(a, uint32(j2))) = uint32(w2)
	ta = 4
	w3 = int64(uint64(w2) >> 32)
	tb = j3 + 1
	if a1 != tb {
		j1 = j1 + ta
		j2 = j2 + ta
		j3 = tb
		w1 = w3
		goto f0
	}
	dv = a1
	w4 = w3
	goto eZ
e0:
	if w4 == 0 {
		bt = dv
		goto z
	}
	tc = 1
	*(*int32)(unsafe.Add(a, uint32(y+dv<<2))) = tc
	td = dv + tc
	if td != C {
		bt = td
		goto z
	}
	goto c
fY:
	j4 = (a1 - bt) & 3
	if j4 != 0 {
		goto f1
	}
	j7 = bt
f2:
	if uint32(bt-a1) <= 4294967292 {
		goto f3
	}
f4:
	f3 = a1
	goto fZ
f1:
	te = bt << 2
	tf = j4
	j5 = b2 + te
	j6 = y + te
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = B6
	tg = 4
	th = tf - 1
	if th != 0 {
		tf = th
		j5 = j5 + tg
		j6 = j6 + tg
		goto f5
	}
	j7 = j4 + bt
	goto f2
f3:
	ti = j7 << 2
	j8 = y
	tj = a1 - j7
	j9 = b2
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = j8 + ti
	f2 = ti + j9
	B7 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = B7
	ka = 4
	B8 = *(*int32)(unsafe.Add(a, uint32(f2+ka)))
	*(*int32)(unsafe.Add(a, uint32(f1+ka))) = B8
	tk = 8
	B9 = *(*int32)(unsafe.Add(a, uint32(f2+tk)))
	*(*int32)(unsafe.Add(a, uint32(f1+tk))) = B9
	tl = 12
	Ca = *(*int32)(unsafe.Add(a, uint32(f2+tl)))
	*(*int32)(unsafe.Add(a, uint32(f1+tl))) = Ca
	tm = 16
	tn = tj - ka
	if tn != 0 {
		j8 = j8 + tm
		tj = tn
		j9 = j9 + tm
		goto f6
	}
	goto f4
e1:
	tp = z << 2
	tq = *(*int32)(unsafe.Add(a, uint32(tp+v)))
	if tq == 0 {
		a2 = o
		a3 = p
		a4 = j
		a5 = i
		a6 = k
		a7 = l
		a8 = s
		a9 = t
		ba = d
		bb = A
		bO = x
		cg = e
		bv = z
		cK = D
		cL = u
		ch = v
		bc = w
		goto h
	}
	if x == 0 {
		a2 = o
		a3 = p
		a4 = j
		a5 = i
		a6 = k
		a7 = l
		a8 = s
		a9 = t
		ba = d
		bb = A
		bO = x
		cg = e
		bv = z
		cK = D
		cL = u
		ch = v
		bc = w
		goto h
	}
	tr = D - z
	kb = tp + e
	gK = base.I64_extend_i32_u(tq)
	w5 = 0
	ts = 0
	if x == 1 {
		lY = o
		lZ = p
		l8 = j
		l9 = i
		ma = k
		mb = l
		mc = s
		md = t
		me = d
		uj = ts
		uk = kb
		mf = tr
		mg = A
		mh = x
		mi = e
		mj = z
		mk = D
		ge = u
		ml = v
		mm = w
		no = w5
		xr = gK
		goto b7
	}
	f4 = u
	dw = kb
	tt = ts
	w6 = w5
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w7 = 0
	Fd = int64(*(*uint32)(unsafe.Add(a, uint32(f4))))
	w8 = Fd*gK + w6
	if w8 != w7 {
		goto f8
	}
	xa = w7
f9:
	Ff = int64(*(*uint32)(unsafe.Add(a, uint32(f4+4))))
	xb = xa + gK*Ff
	if xb == 0 {
		goto ga
	}
	tu = dw + 4
	Fg = int64(*(*uint32)(unsafe.Add(a, uint32(tu))))
	xc = Fg + xb
	*(*uint32)(unsafe.Add(a, uint32(tu))) = uint32(xc)
	nd = int64(uint64(xc) >> 32)
gb:
	tv = 8
	kc = tt + 2
	if kc != x&-2 {
		f4 = f4 + tv
		dw = dw + tv
		tt = kc
		w6 = nd
		goto f7
	}
	lG = o
	lH = p
	lI = j
	lJ = i
	lK = k
	lL = l
	lM = s
	lN = t
	lO = d
	ug = kc
	uh = kb
	ui = x & 1
	lP = tr
	lQ = A
	lR = x
	lS = e
	lT = z
	lU = D
	lV = u
	lW = v
	lX = w
	nn = nd
	xq = gK
	goto b6
f8:
	Fe = int64(*(*uint32)(unsafe.Add(a, uint32(dw))))
	w9 = Fe + w8
	*(*uint32)(unsafe.Add(a, uint32(dw))) = uint32(w9)
	xa = int64(uint64(w9) >> 32)
	goto f9
ga:
	nd = 0
	goto gb
e3:
	Fi = int64(*(*uint32)(unsafe.Add(a, uint32(dx))))
	xh = Fi + xg
	*(*uint32)(unsafe.Add(a, uint32(dx))) = uint32(xh)
	xi = int64(uint64(xh) >> 32)
	goto e4
e5:
	ne = 0
	goto e6
bS:
	tE = 0
	Cd = m.G1
	if Cd == 2 {
		goto gc
	}
	kx = n
	tG = tE
gd:
	Ck = m.G1
	if Ck == 2 {
		goto ge
	}
	tH = tE
gf:
	Cr = m.G1
	if Cr == 0 {
		goto gg
	}
	ky = kx
	kz = tG
gh:
	Cu = m.G1
	tI = 0
	if base.B2i32(Cu == tI)|base.B2i32(tH == tI) != 0 {
		goto gi
	}
gj:
	Cw = m.G1
	if Cw == 0 {
		goto gk
	}
gl:
	CG = m.G1
	if CG == 1 {
		ae = o
		af = p
		ag = j
		ah = i
		ai = k
		aj = l
		ak = s
		al = t
		am = kf
		an = c
		ao = d
		ap = kg
		aq = kh
		ar = ki
		as = kj
		at = kk
		au = kl
		av = n
		aw = A
		ax = x
		ay = km
		az = e
		aA = z
		aB = kn
		aC = D
		aD = ko
		aE = kp
		aF = u
		aG = kq
		aH = v
		aI = kr
		aJ = ks
		aK = kt
		aL = ku
		aM = kv
		aN = kw
		aO = w
		aP = E
		aQ = F
		aS = N
		aT = O
		aR = 9
		goto b
	}
	goto bT
gc:
	Ce = m.G2
	Cf = m.G2
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)))
	*(*int32)(unsafe.Add(a, uint32(Ce))) = Cg - 8
	Ch = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(Ch)))
	Ci = *(*int32)(unsafe.Add(a, uint32(tF)))
	Cj = *(*int32)(unsafe.Add(a, uint32(tF)+4))
	kx = Ci
	tG = Cj
	goto gd
gm:
	Cx = m.G2
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	*(*int32)(unsafe.Add(a, uint32(Cy))) = 0
	Cz = m.G2
	CA = m.G2
	CB = *(*int32)(unsafe.Add(a, uint32(CA)))
	*(*int32)(unsafe.Add(a, uint32(Cz))) = CB + 4
	CC = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(CC)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = ky
	*(*int32)(unsafe.Add(a, uint32(tJ)+4)) = kz
	CD = m.G2
	CE = m.G2
	CF = *(*int32)(unsafe.Add(a, uint32(CE)))
	*(*int32)(unsafe.Add(a, uint32(CD))) = CF + 8
	goto gl
ge:
	Cl = m.G2
	Cm = m.G2
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)))
	*(*int32)(unsafe.Add(a, uint32(Cl))) = Cn - 4
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	tH = Cq
	goto gf
gg:
	Cs = m.G0
	f6 = Cs - 16
	m.G0 = f6
	*(*int32)(unsafe.Add(a, uint32(f6))) = kx
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = 4
	Ct = *(*int32)(unsafe.Add(a, _consts[35]))
	ky = Ct
	kz = f6
	goto gh
gi:
	m.StepsLeft = b - 1
	Fn1016(m, ky, 16898163, kz)
	a = m.M
	b = m.StepsLeft
	Cv = m.G1
	if Cv == 1 {
		goto gm
	}
	goto gj
gk:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	t1 = 0
	CJ = m.G1
	if CJ == 2 {
		goto gn
	}
	kW = 4
	t3 = t1
gp:
	CQ = m.G1
	if CQ == 2 {
		goto gq
	}
	t4 = t1
gr:
	CX = m.G1
	if CX == 0 {
		goto gs
	}
	kX = kW
	kY = t3
gt:
	C0 = m.G1
	t5 = 0
	if base.B2i32(C0 == t5)|base.B2i32(t4 == t5) != 0 {
		goto gu
	}
gv:
	C2 = m.G1
	if C2 == 0 {
		goto gw
	}
gx:
	Dc = m.G1
	if Dc == 1 {
		ae = kA
		af = kB
		ag = kC
		ah = kD
		ai = kE
		aj = kF
		ak = kG
		al = kH
		am = tK
		an = kI
		ao = kJ
		ap = kK
		aq = tL
		ar = tM
		as = kL
		at = tN
		au = kM
		av = kN
		aw = kO
		ax = kP
		ay = tO
		az = kQ
		aA = kR
		aB = tP
		aC = kS
		aD = tQ
		aE = tR
		aF = kT
		aG = tS
		aH = kU
		aI = tT
		aJ = tU
		aK = tV
		aL = tW
		aM = tX
		aN = tY
		aO = kV
		aP = tZ
		aQ = t0
		aS = nf
		aT = ng
		aR = 10
		goto b
	}
	goto bX
gn:
	CK = m.G2
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = CM - 8
	CN = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(CN)))
	CO = *(*int32)(unsafe.Add(a, uint32(t2)))
	CP = *(*int32)(unsafe.Add(a, uint32(t2)+4))
	kW = CO
	t3 = CP
	goto gp
gy:
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = 0
	C5 = m.G2
	C6 = m.G2
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)))
	*(*int32)(unsafe.Add(a, uint32(C5))) = C7 + 4
	C8 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(C8)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = kX
	*(*int32)(unsafe.Add(a, uint32(t6)+4)) = kY
	C9 = m.G2
	Da = m.G2
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	*(*int32)(unsafe.Add(a, uint32(C9))) = Db + 8
	goto gx
gq:
	CR = m.G2
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(CR))) = CT - 4
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	t4 = CW
	goto gr
gs:
	CY = m.G0
	f7 = CY - 16
	m.G0 = f7
	*(*int32)(unsafe.Add(a, uint32(f7))) = kW
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = kI
	CZ = *(*int32)(unsafe.Add(a, _consts[35]))
	kX = CZ
	kY = f7
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn1016(m, kX, 16898163, kY)
	a = m.M
	b = m.StepsLeft
	C1 = m.G1
	if C1 == 1 {
		goto gy
	}
	goto gv
gw:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	t8 = base.B2i32(dy == 0)
	if dy == 0 {
		b3 = kZ
		b4 = k0
		b5 = k1
		b6 = k2
		b7 = k3
		b8 = k4
		b9 = k5
		ca = k6
		cb = k7
		lz = k8
		lA = k9
		lB = dy
		dz = la
		cc = lb
		cv = lc
		gb = ld
		gc = le
		lC = t8
		lD = lf
		lE = lg
		cd = lh
		dC = nh
		nm = ni
		goto E
	}
	t9 = t8
	goto b1
b3:
	ub = f8 << 2
	Fl = int64(*(*uint32)(unsafe.Add(a, uint32(ub+ga))))
	nk = gM*Fl + nj
	nl = 0
	uc = base.B2i32(nk == nl)
	if nk == nl {
		b3 = li
		b4 = lj
		b5 = lk
		b6 = ll
		b7 = lm
		b8 = ln
		b9 = lo
		ca = lp
		cb = lq
		lz = f8
		lA = f9
		lB = lr
		dz = ls
		cc = lt
		cv = lu
		gb = lv
		gc = lw
		lC = uc
		lD = ga
		lE = lx
		cd = ly
		dC = nl
		nm = gM
		goto E
	}
	ud = ub + f9
	Fm = int64(*(*uint32)(unsafe.Add(a, uint32(ud))))
	xl = nk + Fm
	*(*uint32)(unsafe.Add(a, uint32(ud))) = uint32(xl)
	ue = uc
	xm = int64(uint64(xl) >> 32)
	goto b4
b5:
	if uint32(dz) <= uint32(cv) {
		R = b3
		S = b4
		T = b5
		U = b6
		V = b7
		W = b8
		X = b9
		Y = ca
		J = cb
		Z = cc
		aa = cd
		goto a
	}
	if dC == 0 {
		R = b3
		S = b4
		T = b5
		U = b6
		V = b7
		W = b8
		X = b9
		Y = ca
		J = cb
		Z = cc
		aa = cd
		goto a
	}
	uf = 2
	gd = gc<<(uint(uf)%32) + cv<<(uint(uf)%32) + gb
	lF = cv + 1
	xn = dC
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fn = int64(*(*uint32)(unsafe.Add(a, uint32(gd))))
	xo = Fn + xn
	*(*uint32)(unsafe.Add(a, uint32(gd))) = uint32(xo)
	if uint32(dz) <= uint32(lF) {
		R = b3
		S = b4
		T = b5
		U = b6
		V = b7
		W = b8
		X = b9
		Y = ca
		J = cb
		Z = cc
		aa = cd
		goto a
	}
	xp = int64(uint64(xo) >> 32)
	if xp != 0 {
		gd = gd + 4
		lF = lF + 1
		xn = xp
		goto gz
	}
	R = b3
	S = b4
	T = b5
	U = b6
	V = b7
	W = b8
	X = b9
	Y = ca
	J = cb
	Z = cc
	aa = cd
	goto a
b8:
	ul = uj << 2
	Fo = int64(*(*uint32)(unsafe.Add(a, uint32(ul+ge))))
	xs = xr*Fo + no
	xt = 0
	if xs == xt {
		cw = lY
		cx = lZ
		cy = l8
		cz = l9
		cA = ma
		cB = mb
		cC = mc
		cD = md
		cE = me
		gf = mf
		cF = mg
		bu = mh
		ce = mi
		cf = mj
		cG = mk
		cH = ge
		cI = ml
		cJ = mm
		gN = xt
		goto F
	}
	um = ul + uk
	Fp = int64(*(*uint32)(unsafe.Add(a, uint32(um))))
	xu = xs + Fp
	*(*uint32)(unsafe.Add(a, uint32(um))) = uint32(xu)
	xv = int64(uint64(xu) >> 32)
	goto b9
ca:
	if uint32(gf) <= uint32(bu) {
		a2 = cw
		a3 = cx
		a4 = cy
		a5 = cz
		a6 = cA
		a7 = cB
		a8 = cC
		a9 = cD
		ba = cE
		bb = cF
		bO = bu
		cg = ce
		bv = cf
		cK = cG
		cL = cH
		ch = cI
		bc = cJ
		goto h
	}
	if gN == 0 {
		a2 = cw
		a3 = cx
		a4 = cy
		a5 = cz
		a6 = cA
		a7 = cB
		a8 = cC
		a9 = cD
		ba = cE
		bb = cF
		bO = bu
		cg = ce
		bv = cf
		cK = cG
		cL = cH
		ch = cI
		bc = cJ
		goto h
	}
	un = 2
	gg = cf<<(uint(un)%32) + bu<<(uint(un)%32) + ce
	mn = bu + 1
	xw = gN
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fq = int64(*(*uint32)(unsafe.Add(a, uint32(gg))))
	xx = Fq + xw
	*(*uint32)(unsafe.Add(a, uint32(gg))) = uint32(xx)
	if uint32(gf) <= uint32(mn) {
		a2 = cw
		a3 = cx
		a4 = cy
		a5 = cz
		a6 = cA
		a7 = cB
		a8 = cC
		a9 = cD
		ba = cE
		bb = cF
		bO = bu
		cg = ce
		bv = cf
		cK = cG
		cL = cH
		ch = cI
		bc = cJ
		goto h
	}
	xy = int64(uint64(xx) >> 32)
	if xy != 0 {
		gg = gg + 4
		mn = mn + 1
		xw = xy
		goto gA
	}
	goto cb
cc:
	uo = bO << 2
	up = *(*int32)(unsafe.Add(a, uint32(uo+cL)))
	if up == 0 {
		R = a2
		S = a3
		T = a4
		U = a5
		V = a6
		W = a7
		X = a8
		Y = a9
		J = ba
		Z = bb
		aa = bc
		goto a
	}
	mo = bv + 1
	uq = cK - bO
	ur = uo + cg
	np = base.I64_extend_i32_u(up)
	xz = 0
	if bv == 0 {
		goto gB
	}
	gh = ch
	dA = ur
	us = 0
	xA = xz
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xB = 0
	Fr = int64(*(*uint32)(unsafe.Add(a, uint32(gh))))
	xC = Fr*np + xA
	if xC != xB {
		goto gD
	}
	xE = xB
gE:
	Ft = int64(*(*uint32)(unsafe.Add(a, uint32(gh+4))))
	xF = xE + np*Ft
	if xF == 0 {
		goto gF
	}
	ut = dA + 4
	Fu = int64(*(*uint32)(unsafe.Add(a, uint32(ut))))
	xG = Fu + xF
	*(*uint32)(unsafe.Add(a, uint32(ut))) = uint32(xG)
	gO = int64(uint64(xG) >> 32)
gG:
	uu = 8
	mp = us + 2
	if mo&-2 != mp {
		gh = gh + uu
		dA = dA + uu
		us = mp
		xA = gO
		goto gC
	}
	if mo&1 == 0 {
		gP = gO
		goto aa
	}
	uv = mp
	xH = gO
gH:
	uw = uv << 2
	Fv = int64(*(*uint32)(unsafe.Add(a, uint32(uw+ch))))
	xI = np*Fv + xH
	xJ = 0
	if xI == xJ {
		gP = xJ
		goto aa
	}
	ux = uw + ur
	Fw = int64(*(*uint32)(unsafe.Add(a, uint32(ux))))
	xK = xI + Fw
	*(*uint32)(unsafe.Add(a, uint32(ux))) = uint32(xK)
	gP = int64(uint64(xK) >> 32)
aa:
	if uint32(uq) <= uint32(mo) {
		R = a2
		S = a3
		T = a4
		U = a5
		V = a6
		W = a7
		X = a8
		Y = a9
		J = ba
		Z = bb
		aa = bc
		goto a
	}
	if gP == 0 {
		R = a2
		S = a3
		T = a4
		U = a5
		V = a6
		W = a7
		X = a8
		Y = a9
		J = ba
		Z = bb
		aa = bc
		goto a
	}
	mq = 2
	gi = bO<<(uint(mq)%32) + bv<<(uint(mq)%32) + cg + 4
	mr = bv + mq
	xL = gP
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fx = int64(*(*uint32)(unsafe.Add(a, uint32(gi))))
	xM = Fx + xL
	*(*uint32)(unsafe.Add(a, uint32(gi))) = uint32(xM)
	if uint32(uq) <= uint32(mr) {
		R = a2
		S = a3
		T = a4
		U = a5
		V = a6
		W = a7
		X = a8
		Y = a9
		J = ba
		Z = bb
		aa = bc
		goto a
	}
	xN = int64(uint64(xM) >> 32)
	if xN != 0 {
		gi = gi + 4
		mr = mr + 1
		xL = xN
		goto gI
	}
	goto cd
gB:
	uv = 0
	xH = xz
	goto gH
gD:
	Fs = int64(*(*uint32)(unsafe.Add(a, uint32(dA))))
	xD = Fs + xC
	*(*uint32)(unsafe.Add(a, uint32(dA))) = uint32(xD)
	xE = int64(uint64(xD) >> 32)
	goto gE
gF:
	gO = 0
	goto gG
ce:
	Dm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if Dm != 0 {
		goto gJ
	}
gK:
	m.G0 = J + 32
	goto cf
gJ:
	uy = J + 4
	ms = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = 0
	if ms != 0 {
		goto gL
	}
gM:
	goto gK
gL:
	uz = 0
	*(*int32)(unsafe.Add(a, uint32(ms+16))) = uz
	uA = ms + 8
	Dn = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uz
	m.StepsLeft = b - 1
	Fn1451(m, Dn)
	a = m.M
	b = m.StepsLeft
	goto gM
ay:
	m.StepsLeft = b
	return
az:
	if bd != cM {
		goto ab
	}
	if ac != cN {
		goto ab
	}
	uM = 0
	if ci == uM {
		goto ac
	}
	uN = ci << 2
	if uN == 0 {
		goto ac
	}
	base.MemoryFill(m, ab, int32(0), uN)
ac:
	if ac == 0 {
		goto A
	}
	cO = ac - 1
	if cO != 0 {
		goto gN
	}
gO:
	uX = *(*int32)(unsafe.Add(a, uint32(bd+cO<<2)))
	if uX == 0 {
		goto A
	}
	uY = ab + cO<<3
	FD = int64(*(*uint32)(unsafe.Add(a, uint32(uY))))
	x4 = base.I64_extend_i32_u(uX)
	x5 = FD + x4*x4
	*(*uint32)(unsafe.Add(a, uint32(uY))) = uint32(x5)
	x6 = int64(uint64(x5) >> 32)
	if x6 == 0 {
		goto A
	}
	uZ = 2
	u0 = ab + cO<<(uint(uZ)%32) + ac<<(uint(uZ)%32)
	DC = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(u0))) = DC + base.I32_wrap_i64(x6)
A:
	m.StepsLeft = b
	return
ab:
	goto aA
gN:
	uO = 2
	bw = uM
	mC = ab
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = bw << 2
	cj = *(*int32)(unsafe.Add(a, uint32(bd+mD)))
	if cj == 0 {
		goto gQ
	}
	uP = ab + bw<<3
	Fy = int64(*(*uint32)(unsafe.Add(a, uint32(uP))))
	xO = base.I64_extend_i32_u(cj)
	xP = Fy + xO*xO
	*(*uint32)(unsafe.Add(a, uint32(uP))) = uint32(xP)
	mE = 1
	dB = bw + mE
	xQ = int64(uint64(xP) >> 32)
	nq = base.I64_extend_i32_u(cj << (uint(mE) % 32))
	if (cO-bw)&mE != 0 {
		goto gR
	}
	nr = xQ
	mF = dB
gS:
	if bw != ac-uO {
		goto gT
	}
	ns = nr
gU:
	if ns == 0 {
		gp = dB
		goto B
	}
	mH = mD + (ab + ac<<(uint(uO)%32))
	FC = int64(*(*uint32)(unsafe.Add(a, uint32(mH))))
	x2 = ns + FC
	*(*uint32)(unsafe.Add(a, uint32(mH))) = uint32(x2)
	x3 = int64(uint64(x2) >> 32)
	if x3 == 0 {
		gp = dB
		goto B
	}
	uW = mH + 4
	DB = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = DB + base.I32_wrap_i64(x3)
	gp = dB
B:
	if cO != gp {
		bw = bw + 1
		mC = mC + 4
		goto gP
	}
	goto gO
gQ:
	gp = bw + 1
	goto B
gR:
	uQ = dB << 2
	uR = uQ + (ab + mD)
	Fz = int64(*(*uint32)(unsafe.Add(a, uint32(uR))))
	xR = int64(*(*uint32)(unsafe.Add(a, uint32(uQ+bd))))
	xS = xQ + Fz + xR*nq
	*(*uint32)(unsafe.Add(a, uint32(uR))) = uint32(xS)
	if cj < 0 {
		goto gV
	}
	xT = 0
gW:
	nr = int64(uint64(xS)>>32) + xT
	mF = bw + 2
	goto gS
gV:
	xT = xR
	goto gW
gT:
	gn = mF << 2
	xU = nr
	uS = ac - mF
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = gn + mC
	FA = int64(*(*uint32)(unsafe.Add(a, uint32(mG))))
	uT = gn + bd
	xV = int64(*(*uint32)(unsafe.Add(a, uint32(uT))))
	xW = xU + FA + xV*nq
	*(*uint32)(unsafe.Add(a, uint32(mG))) = uint32(xW)
	uU = mG + 4
	FB = int64(*(*uint32)(unsafe.Add(a, uint32(uU))))
	DA = base.B2i32(cj < 0)
	if cj < 0 {
		goto gY
	}
	xX = 0
gZ:
	xY = int64(*(*uint32)(unsafe.Add(a, uint32(uT+4))))
	xZ = FB + (int64(uint64(xW)>>32) + xX) + xY*nq
	*(*uint32)(unsafe.Add(a, uint32(uU))) = uint32(xZ)
	if cj < 0 {
		goto g0
	}
	x0 = 0
g1:
	x1 = int64(uint64(xZ)>>32) + x0
	uV = uS - 2
	if uV != 0 {
		gn = gn + 8
		xU = x1
		uS = uV
		goto gX
	}
	ns = x1
	goto gU
gY:
	xX = xV
	goto gZ
g0:
	x0 = xY
	goto g1
aB:
	m.StepsLeft = b - 1
	Fn429(m, ab, ci, bd, ac, cM, cN)
	a = m.M
	b = m.StepsLeft
	DE = m.G1
	if DE == 1 {
		gq = ab
		gr = ci
		gs = bd
		gt = ac
		gu = cM
		gv = cN
		gw = gj
		gx = gk
		gy = gl
		gz = 3
		goto k
	}
	goto D
	goto D
}
func Fn1367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, gC, gD, gE, gF, gG, Q, gH, gI, gJ, gK, gL, gM, gN, z, x int32
	var d3, d4, ct, d, ai, gO, gP, gQ, gR, gS, gT, gU, h, gV, gW, d5 int32
	var c, aT, gX, d6, G, cu, gY, X, gZ, d7, g0, g1, d8, g2, aj, d9 int32
	var ea, cv, cw, cx, g3, eb, g4, g5, ec, cy, cz, y, g6, aU, f, g7 int32
	var g8, g9, ha, hb, ed, ee, hc, aV, cA, hd, ef, eg, eh, ei, cB, ej int32
	var cC, aW, aX, aY, ek, he, el, em, en, ak, hf, eo, hg, cD, hh, hi int32
	var e, hj, hk, aZ, a0, hl, hm, hn, al, ho, ep, hp, eq, hq, er, es int32
	var cE, cF, hr, hs, a1, a2, ht, hu, hv, am, hw, et, hx, eu, hy, ev int32
	var ew, cG, a3, hz, hA, a4, an, hB, hC, hD, cH, hE, ex, ey, ez, cI int32
	var cJ, hF, hG, a5, a6, hH, hI, hJ, ao, hK, eA, hL, eB, hM, eC, eD int32
	var cK, cL, hN, hO, a7, a8, hP, hQ, hR, ap, hS, cM, hT, hU, eE, eF int32
	var cN, a9, hV, hW, ba, aq, hX, hY, hZ, eG, h0, eH, cO, cP, h1, h2 int32
	var bb, bc, h3, h4, h5, ar, h6, cQ, h7, h8, eI, eJ, as, bd, h9, ia int32
	var be, ib, ic, id, cR, ie, eK, cS, eL, ig, ih, bf, bg, Y, ii, ij int32
	var ik, bh, il, im, cT, in, eM, eN, cU, eO, io, ip, bi, bj, Z, iq int32
	var ir, is, bk, it, iu, cV, iv, eP, eQ, cW, cX, iw, ix, bl, bm, iy int32
	var iz, iA, at, iB, eR, iC, eS, iD, eT, eU, au, bn, iE, iF, bo, iG int32
	var iH, iI, cY, iJ, eV, eW, eX, av, bp, iK, iL, bq, iM, iN, iO, cZ int32
	var iP, eY, eZ, e0, c0, e1, iQ, iR, aw, br, L, iS, iT, iU, bs, iV int32
	var iW, c1, e2, e3, c2, bt, iX, c3, iY, iZ, i0, i1, i2, c4, i3, i4 int32
	var e4, e5, i5, i6, i7, i8, i9, ja, jb, c5, jc, e6, jd, je, bu, c6 int32
	var jf, e7, jg, jh, D, ji, jj, jk, e8, jl, jm, e9, fa, fb, jn, fc int32
	var jo, fd, fe, jp, jq, jr, js, jt, ju, c7, jv, jw, jx, c8, jy, c9 int32
	var jz, ff, da, db, jA, jB, bv, bw, jC, jD, jE, ax, jF, fg, jG, fh int32
	var jH, fi, fj, dc, dd, jI, jJ, bx, by, jK, jL, jM, ay, jN, de, jO int32
	var jP, fk, fl, az, bz, jQ, jR, bA, jS, jT, jU, df, jV, fm, fn, fo int32
	var aA, bB, jW, jX, bC, jY, jZ, j0, dg, j1, fp, fq, fr, aB, bD, j2 int32
	var j3, bE, j4, fs, j5, j6, dh, j7, ft, fu, fv, aC, bF, j8, j9, bG int32
	var ka, fw, kb, kc, di, kd, fx, fy, fz, dj, dk, ke, kf, bH, bI, kg int32
	var kh, ki, aD, kj, fA, fB, kk, fC, N, B, F, dl, kl, km, kn, ko int32
	var kp, kq, kr, ks, kt, bJ, bK, bL, fD, ku, fE, fF, fG, bM, kv, fH int32
	var aa, kw, fI, kx, ky, bN, kz, kA, kB, bO, kC, fJ, fK, bP, bQ, kD int32
	var bR, bS, bT, kE, kF, kG, dm, kH, ab, dn, H, kI, kJ, aE, fL, kK int32
	var kL, kM, kN, kO, bU, bV, O, P, kP, kQ, kR, bW, kS, kT, aF, bX int32
	var kU, kV, kW, bY, kX, kY, fM, fN, ac, I, J, fO, kZ, fP, aG, ad int32
	var k0, fQ, do, k1, k2, k3, k4, bZ, b0, E, k5, k6, k7, b1, k8, k9 int32
	var la, b2, b3, aH, lb, lc, ld, b4, le, lf, ae, b5, U, fR, lg, fS int32
	var dp, fT, lh, fU, dq, fV, li, fW, b6, aI, aJ, aK, lj, fX, fY, fZ int32
	var dr, ds, dt, du, lk, ll, b7, lm, ln, lo, f0, dv, dw, dx, dy, lp int32
	var lq, b8, b9, lr, ls, lt, ca, lu, f1, lv, f2, lw, f3, f4, f5, i int32
	var j, k, l, n, lx, dz, dA, dB, dC, dD, dE, ly, lz, lA, f6, dF int32
	var f7, aL, cb, cc, lB, lC, lD, dG, aM, lE, dH, lF, lG, lH, lI, lJ int32
	var dI, lK, lL, lM, K, f8, f9, lN, lO, lP, lQ, lR, lS, lT, aN, lU int32
	var lV, ga, dJ, af, lW, gb, lX, lY, cd, lZ, gc, dK, l3, gd, l4, l5 int32
	var aO, l6, aP, l7, ge, l8, gf, l9, dL, ma, ce, mb, mc, md, gg, me int32
	var mf, gh, dM, dN, mg, mh, mi, gi, mj, cf, cg, ch, mk, ml, mm, mn int32
	var mo, mp, dO, mq, mr, ms, gj, mt, ci, mu, gk, mv, cj, mw, mx, my int32
	var mz, mA, mB, dP, mC, mD, mE, ck, dQ, dR, mF, mG, mH, mI, mJ, mK int32
	var mL, dS, mM, gl, mN, mO, dT, mP, gm, mQ, mR, gn, gp, mS, mT, mU int32
	var mV, mW, mX, dU, mY, mZ, m0, m1, m2, gq, gr, dV, gs, gt, dW, m3 int32
	var gu, dX, gv, gw, m4, dY, dZ, gx, m5, m6, m7, o, p, q, r, s int32
	var t, u, m8, m9, na, nb, nc, nd, R, ne, nf, ng int32
	var nh, g, V, aQ, ni, W, gy, ag, cl, cm, cn, co, cp, cq, cr, nj int64
	var S, nk, aR, A, gz, gA, nl, nm, C, T, aS, d0, d1, v, d2, cs int64
	var gB, w int64
	ah = 0
	gC = m.G1
	if gC == 2 {
		goto q
	}
	z = l0
	x = l1
	d3 = l2
	d4 = ah
	ct = ah
	d = ah
	ai = ah
	g = 0
r:
	gO = m.G1
	if gO == 2 {
		goto s
	}
	h = ah
t:
	gV = m.G1
	if gV == 0 {
		goto u
	}
	c = d3
	aT = d4
v:
	gX = m.G1
	if gX == 0 {
		goto w
	}
	G = aT
	cu = ct
x:
	gY = m.G1
	if gY == 0 {
		goto y
	}
	cw = cu
	cx = ai
z:
	g3 = m.G1
	eb = 0
	if base.B2i32(g3 == eb)|base.B2i32(h == eb) != 0 {
		goto A
	}
	ec = G
B:
	cy = cw
	cz = cx
	y = ec
i:
	g6 = m.G1
	if g6 == 0 {
		goto C
	}
	aU = cy
	f = cz
D:
	g7 = m.G1
	if g7 == 0 {
		goto E
	}
	ak = aU
F:
	hf = m.G1
	if ak != 0 {
		goto G
	}
	eo = 1
H:
	if eo == 0 {
		N = z
		B = x
		F = y
		dl = ak
		S = g
		goto j
	}
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
J:
	hi = m.G1
	if hi != 0 {
		goto K
	}
	e = y&255 - 71
L:
	hj = m.G1
	if hj == 0 {
		goto M
	}
	aZ = z
	a0 = x
N:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
	al = y
P:
	ho = m.G1
	if ho == 0 {
		goto Q
	}
	es = aZ
	cE = a0
	cF = al
R:
	hr = m.G1
	if hr == 0 {
		goto S
	}
	a1 = es
	a2 = cE
T:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	am = cF
V:
	hw = m.G1
	if hw == 0 {
		goto W
	}
	ew = a1
	cG = a2
	a3 = am
X:
	hz = m.G1
	if hz == 0 {
		goto Y
	}
	a4 = ew
	an = cG
Z:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	cH = a4
ab:
	hE = m.G1
	if hE == 0 {
		goto ac
	}
	ez = cH
	cI = an
	cJ = a3
ad:
	hF = m.G1
	if hF == 0 {
		goto ae
	}
	a5 = ez
	a6 = cI
af:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
	ao = cJ
ah:
	hK = m.G1
	if hK == 0 {
		goto ai
	}
	eD = a5
	cK = a6
	cL = ao
aj:
	hN = m.G1
	if hN == 0 {
		goto ak
	}
	a7 = eD
	a8 = cK
al:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
	ap = cL
an:
	hS = m.G1
	if hS == 0 {
		goto ao
	}
	eF = a7
	cN = a8
	a9 = ap
ap:
	hV = m.G1
	if hV == 0 {
		goto aq
	}
	ba = eF
	aq = cN
ar:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(h == 7) != 0 {
		goto as
	}
	eG = ba
at:
	h0 = m.G1
	if h0 == 0 {
		goto au
	}
	eH = eG
	cO = aq
	cP = a9
av:
	h1 = m.G1
	if h1 == 0 {
		goto aw
	}
	bb = eH
	bc = cO
ax:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(h == 8) != 0 {
		goto ay
	}
	ar = cP
az:
	h6 = m.G1
	if h6 == 0 {
		goto aA
	}
	eJ = bb
	as = bc
	bd = ar
aB:
	h9 = m.G1
	if h9 == 0 {
		goto aC
	}
	be = eJ
aD:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(h == 9) != 0 {
		goto aE
	}
	cR = be
aF:
	ie = m.G1
	if ie == 0 {
		i = cR
		j = as
		k = bd
		l = e
		n = d
		v = g
		goto b
	}
	eK = cR
	cS = as
	eL = bd
aG:
	ig = m.G1
	if ig == 0 {
		goto aH
	}
	bf = eK
	bg = cS
	Y = eL
aI:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(h == 10) != 0 {
		goto aJ
	}
	bh = bg
aK:
	il = m.G1
	if il == 0 {
		goto aL
	}
	eN = bf
	cU = bh
	eO = Y
aM:
	io = m.G1
	if io == 0 {
		goto aN
	}
	bi = eN
	bj = cU
	Z = eO
aO:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(h == 11) != 0 {
		goto aP
	}
	bk = bj
aQ:
	it = m.G1
	if it == 0 {
		goto aR
	}
	eQ = bi
	cW = bk
	cX = Z
aS:
	iw = m.G1
	if iw == 0 {
		goto aT
	}
	bl = eQ
	bm = cW
aU:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(h == 12) != 0 {
		goto aV
	}
	at = cX
aW:
	iB = m.G1
	if iB == 0 {
		goto aX
	}
	eU = bl
	au = bm
	bn = at
aY:
	iE = m.G1
	if iE == 0 {
		goto aZ
	}
	bo = eU
a0:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(h == 13) != 0 {
		goto a1
	}
	cY = bo
a2:
	iJ = m.G1
	if iJ == 0 {
		goto a3
	}
	eX = cY
	av = au
	bp = bn
a4:
	iK = m.G1
	if iK == 0 {
		goto a5
	}
	bq = eX
a6:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(h == 14) != 0 {
		goto a7
	}
	cZ = bq
a8:
	iP = m.G1
	if iP == 0 {
		goto a9
	}
	e0 = cZ
	c0 = av
	e1 = bp
ba:
	iQ = m.G1
	if iQ == 0 {
		goto bb
	}
	aw = e0
	br = c0
	L = e1
bc:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 15) != 0 {
		goto bd
	}
	bs = br
be:
	iV = m.G1
	if iV == 0 {
		goto bf
	}
	c2 = aw
	bt = bs
	aQ = g
bg:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 16) != 0 {
		goto bh
	}
	c9 = c2
bi:
	jz = m.G1
	if jz == 0 {
		i = c9
		j = bt
		k = L
		l = e
		n = d
		v = aQ
		goto b
	}
	ff = c9
	da = bt
	db = L
	cl = aQ
bj:
	jA = m.G1
	if jA == 0 {
		goto bk
	}
	bv = ff
	bw = da
bl:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(h == 17) != 0 {
		goto bm
	}
	ax = db
bn:
	jF = m.G1
	if jF == 0 {
		goto bo
	}
	fj = bv
	dc = bw
	dd = ax
	cm = cl
bp:
	jI = m.G1
	if jI == 0 {
		goto bq
	}
	bx = fj
	by = dc
br:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(h == 18) != 0 {
		goto bs
	}
	ay = dd
bt:
	jN = m.G1
	if jN == 0 {
		goto bu
	}
	fl = bx
	az = by
	bz = ay
	cn = cm
bv:
	jQ = m.G1
	if jQ == 0 {
		goto bw
	}
	bA = fl
bx:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(h == 19) != 0 {
		goto by
	}
	df = bA
bz:
	jV = m.G1
	if jV == 0 {
		goto bA
	}
	fo = df
	aA = az
	bB = bz
	co = cn
bB:
	jW = m.G1
	if jW == 0 {
		goto bC
	}
	bC = fo
bD:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(h == 20) != 0 {
		goto bE
	}
	dg = bC
bF:
	j1 = m.G1
	if j1 == 0 {
		goto bG
	}
	fr = dg
	aB = aA
	bD = bB
	cp = co
bH:
	j2 = m.G1
	if j2 == 0 {
		goto bI
	}
	bE = fr
bJ:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(h == 21) != 0 {
		goto bK
	}
	dh = bE
bL:
	j7 = m.G1
	if j7 == 0 {
		goto bM
	}
	fv = dh
	aC = aB
	bF = bD
	cq = cp
bN:
	j8 = m.G1
	if j8 == 0 {
		goto bO
	}
	bG = fv
bP:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(h == 22) != 0 {
		goto bQ
	}
	di = bG
bR:
	kd = m.G1
	if kd == 0 {
		goto bS
	}
	fz = di
	dj = aC
	dk = bF
	cr = cq
bT:
	ke = m.G1
	if ke == 0 {
		goto bU
	}
	bH = fz
	bI = dj
bV:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(h == 23) != 0 {
		goto bW
	}
	aD = dk
bX:
	kj = m.G1
	if kj == 0 {
		goto bY
	}
	N = bH
	B = bI
	F = aD
	dl = e
	S = cr
j:
	kl = m.G1
	if kl == 0 {
		goto bZ
	}
	bM = dl
b0:
	kv = m.G1
	if kv == 0 {
		goto b1
	}
	aa = bM
b2:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(h == 24) != 0 {
		goto b3
	}
b4:
	ky = m.G1
	if ky != 0 {
		goto b5
	}
	bN = c + 176
b6:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(h == 25) != 0 {
		goto b7
	}
	bO = bN
b8:
	kC = m.G1
	if kC == 0 {
		goto b9
	}
	bR = N
	bS = aa
	bT = bO
	aR = S
ca:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(h == 26) != 0 {
		goto cb
	}
	dm = bR
cc:
	kH = m.G1
	if kH == 0 {
		i = dm
		j = B
		k = F
		l = bS
		n = bT
		v = aR
		goto b
	}
	ab = dm
	dn = bS
	H = bT
	A = aR
k:
	kI = m.G1
	kJ = m.G1
	if kJ != 0 {
		goto cd
	}
	aE = base.B2i32(F&255 != 45)
ce:
	if aE != 0 {
		goto cf
	}
	fL = 1
cg:
	if fL != 0 {
		goto ch
	}
	ac = ab
	I = B
	J = F
	fO = aE
ci:
	kZ = m.G1
	if kZ == 0 {
		goto cj
	}
	aG = fO
	ad = H
ck:
	k0 = m.G1
	if k0 == 0 {
		goto cl
	}
	do = aG
cm:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(h == 30) != 0 {
		goto cn
	}
co:
	k3 = m.G1
	if k3 == 0 {
		goto cp
	}
	bZ = ac
	b0 = do
	E = ad
cq:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(h == 31) != 0 {
		goto cr
	}
	b1 = b0
cs:
	k8 = m.G1
	if k8 == 0 {
		goto ct
	}
	b2 = bZ
	b3 = I
	aH = b1
cu:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(h == 32) != 0 {
		goto cv
	}
	b4 = b3
cw:
	le = m.G1
	if le == 0 {
		goto cx
	}
	b6 = b2
	aI = b4
	aJ = aH
	aK = E
	aS = A
e:
	lj = m.G1
	if lj == 0 {
		goto cy
	}
	fY = b6
cz:
	fZ = fY
	dr = aI
	ds = J
	dt = aJ
	du = aK
	d0 = aS
cA:
	lk = m.G1
	if lk == 0 {
		goto cB
	}
	b7 = fZ
cC:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(h == 33) != 0 {
		goto cD
	}
cE:
	lo = m.G1
	if lo == 0 {
		goto cF
	}
	f0 = b7
	dv = dr
	dw = ds
	dx = dt
	dy = du
	d1 = d0
cG:
	lp = m.G1
	if lp == 0 {
		goto cH
	}
	b8 = f0
	b9 = dv
cI:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(h == 34) != 0 {
		goto cJ
	}
	ca = dw
cK:
	lu = m.G1
	if lu == 0 {
		goto cL
	}
	f4 = b8
	f5 = b9
cM:
	i = f4
	j = f5
	k = ca
	l = dx
	n = dy
	v = d1
b:
	lx = m.G1
	if lx == 0 {
		goto cN
	}
	dz = i
	dA = j
	dB = k
	dC = l
	dD = n
	dE = f
	d2 = v
cO:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(h == 35) != 0 {
		goto cP
	}
cQ:
	lA = m.G1
	if lA == 0 {
		goto cR
	}
	f6 = dz
	dF = dA
	f7 = dB
	aL = dC
	cb = dD
	cc = dE
	cs = d2
cS:
	lB = m.G1
	if lB == 0 {
		goto cT
	}
	dG = f6
	aM = f7
cU:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(h == 36) != 0 {
		goto cV
	}
	ci = dF
cW:
	mu = m.G1
	if mu == 0 {
		goto cX
	}
	cj = dG
cY:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(h == 37) != 0 {
		goto cZ
	}
c0:
	m2 = m.G1
	if m2 == 0 {
		goto c1
	}
	gq = cj
	gr = ci
	dV = aM
	gs = aL
	gt = cb
	dW = cc
	gB = cs
c2:
	m3 = m.G1
	if m3 == 0 {
		goto c3
	}
	dY = gq
	dZ = gr
	gx = dV
c4:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(h == 38) != 0 {
		goto c5
	}
c6:
	m7 = m.G1
	if m7 == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 36
	gG = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(Q)))
	gI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	nh = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	gM = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	gN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	z = gH
	x = gN
	d3 = gI
	d4 = gJ
	ct = gK
	d = gL
	ai = gM
	g = nh
	goto r
a:
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = u
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 4
	nd = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = t
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 36
	m.StepsLeft = b
	return 0
s:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	h = gU
	goto t
u:
	gW = m.G0
	d5 = gW - 320
	m.G0 = d5
	c = d5
	aT = base.B2i32(z == 0)
	goto v
w:
	if aT != 0 {
		dz = z
		dA = x
		dB = aT
		dC = ct
		dD = d
		dE = ai
		d2 = g
		goto cO
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	G = d6
	cu = base.B2i32(d6 == 0)
	goto x
y:
	if cu != 0 {
		aj = ai
		goto c
	}
	if G&3 != 0 {
		aj = ai
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if X&31 != 5 {
		aj = X
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if gZ <= 0 {
		aj = X
		goto c
	}
	d7 = G + 12
	g0 = base.B2i32(X&8192 == 0)
	if X&8192 == 0 {
		goto c8
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = g1
c9:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	cy = g0
	cz = X
	y = g2
	goto i
c:
	d9 = 1
	ea = 0
	cv = base.B2i32(G&d9 == ea)
	if cv == ea {
		cy = cv
		cz = aj
		y = G >> (uint(d9) % 32)
		goto i
	}
	cw = cv
	cx = aj
	goto z
c8:
	d8 = d7
	goto c9
A:
	m.StepsLeft = b - 1
	g4 = Fn2657(m, G)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		o = z
		p = x
		q = G
		r = cw
		s = d
		t = cx
		w = g
		u = 0
		goto a
	}
	ec = g4
	goto B
C:
	aU = base.B2i32(y&255 == 0)
	f = base.I32_extend8_s(y)
	goto D
E:
	if aU != 0 {
		fZ = z
		dr = x
		ds = y
		dt = aU
		du = d
		d0 = g
		goto cA
	}
	g8 = 16777354
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if g9 == f&255 {
		goto da
	}
	ha = 16777355
	hb = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if hb == f&255 {
		aW = ha
		aX = 22
		goto f
	}
	ed = 21
	ee = 16777356
	hc = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if hc == f&255 {
		ej = ee
		cC = ed
		goto db
	}
	aV = ee
	cA = ed
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aV)))
	ef = hd ^ f&255*16843009
	eg = -2139062144
	if (16843008-ef|ef)&eg != eg {
		aW = aV
		aX = cA
		goto f
	}
	eh = 4
	ei = aV + eh
	cB = cA - eh
	if 3 < uint32(cB) {
		aV = ei
		cA = cB
		goto dc
	}
	ej = ei
	cC = cB
db:
	if cC == 0 {
		goto dd
	}
	aW = ej
	aX = cC
f:
	aY = aW
	ek = aX
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if f&255 == he {
		goto df
	}
	el = 1
	em = ek - el
	if em != 0 {
		aY = aY + el
		ek = em
		goto de
	}
dd:
	en = 0
dg:
	ak = base.B2i32(en == 0)
	goto F
da:
	aW = g8
	aX = 23
	goto f
df:
	en = aY
	goto dg
G:
	eo = hf
	goto H
I:
	cD = 1
	m.StepsLeft = b - 1
	Fn1422(m, cD, z, x)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == cD {
		o = z
		p = x
		q = y
		r = ak
		s = d
		t = f
		w = g
		u = cD
		goto a
	}
	goto J
K:
	e = ak
	goto L
M:
	switch e {
	case 0:
		eF = z
		cN = x
		a9 = y
		goto ap
	default:
		N = z
		B = x
		F = y
		dl = e
		S = g
		goto j
	case 8:
		eN = z
		cU = x
		eO = y
		goto aM
	case 11:
		eX = z
		av = x
		bp = y
		goto a4
	case 12:
		ff = z
		da = x
		db = y
		cl = g
		goto bj
	case 16:
		fo = z
		aA = x
		bB = y
		co = g
		goto bB
	case 17:
		fv = z
		aC = x
		bF = y
		cq = g
		goto bN
	case 27:
		f0 = z
		dv = x
		dw = y
		dx = e
		dy = d
		d1 = g
		goto cG
	case 28:
	case 29:
		es = z
		cE = x
		cF = y
		goto R
	case 30:
		ew = z
		cG = x
		a3 = y
		goto X
	case 31:
		ez = z
		cI = x
		cJ = y
		goto ad
	case 32:
		eD = z
		cK = x
		cL = y
		goto aj
	case 36:
		eH = z
		cO = x
		cP = y
		goto av
	case 37:
		eJ = z
		as = x
		bd = y
		goto aB
	case 40:
		eK = z
		cS = x
		eL = y
		goto aG
	case 41:
		eQ = z
		cW = x
		cX = y
		goto aS
	case 43:
		eU = z
		au = x
		bn = y
		goto aY
	case 44:
		e0 = z
		c0 = x
		e1 = y
		goto ba
	case 46:
		fj = z
		dc = x
		dd = y
		cm = g
		goto bp
	case 48:
		fl = z
		az = x
		bz = y
		cn = g
		goto bv
	case 49:
		fr = z
		aB = x
		bD = y
		cp = g
		goto bH
	case 51:
		fz = z
		dj = x
		dk = y
		cr = g
		goto bT
	}
	hk = *(*int32)(unsafe.Add(a, uint32(x+4)))
	aZ = hk
	a0 = c + 176
	goto N
O:
	m.StepsLeft = b - 1
	hm = Fn1282(m, aZ, a0)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		o = aZ
		p = a0
		q = y
		r = e
		s = d
		t = f
		w = g
		u = 2
		goto a
	}
	al = hm
	goto P
Q:
	ep = 0
	hp = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hp&61440 == 8192 {
		goto dh
	}
	eq = ep
di:
	hq = base.B2i32(al < 0)
	if al < 0 {
		goto dj
	}
	er = eq
dk:
	i = er
	j = hq
	k = al
	l = e
	n = d
	v = g
	goto b
dh:
	eq = 6
	goto di
dj:
	er = ep
	goto dk
S:
	hs = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	a1 = hs
	a2 = c + 176
	goto T
U:
	m.StepsLeft = b - 1
	hu = Fn1282(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		o = a1
		p = a2
		q = cF
		r = e
		s = d
		t = f
		w = g
		u = 3
		goto a
	}
	am = hu
	goto V
W:
	et = 0
	hx = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hx&61440 == 16384 {
		goto dl
	}
	eu = et
dm:
	hy = base.B2i32(am < 0)
	if am < 0 {
		goto dn
	}
	ev = eu
do:
	i = ev
	j = hy
	k = am
	l = e
	n = d
	v = g
	goto b
dl:
	eu = 6
	goto dm
dn:
	ev = et
	goto do
Y:
	hA = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	a4 = hA
	an = c + 176
	goto Z
aa:
	m.StepsLeft = b - 1
	hC = Fn1282(m, a4, an)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		o = a4
		p = an
		q = a3
		r = e
		s = d
		t = f
		w = g
		u = 4
		goto a
	}
	cH = hC
	goto ab
ac:
	ex = 0
	if ex <= cH {
		goto dp
	}
	ey = ex
dq:
	i = ey
	j = an
	k = a3
	l = e
	n = d
	v = g
	goto b
dp:
	ey = 6
	goto dq
ae:
	hG = *(*int32)(unsafe.Add(a, uint32(cI+4)))
	a5 = hG
	a6 = c + 176
	goto af
ag:
	m.StepsLeft = b - 1
	hI = Fn1282(m, a5, a6)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		o = a5
		p = a6
		q = cJ
		r = e
		s = d
		t = f
		w = g
		u = 5
		goto a
	}
	ao = hI
	goto ah
ai:
	eA = 0
	hL = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hL&61440 == 32768 {
		goto dr
	}
	eB = eA
ds:
	hM = base.B2i32(ao < 0)
	if ao < 0 {
		goto dt
	}
	eC = eB
du:
	i = eC
	j = hM
	k = ao
	l = e
	n = d
	v = g
	goto b
dr:
	eB = 6
	goto ds
dt:
	eC = eA
	goto du
ak:
	hO = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	a7 = hO
	a8 = c + 176
	goto al
am:
	m.StepsLeft = b - 1
	hQ = Fn1282(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		o = a7
		p = a8
		q = cL
		r = e
		s = d
		t = f
		w = g
		u = 6
		goto a
	}
	ap = hQ
	goto an
ao:
	cM = 0
	hT = *(*int32)(unsafe.Add(a, uint32(c)+200))
	hU = base.B2i32(ap < cM)
	if ap < cM {
		goto dv
	}
	eE = hT << 21 >> 31 & 6
dw:
	i = eE
	j = hU
	k = ap
	l = e
	n = d
	v = g
	goto b
dv:
	eE = cM
	goto dw
aq:
	hW = *(*int32)(unsafe.Add(a, uint32(cN+4)))
	ba = hW
	aq = c + 176
	goto ar
as:
	m.StepsLeft = b - 1
	hY = Fn1282(m, ba, aq)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		o = ba
		p = aq
		q = a9
		r = e
		s = d
		t = f
		w = g
		u = 7
		goto a
	}
	eG = hY
	goto at
au:
	i = 0
	j = aq
	k = a9
	l = e
	n = d
	v = g
	goto b
aw:
	h2 = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	bb = h2
	bc = c + 176
	goto ax
ay:
	m.StepsLeft = b - 1
	h4 = Fn1282(m, bb, bc)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		o = bb
		p = bc
		q = cP
		r = e
		s = d
		t = f
		w = g
		u = 8
		goto a
	}
	ar = h4
	goto az
aA:
	cQ = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	h8 = base.B2i32(ar < cQ)
	if ar < cQ {
		goto dx
	}
	eI = h7 << 22 >> 31 & 6
dy:
	i = eI
	j = h8
	k = ar
	l = e
	n = d
	v = g
	goto b
dx:
	eI = cQ
	goto dy
aC:
	ia = *(*int32)(unsafe.Add(a, uint32(as+4)))
	be = ia
	goto aD
aE:
	m.StepsLeft = b - 1
	ic = Fn1321(m, c, be)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		o = be
		p = as
		q = bd
		r = e
		s = d
		t = f
		w = g
		u = 9
		goto a
	}
	cR = ic
	goto aF
aH:
	ih = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	bf = 0
	bg = ih
	Y = c + 176
	goto aI
aJ:
	m.StepsLeft = b - 1
	ij = Fn1282(m, bg, Y)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		o = bf
		p = bg
		q = Y
		r = e
		s = d
		t = f
		w = g
		u = 10
		goto a
	}
	bh = ij
	goto aK
aL:
	im = base.B2i32(bh < 0)
	if bh < 0 {
		i = bf
		j = im
		k = Y
		l = e
		n = d
		v = g
		goto b
	}
	cT = 0
	in = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if cT == in {
		goto dz
	}
	eM = cT
dA:
	i = eM
	j = cT
	k = Y
	l = e
	n = d
	v = g
	goto b
dz:
	eM = 6
	goto dA
aN:
	ip = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	bi = 0
	bj = ip
	Z = c + 176
	goto aO
aP:
	m.StepsLeft = b - 1
	ir = Fn1282(m, bj, Z)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		o = bi
		p = bj
		q = Z
		r = e
		s = d
		t = f
		w = g
		u = 11
		goto a
	}
	bk = ir
	goto aQ
aR:
	iu = base.B2i32(bk < 0)
	if bk < 0 {
		i = bi
		j = iu
		k = Z
		l = e
		n = d
		v = g
		goto b
	}
	cV = 0
	iv = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if cV == iv {
		goto dB
	}
	eP = cV
dC:
	i = eP
	j = cV
	k = Z
	l = e
	n = d
	v = g
	goto b
dB:
	eP = 6
	goto dC
aT:
	ix = *(*int32)(unsafe.Add(a, uint32(cW+4)))
	bl = ix
	bm = c + 176
	goto aU
aV:
	m.StepsLeft = b - 1
	iz = Fn1282(m, bl, bm)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		o = bl
		p = bm
		q = cX
		r = e
		s = d
		t = f
		w = g
		u = 12
		goto a
	}
	at = iz
	goto aW
aX:
	eR = 0
	iC = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if iC&61440 == 4096 {
		goto dD
	}
	eS = eR
dE:
	iD = base.B2i32(at < 0)
	if at < 0 {
		goto dF
	}
	eT = eS
dG:
	i = eT
	j = iD
	k = at
	l = e
	n = d
	v = g
	goto b
dD:
	eS = 6
	goto dE
dF:
	eT = eR
	goto dG
aZ:
	iF = *(*int32)(unsafe.Add(a, uint32(au+4)))
	bo = iF
	goto a0
a1:
	m.StepsLeft = b - 1
	iH = Fn1407(m, bo, 4)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		o = bo
		p = au
		q = bn
		r = e
		s = d
		t = f
		w = g
		u = 13
		goto a
	}
	cY = iH
	goto a2
a3:
	eV = 0
	if eV <= cY {
		goto dH
	}
	eW = eV
dI:
	i = eW
	j = au
	k = bn
	l = e
	n = d
	v = g
	goto b
dH:
	eW = 6
	goto dI
a5:
	iL = *(*int32)(unsafe.Add(a, uint32(av+4)))
	bq = iL
	goto a6
a7:
	m.StepsLeft = b - 1
	iN = Fn1408(m, bq, 4)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		o = bq
		p = av
		q = bp
		r = e
		s = d
		t = f
		w = g
		u = 14
		goto a
	}
	cZ = iN
	goto a8
a9:
	eY = 0
	if eY <= cZ {
		goto dJ
	}
	eZ = eY
dK:
	i = eZ
	j = av
	k = bp
	l = e
	n = d
	v = g
	goto b
dJ:
	eZ = 6
	goto dK
bb:
	iR = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	aw = 2
	br = iR
	L = c + 176
	goto bc
bd:
	m.StepsLeft = b - 1
	iT = Fn1282(m, br, L)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		o = aw
		p = br
		q = L
		r = e
		s = d
		t = f
		w = g
		u = 15
		goto a
	}
	bs = iT
	goto be
bf:
	iW = base.B2i32(bs < 0)
	if bs < 0 {
		i = aw
		j = iW
		k = L
		l = e
		n = d
		v = g
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(c)+224))
	c1 = base.B2i32(V == 0)
	if V == 0 {
		i = aw
		j = c1
		k = L
		l = e
		n = d
		v = V
		goto b
	}
	e2 = base.B2i32(2147483647 < uint64(V+1073741824))
	if e2 != 0 {
		c2 = e2
		bt = c1
		aQ = V
		goto bg
	}
	e3 = 1
	i = base.I32_wrap_i64(V)<<(uint(e3)%32) | e3
	j = c1
	k = L
	l = e
	n = d
	v = V
	goto b
bh:
	c3 = 0
	iY = m.G1
	if iY == 2 {
		goto dL
	}
	W = aQ
	e4 = c3
	e5 = c3
dM:
	i5 = m.G1
	if i5 == 2 {
		goto dN
	}
	c5 = c3
dO:
	jc = m.G1
	if jc == 0 {
		goto dP
	}
	bu = e4
	c6 = e5
dQ:
	jf = m.G1
	e7 = 0
	if base.B2i32(jf == e7)|base.B2i32(c5 == e7) != 0 {
		goto dR
	}
	D = bu
dS:
	ji = m.G1
	if ji == 0 {
		goto dT
	}
dU:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(c5 == 1) != 0 {
		goto dV
	}
dW:
	jm = m.G1
	if jm == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jy = m.G1
	if jy == 1 {
		o = c2
		p = bt
		q = L
		r = e
		s = d
		t = f
		w = aQ
		u = 16
		goto a
	}
	c9 = c8
	goto bi
dL:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 16
	i2 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(i2)))
	ni = *(*int64)(unsafe.Add(a, uint32(c4)))
	i3 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	W = ni
	e4 = i4
	e5 = i3
	goto dM
l:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = fe
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int64)(unsafe.Add(a, uint32(c7))) = W
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = c6
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 16
	c8 = 0
	goto g
dN:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	c5 = jb
	goto dO
dP:
	if !(uint64(W+1073741824) <= 2147483647) {
		jd = *(*int32)(unsafe.Add(a, _consts[39]))
		je = *(*int32)(unsafe.Add(a, _consts[0]))
		bu = je
		c6 = jd
		goto dQ
	}
	e6 = 1
	c8 = base.I32_wrap_i64(W)<<(uint(e6)%32) | e6
	goto g
dR:
	m.StepsLeft = b - 1
	jg = Fn1440(m, bu, c6, 10, 20)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		fd = bu
		fe = 0
		goto l
	}
	D = jg
	goto dS
dT:
	jj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = jj&-253953 | 90112
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn4765(m, D)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	jl = m.G1
	if jl == e8 {
		fd = D
		fe = e8
		goto l
	}
	goto dW
dX:
	gy = W >> 63
	ag = gy ^ W - gy
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if e9&16384 != 0 {
		goto dY
	}
	jn = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int64)(unsafe.Add(a, uint32(jn))) = ag
	if 4294967296 <= uint64(ag) {
		goto dZ
	}
	fc = base.B2i32(base.I32_wrap_i64(ag) != 0)
d0:
	*(*int32)(unsafe.Add(a, uint32(D+8))) = fc
d1:
	if W < 0 {
		goto d2
	}
d3:
	c8 = D
	goto g
dY:
	*(*int64)(unsafe.Add(a, uint32(D+8))) = ag
	if base.I32_wrap_i64(ag) != 0 {
		goto d4
	}
	fa = 0
d5:
	if 4294967296 <= uint64(ag) {
		goto d6
	}
	fb = fa
d7:
	*(*int32)(unsafe.Add(a, uint32(D))) = e9&-229377 | fb
	goto d1
d4:
	fa = 32768
	goto d5
d6:
	fb = 65536
	goto d7
dZ:
	fc = 2
	goto d0
d2:
	jo = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = jo & -8193
	goto d3
bk:
	jB = *(*int32)(unsafe.Add(a, uint32(da+4)))
	bv = jB
	bw = c + 176
	goto bl
bm:
	m.StepsLeft = b - 1
	jD = Fn1282(m, bv, bw)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		o = bv
		p = bw
		q = db
		r = e
		s = d
		t = f
		w = cl
		u = 17
		goto a
	}
	ax = jD
	goto bn
bo:
	fg = 0
	jG = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if jG&61440 == 49152 {
		goto d8
	}
	fh = fg
d9:
	jH = base.B2i32(ax < 0)
	if ax < 0 {
		goto ea
	}
	fi = fh
eb:
	i = fi
	j = jH
	k = ax
	l = e
	n = d
	v = cl
	goto b
d8:
	fh = 6
	goto d9
ea:
	fi = fg
	goto eb
bq:
	jJ = *(*int32)(unsafe.Add(a, uint32(dc+4)))
	bx = jJ
	by = c + 176
	goto br
bs:
	m.StepsLeft = b - 1
	jL = Fn1282(m, bx, by)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		o = bx
		p = by
		q = dd
		r = e
		s = d
		t = f
		w = cm
		u = 18
		goto a
	}
	ay = jL
	goto bt
bu:
	de = 0
	jO = *(*int32)(unsafe.Add(a, uint32(c)+200))
	jP = base.B2i32(ay < de)
	if ay < de {
		goto ec
	}
	fk = jO << 20 >> 31 & 6
ed:
	i = fk
	j = jP
	k = ay
	l = e
	n = d
	v = cm
	goto b
ec:
	fk = de
	goto ed
bw:
	jR = *(*int32)(unsafe.Add(a, uint32(az+4)))
	bA = jR
	goto bx
by:
	m.StepsLeft = b - 1
	jT = Fn1407(m, bA, 2)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		o = bA
		p = az
		q = bz
		r = e
		s = d
		t = f
		w = cn
		u = 19
		goto a
	}
	df = jT
	goto bz
bA:
	fm = 0
	if fm <= df {
		goto ee
	}
	fn = fm
ef:
	i = fn
	j = az
	k = bz
	l = e
	n = d
	v = cn
	goto b
ee:
	fn = 6
	goto ef
bC:
	jX = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	bC = jX
	goto bD
bE:
	m.StepsLeft = b - 1
	jZ = Fn1408(m, bC, 2)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		o = bC
		p = aA
		q = bB
		r = e
		s = d
		t = f
		w = co
		u = 20
		goto a
	}
	dg = jZ
	goto bF
bG:
	fp = 0
	if fp <= dg {
		goto eg
	}
	fq = fp
eh:
	i = fq
	j = aA
	k = bB
	l = e
	n = d
	v = co
	goto b
eg:
	fq = 6
	goto eh
bI:
	j3 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	bE = j3
	goto bJ
bK:
	fs = 1
	m.StepsLeft = b - 1
	j5 = Fn1407(m, bE, fs)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == fs {
		o = bE
		p = aB
		q = bD
		r = e
		s = d
		t = f
		w = cp
		u = 21
		goto a
	}
	dh = j5
	goto bL
bM:
	ft = 0
	if ft <= dh {
		goto ei
	}
	fu = ft
ej:
	i = fu
	j = aB
	k = bD
	l = e
	n = d
	v = cp
	goto b
ei:
	fu = 6
	goto ej
bO:
	j9 = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	bG = j9
	goto bP
bQ:
	fw = 1
	m.StepsLeft = b - 1
	kb = Fn1408(m, bG, fw)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == fw {
		o = bG
		p = aC
		q = bF
		r = e
		s = d
		t = f
		w = cq
		u = 22
		goto a
	}
	di = kb
	goto bR
bS:
	fx = 0
	if fx <= di {
		goto ek
	}
	fy = fx
el:
	i = fy
	j = aC
	k = bF
	l = e
	n = d
	v = cq
	goto b
ek:
	fy = 6
	goto el
bU:
	kf = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	bH = kf
	bI = c + 176
	goto bV
bW:
	m.StepsLeft = b - 1
	kh = Fn1282(m, bH, bI)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		o = bH
		p = bI
		q = dk
		r = e
		s = d
		t = f
		w = cr
		u = 23
		goto a
	}
	aD = kh
	goto bX
bY:
	fA = 0
	nj = *(*int64)(unsafe.Add(a, uint32(c)+224))
	if nj == 0 {
		goto em
	}
	fB = fA
en:
	kk = base.B2i32(aD < 0)
	if aD < 0 {
		goto eo
	}
	fC = fB
ep:
	i = fC
	j = kk
	k = aD
	l = e
	n = d
	v = cr
	goto b
em:
	fB = 6
	goto en
eo:
	fC = fA
	goto ep
bZ:
	km = 16883993
	kn = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if kn == f&255 {
		goto eq
	}
	ko = 16883994
	kp = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if kp == f&255 {
		bJ = ko
		bK = 3
		goto h
	}
	kq = 16883995
	kr = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if kr == f&255 {
		bJ = kq
		bK = 2
		goto h
	}
	ks = 16883996
	kt = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if kt != f&255 {
	}
	bJ = ks
	bK = 1
h:
	bL = bJ
	fD = bK
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if f&255 == ku {
		goto es
	}
	fE = 1
	fF = fD - fE
	if fF != 0 {
		bL = bL + fE
		fD = fF
		goto er
	}
	fG = 0
et:
	bM = base.B2i32(fG == 0)
	goto b0
eq:
	bJ = km
	bK = 4
	goto h
es:
	fG = bL
	goto et
b1:
	if bM != 0 {
		ab = N
		dn = bM
		H = d
		A = S
		goto k
	}
	fH = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fH
	aa = fH
	goto b2
b3:
	fI = 1
	m.StepsLeft = b - 1
	Fn1422(m, fI, N, B)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == fI {
		o = N
		p = B
		q = F
		r = aa
		s = d
		t = f
		w = S
		u = 24
		goto a
	}
	goto b4
b5:
	bN = d
	goto b6
b7:
	m.StepsLeft = b - 1
	kA = Fn1282(m, aa, bN)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		o = N
		p = B
		q = F
		r = aa
		s = bN
		t = f
		w = S
		u = 25
		goto a
	}
	bO = kA
	goto b8
b9:
	if bO == -1 {
		f6 = N
		dF = B
		f7 = F
		aL = aa
		cb = bO
		cc = f
		cs = S
		goto cS
	}
	fJ = c + 248
	fK = c + 256
	switch F&255 - 65 {
	case 0:
		bP = fJ
		bQ = fK
	default:
		ab = N
		dn = fJ
		H = fK
		A = S
		goto k
	case 2:
		goto eu
	case 12:
		goto ev
	}
m:
	nk = *(*int64)(unsafe.Add(a, uint32(bP)))
	kD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = kD
	bS = bP
	bT = bQ
	aR = nk
	goto ca
eu:
	bP = c + 280
	bQ = c + 288
	goto m
ev:
	bP = c + 264
	bQ = c + 272
	goto m
cb:
	m.StepsLeft = b - 1
	kF = Fn4559(m, aR, bR)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		o = bR
		p = B
		q = F
		r = bS
		s = bT
		t = f
		w = aR
		u = 26
		goto a
	}
	dm = kF
	goto cc
cd:
	aE = dn
	goto ce
cf:
	fL = kI
	goto cg
ch:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(h == 27) != 0 {
		goto ew
	}
ex:
	kM = m.G1
	if kM == 0 {
		goto ey
	}
	bU = ab
	bV = B
	O = F
	P = aE
ez:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(h == 28) != 0 {
		goto eA
	}
	bW = bV
eB:
	kS = m.G1
	if kS == 0 {
		goto eC
	}
	aF = bU
	bX = bW
eD:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(h == 29) != 0 {
		goto eE
	}
	bY = bX
eF:
	kX = m.G1
	if kX == 0 {
		goto eG
	}
	ac = aF
	I = bY
	J = O
	fO = P
	goto ci
ew:
	m.StepsLeft = b - 1
	Fn1422(m, 2, ab, B)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		o = ab
		p = B
		q = F
		r = aE
		s = H
		t = f
		w = A
		u = 27
		goto a
	}
	goto ex
ey:
	kN = *(*int32)(unsafe.Add(a, uint32(B+8)))
	kO = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bU = 0
	bV = kO
	O = kN
	P = c + 176
	goto ez
eA:
	m.StepsLeft = b - 1
	kQ = Fn1282(m, bV, P)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		o = bU
		p = bV
		q = O
		r = P
		s = H
		t = f
		w = A
		u = 28
		goto a
	}
	bW = kQ
	goto eB
eC:
	kT = base.B2i32(bW < 0)
	if bW < 0 {
		i = bU
		j = kT
		k = O
		l = P
		n = H
		v = A
		goto b
	}
	aF = 0
	bX = c + 32
	goto eD
eE:
	m.StepsLeft = b - 1
	kV = Fn1282(m, O, bX)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		o = aF
		p = bX
		q = O
		r = P
		s = H
		t = f
		w = A
		u = 29
		goto a
	}
	bY = kV
	goto eF
eG:
	kY = base.B2i32(bY < 0)
	if bY < 0 {
		i = aF
		j = kY
		k = O
		l = P
		n = H
		v = A
		goto b
	}
	gz = *(*int64)(unsafe.Add(a, uint32(c)+176))
	gA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	fM = base.B2i32(gz != gA)
	if gz != gA {
		i = aF
		j = fM
		k = O
		l = P
		n = H
		v = A
		goto b
	}
	nl = *(*int64)(unsafe.Add(a, uint32(c)+184))
	nm = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if nl == nm {
		goto eH
	}
	fN = 0
eI:
	i = fN
	j = fM
	k = O
	l = P
	n = H
	v = A
	goto b
eH:
	fN = 6
	goto eI
cj:
	fP = f & 255
	aG = fP
	ad = base.B2i32(63 < uint32(fP))
	goto ck
cl:
	if ad != 0 {
		b6 = ac
		aI = I
		aJ = aG
		aK = ad
		aS = A
		goto e
	}
	fQ = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(aG))%64)&8070450532247928833 == 0)
	if int64(1)<<(uint(base.I64_extend_i32_u(aG))%64)&8070450532247928833 == 0 {
		b6 = ac
		aI = I
		aJ = fQ
		aK = ad
		aS = A
		goto e
	}
	do = fQ
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1422(m, 2, ac, I)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		o = ac
		p = I
		q = J
		r = do
		s = ad
		t = f
		w = A
		u = 30
		goto a
	}
	goto co
cp:
	k4 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bZ = 0
	b0 = k4
	E = c + 176
	goto cq
cr:
	m.StepsLeft = b - 1
	k6 = Fn1282(m, b0, E)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		o = bZ
		p = I
		q = J
		r = b0
		s = E
		t = f
		w = A
		u = 31
		goto a
	}
	b1 = k6
	goto cs
ct:
	k9 = base.B2i32(b1 < 0)
	if b1 < 0 {
		i = bZ
		j = I
		k = J
		l = k9
		n = E
		v = A
		goto b
	}
	la = *(*int32)(unsafe.Add(a, uint32(I+8)))
	b2 = 0
	b3 = la
	aH = c + 32
	goto cu
cv:
	m.StepsLeft = b - 1
	lc = Fn1282(m, b3, aH)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		o = b2
		p = b3
		q = J
		r = aH
		s = E
		t = f
		w = A
		u = 32
		goto a
	}
	b4 = lc
	goto cw
cx:
	lf = base.B2i32(b4 < 0)
	if b4 < 0 {
		i = b2
		j = lf
		k = J
		l = aH
		n = E
		v = A
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+128))
	C = *(*int64)(unsafe.Add(a, uint32(c)+120))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	T = *(*int64)(unsafe.Add(a, uint32(c)+264))
	U = J&255 - 60
	switch U {
	case 0:
	case 1:
		goto eJ
	case 2:
		goto eK
	default:
		b6 = b5
		aI = ae
		aJ = U
		aK = E
		aS = C
		goto e
	}
	dq = base.B2i32(C <= T)
	if dq == 0 {
		goto eL
	}
	if b5 < ae {
		goto eM
	}
	fV = 0
eN:
	li = base.B2i32(C == T)
	if C == T {
		goto eO
	}
	fW = 0
eP:
	i = fW
	j = li
	k = dq
	l = U
	n = E
	v = C
	goto b
eK:
	dp = base.B2i32(T <= C)
	if dp == 0 {
		goto eQ
	}
	if ae < b5 {
		goto eR
	}
	fT = 0
eS:
	lh = base.B2i32(C == T)
	if C == T {
		goto eT
	}
	fU = 0
eU:
	i = fU
	j = lh
	k = dp
	l = U
	n = E
	v = C
	goto b
eJ:
	if b5 == ae {
		goto eV
	}
	fR = 0
eW:
	lg = base.B2i32(C == T)
	if C == T {
		goto eX
	}
	fS = 0
eY:
	i = fS
	j = lg
	k = J
	l = U
	n = E
	v = C
	goto b
eV:
	fR = 6
	goto eW
eX:
	fS = fR
	goto eY
eQ:
	i = 6
	j = ae
	k = dp
	l = U
	n = E
	v = C
	goto b
eR:
	fT = 6
	goto eS
eT:
	fU = fT
	goto eU
eL:
	i = 6
	j = ae
	k = dq
	l = U
	n = E
	v = C
	goto b
eM:
	fV = 6
	goto eN
eO:
	fW = fV
	goto eP
cy:
	fX = base.B2i32(4294967201 <= uint32(f-127))
	if 4294967201 <= uint32(f-127) {
		gq = fX
		gr = aI
		dV = J
		gs = aJ
		gt = aK
		dW = f
		gB = aS
		goto c2
	}
	fY = fX
	goto cz
cB:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	ll = *(*int32)(unsafe.Add(a, _consts[35]))
	b7 = ll
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn1016(m, b7, 16912905, c)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		o = b7
		p = dr
		q = ds
		r = dt
		s = du
		t = f
		w = d0
		u = 33
		goto a
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	lq = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	b8 = lq
	b9 = c + 176
	goto cI
cJ:
	m.StepsLeft = b - 1
	ls = Fn1282(m, b8, b9)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		o = b8
		p = b9
		q = dw
		r = dx
		s = dy
		t = f
		w = d1
		u = 34
		goto a
	}
	ca = ls
	goto cK
cL:
	f1 = 0
	lv = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if lv&61440 == 24576 {
		goto eZ
	}
	f2 = f1
e0:
	lw = base.B2i32(ca < 0)
	if ca < 0 {
		goto e1
	}
	f3 = f2
e2:
	f4 = f3
	f5 = lw
	goto cM
eZ:
	f2 = 6
	goto e0
e1:
	f3 = f1
	goto e2
cN:
	m.G0 = c + 320
	m.StepsLeft = b
	return i
cP:
	m.StepsLeft = b - 1
	Fn4903(m, 0, 2, 3)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		o = dz
		p = dA
		q = dB
		r = dC
		s = dD
		t = dE
		w = d2
		u = 35
		goto a
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	lC = 17882132
	lD = *(*int32)(unsafe.Add(a, _consts[44]))
	dG = lC
	aM = lD
	goto cU
cV:
	dH = 0
	lF = m.G1
	if lF == 2 {
		goto e3
	}
	K = aL
	f8 = dH
	f9 = dH
e4:
	lN = m.G1
	if lN == 2 {
		goto e5
	}
	aN = dH
e6:
	lU = m.G1
	if lU == 0 {
		goto e7
	}
	dJ = f8
	af = f9
e8:
	lW = m.G1
	if lW == 0 {
		goto e9
	}
	cd = dJ
fa:
	lZ = m.G1
	if cd != 0 {
		goto fb
	}
	gc = 1
fc:
	if gc != 0 {
		goto fd
	}
	aP = cd
fe:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(aN == 1) != 0 {
		goto ff
	}
	dL = K
fg:
	ma = m.G1
	if ma == 0 {
		goto fh
	}
	ce = dL
fi:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(aN == 2) != 0 {
		goto fj
	}
	gg = ce
fk:
	me = m.G1
	if me == 0 {
		goto fl
	}
	gh = gg
fm:
	dM = gh
	dN = aP
fn:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(aN == 3) != 0 {
		goto fo
	}
	gi = dN
fp:
	mj = m.G1
	if mj == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mt = m.G1
	if mt == 1 {
		o = dG
		p = dF
		q = aM
		r = aL
		s = cb
		t = cc
		w = cs
		u = 36
		goto a
	}
	ci = gj
	goto cW
e3:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 12
	lJ = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(dI)))
	lL = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	K = lK
	f8 = lM
	f9 = lL
	goto e4
d:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = ch
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = cf
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = af
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 12
	gj = 0
	goto n
e5:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	aN = lT
	goto e6
e7:
	lV = m.G0
	ga = lV - 16
	m.G0 = ga
	dJ = base.B2i32(K == 0)
	af = ga
	goto e8
e9:
	if dJ != 0 {
		goto o
	}
	if K&3 != 0 {
		goto o
	}
	gb = *(*int32)(unsafe.Add(a, uint32(K)))
	lX = base.B2i32(gb&31 == 5)
	if gb&31 == 5 {
		dM = K
		dN = lX
		goto fn
	}
o:
	lY = *(*int32)(unsafe.Add(a, _consts[45]))
	cd = lY
	goto fa
fb:
	gc = lZ
	goto fc
fd:
	dK = cd
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l3 = m.G1
	gd = 0
	if base.B2i32(l3 == gd)|base.B2i32(aN == gd) != 0 {
		goto fs
	}
	aO = dK
ft:
	l6 = m.G1
	if l6 == 0 {
		goto fu
	}
fv:
	aP = aO
	goto fe
fs:
	m.StepsLeft = b - 1
	l4 = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		cf = K
		cg = dK
		ch = 0
		goto d
	}
	aO = l4
	goto ft
fu:
	*(*int32)(unsafe.Add(a, _consts[45])) = aO
	if aO == 0 {
		dK = aO
		goto fr
	}
	goto fv
ff:
	ge = 0
	m.StepsLeft = b - 1
	l8 = Fn5043(m, K, aP, ge, ge, K)
	a = m.M
	b = m.StepsLeft
	gf = 1
	l9 = m.G1
	if l9 == gf {
		cf = K
		cg = aP
		ch = gf
		goto d
	}
	dL = l8
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dL
	ce = af + 12
	goto fi
fj:
	m.StepsLeft = b - 1
	mc = Fn4050(m, ce)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		cf = ce
		cg = aP
		ch = 2
		goto d
	}
	gg = mc
	goto fk
fl:
	mf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gh = mf
	goto fm
fo:
	m.StepsLeft = b - 1
	mh = Fn1278(m, dM)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		cf = dM
		cg = dN
		ch = 3
		goto d
	}
	gi = mh
	goto fp
fq:
	m.G0 = af + 16
	gj = gi
	goto n
cX:
	gk = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gk
	*(*int32)(unsafe.Add(a, uint32(gk))) = ci
	mv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cj = mv
	goto cY
cZ:
	mx = m.G1
	if mx == 2 {
		goto fw
	}
	ck = 16783008
	dQ = aM
	dR = cj
fx:
	mF = m.G1
	if mF == 2 {
		goto fy
	}
	dS = 0
fz:
	mM = m.G1
	gl = 0
	if base.B2i32(mM == gl)|base.B2i32(dS == gl) != 0 {
		goto fA
	}
	dT = ck
fB:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(dS == 1) != 0 {
		goto fC
	}
fD:
	mR = m.G1
	if mR == 0 {
		goto fE
	}
fF:
	m1 = m.G1
	if m1 == 1 {
		o = cj
		p = ci
		q = aM
		r = aL
		s = cb
		t = cc
		w = cs
		u = 37
		goto a
	}
	goto c0
fw:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 12
	mB = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(dP)))
	mD = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	ck = mC
	dQ = mD
	dR = mE
	goto fx
p:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = gp
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = gn
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = dR
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 12
	goto fF
fy:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 4
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	dS = mL
	goto fz
fA:
	m.StepsLeft = b - 1
	mN = Fn1115(m, ck, dQ, dR)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		gn = ck
		gp = 0
		goto p
	}
	dT = mN
	goto fB
fC:
	m.StepsLeft = b - 1
	Fn1138(m, dT)
	a = m.M
	b = m.StepsLeft
	gm = 1
	mQ = m.G1
	if mQ == gm {
		gn = dT
		gp = gm
		goto p
	}
	goto fD
fE:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dW
	gu = 16868143
	dX = dV & 255
	if dX == 92 {
		goto fG
	}
	gv = 16938476
fH:
	if dX == 39 {
		goto fI
	}
	gw = gv
fJ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gw
	m4 = *(*int32)(unsafe.Add(a, _consts[35]))
	dY = m4
	dZ = c + 16
	gx = dX
	goto c4
fG:
	gv = gu
	goto fH
fI:
	gw = gu
	goto fJ
c5:
	m.StepsLeft = b - 1
	Fn1016(m, dY, 16910718, dZ)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		o = dY
		p = dZ
		q = gx
		r = gs
		s = gt
		t = dW
		w = gB
		u = 38
		goto a
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1530(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, mB, mC, mD, mE, mF, B, mG, mH, mI, mJ, mK, mL, mM, mN, mO int32
	var mP, mQ, mR, mS, mT, e, ad, g1, g2, g3, aC, g4, g5, aD, aE, C int32
	var z, ae, A, mU, mV, mW, mX, mY, mZ, m0, f, m1, m2, g6, g7, g8 int32
	var g9, ha, m3, hb, a3, am, c, af, aF, m4, m5, b7, m6, hc, hd, he int32
	var ag, ah, ai, a4, hf, hg, hh, ed, m7, hi, hj, m8, b8, b9, aG, m9 int32
	var na, Q, ee, nb, a5, nc, nd, ne, hk, a6, nf, ng, nh, hl, hm, hn int32
	var ef, eg, ni, ho, nj, nk, hp, D, eh, nl, ei, hq, hr, nm, ej, hs int32
	var ht, ca, an, ek, cb, hu, T, el, hv, em, nn, hw, no, hx, np, nq int32
	var nr, hy, en, hz, hA, hB, hC, hD, ns, hE, hF, nt, hG, nu, hH, eo int32
	var nv, ep, eq, hI, hJ, hK, hL, hM, cc, cd, ce, nw, cf, hN, er, es int32
	var nx, aj, et, cg, a7, ch, aH, aI, ao, ny, nz, ci, nA, cj, nB, aJ int32
	var nC, nD, nE, nF, nG, aK, nH, nI, nJ, nK, nL, nM, eu, hO, hP, hQ int32
	var hR, hS, nN, nO, nP, nQ, nR, nS, nT, hT, nU, hU, hV, nV, nW, a8 int32
	var hW, a9, ba, nX, nY, hX, hY, nZ, n0, ev, hZ, n1, ew, ex, ey, n2 int32
	var n3, h0, n4, h1, ez, eA, n5, h2, n6, n7, n8, n9, oa, ob, oc, od int32
	var h3, oe, h4, of, og, oh, oi, oj, ok, aL, ol, om, on, h5, oo, op int32
	var oq, h6, eB, g, or, os, ck, eC, h7, ot, cl, bb, cm, eD, ou, aM int32
	var aN, ov, ow, cn, h8, ox, h9, co, eE, eF, cp, eG, oy, oz, oA, ia int32
	var oB, ib, ic, cq, ap, cr, cs, bc, oC, id, ct, ie, ig, ih, ii, cu int32
	var ij, ik, il, im, oD, bd, in, cv, io, ip, be, iq, cw, oE, eH, ir int32
	var is, oF, it, iu, oG, oH, oI, oJ, iv, oK, iw, ix, oL, cx, eI, bf int32
	var eJ, R, eK, eL, oM, iy, eM, iz, eN, iA, oN, iB, iC, iD, eO, cy int32
	var eP, cz, aq, aO, aP, oO, eQ, aQ, ar, oP, iE, cA, iF, iG, oQ, oR int32
	var eR, iH, eS, cB, eT, oS, iI, oT, oU, oV, oW, oX, cC, oY, oZ, o0 int32
	var o1, eU, cD, bg, iJ, o2, o3, o4, o5, o6, o7, o8, bh, o9, pa, as int32
	var pb, cE, bi, pc, eV, pd, eW, aR, pe, iK, iL, pf, pg, iM, ph, pi int32
	var cF, pj, pk, iN, pl, pm, eX, eY, pn, po, pp, pq, iO, iP, pr, ps int32
	var pt, pu, cG, cH, cI, pv, pw, px, py, pz, pA, cJ, pB, pC, pD, pE int32
	var pF, aS, eZ, cK, pG, cL, pH, e0, bj, e1, e2, e3, pI, iQ, iR, cM int32
	var e4, e5, e6, iS, iT, pJ, iU, iV, ak, pK, iW, iX, iY, iZ, d, i0 int32
	var i1, i2, bk, bl, bm, bn, pL, i3, i4, i5, e7, cN, pM, i6, e8, cO int32
	var pN, i7, i8, i9, ja, jb, cP, jc, pO, jd, pP, e9, fa, fb, pQ, fc int32
	var pR, fd, cQ, pS, je, cR, cS, cT, cU, pT, cV, fe, ff, cW, aT, pU int32
	var bo, at, pV, pW, cX, jf, pX, pY, cY, cZ, fg, fh, pZ, p0, c0, bp int32
	var bq, au, p1, p2, c1, p3, br, p4, c2, c3, p5, p6, p7, p8, p9, qa int32
	var jg, qb, U, qc, qd, qe, qf, qg, qh, qi, jh, qj, ji, qk, ql, jj int32
	var qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, jk, qx, qy, qz, c4 int32
	var qA, c5, qB, jl, qC, qD, jm, jn, jo, jp, fi, fj, qE, jq, jr, fk int32
	var bs, c6, qF, c7, qG, qH, qI, qJ, qK, qL, js, qM, V, qN, qO, qP int32
	var qQ, qR, qS, qT, jt, qU, ju, qV, qW, jv, qX, qY, qZ, q0, q1, q2 int32
	var q3, q4, q5, q6, q7, jw, q8, q9, ra, c8, rb, c9, rc, jx, jy, jz int32
	var jA, rd, jB, jC, jD, jE, da, jF, jG, jH, re, fl, rf, db, fm, jI int32
	var rg, jJ, rh, ri, rj, rk, rl, rm, dc, rn, jK, ro, jL, fn, dd, W int32
	var jM, jN, de, jO, rp, rq, fo, rr, jP, fp, df, fq, jQ, jR, jS, jT int32
	var fr, jU, jV, jW, jX, rs, fs, rt, ft, ru, fu, rv, fv, dg, rw, rx int32
	var jY, ry, fw, rz, jZ, j0, j1, aU, j2, j3, j4, fx, fy, fz, fA, j5 int32
	var fB, fC, aV, j6, rA, j7, fD, j8, dh, fE, av, rB, j9, ka, fF, fG int32
	var fH, fI, al, di, kb, rC, kc, rD, dj, aw, rE, kd, bt, ke, aW, kf int32
	var rF, kg, rG, rH, kh, ki, rI, rJ, rK, rL, rM, kj, kk, kl, dk, fJ int32
	var fK, dl, bu, dm, rN, km, ax, kn, bv, rO, dn, rP, rQ, ko, fL, rR int32
	var rS, fM, rT, kp, fN, kq, kr, ks, kt, ku, rU, kv, kw, kx, ky, kz int32
	var bw, kA, bx, kB, rV, kC, kD, do, fO, fP, rW, kE, ay, by, kF, rX int32
	var dp, rY, rZ, kG, fQ, r0, r1, fR, r2, kH, fS, kI, kJ, kK, fT, fU int32
	var r3, kL, dq, kM, kN, kO, kP, kQ, fV, fW, fX, fY, fZ, r4, dr, kR int32
	var kS, kT, kU, f0, f1, f2, f3, f4, f5, f6, r5, ds, kV, kW, kX, kY int32
	var kZ, bz, H, bA, J, K, L, N, O, P, r6, k0, k1, az, bB, r7 int32
	var k2, r8, k3, r9, sa, sb, sc, sd, dt, se, sf, sg, sh, f7, f8, du int32
	var k4, si, sj, sk, sl, sm, sn, so, k5, sp, sq, bC, f9, ga, sr, k6 int32
	var gb, ss, st, k7, su, sv, sw, sx, sy, sz, sA, dv, sB, sC, sD, k8 int32
	var sE, k9, la, sF, sG, dw, sH, lb, sI, sJ, sK, sL, sM, dx, sN, sO int32
	var sP, sQ, gc, gd, dy, lc, sR, sS, sT, sU, sV, sW, sX, ld, sY, sZ int32
	var bD, ge, gf, s0, le, gg, s1, s2, lf, s3, s4, s5, s6, s7, s8, s9 int32
	var dz, ta, tb, tc, lg, td, X, te, tf, tg, lh, li, gh, Y, Z, th int32
	var bE, lj, dA, ti, tj, tk, tl, tm, tn, lk, gi, to, dB, tp, gj, tq int32
	var ll, tr, dC, ts, tt, tu, tv, tw, tx, lm, ty, aa, tz, tA, tB, tC int32
	var tD, tE, tF, ln, tG, lo, tH, tI, lp, tJ, tK, tL, tM, tN, tO, tP int32
	var tQ, tR, tS, tT, lq, tU, tV, tW, dD, tX, dE, tY, tZ, lr, ls, lt int32
	var lu, dF, dG, t0, gk, lv, gl, dH, t1, lw, t2, t3, t4, t5, dI, t6 int32
	var bF, t7, lx, bG, dJ, t8, t9, ua, ub, uc, ud, ly, ue, ab, uf, ug int32
	var uh, ui, uj, uk, ul, lz, um, lA, un, uo, lB, up, uq, ur, us, ut int32
	var uu, uv, uw, ux, uy, uz, lC, uA, uB, uC, dK, uD, gm, uE, uF, gn int32
	var lD, lE, lF, gp, aX, uG, uH, dL, uI, bH, aY, uJ, dM, uK, lG, dN int32
	var dO, gq, gr, gs, uL, uM, dP, bI, bJ, bK, bL, uN, dQ, uO, gt, uP int32
	var lH, gu, uQ, lI, uR, lJ, lK, bM, bN, bO, bP, aZ, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, uS, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, uT, uU, uV, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, uW, uX, uY, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, uZ, u0, u1, h, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, u2, u3, u4, u5 int32
	var u6, u7, E, u8, u9, va int32
	var vb, S, l2, l3, aA, gK, l4, b0, aB, l5, vc, gL, vd, gM, l6, l7 int64
	var l8, d6, l9, ma, mb, b1, ve, gN, vf, gO, mc, md, me, d7, vg, gP int64
	var mf, ac, mg, vh, a0, vi, gQ, vj, gR, mh, mi, mj, d8, gS, gT, vk int64
	var mk, b2, vl, ml, mm, a1, vm, gU, vn, gV, mn, mo, mp, d9, vo, mq int64
	var b3, gW, ea, mr, x int64
	var vp, I, vq, ms, mt, gX, vr, mu, vs, mv, eb, a2, gY, mw, F, vt float64
	var b4, gZ, mx, vu, vv, my, mz, b5, b6, g0, ec, mA, y float64
	_, _, _, _ = n6, pk, po, ps
	G = 0
	mB = m.G1
	if mB == 2 {
		goto B
	}
	e = l0
	ad = l1
	g1 = G
	g2 = G
	g3 = G
	aC = G
	g4 = G
	g5 = G
	aD = G
	aE = G
	C = G
	z = G
	ae = G
	A = G
	S = 0
	I = float64(0)
C:
	mU = m.G1
	if mU == 2 {
		goto D
	}
	f = G
E:
	m1 = m.G1
	if m1 == 0 {
		goto F
	}
	a3 = g1
	am = g2
	c = g3
	af = g4
	aF = g5
G:
	m4 = m.G1
	if m4 == 0 {
		goto H
	}
	b7 = a3
I:
	m6 = m.G1
	if m6 == 0 {
		goto J
	}
	hd = ad
	he = b7
	ag = aC
	ah = aD
	ai = aE
K:
	a4 = hd
	hf = he
	hg = am
	hh = af
	ed = aF
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = m.G1
	if m7 == 0 {
		goto M
	}
	b8 = hf
	b9 = hg
	aG = hh
N:
	m9 = m.G1
	if m9 == 0 {
		goto O
	}
	Q = b8
	ee = ed
P:
	nb = m.G1
	if nb == 0 {
		goto Q
	}
	ef = b9
	eg = ee
R:
	ni = m.G1
	ho = 0
	if base.B2i32(ni == ho)|base.B2i32(f == ho) != 0 {
		goto S
	}
	hp = ef
T:
	D = hp
	eh = eg
o:
	nl = m.G1
	if nl == 0 {
		goto U
	}
	hI = Q
	hJ = D
	hK = aG
	hL = eh
V:
	hM = hI
	cc = hJ
	cd = hK
	ce = hL
W:
	nw = m.G1
	if nw == 0 {
		goto X
	}
	er = a4
	es = hM
Y:
	nx = m.G1
	if nx == 0 {
		bM = e
		bN = er
		bO = es
		bP = cc
		aZ = c
		bQ = ag
		bR = cd
		bS = ce
		bT = f
		bU = ah
		bV = ai
		bW = C
		bX = z
		bY = ae
		bZ = A
		b3 = S
		b6 = I
		goto b
	}
	aj = er
	et = es
	cg = cc
	a7 = ag
	ch = cd
	aH = ce
	aI = ah
	ao = ai
p:
	ny = m.G1
	if ny == 0 {
		goto Z
	}
	ci = et
aa:
	nA = m.G1
	if nA == 0 {
		goto ab
	}
	cj = ci
ac:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(f == 1) != 0 {
		goto ad
	}
ae:
	op = m.G1
	if op == 0 {
		goto af
	}
	h6 = ae
ag:
	eB = cj
	g = h6
ah:
	or = m.G1
	if or == 0 {
		goto ai
	}
	cl = eB
	bb = cg
	cm = a7
	eD = ch
aj:
	ou = m.G1
	if ou == 0 {
		goto ak
	}
	co = cl
	eE = bb
	eF = eD
	cp = aH
	eG = ao
al:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(f == 2) != 0 {
		goto am
	}
an:
	oA = m.G1
	if oA == 0 {
		goto ao
	}
	ib = co
	ic = eE
ap:
	cq = ib
	ap = ic
	cr = eF
	cs = cp
	bc = eG
i:
	oC = m.G1
	if oC == 0 {
		goto aq
	}
	cx = aj
	eI = cq
	bf = ap
	eJ = cm
	R = cr
	eK = cs
	eL = aI
ar:
	oM = m.G1
	if oM == 0 {
		goto as
	}
	cy = cx
	eP = eI
	cz = eJ
	aq = eK
	aO = eL
	aP = bc
at:
	oO = m.G1
	if oO == 0 {
		goto au
	}
	aQ = eP
	ar = cz
	aA = S
av:
	oP = m.G1
	if oP == 0 {
		goto aw
	}
	eS = e
	cB = cy
	eT = bf
ax:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(f == 3) != 0 {
		goto ay
	}
az:
	pF = m.G1
	if pF == 0 {
		goto aA
	}
	aS = eS
	eZ = cB
	cK = eT
aB:
	pG = m.G1
	if pG == 0 {
		goto aC
	}
	e0 = aS
	bj = eZ
	e1 = aQ
	e2 = cK
	e3 = ar
	gK = aA
aD:
	pI = m.G1
	if pI == 0 {
		goto aE
	}
	iR = aq
aF:
	cM = e0
	e4 = bj
	e5 = e1
	e6 = e2
	iS = e3
	iT = iR
	l4 = gK
aG:
	pJ = m.G1
	if pJ == 0 {
		goto aH
	}
	iX = e4
	iY = e5
	iZ = iT
aI:
	d = cM
	i0 = iX
	i1 = iY
	i2 = e6
	bk = iS
	bl = iZ
	bm = aO
	bn = aP
	aB = l4
aJ:
	pL = m.G1
	if pL == 0 {
		goto aK
	}
	cV = i0
	fe = i1
	ff = i2
	cW = bk
	aT = bl
	a2 = I
aL:
	pU = m.G1
	if pU == 0 {
		goto aM
	}
	cY = cV
	cZ = fe
	fg = ff
	fh = cW
aN:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(f == 4) != 0 {
		goto aO
	}
aP:
	c0 = cY
	bp = cZ
	bq = fg
	au = fh
j:
	p1 = m.G1
	if p1 == 0 {
		goto aQ
	}
	c1 = c0
aR:
	p3 = m.G1
	if p3 == 0 {
		goto aS
	}
	c2 = c1
	c3 = bp
aT:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(f == 5) != 0 {
		goto aU
	}
	c5 = c3
aV:
	qB = m.G1
	if qB == 0 {
		goto aW
	}
	jo = c2
	jp = c5
	mb = aB
	mw = a2
aX:
	fi = jo
	fj = jp
	b1 = mb
	F = mw
q:
	qE = m.G1
	if qE == 0 {
		goto aY
	}
	fk = fi
	bs = fj
	c6 = bq
aZ:
	qF = m.G1
	if qF == 0 {
		goto a0
	}
	c7 = fk
a1:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(f == 6) != 0 {
		goto a2
	}
	c9 = c7
a3:
	rc = m.G1
	if rc == 0 {
		goto a4
	}
	jB = c9
	jC = bs
	jD = au
	jE = aT
	mf = b1
a5:
	da = jB
	jF = jC
	jG = jD
	jH = jE
	ac = mf
a6:
	re = m.G1
	if re != 0 {
		goto a7
	}
	fl = base.B2i32(R == 0)
a8:
	rf = m.G1
	if rf == 0 {
		goto a9
	}
	j0 = da
	j1 = fl
	aU = R
	j2 = jH
	j3 = z
ba:
	j4 = j0
	fx = j1
	fy = c6
	fz = jG
	fA = j2
	j5 = bm
	fB = bn
	fC = C
	aV = j3
	j6 = A
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = m.G1
	if rA == 0 {
		goto bc
	}
	dh = j4
	fE = j5
	av = j6
bd:
	rB = m.G1
	if dh != 0 {
		goto be
	}
	j9 = 1
bf:
	if j9 != 0 {
		goto bg
	}
	kU = dh
	f0 = fx
	f1 = fy
	f2 = fz
	f3 = fA
	f4 = fE
	f5 = fB
	f6 = fC
bh:
	r5 = m.G1
	if r5 == 0 {
		goto bi
	}
	kW = kU
	kX = aV
bj:
	kY = kW
	kZ = f0
	bz = f1
	H = f2
	bA = aU
	J = f3
	K = f4
	L = f5
	N = f6
	O = kX
	P = av
bk:
	r6 = m.G1
	if r6 == 0 {
		goto bl
	}
	az = kY
	bB = kZ
bm:
	r7 = m.G1
	if bB != 0 {
		goto bn
	}
	k2 = 1
bo:
	if k2 != 0 {
		goto bp
	}
	la = bB
bq:
	sF = m.G1
	if sF == 0 {
		goto br
	}
	dw = la
bs:
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(f == 10) != 0 {
		goto bt
	}
	X = dw
bu:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(f == 11) != 0 {
		goto bv
	}
bw:
	tg = m.G1
	if tg == 0 {
		goto bx
	}
	gh = az
	Y = bz
	Z = bA
by:
	th = m.G1
	if th == 0 {
		goto bz
	}
	dA = gh
bA:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(f == 12) != 0 {
		goto bB
	}
bC:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(f == 13) != 0 {
		goto bD
	}
bE:
	tm = m.G1
	if tm == 0 {
		goto bF
	}
	lk = dA
bG:
	gi = lk
bH:
	to = m.G1
	if to != 0 {
		goto bI
	}
	dB = base.B2i32(gi&4096 == 0)
bJ:
	tp = m.G1
	if tp == 0 {
		goto bK
	}
	gj = dB
	a0 = ac
bL:
	tq = m.G1
	if tq == 0 {
		goto bM
	}
	dC = gj
bN:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(f == 14) != 0 {
		goto bO
	}
	dE = dC
bP:
	tY = m.G1
	if tY == 0 {
		goto bQ
	}
	lt = dE
	lu = X
	mk = a0
bR:
	dF = lt
	dG = lu
	b2 = mk
k:
	t0 = m.G1
	if t0 == 0 {
		goto bS
	}
	lv = dF
	mm = b2
bT:
	gl = lv
	dH = dG
	a1 = mm
bU:
	t1 = m.G1
	if Y != 0 {
		goto bV
	}
	lw = 1
bW:
	if lw != 0 {
		goto bX
	}
bY:
	t4 = m.G1
	if t4 == 0 {
		goto bZ
	}
	dI = gl
b0:
	t6 = m.G1
	if t6 == 0 {
		goto b1
	}
	bG = dI
	dJ = dH
	b4 = F
b2:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(f == 16) != 0 {
		goto b3
	}
	gm = dJ
b4:
	uE = m.G1
	if uE == 0 {
		goto b5
	}
	lE = bG
	lF = gm
	mz = b4
b6:
	gp = lE
	aX = lF
	b5 = mz
r:
	uG = m.G1
	if uG == 0 {
		goto b7
	}
	dL = gp
b8:
	uI = m.G1
	if uI == 0 {
		goto b9
	}
	dN = dL
	dO = aX
	gq = Y
	gr = H
	gs = Z
ca:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(f == 17) != 0 {
		goto cb
	}
cc:
	dP = dN
	bI = dO
	bJ = gq
	bK = gr
	bL = gs
l:
	uN = m.G1
	if uN == 0 {
		goto cd
	}
	lJ = d
	lK = dP
ce:
	bM = lJ
	bN = lK
	bO = bI
	bP = bJ
	aZ = c
	bQ = bK
	bR = bL
	bS = J
	bT = f
	bU = K
	bV = L
	bW = N
	bX = O
	bY = g
	bZ = P
	b3 = a1
	b6 = b5
b:
	uS = m.G1
	if uS == 0 {
		goto cf
	}
	gv = bM
	gw = bN
	gx = bO
	gy = bP
	gz = aZ
	gA = bQ
	gB = bR
	gC = bS
	gD = bT
	gE = bU
	gF = bV
	gG = bW
	gH = bX
	gI = bY
	gJ = bZ
	gW = b3
	g0 = b6
cg:
	uT = m.G1
	if base.B2i32(uT == 0)|base.B2i32(gD == 18) != 0 {
		goto ch
	}
ci:
	uV = m.G1
	if uV == 0 {
		goto cj
	}
	dR = gv
	dS = gw
	dT = gx
	dU = gy
	dV = gz
	dW = gA
	dX = gB
	dY = gC
	dZ = gD
	d0 = gE
	d1 = gF
	d2 = gG
	d3 = gH
	d4 = gI
	d5 = gJ
	ea = gW
	ec = g0
s:
	uW = m.G1
	if base.B2i32(uW == 0)|base.B2i32(dZ == 19) != 0 {
		goto ck
	}
cl:
	uY = m.G1
	if uY == 0 {
		goto cm
	}
	lL = dR
	lM = dS
	lN = dT
	lO = dU
	lP = dV
	lQ = dW
	lR = dX
	lS = dY
	lT = dZ
	lU = d0
	lV = d1
	lW = d2
	lX = d3
	lY = d4
	lZ = d5
	mr = ea
	mA = ec
cn:
	uZ = m.G1
	if base.B2i32(uZ == 0)|base.B2i32(lT == 20) != 0 {
		goto co
	}
cp:
	u1 = m.G1
	if u1 == 0 {
		goto cq
	}
	m.StepsLeft = b
	return
B:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 72
	mF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(B)))
	mH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	mK = *(*int32)(unsafe.Add(a, uint32(B)+20))
	mL = *(*int32)(unsafe.Add(a, uint32(B)+24))
	mM = *(*int32)(unsafe.Add(a, uint32(B)+28))
	mN = *(*int32)(unsafe.Add(a, uint32(B)+32))
	mO = *(*int32)(unsafe.Add(a, uint32(B)+36))
	vb = *(*int64)(unsafe.Add(a, uint32(B)+40))
	vp = *(*float64)(unsafe.Add(a, uint32(B)+48))
	mP = *(*int32)(unsafe.Add(a, uint32(B)+56))
	mQ = *(*int32)(unsafe.Add(a, uint32(B)+60))
	mR = *(*int32)(unsafe.Add(a, uint32(B)+64))
	mS = *(*int32)(unsafe.Add(a, uint32(B)+68))
	mT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = mG
	ad = mT
	g1 = mH
	g2 = mI
	g3 = mJ
	aC = mK
	g4 = mL
	g5 = mM
	aD = mN
	aE = mO
	C = mP
	z = mQ
	ae = mR
	A = mS
	S = vb
	I = vp
	goto C
a:
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = w
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 + 4
	u7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = x
	*(*float64)(unsafe.Add(a, uint32(E)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+68)) = v
	u8 = m.G2
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = va + 72
	m.StepsLeft = b
	return
D:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	f = m0
	goto E
F:
	m2 = m.G0
	g6 = 432
	g7 = m2 - g6
	m.G0 = g7
	g8 = int32(uint32(ad)>>11) & 4
	g9 = e + 12
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(g9))))
	m3 = g8 | ha&65531
	*(*uint16)(unsafe.Add(a, uint32(g9))) = uint16(m3)
	hb = *(*int32)(unsafe.Add(a, uint32(e+g6)))
	a3 = base.B2i32(hb == 0)
	am = hb
	c = g7
	af = ha
	aF = g8
	goto G
H:
	if a3 != 0 {
		bM = e
		bN = ad
		bO = a3
		bP = am
		aZ = c
		bQ = aC
		bR = af
		bS = aF
		bT = f
		bU = aD
		bV = aE
		bW = C
		bX = z
		bY = ae
		bZ = A
		b3 = S
		b6 = I
		goto b
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if m5 == 0 {
		bM = e
		bN = ad
		bO = a3
		bP = am
		aZ = c
		bQ = aC
		bR = af
		bS = aF
		bT = f
		bU = aD
		bV = aE
		bW = C
		bX = z
		bY = ae
		bZ = A
		b3 = S
		b6 = I
		goto b
	}
	b7 = ad & 1024
	goto I
J:
	if b7 != 0 {
		aj = ad
		et = b7
		cg = am
		a7 = aC
		ch = af
		aH = aF
		aI = aD
		ao = aE
		goto p
	}
	hc = base.B2i32(af&40 == 0)
	if af&40 == 0 {
		aj = ad
		et = hc
		cg = am
		a7 = aC
		ch = af
		aH = aF
		aI = aD
		ao = aE
		goto p
	}
	hd = 0
	he = hc
	ag = e + 456
	ah = e + 392
	ai = e + 396
	goto K
M:
	hi = e + a4
	hj = hi + 68
	m8 = *(*int32)(unsafe.Add(a, uint32(hj)))
	b8 = m8
	b9 = hi
	aG = hj
	goto N
O:
	if b8 != 0 {
		hM = b8
		cc = b9
		cd = aG
		ce = ed
		goto W
	}
	na = *(*int32)(unsafe.Add(a, uint32(ag)))
	Q = b9 + 32
	ee = base.B2i32(na == 0)
	goto P
Q:
	if ee == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	nf = base.B2i32(a6 == 0)
	if a6 == 0 {
		hm = a6
		hn = nf
		goto t
	}
	ng = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(ah)))
	hl = nh - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hl
	D = a6
	eh = hl
	goto o
t:
	ef = hm
	eg = hn
	goto R
cr:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	nc = base.B2i32(a5 == 0)
	if a5 == 0 {
		hm = a5
		hn = nc
		goto t
	}
	nd = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(ah)))
	hk = ne - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hk
	D = a5
	eh = hk
	goto o
S:
	m.StepsLeft = b - 1
	nj = Fn1591(m, e)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		h = e
		i = a4
		j = Q
		k = ef
		l = c
		n = ag
		o = aG
		p = eg
		q = ah
		r = ai
		s = C
		t = z
		u = ae
		v = A
		x = S
		y = I
		w = 0
		goto a
	}
	hp = nj
	goto T
U:
	ei = *(*int32)(unsafe.Add(a, uint32(D+24)))
	hq = ei + 4
	hr = base.I32_rem_u_s(hq, int32(20))
	if hr == 0 {
		goto cs
	}
	ej = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
	hs = ei - hr
	ht = hs + 24
	if 19 < uint32(ht&65532-20) {
		ca = ej
		an = ht
		goto u
	}
	ca = ej
	an = ej + hs + 4
u:
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(D+28))) = an
	*(*int32)(unsafe.Add(a, uint32(D+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(D+16))) = Q
	ek = base.I32_extend16_s(ca)
	cb = base.I32_div_u_s(ei-an+65536, ek)
	*(*uint16)(unsafe.Add(a, uint32(D+2))) = uint16(cb)
	hu = cb*ek + an
	if uint32(an) < uint32(hu) {
		goto ct
	}
cu:
	en = D + 36
	hz = 40
	*(*int32)(unsafe.Add(a, uint32(en))) = Q + hz
	hA = Q + 44
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(D+hz))) = hB
	hC = 4
	*(*uint16)(unsafe.Add(a, uint32(D+hC))) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(hB))) = en
	hD = Q + hC
	ns = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = 1
	*(*int32)(unsafe.Add(a, uint32(hD))) = ns + hE
	*(*int32)(unsafe.Add(a, uint32(hA))) = en
	hF = Q - -64
	nt = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = nt + hE
	hG = Q + 68
	nu = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = nu + cb&65535
	hH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(D+20))) = hH
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(D+2))))
	ep = eo - nv
	if uint32(eo) < uint32(ep) {
		goto cv
	}
	eq = ep
cw:
	*(*int32)(unsafe.Add(a, uint32(ag))) = eq
	hI = eq
	hJ = ep
	hK = eo
	hL = hH
	goto V
cs:
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	ca = nm
	an = hq
	goto u
ct:
	el = an
	em = 0
	T = el
	hv = em
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	nn = *(*int32)(unsafe.Add(a, uint32(T&-65536)))
	hw = T & 65535
	no = base.I32_div_u_s(hw, int32(320))
	hx = nn + no<<2 + 2516
	np = *(*int32)(unsafe.Add(a, uint32(hx)))
	nq = base.I32_div_u_s(hw, int32(20))
	*(*int32)(unsafe.Add(a, uint32(hx))) = np & int32(int64(int32(3)<<(uint(nq<<1)%32))^int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(T+4))) = hv
	nr = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = nr & -33
	hy = T + ek
	if uint32(hy) < uint32(hu) {
		el = hy
		em = T
		T = el
		hv = em
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(D+32))) = T
	goto cu
cv:
	eq = 0
	goto cw
X:
	cf = a4 + 72
	hN = base.B2i32(cf != 360)
	if cf != 360 {
		a4 = cf
		hf = hN
		hg = cc
		hh = cd
		ed = ce
		goto L
	}
	er = cf
	es = hN
	goto Y
Z:
	nz = *(*int32)(unsafe.Add(a, _consts[46]))
	ci = nz
	goto aa
ab:
	if ci != 0 {
		eB = ci
		g = ae
		goto ah
	}
	cj = c + 16
	goto ac
ad:
	aJ = 0
	nC = m.G1
	if nC == 2 {
		goto cy
	}
	eu = cj
	hO = aJ
	hP = aJ
	hQ = aJ
	hR = aJ
	hS = aJ
cz:
	nN = m.G1
	if nN == 2 {
		goto cA
	}
	hT = aJ
cB:
	nU = m.G1
	if nU == 0 {
		goto cC
	}
	a8 = hO
	hW = hP
	a9 = hR
	ba = hS
cD:
	nX = m.G1
	if nX == 0 {
		goto cE
	}
	ew = a8
	ex = hW
	ey = ba
cF:
	n2 = m.G1
	if n2 == 0 {
		goto cG
	}
	ez = ex
	eA = hQ
cH:
	n5 = m.G1
	h2 = 0
	if base.B2i32(n5 == h2)|base.B2i32(hT == h2) != 0 {
		goto cI
	}
cJ:
	n8 = m.G1
	if n8 == 0 {
		goto cK
	}
v:
	oc = m.G1
	if oc == 0 {
		goto cL
	}
c:
	od = m.G1
	if od == 0 {
		goto cM
	}
w:
	h5 = 1
	oo = m.G1
	if oo == h5 {
		h = e
		i = aj
		j = cj
		k = cg
		l = c
		n = a7
		o = ch
		p = aH
		q = aI
		r = ao
		s = C
		t = z
		u = ae
		v = A
		x = S
		y = I
		w = h5
		goto a
	}
	goto ae
cy:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 24
	nG = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(aK)))
	nI = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	nL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	nM = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	eu = nH
	hO = nI
	hP = nJ
	hQ = nM
	hR = nK
	hS = nL
	goto cz
cN:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = 0
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = eu
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = ey
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = eA
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 24
	goto w
cA:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	hT = nT
	goto cB
cC:
	hU = *(*int32)(unsafe.Add(a, _consts[2]))
	hV = hU + 32
	nV = *(*int32)(unsafe.Add(a, uint32(hV)))
	nW = *(*int32)(unsafe.Add(a, _consts[46]))
	a8 = nW
	hW = hV
	a9 = hU
	ba = nV
	goto cD
cE:
	if a8 == 0 {
		goto cO
	}
	if a8 != ba {
		ev = a8
		goto m
	}
	goto c
m:
	hZ = a9 + 45
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ))))
	ew = ev
	ex = base.B2i32(n1 != 1)
	ey = hZ
	goto cF
cP:
	hY = hX + 12
	nZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if ba == nZ {
		goto c
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(hY)))
	ev = n0
	goto m
cO:
	nY = *(*int32)(unsafe.Add(a, _consts[0]))
	hX = *(*int32)(unsafe.Add(a, uint32(nY+28)))
	if hX != 0 {
		goto cP
	}
	if ba != 0 {
		ev = 0
		goto m
	}
	goto c
cG:
	if ex != 0 {
		goto v
	}
	n3 = *(*int32)(unsafe.Add(a, _consts[0]))
	h0 = n3 + 28
	n4 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(n4+24)))
	*(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[47]))) = 0
	ez = h1 + 88
	eA = h0
	goto cH
cI:
	m.StepsLeft = b - 1
	n6 = Fn5860(m, ez)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		goto cN
	}
	goto cJ
cK:
	n9 = *(*int32)(unsafe.Add(a, uint32(eA)))
	oa = *(*int32)(unsafe.Add(a, uint32(n9+24)))
	m.StepsLeft = b - 1
	Fn4418(m, oa+80)
	a = m.M
	b = m.StepsLeft
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if ob != 0 {
		goto cQ
	}
	goto v
cL:
	*(*int32)(unsafe.Add(a, uint32(a9+32))) = ew
	goto c
cM:
	h3 = a9 + 36
	oe = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = oe + 1
	*(*int32)(unsafe.Add(a, uint32(h3))) = h4
	*(*int32)(unsafe.Add(a, uint32(eu))) = h4
	goto w
af:
	oq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h6 = oq
	goto ag
ai:
	os = *(*int32)(unsafe.Add(a, _consts[46]))
	if os != 0 {
	}
	ck = e + 12
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if eC&32 != 0 {
		gv = e
		gw = aj
		gx = eB
		gy = eC
		gz = c
		gA = a7
		gB = ck
		gC = aH
		gD = f
		gE = aI
		gF = ao
		gG = C
		gH = z
		gI = g
		gJ = A
		gW = S
		g0 = I
		goto cg
	}
	h7 = eC | 32
	*(*uint16)(unsafe.Add(a, uint32(ck))) = uint16(h7)
	ot = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	cl = base.B2i32(ot&2 == 0)
	bb = h7
	cm = int32(uint32(aj) >> 16)
	eD = ck
	goto aj
ak:
	if cl != 0 {
		cq = cl
		ap = bb
		cr = eD
		cs = aH
		bc = ao
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	ov = base.B2i32(aN == 0)
	if aN == 0 {
		cq = aN
		ap = bb
		cr = aM
		cs = ov
		bc = ao
		goto i
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	cn = *(*int32)(unsafe.Add(a, uint32(ow+12)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(cn+15))))
	ox = base.B2i32(h8&2 == 0)
	if h8&2 == 0 {
		cq = aN
		ap = bb
		cr = aM
		cs = ox
		bc = cn
		goto i
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	l2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	co = c + 16
	eE = h9
	eF = aM
	cp = cn + 8
	eG = cn
	goto al
am:
	m.StepsLeft = b - 1
	Fn5351(m, co, cp, 0)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		h = e
		i = aj
		j = co
		k = eE
		l = c
		n = cm
		o = eF
		p = cp
		q = aI
		r = eG
		s = C
		t = z
		u = g
		v = A
		x = S
		y = I
		w = 2
		goto a
	}
	goto an
ao:
	ia = e + 12
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(ia))))
	ib = ia
	ic = oB
	goto ap
aq:
	id = cm & 1
	if ap&256 != 0 {
		goto cR
	}
	cu = ap
	ij = id
cS:
	ik = e + 608
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	if il != 0 {
		goto cT
	}
	im = ij
cU:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if oD != 0 {
		goto cV
	}
	bd = 0
cW:
	in = cu&-2321 | bd<<11
	cv = aj | il
	io = cu & -2049
	if cv&255 != 0 {
		goto cX
	}
	ip = cv | 8
cY:
	if bd != 0 {
		goto cZ
	}
	be = cv
c0:
	if be&32768 != 0 {
		goto c1
	}
	iq = in
c2:
	if cu&272 != 0 {
		goto c3
	}
	cw = iq
c4:
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(cw)
	if bd == 0 {
		goto x
	}
	oE = *(*int32)(unsafe.Add(a, _consts[49]))
	if oE == 0 {
		goto x
	}
	eH = cw | 64
c5:
	ir = eH | int32(uint32(eH)>>2)&4
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(ir)
	is = e + 536
	oF = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(is))) = oF + 1
	it = be | ir<<11&8192
	*(*int32)(unsafe.Add(a, uint32(e+476))) = it
	iu = *(*int32)(unsafe.Add(a, uint32(e+336)))
	oG = *(*int32)(unsafe.Add(a, uint32(e+264)))
	oH = *(*int32)(unsafe.Add(a, uint32(e+192)))
	oI = *(*int32)(unsafe.Add(a, uint32(e+120)))
	oJ = *(*int32)(unsafe.Add(a, uint32(e+48)))
	*(*int32)(unsafe.Add(a, uint32(e+528))) = iu + (oG + (oH + (oI + oJ)))
	iv = *(*int32)(unsafe.Add(a, uint32(e+432)))
	if iv != 0 {
		goto c6
	}
	iw = 0
c7:
	*(*int64)(unsafe.Add(a, uint32(e+592))) = 0
	ix = e + 532
	*(*int32)(unsafe.Add(a, uint32(ix))) = iw
	oL = *(*int32)(unsafe.Add(a, uint32(e+472)))
	cx = base.B2i32(oL == 0)
	eI = ix
	bf = it
	eJ = be
	R = bd
	eK = iu
	eL = in
	goto ar
cR:
	ct = 1
	ie = *(*int32)(unsafe.Add(a, uint32(e+600)))
	ig = (0 - ie&ct) & (ie >> (uint(ct) % 32))
	if ig&ct != 0 {
		goto c8
	}
	ih = ct
c9:
	if ig&2 != 0 {
		goto da
	}
	ii = 4
db:
	cu = ap&-5 | ii
	ij = ih
	goto cS
c8:
	ih = id
	goto c9
da:
	ii = 0
	goto db
cT:
	im = 1
	goto cU
cV:
	bd = im
	goto cW
cX:
	ip = cv
	goto cY
cZ:
	be = ip
	goto c0
c1:
	iq = io
	goto c2
c3:
	cw = io
	goto c4
x:
	eH = cw&-65 | int32(uint32(be)>>11)&64
	goto c5
c6:
	oK = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = oK
	goto c7
as:
	if cx != 0 {
		d = e
		i0 = cx
		i1 = eI
		i2 = bf
		bk = eJ
		bl = eK
		bm = eL
		bn = bc
		aB = S
		goto aJ
	}
	iy = e + 488
	eM = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = eM + 1
	*(*int32)(unsafe.Add(a, uint32(iy))) = iz
	eN = e + 480
	iA = *(*int32)(unsafe.Add(a, uint32(eN)))
	if iA != 0 {
		goto dc
	}
	iB = 100
	*(*int32)(unsafe.Add(a, uint32(e+492))) = iB
	m.StepsLeft = b - 1
	iC = Fn6052(m, 4000)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eN))) = iC
	iD = iC
	eO = iB
dd:
	cy = iD
	eP = iz
	cz = eO
	aq = base.B2i32(uint32(eM) < uint32(eO))
	aO = eN
	aP = eM
	goto at
dc:
	oN = *(*int32)(unsafe.Add(a, uint32(e+492)))
	iD = iA
	eO = oN
	goto dd
au:
	if aq != 0 {
		e0 = e
		bj = cy
		e1 = eP
		e2 = bf
		e3 = cz
		gK = S
		goto aD
	}
	eQ = cz + 1000
	*(*int32)(unsafe.Add(a, uint32(e+492))) = eQ
	l3 = base.I64_extend_i32_u(eQ) * 40
	aQ = base.B2i32(int64(uint64(l3)>>32) == 0)
	ar = eQ
	aA = l3
	goto av
aw:
	if aQ != 0 {
		aS = e
		eZ = cy
		cK = bf
		goto aB
	}
	iE = *(*int32)(unsafe.Add(a, _consts[35]))
	cA = *(*int32)(unsafe.Add(a, _consts[2]))
	iF = 0
	iG = base.B2i32(cA == iF)
	if iG == iF {
		goto de
	}
	iH = iG
df:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(c))) = 40
	eS = iH
	cB = iE
	eT = cA
	goto ax
de:
	oQ = *(*int32)(unsafe.Add(a, uint32(cA+552)))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(oQ+12))))
	eR = oR & 32
	if eR != 0 {
		dR = eR
		dS = iE
		dT = aQ
		dU = cA
		dV = c
		dW = ar
		dX = R
		dY = aq
		dZ = f
		d0 = aO
		d1 = aP
		d2 = C
		d3 = z
		d4 = g
		d5 = A
		ea = aA
		ec = I
		goto s
	}
	iH = eR
	goto df
ay:
	iI = 0
	oT = m.G1
	if oT == 2 {
		goto dg
	}
	eU = cB
	cD = 16781206
	bg = c
	iJ = iI
dh:
	o2 = m.G1
	if o2 == 2 {
		goto di
	}
	bh = iI
dj:
	o9 = m.G1
	if o9 == 0 {
		goto dk
	}
	cE = eU
	bi = iJ
dl:
	pc = m.G1
	if pc == 0 {
		goto dm
	}
	eW = cE
	aR = bg
dn:
	pe = m.G1
	iK = 0
	if base.B2i32(pe == iK)|base.B2i32(bh == iK) != 0 {
		goto do
	}
	iM = eW
dp:
	ph = m.G1
	if ph == 0 {
		goto dq
	}
	cF = iM
dr:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(bh == 1) != 0 {
		goto ds
	}
dt:
	pm = m.G1
	if pm == 0 {
		goto du
	}
	eX = cF
	eY = aR
dv:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(bh == 2) != 0 {
		goto dw
	}
dx:
	pq = m.G1
	if pq == 0 {
		goto dy
	}
	iO = eX
	iP = eY
dz:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(bh == 3) != 0 {
		goto dA
	}
dB:
	pu = m.G1
	if pu == 0 {
		goto dC
	}
dD:
	pE = m.G1
	if pE == 1 {
		h = eS
		i = cB
		j = aQ
		k = eT
		l = c
		n = ar
		o = R
		p = aq
		q = aO
		r = aP
		s = C
		t = z
		u = g
		v = A
		x = aA
		y = I
		w = 3
		goto a
	}
	goto az
dg:
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW - 16
	oX = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(oX)))
	oY = *(*int32)(unsafe.Add(a, uint32(cC)))
	oZ = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	o0 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	o1 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	eU = oY
	cD = o1
	bg = oZ
	iJ = o0
	goto dh
d:
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = cI
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 4
	pA = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cG
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = bi
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD + 16
	goto dD
di:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 4
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	bh = o8
	goto dj
dk:
	pa = m.G0
	as = pa - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(as))) = eU
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = as + 12
	m.StepsLeft = b - 1
	pb = Fn4426(m)
	a = m.M
	b = m.StepsLeft
	cE = pb
	bi = as
	goto dl
dm:
	if cE != 0 {
		eX = cE
		eY = bg
		goto dv
	}
	m.StepsLeft = b - 1
	eV = Fn4532(m)
	a = m.M
	b = m.StepsLeft
	if eV != 0 {
		iO = eV
		iP = bg
		goto dz
	}
	pd = *(*int32)(unsafe.Add(a, _consts[50]))
	eW = eV
	aR = pd
	goto dn
do:
	iL = 1
	m.StepsLeft = b - 1
	pf = Fn6017(m, 16915769, 8, iL, aR)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == iL {
		cG = eW
		cH = aR
		cI = 0
		goto d
	}
	iM = pf
	goto dp
dq:
	pi = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	cF = pi
	goto dr
ds:
	m.StepsLeft = b - 1
	pk = Fn5876(m, aR, cD, cF)
	a = m.M
	b = m.StepsLeft
	iN = 1
	pl = m.G1
	if pl == iN {
		cG = cF
		cH = aR
		cI = iN
		goto d
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	m.StepsLeft = b - 1
	po = Fn1585(m, bi)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		cG = eX
		cH = eY
		cI = 2
		goto d
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	m.StepsLeft = b - 1
	ps = Fn4425(m, 931, bi)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		cG = iO
		cH = iP
		cI = 3
		goto d
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	cL = Fn6055(m, eZ, base.I32_wrap_i64(aA))
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		dR = aS
		dS = cL
		dT = aQ
		dU = cK
		dV = c
		dW = ar
		dX = R
		dY = aq
		dZ = f
		d0 = aO
		d1 = aP
		d2 = C
		d3 = z
		d4 = g
		d5 = A
		ea = aA
		ec = I
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aS+480))) = cL
	pH = *(*int32)(unsafe.Add(a, uint32(aS+488)))
	cM = aS
	e4 = cL
	e5 = pH
	e6 = cK
	iS = ar
	iT = aq
	l4 = aA
	goto aG
aE:
	iQ = base.B2i32(bj == 0)
	if bj == 0 {
		lL = e0
		lM = bj
		lN = e1
		lO = e2
		lP = c
		lQ = e3
		lR = R
		lS = iQ
		lT = f
		lU = aO
		lV = aP
		lW = C
		lX = z
		lY = g
		lZ = A
		mr = gK
		mA = I
		goto cn
	}
	iR = iQ
	goto aF
aH:
	iU = cM + 484
	iV = 40
	ak = e5*iV + e4 - iV
	*(*int32)(unsafe.Add(a, uint32(iU))) = ak
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = b0
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = b0
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(ak))) = b0
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(cM+12))))
	iW = e6 | pK<<4&4096
	*(*int32)(unsafe.Add(a, uint32(ak))) = iW
	iX = ak
	iY = iW
	iZ = iU
	goto aI
aK:
	i3 = d + 4
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(i5) < uint32(i4) {
		goto dE
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[51]))
	mt = base.F64_mul(base.F64_convert_i32_u(i5), float64(0.98))
	cO = base.I32_trunc_sat_f64_u(mt)
	pN = base.B2i32(uint32(cO) < uint32(e8))
	if uint32(cO) < uint32(e8) {
		goto dF
	}
	i7 = cO
dG:
	i8 = pN
	i9 = cO
	gX = mt
	ja = i7
dH:
	*(*int32)(unsafe.Add(a, uint32(d))) = ja
	if R == 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(d+632))) = 0
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+476))))
	if pQ&32 != 0 {
		cR = i8
		cS = i9
		cT = bk
		cU = bl
		eb = gX
		goto n
	}
	fc = d + 636
	pR = *(*int32)(unsafe.Add(a, uint32(fc)))
	vs = *(*float64)(unsafe.Add(a, _consts[52]))
	mv = base.F64_div(base.F64_convert_i32_u(pR), base.F64_add(base.F64_div(base.F64_add(vs, float64(-1)), float64(10)), float64(1)))
	fd = base.I32_trunc_sat_f64_u(mv)
	cQ = *(*int32)(unsafe.Add(a, _consts[53]))
	pS = base.B2i32(uint32(fd) < uint32(cQ))
	if uint32(fd) < uint32(cQ) {
		goto dJ
	}
	je = fd
dK:
	*(*int32)(unsafe.Add(a, uint32(fc))) = je
	cR = fc
	cS = cQ
	cT = bk
	cU = pS
	eb = mv
n:
	pT = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	cV = base.B2i32(pT&64 == 0)
	fe = cR
	ff = cS
	cW = cT
	aT = cU
	a2 = eb
	goto aL
dE:
	vq = *(*float64)(unsafe.Add(a, _consts[55]))
	ms = base.F64_mul(vq, base.F64_convert_i32_u(i4))
	e7 = base.I32_trunc_sat_f64_u(ms)
	cN = *(*int32)(unsafe.Add(a, _consts[56]))
	pM = base.B2i32(uint32(cN) < uint32(e7))
	if uint32(cN) < uint32(e7) {
		goto dL
	}
	i6 = e7
dM:
	i8 = pM
	i9 = cN
	gX = ms
	ja = i6
	goto dH
dL:
	i6 = cN
	goto dM
dF:
	i7 = e8
	goto dG
dI:
	jb = d + 636
	cP = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(d+632)))
	pO = base.B2i32(uint32(jc) <= uint32(cP))
	if uint32(jc) <= uint32(cP) {
		cR = pO
		cS = cP
		cT = bk
		cU = bl
		eb = gX
		goto n
	}
	jd = d + 608
	pP = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = pP | 32
	vr = *(*float64)(unsafe.Add(a, _consts[52]))
	mu = base.F64_mul(vr, base.F64_convert_i32_u(cP))
	e9 = base.I32_trunc_sat_f64_u(mu)
	fa = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(fa) < uint32(e9) {
		goto dN
	}
	fb = e9
dO:
	*(*int32)(unsafe.Add(a, uint32(jb))) = fb
	cR = fb
	cS = e9
	cT = fa
	cU = bl
	eb = mu
	goto n
dN:
	fb = fa
	goto dO
dJ:
	je = cQ
	goto dK
aM:
	if cV != 0 {
		c0 = cV
		bp = fe
		bq = ff
		au = cW
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	pV = base.B2i32(at == 0)
	if at == 0 {
		c0 = bo
		bp = pV
		bq = at
		au = cW
		goto j
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	cX = *(*int32)(unsafe.Add(a, uint32(pW+12)))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(cX+14))))
	pX = base.B2i32(jf&64 == 0)
	if jf&64 == 0 {
		c0 = bo
		bp = pX
		bq = at
		au = cX
		goto j
	}
	pY = *(*int32)(unsafe.Add(a, uint32(at+12)))
	l5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = pY
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4194304
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	cY = c + 16
	cZ = cX + 8
	fg = at
	fh = cX
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5351(m, cY, cZ, 0)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		h = d
		i = cY
		j = cZ
		k = fg
		l = c
		n = fh
		o = R
		p = aT
		q = bm
		r = bn
		s = C
		t = z
		u = g
		v = A
		x = aB
		y = a2
		w = 4
		goto a
	}
	goto aP
aQ:
	p2 = *(*int32)(unsafe.Add(a, uint32(d+472)))
	c1 = base.B2i32(p2 == 0)
	goto aR
aS:
	if c1 != 0 {
		fi = c1
		fj = bp
		b1 = aB
		F = a2
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+484)))
	p4 = base.B2i32(br == 0)
	if br == 0 {
		fi = br
		fj = p4
		b1 = aB
		F = a2
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(br+8))) = 0
	c2 = br
	c3 = c + 16
	goto aT
aU:
	p6 = m.G1
	if p6 == 2 {
		goto dP
	}
	U = c3
	gL = 0
dQ:
	qc = m.G1
	if qc == 2 {
		goto dR
	}
	jh = 0
dS:
	qj = m.G1
	if qj != 0 {
		goto dT
	}
	ji = 0
dU:
	qk = m.G1
	if qk == 0 {
		goto dV
	}
dW:
	ql = m.G1
	jj = 0
	if base.B2i32(ql == jj)|base.B2i32(jh == jj) != 0 {
		goto dX
	}
	gM = gL
dY:
	qn = m.G1
	if qn == 0 {
		goto dZ
	}
d0:
	qp = m.G1
	if qp == 0 {
		goto d1
	}
d2:
	qq = m.G1
	if qq == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	qA = m.G1
	if qA == 1 {
		h = d
		i = c2
		j = c3
		k = bq
		l = c
		n = au
		o = R
		p = aT
		q = bm
		r = bn
		s = C
		t = z
		u = g
		v = A
		x = aB
		y = a2
		w = 5
		goto a
	}
	c5 = c4
	goto aV
dP:
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 - 12
	qa = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(qa)))
	qb = *(*int32)(unsafe.Add(a, uint32(jg)))
	vc = *(*int64)(unsafe.Add(a, uint32(jg)+4))
	U = qb
	gL = vc
	goto dQ
d4:
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = 0
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + 4
	qw = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = U
	*(*int64)(unsafe.Add(a, uint32(jk)+4)) = gL
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz + 12
	c4 = 0
	goto e
dR:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 4
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	jh = qi
	goto dS
dT:
	ji = 1
	goto dU
dV:
	switch ji {
	case 0:
	case 1:
		goto d0
	default:
		goto d2
	}
	goto dW
dX:
	m.StepsLeft = b - 1
	vd = Fn5873(m)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		goto d4
	}
	gM = vd
	goto dY
dZ:
	l6 = 0
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = l6
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = l6
	l7 = 1000000000
	l8 = base.I64_div_u_s(gM, l7)
	*(*int64)(unsafe.Add(a, uint32(U))) = l8
	qo = base.I32_div_u_s(base.I32_wrap_i64(gM-l8*l7), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = base.I64_extend_i32_u(qo)
	c4 = 0
	goto e
d1:
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = d6
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = d6
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(U))) = d6
	c4 = 0
	goto e
d3:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	c4 = -1
	goto e
aW:
	jl = c2 + 16
	qC = base.B2i32(c5 == 0)
	if c5 == 0 {
		goto d5
	}
	jn = qC
	ma = aB
	gY = float64(0)
d6:
	*(*float64)(unsafe.Add(a, uint32(jl))) = gY
	jo = jl
	jp = jn
	mb = ma
	mw = gY
	goto aX
d5:
	qD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jm = qD * 1000
	l9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	jn = jm
	ma = l9
	gY = base.F64_add(base.F64_mul(base.F64_convert_i32_s(jm), float64(1e-09)), base.F64_convert_i64_s(l9))
	goto d6
aY:
	jq = d + 12
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(jq))))
	fk = jr
	bs = base.B2i32(jr&4096 == 0)
	c6 = jq
	goto aZ
a0:
	if bs != 0 {
		da = fk
		jF = bs
		jG = au
		jH = aT
		ac = b1
		goto a6
	}
	c7 = c + 16
	goto a1
a2:
	qH = m.G1
	if qH == 2 {
		goto d7
	}
	V = c7
	gN = 0
d8:
	qN = m.G1
	if qN == 2 {
		goto d9
	}
	jt = 0
ea:
	qU = m.G1
	if qU != 0 {
		goto eb
	}
	ju = 0
ec:
	qV = m.G1
	if qV == 0 {
		goto ed
	}
ee:
	qW = m.G1
	jv = 0
	if base.B2i32(qW == jv)|base.B2i32(jt == jv) != 0 {
		goto ef
	}
	gO = gN
eg:
	qY = m.G1
	if qY == 0 {
		goto eh
	}
ei:
	q0 = m.G1
	if q0 == 0 {
		goto ej
	}
ek:
	q1 = m.G1
	if q1 == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	rb = m.G1
	if rb == 1 {
		h = d
		i = c7
		j = bs
		k = c6
		l = c
		n = au
		o = R
		p = aT
		q = bm
		r = bn
		s = C
		t = z
		u = g
		v = A
		x = b1
		y = F
		w = 6
		goto a
	}
	c9 = c8
	goto a3
d7:
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK - 12
	qL = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(qL)))
	qM = *(*int32)(unsafe.Add(a, uint32(js)))
	ve = *(*int64)(unsafe.Add(a, uint32(js)+4))
	V = qM
	gN = ve
	goto d8
em:
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = 0
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 + 4
	q7 = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = V
	*(*int64)(unsafe.Add(a, uint32(jw)+4)) = gN
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + 12
	c8 = 0
	goto f
d9:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 4
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	jt = qT
	goto ea
eb:
	ju = 1
	goto ec
ed:
	switch ju {
	case 0:
	case 1:
		goto ei
	default:
		goto ek
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	vf = Fn5873(m)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		goto em
	}
	gO = vf
	goto eg
eh:
	mc = 0
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = mc
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = mc
	md = 1000000000
	me = base.I64_div_u_s(gO, md)
	*(*int64)(unsafe.Add(a, uint32(V))) = me
	qZ = base.I32_div_u_s(base.I32_wrap_i64(gO-me*md), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(qZ)
	c8 = 0
	goto f
ej:
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = d7
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = d7
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = d7
	*(*int64)(unsafe.Add(a, uint32(V))) = d7
	c8 = 0
	goto f
el:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	c8 = -1
	goto f
a4:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	vg = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if c9 != 0 {
		goto en
	}
	gP = vg
eo:
	*(*int64)(unsafe.Add(a, uint32(d+552))) = gP
	jy = d + 560
	jz = jx * 1000
	if c9 != 0 {
		goto ep
	}
	jA = jz
eq:
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA
	rd = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	jB = rd
	jC = jy
	jD = jx
	jE = jz
	mf = gP
	goto a5
en:
	gP = 0
	goto eo
ep:
	jA = 0
	goto eq
a7:
	fl = jF
	goto a8
a9:
	if fl != 0 {
		rx = da&65532 | 1025
		*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(rx)
		jY = *(*int32)(unsafe.Add(a, uint32(d+624)))
		ry = *(*int32)(unsafe.Add(a, uint32(d+616)))
		*(*int32)(unsafe.Add(a, uint32(d+428))) = jY + ry
		fw = d + 504
		rz = *(*int32)(unsafe.Add(a, uint32(fw)))
		jZ = rz + 1
		*(*int32)(unsafe.Add(a, uint32(fw))) = jZ
		j0 = fw
		j1 = jZ
		aU = d + 604
		j2 = jY
		j3 = 0
		goto ba
	}
	db = d + 12
	fm = 1
	jI = da&-4 | fm
	rg = jI & 64509
	*(*uint16)(unsafe.Add(a, uint32(db))) = uint16(rg)
	jJ = d + 428
	rh = *(*int32)(unsafe.Add(a, uint32(jJ)))
	ri = *(*int32)(unsafe.Add(a, uint32(d+1144)))
	rj = base.I32_div_u_s(ri, int32(500))
	rk = base.I32_div_u_s(rh<<(uint(fm)%32), rj+fm)
	*(*int32)(unsafe.Add(a, uint32(d+1148))) = rk
	rl = *(*int32)(unsafe.Add(a, _consts[49]))
	if rl != 0 {
		goto er
	}
es:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(d+624))) = dc
	*(*int32)(unsafe.Add(a, uint32(d+616))) = dc
	*(*int32)(unsafe.Add(a, uint32(jJ))) = dc
	rn = *(*int32)(unsafe.Add(a, uint32(d+536)))
	*(*int32)(unsafe.Add(a, uint32(d+612))) = rn
	jK = d + 508
	ro = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = ro + 1
	jL = d + 32
	fn = dc
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = jL + fn*72
	W = dd + 40
	jM = *(*int32)(unsafe.Add(a, uint32(W)))
	jN = base.B2i32(jM == W)
	if jN == 0 {
		goto eu
	}
	jP = jN
ev:
	fp = dd + 60
	df = *(*int32)(unsafe.Add(a, uint32(fp)))
	if df != 0 {
		goto ew
	}
	jW = dd
	jX = jP
ex:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if rs&64 == 0 {
		fv = jW
		goto y
	}
	fs = *(*int32)(unsafe.Add(a, uint32(W)))
	rt = base.B2i32(W == fs)
	if W == fs {
		fv = rt
		goto y
	}
	ft = fs
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ru = 0
	*(*uint16)(unsafe.Add(a, uint32(ft-28))) = uint16(ru)
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	rv = base.B2i32(W != fu)
	if W != fu {
		ft = fu
		goto ey
	}
	fv = rv
y:
	dg = fn + 1
	rw = base.B2i32(dg != 5)
	if dg != 5 {
		fn = dg
		goto et
	}
	kY = rw
	kZ = fv
	bz = jX
	H = dg
	bA = W
	J = db
	K = df
	L = fp
	N = jL
	O = z
	P = A
	goto bk
er:
	rm = jI&64445 | 64
	*(*uint16)(unsafe.Add(a, uint32(db))) = uint16(rm)
	goto es
eu:
	de = jM
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryFill(m, de+420, int32(0), int32(2060))
	jO = de - 24
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(jO))))
	rq = rp & 249
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(rq)
	fo = *(*int32)(unsafe.Add(a, uint32(de)))
	rr = base.B2i32(W != fo)
	if W != fo {
		de = fo
		goto ez
	}
	jP = rr
	goto ev
ew:
	fq = dd + 36
	jQ = *(*int32)(unsafe.Add(a, uint32(fq)))
	jR = 0
	jS = base.B2i32(jQ == jR)
	if jS == jR {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = df
	jV = fq
eB:
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	jW = jS
	jX = jV
	goto ex
eA:
	jT = jQ
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = jT + 20
	jU = *(*int32)(unsafe.Add(a, uint32(fr)))
	if jU != 0 {
		jT = jU
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = df
	jV = fr
	goto eB
bc:
	j7 = 72
	fD = aV*j7 + d + j7
	j8 = *(*int32)(unsafe.Add(a, uint32(fD)))
	dh = base.B2i32(j8 == fD)
	fE = j8
	av = fD
	goto bd
be:
	j9 = rB
	goto bf
bg:
	ka = dh
	fF = fx
	fG = fy
	fH = fz
	fI = fA
	al = fE
	di = fB
	kb = fC
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rC = m.G1
	if rC == 0 {
		goto eE
	}
	dj = ka
	aw = kb
eF:
	rE = m.G1
	if rE == 0 {
		goto eG
	}
	dk = dj
	fJ = fF
	fK = fG
	dl = fH
	bu = fI
	dm = di
eH:
	rN = m.G1
	if rN == 0 {
		goto eI
	}
	km = dk
eJ:
	ax = km
	kn = fJ
	bv = fK
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = m.G1
	if rO != 0 {
		goto eL
	}
	dn = base.B2i32(bv&1 == 0)
eM:
	rP = m.G1
	if rP == 0 {
		goto eN
	}
	fL = dn
eO:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(f == 7) != 0 {
		goto eP
	}
eQ:
	fM = fL
eR:
	rT = m.G1
	if rT == 0 {
		goto eS
	}
	kq = ax
	kr = bv
eT:
	ks = kq
	kt = fM
	ku = kr
eU:
	rU = m.G1
	if rU == 0 {
		goto eV
	}
	kw = ks
	kx = kt
	ky = dl
eW:
	kz = kw
	bw = kx
	kA = ku
	bx = ky
	kB = bu
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rV = m.G1
	if rV == 0 {
		goto eY
	}
	do = kz
	fO = kA
	fP = kB
eZ:
	rW = m.G1
	if rW == 0 {
		goto e0
	}
	kE = do
e1:
	ay = kE
	by = fO
	kF = fP
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rX = m.G1
	if rX != 0 {
		goto e3
	}
	dp = base.B2i32(by&1 == 0)
e4:
	rY = m.G1
	if rY == 0 {
		goto e5
	}
	fQ = dp
e6:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(f == 8) != 0 {
		goto e7
	}
e8:
	fR = fQ
e9:
	r2 = m.G1
	if r2 == 0 {
		goto fa
	}
	kI = ay
	kJ = by
fb:
	kK = kI
	fT = kJ
	fU = fR
fc:
	r3 = m.G1
	if r3 == 0 {
		goto fd
	}
	kN = kK
	kO = bw
	kP = bx
fe:
	kQ = kN
	fV = kO
	fW = fT
	fX = kP
	fY = fU
	fZ = dm
ff:
	r4 = m.G1
	if r4 == 0 {
		goto fg
	}
	kS = kQ
	kT = al
fh:
	kU = kS
	f0 = fV
	f1 = fW
	f2 = fX
	f3 = fY
	f4 = kT
	f5 = fZ
	f6 = aw
	goto bh
eE:
	kc = al - 24
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	dj = base.B2i32(rD&6 == 0)
	aw = kc
	goto eF
eG:
	if dj != 0 {
		kQ = dj
		fV = fF
		fW = fG
		fX = fH
		fY = fI
		fZ = di
		goto ff
	}
	kd = *(*int32)(unsafe.Add(a, uint32(al-8)))
	bt = 0
	ke = di
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = bt + al
	kf = aW + 1656
	rF = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	kg = c + 16 + bt
	rG = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	rH = *(*int32)(unsafe.Add(a, uint32(aW+832)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = rG&rH | rF
	if bt == 408 {
		rK = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
		rL = rK & 253
		*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(rL)
		rM = *(*int32)(unsafe.Add(a, uint32(c)+16))
		kj = kd & 65535
		kk = base.I32_div_u_s(kj, int32(20))
		kl = int32(uint32(rM) >> (uint(kk) % 32))
		dk = base.B2i32(kl == 0)
		fJ = kj
		fK = kl
		dl = kk
		bu = kd
		dm = ke
		goto eH
	}
	kh = aW + 1660
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = 0
	rI = *(*int32)(unsafe.Add(a, uint32(aW+836)))
	rJ = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	*(*int32)(unsafe.Add(a, uint32(kg+4))) = ki | rI&rJ
	bt = bt + 8
	ke = ki
	goto fi
eI:
	if dk != 0 {
		ks = dk
		kt = fJ
		ku = fK
		goto eU
	}
	km = bu
	goto eJ
eL:
	dn = kn
	goto eM
eN:
	if dn != 0 {
		fM = dn
		goto eR
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	ko = rQ << 26 >> 31 & ax
	*(*int32)(unsafe.Add(a, uint32(aU))) = ko
	fL = ko
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn1492(m, d, ax)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		h = d
		i = ax
		j = fL
		k = bv
		l = c
		n = dl
		o = aU
		p = bu
		q = al
		r = dm
		s = aw
		t = aV
		u = g
		v = av
		x = ac
		y = F
		w = 7
		goto a
	}
	goto eQ
eS:
	kp = ax + 20
	fN = int32(uint32(bv) >> 1)
	if fN != 0 {
		ax = kp
		kn = fM
		bv = fN
		goto eK
	}
	kq = kp
	kr = fN
	goto eT
eV:
	kv = (32 - dl) * 20
	kw = kv
	kx = bu + kv
	ky = 1
	goto eW
eY:
	kC = bx << 2
	kD = *(*int32)(unsafe.Add(a, uint32(kC+(c+16))))
	do = base.B2i32(kD == 0)
	fO = kD
	fP = kC
	goto eZ
e0:
	if do != 0 {
		kK = do
		fT = fO
		fU = fP
		goto fc
	}
	kE = bw
	goto e1
e3:
	dp = kF
	goto e4
e5:
	if dp != 0 {
		fR = dp
		goto e9
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	kG = rZ << 26 >> 31 & ay
	*(*int32)(unsafe.Add(a, uint32(aU))) = kG
	fQ = kG
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn1492(m, d, ay)
	a = m.M
	b = m.StepsLeft
	r1 = m.G1
	if r1 == 1 {
		h = d
		i = ay
		j = bw
		k = by
		l = c
		n = bx
		o = aU
		p = fQ
		q = al
		r = dm
		s = aw
		t = aV
		u = g
		v = av
		x = ac
		y = F
		w = 8
		goto a
	}
	goto e8
fa:
	kH = ay + 20
	fS = int32(uint32(by) >> 1)
	if fS != 0 {
		ay = kH
		by = fS
		kF = fR
		goto e2
	}
	kI = kH
	kJ = fS
	goto fb
fd:
	kL = bw + 640
	dq = bx + 1
	kM = base.B2i32(dq != 103)
	if dq != 103 {
		kz = kM
		bw = kL
		kA = fT
		bx = dq
		kB = fU
		goto eX
	}
	kN = kM
	kO = kL
	kP = dq
	goto fe
fg:
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	kR = base.B2i32(av != dr)
	if av != dr {
		ka = kR
		fF = fV
		fG = fW
		fH = fX
		fI = fY
		al = dr
		di = fZ
		kb = aw
		goto eD
	}
	kS = kR
	kT = dr
	goto fh
bi:
	ds = aV + 1
	kV = base.B2i32(ds != 5)
	if ds != 5 {
		j4 = kV
		fx = f0
		fy = f1
		fz = f2
		fA = f3
		j5 = f4
		fB = f5
		fC = f6
		aV = ds
		j6 = av
		goto bb
	}
	kW = kV
	kX = ds
	goto bj
bl:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(d+604))) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(d+464)))
	az = k1
	bB = base.B2i32(k1 == k0)
	goto bm
bn:
	k2 = r7
	goto bo
bp:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(f == 9) != 0 {
		goto fj
	}
	k9 = bB
fk:
	la = k9
	goto bq
fj:
	k3 = 0
	r9 = m.G1
	if r9 == 2 {
		goto fl
	}
	f7 = az
	f8 = 965
	du = d
	k4 = k3
fm:
	si = m.G1
	if si == 2 {
		goto fn
	}
	k5 = k3
fo:
	sp = m.G1
	if sp == 0 {
		goto fp
	}
	f9 = f8
	ga = k4
fq:
	sr = m.G1
	k6 = 0
	if base.B2i32(sr == k6)|base.B2i32(k5 == k6) != 0 {
		goto fr
	}
	k7 = du
fs:
	su = m.G1
	if su == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	sE = m.G1
	if sE == 1 {
		h = d
		i = az
		j = bB
		k = bz
		l = c
		n = H
		o = bA
		p = J
		q = K
		r = L
		s = N
		t = O
		u = g
		v = P
		x = ac
		y = F
		w = 9
		goto a
	}
	k9 = k8
	goto fk
fl:
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc - 16
	sd = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(sd)))
	se = *(*int32)(unsafe.Add(a, uint32(dt)))
	sf = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	sg = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	sh = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	f7 = se
	f8 = sf
	du = sg
	k4 = sh
	goto fm
fu:
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = gb
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 4
	sA = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = f7
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = f9
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = ga
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 16
	k8 = 0
	goto z
fn:
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 4
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	k5 = so
	goto fo
fp:
	sq = m.G0
	bC = sq - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = f8
	f9 = bC + 8
	ga = bC
	goto fq
fr:
	gb = 0
	m.StepsLeft = b - 1
	ss = Fn3958(m, f7, 2338, gb, f9, gb)
	a = m.M
	b = m.StepsLeft
	st = m.G1
	if st == 1 {
		goto fu
	}
	k7 = ss
	goto fs
ft:
	m.G0 = ga + 16
	k8 = k7
	goto z
br:
	sG = *(*int32)(unsafe.Add(a, uint32(d+1156)))
	dw = sG
	goto bs
bt:
	lb = 0
	sI = m.G1
	if sI == 2 {
		goto fv
	}
	gc = dw
	gd = 946
	dy = d
	lc = lb
fw:
	sR = m.G1
	if sR == 2 {
		goto fx
	}
	ld = lb
fy:
	sY = m.G1
	if sY == 0 {
		goto fz
	}
	ge = gd
	gf = lc
fA:
	s0 = m.G1
	le = 0
	if base.B2i32(s0 == le)|base.B2i32(ld == le) != 0 {
		goto fB
	}
	lf = dy
fC:
	s3 = m.G1
	if s3 == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	td = m.G1
	if td == 1 {
		h = d
		i = az
		j = dw
		k = bz
		l = c
		n = H
		o = bA
		p = J
		q = K
		r = L
		s = N
		t = O
		u = g
		v = P
		x = ac
		y = F
		w = 10
		goto a
	}
	X = lg
	goto bu
fv:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 16
	sM = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(sM)))
	sN = *(*int32)(unsafe.Add(a, uint32(dx)))
	sO = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	sP = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	sQ = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	gc = sN
	gd = sO
	dy = sP
	lc = sQ
	goto fw
fE:
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = gg
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 + 4
	s9 = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = gc
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = gf
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc + 16
	lg = 0
	goto A
fx:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 4
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	ld = sX
	goto fy
fz:
	sZ = m.G0
	bD = sZ - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = gd
	ge = bD + 8
	gf = bD
	goto fA
fB:
	gg = 0
	m.StepsLeft = b - 1
	s1 = Fn3958(m, gc, 2338, gg, ge, gg)
	a = m.M
	b = m.StepsLeft
	s2 = m.G1
	if s2 == 1 {
		goto fE
	}
	lf = s1
	goto fC
fD:
	m.G0 = gf + 16
	lg = lf
	goto A
bv:
	m.StepsLeft = b - 1
	Fn1490(m, az)
	a = m.M
	b = m.StepsLeft
	tf = m.G1
	if tf == 1 {
		h = d
		i = az
		j = X
		k = bz
		l = c
		n = H
		o = bA
		p = J
		q = K
		r = L
		s = N
		t = O
		u = g
		v = P
		x = ac
		y = F
		w = 11
		goto a
	}
	goto bw
bx:
	lh = d + 12
	li = int32(*(*uint16)(unsafe.Add(a, uint32(lh))))
	gh = li
	Y = li & 2048
	Z = lh
	goto by
bz:
	if Y != 0 {
		gi = gh
		goto bH
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(d+380))) = bE
	*(*int32)(unsafe.Add(a, uint32(d+308))) = bE
	*(*int32)(unsafe.Add(a, uint32(d+236))) = bE
	*(*int32)(unsafe.Add(a, uint32(d+164))) = bE
	lj = d + 92
	*(*int32)(unsafe.Add(a, uint32(lj))) = bE
	dA = lj
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn1594(m, d)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		h = d
		i = dA
		j = X
		k = Y
		l = c
		n = H
		o = Z
		p = J
		q = K
		r = L
		s = N
		t = O
		u = g
		v = P
		x = ac
		y = F
		w = 12
		goto a
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn1595(m, d)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == 1 {
		h = d
		i = dA
		j = X
		k = Y
		l = c
		n = H
		o = Z
		p = J
		q = K
		r = L
		s = N
		t = O
		u = g
		v = P
		x = ac
		y = F
		w = 13
		goto a
	}
	goto bE
bF:
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	lk = tn
	goto bG
bI:
	dB = gi
	goto bJ
bK:
	if dB != 0 {
		gl = dB
		dH = X
		a1 = ac
		goto bU
	}
	mg = 0
	vh = *(*int64)(unsafe.Add(a, uint32(d+552)))
	gj = base.B2i32(mg < vh)
	a0 = mg
	goto bL
bM:
	if gj == 0 {
		goto fF
	}
fG:
	dC = c + 16
	goto bN
fF:
	ll = *(*int32)(unsafe.Add(a, uint32(d+560)))
	tr = base.B2i32(ll <= 0)
	if ll <= 0 {
		dF = tr
		dG = X
		b2 = a0
		goto k
	}
	goto fG
bO:
	tt = m.G1
	if tt == 2 {
		goto fH
	}
	aa = dC
	gQ = 0
fI:
	tz = m.G1
	if tz == 2 {
		goto fJ
	}
	ln = 0
fK:
	tG = m.G1
	if tG != 0 {
		goto fL
	}
	lo = 0
fM:
	tH = m.G1
	if tH == 0 {
		goto fN
	}
fO:
	tI = m.G1
	lp = 0
	if base.B2i32(tI == lp)|base.B2i32(ln == lp) != 0 {
		goto fP
	}
	gR = gQ
fQ:
	tK = m.G1
	if tK == 0 {
		goto fR
	}
fS:
	tM = m.G1
	if tM == 0 {
		goto fT
	}
fU:
	tN = m.G1
	if tN == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	tX = m.G1
	if tX == 1 {
		h = d
		i = dC
		j = X
		k = Y
		l = c
		n = H
		o = Z
		p = J
		q = K
		r = L
		s = N
		t = O
		u = g
		v = P
		x = a0
		y = F
		w = 14
		goto a
	}
	dE = dD
	goto bP
fH:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 12
	tx = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(tx)))
	ty = *(*int32)(unsafe.Add(a, uint32(lm)))
	vi = *(*int64)(unsafe.Add(a, uint32(lm)+4))
	aa = ty
	gQ = vi
	goto fI
fW:
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = 0
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 4
	tT = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = aa
	*(*int64)(unsafe.Add(a, uint32(lq)+4)) = gQ
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 12
	dD = 0
	goto g
fJ:
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC - 4
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	ln = tF
	goto fK
fL:
	lo = 1
	goto fM
fN:
	switch lo {
	case 0:
	case 1:
		goto fS
	default:
		goto fU
	}
	goto fO
fP:
	m.StepsLeft = b - 1
	vj = Fn5873(m)
	a = m.M
	b = m.StepsLeft
	tJ = m.G1
	if tJ == 1 {
		goto fW
	}
	gR = vj
	goto fQ
fR:
	mh = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = mh
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = mh
	mi = 1000000000
	mj = base.I64_div_u_s(gR, mi)
	*(*int64)(unsafe.Add(a, uint32(aa))) = mj
	tL = base.I32_div_u_s(base.I32_wrap_i64(gR-mj*mi), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = base.I64_extend_i32_u(tL)
	dD = 0
	goto g
fT:
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = d8
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = d8
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = d8
	*(*int64)(unsafe.Add(a, uint32(aa))) = d8
	dD = 0
	goto g
fV:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	dD = -1
	goto g
bQ:
	if dE != 0 {
		dF = dE
		dG = X
		b2 = a0
		goto k
	}
	gS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gT = *(*int64)(unsafe.Add(a, uint32(d+552)))
	tZ = base.B2i32(gS < gT)
	if gS < gT {
		dF = tZ
		dG = X
		b2 = a0
		goto k
	}
	vk = *(*int64)(unsafe.Add(a, uint32(c)+24))
	lr = *(*int32)(unsafe.Add(a, uint32(d+560)))
	ls = base.I32_wrap_i64(vk)*1000 - lr
	lt = ls
	lu = lr
	mk = base.I64_extend_i32_s(ls) + (gS-gT)*1000000000
	goto bR
bS:
	gk = d + 544
	vl = *(*int64)(unsafe.Add(a, uint32(gk)))
	ml = vl + b2
	*(*int64)(unsafe.Add(a, uint32(gk))) = ml
	lv = gk
	mm = ml
	goto bT
bV:
	lw = t1
	goto bW
bX:
	t2 = m.G1
	if base.B2i32(t2 == 0)|base.B2i32(f == 15) != 0 {
		goto fX
	}
fY:
	goto bY
fX:
	m.StepsLeft = b - 1
	Fn1596(m, d)
	a = m.M
	b = m.StepsLeft
	t3 = m.G1
	if t3 == 1 {
		h = d
		i = gl
		j = dH
		k = Y
		l = c
		n = H
		o = Z
		p = J
		q = K
		r = L
		s = N
		t = O
		u = g
		v = P
		x = a1
		y = F
		w = 15
		goto a
	}
	goto fY
bZ:
	t5 = *(*int32)(unsafe.Add(a, uint32(d+472)))
	dI = base.B2i32(t5 == 0)
	goto b0
b1:
	if dI != 0 {
		gp = dI
		aX = dH
		b5 = F
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+484)))
	t7 = base.B2i32(bF == 0)
	if bF == 0 {
		gp = bF
		aX = t7
		b5 = F
		goto r
	}
	lx = 16
	vt = *(*float64)(unsafe.Add(a, uint32(bF+lx)))
	bG = bF
	dJ = c + lx
	b4 = vt
	goto b2
b3:
	t9 = m.G1
	if t9 == 2 {
		goto fZ
	}
	ab = dJ
	gU = 0
f0:
	uf = m.G1
	if uf == 2 {
		goto f1
	}
	lz = 0
f2:
	um = m.G1
	if um != 0 {
		goto f3
	}
	lA = 0
f4:
	un = m.G1
	if un == 0 {
		goto f5
	}
f6:
	uo = m.G1
	lB = 0
	if base.B2i32(uo == lB)|base.B2i32(lz == lB) != 0 {
		goto f7
	}
	gV = gU
f8:
	uq = m.G1
	if uq == 0 {
		goto f9
	}
ga:
	us = m.G1
	if us == 0 {
		goto gb
	}
gc:
	ut = m.G1
	if ut == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	uD = m.G1
	if uD == 1 {
		h = d
		i = bG
		j = dJ
		k = Y
		l = c
		n = H
		o = Z
		p = J
		q = K
		r = L
		s = N
		t = O
		u = g
		v = P
		x = a1
		y = b4
		w = 16
		goto a
	}
	gm = dK
	goto b4
fZ:
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc - 12
	ud = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(ud)))
	ue = *(*int32)(unsafe.Add(a, uint32(ly)))
	vm = *(*int64)(unsafe.Add(a, uint32(ly)+4))
	ab = ue
	gU = vm
	goto f0
ge:
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = 0
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy + 4
	uz = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = ab
	*(*int64)(unsafe.Add(a, uint32(lC)+4)) = gU
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC + 12
	dK = 0
	goto h
f1:
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui - 4
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	lz = ul
	goto f2
f3:
	lA = 1
	goto f4
f5:
	switch lA {
	case 0:
	case 1:
		goto ga
	default:
		goto gc
	}
	goto f6
f7:
	m.StepsLeft = b - 1
	vn = Fn5873(m)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		goto ge
	}
	gV = vn
	goto f8
f9:
	mn = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = mn
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = mn
	mo = 1000000000
	mp = base.I64_div_u_s(gV, mo)
	*(*int64)(unsafe.Add(a, uint32(ab))) = mp
	ur = base.I32_div_u_s(base.I32_wrap_i64(gV-mp*mo), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = base.I64_extend_i32_u(ur)
	dK = 0
	goto h
gb:
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = d9
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = d9
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(ab))) = d9
	dK = 0
	goto h
gd:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	dK = -1
	goto h
b5:
	if gm != 0 {
		goto gf
	}
	uF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	vo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gZ = base.F64_add(base.F64_mul(base.F64_convert_i32_s(uF*1000), float64(1e-09)), base.F64_convert_i64_s(vo))
gg:
	if base.F64_lt(b4, gZ) != 0 {
		goto gh
	}
	mx = float64(0)
gi:
	*(*float64)(unsafe.Add(a, uint32(bG+8))) = mx
	gn = bG + 16
	vu = *(*float64)(unsafe.Add(a, uint32(gn)))
	lD = d + 496
	vv = *(*float64)(unsafe.Add(a, uint32(lD)))
	my = base.F64_sub(vu, vv)
	*(*float64)(unsafe.Add(a, uint32(gn))) = my
	lE = gn
	lF = lD
	mz = my
	goto b6
gf:
	gZ = float64(0)
	goto gg
gh:
	mx = base.F64_sub(gZ, b4)
	goto gi
b7:
	uH = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	dL = base.B2i32(uH&4 == 0)
	goto b8
b9:
	if dL != 0 {
		dP = dL
		bI = aX
		bJ = Y
		bK = H
		bL = Z
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	if aY == 0 {
		dP = bH
		bI = aX
		bJ = aY
		bK = H
		bL = Z
		goto l
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	dM = *(*int32)(unsafe.Add(a, uint32(uJ+12)))
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(dM+15))))
	if uK&4 == 0 {
		dP = bH
		bI = aX
		bJ = aY
		bK = H
		bL = dM
		goto l
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	mq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mq
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = lG
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 67108864
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = mq
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	dN = c + 16
	dO = dM + 8
	gq = aY
	gr = lG
	gs = dM
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5351(m, dN, dO, 0)
	a = m.M
	b = m.StepsLeft
	uM = m.G1
	if uM == 1 {
		h = d
		i = dN
		j = dO
		k = gq
		l = c
		n = gr
		o = gs
		p = J
		q = K
		r = L
		s = N
		t = O
		u = g
		v = P
		x = a1
		y = b5
		w = 17
		goto a
	}
	goto cc
cd:
	dQ = d + 12
	uO = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	gt = uO & 65503
	*(*uint16)(unsafe.Add(a, uint32(dQ))) = uint16(gt)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	uP = *(*int32)(unsafe.Add(a, _consts[46]))
	if uP != 0 {
		bM = gt
		bN = dQ
		bO = bI
		bP = bJ
		aZ = c
		bQ = bK
		bR = bL
		bS = J
		bT = f
		bU = K
		bV = L
		bW = N
		bX = O
		bY = g
		bZ = P
		b3 = a1
		b6 = b5
		goto b
	}
	lH = *(*int32)(unsafe.Add(a, _consts[2]))
	gu = lH + 36
	uQ = *(*int32)(unsafe.Add(a, uint32(gu)))
	lI = uQ - 1
	*(*int32)(unsafe.Add(a, uint32(gu))) = lI
	*(*int32)(unsafe.Add(a, uint32(c+16))) = lI
	uR = *(*int32)(unsafe.Add(a, uint32(gu)))
	if uR == 0 {
		goto gj
	}
gk:
	lJ = gt
	lK = dQ
	goto ce
gj:
	*(*int32)(unsafe.Add(a, uint32(lH+32))) = 0
	goto gk
cf:
	m.G0 = aZ + 432
	m.StepsLeft = b
	return
ch:
	m.StepsLeft = b - 1
	Fn1035(m, 16892102, 0)
	a = m.M
	b = m.StepsLeft
	uU = m.G1
	if uU == 1 {
		h = gv
		i = gw
		j = gx
		k = gy
		l = gz
		n = gA
		o = gB
		p = gC
		q = gE
		r = gF
		s = gG
		t = gH
		u = gI
		v = gJ
		x = gW
		y = g0
		w = 18
		goto a
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	uX = m.G1
	if uX == 1 {
		h = dR
		i = dS
		j = dT
		k = dU
		l = dV
		n = dW
		o = dX
		p = dY
		q = d0
		r = d1
		s = d2
		t = d3
		u = d4
		v = d5
		x = ea
		y = ec
		w = 19
		goto a
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	m.StepsLeft = b - 1
	Fn1035(m, 16793299, 0)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		h = lL
		i = lM
		j = lN
		k = lO
		l = lP
		n = lQ
		o = lR
		p = lS
		q = lU
		r = lV
		s = lW
		t = lX
		u = lY
		v = lZ
		x = mr
		y = mA
		w = 20
		goto a
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cD, jQ, jR, jS, jT, jU, O, jV, jW, jX, jY, jZ, j0, au, K, gD int32
	var gE, P, gF, j1, j2, j3, j4, j5, j6, j7, z, j8, j9, dx, gG, L int32
	var cE, y, ka, H, kb, gH, gI, kc, dy, I, kd, ke, dz, dA, gJ, dB int32
	var dC, dD, gK, dE, dF, gL, kf, dG, gM, dH, gN, dI, gO, gP, kg, dJ int32
	var gQ, dK, kh, dL, gR, dM, gS, dN, gT, dO, gU, gV, gW, av, C, cF int32
	var cG, A, ki, gX, kj, gY, dP, kk, kl, km, kn, ko, gZ, kp, kq, g0 int32
	var g1, kr, ks, kt, ku, kv, kw, kx, g2, ky, kz, kA, cH, dQ, kB, g3 int32
	var kC, kD, dR, kE, kF, kG, kH, kI, kJ, kK, g4, kL, kM, kN, g5, kO int32
	var dS, kP, J, kQ, g6, dT, kR, dU, g7, dV, dW, kS, kT, g8, kU, g9 int32
	var dX, cI, B, kV, kW, cJ, kX, ha, dY, dZ, kY, kZ, k0, Q, k1, hb int32
	var hc, cK, d0, k2, k3, k4, aw, k5, G, k6, k7, d1, k8, k9, la, lb int32
	var lc, d2, ld, le, lf, cL, hd, he, lg, lh, li, lj, lk, ll, lm, d3 int32
	var ln, lo, lp, cM, d4, lq, hf, lr, ls, D, lt, lu, lv, hg, lw, lx int32
	var hh, ly, hi, hj, hk, lz, lA, lB, lC, lD, lE, d5, lF, lG, lH, hl int32
	var lI, hm, hn, ax, lJ, lK, lL, ho, lM, lN, cN, lO, hp, d6, d7, lP int32
	var lQ, lR, R, lS, hq, hr, cO, d8, lT, lU, lV, ay, lW, cP, lX, lY int32
	var d9, lZ, l3, l4, l5, l6, ea, l7, l8, l9, cQ, hs, ht, ma, mb, mc int32
	var md, me, mf, mg, eb, mh, mi, mj, cR, ec, mk, hu, ml, mm, E, mn int32
	var mo, mp, hv, mq, mr, hw, ms, hx, hy, hz, mt, mu, mv, mw, mx, my int32
	var ed, mz, mA, mB, hA, mC, hB, hC, cS, mD, mE, mF, hD, mG, hE, j int32
	var v, u, k, l, n, o, mH, mI, cT, mJ, hF, ee, ef, mK, mL, mM int32
	var S, mN, hG, hH, az, eg, mO, mP, mQ, eh, mR, hI, ei, mS, mT, cU int32
	var mU, hJ, ej, ek, mV, mW, mX, T, mY, hK, hL, aA, el, mZ, m0, m1 int32
	var em, m2, hM, en, m3, m4, cV, m5, hN, eo, ep, m6, m7, m8, U, m9 int32
	var hO, hP, aB, eq, na, nb, nc, er, nd, hQ, es, ne, nf, cW, ng, hR int32
	var et, eu, nh, ni, nj, V, nk, hS, hT, aC, ev, nl, nm, nn, ew, no int32
	var hU, ex, np, nq, cX, nr, hV, ey, ez, ns, nt, nu, W, nv, hW, hX int32
	var aD, eA, nw, nx, ny, eB, nz, hY, eC, nA, nB, cY, nC, hZ, eD, eE int32
	var nD, nE, nF, X, nG, h0, h1, aE, eF, nH, nI, nJ, eG, nK, h2, eH int32
	var nL, nM, cZ, nN, h3, eI, eJ, nO, nP, nQ, Y, nR, h4, h5, aF, eK int32
	var nS, nT, nU, eL, nV, aG, h6, eM, aH, aI, aJ, aK, nW, nX, c0, nY int32
	var h7, eN, eO, nZ, n0, n1, Z, n2, h8, h9, aL, eP, n3, n4, n5, eQ int32
	var n6, aM, ia, eR, aN, aO, aP, aQ, n7, n8, c1, n9, ib, eS, eT, oa int32
	var ob, oc, aa, od, ic, id, aR, eU, oe, of, og, eV, oh, aS, ie, eW int32
	var aT, aU, aV, aW, oi, oj, c2, ok, ig, eX, eY, ol, om, on, ab, oo int32
	var ih, ii, aX, eZ, op, oq, or, e0, os, aY, ij, e1, aZ, a0, a1, a2 int32
	var ot, ou, c3, ov, ik, e2, e3, ow, ox, oy, ac, oz, il, im, a3, e4 int32
	var oA, oB, oC, e5, oD, a4, in, e6, a5, a6, a7, a8, oE, oF, c4, oG int32
	var io, e7, e8, oH, oI, oJ, ad, oK, ip, iq, a9, e9, oL, oM, oN, fa int32
	var oO, ba, ir, fb, bb, bc, bd, be, oP, oQ, c5, oR, is, fc, fd, oS int32
	var oT, oU, ae, oV, it, iu, bf, fe, oW, oX, oY, ff, oZ, bg, iv, fg int32
	var bh, bi, bj, bk, o0, o1, c6, o2, iw, fh, fi, o3, o4, o5, af, o6 int32
	var ix, iy, bl, fj, o7, o8, o9, fk, pa, bm, iz, fl, bn, bo, bp, bq int32
	var pb, pc, c7, pd, iA, fm, fn, pe, pf, pg, ag, ph, iB, iC, br, fo int32
	var pi, pj, pk, fp, pl, bs, iD, fq, bt, bu, bv, bw, pm, pn, c8, po int32
	var iE, fr, fs, pp, pq, pr, ah, ps, iF, iG, bx, ft, pt, pu, pv, fu int32
	var pw, by, iH, fv, bz, bA, bB, bC, px, py, c9, pz, iI, fw, fx, pA int32
	var pB, pC, ai, pD, iJ, iK, bD, fy, pE, pF, pG, fz, pH, bE, iL, fA int32
	var bF, bG, bH, bI, pI, pJ, da, pK, iM, fB, fC, pL, pM, pN, aj, pO int32
	var iN, iO, bJ, fD, pP, pQ, pR, fE, pS, bK, iP, fF, bL, bM, bN, bO int32
	var pT, pU, db, pV, iQ, fG, fH, pW, pX, pY, ak, pZ, iR, iS, bP, fI int32
	var p0, p1, p2, fJ, p3, bQ, iT, fK, bR, bS, bT, bU, p4, p5, dc, p6 int32
	var iU, fL, fM, p7, p8, p9, al, qa, iV, iW, bV, fN, qb, qc, qd, fO int32
	var qe, bW, iX, fP, bX, bY, bZ, b0, qf, qg, dd, qh, iY, fQ, fR, qi int32
	var qj, qk, am, ql, iZ, i0, b1, fS, qm, qn, qo, fT, qp, b2, i1, fU int32
	var b3, b4, b5, b6, qq, qr, de, qs, i2, fV, fW, qt, qu, qv, an, qw int32
	var i3, i4, b7, fX, qx, qy, qz, fY, qA, b8, i5, fZ, b9, ca, cb, cc int32
	var qB, qC, df, qD, i6, f0, f1, qE, qF, qG, ao, qH, i7, i8, cd, f2 int32
	var qI, qJ, qK, f3, qL, ce, i9, f4, cf, cg, ch, ci, qM, qN, dg, qO int32
	var ja, f5, f6, qP, qQ, qR, ap, qS, jb, jc, cj, f7, qT, qU, qV, f8 int32
	var qW, ck, jd, f9, cl, cm, cn, co, qX, qY, dh, qZ, je, ga, gb, q0 int32
	var q1, q2, aq, q3, jf, jg, cp, gc, q4, q5, q6, gd, q7, cq, jh, ge int32
	var cr, cs, ct, cu, q8, q9, di, ra, ji, gf, gg, rb, rc, rd, ar, re int32
	var jj, jk, cv, gh, rf, rg, rh, gi, ri, cw, jl, gj, cx, cy, cz, cA int32
	var rj, rk, dj, rl, jm, gk, gl, rm, rn, ro, as, rp, jn, jo, cB, gm int32
	var rq, rr, rs, gn, rt, gp, jp, jq, jr, js, jt, ju, ru, jv, jw, jx int32
	var jy, r, w, s, t, p, x, q, rv, jz, N, dk, rw, cC, rx, ry int32
	var gq, rz, rA, rB, rC, rD, gr, rE, rF, rG, dl, jA, jB, rH, rI, rJ int32
	var rK, rL, rM, rN, gs, rO, rP, rQ, dm, gt, rR, jC, rS, rT, F, rU int32
	var rV, rW, jD, rX, rY, jE, rZ, jF, jG, jH, r0, r1, r2, r3, r4, r5 int32
	var gu, r6, r7, r8, jI, r9, jJ, jK, dn, sa, sb, sc, jL, gv, sd, do int32
	var jM, jN, jO, se, dp, gw, gx, gy, gz, gA, gB, sf, jP, sg, sh, dq int32
	var dr, ds, dt, du, dv, dw, si, sj, gC, sk, sl, sm, c, d, e, f int32
	var g, h, i, sn, so, sp, sq, sr, ss, at, st, su, sv int32
	_ = sb
	cD = 0
	jQ = m.G1
	if jQ == 2 {
		goto l
	}
	au = l0
	K = l1
	gD = l2
	gE = cD
	P = cD
	gF = cD
m:
	j1 = m.G1
	if j1 == 2 {
		goto n
	}
	z = cD
o:
	j8 = m.G1
	if j8 == 0 {
		goto p
	}
	L = gD
	cE = gE
	y = gF
q:
	ka = m.G1
	if ka == 0 {
		goto r
	}
	av = au
	C = K
	cF = L
	cG = cE
	A = P
s:
	ki = m.G1
	if av != 0 {
		goto t
	}
	gX = 1
u:
	if gX != 0 {
		goto v
	}
	J = cG
w:
	kQ = m.G1
	if kQ == 0 {
		goto x
	}
	dV = av
	dW = cF
y:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(z == 1) != 0 {
		goto z
	}
	g9 = dV
A:
	dX = g9
	cI = dW
	B = J
d:
	kV = m.G1
	if kV == 0 {
		goto B
	}
	cJ = dX
C:
	kX = m.G1
	if cJ != 0 {
		goto D
	}
	ha = 1
E:
	if ha != 0 {
		goto F
	}
	cK = cJ
	d0 = cI
G:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(z == 3) != 0 {
		goto H
	}
	aw = cK
I:
	k5 = m.G1
	if k5 != 0 {
		goto J
	}
	G = base.B2i32(1073741823 < uint32(C))
K:
	k6 = m.G1
	if G|k6 != 0 {
		goto L
	}
	hn = 1
	ax = C<<(uint(hn)%32) | hn
M:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(z == 5) != 0 {
		goto N
	}
	ho = aw
O:
	lM = m.G1
	if lM == 0 {
		goto P
	}
	cN = ho
Q:
	lO = m.G1
	if cN != 0 {
		goto R
	}
	hp = 1
S:
	if hp != 0 {
		goto T
	}
	cO = cN
	d8 = ax
U:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(z == 7) != 0 {
		goto V
	}
	ay = cO
W:
	lW = m.G1
	if lW != 0 {
		goto X
	}
	cP = base.B2i32(1073741823 < uint32(A))
Y:
	lX = m.G1
	if cP|lX != 0 {
		goto Z
	}
	hC = 1
	cS = A<<(uint(hC)%32) | hC
aa:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(z == 9) != 0 {
		goto ab
	}
	hD = ay
ac:
	mG = m.G1
	if mG != 0 {
		goto ad
	}
	hE = 0
ae:
	j = hE
	v = cS
	u = G
	k = z
	l = B
	n = A
	o = y
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = m.G1
	if mH == 0 {
		goto ag
	}
	cT = v
ah:
	mJ = m.G1
	if cT != 0 {
		goto ai
	}
	hF = 1
aj:
	if hF != 0 {
		goto ak
	}
	az = cT
	eg = u
al:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(k == 11) != 0 {
		goto am
	}
	eh = eg
an:
	mR = m.G1
	if mR == 0 {
		r = j
		w = az
		s = eh
		t = k
		p = l
		x = n
		q = o
		goto b
	}
	hI = az
	ei = eh
ao:
	mS = m.G1
	if mS == 0 {
		goto ap
	}
	cU = hI
aq:
	mU = m.G1
	if cU != 0 {
		goto ar
	}
	hJ = 1
as:
	if hJ != 0 {
		goto at
	}
	aA = cU
	el = ei
au:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(k == 13) != 0 {
		goto av
	}
	em = el
aw:
	m2 = m.G1
	if m2 == 0 {
		r = j
		w = aA
		s = em
		t = k
		p = l
		x = n
		q = o
		goto b
	}
	hM = aA
	en = em
ax:
	m3 = m.G1
	if m3 == 0 {
		goto ay
	}
	cV = hM
az:
	m5 = m.G1
	if cV != 0 {
		goto aA
	}
	hN = 1
aB:
	if hN != 0 {
		goto aC
	}
	aB = cV
	eq = en
aD:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(k == 15) != 0 {
		goto aE
	}
	er = eq
aF:
	nd = m.G1
	if nd == 0 {
		r = j
		w = aB
		s = er
		t = k
		p = l
		x = n
		q = o
		goto b
	}
	hQ = aB
	es = er
aG:
	ne = m.G1
	if ne == 0 {
		goto aH
	}
	cW = hQ
aI:
	ng = m.G1
	if cW != 0 {
		goto aJ
	}
	hR = 1
aK:
	if hR != 0 {
		goto aL
	}
	aC = cW
	ev = es
aM:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(k == 17) != 0 {
		goto aN
	}
	ew = ev
aO:
	no = m.G1
	if no == 0 {
		r = j
		w = aC
		s = ew
		t = k
		p = l
		x = n
		q = o
		goto b
	}
	hU = aC
	ex = ew
aP:
	np = m.G1
	if np == 0 {
		goto aQ
	}
	cX = hU
aR:
	nr = m.G1
	if cX != 0 {
		goto aS
	}
	hV = 1
aT:
	if hV != 0 {
		goto aU
	}
	aD = cX
	eA = ex
aV:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(k == 19) != 0 {
		goto aW
	}
	eB = eA
aX:
	nz = m.G1
	if nz == 0 {
		r = j
		w = aD
		s = eB
		t = k
		p = l
		x = n
		q = o
		goto b
	}
	hY = aD
	eC = eB
aY:
	nA = m.G1
	if nA == 0 {
		goto aZ
	}
	cY = hY
a0:
	nC = m.G1
	if cY != 0 {
		goto a1
	}
	hZ = 1
a2:
	if hZ != 0 {
		goto a3
	}
	aE = cY
	eF = eC
a4:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(k == 21) != 0 {
		goto a5
	}
	eG = eF
a6:
	nK = m.G1
	if nK == 0 {
		r = j
		w = aE
		s = eG
		t = k
		p = l
		x = n
		q = o
		goto b
	}
	h2 = aE
	eH = eG
a7:
	nL = m.G1
	if nL == 0 {
		goto a8
	}
	cZ = h2
a9:
	nN = m.G1
	if cZ != 0 {
		goto ba
	}
	h3 = 1
bb:
	if h3 != 0 {
		goto bc
	}
	aF = cZ
	eK = eH
bd:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(k == 23) != 0 {
		goto be
	}
	eL = eK
bf:
	nV = m.G1
	if nV == 0 {
		r = j
		w = aF
		s = eL
		t = k
		p = l
		x = n
		q = o
		goto b
	}
	aG = j
	h6 = aF
	eM = eL
	aH = k
	aI = l
	aJ = n
	aK = o
bg:
	nW = m.G1
	if nW == 0 {
		goto bh
	}
	c0 = h6
bi:
	nY = m.G1
	if c0 != 0 {
		goto bj
	}
	h7 = 1
bk:
	if h7 != 0 {
		goto bl
	}
	aL = c0
	eP = eM
bm:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(aH == 25) != 0 {
		goto bn
	}
	eQ = eP
bo:
	n6 = m.G1
	if n6 == 0 {
		r = aG
		w = aL
		s = eQ
		t = aH
		p = aI
		x = aJ
		q = aK
		goto b
	}
	aM = aG
	ia = aL
	eR = eQ
	aN = aH
	aO = aI
	aP = aJ
	aQ = aK
bp:
	n7 = m.G1
	if n7 == 0 {
		goto bq
	}
	c1 = ia
br:
	n9 = m.G1
	if c1 != 0 {
		goto bs
	}
	ib = 1
bt:
	if ib != 0 {
		goto bu
	}
	aR = c1
	eU = eR
bv:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(aN == 27) != 0 {
		goto bw
	}
	eV = eU
bx:
	oh = m.G1
	if oh == 0 {
		r = aM
		w = aR
		s = eV
		t = aN
		p = aO
		x = aP
		q = aQ
		goto b
	}
	aS = aM
	ie = aR
	eW = eV
	aT = aN
	aU = aO
	aV = aP
	aW = aQ
by:
	oi = m.G1
	if oi == 0 {
		goto bz
	}
	c2 = ie
bA:
	ok = m.G1
	if c2 != 0 {
		goto bB
	}
	ig = 1
bC:
	if ig != 0 {
		goto bD
	}
	aX = c2
	eZ = eW
bE:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(aT == 29) != 0 {
		goto bF
	}
	e0 = eZ
bG:
	os = m.G1
	if os == 0 {
		r = aS
		w = aX
		s = e0
		t = aT
		p = aU
		x = aV
		q = aW
		goto b
	}
	aY = aS
	ij = aX
	e1 = e0
	aZ = aT
	a0 = aU
	a1 = aV
	a2 = aW
bH:
	ot = m.G1
	if ot == 0 {
		goto bI
	}
	c3 = ij
bJ:
	ov = m.G1
	if c3 != 0 {
		goto bK
	}
	ik = 1
bL:
	if ik != 0 {
		goto bM
	}
	a3 = c3
	e4 = e1
bN:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(aZ == 31) != 0 {
		goto bO
	}
	e5 = e4
bP:
	oD = m.G1
	if oD == 0 {
		r = aY
		w = a3
		s = e5
		t = aZ
		p = a0
		x = a1
		q = a2
		goto b
	}
	a4 = aY
	in = a3
	e6 = e5
	a5 = aZ
	a6 = a0
	a7 = a1
	a8 = a2
bQ:
	oE = m.G1
	if oE == 0 {
		goto bR
	}
	c4 = in
bS:
	oG = m.G1
	if c4 != 0 {
		goto bT
	}
	io = 1
bU:
	if io != 0 {
		goto bV
	}
	a9 = c4
	e9 = e6
bW:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(a5 == 33) != 0 {
		goto bX
	}
	fa = e9
bY:
	oO = m.G1
	if oO == 0 {
		r = a4
		w = a9
		s = fa
		t = a5
		p = a6
		x = a7
		q = a8
		goto b
	}
	ba = a4
	ir = a9
	fb = fa
	bb = a5
	bc = a6
	bd = a7
	be = a8
bZ:
	oP = m.G1
	if oP == 0 {
		goto b0
	}
	c5 = ir
b1:
	oR = m.G1
	if c5 != 0 {
		goto b2
	}
	is = 1
b3:
	if is != 0 {
		goto b4
	}
	bf = c5
	fe = fb
b5:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(bb == 35) != 0 {
		goto b6
	}
	ff = fe
b7:
	oZ = m.G1
	if oZ == 0 {
		r = ba
		w = bf
		s = ff
		t = bb
		p = bc
		x = bd
		q = be
		goto b
	}
	bg = ba
	iv = bf
	fg = ff
	bh = bb
	bi = bc
	bj = bd
	bk = be
b8:
	o0 = m.G1
	if o0 == 0 {
		goto b9
	}
	c6 = iv
ca:
	o2 = m.G1
	if c6 != 0 {
		goto cb
	}
	iw = 1
cc:
	if iw != 0 {
		goto cd
	}
	bl = c6
	fj = fg
ce:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(bh == 37) != 0 {
		goto cf
	}
	fk = fj
cg:
	pa = m.G1
	if pa == 0 {
		r = bg
		w = bl
		s = fk
		t = bh
		p = bi
		x = bj
		q = bk
		goto b
	}
	bm = bg
	iz = bl
	fl = fk
	bn = bh
	bo = bi
	bp = bj
	bq = bk
ch:
	pb = m.G1
	if pb == 0 {
		goto ci
	}
	c7 = iz
cj:
	pd = m.G1
	if c7 != 0 {
		goto ck
	}
	iA = 1
cl:
	if iA != 0 {
		goto cm
	}
	br = c7
	fo = fl
cn:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(bn == 39) != 0 {
		goto co
	}
	fp = fo
cp:
	pl = m.G1
	if pl == 0 {
		r = bm
		w = br
		s = fp
		t = bn
		p = bo
		x = bp
		q = bq
		goto b
	}
	bs = bm
	iD = br
	fq = fp
	bt = bn
	bu = bo
	bv = bp
	bw = bq
cq:
	pm = m.G1
	if pm == 0 {
		goto cr
	}
	c8 = iD
cs:
	po = m.G1
	if c8 != 0 {
		goto ct
	}
	iE = 1
cu:
	if iE != 0 {
		goto cv
	}
	bx = c8
	ft = fq
cw:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(bt == 41) != 0 {
		goto cx
	}
	fu = ft
cy:
	pw = m.G1
	if pw == 0 {
		r = bs
		w = bx
		s = fu
		t = bt
		p = bu
		x = bv
		q = bw
		goto b
	}
	by = bs
	iH = bx
	fv = fu
	bz = bt
	bA = bu
	bB = bv
	bC = bw
cz:
	px = m.G1
	if px == 0 {
		goto cA
	}
	c9 = iH
cB:
	pz = m.G1
	if c9 != 0 {
		goto cC
	}
	iI = 1
cD:
	if iI != 0 {
		goto cE
	}
	bD = c9
	fy = fv
cF:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(bz == 43) != 0 {
		goto cG
	}
	fz = fy
cH:
	pH = m.G1
	if pH == 0 {
		r = by
		w = bD
		s = fz
		t = bz
		p = bA
		x = bB
		q = bC
		goto b
	}
	bE = by
	iL = bD
	fA = fz
	bF = bz
	bG = bA
	bH = bB
	bI = bC
cI:
	pI = m.G1
	if pI == 0 {
		goto cJ
	}
	da = iL
cK:
	pK = m.G1
	if da != 0 {
		goto cL
	}
	iM = 1
cM:
	if iM != 0 {
		goto cN
	}
	bJ = da
	fD = fA
cO:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(bF == 45) != 0 {
		goto cP
	}
	fE = fD
cQ:
	pS = m.G1
	if pS == 0 {
		r = bE
		w = bJ
		s = fE
		t = bF
		p = bG
		x = bH
		q = bI
		goto b
	}
	bK = bE
	iP = bJ
	fF = fE
	bL = bF
	bM = bG
	bN = bH
	bO = bI
cR:
	pT = m.G1
	if pT == 0 {
		goto cS
	}
	db = iP
cT:
	pV = m.G1
	if db != 0 {
		goto cU
	}
	iQ = 1
cV:
	if iQ != 0 {
		goto cW
	}
	bP = db
	fI = fF
cX:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(bL == 47) != 0 {
		goto cY
	}
	fJ = fI
cZ:
	p3 = m.G1
	if p3 == 0 {
		r = bK
		w = bP
		s = fJ
		t = bL
		p = bM
		x = bN
		q = bO
		goto b
	}
	bQ = bK
	iT = bP
	fK = fJ
	bR = bL
	bS = bM
	bT = bN
	bU = bO
c0:
	p4 = m.G1
	if p4 == 0 {
		goto c1
	}
	dc = iT
c2:
	p6 = m.G1
	if dc != 0 {
		goto c3
	}
	iU = 1
c4:
	if iU != 0 {
		goto c5
	}
	bV = dc
	fN = fK
c6:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(bR == 49) != 0 {
		goto c7
	}
	fO = fN
c8:
	qe = m.G1
	if qe == 0 {
		r = bQ
		w = bV
		s = fO
		t = bR
		p = bS
		x = bT
		q = bU
		goto b
	}
	bW = bQ
	iX = bV
	fP = fO
	bX = bR
	bY = bS
	bZ = bT
	b0 = bU
c9:
	qf = m.G1
	if qf == 0 {
		goto da
	}
	dd = iX
db:
	qh = m.G1
	if dd != 0 {
		goto dc
	}
	iY = 1
dd:
	if iY != 0 {
		goto de
	}
	b1 = dd
	fS = fP
df:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(bX == 51) != 0 {
		goto dg
	}
	fT = fS
dh:
	qp = m.G1
	if qp == 0 {
		r = bW
		w = b1
		s = fT
		t = bX
		p = bY
		x = bZ
		q = b0
		goto b
	}
	b2 = bW
	i1 = b1
	fU = fT
	b3 = bX
	b4 = bY
	b5 = bZ
	b6 = b0
di:
	qq = m.G1
	if qq == 0 {
		goto dj
	}
	de = i1
dk:
	qs = m.G1
	if de != 0 {
		goto dl
	}
	i2 = 1
dm:
	if i2 != 0 {
		goto dn
	}
	b7 = de
	fX = fU
do:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(b3 == 53) != 0 {
		goto dp
	}
	fY = fX
dq:
	qA = m.G1
	if qA == 0 {
		r = b2
		w = b7
		s = fY
		t = b3
		p = b4
		x = b5
		q = b6
		goto b
	}
	b8 = b2
	i5 = b7
	fZ = fY
	b9 = b3
	ca = b4
	cb = b5
	cc = b6
dr:
	qB = m.G1
	if qB == 0 {
		goto ds
	}
	df = i5
dt:
	qD = m.G1
	if df != 0 {
		goto du
	}
	i6 = 1
dv:
	if i6 != 0 {
		goto dw
	}
	cd = df
	f2 = fZ
dx:
	qI = m.G1
	if base.B2i32(qI == 0)|base.B2i32(b9 == 55) != 0 {
		goto dy
	}
	f3 = f2
dz:
	qL = m.G1
	if qL == 0 {
		r = b8
		w = cd
		s = f3
		t = b9
		p = ca
		x = cb
		q = cc
		goto b
	}
	ce = b8
	i9 = cd
	f4 = f3
	cf = b9
	cg = ca
	ch = cb
	ci = cc
dA:
	qM = m.G1
	if qM == 0 {
		goto dB
	}
	dg = i9
dC:
	qO = m.G1
	if dg != 0 {
		goto dD
	}
	ja = 1
dE:
	if ja != 0 {
		goto dF
	}
	cj = dg
	f7 = f4
dG:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(cf == 57) != 0 {
		goto dH
	}
	f8 = f7
dI:
	qW = m.G1
	if qW == 0 {
		r = ce
		w = cj
		s = f8
		t = cf
		p = cg
		x = ch
		q = ci
		goto b
	}
	ck = ce
	jd = cj
	f9 = f8
	cl = cf
	cm = cg
	cn = ch
	co = ci
dJ:
	qX = m.G1
	if qX == 0 {
		goto dK
	}
	dh = jd
dL:
	qZ = m.G1
	if dh != 0 {
		goto dM
	}
	je = 1
dN:
	if je != 0 {
		goto dO
	}
	cp = dh
	gc = f9
dP:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(cl == 59) != 0 {
		goto dQ
	}
	gd = gc
dR:
	q7 = m.G1
	if q7 == 0 {
		r = ck
		w = cp
		s = gd
		t = cl
		p = cm
		x = cn
		q = co
		goto b
	}
	cq = ck
	jh = cp
	ge = gd
	cr = cl
	cs = cm
	ct = cn
	cu = co
dS:
	q8 = m.G1
	if q8 == 0 {
		goto dT
	}
	di = jh
dU:
	ra = m.G1
	if di != 0 {
		goto dV
	}
	ji = 1
dW:
	if ji != 0 {
		goto dX
	}
	cv = di
	gh = ge
dY:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(cr == 61) != 0 {
		goto dZ
	}
	gi = gh
d0:
	ri = m.G1
	if ri == 0 {
		r = cq
		w = cv
		s = gi
		t = cr
		p = cs
		x = ct
		q = cu
		goto b
	}
	cw = cq
	jl = cv
	gj = gi
	cx = cr
	cy = cs
	cz = ct
	cA = cu
d1:
	rj = m.G1
	if rj == 0 {
		goto d2
	}
	dj = jl
d3:
	rl = m.G1
	if dj != 0 {
		goto d4
	}
	jm = 1
d5:
	if jm != 0 {
		goto d6
	}
	cB = dj
	gm = gj
d7:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(cx == 63) != 0 {
		goto d8
	}
	gn = gm
d9:
	rt = m.G1
	if rt == 0 {
		r = cw
		w = cB
		s = gn
		t = cx
		p = cy
		x = cz
		q = cA
		goto b
	}
	gp = cw
	jp = cB
	jq = gn
	jr = cx
	js = cy
	jt = cz
	ju = cA
ea:
	ru = m.G1
	if ru == 0 {
		goto eb
	}
	jx = jp
	jy = jq
ec:
	r = gp
	w = jx
	s = jy
	t = jr
	p = js
	x = jt
	q = ju
b:
	rv = m.G1
	if rv == 0 {
		goto ed
	}
	N = w
	dk = x
ee:
	rw = m.G1
	if rw == 0 {
		goto ef
	}
	cC = dk
eg:
	rx = m.G1
	if rx|cC != 0 {
		goto eh
	}
	jK = 1
	dn = N<<(uint(jK)%32) | jK
ei:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(t == 65) != 0 {
		goto ej
	}
ek:
	jL = dn
	gv = cC
el:
	sd = m.G1
	if sd == 0 {
		goto em
	}
	jN = r
	jO = jL
en:
	se = m.G1
	if se == 0 {
		goto eo
	}
	dp = jN
	gw = jO
	gx = s
	gy = t
	gz = p
	gA = gv
	gB = q
ep:
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(gy == 66) != 0 {
		goto eq
	}
er:
	sh = m.G1
	if sh == 0 {
		goto es
	}
	dq = dp
	dr = gw
	ds = gx
	dt = gy
	du = gz
	dv = gA
	dw = gB
c:
	si = m.G1
	if si == 0 {
		goto et
	}
	gC = dq
eu:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(dt == 67) != 0 {
		goto ev
	}
ew:
	sm = m.G1
	if sm == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 24
	jU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(O)))
	jW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(O)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(O)+20))
	j0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	au = jV
	K = j0
	gD = jW
	gE = jX
	P = jY
	gF = jZ
	goto m
a:
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(so))) = i
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 4
	ss = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(at))) = c
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = h
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 24
	m.StepsLeft = b
	return 0
n:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	z = j7
	goto o
p:
	j9 = m.G0
	dx = j9 - 144
	m.G0 = dx
	base.MemoryFill(m, dx+8, int32(0), int32(136))
	gG = 2
	L = base.B2i32(uint32(gG) <= uint32(au))
	cE = gG
	y = dx
	goto q
r:
	if L != 0 {
		dp = au
		gw = K
		gx = L
		gy = z
		gz = cE
		gA = P
		gB = y
		goto ep
	}
	if au == 1 {
		goto ey
	}
	dy = cE
ez:
	I = 0
	kd = *(*int32)(unsafe.Add(a, _consts[2]))
	ke = *(*int32)(unsafe.Add(a, uint32(kd+552)))
	dz = *(*int32)(unsafe.Add(a, uint32(ke+432)))
	dA = base.B2i32(dz == I)
	if dA == I {
		goto eA
	}
	gU = I
	gV = dA
	gW = I
eB:
	av = base.B2i32(dy != 2)
	C = gU
	cF = gV
	cG = dy
	A = gW
	goto s
ey:
	H = *(*int32)(unsafe.Add(a, uint32(K)))
	kb = base.B2i32(H == 0)
	if H == 0 {
		dq = kb
		dr = K
		ds = L
		dt = z
		du = H
		dv = P
		dw = y
		goto c
	}
	gH = H & 3
	if gH != 0 {
		dq = gH
		dr = K
		ds = L
		dt = z
		du = H
		dv = P
		dw = y
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(H)))
	kc = base.B2i32(gI&31 != 8)
	if gI&31 != 8 {
		dq = kc
		dr = K
		ds = L
		dt = z
		du = H
		dv = P
		dw = y
		goto c
	}
	dy = H
	goto ez
eA:
	gJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if gJ == 0 {
		goto eC
	}
	dB = I
	dC = 0
	dD = I
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = 2
	dE = *(*int32)(unsafe.Add(a, uint32(dz+8+dC<<(uint(gK)%32))))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+28)))
	gL = int32(*(*int16)(unsafe.Add(a, uint32(dE))))
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(dE+gK))))
	dG = gL*kf + dF
	gM = base.B2i32(uint32(dG) <= uint32(dF))
	if gM == 0 {
		goto eE
	}
	dL = dB
	gR = gM
	dM = dD
eF:
	gS = dC + 1
	if gJ != gS {
		dB = dL
		dC = gS
		dD = dM
		goto eD
	}
	dN = dL
	gT = gR
	dO = dM
eG:
	*(*int32)(unsafe.Add(a, uint32(y)+136)) = dO
	*(*int32)(unsafe.Add(a, uint32(y)+140)) = dN
	gU = dN
	gV = gT
	gW = dO
	goto eB
eC:
	dN = I
	gT = dA
	dO = I
	goto eG
eE:
	dH = dF
	gN = dB
	dI = dD
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(dH)))
	if gO != 0 {
		goto eI
	}
	dJ = dI + 1
eJ:
	gQ = gN + 1
	dK = dH + gL
	kh = base.B2i32(uint32(dK) < uint32(dG))
	if uint32(dK) < uint32(dG) {
		dH = dK
		gN = gQ
		dI = dJ
		goto eH
	}
	dL = gQ
	gR = kh
	dM = dJ
	goto eF
eI:
	gP = y + 8 + gO&31<<2
	kg = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = kg + 1
	dJ = dI
	goto eJ
t:
	gX = ki
	goto u
v:
	kj = m.G1
	gY = 0
	if base.B2i32(kj == gY)|base.B2i32(z == gY) != 0 {
		goto eK
	}
	dS = cG
eL:
	kP = m.G1
	if kP == 0 {
		dX = av
		cI = cF
		B = dS
		goto d
	}
	J = dS
	goto w
eK:
	dP = 0
	kk = m.G1
	if kk == 2 {
		goto eM
	}
	g0 = dP
	g1 = dP
eN:
	kr = m.G1
	if kr == 2 {
		goto eO
	}
	g2 = dP
eP:
	ky = m.G1
	if ky == 0 {
		goto eQ
	}
	cH = g0
	dQ = g1
eR:
	kB = m.G1
	g3 = 0
	if base.B2i32(kB == g3)|base.B2i32(g2 == g3) != 0 {
		goto eS
	}
	dR = cH
eT:
	kE = m.G1
	if kE == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	kO = m.G1
	if kO == 1 {
		c = av
		d = C
		e = cF
		f = cG
		g = A
		h = y
		i = 0
		goto a
	}
	dS = g5
	goto eL
eM:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 8
	ko = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = *(*int32)(unsafe.Add(a, uint32(gZ)))
	kq = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	g0 = kp
	g1 = kq
	goto eN
eV:
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = 0
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 4
	kK = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = cH
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = dQ
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 8
	g5 = 0
	goto e
eO:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	g2 = kx
	goto eP
eQ:
	kz = *(*int32)(unsafe.Add(a, _consts[58]))
	kA = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = kA
	dQ = kz
	goto eR
eS:
	m.StepsLeft = b - 1
	kC = Fn1440(m, cH, dQ, 8, 48)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		goto eV
	}
	dR = kC
	goto eT
eU:
	*(*int32)(unsafe.Add(a, uint32(dR+8))) = 2
	g5 = dR
	goto e
x:
	g6 = *(*int32)(unsafe.Add(a, uint32(J)))
	dT = g6 & 32768
	if dT == 0 {
		goto eW
	}
	kR = *(*int32)(unsafe.Add(a, uint32(J+24)))
	dU = kR
eX:
	g7 = base.B2i32(dU == 0)
	if dU == 0 {
		dX = g7
		cI = dT
		B = J
		goto d
	}
	dV = g7
	dW = dT
	goto y
eW:
	dU = int32(uint32(g6)>>16) & 15
	goto eX
z:
	m.StepsLeft = b - 1
	kT = Fn1624(m, J, 983, J)
	a = m.M
	b = m.StepsLeft
	g8 = 1
	kU = m.G1
	if kU == g8 {
		c = dV
		d = C
		e = dW
		f = J
		g = A
		h = y
		i = g8
		goto a
	}
	g9 = kT
	goto A
B:
	kW = *(*int32)(unsafe.Add(a, _consts[59]))
	cJ = kW
	goto C
D:
	ha = kX
	goto E
F:
	dY = cJ
	dZ = cI
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(z == 2) != 0 {
		goto eZ
	}
	Q = dY
e0:
	k1 = m.G1
	if k1 == 0 {
		goto e1
	}
	hc = dZ
e2:
	cK = Q
	d0 = hc
	goto G
eZ:
	m.StepsLeft = b - 1
	kZ = Fn4342(m, 16874936, 5)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		c = dY
		d = C
		e = dZ
		f = B
		g = A
		h = y
		i = 2
		goto a
	}
	Q = kZ
	goto e0
e1:
	*(*int32)(unsafe.Add(a, _consts[59])) = Q
	hb = base.B2i32(Q == 0)
	if Q == 0 {
		dY = Q
		dZ = hb
		goto eY
	}
	hc = hb
	goto e2
H:
	m.StepsLeft = b - 1
	k3 = Fn4347(m, cK)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		c = cK
		d = C
		e = d0
		f = B
		g = A
		h = y
		i = 3
		goto a
	}
	aw = k3
	goto I
J:
	G = d0
	goto K
L:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(z == 4) != 0 {
		goto e3
	}
	hm = C
e4:
	ax = hm
	goto M
e3:
	d1 = 0
	k8 = m.G1
	if k8 == 2 {
		goto e5
	}
	cL = C
	hd = d1
	he = d1
e6:
	lg = m.G1
	if lg == 2 {
		goto e7
	}
	d3 = d1
e8:
	ln = m.G1
	if ln == 0 {
		goto e9
	}
	cM = hd
	d4 = he
fa:
	lq = m.G1
	hf = 0
	if base.B2i32(lq == hf)|base.B2i32(d3 == hf) != 0 {
		goto fb
	}
	D = cM
fc:
	lt = m.G1
	if lt == 0 {
		goto fd
	}
fe:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(d3 == 1) != 0 {
		goto ff
	}
fg:
	lx = m.G1
	if lx == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	lI = m.G1
	if lI == 1 {
		c = aw
		d = C
		e = G
		f = B
		g = A
		h = y
		i = 4
		goto a
	}
	hm = hl
	goto e4
e5:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 12
	lc = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(d2)))
	le = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	cL = ld
	hd = lf
	he = le
	goto e6
g:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = hk
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = cL
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = hj
	*(*int32)(unsafe.Add(a, uint32(d5)+8)) = d4
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 12
	hl = 0
	goto f
e7:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	d3 = lm
	goto e8
e9:
	lo = *(*int32)(unsafe.Add(a, _consts[39]))
	lp = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = lp
	d4 = lo
	goto fa
fb:
	m.StepsLeft = b - 1
	lr = Fn1440(m, cM, d4, 10, 20)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		hj = cM
		hk = 0
		goto g
	}
	D = lr
	goto fc
fd:
	lu = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = lu&-253953 | 57344
	goto fe
ff:
	m.StepsLeft = b - 1
	Fn4765(m, D)
	a = m.M
	b = m.StepsLeft
	hg = 1
	lw = m.G1
	if lw == hg {
		hj = D
		hk = hg
		goto g
	}
	goto fg
fh:
	hh = *(*int32)(unsafe.Add(a, uint32(D)))
	if hh&16384 != 0 {
		goto fi
	}
	ly = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = cL
	hi = 1
fj:
	*(*int32)(unsafe.Add(a, uint32(D+8))) = hi
	hl = D
	goto f
fi:
	*(*int32)(unsafe.Add(a, uint32(D))) = hh&-229377 | 32768
	hi = cL
	goto fj
N:
	m.StepsLeft = b - 1
	lK = Fn1661(m, B, aw, ax)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		c = aw
		d = ax
		e = G
		f = B
		g = A
		h = y
		i = 5
		goto a
	}
	ho = lK
	goto O
P:
	lN = *(*int32)(unsafe.Add(a, _consts[60]))
	cN = lN
	goto Q
R:
	hp = lO
	goto S
T:
	d6 = cN
	d7 = ax
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(z == 6) != 0 {
		goto fl
	}
	R = d6
fm:
	lS = m.G1
	if lS == 0 {
		goto fn
	}
	hr = d7
fo:
	cO = R
	d8 = hr
	goto U
fl:
	m.StepsLeft = b - 1
	lQ = Fn4342(m, 16878109, 4)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		c = d6
		d = d7
		e = G
		f = B
		g = A
		h = y
		i = 6
		goto a
	}
	R = lQ
	goto fm
fn:
	*(*int32)(unsafe.Add(a, _consts[60])) = R
	hq = base.B2i32(R == 0)
	if R == 0 {
		d6 = R
		d7 = hq
		goto fk
	}
	hr = hq
	goto fo
V:
	m.StepsLeft = b - 1
	lU = Fn4347(m, cO)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		c = cO
		d = d8
		e = G
		f = B
		g = A
		h = y
		i = 7
		goto a
	}
	ay = lU
	goto W
X:
	cP = d8
	goto Y
Z:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(z == 8) != 0 {
		goto fp
	}
	hB = cP
fq:
	cS = hB
	goto aa
fp:
	d9 = 0
	lZ = m.G1
	if lZ == 2 {
		goto fr
	}
	cQ = A
	hs = d9
	ht = d9
fs:
	ma = m.G1
	if ma == 2 {
		goto ft
	}
	eb = d9
fu:
	mh = m.G1
	if mh == 0 {
		goto fv
	}
	cR = hs
	ec = ht
fw:
	mk = m.G1
	hu = 0
	if base.B2i32(mk == hu)|base.B2i32(eb == hu) != 0 {
		goto fx
	}
	E = cR
fy:
	mn = m.G1
	if mn == 0 {
		goto fz
	}
fA:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(eb == 1) != 0 {
		goto fB
	}
fC:
	mr = m.G1
	if mr == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	mC = m.G1
	if mC == 1 {
		c = ay
		d = cP
		e = G
		f = B
		g = A
		h = y
		i = 8
		goto a
	}
	hB = hA
	goto fq
fr:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 12
	l6 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(ea)))
	l8 = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	cQ = l7
	hs = l9
	ht = l8
	goto fs
i:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = hz
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 4
	my = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = cQ
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = ec
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 12
	hA = 0
	goto h
ft:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	eb = mg
	goto fu
fv:
	mi = *(*int32)(unsafe.Add(a, _consts[39]))
	mj = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = mj
	ec = mi
	goto fw
fx:
	m.StepsLeft = b - 1
	ml = Fn1440(m, cR, ec, 10, 20)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		hy = cR
		hz = 0
		goto i
	}
	E = ml
	goto fy
fz:
	mo = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = mo&-253953 | 57344
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn4765(m, E)
	a = m.M
	b = m.StepsLeft
	hv = 1
	mq = m.G1
	if mq == hv {
		hy = E
		hz = hv
		goto i
	}
	goto fC
fD:
	hw = *(*int32)(unsafe.Add(a, uint32(E)))
	if hw&16384 != 0 {
		goto fE
	}
	ms = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = cQ
	hx = 1
fF:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = hx
	hA = E
	goto h
fE:
	*(*int32)(unsafe.Add(a, uint32(E))) = hw&-229377 | 32768
	hx = cQ
	goto fF
ab:
	m.StepsLeft = b - 1
	mE = Fn1661(m, B, ay, cS)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		c = ay
		d = cS
		e = G
		f = B
		g = A
		h = y
		i = 9
		goto a
	}
	hD = mE
	goto ac
ad:
	hE = hD
	goto ae
ag:
	switch j {
	case 0:
	case 1:
		hI = v
		ei = u
		goto ao
	case 2:
		hM = v
		en = u
		goto ax
	case 3:
		hQ = v
		es = u
		goto aG
	case 4:
		hU = v
		ex = u
		goto aP
	case 5:
		hY = v
		eC = u
		goto aY
	case 6:
		h2 = v
		eH = u
		goto a7
	case 7:
		aG = j
		h6 = v
		eM = u
		aH = k
		aI = l
		aJ = n
		aK = o
		goto bg
	case 8:
		aM = j
		ia = v
		eR = u
		aN = k
		aO = l
		aP = n
		aQ = o
		goto bp
	case 9:
		aS = j
		ie = v
		eW = u
		aT = k
		aU = l
		aV = n
		aW = o
		goto by
	case 10:
		aY = j
		ij = v
		e1 = u
		aZ = k
		a0 = l
		a1 = n
		a2 = o
		goto bH
	case 11:
		a4 = j
		in = v
		e6 = u
		a5 = k
		a6 = l
		a7 = n
		a8 = o
		goto bQ
	case 12:
		ba = j
		ir = v
		fb = u
		bb = k
		bc = l
		bd = n
		be = o
		goto bZ
	case 13:
		bg = j
		iv = v
		fg = u
		bh = k
		bi = l
		bj = n
		bk = o
		goto b8
	case 14:
		bm = j
		iz = v
		fl = u
		bn = k
		bo = l
		bp = n
		bq = o
		goto ch
	case 15:
		bs = j
		iD = v
		fq = u
		bt = k
		bu = l
		bv = n
		bw = o
		goto cq
	default:
		gp = j
		jp = v
		jq = u
		jr = k
		js = l
		jt = n
		ju = o
		goto ea
	case 17:
		by = j
		iH = v
		fv = u
		bz = k
		bA = l
		bB = n
		bC = o
		goto cz
	case 18:
		bE = j
		iL = v
		fA = u
		bF = k
		bG = l
		bH = n
		bI = o
		goto cI
	case 19:
		bK = j
		iP = v
		fF = u
		bL = k
		bM = l
		bN = n
		bO = o
		goto cR
	case 20:
		bQ = j
		iT = v
		fK = u
		bR = k
		bS = l
		bT = n
		bU = o
		goto c0
	case 21:
		bW = j
		iX = v
		fP = u
		bX = k
		bY = l
		bZ = n
		b0 = o
		goto c9
	case 22:
		b8 = j
		i5 = v
		fZ = u
		b9 = k
		ca = l
		cb = n
		cc = o
		goto dr
	case 26:
		b2 = j
		i1 = v
		fU = u
		b3 = k
		b4 = l
		b5 = n
		b6 = o
		goto di
	case 27:
		ce = j
		i9 = v
		f4 = u
		cf = k
		cg = l
		ch = n
		ci = o
		goto dA
	case 28:
		ck = j
		jd = v
		f9 = u
		cl = k
		cm = l
		cn = n
		co = o
		goto dJ
	case 29:
		cq = j
		jh = v
		ge = u
		cr = k
		cs = l
		ct = n
		cu = o
		goto dS
	case 30:
		cw = j
		jl = v
		gj = u
		cx = k
		cy = l
		cz = n
		cA = o
		goto d1
	}
	mI = *(*int32)(unsafe.Add(a, _consts[61]))
	cT = mI
	goto ah
ai:
	hF = mJ
	goto aj
ak:
	ee = cT
	ef = u
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(k == 10) != 0 {
		goto fH
	}
	S = ee
fI:
	mN = m.G1
	if mN == 0 {
		goto fJ
	}
	hH = ef
fK:
	az = S
	eg = hH
	goto al
fH:
	m.StepsLeft = b - 1
	mL = Fn4342(m, 16877528, 6)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		c = j
		d = ee
		e = ef
		f = l
		g = n
		h = o
		i = 10
		goto a
	}
	S = mL
	goto fI
fJ:
	*(*int32)(unsafe.Add(a, _consts[61])) = S
	hG = base.B2i32(S == 0)
	if S == 0 {
		ee = S
		ef = hG
		goto fG
	}
	hH = hG
	goto fK
am:
	m.StepsLeft = b - 1
	mP = Fn4347(m, az)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		c = j
		d = az
		e = eg
		f = l
		g = n
		h = o
		i = 11
		goto a
	}
	eh = mP
	goto an
ap:
	mT = *(*int32)(unsafe.Add(a, _consts[62]))
	cU = mT
	goto aq
ar:
	hJ = mU
	goto as
at:
	ej = cU
	ek = ei
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(k == 12) != 0 {
		goto fM
	}
	T = ej
fN:
	mY = m.G1
	if mY == 0 {
		goto fO
	}
	hL = ek
fP:
	aA = T
	el = hL
	goto au
fM:
	m.StepsLeft = b - 1
	mW = Fn4342(m, 16870331, 8)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		c = j
		d = ej
		e = ek
		f = l
		g = n
		h = o
		i = 12
		goto a
	}
	T = mW
	goto fN
fO:
	*(*int32)(unsafe.Add(a, _consts[62])) = T
	hK = base.B2i32(T == 0)
	if T == 0 {
		ej = T
		ek = hK
		goto fL
	}
	hL = hK
	goto fP
av:
	m.StepsLeft = b - 1
	m0 = Fn4347(m, aA)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		c = j
		d = aA
		e = el
		f = l
		g = n
		h = o
		i = 13
		goto a
	}
	em = m0
	goto aw
ay:
	m4 = *(*int32)(unsafe.Add(a, _consts[63]))
	cV = m4
	goto az
aA:
	hN = m5
	goto aB
aC:
	eo = cV
	ep = en
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(k == 14) != 0 {
		goto fR
	}
	U = eo
fS:
	m9 = m.G1
	if m9 == 0 {
		goto fT
	}
	hP = ep
fU:
	aB = U
	eq = hP
	goto aD
fR:
	m.StepsLeft = b - 1
	m7 = Fn4342(m, 16870799, 7)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		c = j
		d = eo
		e = ep
		f = l
		g = n
		h = o
		i = 14
		goto a
	}
	U = m7
	goto fS
fT:
	*(*int32)(unsafe.Add(a, _consts[63])) = U
	hO = base.B2i32(U == 0)
	if U == 0 {
		eo = U
		ep = hO
		goto fQ
	}
	hP = hO
	goto fU
aE:
	m.StepsLeft = b - 1
	nb = Fn4347(m, aB)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		c = j
		d = aB
		e = eq
		f = l
		g = n
		h = o
		i = 15
		goto a
	}
	er = nb
	goto aF
aH:
	nf = *(*int32)(unsafe.Add(a, _consts[64]))
	cW = nf
	goto aI
aJ:
	hR = ng
	goto aK
aL:
	et = cW
	eu = es
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(k == 16) != 0 {
		goto fW
	}
	V = et
fX:
	nk = m.G1
	if nk == 0 {
		goto fY
	}
	hT = eu
fZ:
	aC = V
	ev = hT
	goto aM
fW:
	m.StepsLeft = b - 1
	ni = Fn4342(m, 16877780, 8)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		c = j
		d = et
		e = eu
		f = l
		g = n
		h = o
		i = 16
		goto a
	}
	V = ni
	goto fX
fY:
	*(*int32)(unsafe.Add(a, _consts[64])) = V
	hS = base.B2i32(V == 0)
	if V == 0 {
		et = V
		eu = hS
		goto fV
	}
	hT = hS
	goto fZ
aN:
	m.StepsLeft = b - 1
	nm = Fn4347(m, aC)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		c = j
		d = aC
		e = ev
		f = l
		g = n
		h = o
		i = 17
		goto a
	}
	ew = nm
	goto aO
aQ:
	nq = *(*int32)(unsafe.Add(a, _consts[65]))
	cX = nq
	goto aR
aS:
	hV = nr
	goto aT
aU:
	ey = cX
	ez = ex
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(k == 18) != 0 {
		goto f1
	}
	W = ey
f2:
	nv = m.G1
	if nv == 0 {
		goto f3
	}
	hX = ez
f4:
	aD = W
	eA = hX
	goto aV
f1:
	m.StepsLeft = b - 1
	nt = Fn4342(m, 16870347, 7)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		c = j
		d = ey
		e = ez
		f = l
		g = n
		h = o
		i = 18
		goto a
	}
	W = nt
	goto f2
f3:
	*(*int32)(unsafe.Add(a, _consts[65])) = W
	hW = base.B2i32(W == 0)
	if W == 0 {
		ey = W
		ez = hW
		goto f0
	}
	hX = hW
	goto f4
aW:
	m.StepsLeft = b - 1
	nx = Fn4347(m, aD)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		c = j
		d = aD
		e = eA
		f = l
		g = n
		h = o
		i = 19
		goto a
	}
	eB = nx
	goto aX
aZ:
	nB = *(*int32)(unsafe.Add(a, _consts[66]))
	cY = nB
	goto a0
a1:
	hZ = nC
	goto a2
a3:
	eD = cY
	eE = eC
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(k == 20) != 0 {
		goto f6
	}
	X = eD
f7:
	nG = m.G1
	if nG == 0 {
		goto f8
	}
	h1 = eE
f9:
	aE = X
	eF = h1
	goto a4
f6:
	m.StepsLeft = b - 1
	nE = Fn4342(m, 16876164, 8)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		c = j
		d = eD
		e = eE
		f = l
		g = n
		h = o
		i = 20
		goto a
	}
	X = nE
	goto f7
f8:
	*(*int32)(unsafe.Add(a, _consts[66])) = X
	h0 = base.B2i32(X == 0)
	if X == 0 {
		eD = X
		eE = h0
		goto f5
	}
	h1 = h0
	goto f9
a5:
	m.StepsLeft = b - 1
	nI = Fn4347(m, aE)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		c = j
		d = aE
		e = eF
		f = l
		g = n
		h = o
		i = 21
		goto a
	}
	eG = nI
	goto a6
a8:
	nM = *(*int32)(unsafe.Add(a, _consts[67]))
	cZ = nM
	goto a9
ba:
	h3 = nN
	goto bb
bc:
	eI = cZ
	eJ = eH
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(k == 22) != 0 {
		goto gb
	}
	Y = eI
gc:
	nR = m.G1
	if nR == 0 {
		goto gd
	}
	h5 = eJ
ge:
	aF = Y
	eK = h5
	goto bd
gb:
	m.StepsLeft = b - 1
	nP = Fn4342(m, 16872547, 8)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		c = j
		d = eI
		e = eJ
		f = l
		g = n
		h = o
		i = 22
		goto a
	}
	Y = nP
	goto gc
gd:
	*(*int32)(unsafe.Add(a, _consts[67])) = Y
	h4 = base.B2i32(Y == 0)
	if Y == 0 {
		eI = Y
		eJ = h4
		goto ga
	}
	h5 = h4
	goto ge
be:
	m.StepsLeft = b - 1
	nT = Fn4347(m, aF)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		c = j
		d = aF
		e = eK
		f = l
		g = n
		h = o
		i = 23
		goto a
	}
	eL = nT
	goto bf
bh:
	nX = *(*int32)(unsafe.Add(a, _consts[68]))
	c0 = nX
	goto bi
bj:
	h7 = nY
	goto bk
bl:
	eN = c0
	eO = eM
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(aH == 24) != 0 {
		goto gg
	}
	Z = eN
gh:
	n2 = m.G1
	if n2 == 0 {
		goto gi
	}
	h9 = eO
gj:
	aL = Z
	eP = h9
	goto bm
gg:
	m.StepsLeft = b - 1
	n0 = Fn4342(m, 16868561, 7)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		c = aG
		d = eN
		e = eO
		f = aI
		g = aJ
		h = aK
		i = 24
		goto a
	}
	Z = n0
	goto gh
gi:
	*(*int32)(unsafe.Add(a, _consts[68])) = Z
	h8 = base.B2i32(Z == 0)
	if Z == 0 {
		eN = Z
		eO = h8
		goto gf
	}
	h9 = h8
	goto gj
bn:
	m.StepsLeft = b - 1
	n4 = Fn4347(m, aL)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		c = aG
		d = aL
		e = eP
		f = aI
		g = aJ
		h = aK
		i = 25
		goto a
	}
	eQ = n4
	goto bo
bq:
	n8 = *(*int32)(unsafe.Add(a, _consts[69]))
	c1 = n8
	goto br
bs:
	ib = n9
	goto bt
bu:
	eS = c1
	eT = eR
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(aN == 26) != 0 {
		goto gl
	}
	aa = eS
gm:
	od = m.G1
	if od == 0 {
		goto gn
	}
	id = eT
gp:
	aR = aa
	eU = id
	goto bv
gl:
	m.StepsLeft = b - 1
	ob = Fn4342(m, 16875545, 6)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		c = aM
		d = eS
		e = eT
		f = aO
		g = aP
		h = aQ
		i = 26
		goto a
	}
	aa = ob
	goto gm
gn:
	*(*int32)(unsafe.Add(a, _consts[69])) = aa
	ic = base.B2i32(aa == 0)
	if aa == 0 {
		eS = aa
		eT = ic
		goto gk
	}
	id = ic
	goto gp
bw:
	m.StepsLeft = b - 1
	of = Fn4347(m, aR)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		c = aM
		d = aR
		e = eU
		f = aO
		g = aP
		h = aQ
		i = 27
		goto a
	}
	eV = of
	goto bx
bz:
	oj = *(*int32)(unsafe.Add(a, _consts[70]))
	c2 = oj
	goto bA
bB:
	ig = ok
	goto bC
bD:
	eX = c2
	eY = eW
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(aT == 28) != 0 {
		goto gr
	}
	ab = eX
gs:
	oo = m.G1
	if oo == 0 {
		goto gt
	}
	ii = eY
gu:
	aX = ab
	eZ = ii
	goto bE
gr:
	m.StepsLeft = b - 1
	om = Fn4342(m, 16870322, 8)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		c = aS
		d = eX
		e = eY
		f = aU
		g = aV
		h = aW
		i = 28
		goto a
	}
	ab = om
	goto gs
gt:
	*(*int32)(unsafe.Add(a, _consts[70])) = ab
	ih = base.B2i32(ab == 0)
	if ab == 0 {
		eX = ab
		eY = ih
		goto gq
	}
	ii = ih
	goto gu
bF:
	m.StepsLeft = b - 1
	oq = Fn4347(m, aX)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		c = aS
		d = aX
		e = eZ
		f = aU
		g = aV
		h = aW
		i = 29
		goto a
	}
	e0 = oq
	goto bG
bI:
	ou = *(*int32)(unsafe.Add(a, _consts[71]))
	c3 = ou
	goto bJ
bK:
	ik = ov
	goto bL
bM:
	e2 = c3
	e3 = e1
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(aZ == 30) != 0 {
		goto gw
	}
	ac = e2
gx:
	oz = m.G1
	if oz == 0 {
		goto gy
	}
	im = e3
gz:
	a3 = ac
	e4 = im
	goto bN
gw:
	m.StepsLeft = b - 1
	ox = Fn4342(m, 16874013, 8)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		c = aY
		d = e2
		e = e3
		f = a0
		g = a1
		h = a2
		i = 30
		goto a
	}
	ac = ox
	goto gx
gy:
	*(*int32)(unsafe.Add(a, _consts[71])) = ac
	il = base.B2i32(ac == 0)
	if ac == 0 {
		e2 = ac
		e3 = il
		goto gv
	}
	im = il
	goto gz
bO:
	m.StepsLeft = b - 1
	oB = Fn4347(m, a3)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		c = aY
		d = a3
		e = e4
		f = a0
		g = a1
		h = a2
		i = 31
		goto a
	}
	e5 = oB
	goto bP
bR:
	oF = *(*int32)(unsafe.Add(a, _consts[72]))
	c4 = oF
	goto bS
bT:
	io = oG
	goto bU
bV:
	e7 = c4
	e8 = e6
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(a5 == 32) != 0 {
		goto gB
	}
	ad = e7
gC:
	oK = m.G1
	if oK == 0 {
		goto gD
	}
	iq = e8
gE:
	a9 = ad
	e9 = iq
	goto bW
gB:
	m.StepsLeft = b - 1
	oI = Fn4342(m, 16877853, 6)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		c = a4
		d = e7
		e = e8
		f = a6
		g = a7
		h = a8
		i = 32
		goto a
	}
	ad = oI
	goto gC
gD:
	*(*int32)(unsafe.Add(a, _consts[72])) = ad
	ip = base.B2i32(ad == 0)
	if ad == 0 {
		e7 = ad
		e8 = ip
		goto gA
	}
	iq = ip
	goto gE
bX:
	m.StepsLeft = b - 1
	oM = Fn4347(m, a9)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		c = a4
		d = a9
		e = e9
		f = a6
		g = a7
		h = a8
		i = 33
		goto a
	}
	fa = oM
	goto bY
b0:
	oQ = *(*int32)(unsafe.Add(a, _consts[73]))
	c5 = oQ
	goto b1
b2:
	is = oR
	goto b3
b4:
	fc = c5
	fd = fb
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(bb == 34) != 0 {
		goto gG
	}
	ae = fc
gH:
	oV = m.G1
	if oV == 0 {
		goto gI
	}
	iu = fd
gJ:
	bf = ae
	fe = iu
	goto b5
gG:
	m.StepsLeft = b - 1
	oT = Fn4342(m, 16884055, 6)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		c = ba
		d = fc
		e = fd
		f = bc
		g = bd
		h = be
		i = 34
		goto a
	}
	ae = oT
	goto gH
gI:
	*(*int32)(unsafe.Add(a, _consts[73])) = ae
	it = base.B2i32(ae == 0)
	if ae == 0 {
		fc = ae
		fd = it
		goto gF
	}
	iu = it
	goto gJ
b6:
	m.StepsLeft = b - 1
	oX = Fn4347(m, bf)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		c = ba
		d = bf
		e = fe
		f = bc
		g = bd
		h = be
		i = 35
		goto a
	}
	ff = oX
	goto b7
b9:
	o1 = *(*int32)(unsafe.Add(a, _consts[74]))
	c6 = o1
	goto ca
cb:
	iw = o2
	goto cc
cd:
	fh = c6
	fi = fg
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(bh == 36) != 0 {
		goto gL
	}
	af = fh
gM:
	o6 = m.G1
	if o6 == 0 {
		goto gN
	}
	iy = fi
gO:
	bl = af
	fj = iy
	goto ce
gL:
	m.StepsLeft = b - 1
	o4 = Fn4342(m, 16875593, 7)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		c = bg
		d = fh
		e = fi
		f = bi
		g = bj
		h = bk
		i = 36
		goto a
	}
	af = o4
	goto gM
gN:
	*(*int32)(unsafe.Add(a, _consts[74])) = af
	ix = base.B2i32(af == 0)
	if af == 0 {
		fh = af
		fi = ix
		goto gK
	}
	iy = ix
	goto gO
cf:
	m.StepsLeft = b - 1
	o8 = Fn4347(m, bl)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		c = bg
		d = bl
		e = fj
		f = bi
		g = bj
		h = bk
		i = 37
		goto a
	}
	fk = o8
	goto cg
ci:
	pc = *(*int32)(unsafe.Add(a, _consts[75]))
	c7 = pc
	goto cj
ck:
	iA = pd
	goto cl
cm:
	fm = c7
	fn = fl
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(bn == 38) != 0 {
		goto gQ
	}
	ag = fm
gR:
	ph = m.G1
	if ph == 0 {
		goto gS
	}
	iC = fn
gT:
	br = ag
	fo = iC
	goto cn
gQ:
	m.StepsLeft = b - 1
	pf = Fn4342(m, 16868700, 9)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		c = bm
		d = fm
		e = fn
		f = bo
		g = bp
		h = bq
		i = 38
		goto a
	}
	ag = pf
	goto gR
gS:
	*(*int32)(unsafe.Add(a, _consts[75])) = ag
	iB = base.B2i32(ag == 0)
	if ag == 0 {
		fm = ag
		fn = iB
		goto gP
	}
	iC = iB
	goto gT
co:
	m.StepsLeft = b - 1
	pj = Fn4347(m, br)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		c = bm
		d = br
		e = fo
		f = bo
		g = bp
		h = bq
		i = 39
		goto a
	}
	fp = pj
	goto cp
cr:
	pn = *(*int32)(unsafe.Add(a, _consts[76]))
	c8 = pn
	goto cs
ct:
	iE = po
	goto cu
cv:
	fr = c8
	fs = fq
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(bt == 40) != 0 {
		goto gV
	}
	ah = fr
gW:
	ps = m.G1
	if ps == 0 {
		goto gX
	}
	iG = fs
gY:
	bx = ah
	ft = iG
	goto cw
gV:
	m.StepsLeft = b - 1
	pq = Fn4342(m, 16875018, 10)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		c = bs
		d = fr
		e = fs
		f = bu
		g = bv
		h = bw
		i = 40
		goto a
	}
	ah = pq
	goto gW
gX:
	*(*int32)(unsafe.Add(a, _consts[76])) = ah
	iF = base.B2i32(ah == 0)
	if ah == 0 {
		fr = ah
		fs = iF
		goto gU
	}
	iG = iF
	goto gY
cx:
	m.StepsLeft = b - 1
	pu = Fn4347(m, bx)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		c = bs
		d = bx
		e = ft
		f = bu
		g = bv
		h = bw
		i = 41
		goto a
	}
	fu = pu
	goto cy
cA:
	py = *(*int32)(unsafe.Add(a, _consts[77]))
	c9 = py
	goto cB
cC:
	iI = pz
	goto cD
cE:
	fw = c9
	fx = fv
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(bz == 42) != 0 {
		goto g0
	}
	ai = fw
g1:
	pD = m.G1
	if pD == 0 {
		goto g2
	}
	iK = fx
g3:
	bD = ai
	fy = iK
	goto cF
g0:
	m.StepsLeft = b - 1
	pB = Fn4342(m, 16874449, 5)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		c = by
		d = fw
		e = fx
		f = bA
		g = bB
		h = bC
		i = 42
		goto a
	}
	ai = pB
	goto g1
g2:
	*(*int32)(unsafe.Add(a, _consts[77])) = ai
	iJ = base.B2i32(ai == 0)
	if ai == 0 {
		fw = ai
		fx = iJ
		goto gZ
	}
	iK = iJ
	goto g3
cG:
	m.StepsLeft = b - 1
	pF = Fn4347(m, bD)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		c = by
		d = bD
		e = fy
		f = bA
		g = bB
		h = bC
		i = 43
		goto a
	}
	fz = pF
	goto cH
cJ:
	pJ = *(*int32)(unsafe.Add(a, _consts[78]))
	da = pJ
	goto cK
cL:
	iM = pK
	goto cM
cN:
	fB = da
	fC = fA
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(bF == 44) != 0 {
		goto g5
	}
	aj = fB
g6:
	pO = m.G1
	if pO == 0 {
		goto g7
	}
	iO = fC
g8:
	bJ = aj
	fD = iO
	goto cO
g5:
	m.StepsLeft = b - 1
	pM = Fn4342(m, 16877065, 6)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		c = bE
		d = fB
		e = fC
		f = bG
		g = bH
		h = bI
		i = 44
		goto a
	}
	aj = pM
	goto g6
g7:
	*(*int32)(unsafe.Add(a, _consts[78])) = aj
	iN = base.B2i32(aj == 0)
	if aj == 0 {
		fB = aj
		fC = iN
		goto g4
	}
	iO = iN
	goto g8
cP:
	m.StepsLeft = b - 1
	pQ = Fn4347(m, bJ)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		c = bE
		d = bJ
		e = fD
		f = bG
		g = bH
		h = bI
		i = 45
		goto a
	}
	fE = pQ
	goto cQ
cS:
	pU = *(*int32)(unsafe.Add(a, _consts[79]))
	db = pU
	goto cT
cU:
	iQ = pV
	goto cV
cW:
	fG = db
	fH = fF
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(bL == 46) != 0 {
		goto ha
	}
	ak = fG
hb:
	pZ = m.G1
	if pZ == 0 {
		goto hc
	}
	iS = fH
hd:
	bP = ak
	fI = iS
	goto cX
ha:
	m.StepsLeft = b - 1
	pX = Fn4342(m, 16877245, 7)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == 1 {
		c = bK
		d = fG
		e = fH
		f = bM
		g = bN
		h = bO
		i = 46
		goto a
	}
	ak = pX
	goto hb
hc:
	*(*int32)(unsafe.Add(a, _consts[79])) = ak
	iR = base.B2i32(ak == 0)
	if ak == 0 {
		fG = ak
		fH = iR
		goto g9
	}
	iS = iR
	goto hd
cY:
	m.StepsLeft = b - 1
	p1 = Fn4347(m, bP)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		c = bK
		d = bP
		e = fI
		f = bM
		g = bN
		h = bO
		i = 47
		goto a
	}
	fJ = p1
	goto cZ
c1:
	p5 = *(*int32)(unsafe.Add(a, _consts[80]))
	dc = p5
	goto c2
c3:
	iU = p6
	goto c4
c5:
	fL = dc
	fM = fK
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(bR == 48) != 0 {
		goto hf
	}
	al = fL
hg:
	qa = m.G1
	if qa == 0 {
		goto hh
	}
	iW = fM
hi:
	bV = al
	fN = iW
	goto c6
hf:
	m.StepsLeft = b - 1
	p8 = Fn4342(m, 16874114, 8)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		c = bQ
		d = fL
		e = fM
		f = bS
		g = bT
		h = bU
		i = 48
		goto a
	}
	al = p8
	goto hg
hh:
	*(*int32)(unsafe.Add(a, _consts[80])) = al
	iV = base.B2i32(al == 0)
	if al == 0 {
		fL = al
		fM = iV
		goto he
	}
	iW = iV
	goto hi
c7:
	m.StepsLeft = b - 1
	qc = Fn4347(m, bV)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		c = bQ
		d = bV
		e = fN
		f = bS
		g = bT
		h = bU
		i = 49
		goto a
	}
	fO = qc
	goto c8
da:
	qg = *(*int32)(unsafe.Add(a, _consts[81]))
	dd = qg
	goto db
dc:
	iY = qh
	goto dd
de:
	fQ = dd
	fR = fP
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(bX == 50) != 0 {
		goto hk
	}
	am = fQ
hl:
	ql = m.G1
	if ql == 0 {
		goto hm
	}
	i0 = fR
hn:
	b1 = am
	fS = i0
	goto df
hk:
	m.StepsLeft = b - 1
	qj = Fn4342(m, 16874004, 8)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		c = bW
		d = fQ
		e = fR
		f = bY
		g = bZ
		h = b0
		i = 50
		goto a
	}
	am = qj
	goto hl
hm:
	*(*int32)(unsafe.Add(a, _consts[81])) = am
	iZ = base.B2i32(am == 0)
	if am == 0 {
		fQ = am
		fR = iZ
		goto hj
	}
	i0 = iZ
	goto hn
dg:
	m.StepsLeft = b - 1
	qn = Fn4347(m, b1)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		c = bW
		d = b1
		e = fS
		f = bY
		g = bZ
		h = b0
		i = 51
		goto a
	}
	fT = qn
	goto dh
dj:
	qr = *(*int32)(unsafe.Add(a, _consts[82]))
	de = qr
	goto dk
dl:
	i2 = qs
	goto dm
dn:
	fV = de
	fW = fU
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(b3 == 52) != 0 {
		goto hp
	}
	an = fV
hq:
	qw = m.G1
	if qw == 0 {
		goto hr
	}
	i4 = fW
hs:
	b7 = an
	fX = i4
	goto do
hp:
	m.StepsLeft = b - 1
	qu = Fn4342(m, 16872727, 7)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		c = b2
		d = fV
		e = fW
		f = b4
		g = b5
		h = b6
		i = 52
		goto a
	}
	an = qu
	goto hq
hr:
	*(*int32)(unsafe.Add(a, _consts[82])) = an
	i3 = base.B2i32(an == 0)
	if an == 0 {
		fV = an
		fW = i3
		goto ho
	}
	i4 = i3
	goto hs
dp:
	m.StepsLeft = b - 1
	qy = Fn4347(m, b7)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		c = b2
		d = b7
		e = fX
		f = b4
		g = b5
		h = b6
		i = 53
		goto a
	}
	fY = qy
	goto dq
ds:
	qC = *(*int32)(unsafe.Add(a, _consts[83]))
	df = qC
	goto dt
du:
	i6 = qD
	goto dv
dw:
	f0 = df
	f1 = fZ
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(b9 == 54) != 0 {
		goto hu
	}
	ao = f0
hv:
	qH = m.G1
	if qH == 0 {
		goto hw
	}
	i8 = f1
hx:
	cd = ao
	f2 = i8
	goto dx
hu:
	m.StepsLeft = b - 1
	qF = Fn4342(m, 16876676, 7)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		c = b8
		d = f0
		e = f1
		f = ca
		g = cb
		h = cc
		i = 54
		goto a
	}
	ao = qF
	goto hv
hw:
	*(*int32)(unsafe.Add(a, _consts[83])) = ao
	i7 = base.B2i32(ao == 0)
	if ao == 0 {
		f0 = ao
		f1 = i7
		goto ht
	}
	i8 = i7
	goto hx
dy:
	m.StepsLeft = b - 1
	qJ = Fn4347(m, cd)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		c = b8
		d = cd
		e = f2
		f = ca
		g = cb
		h = cc
		i = 55
		goto a
	}
	f3 = qJ
	goto dz
dB:
	qN = *(*int32)(unsafe.Add(a, _consts[84]))
	dg = qN
	goto dC
dD:
	ja = qO
	goto dE
dF:
	f5 = dg
	f6 = f4
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(cf == 56) != 0 {
		goto hz
	}
	ap = f5
hA:
	qS = m.G1
	if qS == 0 {
		goto hB
	}
	jc = f6
hC:
	cj = ap
	f7 = jc
	goto dG
hz:
	m.StepsLeft = b - 1
	qQ = Fn4342(m, 16878542, 6)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		c = ce
		d = f5
		e = f6
		f = cg
		g = ch
		h = ci
		i = 56
		goto a
	}
	ap = qQ
	goto hA
hB:
	*(*int32)(unsafe.Add(a, _consts[84])) = ap
	jb = base.B2i32(ap == 0)
	if ap == 0 {
		f5 = ap
		f6 = jb
		goto hy
	}
	jc = jb
	goto hC
dH:
	m.StepsLeft = b - 1
	qU = Fn4347(m, cj)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		c = ce
		d = cj
		e = f7
		f = cg
		g = ch
		h = ci
		i = 57
		goto a
	}
	f8 = qU
	goto dI
dK:
	qY = *(*int32)(unsafe.Add(a, _consts[85]))
	dh = qY
	goto dL
dM:
	je = qZ
	goto dN
dO:
	ga = dh
	gb = f9
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(cl == 58) != 0 {
		goto hE
	}
	aq = ga
hF:
	q3 = m.G1
	if q3 == 0 {
		goto hG
	}
	jg = gb
hH:
	cp = aq
	gc = jg
	goto dP
hE:
	m.StepsLeft = b - 1
	q1 = Fn4342(m, 16870844, 8)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		c = ck
		d = ga
		e = gb
		f = cm
		g = cn
		h = co
		i = 58
		goto a
	}
	aq = q1
	goto hF
hG:
	*(*int32)(unsafe.Add(a, _consts[85])) = aq
	jf = base.B2i32(aq == 0)
	if aq == 0 {
		ga = aq
		gb = jf
		goto hD
	}
	jg = jf
	goto hH
dQ:
	m.StepsLeft = b - 1
	q5 = Fn4347(m, cp)
	a = m.M
	b = m.StepsLeft
	q6 = m.G1
	if q6 == 1 {
		c = ck
		d = cp
		e = gc
		f = cm
		g = cn
		h = co
		i = 59
		goto a
	}
	gd = q5
	goto dR
dT:
	q9 = *(*int32)(unsafe.Add(a, _consts[86]))
	di = q9
	goto dU
dV:
	ji = ra
	goto dW
dX:
	gf = di
	gg = ge
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(cr == 60) != 0 {
		goto hJ
	}
	ar = gf
hK:
	re = m.G1
	if re == 0 {
		goto hL
	}
	jk = gg
hM:
	cv = ar
	gh = jk
	goto dY
hJ:
	m.StepsLeft = b - 1
	rc = Fn4342(m, 16878078, 8)
	a = m.M
	b = m.StepsLeft
	rd = m.G1
	if rd == 1 {
		c = cq
		d = gf
		e = gg
		f = cs
		g = ct
		h = cu
		i = 60
		goto a
	}
	ar = rc
	goto hK
hL:
	*(*int32)(unsafe.Add(a, _consts[86])) = ar
	jj = base.B2i32(ar == 0)
	if ar == 0 {
		gf = ar
		gg = jj
		goto hI
	}
	jk = jj
	goto hM
dZ:
	m.StepsLeft = b - 1
	rg = Fn4347(m, cv)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		c = cq
		d = cv
		e = gh
		f = cs
		g = ct
		h = cu
		i = 61
		goto a
	}
	gi = rg
	goto d0
d2:
	rk = *(*int32)(unsafe.Add(a, _consts[87]))
	dj = rk
	goto d3
d4:
	jm = rl
	goto d5
d6:
	gk = dj
	gl = gj
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(cx == 62) != 0 {
		goto hO
	}
	as = gk
hP:
	rp = m.G1
	if rp == 0 {
		goto hQ
	}
	jo = gl
hR:
	cB = as
	gm = jo
	goto d7
hO:
	m.StepsLeft = b - 1
	rn = Fn4342(m, 16882896, 7)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		c = cw
		d = gk
		e = gl
		f = cy
		g = cz
		h = cA
		i = 62
		goto a
	}
	as = rn
	goto hP
hQ:
	*(*int32)(unsafe.Add(a, _consts[87])) = as
	jn = base.B2i32(as == 0)
	if as == 0 {
		gk = as
		gl = jn
		goto hN
	}
	jo = jn
	goto hR
d8:
	m.StepsLeft = b - 1
	rr = Fn4347(m, cB)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		c = cw
		d = cB
		e = gm
		f = cy
		g = cz
		h = cA
		i = 63
		goto a
	}
	gn = rr
	goto d9
eb:
	jv = 1
	jw = gp << (uint(jv) % 32)
	jx = jw
	jy = jw | jv
	goto ec
ed:
	jz = *(*int32)(unsafe.Add(a, uint32(q+8+r<<2)))
	N = jz
	dk = base.B2i32(jz == 0)
	goto ee
ef:
	if dk != 0 {
		jL = N
		gv = dk
		goto el
	}
	cC = base.B2i32(1073741823 < uint32(N))
	goto eg
eh:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(t == 64) != 0 {
		goto hS
	}
	jJ = N
hT:
	dn = jJ
	goto ei
hS:
	gq = 0
	rz = m.G1
	if rz == 2 {
		goto hU
	}
	dl = N
	jA = gq
	jB = gq
hV:
	rH = m.G1
	if rH == 2 {
		goto hW
	}
	gs = gq
hX:
	rO = m.G1
	if rO == 0 {
		goto hY
	}
	dm = jA
	gt = jB
hZ:
	rR = m.G1
	jC = 0
	if base.B2i32(rR == jC)|base.B2i32(gs == jC) != 0 {
		goto h0
	}
	F = dm
h1:
	rU = m.G1
	if rU == 0 {
		goto h2
	}
h3:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(gs == 1) != 0 {
		goto h4
	}
h5:
	rY = m.G1
	if rY == 0 {
		goto h6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r9 = m.G1
	if r9 == 1 {
		c = r
		d = N
		e = s
		f = p
		g = cC
		h = q
		i = 64
		goto a
	}
	jJ = jI
	goto hT
hU:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 12
	rD = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(rD)))
	rE = *(*int32)(unsafe.Add(a, uint32(gr)))
	rF = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	rG = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	dl = rE
	jA = rG
	jB = rF
	goto hV
k:
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = jH
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 4
	r5 = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = dl
	*(*int32)(unsafe.Add(a, uint32(gu)+4)) = jG
	*(*int32)(unsafe.Add(a, uint32(gu)+8)) = gt
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 12
	jI = 0
	goto j
hW:
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK - 4
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	gs = rN
	goto hX
hY:
	rP = *(*int32)(unsafe.Add(a, _consts[39]))
	rQ = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = rQ
	gt = rP
	goto hZ
h0:
	m.StepsLeft = b - 1
	rS = Fn1440(m, dm, gt, 10, 20)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		jG = dm
		jH = 0
		goto k
	}
	F = rS
	goto h1
h2:
	rV = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = rV&-253953 | 57344
	goto h3
h4:
	m.StepsLeft = b - 1
	Fn4765(m, F)
	a = m.M
	b = m.StepsLeft
	jD = 1
	rX = m.G1
	if rX == jD {
		jG = F
		jH = jD
		goto k
	}
	goto h5
h6:
	jE = *(*int32)(unsafe.Add(a, uint32(F)))
	if jE&16384 != 0 {
		goto h7
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = dl
	jF = 1
h8:
	*(*int32)(unsafe.Add(a, uint32(F+8))) = jF
	jI = F
	goto j
h7:
	*(*int32)(unsafe.Add(a, uint32(F))) = jE&-229377 | 32768
	jF = dl
	goto h8
ej:
	m.StepsLeft = b - 1
	sb = Fn1661(m, p, s, dn)
	a = m.M
	b = m.StepsLeft
	sc = m.G1
	if sc == 1 {
		c = r
		d = dn
		e = s
		f = p
		g = cC
		h = q
		i = 65
		goto a
	}
	goto ek
em:
	do = r + 1
	jM = base.B2i32(do != 32)
	if do != 32 {
		j = do
		v = jM
		u = s
		k = t
		l = p
		n = gv
		o = q
		goto af
	}
	jN = do
	jO = jM
	goto en
eo:
	m.G0 = q + 144
	m.StepsLeft = b
	return p
eq:
	jP = 1
	m.StepsLeft = b - 1
	Fn4903(m, dp, 0, jP)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == jP {
		c = dp
		d = gw
		e = gx
		f = gz
		g = gA
		h = gB
		i = 66
		goto a
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
et:
	sj = *(*int32)(unsafe.Add(a, _consts[7]))
	gC = sj
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn1016(m, gC, 16820907, 0)
	a = m.M
	b = m.StepsLeft
	sl = m.G1
	if sl == 1 {
		c = gC
		d = dr
		e = ds
		f = du
		g = dv
		h = dw
		i = 67
		goto a
	}
	goto ew
ex:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, i3, i4, i5, i6, i7, R, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, dU, ce int32
	var cf, dV, dW, dX, cE, cF, dY, f6, f7, f8, dZ, f9, d0, ga, d1, d2 int32
	var d3, d4, d5, d6, d7, jv, jw, jx, jy, jz, jA, jB, d8, jC, jD, gb int32
	var d9, jE, jF, bI, aI, ea, cg, ch, jG, gc, jH, jI, jJ, jK, jL, jM int32
	var jN, gd, jO, ge, cG, jP, jQ, cH, eb, cI, cJ, jR, cK, ec, jS, gf int32
	var jT, jU, jV, jW, jX, jY, jZ, ed, j0, gg, j1, j2, gh, gi, ee, gj int32
	var gk, j3, ef, gl, gm, gn, gp, gq, gr, e, aa, l, i, k, n, j int32
	var h, gs, T, c, d, P, gt, X, O, ci, f, g, gu, an, bJ, gv int32
	var o, j4, gw, gx, gy, j5, aq, bK, aA, aF, j6, j7, gz, j8, gA, cL int32
	var cM, j9, gB, eg, gC, ka, cj, gD, cN, cO, kb, gE, kc, gF, gG, cP int32
	var ck, cQ, eh, aG, ei, ej, ab, a7, kd, ke, kf, kg, kh, ki, kj, kk int32
	var cR, kl, km, kn, ko, kp, kq, kr, ks, gH, gI, kt, ku, gJ, kv, kw int32
	var kx, ky, kz, kA, gK, kB, kC, kD, kE, kF, gL, gM, kG, ah, kH, cS int32
	var kI, gN, bL, gO, gP, a8, kJ, kK, gQ, kL, a9, cT, kM, kN, kO, ek int32
	var kP, kQ, cU, kR, kS, kT, el, kU, cV, kV, kW, kX, em, kY, gR, en int32
	var gS, gT, kZ, gU, cW, gV, ai, eo, k0, gW, k1, ep, k2, eq, cX, k3 int32
	var cY, k4, k5, k6, k7, k8, cZ, k9, la, lb, lc, cl, gX, gY, gZ, ld int32
	var le, lf, lg, lh, li, lj, er, lk, ll, g0, lm, c0, c1, es, ln, g1 int32
	var lo, lp, ba, lq, et, lr, eu, ls, lt, g2, lu, lv, lw, lx, g3, g4 int32
	var g5, ly, lz, lA, lB, lC, lD, c2, lE, lF, lG, g6, lH, ar, lI, ev int32
	var g7, lJ, g8, lK, g9, ha, hb, ao, c3, c4, aj, ap, lL, lM, lN, ak int32
	var lO, lP, lQ, c5, lR, c6, lS, ew, ex, lT, lU, hc, hd, ey, cm, c7 int32
	var lV, he, lW, lX, ez, lY, eA, hf, eB, lZ, c8, l8, hg, l9, ma, bM int32
	var mb, eC, hh, eD, eE, mc, hi, md, me, aJ, mf, hj, eF, mg, mh, c9 int32
	var eG, mi, hk, hl, mj, mk, hm, bN, hn, eH, ml, eI, ho, da, hp, bb int32
	var mm, mn, db, mo, hq, mp, mq, bO, mr, eJ, hr, bP, bc, bQ, bR, bS int32
	var bT, bU, bV, bW, ms, cn, mt, mu, mv, dc, bX, hs, dd, de, ht, df int32
	var dg, dh, di, mw, mx, dj, dk, my, mz, mA, mB, dl, mC, mD, aK, hu int32
	var hv, aL, bY, aB, aM, aN, aO, aP, mE, dm, co, dn, mF, eK, eL, mG int32
	var mH, hw, hx, cp, do, dp, mI, hy, mJ, mK, eM, mL, eN, hz, bZ, eO int32
	var mM, dq, mN, hA, mO, mP, b0, mQ, eP, hB, eQ, eR, mR, hC, mS, mT int32
	var aQ, mU, hD, eS, mV, mW, dr, eT, mX, hE, hF, mY, mZ, hG, b1, hH int32
	var hI, hJ, m0, eU, hK, Q, al, hL, bd, aC, cq, U, cr, be, V, W int32
	var m1, ds, m2, dt, m3, eV, eW, m4, m5, hM, hN, cs, du, dv, m6, hO int32
	var m7, m8, eX, m9, hP, b2, eY, eZ, na, dw, nb, hQ, nc, nd, b3, ne int32
	var e0, hR, e1, e2, nf, hS, ng, nh, aR, ni, hT, e3, nj, nk, dx, e4 int32
	var nl, hU, hV, nm, nn, hW, hX, ct, hY, hZ, no, h0, h1, h2, h3, h4 int32
	var h5, h6, Y, h7, np, h8, nq, h9, am, nr, ns, ia, b4, nt, ib, ic int32
	var nu, nv, id, nw, ie, dy, aH, bf, nx, ny, dz, nz, ig, nA, nB, b5 int32
	var nC, e5, ih, cu, e6, nD, e7, ii, dA, dB, nE, ij, nF, nG, b6, nH int32
	var e8, ac, dC, af, as, ag, nI, dD, nJ, ik, e9, nK, dE, nL, nM, nN int32
	var il, nO, dF, nP, nQ, nR, fa, nS, dG, nT, im, nU, nV, bg, nW, fb int32
	var dH, bh, nX, cv, nY, in, nZ, n0, fc, n1, fd, fe, n2, io, n3, n4 int32
	var ip, iq, aS, n5, ff, ir, dI, cw, n6, is, n7, n8, n9, oa, ob, oc int32
	var fg, od, it, iu, oe, of, cx, og, fh, iv, iw, ix, aT, aU, aV, aW int32
	var aX, bi, aY, aZ, a0, a1, a2, oh, at, bj, bk, bl, bm, bn, bo, bp int32
	var dJ, bq, au, ae, dK, fi, dL, br, bs, av, aw, a3, bt, bu, bv, bw int32
	var oi, dM, oj, iy, ok, ol, b7, om, fj, iz, fk, fl, cy, on, iA, oo int32
	var op, b8, oq, fm, fn, cz, or, iB, os, ot, b9, ou, fo, fp, ov, iC int32
	var iD, ow, ox, cA, oy, fq, iE, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, oz int32
	var iF, ax, dN, ca, bx, by, bz, aD, bA, cb, bB, Z, cc, aE, fP, a4 int32
	var bC, bD, ay, az, bE, fQ, bF, bG, bH, oA, dO, dP, iG, iH, cB, cC int32
	var oB, dQ, oC, iI, iJ, iK, fR, fS, iL, oD, oE, iM, iN, iO, iP, iQ int32
	var fT, fU, fV, fW, oF, iR, oG, oH, cD, oI, iS, iT, iU, fX, fY, fZ int32
	var oJ, dR, oK, iV, oL, oM, cd, oN, f0, f1, iW, a5, f2, f3, oO, iX int32
	var oP, oQ, a6, oR, iY, f4, oS, oT, f5, iZ, oU, i0, i1, oV, oW, dS int32
	var oX, i2, dT, oY, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, oZ, o0, o1, o2 int32
	var o3, o4, S, o5, o6, o7 int32
	_, _ = jR, lt
	ad = 0
	i3 = m.G1
	if i3 == 2 {
		goto s
	}
	dU = l0
	ce = l1
	cf = l2
	dV = l3
	dW = l4
	dX = l5
	cE = l6
	cF = l7
	dY = ad
	f6 = ad
	f7 = ad
	f8 = ad
	dZ = ad
	f9 = ad
	d0 = ad
	ga = ad
	d1 = ad
	d2 = ad
	d3 = ad
	d4 = ad
	d5 = ad
	d6 = ad
	d7 = ad
t:
	jv = m.G1
	if jv == 2 {
		goto u
	}
	d8 = ad
v:
	jC = m.G1
	if jC == 0 {
		goto w
	}
	bI = f6
	aI = f7
	ea = f8
	cg = f9
	ch = ga
x:
	jG = m.G1
	gc = 0
	if base.B2i32(jG == gc)|base.B2i32(d8 == gc) != 0 {
		goto y
	}
	gg = d1
z:
	j1 = m.G1
	if j1 == 0 {
		goto A
	}
	ee = ce
	gj = d2
	gk = d4
B:
	j3 = m.G1
	if j3 == 0 {
		goto C
	}
	gl = ee
	gm = bI
	gn = ea
	gp = dZ
	gq = d0
	gr = d7
D:
	e = dU
	aa = gl
	l = cf
	i = dV
	k = dW
	n = dX
	j = cE
	h = cF
	gs = dY
	T = gm
	c = aI
	d = gn
	P = gp
	gt = cg
	X = gq
	O = d8
	ci = ch
	f = gg
	g = gj
	gu = d3
	an = gk
	bJ = d5
	gv = d6
	o = gr
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = m.G1
	if j4 == 0 {
		goto F
	}
	aq = gs
	bK = gt
	aA = gu
	aF = gv
G:
	j6 = m.G1
	if j6 == 0 {
		goto H
	}
I:
	j7 = m.G1
	if j7 == 0 {
		goto J
	}
	cL = bK
	cM = ci
K:
	j9 = m.G1
	if j9 == 0 {
		goto L
	}
	aG = cL
	ei = cM
	ej = an
	ab = bJ
	a7 = aF
M:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(O == 1) != 0 {
		goto N
	}
	ah = ej
O:
	kH = m.G1
	if kH != 0 {
		goto P
	}
	cS = base.B2i32(uint32(aG) <= uint32(aa))
Q:
	kI = m.G1
	if kI == 0 {
		goto R
	}
	gN = aa
S:
	bL = gN
	gO = aq
	gP = cS
	a8 = aA
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = m.G1
	if kJ == 0 {
		goto U
	}
	a9 = gO
	cT = gP
V:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(O == 2) != 0 {
		goto W
	}
	ek = cT
X:
	kP = m.G1
	if kP == 0 {
		goto Y
	}
	cU = ek
Z:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(O == 3) != 0 {
		goto aa
	}
	el = cU
ab:
	kU = m.G1
	if kU == 0 {
		goto ac
	}
	cV = el
ad:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(O == 4) != 0 {
		goto ae
	}
	em = cV
af:
	kY = m.G1
	if kY == 0 {
		goto ag
	}
	gS = bL
	gT = a8
ah:
	kZ = m.G1
	if kZ != 0 {
		goto ai
	}
	gU = aG
aj:
	cW = gU
	gV = a9
	ai = em
	eo = gT
ak:
	k0 = m.G1
	if k0 == 0 {
		goto al
	}
	eq = gV
	cX = aG
am:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(O == 5) != 0 {
		goto an
	}
	ar = eq
ao:
	lI = m.G1
	if lI == 0 {
		goto ap
	}
	ao = cW
	c3 = cX
	c4 = eo
	aj = ah
	ap = a7
aq:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(O == 6) != 0 {
		goto ar
	}
as:
	lN = m.G1
	if lN == 0 {
		goto at
	}
	ak = c4
au:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(O == 7) != 0 {
		goto av
	}
aw:
	lQ = m.G1
	if lQ != 0 {
		goto ax
	}
	c5 = base.B2i32(P == 0)
ay:
	lR = m.G1
	if lR == 0 {
		goto az
	}
	c6 = c5
aA:
	lS = m.G1
	if lS == 0 {
		goto aB
	}
	ey = ar
	cm = c6
	c7 = X
aC:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(O == 8) != 0 {
		goto aD
	}
	ez = ey
aE:
	lY = m.G1
	if lY == 0 {
		bN = ez
		hn = cm
		eH = c7
		goto aF
	}
	eA = ez
	hf = cm
	eB = c7
aG:
	lZ = m.G1
	if lZ == 0 {
		goto aH
	}
	c8 = hf
aI:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(O == 9) != 0 {
		goto aJ
	}
	bM = eA
aK:
	mb = m.G1
	if mb == 0 {
		goto aL
	}
	eD = c8
	eE = eB
aM:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(O == 10) != 0 {
		goto aN
	}
	aJ = bM
aO:
	mf = m.G1
	if mf == 0 {
		goto aP
	}
	c9 = eD
	eG = eE
aQ:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(O == 11) != 0 {
		goto aR
	}
	hm = aJ
aS:
	bN = hm
	hn = c9
	eH = eG
aF:
	ml = m.G1
	if ml == 0 {
		goto aT
	}
	da = bN
	hp = hn
	bb = eH
aU:
	mm = m.G1
	if mm == 0 {
		goto aV
	}
	db = hp
aW:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(O == 12) != 0 {
		goto aX
	}
	bO = da
aY:
	mr = m.G1
	if mr == 0 {
		goto aZ
	}
	bP = ao
	bc = bO
	bQ = db
	bR = bb
	bS = ai
	bT = ak
	bU = aj
	bV = ab
	bW = ap
c:
	ms = m.G1
	if ms != 0 {
		goto a0
	}
	cn = c + 224
a1:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(O == 13) != 0 {
		goto a2
	}
a3:
	mv = m.G1
	if mv == 0 {
		aK = bP
		hu = bc
		hv = cn
		aL = bQ
		bY = bR
		aB = bS
		aM = bT
		aN = bU
		aO = bV
		aP = bW
		goto a4
	}
	dc = bP
	bX = bc
	hs = cn
	dd = bQ
	de = bR
	ht = bS
	df = bT
	dg = bU
	dh = bV
	di = bW
a5:
	mw = m.G1
	if mw == 0 {
		goto a6
	}
	dj = hs
	dk = ht
a7:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(O == 14) != 0 {
		goto a8
	}
a9:
	mA = m.G1
	if mA == 0 {
		goto ba
	}
	dl = dj
bb:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(O == 15) != 0 {
		goto bc
	}
bd:
	aK = dc
	hu = bX
	hv = dl
	aL = dd
	bY = de
	aB = dk
	aM = df
	aN = dg
	aO = dh
	aP = di
a4:
	mE = m.G1
	if mE == 0 {
		goto be
	}
	co = hu
	dn = hv
bf:
	mF = m.G1
	if mF == 0 {
		goto bg
	}
	cp = dn
	do = P
	dp = bY
bh:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(O == 16) != 0 {
		goto bi
	}
	eM = co
bj:
	mL = m.G1
	if mL == 0 {
		b1 = eM
		hH = cp
		hI = do
		hJ = dp
		goto bk
	}
	eN = eM
	hz = cp
	bZ = do
	eO = dp
bl:
	mM = m.G1
	if mM == 0 {
		goto bm
	}
	dq = hz
bn:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(O == 17) != 0 {
		goto bo
	}
	b0 = eN
bp:
	mQ = m.G1
	if mQ == 0 {
		goto bq
	}
	eQ = dq
	eR = eO
br:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(O == 18) != 0 {
		goto bs
	}
	aQ = b0
bt:
	mU = m.G1
	if mU == 0 {
		goto bu
	}
	dr = eQ
	eT = eR
bv:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(O == 19) != 0 {
		goto bw
	}
	hG = aQ
bx:
	b1 = hG
	hH = dr
	hI = bZ
	hJ = eT
bk:
	m0 = m.G1
	if m0 == 0 {
		goto by
	}
	Q = aK
	al = b1
	hL = hH
	bd = hI
	aC = aL
	cq = hJ
	U = aB
	cr = aM
	be = aN
	V = aO
	W = aP
bz:
	m1 = m.G1
	if m1 != 0 {
		goto bA
	}
	ds = base.B2i32(bd == 0)
bB:
	m2 = m.G1
	if m2 == 0 {
		goto bC
	}
	dt = ds
bD:
	m3 = m.G1
	if m3 == 0 {
		goto bE
	}
	cs = dt
	du = cq
	dv = cr
bF:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(O == 20) != 0 {
		goto bG
	}
	eX = bd
bH:
	m9 = m.G1
	if m9 == 0 {
		hX = cs
		ct = eX
		hY = du
		hZ = dv
		goto bI
	}
	hP = cs
	b2 = eX
	eY = du
	eZ = dv
bJ:
	na = m.G1
	if na == 0 {
		goto bK
	}
	dw = hP
bL:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(O == 21) != 0 {
		goto bM
	}
	b3 = eY
bN:
	ne = m.G1
	if ne == 0 {
		goto bO
	}
	e1 = dw
	e2 = eZ
bP:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(O == 22) != 0 {
		goto bQ
	}
	aR = b3
bR:
	ni = m.G1
	if ni == 0 {
		goto bS
	}
	dx = e1
	e4 = e2
bT:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(O == 23) != 0 {
		goto bU
	}
	hW = b2
bV:
	hX = dx
	ct = hW
	hY = aR
	hZ = e4
bI:
	no = m.G1
	if no == 0 {
		goto bW
	}
	h3 = hX
	h4 = hY
bX:
	h5 = h3
	h6 = ct
	Y = h4
	h7 = hZ
bY:
	np = m.G1
	if np == 0 {
		goto bZ
	}
	h9 = h5
	am = h6
b0:
	nr = m.G1
	if nr == 0 {
		goto b1
	}
	dy = h9
	aH = h7
	bf = be
b2:
	nx = m.G1
	if nx == 0 {
		goto b3
	}
	dz = dy
b4:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(O == 24) != 0 {
		goto b5
	}
	b5 = al
b6:
	nC = m.G1
	if nC == 0 {
		goto b7
	}
	cu = b5
	e6 = dz
g:
	nD = m.G1
	if nD == 0 {
		goto b8
	}
	dA = e6
	dB = aC
b9:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(O == 25) != 0 {
		goto ca
	}
	b6 = cu
cb:
	nH = m.G1
	if nH == 0 {
		goto cc
	}
	ac = b6
	dC = dA
	af = dB
	as = aH
	ag = bf
d:
	nI = m.G1
	if nI != 0 {
		goto cd
	}
	dD = base.B2i32(n == 0)
ce:
	nJ = m.G1
	if nJ == 0 {
		goto cf
	}
	e9 = dD
cg:
	nK = m.G1
	if nK == 0 {
		goto ch
	}
	dE = e9
ci:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(O == 26) != 0 {
		goto cj
	}
ck:
	nN = m.G1
	if nN == 0 {
		aT = Q
		aU = ac
		aV = dE
		aW = am
		aX = af
		bi = Y
		aY = U
		aZ = as
		a0 = ag
		a1 = V
		a2 = W
		goto b
	}
	il = dE
cl:
	nO = m.G1
	if nO != 0 {
		goto cm
	}
	dF = 0
cn:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(O == 27) != 0 {
		goto co
	}
cp:
	nR = m.G1
	if nR == 0 {
		aT = Q
		aU = ac
		aV = dF
		aW = am
		aX = af
		bi = Y
		aY = U
		aZ = as
		a0 = ag
		a1 = V
		a2 = W
		goto b
	}
	fa = dF
h:
	nS = m.G1
	if nS == 0 {
		goto cq
	}
	dG = fa
cr:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(O == 28) != 0 {
		goto cs
	}
	bg = am
ct:
	nW = m.G1
	if nW == 0 {
		goto cu
	}
	dH = dG
	bh = as
cv:
	nX = m.G1
	if nX == 0 {
		goto cw
	}
	cv = dH
cx:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(O == 29) != 0 {
		goto cy
	}
	fc = bg
cz:
	n1 = m.G1
	if n1 == 0 {
		iq = cv
		aS = fc
		goto cA
	}
	fd = cv
	fe = fc
cB:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(O == 30) != 0 {
		goto cC
	}
	ip = fe
cD:
	iq = fd
	aS = ip
cA:
	n5 = m.G1
	if n5 == 0 {
		goto cE
	}
	dI = iq
	cw = Y
cF:
	n6 = m.G1
	if i != 0 {
		goto cG
	}
	is = 1
cH:
	if is != 0 {
		goto cI
	}
cJ:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(O == 32) != 0 {
		goto cK
	}
i:
	oc = m.G1
	if oc != 0 {
		goto cL
	}
	fg = 0
cM:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(O == 33) != 0 {
		goto cN
	}
	cx = ac
cO:
	og = m.G1
	if og == 0 {
		goto cP
	}
	iw = aS
	ix = af
cQ:
	aT = Q
	aU = cx
	aV = fg
	aW = iw
	aX = ix
	bi = cw
	aY = U
	aZ = bh
	a0 = ag
	a1 = V
	a2 = W
b:
	oh = m.G1
	if oh == 0 {
		goto cR
	}
	at = e
	bj = aT
	bk = l
	bl = i
	bm = k
	bn = n
	bo = j
	bp = h
	dJ = aU
	bq = aV
	au = c
	ae = d
	dK = aW
	fi = aX
	dL = bi
	br = O
	bs = aY
	av = f
	aw = g
	a3 = aZ
	bt = a0
	bu = a1
	bv = a2
	bw = o
j:
	oi = m.G1
	if oi == 0 {
		goto cS
	}
	dM = fi
cT:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(br == 34) != 0 {
		goto cU
	}
	b7 = dJ
cV:
	om = m.G1
	if om == 0 {
		goto cW
	}
	fk = dK
	fl = dM
	cy = dL
cX:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(br == 35) != 0 {
		goto cY
	}
	b8 = b7
cZ:
	oq = m.G1
	if oq == 0 {
		goto c0
	}
	fn = fk
	cz = fl
c1:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(br == 36) != 0 {
		goto c2
	}
	b9 = b8
c3:
	ou = m.G1
	if ou == 0 {
		goto c4
	}
	fp = fn
c5:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(br == 37) != 0 {
		goto c6
	}
	cA = b9
c7:
	oy = m.G1
	if oy == 0 {
		goto c8
	}
	iE = fp
c9:
	fr = at
	fs = bj
	ft = bk
	fu = bl
	fv = bm
	fw = bn
	fx = bo
	fy = bp
	fz = cA
	fA = bq
	fB = au
	fC = ae
	fD = iE
	fE = cz
	fF = cy
	fG = br
	fH = bs
	fI = av
	fJ = aw
	fK = a3
	fL = bt
	fM = bu
	fN = bv
	fO = bw
k:
	oz = m.G1
	if oz != 0 {
		goto da
	}
	iF = 0
db:
	ax = fr
	dN = fs
	ca = ft
	bx = fu
	by = fv
	bz = fw
	aD = fx
	bA = fy
	cb = fz
	bB = fA
	Z = fB
	cc = fC
	aE = iF
	fP = fE
	a4 = fF
	bC = fG
	bD = fH
	ay = fI
	az = fJ
	bE = fK
	fQ = fL
	bF = fM
	bG = fN
	bH = fO
l:
	oA = m.G1
	if oA == 0 {
		goto dc
	}
	iH = dN
	cB = fP
	cC = fQ
dd:
	oB = m.G1
	if oB == 0 {
		goto de
	}
	dQ = iH
df:
	oC = m.G1
	if oC == 0 {
		goto dg
	}
	fT = dQ
	fU = ca
	fV = cb
	fW = cc
dh:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(bC == 38) != 0 {
		goto di
	}
	cD = fT
dj:
	oI = m.G1
	if oI == 0 {
		goto dk
	}
	iU = cD
	fX = fU
	fY = fV
	fZ = fW
dl:
	oJ = m.G1
	if oJ == 0 {
		goto dm
	}
	dR = iU
dn:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(bC == 39) != 0 {
		goto do
	}
	cd = fZ
dp:
	oN = m.G1
	if oN == 0 {
		goto dq
	}
	a5 = dR
	f2 = fX
	f3 = fY
dr:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(bC == 40) != 0 {
		goto ds
	}
	a6 = cd
dt:
	oR = m.G1
	if oR == 0 {
		goto du
	}
	f5 = f2
	iZ = f3
dv:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(bC == 41) != 0 {
		goto dw
	}
	dS = a6
dx:
	oX = m.G1
	if oX == 0 {
		goto dy
	}
dz:
	dT = Z
e:
	oY = m.G1
	if oY == 0 {
		goto dA
	}
dB:
	m.StepsLeft = b
	return
s:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 92
	i7 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(R)))
	i9 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(R)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(R)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(R)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(R)+24))
	je = *(*int32)(unsafe.Add(a, uint32(R)+28))
	jf = *(*int32)(unsafe.Add(a, uint32(R)+32))
	jg = *(*int32)(unsafe.Add(a, uint32(R)+36))
	jh = *(*int32)(unsafe.Add(a, uint32(R)+40))
	ji = *(*int32)(unsafe.Add(a, uint32(R)+44))
	jj = *(*int32)(unsafe.Add(a, uint32(R)+48))
	jk = *(*int32)(unsafe.Add(a, uint32(R)+52))
	jl = *(*int32)(unsafe.Add(a, uint32(R)+56))
	jm = *(*int32)(unsafe.Add(a, uint32(R)+60))
	jn = *(*int32)(unsafe.Add(a, uint32(R)+64))
	jo = *(*int32)(unsafe.Add(a, uint32(R)+68))
	jp = *(*int32)(unsafe.Add(a, uint32(R)+72))
	jq = *(*int32)(unsafe.Add(a, uint32(R)+76))
	jr = *(*int32)(unsafe.Add(a, uint32(R)+80))
	js = *(*int32)(unsafe.Add(a, uint32(R)+84))
	jt = *(*int32)(unsafe.Add(a, uint32(R)+88))
	ju = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dU = i8
	ce = ju
	cf = i9
	dV = ja
	dW = jb
	dX = jc
	cE = jd
	cF = je
	dY = jf
	f6 = jg
	f7 = jh
	f8 = ji
	dZ = jj
	f9 = jk
	d0 = jl
	ga = jo
	d1 = jm
	d2 = jn
	d3 = jp
	d4 = jq
	d5 = jr
	d6 = js
	d7 = jt
	goto t
a:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = N
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(S))) = p
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(S)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(S)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = L
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 92
	m.StepsLeft = b
	return
u:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	d8 = jB
	goto v
w:
	jD = m.G0
	gb = jD - 240
	m.G0 = gb
	d9 = *(*int32)(unsafe.Add(a, uint32(cF+44)))
	jE = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	jF = *(*int32)(unsafe.Add(a, uint32(d9+364)))
	bI = d9 + 332
	aI = gb
	ea = d9
	cg = jE
	ch = jF
	goto x
y:
	jH = m.G1
	if jH == 2 {
		goto dC
	}
	gd = 0
dD:
	jO = m.G1
	if jO == 0 {
		goto dE
	}
dF:
	jS = m.G1
	gf = 0
	if base.B2i32(jS == gf)|base.B2i32(gd == gf) != 0 {
		goto dG
	}
dH:
	jU = m.G1
	if jU == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j0 = m.G1
	if j0 == 1 {
		p = dU
		q = ce
		r = cf
		s = dV
		t = dW
		u = dX
		v = cE
		w = cF
		x = dY
		y = bI
		z = aI
		A = ea
		B = dZ
		C = cg
		D = d0
		E = ch
		F = d1
		G = d2
		H = d3
		I = d4
		J = d5
		K = d6
		L = d7
		N = 0
		goto a
	}
	gg = ed
	goto z
dJ:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = 0
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 4
	ed = 0
	goto f
dC:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 4
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	gd = jN
	goto dD
dE:
	ge = *(*int32)(unsafe.Add(a, uint32(bI)))
	if !(uint32(ge) <= uint32(cg)) {
		goto dF
	}
	cG = cg - ge
	jP = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	cH = 0
	eb = jP - 1
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(uint32(eb-cH)>>1) + cH
	cJ = *(*int32)(unsafe.Add(a, uint32(jQ+cI<<2)))
	if cJ == cG {
		goto dL
	}
	jR = base.B2i32(uint32(cJ) < uint32(cG))
	if uint32(cJ) < uint32(cG) {
		goto dM
	}
	cK = cH
dN:
	if uint32(cJ) < uint32(cG) {
		goto dO
	}
	ec = cI - 1
dP:
	if uint32(cK) <= uint32(ec) {
		cH = cK
		eb = ec
		goto dK
	}
	ed = cK + ch - 1
	goto f
dL:
	ed = ch + cI
	goto f
dM:
	cK = cI + 1
	goto dN
dO:
	ec = eb
	goto dP
dG:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 63, 16841497)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		goto dJ
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	j2 = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+232)) = gh
	*(*int64)(unsafe.Add(a, uint32(aI)+224)) = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+236)) = aI + 224
	gi = *(*int32)(unsafe.Add(a, uint32(cf)))
	ee = base.B2i32(gi == gh)
	gj = j2
	gk = gi
	goto B
C:
	if ee != 0 {
		dT = aI
		goto e
	}
	ef = 0
	gl = ef
	gm = ef
	gn = cE + 12
	gp = ef
	gq = 1
	gr = cf + 8
	goto D
F:
	gw = aa << 2
	gx = *(*int32)(unsafe.Add(a, uint32(o)))
	gy = *(*int32)(unsafe.Add(a, uint32(gw+gx)))
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(gy))))
	aq = gy
	bK = j5 - 8
	aA = gw
	aF = gx
	goto G
H:
	switch bK {
	case 0:
	case 1:
		Q = aa
		al = aq
		hL = T
		bd = P
		aC = bK
		cq = X
		U = ci
		cr = aA
		be = an
		V = bJ
		W = aF
		goto bz
	default:
		ax = e
		dN = aa
		ca = l
		bx = i
		by = k
		bz = n
		aD = j
		bA = h
		cb = aq
		bB = T
		Z = c
		cc = d
		aE = P
		fP = bK
		a4 = X
		bC = O
		bD = ci
		ay = f
		az = g
		bE = aA
		fQ = an
		bF = bJ
		bG = aF
		bH = o
		goto l
	}
	goto I
J:
	if i != 0 {
		dc = aa
		bX = aq
		hs = T
		dd = bK
		de = X
		ht = ci
		df = aA
		dg = an
		dh = bJ
		di = aF
		goto a5
	}
	gz = 2
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+gz))))
	gA = 0
	cL = base.B2i32(j8&gz == gA)
	cM = gA
	goto K
L:
	if cL != 0 {
		bP = aa
		bc = aq
		bQ = cL
		bR = X
		bS = cM
		bT = aA
		bU = an
		bV = bJ
		bW = aF
		goto c
	}
	gB = 0
	eg = X & base.B2i32(P == gB)
	gC = T ^ 1
	if gC&base.B2i32(uint32(aa+2048) < uint32(an)) == gB {
		goto dQ
	}
dR:
	cj = 1
	gD = aa + cj
	if uint32(an) <= uint32(gD) {
		cP = gD
		ck = cj
		cQ = aF
		goto m
	}
	cN = cj
	cO = aF + aa<<2 + 4
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cO)))
	gE = 2
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(kb+gE))))
	if kc&gE == 0 {
		goto dT
	}
	gF = cO + 4
	gG = cN + 1
	if gG+(aa-an) != 0 {
		cN = gG
		cO = gF
		goto dS
	}
	cP = an
	ck = an - aa
	cQ = gF
m:
	eh = (eg ^ -1) & base.B2i32(uint32(ck) < 2048)
	if eh != 0 {
		bP = aa
		bc = aq
		bQ = cP
		bR = X
		bS = cj
		bT = aA
		bU = eh
		bV = ck
		bW = cQ
		goto c
	}
	aG = cP
	ei = cj
	ej = eh
	ab = ck
	a7 = cQ
	goto M
dQ:
	ka = base.B2i32(eg == 0)
	if eg == 0 {
		bP = aa
		bc = aq
		bQ = ka
		bR = X
		bS = cM
		bT = aA
		bU = an
		bV = gC
		bW = aF
		goto c
	}
	goto dR
dT:
	cP = aa + cN
	ck = cN
	cQ = cO
	goto m
N:
	ke = m.G1
	if ke == 2 {
		goto dU
	}
	cR = ab
dV:
	kl = m.G1
	km = m.G1
	if km == 2 {
		goto dW
	}
	gH = 0
dX:
	if base.B2i32(kl == 0)|base.B2i32(gH == 0) != 0 {
		goto dY
	}
	gJ = cR
dZ:
	kv = m.G1
	if kv == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gM = 1
	kG = m.G1
	if kG == gM {
		p = e
		q = aa
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = aq
		y = T
		z = c
		A = d
		B = P
		C = aG
		D = X
		E = ei
		F = f
		G = g
		H = aA
		I = ej
		J = ab
		K = a7
		L = o
		N = gM
		goto a
	}
	ah = gL
	goto O
dU:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	cR = kk
	goto dV
d1:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = gI
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	gK = 4
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + gK
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = cR
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + gK
	gL = 0
	goto n
dW:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	gH = ks
	goto dX
dY:
	gI = 0
	m.StepsLeft = b - 1
	kt = Fn169(m, gI, cR)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto d1
	}
	gJ = kt
	goto dZ
d0:
	gL = gJ
	goto n
P:
	cS = ei
	goto Q
R:
	if cS != 0 {
		cW = aa
		gV = aq
		ai = cS
		eo = aA
		goto ak
	}
	gN = aG - aa
	goto S
U:
	kK = *(*int32)(unsafe.Add(a, uint32(o)))
	gQ = *(*int32)(unsafe.Add(a, uint32(kK+a8)))
	kL = *(*int32)(unsafe.Add(a, uint32(gQ+16)))
	a9 = gQ
	cT = kL
	goto V
W:
	m.StepsLeft = b - 1
	kN = Fn2295(m, e, cT, h)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		p = e
		q = bL
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = a9
		y = T
		z = c
		A = d
		B = P
		C = aG
		D = X
		E = cT
		F = f
		G = g
		H = a8
		I = ah
		J = ab
		K = a7
		L = o
		N = 2
		goto a
	}
	ek = kN
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = ek
	kQ = *(*int32)(unsafe.Add(a, uint32(a9+20)))
	cU = kQ
	goto Z
aa:
	m.StepsLeft = b - 1
	kS = Fn2295(m, e, cU, h)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		p = e
		q = bL
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = a9
		y = T
		z = c
		A = d
		B = P
		C = aG
		D = X
		E = cU
		F = f
		G = g
		H = a8
		I = ah
		J = ab
		K = a7
		L = o
		N = 3
		goto a
	}
	el = kS
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = el
	cV = c + 216
	goto ad
ae:
	m.StepsLeft = b - 1
	kW = Fn185(m, ah, cV, 2)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		p = e
		q = bL
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = a9
		y = T
		z = c
		A = d
		B = P
		C = aG
		D = X
		E = cV
		F = f
		G = g
		H = a8
		I = ah
		J = ab
		K = a7
		L = o
		N = 4
		goto a
	}
	em = kW
	goto af
ag:
	gR = a8 + 4
	en = bL - 1
	if en != 0 {
		bL = en
		gO = a9
		gP = em
		a8 = gR
		goto T
	}
	gS = en
	gT = gR
	goto ah
ai:
	gU = gS
	goto aj
al:
	gW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gW&8192 != 0 {
		goto d2
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	ep = k1
d3:
	k2 = base.I32_div_s(ep, int32(2))
	eq = ep
	cX = k2
	goto am
d2:
	ep = int32(uint32(gW)>>15) & 127
	goto d3
an:
	cY = 0
	k4 = m.G1
	if k4 == 2 {
		goto d4
	}
	cl = cX
	gX = cY
	gY = cY
	gZ = cY
d5:
	ld = m.G1
	if ld == 2 {
		goto d6
	}
	er = cY
d7:
	lk = m.G1
	if lk == 0 {
		goto d8
	}
	c0 = gX
	c1 = gY
	es = gZ
d9:
	ln = m.G1
	g1 = 0
	if base.B2i32(ln == g1)|base.B2i32(er == g1) != 0 {
		goto ea
	}
	ba = c0
eb:
	lq = m.G1
	if lq == 0 {
		goto ec
	}
	et = c1
ed:
	lr = m.G1
	if lr == 0 {
		goto ee
	}
	eu = et
ef:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(er == 1) != 0 {
		goto eg
	}
eh:
	lv = m.G1
	if lv == 0 {
		goto ei
	}
o:
	lx = m.G1
	if lx == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lH = m.G1
	if lH == 1 {
		p = e
		q = cW
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = eq
		y = T
		z = c
		A = d
		B = P
		C = cX
		D = X
		E = ai
		F = f
		G = g
		H = eo
		I = ah
		J = ab
		K = a7
		L = o
		N = 5
		goto a
	}
	ar = g6
	goto ao
d4:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 16
	k8 = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	la = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	cl = k9
	gX = lc
	gY = la
	gZ = lb
	goto d5
q:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = g5
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = cl
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = g3
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = g4
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = es
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 16
	g6 = 0
	goto p
d6:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	er = lj
	goto d7
d8:
	ll = *(*int32)(unsafe.Add(a, _consts[58]))
	if 4 < uint32(cl) {
		goto ek
	}
	g0 = 48
el:
	lm = *(*int32)(unsafe.Add(a, _consts[0]))
	c0 = lm
	c1 = ll
	es = g0
	goto d9
ek:
	g0 = 44
	goto el
ea:
	m.StepsLeft = b - 1
	lo = Fn1440(m, c0, c1, 8, es)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		g3 = c0
		g4 = c1
		g5 = 0
		goto q
	}
	ba = lo
	goto eb
ec:
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = 2
	et = base.B2i32(uint32(cl) < 5)
	goto ed
ee:
	if et != 0 {
		goto o
	}
	eu = ba + 12
	goto ef
eg:
	m.StepsLeft = b - 1
	lt = Fn3934(m, eu, 17111240, cl)
	a = m.M
	b = m.StepsLeft
	g2 = 1
	lu = m.G1
	if lu == g2 {
		g3 = ba
		g4 = eu
		g5 = g2
		goto q
	}
	goto eh
ei:
	lw = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = lw | 32768
	goto o
ej:
	g6 = ba
	goto p
ap:
	ev = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ev&8192 != 0 {
		goto em
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	g8 = ah + 8
	lK = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = g8
	ha = lJ
	hb = lK
en:
	ao = cW - 1
	c3 = g9
	c4 = ha
	aj = hb
	ap = ev
	goto aq
em:
	g7 = int32(uint32(ev) >> 15)
	g9 = g7
	ha = ah + 8
	hb = g7 & 127
	goto en
ar:
	m.StepsLeft = b - 1
	Fn1686(m, aj, c4, ar)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		p = e
		q = ao
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ar
		y = T
		z = c
		A = d
		B = P
		C = c3
		D = X
		E = ai
		F = f
		G = g
		H = c4
		I = aj
		J = ab
		K = ap
		L = o
		N = 6
		goto a
	}
	goto as
at:
	if ar == 0 {
		goto r
	}
	if ar&3 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ar+4))) = 0
r:
	ak = ar
	goto au
av:
	m.StepsLeft = b - 1
	Fn4765(m, ak)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		p = e
		q = ao
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ar
		y = T
		z = c
		A = d
		B = P
		C = c3
		D = X
		E = ai
		F = f
		G = g
		H = ak
		I = aj
		J = ab
		K = ap
		L = o
		N = 7
		goto a
	}
	goto aw
ax:
	c5 = c3
	goto ay
az:
	if c5 != 0 {
		da = ar
		hp = c5
		bb = X
		goto aU
	}
	c6 = base.B2i32(X&1 == 0)
	goto aA
aB:
	if c6 != 0 {
		eA = ar
		hf = c6
		eB = X
		goto aG
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if ew != 0 {
		goto eo
	}
	hc = X
ep:
	hd = 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = P<<(uint(hd)%32) | hd
	ey = ew
	cm = c + 112
	c7 = hc
	goto aC
eo:
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ex+4))) = ew
	lT = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(d))) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(lU+8))) = ex
	hc = ex
	goto ep
aD:
	he = 1
	m.StepsLeft = b - 1
	lW = Fn2247(m, e, f, g, 37, he, cm)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == he {
		p = e
		q = ao
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ey
		y = T
		z = c
		A = d
		B = P
		C = cm
		D = c7
		E = ai
		F = f
		G = g
		H = ak
		I = aj
		J = ab
		K = ap
		L = o
		N = 8
		goto a
	}
	ez = lW
	goto aE
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 3
	c8 = c + 128
	goto aI
aJ:
	hg = 1
	m.StepsLeft = b - 1
	l9 = Fn2247(m, e, f, g, 20, hg, c8)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == hg {
		p = e
		q = ao
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = eA
		y = T
		z = c
		A = d
		B = P
		C = c8
		D = eB
		E = ai
		F = f
		G = g
		H = ak
		I = aj
		J = ab
		K = ap
		L = o
		N = 9
		goto a
	}
	bM = l9
	goto aK
aL:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bM+8))) = eC
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	hh = eC + 4
	*(*int32)(unsafe.Add(a, uint32(hh))) = bM
	eD = hh
	eE = eC
	goto aM
aN:
	hi = 0
	m.StepsLeft = b - 1
	md = Fn2244(m, e, f, g, 42, hi, hi)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		p = e
		q = ao
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = bM
		y = T
		z = c
		A = d
		B = P
		C = eD
		D = eE
		E = ai
		F = f
		G = g
		H = ak
		I = aj
		J = ab
		K = ap
		L = o
		N = 10
		goto a
	}
	aJ = md
	goto aO
aP:
	hj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(hj+4))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ+8))) = hj
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	eF = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if eF != 0 {
		goto eq
	}
er:
	c9 = P<<1 + 3
	eG = eF
	goto aQ
eq:
	*(*int32)(unsafe.Add(a, uint32(aJ+4))) = eF
	mg = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(d))) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(mh+8))) = aJ
	goto er
aR:
	hk = 0
	hl = 1
	m.StepsLeft = b - 1
	mj = Fn2281(m, e, f, g, 166, c9, hk, hl, hk)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == hl {
		p = e
		q = ao
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = aJ
		y = T
		z = c
		A = d
		B = P
		C = c9
		D = eG
		E = ai
		F = f
		G = g
		H = ak
		I = aj
		J = ab
		K = ap
		L = o
		N = 11
		goto a
	}
	hm = mj
	goto aS
aT:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(eI+4))) = bN
	*(*int32)(unsafe.Add(a, uint32(bN+8))) = eI
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 0
	ho = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ho
	at = e
	bj = ao
	bk = l
	bl = i
	bm = k
	bn = n
	bo = j
	bp = h
	dJ = bN
	bq = T
	au = c
	ae = d
	dK = eI
	fi = ho
	dL = eH
	br = O
	bs = ai
	av = f
	aw = g
	a3 = ak
	bt = aj
	bu = ab
	bv = ap
	bw = o
	goto j
aV:
	mn = base.B2i32(bb&1 == 0)
	if bb&1 == 0 {
		at = e
		bj = ao
		bk = l
		bl = i
		bm = k
		bn = n
		bo = j
		bp = h
		dJ = da
		bq = T
		au = c
		ae = d
		dK = P
		fi = mn
		dL = bb
		br = O
		bs = ai
		av = f
		aw = g
		a3 = ak
		bt = aj
		bu = ab
		bv = ap
		bw = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ak
	db = c - -64
	goto aW
aX:
	hq = 1
	m.StepsLeft = b - 1
	mp = Fn2247(m, e, f, g, 30, hq, db)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == hq {
		p = e
		q = ao
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = da
		y = T
		z = c
		A = d
		B = P
		C = db
		D = bb
		E = ai
		F = f
		G = g
		H = ak
		I = aj
		J = ab
		K = ap
		L = o
		N = 12
		goto a
	}
	bO = mp
	goto aY
aZ:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bO+8))) = eJ
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	hr = eJ + 4
	*(*int32)(unsafe.Add(a, uint32(hr))) = bO
	aT = ao
	aU = bO
	aV = T
	aW = eJ
	aX = hr
	bi = bb
	aY = ai
	aZ = ak
	a0 = aj
	a1 = ab
	a2 = ap
	goto b
a0:
	cn = T
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2271(m, e, bc, cn, 0, h)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		p = e
		q = bP
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = bc
		y = cn
		z = c
		A = d
		B = P
		C = bQ
		D = bR
		E = bS
		F = f
		G = g
		H = bT
		I = bU
		J = bV
		K = bW
		L = o
		N = 13
		goto a
	}
	goto a3
a6:
	mx = *(*int32)(unsafe.Add(a, uint32(bX+16)))
	dj = mx
	dk = 0
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn2410(m, e, dj, i, k, j, h, 0)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		p = e
		q = dc
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = bX
		y = dj
		z = c
		A = d
		B = P
		C = dd
		D = de
		E = dk
		F = f
		G = g
		H = df
		I = dg
		J = dh
		K = di
		L = o
		N = 14
		goto a
	}
	goto a9
ba:
	mB = *(*int32)(unsafe.Add(a, uint32(bX+20)))
	dl = mB
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn2410(m, e, dl, i, k, j, h, 0)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		p = e
		q = dc
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = bX
		y = dl
		z = c
		A = d
		B = P
		C = dd
		D = de
		E = dk
		F = f
		G = g
		H = df
		I = dg
		J = dh
		K = di
		L = o
		N = 15
		goto a
	}
	goto bd
be:
	dm = P + 2
	if !(dm < 256) {
		co = dm
		dn = base.B2i32(bY&1 == 0)
		goto bf
	}
	ax = e
	dN = aK
	ca = l
	bx = i
	by = k
	bz = n
	aD = j
	bA = h
	cb = dm
	bB = aB
	Z = c
	cc = d
	aE = dm
	fP = aL
	a4 = bY
	bC = O
	bD = aB
	ay = f
	az = g
	bE = aM
	fQ = aN
	bF = aO
	bG = aP
	bH = o
	goto l
bg:
	if dn != 0 {
		eN = co
		hz = dn
		bZ = P
		eO = bY
		goto bl
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if eK != 0 {
		goto es
	}
	hw = bY
et:
	hx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = co<<(uint(hx)%32) | hx
	cp = c + 32
	do = eK
	dp = hw
	goto bh
es:
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(eL+4))) = eK
	mG = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(d))) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(mH+8))) = eL
	hw = eL
	goto et
bi:
	hy = 1
	m.StepsLeft = b - 1
	mJ = Fn2247(m, e, f, g, 37, hy, cp)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == hy {
		p = e
		q = aK
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = co
		y = cp
		z = c
		A = d
		B = do
		C = aL
		D = dp
		E = aB
		F = f
		G = g
		H = aM
		I = aN
		J = aO
		K = aP
		L = o
		N = 16
		goto a
	}
	eM = mJ
	goto bj
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 3
	dq = c + 48
	goto bn
bo:
	hA = 1
	m.StepsLeft = b - 1
	mO = Fn2247(m, e, f, g, 20, hA, dq)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == hA {
		p = e
		q = aK
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = eN
		y = dq
		z = c
		A = d
		B = bZ
		C = aL
		D = eO
		E = aB
		F = f
		G = g
		H = aM
		I = aN
		J = aO
		K = aP
		L = o
		N = 17
		goto a
	}
	b0 = mO
	goto bp
bq:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b0+8))) = eP
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	hB = eP + 4
	*(*int32)(unsafe.Add(a, uint32(hB))) = b0
	eQ = hB
	eR = eP
	goto br
bs:
	hC = 0
	m.StepsLeft = b - 1
	mS = Fn2244(m, e, f, g, 42, hC, hC)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		p = e
		q = aK
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = b0
		y = eQ
		z = c
		A = d
		B = bZ
		C = aL
		D = eR
		E = aB
		F = f
		G = g
		H = aM
		I = aN
		J = aO
		K = aP
		L = o
		N = 18
		goto a
	}
	aQ = mS
	goto bt
bu:
	hD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(hD+4))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ+8))) = hD
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	eS = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if eS != 0 {
		goto eu
	}
ev:
	dr = bZ<<1 + 7
	eT = eS
	goto bv
eu:
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = eS
	mV = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(d))) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(mW+8))) = aQ
	goto ev
bw:
	hE = 0
	hF = 1
	m.StepsLeft = b - 1
	mY = Fn2281(m, e, f, g, 166, dr, hE, hF, hE)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == hF {
		p = e
		q = aK
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = aQ
		y = dr
		z = c
		A = d
		B = bZ
		C = aL
		D = eT
		E = aB
		F = f
		G = g
		H = aM
		I = aN
		J = aO
		K = aP
		L = o
		N = 19
		goto a
	}
	hG = mY
	goto bx
by:
	eU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(eU+4))) = b1
	*(*int32)(unsafe.Add(a, uint32(b1+8))) = eU
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = hK
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 224
	fr = e
	fs = aK
	ft = l
	fu = i
	fv = k
	fw = n
	fx = j
	fy = h
	fz = b1
	fA = aB
	fB = c
	fC = d
	fD = eU
	fE = aL
	fF = hK
	fG = O
	fH = aB
	fI = f
	fJ = g
	fK = aM
	fL = aN
	fM = aO
	fN = aP
	fO = o
	goto k
bA:
	ds = hL
	goto bB
bC:
	if ds != 0 {
		h5 = ds
		h6 = bd
		Y = cq
		h7 = cr
		goto bY
	}
	dt = base.B2i32(cq&1 == 0)
	goto bD
bE:
	if dt != 0 {
		hP = dt
		b2 = bd
		eY = cq
		eZ = cr
		goto bJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if eV != 0 {
		goto ew
	}
	hM = cr
ex:
	hN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bd<<(uint(hN)%32) | hN
	cs = c + 192
	du = eV
	dv = hM
	goto bF
ew:
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(eW+4))) = eV
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(d))) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(m5+8))) = eW
	hM = eW
	goto ex
bG:
	hO = 1
	m.StepsLeft = b - 1
	m7 = Fn2247(m, e, f, g, 37, hO, cs)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == hO {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = al
		y = cs
		z = c
		A = d
		B = bd
		C = aC
		D = du
		E = U
		F = f
		G = g
		H = dv
		I = be
		J = V
		K = W
		L = o
		N = 20
		goto a
	}
	eX = m7
	goto bH
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 3
	dw = c + 208
	goto bL
bM:
	hQ = 1
	m.StepsLeft = b - 1
	nc = Fn2247(m, e, f, g, 20, hQ, dw)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == hQ {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = al
		y = dw
		z = c
		A = d
		B = b2
		C = aC
		D = eY
		E = U
		F = f
		G = g
		H = eZ
		I = be
		J = V
		K = W
		L = o
		N = 21
		goto a
	}
	b3 = nc
	goto bN
bO:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b3+8))) = e0
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	hR = e0 + 4
	*(*int32)(unsafe.Add(a, uint32(hR))) = b3
	e1 = hR
	e2 = e0
	goto bP
bQ:
	hS = 0
	m.StepsLeft = b - 1
	ng = Fn2244(m, e, f, g, 42, hS, hS)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = al
		y = e1
		z = c
		A = d
		B = b2
		C = aC
		D = b3
		E = U
		F = f
		G = g
		H = e2
		I = be
		J = V
		K = W
		L = o
		N = 22
		goto a
	}
	aR = ng
	goto bR
bS:
	hT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(hT+4))) = aR
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = hT
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if e3 != 0 {
		goto ey
	}
ez:
	dx = b2<<1 + 3
	e4 = e3
	goto bT
ey:
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = e3
	nj = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(d))) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(nk+8))) = aR
	goto ez
bU:
	hU = 0
	hV = 1
	m.StepsLeft = b - 1
	nm = Fn2281(m, e, f, g, 166, dx, hU, hV, hU)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == hV {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = al
		y = dx
		z = c
		A = d
		B = b2
		C = aC
		D = aR
		E = U
		F = f
		G = g
		H = e4
		I = be
		J = V
		K = W
		L = o
		N = 23
		goto a
	}
	hW = nm
	goto bV
bW:
	h0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h0+4))) = ct
	*(*int32)(unsafe.Add(a, uint32(ct+8))) = h0
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = h1
	h2 = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = h2
	h3 = h2
	h4 = h1
	goto bX
bZ:
	h8 = al + 16
	nq = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = h8
	am = nq
	goto b0
b1:
	if am == 0 {
		goto eA
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if b4 == 65 {
		goto eB
	}
	nv = *(*int32)(unsafe.Add(a, uint32(l)))
	id = Y & base.B2i32(nv-1 == Q)
	nw = base.B2i32(b4 != 108)
	if b4 != 108 {
		ac = al
		dC = nw
		af = aC
		as = id
		ag = b4
		goto d
	}
	ie = id
eC:
	dy = base.B2i32(n == 0)
	aH = ie
	bf = b4
	goto b2
eA:
	ns = *(*int32)(unsafe.Add(a, uint32(l)))
	ia = base.B2i32(ns-1 == Q)
	ac = al
	dC = ia
	af = aC
	as = Y & ia
	ag = be
	goto d
eB:
	nt = *(*int32)(unsafe.Add(a, uint32(l)))
	ib = Y & base.B2i32(nt-1 == Q)
	ic = *(*int32)(unsafe.Add(a, uint32(am+24)))
	nu = base.B2i32(ic == 0)
	if ic == 0 {
		ie = ib
		goto eC
	}
	ac = al
	dC = nu
	af = aC
	as = ib
	ag = b4
	goto d
b3:
	if dy != 0 {
		cu = al
		e6 = dy
		goto g
	}
	ny = base.B2i32(aH == 0)
	if aH == 0 {
		cu = al
		e6 = ny
		goto g
	}
	dz = 0
	goto b4
b5:
	ig = 0
	m.StepsLeft = b - 1
	nA = Fn2244(m, e, f, g, 17, ig, ig)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = al
		y = dz
		z = c
		A = d
		B = am
		C = aC
		D = Y
		E = U
		F = f
		G = g
		H = aH
		I = bf
		J = V
		K = W
		L = o
		N = 24
		goto a
	}
	b5 = nA
	goto b6
b7:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b5+8))) = e5
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	ih = e5 + 4
	*(*int32)(unsafe.Add(a, uint32(ih))) = b5
	aT = Q
	aU = b5
	aV = dz
	aW = e5
	aX = ih
	bi = Y
	aY = U
	aZ = aH
	a0 = bf
	a1 = V
	a2 = W
	goto b
b8:
	e7 = 0
	ii = base.B2i32(Y&1 == e7)
	if Y&1 == e7 {
		aT = Q
		aU = cu
		aV = e7
		aW = am
		aX = ii
		bi = Y
		aY = U
		aZ = aH
		a0 = bf
		a1 = V
		a2 = W
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 1
	dA = c + 176
	dB = ii
	goto b9
ca:
	ij = 1
	m.StepsLeft = b - 1
	nF = Fn2247(m, e, f, g, 37, ij, dA)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == ij {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = cu
		y = dA
		z = c
		A = d
		B = am
		C = dB
		D = Y
		E = U
		F = f
		G = g
		H = aH
		I = bf
		J = V
		K = W
		L = o
		N = 25
		goto a
	}
	b6 = nF
	goto cb
cc:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b6+8))) = e8
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	*(*int32)(unsafe.Add(a, uint32(e8+4))) = b6
	aT = Q
	aU = b6
	aV = 0
	aW = e8
	aX = dB
	bi = Y
	aY = U
	aZ = aH
	a0 = bf
	a1 = V
	a2 = W
	goto b
cd:
	dD = dC
	goto ce
cf:
	if dD != 0 {
		fa = dD
		goto h
	}
	ik = base.B2i32(as == 0)
	if as == 0 {
		fa = ik
		goto h
	}
	e9 = ik
	goto cg
ch:
	if i != 0 {
		il = e9
		goto cl
	}
	dE = 0
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn2271(m, e, ac, j, 0, h)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ac
		y = dE
		z = c
		A = d
		B = am
		C = af
		D = Y
		E = U
		F = f
		G = g
		H = as
		I = ag
		J = V
		K = W
		L = o
		N = 26
		goto a
	}
	goto ck
cm:
	dF = il
	goto cn
co:
	m.StepsLeft = b - 1
	Fn2410(m, e, ac, i, k, j, h, 0)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ac
		y = dF
		z = c
		A = d
		B = am
		C = af
		D = Y
		E = U
		F = f
		G = g
		H = as
		I = ag
		J = V
		K = W
		L = o
		N = 27
		goto a
	}
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 3
	dG = c + 160
	goto cr
cs:
	im = 1
	m.StepsLeft = b - 1
	nU = Fn2247(m, e, f, g, 20, im, dG)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == im {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ac
		y = dG
		z = c
		A = d
		B = am
		C = af
		D = Y
		E = U
		F = f
		G = g
		H = as
		I = ag
		J = V
		K = W
		L = o
		N = 28
		goto a
	}
	bg = nU
	goto ct
cu:
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bg+8))) = fb
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	*(*int32)(unsafe.Add(a, uint32(fb+4))) = bg
	dH = base.B2i32(Y&1 == 0)
	bh = fb
	goto cv
cw:
	if dH != 0 {
		fd = dH
		fe = bg
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 1
	cv = c + 144
	goto cx
cy:
	in = 1
	m.StepsLeft = b - 1
	nZ = Fn2247(m, e, f, g, 37, in, cv)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == in {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ac
		y = cv
		z = c
		A = d
		B = bg
		C = af
		D = Y
		E = U
		F = f
		G = g
		H = bh
		I = ag
		J = V
		K = W
		L = o
		N = 29
		goto a
	}
	fc = nZ
	goto cz
cC:
	io = 0
	m.StepsLeft = b - 1
	n3 = Fn2244(m, e, f, g, 42, io, io)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ac
		y = fd
		z = c
		A = d
		B = fe
		C = af
		D = Y
		E = U
		F = f
		G = g
		H = bh
		I = ag
		J = V
		K = W
		L = o
		N = 30
		goto a
	}
	ip = n3
	goto cD
cE:
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = ff
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	ir = ff + 4
	*(*int32)(unsafe.Add(a, uint32(ir))) = aS
	dI = ir
	cw = ff
	goto cF
cG:
	is = n6
	goto cH
cI:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(O == 31) != 0 {
		goto eD
	}
eE:
	n9 = m.G1
	if n9 == 0 {
		goto i
	}
	goto cJ
eD:
	m.StepsLeft = b - 1
	Fn2271(m, e, ac, j, 0, h)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ac
		y = dI
		z = c
		A = d
		B = aS
		C = af
		D = cw
		E = U
		F = f
		G = g
		H = bh
		I = ag
		J = V
		K = W
		L = o
		N = 31
		goto a
	}
	goto eE
cK:
	m.StepsLeft = b - 1
	Fn2410(m, e, ac, i, k, j, h, 0)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ac
		y = dI
		z = c
		A = d
		B = aS
		C = af
		D = cw
		E = U
		F = f
		G = g
		H = bh
		I = ag
		J = V
		K = W
		L = o
		N = 32
		goto a
	}
	goto i
cL:
	fg = dI
	goto cM
cN:
	it = 0
	iu = 1
	m.StepsLeft = b - 1
	oe = Fn2281(m, e, f, g, 167, 5, it, iu, it)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == iu {
		p = e
		q = Q
		r = l
		s = i
		t = k
		u = n
		v = j
		w = h
		x = ac
		y = fg
		z = c
		A = d
		B = aS
		C = af
		D = cw
		E = U
		F = f
		G = g
		H = bh
		I = ag
		J = V
		K = W
		L = o
		N = 33
		goto a
	}
	cx = oe
	goto cO
cP:
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(cx+8))) = fh
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	iv = fh + 4
	*(*int32)(unsafe.Add(a, uint32(iv))) = cx
	iw = fh
	ix = iv
	goto cQ
cR:
	fr = e
	fs = aT
	ft = l
	fu = i
	fv = k
	fw = n
	fx = j
	fy = h
	fz = aU
	fA = aV
	fB = c
	fC = d
	fD = aW
	fE = aX
	fF = 0
	fG = O
	fH = aY
	fI = f
	fJ = g
	fK = aZ
	fL = a0
	fM = a1
	fN = a2
	fO = o
	goto k
cS:
	*(*int32)(unsafe.Add(a, uint32(au)+96)) = 3
	dM = au + 96
	goto cT
cU:
	iy = 1
	m.StepsLeft = b - 1
	ok = Fn2247(m, at, av, aw, 20, iy, dM)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == iy {
		p = at
		q = bj
		r = bk
		s = bl
		t = bm
		u = bn
		v = bo
		w = bp
		x = dJ
		y = bq
		z = au
		A = ae
		B = dK
		C = dM
		D = dL
		E = bs
		F = av
		G = aw
		H = a3
		I = bt
		J = bu
		K = bv
		L = bw
		N = 34
		goto a
	}
	b7 = ok
	goto cV
cW:
	fj = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(b7+8))) = fj
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	iz = fj + 4
	*(*int32)(unsafe.Add(a, uint32(iz))) = b7
	fk = fj
	fl = iz
	cy = 0
	goto cX
cY:
	iA = 0
	m.StepsLeft = b - 1
	oo = Fn2244(m, at, av, aw, 42, iA, iA)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		p = at
		q = bj
		r = bk
		s = bl
		t = bm
		u = bn
		v = bo
		w = bp
		x = b7
		y = bq
		z = au
		A = ae
		B = fk
		C = fl
		D = cy
		E = bs
		F = av
		G = aw
		H = a3
		I = bt
		J = bu
		K = bv
		L = bw
		N = 35
		goto a
	}
	b8 = oo
	goto cZ
c0:
	fm = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(b8+8))) = fm
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	*(*int32)(unsafe.Add(a, uint32(fm+4))) = b8
	*(*int32)(unsafe.Add(a, uint32(au)+80)) = a3
	fn = fm
	cz = au + 80
	goto c1
c2:
	iB = 1
	m.StepsLeft = b - 1
	os = Fn2247(m, at, av, aw, 19, iB, cz)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == iB {
		p = at
		q = bj
		r = bk
		s = bl
		t = bm
		u = bn
		v = bo
		w = bp
		x = b8
		y = bq
		z = au
		A = ae
		B = fn
		C = cz
		D = cy
		E = bs
		F = av
		G = aw
		H = a3
		I = bt
		J = bu
		K = bv
		L = bw
		N = 36
		goto a
	}
	b9 = os
	goto c3
c4:
	fo = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(b9+8))) = fo
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9
	*(*int32)(unsafe.Add(a, uint32(fo+4))) = b9
	fp = fo
	goto c5
c6:
	iC = 0
	iD = 1
	m.StepsLeft = b - 1
	ow = Fn2281(m, at, av, aw, 167, 5, iC, iD, iC)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == iD {
		p = at
		q = bj
		r = bk
		s = bl
		t = bm
		u = bn
		v = bo
		w = bp
		x = b9
		y = bq
		z = au
		A = ae
		B = fp
		C = cz
		D = cy
		E = bs
		F = av
		G = aw
		H = a3
		I = bt
		J = bu
		K = bv
		L = bw
		N = 37
		goto a
	}
	cA = ow
	goto c7
c8:
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(cA+8))) = fq
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	*(*int32)(unsafe.Add(a, uint32(fq+4))) = cA
	iE = fq
	goto c9
da:
	iF = fD
	goto db
dc:
	dO = dN + 1
	dP = *(*int32)(unsafe.Add(a, uint32(ca)))
	iG = base.B2i32(uint32(dO) < uint32(dP))
	if uint32(dO) < uint32(dP) {
		e = ax
		aa = dO
		l = ca
		i = bx
		k = by
		n = bz
		j = aD
		h = bA
		gs = cb
		T = bB
		c = Z
		d = cc
		P = aE
		gt = iG
		X = a4
		O = bC
		ci = bD
		f = ay
		g = az
		gu = bE
		an = dP
		bJ = bF
		gv = bG
		o = bH
		goto E
	}
	iH = dO
	cB = iG
	cC = dP
	goto dd
de:
	if aE == 0 {
		dT = Z
		goto e
	}
	dQ = base.B2i32(a4&1 == 0)
	goto df
dg:
	if dQ != 0 {
		iU = dQ
		fX = ca
		fY = cb
		fZ = cc
		goto dl
	}
	iI = *(*int32)(unsafe.Add(a, uint32(Z)+228))
	iJ = 0
	iK = base.B2i32(iI == iJ)
	if iK == iJ {
		goto eF
	}
	iM = iK
	iN = cb
	iO = cc
eG:
	iP = 1
	iQ = aE<<(uint(iP)%32) | iP
	*(*int32)(unsafe.Add(a, uint32(Z))) = iQ
	fT = iQ
	fU = iM
	fV = iN
	fW = iO
	goto dh
eF:
	fR = aD + 12
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	iL = fS + 4
	*(*int32)(unsafe.Add(a, uint32(iL))) = iI
	oD = *(*int32)(unsafe.Add(a, uint32(Z)+236))
	*(*int32)(unsafe.Add(a, uint32(fR))) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(Z)+228))
	*(*int32)(unsafe.Add(a, uint32(oE+8))) = fS
	iM = iL
	iN = fS
	iO = fR
	goto eG
di:
	iR = 1
	m.StepsLeft = b - 1
	oG = Fn2247(m, ax, ay, az, 37, iR, Z)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == iR {
		p = ax
		q = fT
		r = fU
		s = bx
		t = by
		u = bz
		v = aD
		w = bA
		x = fV
		y = bB
		z = Z
		A = fW
		B = aE
		C = cB
		D = a4
		E = bD
		F = ay
		G = az
		H = bE
		I = cC
		J = bF
		K = bG
		L = bH
		N = 38
		goto a
	}
	cD = oG
	goto dj
dk:
	iS = aD + 12
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(cD+8))) = iT
	*(*int32)(unsafe.Add(a, uint32(iS))) = cD
	*(*int32)(unsafe.Add(a, uint32(iT+4))) = cD
	dT = Z
	goto e
dm:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 3
	dR = Z + 16
	goto dn
do:
	iV = 1
	m.StepsLeft = b - 1
	oL = Fn2247(m, ax, ay, az, 20, iV, dR)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == iV {
		p = ax
		q = dR
		r = fX
		s = bx
		t = by
		u = bz
		v = aD
		w = bA
		x = fY
		y = bB
		z = Z
		A = fZ
		B = aE
		C = cB
		D = a4
		E = bD
		F = ay
		G = az
		H = bE
		I = cC
		J = bF
		K = bG
		L = bH
		N = 39
		goto a
	}
	cd = oL
	goto dp
dq:
	f0 = aD + 12
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(cd+8))) = f1
	*(*int32)(unsafe.Add(a, uint32(f0))) = cd
	iW = f1 + 4
	*(*int32)(unsafe.Add(a, uint32(iW))) = cd
	a5 = f0
	f2 = iW
	f3 = f1
	goto dr
ds:
	iX = 0
	m.StepsLeft = b - 1
	oP = Fn2244(m, ax, ay, az, 42, iX, iX)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		p = ax
		q = a5
		r = f2
		s = bx
		t = by
		u = bz
		v = aD
		w = bA
		x = f3
		y = bB
		z = Z
		A = cd
		B = aE
		C = cB
		D = a4
		E = bD
		F = ay
		G = az
		H = bE
		I = cC
		J = bF
		K = bG
		L = bH
		N = 40
		goto a
	}
	a6 = oP
	goto dt
du:
	iY = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(iY+4))) = a6
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = iY
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	f4 = *(*int32)(unsafe.Add(a, uint32(Z)+228))
	if f4 != 0 {
		goto eH
	}
eI:
	f5 = aE<<1 + 3
	iZ = f4
	goto dv
eH:
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = f4
	oS = *(*int32)(unsafe.Add(a, uint32(Z)+236))
	*(*int32)(unsafe.Add(a, uint32(a5))) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(Z)+228))
	*(*int32)(unsafe.Add(a, uint32(oT+8))) = a6
	goto eI
dw:
	i0 = 0
	i1 = 1
	m.StepsLeft = b - 1
	oV = Fn2281(m, ax, ay, az, 166, f5, i0, i1, i0)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == i1 {
		p = ax
		q = a5
		r = f5
		s = bx
		t = by
		u = bz
		v = aD
		w = bA
		x = iZ
		y = bB
		z = Z
		A = a6
		B = aE
		C = cB
		D = a4
		E = bD
		F = ay
		G = az
		H = bE
		I = cC
		J = bF
		K = bG
		L = bH
		N = 41
		goto a
	}
	dS = oV
	goto dx
dy:
	i2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(dS+8))) = i2
	*(*int32)(unsafe.Add(a, uint32(a5))) = dS
	*(*int32)(unsafe.Add(a, uint32(i2+4))) = dS
	goto dz
dA:
	m.G0 = dT + 240
	goto dB
}
func Fn3002(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, lg, lh, li, lj, lk, am, ll, lm, ln, lo, lp, lq, lr, ls, lt int32
	var lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, B, cs, gQ, ct int32
	var cu, ap, gR, el, cv, cw, J, W, S, Q, N, ah, ac, L, Z, X int32
	var F, lG, lH, lI, lJ, lK, lL, lM, d, lN, gS, gT, em, ae, lO, gU int32
	var lP, lQ, aj, lR, gV, bE, gW, bF, gX, gY, gZ, cx, lS, cy, lT, lU int32
	var lV, lW, lX, bG, lY, lZ, l1, l2, l3, en, cz, g0, eo, g1, l4, l5 int32
	var l6, l7, l8, l9, ma, ep, mb, g2, eq, er, es, mc, g3, md, me, bj int32
	var mf, g4, mg, mh, g5, et, mi, g6, mj, mk, g7, g8, g9, ml, mm, mn int32
	var mo, mp, mq, bH, mr, ms, mt, ha, hb, mu, c, mv, hc, mw, aL, mx int32
	var my, cA, cB, hd, mz, mA, he, eu, mB, hf, aM, mC, mD, cC, hg, az int32
	var bI, aH, ak, ao, mE, hh, mF, ev, mG, mH, mI, mJ, mK, ew, mL, mM int32
	var mN, cD, cE, bJ, mO, mP, mQ, mR, mS, mT, mU, aN, mV, hi, ex, mW int32
	var mX, cF, mY, mZ, hj, m0, as, m1, m2, bK, m3, hk, m4, m5, m6, hl int32
	var bk, m7, m8, ey, m9, hm, hn, cG, na, nb, nc, cH, nd, bL, ez, ne int32
	var nf, ng, bM, nh, ni, eA, nj, nk, nl, eB, nm, ho, hp, hq, nn, no int32
	var np, hr, cI, nq, aU, aV, aW, aX, nr, ns, nt, nu, nv, nw, eC, nx int32
	var ny, nz, hs, nA, cJ, nB, nC, nD, eD, nE, ht, nF, cK, nG, hu, hv int32
	var nH, hw, nI, ay, eE, nJ, eF, nK, nL, nM, nN, nO, eG, nP, nQ, nR int32
	var cL, cM, bN, nS, nT, nU, nV, nW, nX, nY, aO, nZ, hx, eH, n0, n1 int32
	var cN, n2, n3, hy, n4, at, n5, n6, bO, n7, hz, n8, n9, oa, hA, bl int32
	var ob, oc, eI, od, hB, hC, cO, oe, of, og, cP, oh, bP, eJ, oi, oj int32
	var ok, bQ, ol, om, eK, on, oo, op, eL, oq, hD, hE, hF, or, os, ot int32
	var hG, cQ, ou, aY, aZ, a0, a1, ov, ow, ox, oy, oz, oA, eM, oB, oC int32
	var oD, hH, oE, cR, oF, oG, oH, hI, oI, hJ, hK, eN, a2, oJ, hL, oK int32
	var oL, eO, oM, eP, oN, oO, oP, oQ, oR, eQ, oS, oT, oU, cS, cT, bR int32
	var oV, oW, oX, oY, oZ, o0, o1, aP, o2, hM, eR, o3, o4, cU, o5, o6 int32
	var hN, o7, au, o8, o9, bS, pa, hO, pb, pc, pd, hP, bm, pe, pf, eS int32
	var pg, hQ, hR, cV, ph, pi, pj, cW, pk, bT, eT, pl, pm, pn, bU, po int32
	var pp, eU, pq, pr, ps, eV, pt, hS, hT, hU, pu, pv, pw, hV, cX, px int32
	var a3, a4, a5, a6, py, pz, pA, pB, pC, pD, eW, pE, pF, pG, hW, pH int32
	var cY, pI, pJ, pK, eX, pL, hX, pM, pN, eY, pO, cZ, c0, a7, pP, aE int32
	var pQ, hY, hZ, pR, a8, h0, pS, h1, aQ, pT, h2, h3, pU, a9, ba, bb int32
	var aI, eZ, c1, pV, e0, pW, pX, pY, pZ, p0, e1, p1, p2, p3, c2, c3 int32
	var bV, p4, p5, p6, p7, p8, p9, qa, aR, qb, h4, e2, qc, qd, c4, qe int32
	var qf, h5, qg, av, qh, qi, bW, qj, h6, qk, ql, qm, h7, bn, qn, qo int32
	var e3, qp, h8, h9, c5, qq, qr, qs, c6, qt, bX, e4, qu, qv, qw, bY int32
	var qx, qy, e5, qz, qA, qB, e6, qC, ia, ib, ic, qD, qE, qF, id, c7 int32
	var qG, bc, bd, be, bf, qH, qI, qJ, qK, qL, qM, e7, qN, qO, qP, ie int32
	var qQ, c8, qR, qS, qT, ig, qU, ih, qV, c9, e8, qW, qX, qY, ii, bo int32
	var bp, U, qZ, ij, q0, q1, q2, q3, q4, e9, q5, q6, q7, fa, bZ, fb int32
	var q8, q9, ra, rb, rc, rd, re, fc, rf, rg, da, rh, ik, il, ri, rj int32
	var db, rk, rl, fd, rm, rn, im, ro, in, rp, io, ip, iq, rq, rr, rs int32
	var rt, ru, rv, fe, rw, rx, ry, ir, rz, is, rA, it, rB, rC, aF, dc int32
	var rD, rE, rF, rG, rH, rI, rJ, rK, b0, rL, rM, rN, rO, rP, rQ, rR int32
	var iu, rS, iv, dd, rT, iw, ix, rU, rV, iy, rW, rX, rY, rZ, r0, r1 int32
	var iz, r2, r3, r4, r5, r6, iA, r7, de, r8, ff, r9, sa, sb, sc, sd int32
	var fg, se, sf, sg, fh, aJ, iB, sh, si, sj, sk, sl, sm, sn, fi, so int32
	var sp, fj, iC, df, sq, sr, ss, iD, st, su, fk, sv, dg, sw, sx, iE int32
	var sy, iF, sz, iG, iH, sA, sB, sC, sD, sE, sF, fl, sG, sH, sI, iI int32
	var sJ, iJ, sK, iK, iL, iM, iN, b1, ad, b2, ab, sL, iO, sM, sN, sO int32
	var sP, sQ, sR, sS, sT, b3, sU, sV, sW, sX, sY, sZ, s0, iP, s1, iQ int32
	var dh, s2, iR, iS, s3, s4, iT, s5, s6, s7, s8, s9, ta, iU, tb, tc int32
	var td, te, tf, iV, tg, fm, th, di, ti, tj, tk, iW, tl, tm, iX, tn int32
	var iY, iZ, i0, af, to, tp, b4, tq, i1, tr, i2, ts, tt, i3, dj, tu int32
	var tv, tw, A, tx, ty, dk, tz, i4, fn, fo, tA, tB, tC, bq, tD, i5 int32
	var i6, dl, dm, tE, tF, tG, C, tH, tI, dn, tJ, i7, fp, fq, tK, tL int32
	var tM, br, tN, i8, i9, do, dp, tO, tP, tQ, D, tR, tS, dq, tT, ja int32
	var fr, fs, tU, tV, tW, bs, tX, jb, jc, dr, ds, tY, tZ, t0, G, t1 int32
	var t2, dt, t3, jd, ft, fu, t4, t5, t6, bt, t7, je, jf, du, dv, t8 int32
	var t9, ua, I, ub, uc, dw, ud, jg, fv, fw, ue, uf, ug, bu, uh, jh int32
	var ji, dx, dy, ui, uj, uk, E, ul, um, dz, un, jj, fx, fy, uo, up int32
	var uq, bv, ur, jk, jl, dA, dB, us, ut, uu, H, uv, uw, dC, ux, jm int32
	var fz, fA, uy, uz, uA, bw, uB, jn, jo, dD, dE, uC, uD, uE, K, uF int32
	var uG, dF, uH, jp, fB, fC, uI, uJ, uK, bx, uL, jq, jr, b5, dG, uM int32
	var ar, uN, uO, uP, R, uQ, js, uR, uS, jt, uT, ju, b6, fD, uU, jv int32
	var uV, jw, uW, jx, fE, uX, fF, jy, uY, fG, jz, uZ, jA, jB, u0, by int32
	var fH, aB, u1, u2, u3, dH, u4, u5, u6, u7, jC, fI, u8, fJ, jD, u9 int32
	var fK, jE, va, jF, jG, vb, bz, fL, vc, vd, ve, dI, vf, vg, vh, vi int32
	var jH, fM, vj, fN, jI, vk, fO, jJ, vl, jK, jL, vm, b7, fP, vn, vo int32
	var vp, dJ, vq, vr, jM, jN, jO, aC, aD, O, P, vs, jP, jQ, jR, jS int32
	var aa, bg, jT, aS, jU, dK, T, Y, vt, jV, fQ, aK, vu, jW, vv, vw int32
	var jX, jY, jZ, b8, bh, vx, j0, vy, vz, bA, vA, vB, vC, fR, vD, vE int32
	var vF, dL, vG, dM, vH, vI, vJ, vK, vL, fS, vM, vN, vO, b9, j1, j2 int32
	var vP, vQ, vR, vS, vT, vU, vV, ca, vW, vX, j3, j4, vY, j5, dN, bB int32
	var vZ, j6, dO, v0, j7, v1, v2, fT, v3, dP, dQ, v4, v5, j8, v6, cb int32
	var v7, v8, v9, j9, cc, cd, ka, wa, wb, wc, wd, kb, fU, we, fV, wf int32
	var wg, wh, kc, dR, wi, dS, dT, dU, wj, wk, wl, wm, wn, wo, fW, wp int32
	var wq, wr, kd, ws, bi, wt, dV, wu, wv, ww, fX, dW, fY, wx, wy, wz int32
	var ke, fZ, f0, wA, kf, wB, wC, kg, wD, ai, dX, ag, f1, wE, f2, wF int32
	var wG, f3, wH, kh, wI, aq, bC, f4, wJ, f5, wK, ki, dY, wL, kj, wM int32
	var wN, wO, wP, wQ, f6, wR, wS, wT, dZ, f7, kk, wU, wV, wW, wX, wY int32
	var wZ, w0, kl, w1, w2, f8, w3, km, kn, w4, w5, ko, w6, w7, w8, w9 int32
	var xa, xb, xc, f9, xd, xe, xf, kp, xg, ga, xh, d0, kq, xi, gb, xj int32
	var kr, d1, xk, gc, xl, xm, xn, xo, xp, gd, xq, xr, xs, d2, ge, ks int32
	var xt, xu, xv, xw, xx, xy, xz, kt, xA, xB, gf, xC, ku, kv, xD, xE int32
	var kw, xF, xG, xH, xI, xJ, xK, xL, gg, xM, xN, xO, kx, xP, gh, xQ int32
	var d3, ky, xR, xS, ce, kz, xT, kA, xU, xV, xW, xX, xY, gi, xZ, x0 int32
	var x1, d4, gj, kB, x2, x3, x4, x5, x6, x7, x8, kC, x9, ya, gk, yb int32
	var kD, kE, yc, yd, kF, ye, yf, yg, yh, yi, yj, yk, gl, yl, ym, yn int32
	var kG, yo, gm, yp, d5, yq, kH, gn, yr, kI, ys, yt, yu, yv, yw, gp int32
	var yx, yy, yz, d6, gq, kJ, yA, yB, yC, yD, yE, yF, yG, kK, yH, yI int32
	var gr, yJ, kL, kM, yK, yL, kN, yM, yN, yO, yP, yQ, yR, yS, gs, yT int32
	var yU, yV, kO, yW, kP, V, bD, yX, cf, yY, yZ, y0, y1, gt, y2, d7 int32
	var y3, cg, y4, d8, y5, y6, y7, gu, y8, d9, y9, ch, za, ea, zb, zc int32
	var zd, gv, ze, eb, zf, ci, zg, ec, zh, zi, zj, gw, zk, cj, zl, zm int32
	var aT, kQ, zn, zo, zp, gx, zq, zr, ck, kR, zs, kS, zt, zu, zv, zw int32
	var zx, gy, zy, zz, zA, gz, cl, gA, zB, zC, zD, zE, zF, zG, zH, gB int32
	var zI, zJ, ed, zK, kT, kU, zL, zM, ee, zN, zO, gC, zP, zQ, kV, zR int32
	var kW, zS, kX, kY, kZ, zT, zU, zV, zW, zX, zY, gD, zZ, z0, z1, k0 int32
	var z2, gE, z3, k1, z4, ef, z5, z6, z7, gF, z8, cm, z9, Aa, aG, k2 int32
	var Ab, Ac, Ad, gG, Ae, eg, Af, eh, Ag, Ah, Ai, gH, Aj, k3, Ak, ei int32
	var Al, Am, cn, An, Ao, Ap, gI, Aq, Ar, As, gJ, At, co, Au, Av, aA int32
	var k4, Aw, Ax, Ay, gK, Az, AA, cp, k5, AB, AC, cq, AD, AE, AF, gL int32
	var AG, AH, AI, gM, AJ, k6, AK, ej, AL, AM, AN, gN, AO, ek, AP, k7 int32
	var gO, AQ, AR, AS, k8, aw, ax, AT, k9, la, lb, AU, lc, cr, gP, AV int32
	var ld, AW, AX, AY, le, lf, AZ, e, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A0, A1, A2, A3 int32
	var A4, A5, an, A6, A7, A8 int32
	var A9 int64
	al = 0
	lg = m.G1
	if lg == 2 {
		goto S
	}
	B = l0
	cs = al
	gQ = al
	ct = al
	cu = al
	ap = al
	gR = al
	el = al
	cv = al
	cw = al
	J = al
	W = al
	S = al
	Q = al
	N = al
	ah = al
	ac = al
	L = al
	Z = al
	X = al
	F = al
T:
	lG = m.G1
	if lG == 2 {
		goto U
	}
	d = al
V:
	lN = m.G1
	if lN == 0 {
		goto W
	}
	em = gQ
	ae = gR
X:
	lO = m.G1
	gU = 0
	if base.B2i32(lO == gU)|base.B2i32(d == gU) != 0 {
		goto Y
	}
	aj = el
Z:
	lR = m.G1
	if lR == 0 {
		goto aa
	}
	cx = em
ab:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(d == 1) != 0 {
		goto ac
	}
	c = cu
ad:
	mv = m.G1
	if mv == 0 {
		goto ae
	}
	az = cs
	bI = cx
	aH = ct
	ak = cv
	ao = cw
af:
	mE = m.G1
	if bI != 0 {
		goto ag
	}
	hh = 1
ah:
	if hh != 0 {
		goto ai
	}
	ht = bI
aj:
	nF = m.G1
	if nF != 0 {
		goto ak
	}
	cK = base.B2i32(az == 0)
al:
	nG = m.G1
	if nG == 0 {
		goto am
	}
	ay = az
	eE = cK
an:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(d == 4) != 0 {
		goto ao
	}
	cR = eE
ap:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(d == 5) != 0 {
		goto aq
	}
	hI = cR
ar:
	oI = m.G1
	if oI == 0 {
		goto as
	}
	eN = hI
	a2 = aH
at:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(d == 6) != 0 {
		goto au
	}
	eO = eN
av:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(d == 7) != 0 {
		goto aw
	}
	cY = eO
ax:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(d == 8) != 0 {
		goto ay
	}
	eX = cY
az:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(d == 9) != 0 {
		goto aA
	}
	eY = eX
aB:
	pO = m.G1
	if pO == 0 {
		bo = ay
		bp = eY
		U = a2
		goto j
	}
	cZ = ay
	c0 = eY
	a7 = a2
m:
	pP = m.G1
	if pP == 0 {
		goto aC
	}
	aI = cZ
	eZ = c0
	c1 = a7
aD:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(d == 10) != 0 {
		goto aE
	}
	c8 = eZ
aF:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(d == 11) != 0 {
		goto aG
	}
	ig = c8
aH:
	qU = m.G1
	if qU == 0 {
		goto aI
	}
	c9 = ig
	e8 = c1
aJ:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(d == 12) != 0 {
		goto aK
	}
	ii = c9
aL:
	bo = aI
	bp = ii
	U = e8
j:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(d == 13) != 0 {
		goto aM
	}
	is = bp
aN:
	rA = m.G1
	if rA == 0 {
		goto aO
	}
	aF = bo
	dc = is
aP:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(d == 14) != 0 {
		goto aQ
	}
	de = dc
aR:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(d == 15) != 0 {
		goto aS
	}
	iJ = de
aT:
	sK = m.G1
	if sK == 0 {
		goto aU
	}
	b1 = iJ
	ad = ap
	b2 = aj
	ab = ao
aV:
	sL = m.G1
	if b1 != 0 {
		goto aW
	}
	iO = 1
aX:
	if iO != 0 {
		goto aY
	}
	i0 = b1
	af = b2
aZ:
	to = m.G1
	if to == 0 {
		goto a0
	}
	b4 = i0
a1:
	tq = m.G1
	if b4 != 0 {
		goto a2
	}
	i1 = 1
a3:
	if i1 != 0 {
		goto a4
	}
	dj = b4
a5:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(d == 19) != 0 {
		goto a6
	}
	A = ak
a7:
	tx = m.G1
	if tx == 0 {
		goto a8
	}
	dk = aF
a9:
	tz = m.G1
	if dk != 0 {
		goto ba
	}
	i4 = 1
bb:
	if i4 != 0 {
		goto bc
	}
	dl = dk
	dm = dj
bd:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(d == 21) != 0 {
		goto be
	}
	C = ah
bf:
	tH = m.G1
	if tH == 0 {
		goto bg
	}
	dn = dl
bh:
	tJ = m.G1
	if dn != 0 {
		goto bi
	}
	i7 = 1
bj:
	if i7 != 0 {
		goto bk
	}
	do = dn
	dp = dm
bl:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(d == 23) != 0 {
		goto bm
	}
	D = ac
bn:
	tR = m.G1
	if tR == 0 {
		goto bo
	}
	dq = do
bp:
	tT = m.G1
	if dq != 0 {
		goto bq
	}
	ja = 1
br:
	if ja != 0 {
		goto bs
	}
	dr = dq
	ds = dp
bt:
	tY = m.G1
	if base.B2i32(tY == 0)|base.B2i32(d == 25) != 0 {
		goto bu
	}
	G = Z
bv:
	t1 = m.G1
	if t1 == 0 {
		goto bw
	}
	dt = dr
bx:
	t3 = m.G1
	if dt != 0 {
		goto by
	}
	jd = 1
bz:
	if jd != 0 {
		goto bA
	}
	du = dt
	dv = ds
bB:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(d == 27) != 0 {
		goto bC
	}
	I = X
bD:
	ub = m.G1
	if ub == 0 {
		goto bE
	}
	dw = du
bF:
	ud = m.G1
	if dw != 0 {
		goto bG
	}
	jg = 1
bH:
	if jg != 0 {
		goto bI
	}
	dx = dw
	dy = dv
bJ:
	ui = m.G1
	if base.B2i32(ui == 0)|base.B2i32(d == 29) != 0 {
		goto bK
	}
	E = W
bL:
	ul = m.G1
	if ul == 0 {
		goto bM
	}
	dz = dx
bN:
	un = m.G1
	if dz != 0 {
		goto bO
	}
	jj = 1
bP:
	if jj != 0 {
		goto bQ
	}
	dA = dz
	dB = dy
bR:
	us = m.G1
	if base.B2i32(us == 0)|base.B2i32(d == 31) != 0 {
		goto bS
	}
	H = S
bT:
	uv = m.G1
	if uv == 0 {
		goto bU
	}
	dC = dA
bV:
	ux = m.G1
	if dC != 0 {
		goto bW
	}
	jm = 1
bX:
	if jm != 0 {
		goto bY
	}
	dD = dC
	dE = dB
bZ:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(d == 33) != 0 {
		goto b0
	}
	K = Q
b1:
	uF = m.G1
	if uF == 0 {
		goto b2
	}
	dF = dD
b3:
	uH = m.G1
	if dF != 0 {
		goto b4
	}
	jp = 1
b5:
	if jp != 0 {
		goto b6
	}
	b5 = dF
	dG = dE
b7:
	uM = m.G1
	if uM != 0 {
		goto b8
	}
	ar = 1
b9:
	uN = m.G1
	if base.B2i32(uN == 0)|base.B2i32(d == 35) != 0 {
		goto ca
	}
	R = L
cb:
	uQ = m.G1
	if base.B2i32(uQ == 0)|base.B2i32(d == 36) != 0 {
		goto cc
	}
	jt = dG
cd:
	uT = m.G1
	if uT == 0 {
		goto ce
	}
	b6 = b5
	fD = jt
cf:
	uU = m.G1
	if uU == 0 {
		goto cg
	}
	by = b6
	fH = fD
	aB = J
ch:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(d == 37) != 0 {
		goto ci
	}
	dH = fH
cj:
	u4 = m.G1
	if u4 == 0 {
		goto ck
	}
	bz = by
	fL = dH
cl:
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(d == 38) != 0 {
		goto cm
	}
	dI = fL
cn:
	vf = m.G1
	if vf == 0 {
		goto co
	}
	b7 = bz
	fP = dI
cp:
	vn = m.G1
	if base.B2i32(vn == 0)|base.B2i32(d == 39) != 0 {
		goto cq
	}
	dJ = fP
cr:
	vq = m.G1
	if vq == 0 {
		goto cs
	}
	jN = aB
	jO = ar
ct:
	aC = b7
	aD = dJ
	O = jN
	P = jO
c:
	vs = m.G1
	if vs == 0 {
		goto cu
	}
	jQ = aD
	jR = af
	jS = ab
	aa = F
cv:
	bg = B
	jT = aC
	aS = jQ
	jU = U
	dK = ad
	T = jR
	Y = jS
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = m.G1
	if vt == 0 {
		goto cx
	}
	fQ = jT
	aK = jU
cy:
	vu = m.G1
	if vu == 0 {
		goto cz
	}
	b8 = fQ
	bh = dK
cA:
	vx = m.G1
	if base.B2i32(vx == 0)|base.B2i32(d == 40) != 0 {
		goto cB
	}
	bA = aS
cC:
	vA = m.G1
	if base.B2i32(vA == 0)|base.B2i32(d == 41) != 0 {
		goto cD
	}
	fR = bg
cE:
	vD = m.G1
	if vD == 0 {
		goto cF
	}
	dL = fR
cG:
	vG = m.G1
	if base.B2i32(vG == 0)|base.B2i32(d == 42) != 0 {
		goto cH
	}
	bi = b8
cI:
	wt = m.G1
	if wt != 0 {
		goto cJ
	}
	dV = base.B2i32(bi == 2)
cK:
	wu = m.G1
	if wu == 0 {
		goto cL
	}
	dW = dV
	fY = bi
cM:
	wx = m.G1
	if base.B2i32(wx == 0)|base.B2i32(d == 43) != 0 {
		goto cN
	}
	ke = dW
cO:
	fZ = ke
	f0 = fY
cP:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(d == 44) != 0 {
		goto cQ
	}
	kg = fZ
cR:
	wD = m.G1
	if wD == 0 {
		goto cS
	}
	ai = kg
	dX = f0
	ag = bA
	f1 = bh
u:
	wE = m.G1
	if wE == 0 {
		goto cT
	}
	aq = dX
	bC = aK
	f4 = f1
cU:
	wJ = m.G1
	if wJ == 0 {
		goto cV
	}
	f5 = f4
cW:
	wK = m.G1
	if wK|f5 == 0 {
		goto cX
	}
	dY = f5
cY:
	wL = m.G1
	if base.B2i32(wL == 0)|base.B2i32(d == 45) != 0 {
		goto cZ
	}
	ga = bC
c0:
	xh = m.G1
	if xh == 0 {
		V = ga
		bD = dY
		goto i
	}
	d0 = ga
	kq = dY
c1:
	xi = m.G1
	if xi != 0 {
		goto c2
	}
	gb = base.B2i32(aq == E)
c3:
	xj = m.G1
	if gb|xj == 0 {
		goto c4
	}
	d1 = gb
c5:
	xk = m.G1
	if base.B2i32(xk == 0)|base.B2i32(d == 46) != 0 {
		goto c6
	}
	gh = d0
c7:
	xQ = m.G1
	if xQ == 0 {
		V = gh
		bD = d1
		goto i
	}
	d3 = gh
	ky = d1
c8:
	xR = m.G1
	xS = m.G1
	if xS != 0 {
		goto c9
	}
	ce = base.B2i32(aq != K)
da:
	if ce != 0 {
		goto db
	}
	kz = 1
dc:
	if kz != 0 {
		goto dd
	}
	d5 = d3
de:
	yq = m.G1
	if yq == 0 {
		goto df
	}
	gn = ce
dg:
	yr = m.G1
	if base.B2i32(yr == 0)|base.B2i32(d == 48) != 0 {
		goto dh
	}
	kP = d5
di:
	V = kP
	bD = gn
i:
	yX = m.G1
	if yX != 0 {
		goto dj
	}
	cf = base.B2i32(aq != C)
dk:
	yY = m.G1
	if yY == 0 {
		goto dl
	}
dm:
	yZ = m.G1
	if base.B2i32(yZ == 0)|base.B2i32(d == 49) != 0 {
		goto dn
	}
	gt = aq
do:
	y2 = m.G1
	if y2 == 0 {
		aw = gt
		ax = cf
		goto b
	}
	d7 = gt
dp:
	y3 = m.G1
	if y3 != 0 {
		goto dq
	}
	cg = base.B2i32(d7 != D)
dr:
	y4 = m.G1
	if y4 == 0 {
		goto ds
	}
	d8 = d7
dt:
	y5 = m.G1
	if base.B2i32(y5 == 0)|base.B2i32(d == 50) != 0 {
		goto du
	}
	gu = d8
dv:
	y8 = m.G1
	if y8 == 0 {
		aw = gu
		ax = cg
		goto b
	}
	d9 = gu
dw:
	y9 = m.G1
	if y9 != 0 {
		goto dx
	}
	ch = base.B2i32(d9 != G)
dy:
	za = m.G1
	if za == 0 {
		goto dz
	}
	ea = d9
dA:
	zb = m.G1
	if base.B2i32(zb == 0)|base.B2i32(d == 51) != 0 {
		goto dB
	}
	gv = ea
dC:
	ze = m.G1
	if ze == 0 {
		aw = gv
		ax = ch
		goto b
	}
	eb = gv
dD:
	zf = m.G1
	if zf != 0 {
		goto dE
	}
	ci = base.B2i32(eb != I)
dF:
	zg = m.G1
	if zg == 0 {
		goto dG
	}
	ec = eb
dH:
	zh = m.G1
	if base.B2i32(zh == 0)|base.B2i32(d == 52) != 0 {
		goto dI
	}
	gw = ec
dJ:
	zk = m.G1
	if zk == 0 {
		aw = gw
		ax = ci
		goto b
	}
	cj = gw
dK:
	zl = m.G1
	zm = m.G1
	if zm != 0 {
		goto dL
	}
	aT = base.B2i32(cj != E)
dM:
	if aT != 0 {
		goto dN
	}
	kQ = 1
dO:
	if kQ != 0 {
		goto dP
	}
	cm = cj
dQ:
	z9 = m.G1
	Aa = m.G1
	if Aa != 0 {
		goto dR
	}
	aG = base.B2i32(cm != H)
dS:
	if aG != 0 {
		goto dT
	}
	k2 = 1
dU:
	if k2 != 0 {
		goto dV
	}
	co = cm
dW:
	Au = m.G1
	Av = m.G1
	if Av != 0 {
		goto dX
	}
	aA = base.B2i32(co != K)
dY:
	if aA != 0 {
		goto dZ
	}
	k4 = 1
d0:
	if k4 != 0 {
		goto d1
	}
	ek = co
d2:
	AP = m.G1
	if AP == 0 {
		goto d3
	}
	gO = ek
d4:
	AQ = m.G1
	if base.B2i32(AQ == 0)|base.B2i32(d == 64) != 0 {
		goto d5
	}
	k8 = gO
d6:
	aw = k8
	ax = aA
b:
	AT = m.G1
	if AT == 0 {
		goto d7
	}
	cr = aw
	gP = ax
d8:
	AV = m.G1
	if cr != 0 {
		goto d9
	}
	ld = 1
ea:
	if ld != 0 {
		goto eb
	}
	lf = cr
ec:
	AZ = m.G1
	if AZ == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 84
	lk = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(lk)))
	ll = *(*int32)(unsafe.Add(a, uint32(am)))
	lm = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(am)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(am)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(am)+20))
	lq = *(*int32)(unsafe.Add(a, uint32(am)+24))
	lr = *(*int32)(unsafe.Add(a, uint32(am)+28))
	ls = *(*int32)(unsafe.Add(a, uint32(am)+32))
	lt = *(*int32)(unsafe.Add(a, uint32(am)+36))
	lu = *(*int32)(unsafe.Add(a, uint32(am)+40))
	lv = *(*int32)(unsafe.Add(a, uint32(am)+44))
	lw = *(*int32)(unsafe.Add(a, uint32(am)+48))
	lx = *(*int32)(unsafe.Add(a, uint32(am)+52))
	ly = *(*int32)(unsafe.Add(a, uint32(am)+56))
	lz = *(*int32)(unsafe.Add(a, uint32(am)+60))
	lA = *(*int32)(unsafe.Add(a, uint32(am)+64))
	lB = *(*int32)(unsafe.Add(a, uint32(am)+68))
	lC = *(*int32)(unsafe.Add(a, uint32(am)+72))
	lD = *(*int32)(unsafe.Add(a, uint32(am)+76))
	lE = *(*int32)(unsafe.Add(a, uint32(am)+80))
	lF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	B = ll
	cs = lF
	gQ = lm
	ct = lo
	cu = ln
	ap = lp
	gR = lq
	el = lr
	cv = lt
	cw = ls
	J = lu
	W = lv
	S = lw
	Q = lx
	N = ly
	ah = lz
	ac = lA
	L = lB
	Z = lC
	X = lD
	F = lE
	goto T
a:
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(A1))) = z
	A2 = m.G2
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A4 + 4
	A5 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(an))) = e
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(an)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(an)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(an)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(an)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(an)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(an)+80)) = y
	A6 = m.G2
	A7 = m.G2
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	*(*int32)(unsafe.Add(a, uint32(A6))) = A8 + 84
	m.StepsLeft = b
	return 0
U:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	d = lM
	goto V
W:
	gS = m.G0
	gT = gS - 176
	m.G0 = gT
	em = gS
	ae = gT
	goto X
Y:
	m.StepsLeft = b - 1
	lP = Fn1043(m, B, 17120260)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		e = B
		f = cs
		g = em
		h = ct
		i = cu
		j = ap
		k = el
		l = cv
		n = cw
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 0
		goto a
	}
	aj = lP
	goto Z
aa:
	if B == 0 {
		goto v
	}
	if B&3 != 0 {
		goto v
	}
	bE = B + 4
k:
	gW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if gW != 0 {
		goto ee
	}
ef:
	gZ = 0
eg:
	*(*int32)(unsafe.Add(a, uint32(ae)+160)) = gZ
	cx = ae + 160
	goto ab
v:
	switch B {
	case 0:
		bE = 17863916
		goto k
	default:
	case 2:
		goto eh
	case 6:
		goto ei
	}
	if B&1 != 0 {
		goto ej
	}
	gV = 17865128
ek:
	bE = gV
	goto k
ei:
	bE = 17863912
	goto k
eh:
	bE = 17863908
	goto k
ej:
	gV = 17863836
	goto ek
ee:
	bF = gW
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if base.B2i32(bF&3 == 0)&base.B2i32(gX&8223 == 8194) != 0 {
		goto em
	}
	if gX&31 != 28 {
		gZ = bF
		goto eg
	}
em:
	gY = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	if gY != 0 {
		bF = gY
		goto el
	}
	goto ef
ac:
	cy = 0
	lT = m.G1
	if lT == 2 {
		goto en
	}
	en = 16920833
	cz = cx
	g0 = cy
	eo = cy
	g1 = cy
eo:
	l4 = m.G1
	if l4 == 2 {
		goto ep
	}
	ep = cy
eq:
	mb = m.G1
	if mb == 0 {
		goto er
	}
	er = g0
	es = g1
es:
	mc = m.G1
	g3 = 0
	if base.B2i32(mc == g3)|base.B2i32(ep == g3) != 0 {
		goto et
	}
	bj = er
eu:
	mf = m.G1
	if mf == 0 {
		goto ev
	}
	et = eo
ew:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(ep == 1) != 0 {
		goto ex
	}
ey:
	mk = m.G1
	if mk == 0 {
		goto ez
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hb = 1
	mu = m.G1
	if mu == hb {
		e = B
		f = cs
		g = cx
		h = ct
		i = cu
		j = ap
		k = aj
		l = cv
		n = cw
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = hb
		goto a
	}
	c = ha
	goto ad
en:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 20
	lX = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(bG)))
	lZ = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	l1 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	l2 = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	l3 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	en = lY
	cz = l3
	g0 = lZ
	eo = l1
	g1 = l2
	goto eo
x:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = g9
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = en
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = g7
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = g8
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = es
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 20
	ha = 0
	goto w
ep:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 4
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	ep = ma
	goto eq
er:
	g2 = m.G0
	eq = g2 - 16
	m.G0 = eq
	*(*int32)(unsafe.Add(a, uint32(eq)+12)) = cz
	er = g2
	es = eq
	goto es
et:
	m.StepsLeft = b - 1
	md = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		g7 = er
		g8 = eo
		g9 = 0
		goto x
	}
	bj = md
	goto eu
ev:
	g4 = bj + 12
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if mg&32 != 0 {
		goto eA
	}
	g5 = g4
eB:
	et = g5
	goto ew
eA:
	mh = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = mh
	goto eB
ex:
	m.StepsLeft = b - 1
	Fn3923(m, bj, et, en, cz)
	a = m.M
	b = m.StepsLeft
	g6 = 1
	mj = m.G1
	if mj == g6 {
		g7 = bj
		g8 = et
		g9 = g6
		goto x
	}
	goto ey
ez:
	m.G0 = es + 16
	ha = bj
	goto w
ae:
	hc = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if hc == 0 {
		goto eC
	}
	aL = hc
eD:
	if aL == 0 {
		cA = aL
		goto n
	}
	if aL&3 != 0 {
		cA = aL
		goto n
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if mx&31 != 28 {
		cA = aL
		goto n
	}
	my = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	cA = my
n:
	cB = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	hd = *(*int32)(unsafe.Add(a, uint32(cB+8)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if mz&15 == 6 {
		goto eE
	}
	he = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	if he != 0 {
		hf = cB
		aM = he
		goto eF
	}
	eu = cB
eG:
	mB = *(*int32)(unsafe.Add(a, uint32(eu+16)))
	hf = eu
	aM = mB
eF:
	if aM == 0 {
		cC = aM
		goto o
	}
	if aM&3 != 0 {
		cC = aM
		goto o
	}
	mC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if mC&31 != 28 {
		cC = aM
		goto o
	}
	mD = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	cC = mD
o:
	hg = *(*int32)(unsafe.Add(a, uint32(aj)))
	az = cA
	bI = base.B2i32(hg != 10)
	aH = hf
	ak = hg
	ao = cC
	goto af
eC:
	mw = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	aL = mw
	goto eD
eE:
	mA = *(*int32)(unsafe.Add(a, uint32(hd+8)))
	eu = mA
	goto eG
ag:
	hh = mE
	goto ah
ai:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(d == 2) != 0 {
		goto eH
	}
	cJ = bI
eI:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(d == 3) != 0 {
		goto eJ
	}
	eD = cJ
eK:
	nE = m.G1
	if nE == 0 {
		goto eL
	}
	ht = eD
	goto aj
eH:
	ev = 0
	mG = m.G1
	if mG == 2 {
		goto eM
	}
	cD = ao
	cE = ev
	bJ = ev
eN:
	mO = m.G1
	if mO == 2 {
		goto eO
	}
	aN = ev
eP:
	mV = m.G1
	hi = 0
	if base.B2i32(mV == hi)|base.B2i32(aN == hi) != 0 {
		goto eQ
	}
	cF = cD
eR:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(aN == 1) != 0 {
		goto eS
	}
	as = cF
eT:
	m1 = m.G1
	if m1 == 0 {
		goto eU
	}
	bK = cE
eV:
	m3 = m.G1
	if bK != 0 {
		goto eW
	}
	hk = 1
eX:
	if hk != 0 {
		goto eY
	}
	bk = bK
eZ:
	m7 = m.G1
	if m7 == 0 {
		goto e0
	}
	ey = bJ
e1:
	m9 = m.G1
	if m9|ey == 0 {
		goto e2
	}
	cG = ey
e3:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(aN == 3) != 0 {
		goto e4
	}
	cH = bk
e5:
	nd = m.G1
	if nd == 0 {
		goto e6
	}
	bL = cH
	ez = cG
e7:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(aN == 4) != 0 {
		goto e8
	}
	bM = ez
e9:
	nh = m.G1
	if nh == 0 {
		goto fa
	}
	eA = bL
fb:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(aN == 5) != 0 {
		goto fc
	}
	eB = eA
fd:
	nm = m.G1
	if eB != 0 {
		goto fe
	}
	ho = 1
ff:
	if ho == 0 {
		cI = as
		goto p
	}
	hp = eB
	hq = bM
fg:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(aN == 6) != 0 {
		goto fh
	}
	hr = as
fi:
	cI = hr
p:
	nq = m.G1
	if nq == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	nA = m.G1
	if nA == 1 {
		e = B
		f = az
		g = bI
		h = aH
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 2
		goto a
	}
	cJ = hs
	goto eI
eM:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 12
	mK = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = *(*int32)(unsafe.Add(a, uint32(ew)))
	mM = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	cD = mL
	cE = mN
	bJ = mM
	goto eN
d:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = aX
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = aU
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = aW
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 12
	hs = 0
	goto y
eO:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	aN = mU
	goto eP
eQ:
	ex = 0
	m.StepsLeft = b - 1
	mW = Fn5004(m, cD, 2801, ex, ex)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		aU = cD
		aV = cE
		aW = bJ
		aX = ex
		goto d
	}
	cF = mW
	goto eR
eS:
	m.StepsLeft = b - 1
	mZ = Fn4036(m, cF)
	a = m.M
	b = m.StepsLeft
	hj = 1
	m0 = m.G1
	if m0 == hj {
		aU = cF
		aV = cE
		aW = bJ
		aX = hj
		goto d
	}
	as = mZ
	goto eT
eU:
	m.StepsLeft = b - 1
	m2 = Fn650(m)
	a = m.M
	b = m.StepsLeft
	bK = m2
	goto eV
eW:
	hk = m3
	goto eX
eY:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(aN == 2) != 0 {
		goto fk
	}
	hl = bK
fl:
	bk = hl
	goto eZ
fk:
	m.StepsLeft = b - 1
	m5 = Fn646(m)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		aU = as
		aV = bK
		aW = bJ
		aX = 2
		goto d
	}
	hl = m5
	goto fl
e0:
	m8 = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	ey = base.B2i32(m8 != 1)
	goto e1
e2:
	m.StepsLeft = b - 1
	hm = Fn601(m, bk)
	a = m.M
	b = m.StepsLeft
	hn = base.B2i32(hm == 0)
	if hm == 0 {
		bL = bk
		ez = hn
		goto e7
	}
	cG = hn
	goto e3
e4:
	m.StepsLeft = b - 1
	nb = Fn3995(m, as)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		aU = as
		aV = bk
		aW = cG
		aX = 3
		goto d
	}
	cH = nb
	goto e5
e6:
	if cH == 0 {
		hp = cH
		hq = cG
		goto fg
	}
	cI = as
	goto p
e8:
	m.StepsLeft = b - 1
	nf = Fn606(m, as)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		aU = as
		aV = bL
		aW = ez
		aX = 4
		goto d
	}
	bM = nf
	goto e9
fa:
	ni = base.B2i32(bL == bM)
	if bL == bM {
		cI = as
		goto p
	}
	eA = ni
	goto fb
fc:
	m.StepsLeft = b - 1
	nk = Fn3995(m, as)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		aU = as
		aV = eA
		aW = bM
		aX = 5
		goto d
	}
	eB = nk
	goto fd
fe:
	ho = nm
	goto ff
fh:
	m.StepsLeft = b - 1
	no = Fn4104(m, as)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		aU = as
		aV = hp
		aW = hq
		aX = 6
		goto d
	}
	hr = no
	goto fi
fj:
	hs = cI
	goto y
eJ:
	m.StepsLeft = b - 1
	nC = Fn4079(m, c, cJ)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		e = B
		f = az
		g = cJ
		h = aH
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 3
		goto a
	}
	eD = nC
	goto eK
eL:
	bo = az
	bp = eD
	U = 16911781
	goto j
ak:
	cK = ht
	goto al
am:
	if cK != 0 {
		cZ = az
		c0 = cK
		a7 = aH
		goto m
	}
	hu = az & 3
	if hu != 0 {
		cZ = az
		c0 = hu
		a7 = aH
		goto m
	}
	hv = *(*int32)(unsafe.Add(a, uint32(az)))
	nH = base.B2i32(hv&8223 != 8194)
	if hv&8223 != 8194 {
		cZ = az
		c0 = nH
		a7 = aH
		goto m
	}
	hw = az - -64
	nI = *(*int32)(unsafe.Add(a, uint32(hw)))
	ay = nI
	eE = hw
	goto an
ao:
	eF = 0
	nK = m.G1
	if nK == 2 {
		goto fm
	}
	cL = ak
	cM = eF
	bN = eF
fn:
	nS = m.G1
	if nS == 2 {
		goto fo
	}
	aO = eF
fp:
	nZ = m.G1
	hx = 0
	if base.B2i32(nZ == hx)|base.B2i32(aO == hx) != 0 {
		goto fq
	}
	cN = cL
fr:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(aO == 1) != 0 {
		goto fs
	}
	at = cN
ft:
	n5 = m.G1
	if n5 == 0 {
		goto fu
	}
	bO = cM
fv:
	n7 = m.G1
	if bO != 0 {
		goto fw
	}
	hz = 1
fx:
	if hz != 0 {
		goto fy
	}
	bl = bO
fz:
	ob = m.G1
	if ob == 0 {
		goto fA
	}
	eI = bN
fB:
	od = m.G1
	if od|eI == 0 {
		goto fC
	}
	cO = eI
fD:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(aO == 3) != 0 {
		goto fE
	}
	cP = bl
fF:
	oh = m.G1
	if oh == 0 {
		goto fG
	}
	bP = cP
	eJ = cO
fH:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(aO == 4) != 0 {
		goto fI
	}
	bQ = eJ
fJ:
	ol = m.G1
	if ol == 0 {
		goto fK
	}
	eK = bP
fL:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(aO == 5) != 0 {
		goto fM
	}
	eL = eK
fN:
	oq = m.G1
	if eL != 0 {
		goto fO
	}
	hD = 1
fP:
	if hD == 0 {
		cQ = at
		goto q
	}
	hE = eL
	hF = bQ
fQ:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(aO == 6) != 0 {
		goto fR
	}
	hG = at
fS:
	cQ = hG
q:
	ou = m.G1
	if ou == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	oE = m.G1
	if oE == 1 {
		e = B
		f = ay
		g = eE
		h = aH
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 4
		goto a
	}
	cR = hH
	goto ap
fm:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 12
	nO = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(nO)))
	nP = *(*int32)(unsafe.Add(a, uint32(eG)))
	nQ = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	cL = nP
	cM = nR
	bN = nQ
	goto fn
e:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = a1
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aY
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = a0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 12
	hH = 0
	goto z
fo:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	aO = nY
	goto fp
fq:
	eH = 0
	m.StepsLeft = b - 1
	n0 = Fn5004(m, cL, 2801, eH, eH)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		aY = cL
		aZ = cM
		a0 = bN
		a1 = eH
		goto e
	}
	cN = n0
	goto fr
fs:
	m.StepsLeft = b - 1
	n3 = Fn4036(m, cN)
	a = m.M
	b = m.StepsLeft
	hy = 1
	n4 = m.G1
	if n4 == hy {
		aY = cN
		aZ = cM
		a0 = bN
		a1 = hy
		goto e
	}
	at = n3
	goto ft
fu:
	m.StepsLeft = b - 1
	n6 = Fn650(m)
	a = m.M
	b = m.StepsLeft
	bO = n6
	goto fv
fw:
	hz = n7
	goto fx
fy:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(aO == 2) != 0 {
		goto fU
	}
	hA = bO
fV:
	bl = hA
	goto fz
fU:
	m.StepsLeft = b - 1
	n9 = Fn646(m)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		aY = at
		aZ = bO
		a0 = bN
		a1 = 2
		goto e
	}
	hA = n9
	goto fV
fA:
	oc = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	eI = base.B2i32(oc != 1)
	goto fB
fC:
	m.StepsLeft = b - 1
	hB = Fn601(m, bl)
	a = m.M
	b = m.StepsLeft
	hC = base.B2i32(hB == 0)
	if hB == 0 {
		bP = bl
		eJ = hC
		goto fH
	}
	cO = hC
	goto fD
fE:
	m.StepsLeft = b - 1
	of = Fn3995(m, at)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		aY = at
		aZ = bl
		a0 = cO
		a1 = 3
		goto e
	}
	cP = of
	goto fF
fG:
	if cP == 0 {
		hE = cP
		hF = cO
		goto fQ
	}
	cQ = at
	goto q
fI:
	m.StepsLeft = b - 1
	oj = Fn606(m, at)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		aY = at
		aZ = bP
		a0 = eJ
		a1 = 4
		goto e
	}
	bQ = oj
	goto fJ
fK:
	om = base.B2i32(bP == bQ)
	if bP == bQ {
		cQ = at
		goto q
	}
	eK = om
	goto fL
fM:
	m.StepsLeft = b - 1
	oo = Fn3995(m, at)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		aY = at
		aZ = eK
		a0 = bQ
		a1 = 5
		goto e
	}
	eL = oo
	goto fN
fO:
	hD = oq
	goto fP
fR:
	m.StepsLeft = b - 1
	os = Fn4104(m, at)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		aY = at
		aZ = hE
		a0 = hF
		a1 = 6
		goto e
	}
	hG = os
	goto fS
fT:
	hH = cQ
	goto z
aq:
	m.StepsLeft = b - 1
	oG = Fn4079(m, c, cR)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		e = B
		f = ay
		g = cR
		h = aH
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 5
		goto a
	}
	hI = oG
	goto ar
as:
	hJ = 16897137
	hK = base.B2i32(ay == ak)
	if ay == ak {
		bo = ay
		bp = hK
		U = hJ
		goto j
	}
	eN = hK
	a2 = hJ
	goto at
au:
	hL = 1
	m.StepsLeft = b - 1
	oK = Fn4020(m, c, 16909121, hL)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == hL {
		e = B
		f = ay
		g = eN
		h = a2
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 6
		goto a
	}
	eO = oK
	goto av
aw:
	eP = 0
	oN = m.G1
	if oN == 2 {
		goto fW
	}
	cS = ay
	cT = eP
	bR = eP
fX:
	oV = m.G1
	if oV == 2 {
		goto fY
	}
	aP = eP
fZ:
	o2 = m.G1
	hM = 0
	if base.B2i32(o2 == hM)|base.B2i32(aP == hM) != 0 {
		goto f0
	}
	cU = cS
f1:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(aP == 1) != 0 {
		goto f2
	}
	au = cU
f3:
	o8 = m.G1
	if o8 == 0 {
		goto f4
	}
	bS = cT
f5:
	pa = m.G1
	if bS != 0 {
		goto f6
	}
	hO = 1
f7:
	if hO != 0 {
		goto f8
	}
	bm = bS
f9:
	pe = m.G1
	if pe == 0 {
		goto ga
	}
	eS = bR
gb:
	pg = m.G1
	if pg|eS == 0 {
		goto gc
	}
	cV = eS
gd:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(aP == 3) != 0 {
		goto ge
	}
	cW = bm
gf:
	pk = m.G1
	if pk == 0 {
		goto gg
	}
	bT = cW
	eT = cV
gh:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(aP == 4) != 0 {
		goto gi
	}
	bU = eT
gj:
	po = m.G1
	if po == 0 {
		goto gk
	}
	eU = bT
gl:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(aP == 5) != 0 {
		goto gm
	}
	eV = eU
gn:
	pt = m.G1
	if eV != 0 {
		goto gp
	}
	hS = 1
gq:
	if hS == 0 {
		cX = au
		goto r
	}
	hT = eV
	hU = bU
gr:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(aP == 6) != 0 {
		goto gs
	}
	hV = au
gt:
	cX = hV
r:
	px = m.G1
	if px == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	pH = m.G1
	if pH == 1 {
		e = B
		f = ay
		g = eO
		h = a2
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 7
		goto a
	}
	cY = hW
	goto ax
fW:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 12
	oR = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	oT = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	cS = oS
	cT = oU
	bR = oT
	goto fX
f:
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = a6
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + 4
	pD = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = a3
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(eW)+8)) = a5
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 12
	hW = 0
	goto A
fY:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 4
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	aP = o1
	goto fZ
f0:
	eR = 0
	m.StepsLeft = b - 1
	o3 = Fn5004(m, cS, 2801, eR, eR)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		a3 = cS
		a4 = cT
		a5 = bR
		a6 = eR
		goto f
	}
	cU = o3
	goto f1
f2:
	m.StepsLeft = b - 1
	o6 = Fn4036(m, cU)
	a = m.M
	b = m.StepsLeft
	hN = 1
	o7 = m.G1
	if o7 == hN {
		a3 = cU
		a4 = cT
		a5 = bR
		a6 = hN
		goto f
	}
	au = o6
	goto f3
f4:
	m.StepsLeft = b - 1
	o9 = Fn650(m)
	a = m.M
	b = m.StepsLeft
	bS = o9
	goto f5
f6:
	hO = pa
	goto f7
f8:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(aP == 2) != 0 {
		goto gv
	}
	hP = bS
gw:
	bm = hP
	goto f9
gv:
	m.StepsLeft = b - 1
	pc = Fn646(m)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		a3 = au
		a4 = bS
		a5 = bR
		a6 = 2
		goto f
	}
	hP = pc
	goto gw
ga:
	pf = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	eS = base.B2i32(pf != 1)
	goto gb
gc:
	m.StepsLeft = b - 1
	hQ = Fn601(m, bm)
	a = m.M
	b = m.StepsLeft
	hR = base.B2i32(hQ == 0)
	if hQ == 0 {
		bT = bm
		eT = hR
		goto gh
	}
	cV = hR
	goto gd
ge:
	m.StepsLeft = b - 1
	pi = Fn3995(m, au)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		a3 = au
		a4 = bm
		a5 = cV
		a6 = 3
		goto f
	}
	cW = pi
	goto gf
gg:
	if cW == 0 {
		hT = cW
		hU = cV
		goto gr
	}
	cX = au
	goto r
gi:
	m.StepsLeft = b - 1
	pm = Fn606(m, au)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == 1 {
		a3 = au
		a4 = bT
		a5 = eT
		a6 = 4
		goto f
	}
	bU = pm
	goto gj
gk:
	pp = base.B2i32(bT == bU)
	if bT == bU {
		cX = au
		goto r
	}
	eU = pp
	goto gl
gm:
	m.StepsLeft = b - 1
	pr = Fn3995(m, au)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		a3 = au
		a4 = eU
		a5 = bU
		a6 = 5
		goto f
	}
	eV = pr
	goto gn
gp:
	hS = pt
	goto gq
gs:
	m.StepsLeft = b - 1
	pv = Fn4104(m, au)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		a3 = au
		a4 = hT
		a5 = hU
		a6 = 6
		goto f
	}
	hV = pv
	goto gt
gu:
	hW = cX
	goto A
ay:
	m.StepsLeft = b - 1
	pJ = Fn4079(m, c, cY)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		e = B
		f = ay
		g = cY
		h = a2
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 8
		goto a
	}
	eX = pJ
	goto az
aA:
	hX = 1
	m.StepsLeft = b - 1
	pM = Fn4020(m, c, 16909086, hX)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == hX {
		e = B
		f = ay
		g = eX
		h = a2
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 9
		goto a
	}
	eY = pM
	goto aB
aC:
	aE = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	pQ = base.B2i32(aE == 0)
	if aE == 0 {
		a9 = aE
		ba = pQ
		bb = a7
		goto h
	}
	hY = aE & 3
	if hY != 0 {
		a9 = aE
		ba = hY
		bb = a7
		goto h
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	pR = base.B2i32(hZ&8223 != 8194)
	if hZ&8223 != 8194 {
		a9 = aE
		ba = pR
		bb = a7
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aE - -64)))
	if a8 == 0 {
		goto B
	}
	if a8&3 != 0 {
		goto B
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	pS = base.B2i32(h0&30 == 2)
	if h0&30 == 2 {
		a9 = aE
		ba = pS
		bb = a8
		goto h
	}
B:
	h1 = aE
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h1+8)))
	pT = base.B2i32(aQ == 0)
	if aQ == 0 {
		a9 = aQ
		ba = pT
		bb = a8
		goto h
	}
	h2 = aQ & 3
	if h2 != 0 {
		a9 = aQ
		ba = h2
		bb = a8
		goto h
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	pU = base.B2i32(h3&31 == 28)
	if h3&31 == 28 {
		h1 = aQ
		goto gx
	}
	a9 = aQ
	ba = pU
	bb = a8
h:
	aI = a9
	eZ = ba
	c1 = bb
	goto aD
aE:
	e0 = 0
	pW = m.G1
	if pW == 2 {
		goto gy
	}
	c2 = aI
	c3 = e0
	bV = e0
gz:
	p4 = m.G1
	if p4 == 2 {
		goto gA
	}
	aR = e0
gB:
	qb = m.G1
	h4 = 0
	if base.B2i32(qb == h4)|base.B2i32(aR == h4) != 0 {
		goto gC
	}
	c4 = c2
gD:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(aR == 1) != 0 {
		goto gE
	}
	av = c4
gF:
	qh = m.G1
	if qh == 0 {
		goto gG
	}
	bW = c3
gH:
	qj = m.G1
	if bW != 0 {
		goto gI
	}
	h6 = 1
gJ:
	if h6 != 0 {
		goto gK
	}
	bn = bW
gL:
	qn = m.G1
	if qn == 0 {
		goto gM
	}
	e3 = bV
gN:
	qp = m.G1
	if qp|e3 == 0 {
		goto gO
	}
	c5 = e3
gP:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(aR == 3) != 0 {
		goto gQ
	}
	c6 = bn
gR:
	qt = m.G1
	if qt == 0 {
		goto gS
	}
	bX = c6
	e4 = c5
gT:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(aR == 4) != 0 {
		goto gU
	}
	bY = e4
gV:
	qx = m.G1
	if qx == 0 {
		goto gW
	}
	e5 = bX
gX:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(aR == 5) != 0 {
		goto gY
	}
	e6 = e5
gZ:
	qC = m.G1
	if e6 != 0 {
		goto g0
	}
	ia = 1
g1:
	if ia == 0 {
		c7 = av
		goto s
	}
	ib = e6
	ic = bY
g2:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(aR == 6) != 0 {
		goto g3
	}
	id = av
g4:
	c7 = id
s:
	qG = m.G1
	if qG == 0 {
		goto g5
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qQ = m.G1
	if qQ == 1 {
		e = B
		f = aI
		g = eZ
		h = c1
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 10
		goto a
	}
	c8 = ie
	goto aF
gy:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 12
	p0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	p2 = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	p3 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	c2 = p1
	c3 = p3
	bV = p2
	goto gz
g:
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = bf
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 4
	qM = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bc
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(e7)+8)) = be
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 12
	ie = 0
	goto C
gA:
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 - 4
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	aR = qa
	goto gB
gC:
	e2 = 0
	m.StepsLeft = b - 1
	qc = Fn5004(m, c2, 2801, e2, e2)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		bc = c2
		bd = c3
		be = bV
		bf = e2
		goto g
	}
	c4 = qc
	goto gD
gE:
	m.StepsLeft = b - 1
	qf = Fn4036(m, c4)
	a = m.M
	b = m.StepsLeft
	h5 = 1
	qg = m.G1
	if qg == h5 {
		bc = c4
		bd = c3
		be = bV
		bf = h5
		goto g
	}
	av = qf
	goto gF
gG:
	m.StepsLeft = b - 1
	qi = Fn650(m)
	a = m.M
	b = m.StepsLeft
	bW = qi
	goto gH
gI:
	h6 = qj
	goto gJ
gK:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(aR == 2) != 0 {
		goto g6
	}
	h7 = bW
g7:
	bn = h7
	goto gL
g6:
	m.StepsLeft = b - 1
	ql = Fn646(m)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		bc = av
		bd = bW
		be = bV
		bf = 2
		goto g
	}
	h7 = ql
	goto g7
gM:
	qo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	e3 = base.B2i32(qo != 1)
	goto gN
gO:
	m.StepsLeft = b - 1
	h8 = Fn601(m, bn)
	a = m.M
	b = m.StepsLeft
	h9 = base.B2i32(h8 == 0)
	if h8 == 0 {
		bX = bn
		e4 = h9
		goto gT
	}
	c5 = h9
	goto gP
gQ:
	m.StepsLeft = b - 1
	qr = Fn3995(m, av)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		bc = av
		bd = bn
		be = c5
		bf = 3
		goto g
	}
	c6 = qr
	goto gR
gS:
	if c6 == 0 {
		ib = c6
		ic = c5
		goto g2
	}
	c7 = av
	goto s
gU:
	m.StepsLeft = b - 1
	qv = Fn606(m, av)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		bc = av
		bd = bX
		be = e4
		bf = 4
		goto g
	}
	bY = qv
	goto gV
gW:
	qy = base.B2i32(bX == bY)
	if bX == bY {
		c7 = av
		goto s
	}
	e5 = qy
	goto gX
gY:
	m.StepsLeft = b - 1
	qA = Fn3995(m, av)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		bc = av
		bd = e5
		be = bY
		bf = 5
		goto g
	}
	e6 = qA
	goto gZ
g0:
	ia = qC
	goto g1
g3:
	m.StepsLeft = b - 1
	qE = Fn4104(m, av)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		bc = av
		bd = ib
		be = ic
		bf = 6
		goto g
	}
	id = qE
	goto g4
g5:
	ie = c7
	goto C
aG:
	m.StepsLeft = b - 1
	qS = Fn4079(m, c, c8)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		e = B
		f = aI
		g = c8
		h = c1
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 11
		goto a
	}
	ig = qS
	goto aH
aI:
	ih = 16911781
	qV = base.B2i32(aI == ao)
	if aI == ao {
		bo = aI
		bp = qV
		U = ih
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+144)) = ao
	c9 = ae + 144
	e8 = ih
	goto aJ
aK:
	m.StepsLeft = b - 1
	qX = Fn3921(m, c, 16909080, c9)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		e = B
		f = aI
		g = c9
		h = e8
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 12
		goto a
	}
	ii = qX
	goto aL
aM:
	ij = 0
	q0 = m.G1
	if q0 == 2 {
		goto g8
	}
	fa = c
	bZ = U
	fb = ij
g9:
	q8 = m.G1
	if q8 == 2 {
		goto ha
	}
	fc = ij
hb:
	rf = m.G1
	if rf == 0 {
		goto hc
	}
	da = fa
hd:
	rh = m.G1
	ik = 0
	if base.B2i32(rh == ik)|base.B2i32(fc == ik) != 0 {
		goto he
	}
hf:
	rj = m.G1
	if rj == 0 {
		goto hg
	}
	db = da
hh:
	rk = m.G1
	if rk == 0 {
		goto hi
	}
	fd = fb
hj:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(fc == 1) != 0 {
		goto hk
	}
	in = db
hl:
	rp = m.G1
	if rp == 0 {
		goto hm
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rz = m.G1
	if rz == 1 {
		e = B
		f = bo
		g = bp
		h = U
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 13
		goto a
	}
	is = ir
	goto aN
g8:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 12
	q4 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q5 = *(*int32)(unsafe.Add(a, uint32(e9)))
	q6 = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	fa = q5
	bZ = q6
	fb = q7
	goto g9
E:
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = iq
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 4
	rv = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = io
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = ip
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + 12
	ir = 0
	goto D
ha:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 4
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	fc = re
	goto hb
hc:
	if bZ != 0 {
		db = fa
		goto hh
	}
	rg = *(*int32)(unsafe.Add(a, _consts[35]))
	da = rg
	goto hd
he:
	il = 0
	m.StepsLeft = b - 1
	Fn1016(m, da, 16820794, il)
	a = m.M
	b = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		io = da
		ip = fb
		iq = il
		goto E
	}
	goto hf
hg:
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	m.StepsLeft = b - 1
	rl = Fn6046(m, bZ)
	a = m.M
	b = m.StepsLeft
	fd = rl
	goto hj
hk:
	m.StepsLeft = b - 1
	rn = Fn4020(m, db, bZ, fd)
	a = m.M
	b = m.StepsLeft
	im = 1
	ro = m.G1
	if ro == im {
		io = db
		ip = fd
		iq = im
		goto E
	}
	in = rn
	goto hl
hm:
	ir = in
	goto D
aO:
	it = aj + 16
	rB = *(*int32)(unsafe.Add(a, uint32(it)))
	rC = *(*int32)(unsafe.Add(a, uint32(rB+12)))
	aF = it
	dc = rC
	goto aP
aQ:
	rE = m.G1
	if rE == 2 {
		goto hn
	}
	b0 = dc
ho:
	rL = m.G1
	if rL == 2 {
		goto hp
	}
	iu = 0
hq:
	rS = m.G1
	if rS == 0 {
		goto hr
	}
	dd = b0
hs:
	rT = m.G1
	iw = 0
	if base.B2i32(rT == iw)|base.B2i32(iu == iw) != 0 {
		goto ht
	}
	iy = dd
hu:
	rW = m.G1
	if rW == 0 {
		goto hv
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	r7 = m.G1
	if r7 == 1 {
		e = B
		f = aF
		g = dc
		h = U
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 14
		goto a
	}
	de = iA
	goto aR
hn:
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH - 4
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	b0 = rK
	goto ho
hw:
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = ix
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	iz = 4
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 + iz
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = dd
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 + iz
	iA = 0
	goto F
hp:
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO - 4
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	iu = rR
	goto hq
hr:
	if 170 < uint32(b0) {
		goto hx
	}
	iv = b0
hy:
	dd = iv
	goto hs
hx:
	iv = int32(uint32(b0) >> 4)
	goto hy
ht:
	ix = 0
	m.StepsLeft = b - 1
	rU = Fn4333(m, dd, ix)
	a = m.M
	b = m.StepsLeft
	rV = m.G1
	if rV == 1 {
		goto hw
	}
	iy = rU
	goto hu
hv:
	iA = iy
	goto F
aS:
	ff = 0
	r9 = m.G1
	if r9 == 2 {
		goto hz
	}
	fh = c
	aJ = de
	iB = ff
hA:
	sh = m.G1
	if sh == 2 {
		goto hB
	}
	fi = ff
hC:
	so = m.G1
	if so == 0 {
		goto hD
	}
	iC = ff
	df = iB
hE:
	sq = m.G1
	if sq == 0 {
		goto hF
	}
hG:
	ss = m.G1
	iD = 0
	if base.B2i32(ss == iD)|base.B2i32(fi == iD) != 0 {
		goto hH
	}
	fk = aJ
hI:
	sv = m.G1
	if sv == 0 {
		goto hJ
	}
hK:
	dg = fk
hL:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(fi == 1) != 0 {
		goto hM
	}
	iF = dg
hN:
	sz = m.G1
	if sz == 0 {
		goto hO
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	sJ = m.G1
	if sJ == 1 {
		e = B
		f = aF
		g = de
		h = U
		i = c
		j = ap
		k = aj
		l = ak
		n = ao
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 15
		goto a
	}
	iJ = iI
	goto aT
hz:
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc - 12
	sd = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(sd)))
	se = *(*int32)(unsafe.Add(a, uint32(fg)))
	sf = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	sg = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	fh = se
	aJ = sf
	iB = sg
	goto hA
H:
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = iH
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE + 4
	sF = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fh
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = iG
	*(*int32)(unsafe.Add(a, uint32(fl)+8)) = df
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI + 12
	iI = 0
	goto G
hB:
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk - 4
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	fi = sn
	goto hC
hD:
	sp = m.G0
	fj = sp - 16
	m.G0 = fj
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = aJ
	iC = base.B2i32(aJ == 0)
	df = fj
	goto hE
hF:
	if iC != 0 {
		goto I
	}
	if aJ&3 != 0 {
		goto I
	}
	sr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if sr&31 == 5 {
		dg = aJ
		goto hL
	}
I:
	goto hG
hH:
	m.StepsLeft = b - 1
	st = Fn2845(m, aJ, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	su = m.G1
	if su == 1 {
		iG = aJ
		iH = 0
		goto H
	}
	fk = st
	goto hI
hJ:
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = fk
	goto hK
hM:
	m.StepsLeft = b - 1
	sx = Fn4079(m, fh, dg)
	a = m.M
	b = m.StepsLeft
	iE = 1
	sy = m.G1
	if sy == iE {
		iG = dg
		iH = iE
		goto H
	}
	iF = sx
	goto hN
hO:
	m.G0 = df + 16
	iI = iF
	goto G
aU:
	iK = *(*int32)(unsafe.Add(a, uint32(aF)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK+12)))
	iM = *(*int32)(unsafe.Add(a, uint32(iK+8)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM+20)))
	b1 = base.B2i32(iL == iN)
	ad = iL
	b2 = iM
	ab = iN
	goto aV
aW:
	iO = sL
	goto aX
aY:
	sM = m.G1
	if base.B2i32(sM == 0)|base.B2i32(d == 16) != 0 {
		goto hP
	}
	fm = b1
hQ:
	th = m.G1
	if th == 0 {
		goto hR
	}
	di = fm
hS:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(d == 17) != 0 {
		goto hT
	}
	iW = di
hU:
	tl = m.G1
	if tl != 0 {
		goto hV
	}
	tm = *(*int32)(unsafe.Add(a, uint32(aF)))
	iX = tm + 8
	tn = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = iX
	iZ = tn
hW:
	i0 = iY
	af = iZ
	goto aZ
hP:
	sN = m.G1
	if sN == 2 {
		goto hX
	}
	b3 = ab
hY:
	sU = m.G1
	if sU == 2 {
		goto hZ
	}
	iP = 0
h0:
	s1 = m.G1
	if s1 == 0 {
		goto h1
	}
	dh = b3
h2:
	s2 = m.G1
	iR = 0
	if base.B2i32(s2 == iR)|base.B2i32(iP == iR) != 0 {
		goto h3
	}
	iT = dh
h4:
	s5 = m.G1
	if s5 == 0 {
		goto h5
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	tg = m.G1
	if tg == 1 {
		e = B
		f = aF
		g = b1
		h = U
		i = c
		j = ad
		k = b2
		l = ak
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 16
		goto a
	}
	fm = iV
	goto hQ
hX:
	sO = m.G2
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sQ - 4
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	b3 = sT
	goto hY
h6:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = iS
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	iU = 4
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + iU
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = dh
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf + iU
	iV = 0
	goto J
hZ:
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX - 4
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	iP = s0
	goto h0
h1:
	if 170 < uint32(b3) {
		goto h7
	}
	iQ = b3
h8:
	dh = iQ
	goto h2
h7:
	iQ = int32(uint32(b3) >> 4)
	goto h8
h3:
	iS = 0
	m.StepsLeft = b - 1
	s3 = Fn4333(m, dh, iS)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		goto h6
	}
	iT = s3
	goto h4
h5:
	iV = iT
	goto J
hR:
	*(*int32)(unsafe.Add(a, uint32(ae)+128)) = fm
	di = ae + 128
	goto hS
hT:
	m.StepsLeft = b - 1
	tj = Fn3921(m, c, 16908757, di)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		e = B
		f = aF
		g = di
		h = U
		i = c
		j = ad
		k = b2
		l = ak
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 17
		goto a
	}
	iW = tj
	goto hU
hV:
	iY = iW
	iZ = b2
	goto hW
a0:
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b4 = base.B2i32(tp&15 != 8)
	goto a1
a2:
	i1 = tq
	goto a3
a4:
	tr = m.G1
	if base.B2i32(tr == 0)|base.B2i32(d == 18) != 0 {
		goto h9
	}
	i3 = b4
ia:
	dj = i3
	goto a5
h9:
	i2 = 18
	m.StepsLeft = b - 1
	ts = Fn4020(m, c, 16905474, i2)
	a = m.M
	b = m.StepsLeft
	tt = m.G1
	if tt == 1 {
		e = B
		f = aF
		g = b4
		h = U
		i = c
		j = ad
		k = af
		l = ak
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = i2
		goto a
	}
	i3 = ts
	goto ia
a6:
	m.StepsLeft = b - 1
	tv = Fn3008(m, B)
	a = m.M
	b = m.StepsLeft
	tw = m.G1
	if tw == 1 {
		e = B
		f = aF
		g = dj
		h = U
		i = c
		j = ad
		k = af
		l = ak
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 19
		goto a
	}
	A = tv
	goto a7
a8:
	ty = *(*int32)(unsafe.Add(a, _consts[88]))
	dk = ty
	goto a9
ba:
	i4 = tz
	goto bb
bc:
	fn = dk
	fo = dj
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(d == 20) != 0 {
		goto ic
	}
	bq = fn
id:
	tD = m.G1
	if tD == 0 {
		goto ie
	}
	i6 = fo
ig:
	dl = bq
	dm = i6
	goto bd
ic:
	m.StepsLeft = b - 1
	tB = Fn4342(m, 16812606, 3)
	a = m.M
	b = m.StepsLeft
	tC = m.G1
	if tC == 1 {
		e = B
		f = fn
		g = fo
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 20
		goto a
	}
	bq = tB
	goto id
ie:
	*(*int32)(unsafe.Add(a, _consts[88])) = bq
	i5 = base.B2i32(bq == 0)
	if bq == 0 {
		fn = bq
		fo = i5
		goto ib
	}
	i6 = i5
	goto ig
be:
	m.StepsLeft = b - 1
	tF = Fn4347(m, dl)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		e = B
		f = dl
		g = dm
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = ah
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 21
		goto a
	}
	C = tF
	goto bf
bg:
	tI = *(*int32)(unsafe.Add(a, _consts[89]))
	dn = tI
	goto bh
bi:
	i7 = tJ
	goto bj
bk:
	fp = dn
	fq = dm
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(d == 22) != 0 {
		goto ii
	}
	br = fp
ij:
	tN = m.G1
	if tN == 0 {
		goto ik
	}
	i9 = fq
il:
	do = br
	dp = i9
	goto bl
ii:
	m.StepsLeft = b - 1
	tL = Fn4342(m, 16783922, 3)
	a = m.M
	b = m.StepsLeft
	tM = m.G1
	if tM == 1 {
		e = B
		f = fp
		g = fq
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = C
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 22
		goto a
	}
	br = tL
	goto ij
ik:
	*(*int32)(unsafe.Add(a, _consts[89])) = br
	i8 = base.B2i32(br == 0)
	if br == 0 {
		fp = br
		fq = i8
		goto ih
	}
	i9 = i8
	goto il
bm:
	m.StepsLeft = b - 1
	tP = Fn4347(m, do)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		e = B
		f = do
		g = dp
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = C
		u = ac
		v = L
		w = Z
		x = X
		y = F
		z = 23
		goto a
	}
	D = tP
	goto bn
bo:
	tS = *(*int32)(unsafe.Add(a, _consts[90]))
	dq = tS
	goto bp
bq:
	ja = tT
	goto br
bs:
	fr = dq
	fs = dp
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(d == 24) != 0 {
		goto in
	}
	bs = fr
io:
	tX = m.G1
	if tX == 0 {
		goto ip
	}
	jc = fs
iq:
	dr = bs
	ds = jc
	goto bt
in:
	m.StepsLeft = b - 1
	tV = Fn4342(m, 16812603, 6)
	a = m.M
	b = m.StepsLeft
	tW = m.G1
	if tW == 1 {
		e = B
		f = fr
		g = fs
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = C
		u = D
		v = L
		w = Z
		x = X
		y = F
		z = 24
		goto a
	}
	bs = tV
	goto io
ip:
	*(*int32)(unsafe.Add(a, _consts[90])) = bs
	jb = base.B2i32(bs == 0)
	if bs == 0 {
		fr = bs
		fs = jb
		goto im
	}
	jc = jb
	goto iq
bu:
	m.StepsLeft = b - 1
	tZ = Fn4347(m, dr)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		e = B
		f = dr
		g = ds
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = C
		u = D
		v = L
		w = Z
		x = X
		y = F
		z = 25
		goto a
	}
	G = tZ
	goto bv
bw:
	t2 = *(*int32)(unsafe.Add(a, _consts[91]))
	dt = t2
	goto bx
by:
	jd = t3
	goto bz
bA:
	ft = dt
	fu = ds
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(d == 26) != 0 {
		goto is
	}
	bt = ft
it:
	t7 = m.G1
	if t7 == 0 {
		goto iu
	}
	jf = fu
iv:
	du = bt
	dv = jf
	goto bB
is:
	m.StepsLeft = b - 1
	t5 = Fn4342(m, 16778770, 3)
	a = m.M
	b = m.StepsLeft
	t6 = m.G1
	if t6 == 1 {
		e = B
		f = ft
		g = fu
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = C
		u = D
		v = L
		w = G
		x = X
		y = F
		z = 26
		goto a
	}
	bt = t5
	goto it
iu:
	*(*int32)(unsafe.Add(a, _consts[91])) = bt
	je = base.B2i32(bt == 0)
	if bt == 0 {
		ft = bt
		fu = je
		goto ir
	}
	jf = je
	goto iv
bC:
	m.StepsLeft = b - 1
	t9 = Fn4347(m, du)
	a = m.M
	b = m.StepsLeft
	ua = m.G1
	if ua == 1 {
		e = B
		f = du
		g = dv
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = C
		u = D
		v = L
		w = G
		x = X
		y = F
		z = 27
		goto a
	}
	I = t9
	goto bD
bE:
	uc = *(*int32)(unsafe.Add(a, _consts[92]))
	dw = uc
	goto bF
bG:
	jg = ud
	goto bH
bI:
	fv = dw
	fw = dv
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ue = m.G1
	if base.B2i32(ue == 0)|base.B2i32(d == 28) != 0 {
		goto ix
	}
	bu = fv
iy:
	uh = m.G1
	if uh == 0 {
		goto iz
	}
	ji = fw
iA:
	dx = bu
	dy = ji
	goto bJ
ix:
	m.StepsLeft = b - 1
	uf = Fn4342(m, 16783325, 4)
	a = m.M
	b = m.StepsLeft
	ug = m.G1
	if ug == 1 {
		e = B
		f = fv
		g = fw
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = C
		u = D
		v = L
		w = G
		x = I
		y = F
		z = 28
		goto a
	}
	bu = uf
	goto iy
iz:
	*(*int32)(unsafe.Add(a, _consts[92])) = bu
	jh = base.B2i32(bu == 0)
	if bu == 0 {
		fv = bu
		fw = jh
		goto iw
	}
	ji = jh
	goto iA
bK:
	m.StepsLeft = b - 1
	uj = Fn4347(m, dx)
	a = m.M
	b = m.StepsLeft
	uk = m.G1
	if uk == 1 {
		e = B
		f = dx
		g = dy
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = W
		q = S
		r = Q
		s = N
		t = C
		u = D
		v = L
		w = G
		x = I
		y = F
		z = 29
		goto a
	}
	E = uj
	goto bL
bM:
	um = *(*int32)(unsafe.Add(a, _consts[93]))
	dz = um
	goto bN
bO:
	jj = un
	goto bP
bQ:
	fx = dz
	fy = dy
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(d == 30) != 0 {
		goto iC
	}
	bv = fx
iD:
	ur = m.G1
	if ur == 0 {
		goto iE
	}
	jl = fy
iF:
	dA = bv
	dB = jl
	goto bR
iC:
	m.StepsLeft = b - 1
	up = Fn4342(m, 16783039, 7)
	a = m.M
	b = m.StepsLeft
	uq = m.G1
	if uq == 1 {
		e = B
		f = fx
		g = fy
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = E
		q = S
		r = Q
		s = N
		t = C
		u = D
		v = L
		w = G
		x = I
		y = F
		z = 30
		goto a
	}
	bv = up
	goto iD
iE:
	*(*int32)(unsafe.Add(a, _consts[93])) = bv
	jk = base.B2i32(bv == 0)
	if bv == 0 {
		fx = bv
		fy = jk
		goto iB
	}
	jl = jk
	goto iF
bS:
	m.StepsLeft = b - 1
	ut = Fn4347(m, dA)
	a = m.M
	b = m.StepsLeft
	uu = m.G1
	if uu == 1 {
		e = B
		f = dA
		g = dB
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = E
		q = S
		r = Q
		s = N
		t = C
		u = D
		v = L
		w = G
		x = I
		y = F
		z = 31
		goto a
	}
	H = ut
	goto bT
bU:
	uw = *(*int32)(unsafe.Add(a, _consts[94]))
	dC = uw
	goto bV
bW:
	jm = ux
	goto bX
bY:
	fz = dC
	fA = dB
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uy = m.G1
	if base.B2i32(uy == 0)|base.B2i32(d == 32) != 0 {
		goto iH
	}
	bw = fz
iI:
	uB = m.G1
	if uB == 0 {
		goto iJ
	}
	jo = fA
iK:
	dD = bw
	dE = jo
	goto bZ
iH:
	m.StepsLeft = b - 1
	uz = Fn4342(m, 16827858, 5)
	a = m.M
	b = m.StepsLeft
	uA = m.G1
	if uA == 1 {
		e = B
		f = fz
		g = fA
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = E
		q = H
		r = Q
		s = N
		t = C
		u = D
		v = L
		w = G
		x = I
		y = F
		z = 32
		goto a
	}
	bw = uz
	goto iI
iJ:
	*(*int32)(unsafe.Add(a, _consts[94])) = bw
	jn = base.B2i32(bw == 0)
	if bw == 0 {
		fz = bw
		fA = jn
		goto iG
	}
	jo = jn
	goto iK
b0:
	m.StepsLeft = b - 1
	uD = Fn4347(m, dD)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		e = B
		f = dD
		g = dE
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = E
		q = H
		r = Q
		s = N
		t = C
		u = D
		v = L
		w = G
		x = I
		y = F
		z = 33
		goto a
	}
	K = uD
	goto b1
b2:
	uG = *(*int32)(unsafe.Add(a, _consts[95]))
	dF = uG
	goto b3
b4:
	jp = uH
	goto b5
b6:
	fB = dF
	fC = dE
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uI = m.G1
	if base.B2i32(uI == 0)|base.B2i32(d == 34) != 0 {
		goto iM
	}
	bx = fB
iN:
	uL = m.G1
	if uL == 0 {
		goto iO
	}
	jr = fC
iP:
	b5 = bx
	dG = jr
	goto b7
iM:
	m.StepsLeft = b - 1
	uJ = Fn4342(m, 16778649, 5)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == 1 {
		e = B
		f = fB
		g = fC
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = E
		q = H
		r = K
		s = N
		t = C
		u = D
		v = L
		w = G
		x = I
		y = F
		z = 34
		goto a
	}
	bx = uJ
	goto iN
iO:
	*(*int32)(unsafe.Add(a, _consts[95])) = bx
	jq = base.B2i32(bx == 0)
	if bx == 0 {
		fB = bx
		fC = jq
		goto iL
	}
	jr = jq
	goto iP
b8:
	ar = N
	goto b9
ca:
	m.StepsLeft = b - 1
	uO = Fn4347(m, b5)
	a = m.M
	b = m.StepsLeft
	uP = m.G1
	if uP == 1 {
		e = B
		f = b5
		g = dG
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = E
		q = H
		r = K
		s = ar
		t = C
		u = D
		v = L
		w = G
		x = I
		y = F
		z = 35
		goto a
	}
	R = uO
	goto cb
cc:
	js = 1
	m.StepsLeft = b - 1
	uR = Fn4020(m, c, 16909121, js)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == js {
		e = B
		f = b5
		g = dG
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = J
		p = E
		q = H
		r = K
		s = ar
		t = C
		u = D
		v = R
		w = G
		x = I
		y = F
		z = 36
		goto a
	}
	jt = uR
	goto cd
ce:
	ju = *(*int32)(unsafe.Add(a, uint32(A)))
	b6 = ju
	fD = ju & 8192
	goto cf
cg:
	if fD == 0 {
		goto iQ
	}
	jw = base.B2i32(b6&4161536 == 98304)
	if jw == 0 {
		goto iR
	}
	jx = A + 8
iS:
	fE = *(*int32)(unsafe.Add(a, uint32(jx)))
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+1)))
	if uX&32 == 0 {
		goto iT
	}
	fG = fE + 8
	jz = *(*int32)(unsafe.Add(a, uint32(fG)))
	uZ = base.B2i32(E == jz)
	if E == jz {
		jA = fG
		goto K
	}
	aC = fG
	aD = uZ
	O = 16897353
	P = ar
	goto c
K:
	jB = jA + 4
	u0 = *(*int32)(unsafe.Add(a, uint32(jB)))
	by = u0
	fH = jB
	aB = 16897353
	goto ch
iU:
	uW = *(*int32)(unsafe.Add(a, uint32(A+16)))
	jx = uW
	goto iS
iQ:
	jv = *(*int32)(unsafe.Add(a, uint32(A+8)))
	uV = base.B2i32(jv == 3)
	if jv == 3 {
		goto iU
	}
	aC = b6
	aD = uV
	O = 16897353
	P = ar
	goto c
iR:
	aC = b6
	aD = jw
	O = 16897353
	P = ar
	goto c
iT:
	fF = *(*int32)(unsafe.Add(a, uint32(fE+16)))
	jy = *(*int32)(unsafe.Add(a, uint32(fF)))
	uY = base.B2i32(E == jy)
	if E == jy {
		jA = fF
		goto K
	}
	aC = fF
	aD = uY
	O = 16897353
	P = ar
	goto c
ci:
	m.StepsLeft = b - 1
	u2 = Fn4347(m, 42)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		e = B
		f = by
		g = fH
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = aB
		p = E
		q = H
		r = K
		s = ar
		t = C
		u = D
		v = R
		w = G
		x = I
		y = F
		z = 37
		goto a
	}
	dH = u2
	goto cj
ck:
	u5 = base.B2i32(by != dH)
	if by != dH {
		aC = by
		aD = u5
		O = aB
		P = ar
		goto c
	}
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if u6&32 != 0 {
		goto iV
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	jC = u7
iW:
	fI = *(*int32)(unsafe.Add(a, uint32(jC+4)))
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+1)))
	if u8&32 == 0 {
		goto iX
	}
	fK = fI + 8
	jE = *(*int32)(unsafe.Add(a, uint32(fK)))
	va = base.B2i32(H != jE)
	if H != jE {
		aC = fK
		aD = va
		O = aB
		P = ar
		goto c
	}
	jF = fK
iY:
	jG = jF + 4
	vb = *(*int32)(unsafe.Add(a, uint32(jG)))
	bz = vb
	fL = jG
	goto cl
iV:
	jC = A + 8
	goto iW
iX:
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+16)))
	jD = *(*int32)(unsafe.Add(a, uint32(fJ)))
	u9 = base.B2i32(H == jD)
	if H == jD {
		jF = fJ
		goto iY
	}
	aC = fJ
	aD = u9
	O = aB
	P = ar
	goto c
cm:
	m.StepsLeft = b - 1
	vd = Fn4347(m, 134)
	a = m.M
	b = m.StepsLeft
	ve = m.G1
	if ve == 1 {
		e = B
		f = bz
		g = fL
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = aB
		p = E
		q = H
		r = K
		s = ar
		t = C
		u = D
		v = R
		w = G
		x = I
		y = F
		z = 38
		goto a
	}
	dI = vd
	goto cn
co:
	vg = base.B2i32(bz != dI)
	if bz != dI {
		aC = bz
		aD = vg
		O = aB
		P = ar
		goto c
	}
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if vh&32 != 0 {
		goto iZ
	}
	vi = *(*int32)(unsafe.Add(a, uint32(A+16)))
	jH = vi
i0:
	fM = *(*int32)(unsafe.Add(a, uint32(jH+8)))
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+1)))
	if vj&32 == 0 {
		goto i1
	}
	fO = fM + 8
	jJ = *(*int32)(unsafe.Add(a, uint32(fO)))
	vl = base.B2i32(K != jJ)
	if K != jJ {
		aC = fO
		aD = vl
		O = aB
		P = ar
		goto c
	}
	jK = fO
i2:
	jL = jK + 4
	vm = *(*int32)(unsafe.Add(a, uint32(jL)))
	b7 = vm
	fP = jL
	goto cp
iZ:
	jH = A + 8
	goto i0
i1:
	fN = *(*int32)(unsafe.Add(a, uint32(fM+16)))
	jI = *(*int32)(unsafe.Add(a, uint32(fN)))
	vk = base.B2i32(K == jI)
	if K == jI {
		jK = fN
		goto i2
	}
	aC = fN
	aD = vk
	O = aB
	P = ar
	goto c
cq:
	m.StepsLeft = b - 1
	vo = Fn4347(m, 38)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		e = B
		f = b7
		g = fP
		h = U
		i = c
		j = ad
		k = af
		l = A
		n = ab
		o = aB
		p = E
		q = H
		r = K
		s = ar
		t = C
		u = D
		v = R
		w = G
		x = I
		y = F
		z = 39
		goto a
	}
	dJ = vo
	goto cr
cs:
	vr = base.B2i32(b7 != dJ)
	if b7 != dJ {
		goto i3
	}
	jM = 16896355
i4:
	jN = jM
	jO = vr
	goto ct
i3:
	jM = 16897353
	goto i4
cu:
	jP = 0
	jQ = A + 8
	jR = jP
	jS = jP
	aa = A + 16
	goto cv
cx:
	jV = *(*int32)(unsafe.Add(a, uint32(A)))
	fQ = jV & 8192
	aK = jV
	goto cy
cz:
	if fQ == 0 {
		goto i5
	}
	jX = base.B2i32(T < int32(uint32(aK)>>15)&127)
	if T < int32(uint32(aK)>>15)&127 {
		ai = bg
		dX = aS
		ag = aS
		f1 = jX
		goto u
	}
	jY = aS
	jZ = jX
i6:
	b8 = jY
	bh = jZ
	goto cA
i5:
	jW = *(*int32)(unsafe.Add(a, uint32(aS)))
	vv = base.B2i32(jW <= T)
	if jW <= T {
		jY = vv
		jZ = dK
		goto i6
	}
	vw = *(*int32)(unsafe.Add(a, uint32(aa)))
	ai = bg
	dX = vw
	ag = aS
	f1 = dK
	goto u
cB:
	j0 = 1
	m.StepsLeft = b - 1
	vy = Fn4020(m, c, 16909086, j0)
	a = m.M
	b = m.StepsLeft
	vz = m.G1
	if vz == j0 {
		e = bg
		f = b8
		g = aS
		h = aK
		i = c
		j = bh
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 40
		goto a
	}
	bA = vy
	goto cC
cD:
	m.StepsLeft = b - 1
	vB = Fn1043(m, bg, 17120260)
	a = m.M
	b = m.StepsLeft
	vC = m.G1
	if vC == 1 {
		e = bg
		f = b8
		g = bA
		h = aK
		i = c
		j = bh
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 41
		goto a
	}
	fR = vB
	goto cE
cF:
	vE = *(*int32)(unsafe.Add(a, uint32(fR+16)))
	vF = *(*int32)(unsafe.Add(a, uint32(vE+8)))
	dL = vF
	goto cG
cH:
	dM = 0
	vH = m.G1
	if vH == 2 {
		goto i7
	}
	b9 = dL
	j1 = dM
	j2 = dM
i8:
	vP = m.G1
	if vP == 2 {
		goto i9
	}
	ca = dM
ja:
	vW = m.G1
	if vW == 0 {
		goto jb
	}
	j5 = dM
	dN = j1
	bB = j2
jc:
	vZ = m.G1
	if vZ == 0 {
		goto jd
	}
	dO = b9
je:
	v0 = m.G1
	j7 = 0
	if base.B2i32(v0 == j7)|base.B2i32(ca == j7) != 0 {
		goto jf
	}
	fT = dN
jg:
	v3 = m.G1
	if v3 == 0 {
		dR = fT
		goto t
	}
	dP = dO
	dQ = fT
jh:
	v4 = m.G1
	if base.B2i32(v4 == 0)|base.B2i32(ca == 1) != 0 {
		goto ji
	}
	cb = dP
jj:
	v7 = m.G1
	if v7 == 0 {
		goto jk
	}
	cc = cb
	cd = dQ
jl:
	ka = 1
	wa = m.G1
	if wa|cd == 0 {
		fU = cc<<(uint(ka)%32) | ka
		goto jm
	}
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(ca == 2) != 0 {
		goto jn
	}
	kb = cc
jo:
	fU = kb
jm:
	we = m.G1
	if we == 0 {
		goto jp
	}
	fV = fU
jq:
	wf = m.G1
	if base.B2i32(wf == 0)|base.B2i32(ca == 3) != 0 {
		goto jr
	}
	kc = cd
js:
	dR = kc
t:
	wi = m.G1
	if wi == 0 {
		goto jt
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ws = m.G1
	if ws == 1 {
		e = dL
		f = b8
		g = bA
		h = aK
		i = c
		j = bh
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 42
		goto a
	}
	bi = kd
	goto cI
i7:
	vI = m.G2
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = vK - 12
	vL = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(vL)))
	vM = *(*int32)(unsafe.Add(a, uint32(fS)))
	vN = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	vO = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	b9 = vM
	j1 = vN
	j2 = vO
	goto i8
l:
	wj = m.G2
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = dU
	wl = m.G2
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = wn + 4
	wo = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = dS
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = bB
	wp = m.G2
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = wr + 12
	kd = 0
	goto L
i9:
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS - 4
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	ca = vV
	goto ja
jb:
	vX = m.G0
	j3 = vX - 16
	m.G0 = j3
	j4 = 2
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	j5 = base.B2i32(vY&14 != j4)
	dN = j4
	bB = j3
	goto jc
jd:
	if j5 != 0 {
		dP = b9
		dQ = dN
		goto jh
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	if j6 != 0 {
		dO = j6
		goto je
	}
	dR = 2
	goto t
jf:
	m.StepsLeft = b - 1
	v1 = Fn205(m, dO)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == 1 {
		dS = dO
		dT = dN
		dU = 0
		goto l
	}
	fT = v1
	goto jg
ji:
	m.StepsLeft = b - 1
	v5 = Fn2955(m, dP)
	a = m.M
	b = m.StepsLeft
	j8 = 1
	v6 = m.G1
	if v6 == j8 {
		dS = dP
		dT = dQ
		dU = j8
		goto l
	}
	cb = v5
	goto jj
jk:
	if cb == 0 {
		dR = dQ
		goto t
	}
	m.StepsLeft = b - 1
	v8 = Fn2448(m, cb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = v8
	v9 = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(v9 - -64)))
	cc = j9
	cd = base.B2i32(j9+1073741824 < 0)
	goto jl
jn:
	m.StepsLeft = b - 1
	wc = Fn360(m, cc)
	a = m.M
	b = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		dS = cc
		dT = cd
		dU = 2
		goto l
	}
	kb = wc
	goto jo
jp:
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = fU
	fV = bB + 8
	goto jq
jr:
	m.StepsLeft = b - 1
	wg = Fn174(m, 2, fV)
	a = m.M
	b = m.StepsLeft
	wh = m.G1
	if wh == 1 {
		dS = fV
		dT = cd
		dU = 3
		goto l
	}
	kc = wg
	goto js
jt:
	m.G0 = bB + 16
	kd = dR
	goto L
cJ:
	dV = dL
	goto cK
cL:
	if dV != 0 {
		fZ = dV
		f0 = bi
		goto cP
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if wv&32 != 0 {
		goto ju
	}
	ww = *(*int32)(unsafe.Add(a, uint32(bi+16)))
	fX = ww
jv:
	A9 = *(*int64)(unsafe.Add(a, uint32(fX)))
	*(*int64)(unsafe.Add(a, uint32(ae)+112)) = A9
	dW = ae + 112
	fY = fX
	goto cM
ju:
	fX = bi + 8
	goto jv
cN:
	m.StepsLeft = b - 1
	wy = Fn3921(m, c, 16921560, dW)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		e = dW
		f = fY
		g = bA
		h = aK
		i = c
		j = bh
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 43
		goto a
	}
	ke = wy
	goto cO
cQ:
	kf = 1
	m.StepsLeft = b - 1
	wB = Fn4020(m, c, 16886834, kf)
	a = m.M
	b = m.StepsLeft
	wC = m.G1
	if wC == kf {
		e = fZ
		f = f0
		g = bA
		h = aK
		i = c
		j = bh
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 44
		goto a
	}
	kg = wB
	goto cR
cS:
	m.G0 = ae + 176
	m.StepsLeft = b
	return c
cT:
	f2 = *(*int32)(unsafe.Add(a, uint32(dX+Y)))
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+1)))
	if wF&32 != 0 {
		goto jw
	}
	wG = *(*int32)(unsafe.Add(a, uint32(f2+16)))
	f3 = wG
jx:
	wH = *(*int32)(unsafe.Add(a, uint32(f3)))
	kh = f3 + 4
	wI = *(*int32)(unsafe.Add(a, uint32(kh)))
	aq = wH
	bC = wI
	f4 = kh
	goto cU
jw:
	f3 = f2 + 8
	goto jx
cV:
	switch bC {
	case 0, 2:
	default:
		V = bC
		bD = f4
		goto i
	}
	f5 = base.B2i32(aq == C)
	goto cW
cX:
	ki = base.B2i32(aq != D)
	if aq != D {
		d0 = bC
		kq = ki
		goto c1
	}
	dY = ki
	goto cY
cZ:
	kj = 0
	wM = m.G1
	if wM == 2 {
		goto jy
	}
	dZ = 16867924
	f7 = 1
	kk = kj
jz:
	wU = m.G1
	if wU == 2 {
		goto jA
	}
	kl = kj
jB:
	w1 = m.G1
	if w1 == 0 {
		goto jC
	}
	f8 = kk
jD:
	w3 = m.G1
	km = 0
	if base.B2i32(w3 == km)|base.B2i32(kl == km) != 0 {
		goto jE
	}
	ko = dZ
jF:
	w6 = m.G1
	if w6 == 0 {
		goto jG
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	xg = m.G1
	if xg == 1 {
		e = ai
		f = aq
		g = ag
		h = bC
		i = c
		j = dY
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 45
		goto a
	}
	ga = kp
	goto c0
jy:
	wN = m.G2
	wO = m.G2
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(wN))) = wP - 12
	wQ = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(wQ)))
	wR = *(*int32)(unsafe.Add(a, uint32(f6)))
	wS = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	wT = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	dZ = wR
	f7 = wS
	kk = wT
	goto jz
jH:
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w8))) = kn
	w9 = m.G2
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = xb + 4
	xc = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(xc)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = dZ
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = f8
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf + 12
	kp = 0
	goto M
jA:
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX - 4
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	kl = w0
	goto jB
jC:
	w2 = *(*int32)(unsafe.Add(a, _consts[96]))
	f8 = w2
	goto jD
jE:
	kn = 0
	m.StepsLeft = b - 1
	w4 = Fn4007(m, f8, dZ, f7, kn)
	a = m.M
	b = m.StepsLeft
	w5 = m.G1
	if w5 == 1 {
		goto jH
	}
	ko = w4
	goto jF
jG:
	kp = ko
	goto M
c2:
	gb = kq
	goto c3
c4:
	kr = base.B2i32(aq != H)
	if aq != H {
		d3 = d0
		ky = kr
		goto c8
	}
	d1 = kr
	goto c5
c6:
	gc = 0
	xl = m.G1
	if xl == 2 {
		goto jI
	}
	d2 = 16938476
	ge = gc
	ks = gc
jJ:
	xt = m.G1
	if xt == 2 {
		goto jK
	}
	kt = gc
jL:
	xA = m.G1
	if xA == 0 {
		goto jM
	}
	gf = ks
jN:
	xC = m.G1
	ku = 0
	if base.B2i32(xC == ku)|base.B2i32(kt == ku) != 0 {
		goto jO
	}
	kw = d2
jP:
	xF = m.G1
	if xF == 0 {
		goto jQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	xP = m.G1
	if xP == 1 {
		e = ai
		f = aq
		g = ag
		h = d0
		i = c
		j = d1
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 46
		goto a
	}
	gh = kx
	goto c7
jI:
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo - 12
	xp = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(xp)))
	xq = *(*int32)(unsafe.Add(a, uint32(gd)))
	xr = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	xs = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	d2 = xq
	ge = xr
	ks = xs
	goto jJ
jR:
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	*(*int32)(unsafe.Add(a, uint32(xH))) = kv
	xI = m.G2
	xJ = m.G2
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)))
	*(*int32)(unsafe.Add(a, uint32(xI))) = xK + 4
	xL = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = d2
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(gg)+8)) = gf
	xM = m.G2
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = xO + 12
	kx = 0
	goto N
jK:
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw - 4
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	kt = xz
	goto jL
jM:
	xB = *(*int32)(unsafe.Add(a, _consts[96]))
	gf = xB
	goto jN
jO:
	kv = 0
	m.StepsLeft = b - 1
	xD = Fn4007(m, gf, d2, ge, kv)
	a = m.M
	b = m.StepsLeft
	xE = m.G1
	if xE == 1 {
		goto jR
	}
	kw = xD
	goto jP
jQ:
	kx = kw
	goto N
c9:
	ce = ky
	goto da
db:
	kz = xR
	goto dc
dd:
	xT = m.G1
	if base.B2i32(xT == 0)|base.B2i32(d == 47) != 0 {
		goto jS
	}
	gm = d3
jT:
	yp = m.G1
	if yp == 0 {
		V = gm
		bD = ce
		goto i
	}
	d5 = gm
	goto de
jS:
	kA = 0
	xU = m.G1
	if xU == 2 {
		goto jU
	}
	d4 = 16827858
	gj = 5
	kB = kA
jV:
	x2 = m.G1
	if x2 == 2 {
		goto jW
	}
	kC = kA
jX:
	x9 = m.G1
	if x9 == 0 {
		goto jY
	}
	gk = kB
jZ:
	yb = m.G1
	kD = 0
	if base.B2i32(yb == kD)|base.B2i32(kC == kD) != 0 {
		goto j0
	}
	kF = d4
j1:
	ye = m.G1
	if ye == 0 {
		goto j2
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	yo = m.G1
	if yo == 1 {
		e = ai
		f = aq
		g = ag
		h = d3
		i = c
		j = ce
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 47
		goto a
	}
	gm = kG
	goto jT
jU:
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX - 12
	xY = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = *(*int32)(unsafe.Add(a, uint32(gi)))
	x0 = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	d4 = xZ
	gj = x0
	kB = x1
	goto jV
j3:
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = kE
	yh = m.G2
	yi = m.G2
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = yj + 4
	yk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = d4
	*(*int32)(unsafe.Add(a, uint32(gl)+4)) = gj
	*(*int32)(unsafe.Add(a, uint32(gl)+8)) = gk
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn + 12
	kG = 0
	goto O
jW:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 4
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	kC = x8
	goto jX
jY:
	ya = *(*int32)(unsafe.Add(a, _consts[96]))
	gk = ya
	goto jZ
j0:
	kE = 0
	m.StepsLeft = b - 1
	yc = Fn4007(m, gk, d4, gj, kE)
	a = m.M
	b = m.StepsLeft
	yd = m.G1
	if yd == 1 {
		goto j3
	}
	kF = yc
	goto j1
j2:
	kG = kF
	goto O
df:
	kH = base.B2i32(aq != R)
	if aq != R {
		V = d5
		bD = kH
		goto i
	}
	gn = kH
	goto dg
dh:
	kI = 0
	ys = m.G1
	if ys == 2 {
		goto j4
	}
	d6 = 16824280
	gq = 3
	kJ = kI
j5:
	yA = m.G1
	if yA == 2 {
		goto j6
	}
	kK = kI
j7:
	yH = m.G1
	if yH == 0 {
		goto j8
	}
	gr = kJ
j9:
	yJ = m.G1
	kL = 0
	if base.B2i32(yJ == kL)|base.B2i32(kK == kL) != 0 {
		goto ka
	}
	kN = d6
kb:
	yM = m.G1
	if yM == 0 {
		goto kc
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	yW = m.G1
	if yW == 1 {
		e = ai
		f = aq
		g = ag
		h = d5
		i = c
		j = gn
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 48
		goto a
	}
	kP = kO
	goto di
j4:
	yt = m.G2
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = yv - 12
	yw = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(yw)))
	yx = *(*int32)(unsafe.Add(a, uint32(gp)))
	yy = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	yz = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	d6 = yx
	gq = yy
	kJ = yz
	goto j5
kd:
	yN = m.G2
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(yO))) = kM
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR + 4
	yS = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = d6
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(gs)+8)) = gr
	yT = m.G2
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = yV + 12
	kO = 0
	goto P
j6:
	yB = m.G2
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = yD - 4
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	kK = yG
	goto j7
j8:
	yI = *(*int32)(unsafe.Add(a, _consts[96]))
	gr = yI
	goto j9
ka:
	kM = 0
	m.StepsLeft = b - 1
	yK = Fn4007(m, gr, d6, gq, kM)
	a = m.M
	b = m.StepsLeft
	yL = m.G1
	if yL == 1 {
		goto kd
	}
	kN = yK
	goto kb
kc:
	kO = kN
	goto P
dj:
	cf = bD
	goto dk
dl:
	if cf != 0 {
		d7 = aq
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = V
	goto dm
dn:
	m.StepsLeft = b - 1
	y0 = Fn3921(m, c, 16923467, ae)
	a = m.M
	b = m.StepsLeft
	y1 = m.G1
	if y1 == 1 {
		e = ai
		f = aq
		g = ag
		h = V
		i = c
		j = cf
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 49
		goto a
	}
	gt = y0
	goto do
dq:
	cg = cf
	goto dr
ds:
	if cg != 0 {
		d9 = d7
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = V
	d8 = ae + 16
	goto dt
du:
	m.StepsLeft = b - 1
	y6 = Fn3921(m, c, 16896325, d8)
	a = m.M
	b = m.StepsLeft
	y7 = m.G1
	if y7 == 1 {
		e = ai
		f = d8
		g = ag
		h = V
		i = c
		j = cg
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 50
		goto a
	}
	gu = y6
	goto dv
dx:
	ch = cg
	goto dy
dz:
	if ch != 0 {
		eb = d9
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = V
	ea = ae + 32
	goto dA
dB:
	m.StepsLeft = b - 1
	zc = Fn3921(m, c, 16889221, ea)
	a = m.M
	b = m.StepsLeft
	zd = m.G1
	if zd == 1 {
		e = ai
		f = ea
		g = ag
		h = V
		i = c
		j = ch
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 51
		goto a
	}
	gv = zc
	goto dC
dE:
	ci = ch
	goto dF
dG:
	if ci != 0 {
		cj = eb
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = V
	ec = ae + 48
	goto dH
dI:
	m.StepsLeft = b - 1
	zi = Fn3921(m, c, 16896349, ec)
	a = m.M
	b = m.StepsLeft
	zj = m.G1
	if zj == 1 {
		e = ai
		f = ec
		g = ag
		h = V
		i = c
		j = ci
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 52
		goto a
	}
	gw = zi
	goto dJ
dL:
	aT = ci
	goto dM
dN:
	kQ = zl
	goto dO
dP:
	zn = m.G1
	if base.B2i32(zn == 0)|base.B2i32(d == 53) != 0 {
		goto ke
	}
	gx = cj
kf:
	zq = m.G1
	zr = m.G1
	if zr != 0 {
		goto kg
	}
	ck = base.B2i32(gx != V)
kh:
	if ck != 0 {
		goto ki
	}
	kR = 1
kj:
	if kR != 0 {
		goto kk
	}
	k1 = ck
kl:
	z4 = m.G1
	if z4 == 0 {
		goto km
	}
	ef = k1
kn:
	z5 = m.G1
	if base.B2i32(z5 == 0)|base.B2i32(d == 55) != 0 {
		goto ko
	}
	gF = ef
kp:
	z8 = m.G1
	if z8 == 0 {
		aw = gF
		ax = aT
		goto b
	}
	cm = gF
	goto dQ
ke:
	m.StepsLeft = b - 1
	zo = Fn4347(m, 42)
	a = m.M
	b = m.StepsLeft
	zp = m.G1
	if zp == 1 {
		e = ai
		f = cj
		g = ag
		h = V
		i = c
		j = aT
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 53
		goto a
	}
	gx = zo
	goto kf
kg:
	ck = gx
	goto kh
ki:
	kR = zq
	goto kj
kk:
	zs = m.G1
	if base.B2i32(zs == 0)|base.B2i32(d == 54) != 0 {
		goto kq
	}
	gE = ck
kr:
	z3 = m.G1
	if z3 == 0 {
		aw = gE
		ax = aT
		goto b
	}
	k1 = gE
	goto kl
kq:
	kS = 0
	zt = m.G1
	if zt == 2 {
		goto ks
	}
	gz = c
	cl = O
	gA = kS
kt:
	zB = m.G1
	if zB == 2 {
		goto ku
	}
	gB = kS
kv:
	zI = m.G1
	if zI == 0 {
		goto kw
	}
	ed = gz
kx:
	zK = m.G1
	kT = 0
	if base.B2i32(zK == kT)|base.B2i32(gB == kT) != 0 {
		goto ky
	}
kz:
	zM = m.G1
	if zM == 0 {
		goto kA
	}
	ee = ed
kB:
	zN = m.G1
	if zN == 0 {
		goto kC
	}
	gC = gA
kD:
	zP = m.G1
	if base.B2i32(zP == 0)|base.B2i32(gB == 1) != 0 {
		goto kE
	}
	kW = ee
kF:
	zS = m.G1
	if zS == 0 {
		goto kG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	z2 = m.G1
	if z2 == 1 {
		e = ai
		f = ck
		g = ag
		h = V
		i = c
		j = aT
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 54
		goto a
	}
	gE = k0
	goto kr
ks:
	zu = m.G2
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zu))) = zw - 12
	zx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(zx)))
	zy = *(*int32)(unsafe.Add(a, uint32(gy)))
	zz = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	zA = *(*int32)(unsafe.Add(a, uint32(gy)+8))
	gz = zy
	cl = zz
	gA = zA
	goto kt
R:
	zT = m.G2
	zU = *(*int32)(unsafe.Add(a, uint32(zT)))
	*(*int32)(unsafe.Add(a, uint32(zU))) = kZ
	zV = m.G2
	zW = m.G2
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	*(*int32)(unsafe.Add(a, uint32(zV))) = zX + 4
	zY = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = kX
	*(*int32)(unsafe.Add(a, uint32(gD)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(gD)+8)) = kY
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 + 12
	k0 = 0
	goto Q
ku:
	zC = m.G2
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = zE - 4
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	gB = zH
	goto kv
kw:
	if cl != 0 {
		ee = gz
		goto kB
	}
	zJ = *(*int32)(unsafe.Add(a, _consts[35]))
	ed = zJ
	goto kx
ky:
	kU = 0
	m.StepsLeft = b - 1
	Fn1016(m, ed, 16820794, kU)
	a = m.M
	b = m.StepsLeft
	zL = m.G1
	if zL == 1 {
		kX = ed
		kY = gA
		kZ = kU
		goto R
	}
	goto kz
kA:
	base.Wasm_trap_unreachable()
	for {
	}
kC:
	m.StepsLeft = b - 1
	zO = Fn6046(m, cl)
	a = m.M
	b = m.StepsLeft
	gC = zO
	goto kD
kE:
	m.StepsLeft = b - 1
	zQ = Fn4020(m, ee, cl, gC)
	a = m.M
	b = m.StepsLeft
	kV = 1
	zR = m.G1
	if zR == kV {
		kX = ee
		kY = gC
		kZ = kV
		goto R
	}
	kW = zQ
	goto kF
kG:
	k0 = kW
	goto Q
km:
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = V
	ef = ae - -64
	goto kn
ko:
	m.StepsLeft = b - 1
	z6 = Fn3921(m, c, 16921582, ef)
	a = m.M
	b = m.StepsLeft
	z7 = m.G1
	if z7 == 1 {
		e = ai
		f = ef
		g = ag
		h = V
		i = c
		j = aT
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 55
		goto a
	}
	gF = z6
	goto kp
dR:
	aG = aT
	goto dS
dT:
	k2 = z9
	goto dU
dV:
	Ab = m.G1
	if base.B2i32(Ab == 0)|base.B2i32(d == 56) != 0 {
		goto kH
	}
	gG = cm
kI:
	Ae = m.G1
	if Ae != 0 {
		goto kJ
	}
	eg = base.B2i32(gG == V)
kK:
	Af = m.G1
	if Af == 0 {
		goto kL
	}
	eh = eg
kM:
	Ag = m.G1
	if base.B2i32(Ag == 0)|base.B2i32(d == 57) != 0 {
		goto kN
	}
	gH = eh
kO:
	Aj = m.G1
	if Aj == 0 {
		aw = gH
		ax = aG
		goto b
	}
	k3 = gH
kP:
	Ak = m.G1
	if Ak != 0 {
		goto kQ
	}
	ei = base.B2i32(T <= 0)
kR:
	Al = m.G1
	if Al == 0 {
		goto kS
	}
	cn = ei
kT:
	An = m.G1
	if base.B2i32(An == 0)|base.B2i32(d == 58) != 0 {
		goto kU
	}
kV:
	Ap = m.G1
	if Ap == 0 {
		aw = cn
		ax = aG
		goto b
	}
	gI = cn
kW:
	Aq = m.G1
	if base.B2i32(Aq == 0)|base.B2i32(d == 59) != 0 {
		goto kX
	}
	gJ = gI
kY:
	At = m.G1
	if At == 0 {
		aw = gJ
		ax = aG
		goto b
	}
	co = gJ
	goto dW
kH:
	m.StepsLeft = b - 1
	Ac = Fn4347(m, 134)
	a = m.M
	b = m.StepsLeft
	Ad = m.G1
	if Ad == 1 {
		e = ai
		f = cm
		g = ag
		h = V
		i = c
		j = aG
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 56
		goto a
	}
	gG = Ac
	goto kI
kJ:
	eg = gG
	goto kK
kL:
	if eg != 0 {
		k3 = eg
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = V
	eh = ae + 80
	goto kM
kN:
	m.StepsLeft = b - 1
	Ah = Fn3921(m, c, 16921581, eh)
	a = m.M
	b = m.StepsLeft
	Ai = m.G1
	if Ai == 1 {
		e = ai
		f = eh
		g = ag
		h = V
		i = c
		j = aG
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 57
		goto a
	}
	gH = Ah
	goto kO
kQ:
	ei = k3
	goto kR
kS:
	if ei != 0 {
		gI = ei
		goto kW
	}
	Am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cn = Am - 2
	goto kT
kU:
	m.StepsLeft = b - 1
	Fn4015(m, c, cn)
	a = m.M
	b = m.StepsLeft
	Ao = m.G1
	if Ao == 1 {
		e = ai
		f = cn
		g = ag
		h = V
		i = c
		j = aG
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 58
		goto a
	}
	goto kV
kX:
	m.StepsLeft = b - 1
	Ar = Fn4020(m, c, 16897349, 2)
	a = m.M
	b = m.StepsLeft
	As = m.G1
	if As == 1 {
		e = ai
		f = gI
		g = ag
		h = V
		i = c
		j = aG
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 59
		goto a
	}
	gJ = Ar
	goto kY
dX:
	aA = aG
	goto dY
dZ:
	k4 = Au
	goto d0
d1:
	Aw = m.G1
	if base.B2i32(Aw == 0)|base.B2i32(d == 60) != 0 {
		goto kZ
	}
	gK = co
k0:
	Az = m.G1
	AA = m.G1
	if AA != 0 {
		goto k1
	}
	cp = base.B2i32(gK != V)
k2:
	if cp != 0 {
		goto k3
	}
	k5 = 1
k4:
	if k5 != 0 {
		goto k5
	}
	k6 = cp
k6:
	AK = m.G1
	if AK == 0 {
		goto k7
	}
	ej = k6
k8:
	AL = m.G1
	if base.B2i32(AL == 0)|base.B2i32(d == 63) != 0 {
		goto k9
	}
	gN = ej
la:
	AO = m.G1
	if AO == 0 {
		aw = gN
		ax = aA
		goto b
	}
	ek = gN
	goto d2
kZ:
	m.StepsLeft = b - 1
	Ax = Fn4347(m, 38)
	a = m.M
	b = m.StepsLeft
	Ay = m.G1
	if Ay == 1 {
		e = ai
		f = co
		g = ag
		h = V
		i = c
		j = aA
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 60
		goto a
	}
	gK = Ax
	goto k0
k1:
	cp = gK
	goto k2
k3:
	k5 = Az
	goto k4
k5:
	AB = m.G1
	if AB == 0 {
		goto lb
	}
	cq = cp
lc:
	AD = m.G1
	if base.B2i32(AD == 0)|base.B2i32(d == 61) != 0 {
		goto ld
	}
le:
	AF = m.G1
	if AF == 0 {
		aw = cq
		ax = aA
		goto b
	}
	gL = cq
lf:
	AG = m.G1
	if base.B2i32(AG == 0)|base.B2i32(d == 62) != 0 {
		goto lg
	}
	gM = gL
lh:
	AJ = m.G1
	if AJ == 0 {
		aw = gM
		ax = aA
		goto b
	}
	k6 = gM
	goto k6
lb:
	if P != 0 {
		gL = cp
		goto lf
	}
	AC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cq = AC - 2
	goto lc
ld:
	m.StepsLeft = b - 1
	Fn4015(m, c, cq)
	a = m.M
	b = m.StepsLeft
	AE = m.G1
	if AE == 1 {
		e = ai
		f = cq
		g = ag
		h = V
		i = c
		j = aA
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 61
		goto a
	}
	goto le
lg:
	m.StepsLeft = b - 1
	AH = Fn4020(m, c, 16896355, 3)
	a = m.M
	b = m.StepsLeft
	AI = m.G1
	if AI == 1 {
		e = ai
		f = gL
		g = ag
		h = V
		i = c
		j = aA
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 62
		goto a
	}
	gM = AH
	goto lh
k7:
	*(*int32)(unsafe.Add(a, uint32(ae)+96)) = V
	ej = ae + 96
	goto k8
k9:
	m.StepsLeft = b - 1
	AM = Fn3921(m, c, 16921588, ej)
	a = m.M
	b = m.StepsLeft
	AN = m.G1
	if AN == 1 {
		e = ai
		f = ej
		g = ag
		h = V
		i = c
		j = aA
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 63
		goto a
	}
	gN = AM
	goto la
d3:
	k7 = base.B2i32(ek != R)
	if ek != R {
		aw = k7
		ax = aA
		goto b
	}
	gO = k7
	goto d4
d5:
	m.StepsLeft = b - 1
	AR = Fn4020(m, c, 16824051, 5)
	a = m.M
	b = m.StepsLeft
	AS = m.G1
	if AS == 1 {
		e = ai
		f = gO
		g = ag
		h = V
		i = c
		j = aA
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 64
		goto a
	}
	k8 = AR
	goto d6
d7:
	k9 = *(*int32)(unsafe.Add(a, uint32(A)))
	la = 0
	lb = base.B2i32(k9&8192 == la)
	if lb == la {
		goto li
	}
	AU = *(*int32)(unsafe.Add(a, uint32(ag)))
	lc = AU
lj:
	cr = base.B2i32(lc-1 <= T)
	gP = lb
	goto d8
li:
	lc = int32(uint32(k9)>>15) & 127
	goto lj
d9:
	ld = AV
	goto ea
eb:
	AW = m.G1
	if base.B2i32(AW == 0)|base.B2i32(d == 65) != 0 {
		goto lk
	}
	le = cr
ll:
	lf = le
	goto ec
lk:
	m.StepsLeft = b - 1
	AX = Fn4020(m, c, 16920913, 2)
	a = m.M
	b = m.StepsLeft
	AY = m.G1
	if AY == 1 {
		e = ai
		f = cr
		g = ag
		h = V
		i = c
		j = gP
		k = T
		l = A
		n = Y
		o = O
		p = E
		q = H
		r = K
		s = P
		t = C
		u = D
		v = R
		w = G
		x = I
		y = aa
		z = 65
		goto a
	}
	le = AX
	goto ll
ed:
	bg = ai
	jT = lf
	aS = ag
	jU = V
	dK = gP
	T = T + 1
	Y = Y + 4
	goto cw
}
func Fn3492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, hO, hP, hQ, hR, hS, Z, hT, hU, hV, hW, hX, hY, hZ, f, ay int32
	var az, o, ci, cj, d0, h0, h1, h2, h3, h4, h5, h6, P, h7, h8, aA int32
	var h9, ck, g, ia, d1, cl, d2, a6, x, a7, ib, d3, ic, id, ie, ig int32
	var ih, Q, ii, ij, ik, il, im, in, io, ip, aB, e, y, ag, d4, aC int32
	var d5, d6, iq, ir, is, it, iu, iv, iw, a8, ix, iy, d7, d8, a9, R int32
	var ba, iz, d9, cm, iA, ea, cn, iB, iC, iD, iE, iF, bb, iG, iH, iI int32
	var iJ, co, cp, bc, eb, iK, iL, iM, iN, iO, iP, iQ, ec, iR, iS, aD int32
	var cq, cr, iT, ed, cs, iU, iV, ee, iW, iX, iY, iZ, i0, i1, i2, bd int32
	var i3, i4, i5, ef, i6, eg, i7, eh, ei, ej, ek, i8, el, i9, em, ja int32
	var jb, be, bf, bg, jc, jd, en, je, bh, jf, ct, jg, bi, cu, jh, ji int32
	var jj, bj, jk, jl, jm, s, cv, jn, jo, i, eo, jp, cw, jq, ep, cx int32
	var jr, js, jt, ju, jv, eq, er, es, ah, jw, jx, cy, cz, cA, cB, jy int32
	var jz, jA, jB, jC, jD, S, jE, jF, jG, et, jH, z, jI, eu, bk, aa int32
	var jJ, jK, ev, jL, jM, ew, jN, bl, jO, p, aE, jP, ex, jQ, jR, jS int32
	var jT, jU, bm, jV, jW, jX, jY, bn, bo, ey, ez, jZ, j0, j1, j2, j3 int32
	var j4, j5, eA, j6, j7, aF, eB, cC, A, eC, eD, eE, eF, aG, bp, q int32
	var eG, cD, eH, cE, j8, cF, j9, ka, kb, kc, eI, eJ, kd, ke, kf, eK int32
	var kg, eL, kh, ki, cG, l, bq, kj, cH, kk, eM, eN, eO, eP, kl, eQ int32
	var eR, km, cI, kn, ko, eS, eT, cJ, br, cK, eU, eV, eW, cL, eX, eY int32
	var eZ, cM, ai, bs, cN, aj, kp, e0, e1, cO, cP, e2, e3, e4, e5, e6 int32
	var aH, bt, cQ, e7, kq, e8, cR, kr, bu, ks, e9, cS, kt, cT, fa, fb int32
	var cU, ku, fc, cV, fd, kv, bv, fe, ff, bw, cW, bx, fg, fh, aI, fi int32
	var fj, fk, fl, cX, cY, cZ, kw, fm, kx, ky, kz, kA, kB, fn, kC, kD int32
	var c0, c1, kE, kF, kG, kH, kI, kJ, kK, fo, kL, kM, fp, c2, fq, fr int32
	var c3, kN, fs, ft, kO, kP, kQ, kR, kS, by, kT, kU, kV, kW, c4, c5 int32
	var c6, fu, kX, kY, kZ, k0, k1, k2, k3, fv, k4, k5, aJ, c7, c8, k6 int32
	var fw, c9, k7, k8, k9, la, lb, lc, ld, le, lf, bz, lg, lh, li, lj int32
	var fx, lk, ll, lm, ln, lo, lp, lq, fy, lr, ls, lt, fz, lu, fA, fB int32
	var lv, lw, lx, ly, lz, lA, lB, bA, lC, lD, lE, fC, fD, lF, da, lG int32
	var fE, fF, fG, lH, fH, fI, ab, lI, db, lJ, fJ, fK, fL, lK, lL, fM int32
	var fN, dc, dd, fO, fP, fQ, fR, fS, de, fT, bB, df, fU, lM, fV, d int32
	var bC, bD, h, bE, ak, c, t, lN, fW, fX, dg, aK, B, lO, fY, lP int32
	var aL, al, lQ, lR, lS, bF, lT, lU, bG, n, fZ, dh, f0, f1, lV, di int32
	var dj, f2, lW, dk, lX, f3, f4, lY, bH, f5, lZ, l6, f6, f7, f8, l7 int32
	var l8, l9, T, bI, ma, dl, dm, ac, f9, mb, dn, mc, ga, gb, gc, gd int32
	var bJ, ge, md, me, do, mf, bK, mg, am, mh, gf, gg, gh, dp, gi, dq int32
	var mi, mj, aM, aN, mk, ml, mm, bL, mn, dr, mo, gj, mp, gk, mq, gl int32
	var gm, mr, ms, mt, mu, mv, aO, aP, an, bM, mw, mx, my, bN, mz, ds int32
	var dt, gn, gp, mA, mB, ao, C, D, aQ, aR, gq, gr, gs, mC, mD, bO int32
	var gt, gu, mE, mF, bP, gv, gw, du, dv, mG, gx, dw, mH, gy, dx, gz int32
	var gA, mI, gB, mJ, bQ, gC, mK, gD, mL, bR, mM, mN, mO, bS, aS, aT int32
	var dy, gE, mP, mQ, dz, bT, mR, gF, gG, mS, gH, mT, aU, gI, mU, gJ int32
	var mV, ap, mW, gK, gL, gM, bU, dA, E, dB, aV, mX, aq, gN, mY, bV int32
	var bW, ad, mZ, m0, m1, u, m2, m3, m4, bX, ar, m5, gO, m6, m7, m8 int32
	var m9, bY, as, at, na, gP, nb, nc, dC, nd, gQ, gR, aW, bZ, ne, gS int32
	var nf, ng, nh, ni, b0, aX, aY, nj, nk, nl, dD, nm, gT, gU, F, U int32
	var V, nn, aZ, no, gV, gW, np, nq, gX, nr, gY, gZ, g0, g1, g2, b1 int32
	var b2, au, a0, ns, b3, nt, nu, nv, dE, g3, g4, av, aw, ax, W, nw int32
	var nx, ny, dF, dG, dH, dI, nz, nA, b4, b5, b6, a1, nB, dJ, nC, dK int32
	var nD, nE, g5, nF, g6, b7, dL, dM, g7, nG, a2, nH, b8, nI, g8, g9 int32
	var ha, hb, b9, ca, cb, a3, nJ, dN, nK, dO, hc, nL, nM, nN, a4, nO int32
	var hd, he, hf, cc, nP, hg, cd, nQ, dP, nR, hh, hi, hj, nS, hk, nT int32
	var hl, hm, nU, dQ, nV, hn, ho, nW, nX, hp, hq, hr, ce, nY, hs, cf int32
	var nZ, dR, ht, hu, n0, hv, n1, cg, n2, ch, n3, n4, n5, n6, n7, a5 int32
	var hw, j, hx, n8, dS, n9, hy, dT, oa, ob, oc, od, oe, hz, hA, hB int32
	var dU, dV, of, X, hC, dW, og, hD, hE, oh, oi, hF, oj, hG, hH, v int32
	var ae, r, ok, hI, ol, om, hJ, k, hK, on, dX, oo, hL, dY, op, oq int32
	var or, os, ot, ou, hM, hN, ov, G, H, I, J, K, L, N, O, ow int32
	var ox, oy, oz, oA, oB, af, oC, oD, oE int32
	var w, dZ, oF, oG, oH, oI, oJ, oK, oL int64
	_ = k7
	Y = 0
	hO = m.G1
	if hO == 2 {
		goto ae
	}
	f = l0
	ay = l1
	az = l2
	o = l3
	ci = l4
	cj = l5
	d0 = Y
af:
	h0 = m.G1
	if h0 == 2 {
		goto ag
	}
	P = Y
ah:
	h7 = m.G1
	if h7 == 0 {
		goto ai
	}
	ck = ci
	g = d0
aj:
	ia = m.G1
	if ia == 0 {
		goto ak
	}
	x = ck
	a7 = cj
al:
	ib = m.G1
	d3 = 0
	if base.B2i32(ib == d3)|base.B2i32(P == d3) != 0 {
		goto am
	}
	z = a7
an:
	jI = m.G1
	if jI == 0 {
		goto ao
	}
	bk = ay
	aa = az
ap:
	jJ = m.G1
	if jJ == 0 {
		goto aq
	}
	bl = bk
ar:
	jO = m.G1
	if jO == 0 {
		goto as
	}
	p = bl
	aE = aa
at:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(P == 1) != 0 {
		goto au
	}
	da = z
av:
	lG = m.G1
	if lG == 0 {
		fQ = f
		fR = p
		fS = aE
		de = o
		fT = x
		bB = da
		df = g
		fU = P
		goto aw
	}
	fE = p
	fF = aE
	fG = da
ax:
	lH = m.G1
	if lH == 0 {
		goto ay
	}
	fO = fE
	fP = fG
az:
	fQ = f
	fR = fO
	fS = fF
	de = o
	fT = x
	bB = fP
	df = g
	fU = P
aw:
	lM = m.G1
	if bB != 0 {
		goto aA
	}
	fV = 1
aB:
	if fV == 0 {
		v = de
		ae = bB
		r = df
		goto g
	}
	d = fQ
	bC = fR
	bD = fS
	h = de
	bE = fT
	ak = bB
	c = df
	t = fU
o:
	lN = m.G1
	if lN == 0 {
		goto aC
	}
	dg = bC
	aK = bD
	B = bE
aD:
	lO = m.G1
	if lO == 0 {
		goto aE
	}
	aL = dg
	al = aK
aF:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(t == 2) != 0 {
		goto aG
	}
	bF = ak
aH:
	lT = m.G1
	if lT == 0 {
		goto aI
	}
	gf = aL
	gg = al
	gh = bF
aJ:
	dp = gf
	gi = gg
	dq = gh
aK:
	mi = m.G1
	if mi == 0 {
		goto aL
	}
	aM = dp
	aN = gi
aM:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(t == 3) != 0 {
		goto aN
	}
	bL = dq
aO:
	mn = m.G1
	if mn == 0 {
		goto aP
	}
	aO = aM
	aP = aN
	an = B
	bM = bL
aQ:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(t == 4) != 0 {
		goto aR
	}
	bN = bM
aS:
	mz = m.G1
	if mz == 0 {
		goto aT
	}
	dA = aO
	E = aP
	dB = an
	aV = bN
aU:
	mX = m.G1
	if mX == 0 {
		goto aV
	}
	bV = dA
	bW = E
	ad = dB
aW:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(t == 5) != 0 {
		goto aX
	}
	u = aV
aY:
	m2 = m.G1
	if m2 == 0 {
		goto aZ
	}
	bX = bV
	ar = bW
a0:
	m5 = m.G1
	if m5 == 0 {
		goto a1
	}
	bY = bX
	as = ar
	at = ad
a2:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(t == 6) != 0 {
		goto a3
	}
	dC = bY
a4:
	nd = m.G1
	if nd == 0 {
		goto a5
	}
	gR = dC
	aW = as
	bZ = at
a6:
	ne = m.G1
	if ne == 0 {
		goto a7
	}
	b0 = gR
	aX = aW
	aY = bZ
a8:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(t == 7) != 0 {
		goto a9
	}
	dD = b0
ba:
	nm = m.G1
	if nm == 0 {
		goto bb
	}
	gU = dD
bc:
	F = gU
	U = aX
	V = aY
f:
	nn = m.G1
	if nn == 0 {
		goto bd
	}
	gZ = F
	g0 = U
	g1 = V
	g2 = u
be:
	b1 = gZ
	b2 = g0
	au = g1
	a0 = g2
p:
	ns = m.G1
	if ns == 0 {
		goto bf
	}
	g3 = b1
	g4 = b2
bg:
	av = g3
	aw = g4
	ax = au
	W = a0
h:
	nw = m.G1
	if nw == 0 {
		goto bh
	}
	dF = av
	dG = aw
	dH = ax
	dI = W
bi:
	nz = m.G1
	if nz == 0 {
		goto bj
	}
bk:
	b4 = dF
	b5 = dG
	b6 = dH
	a1 = dI
q:
	nB = m.G1
	if nB == 0 {
		goto bl
	}
	b7 = b4
	dL = b5
	dM = b6
	g7 = a1
bm:
	nG = m.G1
	if nG == 0 {
		goto bn
	}
	g9 = b7
	ha = dL
	hb = g7
bo:
	b9 = g9
	ca = ha
	cb = dM
	a3 = hb
r:
	nJ = m.G1
	if nJ == 0 {
		goto bp
	}
	dO = b9
	hc = ca
bq:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(t == 8) != 0 {
		goto br
	}
	a4 = a3
bs:
	nO = m.G1
	if nO == 0 {
		goto bt
	}
	hz = a4
bu:
	hA = d
	hB = h
	dU = hz
	dV = c
bv:
	of = m.G1
	if of == 0 {
		goto bw
	}
	v = hB
	ae = dU
	r = dV
g:
	ok = m.G1
	if ok == 0 {
		goto bx
	}
by:
	hM = ae
	hN = r
bz:
	ov = m.G1
	if ov == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 28
	hS = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(Z)))
	hU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = hT
	ay = hZ
	az = hU
	o = hV
	ci = hW
	cj = hX
	d0 = hY
	goto af
d:
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = O
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA + 4
	oB = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(af))) = G
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = N
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 28
	m.StepsLeft = b
	return 0
ag:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	P = h6
	goto ah
ai:
	h8 = m.G0
	aA = h8 - 624
	m.G0 = aA
	base.MemoryFill(m, aA+24, int32(0), int32(116))
	if o != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(aA)+144)) = cj
	*(*int32)(unsafe.Add(a, uint32(aA)+140)) = ci
	h9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ck = h9
	g = aA
	goto aj
bB:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
	goto bC
ak:
	if ck == 0 {
		goto bD
	}
bE:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(f+56))) = a6
	*(*int32)(unsafe.Add(a, uint32(f+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(f+20))) = a6
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = a6
	x = g + 24
	a7 = g + 148
	goto al
bD:
	d1 = (az - ay) << 1
	if d1 != 0 {
		goto bF
	}
	cl = 20
bG:
	m.StepsLeft = b - 1
	d2 = Fn6052(m, cl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = d2
	if d2 == 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = cl
	goto bE
bF:
	cl = d1
	goto bG
bH:
	hA = f
	hB = o
	dU = -5
	dV = g
	goto bv
am:
	ic = m.G1
	if ic == 2 {
		goto bI
	}
	aB = ay
	e = x
	y = f
	ag = a7
	d4 = Y
	aC = az
	d5 = Y
	d6 = Y
bJ:
	iq = m.G1
	if iq == 2 {
		goto bK
	}
	a8 = Y
bL:
	ix = m.G1
	if ix == 0 {
		goto bM
	}
	a9 = d4
	R = d5
	ba = d6
bN:
	iz = m.G1
	if ba != 0 {
		goto bO
	}
	d9 = 1
bP:
	cm = 0
	iA = m.G1
	if base.B2i32(iA == cm)|base.B2i32(a8 == cm) != 0 {
		goto bQ
	}
	ea = cm
bR:
	if ea != 0 {
		goto bS
	}
	eg = a9
bT:
	i7 = m.G1
	if i7 == 0 {
		goto bU
	}
	be = aB
	bf = eg
	bg = ba
bV:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(a8 == 1) != 0 {
		goto bW
	}
	bh = be
bX:
	jf = m.G1
	if jf != 0 {
		goto bY
	}
	ct = base.B2i32(bh < 0)
bZ:
	jg = m.G1
	if jg == 0 {
		goto b0
	}
	bi = bh
	cu = ct
b1:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(a8 == 2) != 0 {
		goto b2
	}
	bj = bi
b3:
	jk = m.G1
	if jk == 0 {
		goto b4
	}
	es = bj
b5:
	ah = es
i:
	jw = m.G1
	if jw == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jH = m.G1
	if jH == 1 {
		G = f
		H = ay
		I = az
		J = o
		K = x
		L = a7
		N = g
		O = 0
		goto d
	}
	z = et
	goto an
bI:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 32
	ih = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(Q)))
	ij = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	il = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	im = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	in = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	io = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	ip = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aB = ip
	e = il
	y = ik
	ag = ii
	d4 = im
	aC = ij
	d5 = in
	d6 = io
	goto bJ
s:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = cB
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ag
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = cz
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = cA
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 32
	et = 0
	goto A
bK:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	a8 = iw
	goto bL
bM:
	iy = m.G0
	d7 = iy - 48
	m.G0 = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(y+68)))
	a9 = d8
	R = d7
	ba = base.B2i32(d8 == 0)
	goto bN
bO:
	d9 = iz
	goto bP
bQ:
	ea = d9
	goto bR
bS:
	cn = 0
	iB = m.G1
	if iB == 2 {
		goto b7
	}
	co = a9
	cp = 2273
	bc = cn
	eb = cn
b8:
	iK = m.G1
	if iK == 2 {
		goto b9
	}
	ec = cn
ca:
	iR = m.G1
	if iR == 0 {
		goto cb
	}
	cq = cp
	cr = eb
cc:
	iT = m.G1
	ed = 0
	if base.B2i32(iT == ed)|base.B2i32(ec == ed) != 0 {
		goto cd
	}
	ee = bc
ce:
	iW = m.G1
	if iW == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	i6 = m.G1
	if i6 == 1 {
		cy = aB
		cz = a9
		cA = ba
		cB = 0
		goto s
	}
	eg = ef
	goto bT
b7:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 16
	iF = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(bb)))
	iH = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	co = iG
	cp = iH
	bc = iI
	eb = iJ
	goto b8
cg:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = cs
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = co
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cr
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 16
	ef = 0
	goto B
b9:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	ec = iQ
	goto ca
cb:
	iS = m.G0
	aD = iS - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cp
	cq = aD + 8
	cr = aD
	goto cc
cd:
	cs = 0
	m.StepsLeft = b - 1
	iU = Fn3958(m, co, 2338, cs, cq, cs)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		goto cg
	}
	ee = iU
	goto ce
cf:
	m.G0 = cr + 16
	ef = ee
	goto B
bU:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(e+16))) = w
	*(*int64)(unsafe.Add(a, uint32(e+24))) = w
	eh = e + 56
	*(*int64)(unsafe.Add(a, uint32(eh))) = w
	ei = -64
	*(*int64)(unsafe.Add(a, uint32(e-ei))) = w
	ej = 72
	*(*int64)(unsafe.Add(a, uint32(e+ej))) = w
	*(*int64)(unsafe.Add(a, uint32(e+80))) = w
	*(*int64)(unsafe.Add(a, uint32(e+88))) = w
	*(*int64)(unsafe.Add(a, uint32(e+96))) = w
	*(*int64)(unsafe.Add(a, uint32(e+104))) = w
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(e+112))) = ek
	*(*int64)(unsafe.Add(a, uint32(e+40))) = w
	i8 = *(*int32)(unsafe.Add(a, uint32(y+52)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i8
	el = 4
	i9 = *(*int32)(unsafe.Add(a, uint32(y+ej)))
	*(*int32)(unsafe.Add(a, uint32(e+el))) = i9
	em = 8
	ja = *(*int32)(unsafe.Add(a, uint32(y+60)))
	*(*int32)(unsafe.Add(a, uint32(e+em))) = ja
	*(*int32)(unsafe.Add(a, uint32(ag))) = ek
	jb = *(*int32)(unsafe.Add(a, uint32(y-ei)))
	*(*int32)(unsafe.Add(a, uint32(e+48))) = y
	*(*int32)(unsafe.Add(a, uint32(e+36))) = aC
	*(*int32)(unsafe.Add(a, uint32(e+32))) = aB
	*(*int32)(unsafe.Add(a, uint32(e+12))) = jb
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aB
	be = R + em
	bf = R + el
	bg = eh
	goto bV
bW:
	m.StepsLeft = b - 1
	jd = Fn3585(m, be, bf, aC, e)
	a = m.M
	b = m.StepsLeft
	en = 1
	je = m.G1
	if je == en {
		cy = be
		cz = bf
		cA = bg
		cB = en
		goto s
	}
	bh = jd
	goto bX
bY:
	ct = bf
	goto bZ
b0:
	if ct != 0 {
		ah = bh
		goto i
	}
	bi = R + 8
	cu = R + 4
	goto b1
b2:
	m.StepsLeft = b - 1
	ji = Fn3586(m, ag, bi, 0, cu, aC, e)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		cy = bi
		cz = cu
		cA = bg
		cB = 2
		goto s
	}
	bj = ji
	goto b3
b4:
	if bj < 0 {
		ah = bj
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if jl <= 0 {
		goto ch
	}
	jm = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	s = Fn6052(m, 44)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 6
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(s+40))) = cv
	*(*int32)(unsafe.Add(a, uint32(s+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(s+16))) = jm
	*(*int64)(unsafe.Add(a, uint32(s+8))) = 1
	jn = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(s+24))) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if jo < cv {
		goto cj
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e+104)))
	if eq != 0 {
		goto ck
	}
	er = e + 72
cl:
	*(*int32)(unsafe.Add(a, uint32(er))) = s
	*(*int32)(unsafe.Add(a, uint32(ag))) = s
	es = cv
	goto b5
ch:
	ah = 0
	goto i
ci:
	ah = -5
	goto i
cj:
	if s == 0 {
		goto C
	}
	i = s
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(eo-8) {
		goto cn
	}
	jq = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	Fn3575(m, jq)
	a = m.M
	b = m.StepsLeft
	ep = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn6053(m, i)
	a = m.M
	b = m.StepsLeft
	if ep != 0 {
		i = ep
		goto cm
	}
C:
	ah = -11
	goto i
a:
	m.StepsLeft = b - 1
	Fn6053(m, i)
	a = m.M
	b = m.StepsLeft
	goto C
co:
	jv = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn3575(m, jv)
	a = m.M
	b = m.StepsLeft
	goto a
cp:
	ju = *(*int32)(unsafe.Add(a, uint32(i+36)))
	m.StepsLeft = b - 1
	Fn6053(m, ju)
	a = m.M
	b = m.StepsLeft
	goto a
cq:
	jt = *(*int32)(unsafe.Add(a, uint32(i+24)))
	m.StepsLeft = b - 1
	Fn3575(m, jt)
	a = m.M
	b = m.StepsLeft
	goto a
cr:
	js = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn3575(m, js)
	a = m.M
	b = m.StepsLeft
	goto a
cs:
	cx = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if cx == 0 {
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.StepsLeft = b - 1
	Fn6053(m, jr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, cx)
	a = m.M
	b = m.StepsLeft
	goto a
cn:
	switch eo {
	case 0:
	case 1:
		goto cs
	default:
		goto a
	case 4:
		goto cp
	case 5:
		goto cr
	case 6:
		goto cq
	case 7:
		goto co
	}
	jp = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if jp == 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if cw == 0 {
		goto a
	}
	if cw == i+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6053(m, cw)
	a = m.M
	b = m.StepsLeft
	goto a
ck:
	er = eq
	goto cl
b6:
	jx = *(*int32)(unsafe.Add(a, uint32(e+60)))
	*(*int32)(unsafe.Add(a, uint32(y+12))) = jx
	m.G0 = R + 48
	et = ah
	goto A
ao:
	if z != 0 {
		v = o
		ae = z
		r = g
		goto g
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g)+88))
	bk = base.B2i32(eu <= 0)
	aa = eu
	goto ap
aq:
	if bk != 0 {
		d = f
		bC = bk
		bD = aa
		h = o
		bE = x
		ak = z
		c = g
		t = P
		goto o
	}
	jK = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(jK+8))))
	jL = base.B2i32(ev&128 == 0)
	if ev&128 == 0 {
		d = f
		bC = jL
		bD = aa
		h = o
		bE = x
		ak = z
		c = g
		t = P
		goto o
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(f+53))))
	ew = jM & 1
	if ew != 0 {
		d = f
		bC = ew
		bD = aa
		h = o
		bE = x
		ak = z
		c = g
		t = P
		goto o
	}
	jN = *(*int32)(unsafe.Add(a, uint32(g)+84))
	bl = base.B2i32(aa == jN)
	goto ar
as:
	if bl != 0 {
		fE = bl
		fF = aa
		fG = z
		goto ax
	}
	p = g + 24
	aE = g + 148
	goto at
au:
	ex = 0
	jQ = m.G1
	if jQ == 2 {
		goto ct
	}
	bn = aE
	bo = f
	ey = ex
	ez = Y
cu:
	jZ = m.G1
	if jZ == 2 {
		goto cv
	}
	eA = ex
cw:
	j6 = m.G1
	if j6 == 0 {
		goto cx
	}
	bs = bn
	cN = ey
	aj = ez
cy:
	kp = m.G1
	if kp == 0 {
		goto cz
	}
	cZ = bs
cA:
	kw = m.G1
	fm = 0
	if base.B2i32(kw == fm)|base.B2i32(eA == fm) != 0 {
		goto cB
	}
	fA = cZ
cC:
	fB = fA
cD:
	lv = m.G1
	if lv == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	fD = 1
	lF = m.G1
	if lF == fD {
		G = f
		H = p
		I = aE
		J = o
		K = x
		L = z
		N = g
		O = fD
		goto d
	}
	da = fC
	goto av
ct:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 16
	jU = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(bm)))
	jW = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bn = jV
	bo = jY
	ey = jX
	ez = jW
	goto cu
cF:
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = 0
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 4
	lB = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = cN
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 16
	fC = 0
	goto D
cv:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	eA = j5
	goto cw
cx:
	j7 = m.G0
	aF = j7 - 16
	m.G0 = aF
	eB = p + 60
	cC = *(*int32)(unsafe.Add(a, uint32(eB)))
	A = aF - (cC<<2+19)&-16
	m.G0 = A
	if cC <= 0 {
		goto E
	}
	eC = cC + 1
	eD = 2
	if eD < eC {
		goto cG
	}
	eE = eD
cH:
	eF = eE<<2 - 4
	if eF == 0 {
		goto E
	}
	base.MemoryFill(m, A+4, int32(0), eF)
E:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = 0
	aG = aF + 12
	bp = bn
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	eG = *(*int32)(unsafe.Add(a, uint32(q)))
	if eG != 6 {
		goto cI
	}
	ka = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ka != 1 {
		goto u
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	if kb&4 != 0 {
		goto cJ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if kf == 0 {
		goto u
	}
	eK = q + 24
	kg = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = kg
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	m.StepsLeft = b - 1
	Fn3575(m, q)
	a = m.M
	b = m.StepsLeft
	goto t
cG:
	eE = eC
	goto cH
F:
	ki = *(*int32)(unsafe.Add(a, uint32(bn)))
	cG = *(*int32)(unsafe.Add(a, uint32(eB)))
	l = ki
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 0
	kj = *(*int32)(unsafe.Add(a, uint32(l)))
	switch kj - 4 {
	case 0:
		goto cK
	case 1:
		cI = 8
		goto v
	case 2:
		goto cL
	case 3:
		goto cM
	case 4, 5:
		goto cN
	default:
		cM = bq
	}
H:
	ai = cM
j:
	bs = ai
	cN = aF
	aj = A
	goto cy
u:
	bp = q + 24
	goto t
k:
	goto F
cO:
	eL = q + 8
	kh = *(*int32)(unsafe.Add(a, uint32(eL)))
	if kh != 0 {
		bp = eL
		goto t
	}
	goto k
cI:
	switch eG - 5 {
	case 0:
	default:
		goto k
	case 2:
		goto cO
	case 3, 4:
		goto cP
	}
	cE = q + 8
	j8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.StepsLeft = b - 1
	Fn3503(m, cE, A, aG)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if j8 == cF {
		goto k
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if j9 != 5 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3584(m, q, cF)
	a = m.M
	b = m.StepsLeft
	goto F
cP:
	cD = q
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3503(m, cD+4, A, aG)
	a = m.M
	b = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	if eH != 0 {
		cD = eH
		goto cQ
	}
	goto k
cJ:
	kc = *(*int32)(unsafe.Add(a, uint32(aG)))
	eI = kc + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eI
	eJ = q + 12
	kd = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(A+kd<<2))) = eI
	ke = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ke
	goto u
cM:
	eZ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if eZ != 0 {
		l = eZ
		goto G
	}
	cM = bq
	goto H
cK:
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	if ko&8 == 0 {
		goto cR
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 0 < eS {
		goto cS
	}
	eY = bq
cT:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = eY
	ai = 0
	goto j
v:
	kn = *(*int32)(unsafe.Add(a, uint32(l+cI)))
	l = kn
	goto G
cL:
	eO = 24
	eP = 8
	kl = *(*int32)(unsafe.Add(a, uint32(l+eP)))
	if kl != eP {
		cI = eO
		goto v
	}
	eQ = l + 12
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if cG < eR {
		goto cU
	}
	km = *(*int32)(unsafe.Add(a, uint32(A+eR<<2)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = km
	cI = eO
	goto v
cN:
	cH = l
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	m.StepsLeft = b - 1
	eM = Fn3504(m, kk, A, cG)
	a = m.M
	b = m.StepsLeft
	if eM != 0 {
		cM = eM
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cH+8)))
	if eN != 0 {
		cH = eN
		goto cV
	}
	ai = 0
	goto j
cU:
	ai = -208
	goto j
cR:
	ai = -209
	goto j
cS:
	eT = *(*int32)(unsafe.Add(a, uint32(l+36)))
	if eT != 0 {
		goto cW
	}
	cJ = l + 12
cX:
	br = bq
	cK = cJ
	eU = eS
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cG < eV {
		goto cZ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(A+eV<<2)))
	if 0 < eW {
		goto c0
	}
	cL = br
c1:
	eX = eU - 1
	if eX != 0 {
		br = cL
		cK = cK + 4
		eU = eX
		goto cY
	}
	eY = cL
	goto cT
cW:
	cJ = eT
	goto cX
cZ:
	ai = -208
	goto j
c0:
	*(*int32)(unsafe.Add(a, uint32(cJ+br<<2))) = eW
	cL = br + 1
	goto c1
cz:
	if bs != 0 {
		fB = bs
		goto cD
	}
	e0 = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(p+60)))
	if e1 <= 0 {
		goto w
	}
	cO = p + 72
	cP = e1 + 1
	if cP < 3 {
		goto c2
	}
	e2 = 2
	if cP <= e2 {
		goto c3
	}
	e3 = cP
c4:
	e4 = 1
	e5 = e3 - e4
	e6 = p + 104
	aH = 8
	bt = e0
	cQ = 0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = aH + aj
	kq = *(*int32)(unsafe.Add(a, uint32(e7-4)))
	if 0 < kq {
		goto c6
	}
	bu = bt
c7:
	ks = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 0 < ks {
		goto c8
	}
	cT = bu
c9:
	fa = cQ + 2
	if e5&-2 != fa {
		aH = aH + 8
		bt = cT
		cQ = fa
		goto c5
	}
	if e5&e4 == 0 {
		goto w
	}
	fb = cT
	cU = cQ + 3
da:
	ku = *(*int32)(unsafe.Add(a, uint32(aj+cU<<2)))
	if ku <= 0 {
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(p+104)))
	if fc != 0 {
		goto db
	}
	cV = cO
dc:
	fd = 2
	kv = *(*int32)(unsafe.Add(a, uint32(cV+cU<<(uint(fd)%32))))
	*(*int32)(unsafe.Add(a, uint32(cV+fb<<(uint(fd)%32)))) = kv
w:
	bv = p + 16
	fe = *(*int32)(unsafe.Add(a, uint32(bv)))
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(bv))) = ff
	bw = aj + 8
	cW = 1
	bx = ff
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if int32(uint32(fe)>>(uint(cW)%32))&1 == 0 {
		aI = bx
		goto I
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bw-4)))
	if 31 < fg {
		aI = bx
		goto I
	}
	fh = int32(int64(bx) | int64(int32(1)<<(uint(fg)%32)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = fh
	aI = fh
I:
	fi = cW + 1
	if fi != 32 {
		goto de
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	*(*int32)(unsafe.Add(a, uint32(p+60))) = cY
	*(*int32)(unsafe.Add(a, uint32(bo+12))) = cY
	cZ = cY
	goto cA
c2:
	fb = e0
	cU = 1
	goto da
c3:
	e3 = e2
	goto c4
c6:
	e8 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if e8 != 0 {
		goto df
	}
	cR = cO
dg:
	kr = *(*int32)(unsafe.Add(a, uint32(aH+cR-4)))
	*(*int32)(unsafe.Add(a, uint32(cR+bt<<2))) = kr
	bu = bt + 1
	goto c7
df:
	cR = e8
	goto dg
c8:
	e9 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if e9 != 0 {
		goto dh
	}
	cS = cO
di:
	kt = *(*int32)(unsafe.Add(a, uint32(aH+cS)))
	*(*int32)(unsafe.Add(a, uint32(cS+bu<<2))) = kt
	cT = bu + 1
	goto c9
dh:
	cS = e9
	goto di
db:
	cV = fc
	goto dc
de:
	fj = fi - 1
	if int32(uint32(fe)>>(uint(fj)%32))&2 == 0 {
		cX = aI
		goto J
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 31 < fk {
		cX = aI
		goto J
	}
	fl = int32(int64(aI) | int64(int32(1)<<(uint(fk)%32)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = fl
	cX = fl
J:
	bw = bw + 8
	cW = fj + 2
	bx = cX
	goto dd
cB:
	kx = m.G1
	if kx == 2 {
		goto dj
	}
	c0 = bo
	c1 = aj
dk:
	kE = m.G1
	if kE == 2 {
		goto dl
	}
	fo = 0
dm:
	kL = m.G1
	kM = m.G1
	if kM != 0 {
		goto dn
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c0+68)))
	c2 = fp
	fq = fp
do:
	if fq != 0 {
		goto dp
	}
	fr = kL
dq:
	c3 = 0
	kN = m.G1
	if base.B2i32(kN == c3)|base.B2i32(fo == c3) != 0 {
		goto dr
	}
	fs = c3
ds:
	if fs != 0 {
		goto dt
	}
du:
	fx = 0
	lk = m.G1
	if lk == fx {
		fz = fx
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lu = m.G1
	if lu == 1 {
		goto cF
	}
	fA = fz
	goto cC
dj:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 8
	kB = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = *(*int32)(unsafe.Add(a, uint32(fn)))
	kD = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	c0 = kC
	c1 = kD
	goto dk
dv:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = 0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = c2
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = c1
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 8
	fz = 0
	goto K
dl:
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH - 4
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	fo = kK
	goto dm
dn:
	c2 = c0
	fq = 1
	goto do
dp:
	fr = 1
	goto dq
dr:
	fs = fr
	goto ds
dt:
	ft = 0
	kO = m.G1
	if kO == 2 {
		goto dw
	}
	c4 = c2
	c5 = 2276
	c6 = c1
	fu = ft
dx:
	kX = m.G1
	if kX == 2 {
		goto dy
	}
	fv = ft
dz:
	k4 = m.G1
	if k4 == 0 {
		goto dA
	}
	c7 = c5
	c8 = fu
dB:
	k6 = m.G1
	fw = 0
	if base.B2i32(k6 == fw)|base.B2i32(fv == fw) != 0 {
		goto dC
	}
dD:
	k9 = m.G1
	if k9 == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	lj = m.G1
	if lj == 1 {
		goto dv
	}
	goto du
dw:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 16
	kS = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(by)))
	kU = *(*int32)(unsafe.Add(a, uint32(by)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(by)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(by)+12))
	c4 = kT
	c5 = kU
	c6 = kV
	fu = kW
	goto dx
dF:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = c9
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c4
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = c8
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 16
	goto L
dy:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	fv = k3
	goto dz
dA:
	k5 = m.G0
	aJ = k5 - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = c6
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = c5
	c7 = aJ + 8
	c8 = aJ
	goto dB
dC:
	c9 = 0
	m.StepsLeft = b - 1
	k7 = Fn3958(m, c4, 2338, c9, c7, c9)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		goto dF
	}
	goto dD
dE:
	m.G0 = c8 + 16
	goto L
cE:
	m.G0 = cN + 16
	fC = fB
	goto D
ay:
	fH = *(*int32)(unsafe.Add(a, uint32(g)+148))
	fI = 0
	ab = fH
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = *(*int32)(unsafe.Add(a, uint32(ab)))
	switch lI - 4 {
	case 0:
		goto dG
	case 1:
		goto dH
	case 2:
		fL = 24
		goto N
	case 3:
		goto dI
	case 4, 5:
		goto dJ
	default:
		dc = fI
	}
O:
	dd = dc
P:
	fO = fH
	fP = dd
	goto az
dI:
	fN = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if fN != 0 {
		ab = fN
		goto M
	}
	dc = fI
	goto O
dG:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(ab+5))))
	if lL&8 != 0 {
		goto dK
	}
	fM = -209
dL:
	dd = fM
	goto P
N:
	lK = *(*int32)(unsafe.Add(a, uint32(ab+fL)))
	ab = lK
	goto M
dH:
	fL = 8
	goto N
dJ:
	db = ab
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(db+4)))
	m.StepsLeft = b - 1
	fJ = Fn3493(m, lJ)
	a = m.M
	b = m.StepsLeft
	if fJ != 0 {
		dc = fJ
		goto O
	}
	fK = *(*int32)(unsafe.Add(a, uint32(db+8)))
	if fK != 0 {
		db = fK
		goto dM
	}
	dd = 0
	goto P
dK:
	fM = 0
	goto dL
aA:
	fV = lM
	goto aB
aC:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fX = 0
	dg = fX
	aK = fW
	B = base.B2i32(fW <= fX)
	goto aD
aE:
	if B != 0 {
		dp = dg
		gi = aK
		dq = ak
		goto aK
	}
	m.StepsLeft = b - 1
	fY = Fn6052(m, aK<<3)
	a = m.M
	b = m.StepsLeft
	if fY != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = fY
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 12
		lP = *(*int32)(unsafe.Add(a, uint32(c)+148))
		aL = c + 24
		al = lP
		goto aF
	}
	v = h
	ae = -5
	r = c
	goto g
aG:
	m.StepsLeft = b - 1
	lR = Fn3494(m, al, aL)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		G = d
		H = aL
		I = al
		J = h
		K = B
		L = ak
		N = c
		O = 2
		goto d
	}
	bF = lR
	goto aH
aI:
	if bF != 0 {
		av = aL
		aw = al
		ax = B
		W = bF
		goto h
	}
	lU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bG = 0
	n = lU
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if fZ != 7 {
		goto dO
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if base.I32_popcnt(f4) != 1 {
		T = bG
		goto e
	}
	if 3 < uint32(base.I32_ctz(f4)-10) {
		T = bG
		goto e
	}
	lY = *(*int32)(unsafe.Add(a, uint32(n+8)))
	n = lY
	goto dN
Q:
	ma = base.B2i32(bI < 0)
	if bI < 0 {
		av = ma
		aw = al
		ax = B
		W = bI
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dm = c + 24
	ac = dl
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = 8
	mb = *(*int32)(unsafe.Add(a, uint32(ac)))
	switch mb - 5 {
	case 0:
		bK = f9
		goto l
	case 1:
		goto dQ
	case 2:
		goto dR
	case 3, 4:
		goto dS
	default:
		do = 0
	}
R:
	am = do
x:
	if am != 0 {
		av = dm
		aw = dl
		ax = B
		W = am
		goto h
	}
	mh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gf = mh
	gg = dl
	gh = am
	goto aJ
e:
	bI = T
	goto Q
dT:
	bH = n + 4
	f5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if f5&384 == 256 {
		goto dU
	}
dV:
	l7 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	m.StepsLeft = b - 1
	l8 = Fn3495(m, l7)
	a = m.M
	b = m.StepsLeft
	l9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	T = l8 | int32(uint32(l9)>>8)&1
	goto e
dO:
	switch fZ - 5 {
	case 0:
	case 1:
		goto dT
	default:
		T = bG
		goto e
	case 3, 4:
		goto dW
	}
	lW = *(*int32)(unsafe.Add(a, uint32(n+8)))
	m.StepsLeft = b - 1
	dk = Fn3495(m, lW)
	a = m.M
	b = m.StepsLeft
	lX = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if lX != 0 {
		T = dk
		goto e
	}
	if dk != 1 {
		T = dk
		goto e
	}
	f3 = 1
	*(*int32)(unsafe.Add(a, uint32(n+36))) = f3
	bI = f3
	goto Q
dW:
	dh = n
	f0 = bG
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = 1
	lV = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	m.StepsLeft = b - 1
	di = Fn3495(m, lV)
	a = m.M
	b = m.StepsLeft
	if di != f1 {
		goto dY
	}
	dj = f1
dZ:
	f2 = *(*int32)(unsafe.Add(a, uint32(dh+8)))
	if f2 != 0 {
		dh = f2
		f0 = dj
		goto dX
	}
	T = dj
	goto e
dY:
	if di < 0 {
		T = di
		goto e
	}
	dj = f0
	goto dZ
dU:
	*(*int32)(unsafe.Add(a, uint32(bH))) = f5 | 8
	lZ = *(*int32)(unsafe.Add(a, uint32(n+24)))
	m.StepsLeft = b - 1
	l6 = Fn3505(m, lZ)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if l6 != 0 {
		goto d0
	}
	f8 = f6
d1:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = f8 & -9
	goto dV
d0:
	f7 = f6 | 128
	*(*int32)(unsafe.Add(a, uint32(n+4))) = f7
	f8 = f7
	goto d1
l:
	mg = *(*int32)(unsafe.Add(a, uint32(ac+bK)))
	ac = mg
	goto dP
d2:
	mf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mf & -9
	bK = gd
	goto l
dQ:
	gd = 24
	bJ = ac + 4
	ge = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ge&128 == 0 {
		bK = gd
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ge | 8
	md = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	m.StepsLeft = b - 1
	me = Fn3506(m, md, dm, 1)
	a = m.M
	b = m.StepsLeft
	if me <= 0 {
		goto d2
	}
	do = -221
	goto R
dR:
	gc = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if base.I32_popcnt(gc) != 1 {
		goto d3
	}
	if uint32(base.I32_ctz(gc)-10) < 4 {
		bK = f9
		goto l
	}
	am = 0
	goto x
dS:
	dn = ac
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	m.StepsLeft = b - 1
	ga = Fn3496(m, mc, dm)
	a = m.M
	b = m.StepsLeft
	if ga != 0 {
		do = ga
		goto R
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dn+8)))
	if gb != 0 {
		dn = gb
		goto d4
	}
	am = 0
	goto x
d3:
	am = 0
	goto x
aL:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = dp
	mj = *(*int32)(unsafe.Add(a, uint32(c)+148))
	aM = c + 24
	aN = mj
	goto aM
aN:
	m.StepsLeft = b - 1
	ml = Fn3497(m, aN, d, 0, aM)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		G = d
		H = aM
		I = aN
		J = h
		K = B
		L = dq
		N = c
		O = 3
		goto d
	}
	bL = ml
	goto aO
aP:
	if bL != 0 {
		av = aM
		aw = aN
		ax = B
		W = bL
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = dr
	mo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = dr | mo
	*(*int32)(unsafe.Add(a, uint32(d+104))) = 0
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(d+76))) = dZ
	gj = d + 84
	*(*int64)(unsafe.Add(a, uint32(gj))) = dZ
	*(*int64)(unsafe.Add(a, uint32(d+92))) = dZ
	mp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gk = d + 52
	mq = *(*int32)(unsafe.Add(a, uint32(gk)))
	if mq&48 != 0 {
		goto d5
	}
	gl = dr | mp
d6:
	*(*int32)(unsafe.Add(a, uint32(d+40))) = gl
	gm = d + 100
	mr = *(*int32)(unsafe.Add(a, uint32(gm)))
	m.StepsLeft = b - 1
	Fn6053(m, mr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	ms = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 0
	mt = *(*int32)(unsafe.Add(a, uint32(d+60)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(d+72)))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = mv
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c + 24
	aO = ms
	aP = c + 152
	an = gj
	bM = c + 176
	goto aQ
d5:
	gl = -1
	goto d6
aR:
	m.StepsLeft = b - 1
	mx = Fn3498(m, aO, bM, aP)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		G = d
		H = aO
		I = aP
		J = h
		K = an
		L = bM
		N = c
		O = 4
		goto d
	}
	bN = mx
	goto aS
aT:
	if bN != 0 {
		av = aO
		aw = aP
		ax = an
		W = bN
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+188))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if dt&6144 != 0 {
		goto d7
	}
	gn = 53253
d8:
	gp = ds&2072 | gn&dt
	*(*int32)(unsafe.Add(a, uint32(an))) = gp
	if ds&24 != 0 {
		goto d9
	}
ea:
	mA = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if mA <= 0 {
		goto eb
	}
ec:
	ao = *(*int32)(unsafe.Add(a, uint32(d+60)))
	C = c + 192
	D = c + 244
	aQ = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if aQ == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+216)))
	if aR == 0 {
		goto y
	}
	if 2 < aR {
		du = aR
		dv = aQ
		goto S
	}
	if 2 < aQ {
		du = aR
		dv = aQ
		goto S
	}
	gq = 4
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c+220))))
	gs = base.I32_extend8_s(gr)
	if gs < 0 {
		bO = gq
		goto T
	}
	if gs == 0 {
		goto ed
	}
ee:
	mD = int32(*(*int16)(unsafe.Add(a, uint32(gr<<1)+uint32(_consts[97]))))
	bO = mD
T:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(c+272))))
	gu = base.I32_extend8_s(gt)
	if gu < 0 {
		bP = gq
		goto U
	}
	if gu == 0 {
		goto ef
	}
eg:
	mF = int32(*(*int16)(unsafe.Add(a, uint32(gt<<1)+uint32(_consts[97]))))
	bP = mF
U:
	if 1 < aQ {
		goto eh
	}
	gv = bO
ei:
	if 1 < aR {
		goto ej
	}
	gw = bP
ek:
	du = gw
	dv = gv
S:
	mG = *(*int32)(unsafe.Add(a, uint32(c+264)))
	gx = 0
	dw = dv << (uint(base.B2i32(mG <= gx)) % 32)
	if dw <= gx {
		goto m
	}
	mH = *(*int32)(unsafe.Add(a, uint32(c+212)))
	gy = 0
	dx = du << (uint(base.B2i32(mH <= gy)) % 32)
	if dx <= gy {
		goto y
	}
	gz = 0
	gA = *(*int32)(unsafe.Add(a, uint32(c+196)))
	if gA == -1 {
		bQ = gz
		goto V
	}
	mI = *(*int32)(unsafe.Add(a, uint32(C)))
	gB = gA - mI
	if 99 < uint32(gB) {
		bQ = dx
		goto V
	}
	mJ = int32(*(*int16)(unsafe.Add(a, uint32(gB<<1)+uint32(_consts[98]))))
	bQ = dx * mJ
V:
	gC = *(*int32)(unsafe.Add(a, uint32(c+248)))
	if gC == -1 {
		bR = gz
		goto W
	}
	mK = *(*int32)(unsafe.Add(a, uint32(D)))
	gD = gC - mK
	if 99 < uint32(gD) {
		goto el
	}
	mL = int32(*(*int16)(unsafe.Add(a, uint32(gD<<1)+uint32(_consts[98]))))
	bR = dw * mL
W:
	if bQ < bR {
		goto y
	}
	if bR < bQ {
		goto m
	}
	mM = *(*int32)(unsafe.Add(a, uint32(D)))
	mN = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(mN) <= uint32(mM) {
		goto m
	}
y:
	mO = *(*int32)(unsafe.Add(a, uint32(D)+48))
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = mO
	oG = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(C))) = oL
m:
	bS = 1
	aS = *(*int32)(unsafe.Add(a, uint32(c)+216))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if aT <= 0 {
		bU = aT
		goto z
	}
	dy = 200
	gE = base.I32_div_u_s(dy, aT)
	mP = base.B2i32(uint32(dy) < uint32(aT))
	if uint32(dy) < uint32(aT) {
		bU = mP
		goto z
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+212))
	dz = 0
	bT = aS * 20 << (uint(base.B2i32(mQ <= dz)) % 32)
	mR = base.B2i32(bT <= dz)
	if bT <= dz {
		b4 = mR
		b5 = aS
		b6 = bS
		a1 = ao
		goto q
	}
	gF = 0
	gG = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if gG == -1 {
		aU = gF
		goto X
	}
	mS = *(*int32)(unsafe.Add(a, uint32(c)+192))
	gH = gG - mS
	if 99 < uint32(gH) {
		aU = bT
		goto X
	}
	mT = int32(*(*int16)(unsafe.Add(a, uint32(gH<<1)+uint32(_consts[98]))))
	aU = bT * mT
X:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if gI == -1 {
		ap = gF
		goto Y
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+348))
	gJ = gI - mU
	if 99 < uint32(gJ) {
		goto em
	}
	mV = int32(*(*int16)(unsafe.Add(a, uint32(gJ<<1)+uint32(_consts[98]))))
	ap = gE * mV
Y:
	if aU < ap {
		b4 = ap
		b5 = aS
		b6 = bS
		a1 = ao
		goto q
	}
	mW = base.B2i32(ap < aU)
	if ap < aU {
		bU = mW
		goto z
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+192))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+348))
	gM = base.B2i32(uint32(gL) < uint32(gK))
	if uint32(gL) < uint32(gK) {
		b4 = gM
		b5 = aS
		b6 = bS
		a1 = ao
		goto q
	}
	bU = gM
z:
	dA = bU
	E = aS
	dB = bS
	aV = ao
	goto aU
d7:
	gn = 20485
	goto d8
d9:
	oF = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(d+88))) = oF
	goto ea
eb:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if mB <= 0 {
		dF = ds
		dG = dt
		dH = an
		dI = gp
		goto bi
	}
	goto ec
ed:
	mC = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if 1 < mC {
		bO = 20
		goto T
	}
	goto ee
ef:
	mE = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if 1 < mE {
		bP = 20
		goto U
	}
	goto eg
eh:
	gv = bO + 5
	goto ei
ej:
	gw = bP + 5
	goto ek
el:
	bR = dw
	goto W
em:
	ap = gE
	goto Y
aV:
	if E == 0 {
		goto en
	}
	m.StepsLeft = b - 1
	aq = Fn6052(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d+100))) = aq
	if aq == 0 {
		goto eo
	}
	if E != 0 {
		goto ep
	}
eq:
	gN = aq + E
	*(*int32)(unsafe.Add(a, uint32(d+104))) = gN
	mY = *(*int32)(unsafe.Add(a, uint32(aV+60)))
	bV = aq
	bW = gN
	ad = mY
	goto aW
en:
	b1 = dA
	b2 = E
	au = dB
	a0 = 0
	goto p
eo:
	b1 = aq
	b2 = E
	au = 0
	a0 = -5
	goto p
ep:
	base.MemoryCopy(m, aq, c+220, E)
	goto eq
aX:
	m.StepsLeft = b - 1
	m0 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, bV, bW, aV)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		G = d
		H = bV
		I = bW
		J = h
		K = ad
		L = aV
		N = c
		O = 5
		goto d
	}
	u = m0
	goto aY
aZ:
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	bX = base.B2i32(m4 <= 0)
	ar = m3
	goto a0
a1:
	if bX != 0 {
		gR = bX
		aW = ar
		bZ = ad
		goto a6
	}
	if ar <= 2 {
		goto er
	}
es:
	m8 = *(*int32)(unsafe.Add(a, uint32(d+100)))
	m9 = *(*int32)(unsafe.Add(a, uint32(d+104)))
	bY = d + 108
	as = m9
	at = m8
	goto a2
er:
	gO = 4
	m6 = base.B2i32(ar != 2)
	if ar != 2 {
		F = gO
		U = m6
		V = ad
		goto f
	}
	m7 = base.B2i32(u == 0)
	if u == 0 {
		F = gO
		U = m7
		V = ad
		goto f
	}
	goto es
a3:
	gP = 1
	m.StepsLeft = b - 1
	nb = Fn3500(m, at, as, d, bY, gP)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == gP {
		G = d
		H = bY
		I = as
		J = h
		K = at
		L = u
		N = c
		O = 6
		goto d
	}
	dC = nb
	goto a4
a5:
	if dC != 0 {
		goto et
	}
	if u != 0 {
		goto eu
	}
	gQ = 7
ev:
	F = gQ
	U = as
	V = at
	goto f
et:
	F = 4
	U = as
	V = at
	goto f
eu:
	gQ = 6
	goto ev
a7:
	if aW <= 2 {
		goto ew
	}
ex:
	nh = *(*int32)(unsafe.Add(a, uint32(d+100)))
	ni = *(*int32)(unsafe.Add(a, uint32(d+104)))
	b0 = d + 108
	aX = ni
	aY = nh
	goto a8
ew:
	gS = 1
	nf = base.B2i32(aW != 2)
	if aW != 2 {
		F = gS
		U = nf
		V = bZ
		goto f
	}
	ng = base.B2i32(u == 0)
	if u == 0 {
		F = gS
		U = ng
		V = bZ
		goto f
	}
	goto ex
a9:
	m.StepsLeft = b - 1
	nk = Fn3500(m, aY, aX, d, b0, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		G = d
		H = b0
		I = aX
		J = h
		K = aY
		L = u
		N = c
		O = 7
		goto d
	}
	dD = nk
	goto ba
bb:
	if dD != 0 {
		goto ey
	}
	if u != 0 {
		goto ez
	}
	gT = 3
eA:
	gU = gT
	goto bc
ey:
	F = 1
	U = aX
	V = aY
	goto f
ez:
	gT = 2
	goto eA
bd:
	*(*int32)(unsafe.Add(a, uint32(d+76))) = F
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(d+372))) = aZ
	no = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(d+376))) = no
	gV = 0
	gW = 1
	np = base.B2i32(aZ == -1)
	if aZ == -1 {
		b1 = np
		b2 = aZ
		au = gW
		a0 = gV
		goto p
	}
	nq = *(*int32)(unsafe.Add(a, uint32(d+104)))
	gX = aZ + nq
	nr = *(*int32)(unsafe.Add(a, uint32(d+100)))
	gY = gX - nr
	*(*int32)(unsafe.Add(a, uint32(d+80))) = gY
	gZ = gY
	g0 = gX
	g1 = gW
	g2 = gV
	goto be
bf:
	b3 = d + 96
	nt = *(*int32)(unsafe.Add(a, uint32(b3)))
	nu = *(*int32)(unsafe.Add(a, uint32(c)+200))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+204))
	dE = nt | nu&2 | nv&32
	*(*int32)(unsafe.Add(a, uint32(b3))) = dE
	if au != 0 {
		b9 = dE
		ca = b3
		cb = au
		a3 = a0
		goto r
	}
	g3 = dE
	g4 = b3
	goto bg
bh:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if nx <= 0 {
		v = h
		ae = W
		r = c
		goto g
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn6053(m, ny)
	a = m.M
	b = m.StepsLeft
	v = h
	ae = W
	r = c
	goto g
bj:
	nA = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if nA <= 0 {
		b7 = dF
		dL = dG
		dM = dH
		g7 = dI
		goto bm
	}
	goto bk
bl:
	base.MemoryCopy(m, d+108, c+368, int32(256))
	*(*int32)(unsafe.Add(a, uint32(d+76))) = 5
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+348))
	*(*int32)(unsafe.Add(a, uint32(d+372))) = dJ
	nC = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d+376))) = nC
	if dJ != -1 {
		goto eB
	}
eC:
	dK = d + 96
	nD = *(*int32)(unsafe.Add(a, uint32(dK)))
	nE = *(*int32)(unsafe.Add(a, uint32(c)+356))
	g5 = nD | nE&2
	nF = *(*int32)(unsafe.Add(a, uint32(c)+360))
	g6 = g5 | nF&32
	*(*int32)(unsafe.Add(a, uint32(dK))) = g6
	b9 = g6
	ca = dK
	cb = g5
	a3 = a1
	goto r
eB:
	*(*int32)(unsafe.Add(a, uint32(d+80))) = dJ + 1
	goto eC
bn:
	a2 = d + 96
	nH = *(*int32)(unsafe.Add(a, uint32(a2)))
	b8 = nH | dL&2
	*(*int32)(unsafe.Add(a, uint32(a2))) = b8
	nI = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if nI != 0 {
		b9 = b7
		ca = b8
		cb = dM
		a3 = a2
		goto r
	}
	g8 = b8 | b7&32
	*(*int32)(unsafe.Add(a, uint32(a2))) = g8
	g9 = g8
	ha = b8
	hb = a2
	goto bo
bp:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if dN != 0 {
		goto eD
	}
eE:
	nK = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dO = nK
	hc = dN
	goto bq
eD:
	m.StepsLeft = b - 1
	Fn6053(m, dN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	goto eE
br:
	m.StepsLeft = b - 1
	nM = Fn3501(m, dO, d)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		G = d
		H = dO
		I = hc
		J = h
		K = cb
		L = a3
		N = c
		O = 8
		goto d
	}
	a4 = nM
	goto bs
bt:
	if a4 == 0 {
		goto eF
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if n6 <= 0 {
		a5 = a4
		goto n
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn6053(m, n7)
	a = m.M
	b = m.StepsLeft
	a5 = a4
n:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if hw == 0 {
		goto Z
	}
	j = hw
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(hx-8) {
		goto eH
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	m.StepsLeft = b - 1
	Fn3575(m, n9)
	a = m.M
	b = m.StepsLeft
	hy = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn6053(m, j)
	a = m.M
	b = m.StepsLeft
	if hy != 0 {
		j = hy
		goto eG
	}
Z:
	hz = a5
	goto bu
eF:
	hd = 1
	he = *(*int32)(unsafe.Add(a, uint32(d+8)))
	hf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cc = hf + hd
	if uint32(cc) <= uint32(he) {
		goto eI
	}
	hg = he
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = hg << 1
	if uint32(cd) < uint32(cc) {
		hg = cd
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cd
	nQ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	dP = Fn6055(m, nQ, cd)
	a = m.M
	b = m.StepsLeft
	if dP == 0 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dP
	nR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hh = dP
	hi = nR
eL:
	*(*uint8)(unsafe.Add(a, uint32(hh+hi))) = uint8(hd)
	hj = d + 4
	nS = *(*int32)(unsafe.Add(a, uint32(hj)))
	if uint32(nS) < uint32(cc) {
		goto eM
	}
eN:
	hk = 0
eO:
	nT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 0 < nT {
		goto eP
	}
	ch = hk
eQ:
	n3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if n3 == 0 {
		goto eR
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 2
	a5 = ch
	goto n
eI:
	nP = *(*int32)(unsafe.Add(a, uint32(d)))
	hh = nP
	hi = hf
	goto eL
eK:
	hk = -5
	goto eO
eM:
	*(*int32)(unsafe.Add(a, uint32(hj))) = cc
	goto eN
eP:
	hl = 0
	hm = c + 12
	nU = *(*int32)(unsafe.Add(a, uint32(hm)))
	if hl < nU {
		goto eT
	}
eU:
	cg = 0
aa:
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn6053(m, n2)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		v = h
		ae = cg
		r = c
		goto g
	}
	ch = 0
	goto eQ
eT:
	dQ = hl
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	hn = nV + dQ<<3
	ho = *(*int32)(unsafe.Add(a, uint32(hn+4)))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(ho+5))))
	if nW&2 == 0 {
		cg = -11
		goto aa
	}
	nX = *(*int32)(unsafe.Add(a, uint32(ho+20)))
	hp = d + 8
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hn)))
	ce = hr + 4
	if uint32(ce) <= uint32(hq) {
		goto eW
	}
	hs = hq
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = hs << 1
	if uint32(cf) < uint32(ce) {
		hs = cf
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = cf
	nZ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	dR = Fn6055(m, nZ, cf)
	a = m.M
	b = m.StepsLeft
	if dR == 0 {
		cg = -5
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dR
	ht = dR
eY:
	*(*int32)(unsafe.Add(a, uint32(hr+ht))) = nX
	hu = d + 4
	n0 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if uint32(n0) < uint32(ce) {
		goto eZ
	}
e0:
	hv = dQ + 1
	n1 = *(*int32)(unsafe.Add(a, uint32(hm)))
	if hv < n1 {
		dQ = hv
		goto eV
	}
	goto eU
eW:
	nY = *(*int32)(unsafe.Add(a, uint32(d)))
	ht = nY
	goto eY
eZ:
	*(*int32)(unsafe.Add(a, uint32(hu))) = ce
	goto e0
e1:
	n5 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if n5 != 0 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	a5 = ch
	goto n
eR:
	n4 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if n4 == 0 {
		goto e1
	}
	goto eS
e2:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 1
	a5 = ch
	goto n
b:
	m.StepsLeft = b - 1
	Fn6053(m, j)
	a = m.M
	b = m.StepsLeft
	goto Z
e3:
	oe = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn3575(m, oe)
	a = m.M
	b = m.StepsLeft
	goto b
e4:
	od = *(*int32)(unsafe.Add(a, uint32(j+36)))
	m.StepsLeft = b - 1
	Fn6053(m, od)
	a = m.M
	b = m.StepsLeft
	goto b
e5:
	oc = *(*int32)(unsafe.Add(a, uint32(j+24)))
	m.StepsLeft = b - 1
	Fn3575(m, oc)
	a = m.M
	b = m.StepsLeft
	goto b
e6:
	ob = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn3575(m, ob)
	a = m.M
	b = m.StepsLeft
	goto b
e7:
	dT = *(*int32)(unsafe.Add(a, uint32(j+40)))
	if dT == 0 {
		goto b
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.StepsLeft = b - 1
	Fn6053(m, oa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, dT)
	a = m.M
	b = m.StepsLeft
	goto b
eH:
	switch hx {
	case 0:
	case 1:
		goto e7
	default:
		goto b
	case 4:
		goto e4
	case 5:
		goto e6
	case 6:
		goto e5
	case 7:
		goto e3
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if n8 == 0 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if dS == 0 {
		goto b
	}
	if dS == j+20 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6053(m, dS)
	a = m.M
	b = m.StepsLeft
	goto b
bw:
	X = hA
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = X + 4
	dW = *(*int32)(unsafe.Add(a, uint32(hC)))
	if dW == 0 {
		goto e9
	}
	hE = X + 8
	oh = *(*int32)(unsafe.Add(a, uint32(hE)))
	if uint32(oh) <= uint32(dW) {
		goto ab
	}
	oi = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	hF = Fn6055(m, oi, dW)
	a = m.M
	b = m.StepsLeft
	if hF == 0 {
		goto ab
	}
	oj = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = oj
	hG = hF
fa:
	*(*int32)(unsafe.Add(a, uint32(X))) = hG
ab:
	hH = *(*int32)(unsafe.Add(a, uint32(X+392)))
	if hH != 0 {
		X = hH
		goto e8
	}
	hM = dU
	hN = dV
	goto bz
e9:
	og = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn6053(m, og)
	a = m.M
	b = m.StepsLeft
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(X+8))) = hD
	hG = hD
	goto fa
bx:
	if v == 0 {
		goto ac
	}
	hI = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if hI == 0 {
		goto ac
	}
	ol = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(v))) = ol
	*(*int32)(unsafe.Add(a, uint32(v+4))) = hI
	om = *(*int32)(unsafe.Add(a, uint32(r)+68))
	*(*int32)(unsafe.Add(a, uint32(v+8))) = om
ac:
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+148))
	if hJ == 0 {
		goto ad
	}
	k = hJ
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(hK-8) {
		goto fc
	}
	oo = *(*int32)(unsafe.Add(a, uint32(k+4)))
	m.StepsLeft = b - 1
	Fn3575(m, oo)
	a = m.M
	b = m.StepsLeft
	hL = *(*int32)(unsafe.Add(a, uint32(k+8)))
	m.StepsLeft = b - 1
	Fn6053(m, k)
	a = m.M
	b = m.StepsLeft
	if hL != 0 {
		k = hL
		goto fb
	}
ad:
	ou = *(*int32)(unsafe.Add(a, uint32(r)+128))
	m.StepsLeft = b - 1
	Fn6053(m, ou)
	a = m.M
	b = m.StepsLeft
	goto by
c:
	m.StepsLeft = b - 1
	Fn6053(m, k)
	a = m.M
	b = m.StepsLeft
	goto ad
fd:
	ot = *(*int32)(unsafe.Add(a, uint32(k+8)))
	m.StepsLeft = b - 1
	Fn3575(m, ot)
	a = m.M
	b = m.StepsLeft
	goto c
fe:
	os = *(*int32)(unsafe.Add(a, uint32(k+36)))
	m.StepsLeft = b - 1
	Fn6053(m, os)
	a = m.M
	b = m.StepsLeft
	goto c
ff:
	or = *(*int32)(unsafe.Add(a, uint32(k+24)))
	m.StepsLeft = b - 1
	Fn3575(m, or)
	a = m.M
	b = m.StepsLeft
	goto c
fg:
	oq = *(*int32)(unsafe.Add(a, uint32(k+8)))
	m.StepsLeft = b - 1
	Fn3575(m, oq)
	a = m.M
	b = m.StepsLeft
	goto c
fh:
	dY = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if dY == 0 {
		goto c
	}
	op = *(*int32)(unsafe.Add(a, uint32(dY)))
	m.StepsLeft = b - 1
	Fn6053(m, op)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, dY)
	a = m.M
	b = m.StepsLeft
	goto c
fc:
	switch hK {
	case 0:
	case 1:
		goto fh
	default:
		goto c
	case 4:
		goto fe
	case 5:
		goto fg
	case 6:
		goto ff
	case 7:
		goto fd
	}
	on = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if on == 0 {
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if dX == 0 {
		goto c
	}
	if dX == k+20 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6053(m, dX)
	a = m.M
	b = m.StepsLeft
	goto c
bA:
	m.G0 = hN + 624
	m.StepsLeft = b
	return hM
}
func Fn3563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, nn, no, np, nq, nr, h, ns, nt, nu, nv, nw, nx, ny, nz, nA int32
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ int32
	var nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, aY, dY, bP, bQ, gv, gw int32
	var gx, gy, iV, iW, c9, iX, gz, da, gA, gB, gC, gD, gE, iY, gF, iZ int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, n1, n2, n3 int32
	var n4, n5, n6, n7, gT, n8, n9, i0, i1, bR, gU, db, dc, oa, dZ, cs int32
	var ob, gV, ct, oc, od, i2, i3, i4, i5, dd, d0, i6, i7, i8, cu, oe int32
	var gW, i9, of, d1, de, df, ja, og, oh, jb, oi, oj, jc, gX, ok, d2 int32
	var jd, je, jf, d3, d4, d5, d6, d7, d8, ol, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, X, Y, g, Z, k, aa, ab, ac, gY, bp int32
	var bq, ba, br, bs, bt, ad, bh, bu, bv, bw, d, ae, bi, P, a6, a7 int32
	var Q, R, S, V, T, W, af, ag, ah, ai, om, on, bx, oo, gZ, d9 int32
	var ea, js, eb, ec, g0, ed, g1, jt, op, ju, bS, cv, b7, jv, b8, cw int32
	var cx, b9, cy, cz, bj, jw, jx, oq, g2, or, os, g3, g4, jy, ot, ou int32
	var jz, g5, jA, g6, ov, jB, ow, ee, ef, ox, oy, jC, oz, oA, jD, oB int32
	var jE, jF, eg, oC, eh, jG, jH, jI, oD, jJ, jK, jL, bT, jM, jN, jO int32
	var jP, jQ, jR, jS, jT, oE, jU, jV, jW, g7, oF, ei, oG, oH, oI, jX int32
	var by, jY, bk, jZ, bU, bz, ca, cb, j0, j1, g8, bb, g9, ha, hb, oJ int32
	var j2, j3, j4, cA, j5, hc, j6, ej, ek, oK, oL, el, dg, oM, oN, oO int32
	var cB, oP, em, oQ, hd, he, hf, hg, en, j7, j8, hh, j9, hi, ka, oR int32
	var eo, ep, eq, er, es, et, oS, oT, kb, oU, oV, oW, kc, hj, hk, oX int32
	var hl, oY, cc, hm, dh, di, dj, dk, oZ, kd, hn, o0, ke, kf, kg, ho int32
	var eu, ev, ew, ex, ey, ez, eA, kh, eB, eC, o1, ki, o2, cd, dl, kj int32
	var hp, bD, o3, o4, kk, kl, o5, eD, eE, o6, o7, km, o8, o9, pa, kn int32
	var ko, eF, pb, eG, kp, kq, kr, pc, ks, kt, ku, bV, kv, kw, kx, ky int32
	var kz, kA, kB, kC, kD, kE, pd, hq, pe, kF, kG, hr, eH, pf, pg, ph int32
	var kH, kI, bl, a8, bA, ce, bW, bE, cf, kJ, a9, hs, ht, hu, hv, pi int32
	var pj, kK, bX, cC, kL, hw, kM, pk, pl, eI, dm, pm, pn, po, cD, pp int32
	var eJ, pq, hx, hy, eK, kN, pr, ps, hz, kO, hA, pt, pu, kP, kQ, cE int32
	var kR, cg, kS, kT, pv, kU, pw, eL, eM, px, py, kV, pz, pA, pB, kW int32
	var eN, hB, pC, dn, kX, kY, kZ, do, hC, pD, pE, ch, hD, dp, dq, pF int32
	var k0, hE, pG, k1, k2, k3, hF, k4, k5, k6, k7, k8, k9, la, lb, lc int32
	var ld, pH, hG, pI, le, lf, eO, hH, hI, eP, pJ, pK, pL, lg, lh, li int32
	var lj, ci, bY, cF, bF, cj, bZ, cG, lk, b0, hJ, ll, hK, hL, hM, pM int32
	var hN, pN, lm, eQ, b1, cH, ln, hO, lo, pO, pP, eR, dr, pQ, pR, pS int32
	var cI, pT, hP, eS, eT, hQ, pU, pV, hR, hS, ds, hT, hU, lp, hV, hW int32
	var hX, hY, pW, pX, pY, eU, lq, lr, ls, pZ, eV, eW, cJ, eX, cK, eY int32
	var eZ, e0, lt, lu, lv, e1, lw, lx, ly, e2, lz, lA, lB, lC, b2, e3 int32
	var lD, dt, lE, lF, du, dv, dw, dx, e4, e5, e6, e7, e8, e9, p0, hZ int32
	var p1, fa, lG, h0, h1, fb, p2, p3, lH, lI, ck, bm, dy, dz, cL, cM int32
	var dA, dB, lJ, lK, bB, h2, h3, lL, p4, lM, fc, p5, cN, fd, lN, p6 int32
	var h4, lO, lP, lQ, p7, lR, lS, p8, p9, lT, lU, lV, cO, fe, cl, lW int32
	var lX, qa, lY, qb, ff, fg, qc, qd, lZ, qe, qf, qg, l8, l9, dC, qh int32
	var dD, ma, mb, mc, cP, h5, qi, md, me, mf, qj, h6, h7, dE, h8, fh int32
	var h9, ia, ib, mg, mh, mi, ic, mj, id, mk, ie, ml, mm, mn, mo, cm int32
	var ig, mp, ih, ii, ij, fi, fj, fk, fl, ik, il, im, in, io, ip, qk int32
	var dF, ql, iq, ir, dG, mq, mr, ms, dH, mt, mu, mv, cQ, is, it, qm int32
	var cR, fm, mw, mx, qn, iu, iv, my, mz, mA, mB, qo, qp, mC, fn, fo int32
	var fp, fq, fr, fs, ft, fu, b3, mD, cS, fv, dI, cn, iw, fw, fx, mE int32
	var fy, fz, cT, fA, mF, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, qq, fO, fP, ix, cU, qr, qs, iy, iz, mG, qt, qu, mH, iA int32
	var mI, iB, qv, mJ, r, n, e, l, U, o, s, f, a2, a3, aV, c int32
	var aj, aU, z, A, B, C, D, E, p, i, a4, q, F, G, H, I int32
	var J, K, L, N, t, u, v, w, qw, fQ, mK, fR, iC, aZ, qx, mL int32
	var dJ, cV, qy, qz, qA, mM, qB, fS, fT, qC, qD, qE, aW, qF, qG, qH int32
	var aX, fU, qI, mN, qJ, fV, bc, qK, qL, qM, fW, qN, qO, mO, qP, fX int32
	var fY, qQ, qR, mP, qS, qT, qU, mQ, mR, iD, qV, fZ, qW, qX, f0, co int32
	var qY, qZ, q0, f1, q1, q2, q3, f2, q4, q5, q6, f3, q7, mS, mT, f4 int32
	var cp, cq, q8, q9, cW, ra, rb, rc, f5, rd, mU, mV, iE, dK, dL, dM int32
	var re, rf, rg, rh, f6, dN, ri, rj, rk, f7, rl, mW, mX, cr, bd, bC int32
	var be, bf, rm, mY, cX, bn, rn, mZ, ro, m0, rp, f8, f9, ga, rq, rr int32
	var rs, gb, rt, a1, a0, m1, ru, m2, cY, bg, rv, rw, rx, dO, ry, rz int32
	var rA, gc, rB, bG, bH, rC, iF, gd, dP, rD, rE, ge, rF, m3, rG, rH int32
	var rI, rJ, rK, cZ, rL, rM, rN, rO, rP, rQ, gf, bI, dQ, bJ, c0, m4 int32
	var rR, rS, rT, rU, rV, rW, rX, iG, rY, rZ, iH, r0, m5, r1, r2, a5 int32
	var r3, iI, r4, m6, r5, m7, m8, r6, iJ, iK, r7, r8, m9, r9, dR, sa int32
	var na, iL, sb, nb, nc, nd, ne, sc, sd, se, sf, sg, sh, c1, si, sj int32
	var sk, c2, sl, b4, sm, sn, nf, so, ng, dS, dT, sp, sq, sr, gg, ss int32
	var dU, nh, iM, dV, st, su, ni, sv, gh, gi, sw, sx, sy, iN, sz, bK int32
	var bL, bM, bN, bO, b5, bo, sA, dW, nj, nk, nl, nm, gj, dX, gk, gl int32
	var gm, gn, gp, sB, c3, c4, b6, c5, c6, gq, gr, gs, c7, c8, sC, iO int32
	var gt, sD, iP, iQ, gu, iR, iS, iT, sE, sF, sG, iU, sH, x, y, sI int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, sJ, sK, sL, sM, sN, sO, j, sP, sQ, sR int32
	O = 0
	nn = m.G1
	if nn == 2 {
		goto o
	}
	aY = l0
	dY = l1
	bP = l2
	bQ = l3
	gv = l4
	gw = l5
	gx = l6
	gy = l7
	iV = O
	iW = O
	c9 = O
	iX = O
	gz = O
	da = O
	gA = O
	gB = O
	gC = O
	gD = O
	gE = O
	iY = O
	gF = O
	iZ = O
	gG = O
	gH = O
	gI = O
	gJ = O
	gK = O
	gL = O
	gM = O
	gN = O
	gO = O
	gP = O
	gQ = O
	gR = O
	gS = O
p:
	n1 = m.G1
	if n1 == 2 {
		goto q
	}
	gT = O
r:
	n8 = m.G1
	if n8 == 0 {
		goto s
	}
	bR = iV
	gU = iX
	db = iY
	dc = iZ
t:
	oa = m.G1
	if oa == 0 {
		goto u
	}
	dZ = iW
	cs = gU
v:
	ob = m.G1
	if ob == 0 {
		goto w
	}
	i3 = bR
	i4 = dZ
	i5 = cs
	dd = gz
	d0 = da
x:
	i6 = i3
	i7 = i4
	i8 = c9
	cu = i5
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oe = m.G1
	if oe == 0 {
		goto z
	}
	d1 = i6
	de = i7
	df = i8
A:
	if uint32(cu) < uint32(bP) {
		goto B
	}
	ja = 0
C:
	og = m.G1
	if og|de == 0 {
		gX = ja
		goto D
	}
	oh = m.G1
	jb = 0
	if base.B2i32(oh == jb)|base.B2i32(gT == jb) != 0 {
		goto E
	}
	jc = d1
F:
	gX = jc
D:
	ok = m.G1
	if ok == 0 {
		goto G
	}
	je = gX
	jf = cu
H:
	d3 = je
	d4 = de
	d5 = df
	d6 = jf
	d7 = dd
	d8 = d0
g:
	ol = m.G1
	if ol == 0 {
		goto I
	}
	jg = gF
	jh = gG
	ji = gJ
	jj = gK
	jk = gL
	jl = gM
	jm = gN
	jn = gO
	jo = gP
	jp = gQ
	jq = gR
	jr = gS
J:
	X = aY
	Y = dY
	g = bP
	Z = bQ
	k = gv
	aa = gw
	ab = gx
	ac = gy
	gY = d3
	bp = d4
	bq = d5
	ba = d6
	br = d7
	bs = d8
	bt = gA
	ad = gT
	bh = gB
	bu = gC
	bv = gD
	bw = gE
	d = db
	ae = jg
	bi = dc
	P = jh
	a6 = gH
	a7 = gI
	Q = ji
	R = jj
	S = jk
	V = jl
	T = jm
	W = jn
	af = jo
	ag = jp
	ah = jq
	ai = jr
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = m.G1
	if om == 0 {
		goto K
	}
	bx = gY
L:
	oo = m.G1
	if oo == 0 {
		goto M
	}
	bS = bx
	cv = bp
	b7 = bq
	jv = br
	b8 = bs
	cw = bt
	cx = bu
	b9 = bv
	cy = bw
	cz = bi
N:
	bj = ba
	jw = jv
	jx = bh
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oq = m.G1
	if oq == 0 {
		goto P
	}
	ee = jw
	ef = jx
Q:
	ox = m.G1
	if ox|ef == 0 {
		goto R
	}
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(ad == 1) != 0 {
		goto S
	}
	jE = ee
T:
	jF = ef
	eg = jE
U:
	oC = m.G1
	if oC == 0 {
		goto V
	}
	jH = bj
	jI = jF
W:
	oD = m.G1
	if oD == 0 {
		x = d
		y = cz
		goto a
	}
	jJ = bS
	jK = cv
	jL = b7
	bT = jH
	jM = eg
	jN = b8
	jO = cw
	jP = jI
	jQ = cx
	jR = b9
	jS = cy
	jT = cz
X:
	oE = m.G1
	if oE == 0 {
		goto Y
	}
	jX = jJ
	by = jK
	jY = jL
	bk = jN
	jZ = jO
	bU = jP
	bz = jR
	ca = jS
	cb = jT
Z:
	j0 = jX
	j1 = jY
	g8 = jM
	bb = jZ
	g9 = jQ
	ha = a6
	hb = a7
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oJ = m.G1
	if oJ == 0 {
		goto ab
	}
	j3 = j0
	j4 = j1
ac:
	cA = j3
	j5 = j4
	hc = g8
	j6 = g9
	ej = ha
	ek = hb
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oK = m.G1
	if oK == 0 {
		goto ae
	}
	el = j5
	dg = j6
af:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(ad == 2) != 0 {
		goto ag
	}
	cB = hc
ah:
	oP = m.G1
	if oP != 0 {
		goto ai
	}
	em = base.B2i32(cB <= 0)
aj:
	oQ = m.G1
	if oQ == 0 {
		goto ak
	}
	eo = cA
	ep = em
	eq = cB
	er = dg
	es = ej
	et = ek
al:
	oS = m.G1
	if oS|ep == 0 {
		goto am
	}
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(ad == 3) != 0 {
		goto an
	}
	kc = eo
ao:
	hj = ep
	hk = kc
ap:
	oX = m.G1
	if oX == 0 {
		goto aq
	}
	cc = hk
	hm = hj
	dh = eq
	di = er
	dj = es
	dk = et
l:
	oZ = m.G1
	if oZ == 0 {
		goto ar
	}
	hn = hm
as:
	o0 = m.G1
	if o0 == 0 {
		goto at
	}
	ke = cc
	kf = by
	kg = hn
	ho = bT
	eu = dh
	ev = bk
	ew = bb
	ex = bU
	ey = di
	ez = bz
	eA = ca
	kh = cb
	eB = dj
	eC = dk
au:
	o1 = m.G1
	if o1 == 0 {
		goto av
	}
	cd = ke
	dl = kh
aw:
	kj = kf
	hp = kg
	bD = ho
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = m.G1
	if o3 == 0 {
		goto ay
	}
	eD = kj
	eE = hp
az:
	o6 = m.G1
	if o6|eD == 0 {
		goto aA
	}
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(ad == 4) != 0 {
		goto aB
	}
	kn = eE
aC:
	ko = eD
	eF = kn
aD:
	pb = m.G1
	if pb == 0 {
		goto aE
	}
	kq = ko
	kr = bD
aF:
	pc = m.G1
	if pc == 0 {
		x = d
		y = dl
		goto a
	}
	ks = cd
	kt = kq
	ku = eF
	bV = kr
	kv = eu
	kw = ev
	kx = ew
	ky = ex
	kz = ey
	kA = ez
	kB = eA
	kC = dl
	kD = eB
	kE = eC
aG:
	pd = m.G1
	if pd == 0 {
		goto aH
	}
	kH = ks
	kI = kt
	bl = kv
	a8 = kx
	bA = kz
	ce = kA
	bW = kC
	bE = kD
	cf = kE
aI:
	kJ = kH
	a9 = kI
	hs = ku
	ht = kw
	hu = ky
	hv = kB
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = m.G1
	if pi == 0 {
		goto aK
	}
	kK = kJ
	bX = hv
aL:
	cC = kK
	kL = hs
	hw = ht
	kM = hu
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = m.G1
	if pk == 0 {
		goto aN
	}
	eI = kL
	dm = kM
aO:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(ad == 5) != 0 {
		goto aP
	}
	cD = hw
aQ:
	pp = m.G1
	if pp != 0 {
		goto aR
	}
	eJ = base.B2i32(cD <= 0)
aS:
	pq = m.G1
	if pq == 0 {
		goto aT
	}
	kP = cC
	kQ = eJ
	cE = cD
	kR = dm
aU:
	cg = kP
	kS = kQ
	kT = kR
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = m.G1
	if pv == 0 {
		goto aW
	}
	eL = kS
	eM = kT
aX:
	px = m.G1
	if px|eM == 0 {
		goto aY
	}
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(ad == 6) != 0 {
		goto aZ
	}
	kW = eL
a0:
	eN = eM
	hB = kW
a1:
	pC = m.G1
	if pC == 0 {
		goto a2
	}
	do = cg
	hC = hB
a3:
	pD = m.G1
	if pD == 0 {
		goto a4
	}
	ch = do
	hD = hC
	dp = cE
	dq = eN
m:
	pF = m.G1
	if pF == 0 {
		goto a5
	}
	hE = hD
a6:
	pG = m.G1
	if pG == 0 {
		goto a7
	}
	k1 = ch
	k2 = a9
	k3 = hE
	hF = bV
	k4 = bl
	k5 = dp
	k6 = a8
	k7 = dq
	k8 = bA
	k9 = ce
	la = bX
	lb = bW
	lc = bE
	ld = cf
a8:
	pH = m.G1
	if pH == 0 {
		goto a9
	}
	lg = k1
	lh = k2
	li = k3
	lj = hF
	ci = k5
	bY = k7
	cF = k8
	bF = la
	cj = lb
	bZ = lc
	cG = ld
ba:
	lk = lg
	b0 = lh
	hJ = li
	ll = lj
	hK = k4
	hL = k6
	hM = k9
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pM = m.G1
	if pM == 0 {
		goto bc
	}
	lm = lk
	eQ = ll
	b1 = hL
bd:
	cH = lm
	ln = hJ
	hO = hK
	lo = hM
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = m.G1
	if pO == 0 {
		goto bf
	}
	eR = ln
	dr = lo
bg:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(ad == 7) != 0 {
		goto bh
	}
	cI = hO
bi:
	pT = m.G1
	if pT == 0 {
		goto bj
	}
	hV = cH
	hW = eR
	hX = cI
	hY = dr
bk:
	pW = m.G1
	if pW == 0 {
		goto bl
	}
	lr = b0
	ls = eQ
bm:
	pZ = m.G1
	if pZ == 0 {
		x = d
		y = cj
		goto a
	}
	eV = X
	eW = Y
	cJ = g
	eX = Z
	cK = k
	eY = aa
	eZ = ab
	e0 = ac
	lt = hV
	lu = lr
	lv = hW
	e1 = ls
	lw = hX
	lx = ci
	ly = b1
	e2 = ad
	lz = bY
	lA = cF
	lB = hY
	lC = bF
	b2 = d
	e3 = ae
	lD = cj
	dt = P
	lE = bZ
	lF = cG
	du = Q
	dv = R
	dw = S
	dx = V
	e4 = T
	e5 = W
	e6 = af
	e7 = ag
	e8 = ah
	e9 = ai
bn:
	p0 = m.G1
	if p0 == 0 {
		goto bo
	}
	lH = lt
	lI = lu
	ck = lv
	bm = lw
	dy = lz
	dz = lB
	cL = lC
	cM = lD
	dA = lE
	dB = lF
bp:
	lJ = lH
	lK = lI
	bB = e1
	h2 = lx
	h3 = ly
	lL = lA
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p4 = m.G1
	if p4 == 0 {
		goto br
	}
	lT = lJ
	lU = lK
	lV = h2
	cO = h3
	fe = lL
bs:
	cl = lT
	lW = lU
	lX = lV
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qa = m.G1
	if qa == 0 {
		goto bu
	}
	ff = lW
	fg = lX
bv:
	qc = m.G1
	if qc|ff == 0 {
		goto bw
	}
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(e2 == 8) != 0 {
		goto bx
	}
	l8 = fg
by:
	l9 = ff
	dC = l8
bz:
	qh = m.G1
	if qh == 0 {
		goto bA
	}
	cP = cl
	h5 = l9
bB:
	qi = m.G1
	if qi == 0 {
		goto bC
	}
	me = cP
	mf = bB
bD:
	qj = m.G1
	if qj == 0 {
		x = b2
		y = cM
		goto a
	}
	h6 = eV
	h7 = eW
	dE = cJ
	h8 = eX
	fh = cK
	h9 = eY
	ia = eZ
	ib = e0
	mg = me
	mh = h5
	mi = ck
	ic = mf
	mj = bm
	id = dC
	mk = cO
	ie = e2
	ml = dy
	mm = fe
	mn = dz
	mo = cL
	cm = b2
	ig = e3
	mp = cM
	ih = dt
	ii = dA
	ij = dB
	fi = du
	fj = dv
	fk = dw
	fl = dx
	ik = e4
	il = e5
	im = e6
	in = e7
	io = e8
	ip = e9
bE:
	qk = m.G1
	if qk == 0 {
		goto bF
	}
	fn = h6
	fo = h7
	fp = dE
	fq = h8
	fr = fh
	fs = h9
	ft = ia
	fu = ib
	b3 = mg
	mD = mh
	cS = mi
	fv = ic
	dI = mj
	cn = id
	iw = mk
	fw = ie
	fx = ml
	mE = mm
	fy = mn
	fz = mo
	cT = cm
	fA = ig
	mF = mp
	fB = ih
	fC = ii
	fD = ij
	fE = fi
	fF = fj
	fG = fk
	fH = fl
	fI = ik
	fJ = il
	fK = im
	fL = in
	fM = io
	fN = ip
bG:
	qq = m.G1
	if qq == 0 {
		goto bH
	}
	r = fn
	n = fo
	e = fp
	l = fq
	U = fr
	o = fs
	s = ft
	f = fu
	a2 = b3
	a3 = mD
	aV = cS
	c = fv
	aj = dI
	aU = cn
	z = iw
	A = fw
	B = fx
	C = mE
	D = fy
	E = fz
	p = cT
	i = fA
	a4 = mF
	q = fB
	F = fC
	G = fD
	H = fE
	I = fF
	J = fG
	K = fH
	L = fI
	N = fJ
	t = fK
	u = fL
	v = fM
	w = fN
c:
	qw = m.G1
	if qw == 0 {
		goto bI
	}
	fR = a2
	iC = a3
	aZ = a4
bJ:
	qx = m.G1
	if qx == 0 {
		goto bK
	}
	dJ = fR
	cV = iC
bL:
	qy = m.G1
	if qy == 0 {
		goto bM
	}
	fS = dJ
	fT = cV
bN:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(A == 9) != 0 {
		goto bO
	}
	aW = aV
bP:
	qF = m.G1
	if qF == 0 {
		goto bQ
	}
	aX = fS
	fU = fT
bR:
	qI = m.G1
	if qI == 0 {
		goto bS
	}
	fV = fU
	bc = aU
bT:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(A == 10) != 0 {
		goto bU
	}
	fW = fV
bV:
	qN = m.G1
	if qN == 0 {
		goto bW
	}
	fX = fW
	fY = aj
bX:
	qQ = m.G1
	if qQ|fX == 0 {
		goto bY
	}
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(A == 11) != 0 {
		goto bZ
	}
	mQ = fY
b0:
	mR = fX
	iD = mQ
b1:
	qV = m.G1
	if qV == 0 {
		goto b2
	}
	f0 = mR
	co = iD
b3:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(A == 12) != 0 {
		goto b4
	}
	f1 = f0
b5:
	q1 = m.G1
	if q1 == 0 {
		goto b6
	}
	f2 = f1
b7:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(A == 13) != 0 {
		goto b8
	}
	f3 = f2
b9:
	q7 = m.G1
	if q7 == 0 {
		goto ca
	}
	mT = f3
cb:
	f4 = mT
	cp = co
	cq = bc
h:
	q8 = m.G1
	if q8 == 0 {
		goto cc
	}
	cW = f4
cd:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(A == 14) != 0 {
		goto ce
	}
	f5 = aX
cf:
	rd = m.G1
	if rd == 0 {
		goto cg
	}
	mV = f5
	iE = cW
	dK = aW
	dL = cp
	dM = cq
ch:
	re = m.G1
	if re == 0 {
		goto ci
	}
	f6 = mV
	dN = iE
cj:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(A == 15) != 0 {
		goto ck
	}
	f7 = f6
cl:
	rl = m.G1
	if rl == 0 {
		goto cm
	}
	mX = f7
cn:
	cr = mX
	bd = dN
	bC = dK
	be = dL
	bf = dM
e:
	rm = m.G1
	if rm == 0 {
		goto co
	}
	cX = U
	bn = cr
cp:
	rn = m.G1
	if rn == 0 {
		goto cq
	}
	f8 = r
	f9 = n
	ga = cX
cr:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(A == 16) != 0 {
		goto cs
	}
	gb = f8
ct:
	rt = m.G1
	if rt == 0 {
		goto cu
	}
	a1 = gb
	a0 = f9
	m1 = ga
cv:
	ru = m.G1
	if ru == 0 {
		goto cw
	}
	cY = m1
	bg = bC
cx:
	rv = m.G1
	if rv == 0 {
		goto cy
	}
	dO = l
cz:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(A == 17) != 0 {
		goto cA
	}
	gc = e
cB:
	rB = m.G1
	if rB == 0 {
		goto cC
	}
	bG = gc
	bH = dO
cD:
	rC = m.G1
	if rC == 0 {
		goto cE
	}
	gd = cY
	dP = bn
cF:
	rD = m.G1
	if rD == 0 {
		goto cG
	}
	ge = gd
cH:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(A == 18) != 0 {
		goto cI
	}
	b4 = dP
cJ:
	sm = m.G1
	if sm == 0 {
		goto cK
	}
	dS = bH
	dT = ge
cL:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(A == 19) != 0 {
		goto cM
	}
	gg = bG
cN:
	ss = m.G1
	if ss == 0 {
		goto cO
	}
	dU = gg
	nh = dS
	iM = dT
	dV = b4
cP:
	st = m.G1
	if st == 0 {
		goto cQ
	}
	gh = nh
	gi = iM
cR:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(A == 20) != 0 {
		goto cS
	}
	iN = dU
cT:
	sz = m.G1
	if sz == 0 {
		goto cU
	}
cV:
	bK = a1
	bL = a0
	bM = iN
	bN = gh
	bO = gi
	b5 = dV
	bo = bg
d:
	sA = m.G1
	if sA == 0 {
		goto cW
	}
	nk = bK
	nl = bL
	nm = b5
cX:
	gj = nk
	dX = nl
	gk = bM
	gl = bN
	gm = bO
	gn = nm
	gp = bo
i:
	sB = m.G1
	if sB == 0 {
		goto cY
	}
	c3 = gj
	c4 = dX
	b6 = gk
	c5 = gl
	c6 = gm
	gq = gn
	gr = bd
	gs = gp
	c7 = be
	c8 = bf
j:
	sC = m.G1
	if sC == 0 {
		goto cZ
	}
	gu = gq
	iR = gr
	iS = gs
	iT = i
c0:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(A == 21) != 0 {
		goto c1
	}
	iU = gu
c2:
	sH = m.G1
	if sH == 0 {
		goto c3
	}
	x = p
	y = aZ
a:
	sI = m.G1
	if sI == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 140
	nr = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(nr)))
	ns = *(*int32)(unsafe.Add(a, uint32(h)))
	nt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	nv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	nw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	nx = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ny = *(*int32)(unsafe.Add(a, uint32(h)+28))
	nz = *(*int32)(unsafe.Add(a, uint32(h)+32))
	nA = *(*int32)(unsafe.Add(a, uint32(h)+36))
	nB = *(*int32)(unsafe.Add(a, uint32(h)+40))
	nC = *(*int32)(unsafe.Add(a, uint32(h)+44))
	nD = *(*int32)(unsafe.Add(a, uint32(h)+48))
	nE = *(*int32)(unsafe.Add(a, uint32(h)+52))
	nF = *(*int32)(unsafe.Add(a, uint32(h)+56))
	nG = *(*int32)(unsafe.Add(a, uint32(h)+60))
	nH = *(*int32)(unsafe.Add(a, uint32(h)+64))
	nI = *(*int32)(unsafe.Add(a, uint32(h)+68))
	nJ = *(*int32)(unsafe.Add(a, uint32(h)+72))
	nK = *(*int32)(unsafe.Add(a, uint32(h)+76))
	nL = *(*int32)(unsafe.Add(a, uint32(h)+80))
	nM = *(*int32)(unsafe.Add(a, uint32(h)+84))
	nN = *(*int32)(unsafe.Add(a, uint32(h)+88))
	nO = *(*int32)(unsafe.Add(a, uint32(h)+92))
	nP = *(*int32)(unsafe.Add(a, uint32(h)+96))
	nQ = *(*int32)(unsafe.Add(a, uint32(h)+100))
	nR = *(*int32)(unsafe.Add(a, uint32(h)+104))
	nS = *(*int32)(unsafe.Add(a, uint32(h)+108))
	nT = *(*int32)(unsafe.Add(a, uint32(h)+112))
	nU = *(*int32)(unsafe.Add(a, uint32(h)+116))
	nV = *(*int32)(unsafe.Add(a, uint32(h)+120))
	nW = *(*int32)(unsafe.Add(a, uint32(h)+124))
	nX = *(*int32)(unsafe.Add(a, uint32(h)+128))
	nY = *(*int32)(unsafe.Add(a, uint32(h)+132))
	nZ = *(*int32)(unsafe.Add(a, uint32(h)+136))
	n0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = ns
	dY = n0
	bP = nt
	bQ = nu
	gv = nv
	gw = nw
	gx = nx
	gy = ny
	iV = nz
	iW = nA
	c9 = nB
	iX = nC
	gz = nD
	da = nE
	gA = nF
	gB = nG
	gC = nH
	gD = nI
	gE = nJ
	iY = nK
	gF = nL
	iZ = nM
	gG = nN
	gH = nO
	gI = nP
	gJ = nQ
	gK = nR
	gL = nS
	gM = nT
	gN = nU
	gO = nV
	gP = nW
	gQ = nX
	gR = nY
	gS = nZ
	goto p
b:
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = aT
	sL = m.G2
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN + 4
	sO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = az
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = aI
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = aJ
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+132)) = aR
	*(*int32)(unsafe.Add(a, uint32(j)+136)) = aS
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 140
	m.StepsLeft = b
	return 0
q:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	gT = n7
	goto r
s:
	n9 = m.G0
	i0 = n9 - 32
	m.G0 = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aY+372)))
	bR = i1
	gU = base.B2i32(uint32(bP-dY) < uint32(i1))
	db = i0
	dc = 0
	goto t
u:
	if gU != 0 {
		x = db
		y = dc
		goto a
	}
	dZ = base.B2i32(bR == 0)
	cs = bQ
	goto v
w:
	if dZ != 0 {
		d3 = bR
		d4 = dZ
		d5 = c9
		d6 = cs
		d7 = gz
		d8 = da
		goto g
	}
	gV = base.B2i32(uint32(bP-cs) <= uint32(bR))
	if uint32(bP-cs) <= uint32(bR) {
		x = db
		y = dc
		goto a
	}
	ct = bR + cs
	oc = *(*int32)(unsafe.Add(a, uint32(aY+60)))
	od = *(*int32)(unsafe.Add(a, uint32(oc+8)))
	if od == 1 {
		goto c5
	}
	i2 = base.B2i32(uint32(ct) <= uint32(bQ))
	if uint32(ct) <= uint32(bQ) {
		d3 = i2
		d4 = gV
		d5 = c9
		d6 = bQ
		d7 = ct
		d8 = da
		goto g
	}
	i3 = i2
	i4 = gV
	i5 = bQ
	dd = ct
	d0 = aY + 60
	goto x
c5:
	d3 = bR
	d4 = gV
	d5 = c9
	d6 = ct
	d7 = ct
	d8 = da
	goto g
z:
	gW = *(*int32)(unsafe.Add(a, uint32(d0)))
	i9 = *(*int32)(unsafe.Add(a, uint32(gW+8)))
	of = *(*int32)(unsafe.Add(a, uint32(gW+12)))
	d1 = gW
	de = base.B2i32(i9 != of)
	df = i9
	goto A
B:
	ja = df
	goto C
E:
	m.StepsLeft = b - 1
	oi = Fn3529(m, cu, bP, d1)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		ak = aY
		al = dY
		am = bP
		an = bQ
		ao = gv
		ap = gw
		aq = gx
		ar = gy
		as = d1
		at = de
		au = df
		av = cu
		aw = dd
		ax = d0
		ay = gA
		az = gB
		aA = gC
		aB = gD
		aC = gE
		aD = db
		aE = gF
		aF = dc
		aG = gG
		aH = gH
		aI = gI
		aJ = gJ
		aK = gK
		aL = gL
		aM = gM
		aN = gN
		aO = gO
		aP = gP
		aQ = gQ
		aR = gR
		aS = gS
		aT = 0
		goto b
	}
	jc = oi
	goto F
G:
	d2 = gX + cu
	jd = base.B2i32(uint32(d2) < uint32(dd))
	if uint32(d2) < uint32(dd) {
		i6 = jd
		i7 = de
		i8 = df
		cu = d2
		goto y
	}
	je = jd
	jf = d2
	goto H
I:
	jg = 0
	jh = aY + 60
	ji = aY + 100
	jj = aY + 104
	jk = aY + 108
	jl = aY + 364
	jm = aY + 72
	jn = aY + 76
	jo = aY + 372
	jp = aY + 96
	jq = aY + 52
	jr = aY + 54
	goto J
K:
	on = *(*int32)(unsafe.Add(a, uint32(W)))
	bx = on - 1
	goto L
M:
	switch bx {
	case 0:
	case 1:
		h6 = X
		h7 = Y
		dE = g
		h8 = Z
		fh = k
		h9 = aa
		ia = ab
		ib = ac
		mg = bx
		mh = bp
		mi = bq
		ic = ba
		mj = br
		id = bs
		mk = bt
		ie = ad
		ml = bh
		mm = bu
		mn = bv
		mo = bw
		cm = d
		ig = ae
		mp = bi
		ih = P
		ii = a6
		ij = a7
		fi = Q
		fj = R
		fk = S
		fl = V
		ik = T
		il = W
		im = af
		in = ag
		io = ah
		ip = ai
		goto bE
	case 2:
		eV = X
		eW = Y
		cJ = g
		eX = Z
		cK = k
		eY = aa
		eZ = ab
		e0 = ac
		lt = bx
		lu = bp
		lv = bq
		e1 = ba
		lw = br
		lx = bs
		ly = bt
		e2 = ad
		lz = bh
		lA = bu
		lB = bv
		lC = bw
		b2 = d
		e3 = ae
		lD = bi
		dt = P
		lE = a6
		lF = a7
		du = Q
		dv = R
		dw = S
		dx = V
		e4 = T
		e5 = W
		e6 = af
		e7 = ag
		e8 = ah
		e9 = ai
		goto bn
	case 3:
		jJ = bx
		jK = bp
		jL = bq
		bT = ba
		jM = br
		jN = bs
		jO = bt
		jP = bh
		jQ = bu
		jR = bv
		jS = bw
		jT = bi
		goto X
	case 4:
		ke = bx
		kf = bp
		kg = bq
		ho = ba
		eu = br
		ev = bs
		ew = bt
		ex = bh
		ey = bu
		ez = bv
		eA = bw
		kh = bi
		eB = a6
		eC = a7
		goto au
	case 5:
		k1 = bx
		k2 = bp
		k3 = bq
		hF = ba
		k4 = br
		k5 = bs
		k6 = bt
		k7 = bh
		k8 = bu
		k9 = bv
		la = bw
		lb = bi
		lc = a6
		ld = a7
		goto a8
	case 6:
		ks = bx
		kt = bp
		ku = bq
		bV = ba
		kv = br
		kw = bs
		kx = bt
		ky = bh
		kz = bu
		kA = bv
		kB = bw
		kC = bi
		kD = a6
		kE = a7
		goto aG
	default:
		r = X
		n = Y
		e = g
		l = Z
		U = k
		o = aa
		s = ab
		f = ac
		a2 = bx
		a3 = bp
		aV = bq
		c = ba
		aj = br
		aU = bs
		z = bt
		A = ad
		B = bh
		C = bu
		D = bv
		E = bw
		p = d
		i = ae
		a4 = bi
		q = P
		F = a6
		G = a7
		H = Q
		I = R
		J = S
		K = V
		L = T
		N = W
		t = af
		u = ag
		v = ah
		w = ai
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	d9 = gZ + 1
	ea = *(*int32)(unsafe.Add(a, uint32(R)))
	js = d9 - ea + g
	if uint32(k) < uint32(js) {
		goto c6
	}
	eb = js
c7:
	ec = *(*int32)(unsafe.Add(a, uint32(P)))
	g0 = ec + 8
	ed = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = ec + 12
	jt = *(*int32)(unsafe.Add(a, uint32(g1)))
	op = base.B2i32(ed == jt)
	if ed == jt {
		fn = X
		fo = Y
		fp = g
		fq = Z
		fr = k
		fs = aa
		ft = ab
		fu = ac
		b3 = d9
		mD = g0
		cS = eb
		fv = ba
		dI = ed
		cn = ea
		iw = gZ
		fw = ad
		fx = bh
		mE = ec
		fy = op
		fz = g1
		cT = d
		fA = ae
		mF = bi
		fB = P
		fC = a6
		fD = a7
		fE = Q
		fF = R
		fG = S
		fH = V
		fI = T
		fJ = W
		fK = af
		fL = ag
		fM = ah
		fN = ai
		goto bG
	}
	ju = 0
	if uint32(eb) <= uint32(ba) {
		x = d
		y = ju
		goto a
	}
	bS = d9
	cv = g0
	b7 = eb
	jv = ed
	b8 = ea
	cw = gZ
	cx = ec
	b9 = ea - d9
	cy = g1
	cz = ju
	goto N
c6:
	eb = k
	goto c7
P:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if g2 == or {
		goto c8
	}
c9:
	jB = *(*int32)(unsafe.Add(a, uint32(cv)))
	ow = *(*int32)(unsafe.Add(a, uint32(cy)))
	ee = jB
	ef = base.B2i32(jB != ow)
	goto Q
c8:
	os = base.B2i32(bS == b8)
	if bS == b8 {
		r = X
		n = Y
		e = g
		l = Z
		U = k
		o = aa
		s = ab
		f = ac
		a2 = bS
		a3 = cv
		aV = b7
		c = bj
		aj = g2
		aU = b8
		z = cw
		A = ad
		B = os
		C = cx
		D = b9
		E = cy
		p = d
		i = ae
		a4 = cz
		q = P
		F = a6
		G = a7
		H = Q
		I = R
		J = S
		K = V
		L = T
		N = W
		t = af
		u = ag
		v = ah
		w = ai
		goto c
	}
	if b9 != 0 {
		goto da
	}
db:
	g6 = 0
dc:
	ov = base.B2i32(g6 == 0)
	if g6 == 0 {
		r = X
		n = Y
		e = g
		l = Z
		U = k
		o = aa
		s = ab
		f = ac
		a2 = bS
		a3 = cv
		aV = b7
		c = bj
		aj = g2
		aU = b8
		z = cw
		A = ad
		B = ov
		C = cx
		D = b9
		E = cy
		p = d
		i = ae
		a4 = cz
		q = P
		F = a6
		G = a7
		H = Q
		I = R
		J = S
		K = V
		L = T
		N = W
		t = af
		u = ag
		v = ah
		w = ai
		goto c
	}
	goto c9
da:
	g3 = bS
	g4 = bj + 1
	jy = b9
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	jz = ot - ou
	if jz != 0 {
		g6 = jz
		goto dc
	}
	g5 = 1
	jA = jy - g5
	if jA != 0 {
		g3 = g3 + g5
		g4 = g4 + g5
		jy = jA
		goto dd
	}
	goto db
R:
	oy = base.B2i32(uint32(bj) < uint32(g))
	if uint32(bj) < uint32(g) {
		goto de
	}
	jC = 0
df:
	jF = oy
	eg = jC
	goto U
de:
	jC = ee
	goto df
S:
	m.StepsLeft = b - 1
	oA = Fn3529(m, bj, g, cx)
	a = m.M
	b = m.StepsLeft
	jD = 1
	oB = m.G1
	if oB == jD {
		ak = X
		al = Y
		am = g
		an = Z
		ao = k
		ap = aa
		aq = ab
		ar = ac
		as = bS
		at = cv
		au = b7
		av = bj
		aw = ee
		ax = b8
		ay = cw
		az = ef
		aA = cx
		aB = b9
		aC = cy
		aD = d
		aE = ae
		aF = cz
		aG = P
		aH = a6
		aI = a7
		aJ = Q
		aK = R
		aL = S
		aM = V
		aN = T
		aO = W
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		aT = jD
		goto b
	}
	jE = oA
	goto T
V:
	eh = bj + eg
	jG = base.B2i32(uint32(eh) < uint32(b7))
	if uint32(eh) < uint32(b7) {
		bj = eh
		jw = eg
		jx = jG
		goto O
	}
	jH = eh
	jI = jG
	goto W
Y:
	jU = 0
	jV = *(*int32)(unsafe.Add(a, uint32(Q)))
	jW = *(*int32)(unsafe.Add(a, uint32(R)))
	g7 = jV - jW + g + 1
	oF = base.B2i32(uint32(k) < uint32(g7))
	if uint32(k) < uint32(g7) {
		goto dg
	}
	ei = g7
dh:
	oG = base.B2i32(uint32(ei) <= uint32(bT))
	if uint32(ei) <= uint32(bT) {
		x = d
		y = jU
		goto a
	}
	oH = *(*int32)(unsafe.Add(a, uint32(T)))
	oI = *(*int32)(unsafe.Add(a, uint32(P)))
	jX = oG
	by = jW
	jY = oF
	bk = oI
	jZ = bT
	bU = ei
	bz = jV
	ca = oH
	cb = jU
	goto Z
dg:
	ei = k
	goto dh
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bb
	j2 = base.B2i32(uint32(by) <= uint32(bz))
	if uint32(by) <= uint32(bz) {
		r = X
		n = Y
		e = g
		l = Z
		U = k
		o = aa
		s = ab
		f = ac
		a2 = bz
		a3 = by
		aV = j2
		c = bT
		aj = g8
		aU = bk
		z = bb
		A = ad
		B = bU
		C = g9
		D = bz
		E = ca
		p = d
		i = ae
		a4 = cb
		q = P
		F = ha
		G = hb
		H = Q
		I = R
		J = S
		K = V
		L = T
		N = W
		t = af
		u = ag
		v = ah
		w = ai
		goto c
	}
	j3 = bz
	j4 = j2
	goto ac
ae:
	oL = *(*int32)(unsafe.Add(a, uint32(bk+32)))
	el = d + 28
	dg = oL
	goto af
ag:
	m.StepsLeft = b - 1
	oN = m.T0[dg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ca, el, g, d, bk)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		ak = X
		al = Y
		am = g
		an = Z
		ao = k
		ap = aa
		aq = ab
		ar = ac
		as = cA
		at = by
		au = el
		av = bT
		aw = hc
		ax = bk
		ay = bb
		az = bU
		aA = dg
		aB = bz
		aC = ca
		aD = d
		aE = ae
		aF = cb
		aG = P
		aH = ej
		aI = ek
		aJ = Q
		aK = R
		aL = S
		aM = V
		aN = T
		aO = W
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		aT = 2
		goto b
	}
	cB = oN
	goto ah
ai:
	em = el
	goto aj
ak:
	if em != 0 {
		cc = cA
		hm = em
		dh = cB
		di = dg
		dj = ej
		dk = ek
		goto l
	}
	hd = cA + cB
	he = cA
	hf = d
	hg = cB
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	j8 = base.B2i32(en != j7)
	if en != j7 {
		goto dj
	}
	hh = 1
	j9 = hf + hh
	hi = hg - hh
	if hi != 0 {
		he = he + hh
		hf = j9
		hg = hi
		goto di
	}
	cc = hd
	hm = j9
	dh = hi
	di = hd
	dj = j8
	dk = en
	goto l
dj:
	ka = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	oR = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	eo = ka
	ep = base.B2i32(ka != oR)
	eq = hg
	er = hd
	es = j8
	et = en
	goto al
am:
	oT = base.B2i32(uint32(bb) < uint32(g))
	if uint32(bb) < uint32(g) {
		goto dk
	}
	kb = 0
dl:
	hj = oT
	hk = kb
	goto ap
dk:
	kb = eo
	goto dl
an:
	m.StepsLeft = b - 1
	oV = Fn3529(m, bb, g, bk)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		ak = X
		al = Y
		am = g
		an = Z
		ao = k
		ap = aa
		aq = ab
		ar = ac
		as = eo
		at = by
		au = ep
		av = bT
		aw = eq
		ax = bk
		ay = bb
		az = bU
		aA = er
		aB = bz
		aC = ca
		aD = d
		aE = ae
		aF = cb
		aG = P
		aH = es
		aI = et
		aJ = Q
		aK = R
		aL = S
		aM = V
		aN = T
		aO = W
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		aT = 3
		goto b
	}
	kc = oV
	goto ao
aq:
	hl = hk + bb
	oY = base.B2i32(uint32(hl) < uint32(bU))
	if uint32(hl) < uint32(bU) {
		j0 = oY
		j1 = hj
		g8 = eq
		bb = hl
		g9 = er
		ha = es
		hb = et
		goto aa
	}
	x = d
	y = cb
	goto a
ar:
	kd = base.B2i32(uint32(cc) < uint32(by))
	if uint32(cc) < uint32(by) {
		cA = cc
		j5 = kd
		hc = dh
		j6 = di
		ej = dj
		ek = dk
		goto ad
	}
	hn = kd
	goto as
at:
	r = X
	n = Y
	e = g
	l = Z
	U = k
	o = aa
	s = ab
	f = ac
	a2 = cc
	a3 = by
	aV = hn
	c = bb
	aj = dh
	aU = bk
	z = bb
	A = ad
	B = bU
	C = di
	D = bz
	E = ca
	p = d
	i = ae
	a4 = cb
	q = P
	F = dj
	G = dk
	H = Q
	I = R
	J = S
	K = V
	L = T
	N = W
	t = af
	u = ag
	v = ah
	w = ai
	goto c
av:
	ki = 0
	if uint32(k) <= uint32(ho) {
		x = d
		y = ki
		goto a
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(P)))
	cd = o2
	dl = ki
	goto aw
ay:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(S+o4))))
	if kk != 0 {
		r = X
		n = Y
		e = g
		l = Z
		U = k
		o = aa
		s = ab
		f = ac
		a2 = cd
		a3 = kk
		aV = hp
		c = bD
		aj = eu
		aU = ev
		z = ew
		A = ad
		B = ex
		C = ey
		D = ez
		E = eA
		p = d
		i = ae
		a4 = dl
		q = P
		F = eB
		G = eC
		H = Q
		I = R
		J = S
		K = V
		L = T
		N = W
		t = af
		u = ag
		v = ah
		w = ai
		goto c
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cd+8)))
	o5 = *(*int32)(unsafe.Add(a, uint32(cd+12)))
	eD = base.B2i32(kl != o5)
	eE = kl
	goto az
aA:
	o7 = base.B2i32(uint32(bD) < uint32(g))
	if uint32(bD) < uint32(g) {
		goto dm
	}
	km = 0
dn:
	ko = o7
	eF = km
	goto aD
dm:
	km = eE
	goto dn
aB:
	m.StepsLeft = b - 1
	o9 = Fn3529(m, bD, g, cd)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		ak = X
		al = Y
		am = g
		an = Z
		ao = k
		ap = aa
		aq = ab
		ar = ac
		as = cd
		at = eD
		au = eE
		av = bD
		aw = eu
		ax = ev
		ay = ew
		az = ex
		aA = ey
		aB = ez
		aC = eA
		aD = d
		aE = ae
		aF = dl
		aG = P
		aH = eB
		aI = eC
		aJ = Q
		aK = R
		aL = S
		aM = V
		aN = T
		aO = W
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		aT = 4
		goto b
	}
	kn = o9
	goto aC
aE:
	eG = eF + bD
	kp = base.B2i32(uint32(eG) < uint32(k))
	if uint32(eG) < uint32(k) {
		kj = kp
		hp = eF
		bD = eG
		goto ax
	}
	kq = kp
	kr = eG
	goto aF
aH:
	hq = 0
	pe = *(*int32)(unsafe.Add(a, uint32(V)))
	if pe != 0 {
		x = d
		y = hq
		goto a
	}
	kF = *(*int32)(unsafe.Add(a, uint32(R)))
	kG = *(*int32)(unsafe.Add(a, uint32(Q)))
	hr = kF + (kG ^ -1)
	if uint32(g) < uint32(k+hr) {
		goto do
	}
	eH = k
dp:
	pf = base.B2i32(uint32(eH) <= uint32(bV))
	if uint32(eH) <= uint32(bV) {
		x = d
		y = hq
		goto a
	}
	pg = *(*int32)(unsafe.Add(a, uint32(T)))
	ph = *(*int32)(unsafe.Add(a, uint32(P)))
	kH = pf
	kI = bV
	bl = ph
	a8 = eH
	bA = kF
	ce = pg
	bW = hq
	bE = kG
	cf = hr
	goto aI
do:
	eH = g - hr
	goto dp
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a9
	pj = base.B2i32(uint32(bA) <= uint32(bE))
	if uint32(bA) <= uint32(bE) {
		r = X
		n = Y
		e = g
		l = Z
		U = k
		o = aa
		s = ab
		f = ac
		a2 = pj
		a3 = a9
		aV = hs
		c = bV
		aj = bl
		aU = ht
		z = a8
		A = ad
		B = hu
		C = bA
		D = ce
		E = hv
		p = d
		i = ae
		a4 = bW
		q = P
		F = bE
		G = cf
		H = Q
		I = R
		J = S
		K = V
		L = T
		N = W
		t = af
		u = ag
		v = ah
		w = ai
		goto c
	}
	kK = bE
	bX = a9 + cf + 1
	goto aL
aN:
	pl = *(*int32)(unsafe.Add(a, uint32(bl+32)))
	eI = d + 28
	dm = pl
	goto aO
aP:
	m.StepsLeft = b - 1
	pn = m.T0[dm].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ce, eI, bX, d, bl)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == 1 {
		ak = X
		al = Y
		am = g
		an = Z
		ao = k
		ap = aa
		aq = ab
		ar = ac
		as = cC
		at = a9
		au = eI
		av = bV
		aw = bl
		ax = hw
		ay = a8
		az = dm
		aA = bA
		aB = ce
		aC = bX
		aD = d
		aE = ae
		aF = bW
		aG = P
		aH = bE
		aI = cf
		aJ = Q
		aK = R
		aL = S
		aM = V
		aN = T
		aO = W
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		aT = 5
		goto b
	}
	cD = pn
	goto aQ
aR:
	eJ = eI
	goto aS
aT:
	if eJ != 0 {
		ch = cC
		hD = eJ
		dp = cD
		dq = dm
		goto m
	}
	hx = cC + cD
	hy = cC
	eK = d
	kN = cD
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if pr != ps {
		goto dr
	}
	hz = 1
	kO = eK + hz
	hA = kN - hz
	if hA != 0 {
		hy = hy + hz
		eK = kO
		kN = hA
		goto dq
	}
	ch = hx
	hD = kO
	dp = hA
	dq = hx
	goto m
dr:
	if uint32(a8) <= uint32(a9+1) {
		x = d
		y = bW
		goto a
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(S+pt))))
	kP = a9
	kQ = eK
	cE = pu
	kR = hx
	goto aU
aW:
	kU = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	pw = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	eL = kU
	eM = base.B2i32(kU != pw)
	goto aX
aY:
	py = base.B2i32(uint32(cg) < uint32(a8))
	if uint32(cg) < uint32(a8) {
		goto ds
	}
	kV = 0
dt:
	eN = py
	hB = kV
	goto a1
ds:
	kV = eL
	goto dt
aZ:
	m.StepsLeft = b - 1
	pA = Fn3529(m, cg, a8, bl)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		ak = X
		al = Y
		am = g
		an = Z
		ao = k
		ap = aa
		aq = ab
		ar = ac
		as = cg
		at = a9
		au = eL
		av = bV
		aw = bl
		ax = cE
		ay = a8
		az = eM
		aA = bA
		aB = ce
		aC = bX
		aD = d
		aE = ae
		aF = bW
		aG = P
		aH = bE
		aI = cf
		aJ = Q
		aK = R
		aL = S
		aM = V
		aN = T
		aO = W
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		aT = 6
		goto b
	}
	kW = pA
	goto a0
a2:
	dn = cg + hB
	kX = base.B2i32(uint32(a8) <= uint32(dn))
	if kX == 0 {
		goto du
	}
	kZ = kX
dv:
	do = dn
	hC = kZ
	goto a3
du:
	kY = base.B2i32(dn-a9 < cE)
	if dn-a9 < cE {
		cg = dn
		kS = kY
		kT = eN
		goto aV
	}
	kZ = kY
	goto dv
a4:
	pE = base.B2i32(uint32(do) < uint32(a8))
	if uint32(do) < uint32(a8) {
		kJ = pE
		a9 = do
		hs = hC
		ht = cE
		hu = eN
		hv = bX
		goto aJ
	}
	x = d
	y = bW
	goto a
a5:
	k0 = base.B2i32(uint32(ch) < uint32(bA))
	if uint32(ch) < uint32(bA) {
		cC = ch
		kL = k0
		hw = dp
		kM = dq
		goto aM
	}
	hE = k0
	goto a6
a7:
	r = X
	n = Y
	e = g
	l = Z
	U = k
	o = aa
	s = ab
	f = ac
	a2 = ch
	a3 = a9
	aV = hE
	c = a9
	aj = bl
	aU = dp
	z = a8
	A = ad
	B = dq
	C = bA
	D = ce
	E = bX
	p = d
	i = ae
	a4 = bW
	q = P
	F = bE
	G = cf
	H = Q
	I = R
	J = S
	K = V
	L = T
	N = W
	t = af
	u = ag
	v = ah
	w = ai
	goto c
a9:
	hG = 0
	pI = *(*int32)(unsafe.Add(a, uint32(V)))
	if pI != 0 {
		x = d
		y = hG
		goto a
	}
	le = *(*int32)(unsafe.Add(a, uint32(R)))
	lf = *(*int32)(unsafe.Add(a, uint32(Q)))
	eO = le + (lf ^ -1)
	hH = hF + eO
	hI = k + eO
	if uint32(g) < uint32(hI) {
		goto dw
	}
	eP = hI
dx:
	pJ = base.B2i32(uint32(eP) <= uint32(hH))
	if uint32(eP) <= uint32(hH) {
		x = d
		y = hG
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(P)))
	pL = *(*int32)(unsafe.Add(a, uint32(T)))
	lg = eO
	lh = hH
	li = hI
	lj = pJ
	ci = pK
	bY = lf
	cF = pL
	bF = le
	cj = hG
	bZ = eP
	cG = 0 - eO
	goto ba
dw:
	eP = g
	goto dx
bc:
	hN = b0 + cG
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = hN
	pN = base.B2i32(uint32(bF) <= uint32(bY))
	if uint32(bF) <= uint32(bY) {
		r = X
		n = Y
		e = g
		l = Z
		U = k
		o = aa
		s = ab
		f = ac
		a2 = pN
		a3 = b0
		aV = hJ
		c = hN
		aj = hK
		aU = ci
		z = hL
		A = ad
		B = bY
		C = cF
		D = hM
		E = bF
		p = d
		i = ae
		a4 = cj
		q = P
		F = bZ
		G = cG
		H = Q
		I = R
		J = S
		K = V
		L = T
		N = W
		t = af
		u = ag
		v = ah
		w = ai
		goto c
	}
	lm = bY
	eQ = hN
	b1 = b0 + 1
	goto bd
bf:
	pP = *(*int32)(unsafe.Add(a, uint32(ci+32)))
	eR = d + 28
	dr = pP
	goto bg
bh:
	m.StepsLeft = b - 1
	pR = m.T0[dr].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, cF, eR, b1, d, ci)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		ak = X
		al = Y
		am = g
		an = Z
		ao = k
		ap = aa
		aq = ab
		ar = ac
		as = cH
		at = b0
		au = eR
		av = eQ
		aw = hO
		ax = ci
		ay = b1
		az = bY
		aA = cF
		aB = dr
		aC = bF
		aD = d
		aE = ae
		aF = cj
		aG = P
		aH = bZ
		aI = cG
		aJ = Q
		aK = R
		aL = S
		aM = V
		aN = T
		aO = W
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		aT = 7
		goto b
	}
	cI = pR
	goto bi
bj:
	if 0 < cI {
		goto dy
	}
	ds = cH
	hT = cI
	hU = dr
dz:
	lp = base.B2i32(uint32(bF) <= uint32(ds))
	if uint32(bF) <= uint32(ds) {
		r = X
		n = Y
		e = g
		l = Z
		U = k
		o = aa
		s = ab
		f = ac
		a2 = ds
		a3 = b0
		aV = lp
		c = eQ
		aj = hT
		aU = ci
		z = b1
		A = ad
		B = bY
		C = cF
		D = hU
		E = bF
		p = d
		i = ae
		a4 = cj
		q = P
		F = bZ
		G = cG
		H = Q
		I = R
		J = S
		K = V
		L = T
		N = W
		t = af
		u = ag
		v = ah
		w = ai
		goto c
	}
	cH = ds
	ln = lp
	hO = hT
	lo = hU
	goto be
dy:
	hP = cH + cI
	eS = cH
	eT = d
	hQ = cI
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if pU != pV {
		hV = eS
		hW = eT
		hX = hQ
		hY = hP
		goto bk
	}
	hR = 1
	hS = hQ - hR
	if hS != 0 {
		eS = eS + hR
		eT = eT + hR
		hQ = hS
		goto dA
	}
	ds = hP
	hT = hS
	hU = hP
	goto dz
bl:
	if uint32(bZ) <= uint32(b1) {
		x = d
		y = cj
		goto a
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(S+pX))))
	eU = pY + b0
	lq = base.B2i32(uint32(eU) < uint32(bZ))
	if uint32(eU) < uint32(bZ) {
		lk = hV
		b0 = eU
		hJ = hW
		ll = lq
		hK = hX
		hL = b1
		hM = hY
		goto bb
	}
	lr = eU
	ls = lq
	goto bm
bo:
	hZ = 0
	p1 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if p1 != 0 {
		x = b2
		y = hZ
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(dv)))
	lG = fa - 1
	h0 = *(*int32)(unsafe.Add(a, uint32(du)))
	h1 = lG - h0
	if uint32(cJ) < uint32(cK+h1) {
		goto dB
	}
	fb = cK
dC:
	p2 = base.B2i32(uint32(fb) <= uint32(e1))
	if uint32(fb) <= uint32(e1) {
		x = b2
		y = hZ
		goto a
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	lH = fa
	lI = p2
	ck = p3
	bm = fb
	dy = lG
	dz = h1
	cL = h0
	cM = hZ
	dA = fa - h0
	dB = fa - 2
	goto bp
dB:
	fb = cJ - h1
	goto dC
br:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	fc = bB + dz
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if lM == p5 {
		goto dD
	}
	lR = lM
	lS = h2
dE:
	if uint32(bm) <= uint32(bB+1) {
		x = b2
		y = cM
		goto a
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(fc+1))))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(dw+p8))))
	lT = bB
	lU = lR
	lV = lS
	cO = p9
	fe = fc
	goto bs
dD:
	cN = dB
	fd = bB + dA - 2
	lN = h3
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p6 = base.B2i32(cL == cN+1)
	if cL == cN+1 {
		r = eV
		n = eW
		e = cJ
		l = eX
		U = cK
		o = eY
		s = eZ
		f = e0
		a2 = cN
		a3 = p6
		aV = ck
		c = bB
		aj = bm
		aU = fd
		z = lN
		A = e2
		B = dy
		C = fc
		D = dz
		E = cL
		p = b2
		i = e3
		a4 = cM
		q = dt
		F = dA
		G = dB
		H = du
		I = dv
		J = dw
		K = dx
		L = e4
		N = e5
		t = e6
		u = e7
		v = e8
		w = e9
		goto c
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	lP = 1
	lQ = fd - lP
	p7 = base.B2i32(lO == h4)
	if lO == h4 {
		cN = cN - lP
		fd = lQ
		lN = h4
		goto dF
	}
	lR = p7
	lS = lQ
	goto dE
bu:
	lY = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	qb = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	ff = base.B2i32(lY != qb)
	fg = lY
	goto bv
bw:
	qd = base.B2i32(uint32(cl) < uint32(bm))
	if uint32(cl) < uint32(bm) {
		goto dG
	}
	lZ = 0
dH:
	l9 = qd
	dC = lZ
	goto bz
dG:
	lZ = fg
	goto dH
bx:
	m.StepsLeft = b - 1
	qf = Fn3529(m, cl, bm, ck)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		ak = eV
		al = eW
		am = cJ
		an = eX
		ao = cK
		ap = eY
		aq = eZ
		ar = e0
		as = cl
		at = ff
		au = ck
		av = bB
		aw = bm
		ax = fg
		ay = cO
		az = dy
		aA = fe
		aB = dz
		aC = cL
		aD = b2
		aE = e3
		aF = cM
		aG = dt
		aH = dA
		aI = dB
		aJ = du
		aK = dv
		aL = dw
		aM = dx
		aN = e4
		aO = e5
		aP = e6
		aQ = e7
		aR = e8
		aS = e9
		aT = 8
		goto b
	}
	l8 = qf
	goto by
bA:
	dD = cl + dC
	ma = base.B2i32(uint32(bm) <= uint32(dD))
	if ma == 0 {
		goto dI
	}
	mc = ma
dJ:
	cP = dD
	h5 = mc
	goto bB
dI:
	mb = base.B2i32(dD-bB < cO)
	if dD-bB < cO {
		cl = dD
		lW = mb
		lX = dC
		goto bt
	}
	mc = mb
	goto dJ
bC:
	md = base.B2i32(uint32(cP) < uint32(bm))
	if uint32(cP) < uint32(bm) {
		lJ = md
		lK = h5
		bB = cP
		h2 = dC
		h3 = cO
		lL = fe
		goto bq
	}
	me = md
	mf = cP
	goto bD
bF:
	dF = 0
	ql = *(*int32)(unsafe.Add(a, uint32(fl)))
	if ql != 0 {
		x = cm
		y = dF
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(fj)))
	ir = iq - 1
	dG = *(*int32)(unsafe.Add(a, uint32(fi)))
	mq = ir - dG
	mr = mq + ic
	ms = fh + mq
	if uint32(dE) < uint32(ms) {
		goto dK
	}
	dH = ms
dL:
	if uint32(dH) <= uint32(mr) {
		x = cm
		y = dF
		goto a
	}
	mt = iq - 2
	mu = dG - iq + 1
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	cQ = mr
	is = ir
	it = id
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if qm == mv {
		goto dN
	}
	mz = is
	mA = it
dO:
	mB = cQ + 1
	if uint32(dH) <= uint32(mB) {
		x = cm
		y = dF
		goto a
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(mB))))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(fk+qo))))
	mC = cQ + qp
	if uint32(mC) < uint32(dH) {
		cQ = mC
		is = mz
		it = mA
		goto dM
	}
	x = cm
	y = dF
	goto a
dK:
	dH = dE
	goto dL
dP:
	r = h6
	n = h7
	e = dE
	l = h8
	U = fh
	o = h9
	s = ia
	f = ib
	a2 = cR
	a3 = dH
	aV = fm
	c = cQ + mu
	aj = mw
	aU = mx
	z = dG
	A = ie
	B = qn
	C = mt
	D = mu
	E = mv
	p = cm
	i = ig
	a4 = dF
	q = ih
	F = ii
	G = ij
	H = fi
	I = fj
	J = fk
	K = fl
	L = ik
	N = il
	t = im
	u = in
	v = io
	w = ip
	goto c
dN:
	cR = mt
	fm = cQ - 1
	mw = is
	mx = it
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qn = base.B2i32(dG == cR+1)
	if dG == cR+1 {
		goto dP
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	my = 1
	if iu == iv {
		cR = cR - my
		fm = fm - my
		mw = iu
		mx = iv
		goto dQ
	}
	mz = iu
	mA = iv
	goto dO
bH:
	fO = 0
	if uint32(cS) <= uint32(fv) {
		x = cT
		y = fO
		goto a
	}
	fP = cn - b3
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	cU = fv
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if ix == qr {
		goto dS
	}
dT:
	mJ = cU + dI
	if uint32(mJ) < uint32(cS) {
		cU = mJ
		goto dR
	}
	x = cT
	y = fO
	goto a
dS:
	qs = base.B2i32(b3 == cn)
	if b3 == cn {
		r = fn
		n = fo
		e = fp
		l = fq
		U = fr
		o = fs
		s = ft
		f = fu
		a2 = b3
		a3 = fP
		aV = cS
		c = cU
		aj = dI
		aU = cn
		z = ix
		A = fw
		B = fx
		C = qs
		D = fy
		E = fz
		p = cT
		i = fA
		a4 = fO
		q = fB
		F = fC
		G = fD
		H = fE
		I = fF
		J = fG
		K = fH
		L = fI
		N = fJ
		t = fK
		u = fL
		v = fM
		w = fN
		goto c
	}
	if fP != 0 {
		goto dU
	}
dV:
	iB = 0
dW:
	qv = base.B2i32(iB == 0)
	if iB == 0 {
		r = fn
		n = fo
		e = fp
		l = fq
		U = fr
		o = fs
		s = ft
		f = fu
		a2 = b3
		a3 = fP
		aV = cS
		c = cU
		aj = dI
		aU = cn
		z = ix
		A = fw
		B = fx
		C = qv
		D = fy
		E = fz
		p = cT
		i = fA
		a4 = fO
		q = fB
		F = fC
		G = fD
		H = fE
		I = fF
		J = fG
		K = fH
		L = fI
		N = fJ
		t = fK
		u = fL
		v = fM
		w = fN
		goto c
	}
	goto dT
dU:
	iy = b3
	iz = cU + 1
	mG = fP
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	mH = qt - qu
	if mH != 0 {
		iB = mH
		goto dW
	}
	iA = 1
	mI = mG - iA
	if mI != 0 {
		iy = iy + iA
		iz = iz + iA
		mG = mI
		goto dX
	}
	goto dV
bI:
	fQ = 0
	if c == fQ {
		x = p
		y = fQ
		goto a
	}
	if uint32(U) <= uint32(c) {
		x = p
		y = fQ
		goto a
	}
	mK = *(*int32)(unsafe.Add(a, uint32(t)))
	fR = base.B2i32(uint32(c-l) < uint32(mK))
	iC = mK
	aZ = fQ
	goto bJ
bK:
	if fR != 0 {
		c3 = r
		c4 = n
		b6 = e
		c5 = l
		c6 = U
		gq = fR
		gr = iC
		gs = aV
		c7 = aj
		c8 = aU
		goto j
	}
	mL = *(*int32)(unsafe.Add(a, uint32(u)))
	dJ = mL
	cV = base.B2i32(mL == 32)
	goto bL
bM:
	if cV != 0 {
		mV = dJ
		iE = cV
		dK = aV
		dL = aj
		dM = aU
		goto ch
	}
	qz = base.B2i32(dJ != 2)
	if dJ != 2 {
		cr = qz
		bd = cV
		bC = aV
		be = aj
		bf = aU
		goto e
	}
	qA = base.B2i32(n == c)
	if n == c {
		cr = qA
		bd = cV
		bC = aV
		be = aj
		bf = aU
		goto e
	}
	if i != 0 {
		goto dY
	}
	mM = n
dZ:
	qB = *(*int32)(unsafe.Add(a, uint32(q)))
	fS = qB
	fT = mM
	goto bN
dY:
	mM = i
	goto dZ
bO:
	m.StepsLeft = b - 1
	qD = Fn3532(m, fS, fT, c, e)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		ak = r
		al = n
		am = e
		an = l
		ao = U
		ap = o
		aq = s
		ar = f
		as = fS
		at = fT
		au = aV
		av = c
		aw = aj
		ax = aU
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 9
		goto b
	}
	aW = qD
	goto bP
bQ:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	qH = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = qH
	fU = base.B2i32(qG&1 == 0)
	goto bR
bS:
	if fU != 0 {
		f4 = fU
		cp = aj
		cq = aU
		goto h
	}
	mN = aX + 20
	qJ = *(*int32)(unsafe.Add(a, uint32(mN)))
	fV = qJ
	bc = mN
	goto bT
bU:
	m.StepsLeft = b - 1
	qL = m.T0[fV].(func(*base.Module, int32, int32, int32) int32)(m, aW, e, aX)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		ak = r
		al = n
		am = e
		an = l
		ao = U
		ap = o
		aq = s
		ar = f
		as = aX
		at = fV
		au = aW
		av = c
		aw = aj
		ax = bc
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 10
		goto b
	}
	fW = qL
	goto bV
bW:
	qO = base.B2i32(fW == 10)
	if fW == 10 {
		cr = aX
		bd = qO
		bC = aW
		be = aj
		bf = bc
		goto e
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	qP = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	fX = base.B2i32(mO != qP)
	fY = mO
	goto bX
bY:
	qR = base.B2i32(uint32(aW) < uint32(e))
	if uint32(aW) < uint32(e) {
		goto d0
	}
	mP = 0
d1:
	mR = qR
	iD = mP
	goto b1
d0:
	mP = fY
	goto d1
bZ:
	m.StepsLeft = b - 1
	qT = Fn3529(m, aW, e, aX)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		ak = r
		al = n
		am = e
		an = l
		ao = U
		ap = o
		aq = s
		ar = f
		as = aX
		at = fX
		au = aW
		av = c
		aw = fY
		ax = bc
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 11
		goto b
	}
	mQ = qT
	goto b0
b2:
	fZ = aW + iD
	qW = base.B2i32(uint32(e) <= uint32(fZ))
	if uint32(e) <= uint32(fZ) {
		f4 = qW
		cp = fZ
		cq = bc
		goto h
	}
	qX = *(*int32)(unsafe.Add(a, uint32(bc)))
	f0 = qX
	co = fZ
	goto b3
b4:
	m.StepsLeft = b - 1
	qZ = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, aW, e, aX)
	a = m.M
	b = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		ak = r
		al = n
		am = e
		an = l
		ao = U
		ap = o
		aq = s
		ar = f
		as = aX
		at = f0
		au = aW
		av = c
		aw = co
		ax = bc
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 12
		goto b
	}
	f1 = qZ
	goto b5
b6:
	q2 = base.B2i32(f1 != 13)
	if f1 != 13 {
		f4 = q2
		cp = co
		cq = bc
		goto h
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	f2 = q3
	goto b7
b8:
	m.StepsLeft = b - 1
	q5 = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, co, e, aX)
	a = m.M
	b = m.StepsLeft
	q6 = m.G1
	if q6 == 1 {
		ak = r
		al = n
		am = e
		an = l
		ao = U
		ap = o
		aq = s
		ar = f
		as = aX
		at = f2
		au = aW
		av = c
		aw = co
		ax = bc
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 13
		goto b
	}
	f3 = q5
	goto b9
ca:
	mS = base.B2i32(f3 == 10)
	if f3 == 10 {
		cr = aX
		bd = mS
		bC = aW
		be = co
		bf = bc
		goto e
	}
	mT = mS
	goto cb
cc:
	q9 = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	cW = q9
	goto cd
ce:
	m.StepsLeft = b - 1
	rb = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, aW, e, aX)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		ak = r
		al = n
		am = e
		an = l
		ao = U
		ap = o
		aq = s
		ar = f
		as = aX
		at = cW
		au = aW
		av = c
		aw = cp
		ax = cq
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 14
		goto b
	}
	f5 = rb
	goto cf
cg:
	mU = base.B2i32(f5 == 0)
	if f5 == 0 {
		c3 = r
		c4 = n
		b6 = e
		c5 = l
		c6 = U
		gq = mU
		gr = cW
		gs = aW
		c7 = cp
		c8 = cq
		goto j
	}
	cr = mU
	bd = cW
	bC = aW
	be = cp
	bf = cq
	goto e
ci:
	rf = base.B2i32(e == c)
	if e == c {
		cr = rf
		bd = iE
		bC = dK
		be = dL
		bf = dM
		goto e
	}
	rg = *(*int32)(unsafe.Add(a, uint32(v)))
	rh = *(*int32)(unsafe.Add(a, uint32(q)))
	f6 = rh
	dN = rg
	goto cj
ck:
	m.StepsLeft = b - 1
	rj = Fn3561(m, f6, c, n, e, dN)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		ak = r
		al = n
		am = e
		an = l
		ao = U
		ap = o
		aq = s
		ar = f
		as = f6
		at = dN
		au = dK
		av = c
		aw = dL
		ax = dM
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 15
		goto b
	}
	f7 = rj
	goto cl
cm:
	mW = base.B2i32(f7 == 0)
	if f7 == 0 {
		c3 = r
		c4 = n
		b6 = e
		c5 = l
		c6 = U
		gq = mW
		gr = dN
		gs = dK
		c7 = dL
		c8 = dM
		goto j
	}
	mX = mW
	goto cn
co:
	mY = *(*int32)(unsafe.Add(a, uint32(r+376)))
	cX = mY + 1
	bn = mY
	goto cp
cq:
	switch cX {
	case 0:
		goto d2
	case 1:
	default:
		a1 = r
		a0 = n
		m1 = cX
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	if f == 0 {
		goto d3
	}
	if i != 0 {
		goto d4
	}
	mZ = n
d5:
	ro = base.B2i32(uint32(l) < uint32(c))
	if uint32(l) < uint32(c) {
		goto d6
	}
	m0 = mZ
d7:
	rp = *(*int32)(unsafe.Add(a, uint32(r+60)))
	f8 = rp
	f9 = m0
	ga = ro
	goto cr
d2:
	bK = r
	bL = n
	bM = e
	bN = l
	bO = cX
	b5 = bn
	bo = c - n
	goto d
d3:
	gj = r
	dX = c
	gk = e
	gl = l
	gm = cX
	gn = bn
	gp = bC
	goto i
d4:
	mZ = i
	goto d5
d6:
	m0 = l
	goto d7
cs:
	m.StepsLeft = b - 1
	rr = Fn3532(m, f8, f9, c, e)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		ak = f8
		al = f9
		am = e
		an = l
		ao = ga
		ap = o
		aq = s
		ar = f
		as = bn
		at = bd
		au = bC
		av = c
		aw = be
		ax = bf
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 16
		goto b
	}
	gb = rr
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(f))) = gb
	gj = gb
	dX = c
	gk = e
	gl = l
	gm = ga
	gn = bn
	gp = bC
	goto i
cw:
	m2 = c - a0
	cY = base.B2i32(uint32(bn) <= uint32(m2))
	bg = m2
	goto cx
cy:
	if cY != 0 {
		bG = e
		bH = l
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	rw = base.B2i32(f == 0)
	if f == 0 {
		bK = a1
		bL = a0
		bM = e
		bN = rw
		bO = cY
		b5 = bn
		bo = bg
		goto d
	}
	rx = *(*int32)(unsafe.Add(a, uint32(a1+60)))
	dO = rx
	goto cz
cA:
	m.StepsLeft = b - 1
	rz = Fn3532(m, dO, a0, a0, e)
	a = m.M
	b = m.StepsLeft
	rA = m.G1
	if rA == 1 {
		ak = a1
		al = a0
		am = e
		an = dO
		ao = cY
		ap = o
		aq = s
		ar = f
		as = bn
		at = bd
		au = bg
		av = c
		aw = be
		ax = bf
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 17
		goto b
	}
	gc = rz
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(f))) = gc
	bK = a1
	bL = a0
	bM = gc
	bN = dO
	bO = cY
	b5 = bn
	bo = bg
	goto d
cE:
	iF = c - bn
	*(*int32)(unsafe.Add(a, uint32(o))) = iF
	gd = base.B2i32(uint32(iF) <= uint32(bH))
	dP = iF
	goto cF
cG:
	if gd != 0 {
		dU = bG
		nh = bH
		iM = gd
		dV = dP
		goto cP
	}
	rE = *(*int32)(unsafe.Add(a, uint32(a1+60)))
	ge = rE
	goto cH
cI:
	m3 = 0
	rG = m.G1
	if rG == 2 {
		goto d8
	}
	gf = bH
	bI = ge
	dQ = dP
	bJ = bG
	c0 = f
	m4 = m3
d9:
	rR = m.G1
	if rR == 2 {
		goto ea
	}
	iG = m3
eb:
	rY = m.G1
	if rY == 0 {
		goto ec
	}
	iH = m4
ed:
	r0 = m.G1
	m5 = 0
	if base.B2i32(r0 == m5)|base.B2i32(iG == m5) != 0 {
		goto ee
	}
	a5 = gf
ef:
	r3 = m.G1
	if r3 != 0 {
		goto eg
	}
	iI = base.B2i32(uint32(dQ) <= uint32(a5))
eh:
	r4 = m.G1
	if r4 == 0 {
		goto ei
	}
	iJ = iI
	iK = c0
ej:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(iG == 1) != 0 {
		goto ek
	}
	dR = bI
el:
	sa = m.G1
	if sa == 0 {
		goto em
	}
	iL = iK
en:
	sb = m.G1
	if sb == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	sl = m.G1
	if sl == 1 {
		ak = a1
		al = a0
		am = bG
		an = bH
		ao = ge
		ap = o
		aq = s
		ar = f
		as = dP
		at = bd
		au = bg
		av = c
		aw = be
		ax = bf
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 18
		goto b
	}
	b4 = c2
	goto cJ
d8:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 24
	rK = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(rK)))
	rL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	rM = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	rN = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	rO = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	rP = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	rQ = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	gf = rQ
	bI = rL
	dQ = rM
	bJ = rN
	c0 = rO
	m4 = rP
	goto d9
n:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = ne
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 4
	sh = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bI
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = nb
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = nc
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c1)+16)) = nd
	*(*int32)(unsafe.Add(a, uint32(c1)+20)) = iH
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 24
	c2 = 0
	goto f
ea:
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU - 4
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	iG = rX
	goto eb
ec:
	rZ = *(*int32)(unsafe.Add(a, uint32(bI+56)))
	iH = rZ
	goto ed
ee:
	m.StepsLeft = b - 1
	r1 = m.T0[iH].(func(*base.Module, int32, int32, int32, int32) int32)(m, gf, dQ, bJ, bI)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		nb = gf
		nc = dQ
		nd = c0
		ne = 0
		goto n
	}
	a5 = r1
	goto ef
eg:
	iI = dQ
	goto eh
ei:
	if iI != 0 {
		iL = c0
		goto en
	}
	if c0 != 0 {
		goto ep
	}
eq:
	m6 = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	r5 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	m7 = base.B2i32(m6 != r5)
	if m7 == 0 {
		goto er
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	iJ = r6
	iK = m7
	goto ej
ep:
	*(*int32)(unsafe.Add(a, uint32(c0))) = a5
	goto eq
er:
	if uint32(a5) < uint32(bJ) {
		goto es
	}
	m8 = 0
et:
	c2 = a5 + m8
	goto f
es:
	m8 = m6
	goto et
ek:
	m.StepsLeft = b - 1
	r8 = m.T0[iJ].(func(*base.Module, int32, int32, int32) int32)(m, a5, bJ, bI)
	a = m.M
	b = m.StepsLeft
	m9 = 1
	r9 = m.G1
	if r9 == m9 {
		nb = a5
		nc = iJ
		nd = iK
		ne = m9
		goto n
	}
	dR = r8
	goto el
em:
	if uint32(bJ) < uint32(a5+dR) {
		goto eu
	}
	na = dR
ev:
	if 0 < dR {
		c2 = a5 + na
		goto f
	}
	if dR <= -2 {
		c2 = a5 + (bJ - a5)
		goto f
	}
	c2 = a5 + base.B2i32(uint32(a5) < uint32(bJ))
	goto f
eu:
	na = bJ - a5
	goto ev
eo:
	if iL != 0 {
		goto ew
	}
ex:
	c2 = a5
	goto f
ew:
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	goto ex
cK:
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	sn = base.B2i32(f == 0)
	if f == 0 {
		bK = a1
		bL = a0
		bM = bG
		bN = bH
		bO = sn
		b5 = b4
		bo = bg
		goto d
	}
	nf = *(*int32)(unsafe.Add(a, uint32(f)))
	if nf != 0 {
		bK = a1
		bL = a0
		bM = bG
		bN = bH
		bO = nf
		b5 = b4
		bo = bg
		goto d
	}
	so = *(*int32)(unsafe.Add(a, uint32(a1+60)))
	if i != 0 {
		goto ey
	}
	ng = bH
ez:
	dS = ng
	dT = so
	goto cL
ey:
	ng = i
	goto ez
cM:
	m.StepsLeft = b - 1
	sq = Fn3532(m, dT, dS, b4, bG)
	a = m.M
	b = m.StepsLeft
	sr = m.G1
	if sr == 1 {
		ak = a1
		al = a0
		am = bG
		an = dS
		ao = dT
		ap = o
		aq = s
		ar = f
		as = b4
		at = bd
		au = bg
		av = c
		aw = be
		ax = bf
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 19
		goto b
	}
	gg = sq
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(f))) = gg
	bK = a1
	bL = a0
	bM = gg
	bN = dS
	bO = dT
	b5 = b4
	bo = bg
	goto d
cQ:
	su = base.B2i32(f == 0)
	if f == 0 {
		bK = a1
		bL = a0
		bM = dU
		bN = su
		bO = iM
		b5 = dV
		bo = bg
		goto d
	}
	if i != 0 {
		goto eA
	}
	ni = a0
eB:
	sv = *(*int32)(unsafe.Add(a, uint32(a1+60)))
	gh = sv
	gi = ni
	goto cR
eA:
	ni = i
	goto eB
cS:
	m.StepsLeft = b - 1
	sx = Fn3532(m, gh, gi, dV, dU)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		ak = a1
		al = a0
		am = dU
		an = gh
		ao = gi
		ap = o
		aq = s
		ar = f
		as = dV
		at = bd
		au = bg
		av = c
		aw = be
		ax = bf
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = i
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 20
		goto b
	}
	iN = sx
	goto cT
cU:
	*(*int32)(unsafe.Add(a, uint32(f))) = iN
	goto cV
cW:
	dW = *(*int32)(unsafe.Add(a, uint32(bK+372)))
	nj = base.B2i32(uint32(bo) < uint32(dW))
	if uint32(bo) < uint32(dW) {
		gj = nj
		dX = bL
		gk = bM
		gl = bN
		gm = bO
		gn = dW
		gp = bo
		goto i
	}
	nk = nj
	nl = c - dW
	nm = dW
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(s))) = dX
	x = p
	y = 1
	goto a
cZ:
	iO = *(*int32)(unsafe.Add(a, uint32(q)))
	gt = *(*int32)(unsafe.Add(a, uint32(iO+8)))
	sD = *(*int32)(unsafe.Add(a, uint32(iO+12)))
	iP = base.B2i32(gt != sD)
	if iP != 0 {
		gu = iO
		iR = iP
		iS = gt
		iT = c
		goto c0
	}
	if uint32(c) < uint32(b6) {
		goto eC
	}
	iQ = 0
eD:
	X = c3
	Y = c4
	g = b6
	Z = c5
	k = c6
	aa = o
	ab = s
	ac = f
	gY = iQ
	bp = iP
	bq = gt
	ba = c + iQ
	br = c7
	bs = c8
	bt = z
	ad = A
	bh = B
	bu = C
	bv = D
	bw = E
	d = p
	ae = c
	bi = aZ
	P = q
	a6 = F
	a7 = G
	Q = H
	R = I
	S = J
	V = K
	T = L
	W = N
	af = t
	ag = u
	ah = v
	ai = w
	goto k
eC:
	iQ = gt
	goto eD
c1:
	m.StepsLeft = b - 1
	sF = Fn3529(m, c, b6, gu)
	a = m.M
	b = m.StepsLeft
	sG = m.G1
	if sG == 1 {
		ak = c3
		al = c4
		am = b6
		an = c5
		ao = c6
		ap = o
		aq = s
		ar = f
		as = gu
		at = iR
		au = iS
		av = c
		aw = c7
		ax = c8
		ay = z
		az = B
		aA = C
		aB = D
		aC = E
		aD = p
		aE = iT
		aF = aZ
		aG = q
		aH = F
		aI = G
		aJ = H
		aK = I
		aL = J
		aM = K
		aN = L
		aO = N
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = 21
		goto b
	}
	iU = sF
	goto c2
c3:
	X = c3
	Y = c4
	g = b6
	Z = c5
	k = c6
	aa = o
	ab = s
	ac = f
	gY = iU
	bp = iR
	bq = iS
	ba = iU + c
	br = c7
	bs = c8
	bt = z
	ad = A
	bh = B
	bu = C
	bv = D
	bw = E
	d = p
	ae = iT
	bi = aZ
	P = q
	a6 = F
	a7 = G
	Q = H
	R = I
	S = J
	V = K
	T = L
	W = N
	af = t
	ag = u
	ah = v
	ai = w
	goto k
c4:
	m.G0 = x + 32
	m.StepsLeft = b
	return y
}
func Fn3613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, fS, fT, fU, fV, fW, O, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, e, a7, d, C, dK, dL, dM, dN, dO, dP, cG, ai, f9 int32
	var ga, gb, gc, gd, ge, gf, h, gg, gh, dQ, dR, cH, ad, g, gi, dS int32
	var gj, dT, dU, dV, gk, cI, c, v, a8, gl, gm, gn, a9, gp, dW, gq int32
	var gr, dX, gs, gt, dY, ae, aH, gu, gv, ba, gw, dZ, gx, gy, d0, gz int32
	var d1, cJ, gA, d2, d3, D, cK, cL, gB, gC, bb, gD, gE, d4, gF, d5 int32
	var cM, bc, bd, gG, gH, gI, be, gJ, gK, gL, d6, gM, gN, d7, aI, E int32
	var gO, gP, bf, gQ, d8, gR, gS, gT, d9, cN, gU, ea, eb, F, u, t int32
	var gV, ec, gW, ed, ee, gX, ef, gY, bg, gZ, g0, g1, cO, g2, bh, g3 int32
	var eg, g4, eh, g5, bi, bj, g6, ei, g7, g8, g9, ej, cP, ha, cQ, hb int32
	var ek, el, hc, cR, bk, W, aJ, hd, he, hf, bl, hg, hh, hi, em, hj int32
	var hk, en, bm, aK, hl, hm, bn, hn, eo, ho, hp, hq, ep, cS, hr, eq int32
	var cT, hs, aL, bo, bp, bq, aM, ht, hu, hv, hw, er, x, cU, X, aj int32
	var hx, hy, br, hz, hA, hB, cV, hC, hD, bs, ax, hE, hF, es, hG, bt int32
	var bu, hH, et, hI, hJ, hK, eu, bv, hL, bw, hM, hN, hO, Y, hP, ev int32
	var I, Z, hQ, hR, bx, hS, hT, hU, by, hV, hW, aN, hX, hY, hZ, bz int32
	var h0, h1, cW, cX, h2, ew, h3, bA, ay, h4, ex, h5, h6, h7, ey, aO int32
	var h8, h9, ia, bB, ib, ic, id, bC, ie, ig, ez, ih, bD, bE, ii, eA int32
	var ij, ik, il, eB, cY, im, eC, eD, aP, bF, in, cZ, aQ, aR, bG, bH int32
	var bI, io, bJ, ip, iq, ir, bK, is, eE, it, c0, ak, eF, aS, c1, bL int32
	var c2, c3, iu, iv, bM, iw, eG, ix, iy, aT, iz, eH, iA, c4, w, eI int32
	var y, c5, al, aU, am, iB, iC, bN, iD, iE, iF, c6, iG, iH, eJ, iI int32
	var bO, bP, iJ, eK, iK, iL, iM, eL, bQ, iN, bR, iO, iP, iQ, aa, iR int32
	var eM, J, ab, iS, iT, bS, iU, iV, iW, az, iX, iY, bT, iZ, i0, i1 int32
	var aA, i2, i3, i4, bU, af, i5, i6, eN, i7, bV, eO, eP, i8, i9, ja int32
	var eQ, aV, jb, jc, jd, bW, je, jf, jg, bX, jh, ji, eR, jj, bY, bZ int32
	var jk, eS, jl, jm, jn, eT, c7, jo, eU, eV, aW, b0, jp, aX, eW, c8 int32
	var aY, b1, c9, da, jq, jr, b2, js, jt, ju, b3, jv, eX, jw, db, b4 int32
	var b5, dc, dd, de, df, dg, jx, b6, b7, jy, jz, jA, b8, jB, eY, b9 int32
	var jC, G, an, aZ, A, B, S, eZ, ao, ap, jD, ag, jE, jF, ca, jG int32
	var jH, jI, cb, jJ, jK, jL, cc, jM, jN, e0, e1, jO, cd, ce, jP, e2 int32
	var jQ, jR, jS, e3, dh, jT, e4, cf, cg, jU, jV, jW, jX, jY, jZ, K int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, e5, ch, di int32
	var L, P, e6, dj, e7, e8, e9, fa, fb, fc, kd, ke, kf, kg, kh, ki int32
	var kj, ah, kk, dk, kl, fd, aB, aC, a0, dl, dm, ci, H, fe, a1, T int32
	var ac, km, cj, kn, ff, ko, dn, ck, kp, fg, do, kq, fh, kr, ks, dp int32
	var kt, dq, fi, ku, kv, cl, kw, kx, fj, ky, aD, kz, fk, kA, cm, cn int32
	var kB, fl, kC, kD, kE, fm, dr, kF, kG, co, U, kH, kI, kJ, kK, cp int32
	var kL, kM, kN, cq, kO, cr, cs, fn, fo, fp, kP, ds, dt, du, dv, dw int32
	var kQ, kR, kS, fq, kT, fr, ct, cu, cv, cw, kU, kV, cx, kW, kX, kY int32
	var a2, kZ, k0, aE, aF, a3, cy, cz, k1, k2, fs, ft, k3, k4, k5, fu int32
	var dx, k6, fv, fw, dy, aG, dz, dA, dB, k7, k8, dC, k9, fx, fy, la int32
	var aq, ar, as, at, au, av, aw, lb, lc, ld, le, lf, lg, N, lh, li int32
	var lj, dD, lk, dE, ll, fz, dF, fA, cA, a4, a5, lm, ln, fB, dG, cB int32
	var lo, dH, lp, lq, lr, ls, lt, fC, lu, lv, cC, fD, lw, lx, ly, lz int32
	var lA, lB, lC, fE, lD, lE, fF, lF, a6, fG, lG, lH, lI, fH, lJ, fI int32
	var lK, lL, lM, lN, lO, lP, lQ, lR, fJ, lS, lT, lU, lV, lW, V, dI int32
	var dJ, lX, lY, lZ, cD, l4, l5, l6, cE, l7, l8, fK, l9, cF, fL, fM int32
	var ma, mb, mc, fN, fO, md, fP, fQ, f, me, mf, mg, fR, Q, mh, i int32
	var j, k, l, n, o, p, q, r, s, mi, mj, mk, ml, mm, mn, R int32
	var mo, mp, mq int32
	z = 0
	fS = m.G1
	if fS == 2 {
		goto r
	}
	e = l0
	a7 = l1
	d = l2
	C = l3
	dK = z
	dL = z
	dM = z
	dN = z
	dO = z
	dP = z
	cG = z
	ai = z
s:
	f9 = m.G1
	if f9 == 2 {
		goto t
	}
	h = z
u:
	gg = m.G1
	if gg == 0 {
		goto v
	}
	cH = dL
	ad = dM
	g = dP
w:
	gi = m.G1
	if gi == 0 {
		goto x
	}
	cI = dK
	c = cH
	v = dN
	a8 = dO
y:
	gl = m.G1
	if gl == 0 {
		goto z
	}
	a9 = cI
A:
	gp = m.G1
	dW = 0
	if base.B2i32(gp == dW)|base.B2i32(h == dW) != 0 {
		goto B
	}
	dX = a9
C:
	gs = m.G1
	if gs == 0 {
		goto D
	}
	dY = a8
E:
	ae = dX
	aH = dY
F:
	gu = m.G1
	if gu == 0 {
		goto G
	}
	ba = cG
H:
	gw = m.G1
	if ba != 0 {
		goto I
	}
	dZ = 1
J:
	if dZ != 0 {
		goto K
	}
	cJ = aH
L:
	gA = m.G1
	if gA == 0 {
		goto M
	}
	D = ad
	cK = cJ
	cL = ba
N:
	gB = m.G1
	if gB == 0 {
		goto O
	}
	bb = cK
P:
	gD = m.G1
	if gD == 0 {
		goto Q
	}
	cM = ae
	bc = bb
	bd = cL
R:
	gG = m.G1
	if gG == 0 {
		goto S
	}
	be = cM
T:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 2) != 0 {
		goto U
	}
	d6 = bc
V:
	gM = m.G1
	if gM == 0 {
		goto W
	}
	d7 = be
X:
	aI = d7
	E = d6
Y:
	gO = m.G1
	if gO == 0 {
		goto Z
	}
	bf = bd
aa:
	gQ = m.G1
	if bf != 0 {
		goto ab
	}
	d8 = 1
ac:
	if d8 != 0 {
		goto ad
	}
	cN = aI
ae:
	gU = m.G1
	if gU == 0 {
		goto af
	}
	F = cN
	u = bf
	t = ai
ag:
	gV = m.G1
	if gV == 0 {
		goto ah
	}
	bg = D
ai:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
	cO = bg
ak:
	g2 = m.G1
	if g2 != 0 {
		goto al
	}
	bh = base.B2i32(cO != 123)
am:
	g3 = m.G1
	if g3 == 0 {
		goto an
	}
	bi = C
	bj = bh
ao:
	g6 = m.G1
	if bi != 0 {
		goto ap
	}
	ei = 1
aq:
	if ei != 0 {
		goto ar
	}
	cP = bj
as:
	ha = m.G1
	if ha == 0 {
		goto at
	}
	cR = bi
	bk = F
	W = cP
	aJ = E
au:
	hd = m.G1
	if hd == 0 {
		goto av
	}
	bl = cR
aw:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(h == 6) != 0 {
		goto ax
	}
	em = bl
ay:
	hj = m.G1
	if hj == 0 {
		goto az
	}
	en = bk
aA:
	bm = em
	aK = en
aB:
	hl = m.G1
	if hl == 0 {
		goto aC
	}
	bn = v
aD:
	hn = m.G1
	if bn != 0 {
		goto aE
	}
	eo = 1
aF:
	if eo != 0 {
		goto aG
	}
	cS = aK
aH:
	hr = m.G1
	if hr == 0 {
		goto aI
	}
	aL = bm
	bo = cS
	bp = W
	bq = bn
	aM = aJ
k:
	ht = m.G1
	if ht == 0 {
		goto aJ
	}
aK:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(h == 8) != 0 {
		goto aL
	}
aM:
	hw = m.G1
	if hw == 0 {
		f = d
		goto a
	}
	er = aL
	x = bo
	cU = bp
	X = bq
	aj = aM
aN:
	hx = m.G1
	if hx == 0 {
		goto aO
	}
	br = er
aP:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(h == 9) != 0 {
		goto aQ
	}
	cV = br
aR:
	hC = m.G1
	if hC == 0 {
		goto aS
	}
	bs = cV
	ax = cU
aT:
	hE = m.G1
	if hE == 0 {
		goto aU
	}
	bt = bs
	bu = ax
aV:
	hH = m.G1
	if bt != 0 {
		goto aW
	}
	et = 1
aX:
	if et != 0 {
		goto aY
	}
	bv = bu
aZ:
	hL = m.G1
	if hL == 0 {
		goto a0
	}
	bw = bt
a1:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(h == 11) != 0 {
		goto a2
	}
	Y = bw
a3:
	hP = m.G1
	if hP == 0 {
		goto a4
	}
	I = bv
	Z = aj
a5:
	hQ = m.G1
	if hQ == 0 {
		goto a6
	}
	bx = X
a7:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(h == 12) != 0 {
		goto a8
	}
	by = bx
a9:
	hV = m.G1
	if hV == 0 {
		goto ba
	}
	aN = u
bb:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(h == 13) != 0 {
		goto bc
	}
	bz = by
bd:
	h0 = m.G1
	if h0 == 0 {
		goto be
	}
	cW = bz
	cX = aN
l:
	h2 = m.G1
	if h2 == 0 {
		goto bf
	}
	bA = cW
	ay = cX
bg:
	h4 = m.G1
	if ay != 0 {
		goto bh
	}
	ex = 1
bi:
	if ex != 0 {
		goto bj
	}
	aO = bA
bk:
	h8 = m.G1
	if h8 == 0 {
		goto bl
	}
	bB = aO
bm:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(h == 15) != 0 {
		goto bn
	}
	bC = bB
bo:
	ie = m.G1
	if ie == 0 {
		goto bp
	}
	bD = x
	bE = bC
bq:
	ii = m.G1
	if bE != 0 {
		goto br
	}
	eA = 1
bs:
	if eA != 0 {
		goto bt
	}
	cY = bD
bu:
	im = m.G1
	if im == 0 {
		goto bv
	}
	aP = cY
	bF = bE
e:
	in = m.G1
	if in == 0 {
		goto bw
	}
	cZ = Y
	aQ = aP
	aR = I
	bG = bF
	bH = Z
	bI = ay
m:
	io = m.G1
	if io == 0 {
		goto bx
	}
	bJ = cZ
by:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(h == 17) != 0 {
		goto bz
	}
	bK = d
bA:
	is = m.G1
	if is == 0 {
		goto bB
	}
	ak = bK
	eF = bJ
	aS = aQ
	c1 = aR
	bL = bG
	c2 = bH
	c3 = bI
bC:
	iu = m.G1
	if iu == 0 {
		goto bD
	}
	bM = eF
bE:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(h == 18) != 0 {
		goto bF
	}
	aT = ak
bG:
	iz = m.G1
	if iz == 0 {
		goto bH
	}
	w = aT
	eI = bM
	y = aS
	c5 = c1
	al = bL
	aU = c2
	am = c3
bI:
	iB = m.G1
	if iB == 0 {
		goto bJ
	}
	bN = eI
bK:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(h == 19) != 0 {
		goto bL
	}
	c6 = bN
bM:
	iG = m.G1
	if iG == 0 {
		goto bN
	}
	bO = c6
	bP = c5
bO:
	iJ = m.G1
	if bO != 0 {
		goto bP
	}
	eK = 1
bQ:
	if eK != 0 {
		goto bR
	}
	bQ = bP
bS:
	iN = m.G1
	if iN == 0 {
		goto bT
	}
	bR = bO
bU:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(h == 21) != 0 {
		goto bV
	}
	aa = bR
bW:
	iR = m.G1
	if iR == 0 {
		goto bX
	}
	J = bQ
	ab = aU
bY:
	iS = m.G1
	if iS == 0 {
		goto bZ
	}
	bS = al
b0:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(h == 22) != 0 {
		goto b1
	}
	az = bS
b2:
	iX = m.G1
	if iX == 0 {
		goto b3
	}
	bT = am
b4:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(h == 23) != 0 {
		goto b5
	}
	aA = bT
b6:
	i2 = m.G1
	if i2 == 0 {
		goto b7
	}
	bU = az
	af = aA
f:
	i5 = m.G1
	i6 = m.G1
	if i6 != 0 {
		goto b8
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+8)))
	i7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bV = eN
	eO = base.B2i32(eN == i7)
b9:
	if eO != 0 {
		goto ca
	}
	eP = 1
cb:
	if eP != 0 {
		goto cc
	}
	aV = bV
cd:
	jb = m.G1
	if jb == 0 {
		goto ce
	}
	bW = aV
cf:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(h == 25) != 0 {
		goto cg
	}
	bX = bW
ch:
	jh = m.G1
	if jh == 0 {
		goto ci
	}
	bY = y
	bZ = bX
cj:
	jk = m.G1
	if bZ != 0 {
		goto ck
	}
	eS = 1
cl:
	if eS != 0 {
		goto cm
	}
	c7 = bY
cn:
	jo = m.G1
	if jo == 0 {
		goto co
	}
	aW = c7
	b0 = bZ
g:
	jp = m.G1
	if jp == 0 {
		goto cp
	}
	aX = w
	eW = aa
	c8 = aW
	aY = J
	b1 = b0
	c9 = ab
	da = af
cq:
	jq = m.G1
	if jq == 0 {
		goto cr
	}
	b2 = eW
cs:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(h == 27) != 0 {
		goto ct
	}
	b3 = aX
cu:
	jv = m.G1
	if jv == 0 {
		goto cv
	}
	b4 = b3
	b5 = b2
	dc = c8
	dd = aY
	de = b1
	df = c9
	dg = da
cw:
	jx = m.G1
	if jx == 0 {
		goto cx
	}
	b6 = c
	b7 = dd
cy:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(h == 28) != 0 {
		goto cz
	}
	b8 = b4
cA:
	jB = m.G1
	if jB == 0 {
		goto cB
	}
	G = b8
	an = b5
	aZ = dc
	A = b6
	B = b7
	S = de
	eZ = df
	ao = dg
	ap = t
cC:
	jD = m.G1
	if jD != 0 {
		goto cD
	}
	ag = base.B2i32(aZ == 38)
cE:
	jE = m.G1
	if jE == 0 {
		goto cF
	}
	ca = aZ
cG:
	jG = m.G1
	if jG == 0 {
		goto cH
	}
	cb = ca
cI:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(h == 29) != 0 {
		goto cJ
	}
	cc = cb
cK:
	jM = m.G1
	if jM == 0 {
		goto cL
	}
	cd = cc
	ce = ag
cM:
	jP = m.G1
	if ce != 0 {
		goto cN
	}
	e2 = 1
cO:
	if e2 != 0 {
		goto cP
	}
	dh = cd
cQ:
	jT = m.G1
	if jT == 0 {
		goto cR
	}
	cf = dh
	cg = ce
cS:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(h == 31) != 0 {
		goto cT
	}
	dE = G
cU:
	ll = m.G1
	if ll == 0 {
		goto cV
	}
	fA = dE
cW:
	cA = fA
	a4 = cf
	a5 = cg
h:
	lm = m.G1
	if lm == 0 {
		goto cX
	}
	cB = cA
cY:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(h == 32) != 0 {
		goto cZ
	}
c0:
	lW = m.G1
	if lW == 0 {
		f = cB
		goto a
	}
	V = cB
	dI = a4
	dJ = a5
c1:
	lX = m.G1
	if lX == 0 {
		goto c2
	}
	cD = an
c3:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(h == 33) != 0 {
		goto c4
	}
	cE = cD
c5:
	l7 = m.G1
	l8 = m.G1
	if l8 != 0 {
		goto c6
	}
	if cE != 38 {
		f = V
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(A+8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	cF = fK
	fL = base.B2i32(fK == l9)
c7:
	if fL != 0 {
		goto c8
	}
	fM = 1
c9:
	if fM != 0 {
		goto da
	}
	fO = cF
db:
	md = m.G1
	if md == 0 {
		goto dc
	}
	fQ = V
dd:
	f = fQ
a:
	me = m.G1
	if me == 0 {
		goto de
	}
	fR = f
df:
	Q = fR
c:
	mh = m.G1
	if mh == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 48
	fW = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(O)))
	fY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	f2 = *(*int32)(unsafe.Add(a, uint32(O)+24))
	f3 = *(*int32)(unsafe.Add(a, uint32(O)+28))
	f4 = *(*int32)(unsafe.Add(a, uint32(O)+32))
	f5 = *(*int32)(unsafe.Add(a, uint32(O)+36))
	f6 = *(*int32)(unsafe.Add(a, uint32(O)+40))
	f7 = *(*int32)(unsafe.Add(a, uint32(O)+44))
	f8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e = fX
	a7 = f8
	d = fY
	C = fZ
	dK = f1
	dL = f0
	dM = f2
	dN = f3
	dO = f4
	dP = f5
	cG = f6
	ai = f7
	goto s
b:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = s
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = r
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 48
	m.StepsLeft = b
	return 0
t:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	h = gf
	goto u
v:
	gh = m.G0
	dQ = gh - 32
	m.G0 = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(a7)))
	cH = base.B2i32(uint32(dR) < uint32(d))
	ad = dR
	g = dQ
	goto w
x:
	if cH != 0 {
		gj = *(*int32)(unsafe.Add(a, uint32(C+12)))
		dT = 1
		dU = 8
		dV = *(*int32)(unsafe.Add(a, uint32(C+dU)))
		gk = *(*int32)(unsafe.Add(a, uint32(dV+dU)))
		cI = base.B2i32(gk != dT)
		c = dV
		v = gj
		a8 = dT
		goto y
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	Q = dS
	goto c
z:
	if cI != 0 {
		gn = *(*int32)(unsafe.Add(a, uint32(c+20)))
		a9 = gn
		goto A
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = gm
	aH = a8
	goto F
B:
	m.StepsLeft = b - 1
	gq = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, ad, d, c)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		i = d
		j = C
		k = a9
		l = c
		n = ad
		o = v
		p = a8
		q = cG
		r = ai
		s = 0
		goto b
	}
	dX = gq
	goto C
D:
	gt = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dY = gt
	goto E
G:
	gv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ba = base.B2i32(aH == gv)
	goto H
I:
	dZ = gw
	goto J
K:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 1) != 0 {
		goto dh
	}
	d1 = aH
di:
	cJ = d1
	goto L
dh:
	m.StepsLeft = b - 1
	gy = Fn3529(m, ad, d, c)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	gz = m.G1
	if gz == d0 {
		i = d
		j = C
		k = ae
		l = c
		n = ad
		o = v
		p = aH
		q = ba
		r = ai
		s = d0
		goto b
	}
	d1 = gy
	goto di
M:
	*(*int64)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ae
	d2 = e + 8
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = ad + cJ
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = d3
	D = d3
	cK = base.B2i32(ae == 45)
	cL = d2
	goto N
O:
	if cK == 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	f = d
	goto a
dk:
	gC = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bb = base.B2i32(gC != ae)
	goto P
dj:
	if ae != 93 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	f = d
	goto a
Q:
	if bb != 0 {
		G = d
		an = C
		aZ = ae
		A = c
		B = D
		S = v
		eZ = bb
		ao = cL
		ap = ai
		goto cC
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(v+10))))
	if gE&32 == 0 {
		f = d
		goto a
	}
	if !(uint32(d) <= uint32(D)) {
		d4 = c + 8
		gF = *(*int32)(unsafe.Add(a, uint32(d4)))
		d5 = 1
		cM = d5
		bc = base.B2i32(gF != d5)
		bd = d4
		goto R
	}
	Q = -104
	goto c
S:
	if bc != 0 {
		gI = *(*int32)(unsafe.Add(a, uint32(c+20)))
		be = gI
		goto T
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aI = cM
	E = gH
	goto Y
U:
	m.StepsLeft = b - 1
	gK = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, D, d, c)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		i = d
		j = C
		k = be
		l = c
		n = D
		o = v
		p = bc
		q = bd
		r = ai
		s = 2
		goto b
	}
	d6 = gK
	goto V
W:
	gN = *(*int32)(unsafe.Add(a, uint32(bd)))
	d7 = gN
	goto X
Z:
	gP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bf = base.B2i32(gP == aI)
	goto aa
ab:
	d8 = gQ
	goto ac
ad:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(h == 3) != 0 {
		goto dl
	}
	d9 = aI
dm:
	cN = d9
	goto ae
dl:
	m.StepsLeft = b - 1
	gS = Fn3529(m, D, d, c)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		i = d
		j = C
		k = aI
		l = c
		n = D
		o = v
		p = E
		q = bf
		r = ai
		s = 3
		goto b
	}
	d9 = gS
	goto dm
af:
	ea = e + 16
	*(*int32)(unsafe.Add(a, uint32(ea))) = E
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 1
	eb = cN + D
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = eb
	F = eb
	u = ea
	t = E - 48
	goto ag
ah:
	switch t {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		aX = d
		eW = C
		c8 = F
		aY = D
		b1 = v
		c9 = E
		da = u
		goto cq
	default:
		b4 = d
		b5 = C
		dc = F
		dd = D
		de = v
		df = E
		dg = u
		goto cw
	case 20:
		goto dn
	case 24:
		goto do
	case 32, 64:
	case 35:
		goto dp
	case 39:
		goto dq
	case 52:
		goto dr
	case 56:
		goto ds
	case 63:
		w = d
		eI = C
		y = F
		c5 = D
		al = v
		aU = E
		am = u
		goto bI
	case 67:
		goto dt
	case 69:
		ak = d
		eF = C
		aS = F
		c1 = D
		bL = v
		c2 = E
		c3 = u
		goto bC
	case 71:
		goto du
	case 72:
		er = C
		x = F
		cU = D
		X = v
		aj = E
		goto aN
	}
	if uint32(d) <= uint32(F) {
		f = d
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bg = gY
	goto ai
do:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	gX = base.B2i32(ee&8 == 0)
	if ee&8 == 0 {
		f = gX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	ef = e + 16
	*(*int64)(unsafe.Add(a, uint32(ef))) = 4294967307
	f = ef
	goto a
ds:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	gW = base.B2i32(ec&8 == 0)
	if ec&8 == 0 {
		f = gW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	ed = e + 16
	*(*int64)(unsafe.Add(a, uint32(ed))) = 11
	f = ed
	goto a
dp:
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967305
	f = d
	goto a
dt:
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int64)(unsafe.Add(a, uint32(u))) = 9
	f = d
	goto a
dn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967300
	f = d
	goto a
dr:
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int64)(unsafe.Add(a, uint32(u))) = 4
	f = d
	goto a
dq:
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967308
	f = d
	goto a
du:
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int64)(unsafe.Add(a, uint32(u))) = 12
	f = d
	goto a
aj:
	m.StepsLeft = b - 1
	g0 = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, F, d, c)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		i = d
		j = C
		k = F
		l = c
		n = bg
		o = v
		p = E
		q = u
		r = t
		s = 4
		goto b
	}
	cO = g0
	goto ak
al:
	bh = cO
	goto am
an:
	if bh != 0 {
		aL = C
		bo = F
		bp = bh
		bq = v
		aM = E
		goto k
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	g4 = base.B2i32(eg&1 == 0)
	if eg&1 == 0 {
		aL = C
		bo = F
		bp = g4
		bq = v
		aM = E
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bi = base.B2i32(eh == g5)
	bj = eh
	goto ao
ap:
	ei = g6
	goto aq
ar:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(h == 5) != 0 {
		goto dv
	}
	ej = bj
dw:
	cP = ej
	goto as
dv:
	m.StepsLeft = b - 1
	g8 = Fn3529(m, F, d, c)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		i = d
		j = bi
		k = F
		l = c
		n = bj
		o = v
		p = E
		q = u
		r = t
		s = 5
		goto b
	}
	ej = g8
	goto dw
at:
	*(*int32)(unsafe.Add(a, uint32(e))) = 18
	*(*int32)(unsafe.Add(a, uint32(e+20))) = base.B2i32(E == 80)
	cQ = F + cP
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cQ
	if uint32(d) <= uint32(cQ) {
		f = d
		goto a
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	if hb&2 == 0 {
		f = d
		goto a
	}
	ek = 1
	el = c + 8
	hc = *(*int32)(unsafe.Add(a, uint32(el)))
	cR = base.B2i32(hc != ek)
	bk = ek
	W = cQ
	aJ = el
	goto au
av:
	if cR != 0 {
		hf = *(*int32)(unsafe.Add(a, uint32(c+20)))
		bl = hf
		goto aw
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bm = he
	aK = bk
	goto aB
ax:
	m.StepsLeft = b - 1
	hh = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, W, d, c)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		i = d
		j = bl
		k = bk
		l = c
		n = W
		o = v
		p = aJ
		q = u
		r = t
		s = 6
		goto b
	}
	em = hh
	goto ay
az:
	hk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	en = hk
	goto aA
aC:
	hm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bn = base.B2i32(hm == aK)
	goto aD
aE:
	eo = hn
	goto aF
aG:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(h == 7) != 0 {
		goto dx
	}
	ep = aK
dy:
	cS = ep
	goto aH
dx:
	m.StepsLeft = b - 1
	hp = Fn3529(m, W, d, c)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		i = d
		j = bm
		k = aK
		l = c
		n = W
		o = bn
		p = aJ
		q = u
		r = t
		s = 7
		goto b
	}
	ep = hp
	goto dy
aI:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cS + W
	eq = base.B2i32(bm != 94)
	if eq != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+28)) = W
		f = eq
		goto a
	}
	cT = e + 20
	hs = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = base.B2i32(hs == 0)
	f = cT
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3592(m, aL, 16864638, g)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		i = d
		j = aL
		k = bo
		l = c
		n = bp
		o = bq
		p = aM
		q = u
		r = t
		s = 8
		goto b
	}
	goto aM
aO:
	if uint32(d) <= uint32(x) {
		f = d
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c+20)))
	br = hy
	goto aP
aQ:
	m.StepsLeft = b - 1
	hA = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, x, d, c)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		i = d
		j = br
		k = x
		l = c
		n = cU
		o = X
		p = aj
		q = u
		r = t
		s = 9
		goto b
	}
	cV = hA
	goto aR
aS:
	hD = *(*int32)(unsafe.Add(a, uint32(X)))
	bs = base.B2i32(cV != 123)
	ax = hD
	goto aT
aU:
	if bs != 0 {
		cZ = bs
		aQ = x
		aR = ax
		bG = X
		bH = aj
		bI = u
		goto m
	}
	hF = base.B2i32(ax&1073741824 == 0)
	if ax&1073741824 == 0 {
		cZ = hF
		aQ = x
		aR = ax
		bG = X
		bH = aj
		bI = u
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+8)))
	hG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bt = base.B2i32(es == hG)
	bu = es
	goto aV
aW:
	et = hH
	goto aX
aY:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(h == 10) != 0 {
		goto dz
	}
	eu = bu
dA:
	bv = eu
	goto aZ
dz:
	m.StepsLeft = b - 1
	hJ = Fn3529(m, x, d, c)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		i = d
		j = bt
		k = x
		l = c
		n = bu
		o = X
		p = aj
		q = u
		r = t
		s = 10
		goto b
	}
	eu = hJ
	goto dA
a0:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x + bv
	bw = g + 28
	goto a1
a2:
	m.StepsLeft = b - 1
	hN = Fn3589(m, bw, d, 0, 8, c)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		i = d
		j = bw
		k = x
		l = c
		n = bv
		o = X
		p = aj
		q = u
		r = t
		s = 11
		goto b
	}
	Y = hN
	goto a3
a4:
	if !(Y < 0) {
		ev = *(*int32)(unsafe.Add(a, uint32(g)+28))
		I = ev
		Z = base.B2i32(uint32(d) <= uint32(ev))
		goto a5
	}
	Q = -401
	goto c
a6:
	if Z != 0 {
		cW = X
		cX = u
		goto l
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bx = hR
	goto a7
a8:
	m.StepsLeft = b - 1
	hT = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, I, d, c)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		i = d
		j = Y
		k = x
		l = c
		n = I
		o = bx
		p = Z
		q = u
		r = t
		s = 12
		goto b
	}
	by = hT
	goto a9
ba:
	hW = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aN = hW
	goto bb
bc:
	m.StepsLeft = b - 1
	hY = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, by, 11, c)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		i = d
		j = Y
		k = x
		l = c
		n = I
		o = by
		p = Z
		q = aN
		r = t
		s = 13
		goto b
	}
	bz = hY
	goto bd
be:
	h1 = base.B2i32(bz == 0)
	if bz == 0 {
		cW = h1
		cX = aN
		goto l
	}
	Q = -212
	goto c
bf:
	ew = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bA = ew
	ay = base.B2i32(ew == h3)
	goto bg
bh:
	ex = h4
	goto bi
bj:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(h == 14) != 0 {
		goto dB
	}
	ey = bA
dC:
	aO = ey
	goto bk
dB:
	m.StepsLeft = b - 1
	h6 = Fn3529(m, x, d, c)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		i = d
		j = Y
		k = x
		l = c
		n = I
		o = bA
		p = Z
		q = ay
		r = t
		s = 14
		goto b
	}
	ey = h6
	goto dC
bl:
	if Z != 0 {
		aP = x
		bF = aO
		goto e
	}
	h9 = base.B2i32(uint32(I) <= uint32(x+aO))
	if uint32(I) <= uint32(x+aO) {
		aP = x
		bF = h9
		goto e
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bB = ia
	goto bm
bn:
	m.StepsLeft = b - 1
	ic = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, I, d, c)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		i = d
		j = Y
		k = x
		l = c
		n = I
		o = bB
		p = Z
		q = ay
		r = t
		s = 15
		goto b
	}
	bC = ic
	goto bo
bp:
	ig = base.B2i32(bC != 125)
	if bC != 125 {
		aP = x
		bF = ig
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ih = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bD = ez
	bE = base.B2i32(ez == ih)
	goto bq
br:
	eA = ii
	goto bs
bt:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(h == 16) != 0 {
		goto dD
	}
	eB = bD
dE:
	cY = eB
	goto bu
dD:
	m.StepsLeft = b - 1
	ik = Fn3529(m, I, d, c)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		i = d
		j = Y
		k = bD
		l = c
		n = I
		o = bE
		p = Z
		q = ay
		r = t
		s = 16
		goto b
	}
	eB = ik
	goto dE
bv:
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	eC = 16
	*(*int32)(unsafe.Add(a, uint32(e+eC))) = Y
	*(*int32)(unsafe.Add(a, uint32(e+8))) = eC
	eD = cY + I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = eD
	f = eD
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aP
	f = d
	goto a
bx:
	if aR&536870912 == 0 {
		f = d
		goto a
	}
	bJ = g + 28
	goto by
bz:
	m.StepsLeft = b - 1
	iq = Fn3589(m, bJ, d, 0, 2, c)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		i = d
		j = bJ
		k = aQ
		l = c
		n = aR
		o = bG
		p = bH
		q = bI
		r = t
		s = 17
		goto b
	}
	bK = iq
	goto bA
bB:
	if bK < 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	eE = 16
	*(*int32)(unsafe.Add(a, uint32(e+8))) = eE
	it = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if it != aQ {
		goto dG
	}
	c0 = 0
dH:
	*(*int32)(unsafe.Add(a, uint32(e+eE))) = c0
	f = c0
	goto a
dF:
	Q = -200
	goto c
dG:
	c0 = bK
	goto dH
bD:
	if uint32(ak) <= uint32(aS) {
		f = ak
		goto a
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bL+5))))
	if iv&64 == 0 {
		f = ak
		goto a
	}
	bM = g + 28
	goto bE
bF:
	eG = 4
	m.StepsLeft = b - 1
	ix = Fn3589(m, bM, ak, eG, eG, c)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		i = ak
		j = bM
		k = aS
		l = c
		n = c1
		o = bL
		p = c2
		q = c3
		r = t
		s = 18
		goto b
	}
	aT = ix
	goto bG
bH:
	if aT < -1 {
		goto dI
	}
	if aT < 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	eH = 16
	*(*int32)(unsafe.Add(a, uint32(e+8))) = eH
	iA = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if iA != aS {
		goto dK
	}
	c4 = 0
dL:
	*(*int32)(unsafe.Add(a, uint32(e+eH))) = c4
	f = c4
	goto a
dI:
	Q = -211
	goto c
dJ:
	Q = -200
	goto c
dK:
	c4 = aT
	goto dL
bJ:
	if uint32(w) <= uint32(y) {
		f = w
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bN = iC
	goto bK
bL:
	m.StepsLeft = b - 1
	iE = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, y, w, c)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		i = w
		j = bN
		k = y
		l = c
		n = c5
		o = al
		p = aU
		q = am
		r = t
		s = 19
		goto b
	}
	c6 = iE
	goto bM
bN:
	if c6 != 123 {
		f = w
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 0 <= iH {
		f = w
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	iI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bO = base.B2i32(eJ == iI)
	bP = eJ
	goto bO
bP:
	eK = iJ
	goto bQ
bR:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(h == 20) != 0 {
		goto dM
	}
	eL = bP
dN:
	bQ = eL
	goto bS
dM:
	m.StepsLeft = b - 1
	iL = Fn3529(m, y, w, c)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		i = w
		j = bO
		k = y
		l = c
		n = bP
		o = al
		p = aU
		q = am
		r = t
		s = 20
		goto b
	}
	eL = iL
	goto dN
bT:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = y + bQ
	bR = g + 28
	goto bU
bV:
	m.StepsLeft = b - 1
	iP = Fn3590(m, bR, w, 11, c)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		i = w
		j = bR
		k = y
		l = c
		n = bQ
		o = al
		p = aU
		q = am
		r = t
		s = 21
		goto b
	}
	aa = iP
	goto bW
bX:
	if !(aa < 0) {
		eM = *(*int32)(unsafe.Add(a, uint32(g)+28))
		J = eM
		ab = base.B2i32(uint32(w) <= uint32(eM))
		goto bY
	}
	Q = -401
	goto c
bZ:
	if ab != 0 {
		bU = al
		af = am
		goto f
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bS = iT
	goto b0
b1:
	m.StepsLeft = b - 1
	iV = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, J, w, c)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		i = w
		j = aa
		k = y
		l = c
		n = J
		o = bS
		p = ab
		q = am
		r = t
		s = 22
		goto b
	}
	az = iV
	goto b2
b3:
	iY = *(*int32)(unsafe.Add(a, uint32(c+48)))
	bT = iY
	goto b4
b5:
	m.StepsLeft = b - 1
	i0 = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, az, 4, c)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		i = w
		j = aa
		k = y
		l = c
		n = J
		o = az
		p = ab
		q = bT
		r = t
		s = 23
		goto b
	}
	aA = i0
	goto b6
b7:
	i3 = base.B2i32(55 < uint32(az))
	if 55 < uint32(az) {
		bU = i3
		af = aA
		goto f
	}
	i4 = base.B2i32(aA == 0)
	if aA == 0 {
		bU = i4
		af = aA
		goto f
	}
	Q = -212
	goto c
b8:
	bV = bU
	eO = af
	goto b9
ca:
	eP = i5
	goto cb
cc:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(h == 24) != 0 {
		goto dO
	}
	eQ = bV
dP:
	aV = eQ
	goto cd
dO:
	m.StepsLeft = b - 1
	i9 = Fn3529(m, y, w, c)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		i = w
		j = aa
		k = y
		l = c
		n = J
		o = bV
		p = ab
		q = af
		r = t
		s = 24
		goto b
	}
	eQ = i9
	goto dP
ce:
	if ab != 0 {
		aW = y
		b0 = aV
		goto g
	}
	jc = base.B2i32(uint32(J) <= uint32(y+aV))
	if uint32(J) <= uint32(y+aV) {
		aW = y
		b0 = jc
		goto g
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bW = jd
	goto cf
cg:
	m.StepsLeft = b - 1
	jf = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, J, w, c)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		i = w
		j = aa
		k = y
		l = c
		n = J
		o = bW
		p = ab
		q = af
		r = t
		s = 25
		goto b
	}
	bX = jf
	goto ch
ci:
	ji = base.B2i32(bX != 125)
	if bX != 125 {
		aW = y
		b0 = ji
		goto g
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	jj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bY = eR
	bZ = base.B2i32(eR == jj)
	goto cj
ck:
	eS = jk
	goto cl
cm:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(h == 26) != 0 {
		goto dQ
	}
	eT = bY
dR:
	c7 = eT
	goto cn
dQ:
	m.StepsLeft = b - 1
	jm = Fn3529(m, J, w, c)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		i = w
		j = aa
		k = bY
		l = c
		n = J
		o = bZ
		p = ab
		q = af
		r = t
		s = 26
		goto b
	}
	eT = jm
	goto dR
co:
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aa
	eU = 8
	*(*int32)(unsafe.Add(a, uint32(e+eU))) = eU
	eV = c7 + J
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = eV
	f = eV
	goto a
cp:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aW
	f = w
	goto a
cr:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+3)))
	if jr&16 == 0 {
		f = aX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aY
	b2 = g + 28
	goto cs
ct:
	m.StepsLeft = b - 1
	jt = Fn3590(m, b2, aX, 3, c)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		i = aX
		j = b2
		k = c8
		l = c
		n = aY
		o = b1
		p = c9
		q = da
		r = t
		s = 27
		goto b
	}
	b3 = jt
	goto cu
cv:
	if 255 < uint32(b3) {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	eX = 8
	*(*int32)(unsafe.Add(a, uint32(e+eX))) = eX
	jw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if aY != jw {
		goto dT
	}
	db = 0
dU:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = db
	f = db
	goto a
dS:
	Q = -200
	goto c
dT:
	db = b3
	goto dU
cx:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = dd
	b6 = g + 28
	b7 = g + 16
	goto cy
cz:
	m.StepsLeft = b - 1
	jz = Fn3594(m, b6, b4, b5, b7)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		i = b4
		j = b5
		k = dc
		l = b6
		n = b7
		o = de
		p = df
		q = dg
		r = t
		s = 28
		goto b
	}
	b8 = jz
	goto cA
cB:
	if b8 < 0 {
		Q = b8
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b9 = e + 16
	jC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if eY == jC {
		f = b9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	*(*int32)(unsafe.Add(a, uint32(b9))) = eY
	f = b9
	goto a
cD:
	ag = eZ
	goto cE
cF:
	if ag != 0 {
		V = G
		dI = aZ
		dJ = ag
		goto c1
	}
	if aZ != 91 {
		f = G
		goto a
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	ca = base.B2i32(jF&1 == 0)
	goto cG
cH:
	if ca != 0 {
		cA = G
		a4 = ca
		a5 = ag
		goto h
	}
	jH = base.B2i32(uint32(G) <= uint32(B))
	if uint32(G) <= uint32(B) {
		cA = G
		a4 = jH
		a5 = ag
		goto h
	}
	jI = *(*int32)(unsafe.Add(a, uint32(A+20)))
	cb = jI
	goto cI
cJ:
	m.StepsLeft = b - 1
	jK = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, B, G, A)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		i = G
		j = an
		k = cb
		l = A
		n = B
		o = S
		p = ag
		q = ao
		r = ap
		s = 29
		goto b
	}
	cc = jK
	goto cK
cL:
	jN = base.B2i32(cc != 58)
	if cc != 58 {
		cA = G
		a4 = jN
		a5 = ag
		goto h
	}
	e0 = 12
	*(*int32)(unsafe.Add(a, uint32(e+e0))) = B
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 399431958586
	e1 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	jO = *(*int32)(unsafe.Add(a, uint32(A+e0)))
	cd = e1
	ce = base.B2i32(e1 == jO)
	goto cM
cN:
	e2 = jP
	goto cO
cP:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(h == 30) != 0 {
		goto dV
	}
	e3 = cd
dW:
	dh = e3
	goto cQ
dV:
	m.StepsLeft = b - 1
	jR = Fn3529(m, B, G, A)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		i = G
		j = an
		k = cd
		l = A
		n = B
		o = S
		p = ce
		q = ao
		r = ap
		s = 30
		goto b
	}
	e3 = jR
	goto dW
cR:
	e4 = dh + B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = e4
	cf = e4
	cg = g + 16
	goto cS
cT:
	jV = m.G1
	if jV == 2 {
		goto dX
	}
	e5 = z
	ch = cf
	di = S
	L = G
	P = A
	e6 = z
	dj = cg
	e7 = z
	e8 = z
	e9 = z
	fa = z
	fb = z
	fc = z
dY:
	kd = m.G1
	if kd == 2 {
		goto dZ
	}
	ah = z
d0:
	kk = m.G1
	if kk != 0 {
		goto d1
	}
	dk = base.B2i32(uint32(L) <= uint32(ch))
d2:
	kl = m.G1
	if kl == 0 {
		goto d3
	}
	fd = dk
	aB = e7
	aC = e8
	a0 = e9
	dl = fb
	dm = fc
d4:
	ci = fd
	H = ch
	fe = di
	a1 = e6
	T = dj
	ac = fa
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = m.G1
	if km != 0 {
		goto d6
	}
	cj = base.B2i32(ci == 0)
d7:
	kn = m.G1
	if kn == 0 {
		goto d8
	}
	dn = ci
	ck = cj
d9:
	kp = m.G1
	if ck != 0 {
		goto ea
	}
	fg = 1
eb:
	do = 0
	kq = m.G1
	if base.B2i32(kq == do)|base.B2i32(ah == do) != 0 {
		goto ec
	}
	fh = do
ed:
	if fh != 0 {
		goto ee
	}
	dp = dn
ef:
	kt = m.G1
	if kt == 0 {
		goto eg
	}
	dq = dp
	fi = ck
eh:
	ku = m.G1
	if ku == 0 {
		goto ei
	}
	cl = fi
ej:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(ah == 1) != 0 {
		goto ek
	}
	aD = a1
el:
	kz = m.G1
	if kz == 0 {
		goto em
	}
	cm = dq
	cn = cl
en:
	kB = m.G1
	if cn != 0 {
		goto eo
	}
	fl = 1
ep:
	if fl != 0 {
		goto eq
	}
	dr = cm
er:
	kF = m.G1
	if kF == 0 {
		goto es
	}
	co = dr
	U = cn
et:
	kH = m.G1
	if kH == 0 {
		goto eu
	}
	cp = co
ev:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(ah == 3) != 0 {
		goto ew
	}
	cq = ac
ex:
	kO = m.G1
	if kO == 0 {
		goto ey
	}
	ds = cp
	dt = H
	du = aD
	dv = T
	dw = cq
ez:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(ah == 4) != 0 {
		goto eA
	}
	fq = dv
eB:
	kT = m.G1
	if kT == 0 {
		dD = 1
		goto i
	}
	fr = ds
	ct = dt
	cu = du
	cv = fq
	cw = dw
eC:
	kU = m.G1
	if kU == 0 {
		goto eD
	}
	cx = fr
eE:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(ah == 5) != 0 {
		goto eF
	}
	a2 = ct
eG:
	kZ = m.G1
	if kZ == 0 {
		goto eH
	}
	aE = cx
	aF = a2
	a3 = cu
	cy = cv
	cz = cw
n:
	k1 = m.G1
	k2 = m.G1
	if k2 != 0 {
		goto eI
	}
	fs = base.B2i32(aE == a3)
eJ:
	if fs != 0 {
		goto eK
	}
	ft = 1
eL:
	if ft != 0 {
		goto eM
	}
	dx = aE
eN:
	k6 = m.G1
	if k6 == 0 {
		goto eO
	}
	fv = dx
	fw = aF
eP:
	dy = fv
	aG = fw
	dz = a3
	dA = cy
	dB = cz
o:
	k7 = m.G1
	if k7 == 0 {
		goto eQ
	}
eR:
	dC = aG
p:
	k9 = m.G1
	if k9 != 0 {
		goto eS
	}
	fx = 0
eT:
	fy = fx
eU:
	la = m.G1
	if la == 0 {
		dD = fy
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lk = m.G1
	if lk == 1 {
		i = G
		j = an
		k = cf
		l = A
		n = B
		o = S
		p = cg
		q = ao
		r = ap
		s = 31
		goto b
	}
	dE = dD
	goto cU
dX:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 52
	jZ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(K)))
	j1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	j3 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	j4 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	j5 = *(*int32)(unsafe.Add(a, uint32(K)+28))
	j6 = *(*int32)(unsafe.Add(a, uint32(K)+32))
	j7 = *(*int32)(unsafe.Add(a, uint32(K)+36))
	j8 = *(*int32)(unsafe.Add(a, uint32(K)+40))
	j9 = *(*int32)(unsafe.Add(a, uint32(K)+44))
	ka = *(*int32)(unsafe.Add(a, uint32(K)+48))
	kb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e5 = kc
	ch = kb
	di = j3
	L = j1
	P = j2
	e6 = j4
	dj = j0
	e7 = j5
	e8 = j6
	e9 = j7
	fa = j8
	fb = j9
	fc = ka
	goto dY
d:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = aw
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = dl
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = dm
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 52
	dD = 0
	goto i
dZ:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	ah = kj
	goto d0
d1:
	dk = e5
	goto d2
d3:
	if dk != 0 {
		dC = ch
		goto p
	}
	fd = 0
	aB = P + 12
	aC = P + 8
	a0 = P + 20
	dl = dj + 4
	dm = di + 16
	goto d4
d6:
	cj = fe
	goto d7
d8:
	if cj != 0 {
		dq = ci
		fi = cj
		goto eh
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aC)))
	ko = *(*int32)(unsafe.Add(a, uint32(aB)))
	dn = ff
	ck = base.B2i32(ff == ko)
	goto d9
ea:
	fg = kp
	goto eb
ec:
	fh = fg
	goto ed
ee:
	m.StepsLeft = b - 1
	kr = Fn3529(m, H, L, P)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		aq = dn
		ar = H
		as = ck
		at = a1
		au = T
		av = ac
		aw = 0
		goto d
	}
	dp = kr
	goto ef
eg:
	dy = 0
	aG = dp + H
	dz = a1
	dA = T
	dB = ac
	goto o
ei:
	kv = *(*int32)(unsafe.Add(a, uint32(a0)))
	cl = kv
	goto ej
ek:
	m.StepsLeft = b - 1
	kx = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, H, L, P)
	a = m.M
	b = m.StepsLeft
	fj = 1
	ky = m.G1
	if ky == fj {
		aq = dq
		ar = H
		as = cl
		at = a1
		au = T
		av = ac
		aw = fj
		goto d
	}
	aD = kx
	goto el
em:
	fk = *(*int32)(unsafe.Add(a, uint32(aC)))
	kA = *(*int32)(unsafe.Add(a, uint32(aB)))
	cm = fk
	cn = base.B2i32(fk == kA)
	goto en
eo:
	fl = kB
	goto ep
eq:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(ah == 2) != 0 {
		goto eV
	}
	fm = cm
eW:
	dr = fm
	goto er
eV:
	m.StepsLeft = b - 1
	kD = Fn3529(m, H, L, P)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		aq = cm
		ar = H
		as = cn
		at = aD
		au = T
		av = ac
		aw = 2
		goto d
	}
	fm = kD
	goto eW
es:
	kG = *(*int32)(unsafe.Add(a, uint32(T)))
	co = base.B2i32(aD != kG)
	U = dr + H
	goto et
eu:
	if co != 0 {
		fr = co
		ct = H
		cu = aD
		cv = T
		cw = ac
		goto eC
	}
	if !(uint32(L) <= uint32(U)) {
		kK = *(*int32)(unsafe.Add(a, uint32(a0)))
		cp = kK
		goto ev
	}
	kI = *(*int32)(unsafe.Add(a, uint32(aB)))
	kJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = kI
	aF = H
	a3 = kJ
	cy = T
	cz = ac
	goto n
ew:
	m.StepsLeft = b - 1
	kM = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, U, L, P)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		aq = cp
		ar = H
		as = U
		at = aD
		au = T
		av = ac
		aw = 3
		goto d
	}
	cq = kM
	goto ex
ey:
	cr = *(*int32)(unsafe.Add(a, uint32(aB)))
	cs = *(*int32)(unsafe.Add(a, uint32(aC)))
	fn = *(*int32)(unsafe.Add(a, uint32(dl)))
	fo = base.B2i32(fn != cq)
	if fn != cq {
		aE = cr
		aF = H
		a3 = cs
		cy = T
		cz = fo
		goto n
	}
	fp = 1
	kP = base.B2i32(cr == cs)
	if cr == cs {
		fy = fp
		goto eU
	}
	ds = cr
	dt = fp
	du = cs
	dv = kP
	dw = fo
	goto ez
eA:
	m.StepsLeft = b - 1
	kR = Fn3529(m, U, L, P)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		aq = ds
		ar = dt
		as = U
		at = du
		au = dv
		av = dw
		aw = 4
		goto d
	}
	fq = kR
	goto eB
eD:
	kV = *(*int32)(unsafe.Add(a, uint32(a0)))
	cx = kV
	goto eE
eF:
	m.StepsLeft = b - 1
	kX = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, ct, L, P)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		aq = cx
		ar = ct
		as = U
		at = cu
		au = cv
		av = cw
		aw = 5
		goto d
	}
	a2 = kX
	goto eG
eH:
	if a2 == 93 {
		dC = a2
		goto p
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	dy = base.B2i32(k0 == a2)
	aG = U
	dz = cu
	dA = cv
	dB = cw
	goto o
eI:
	fs = U
	goto eJ
eK:
	ft = k1
	goto eL
eM:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(ah == 6) != 0 {
		goto eX
	}
	fu = aE
eY:
	dx = fu
	goto eN
eX:
	m.StepsLeft = b - 1
	k4 = Fn3529(m, aF, L, P)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		aq = aE
		ar = aF
		as = U
		at = a3
		au = cy
		av = cz
		aw = 6
		goto d
	}
	fu = k4
	goto eY
eO:
	fv = 0
	fw = dx + aF
	goto eP
eQ:
	k8 = base.B2i32(uint32(aG) < uint32(L))
	if uint32(aG) < uint32(L) {
		ci = dy
		H = aG
		fe = k8
		a1 = dz
		T = dA
		ac = dB
		goto d5
	}
	goto eR
eS:
	fx = dC
	goto eT
cV:
	fz = 0
	dF = base.B2i32(dE == fz)
	if dF != fz {
		*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
		fA = dF
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 24
	f = dF
	goto a
cX:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(S+4))))
	fB = 0
	dG = base.B2i32(ln&64 == fB)
	if dG != fB {
		cB = dG
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 26
	f = dG
	goto a
cZ:
	dH = 0
	lp = m.G1
	if lp == 2 {
		goto eZ
	}
	cC = an
	fD = dH
e0:
	lw = m.G1
	if lw == 2 {
		goto e1
	}
	fE = dH
e2:
	lD = m.G1
	if lD == 0 {
		goto e3
	}
	a6 = fD
	fG = dH
e4:
	lG = m.G1
	if lG == 0 {
		goto e5
	}
e6:
	lJ = m.G1
	fI = 0
	if base.B2i32(lJ == fI)|base.B2i32(fE == fI) != 0 {
		goto e7
	}
j:
	lL = m.G1
	if lL == 0 {
		goto e8
	}
q:
	lV = m.G1
	if lV == 1 {
		i = cB
		j = an
		k = a4
		l = A
		n = B
		o = S
		p = a5
		q = ao
		r = ap
		s = 32
		goto b
	}
	goto c0
eZ:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 8
	lt = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(fC)))
	lv = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	cC = lu
	fD = lv
	goto e0
e9:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cC
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = a6
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 8
	goto q
e1:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	fE = lC
	goto e2
e3:
	lE = m.G0
	fF = lE - 16
	m.G0 = fF
	lF = *(*int32)(unsafe.Add(a, _consts[99]))
	a6 = fF
	fG = base.B2i32(lF == 2277)
	goto e4
e5:
	if fG != 0 {
		goto j
	}
	lH = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH+8)))
	fH = 18874368
	if lI&fH != fH {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 16868149
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn3592(m, cC, 16841036, a6)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto e9
	}
	goto j
e8:
	m.G0 = a6 + 16
	goto q
c2:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(S+4))))
	if lY&64 == 0 {
		f = V
		goto a
	}
	if uint32(V) <= uint32(B) {
		f = V
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(A+20)))
	cD = lZ
	goto c3
c4:
	m.StepsLeft = b - 1
	l5 = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, B, V, A)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		i = V
		j = cD
		k = dI
		l = A
		n = B
		o = S
		p = dJ
		q = ao
		r = ap
		s = 33
		goto b
	}
	cE = l5
	goto c5
c6:
	cF = dI
	fL = cE
	goto c7
c8:
	fM = l7
	goto c9
da:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(h == 34) != 0 {
		goto fa
	}
	fN = cF
fb:
	fO = fN
	goto db
fa:
	m.StepsLeft = b - 1
	mb = Fn3529(m, B, V, A)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		i = V
		j = cE
		k = cF
		l = A
		n = B
		o = S
		p = dJ
		q = ao
		r = ap
		s = 34
		goto b
	}
	fN = mb
	goto fb
dc:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	fP = fO + B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = fP
	fQ = fP
	goto dd
de:
	mf = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(a7))) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(e)))
	fR = mg
	goto df
dg:
	m.G0 = g + 32
	m.StepsLeft = b
	return Q
}
func Fn4114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, mH, mI, mJ, mK, mL, aa, mM, mN, mO, mP, mQ, mR, mS, mT, mU int32
	var mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, dr, E, cG int32
	var bw, eV, ik, il, cm, bx, by, bz, cn, bA, bB, co, bC, cp, cq, bD int32
	var bE, bF, bG, m8, m9, na, nb, nc, nd, ne, e, nf, ng, nh, ni, im int32
	var cH, bd, nj, ds, in, nk, dt, eW, eX, nl, io, ip, nm, nn, bH, aZ int32
	var iq, no, eY, du, ir, dv, eZ, dw, np, nq, is, nr, e0, ns, e1, it int32
	var cI, e2, e3, nt, e4, iu, a0, e5, e6, be, e7, nu, nv, nw, iv, iw int32
	var ix, e8, iy, iz, nx, ny, e9, f, cr, dx, fa, ai, c, dy, d, nz int32
	var iA, iB, iC, nA, iD, nB, dz, nC, iE, iF, fb, fc, fd, nD, fe, dA int32
	var iG, iH, nE, iI, iJ, nF, iK, iL, nG, cJ, dB, nH, dC, nI, iM, iN int32
	var dD, nJ, ff, cs, iO, nK, iP, nL, iQ, nM, aP, bf, iR, iS, iT, iU int32
	var iV, iW, iX, iY, J, ag, G, K, L, N, P, H, aQ, dE, iZ, aM int32
	var ao, ct, aR, aS, aT, nN, i0, fg, nO, nP, nQ, a1, nR, nS, dF, nT int32
	var i1, dG, i2, i3, i4, dH, bI, fh, fi, nU, nV, nW, aU, nX, nY, i5 int32
	var i6, dI, i7, fj, fk, nZ, ah, fl, fm, aq, n0, n1, a2, dJ, n2, i8 int32
	var i9, n3, n4, bJ, cK, bK, bg, bL, n5, ja, n6, jb, n7, n8, n9, oa int32
	var ob, cL, oc, od, oe, of, og, fn, fo, fp, fq, jc, oh, oi, oj, ok int32
	var ol, om, on, jd, oo, fr, je, op, jf, jg, fs, ft, oq, jh, dK, ji int32
	var or, os, jj, ot, ou, ov, ow, ox, oy, oz, cM, oA, oB, oC, jk, oD int32
	var fu, oE, fv, oF, jl, oG, oH, oI, oJ, oK, cN, oL, oM, oN, oO, oP int32
	var fw, fx, fy, fz, jm, oQ, oR, oS, oT, oU, oV, oW, jn, oX, fA, jo int32
	var oY, jp, jq, fB, fC, oZ, jr, dL, js, o0, o1, jt, o2, o3, o4, o5 int32
	var o6, o7, o8, cO, o9, pa, pb, ju, pc, cP, pd, dM, dN, pe, jv, pf int32
	var pg, dO, ph, pi, fD, al, dP, at, au, pj, dQ, pk, dR, pl, pm, pn int32
	var jw, jx, po, fE, pp, fF, dS, fG, dT, bM, pq, jy, a3, jz, dU, pr int32
	var dV, ps, pt, pu, fH, pv, cQ, jA, jB, jC, jD, jE, fI, aN, bN, pw int32
	var px, cR, jF, py, pz, pA, jG, pB, jH, pC, pD, dW, pE, pF, pG, dX int32
	var pH, pI, pJ, cu, pK, jI, fJ, pL, fK, pM, jJ, jK, fL, fM, pN, pO int32
	var pP, bO, pQ, jL, pR, pS, pT, jM, dY, dZ, pU, pV, pW, jN, pX, pY int32
	var jO, jP, aO, fN, pZ, aV, av, fO, bP, jQ, jR, p0, jS, jT, p1, jU int32
	var jV, p2, d0, cS, p3, jW, jX, jY, fP, bh, jZ, j0, p4, j1, p5, j2 int32
	var j3, d1, d2, d3, p6, p7, d4, p8, p9, qa, a4, aW, a5, a6, a7, a8 int32
	var a9, qb, j4, qc, j5, X, Y, bi, bj, aX, V, ab, ac, ad, ae, qd int32
	var j6, d5, cT, qe, j7, j8, qf, qg, bk, bQ, cU, bl, cv, qh, j9, qi int32
	var ka, qj, qk, ql, qm, qn, cV, qo, qp, qq, qr, qs, fQ, fR, fS, fT int32
	var kb, qt, qu, qv, qw, qx, qy, qz, kc, qA, fU, kd, qB, ke, kf, fV int32
	var fW, qC, kg, d6, kh, qD, qE, ki, qF, qG, qH, qI, qJ, qK, qL, cW int32
	var qM, qN, qO, kj, qP, fX, qQ, fY, qR, kk, qS, qT, qU, qV, qW, cX int32
	var qX, qY, qZ, q0, q1, fZ, f0, f1, f2, kl, q2, q3, q4, q5, q6, q7 int32
	var q8, km, q9, f3, kn, ra, ko, kp, f4, f5, rb, kq, d7, kr, rc, rd int32
	var ks, re, rf, rg, rh, ri, rj, rk, cY, rl, rm, rn, kt, ro, cZ, rp int32
	var d8, d9, rq, ku, rr, rs, ea, rt, ru, ax, f6, ap, ay, az, rv, eb int32
	var rw, ec, rx, ry, rz, kv, f7, rA, c0, rB, kw, rC, rD, rE, f8, rF int32
	var kx, bR, rG, rH, ed, ba, rI, rJ, rK, cw, rL, rM, rN, c1, rO, rP int32
	var rQ, rR, rS, rT, rU, rV, c2, rW, rX, rY, rZ, r0, r1, r2, ky, r3 int32
	var kz, r4, r5, kA, kB, r6, r7, r8, f9, r9, kC, kD, sa, sb, sc, sd int32
	var se, sf, sg, kE, sh, si, sj, sk, sl, sm, sn, so, sp, bm, sq, kF int32
	var sr, ss, kG, st, ee, c3, su, sv, sw, ga, sx, kH, sy, kI, F, R int32
	var O, gb, cx, kJ, ef, Z, gc, gd, kK, aj, ge, kL, S, gf, gg, gh int32
	var T, U, sz, kM, kN, sA, sB, sC, kO, kP, kQ, kR, sD, sE, eg, eh int32
	var gi, ei, gj, I, Q, sF, kS, am, an, W, gk, aA, bS, c4, ej, cy int32
	var cz, sG, sH, sI, bT, sJ, c5, sK, sL, ek, aB, sM, kT, kU, sN, sO int32
	var bU, c6, cA, bn, bo, sP, kV, sQ, kW, sR, sS, sT, sU, sV, c7, sW int32
	var sX, sY, sZ, s0, gl, gm, gn, gp, kX, s1, s2, s3, s4, s5, s6, s7 int32
	var kY, s8, gq, kZ, s9, k0, k1, gr, gs, ta, k2, el, k3, tb, tc, k4 int32
	var td, te, tf, tg, th, ti, tj, c8, tk, tl, tm, k5, tn, gt, to, gu int32
	var tp, k6, tq, tr, ts, tt, tu, c9, tv, tw, tx, ty, tz, gv, gw, gx int32
	var gy, k7, tA, tB, tC, tD, tE, tF, tG, k8, tH, gz, k9, tI, la, lb int32
	var gA, gB, tJ, lc, em, ld, tK, tL, le, tM, tN, tO, tP, tQ, tR, tS int32
	var da, tT, tU, tV, lf, tW, db, tX, en, eo, tY, lg, tZ, t0, ep, t1 int32
	var t2, gC, ar, eq, aD, aE, t3, er, t4, es, t5, t6, t7, lh, li, lj int32
	var t8, lk, gD, et, eu, bp, t9, ev, ll, lm, ln, cB, lo, ua, ew, ub int32
	var uc, ud, ex, ue, uf, ey, lp, lq, lr, aC, ez, ug, uh, dc, ls, ui int32
	var uj, uk, gE, ul, lt, um, un, eA, uo, up, uq, eB, ur, us, ut, cC int32
	var uu, lu, gF, uv, lv, lw, lx, gG, gH, uw, ux, uy, dd, uz, ly, uA int32
	var lz, lA, uB, lB, uC, eC, eD, gI, uD, uE, uF, lC, lD, lE, lF, uG int32
	var lG, lH, lI, de, lJ, gJ, gK, gL, gM, gN, gO, uH, lK, lL, gP, lM int32
	var gQ, df, gR, gS, gT, gU, uI, lN, lO, bq, lP, bV, lQ, lR, bW, bX int32
	var bY, bZ, b0, uJ, lS, lT, uK, uL, b1, dg, b2, br, cD, uM, lU, uN int32
	var lV, uO, uP, uQ, uR, uS, dh, uT, uU, uV, uW, uX, gV, gW, gX, gY int32
	var lW, uY, uZ, u0, u1, u2, u3, u4, lX, u5, gZ, lY, u6, lZ, l4, g0 int32
	var g1, u7, l5, eE, l6, u8, u9, l7, va, vb, vc, vd, ve, vf, vg, di int32
	var vh, vi, vj, l8, vk, g2, vl, eF, vm, l9, vn, vo, vp, vq, vr, dj int32
	var vs, vt, vu, vv, vw, g3, g4, g5, g6, ma, vx, vy, vz, vA, vB, vC int32
	var vD, mb, vE, g7, mc, vF, md, me, g8, g9, vG, mf, eG, mg, vH, vI int32
	var mh, vJ, vK, vL, vM, vN, vO, vP, dk, vQ, vR, vS, mi, vT, dl, vU int32
	var eH, eI, vV, mj, vW, vX, eJ, vY, vZ, aw, ha, bs, as, aF, eK, aG int32
	var aH, aI, aJ, aK, aL, v0, eL, v1, eM, v2, v3, v4, mk, aY, hb, v5 int32
	var ml, dm, bb, v6, mm, v7, v8, v9, hc, wa, b3, wb, wc, eN, bt, wd int32
	var we, wf, cE, wg, wh, wi, dn, wj, wk, wl, wm, wn, wo, wp, wq, do int32
	var wr, ws, wt, wu, wv, ww, wx, mn, wy, mo, wz, wA, mp, mq, wB, wC int32
	var wD, hd, wE, mr, ms, wF, wG, wH, wI, wJ, wK, wL, mt, wM, wN, wO int32
	var wP, wQ, wR, wS, wT, wU, cF, wV, mu, wW, wX, mv, wY, eO, eP, wZ int32
	var w0, w1, bu, b4, b5, b6, b7, b8, bc, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, w2, w3, mw, eQ, w4, he, w5, w6, w7, w8 int32
	var w9, mx, xa, xb, bv, eR, xc, xd, xe, xf, xg, xh, xi, dp, xj, hf int32
	var xk, hg, my, mz, mA, xl, xm, mB, xn, xo, xp, mC, xq, xr, xs, xt int32
	var xu, xv, xw, eS, xx, xy, xz, xA, xB, xC, mD, xD, xE, xF, xG, xH int32
	var mE, hh, hi, hj, hk, hl, hm, dq, hn, eT, ho, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx, hy, xI, xJ, mF, mG, hz, hA, hB, hC, eU, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var xK, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, id, ie, ig, ih, ii, xL, xM, ij, xN, xO, xP, g, h int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, xQ, xR, xS, xT, xU, xV, af, xW, xX, xY int32
	_, _ = w0, xp
	ak = 0
	mH = m.G1
	if mH == 2 {
		goto N
	}
	dr = l0
	E = l1
	cG = l2
	bw = l3
	eV = ak
	ik = ak
	il = ak
	cm = ak
	bx = ak
	by = ak
	bz = ak
	cn = ak
	bA = ak
	bB = ak
	co = ak
	bC = ak
	cp = ak
	cq = ak
	bD = ak
	bE = ak
	bF = ak
	bG = ak
O:
	m8 = m.G1
	if m8 == 2 {
		goto P
	}
	e = ak
Q:
	nf = m.G1
	if nf == 0 {
		goto R
	}
	cH = ik
	bd = il
S:
	nj = m.G1
	if nj == 0 {
		goto T
	}
	dt = dr
	eW = cG
	eX = eV
U:
	nl = m.G1
	io = 0
	if base.B2i32(nl == io)|base.B2i32(e == io) != 0 {
		goto V
	}
W:
	nn = m.G1
	if nn == 0 {
		goto X
	}
	bH = dt
	aZ = eW
	iq = eX
Y:
	no = m.G1
	if no == 0 {
		goto Z
	}
	dv = bw
	eZ = iq
	dw = cH
aa:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(e == 1) != 0 {
		goto ab
	}
	e0 = eZ
ac:
	ns = m.G1
	if ns == 0 {
		a0 = bH
		e5 = aZ
		e6 = dv
		be = e0
		e7 = dw
		goto k
	}
	e1 = bH
	it = aZ
	cI = dv
	e2 = e0
	e3 = dw
ad:
	nt = m.G1
	if nt == 0 {
		goto ae
	}
	iu = it
af:
	a0 = e1
	e5 = iu
	e6 = cI
	be = e2
	e7 = e3
k:
	nu = m.G1
	if nu == 0 {
		goto ag
	}
	f = e5
	cr = e6
	dx = e7
	fa = cm
	ai = cn
	c = co
	dy = cp
	d = cq
ah:
	nz = m.G1
	if nz == 0 {
		goto ai
	}
	iT = cr
	iU = be
	iV = dx
	iW = bd
	iX = fa
	iY = bx
	J = by
	ag = bz
	G = bA
	K = bB
	L = dy
	N = bD
	P = bE
aj:
	H = a0
	aQ = iT
	dE = iU
	iZ = iV
	aM = iW
	ao = iX
	ct = iY
	aR = bC
	aS = bF
	aT = bG
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nN = m.G1
	if nN == 0 {
		goto al
	}
	fg = iZ
am:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(e == 2) != 0 {
		goto an
	}
	a1 = dE
ao:
	nR = m.G1
	if nR == 0 {
		goto ap
	}
	dF = fg
aq:
	nT = m.G1
	if nT == 0 {
		goto ar
	}
	i3 = aQ
	i4 = dF
	dH = ct
as:
	bI = i3
	fh = a1
	fi = i4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(e == 3) != 0 {
		goto au
	}
	aU = fh
av:
	nX = m.G1
	if nX == 0 {
		goto aw
	}
	fj = bI
	fk = fi
ax:
	nZ = m.G1
	if nZ == 0 {
		goto ay
	}
	ah = fj
	fl = aU
	fm = fk
	aq = dH
l:
	n0 = m.G1
	if n0 == 0 {
		goto az
	}
	a2 = fl
	dJ = fm
aA:
	n2 = m.G1
	if n2 == 0 {
		goto aB
	}
	bJ = dJ
	cK = aM
	bK = aR
	bg = aS
	bL = aT
aC:
	n5 = m.G1
	if cK != 0 {
		goto aD
	}
	ja = 1
aE:
	if ja != 0 {
		goto aF
	}
	fv = cK
aG:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(e == 5) != 0 {
		goto aH
	}
	cP = fv
aI:
	pd = m.G1
	if pd == 0 {
		goto aJ
	}
	dM = bJ
	dN = bK
aK:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(e == 6) != 0 {
		goto aL
	}
	dO = dM
aM:
	ph = m.G1
	if ph == 0 {
		goto aN
	}
aO:
	fD = dO
	al = cP
	dP = dN
	at = bg
	au = bL
m:
	pj = m.G1
	if pj != 0 {
		goto aP
	}
	dQ = base.B2i32(uint32(ah) <= uint32(ao))
aQ:
	pk = m.G1
	if pk == 0 {
		goto aR
	}
	dR = dQ
aS:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(e == 7) != 0 {
		goto aT
	}
	jw = dR
aU:
	jx = jw
aV:
	po = m.G1
	if po == 0 {
		goto aW
	}
	dS = a2
	fG = jx
	dT = ao
	bM = dP
aX:
	pq = m.G1
	if pq == 0 {
		goto aY
	}
	jy = dS
aZ:
	a3 = jy
	jz = fG
	dU = dT
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = m.G1
	if pr != 0 {
		goto a1
	}
	dV = ah + a3
a2:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(e == 8) != 0 {
		goto a3
	}
	fH = dV
a4:
	pv = m.G1
	if pv == 0 {
		goto a5
	}
	jC = a3
	jD = fH
	jE = dU
a6:
	fI = jC
	aN = jD
	bN = jE
n:
	pw = m.G1
	px = m.G1
	if px != 0 {
		goto a7
	}
	cR = base.B2i32(G == 0)
a8:
	if cR != 0 {
		goto a9
	}
	jF = 1
ba:
	if jF != 0 {
		goto bb
	}
	jH = cR
bc:
	pC = m.G1
	if pC == 0 {
		goto bd
	}
	dW = jH
be:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(e == 10) != 0 {
		goto bf
	}
	dX = dW
bg:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(e == 11) != 0 {
		goto bh
	}
	cu = bN
bi:
	pK = m.G1
	if pK == 0 {
		goto bj
	}
	fL = dX
	fM = bM
bk:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(e == 12) != 0 {
		goto bl
	}
	bO = fL
bm:
	pQ = m.G1
	if pQ == 0 {
		goto bn
	}
	dY = cu
	dZ = fM
bo:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(e == 13) != 0 {
		goto bp
	}
	jN = dY
bq:
	pX = m.G1
	if pX != 0 {
		goto br
	}
	pY = *(*int32)(unsafe.Add(a, uint32(bO)))
	jO = base.B2i32(pY&3145728 == 2097152)
bs:
	jP = jN
	aO = dZ
	fN = jO
bt:
	pZ = m.G1
	if pZ == 0 {
		goto bu
	}
	d1 = fN
	d2 = jP
	d3 = aO
o:
	p6 = m.G1
	if p6 == 0 {
		goto bv
	}
	d4 = H
bw:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(e == 14) != 0 {
		goto bx
	}
by:
	qa = m.G1
	if qa == 0 {
		goto bz
	}
	a4 = d4
	aW = ah
	a5 = d1
	a6 = aN
	a7 = d2
	a8 = aq
	a9 = d3
b:
	qb = m.G1
	if aW != 0 {
		goto bA
	}
	j4 = 1
bB:
	if j4 == 0 {
		H = a4
		aQ = aW
		dE = a5
		iZ = a6
		aM = al
		ao = a7
		ct = a8
		aR = a9
		aS = at
		aT = au
		goto ak
	}
	qc = m.G1
	if qc != 0 {
		goto bC
	}
	j5 = f
bD:
	X = a4
	Y = j5
	bi = a5
	bj = a6
	aX = al
	V = a7
	ab = a8
	ac = a9
	ad = at
	ae = au
c:
	qd = m.G1
	if qd == 0 {
		goto bE
	}
	d5 = bi
	cT = bj
bF:
	qe = m.G1
	if qe == 0 {
		goto bG
	}
	bk = d5
	bQ = cT
	cU = aX
	bl = ag
	cv = ai
bH:
	qh = m.G1
	if cU != 0 {
		goto bI
	}
	j9 = 1
bJ:
	if j9 != 0 {
		goto bK
	}
	fY = cU
bL:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(e == 16) != 0 {
		goto bM
	}
	cZ = fY
bN:
	rp = m.G1
	if rp == 0 {
		goto bO
	}
	d8 = bQ
	d9 = cv
bP:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(e == 17) != 0 {
		goto bQ
	}
	ea = bk
bR:
	rt = m.G1
	if rt == 0 {
		goto bS
	}
bT:
	ax = ea
	f6 = d8
	ap = cZ
	ay = bl
	az = d9
p:
	rv = m.G1
	if rv != 0 {
		goto bU
	}
	eb = base.B2i32(uint32(Y) <= uint32(V))
bV:
	rw = m.G1
	if rw == 0 {
		goto bW
	}
	ec = eb
bX:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(e == 18) != 0 {
		goto bY
	}
	kv = ec
bZ:
	f7 = kv
b0:
	rA = m.G1
	if rA == 0 {
		goto b1
	}
	c0 = f7
b2:
	rB = m.G1
	if c0 != 0 {
		goto b3
	}
	kw = 1
b4:
	if kw != 0 {
		goto b5
	}
	bR = E
b6:
	rG = m.G1
	if rG == 0 {
		goto b7
	}
	ed = f
	ba = c0
b8:
	rI = m.G1
	if base.B2i32(rI == 0)|base.B2i32(e == 20) != 0 {
		goto b9
	}
	cw = ed
ca:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(e == 21) != 0 {
		goto cb
	}
	c1 = Y
cc:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(e == 22) != 0 {
		goto cd
	}
ce:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(e == 23) != 0 {
		goto cf
	}
	bm = c1
cg:
	sq = m.G1
	if sq == 0 {
		goto ch
	}
	ee = bR
	c3 = cw
ci:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(e == 24) != 0 {
		goto cj
	}
	ga = ee
ck:
	sx = m.G1
	if sx == 0 {
		goto cl
	}
	F = X
	R = ga
	O = c3
	gb = bm
	cx = ax
	kJ = ba
	ef = ap
	Z = V
	gc = ab
	gd = J
	kK = ay
	aj = az
	ge = G
	kL = K
	S = ac
	gf = L
	gg = N
	gh = P
	T = ad
	U = ae
cm:
	sz = m.G1
	if sz == 0 {
		goto cn
	}
	gi = gb
	ei = cx
	gj = kJ
	I = kK
	Q = kL
co:
	sF = m.G1
	if sF == 0 {
		goto cp
	}
	kS = ef
	am = ge
	an = gf
cq:
	W = gi
	gk = ei
	aA = gj
	bS = kS
	c4 = gc
	ej = gd
	cy = gg
	cz = gh
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(e == 25) != 0 {
		goto cs
	}
	bT = gk
ct:
	sJ = m.G1
	if sJ == 0 {
		goto cu
	}
	c5 = ej
cv:
	sK = m.G1
	if sK == 0 {
		goto cw
	}
	ek = bT
	aB = c4
cx:
	sM = m.G1
	if sM == 0 {
		goto cy
	}
	bU = ek
	c6 = bS
	cA = c5
	bn = cy
	bo = cz
cz:
	sP = m.G1
	if c6 != 0 {
		goto cA
	}
	kV = 1
cB:
	if kV != 0 {
		goto cC
	}
	gu = c6
cD:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(e == 27) != 0 {
		goto cE
	}
	db = gu
cF:
	tX = m.G1
	if tX == 0 {
		goto cG
	}
	en = bU
	eo = cA
cH:
	tY = m.G1
	if base.B2i32(tY == 0)|base.B2i32(e == 28) != 0 {
		goto cI
	}
	ep = en
cJ:
	t1 = m.G1
	if t1 == 0 {
		goto cK
	}
cL:
	gC = ep
	ar = db
	eq = eo
	aD = bn
	aE = bo
q:
	t3 = m.G1
	if t3 != 0 {
		goto cM
	}
	er = base.B2i32(uint32(W) <= uint32(aA))
cN:
	t4 = m.G1
	if t4 == 0 {
		goto cO
	}
	es = er
cP:
	t5 = m.G1
	if base.B2i32(t5 == 0)|base.B2i32(e == 29) != 0 {
		goto cQ
	}
	lh = aA
cR:
	li = es
	lj = lh
cS:
	t8 = m.G1
	if t8 == 0 {
		goto cT
	}
	et = li
	eu = lj
	bp = eq
cU:
	t9 = m.G1
	if t9 == 0 {
		goto cV
	}
	lm = et
	ln = eu
cW:
	cB = lm
	lo = ln
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ua = m.G1
	if ua != 0 {
		goto cY
	}
	ew = W + cB
cZ:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(e == 30) != 0 {
		goto c0
	}
	ex = ew
c1:
	ue = m.G1
	if ue == 0 {
		goto c2
	}
	lq = cB
	lr = ex
c3:
	aC = lq
	ez = lr
h:
	ug = m.G1
	uh = m.G1
	if uh != 0 {
		goto c4
	}
	dc = base.B2i32(I == 0)
c5:
	if dc != 0 {
		goto c6
	}
	ls = 1
c7:
	if ls != 0 {
		goto c8
	}
	lt = dc
c9:
	um = m.G1
	if um == 0 {
		goto da
	}
	eA = lt
db:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(e == 32) != 0 {
		goto dc
	}
	eB = eA
dd:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(e == 33) != 0 {
		goto de
	}
	cC = aB
df:
	uu = m.G1
	if uu == 0 {
		goto dg
	}
	gG = eB
	gH = bp
dh:
	uw = m.G1
	if base.B2i32(uw == 0)|base.B2i32(e == 34) != 0 {
		goto di
	}
	dd = gG
dj:
	uz = m.G1
	if uz == 0 {
		goto dk
	}
	eC = dd
	eD = cC
	gI = gH
dl:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(e == 35) != 0 {
		goto dm
	}
	lC = eC
dn:
	lD = lC
	lE = eD
	lF = gI
do:
	uG = m.G1
	if uG == 0 {
		goto dp
	}
	lH = W
	lI = lD
dq:
	de = lH
	lJ = aC
	gJ = lI
	gK = ar
	gL = lE
	gM = lF
	gN = aD
	gO = aE
dr:
	uH = m.G1
	if uH == 0 {
		goto ds
	}
	lL = lJ
dt:
	gP = de
	lM = lL
	gQ = gJ
	df = gK
	gR = gL
	gS = gM
	gT = gN
	gU = gO
du:
	uI = m.G1
	if uI == 0 {
		goto dv
	}
	lO = lM
dw:
	bq = gP
	lP = lO
	bV = gQ
	lQ = df
	lR = gR
	bW = gS
	bX = am
	bY = an
	bZ = gT
	b0 = gU
dx:
	uJ = m.G1
	if uJ == 0 {
		goto dy
	}
	b1 = lP
	dg = lQ
	b2 = Z
	br = lR
	cD = aj
dz:
	uM = m.G1
	if b2 != 0 {
		goto dA
	}
	lU = 1
dB:
	if lU != 0 {
		goto dC
	}
	eF = dg
dD:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(e == 37) != 0 {
		goto dE
	}
	dl = eF
dF:
	vU = m.G1
	if vU == 0 {
		goto dG
	}
	eH = b1
	eI = cD
dH:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(e == 38) != 0 {
		goto dI
	}
	eJ = eH
dJ:
	vY = m.G1
	if vY == 0 {
		goto dK
	}
dL:
	aw = bq
	ha = eJ
	bs = bV
	as = dl
	aF = b2
	eK = br
	aG = bW
	aH = eI
	aI = bX
	aJ = bY
	aK = bZ
	aL = b0
r:
	v0 = m.G1
	if v0 != 0 {
		goto dM
	}
	eL = base.B2i32(uint32(aw) <= uint32(bs))
dN:
	v1 = m.G1
	if v1 == 0 {
		goto dO
	}
	eM = eL
dP:
	v2 = m.G1
	if base.B2i32(v2 == 0)|base.B2i32(e == 39) != 0 {
		goto dQ
	}
	mk = bs
dR:
	aY = eM
	hb = mk
dS:
	v5 = m.G1
	if v5 == 0 {
		goto dT
	}
	dm = hb
	bb = eK
dU:
	v6 = m.G1
	if dm != 0 {
		goto dV
	}
	mm = 1
dW:
	if mm != 0 {
		goto dX
	}
	b3 = R
dY:
	wb = m.G1
	if wb == 0 {
		goto dZ
	}
	eN = O
	bt = dm
d0:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(e == 41) != 0 {
		goto d1
	}
	cE = eN
d2:
	wg = m.G1
	if base.B2i32(wg == 0)|base.B2i32(e == 42) != 0 {
		goto d3
	}
	dn = aw
d4:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(e == 43) != 0 {
		goto d5
	}
d6:
	wS = m.G1
	if base.B2i32(wS == 0)|base.B2i32(e == 44) != 0 {
		goto d7
	}
	cF = dn
d8:
	wV = m.G1
	if wV == 0 {
		goto d9
	}
	eO = b3
	eP = cE
ea:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(e == 45) != 0 {
		goto eb
	}
ec:
	bu = F
	b4 = eO
	b5 = eP
	b6 = cF
	b7 = aY
	b8 = bt
	bc = as
	b9 = aF
	ca = bb
	cb = aG
	cc = I
	cd = aH
	ce = aI
	cf = Q
	cg = S
	ch = aJ
	ci = aK
	cj = aL
	ck = T
	cl = U
e:
	w2 = m.G1
	if w2 == 0 {
		goto ed
	}
	eQ = bu
ee:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(e == 46) != 0 {
		goto ef
	}
eg:
	xH = m.G1
	if xH != 0 {
		goto eh
	}
	mE = bc
ei:
	hh = eQ
	hi = b4
	hj = b5
	hk = b6
	hl = mE
	hm = b8
	dq = bc
	hn = b9
	eT = ca
	ho = cb
	hp = cc
	hq = cd
	hr = ce
	hs = cf
	ht = cg
	hu = ch
	hv = ci
	hw = cj
	hx = ck
	hy = cl
s:
	xI = m.G1
	if xI == 0 {
		goto ej
	}
	mG = hh
ek:
	hz = mG
	hA = hi
	hB = hj
	hC = hk
	eU = hl
	hD = hm
	hE = dq
	hF = e
	hG = hn
	hH = eT
	hI = ho
	hJ = hp
	hK = hq
	hL = hr
	hM = hs
	hN = c
	hO = ht
	hP = hu
	hQ = d
	hR = hv
	hS = hw
	hT = hx
	hU = hy
t:
	xK = m.G1
	if xK == 0 {
		goto el
	}
	hV = hz
	hW = hA
	hX = hB
	hY = hC
	hZ = eU
	h0 = hD
	h1 = hE
	h2 = hF
	h3 = hG
	h4 = hH
	h5 = hI
	h6 = hJ
	h7 = hK
	h8 = hL
	h9 = hM
	ia = hN
	ib = hO
	ic = hP
	id = hQ
	ie = hR
	ig = hS
	ih = hT
	ii = hU
u:
	xL = m.G1
	if xL == 0 {
		goto em
	}
	ij = hV
en:
	xN = m.G1
	if base.B2i32(xN == 0)|base.B2i32(h2 == 47) != 0 {
		goto eo
	}
ep:
	xP = m.G1
	if xP == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 88
	mL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = *(*int32)(unsafe.Add(a, uint32(aa)))
	mN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	mQ = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	mR = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	mS = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	mT = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	mU = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	mV = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	mW = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	mX = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	mY = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	mZ = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	m0 = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	m1 = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	m2 = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	m3 = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	m6 = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	m7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dr = mM
	E = m7
	cG = mN
	bw = mO
	eV = mP
	ik = mQ
	il = mR
	cm = mS
	bx = mT
	by = mU
	bz = mV
	cn = mW
	bA = mX
	bB = mY
	co = mZ
	bC = m0
	cp = m1
	cq = m2
	bD = m3
	bE = m4
	bF = m5
	bG = m6
	goto O
a:
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = D
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 4
	xV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(af))) = g
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(af)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(af)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(af)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(af)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(af)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(af)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(af)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(af)+84)) = C
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + 88
	m.StepsLeft = b
	return 0
P:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	e = ne
	goto Q
R:
	ng = *(*int32)(unsafe.Add(a, _consts[0]))
	nh = *(*int32)(unsafe.Add(a, uint32(ng+8)))
	m.StepsLeft = b - 1
	ni = Fn4896(m, nh)
	a = m.M
	b = m.StepsLeft
	im = base.B2i32(ni != 0)
	cH = base.B2i32(im == 0)
	bd = im
	goto S
T:
	if cH != 0 {
		bH = dr
		aZ = cG
		iq = eV
		goto Y
	}
	ds = 2
	in = base.B2i32(cG == ds)
	if cG == ds {
		e1 = dr
		it = in
		cI = bw
		e2 = ds
		e3 = cH
		goto ad
	}
	nk = *(*int32)(unsafe.Add(a, _consts[35]))
	dt = nk
	eW = in
	eX = ds
	goto U
V:
	ip = 0
	m.StepsLeft = b - 1
	Fn1016(m, dt, 16820651, ip)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		g = dt
		h = E
		i = eW
		j = bw
		k = eX
		l = cH
		n = bd
		o = cm
		p = bx
		q = by
		r = bz
		s = cn
		t = bA
		u = bB
		v = co
		w = bC
		x = cp
		y = cq
		z = bD
		A = bE
		B = bF
		C = bG
		D = ip
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eY = 2
	du = int32(uint32(bw) >> 1)
	if (du^bw)&1048576 != 0 {
		hz = bH
		hA = E
		hB = aZ
		hC = bw
		eU = eY
		hD = du
		hE = bd
		hF = e
		hG = cm
		hH = bx
		hI = by
		hJ = bz
		hK = cn
		hL = bA
		hM = bB
		hN = co
		hO = bC
		hP = cp
		hQ = cq
		hR = bD
		hS = bE
		hT = bF
		hU = bG
		goto t
	}
	ir = base.B2i32(aZ == 2)
	if aZ == 2 {
		a0 = bH
		e5 = aZ
		e6 = ir
		be = eY
		e7 = du
		goto k
	}
	dv = ir
	eZ = eY
	dw = du
	goto aa
ab:
	m.StepsLeft = b - 1
	nq = Fn4115(m, aZ, bH)
	a = m.M
	b = m.StepsLeft
	is = 1
	nr = m.G1
	if nr == is {
		g = bH
		h = E
		i = aZ
		j = dv
		k = eZ
		l = dw
		n = bd
		o = cm
		p = bx
		q = by
		r = bz
		s = cn
		t = bA
		u = bB
		v = co
		w = bC
		x = cp
		y = cq
		z = bD
		A = bE
		B = bF
		C = bG
		D = is
		goto a
	}
	e0 = nq
	goto ac
ae:
	e4 = (cI ^ int32(uint32(cI)>>1)) & 1048576
	if e4 != 0 {
		hz = e1
		hA = E
		hB = e4
		hC = cI
		eU = e2
		hD = e3
		hE = bd
		hF = e
		hG = cm
		hH = bx
		hI = by
		hJ = bz
		hK = cn
		hL = bA
		hM = bB
		hN = co
		hO = bC
		hP = cp
		hQ = cq
		hR = bD
		hS = bE
		hT = bF
		hU = bG
		goto t
	}
	iu = e4
	goto af
ag:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(a0+71))))
	if nv&1 != 0 {
		goto er
	}
	if a0 == 0 {
		goto es
	}
	nw = *(*int32)(unsafe.Add(a, uint32(a0+68)))
	iv = nw & 16777215
et:
	iw = *(*int32)(unsafe.Add(a, uint32(E+8)))
	ix = 12
	e8 = E + ix
	iy = 1
	iz = *(*int32)(unsafe.Add(a, uint32(a0+ix)))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if nx&32 != 0 {
		goto eu
	}
	e9 = e8
ev:
	f = e9 + iw
	cr = iv
	dx = base.B2i32(iz != iy)
	fa = iz
	ai = e8
	c = e9
	dy = iy
	d = iw
	goto ah
er:
	m.StepsLeft = b
	return 2
es:
	iv = 0
	goto et
eu:
	ny = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = ny
	goto ev
ai:
	if dx != 0 {
		F = a0
		R = E
		O = f
		gb = cr
		cx = be
		kJ = dx
		ef = bd
		Z = fa
		gc = bx
		gd = by
		kK = bz
		aj = ai
		ge = bA
		kL = bB
		S = bC
		gf = dy
		gg = bD
		gh = bE
		T = bF
		U = bG
		goto cm
	}
	iA = 0
	if bd != 0 {
		fb = iA
		fc = iA
		fd = dy
		goto v
	}
	if be != 2 {
		goto ew
	}
	dz = 1
	nC = base.B2i32(cr == dz)
	if cr == dz {
		goto ex
	}
	iE = dz
ey:
	if cr == dz {
		goto ez
	}
	iF = 17208179
eA:
	fb = iF
	fc = iE
	fd = nC
v:
	nD = base.B2i32(d < 4)
	if d < 4 {
		ff = c
		cs = nD
		goto w
	}
	fe = c & 3
	if fe != 0 {
		goto eB
	}
	cJ = c
eC:
	dB = f - 3
	nH = base.B2i32(uint32(dB) <= uint32(cJ))
	if uint32(dB) <= uint32(cJ) {
		ff = cJ
		cs = nH
		goto w
	}
	dC = cJ
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nI = *(*int32)(unsafe.Add(a, uint32(dC)))
	iM = nI & -2139062144
	if iM != 0 {
		goto eE
	}
	dD = dC + 4
	nJ = base.B2i32(uint32(dD) < uint32(dB))
	if uint32(dD) < uint32(dB) {
		dC = dD
		goto eD
	}
	ff = dD
	cs = nJ
w:
	switch f - ff - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto eF
	default:
	}
eG:
	aP = 0
	bf = cs
d:
	iR = 2
	if aP != 0 {
		goto eH
	}
	iS = f
eI:
	iT = iS
	iU = aP
	iV = bf
	iW = iR
	iX = c
	iY = 1048576
	J = f - iR
	ag = f - 3
	G = fb
	K = fc
	L = fd
	N = f - 1
	P = a0 + 8
	goto aj
ew:
	iB = be + 12
	iC = *(*int32)(unsafe.Add(a, uint32(be)))
	if iC&8192 != 0 {
		goto eJ
	}
	iD = iB
eK:
	nB = *(*int32)(unsafe.Add(a, uint32(be+8)))
	fb = iD
	fc = nB
	fd = base.B2i32(iC&3145728 != 1048576)
	goto v
eJ:
	nA = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = nA
	goto eK
ex:
	iE = 3
	goto ey
ez:
	iF = 17208176
	goto eA
eB:
	dA = c - fe + 4
	switch fe - 2 {
	case 0:
		goto eL
	case 1:
		goto eM
	default:
	}
	iG = dA - 3
	iH = int32(*(*int8)(unsafe.Add(a, uint32(iG))))
	nE = base.B2i32(iH < 0)
	if iH < 0 {
		aP = iG
		bf = nE
		goto d
	}
eL:
	iI = dA - 2
	iJ = int32(*(*int8)(unsafe.Add(a, uint32(iI))))
	nF = base.B2i32(iJ < 0)
	if iJ < 0 {
		aP = iI
		bf = nF
		goto d
	}
eM:
	iK = dA - 1
	iL = int32(*(*int8)(unsafe.Add(a, uint32(iK))))
	nG = base.B2i32(iL < 0)
	if iL < 0 {
		aP = iK
		bf = nG
		goto d
	}
	cJ = dA
	goto eC
eE:
	iN = int32(uint32(base.I32_ctz(iM)) >> 3)
	aP = iN + dC
	bf = iN
	goto d
x:
	iQ = f - 1
	nM = int32(*(*int8)(unsafe.Add(a, uint32(iQ))))
	if nM < 0 {
		aP = iQ
		bf = cs
		goto d
	}
	goto eG
y:
	iP = f - 2
	nL = int32(*(*int8)(unsafe.Add(a, uint32(iP))))
	if nL < 0 {
		aP = iP
		bf = cs
		goto d
	}
	goto x
eF:
	iO = f - 3
	nK = int32(*(*int8)(unsafe.Add(a, uint32(iO))))
	if nK < 0 {
		aP = iO
		bf = cs
		goto d
	}
	goto y
eH:
	iS = aP
	goto eI
al:
	i0 = base.B2i32(uint32(f) <= uint32(aQ))
	if uint32(f) <= uint32(aQ) {
		X = H
		Y = aQ
		bi = dE
		bj = i0
		aX = aM
		V = ao
		ab = ct
		ac = aR
		ad = aS
		ae = aT
		goto c
	}
	fg = i0
	goto am
an:
	m.StepsLeft = b - 1
	nP = Fn637(m, aQ, f, H)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		g = H
		h = E
		i = f
		j = aQ
		k = dE
		l = fg
		n = aM
		o = ao
		p = ct
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = aR
		x = L
		y = d
		z = N
		A = P
		B = aS
		C = aT
		D = 2
		goto a
	}
	a1 = nP
	goto ao
ap:
	nS = base.B2i32(a1 < -1)
	if a1 < -1 {
		X = H
		Y = aQ
		bi = a1
		bj = nS
		aX = aM
		V = ao
		ab = ct
		ac = aR
		ad = aS
		ae = aT
		goto c
	}
	dF = base.B2i32(a1 <= 0)
	goto aq
ar:
	if dF != 0 {
		ah = aQ
		fl = a1
		fm = dF
		aq = ct
		goto l
	}
	i1 = 2097152
	dG = aQ + a1
	i2 = base.B2i32(uint32(f) <= uint32(dG))
	if uint32(f) <= uint32(dG) {
		X = H
		Y = dG
		bi = a1
		bj = i2
		aX = aM
		V = ao
		ab = i1
		ac = aR
		ad = aS
		ae = aT
		goto c
	}
	i3 = dG
	i4 = i2
	dH = i1
	goto as
au:
	m.StepsLeft = b - 1
	nV = Fn637(m, bI, f, H)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		g = H
		h = E
		i = f
		j = bI
		k = fh
		l = fi
		n = aM
		o = ao
		p = dH
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = aR
		x = L
		y = d
		z = N
		A = P
		B = aS
		C = aT
		D = 3
		goto a
	}
	aU = nV
	goto av
aw:
	nY = base.B2i32(aU < -1)
	if aU < -1 {
		X = H
		Y = bI
		bi = aU
		bj = nY
		aX = aM
		V = ao
		ab = dH
		ac = aR
		ad = aS
		ae = aT
		goto c
	}
	i5 = 0
	i6 = base.B2i32(i5 < aU)
	if i6 == i5 {
		goto eN
	}
	dI = bI + aU
	i7 = base.B2i32(uint32(dI) < uint32(f))
	if uint32(dI) < uint32(f) {
		bI = dI
		fh = aU
		fi = i7
		goto at
	}
	fj = dI
	fk = i7
	goto ax
eN:
	ah = bI
	fl = aU
	fm = i6
	aq = 2097152
	goto l
ay:
	X = H
	Y = fj
	bi = aU
	bj = fk
	aX = aM
	V = ao
	ab = 2097152
	ac = aR
	ad = aS
	ae = aT
	goto c
az:
	n1 = *(*int32)(unsafe.Add(a, uint32(P)))
	a2 = n1
	dJ = base.B2i32(aM != 2)
	goto aA
aB:
	if dJ != 0 {
		fD = dJ
		al = aM
		dP = aR
		at = aS
		au = aT
		goto m
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	i9 = i8 + 13
	n3 = *(*int32)(unsafe.Add(a, _consts[0]))
	n4 = *(*int32)(unsafe.Add(a, _consts[96]))
	bJ = i8
	cK = base.B2i32(base.B2i32(uint32(i9) < 321) == 0)
	bK = n4
	bg = n3
	bL = i9
	goto aC
aD:
	ja = n5
	goto aE
aF:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(e == 4) != 0 {
		goto eO
	}
	fu = cK
eP:
	oE = m.G1
	if oE == 0 {
		fD = bJ
		al = fu
		dP = bK
		at = bg
		au = bL
		goto m
	}
	fv = fu
	goto aG
eO:
	jb = 0
	n7 = m.G1
	if n7 == 2 {
		goto eQ
	}
	fn = bg
	fo = bK
	fp = 5
	fq = bL
	jc = jb
eR:
	oh = m.G1
	if oh == 2 {
		goto eS
	}
	jd = jb
eT:
	oo = m.G1
	if oo == 0 {
		goto eU
	}
	fs = fn
	ft = jc
eV:
	oq = m.G1
	jh = 0
	if base.B2i32(oq == jh)|base.B2i32(jd == jh) != 0 {
		goto eW
	}
	jj = fs
eX:
	ot = m.G1
	if ot == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	oD = m.G1
	if oD == 1 {
		g = H
		h = E
		i = f
		j = ah
		k = a2
		l = bJ
		n = cK
		o = ao
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = bK
		x = L
		y = d
		z = N
		A = P
		B = bg
		C = bL
		D = 4
		goto a
	}
	fu = jk
	goto eP
eQ:
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa - 20
	ob = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(ob)))
	oc = *(*int32)(unsafe.Add(a, uint32(cL)))
	od = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	of = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	og = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	fn = oc
	fo = od
	fp = oe
	fq = of
	jc = og
	goto eR
eZ:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = dK
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = fs
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = fq
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = ft
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 20
	jk = 0
	goto z
eS:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 4
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	jd = on
	goto eT
eU:
	fr = *(*int32)(unsafe.Add(a, uint32(fn+28)))
	if fr != 0 {
		goto e0
	}
	jf = fr
	jg = 0
e1:
	fs = jf
	ft = jg
	goto eV
e0:
	je = fr + 12
	op = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = je
	jg = op
	goto e1
eW:
	dK = 0
	ji = 1
	m.StepsLeft = b - 1
	or = Fn1438(m, ft, fo, fp, dK, dK, dK, ji, fq)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == ji {
		goto eZ
	}
	jj = or
	goto eX
eY:
	jk = jj
	goto z
aH:
	jl = 0
	oG = m.G1
	if oG == 2 {
		goto e2
	}
	fw = bg
	fx = bK
	fy = 8197
	fz = 20
	jm = jl
e3:
	oQ = m.G1
	if oQ == 2 {
		goto e4
	}
	jn = jl
e5:
	oX = m.G1
	if oX == 0 {
		goto e6
	}
	fB = fw
	fC = jm
e7:
	oZ = m.G1
	jr = 0
	if base.B2i32(oZ == jr)|base.B2i32(jn == jr) != 0 {
		goto e8
	}
	jt = fB
e9:
	o2 = m.G1
	if o2 == 0 {
		goto fa
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	pc = m.G1
	if pc == 1 {
		g = H
		h = E
		i = f
		j = ah
		k = a2
		l = bJ
		n = fv
		o = ao
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = bK
		x = L
		y = d
		z = N
		A = P
		B = bg
		C = bL
		D = 5
		goto a
	}
	cP = ju
	goto aI
e2:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 20
	oK = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = *(*int32)(unsafe.Add(a, uint32(cN)))
	oM = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	oP = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	fw = oL
	fx = oM
	fy = oN
	fz = oO
	jm = oP
	goto e3
fb:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = dL
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = fB
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = fz
	*(*int32)(unsafe.Add(a, uint32(cO)+16)) = fC
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 20
	ju = 0
	goto A
e4:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 4
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	jn = oW
	goto e5
e6:
	fA = *(*int32)(unsafe.Add(a, uint32(fw+28)))
	if fA != 0 {
		goto fc
	}
	jp = fA
	jq = 0
fd:
	fB = jp
	fC = jq
	goto e7
fc:
	jo = fA + 12
	oY = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = jo
	jq = oY
	goto fd
e8:
	dL = 0
	js = 1
	m.StepsLeft = b - 1
	o0 = Fn1438(m, fC, fx, fy, dL, dL, dL, js, fz)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == js {
		goto fb
	}
	jt = o0
	goto e9
fa:
	ju = jt
	goto A
aJ:
	*(*int32)(unsafe.Add(a, uint32(cP+16))) = bJ
	dM = bJ + 1
	dN = cP + 12
	goto aK
aL:
	jv = 1
	m.StepsLeft = b - 1
	pf = Fn1544(m, dM, jv)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == jv {
		g = H
		h = E
		i = f
		j = ah
		k = a2
		l = dM
		n = cP
		o = ao
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = dN
		x = L
		y = d
		z = N
		A = P
		B = bg
		C = bL
		D = 6
		goto a
	}
	dO = pf
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	pi = 0
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(pi)
	goto aO
aP:
	dQ = fD
	goto aQ
aR:
	if dQ != 0 {
		jx = dQ
		goto aV
	}
	dR = ah - ao
	goto aS
aT:
	m.StepsLeft = b - 1
	pm = Fn4020(m, al, ao, dR)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == 1 {
		g = H
		h = E
		i = f
		j = ah
		k = a2
		l = dR
		n = al
		o = ao
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = dP
		x = L
		y = d
		z = N
		A = P
		B = at
		C = au
		D = 7
		goto a
	}
	jw = pm
	goto aU
aW:
	fE = f - ah
	pp = base.B2i32(fE < a2)
	if fE < a2 {
		goto fe
	}
	fF = a2
ff:
	dS = fF
	fG = 1
	dT = base.B2i32(fF < 3)
	bM = pp
	goto aX
fe:
	fF = fE
	goto ff
aY:
	if dT != 0 {
		fI = dS
		aN = fG
		bN = dT
		goto n
	}
	jy = dS - 1
	goto aZ
a1:
	dV = jz
	goto a2
a3:
	m.StepsLeft = b - 1
	pt = Fn637(m, ah, dV, H)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		g = H
		h = E
		i = f
		j = ah
		k = a3
		l = dV
		n = al
		o = dU
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = bM
		x = L
		y = d
		z = N
		A = P
		B = at
		C = au
		D = 8
		goto a
	}
	fH = pt
	goto a4
a5:
	if fH < -1 {
		goto fg
	}
	cQ = 1
	jA = a3 - cQ
	jB = base.B2i32(3 < uint32(a3+cQ))
	if 3 < uint32(a3+cQ) {
		a3 = jA
		jz = cQ
		dU = jB
		goto a0
	}
	jC = jA
	jD = cQ
	jE = jB
	goto a6
fg:
	fI = a3
	aN = a3
	bN = dU
	goto n
a7:
	cR = fI
	goto a8
a9:
	jF = pw
	goto ba
bb:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(e == 9) != 0 {
		goto fh
	}
	jG = cR
fi:
	pB = m.G1
	if pB == 0 {
		jP = bN
		aO = bM
		fN = L
		goto bt
	}
	jH = jG
	goto bc
fh:
	m.StepsLeft = b - 1
	pz = Fn4020(m, al, G, K)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		g = H
		h = E
		i = f
		j = ah
		k = cR
		l = aN
		n = al
		o = bN
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = bM
		x = L
		y = d
		z = N
		A = P
		B = at
		C = au
		D = 9
		goto a
	}
	jG = pz
	goto fi
bd:
	pD = *(*int32)(unsafe.Add(a, _consts[96]))
	dW = pD
	goto be
bf:
	m.StepsLeft = b - 1
	pF = Fn3998(m, dW, ah, aN, H)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		g = H
		h = E
		i = f
		j = ah
		k = dW
		l = aN
		n = al
		o = bN
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = bM
		x = L
		y = d
		z = N
		A = P
		B = at
		C = au
		D = 10
		goto a
	}
	dX = pF
	goto bg
bh:
	m.StepsLeft = b - 1
	pI = Fn5057(m, dX)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		g = H
		h = E
		i = f
		j = ah
		k = dX
		l = aN
		n = al
		o = bN
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = bM
		x = L
		y = d
		z = N
		A = P
		B = at
		C = au
		D = 11
		goto a
	}
	cu = pI
	goto bi
bj:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	fJ = base.B2i32(jI&32 == 0)
	if jI&32 == 0 {
		goto fj
	}
	pL = *(*int32)(unsafe.Add(a, uint32(ai)))
	fK = pL
fk:
	pM = base.B2i32(fK != c)
	if fK != c {
		d1 = pM
		d2 = cu
		d3 = fJ
		goto o
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	jK = base.B2i32(d != jJ)
	if d != jJ {
		d1 = jK
		d2 = cu
		d3 = fJ
		goto o
	}
	fL = jK
	fM = fJ
	goto bk
fj:
	fK = ai
	goto fk
bl:
	m.StepsLeft = b - 1
	pO = Fn4115(m, cu, H)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		g = H
		h = E
		i = f
		j = ah
		k = fL
		l = aN
		n = al
		o = cu
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = fM
		x = L
		y = d
		z = N
		A = P
		B = at
		C = au
		D = 12
		goto a
	}
	bO = pO
	goto bm
bn:
	jL = bO + 12
	pR = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+1)))
	if pS&32 != 0 {
		goto fl
	}
	jM = jL
fm:
	dY = jM
	dZ = pR
	goto bo
fl:
	pT = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = pT
	goto fm
bp:
	m.StepsLeft = b - 1
	pV = Fn4020(m, al, dY, dZ)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		g = H
		h = E
		i = f
		j = ah
		k = bO
		l = aN
		n = al
		o = dY
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = dZ
		x = L
		y = d
		z = N
		A = P
		B = at
		C = au
		D = 13
		goto a
	}
	jN = pV
	goto bq
br:
	jO = bO
	goto bs
bu:
	if fN != 0 {
		goto fn
	}
	aV = aq
fo:
	av = ah + aN
	if f-av < 4 {
		bh = av
		goto B
	}
	fO = av & 3
	if fO != 0 {
		goto fp
	}
	d0 = av
fq:
	if uint32(ag) <= uint32(d0) {
		bh = d0
		goto B
	}
	cS = d0
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	jW = p3 & -2139062144
	jX = 0
	jY = base.B2i32(jW == jX)
	if jY == jX {
		goto fs
	}
	fP = cS + 4
	if uint32(fP) < uint32(ag) {
		cS = fP
		goto fr
	}
	bh = fP
B:
	jZ = f - bh
	switch jZ - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto ft
	default:
		X = H
		Y = f
		bi = bh
		bj = jZ
		aX = al
		V = av
		ab = aV
		ac = aO
		ad = at
		ae = au
		goto c
	}
fn:
	aV = 2097152
	goto fo
fp:
	bP = av - fO + 4
	switch fO - 2 {
	case 0:
		goto fu
	case 1:
		goto fv
	default:
	}
	jQ = bP - 3
	jR = int32(*(*int8)(unsafe.Add(a, uint32(jQ))))
	p0 = base.B2i32(jR < 0)
	if jR < 0 {
		a4 = H
		aW = jQ
		a5 = bP
		a6 = p0
		a7 = av
		a8 = aV
		a9 = aO
		goto b
	}
fu:
	jS = bP - 2
	jT = int32(*(*int8)(unsafe.Add(a, uint32(jS))))
	p1 = base.B2i32(jT < 0)
	if jT < 0 {
		a4 = H
		aW = jS
		a5 = bP
		a6 = p1
		a7 = av
		a8 = aV
		a9 = aO
		goto b
	}
fv:
	jU = bP - 1
	jV = int32(*(*int8)(unsafe.Add(a, uint32(jU))))
	p2 = base.B2i32(jV < 0)
	if jV < 0 {
		a4 = H
		aW = jU
		a5 = bP
		a6 = p2
		a7 = av
		a8 = aV
		a9 = aO
		goto b
	}
	d0 = bP
	goto fq
fs:
	a4 = H
	aW = cS + int32(uint32(base.I32_ctz(jW))>>3)
	a5 = cS
	a6 = jY
	a7 = av
	a8 = aV
	a9 = aO
	goto b
C:
	j2 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	j3 = base.B2i32(j2 < 0)
	if j2 < 0 {
		a4 = H
		aW = N
		a5 = bh
		a6 = j3
		a7 = av
		a8 = aV
		a9 = aO
		goto b
	}
	X = H
	Y = f
	bi = bh
	bj = j3
	aX = al
	V = av
	ab = aV
	ac = aO
	ad = at
	ae = au
	goto c
D:
	j1 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	p5 = base.B2i32(j1 < 0)
	if j1 < 0 {
		a4 = H
		aW = J
		a5 = bh
		a6 = p5
		a7 = av
		a8 = aV
		a9 = aO
		goto b
	}
	goto C
ft:
	j0 = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	p4 = base.B2i32(j0 < 0)
	if j0 < 0 {
		a4 = H
		aW = ag
		a5 = bh
		a6 = p4
		a7 = av
		a8 = aV
		a9 = aO
		goto b
	}
	goto D
bv:
	p7 = *(*int32)(unsafe.Add(a, _consts[100]))
	d4 = p7
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn1016(m, d4, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		g = d4
		h = E
		i = f
		j = ah
		k = d1
		l = aN
		n = al
		o = d2
		p = aq
		q = J
		r = ag
		s = ai
		t = G
		u = K
		v = c
		w = d3
		x = L
		y = d
		z = N
		A = P
		B = at
		C = au
		D = 14
		goto a
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	j4 = qb
	goto bB
bC:
	j5 = aW
	goto bD
bE:
	j6 = 2
	d5 = j6
	cT = base.B2i32(aX != j6)
	goto bF
bG:
	if cT != 0 {
		ax = d5
		f6 = cT
		ap = aX
		ay = ag
		az = ai
		goto p
	}
	if f != Y {
		j7 = *(*int32)(unsafe.Add(a, uint32(E+8)))
		j8 = j7 + 13
		qf = *(*int32)(unsafe.Add(a, _consts[96]))
		qg = *(*int32)(unsafe.Add(a, _consts[0]))
		bk = j7
		bQ = qg
		cU = base.B2i32(base.B2i32(uint32(j8) < 321) == 0)
		bl = qf
		cv = j8
		goto bH
	}
	hh = X
	hi = E
	hj = f
	hk = Y
	hl = d5
	hm = cT
	dq = E
	hn = V
	eT = ab
	ho = J
	hp = ag
	hq = ai
	hr = G
	hs = K
	ht = ac
	hu = L
	hv = N
	hw = P
	hx = ad
	hy = ae
	goto s
bI:
	j9 = qh
	goto bJ
bK:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(e == 15) != 0 {
		goto fw
	}
	fX = cU
fx:
	qQ = m.G1
	if qQ == 0 {
		ax = bk
		f6 = bQ
		ap = fX
		ay = bl
		az = cv
		goto p
	}
	fY = fX
	goto bL
fw:
	ka = 0
	qj = m.G1
	if qj == 2 {
		goto fy
	}
	fQ = bQ
	fR = bl
	fS = 5
	fT = cv
	kb = ka
fz:
	qt = m.G1
	if qt == 2 {
		goto fA
	}
	kc = ka
fB:
	qA = m.G1
	if qA == 0 {
		goto fC
	}
	fV = fQ
	fW = kb
fD:
	qC = m.G1
	kg = 0
	if base.B2i32(qC == kg)|base.B2i32(kc == kg) != 0 {
		goto fE
	}
	ki = fV
fF:
	qF = m.G1
	if qF == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	qP = m.G1
	if qP == 1 {
		g = X
		h = E
		i = f
		j = Y
		k = bk
		l = bQ
		n = cU
		o = V
		p = ab
		q = J
		r = bl
		s = cv
		t = G
		u = K
		v = c
		w = ac
		x = L
		y = d
		z = N
		A = P
		B = ad
		C = ae
		D = 15
		goto a
	}
	fX = kj
	goto fx
fy:
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm - 20
	qn = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(qn)))
	qo = *(*int32)(unsafe.Add(a, uint32(cV)))
	qp = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	qq = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	qr = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	qs = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	fQ = qo
	fR = qp
	fS = qq
	fT = qr
	kb = qs
	goto fz
fH:
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = d6
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 4
	qL = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = fV
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fR
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = fS
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = fT
	*(*int32)(unsafe.Add(a, uint32(cW)+16)) = fW
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 20
	kj = 0
	goto E
fA:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 4
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	kc = qz
	goto fB
fC:
	fU = *(*int32)(unsafe.Add(a, uint32(fQ+28)))
	if fU != 0 {
		goto fI
	}
	ke = fU
	kf = 0
fJ:
	fV = ke
	fW = kf
	goto fD
fI:
	kd = fU + 12
	qB = *(*int32)(unsafe.Add(a, uint32(kd)))
	ke = kd
	kf = qB
	goto fJ
fE:
	d6 = 0
	kh = 1
	m.StepsLeft = b - 1
	qD = Fn1438(m, fW, fR, fS, d6, d6, d6, kh, fT)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == kh {
		goto fH
	}
	ki = qD
	goto fF
fG:
	kj = ki
	goto E
bM:
	kk = 0
	qS = m.G1
	if qS == 2 {
		goto fK
	}
	fZ = bQ
	f0 = bl
	f1 = 8197
	f2 = 20
	kl = kk
fL:
	q2 = m.G1
	if q2 == 2 {
		goto fM
	}
	km = kk
fN:
	q9 = m.G1
	if q9 == 0 {
		goto fO
	}
	f4 = fZ
	f5 = kl
fP:
	rb = m.G1
	kq = 0
	if base.B2i32(rb == kq)|base.B2i32(km == kq) != 0 {
		goto fQ
	}
	ks = f4
fR:
	re = m.G1
	if re == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ro = m.G1
	if ro == 1 {
		g = X
		h = E
		i = f
		j = Y
		k = bk
		l = bQ
		n = fY
		o = V
		p = ab
		q = J
		r = bl
		s = cv
		t = G
		u = K
		v = c
		w = ac
		x = L
		y = d
		z = N
		A = P
		B = ad
		C = ae
		D = 16
		goto a
	}
	cZ = kt
	goto bN
fK:
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV - 20
	qW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qX = *(*int32)(unsafe.Add(a, uint32(cX)))
	qY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	q0 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	q1 = *(*int32)(unsafe.Add(a, uint32(cX)+16))
	fZ = qX
	f0 = qY
	f1 = qZ
	f2 = q0
	kl = q1
	goto fL
fT:
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = d7
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 4
	rk = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = f4
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = f0
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(cY)+16)) = f5
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn + 20
	kt = 0
	goto F
fM:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 4
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	km = q8
	goto fN
fO:
	f3 = *(*int32)(unsafe.Add(a, uint32(fZ+28)))
	if f3 != 0 {
		goto fU
	}
	ko = f3
	kp = 0
fV:
	f4 = ko
	f5 = kp
	goto fP
fU:
	kn = f3 + 12
	ra = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = kn
	kp = ra
	goto fV
fQ:
	d7 = 0
	kr = 1
	m.StepsLeft = b - 1
	rc = Fn1438(m, f5, f0, f1, d7, d7, d7, kr, f2)
	a = m.M
	b = m.StepsLeft
	rd = m.G1
	if rd == kr {
		goto fT
	}
	ks = rc
	goto fR
fS:
	kt = ks
	goto F
bO:
	*(*int32)(unsafe.Add(a, uint32(cZ+16))) = bk
	d8 = bk + 1
	d9 = cZ + 12
	goto bP
bQ:
	ku = 1
	m.StepsLeft = b - 1
	rr = Fn1544(m, d8, ku)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == ku {
		g = X
		h = E
		i = f
		j = Y
		k = bk
		l = d8
		n = cZ
		o = V
		p = ab
		q = J
		r = bl
		s = d9
		t = G
		u = K
		v = c
		w = ac
		x = L
		y = d
		z = N
		A = P
		B = ad
		C = ae
		D = 17
		goto a
	}
	ea = rr
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	ru = 0
	*(*uint8)(unsafe.Add(a, uint32(ea))) = uint8(ru)
	goto bT
bU:
	eb = f6
	goto bV
bW:
	if eb != 0 {
		f7 = eb
		goto b0
	}
	ec = Y - V
	goto bX
bY:
	m.StepsLeft = b - 1
	ry = Fn4020(m, ap, V, ec)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		g = X
		h = E
		i = f
		j = Y
		k = ax
		l = ec
		n = ap
		o = V
		p = ab
		q = J
		r = ay
		s = az
		t = G
		u = K
		v = c
		w = ac
		x = L
		y = d
		z = N
		A = P
		B = ad
		C = ae
		D = 18
		goto a
	}
	kv = ry
	goto bZ
b1:
	if uint32(f) <= uint32(Y) {
		bu = X
		b4 = E
		b5 = f
		b6 = Y
		b7 = ax
		b8 = f7
		bc = ap
		b9 = V
		ca = ab
		cb = J
		cc = ay
		cd = az
		ce = G
		cf = K
		cg = ac
		ch = L
		ci = N
		cj = P
		ck = ad
		cl = ae
		goto e
	}
	c0 = base.B2i32(G == 0)
	goto b2
b3:
	kw = rB
	goto b4
b5:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(e == 19) != 0 {
		goto fW
	}
	f8 = E
fX:
	rF = m.G1
	if rF == 0 {
		goto fY
	}
	bR = f8
	goto b6
fW:
	m.StepsLeft = b - 1
	rD = Fn4020(m, ap, G, K)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == 1 {
		g = X
		h = E
		i = f
		j = Y
		k = ax
		l = c0
		n = ap
		o = V
		p = ab
		q = J
		r = ay
		s = az
		t = G
		u = K
		v = c
		w = ac
		x = L
		y = d
		z = N
		A = P
		B = ad
		C = ae
		D = 19
		goto a
	}
	f8 = rD
	goto fX
fY:
	if L != 0 {
		goto fZ
	}
	kx = ab
f0:
	bu = X
	b4 = f8
	b5 = f
	b6 = Y
	b7 = ax
	b8 = c0
	bc = ap
	b9 = V
	ca = kx
	cb = J
	cc = ay
	cd = az
	ce = G
	cf = K
	cg = ac
	ch = L
	ci = N
	cj = P
	ck = ad
	cl = ae
	goto e
fZ:
	kx = 2097152
	goto f0
b7:
	rH = *(*int32)(unsafe.Add(a, _consts[96]))
	ed = f - Y
	ba = rH
	goto b8
b9:
	m.StepsLeft = b - 1
	rJ = Fn3998(m, ba, Y, ed, X)
	a = m.M
	b = m.StepsLeft
	rK = m.G1
	if rK == 1 {
		g = X
		h = bR
		i = ed
		j = Y
		k = ax
		l = ba
		n = ap
		o = V
		p = ab
		q = J
		r = ay
		s = az
		t = G
		u = K
		v = c
		w = ac
		x = L
		y = d
		z = N
		A = P
		B = ad
		C = ae
		D = 20
		goto a
	}
	cw = rJ
	goto ca
cb:
	m.StepsLeft = b - 1
	rM = Fn5057(m, cw)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		g = X
		h = bR
		i = cw
		j = Y
		k = ax
		l = ba
		n = ap
		o = V
		p = ab
		q = J
		r = ay
		s = az
		t = G
		u = K
		v = c
		w = ac
		x = L
		y = d
		z = N
		A = P
		B = ad
		C = ae
		D = 21
		goto a
	}
	c1 = rM
	goto cc
cd:
	rP = m.G1
	if rP == 2 {
		goto f1
	}
	c2 = bR
f2:
	rW = m.G1
	if rW == 2 {
		goto f3
	}
	ky = 0
f4:
	r3 = m.G1
	if r3 == 0 {
		goto f5
	}
	kB = c
f6:
	r6 = m.G1
	if r6 == 0 {
		goto f7
	}
	f9 = c2
f8:
	r9 = m.G1
	kC = 0
	if base.B2i32(r9 == kC)|base.B2i32(ky == kC) != 0 {
		goto f9
	}
ga:
	sb = m.G1
	if sb == 0 {
		goto gb
	}
G:
	sm = m.G1
	if sm == 1 {
		g = X
		h = bR
		i = cw
		j = c1
		k = ax
		l = ba
		n = ap
		o = V
		p = ab
		q = J
		r = ay
		s = az
		t = G
		u = K
		v = c
		w = ac
		x = L
		y = d
		z = N
		A = P
		B = ad
		C = ae
		D = 22
		goto a
	}
	goto ce
f1:
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS - 4
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	c2 = rV
	goto f2
gc:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = kD
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	kE = 4
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + kE
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = f9
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + kE
	goto G
f3:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 4
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	ky = r2
	goto f4
f5:
	kz = c2 + 12
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+1)))
	if r4&32 != 0 {
		goto gd
	}
	kA = kz
ge:
	kB = base.B2i32(kA != c)
	goto f6
gd:
	r5 = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = r5
	goto ge
f7:
	if kB == 0 {
		goto gf
	}
gg:
	r8 = *(*int32)(unsafe.Add(a, _consts[100]))
	f9 = r8
	goto f8
gf:
	r7 = *(*int32)(unsafe.Add(a, uint32(c2+8)))
	if d == r7 {
		goto G
	}
	goto gg
f9:
	kD = 0
	m.StepsLeft = b - 1
	Fn1016(m, f9, 16859807, kD)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == 1 {
		goto gc
	}
	goto ga
gb:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.StepsLeft = b - 1
	so = Fn4115(m, c1, X)
	a = m.M
	b = m.StepsLeft
	sp = m.G1
	if sp == 1 {
		g = X
		h = bR
		i = cw
		j = c1
		k = ax
		l = ba
		n = ap
		o = V
		p = ab
		q = J
		r = ay
		s = az
		t = G
		u = K
		v = c
		w = ac
		x = L
		y = d
		z = N
		A = P
		B = ad
		C = ae
		D = 23
		goto a
	}
	bm = so
	goto cg
ch:
	kF = bm + 12
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if sr&32 != 0 {
		goto gh
	}
	kG = kF
gi:
	st = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	ee = st
	c3 = kG
	goto ci
gh:
	ss = *(*int32)(unsafe.Add(a, uint32(kF)))
	kG = ss
	goto gi
cj:
	m.StepsLeft = b - 1
	sv = Fn4020(m, ap, c3, ee)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		g = X
		h = ee
		i = c3
		j = bm
		k = ax
		l = ba
		n = ap
		o = V
		p = ab
		q = J
		r = ay
		s = az
		t = G
		u = K
		v = c
		w = ac
		x = L
		y = d
		z = N
		A = P
		B = ad
		C = ae
		D = 24
		goto a
	}
	ga = sv
	goto ck
cl:
	kH = 2097152
	sy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if sy&3145728 == kH {
		goto gj
	}
	kI = ab
gk:
	bu = X
	b4 = ga
	b5 = c3
	b6 = bm
	b7 = ax
	b8 = ba
	bc = ap
	b9 = V
	ca = kI
	cb = J
	cc = ay
	cd = az
	ce = G
	cf = K
	cg = ac
	ch = L
	ci = N
	cj = P
	ck = ad
	cl = ae
	goto e
gj:
	kI = kH
	goto gk
cn:
	kM = 0
	if ef != 0 {
		eg = kM
		eh = kM
		goto i
	}
	if cx != 2 {
		goto gl
	}
	kP = 3
	kQ = gb - kP
	if uint32(kP) < uint32(kQ) {
		goto gm
	}
	kR = kQ << 2
	sD = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[101])))
	sE = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[102])))
	eg = sD
	eh = sE
i:
	gi = c
	ei = base.B2i32(uint32(O) <= uint32(c))
	gj = c
	I = eh
	Q = eg
	goto co
gl:
	kN = cx + 12
	sA = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+1)))
	if sB&32 != 0 {
		goto gn
	}
	kO = kN
gp:
	eg = sA
	eh = kO
	goto i
gn:
	sC = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = sC
	goto gp
gm:
	eg = 1
	eh = 17208192
	goto i
cp:
	if ei != 0 {
		bq = gi
		lP = ei
		bV = gj
		lQ = ef
		lR = gc
		bW = gd
		bX = ge
		bY = gf
		bZ = gg
		b0 = gh
		goto dx
	}
	kS = 2
	am = Z << 1
	an = F + 8
	goto cq
cs:
	m.StepsLeft = b - 1
	sH = Fn637(m, W, O, F)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == 1 {
		g = F
		h = R
		i = O
		j = W
		k = gk
		l = aA
		n = bS
		o = Z
		p = c4
		q = ej
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = cy
		A = cz
		B = T
		C = U
		D = 25
		goto a
	}
	bT = sH
	goto ct
cu:
	if bT < -1 {
		gP = W
		lM = bT
		gQ = aA
		df = bS
		gR = c4
		gS = ej
		gT = cy
		gU = cz
		goto du
	}
	c5 = base.B2i32(bT <= 0)
	goto cv
cw:
	if c5 != 0 {
		sL = *(*int32)(unsafe.Add(a, uint32(an)))
		ek = base.B2i32(bS != 2)
		aB = sL
		goto cx
	}
	de = W + bT
	lJ = bT
	gJ = aA
	gK = bS
	gL = c4
	gM = c5
	gN = cy
	gO = cz
	goto dr
cy:
	if ek != 0 {
		gC = ek
		ar = bS
		eq = c5
		aD = cy
		aE = cz
		goto q
	}
	kT = *(*int32)(unsafe.Add(a, uint32(R+8)))
	kU = kT + 13
	sN = *(*int32)(unsafe.Add(a, _consts[0]))
	sO = *(*int32)(unsafe.Add(a, _consts[96]))
	bU = kT
	c6 = base.B2i32(base.B2i32(uint32(kU) < 321) == 0)
	cA = kU
	bn = sO
	bo = sN
	goto cz
cA:
	kV = sP
	goto cB
cC:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(e == 26) != 0 {
		goto gq
	}
	gt = c6
gr:
	to = m.G1
	if to == 0 {
		gC = bU
		ar = gt
		eq = cA
		aD = bn
		aE = bo
		goto q
	}
	gu = gt
	goto cD
gq:
	kW = 0
	sR = m.G1
	if sR == 2 {
		goto gs
	}
	gl = bo
	gm = bn
	gn = 5
	gp = cA
	kX = kW
gt:
	s1 = m.G1
	if s1 == 2 {
		goto gu
	}
	kY = kW
gv:
	s8 = m.G1
	if s8 == 0 {
		goto gw
	}
	gr = gl
	gs = kX
gx:
	ta = m.G1
	k2 = 0
	if base.B2i32(ta == k2)|base.B2i32(kY == k2) != 0 {
		goto gy
	}
	k4 = gr
gz:
	td = m.G1
	if td == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	tn = m.G1
	if tn == 1 {
		g = F
		h = R
		i = O
		j = W
		k = bU
		l = aA
		n = c6
		o = Z
		p = aB
		q = cA
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = bn
		A = bo
		B = T
		C = U
		D = 26
		goto a
	}
	gt = k5
	goto gr
gs:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 20
	sV = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(sV)))
	sW = *(*int32)(unsafe.Add(a, uint32(c7)))
	sX = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	sY = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	sZ = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	s0 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	gl = sW
	gm = sX
	gn = sY
	gp = sZ
	kX = s0
	goto gt
gB:
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = el
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti + 4
	tj = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = gr
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = gm
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = gp
	*(*int32)(unsafe.Add(a, uint32(c8)+16)) = gs
	tk = m.G2
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = tm + 20
	k5 = 0
	goto H
gu:
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 - 4
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	kY = s7
	goto gv
gw:
	gq = *(*int32)(unsafe.Add(a, uint32(gl+28)))
	if gq != 0 {
		goto gC
	}
	k0 = gq
	k1 = 0
gD:
	gr = k0
	gs = k1
	goto gx
gC:
	kZ = gq + 12
	s9 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = kZ
	k1 = s9
	goto gD
gy:
	el = 0
	k3 = 1
	m.StepsLeft = b - 1
	tb = Fn1438(m, gs, gm, gn, el, el, el, k3, gp)
	a = m.M
	b = m.StepsLeft
	tc = m.G1
	if tc == k3 {
		goto gB
	}
	k4 = tb
	goto gz
gA:
	k5 = k4
	goto H
cE:
	k6 = 0
	tq = m.G1
	if tq == 2 {
		goto gE
	}
	gv = bo
	gw = bn
	gx = 8197
	gy = 20
	k7 = k6
gF:
	tA = m.G1
	if tA == 2 {
		goto gG
	}
	k8 = k6
gH:
	tH = m.G1
	if tH == 0 {
		goto gI
	}
	gA = gv
	gB = k7
gJ:
	tJ = m.G1
	lc = 0
	if base.B2i32(tJ == lc)|base.B2i32(k8 == lc) != 0 {
		goto gK
	}
	le = gA
gL:
	tM = m.G1
	if tM == 0 {
		goto gM
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tW = m.G1
	if tW == 1 {
		g = F
		h = R
		i = O
		j = W
		k = bU
		l = aA
		n = gu
		o = Z
		p = aB
		q = cA
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = bn
		A = bo
		B = T
		C = U
		D = 27
		goto a
	}
	db = lf
	goto cF
gE:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 20
	tu = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(c9)))
	tw = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	tz = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	gv = tv
	gw = tw
	gx = tx
	gy = ty
	k7 = tz
	goto gF
gN:
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = em
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR + 4
	tS = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(da))) = gA
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = gB
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 20
	lf = 0
	goto I
gG:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 4
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	k8 = tG
	goto gH
gI:
	gz = *(*int32)(unsafe.Add(a, uint32(gv+28)))
	if gz != 0 {
		goto gO
	}
	la = gz
	lb = 0
gP:
	gA = la
	gB = lb
	goto gJ
gO:
	k9 = gz + 12
	tI = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = k9
	lb = tI
	goto gP
gK:
	em = 0
	ld = 1
	m.StepsLeft = b - 1
	tK = Fn1438(m, gB, gw, gx, em, em, em, ld, gy)
	a = m.M
	b = m.StepsLeft
	tL = m.G1
	if tL == ld {
		goto gN
	}
	le = tK
	goto gL
gM:
	lf = le
	goto I
cG:
	*(*int32)(unsafe.Add(a, uint32(db+16))) = bU
	en = bU + 1
	eo = db + 12
	goto cH
cI:
	lg = 1
	m.StepsLeft = b - 1
	tZ = Fn1544(m, en, lg)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == lg {
		g = F
		h = R
		i = O
		j = W
		k = en
		l = aA
		n = db
		o = Z
		p = aB
		q = eo
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = bn
		A = bo
		B = T
		C = U
		D = 28
		goto a
	}
	ep = tZ
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	t2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(t2)
	goto cL
cM:
	er = gC
	goto cN
cO:
	if er != 0 {
		li = er
		lj = aA
		goto cS
	}
	es = W - aA
	goto cP
cQ:
	m.StepsLeft = b - 1
	t6 = Fn4020(m, ar, aA, es)
	a = m.M
	b = m.StepsLeft
	t7 = m.G1
	if t7 == 1 {
		g = F
		h = R
		i = O
		j = W
		k = es
		l = aA
		n = ar
		o = Z
		p = aB
		q = eq
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = aD
		A = aE
		B = T
		C = U
		D = 29
		goto a
	}
	lh = t6
	goto cR
cT:
	lk = O - W
	if lk < aB {
		goto gQ
	}
	gD = aB
gR:
	et = Z
	eu = gD
	bp = base.B2i32(gD <= am)
	goto cU
gQ:
	gD = lk
	goto gR
cV:
	if bp != 0 {
		aC = et
		ez = eu
		goto h
	}
	ev = eu - et
	ll = base.B2i32(ev <= Z)
	if ev <= Z {
		aC = ev
		ez = ll
		goto h
	}
	lm = ev
	ln = ll
	goto cW
cY:
	ew = lo
	goto cZ
c0:
	m.StepsLeft = b - 1
	uc = Fn637(m, W, ew, F)
	a = m.M
	b = m.StepsLeft
	ud = m.G1
	if ud == 1 {
		g = F
		h = R
		i = O
		j = W
		k = cB
		l = ew
		n = ar
		o = Z
		p = aB
		q = bp
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = aD
		A = aE
		B = T
		C = U
		D = 30
		goto a
	}
	ex = uc
	goto c1
c2:
	uf = base.B2i32(ex < -1)
	if ex < -1 {
		aC = cB
		ez = uf
		goto h
	}
	ey = cB - Z
	lp = base.B2i32(Z < ey)
	if Z < ey {
		cB = ey
		lo = lp
		goto cX
	}
	lq = ey
	lr = lp
	goto c3
c4:
	dc = ez
	goto c5
c6:
	ls = ug
	goto c7
c8:
	ui = m.G1
	if base.B2i32(ui == 0)|base.B2i32(e == 31) != 0 {
		goto gS
	}
	gE = dc
gT:
	ul = m.G1
	if ul == 0 {
		lD = gE
		lE = aB
		lF = bp
		goto do
	}
	lt = gE
	goto c9
gS:
	m.StepsLeft = b - 1
	uj = Fn4020(m, ar, I, Q)
	a = m.M
	b = m.StepsLeft
	uk = m.G1
	if uk == 1 {
		g = F
		h = R
		i = O
		j = W
		k = aC
		l = dc
		n = ar
		o = Z
		p = aB
		q = bp
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = aD
		A = aE
		B = T
		C = U
		D = 31
		goto a
	}
	gE = uj
	goto gT
da:
	un = *(*int32)(unsafe.Add(a, _consts[96]))
	eA = un
	goto db
dc:
	m.StepsLeft = b - 1
	up = Fn3998(m, eA, W, aC, F)
	a = m.M
	b = m.StepsLeft
	uq = m.G1
	if uq == 1 {
		g = F
		h = R
		i = O
		j = W
		k = aC
		l = eA
		n = ar
		o = Z
		p = aB
		q = bp
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = aD
		A = aE
		B = T
		C = U
		D = 32
		goto a
	}
	eB = up
	goto dd
de:
	m.StepsLeft = b - 1
	us = Fn5057(m, eB)
	a = m.M
	b = m.StepsLeft
	ut = m.G1
	if ut == 1 {
		g = F
		h = R
		i = O
		j = W
		k = aC
		l = eB
		n = ar
		o = Z
		p = aB
		q = bp
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = aD
		A = aE
		B = T
		C = U
		D = 33
		goto a
	}
	cC = us
	goto df
dg:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	gF = base.B2i32(lu&32 == 0)
	if lu&32 == 0 {
		goto gU
	}
	uv = *(*int32)(unsafe.Add(a, uint32(aj)))
	lv = uv
gV:
	if lv != c {
		hV = F
		hW = R
		hX = O
		hY = W
		hZ = aC
		h0 = aj
		h1 = ar
		h2 = e
		h3 = Z
		h4 = cC
		h5 = gF
		h6 = I
		h7 = aj
		h8 = am
		h9 = Q
		ia = c
		ib = S
		ic = an
		id = d
		ie = aD
		ig = aE
		ih = T
		ii = U
		goto u
	}
	lw = *(*int32)(unsafe.Add(a, uint32(R+8)))
	lx = base.B2i32(d != lw)
	if d != lw {
		hV = F
		hW = R
		hX = O
		hY = W
		hZ = aC
		h0 = lx
		h1 = ar
		h2 = e
		h3 = Z
		h4 = cC
		h5 = gF
		h6 = I
		h7 = aj
		h8 = am
		h9 = Q
		ia = c
		ib = S
		ic = an
		id = d
		ie = aD
		ig = aE
		ih = T
		ii = U
		goto u
	}
	gG = lx
	gH = gF
	goto dh
gU:
	lv = aj
	goto gV
di:
	m.StepsLeft = b - 1
	ux = Fn4115(m, cC, F)
	a = m.M
	b = m.StepsLeft
	uy = m.G1
	if uy == 1 {
		g = F
		h = R
		i = O
		j = W
		k = aC
		l = gG
		n = ar
		o = Z
		p = cC
		q = gH
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = aD
		A = aE
		B = T
		C = U
		D = 34
		goto a
	}
	dd = ux
	goto dj
dk:
	ly = dd + 12
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+1)))
	lz = 0
	lA = base.B2i32(uA&32 == lz)
	if lA == lz {
		goto gW
	}
	lB = ly
gX:
	uC = *(*int32)(unsafe.Add(a, uint32(dd+8)))
	eC = uC
	eD = lB
	gI = lA
	goto dl
gW:
	uB = *(*int32)(unsafe.Add(a, uint32(ly)))
	lB = uB
	goto gX
dm:
	m.StepsLeft = b - 1
	uE = Fn4020(m, ar, eD, eC)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		g = F
		h = R
		i = O
		j = W
		k = aC
		l = eC
		n = ar
		o = Z
		p = eD
		q = gI
		r = I
		s = aj
		t = am
		u = Q
		v = c
		w = S
		x = an
		y = d
		z = aD
		A = aE
		B = T
		C = U
		D = 35
		goto a
	}
	lC = uE
	goto dn
dp:
	lG = W + aC
	lH = lG
	lI = lG
	goto dq
ds:
	lK = base.B2i32(uint32(de) < uint32(O))
	if uint32(de) < uint32(O) {
		W = de
		gk = lK
		aA = gJ
		bS = gK
		c4 = gL
		ej = gM
		cy = gN
		cz = gO
		goto cr
	}
	lL = lK
	goto dt
dv:
	lN = base.B2i32(df != 2)
	if df != 2 {
		aw = gP
		ha = lN
		bs = gQ
		as = df
		aF = Z
		eK = gR
		aG = gS
		aH = aj
		aI = am
		aJ = an
		aK = gT
		aL = gU
		goto r
	}
	lO = lN
	goto dw
dy:
	if O != bq {
		lS = *(*int32)(unsafe.Add(a, uint32(R+8)))
		lT = lS + 13
		uK = *(*int32)(unsafe.Add(a, _consts[96]))
		uL = *(*int32)(unsafe.Add(a, _consts[0]))
		b1 = lS
		dg = uL
		b2 = base.B2i32(base.B2i32(uint32(lT) < 321) == 0)
		br = uK
		cD = lT
		goto dz
	}
	hh = F
	hi = R
	hj = O
	hk = bq
	hl = 2
	hm = bV
	dq = R
	hn = Z
	eT = 2097152
	ho = bW
	hp = I
	hq = aj
	hr = bX
	hs = Q
	ht = S
	hu = bY
	hv = bZ
	hw = b0
	hx = T
	hy = U
	goto s
dA:
	lU = uM
	goto dB
dC:
	uN = m.G1
	if base.B2i32(uN == 0)|base.B2i32(e == 36) != 0 {
		goto gY
	}
	g2 = dg
gZ:
	vl = m.G1
	if vl == 0 {
		aw = bq
		ha = b1
		bs = bV
		as = g2
		aF = b2
		eK = br
		aG = bW
		aH = cD
		aI = bX
		aJ = bY
		aK = bZ
		aL = b0
		goto r
	}
	eF = g2
	goto dD
gY:
	lV = 0
	uO = m.G1
	if uO == 2 {
		goto g0
	}
	gV = dg
	gW = br
	gX = 5
	gY = cD
	lW = lV
g1:
	uY = m.G1
	if uY == 2 {
		goto g2
	}
	lX = lV
g3:
	u5 = m.G1
	if u5 == 0 {
		goto g4
	}
	g0 = gV
	g1 = lW
g5:
	u7 = m.G1
	l5 = 0
	if base.B2i32(u7 == l5)|base.B2i32(lX == l5) != 0 {
		goto g6
	}
	l7 = g0
g7:
	va = m.G1
	if va == 0 {
		goto g8
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	vk = m.G1
	if vk == 1 {
		g = F
		h = R
		i = O
		j = bq
		k = b1
		l = bV
		n = dg
		o = b2
		p = br
		q = bW
		r = I
		s = cD
		t = bX
		u = Q
		v = c
		w = S
		x = bY
		y = d
		z = bZ
		A = b0
		B = T
		C = U
		D = 36
		goto a
	}
	g2 = l8
	goto gZ
g0:
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR - 20
	uS = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(uS)))
	uT = *(*int32)(unsafe.Add(a, uint32(dh)))
	uU = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	uW = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	uX = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	gV = uT
	gW = uU
	gX = uV
	gY = uW
	lW = uX
	goto g1
g9:
	vb = m.G2
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = eE
	vd = m.G2
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = vf + 4
	vg = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(di))) = g0
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = gY
	*(*int32)(unsafe.Add(a, uint32(di)+16)) = g1
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + 20
	l8 = 0
	goto J
g2:
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 - 4
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	lX = u4
	goto g3
g4:
	gZ = *(*int32)(unsafe.Add(a, uint32(gV+28)))
	if gZ != 0 {
		goto ha
	}
	lZ = gZ
	l4 = 0
hb:
	g0 = lZ
	g1 = l4
	goto g5
ha:
	lY = gZ + 12
	u6 = *(*int32)(unsafe.Add(a, uint32(lY)))
	lZ = lY
	l4 = u6
	goto hb
g6:
	eE = 0
	l6 = 1
	m.StepsLeft = b - 1
	u8 = Fn1438(m, g1, gW, gX, eE, eE, eE, l6, gY)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == l6 {
		goto g9
	}
	l7 = u8
	goto g7
g8:
	l8 = l7
	goto J
dE:
	l9 = 0
	vn = m.G1
	if vn == 2 {
		goto hc
	}
	g3 = eF
	g4 = br
	g5 = 8197
	g6 = 20
	ma = l9
hd:
	vx = m.G1
	if vx == 2 {
		goto he
	}
	mb = l9
hf:
	vE = m.G1
	if vE == 0 {
		goto hg
	}
	g8 = g3
	g9 = ma
hh:
	vG = m.G1
	mf = 0
	if base.B2i32(vG == mf)|base.B2i32(mb == mf) != 0 {
		goto hi
	}
	mh = g8
hj:
	vJ = m.G1
	if vJ == 0 {
		goto hk
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	vT = m.G1
	if vT == 1 {
		g = F
		h = R
		i = O
		j = bq
		k = b1
		l = bV
		n = eF
		o = b2
		p = br
		q = bW
		r = I
		s = cD
		t = bX
		u = Q
		v = c
		w = S
		x = bY
		y = d
		z = bZ
		A = b0
		B = T
		C = U
		D = 37
		goto a
	}
	dl = mi
	goto dF
hc:
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq - 20
	vr = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(vr)))
	vs = *(*int32)(unsafe.Add(a, uint32(dj)))
	vt = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	vu = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	vv = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	vw = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	g3 = vs
	g4 = vt
	g5 = vu
	g6 = vv
	ma = vw
	goto hd
hl:
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = eG
	vM = m.G2
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = vO + 4
	vP = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = g8
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = g5
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = g6
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = g9
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS + 20
	mi = 0
	goto K
he:
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA - 4
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	mb = vD
	goto hf
hg:
	g7 = *(*int32)(unsafe.Add(a, uint32(g3+28)))
	if g7 != 0 {
		goto hm
	}
	md = g7
	me = 0
hn:
	g8 = md
	g9 = me
	goto hh
hm:
	mc = g7 + 12
	vF = *(*int32)(unsafe.Add(a, uint32(mc)))
	md = mc
	me = vF
	goto hn
hi:
	eG = 0
	mg = 1
	m.StepsLeft = b - 1
	vH = Fn1438(m, g9, g4, g5, eG, eG, eG, mg, g6)
	a = m.M
	b = m.StepsLeft
	vI = m.G1
	if vI == mg {
		goto hl
	}
	mh = vH
	goto hj
hk:
	mi = mh
	goto K
dG:
	*(*int32)(unsafe.Add(a, uint32(dl+16))) = b1
	eH = b1 + 1
	eI = dl + 12
	goto dH
dI:
	mj = 1
	m.StepsLeft = b - 1
	vW = Fn1544(m, eH, mj)
	a = m.M
	b = m.StepsLeft
	vX = m.G1
	if vX == mj {
		g = F
		h = R
		i = O
		j = bq
		k = eH
		l = bV
		n = dl
		o = b2
		p = br
		q = bW
		r = I
		s = eI
		t = bX
		u = Q
		v = c
		w = S
		x = bY
		y = d
		z = bZ
		A = b0
		B = T
		C = U
		D = 38
		goto a
	}
	eJ = vW
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(eI))) = eJ
	vZ = 0
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(vZ)
	goto dL
dM:
	eL = ha
	goto dN
dO:
	if eL != 0 {
		aY = eL
		hb = bs
		goto dS
	}
	eM = aw - bs
	goto dP
dQ:
	m.StepsLeft = b - 1
	v3 = Fn4020(m, as, bs, eM)
	a = m.M
	b = m.StepsLeft
	v4 = m.G1
	if v4 == 1 {
		g = F
		h = R
		i = O
		j = aw
		k = eM
		l = bs
		n = as
		o = aF
		p = eK
		q = aG
		r = I
		s = aH
		t = aI
		u = Q
		v = c
		w = S
		x = aJ
		y = d
		z = aK
		A = aL
		B = T
		C = U
		D = 39
		goto a
	}
	mk = v3
	goto dR
dT:
	ml = 2097152
	if uint32(O) <= uint32(aw) {
		bu = F
		b4 = R
		b5 = O
		b6 = aw
		b7 = aY
		b8 = hb
		bc = as
		b9 = aF
		ca = ml
		cb = aG
		cc = I
		cd = aH
		ce = aI
		cf = Q
		cg = S
		ch = aJ
		ci = aK
		cj = aL
		ck = T
		cl = U
		goto e
	}
	dm = base.B2i32(I == 0)
	bb = ml
	goto dU
dV:
	mm = v6
	goto dW
dX:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(e == 40) != 0 {
		goto ho
	}
	hc = R
hp:
	wa = m.G1
	if wa == 0 {
		bu = F
		b4 = hc
		b5 = O
		b6 = aw
		b7 = aY
		b8 = dm
		bc = as
		b9 = aF
		ca = bb
		cb = aG
		cc = I
		cd = aH
		ce = aI
		cf = Q
		cg = S
		ch = aJ
		ci = aK
		cj = aL
		ck = T
		cl = U
		goto e
	}
	b3 = hc
	goto dY
ho:
	m.StepsLeft = b - 1
	v8 = Fn4020(m, as, I, Q)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		g = F
		h = R
		i = O
		j = aw
		k = aY
		l = dm
		n = as
		o = aF
		p = bb
		q = aG
		r = I
		s = aH
		t = aI
		u = Q
		v = c
		w = S
		x = aJ
		y = d
		z = aK
		A = aL
		B = T
		C = U
		D = 40
		goto a
	}
	hc = v8
	goto hp
dZ:
	wc = *(*int32)(unsafe.Add(a, _consts[96]))
	eN = O - aw
	bt = wc
	goto d0
d1:
	m.StepsLeft = b - 1
	we = Fn3998(m, bt, aw, eN, F)
	a = m.M
	b = m.StepsLeft
	wf = m.G1
	if wf == 1 {
		g = F
		h = b3
		i = eN
		j = aw
		k = aY
		l = bt
		n = as
		o = aF
		p = bb
		q = aG
		r = I
		s = aH
		t = aI
		u = Q
		v = c
		w = S
		x = aJ
		y = d
		z = aK
		A = aL
		B = T
		C = U
		D = 41
		goto a
	}
	cE = we
	goto d2
d3:
	m.StepsLeft = b - 1
	wh = Fn5057(m, cE)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		g = F
		h = b3
		i = cE
		j = aw
		k = aY
		l = bt
		n = as
		o = aF
		p = bb
		q = aG
		r = I
		s = aH
		t = aI
		u = Q
		v = c
		w = S
		x = aJ
		y = d
		z = aK
		A = aL
		B = T
		C = U
		D = 42
		goto a
	}
	dn = wh
	goto d4
d5:
	wk = m.G1
	if wk == 2 {
		goto hq
	}
	do = b3
hr:
	wr = m.G1
	if wr == 2 {
		goto hs
	}
	mn = 0
ht:
	wy = m.G1
	if wy == 0 {
		goto hu
	}
	mq = c
hv:
	wB = m.G1
	if wB == 0 {
		goto hw
	}
	hd = do
hx:
	wE = m.G1
	mr = 0
	if base.B2i32(wE == mr)|base.B2i32(mn == mr) != 0 {
		goto hy
	}
hz:
	wG = m.G1
	if wG == 0 {
		goto hA
	}
L:
	wR = m.G1
	if wR == 1 {
		g = F
		h = b3
		i = cE
		j = dn
		k = aY
		l = bt
		n = as
		o = aF
		p = bb
		q = aG
		r = I
		s = aH
		t = aI
		u = Q
		v = c
		w = S
		x = aJ
		y = d
		z = aK
		A = aL
		B = T
		C = U
		D = 43
		goto a
	}
	goto d6
hq:
	wl = m.G2
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = wn - 4
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	do = wq
	goto hr
hB:
	wH = m.G2
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = ms
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	mt = 4
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL + mt
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wN))) = hd
	wO = m.G2
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wO))) = wQ + mt
	goto L
hs:
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu - 4
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	mn = wx
	goto ht
hu:
	mo = do + 12
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(do)+1)))
	if wz&32 != 0 {
		goto hC
	}
	mp = mo
hD:
	mq = base.B2i32(mp != c)
	goto hv
hC:
	wA = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = wA
	goto hD
hw:
	if mq == 0 {
		goto hE
	}
hF:
	wD = *(*int32)(unsafe.Add(a, _consts[100]))
	hd = wD
	goto hx
hE:
	wC = *(*int32)(unsafe.Add(a, uint32(do+8)))
	if d == wC {
		goto L
	}
	goto hF
hy:
	ms = 0
	m.StepsLeft = b - 1
	Fn1016(m, hd, 16859807, ms)
	a = m.M
	b = m.StepsLeft
	wF = m.G1
	if wF == 1 {
		goto hB
	}
	goto hz
hA:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.StepsLeft = b - 1
	wT = Fn4115(m, dn, F)
	a = m.M
	b = m.StepsLeft
	wU = m.G1
	if wU == 1 {
		g = F
		h = b3
		i = cE
		j = dn
		k = aY
		l = bt
		n = as
		o = aF
		p = bb
		q = aG
		r = I
		s = aH
		t = aI
		u = Q
		v = c
		w = S
		x = aJ
		y = d
		z = aK
		A = aL
		B = T
		C = U
		D = 44
		goto a
	}
	cF = wT
	goto d8
d9:
	mu = cF + 12
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1)))
	if wW&32 != 0 {
		goto hG
	}
	mv = mu
hH:
	wY = *(*int32)(unsafe.Add(a, uint32(cF+8)))
	eO = wY
	eP = mv
	goto ea
hG:
	wX = *(*int32)(unsafe.Add(a, uint32(mu)))
	mv = wX
	goto hH
eb:
	m.StepsLeft = b - 1
	w0 = Fn4020(m, as, eP, eO)
	a = m.M
	b = m.StepsLeft
	w1 = m.G1
	if w1 == 1 {
		g = F
		h = eO
		i = eP
		j = cF
		k = aY
		l = bt
		n = as
		o = aF
		p = bb
		q = aG
		r = I
		s = aH
		t = aI
		u = Q
		v = c
		w = S
		x = aJ
		y = d
		z = aK
		A = aL
		B = T
		C = U
		D = 45
		goto a
	}
	goto ec
ed:
	if bu == 0 {
		goto hI
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(bu+68)))
	mw = w3 & 16777215
hJ:
	eQ = mw
	goto ee
hI:
	mw = 0
	goto hJ
ef:
	he = 0
	w5 = m.G1
	if w5 == 2 {
		goto hK
	}
	bv = bc
	eR = eQ
hL:
	xc = m.G1
	if xc == 2 {
		goto hM
	}
	dp = he
hN:
	xj = m.G1
	if xj != 0 {
		goto hO
	}
	hf = base.B2i32(bv == 0)
hP:
	xk = m.G1
	if xk == 0 {
		goto hQ
	}
	mz = hf
	mA = he
hR:
	xl = m.G1
	if xl == 0 {
		goto hS
	}
hT:
	xm = m.G1
	mB = 0
	if base.B2i32(xm == mB)|base.B2i32(dp == mB) != 0 {
		goto hU
	}
j:
	xo = m.G1
	if base.B2i32(xo == 0)|base.B2i32(dp == 1) != 0 {
		goto hV
	}
hW:
	xr = m.G1
	if base.B2i32(xr == 0)|base.B2i32(dp == 2) != 0 {
		goto hX
	}
hY:
	xt = m.G1
	if xt == 0 {
		goto M
	}
f:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(dp == 3) != 0 {
		goto hZ
	}
h0:
	xw = m.G1
	if xw == 0 {
		goto h1
	}
M:
	xG = m.G1
	if xG == 1 {
		g = eQ
		h = b4
		i = b5
		j = b6
		k = b7
		l = b8
		n = bc
		o = b9
		p = ca
		q = cb
		r = cc
		s = cd
		t = ce
		u = cf
		v = c
		w = cg
		x = ch
		y = d
		z = ci
		A = cj
		B = ck
		C = cl
		D = 46
		goto a
	}
	goto eg
hK:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 8
	w9 = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(w9)))
	xa = *(*int32)(unsafe.Add(a, uint32(mx)))
	xb = *(*int32)(unsafe.Add(a, uint32(mx)+4))
	bv = xa
	eR = xb
	goto hL
g:
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xy))) = eS
	xz = m.G2
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = xB + 4
	xC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = bv
	*(*int32)(unsafe.Add(a, uint32(mD)+4)) = eR
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF + 8
	goto M
hM:
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf - 4
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	dp = xi
	goto hN
hO:
	hf = he
	goto hP
hQ:
	if hf != 0 {
		goto f
	}
	if bv&3 != 0 {
		goto f
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bv)))
	my = hg & 31
	if my == 27 {
		goto f
	}
	if hg&2048 != 0 {
		goto f
	}
	mz = hg
	mA = base.B2i32(my != 5)
	goto hR
hS:
	if mA != 0 {
		goto j
	}
	if mz&49152 == 0 {
		goto j
	}
	goto hT
hU:
	m.StepsLeft = b - 1
	Fn4019(m, bv)
	a = m.M
	b = m.StepsLeft
	xn = m.G1
	if xn == 1 {
		eS = 0
		goto g
	}
	goto j
hV:
	m.StepsLeft = b - 1
	xp = Fn620(m, eR)
	a = m.M
	b = m.StepsLeft
	mC = 1
	xq = m.G1
	if xq == mC {
		eS = mC
		goto g
	}
	goto hW
hX:
	m.StepsLeft = b - 1
	Fn625(m, bv, eR)
	a = m.M
	b = m.StepsLeft
	xs = m.G1
	if xs == 1 {
		eS = 2
		goto g
	}
	goto hY
hZ:
	m.StepsLeft = b - 1
	Fn1119(m, bv)
	a = m.M
	b = m.StepsLeft
	xv = m.G1
	if xv == 1 {
		eS = 3
		goto g
	}
	goto h0
h1:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	mE = b7
	goto ei
ej:
	xJ = *(*int32)(unsafe.Add(a, uint32(dq)))
	mF = eT | xJ&-3145729
	*(*int32)(unsafe.Add(a, uint32(dq))) = mF
	mG = mF
	goto ek
el:
	m.StepsLeft = b
	return eU
em:
	xM = *(*int32)(unsafe.Add(a, _consts[100]))
	ij = xM
	goto en
eo:
	m.StepsLeft = b - 1
	Fn1016(m, ij, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	xO = m.G1
	if xO == 1 {
		g = ij
		h = hW
		i = hX
		j = hY
		k = hZ
		l = h0
		n = h1
		o = h3
		p = h4
		q = h5
		r = h6
		s = h7
		t = h8
		u = h9
		v = ia
		w = ib
		x = ic
		y = id
		z = ie
		A = ig
		B = ih
		C = ii
		D = 47
		goto a
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4532(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[103]))
	return base.B2i32(a != 0)
}
func Fn4635(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, lV, lW, lX, lY, lZ, at, l1, l2, l3, l4, l5, l6, A, hu, hv int32
	var hw, bF, b7, l7, l8, l9, ma, mb, mc, md, d, me, mf, hx, hy, ao int32
	var cS, c, mg, cT, mh, hz, hA, hB, cU, mi, hC, mj, mk, ex, ml, bG int32
	var cV, mm, cW, mn, ey, mo, mp, hD, s, ez, mq, E, mr, eA, ms, mt int32
	var mu, mv, mw, eB, mx, my, mz, b8, hE, hF, mA, mB, mC, mD, mE, mF int32
	var mG, eC, mH, mI, mJ, cX, eD, mK, hG, mL, mM, ap, mN, mO, mP, hH int32
	var mQ, mR, hI, hJ, eE, hK, mS, hL, hM, hN, hO, mT, mU, mV, mW, mX int32
	var mY, eF, mZ, m0, m1, hP, m2, au, m3, b9, m4, hQ, cY, m5, hR, hS int32
	var hT, cZ, m6, m7, m8, eG, m9, ba, c0, na, c1, nb, hU, nc, nd, c2 int32
	var ne, nf, ng, hV, eH, c3, nh, hW, hX, eI, eJ, ni, eK, nj, nk, nl int32
	var nm, nn, eL, no, np, nq, ca, hY, hZ, nr, ns, nt, nu, nv, nw, nx int32
	var eM, ny, nz, nA, c4, eN, nB, h0, nC, nD, aq, nE, nF, nG, h1, nH int32
	var nI, h2, h3, eO, h4, nJ, h5, h6, h7, h8, nK, nL, nM, nN, nO, nP int32
	var eP, nQ, nR, nS, h9, nT, L, nU, cb, nV, ia, c5, nW, ib, ic, id int32
	var c6, nX, nY, nZ, eQ, n0, bb, c7, n1, c8, n2, ie, n3, n4, c9, n5 int32
	var n6, n7, ig, eR, da, n8, ih, ii, ij, db, n9, ik, eS, eT, oa, ob int32
	var oc, il, eU, H, eV, dc, od, im, in, dd, io, eW, ip, iq, ir, is int32
	var eX, eY, de, N, I, oe, of, og, oh, oi, it, av, eZ, oj, ok, iu int32
	var ol, om, cc, y, cd, on, oo, op, oq, or, os, iv, iw, ix, e0, ot int32
	var e1, ou, ov, ow, ox, oy, e2, oz, oA, oB, df, bH, iy, oC, oD, oE int32
	var oF, oG, oH, oI, iz, oJ, oK, iA, bI, oL, iB, oM, oN, bc, oO, iC int32
	var iD, oP, oQ, e3, iE, dg, e4, ce, e5, iF, iG, oR, e6, oS, iH, e7 int32
	var oT, oU, oV, oW, oX, oY, e8, oZ, o0, o1, iI, o2, dh, o3, o4, di int32
	var o5, cf, o6, o7, o8, o9, pa, aH, pb, pc, pd, pe, pf, pg, ph, pi int32
	var pj, cg, e9, fa, fb, fc, fd, iJ, fe, ff, pk, pl, pm, pn, po, pp int32
	var pq, fg, pr, ps, fh, bd, pt, iK, pu, pv, fi, pw, iL, iM, bn, iN int32
	var fj, fk, fl, px, py, fm, fn, fo, dj, fp, fq, pz, pA, iO, pB, iP int32
	var pC, iQ, iR, iS, iT, pD, pE, pF, pG, pH, pI, aI, pJ, pK, pL, iU int32
	var pM, ch, pN, ar, pO, iV, dk, pP, pQ, pR, dl, pS, pT, iW, dm, pU int32
	var pV, pW, aw, aJ, aK, pX, dn, do, dp, pY, pZ, p0, D, bo, aL, aM int32
	var aN, p1, p2, p3, dq, p4, p5, p6, fr, p7, dr, p8, iX, iY, iZ, bp int32
	var F, ci, be, p9, cj, qa, i0, qb, qc, fs, qd, i1, qe, i2, O, aO int32
	var qf, i3, ds, qg, i4, i5, i6, dt, qh, qi, qj, ft, qk, bf, du, ql int32
	var dv, qm, i7, qn, qo, dw, qp, qq, qr, i8, dx, dy, qs, i9, fu, fv int32
	var fw, fx, qt, qu, dz, qv, qw, qx, B, fy, fz, fA, fB, qy, dA, ja int32
	var jb, ck, ax, cl, jc, jd, je, cm, cn, jf, jg, jh, aP, ay, ji, jj int32
	var jk, fC, co, jl, qz, jm, fD, qA, cp, jn, jo, qB, qC, cq, ac, az int32
	var dB, qD, qE, qF, qG, qH, qI, fE, qJ, qK, qL, bJ, jp, bK, qM, qN int32
	var qO, qP, qQ, qR, qS, jq, qT, qU, jr, cr, js, qV, qW, jt, ju, qX int32
	var qY, jv, qZ, jw, jx, q0, q1, q2, q3, q4, q5, q6, fF, q7, q8, q9 int32
	var jy, ra, aA, rb, rc, dC, rd, fG, re, rf, rg, rh, ri, dD, rj, rk int32
	var rl, rm, P, bg, jz, jA, rn, ro, rp, rq, rr, rs, rt, dE, ru, rv int32
	var jB, fH, cs, rw, dF, rx, jC, jD, jE, fI, ry, jF, rz, rA, fJ, rB int32
	var bq, ct, rC, rD, fK, rE, rF, dG, rG, rH, rI, jG, dH, rJ, fL, fM int32
	var fN, rK, rL, rM, rN, rO, rP, dI, rQ, rR, rS, jH, rT, dJ, rU, jI int32
	var fO, rV, rW, rX, dK, rY, rZ, r0, cu, r1, r2, dL, r3, r4, r5, aQ int32
	var aR, aS, aT, aU, r6, cv, fP, bL, bM, bN, r7, r8, r9, dM, sa, sb int32
	var sc, cw, sd, se, dN, sf, sg, sh, ad, aB, Q, R, S, si, sj, sk int32
	var sl, dO, sm, sn, so, cx, sp, sq, dP, sr, ss, st, t, fQ, dQ, u int32
	var v, su, dR, sv, sw, sx, aV, sy, fR, sz, sA, jJ, sB, sC, T, jK int32
	var jL, sD, jM, jN, jO, U, fS, sE, fT, sF, sG, sH, sI, sJ, fU, sK int32
	var sL, sM, dS, bO, jP, sN, sO, sP, sQ, sR, sS, sT, jQ, sU, sV, jR int32
	var bP, sW, jS, sX, sY, bh, sZ, jT, jU, s0, s1, fV, jV, dT, fW, cy int32
	var fX, jW, jX, s2, fY, s3, jY, fZ, s4, s5, s6, s7, s8, s9, f0, ta int32
	var tb, tc, jZ, td, dU, te, tf, dV, tg, cz, th, ti, tj, tk, tl, aW int32
	var tm, tn, to, tp, tq, tr, ts, tt, tu, cA, f1, f2, f3, f4, f5, j0 int32
	var f6, f7, tv, tw, tx, ty, tz, tA, tB, f8, tC, tD, f9, bi, tE, j1 int32
	var tF, tG, ga, tH, j2, j3, br, j4, gb, gc, gd, tI, tJ, ge, gf, gg int32
	var dW, gh, gi, tK, tL, j5, tM, j6, tN, j7, j8, j9, ka, tO, tP, tQ int32
	var tR, tS, tT, aX, tU, tV, tW, kb, tX, bQ, tY, kc, tZ, kd, aC, aY int32
	var t0, bs, bj, t1, t2, t3, t4, t5, dX, t6, t7, t8, aZ, t9, gj, ua int32
	var ub, ke, uc, ud, V, kf, kg, ue, kh, ki, kj, W, gk, uf, gl, ug int32
	var uh, ui, uj, uk, gm, ul, um, un, dY, bR, kk, uo, up, uq, ur, us int32
	var ut, uu, kl, uv, uw, km, bS, ux, kn, uy, uz, bk, uA, ko, kp, uB int32
	var uC, gn, kq, dZ, gp, cB, gq, kr, ks, uD, gr, uE, kt, gs, uF, uG int32
	var uH, uI, uJ, uK, gt, uL, uM, uN, ku, uO, d0, uP, uQ, d1, uR, cC int32
	var uS, uT, uU, uV, uW, a0, uX, uY, uZ, u0, u1, u2, u3, u4, u5, cD int32
	var gu, gv, gw, gx, gy, kv, gz, gA, u6, u7, u8, u9, va, vb, vc, gB int32
	var vd, ve, gC, bl, vf, kw, vg, vh, gD, vi, kx, ky, bt, kz, gE, gF int32
	var gG, vj, vk, gH, gI, gJ, d2, gK, gL, vl, vm, kA, vn, kB, vo, kC int32
	var kD, kE, kF, vp, vq, vr, vs, vt, vu, a1, vv, vw, vx, kG, vy, bT int32
	var vz, kH, vA, kI, aD, a2, vB, bu, aE, vC, vD, vE, vF, vG, gM, vH int32
	var kJ, d3, vI, kK, kL, gN, vJ, gO, vK, vL, vM, vN, vO, gP, vP, vQ int32
	var kM, kN, vR, vS, vT, vU, vV, vW, vX, gQ, vY, kO, vZ, v0, d4, gR int32
	var v1, kP, v2, v3, X, v4, v5, v6, kQ, v7, v8, kR, kS, kT, v9, kU int32
	var wa, kV, kW, wb, wc, wd, we, wf, wg, gS, wh, wi, wj, gT, wk, gU int32
	var wl, kX, wm, kY, bU, wn, d5, wo, kZ, k0, gV, wp, gW, wq, wr, ws int32
	var wt, wu, gX, wv, ww, k1, k2, wx, wy, wz, wA, wB, wC, wD, gY, wE int32
	var k3, wF, wG, d6, gZ, wH, k4, wI, wJ, Y, wK, wL, wM, k5, wN, wO int32
	var k6, k7, k8, wP, k9, wQ, la, lb, wR, wS, wT, wU, wV, wW, g0, wX int32
	var wY, wZ, g1, w0, g2, w1, lc, w2, ld, bV, w3, w4, le, w5, w6, g3 int32
	var w7, g4, lf, lg, cE, w8, d7, w9, xa, xb, bW, xc, xd, xe, g5, xf int32
	var d8, bX, xg, xh, xi, bY, xj, xk, xl, g6, xm, xn, xo, d9, ea, cF int32
	var xp, g7, xq, xr, xs, xt, xu, eb, xv, xw, xx, xy, Z, bm, lh, li int32
	var xz, xA, xB, xC, xD, xE, xF, ec, xG, xH, lj, g8, cG, xI, ed, xJ int32
	var lk, ll, lm, g9, xK, ln, xL, xM, ha, xN, bv, cH, xO, xP, hb, xQ int32
	var xR, ee, xS, xT, xU, lo, ef, xV, hc, hd, he, xW, xX, xY, xZ, x0 int32
	var x1, eg, x2, x3, x4, lp, x5, bw, x6, x7, x8, lq, ae, af, ag, ah int32
	var ai, x9, lr, hf, hg, hh, hi, ya, yb, eh, yc, yd, ye, ls, lt, lu int32
	var lv, lw, yf, yg, hj, yh, yi, yj, e, f, g, h, i, j, yk, yl int32
	var ym, yn, yo, yp, aF, yq, yr, ys int32
	var ei, yt, yu, yv, yw, G, C, q, p, yx, ej, yy, ek, yz, bZ, cI int64
	var yA, hk, aa, bx, cJ, el, lx, cK, yB, hl, b0, hm, em, ly, cL, yC int64
	var hn, a3, a4, lz, en, cM, yD, ho, r, by, yE, z, yF, b1, a5, lA int64
	var bz, yG, b2, a6, J, yH, yI, lB, hp, yJ, b3, a7, K, cN, eo, lC int64
	var ep, lD, a8, lE, bA, yK, as, yL, x, cO, eq, lF, er, lG, a9, lH int64
	var bB, yM, es, yN, w, lI, lJ, b4, et, bC, eu, cP, yO, bD, lK, b5 int64
	var lL, ev, ew, cQ, yP, bE, lM, b6, lN, cR, aj, ak, lO, lP, lQ, ab int64
	var al, am, an, hq, hr, hs, ht, lR, lS, lT, lU, k, l, n, o int64
	aG = 0
	ei = 0
	lV = m.G1
	if lV == 2 {
		goto ac
	}
	A = l0
	hu = aG
	hv = aG
	hw = aG
	bF = aG
	b7 = aG
	G = ei
	C = ei
	q = ei
	p = ei
ad:
	l7 = m.G1
	if l7 == 2 {
		goto ae
	}
	d = aG
af:
	me = m.G1
	if me == 0 {
		goto ag
	}
	ao = hu
	cS = hv
	c = hw
ah:
	mg = m.G1
	if mg == 0 {
		goto ai
	}
	cT = cS
aj:
	mh = m.G1
	if mh == 0 {
		goto ak
	}
	cU = cT
al:
	mi = m.G1
	hC = 0
	if base.B2i32(mi == hC)|base.B2i32(d == hC) != 0 {
		goto am
	}
	ex = ao
an:
	ml = m.G1
	if ml == 0 {
		s = ex
		ez = cU
		goto ao
	}
	bG = ex
	cV = cU
k:
	mm = m.G1
	if mm == 0 {
		goto ap
	}
	cW = cV
aq:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(d == 1) != 0 {
		goto ar
	}
	hD = bG
as:
	s = hD
	ez = cW
ao:
	mq = m.G1
	if mq != 0 {
		goto at
	}
	E = s & 1
au:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(d == 2) != 0 {
		goto av
	}
	au = ez
aw:
	m3 = m.G1
	if m3 != 0 {
		goto ax
	}
	b9 = base.B2i32(au&E == 0)
ay:
	m4 = m.G1
	if m4 == 0 {
		goto az
	}
	cY = b9
aA:
	m5 = m.G1
	if m5 == 0 {
		goto aB
	}
	cZ = cY
aC:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(d == 3) != 0 {
		goto aD
	}
	eG = au
aE:
	m9 = m.G1
	if m9 == 0 {
		eH = cZ
		c3 = eG >> 1
		goto aF
	}
	ba = eG
	c0 = cZ
l:
	na = m.G1
	if na == 0 {
		goto aG
	}
	c1 = c0
aH:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(d == 4) != 0 {
		goto aI
	}
	c2 = c1
aJ:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(d == 5) != 0 {
		goto aK
	}
	hV = ba
aL:
	eH = c2
	c3 = hV
aF:
	nh = m.G1
	if nh == 0 {
		goto aM
	}
	hX = c3
aN:
	eI = hX
	eJ = eH
aO:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(d == 6) != 0 {
		goto aP
	}
	L = eI
aQ:
	nU = m.G1
	if nU != 0 {
		goto aR
	}
	cb = base.B2i32(L&E == 0)
aS:
	nV = m.G1
	if nV == 0 {
		goto aT
	}
	c5 = cb
aU:
	nW = m.G1
	if nW == 0 {
		goto aV
	}
	c6 = c5
aW:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(d == 7) != 0 {
		goto aX
	}
	eQ = L
aY:
	n0 = m.G1
	if n0 == 0 {
		eR = c6
		da = eQ >> 1
		goto aZ
	}
	bb = eQ
	c7 = c6
m:
	n1 = m.G1
	if n1 == 0 {
		goto a0
	}
	c8 = c7
a1:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(d == 8) != 0 {
		goto a2
	}
	c9 = c8
a3:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(d == 9) != 0 {
		goto a4
	}
	ig = bb
a5:
	eR = c9
	da = ig
aZ:
	n8 = m.G1
	if n8 == 0 {
		goto a6
	}
	ii = da
a7:
	ij = ii
	db = eR
a8:
	n9 = m.G1
	if n9 == 0 {
		goto a9
	}
	eT = ij
ba:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(d == 10) != 0 {
		goto bb
	}
	il = s
bc:
	eU = eT
	H = db
	eV = E
	dc = il
x:
	od = m.G1
	if od == 0 {
		goto bd
	}
	de = dc
	N = eU
	I = eV
	ej = G
be:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(d == 11) != 0 {
		goto bf
	}
	ek = ej
bg:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(d == 12) != 0 {
		goto bh
	}
	bZ = ek
bi:
	oi = m.G1
	if oi == 0 {
		goto bj
	}
	av = A
	eZ = de
bk:
	oj = m.G1
	if oj == 0 {
		goto bl
	}
	y = av
	cd = eZ
bm:
	on = m.G1
	if on == 0 {
		goto bn
	}
	cI = C
bo:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(d == 13) != 0 {
		goto bp
	}
	hk = bZ
bq:
	oq = m.G1
	if oq == 0 {
		ae = y
		af = cd
		ag = N
		ah = H
		ai = I
		ab = hk
		al = cI
		am = q
		an = p
		goto b
	}
	aa = hk
	bx = cI
br:
	or = m.G1
	if or == 0 {
		goto bs
	}
	e0 = cd
bt:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(d == 14) != 0 {
		goto bu
	}
	dh = e0
bv:
	o3 = m.G1
	if o3 == 0 {
		goto bw
	}
	di = dh
	cJ = bx
bx:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(d == 15) != 0 {
		goto by
	}
	ch = di
bz:
	pN = m.G1
	if pN != 0 {
		goto bA
	}
	ar = ch + 1
bB:
	pO = m.G1
	if pO == 0 {
		goto bC
	}
	dk = ch
	cK = cJ
bD:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(d == 16) != 0 {
		goto bE
	}
	hl = aa
bF:
	pR = m.G1
	if pR == 0 {
		ae = y
		af = dk
		ag = ar
		ah = H
		ai = I
		ab = hl
		al = cK
		am = q
		an = p
		goto b
	}
	dl = dk
	b0 = hl
	hm = cK
bG:
	pS = m.G1
	if pS == 0 {
		goto bH
	}
	dm = dl
	cL = hm
bI:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(d == 17) != 0 {
		goto bJ
	}
	hn = b0
bK:
	pW = m.G1
	if pW == 0 {
		ae = y
		af = dm
		ag = ar
		ah = H
		ai = I
		ab = hn
		al = cL
		am = q
		an = p
		goto b
	}
	aw = y
	aJ = dm
	aK = ar
	a3 = hn
	a4 = cL
c:
	pX = m.G1
	if pX != 0 {
		goto bL
	}
	lz = base.I64_extend_i32_u(aw)
bM:
	dn = aw
	do = aJ
	dp = aK
	en = a3
	cM = lz
bN:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(d == 18) != 0 {
		goto bO
	}
	ho = en
bP:
	p0 = m.G1
	if p0 == 0 {
		ae = dn
		af = do
		ag = dp
		ah = H
		ai = I
		ab = ho
		al = cM
		am = q
		an = p
		goto b
	}
	D = dn
	bo = do
	aL = dp
	aM = H
	aN = I
	r = ho
	by = cM
h:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(d == 19) != 0 {
		goto bQ
	}
	z = by
bR:
	p3 = m.G1
	if p3 != 0 {
		goto bS
	}
	dq = c + 120
bT:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(d == 20) != 0 {
		goto bU
	}
	fr = dq
bV:
	p7 = m.G1
	if p7 != 0 {
		goto bW
	}
	dr = base.B2i32(fr == 0)
bX:
	p8 = m.G1
	if p8 == 0 {
		goto bY
	}
	bp = dr
	F = aL
	ci = aM
	be = aN
bZ:
	p9 = m.G1
	if p9 == 0 {
		goto b0
	}
	cj = ci
b1:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(d == 21) != 0 {
		goto b2
	}
	fs = bp
b3:
	qd = m.G1
	if qd == 0 {
		goto b4
	}
	i2 = fs
b5:
	O = i2
	aO = cj
b6:
	qf = m.G1
	if qf == 0 {
		goto b7
	}
	ds = be
b8:
	qg = m.G1
	if qg == 0 {
		goto b9
	}
	dt = ds
ca:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(d == 22) != 0 {
		goto cb
	}
	ft = O
cc:
	qk = m.G1
	if qk == 0 {
		dx = dt
		dy = ft >> 1
		goto cd
	}
	bf = ft
	du = dt
n:
	ql = m.G1
	if ql == 0 {
		goto ce
	}
	dv = du
cf:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(d == 23) != 0 {
		goto cg
	}
	dw = dv
ch:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(d == 24) != 0 {
		goto ci
	}
	i8 = bf
cj:
	dx = dw
	dy = i8
cd:
	qs = m.G1
	if qs == 0 {
		goto ck
	}
	fu = dy
	fv = F
	fw = aO
	fx = dx
cl:
	qt = m.G1
	if qt == 0 {
		goto cm
	}
	dz = D
cn:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(d == 25) != 0 {
		goto co
	}
cp:
	qx = m.G1
	if qx == 0 {
		goto cq
	}
	B = dz
	fy = fu
	fz = fv
	fA = fw
	fB = fx
y:
	qy = m.G1
	if qy == 0 {
		goto cr
	}
	cq = fy
	ac = fz
	az = fA
	dB = fB
cs:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(d == 26) != 0 {
		goto ct
	}
	aA = dB
cu:
	rb = m.G1
	if rb == 0 {
		goto cv
	}
	dC = cq
cw:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(d == 27) != 0 {
		goto cx
	}
	dJ = dC
cy:
	rU = m.G1
	if rU == 0 {
		goto cz
	}
	fO = dJ
cA:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(d == 28) != 0 {
		goto cB
	}
	b1 = r
cC:
	rX = m.G1
	if rX != 0 {
		goto cD
	}
	dK = c + 120
cE:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(d == 29) != 0 {
		goto cF
	}
	cu = dK
cG:
	r1 = m.G1
	if r1 == 0 {
		goto cH
	}
	dL = B
cI:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(d == 30) != 0 {
		goto cJ
	}
cK:
	r5 = m.G1
	if r5 == 0 {
		goto cL
	}
	aQ = dL
	aR = cu
	aS = ac
	aT = az
	aU = aA
	a5 = b1
d:
	r6 = m.G1
	if r6 != 0 {
		goto cM
	}
	lA = z
cN:
	cv = aQ
	fP = aR
	bL = aS
	bM = aT
	bN = aU
	bz = lA
cO:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(d == 31) != 0 {
		goto cP
	}
	b2 = z
cQ:
	r9 = m.G1
	if r9 != 0 {
		goto cR
	}
	dM = c + 96
cS:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(d == 32) != 0 {
		goto cT
	}
	cw = dM
cU:
	sd = m.G1
	if sd == 0 {
		goto cV
	}
	dN = cv
cW:
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(d == 33) != 0 {
		goto cX
	}
cY:
	sh = m.G1
	if sh == 0 {
		goto cZ
	}
	ad = dN
	aB = cw
	Q = bL
	R = bM
	S = bN
	a6 = bz
	J = b2
e:
	si = m.G1
	if si == 0 {
		goto c0
	}
	hp = a6
c1:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(d == 34) != 0 {
		goto c2
	}
	b3 = hp
c3:
	sl = m.G1
	if sl != 0 {
		goto c4
	}
	dO = c + 120
c5:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(d == 35) != 0 {
		goto c6
	}
	cx = dO
c7:
	sp = m.G1
	if sp == 0 {
		goto c8
	}
	dP = ad
c9:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(d == 36) != 0 {
		goto da
	}
db:
	st = m.G1
	if st == 0 {
		goto dc
	}
	t = dP
	fQ = cx
	dQ = Q
	u = R
	v = S
	a7 = b3
	K = J
z:
	su = m.G1
	if su != 0 {
		goto dd
	}
	dR = c + 120
de:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(d == 37) != 0 {
		goto df
	}
	aV = dR
dg:
	sy = m.G1
	if sy != 0 {
		goto dh
	}
	fR = aV & 3
di:
	sz = m.G1
	if sz == 0 {
		goto dj
	}
	U = aV
	fS = fR
dk:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(d == 38) != 0 {
		goto dl
	}
	dU = fS
dm:
	te = m.G1
	if te == 0 {
		goto dn
	}
	dV = dU
	cN = q
do:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(d == 39) != 0 {
		goto dp
	}
	bQ = dV
dq:
	tY = m.G1
	if tY == 0 {
		goto dr
	}
	aC = U
	aY = bQ
	a8 = cN
f:
	t0 = m.G1
	if t0 != 0 {
		goto ds
	}
	lE = base.I64_extend_i32_u(aC)
dt:
	bs = aC
	bj = aY
	bA = lE
i:
	t1 = m.G1
	if base.B2i32(t1 == 0)|base.B2i32(d == 40) != 0 {
		goto du
	}
	as = bA
dv:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(d == 41) != 0 {
		goto dw
	}
	x = a7
dx:
	t5 = m.G1
	if t5 != 0 {
		goto dy
	}
	dX = c + 96
dz:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(d == 42) != 0 {
		goto dA
	}
	aZ = dX
dB:
	t9 = m.G1
	if t9 != 0 {
		goto dC
	}
	gj = aZ & 3
dD:
	ua = m.G1
	if ua == 0 {
		goto dE
	}
	W = aZ
	gk = gj
dF:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(d == 43) != 0 {
		goto dG
	}
	d0 = gk
dH:
	uP = m.G1
	if uP == 0 {
		goto dI
	}
	d1 = d0
	cO = as
dJ:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(d == 44) != 0 {
		goto dK
	}
	bT = d1
dL:
	vz = m.G1
	if vz == 0 {
		goto dM
	}
	aD = W
	a2 = bT
	a9 = cO
g:
	vB = m.G1
	if vB != 0 {
		goto dN
	}
	lH = base.I64_extend_i32_u(aD)
dO:
	bu = aD
	aE = a2
	bB = lH
j:
	vC = m.G1
	if base.B2i32(vC == 0)|base.B2i32(d == 45) != 0 {
		goto dP
	}
	es = bB
dQ:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(d == 46) != 0 {
		goto dR
	}
	w = K
dS:
	vG = m.G1
	if vG == 0 {
		goto dT
	}
	gM = bu
	b4 = es
	et = p
dU:
	vH = m.G1
	if vH == 0 {
		goto dV
	}
	d3 = gM
	bC = et
dW:
	vI = m.G1
	if vI == 0 {
		goto dX
	}
	gN = d3
	cP = b4
dY:
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(d == 47) != 0 {
		goto dZ
	}
	gU = gN
d0:
	wl = m.G1
	if wl == 0 {
		bU = gU
		ev = cP
		goto A
	}
	kX = gU
	lL = cP
d1:
	wm = m.G1
	if wm != 0 {
		goto d2
	}
	kY = base.I32_wrap_i64(x)
d3:
	bU = kY
	ev = lL
A:
	wn = m.G1
	if wn != 0 {
		goto d4
	}
	d5 = base.B2i32(bC == 0)
d5:
	wo = m.G1
	if wo == 0 {
		goto d6
	}
	gV = d5
	cQ = ev
d7:
	wp = m.G1
	if base.B2i32(wp == 0)|base.B2i32(d == 48) != 0 {
		goto d8
	}
	g2 = gV
d9:
	w1 = m.G1
	if w1 == 0 {
		bV = g2
		cR = cQ
		goto B
	}
	lc = g2
	lN = cQ
ea:
	w2 = m.G1
	if w2 != 0 {
		goto eb
	}
	ld = base.I32_wrap_i64(w)
ec:
	bV = ld
	cR = lN
B:
	w3 = m.G1
	if w3 == 0 {
		goto ed
	}
ee:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(d == 49) != 0 {
		goto ef
	}
	g3 = bU
eg:
	w7 = m.G1
	if w7 == 0 {
		goto eh
	}
	lf = g3
ei:
	lg = lf
	cE = bV
	aj = cR
	ak = bC
ej:
	w8 = m.G1
	if w8 != 0 {
		goto ek
	}
	d7 = c + 120
el:
	w9 = m.G1
	if base.B2i32(w9 == 0)|base.B2i32(d == 50) != 0 {
		goto em
	}
	bW = d7
en:
	xc = m.G1
	if xc == 0 {
		goto eo
	}
	d8 = bW
	bX = cE
ep:
	xg = m.G1
	if base.B2i32(xg == 0)|base.B2i32(d == 51) != 0 {
		goto eq
	}
	bY = d8
er:
	xj = m.G1
	if xj == 0 {
		goto es
	}
	d9 = t
	ea = bY
	cF = bX
et:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(d == 52) != 0 {
		goto eu
	}
	bw = ea
ev:
	x6 = m.G1
	if x6 == 0 {
		goto ew
	}
	lq = d9
	lQ = x
ex:
	ae = lq
	af = bw
	ag = cF
	ah = u
	ai = v
	ab = lQ
	al = w
	am = aj
	an = ak
b:
	x9 = m.G1
	if x9 == 0 {
		goto ey
	}
	lr = ae
	hf = af
	hg = ag
	hh = ah
	hi = ai
	hq = ab
	hr = al
	hs = am
	ht = an
ez:
	ya = m.G1
	if ya == 0 {
		goto eA
	}
	eh = lr
eB:
	yc = m.G1
	if base.B2i32(yc == 0)|base.B2i32(d == 53) != 0 {
		goto eC
	}
eD:
	ye = m.G1
	if ye == 0 {
		goto eE
	}
	ls = eh
	lt = hf
	lu = hg
	lv = hh
	lw = hi
	lR = hq
	lS = hr
	lT = hs
	lU = ht
eF:
	yf = m.G1
	if yf == 0 {
		goto eG
	}
	hj = ls
eH:
	yh = m.G1
	if base.B2i32(yh == 0)|base.B2i32(d == 54) != 0 {
		goto eI
	}
eJ:
	yj = m.G1
	if yj == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 56
	lZ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l1 = *(*int32)(unsafe.Add(a, uint32(at)))
	l2 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	l3 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	l4 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	yt = *(*int64)(unsafe.Add(a, uint32(at)+20))
	yu = *(*int64)(unsafe.Add(a, uint32(at)+28))
	yv = *(*int64)(unsafe.Add(a, uint32(at)+36))
	l5 = *(*int32)(unsafe.Add(a, uint32(at)+44))
	yw = *(*int64)(unsafe.Add(a, uint32(at)+48))
	l6 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = l1
	hu = l6
	hv = l2
	hw = l3
	bF = l4
	b7 = l5
	G = yt
	C = yu
	q = yv
	p = yw
	goto ad
a:
	yk = m.G2
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = j
	ym = m.G2
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = yo + 4
	yp = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = e
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(aF)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(aF)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(aF)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(aF)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(aF)+48)) = o
	yq = m.G2
	yr = m.G2
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	*(*int32)(unsafe.Add(a, uint32(yq))) = ys + 56
	m.StepsLeft = b
	return 0
ae:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	d = md
	goto af
ag:
	mf = m.G0
	hx = mf - 208
	m.G0 = hx
	hy = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = hy
	cS = base.B2i32(hy&1 == 0)
	c = hx
	goto ah
ai:
	if cS == 0 {
		eU = cS
		H = bF
		eV = b7
		dc = ao>>1 - 1900
		goto x
	}
	cT = base.B2i32(ao == 0)
	goto aj
ak:
	if cT != 0 {
		bG = ao
		cV = cT
		goto k
	}
	hz = ao & 2
	if hz != 0 {
		bG = ao
		cV = hz
		goto k
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ao)))
	hB = base.B2i32(hA&31 != 10)
	if hA&31 != 10 {
		bG = ao
		cV = hB
		goto k
	}
	cU = hB
	goto al
am:
	m.StepsLeft = b - 1
	mj = Fn402(m, ao, 3801)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		e = A
		f = ao
		g = cU
		h = bF
		i = b7
		k = G
		l = C
		n = q
		o = p
		j = 0
		goto a
	}
	ex = mj
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3801
	cW = c + 80
	goto aq
ar:
	ey = 1
	m.StepsLeft = b - 1
	mo = Fn5050(m, bG, 45, ey, cW)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == ey {
		e = A
		f = bG
		g = cW
		h = bF
		i = b7
		k = G
		l = C
		n = q
		o = p
		j = ey
		goto a
	}
	hD = mo
	goto as
at:
	E = b7
	goto au
av:
	eA = 0
	ms = m.G1
	if ms == 2 {
		goto eL
	}
	b8 = -2147483648
	hE = eA
	hF = eA
eM:
	mA = m.G1
	if mA == 2 {
		goto eN
	}
	eC = eA
eO:
	mH = m.G1
	if mH == 0 {
		goto eP
	}
	cX = hE
	eD = hF
eQ:
	mK = m.G1
	hG = 0
	if base.B2i32(mK == hG)|base.B2i32(eC == hG) != 0 {
		goto eR
	}
	ap = cX
eS:
	mN = m.G1
	if mN == 0 {
		goto eT
	}
eU:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(eC == 1) != 0 {
		goto eV
	}
eW:
	mR = m.G1
	if mR == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m2 = m.G1
	if m2 == 1 {
		e = A
		f = s
		g = ez
		h = bF
		i = E
		k = G
		l = C
		n = q
		o = p
		j = 2
		goto a
	}
	au = hP
	goto aw
eL:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 12
	mw = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = *(*int32)(unsafe.Add(a, uint32(eB)))
	my = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	b8 = mx
	hE = mz
	hF = my
	goto eM
D:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = hO
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = b8
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = hN
	*(*int32)(unsafe.Add(a, uint32(eF)+8)) = eD
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	hP = 0
	goto C
eN:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	eC = mG
	goto eO
eP:
	mI = *(*int32)(unsafe.Add(a, _consts[39]))
	mJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = mJ
	eD = mI
	goto eQ
eR:
	m.StepsLeft = b - 1
	mL = Fn1440(m, cX, eD, 10, 20)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		hN = cX
		hO = 0
		goto D
	}
	ap = mL
	goto eS
eT:
	mO = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = mO&-253953 | 57344
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn4765(m, ap)
	a = m.M
	b = m.StepsLeft
	hH = 1
	mQ = m.G1
	if mQ == hH {
		hN = ap
		hO = hH
		goto D
	}
	goto eW
eX:
	hI = b8 >> 31
	hJ = hI ^ b8 - hI
	eE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if eE&16384 != 0 {
		goto eY
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = hJ
	hL = eE
	hM = 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = hM
	if b8 < 0 {
		goto e0
	}
e1:
	hP = ap
	goto C
eY:
	hK = eE&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(ap))) = hK
	hL = hK
	hM = hJ
	goto eZ
e0:
	*(*int32)(unsafe.Add(a, uint32(ap))) = hL & -8193
	goto e1
ax:
	b9 = bF
	goto ay
az:
	if b9 != 0 {
		cY = base.B2i32(s == 0)
		goto aA
	}
	hQ = base.B2i32(au <= s)
	if au <= s {
		eI = hQ
		eJ = b9
		goto aO
	}
	D = A
	bo = s
	aL = hQ
	aM = b9
	aN = E
	r = G
	by = C
	goto h
aB:
	if cY != 0 {
		ba = au
		c0 = cY
		goto l
	}
	hR = s & 3
	if hR != 0 {
		ba = au
		c0 = hR
		goto l
	}
	hS = *(*int32)(unsafe.Add(a, uint32(s)))
	hT = base.B2i32(hS&31 != 10)
	if hS&31 != 10 {
		ba = au
		c0 = hT
		goto l
	}
	cZ = hT
	goto aC
aD:
	m.StepsLeft = b - 1
	m7 = Fn390(m, s, au)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		e = A
		f = s
		g = au
		h = cZ
		i = E
		k = G
		l = C
		n = q
		o = p
		j = 3
		goto a
	}
	eG = m7
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ba
	c1 = c - -64
	goto aH
aI:
	hU = 1
	m.StepsLeft = b - 1
	nc = Fn5050(m, s, 135, hU, c1)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == hU {
		e = A
		f = s
		g = ba
		h = c1
		i = E
		k = G
		l = C
		n = q
		o = p
		j = 4
		goto a
	}
	c2 = nc
	goto aJ
aK:
	m.StepsLeft = b - 1
	nf = Fn355(m, c2, s, ba)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		e = A
		f = s
		g = ba
		h = c2
		i = E
		k = G
		l = C
		n = q
		o = p
		j = 5
		goto a
	}
	hV = nf
	goto aL
aM:
	hW = base.B2i32(c3 < 0)
	if c3 < 0 {
		D = A
		bo = s
		aL = hW
		aM = eH
		aN = E
		r = G
		by = C
		goto h
	}
	hX = hW
	goto aN
aP:
	eK = 0
	nj = m.G1
	if nj == 2 {
		goto e2
	}
	ca = 2147483647
	hY = eK
	hZ = eK
e3:
	nr = m.G1
	if nr == 2 {
		goto e4
	}
	eM = eK
e5:
	ny = m.G1
	if ny == 0 {
		goto e6
	}
	c4 = hY
	eN = hZ
e7:
	nB = m.G1
	h0 = 0
	if base.B2i32(nB == h0)|base.B2i32(eM == h0) != 0 {
		goto e8
	}
	aq = c4
e9:
	nE = m.G1
	if nE == 0 {
		goto fa
	}
fb:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(eM == 1) != 0 {
		goto fc
	}
fd:
	nI = m.G1
	if nI == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nT = m.G1
	if nT == 1 {
		e = A
		f = s
		g = eI
		h = eJ
		i = E
		k = G
		l = C
		n = q
		o = p
		j = 6
		goto a
	}
	L = h9
	goto aQ
e2:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 12
	nn = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(eL)))
	np = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	ca = no
	hY = nq
	hZ = np
	goto e3
F:
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = h8
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 4
	nP = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ca
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = h7
	*(*int32)(unsafe.Add(a, uint32(eP)+8)) = eN
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 12
	h9 = 0
	goto E
e4:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 4
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	eM = nx
	goto e5
e6:
	nz = *(*int32)(unsafe.Add(a, _consts[39]))
	nA = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = nA
	eN = nz
	goto e7
e8:
	m.StepsLeft = b - 1
	nC = Fn1440(m, c4, eN, 10, 20)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		h7 = c4
		h8 = 0
		goto F
	}
	aq = nC
	goto e9
fa:
	nF = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = nF&-253953 | 57344
	goto fb
fc:
	m.StepsLeft = b - 1
	Fn4765(m, aq)
	a = m.M
	b = m.StepsLeft
	h1 = 1
	nH = m.G1
	if nH == h1 {
		h7 = aq
		h8 = h1
		goto F
	}
	goto fd
fe:
	h2 = ca >> 31
	h3 = h2 ^ ca - h2
	eO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if eO&16384 != 0 {
		goto ff
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = h3
	h5 = eO
	h6 = 1
fg:
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = h6
	if ca < 0 {
		goto fh
	}
fi:
	h9 = aq
	goto E
ff:
	h4 = eO&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(aq))) = h4
	h5 = h4
	h6 = h3
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(aq))) = h5 & -8193
	goto fi
aR:
	cb = eJ
	goto aS
aT:
	if cb != 0 {
		c5 = base.B2i32(L == 0)
		goto aU
	}
	ia = base.B2i32(L < s)
	if L < s {
		D = A
		bo = s
		aL = ia
		aM = cb
		aN = E
		r = G
		by = C
		goto h
	}
	ij = ia
	db = cb
	goto a8
aV:
	if c5 != 0 {
		bb = L
		c7 = c5
		goto m
	}
	ib = L & 3
	if ib != 0 {
		bb = L
		c7 = ib
		goto m
	}
	ic = *(*int32)(unsafe.Add(a, uint32(L)))
	id = base.B2i32(ic&31 != 10)
	if ic&31 != 10 {
		bb = L
		c7 = id
		goto m
	}
	c6 = id
	goto aW
aX:
	m.StepsLeft = b - 1
	nY = Fn390(m, L, s)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		e = A
		f = s
		g = L
		h = c6
		i = E
		k = G
		l = C
		n = q
		o = p
		j = 7
		goto a
	}
	eQ = nY
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	c8 = c + 48
	goto a1
a2:
	ie = 1
	m.StepsLeft = b - 1
	n3 = Fn5050(m, bb, 135, ie, c8)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == ie {
		e = A
		f = s
		g = bb
		h = c8
		i = E
		k = G
		l = C
		n = q
		o = p
		j = 8
		goto a
	}
	c9 = n3
	goto a3
a4:
	m.StepsLeft = b - 1
	n6 = Fn355(m, c9, bb, s)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		e = A
		f = s
		g = bb
		h = c9
		i = E
		k = G
		l = C
		n = q
		o = p
		j = 9
		goto a
	}
	ig = n6
	goto a5
a6:
	ih = base.B2i32(da < 0)
	if da < 0 {
		D = A
		bo = s
		aL = ih
		aM = eR
		aN = E
		r = G
		by = C
		goto h
	}
	ii = ih
	goto a7
a9:
	ik = 0
	eS = base.B2i32(E == ik)
	if eS == ik {
		eU = eS
		H = db
		eV = E
		dc = s >> 1
		goto x
	}
	eT = eS
	goto ba
bb:
	m.StepsLeft = b - 1
	ob = Fn2657(m, s)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		e = A
		f = s
		g = eT
		h = db
		i = E
		k = G
		l = C
		n = q
		o = p
		j = 10
		goto a
	}
	il = ob
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = dc
	im = int32(*(*uint16)(unsafe.Add(a, uint32(A+20))))
	in = 63
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = im & in
	dd = *(*int32)(unsafe.Add(a, uint32(A+16)))
	io = 31
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = int32(uint32(dd)>>13) & io
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = int32(uint32(dd)>>18) & io
	eW = int32(uint32(dd)>>23) & in
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eW
	ip = 9
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = int32(uint32(dd)>>(uint(ip)%32))&15 - 1
	iq = 3
	ir = int32(uint32(im)>>(uint(ip)%32)) & iq
	if ir == iq {
		goto fj
	}
	is = ir
fk:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = is
	eX = c + 192
	m.StepsLeft = b - 1
	eY = Fn4670(m, c+144, 0, eX)
	a = m.M
	b = m.StepsLeft
	if eY != 0 {
		D = A
		bo = eY
		aL = eX
		aM = H
		aN = eW
		r = G
		by = C
		goto h
	}
	yx = *(*int64)(unsafe.Add(a, uint32(c)+192))
	de = eY
	N = eX
	I = eW
	ej = yx
	goto be
fj:
	is = -1
	goto fk
bf:
	m.StepsLeft = b - 1
	yy = Fn4556(m, ej)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		e = A
		f = de
		g = N
		h = H
		i = I
		k = ej
		l = C
		n = q
		o = p
		j = 11
		goto a
	}
	ek = yy
	goto bg
bh:
	m.StepsLeft = b - 1
	yz = Fn4557(m, ek, 2000000001)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		e = A
		f = de
		g = N
		h = H
		i = I
		k = ek
		l = C
		n = q
		o = p
		j = 12
		goto a
	}
	bZ = yz
	goto bi
bj:
	it = *(*int32)(unsafe.Add(a, uint32(A+4)))
	av = it
	eZ = base.B2i32(it == 0)
	goto bk
bl:
	if eZ != 0 {
		cc = av
		goto o
	}
	if av&3 != 0 {
		cc = av
		goto o
	}
	ok = *(*int32)(unsafe.Add(a, uint32(av)))
	if ok&31 != 15 {
		cc = av
		goto o
	}
	iu = *(*int32)(unsafe.Add(a, uint32(av+12)))
	ol = base.B2i32(iu != 3)
	if iu != 3 {
		aw = av
		aJ = ol
		aK = N
		a3 = bZ
		a4 = C
		goto c
	}
	om = *(*int32)(unsafe.Add(a, uint32(av+8)))
	cc = om
o:
	y = cc
	cd = base.B2i32(cc&1 == 0)
	goto bm
bn:
	if cd != 0 {
		aa = bZ
		bx = C
		goto br
	}
	cI = base.I64_extend_i32_s(y)
	goto bo
bp:
	m.StepsLeft = b - 1
	yA = Fn4558(m, bZ, cI)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		e = y
		f = cd
		g = N
		h = H
		i = I
		k = bZ
		l = cI
		n = q
		o = p
		j = 13
		goto a
	}
	hk = yA
	goto bq
bs:
	os = base.B2i32(y == 0)
	if y == 0 {
		aw = y
		aJ = os
		aK = N
		a3 = aa
		a4 = bx
		goto c
	}
	iv = y & 2
	if iv != 0 {
		aw = y
		aJ = iv
		aK = N
		a3 = aa
		a4 = bx
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(y)))
	ix = base.B2i32(iw&31 != 10)
	if iw&31 != 10 {
		aw = y
		aJ = ix
		aK = N
		a3 = aa
		a4 = bx
		goto c
	}
	e0 = ix
	goto bt
bu:
	e1 = 0
	ou = m.G1
	if ou == 2 {
		goto fl
	}
	df = y
	bH = e1
	iy = e1
fm:
	oC = m.G1
	if oC == 2 {
		goto fn
	}
	iz = e1
fo:
	oJ = m.G1
	if oJ == 0 {
		goto fp
	}
	bI = iy
fq:
	oL = m.G1
	iB = 0
	if base.B2i32(oL == iB)|base.B2i32(iz == iB) != 0 {
		goto fr
	}
	bc = df
fs:
	oO = m.G1
	if oO == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	o2 = m.G1
	if o2 == 1 {
		e = y
		f = e0
		g = N
		h = H
		i = I
		k = aa
		l = bx
		n = q
		o = p
		j = 14
		goto a
	}
	dh = iI
	goto bv
fl:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 12
	oy = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(e2)))
	oA = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	df = oz
	bH = oB
	iy = oA
	goto fm
fu:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = 0
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = df
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = bI
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 12
	iI = 0
	goto G
fn:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	iz = oI
	goto fo
fp:
	oK = m.G0
	iA = oK - 16
	m.G0 = iA
	bI = iA
	goto fq
fr:
	m.StepsLeft = b - 1
	oM = Fn2849(m, df)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		goto fu
	}
	bc = oM
	goto fs
ft:
	if bc&1 != 0 {
		goto fv
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if iD&16384 == 0 {
		goto fw
	}
	e3 = bc + 8
	iE = int32(uint32(iD)>>15) & 7
fx:
	dg = e3
	e4 = iE<<2 + e3
fy:
	ce = e4
	e5 = dg - e4
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ce) <= uint32(dg) {
		goto fA
	}
	iF = 4
	iG = ce - iF
	oR = *(*int32)(unsafe.Add(a, uint32(iG)))
	if oR == 0 {
		ce = iG
		e5 = e5 + iF
		goto fz
	}
fA:
	if ce == dg {
		goto fB
	}
	oS = *(*int32)(unsafe.Add(a, uint32(ce-4)))
	iH = base.I32_clz(oS)
	if bH != 0 {
		goto fC
	}
fD:
	e7 = 0 - (e5 + int32(uint32(iH)>>3))
H:
	m.G0 = bI + 16
	iI = e7
	goto G
fv:
	iC = bc >> 31
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = bc>>1 ^ iC - iC
	dg = bI + 12
	e4 = bI + 16
	goto fy
fw:
	oP = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	oQ = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	e3 = oP
	iE = oQ
	goto fx
fB:
	e6 = 0
	if bH == e6 {
		e7 = e6
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	e7 = e6
	goto H
fC:
	*(*int32)(unsafe.Add(a, uint32(bH))) = iH & 7
	goto fD
bw:
	o4 = base.B2i32(8 < uint32(dh))
	if 8 < uint32(dh) {
		aw = y
		aJ = o4
		aK = N
		a3 = aa
		a4 = bx
		goto c
	}
	di = c + 120
	cJ = 1
	goto bx
by:
	cf = 0
	o6 = m.G1
	if o6 == 2 {
		goto fE
	}
	cg = y
	e9 = di
	fa = 1
	fb = 8
	fc = cf
	fd = 64
	iJ = cf
	fe = cf
	ff = cf
fF:
	pk = m.G1
	if pk == 2 {
		goto fG
	}
	fg = cf
fH:
	pr = m.G1
	if pr == 0 {
		goto fI
	}
	bd = iJ
fJ:
	pt = m.G1
	iK = 0
	if base.B2i32(pt == iK)|base.B2i32(fg == iK) != 0 {
		goto fK
	}
	fi = cg
fL:
	pw = m.G1
	if pw == 0 {
		goto fM
	}
	dj = fi
	fp = fe
	fq = ff
fN:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(fg == 1) != 0 {
		goto fO
	}
	iP = dj
fP:
	pC = m.G1
	if pC == 0 {
		goto fQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pM = m.G1
	if pM == 1 {
		e = y
		f = di
		g = N
		h = H
		i = I
		k = aa
		l = cJ
		n = q
		o = p
		j = 15
		goto a
	}
	ch = iU
	goto bz
fE:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 36
	pa = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = *(*int32)(unsafe.Add(a, uint32(aH)))
	pc = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	pd = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	pe = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	pf = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	pg = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	ph = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	pi = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	pj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cg = pb
	e9 = pj
	fa = pc
	fb = pd
	fc = pe
	fd = pf
	iJ = pg
	fe = ph
	ff = pi
	goto fF
J:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = iT
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 4
	pI = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = iQ
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = fc
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = fd
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = bd
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = iR
	*(*int32)(unsafe.Add(a, uint32(aI)+32)) = iS
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 36
	iU = 0
	goto I
fG:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 4
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	fg = pq
	goto fH
fI:
	ps = m.G0
	fh = ps - 16
	m.G0 = fh
	*(*int32)(unsafe.Add(a, uint32(fh)+12)) = cg
	bd = fh
	goto fJ
fK:
	m.StepsLeft = b - 1
	pu = Fn2849(m, cg)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		iQ = cg
		iR = fe
		iS = ff
		iT = 0
		goto J
	}
	fi = pu
	goto fL
fM:
	iL = bd + 12
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = iL
	*(*int32)(unsafe.Add(a, uint32(iL))) = fi
	iM = 1
	bn = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if bn&iM != 0 {
		goto fR
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if fk&8192 != 0 {
		goto fS
	}
	fl = -1
fT:
	if fk&16384 == 0 {
		goto fU
	}
	fm = int32(uint32(fk)>>15) & 7
	fn = fl
	fo = bn + 8
K:
	dj = fo
	fp = fm
	fq = fn
	goto fN
fR:
	iN = 1
	fj = bn >> 31
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bn>>(uint(iN)%32) ^ fj - fj
	fm = iM
	fn = fj | iN
	fo = bd + 8
	goto K
fS:
	fl = 1
	goto fT
fU:
	px = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	py = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	fm = px
	fn = fl
	fo = py
	goto K
fO:
	m.StepsLeft = b - 1
	pA = Fn362(m, fq, dj, fp, e9, fa, fb, fc, fd)
	a = m.M
	b = m.StepsLeft
	iO = 1
	pB = m.G1
	if pB == iO {
		iQ = dj
		iR = fp
		iS = fq
		iT = iO
		goto J
	}
	iP = pA
	goto fP
fQ:
	m.G0 = bd + 16
	iU = iP
	goto I
bA:
	ar = N
	goto bB
bC:
	switch ar {
	case 0:
	case 1:
		dn = y
		do = ch
		dp = ar
		en = aa
		cM = cJ
		goto bN
	default:
		dl = ch
		b0 = aa
		hm = cJ
		goto bG
	}
	el = *(*int64)(unsafe.Add(a, uint32(c)+120))
	iV = base.B2i32(4611686018427387904 < uint64(el))
	if 4611686018427387904 < uint64(el) {
		aw = y
		aJ = iV
		aK = ar
		a3 = aa
		a4 = el
		goto c
	}
	lx = 1
	dk = iV
	cK = lx - el<<(uint(lx)%64)
	goto bD
bE:
	m.StepsLeft = b - 1
	yB = Fn4558(m, aa, cK)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		e = y
		f = dk
		g = ar
		h = H
		i = I
		k = aa
		l = cK
		n = q
		o = p
		j = 16
		goto a
	}
	hl = yB
	goto bF
bH:
	pT = base.B2i32(dl != 1)
	if dl != 1 {
		aw = y
		aJ = pT
		aK = ar
		a3 = b0
		a4 = hm
		goto c
	}
	em = *(*int64)(unsafe.Add(a, uint32(c)+120))
	iW = base.B2i32(4611686018427387903 < uint64(em))
	if 4611686018427387903 < uint64(em) {
		aw = y
		aJ = iW
		aK = ar
		a3 = b0
		a4 = em
		goto c
	}
	ly = 1
	dm = iW
	cL = em<<(uint(ly)%64) | ly
	goto bI
bJ:
	m.StepsLeft = b - 1
	yC = Fn4558(m, b0, cL)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		e = y
		f = dm
		g = ar
		h = H
		i = I
		k = b0
		l = cL
		n = q
		o = p
		j = 17
		goto a
	}
	hn = yC
	goto bK
bL:
	lz = a4
	goto bM
bO:
	m.StepsLeft = b - 1
	yD = Fn4558(m, en, cM)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		e = dn
		f = do
		g = dp
		h = H
		i = I
		k = en
		l = cM
		n = q
		o = p
		j = 18
		goto a
	}
	ho = yD
	goto bP
bQ:
	m.StepsLeft = b - 1
	yE = Fn4634(m, D)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		e = D
		f = bo
		g = aL
		h = aM
		i = aN
		k = r
		l = by
		n = q
		o = p
		j = 19
		goto a
	}
	z = yE
	goto bR
bS:
	dq = bo
	goto bT
bU:
	m.StepsLeft = b - 1
	p5 = Fn4666(m, z, dq)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == 1 {
		e = D
		f = dq
		g = aL
		h = aM
		i = aN
		k = r
		l = z
		n = q
		o = p
		j = 20
		goto a
	}
	fr = p5
	goto bV
bW:
	dr = fr
	goto bX
bY:
	if dr != 0 {
		fu = dr
		fv = aL
		fw = aM
		fx = aN
		goto cl
	}
	iX = *(*int32)(unsafe.Add(a, uint32(D)))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iZ = iY & 1
	bp = iX
	F = iY
	ci = base.B2i32(iX&iZ == 0)
	be = iZ
	goto bZ
b0:
	if ci != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
		cj = c + 32
		goto b1
	}
	if bp != F {
		O = bp
		aO = ci
		goto b6
	}
	B = D
	fy = bp
	fz = F
	fA = ci
	fB = be
	goto y
b2:
	i0 = 1
	m.StepsLeft = b - 1
	qb = Fn5050(m, bp, 140, i0, cj)
	a = m.M
	b = m.StepsLeft
	qc = m.G1
	if qc == i0 {
		e = D
		f = bp
		g = F
		h = cj
		i = be
		k = r
		l = z
		n = q
		o = p
		j = 21
		goto a
	}
	fs = qb
	goto b3
b4:
	i1 = fs & -3
	if i1 != 0 {
		B = D
		fy = i1
		fz = F
		fA = cj
		fB = be
		goto y
	}
	qe = *(*int32)(unsafe.Add(a, uint32(D)))
	i2 = qe
	goto b5
b7:
	if O&be == 0 {
		ds = base.B2i32(O == 0)
		goto b8
	}
	i3 = base.B2i32(O < F)
	if O < F {
		ad = D
		aB = i3
		Q = F
		R = aO
		S = be
		a6 = r
		J = z
		goto e
	}
	aQ = D
	aR = i3
	aS = F
	aT = aO
	aU = be
	a5 = r
	goto d
b9:
	if ds != 0 {
		bf = O
		du = ds
		goto n
	}
	i4 = O & 3
	if i4 != 0 {
		bf = O
		du = i4
		goto n
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(O)))
	i6 = base.B2i32(i5&31 != 10)
	if i5&31 != 10 {
		bf = O
		du = i6
		goto n
	}
	dt = i6
	goto ca
cb:
	m.StepsLeft = b - 1
	qi = Fn390(m, O, F)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		e = D
		f = O
		g = F
		h = aO
		i = dt
		k = r
		l = z
		n = q
		o = p
		j = 22
		goto a
	}
	ft = qi
	goto cc
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	dv = c + 16
	goto cf
cg:
	i7 = 1
	m.StepsLeft = b - 1
	qn = Fn5050(m, bf, 135, i7, dv)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == i7 {
		e = D
		f = bf
		g = F
		h = aO
		i = dv
		k = r
		l = z
		n = q
		o = p
		j = 23
		goto a
	}
	dw = qn
	goto ch
ci:
	m.StepsLeft = b - 1
	qq = Fn355(m, dw, bf, F)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		e = D
		f = bf
		g = F
		h = aO
		i = dw
		k = r
		l = z
		n = q
		o = p
		j = 24
		goto a
	}
	i8 = qq
	goto cj
ck:
	i9 = base.B2i32(dy < 0)
	if dy < 0 {
		ad = D
		aB = i9
		Q = F
		R = aO
		S = dx
		a6 = r
		J = z
		goto e
	}
	aQ = D
	aR = i9
	aS = F
	aT = aO
	aU = dx
	a5 = r
	goto d
cm:
	qu = *(*int32)(unsafe.Add(a, _consts[35]))
	dz = qu
	goto cn
co:
	m.StepsLeft = b - 1
	Fn1016(m, dz, 16807470, 0)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		e = dz
		f = fu
		g = fv
		h = fw
		i = fx
		k = r
		l = z
		n = q
		o = p
		j = 25
		goto a
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	dA = *(*int32)(unsafe.Add(a, uint32(B+16)))
	ja = 9
	jb = 15
	ck = int32(uint32(dA)>>(uint(ja)%32)) & jb
	ax = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cl = int32(uint32(ax)>>(uint(ja)%32)) & jb
	if ck != cl {
		goto fV
	}
	jd = 13
	je = 31
	cm = int32(uint32(dA)>>(uint(jd)%32)) & je
	cn = int32(uint32(ax)>>(uint(jd)%32)) & je
	if cm != cn {
		goto fW
	}
	jg = 18
	jh = 31
	aP = int32(uint32(dA)>>(uint(jg)%32)) & jh
	ay = int32(uint32(ax)>>(uint(jg)%32)) & jh
	if aP != ay {
		goto fX
	}
	jj = 23
	jk = 63
	fC = int32(uint32(dA)>>(uint(jj)%32)) & jk
	co = int32(uint32(ax)>>(uint(jj)%32)) & jk
	if fC != co {
		goto fY
	}
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(B+20))))
	jm = 63
	fD = qz & jm
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+140)))
	cp = qA & jm
	if fD != cp {
		goto fZ
	}
	jo = B + 4
	qB = *(*int32)(unsafe.Add(a, uint32(jo)))
	qC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cq = jo
	ac = qC
	az = ay
	dB = qB
	goto cs
fV:
	jc = base.B2i32(uint32(cl) <= uint32(ck))
	if uint32(cl) <= uint32(ck) {
		aQ = B
		aR = jc
		aS = ax
		aT = cl
		aU = ck
		a5 = r
		goto d
	}
	ad = B
	aB = jc
	Q = ax
	R = cl
	S = ck
	a6 = r
	J = z
	goto e
fW:
	jf = base.B2i32(uint32(cm) < uint32(cn))
	if uint32(cm) < uint32(cn) {
		ad = B
		aB = jf
		Q = ax
		R = cn
		S = cm
		a6 = r
		J = z
		goto e
	}
	aQ = B
	aR = jf
	aS = ax
	aT = cn
	aU = cm
	a5 = r
	goto d
fX:
	ji = base.B2i32(uint32(aP) < uint32(ay))
	if uint32(aP) < uint32(ay) {
		ad = B
		aB = ji
		Q = ax
		R = ay
		S = aP
		a6 = r
		J = z
		goto e
	}
	aQ = B
	aR = ji
	aS = ax
	aT = ay
	aU = aP
	a5 = r
	goto d
fY:
	jl = base.B2i32(uint32(fC) < uint32(co))
	if uint32(fC) < uint32(co) {
		ad = B
		aB = jl
		Q = co
		R = ay
		S = aP
		a6 = r
		J = z
		goto e
	}
	aQ = B
	aR = jl
	aS = co
	aT = ay
	aU = aP
	a5 = r
	goto d
fZ:
	jn = base.B2i32(uint32(fD) < uint32(cp))
	if uint32(fD) < uint32(cp) {
		ad = B
		aB = jn
		Q = cp
		R = ay
		S = aP
		a6 = r
		J = z
		goto e
	}
	aQ = B
	aR = jn
	aS = cp
	aT = ay
	aU = aP
	a5 = r
	goto d
ct:
	qE = m.G1
	if qE == 2 {
		goto f0
	}
	bJ = ac
	jp = aG
	bK = dB
f1:
	qM = m.G1
	if qM == 2 {
		goto f2
	}
	jq = aG
f3:
	qT = m.G1
	if qT == 0 {
		goto f4
	}
	cr = jp
	js = aG
f5:
	qV = m.G1
	if qV == 0 {
		goto f6
	}
f7:
	qW = m.G1
	jt = 0
	if base.B2i32(qW == jt)|base.B2i32(jq == jt) != 0 {
		goto f8
	}
	jv = bK
f9:
	qZ = m.G1
	if qZ != 0 {
		goto ga
	}
	jw = base.B2i32(jv&-3 != 0)
gb:
	jx = jw
gc:
	q0 = m.G1
	if q0 == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ra = m.G1
	if ra == 1 {
		e = B
		f = cq
		g = ac
		h = az
		i = dB
		k = r
		l = z
		n = q
		o = p
		j = 26
		goto a
	}
	aA = jy
	goto cu
f0:
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH - 12
	qI = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(qI)))
	qJ = *(*int32)(unsafe.Add(a, uint32(fE)))
	qK = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	qL = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	bJ = qK
	jp = qL
	bK = qJ
	goto f1
ge:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = 0
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = bK
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(fF)+8)) = cr
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 12
	jy = 0
	goto L
f2:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 4
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	jq = qS
	goto f3
f4:
	qU = m.G0
	jr = qU - 16
	m.G0 = jr
	cr = jr
	js = base.B2i32(bJ&bK&1 == 0)
	goto f5
f6:
	if js == 0 {
		jx = base.B2i32(bJ == bK)
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = bJ
	goto f7
f8:
	ju = 1
	m.StepsLeft = b - 1
	qX = Fn5050(m, bK, 140, ju, cr)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == ju {
		goto ge
	}
	jv = qX
	goto f9
ga:
	jw = bJ
	goto gb
gd:
	m.G0 = cr + 16
	jy = jx
	goto L
cv:
	if aA != 0 {
		fO = cq
		goto cA
	}
	rc = *(*int32)(unsafe.Add(a, uint32(cq)))
	dC = rc
	goto cw
cx:
	fG = 0
	re = m.G1
	if re == 2 {
		goto gf
	}
	P = dC
	bg = ac
	jz = fG
	jA = fG
gg:
	rn = m.G1
	if rn == 2 {
		goto gh
	}
	dE = fG
gi:
	ru = m.G1
	if ru == 0 {
		goto gj
	}
	fH = jz
	cs = jA
gk:
	rw = m.G1
	if rw == 0 {
		goto gl
	}
	dF = fH
gm:
	rx = m.G1
	if rx == 0 {
		goto gn
	}
	fI = dF
gp:
	ry = m.G1
	jF = 0
	if base.B2i32(ry == jF)|base.B2i32(dE == jF) != 0 {
		goto gq
	}
	fJ = P
gr:
	rB = m.G1
	if rB == 0 {
		dH = fJ >> 1
		goto p
	}
	bq = fJ
	ct = fI
q:
	rC = m.G1
	if rC == 0 {
		goto gs
	}
gt:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(dE == 1) != 0 {
		goto gu
	}
	dG = ct
gv:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(dE == 2) != 0 {
		goto gw
	}
	jG = dG
gx:
	dH = jG
p:
	rJ = m.G1
	if rJ == 0 {
		goto gy
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	rT = m.G1
	if rT == 1 {
		e = B
		f = dC
		g = ac
		h = az
		i = aA
		k = r
		l = z
		n = q
		o = p
		j = 27
		goto a
	}
	dJ = jH
	goto cy
gf:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 16
	ri = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(ri)))
	rj = *(*int32)(unsafe.Add(a, uint32(dD)))
	rk = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	rl = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	rm = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	P = rj
	bg = rm
	jz = rk
	jA = rl
	goto gg
r:
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = fN
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 4
	rP = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = fL
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(dI)+12)) = cs
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 16
	jH = 0
	goto M
gh:
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq - 4
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	dE = rt
	goto gi
gj:
	rv = m.G0
	jB = rv - 16
	m.G0 = jB
	fH = base.B2i32(P&bg&1 == 0)
	cs = jB
	goto gk
gl:
	if fH != 0 {
		dF = base.B2i32(P == 0)
		goto gm
	}
	if P < bg {
		dH = -1
		goto p
	}
	dH = base.B2i32(bg < P)
	goto p
gn:
	if dF != 0 {
		bq = P
		ct = dF
		goto q
	}
	jC = P & 3
	if jC != 0 {
		bq = P
		ct = jC
		goto q
	}
	jD = *(*int32)(unsafe.Add(a, uint32(P)))
	jE = base.B2i32(jD&31 != 10)
	if jD&31 != 10 {
		bq = P
		ct = jE
		goto q
	}
	fI = jE
	goto gp
gq:
	m.StepsLeft = b - 1
	rz = Fn390(m, P, bg)
	a = m.M
	b = m.StepsLeft
	rA = m.G1
	if rA == 1 {
		fL = P
		fM = fI
		fN = 0
		goto r
	}
	fJ = rz
	goto gr
gs:
	*(*int32)(unsafe.Add(a, uint32(cs))) = bg
	goto gt
gu:
	fK = 1
	m.StepsLeft = b - 1
	rE = Fn5050(m, bq, 135, fK, cs)
	a = m.M
	b = m.StepsLeft
	rF = m.G1
	if rF == fK {
		fL = bq
		fM = ct
		fN = fK
		goto r
	}
	dG = rE
	goto gv
gw:
	m.StepsLeft = b - 1
	rH = Fn355(m, dG, bq, bg)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		fL = bq
		fM = dG
		fN = 2
		goto r
	}
	jG = rH
	goto gx
gy:
	m.G0 = cs + 16
	jH = dH
	goto M
cz:
	jI = base.B2i32(dJ < 0)
	if dJ < 0 {
		ad = B
		aB = jI
		Q = ac
		R = az
		S = aA
		a6 = r
		J = z
		goto e
	}
	aQ = B
	aR = jI
	aS = ac
	aT = az
	aU = aA
	a5 = r
	goto d
cB:
	m.StepsLeft = b - 1
	yF = Fn4580(m, z, 86400000000001)
	a = m.M
	b = m.StepsLeft
	rW = m.G1
	if rW == 1 {
		e = B
		f = fO
		g = ac
		h = az
		i = aA
		k = r
		l = z
		n = q
		o = p
		j = 28
		goto a
	}
	b1 = yF
	goto cC
cD:
	dK = fO
	goto cE
cF:
	m.StepsLeft = b - 1
	rZ = Fn4666(m, b1, dK)
	a = m.M
	b = m.StepsLeft
	r0 = m.G1
	if r0 == 1 {
		e = B
		f = dK
		g = ac
		h = az
		i = aA
		k = b1
		l = z
		n = q
		o = p
		j = 29
		goto a
	}
	cu = rZ
	goto cG
cH:
	if cu != 0 {
		cv = B
		fP = cu
		bL = ac
		bM = az
		bN = aA
		bz = b1
		goto cO
	}
	r2 = *(*int32)(unsafe.Add(a, _consts[35]))
	dL = r2
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn1016(m, dL, 16807470, 0)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		e = dL
		f = cu
		g = ac
		h = az
		i = aA
		k = b1
		l = z
		n = q
		o = p
		j = 30
		goto a
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	lA = a5
	goto cN
cP:
	m.StepsLeft = b - 1
	yG = Fn4558(m, bz, 172800000000001)
	a = m.M
	b = m.StepsLeft
	r8 = m.G1
	if r8 == 1 {
		e = cv
		f = fP
		g = bL
		h = bM
		i = bN
		k = bz
		l = z
		n = q
		o = p
		j = 31
		goto a
	}
	b2 = yG
	goto cQ
cR:
	dM = fP
	goto cS
cT:
	m.StepsLeft = b - 1
	sb = Fn4666(m, b2, dM)
	a = m.M
	b = m.StepsLeft
	sc = m.G1
	if sc == 1 {
		e = cv
		f = dM
		g = bL
		h = bM
		i = bN
		k = bz
		l = b2
		n = q
		o = p
		j = 32
		goto a
	}
	cw = sb
	goto cU
cV:
	if cw != 0 {
		t = cv
		fQ = cw
		dQ = bL
		u = bM
		v = bN
		a7 = bz
		K = b2
		goto z
	}
	se = *(*int32)(unsafe.Add(a, _consts[35]))
	dN = se
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn1016(m, dN, 16807470, 0)
	a = m.M
	b = m.StepsLeft
	sg = m.G1
	if sg == 1 {
		e = dN
		f = cw
		g = bL
		h = bM
		i = bN
		k = bz
		l = b2
		n = q
		o = p
		j = 33
		goto a
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	yH = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = yI
	lB = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = lB
	hp = lB
	goto c1
c2:
	m.StepsLeft = b - 1
	yJ = Fn4580(m, J, 172800000000001)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		e = ad
		f = aB
		g = Q
		h = R
		i = S
		k = hp
		l = J
		n = q
		o = p
		j = 34
		goto a
	}
	b3 = yJ
	goto c3
c4:
	dO = aB
	goto c5
c6:
	m.StepsLeft = b - 1
	sn = Fn4666(m, b3, dO)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == 1 {
		e = ad
		f = dO
		g = Q
		h = R
		i = S
		k = b3
		l = J
		n = q
		o = p
		j = 35
		goto a
	}
	cx = sn
	goto c7
c8:
	if cx != 0 {
		t = ad
		fQ = cx
		dQ = Q
		u = R
		v = S
		a7 = b3
		K = J
		goto z
	}
	sq = *(*int32)(unsafe.Add(a, _consts[35]))
	dP = sq
	goto c9
da:
	m.StepsLeft = b - 1
	Fn1016(m, dP, 16807470, 0)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		e = dP
		f = cx
		g = Q
		h = R
		i = S
		k = b3
		l = J
		n = q
		o = p
		j = 36
		goto a
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	dR = fQ
	goto de
df:
	m.StepsLeft = b - 1
	sw = Fn4673(m, t, dR)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		e = t
		f = dR
		g = dQ
		h = u
		i = v
		k = a7
		l = K
		n = q
		o = p
		j = 37
		goto a
	}
	aV = sw
	goto dg
dh:
	fR = dQ
	goto di
dj:
	if fR != 0 {
		T = aV
		goto N
	}
	sA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if sA&31 != 15 {
		T = aV
		goto N
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	sB = base.B2i32(jJ != 3)
	if jJ != 3 {
		aC = aV
		aY = sB
		a8 = q
		goto f
	}
	sC = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	T = sC
N:
	jK = 0
	jL = base.B2i32(T&1 == jK)
	if jL == jK {
		goto gz
	}
	sD = base.B2i32(T == 0)
	if T == 0 {
		aC = T
		aY = sD
		a8 = q
		goto f
	}
	jM = T & 2
	if jM != 0 {
		aC = T
		aY = jM
		a8 = q
		goto f
	}
	jN = *(*int32)(unsafe.Add(a, uint32(T)))
	jO = base.B2i32(jN&31 != 10)
	if jN&31 != 10 {
		aC = T
		aY = jO
		a8 = q
		goto f
	}
	U = T
	fS = jO
	goto dk
gz:
	bs = T
	bj = jL
	bA = base.I64_extend_i32_s(T)
	goto i
dl:
	fT = 0
	sF = m.G1
	if sF == 2 {
		goto gA
	}
	dS = U
	bO = fT
	jP = fT
gB:
	sN = m.G1
	if sN == 2 {
		goto gC
	}
	jQ = fT
gD:
	sU = m.G1
	if sU == 0 {
		goto gE
	}
	bP = jP
gF:
	sW = m.G1
	jS = 0
	if base.B2i32(sW == jS)|base.B2i32(jQ == jS) != 0 {
		goto gG
	}
	bh = dS
gH:
	sZ = m.G1
	if sZ == 0 {
		goto gI
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	td = m.G1
	if td == 1 {
		e = t
		f = U
		g = fS
		h = u
		i = v
		k = a7
		l = K
		n = q
		o = p
		j = 38
		goto a
	}
	dU = jZ
	goto dm
gA:
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI - 12
	sJ = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sK = *(*int32)(unsafe.Add(a, uint32(fU)))
	sL = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	sM = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	dS = sK
	bO = sM
	jP = sL
	goto gB
gJ:
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = 0
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 + 4
	s9 = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = dS
	*(*int32)(unsafe.Add(a, uint32(f0)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(f0)+8)) = bP
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc + 12
	jZ = 0
	goto O
gC:
	sO = m.G2
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sQ - 4
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	jQ = sT
	goto gD
gE:
	sV = m.G0
	jR = sV - 16
	m.G0 = jR
	bP = jR
	goto gF
gG:
	m.StepsLeft = b - 1
	sX = Fn2849(m, dS)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == 1 {
		goto gJ
	}
	bh = sX
	goto gH
gI:
	if bh&1 != 0 {
		goto gK
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if jU&16384 == 0 {
		goto gL
	}
	fV = bh + 8
	jV = int32(uint32(jU)>>15) & 7
gM:
	dT = fV
	fW = jV<<2 + fV
gN:
	cy = fW
	fX = dT - fW
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cy) <= uint32(dT) {
		goto gP
	}
	jW = 4
	jX = cy - jW
	s2 = *(*int32)(unsafe.Add(a, uint32(jX)))
	if s2 == 0 {
		cy = jX
		fX = fX + jW
		goto gO
	}
gP:
	if cy == dT {
		goto gQ
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(cy-4)))
	jY = base.I32_clz(s3)
	if bO != 0 {
		goto gR
	}
gS:
	fZ = 0 - (fX + int32(uint32(jY)>>3))
P:
	m.G0 = bP + 16
	jZ = fZ
	goto O
gK:
	jT = bh >> 31
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = bh>>1 ^ jT - jT
	dT = bP + 12
	fW = bP + 16
	goto gN
gL:
	s0 = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	s1 = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	fV = s0
	jV = s1
	goto gM
gQ:
	fY = 0
	if bO == fY {
		fZ = fY
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	fZ = fY
	goto P
gR:
	*(*int32)(unsafe.Add(a, uint32(bO))) = jY & 7
	goto gS
dn:
	tf = base.B2i32(8 < uint32(dU))
	if 8 < uint32(dU) {
		aC = U
		aY = tf
		a8 = q
		goto f
	}
	dV = c + 200
	cN = 1
	goto do
dp:
	cz = 0
	th = m.G1
	if th == 2 {
		goto gT
	}
	cA = U
	f1 = dV
	f2 = 1
	f3 = 8
	f4 = cz
	f5 = 64
	j0 = cz
	f6 = cz
	f7 = cz
gU:
	tv = m.G1
	if tv == 2 {
		goto gV
	}
	f8 = cz
gW:
	tC = m.G1
	if tC == 0 {
		goto gX
	}
	bi = j0
gY:
	tE = m.G1
	j1 = 0
	if base.B2i32(tE == j1)|base.B2i32(f8 == j1) != 0 {
		goto gZ
	}
	ga = cA
g0:
	tH = m.G1
	if tH == 0 {
		goto g1
	}
	dW = ga
	gh = f6
	gi = f7
g2:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(f8 == 1) != 0 {
		goto g3
	}
	j6 = dW
g4:
	tN = m.G1
	if tN == 0 {
		goto g5
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	tX = m.G1
	if tX == 1 {
		e = t
		f = U
		g = dV
		h = u
		i = v
		k = a7
		l = K
		n = cN
		o = p
		j = 39
		goto a
	}
	bQ = kb
	goto dq
gT:
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk - 36
	tl = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(tl)))
	tm = *(*int32)(unsafe.Add(a, uint32(aW)))
	tn = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	to = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	tp = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	tq = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	tr = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	ts = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	tt = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	tu = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cA = tm
	f1 = tu
	f2 = tn
	f3 = to
	f4 = tp
	f5 = tq
	j0 = tr
	f6 = ts
	f7 = tt
	goto gU
R:
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = ka
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 4
	tT = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = j7
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = f2
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = f3
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = f4
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = f5
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = j8
	*(*int32)(unsafe.Add(a, uint32(aX)+32)) = j9
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 36
	kb = 0
	goto Q
gV:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 4
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	f8 = tB
	goto gW
gX:
	tD = m.G0
	f9 = tD - 16
	m.G0 = f9
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = cA
	bi = f9
	goto gY
gZ:
	m.StepsLeft = b - 1
	tF = Fn2849(m, cA)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		j7 = cA
		j8 = f6
		j9 = f7
		ka = 0
		goto R
	}
	ga = tF
	goto g0
g1:
	j2 = bi + 12
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = j2
	*(*int32)(unsafe.Add(a, uint32(j2))) = ga
	j3 = 1
	br = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if br&j3 != 0 {
		goto g6
	}
	gc = *(*int32)(unsafe.Add(a, uint32(br)))
	if gc&8192 != 0 {
		goto g7
	}
	gd = -1
g8:
	if gc&16384 == 0 {
		goto g9
	}
	ge = int32(uint32(gc)>>15) & 7
	gf = gd
	gg = br + 8
S:
	dW = gg
	gh = ge
	gi = gf
	goto g2
g6:
	j4 = 1
	gb = br >> 31
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = br>>(uint(j4)%32) ^ gb - gb
	ge = j3
	gf = gb | j4
	gg = bi + 8
	goto S
g7:
	gd = 1
	goto g8
g9:
	tI = *(*int32)(unsafe.Add(a, uint32(br+8)))
	tJ = *(*int32)(unsafe.Add(a, uint32(br+12)))
	ge = tI
	gf = gd
	gg = tJ
	goto S
g3:
	m.StepsLeft = b - 1
	tL = Fn362(m, gi, dW, gh, f1, f2, f3, f4, f5)
	a = m.M
	b = m.StepsLeft
	j5 = 1
	tM = m.G1
	if tM == j5 {
		j7 = dW
		j8 = gh
		j9 = gi
		ka = j5
		goto R
	}
	j6 = tL
	goto g4
g5:
	m.G0 = bi + 16
	kb = j6
	goto Q
dr:
	switch bQ + 1 {
	case 0:
		goto ha
	case 1:
		bs = U
		bj = bQ
		bA = cN
		goto i
	default:
	}
	tZ = base.B2i32(bQ != 1)
	if bQ != 1 {
		aC = U
		aY = tZ
		a8 = cN
		goto f
	}
	ep = *(*int64)(unsafe.Add(a, uint32(c)+200))
	kd = base.B2i32(4611686018427387903 < uint64(ep))
	if 4611686018427387903 < uint64(ep) {
		aC = U
		aY = kd
		a8 = ep
		goto f
	}
	lD = 1
	bs = U
	bj = kd
	bA = ep<<(uint(lD)%64) | lD
	goto i
ha:
	eo = *(*int64)(unsafe.Add(a, uint32(c)+200))
	kc = base.B2i32(4611686018427387904 < uint64(eo))
	if 4611686018427387904 < uint64(eo) {
		aC = U
		aY = kc
		a8 = eo
		goto f
	}
	lC = 1
	bs = U
	bj = kc
	bA = lC - eo<<(uint(lC)%64)
	goto i
ds:
	lE = a8
	goto dt
du:
	m.StepsLeft = b - 1
	yK = Fn4557(m, bA, 2000000001)
	a = m.M
	b = m.StepsLeft
	t2 = m.G1
	if t2 == 1 {
		e = t
		f = bs
		g = bj
		h = u
		i = v
		k = a7
		l = K
		n = bA
		o = p
		j = 40
		goto a
	}
	as = yK
	goto dv
dw:
	m.StepsLeft = b - 1
	yL = Fn4558(m, a7, as)
	a = m.M
	b = m.StepsLeft
	t4 = m.G1
	if t4 == 1 {
		e = t
		f = bs
		g = bj
		h = u
		i = v
		k = a7
		l = K
		n = as
		o = p
		j = 41
		goto a
	}
	x = yL
	goto dx
dy:
	dX = bs
	goto dz
dA:
	m.StepsLeft = b - 1
	t7 = Fn4673(m, t, dX)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == 1 {
		e = t
		f = dX
		g = bj
		h = u
		i = v
		k = x
		l = K
		n = as
		o = p
		j = 42
		goto a
	}
	aZ = t7
	goto dB
dC:
	gj = bj
	goto dD
dE:
	if gj != 0 {
		V = aZ
		goto T
	}
	ub = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ub&31 != 15 {
		V = aZ
		goto T
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	uc = base.B2i32(ke != 3)
	if ke != 3 {
		aD = aZ
		a2 = uc
		a9 = as
		goto g
	}
	ud = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	V = ud
T:
	kf = 0
	kg = base.B2i32(V&1 == kf)
	if kg == kf {
		goto hb
	}
	ue = base.B2i32(V == 0)
	if V == 0 {
		aD = V
		a2 = ue
		a9 = as
		goto g
	}
	kh = V & 2
	if kh != 0 {
		aD = V
		a2 = kh
		a9 = as
		goto g
	}
	ki = *(*int32)(unsafe.Add(a, uint32(V)))
	kj = base.B2i32(ki&31 != 10)
	if ki&31 != 10 {
		aD = V
		a2 = kj
		a9 = as
		goto g
	}
	W = V
	gk = kj
	goto dF
hb:
	bu = V
	aE = kg
	bB = base.I64_extend_i32_s(V)
	goto j
dG:
	gl = 0
	ug = m.G1
	if ug == 2 {
		goto hc
	}
	dY = W
	bR = gl
	kk = gl
hd:
	uo = m.G1
	if uo == 2 {
		goto he
	}
	kl = gl
hf:
	uv = m.G1
	if uv == 0 {
		goto hg
	}
	bS = kk
hh:
	ux = m.G1
	kn = 0
	if base.B2i32(ux == kn)|base.B2i32(kl == kn) != 0 {
		goto hi
	}
	bk = dY
hj:
	uA = m.G1
	if uA == 0 {
		goto hk
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	uO = m.G1
	if uO == 1 {
		e = t
		f = W
		g = gk
		h = u
		i = v
		k = x
		l = K
		n = as
		o = p
		j = 43
		goto a
	}
	d0 = ku
	goto dH
hc:
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj - 12
	uk = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = *(*int32)(unsafe.Add(a, uint32(gm)))
	um = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	un = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	dY = ul
	bR = un
	kk = um
	goto hd
hl:
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = 0
	uH = m.G2
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uJ + 4
	uK = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = dY
	*(*int32)(unsafe.Add(a, uint32(gt)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(gt)+8)) = bS
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN + 12
	ku = 0
	goto U
he:
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur - 4
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	kl = uu
	goto hf
hg:
	uw = m.G0
	km = uw - 16
	m.G0 = km
	bS = km
	goto hh
hi:
	m.StepsLeft = b - 1
	uy = Fn2849(m, dY)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == 1 {
		goto hl
	}
	bk = uy
	goto hj
hk:
	if bk&1 != 0 {
		goto hm
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if kp&16384 == 0 {
		goto hn
	}
	gn = bk + 8
	kq = int32(uint32(kp)>>15) & 7
ho:
	dZ = gn
	gp = kq<<2 + gn
hp:
	cB = gp
	gq = dZ - gp
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cB) <= uint32(dZ) {
		goto hr
	}
	kr = 4
	ks = cB - kr
	uD = *(*int32)(unsafe.Add(a, uint32(ks)))
	if uD == 0 {
		cB = ks
		gq = gq + kr
		goto hq
	}
hr:
	if cB == dZ {
		goto hs
	}
	uE = *(*int32)(unsafe.Add(a, uint32(cB-4)))
	kt = base.I32_clz(uE)
	if bR != 0 {
		goto ht
	}
hu:
	gs = 0 - (gq + int32(uint32(kt)>>3))
V:
	m.G0 = bS + 16
	ku = gs
	goto U
hm:
	ko = bk >> 31
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = bk>>1 ^ ko - ko
	dZ = bS + 12
	gp = bS + 16
	goto hp
hn:
	uB = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	uC = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	gn = uB
	kq = uC
	goto ho
hs:
	gr = 0
	if bR == gr {
		gs = gr
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	gs = gr
	goto V
ht:
	*(*int32)(unsafe.Add(a, uint32(bR))) = kt & 7
	goto hu
dI:
	uQ = base.B2i32(8 < uint32(d0))
	if 8 < uint32(d0) {
		aD = W
		a2 = uQ
		a9 = as
		goto g
	}
	d1 = c + 200
	cO = 1
	goto dJ
dK:
	cC = 0
	uS = m.G1
	if uS == 2 {
		goto hv
	}
	cD = W
	gu = d1
	gv = 1
	gw = 8
	gx = cC
	gy = 64
	kv = cC
	gz = cC
	gA = cC
hw:
	u6 = m.G1
	if u6 == 2 {
		goto hx
	}
	gB = cC
hy:
	vd = m.G1
	if vd == 0 {
		goto hz
	}
	bl = kv
hA:
	vf = m.G1
	kw = 0
	if base.B2i32(vf == kw)|base.B2i32(gB == kw) != 0 {
		goto hB
	}
	gD = cD
hC:
	vi = m.G1
	if vi == 0 {
		goto hD
	}
	d2 = gD
	gK = gz
	gL = gA
hE:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(gB == 1) != 0 {
		goto hF
	}
	kB = d2
hG:
	vo = m.G1
	if vo == 0 {
		goto hH
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	vy = m.G1
	if vy == 1 {
		e = t
		f = W
		g = d1
		h = u
		i = v
		k = x
		l = K
		n = cO
		o = p
		j = 44
		goto a
	}
	bT = kG
	goto dL
hv:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 36
	uW = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(uW)))
	uX = *(*int32)(unsafe.Add(a, uint32(a0)))
	uY = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	uZ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	u0 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	u1 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	u2 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	u3 = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	u4 = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	u5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cD = uX
	gu = u5
	gv = uY
	gw = uZ
	gx = u0
	gy = u1
	kv = u2
	gz = u3
	gA = u4
	goto hw
X:
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = kF
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt + 4
	vu = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = kC
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = gw
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = gx
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = gy
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(a1)+28)) = kD
	*(*int32)(unsafe.Add(a, uint32(a1)+32)) = kE
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx + 36
	kG = 0
	goto W
hx:
	u7 = m.G2
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u9 - 4
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	gB = vc
	goto hy
hz:
	ve = m.G0
	gC = ve - 16
	m.G0 = gC
	*(*int32)(unsafe.Add(a, uint32(gC)+12)) = cD
	bl = gC
	goto hA
hB:
	m.StepsLeft = b - 1
	vg = Fn2849(m, cD)
	a = m.M
	b = m.StepsLeft
	vh = m.G1
	if vh == 1 {
		kC = cD
		kD = gz
		kE = gA
		kF = 0
		goto X
	}
	gD = vg
	goto hC
hD:
	kx = bl + 12
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = kx
	*(*int32)(unsafe.Add(a, uint32(kx))) = gD
	ky = 1
	bt = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bt&ky != 0 {
		goto hI
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if gF&8192 != 0 {
		goto hJ
	}
	gG = -1
hK:
	if gF&16384 == 0 {
		goto hL
	}
	gH = int32(uint32(gF)>>15) & 7
	gI = gG
	gJ = bt + 8
Y:
	d2 = gJ
	gK = gH
	gL = gI
	goto hE
hI:
	kz = 1
	gE = bt >> 31
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bt>>(uint(kz)%32) ^ gE - gE
	gH = ky
	gI = gE | kz
	gJ = bl + 8
	goto Y
hJ:
	gG = 1
	goto hK
hL:
	vj = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	vk = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	gH = vj
	gI = gG
	gJ = vk
	goto Y
hF:
	m.StepsLeft = b - 1
	vm = Fn362(m, gL, d2, gK, gu, gv, gw, gx, gy)
	a = m.M
	b = m.StepsLeft
	kA = 1
	vn = m.G1
	if vn == kA {
		kC = d2
		kD = gK
		kE = gL
		kF = kA
		goto X
	}
	kB = vm
	goto hG
hH:
	m.G0 = bl + 16
	kG = kB
	goto W
dM:
	switch bT + 1 {
	case 0:
		goto hM
	case 1:
		bu = W
		aE = bT
		bB = cO
		goto j
	default:
	}
	vA = base.B2i32(bT != 1)
	if bT != 1 {
		aD = W
		a2 = vA
		a9 = cO
		goto g
	}
	er = *(*int64)(unsafe.Add(a, uint32(c)+200))
	kI = base.B2i32(4611686018427387903 < uint64(er))
	if 4611686018427387903 < uint64(er) {
		aD = W
		a2 = kI
		a9 = er
		goto g
	}
	lG = 1
	bu = W
	aE = kI
	bB = er<<(uint(lG)%64) | lG
	goto j
hM:
	eq = *(*int64)(unsafe.Add(a, uint32(c)+200))
	kH = base.B2i32(4611686018427387904 < uint64(eq))
	if 4611686018427387904 < uint64(eq) {
		aD = W
		a2 = kH
		a9 = eq
		goto g
	}
	lF = 1
	bu = W
	aE = kH
	bB = lF - eq<<(uint(lF)%64)
	goto j
dN:
	lH = a9
	goto dO
dP:
	m.StepsLeft = b - 1
	yM = Fn4557(m, bB, 2000000001)
	a = m.M
	b = m.StepsLeft
	vD = m.G1
	if vD == 1 {
		e = t
		f = bu
		g = aE
		h = u
		i = v
		k = x
		l = K
		n = bB
		o = p
		j = 45
		goto a
	}
	es = yM
	goto dQ
dR:
	m.StepsLeft = b - 1
	yN = Fn4558(m, K, es)
	a = m.M
	b = m.StepsLeft
	vF = m.G1
	if vF == 1 {
		e = t
		f = bu
		g = aE
		h = u
		i = v
		k = x
		l = K
		n = es
		o = p
		j = 46
		goto a
	}
	w = yN
	goto dS
dT:
	lI = x & 1
	lJ = w & lI
	gM = base.B2i32(lJ == 0)
	b4 = lI
	et = lJ
	goto dU
dV:
	if gM != 0 {
		d3 = base.B2i32(b4 == 0)
		bC = w & 1
		goto dW
	}
	kJ = base.B2i32(x != w)
	if x != w {
		lg = kJ
		cE = aE
		aj = b4
		ak = et
		goto ej
	}
	ae = t
	af = kJ
	ag = aE
	ah = u
	ai = v
	ab = x
	al = w
	am = b4
	an = et
	goto b
dX:
	if d3 != 0 {
		kX = d3
		lL = b4
		goto d1
	}
	eu = x >> 1
	kK = base.B2i32(2147483647 < uint64(eu+1073741824))
	if kK != 0 {
		gN = kK
		cP = eu
		goto dY
	}
	kL = 1
	bU = base.I32_wrap_i64(eu)<<(uint(kL)%32) | kL
	ev = eu
	goto A
dZ:
	gO = 0
	vK = m.G1
	if vK == 2 {
		goto hN
	}
	bD = cP
	kM = gO
	kN = gO
hO:
	vR = m.G1
	if vR == 2 {
		goto hP
	}
	gQ = gO
hQ:
	vY = m.G1
	if vY == 0 {
		goto hR
	}
	d4 = kM
	gR = kN
hS:
	v1 = m.G1
	kP = 0
	if base.B2i32(v1 == kP)|base.B2i32(gQ == kP) != 0 {
		goto hT
	}
	X = d4
hU:
	v4 = m.G1
	if v4 == 0 {
		goto hV
	}
hW:
	v6 = m.G1
	if base.B2i32(v6 == 0)|base.B2i32(gQ == 1) != 0 {
		goto hX
	}
hY:
	v8 = m.G1
	if v8 == 0 {
		goto hZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	wk = m.G1
	if wk == 1 {
		e = t
		f = gN
		g = aE
		h = u
		i = v
		k = x
		l = w
		n = cP
		o = bC
		j = 47
		goto a
	}
	gU = gT
	goto d0
hN:
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN - 16
	vO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(vO)))
	yO = *(*int64)(unsafe.Add(a, uint32(gP)))
	vP = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	vQ = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	bD = yO
	kM = vQ
	kN = vP
	goto hO
Z:
	wb = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = kW
	wd = m.G2
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = wf + 4
	wg = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int64)(unsafe.Add(a, uint32(gS))) = bD
	*(*int32)(unsafe.Add(a, uint32(gS)+8)) = kV
	*(*int32)(unsafe.Add(a, uint32(gS)+12)) = gR
	wh = m.G2
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = wj + 16
	gT = 0
	goto s
hP:
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU - 4
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	gQ = vX
	goto hQ
hR:
	if !(uint64(bD+1073741824) <= 2147483647) {
		vZ = *(*int32)(unsafe.Add(a, _consts[39]))
		v0 = *(*int32)(unsafe.Add(a, _consts[0]))
		d4 = v0
		gR = vZ
		goto hS
	}
	kO = 1
	gT = base.I32_wrap_i64(bD)<<(uint(kO)%32) | kO
	goto s
hT:
	m.StepsLeft = b - 1
	v2 = Fn1440(m, d4, gR, 10, 20)
	a = m.M
	b = m.StepsLeft
	v3 = m.G1
	if v3 == 1 {
		kV = d4
		kW = 0
		goto Z
	}
	X = v2
	goto hU
hV:
	v5 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = v5&-253953 | 90112
	goto hW
hX:
	m.StepsLeft = b - 1
	Fn4765(m, X)
	a = m.M
	b = m.StepsLeft
	kQ = 1
	v7 = m.G1
	if v7 == kQ {
		kV = X
		kW = kQ
		goto Z
	}
	goto hY
hZ:
	lK = bD >> 63
	b5 = lK ^ bD - lK
	kR = *(*int32)(unsafe.Add(a, uint32(X)))
	if kR&16384 != 0 {
		goto h0
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int64)(unsafe.Add(a, uint32(v9))) = b5
	if 4294967296 <= uint64(b5) {
		goto h1
	}
	kU = base.B2i32(base.I32_wrap_i64(b5) != 0)
h2:
	*(*int32)(unsafe.Add(a, uint32(X+8))) = kU
h3:
	if bD < 0 {
		goto h4
	}
h5:
	gT = X
	goto s
h0:
	*(*int64)(unsafe.Add(a, uint32(X+8))) = b5
	if base.I32_wrap_i64(b5) != 0 {
		goto h6
	}
	kS = 0
h7:
	if 4294967296 <= uint64(b5) {
		goto h8
	}
	kT = kS
h9:
	*(*int32)(unsafe.Add(a, uint32(X))) = kR&-229377 | kT
	goto h3
h6:
	kS = 32768
	goto h7
h8:
	kT = 65536
	goto h9
h1:
	kU = 2
	goto h2
h4:
	wa = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = wa & -8193
	goto h5
d2:
	kY = kX
	goto d3
d4:
	d5 = aE
	goto d5
d6:
	if d5 != 0 {
		lc = d5
		lN = ev
		goto ea
	}
	ew = w >> 1
	kZ = base.B2i32(2147483647 < uint64(ew+1073741824))
	if kZ != 0 {
		gV = kZ
		cQ = ew
		goto d7
	}
	k0 = 1
	bV = base.I32_wrap_i64(ew)<<(uint(k0)%32) | k0
	cR = ew
	goto B
d8:
	gW = 0
	wq = m.G1
	if wq == 2 {
		goto ia
	}
	bE = cQ
	k1 = gW
	k2 = gW
ib:
	wx = m.G1
	if wx == 2 {
		goto ic
	}
	gY = gW
id:
	wE = m.G1
	if wE == 0 {
		goto ie
	}
	d6 = k1
	gZ = k2
ig:
	wH = m.G1
	k4 = 0
	if base.B2i32(wH == k4)|base.B2i32(gY == k4) != 0 {
		goto ih
	}
	Y = d6
ii:
	wK = m.G1
	if wK == 0 {
		goto ij
	}
ik:
	wM = m.G1
	if base.B2i32(wM == 0)|base.B2i32(gY == 1) != 0 {
		goto il
	}
im:
	wO = m.G1
	if wO == 0 {
		goto in
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	w0 = m.G1
	if w0 == 1 {
		e = t
		f = bU
		g = gV
		h = u
		i = v
		k = x
		l = w
		n = cQ
		o = bC
		j = 48
		goto a
	}
	g2 = g1
	goto d9
ia:
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt - 16
	wu = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(wu)))
	yP = *(*int64)(unsafe.Add(a, uint32(gX)))
	wv = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	ww = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	bE = yP
	k1 = ww
	k2 = wv
	goto ib
aa:
	wR = m.G2
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = lb
	wT = m.G2
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wT))) = wV + 4
	wW = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int64)(unsafe.Add(a, uint32(g0))) = bE
	*(*int32)(unsafe.Add(a, uint32(g0)+8)) = la
	*(*int32)(unsafe.Add(a, uint32(g0)+12)) = gZ
	wX = m.G2
	wY = m.G2
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = wZ + 16
	g1 = 0
	goto t
ic:
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA - 4
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	gY = wD
	goto id
ie:
	if !(uint64(bE+1073741824) <= 2147483647) {
		wF = *(*int32)(unsafe.Add(a, _consts[39]))
		wG = *(*int32)(unsafe.Add(a, _consts[0]))
		d6 = wG
		gZ = wF
		goto ig
	}
	k3 = 1
	g1 = base.I32_wrap_i64(bE)<<(uint(k3)%32) | k3
	goto t
ih:
	m.StepsLeft = b - 1
	wI = Fn1440(m, d6, gZ, 10, 20)
	a = m.M
	b = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		la = d6
		lb = 0
		goto aa
	}
	Y = wI
	goto ii
ij:
	wL = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = wL&-253953 | 90112
	goto ik
il:
	m.StepsLeft = b - 1
	Fn4765(m, Y)
	a = m.M
	b = m.StepsLeft
	k5 = 1
	wN = m.G1
	if wN == k5 {
		la = Y
		lb = k5
		goto aa
	}
	goto im
in:
	lM = bE >> 63
	b6 = lM ^ bE - lM
	k6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if k6&16384 != 0 {
		goto io
	}
	wP = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int64)(unsafe.Add(a, uint32(wP))) = b6
	if 4294967296 <= uint64(b6) {
		goto ip
	}
	k9 = base.B2i32(base.I32_wrap_i64(b6) != 0)
iq:
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = k9
ir:
	if bE < 0 {
		goto is
	}
it:
	g1 = Y
	goto t
io:
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = b6
	if base.I32_wrap_i64(b6) != 0 {
		goto iu
	}
	k7 = 0
iv:
	if 4294967296 <= uint64(b6) {
		goto iw
	}
	k8 = k7
ix:
	*(*int32)(unsafe.Add(a, uint32(Y))) = k6&-229377 | k8
	goto ir
iu:
	k7 = 32768
	goto iv
iw:
	k8 = 65536
	goto ix
ip:
	k9 = 2
	goto iq
is:
	wQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = wQ & -8193
	goto it
eb:
	ld = lc
	goto ec
ed:
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	goto ee
ef:
	le = 1
	m.StepsLeft = b - 1
	w5 = Fn5050(m, bU, 140, le, c)
	a = m.M
	b = m.StepsLeft
	w6 = m.G1
	if w6 == le {
		e = t
		f = bU
		g = bV
		h = u
		i = v
		k = x
		l = w
		n = cR
		o = bC
		j = 49
		goto a
	}
	g3 = w5
	goto eg
eh:
	g4 = g3 & -3
	if g4 != 0 {
		ae = t
		af = g4
		ag = bV
		ah = u
		ai = v
		ab = x
		al = w
		am = cR
		an = bC
		goto b
	}
	lf = g4
	goto ei
ek:
	d7 = lg
	goto el
em:
	m.StepsLeft = b - 1
	xa = Fn4666(m, x, d7)
	a = m.M
	b = m.StepsLeft
	xb = m.G1
	if xb == 1 {
		e = t
		f = d7
		g = cE
		h = u
		i = v
		k = x
		l = w
		n = aj
		o = ak
		j = 50
		goto a
	}
	bW = xa
	goto en
eo:
	if bW == 0 {
		lr = t
		hf = bW
		hg = cE
		hh = u
		hi = v
		hq = x
		hr = w
		hs = aj
		ht = ak
		goto ez
	}
	xd = *(*int32)(unsafe.Add(a, uint32(c)+136))
	xe = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if (xd^xe)&536608768 != 0 {
		goto iy
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(t+20))))
	xf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+140)))
	if (g5^xf)&63 != 0 {
		goto iz
	}
	d8 = c + 96
	bX = g5
	goto ep
iy:
	ae = t
	af = bW
	ag = cE
	ah = u
	ai = v
	ab = w
	al = w
	am = aj
	an = ak
	goto b
iz:
	ae = t
	af = bW
	ag = g5
	ah = u
	ai = v
	ab = w
	al = w
	am = aj
	an = ak
	goto b
eq:
	m.StepsLeft = b - 1
	xh = Fn4666(m, w, d8)
	a = m.M
	b = m.StepsLeft
	xi = m.G1
	if xi == 1 {
		e = t
		f = d8
		g = bX
		h = u
		i = v
		k = x
		l = w
		n = aj
		o = ak
		j = 51
		goto a
	}
	bY = xh
	goto er
es:
	if bY == 0 {
		ls = t
		lt = bY
		lu = bX
		lv = u
		lw = v
		lR = x
		lS = w
		lT = aj
		lU = ak
		goto eF
	}
	xk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	xl = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if (xk^xl)&536608768 != 0 {
		ae = t
		af = bY
		ag = bX
		ah = u
		ai = v
		ab = x
		al = w
		am = aj
		an = ak
		goto b
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(t+20))))
	xm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+116)))
	if (g6^xm)&63 != 0 {
		ae = g6
		af = bY
		ag = bX
		ah = u
		ai = v
		ab = x
		al = w
		am = aj
		an = ak
		goto b
	}
	xn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	xo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d9 = g6
	ea = xo
	cF = xn
	goto et
eu:
	g7 = 0
	xq = m.G1
	if xq == 2 {
		goto iA
	}
	Z = ea
	bm = cF
	lh = g7
	li = g7
iB:
	xz = m.G1
	if xz == 2 {
		goto iC
	}
	ec = g7
iD:
	xG = m.G1
	if xG == 0 {
		goto iE
	}
	g8 = lh
	cG = li
iF:
	xI = m.G1
	if xI == 0 {
		goto iG
	}
	ed = g8
iH:
	xJ = m.G1
	if xJ == 0 {
		goto iI
	}
	g9 = ed
iJ:
	xK = m.G1
	ln = 0
	if base.B2i32(xK == ln)|base.B2i32(ec == ln) != 0 {
		goto iK
	}
	ha = Z
iL:
	xN = m.G1
	if xN == 0 {
		ef = ha >> 1
		goto u
	}
	bv = ha
	cH = g9
v:
	xO = m.G1
	if xO == 0 {
		goto iM
	}
iN:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(ec == 1) != 0 {
		goto iO
	}
	ee = cH
iP:
	xS = m.G1
	if base.B2i32(xS == 0)|base.B2i32(ec == 2) != 0 {
		goto iQ
	}
	lo = ee
iR:
	ef = lo
u:
	xV = m.G1
	if xV == 0 {
		goto iS
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	x5 = m.G1
	if x5 == 1 {
		e = d9
		f = ea
		g = cF
		h = u
		i = v
		k = x
		l = w
		n = aj
		o = ak
		j = 52
		goto a
	}
	bw = lp
	goto ev
iA:
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt - 16
	xu = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(xu)))
	xv = *(*int32)(unsafe.Add(a, uint32(eb)))
	xw = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	xx = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	xy = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	Z = xv
	bm = xy
	lh = xw
	li = xx
	goto iB
w:
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	*(*int32)(unsafe.Add(a, uint32(xX))) = he
	xY = m.G2
	xZ = m.G2
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	*(*int32)(unsafe.Add(a, uint32(xY))) = x0 + 4
	x1 = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = hc
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(eg)+8)) = hd
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = cG
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 + 16
	lp = 0
	goto ab
iC:
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC - 4
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	ec = xF
	goto iD
iE:
	xH = m.G0
	lj = xH - 16
	m.G0 = lj
	g8 = base.B2i32(Z&bm&1 == 0)
	cG = lj
	goto iF
iG:
	if g8 != 0 {
		ed = base.B2i32(Z == 0)
		goto iH
	}
	if Z < bm {
		ef = -1
		goto u
	}
	ef = base.B2i32(bm < Z)
	goto u
iI:
	if ed != 0 {
		bv = Z
		cH = ed
		goto v
	}
	lk = Z & 3
	if lk != 0 {
		bv = Z
		cH = lk
		goto v
	}
	ll = *(*int32)(unsafe.Add(a, uint32(Z)))
	lm = base.B2i32(ll&31 != 10)
	if ll&31 != 10 {
		bv = Z
		cH = lm
		goto v
	}
	g9 = lm
	goto iJ
iK:
	m.StepsLeft = b - 1
	xL = Fn390(m, Z, bm)
	a = m.M
	b = m.StepsLeft
	xM = m.G1
	if xM == 1 {
		hc = Z
		hd = g9
		he = 0
		goto w
	}
	ha = xL
	goto iL
iM:
	*(*int32)(unsafe.Add(a, uint32(cG))) = bm
	goto iN
iO:
	hb = 1
	m.StepsLeft = b - 1
	xQ = Fn5050(m, bv, 135, hb, cG)
	a = m.M
	b = m.StepsLeft
	xR = m.G1
	if xR == hb {
		hc = bv
		hd = cH
		he = hb
		goto w
	}
	ee = xQ
	goto iP
iQ:
	m.StepsLeft = b - 1
	xT = Fn355(m, ee, bv, bm)
	a = m.M
	b = m.StepsLeft
	xU = m.G1
	if xU == 1 {
		hc = bv
		hd = ee
		he = 2
		goto w
	}
	lo = xT
	goto iR
iS:
	m.G0 = cG + 16
	lp = ef
	goto ab
ew:
	if d9&1536 != 0 {
		goto iT
	}
	x8 = base.B2i32(bw < 0)
	if bw < 0 {
		goto iU
	}
	lP = w
iV:
	lq = x8
	lQ = lP
	goto ex
iT:
	x7 = base.B2i32(bw < 0)
	if bw < 0 {
		goto iW
	}
	lO = x
iX:
	ae = x7
	af = bw
	ag = cF
	ah = u
	ai = v
	ab = lO
	al = w
	am = aj
	an = ak
	goto b
iW:
	lO = w
	goto iX
iU:
	lP = x
	goto iV
ey:
	m.G0 = c + 208
	m.StepsLeft = b
	return ab
eA:
	yb = *(*int32)(unsafe.Add(a, _consts[35]))
	eh = yb
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn1016(m, eh, 16807470, 0)
	a = m.M
	b = m.StepsLeft
	yd = m.G1
	if yd == 1 {
		e = eh
		f = hf
		g = hg
		h = hh
		i = hi
		k = hq
		l = hr
		n = hs
		o = ht
		j = 53
		goto a
	}
	goto eD
eE:
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	yg = *(*int32)(unsafe.Add(a, _consts[35]))
	hj = yg
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn1016(m, hj, 16807470, 0)
	a = m.M
	b = m.StepsLeft
	yi = m.G1
	if yi == 1 {
		e = hj
		f = lt
		g = lu
		h = lv
		i = lw
		k = lR
		l = lS
		n = lT
		o = lU
		j = 54
		goto a
	}
	goto eJ
eK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, pQ, pR, pS, pT, pU, H, pV, pW, pX, pY, pZ, p0, p1, p2, p3 int32
	var p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj int32
	var F, bU, dd, ee, jT, gh, de, a4, df, a5, jU, a6, a7, a8, bV, a9 int32
	var ef, bW, ba, bb, by, bc, eg, bz, bd, qk, ql, qm, qn, qo, qp, qq int32
	var d, qr, qs, jV, qt, c, eh, qu, dg, gi, jW, qv, qw, qx, jX, jY int32
	var gj, ei, ao, qy, jZ, j0, qz, qA, qB, qC, qD, gk, qE, qF, qG, ej int32
	var dh, j1, qH, qI, qJ, qK, qL, qM, qN, gl, qO, qP, j2, aS, qQ, j3 int32
	var gm, qR, j4, qS, qT, ek, qU, qV, el, qW, j5, qX, j6, qY, j7, qZ int32
	var j8, j9, q0, q1, q2, q3, q4, q5, gn, q6, q7, q8, ka, q9, aE, ra int32
	var rb, rc, kb, kc, bA, rd, kd, gp, gq, em, re, bB, en, rf, bC, rg int32
	var ke, rh, eo, ri, kf, rj, rk, ep, eq, gr, rl, rm, kg, kh, rn, gs int32
	var ro, ki, rp, er, kj, rq, rr, bX, kk, rs, kl, rt, km, gt, kn, ko int32
	var kp, kq, bY, bZ, bD, b0, b1, b2, ru, rv, rw, kr, rx, gu, ry, gv int32
	var rz, gw, rA, di, rB, rC, rD, rE, rF, ks, rG, rH, kt, ku, rI, rJ int32
	var rK, rL, rM, rN, rO, dj, rP, rQ, kv, gx, rR, rS, kw, kx, es, ky int32
	var b3, kz, rT, dk, rU, rV, gy, rW, rX, et, gz, rY, kA, rZ, r0, eu int32
	var r1, r2, kB, r3, gA, r4, ev, r5, gB, gC, r6, r7, r8, dl, r9, sa int32
	var sb, sc, sd, kC, gD, se, ew, ex, sf, sg, sh, si, sj, sk, kD, sl int32
	var sm, sn, kE, so, kF, az, at, dm, dn, bE, bF, au, sp, kG, kH, gE int32
	var kI, kJ, kK, sq, kL, kM, kN, gF, ey, aA, aT, sr, kO, ss, st, su int32
	var sv, sw, kP, sx, sy, ez, kQ, sz, eA, sA, sB, sC, sD, sE, sF, sG int32
	var sH, kR, sI, sJ, gG, sK, kS, sL, sM, gH, sN, sO, sP, sQ, sR, sS int32
	var kT, sT, sU, sV, kU, sW, be, sX, eB, sY, kV, kW, kX, kY, b4, eC int32
	var kZ, gI, gJ, k0, gK, k1, k2, k3, gL, bG, b5, gM, k4, sZ, s0, k5 int32
	var k6, k7, eD, k8, k9, s1, eE, s2, s3, la, eF, eG, gN, gO, gP, aU int32
	var bf, s4, gQ, lb, lc, ld, b6, bH, bI, eH, le, lf, lg, am, b7, eI int32
	var s5, s6, s7, s8, gR, do, dp, J, s9, lh, ta, tb, tc, td, te, tf int32
	var tg, th, dq, ti, tj, tk, tl, tm, tn, to, li, tp, lj, eJ, tq, lk int32
	var ll, tr, ts, lm, tt, tu, tv, tw, tx, ty, ln, tz, tA, tB, tC, tD int32
	var lo, tE, aV, tF, lp, tG, tH, ap, tI, eK, tJ, eL, tK, lq, eM, tL int32
	var gS, b8, lr, ls, lt, lu, gT, lv, lw, lx, gU, ly, lz, tM, dr, ds int32
	var tN, lA, tO, lB, lC, gV, Q, gW, bg, tP, lD, tQ, tR, tS, tT, tU int32
	var gX, tV, tW, tX, dt, gY, lE, tY, tZ, t0, t1, t2, t3, t4, lF, t5 int32
	var lG, t6, t7, lH, t8, eN, gZ, t9, lI, ua, ub, lJ, uc, ud, ue, uf int32
	var ug, uh, ui, g0, uj, uk, ul, lK, um, eO, un, lL, aF, g1, uo, lM int32
	var up, uq, ur, us, ut, lN, uu, uv, b9, lO, uw, ux, uy, uz, uA, uB int32
	var uC, eP, uD, eQ, uE, uF, uG, du, uH, lP, uI, uJ, dv, uK, g2, g3 int32
	var uL, lQ, uM, uN, lR, lS, uO, uP, uQ, g4, g5, g6, uR, uS, uT, uU int32
	var uV, uW, lT, uX, uY, uZ, lU, u0, aq, u1, dw, lV, lW, lX, eR, dx int32
	var lY, lZ, dy, l4, l5, eS, l6, dz, l7, l8, dA, l9, g7, eT, dB, ma int32
	var mb, dC, mc, md, me, aB, av, aC, bh, u2, eU, eV, g8, g9, mf, ha int32
	var mg, mh, hb, dD, dE, dF, ca, cb, cc, eW, eX, mi, mj, hc, mk, ml int32
	var mm, eY, eZ, u3, mn, u4, mo, u5, bJ, aW, mp, bK, u6, e0, e1, mq int32
	var mr, aG, aH, aI, aJ, aK, u7, ms, mt, hd, mu, mv, mw, mx, e2, e3 int32
	var e4, my, e5, dG, e6, e7, e8, u8, u9, va, mz, mA, e9, mB, he, hf int32
	var hg, hh, vb, dH, fa, bL, hi, hj, hk, fb, hl, hm, W, hn, X, Y int32
	var ar, Z, aa, ab, ac, ad, ae, af, ag, ah, vc, vd, ve, aw, vf, fc int32
	var mC, vg, vh, vi, mD, vj, vk, vl, mE, vm, ho, vn, mF, mG, mH, hp int32
	var hq, hr, mI, mJ, hs, mK, mL, mM, mN, vo, ht, fd, mO, hu, hv, hw int32
	var hx, mP, ax, hy, bM, hz, aj, vp, mQ, hA, hB, fe, vq, bN, ff, vr int32
	var bO, vs, mR, vt, fg, vu, mS, vv, vw, fh, fi, hC, vx, vy, mT, mU int32
	var vz, hD, vA, mV, vB, fj, mW, vC, vD, cd, mX, vE, mY, vF, mZ, hE int32
	var m0, m1, m2, m3, ce, cf, bP, cg, ch, ci, vG, vH, vI, vJ, hF, vK int32
	var hG, vL, hH, vM, dI, vN, vO, vP, vQ, vR, m4, vS, vT, m5, m6, vU int32
	var vV, vW, vX, vY, vZ, v0, dJ, v1, v2, m7, hI, v3, v4, m8, m9, fk int32
	var na, cj, nb, v5, dK, v6, v7, hJ, v8, v9, fl, hK, wa, nc, wb, wc int32
	var fm, wd, we, nd, wf, hL, wg, fn, wh, hM, hN, wi, wj, wk, dL, wl int32
	var wm, wn, wo, wp, ne, hO, wq, fo, fp, wr, ws, wt, wu, wv, ww, nf int32
	var wx, wy, wz, ng, wA, nh, ak, L, ck, bi, aL, an, aM, wB, ni, wC int32
	var wD, wE, wF, wG, fq, wH, wI, wJ, wK, fr, hP, hQ, hR, wL, wM, wN int32
	var wO, wP, wQ, wR, wS, nj, wT, wU, nk, wV, nl, nm, wW, wX, wY, wZ int32
	var w0, w1, fs, w2, w3, w4, nn, w5, no, w6, w7, cl, w8, np, w9, xa int32
	var xb, xc, xd, xe, xf, xg, ft, xh, xi, xj, xk, xl, xm, xn, hS, xo int32
	var nq, xp, xq, hT, xr, xs, hU, xt, nr, xu, ns, nt, xv, xw, xx, xy int32
	var xz, nu, xA, xB, xC, xD, xE, xF, xG, xH, xI, cm, xJ, hV, xK, xL int32
	var xM, xN, xO, nv, xP, xQ, fu, nw, xR, xS, xT, xU, xV, xW, xX, nx int32
	var xY, hW, ny, xZ, fv, x0, x1, x2, nz, x3, x4, x5, x6, x7, x8, x9 int32
	var nA, ya, yb, yc, nB, yd, aX, ye, yf, hX, yg, nC, yh, yi, yj, dM int32
	var bj, aY, yk, nD, yl, ym, yn, yo, yp, aZ, yq, yr, ys, yt, yu, yv int32
	var yw, yx, yy, fw, nE, cn, dN, fx, hY, hZ, h0, h1, yz, yA, yB, yC int32
	var yD, yE, yF, co, yG, yH, yI, fy, yJ, yK, dO, nF, h2, aN, yL, nG int32
	var yM, yN, h3, yO, h4, h5, yP, h6, yQ, yR, yS, yT, yU, nH, yV, yW int32
	var fz, nI, yX, yY, yZ, y0, y1, y2, y3, nJ, y4, h7, nK, y5, fA, y6 int32
	var y7, y8, nL, y9, za, zb, zc, zd, ze, zf, nM, zg, zh, zi, nN, nO int32
	var zj, h8, zk, zl, h9, zm, zn, nP, fB, zo, zp, zq, fC, zr, zs, zt int32
	var cp, cq, zu, zv, zw, nQ, zx, dP, dQ, dR, zy, zz, zA, zB, zC, zD int32
	var a0, zE, zF, zG, nR, zH, bk, zI, fD, zJ, ia, zK, nS, nT, nU, zL int32
	var cr, cs, fE, dS, ct, cu, cv, zM, fF, zN, zO, zP, nV, zQ, zR, nW int32
	var nX, dT, dU, zS, nY, dV, zT, zU, zV, K, as, R, ib, cw, ic, cx int32
	var id, cy, N, cz, cA, cB, O, cC, S, P, cD, dW, cE, cF, T, U int32
	var ai, zW, zX, ie, ig, zY, nZ, zZ, n0, fG, cG, ih, z0, z1, z2, dX int32
	var z3, n1, fH, ii, al, z4, n2, n3, n4, n5, n6, a1, dY, ij, ik, dZ int32
	var bl, fI, a2, fJ, il, d0, fK, bm, z5, n7, z6, z7, V, z8, n8, z9 int32
	var d1, im, Aa, in, Ab, Ac, Ad, Ae, Af, n9, Ag, Ah, io, ip, Ai, Aj int32
	var Ak, Al, Am, An, Ao, iq, Ap, oa, Aq, Ar, aD, As, ob, At, Au, Av int32
	var oc, Aw, od, Ax, oe, of, og, Ay, Az, AA, AB, AC, AD, oh, AE, AF int32
	var AG, oi, AH, fL, AI, oj, AJ, ir, ok, fM, ay, bn, bQ, AK, ol, om int32
	var on, oo, op, cH, oq, bR, or, bS, AL, AM, os, AN, AO, d2, bo, AP int32
	var AQ, fN, is, AR, AS, AT, AU, AV, AW, it, AX, AY, AZ, fO, iu, iv int32
	var A0, A1, A2, A3, A4, A5, A6, A7, ot, A8, A9, ou, Ba, Bb, Bc, Bd int32
	var Be, Bf, Bg, iw, Bh, Bi, Bj, ov, Bk, ix, Bl, fP, Bm, Bn, Bo, Bp int32
	var Bq, Br, iy, Bs, Bt, Bu, fQ, iz, iA, Bv, Bw, Bx, By, Bz, BA, BB int32
	var BC, ow, BD, BE, ox, BF, BG, BH, BI, BJ, BK, BL, iB, BM, BN, BO int32
	var oy, BP, iC, BQ, iD, BR, BS, oz, d3, BT, BU, fR, BV, BW, BX, oA int32
	var iE, iF, BY, oB, oC, iG, BZ, iH, oD, B0, iI, B1, oE, iJ, oF, fS int32
	var oG, oH, oI, oJ, oK, iK, oL, iL, iM, B2, oM, B3, oN, fT, oO, oP int32
	var oQ, oR, oS, oT, oU, fU, cI, iN, bp, cJ, bq, cK, br, bs, bt, bu int32
	var bv, B4, fV, B5, fW, oV, B6, B7, B8, B9, Ca, aO, Cb, Cc, Cd, Ce int32
	var Cf, Cg, Ch, Ci, Cj, Ck, fX, oW, cL, d4, fY, iO, iP, iQ, iR, iS int32
	var Cl, Cm, Cn, Co, Cp, Cq, Cr, d5, Cs, Ct, Cu, fZ, Cv, Cw, d6, oX int32
	var iT, a3, Cx, oY, Cy, Cz, f0, CA, CB, CC, iU, CD, CE, oZ, f1, CF int32
	var CG, o0, CH, f2, CI, CJ, CK, cM, cN, CL, CM, CN, o1, CO, f3, f4 int32
	var f5, CP, CQ, CR, CS, CT, CU, aP, CV, CW, CX, o2, CY, bw, CZ, iV int32
	var bx, f6, o3, o4, o5, o6, d7, o7, iW, o8, o9, iX, pa, pb, pc, cO int32
	var iY, f7, C0, pd, C1, C2, C3, C4, C5, pe, C6, C7, aQ, iZ, C8, C9 int32
	var Da, Db, Dc, Dd, De, pf, Df, Dg, pg, i0, ph, pi, i1, Dh, pj, Di int32
	var Dj, Dk, Dl, pk, Dm, Dn, Do, Dp, Dq, Dr, pl, Ds, Dt, Du, Dv, Dw int32
	var pm, f8, Dx, i2, Dy, pn, po, Dz, d8, cP, f9, d9, ea, eb, DA, DB int32
	var DC, DD, pp, DE, pq, DF, pr, ps, pt, ga, gb, DG, pu, gc, DH, DI int32
	var cQ, cR, cS, cT, cU, cV, bT, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, DJ, i3, i4, i5, gd, i6, i7, i8 int32
	var i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var jp, DK, jq, DL, DM, DN, DO, DP, pv, DQ, DR, ec, pw, DS, DT, DU int32
	var DV, DW, DX, DY, jr, DZ, D0, px, ed, py, D1, D2, pz, D3, D4, D5 int32
	var D6, js, D7, pA, D8, D9, pB, pC, Ea, Eb, Ec, Ed, Ee, Ef, pD, Eg int32
	var Eh, Ei, Ej, Ek, pE, jt, ju, ge, gf, jv, jw, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, El, gg, Em int32
	var pF, En, Eo, Ep, Eq, Er, pG, Es, Et, aR, jP, Eu, Ev, Ew, Ex, Ey int32
	var Ez, EA, pH, EB, EC, pI, jQ, pJ, pK, jR, ED, pL, EE, EF, EG, EH int32
	var pM, EI, EJ, EK, EL, EM, EN, pN, EO, EP, EQ, ER, ES, ET, EU, EV int32
	var EW, EX, EY, EZ, jS, E0, E1, E2, E3, E4, E5, E6, E7, pO, E8, E9 int32
	var Fa, Fb, Fc, Fd, Fe, pP, Ff, Fg, Fh, Fi, Fj, Fk, Fl, e, f, g int32
	var h, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, Fm, Fn, Fo, Fp, Fq, Fr, I, Fs, Ft int32
	var Fu int32
	_, _, _ = u4, zs, CJ
	G = 0
	pQ = m.G1
	if pQ == 2 {
		goto ai
	}
	F = l0
	bU = l1
	dd = l2
	ee = l3
	jT = G
	gh = G
	de = G
	a4 = G
	df = G
	a5 = G
	jU = G
	a6 = G
	a7 = G
	a8 = G
	bV = G
	a9 = G
	ef = G
	bW = G
	ba = G
	bb = G
	by = G
	bc = G
	eg = G
	bz = G
	bd = G
aj:
	qk = m.G1
	if qk == 2 {
		goto ak
	}
	d = G
al:
	qr = m.G1
	if qr == 0 {
		goto am
	}
	c = jT
	eh = jU
an:
	qu = m.G1
	if qu == 0 {
		goto ao
	}
	gj = ee
	ei = gh
	ao = eh
ap:
	qy = m.G1
	jZ = 0
	if base.B2i32(qy == jZ)|base.B2i32(d == jZ) != 0 {
		goto aq
	}
	aE = eg
ar:
	ra = m.G1
	if ra == 0 {
		goto as
	}
	kc = gj
	bA = ef
at:
	rd = m.G1
	if rd == 0 {
		goto au
	}
	bY = bU
	bZ = dd
	bD = kc
	b0 = ei
	b1 = de
	b2 = df
av:
	ru = m.G1
	if ru == 0 {
		goto aw
	}
ax:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(d == 1) != 0 {
		goto ay
	}
	gu = bY
az:
	ry = m.G1
	if ry == 0 {
		az = gu
		at = bZ
		dm = bD
		dn = b0
		bE = b1
		bF = b2
		au = bA
		goto i
	}
	gv = gu
aA:
	rz = m.G1
	if rz != 0 {
		goto aB
	}
	gw = 0
aC:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(d == 2) != 0 {
		goto aD
	}
	kF = gv
aE:
	az = kF
	at = bZ
	dm = bD
	dn = b0
	bE = b1
	bF = b2
	au = gw
i:
	sp = m.G1
	if sp == 0 {
		goto aF
	}
	gF = dm
	ey = dn
	aA = bV
	aT = bW
aG:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(d == 3) != 0 {
		goto aH
	}
	be = by
aI:
	sX = m.G1
	if sX == 0 {
		goto aJ
	}
	kW = gF
	kX = ba
	kY = bb
	b4 = bz
aK:
	eC = kW
	kZ = ey
	gI = bE
	gJ = a4
	k0 = bF
	gK = a5
	k1 = a6
	k2 = a7
	k3 = a8
	gL = a9
	bG = kX
	b5 = kY
	gM = bc
	k4 = bd
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = m.G1
	if sZ == 0 {
		goto aM
	}
	eF = eC
	eG = kZ
	gN = k0
	gO = k1
	gP = k2
	aU = k3
	bf = k4
aN:
	s4 = m.G1
	if s4 == 0 {
		goto aO
	}
	lb = eF
	lc = eG
	ld = gO
	b6 = gM
aP:
	bH = lb
	bI = lc
	eH = gI
	le = gJ
	lf = gN
	lg = gK
	am = ld
	b7 = gP
	eI = gL
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s5 = m.G1
	if s5 == 0 {
		goto aR
	}
	do = le
	dp = lf
	J = lg
aS:
	s9 = m.G1
	if dp != 0 {
		goto aT
	}
	lh = 1
aU:
	if lh != 0 {
		goto aV
	}
	bJ = eH
	aW = do
	mp = dp
	bK = eI
aW:
	u6 = m.G1
	if u6 == 0 {
		goto aX
	}
	mq = mp
	mr = am
aY:
	aG = bJ
	aH = aW
	aI = mq
	aJ = mr
	aK = bK
b:
	u7 = m.G1
	if u7 == 0 {
		goto aZ
	}
	mu = bH
	mv = bI
	mw = b7
a0:
	mx = mu
	e2 = mv
	e3 = aG
	e4 = aH
	my = aI
	e5 = J
	dG = aJ
	e6 = mw
	e7 = aK
	e8 = b6
a1:
	u8 = m.G1
	if u8 == 0 {
		goto a2
	}
	he = mx
	hf = my
	hg = bG
	hh = b5
a3:
	vb = m.G1
	if vb == 0 {
		K = F
		as = az
		R = at
		ib = he
		cw = e2
		ic = e3
		cx = e4
		id = hf
		cy = e5
		N = ao
		cz = dG
		cA = e6
		cB = aU
		O = aA
		cC = e7
		S = au
		P = aT
		cD = hg
		dW = hh
		cE = be
		cF = e8
		T = aE
		U = b4
		ai = bf
		goto x
	}
	dH = az
	fa = at
	bL = he
	hi = e2
	hj = e3
	hk = e4
	fb = hf
	hl = e5
	hm = ao
	W = dG
	hn = e6
	X = aU
	Y = aA
	ar = e7
	Z = au
	aa = aT
	ab = hg
	ac = hh
	ad = be
	ae = e8
	af = aE
	ag = b4
	ah = bf
a4:
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(d == 7) != 0 {
		goto a5
	}
	aw = hj
a6:
	vf = m.G1
	if vf == 0 {
		goto a7
	}
	mP = bL
	ax = hi
	hy = hk
	bM = hl
	hz = hm
	aj = hn
a8:
	vp = m.G1
	if vp == 0 {
		goto a9
	}
	ce = dH
	cf = fa
	bP = mP
	cg = hy
	ch = fb
	ci = hz
ba:
	vG = m.G1
	if vG == 0 {
		goto bb
	}
bc:
	vH = m.G1
	if base.B2i32(vH == 0)|base.B2i32(d == 8) != 0 {
		goto bd
	}
	hF = ce
be:
	vK = m.G1
	if vK == 0 {
		ak = hF
		L = cf
		ck = bP
		bi = cg
		aL = ch
		an = bM
		aM = ci
		goto j
	}
	hG = hF
bf:
	vL = m.G1
	if vL != 0 {
		goto bg
	}
	hH = 0
bh:
	vM = m.G1
	if base.B2i32(vM == 0)|base.B2i32(d == 9) != 0 {
		goto bi
	}
	nh = hG
bj:
	ak = nh
	L = cf
	ck = bP
	bi = cg
	aL = ch
	an = hH
	aM = ci
j:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(d == 10) != 0 {
		goto bk
	}
	no = ck
bl:
	w6 = m.G1
	if w6 == 0 {
		goto bm
	}
	cl = no
bn:
	w8 = m.G1
	if cl != 0 {
		goto bo
	}
	np = 1
bp:
	if np != 0 {
		goto bq
	}
br:
	xG = m.G1
	if base.B2i32(xG == 0)|base.B2i32(d == 12) != 0 {
		goto bs
	}
	cm = bi
bt:
	xJ = m.G1
	if base.B2i32(xJ == 0)|base.B2i32(d == 13) != 0 {
		goto bu
	}
	aX = cl
bv:
	ye = m.G1
	if ye == 0 {
		goto bw
	}
	dM = aw
	bj = aL
	aY = aM
bx:
	yk = m.G1
	if base.B2i32(yk == 0)|base.B2i32(d == 14) != 0 {
		goto by
	}
	bk = cm
bz:
	zI = m.G1
	if zI == 0 {
		goto bA
	}
	cr = ak
	cs = aX
	fE = ax
	dS = dM
	ct = an
	cu = aj
	cv = ar
bB:
	zM = m.G1
	if zM == 0 {
		goto bC
	}
	fF = F
bD:
	zN = m.G1
	if base.B2i32(zN == 0)|base.B2i32(d == 15) != 0 {
		goto bE
	}
	nV = dS
bF:
	zQ = m.G1
	if zQ == 0 {
		goto bG
	}
	nW = fE
bH:
	nX = fF
	dT = nW
	dU = nV
bI:
	zS = m.G1
	if zS == 0 {
		goto bJ
	}
	dV = nX
bK:
	zT = m.G1
	if base.B2i32(zT == 0)|base.B2i32(d == 16) != 0 {
		goto bL
	}
bM:
	zV = m.G1
	if zV == 0 {
		cQ = dV
		cR = cr
		cS = L
		cT = cs
		cU = dT
		cV = dU
		bT = bk
		cW = bj
		cX = ct
		cY = aY
		cZ = W
		c0 = cu
		c1 = X
		c2 = Y
		c3 = cv
		c4 = Z
		c5 = aa
		c6 = ab
		c7 = ac
		c8 = ad
		c9 = ae
		da = af
		db = ag
		dc = ah
		goto d
	}
	K = dV
	as = cr
	R = L
	ib = cs
	cw = dT
	ic = dU
	cx = bk
	id = bj
	cy = ct
	N = aY
	cz = W
	cA = cu
	cB = X
	O = Y
	cC = cv
	S = Z
	P = aa
	cD = ab
	dW = ac
	cE = ad
	cF = ae
	T = af
	U = ag
	ai = ah
x:
	zW = m.G1
	if zW == 0 {
		goto bN
	}
	fG = ib
	cG = ic
	ih = id
bO:
	z0 = m.G1
	if base.B2i32(z0 == 0)|base.B2i32(d == 17) != 0 {
		goto bP
	}
	dX = fG
bQ:
	z3 = m.G1
	if z3 == 0 {
		goto bR
	}
	fH = dX
	ii = ih
	al = dW
bS:
	z4 = m.G1
	if z4 == 0 {
		goto bT
	}
	n3 = fH
	n4 = ii
	n5 = cz
	n6 = cE
	a1 = cF
bU:
	dY = n3
	ij = cw
	ik = cG
	dZ = cx
	bl = n4
	fI = cy
	a2 = n5
	fJ = cA
	il = cB
	d0 = cC
	fK = cD
	bm = n6
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z5 = m.G1
	if base.B2i32(z5 == 0)|base.B2i32(d == 18) != 0 {
		goto bW
	}
	V = il
bX:
	z8 = m.G1
	if z8 == 0 {
		goto bY
	}
	d1 = ij
	im = ik
bZ:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(d == 19) != 0 {
		goto b0
	}
	fL = im
b1:
	AI = m.G1
	if AI == 0 {
		goto b2
	}
	fM = dY
	ay = fI
	bn = fJ
	bQ = fK
b3:
	AK = m.G1
	if AK == 0 {
		goto b4
	}
	on = fM
	oo = d1
	op = dZ
	cH = d0
b5:
	oq = on
	bR = oo
	or = fL
	bS = op
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AL = m.G1
	if AL == 0 {
		goto b7
	}
	d2 = oq
	bo = or
b8:
	AP = m.G1
	if AP == 0 {
		goto b9
	}
	is = d2
ca:
	AR = m.G1
	if base.B2i32(AR == 0)|base.B2i32(d == 20) != 0 {
		goto cb
	}
	ix = is
cc:
	Bl = m.G1
	if Bl == 0 {
		d3 = ix
		goto y
	}
	fP = ix
cd:
	Bm = m.G1
	if base.B2i32(Bm == 0)|base.B2i32(d == 21) != 0 {
		goto ce
	}
	iC = fP
cf:
	BQ = m.G1
	if BQ == 0 {
		d3 = iC
		goto y
	}
	iD = iC
cg:
	BR = m.G1
	if BR == 0 {
		goto ch
	}
	oz = iD
ci:
	d3 = oz
y:
	BT = m.G1
	if BT == 0 {
		goto cj
	}
	fR = bo
ck:
	BV = m.G1
	if base.B2i32(BV == 0)|base.B2i32(d == 22) != 0 {
		goto cl
	}
	oA = fR
cm:
	iE = d3
	iF = oA
cn:
	BY = m.G1
	if BY == 0 {
		goto co
	}
	oH = iE
	oI = bR
	oJ = bS
cp:
	oK = oH
	iK = oI
	oL = iF
	iL = oJ
	iM = cH
cq:
	B2 = m.G1
	if B2 == 0 {
		goto cr
	}
	oP = oK
	oQ = oL
	oR = bl
	oS = a2
	oT = bm
cs:
	oU = oP
	fU = iK
	cI = oQ
	iN = iL
	bp = oR
	cJ = ay
	bq = oS
	cK = bn
	br = V
	bs = iM
	bt = bQ
	bu = oT
	bv = a1
ct:
	B4 = m.G1
	if B4 != 0 {
		goto cu
	}
	fV = c + 24
cv:
	B5 = m.G1
	if base.B2i32(B5 == 0)|base.B2i32(d == 23) != 0 {
		goto cw
	}
	bw = iN
cx:
	CZ = m.G1
	if CZ == 0 {
		goto cy
	}
	cO = as
	iY = fV
	f7 = fU
cz:
	C0 = m.G1
	if base.B2i32(C0 == 0)|base.B2i32(d == 24) != 0 {
		goto cA
	}
cB:
	Dw = m.G1
	if Dw == 0 {
		goto cC
	}
	d8 = cO
	cP = iY
	f9 = f7
	d9 = cI
	ea = cJ
	eb = cK
cD:
	DA = m.G1
	if DA == 0 {
		goto cE
	}
cF:
	DB = m.G1
	if base.B2i32(DB == 0)|base.B2i32(d == 25) != 0 {
		goto cG
	}
	pp = d9
cH:
	DE = m.G1
	if DE == 0 {
		goto cI
	}
	pr = K
	ps = f9
cJ:
	pt = pr
	ga = ps
	gb = pp
cK:
	DG = m.G1
	if DG == 0 {
		goto cL
	}
	gc = pt
cM:
	DH = m.G1
	if base.B2i32(DH == 0)|base.B2i32(d == 26) != 0 {
		goto cN
	}
cO:
	cQ = gc
	cR = d8
	cS = R
	cT = cP
	cU = ga
	cV = gb
	bT = bw
	cW = bp
	cX = ea
	cY = N
	cZ = bq
	c0 = eb
	c1 = br
	c2 = O
	c3 = bs
	c4 = S
	c5 = P
	c6 = bt
	c7 = al
	c8 = bu
	c9 = bv
	da = T
	db = U
	dc = ai
d:
	DJ = m.G1
	if DJ == 0 {
		goto cP
	}
	i3 = cQ
	i4 = cR
	i5 = cS
	gd = cT
	i6 = cU
	i7 = cV
	i8 = bT
	i9 = cW
	ja = cX
	jb = cY
	jc = cZ
	jd = c0
	je = c1
	jf = c2
	jg = c3
	jh = c4
	ji = c5
	jj = c6
	jk = c7
	jl = c8
	jm = c9
	jn = da
	jo = db
	jp = dc
cQ:
	DK = m.G1
	if base.B2i32(DK == 0)|base.B2i32(d == 27) != 0 {
		goto cR
	}
cS:
	Ek = m.G1
	if Ek == 0 {
		goto cT
	}
	pE = i3
	jt = i4
	ju = i5
	ge = gd
	gf = c
	jv = i6
	jw = i7
	jx = i8
	jy = i9
	jz = ja
	jA = jb
	jB = jc
	jC = jd
	jD = je
	jE = jf
	jF = jg
	jG = jh
	jH = ji
	jI = jj
	jJ = jk
	jK = jl
	jL = jm
	jM = jn
	jN = jo
	jO = jp
cU:
	El = m.G1
	if El != 0 {
		goto cV
	}
	gg = gf + 32
cW:
	Em = m.G1
	if base.B2i32(Em == 0)|base.B2i32(d == 28) != 0 {
		goto cX
	}
cY:
	ES = m.G1
	if base.B2i32(ES == 0)|base.B2i32(d == 29) != 0 {
		goto cZ
	}
c0:
	Fl = m.G1
	if Fl == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT - 100
	pU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(pU)))
	pV = *(*int32)(unsafe.Add(a, uint32(H)))
	pW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	pX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	pY = *(*int32)(unsafe.Add(a, uint32(H)+16))
	pZ = *(*int32)(unsafe.Add(a, uint32(H)+20))
	p0 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	p1 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	p2 = *(*int32)(unsafe.Add(a, uint32(H)+32))
	p3 = *(*int32)(unsafe.Add(a, uint32(H)+36))
	p4 = *(*int32)(unsafe.Add(a, uint32(H)+40))
	p5 = *(*int32)(unsafe.Add(a, uint32(H)+44))
	p6 = *(*int32)(unsafe.Add(a, uint32(H)+48))
	p7 = *(*int32)(unsafe.Add(a, uint32(H)+52))
	p8 = *(*int32)(unsafe.Add(a, uint32(H)+56))
	p9 = *(*int32)(unsafe.Add(a, uint32(H)+60))
	qa = *(*int32)(unsafe.Add(a, uint32(H)+64))
	qb = *(*int32)(unsafe.Add(a, uint32(H)+68))
	qc = *(*int32)(unsafe.Add(a, uint32(H)+72))
	qd = *(*int32)(unsafe.Add(a, uint32(H)+76))
	qe = *(*int32)(unsafe.Add(a, uint32(H)+80))
	qf = *(*int32)(unsafe.Add(a, uint32(H)+84))
	qg = *(*int32)(unsafe.Add(a, uint32(H)+88))
	qh = *(*int32)(unsafe.Add(a, uint32(H)+92))
	qi = *(*int32)(unsafe.Add(a, uint32(H)+96))
	qj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	F = pV
	bU = qj
	dd = pW
	ee = pX
	jT = pY
	gh = pZ
	de = p0
	a4 = p1
	df = p2
	a5 = p3
	jU = p4
	a6 = p5
	a7 = p6
	a8 = p7
	bV = p8
	a9 = p9
	ef = qa
	bW = qb
	ba = qc
	bb = qd
	by = qe
	bc = qf
	eg = qg
	bz = qh
	bd = qi
	goto aj
a:
	Fm = m.G2
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)))
	*(*int32)(unsafe.Add(a, uint32(Fn))) = E
	Fo = m.G2
	Fp = m.G2
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)))
	*(*int32)(unsafe.Add(a, uint32(Fo))) = Fq + 4
	Fr = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(Fr)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(I)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(I)+96)) = D
	Fs = m.G2
	Ft = m.G2
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)))
	*(*int32)(unsafe.Add(a, uint32(Fs))) = Fu + 100
	m.StepsLeft = b
	return 0
ak:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	d = qq
	goto al
am:
	qs = m.G0
	jV = qs - 624
	m.G0 = jV
	qt = *(*int32)(unsafe.Add(a, _consts[104]))
	c = jV
	eh = base.B2i32(qt != 1)
	goto an
ao:
	if eh != 0 {
		dH = bU
		fa = dd
		bL = ee
		hi = gh
		hj = de
		hk = a4
		fb = df
		hl = a5
		hm = eh
		W = a6
		hn = a7
		X = a8
		Y = bV
		ar = a9
		Z = ef
		aa = bW
		ab = ba
		ac = bb
		ad = by
		ae = bc
		af = eg
		ag = bz
		ah = bd
		goto a4
	}
	dg = ee
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(dg+12)))
	if gi != 3 {
		goto c3
	}
	qw = *(*int32)(unsafe.Add(a, uint32(dg)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw+16)))
	dg = qx
	goto c2
z:
	gj = jX
	ei = gi
	ao = jY
	goto ap
c4:
	jX = dg
	jY = 0
	goto z
c3:
	switch gi - 1 {
	case 0, 1:
		goto c4
	default:
	}
	jW = dg + 8
	qv = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = jW
	jY = qv
	goto z
aq:
	j0 = 0
	qz = m.G1
	if qz == 2 {
		goto c5
	}
	ej = 16886317
	dh = 10
	j1 = j0
c6:
	qH = m.G1
	if qH == 2 {
		goto c7
	}
	gl = j0
c8:
	qO = m.G1
	if qO == 0 {
		goto c9
	}
	aS = j1
da:
	qQ = m.G1
	if qQ == 0 {
		goto db
	}
	gm = ej
dc:
	qR = m.G1
	j4 = 0
	if base.B2i32(qR == j4)|base.B2i32(gl == j4) != 0 {
		goto dd
	}
de:
	qT = m.G1
	if qT == 0 {
		goto df
	}
	ek = gm
A:
	qU = m.G1
	if qU == 0 {
		goto dg
	}
	el = ek
dh:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(gl == 1) != 0 {
		goto di
	}
	j7 = el
dj:
	qZ = m.G1
	if qZ == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	q9 = m.G1
	if q9 == 1 {
		e = F
		f = bU
		g = dd
		h = gj
		i = c
		j = ei
		k = de
		l = a4
		n = df
		o = a5
		p = ao
		q = a6
		r = a7
		s = a8
		t = bV
		u = a9
		v = ef
		w = bW
		x = ba
		y = bb
		z = by
		A = bc
		B = eg
		C = bz
		D = bd
		E = 0
		goto a
	}
	aE = ka
	goto ar
c5:
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC - 12
	qD = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(qD)))
	qE = *(*int32)(unsafe.Add(a, uint32(gk)))
	qF = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	qG = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	ej = qE
	dh = qF
	j1 = qG
	goto c6
C:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = j9
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = j8
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(gn)+8)) = aS
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 12
	ka = 0
	goto B
c7:
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK - 4
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	gl = qN
	goto c8
c9:
	qP = m.G0
	j2 = qP - 32
	m.G0 = j2
	aS = j2
	goto da
db:
	if ej != 0 {
		ek = ej
		goto A
	}
	j3 = 16938476
	if dh == 0 {
		ek = j3
		goto A
	}
	gm = j3
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn1038(m, 16864332, 582, 16804911, 16892082)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		j8 = gm
		j9 = 0
		goto C
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(aS)+28)) = dh
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = ek
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = dh
	qV = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = qV
	el = aS + 12
	goto dh
di:
	j5 = 0
	m.StepsLeft = b - 1
	qX = Fn3981(m, el, j5, j5)
	a = m.M
	b = m.StepsLeft
	j6 = 1
	qY = m.G1
	if qY == j6 {
		j8 = el
		j9 = j6
		goto C
	}
	j7 = qX
	goto dj
dk:
	m.G0 = aS + 32
	ka = j7
	goto B
as:
	rb = *(*int32)(unsafe.Add(a, _consts[2]))
	rc = *(*int32)(unsafe.Add(a, uint32(rb+548)))
	kb = int32(uint32(rc) >> 4)
	kc = kb
	bA = kb & 1
	goto at
au:
	if bU == 0 {
		goto dl
	}
	gt = bU
	kn = dd
	ko = ei
	kp = de
	kq = df
dm:
	bY = gt
	bZ = kn
	bD = gt - 2
	b0 = ko
	b1 = kp
	b2 = kq
	goto av
dl:
	kd = 0
	gp = 2
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	em = *(*int32)(unsafe.Add(a, uint32(gq)))
	re = *(*int32)(unsafe.Add(a, uint32(gq+4)))
	bB = em + re<<(uint(gp)%32)
	en = *(*int32)(unsafe.Add(a, uint32(gq+8)))
	rf = base.B2i32(uint32(bB) <= uint32(en))
	if uint32(bB) <= uint32(en) {
		az = gp
		at = kd
		dm = en
		dn = bB
		bE = em
		bF = rf
		au = bA
		goto i
	}
	bC = en
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rg = *(*int32)(unsafe.Add(a, uint32(bC+16)))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(rg))))
	rh = base.B2i32(ke&128 == 0)
	if ke&128 == 0 {
		goto do
	}
	eo = bC + 28
	ri = base.B2i32(uint32(eo) < uint32(bB))
	if uint32(eo) < uint32(bB) {
		bC = eo
		goto dn
	}
	az = gp
	at = kd
	dm = eo
	dn = bB
	bE = em
	bF = ri
	au = bA
	goto i
do:
	kf = 0
	rj = *(*int32)(unsafe.Add(a, uint32(bC+16)))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(rj))))
	if rk&128 != 0 {
		er = kf
		goto p
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	if ep == 0 {
		er = kf
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ep+8)))
	gr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if gr == 0 {
		goto dp
	}
	kg = *(*int32)(unsafe.Add(a, uint32(eq+8)))
	if gr != kg {
		goto dq
	}
	kh = 0
dr:
	m.StepsLeft = b - 1
	rn = Fn2453(m, ep, kh)
	a = m.M
	b = m.StepsLeft
	gs = rn
ds:
	if gs != 0 {
		er = gs
		goto p
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ep+8)))
	ki = ro
dt:
	rp = *(*int32)(unsafe.Add(a, uint32(ki - -64)))
	er = rp
p:
	kj = 8
	rq = *(*int32)(unsafe.Add(a, uint32(bC+kj)))
	rr = *(*int32)(unsafe.Add(a, uint32(rq+kj)))
	bX = *(*int32)(unsafe.Add(a, uint32(rr+52)))
	kk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bX == 0 {
		goto D
	}
	if bX&3 != 0 {
		goto D
	}
	if kk&31 == 5 {
		km = bX
		goto du
	}
D:
	if kk&8192 != 0 {
		goto dv
	}
	rs = *(*int32)(unsafe.Add(a, uint32(bX+16)))
	kl = rs
dw:
	rt = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = rt
du:
	gt = km
	kn = er
	ko = bB
	kp = em
	kq = rh
	goto dm
dp:
	rl = *(*int32)(unsafe.Add(a, uint32(eq)))
	if rl == 0 {
		ki = eq
		goto dt
	}
	rm = *(*int32)(unsafe.Add(a, uint32(eq - -64)))
	gs = rm
	goto ds
dq:
	kh = (gr-kg)>>2 - 1
	goto dr
dv:
	kl = bX + 8
	goto dw
aw:
	switch bD {
	case 0:
		az = bY
		at = bZ
		dm = bD
		dn = b0
		bE = b1
		bF = b2
		au = bA
		goto i
	default:
	case 8:
		gv = bY
		goto aA
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	rw = Fn3979(m, bY)
	a = m.M
	b = m.StepsLeft
	kr = 1
	rx = m.G1
	if rx == kr {
		e = F
		f = bY
		g = bZ
		h = bD
		i = c
		j = b0
		k = b1
		l = a4
		n = b2
		o = a5
		p = ao
		q = a6
		r = a7
		s = a8
		t = bV
		u = a9
		v = bA
		w = bW
		x = ba
		y = bb
		z = by
		A = bc
		B = aE
		C = bz
		D = bd
		E = kr
		goto a
	}
	gu = rw
	goto az
aB:
	gw = bA
	goto aC
aD:
	di = 0
	rB = m.G1
	if rB == 2 {
		goto dx
	}
	kt = di
	ku = di
dy:
	rI = m.G1
	if rI == 2 {
		goto dz
	}
	dj = di
dA:
	rP = m.G1
	if rP == 0 {
		goto dB
	}
	es = kt
	ky = di
	b3 = ku
	kz = di
dC:
	rT = m.G1
	if rT == 0 {
		goto dD
	}
	gz = es
dE:
	rY = m.G1
	kA = 0
	if base.B2i32(rY == kA)|base.B2i32(dj == kA) != 0 {
		goto dF
	}
	eu = gz
dG:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(dj == 1) != 0 {
		goto dH
	}
	gA = eu
dI:
	r4 = m.G1
	if r4 == 0 {
		gD = gA
		goto E
	}
	ev = gA
q:
	r5 = m.G1
	if r5 == 0 {
		goto dJ
	}
	gC = ev
dK:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(dj == 2) != 0 {
		goto dL
	}
	dl = gC
dM:
	r9 = m.G1
	if r9 == 0 {
		goto dN
	}
dO:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(dj == 3) != 0 {
		goto dP
	}
dQ:
	sc = m.G1
	if sc == 0 {
		goto dR
	}
	kC = dl
dS:
	gD = kC
E:
	se = m.G1
	if se == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	so = m.G1
	if so == 1 {
		e = F
		f = gv
		g = bZ
		h = bD
		i = c
		j = b0
		k = b1
		l = a4
		n = b2
		o = a5
		p = ao
		q = a6
		r = a7
		s = a8
		t = bV
		u = a9
		v = gw
		w = bW
		x = ba
		y = bb
		z = by
		A = bc
		B = aE
		C = bz
		D = bd
		E = 2
		goto a
	}
	kF = kE
	goto aE
dx:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 8
	rF = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(rF)))
	rG = *(*int32)(unsafe.Add(a, uint32(ks)))
	rH = *(*int32)(unsafe.Add(a, uint32(ks)+4))
	kt = rG
	ku = rH
	goto dy
k:
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = ex
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 4
	sk = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = ew
	*(*int32)(unsafe.Add(a, uint32(kD)+4)) = b3
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 8
	kE = 0
	goto F
dz:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 4
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	dj = rO
	goto dA
dB:
	rQ = m.G0
	kv = rQ - 16
	m.G0 = kv
	gx = *(*int32)(unsafe.Add(a, _consts[0]))
	rR = *(*int32)(unsafe.Add(a, uint32(gx)))
	rS = *(*int32)(unsafe.Add(a, uint32(gx+4)))
	kw = rR + rS<<2
	kx = *(*int32)(unsafe.Add(a, uint32(gx+8)))
	es = kx
	ky = base.B2i32(uint32(kw) <= uint32(kx))
	b3 = kv
	kz = kw
	goto dC
dD:
	if ky != 0 {
		ev = es
		goto q
	}
	dk = es
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = *(*int32)(unsafe.Add(a, uint32(dk+16)))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(rU))))
	if rV&128 == 0 {
		goto dV
	}
	gy = dk + 28
	if uint32(gy) < uint32(kz) {
		dk = gy
		goto dU
	}
	ev = gy
	goto q
dV:
	m.StepsLeft = b - 1
	rW = Fn5306(m, dk)
	a = m.M
	b = m.StepsLeft
	rX = *(*int32)(unsafe.Add(a, uint32(dk+8)))
	m.StepsLeft = b - 1
	et = Fn2448(m, rX)
	a = m.M
	b = m.StepsLeft
	if et == 2 {
		ev = et
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = rW
	*(*int32)(unsafe.Add(a, uint32(b3))) = et
	gz = et
	goto dE
dF:
	m.StepsLeft = b - 1
	rZ = Fn3932(m, 16905567, b3)
	a = m.M
	b = m.StepsLeft
	r0 = m.G1
	if r0 == 1 {
		ew = gz
		ex = 0
		goto k
	}
	eu = rZ
	goto dG
dH:
	m.StepsLeft = b - 1
	r2 = Fn3979(m, eu)
	a = m.M
	b = m.StepsLeft
	kB = 1
	r3 = m.G1
	if r3 == kB {
		ew = eu
		ex = kB
		goto k
	}
	gA = r2
	goto dI
dJ:
	gB = *(*int32)(unsafe.Add(a, _consts[105]))
	if gB != 0 {
		gD = gB
		goto E
	}
	gC = gB
	goto dK
dL:
	m.StepsLeft = b - 1
	r7 = Fn3987(m, 16902668, 6)
	a = m.M
	b = m.StepsLeft
	r8 = m.G1
	if r8 == 1 {
		ew = gC
		ex = 2
		goto k
	}
	dl = r7
	goto dM
dN:
	*(*int32)(unsafe.Add(a, _consts[105])) = dl
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn5141(m, dl)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == 1 {
		ew = dl
		ex = 3
		goto k
	}
	goto dQ
dR:
	sd = *(*int32)(unsafe.Add(a, _consts[105]))
	kC = sd
	goto dS
dT:
	m.G0 = b3 + 16
	kE = gD
	goto F
aF:
	kG = 0
	base.MemoryFill(m, c+32, kG, int32(548))
	*(*int32)(unsafe.Add(a, uint32(c+448))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = au
	kH = ao
	gE = 0
	kI = kG
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = kI + 12
	kK = gE + 1
	sq = *(*int32)(unsafe.Add(a, uint32(kH+8)))
	kL = *(*int32)(unsafe.Add(a, uint32(sq+112)))
	if kL != 0 {
		kH = kL
		gE = kK
		kI = kJ
		goto dW
	}
	kM = gE + 2
	*(*int32)(unsafe.Add(a, uint32(c+464))) = kM
	m.StepsLeft = b - 1
	kN = Fn6054(m, kM, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+468))) = kN
	gF = base.B2i32(kN != 0)
	ey = c + 428
	aA = kK
	aT = kJ
	goto aG
aH:
	kO = 0
	ss = m.G1
	if ss == 2 {
		goto dX
	}
	ez = F
	kQ = kO
dY:
	sz = m.G1
	if sz != 0 {
		goto dZ
	}
	eA = 0
d0:
	sA = m.G1
	sB = m.G1
	if sB == 2 {
		goto d1
	}
	kR = kO
d2:
	if base.B2i32(sA == 0)|base.B2i32(kR == 0) != 0 {
		goto d3
	}
	gG = ez
d4:
	sK = m.G1
	if sK == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	sW = m.G1
	if sW == 1 {
		e = F
		f = az
		g = at
		h = gF
		i = c
		j = ey
		k = bE
		l = a4
		n = bF
		o = a5
		p = ao
		q = a6
		r = a7
		s = a8
		t = aA
		u = a9
		v = au
		w = aT
		x = ba
		y = bb
		z = by
		A = bc
		B = aE
		C = bz
		D = bd
		E = 3
		goto a
	}
	be = kU
	goto aI
d6:
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = 0
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 4
	sS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = ez
	*(*int32)(unsafe.Add(a, uint32(kT)+4)) = eA
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV + 8
	kU = 0
	goto G
dX:
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv - 8
	sw = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(sw)))
	sx = *(*int32)(unsafe.Add(a, uint32(kP)))
	sy = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	ez = sx
	kQ = sy
	goto dY
dZ:
	eA = kQ
	goto d0
d1:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 4
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	kR = sH
	goto d2
d3:
	m.StepsLeft = b - 1
	sI = Fn604(m, ez)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		goto d6
	}
	gG = sI
	goto d4
d5:
	if gG < 0 {
		gH = eA
		goto H
	}
	kS = gG & 16777215
	sL = *(*int32)(unsafe.Add(a, _consts[106]))
	if sL <= kS {
		gH = eA
		goto H
	}
	sM = *(*int32)(unsafe.Add(a, uint32(kS*12)+uint32(_consts[107])))
	gH = sM
H:
	kU = gH
	goto G
aJ:
	eB = aA - 1
	sY = base.B2i32(2147483646 < uint32(eB))
	if 2147483646 < uint32(eB) {
		K = F
		as = az
		R = at
		ib = sY
		cw = ey
		ic = bE
		cx = a4
		id = bF
		cy = a5
		N = ao
		cz = a6
		cA = a7
		cB = a8
		O = aA
		cC = a9
		S = au
		P = aT
		cD = ba
		dW = bb
		cE = be
		cF = bc
		T = aE
		U = eB
		ai = bd
		goto x
	}
	kV = 0
	kW = ao
	kX = kV
	kY = kV
	b4 = eB
	goto aK
aM:
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = eC
	k5 = s0 + bG
	k6 = aT + k5
	k7 = 12
	eD = k6 - k7
	k8 = 8
	k9 = eC + k8
	s1 = *(*int32)(unsafe.Add(a, uint32(k9)))
	eE = *(*int32)(unsafe.Add(a, uint32(s1+148)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	m.StepsLeft = b - 1
	s2 = Fn6054(m, eE, k7)
	a = m.M
	b = m.StepsLeft
	s3 = 0
	*(*uint8)(unsafe.Add(a, uint32(eD+k8))) = uint8(s3)
	*(*int32)(unsafe.Add(a, uint32(eD+4))) = s2
	la = 0
	eF = base.B2i32(eE <= la)
	eG = k6
	gN = k5
	gO = la
	gP = eE
	aU = k9
	bf = eD
	goto aN
aO:
	if eF != 0 {
		mx = eF
		e2 = eG
		e3 = gI
		e4 = gJ
		my = gN
		e5 = gK
		dG = gO
		e6 = gP
		e7 = gL
		e8 = gM
		goto a1
	}
	gQ = 0
	lb = gQ
	lc = gQ
	ld = gQ
	b6 = eG - 8
	goto aP
aR:
	s6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	s7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7+104)))
	gR = *(*int32)(unsafe.Add(a, uint32(bI+s8)))
	do = gR
	dp = base.B2i32(base.B2i32(gR&14 == 0)&base.B2i32(170 < uint32(gR)) == 0)
	J = s6 + bH
	goto aS
aT:
	lh = s9
	goto aU
aV:
	ta = m.G1
	if base.B2i32(ta == 0)|base.B2i32(d == 4) != 0 {
		goto d7
	}
	aV = eH
d8:
	tF = m.G1
	if tF == 0 {
		goto d9
	}
	Q = do
	gW = dp
	bg = eI
ea:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(d == 5) != 0 {
		goto eb
	}
	eO = gW
ec:
	un = m.G1
	if un == 0 {
		goto ed
	}
	aF = aV
	g1 = eO
ee:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(d == 6) != 0 {
		goto ef
	}
	aq = g1
eg:
	u1 = m.G1
	if u1 == 0 {
		goto eh
	}
	bJ = aF
	aW = Q
	mp = aq
	bK = bg
	goto aW
d7:
	tb = m.G1
	if tb == 2 {
		goto ei
	}
	dq = do
ej:
	ti = m.G1
	if ti == 2 {
		goto ek
	}
	li = 0
el:
	tp = m.G1
	if tp == 0 {
		goto em
	}
	eJ = dq
en:
	tq = m.G1
	lk = 0
	if base.B2i32(tq == lk)|base.B2i32(li == lk) != 0 {
		goto eo
	}
	lm = eJ
ep:
	tt = m.G1
	if tt == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	tE = m.G1
	if tE == 1 {
		e = F
		f = az
		g = at
		h = bH
		i = c
		j = bI
		k = eH
		l = do
		n = dp
		o = J
		p = ao
		q = am
		r = b7
		s = aU
		t = aA
		u = eI
		v = au
		w = aT
		x = bG
		y = b5
		z = be
		A = b6
		B = aE
		C = b4
		D = bf
		E = 4
		goto a
	}
	aV = lo
	goto d8
ei:
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te - 4
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	dq = th
	goto ej
er:
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = ll
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	ln = 4
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty + ln
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = eJ
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD + ln
	lo = 0
	goto I
ek:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 4
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	li = to
	goto el
em:
	if 170 < uint32(dq) {
		goto es
	}
	lj = dq
et:
	eJ = lj
	goto en
es:
	lj = int32(uint32(dq) >> 4)
	goto et
eo:
	ll = 0
	m.StepsLeft = b - 1
	tr = Fn4333(m, eJ, ll)
	a = m.M
	b = m.StepsLeft
	ts = m.G1
	if ts == 1 {
		goto er
	}
	lm = tr
	goto ep
eq:
	lo = lm
	goto I
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	lp = aV + 12
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if tG&32 != 0 {
		goto eu
	}
	ap = lp
ev:
	if ap&3 == 0 {
		b8 = ap
		goto l
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if tI == 0 {
		goto ew
	}
	eK = ap + 1
	if eK&3 == 0 {
		b8 = eK
		goto l
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if tJ == 0 {
		dr = eK
		goto m
	}
	eL = ap + 2
	if eL&3 == 0 {
		b8 = eL
		goto l
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if tK == 0 {
		dr = eL
		goto m
	}
	lq = 3
	eM = ap + lq
	if eM&lq == 0 {
		b8 = eM
		goto l
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if tL == 0 {
		dr = eM
		goto m
	}
	gS = ap + 4
	if gS&3 != 0 {
		dr = gS
		goto m
	}
	b8 = gS
l:
	lr = b8 - 5
	ls = b8 - 4
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = 4
	lu = lr + lt
	gT = ls + lt
	lv = *(*int32)(unsafe.Add(a, uint32(gT)))
	lw = -2139062144
	if (16843008-lv|lv)&lw == lw {
		lr = lu
		ls = gT
		goto ex
	}
	lx = lu
	gU = gT
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = 1
	lz = lx + ly
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	if tM != 0 {
		lx = lz
		gU = gU + ly
		goto ey
	}
	dr = lz
m:
	ds = dr - ap
ez:
	tN = base.B2i32(ds != 2)
	if ds != 2 {
		gV = tN
		goto J
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	tO = base.B2i32(lA != 95)
	if lA != 95 {
		gV = tO
		goto J
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(ap+1))))
	lC = base.B2i32(uint32((lB-49)&255) < 9)
	if uint32((lB-49)&255) < 9 {
		aG = aV
		aH = ap
		aI = lC
		aJ = am
		aK = ds
		goto b
	}
	gV = lC
J:
	Q = ap
	gW = gV
	bg = ds
	goto ea
eu:
	tH = *(*int32)(unsafe.Add(a, uint32(lp)))
	ap = tH
	goto ev
ew:
	ds = 0
	goto ez
eb:
	lD = 0
	tQ = m.G1
	if tQ == 2 {
		goto eA
	}
	dt = aV
	gY = be
	lE = lD
eB:
	tY = m.G1
	if tY == 2 {
		goto eC
	}
	lF = lD
eD:
	t5 = m.G1
	if t5 == 0 {
		goto eE
	}
	eN = dt
	gZ = lE
eF:
	t9 = m.G1
	lI = 0
	if base.B2i32(t9 == lI)|base.B2i32(lF == lI) != 0 {
		goto eG
	}
	lJ = eN
eH:
	uc = m.G1
	if uc == 0 {
		goto eI
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	um = m.G1
	if um == 1 {
		e = F
		f = az
		g = at
		h = bH
		i = c
		j = bI
		k = aV
		l = Q
		n = gW
		o = J
		p = ao
		q = am
		r = b7
		s = aU
		t = aA
		u = bg
		v = au
		w = aT
		x = bG
		y = b5
		z = be
		A = b6
		B = aE
		C = b4
		D = bf
		E = 5
		goto a
	}
	eO = lK
	goto ec
eA:
	tR = m.G2
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tT - 12
	tU = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(tU)))
	tV = *(*int32)(unsafe.Add(a, uint32(gX)))
	tW = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	tX = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	dt = tV
	gY = tW
	lE = tX
	goto eB
eJ:
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = 0
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh + 4
	ui = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = eN
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(g0)+8)) = gZ
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul + 12
	lK = 0
	goto K
eC:
	tZ = m.G2
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = t1 - 4
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	lF = t4
	goto eD
eE:
	lG = dt + 12
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+1)))
	if t6&32 != 0 {
		goto eK
	}
	lH = lG
eL:
	t8 = *(*int32)(unsafe.Add(a, uint32(dt+8)))
	eN = t8
	gZ = lH
	goto eF
eK:
	t7 = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = t7
	goto eL
eG:
	m.StepsLeft = b - 1
	ua = Fn3992(m, gZ, eN, gY)
	a = m.M
	b = m.StepsLeft
	ub = m.G1
	if ub == 1 {
		goto eJ
	}
	lJ = ua
	goto eH
eI:
	lK = lJ
	goto K
ed:
	lL = base.B2i32(eO == 3145728)
	if eO == 3145728 {
		aG = aV
		aH = Q
		aI = lL
		aJ = am
		aK = bg
		goto b
	}
	aF = bg + 1
	g1 = lL
	goto ee
ef:
	lM = 0
	up = m.G1
	if up == 2 {
		goto eM
	}
	b9 = aF
	lO = lM
eN:
	uw = m.G1
	if uw == 2 {
		goto eO
	}
	eP = lM
eP:
	uD = m.G1
	if uD != 0 {
		goto eQ
	}
	eQ = base.B2i32(b9 < 0)
eR:
	uE = m.G1
	if uE == 0 {
		goto eS
	}
	du = eQ
eT:
	uH = m.G1
	lP = 0
	if base.B2i32(uH == lP)|base.B2i32(eP == lP) != 0 {
		goto eU
	}
	dv = b9
eV:
	uK = m.G1
	if uK == 0 {
		goto eW
	}
	g2 = dv
	g3 = du
eX:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(eP == 1) != 0 {
		goto eY
	}
eZ:
	uN = m.G1
	if uN == 0 {
		goto e0
	}
	lR = g2
	lS = g3
e1:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(eP == 2) != 0 {
		goto e2
	}
e3:
	uQ = m.G1
	if uQ == 0 {
		goto e4
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	u0 = m.G1
	if u0 == 1 {
		e = F
		f = az
		g = at
		h = bH
		i = c
		j = bI
		k = aF
		l = Q
		n = g1
		o = J
		p = ao
		q = am
		r = b7
		s = aU
		t = aA
		u = bg
		v = au
		w = aT
		x = bG
		y = b5
		z = be
		A = b6
		B = aE
		C = b4
		D = bf
		E = 6
		goto a
	}
	aq = lU
	goto eg
eM:
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us - 8
	ut = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(ut)))
	uu = *(*int32)(unsafe.Add(a, uint32(lN)))
	uv = *(*int32)(unsafe.Add(a, uint32(lN)+4))
	b9 = uu
	lO = uv
	goto eN
r:
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = g6
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV + 4
	uW = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = g4
	*(*int32)(unsafe.Add(a, uint32(lT)+4)) = g5
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 8
	lU = 0
	goto L
eO:
	ux = m.G2
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uz - 4
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	eP = uC
	goto eP
eQ:
	eQ = lO
	goto eR
eS:
	if eQ != 0 {
		g2 = b9
		g3 = eQ
		goto eX
	}
	uF = *(*int32)(unsafe.Add(a, _consts[2]))
	uG = *(*int32)(unsafe.Add(a, uint32(uF+552)))
	du = uG
	goto eT
eU:
	m.StepsLeft = b - 1
	uI = Fn1430(m, du, b9)
	a = m.M
	b = m.StepsLeft
	uJ = m.G1
	if uJ == 1 {
		g4 = b9
		g5 = du
		g6 = 0
		goto r
	}
	dv = uI
	goto eV
eW:
	if dv == 0 {
		lR = dv
		lS = du
		goto e1
	}
	lU = dv
	goto L
eY:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	lQ = 1
	uM = m.G1
	if uM == lQ {
		g4 = g2
		g5 = g3
		g6 = lQ
		goto r
	}
	goto eZ
e0:
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	uP = m.G1
	if uP == 1 {
		g4 = lR
		g5 = lS
		g6 = 2
		goto r
	}
	goto e3
e4:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	if aF == 0 {
		goto e5
	}
	dw = aF - 1
	if (aq^Q)&3 != 0 {
		goto e6
	}
	lV = 0
	if Q&3 == lV {
		goto M
	}
	if dw == 0 {
		goto M
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(lW)
	if lW == 0 {
		goto e7
	}
	lX = 1
	eR = aq + lX
	dx = aF - 2
	lY = 0
	lZ = base.B2i32(dx != lY)
	dy = Q + lX
	if dy&3 == lY {
		aB = eR
		av = dy
		aC = dx
		bh = lZ
		goto c
	}
	if dx == 0 {
		aB = eR
		av = dy
		aC = dx
		bh = lZ
		goto c
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(l4)
	if l4 == 0 {
		ca = eR
		cb = dy
		cc = dx
		goto e
	}
	l5 = 2
	eS = aq + l5
	l6 = 3
	dz = aF - l6
	l7 = 0
	l8 = base.B2i32(dz != l7)
	dA = Q + l5
	if dA&l6 == l7 {
		aB = eS
		av = dA
		aC = dz
		bh = l8
		goto c
	}
	if dz == 0 {
		aB = eS
		av = dA
		aC = dz
		bh = l8
		goto c
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(l9)
	if l9 == 0 {
		ca = eS
		cb = dA
		cc = dz
		goto e
	}
	g7 = 3
	eT = aq + g7
	dB = aF - 4
	ma = 0
	mb = base.B2i32(dB != ma)
	dC = Q + g7
	if dC&g7 == ma {
		aB = eT
		av = dC
		aC = dB
		bh = mb
		goto c
	}
	if dB == 0 {
		aB = eT
		av = dC
		aC = dB
		bh = mb
		goto c
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(mc)
	if mc == 0 {
		ca = eT
		cb = dC
		cc = dB
		goto e
	}
	md = 4
	me = aF - 5
	aB = aq + md
	av = Q + md
	aC = me
	bh = base.B2i32(me != 0)
c:
	if bh == 0 {
		eY = aB
		eZ = av
		goto s
	}
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if u2 == 0 {
		dD = aB
		dE = av
		dF = aC
		goto t
	}
	if uint32(aC) < 4 {
		dD = aB
		dE = av
		dF = aC
		goto t
	}
	eU = aB
	eV = av
	g8 = aC
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(eV)))
	mf = -2139062144
	if (16843008-g9|g9)&mf != mf {
		ca = eU
		cb = eV
		cc = g8
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = g9
	ha = 4
	mg = eU + ha
	mh = eV + ha
	hb = g8 - ha
	if 3 < uint32(hb) {
		eU = mg
		eV = mh
		g8 = hb
		goto e8
	}
	dD = mg
	dE = mh
	dF = hb
t:
	if dF == 0 {
		eY = dD
		eZ = dE
		goto s
	}
	ca = dD
	cb = dE
	cc = dF
e:
	eW = ca
	eX = cb
	mi = cc
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(mj)
	if mj == 0 {
		eY = eW
		eZ = eX
		goto s
	}
	hc = 1
	mk = eW + hc
	ml = eX + hc
	mm = mi - hc
	if mm != 0 {
		eW = mk
		eX = ml
		mi = mm
		goto e9
	}
	eY = mk
	eZ = ml
s:
	u3 = 0
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(u3)
	mn = eZ
fa:
	m.StepsLeft = b - 1
	u4 = Fn6046(m, mn)
	a = m.M
	b = m.StepsLeft
	mo = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = mo
	u5 = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(J))) = aq
	aG = u5
	aH = Q
	aI = aq
	aJ = am
	aK = bg
	goto b
e5:
	mn = Q
	goto fa
e6:
	dD = aq
	dE = Q
	dF = dw
	goto t
M:
	aB = aq
	av = Q
	aC = dw
	bh = base.B2i32(dw != lV)
	goto c
e7:
	ca = aq
	cb = Q
	cc = dw
	goto e
aX:
	e0 = aW - 38
	switch e0 {
	case 0:
		goto fb
	case 1, 2, 3:
		aG = bJ
		aH = aW
		aI = e0
		aJ = am
		aK = bK
		goto b
	case 4:
		goto fc
	default:
	}
	e1 = aW - 129
	switch e1 {
	case 0:
	default:
		aG = bJ
		aH = aW
		aI = e1
		aJ = am
		aK = bK
		goto b
	case 5:
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = 16897137
	mq = e1
	mr = am | 8
	goto aY
fb:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = 16911624
	aG = bJ
	aH = aW
	aI = e0
	aJ = am | 4
	aK = bK
	goto b
fd:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = 16889225
	aG = bJ
	aH = aW
	aI = e1
	aJ = am | 2
	aK = bK
	goto b
fc:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = 16897353
	aG = bJ
	aH = aW
	aI = e0
	aJ = am | 1
	aK = bK
	goto b
aZ:
	ms = bH + 12
	mt = bI + 4
	hd = b7 - 1
	if hd != 0 {
		bH = ms
		bI = mt
		eH = aG
		le = aH
		lf = aI
		lg = J
		am = aJ
		b7 = hd
		eI = aK
		goto aQ
	}
	mu = ms
	mv = mt
	mw = hd
	goto a0
a2:
	u9 = dG & 255
	*(*uint8)(unsafe.Add(a, uint32(bf+8))) = uint8(u9)
	va = *(*int32)(unsafe.Add(a, uint32(aU)))
	mz = *(*int32)(unsafe.Add(a, uint32(va+112)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 580
	mA = bG - 12
	e9 = b5 + 1
	mB = base.B2i32(e9 != aA)
	if e9 != aA {
		eC = mz
		kZ = e2
		gI = e3
		gJ = e4
		k0 = mB
		gK = e5
		k1 = dG
		k2 = e6
		k3 = aU
		gL = e7
		bG = mA
		b5 = e9
		gM = e8
		k4 = bf
		goto aL
	}
	he = mz
	hf = mB
	hg = mA
	hh = e9
	goto a3
a5:
	m.StepsLeft = b - 1
	vd = Fn3840(m)
	a = m.M
	b = m.StepsLeft
	ve = m.G1
	if ve == 1 {
		e = F
		f = dH
		g = fa
		h = bL
		i = c
		j = hi
		k = hj
		l = hk
		n = fb
		o = hl
		p = hm
		q = W
		r = hn
		s = X
		t = Y
		u = ar
		v = Z
		w = aa
		x = ab
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = 7
		goto a
	}
	aw = vd
	goto a6
a7:
	fc = bL
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = *(*int32)(unsafe.Add(a, uint32(fc+12)))
	if mC != 3 {
		goto ff
	}
	vh = *(*int32)(unsafe.Add(a, uint32(fc)))
	vi = *(*int32)(unsafe.Add(a, uint32(vh+16)))
	fc = vi
	goto fe
N:
	vj = *(*int32)(unsafe.Add(a, _consts[2]))
	vk = *(*int32)(unsafe.Add(a, uint32(vj+548)))
	vl = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	if vl == 3 {
		goto fg
	}
	mF = bL
fh:
	mG = 4
	mH = 1
	hp = *(*int32)(unsafe.Add(a, uint32(mF+mG)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = hq & 16
	if hr != 0 {
		hu = hq
		hv = mH
		hw = hp
		hx = hr
		goto O
	}
	mI = hq
	mJ = mH
	hs = hp
	mK = hr
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = 0
	mM = base.B2i32(mI&2 == mL)
	if mM == mL {
		goto fj
	}
	mN = mJ + 1
	vo = *(*int32)(unsafe.Add(a, uint32(hs-4)))
	ht = vo & -4
	fd = *(*int32)(unsafe.Add(a, uint32(ht)))
	mO = base.B2i32(fd&16 == 0)
	if fd&16 == 0 {
		mI = fd
		mJ = mN
		hs = ht
		mK = mO
		goto fi
	}
	hu = fd
	hv = mN
	hw = ht
	hx = mO
O:
	mP = hu
	ax = hv
	hy = hw
	bM = int32(uint32(vk)>>(uint(mG)%32)) & 1
	hz = hx
	aj = mD
	goto a8
fk:
	mD = 0
	goto N
ff:
	switch mC - 1 {
	case 0, 1:
		goto fk
	default:
	}
	vg = *(*int32)(unsafe.Add(a, uint32(fc+8)))
	mD = vg
	goto N
fg:
	mE = bL
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vm = *(*int32)(unsafe.Add(a, uint32(mE)))
	ho = *(*int32)(unsafe.Add(a, uint32(vm+16)))
	vn = *(*int32)(unsafe.Add(a, uint32(ho+12)))
	if vn == 3 {
		mE = ho
		goto fl
	}
	mF = ho
	goto fh
fj:
	hu = mM
	hv = 0
	hw = hs
	hx = mK
	goto O
a9:
	if dH == 0 {
		goto fm
	}
	hE = dH
	m0 = fa
	m1 = hy
	m2 = fb
	m3 = hz
fn:
	ce = hE
	cf = m0
	bP = hE - 2
	cg = m1
	ch = m2
	ci = m3
	goto ba
fm:
	mQ = 0
	hA = 2
	hB = *(*int32)(unsafe.Add(a, _consts[0]))
	fe = *(*int32)(unsafe.Add(a, uint32(hB)))
	vq = *(*int32)(unsafe.Add(a, uint32(hB+4)))
	bN = fe + vq<<(uint(hA)%32)
	ff = *(*int32)(unsafe.Add(a, uint32(hB+8)))
	vr = base.B2i32(uint32(bN) <= uint32(ff))
	if uint32(bN) <= uint32(ff) {
		ak = hA
		L = mQ
		ck = ff
		bi = bN
		aL = fe
		an = bM
		aM = vr
		goto j
	}
	bO = ff
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vs = *(*int32)(unsafe.Add(a, uint32(bO+16)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(vs))))
	vt = base.B2i32(mR&128 == 0)
	if mR&128 == 0 {
		goto fp
	}
	fg = bO + 28
	vu = base.B2i32(uint32(fg) < uint32(bN))
	if uint32(fg) < uint32(bN) {
		bO = fg
		goto fo
	}
	ak = hA
	L = mQ
	ck = fg
	bi = bN
	aL = fe
	an = bM
	aM = vu
	goto j
fp:
	mS = 0
	vv = *(*int32)(unsafe.Add(a, uint32(bO+16)))
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(vv))))
	if vw&128 != 0 {
		fj = mS
		goto u
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	if fh == 0 {
		fj = mS
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(fh+8)))
	hC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if hC == 0 {
		goto fq
	}
	mT = *(*int32)(unsafe.Add(a, uint32(fi+8)))
	if hC != mT {
		goto fr
	}
	mU = 0
fs:
	m.StepsLeft = b - 1
	vz = Fn2453(m, fh, mU)
	a = m.M
	b = m.StepsLeft
	hD = vz
ft:
	if hD != 0 {
		fj = hD
		goto u
	}
	vA = *(*int32)(unsafe.Add(a, uint32(fh+8)))
	mV = vA
fu:
	vB = *(*int32)(unsafe.Add(a, uint32(mV - -64)))
	fj = vB
u:
	mW = 8
	vC = *(*int32)(unsafe.Add(a, uint32(bO+mW)))
	vD = *(*int32)(unsafe.Add(a, uint32(vC+mW)))
	cd = *(*int32)(unsafe.Add(a, uint32(vD+52)))
	mX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if cd == 0 {
		goto P
	}
	if cd&3 != 0 {
		goto P
	}
	if mX&31 == 5 {
		mZ = cd
		goto fv
	}
P:
	if mX&8192 != 0 {
		goto fw
	}
	vE = *(*int32)(unsafe.Add(a, uint32(cd+16)))
	mY = vE
fx:
	vF = *(*int32)(unsafe.Add(a, uint32(mY)))
	mZ = vF
fv:
	hE = mZ
	m0 = fj
	m1 = bN
	m2 = fe
	m3 = vt
	goto fn
fq:
	vx = *(*int32)(unsafe.Add(a, uint32(fi)))
	if vx == 0 {
		mV = fi
		goto fu
	}
	vy = *(*int32)(unsafe.Add(a, uint32(fi - -64)))
	hD = vy
	goto ft
fr:
	mU = (hC-mT)>>2 - 1
	goto fs
fw:
	mY = cd + 8
	goto fx
bb:
	switch bP {
	case 0:
		ak = ce
		L = cf
		ck = bP
		bi = cg
		aL = ch
		an = bM
		aM = ci
		goto j
	default:
	case 8:
		hG = ce
		goto bf
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	vI = Fn3979(m, ce)
	a = m.M
	b = m.StepsLeft
	vJ = m.G1
	if vJ == 1 {
		e = F
		f = ce
		g = cf
		h = bP
		i = c
		j = ax
		k = aw
		l = cg
		n = ch
		o = bM
		p = ci
		q = W
		r = aj
		s = X
		t = Y
		u = ar
		v = Z
		w = aa
		x = ab
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = 8
		goto a
	}
	hF = vI
	goto be
bg:
	hH = bM
	goto bh
bi:
	dI = 0
	vN = m.G1
	if vN == 2 {
		goto fy
	}
	m5 = dI
	m6 = dI
fz:
	vU = m.G1
	if vU == 2 {
		goto fA
	}
	dJ = dI
fB:
	v1 = m.G1
	if v1 == 0 {
		goto fC
	}
	fk = m5
	na = dI
	cj = m6
	nb = dI
fD:
	v5 = m.G1
	if v5 == 0 {
		goto fE
	}
	hK = fk
fF:
	wa = m.G1
	nc = 0
	if base.B2i32(wa == nc)|base.B2i32(dJ == nc) != 0 {
		goto fG
	}
	fm = hK
fH:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(dJ == 1) != 0 {
		goto fI
	}
	hL = fm
fJ:
	wg = m.G1
	if wg == 0 {
		hO = hL
		goto Q
	}
	fn = hL
v:
	wh = m.G1
	if wh == 0 {
		goto fK
	}
	hN = fn
fL:
	wi = m.G1
	if base.B2i32(wi == 0)|base.B2i32(dJ == 2) != 0 {
		goto fM
	}
	dL = hN
fN:
	wl = m.G1
	if wl == 0 {
		goto fO
	}
fP:
	wm = m.G1
	if base.B2i32(wm == 0)|base.B2i32(dJ == 3) != 0 {
		goto fQ
	}
fR:
	wo = m.G1
	if wo == 0 {
		goto fS
	}
	ne = dL
fT:
	hO = ne
Q:
	wq = m.G1
	if wq == 0 {
		goto fU
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	wA = m.G1
	if wA == 1 {
		e = F
		f = hG
		g = cf
		h = bP
		i = c
		j = ax
		k = aw
		l = cg
		n = ch
		o = hH
		p = ci
		q = W
		r = aj
		s = X
		t = Y
		u = ar
		v = Z
		w = aa
		x = ab
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = 9
		goto a
	}
	nh = ng
	goto bj
fy:
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ - 8
	vR = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(vR)))
	vS = *(*int32)(unsafe.Add(a, uint32(m4)))
	vT = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	m5 = vS
	m6 = vT
	goto fz
n:
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = fp
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv + 4
	ww = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = fo
	*(*int32)(unsafe.Add(a, uint32(nf)+4)) = cj
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz + 8
	ng = 0
	goto R
fA:
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX - 4
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	dJ = v0
	goto fB
fC:
	v2 = m.G0
	m7 = v2 - 16
	m.G0 = m7
	hI = *(*int32)(unsafe.Add(a, _consts[0]))
	v3 = *(*int32)(unsafe.Add(a, uint32(hI)))
	v4 = *(*int32)(unsafe.Add(a, uint32(hI+4)))
	m8 = v3 + v4<<2
	m9 = *(*int32)(unsafe.Add(a, uint32(hI+8)))
	fk = m9
	na = base.B2i32(uint32(m8) <= uint32(m9))
	cj = m7
	nb = m8
	goto fD
fE:
	if na != 0 {
		fn = fk
		goto v
	}
	dK = fk
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(dK+16)))
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(v6))))
	if v7&128 == 0 {
		goto fW
	}
	hJ = dK + 28
	if uint32(hJ) < uint32(nb) {
		dK = hJ
		goto fV
	}
	fn = hJ
	goto v
fW:
	m.StepsLeft = b - 1
	v8 = Fn5306(m, dK)
	a = m.M
	b = m.StepsLeft
	v9 = *(*int32)(unsafe.Add(a, uint32(dK+8)))
	m.StepsLeft = b - 1
	fl = Fn2448(m, v9)
	a = m.M
	b = m.StepsLeft
	if fl == 2 {
		fn = fl
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = v8
	*(*int32)(unsafe.Add(a, uint32(cj))) = fl
	hK = fl
	goto fF
fG:
	m.StepsLeft = b - 1
	wb = Fn3932(m, 16905567, cj)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		fo = hK
		fp = 0
		goto n
	}
	fm = wb
	goto fH
fI:
	m.StepsLeft = b - 1
	we = Fn3979(m, fm)
	a = m.M
	b = m.StepsLeft
	nd = 1
	wf = m.G1
	if wf == nd {
		fo = fm
		fp = nd
		goto n
	}
	hL = we
	goto fJ
fK:
	hM = *(*int32)(unsafe.Add(a, _consts[105]))
	if hM != 0 {
		hO = hM
		goto Q
	}
	hN = hM
	goto fL
fM:
	m.StepsLeft = b - 1
	wj = Fn3987(m, 16902668, 6)
	a = m.M
	b = m.StepsLeft
	wk = m.G1
	if wk == 1 {
		fo = hN
		fp = 2
		goto n
	}
	dL = wj
	goto fN
fO:
	*(*int32)(unsafe.Add(a, _consts[105])) = dL
	goto fP
fQ:
	m.StepsLeft = b - 1
	Fn5141(m, dL)
	a = m.M
	b = m.StepsLeft
	wn = m.G1
	if wn == 1 {
		fo = dL
		fp = 3
		goto n
	}
	goto fR
fS:
	wp = *(*int32)(unsafe.Add(a, _consts[105]))
	ne = wp
	goto fT
fU:
	m.G0 = cj + 16
	ng = hO
	goto R
bk:
	ni = 0
	wC = m.G1
	if wC == 2 {
		goto fX
	}
	fr = aw
	hP = aj
	hQ = ni
	hR = ni
fY:
	wL = m.G1
	wM = m.G1
	if wM == 2 {
		goto fZ
	}
	nj = 0
f0:
	if base.B2i32(wL == 0)|base.B2i32(nj == 0) != 0 {
		goto f1
	}
	nk = hR
f2:
	wV = m.G1
	if wV == 0 {
		goto f3
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	w5 = m.G1
	if w5 == 1 {
		e = F
		f = ak
		g = L
		h = ck
		i = c
		j = ax
		k = aw
		l = bi
		n = aL
		o = an
		p = aM
		q = W
		r = aj
		s = X
		t = Y
		u = ar
		v = Z
		w = aa
		x = ab
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = 10
		goto a
	}
	no = nn
	goto bl
fX:
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF - 16
	wG = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(wG)))
	wH = *(*int32)(unsafe.Add(a, uint32(fq)))
	wI = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	wJ = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	wK = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	fr = wH
	hP = wI
	hQ = wJ
	hR = wK
	goto fY
f4:
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wX))) = 0
	wY = m.G2
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = w0 + 4
	w1 = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fr
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(fs)+8)) = hQ
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = hR
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 + 16
	nn = 0
	goto S
fZ:
	wN = m.G2
	wO = m.G2
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(wN))) = wP - 4
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	nj = wS
	goto f0
f1:
	m.StepsLeft = b - 1
	wT = Fn1043(m, fr, 17206144)
	a = m.M
	b = m.StepsLeft
	wU = m.G1
	if wU == 1 {
		goto f4
	}
	nk = wT
	goto f2
f3:
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl+204))) = hP
	if hQ != 0 {
		goto f5
	}
	nm = 2
f6:
	*(*int32)(unsafe.Add(a, uint32(nl+212))) = nm
	nn = fr
	goto S
f5:
	nm = 0
	goto f6
bm:
	w7 = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	cl = base.B2i32(w7 != 1)
	goto bn
bo:
	np = w8
	goto bp
bq:
	w9 = m.G1
	if base.B2i32(w9 == 0)|base.B2i32(d == 11) != 0 {
		goto f7
	}
f8:
	goto br
f7:
	xa = m.G1
	if xa == 2 {
		goto f9
	}
	ft = aw
ga:
	xh = m.G1
	if xh == 2 {
		goto gb
	}
	hS = 0
gc:
	xo = m.G1
	nq = 0
	if base.B2i32(xo == nq)|base.B2i32(hS == nq) != 0 {
		goto gd
	}
	hT = ft
ge:
	xr = m.G1
	if xr == 0 {
		goto gf
	}
	hU = hT
gg:
	xt = m.G1
	if base.B2i32(xt == 0)|base.B2i32(hS == 1) != 0 {
		goto gh
	}
T:
	xF = m.G1
	if xF == 1 {
		e = F
		f = ak
		g = L
		h = cl
		i = c
		j = ax
		k = aw
		l = bi
		n = aL
		o = an
		p = aM
		q = W
		r = aj
		s = X
		t = Y
		u = ar
		v = Z
		w = aa
		x = ab
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = 11
		goto a
	}
	goto f8
f9:
	xb = m.G2
	xc = m.G2
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = xd - 4
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	ft = xg
	goto ga
U:
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = nt
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	nu = 4
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz + nu
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = ns
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE + nu
	goto T
gb:
	xi = m.G2
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = xk - 4
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	hS = xn
	goto gc
gd:
	m.StepsLeft = b - 1
	xp = Fn1043(m, ft, 17206144)
	a = m.M
	b = m.StepsLeft
	xq = m.G1
	if xq == 1 {
		ns = ft
		nt = 0
		goto U
	}
	hT = xp
	goto ge
gf:
	xs = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = xs
	goto gg
gh:
	m.StepsLeft = b - 1
	Fn3805(m, hU)
	a = m.M
	b = m.StepsLeft
	nr = 1
	xu = m.G1
	if xu == nr {
		ns = hU
		nt = nr
		goto U
	}
	goto T
bs:
	m.StepsLeft = b - 1
	xH = Fn3851(m, aw, ak, F, L)
	a = m.M
	b = m.StepsLeft
	xI = m.G1
	if xI == 1 {
		e = F
		f = ak
		g = L
		h = cl
		i = c
		j = ax
		k = aw
		l = bi
		n = aL
		o = an
		p = aM
		q = W
		r = aj
		s = X
		t = Y
		u = ar
		v = Z
		w = aa
		x = ab
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = 12
		goto a
	}
	cm = xH
	goto bt
bu:
	hV = 0
	xK = m.G1
	if xK == 2 {
		goto gi
	}
	fu = cm
	nw = hV
gj:
	xR = m.G1
	if xR == 2 {
		goto gk
	}
	nx = hV
gl:
	xY = m.G1
	if xY != 0 {
		goto gm
	}
	hW = 0
	ny = base.B2i32(fu == 2)
gn:
	xZ = m.G1
	fv = 0
	x0 = m.G1
	if base.B2i32(ny&base.B2i32(xZ == fv) == fv)&(base.B2i32(x0 == fv)|base.B2i32(nx == fv)) != 0 {
		goto gp
	}
	nz = hW
gq:
	x3 = m.G1
	if x3 == 0 {
		goto gr
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	yd = m.G1
	if yd == 1 {
		e = F
		f = ak
		g = L
		h = cl
		i = c
		j = ax
		k = aw
		l = cm
		n = aL
		o = an
		p = aM
		q = W
		r = aj
		s = X
		t = Y
		u = ar
		v = Z
		w = aa
		x = ab
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = 13
		goto a
	}
	aX = nB
	goto bv
gi:
	xL = m.G2
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(xL))) = xN - 8
	xO = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(xO)))
	xP = *(*int32)(unsafe.Add(a, uint32(nv)))
	xQ = *(*int32)(unsafe.Add(a, uint32(nv)+4))
	fu = xP
	nw = xQ
	goto gj
gs:
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = 0
	x6 = m.G2
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(x6))) = x8 + 4
	x9 = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = fu
	*(*int32)(unsafe.Add(a, uint32(nA)+4)) = hW
	ya = m.G2
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = yc + 8
	nB = 0
	goto V
gk:
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU - 4
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	nx = xX
	goto gl
gm:
	hW = nw
	ny = hV
	goto gn
gp:
	m.StepsLeft = b - 1
	x1 = Fn1043(m, fu, 17206180)
	a = m.M
	b = m.StepsLeft
	x2 = m.G1
	if x2 == 1 {
		goto gs
	}
	nz = x1
	goto gq
gr:
	nB = nz
	goto V
bw:
	yf = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if yf != 0 {
		hX = aX + 16
		yg = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
		nC = yg & 243
		yh = an<<2 | nC
		*(*uint8)(unsafe.Add(a, uint32(hX))) = uint8(yh)
		yi = *(*int32)(unsafe.Add(a, uint32(aj+8)))
		yj = *(*int32)(unsafe.Add(a, uint32(yi+60)))
		dM = hX
		bj = nC
		aY = yj
		goto bx
	}
	m.StepsLeft = b - 1
	Fn2629(m, aX)
	a = m.M
	b = m.StepsLeft
	cQ = F
	cR = ak
	cS = L
	cT = aX
	cU = ax
	cV = aw
	bT = 0
	cW = aL
	cX = an
	cY = aM
	cZ = W
	c0 = aj
	c1 = X
	c2 = Y
	c3 = ar
	c4 = Z
	c5 = aa
	c6 = ab
	c7 = ac
	c8 = ad
	c9 = ae
	da = af
	db = ag
	dc = ah
	goto d
by:
	nD = 2
	yl = m.G1
	if yl == nD {
		goto gt
	}
	fw = G
	nE = G
	cn = ak
	dN = cm
	fx = L
	hY = aY
	hZ = aj
	h0 = ax
	h1 = nD
gu:
	yz = m.G1
	if yz == 2 {
		goto gv
	}
	co = G
gw:
	yG = m.G1
	if yG == 0 {
		goto gx
	}
	fy = nE
gy:
	yJ = m.G1
	if yJ == 0 {
		goto gz
	}
	h2 = fw
	aN = fy
gA:
	yL = m.G1
	nG = 0
	if base.B2i32(yL == nG)|base.B2i32(co == nG) != 0 {
		goto gB
	}
	h3 = h2
gC:
	yO = m.G1
	if yO == 0 {
		goto gD
	}
	h5 = h3
gE:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(co == 1) != 0 {
		goto gF
	}
	h8 = h5
gG:
	zk = m.G1
	if zk == 0 {
		goto gH
	}
	fB = h8
gI:
	zo = m.G1
	if base.B2i32(zo == 0)|base.B2i32(co == 2) != 0 {
		goto gJ
	}
	fC = fB
gK:
	zr = m.G1
	if base.B2i32(zr == 0)|base.B2i32(co == 3) != 0 {
		goto gL
	}
gM:
	cp = fC
	cq = aN
f:
	zu = m.G1
	if base.B2i32(zu == 0)|base.B2i32(co == 4) != 0 {
		goto gN
	}
	nQ = dN
gO:
	zx = m.G1
	if zx == 0 {
		nR = nQ
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	zH = m.G1
	if zH == 1 {
		e = F
		f = ak
		g = L
		h = aX
		i = c
		j = ax
		k = dM
		l = cm
		n = bj
		o = an
		p = aY
		q = W
		r = aj
		s = X
		t = Y
		u = ar
		v = Z
		w = aa
		x = ab
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = 14
		goto a
	}
	bk = nR
	goto bz
gt:
	ym = m.G2
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = yo - 36
	yp = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(yp)))
	yq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	yr = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ys = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	yt = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	yu = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	yv = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	yw = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	yx = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	yy = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	fw = yy
	nE = yw
	cn = yr
	dN = yq
	fx = yt
	hY = yx
	hZ = yu
	h0 = yv
	h1 = ys
	goto gu
g:
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = dR
	zA = m.G2
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = zC + 4
	zD = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = dN
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = hY
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = h1
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = fx
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = hZ
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = h0
	*(*int32)(unsafe.Add(a, uint32(a0)+28)) = dP
	*(*int32)(unsafe.Add(a, uint32(a0)+32)) = dQ
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG + 36
	nR = 0
	goto W
gv:
	yA = m.G2
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	*(*int32)(unsafe.Add(a, uint32(yA))) = yC - 4
	yD = m.G2
	yE = *(*int32)(unsafe.Add(a, uint32(yD)))
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	co = yF
	goto gw
gx:
	yH = *(*int32)(unsafe.Add(a, _consts[2]))
	yI = *(*int32)(unsafe.Add(a, uint32(yH+548)))
	fy = base.B2i32(yI&16 == 0)
	goto gy
gz:
	if fy != 0 {
		cp = fw
		cq = fy
		goto f
	}
	yK = *(*int32)(unsafe.Add(a, _consts[2]))
	dO = *(*int32)(unsafe.Add(a, uint32(yK+540)))
	if cn&-3 == 0 {
		cp = fw
		cq = dO
		goto f
	}
	nF = base.B2i32(dO&-3 == 0)
	if dO&-3 == 0 {
		cp = nF
		cq = dO
		goto f
	}
	h2 = nF
	aN = dO
	goto gA
gB:
	m.StepsLeft = b - 1
	yM = Fn1674(m, aN, cn)
	a = m.M
	b = m.StepsLeft
	yN = m.G1
	if yN == 1 {
		dP = h2
		dQ = aN
		dR = 0
		goto g
	}
	h3 = yM
	goto gC
gD:
	h4 = h3 & -3
	if h4 != 0 {
		cp = h4
		cq = aN
		goto f
	}
	h5 = h4
	goto gE
gF:
	h6 = 0
	yQ = m.G1
	if yQ == 2 {
		goto gP
	}
	fz = dN
	nI = h6
gQ:
	yX = m.G1
	if yX == 2 {
		goto gR
	}
	nJ = h6
gS:
	y4 = m.G1
	if y4 != 0 {
		goto gT
	}
	h7 = 0
	nK = base.B2i32(fz == 2)
gU:
	y5 = m.G1
	fA = 0
	y6 = m.G1
	if base.B2i32(nK&base.B2i32(y5 == fA) == fA)&(base.B2i32(y6 == fA)|base.B2i32(nJ == fA)) != 0 {
		goto gV
	}
	nL = h7
gW:
	y9 = m.G1
	if y9 == 0 {
		goto gX
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	nO = 1
	zj = m.G1
	if zj == nO {
		dP = h5
		dQ = aN
		dR = nO
		goto g
	}
	h8 = nN
	goto gG
gP:
	yR = m.G2
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = yT - 8
	yU = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(yU)))
	yV = *(*int32)(unsafe.Add(a, uint32(nH)))
	yW = *(*int32)(unsafe.Add(a, uint32(nH)+4))
	fz = yV
	nI = yW
	goto gQ
gY:
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = 0
	zc = m.G2
	zd = m.G2
	ze = *(*int32)(unsafe.Add(a, uint32(zd)))
	*(*int32)(unsafe.Add(a, uint32(zc))) = ze + 4
	zf = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(zf)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = fz
	*(*int32)(unsafe.Add(a, uint32(nM)+4)) = h7
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi + 8
	nN = 0
	goto X
gR:
	yY = m.G2
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = y0 - 4
	y1 = m.G2
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	nJ = y3
	goto gS
gT:
	h7 = nI
	nK = h6
	goto gU
gV:
	m.StepsLeft = b - 1
	y7 = Fn1043(m, fz, 17206180)
	a = m.M
	b = m.StepsLeft
	y8 = m.G1
	if y8 == 1 {
		goto gY
	}
	nL = y7
	goto gW
gX:
	nN = nL
	goto X
gH:
	zl = *(*int32)(unsafe.Add(a, uint32(h8+12)))
	h9 = zl + fx - 1
	if h9 < 0 {
		cp = h9
		cq = aN
		goto f
	}
	zm = *(*int32)(unsafe.Add(a, _consts[2]))
	zn = *(*int32)(unsafe.Add(a, uint32(zm+548)))
	if zn&8 != 0 {
		goto gZ
	}
	nP = h9
g0:
	fB = nP
	goto gI
gZ:
	nP = 0
	goto g0
gJ:
	m.StepsLeft = b - 1
	zp = Fn4534(m, fB)
	a = m.M
	b = m.StepsLeft
	zq = m.G1
	if zq == 1 {
		dP = fB
		dQ = aN
		dR = 2
		goto g
	}
	fC = zp
	goto gK
gL:
	m.StepsLeft = b - 1
	zs = Fn1661(m, aN, cn, fC)
	a = m.M
	b = m.StepsLeft
	zt = m.G1
	if zt == 1 {
		dP = fC
		dQ = aN
		dR = 3
		goto g
	}
	goto gM
gN:
	m.StepsLeft = b - 1
	zv = Fn2438(m, dN, hY, cn, h1, fx, hZ, h0, 6, 17841784, 2)
	a = m.M
	b = m.StepsLeft
	zw = m.G1
	if zw == 1 {
		dP = cp
		dQ = cq
		dR = 4
		goto g
	}
	nQ = zv
	goto gO
bA:
	m.StepsLeft = b - 1
	Fn2629(m, aX)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto g1
	}
	fD = *(*int32)(unsafe.Add(a, _consts[0]))
	zJ = *(*int32)(unsafe.Add(a, uint32(fD+28)))
	ia = *(*int32)(unsafe.Add(a, uint32(zJ+12)))
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(ia+13))))
	if zK&32 == 0 {
		cQ = F
		cR = ak
		cS = L
		cT = fD
		cU = ia
		cV = dM
		bT = bk
		cW = bj
		cX = an
		cY = aY
		cZ = W
		c0 = aj
		c1 = X
		c2 = Y
		c3 = ar
		c4 = Z
		c5 = aa
		c6 = ab
		c7 = ac
		c8 = ad
		c9 = ae
		da = af
		db = ag
		dc = ah
		goto d
	}
	nS = 8
	nT = fD + nS
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	zL = *(*int32)(unsafe.Add(a, uint32(nU+12)))
	cr = base.B2i32(F == 2)
	cs = fD
	fE = nU
	dS = bk
	ct = zL
	cu = ia + nS
	cv = nT
	goto bB
g1:
	cQ = F
	cR = ak
	cS = L
	cT = aX
	cU = ax
	cV = dM
	bT = 0
	cW = bj
	cX = an
	cY = aY
	cZ = W
	c0 = aj
	c1 = X
	c2 = Y
	c3 = ar
	c4 = Z
	c5 = aa
	c6 = ab
	c7 = ac
	c8 = ad
	c9 = ae
	da = af
	db = ag
	dc = ah
	goto d
bC:
	if cr != 0 {
		nX = F
		dT = fE
		dU = dS
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	fF = c + 16
	goto bD
bE:
	m.StepsLeft = b - 1
	zO = Fn171(m, 2, fF)
	a = m.M
	b = m.StepsLeft
	zP = m.G1
	if zP == 1 {
		e = fF
		f = cr
		g = L
		h = cs
		i = c
		j = fE
		k = dS
		l = bk
		n = bj
		o = ct
		p = aY
		q = W
		r = cu
		s = X
		t = Y
		u = cv
		v = Z
		w = aa
		x = ab
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = 15
		goto a
	}
	nV = zO
	goto bF
bG:
	zR = *(*int32)(unsafe.Add(a, uint32(cv)))
	nW = zR
	goto bH
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dU
	nY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nY
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cs
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8192
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nY
	dV = c + 32
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5351(m, dV, cu, 0)
	a = m.M
	b = m.StepsLeft
	zU = m.G1
	if zU == 1 {
		e = dV
		f = cr
		g = L
		h = cs
		i = c
		j = dT
		k = dU
		l = bk
		n = bj
		o = ct
		p = aY
		q = W
		r = cu
		s = X
		t = Y
		u = cv
		v = Z
		w = aa
		x = ab
		y = ac
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = 16
		goto a
	}
	goto bM
bN:
	zX = *(*int32)(unsafe.Add(a, uint32(c)+468))
	ie = P + zX
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig
	m.StepsLeft = b - 1
	zY = Fn6054(m, ig, 12)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(ie+8))) = uint8(ig)
	*(*int32)(unsafe.Add(a, uint32(ie+4))) = zY
	nZ = c + 28
	zZ = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if zZ != 0 {
		goto g2
	}
	n0 = 0
g3:
	fG = n0
	cG = c + 32
	ih = nZ
	goto bO
g2:
	n0 = nZ
	goto g3
bP:
	m.StepsLeft = b - 1
	z1 = Fn2315(m, cG, K, as, fG)
	a = m.M
	b = m.StepsLeft
	z2 = m.G1
	if z2 == 1 {
		e = K
		f = as
		g = R
		h = fG
		i = c
		j = cw
		k = cG
		l = cx
		n = ih
		o = cy
		p = N
		q = cz
		r = cA
		s = cB
		t = O
		u = cC
		v = S
		w = P
		x = cD
		y = dW
		z = cE
		A = cF
		B = T
		C = U
		D = ai
		E = 17
		goto a
	}
	dX = z1
	goto bQ
bR:
	n1 = base.B2i32(dX != 2)
	if dX != 2 {
		pE = K
		jt = as
		ju = R
		ge = dX
		gf = c
		jv = cw
		jw = cG
		jx = cx
		jy = n1
		jz = cy
		jA = N
		jB = cz
		jC = cA
		jD = cB
		jE = O
		jF = cC
		jG = S
		jH = P
		jI = cD
		jJ = dW
		jK = cE
		jL = cF
		jM = T
		jN = U
		jO = ai
		goto cU
	}
	fH = base.B2i32(2147483646 < uint32(U))
	ii = n1
	al = c + 496
	goto bS
bT:
	if fH != 0 {
		oU = fH
		fU = cw
		cI = cG
		iN = cx
		bp = ii
		cJ = cy
		bq = cz
		cK = cA
		br = cB
		bs = cC
		bt = cD
		bu = cE
		bv = cF
		goto ct
	}
	n2 = 0
	n3 = N
	n4 = al
	n5 = n2
	n6 = n2
	a1 = c + 348
	goto bU
bW:
	n7 = 1
	m.StepsLeft = b - 1
	z6 = Fn1441(m, n7, 80)
	a = m.M
	b = m.StepsLeft
	z7 = m.G1
	if z7 == n7 {
		e = K
		f = as
		g = R
		h = dY
		i = c
		j = ij
		k = ik
		l = dZ
		n = bl
		o = fI
		p = N
		q = a2
		r = fJ
		s = il
		t = O
		u = d0
		v = S
		w = P
		x = fK
		y = al
		z = bm
		A = a1
		B = T
		C = U
		D = ai
		E = 18
		goto a
	}
	V = z6
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = S
	n8 = c + 32
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = n8
	z9 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	d1 = z9
	im = n8
	goto bZ
b0:
	in = 0
	Ab = m.G1
	if Ab == 2 {
		goto g4
	}
	io = in
	ip = in
g5:
	Ai = m.G1
	if Ai == 2 {
		goto g6
	}
	iq = in
g7:
	Ap = m.G1
	oa = 0
	if base.B2i32(Ap == oa)|base.B2i32(iq == oa) != 0 {
		goto g8
	}
	aD = io
g9:
	As = m.G1
	if As == 0 {
		goto ha
	}
hb:
	Au = m.G1
	if base.B2i32(Au == 0)|base.B2i32(iq == 1) != 0 {
		goto hc
	}
	od = ip
hd:
	Ax = m.G1
	if Ax == 0 {
		goto he
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	AH = m.G1
	if AH == 1 {
		e = K
		f = as
		g = R
		h = dY
		i = c
		j = d1
		k = im
		l = dZ
		n = bl
		o = fI
		p = N
		q = a2
		r = fJ
		s = V
		t = O
		u = d0
		v = S
		w = P
		x = fK
		y = al
		z = bm
		A = a1
		B = T
		C = U
		D = ai
		E = 19
		goto a
	}
	fL = oi
	goto b1
g4:
	Ac = m.G2
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ae - 8
	Af = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ag = *(*int32)(unsafe.Add(a, uint32(n9)))
	Ah = *(*int32)(unsafe.Add(a, uint32(n9)+4))
	io = Ag
	ip = Ah
	goto g5
Z:
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = og
	AA = m.G2
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AA))) = AC + 4
	AD = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(AD)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = of
	*(*int32)(unsafe.Add(a, uint32(oh)+4)) = ip
	AE = m.G2
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = AG + 8
	oi = 0
	goto Y
g6:
	Aj = m.G2
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Al - 4
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	iq = Ao
	goto g7
g8:
	m.StepsLeft = b - 1
	Aq = Fn1509(m, 32)
	a = m.M
	b = m.StepsLeft
	Ar = m.G1
	if Ar == 1 {
		of = io
		og = 0
		goto Z
	}
	aD = Aq
	goto g9
ha:
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = ob
	*(*uint8)(unsafe.Add(a, uint32(aD)+2)) = uint8(ob)
	At = 770
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(At)
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 17207584
	goto hb
hc:
	m.StepsLeft = b - 1
	Av = Fn1509(m, 48)
	a = m.M
	b = m.StepsLeft
	oc = 1
	Aw = m.G1
	if Aw == oc {
		of = aD
		og = oc
		goto Z
	}
	od = Av
	goto hd
he:
	oe = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = oe
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = od
	*(*int64)(unsafe.Add(a, uint32(aD)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = oe
	oi = aD
	goto Y
b2:
	*(*int32)(unsafe.Add(a, uint32(V)+68)) = fL
	oj = dY + 8
	AJ = *(*int32)(unsafe.Add(a, uint32(oj)))
	ir = *(*int32)(unsafe.Add(a, uint32(AJ+148)))
	*(*int32)(unsafe.Add(a, uint32(V)+60)) = ir
	ok = V + 32
	*(*int64)(unsafe.Add(a, uint32(ok))) = 0
	*(*int32)(unsafe.Add(a, uint32(V+40))) = 0
	fM = base.B2i32(ir <= 0)
	ay = ok
	bn = ir
	bQ = oj
	goto b3
b4:
	if fM != 0 {
		oK = fM
		iK = d1
		oL = fL
		iL = dZ
		iM = d0
		goto cq
	}
	ol = P + (d1 + a2)
	om = 0
	on = ol
	oo = om
	op = om
	cH = ol - 8
	goto b5
b7:
	AM = *(*int32)(unsafe.Add(a, uint32(cH)))
	os = bR + AM
	AN = *(*int32)(unsafe.Add(a, uint32(os)))
	AO = *(*int32)(unsafe.Add(a, uint32(os+4)))
	d2 = AO
	bo = AN
	goto b8
b9:
	switch d2 {
	case 0:
		iE = d2
		iF = bo
		goto cn
	case 1:
	default:
		fP = d2
		goto cd
	}
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	fN = base.I32_rotl(AQ-38, int32(30))
	if base.B2i32(uint32(fN) <= 5)&(int32(base.Ui32(int32(39))>>(uint(fN)%32))&1) != 0 {
		iD = fN
		goto cg
	}
	is = fN
	goto ca
cb:
	AS = m.G1
	if AS == 2 {
		goto hf
	}
	fO = a1
	iu = bo
	iv = 1
hg:
	A0 = m.G1
	A1 = m.G1
	if A1 == 2 {
		goto hh
	}
	ot = 0
hi:
	if base.B2i32(A0 == 0)|base.B2i32(ot == 0) != 0 {
		goto hj
	}
	ou = fO
hk:
	Ba = m.G1
	if Ba == 0 {
		goto hl
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Bk = m.G1
	if Bk == 1 {
		e = K
		f = as
		g = R
		h = is
		i = c
		j = bR
		k = bo
		l = bS
		n = bl
		o = ay
		p = N
		q = a2
		r = bn
		s = V
		t = O
		u = cH
		v = S
		w = P
		x = bQ
		y = al
		z = bm
		A = a1
		B = T
		C = U
		D = ai
		E = 20
		goto a
	}
	ix = ov
	goto cc
hf:
	AT = m.G2
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(AT))) = AV - 12
	AW = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(AW)))
	AX = *(*int32)(unsafe.Add(a, uint32(it)))
	AY = *(*int32)(unsafe.Add(a, uint32(it)+4))
	AZ = *(*int32)(unsafe.Add(a, uint32(it)+8))
	fO = AX
	iu = AY
	iv = AZ
	goto hg
hm:
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = 0
	Bd = m.G2
	Be = m.G2
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	*(*int32)(unsafe.Add(a, uint32(Bd))) = Bf + 4
	Bg = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = fO
	*(*int32)(unsafe.Add(a, uint32(iw)+4)) = iu
	*(*int32)(unsafe.Add(a, uint32(iw)+8)) = iv
	Bh = m.G2
	Bi = m.G2
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = Bj + 12
	ov = 0
	goto aa
hh:
	A2 = m.G2
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A4 - 4
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	ot = A7
	goto hi
hj:
	m.StepsLeft = b - 1
	A8 = Fn5569(m, fO, iu, iv, 2)
	a = m.M
	b = m.StepsLeft
	A9 = m.G1
	if A9 == 1 {
		goto hm
	}
	ou = A8
	goto hk
hl:
	ov = ou
	goto aa
ce:
	Bn = m.G1
	if Bn == 2 {
		goto hn
	}
	fQ = a1
	iz = bo
	iA = fP
ho:
	Bv = m.G1
	Bw = m.G1
	if Bw == 2 {
		goto hp
	}
	ow = 0
hq:
	if base.B2i32(Bv == 0)|base.B2i32(ow == 0) != 0 {
		goto hr
	}
	ox = fQ
hs:
	BF = m.G1
	if BF == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	BP = m.G1
	if BP == 1 {
		e = K
		f = as
		g = R
		h = fP
		i = c
		j = bR
		k = bo
		l = bS
		n = bl
		o = ay
		p = N
		q = a2
		r = bn
		s = V
		t = O
		u = cH
		v = S
		w = P
		x = bQ
		y = al
		z = bm
		A = a1
		B = T
		C = U
		D = ai
		E = 21
		goto a
	}
	iC = oy
	goto cf
hn:
	Bo = m.G2
	Bp = m.G2
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	*(*int32)(unsafe.Add(a, uint32(Bo))) = Bq - 12
	Br = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(Br)))
	Bs = *(*int32)(unsafe.Add(a, uint32(iy)))
	Bt = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	Bu = *(*int32)(unsafe.Add(a, uint32(iy)+8))
	fQ = Bs
	iz = Bt
	iA = Bu
	goto ho
hu:
	BG = m.G2
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	*(*int32)(unsafe.Add(a, uint32(BH))) = 0
	BI = m.G2
	BJ = m.G2
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = BK + 4
	BL = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = fQ
	*(*int32)(unsafe.Add(a, uint32(iB)+4)) = iz
	*(*int32)(unsafe.Add(a, uint32(iB)+8)) = iA
	BM = m.G2
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BO + 12
	oy = 0
	goto ab
hp:
	Bx = m.G2
	By = m.G2
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = Bz - 4
	BA = m.G2
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	BC = *(*int32)(unsafe.Add(a, uint32(BB)))
	ow = BC
	goto hq
hr:
	m.StepsLeft = b - 1
	BD = Fn5569(m, fQ, iz, iA, 2)
	a = m.M
	b = m.StepsLeft
	BE = m.G1
	if BE == 1 {
		goto hu
	}
	ox = BD
	goto hs
ht:
	oy = ox
	goto ab
ch:
	BS = *(*int32)(unsafe.Add(a, uint32(iD<<2)+uint32(_consts[109])))
	oz = BS
	goto ci
cj:
	BU = *(*int32)(unsafe.Add(a, uint32(V)+68))
	fR = BU
	goto ck
cl:
	m.StepsLeft = b - 1
	BW = Fn3947(m, fR, d3, bS)
	a = m.M
	b = m.StepsLeft
	BX = m.G1
	if BX == 1 {
		e = K
		f = as
		g = R
		h = d3
		i = c
		j = bR
		k = fR
		l = bS
		n = bl
		o = ay
		p = N
		q = a2
		r = bn
		s = V
		t = O
		u = cH
		v = S
		w = P
		x = bQ
		y = al
		z = bm
		A = a1
		B = T
		C = U
		D = ai
		E = 22
		goto a
	}
	oA = BW
	goto cm
co:
	oB = *(*int32)(unsafe.Add(a, uint32(ay)))
	oC = ay + 4
	iG = *(*int32)(unsafe.Add(a, uint32(oC)))
	if uint32(oB) < uint32(iG) {
		goto hv
	}
	if iG != 0 {
		goto hw
	}
	iH = 8
hx:
	*(*int32)(unsafe.Add(a, uint32(oC))) = iH
	oD = ay + 8
	B0 = *(*int32)(unsafe.Add(a, uint32(oD)))
	m.StepsLeft = b - 1
	iI = Fn6055(m, B0, iH<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(oD))) = iI
	if iI == 0 {
		goto hy
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	oE = iI
	iJ = B1
hz:
	*(*int32)(unsafe.Add(a, uint32(ay))) = iJ + 1
	*(*int32)(unsafe.Add(a, uint32(oE+iJ<<2))) = iE
hy:
	oF = bR + 12
	fS = bS + 1
	oG = base.B2i32(bn != fS)
	if bn != fS {
		oq = oG
		bR = oF
		or = iF
		bS = fS
		goto b6
	}
	oH = oG
	oI = oF
	oJ = fS
	goto cp
hv:
	BZ = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	oE = BZ
	iJ = oB
	goto hz
hw:
	iH = iG << 1
	goto hx
cr:
	*(*int32)(unsafe.Add(a, uint32(bl+16))) = V
	oM = a2 - 12
	B3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	oN = *(*int32)(unsafe.Add(a, uint32(B3+112)))
	fT = bm + 1
	oO = base.B2i32(fT != O)
	if fT != O {
		dY = oN
		ij = iK
		ik = oO
		dZ = iL
		bl = V
		fI = ay
		a2 = oM
		fJ = bn
		il = V
		d0 = iM
		fK = bQ
		bm = fT
		goto bV
	}
	oP = oN
	oQ = oO
	oR = V
	oS = oM
	oT = fT
	goto cs
cu:
	fV = oU
	goto cv
cw:
	fW = 0
	oV = 2
	B6 = m.G1
	if B6 == oV {
		goto hA
	}
	fX = fW
	oW = fW
	cL = as
	d4 = al
	fY = R
	iO = T
	iP = N
	iQ = fV
	iR = fW
	iS = oV
hB:
	Cl = m.G1
	if Cl == 2 {
		goto hC
	}
	d5 = fW
hD:
	Cs = m.G1
	if Cs == 0 {
		goto hE
	}
	fZ = oW
hF:
	Cv = m.G1
	if Cv == 0 {
		goto hG
	}
	iT = fX
	a3 = fZ
hH:
	Cx = m.G1
	oY = 0
	if base.B2i32(Cx == oY)|base.B2i32(d5 == oY) != 0 {
		goto hI
	}
	f0 = iT
hJ:
	CA = m.G1
	if CA == 0 {
		goto hK
	}
	f1 = f0
hL:
	CF = m.G1
	if base.B2i32(CF == 0)|base.B2i32(d5 == 1) != 0 {
		goto hM
	}
	f2 = f1
hN:
	CI = m.G1
	if base.B2i32(CI == 0)|base.B2i32(d5 == 2) != 0 {
		goto hO
	}
hP:
	cM = f2
	cN = a3
h:
	CL = m.G1
	if base.B2i32(CL == 0)|base.B2i32(d5 == 3) != 0 {
		goto hQ
	}
	o1 = d4
hR:
	CO = m.G1
	if CO == 0 {
		o2 = o1
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	CY = m.G1
	if CY == 1 {
		e = K
		f = as
		g = R
		h = fV
		i = c
		j = fU
		k = cI
		l = iN
		n = bp
		o = cJ
		p = N
		q = bq
		r = cK
		s = br
		t = O
		u = bs
		v = S
		w = P
		x = bt
		y = al
		z = bu
		A = bv
		B = T
		C = U
		D = ai
		E = 23
		goto a
	}
	bw = o2
	goto cx
hA:
	B7 = m.G2
	B8 = m.G2
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	*(*int32)(unsafe.Add(a, uint32(B7))) = B9 - 40
	Ca = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(Ca)))
	Cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	Cc = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	Cd = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Ce = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	Cf = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	Cg = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	Ch = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	Ci = *(*int32)(unsafe.Add(a, uint32(aO)+36))
	Cj = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Ck = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	fX = Ck
	oW = Ci
	cL = Cc
	d4 = Cb
	fY = Ce
	iO = Cj
	iP = Cf
	iQ = Ch
	iR = Cg
	iS = Cd
	goto hB
o:
	CP = m.G2
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	*(*int32)(unsafe.Add(a, uint32(CQ))) = f5
	CR = m.G2
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(CR))) = CT + 4
	CU = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(CU)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = d4
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = iS
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = fY
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = iP
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = iR
	*(*int32)(unsafe.Add(a, uint32(aP)+28)) = iQ
	*(*int32)(unsafe.Add(a, uint32(aP)+32)) = f3
	*(*int32)(unsafe.Add(a, uint32(aP)+36)) = f4
	CV = m.G2
	CW = m.G2
	CX = *(*int32)(unsafe.Add(a, uint32(CW)))
	*(*int32)(unsafe.Add(a, uint32(CV))) = CX + 40
	o2 = 0
	goto ac
hC:
	Cm = m.G2
	Cn = m.G2
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = Co - 4
	Cp = m.G2
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	d5 = Cr
	goto hD
hE:
	Ct = *(*int32)(unsafe.Add(a, _consts[2]))
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct+548)))
	fZ = base.B2i32(Cu&16 == 0)
	goto hF
hG:
	if fZ != 0 {
		cM = fX
		cN = fZ
		goto h
	}
	Cw = *(*int32)(unsafe.Add(a, _consts[2]))
	d6 = *(*int32)(unsafe.Add(a, uint32(Cw+540)))
	if cL&-3 == 0 {
		cM = fX
		cN = d6
		goto h
	}
	oX = base.B2i32(d6&-3 == 0)
	if d6&-3 == 0 {
		cM = oX
		cN = d6
		goto h
	}
	iT = oX
	a3 = d6
	goto hH
hI:
	m.StepsLeft = b - 1
	Cy = Fn1674(m, a3, cL)
	a = m.M
	b = m.StepsLeft
	Cz = m.G1
	if Cz == 1 {
		f3 = iT
		f4 = a3
		f5 = 0
		goto o
	}
	f0 = Cy
	goto hJ
hK:
	if f0&-3 != 0 {
		cM = f0
		cN = a3
		goto h
	}
	CB = *(*int32)(unsafe.Add(a, uint32(d4+44)))
	CC = *(*int32)(unsafe.Add(a, uint32(CB+336)))
	iU = CC + fY - 2
	if iU < 0 {
		cM = iU
		cN = a3
		goto h
	}
	CD = *(*int32)(unsafe.Add(a, _consts[2]))
	CE = *(*int32)(unsafe.Add(a, uint32(CD+548)))
	if CE&8 != 0 {
		goto hS
	}
	oZ = iU
hT:
	f1 = oZ
	goto hL
hS:
	oZ = 0
	goto hT
hM:
	m.StepsLeft = b - 1
	CG = Fn4534(m, f1)
	a = m.M
	b = m.StepsLeft
	o0 = 1
	CH = m.G1
	if CH == o0 {
		f3 = f1
		f4 = a3
		f5 = o0
		goto o
	}
	f2 = CG
	goto hN
hO:
	m.StepsLeft = b - 1
	CJ = Fn1661(m, a3, cL, f2)
	a = m.M
	b = m.StepsLeft
	CK = m.G1
	if CK == 1 {
		f3 = f2
		f4 = a3
		f5 = 2
		goto o
	}
	goto hP
hQ:
	m.StepsLeft = b - 1
	CM = Fn2443(m, d4, iO, cL, iS, fY, iP, iR, 6, 17841784, iQ)
	a = m.M
	b = m.StepsLeft
	CN = m.G1
	if CN == 1 {
		f3 = cM
		f4 = cN
		f5 = 3
		goto o
	}
	o1 = CM
	goto hR
cy:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+512))
	if iV != 0 {
		goto hU
	}
	pb = iV
	pc = fU
hV:
	cO = c + 32
	iY = pb
	f7 = pc
	goto cz
hU:
	bx = iV
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	o3 = *(*int32)(unsafe.Add(a, uint32(bx+40)))
	if o3 != 0 {
		goto hX
	}
hY:
	o4 = *(*int32)(unsafe.Add(a, uint32(bx+68)))
	if o4 != 0 {
		goto hZ
	}
h0:
	if bx == 0 {
		goto w
	}
	o5 = *(*int32)(unsafe.Add(a, _consts[2]))
	if o5 != 0 {
		goto h1
	}
	m.StepsLeft = b - 1
	Fn6053(m, bx)
	a = m.M
	b = m.StepsLeft
w:
	if f6 != 0 {
		bx = f6
		goto hW
	}
	pb = f6
	pc = f6
	goto hV
hX:
	m.StepsLeft = b - 1
	Fn6053(m, o3)
	a = m.M
	b = m.StepsLeft
	goto hY
hZ:
	m.StepsLeft = b - 1
	Fn3942(m, o4)
	a = m.M
	b = m.StepsLeft
	goto h0
h1:
	o6 = *(*int32)(unsafe.Add(a, uint32(o5+552)))
	m.StepsLeft = b - 1
	d7 = Fn6057(m, bx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, bx)
	a = m.M
	b = m.StepsLeft
	if d7 == 0 {
		goto w
	}
	o7 = o6 + 4
	iW = *(*int32)(unsafe.Add(a, uint32(o7)))
	if uint32(iW) < uint32(d7) {
		goto h2
	}
	o8 = d7
h3:
	*(*int32)(unsafe.Add(a, uint32(o7))) = iW - o8
	o9 = o6 + 632
	iX = *(*int32)(unsafe.Add(a, uint32(o9)))
	if uint32(iX) < uint32(d7) {
		goto h4
	}
	pa = d7
h5:
	*(*int32)(unsafe.Add(a, uint32(o9))) = iX - pa
	goto w
h2:
	o8 = iW
	goto h3
h4:
	pa = iX
	goto h5
cA:
	pd = 0
	C1 = m.G1
	if C1 == 2 {
		goto h6
	}
	aQ = cO
	iZ = pd
h7:
	C8 = m.G1
	if C8 == 2 {
		goto h8
	}
	pf = pd
h9:
	Df = m.G1
	Dg = m.G1
	if Dg != 0 {
		goto ia
	}
	pg = *(*int32)(unsafe.Add(a, uint32(aQ+484)))
	i0 = pg
	ph = base.B2i32(pg == 0)
ib:
	if ph != 0 {
		goto ic
	}
	pi = 1
id:
	i1 = 0
	Dh = m.G1
	if base.B2i32(Dh == i1)|base.B2i32(pf == i1) != 0 {
		goto ie
	}
	pj = i1
ig:
	if pj != 0 {
		goto ih
	}
ii:
	Dj = m.G1
	if Dj == 0 {
		goto ij
	}
ad:
	Dv = m.G1
	if Dv == 1 {
		e = K
		f = cO
		g = R
		h = iY
		i = c
		j = f7
		k = cI
		l = bw
		n = bp
		o = cJ
		p = N
		q = bq
		r = cK
		s = br
		t = O
		u = bs
		v = S
		w = P
		x = bt
		y = al
		z = bu
		A = bv
		B = T
		C = U
		D = ai
		E = 24
		goto a
	}
	goto cB
h6:
	C2 = m.G2
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(C2))) = C4 - 8
	C5 = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(C5)))
	C6 = *(*int32)(unsafe.Add(a, uint32(pe)))
	C7 = *(*int32)(unsafe.Add(a, uint32(pe)+4))
	aQ = C6
	iZ = C7
	goto h7
ik:
	Dm = m.G2
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	*(*int32)(unsafe.Add(a, uint32(Dn))) = 0
	Do = m.G2
	Dp = m.G2
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)))
	*(*int32)(unsafe.Add(a, uint32(Do))) = Dq + 4
	Dr = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = aQ
	*(*int32)(unsafe.Add(a, uint32(pl)+4)) = i0
	Ds = m.G2
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(Ds))) = Du + 8
	goto ad
h8:
	C9 = m.G2
	Da = m.G2
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	*(*int32)(unsafe.Add(a, uint32(C9))) = Db - 4
	Dc = m.G2
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)))
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	pf = De
	goto h9
ia:
	i0 = iZ
	ph = iZ
	goto ib
ic:
	pi = Df
	goto id
ie:
	pj = pi
	goto ig
ih:
	m.StepsLeft = b - 1
	Fn5525(m, aQ, i0)
	a = m.M
	b = m.StepsLeft
	Di = m.G1
	if Di == 1 {
		goto ik
	}
	goto ii
ij:
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+544))))
	if Dk != 1 {
		goto ae
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(aQ+528)))
	m.StepsLeft = b - 1
	Fn1451(m, Dl)
	a = m.M
	b = m.StepsLeft
	pk = *(*int32)(unsafe.Add(a, uint32(aQ+532)))
	if pk == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn3942(m, pk)
	a = m.M
	b = m.StepsLeft
ae:
	m.StepsLeft = b - 1
	Fn5623(m, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5587(m, aQ+452)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5538(m, aQ+396)
	a = m.M
	b = m.StepsLeft
	goto ad
cC:
	pm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if pm != 0 {
		i3 = K
		i4 = cO
		i5 = R
		gd = pm
		i6 = f7
		i7 = cI
		i8 = bw
		i9 = bp
		ja = cJ
		jb = N
		jc = bq
		jd = cK
		je = br
		jf = O
		jg = bs
		jh = S
		ji = P
		jj = bt
		jk = al
		jl = bu
		jm = bv
		jn = T
		jo = U
		jp = ai
		goto cQ
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Dx = *(*int32)(unsafe.Add(a, uint32(f8+28)))
	i2 = *(*int32)(unsafe.Add(a, uint32(Dx+12)))
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(i2+13))))
	if Dy&32 == 0 {
		cQ = K
		cR = cO
		cS = R
		cT = f8
		cU = i2
		cV = cI
		bT = bw
		cW = bp
		cX = cJ
		cY = N
		cZ = bq
		c0 = cK
		c1 = br
		c2 = O
		c3 = bs
		c4 = S
		c5 = P
		c6 = bt
		c7 = al
		c8 = bu
		c9 = bv
		da = T
		db = U
		dc = ai
		goto d
	}
	pn = 8
	po = *(*int32)(unsafe.Add(a, uint32(f8+pn)))
	Dz = *(*int32)(unsafe.Add(a, uint32(po+12)))
	d8 = base.B2i32(K == 2)
	cP = f8
	f9 = po
	d9 = bw
	ea = Dz
	eb = i2 + pn
	goto cD
cE:
	if d8 != 0 {
		pt = K
		ga = f9
		gb = d9
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto cF
cG:
	m.StepsLeft = b - 1
	DC = Fn171(m, 2, c)
	a = m.M
	b = m.StepsLeft
	DD = m.G1
	if DD == 1 {
		e = K
		f = d8
		g = R
		h = cP
		i = c
		j = f9
		k = d9
		l = bw
		n = bp
		o = ea
		p = N
		q = bq
		r = eb
		s = br
		t = O
		u = bs
		v = S
		w = P
		x = bt
		y = al
		z = bu
		A = bv
		B = T
		C = U
		D = ai
		E = 25
		goto a
	}
	pp = DC
	goto cH
cI:
	pq = cP + 8
	DF = *(*int32)(unsafe.Add(a, uint32(pq)))
	pr = pq
	ps = DF
	goto cJ
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = gb
	pu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = pu
	*(*int64)(unsafe.Add(a, uint32(c)+596)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = ga
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 8192
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = pu
	gc = c + 580
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn5351(m, gc, eb, 0)
	a = m.M
	b = m.StepsLeft
	DI = m.G1
	if DI == 1 {
		e = gc
		f = d8
		g = R
		h = cP
		i = c
		j = ga
		k = gb
		l = bw
		n = bp
		o = ea
		p = N
		q = bq
		r = eb
		s = br
		t = O
		u = bs
		v = S
		w = P
		x = bt
		y = al
		z = bu
		A = bv
		B = T
		C = U
		D = ai
		E = 26
		goto a
	}
	goto cO
cP:
	m.G0 = c + 624
	m.StepsLeft = b
	return bT
cR:
	jq = 0
	DL = m.G1
	if DL == 2 {
		goto il
	}
	ec = gd
	pw = jq
im:
	DS = m.G1
	if DS == 2 {
		goto in
	}
	jr = jq
io:
	DZ = m.G1
	if DZ == 0 {
		goto ip
	}
	ed = pw
	py = jq
iq:
	D1 = m.G1
	if D1 == 0 {
		goto ir
	}
is:
	D2 = m.G1
	pz = 0
	if base.B2i32(D2 == pz)|base.B2i32(jr == pz) != 0 {
		goto it
	}
iu:
	D4 = m.G1
	if D4 == 0 {
		goto iv
	}
iw:
	D5 = m.G1
	if D5 == 0 {
		goto ix
	}
	js = ed
iy:
	D7 = m.G1
	if base.B2i32(D7 == 0)|base.B2i32(jr == 1) != 0 {
		goto iz
	}
iA:
	D9 = m.G1
	if D9 == 0 {
		goto iB
	}
iC:
	Ej = m.G1
	if Ej == 1 {
		e = i3
		f = i4
		g = i5
		h = gd
		i = c
		j = i6
		k = i7
		l = i8
		n = i9
		o = ja
		p = jb
		q = jc
		r = jd
		s = je
		t = jf
		u = jg
		v = jh
		w = ji
		x = jj
		y = jk
		z = jl
		A = jm
		B = jn
		C = jo
		D = jp
		E = 27
		goto a
	}
	goto cS
il:
	DM = m.G2
	DN = m.G2
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	*(*int32)(unsafe.Add(a, uint32(DM))) = DO - 8
	DP = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(DP)))
	DQ = *(*int32)(unsafe.Add(a, uint32(pv)))
	DR = *(*int32)(unsafe.Add(a, uint32(pv)+4))
	ec = DQ
	pw = DR
	goto im
af:
	Ea = m.G2
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	*(*int32)(unsafe.Add(a, uint32(Eb))) = pC
	Ec = m.G2
	Ed = m.G2
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	*(*int32)(unsafe.Add(a, uint32(Ec))) = Ee + 4
	Ef = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(Ef)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = ec
	*(*int32)(unsafe.Add(a, uint32(pD)+4)) = pB
	Eg = m.G2
	Eh = m.G2
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)))
	*(*int32)(unsafe.Add(a, uint32(Eg))) = Ei + 8
	goto iC
in:
	DT = m.G2
	DU = m.G2
	DV = *(*int32)(unsafe.Add(a, uint32(DU)))
	*(*int32)(unsafe.Add(a, uint32(DT))) = DV - 4
	DW = m.G2
	DX = *(*int32)(unsafe.Add(a, uint32(DW)))
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	jr = DY
	goto io
ip:
	D0 = m.G0
	px = D0 - 16
	m.G0 = px
	ed = px
	py = base.B2i32(4294967287 < uint32(ec-9))
	goto iq
ir:
	if py != 0 {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = ec
	goto is
it:
	m.StepsLeft = b - 1
	Fn1035(m, 16862083, ed)
	a = m.M
	b = m.StepsLeft
	D3 = m.G1
	if D3 == 1 {
		pB = ed
		pC = 0
		goto af
	}
	goto iu
iv:
	base.Wasm_trap_unreachable()
	for {
	}
ix:
	D6 = *(*int32)(unsafe.Add(a, _consts[0]))
	js = D6
	goto iy
iz:
	m.StepsLeft = b - 1
	Fn1154(m, js, ec)
	a = m.M
	b = m.StepsLeft
	pA = 1
	D8 = m.G1
	if D8 == pA {
		pB = js
		pC = pA
		goto af
	}
	goto iA
iB:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	gg = pE
	goto cW
cX:
	pF = 0
	En = m.G1
	if En == 2 {
		goto iD
	}
	aR = gg
	jP = pF
iE:
	Eu = m.G1
	if Eu == 2 {
		goto iF
	}
	pH = pF
iG:
	EB = m.G1
	EC = m.G1
	if EC != 0 {
		goto iH
	}
	pI = *(*int32)(unsafe.Add(a, uint32(aR+484)))
	jQ = pI
	pJ = base.B2i32(pI == 0)
iI:
	if pJ != 0 {
		goto iJ
	}
	pK = 1
iK:
	jR = 0
	ED = m.G1
	if base.B2i32(ED == jR)|base.B2i32(pH == jR) != 0 {
		goto iL
	}
	pL = jR
iM:
	if pL != 0 {
		goto iN
	}
iO:
	EF = m.G1
	if EF == 0 {
		goto iP
	}
ag:
	ER = m.G1
	if ER == 1 {
		e = gg
		f = jt
		g = ju
		h = ge
		i = gf
		j = jv
		k = jw
		l = jx
		n = jy
		o = jz
		p = jA
		q = jB
		r = jC
		s = jD
		t = jE
		u = jF
		v = jG
		w = jH
		x = jI
		y = jJ
		z = jK
		A = jL
		B = jM
		C = jN
		D = jO
		E = 28
		goto a
	}
	goto cY
iD:
	Eo = m.G2
	Ep = m.G2
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)))
	*(*int32)(unsafe.Add(a, uint32(Eo))) = Eq - 8
	Er = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(Er)))
	Es = *(*int32)(unsafe.Add(a, uint32(pG)))
	Et = *(*int32)(unsafe.Add(a, uint32(pG)+4))
	aR = Es
	jP = Et
	goto iE
iQ:
	EI = m.G2
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	*(*int32)(unsafe.Add(a, uint32(EJ))) = 0
	EK = m.G2
	EL = m.G2
	EM = *(*int32)(unsafe.Add(a, uint32(EL)))
	*(*int32)(unsafe.Add(a, uint32(EK))) = EM + 4
	EN = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = aR
	*(*int32)(unsafe.Add(a, uint32(pN)+4)) = jQ
	EO = m.G2
	EP = m.G2
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	*(*int32)(unsafe.Add(a, uint32(EO))) = EQ + 8
	goto ag
iF:
	Ev = m.G2
	Ew = m.G2
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)))
	*(*int32)(unsafe.Add(a, uint32(Ev))) = Ex - 4
	Ey = m.G2
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)))
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)))
	pH = EA
	goto iG
iH:
	jQ = jP
	pJ = jP
	goto iI
iJ:
	pK = EB
	goto iK
iL:
	pL = pK
	goto iM
iN:
	m.StepsLeft = b - 1
	Fn5525(m, aR, jQ)
	a = m.M
	b = m.StepsLeft
	EE = m.G1
	if EE == 1 {
		goto iQ
	}
	goto iO
iP:
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(aR+544))))
	if EG != 1 {
		goto ah
	}
	EH = *(*int32)(unsafe.Add(a, uint32(aR+528)))
	m.StepsLeft = b - 1
	Fn1451(m, EH)
	a = m.M
	b = m.StepsLeft
	pM = *(*int32)(unsafe.Add(a, uint32(aR+532)))
	if pM == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn3942(m, pM)
	a = m.M
	b = m.StepsLeft
ah:
	m.StepsLeft = b - 1
	Fn5623(m, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5587(m, aR+452)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5538(m, aR+396)
	a = m.M
	b = m.StepsLeft
	goto ag
cZ:
	ET = m.G1
	if ET == 2 {
		goto iR
	}
	jS = ge
iS:
	E0 = m.G1
	E1 = m.G1
	if E1 == 2 {
		goto iT
	}
	pO = 0
iU:
	if base.B2i32(E0 == 0)|base.B2i32(pO == 0) != 0 {
		goto iV
	}
iW:
	E9 = m.G1
	if E9 == 0 {
		goto iX
	}
iY:
	Fk = m.G1
	if Fk == 1 {
		e = gg
		f = jt
		g = ju
		h = ge
		i = gf
		j = jv
		k = jw
		l = jx
		n = jy
		o = jz
		p = jA
		q = jB
		r = jC
		s = jD
		t = jE
		u = jF
		v = jG
		w = jH
		x = jI
		y = jJ
		z = jK
		A = jL
		B = jM
		C = jN
		D = jO
		E = 29
		goto a
	}
	goto c0
iR:
	EU = m.G2
	EV = m.G2
	EW = *(*int32)(unsafe.Add(a, uint32(EV)))
	*(*int32)(unsafe.Add(a, uint32(EU))) = EW - 4
	EX = m.G2
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)))
	jS = EZ
	goto iS
iZ:
	Fa = m.G2
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)))
	*(*int32)(unsafe.Add(a, uint32(Fb))) = 0
	Fc = m.G2
	Fd = m.G2
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	pP = 4
	*(*int32)(unsafe.Add(a, uint32(Fc))) = Fe + pP
	Ff = m.G2
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	*(*int32)(unsafe.Add(a, uint32(Fg))) = jS
	Fh = m.G2
	Fi = m.G2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = Fj + pP
	goto iY
iT:
	E2 = m.G2
	E3 = m.G2
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	*(*int32)(unsafe.Add(a, uint32(E2))) = E4 - 4
	E5 = m.G2
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)))
	pO = E7
	goto iU
iV:
	m.StepsLeft = b - 1
	Fn1149(m, jS, 6, 10)
	a = m.M
	b = m.StepsLeft
	E8 = m.G1
	if E8 == 1 {
		goto iZ
	}
	goto iW
iX:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	base.Wasm_trap_unreachable()
	for {
	}
}
